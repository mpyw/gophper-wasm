//go:build !arm64 && !amd64

package p270
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p269"
"unsafe"
)
func Fn161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
b= *(*int32)(unsafe.Add(a,_consts[0]))
if b!=0{goto a
}
b:c=0
*(*int32)(unsafe.Add(a,_consts[1]))=c
*(*int64)(unsafe.Add(a,_consts[0]))=0
return c
a:Fn11415(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn405(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var a,d,b,e int32
a=0
d=m.G0
b=d-16
m.G0=b
*(*int32)(unsafe.Add(c,uint32(b)+12))=l2
Fn421(m,a,l0,l1,l2,a,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=b+16
return
}
func Fn409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[2])))
if c==0{*(*int32)(unsafe.Add(a,_consts[3]))=0
*(*int32)(unsafe.Add(a,_consts[4]))=172
*(*int32)(unsafe.Add(a,_consts[5]))=173
*(*int32)(unsafe.Add(a,_consts[6]))=174
}else{}
b=0
*(*uint8)(unsafe.Add(a,_consts[7]))=uint8(b)
return b
}
func Fn412(m*base.Module,l0 int32){a:=m.M
var c int64
var b int32
c=0
*_i64(a,uint32(l0)+28)=c
b=0
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+8)=b
*_i64(a,uint32(l0)+36)=c
*_i32(a,uint32(l0)+44)=b
return
}
func Fn440(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[8]))
if d!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
c:return
b:Fn11609(m,27964156,l1)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return
}
func Fn462(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d=Fn459(m,l0,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn571(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
d=m.T0[l0].(func(*base.Module,int32,int32)int32)(m,l1,l2)
e=m.ExcPending
if e!=0{return 0
}
f=m.G0
m.G0=f+32
return d
}
}
func Fn590(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=Fn19043(m,l0,1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[9]))
f= *(*int32)(unsafe.Add(a,_consts[10]))
g=Fn18003(m,e,l0,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g
c:return c
a:return 0
b:c=b
goto c
}
func Fn593(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=Fn19043(m,l0,2)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[9]))
f= *(*int32)(unsafe.Add(a,_consts[10]))
g=Fn18049(m,e,l0,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g
c:return c
a:return 0
b:c=b
goto c
}
func Fn612(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[11]))
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn614(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[12]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn640(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a int64
var b int32
a=base.I64_extend_i32_s(l2)*base.I64_extend_i32_s(l1)
if a<=4294967295{*(*uint32)(unsafe.Add(c,uint32(l0)))=uint32(a)
b=0
}else{b=1
}
return b
}
func Fn694(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,d,e,c,f int32
a=Fn691(m,l0,1)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if l1!=0{if a!=0{e= *(*int32)(unsafe.Add(b,uint32(a)+16))
c=e
}else{c=0
}
*(*int32)(unsafe.Add(b,uint32(l1)))=c
}else{}
if a==0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)))
return f
}
func Fn739(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,b,e int32
_=c
c=Fn13426(m,l0,l1,l2,l3,l4,l5)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b= *(*int32)(unsafe.Add(a,_consts[13]))
if b!=0{e= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b)+36)=e
}else{}
return 0
}
func Fn740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,b,e int32
_=c
c=Fn13426(m,l0,l1,l2,l3,l4,l5)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
b= *(*int32)(unsafe.Add(a,_consts[13]))
if b!=0{e= *(*int32)(unsafe.Add(a,_consts[15]))
*_i32(a,uint32(b)+40)=e
}else{}
return 0
}
func Fn763(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e,f int32
var g int64
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(c)+8)
b=Fn23011(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
g= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=g+1
Fn761(m,d+32,l1,l2,l0,1)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn800(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
_=e
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c=int32(*_u8(a,uint32(b)+8))
if c!=1{goto a
}
d= *_i32(a,uint32(b))
e=Fn22907(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g=0
*_u8(a,uint32(b)+8)=uint8(g)
a:return
b:return
}
func Fn847(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
var e int64
b=0
*(*int32)(unsafe.Add(a,_consts[16]))=b
c=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if c==b{goto a
}
b:return 0
a:e= *(*int64)(unsafe.Add(a,_consts[18]))
*(*int64)(unsafe.Add(a,_consts[19]))=e
Fn848(m)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn922(m*base.Module,l0 int32){a:=m.M
var e,b,f,g,c,d,h int32
e=0
*_u8(a,uint32(l0))=uint8(e)
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(b-8))
if f!=g{goto a
}
Fn38023(m,b-24)
a=m.M
c=0
b:if c<0{goto c
}
d:return
a: *(*int32)(unsafe.Add(a,_consts[20]))=28
c= -1
goto b
c:d=0
Fn10898(m,d,2,9060049,d)
a=m.M
h=m.ExcPending
if h==0{goto d
}
return
}
func Fn925(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0)+4)
if c!=0{goto b
}
c:Fn11415(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:b=c
d:d= *_i32(a,uint32(b)+16)
Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d!=0{b=d
goto d
}
goto c
a:return
}
func Fn926(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f int32
b=Fn11435(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(b)+8)=0
if l0!=0{goto b
}
c=10
c: *_i32(a,uint32(b)+4)=c
e=Fn11462(m,c<<2)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(b))=e
return b
}
a:return 0
b:c=l0
goto c
}
func Fn989(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,f,l,n,o,g,p,d,e,h,i,j,c,k,q,r int32
if l2==18{goto b
}
q=Fn13564(m,l0,l1,l2)
a=m.M
r=m.ExcPending
if r!=0{goto c
}
return q
b:b= *_i32(a,uint32(l0-8))
f=1
l= *(*int32)(unsafe.Add(a,_consts[21]))
if b==l{c=f
goto a
}
n= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
g=n+o
if g==0{c=f
goto a
}
p= *_i32(a,uint32(b)+8)
d=p
e=g-1
d:h=int32(*_u8(a,uint32(d)))
i=base.B2i32(h==0)
if h!=0{c=i
goto a
}
j=1
if e!=0{d=d+j
e=e-j
goto d
}
c=i
a:if c!=0{goto e
}
k=3
f: *_i32(a,uint32(l1)+8)=k
return 0
e:k=2
goto f
c:return 0
}
func Fn993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,b int32
var c int64
d= *_i32(a,uint32(l0))
c=Fn13420(m,l1,d)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if uint64(c)<=2147483647{*_u32(a,uint32(l2+l3))=uint32(c)
b=0
}else{b= -1
}
return b
}
func Fn1034(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a= *(*int32)(unsafe.Add(d,uint32(l0)))
b=983055
c=int32(uint32(a)>>8)&b+a&b*10
return c&255*100+int32(uint32(c)>>16)
}
func Fn1045(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return
a:d= *_i32(a,uint32(b)+12)
c=d-1
*_i32(a,uint32(b)+12)=c
if c==0{goto c
}
d: *_i32(a,uint32(l0))=0
goto b
c:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return
}
func Fn1091(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466440
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn1123(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8562609
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn1142(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int64
var c,d int32
if l2==4{b=int64(*_u32(a,uint32(l0)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=b
return 0
}
c=Fn13564(m,l0,l1,l2)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn1196(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d=int32(*_u8(a,uint32(l0)+8))
if d!=8{b=c
}else{e=int32(*_u8(a,uint32(l1)+8))
if e!=8{b=c
}else{f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l1))
b=base.B2i32(f==g)
}
}
return b
}
func Fn1211(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
_=e
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *(*int32)(unsafe.Add(a,_consts[22]))
e=Fn11547(m,l1,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1))
h=Fn24442(m)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(g-8))=h
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn1234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,f,g,h,c,d int32
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b)+uint32(_consts[23]))
if e!=0{goto a
}
f= *_i32(a,uint32(l1)+16)
g=Fn1288(m,b,l1+20,f)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=1{goto c
}
c=0
d:d=c
e:return d
a:d= -1
goto e
b:return 0
c:c= -1
goto d
}
func Fn1240(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+16)
if c!=0{goto a
}
b:e=int32(*_u8(a,uint32(l0)+40))
if e&32!=0{goto c
}
Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
return
a:Fn11415(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
d:return
c:Fn38023(m,b)
a=m.M
return
}
func Fn1293(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:c= *_i32(a,uint32(l0)+4)
if c!=0{goto d
}
a: *_i64(a,uint32(l0))=0
return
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
func Fn1313(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,g,e,h,i int32
c=0
if l0==c{b=c
goto a
}
d= *_i32(a,uint32(l0))
if d==0{b=c
goto a
}
f= *_i32(a,uint32(d))
b=f
a:if b==0{goto b
}
e= *_i32(a,uint32(l1))
h= *_i32(a,uint32(e)+16)
Fn15428(m,b,e+20,h)
a=m.M
i=m.ExcPending
if i!=0{goto c
}
return 0
b:Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g==0{return-1
}
c:return 0
}
func Fn1334(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,f,b,g,h,e int32
c=0
if l0==c{b=c
}else{d= *_i32(a,uint32(l0))
if d==0{b=c
}else{f= *_i32(a,uint32(d))
b=f
}
}
if b==0{Fn1428(m,11,1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return-1
}
h= *_i32(a,uint32(b)+40)
if 0<h{e=3
}else{e=2
}
*_i32(a,uint32(l1)+8)=e
return 0
}
func Fn1420(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l1)+4)
if b<c{*_i32(a,uint32(l1))=b+1
return
}
d= *_i32(a,uint32(l1)+8)
if d==0{*_i32(a,uint32(l1)+8)=l0
}else{}
return
}
func Fn1574(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f int32
if l2!=0{a=l2
}else{a=9844351
}
if l1!=0{b=l1
}else{b=9844351
}
c=Fn37997(m,b)
d=Fn37997(m,a)
e=Fn1575(m,l0,b,c,a,d)
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn1648(m*base.Module,l0 int32,l1 int32,l2 int32)int32{e:=m.M
var c,a,d,b int32
c=1
if l0==l1{b=c
goto a
}
if l2!=0{goto c
}
b:b=0
a:return b
c:a=l2
d:if l0==a{b=c
goto a
}
d= *(*int32)(unsafe.Add(e,uint32(a)+20))
if d!=0{a=d
goto d
}
goto b
goto b
}
func Fn1661(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b))=f
Fn13876(m,0,9080080,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=b+16
return
}
func Fn1666(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
f=Fn1671(m,d-16)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn1675(m*base.Module,l0 int32)int64{a:=m.M
var c,f,g,d int64
var h,e,i,n,b,j,k,l int32
c=0
h= *_i32(a,uint32(l0))
e=0
if h==e{b=e
}else{i= *_i32(a,uint32(h))
if i==0{b=e
}else{n= *_i32(a,uint32(i))
b=n
}
}
if b==0{d=c
}else{j= *_i32(a,uint32(b)+44)
if j==0{d=c
}else{k=j
f=c
for{g=f+1
l= *_i32(a,uint32(k)+24)
if l!=0{k=l
f=g
continue
}
break
break
}
d=g
}
}
return d
}
func Fn1688(m*base.Module,l0 int32)int64{a:=m.M
var d,g,h,e int64
var i,f,j,o,b,p,q,r,c,s,k,l,n int32
d=0
i= *_i32(a,uint32(l0))
f=0
if i==f{b=f
}else{j= *_i32(a,uint32(i))
if j==0{b=f
}else{o= *_i32(a,uint32(j))
b=o
}
}
if b==0{e=d
}else{p= *_i32(a,uint32(b)+4)
if p==5{q= *_i32(a,uint32(b)+32)
r= *_i32(a,uint32(b)+8)
c=Fn15112(m,q,r)
a=m.M
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=c
if c==0{*_i32(a,uint32(b)+40)=0
}else{s= *_i32(a,uint32(c)+40)
*_i32(a,uint32(b)+40)=s
}
}else{}
k= *_i32(a,uint32(b)+12)
if k==0{e=d
}else{l=k
g=d
for{h=g+1
n= *_i32(a,uint32(l)+24)
if n!=0{l=n
g=h
continue
}
break
break
}
e=h
}
}
return e
}
func Fn1693(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+16)
if b==0{goto a
}
c=Fn1419(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c==0{goto a
}
e= *_i32(a,uint32(l0))
Fn1735(m,c,l2,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a: *_i32(a,uint32(l2)+8)=1
return
b:return
}
func Fn1697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,f,d,u,v,w,x,y,z,g,A,B,h,C,D,i int32
var E,F,G,H,j,k,l,n,I,J,o,K,L,N,c,O int32
var p,P,U,V,W,X,Y,Z,Q,q,r,R,aa,b,S,s int32
var T,ab,t,ac,ad,ae,af,ag int32
e= *_i32(a,uint32(l0)+16)
f=l1+20
d=0
if e==d{b=d
goto a
}
if f==0{b=d
goto a
}
u= *_i32(a,uint32(e)+4)
if u==0{b=d
goto a
}
v= *_i32(a,uint32(e)+16)
w=base.I32_rotl(v,int32(15))
x=v^15104
y=int32(*_u8(a,uint32(f)))
if y!=0{goto f
}
i=x
E=w
g:F= *_i32(a,uint32(e))
G=i*81
H=7
j=5
k=base.I32_rotl(G+base.I32_rotl(E+i*9,H)*j,H)*j
l=k^G+base.I32_rotl(k,int32(14))
n=l^k+base.I32_rotl(l,int32(26))
I=n^l+base.I32_rotl(n,j)
J=I^n+base.I32_rotl(I,int32(24))
o=u-1
K=J&o
L=F+K*20
N= *_i32(a,uint32(L))
if N==0{b=d
goto a
}
c=L
O=N
p=0
h:if O!=J|-2147483648{goto b
}
P= *_i32(a,uint32(c)+4)
U= *_i32(a,uint32(e)+12)
if U==0{goto c
}
if f!=P{goto c
}
V= *_i32(a,uint32(c)+8)
if V!=0{goto c
}
W= *_i32(a,uint32(c)+12)
if W==0{goto d
}
c:X=Fn37990(m,P,f)
a=m.M
if X!=0{goto b
}
Y= *_i32(a,uint32(c)+8)
if Y!=0{goto b
}
Z= *_i32(a,uint32(c)+12)
if Z==0{goto d
}
b:Q=p+(K+1)
if Q&o!=0{goto i
}
q=F
j:r= *_i32(a,uint32(q))
if r==0{b=d
goto a
}
R=p+1
if uint32(R)<=uint32((Q-r)&o){c=q
O=r
p=R
goto h
}
b=d
a:if b==0{goto k
}
S= *_i32(a,uint32(l0))
s=0
if S==s{t=s
goto e
}
T= *_i32(a,uint32(S))
if T==0{t=s
goto e
}
ab= *_i32(a,uint32(T))
t=ab
e:ac= *_i32(a,uint32(b))
ad= *_i32(a,uint32(b)+4)
ae= *_i32(a,uint32(b)+8)
af=Fn1418(m,t,ac,ad,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto l
}
return af
f:z=y
g=l1+21
A=x
B=w
m:h=(A+z&255)*9
C=base.I32_rotl(h+B,int32(7))*5
D=int32(*_u8(a,uint32(g)))
if D!=0{z=D
g=g+1
A=h
B=C
goto m
}
i=h
E=C
goto g
n:aa= *_i32(a,uint32(c)+16)
b=aa
goto a
d:goto n
i:q=c+20
goto j
k:return 0
l:return 0
}
func Fn1705(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e,f,g,h int32
_=g
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l2)+4))
Fn1735(m,l0,a,d)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(b,uint32(l2)))
g=Fn13302(m,f,a)
b=m.M
h=m.ExcPending
if h==0{m.G0=a+16
return 0
}
a:return 0
}
func Fn1723(m*base.Module,l0 int32)int32{d:=m.M
var e,a,b,f,c int32
e= *(*int32)(unsafe.Add(d,uint32(l0)+4))
a=e-5
if uint32(a)<=13{goto b
}
a:f= *(*int32)(unsafe.Add(d,uint32(l0)+32))
c=base.B2i32(f==0)
c:return c
b:b=1
if int32(base.Ui32(int32(16035))>>(uint(a)%32))&b!=0{c=b
goto c
}
goto a
goto a
}
func Fn1758(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e int32
c=Fn1764(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=Fn11470(m,1,64)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+52)=10399848
*_i64(a,uint32(b)+8)= -1
*_i32(a,uint32(c))=b
return c+16
}
a:return 0
}
func Fn1769(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,c,g,h int32
_=d
d=Fn11547(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0))
b=f-16
c= *_i32(a,uint32(l2)+32)
if c!=0{goto c
}
b:Fn443(m,b,l2,b)
a=m.M
h=m.ExcPending
if h==0{return b
}
a:return 0
c:Fn445(m,b,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn1800(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,i,p,q,j,r,k,s,l,n,c,t,o,g,d int32
var u,h int32
var e,v,w int64
f=0
b= *_i32(a,uint32(l0)+72)
if b==f{h=f
goto b
}
e=base.I64_rotl(base.I64_extend_i32_u(l1),int64(60))
i=0
p=int32(*_u8(a,uint32(b)+8))
if p&4!=0{goto f
}
k= *_i32(a,uint32(b)+16)
s= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(k+(s|base.I32_wrap_i64(e))<<2))
if l== -1{g=i
goto a
}
n=l
g:c=n+k
w= *_i64(a,uint32(c)+16)
if w!=e{goto c
}
t= *_i32(a,uint32(c)+24)
if t!=0{goto c
}
d=c
d:if d==0{h=f
goto b
}
u= *_i32(a,uint32(d))
h=u
b:return h
a:d=g
goto d
f:v=int64(*_u32(a,uint32(b)+20))
if uint64(e)<uint64(v){goto h
}
i:d=0
goto d
h:q= *_i32(a,uint32(b)+16)
j=q+base.I32_wrap_i64(e)<<4
r=int32(*_u8(a,uint32(j)+8))
if r!=0{g=j
goto a
}
goto i
e:g=i
goto a
c:o= *_i32(a,uint32(c)+12)
if o!= -1{n=o
goto g
}
goto e
goto e
}
func Fn1867(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h int32
_=f
Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=l0-16
c= *_i32(a,uint32(b))
if c!=0{goto c
}
b:Fn1857(m,l0-40)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
c:Fn16180(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn446(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn1874(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto b
}
c:Fn1428(m,11,1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return-1
d:Fn1735(m,c,l1,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
return 0
b:c= *_i32(a,uint32(b))
if c!=0{goto d
}
goto c
a:return 0
}
func Fn1962(m*base.Module,l0 int32,l1 int64,l2 int32){d:=m.M
var b,c int64
var a,e,f int32
if l1!=0{goto a
}
b:return
a:b=l1
a=l2
c:e= *(*int32)(unsafe.Add(d,uint32(l0)))
Fn1955(m,e,a,0)
d=m.M
f=m.ExcPending
if f!=0{goto d
}
c=b-1
if c!=0{b=c
a=a+16
goto c
}
goto b
d:return
}
func Fn1973(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+24)
if c!=0{goto a
}
b:return
a: *_i32(a,uint32(b)+24)=c-1
d=Fn1939(m,b)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0))=d
goto b
}
return
}
func Fn2046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,e,d int32
var f,g int64
c=8
b= *_i32(a,uint32(l0-c))
e= *_i32(a,uint32(b))
*_i32(a,uint32(l1))=e
f= *_i64(a,uint32(b)+16)
if f==0{d=32
}else{d=c
}
g= *_i64(a,uint32(b+d))
*_u32(a,uint32(l2))=uint32(g)
return 0
}
func Fn2060(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
if l1==0{goto b
}
g= *(*int32)(unsafe.Add(a,_consts[24]))
Fn1920(m,g,9029339,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:b=l0-8
c= *_i32(a,uint32(b))
Fn1973(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(b))
Fn1961(m,e,l2)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn2064(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,f,g,h,i,c,j,k int32
_=j
b=l0-8
d= *_i32(a,uint32(b))
Fn1973(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f))
h=int32(*_u8(a,uint32(l1)+8))
if h==10{goto b
}
c=l1
c:j=Fn1956(m,g,c,0)
a=m.M
k=m.ExcPending
if k==0{return
}
a:return
b:i= *_i32(a,uint32(l1))
c=i+8
goto c
}
func Fn2065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,b,g,h int32
c= *_i32(a,uint32(l0-8))
d= *_i32(a,uint32(c))
e=int32(*_u8(a,uint32(l1)+8))
if e==10{f= *_i32(a,uint32(l1))
b=f+8
}else{b=l1
}
g=Fn1945(m,d,b,base.B2i32(l2!=0))
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn2080(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f= *_i64(a,uint32(e)+8)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
}
func Fn2094(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f= *_i64(a,uint32(e)+32)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
}
func Fn2108(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f=Fn1994(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2116(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
var g int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f= *_i32(a,uint32(e))
g=int64(*_u32(a,uint32(f)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=g
return
}
func Fn2131(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
var g int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f= *_i32(a,uint32(e))
g=int64(*_u32(a,uint32(f)+12))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=g
return
}
func Fn2132(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b int32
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
g= *_i32(a,uint32(f))
h= *_i32(a,uint32(g)+12)
if h!=0{b=2
}else{b=3
}
*_i32(a,uint32(l1)+8)=b
return
}
func Fn2135(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f=Fn2016(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2162(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-8))
f=Fn1999(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2185(m*base.Module,l0 int32,l1 int32){a:=m.M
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
e= *_i32(a,uint32(d-80))
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f)
return
}
func Fn2187(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,g,h,i,j,c,k int32
var l,n,o,p,q,r,s,t int64
d= *_i32(a,uint32(l0)+28)
if d!=0{goto b
}
f= *_i32(a,uint32(l0)+16)
b=f-80
Fn1984(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(b))
i=int32(*_u8(a,uint32(b)+76))
if i==1{goto c
}
c=1262
d:Fn1988(m,h,l1,c)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
return
b:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
a:return
c:l= *_i64(a,uint32(b)+48)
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
j= *_i32(a,uint32(b)+72)
*(*int32)(unsafe.Add(a,_consts[33]))=j
c=1263
goto d
}
func Fn2189(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-80))
f=int64(*_u32(a,uint32(e)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
}
func Fn2192(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e=Fn2011(m,d-80)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=e
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn2206(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
_=c
Fn13406(m,10429760,l1,l0)
a=m.ExcPending
if a!=0{goto a
}
b=Fn13251(m,28088176,8846784,8)
c=Fn11936(m,9280733,17,base.I64_extend_i32_u(base.B2i32(b!=0)),1,l1)
d=m.ExcPending
if d==0{return 0
}
a:return 0
}
func Fn2207(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e int32
Fn13408(m,l1,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[34]))
if b!=0{goto b
}
c:return 0
a:return 0
b:Fn13313(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *(*int32)(unsafe.Add(a,_consts[34]))
Fn38023(m,e)
a=m.M
goto c
}
func Fn2273(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
d= *(*int32)(unsafe.Add(b,_consts[20]))
Fn2270(m,l0,d,8581527,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn2353(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var d,b,e,f,g,c int32
d= *_i32(a,uint32(l0))
b=Fn9324(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn13803(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l0))=b
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto b
}
c=262
c: *_i32(a,uint32(l0)+8)=c
return 0
a:return 0
b:c=6
goto c
}
func Fn2575(m*base.Module,l0 int32,l1 int32){var a,b,c,d int32
Fn2645(m,l1&255,l0)
a=m.ExcPending
if a!=0{goto a
}
Fn2645(m,int32(uint32(l1)>>8)&255,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn2645(m,int32(uint32(l1)>>16)&255,l0)
c=m.ExcPending
if c!=0{goto a
}
Fn2645(m,int32(uint32(l1)>>24),l0)
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn2608(m*base.Module,l0 float64,l1 float64)float64{var a,b,c float64
a=float64(0)
if base.F64_lt(l0,l1)!=0{b=float64(1)
}else{b=a
}
if base.F64_lt(l0,base.F64_neg(l1))!=0{c=a
}else{c=b
}
return c
}
func Fn2630(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,a,e,f int32
c=l1
d=m.G0
a=d-16
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
e= *(*int32)(unsafe.Add(b,uint32(l0)+32))
Fn2637(m,e,a+15,1)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn2645(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,l1,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn2648(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn2654(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+12)
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l2,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn2655(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+4)
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l2,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn2692(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var a int32
if l1==3{}else{if 3<uint32(l1){}else{*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[35])))=l1
if uint32(l2)<=10{a=l2
}else{a=0
}
*(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[36])))=a
}
}
return
}
func Fn2744(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+uint32(_consts[37]))
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+uint32(_consts[38]))
*_i32(a,uint32(l2))=c
d= *_i32(a,uint32(l0)+uint32(_consts[39]))
*_i32(a,uint32(l3))=d
e= *_i32(a,uint32(l0)+uint32(_consts[40]))
*_i32(a,uint32(l4))=e
return
}
func Fn2747(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a,c int32
a=Fn11474(m,24)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))=l3
*(*int32)(unsafe.Add(b,uint32(a)+16))=l2
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=0
}else{}
return a
}
func Fn2761(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8467207
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn2862(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(l0))=uint8(b)
c=int32(*_u8(a,uint32(l1)+2))
*_u8(a,uint32(l0)+1)=uint8(c)
d=int32(*_u8(a,uint32(l1)+1))
*_u8(a,uint32(l0)+2)=uint8(d)
e=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0)+3)=uint8(e)
return
}
func Fn2925(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=3285377520
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return
}
func Fn3003(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var c,e,d,f,a int32
c= -1
if l1!=2{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)))
d= *(*int32)(unsafe.Add(b,uint32(e)+28))
if d==0{a=c
}else{f=Fn3001(m,l0,l2,d)
b=m.M
a=f
}
}
return a
}
func Fn3113(m*base.Module,l0 int32){b:=m.M
var a int64
a=0
*(*int64)(unsafe.Add(b,uint32(l0)+40))=a
*(*int64)(unsafe.Add(b,uint32(l0)+32))=a
*(*int64)(unsafe.Add(b,uint32(l0)+24))=a
*(*int64)(unsafe.Add(b,uint32(l0)+16))=a
*(*int64)(unsafe.Add(b,uint32(l0)+8))=a
*(*int64)(unsafe.Add(b,uint32(l0)))=a
return
}
func Fn3121(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f int32
Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn3096(m,l0-16)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
b:Fn32794(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(b))=0
goto c
}
func Fn3129(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[41]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3130(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3168(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b=Fn3098(m,0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1))=b
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto c
}
c=262
d: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
c:c=6
goto d
}
func Fn3195(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
f= *_i32(a,uint32(l0)+16)
b=f-8
if b!=0{c=b
}else{c=27981276
}
g= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
return
}
func Fn3223(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[42]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3224(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3238(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[43]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3239(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3266(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,f,e,g,h int32
c= *(*int32)(unsafe.Add(a,_consts[44]))
if c==0{goto a
}
e=c
b:g=Fn33843(m,e,l0)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
return g
a:b=0
d=Fn34893(m,b,b,b,l0)
a=m.M
f=m.ExcPending
if f==0{*(*int32)(unsafe.Add(a,_consts[44]))=d
e=d
goto b
}
c:return 0
}
func Fn3279(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,f,b,c,g int32
d= *_i32(a,uint32(l0)+28)
if d!=0{Fn11501(m)
a=m.M
e=m.ExcPending
if e!=0{return
}
return
}
f= *_i32(a,uint32(l0)+16)
b=f-16
if b!=0{c=b
}else{c=27981276
}
g= *_i32(a,uint32(c)+4)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(g)
return
}
func Fn3281(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn3096(m,l0-16)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d=Fn32900(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(b))=0
goto c
}
a:return
}
func Fn3323(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,g,h,c,b,i int32
var j,k,d,l int64
_=i
Fn3096(m,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h=m.G0
c=16
b=h-c
m.G0=b
i=Fn37732(m,b)
a=m.M
j= *_i64(a,uint32(b))
k= *_i64(a,uint32(b)+8)
m.G0=b+c
d=1000
l=base.I64_div_s(k,d)
*_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_convert_i64_s(j*d+l)
return
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn3341(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967384
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3326(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3342(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967380
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3326(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3345(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967368
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3346(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3347(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967376
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3346(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3349(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967360
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3346(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3351(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967352
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3346(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3392(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[45]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3393(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3413(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[46]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3414(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3431(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+112)
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn3451(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967356
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3449(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3452(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,e int32
var c int64
d=m.G0
a=d-16
m.G0=a
c=4294967360
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
Fn3449(m,a,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn3456(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
Fn3096(m,0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+28)
if c!=0{goto b
}
e= *_i32(a,uint32(l0)+16)
f=int64(*_i32(a,uint32(e-36)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
a:return
b:Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
return
}
func Fn3477(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
var h,i int64
b= *_i32(a,uint32(l0)+112)
c= *_i32(a,uint32(b)+40)
d= *_i32(a,uint32(b)+28)
if c<=d{h= *_i64(a,uint32(b)+32)
return base.I32_wrap_i64(h+base.I64_extend_i32_u(c))
}
e= *_i32(a,uint32(b)+52)
f= *_i32(a,uint32(e)+40)
i=m.T0[f].(func(*base.Module,int32)int64)(m,b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return base.I32_wrap_i64(i)
}
func Fn3538(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
_=c
b= *(*int32)(unsafe.Add(a,_consts[47]))
c=Fn11547(m,l1,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn3537(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e== -1{goto b
}
c:return
a:return
b:Fn13803(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto c
}
func Fn3548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0-8))
if b==0{Fn3102(m,l0-16,1,8948204)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return-1
}
if b==0{c=0
}else{e= *_i32(a,uint32(b)+108)
c=e
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(c)
return 0
}
func Fn3557(m*base.Module,l0 int32){a:=m.M
var c,d,b,e int32
c=int32(*_u8(a,uint32(l0)+104))
if c!=0{goto a
}
b:b= *_i32(a,uint32(l0)+112)
if b!=0{goto c
}
d:return
a:Fn13803(m,l0+96)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+104)=0
goto b
}
e:return
c:Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
*_i32(a,uint32(l0)+112)=0
goto d
}
func Fn3646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+64)=l3
*_i32(a,uint32(l0))=l1
*_i64(a,uint32(l0)+32)=1
*_i32(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+28)=l1
*_i32(a,uint32(l0)+8)=l1+l2
return
}
func Fn3652(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466500
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn3661(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b=Fn3656(m,27982960)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1))=b
g= *_i32(a,uint32(b)+4)
if g&64!=0{goto c
}
c=262
d: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
c:c=6
goto d
}
func Fn3668(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b=l0-20
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn13803(m,l0-16)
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
b:Fn36070(m,c,0)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(b))=0
goto c
}
a:return
}
func Fn3735(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*(*int32)(unsafe.Add(a,_consts[48]))=2671
*(*int32)(unsafe.Add(a,_consts[49]))=2670
*(*int32)(unsafe.Add(a,_consts[50]))=2672
*(*int32)(unsafe.Add(a,_consts[51]))=2673
return 0
}
func Fn3746(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+8)
if b==0{return 0
}
c=b-1
*_i32(a,uint32(l0)+8)=c
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+12)
return d+e*c
}
func Fn3750(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+8)
if b==0{return 0
}
c=b-1
*_i32(a,uint32(l0)+8)=c
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d+c<<2))
return e
}
func Fn3760(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
c=Fn3775(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=c
e= *_i32(a,uint32(l0)+4)
f=Fn3743(m,e,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+4)=f
h=Fn4330(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return h
b:return 0
a:return 0
}
func Fn3769(m*base.Module,l0 int32){a:=m.M
var c,d,e,f,g,b,h int32
c= *_i32(a,uint32(l0))
Fn3759(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
Fn3777(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l0)+12)
b=g<<2
if b!=0{goto b
}
c:return
a:return
b:h= *_i32(a,uint32(l0)+8)
base.MemoryFill(m,h,int32(0),b)
goto c
}
func Fn3777(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn3774(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e: *_i32(a,uint32(l0)+8)=0
goto c
a:return
d:e= *_i32(a,uint32(b))
Fn3759(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i64(a,uint32(b)+4)=0
goto e
}
func Fn3780(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b int32
a=Fn3779(m,l0,l1)
c=m.M
d=m.ExcPending
if d!=0{return 0
}
if a==0{}else{b= *(*int32)(unsafe.Add(c,uint32(a-4)))
if b==0{}else{base.MemoryFill(m,a,int32(0),b)
}
}
return a
}
func Fn3782(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
c=4
d= *_i32(a,uint32(l1-c))
Fn3753(m,b,b+c,d,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=f-1
return 0
}
func Fn3786(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d int32
if l1!=0{b= *_i32(a,uint32(l2))
c= *_i32(a,uint32(l2)+4)
base.MemoryCopy(m,b+c,l0,l1)
}else{}
d= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=d+l1
return 0
}
func Fn3815(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0)+164)=12
b=Fn3910(m,l0,l1,21370726)
a=m.M
c=m.ExcPending
if c!=0{return
}
if b==0{d=0
*_u8(a,uint32(l0)+160)=uint8(d)
*_i32(a,uint32(l0)+164)=2
}else{}
return
}
func Fn3832(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+40)
if b!=0{*_i32(a,uint32(b)+44)=l1
}else{}
*_i32(a,uint32(l1)+40)=b
*_i32(a,uint32(l1)+44)=l0
*_i32(a,uint32(l0)+40)=l1
return
}
func Fn3936(m*base.Module,l0 int32)int32{a:=m.M
var c,e,b,d,f,g int32
_=f
c= *_i32(a,uint32(l0)+64)
Fn3941(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if c!=0{goto c
}
b:return 0
a:return 0
c:b=c
d:d= *_i32(a,uint32(b)+68)
f=Fn3920(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if d!=0{b=d
goto d
}
goto b
goto b
}
func Fn4029(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l1))
e=int32(*_i8(a,uint32(b)))
*_i32(a,uint32(l1))=b+1
c=int32(*_u8(a,uint32(b)))
if e<0{d=c|63232
}else{d=c
}
return d
}
func Fn4121(m*base.Module,l0 int32)int32{b:=m.M
var d,a,e,c,f,g int32
_=f
d= *(*int32)(unsafe.Add(b,uint32(l0)+84))
a=Fn3780(m,d,124)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
if a!=0{goto c
}
b:return a
a:return 0
c:c=0
f=Fn3931(m,a,l0,2750,2751,2752,c,c)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn4124(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+84)
b=Fn3780(m,c,72)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+52)=16
*_i32(a,uint32(b)+44)=10
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=e
}else{}
return b
}
func Fn4125(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,c,d int32
e= *_i32(a,uint32(l0)+84)
b=Fn3780(m,e,96)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=1
c= *_i32(a,uint32(l0)+16)
if l0==c{d=l0
}else{d=c
}
*_i32(a,uint32(b)+16)=d
}else{}
return b
}
func Fn4134(m*base.Module,l0 int32)int32{a:=m.M
var e,b,f,c,d int32
e= *_i32(a,uint32(l0)+84)
b=Fn3780(m,e,92)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{*_i32(a,uint32(b)+44)=1
c= *_i32(a,uint32(l0)+16)
if l0==c{d=l0
}else{d=c
}
*_i32(a,uint32(b)+16)=d
}else{}
return b
}
func Fn4142(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if d!=165{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if e!=2{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l1)))=l0
a=1
}
}
return a
}
func Fn4147(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
_=h
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
c=Fn4157(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l0))=c
e= *_i32(a,uint32(l0)+4)
f=Fn4261(m,e)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
*_i32(a,uint32(l0)+4)=f
h=Fn4330(m,l0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return
b:return
a:return
}
func Fn4264(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+60)
if b==0{*_i32(a,uint32(l0)+60)=16
}else{}
c= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(c)+8)=0
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(d)+144)=3
return 1
}
func Fn4327(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[49]))
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn4328(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[48]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn4329(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[50]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn4330(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[51]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g=m.G0
m.G0=g+32
return 0
}
}
func Fn4337(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,c int32
if l0==0{goto a
}
if l0!=0{goto b
}
c:if l1!=0{goto d
}
c=l0
e:return c
a:return 0
b:b= *_i32(a,uint32(l0)+12)
if b!=0{goto f
}
g:goto c
f:d=Fn4330(m,b)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+12)=d
goto g
}
h:return 0
d:f=Fn4330(m,l0)
a=m.M
g=m.ExcPending
if g!=0{goto h
}
c=f
goto e
}
func Fn4451(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g int32
d=int32(*_u8(a,uint32(l0)+9))
if d==0{goto a
}
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn11415(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
}
func Fn4518(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *(*int32)(unsafe.Add(a,_consts[52]))
e=int64(*_u32(a,uint32(d)+92))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn4747(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+24)
f= *_i32(a,uint32(l1)+16)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn4860(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l1)+16)
if c==0{goto a
}
d=Fn37990(m,l1+20,8508919)
a=m.M
if d==0{goto a
}
b=0
Fn10898(m,b,8192,8595235,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return-1
b:return 0
}
func Fn4885(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f,g int32
c=m.G0
a=c-16
m.G0=a
Fn4889(m,a+12)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *(*int32)(unsafe.Add(b,uint32(a)+12))
Fn4891(m,l0,l1,e)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn4890(m,a+12)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+16
return
}
a:return
}
func Fn4890(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f,g,h int32
_=c
c=27984180
d= *(*int32)(unsafe.Add(a,_consts[53]))
b=d-1
*(*int32)(unsafe.Add(a,_consts[53]))=b
if b==0{goto a
}
b:return
a:e= *_i32(a,uint32(l0))
Fn13313(m,e)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g= *_i32(a,uint32(l0))
Fn11459(m,g)
a=m.M
h=m.ExcPending
if h==0{goto b
}
c:return
}
func Fn5021(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,c int32
if l2==0{goto a
}
c= -1
b:return c
a:b=0
Fn13870(m,8192,9041281,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=101009
c=b
goto b
}
return 0
}
func Fn5089(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l2
Fn5024(m,l0,l1,8635152,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn5104(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
_=g
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,1)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn5129(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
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
h:if uint64(e)<=65535{goto i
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
i: *(*uint16)(unsafe.Add(c,_consts[54]))=uint16(e)
u=0
goto j
}
func Fn5162(m*base.Module)int32{var a,d,b,e,c,f int32
a=Fn11451(m)
d=m.ExcPending
if d!=0{goto a
}
b=0
base.MemoryFill(m,a,b,int32(360))
Fn13253(m,a+160,b,3882,b)
e=m.ExcPending
if e!=0{goto a
}
c=0
Fn13253(m,a+216,c,3883,c)
f=m.ExcPending
if f==0{return a
}
a:return 0
}
func Fn5203(m*base.Module){a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[55]))
if b!=0{goto a
}
b:return
a:Fn13313(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
d= *(*int32)(unsafe.Add(a,_consts[55]))
Fn11415(m,d)
a=m.M
e=m.ExcPending
if e==0{*(*int32)(unsafe.Add(a,_consts[55]))=0
goto b
}
c:return
}
func Fn5222(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a int32
_=c
c=27990356
a= *(*int32)(unsafe.Add(b,_consts[56]))
*(*int32)(unsafe.Add(b,_consts[56]))=a+(l1+7)&-8
if l1!=0{base.MemoryCopy(m,a,l0,l1)
}else{}
return a
}
func Fn5226(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=13
*(*int32)(unsafe.Add(b,uint32(a)))=l1
d=Fn13300(m,27990280,base.I64_rotl(base.I64_extend_i32_u(l0),int64(61)),a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn5231(m*base.Module,l0 int32){a:=m.M
var b float64
var c,d,e int32
var f int64
b= *(*float64)(unsafe.Add(a,_consts[57]))
c= *(*int32)(unsafe.Add(a,_consts[58]))
d= *_i32(a,uint32(c)+12)
f= *(*int64)(unsafe.Add(a,_consts[59]))
if base.F64_le(b,base.F64_div(base.F64_convert_i32_u(d),base.F64_convert_i64_s(f)))!=0{goto a
}
b:return
a:Fn5232(m,l0)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn5252(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0))
d=Fn37990(m,c,8958481)
a=m.M
if d==0{b=0
*_i32(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+28)=0
*_i32(a,uint32(l0)+20)=b
}else{}
return 0
}
func Fn5254(m*base.Module){c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,_consts[60]))
if a==0{}else{b= *(*int32)(unsafe.Add(c,_consts[61]))
if b==0{}else{base.MemoryFill(m,a,int32(0),b)
}
}
return
}
func Fn5286(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466630
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn5451(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,f,c,d,e,g,h,i int32
if l1!=0{goto a
}
b=l0
b:f= *_i32(a,uint32(b)+4)
if l1!=0{goto c
}
c=8
d:d=f+c
e= *_i32(a,uint32(d)+8)
if e!=0{goto e
}
f:return
a:b=l1
goto b
c:c=12
goto d
e:Fn11565(m,l2,base.I64_extend_i32_u(e))
a=m.M
g=m.ExcPending
if g!=0{goto g
}
h= *_i32(a,uint32(d)+12)
Fn11571(m,l2,h)
a=m.M
i=m.ExcPending
if i==0{goto f
}
g:return
}
func Fn5545(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b=0
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d))
c=Fn22904(m,e,9192587,b,b,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
b:return base.B2i32(c==0)
a:return 0
c:Fn5529(m,l0,0,9124219,277)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn5546(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c,f,g int32
b=0
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(d))
c=Fn22904(m,e,9269103,b,b,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if c!=0{goto c
}
b:return base.B2i32(c==0)
a:return 0
c:Fn5529(m,l0,0,9124219,288)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn5706(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,b,h,i,c,o,j,k,l,d,n int32
e= *_i32(a,uint32(l0)+24)
f=20
g=e+f
b= *_i32(a,uint32(e)+16)
h= *_i32(a,uint32(l1)+24)
i=h+f
c= *_i32(a,uint32(h)+16)
if g==i{d=0
}else{o=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){j=b
}else{j=c
}
k=Fn37983(m,g,i,j)
a=m.M
if k!=0{l=k
}else{l=base.B2i32(uint32(c)<uint32(b))-o
}
d=l
}
n=0
return base.B2i32(n<d)-base.B2i32(d<n)
}
func Fn5742(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[62])))
if d==0{*(*int64)(unsafe.Add(a,_consts[63]))=0
}else{}
e=1
*(*uint8)(unsafe.Add(a,_consts[64]))=uint8(e)
return
}
func Fn5822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d,f int32
b= *_i32(a,uint32(l0))
c=int32(*_u16(a,uint32(b)+268))
if c&128==0{e=int32(*_u8(a,uint32(l1)))
if e!=0{d=0
}else{d=4
}
f=c&65403|d
*_u16(a,uint32(b)+268)=uint16(f)
}else{}
return 0
}
func Fn5861(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,b,f,g,h int32
c=int32(*_u8(a,uint32(l0)+269))
if c&1!=0{d= *(*int32)(unsafe.Add(a,_consts[65]))
e= *_i32(a,uint32(l0)+264)
b=d+e*12
}else{b=l0+220
}
f= *_i32(a,uint32(b))
g=Fn11211(m,f,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn5912(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466854
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn5971(m*base.Module,l0 int32,l1 int64,l2 int64)int64{b:=m.M
var c,a,d,e int32
var f int64
_=d
c=m.G0
a=c-16
m.G0=a
*(*int64)(unsafe.Add(b,uint32(a)+8))=0
d=Fn5952(m,l1,l2,a+8)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int64)(unsafe.Add(b,uint32(a)+8))
m.G0=a+16
return f
}
func Fn5987(m*base.Module)int32{a:=m.M
var b,c,d int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
if b==0{goto a
}
b:return 27992992
a: *(*int32)(unsafe.Add(a,_consts[67]))=0
Fn5958(m)
a=m.M
c=m.ExcPending
if c==0{d=1
*(*uint8)(unsafe.Add(a,_consts[66]))=uint8(d)
goto b
}
return 0
}
func Fn6054(m*base.Module,l0 int32){a:=m.M
var d,b,c,e,f,g,h int32
_=e
Fn13600(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto c
}
b:return
a:return
c:e=Fn6490(m,c,0,1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(b))
Fn6596(m,g)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn6530(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b,c,d,e,f int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
d=m.T0[l4].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,l3,l4)
e=m.ExcPending
if e!=0{return 0
}
f=m.G0
m.G0=f+32
return d
}
}
func Fn6555(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b=int32(*_u8(a,uint32(l0)+8))
switch b-6{case 0:goto a
case 1:goto b
default:}
c:return 0
a:Fn13642(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
goto c
b:c= *_i32(a,uint32(l0))
Fn13318(m,c,4918)
a=m.M
d=m.ExcPending
if d==0{return 0
}
d:return 0
}
func Fn6603(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,e int32
var f,g,c float64
b=Fn13251(m,l0,l1,l2)
a=m.M
if b!=0{goto a
}
b:return
a:d=int32(*_u8(a,uint32(b)+8))
if d==5{goto c
}
g=Fn13654(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
c=g
e: *_f64(a,uint32(l3))=c
goto b
c:f= *_f64(a,uint32(b))
c=f
goto e
d:return
}
func Fn6607(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,e int32
var f,g,c int64
b=Fn13251(m,l0,l1,l2)
a=m.M
if b!=0{goto a
}
b:return
a:d=int32(*_u8(a,uint32(b)+8))
if d==4{goto c
}
g=Fn13641(m,b,0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
c=g
e: *_i64(a,uint32(l3))=c
goto b
c:f= *_i64(a,uint32(b))
c=f
goto e
d:return
}
func Fn6608(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,d,e int32
var f,g,c int64
b=Fn13251(m,l0,l1,l2)
a=m.M
if b!=0{goto a
}
b:return
a:d=int32(*_u8(a,uint32(b)+8))
if d==4{goto c
}
g=Fn13641(m,b,0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
c=g
e: *_u32(a,uint32(l3))=uint32(c)
goto b
c:f= *_i64(a,uint32(b))
c=f
goto e
d:return
}
func Fn6701(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=Fn11435(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(b)+8)=3
d=Fn6702(m,l0,l1,9194607,4,b,4983)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if d== -1{goto b
}
c:return
a:return
b:Fn11415(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn7049(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=d
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto b
}
c:Fn13600(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:d=Fn6490(m,c,0,1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b))
Fn6596(m,f)
a=m.M
g=m.ExcPending
if g==0{goto c
}
a:return
}
func Fn7151(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
*(*int32)(unsafe.Add(b,uint32(a)))=a+15
e=Fn11538(m,d,9140555,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn7341(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8724577
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn7392(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,f,b,g,h,i,c,d int32
e= *_i32(a,uint32(l0)+28)
if e!=0{goto a
}
b=2
g= *(*int32)(unsafe.Add(a,_consts[68]))
if g==b{goto b
}
d=b
c: *_i32(a,uint32(l1)+8)=d
return
a:Fn11501(m)
a=m.M
f=m.ExcPending
if f==0{return
}
d:return
b:h=Fn7368(m)
a=m.M
i=m.ExcPending
if i!=0{goto d
}
if h!=0{goto e
}
c=3
f:d=c
goto c
e:c=2
goto f
}
func Fn7408(m*base.Module){var a,d,e,b,f,g,c,h,i int32
_,_,_=d,f,h
a=1
d=Fn11072(m,9190769,38,a,a)
e=m.ExcPending
if e!=0{goto a
}
b=1
f=Fn11072(m,8896590,50,b,b)
g=m.ExcPending
if g!=0{goto a
}
c=1
h=Fn11072(m,8958494,16,c,c)
i=m.ExcPending
if i==0{return
}
a:return
}
func Fn7452(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466457
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn7459(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
e=Fn7460(m,d,1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn7620(m*base.Module,l0 int32){a:=m.M
var b,c,e,d,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
if c!=0{goto c
}
d:d= *_i32(a,uint32(b)+4)
if d!=0{goto e
}
a:Fn11415(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
c:Fn11415(m,c)
a=m.M
e=m.ExcPending
if e==0{goto d
}
b:return
e:Fn11415(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
goto a
goto a
}
func Fn7629(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
if c!=0{Fn38023(m,c)
a=m.M
}else{}
d= *_i32(a,uint32(b)+4)
if d!=0{Fn38023(m,d)
a=m.M
}else{}
Fn38023(m,b)
a=m.M
return
}
func Fn7768(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8467272
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn7769(m*base.Module,l0 int32)int32{a:=m.M
var c,j,d,e,f,g,h,k,l,n,b,i int32
if l0<= -10001{c= -10000-l0-1
if uint32(c)<=3{j= *_i32(a,uint32(c<<2)+uint32(_consts[69]))
d=j
}else{d=8646096
}
b=d
}else{e= *(*int32)(unsafe.Add(a,_consts[70]))
if e==0{f=28255024
*(*int32)(unsafe.Add(a,_consts[70]))=f
g=f
}else{g=e
}
if uint32(l0)<=76{h=l0
}else{h=0
}
k=int32(*_u16(a,uint32(h<<1)+uint32(_consts[71])))
l= *_i32(a,uint32(g)+20)
n=Fn37851(m,k+26781896,l)
a=m.M
b=n
}
if b!=0{i=b
}else{i=9844351
}
return i
}
func Fn7818(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn7819(m,l0+56,l0+72,8661596,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn7834(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
Fn7819(m,l0+56,l0+72,8876484,l1,l2)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn7873(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
*(*int32)(unsafe.Add(b,uint32(a)))=e+20
Fn13876(m,0,9085315,a)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return 0
}
func Fn7875(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
*(*int32)(unsafe.Add(b,uint32(a)))=e+20
Fn13876(m,0,9085472,a)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return 0
}
func Fn7876(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
*(*int32)(unsafe.Add(b,uint32(a)))=e+20
Fn13876(m,0,9085234,a)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return 0
}
func Fn7877(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
e= *(*int32)(unsafe.Add(b,uint32(d)+4))
*(*int32)(unsafe.Add(b,uint32(a)))=e+20
Fn13876(m,0,9085391,a)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return 0
}
func Fn8052(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto b
}
d= *_i32(a,uint32(l0)+16)
e=Fn8039(m,d-56)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(e))
h=Fn13279(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=h
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn8057(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_u16(a,uint32(d-32)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8060(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(b-4))
f=Fn8061(m,e,b,0)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn8062(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *_i32(a,uint32(l0)+16)
f=Fn8063(m,d-56)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8082(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g,h,i,j int32
_=i
c= *_i32(a,uint32(l0)+16)
b=c-56
d=Fn8039(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+28)
if f!=0{goto b
}
h= *_i32(a,uint32(d))
i=Fn8079(m,b,h)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
b:Fn11501(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
}
func Fn8159(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i64(a,uint32(d-4144))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e&32752
return
}
func Fn8179(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i64(a,uint32(d-4088))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8182(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i64(a,uint32(d-4144))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e&15
return
}
func Fn8184(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_u32(a,uint32(d-4092)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8225(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d-24))
f=int64(*_i32(a,uint32(e)+8))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
}
func Fn8229(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_i32(a,uint32(d-12)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8234(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_i32(a,uint32(d-16)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8235(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(b-24))
f= *_i32(a,uint32(b-12))
Fn8236(m,b-20,b-16,e,f^2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn8237(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto a
}
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(b-24))
f= *_i32(a,uint32(b-12))
Fn8236(m,b-20,b-16,e,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return
a:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn8263(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i64(a,uint32(d-32))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8286(m*base.Module,l0 int32)int32{a:=m.M
var b,d int64
var e,c int32
b= *_i64(a,uint32(l0)+80)
if 0<=b{goto b
}
a:c= -1
c:return c
b:e= *_i32(a,uint32(l0)+48)
d= *_i64(a,uint32(e-32))
if b<d{c=0
goto c
}
goto a
goto a
}
func Fn8292(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
var f int64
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
f=int64(*_u32(a,uint32(e)+16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=f
return
}
func Fn8307(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(e-16))
f= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=f& -2
*_i32(a,uint32(l1)+8)=3
return
}
func Fn8314(m*base.Module,l0 int32,l1 int32){a:=m.M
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
f= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(f-1)
return
}
func Fn8319(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[72]))
e= *_i32(a,uint32(l0)+16)
f=Fn8320(m,d,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8321(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[73]))
e= *_i32(a,uint32(l0)+16)
f=Fn8320(m,d,e)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=f
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn8355(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_i32(a,uint32(d-84)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8483(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,d,c,e,b,p,q,f,g,r,k,s,h,i,t int32
var l,j int32
n= *_i32(a,uint32(l0)+28)
if n!=0{goto d
}
d= *_i32(a,uint32(l0)+16)
c=d-88
e=d-24
b= *_i32(a,uint32(c)+20)
p=int32(*_u8(a,uint32(c)+8))
if p&4!=0{goto e
}
if b!=0{goto f
}
*_i32(a,uint32(e))=0
b: *_i64(a,uint32(d-32))=0
return
d:Fn11501(m)
a=m.M
o=m.ExcPending
if o==0{return
}
return
a: *_i32(a,uint32(e))=j
goto b
c:j=b
goto a
f:s= *_i32(a,uint32(c)+16)
h=0
i=s+8
g:t=int32(*_u8(a,uint32(i)))
if t!=0{j=h
goto a
}
l=h+1
if b!=l{h=l
i=i+32
goto g
}
goto c
h:q= *_i32(a,uint32(c)+16)
f=0
g=q+8
i:r=int32(*_u8(a,uint32(g)))
if r!=0{j=f
goto a
}
k=f+1
if b!=k{f=k
g=g+16
goto i
}
goto c
e:if b!=0{goto h
}
*_i32(a,uint32(e))=0
goto b
}
func Fn8484(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,l,e,b,c,w,n,x,g,h,y,o,p,z,i int32
var j,A,q,d,B,k,C,D,r,f,s,t int32
_=B
u= *_i32(a,uint32(l0)+28)
if u!=0{goto c
}
l= *_i32(a,uint32(l0)+16)
e=l-88
b= *_i32(a,uint32(e)+20)
c= *_i32(a,uint32(l-24))
w= *_i32(a,uint32(e)+8)
n=w&4
if n==0{goto d
}
p=3
if uint32(b)<=uint32(c){f=p
goto a
}
z= *_i32(a,uint32(e)+16)
i=c
j=z+c<<4+8
e:A=int32(*_u8(a,uint32(j)))
if A!=0{d=i
goto b
}
q=i+1
if b!=q{i=q
j=j+16
goto e
}
f=p
a:s=f
f:if s==3{goto g
}
t=3
h: *_i32(a,uint32(l1)+8)=t
return
c:Fn11501(m)
a=m.M
v=m.ExcPending
if v==0{return
}
return
b:B=base.B2i32(uint32(b)<=uint32(d))
if uint32(b)<=uint32(d){goto i
}
k=2
j:if n!=0{f=k
goto a
}
if uint32(b)<=uint32(d){f=k
goto a
}
C= *_i32(a,uint32(e)+16)
D= *_i32(a,uint32(C+d<<5)+24)
if D!=0{goto k
}
r=2
l:f=r
goto a
d:if uint32(b)<=uint32(c){d=c
goto b
}
x= *_i32(a,uint32(e)+16)
g=c
h=x+c<<5+8
m:y=int32(*_u8(a,uint32(h)))
if y!=0{d=g
goto b
}
o=g+1
if b!=o{g=o
h=h+32
goto m
}
s=3
goto f
i:k=3
goto j
k:r=1
goto l
g:t=2
goto h
}
func Fn8496(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e= *_i64(a,uint32(d-16))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8501(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_u32(a,uint32(d+-64)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn8737(m*base.Module,l0 int32,l1 int32){a:=m.M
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
d=int64(*(*uint16)(unsafe.Add(a,_consts[74])))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=d&1
return
}
func Fn8847(m*base.Module)int32{b:=m.M
var d,a,c,e,f,g int32
_=f
d=m.G0
a=d-16
m.G0=a
c=Fn13254(m)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=1
f=Fn13302(m,c,a)
b=m.M
g=m.ExcPending
if g==0{m.G0=a+16
return c
}
a:return 0
}
func Fn8897(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+32)
if c==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
d=int32(*_u8(a,uint32(l0)+36))
if d==1{goto b
}
Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
a:return
b:Fn38023(m,b)
a=m.M
return
c:return
}
func Fn8904(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+28)
if c==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b==0{goto a
}
d=int32(*_u8(a,uint32(l0)+32))
if d==1{goto b
}
Fn11415(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
a:return
b:Fn38023(m,b)
a=m.M
return
c:return
}
func Fn8908(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
if l0==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if a==0{goto a
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(a)+16)))
if c==1{goto b
}
Fn11415(m,a)
b=m.M
d=m.ExcPending
if d!=0{goto c
}
a:return
b:Fn38023(m,a)
b=m.M
return
c:return
}
func Fn8912(m*base.Module,l0 int32){b:=m.M
var a,c,d int32
if l0==0{goto a
}
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
if a==0{goto a
}
c=int32(*(*uint8)(unsafe.Add(b,uint32(a)+8)))
if c==1{goto b
}
Fn11415(m,a)
b=m.M
d=m.ExcPending
if d!=0{goto c
}
a:return
b:Fn38023(m,a)
b=m.M
return
c:return
}
func Fn8946(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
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
Fn13523(m,28087216,7257,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn8979(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c=Fn11225(m,b,base.I64_extend_i32_u(l1),1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c==0{goto a
}
*_i32(a,uint32(l0))=0
a:return
b:return
}
func Fn9013(m*base.Module){a:=m.M
var b,c,d,e,f,g int32
_,_=c,f
b= *(*int32)(unsafe.Add(a,_consts[75]))
if b!=0{goto a
}
c=Fn10962(m,9782698,11)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *(*int32)(unsafe.Add(a,_consts[75]))
if e!=0{goto a
}
f=Fn10962(m,9783798,9)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
}
func Fn9030(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,e,b,f,g,h,i,c int32
d= *_i32(a,uint32(l0)+28)
if d!=0{goto a
}
b=2
f= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(f-8))
h=Fn11102(m,g-b)
a=m.M
i=m.ExcPending
if i!=0{goto b
}
if h!=0{goto c
}
c=b
d: *_i32(a,uint32(l1)+8)=c
return
a:Fn11501(m)
a=m.M
e=m.ExcPending
if e==0{return
}
b:return
c:c=3
goto d
}
func Fn9062(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+4)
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
*_i32(a,uint32(l0)+4)=0
goto b
c:Fn13499(m,c)
a=m.M
d=m.ExcPending
if d==0{goto d
}
e:return
}
func Fn9107(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,c,e,a,f,g,h int32
_=g
d= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if d!=2{goto b
}
g=Fn13662(m,l1,l0+48,l0- -64)
b=m.M
h=m.ExcPending
if h!=0{goto a
}
return
b:c=2
Fn11502(m,c,c)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
a=0
Fn11503(m,1,a,a,a,a)
b=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn9152(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
b=Fn14000(m)
a=m.M
if b<0{*_i32(a,uint32(l1)+8)=2
return
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(b)
return
}
func Fn9452(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,b,e,f int32
c= *_i32(a,uint32(l2))
Fn9453(m,l0,l1,c,0,1)
a=m.M
d=m.ExcPending
if d!=0{return
}
b= *_i32(a,uint32(l0))
if b!=0{e= *_i32(a,uint32(b)+16)
f=0
*_u8(a,uint32(b+e)+20)=uint8(f)
}else{}
return
}
func Fn9465(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e,f int32
c= *_i32(a,uint32(l0)+28)
if c!=0{Fn11501(m)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
b= *(*int32)(unsafe.Add(a,_consts[76]))
e= *_i32(a,uint32(b)+140)
*_i32(a,uint32(b)+144)=e
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+12)=f
return
}
func Fn9483(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466748
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn9494(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466614
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn9503(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8466598
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn9515(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn10898(m,0,1,9523011,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn9522(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
_=e
c=int32(*(*uint8)(unsafe.Add(a,_consts[77])))
if c!=1{goto a
}
b=Fn10974(m,8663296,14,7388,0,112)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if b==0{goto a
}
e=Fn10975(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return 0
b:return 0
}
func Fn9573(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8467302
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn9604(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b,i int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-4))
g=Fn9677(m,f,1,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto d
}
b:return
c:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
d:b=0
Fn13876(m,b,9027041,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn9605(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,g,h,b,i int32
c= *_i32(a,uint32(l0)+28)
if c!=0{goto c
}
e= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(e-4))
g=Fn9677(m,f,0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g== -1{goto d
}
b:return
c:Fn11501(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
d:b=0
Fn13876(m,b,9027041,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
goto b
goto b
}
func Fn9686(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d,e,f,g int32
a=Fn11470(m,1,176)
b=m.M
c=m.ExcPending
if c!=0{goto a
}
d=0
*(*uint8)(unsafe.Add(b,uint32(a)+172))=uint8(d)
e=Fn9752(m,a,l0)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
Fn11415(m,a)
b=m.M
g=m.ExcPending
if g==0{return 0
}
a:return 0
b:return a
}
func Fn9743(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
if l0==0{return 0
}
c=1
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if d!=0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if e!=0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+28))
a=base.B2i32(f!=0)
}
}
return a
}
func Fn9762(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a int64
var c int32
a=base.I64_extend_i32_u(l2)*base.I64_extend_i32_u(l3)
if l2==0{goto a
}
if int64(uint64(a)>>32)!=0{*(*int32)(unsafe.Add(b,_consts[20]))=48
return 0
}
a:c=Fn38025(m,l1,base.I32_wrap_i64(a))
b=m.M
return c
}
func Fn9770(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,e,f,g,h,i,j,b,k,l,d int32
c=0
e=23633176
f= *(*int32)(unsafe.Add(a,_consts[78]))
if f==0{b=c
goto a
}
g= *(*int32)(unsafe.Add(a,_consts[79]))
if g==0{b=c
goto a
}
h= *(*int32)(unsafe.Add(a,_consts[80]))
if h==0{b=c
goto a
}
i= *(*int32)(unsafe.Add(a,_consts[81]))
if i==0{b=c
goto a
}
j= *(*int32)(unsafe.Add(a,_consts[82]))
b=base.B2i32(j!=0)
a:if b==1{goto b
}
d=10
c:return d
b:k=Fn9765(m,l0,l1,0,e)
a=m.M
l=m.ExcPending
if l==0{d=k
goto c
}
return 0
}
func Fn9825(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082236,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082236,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9826(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082268,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082268,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9827(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082252,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082252,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082204,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082204,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9829(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082220,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082220,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082284,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082284,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9831(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082188,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082188,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9832(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var q,r,g,s,h,c,t,b,i,j,k,l,d,n,o,e int32
var f,u,v,p,w int32
_=v
Fn9925(m,28082300,0)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if l1!=0{goto d
}
e:return 0
a:return 0
d:r= *_i32(a,uint32(l1)+16)
g=Fn11472(m,l1+20,r)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
h=Fn38007(m,g,9510910)
a=m.M
if h!=0{goto f
}
g:Fn11415(m,g)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto e
f:c=h
h:t=Fn37997(m,c)
a=m.M
b=c
b:i=b+1
j=int32(*_u8(a,uint32(b)))
if j==9{b=i
goto b
}
if j==32{b=i
goto b
}
k=c+t
l=k-1
if uint32(l)<=uint32(b){e=k
goto c
}
d=l
i:n=int32(*_u8(a,uint32(d)))
if base.B2i32(n!=32)&base.B2i32(n!=9)==0{goto j
}
e=d+1
c:f=0
*_u8(a,uint32(e))=uint8(f)
u=Fn37993(m,b)
a=m.M
v=Fn9923(m,28082300,f,u)
a=m.M
p=Fn38007(m,f,9510910)
a=m.M
if p!=0{c=p
goto h
}
goto g
j:o=d-1
if uint32(b)<uint32(o){d=o
goto i
}
e=b+1
goto c
}
func Fn9843(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto b
}
d=m.G0
m.G0=d-32
Fn10175(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[83]))
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=m.G0
m.G0=h+32
return
b:base.Wasm_trap_unreachable()
for{}
a:return
}
func Fn9855(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,l,n,o,p,q,g,b,h,c,i,v,w,j,r,s int32
var t,d,e,x,y,z,u,A,k int32
f=0
l= *_i32(a,uint32(l0)+72)
if l==f{k=f
goto b
}
n=l+20
o=Fn37997(m,l2)
a=m.M
if o==0{goto d
}
p=int32(*_u8(a,uint32(l2)))
if p!=0{goto e
}
t=n
f:d=t
e=0
a:x=Fn37838(m,e)
a=m.M
y=int32(*_u8(a,uint32(d)))
z=Fn37838(m,y)
a=m.M
u=x-z
g:if u!=0{k=f
goto b
}
A=0
*_u8(a,uint32(l1))=uint8(A)
k=1
b:return k
d:u=0
goto g
e:q=1
g=l2+q
b=n
h=o-q
c=p
h:i=int32(*_u8(a,uint32(b)))
if i==0{d=b
e=c
goto a
}
if h==0{d=b
e=c
goto a
}
if c!=i{goto i
}
c:j=1
r=b+j
s=int32(*_u8(a,uint32(g)))
if s!=0{g=g+j
b=r
h=h-j
c=s
goto h
}
t=r
goto f
i:v=Fn37838(m,c)
a=m.M
w=Fn37838(m,i)
a=m.M
if v!=w{d=b
e=c
goto a
}
goto c
goto c
}
func Fn9856(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,l,n,o,p,q,g,b,h,c,i,w,x,j,r,s int32
var t,d,e,y,z,A,u,v,k int32
f=0
l= *_i32(a,uint32(l0)+72)
if l==f{k=f
goto b
}
n=l+20
o=Fn37997(m,l2)
a=m.M
if o==0{goto d
}
p=int32(*_u8(a,uint32(l2)))
if p!=0{goto e
}
t=n
f:d=t
e=0
a:y=Fn37838(m,e)
a=m.M
z=int32(*_u8(a,uint32(d)))
A=Fn37838(m,z)
a=m.M
u=y-A
g:if u!=0{k=f
goto b
}
v=1
*_u8(a,uint32(l1))=uint8(v)
k=v
b:return k
d:u=0
goto g
e:q=1
g=l2+q
b=n
h=o-q
c=p
h:i=int32(*_u8(a,uint32(b)))
if i==0{d=b
e=c
goto a
}
if h==0{d=b
e=c
goto a
}
if c!=i{goto i
}
c:j=1
r=b+j
s=int32(*_u8(a,uint32(g)))
if s!=0{g=g+j
b=r
h=h-j
c=s
goto h
}
t=r
goto f
i:w=Fn37838(m,c)
a=m.M
x=Fn37838(m,i)
a=m.M
if w!=x{d=b
e=c
goto a
}
goto c
goto c
}
func Fn9938(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l0))
if uint32(l1)<uint32(c){d= *_i32(a,uint32(l0)+4)
e=int32(*_u8(a,uint32(d+int32(uint32(l1)>>3))))
b=e&(int32(1)<<(uint(l1&7)%32))
}else{b=0
}
return b
}
func Fn9950(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if 2<=uint32(b){c=b-2
*_i32(a,uint32(l0))=c
d= *_i32(a,uint32(l0)+8)
e=0
*_u8(a,uint32(d+c))=uint8(e)
}else{}
return
}
func Fn9957(m*base.Module,l0 int32){a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l0)+12)
b=d-1
*_i32(a,uint32(l0)+12)=b
if b==0{c= *_i32(a,uint32(l0)+8)
if c!=0{Fn38023(m,c)
a=m.M
}else{}
Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn9993(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,e,f,g,d int32
c= *_i32(a,uint32(l0)+8)
if c!=0{goto a
}
b:return 0
a:b=c
c:e= *_i32(a,uint32(b))
f=Fn37990(m,e,l1)
a=m.M
if f==0{goto d
}
d= *_i32(a,uint32(b)+12)
if d!=0{b=d
goto c
}
goto b
d:g= *_i32(a,uint32(b)+8)
return g
}
func Fn9994(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=l0+12
for{b= *(*int32)(unsafe.Add(c,uint32(a)))
if b!=0{a=b+16
continue
}
break
break
}
*(*int32)(unsafe.Add(c,uint32(a)))=l1
return
}
func Fn10013(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,d,f,b,c int32
*_i32(a,uint32(l0))=16
e= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+4)=e
d= *_i32(a,uint32(l0)+8)
if d!=0{Fn38023(m,d)
a=m.M
}else{}
f=Fn37997(m,l1)
a=m.M
b=f+1
c=Fn38022(m,b)
a=m.M
if c==0{}else{if b==0{}else{base.MemoryCopy(m,c,l1,b)
}
}
*_i32(a,uint32(l0)+8)=c
return
}
func Fn10021(m*base.Module,l0 int32){a:=m.M
var b,d,c,e,f int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto a
}
b:c= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(c)+4)
Fn38023(m,e)
a=m.M
Fn38023(m,c)
a=m.M
f= *_i32(a,uint32(l0))
Fn38023(m,f)
a=m.M
Fn38023(m,l0)
a=m.M
return
a:Fn9893(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn10029(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(c))
if d!=0{e= *_i32(a,uint32(c)+4)
base.MemoryFill(m,e,int32(0),d)
}else{}
f= *_i32(a,uint32(b)+16)
Fn9892(m,f)
a=m.M
g=m.ExcPending
if g!=0{return
}
return
}
func Fn10031(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c=Fn13254(m)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=c
b= *(*int32)(unsafe.Add(a,_consts[84]))
if b!=0{goto c
}
b:return
a:return
c:Fn9890(m,b,l1,7691)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
goto b
goto b
}
func Fn10039(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
c=int32(*(*uint8)(unsafe.Add(a,_consts[85])))
if c==0{d=int32(*_u8(a,uint32(b)+24))
e=Fn9916(m,d,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
*_i32(a,uint32(l0))=b+28
return 0
}
func Fn10044(m*base.Module){a:=m.M
var b,c,d,e int32
_=d
b=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if b==1{c= *(*int32)(unsafe.Add(a,_consts[87]))
d=Fn14042(m,c)
a=m.M
}else{}
*(*int64)(unsafe.Add(a,_consts[88]))=0
e=0
*(*uint8)(unsafe.Add(a,_consts[86]))=uint8(e)
return
}
func Fn10047(m*base.Module){a:=m.M
var b,c,d,e int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if b&4==0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[90]))
if c!=2{goto a
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[86])))
if d&1!=0{goto a
}
Fn10045(m)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn10061(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c int32
d=int32(*(*uint8)(unsafe.Add(a,_consts[89])))
if d&4!=0{b=1
*(*uint8)(unsafe.Add(a,_consts[91]))=uint8(b)
*(*int32)(unsafe.Add(a,_consts[92]))=b
c=3
}else{c=2
}
*_i32(a,uint32(l1)+8)=c
return
}
func Fn10092(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,c,k,d,s,b,f,t,l,n,u,v,g,e,w,o int32
var x,y,z,p,h,A,B,C,D,E,F,G,H,i,q int32
var r int64
_,_=C,F
j= *_i32(a,uint32(l1))
c=Fn38022(m,24)
a=m.M
r=0
*_i64(a,uint32(c)+4)=r
*_i32(a,uint32(c))=8479533
*_i64(a,uint32(c)+12)=r
*_i32(a,uint32(c)+20)=0
k= *_i32(a,uint32(j)+4)
d= *_i32(a,uint32(j)+8)
s=m.G0
b=s-16
m.G0=b
*_i32(a,uint32(b)+12)=0
if base.I32_popcnt(k)!=1{goto a
}
switch base.I32_ctz(k){case 0,1:goto c
case 2,3:goto d
case 4:goto e
default:}
a:G= *_i32(a,uint32(b)+12)
m.G0=b+16
Fn10076(m,c,G)
a=m.M
H=m.ExcPending
if H!=0{goto f
}
i=l0+12
g:q= *_i32(a,uint32(i))
if q!=0{i=q+16
goto g
}
*_i32(a,uint32(i))=c
return
e:D= *(*int32)(unsafe.Add(a,_consts[93]))
E=Fn37997(m,d)
a=m.M
F=Fn9889(m,D,d,E,b+12)
a=m.M
goto a
d:A= *(*int32)(unsafe.Add(a,_consts[94]))
B=Fn37997(m,d)
a=m.M
C=Fn9889(m,A,d,B,b+12)
a=m.M
goto a
c:f=Fn9867(m)
a=m.M
Fn9870(m,9582906,d,f,-1)
a=m.M
t= *(*int32)(unsafe.Add(a,_consts[95]))
l= *_i32(a,uint32(t))
if l==0{goto h
}
n= *_i32(a,uint32(f)+4)
u= *_i32(a,uint32(n)+4)
v=Fn37968(m,u)
a=m.M
g=l
i:e= *_i32(a,uint32(g))
w= *_i32(a,uint32(e)+32)
if w==v{goto j
}
k:p= *_i32(a,uint32(g)+8)
if p!=0{g=p
goto i
}
h=e
b: *_i32(a,uint32(b)+12)=h
Fn9868(m,f)
a=m.M
goto a
h:h=0
goto b
j:o= *_i32(a,uint32(e)+28)
x= *_i32(a,uint32(n))
y= *_i32(a,uint32(o)+16)
z=Fn37983(m,o+20,x,y)
a=m.M
if z==0{h=e
goto b
}
goto k
f:return
}
func Fn10172(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,d,b,h,f,c,i,j,k,l int32
var g,n,o,p,q,r,s,t,u,v int64
_=l
e=m.G0
d=e+ -64
m.G0=d
b=e+ -56
g=0
h=m.G0
f=16
c=h-f
m.G0=c
i=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
*_u8(a,uint32(b))=uint8(i)
j=int32(*(*uint16)(unsafe.Add(a,_consts[97])))
*_u16(a,uint32(b)+1)=uint16(j)
n= *(*int64)(unsafe.Add(a,_consts[98]))
*_i64(a,uint32(b)+4)=n
k= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(b)+12)=k
o= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
l=Fn37733(m,26781864,c)
a=m.M
p=int64(*_i32(a,uint32(c)+8))
q= *_i64(a,uint32(c))
r= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+32)=r
s= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b)+40)=s
t= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(b)+48)=t
u= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+24)=p+q*1000000000-u
m.G0=c+f
*_i32(a,uint32(l1)+8)=4
v=int64(*_u32(a,uint32(d)+12))
*_i64(a,uint32(l1))=v
m.G0=d- -64
return
}
func Fn10173(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,d,b,h,f,c,i,j,k,l int32
var g,n,o,p,q,r,s,t,u,v int64
_=l
e=m.G0
d=e+ -64
m.G0=d
b=e+ -56
g=0
h=m.G0
f=16
c=h-f
m.G0=c
i=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
*_u8(a,uint32(b))=uint8(i)
j=int32(*(*uint16)(unsafe.Add(a,_consts[97])))
*_u16(a,uint32(b)+1)=uint16(j)
n= *(*int64)(unsafe.Add(a,_consts[98]))
*_i64(a,uint32(b)+4)=n
k= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(b)+12)=k
o= *(*int64)(unsafe.Add(a,_consts[100]))
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(c)+8)=g
*_i64(a,uint32(c))=g
l=Fn37733(m,26781864,c)
a=m.M
p=int64(*_i32(a,uint32(c)+8))
q= *_i64(a,uint32(c))
r= *(*int64)(unsafe.Add(a,_consts[101]))
*_i64(a,uint32(b)+32)=r
s= *(*int64)(unsafe.Add(a,_consts[102]))
*_i64(a,uint32(b)+40)=s
t= *(*int64)(unsafe.Add(a,_consts[103]))
*_i64(a,uint32(b)+48)=t
u= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+24)=p+q*1000000000-u
m.G0=c+f
*_i32(a,uint32(l1)+8)=4
v=int64(*_u32(a,uint32(d)+16))
*_i64(a,uint32(l1))=v
m.G0=d- -64
return
}
func Fn10184(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,e,d int32
b=Fn38022(m,4)
a=m.M
c=Fn10209(m,l0,l1,l2)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
*_i32(a,uint32(b))=c
if c!=0{d=b
}else{Fn38023(m,b)
a=m.M
d=0
}
return d
}
func Fn10196(m*base.Module,l0 int32){a:=m.M
var d,e,b,f,c,g int32
d= *_i32(a,uint32(l0))
Fn9883(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(b)+12)
Fn38023(m,f)
a=m.M
Fn38023(m,b)
a=m.M
*_i32(a,uint32(l0))=0
c= *_i32(a,uint32(l0)+8)
if c!=0{goto c
}
b:Fn38023(m,l0)
a=m.M
return
a:return
c:Fn9893(m,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn10217(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,c,g,h int32
d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+16)
b=e-1
if uint32(b)<=11{f= *_i32(a,uint32(b<<2)+uint32(_consts[105]))
c=f
}else{c=9844351
}
g=Fn10215(m,c,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn10287(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var q,d,r,j,e,k,b,c,l,s,t,n,f,o,g,h int32
var u,v int32
var p,w,x,i,y int64
_,_=q,w
q=28085400
p= *_i64(a,uint32(l1)+8)
if p==0{goto d
}
i=p
e:d= *(*int32)(unsafe.Add(a,_consts[106]))
r= *(*int32)(unsafe.Add(a,_consts[107]))
j= *_i32(a,uint32(d+(r|base.I32_wrap_i64(i))<<2))
if j== -1{goto f
}
e=j+d
k= *_i32(a,uint32(e)+24)
if k==l1{g=e
goto b
}
b=e
c=k
g:y= *_i64(a,uint32(b)+16)
if y!=i{goto a
}
if c==0{goto a
}
l= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l1)+16)
if l!=s{goto a
}
t=Fn37983(m,c+20,l1+20,l)
a=m.M
if t==0{g=b
goto b
}
a:n= *_i32(a,uint32(b)+12)
if n== -1{goto h
}
f=n+d
o= *_i32(a,uint32(f)+24)
if o!=l1{b=f
c=o
goto g
}
g=f
b:h=g
c:if h==0{goto i
}
if l3!=0{goto j
}
k:return 0
d:w=Fn13772(m,l1)
a=m.M
x= *_i64(a,uint32(l1)+8)
i=x
goto e
f:h=0
goto c
h:h=0
goto c
i:u=Fn13568(m,l0,l1,l2,l3)
a=m.M
v=m.ExcPending
if v==0{return u
}
return 0
j: *_i32(a,uint32(l3)+8)=0
*_i64(a,uint32(l3))=0
goto k
}
func Fn10291(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8678770
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn10327(m*base.Module,l0 int32){a:=m.M
var b,c,e,d,f int32
b=l0-8
c= *_i32(a,uint32(b))
if c!=0{goto a
}
b:Fn13601(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return
a:Fn16088(m,c)
a=m.M
e=m.ExcPending
if e==0{d=0
*_i32(a,uint32(l0-4))=d
*_i32(a,uint32(b))=d
goto b
}
c:return
}
func Fn10328(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
Fn9005(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+4))=9066992
*(*int32)(unsafe.Add(b,uint32(a)))=8658477
Fn9007(m,2,a)
b=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn9008(m)
b=m.M
f=m.ExcPending
if f==0{m.G0=a+16
return
}
a:return
}
func Fn10390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,d,e,f,g,h,i,j,k,b,l int32
c= *_i32(a,uint32(l0)+32)
d= *_i32(a,uint32(l3)+12)
e= *_i32(a,uint32(d)+100)
f= *_i32(a,uint32(e)+68)
g= *_i32(a,uint32(f)+8)
if c!=g{goto a
}
b=l0
b:Fn1735(m,b,l1,l2)
a=m.M
l=m.ExcPending
if l!=0{goto c
}
return
a:h= *_i32(a,uint32(l2)+4)
i= *_i32(a,uint32(h))
j=Fn15415(m,l0,i,1)
a=m.M
k=m.ExcPending
if k==0{b=j
goto b
}
c:return
}
func Fn10449(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,f,b,j,c,g,k,h,i,l,e int32
d=0
f= *_i32(a,uint32(l0))
if f==d{e=d
}else{b= *_i32(a,uint32(f))
if b==0{e=d
}else{j=m.G0
c=j-16
m.G0=c
g= *_i32(a,uint32(b)+36)
if g!=0{h=g
}else{k= *_i32(a,uint32(b)+32)
h=k
}
i=Fn37517(m,h,c+12,0,b+8)
a=m.M
if l1==0{}else{if i==0{}else{l= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l1))=l
}
}
m.G0=c+16
e=i
}
}
return e
}
func Fn10552(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
a=23656528
b=1
a:if l0==b{e=a
goto b
}
c=a+28
d= *(*int32)(unsafe.Add(f,uint32(c)))
if d!=0{a=c
b=d
goto a
}
e=0
b:return e
}
func Fn10577(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=0
*_i32(a,uint32(l0)+513)=b
*_u8(a,uint32(l0))=uint8(b)
*_i32(a,uint32(l0)+520)=b
*_u16(a,uint32(l0)+517)=uint16(b)
Fn13518(m,l0+524)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn10583(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+844)
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn10589(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+40)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10594(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+24)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10595(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10598(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+4)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10606(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10616(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+860)
f= *_i32(a,uint32(e))
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10645(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+840)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn10666(m*base.Module,l0 int32){a:=m.M
var b,c,d int64
b= *_i64(a,uint32(l0)+16)
*(*int64)(unsafe.Add(a,_consts[108]))=b
c= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[109]))=c
d= *_i64(a,uint32(l0))
*(*int64)(unsafe.Add(a,_consts[110]))=d
return
}
func Fn10674(m*base.Module,l0 int32){a:=m.M
var b int32
var c,d int64
b= *_i32(a,uint32(l0)+16)
*(*int32)(unsafe.Add(a,_consts[111]))=b
c= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[112]))=c
d= *_i64(a,uint32(l0))
*(*int64)(unsafe.Add(a,_consts[113]))=d
return
}
func Fn10676(m*base.Module,l0 int32){a:=m.M
var b,c,d int64
b= *_i64(a,uint32(l0)+16)
*(*int64)(unsafe.Add(a,_consts[114]))=b
c= *_i64(a,uint32(l0)+8)
*(*int64)(unsafe.Add(a,_consts[115]))=c
d= *_i64(a,uint32(l0))
*(*int64)(unsafe.Add(a,_consts[116]))=d
return
}
func Fn10699(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=Fn15024(m,l0,a+12,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return base.B2i32(d!=0)
}
func Fn10766(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(d){*_i32(a,uint32(l0)+8)=b+1
e= *_i32(a,uint32(l0))
c=e+b*112
}else{c=0
}
return c
}
func Fn10875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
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
h:if 4096<=e{goto i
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
i: *(*int64)(unsafe.Add(c,_consts[117]))=e
u=0
goto j
}
func Fn10926(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,j,k,c,f,l,n,g,h,o,p,b,i,q int32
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
o=Fn13678(m,l1+20,h,8746113,h)
a=m.M
if o!=0{goto b
}
b=1
a:if b==0{goto h
}
i: *_u8(a,uint32(l2+l3))=uint8(b)
return 0
c:b=0
goto a
d:e=4
j=Fn13678(m,l1+20,e,8879606,e)
a=m.M
if j!=0{k= *_i32(a,uint32(l1)+16)
c=k
goto e
}
b=1
goto a
b:p=Fn37968(m,l1+20)
a=m.M
b=base.B2i32(p!=0)
goto a
f:f=3
l=Fn13678(m,l1+20,f,8578816,f)
a=m.M
if l!=0{n= *_i32(a,uint32(l1)+16)
g=n
goto g
}
b=1
goto a
h:i=0
Fn10898(m,i,8192,9045354,i)
a=m.M
q=m.ExcPending
if q==0{goto i
}
return 0
}
func Fn10939(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var d,e,a,b int32
if l1!=0{goto a
}
b:if l5==32{goto c
}
a=0
d:b=a
e:return b
a:d= *(*int32)(unsafe.Add(c,uint32(l1)+16))
e=Fn37997(m,l1+20)
c=m.M
if d!=e{b= -1
goto e
}
goto b
c:a= -1
goto d
}
func Fn10997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l0))
b= *_i32(a,uint32(c))
d=int32(*_u8(a,uint32(b)+4))
if d&64==0{e= *_i32(a,uint32(b))
*_i32(a,uint32(b))=e+1
}else{}
Fn11570(m,l1,b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return 0
}
func Fn10999(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g,h,i int32
_=h
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0))
e=Fn11000(m,d,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g= *_i32(a,uint32(l1))
h=Fn13301(m,g,e)
a=m.M
i=m.ExcPending
if i==0{m.G0=b+16
return 0
}
a:return 0
}
func Fn11029(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l0
Fn13516(m,28086332,a+8)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn11030(m*base.Module,l0 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l0
Fn13523(m,28086332,8512,a+12)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn11031(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0))
m.T0[g].(func(*base.Module,int32,int32))(m,e,f)
a=m.M
h=m.ExcPending
if h!=0{return
}
i=m.G0
m.G0=i+32
return
}
}
func Fn11033(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn11054(m*base.Module,l0 int32){a:=m.M
var b,d,e,c,f int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)+4))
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
if f!=0{goto b
}
a:return
b:return
}
func Fn11062(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,u,k,l,v,n,d,h,o,p,q,i,b,c,w int32
var r,s,x,j,y,t,e,z,A,B,C,D,E,F int32
f=0
d:g=f+1
u=int32(*_u8(a,uint32(l0+f)))
if u==32{f=g
goto d
}
if g==1{goto b
}
k=1
l=l0+g-k
v=Fn37997(m,l)
a=m.M
n=v+k
if n==0{goto b
}
base.MemoryCopy(m,l0,l,n)
b:d=l0
e:h=int32(*_u8(a,uint32(d)))
switch h-32{case 0,14:goto f
case 1,2,3,4,5,6,7,8,9,10,11,12,13:goto a
default:}
if h!=91{goto g
}
o=0
h:if o!=0{goto a
}
p=Fn37988(m,l0,91)
a=m.M
if p!=0{goto i
}
j:C=Fn37997(m,l0)
a=m.M
D=Fn13251(m,28086272,l0,C)
a=m.M
if D==0{goto k
}
l:F= *(*int32)(unsafe.Add(a,_consts[119]))
return base.B2i32(F==0)
a:d=d+1
goto e
f:B=95
*_u8(a,uint32(d))=uint8(B)
goto a
g:o=h
goto h
i:q=p
m:i=q+1
b=0
n:c=b+i
w=int32(*_u8(a,uint32(c)))
r=w-9
if 23<uint32(r){goto c
}
if int32(1)<<(uint(r)%32)&8388627==0{goto c
}
b=b+1
goto n
o:A=0
*_u8(a,uint32(e))=uint8(A)
goto j
p:s=Fn37988(m,c,93)
a=m.M
if s!=0{goto q
}
x=Fn37997(m,c)
a=m.M
j=x+i+b
r:if b!=0{goto s
}
e=j
t:z=int32(*_u8(a,uint32(e)))
if z==91{q=e
goto m
}
goto o
c:goto p
q:j=s+1
goto r
s:y=Fn37997(m,c)
a=m.M
t=y+1
if t!=0{goto u
}
v:e=j-b
goto t
u:base.MemoryCopy(m,i,c,t)
goto v
k:Fn11035(m,l0,l1,28086440)
a=m.M
E=m.ExcPending
if E==0{goto l
}
return 0
}
func Fn11077(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b=int32(*(*uint8)(unsafe.Add(a,_consts[120])))
if b==1{goto b
}
a: *(*int32)(unsafe.Add(a,_consts[122]))=l1
*(*int32)(unsafe.Add(a,_consts[123]))=l0
c:return
b:c= *(*int32)(unsafe.Add(a,_consts[121]))
if c!=0{goto c
}
goto a
goto a
}
func Fn11088(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d=Fn11087(m,l0,l1,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn11101(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,g,h,a int32
c= -1
d= *(*int32)(unsafe.Add(b,uint32(l0)+20))
if d==0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(d)))
if e==0{a=c
}else{f=1
g= *(*int32)(unsafe.Add(b,uint32(e)+24))
if uint32(g)<=uint32(f){h=f
}else{h=g
}
a=h
}
}
return a
}
func Fn11106(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=e
if 0<=l1{goto a
}
b: *_i32(a,uint32(l0)+8)=3
return
c:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+24)
e=m.T0[d].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto d
}
return
a:b=int32(*_u8(a,uint32(l0)+16))
if b&1!=0{goto c
}
goto b
d:return
}
func Fn11114(m*base.Module,l0 int32)int32{c:=m.M
var b,d,e,f,g,a int32
b= -1
if l0==0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d==0{a=b
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(d)))
if e==0{a=b
goto a
}
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
a=f
a:return a
b:return 0
}
func Fn11138(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c=0
*_i32(a,uint32(b)+48)=c
d= *_i32(a,uint32(b)+56)
if d==c{goto a
}
Fn11415(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(b)+56)=0
a:return 0
b:return 0
}
func Fn11154(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,g,a int32
c= -1
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
if d==0{a=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(d)))
if e==0{a=c
goto a
}
f=Fn11219(m,e,l1)
b=m.M
g=m.ExcPending
if g!=0{goto b
}
a=f
a:return a
b:return 0
}
func Fn11202(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l1)+156)=l0
b=int32(*_u16(a,uint32(l1)+80))
c=b|16
*_u16(a,uint32(l1)+80)=uint16(c)
d= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l1)+100)=d|128
return
}
func Fn11210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c= *_i32(a,uint32(b))
m.T0[c].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32))(m,l0,l1,l2,l3,l4,l5,l6,0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn11226(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,c,d,g,e int32
f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f)+32)
if b!=0{goto a
}
b:e= -2
c:return e
a:if l1!=0{goto d
}
c=1
e:d=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,14,c,0)
a=m.M
g=m.ExcPending
if g!=0{goto f
}
if d!= -2{e=d
goto c
}
goto b
d:c=2
goto e
f:return 0
}
func Fn11244(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0)+8)
d=Fn37997(m,l1)
a=m.M
b=Fn13251(m,c,l1,d)
a=m.M
if b==0{return 0
}
e= *_i32(a,uint32(b))
f=Fn37997(m,l2)
a=m.M
g=Fn13251(m,e,l2,f)
a=m.M
return g
}
func Fn11371(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f,g int32
d=int32(*_u8(a,uint32(l0)+9))
if d==0{goto a
}
b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{goto a
}
f= *_i32(a,uint32(l0))
Fn13802(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
}
func Fn11375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
var e int64
c=int32(*_u8(a,uint32(l1)+8))
if c==6{d= *_i32(a,uint32(l1))
e=int64(*_u32(a,uint32(d)+16))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=e
b=0
}else{b= -1
}
return b
}
func Fn11515(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d= *(*int32)(unsafe.Add(b,_consts[124]))
Fn11512(m,d,l0,l1,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn11534(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn11535(m,l0,l1,a+12,2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn11538(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn11535(m,l0,l1,a+12,0)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn11558(m*base.Module,l0 int32,l1 int64,l2 int64){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=4
*(*int64)(unsafe.Add(b,uint32(a)))=l2
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13303(m,d,l1,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11560(m*base.Module,l0 int32,l1 int64,l2 int32){b:=m.M
var d,a,c,e,f,g int32
_=f
d=m.G0
a=d-16
m.G0=a
if l2!=0{c=3
}else{c=2
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn13303(m,e,l1,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn11561(m*base.Module,l0 int32,l1 int64,l2 float64){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=5
*(*float64)(unsafe.Add(b,uint32(a)))=l2
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13303(m,d,l1,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11565(m*base.Module,l0 int32,l1 int64){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=4
*(*int64)(unsafe.Add(b,uint32(a)))=l1
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13301(m,d,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11567(m*base.Module,l0 int32,l1 int32){b:=m.M
var d,a,c,e,f,g int32
_=f
d=m.G0
a=d-16
m.G0=a
if l1!=0{c=3
}else{c=2
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=Fn13301(m,e,a)
b=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=a+16
return
}
func Fn11568(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=265
*(*int32)(unsafe.Add(b,uint32(a)))=l1
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13301(m,d,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11569(m*base.Module,l0 int32,l1 float64){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=5
*(*float64)(unsafe.Add(b,uint32(a)))=l1
d= *(*int32)(unsafe.Add(b,uint32(l0)))
e=Fn13301(m,d,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11593(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
b=1
c= *_i32(a,uint32(l0))
e=int32(*_u8(a,uint32(c)))
if e==b{goto b
}
a:d=0
c:return d
b:f= *_i32(a,uint32(c)+60)
if f==l1{d=b
goto c
}
goto a
goto a
}
func Fn11623(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
var g int64
_=e
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l1)+8))
*(*int32)(unsafe.Add(b,uint32(a)+8))=d
g= *(*int64)(unsafe.Add(b,uint32(l1)))
*(*int64)(unsafe.Add(b,uint32(a)))=g
e=Fn11612(m,l0,a,0)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11624(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var d,a,e,f int32
var c int64
_=e
d=m.G0
a=d-16
m.G0=a
c=0
*(*int64)(unsafe.Add(b,uint32(a)))=c
*(*int64)(unsafe.Add(b,uint32(a)+8))=c
e=Fn11611(m,l0,l1,l2,1,0,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn11628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+8))=4
*(*int64)(unsafe.Add(b,uint32(a)))=l3
Fn11627(m,l0,l1,l2,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn11629(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var d,a,b,e int32
d=m.G0
a=d-16
m.G0=a
if l3!=0{b=3
}else{b=2
}
*(*int32)(unsafe.Add(c,uint32(a)+8))=b
Fn11627(m,l0,l1,l2,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn11642(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
if l1!=0{b= *(*int64)(unsafe.Add(a,_consts[125]))
*_i64(a,uint32(l1))=base.I64_rotl(b,int64(32))
}else{}
*(*int32)(unsafe.Add(a,_consts[125]))=l0
*(*int32)(unsafe.Add(a,_consts[126]))=1
return
}
func Fn11659(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=Fn11658(m,l0&65535,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn11722(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[76]))
e=Fn11416(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn11723(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[127]))
e=m.T0[d].(func(*base.Module)int32)(m)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(e)
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn11823(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f,g int32
c= *_i32(a,uint32(l0))
d= *(*int32)(unsafe.Add(a,_consts[128]))
b=m.T0[d].(func(*base.Module,int32)int32)(m,c)
a=m.M
e=m.ExcPending
if e!=0{return
}
*_i32(a,uint32(l0))=b
f=int32(*_u8(a,uint32(b)+4))
if f&64!=0{g=0
*_u8(a,uint32(l0)+9)=uint8(g)
}else{}
return
}
func Fn11835(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
var f int64
c=m.G0
a=c-16
m.G0=a
f= *(*int64)(unsafe.Add(b,uint32(l0)))
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
d=Fn11832(m,a+8,0)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn11997(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+28))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module))(m)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn12004(m*base.Module,l0 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module))(m)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn12013(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,c,g,b int32
a=0
if l0==a{b=a
}else{if l1==0{b=a
}else{e= *(*int32)(unsafe.Add(d,uint32(l0)+20))
if uint32(e)<uint32(l1){b=a
}else{f= *(*int32)(unsafe.Add(d,uint32(l0)+28))
c=20
g= *(*int32)(unsafe.Add(d,uint32(f+l1*c-c)))
b=g+c
}
}
}
return b
}
func Fn12019(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f int32
c=0
d=m.G0
a=d-16
m.G0=a
*(*uint8)(unsafe.Add(b,uint32(a)+15))=uint8(c)
e=Fn12018(m,l0,l1,a+15)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
return e
}
func Fn12032(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g int32
_,_=d,f
c=Fn37997(m,l0)
a=m.M
d=Fn12031(m,l0,c,0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[129]))
if b!=0{goto c
}
b:return
a:return
c:f=Fn11966(m,b,1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn12033(m*base.Module,l0 int64){a:=m.M
var b,c int64
var d int32
*(*int64)(unsafe.Add(a,_consts[130]))=l0
if 0<l0{b=2147483647
if uint64(b)<=uint64(l0){c=b
}else{c=l0
}
m.Gophper.Set_timeout(m,base.I32_wrap_i64(c))
a=m.M
}else{}
d=0
*(*uint8)(unsafe.Add(a,_consts[131]))=uint8(d)
return
}
func Fn12053(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
Fn13876(m,0,8610604,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn12065(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var b,d,e,a int32
b=0
if base.I32_popcnt(l0)!=1{a=b
goto a
}
switch base.I32_ctz(l0){case 0:goto b
case 1,2,3:goto c
default:a=b
}
a:return a
c:e= *(*int32)(unsafe.Add(c,uint32(l1)))
a=l2+e
goto a
b:d= *(*int32)(unsafe.Add(c,uint32(l1)))
return d
}
func Fn12107(m*base.Module,l0 int32){a:=m.M
var c,d,b,e int32
c=int32(*_u8(a,uint32(l0)+4))
if c&64!=0{goto a
}
d= *_i32(a,uint32(l0))
b=d-1
*_i32(a,uint32(l0))=b
if b!=0{goto a
}
Fn13315(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn12142(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
_=c
*_i32(a,uint32(l0))=l1
b= *(*int32)(unsafe.Add(a,_consts[132]))
c=Fn11991(m,b,0,8698476,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+e)+8)=0
f= *_i32(a,uint32(l0))
return f
}
func Fn12347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g int32
var h int64
_=h
b=int32(*_u8(a,uint32(l0)+8))
if b==6{goto b
}
Fn12279(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return
b:c=int32(*_u8(a,uint32(l2)+26))
if c==0{goto c
}
h=Fn13168(m,l1,2,l3)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn12066(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
c:Fn12288(m)
a=m.M
d=m.ExcPending
if d==0{return
}
a:return
}
func Fn12375(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,c,f int32
var g int64
d= *_i32(a,uint32(l1)+4)
b=l0+d
g= *_i64(a,uint32(b))
e= *_i32(a,uint32(l1)+12)
c=l0+e
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=f
*_i64(a,uint32(c))=g
return l1+28
}
func Fn12524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
*_i32(a,uint32(l0))=l1
c= *_i32(a,uint32(l1)+12)
d=Fn13254(m)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
b=l0+c
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=d
return l1+28
}
func Fn12582(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn11496(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+e)+8)=1
f= *_i32(a,uint32(l0))
return f+28
}
func Fn12605(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12598(m,l0+b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12626(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12619(m,l0+b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12648(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12640(m,l0+b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+8)
c=int32(*_u8(a,uint32(l0+b)+8))
if c==0{goto a
}
b:e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+e)+8)=1
f= *_i32(a,uint32(l0))
return f+28
a:Fn12086(m,l0)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return 0
}
func Fn12705(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12700(m,l0+b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12721(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c= *_i32(a,uint32(l1)+8)
Fn12716(m,l0+b,l0+c,8,l1,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l0))
return e+28
}
func Fn12726(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if c!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn13523(m,28093036,8791,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *_i32(a,uint32(l0))
b=e
c:return b+28
a:b=l1
goto c
b:return 0
}
func Fn12727(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+44))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn12728(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if c!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn13523(m,28093036,8792,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *_i32(a,uint32(l0))
b=e
c:return b+28
a:b=l1
goto c
b:return 0
}
func Fn12729(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+48))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn12730(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
if c!=0{goto a
}
*_i32(a,uint32(l0))=l1
Fn13523(m,28093036,8793,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *_i32(a,uint32(l0))
b=e
c:return b+28
a:b=l1
goto c
b:return 0
}
func Fn12731(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+52))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn12741(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l1)+4)
c=Fn12035(m,0,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+e))=c
f= *_i32(a,uint32(l0))
return f+28
}
func Fn13025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,c int32
_=e
b= *_i32(a,uint32(l0)+4)
d=int32(*_u8(a,uint32(b)+27))
if d&4!=0{goto a
}
c=l1
b:return c+28
a: *_i32(a,uint32(l0))=l1
e=Fn12110(m,b)
a=m.M
f=m.ExcPending
if f==0{g= *_i32(a,uint32(l0))
c=g
goto b
}
return 0
}
func Fn13026(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
c=Fn13345(m,28089216,1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=c
return l1+28
}
func Fn13049(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f int64
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0+c))
f=int64(*_u32(a,uint32(d)+24))
e= *_i32(a,uint32(l1)+12)
b=l0+e
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=f
return l1+28
}
func Fn13072(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(e))
if f==g{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if f==g{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13078(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(e))
if base.F64_eq(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13081(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_eq(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13084(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(e))
if f==g{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13085(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if f==g{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13086(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(e))
if base.F64_ne(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13087(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_ne(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13098(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if f<g{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13101(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(e))
if f<g{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13104(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if f<g{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13107(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_lt(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13110(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(e))
if base.F64_lt(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13113(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_lt(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if g<f{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13119(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(e))
if g<f{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13122(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g int64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_i64(a,uint32(l0+e))
if g<f{b=2
}else{b=3
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13125(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_le(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13128(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(e))
if base.F64_le(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13131(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b int32
var f,g float64
c= *_i32(a,uint32(l1)+12)
d= *_i32(a,uint32(l1)+4)
f= *_f64(a,uint32(l0+d))
e= *_i32(a,uint32(l1)+8)
g= *_f64(a,uint32(l0+e))
if base.F64_le(f,g)!=0{b=3
}else{b=2
}
*_i32(a,uint32(l0+c)+8)=b
return l1+28
}
func Fn13146(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
var e int64
c= *_i32(a,uint32(l1)+4)
e= *_i64(a,uint32(c))
d= *_i32(a,uint32(l1)+12)
b=l0+d
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=e
return l1+28
}
func Fn13147(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
var e int64
c= *_i32(a,uint32(l1)+4)
e= *_i64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+12)
b=l0+d
*_i32(a,uint32(b)+8)=4
*_i64(a,uint32(b))=e
return l1+28
}
func Fn13148(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
var e float64
c= *_i32(a,uint32(l1)+4)
e= *_f64(a,uint32(c))
d= *_i32(a,uint32(l1)+12)
b=l0+d
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=e
return l1+28
}
func Fn13149(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
var e float64
c= *_i32(a,uint32(l1)+4)
e= *_f64(a,uint32(l0+c))
d= *_i32(a,uint32(l1)+12)
b=l0+d
*_i32(a,uint32(b)+8)=5
*_f64(a,uint32(b))=e
return l1+28
}
func Fn13150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e int32
var f int64
b= *_i32(a,uint32(l1)+4)
f= *_i64(a,uint32(b))
d= *_i32(a,uint32(l1)+12)
c=l0+d
e= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=e
*_i64(a,uint32(c))=f
return l1+28
}
func Fn13159(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c,f int32
var g int64
b= *_i32(a,uint32(l1)+4)
g= *_i64(a,uint32(b))
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l1)+12)
c=d+e
f= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+8)=f
*_i64(a,uint32(c))=g
return l1+28
}
func Fn13165(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
if l0!=150{*(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[134])))=l1
if l1!=0{a= -106
}else{a=l0
}
*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[135])))=uint8(a)
}else{}
return
}
func Fn13174(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
c=28093036
a:a= *(*int32)(unsafe.Add(b,uint32(c)))
if a==0{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
e=Fn37990(m,d,l0)
b=m.M
if e!=0{c=a
goto a
}
return a+8
b:return 0
}
func Fn13201(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f,g int32
c=m.G0
b=c-16
m.G0=b
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(e)+4)
*_i32(a,uint32(b))=f
Fn13876(m,0,9040018,b)
a=m.M
g=m.ExcPending
if g!=0{return
}
m.G0=b+16
return
}
func Fn13212(m*base.Module,l0 int32)int32{a:=m.M
var c,b,e,d int32
c= *_i32(a,uint32(l0)+4)
if c==0{goto a
}
d=c
b:return d
a:b=Fn11454(m,4096)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l0
*_i32(a,uint32(l0)+4)=b
d=b
goto b
}
return 0
}
func Fn13239(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c,e int32
a=Fn11448(m)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
c=0
base.MemoryFill(m,a,c,int32(208))
*(*int32)(unsafe.Add(b,uint32(a)+140))=c
*(*int32)(unsafe.Add(b,uint32(a)+128))=c
*(*int64)(unsafe.Add(b,uint32(a)+112))= -1
Fn13598(m,a,l0)
b=m.M
e=m.ExcPending
if e==0{return a
}
a:return 0
}
func Fn13413(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,g,b,d int32
e= *(*int32)(unsafe.Add(a,_consts[136]))
c=Fn13251(m,e,l0,l1)
a=m.M
if c!=0{f= *_i32(a,uint32(c))
g= *_i32(a,uint32(f)+20)
b=g
}else{b=0
}
if b!=0{d=b+20
}else{d=0
}
return d
}
func Fn13416(m*base.Module,l0 int32)int32{a:=m.M
var j,e,t,k,f,l,b,c,n,u,v,o,g,p,h,d int32
var w,q,x,r int32
var s,y,z,i,A int64
_=y
j= *(*int32)(unsafe.Add(a,_consts[136]))
s= *_i64(a,uint32(l0)+8)
if s==0{goto d
}
i=s
e:e= *_i32(a,uint32(j)+16)
t= *_i32(a,uint32(j)+12)
k= *_i32(a,uint32(e+(t|base.I32_wrap_i64(i))<<2))
if k== -1{goto f
}
f=k+e
l= *_i32(a,uint32(f)+24)
if l==l0{h=f
goto b
}
b=f
c=l
g:A= *_i64(a,uint32(b)+16)
if A!=i{goto a
}
if c==0{goto a
}
n= *_i32(a,uint32(c)+16)
u= *_i32(a,uint32(l0)+16)
if n!=u{goto a
}
v=Fn37983(m,c+20,l0+20,n)
a=m.M
if v==0{h=b
goto b
}
a:o= *_i32(a,uint32(b)+12)
if o== -1{goto h
}
g=o+e
p= *_i32(a,uint32(g)+24)
if p!=l0{b=g
c=p
goto g
}
h=g
b:d=h
c:if d==0{goto i
}
w= *_i32(a,uint32(d))
q= *_i32(a,uint32(w)+20)
x= *(*int32)(unsafe.Add(a,_consts[137]))
if q!=0{goto j
}
r=x
k:return r
d:y=Fn13772(m,l0)
a=m.M
z= *_i64(a,uint32(l0)+8)
i=z
goto e
f:d=0
goto c
h:d=0
goto c
i:return 0
j:r=q
goto k
}
func Fn13462(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+64)
f= *_i32(a,uint32(e))
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn13491(m*base.Module,l0 int32)int32{a:=m.M
var n,o,f,p,q,g,r,h,s,i,j,b,t,k,d,e int32
var u,v,l int32
var c,w,x int64
_=o
n=int32(*_u8(a,uint32(l0)+15))
if n&64!=0{goto e
}
l=l0
f:return l
e:o=28089768
c=int64(*_u32(a,uint32(l0)+8))
f=0
p=int32(*(*uint8)(unsafe.Add(a,_consts[138])))
if p&4!=0{goto g
}
h= *(*int32)(unsafe.Add(a,_consts[139]))
s= *(*int32)(unsafe.Add(a,_consts[140]))
i= *_i32(a,uint32(h+(s|base.I32_wrap_i64(c))<<2))
if i== -1{d=f
goto a
}
j=i
h:b=j+h
x= *_i64(a,uint32(b)+16)
if x!=c{goto b
}
t= *_i32(a,uint32(b)+24)
if t!=0{goto b
}
e=b
c:u= *_i32(a,uint32(e))
v= *_i32(a,uint32(u))
l=v
goto f
a:e=d
goto c
g:w=int64(*(*uint32)(unsafe.Add(a,_consts[141])))
if uint64(c)<uint64(w){goto i
}
j:e=0
goto c
i:q= *(*int32)(unsafe.Add(a,_consts[139]))
g=q+base.I32_wrap_i64(c)<<4
r=int32(*_u8(a,uint32(g)+8))
if r!=0{d=g
goto a
}
goto j
d:d=f
goto a
b:k= *_i32(a,uint32(b)+12)
if k!= -1{j=k
goto h
}
goto d
goto d
}
func Fn13499(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
var f int64
_=d
c= *_i32(a,uint32(l0))
b=c-1
*_i32(a,uint32(l0))=b
if b!=0{goto a
}
f= *_i64(a,uint32(l0)+8)
d=Fn13312(m,28089512,f)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
a:return
b:return
}
func Fn13510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+12)
e= *_i32(a,uint32(l1))
if d==e{goto a
}
c=0
b:return c
a:Fn13319(m,28089568,9885,b+16)
a=m.M
f=m.ExcPending
if f==0{c=1
goto b
}
return 0
}
func Fn13527(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b,e int32
if l1!=0{a=l1
}else{a=l0+24
}
d= *(*int32)(unsafe.Add(c,uint32(a)))
if d==0{return 0
}
b= *(*int32)(unsafe.Add(c,uint32(d)))
*(*int32)(unsafe.Add(c,uint32(a)))=b
if b!=0{e=b+8
}else{e=0
}
return e
}
func Fn13540(m*base.Module,l0 int32)int32{a:=m.M
var d,e,f,b,g,h,c int32
d= *_i32(a,uint32(l0)+12)
if 1073741824<=uint32(d){goto a
}
b= *_i32(a,uint32(l0)+24)
if b!=0{goto b
}
g=Fn13538(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
c=g
d:return c
a:e=Fn13497(m,l0)
a=m.M
f=m.ExcPending
if f==0{return e
}
c:return 0
b:c=b
goto d
}
func Fn13565(m*base.Module,l0 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13876(m,0,8422468,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13617(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+56))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn13622(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+60))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn13632(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,d,e,a,f,g int32
c=m.G0
d=m.G4
if c-d<65536{goto a
}
e=m.G0
m.G0=e-32
a= *(*int32)(unsafe.Add(b,uint32(l0)+40))
if a!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:m.T0[a].(func(*base.Module,int32))(m,l1)
b=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn13643(m*base.Module,l0 int32){a:=m.M
var c,d,e int32
var b float64
c=int32(*_u8(a,uint32(l0)+8))
if c!=5{goto a
}
b= *_f64(a,uint32(l0))
if base.F64_eq(b,b)!=0{goto a
}
Fn13644(m,1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:Fn13803(m,l0)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+8)=1
return
}
b:return
}
func Fn13644(m*base.Module,l0 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[142])))
*(*int32)(unsafe.Add(b,uint32(a)))=d
Fn13870(m,2,8614774,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13648(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
b=Fn13649(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return base.B2i32(b!=0)
a:return 0
b:Fn13803(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=b
f= *_i32(a,uint32(b)+4)
if f&64!=0{goto d
}
c=262
e: *_i32(a,uint32(l0)+8)=c
goto c
d:c=6
goto e
}
func Fn13652(m*base.Module,l0 float64){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*float64)(unsafe.Add(b,uint32(a)+8))=l0
*(*int32)(unsafe.Add(b,uint32(a)))= -1
Fn13870(m,8192,8745268,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn13653(m*base.Module,l0 float64){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*float64)(unsafe.Add(b,uint32(a)+8))=l0
*(*int32)(unsafe.Add(b,uint32(a)))= -1
Fn13870(m,2,9049688,a)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn13679(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{l:=m.M
var n,b,c,d,e,g,h,i,f,j,a,k int32
if l0==l2{goto b
}
n=base.B2i32(uint32(l1)<uint32(l3))
if uint32(l1)<uint32(l3){goto c
}
b=l3
d:c=0
if b==c{a=c
goto a
}
d=l0
e=l2
g=b
e:h=int32(*(*uint8)(unsafe.Add(l,uint32(d))))
i=int32(*(*uint8)(unsafe.Add(l,uint32(e))))
if h==i{goto f
}
a=h-i
a:if a!=0{goto g
}
k=base.B2i32(uint32(l3)<uint32(l1))-n
h:return k
b:return 0
c:b=l1
goto d
f:f=1
j=g-f
if j!=0{d=d+f
e=e+f
g=j
goto e
}
a=c
goto a
g:k=a
goto h
}
func Fn13703(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var d,e,a,f,g,c int32
d=int32(*(*int8)(unsafe.Add(b,uint32(l0)+20)))
if d<=57{goto a
}
c=0
b:return c
a:e= *(*int32)(unsafe.Add(b,uint32(l0)+16))
a=0
f=Fn13637(m,l0+20,e,l1,l2,a,a,a)
b=m.M
g=m.ExcPending
if g==0{c=f
goto b
}
return 0
}
func Fn13710(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,d,e,c int32
if l1!=0{a=l0
for{d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
e=int32(*(*uint8)(unsafe.Add(b,uint32(d)+uint32(_consts[143]))))
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(e)
c=a+1
if uint32(c)<uint32(l0+l1){a=c
continue
}
break
break
}
}else{}
return
}
func Fn13747(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d= *(*int32)(unsafe.Add(b,_consts[144]))
m.T0[d].(func(*base.Module,int32,int32,int32))(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn13805(m*base.Module,l0 int32){a:=m.M
var d,b,e,c int32
d=int32(*_u8(a,uint32(l0)+9))
if d==0{}else{b= *_i32(a,uint32(l0))
e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{}else{Fn38023(m,b)
a=m.M
}
}
return
}
func Fn13833(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e int64
b= *_i32(a,uint32(l0)+28)
if b!=0{Fn11501(m)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
d= *_i32(a,uint32(l0)+16)
e=int64(*_u32(a,uint32(d-32)))
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=e
return
}
func Fn13844(m*base.Module,l0 int32)int32{a:=m.M
var l,v,e,w,x,n,b,c,y,o,z,g,h,A,p,q int32
var B,i,j,C,r,d,D,k,E,F,s,f,t,u int32
_=D
l=0
v= *_i32(a,uint32(l0)+48)
e=v-56
w= *(*int32)(unsafe.Add(a,_consts[145]))
x= *_i32(a,uint32(l0)+80)
n=4
b= *_i32(a,uint32(e)+20)
c= *_i32(a,uint32(w+x*12+n))
y= *_i32(a,uint32(e)+8)
o=y&n
if o==l{goto c
}
q=3
if uint32(b)<=uint32(c){f=q
goto a
}
B= *_i32(a,uint32(e)+16)
i=c
j=B+c<<4+8
d:C=int32(*_u8(a,uint32(j)))
if C!=0{d=i
goto b
}
r=i+1
if b!=r{i=r
j=j+16
goto d
}
f=q
a:t=f
e:if t==3{goto f
}
u=l
g:return u
b:D=base.B2i32(uint32(b)<=uint32(d))
if uint32(b)<=uint32(d){goto h
}
k=2
i:if o!=0{f=k
goto a
}
if uint32(b)<=uint32(d){f=k
goto a
}
E= *_i32(a,uint32(e)+16)
F= *_i32(a,uint32(E+d<<5)+24)
if F!=0{goto j
}
s=2
k:f=s
goto a
c:if uint32(b)<=uint32(c){d=c
goto b
}
z= *_i32(a,uint32(e)+16)
g=c
h=z+c<<5+8
l:A=int32(*_u8(a,uint32(h)))
if A!=0{d=g
goto b
}
p=g+1
if b!=p{g=p
h=h+32
goto l
}
t=3
goto e
h:k=3
goto i
j:s=1
goto k
f:u= -1
goto g
}
func Fn13892(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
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
h:if uint64(e)<=1000000{goto i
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
i: *(*int64)(unsafe.Add(c,_consts[146]))=e
u=0
goto j
}
func Fn13902(m*base.Module,l0 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
d= *(*int32)(unsafe.Add(b,uint32(l0)))
*(*int32)(unsafe.Add(b,uint32(a)))=d
e=Fn10895(m,9742251,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn13904(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,i,j,k,b,t,l,n,c,u,d,e,f,o,v,p int32
var w,q,g,r,h int32
s= *_i32(a,uint32(l0))
i= *_i32(a,uint32(s))
j=20
k=i+j
b= *_i32(a,uint32(i)+16)
t= *_i32(a,uint32(l1))
l= *_i32(a,uint32(t))
n=l+j
c= *_i32(a,uint32(l)+16)
if k==n{goto c
}
u=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto d
}
d=c
e:if d==0{goto a
}
e=k
f=n
o=d
f:v=int32(*_u8(a,uint32(e)))
p=int32(*_u8(a,uint32(v)+uint32(_consts[147])))
w=int32(*_u8(a,uint32(f)))
q=int32(*_u8(a,uint32(w)+uint32(_consts[147])))
if p==q{goto g
}
h=p-q
b:return h
c:h=0
goto b
a:h=base.B2i32(uint32(c)<uint32(b))-u
goto b
d:d=b
goto e
g:g=1
r=o-g
if r!=0{e=e+g
f=f+g
o=r
goto f
}
goto a
goto a
}
func Fn13906(m*base.Module)int32{a:=m.M
var c,d,e,b int32
_=d
c= *(*int32)(unsafe.Add(a,_consts[148]))
d=Fn37926(m,c)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
b= *(*int32)(unsafe.Add(a,_consts[149]))
if b!=0{Fn38023(m,b)
a=m.M
*(*int32)(unsafe.Add(a,_consts[149]))=0
}else{}
return 0
}
func Fn13910(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l0
d= *(*int32)(unsafe.Add(b,_consts[150]))
e=Fn37939(m,d,9742251,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn13912(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
d= *(*int32)(unsafe.Add(a,_consts[151]))
e=Fn13279(m,d+168)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
b:return
}
func Fn13913(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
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
Fn13523(m,28087216,10021,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn13917(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
_=e
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b<0{goto b
}
d=int32(*(*uint8)(unsafe.Add(a,_consts[152])))
if d!=0{goto a
}
e=Fn11074(m)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
g=1
*(*uint8)(unsafe.Add(a,_consts[152]))=uint8(g)
a:return
b:Fn10920(m)
a=m.M
c=m.ExcPending
if c==0{return
}
c:return
}
func Fn13922(m*base.Module)int32{a:=m.M
var d,b,e,c int32
d= *(*int32)(unsafe.Add(a,_consts[151]))
b=Fn13251(m,d+112,8957663,6)
a=m.M
if b!=0{e= *_i32(a,uint32(b))
c=e+20
}else{c=0
}
return c
}
func Fn13940(m*base.Module,l0 int32){a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)+4))
if d&64!=0{}else{e= *_i32(a,uint32(b))
c=e-1
*_i32(a,uint32(b))=c
if c!=0{}else{Fn38023(m,b)
a=m.M
}
}
return
}
func Fn13953(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d= *(*int32)(unsafe.Add(b,_consts[150]))
e=Fn38011(m,d,l0,l1)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn13971(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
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
Fn13523(m,28087216,10057,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn14093(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d=Fn14090(m,4,0,l0,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
*(*int32)(unsafe.Add(b,_consts[20]))=d
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn14112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a int32
c=Fn37997(m,l0)
b=m.M
a=m.Gophper.Dns_query(m,l0,c,int32(1),l1,l2,int32(65536))
b=m.M
if 0<=a{return a
}
*(*int32)(unsafe.Add(b,_consts[153]))=0-a
return-1
}
func Fn14134(m*base.Module,l0 int32,l1 int64,l2 int32)int32{b:=m.M
var a int32
a=m.Gophper.Shm_get(m,l0,l1|l1>>63,l2)
b=m.M
if 0<=a{return a
}
*(*int32)(unsafe.Add(b,_consts[20]))=0-a
return-1
}
func Fn14375(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i32(a,uint32(l0)+60)=l1
*_i32(a,uint32(l0)+52)=l1
*_i32(a,uint32(l0)+44)=10120
*_i32(a,uint32(l0)+56)=l1+l2
*_i32(a,uint32(l0)+48)=l0
return
}
func Fn14430(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(l0)+8)
if uint32(b)<uint32(d){*_i32(a,uint32(l0)+16)=b+1
e= *_i32(a,uint32(l0)+4)
f=int32(*_u8(a,uint32(e+b)))
c=f
}else{c= -1
}
return c
}
func Fn14435(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
*_i32(a,uint32(l0)+12)=l2
*_i32(a,uint32(l0)+4)=l1
b=0
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+8)=l2
c= *_i32(a,uint32(l0))
if c==b{*_i32(a,uint32(l0))=27832196
}else{}
return
}
func Fn14448(m*base.Module,l0 int32)int32{b:=m.M
var e,c,f,a,i,d,g,h int32
e=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if e!=0{c=l0
f=e
for{a=base.I32_extend8_s(f)
if 127<uint32(a){d=a
}else{i= *(*int32)(unsafe.Add(b,uint32(a<<2)+uint32(_consts[154])))
if i&64==0{d=a
}else{d=a+32
}
}
*(*uint8)(unsafe.Add(b,uint32(c)))=uint8(d)
g=c+1
h=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if h!=0{c=g
f=h
continue
}
break
break
}
}else{}
return l0
}
func Fn14472(m*base.Module,l0 int32)int32{d:=m.M
var c,a,e,f,b int32
c=0
a=l0-1
if 12<uint32(a){b=c
}else{if int32(base.Ui32(int32(8175))>>(uint(a)%32))&1==0{b=c
}else{e= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[155])))
f= *(*int32)(unsafe.Add(d,uint32(e)+4))
b=f
}
}
return b
}
func Fn14578(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c= *(*int32)(unsafe.Add(b,uint32(l1)+20))
if c!=0{goto a
}
b:return
a:a=c
c:d= *(*int32)(unsafe.Add(b,uint32(a)))
Fn14639(m,l0,l1,a)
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
func Fn14585(m*base.Module,l0 int32)int32{f:=m.M
var a,c,d,e,b int32
a=0
if l0==a{b=a
}else{c= *(*int32)(unsafe.Add(f,uint32(l0)+28))
if c==0{b=a
}else{d= *(*int32)(unsafe.Add(f,uint32(c)))
if uint32(d-40)<6{e=d-39
}else{e=0
}
b=e
}
}
return b
}
func Fn14612(m*base.Module,l0 int32,l1 int32){c:=m.M
var b,d,a,e int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)))=l1
Fn14607(m,l0,b,b,633,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn14613(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var c,d,a,e int32
c=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+4))=l3
*(*int32)(unsafe.Add(b,uint32(a)))=l2
Fn14607(m,l0,c,c,l1,a)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn14614(m*base.Module,l0 int32,l1 int32){c:=m.M
var b,d,a,e int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)+4))=b
*(*int32)(unsafe.Add(c,uint32(a)))=l1
Fn14607(m,l0,b,b,571,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn14616(m*base.Module,l0 int32,l1 int32){c:=m.M
var b,d,a,e int32
b=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(c,uint32(a)))=l1
Fn14607(m,l0,b,b,636,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn14635(m*base.Module,l0 int32)int32{c:=m.M
var a,d,f,e,g,b int32
a=0
if l0==a{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+28))
if d==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(d)))
e=f-1
if 63<uint32(e){b=a
}else{g=int32(*(*uint8)(unsafe.Add(c,uint32(e)+uint32(_consts[156]))))
b=g
}
}
}
return b
}
func Fn14726(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,d int32
if l0==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c==0{goto a
}
a=c
b:e= *(*int32)(unsafe.Add(b,uint32(a)+44))
if e==1{goto c
}
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
if d!=0{a=d
goto b
}
a:return 0
c:return a
}
func Fn14728(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,d int32
if l0==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c==0{goto a
}
a=c
b:e= *(*int32)(unsafe.Add(b,uint32(a)+44))
if e==13{goto c
}
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
if d!=0{a=d
goto b
}
a:return 0
c:return a
}
func Fn14743(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0)+20)
if c==0{*_i32(a,uint32(l0+20))=l1
return
}
b=c
for{d= *_i32(a,uint32(b))
if d!=0{b=d
continue
}
break
break
}
*_i32(a,uint32(b))=l1
return
}
func Fn14778(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,d,b,e,f int32
a=0
d=m.G0
b=d-16
m.G0=b
*(*int32)(unsafe.Add(c,uint32(b)+12))=l3
e=Fn14779(m,l0,a,l1,a,a,l2,l3)
c=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=b+16
return e
}
func Fn15085(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
if l0==0{}else{if l1==0{}else{b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1)+16)=b
*_i32(a,uint32(l1)+12)=b
c= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+20)=b+c
}
}
return
}
func Fn15166(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[157]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn15182(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+4)
f= *_i32(a,uint32(l1))
m.T0[f].(func(*base.Module,int32,int32,int32))(m,l0,e,l2)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn15258(m*base.Module,l0 int32){a:=m.M
var c,b int32
if l0==0{}else{*_i32(a,uint32(l0)+212)=2
c= *_i32(a,uint32(l0)+84)
if c!=0{}else{b=111
*_i32(a,uint32(l0)+388)=b
*_i32(a,uint32(l0)+84)=b
*_i32(a,uint32(l0)+12)=0
}
}
return
}
func Fn15311(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
b=28160000
c= *(*int32)(unsafe.Add(a,_consts[158]))
*(*int32)(unsafe.Add(a,_consts[158]))=l0
if l0==0{*(*int32)(unsafe.Add(a,_consts[159]))=1
}else{}
return c
}
func Fn15418(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,d int32
if l0==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)+12))
if c==0{goto a
}
a=c
b:e= *(*int32)(unsafe.Add(b,uint32(a)+4))
if e==1{goto c
}
d= *(*int32)(unsafe.Add(b,uint32(a)+24))
if d!=0{a=d
goto b
}
a:return 0
c:return a
}
func Fn15426(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15425(m,l0,l1,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15433(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15405(m,l0,l1,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15434(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15414(m,l0,l1,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15468(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15467(m,l0,l1,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15509(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_=e
if l0==0{goto a
}
if l1==0{goto a
}
b= *_i32(a,uint32(l1)+48)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+64)
if c==0{goto a
}
d= *_i32(a,uint32(b)+4)
e=Fn15185(m,c,d,10361)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return
b:return
}
func Fn15554(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
d=Fn15552(m,l0,l1,0,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn15561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,e,d int32
c=0
if l0==c{d=c
goto a
}
a=Fn15549(m,l3)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=l2
d=a
a:return d
b:return 0
}
func Fn15564(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[157]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g=m.G0
m.G0=g+32
return 0
}
}
func Fn15567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,e,d int32
c=0
if l0==c{d=c
goto a
}
a=Fn15547(m,l3)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{d=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
*(*int32)(unsafe.Add(b,uint32(a)+4))=l0
*(*int32)(unsafe.Add(b,uint32(a)))=l2
d=a
a:return d
b:return 0
}
func Fn15607(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,k,g,h,i,j,f int32
if l0==l1{goto b
}
if l0==0{goto c
}
if l1==0{goto d
}
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l1)+12)
if b!=c{goto e
}
f:j=0
g:f=j
a:return f
b:return 0
c:return-1
d:return 1
e:if b==0{goto h
}
if c==0{goto i
}
d=b
e=c
j:k=int32(*_u8(a,uint32(d)))
g=int32(*_u8(a,uint32(e)))
h=k-g
if h!=0{j=h
goto g
}
i=1
if g!=0{d=d+i
e=e+i
goto j
}
goto f
h:f= -1
goto a
i:f=1
goto a
}
func Fn16059(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,P,Q,c,d,R,e,S,u,v,w,x,g,y,z,A int32
var h,B,C,D,E,f,i,F,j,G,H,I,k,J,K,l int32
var n,o,L,N,p,q,r,O,T,U,V,b,s int32
t=0
P=Fn16049(m)
a=m.M
Q=m.ExcPending
if Q!=0{return 0
}
if l0==0{s=t
}else{if P<0{s=t
}else{c= *(*int32)(unsafe.Add(a,_consts[160]))
d=0
R=m.G0
e=R-16
m.G0=e
if c==d{b=d
}else{if l0==0{b=d
}else{S= *_i32(a,uint32(c)+4)
if S==0{b=d
}else{u= *_i32(a,uint32(c)+16)
v=base.I32_rotl(u,int32(15))
w=u^15104
x=int32(*_u8(a,uint32(l0)))
if x!=0{g=l0+1
y=x
z=v
A=w
for{h=(A+y&255)*9
B=base.I32_rotl(h+z,int32(7))*5
C=int32(*_u8(a,uint32(g)))
if C!=0{g=g+1
y=C
z=B
A=h
continue
}
break
break
}
D=B
E=h
}else{D=v
E=w
}
f=E*9
i=base.I32_rotl(D+f,int32(7))*5
if l1==0{l=i
n=f
}else{F=int32(*_u8(a,uint32(l1)))
if F==0{l=i
n=f
}else{j=l1+1
G=F
H=i
I=f
for{k=(I+G&255)*9
J=base.I32_rotl(k+H,int32(7))*5
K=int32(*_u8(a,uint32(j)))
if K!=0{j=j+1
G=K
H=J
I=k
continue
}
break
break
}
l=J
n=k
}
}
o=0
L=n*9
N=5
p=base.I32_rotl(l+L,int32(7))*N
q=p^L+base.I32_rotl(p,int32(14))
r=q^p+base.I32_rotl(q,int32(26))
O=r^q+base.I32_rotl(r,N)
T=Fn15170(m,c,l0,l1,o,O^r+base.I32_rotl(O,int32(24)),e+12)
a=m.M
U= *_i32(a,uint32(e)+12)
if U==o{b=o
}else{V= *_i32(a,uint32(T)+16)
b=V
}
}
}
}
m.G0=e+16
s=b
}
}
return s
}
func Fn16083(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,k,g,h,i,j,f int32
if l0==l1{goto b
}
if l0==0{goto c
}
if l1==0{goto d
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
if b!=c{goto e
}
f:j=0
g:f=j
a:return f
b:return 0
c:return-1
d:return 1
e:if b==0{goto h
}
if c==0{goto i
}
d=b
e=c
j:k=int32(*_u8(a,uint32(d)))
g=int32(*_u8(a,uint32(e)))
h=k-g
if h!=0{j=h
goto g
}
i=1
if g!=0{d=d+i
e=e+i
goto j
}
goto f
h:f= -1
goto a
i:f=1
goto a
}
func Fn16117(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
*_i64(a,uint32(l0)+44)=8589934593
c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=c+1
d= *_i32(a,uint32(l0)+76)
b=0
e= *_i32(a,uint32(l0)+80)
Fn15147(m,d,b,e,11,b)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
func Fn16244(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,f,g int32
_=e
c=0
d=m.G0
a=d-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
e=Fn16245(m,l0,l1,a+12,c)
b=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return g
}
func Fn16304(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
var d int64
a=Fn18826(m,16,9131120,20)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+12))=0
*(*int32)(unsafe.Add(b,uint32(a)+8))=l1
d= *(*int64)(unsafe.Add(b,uint32(l0)))
*(*int64)(unsafe.Add(b,uint32(a)))=d
}else{}
return a
}
func Fn16312(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
a= *(*int32)(unsafe.Add(f,uint32(l0)))
if a==0{return 0
}
b=0
c=a
for{d=b+1
e= *(*int32)(unsafe.Add(f,uint32(c)+12))
if e!=0{b=d
c=e
continue
}
break
break
}
return d
}
func Fn16320(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if l2==257{goto b
}
a=Fn18870(m,l1,base.I64_extend_i32_s(l2),1)
b=m.ExcPending
if b!=0{goto a
}
if a==0{goto c
}
c=Fn18859(m,l1,3)
d=m.ExcPending
if d!=0{goto a
}
return base.B2i32(c!=0)
b:return 1
a:return 0
c:return 0
}
func Fn16328(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d!=0{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+2692))
f=Fn18840(m,e,9134262,3947)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn16339(m*base.Module,l0 int32)int32{c:=m.M
var a,e,f,d,b int32
a=0
if l0==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)))
if e!=0{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+56))
if f==0{goto b
}
d=1
*(*int32)(unsafe.Add(c,uint32(l0)+320))=d
b=d
a:return b
b:return 1
}
func Fn16354(m*base.Module)int32{b:=m.M
var c,d,e,f,g,a int32
c= -1
d=Fn19032(m,28160816,10570)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if d==0{a=c
}else{f= *(*int32)(unsafe.Add(b,_consts[161]))
if f==0{a=c
}else{g= *(*int32)(unsafe.Add(b,_consts[162]))
a=g
}
}
return a
}
func Fn16355(m*base.Module){a:=m.M
var b,c,d,e int32
b=0
c=Fn18783(m,5,8811605,b,b,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
*(*int32)(unsafe.Add(a,_consts[162]))=c
e= *(*int32)(unsafe.Add(a,_consts[162]))
*(*int32)(unsafe.Add(a,_consts[161]))=int32(uint32(e^-1)>>31)
return
}
func Fn16362(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d= *_i32(a,uint32(l2)+112)
*_i32(a,uint32(l2)+112)=d+1
if base.B2i32(c<d)==0{b=c
goto a
}
e=Fn16361(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{b=1
goto a
}
Fn20024(m,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b=0
a:return b
b:return 0
}
func Fn16372(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d,e,f int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
d=m.T0[l2].(func(*base.Module,int32,int32)int32)(m,l0,l1)
e=m.ExcPending
if e!=0{return 0
}
f=m.G0
m.G0=f+32
return d
}
}
func Fn16374(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b,c,d,e int32
a=m.G0
b=m.G4
if a-b<65536{base.Wasm_trap_unreachable()
for{}
}else{c=m.G0
m.G0=c-32
m.T0[l2].(func(*base.Module,int32,int32))(m,l0,l1)
d=m.ExcPending
if d!=0{return
}
e=m.G0
m.G0=e+32
return
}
}
func Fn16392(m*base.Module,l0 int32)int32{a:=m.M
var f,i,d,b,j,k,l,n,c,e,g,o,h int32
f=0
i= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+608)
if d==f{goto c
}
b= *_i32(a,uint32(d)+52)
j= *_i32(a,uint32(l0)+12)
k= *_i32(a,uint32(j)+116)
l=int32(*_u8(a,uint32(k)+40))
if l&4!=0{goto d
}
n=int32(*_u16(a,uint32(d)+16))
if n&456==0{c=b
goto a
}
if b!=1285{c=b
goto a
}
c=2313
a:e=c
b:g=e&255
if uint32(g)<=14{goto e
}
h=f
f:return h
c:e= -1
goto b
d:if b!=2313{c=b
goto a
}
e=1028
goto b
e:o= *_i32(a,uint32(i+g<<2)+840)
h=o
goto f
}
func Fn16404(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,g,h,c int32
d=0
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(e)+92)
b=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
if b==0{c=d
goto a
}
if l2==0{goto d
}
b:c=b
a:return c
c:return 0
d:h= *_i32(a,uint32(b))
if h==0{c=d
goto a
}
goto b
goto b
}
func Fn16407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,c,b,f,g int32
if 8<uint32(l1){goto a
}
d= *_i32(a,uint32(l0)+992)
if uint32(l1)<uint32(d+9){goto b
}
c=0
c:b=c
d:if b==0{goto e
}
f= *_i32(a,uint32(l0)+1012)
g= *_i32(a,uint32(b)+4)
return base.B2i32(f&g!=0)
a:return 0
b:if!(9<=uint32(l1)){c=l1<<3+24110704
goto c
}
e= *_i32(a,uint32(l0)+220)
b=e+l1<<3-72
goto d
e:return 1
}
func Fn16435(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9133944,163)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn18570(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9133944,165)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
}
func Fn16440(m*base.Module,l0 int32)int32{a:=m.M
var b,f,c,g,e,h,d int32
b=0
if l0==b{d=b
goto a
}
f= *_i32(a,uint32(l0))
if f!=0{d=b
goto a
}
c= *_i32(a,uint32(l0)+48)
if c!=0{goto b
}
h= *_i32(a,uint32(l0)+44)
d=h
a:return d
b:if c==0{goto c
}
g= *_i32(a,uint32(c)+44)
e=g
d:return e
c:e=0
goto d
}
func Fn16482(m*base.Module,l0 int32)int32{c:=m.M
var a,e,d,f,g,b int32
a=0
if l0==a{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
if e!=0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+1784))
if d==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(d)))
g= *(*int32)(unsafe.Add(c,uint32(f)))
b=g
}
}
}
return b
}
func Fn16483(m*base.Module,l0 int32)int32{c:=m.M
var a,e,d,f,g,b int32
a=0
if l0==a{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)))
if e!=0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+1784))
if d==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(d)))
g= *(*int32)(unsafe.Add(c,uint32(f)+4))
b=g
}
}
}
return b
}
func Fn16484(m*base.Module,l0 int32)int32{c:=m.M
var b,f,d,e,a int32
b=0
if l0==b{a=b
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)))
if f!=0{a=b
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+1896))
if d!=0{goto c
}
b:a=0
a:return a
c:e= *(*int32)(unsafe.Add(c,uint32(d)+716))
if e!=0{a=e
goto a
}
goto b
goto b
}
func Fn16491(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
if uint32(l2)<=512{if l2!=0{base.MemoryCopy(m,l0+72,l1,l2)
}else{}
*(*int32)(unsafe.Add(b,uint32(l0)+4))=l2
a=1
}else{a=0
}
return a
}
func Fn16507(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+1896)
if b==0{goto a
}
c=int32(*_u8(a,uint32(b)+768))
if!(3<uint32((c-1)&255)){return int32(256)<<(uint(c)%32)
}
a:d= *_i32(a,uint32(l0)+2044)
return d
}
func Fn16512(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g=Fn16463(m,f,98,0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
c:return base.B2i32(0<c)
a:d=Fn16434(m,b,98,0,l1)
a=m.M
e=m.ExcPending
if e==0{c=d
goto c
}
b:return 0
}
func Fn16513(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g=Fn16463(m,f,102,0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
c:return base.B2i32(0<c)
a:d=Fn16434(m,b,102,0,l1)
a=m.M
e=m.ExcPending
if e==0{c=d
goto c
}
b:return 0
}
func Fn16514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto a
}
f= *_i32(a,uint32(l0)+12)
g=Fn16463(m,f,92,0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
c:return base.B2i32(0<c)
a:d=Fn16434(m,b,92,0,l1)
a=m.M
e=m.ExcPending
if e==0{c=d
goto c
}
b:return 0
}
func Fn16516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,d,h,i,e int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
c=1
b:d= *_i32(a,uint32(l0)+16)
if d!=0{goto c
}
e=c
d:return base.B2i32(0<e)
a:f=Fn16466(m,b,l1)
a=m.M
g=m.ExcPending
if g==0{c=f
goto b
}
e:return 0
c:h=Fn16467(m,d,l1)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
e=h
goto d
}
func Fn16517(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,g,c,d,h,i,e int32
b= *_i32(a,uint32(l0)+12)
if b!=0{goto a
}
c=1
b:d= *_i32(a,uint32(l0)+16)
if d!=0{goto c
}
e=c
d:return base.B2i32(0<e)
a:f=Fn16393(m,b,l1)
a=m.M
g=m.ExcPending
if g==0{c=f
goto b
}
e:return 0
c:h=Fn16397(m,d,l1)
a=m.M
i=m.ExcPending
if i!=0{goto e
}
e=h
goto d
}
func Fn16523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
if l1==0{return-3
}
*_i32(a,uint32(l0)+52)=27
*_i32(a,uint32(l0)+48)=24117616
b=Fn17613(m,l1,44,1,10609,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn16524(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
if l1==0{return-3
}
*_i32(a,uint32(l0)+52)=6
*_i32(a,uint32(l0)+48)=24118272
b=Fn17613(m,l1,44,1,10609,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn16533(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,e,d,f,g int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+56))
if c!=0{d=c
goto a
}
a=Fn19435(m)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a!=0{goto c
}
d: *(*int32)(unsafe.Add(b,uint32(l0)+56))=a
if a!=0{d=a
goto a
}
return 0
a:f=Fn16375(m,d,l1)
b=m.M
g=m.ExcPending
if g==0{return f
}
b:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+24))=10610
goto d
}
func Fn16534(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,e,d,f,g int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+56))
if c!=0{d=c
goto a
}
a=Fn19435(m)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if a!=0{goto c
}
d: *(*int32)(unsafe.Add(b,uint32(l0)+56))=a
if a!=0{d=a
goto a
}
return 0
a:f=Fn16377(m,d,l1)
b=m.M
g=m.ExcPending
if g==0{return f
}
b:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+24))=10610
goto d
}
func Fn16613(m*base.Module,l0 int32)int32{var b,d,a,e,f,g,h,c int32
b=0
d=m.G0
a=d+ -64
m.G0=a
e=Fn18592(m,l0,a,50,b)
f=m.ExcPending
if f!=0{goto a
}
if 0<e{goto b
}
c=b
c:m.G0=a- -64
return c
a:return 0
b:g=Fn19066(m,a)
h=m.ExcPending
if h!=0{goto a
}
c=g
goto c
}
func Fn16623(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
e= *_i32(a,uint32(l0)+4)
if e==0{goto b
}
f= *_i32(a,uint32(l0)+4)
g=Fn18690(m,f,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto c
}
return g
a:c=Fn18463(m,b,l1,l2)
a=m.M
d=m.ExcPending
if d==0{return c
}
c:return 0
b:return 0
}
func Fn16670(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,h,i,b int32
c= *_i32(a,uint32(l0)+92)
d= *_i32(a,uint32(l0)+88)
if uint32(d)<=uint32(c){goto a
}
b=1
b:return b
a:e= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32)int32)(m,e)
a=m.M
i=m.ExcPending
if i==0{b=base.B2i32(h!=0)
goto b
}
return 0
}
func Fn16699(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var a,d,b,e int32
a=0
d=m.G0
b=d-16
m.G0=b
*(*int32)(unsafe.Add(c,uint32(b)+12))=a
Fn17931(m,20,l2,a,a)
c=m.M
e=m.ExcPending
if e!=0{return
}
*(*int32)(unsafe.Add(c,uint32(l0)+2460))=l1
m.G0=b+16
return
}
func Fn16729(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+2684)
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn16742(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32)int32{var b,c,a,d int32
if l1==0{goto b
}
Fn17928(m)
b=m.ExcPending
if b!=0{goto a
}
Fn17929(m,9128825,28,8891611)
c=m.ExcPending
if c!=0{goto a
}
a=0
Fn17930(m,20,786691,a,a)
d=m.ExcPending
if d!=0{goto a
}
return-2
b:return 1
a:return 0
}
func Fn16756(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+60)
if b!=0{goto a
}
b:return 1
a: *_i32(a,uint32(l0)+2576)=0
c= *_i32(a,uint32(l0)+2092)
Fn18829(m,c,9123030,1216)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+2092)=0
goto b
}
return 0
}
func Fn16902(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,g,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+2232))
if d!=1{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+60))
if e==0{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+116))
if f!=50{a=c
}else{g= *(*int32)(unsafe.Add(b,uint32(l0)+1856))
a=base.B2i32(g!=2)
}
}
}
return a
}
func Fn16907(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,d int32
b=0
*_i32(a,uint32(l0)+52)=2
e= *_i32(a,uint32(l0)+44)
f=Fn17205(m,e,11,b,b)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
if 0<f{c=1
*_i32(a,uint32(l0)+52)=c
d=c
}else{d=b
}
return d
}
func Fn16945(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,f,g,e int32
b= *_i32(a,uint32(l0)+1896)
c= *_i32(a,uint32(b)+668)
if c!=0{goto a
}
d= *_i32(a,uint32(b)+672)
if d==0{goto b
}
f=Fn19828(m,d)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
e=f
d:return e
a:e=c
goto d
b:return 0
c:return 0
}
func Fn17021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l1))
b=8
*_i32(a,uint32(c))=int32(uint32((l0^base.I32_rotr(l0,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(l0,b)
d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+4
return 1
}
func Fn17023(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b,d,g,s,j,t,u,h,v,k,p,q,w,x,y int32
var i,z,l,n,o,A,B,C,D,f,e,E,r int32
_,_,_=s,v,z
a=l0
b= *(*int32)(unsafe.Add(c,uint32(l1)))
if b!=0{goto d
}
if 128<=uint32(a){d=4
goto c
}
e=1
a:if 0<=e{goto e
}
r=e
f:return r
c:if uint32(a)<=2047{goto g
}
if uint32(a)<=65535{goto h
}
if 1114111<uint32(a){goto i
}
i=4
z=base.B2i32(uint32(d)<uint32(i))
if uint32(d)<uint32(i){goto j
}
l=i
k:if b==0{f=l
goto b
}
if uint32(d)<uint32(i){f=l
goto b
}
n=63
o=128
A=a&n|o
*(*uint8)(unsafe.Add(c,uint32(b)+3))=uint8(A)
B=int32(uint32(a)>>18)|240
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(B)
C=int32(uint32(a)>>6)&n|o
*(*uint8)(unsafe.Add(c,uint32(b)+2))=uint8(C)
D=int32(uint32(a)>>12)&n|o
*(*uint8)(unsafe.Add(c,uint32(b)+1))=uint8(D)
f=4
b:e=f
goto a
d:if 127<uint32(a){d=255
goto c
}
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(a)
e=1
goto a
g:g=2
s=base.B2i32(uint32(d)<uint32(g))
if uint32(d)<uint32(g){goto l
}
j=g
m:if b==0{f=j
goto b
}
if uint32(d)<uint32(g){f=j
goto b
}
t=a&63|128
*(*uint8)(unsafe.Add(c,uint32(b)+1))=uint8(t)
u=int32(uint32(a)>>6)|192
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(u)
e=2
goto a
l:j= -1
goto m
h:if a&63488==55296{goto n
}
h=3
v=base.B2i32(uint32(d)<uint32(h))
if uint32(d)<uint32(h){goto o
}
k=h
p:if b==0{f=k
goto b
}
if uint32(d)<uint32(h){f=k
goto b
}
p=63
q=128
w=a&p|q
*(*uint8)(unsafe.Add(c,uint32(b)+2))=uint8(w)
x=int32(uint32(a)>>12)|224
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(x)
y=int32(uint32(a)>>6)&p|q
*(*uint8)(unsafe.Add(c,uint32(b)+1))=uint8(y)
e=3
goto a
n:e= -2
goto a
o:k= -1
goto p
i:e= -2
goto a
j:l= -1
goto k
e:E= *(*int32)(unsafe.Add(c,uint32(l1)))
*(*int32)(unsafe.Add(c,uint32(l1)))=E+e
r=1
goto f
}
func Fn17035(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
switch a-1{case 0,4:b=a
default:d= *(*int32)(unsafe.Add(c,uint32(l0)+4))
if d!=0{b=a
}else{b=0
}
}
return b
}
func Fn17040(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,b int32
a=0
if l1==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l1)))
if e!=16{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l1)+4))
if d==0{b=a
goto a
}
f=Fn17061(m,d,l0)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn17059(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
if l0&-9==258{a=l0&10
}else{a=l0
}
if uint32(a)<=30{c= *(*int32)(unsafe.Add(d,uint32(a<<2)+uint32(_consts[163])))
b=c
}else{b=9524458
}
return b
}
func Fn17092(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,c,d,e,f,g,h,j,k,l,i,n,b,o int32
p= *_i32(a,uint32(l0))
q= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l1)+4)
if c<d{goto b
}
e=d
c:f=0
if e==f{b=f
goto a
}
g=p
h=q
j=e
d:k=int32(*_u8(a,uint32(g)))
l=int32(*_u8(a,uint32(h)))
if k==l{goto e
}
b=k-l
a:if b!=0{goto f
}
o=c-d
g:return o
b:e=c
goto c
e:i=1
n=j-i
if n!=0{g=g+i
h=h+i
j=n
goto d
}
b=f
goto a
f:o=b
goto g
}
func Fn17176(m*base.Module)int32{b:=m.M
var c,e,f,d,g,h,a int32
c=0
e=Fn18804(m,256)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{a=c
goto b
}
d=Fn19019(m,4,1)
b=m.M
g=m.ExcPending
if g!=0{goto a
}
if d==0{a=c
goto b
}
h= *(*int32)(unsafe.Add(b,uint32(d)+4))
a=h
b:return a
a:return 0
}
func Fn17218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d=Fn17205(m,l0,l1,l2,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn17223(m*base.Module,l0 int32){b:=m.M
var a,c,d,e,f int32
_=e
if l0==0{goto a
}
a=l0
b:c= *(*int32)(unsafe.Add(b,uint32(a)+44))
d= *(*int32)(unsafe.Add(b,uint32(a)+52))
e=Fn17198(m,a)
b=m.M
f=m.ExcPending
if f!=0{goto c
}
if 1<d{goto a
}
if c!=0{a=c
goto b
}
a:return
c:return
}
func Fn17237(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn17238(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn17239(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var e,a,b,f,c int32
e=m.G0
a=e-16
m.G0=a
*(*int32)(unsafe.Add(d,uint32(a)+12))=l3
b=Fn37964(m,l0,l1,l2,l3)
d=m.M
f=m.ExcPending
if f!=0{return 0
}
m.G0=a+16
if uint32(l1)<=uint32(b){c= -1
}else{c=b
}
return c
}
func Fn17251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,e,f,g,h,d,b int32
a=0
if l1==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+20))
if e==0{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+40))
g=Fn37951(m,l1,l2,1,f)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
if g!=0{goto c
}
d=0
d:b=d
a:return b
b:return 0
c:d=l2
goto d
}
func Fn17254(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
*_u8(a,uint32(l1))=uint8(b)
d= *_i32(a,uint32(l0)+40)
e=Fn37931(m,l1,l2,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e==0{c=b
}else{g=int32(*_u8(a,uint32(l1)))
if g==0{c=b
}else{h=Fn37997(m,l1)
a=m.M
c=h
}
}
return c
}
func Fn17275(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b=0
*_i32(a,uint32(l0)+36)=b
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+28)=b
c=Fn18827(m,128,9128018,84)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0)+40)=c
return base.B2i32(c!=0)
}
func Fn17314(m*base.Module,l0 int32){a:=m.M
var b,d,e,c int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
if b!=0{goto c
}
d:c=0
*_i32(a,uint32(l0)+4)=c
*_i32(a,uint32(l0)+12)=c
goto b
c:d= *_i32(a,uint32(l0)+8)
Fn18832(m,b,d<<2)
a=m.M
e=m.ExcPending
if e==0{goto d
}
return
}
func Fn17343(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int64
var d,e int32
b= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=b
c= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=c
d= *_i32(a,uint32(l1)+16)
e= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=d&-4|(e&1|4)|2
return
}
func Fn17361(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var t,u,i,j,f,c,v,b,k,l,n,w,x,g,h,o int32
var p,q,r,s,d,e,y,z int32
t=Fn17385(m,l0,l1)
a=m.M
u=m.ExcPending
if u!=0{goto d
}
if t==0{goto e
}
if l2!=0{goto f
}
i=0
g:if i==0{goto h
}
f= *_i32(a,uint32(l0)+12)
if f!=0{goto i
}
c=1
j:v= *_i32(a,uint32(l2)+12)
if f!=v{d=c
goto a
}
b= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(l2)+4)
if k<b{d=c
goto a
}
if f!=0{goto k
}
l= -1
l:if b<k{goto c
}
if b<=0{goto m
}
n=b<<2-4
w= *_i32(a,uint32(l0))
x= *_i32(a,uint32(l2))
g=n+w
h=x+n
o=b+1
n:p= *_i32(a,uint32(g))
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
goto n
}
e=0
b:if e<0{goto o
}
y=Fn17351(m,l0,l0,l2)
a=m.M
z=m.ExcPending
if z==0{return y
}
d:return 0
e:return 0
f:i=l0
goto g
h:if l0!=0{goto p
}
j=base.B2i32(l2!=0)
q:e=j
goto b
p:j= -1
goto q
i:c= -1
goto j
a:e=d
goto b
k:l=1
goto l
c:d=l
goto a
m:e=0
goto b
o:return 1
}
func Fn17453(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
if l0==0{b=0
}else{d= *_i32(a,uint32(l0)+44)
b=d
}
if b==0{return 0
}
e=Fn17207(m,b,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=g& -16
c= *_i32(a,uint32(l0)+44)
h= *_i32(a,uint32(c)+32)
*_i32(a,uint32(l0)+32)=h
i= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+28)=i|j&15
return e
}
func Fn17455(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,b,e,f,g,c,h,i,j int32
if l0==0{b=0
}else{d= *_i32(a,uint32(l0)+44)
b=d
}
if b==0{return 0
}
e=Fn17214(m,b,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
g= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=g& -16
c= *_i32(a,uint32(l0)+44)
h= *_i32(a,uint32(c)+32)
*_i32(a,uint32(l0)+32)=h
i= *_i32(a,uint32(l0)+28)
j= *_i32(a,uint32(c)+28)
*_i32(a,uint32(l0)+28)=i|j&15
return e
}
func Fn17471(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,b,g,c,d,e,h int32
f= *_i32(a,uint32(l0))
b= *_i32(a,uint32(f))
g= *_i32(a,uint32(l1))
c= *_i32(a,uint32(g))
if c!=0{d=b
}else{d=0
}
if d==0{e=0
return base.B2i32(b!=e)-base.B2i32(c!=e)
}
h=Fn37990(m,b,c)
a=m.M
return h
}
func Fn17475(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
Fn18829(m,b,9131723,1009)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9131723,1010)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9131723,1011)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn17536(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,c,o,d,e,p,f,b,q,g,h,i,j,k int32
l= *_i32(a,uint32(l0))
n= *_i32(a,uint32(l1)+28)
c=Fn19817(m,l,n)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
if c!=0{k=c
}else{d= *_i32(a,uint32(l0)+4)
e=l1+4
p= *_i32(a,uint32(d)+4)
f=256
b=p&f
q= *_i32(a,uint32(e)+4)
if b!=q&f{if b!=0{g= -1
}else{g=1
}
j=g
}else{h=Fn17056(m,d,e)
a=m.M
if b!=0{i=0-h
}else{i=h
}
j=i
}
k=j
}
return k
}
func Fn17611(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
Fn17629(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9132328,527)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9132328,528)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn17626(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
*_i32(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+56)=l1
b=l1-1
if uint32(b)<=2{c=int32(*_u8(a,uint32(b)+uint32(_consts[164])))
*_i32(a,uint32(l0)+52)=c
}else{}
return 1
}
func Fn17709(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
if l1==0{goto a
}
if l2==0{goto a
}
b= *_i32(a,uint32(l0))
Fn17305(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+4)
Fn17305(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=l1
a:return
b:return
}
func Fn17719(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,d,e,f,g int32
if l0==0{goto b
}
c= *_i32(a,uint32(l0)+44)
b=Fn17788(m,l1,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn17742(m,l0,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17755(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
return base.B2i32(e!=0)
b:return 0
a:return 0
}
func Fn17751(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
d= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if d==a{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(d)))
if e==0{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(e)))
b=int32(uint32(f^-1)>>2)&1
}
}
return b
}
func Fn17763(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+36)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn17837(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,e,f,g,h,d,i,j,k,b int32
c=1
e=Fn17777(m,l0,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e!=0{b=c
goto b
}
g= *_i32(a,uint32(l1)+12)
h= *_i32(a,uint32(g)+4)
if h==0{b=c
goto b
}
d= *_i32(a,uint32(l1)+12)
i= *_i32(a,uint32(l0)+40)
j=Fn17349(m,d,i,d)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b=j
b:return b
a:return 0
}
func Fn17875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+24)
d= *_i32(a,uint32(l1))
e= *_i32(a,uint32(d)+24)
if c==e{f= *_i32(a,uint32(b)+20)
g= *_i32(a,uint32(d)+20)
return f-g
}
return c-e
}
func Fn17883(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0))
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9128999,463,8676911)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn17884(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0)+16)
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9128999,484,8593673)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,60,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn17888(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l2))
m.T0[f].(func(*base.Module,int32,int32))(m,l1,e)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn18058(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,c,f,g,h,d,i,j int32
if l0==0{goto b
}
e= *_i32(a,uint32(l0)+40)
b=e
c:c=Fn18764(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if l0==0{goto d
}
d=l1
e:i=Fn18763(m,c,l3)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
return base.B2i32(i==d)
b:b=0
goto c
a:return 0
d:g=Fn18763(m,c,l2)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=g
goto e
}
func Fn18065(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1)+36)
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn18081(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0)+20)
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9133708,787,8870195)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,6,159,b,b)
a=m.M
e=m.ExcPending
if e==0{return-1
}
a:return 0
}
func Fn18082(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0)+8)
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9133708,796,8869861)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,6,159,b,b)
a=m.M
e=m.ExcPending
if e==0{return-1
}
a:return 0
}
func Fn18107(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0))
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9128963,469,8676884)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,59,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn18168(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:return
a:c=int32(*_u8(a,uint32(l1)+20))
if c&1!=0{goto c
}
Fn17307(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
e: *_i32(a,uint32(l0))=0
goto b
c:Fn17305(m,b)
a=m.M
d=m.ExcPending
if d==0{goto e
}
d:return
}
func Fn18198(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+8)
if c==24179644{goto a
}
f=Fn18175(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
return f
a:d=Fn18177(m,b,l1)
a=m.M
e=m.ExcPending
if e==0{return d
}
b:return 0
}
func Fn18251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,f,d,g,h,i,e int32
_=h
c=0
a=Fn18234(m,c,l1,l2)
b=m.M
f=m.ExcPending
if f!=0{goto a
}
if a!=0{goto b
}
e=c
c:return e
a:return 0
b:d=1
g= *(*int32)(unsafe.Add(b,uint32(a)+104))
*(*int32)(unsafe.Add(b,uint32(a)+104))=g+d
h=Fn18579(m,l0,116,a)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
e=d
goto c
}
func Fn18253(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,g,b int32
d=1
a= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if a==0{b=d
}else{e= *(*int32)(unsafe.Add(c,uint32(a)+8))
if e==0{b=d
}else{f= *(*int32)(unsafe.Add(c,uint32(a)+12))
if f==0{b=d
}else{g= *(*int32)(unsafe.Add(c,uint32(a)+16))
b=base.B2i32(g==0)
}
}
}
return b
}
func Fn18376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,b,c,d,e,f,g,h int32
_,_=c,g
a=Fn19055(m,1087)
b=m.ExcPending
if b!=0{goto a
}
c=Fn17141(m,l3,a,-1,0)
d=m.ExcPending
if d!=0{goto a
}
if l4!=0{goto c
}
b:return 3
a:return 0
c:e=Fn19055(m,1087)
f=m.ExcPending
if f!=0{goto a
}
g=Fn17141(m,l4,e,-1,0)
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn18380(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,b,c,d,e,f,g,h int32
_,_=c,g
a=Fn19055(m,1088)
b=m.ExcPending
if b!=0{goto a
}
c=Fn17141(m,l3,a,-1,0)
d=m.ExcPending
if d!=0{goto a
}
if l4!=0{goto c
}
b:return 3
a:return 0
c:e=Fn19055(m,1088)
f=m.ExcPending
if f!=0{goto a
}
g=Fn17141(m,l4,e,-1,0)
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn18429(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+92)
if b!=0{goto b
}
c:f= *_i32(a,uint32(l0)+12)
d=f
d:return d
a:return 0
b:c=m.T0[b].(func(*base.Module,int32)int32)(m,l1)
a=m.M
e=m.ExcPending
if e!=0{goto e
}
if c!=0{d=c
goto d
}
goto c
e:return 0
}
func Fn18439(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+36)
m.T0[e].(func(*base.Module,int32))(m,l1)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn18472(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k int32
_=j
if l0==0{goto b
}
b= *_i32(a,uint32(l0))
c=Fn19057(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn19044(m,c,2,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if e==0{goto b
}
g= *_i32(a,uint32(l0))
h=Fn19058(m,g)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn19044(m,h,2,l0)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
b:return
a:return
}
func Fn18490(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(l1)+84)=d+1
if base.B2i32(c<d)==0{b=c
goto a
}
e=Fn18579(m,l0,6,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{b=e
goto a
}
Fn19369(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b=0
a:return b
b:return 0
}
func Fn18582(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d= *_i32(a,uint32(l1)+80)
*_i32(a,uint32(l1)+80)=d+1
if base.B2i32(c<d)==0{b=c
goto a
}
e=Fn18579(m,l0,116,l1)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
if e!=0{b=1
goto a
}
Fn18226(m,l1)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
b=0
a:return b
b:return 0
}
func Fn18588(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+48)
if b==0{goto b
}
f=Fn18436(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return f
a:return 0
b:c= *_i32(a,uint32(l0))
d=Fn18586(m,l1)
a=m.M
e=m.ExcPending
if e==0{return base.B2i32(c==d)
}
c:return 0
}
func Fn18603(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l1))
if c!=0{goto a
}
b=Fn19060(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*_i32(a,uint32(l1))=b
if b!=0{goto a
}
e=Fn19061(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l1))=e
a:return
b:return
}
func Fn18618(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l2,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn18670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
if l1!=0{b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2))=c
}else{}
if l3!=0{d= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l3))=d
}else{}
return
}
func Fn18676(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
if l1!=0{b= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l2))=c
}else{}
if l3!=0{d= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l3))=d
}else{}
return
}
func Fn18785(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,i,h,f,b,j,k,l,c,g int32
d=0
e= *_i32(a,uint32(l0)+4)
if e==d{g=d
}else{if e==0{h= -1
}else{i= *_i32(a,uint32(e))
h=i
}
if h<=l1{g=d
}else{f= *_i32(a,uint32(l0)+4)
b=0
if f==b{c=b
}else{if l1<0{c=b
}else{j= *_i32(a,uint32(f))
if j<=l1{c=b
}else{k= *_i32(a,uint32(f)+4)
l= *_i32(a,uint32(k+l1<<2))
c=l
}
}
}
g=c
}
}
return g
}
func Fn18832(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=f
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[165]))
f=m.T0[e].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn18855(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b=Fn18856(m,l0,l1,l2)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{return 0
}
d= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=d+l1
e= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=e+l1
return 1
}
func Fn18875(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
b=0
if l1==b{c=b
}else{d= *_i32(a,uint32(l0)+20)
if d==0{c=b
}else{e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(d)+12)
*_i32(a,uint32(l1))=e-f
c=1
}
}
return c
}
func Fn18888(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,d,b,e,j,f,g,c,k,l int32
if l0!=0{goto b
}
if l1==0{goto a
}
if l2==0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto a
}
b=l1
e=d
c:j=Fn37990(m,l2,e)
a=m.M
if j==0{goto d
}
f=b+20
g= *_i32(a,uint32(f))
if g!=0{b=f
e=g
goto c
}
a:c=0
e:if c==0{goto f
}
k=Fn18897(m,c,l3)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return k
b:h=Fn18879(m,l0,l2,l3)
a=m.M
i=m.ExcPending
if i==0{return h
}
g:return 0
d:c=b
goto e
f:return 1
}
func Fn18889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,d,b,e,j,f,g,c,k,l int32
if l0!=0{goto b
}
if l1==0{goto a
}
if l2==0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto a
}
b=l1
e=d
c:j=Fn37990(m,l2,e)
a=m.M
if j==0{goto d
}
f=b+20
g= *_i32(a,uint32(f))
if g!=0{b=f
e=g
goto c
}
a:c=0
e:if c==0{goto f
}
k=Fn18915(m,c,l3)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return k
b:h=Fn18885(m,l0,l2,l3,0)
a=m.M
i=m.ExcPending
if i==0{return h
}
g:return 0
d:c=b
goto e
f:return 1
}
func Fn18890(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h,i,d,b,e,j,f,g,c,k,l int32
if l0!=0{goto b
}
if l1==0{goto a
}
if l2==0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto a
}
b=l1
e=d
c:j=Fn37990(m,l2,e)
a=m.M
if j==0{goto d
}
f=b+20
g= *_i32(a,uint32(f))
if g!=0{b=f
e=g
goto c
}
a:c=0
e:if c==0{goto f
}
k=Fn18917(m,c,l3,l4)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return k
b:h=Fn18886(m,l0,l2,l3,l4)
a=m.M
i=m.ExcPending
if i==0{return h
}
g:return 0
d:c=b
goto e
f:return 1
}
func Fn18891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,i,d,b,e,j,f,g,c,k,l int32
if l0!=0{goto b
}
if l1==0{goto a
}
if l2==0{goto a
}
d= *_i32(a,uint32(l1))
if d==0{goto a
}
b=l1
e=d
c:j=Fn37990(m,l2,e)
a=m.M
if j==0{goto d
}
f=b+20
g= *_i32(a,uint32(f))
if g!=0{b=f
e=g
goto c
}
a:c=0
e:if c==0{goto f
}
k=Fn18910(m,c,l3)
a=m.M
l=m.ExcPending
if l!=0{goto g
}
return base.B2i32(0<k)
b:h=Fn18882(m,l0,l2,l3)
a=m.M
i=m.ExcPending
if i==0{return h
}
g:return 0
d:c=b
goto e
f:return 1
}
func Fn18914(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn18913(m,l0,l1,a+12,l3,5)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn18957(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
Fn18829(m,b,9131519,252)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+4)
Fn18829(m,d,9131519,253)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9131519,254)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn18972(m*base.Module,l0 int32,l1 int32)int32{var b,c,d,e,f,a int32
b=0
if l0==b{goto c
}
c=Fn18961(m,l0,1,l1)
d=m.ExcPending
if d!=0{goto a
}
if c<0{a=b
goto b
}
if c!=0{a=1
goto b
}
e=Fn18962(m,l0)
f=m.ExcPending
if f!=0{goto a
}
a=e
b:return a
c:return 0
a:return 0
}
func Fn19047(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1))
if c==d{b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=b+1
e= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(e+b<<2))=l0
}else{}
return
}
func Fn19168(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,f,g,h,i,d int32
b= *_i32(a,uint32(l0)+8)
c=Fn19807(m,b,l1,-1)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
if 0<=c{goto b
}
d=0
c:return d
a:return 0
b:f=Fn19808(m,b,c)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn19816(m,f,0)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
d=h
goto c
}
func Fn19227(m*base.Module,l0 int64,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=g
b=Fn18843(m,l1,12,9118368,627)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto c
}
b:return
a:return
c:d= *_i32(a,uint32(b)+4)
e=Fn19434(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
*_i32(a,uint32(b)+4)=e
g=Fn19448(m,l2,b)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
goto b
goto b
}
func Fn19286(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,g,h,c int32
d=0
b=Fn18739(m,l0,5)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b==0{c=d
}else{f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f))
if base.B2i32(g==1)==0{c=d
}else{h= *_i32(a,uint32(b)+4)
c=h
}
}
return c
}
func Fn19295(m*base.Module,l0 int32)int32{a:=m.M
var b,e,f,g,c,d int32
b= *_i32(a,uint32(l0)+28)
e= *_i32(a,uint32(l0)+32)
if uint32(e)<=uint32(b){f= *_i32(a,uint32(l0)+4)
g= *_i32(a,uint32(l0)+16)
if uint32(g)<=uint32(f){c=b
}else{c=0
}
d=c
}else{d=0
}
return d
}
func Fn19378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
if l1!=0{b= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l2))=c
}else{}
if l3!=0{d= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(l3))=d
}else{}
return
}
func Fn19393(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j int32
b= *_i32(a,uint32(l0))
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
f= *_i32(a,uint32(l0)+8)
Fn17305(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h= *_i32(a,uint32(l0)+12)
Fn17305(m,h)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18829(m,l0,9124828,19)
a=m.M
j=m.ExcPending
if j==0{return
}
a:return
}
func Fn19432(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+16)
if b==l1{}else{c= *_i32(a,uint32(l0))
if c<2{}else{*_i32(a,uint32(l0)+8)=0
}
}
*_i32(a,uint32(l0)+16)=l1
return b
}
func Fn19453(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
}else{if l1<0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)))
if d<=l1{b=a
}else{e= *(*int32)(unsafe.Add(c,uint32(l0)+4))
f= *(*int32)(unsafe.Add(c,uint32(e+l1<<2)))
b=f
}
}
}
return b
}
func Fn19475(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0)+44)
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9129079,413,8676938)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,44,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn19496(m*base.Module){a:=m.M
var b,c,d int32
b=Fn18783(m,14,0,11949,11950,11951)
a=m.M
c=m.ExcPending
if c!=0{return
}
d=1
*(*uint8)(unsafe.Add(a,_consts[166]))=uint8(d)
*(*int32)(unsafe.Add(a,_consts[167]))=b
return
}
func Fn19498(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,e,d int32
b= *_i32(a,uint32(l2))
if b!=0{goto a
}
b:d=0
c:return d
a:c=Fn18843(m,b,8,9127807,74)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
*_i32(a,uint32(l2))=c
if c!=0{d=1
goto c
}
goto b
d:return 0
}
func Fn19591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
switch l0-1{case 0:goto a
default:case 2:goto b
}
c:return 1
b:c= *_i32(a,uint32(b)+8)
Fn19982(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto d
}
goto c
a: *_i32(a,uint32(b)+8)=0
return 1
d:return 0
}
func Fn19625(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1))
c=Fn19626(m,l2,b,l3,8557655)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
e= *_i32(a,uint32(l1)+4)
f=Fn19626(m,l2,e,l3,8555279)
a=m.M
g=m.ExcPending
if g==0{return f
}
a:return 0
b:return 0
}
func Fn19791(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var f,k,l,g,a,h,c,n,i,o,p,d,e,q,r,u int32
var j,s,t int32
f=Fn37997(m,l1)
b=m.M
if f==0{goto b
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
if k==0{goto c
}
l=1
g=l0+l
a=l1
h=f-l
c=k
d:n=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if c!=n{d=a
e=c
goto a
}
if n==0{d=a
e=c
goto a
}
if h==0{d=a
e=c
goto a
}
i=1
o=a+i
p=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if p!=0{g=g+i
a=o
h=h-i
c=p
goto d
}
d=o
e=0
a:q=d
r=e
e:u=int32(*(*uint8)(unsafe.Add(b,uint32(q))))
j=r-u
f:if j!=0{goto g
}
s=int32(*(*uint8)(unsafe.Add(b,uint32(l0+f))))
t=base.B2i32(s!=46)&base.B2i32(s!=0)
h:return t
b:j=0
goto f
c:q=l1
r=0
goto e
g:t=j
goto h
}
func Fn19815(m*base.Module,l0 int32)int32{a:=m.M
var c,d,b,e,f int32
if l0!=0{f= *_i32(a,uint32(l0))
return f
}
Fn17928(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn17929(m,9120913,417,8520313)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
Fn17930(m,11,786690,b,b)
a=m.M
e=m.ExcPending
if e==0{return 0
}
a:return 0
}
func Fn19834(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,c,e,d,f,g,b int32
a=0
if l1==a{b=a
goto a
}
c=Fn19854(m,l0,27911152)
e=m.ExcPending
if e!=0{goto b
}
if c==0{b=a
goto a
}
d=1
f=Fn19845(m,c,d,l1,d,l2,l3)
g=m.ExcPending
if g!=0{goto b
}
b=base.B2i32(0<f)
a:return b
b:return 0
}
func Fn19835(m*base.Module,l0 int32,l1 int32)int32{var a,c,d,e,f,b int32
a=0
if l1==a{b=a
goto a
}
c=Fn19854(m,l0,27911104)
d=m.ExcPending
if d!=0{goto b
}
if c==0{b=a
goto a
}
e=Fn19846(m,c,2,l1,1)
f=m.ExcPending
if f!=0{goto b
}
b=base.B2i32(0<e)
a:return b
b:return 0
}
func Fn19836(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,c,d,e,f,b int32
a=0
if l1==a{b=a
goto a
}
c=Fn19854(m,l0,27911200)
d=m.ExcPending
if d!=0{goto b
}
if c==0{b=a
goto a
}
e=Fn19845(m,c,3,l1,0,l2,l3)
f=m.ExcPending
if f!=0{goto b
}
b=base.B2i32(e!=0)
a:return b
b:return 0
}
func Fn19891(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
Fn19889(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *_i32(a,uint32(l0)+4)
if b!=0{goto d
}
e:Fn19451(m,b,12237)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn18829(m,l0,9131921,186)
a=m.M
f=m.ExcPending
if f==0{goto c
}
a:return
d: *_i32(a,uint32(b)+24)=12236
goto e
}
func Fn19895(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
if b==0{goto a
}
c=int32(*_u8(a,uint32(b)))
if c&8==0{goto a
}
Fn18829(m,l0,9132025,625)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn19935(m*base.Module)int32{b:=m.M
var a,c int32
a=Fn18827(m,88,9126223,356)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+36))= -1
*(*int64)(unsafe.Add(b,uint32(a)+28))= -4294967296
}else{}
return a
}
func Fn19970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b,d,e,f int32
c= *_i32(a,uint32(l1))
if c==0{}else{if l0!=5{}else{b= *_i32(a,uint32(c)+24)
if b==0{}else{d=12263
e= *_i32(a,uint32(b)+16)
if e==d{}else{f= *_i32(a,uint32(b))
if f<2{}else{*_i32(a,uint32(b)+8)=0
}
}
*_i32(a,uint32(b)+16)=d
}
}
}
return 1
}
func Fn20018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,e,a,f,d int32
c=1
if l0!=c{d=c
goto a
}
e= *(*int32)(unsafe.Add(b,uint32(l1)))
a=Fn19435(m)
b=m.M
f=m.ExcPending
if f!=0{goto b
}
if a!=0{goto c
}
d: *(*int32)(unsafe.Add(b,uint32(e)+24))=a
if a!=0{d=c
goto a
}
d=0
a:return d
b:return 0
c: *(*int32)(unsafe.Add(b,uint32(a)+24))=12288
goto d
}
func Fn20146(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,376,9126805,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24403520
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20148(m*base.Module,l0 int32)int32{d:=m.M
var b,a,e,c int32
b=0
if l0==b{c=b
goto a
}
a=Fn18843(m,l0,376,9126805,44)
d=m.M
e=m.ExcPending
if e!=0{goto b
}
if a==0{c=b
goto a
}
*(*int32)(unsafe.Add(d,uint32(a)+100))=a+128
c=a
a:return c
b:return 0
}
func Fn20150(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,376,9126805,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24403520
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=24
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20152(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,376,9126805,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24403520
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=32
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20160(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var c,a,b int32
c=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
a=2
if int32(uint32(c)>>(uint(a)%32))&14+a==l2{if l2!=0{base.MemoryCopy(m,l1,l0+16,l2)
}else{}
b=l2
}else{b=0
}
return b
}
func Fn20164(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,904,9126598,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24404032
*(*int32)(unsafe.Add(b,uint32(a)+4))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20168(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,904,9126598,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24404032
*(*int32)(unsafe.Add(b,uint32(a)+4))=24
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20170(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,904,9126598,28)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24404032
*(*int32)(unsafe.Add(b,uint32(a)+4))=32
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var a,b int32
if l5!=0{goto a
}
Fn20207(m,l0,l1,l2,l3,l4,12492)
b=m.ExcPending
if b!=0{goto b
}
return
a:Fn20206(m,l0,l1,l2,l3,l4,12432)
a=m.ExcPending
if a==0{return
}
b:return
}
func Fn20336(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,392,9126909,25)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24415200
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20339(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,392,9126909,25)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24415200
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=24
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20340(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,392,9126909,25)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24415200
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=32
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20344(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,928,9126702,23)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24415608
*(*int32)(unsafe.Add(b,uint32(a)+4))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20347(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,928,9126702,23)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24415608
*(*int32)(unsafe.Add(b,uint32(a)+4))=24
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20348(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,928,9126702,23)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24415608
*(*int32)(unsafe.Add(b,uint32(a)+4))=32
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20383(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var a,b int32
if l5!=0{goto a
}
Fn20207(m,l0,l1,l2,l3,l4,12721)
b=m.ExcPending
if b!=0{goto b
}
return
a:Fn20206(m,l0,l1,l2,l3,l4,12720)
a=m.ExcPending
if a==0{return
}
b:return
}
func Fn20398(m*base.Module,l0 int32)int32{a:=m.M
var b int32
var c,d int64
b=int32(*_u8(a,uint32(l0)+80))
if b&4!=0{c= *_i64(a,uint32(l0))
*_i64(a,uint32(l0)+160)=c
d= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+168)=d
}else{}
*_i32(a,uint32(l0)+240)=0
return 1
}
func Fn20441(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,c int32
a=Fn18827(m,240,9126961,25)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+108))=24430032
*(*int32)(unsafe.Add(b,uint32(a)+16))= -1
*(*int64)(unsafe.Add(b,uint32(a)+4))=51539607560
*(*int32)(unsafe.Add(b,uint32(a)+12))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
f=e&225
*(*uint8)(unsafe.Add(b,uint32(a)))=uint8(f)
c=a
}else{c=0
}
return c
}
func Fn20448(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,f,g,c int32
a=Fn18827(m,776,9126754,25)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+20))= -1
*(*int32)(unsafe.Add(b,uint32(a)))=6
*(*int64)(unsafe.Add(b,uint32(a)+8))= -4294967284
*(*int32)(unsafe.Add(b,uint32(a)+204))=24430184
*(*int32)(unsafe.Add(b,uint32(a)+4))=16
e=int32(*(*uint8)(unsafe.Add(b,uint32(a)+52)))
f=e|2
*(*uint8)(unsafe.Add(b,uint32(a)+52))=uint8(f)
g=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+200))=g
c=a
}else{c=0
}
return c
}
func Fn20454(m*base.Module,l0 int32)int32{b:=m.M
var a,e,c,d,f,g int32
a=Fn18827(m,416,9122646,80)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+112))=24430440
*(*int32)(unsafe.Add(b,uint32(a)+56))=65537
*(*int32)(unsafe.Add(b,uint32(a)+64))=16
c=32
*(*int32)(unsafe.Add(b,uint32(a)+60))=c
d=1
*(*int32)(unsafe.Add(b,uint32(a)+68))=d
f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|int32(uint32(base.I32_wrap_i64(int64(2)))>>3)&c|d
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
}else{}
return a
}
func Fn20472(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64,l6 int32)int32{b:=m.M
var a,e,f,g,c,h,i,j,d int32
a=Fn18827(m,520,9125554,30)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l5&512!=0{f=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
g=f|64
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(g)
}else{}
*(*int32)(unsafe.Add(b,uint32(a)+112))=l6
*(*int32)(unsafe.Add(b,uint32(a)+56))=l1
c=3
*(*int32)(unsafe.Add(b,uint32(a)+64))=int32(uint32(l4)>>(uint(c)%32))
*(*int32)(unsafe.Add(b,uint32(a)+60))=int32(uint32(l2)>>(uint(c)%32))
*(*int32)(unsafe.Add(b,uint32(a)+68))=int32(uint32(l3)>>(uint(c)%32))
h=int32(*(*uint8)(unsafe.Add(b,uint32(a)+80)))
i=h|int32(uint32(base.I32_wrap_i64(l5))>>(uint(c)%32))&32|1
*(*uint8)(unsafe.Add(b,uint32(a)+80))=uint8(i)
if l0!=0{j=Fn2675(m,l0)
b=m.M
*(*int32)(unsafe.Add(b,uint32(a)+120))=j
}else{}
d=a
}else{d=0
}
return d
}
func Fn20533(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+92)
if b==0{goto a
}
c= *_i32(a,uint32(l0)+88)
Fn18829(m,c,9125473,145)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
*_i64(a,uint32(l0)+88)=0
a:return
b:return
}
func Fn20577(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,152,9120355,192)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(152))
b=a
}else{b=0
}
return b
}
func Fn20588(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,296,9120355,193)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(296))
b=a
}else{b=0
}
return b
}
func Fn20625(m*base.Module,l0 int32)int32{a:=m.M
base.MemoryFill(m,l0+16,int32(0),int32(76))
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return 1
}
func Fn20671(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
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
Fn20670(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9118877,144)
a=m.M
g=m.ExcPending
if g==0{goto c
}
a:return
}
func Fn20672(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l1&3==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+144))
if d==0{b=a
goto a
}
if l1&1!=0{goto c
}
b:b=1
a:return b
c:e= *(*int32)(unsafe.Add(c,uint32(l0)+148))
if e==0{b=a
goto a
}
goto b
goto b
}
func Fn20719(m*base.Module,l0 int32,l1 int32){var a,b int32
if l1&7==0{b=l1
}else{a=l0+80
base.MemoryCopy(m,a,l1,int32(128))
b=a
}
Fn20716(m,l0,b,1)
return
}
func Fn20723(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,96,9120449,287)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(96))
b=a
}else{b=0
}
return b
}
func Fn20731(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,112,9120449,294)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(112))
b=a
}else{b=0
}
return b
}
func Fn20740(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,112,9120449,301)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(112))
b=a
}else{b=0
}
return b
}
func Fn20746(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,112,9120449,307)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(112))
b=a
}else{b=0
}
return b
}
func Fn20752(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,216,9120449,313)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(216))
b=a
}else{b=0
}
return b
}
func Fn20761(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,216,9120449,320)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(216))
b=a
}else{b=0
}
return b
}
func Fn20767(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,216,9120449,327)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(216))
b=a
}else{b=0
}
return b
}
func Fn20773(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,216,9120449,334)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(216))
b=a
}else{b=0
}
return b
}
func Fn20792(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,400,9120309,528)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(400))
b=a
}else{b=0
}
return b
}
func Fn20828(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var d,e,f,g,a,b int32
d=0
e= *(*int32)(unsafe.Add(c,uint32(l0)+392))
if e==d{b=d
goto a
}
if l3!=0{goto b
}
a=1
c:if l2==0{b=a
goto a
}
*(*int32)(unsafe.Add(c,uint32(l2)))=l3
b=a
a:return b
b:f=Fn20784(m,l0,l1,l3)
c=m.M
g=m.ExcPending
if g==0{a=f
goto c
}
return 0
}
func Fn20862(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=b
c= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=c
d= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=d
e= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=e
return
}
func Fn20897(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l1&3==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+128))
if d==0{b=a
goto a
}
if l1&1!=0{goto c
}
b:b=1
a:return b
c:e= *(*int32)(unsafe.Add(c,uint32(l0)+140))
if e==0{b=a
goto a
}
goto b
goto b
}
func Fn20930(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24450784
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20937(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24450888
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20939(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24450940
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20941(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24450992
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20942(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451044
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20943(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451096
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20944(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451148
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20945(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451200
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20946(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451252
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20947(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451304
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20948(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451356
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20950(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451408
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20951(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451460
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20952(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451512
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20953(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451564
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20955(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451616
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20956(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451668
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20957(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451720
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20958(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451772
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20959(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451824
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20960(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451876
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20961(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451928
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20962(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24451980
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20963(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452032
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20964(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452084
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20965(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452136
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20966(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452188
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20967(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452240
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20968(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452292
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20969(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452344
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20970(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452396
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20971(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452448
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20972(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452500
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20973(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452552
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20974(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452604
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20975(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452656
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20976(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452708
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20977(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452760
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20978(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452812
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20979(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452864
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20980(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452916
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20981(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24452968
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20982(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453020
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20983(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453072
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20984(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453124
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20985(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453176
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20986(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453364
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20987(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453416
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20988(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453468
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20989(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453520
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20990(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453572
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20991(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453624
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20992(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453676
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20993(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453728
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20994(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453780
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20995(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453832
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20996(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453884
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20997(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453936
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20998(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24453988
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn20999(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454040
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21001(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454092
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21002(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454144
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21003(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454196
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21004(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454248
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21005(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454300
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21006(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454352
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21007(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454404
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21008(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454456
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21009(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,272,9118978,165)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24454508
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21018(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+32))
d= *(*int32)(unsafe.Add(b,uint32(l1)+260))
a= *(*int32)(unsafe.Add(b,uint32(d)+12))
if c&4!=0{return base.B2i32(a==1172)|base.B2i32(a==408)
}
return base.B2i32(a!=1172)
}
func Fn21057(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,12,9119092,66)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=24454752
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21061(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,12,9119092,66)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=24454780
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21068(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,268,9119035,73)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24455344
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21075(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,268,9119035,73)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+260))=24455416
*(*int32)(unsafe.Add(b,uint32(a)))=l0
}else{}
return a
}
func Fn21083(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
Fn18937(m,l0+16)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+12)
Fn18028(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(l0)+40)
Fn18829(m,e,9118415,1147)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn18829(m,l0,9118415,1148)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
}
func Fn21463(m*base.Module,l0 int32)int32{c:=m.M
var a,b,d int32
a=l0
a:b= *(*int32)(unsafe.Add(c,uint32(a)))
if b==0{return 0
}
if b!=42{a=a+8
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(a+4)))
return d
}
func Fn21471(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,40,9129468,98)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=0
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn21504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=0
if l1==b{c=b
goto a
}
if l0==0{c=b
goto a
}
d= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=d+1
*_i32(a,uint32(l0)+8)=l1
e= *_i32(a,uint32(l0)+4)
f=Fn18404(m,e,l2)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
c=f
a:return c
b:return 0
}
func Fn21510(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9284550,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18409(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21511(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9284550,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18408(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21513(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9286569,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18409(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21514(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9286569,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18408(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9186290,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18409(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21517(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18405(m,d,9186290,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18408(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18407(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn21670(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c int32
a=Fn18827(m,76,9131015,351)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+72))=1
*(*int32)(unsafe.Add(b,uint32(a)))=l0
c=a
}else{c=0
}
return c
}
func Fn21680(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn18827(m,40,9126502,197)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{if l0==0{c=0
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=e
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
}else{}
return a
}
func Fn21696(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn18827(m,40,9126375,161)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{if l0==0{c=0
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=e
}
*(*int32)(unsafe.Add(b,uint32(a)+16))=1
*(*int32)(unsafe.Add(b,uint32(a)+8))=c
}else{}
return a
}
func Fn21709(m*base.Module,l0 int32)int32{b:=m.M
var a,d,c int32
a=Fn18826(m,48,9126436,52)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{c=0
*(*int32)(unsafe.Add(b,uint32(a)+44))=c
*(*int64)(unsafe.Add(b,uint32(a)+36))=0
*(*int32)(unsafe.Add(b,uint32(a)))=c
}else{}
return a
}
func Fn21717(m*base.Module,l0 int32)int32{b:=m.M
var a,d,e,c int32
a=Fn18826(m,12,9126335,51)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{if l0==0{c=0
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=e
}
*(*int64)(unsafe.Add(b,uint32(a)+4))=0
*(*int32)(unsafe.Add(b,uint32(a)))=c
}else{}
return a
}
func Fn21724(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,12,9126541,100)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn21863(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+4)
c=1
*_i32(a,uint32(l0)+4)=b-c
if c<b{goto a
}
Fn18829(m,l0,9121610,61)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a:return
b:return
}
func Fn21865(m*base.Module,l0 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,8,9121610,36)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=1
if l0==0{c=0
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+4))
c=f
}
*(*int32)(unsafe.Add(b,uint32(a)))=c
d=a
}else{d=0
}
return d
}
func Fn21907(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:Fn18832(m,l0+8,32)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+4)
Fn18829(m,c,9121993,548)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9121993,549)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn21996(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,a int32
c=0
if l1!=4{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
e= *(*int32)(unsafe.Add(b,uint32(d)+88))
if e&61440!=4096{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l0)))=0
a=d
}
}
return a
}
func Fn22013(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0!=0{goto b
}
c:return
b:Fn18832(m,l0+12,96)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+8)
Fn18829(m,c,9122042,430)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn18829(m,l0,9122042,431)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn22037(m*base.Module,l0 int32)int32{a:=m.M
var d,f,b,e int32
var c int64
d=Fn18827(m,360,9127607,51)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if d!=0{b=d+232
c=0
*_i64(a,uint32(b)+4)=c
*_i32(a,uint32(b))=16842816
*_i64(a,uint32(b)+12)=c
*_i64(a,uint32(b)+20)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+36)=c
*_i64(a,uint32(b)+44)=c
*_i64(a,uint32(b)+52)=c
*_i32(a,uint32(b)+60)=0
e=d
}else{e=0
}
return e
}
func Fn22038(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18827(m,360,9127607,67)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(360))
b=a
}else{b=0
}
return b
}
func Fn22047(m*base.Module,l0 int32)int32{a:=m.M
var c,f,b,e int32
var d int64
c=Fn18827(m,184,9127607,51)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if c!=0{b=c+120
d=0
*_i64(a,uint32(b)+4)=d
*_i32(a,uint32(b))=16842784
*_i64(a,uint32(b)+12)=d
*_i64(a,uint32(b)+20)=d
*_i32(a,uint32(b)+28)=0
e=c
}else{e=0
}
return e
}
func Fn22048(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18827(m,184,9127607,67)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(184))
b=a
}else{b=0
}
return b
}
func Fn22106(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,256,9120172,73)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(256))
b=a
}else{b=0
}
return b
}
func Fn22118(m*base.Module,l0 int32)int32{var a,c,b int32
a=Fn18826(m,144,9119813,82)
c=m.ExcPending
if c!=0{return 0
}
if a!=0{base.MemoryCopy(m,a,l0,int32(144))
b=a
}else{b=0
}
return b
}
func Fn22143(m*base.Module,l0 int32)int32{a:=m.M
var e,b,c,f,g,d,h int32
if l0==0{goto b
}
e= *_i32(a,uint32(l0)+12)
b=1
c=int32(uint32(e)>>(uint(b)%32))&b
c:if c==0{goto d
}
Fn17928(m)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
Fn17929(m,9130260,1021,8464291)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
d=0
Fn17930(m,57,183,d,d)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
return 0
b:c=0
goto c
d:return 1
a:return 0
}
func Fn22211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a,c int32
a=Fn18827(m,48,9129765,62)
b=m.M
c=m.ExcPending
if c!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))=0
*(*int32)(unsafe.Add(b,uint32(a)))=l0
*(*int32)(unsafe.Add(b,uint32(a)+16))=2147483647
}else{}
return a
}
func Fn22306(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,g,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+336))
if d==0{b=a
goto a
}
e=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+16)))
if e&1!=0{b=a
goto a
}
f=Fn17992(m,d,l1,l2)
c=m.M
g=m.ExcPending
if g!=0{goto b
}
b=f
a:return b
b:return 0
}
func Fn22361(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,e,f,c,d int32
a=Fn18827(m,532,9129973,176)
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
func Fn22399(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+4)
Fn18829(m,b,9129874,198)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+12)
Fn18459(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(l0)+8)
Fn21866(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn18829(m,l0,9129874,201)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn22402(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18468(m,d,9324027,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18471(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18470(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn22405(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18468(m,d,9274984,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18471(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18470(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn22407(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18468(m,d,9388296,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18471(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18470(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn22409(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,d,b,g,h,i,j,e int32
c=0
if l1==c{goto b
}
f= *_i32(a,uint32(l1)+4)
d=f
c:b=Fn18468(m,d,9324086,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if b!=0{goto d
}
e=c
e:return e
b:d=0
goto c
a:return 0
d:h=Fn18471(m,b)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
Fn18470(m,b)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
e=h
goto e
}
func Fn22418(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+576)
d= *_i32(a,uint32(l0)+264)
e= *_i32(a,uint32(l0)+304)
f=Fn20680(m,b,c,l3,l4,l0+8,d,e,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
return f
}
func Fn22449(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l0==b{c=b
goto a
}
d=int32(*_u8(a,uint32(l0)+16))
if d&1!=0{c=b
goto a
}
e=Fn22437(m,l0,l1,l2,l3)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
g=int32(*_u8(a,uint32(l0)+16))
h=g|2
*_u8(a,uint32(l0)+16)=uint8(h)
c=e
a:return c
b:return 0
}
func Fn22569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l0)+332)
if b!=0{goto a
}
b:d= *_i32(a,uint32(l0)+8)
e=Fn22564(m,l3,l4,l1,l2,d)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
c=e
d:return c
a:if l4!=b{c=0
goto d
}
goto b
c:return 0
}
func Fn22572(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,f,g,h,i,b int32
a=0
if l0==a{b=a
goto a
}
d= *(*int32)(unsafe.Add(c,uint32(l0)+328))
if d==0{b=a
goto a
}
e=Fn22573(m,l0)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
if e==0{b=a
goto a
}
g= *(*int32)(unsafe.Add(c,uint32(l0)+328))
h=Fn17992(m,g,l1,l2)
c=m.M
i=m.ExcPending
if i!=0{goto b
}
b=base.B2i32(h!=0)
a:return b
b:return 0
}
func Fn22598(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l2)+4)
f= *_i32(a,uint32(l2))
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn22756(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var a,b int32
if l5!=0{goto a
}
Fn20207(m,l0,l1,l2,l3,l4,15513)
b=m.ExcPending
if b!=0{goto b
}
return
a:Fn20206(m,l0,l1,l2,l3,l4,15512)
a=m.ExcPending
if a==0{return
}
b:return
}
func Fn22779(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(l0)+24)=b
c= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=c
d= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=d
e= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=e
return
}
func Fn22997(m*base.Module,l0 int32,l1 int64){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+17))
if c&144!=0{Fn22916(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
e=4
*_u16(a,uint32(b)+16)=uint16(e)
*_i64(a,uint32(b))=l1
return
}
func Fn23042(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn22929(m,l0,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn23107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b=Fn23101(m,l0,l1,1,l2,l3)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b==0{goto c
}
b:f=Fn22912(m,l0,b)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
c=f
d:return c
a:return 0
c:e=int32(*_u8(a,uint32(l0)+87))
if e==0{c=0
goto d
}
goto b
goto b
}
func Fn23167(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
var g int64
b= *_i32(a,uint32(l0)+72)
c= *_i32(a,uint32(b)+20)
Fn22906(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e= *_i32(a,uint32(c)+228)
g= *_i64(a,uint32(e)+16)
if g==0{goto c
}
b:return
a:return
c:Fn22970(m,c)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn23229(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b int32
c=2
*_u8(a,uint32(l0)+148)=uint8(c)
*_i32(a,uint32(l0)+36)=787
Fn22915(m,l0,9058580,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
e=int32(*_i8(a,uint32(l0)+150))
if 0<=e{b=1
}else{b=787
}
return b
}
func Fn23289(m*base.Module,l0 int32)int64{a:=m.M
var c,d,b,e,f int32
var g,h int64
Fn23008(m,l0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
d= *_i32(a,uint32(l0)+20)
g=int64(*_u32(a,uint32(d)+36))
b= *_i32(a,uint32(l0)+116)
h=int64(*_u32(a,uint32(b)+4))
e= *_i32(a,uint32(l0)+40)
f= *_i32(a,uint32(b)+56)
return g*(h-1)+base.I64_extend_i32_s(e-f)
}
func Fn23293(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
_=f
b= *_i32(a,uint32(l0)+8)
c=int32(*_u8(a,uint32(b)))
if c==0{goto a
}
d=0
*_u8(a,uint32(b))=uint8(d)
e= *_i32(a,uint32(l0)+32)
if e<2{goto a
}
f=Fn23221(m,b)
a=m.M
g=m.ExcPending
if g!=0{goto b
}
a:return
b:return
}
func Fn23320(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,f,g,h,c int32
d= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0))
*_i32(a,uint32(d)+4)=e
b=Fn22948(m,l0,0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b!=0{goto b
}
g=Fn22947(m,l0,0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=g
c:return c
a:return 0
b:c=b
goto c
}
func Fn23335(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l1))
if c==0{goto a
}
b:e=Fn23267(m,l3,l2,b,0)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
return e
a:Fn23281(m,l5,l4,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l1))=1
goto b
}
c:return 0
}
func Fn23345(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
d=Fn22878(m,l2,l3,8635152,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return 0
}
func Fn23346(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+40)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23349(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,b,f,g,h int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+52)
m.T0[f].(func(*base.Module,int32,int32))(m,b,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn23351(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+60)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23353(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(b)+72)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn23405(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f int32
var b int64
c=l1
d=Fn23400(m,l0,1)
a=m.M
e=m.ExcPending
if e!=0{return
}
if d==0{b= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=b+1
f= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(f+base.I32_wrap_i64(b)))=uint8(c)
}else{}
return
}
func Fn23529(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b,e int32
c=int32(*_u8(a,uint32(l1)))
if c!=169{}else{d= *_i32(a,uint32(l0)+16)
b=int32(*_u8(a,uint32(l1)+2))
if b<d{}else{e=b+1
*_u8(a,uint32(l1)+2)=uint8(e)
}
}
return 0
}
func Fn23558(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,f int32
if l1==1{goto a
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+16)
d= *_i32(a,uint32(c+l1<<4)+4)
e=int32(*_u8(a,uint32(d)+9))
if e==0{goto a
}
Fn23638(m,l0,l1,l2,l3,l4)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return
b:return
}
func Fn23562(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,b,e int32
if l1==0{goto a
}
c= *_i32(a,uint32(l0)+528)
if c==0{goto b
}
c:Fn22849(m,l0,l1)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
a:return
b:d= *_i32(a,uint32(l1)+24)
b=d-1
*_i32(a,uint32(l1)+24)=b
if b!=0{goto a
}
goto c
d:return
}
func Fn23672(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b=int32(*_u8(a,uint32(l1)))
if b!=172{goto a
}
c=int32(*_u8(a,uint32(l1)+7))
if c&1==0{goto a
}
d= *_i32(a,uint32(l0)+24)
e= *_i32(a,uint32(l1)+44)
Fn23674(m,d,e)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:return 0
b:return 0
}
func Fn23778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1)+4)
if b&4096==0{}else{c= *_i32(a,uint32(l1)+20)
d=int32(*_u8(a,uint32(c)+7))
if d&32==0{}else{*_i32(a,uint32(l1)+4)=b|64
}
}
return 0
}
func Fn23800(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l2))
c=int32(*_u16(a,uint32(b)+16))
d=int32(*_u8(a,uint32(c&63)+uint32(_consts[168])))
e= *_i32(a,uint32(d<<2)+uint32(_consts[169]))
Fn22991(m,l0,e,-1,1,0)
a=m.M
f=m.ExcPending
if f!=0{return
}
return
}
func Fn23851(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)+17))
if c&144!=0{goto a
}
b:e=8
*_u16(a,uint32(b)+16)=uint16(e)
*_i64(a,uint32(b))=4614256656552045848
return
a:Fn22918(m,b)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn23878(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto a
}
g= *_i32(a,uint32(c)+8)
b=g
b:if b!=0{goto c
}
d:return
a:e=Fn23012(m,l0,24)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return
c: *_i64(a,uint32(b)+8)=1
goto d
}
func Fn23884(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b int32
var h int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto a
}
g= *_i32(a,uint32(c)+8)
b=g
b:h= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+8)=h+1
return
a:e=Fn23012(m,l0,24)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return
}
func Fn23888(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,f,g,b int32
var h int64
c= *_i32(a,uint32(l0)+8)
d=int32(*_i16(a,uint32(c)+16))
if 0<=d{goto a
}
g= *_i32(a,uint32(c)+8)
b=g
b:h= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+16)=h+1
return
a:e=Fn23012(m,l0,24)
a=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return
}
func Fn23958(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+20)
if c!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
Fn23952(m,l0)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(b)+4)=d
goto b
}
return
}
func Fn24043(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,c,e,a int32
d= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if d<=l1+1{a=0
goto a
}
c=Fn24012(m,l0)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
if c!=0{a=c
goto a
}
*(*int32)(unsafe.Add(b,uint32(l0)+32))=l1
a=0
a:return a
b:return 0
}
func Fn24124(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
var e,f int64
*_i32(a,uint32(l0)+36)=0
b= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+44)
Fn24141(m,b,l1,c,l0+32)
a=m.M
d=m.ExcPending
if d!=0{return
}
e= *_i64(a,uint32(l1)+88)
*_i64(a,uint32(l0))=e
f= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l0)+8)=f
return
}
func Fn24140(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d int32
if 0<l3{if l3!=0{b= *_i32(a,uint32(l1))
c= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,b+c,l2,l3)
}else{}
d= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=d+l3
}else{}
return
}
func Fn24150(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l1<b{c=b
}else{d= *_i32(a,uint32(l0)+52)
e= *_i32(a,uint32(d)+16)
if e<=l1{c=b
}else{f= *_i32(a,uint32(d)+20)
g= *_i32(a,uint32(f+l1<<2))
h= *_i32(a,uint32(g)+16)
c=h
}
}
return c
}
func Fn24151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c int32
d=int32(*_u8(a,uint32(l0)+60))
if d&8!=0{goto a
}
b:f= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l1))=f
c=0
c:return c
a:b=Fn24152(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
if b!=0{c=b
goto c
}
goto b
d:return 0
}
func Fn24246(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
_=e
b=0
c=int32(*_u8(a,uint32(l0)+24))
*_u8(a,uint32(l0)+24)=uint8(b)
d= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=b
e=Fn23062(m,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
*_u8(a,uint32(l0)+24)=uint8(c)
return 0
}
func Fn24273(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int64
*_i32(a,uint32(l0)+16)=0
b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i32(a,uint32(l0)+24)=l1
*_i32(a,uint32(l0)+28)=l3
*_i32(a,uint32(l0)+20)=l2
return
}
func Fn24274(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
var c int64
b=0
*_i32(a,uint32(l0)+16)=b
c=0
*_i64(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=c
*_i32(a,uint32(l0)+24)=l1
*_i32(a,uint32(l0)+28)=b
*_i32(a,uint32(l0)+20)=l2
return
}
func Fn24278(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a,e,h,i,f,g int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==c{return 0
}
a=d
e=c
for{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
i= *(*int32)(unsafe.Add(b,uint32(a)+8))
f=h+e-i
g= *(*int32)(unsafe.Add(b,uint32(a)))
if g!=0{a=g
e=f
continue
}
break
break
}
return f
}
func Fn24339(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b int32
if l0==0{goto a
}
if l1== -1{goto a
}
a= *(*int32)(unsafe.Add(c,uint32(l0)+16))
if a==0{goto a
}
d= *(*int32)(unsafe.Add(c,uint32(a)+220))
if l1==d{b=1
goto b
}
a:b=0
b:return b
}
func Fn24399(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b int32
var e int64
a=l0+l1<<4+224
e= *(*int64)(unsafe.Add(c,uint32(a)))
if e<=0{d= *(*int32)(unsafe.Add(c,uint32(a)+8))
b=base.B2i32(0<d)
}else{b=1
}
return b
}
func Fn24404(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
if l1==1{goto b
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if d!=0{a=d
goto a
}
e=12
c:f= *(*int32)(unsafe.Add(b,uint32(e+l0)))
a=f
a:return a
b:c= *(*int32)(unsafe.Add(b,uint32(l0)+24))
if c!=0{a=c
goto a
}
e=20
goto c
}
func Fn24406(m*base.Module,l0 int32){a:=m.M
var c,b,d,e int32
c= *_i32(a,uint32(l0)+440)
if c&16384!=0{}else{*_i32(a,uint32(l0)+440)=c|16384
b= *_i32(a,uint32(l0)+8)
if b==0{}else{d=int32(*_u16(a,uint32(b)+488))
e=d|4
*_u16(a,uint32(b)+488)=uint16(e)
}
}
return
}
func Fn24416(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
b=0
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+12)=16150
*_i32(a,uint32(l0)+8)=16149
*_i32(a,uint32(l0)+4)=16148
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+16)=l2
*_i32(a,uint32(l0)+64)=l1
c=int32(*_u8(a,uint32(l0)+68))
d=c|2
*_u8(a,uint32(l0)+68)=uint8(d)
return
}
func Fn24417(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn24503(m*base.Module,l0 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+16)=b
*_i64(a,uint32(l0))=0
*_i32(a,uint32(l0)+8)=b
*_i32(a,uint32(l0)+24)=b
*_i32(a,uint32(l0)+20)=1048576
*_i32(a,uint32(l0)+12)=b
return
}
func Fn24512(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b==0{goto a
}
c= *_i32(a,uint32(l0))
if c==0{goto a
}
m.T0[c].(func(*base.Module,int32))(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
a: *_i32(a,uint32(l0)+8)=0
*_i64(a,uint32(l0))=0
return
b:return
}
func Fn24515(m*base.Module)int32{a:=m.M
var e,b,f,c,d int32
e= *(*int32)(unsafe.Add(a,_consts[171]))
b=m.T0[e].(func(*base.Module,int32,int32)int32)(m,1,24)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if b!=0{c=b+4
d=0
*_i32(a,uint32(c)+8)=d
*_i32(a,uint32(c)+12)=d
*_i64(a,uint32(c))=0
*_i32(a,uint32(b)+20)=24
}else{}
return b
}
func Fn24531(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+20)=b
*_i32(a,uint32(l0)+12)=l4
*_i32(a,uint32(l0)+8)=l3
*_i32(a,uint32(l0)+4)=l2
*_i32(a,uint32(l0))=b
*_i32(a,uint32(l0)+16)=l1
return
}
func Fn24555(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,l1)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn24556(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[171]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn24602(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
Fn24597(m,b)
a=m.M
c=m.ExcPending
if c!=0{goto c
}
Fn25153(m,l0+4)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0))=0
e=int32(*_u8(a,uint32(l0)+36))
f=e&254
*_u8(a,uint32(l0)+36)=uint8(f)
goto b
}
c:return
}
func Fn24639(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[172]))
f=m.T0[e].(func(*base.Module,int32)int32)(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn24640(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn24641(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[171]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn24642(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[173]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn24645(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
Fn24631(m,l0,l1)
b=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn25180(m,a+12)
b=m.M
e=m.ExcPending
if e==0{m.G0=a+16
return
}
a:return
}
func Fn24652(m*base.Module,l0 int32){a:=m.M
var c int64
var d,b,e,f int32
c=0
*_i64(a,uint32(l0)+8)=c
d=0
*_u8(a,uint32(l0)+32)=uint8(d)
b=l0+16
*_i32(a,uint32(b)+12)=4096
*_i32(a,uint32(b)+8)=d
*_i64(a,uint32(b))=c
e=int32(*_u8(a,uint32(l0)+50))
f=e&252|3
*_u8(a,uint32(l0)+50)=uint8(f)
return
}
func Fn24653(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
*_i64(a,uint32(l0)+8)=0
c=0
*_u8(a,uint32(l0)+32)=uint8(c)
b=l0+16
d= *_i32(a,uint32(b)+4)
if d!=0{e= *_i32(a,uint32(b))
f=0
*_u8(a,uint32(e))=uint8(f)
}else{}
*_i32(a,uint32(b)+4)=0
g=int32(*_u8(a,uint32(l0)+50))
h=g&254|1
*_u8(a,uint32(l0)+50)=uint8(h)
return
}
func Fn24731(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn24723(m,l0,16283,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn24733(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,h,c,d,e,f,g,a int32
b=2
if l1==0{a=b
}else{if l2==0{a=b
}else{h=m.G0
c=h-16
m.G0=c
d= -1
e=Fn37913(m,l1,d,l2,d,0)
m.G0=c+16
if e==1{f=1
}else{f=2
}
if e!=0{g=f
}else{g=0
}
a=g
}
}
return a
}
func Fn24736(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0))
if b!=0{goto a
}
b:e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,b)
a=m.M
f=m.ExcPending
if f!=0{goto c
}
*_i32(a,uint32(l0))=0
return
a:c= *_i32(a,uint32(b)+16)
Fn24732(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return
}
func Fn24771(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=int32(*_u16(a,uint32(l0)+277))
c=b&61439
*_u16(a,uint32(l0)+277)=uint16(c)
Fn24812(m,l0,7)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l0)+199))
if e&2==0{goto c
}
b:return
a:return
c:Fn24812(m,l0,9)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn24786(m*base.Module,l0 int32)int32{a:=m.M
var b,j,e,o,f,k,g,h,p,l,q,n,c,d,r,s int32
var t,u,i int32
b=0
Fn37763(m)
a=m.M
j=Fn37989(m,l0,61)
a=m.M
if l0==j{goto c
}
e=j-l0
o=int32(*_u8(a,uint32(l0+e)))
if o!=0{c=b
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[174]))
if f==0{c=b
goto a
}
k= *_i32(a,uint32(f))
if k==0{c=b
goto a
}
g=k
h=f+4
d:p=Fn38000(m,l0,g,e)
a=m.M
if p==0{goto e
}
f:n= *_i32(a,uint32(h))
if n!=0{g=n
h=h+4
goto d
}
c=b
a:d=c
g:if d==0{i=b
goto b
}
r=int32(*_u8(a,uint32(d)))
if r==0{i=b
goto b
}
s= *(*int32)(unsafe.Add(a,_consts[175]))
t=m.T0[s].(func(*base.Module,int32)int32)(m,d)
a=m.M
u=m.ExcPending
if u!=0{goto h
}
i=t
b:return i
c:d=0
goto g
i:c=l+1
goto a
e:l=g+e
q=int32(*_u8(a,uint32(l)))
if q==61{goto i
}
goto f
h:return 0
}
func Fn24790(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
Fn25153(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+16)
d= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[d].(func(*base.Module,int32))(m,c)
a=m.M
e=m.ExcPending
if e==0{*_i32(a,uint32(l0)+16)=0
f=int32(*_u8(a,uint32(l0)+20))
g=f&254
*_u8(a,uint32(l0)+20)=uint8(g)
return
}
a:return
}
func Fn24833(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d=Fn24832(m,l0,l1,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn24880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b= *_i32(a,uint32(l0)+16)
c=Fn24405(m,l0,0,1,l1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c!=0{goto c
}
d:i=1
*_u8(a,uint32(l1))=uint8(i)
return c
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
func Fn24913(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,l2)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn24948(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,b int32
c=int32(*_u8(a,uint32(l0)))
d=int32(*_u8(a,uint32(c)+uint32(_consts[176])))
if d==119{goto b
}
a:b=0
c:return b
b:e=int32(*_u8(a,uint32(l0)+1))
f=int32(*_u8(a,uint32(e)+uint32(_consts[176])))
if f==115{b=24604600
goto c
}
goto a
goto a
}
func Fn24954(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
b=Fn37997(m,l0)
a=m.M
if 4294967290<=uint32(b-8){goto a
}
c=0
b:return c
a:d= *_i32(a,uint32(b<<2)+uint32(_consts[177]))
e=m.T0[d].(func(*base.Module,int32)int32)(m,l0)
a=m.M
f=m.ExcPending
if f==0{c=e
goto b
}
return 0
}
func Fn24988(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int64
b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
if l1==0{}else{if l2==0{}else{*_i32(a,uint32(l0)+8)=l2
*_i32(a,uint32(l0))=l1
}
}
return
}
func Fn24990(m*base.Module,l0 int32){a:=m.M
var c,d,e,f int32
var b int64
c=int32(*_u8(a,uint32(l0)+12))
if c&1!=0{goto a
}
b:b=0
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
return
a:d= *_i32(a,uint32(l0))
e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,d)
a=m.M
f=m.ExcPending
if f==0{goto b
}
return
}
func Fn24993(m*base.Module,l0 int32){a:=m.M
var b int32
b=0
*_u16(a,uint32(l0)+24)=uint16(b)
*_i64(a,uint32(l0)+16)= -1
*_i64(a,uint32(l0)+8)=8589934592
*_i32(a,uint32(l0)+4)=l0+24
*_i32(a,uint32(l0))=l0+16
return
}
func Fn25023(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,a,e,h,f,g int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+200))
if d==c{return 0
}
a=d
e=c
for{h= *(*int32)(unsafe.Add(b,uint32(a)+12))
f=e+base.B2i32(h==l1)
g= *(*int32)(unsafe.Add(b,uint32(a)+4))
if g!=0{a=g
e=f
continue
}
break
break
}
return f
}
func Fn25025(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,e,f,g,d int32
c= *_i32(a,uint32(l0)+200)
if c!=0{goto a
}
b:return 0
a:b=c
c:e= *_i32(a,uint32(b))
f= *_i32(a,uint32(e))
g=Fn37990(m,l1,f)
a=m.M
if g==0{goto d
}
d= *_i32(a,uint32(b)+4)
if d!=0{b=d
goto c
}
goto b
d:return b
}
func Fn25026(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,e,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+200))
if c!=0{goto a
}
b:return 0
a:a=c
c:e= *(*int32)(unsafe.Add(b,uint32(a)))
if l1==e{goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)+4))
if d!=0{a=d
goto c
}
goto b
d:return a
}
func Fn25040(m*base.Module,l0 int32)int32{b:=m.M
var c,a,e,d int32
c= *(*int32)(unsafe.Add(b,uint32(l0)+208))
if c!=0{goto a
}
b:return 0
a:a=c
c:e= *(*int32)(unsafe.Add(b,uint32(a)))
if e==24600860{goto d
}
d= *(*int32)(unsafe.Add(b,uint32(a)+4))
if d!=0{a=d
goto c
}
goto b
d:return a
}
func Fn25093(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
_,_=d,e
b= *_i32(a,uint32(l0)+4)
if b!= -1{d=Fn14042(m,b)
a=m.M
}else{}
c= *_i32(a,uint32(l0))
if c!= -1{e=Fn14042(m,c)
a=m.M
}else{}
*_i64(a,uint32(l0))= -1
return
}
func Fn25126(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,g,h,c,i,d int32
e= *_i32(a,uint32(l0)+16)
b=Fn25192(m,e,8746177)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn24803(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
if g!=0{goto b
}
if b==0{goto c
}
c= *_i32(a,uint32(b)+272)
if uint32(c+100)<=107{goto d
}
d=42
e:return d
a:return 0
b:return 42
c:return 0
d:i=int32(*_u8(a,uint32(c)+uint32(_consts[178])))
d=i
goto e
}
func Fn25146(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,f,b,g,h int32
c= *_i32(a,uint32(l0)+16)
d=int32(*_i8(a,uint32(c)+456))
e= *_i32(a,uint32(l0)+736)
if uint32(e)<uint32(l2){f= *_i32(a,uint32(l0)+736)
b=f
}else{b=l2
}
g=Fn24340(m,l0,d,l1,b,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn25151(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,c int32
b= *_i32(a,uint32(l0)+16)
if b!=0{goto b
}
a:e= *_i32(a,uint32(l0)+1580)
f= *_i32(a,uint32(e))
g= *_i32(a,uint32(f)+24)
c=g
c:return c&1
b:d=int32(*_u8(a,uint32(b)+440))
if d&2!=0{c=0
goto c
}
goto a
goto a
}
func Fn25154(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
if b!=0{c=b<<3
if c!=0{d= *_i32(a,uint32(l0))
base.MemoryFill(m,d,int32(0),c)
}else{}
*_i32(a,uint32(l0)+8)= -1
}else{}
return
}
func Fn25156(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,e,c int32
var f int64
b=int32(uint32(l1)>>6)
d= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(d){e= *_i32(a,uint32(l0))
c=e+b<<3
f= *_i64(a,uint32(c))
*_i64(a,uint32(c))=f&base.I64_rotl(int64(-2),base.I64_extend_i32_u(l1))
}else{}
return
}
func Fn25157(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
var f int64
b=int32(uint32(l1)>>6)
d= *_i32(a,uint32(l0)+4)
if uint32(b)<uint32(d){e= *_i32(a,uint32(l0))
f= *_i64(a,uint32(e+b<<3))
c=base.I32_wrap_i64(int64(uint64(f)>>(uint(base.I64_extend_i32_u(l1))%64)))&1
}else{c=0
}
return c
}
func Fn25168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,a,c,d,e int32
if l2==0{goto b
}
a=Fn25405(m,l2,l3)
c=m.ExcPending
if c!=0{goto a
}
if a==0{goto c
}
d=Fn25164(m,l0,l1,a)
e=m.ExcPending
if e!=0{goto a
}
return d
b:Fn25165(m,l0,l1,0)
b=m.ExcPending
if b==0{return 0
}
a:return 0
c:return 27
}
func Fn25255(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,d,b,e,f,c int32
a=Fn24524(m,l3,8696367)
d=m.ExcPending
if d!=0{goto a
}
if a==0{goto b
}
b=l1*l2
e=Fn25394(m,a+276,l0,b)
f=m.ExcPending
if f!=0{goto a
}
if e!=0{goto c
}
c=b
d:return c
a:return 0
b:return-1
c:c=0
goto d
}
func Fn25262(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,f,b,c int32
if 2<=uint32((l1-1)&255){goto a
}
c=l1
b:return c
a:if l0==0{goto c
}
a=1
e= *(*int32)(unsafe.Add(d,uint32(l0)+20))
f=int32(*(*uint16)(unsafe.Add(d,uint32(e)+488)))
if f&a!=0{goto d
}
b=a
e:c=b
goto b
c:return 1
d:b=3
goto e
}
func Fn25271(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if uint32(l0&255)<=121{b= *(*int32)(unsafe.Add(c,uint32(l0&127<<2)+uint32(_consts[179])))
a=b
}else{a=8707918
}
return a
}
func Fn25368(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *(*int32)(unsafe.Add(a,_consts[170]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn25403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c int32
if uint32(l3)<uint32(l1){if l3!=0{base.MemoryCopy(m,l0,l2,l3)
}else{}
b=0
*_u8(a,uint32(l0+l3))=uint8(b)
return
}
if l1!=0{c=0
*_u8(a,uint32(l0))=uint8(c)
}else{}
return
}
func Fn25404(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d int32
c= *(*int32)(unsafe.Add(b,_consts[172]))
a=m.T0[c].(func(*base.Module,int32)int32)(m,l1)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a==0{}else{if l1==0{}else{base.MemoryCopy(m,a,l0,l1)
}
}
return a
}
func Fn25413(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)))
if d==l1&255{*_i32(a,uint32(l0))=b+1
c=0
}else{c=5
}
return c
}
func Fn25414(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)))
if d==32{*_i32(a,uint32(l0))=b+1
c=0
}else{c=5
}
return c
}
func Fn25419(m*base.Module,l0 int32){b:=m.M
var e,a,c,d int32
e= *(*int32)(unsafe.Add(b,uint32(l0)))
a=e
for{c=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if base.B2i32(c!=32)&base.B2i32(c!=9)==0{d=a+1
*(*int32)(unsafe.Add(b,uint32(l0)))=d
a=d
continue
}
break
break
}
return
}
func Fn25421(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,v,b,w,c,d,j,k,l,q,x,y,z,r,n,o int32
var e,s,f,g,h,A,B,C,t,i,u int32
p=0
if l1!=0{goto d
}
b=p
e:w= *_i32(a,uint32(l0)+4)
if b==w{goto f
}
u=p
g:return u
d:v=Fn37997(m,l1)
a=m.M
b=v
goto e
f:c= *_i32(a,uint32(l0))
if c==0{goto c
}
if l1==0{goto c
}
d=int32(*_u8(a,uint32(c)))
if b==0{goto h
}
if d==0{goto i
}
j=c+1
k=l1
l=b
q=d
j:x=int32(*_u8(a,uint32(q)+uint32(_consts[180])))
y=int32(*_u8(a,uint32(k)))
z=int32(*_u8(a,uint32(y)+uint32(_consts[180])))
if x!=z{goto k
}
r=1
n=k+r
o=l-r
e=int32(*_u8(a,uint32(j)))
if e==0{f=n
g=e
h=o
goto a
}
s=1
if l!=s{j=j+s
k=n
l=o
q=e
goto j
}
f=n
g=e
h=o
a:if h==0{goto l
}
A=int32(*_u8(a,uint32(g)+uint32(_consts[180])))
B=int32(*_u8(a,uint32(f)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[180])))
i=base.B2i32(A==C)
b:u=base.B2i32(i!=0)
goto g
c:t=0
i=base.B2i32(c|l1==t)&base.B2i32(b!=t)
goto b
h:f=l1
g=d
h=b
goto a
i:f=l1
g=d
h=b
goto a
k:i=0
goto b
l:i=1
goto b
}
func Fn25428(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var e,b,f,c,d int32
var g int64
e=m.G0
b=e-16
m.G0=b
*_i64(a,uint32(b)+8)=l0
g= *_i64(a,uint32(b+8))
f=Fn37813(m,g,l1)
a=m.M
if f<0{*(*int32)(unsafe.Add(a,_consts[20]))=61
c=0
}else{*_i32(a,uint32(l1)+40)=26783640
*_i64(a,uint32(l1)+32)=0
c=l1
}
m.G0=b+16
if c!=0{d=0
}else{d=43
}
return d
}
func Fn25432(m*base.Module,l0 int64,l1 int32)int32{var a,b,c int32
if 0<=l0{goto a
}
c=0
b:return c
a:if 4294967295<uint64(l0){goto c
}
a=base.I32_wrap_i64(l0)
if uint32(a)<uint32(l1){goto d
}
b=l1
e:c=b
goto b
c:return l1
d:b=a
goto e
}
func Fn25439(m*base.Module,l0 int32)int32{b:=m.M
var c,d,a,e,h,i,f,g int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==c{return 0
}
a=d
e=c
for{h= *(*int32)(unsafe.Add(b,uint32(a)+16))
i= *(*int32)(unsafe.Add(b,uint32(a)+12))
f=e+h-i
g= *(*int32)(unsafe.Add(b,uint32(a)))
if g!=0{a=g
e=f
continue
}
break
break
}
return f
}
func Fn25445(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l1))
c=Fn2322(m,b<<8)
a=m.M
*_i32(a,uint32(l0))=c
d=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(l0)+3)=uint8(d)
e=int32(*_u8(a,uint32(l1)+9))
*_u8(a,uint32(l0)+4)=uint8(e)
f= *_i32(a,uint32(l1)+4)
g=Fn2322(m,f)
a=m.M
*_i32(a,uint32(l0+5))=g
return
}
func Fn25451(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=0
*_u8(a,uint32(l0)+16)=uint8(b)
*_i32(a,uint32(l0)+12)=l2
*_u16(a,uint32(l0)+10)=uint16(b)
*_u8(a,uint32(l0)+9)=uint8(b)
c=8
*_u8(a,uint32(l0)+8)=uint8(c)
*_i32(a,uint32(l0)+4)=l1
*_i32(a,uint32(l0))=4
return
}
func Fn25457(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var b,a,c,e,d int32
b=0
a=l1<<3
if a==b{d=b
goto a
}
c=Fn25565(m,l2,a)
e=m.ExcPending
if e!=0{goto b
}
if c==0{d=b
goto a
}
if a!=0{goto c
}
d:d=c
a:return d
b:return 0
c:base.MemoryCopy(m,c,l0,a)
goto d
}
func Fn25466(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+8)
if b==0{Fn37790(m,8823940,9124524,118,8689699)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d))
return e
}
}
func Fn25471(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+48)
if b==0{Fn37790(m,8778601,9127041,89,8778565)
a=m.M
c=m.ExcPending
if c!=0{return
}
base.Wasm_trap_unreachable()
for{}
}else{d=int32(*_u8(a,uint32(l0)+92))
e=d&(l1^ -1)
*_u8(a,uint32(l0)+92)=uint8(e)
return
}
}
func Fn25479(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l1)+20)
c= *_i64(a,uint32(l0)+20)
if b==c{d= *_i64(a,uint32(l0)+28)
e= *_i64(a,uint32(l1)+28)
return base.B2i32(uint64(d)<uint64(e))
}
return base.B2i32(uint64(b-c)<16777216)
}
func Fn25496(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+1528)
c=int32(*_u8(a,uint32(l0)+1625))
d= *_i32(a,uint32(l0)+1532)
e=Fn25517(m,l0,l0+1524,l0+1520,b,c,0,l1,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn25523(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,t,g,h,i,u,j,v,k,b,w,x,l,n,o,y int32
var c,z,A,d int32
var p,B,q,e,r,s,C int64
f= -1
p=base.I64_extend_i32_s(l1)
t= *_i32(a,uint32(l0)+24)
if t==0{goto a
}
g= *_i32(a,uint32(l0)+4)
B= *_i64(a,uint32(l0)+16)
q=B^p
e=33
r=(int64(uint64(q)>>(uint(e)%64))^q)* -49064778989728563
s=(int64(uint64(r)>>(uint(e)%64))^r)* -4265267296055464877
h= *_i32(a,uint32(l0)+28)
i=base.I32_wrap_i64(int64(uint64(int64(uint64(s)>>(uint(e)%64))^s)>>(uint(base.I64_extend_i32_u(64-h))%64)))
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
e:if c==0{d=f
goto b
}
z=int32(*_u8(a,uint32(c)+92))
if z&2!=0{d=f
goto b
}
A= *_i32(a,uint32(c)+76)
d=A
b:return d
d:w= *_i32(a,uint32(l0)+8)
x= *_i32(a,uint32(w+b<<2))
c=x
goto e
}
func Fn25565(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn25566(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+8)
m.T0[f].(func(*base.Module,int32,int32))(m,l1,e)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn25567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+12)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn25592(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
c=Fn14042(m,b)
a=m.M
if c!= -1{*_i32(a,uint32(l0)+4)= -1
return 0
}
d= *_i32(a,uint32(l0))
e=Fn25714(m,d,-13,8511428)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn25616(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{d:=m.M
var b,c,a,e int32
b=Fn37997(m,l3)
d=m.M
c=l1-1
if b<c{a=b
}else{a=c
}
if a!=0{base.MemoryCopy(m,l0,l3,a)
}else{}
e=0
*(*uint8)(unsafe.Add(d,uint32(l0+a)))=uint8(e)
return a
}
func Fn25651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var d,a,e,f,b int32
if 20<=uint32(l2){goto a
}
b= -1
b:return b
a:d= *(*int32)(unsafe.Add(c,uint32(l5)))
a=20
e=Fn25612(m,d,64,l1+a,l2-a,l3,l4)
c=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn25654(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var d,a,e,f,b int32
if 20<=uint32(l2){goto a
}
b= -1
b:return b
a:d= *(*int32)(unsafe.Add(c,uint32(l5)))
a=20
e=Fn25612(m,d,32,l1+a,l2-a,l3,l4)
c=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn25672(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+12)
m.T0[e].(func(*base.Module,int32,int32))(m,l1,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn25673(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l1*l2,l0)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn25718(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d int32
c= *_i32(a,uint32(l0))
b=8
*_i32(a,uint32(c))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(l1,b)
d= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=d+4
return
}
func Fn25789(m*base.Module,l0 int32)int32{var a,b,d,c int32
a=0
if l0==a{c=a
goto a
}
b=Fn25827(m,l0,276)
d=m.ExcPending
if d!=0{goto b
}
if b==0{c=a
goto a
}
base.MemoryFill(m,b,int32(0),int32(276))
c=b
a:return c
b:return 0
}
func Fn25812(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,c,i,H,I,J,u,f,o,v,j,K,L,w int32
var N,O,g,p,x,k,P,Q,y,R,S,h,z,l,T,U int32
var A,V,B,W,e,q,X,Y,d,r,C,s,D,E,t,n int32
var Z,aa int32
F=m.G0
b=F-224
m.G0=b
if l0==0{goto f
}
c= *_i32(a,uint32(l0)+388)
i=int32(uint32(c)>>24)
if base.B2i32(4294967238<=uint32(i-123))&base.B2i32(5<uint32(i-91))==0{goto g
}
u=i
f=1
h: *_u8(a,uint32(b))=uint8(u)
o=int32(uint32(c)>>16)
v=o&255
if uint32(v-123)<4294967238{goto b
}
if uint32(v-91)<6{goto b
}
*_u8(a,uint32(b+f))=uint8(o)
g=f+1
i:p=int32(uint32(c)>>8)
x=p&255
if uint32(x-123)<4294967238{goto c
}
if uint32(x-91)<6{goto c
}
*_u8(a,uint32(b+g))=uint8(p)
h=g+1
j:z=c&255
if uint32(z-123)<4294967238{goto d
}
if uint32(z-91)<6{goto d
}
*_u8(a,uint32(b+h))=uint8(c)
e=h+1
k:q=e+b
if l1==0{goto l
}
Y=8250
*_u16(a,uint32(q))=uint16(Y)
d= -195
m:r=d+l1
C=int32(*_u8(a,uint32(r+195)))
if C==0{goto n
}
s=d+q
*_u8(a,uint32(s+197))=uint8(C)
D=int32(*_u8(a,uint32(r+196)))
if D==0{goto o
}
*_u8(a,uint32(s+198))=uint8(D)
E=int32(*_u8(a,uint32(r+197)))
if E==0{goto p
}
*_u8(a,uint32(s+199))=uint8(E)
t=d+3
if t!=0{d=t
goto m
}
n=t+e+197
a:Z=0
*_u8(a,uint32(n+b))=uint8(Z)
q:Fn25806(m,l0,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
f:Fn25806(m,0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto e
}
base.Wasm_trap_unreachable()
for{}
e:return
g:H=93
*_u8(a,uint32(b+3))=uint8(H)
I=int32(*_u8(a,uint32(i&15)+uint32(_consts[181])))
*_u8(a,uint32(b+2))=uint8(I)
J=int32(*_u8(a,uint32(int32(uint32(c)>>28))+uint32(_consts[181])))
*_u8(a,uint32(b+1))=uint8(J)
u=91
f=4
goto h
b:j=b+f
K=91
*_u8(a,uint32(j))=uint8(K)
L=93
*_u8(a,uint32(j+3))=uint8(L)
w=15
N=int32(*_u8(a,uint32(o&w)+uint32(_consts[181])))
*_u8(a,uint32(j+2))=uint8(N)
O=int32(*_u8(a,uint32(int32(uint32(c)>>20)&w)+uint32(_consts[181])))
*_u8(a,uint32(j+1))=uint8(O)
g=f+4
goto i
c:k=b+g
P=91
*_u8(a,uint32(k))=uint8(P)
Q=93
*_u8(a,uint32(k+3))=uint8(Q)
y=15
R=int32(*_u8(a,uint32(p&y)+uint32(_consts[181])))
*_u8(a,uint32(k+2))=uint8(R)
S=int32(*_u8(a,uint32(int32(uint32(c)>>12)&y)+uint32(_consts[181])))
*_u8(a,uint32(k+1))=uint8(S)
h=g+4
goto j
d:l=b+h
T=91
*_u8(a,uint32(l))=uint8(T)
U=93
*_u8(a,uint32(l+3))=uint8(U)
A=15
V=int32(*_u8(a,uint32(c&A)+uint32(_consts[181])))
*_u8(a,uint32(l+2))=uint8(V)
B=4
W=int32(*_u8(a,uint32(int32(uint32(c)>>(uint(B)%32))&A)+uint32(_consts[181])))
*_u8(a,uint32(l+1))=uint8(W)
e=h+B
goto k
l:X=0
*_u8(a,uint32(q))=uint8(X)
goto q
n:n=d+e+197
goto a
p:n=d+e+199
goto a
o:n=d+e+198
goto a
}
func Fn25820(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,e,b int32
a=0
if l0==a{b=a
goto a
}
if l1==0{b=a
goto a
}
if l2==16{goto c
}
b:e= *(*int32)(unsafe.Add(c,uint32(l1)+8))
b=e&l2
a:return b
c:d=int32(*(*uint16)(unsafe.Add(c,uint32(l0)+432)))
if d==0{b=a
goto a
}
goto b
goto b
}
func Fn25837(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+196)
c=Fn37944(m,l1,1,l2,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c==l2{goto a
}
Fn25806(m,l0,8650411)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:return
b:return
}
func Fn25862(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
_=d
b= *_i32(a,uint32(l0)+216)
*_i32(a,uint32(l0)+216)=b|24
if l2!=0{goto a
}
b:d=Fn25846(m,l0,l2,1)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return 3
a:Fn25816(m,l0,9018971)
a=m.M
c=m.ExcPending
if c==0{goto b
}
c:return 0
}
func Fn25894(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
if l0==0{}else{b=int32(*_u8(a,uint32(l0)+440))
if 7<uint32(b){}else{c=8
*_u8(a,uint32(l0)+441)=uint8(c)
d= *_i32(a,uint32(l0)+224)
*_i32(a,uint32(l0)+224)=d|4
}
}
return
}
func Fn25895(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,a int32
c=1
if l0==0{a=c
}else{d=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+436)))
if d==0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+224))
*(*int32)(unsafe.Add(b,uint32(l0)+224))=e|2
a=7
}
}
return a
}
func Fn25903(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+196)
c=Fn37951(m,l1,1,l2,b)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c==l2{goto a
}
Fn25806(m,l0,8650259)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
a:return
b:return
}
func Fn25940(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var b,c,a int32
b=1
c=base.I32_div_u_s(l2,l1)
if uint32(c)<uint32(l0){a=b
goto a
}
if l3!=0{goto c
}
b:a=0
a:return a
c:if uint32(l3)<uint32(l0){a=b
goto a
}
if uint32(l3)<uint32(l1){a=b
goto a
}
goto b
goto b
}
func Fn26016(m*base.Module,l0 int32){a:=m.M
var b,d,c,e int32
b= *_i32(a,uint32(l0))
d= *_i32(a,uint32(b)+4)
c= *_i32(a,uint32(l0)+4)
if d!=c{goto a
}
b:return
a:if c==0{e= *_i32(a,uint32(b))
Fn38023(m,e)
a=m.M
*_i64(a,uint32(b))=0
goto b
}
*_i32(a,uint32(b)+4)=c
return
}
func Fn26030(m*base.Module,l0 int32){a:=m.M
var d,c,b,e int32
d= *_i32(a,uint32(l0)+8)
c=d-1
*_i32(a,uint32(l0)+8)=c
b= *_i32(a,uint32(l0)+4)
if b!=0{e= *_i32(a,uint32(l0))
base.MemoryFill(m,e+b*c,int32(0),b)
}else{}
return
}
func Fn26093(m*base.Module,l0 int32)int32{c:=m.M
var a,f,d,e,g,b int32
a=0
if l0==a{b=a
}else{f= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if f==0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if d!=0{e=d
}else{e=l0+12
}
g= *(*int32)(unsafe.Add(c,uint32(e)))
b=g
}
}
return b
}
func Fn26124(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){var a,b,c int32
a=l0
b=l2
c=l5
for{if 0<c{if l4!=0{base.MemoryCopy(m,b,a,l4)
}else{}
a=a+l1
b=b+l3
c=c-1
continue
}
break
break
}
return
}
func Fn26184(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var e,f,c,d,b,g,h int32
if l0==0{return 2
}
if l0==0{}else{e= *_i32(a,uint32(l0)+80)
if e!=0{f= *_i32(a,uint32(l0)+76)
Fn26114(m,f)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+68)
if c!=0{Fn26177(m,c)
a=m.M
}else{}
d= *_i32(a,uint32(l0)+72)
if d!=0{Fn26180(m,d)
a=m.M
}else{}
Fn26182(m,l0)
a=m.M
base.MemoryFill(m,l0,int32(0),int32(148))
}
b=0
g=Fn26183(m,l0,l1,l2,l3,l4,l5,l6,l7,b,b,b,l8,l9)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn26221(m*base.Module,l0 int32){a:=m.M
var d,b,e,c,f int32
Fn26218(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return
}
b= *_i32(a,uint32(l0)+uint32(_consts[182]))
if b!=0{e= *_i32(a,uint32(b-4))
Fn38023(m,e)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[182]))=0
c= *_i32(a,uint32(l0)+uint32(_consts[183]))
if c!=0{f= *_i32(a,uint32(c-4))
Fn38023(m,f)
a=m.M
}else{}
*_i32(a,uint32(l0)+uint32(_consts[183]))=0
return
}
func Fn26403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=16
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26405(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=64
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
func Fn26406(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=4
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26409(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=32
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=64
for{if b!=0{base.MemoryCopy(m,a,l2,int32(128))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26414(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=8
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=32
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=4
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
var d,e int64
a=l0
c=64
for{if c!=0{d= *(*int64)(unsafe.Add(b,uint32(l2)+8))
*(*int64)(unsafe.Add(b,uint32(a)+8))=d
e= *(*int64)(unsafe.Add(b,uint32(l2)))
*(*int64)(unsafe.Add(b,uint32(a)))=e
a=a+l1
c=c-1
continue
}
break
break
}
return
}
func Fn26425(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=8
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26430(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=16
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26431(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=64
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26432(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=32
for{if b!=0{base.MemoryCopy(m,a,l2,int32(128))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){c:=m.M
var a,b int32
var d int64
a=l0
b=16
for{if b!=0{d= *(*int64)(unsafe.Add(c,uint32(l2)))
*(*int64)(unsafe.Add(c,uint32(a)))=d
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=8
for{if b!=0{base.MemoryCopy(m,a,l2,int32(64))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26438(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){var a,b int32
a=l0
b=16
for{if b!=0{base.MemoryCopy(m,a,l2,int32(128))
a=a+l1<<1
b=b-1
continue
}
break
break
}
return
}
func Fn26443(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var b,a,c int32
b=l0
a=0
for{if base.B2i32(a==64)==0{c=int32(*(*uint8)(unsafe.Add(d,uint32(a+l3))))
base.MemoryFill(m,b,c,int32(64))
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26457(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var b,a,c int32
b=l0
a=0
for{if base.B2i32(a==32)==0{c=int32(*(*uint8)(unsafe.Add(d,uint32(a+l3))))
base.MemoryFill(m,b,c,int32(64))
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26463(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){d:=m.M
var b,a,c int32
b=l0
a=0
for{if base.B2i32(a==16)==0{c=int32(*(*uint8)(unsafe.Add(d,uint32(a+l3))))
base.MemoryFill(m,b,c,int32(64))
b=b+l1
a=a+1
continue
}
break
break
}
return
}
func Fn26640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=8
for{if b!=0{*(*int64)(unsafe.Add(c,uint32(a)))= -9187201950435737472
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26643(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
a=l0
b=64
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
func Fn26651(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=4
for{if b!=0{*(*int64)(unsafe.Add(c,uint32(a)))= -9187201950435737472
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=16
for{if b!=0{*(*int64)(unsafe.Add(c,uint32(a)))= -9187201950435737472
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26660(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){c:=m.M
var a,b int32
a=l0
b=32
for{if b!=0{*(*int64)(unsafe.Add(c,uint32(a)))= -9187201950435737472
a=a+l1
b=b-1
continue
}
break
break
}
return
}
func Fn26777(m*base.Module,l0 int32)int32{d:=m.M
var a,c,b int32
if 89<=uint32(l0-1){goto a
}
a=l0
b:c=int32(*(*int16)(unsafe.Add(d,uint32(a<<1)+uint32(_consts[184]))))
b=c
c:return b
a:if 88<uint32(l0-91){b=1
goto c
}
a=180-l0
goto b
}
func Fn26923(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+uint32(_consts[185]))
if b!=1{}else{c= *_i32(a,uint32(l1)+uint32(_consts[186]))
if c!=0{}else{d=int32(*_u8(a,uint32(l1)+uint32(_consts[187])))
if d&253!=0{}else{*_i32(a,uint32(l0)+uint32(_consts[185]))=0
}
}
}
return
}
func Fn26933(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+380)=b
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c!=0{d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
*_i32(a,uint32(e)+uint32(_consts[189]))=b
}else{}
return 0
}
func Fn26944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+384)=b
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c!=0{d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
*_i32(a,uint32(e)+uint32(_consts[190]))=b
}else{}
return 0
}
func Fn26947(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[191]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26948(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[192]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[193]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26969(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[194]))
*_i32(a,uint32(b))=f
return 0
}
func Fn26970(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+uint32(_consts[188]))
if c==0{return 1
}
d= *_i32(a,uint32(c)+16)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(e)+uint32(_consts[195]))
*_i32(a,uint32(b))=f
return 0
}
func Fn27022(m*base.Module,l0 int32){c:=m.M
var d,a,b,e int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[182])))
a=25060224
b=286
base.MemoryCopy(m,d+11912,a,b)
e= *(*int32)(unsafe.Add(c,uint32(l0)+uint32(_consts[182])))
base.MemoryCopy(m,e+12198,a,b)
return
}
func Fn27052(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
a=0
for{if a!=32{c= *(*int32)(unsafe.Add(b,uint32(l0+a)))
*(*int32)(unsafe.Add(b,uint32(l1+a)))=c<<1
a=a+4
continue
}
break
break
}
return
}
func Fn27054(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
a=0
for{if a!=128{c= *(*int32)(unsafe.Add(b,uint32(l0+a)))
*(*int32)(unsafe.Add(b,uint32(l1+a)))=c<<2
a=a+4
continue
}
break
break
}
return
}
func Fn27067(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c int32
d= *_i32(a,uint32(l1)+8)
b=d&7
e=Fn26910(m,l1,8-b)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if e!=int32(base.Ui32(int32(128))>>(uint(b)%32)){*_i32(a,uint32(l0)+uint32(_consts[196]))=7
c= -1
}else{c=0
}
return c
}
func Fn27071(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l1)+16)=17311
*_i32(a,uint32(l1)+8)=0
*_i32(a,uint32(l1)+4)=l3
*_i32(a,uint32(l1))=l2
*_i32(a,uint32(l1)+12)=l0+11232
return
}
func Fn27154(m*base.Module,l0 int32)int32{a:=m.M
var f,g,b,h,i,c,d,e int32
f=int32(*_u8(a,uint32(l0)+uint32(_consts[197])))
g=int32(*_u8(a,uint32(l0)+uint32(_consts[198])))
b=f+g
h=int32(*_u8(a,uint32(l0)+uint32(_consts[199])))
i=int32(*_u8(a,uint32(l0)+uint32(_consts[200])))
c=h+i
if uint32(c)<=uint32(b){d=2
}else{d=0
}
if c==b{e=1
}else{e=d
}
return e
}
func Fn27168(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,b,i,r,f,j,k,g,l,n,o,c,h,d,p,q int32
var s,t int32
e=l0+l2*390+l3*30+12838
b=(14-(l2^1))&255
i=Fn27039(m,l1+8,e,b)
a=m.M
r=int32(*_u8(a,uint32(l1)+32))
if r!=0{f=1
j=b-f
if j<=f{k=f
}else{k=j
}
g=e+b<<1
l=int32(*_u16(a,uint32(g)))
n=4
o=int32(uint32(l)>>(uint(n)%32))+base.B2i32(3<b)+n
c=e
h=0
for{d=int32(*_u16(a,uint32(c)))
if h<base.I32_extend8_s(i){p=d+(32768-d)>>(uint(o)%32)
}else{p=d-int32(uint32(d)>>(uint(o)%32))
}
*_u16(a,uint32(c))=uint16(p)
q=h+1
if k!=q{c=c+2
h=q
continue
}
break
break
}
s=int32(*_u16(a,uint32(g)))
t=s+base.B2i32(uint32(l)<32)
*_u16(a,uint32(g))=uint16(t)
}else{}
return i&255
}
func Fn27191(m*base.Module,l0 int32){a:=m.M
var b,e,c,f,d,g int32
b= *_i32(a,uint32(l0)+20)
if b!=0{e= *_i32(a,uint32(b-4))
Fn38023(m,e)
a=m.M
}else{}
*_i64(a,uint32(l0)+20)=0
c= *_i32(a,uint32(l0)+36)
if c!=0{f= *_i32(a,uint32(c-4))
Fn38023(m,f)
a=m.M
}else{}
*_i64(a,uint32(l0)+36)=0
d= *_i32(a,uint32(l0)+48)
if d!=0{g= *_i32(a,uint32(d-4))
Fn38023(m,g)
a=m.M
}else{}
*_i32(a,uint32(l0)+48)=0
return
}
func Fn27192(m*base.Module,l0 int32){a:=m.M
var c,d,b,e int32
c= *_i32(a,uint32(l0)+44)
d= *_i32(a,uint32(l0)+12)
b=c*((d+31)&1073741792)<<2
if b!=0{e= *_i32(a,uint32(l0)+36)
base.MemoryFill(m,e,int32(0),b)
}else{}
return
}
func Fn27202(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[201])))
if a==0{return-1
}
c= *(*int32)(unsafe.Add(b,uint32(l0+a<<2)+uint32(_consts[202])))
base.MemoryCopy(m,l1,c+1228,int32(148))
return 0
}
func Fn27207(m*base.Module,l0 int32,l1 int32)int32{g:=m.M
var c,d,e,a,h,f,b,l,i,j,k int32
c=l0+8
d=0
e=l1
for{if 0<e{a= *(*int32)(unsafe.Add(g,uint32(c)+16))
h=int32(*(*uint16)(unsafe.Add(g,uint32(c)+20)))
f=int32(uint32(h&-256)>>1)+4
b=f<<16
l=base.B2i32(uint32(a)<uint32(b))
if uint32(a)<uint32(b){i=0
}else{i=b
}
if uint32(a)<uint32(b){j=f
}else{j=h-f
}
Fn27038(m,c,a-i,j)
g=m.M
k=e-1
d=int32(int64(l<<(uint(k)%32))|int64(d))
e=k
continue
}
break
break
}
return d
}
func Fn27215(m*base.Module,l0 int32,l1 int32,l2 int32)int64{c:=m.M
var a,d,b,e int32
a=2
d= *(*int32)(unsafe.Add(c,uint32(l0<<(uint(a)%32))+uint32(_consts[203])))
if l2!=0{b=25341648
}else{b=25341808
}
e= *(*int32)(unsafe.Add(c,uint32(l1<<(uint(a)%32)+b)))
return base.I64_extend_i32_s(d*e)*1000
}
func Fn27221(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
a=l1
a:if a==0{goto b
}
b=int32(*(*uint8)(unsafe.Add(c,uint32(a+(l0-1)))))
if b==0{a=a-1
goto a
}
return b
b:return 0
}
func Fn27223(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
a:b=int32(*_u8(a,uint32(l1)+8))
if b&7==0{return
}
c=Fn26909(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto b
}
if c==0{goto a
}
Fn26098(m,l0,7,8541521,0)
a=m.M
e=m.ExcPending
if e==0{goto a
}
b:return
}
func Fn27249(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,j,k,e,f,z,A,ad,ae,l,af,B,ag,C,n,ah int32
var ai,aj,o,ak,p,al,am,an,ao,ap,g,D,aq,q,r,E int32
var F,s,G,ar,as,H,at,I,au,av,J,aw,K,ax,ay,az int32
var aA,aB,aC,aD,aE,L,N,O,aF,aG,P,aH,aI,aJ,aK,aL int32
var aM,aN,Q,aO,aP,aQ,aR,aS,h,R,aT,t,u,S,v,T int32
var aU,aV,U,aW,V,w,aX,aY,aZ,a0,a1,a2,a3,W,X,a4 int32
var a5,a6,a7,a8,Y,Z,i,d,aa,ab,a9,ba,bb,bc,bd,be int32
var bf,bg,x,bh,a,y,bi,bj,ac int32
var bk float64
c=l0+192
j= *(*int32)(unsafe.Add(b,uint32(c)+12))
if 65535<uint32(j-1){goto p
}
k= *(*int32)(unsafe.Add(b,uint32(c)+16))
if 65535<uint32(k-1){goto q
}
e= *(*int32)(unsafe.Add(b,uint32(c)+24))
if 65536<uint32(e){goto r
}
f= *(*int32)(unsafe.Add(b,uint32(c)+28))
if 65536<uint32(f){goto s
}
if e==0{goto c
}
if uint32(j)<=uint32(e){goto c
}
a=9159946
a: *(*int32)(unsafe.Add(b,uint32(l0)))=a
y=8
t:if y!=0{goto u
}
base.MemoryCopy(m,l0+1076,l1,int32(588))
bi=Fn27256(m,l0)
b=m.M
bj=m.ExcPending
if bj!=0{goto v
}
ac=bi
w:return ac
p:a=9162364
goto a
q:a=9162392
goto a
r:a=9162316
goto a
s:a=9162267
goto a
c:if f==0{goto x
}
if!(uint32(k)<=uint32(f)){a=9158142
goto a
}
x:if f!=0{goto y
}
z=k
z:if e!=0{goto A
}
A=j
B:if 1073741824<uint64(base.I64_extend_i32_u(z)*base.I64_extend_i32_u(A)){goto C
}
ad= *(*int32)(unsafe.Add(b,uint32(c)+44))
if 999999999<uint32(ad-1){goto D
}
ae= *(*int32)(unsafe.Add(b,uint32(c)+40))
if 999999999<uint32(ae-1){goto E
}
l= *(*int32)(unsafe.Add(b,uint32(c)+8))
if 2<uint32(l){goto F
}
af= *(*int32)(unsafe.Add(b,uint32(c)+116))
if 2000000<uint32(af){goto G
}
B= *(*int32)(unsafe.Add(b,uint32(c)+124))
if 63<uint32(B){goto H
}
ag= *(*int32)(unsafe.Add(b,uint32(c)+120))
if uint32(B)<uint32(ag){goto I
}
C= *(*int32)(unsafe.Add(b,uint32(l1)+120))
if 1<uint32(C){goto J
}
n=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+192)))
if 3<uint32(n){goto K
}
ah=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+193)))
if 6<uint32(ah){goto L
}
ai= *(*int32)(unsafe.Add(b,uint32(l1)+200))
if 1<ai{goto M
}
aj= *(*int32)(unsafe.Add(b,uint32(l1)+204))
if 1<uint32(aj){goto N
}
o= *(*int32)(unsafe.Add(b,uint32(c)))
if 2<uint32(o){goto O
}
ak= *(*int32)(unsafe.Add(b,uint32(c)+4))
if 64<uint32(ak){goto P
}
p= *(*int32)(unsafe.Add(b,uint32(c)+96))
if 3<uint32(p){goto Q
}
al= *(*int32)(unsafe.Add(b,uint32(c)+128))
if 100<uint32(al){goto R
}
am= *(*int32)(unsafe.Add(b,uint32(c)+132))
if 100<uint32(am){goto S
}
an= *(*int32)(unsafe.Add(b,uint32(c)+148))
if 100<uint32(an){goto T
}
ao= *(*int32)(unsafe.Add(b,uint32(c)+164))
if 1<uint32(ao){goto U
}
ap= *(*int32)(unsafe.Add(b,uint32(c)+60))
if 100<uint32(ap){goto V
}
g= *(*int32)(unsafe.Add(b,uint32(c)+52))
if 3<uint32(g){goto W
}
D= *(*int32)(unsafe.Add(b,uint32(c)+56))
if 48<uint32(D){goto X
}
if o!=2{goto d
}
if D!=0{goto Y
}
aq= *(*int32)(unsafe.Add(b,uint32(c)+172))
if aq==0{goto d
}
a=9165563
goto a
y:z=f
goto z
A:A=e
goto B
C:a=9165196
goto a
D:a=9165475
goto a
E:a=9165519
goto a
F:a=9164869
goto a
G:a=9165432
goto a
H:a=9162754
goto a
I:a=9159059
goto a
J:a=8767191
goto a
K:a=9164720
goto a
L:a=9164668
goto a
M:a=9164197
goto a
N:a=9163766
goto a
O:a=9161976
goto a
P:a=9161379
goto a
Q:a=9161495
goto a
R:a=9165271
goto a
S:a=9165233
goto a
T:a=9165310
goto a
U:a=9161590
goto a
V:a=9165353
goto a
W:a=9161273
goto a
X:a=9161330
goto a
d:q= *(*int32)(unsafe.Add(b,uint32(l1)+64))
if 47<uint32(q){goto Z
}
r= *(*int32)(unsafe.Add(b,uint32(l1)+68))
if 47<uint32(r){goto aa
}
if r==0{goto e
}
E=2
if uint32(q)<=uint32(E){goto ab
}
F=q
ac:if uint32(F)<=uint32(r){goto e
}
a=9165682
goto a
Y:a=9165594
goto a
Z:a=9164816
goto a
aa:a=9164763
goto a
e:s= *(*int32)(unsafe.Add(b,uint32(l1)+72))
if 5<uint32(s){goto ad
}
G= *(*int32)(unsafe.Add(b,uint32(l1)+76))
if 5<uint32(G){goto ae
}
if uint32(G)<uint32(s){goto af
}
ar= *(*int32)(unsafe.Add(b,uint32(c)+64))
if 3<uint32(ar){goto ag
}
as= *(*int32)(unsafe.Add(b,uint32(c)+68))
H=8
if uint32(H)<uint32(as-H){goto ah
}
at= *(*int32)(unsafe.Add(b,uint32(c)+72))
I=8
if uint32(I)<uint32(at-I){goto ai
}
au= *(*int32)(unsafe.Add(b,uint32(c)+76))
if 4<uint32(au){goto aj
}
av= *(*int32)(unsafe.Add(b,uint32(c)+80))
J=8
if uint32(J)<uint32(av-J){goto ak
}
aw= *(*int32)(unsafe.Add(b,uint32(c)+84))
K=8
if uint32(K)<uint32(aw-K){goto al
}
ax= *(*int32)(unsafe.Add(b,uint32(c)+88))
if 62<uint32(ax-1){goto am
}
ay= *(*int32)(unsafe.Add(b,uint32(c)+92))
if 62<uint32(ay-1){goto an
}
az= *(*int32)(unsafe.Add(b,uint32(l1)+268))
if 2<uint32(az){goto ao
}
aA= *(*int32)(unsafe.Add(b,uint32(l1)+264))
if 2<uint32(aA){goto ap
}
aB= *(*int32)(unsafe.Add(b,uint32(l1)+528))
if 1<uint32(aB){goto aq
}
aC= *(*int32)(unsafe.Add(b,uint32(l1)+524))
if 1<uint32(aC){goto ar
}
aD= *(*int32)(unsafe.Add(b,uint32(l1)+4))
if 1<uint32(aD){goto as
}
aE= *(*int32)(unsafe.Add(b,uint32(l1)+8))
if 2<uint32(aE){goto at
}
L=9162042
N= *(*int32)(unsafe.Add(b,uint32(l1)))
if N<0{a=L
goto a
}
if o==1{goto au
}
O=9
av:if uint32(O)<uint32(N){a=L
goto a
}
aF= *(*int32)(unsafe.Add(b,uint32(l1)+12))
if 6<uint32(aF){goto aw
}
aG= *(*int32)(unsafe.Add(b,uint32(l1)+240))
if 2<uint32(aG){goto ax
}
P= *(*int32)(unsafe.Add(b,uint32(c)+184))
if 1<uint32(P){goto ay
}
aH= *(*int32)(unsafe.Add(b,uint32(l1)+244))
if 1<uint32(aH){goto az
}
aI= *(*int32)(unsafe.Add(b,uint32(l1)+92))
if 1<uint32(aI){goto aA
}
aJ= *(*int32)(unsafe.Add(b,uint32(l1)+28))
if 1<uint32(aJ){goto aB
}
aK= *(*int32)(unsafe.Add(b,uint32(l1)+32))
if 1<uint32(aK){goto aC
}
aL= *(*int32)(unsafe.Add(b,uint32(l1)+36))
if 6<uint32(aL){goto aD
}
aM= *(*int32)(unsafe.Add(b,uint32(l1)+40))
if 6<uint32(aM){goto aE
}
aN= *(*int32)(unsafe.Add(b,uint32(l1)+44))
if 1<uint32(aN){goto aF
}
Q= *(*int32)(unsafe.Add(b,uint32(c)+188))
if 1<uint32(Q){goto aG
}
if n==0{goto f
}
if P==0{goto f
}
a=9467908
goto a
ab:F=E
goto ac
ad:a=9162668
goto a
ae:a=9162631
goto a
af:a=8504267
goto a
ag:a=9164913
goto a
ah:a=9164593
goto a
ai:a=9164515
goto a
aj:a=9161538
goto a
ak:a=9164358
goto a
al:a=9164435
goto a
am:a=9162820
goto a
an:a=9162861
goto a
ao:a=9163510
goto a
ap:a=9163388
goto a
aq:a=9163806
goto a
ar:a=9164018
goto a
as:a=9164092
goto a
at:a=9163471
goto a
au:O=12
goto av
aw:a=9162464
goto a
ax:a=9161890
goto a
ay:a=9164161
goto a
az:a=9164052
goto a
aA:a=9163974
goto a
aB:a=9163848
goto a
aC:a=9163874
goto a
aD:a=9162530
goto a
aE:a=9162501
goto a
aF:a=9163944
goto a
aG:a=9164131
goto a
f:aO= *(*int32)(unsafe.Add(b,uint32(l1)+16))
if 7<uint32(aO){goto aH
}
aP= *(*int32)(unsafe.Add(b,uint32(l1)+20))
if 1<uint32(aP){goto aI
}
aQ= *(*int32)(unsafe.Add(b,uint32(l1)+56))
if 15<uint32(aQ){goto aJ
}
aR= *(*int32)(unsafe.Add(b,uint32(l1)+60))
if 6<uint32(aR){goto aK
}
aS= *(*int32)(unsafe.Add(b,uint32(l1)+104))
if 63<uint32(aS){goto aL
}
h= *(*int32)(unsafe.Add(b,uint32(c)+32))
if 4<uint32(h-8){goto aM
}
R= *(*int32)(unsafe.Add(b,uint32(c)+36))
if 4<uint32(R-8){goto aN
}
if uint32(h)<uint32(R){goto aO
}
aT= *(*int32)(unsafe.Add(b,uint32(l1)+208))
if 2<uint32(aT){goto aP
}
if uint32(g)<2{goto g
}
t= *(*int32)(unsafe.Add(b,uint32(c)+104))
u=base.I32_div_u_s(t,int32(240))
S= *(*int32)(unsafe.Add(b,uint32(c)+100))
if S==0{goto aQ
}
if u*240!=t{goto aR
}
if uint32(t)<480{goto aS
}
bk= *(*float64)(unsafe.Add(b,uint32(S+u*240-56)))
if base.I32_trunc_sat_f64_s(base.F64_add(bk,float64(0.5)))==u-1{goto g
}
a=8513686
goto a
aH:a=9162197
goto a
aI:a=9163899
goto a
aJ:a=9162595
goto a
aK:a=9162562
goto a
aL:a=9162791
goto a
aM:a=9163298
goto a
aN:a=9163349
goto a
aO:a=8822483
goto a
aP:a=9164962
goto a
g:v= *(*int32)(unsafe.Add(b,uint32(l1)+532))
if v== -1{goto h
}
if g!=0{goto i
}
if v==1{goto i
}
a=9489493
goto a
aQ:a=9448101
goto a
aR:a=9448184
goto a
aS:a=9448833
goto a
h:if l==1{goto aT
}
if l==2{goto b
}
if uint32(h)<=10{goto b
}
aU:a=9413262
goto a
i:if g<=v{goto h
}
a=9451091
goto a
b:T= *(*int32)(unsafe.Add(b,uint32(c)+720))
if p==3{goto aV
}
if T==0{goto j
}
a=8686526
goto a
aW:if 10<uint32(h){goto aU
}
goto b
aT:if Q==0{goto aW
}
a=9426267
goto a
j:aU= *(*int32)(unsafe.Add(b,uint32(l1)+212))
if 21<uint32(aU-1){goto aX
}
aV= *(*int32)(unsafe.Add(b,uint32(l1)+216))
if 17<uint32(aV-1){goto aY
}
U= *(*int32)(unsafe.Add(b,uint32(l1)+220))
if 17<uint32(U){goto aZ
}
aW= *(*int32)(unsafe.Add(b,uint32(l1)+228))
if 1<uint32(aW){goto a0
}
V= *(*int32)(unsafe.Add(b,uint32(l1)+464))
if g|p==0{goto a1
}
if V==0{goto k
}
a=9475399
goto a
aV:if uint32(T)<3{goto j
}
a=9163431
goto a
aX:a=9162905
goto a
aY:a=9161797
goto a
aZ:a=9161642
goto a
a0:a=9164326
goto a
k:w= *(*int32)(unsafe.Add(b,uint32(l1)+80))
if w==8{goto a2
}
if w&-4==4{goto a3
}
if 11<uint32(w){goto a4
}
aX= *(*int32)(unsafe.Add(b,uint32(l1)+100))
if 1<uint32(aX){goto a5
}
aY= *(*int32)(unsafe.Add(b,uint32(l1)+176))
if 2<uint32(aY){goto a6
}
aZ= *(*int32)(unsafe.Add(b,uint32(l1)+256))
if 16<uint32(aZ){goto a7
}
if C==0{goto l
}
if n!=0{goto a8
}
a0= *(*int32)(unsafe.Add(b,uint32(l1)+188))
if a0==0{goto l
}
a=9489142
goto a
a1:if uint32(V)<10001{goto k
}
a=9161164
goto a
a2:a=9457428
goto a
a3:a=9457555
goto a
a4:a=9163240
goto a
a5:a=9161422
goto a
a6:a=9161720
goto a
a7:a=9162420
goto a
l:a1= *(*int32)(unsafe.Add(b,uint32(l1)+316))
if 4<uint32(a1-3){goto a9
}
a2= *(*int32)(unsafe.Add(b,uint32(l1)+320))
if 1<uint32(a2){goto ba
}
a3= *(*int32)(unsafe.Add(b,uint32(l1)+428))
if 1<uint32(a3){goto bb
}
W= *(*int32)(unsafe.Add(b,uint32(l1)+432))
if 1<uint32(W){goto bc
}
X= *(*int32)(unsafe.Add(b,uint32(l1)+436))
if 1<uint32(X){goto bd
}
if U!=0{goto m
}
if W|X==0{goto m
}
a=9480299
goto a
a8:a=9489203
goto a
a9:a=9162226
goto a
ba:a=9164277
goto a
bb:a=9164229
goto a
bc:a=9163726
goto a
bd:a=9163686
goto a
m:a4= *(*int32)(unsafe.Add(b,uint32(l1)+140))
if 3<uint32(a4){goto be
}
a5= *(*int32)(unsafe.Add(b,uint32(l1)+508))
if 3<uint32(a5){goto bf
}
a6= *(*int32)(unsafe.Add(b,uint32(l1)+512))
if 3<uint32(a6){goto bg
}
a7= *(*int32)(unsafe.Add(b,uint32(l1)+516))
if 3<uint32(a7){goto bh
}
a8= *(*int32)(unsafe.Add(b,uint32(l1)+520))
if 3<uint32(a8){goto bi
}
Y= *(*int32)(unsafe.Add(b,uint32(l1)+284))
if 124<uint32(Y-4){goto bj
}
Z= *(*int32)(unsafe.Add(b,uint32(l1)+288))
if 124<uint32(Z-4){goto bk
}
if uint32(Z)<uint32(Y){goto bl
}
i=0
bm:if i!=32{goto bn
}
a9= *(*int32)(unsafe.Add(b,uint32(l1)+196))
if 1000<uint32(a9){goto bo
}
ba= *(*int32)(unsafe.Add(b,uint32(l1)+540))
if 3<uint32(ba){goto bp
}
bb= *(*int32)(unsafe.Add(b,uint32(l1)+544))
if 1<uint32(bb){goto bq
}
bc= *(*int32)(unsafe.Add(b,uint32(l1)+548))
if 1<uint32(bc){goto br
}
bd= *(*int32)(unsafe.Add(b,uint32(l1)+124))
if 3<uint32(bd){goto bs
}
be= *(*int32)(unsafe.Add(b,uint32(l1)+560))
if 1<uint32(be){goto bt
}
bf= *(*int32)(unsafe.Add(b,uint32(l1)+564))
if 1<uint32(bf){goto bu
}
bg= *(*int32)(unsafe.Add(b,uint32(l1)+572))
if 1<uint32(bg){goto bv
}
x= *(*int32)(unsafe.Add(b,uint32(l1)+568))
if 6<uint32(x+1){goto bw
}
if x== -1{goto n
}
if s<=x{goto n
}
a=8504418
goto a
be:a=9162977
goto a
bf:a=9163161
goto a
bg:a=9163201
goto a
bh:a=9163087
goto a
bi:a=9163124
goto a
bj:a=9162156
goto a
bk:a=9162115
goto a
bl:a=9160137
goto a
bn:d=int32(*(*uint8)(unsafe.Add(b,uint32(i+(l1+468)))))
if d==31{goto o
}
if d==32{goto o
}
aa=28
ab=255
if base.B2i32(uint32(d)<uint32(aa))&base.B2i32(uint32((d-12)&ab)<254)&base.B2i32(d&250!=2)&base.B2i32(uint32((d-aa)&ab)<248)==0{a=9017900
goto a
}
o:i=i+1
goto bm
bo:a=9165394
goto a
bp:a=9163018
goto a
bq:a=8767246
goto a
br:a=8767367
goto a
bs:a=9163056
goto a
bt:a=8767287
goto a
bu:a=8767325
goto a
bv:a=8767217
goto a
bw:a=9162705
goto a
n:bh= *(*int32)(unsafe.Add(b,uint32(l1)+576))
if uint32(bh-1)<2{y=0
goto t
}
a=9163545
goto a
u:ac=y
goto w
v:return 0
}
func Fn27251(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,b int32
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+228)
b= *_i32(a,uint32(l1))
if b<=127{*_i32(a,uint32(d)+uint32(_consts[204]))=b
}else{}
return 0
}
func Fn27394(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l1))
if b<0{return 8
}
e= *_i32(a,uint32(l0)+2824)
c= *_i32(a,uint32(e)+228)
*_i32(a,uint32(c)+uint32(_consts[205]))=b
d=0
*_i32(a,uint32(c)+uint32(_consts[206]))=d
return d
}
func Fn27397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l1))
if uint32(b)<=1{d= *_i32(a,uint32(l0)+2824)
e= *_i32(a,uint32(d)+228)
*_i32(a,uint32(e)+uint32(_consts[207]))=b
c=0
}else{c=8
}
return c
}
func Fn27398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,c int32
b= *_i32(a,uint32(l1))
if b<0{return 8
}
*_i32(a,uint32(l0)+1908)=b
d= *_i32(a,uint32(l0)+2824)
e= *_i32(a,uint32(d)+228)
c=0
*_i32(a,uint32(e)+uint32(_consts[206]))=c
return c
}
func Fn27417(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1))
if b==0{return 8
}
c= *_i32(a,uint32(l0)+2824)
d= *_i32(a,uint32(c)+228)
base.MemoryCopy(m,b,d+257952,int32(64))
return 0
}
func Fn27463(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0)+uint32(_consts[208]))= -1
b= *_i32(a,uint32(l0)+uint32(_consts[209]))
c= *_i32(a,uint32(b))
d=int32(*_u16(a,uint32(c)+155))
Fn27462(m,l0,l0+86064,d&7,1)
a=m.M
return
}
func Fn27471(m*base.Module,l0 int32,l1 int32){d:=m.M
var a,e,c,b int32
a=l0+l1
for{e=int32(*(*uint8)(unsafe.Add(d,uint32(a))))
c=1
b=e+c
*(*uint8)(unsafe.Add(d,uint32(a)))=uint8(b)
if b&255!=b{a=a-c
continue
}
break
break
}
return
}
func Fn27485(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var e,c,f,g,h,b,a,i,d int32
if uint32(l1<<1)<=uint32(l0){if uint32(l1<<1)<uint32(l2){c=l2
}else{if uint32(l1)<=uint32(l2){c=(l2-l1)<<1
}else{e=1
c=(l1-l2)<<(uint(e)%32)-e
}
}
return c&65535
}
f=1
g=l0-f
h=65535
b=(g-l1)&h
a=(g-l2)&h
if uint32(b<<(uint(f)%32))<uint32(a){d=a
}else{if uint32(b)<=uint32(a){d=(a-b)<<1
}else{i=1
d=(b-a)<<(uint(i)%32)-i
}
}
return d&65535
}
func Fn27489(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var c,d,e,j,k,l,n,a,o,b,f,g,p,q,h,i int32
var r,s,t,u,v int32
c=1
d=65535
e=(l0<<(uint(c)%32)-c)&d
j=3
k=l0-c
l=0
n=Fn27485(m,e,(l1+k)&d,(k+l2)&d)
a=l
o= -1
b=l
a:if a!=0{goto b
}
f=j
c:if e<=int32(int64(int32(3)<<(uint(f)%32))+int64(b)){goto d
}
h=1
i=o+h
r=a+h
s=int32(int64(h<<(uint(f)%32))+int64(b))
if s<=n{a=r
o=i
b=s
goto a
}
t=1
if uint32(i)<=uint32(t){goto e
}
u=i
f:v=j+u+r-1
g:return v
b:f=a+2
goto c
d:g=(e-b)&65535
if 2<=uint32(g){goto h
}
q=0
i:v=q+a
goto g
h:p=base.I32_clz(g)^31
q=p+base.B2i32(int32(2)<<(uint(p)%32)-g<=(n-b)&65535)
goto i
e:u=t
goto f
}
func Fn27499(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,c int32
d= *_i32(a,uint32(l0)+436)
if d==0{return 0
}
b=1
e=int32(*_u8(a,uint32(l0)+450))
if e==b{f=int32(*_u8(a,uint32(l0)))
c=base.B2i32(f==0)
}else{c=b
}
return c
}
func Fn27510(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var l,c,i,b,d,e,j,n,a int32
var g,h,k int64
l=m.G0
c=l-16
m.G0=c
*(*int32)(unsafe.Add(f,uint32(c)+12))=0
g=base.I64_extend_i32_u(l0)
i=c+12
b= -1
d=Fn26906(m,g)
f=m.M
if 4294967295<uint64(g){a=b
}else{if 8<uint32(d){a=b
}else{if i==0{a=b
}else{if l1==0{a=b
}else{if 4<uint32(d){a=b
}else{h=g
e=0
for{if e==d{break
}
k=int64(uint64(h)>>7)
if k==0{j=0
}else{j= -128
}
n=base.I32_wrap_i64(h)&127|j
*(*uint8)(unsafe.Add(f,uint32(l1+e)))=uint8(n)
h=k
e=e+1
continue
break
}
*(*int32)(unsafe.Add(f,uint32(i)))=d
a=0
}
}
}
}
}
m.G0=c+16
return base.B2i32(a!=0)
}
func Fn27563(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[210])))
if 1<uint32(d){a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[211])))
if 1<uint32(e){a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[212])))
a=base.B2i32(uint32(f)<2)
}
}
return a
}
func Fn27567(m*base.Module,l0 int32)int32{var b,c,a int32
b=0
if base.I32_popcnt(l0)!=1{a=b
}else{c=base.I32_ctz(l0)
if 7<uint32(c){a=b
}else{a=base.I32_wrap_i64(int64(base.Ui64(int64(1084251531714232320))>>(uint(base.I64_extend_i32_u(c<<3))%64)))
}
}
return a&255
}
func Fn27568(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+uint32(_consts[213]))
if b!=0{return 0
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c)+uint32(_consts[214]))
if d==0{return 1
}
e=int32(*_u8(a,uint32(l0)+uint32(_consts[215])))
return base.B2i32(e==1)
}
func Fn27628(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,c,g,d,h,i,j,k,b,l,e,n,o,p,r,q int32
var s,t int32
f=0
c=l2
g=f
d=f
for{h=4
i=int32(*_u16(a,uint32(c)))
j= -32768-i
k=(j-g)&65535
if uint32(k)<=uint32(h){b=h
}else{b=k
}
if 32767<=uint32(b){l=32767
}else{l=b
}
if b!=0{e=l
}else{e=1
}
n=14-(base.I32_clz(e)^31)
o=255
p=int32(uint32(e<<(uint(n)%32)<<8+16384)>>15)
r=int32(*_u16(a,uint32((int32(uint32(o-p)>>23)|p)&o<<1)+uint32(_consts[216])))
q=2
*_i32(a,uint32(l0+d<<(uint(q)%32)))=n<<9+r
if i!=0{c=c+q
g=j
d=d+1
continue
}
break
break
}
s= *_i32(a,uint32(l1))
Fn27624(m,s,l2+10,l3)
a=m.M
t= *_i32(a,uint32(l1)+4)
Fn27624(m,t,l2+148,l3)
a=m.M
return
}
func Fn27924(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,l,n,g,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,e,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
l=int64(uint64(k+8)>>4)
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
g=2
o=int64(uint64(n+g)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn27925(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var h,c,d,e,i,a,j int32
var f,k,g,l,n,o int64
h=m.G0
c=16
d=h-c
m.G0=d
e=8
i=m.G0
a=i-c
m.G0=a
f=0
*(*int64)(unsafe.Add(b,uint32(a)+8))=f
*(*int64)(unsafe.Add(b,uint32(a)))=f
Fn27709(m,l0,l1,l2,l3,e,e,a+e,a)
b=m.M
k= *(*int64)(unsafe.Add(b,uint32(a)+8))
g=8
l=int64(uint64(k+128)>>(uint(g)%64))
*(*uint32)(unsafe.Add(b,uint32(l4)))=uint32(l)
n= *(*int64)(unsafe.Add(b,uint32(a)))
o=int64(uint64(n+g)>>4)
*(*uint32)(unsafe.Add(b,uint32(d+12)))=uint32(o)
m.G0=a+c
j= *(*int32)(unsafe.Add(b,uint32(l4)))
m.G0=d+16
return j
}
func Fn28204(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=128
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,128,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28216(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,64,128)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28222(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=64
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28228(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,64,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28234(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,32,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28240(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=32
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28246(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,32,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28252(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,16,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28258(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=16
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28263(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,16,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28268(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,8,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28273(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=8
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,8,4)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28279(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,4,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28282(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=4
e=Fn28201(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28286(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,4,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,16,4)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,8,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,32,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28301(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,16,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28306(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28201(m,l0,l1,c,l3,64,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28318(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=128
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28324(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,128,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28330(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,64,128)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28336(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=64
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28342(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,64,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28348(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,32,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28354(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=32
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,32,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,16,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28372(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=16
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28377(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,16,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,8,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=8
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28390(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,8,4)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28393(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,4,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28396(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,d,c,e int32
a=0
for{if a!=16{d= *(*int32)(unsafe.Add(b,uint32(l2+a)))
c=4
e=Fn28315(m,l0,l1,d,l3,c,c)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=e
a=a+4
continue
}
break
break
}
return
}
func Fn28400(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,4,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28403(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,16,4)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,8,32)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28411(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,32,8)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,16,64)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var a,c,d int32
a=0
for{if a!=16{c= *(*int32)(unsafe.Add(b,uint32(l2+a)))
d=Fn28315(m,l0,l1,c,l3,64,16)
b=m.M
*(*int32)(unsafe.Add(b,uint32(l4+a)))=d
a=a+4
continue
}
break
break
}
return
}
func Fn28521(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c float32
var d int32
b= *_f32(a,uint32(l0))
d=l2<<2
c= *_f32(a,uint32(l0+d))
*_f32(a,uint32(l1))=base.F32_add(b,c)
*_f32(a,uint32(l1+d))=base.F32_sub(b,c)
return
}
func Fn28551(m*base.Module,l0 int32){a:=m.M
var b,f,c,g,d,h int32
var e int64
b= *_i32(a,uint32(l0))
if b!=0{f= *_i32(a,uint32(b-4))
Fn38023(m,f)
a=m.M
}else{}
c= *_i32(a,uint32(l0)+4)
if c!=0{g= *_i32(a,uint32(c-4))
Fn38023(m,g)
a=m.M
}else{}
d= *_i32(a,uint32(l0)+8)
if d!=0{h= *_i32(a,uint32(d-4))
Fn38023(m,h)
a=m.M
}else{}
e=0
*_i64(a,uint32(l0)+8)=e
*_i64(a,uint32(l0))=e
return
}
func Fn28570(m*base.Module,l0 int32){b:=m.M
var c,a,d,e int32
c= *(*int32)(unsafe.Add(b,uint32(l0)))
a=c
for{if a!=0{d= *(*int32)(unsafe.Add(b,uint32(a)+664))
if a!=0{e= *(*int32)(unsafe.Add(b,uint32(a-4)))
Fn38023(m,e)
b=m.M
}else{}
a=d
continue
}
break
break
}
*(*int64)(unsafe.Add(b,uint32(l0)))=0
return
}
func Fn28571(m*base.Module,l0 int32,l1 int32)int64{g:=m.M
var a,b,c,d int32
var e,f int64
a=l0
b=l1
e=0
for{c=int32(*(*int16)(unsafe.Add(g,uint32(a))))
f=e+base.I64_extend_i32_u(c*c)
d=b-1
if d!=0{a=a+2
b=d
e=f
continue
}
break
break
}
return f
}
func Fn28579(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+32)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+40)
c= *_i32(a,uint32(l1)+32)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28574(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28574(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28574(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28582(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+44)
b= *_i32(a,uint32(l0)+36)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(l1)+36)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28574(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28574(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28574(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(l0)+36)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+48)
c= *_i32(a,uint32(l1)+36)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28574(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28574(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28574(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28587(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+40)
b= *_i32(a,uint32(l0)+32)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+40)
c= *_i32(a,uint32(l1)+32)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28589(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28589(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28575(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+44)
b= *_i32(a,uint32(l0)+36)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+44)
c= *_i32(a,uint32(l1)+36)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28589(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28589(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28575(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int64{a:=m.M
var C,b,f,D,c,g,t,h,u,i,j,e,v,w,k,x int32
var y,z,A,l,n,o,d,p int32
var E,q,F,B,r,s,G int64
C= *_i32(a,uint32(l0)+48)
b= *_i32(a,uint32(l0)+36)
f=C+b*l4+l2
D= *_i32(a,uint32(l1)+48)
c= *_i32(a,uint32(l1)+36)
g=D+c*l4+l2
t=16
h=base.I32_div_s(l5,t)
u=4
i=l5-h<<(uint(u)%32)
j=base.I32_div_s(l3,t)
e=l3-j<<(uint(u)%32)
if e<=0{q=0
}else{v=l3-e
E=Fn28589(m,f+v,b,g+v,c,e,l5)
a=m.M
q=E
}
if 0<i{w=l5-i
F=Fn28589(m,f+w*b,b,g+c*w,c,l3-e,i)
a=m.M
B=F+q
}else{B=q
}
k=0
if k<h{x=h
}else{x=k
}
y=4
z=0
if z<j{A=j
}else{A=z
}
l=f
n=g
o=k
r=B
for{if o!=x{d=0
s=r
for{if A<<4!=d{p=16
G=Fn28575(m,l+d,b,n+d,c,p,p)
a=m.M
d=d+p
s=G+s
continue
}
break
break
}
l=l+b<<(uint(y)%32)
n=n+c<<(uint(y)%32)
o=o+1
r=s
continue
}
break
break
}
return r
}
func Fn28598(m*base.Module,l0 int32)int32{var a,b int32
a=0
b:if a==8{goto c
}
if int32(uint32(l0)>>(uint(a)%32))&1!=0{b=a
goto a
}
a=a+1
goto b
d:return b
a:goto d
c:b= -1
goto a
}
func Fn28608(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[213])))
if d!=0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[217])))
if e<=0{a=c
}else{f=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[215]))))
a=base.B2i32(f==1)
}
}
return a
}
func Fn29148(m*base.Module,l0 int32)int32{var b,c,a int32
if base.I32_popcnt(l0)!=1{a=6
}else{b=6
c=base.I32_ctz(l0)
if uint32(b)<uint32(c){a=b
}else{a=base.I32_wrap_i64(int64(base.Ui64(int64(3387621145314822))>>(uint(base.I64_extend_i32_u(c<<3))%64)))
}
}
return a&255
}
func Fn29162(m*base.Module,l0 int32){a:=m.M
var c,f,d,g,e,h,b int32
c= *_i32(a,uint32(l0))
f= *_i32(a,uint32(c)+uint32(_consts[218]))
d= *_i32(a,uint32(f)+12)
if d==0{}else{g= *_i32(a,uint32(c)+uint32(_consts[214]))
if g!=0{}else{e= *_i32(a,uint32(c)+244)
h=m.G0
b=h-176
m.G0=b
*_i32(a,uint32(b)+20)=240
*_i32(a,uint32(b)+16)=d
*_i32(a,uint32(b)+8)=1
if e!=0{Fn26103(m,e,b+8)
a=m.M
}else{}
m.G0=b+176
}
}
return
}
func Fn29179(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
if b!=0{c= *_i32(a,uint32(b))
*_i32(a,uint32(b))=c-1
}else{}
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=d+1
return
}
func Fn29230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){b:=m.M
var a,c int32
a=0
for{if a==32{break
}
c= *(*int32)(unsafe.Add(b,uint32(l0+a)))
*(*int32)(unsafe.Add(b,uint32(l1+a)))=c<<1
a=a+4
continue
break
}
return
}
func Fn29251(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l1))
c=b+1
d= *_i32(a,uint32(l0))
if d<=c{e=d
}else{e=0
}
*_i32(a,uint32(l1))=c-e
f= *_i32(a,uint32(l0)+40)
return f+b*176
}
func Fn29262(m*base.Module,l0 int32)int32{var b,c,d,a,e,f int32
b=16
if l0<=b{c=b
}else{c=l0
}
d= -1
for{a=d+1
if c<<(uint(a)%32)<1023{d=a
continue
}
break
break
}
e=9
if uint32(e)<=uint32(a){f=e
}else{f=a
}
return f
}
func Fn29276(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l0)+12)
e= *_i32(a,uint32(l0)+4)
return base.B2i32(b<=l1-l3)&base.B2i32(c<=l2-l3)&base.B2i32(l1+l3<=d)&base.B2i32(l2+l3<=e)
}
func Fn29286(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{var a,b,c,d int32
if l7!=0{goto a
}
c=Fn29290(m,l0,l2,l3,l4,l5,l6)
d=m.ExcPending
if d!=0{goto b
}
return c
a:a=Fn29289(m,l0,l1,l2,l3,l4,l5,l6)
b=m.ExcPending
if b==0{return a
}
b:return 0
}
func Fn29295(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var i,j,k,c,d,e,l,f,g,h,n,b int32
i= *_i32(a,uint32(l2)+28)
*_u16(a,uint32(l5))=uint16(i)
j= *_i32(a,uint32(l2)+20)
*_u16(a,uint32(l5)+2)=uint16(j)
k= *_i32(a,uint32(l2))
if k!=0{}else{c=int32(*_u16(a,uint32(l5)))
if c&1!=0{d=base.I32_extend16_s(c)
if d<=0{e=1
}else{e= -1
}
l=e+d
*_u16(a,uint32(l5))=uint16(l)
}else{}
f=int32(*_u16(a,uint32(l5)+2))
if f&1==0{}else{g=base.I32_extend16_s(f)
if g<=0{h=1
}else{h= -1
}
n=h+g
*_u16(a,uint32(l5)+2)=uint16(n)
}
}
b=0
*_i32(a,uint32(l6))=b
*_i32(a,uint32(l7))=b
return b
}
func Fn29296(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var i,j,k,c,d,e,l,f,g,h,n,b int32
i= *_i32(a,uint32(l2)+24)
*_u16(a,uint32(l5))=uint16(i)
j= *_i32(a,uint32(l2)+16)
*_u16(a,uint32(l5)+2)=uint16(j)
k= *_i32(a,uint32(l2))
if k!=0{}else{c=int32(*_u16(a,uint32(l5)))
if c&1!=0{d=base.I32_extend16_s(c)
if d<=0{e=1
}else{e= -1
}
l=e+d
*_u16(a,uint32(l5))=uint16(l)
}else{}
f=int32(*_u16(a,uint32(l5)+2))
if f&1==0{}else{g=base.I32_extend16_s(f)
if g<=0{h=1
}else{h= -1
}
n=h+g
*_u16(a,uint32(l5)+2)=uint16(n)
}
}
b=0
*_i32(a,uint32(l6))=b
*_i32(a,uint32(l7))=b
return b
}
func Fn29335(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
if l0==0{return 0
}
a=32-base.I32_clz(l0)
b=a<<9
if l1<int32(1)<<(uint(a)%32)-l0{c=b-512
}else{c=b
}
return c
}
func Fn29353(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var b,d,a,e,c int32
b=255
if l1==b{c=b
goto b
}
switch l0{case 0:d=l0
goto c
case 1,2,4,5,7,8:goto d
case 3:goto e
case 6:goto f
case 9:goto g
default:}
switch l0-12{case 0:goto h
default:case 3:goto i
}
d:d=6
c:a=d
a:if 5<uint32(a){c=b
goto b
}
e=int32(*(*uint8)(unsafe.Add(f,uint32(l1*6+a)+uint32(_consts[219]))))
c=e
b:return c
i:a=5
goto a
h:a=4
goto a
g:a=3
goto a
f:a=2
goto a
e:a=1
goto a
}
func Fn29363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var d,b,e,f,g,c,h,i int32
d=1
if l2<=d{goto c
}
b=l2
d:if 7<uint32((b-1)&255){goto a
}
e= *_i32(a,uint32(l0+b<<2+216))
if e== -1{goto a
}
f=l0+e<<4+268
e: *_i32(a,uint32(l1)+uint32(_consts[220]))=f
g=1
if l3<=g{goto f
}
c=l3
g:if 7<uint32((c-1)&255){goto b
}
h= *_i32(a,uint32(l0+c<<2+216))
if h== -1{goto b
}
i=l0+h<<4+268
h: *_i32(a,uint32(l1)+uint32(_consts[221]))=i
return
c:b=d
goto d
a:f=0
goto e
f:c=g
goto g
b:i=0
goto h
}
func Fn29364(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l0)+4048)
d= *_i32(a,uint32(c))
e=int32(*_u16(a,uint32(d)+155))
f= *_i32(a,uint32(l0+e&7<<2)+uint32(_consts[222]))
if f!=0{b=0
}else{g=int32(*_u8(a,uint32(l1)+uint32(_consts[223])))
b=g
}
return b
}
func Fn29367(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
if l0==0{return 0
}
b=int32(*_u8(a,uint32(l1)+uint32(_consts[224])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[223])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[225])))
if uint32(b)<uint32(e){d=b
}else{d=c
}
return d
}
func Fn29389(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
c= *_i32(a,uint32(l0)+4092)
if c<0{e= *_i32(a,uint32(l0)+24)
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn29390(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[227])))
c= *_i32(a,uint32(l0)+4084)
if c<0{e= *_i32(a,uint32(l0)+20)
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn29405(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var h,a,b,c,d,e,f,g int32
h=base.I32_rem_s(l1,int32(2))
a=base.I32_rem_s(l0,l2)
if a!=0{b=a
}else{b=l2
}
c=1
d=2
e=base.I32_div_s(h+b-c,d)
f=base.I32_div_s(l1-c,d)
if e<f{g=e
}else{g=f
}
return g
}
func Fn29450(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var j,p,d,b,k,e,f,c,q,r int32
var g,h,l,s,t,u,n,J,v,o,w,x,y,z,A,K float64
var B,C,D,E,F,L,G,H,I float64
var i int64
j=0
if j<l2{p=l2
}else{p=j
}
d=j
for{if p==d{break
}
g=float64(0)
b=l1+d*56
i=0
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
k= *_i32(a,uint32(b)+4)
e= *_i32(a,uint32(b))
h=base.F64_convert_i32_s(k-e+1)
f=e
c=e*240+l0-208
l=g
s=g
t=g
u=g
for{if f<=k{q=c+240
n= *_f64(a,uint32(q))
r=0
if base.B2i32(d==r)&base.B2i32(f<=e)==r{J= *_f64(a,uint32(c+248))
v= *_f64(a,uint32(c))
if base.F64_gt(n,v)!=0{o=n
}else{o=v
}
w=float64(0.001)
if base.F64_gt(o,w)!=0{x=o
}else{x=w
}
y=base.F64_add(l,base.F64_div(base.F64_div(J,x),base.F64_convert_i32_s(base.B2i32(d!=0)-e+k)))
*_f64(a,uint32(b)+24)=y
z=y
}else{z=l
}
A=base.F64_add(t,base.F64_div(n,h))
*_f64(a,uint32(b)+40)=A
K= *_f64(a,uint32(c+224))
B=base.F64_add(u,base.F64_div(K,h))
*_f64(a,uint32(b)+32)=B
C= *_f64(a,uint32(c+424))
D=float64(0.001)
if base.F64_gt(C,D)!=0{E=C
}else{E=D
}
F=base.F64_add(s,base.F64_div(E,h))
*_f64(a,uint32(b)+16)=F
L= *_f64(a,uint32(b)+8)
G= *_f64(a,uint32(c+416))
H=float64(0.001)
if base.F64_gt(G,H)!=0{I=G
}else{I=H
}
*_f64(a,uint32(b)+8)=base.F64_add(L,base.F64_div(I,h))
f=f+1
c=q
l=z
s=F
t=A
u=B
continue
}
break
break
}
d=d+1
continue
break
}
return
}
func Fn29487(m*base.Module,l0 int32,l1 int32,l2 float64)int32{a:=m.M
var w,d,x,j,k,y,b,z,l,n,A,o,p,q,f,r int32
var B,C,D,g,e,E,F,h,c,s,t int32
var G,u float64
var v,i,H,I int64
w= *_i32(a,uint32(l0)+uint32(_consts[228]))
d=int32(*_u8(a,uint32(l0)+uint32(_consts[229])))
x= *_i32(a,uint32(l0)+uint32(_consts[230]))
if d!=0{goto e
}
j=1000000
f:if d!=0{goto g
}
k=2000000
h:y= *_i32(a,uint32(l0)+uint32(_consts[231]))
if y!=0{goto i
}
b=k
j:z= *_i32(a,uint32(l0)+uint32(_consts[232]))
l= *_i32(a,uint32(z)+72)
G=Fn29485(m,l1,l)
a=m.M
n= *_i32(a,uint32(l0)+uint32(_consts[233]))
if d==0{goto b
}
if x==0{goto b
}
if n!=1{goto b
}
v= *_i64(a,uint32(l0)+uint32(_consts[243]))
if v== -1{c=b
goto a
}
A= *_i32(a,uint32(l0)+uint32(_consts[228]))
u=base.F64_div(base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_sqrt(base.F64_convert_i64_u(v)))<<9),base.F64_convert_i32_s(A))
o= *_i32(a,uint32(l0)+uint32(_consts[244]))
if o!=0{goto k
}
p=base.I32_trunc_sat_f64_s(base.F64_div(float64(300000),u))
l:q=base.I32_trunc_sat_f64_s(base.F64_mul(u,base.F64_convert_i32_s(p)))
if q<=20000{goto m
}
f=q
n:if 170000<=f{goto o
}
r=f
p:c=r
a:s=w*base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(l2,base.F64_convert_i32_u(c)),G))>>9
if s<=200{goto q
}
t=s
r:return t
e:j=750000
goto f
g:k=1500000
goto h
i:b=j
goto j
b:if d!=0{c=b
goto a
}
if n!=1{c=b
goto a
}
if l!=8{c=b
goto a
}
B= *_i32(a,uint32(l0)+uint32(_consts[234]))
if B==0{c=b
goto a
}
C= *_i32(a,uint32(l0)+uint32(_consts[235]))
if C==0{c=b
goto a
}
D= *_i32(a,uint32(l0)+uint32(_consts[236]))
if D!=0{c=b
goto a
}
g= *_i32(a,uint32(l0)+uint32(_consts[237]))
if 70<g{c=b
goto a
}
e= *_i32(a,uint32(l0)+uint32(_consts[238]))
if e!=0{goto s
}
t:i= *_i64(a,uint32(l0)+uint32(_consts[242]))
if uint64(i)<=1000{goto u
}
v:c=b<<3
goto a
k:p=o
goto l
m:f=20000
goto n
o:r=170000
goto p
w:h= *_i32(a,uint32(l0)+uint32(_consts[241]))
if e<=h<<2{goto c
}
H= *_i64(a,uint32(l0)+uint32(_consts[242]))
if uint64(H)<501{goto c
}
c=b<<3
goto a
s:E= *_i32(a,uint32(l0)+uint32(_consts[239]))
F= *_i32(a,uint32(l0)+uint32(_consts[240]))
if F<=E{goto w
}
goto t
d:c=b<<(uint(base.B2i32(400<uint64(i)))%32)
goto a
x:if 9<g{goto d
}
c=b<<2
goto a
u:if uint64(i)<501{goto d
}
if g!=0{goto x
}
goto v
c:if e<=h<<1{goto y
}
I= *_i64(a,uint32(l0)+uint32(_consts[242]))
if!(uint64(I)<201){c=b<<2
goto a
}
y:c=b<<(uint(base.B2i32(h<e))%32)
goto a
q:t=200
goto r
}
func Fn29494(m*base.Module,l0 int32,l1 float64,l2 float64,l3 int32)int32{a:=m.M
var q,r,b,d,h,f,i,j,k,s,t,c,e,l,g,n int32
var o,p int32
var u,v float64
q= *_i32(a,uint32(l0)+584)
r= *_i32(a,uint32(l0)+580)
b=q
d=r
for{if b<d{h=1
f=(b+d)>>(uint(h)%32)
u=Fn29485(m,f,l3)
a=m.M
i=base.F64_lt(u,l1)
if i!=0{j=f+h
}else{j=b
}
if i!=0{k=d
}else{k=f
}
b=j
d=k
continue
}
break
break
}
s= *_i32(a,uint32(l0)+584)
t= *_i32(a,uint32(l0)+580)
c=s
e=t
for{if c<e{l=1
g=(c+e)>>(uint(l)%32)
v=Fn29485(m,g,l3)
a=m.M
n=base.F64_lt(v,l2)
if n!=0{o=g+l
}else{o=c
}
if n!=0{p=e
}else{p=g
}
c=o
e=p
continue
}
break
break
}
return c-b
}
func Fn29529(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l1)+uint32(_consts[245]))=l1+196616
*_i32(a,uint32(l1)+uint32(_consts[246]))=l1+65548
b= -1
Fn27620(m,l1,l0,0)
a=m.M
c= *_i32(a,uint32(l1)+uint32(_consts[246]))
Fn27624(m,c,l0+10,b)
a=m.M
d= *_i32(a,uint32(l1)+uint32(_consts[245]))
Fn27624(m,d,l0+148,b)
a=m.M
return
}
func Fn29531(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 13<=uint32(l0){return l0-13
}
if uint32(l0)<=9{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[247])))
a=b
}else{a= -1
}
return a
}
func Fn29549(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,e,c,d,f int32
a=l1
*(*uint8)(unsafe.Add(b,uint32(l0)+75))=uint8(a)
e=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+155)))
if a!=1{c=512
}else{c=0
}
if 1<uint32(a){d=256
}else{d=0
}
f=e&64767|(c|d)
*(*uint16)(unsafe.Add(b,uint32(l0)+155))=uint16(f)
return
}
func Fn29583(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=0
for{if a!=9{b=1
*(*uint8)(unsafe.Add(c,uint32(a+(l1+l0*9))))=uint8(b)
a=a+b
continue
}
break
break
}
return
}
func Fn29584(m*base.Module,l0 int32){a:=m.M
var b,h,c,i,d,j,e,k,f,l,g,n int32
b=0
for{if b!=9{h=1
*_u8(a,uint32(b+(l0+9)))=uint8(h)
b=b+h
continue
}
break
break
}
c=0
for{if c!=9{i=1
*_u8(a,uint32(c+(l0+18)))=uint8(i)
c=c+i
continue
}
break
break
}
d=0
for{if d!=9{j=1
*_u8(a,uint32(d+(l0+27)))=uint8(j)
d=d+j
continue
}
break
break
}
e=0
for{if e!=9{k=1
*_u8(a,uint32(e+(l0+36)))=uint8(k)
e=e+k
continue
}
break
break
}
f=0
for{if f!=9{l=1
*_u8(a,uint32(f+(l0+45)))=uint8(l)
f=f+l
continue
}
break
break
}
g=0
for{if g!=9{n=1
*_u8(a,uint32(g+(l0+54)))=uint8(n)
g=g+n
continue
}
break
break
}
return
}
func Fn29642(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if 13<=uint32(l0){return l0-13
}
if uint32(l0)<=9{b= *(*int32)(unsafe.Add(c,uint32(l0<<2)+uint32(_consts[248])))
a=b
}else{a= -1
}
return a
}
func Fn29675(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[249])))
if d!=4{a=c
}else{e=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+uint32(_consts[250]))))
if e==2{a=c
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[251])))
a=base.B2i32(1<f)
}
}
return a
}
func Fn29697(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var at,b,F,au,G,u,av,aw,ax,ay,H,az,I,J,K,L int32
var aA,N,O,q,aB,v,P,Q,R,S,T,aC,aD,aE,c,aF int32
var w,aG,x,U,V,W,aH,j,k,e,y,X,Y,d,z,Z int32
var f,aa,ab,ac,ad,r,ae,af,ag,g,ah,h,l,aI,aJ,aK int32
var ai,aL,A,aM,aN,n,aj,ak,al,aO,am,an,ao,aP,i,B int32
var o,s,ap,aq,ar,p,C,aQ,aR,as,D,E,aS int32
var t int64
_=aB
at=m.G0
b=at-32
m.G0=b
t=0
*_i64(a,uint32(b)+24)=t
*_i64(a,uint32(b)+16)=t
*_i64(a,uint32(b)+8)=t
*_i64(a,uint32(b))=t
if l1!=0{goto e
}
F=25872
f: *_i32(a,uint32(b)+28)=l0+F
au= *_i32(a,uint32(l0)+uint32(_consts[252]))
if l1!=0{goto g
}
G=9944
h: *_i32(a,uint32(b)+24)=au+G
u=l0+l1*1336
av= *_i32(a,uint32(u+352))
*_i32(a,uint32(b)+20)=av
aw= *_i32(a,uint32(l0)+uint32(_consts[253]))
ax= *_i32(a,uint32(aw))
ay=int32(*_u8(a,uint32(ax+l1+130)))
H=u+248
az= *_i32(a,uint32(H))
I= *_i32(a,uint32(l0)+uint32(_consts[254]))
J= *_i32(a,uint32(l0)+uint32(_consts[255]))
K=int32(*_u8(a,uint32(l2)+uint32(_consts[256])))
L=u+244
aA= *_i32(a,uint32(L))
N=int32(uint32(K)>>(uint(aA)%32))
if uint32(N)<4{goto i
}
O=0
j:q=0
aB=base.B2i32(q<l1)
if q<l1{goto k
}
v=q
l: *_i32(a,uint32(b)+12)=v+N
P=int32(*_u8(a,uint32(l2)+uint32(_consts[257])))
if uint32(int32(uint32(P)>>(uint(az)%32)))<4{goto m
}
Q=0
n:if q<l1{goto o
}
R=0
p:S=31
T=3
aC= *_i32(a,uint32(H))
*_i32(a,uint32(b))=R+(J&(J>>(uint(S)%32))>>(uint(T)%32)+P)>>(uint(aC)%32)
*_i32(a,uint32(b)+8)=ay
aD= *_i32(a,uint32(L))
*_i32(a,uint32(b)+4)=(K+I&(I>>(uint(S)%32))>>(uint(T)%32))>>(uint(aD)%32)+v
aE=m.G0
c=aE-16
aF= *_i32(a,uint32(b)+8)
w=1
aG= *_i32(a,uint32(b)+4)
x=aG-w
U= *_i32(a,uint32(b))
V=x+U
if V<=w{goto q
}
W=V
r:aH= *_i32(a,uint32(b)+28)
j= *_i32(a,uint32(b)+12)
k= *_i32(a,uint32(b)+20)
e=1
y=0
s:if e!=W{goto t
}
m.G0=b+32
return y
e:F=26992
goto f
g:G=10574
goto h
i:O=2
goto j
k:v=O
goto l
m:Q=2
goto n
o:R=Q
goto p
q:W=w
goto r
t:X=e-U
if e<x{goto u
}
Y=x
v:d=Y
z=y
w:if d<=X|X>>31{goto x
}
Z=0
f=e-d
if base.B2i32(d!=Z)!=base.B2i32(Z<f){goto y
}
ae=k+f*j
af=1
ag=d-af
g=int32(*_u8(a,uint32(ae+ag)))
*_u8(a,uint32(c)+13)=uint8(g)
ah=k+(f-af)*j
h=int32(*_u8(a,uint32(ah+d)))
*_u8(a,uint32(c)+14)=uint8(h)
l=int32(*_u8(a,uint32(ag+ah)))
*_u8(a,uint32(c)+15)=uint8(l)
aI=int32(*(*uint8)(unsafe.Add(a,_consts[258])))
*_u8(a,uint32(c)+12)=uint8(aI)
aJ=int32(*(*uint16)(unsafe.Add(a,_consts[259])))
*_u16(a,uint32(c)+10)=uint16(aJ)
if h==g{goto z
}
A=l&255
if g!=A{goto A
}
aM=3
*_u8(a,uint32(c)+10)=uint8(aM)
n=2
B:if h!=255{goto C
}
ao=n
D: *_u8(a,uint32(c)+14)=uint8(l)
aP=1
*_u8(a,uint32(c)+11)=uint8(aP)
i=ao
a:B=int32(*_u8(a,uint32(ae+d)))
o=0
s=B
E:if o!=i{goto F
}
aq=s
G:ar=0
p=ar
C=ar
H:if p==i{goto I
}
aQ=int32(*_u8(a,uint32(p)+uint32(_consts[260])))
aR=int32(*_u8(a,uint32(c+10+p)))
p=p+1
C=aQ*aR+C
goto H
u:Y=e
goto v
x:e=e+1
y=z
goto s
b:aS= *_i32(a,uint32(aH+(aF-2)*160+D<<5+E<<2))
d=d-1
z=aS+z
goto w
J:am=0
if r!=ad{goto K
}
an=am
L:D=am
E=an
goto b
y:if 0<f{goto M
}
aa=f*j
ab=aa
ac=k+aa+d-1
N:ad=int32(*_u8(a,uint32(ac)))
r=int32(*_u8(a,uint32(ab+k+d)))
if uint32(ad)<=uint32(r){goto J
}
D=0
E=r+1
goto b
M:ab=f*j
ac=k+(f-1)*j+d
goto N
c: *_u8(a,uint32(c)+13)=uint8(h)
*_u8(a,uint32(c)+10)=uint8(al)
aO=2
*_u8(a,uint32(c)+11)=uint8(aO)
*_u8(a,uint32(c)+14)=uint8(g)
i=ak
goto a
C:if uint32(g)<=uint32(h){i=n
goto a
}
if g==A{i=n
goto a
}
ak=n
al=2
goto c
O:aj=2
if h==255{ao=aj
goto D
}
ak=aj
al=3
goto c
A:if h==A{goto O
}
n=3
goto B
P:aN=5
*_u8(a,uint32(c)+10)=uint8(aN)
i=1
goto a
z:aK=4
*_u8(a,uint32(c)+10)=uint8(aK)
ai=255
*_u8(a,uint32(c)+14)=uint8(ai)
if g==l&ai{goto P
}
*_u8(a,uint32(c)+14)=uint8(l)
aL=1
*_u8(a,uint32(c)+11)=uint8(aL)
i=2
goto a
K:an=r
goto L
d:o=o+1
s=as
goto E
F:ap=int32(*_u8(a,uint32(c+13+o)))
if uint32(B)<uint32(ap){goto Q
}
if B!=ap{as=s
goto d
}
aq=o
goto G
Q:as=s+1
goto d
I:D=9-C&255
E=aq
goto b
}
func Fn29708(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,d,e,f,a int32
c=0
if 95<l1{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)))
if d==0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+uint32(_consts[261])))
f=int32(*(*uint8)(unsafe.Add(b,uint32(e+l1*80))))
a=f
}
}
return a
}
func Fn29712(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c int32
if l1==0{goto a
}
switch l0-6{case 0:c=l2
goto b
case 1:goto a
default:}
a=1
if l0<=a{goto c
}
b=l0
d:c=b
b:return c
a:return 1
c:b=a
goto d
}
func Fn29717(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var x,e,r,s,t,b,f,g,h,i,c,j,y,z,A,k int32
var u,v,w,l,n,o,p,d,q,B,C,D int32
x= *_i32(a,uint32(l0)+4)
if x!=0{e=0
if e<l1{r=l1
}else{r=e
}
s=0
if s<l2{t=l2
}else{t=s
}
b=1
f=l3
g=l7<<(uint(b)%32)
h=l5<<(uint(b)%32)
i=e
for{if base.B2i32(i==r)==0{c=0
j=t
for{if j!=0{y=int32(*_u16(a,uint32(c+h)))
z=int32(*_u16(a,uint32(c+g)))
A=y-z
*_u16(a,uint32(c+f))=uint16(A)
c=c+2
j=j-1
continue
}
break
break
}
f=f+l4<<(uint(b)%32)
g=g+l8<<(uint(b)%32)
h=l6<<(uint(b)%32)+h
i=i+1
continue
}
break
break
}
return
}
k=0
if k<l1{u=l1
}else{u=k
}
v=0
if v<l2{w=l2
}else{w=v
}
l=l3
n=l5
o=l7
p=k
for{if base.B2i32(p==u)==0{d=0
q=l
for{if base.B2i32(d==w)==0{B=int32(*_u8(a,uint32(d+n)))
C=int32(*_u8(a,uint32(d+o)))
D=B-C
*_u16(a,uint32(q))=uint16(D)
d=d+1
q=q+2
continue
}
break
break
}
l=l+l4<<1
n=n+l6
o=o+l8
p=p+1
continue
}
break
break
}
return
}
func Fn29723(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[262])))
c= *_i32(a,uint32(l0)+4084)
if c<0{e= *_i32(a,uint32(l0)+20)
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn29724(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
b=int32(*_u8(a,uint32(l1)+uint32(_consts[263])))
c= *_i32(a,uint32(l0)+4092)
if c<0{e= *_i32(a,uint32(l0)+24)
d=c>>(uint(e+3)%32)+b
}else{d=b
}
return d>>2
}
func Fn29730(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,o,t,w,x,e,f,p,u,q,y,g,h,i,z,j int32
var r,A,k,c,B,C,D,E,F,G,H,v int32
var l,I,s,n,J,K,d int64
b= *_i32(a,uint32(l0)+uint32(_consts[264]))
o=b+16968
t= *_i32(a,uint32(l0))
w=int32(*_u8(a,uint32(l1)+uint32(_consts[263])))
x=int32(*_u8(a,uint32(l1)+uint32(_consts[262])))
e=t
f=w*x<<1
l=4294967295
p=t
for{if p&7!=0{u=f
}else{u=0
}
if u!=0{q=1
y=int32(*_u8(a,uint32(e)))
I=int64(*_u32(a,uint32(o+(y^base.I32_wrap_i64(l)&255)<<2)))
e=e+q
f=f-q
l=I^int64(uint64(l)>>8)
p=p+q
continue
}
break
break
}
g=e
h=f
s=l
for{if uint32(h)<=7{break
}
K= *_i64(a,uint32(g))
d=K^s
j=base.I32_wrap_i64(d)
r=1020
A= *_i32(a,uint32(b+23112+int32(uint32(j)>>6)&r))
k=255
c=2
B= *_i32(a,uint32(b+24136+j&k<<(uint(c)%32)))
C= *_i32(a,uint32(b+22088+int32(uint32(j)>>14)&r))
D= *_i32(a,uint32(b+21064+int32(uint32(j)>>22)&r))
E= *_i32(a,uint32(b+20040+base.I32_wrap_i64(int64(uint64(d)>>32))&k<<(uint(c)%32)))
F= *_i32(a,uint32(b+19016+base.I32_wrap_i64(int64(uint64(d)>>40))&k<<(uint(c)%32)))
G= *_i32(a,uint32(b+17992+base.I32_wrap_i64(int64(uint64(d)>>48))&k<<(uint(c)%32)))
H= *_i32(a,uint32(o+base.I32_wrap_i64(int64(uint64(d)>>56))<<(uint(c)%32)))
v=8
g=g+v
h=h-v
s=base.I64_extend_i32_u(A^B^C^D^E^F^G^H)
continue
break
}
n=s
i=0
for{if base.B2i32(h==i)==0{z=int32(*_u8(a,uint32(g+i)))
J=int64(*_u32(a,uint32(o+(z^base.I32_wrap_i64(n)&255)<<2)))
n=J^int64(uint64(n)>>8)
i=i+1
continue
}
break
break
}
return(base.I32_wrap_i64(n)^-1)<<5+l1
}
func Fn29742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,e,d int32
if l0==0{return 0
}
b=int32(*_u8(a,uint32(l1)+uint32(_consts[265])))
c=int32(*_u8(a,uint32(l0)+uint32(_consts[266])))
e=int32(*_u8(a,uint32(c)+uint32(_consts[267])))
if uint32(b)<uint32(e){d=b
}else{d=c
}
return d
}
func Fn29763(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a=int32(*(*int16)(unsafe.Add(c,uint32(l0+base.B2i32(l1!=0)<<1))))
if l2!=0{d=int32(*(*uint8)(unsafe.Add(c,uint32(l1+l2))))
b=(d*a+16)>>5
}else{b=a
}
return b
}
func Fn29767(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var a,b,e,c,d int32
a=15
if uint32(a)<=uint32(l0){b=a
}else{b=l0
}
e= *(*int32)(unsafe.Add(f,uint32(l1+b<<2-12)))
c=14
if uint32(c)<uint32(l0){d=base.I32_clz(l0-c)<<10^32256
}else{d=0
}
return e+d
}
func Fn29810(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l2)+8)=b+1
c= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l2)+4)=c+d
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l0))
*_i32(a,uint32(l2))=e+f
return
}
func Fn29813(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+8))
b= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if b<<1<a{return 3
}
if b<a{return 2
}
return base.B2i32(b>>1<a)
}
func Fn29882(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var u,v,l,F,ak,f,n,d,b,G,H,o,I,p,J,al int32
var w,h,i,am,an,K,ao,ap,L,aq,N,ar,as,O,x,at int32
var P,y,au,av,aw,ax,z,ay,Q,R,S,az,aA,aB,aC,T int32
var U,q,A,V,aD,g,r,e,c,W,X,s,Y,t,Z,aE int32
var B,j,k,aF,aG,aa,aH,aI,ab,aJ,ac,aK,aL,ad,C,aM int32
var ae,D,aN,aO,aP,aQ,E,aR,af,ag,ah,aS,aT,aU,aV,ai int32
var aj int32
u=0
v=l2<<2
l=1
F=l2<<(uint(l)%32)
ak= *(*int32)(unsafe.Add(a,_consts[268]))
f= *(*int32)(unsafe.Add(a,_consts[269]))
n= *(*int32)(unsafe.Add(a,_consts[270]))
d= *(*int32)(unsafe.Add(a,_consts[271]))
b=l0+v
G=9
for{H=b+(u-F)
o=int32(*_u8(a,uint32(H)))
I=b+l2
p=int32(*_u8(a,uint32(I)))
J=o-p
al=int32(*_u8(a,uint32(d+J)))
w=b+(u-l2)
h=int32(*_u8(a,uint32(w)))
i=int32(*_u8(a,uint32(b)))
am=int32(*_u8(a,uint32(d+(h-i))))
if l3<<(uint(l)%32)|l<al+am<<2{}else{an=int32(*_u8(a,uint32(b+(u-v))))
K=int32(*_u8(a,uint32(b+l2*-3)))
ao=int32(*_u8(a,uint32(d+(an-K))))
if l4<ao{}else{ap=int32(*_u8(a,uint32(d+(K-o))))
if uint32(l4)<uint32(ap){}else{L=int32(*_u8(a,uint32(d+(o-h))))
if uint32(l4)<uint32(L){}else{aq=int32(*_u8(a,uint32(b+l2*3)))
N=int32(*_u8(a,uint32(b+F)))
ar=int32(*_u8(a,uint32(d+(aq-N))))
if uint32(l4)<uint32(ar){}else{as=int32(*_u8(a,uint32(d+(N-p))))
if uint32(l4)<uint32(as){}else{O=int32(*_u8(a,uint32(d+(p-i))))
if uint32(l4)<uint32(O){}else{x=(i-h)*3
if base.B2i32(L<=l5)&base.B2i32(uint32(O)<=uint32(l5))==0{at=int32(*_i8(a,uint32(J+ak)))
P=x+at
y=3
au=int32(*_i8(a,uint32(n+(P+4)>>(uint(y)%32))))
av=int32(*_i8(a,uint32(n+(P+y)>>(uint(y)%32))))
aw=int32(*_u8(a,uint32(av+(f+h))))
*_u8(a,uint32(w))=uint8(aw)
ax=int32(*_u8(a,uint32(f+(i-au))))
*_u8(a,uint32(b))=uint8(ax)
}else{z=3
ay=int32(*_i8(a,uint32(n+(x+z)>>(uint(z)%32))))
Q=int32(*_i8(a,uint32(n+(x+4)>>(uint(z)%32))))
R=1
S=(Q+R)>>(uint(R)%32)
az=int32(*_u8(a,uint32(f+S+o)))
*_u8(a,uint32(H))=uint8(az)
aA=int32(*_u8(a,uint32(ay+(f+h))))
*_u8(a,uint32(w))=uint8(aA)
aB=int32(*_u8(a,uint32(f+(i-Q))))
*_u8(a,uint32(b))=uint8(aB)
aC=int32(*_u8(a,uint32(f+(p-S))))
*_u8(a,uint32(I))=uint8(aC)
}
}
}
}
}
}
}
}
T=1
U=G-T
if uint32(T)<uint32(U){b=b+l
G=U
continue
}
break
break
}
q=1
A=0
V=l2<<(uint(q)%32)
aD= *(*int32)(unsafe.Add(a,_consts[268]))
g= *(*int32)(unsafe.Add(a,_consts[269]))
r= *(*int32)(unsafe.Add(a,_consts[270]))
e= *(*int32)(unsafe.Add(a,_consts[271]))
c=l1+v
W=9
for{X=c+(A-V)
s=int32(*_u8(a,uint32(X)))
Y=c+l2
t=int32(*_u8(a,uint32(Y)))
Z=s-t
aE=int32(*_u8(a,uint32(e+Z)))
B=c+(A-l2)
j=int32(*_u8(a,uint32(B)))
k=int32(*_u8(a,uint32(c)))
aF=int32(*_u8(a,uint32(e+(j-k))))
if l3<<(uint(q)%32)|q<aE+aF<<2{}else{aG=int32(*_u8(a,uint32(c+(A-l2<<2))))
aa=int32(*_u8(a,uint32(c+l2*-3)))
aH=int32(*_u8(a,uint32(e+(aG-aa))))
if l4<aH{}else{aI=int32(*_u8(a,uint32(e+(aa-s))))
if uint32(l4)<uint32(aI){}else{ab=int32(*_u8(a,uint32(e+(s-j))))
if uint32(l4)<uint32(ab){}else{aJ=int32(*_u8(a,uint32(c+l2*3)))
ac=int32(*_u8(a,uint32(c+V)))
aK=int32(*_u8(a,uint32(e+(aJ-ac))))
if uint32(l4)<uint32(aK){}else{aL=int32(*_u8(a,uint32(e+(ac-t))))
if uint32(l4)<uint32(aL){}else{ad=int32(*_u8(a,uint32(e+(t-k))))
if uint32(l4)<uint32(ad){}else{C=(k-j)*3
if base.B2i32(ab<=l5)&base.B2i32(uint32(ad)<=uint32(l5))==0{aM=int32(*_i8(a,uint32(Z+aD)))
ae=C+aM
D=3
aN=int32(*_i8(a,uint32(r+(ae+4)>>(uint(D)%32))))
aO=int32(*_i8(a,uint32(r+(ae+D)>>(uint(D)%32))))
aP=int32(*_u8(a,uint32(aO+(g+j))))
*_u8(a,uint32(B))=uint8(aP)
aQ=int32(*_u8(a,uint32(g+(k-aN))))
*_u8(a,uint32(c))=uint8(aQ)
}else{E=3
aR=int32(*_i8(a,uint32(r+(C+E)>>(uint(E)%32))))
af=int32(*_i8(a,uint32(r+(C+4)>>(uint(E)%32))))
ag=1
ah=(af+ag)>>(uint(ag)%32)
aS=int32(*_u8(a,uint32(g+ah+s)))
*_u8(a,uint32(X))=uint8(aS)
aT=int32(*_u8(a,uint32(aR+(g+j))))
*_u8(a,uint32(B))=uint8(aT)
aU=int32(*_u8(a,uint32(g+(k-af))))
*_u8(a,uint32(c))=uint8(aU)
aV=int32(*_u8(a,uint32(g+(t-ah))))
*_u8(a,uint32(Y))=uint8(aV)
}
}
}
}
}
}
}
}
ai=1
aj=W-ai
if uint32(ai)<uint32(aj){c=c+q
W=aj
continue
}
break
break
}
return
}
func Fn29889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var s,af,f,l,d,b,C,D,n,E,o,F,ag,t,h,i int32
var ah,ai,G,aj,ak,H,al,I,am,an,J,u,ao,K,v,ap int32
var aq,ar,as,w,at,L,N,O,au,av,aw,ax,P,Q,x,ay int32
var g,p,e,c,R,S,q,T,r,U,az,y,j,k,aA,aB int32
var V,aC,aD,W,aE,X,aF,aG,Y,z,aH,Z,A,aI,aJ,aK int32
var aL,B,aM,aa,ab,ac,aN,aO,aP,aQ,ad,ae int32
s=1
af= *(*int32)(unsafe.Add(a,_consts[268]))
f= *(*int32)(unsafe.Add(a,_consts[269]))
l= *(*int32)(unsafe.Add(a,_consts[270]))
d= *(*int32)(unsafe.Add(a,_consts[271]))
b=l0+4
C=9
for{D=b+ -2
n=int32(*_u8(a,uint32(D)))
E=b+s
o=int32(*_u8(a,uint32(E)))
F=n-o
ag=int32(*_u8(a,uint32(d+F)))
t=b+ -1
h=int32(*_u8(a,uint32(t)))
i=int32(*_u8(a,uint32(b)))
ah=int32(*_u8(a,uint32(d+(h-i))))
if l3<<(uint(s)%32)|s<ag+ah<<2{}else{ai=int32(*_u8(a,uint32(b+-4)))
G=int32(*_u8(a,uint32(b+-3)))
aj=int32(*_u8(a,uint32(d+(ai-G))))
if l4<aj{}else{ak=int32(*_u8(a,uint32(d+(G-n))))
if uint32(l4)<uint32(ak){}else{H=int32(*_u8(a,uint32(d+(n-h))))
if uint32(l4)<uint32(H){}else{al=int32(*_u8(a,uint32(b+3)))
I=int32(*_u8(a,uint32(b+2)))
am=int32(*_u8(a,uint32(d+(al-I))))
if uint32(l4)<uint32(am){}else{an=int32(*_u8(a,uint32(d+(I-o))))
if uint32(l4)<uint32(an){}else{J=int32(*_u8(a,uint32(d+(o-i))))
if uint32(l4)<uint32(J){}else{u=(i-h)*3
if base.B2i32(H<=l5)&base.B2i32(uint32(J)<=uint32(l5))==0{ao=int32(*_i8(a,uint32(F+af)))
K=u+ao
v=3
ap=int32(*_i8(a,uint32(l+(K+4)>>(uint(v)%32))))
aq=int32(*_i8(a,uint32(l+(K+v)>>(uint(v)%32))))
ar=int32(*_u8(a,uint32(aq+(f+h))))
*_u8(a,uint32(t))=uint8(ar)
as=int32(*_u8(a,uint32(f+(i-ap))))
*_u8(a,uint32(b))=uint8(as)
}else{w=3
at=int32(*_i8(a,uint32(l+(u+w)>>(uint(w)%32))))
L=int32(*_i8(a,uint32(l+(u+4)>>(uint(w)%32))))
N=1
O=(L+N)>>(uint(N)%32)
au=int32(*_u8(a,uint32(f+O+n)))
*_u8(a,uint32(D))=uint8(au)
av=int32(*_u8(a,uint32(at+(f+h))))
*_u8(a,uint32(t))=uint8(av)
aw=int32(*_u8(a,uint32(f+(i-L))))
*_u8(a,uint32(b))=uint8(aw)
ax=int32(*_u8(a,uint32(f+(o-O))))
*_u8(a,uint32(E))=uint8(ax)
}
}
}
}
}
}
}
}
P=1
Q=C-P
if uint32(P)<uint32(Q){b=b+l2
C=Q
continue
}
break
break
}
x=1
ay= *(*int32)(unsafe.Add(a,_consts[268]))
g= *(*int32)(unsafe.Add(a,_consts[269]))
p= *(*int32)(unsafe.Add(a,_consts[270]))
e= *(*int32)(unsafe.Add(a,_consts[271]))
c=l1+4
R=9
for{S=c+ -2
q=int32(*_u8(a,uint32(S)))
T=c+x
r=int32(*_u8(a,uint32(T)))
U=q-r
az=int32(*_u8(a,uint32(e+U)))
y=c+ -1
j=int32(*_u8(a,uint32(y)))
k=int32(*_u8(a,uint32(c)))
aA=int32(*_u8(a,uint32(e+(j-k))))
if l3<<(uint(x)%32)|x<az+aA<<2{}else{aB=int32(*_u8(a,uint32(c+-4)))
V=int32(*_u8(a,uint32(c+-3)))
aC=int32(*_u8(a,uint32(e+(aB-V))))
if l4<aC{}else{aD=int32(*_u8(a,uint32(e+(V-q))))
if uint32(l4)<uint32(aD){}else{W=int32(*_u8(a,uint32(e+(q-j))))
if uint32(l4)<uint32(W){}else{aE=int32(*_u8(a,uint32(c+3)))
X=int32(*_u8(a,uint32(c+2)))
aF=int32(*_u8(a,uint32(e+(aE-X))))
if uint32(l4)<uint32(aF){}else{aG=int32(*_u8(a,uint32(e+(X-r))))
if uint32(l4)<uint32(aG){}else{Y=int32(*_u8(a,uint32(e+(r-k))))
if uint32(l4)<uint32(Y){}else{z=(k-j)*3
if base.B2i32(W<=l5)&base.B2i32(uint32(Y)<=uint32(l5))==0{aH=int32(*_i8(a,uint32(U+ay)))
Z=z+aH
A=3
aI=int32(*_i8(a,uint32(p+(Z+4)>>(uint(A)%32))))
aJ=int32(*_i8(a,uint32(p+(Z+A)>>(uint(A)%32))))
aK=int32(*_u8(a,uint32(aJ+(g+j))))
*_u8(a,uint32(y))=uint8(aK)
aL=int32(*_u8(a,uint32(g+(k-aI))))
*_u8(a,uint32(c))=uint8(aL)
}else{B=3
aM=int32(*_i8(a,uint32(p+(z+B)>>(uint(B)%32))))
aa=int32(*_i8(a,uint32(p+(z+4)>>(uint(B)%32))))
ab=1
ac=(aa+ab)>>(uint(ab)%32)
aN=int32(*_u8(a,uint32(g+ac+q)))
*_u8(a,uint32(S))=uint8(aN)
aO=int32(*_u8(a,uint32(aM+(g+j))))
*_u8(a,uint32(y))=uint8(aO)
aP=int32(*_u8(a,uint32(g+(k-aa))))
*_u8(a,uint32(c))=uint8(aP)
aQ=int32(*_u8(a,uint32(g+(r-ac))))
*_u8(a,uint32(T))=uint8(aQ)
}
}
}
}
}
}
}
}
ad=1
ae=R-ad
if uint32(ad)<uint32(ae){c=c+l2
R=ae
continue
}
break
break
}
return
}
func Fn30007(m*base.Module,l0 int32)int32{b:=m.M
var a,c int32
if l0!=0{a=0
base.MemoryFill(m,l0,a,int32(172))
*(*int32)(unsafe.Add(b,uint32(l0)+72))=18957
c= *(*int32)(unsafe.Add(b,uint32(l0)+92))
if c==a{*(*int32)(unsafe.Add(b,uint32(l0)+92))=a
}else{}
}else{}
return 1
}
func Fn30036(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l1)+32)=c
d= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l1)+64)=d
e= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(l1)+96)=e
return
}
func Fn30102(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c,d int32
b=0
*_i64(a,uint32(l0)+12)=b
*_i32(a,uint32(l0)+20)=0
*_i64(a,uint32(l0)+4)=b
*_i32(a,uint32(l0)+12)=l0+8
c=256
if l1<=c{d=c
}else{d=l1
}
*_i32(a,uint32(l0))=d
return
}
func Fn30164(m*base.Module,l0 int32){a:=m.M
var c int32
var b int64
if l0!=0{c= *_i32(a,uint32(l0)+16)
Fn38023(m,c)
a=m.M
b=0
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
}else{}
return
}
func Fn30168(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c,d,e,f int32
b= *_i64(a,uint32(l0))
*_i64(a,uint32(l1))=b
c= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l1)+20)=c
d= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l1)+12)=d+(e-f)
return
}
func Fn30172(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var d,e,g,a int32
var b,h,f int64
d=0
b=base.I64_extend_i32_s(int32(1)<<(uint(l1)%32))
e=4
if b!=0{goto b
}
c:g=Fn38024(m,base.I32_wrap_i64(b),e)
c=m.M
a=g
a: *(*int32)(unsafe.Add(c,uint32(l0)))=a
if a==0{goto d
}
*(*int32)(unsafe.Add(c,uint32(l0)+8))=l1
*(*int32)(unsafe.Add(c,uint32(l0)+4))=32-l1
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
func Fn30652(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l3))
c= *_i32(a,uint32(l0)+324)
d= *_i32(a,uint32(l1)+80)
e= *_i32(a,uint32(d))
f=int32(*_u16(a,uint32(l2)))
g=int32(*_u8(a,uint32(c+int32(uint32(e*f+4)>>3)&1023)+128))
*_u8(a,uint32(b+l4))=uint8(g)
return
}
func Fn30730(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l1!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0)+8)
m.T0[e].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn30737(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c,e,f int32
b= *_i32(a,uint32(l0))
d=int32(*_u8(a,uint32(b)))
c= *_i32(a,uint32(l1))
e=int32(*_u8(a,uint32(c)))
if d!=e{goto a
}
f=Fn37990(m,b,c)
a=m.M
if f==0{return 1
}
a:return 0
}
func Fn30741(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a= *(*int32)(unsafe.Add(d,uint32(l0)))
b=255
c=31
return((a&b*c+int32(uint32(a)>>8)&b)*c+int32(uint32(a)>>16)&b)*c+int32(uint32(a)>>24)
}
func Fn30774(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,e,d int32
if l0==0{goto a
}
c= *(*int32)(unsafe.Add(b,uint32(l0)))
if c==0{goto a
}
a=c
b:e= *(*int32)(unsafe.Add(b,uint32(a)+8))
if l1==e{goto c
}
d= *(*int32)(unsafe.Add(b,uint32(a)+4))
if d!=0{a=d
goto b
}
a:return 0
c:return a
}
func Fn30812(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b=Fn30847(m,d,l2,9437387)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b==0{return 64
}
c=0
*_i32(a,uint32(l4))=c
*_i32(a,uint32(l3))=b
return c
}
func Fn30813(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0))
b=Fn30847(m,d,l2,9437534)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
if b==0{return 64
}
c=0
*_i32(a,uint32(l4))=c
*_i32(a,uint32(l3))=b
return c
}
func Fn30824(m*base.Module,l0 int32)int32{b:=m.M
var e,a,f,c,d int32
e= *(*int32)(unsafe.Add(b,uint32(l0)+36))
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
if uint32(e)<=uint32(a+1){c=0
d=a
}else{f=int32(*(*uint16)(unsafe.Add(b,uint32(a))))
c=f
d=a+2
}
*(*int32)(unsafe.Add(b,uint32(l0)+32))=d
return c
}
func Fn30835(m*base.Module,l0 int32,l1 int32)int32{t:=m.M
var af,e,u,c,f,v,w,x,y,p,k,q,z,a,g,A int32
var B,b,ag,C,D,ah,E,F,G,H,I,h,i,r,d,l int32
var J,ai,K,j,L,N,O,P,Q,R,S,T,aj,U,V,W int32
var n,X,Y,Z,aa,ab,s,ac,o int32
var ad,ae int64
_,_,_,_=ag,ah,ai,aj
af=m.G0
e=af-16
m.G0=e
*(*int32)(unsafe.Add(t,uint32(e)+12))=l1
*(*int32)(unsafe.Add(t,uint32(e)+8))=l0
u=e+8
if u==0{goto b
}
ad= *(*int64)(unsafe.Add(t,uint32(u)))
ae=int64(uint64(ad)>>32)
c=base.I32_wrap_i64(ae)
f=base.I32_wrap_i64(ad)
if f==0{goto c
}
w=f>>31
x=f^w-w
if ae!=0{goto d
}
ac=x
e:o=ac
a:m.G0=e+16
return o
b:o=0
goto a
c:v=c>>31
o=c^v-v
goto a
d:y=c>>31
p=c^y-y|x
k=base.I32_clz(p)
q=k-2
if uint32(p)<=1073741823{goto f
}
z=2-k
a=c>>(uint(z)%32)
g=f>>(uint(z)%32)
g:A=0
B=A-a
b=A-g
if g<a{goto h
}
ah=base.B2i32(a<b)
if a<b{goto i
}
E=a
j:if a<b{goto k
}
F=g
l:G=E
H=F
m:I=1
h=I
i=I
r=H
d=G
n:l=0
J=(h+r)>>(uint(i)%32)
ai=base.B2i32(l<d)
if l<d{goto o
}
K=J
p:j=d+K
L=0
N=(h+d)>>(uint(i)%32)
if l<d{goto q
}
O=L-N
r:P=r+O
Q=1
R=h<<(uint(Q)%32)
S=i+Q
T=(P+R)>>(uint(S)%32)
aj=base.B2i32(0<j)
if 0<j{goto s
}
U=T
t:V=(j+R)>>(uint(S)%32)
if 0<j{goto u
}
W=0-V
v:n=P+W
X=2
Y=i+X
if Y!=23{h=h<<(uint(X)%32)
i=Y
r=n
d=j+U
goto n
}
Z=0
aa=n>>31
ab=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(n^aa-aa)*3688454934+1073741824)>>32))
if n<Z{goto w
}
s=ab
x:if uint32(p)<=536870911{goto y
}
ac=s<<(uint(2-k)%32)
goto e
f:a=c<<(uint(q)%32)
g=f<<(uint(q)%32)
goto g
h:ag=base.B2i32(b<a)
if b<a{goto z
}
C=B
A:if b<a{goto B
}
D=b
C:G=C
H=D
goto m
z:C=b
goto A
B:D=a
goto C
i:E=g
goto j
k:F=B
goto l
o:K=l-J
goto p
q:O=N
goto r
s:U=L-T
goto t
u:W=V
goto v
w:s=Z-ab
goto x
y:o=int32(int64(s)+int64(int32(1)<<(uint(k-3)%32)))>>(uint(q)%32)
goto a
}
func Fn30850(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e int32
var b int64
if l0==0{return
}
if l1==0{return
}
c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(l1)+12)
Fn30730(m,c,d)
a=m.M
e=m.ExcPending
if e!=0{return
}
b=0
*_i64(a,uint32(l1)+16)=b
*_i64(a,uint32(l1)+8)=b
*_i64(a,uint32(l1))=b
return
}
func Fn30857(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,l,n,b,f,o,c,d,p,g,q,h,r,s,i,t int32
var u,v,e,j,w,x,y,z int32
k= *_i32(a,uint32(l0))
l=int32(*_u16(a,uint32(l0)+22))
n=int32(*_u16(a,uint32(l0)+20))
b=l1+20
f=Fn30795(m,k,l,n,b)
a=m.M
o=m.ExcPending
if o!=0{return 0
}
if f==0{c=l0+20
if c==0{}else{if b==0{}else{d=int32(*_u16(a,uint32(c)+2))
p=int32(*_u16(a,uint32(b)+2))
if d!=p{}else{g=int32(*_u16(a,uint32(c)))
q=int32(*_u16(a,uint32(b)))
if g!=q{}else{if c==b{}else{if d!=0{h=d<<3
if h!=0{r= *_i32(a,uint32(b)+4)
s= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,r,s,h)
}else{}
i=int32(*_u16(a,uint32(c)+2))
if i!=0{t= *_i32(a,uint32(b)+8)
u= *_i32(a,uint32(c)+8)
base.MemoryCopy(m,t,u,i)
}else{}
v=int32(*_u16(a,uint32(c)))
e=v
}else{e=g
}
if e==0{}else{j=e<<1
if j==0{}else{w= *_i32(a,uint32(b)+12)
x= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,w,x,j)
}
}
y= *_i32(a,uint32(c)+16)
z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=y&-2|z&1
}
}
}
}
}
}else{}
return f
}
func Fn30858(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,o,c,p,q,n,d,e,g,r,s,b,t,P,u int32
var v,Q,w,R,x,S,y,T,z,U,A,V,B,W,C,D int32
var E,f,F,X,G,Y,H int32
var Z,aa,ab,ac,I,J,h,i,j,K,L,N,O int64
if l1!=0{goto c
}
d:if l2!=0{goto e
}
f:return
c:k=l0+20
if k==0{goto a
}
if l1==0{goto a
}
l= *_i32(a,uint32(k)+4)
if l==0{goto a
}
o=int32(*_u16(a,uint32(k)+2))
if o==0{goto a
}
Z=int64(*_i32(a,uint32(l1)+12))
aa=int64(*_i32(a,uint32(l1)+8))
ab=int64(*_i32(a,uint32(l1)+4))
ac=int64(*_i32(a,uint32(l1)))
c=l
g:p=c+4
I=int64(*_i32(a,uint32(p)))
J=Z*I
h=63
i=32768
j=16
K=int64(*_i32(a,uint32(c)))
L=aa*K
*_i32(a,uint32(p))=base.I32_wrap_i64(int64(uint64(J+J>>(uint(h)%64)+i)>>(uint(j)%64)))+base.I32_wrap_i64(int64(uint64(L+L>>(uint(h)%64)+i)>>(uint(j)%64)))
N=I*ab
O=K*ac
*_i32(a,uint32(c))=base.I32_wrap_i64(int64(uint64(N+N>>(uint(h)%64)+i)>>(uint(j)%64)))+base.I32_wrap_i64(int64(uint64(O+O>>(uint(h)%64)+i)>>(uint(j)%64)))
q=c+8
if uint32(q)<uint32(l+o<<3){c=q
goto g
}
a:goto d
e:n=l0+20
d= *_i32(a,uint32(l2))
e= *_i32(a,uint32(l2)+4)
if n==0{goto b
}
g=int32(*_u16(a,uint32(n)+2))
if g==0{goto b
}
r=g&3
s= *_i32(a,uint32(n)+4)
if 4<=uint32(g){goto h
}
E=s
i:f=E
F=0
j:X= *_i32(a,uint32(f))
*_i32(a,uint32(f))=X+d
G=f+4
Y= *_i32(a,uint32(G))
*_i32(a,uint32(G))=Y+e
H=F+1
if H&65535!=r{f=f+8
F=H
goto j
}
b:goto f
h:b=s
t=0
k:P= *_i32(a,uint32(b))
*_i32(a,uint32(b))=P+d
u=4
v=b+u
Q= *_i32(a,uint32(v))
*_i32(a,uint32(v))=Q+e
w=b+8
R= *_i32(a,uint32(w))
*_i32(a,uint32(w))=R+d
x=b+12
S= *_i32(a,uint32(x))
*_i32(a,uint32(x))=S+e
y=b+16
T= *_i32(a,uint32(y))
*_i32(a,uint32(y))=T+d
z=b+20
U= *_i32(a,uint32(z))
*_i32(a,uint32(z))=U+e
A=b+24
V= *_i32(a,uint32(A))
*_i32(a,uint32(A))=V+d
B=b+28
W= *_i32(a,uint32(B))
*_i32(a,uint32(B))=W+e
C=b+32
D=t+u
if D&65535!=g&65532{b=C
t=D
goto k
}
if r==0{goto b
}
E=C
goto i
}
func Fn30866(m*base.Module,l0 int32){a:=m.M
var c,d,e,b,f,g int32
if l0!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0))
d= *_i32(a,uint32(c))
e= *_i32(a,uint32(l0)+4)
b= *_i32(a,uint32(e)+12)
if b!=0{goto c
}
d:Fn30730(m,d,l0)
a=m.M
g=m.ExcPending
if g!=0{goto e
}
goto b
c:m.T0[b].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f==0{goto d
}
e:return
}
func Fn30875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,f,e,g,c int32
var h int64
b= *_i32(a,uint32(l0)+24)
d=Fn30803(m,b,l2)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if d!=0{c=d
goto b
}
e=Fn30819(m,b,l3)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if e!=0{c=e
goto b
}
h= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l0)+176)=h
c=0
b:return c
a:return 0
}
func Fn30902(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b,c,d int32
if 0<=l1{a=l1+l2
b=0
if b<a{c=a
}else{c=b
}
return c&2147483584
}
d=0-(l2-l1)&-64
return d&(d>>31)
}
func Fn30917(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,c int32
d= *_i32(a,uint32(l0)+784)
if d==0{goto a
}
b:f= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l1))=f
c=0
c:return c
a:b=Fn30911(m,l0,0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
if b!=0{c=b
goto c
}
goto b
d:return 0
}
func Fn30922(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+100)
c= *_i32(a,uint32(l1)+8)
Fn30730(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
*_i32(a,uint32(l1)+8)=0
e= *_i32(a,uint32(l1)+4)
Fn30730(m,b,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l1)+4)=0
return
}
a:return
}
func Fn30935(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l1)+32)
m.T0[f].(func(*base.Module,int32))(m,e)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return 0
}
}
func Fn30988(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l0)+156)
*_i64(a,uint32(l1)+24)=b
c= *_i64(a,uint32(l0)+148)
*_i64(a,uint32(l1)+16)=c
d= *_i64(a,uint32(l0)+140)
*_i64(a,uint32(l1)+8)=d
e= *_i64(a,uint32(l0)+132)
*_i64(a,uint32(l1))=e
return 0
}
func Fn31043(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+8)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31044(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31045(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+20)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31047(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+24)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31048(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+28)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31049(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+32)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31050(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+36)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31051(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+40)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31052(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+44)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31054(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+52)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31056(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+60)
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31057(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+588)
f= *_i32(a,uint32(e)+64)
m.T0[f].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31060(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+592)
f= *_i32(a,uint32(e))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31061(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+592)
f= *_i32(a,uint32(e)+28)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31075(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+760)
c=0
*_u8(a,uint32(l1))=uint8(c)
if b==c{}else{d= *_i32(a,uint32(b)+1500)
if d==65535{}else{e=1
*_u8(a,uint32(l1))=uint8(e)
}
}
return 0
}
func Fn31107(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int64
b= *_i64(a,uint32(l0)+188)
*_i64(a,uint32(l1)+24)=b
c= *_i64(a,uint32(l0)+180)
*_i64(a,uint32(l1)+16)=c
d= *_i64(a,uint32(l0)+172)
*_i64(a,uint32(l1)+8)=d
e= *_i64(a,uint32(l0)+164)
*_i64(a,uint32(l1))=e
return 0
}
func Fn31109(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d int32
if l1!=0{b= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l1))=b
}else{}
if l2!=0{c= *_i32(a,uint32(l0)+156)
*_i32(a,uint32(l2))=c
}else{}
if l3!=0{d= *_i32(a,uint32(l0)+160)
*_i32(a,uint32(l3))=d
}else{}
return 0
}
func Fn31142(m*base.Module,l0 int32){a:=m.M
var g,h,c,i,d,b,j,e,f,k,l int32
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(g)+504)
c=h+108
i= *_i32(a,uint32(l0)+44)
if c==0{goto a
}
d= *_i32(a,uint32(c))
if d==0{goto a
}
b=d
b:j= *_i32(a,uint32(b)+8)
if i==j{goto c
}
e= *_i32(a,uint32(b)+4)
if e!=0{b=e
goto b
}
a:f=0
d:if f!=0{goto e
}
f:return
c:f=b
goto d
e:k= *_i32(a,uint32(l0)+44)
Fn30776(m,k)
a=m.M
l=m.ExcPending
if l==0{*_i32(a,uint32(l0)+44)=0
goto f
}
return
}
func Fn31161(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c,e int32
d= *_i32(a,uint32(l0))
b= *_i32(a,uint32(d)+132)
c=int32(*_u8(a,uint32(b)+104))
*_i32(a,uint32(l0)+16)=c
e=int32(*_u8(a,uint32(b)+105))
*_i32(a,uint32(l0)+20)=e-c+1
return 0
}
func Fn31227(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,c int32
b=8
*_i32(a,uint32(l1)+4)=b
d= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1))=int32(uint32((c^base.I32_rotr(c,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(c,b)
return 0
}
func Fn31231(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c int32
*_i32(a,uint32(l1)+4)=10
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d)+8)
c=8
*_i32(a,uint32(l1))=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(b,c)
return 0
}
func Fn31233(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,D,q,b,r,e,s,t,E,f,g,h,i,j,k,u int32
var v,c,l,w,n,o,p,x,y,z,A,B,C int32
d=0
D=m.G0
q=16
b=D-q
m.G0=b
*_i32(a,uint32(b)+12)=l1
r= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(r)+12)
s=8
t=int32(uint32((e^base.I32_rotr(e,q))&-16711936)>>(uint(s)%32))^base.I32_rotr(e,s)
if t==d{goto a
}
E= *_i32(a,uint32(b+12))
f=E+d
g=d
h=t
b:i=int32(uint32(g+h)>>1)
j=r+i*12
k= *_i32(a,uint32(j)+20)
u=16
v= -16711936
c=8
l= *_i32(a,uint32(j)+16)
w=int32(uint32((l^base.I32_rotr(l,u))&v)>>(uint(c)%32))^base.I32_rotr(l,c)
if uint32(w)<=uint32(f){goto c
}
n=i
o=g
d:if uint32(o)<uint32(n){g=o
h=n
goto b
}
B=0
e:C=B
f:m.G0=b+16
return C
a:C=0
goto f
g:p= *_i32(a,uint32(j)+24)
x=8
y=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(x)%32))^base.I32_rotr(p,x)
z=f-w
if uint32(y)<=uint32(z^-1){goto h
}
A=0
i:B=A
goto e
c:if uint32(f)<=uint32(int32(uint32((k^base.I32_rotr(k,u))&v)>>(uint(c)%32))^base.I32_rotr(k,c)){goto g
}
n=h
o=i+1
goto d
h:A=y+z
goto i
}
func Fn31238(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c int32
*_i32(a,uint32(l1)+4)=12
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d)+8)
c=8
*_i32(a,uint32(l1))=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(b,c)
return 0
}
func Fn31239(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,z,p,b,q,e,r,s,A,t,f,g,h,i,j,u int32
var v,c,k,l,n,o,w,x,y int32
d=0
z=m.G0
p=16
b=z-p
m.G0=b
*_i32(a,uint32(b)+12)=l1
q= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(q)+12)
r=8
s=int32(uint32((e^base.I32_rotr(e,p))&-16711936)>>(uint(r)%32))^base.I32_rotr(e,r)
if s==d{goto a
}
A= *_i32(a,uint32(b+12))
t=A+d
f=d
g=s
b:h=int32(uint32(f+g)>>1)
i=q+h*12
j= *_i32(a,uint32(i)+20)
u=16
v= -16711936
c=8
k= *_i32(a,uint32(i)+16)
if uint32(int32(uint32((k^base.I32_rotr(k,u))&v)>>(uint(c)%32))^base.I32_rotr(k,c))<=uint32(t){goto c
}
l=h
n=f
d:if uint32(n)<uint32(l){f=n
g=l
goto b
}
x=0
e:y=x
f:m.G0=b+16
return y
a:y=0
goto f
g:o= *_i32(a,uint32(i)+24)
w=8
x=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(o,w)
goto e
c:if uint32(t)<=uint32(int32(uint32((j^base.I32_rotr(j,u))&v)>>(uint(c)%32))^base.I32_rotr(j,c)){goto g
}
l=g
n=h+1
goto d
}
func Fn31244(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,c int32
*_i32(a,uint32(l1)+4)=13
d= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(d)+8)
c=8
*_i32(a,uint32(l1))=int32(uint32((b^base.I32_rotr(b,int32(16)))&-16711936)>>(uint(c)%32))^base.I32_rotr(b,c)
return 0
}
func Fn31246(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
b=0
*_i32(a,uint32(l0)+36)=b
c= *_i32(a,uint32(l0)+44)
if c==b{goto a
}
d= *_i32(a,uint32(l0)+40)
if d==0{goto a
}
Fn30730(m,c,d)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l0)+40)=0
a:return
b:return
}
func Fn31259(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d=Fn31298(m,l0,l1,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return f
}
func Fn31260(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+584)
g= *_i32(a,uint32(f)+8)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn31261(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+584)
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn31310(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+924)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+100)
d= *_i32(a,uint32(l0)+104)
Fn30820(m,d,b+12)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
Fn30730(m,c,b)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn31326(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+932)
if b!=0{goto a
}
b:return
a:c= *_i32(a,uint32(l0)+100)
d= *_i32(a,uint32(l0)+104)
Fn30820(m,d,b+8)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
Fn30730(m,c,b)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn31378(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int64
var c int32
b= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(l0)+24)=b
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+4)=c
Fn31379(m,l0,l1,0)
a=m.M
Fn31379(m,l0,l1,1)
a=m.M
return
}
func Fn31380(m*base.Module,l0 int32){a:=m.M
var d,e,c,b,f,g int32
d= *_i32(a,uint32(l0)+36)
e= *_i32(a,uint32(d))
c= *_i32(a,uint32(e)+100)
b= *_i32(a,uint32(l0)+40)
if b!=0{goto a
}
b:Fn30730(m,c,b)
a=m.M
g=m.ExcPending
if g!=0{goto c
}
return
a:Fn30742(m,b,c)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn31408(m*base.Module,l0 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+76)=b
*_i32(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+12)=1
*_i32(a,uint32(l0)+4)=b
return
}
func Fn31414(m*base.Module,l0 int32){a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+76)=b
*_i32(a,uint32(l0)+64)=b
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+40)=b
*_i32(a,uint32(l0)+28)=b
*_i64(a,uint32(l0)+12)=2
*_i32(a,uint32(l0)+4)=b
return
}
func Fn31431(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x int64
var z,A,i,b,j,c,d,e,f,k,l,n,o,g,p,q int32
var h,r,s,y,t,u,v,w int32
x=0
*_i64(a,uint32(l2)+8)=x
*_i64(a,uint32(l2))=x
z= *_i32(a,uint32(l1)+72)
A= *_i32(a,uint32(l0)+16)
if z==A{i=l1+108
b=0
if i==b{}else{if l2==0{}else{j=int32(*_u16(a,uint32(i)+2))
if j==0{t=b
u=b
v=b
w=b
}else{c= *_i32(a,uint32(i)+4)
d= *_i32(a,uint32(c)+4)
e= *_i32(a,uint32(c))
if j==1{t=d
u=e
v=d
w=e
}else{f=c+8
k=d
l=e
n=d
o=e
for{g= *_i32(a,uint32(f+4))
if n<g{p=g
}else{p=n
}
if g<k{q=g
}else{q=k
}
h= *_i32(a,uint32(f))
if o<h{r=h
}else{r=o
}
if h<l{s=h
}else{s=l
}
y=f+8
if uint32(y)<uint32(c+j<<3){f=y
k=q
l=s
n=p
o=r
continue
}
break
break
}
t=q
u=s
v=p
w=r
}
}
*_i32(a,uint32(l2)+8)=w
*_i32(a,uint32(l2))=u
*_i32(a,uint32(l2)+12)=v
*_i32(a,uint32(l2)+4)=t
}
}
}else{}
return
}
func Fn31466(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b int32
var d,e int64
c=Fn37990(m,l1,8572267)
a=m.M
if c!=0{b=12
}else{d= *_i64(a,uint32(l0)+76)
*_i64(a,uint32(l2)+8)=d
e= *_i64(a,uint32(l0)+68)
*_i64(a,uint32(l2))=e
b=0
}
return b
}
func Fn31518(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
var e,f int64
b= *_i32(a,uint32(l0)+8)
if b!=0{c= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+124)=d
e= *_i64(a,uint32(c)+8)
*_i64(a,uint32(b)+116)=e
f= *_i64(a,uint32(c))
*_i64(a,uint32(b)+108)=f
}else{}
return
}
func Fn31530(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+108)
Fn30730(m,b,c)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
*_i32(a,uint32(l0)+108)=0
e= *_i32(a,uint32(l0)+116)
Fn30730(m,b,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+116)=0
goto b
}
c:return
}
func Fn31554(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+376)
*_i32(a,uint32(l0)+16)=c
d= *_i32(a,uint32(b)+384)
*_i32(a,uint32(l0)+24)=d
e= *_i32(a,uint32(b)+380)
*_i32(a,uint32(l0)+20)=e-c
return 0
}
func Fn31556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=0
d= *_i32(a,uint32(l0)+16)
if uint32(l1)<uint32(d){b=c
}else{e= *_i32(a,uint32(l0)+20)
if uint32(e+d)<=uint32(l1){b=c
}else{f= *_i32(a,uint32(l0)+24)
g=int32(*_u16(a,uint32(f+l1<<1)))
b=g
}
}
return b
}
func Fn31560(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+488)
g= *_i32(a,uint32(f)+8)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn31561(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+488)
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn31567(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b= *_i32(a,uint32(l0)+12)
d=int32(*_u16(a,uint32(b)+22))
e=int32(*_u16(a,uint32(b)+58))
f= *_i32(a,uint32(b)+4)
if uint32(f)<uint32(l1+d+e){goto a
}
c=0
b:return c
a:g=Fn30733(m,b,l1,0)
a=m.M
h=m.ExcPending
if h==0{c=g
goto b
}
return 0
}
func Fn31608(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c int32
b=Fn14150(m,32)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
*_i32(a,uint32(l0)+12)=b
if b==0{return-2
}
c=0
*_i32(a,uint32(l0)+8)=c
*_i64(a,uint32(l0))=137438953472
return c
}
func Fn31612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,b,f,c,g,h,d int32
e= *_i32(a,uint32(l1))
b=Fn31610(m,l0,e)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
if b==0{goto b
}
d=b
c:return d
a:return 0
b:c=Fn31601(m,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
if c==0{goto d
}
Fn31597(m,l0)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
d=c
goto c
d:return 0
}
func Fn31648(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[272]))
if b==2{goto b
}
c=Fn35370(m,28246908)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31649(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246908)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[273]))
return g
a:return float64(0)
}
func Fn31650(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[272]))
if b==2{goto b
}
c=Fn35370(m,28246908)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31649(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246908)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[274]))
return g
a:return 0
}
func Fn31700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+36)
m.T0[f].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31706(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+44)
g=m.T0[f].(func(*base.Module,int32,float64,int32,int32)int32)(m,l0,l1,l2,l3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+156)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31713(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+156)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,3)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31714(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+156)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31715(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+156)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn31755(m*base.Module,l0 int32)float64{a:=m.M
var c,d,b float64
Fn31754(m,l0)
a=m.M
c= *_f64(a,uint32(l0)+32)
d= *_f64(a,uint32(l0)+16)
b=base.F64_sub(c,d)
return base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(b,float64(6.283185307179586))),float64(-6.283185307179586)),b)
}
func Fn31761(m*base.Module,l0 int32,l1 int32)float64{a:=m.M
var c,d,b float64
Fn31754(m,l1)
a=m.M
c= *_f64(a,uint32(l1)+32)
d= *_f64(a,uint32(l1)+16)
b=base.F64_sub(c,d)
return base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(b,float64(6.283185307179586))),float64(-6.283185307179586)),b)
}
func Fn31780(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+28)
m.T0[f].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31784(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[275]))
if b==2{goto b
}
c=Fn35370(m,28246972)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31785(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246972)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[276]))
return g
a:return float64(0)
}
func Fn31786(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[275]))
if b==2{goto b
}
c=Fn35370(m,28246972)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31785(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246972)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[277]))
return g
a:return 0
}
func Fn31815(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[278]))
if b==2{goto b
}
c=Fn35370(m,28246996)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31816(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246996)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[279]))
return g
a:return float64(0)
}
func Fn31817(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[278]))
if b==2{goto b
}
c=Fn35370(m,28246996)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn31816(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28246996)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[280]))
return g
a:return 0
}
func Fn31844(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_,_=b,d
*_i32(a,uint32(l0))=25837528
b=Fn35521(m,l0+48)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0))=25837944
d=Fn34397(m,l0+12)
a=m.M
e=m.ExcPending
if e==0{return l0
}
a:return 0
}
func Fn31845(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_,_=b,d
*_i32(a,uint32(l0))=25837528
b=Fn35521(m,l0+48)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0))=25837944
d=Fn34397(m,l0+12)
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
func Fn31875(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,b int32
if 2<=uint32(l2){*_i32(a,uint32(l3))=1
return l0
}
c= *_i32(a,uint32(l0)+84)
if l2!=0{b=int32(1)<<(uint(l1)%32)
}else{b=0
}
*_i32(a,uint32(l0)+84)=c&base.I32_rotl(int32(-2),l1)|b
return l0
}
func Fn31893(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l3)))
if 0<a{return l0+1860
}
if l2!=0{return l0+l1<<6+2040
}
return l0+l1<<6+2232
}
func Fn31904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var c,b,d,e,f,g int32
_=e
c= *_i32(a,uint32(l0))
b=Fn34278(m,64)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto c
}
b:Fn35252(m,c,b,l2,l3)
a=m.M
g=m.ExcPending
if g==0{return
}
a:return
c:e=Fn35514(m,b,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn31974(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+284)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn31976(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+292)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,l0,l1,l3)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn32009(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,b int32
_=d
*(*int32)(unsafe.Add(c,uint32(l0)))=25840696
a=3140
a:d=Fn35521(m,l0+a)
c=m.M
e=m.ExcPending
if e!=0{goto b
}
b=a+ -64
if b!= -60{a=b
goto a
}
return l0
b:return 0
}
func Fn32010(m*base.Module,l0 int32){b:=m.M
var a,d,e,c,f int32
_=d
*(*int32)(unsafe.Add(b,uint32(l0)))=25840696
a=3140
a:d=Fn35521(m,l0+a)
b=m.M
e=m.ExcPending
if e!=0{goto b
}
c=a+ -64
if c!= -60{a=c
goto a
}
Fn33742(m,l0)
b=m.M
f=m.ExcPending
if f==0{return
}
b:return
}
func Fn32024(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[281]))
if b==2{goto b
}
c=Fn35370(m,28247120)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32025(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247120)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[282]))
return g
a:return float64(0)
}
func Fn32026(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[281]))
if b==2{goto b
}
c=Fn35370(m,28247120)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32025(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247120)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[283]))
return g
a:return 0
}
func Fn32054(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,d,e,f int32
_=e
Fn32040(m,l0)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
*_i32(a,uint32(l0)+24)=3
b=Fn34278(m,64)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto c
}
b: *_i32(a,uint32(l0)+8)=b
return
a:return
c:e=Fn35514(m,b,l1)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
goto b
goto b
}
func Fn32060(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_=d,h
*_i32(a,uint32(l0))=25842204
b=Fn34415(m)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34402(m,l0+4,b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34415(m)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34402(m,l0+40,f)
a=m.M
i=m.ExcPending
if i==0{return l0
}
a:return 0
}
func Fn32087(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25842336
b=int32(*_u8(a,uint32(l0)+148))
if b!=0{goto a
}
b:Fn32069(m,l0+4)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return l0
a:c= *_i32(a,uint32(l0)+140)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
c:return 0
}
func Fn32129(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+56)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32133(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,f,g,c,h,d,i,j,e int32
b=0
f= *_i32(a,uint32(l3))
if f<=b{goto a
}
e=b
b:return e
a:g= *_i32(a,uint32(l0)+4)
if g!=0{goto c
}
c=1-l1
d:h=int32(*_i8(a,uint32(l0)+100))
if 0<h{goto e
}
d=l1
f:i=Fn31730(m,l0,d,l2,l3)
a=m.M
j=m.ExcPending
if j!=0{goto g
}
e=i
goto b
c:c=l1
goto d
e:d=c
goto f
g:return 0
}
func Fn32136(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[284]))
if b==2{goto b
}
c=Fn35370(m,28247132)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32137(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247132)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[285]))
return g
a:return float64(0)
}
func Fn32138(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[284]))
if b==2{goto b
}
c=Fn35370(m,28247132)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32137(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247132)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[286]))
return g
a:return 0
}
func Fn32163(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[287]))
if b==2{goto b
}
c=Fn35370(m,28247148)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32164(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247148)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[288]))
return g
a:return float64(0)
}
func Fn32165(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[287]))
if b==2{goto b
}
c=Fn35370(m,28247148)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32164(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247148)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[289]))
return g
a:return 0
}
func Fn32167(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,f,g,c int32
d=Fn31686(m,l0,2,l1)
a=m.M
e=m.ExcPending
if e!=0{return 0
}
b=0
f= *_i32(a,uint32(l1))
if f<=b{g= *_i32(a,uint32(d<<2)+uint32(_consts[290]))
c=g
}else{c=b
}
return c
}
func Fn32180(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[291]))
if b==2{goto b
}
c=Fn35370(m,28247160)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32181(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247160)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[292]))
return g
a:return float64(0)
}
func Fn32182(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[291]))
if b==2{goto b
}
c=Fn35370(m,28247160)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32181(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247160)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[293]))
return g
a:return 0
}
func Fn32193(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,e,f,g,h,c,i,d int32
b=l1*12+l2
e=Fn32190(m,b-11,l3)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn32190(m,b-12,l3)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
c=0
i= *_i32(a,uint32(l3))
if i<=c{goto b
}
d=c
c:return d
a:return 0
b:d=e-g
goto c
}
func Fn32201(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[294]))
if b==2{goto b
}
c=Fn35370(m,28247188)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32202(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247188)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[295]))
return g
a:return float64(0)
}
func Fn32203(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[294]))
if b==2{goto b
}
c=Fn35370(m,28247188)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32202(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28247188)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[296]))
return g
a:return 0
}
func Fn32208(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{var b,c,a,d,g,e,h,f int64
b=base.I64_extend_i32_s(l1)
c=354
a=b*11+3
d=30
if 0<=a{g=base.I64_div_s(a,d)
f=g
}else{e=1
h=base.I64_div_s(a+e,d)
f=h-e
}
return base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(l2),float64(29.5))),base.F64_convert_i64_s(b*c-c)),base.F64_convert_i64_s(f)))
}
func Fn32209(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var f,a,b,c,g,d,e int32
f=base.I32_rem_s(l2+1,int32(2))
a=f+29
if l2==11{b=30
c=11
g=base.I32_rem_s(l1*c+14,b)
if g<c{d=b
}else{d=a
}
e=d
}else{e=a
}
return e
}
func Fn32221(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+240)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32259(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_=f,h
b= *_i32(a,uint32(l0)+140)
if b!=0{goto b
}
c:f=Fn34827(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34827(m,l0+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return l0
b:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return 0
}
func Fn32293(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=25849780
c=int32(*_u16(a,uint32(l1)+8))
*_u16(a,uint32(l0)+8)=uint16(c)
d=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(l0)+10)=uint8(d)
*_i32(a,uint32(l1)+4)=0
return
}
func Fn32395(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b=0
*_u16(a,uint32(l0)+56)=uint16(b)
*_i32(a,uint32(l0)+44)=b
*_i64(a,uint32(l0)+36)=0
*_u8(a,uint32(l0)+4)=uint8(b)
*_i32(a,uint32(l0))=25855028
c=Fn32396(m,l0,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn32498(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return base.B2i32(g==0)
}
}
func Fn32503(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,d,c,e int32
b=l1
if uint32(b)<=999{d= -1
c=0
*_u8(a,uint32(l0)+4)=uint8(c)
*_u16(a,uint32(l0)+2)=uint16(d)
*_u16(a,uint32(l0))=uint16(b)
*_u8(a,uint32(l0)+8)=uint8(c)
return
}
e=1
*_u8(a,uint32(l0)+8)=uint8(e)
*_i32(a,uint32(l0))=65810
return
}
func Fn32544(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
_,_=c,e
b=int32(*_u8(a,uint32(l1)+148))
if b&1==0{goto a
}
e=Fn35508(m,l0,l1+16,3)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
return
a:c=Fn35514(m,l0,l1+144)
a=m.M
d=m.ExcPending
if d==0{return
}
b:return
}
func Fn32551(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b,c,d,e,f int32
_=e
if l2&512!=0{a=196
}else{a=68
}
if l2&256!=0{b=4
}else{b=a
}
c=768
if l2&c==c{d=132
}else{d=b
}
e=Fn35514(m,l0,l1+d)
f=m.ExcPending
if f!=0{return
}
return
}
func Fn32561(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+24)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32562(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+28)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32563(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+32)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32564(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+20)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32566(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+40)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32567(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+1324)
f= *_i32(a,uint32(e)+44)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0+1324)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32628(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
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
if g!=0{goto a
}
Fn33742(m,f)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn32662(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0+l2*20+l1<<2)+8))
if l2==5{b=a
}else{if a!=0{b=a
}else{d= *(*int32)(unsafe.Add(c,uint32(l0+l1<<2)+108))
b=d
}
}
return b
}
func Fn32680(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_,_,_=b,d,f
*_i32(a,uint32(l0))=25858952
b=Fn32393(m,l0+288)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32393(m,l0+128)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+4)
a=m.M
g=m.ExcPending
if g==0{return l0
}
a:return 0
}
func Fn32685(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
_,_,_=b,d,f
*_i32(a,uint32(l0))=25858952
b=Fn32393(m,l0+288)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn32393(m,l0+128)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+4)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,l0)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn32689(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=l1
c=l2
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=0
*_i32(a,uint32(l0)+12)= -1
*_u16(a,uint32(l0)+10)=uint16(c)
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0))=2
return
}
func Fn32690(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b=l1
c=l2
*_i32(a,uint32(l0)+24)=0
*_i64(a,uint32(l0)+16)=0
*_u16(a,uint32(l0)+14)=uint16(c)
*_u16(a,uint32(l0)+12)=uint16(b)
*_i32(a,uint32(l0)+8)= -1
*_i32(a,uint32(l0))=3
return
}
func Fn32694(m*base.Module,l0 int32){a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
c=1
*_u8(a,uint32(l0)+36)=uint8(c)
return
}
func Fn32772(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+80)
m.T0[f].(func(*base.Module,int32,int32,int32,int32))(m,l0,l1,l2,l3)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn32785(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,e,b,a,f int32
d=0
e=2000000000
if l1<e{b=l1
}else{b=e
}
if b<d{a=d
}else{a=b
}
*(*int32)(unsafe.Add(c,uint32(l0)+80))=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+84))
if a<f{*(*int32)(unsafe.Add(c,uint32(l0)+84))=a
}else{}
return
}
func Fn32786(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,e,b,a,f int32
d=0
e=127
if l1<e{b=l1
}else{b=e
}
if b<d{a=d
}else{a=b
}
*(*int32)(unsafe.Add(c,uint32(l0)+84))=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+80))
if f<a{*(*int32)(unsafe.Add(c,uint32(l0)+80))=a
}else{}
return
}
func Fn32787(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,e,b,a,f int32
d=0
e=2000000000
if l1<e{b=l1
}else{b=e
}
if b<d{a=d
}else{a=b
}
*(*int32)(unsafe.Add(c,uint32(l0)+88))=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+92))
if a<f{*(*int32)(unsafe.Add(c,uint32(l0)+92))=a
}else{}
return
}
func Fn32788(m*base.Module,l0 int32,l1 int32){c:=m.M
var d,e,b,a,f int32
d=0
e=127
if l1<e{b=l1
}else{b=e
}
if b<d{a=d
}else{a=b
}
*(*int32)(unsafe.Add(c,uint32(l0)+92))=a
f= *(*int32)(unsafe.Add(c,uint32(l0)+88))
if f<a{*(*int32)(unsafe.Add(c,uint32(l0)+88))=a
}else{}
return
}
func Fn32789(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var i,e,b,c,d,f,g,h,j,k int32
i= *_i32(a,uint32(l2))
if i<=0{goto a
}
b:return
a:e=l0+98
if l1==0{k=0
*_u16(a,uint32(e))=uint16(k)
goto b
}
b=e
c=l1
d=3
c:f=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b))=uint16(f)
if f==0{goto d
}
g=2
h=1
if uint32(h)<uint32(d){b=b+g
c=c+g
d=d-h
goto c
}
d:j=0
*_u16(a,uint32(l0)+104)=uint16(j)
return
}
func Fn32794(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:h=m.G0
m.G0=h+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+4)
m.T0[f].(func(*base.Module,int32))(m,l0)
a=m.M
g=m.ExcPending
if g==0{goto c
}
return
}
func Fn32795(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var e,f,b,g,c,d,h,i int32
_=h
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
h=Fn35518(m,l0,b,d,l1,0,l2)
a=m.M
i=m.ExcPending
if i!=0{return
}
return
}
func Fn32796(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var e,f,b,g,c,d,h,i int32
_=h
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
h=Fn35558(m,l0,b,d,l1,l2,l3)
a=m.M
i=m.ExcPending
if i!=0{return
}
return
}
func Fn32800(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn32813(m*base.Module,l0 int32)int32{a:=m.M
var b int32
b=0
*_i32(a,uint32(l0)+28)=b
*_u8(a,uint32(l0)+12)=uint8(b)
*_i32(a,uint32(l0)+8)=3
*_i32(a,uint32(l0)+4)=l0+16
*_i32(a,uint32(l0))=25862932
return l0
}
func Fn32832(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
*_i32(a,uint32(l0)+4)=25863196
*_i32(a,uint32(l0))=25863172
b=int32(*_u8(a,uint32(l0)+16))
if b!=0{goto a
}
b:Fn38023(m,l0)
a=m.M
return
a:c= *_i32(a,uint32(l0)+8)
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto b
}
return
}
func Fn32833(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25863196
b=l0-4
*_i32(a,uint32(b))=25863172
c=int32(*_u8(a,uint32(l0)+12))
if c!=0{goto a
}
b:return b
a:d= *_i32(a,uint32(l0)+4)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return 0
}
func Fn32834(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25863196
b=l0-4
*_i32(a,uint32(b))=25863172
c=int32(*_u8(a,uint32(l0)+12))
if c!=0{goto a
}
b:Fn38023(m,b)
a=m.M
return
a:d= *_i32(a,uint32(l0)+4)
Fn34280(m,d)
a=m.M
e=m.ExcPending
if e==0{goto b
}
return
}
func Fn32856(m*base.Module,l0 int32)int32{d:=m.M
var a,e,c,b int32
a=1
e=int32(*(*uint8)(unsafe.Add(d,uint32(l0)+4)))
if e!=a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l0)+68))
if c&64!=0{b=a
}else{b=int32(uint32(c&128)>>7)
}
}
return b
}
func Fn32886(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
b=int32(*_u8(a,uint32(l1)+76))
if b&1==0{goto b
}
a:d= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(l1)+68)=d|256
c:return
b:c=int32(*_u8(a,uint32(l1)+140))
if c&1==0{goto c
}
goto a
goto a
}
func Fn32890(m*base.Module,l0 int32,l1 int32){b:=m.M
var a,c int32
a= *(*int32)(unsafe.Add(b,uint32(l1)+68))
if a&192!=0{}else{c=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
if c==int32(uint32(a)>>5)&1{}else{*(*int32)(unsafe.Add(b,uint32(l1)+68))=a|256
}
}
return
}
func Fn32949(m*base.Module)int32{a:=m.M
var b,c,d,e int32
b= *(*int32)(unsafe.Add(a,_consts[297]))
if b!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[298]))=0
return 1
a:c=Fn35414(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
Fn33742(m,c)
a=m.M
e=m.ExcPending
if e==0{*(*int32)(unsafe.Add(a,_consts[297]))=0
goto b
}
c:return 0
}
func Fn32954(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[299]))
if b==2{goto b
}
c=Fn35370(m,28248156)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32955(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28248156)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[300]))
return g
a:return float64(0)
}
func Fn32956(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[299]))
if b==2{goto b
}
c=Fn35370(m,28248156)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn32955(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28248156)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[301]))
return g
a:return 0
}
func Fn32966(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d int32
if 64<=l4{goto c
}
b=Fn32967(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto d
}
b:return
c: *_i32(a,uint32(l5))=27
return
a:return
d:Fn33079(m,b,l1,l2,l3,l4+1,l5)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn32969(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var b,c,d int32
if 64<=l4{goto c
}
b=Fn32970(m,l0,l1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
if b!=0{goto d
}
b:return
c: *_i32(a,uint32(l5))=27
return
a:return
d:Fn33080(m,b,l1,l2,l3,l4+1,l5)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
goto b
goto b
}
func Fn33090(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,b,e,f int32
var c int64
var g float64
d= *_i32(a,uint32(l4))
if d<=0{goto a
}
b:return l2
a:c=int64(*_u32(a,uint32(l1)+24))
if uint64(c)<6{goto c
}
b=0
d:if b&1!=0{goto e
}
*_i32(a,uint32(l4))=1
goto b
c:b=base.I32_wrap_i64(int64(base.Ui64(int64(1099511693568))>>(uint(c<<3)%64)))
goto d
e:g= *_f64(a,uint32(l1)+8)
e=Fn33091(m,l0,l1,g,l2,l3,l4)
a=m.M
f=m.ExcPending
if f==0{return e
}
return 0
}
func Fn33096(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+12)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g^1
}
}
func Fn33160(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
_=d
*_i32(a,uint32(l0))=25875200
b= *_i32(a,uint32(l0)+52)
if b!=0{goto a
}
b:d=Fn34397(m,l0+16)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
return l0
a:Fn34825(m,b)
a=m.M
c=m.ExcPending
if c==0{*_i32(a,uint32(l0)+52)=0
goto b
}
c:return 0
}
func Fn33170(m*base.Module)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[302]))
if b!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[303]))=0
return 1
a:Fn34825(m,b)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[302]))=0
goto b
}
return 0
}
func Fn33176(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+20)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn33183(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,e,d,f,g,h,b int32
a=0
e= *(*int32)(unsafe.Add(c,uint32(l1)))
if a<e{b=a
goto a
}
d=Fn34278(m,152)
c=m.M
f=m.ExcPending
if f!=0{goto b
}
if d==0{b=a
goto a
}
g=Fn35403(m,d,0,1114111)
c=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn33193(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+20)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn33277(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
_,_=c,e
*_i32(a,uint32(l0))=25879640
Fn33276(m,l0)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
c=Fn35521(m,l0+196)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=Fn34397(m,l0+128)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
g=Fn32061(m,l0)
a=m.M
h=m.ExcPending
if h==0{return g
}
a:return 0
}
func Fn33298(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f int32
b=l1
*_u8(a,uint32(l0)+184)=uint8(b)
if b!=0{goto a
}
c= *_i32(a,uint32(l0)+164)
if c==0{goto a
}
d=Fn33366(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
*_i32(a,uint32(l0)+164)=0
a:return
b:return
}
func Fn33330(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,f,b,d,g,e int32
c= *_i32(a,uint32(l0)+72)
if c!=0{f= *_i32(a,uint32(c)+4)
b=f
}else{b=0
}
d= *_i32(a,uint32(l0)+76)
if d!=0{g= *_i32(a,uint32(d)+4)
e=g+b
}else{e=b
}
return e
}
func Fn33352(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f int32
_,_=c,e
b= *_i32(a,uint32(l3))
if b<=0{goto a
}
b:return
a:c=Fn35515(m,l0+96,l1,0)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
e=Fn35515(m,l0+160,l2,0)
a=m.M
f=m.ExcPending
if f==0{goto b
}
c:return
}
func Fn33353(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+92)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+136)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn33413(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d=Fn33958(m,l0+24,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn33416(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d=Fn33838(m,l0+24,a+12)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn33535(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,c,f,g,h,i,j,k,l,n,o,p,q,r,s,t int32
var u,v,w,x,b,d int32
e= *_i32(a,uint32(l1))
if 0<e{d=5
goto c
}
c=l0+1
f=int32(*_u8(a,uint32(l0)))
switch f-48{case 0:goto d
case 1:goto e
default:case 13:goto f
case 54:goto g
case 61:goto h
case 63:goto i
case 68:goto j
case 74:goto k
}
a:b= -1
b:if 0<=b{d=b
goto c
}
*_i32(a,uint32(l1))=1
d=5
c:return d
e:x=int32(*_u8(a,uint32(c)))
if x!=0{goto a
}
b=7
goto b
d:w=int32(*_u8(a,uint32(c)))
if w!=0{goto a
}
b=6
goto b
f:t=int32(*_u8(a,uint32(c)))
switch t-48{case 0:goto l
case 1:goto m
default:goto a
}
k:s=Fn37990(m,c,8698945)
a=m.M
if s!=0{goto a
}
b=0
goto b
j:p=int32(*_u8(a,uint32(c)))
if p!=119{goto a
}
q=int32(*_u8(a,uint32(l0)+2))
if q!=111{goto a
}
r=int32(*_u8(a,uint32(l0)+3))
if r!=0{goto a
}
b=2
goto b
i:k=Fn37990(m,c,8666875)
a=m.M
if k==0{goto n
}
l=int32(*_u8(a,uint32(c)))
if l!=110{goto a
}
n=int32(*_u8(a,uint32(l0)+2))
if n!=101{goto a
}
o=int32(*_u8(a,uint32(l0)+3))
if o!=0{goto a
}
b=1
goto b
h:j=Fn37990(m,c,8406301)
a=m.M
if j!=0{goto a
}
b=4
goto b
g:g=int32(*_u8(a,uint32(c)))
if g!=101{goto a
}
h=int32(*_u8(a,uint32(l0)+2))
if h!=119{goto a
}
i=int32(*_u8(a,uint32(l0)+3))
if i!=0{goto a
}
b=3
goto b
n:b=5
goto b
m:v=int32(*_u8(a,uint32(l0)+2))
if v!=0{goto a
}
b=7
goto b
l:u=int32(*_u8(a,uint32(l0)+2))
if u!=0{goto a
}
b=6
goto b
}
func Fn33536(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var d,c,a int32
d= *(*int32)(unsafe.Add(b,uint32(l1)))
if 0<d{a=5
}else{c=Fn33534(m,l0)
b=m.M
if 0<=c{a=c
}else{*(*int32)(unsafe.Add(b,uint32(l1)))=1
a=5
}
}
return a
}
func Fn33558(m*base.Module,l0 int32)float64{a:=m.M
var b,c,d,e,f int32
var g float64
b= *(*int32)(unsafe.Add(a,_consts[304]))
if b==2{goto b
}
c=Fn35370(m,28248492)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn33559(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28248492)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*float64)(unsafe.Add(a,_consts[305]))
return g
a:return float64(0)
}
func Fn33560(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[304]))
if b==2{goto b
}
c=Fn35370(m,28248492)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn33559(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28248492)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[306]))
return g
a:return 0
}
func Fn33646(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e int32
*_i32(a,uint32(l0))=25886168
Fn35368(m,28249012)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
b= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=d-1
e= *(*int32)(unsafe.Add(a,_consts[307]))
Fn37808(m,e)
a=m.M
return l0
}
func Fn33650(m*base.Module)int32{a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[308]))
if b!=0{goto a
}
b:d=0
*(*uint8)(unsafe.Add(a,_consts[309]))=uint8(d)
return 1
a:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[308]))=0
goto b
}
return 0
}
func Fn33655(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+8)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g^1
}
}
func Fn33657(m*base.Module)int32{a:=m.M
var b,c,d int32
b= *(*int32)(unsafe.Add(a,_consts[310]))
if b!=0{goto a
}
b:d=0
*(*uint8)(unsafe.Add(a,_consts[311]))=uint8(d)
return 1
a:Fn35245(m,b)
a=m.M
c=m.ExcPending
if c==0{*(*int32)(unsafe.Add(a,_consts[310]))=0
goto b
}
return 0
}
func Fn33660(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
if l0==l1{return 1
}
b=Fn15043(m,l1,25886384,25886424,0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if b!=0{e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(b)+4)
c=base.B2i32(e==f)
}else{c=0
}
return c
}
func Fn33684(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int64
var c int32
b=0
*_i64(a,uint32(l0)+8)=b
c=1
*_u8(a,uint32(l0)+4)=uint8(c)
*_i64(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+28)=l1
*_u8(a,uint32(l0)+24)=uint8(c)
*_i32(a,uint32(l0))=25886556
return l0
}
func Fn33702(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==25886724{goto a
}
if l0==0{goto a
}
b=int32(*_u8(a,uint32(l0)+29))
if b!=0{goto b
}
c:Fn33742(m,l0)
a=m.M
e=m.ExcPending
if e!=0{goto d
}
a:return
b:c= *_i32(a,uint32(l0))
Fn34280(m,c)
a=m.M
d=m.ExcPending
if d==0{goto c
}
d:return
}
func Fn33747(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g^1
}
}
func Fn33751(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0))=25887556
b=Fn35514(m,l0+4,l1)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
*_i32(a,uint32(l0)+72)=l3
*_i32(a,uint32(l0)+68)=l2
*_i32(a,uint32(l0))=25887608
return l0
}
func Fn33793(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
Fn35368(m,0)
a=m.M
b=m.ExcPending
if b!=0{return
}
*(*int32)(unsafe.Add(a,_consts[312]))=21916
if uint32(l0)<=38{*_i32(a,uint32(l0<<2)+uint32(_consts[313]))=l1
}else{}
c= *(*int32)(unsafe.Add(a,_consts[314]))
Fn37808(m,c)
a=m.M
return
}
func Fn33796(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,g,h,c int32
b=0
if l0==b{c=b
goto a
}
d= *_i32(a,uint32(l1))
if 0<d{c=b
goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+120)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
c=g
a:return c
b:return 0
}
func Fn33798(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,d,e,f,g,h,b int32
c= -1
if l0==0{b=c
goto a
}
d= *_i32(a,uint32(l2))
if 0<d{b=c
goto a
}
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+96)
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
h=m.ExcPending
if h!=0{goto b
}
b=g
a:return b
b:return 0
}
func Fn33816(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+48)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn33821(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,d,e,f,c int32
if l0==0{goto a
}
e=Fn32066(m,l0,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
c=e
c:return c
a:b=0
d= *_i32(a,uint32(l2))
if b<d{c=b
goto c
}
*_i32(a,uint32(l2))=1
return 0
b:return 0
}
func Fn33824(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+376)
f= *_i32(a,uint32(b)+24)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,b,1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn33829(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var a,d,e,f,b int32
if l1<=0{goto a
}
a=l1
b:d= *(*int32)(unsafe.Add(c,uint32(l0)+376))
e=Fn35276(m,d)
c=m.M
f=m.ExcPending
if f!=0{goto c
}
if e<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33830(m*base.Module,l0 int32,l1 int32,l2 int32){c:=m.M
var a,d,e,f,b int32
if l1<=0{goto a
}
a=l1
b:d= *(*int32)(unsafe.Add(c,uint32(l0)+376))
e=Fn35277(m,d)
c=m.M
f=m.ExcPending
if f!=0{goto c
}
if e<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33840(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33838(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33841(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33839(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33897(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b= *_i32(a,uint32(l0)+24)
c= *_i32(a,uint32(l0)+20)
d= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(l0)+12)
f= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0))
h= *_i32(a,uint32(l0)+4)
return base.B2i32(b|(c|(d|(e|(f|(g|h)))))==0)
}
func Fn33916(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l1))
if d<=0{goto a
}
b:c=0
c:return c
a:if l0!=0{goto d
}
b=1
e: *_i32(a,uint32(l1))=b
goto b
d:e= *_i32(a,uint32(l0)+4)
if e==657779934{c=l0
goto c
}
b=3
goto e
}
func Fn33919(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,o,h,p,q,r,s,t,d,u,v,w,x,y,z,A int32
var B,C,e,f,g,i,j,b,D,E,F,G,k int32
var l,n int64
c=0
o= *_i32(a,uint32(l0))
h=4
p= *_i32(a,uint32(o-h))
q= *_i32(a,uint32(p)+4)
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(r-h))
t= *_i32(a,uint32(s)+4)
if q!=t{b=c
goto a
}
d= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l1)+16)
if d!=u{b=c
goto a
}
v= *_i32(a,uint32(l0)+360)
w= *_i32(a,uint32(l1)+360)
if v!=w{b=c
goto a
}
x= *_i32(a,uint32(l0)+368)
y= *_i32(a,uint32(l1)+368)
if x!=y{b=c
goto a
}
z=int32(*_u8(a,uint32(l0)+372))
A=int32(*_u8(a,uint32(l1)+372))
if z!=A{b=c
goto a
}
if d<=0{b=1
goto a
}
B= *_i32(a,uint32(l1)+24)
C= *_i32(a,uint32(l0)+24)
e=C
f=B
g=d-1
b:l= *_i64(a,uint32(e))
n= *_i64(a,uint32(f))
i=base.B2i32(l==n)
if l!=n{b=i
goto a
}
j=8
if g!=0{e=e+j
f=f+j
g=g-1
goto b
}
b=i
a:if b!=0{goto c
}
k=c
d:return k
c:D= *_i32(a,uint32(l0)+380)
E= *_i32(a,uint32(l0)+376)
F= *_i32(a,uint32(l1)+380)
G= *_i32(a,uint32(l1)+376)
k=base.B2i32(D-E==F-G)
goto d
}
func Fn33924(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+384)
if d!=0{c=0
}else{e= *_i32(a,uint32(l0)+380)
b=e-2
*_i32(a,uint32(l0)+384)=b
*_i32(a,uint32(l0)+380)=b
c=1
}
return c
}
func Fn33936(m*base.Module,l0 int32)int32{a:=m.M
var d,e,b,c int32
d= *_i32(a,uint32(l0)+384)
if d!=0{c=0
}else{e= *_i32(a,uint32(l0)+380)
b=e-2
*_i32(a,uint32(l0)+400)=b
*_i32(a,uint32(l0)+380)=b
*_i32(a,uint32(l0)+384)=b
c=1
}
return c
}
func Fn33939(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33937(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33940(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33938(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33944(m*base.Module,l0 int32)int32{a:=m.M
var b,f,g,c,d,e int32
b=0
f= *_i32(a,uint32(l0)+384)
if f<b{g= *_i32(a,uint32(l0)+380)
c=1
d=g-c
*_i32(a,uint32(l0)+384)=d
*_i32(a,uint32(l0)+380)=d
e=c
}else{e=b
}
return e
}
func Fn33960(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33958(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33961(m*base.Module,l0 int32,l1 int32,l2 int32){var a,c,d,b int32
if l1<=0{goto a
}
a=l1
b:c=Fn33959(m,l0,l2)
d=m.ExcPending
if d!=0{goto c
}
if c<0{goto a
}
b=1
if b<a{a=a-b
goto b
}
a:return
c:return
}
func Fn33968(m*base.Module,l0 int32){var a,b,c,d,e,f,g int32
_,_,_=a,c,e
if l0!=0{goto b
}
c:return
b:a=Fn35521(m,l0+132)
b=m.ExcPending
if b!=0{goto a
}
c=Fn35521(m,l0+68)
d=m.ExcPending
if d!=0{goto a
}
e=Fn35521(m,l0+4)
f=m.ExcPending
if f!=0{goto a
}
Fn33742(m,l0)
g=m.ExcPending
if g==0{goto c
}
a:return
}
func Fn34002(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
_=d
*_i32(a,uint32(l0))=25890396
b=4
c=l0-b
*_i32(a,uint32(c))=25890348
d=Fn35521(m,l0+b)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn33742(m,c)
a=m.M
f=m.ExcPending
if f==0{return
}
a:return
}
func Fn34013(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
_=b
*_i32(a,uint32(l0)+8)=25890616
*_i32(a,uint32(l0)+4)=25890584
*_i32(a,uint32(l0))=25890520
b=Fn35521(m,l0+12)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return l0
}
func Fn34014(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
_=c
*_i32(a,uint32(l0)+4)=25890616
*_i32(a,uint32(l0))=25890584
b=l0-4
*_i32(a,uint32(b))=25890520
c=Fn35521(m,l0+8)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return b
}
func Fn34016(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=b
*_i32(a,uint32(l0)+8)=25890616
*_i32(a,uint32(l0)+4)=25890584
*_i32(a,uint32(l0))=25890520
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
func Fn34076(m*base.Module,l0 int32)int32{a:=m.M
var c,b,d,e,f,g,h int32
*_i32(a,uint32(l0))=25891384
c=int32(*_u8(a,uint32(l0)+80))
if c==0{goto a
}
b= *_i32(a,uint32(l0)+76)
if b==0{goto a
}
d=Fn33994(m,b)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
Fn33742(m,d)
a=m.M
f=m.ExcPending
if f!=0{goto b
}
a:g=Fn34167(m,l0)
a=m.M
h=m.ExcPending
if h==0{return g
}
b:return 0
}
func Fn34083(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_=f,h
b= *_i32(a,uint32(l0)+132)
if b!=0{goto b
}
c:f=Fn35521(m,l0+68)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+4)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
return l0
b:c= *_i32(a,uint32(b))
d= *_i32(a,uint32(c)+4)
m.T0[d].(func(*base.Module,int32))(m,b)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return 0
}
func Fn34159(m*base.Module,l0 int32)int32{a:=m.M
var b,d,c,e,f int32
b=Fn34278(m,80)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if b!=0{goto b
}
c:return b
a:return 0
b:c=Fn34168(m,b,l0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(c))=25894088
f= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(c)+76)=f
goto c
}
func Fn34163(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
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
if g!=0{goto a
}
Fn33742(m,f)
a=m.M
h=m.ExcPending
if h==0{return
}
a:return
}
func Fn34174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){b:=m.M
var f,a,g,h,c,d,e,i,j,k int32
_=j
f=m.G0
a=f+ -64
m.G0=a
g=2
*(*uint16)(unsafe.Add(b,uint32(a)+4))=uint16(g)
*(*int32)(unsafe.Add(b,uint32(a)))=26254004
if uint32(l3)<=65535{goto b
}
if 1114111<uint32(l3){goto c
}
h=int32(uint32(l3)>>10)-10304
*(*uint16)(unsafe.Add(b,uint32(a)+6))=uint16(h)
c=l3&1023| -9216
d=8
e=66
d: *(*uint16)(unsafe.Add(b,uint32(a+d)))=uint16(c)
*(*uint16)(unsafe.Add(b,uint32(a)+4))=uint16(e)
c:Fn34173(m,l0,l1,l2,a,l4)
b=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,a)
b=m.M
k=m.ExcPending
if k!=0{goto a
}
m.G0=a- -64
return
b:c=l3
d=6
e=34
goto d
a:return
}
func Fn34188(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
Fn33971(m,l0,l1,l2,a+12)
b=m.M
d=m.ExcPending
if d!=0{return
}
m.G0=a+16
return
}
func Fn34201(m*base.Module)int32{a:=m.M
var b,c,d,e,f,g int32
b= *(*int32)(unsafe.Add(a,_consts[315]))
if b==2{goto b
}
c=Fn35370(m,28249700)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c==0{goto b
}
Fn34202(m)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
Fn35371(m,28249700)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
b:g= *(*int32)(unsafe.Add(a,_consts[316]))
return g
a:return 0
}
func Fn34215(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g int32
_,_,_=b,d,f
*_i32(a,uint32(l0))=25894868
b=Fn34397(m,l0+76)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn34397(m,l0+40)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn34397(m,l0+4)
a=m.M
g=m.ExcPending
if g==0{return l0
}
a:return 0
}
func Fn34217(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,c int32
b=0
d= *_i32(a,uint32(l3))
if d<=b{if l2<=0{*_i32(a,uint32(l3))=15
}else{*_i32(a,uint32(l1))=0
}
c=1
}else{c=b
}
return c
}
func Fn34224(m*base.Module,l0 int32,l1 int32,l2 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=0
d= *(*int32)(unsafe.Add(b,uint32(l0)+4))
e=Fn34270(m,d,l1,l2,a+12)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn34226(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c int32
*_i64(a,uint32(l0)+12)=0
*_i32(a,uint32(l0)+4)=l1
b=0
*_u8(a,uint32(l0)+20)=uint8(b)
*_i32(a,uint32(l0))=25895356
if b<l2{c=l2
}else{c=b
}
*_i32(a,uint32(l0)+8)=c
return l0
}
func Fn34241(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,e,f,b,c,g int32
d= *_i32(a,uint32(l0)+8)
e= *_i32(a,uint32(d))
f= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(f+l1<<3))
c=b>>31
g=int32(*_u8(a,uint32(e+(b^c-c)+l2+1)))
return g
}
func Fn34247(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,r,i,s,t,u,v,w,x,y,j,z,A,B,C,D int32
var E,F,b,k,G,H,l,d,e,f,n,o,p,g,q,h int32
if l0==l1{goto c
}
c=0
if l0==l1{goto d
}
r= *_i32(a,uint32(l0))
i=4
s= *_i32(a,uint32(r-i))
t= *_i32(a,uint32(s)+4)
u= *_i32(a,uint32(l1))
v= *_i32(a,uint32(u-i))
w= *_i32(a,uint32(v)+4)
if t!=w{b=c
goto a
}
x= *_i32(a,uint32(l0)+4)
y= *_i32(a,uint32(l1)+4)
if x!=y{b=c
goto a
}
j=int32(*_u8(a,uint32(l0)+12))
z=int32(*_u8(a,uint32(l1)+12))
if j!=z{b=c
goto a
}
if j!=0{goto e
}
f:C= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l1)+20)
if C!=D{b=c
goto a
}
E= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(l1)+24)
b=base.B2i32(E==F)
a:k=b
g:if k==0{goto h
}
G= *_i32(a,uint32(l0)+28)
H= *_i32(a,uint32(l1)+28)
l= *_i32(a,uint32(l0)+20)
d=0
if l==d{h=d
goto b
}
e=G
f=H
n=l
i:o=int32(*_u8(a,uint32(e)))
p=int32(*_u8(a,uint32(f)))
if o==p{goto j
}
h=o-p
b:return base.B2i32(h==0)
c:return 1
d:k=1
goto g
e:A= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l1)+16)
if A!=B{b=c
goto a
}
goto f
h:return 0
j:g=1
q=n-g
if q!=0{e=e+g
f=f+g
n=q
goto i
}
h=d
goto b
}
func Fn34272(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
c=0
if c<l1{a=l1
}else{a=c
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+52))
if a<d{*(*int32)(unsafe.Add(b,uint32(l0)+52))=a
e= *(*int32)(unsafe.Add(b,uint32(l0)))
f=0
*(*uint8)(unsafe.Add(b,uint32(e+a)))=uint8(f)
}else{}
return l0
}
func Fn34289(m*base.Module,l0 int32)int32{var c,a,b,d int32
c=Fn37997(m,l0)
a=c+1
b=Fn34278(m,a)
d=m.ExcPending
if d!=0{return 0
}
if b==0{}else{if a==0{}else{base.MemoryCopy(m,b,l0,a)
}
}
return b
}
func Fn34306(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+40)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34312(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+44)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34320(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+20)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34325(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0)+116)
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+56)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn34359(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,d,e,b int32
c= *_i32(a,uint32(l3))
if c<=0{goto a
}
b:d=Fn34415(m)
a=m.M
e=m.ExcPending
if e!=0{goto c
}
b=d
d:return b
a:switch l2{case 0:goto e
case 1:b=l0
goto d
default:}
*_i32(a,uint32(l3))=1
goto b
e:return l1
c:return 0
}
func Fn34395(m*base.Module,l0 int32){a:=m.M
var c,b,d,e,f,g,h int32
c=int32(*_u8(a,uint32(l0)))
if c==2{goto b
}
c:return
b:b= *_i32(a,uint32(l0)+24)
if b!=0{goto d
}
e:goto c
d:d= *_i32(a,uint32(b)+8)
Fn33742(m,d)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f= *_i32(a,uint32(b)+4)
Fn33742(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
Fn33742(m,b)
a=m.M
h=m.ExcPending
if h==0{goto e
}
a:return
}
func Fn34423(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
switch b{case 0:a=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return a
b:a=l0+14
goto a
c:return l0+23
}
func Fn34424(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
switch b{case 0:a=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return a
b:a=l0+5
goto a
c:return l0+5
}
func Fn34425(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
switch b{case 0:a=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
a:return a
b:a=l0+9
goto a
c:return l0+17
}
func Fn34475(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b=0
*_i32(a,uint32(l0)+92)=b
*_i32(a,uint32(l0)+80)=b
*_i32(a,uint32(l0)+95)=b
c=int32(*_u16(a,uint32(l0)+12))
if c&1!=0{d=2
}else{d=c&30
}
*_u16(a,uint32(l0)+12)=uint16(d)
return
}
func Fn34538(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d int32
_=c
b= *_i32(a,uint32(l3))
if b<=0{goto a
}
b:return l2
a:if l1==l2{*_i32(a,uint32(l3))=1
goto b
}
c=Fn35527(m,l2,l1)
a=m.M
d=m.ExcPending
if d==0{return l2
}
return 0
}
func Fn34640(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
*_i32(a,uint32(l0))=25985324
b= *_i32(a,uint32(l0)+4)
if b!=0{goto a
}
b: *_i32(a,uint32(l0)+4)=0
return l0
a:c=Fn35414(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
Fn33742(m,c)
a=m.M
e=m.ExcPending
if e==0{goto b
}
c:return 0
}
func Fn34641(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f int32
*_i32(a,uint32(l0))=25985324
b= *_i32(a,uint32(l0)+4)
if b!=0{goto b
}
c: *_i32(a,uint32(l0)+4)=0
Fn33742(m,l0)
a=m.M
f=m.ExcPending
if f!=0{goto a
}
return
b:c=Fn35414(m,b)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
Fn33742(m,c)
a=m.M
e=m.ExcPending
if e==0{goto c
}
a:return
}
func Fn34744(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+16)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34767(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var a,e,c,f,g,h,b int32
_=g
a=0
if l1==a{b=a
goto a
}
e= *(*int32)(unsafe.Add(d,uint32(l2)))
if 0<e{b=a
goto a
}
c=Fn34278(m,68)
d=m.M
f=m.ExcPending
if f!=0{goto b
}
if c==0{b=a
goto a
}
g=Fn34740(m,c,l1)
d=m.M
h=m.ExcPending
if h!=0{goto b
}
b=c
a:return b
b:return 0
}
func Fn34770(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(e)+12)
m.T0[f].(func(*base.Module,int32,int32))(m,l1,l0)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn34772(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
_,_,_=b,d,f
*_i32(a,uint32(l0))=25987840
b=Fn35521(m,l0+200)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+136)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+72)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34741(m,l0)
a=m.M
i=m.ExcPending
if i==0{return h
}
a:return 0
}
func Fn34806(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c= *_i32(a,uint32(l1))
if c<=0{goto a
}
b=0
b:return b
a:d= *_i32(a,uint32(l0)+108)
e= *_i32(a,uint32(d)+72)
f= *_i32(a,uint32(l0)+112)
if e==f{g= *_i32(a,uint32(l0)+120)
b=g
goto b
}
*_i32(a,uint32(l1))=25
return 0
}
func Fn34881(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(l0)+4)
m.T0[f].(func(*base.Module,int32,int32))(m,e,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return 1
}
}
func Fn34897(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+52)
g=m.T0[f].(func(*base.Module,int32)int32)(m,l0)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+60)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+68)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn34956(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,p,f,q,r,s,t,u,v,w,g,x,y,z,A,B int32
var C,D,b,h,i,E,j,d,e,F,G,k,l,n,o int32
if l0==l1{goto c
}
c=0
if l0==l1{goto d
}
p= *_i32(a,uint32(l0))
f=4
q= *_i32(a,uint32(p-f))
r= *_i32(a,uint32(q)+4)
s= *_i32(a,uint32(l1))
t= *_i32(a,uint32(s-f))
u= *_i32(a,uint32(t)+4)
if r!=u{b=c
goto a
}
v= *_i32(a,uint32(l0)+4)
w= *_i32(a,uint32(l1)+4)
if v!=w{b=c
goto a
}
g=int32(*_u8(a,uint32(l0)+12))
x=int32(*_u8(a,uint32(l1)+12))
if g!=x{b=c
goto a
}
if g!=0{goto e
}
f:A= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l1)+20)
if A!=B{b=c
goto a
}
C= *_i32(a,uint32(l0)+24)
D= *_i32(a,uint32(l1)+24)
b=base.B2i32(C==D)
a:h=b
g:if h==0{goto h
}
i= *_i32(a,uint32(l0)+28)
E= *_i32(a,uint32(l1)+28)
j= *_i32(a,uint32(l0)+20)
if 0<j{goto i
}
b:o=0
j:return base.B2i32(o==0)
c:return 1
d:h=1
goto g
e:y= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l1)+16)
if y!=z{b=c
goto a
}
goto f
h:return 0
i:d=i
e=E
k:F=int32(*_u16(a,uint32(d)))
G=int32(*_u16(a,uint32(e)))
k=F-G
if k!=0{o=k
goto j
}
l=2
n=d+l
if uint32(n)<uint32(i+j<<1){d=n
e=e+l
goto k
}
goto b
goto b
}
func Fn34977(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,c int32
b= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+8)=b
d= *_i32(a,uint32(l0)+16)
if b<d{e= *_i32(a,uint32(l0)+20)
f=int32(*_u16(a,uint32(e+b<<1)))
c=f
}else{c=65535
}
return c
}
func Fn34997(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d,e,b int32
*_i64(a,uint32(l0)+8)=0
c= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+20)=c
d=0
if d<l2{e=l2
}else{e=d
}
if c!=0{b=e
}else{b=0
}
*_i32(a,uint32(l0)+16)=b
*_i32(a,uint32(l0)+4)=b
return
}
func Fn34998(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,e,f,c,g,h,i,j,k int32
_,_=h,j
d=m.G0
b=d+ -64
m.G0=b
e= *_i32(a,uint32(l0)+20)
f= *_i32(a,uint32(l0)+4)
c=Fn35508(m,b,e,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35529(m,l1,c)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,c)
a=m.M
k=m.ExcPending
if k==0{m.G0=b- -64
return
}
a:return
}
func Fn35032(m*base.Module,l0 int32){a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b=int32(*_u8(a,uint32(l0)+17))
if b==0{goto a
}
Fn35368(m,28251048)
a=m.M
c=m.ExcPending
if c!=0{goto b
}
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d+1
e= *(*int32)(unsafe.Add(a,_consts[317]))
Fn37808(m,e)
a=m.M
a:return
b:return
}
func Fn35038(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ae,r,K,h,s,e,i,t,u,v,af,w,x,j,y,z int32
var A,B,C,ag,D,E,F,k,G,l,n,o,p,f,g,b int32
var L,N,H,O,I,ah,J,P,Q,R,S,T,U,c,V,d int32
var ai,W,aj,X,ak,Y,al,Z,am,aa,an,ab,ao,ac,ap,q int32
var ad int32
ae= *_i32(a,uint32(l4))
if ae<=0{goto e
}
f:return
e:r= *_i32(a,uint32(l0)+4)
K=l0+16
h= *_i32(a,uint32(l0)+20)
s=l0+24
e= *_i32(a,uint32(K))
if s==0{goto c
}
i= *_i32(a,uint32(s))
if i==0{goto c
}
if l2<=0{goto g
}
if uint32(e)<uint32(h){goto h
}
l=l1
n=e
o=l2
p=i
b: *_i32(a,uint32(s))=p
f=l
g=n
b=o
a: *_i32(a,uint32(K))=g
if 0<b{goto i
}
j:goto f
h:z=l1
A=l2
B=e
C=i
k:ag=int32(*_u8(a,uint32(z)))
*_u8(a,uint32(B))=uint8(ag)
*_i32(a,uint32(C))=l3
D=1
E=A-D
F=C+4
k=B+D
G=z+D
if uint32(A)<2{l=G
n=k
o=E
p=F
goto b
}
if uint32(k)<uint32(h){z=G
A=E
B=k
C=F
goto k
}
l=G
n=k
o=E
p=F
goto b
c:if l2<=0{goto l
}
if uint32(h)<=uint32(e){goto m
}
t=l1
u=l2
v=e
n:af=int32(*_u8(a,uint32(t)))
*_u8(a,uint32(v))=uint8(af)
w=1
x=u-w
j=v+w
y=t+w
if uint32(u)<2{f=y
g=j
b=x
goto a
}
if uint32(j)<uint32(h){t=y
u=x
v=j
goto n
}
f=y
g=j
b=x
goto a
g:l=l1
n=e
o=l2
p=i
goto b
l:f=l1
g=e
b=l2
goto a
m:f=l1
g=e
b=l2
goto a
i:if r==0{goto d
}
*_u8(a,uint32(r)+63)=uint8(b)
L=r+76
N=b&7
if N==0{goto o
}
H=f
O=N
I=L
p:ah=int32(*_u8(a,uint32(H)))
*_u8(a,uint32(I))=uint8(ah)
J=1
P=I+J
Q=H+J
R=O-J
if R!=0{H=Q
O=R
I=P
goto p
}
S=Q
T=P
U=b& -8
q:if uint32(b)<8{goto d
}
c=S
V=U+8
d=T
r:ai=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(ai)
W=1
aj=int32(*_u8(a,uint32(c+W)))
*_u8(a,uint32(d+W))=uint8(aj)
X=2
ak=int32(*_u8(a,uint32(c+X)))
*_u8(a,uint32(d+X))=uint8(ak)
Y=3
al=int32(*_u8(a,uint32(c+Y)))
*_u8(a,uint32(d+Y))=uint8(al)
Z=4
am=int32(*_u8(a,uint32(c+Z)))
*_u8(a,uint32(d+Z))=uint8(am)
aa=5
an=int32(*_u8(a,uint32(c+aa)))
*_u8(a,uint32(d+aa))=uint8(an)
ab=6
ao=int32(*_u8(a,uint32(c+ab)))
*_u8(a,uint32(d+ab))=uint8(ao)
ac=7
ap=int32(*_u8(a,uint32(c+ac)))
*_u8(a,uint32(d+ac))=uint8(ap)
q=8
ad=V-q
if q<ad{c=c+q
V=ad
d=d+q
goto r
}
d: *_i32(a,uint32(l4))=15
goto j
o:S=f
T=L
U=b
goto q
}
func Fn35134(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b= *_i32(a,uint32(l0)+8)
if b!=0{goto c
}
d:return
c:c= *_i32(a,uint32(b))
Fn35002(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
e=int32(*_u8(a,uint32(l0)+34))
if e==0{goto e
}
b: *_i32(a,uint32(l0)+8)=0
goto d
a:return
e:f= *_i32(a,uint32(l0)+8)
Fn34280(m,f)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
goto b
goto b
}
func Fn35151(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
if uint32(b)<uint32(c){*_i32(a,uint32(l0)+8)=b+1
d=int32(*_u8(a,uint32(b)))
return d
}
*_i32(a,uint32(l1))=8
return 65535
}
func Fn35152(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,e,0,255)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn35156(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l1))
f= *_i32(a,uint32(l1)+8)
m.T0[f].(func(*base.Module,int32,int32,int32))(m,e,0,127)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn35173(m*base.Module,l0 int32)int32{a:=m.M
var b,e,c,f,d int32
b= *_i32(a,uint32(l0)+24)
e=int32(*_u8(a,uint32(l0)+28))
if e&16!=0{goto b
}
a:f= *_i32(a,uint32(b)+12)
d=f+4
c:return d
b:c= *_i32(a,uint32(b)+216)
if c!=0{d=c
goto c
}
goto a
goto a
}
func Fn35294(m*base.Module,l0 int32)int32{c:=m.M
var a,f,d,b,e int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
f= *(*int32)(unsafe.Add(c,uint32(l0)+4))
d=Fn37982(m,a,64,f)
c=m.M
if d!=0{b=d-a
}else{b= -1
}
if b!= -1{e=b+a
}else{e=0
}
return e
}
func Fn35366(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e))
m.T0[f].(func(*base.Module))(m)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn35371(m*base.Module,l0 int32){a:=m.M
var b,ag,s,n,D,E,ah,ai,aj,F,G,H,I,t,J,u int32
var v,K,h,L,c,w,ak,al,d,x,N,e,O,P,Q,y int32
var R,o,S,f,p,z,A,T,am,U,q,B,i,V,W,j int32
var C,r,X,k,Y,Z,aa,ab,ac,l,ad,an,ae,g,af int32
b= *(*int32)(unsafe.Add(a,_consts[318]))
Fn35364(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto g
}
*_i32(a,uint32(l0))=2
s=0
n= *_i32(a,uint32(b))
D=n&128
E=n&15
if E==s{u=s
v=s
goto a
}
ah=28255056
ai= *(*int32)(unsafe.Add(a,_consts[319]))
if ai!=ah{goto h
}
i:aj= *(*int32)(unsafe.Add(a,_consts[320]))
F= *_i32(a,uint32(b)+4)
if aj!=F&1073741823{goto b
}
if n&3!=1{goto c
}
G= *_i32(a,uint32(b)+20)
if G==0{goto c
}
*_i32(a,uint32(b)+20)=G-1
j:c= *(*int32)(unsafe.Add(a,_consts[321]))
w=0
ak= *_i32(a,uint32(c))
if ak==w{goto k
}
an= *_i32(a,uint32(c)+12)
if an==0{goto d
}
ae=c+8
l:g= *_i32(a,uint32(ae))
if g==g{goto m
}
af=g
n: *_i32(a,uint32(ae))=af
if g!=g{goto l
}
d:return
g:return
b:goto j
a:K=b+4
o:h= *_i32(a,uint32(K))
if h==h{goto p
}
L=h
q: *_i32(a,uint32(K))=L
if h!=h{goto o
}
if E==0{goto e
}
if D==0{goto e
}
*_i32(a,uint32(v)+80)=0
e:goto b
h:Fn37797(m)
a=m.M
goto i
c:if D!=0{goto r
}
s:H=F<<1&(n<<29)>>31&2147483647
I= *_i32(a,uint32(b)+12)
t= *_i32(a,uint32(b)+16)
*_i32(a,uint32(I))=t
J=28255056
if t==28255128{u=H
v=J
goto a
}
*_i32(a,uint32(t-4))=I
u=H
v=J
goto a
r: *(*int32)(unsafe.Add(a,_consts[322]))=b+16
goto s
p:L=u
goto q
k:al=m.G0
d=al-16
m.G0=d
x= *_i32(a,uint32(c)+32)
if x!=0{goto t
}
N=1
u: *_i32(a,uint32(c)+32)=N
*_i32(a,uint32(d)+12)=0
e=c+32
if x!=0{goto v
}
w:o= *_i32(a,uint32(c)+20)
S=0
if o==S{j=o
C=base.B2i32(o!=S)
r=w
goto f
}
f=o
p=w
z= -1
x:A= *_i32(a,uint32(f)+8)
if A!=0{goto y
}
T=1
z: *_i32(a,uint32(f)+8)=T
if A!=0{goto A
}
if p!=0{goto B
}
U=f
C:q=U
B=z-1
D:i= *_i32(a,uint32(f))
V=0
W=base.B2i32(i!=V)
if B==V{j=i
C=W
r=q
goto f
}
if i!=0{f=i
p=q
z=B
goto x
}
j=i
C=W
r=q
f:if C!=0{goto E
}
*_i32(a,uint32(c)+4)=0
F: *_i32(a,uint32(c)+20)=j
G:k= *_i32(a,uint32(e))
if k!=k{goto H
}
Y=0
I: *_i32(a,uint32(e))=Y
if k!=k{goto G
}
Z= *_i32(a,uint32(d)+12)
if Z!=0{goto J
}
K:if r==0{goto L
}
ac=r+12
M:l= *_i32(a,uint32(ac))
if l!=l{goto N
}
ad=0
O: *_i32(a,uint32(ac))=ad
if l!=l{goto M
}
L:m.G0=d+16
goto d
t:N=x
goto u
v:O= *_i32(a,uint32(e))
if O==1{goto P
}
P=O
Q: *_i32(a,uint32(e))=P
R:Q=2
Fn37801(m,e,Q)
a=m.M
y= *_i32(a,uint32(e))
if y!=0{goto S
}
R=Q
T: *_i32(a,uint32(e))=R
if y!=0{goto R
}
goto w
P:P=2
goto Q
S:R=y
goto T
y:T=A
goto z
A: *_i32(a,uint32(f)+16)=d+12
am= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=am+1
q=p
B=z
goto D
B:U=p
goto C
E:X= *_i32(a,uint32(j)+4)
if X!=0{goto U
}
V: *_i32(a,uint32(j)+4)=0
goto F
U: *_i32(a,uint32(X))=0
goto V
H:Y=k
goto I
J:aa=Z
W:Fn37801(m,d+12,aa)
a=m.M
ab= *_i32(a,uint32(d)+12)
if ab!=0{aa=ab
goto W
}
goto K
N:ad=l
goto O
m:af=g+1
goto n
}
func Fn35388(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,b,f,g,h,i,j int32
c=m.G0
d=m.G4
if c-d<65536{base.Wasm_trap_unreachable()
for{}
}else{e=m.G0
m.G0=e-32
b= *_i32(a,uint32(l0))
f= *_i32(a,uint32(b))
g= *_i32(a,uint32(f)+12)
h=m.T0[g].(func(*base.Module,int32)int32)(m,b)
a=m.M
i=m.ExcPending
if i!=0{return 0
}
j=m.G0
m.G0=j+32
return h
}
}
func Fn35393(m*base.Module,l0 int32){a:=m.M
var b,s,t,u,e,d,i,j,v,w,x,k,l,n,o,f int32
var p,g,h,q,c,r int32
b= *(*int32)(unsafe.Add(a,_consts[323]))
Fn35364(m,b)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
t= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=t-1
Fn35394(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
e=0
d= *_i32(a,uint32(b))
i=d&128
j=d&15
if j==e{g=e
h=e
goto a
}
v=28255056
w= *(*int32)(unsafe.Add(a,_consts[319]))
if w!=v{goto f
}
g:x= *(*int32)(unsafe.Add(a,_consts[320]))
k= *_i32(a,uint32(b)+4)
if x!=k&1073741823{goto c
}
if d&3!=1{goto d
}
l= *_i32(a,uint32(b)+20)
if l==0{goto d
}
*_i32(a,uint32(b)+20)=l-1
h:return
b:return
c:goto h
a:q=b+4
i:c= *_i32(a,uint32(q))
if c==c{goto j
}
r=c
k: *_i32(a,uint32(q))=r
if c!=c{goto i
}
if j==0{goto e
}
if i==0{goto e
}
*_i32(a,uint32(h)+80)=0
e:goto c
f:Fn37797(m)
a=m.M
goto g
d:if i!=0{goto l
}
m:n=k<<1&(d<<29)>>31&2147483647
o= *_i32(a,uint32(b)+12)
f= *_i32(a,uint32(b)+16)
*_i32(a,uint32(o))=f
p=28255056
if f==28255128{g=n
h=p
goto a
}
*_i32(a,uint32(f-4))=o
g=n
h=p
goto a
l: *(*int32)(unsafe.Add(a,_consts[322]))=b+16
goto m
j:r=g
goto k
}
func Fn35460(m*base.Module,l0 int32)int32{a:=m.M
var f,g,h,b,i,c,d,e int32
f= *_i32(a,uint32(l0)+12)
if f!=0{e=0
}else{g= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(g)+4)
b= *_i32(a,uint32(l0))
i= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{d=i
}else{d=c>>5
}
e=base.B2i32(h==d)
}
return e
}
func Fn35569(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,f,c,d,e,g,h int32
b= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(b)+8)
c=int32(*_i16(a,uint32(b)+4))
if c<0{d=f
}else{d=c>>5
}
e=0
g=Fn35509(m,b,d+l1,-1,1,e,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
return g
}
func Fn35583(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,e,f,b int32
if uint32(l1)<=75{goto a
}
b=0
b:return b
a:a=l1*12
d= *(*int32)(unsafe.Add(c,uint32(a)+uint32(_consts[324])))
e=m.T0[d].(func(*base.Module,int32,int32,int32)int32)(m,a+26254256,l0,l1)
c=m.M
f=m.ExcPending
if f==0{b=e
goto b
}
return 0
}
func Fn35669(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,e,f,c int32
b=0
if l1==b{goto a
}
d= *_i32(a,uint32(l1))
if d<=0{goto b
}
c=b
c:return c
a:return 0
b:if l0!=0{e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(e))
c=f
goto c
}
*_i32(a,uint32(l1))=1
return 0
}
func Fn35680(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c,d int32
_=c
if l0!=0{goto a
}
b= *_i32(a,uint32(l2))
if!(0<b){*_i32(a,uint32(l2))=1
return
}
a:c=Fn35657(m,l0,0,l1,2,l2)
a=m.M
d=m.ExcPending
if d==0{return
}
return
}
func Fn35737(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,d int32
var b int64
c= *_i32(a,uint32(l2))
if c<=0{goto a
}
b:return
a:b=Fn35791(m,l1)
a=m.M
d=m.ExcPending
if d!=0{goto c
}
if b<=2147483647{goto d
}
*_i32(a,uint32(l2))=8
goto b
c:return
d: *_u32(a,uint32(l0)+112)=uint32(b)
return
}
func Fn35749(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var ah,ai,a,aj,d,ak,e,D,al,E,f,F,am,G,H,g int32
var h,an,i,I,ao,J,j,K,ap,L,N,k,l,aq,n,O int32
var ar,P,o,as,p,Q,at,R,q,S,au,T,U,r,s,av int32
var t,V,aw,W,u,X,ax,Y,Z,v,w,ay,x,aa,az,ab int32
var y,aA,z,ac,aB,ad,A,aC,B,ae,aD,af,C,c,ag,aE int32
var aF int32
if l4==0{goto c
}
a=l4
d:aj=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if aj!=0{goto e
}
ag=1
f:aE=Fn35746(m,ag,l0,l1,l2,l3,22934,l5)
b=m.M
aF=m.ExcPending
if aF!=0{goto g
}
return aE
c:ah=Fn34392(m)
b=m.M
ai=m.ExcPending
if ai==0{a=ah
goto d
}
g:return 0
e:d=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if d==122{c=1
goto a
}
if d==101{goto h
}
if 97<=base.I32_extend8_s(d){goto i
}
switch d-65{case 0:goto j
default:case 4:goto k
case 7:goto l
case 11:goto m
case 13:goto n
case 19:goto o
}
b:c=1
a:ag=c
goto f
h:ak=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if ak&223!=76{goto b
}
e=4
D=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if D&223==76{goto p
}
E=D
q:f=E&255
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
p:al=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
E=al
goto q
i:switch d-97{case 0:goto r
default:goto b
case 7:case 11:goto s
case 13:goto t
case 19:goto u
}
as=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if as&223!=89{goto b
}
p=6
Q=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if Q&223==69{goto v
}
R=Q
w:q=R&255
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
t:aq=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if aq&223!=76{goto b
}
n=5
O=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if O&223==68{goto x
}
P=O
y:o=P&255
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
s:K=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if K&223!=73{goto z
}
ap=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
L=ap
N=a+3
A:if L&223!=84{goto b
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
r:an=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if an&223!=90{goto b
}
i=2
I=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if I&223==69{goto B
}
J=I
C:j=J&255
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
u:F=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if F&223!=85{goto D
}
am=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
G=am
H=a+3
E:if G&223!=82{goto b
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
D:G=F
H=a+2
goto E
B:ao=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
J=ao
goto C
z:L=K
N=a+2
goto A
x:ar=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
P=ar
goto y
v:at=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
R=at
goto w
l:aC=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if aC&223!=89{goto b
}
B=6
ae=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if ae&223==69{goto F
}
af=ae
G:C=af&255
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
n:aA=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if aA&223!=76{goto b
}
z=5
ac=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if ac&223==68{goto H
}
ad=ac
I:A=ad&255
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
k:ay=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if ay&223!=76{goto b
}
x=4
aa=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if aa&223==76{goto J
}
ab=aa
K:y=ab&255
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
m:X=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if X&223!=73{goto L
}
ax=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
Y=ax
Z=a+3
M:if Y&223!=84{goto b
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
j:av=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if av&223!=90{goto b
}
t=2
V=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
if V&223==69{goto N
}
W=V
O:u=W&255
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
o:S=int32(*(*uint8)(unsafe.Add(b,uint32(a)+1)))
if S&223!=85{goto P
}
au=int32(*(*uint8)(unsafe.Add(b,uint32(a)+2)))
T=au
U=a+3
Q:if T&223!=82{goto b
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
P:T=S
U=a+2
goto Q
N:aw=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
W=aw
goto O
L:Y=X
Z=a+2
goto M
J:az=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
ab=az
goto K
H:aB=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
ad=aB
goto I
F:aD=int32(*(*uint8)(unsafe.Add(b,uint32(a)+3)))
af=aD
goto G
}
func Fn35750(m*base.Module,l0 int32)int32{a:=m.M
var b int32
*_i32(a,uint32(l0)+104)=32
b=2
*_u16(a,uint32(l0)+8)=uint16(b)
*_i32(a,uint32(l0)+100)=l0+68
*_i32(a,uint32(l0)+4)=26254004
*_i32(a,uint32(l0))=26274720
return l0
}
func Fn35755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+36)
g=m.T0[f].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g^1
}
}
func Fn35792(m*base.Module,l0 int32)int64{a:=m.M
var b,c,d,e,f int32
var g,h int64
b= *_i32(a,uint32(l0)+40)
c= *_i32(a,uint32(l0)+28)
if b<=c{g= *_i64(a,uint32(l0)+32)
return g+base.I64_extend_i32_s(b)
}
d= *_i32(a,uint32(l0)+52)
e= *_i32(a,uint32(d)+40)
h=m.T0[e].(func(*base.Module,int32)int64)(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return h
}
func Fn35962(m*base.Module,l0 int32)int32{e:=m.M
var a,b,c,d int32
if l0==0{return 0
}
a=l0
b= -1
for{c=b+1
d= *(*int32)(unsafe.Add(e,uint32(a)))
if d!=0{a=a+4
b=c
continue
}
break
break
}
return c
}
func Fn36021(m*base.Module){a:=m.M
var c,d,b,e int32
c= *(*int32)(unsafe.Add(a,_consts[325]))
Fn17227(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b= *(*int32)(unsafe.Add(a,_consts[326]))
if b!=0{goto b
}
c:return
a:return
b:Fn36083(m,b,0)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[326]))=0
goto c
}
func Fn36057(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,e,f int32
c=m.G0
a=c-16
m.G0=a
d=Fn36056(m,l0,a+8)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
f= *(*int32)(unsafe.Add(b,uint32(a)+8))
*(*int32)(unsafe.Add(b,uint32(l1)))=f
m.G0=a+16
return d
}
func Fn36072(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e,f int32
c=l0
a=Fn36088(m,44)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+8))= -1
e=2
*(*uint16)(unsafe.Add(b,uint32(a)))=uint16(e)
*(*uint16)(unsafe.Add(b,uint32(a)+2))=uint16(c)
f= *(*int32)(unsafe.Add(b,_consts[327]))
*(*int32)(unsafe.Add(b,uint32(a)+4))=f
}else{}
return a
}
func Fn36080(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a,b int32
if l2!=0{goto b
}
Fn37790(m,9260908,9121416,169,8479259)
b=m.ExcPending
if b!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:if l0&l1==0{goto c
}
Fn36081(m,l2,l3)
a=m.ExcPending
if a!=0{goto a
}
return
c:return
a:return
}
func Fn36087(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var e,f,g,h,a,b,j,k,l,c int32
var i int64
e=0
if l0==e{c=e
goto a
}
if l1==0{c=e
goto a
}
f=0
if l0==f{a=f
goto c
}
i=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
g=base.I32_wrap_i64(i)
if uint32(l0|l1)<65536{a=g
goto c
}
if base.I32_wrap_i64(int64(uint64(i)>>32))!=0{goto d
}
h=g
e:a=h
c:b=Fn38022(m,a)
d=m.M
if b==0{goto b
}
j=int32(*(*uint8)(unsafe.Add(d,uint32(b-4))))
if j&3==0{goto b
}
if a==0{goto b
}
base.MemoryFill(m,b,int32(0),a)
b:if b!=0{c=b
goto a
}
k=Fn36077(m)
d=m.M
l=m.ExcPending
if l!=0{goto f
}
*(*int32)(unsafe.Add(d,uint32(k)))=2
c=0
a:return c
d:h= -1
goto e
f:return 0
}
func Fn36106(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
if l0!=0{if l1!=0{b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=c
}else{}
return 0
}
Fn37790(m,9260818,9130324,552,8687120)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn36110(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
if l0!=0{if l1!=0{b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+12)=c
}else{}
return 0
}
Fn37790(m,9260818,9130324,766,8687151)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}
func Fn36261(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,b,f,c,g,d int32
e= *_i32(a,uint32(l0)+20)
b=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l1,l2)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
if uint32(b)<=127{c=1
g=int32(*_u16(a,uint32(b<<(uint(c)%32))+uint32(_consts[328])))
d=int32(uint32(g)>>12)&c
}else{d=0
}
return d
}
func Fn36343(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,d,b int32
a=l0
if a&65280!=0{d=int32(uint32(a)>>8)
*(*uint8)(unsafe.Add(c,uint32(l1)))=uint8(d)
b=l1+1
}else{b=l1
}
*(*uint8)(unsafe.Add(c,uint32(b)))=uint8(a)
return b-l1+1
}
func Fn36445(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,d,h,i,j,k,l,a,f,c,g,n,o int32
if l0==0{goto c
}
e=l0+8
d=4
if e==0{c=d
goto b
}
switch l1{case 0:goto d
case 1:a=23351
goto a
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:c=d
goto b
case 12:goto n
default:}
o:f=0
*(*int32)(unsafe.Add(b,uint32(e)+4))=f
c=f
b:g=c
p:if g==0{goto q
}
n=Fn36456(m,l0,38,9429548,9552413,26)
b=m.M
o=m.ExcPending
if o!=0{goto r
}
return n
c:return 38
a: *(*int32)(unsafe.Add(b,uint32(e)))=a
goto o
e:a=23361
goto a
n: *(*int32)(unsafe.Add(b,uint32(e)))=23360
g=3
goto p
d:a=23360
goto a
l:a=23359
goto a
k:l=Fn36571(m,8)
b=m.M
if l!=0{a=23358
goto a
}
c=d
goto b
m:k=Fn36571(m,10)
b=m.M
if k!=0{a=23357
goto a
}
c=d
goto b
j:j=Fn36571(m,7)
b=m.M
if j!=0{a=23356
goto a
}
c=d
goto b
i:a=23355
goto a
h:a=23354
goto a
g:i=Fn36571(m,3)
b=m.M
if i!=0{a=23353
goto a
}
c=d
goto b
f:h=Fn36571(m,3)
b=m.M
if h!=0{a=23352
goto a
}
c=d
goto b
q:return 0
r:return 0
}
func Fn36446(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var e,d,h,i,j,k,l,a,f,c,g,n,o int32
if l0==0{goto c
}
e=l0+16
d=4
if e==0{c=d
goto b
}
switch l1{case 0:goto d
case 1:a=23351
goto a
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
case 11:c=d
goto b
case 12:goto n
default:}
o:f=0
*(*int32)(unsafe.Add(b,uint32(e)+4))=f
c=f
b:g=c
p:if g==0{goto q
}
n=Fn36456(m,l0,38,9375539,9552413,26)
b=m.M
o=m.ExcPending
if o!=0{goto r
}
return n
c:return 38
a: *(*int32)(unsafe.Add(b,uint32(e)))=a
goto o
e:a=23361
goto a
n: *(*int32)(unsafe.Add(b,uint32(e)))=23360
g=3
goto p
d:a=23360
goto a
l:a=23359
goto a
k:l=Fn36571(m,8)
b=m.M
if l!=0{a=23358
goto a
}
c=d
goto b
m:k=Fn36571(m,10)
b=m.M
if k!=0{a=23357
goto a
}
c=d
goto b
j:j=Fn36571(m,7)
b=m.M
if j!=0{a=23356
goto a
}
c=d
goto b
i:a=23355
goto a
h:a=23354
goto a
g:i=Fn36571(m,3)
b=m.M
if i!=0{a=23353
goto a
}
c=d
goto b
f:h=Fn36571(m,3)
b=m.M
if h!=0{a=23352
goto a
}
c=d
goto b
q:return 0
r:return 0
}
func Fn36450(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d,e int32
if l0==0{goto a
}
if l1==0{goto b
}
c=Fn37997(m,l1)
d=Fn36515(m,l0,l1,c)
e=m.ExcPending
if e!=0{goto c
}
return d
a:return 38
b:a=Fn36515(m,l0,l1,0)
b=m.ExcPending
if b==0{return a
}
c:return 0
}
func Fn36497(m*base.Module,l0 int32)int32{a:=m.M
var c,d,e,f,g,b int32
c=Fn36529(m,l0)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
if c!=0{goto b
}
b=1
c:return b
a:return 0
b:e= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(l0)+80)=e+1
f=Fn36495(m,l0,2,0)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
b=f
goto c
}
func Fn36531(m*base.Module,l0 int32){a:=m.M
var c,h,d,b,i,e,j,f,k,g int32
c=0
if l0==c{goto a
}
h= *_i32(a,uint32(l0)+36)
d=h
b:if d!=0{goto c
}
d:return
a:d=0
goto b
c:b=c
e:if l0==0{goto f
}
i= *_i32(a,uint32(l0)+40)
e=i+b*16800
g:Fn36530(m,e,0)
a=m.M
j=m.ExcPending
if j!=0{goto h
}
f=b+1
if l0==0{goto i
}
k= *_i32(a,uint32(l0)+36)
g=k
j:if uint32(f)<uint32(g){b=f
goto e
}
goto d
f:e=0
goto g
h:return
i:g=0
goto j
}
func Fn36537(m*base.Module,l0 int32){a:=m.M
var b,d int32
var c int64
*_i32(a,uint32(l0)+16)=0
b=l0+36
d= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=d
c=0
*_i64(a,uint32(l0)+24)=c
*_i32(a,uint32(l0))=0
*_i64(a,uint32(l0)+56)= -1
*_i64(a,uint32(l0)+8)=c
return
}
func Fn36567(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0))
g=m.T0[f].(func(*base.Module,int32,int32,int32)int32)(m,l1,l2,e)
a=m.M
h=m.ExcPending
if h!=0{return 0
}
i=m.G0
m.G0=i+32
return g
}
}
func Fn36572(m*base.Module,l0 int32){a:=m.M
var b,c int32
if l0==0{}else{b= *_i32(a,uint32(l0)+20)
if b==0{}else{if b!=0{Fn38023(m,b)
a=m.M
}else{}
*_i32(a,uint32(l0)+20)=0
}
}
c=int32(*_u8(a,uint32(l0)+17))
if c&1!=0{Fn38023(m,l0)
a=m.M
}else{}
return
}
func Fn36604(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e,f int32
_=e
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)))=l1
d= *(*int32)(unsafe.Add(b,_consts[150]))
e=Fn36870(m,d,8635152,a)
b=m.M
f=m.ExcPending
if f!=0{return
}
m.G0=a+16
return
}
func Fn36618(m*base.Module,l0 int32)int32{b:=m.M
var c,d,e,f,a int32
c=4
if l0==0{a=c
}else{d= *(*int32)(unsafe.Add(b,uint32(l0)+256))
if d!=0{a=c
}else{e= *(*int32)(unsafe.Add(b,uint32(l0)+260))
if e!=0{a=1
}else{f= *(*int32)(unsafe.Add(b,uint32(l0)+264))
a=f
}
}
}
return a
}
func Fn36621(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
if l0==0{return 9775526
}
b= *_i32(a,uint32(l0)+892)
if b==0{return 9722635
}
c= *_i32(a,uint32(l0)+884)
return c
}
func Fn36624(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int32
if l0==0{return 0
}
b= *_i32(a,uint32(l0)+236)
if l1!=0{*_i32(a,uint32(l0)+240)=l2
*_i32(a,uint32(l0)+236)=l1
}else{}
return b
}
func Fn36632(m*base.Module,l0 int32){a:=m.M
var c,d,b,e,f int32
c= *_i32(a,uint32(l0)+840)
Fn36628(m,c)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
b=0
*_u8(a,uint32(l0)+844)=uint8(b)
*_i32(a,uint32(l0)+840)=b
e= *_i32(a,uint32(l0)+848)
Fn36628(m,e)
a=m.M
f=m.ExcPending
if f==0{*_i32(a,uint32(l0)+848)=0
return
}
a:return
}
func Fn36647(m*base.Module,l0 int32)int32{c:=m.M
var a,d,e,f,b int32
a=0
if l0==a{b=a
goto a
}
Fn36719(m,l0)
c=m.M
d=m.ExcPending
if d!=0{goto b
}
e= *(*int32)(unsafe.Add(c,uint32(l0)+260))
if e!=1{b=a
goto a
}
f= *(*int32)(unsafe.Add(c,uint32(l0)+256))
b=base.B2i32(f!=1)
a:return b
b:return 0
}
func Fn36715(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,c,d,b int32
a=Fn36712(m,l2,l0,l1,-1)
c=m.ExcPending
if c!=0{goto a
}
if a<0{goto b
}
if a!=0{goto c
}
Fn36713(m,l2,9051967,0)
d=m.ExcPending
if d!=0{goto a
}
b=1
d:return b
a:return 0
b:return-1
c:b=0
goto d
}
func Fn36716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{var a,c,d,b int32
a=Fn36712(m,l2,l0,l1,l3)
c=m.ExcPending
if c!=0{goto a
}
if a<0{goto b
}
if a!=0{goto c
}
Fn36713(m,l2,9051967,0)
d=m.ExcPending
if d!=0{goto a
}
b=1
d:return b
a:return 0
b:return-1
c:b=0
goto d
}
func Fn36733(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
if l0!=0{goto a
}
b:return
a:b= *_i32(a,uint32(l0)+220)
if b!=0{goto c
}
d: *_i32(a,uint32(l0)+224)=0
goto b
c:c=Fn37926(m,b)
a=m.M
d=m.ExcPending
if d==0{*_i32(a,uint32(l0)+220)=0
goto d
}
return
}
func Fn36741(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
if b!=26626304{Fn38023(m,b)
a=m.M
}else{}
*_i64(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=26626304
return
}
func Fn36768(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+212)
if b!=0{c=Fn37997(m,b)
a=m.M
if c!=0{base.MemoryFill(m,b,int32(0),c)
}else{}
d= *_i32(a,uint32(l0)+212)
Fn38023(m,d)
a=m.M
*_i32(a,uint32(l0)+212)=0
}else{}
return
}
func Fn36806(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
switch a-142{case 0:c=2
goto a
case 1:goto b
default:}
if 0<=base.I32_extend8_s(a){goto c
}
b=2
d:c=b
a:return c
b:return 3
c:b=1
goto d
}
func Fn36812(m*base.Module,l0 int32)int32{f:=m.M
var a,b,c,d,e int32
a=int32(*(*int8)(unsafe.Add(f,uint32(l0))))
if a<0{return 2
}
b= -1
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
func Fn36816(m*base.Module,l0 int32)int32{d:=m.M
var a,b,c int32
a=int32(*(*uint8)(unsafe.Add(d,uint32(l0))))
switch a-142{case 0:c=4
goto a
case 1:goto b
default:}
if 0<=base.I32_extend8_s(a){goto c
}
b=2
d:c=b
a:return c
b:return 3
c:b=1
goto d
}
func Fn36836(m*base.Module,l0 int32)int32{c:=m.M
var d,e,a,b int32
d=int32(*(*int8)(unsafe.Add(c,uint32(l0))))
if d<0{e=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+1)))
if uint32((e-48)&255)<10{a=4
}else{a=2
}
b=a
}else{b=1
}
return b
}
func Fn36926(m*base.Module,l0 int32){a:=m.M
var b int32
base.MemoryFill(m,l0,int32(0),int32(200))
b=0
*_u8(a,uint32(l0+236))=uint8(b)
*_i32(a,uint32(l0+232))=32
*_i64(a,uint32(l0+224))=584115552256
return
}
func Fn36941(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=f
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[329]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn36943(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g,h int32
_=f
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[330]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return
}
h=m.G0
m.G0=h+32
return
}
}
func Fn36997(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f,g,h int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[331]))
f=m.T0[e].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
g=m.ExcPending
if g!=0{return 0
}
h=m.G0
m.G0=h+32
return f
}
}
func Fn37003(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int64,l5 int32)int32{a:=m.M
var b,c,d int32
if 4294967296<=uint64(l2){Fn37036(m)
a=m.M
b=m.ExcPending
if b!=0{return 0
}
base.Wasm_trap_unreachable()
for{}
}else{c= *(*int32)(unsafe.Add(a,_consts[332]))
d=m.T0[c].(func(*base.Module,int32,int32,int64,int32,int64,int32)int32)(m,l0,l1,l2,l3,l4,l5)
a=m.M
return d
}
}
func Fn37005(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32){a:=m.M
var b,c,d int32
_=d
if 4294967296<=uint64(l2){Fn37036(m)
a=m.M
b=m.ExcPending
if b!=0{return
}
base.Wasm_trap_unreachable()
for{}
}else{c= *(*int32)(unsafe.Add(a,_consts[333]))
d=m.T0[c].(func(*base.Module,int32,int32,int64,int32,int32,int32)int32)(m,l0,l1,l2,l3,1,l4)
a=m.M
return
}
}
func Fn37019(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a int32
c=l1
base.MemoryFill(m,l0,int32(0),int32(200))
*(*uint8)(unsafe.Add(b,uint32(l0+229)))=uint8(c)
a=0
*(*uint8)(unsafe.Add(b,uint32(l0+228)))=uint8(a)
*(*int32)(unsafe.Add(b,uint32(l0+224)))=a
return a
}
func Fn37059(m*base.Module)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
d=Fn37754(m,a+12,4)
b=m.M
if d!=0{base.Wasm_trap_unreachable()
for{}
}else{e= *(*int32)(unsafe.Add(b,uint32(a)+12))
m.G0=a+16
return e
}
}
func Fn37061(m*base.Module,l0 int32)int32{var a int32
switch l0{case 0:goto a
case 1:goto b
case 2:goto c
default:a=0
}
d:return a
c:a=9021124
goto d
b:return 8821380
a:return 9091247
}
func Fn37078(m*base.Module,l0 int32)int32{var b,a,c,d,f,e int32
b=1
if 10<=uint32(l0){a=l0
c=b
for{d=c+1
f=base.I32_div_u_s(a,int32(10))
if 99<uint32(a){a=f
c=d
continue
}
break
break
}
e=d
}else{e=b
}
return e
}
func Fn37170(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{goto a
}
d=m.G0
m.G0=d-32
if l0!=0{goto b
}
c:g=m.G0
m.G0=g+32
return
a:base.Wasm_trap_unreachable()
for{}
b:e= *(*int32)(unsafe.Add(a,_consts[157]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f==0{goto c
}
return
}
func Fn37177(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g int32
b=m.G0
c=m.G4
if b-c<65536{base.Wasm_trap_unreachable()
for{}
}else{d=m.G0
m.G0=d-32
e= *(*int32)(unsafe.Add(a,_consts[157]))
m.T0[e].(func(*base.Module,int32))(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return
}
g=m.G0
m.G0=g+32
return
}
}
func Fn37186(m*base.Module,l0 int32)int32{c:=m.M
var d,a,e,f,b int32
if l0!=0{goto c
}
a:b=0
b:return b
c:d= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if d!=0{b=d
goto b
}
a=l0
d:e= *(*int32)(unsafe.Add(c,uint32(a)+4))
if e!=0{b=e
goto b
}
f= *(*int32)(unsafe.Add(c,uint32(a)))
if f!=0{a=f
goto d
}
goto a
goto a
}
func Fn37208(m*base.Module,l0 int32,l1 int32)int32{f:=m.M
var p,g,b,c,h,i,d,B,q,r,a,s,t,u,v,w int32
var e,x,j,k,l,C,y,z,n,A,o int32
p=0
if l0==p{e=p
goto d
}
g=1
b=l0
e:c=int32(*(*uint8)(unsafe.Add(f,uint32(b))))
if c==0{t=b
goto f
}
h=b+1
if 0<=base.I32_extend8_s(c){a=h
goto a
}
if c&64==0{a=h
goto a
}
i=c
d=h
g:B=int32(*(*uint8)(unsafe.Add(f,uint32(d))))
if B==0{a=d
goto a
}
q=1
r=d+q
if i&32!=0{i=i<<(uint(q)%32)
d=r
goto g
}
a=r
a:s=1
if s<g{g=g-s
b=a
goto e
}
t=a
f:u=t-l0
v=0
if v<u{goto h
}
w=v
i:e=w
d:if e<=0{goto j
}
if l0==0{goto k
}
if l0==l1{goto b
}
if e<=0{goto b
}
if l0==0{goto l
}
if l1==0{goto m
}
j=l0
k=l1
l=e-1
n:C=int32(*(*uint8)(unsafe.Add(f,uint32(j))))
y=int32(*(*uint8)(unsafe.Add(f,uint32(k))))
z=C-y
if z!=0{A=z
goto o
}
if l==0{goto b
}
n=1
if y!=0{j=j+n
k=k+n
l=l-n
goto n
}
b:A=0
o:o=A
c:return o
h:w=u
goto i
j:return-1
k:if l1!=0{goto p
}
x=0
q:return x
p:x= -1
goto q
l:o= -1
goto c
m:o=1
goto c
}
func Fn37347(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c,d int32
if l1!=1{goto b
}
Fn37345(m,l0,1)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
Fn37346(m,l0,1)
a=m.M
d=m.ExcPending
if d!=0{goto a
}
c:return
b:Fn16139(m,l0,12)
a=m.M
b=m.ExcPending
if b!=0{goto a
}
if l0==0{goto c
}
*_i32(a,uint32(l0)+8)=12
return
a:return
}
func Fn37373(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,g,k,h,l,i,b,c,j,q,r,n,o,p,e,f int32
var s,t,u int32
d= *_i32(a,uint32(l1)+8)
g= *_i32(a,uint32(l0)+8)
if g==0{goto d
}
if d==0{goto e
}
h=0
l=int32(*_u8(a,uint32(g)))
if l==h{e=d
f=h
goto a
}
i=g+1
b=d
c=l
f:j=int32(*_u8(a,uint32(b)))
if j==0{goto g
}
if c==j{goto b
}
q=Fn37838(m,c)
a=m.M
r=Fn37838(m,j)
a=m.M
if q==r{goto b
}
e=b
f=c
a:s=Fn37838(m,f)
a=m.M
t=int32(*_u8(a,uint32(e)))
u=Fn37838(m,t)
a=m.M
return s-u
d:if d!=0{goto h
}
k=0
i:return k
h:k= -1
goto i
e:return 1
c:e=o
f=h
goto a
g:e=b
f=c
goto a
b:n=1
o=b+n
p=int32(*_u8(a,uint32(i)))
if p!=0{i=i+n
b=o
c=p
goto f
}
goto c
goto c
}
func Fn37384(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
var d,e int64
b=1
d= *(*int64)(unsafe.Add(c,uint32(l0)+40))
if 4294967294<uint64(d){a=b
}else{e= *(*int64)(unsafe.Add(c,uint32(l0)+32))
if 4294967294<uint64(e){a=b
}else{a=0
}
}
return a
}
func Fn37395(m*base.Module,l0 int32)int32{d:=m.M
var a,b,e,f,c int32
a=0
b= *(*int32)(unsafe.Add(d,uint32(l0)))
if b<a{c=a
}else{e= *(*int32)(unsafe.Add(d,_consts[334]))
if e<=b{c=a
}else{f= *(*int32)(unsafe.Add(d,uint32(b<<3)+uint32(_consts[335])))
c=f
}
}
return c
}
func Fn37400(m*base.Module,l0 int32,l1 int32,l2 int64)int64{a:=m.M
var c,d int32
var b int64
if 8<=uint64(l2){c= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=c
d= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l1)+4)=d
b=8
}else{b= -1
}
return b
}
func Fn37412(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
if l0==0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b!=0{goto b
}
c:d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(l0)+8)
Fn38023(m,e)
a=m.M
*_i32(a,uint32(l0)+8)=0
Fn38023(m,l0)
a=m.M
return d
a:return 18
b:Fn37479(m,b)
a=m.M
c=m.ExcPending
if c==0{goto c
}
return 0
}
func Fn37413(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{b:=m.M
var c,a,d int32
var e int64
if l2!=0{c=l1
}else{c=0
}
if c==0{a=l0+8
if a!=0{*(*int32)(unsafe.Add(b,uint32(a)+4))=0
*(*int32)(unsafe.Add(b,uint32(a)))=18
}else{}
return-1
}
e=Fn37418(m,l0,-1,l1,l2,l3)
b=m.M
d=m.ExcPending
if d!=0{return 0
}
return e
}
func Fn37428(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
if 3<=uint32(l0-257){goto a
}
if l1!=0{goto b
}
b=23623
c:c=b
d:return c
a:if l0!=1{c=0
goto d
}
if l1!=0{goto e
}
a=23621
f:return a
e:a=23620
goto f
b:b=23622
goto c
}
func Fn37429(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var c,f,g,h,i,j,k,d,n,e,l,b,o,p int32
var q int64
c=l0+8
f=18
q= *_i64(a,uint32(l0)+48)
if uint64(q)<=uint64(l1){e=f
goto b
}
g=base.I32_wrap_i64(l1)
h= *_i32(a,uint32(l0)+64)
i=l2&8
if i==0{goto c
}
d:k=h+g<<4
d= *_i32(a,uint32(k))
if d==0{e=f
goto b
}
if i!=0{b=d
goto a
}
n=int32(*_u8(a,uint32(k)+12))
if n&1==0{b=d
goto a
}
e=23
b:if c!=0{goto e
}
l=l0+8
f:Fn37398(m,l,e,0)
a=m.M
b=0
a:if b==0{goto g
}
o= *_i32(a,uint32(b)+48)
p=Fn37517(m,o,0,l2,c)
a=m.M
return p
c:j= *_i32(a,uint32(h+g<<4)+4)
if j!=0{b=j
goto a
}
goto d
e:l=c
goto f
g:return 0
}
func Fn37436(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,f,n,g,h,i,j,b,k,e,l,o,p,q,d int32
c=l2
f=Fn37435(m,l0,l1,c,l3,l4)
a=m.M
n=m.ExcPending
if n!=0{goto c
}
if f==0{goto d
}
if c!=0{goto e
}
f:d=0
a:Fn38023(m,f)
a=m.M
return d
c:return 0
d:return 0
e:switch int32(-1){case 0:goto g
case 1:goto h
case 2:goto i
default:i=1
j=0
}
j:b=Fn38022(m,20)
a=m.M
if b==0{goto k
}
e=Fn38022(m,c+1)
a=m.M
*_i32(a,uint32(b))=e
if e==0{goto l
}
if c!=0{goto m
}
n:l=0
*_i32(a,uint32(b)+16)=l
*_i64(a,uint32(b)+8)=0
*_u16(a,uint32(b)+4)=uint16(c)
*_u8(a,uint32(c+e))=uint8(l)
if i!=0{goto o
}
o=Fn37525(m,b,j)
a=m.M
if o!=5{goto p
}
p= *_i32(a,uint32(b))
Fn38023(m,p)
a=m.M
q= *_i32(a,uint32(b)+12)
Fn38023(m,q)
a=m.M
Fn38023(m,b)
a=m.M
Fn37398(m,l4,18,0)
a=m.M
goto f
b:i=0
j=h
goto j
g:h=2
goto b
i:g=0
Fn37398(m,l4,18,g)
a=m.M
d=g
goto a
h:h=4
goto b
k:k=0
Fn37398(m,l4,14,k)
a=m.M
d=k
goto a
l:Fn38023(m,b)
a=m.M
d=0
goto a
m:base.MemoryCopy(m,e,f,c)
goto n
o:d=b
goto a
p:d=b
goto a
}
func Fn37459(m*base.Module,l0 int32)int32{c:=m.M
var d,a,b int32
d=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+4)))
if d!=1{return 0
}
a= *(*int32)(unsafe.Add(c,uint32(l0)+8))
if a<3{return 4
}
if 7<uint32(a){b=2
}else{b=0
}
return b
}
func Fn37476(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32)int32{a:=m.M
var b,c,d int32
b=Fn37948(m,l1,base.I32_wrap_i64(l2),l3)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b<0{d= *(*int32)(unsafe.Add(a,_consts[20]))
if l0!=0{*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(l0))=4
}else{}
}else{}
return int32(uint32(b^-1)>>31)
}
func Fn37498(m*base.Module,l0 int32){a:=m.M
var c,d,b,e int32
var f int64
_=f
c= *_i32(a,uint32(l0))
if c!=0{goto a
}
d= *_i32(a,uint32(l0)+36)
b=1
if uint32(b)<uint32(d-b){goto a
}
f=Fn37455(m,l0,0,0,10)
a=m.M
e=m.ExcPending
if e!=0{goto b
}
*_i32(a,uint32(l0)+36)=0
a:return
b:return
}
func Fn37511(m*base.Module,l0 int32){a:=m.M
var c,b int64
c= -1
*_i64(a,uint32(l0)+16)=c
*_i32(a,uint32(l0)+8)=0
b=0
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+48)=b
*_i64(a,uint32(l0)+40)=c
*_i64(a,uint32(l0)+24)=b
*_i64(a,uint32(l0)+32)=b
return
}
func Fn37523(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,c,g int32
d=int32(*_u8(a,uint32(l0)+40))
if d==1{b= *_i32(a,uint32(l0)+36)
if b!=0{e= *_i32(a,uint32(b))
Fn38023(m,e)
a=m.M
f= *_i32(a,uint32(b)+12)
Fn38023(m,f)
a=m.M
Fn38023(m,b)
a=m.M
}else{}
c=0
*_u8(a,uint32(l0)+40)=uint8(c)
*_i32(a,uint32(l0)+36)=c
}else{}
g= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+24)=g
return 0
}
func Fn37578(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32)int32{a:=m.M
var b,c int32
if l3==0{return 11
}
*_i32(a,uint32(l0)+16)=23679
*_i32(a,uint32(l0)+4)=23680
b=Fn37576(m,l0,l1,l2,l3,l4)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn37579(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var b,c int32
if 6<=uint64(l2){b=0
*_u8(a,uint32(l0)+2707)=uint8(b)
*_i32(a,uint32(l0)+480)=l1
*_i64(a,uint32(l0)+472)=l2
c=b
}else{c=10
}
return c
}
func Fn37605(m*base.Module,l0 int32)int64{d:=m.M
var a int32
var b,c int64
a= *(*int32)(unsafe.Add(d,uint32(l0)))
if uint32(a)<=349525{b=1048576
}else{b=base.I64_extend_i32_u(a)*3
}
if 1610608641<=uint32(a-4096){c= -1
}else{c=b
}
return c
}
func Fn37610(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e,f int32
b=1
c=Fn37606(m,l0,l1,l2,23697,4,5,b,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
if c==0{e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+56)
*_i32(a,uint32(f))=0
}else{}
return c
}
func Fn37612(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,c,d,e int32
b=Fn37606(m,l0,l1,l2,23697,4,5,1,0)
a=m.M
c=m.ExcPending
if c!=0{return 0
}
if b==0{d= *_i32(a,uint32(l0))
e= *_i32(a,uint32(d)+56)
*_i32(a,uint32(e))=0
}else{}
return b
}
func Fn37638(m*base.Module,l0 int32)int64{d:=m.M
var b,c,a int64
var e,f int32
b= -1
if l0==0{a=b
}else{e= *(*int32)(unsafe.Add(d,uint32(l0)))
if e!=0{a=b
}else{f= *(*int32)(unsafe.Add(d,uint32(l0)+4))
if uint32(f-257)<4294967040{c= -1
}else{c=312
}
a=c
}
}
return a
}
func Fn37766(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var a,b int32
if 256<uint32(l1){b=29
goto a
}
a=Fn37754(m,l0,l1)
c=m.M
if a!=0{b=a
goto a
}
return 0
a: *(*int32)(unsafe.Add(c,_consts[20]))=b
return-1
}
func Fn37781(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int64
var c int32
a=base.I64_extend_i32_u(l1)<<2
if int64(uint64(a)>>32)!=0{*(*int32)(unsafe.Add(b,_consts[20]))=48
return 0
}
c=Fn38025(m,l0,base.I32_wrap_i64(a))
b=m.M
return c
}
func Fn37814(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,x,j,k,y,l,c,z,A,B,C int64
var D,E,F,Y,d,G,Z,e,n,H,aa,f,o,I,ab,g int32
var b,p,q,J,r,K,L,N,s,O,h,P,ac,Q,R,S int32
var T,U,i,ad,V,W,ae,X,t int32
_=Y
u= *_i64(a,uint32(l0))
D= -1
if uint64(u-67908586878892801)<18310926899920143615{t=D
}else{E=3
v=u-951868800
w=86400
x=base.I64_div_s(v,w)
j=v-x*w
k=j>>63+x
y=146097
l=base.I64_div_s(k,y)
c=k-l*y
F=base.I32_wrap_i64(c)
Y=base.B2i32(c<0)
if c<0{d=F+146097
}else{d=F
}
G=36524
Z=base.I32_div_u_s(d,G)
if uint32(d-146096)<uint32(G){e=E
}else{e=Z
}
n=e*-36524+d
H=1461
aa=base.I32_div_s(n,H)
if uint32(n-36525)<uint32(H){f=24
}else{f=aa
}
o=f*-1461+n
I=365
ab=base.I32_div_s(o,I)
if uint32(o-1460)<uint32(I){g=E
}else{g=ab
}
b=g*-365+o
z=base.I64_rem_s(k+3,int64(7))
A=32
if c<0{B=(l<<(uint(A)%64)-4294967296)>>(uint(A)%64)
}else{B=l
}
p=0
if g!=0{q=p
}else{if f!=0{q=1
}else{q=base.B2i32(e==0)
}
}
J=31
if J<=b{r=p
K=b
L=J
for{N=r+1
s=K-L
O=int32(*_i8(a,uint32(r)+uint32(_consts[336])))
if O<=s{r=N
K=s
L=O
continue
}
break
break
}
h=N
P=s
}else{h=p
P=b
}
ac=base.B2i32(9<uint32(h))
C=base.I64_extend_i32_s(e*100+f<<2+g)+B*400+base.I64_extend_i32_u(ac)
if uint64(C-2147483548)<18446744069414584320{t=D
}else{Q=306
if b<Q{R=b+q+59
}else{R=b-Q
}
*_i32(a,uint32(l1)+28)=R
S=base.I32_wrap_i64(z)
if z<0{T=S+7
}else{T=S
}
*_i32(a,uint32(l1)+24)=T
*_i32(a,uint32(l1)+12)=P+1
U=base.I32_wrap_i64(j)
if j<0{i=U+86400
}else{i=U
}
ad=base.I32_div_u_s(i,int32(3600))
*_i32(a,uint32(l1)+8)=ad
*_i32(a,uint32(l1)+20)=base.I32_wrap_i64(C)+100
V=60
W=base.I32_div_u_s(i,V)
ae=base.I32_rem_u_s(W,V)
*_i32(a,uint32(l1)+4)=ae
if 9<uint32(h){X= -10
}else{X=2
}
*_i32(a,uint32(l1)+16)=X+h
*_i32(a,uint32(l1))=i-W*60
t=0
}
}
if t<0{*(*int32)(unsafe.Add(a,_consts[20]))=61
return 0
}
*_i32(a,uint32(l1)+40)=26783640
*_i64(a,uint32(l1)+32)=0
return l1
}
func Fn37822(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *(*int32)(unsafe.Add(a,_consts[70]))
if b!=0{d=b
}else{c=28255024
*(*int32)(unsafe.Add(a,_consts[70]))=c
d=c
}
e=Fn37821(m,l0,l1,l2,l3,d)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn37904(m*base.Module)int32{b:=m.M
var c int32
var d,a int64
_=c
c=28255512
d= *(*int64)(unsafe.Add(b,_consts[337]))
a=d*6364136223846793005+1
*(*int64)(unsafe.Add(b,_consts[337]))=a
return base.I32_wrap_i64(int64(uint64(a)>>33))
}
func Fn37921(m*base.Module,l0 int32){d:=m.M
var b,a,c int32
b=l0+68
for{a= *(*int32)(unsafe.Add(d,uint32(b)))
if a!=a{c=a
}else{c=0
}
*(*int32)(unsafe.Add(d,uint32(b)))=c
if a!=a{continue
}
break
break
}
return
}
func Fn37930(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l0)+8)
if b!=c{*_i32(a,uint32(l0)+4)=b+1
d=int32(*_u8(a,uint32(b)))
return d
}
e=Fn37929(m,l0)
a=m.M
f=m.ExcPending
if f!=0{return 0
}
return e
}
func Fn37952(m*base.Module,l0 int32)int32{a:=m.M
var b int32
b= *(*int32)(unsafe.Add(a,_consts[338]))
*_i32(a,uint32(l0)+52)=b
if b!=0{*_i32(a,uint32(b)+48)=l0
}else{}
*(*int32)(unsafe.Add(a,_consts[338]))=l0
return l0
}
func Fn37954(m*base.Module,l0 int32,l1 int32){b:=m.M
var c,a,d,e int32
_=d
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l1
d=Fn38011(m,27963360,l0,l1)
b=m.M
e=m.ExcPending
if e!=0{return
}
m.G0=a+16
return
}
func Fn37958(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l3
d=Fn37964(m,l0,l1,l2,l3)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn37959(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var c,a,d,e int32
c=m.G0
a=c-16
m.G0=a
*(*int32)(unsafe.Add(b,uint32(a)+12))=l2
d=Fn37964(m,l0,2147483647,l1,l2)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
m.G0=a+16
return d
}
func Fn37993(m*base.Module,l0 int32)int32{var c,a,b int32
c=Fn37997(m,l0)
a=c+1
b=Fn38022(m,a)
if b==0{}else{if a==0{}else{base.MemoryCopy(m,b,l0,a)
}
}
return b
}
func Fn37995(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var L,v,am,e,g,k,N,O,P,w,l,Q,R,n,S,T int32
var x,U,o,V,W,p,X,F,y,q,Y,Z,r,aa,ab,ac int32
var c,b,d,f,an,z,A,G,H,ad,I,ae,af,J,s,t int32
var u,h,i,j,B,C,ag,ah,K,ai,aj,ak,D,E,ao,al int32
var ap int32
_,_=am,ap
L=Fn37982(m,l0,0,l2)
a=m.M
if L!=0{goto f
}
v=l2
g:if v==l2{goto h
}
e=l0+v
g=l2-v
if g==0{goto i
}
k=g-1
if(e^l1)&3!=0{goto j
}
N=0
if l1&3==N{goto e
}
if k==0{goto e
}
O=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(e))=uint8(O)
if O==0{goto k
}
P=1
w=e+P
l=g-2
Q=0
R=base.B2i32(l!=Q)
n=l1+P
if n&3==Q{c=w
b=n
d=l
f=R
goto a
}
if l==0{c=w
b=n
d=l
f=R
goto a
}
S=int32(*_u8(a,uint32(n)))
*_u8(a,uint32(w))=uint8(S)
if S==0{h=w
i=n
j=l
goto b
}
T=2
x=e+T
U=3
o=g-U
V=0
W=base.B2i32(o!=V)
p=l1+T
if p&U==V{c=x
b=p
d=o
f=W
goto a
}
if o==0{c=x
b=p
d=o
f=W
goto a
}
X=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(x))=uint8(X)
if X==0{h=x
i=p
j=o
goto b
}
F=3
y=e+F
q=g-4
Y=0
Z=base.B2i32(q!=Y)
r=l1+F
if r&F==Y{c=y
b=r
d=q
f=Z
goto a
}
if q==0{c=y
b=r
d=q
f=Z
goto a
}
aa=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(y))=uint8(aa)
if aa==0{h=y
i=r
j=q
goto b
}
ab=4
ac=g-5
c=e+ab
b=l1+ab
d=ac
f=base.B2i32(ac!=0)
a:if f==0{D=c
E=b
goto c
}
an=int32(*_u8(a,uint32(b)))
if an==0{s=c
t=b
u=d
goto d
}
if uint32(d)<4{s=c
t=b
u=d
goto d
}
z=c
A=b
G=d
l:H= *_i32(a,uint32(A))
ad= -2139062144
if(16843008-H|H)&ad!=ad{h=z
i=A
j=G
goto b
}
*_i32(a,uint32(z))=H
I=4
ae=z+I
af=A+I
J=G-I
if 3<uint32(J){z=ae
A=af
G=J
goto l
}
s=ae
t=af
u=J
d:if u==0{D=s
E=t
goto c
}
h=s
i=t
j=u
b:B=h
C=i
ag=j
m:ah=int32(*_u8(a,uint32(C)))
*_u8(a,uint32(B))=uint8(ah)
if ah==0{D=B
E=C
goto c
}
K=1
ai=B+K
aj=C+K
ak=ag-K
if ak!=0{B=ai
C=aj
ag=ak
goto m
}
D=ai
E=aj
c:ao=0
*_u8(a,uint32(D))=uint8(ao)
al=E
n:ap=Fn37997(m,al)
a=m.M
return
f:v=L-l0
goto g
h:am=Fn37997(m,l1)
a=m.M
return
i:al=l1
goto n
j:s=e
t=l1
u=k
goto d
e:c=e
b=l1
d=k
f=base.B2i32(k!=N)
goto a
k:h=e
i=l1
j=k
goto b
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
