//go:build !arm64 && !amd64

package p273
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p272"
"unsafe"
)
func Fn168(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn357(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn171(m*base.Module,l0 int32,l1 int32){var a int32
Fn172(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn173(m*base.Module,l0 int32,l1 int32){var a int32
Fn172(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn175(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn167(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn178(m*base.Module,l0 int32,l1 int32){var a int32
Fn177(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn179(m*base.Module,l0 int32,l1 int32){var a int32
Fn177(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn182(m*base.Module,l0 int32,l1 int32){var a int32
Fn181(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn183(m*base.Module,l0 int32,l1 int32){var a int32
Fn181(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn283(m*base.Module,l0 int32,l1 int32){var a int32
Fn284(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn285(m*base.Module,l0 int32,l1 int32){var a int32
Fn284(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn333(m*base.Module,l0 int32){Fn38023(m,l0)
return
}
func Fn368(m*base.Module)int32{var a,b int32
a=Fn11470(m,1,224)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn372(m*base.Module)int32{var a,b int32
a=Fn11470(m,1,104)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn373(m*base.Module,l0 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn11415(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn376(m*base.Module)int32{var a,b int32
a=Fn11470(m,1,24)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn425(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn11211(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn426(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11207(m,l0,3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn432(m*base.Module,l0 int32){var a int32
Fn15149(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn11217(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn461(m*base.Module,l0 int32)int32{var a,b int32
a=Fn459(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn583(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
Fn11571(m,l1,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn598(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13680(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn608(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn609(m,0,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn610(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn609(m,1,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn665(m*base.Module,l0 int32,l1 int32){Fn38023(m,l0)
return
}
func Fn666(m*base.Module,l0 int32,l1 int32)int32{var a int32
a=Fn38022(m,l0)
return a
}
func Fn674(m*base.Module,l0 int32)int32{return l0+56
}
func Fn693(m*base.Module,l0 int32)int32{var a,b int32
a=Fn691(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn701(m*base.Module,l0 int32,l1 int32){var a int32
Fn702(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn704(m*base.Module,l0 int32,l1 int32){var a int32
Fn702(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn706(m*base.Module,l0 int32,l1 int32){var a int32
Fn707(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn715(m*base.Module,l0 int32,l1 int32){var a int32
Fn707(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn725(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11474(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn726(m*base.Module,l0 int32,l1 int32){var a int32
Fn11415(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn732(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11413(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn733(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
Fn38023(m,b)
a=m.M
return
}
func Fn737(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
return a
}
func Fn801(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13408(m,l1,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn803(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0))=0
return
}
func Fn813(m*base.Module,l0 int32,l1 int32){var a int32
Fn11415(m,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn814(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn11465(m,l1,l2,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn875(m*base.Module,l0 int32){a:=m.M
var d,c,e int32
var b int64
d=m.G0
c=d-32
b=0
*_i64(a,uint32(c)+8)=b
*_i64(a,uint32(l0))=b
*_i64(a,uint32(c)+16)=b
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(c)+24)=b
*_i64(a,uint32(l0)+16)=b
e= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(l0))=e
return
}
func Fn883(m*base.Module,l0 int32,l1 int32){var a int32
Fn884(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn885(m*base.Module,l0 int32,l1 int32){var a int32
Fn884(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn909(m*base.Module,l0 int32){if l0!=0{Fn38023(m,l0)
}else{}
return
}
func Fn931(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return a
}
func Fn952(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+16)=1
return
}
func Fn972(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13803(m,27970296)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn987(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return 0
}
func Fn1005(m*base.Module,l0 int32,l1 int32){var a int32
Fn1006(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1007(m*base.Module,l0 int32,l1 int32){var a int32
Fn1006(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1011(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1014(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1015(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1016(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1017(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,5)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1018(m*base.Module,l0 int32,l1 int32){var a int32
Fn1012(m,l0,l1,12)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1023(m*base.Module,l0 int32,l1 int32){var a int32
Fn1024(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1025(m*base.Module,l0 int32,l1 int32){var a int32
Fn1024(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1032(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn1031(m,l0,l1,l2,1)
return a
}
func Fn1049(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
return base.B2i32(a==1)
}
func Fn1070(m*base.Module,l0 int32)int32{return 0
}
func Fn1074(m*base.Module,l0 int32,l1 int32){var a int32
Fn1075(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1076(m*base.Module,l0 int32,l1 int32){var a int32
Fn1075(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1077(m*base.Module,l0 int32,l1 int32){var a int32
Fn1075(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1118(m*base.Module,l0 int32,l1 int32){var a int32
Fn1119(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1120(m*base.Module,l0 int32,l1 int32){var a int32
Fn1119(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1147(m*base.Module,l0 int32){var a int32
Fn13313(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1152(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn24681(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1154(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn25070(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1193(m*base.Module,l0 int32){var a int32
Fn13803(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1217(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn24445(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn1221(m*base.Module,l0 int32,l1 int32){var a int32
Fn1222(m,l0,l0+16)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1235(m*base.Module,l0 int32,l1 int32)int32{return-1
}
func Fn1247(m*base.Module,l0 int32,l1 int32)int32{return 9582614
}
func Fn1256(m*base.Module,l0 int32,l1 int32)int32{return 9582801
}
func Fn1263(m*base.Module,l0 int32){var a int32
Fn13313(m,l0+8)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1265(m*base.Module,l0 int32,l1 int32){var a int32
Fn1266(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1268(m*base.Module,l0 int32,l1 int32){var a int32
Fn1266(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1270(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+20)
return base.B2i32(c==l1)
}
func Fn1278(m*base.Module,l0 int32,l1 int32){var a int32
Fn1279(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1280(m*base.Module,l0 int32,l1 int32){var a int32
Fn1279(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1289(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(l1))=b
return
}
func Fn1304(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l1)+8)=3
return 0
}
func Fn1309(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l1)+8)=1
return 0
}
func Fn1318(m*base.Module,l0 int32,l1 int32){var a int32
Fn1319(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1320(m*base.Module,l0 int32,l1 int32){var a int32
Fn1319(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1321(m*base.Module,l0 int32,l1 int32){var a int32
Fn1322(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1323(m*base.Module,l0 int32,l1 int32){var a int32
Fn1322(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1324(m*base.Module,l0 int32,l1 int32){var a int32
Fn1325(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1326(m*base.Module,l0 int32,l1 int32){var a int32
Fn1325(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1329(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn1770(m,l1,0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn1361(m*base.Module,l0 int32,l1 int32){var a int32
Fn1362(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1363(m*base.Module,l0 int32,l1 int32){var a int32
Fn1362(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1376(m*base.Module,l0 int32,l1 int32){var a int32
Fn1377(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1378(m*base.Module,l0 int32,l1 int32){var a int32
Fn1377(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1383(m*base.Module,l0 int32,l1 int32){var a int32
Fn1384(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1386(m*base.Module,l0 int32,l1 int32){var a int32
Fn1384(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1395(m*base.Module,l0 int32,l1 int32){var a int32
Fn1396(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1397(m*base.Module,l0 int32,l1 int32){var a int32
Fn1396(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1398(m*base.Module,l0 int32,l1 int32){var a int32
Fn1399(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1400(m*base.Module,l0 int32,l1 int32){var a int32
Fn1399(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1401(m*base.Module,l0 int32,l1 int32){var a int32
Fn1402(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1403(m*base.Module,l0 int32,l1 int32){var a int32
Fn1402(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1406(m*base.Module,l0 int32,l1 int32){var a int32
Fn1407(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1408(m*base.Module,l0 int32,l1 int32){var a int32
Fn1407(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1440(m*base.Module,l0 int32,l1 int32)int32{return l0+l1<<4+48
}
func Fn1441(m*base.Module,l0 int32)int32{return l0- -64
}
func Fn1453(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn1454(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn1466(m*base.Module,l0 int32,l1 int32){var a int32
Fn1454(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1467(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn1454(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn1495(m*base.Module,l0 int32,l1 int32){var a int32
Fn1496(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1497(m*base.Module,l0 int32,l1 int32){var a int32
Fn1496(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1559(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn1560(m,l0,l1,l2,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn1576(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+12)
return c+8
}
func Fn1617(m*base.Module,l0 int32,l1 int32){var a int32
Fn1618(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1620(m*base.Module,l0 int32,l1 int32){var a int32
Fn1618(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1621(m*base.Module,l0 int32,l1 int32){var a int32
Fn1622(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1623(m*base.Module,l0 int32,l1 int32){var a int32
Fn1622(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1635(m*base.Module,l0 int32,l1 int32){var a int32
Fn1636(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1638(m*base.Module,l0 int32,l1 int32){var a int32
Fn1636(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1639(m*base.Module,l0 int32,l1 int32){var a int32
Fn1640(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1641(m*base.Module,l0 int32,l1 int32){var a int32
Fn1640(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1646(m*base.Module,l0 int32,l1 int32){var a int32
Fn1647(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1649(m*base.Module,l0 int32,l1 int32){var a int32
Fn1647(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1650(m*base.Module,l0 int32,l1 int32){var a int32
Fn1651(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1652(m*base.Module,l0 int32,l1 int32){var a int32
Fn1651(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1683(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return 0
}
func Fn1690(m*base.Module,l0 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0)+16)
c=int64(*_u32(a,uint32(b)+24))
return c
}
func Fn1701(m*base.Module,l0 int32)int64{return 0
}
func Fn1702(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
*_i32(a,uint32(l2)+8)=1
return
}
func Fn1703(m*base.Module,l0 int32,l1 int32){return
}
func Fn1704(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
*_i32(a,uint32(l2))=l0
return 19
}
func Fn1709(m*base.Module,l0 int32)int32{return l0+48
}
func Fn1733(m*base.Module,l0 int32,l1 int32){var a int32
Fn1734(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1736(m*base.Module,l0 int32,l1 int32){var a int32
Fn1734(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1756(m*base.Module,l0 int32)int32{var a,b int32
a=Fn1764(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a+16
}
func Fn1763(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
return
}
func Fn1793(m*base.Module,l0 int32)int32{return l0
}
func Fn1794(m*base.Module,l0 int32)int32{var a int32
if l0!=0{a=l0+8
}else{a=0
}
return a
}
func Fn1797(m*base.Module,l0 int32){var a int32
Fn1798(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1829(m*base.Module,l0 int32){var a int32
Fn13803(m,l0+48)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1837(m*base.Module,l0 int32,l1 int32){var a int32
Fn1838(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1839(m*base.Module,l0 int32,l1 int32){var a int32
Fn1838(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn1842(m,l1,0,l2,l3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn1878(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn1879(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn1881(m*base.Module,l0 int32,l1 int32){var a int32
Fn1879(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1882(m*base.Module,l0 int32,l1 int32){var a int32
Fn1879(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn1883(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn1879(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn1910(m*base.Module,l0 int64)int32{var a,b int32
a=Fn11470(m,base.I32_wrap_i64(l0),16)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn1919(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
return base.B2i32(a==7)
}
func Fn1986(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+4))
return a
}
func Fn2025(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+88)=0
return
}
func Fn2038(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+56)))
if b!=0{a=0
}else{a= -1
}
return a
}
func Fn2049(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
c=Fn1994(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2056(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
c=Fn2016(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2063(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0-8))
c=Fn1999(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2068(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i64(a,uint32(l1))=2
return 0
}
func Fn2074(m*base.Module,l0 int32)int32{var a,b int32
a=Fn2011(m,l0-80)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2201(m*base.Module,l0 int32,l1 int32)int32{return 0
}
func Fn2482(m*base.Module,l0 int32){var a int32
Fn11415(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2483(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn10962(m,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2493(m*base.Module,l0 int32,l1 int32){var a int32
Fn2494(m,l0,l1,8)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2495(m*base.Module,l0 int32,l1 int32){var a int32
Fn2494(m,l0,l1,9)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2521(m*base.Module,l0 int32,l1 int32){var a int32
Fn2522(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2523(m*base.Module,l0 int32,l1 int32){var a int32
Fn2522(m,l0,l1,-1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2524(m*base.Module,l0 int32,l1 int32){var a int32
Fn2522(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2525(m*base.Module,l0 int32,l1 int32){var a int32
Fn2526(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2527(m*base.Module,l0 int32,l1 int32){var a int32
Fn2526(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2528(m*base.Module,l0 int32,l1 int32){var a int32
Fn2529(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2530(m*base.Module,l0 int32,l1 int32){var a int32
Fn2529(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2531(m*base.Module,l0 int32,l1 int32){var a int32
Fn2529(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2532(m*base.Module,l0 int32,l1 int32){var a int32
Fn2529(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2541(m*base.Module,l0 int32,l1 int32){var a int32
Fn2542(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2543(m*base.Module,l0 int32,l1 int32){var a int32
Fn2542(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2633(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(b)+16)
return c
}
func Fn2640(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+32)
c=Fn37930(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2641(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+32)
c=Fn37949(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2657(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+20)
c=m.T0[b].(func(*base.Module,int32)int32)(m,l0)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn2668(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(b)+36)=1
return
}
func Fn2669(m*base.Module,l0 int32)int32{var a,b int32
a=Fn2665(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2699(m*base.Module,l0 int32,l1 int32){var a int32
Fn2645(m,l0&255,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn2701(m*base.Module,l0 int32)int32{var a,b int32
a=Fn2648(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn2843(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(0),int32(200))
return
}
func Fn2850(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0))=1
return
}
func Fn2854(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0))= -1
return
}
func Fn2860(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0))= -2128831035
return
}
func Fn2898(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0))=0
return
}
func Fn2905(m*base.Module,l0 int32,l1 int32){base.MemoryFill(m,l0,int32(0),int32(81))
return
}
func Fn2961(m*base.Module,l0 int32,l1 int32){base.MemoryFill(m,l0,int32(0),int32(108))
return
}
func Fn2973(m*base.Module,l0 int32,l1 int32){base.MemoryFill(m,l0,int32(0),int32(168))
return
}
func Fn2997(m*base.Module,l0 int32)int32{var a,b int32
a=Fn13252(m,27981064,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3029(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13313(m,27981064)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn3086(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
Fn11415(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn3099(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[1]))=l0
return
}
func Fn3136(m*base.Module,l0 int32,l1 int32){var a int32
Fn3137(m,1,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3144(m*base.Module,l0 int32,l1 int32){var a int32
Fn3137(m,0,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3147(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+88)))
if b!=0{a=0
}else{a= -1
}
return a
}
func Fn3148(m*base.Module,l0 int32)int32{return l0+80
}
func Fn3253(m*base.Module,l0 int32,l1 int32){var a int32
Fn3254(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3255(m*base.Module,l0 int32,l1 int32){var a int32
Fn3254(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3270(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn11415(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn3273(m*base.Module){var a int32
Fn15039(m,8970785,0)
a=m.ExcPending
if a!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn3318(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0-8)))
return a
}
func Fn3463(m*base.Module,l0 int32)int32{return 27982512
}
func Fn3501(m*base.Module,l0 int32,l1 int32){var a int32
Fn3502(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3503(m*base.Module,l0 int32,l1 int32){var a int32
Fn3502(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3676(m*base.Module,l0 int32,l1 int32){var a int32
Fn3677(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3679(m*base.Module,l0 int32,l1 int32){var a int32
Fn3677(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3680(m*base.Module,l0 int32,l1 int32){var a int32
Fn3677(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3697(m*base.Module,l0 int32,l1 int32){var a int32
Fn3694(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3698(m*base.Module,l0 int32,l1 int32){var a int32
Fn3694(m,l0,l1,2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3699(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn3694(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn3700(m*base.Module,l0 int32,l1 int32){var a int32
Fn3694(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3701(m*base.Module,l0 int32,l1 int32){var a int32
Fn3694(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3702(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn3694(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn3703(m*base.Module,l0 int32,l1 int32){var a int32
Fn3704(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3705(m*base.Module,l0 int32,l1 int32){var a int32
Fn3704(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3720(m*base.Module,l0 int32,l1 int32){var a int32
Fn3721(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3722(m*base.Module,l0 int32,l1 int32){var a int32
Fn3721(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3727(m*base.Module,l0 int32,l1 int32){var a int32
Fn3728(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3729(m*base.Module,l0 int32,l1 int32){var a int32
Fn3728(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn3734(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0))=0
return
}
func Fn3736(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11474(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3737(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11479(m,l0,1,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3738(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11475(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3740(m*base.Module)int32{var a,b int32
a=Fn4329(m,1,16)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3747(m*base.Module)int32{var a,b int32
a=Fn4329(m,1,12)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3767(m*base.Module)int32{var a,b int32
a=Fn4329(m,1,20)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3801(m*base.Module,l0 int32,l1 int32,l2 int32)int32{j:=m.M
var a,b,c,f,g,h,d,i,e int32
a=0
if l2==a{e=a
goto a
}
b=l0
c=l1
f=l2
b:g=int32(*(*uint8)(unsafe.Add(j,uint32(b))))
h=int32(*(*uint8)(unsafe.Add(j,uint32(c))))
if g==h{goto c
}
e=g-h
a:return base.B2i32(e==0)
c:d=1
i=f-d
if i!=0{b=b+d
c=c+d
f=i
goto b
}
e=a
goto a
}
func Fn3817(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b int32
b=0
*_u8(a,uint32(l0)+160)=uint8(b)
*_i32(a,uint32(l0)+164)=12
return 1
}
func Fn3823(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return 1
}
func Fn3836(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn3839(m,l0,l1,2708)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3842(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn3839(m,l0,l1,2713)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn3861(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a=0
*(*uint8)(unsafe.Add(b,uint32(l0)+160))=uint8(a)
return 1
}
func Fn3923(m*base.Module,l0 int32)int32{var a,b int32
_=a
a=Fn3927(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return 0
}
func Fn3927(m*base.Module,l0 int32)int32{var a int32
Fn3925(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn3928(m*base.Module,l0 int32)int32{var a int32
Fn3941(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn3948(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,F,j,a5,G,H,a6,I,J,a7,K,a8,a9,ba,r,L int32
var n,s,N,O,v,bb,w,P,Q,bc,R,bd,be,bf,S,T int32
var bg,bh,U,V,W,X,Y,Z,aa,ab,x,y,o,k,ac,bi int32
var c,d,e,f,l,g,ad,bj,ae,af,ag,bk,bl,bm,ah,ai int32
var aj,ak,al,am,z,an,ao,ap,aq,bn,bo,bp,ar,as,A,at int32
var au,av,aw,bq,br,bs,ax,ay,az,aA,aB,B,aC,aD,aE,aF int32
var bt,bu,bv,aG,aH,C,aI,aJ,aK,aL,bw,bx,by,aM,aN,aO int32
var aP,aQ,bz,bA,bB,aR,aS,p,q,h,aT,t,i,aU,aV,aW int32
var aX,aY,bC,aZ,bD,bE,bF,bG,a0,a1,a2,D,bH,a3,a4,E int32
var b int32
u=0
*_i32(a,uint32(l0)+36)=u
F=1
j= *_i32(a,uint32(l1))
a5=int32(*_u8(a,uint32(l0)+33))
if a5==F{goto l
}
m:r= *_i32(a,uint32(l0)+40)
if r!=0{goto n
}
S=u
T=u
o:X=r
Y=S
Z=j
aa=T
ab=0
p:x=ab
y=X
o=Y
k=Z
ac=aa
f:if x==0{goto q
}
t=y
i=k
r:if uint32(l2)<=uint32(i){goto s
}
aV=int32(*_i8(a,uint32(i)))
if-64<=aV{goto t
}
bG= *_i32(a,uint32(l0)+24)
a0=aV&63|bG<<6
*_i32(a,uint32(l0)+24)=a0
a1=1
a2=i+a1
D=t-a1
if D!=0{t=D
i=a2
goto r
}
*_i32(a,uint32(l0)+12)=o+1
bH= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bH+o<<2))=a0
a3=D
a4=a2
u:x=0
y=a3
k=a4
goto f
a:return b
d:b=E
goto a
l:G=0
*_u8(a,uint32(l0)+33)=uint8(G)
H= *_i32(a,uint32(l0)+16)
if H==G{E=F
goto d
}
a6= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l0)+12)
if uint32(a6)<uint32(I+J){goto v
}
K=I<<2
if K!=0{goto w
}
x:a9= *_i32(a,uint32(l0)+12)
ba= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=a9+ba
goto m
v:a7=1
*_u8(a,uint32(l0)+33)=uint8(a7)
b=15
goto a
w:a8= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,a8+J<<2,H,K)
goto x
g:X=V
Y=n
Z=W
aa=s
ab=1
goto p
y:bg=0
*_u8(a,uint32(l0)+44)=uint8(bg)
bh= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=v&63|bh<<6
U=1
V=r-U
W=j+U
goto g
n:if uint32(l2)<=uint32(j){goto z
}
n= *_i32(a,uint32(l0)+12)
s= *_i32(a,uint32(l0)+8)
if uint32(s)<=uint32(n){E=15
goto d
}
N=0
*_i32(a,uint32(l0)+40)=N
O=int32(*_u8(a,uint32(l0)+44))
if O==N{V=r
W=j
goto g
}
v=int32(*_u8(a,uint32(j)))
if uint32(O)<=uint32(v){goto A
}
B:w=0
*_i32(a,uint32(l0)+40)=w
*_u8(a,uint32(l0)+44)=uint8(w)
P= *_i32(a,uint32(l0)+16)
if P==w{goto C
}
Q= *_i32(a,uint32(l0)+20)
if uint32(s)<uint32(Q+n){goto D
}
R=Q<<2
if R!=0{goto E
}
F:be= *_i32(a,uint32(l0)+12)
bf= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=be+bf
S=n
T=s
goto o
z:L=14
*_i32(a,uint32(l0)+36)=L
E=L
goto d
A:bb=int32(*_u8(a,uint32(l0)+45))
if uint32(v)<=uint32(bb){goto y
}
goto B
C:b=1
goto a
D:bc=1
*_u8(a,uint32(l0)+33)=uint8(bc)
*_i32(a,uint32(l1))=j
b=15
goto a
E:bd= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bd+n<<2,P,R)
goto F
G: *_i32(a,uint32(l1))=d
b=15
goto a
e:goto G
q:if uint32(k)<uint32(l2){goto H
}
aT=k
I: *_i32(a,uint32(l1))=aT
b=0
goto a
H:bi= *_i32(a,uint32(l0)+12)
c=bi
d=k
J:e= *_i32(a,uint32(l0)+8)
if uint32(e)<=uint32(c){goto e
}
f=d+1
l=int32(*_i8(a,uint32(d)))
g=l&255
if 0<=l{goto K
}
if uint32(l)<=4294967263{goto L
}
if uint32(l)<=4294967279{goto M
}
if uint32(l)<=4294967284{goto N
}
aO= *_i32(a,uint32(l0)+16)
if aO==0{goto O
}
aP= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(aP+c){goto e
}
aQ=aP<<2
if aQ!=0{goto P
}
Q:bA= *_i32(a,uint32(l0)+12)
bB= *_i32(a,uint32(l0)+20)
aR=bA+bB
*_i32(a,uint32(l0)+12)=aR
h=aR
b:if l2!=f{c=h
d=f
goto J
}
aT=l2
goto I
K:ad=c+1
*_i32(a,uint32(l0)+12)=ad
bj= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bj+c<<2))=g
h=ad
goto b
c:x=1
y=p
o=c
k=q
ac=e
goto f
L:if!(uint32(l)<=4294967233){*_i32(a,uint32(l0)+24)=g&31
ai=1
p=ai
q=d+ai
goto c
}
ae= *_i32(a,uint32(l0)+16)
if ae==0{goto R
}
af= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(af+c){goto e
}
ag=af<<2
if ag!=0{goto S
}
T:bl= *_i32(a,uint32(l0)+12)
bm= *_i32(a,uint32(l0)+20)
ah=bl+bm
*_i32(a,uint32(l0)+12)=ah
h=ah
goto b
R:b=1
goto a
S:bk= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bk+c<<2,ae,ag)
goto T
h:p=aS
q=d+1
goto c
M: *_i32(a,uint32(l0)+24)=g&15
if l2==f{goto U
}
switch g-224{case 0:goto V
default:aS=2
goto h
case 13:goto W
}
U:switch g-224{case 0:aj=160
ak=191
goto i
default:case 13:goto X
}
Y: *_i32(a,uint32(l1))=d+1
al=14
*_i32(a,uint32(l0)+36)=al
*_i32(a,uint32(l0)+40)=2
b=al
goto a
i: *_u8(a,uint32(l0)+45)=uint8(ak)
*_u8(a,uint32(l0)+44)=uint8(aj)
goto Y
X:aj=128
ak=159
goto i
W:as=int32(*_i8(a,uint32(f)))
if-96<=as{goto Z
}
*_i32(a,uint32(l0)+24)=as&31|832
p=1
q=d+2
goto c
V:am=int32(*_u8(a,uint32(f)))
if!(uint32((am- -64)&255)<=223){*_i32(a,uint32(l0)+24)=am&63
p=1
q=d+2
goto c
}
z=0
*_i32(a,uint32(l0)+40)=z
*_u8(a,uint32(l0)+44)=uint8(z)
an= *_i32(a,uint32(l0)+16)
if an==z{goto aa
}
ao= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(ao+c){goto ab
}
aq=ao<<2
if aq!=0{goto ac
}
ad:bo= *_i32(a,uint32(l0)+12)
bp= *_i32(a,uint32(l0)+20)
ar=bo+bp
*_i32(a,uint32(l0)+12)=ar
h=ar
goto b
aa:b=1
goto a
ab:ap=1
*_u8(a,uint32(l0)+33)=uint8(ap)
*_i32(a,uint32(l1))=d+ap
b=15
goto a
ac:bn= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bn+c<<2,an,aq)
goto ad
Z:A=0
*_i32(a,uint32(l0)+40)=A
*_u8(a,uint32(l0)+44)=uint8(A)
at= *_i32(a,uint32(l0)+16)
if at==A{goto ae
}
au= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(au+c){goto af
}
aw=au<<2
if aw!=0{goto ag
}
ah:br= *_i32(a,uint32(l0)+12)
bs= *_i32(a,uint32(l0)+20)
ax=br+bs
*_i32(a,uint32(l0)+12)=ax
h=ax
goto b
ae:b=1
goto a
af:av=1
*_u8(a,uint32(l0)+33)=uint8(av)
*_i32(a,uint32(l1))=d+av
b=15
goto a
ag:bq= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bq+c<<2,at,aw)
goto ah
N: *_i32(a,uint32(l0)+24)=g&7
if l2==f{goto ai
}
switch g-240{case 0:goto aj
default:aS=3
goto h
case 4:goto ak
}
ai:switch g-240{case 0:ay=144
az=191
goto j
default:case 4:goto al
}
am: *_i32(a,uint32(l1))=d+1
aA=14
*_i32(a,uint32(l0)+36)=aA
*_i32(a,uint32(l0)+40)=3
b=aA
goto a
j: *_u8(a,uint32(l0)+45)=uint8(az)
*_u8(a,uint32(l0)+44)=uint8(ay)
goto am
al:ay=128
az=143
goto j
k:aN=2
p=aN
q=d+aN
goto c
ak:aH=int32(*_i8(a,uint32(f)))
if-112<=aH{goto an
}
*_i32(a,uint32(l0)+24)=aH&15|256
goto k
aj:aB=int32(*_u8(a,uint32(f)))
if!(uint32((aB- -64)&255)<=207){*_i32(a,uint32(l0)+24)=aB&63
goto k
}
B=0
*_i32(a,uint32(l0)+40)=B
*_u8(a,uint32(l0)+44)=uint8(B)
aC= *_i32(a,uint32(l0)+16)
if aC==B{goto ao
}
aD= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(aD+c){goto ap
}
aF=aD<<2
if aF!=0{goto aq
}
ar:bu= *_i32(a,uint32(l0)+12)
bv= *_i32(a,uint32(l0)+20)
aG=bu+bv
*_i32(a,uint32(l0)+12)=aG
h=aG
goto b
ao:b=1
goto a
ap:aE=1
*_u8(a,uint32(l0)+33)=uint8(aE)
*_i32(a,uint32(l1))=d+aE
b=15
goto a
aq:bt= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bt+c<<2,aC,aF)
goto ar
an:C=0
*_i32(a,uint32(l0)+40)=C
*_u8(a,uint32(l0)+44)=uint8(C)
aI= *_i32(a,uint32(l0)+16)
if aI==C{goto as
}
aJ= *_i32(a,uint32(l0)+20)
if uint32(e)<uint32(aJ+c){goto at
}
aL=aJ<<2
if aL!=0{goto au
}
av:bx= *_i32(a,uint32(l0)+12)
by= *_i32(a,uint32(l0)+20)
aM=bx+by
*_i32(a,uint32(l0)+12)=aM
h=aM
goto b
as:b=1
goto a
at:aK=1
*_u8(a,uint32(l0)+33)=uint8(aK)
*_i32(a,uint32(l1))=d+aK
b=15
goto a
au:bw= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bw+c<<2,aI,aL)
goto av
O:b=1
goto a
P:bz= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bz+c<<2,aO,aQ)
goto Q
s: *_i32(a,uint32(l1))=i
aU=14
*_i32(a,uint32(l0)+36)=aU
*_i32(a,uint32(l0)+40)=t
b=aU
goto a
t:aW=0
*_i32(a,uint32(l0)+40)=aW
aX= *_i32(a,uint32(l0)+16)
if aX==aW{goto aw
}
aY= *_i32(a,uint32(l0)+20)
if uint32(ac)<uint32(aY+o){goto ax
}
aZ=aY<<2
if aZ!=0{goto ay
}
az:bE= *_i32(a,uint32(l0)+12)
bF= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bE+bF
a3=t
a4=i
goto u
aw:b=1
goto a
ax:bC=1
*_u8(a,uint32(l0)+33)=uint8(bC)
*_i32(a,uint32(l1))=i
b=15
goto a
ay:bD= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bD+o<<2,aX,aZ)
goto az
}
func Fn3950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
*_i32(a,uint32(l1))=l2
return 1
}
func Fn3954(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var b,aw,bf,ax,ay,bg,az,aA,bh,aB,bi,bj,bk,Y,bl,j int32
var r,w,s,t,Z,bm,bn,aa,bo,bp,aC,bq,aD,br,bs,bt int32
var aE,aF,x,y,z,A,B,C,D,E,F,u,g,d,ab,f int32
var G,e,H,k,ac,o,ad,P,ae,p,I,h,J,K,af,bu int32
var aG,aH,aI,aJ,ag,Q,ah,aK,aL,bv,ai,aM,aN,bw,bx,aO int32
var aP,by,aQ,aR,bz,aS,bA,bB,bC,aT,v,aj,i,aU,ak,bD int32
var aV,aW,aX,bE,aY,bF,bG,bH,aZ,bI,a0,bJ,bK,bL,a1,bM int32
var bN,bO,al,a2,bP,a3,bQ,bR,bS,R,am,a4,an,bT,ao,ap int32
var aq,ar,bU,bV,bW,as,a5,q,L,S,N,T,U,bX,V,a6 int32
var W,X,a7,a8,at,au,bY,av,a9,ba,bb,bZ,b0,b1,bc,b2 int32
var l,n,O,bd,be,c int32
b=0
*_i32(a,uint32(l0)+36)=b
aw=1
bf=int32(*_u8(a,uint32(l0)+33))
if bf==aw{goto m
}
n:Y=int32(*_u8(a,uint32(l0)+40))
if Y!=0{goto o
}
x=b
y=b
z=b
A=b
B=b
C=b
D=b
E=b
F=2
e:g=F
ab=x
G=y
H=z
ac=A
ad=B
ae=Y
I=C
J=D
af=E
u=g
d=ab
f=G
e=H
k=ac
o=ad
P=ae
p=I
h=J
K=af
c:switch u{case 0:goto p
case 1:goto q
case 2:goto r
case 3:goto s
default:}
v=K+1
*_i32(a,uint32(l1))=v
aj=int32(*_u8(a,uint32(K)))
i=base.I32_extend8_s(aj)
if uint32((aj-58)&255)<=245{goto t
}
if l2!=v{goto u
}
bd=i
v: *_u8(a,uint32(l0)+41)=uint8(bd)
*_u8(a,uint32(l0)+40)=uint8(P)
w:be=14
*_i32(a,uint32(l0)+36)=be
c=be
a:return c
d:c=O
goto a
m:ax=0
*_u8(a,uint32(l0)+33)=uint8(ax)
ay= *_i32(a,uint32(l0)+16)
if ay==ax{O=aw
goto d
}
bg= *_i32(a,uint32(l0)+8)
az= *_i32(a,uint32(l0)+20)
aA= *_i32(a,uint32(l0)+12)
if uint32(bg)<uint32(az+aA){goto x
}
aB=az<<2
if aB!=0{goto y
}
z:bj= *_i32(a,uint32(l0)+12)
bk= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bj+bk
goto n
x:bh=1
*_u8(a,uint32(l0)+33)=uint8(bh)
c=15
goto a
y:bi= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bi+aA<<2,ay,aB)
goto z
A:x=j
y=t
z=s
A=b
B=r
C=b
D=b
E=bs
F=4
goto e
i:x=j
y=aE
z=s
A=aF
B=r
C=b
D=b
E=b
F=3
goto e
o:bl= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(bl){goto w
}
j= *_i32(a,uint32(l0)+12)
r= *_i32(a,uint32(l0)+8)
if uint32(r)<=uint32(j){O=15
goto d
}
w=l0+40
s=int32(*_u8(a,uint32(l0)+41))
t=int32(*_u8(a,uint32(l0)+42))
if t!=0{goto B
}
if s!=0{goto C
}
aD=0
*_u8(a,uint32(l0)+40)=uint8(aD)
br=int32(*_u8(a,uint32(l0)+32))
if br==aD{goto D
}
bt=0
*_u8(a,uint32(l0)+32)=uint8(bt)
aE=Y
aF=j
goto i
B:Z=0
*_u8(a,uint32(w)+2)=uint8(Z)
*_u16(a,uint32(w))=uint16(Z)
bm=int32(*_u8(a,uint32(l0)+32))
if bm==Z{goto E
}
aa=j+1
*_i32(a,uint32(l0)+12)=aa
bo= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bo+j<<2))=s
if aa==r{goto F
}
bp=0
*_u8(a,uint32(l0)+32)=uint8(bp)
aE=t
aF=aa
goto i
E:bn= *_i32(a,uint32(l1))
x=j
y=t
z=s
A=b
B=r
C=bn
D=b
E=b
F=0
goto e
F: *_u8(a,uint32(w))=uint8(t)
c=15
goto a
C:aC=0
*_u8(a,uint32(w)+2)=uint8(aC)
*_u16(a,uint32(w))=uint16(aC)
bq= *_i32(a,uint32(l1))
x=j
y=t
z=s
A=b
B=r
C=b
D=bq
E=b
F=1
goto e
D:bs= *_i32(a,uint32(l1))
goto A
b:g=2
H=l
J=n
u=g
e=H
h=J
goto c
j: *_i32(a,uint32(l0)+12)=d+1
b2= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b2+d<<2))=bc
l=e
n=h
goto b
k:a9= *_i32(a,uint32(l0)+16)
if a9==0{goto G
}
ba= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(ba+d){goto H
}
bb=ba<<2
if bb!=0{goto I
}
J:b0= *_i32(a,uint32(l0)+12)
b1= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=b0+b1
l=e
n=h
goto b
f:bY= *_i32(a,uint32(at<<3)+uint32(_consts[2]))
av=bY+(q-au)
*_i32(a,uint32(l0)+24)=av
if av!=2097151{bc=av
goto j
}
goto k
g:at=N
au=T
goto f
u:g=1
H=i
J=v
u=g
e=H
h=J
goto c
K:g=0
G=ah
I=Q
u=g
f=G
p=I
goto c
L:a8=14
*_i32(a,uint32(l0)+36)=a8
*_u8(a,uint32(l0)+40)=uint8(f)
O=a8
goto d
M: *_i32(a,uint32(l1))=p+1
bW=int32(*_u8(a,uint32(p)))
as=255
a5=bW+(P&as*12600+e&as*1260+f&as*10)
q=a5-1687218
if base.B2i32(uint32(q)<=1237575)&base.B2i32(149580<uint32(a5-1726637))==0{goto N
}
if q!=7457{goto O
}
a7=59335
*_i32(a,uint32(l0)+24)=a7
bc=a7
goto j
P:bU=0
*_u16(a,uint32(l0)+41)=uint16(bU)
*_u8(a,uint32(l0)+40)=uint8(f)
bV=1
*_u8(a,uint32(l0)+32)=uint8(bV)
c=15
goto a
h:g=3
G=ao
ac=ap
ad=aq
I=ar
u=g
f=G
k=ac
o=ad
p=I
goto c
Q:a3=aI<<2
if a3!=0{goto R
}
S:bR= *_i32(a,uint32(l0)+12)
bS= *_i32(a,uint32(l0)+20)
R=bR+bS
*_i32(a,uint32(l0)+12)=R
am= *_i32(a,uint32(l0)+8)
if uint32(am)<=uint32(R){goto T
}
an=R+1
*_i32(a,uint32(l0)+12)=an
bT= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bT+R<<2))=e&255
if uint32(am)<=uint32(an){goto P
}
ao=f
ap=an
aq=am
ar=p
goto h
U:if l2!=Q{goto K
}
*_u8(a,uint32(l0)+42)=uint8(ah)
bd=e
goto v
V:a1=aL<<2
if a1!=0{goto W
}
X:bN= *_i32(a,uint32(l0)+12)
bO= *_i32(a,uint32(l0)+20)
al=bN+bO
*_i32(a,uint32(l0)+12)=al
a2= *_i32(a,uint32(l0)+8)
if uint32(al)<uint32(a2){goto Y
}
*_u8(a,uint32(l0)+40)=uint8(e)
bP=1
*_u8(a,uint32(l0)+32)=uint8(bP)
c=15
goto a
s:if 0<=base.I32_extend8_s(f){goto Z
}
aO=255
aP=f&aO
if aP!=aO{goto aa
}
aQ= *_i32(a,uint32(l0)+16)
if aQ==0{goto ab
}
aR= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(aR+k){goto ac
}
aS=aR<<2
if aS!=0{goto ad
}
ae:bB= *_i32(a,uint32(l0)+12)
bC= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bB+bC
l=e
n=h
goto b
r:ai= *_i32(a,uint32(l1))
if uint32(l2)<=uint32(ai){goto af
}
aM= *_i32(a,uint32(l0)+12)
aN= *_i32(a,uint32(l0)+8)
if uint32(aN)<=uint32(aM){goto ag
}
*_i32(a,uint32(l1))=ai+1
bw=int32(*_u8(a,uint32(ai)))
ao=bw
ap=aM
aq=aN
ar=p
goto h
q:ag=1
Q=h+ag
*_i32(a,uint32(l1))=Q
ah=int32(*_u8(a,uint32(h)))
if 129<uint32((ah+ag)&255){goto U
}
*_i32(a,uint32(l1))=h
aK= *_i32(a,uint32(l0)+16)
if aK==0{O=ag
goto d
}
aL= *_i32(a,uint32(l0)+20)
if uint32(aL+d)<=uint32(o){goto V
}
*_u8(a,uint32(l0)+40)=uint8(e)
bv=257
*_u16(a,uint32(l0)+32)=uint16(bv)
c=15
goto a
p:bu=int32(*_u8(a,uint32(p)))
if 245<uint32((bu-58)&255){goto M
}
aG=1
*_u8(a,uint32(l0)+32)=uint8(aG)
aH= *_i32(a,uint32(l0)+16)
if aH==0{O=aG
goto d
}
aI= *_i32(a,uint32(l0)+20)
if uint32(aI+d)<=uint32(o){goto Q
}
*_u8(a,uint32(l0)+42)=uint8(f)
*_u8(a,uint32(l0)+41)=uint8(e)
aJ=1
*_u8(a,uint32(l0)+40)=uint8(aJ)
*_u8(a,uint32(l0)+33)=uint8(aJ)
c=15
goto a
af:c=0
goto a
ag:c=15
goto a
Z: *_i32(a,uint32(l0)+12)=k+1
bx= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bx+k<<2))=f&255
l=e
n=h
goto b
ah:aT= *_i32(a,uint32(l1))
if aT==l2{goto L
}
g=4
ab=k
ae=f
af=aT
u=g
d=ab
P=ae
K=af
goto c
aa:if aP!=128{goto ah
}
*_i32(a,uint32(l0)+12)=k+1
by= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(by+k<<2))=8364
l=e
n=h
goto b
ab:c=1
goto a
ac:bz= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=bz-1
c=15
goto a
ad:bA= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bA+k<<2,aQ,aS)
goto ae
t:if-1<=i{goto ai
}
aj:if uint32(i)<127{goto ak
}
aU= -260
al:ak= *_i32(a,uint32(P&255*760+aU+aj<<2)+uint32(_consts[3]))
*_i32(a,uint32(l0)+24)=ak
if ak!=2097151{goto am
}
if 0<=i{goto an
}
ao:aV= *_i32(a,uint32(l0)+16)
if aV==0{c=1
goto a
}
aZ= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(aZ+d){goto ap
}
a0=aZ<<2
if a0!=0{goto aq
}
ar:bK= *_i32(a,uint32(l0)+12)
bL= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bK+bL
l=i
n=v
goto b
as:if 0<=i{goto at
}
au:aW= *_i32(a,uint32(l0)+16)
if aW==0{goto av
}
aX= *_i32(a,uint32(l0)+20)
if uint32(o)<uint32(aX+d){goto aw
}
aY=aX<<2
if aY!=0{goto ax
}
ay:bG= *_i32(a,uint32(l0)+12)
bH= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=bG+bH
l=i
n=v
goto b
ai:if 62<uint32((i+-64)&255){goto as
}
goto aj
ak:aU= -256
goto al
am: *_i32(a,uint32(l0)+12)=d+1
bD= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bD+d<<2))=ak
l=i
n=v
goto b
an: *_i32(a,uint32(l1))=K
goto ao
at: *_i32(a,uint32(l1))=K
goto au
av:c=1
goto a
aw:bE=1
*_u8(a,uint32(l0)+33)=uint8(bE)
c=15
goto a
ax:bF= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bF+d<<2,aW,aY)
goto ay
ap:bI=1
*_u8(a,uint32(l0)+33)=uint8(bI)
c=15
goto a
aq:bJ= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bJ+d<<2,aV,a0)
goto ar
W:bM= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bM+d<<2,aK,a1)
goto X
Y:ao=e
ap=al
aq=a2
ar=Q
goto h
R:bQ= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bQ+d<<2,aH,a3)
goto S
T: *_u8(a,uint32(l0)+42)=uint8(f)
*_u8(a,uint32(l0)+41)=uint8(e)
a4=1
*_u8(a,uint32(l0)+40)=uint8(a4)
*_u8(a,uint32(l0)+32)=uint8(a4)
c=15
goto a
N: *_i32(a,uint32(l0)+24)=2097151
goto k
O:L=207
S=0
az:N=int32(uint32(L-S)>>1)+S
T= *_i32(a,uint32(N<<3)+uint32(_consts[4]))
if uint32(T)<uint32(q){goto aA
}
if uint32(T)<=uint32(q){goto g
}
V=N-1
if V==0{goto g
}
a6= *_i32(a,uint32(V<<3)+uint32(_consts[4]))
if uint32(a6)<=uint32(q){at=V
au=a6
goto f
}
W=V
X=S
l:if uint32(X)<uint32(W){L=W
S=X
goto az
}
at=N
au=T
goto f
aA:U=N+1
if uint32(L)<=uint32(U){W=L
X=U
goto l
}
bX= *_i32(a,uint32(U<<3)+uint32(_consts[4]))
if uint32(q)<uint32(bX){goto g
}
W=L
X=U
goto l
G:c=1
goto a
H:c=15
goto a
I:bZ= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,bZ+d<<2,a9,bb)
goto J
}
func Fn3973(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,g,ad,s,t,ae,u,v,af,w,ag,ah,ai,x,y,z int32
var A,B,C,D,E,h,k,l,i,n,F,G,b,d,e,aj int32
var f,H,I,J,K,ak,L,N,O,P,Q,al,am,an,o,R int32
var p,ao,S,j,T,U,V,W,X,Y,ap,Z,aq,ar,as,at int32
var q,aa,ab,ac,c int32
r=1
g=0
*_i32(a,uint32(l0)+36)=g
ad=int32(*_u8(a,uint32(l0)+33))
if ad==r{goto g
}
h:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l0)+40)
if y!=0{goto i
}
B=g
C=g
D=g
E=0
j:h=x
k=E
l=B
i=C
n=D
c:if k==0{goto k
}
b=l
d=n
l:e= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=e+1
aj=int32(*_u8(a,uint32(e)))
f=i<<8|aj
H= *_i32(a,uint32(l0)+28)
if H==0{goto m
}
I=f-56320
if uint32(I)<=1023{goto n
}
L=0
*_i32(a,uint32(l0)+28)=L
*_i32(a,uint32(l1))=e
N= *_i32(a,uint32(l0)+16)
if N==L{goto o
}
O= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(O+b){goto p
}
Q=O<<2
if Q!=0{goto q
}
r:am= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(l0)+20)
o=am+an
*_i32(a,uint32(l0)+12)=o
R= *_i32(a,uint32(l0)+8)
if uint32(o)<uint32(R){b=o
d=R
goto l
}
*_i32(a,uint32(l0)+40)=i+1
c=15
a:return c
d:ac=14
*_i32(a,uint32(l0)+36)=ac
c=ac
goto a
e:c=ab
goto a
g:s=0
*_u8(a,uint32(l0)+33)=uint8(s)
t= *_i32(a,uint32(l0)+16)
if t==s{ab=r
goto e
}
ae= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l0)+12)
if uint32(ae)<uint32(u+v){goto s
}
w=u<<2
if w!=0{goto t
}
u:ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ah+ai
goto h
s:af=1
*_u8(a,uint32(l0)+33)=uint8(af)
c=15
goto a
t:ag= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ag+v<<2,t,w)
goto u
v:B=z
C=y-1
D=A
E=1
goto j
i:if uint32(l2)<=uint32(x){goto d
}
z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
if!(uint32(A)<=uint32(z)){*_i32(a,uint32(l0)+40)=0
goto v
}
c=15
goto a
w:aa=14
*_i32(a,uint32(l0)+36)=aa
*_i32(a,uint32(l0)+40)=W+1
ab=aa
goto e
b:h=q
k=0
l=b
n=d
goto c
x:X= *_i32(a,uint32(l0)+16)
if X==0{goto y
}
Y= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(Y+b){goto z
}
Z=Y<<2
if Z!=0{goto A
}
B:ar= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ar+as
at= *_i32(a,uint32(l1))
q=at
goto b
f:V=j+1
*_i32(a,uint32(l1))=V
W=int32(*_u8(a,uint32(j)))
if uint32(l2)<=uint32(V){goto w
}
h=j
k=1
l=T
i=W
n=U
goto c
k:if uint32(l2)<=uint32(h){goto C
}
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
if uint32(F)<uint32(G){j=h
T=F
U=G
goto f
}
c=15
goto a
C:c=0
goto a
m:p=e+1
if f&-2048!=55296{goto D
}
S=56320
if f&S==S{goto x
}
*_i32(a,uint32(l0)+28)=f
if uint32(l2)<=uint32(p){goto d
}
j=p
T=b
U=d
goto f
n: *_i32(a,uint32(l0)+28)=0
J=H<<10+I-56557568
*_i32(a,uint32(l0)+24)=J
K=1
*_i32(a,uint32(l0)+12)=b+K
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ak+b<<2))=J
q=e+K
goto b
o:c=1
goto a
p:P=1
*_u8(a,uint32(l0)+33)=uint8(P)
*_i32(a,uint32(l0)+40)=i+P
c=15
goto a
q:al= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,al+b<<2,N,Q)
goto r
D: *_i32(a,uint32(l0)+12)=b+1
ao= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ao+b<<2))=f
q=p
goto b
y:c=1
goto a
z:ap=1
*_u8(a,uint32(l0)+33)=uint8(ap)
c=15
goto a
A:aq= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aq+b<<2,X,Z)
goto B
}
func Fn3975(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,r,ad,s,t,ae,u,v,af,w,ag,ah,ai,x,y,z int32
var A,B,C,D,E,h,k,l,i,n,F,G,b,d,e,aj int32
var f,H,I,J,K,ak,L,N,O,P,Q,al,am,an,o,R int32
var p,ao,S,j,T,U,V,W,X,Y,ap,Z,aq,ar,as,at int32
var q,aa,ab,ac,c int32
g=0
*_i32(a,uint32(l0)+36)=g
r=1
ad=int32(*_u8(a,uint32(l0)+33))
if ad==r{goto g
}
h:x= *_i32(a,uint32(l1))
y= *_i32(a,uint32(l0)+40)
if y!=0{goto i
}
B=g
C=g
D=g
E=0
j:h=x
k=E
l=B
i=C
n=D
c:if k==0{goto k
}
b=l
d=n
l:e= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=e+1
aj=int32(*_u8(a,uint32(e)))
f=aj<<8+i
H= *_i32(a,uint32(l0)+28)
if H==0{goto m
}
I=f-56320
if uint32(I)<=1023{goto n
}
L=0
*_i32(a,uint32(l0)+28)=L
*_i32(a,uint32(l1))=e
N= *_i32(a,uint32(l0)+16)
if N==L{goto o
}
O= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(O+b){goto p
}
Q=O<<2
if Q!=0{goto q
}
r:am= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(l0)+20)
o=am+an
*_i32(a,uint32(l0)+12)=o
R= *_i32(a,uint32(l0)+8)
if uint32(o)<uint32(R){b=o
d=R
goto l
}
*_i32(a,uint32(l0)+40)=i+1
c=15
a:return c
d:ac=14
*_i32(a,uint32(l0)+36)=ac
c=ac
goto a
e:c=ab
goto a
g:s=0
*_u8(a,uint32(l0)+33)=uint8(s)
t= *_i32(a,uint32(l0)+16)
if t==s{ab=r
goto e
}
ae= *_i32(a,uint32(l0)+8)
u= *_i32(a,uint32(l0)+20)
v= *_i32(a,uint32(l0)+12)
if uint32(ae)<uint32(u+v){goto s
}
w=u<<2
if w!=0{goto t
}
u:ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ah+ai
goto h
s:af=1
*_u8(a,uint32(l0)+33)=uint8(af)
c=15
goto a
t:ag= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ag+v<<2,t,w)
goto u
v:B=z
C=y-1
D=A
E=1
goto j
i:if uint32(l2)<=uint32(x){goto d
}
z= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
if!(uint32(A)<=uint32(z)){*_i32(a,uint32(l0)+40)=0
goto v
}
c=15
goto a
w:aa=14
*_i32(a,uint32(l0)+36)=aa
*_i32(a,uint32(l0)+40)=W+1
ab=aa
goto e
b:h=q
k=0
l=b
n=d
goto c
x:X= *_i32(a,uint32(l0)+16)
if X==0{goto y
}
Y= *_i32(a,uint32(l0)+20)
if uint32(d)<uint32(Y+b){goto z
}
Z=Y<<2
if Z!=0{goto A
}
B:ar= *_i32(a,uint32(l0)+12)
as= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ar+as
at= *_i32(a,uint32(l1))
q=at
goto b
f:V=j+1
*_i32(a,uint32(l1))=V
W=int32(*_u8(a,uint32(j)))
if uint32(l2)<=uint32(V){goto w
}
h=j
k=1
l=T
i=W
n=U
goto c
k:if uint32(l2)<=uint32(h){goto C
}
F= *_i32(a,uint32(l0)+12)
G= *_i32(a,uint32(l0)+8)
if uint32(F)<uint32(G){j=h
T=F
U=G
goto f
}
c=15
goto a
C:c=0
goto a
m:p=e+1
if f&-2048!=55296{goto D
}
S=56320
if f&S==S{goto x
}
*_i32(a,uint32(l0)+28)=f
if uint32(l2)<=uint32(p){goto d
}
j=p
T=b
U=d
goto f
n: *_i32(a,uint32(l0)+28)=0
J=H<<10+I-56557568
*_i32(a,uint32(l0)+24)=J
K=1
*_i32(a,uint32(l0)+12)=b+K
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ak+b<<2))=J
q=e+K
goto b
o:c=1
goto a
p:P=1
*_u8(a,uint32(l0)+33)=uint8(P)
*_i32(a,uint32(l0)+40)=i+P
c=15
goto a
q:al= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,al+b<<2,N,Q)
goto r
D: *_i32(a,uint32(l0)+12)=b+1
ao= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ao+b<<2))=f
q=p
goto b
y:c=1
goto a
z:ap=1
*_u8(a,uint32(l0)+33)=uint8(ap)
c=15
goto a
A:aq= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aq+b<<2,X,Z)
goto B
}
func Fn3989(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,u,k,v,l,P,w,Q,R,S,g,d,h,e,n,o int32
var T,U,x,y,z,A,p,q,V,W,B,C,D,E,F,G int32
var b,c,r,i,H,X,I,J,s,K,L,f,N,O,t int32
j= *_i32(a,uint32(l0)+40)
if j!=0{goto f
}
g= *_i32(a,uint32(l1))
d=g+1
*_i32(a,uint32(l1))=d
h=int32(*_i8(a,uint32(g)))
e=h&255
if 0<=h{N=e
goto g
}
if uint32(h)<=4294967263{goto h
}
if uint32(h)<=4294967279{goto i
}
if 4294967284<uint32(h){goto d
}
p=e&7
*_i32(a,uint32(l0)+24)=p
if l2==d{goto j
}
switch e-240{case 0:goto k
default:b=d
c=3
case 4:goto l
}
a:if uint32(b)<uint32(l2){goto m
}
K=b
L=c
n: *_i32(a,uint32(l1))=K
f=L
c: *_i32(a,uint32(l0)+40)=f
N=3145727
g:t=N
e:return t
d:t=2097151
goto e
b:O=0
*_i32(a,uint32(l0)+40)=O
*_u8(a,uint32(l0)+44)=uint8(O)
goto d
f:u=0
*_i32(a,uint32(l0)+40)=u
k= *_i32(a,uint32(l1))
v=int32(*_u8(a,uint32(l0)+44))
if v==u{b=k
c=j
goto a
}
l=int32(*_u8(a,uint32(k)))
if uint32(l)<uint32(v){goto b
}
P=int32(*_u8(a,uint32(l0)+45))
if uint32(P)<uint32(l){goto b
}
w=1
*_i32(a,uint32(l1))=k+w
Q=0
*_u8(a,uint32(l0)+44)=uint8(Q)
R= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=l&63|R<<6
S= *_i32(a,uint32(l1))
b=S
c=j-w
goto a
h:if uint32(h)<4294967234{goto d
}
*_i32(a,uint32(l0)+24)=e&31
b=d
c=1
goto a
i:n=e&15
*_i32(a,uint32(l0)+24)=n
if l2==d{goto o
}
switch e-224{case 0:goto p
default:b=d
c=2
goto a
case 13:goto q
}
o:o=2
switch e-224{case 0:goto r
default:f=o
goto c
case 13:}
U=40832
*_u16(a,uint32(l0)+44)=uint16(U)
f=o
goto c
r:T=49056
*_u16(a,uint32(l0)+44)=uint16(T)
f=o
goto c
q:z=int32(*_i8(a,uint32(d)))
if-97<z{goto b
}
A=g+2
*_i32(a,uint32(l1))=A
*_i32(a,uint32(l0)+24)=z&31|n<<6
b=A
c=1
goto a
p:x=int32(*_u8(a,uint32(d)))
if uint32((x- -64)&255)<224{goto b
}
y=g+2
*_i32(a,uint32(l1))=y
*_i32(a,uint32(l0)+24)=x&63|n<<6
b=y
c=1
goto a
j:q=3
switch e-240{case 0:goto s
default:f=q
goto c
case 4:}
W=36736
*_u16(a,uint32(l0)+44)=uint16(W)
f=q
goto c
s:V=49040
*_u16(a,uint32(l0)+44)=uint16(V)
f=q
goto c
l:E=int32(*_i8(a,uint32(d)))
if-113<E{goto b
}
F=2
G=g+F
*_i32(a,uint32(l1))=G
*_i32(a,uint32(l0)+24)=E&15|p<<6
b=G
c=F
goto a
k:B=int32(*_u8(a,uint32(d)))
if uint32((B- -64)&255)<208{goto b
}
C=2
D=g+C
*_i32(a,uint32(l1))=D
*_i32(a,uint32(l0)+24)=B&63|p<<6
b=D
c=C
goto a
m:r=c-1
i=b
t:H=int32(*_i8(a,uint32(i)))
if-64<=H{goto u
}
X= *_i32(a,uint32(l0)+24)
I=H&63|X<<6
*_i32(a,uint32(l0)+24)=I
if r==0{goto v
}
J=1
s=i+J
if s!=l2{r=r-J
i=s
goto t
}
K=s
L=b+c-l2
goto n
u: *_i32(a,uint32(l1))=i
goto b
v: *_i32(a,uint32(l1))=i+1
t=I
goto e
}
func Fn3991(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return 2097151
}
func Fn3995(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,g,k,x,y,Y,Z,K,aa,L,ab,ac,ad,N,ae,e int32
var O,P,l,n,z,A,f,Q,B,o,C,p,R,D,E,af int32
var S,q,F,T,G,ag,U,V,ah,H,W,c,h,r,i,s int32
var t,ai,u,X,v,w,I,J,aj,j,b int32
d=l0+40
g=int32(*_u8(a,uint32(l0)+40))
if g!=0{goto k
}
N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+1
ae=int32(*_u8(a,uint32(N)))
e=ae
l:if 0<=base.I32_extend8_s(e){goto m
}
O=e&255
if O==128{goto n
}
if O==255{goto d
}
P= *_i32(a,uint32(l1))
if P!=l2{l=P
n=e
goto e
}
*_u8(a,uint32(d))=uint8(e)
b=3145727
a:return b
b:b=j
goto a
o: *_i32(a,uint32(l1))=q+1
V=2097151
ah=int32(*_u8(a,uint32(q)))
H=255
W=ah+(T&H*12600+F&H*1260+G&H*10)
c=W-1687218
if 1237575<uint32(c){j=V
goto b
}
if uint32(W-1726637)<149581{j=V
goto b
}
if c==7457{goto p
}
h=207
r=0
q:i=int32(uint32(h-r)>>1)+r
s= *_i32(a,uint32(i<<3)+uint32(_consts[4]))
if uint32(s)<uint32(c){goto r
}
if uint32(s)<=uint32(c){goto c
}
u=i-1
if u==0{goto c
}
X= *_i32(a,uint32(u<<3)+uint32(_consts[4]))
if uint32(X)<=uint32(c){I=u
J=X
goto f
}
v=u
w=r
g:if uint32(w)<uint32(v){h=v
r=w
goto q
}
I=i
J=s
f:aj= *_i32(a,uint32(I<<3)+uint32(_consts[2]))
j=aj+(c-J)
goto b
d:b=2097151
goto a
h:ag=int32(*_u8(a,uint32(q)))
if 245<uint32((ag-58)&255){goto o
}
*_u8(a,uint32(l0)+42)=uint8(G)
*_u8(a,uint32(l0)+41)=uint8(F)
U=1
*_u8(a,uint32(l0)+40)=uint8(U)
*_u8(a,uint32(l0)+32)=uint8(U)
goto d
i: *_u8(a,uint32(l0)+40)=uint8(S)
b=3145727
goto a
j:R=1
D=p+R
*_i32(a,uint32(l1))=D
E=int32(*_u8(a,uint32(p)))
if uint32((E+R)&255)<=129{goto s
}
if l2!=D{q=D
F=o
T=C
G=E
goto h
}
*_u8(a,uint32(l0)+42)=uint8(E)
*_u8(a,uint32(l0)+41)=uint8(o)
S=C
goto i
e:z=l+1
*_i32(a,uint32(l1))=z
A=int32(*_u8(a,uint32(l)))
f=base.I32_extend8_s(A)
if uint32((A-58)&255)<=245{goto t
}
if l2!=z{goto u
}
*_u8(a,uint32(l0)+41)=uint8(f)
S=n
goto i
k:k=int32(*_u8(a,uint32(l0)+41))
x=int32(*_u8(a,uint32(l0)+42))
if x!=0{goto v
}
if k!=0{goto w
}
L=0
*_u8(a,uint32(l0)+40)=uint8(L)
ab=int32(*_u8(a,uint32(l0)+32))
if ab==L{goto x
}
ad=0
*_u8(a,uint32(l0)+32)=uint8(ad)
e=g
goto l
v:y=0
*_u8(a,uint32(d)+2)=uint8(y)
*_u16(a,uint32(d))=uint16(y)
Y=int32(*_u8(a,uint32(l0)+32))
if Y!=y{*_u8(a,uint32(d))=uint8(x)
b=k
goto a
}
Z= *_i32(a,uint32(l1))
q=Z
F=k
T=g
G=x
goto h
w:K=0
*_u8(a,uint32(d)+2)=uint8(K)
*_u16(a,uint32(d))=uint16(K)
aa= *_i32(a,uint32(l1))
o=k
C=g
p=aa
goto j
x:ac= *_i32(a,uint32(l1))
l=ac
n=g
goto e
m:b=e&255
goto a
n:b=8364
goto a
t:if-1<=f{goto y
}
z:if uint32(f)<127{goto A
}
Q= -260
B:B= *_i32(a,uint32(n&255*760+Q+A<<2)+uint32(_consts[3]))
*_i32(a,uint32(l0)+24)=B
if B!=2097151{j=B
goto b
}
C:if f<0{j=2097151
goto b
}
*_i32(a,uint32(l1))=l
b=2097151
goto a
y:if 62<uint32((f+-64)&255){goto C
}
goto z
A:Q= -256
goto B
u:o=f
C=n
p=z
goto j
s: *_i32(a,uint32(l1))=p
af=1
*_u8(a,uint32(l0)+32)=uint8(af)
*_u8(a,uint32(l0)+40)=uint8(o)
b=2097151
goto a
p:b=59335
goto a
D:I=i
J=s
goto f
c:goto D
r:t=i+1
if uint32(h)<=uint32(t){v=h
w=t
goto g
}
ai= *_i32(a,uint32(t<<3)+uint32(_consts[4]))
if uint32(c)<uint32(ai){goto c
}
v=h
w=t
goto g
}
func Fn4030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,c,b,p,q,D,E,F,g,r,G,H,s,I,J,K int32
var h,i,L,N,t,O,u,v,P,w,Q,R,S,j,e,T int32
var U,x,V,k,l,W,y,X,Y,z,Z,aa,A,ab,n,B int32
var ac,ad,ae,o,C,d int32
f= *_i32(a,uint32(l1))
if uint32(f)<uint32(l2){goto c
}
C=f
d: *_i32(a,uint32(l1))=C
d=0
a:return d
c:c=f
e:b= *_i32(a,uint32(c))
if uint32(b)<=127{goto f
}
if uint32(b)<=2047{goto g
}
if uint32(b)<=65535{goto h
}
if uint32(b)<=1114111{goto i
}
*_i32(a,uint32(l1))=c
A= *_i32(a,uint32(l0)+16)
if A==0{goto j
}
ab= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+20)
B= *_i32(a,uint32(l0)+12)
if uint32(ab)<uint32(n+B){goto k
}
if n!=0{goto l
}
m:ad= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=ad+ae
b:o=c+4
if uint32(o)<uint32(l2){c=o
goto e
}
C=o
goto d
f:p= *_i32(a,uint32(l0)+12)
q=p+1
D= *_i32(a,uint32(l0)+8)
if!(uint32(D)<uint32(q)){*_i32(a,uint32(l0)+12)=q
E= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(E+p))=uint8(b)
goto b
}
*_i32(a,uint32(l1))=c
d=15
goto a
g:F= *_i32(a,uint32(l0)+8)
g= *_i32(a,uint32(l0)+12)
if!(uint32(F)<uint32(g+2)){r=1
*_i32(a,uint32(l0)+12)=g+r
G= *_i32(a,uint32(l0)+4)
H=int32(uint32(b)>>6)|192
*_u8(a,uint32(G+g))=uint8(H)
s= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=s+r
I= *_i32(a,uint32(l0)+4)
J=b&63|128
*_u8(a,uint32(s+I))=uint8(J)
goto b
}
*_i32(a,uint32(l1))=c
d=15
goto a
h:K= *_i32(a,uint32(l0)+8)
h= *_i32(a,uint32(l0)+12)
if!(uint32(K)<uint32(h+3)){i=1
*_i32(a,uint32(l0)+12)=h+i
L= *_i32(a,uint32(l0)+4)
N=int32(uint32(b)>>12)|224
*_u8(a,uint32(L+h))=uint8(N)
t= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=t+i
O= *_i32(a,uint32(l0)+4)
u=63
v=128
P=int32(uint32(b)>>6)&u|v
*_u8(a,uint32(t+O))=uint8(P)
w= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=w+i
Q= *_i32(a,uint32(l0)+4)
R=b&u|v
*_u8(a,uint32(w+Q))=uint8(R)
goto b
}
*_i32(a,uint32(l1))=c
d=15
goto a
i:S= *_i32(a,uint32(l0)+8)
j= *_i32(a,uint32(l0)+12)
if!(uint32(S)<uint32(j+4)){e=1
*_i32(a,uint32(l0)+12)=j+e
T= *_i32(a,uint32(l0)+4)
U=int32(uint32(b)>>18)|240
*_u8(a,uint32(T+j))=uint8(U)
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=x+e
V= *_i32(a,uint32(l0)+4)
k=63
l=128
W=int32(uint32(b)>>12)&k|l
*_u8(a,uint32(x+V))=uint8(W)
y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=y+e
X= *_i32(a,uint32(l0)+4)
Y=int32(uint32(b)>>6)&k|l
*_u8(a,uint32(y+X))=uint8(Y)
z= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=z+e
Z= *_i32(a,uint32(l0)+4)
aa=b&k|l
*_u8(a,uint32(z+Z))=uint8(aa)
goto b
}
*_i32(a,uint32(l1))=c
d=15
goto a
j:d=1
goto a
k:d=15
goto a
l:ac= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,ac+B,A,n)
goto m
}
func Fn4070(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,e,u,k,f,l,v,n,o,w,p,g,h,x,q,i int32
var r,y,s,z,c,d,t,b int32
if uint32(l3)<=127{goto c
}
if uint32(l3)<=2047{goto d
}
if uint32(l3)<=65535{goto e
}
if 1114111<uint32(l3){goto f
}
p=4
g= *_i32(a,uint32(l1))
if uint32(l2)<uint32(g+p){goto g
}
h=1
*_i32(a,uint32(l1))=g+h
x=int32(uint32(l3)>>18)|240
*_u8(a,uint32(g))=uint8(x)
q= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=q+h
i=63
r=128
y=int32(uint32(l3)>>12)&i|r
*_u8(a,uint32(q))=uint8(y)
s= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=s+h
z=int32(uint32(l3)>>6)&i|r
*_u8(a,uint32(s))=uint8(z)
c=l3&i| -128
d=p
b:t= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=t+1
*_u8(a,uint32(t))=uint8(c)
b=base.I32_extend8_s(d)
a:return b
c:c=l3
d=1
goto b
d:j=2
e= *_i32(a,uint32(l1))
if!(uint32(l2)<uint32(e+j)){*_i32(a,uint32(l1))=e+1
u=int32(uint32(l3)>>6)|192
*_u8(a,uint32(e))=uint8(u)
c=l3&63| -128
d=j
goto b
}
b= -2
goto a
e:k=3
f= *_i32(a,uint32(l1))
if!(uint32(l2)<uint32(f+k)){l=1
*_i32(a,uint32(l1))=f+l
v=int32(uint32(l3)>>12)|224
*_u8(a,uint32(f))=uint8(v)
n= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=n+l
o=63
w=int32(uint32(l3)>>6)&o|128
*_u8(a,uint32(n))=uint8(w)
c=l3&o| -128
d=k
goto b
}
b= -2
goto a
f:b= -1
goto a
g:b= -2
goto a
}
func Fn4072(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return-1
}
func Fn4118(m*base.Module,l0 int32)int32{var a,b int32
a=Fn3934(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4119(m*base.Module,l0 int32)int32{var a,b int32
a=Fn4134(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4122(m*base.Module,l0 int32)int32{var a,b int32
a=Fn4135(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4127(m*base.Module,l0 int32)int32{var a,b int32
a=Fn3936(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4128(m*base.Module,l0 int32)int32{var a,b int32
a=Fn3928(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4129(m*base.Module,l0 int32)int32{var a,b int32
a=Fn3927(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4130(m*base.Module,l0 int32)int32{var a,b int32
a=Fn4137(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4131(m*base.Module,l0 int32)int32{var a,b int32
a=Fn3930(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4132(m*base.Module,l0 int32)int32{var a,b int32
a=Fn4143(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4136(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn4115(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4144(m*base.Module)int32{var a,b int32
a=Fn4329(m,1,32)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn4149(m*base.Module,l0 int32,l1 int32){var a int32
Fn3762(m,l1,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4156(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return l1
}
func Fn4354(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return base.B2i32(a!=1)
}
func Fn4387(m*base.Module)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,_consts[5])))
return a
}
func Fn4389(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[6]))=l0
return
}
func Fn4422(m*base.Module,l0 int32,l1 int32){var a int32
Fn4423(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4425(m*base.Module,l0 int32,l1 int32){var a int32
Fn4423(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4426(m*base.Module,l0 int32,l1 int32){var a int32
Fn4423(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4427(m*base.Module,l0 int32,l1 int32){var a int32
Fn4423(m,l0,l1,4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4440(m*base.Module,l0 int32,l1 int32){var a int32
Fn4441(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4442(m*base.Module,l0 int32,l1 int32){var a int32
Fn4441(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4443(m*base.Module,l0 int32,l1 int32){var a int32
Fn4444(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4446(m*base.Module,l0 int32,l1 int32){var a int32
Fn4444(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4447(m*base.Module,l0 int32,l1 int32){var a int32
Fn4444(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4483(m*base.Module,l0 int32)int32{var a,b int32
a=Fn37997(m,l0)
b=Fn4760(m,l0,a)
return b
}
func Fn4484(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+21)))
return base.B2i32(a&64==0)
}
func Fn4488(m*base.Module)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[7]))
return a
}
func Fn4500(m*base.Module,l0 int32,l1 int32){var a int32
Fn4501(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4504(m*base.Module,l0 int32,l1 int32){var a int32
Fn4501(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4505(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn4506(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn4507(m*base.Module,l0 int32,l1 int32){var a int32
Fn4506(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4508(m*base.Module,l0 int32,l1 int32){var a int32
Fn4506(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4512(m*base.Module,l0 int32,l1 int32){var a int32
Fn4513(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4514(m*base.Module,l0 int32,l1 int32){var a int32
Fn4513(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4515(m*base.Module,l0 int32,l1 int32){var a int32
Fn4513(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4754(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+28)=0
return
}
func Fn4759(m*base.Module,l0 int32)int32{a:=m.M
var b,n,B,C,o,D,E,p,F,G,q,H,I,r,J,K int32
var L,N,s,t,u,v,O,P,c,d,e,f,Q,R,w,g int32
var h,i,x,j,k,S,T,y,z,l,A int32
b=Fn37997(m,l0)
a=m.M
n=b-2
if 21<uint32(n){goto a
}
switch n{case 0:r=b
goto f
case 1,2:q=b
goto g
case 3:p=b
goto h
case 4:o=b
goto i
default:}
B=int32(*_u8(a,uint32(l0)+6))
C=int32(*_u8(a,uint32(B)+uint32(_consts[8])))
o=b+C
i:D=int32(*_u8(a,uint32(l0)+5))
E=int32(*_u8(a,uint32(D)+uint32(_consts[8])))
p=o+E
h:F=int32(*_u8(a,uint32(l0)+4))
G=int32(*_u8(a,uint32(F)+uint32(_consts[8])))
q=p+G
g:H=int32(*_u8(a,uint32(l0)+2))
I=int32(*_u8(a,uint32(H)+uint32(_consts[8])))
r=q+I
f:J=int32(*_u8(a,uint32(l0+b-1)))
K=int32(*_u8(a,uint32(J)+uint32(_consts[8])))
L=int32(*_u8(a,uint32(l0)))
N=int32(*_u8(a,uint32(L)+uint32(_consts[8])))
s=K+(r+N)
if 108<uint32(s){goto a
}
t=int32(*_i8(a,uint32(s)+uint32(_consts[9])))
if t<0{goto a
}
u= *_i32(a,uint32(t<<2)+uint32(_consts[10]))
v= *_i32(a,uint32(u)+4)
O=Fn37997(m,v)
a=m.M
if O!=b{goto a
}
P=Fn37998(m,v,l0,b)
a=m.M
if P==0{l=u
goto c
}
a:c= *(*int32)(unsafe.Add(a,_consts[10]))
if c!=0{goto j
}
k:l=0
c:A=l
l:return A
j:d=c
e=27819700
m:f= *_i32(a,uint32(d)+8)
if f==0{goto d
}
Q=Fn37997(m,f)
a=m.M
if Q!=b{goto d
}
R=Fn37998(m,f,l0,b)
a=m.M
if R==0{l=d
goto c
}
d:w= *_i32(a,uint32(e))
if w!=0{d=w
e=e+4
goto m
}
g=27819696
h=c
n:i= *_i32(a,uint32(h)+12)
if i==0{goto b
}
x= *_i32(a,uint32(i))
if x==0{goto b
}
j=x
k=i+4
o:S=Fn37997(m,j)
a=m.M
if S!=b{goto e
}
T=Fn37998(m,l0,j,b)
a=m.M
if T!=0{goto e
}
A=h
goto l
b:z= *_i32(a,uint32(g)+4)
if z!=0{g=g+4
h=z
goto n
}
goto k
e:y= *_i32(a,uint32(k))
if y!=0{j=y
k=k+4
goto o
}
goto b
goto b
}
func Fn4767(m*base.Module,l0 int32,l1 int32){var a int32
Fn4768(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4774(m*base.Module,l0 int32,l1 int32){var a int32
Fn4768(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4775(m*base.Module,l0 int32,l1 int32){var a int32
Fn4776(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4778(m*base.Module,l0 int32,l1 int32){var a int32
Fn4776(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4779(m*base.Module,l0 int32,l1 int32){var a int32
Fn4780(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4782(m*base.Module,l0 int32,l1 int32){var a int32
Fn4780(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4789(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn4790(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn4791(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4792(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4793(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn4790(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn4794(m*base.Module,l0 int32,l1 int32){var a int32
Fn4795(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4796(m*base.Module,l0 int32,l1 int32){var a int32
Fn4795(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4797(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4798(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4799(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,4,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4800(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,4,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4801(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,5,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4802(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,5,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4803(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,3,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4804(m*base.Module,l0 int32,l1 int32){var a int32
Fn4790(m,l0,l1,3,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4805(m*base.Module,l0 int32,l1 int32){var a int32
Fn4806(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4808(m*base.Module,l0 int32,l1 int32){var a int32
Fn4806(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4809(m*base.Module,l0 int32,l1 int32){var a int32
Fn4810(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4811(m*base.Module,l0 int32,l1 int32){var a int32
Fn4812(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4813(m*base.Module,l0 int32,l1 int32){var a int32
Fn4810(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4814(m*base.Module,l0 int32,l1 int32){var a int32
Fn4812(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4815(m*base.Module,l0 int32,l1 int32){var a int32
Fn4816(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4817(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn4816(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn4818(m*base.Module,l0 int32,l1 int32){var a int32
Fn4816(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4819(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn4816(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn4837(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int32
Fn11572(m,l3,l1,l2)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn4873(m*base.Module,l0 int32,l1 int64,l2 int32)int64{return 0
}
func Fn4920(m*base.Module,l0 int32){var a int32
Fn13600(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4960(m*base.Module,l0 int32,l1 int32){var a int32
Fn5128(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn4985(m*base.Module,l0 int32,l1 int32){var a int32
Fn5026(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5027(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn5026(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn5028(m*base.Module,l0 int32,l1 int32){var a int32
Fn5026(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5032(m*base.Module,l0 int32,l1 int32){var a int32
Fn5128(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5033(m*base.Module,l0 int32,l1 int32){var a int32
Fn5128(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5094(m*base.Module,l0 int32)int32{return l0+88
}
func Fn5133(m*base.Module)int32{return 16
}
func Fn5145(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13175(m,27821068)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn5176(m*base.Module,l0 int32)int32{var a,b int32
a=Fn5177(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn5228(m*base.Module)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[11]))
c= *_i32(a,uint32(b)+8)
return c
}
func Fn5268(m*base.Module,l0 int32)int32{return 1
}
func Fn5287(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(0),int32(80))
return
}
func Fn5332(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(0),int32(400))
return
}
func Fn5390(m*base.Module,l0 int32,l1 int32){var a int32
Fn5391(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5392(m*base.Module,l0 int32,l1 int32){var a int32
Fn5391(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5426(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+96)))
if b!=0{a=0
}else{a= -1
}
return a
}
func Fn5438(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0))=0
return
}
func Fn5469(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn5338(m,23285560)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn5480(m*base.Module,l0 int32,l1 int32){var a int32
Fn5489(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5496(m*base.Module,l0 int32)int32{var a,b int32
a=Fn5497(m,9249486,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn5505(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1!=0{a=0
}else{a=23285664
}
return a
}
func Fn5519(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn5338(m,23287072)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn5525(m*base.Module,l0 int32,l1 int32){var a int32
Fn5534(m,l0,l1,4129)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5535(m*base.Module,l0 int32,l1 int32){var a int32
Fn5534(m,l0,l1,4148)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5551(m*base.Module,l0 int32,l1 int32)int32{var a int32
if l1!=0{a=0
}else{a=23287168
}
return a
}
func Fn5581(m*base.Module,l0 int32,l1 int32){var a int32
Fn5582(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5585(m*base.Module,l0 int32,l1 int32){var a int32
Fn5582(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5587(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5589(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5590(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5591(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5592(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,5)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5593(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,6)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5594(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,7)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5595(m*base.Module,l0 int32,l1 int32){var a int32
Fn5588(m,l0,l1,8)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5603(m*base.Module,l0 int32,l1 int32){var a int32
Fn5604(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5605(m*base.Module,l0 int32,l1 int32){var a int32
Fn5604(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5606(m*base.Module,l0 int32,l1 int32){var a int32
Fn5604(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5609(m*base.Module,l0 int32,l1 int32){var a int32
Fn5610(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5611(m*base.Module,l0 int32,l1 int32){var a int32
Fn5610(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5612(m*base.Module,l0 int32,l1 int32){var a int32
Fn5610(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5613(m*base.Module,l0 int32,l1 int32){var a int32
Fn5610(m,l0,l1,4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5625(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn5626(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn5627(m*base.Module,l0 int32,l1 int32){var a int32
Fn5626(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5628(m*base.Module,l0 int32,l1 int32){var a int32
Fn5626(m,l0,l1,2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5629(m*base.Module,l0 int32,l1 int32){var a int32
Fn5626(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5659(m*base.Module,l0 int32,l1 int32){var a int32
Fn5660(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5661(m*base.Module,l0 int32,l1 int32){var a int32
Fn5660(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5667(m*base.Module,l0 int32,l1 int32){var a int32
Fn5668(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5669(m*base.Module,l0 int32,l1 int32){var a int32
Fn5668(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5701(m*base.Module,l0 int32)int32{return-1
}
func Fn5833(m*base.Module,l0 int32,l1 int32)int32{var a,b,c int32
a=0
b=Fn5832(m,l0,a,a,l1)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn5857(m*base.Module,l0 int32){var a int32
Fn13313(m,l0+320)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn5862(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
return a+32
}
func Fn5865(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
return base.B2i32(a==l1)
}
func Fn5882(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn5883(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn5909(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn5910(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn6008(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
*(*uint8)(unsafe.Add(b,uint32(l0)+2))=uint8(a)
return
}
func Fn6046(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn14236(m,l0,4570)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn6092(m*base.Module,l0 int32){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,uint32(l0)+93))=uint8(a)
return
}
func Fn6095(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
*(*uint8)(unsafe.Add(b,uint32(l0)+93))=uint8(a)
return
}
func Fn6144(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn6145(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn6146(m*base.Module,l0 int32,l1 int32){var a int32
Fn6145(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6147(m*base.Module,l0 int32,l1 int32){var a int32
Fn6145(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6148(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn6145(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn6305(m*base.Module,l0 int32,l1 int32){var a int32
Fn6304(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6306(m*base.Module,l0 int32,l1 int32){var a int32
Fn6304(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6307(m*base.Module,l0 int32,l1 int32){var a int32
Fn6304(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6308(m*base.Module,l0 int32,l1 int32){var a int32
Fn6304(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6886(m*base.Module,l0 int32,l1 int32){var a int32
Fn6887(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6888(m*base.Module,l0 int32,l1 int32){var a int32
Fn6887(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6889(m*base.Module,l0 int32,l1 int32){var a int32
Fn6887(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn6961(m*base.Module,l0 int32){var a,b int32
Fn13313(m,l0)
a=m.ExcPending
if a!=0{goto a
}
Fn11415(m,l0)
b=m.ExcPending
if b==0{return
}
a:return
}
func Fn7000(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a int32
Fn7001(m,l1,l2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7004(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a int32
Fn7001(m,l1,l2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7122(m*base.Module,l0 int32,l1 int32){var a int32
Fn7123(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7124(m*base.Module,l0 int32,l1 int32){var a int32
Fn7123(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7127(m*base.Module,l0 int32,l1 int32){var a int32
Fn7128(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7129(m*base.Module,l0 int32,l1 int32){var a int32
Fn7128(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7169(m*base.Module,l0 int32,l1 int32){var a int32
Fn7170(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7213(m*base.Module,l0 int32,l1 int32){var a int32
Fn7212(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7214(m*base.Module,l0 int32,l1 int32){var a int32
Fn7212(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7215(m*base.Module,l0 int32,l1 int32){var a int32
Fn7212(m,l0,l1,2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7216(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn7212(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn7235(m*base.Module,l0 int32,l1 int32){var a int32
Fn7170(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7332(m*base.Module,l0 int32,l1 int32){var a int32
Fn7333(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7334(m*base.Module,l0 int32,l1 int32){var a int32
Fn7333(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7363(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{return 0
}
func Fn7498(m*base.Module,l0 int32)int32{var a,b int32
a=Fn7460(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn7499(m*base.Module,l0 int32,l1 int32){var a int32
Fn7518(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7500(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn7517(m,l0,l1,l2,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn7532(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
*_i32(a,uint32(l0)+8)=1
return l0
}
func Fn7549(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn7550(m,l0,l1,l2,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn7565(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn7536(m,l0,l1,l2,l3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn7571(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn7572(m,l0,l1,l2,l3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn7642(m*base.Module,l0 int32){var a int32
Fn7668(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7645(m*base.Module,l0 int32){var a int32
Fn7671(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7656(m*base.Module,l0 int32){var a int32
Fn7668(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7659(m*base.Module,l0 int32){var a int32
Fn7671(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn7661(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn15366(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn7683(m*base.Module,l0 int32,l1 int32,l2 int32){return
}
func Fn7684(m*base.Module,l0 int32,l1 int32)int32{var a,b,c,d int32
a=Fn15265(m,l0,l1)
b=m.ExcPending
if b!=0{goto a
}
c=Fn7682(m,a)
d=m.ExcPending
if d==0{return c
}
a:return 0
}
func Fn8013(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8014(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8019(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8014(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8046(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn8044(m,1,l0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8086(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn8061(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn8087(m*base.Module,l0 int32,l1 int32){var a int32
Fn8049(m,1,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8092(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn8038(m,1,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8108(m*base.Module,l0 int32,l1 int32){var a int32
Fn8109(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8157(m*base.Module,l0 int32,l1 int32){var a int32
Fn8109(m,l0,4097)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8165(m*base.Module,l0 int32,l1 int32){var a int32
Fn8109(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8166(m*base.Module,l0 int32,l1 int32){var a int32
Fn8109(m,l0,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8185(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
if b!=0{goto a
}
b:return
a:Fn11501(m)
a=m.M
c=m.ExcPending
if c==0{goto b
}
return
}
func Fn8247(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn8252(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn8254(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b= *(*int32)(unsafe.Add(c,uint32(l0)+80))
if b!=0{a=0
}else{a= -1
}
return a
}
func Fn8274(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn8285(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn8290(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+80)=0
return
}
func Fn8322(m*base.Module,l0 int32,l1 int32){var a int32
Fn8323(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8326(m*base.Module,l0 int32,l1 int32){var a int32
Fn8323(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8328(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn8336(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn8508(m*base.Module,l0 int32)int32{var a,b int32
a=Fn8518(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8523(m*base.Module,l0 int32,l1 int32){var a int32
Fn8525(m,l0,l1,6589)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8528(m*base.Module,l0 int32,l1 int32){var a int32
Fn8525(m,l0,l1,6590)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8583(m*base.Module,l0 int32,l1 int32){var a int32
Fn8584(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8587(m*base.Module,l0 int32,l1 int32){var a int32
Fn8584(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8623(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13683(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8624(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13681(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8625(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8526(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8626(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8526(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8627(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13682(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn8630(m*base.Module,l0 int32,l1 int32){var a int32
Fn8631(m,l0,l1,-1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8638(m*base.Module,l0 int32,l1 int32){var a int32
Fn8631(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8640(m*base.Module,l0 int32,l1 int32){var a int32
Fn8631(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8642(m*base.Module,l0 int32,l1 int32){var a int32
Fn8643(m,l0,l1,-1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8648(m*base.Module,l0 int32,l1 int32){var a int32
Fn8643(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8650(m*base.Module,l0 int32,l1 int32){var a int32
Fn8643(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8654(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13683(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8655(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13681(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8656(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13680(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8657(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8626(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8658(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8625(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8659(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13682(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8660(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn8628(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 0-a
}
func Fn8677(m*base.Module,l0 int32){var a int32
Fn11006(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8771(m*base.Module,l0 int32,l1 int32){var a int32
Fn8772(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8773(m*base.Module,l0 int32,l1 int32){var a int32
Fn8772(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8796(m*base.Module,l0 int32,l1 int32){var a int32
Fn8797(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8798(m*base.Module,l0 int32,l1 int32){var a int32
Fn8797(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8799(m*base.Module,l0 int32,l1 int32){var a int32
Fn8797(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8854(m*base.Module,l0 int32,l1 int32){var a int32
Fn8855(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8857(m*base.Module,l0 int32,l1 int32){var a int32
Fn8855(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8858(m*base.Module,l0 int32,l1 int32){var a int32
Fn8859(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8922(m*base.Module,l0 int32,l1 int32){var a int32
Fn8923(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8924(m*base.Module,l0 int32,l1 int32){var a int32
Fn8923(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8942(m*base.Module,l0 int32,l1 int32){var a int32
Fn8943(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8944(m*base.Module,l0 int32,l1 int32){var a int32
Fn8943(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8958(m*base.Module,l0 int32,l1 int32){var a int32
Fn8959(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8962(m*base.Module,l0 int32,l1 int32){var a int32
Fn8959(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8986(m*base.Module,l0 int32,l1 int32){var a int32
Fn8987(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8991(m*base.Module,l0 int32,l1 int32){var a int32
Fn8987(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8992(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn9000(m,l0,8393756)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn8993(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int32
Fn8999(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn9089(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a int32
Fn9088(m,l0,l1,l2,l3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9141(m*base.Module,l0 int32,l1 int32){var a int32
Fn9142(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9143(m*base.Module,l0 int32,l1 int32){var a int32
Fn9142(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9162(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn9163(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9167(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn9163(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9177(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
_=a
a=Fn10962(m,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return l2
}
func Fn9226(m*base.Module,l0 int32,l1 int32){var a int32
Fn9227(m,0,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9228(m*base.Module,l0 int32,l1 int32){var a int32
Fn9227(m,1,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9245(m*base.Module,l0 int32,l1 int32){var a int32
Fn9246(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9247(m*base.Module,l0 int32,l1 int32){var a int32
Fn9246(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9328(m*base.Module,l0 int32,l1 int32){var a int32
Fn9329(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9333(m*base.Module,l0 int32,l1 int32){var a int32
Fn9329(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9344(m*base.Module,l0 int32,l1 int32){var a int32
Fn9345(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9346(m*base.Module,l0 int32,l1 int32){var a int32
Fn9345(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9398(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a,b int32
a=Fn9395(m,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9399(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{var a int32
Fn9397(m,l1,0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn9419(m*base.Module,l0 int32,l1 int32){var a int32
Fn9420(m,0,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9421(m*base.Module,l0 int32,l1 int32){var a int32
Fn9420(m,1,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9434(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
return a
}
func Fn9435(m*base.Module,l0 int32){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,uint32(l0)+40))=uint8(a)
return
}
func Fn9436(m*base.Module,l0 int32)int64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+32))
return a
}
func Fn9437(m*base.Module,l0 int32)int64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+24))
return a
}
func Fn9458(m*base.Module,l0 int32){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,uint32(l0)+60))=uint8(a)
return
}
func Fn9496(m*base.Module,l0 int32,l1 int32){var a int32
Fn9497(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9498(m*base.Module,l0 int32,l1 int32){var a int32
Fn9497(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9513(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11462(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9514(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11463(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9534(m*base.Module,l0 int32,l1 int32){var a int32
Fn9535(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9536(m*base.Module,l0 int32,l1 int32){var a int32
Fn9535(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9592(m*base.Module,l0 int32,l1 int32){var a int32
Fn9593(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9594(m*base.Module,l0 int32,l1 int32){var a int32
Fn9593(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9597(m*base.Module,l0 int32,l1 int32){var a int32
Fn9598(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9599(m*base.Module,l0 int32,l1 int32){var a int32
Fn9598(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9601(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9602(m*base.Module,l0 int32,l1 int32){var a,b int32
a=0
Fn9673(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn9603(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9607(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn9673(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn9608(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9609(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9610(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9611(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,3,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9612(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,3,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9614(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9615(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,4,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9617(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,5,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9618(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,5,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9619(m*base.Module,l0 int32,l1 int32){var a int32
Fn9674(m,l0,l1,5)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9620(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,6,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9621(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,6,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9622(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,6)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9623(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,7,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9624(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,7,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9625(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,7)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9634(m*base.Module,l0 int32,l1 int32){var a int32
Fn9674(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9636(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9637(m*base.Module,l0 int32,l1 int32){var a int32
Fn9676(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9638(m*base.Module,l0 int32,l1 int32){var a int32
Fn9673(m,l0,l1,3,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9670(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13313(m,28081088)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn9697(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11474(m,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9698(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn11475(m,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9699(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn11479(m,l1,1,l2,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn11479(m,l1,l2,l3,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9719(m*base.Module,l0 int32){var a int32
Fn4367(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn9729(m*base.Module,l0 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn9400(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn9759(m*base.Module,l0 int32,l1 int32)int32{var a int32
a=Fn38022(m,l1)
return a
}
func Fn9760(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var c,d,e,a,b,h int32
var f int64
c=0
if l1==c{a=c
}else{f=base.I64_extend_i32_u(l1)*base.I64_extend_i32_u(l2)
d=base.I32_wrap_i64(f)
if uint32(l1|l2)<65536{a=d
}else{if base.I32_wrap_i64(int64(uint64(f)>>32))!=0{e= -1
}else{e=d
}
a=e
}
}
b=Fn38022(m,a)
g=m.M
if b==0{}else{h=int32(*(*uint8)(unsafe.Add(g,uint32(b-4))))
if h&3==0{}else{if a==0{}else{base.MemoryFill(m,b,int32(0),a)
}
}
}
return b
}
func Fn9761(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn38025(m,l1,l2)
return a
}
func Fn9763(m*base.Module,l0 int32,l1 int32){Fn38023(m,l1)
return
}
func Fn9798(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn9797(m,0,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn9874(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
return int32(uint32(a&32)>>5)
}
func Fn9898(m*base.Module,l0 int32,l1 int32){if l1!=0{Fn38023(m,l1)
}else{}
return
}
func Fn9909(m*base.Module,l0 int32){a:=m.M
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
func Fn9912(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[12]))=l0
return
}
func Fn9913(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[13]))=l0
return
}
func Fn9920(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,c int32
d= *_i32(a,uint32(l1)+12)
b=d-1
*_i32(a,uint32(l1)+12)=b
if b==0{c= *_i32(a,uint32(l1)+8)
if c!=0{Fn38023(m,c)
a=m.M
}else{}
Fn38023(m,l1)
a=m.M
}else{}
return
}
func Fn9939(m*base.Module)int32{c:=m.M
var b,a,d int32
b=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
a=Fn38022(m,b)
c=m.M
if a==0{}else{d=int32(*(*uint8)(unsafe.Add(c,uint32(a-4))))
if d&3==0{}else{if b==0{}else{base.MemoryFill(m,a,int32(0),b)
}
}
}
return a
}
func Fn9964(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var b,e,f,a,c int32
b=0
if base.I32_popcnt(l1)!=1{a=b
goto a
}
switch base.I32_ctz(l1){case 0:goto b
case 1,2,3:goto c
default:a=b
}
a:c=a
d:return c
c:f= *(*int32)(unsafe.Add(d,uint32(l2)))
a=l0+f
goto a
b:e= *(*int32)(unsafe.Add(d,uint32(l2)))
c=e
goto d
}
func Fn10089(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn10090(m,l0,l1,l2,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10093(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn10090(m,l0,l1,l2,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10097(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn10090(m,l0,l1,l2,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10129(m*base.Module,l0 int32){var a int32
Fn10128(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10130(m*base.Module,l0 int32,l1 int32){var a int32
Fn10128(m,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10188(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
return c
}
func Fn10214(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10215(m,9359020,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn10218(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10215(m,9844351,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn10219(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10215(m,9582286,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn10226(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0))=9370927
return
}
func Fn10240(m*base.Module,l0 int32,l1 int32){var a int32
Fn10241(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10242(m*base.Module,l0 int32,l1 int32){var a int32
Fn10241(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10290(m*base.Module,l0 int32,l1 int32)int32{var a int32
Fn13313(m,28085400)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn10312(m*base.Module,l0 int32)int32{var a int32
Fn13499(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn10318(m*base.Module,l0 int32,l1 int32){var a int32
Fn10319(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10320(m*base.Module,l0 int32,l1 int32){var a int32
Fn10319(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10375(m*base.Module,l0 int32,l1 int32){var a int32
Fn10376(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10377(m*base.Module,l0 int32,l1 int32){var a int32
Fn10376(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10443(m*base.Module,l0 int32)int64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+16))
return a
}
func Fn10460(m*base.Module,l0 int32,l1 int32){var a int32
Fn10461(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10464(m*base.Module,l0 int32,l1 int32){var a int32
Fn10461(m,l0,l1,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10477(m*base.Module,l0 int32,l1 int32){var a int32
Fn10478(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10480(m*base.Module,l0 int32,l1 int32){var a int32
Fn10478(m,l0,l1,2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10515(m*base.Module,l0 int32,l1 int32){var a int32
Fn10516(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10517(m*base.Module,l0 int32,l1 int32){var a int32
Fn10516(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10518(m*base.Module,l0 int32,l1 int32){var a,b int32
a=1
Fn10519(m,l0,l1,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn10520(m*base.Module,l0 int32,l1 int32){var a int32
Fn10519(m,l0,l1,0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10521(m*base.Module,l0 int32,l1 int32){var a int32
Fn10519(m,l0,l1,1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn10524(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
if l0!=0{a=l2
}else{a= -1
}
return a
}
func Fn10575(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+8)= -1
return
}
func Fn10581(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0))=l1
return
}
func Fn10600(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+136)
c= *_i32(a,uint32(b)+520)
return c
}
func Fn10601(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+136))
return a
}
func Fn10605(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+32))
return a
}
func Fn10607(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+36))
return a
}
func Fn10608(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+72))
return a
}
func Fn10609(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+128))
return a
}
func Fn10610(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+48)
c= *_i32(a,uint32(b)+4)
return c
}
func Fn10611(m*base.Module,l0 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0)+88)
c= *_i64(a,uint32(b)+16)
return c
}
func Fn10612(m*base.Module,l0 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0)+88)
c= *_i64(a,uint32(b)+8)
return c
}
func Fn10613(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+88)
c= *_i32(a,uint32(b))
return c
}
func Fn10614(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+720))
return a
}
func Fn10615(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+88)
c= *_i32(a,uint32(b)+4)
return c
}
func Fn10665(m*base.Module)int32{return 27829656
}
func Fn10667(m*base.Module)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[14]))
return a
}
func Fn10668(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[14]))=l0
return
}
func Fn10669(m*base.Module)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[15]))
return a
}
func Fn10670(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[15]))=l0
return
}
func Fn10671(m*base.Module)int32{return 27830016
}
func Fn10673(m*base.Module)int32{return 27830120
}
func Fn10675(m*base.Module)int32{return 27830140
}
func Fn10677(m*base.Module)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[16]))
return a
}
func Fn10678(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[16]))=l0
return
}
func Fn10679(m*base.Module)int32{return 27830236
}
func Fn10681(m*base.Module)int32{return 27829776
}
func Fn10683(m*base.Module)int32{return 27830164
}
func Fn10685(m*base.Module)int32{return 27829244
}
func Fn10687(m*base.Module)int32{return 27829160
}
func Fn10697(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c=0
*_u16(a,uint32(b)+24)=uint16(c)
return
}
func Fn10712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l0)+8)=1
return
}
func Fn10764(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
return base.B2i32(a==0)
}
func Fn10881(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10878(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn10889(m*base.Module)int32{return 0
}
func Fn10902(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn11207(m,l0,3)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn10912(m*base.Module,l0 int32)int32{var a int32
a=Fn13325(m,28086840,l0)
return a
}
func Fn10916(m*base.Module,l0 int32)int32{var a int32
Fn10917(m)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn10919(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn10918(m,l0,0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn10953(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn13313(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn10966(m*base.Module){var a,b int32
_=a
a=Fn10967(m,0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn10969(m*base.Module){var a,b int32
_=a
a=Fn10967(m,16)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn11010(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
b= *_i32(a,uint32(l0))
c=Fn8785(m,b,1)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn11013(m*base.Module,l0 int32)int32{a:=m.M
var q,d,r,j,e,k,b,c,l,s,t,n,f,o,g,h int32
var p,u,v,i,w int64
_,_=q,u
q=28086840
p= *_i64(a,uint32(l0)+8)
if p==0{goto d
}
i=p
e:d= *(*int32)(unsafe.Add(a,_consts[17]))
r= *(*int32)(unsafe.Add(a,_consts[18]))
j= *_i32(a,uint32(d+(r|base.I32_wrap_i64(i))<<2))
if j== -1{goto f
}
e=j+d
k= *_i32(a,uint32(e)+24)
if k==l0{g=e
goto b
}
b=e
c=k
g:w= *_i64(a,uint32(b)+16)
if w!=i{goto a
}
if c==0{goto a
}
l= *_i32(a,uint32(c)+16)
s= *_i32(a,uint32(l0)+16)
if l!=s{goto a
}
t=Fn37983(m,c+20,l0+20,l)
a=m.M
if t==0{g=b
goto b
}
a:n= *_i32(a,uint32(b)+12)
if n== -1{goto h
}
f=n+d
o= *_i32(a,uint32(f)+24)
if o!=l0{b=f
c=o
goto g
}
g=f
b:h=g
c:return h
d:u=Fn13772(m,l0)
a=m.M
v= *_i64(a,uint32(l0)+8)
i=v
goto e
f:h=0
goto c
h:h=0
goto c
}
func Fn11089(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn11090(m,l0,1,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11091(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn11090(m,l0,0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11100(m*base.Module)int32{return 1
}
func Fn11181(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,e,f int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
d= *_i32(a,uint32(b)+16)
Fn38023(m,d)
a=m.M
e= *_i32(a,uint32(b)+32)
Fn38023(m,e)
a=m.M
Fn38023(m,b)
a=m.M
f=Fn14042(m,c)
a=m.M
return f
}
func Fn11206(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn11207(m,l0,l1|32)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn11257(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+20)
Fn11415(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn11581(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn11579(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return base.B2i32(c!=0)
}
func Fn11588(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11582(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn11599(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11596(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn11600(m*base.Module,l0 int32)int32{var a,b int32
a=Fn11596(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn11744(m*base.Module,l0 int32,l1 int32){var a int32
Fn11745(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11746(m*base.Module,l0 int32,l1 int32){var a int32
Fn11745(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11756(m*base.Module,l0 int32,l1 int32){var a int32
Fn11757(m,l0,l1,8,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11760(m*base.Module,l0 int32,l1 int32){var a int32
Fn11757(m,l0,l1,9,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11761(m*base.Module,l0 int32,l1 int32){var a int32
Fn11757(m,l0,l1,2,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11773(m*base.Module,l0 int32,l1 int32){var a int32
Fn11774(m,l0,l1,10)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11775(m*base.Module,l0 int32,l1 int32){var a int32
Fn11774(m,l0,l1,8)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11776(m*base.Module,l0 int32,l1 int32){var a int32
Fn11774(m,l0,l1,9)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11783(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn11571(m,l1,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn11901(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn11457(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn11951(m*base.Module,l0 int32,l1 int32){var a int32
Fn11953(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11952(m*base.Module,l0 int32,l1 int32){var a int32
Fn11953(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn11964(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
return base.B2i32(a==28091552)
}
func Fn12005(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c=int32(*_u8(a,uint32(b)))
return base.B2i32(c!=1)
}
func Fn12040(m*base.Module,l0 int32){var a int32
Fn13310(m,28089216,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn12114(m*base.Module,l0 int32,l1 int32)int32{return l1+28
}
func Fn12565(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12566(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12567(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12568(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12569(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12570(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12594(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12566(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12595(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12568(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12596(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12570(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12615(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12566(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12616(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12568(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12617(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12570(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12636(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12566(m,l0,l1,3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12637(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12568(m,l0,l1,3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12638(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12570(m,l0,l1,3)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12696(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12566(m,l0,l1,5)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12697(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12568(m,l0,l1,5)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn12698(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn12570(m,l0,l1,5)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13050(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l1)+4))
return a
}
func Fn13166(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[19])))
return a
}
func Fn13205(m*base.Module){a:=m.M
*(*int32)(unsafe.Add(a,_consts[20]))=0
return
}
func Fn13261(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn13260(m,l0,0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn13418(m*base.Module,l0 int32,l1 int32)int64{var a int64
var b int32
a=Fn13419(m,l0,0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13459(m*base.Module,l0 int32){var a int32
Fn13598(m,l0,28093632)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn13536(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{return-1
}
func Fn13587(m*base.Module,l0 int32,l1 int32)int32{return 1
}
func Fn13629(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
return b-c
}
func Fn13717(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn13685(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13724(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn13619(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn13735(m*base.Module,l0 int32)int32{var a int32
Fn13734(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return l0+136
}
func Fn13858(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn11592(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn13889(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var d,e,i,j,c,f,k,l,g,h,n,o,b,p,q int32
_=p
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
a:p=Fn13206(m,b)
a=m.M
q=m.ExcPending
if q!=0{goto h
}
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
h:return 0
}
func Fn13897(m*base.Module)int32{return 28100284
}
func Fn13905(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10909(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13911(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[21])))
return a
}
func Fn13915(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10909(m,l0,27831728)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13925(m*base.Module,l0 int32,l1 int32){var a int32
Fn13926(m,3,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn13929(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[22]))=0
return
}
func Fn13984(m*base.Module,l0 int32)int32{var a,b int32
a=Fn10909(m,l0,27831976)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn13989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,h,d,n,e,i,f,g,o,j,p,k,b,l int32
c=0
Fn37763(m)
a=m.M
h=Fn37989(m,l0,61)
a=m.M
if l0==h{goto c
}
d=h-l0
n=int32(*_u8(a,uint32(l0+d)))
if n!=0{b=c
goto a
}
e= *(*int32)(unsafe.Add(a,_consts[23]))
if e==0{b=c
goto a
}
i= *_i32(a,uint32(e))
if i==0{b=c
goto a
}
f=i
g=e+4
d:o=Fn38000(m,l0,f,d)
a=m.M
if o==0{goto e
}
b:k= *_i32(a,uint32(g))
if k!=0{f=k
g=g+4
goto d
}
b=c
a:l=b
f:return l
c:l=0
goto f
g:b=j+1
goto a
e:j=f+d
p=int32(*_u8(a,uint32(j)))
if p==61{goto g
}
goto b
goto b
}
func Fn13992(m*base.Module)int32{a:=m.M
var c,d,i,e,o,f,j,g,h,p,k,q,l,b,n int32
c=9304480
d=0
Fn37763(m)
a=m.M
i=Fn37989(m,c,61)
a=m.M
if c==i{goto c
}
e=i-c
o=int32(*_u8(a,uint32(e)+uint32(_consts[24])))
if o!=0{b=d
goto a
}
f= *(*int32)(unsafe.Add(a,_consts[23]))
if f==0{b=d
goto a
}
j= *_i32(a,uint32(f))
if j==0{b=d
goto a
}
g=j
h=f+4
d:p=Fn38000(m,c,g,e)
a=m.M
if p==0{goto e
}
b:l= *_i32(a,uint32(h))
if l!=0{g=l
h=h+4
goto d
}
b=d
a:n=b
f:return n
c:n=0
goto f
g:b=k+1
goto a
e:k=g+e
q=int32(*_u8(a,uint32(k)))
if q==61{goto g
}
goto b
goto b
}
func Fn14001(m*base.Module)int32{var a,b int32
a=0
b=m.Gophper.Process_id(m,int32(1),a,a)
return b
}
func Fn14068(m*base.Module,l0 int32)int64{var a int64
a=Fn14067(m,l0,0,1)
return a
}
func Fn14124(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(255),int32(128))
return
}
func Fn14133(m*base.Module,l0 int32){m.Gophper.Fiber_free(m,l0-1)
return
}
func Fn14138(m*base.Module,l0 int32)int64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0-8)))
return a
}
func Fn14151(m*base.Module){var a int32
Fn14149(m,9760154)
a=m.ExcPending
if a!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14158(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn14159(m,l0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn14184(m*base.Module,l0 int32,l1 int64){var a int32
Fn14183(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn14189(m*base.Module){var a int32
Fn14149(m,9743897)
a=m.ExcPending
if a!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn14203(m*base.Module){var a int32
Fn14198(m,27978404,5489)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn14305(m*base.Module){a:=m.M
*(*int32)(unsafe.Add(a,_consts[25]))=0
return
}
func Fn14320(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn14321(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn14329(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[26]))=l0
return
}
func Fn14382(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+64)=base.B2i32(l1!=0)
return
}
func Fn14385(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+76)=base.B2i32(l1!=0)
return
}
func Fn14429(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(l0)+8)
return base.B2i32(uint32(c)<=uint32(b))
}
func Fn14455(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0)<1114112)
}
func Fn14456(m*base.Module,l0 int32)int32{return base.B2i32(l0&-1024==56320)
}
func Fn14457(m*base.Module,l0 int32)int32{return base.B2i32(l0&-1024==55296)
}
func Fn14462(m*base.Module,l0 int32,l1 int32){var a int32
Fn14432(m,l0+4,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn14463(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn37942(m,l1,l0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn14478(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+68)
*_i64(a,uint32(b)+96)=0
return
}
func Fn14734(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(b)+12)=1
return
}
func Fn14769(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
return base.B2i32(uint32(c)<=uint32(b))
}
func Fn14774(m*base.Module,l0 int32)int32{var a,b int32
a=Fn14773(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn14776(m*base.Module,l0 int32)int32{return base.B2i32(l0!=1)
}
func Fn14777(m*base.Module,l0 int32)int32{return base.B2i32(1<uint32(l0))
}
func Fn14782(m*base.Module,l0 int32)int32{return base.B2i32(4294967176<uint32(l0))
}
func Fn15021(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn38022(m,l1*l2)
return a
}
func Fn15041(m*base.Module){var a int32
Fn15040(m,9602653,0)
a=m.ExcPending
if a!=0{return
}
base.Wasm_trap_unreachable()
for{}
}
func Fn15068(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn15067(m,0,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15113(m*base.Module,l0 int32){var a int32
Fn15165(m,l0,10296)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15114(m*base.Module,l0 int32,l1 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn15109(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn15117(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d,j,k,f,l,g,h,i,e int32
b= *_i32(a,uint32(l1))
if l0!=b{goto b
}
c:i=0
d:e=i
a:return e
b:if l0==0{goto e
}
if b==0{goto f
}
c=l0
d=b
g:j=int32(*_u8(a,uint32(c)))
k=int32(*_u8(a,uint32(j)+uint32(_consts[27])))
f=int32(*_u8(a,uint32(d)))
l=int32(*_u8(a,uint32(f)+uint32(_consts[27])))
g=k-l
if g!=0{i=g
goto d
}
h=1
if f!=0{c=c+h
d=d+h
goto g
}
goto c
e:e= -1
goto a
f:e=1
goto a
}
func Fn15162(m*base.Module,l0 int32)int32{var a,b int32
a=Fn15579(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15301(m*base.Module,l0 int32){a:=m.M
*(*int32)(unsafe.Add(a,_consts[28]))=l0
return
}
func Fn15338(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn15339(m,l0,l1,l2,3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15342(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn15339(m,l0,l1,l2,4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15416(m*base.Module,l0 int32)int32{var a int32
a=Fn15417(m,l0,0)
return a
}
func Fn15427(m*base.Module,l0 int32,l1 int32){var a int32
Fn15428(m,l0,l1,-1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15437(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn15396(m,l0,l1,l2,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15462(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn15449(m,l0,l1)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn15497(m*base.Module,l0 int32,l1 int32){var a int32
Fn15496(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15502(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn15503(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15506(m*base.Module,l0 int32){var a int32
Fn15165(m,l0,10361)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15513(m*base.Module,l0 int32){var a int32
Fn15165(m,l0,10364)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15514(m*base.Module,l0 int32,l1 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn15476(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn15543(m*base.Module,l0 int32)int32{var b,c,a int32
b=Fn15025(m,l0)
c=m.ExcPending
if c!=0{return 0
}
if b!=0{a=1500
}else{a=0
}
return a
}
func Fn15610(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn15609(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn15634(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
return b-c
}
func Fn15662(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn15660(m,l0,l1,0,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15733(m*base.Module,l0 int32)int32{var a int32
if l0!=0{a=0
}else{a= -1
}
return a
}
func Fn15765(m*base.Module,l0 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn15751(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn15798(m*base.Module,l0 int32,l1 int32){var a int32
Fn16058(m,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn15881(m*base.Module,l0 int32,l1 int32){var a int32
Fn15882(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn16039(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3)+44)=l2
return
}
func Fn16052(m*base.Module,l0 int32,l1 int32){var a int32
Fn15879(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn16131(m*base.Module,l0 float64)int32{return base.F64_ne(l0,l0)
}
func Fn16166(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn16167(m,l0,l1,0,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn16169(m*base.Module,l0 int32,l1 int32){var a int32
Fn16142(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn16247(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16245(m,l0,l1,0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16276(m*base.Module,l0 int32)int32{var a,b int32
a=Fn16929(m,l0,22)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16277(m*base.Module)int64{return 7200000000000
}
func Fn16287(m*base.Module,l0 int32)int32{var a,b int32
a=Fn16333(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16291(m*base.Module)int32{return 24108056
}
func Fn16292(m*base.Module)int32{return 24108192
}
func Fn16293(m*base.Module)int32{return 24108328
}
func Fn16294(m*base.Module)int32{return 24108464
}
func Fn16295(m*base.Module)int32{return 24108736
}
func Fn16296(m*base.Module)int32{return 24108872
}
func Fn16297(m*base.Module)int32{return 24109008
}
func Fn16298(m*base.Module)int32{return 24109144
}
func Fn16299(m*base.Module)int32{return 24109416
}
func Fn16300(m*base.Module)int32{return 24109552
}
func Fn16301(m*base.Module)int32{return 24109688
}
func Fn16302(m*base.Module)int32{return 24109824
}
func Fn16303(m*base.Module)int32{return 24109960
}
func Fn16321(m*base.Module,l0 int32)int32{var a,b int32
a=Fn16936(m,l0,22)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16365(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16366(m,l0,0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16367(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16366(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16493(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,e,f,g,h,c int32
d=l0+24
b=0
e= *_i32(a,uint32(d)+4)
if e==b{c=b
}else{f=Fn19452(m,e)
a=m.M
if f<=l1{c=b
}else{g= *_i32(a,uint32(d)+4)
h=Fn19453(m,g,l1)
a=m.M
c=h
}
}
return c
}
func Fn16496(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+648)=l1
return 1
}
func Fn16546(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16547(m,l0,0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16570(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0))=772
return 1
}
func Fn16571(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+716)=l1
return 1
}
func Fn16572(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+744))
return base.B2i32(a!=0)
}
func Fn16656(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
Fn18694(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn16671(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+52))
return base.B2i32(a!=0)
}
func Fn16686(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+2656)=l1
return
}
func Fn16714(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+1008))
return base.B2i32(a!=0)
}
func Fn16719(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a,b int32
a=Fn16700(m,l0,l2,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn16727(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+2460))
return a
}
func Fn16728(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
return base.B2i32(a==l1)
}
func Fn16730(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+2604)=l1
return
}
func Fn16731(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+2496)=l1
return
}
func Fn16735(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+2500)=l1
return
}
func Fn16743(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{return 1
}
func Fn16746(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return 1
}
func Fn16764(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+904)=0
return 1
}
func Fn16768(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+2228)=0
return 1
}
func Fn16772(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+2616)=0
return 1
}
func Fn16778(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+2224)=0
return 1
}
func Fn16781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{return 1
}
func Fn16782(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{return 2
}
func Fn16900(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+96))
return base.B2i32(a==1)
}
func Fn16997(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16998(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17003(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17004(m,l0,l1,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17005(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16998(m,l0,l1,10)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17068(m*base.Module)int32{return 24125804
}
func Fn17098(m*base.Module,l0 int32,l1 int32){var a int32
Fn17095(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17105(m*base.Module)int32{return 24126096
}
func Fn17108(m*base.Module,l0 int32){var a int32
Fn17052(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17109(m*base.Module)int32{return 24126124
}
func Fn17112(m*base.Module)int32{return 24126152
}
func Fn17113(m*base.Module)int32{return 24126180
}
func Fn17114(m*base.Module)int32{return 24126208
}
func Fn17115(m*base.Module)int32{return 24126236
}
func Fn17116(m*base.Module)int32{return 24126264
}
func Fn17117(m*base.Module)int32{return 24126292
}
func Fn17118(m*base.Module)int32{return 24126320
}
func Fn17119(m*base.Module)int32{return 24126348
}
func Fn17120(m*base.Module)int32{return 24126376
}
func Fn17121(m*base.Module)int32{return 24126404
}
func Fn17125(m*base.Module)int32{return 24126432
}
func Fn17126(m*base.Module)int32{return 24126460
}
func Fn17127(m*base.Module)int32{return 24126488
}
func Fn17128(m*base.Module)int32{return 24126516
}
func Fn17129(m*base.Module)int32{return 24126544
}
func Fn17130(m*base.Module)int32{return 24126572
}
func Fn17137(m*base.Module)int32{return 24126696
}
func Fn17153(m*base.Module)int32{return 24126824
}
func Fn17154(m*base.Module)int32{return 24126852
}
func Fn17155(m*base.Module)int32{return 24126880
}
func Fn17156(m*base.Module)int32{return 24126908
}
func Fn17157(m*base.Module)int32{return 24126936
}
func Fn17158(m*base.Module)int32{return 24126964
}
func Fn17161(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=0
return
}
func Fn17167(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0))
*_i64(a,uint32(b))=0
return
}
func Fn17171(m*base.Module)int32{return 24126992
}
func Fn17199(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+40))
return a
}
func Fn17200(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn17198(m,l0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn17203(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+28))
return a&l1
}
func Fn17206(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b))
return c
}
func Fn17232(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+24)=l1
return 1
}
func Fn17233(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+28)=l1
return 1
}
func Fn17234(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+32)=l1
return 1
}
func Fn17235(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+36)=l1
return 1
}
func Fn17236(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+40)=l1
return 1
}
func Fn17264(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17265(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17267(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17265(m,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return l2
}
func Fn17306(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
return a&l1
}
func Fn17341(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+12))
return base.B2i32(a!=0)
}
func Fn17405(m*base.Module)int32{return 24142300
}
func Fn17406(m*base.Module)int32{return 24142376
}
func Fn17407(m*base.Module)int32{return 24142516
}
func Fn17408(m*base.Module)int32{return 24142712
}
func Fn17409(m*base.Module)int32{return 24142792
}
func Fn17410(m*base.Module)int32{return 24142952
}
func Fn17411(m*base.Module)int32{return 24143080
}
func Fn17412(m*base.Module)int32{return 24143200
}
func Fn17413(m*base.Module)int32{return 24143272
}
func Fn17414(m*base.Module)int32{return 24143372
}
func Fn17415(m*base.Module)int32{return 24143476
}
func Fn17416(m*base.Module)int32{return 24143544
}
func Fn17417(m*base.Module)int32{return 24143712
}
func Fn17418(m*base.Module)int32{return 24143824
}
func Fn17419(m*base.Module)int32{return 24143936
}
func Fn17420(m*base.Module)int32{return 24144176
}
func Fn17421(m*base.Module)int32{return 24144248
}
func Fn17422(m*base.Module)int32{return 24144416
}
func Fn17423(m*base.Module)int32{return 24144548
}
func Fn17424(m*base.Module)int32{return 24144656
}
func Fn17425(m*base.Module)int32{return 24144748
}
func Fn17426(m*base.Module)int32{return 24144924
}
func Fn17428(m*base.Module)int32{return 24145220
}
func Fn17429(m*base.Module)int32{return 24145288
}
func Fn17431(m*base.Module)int32{return 24145368
}
func Fn17432(m*base.Module)int32{return 24145448
}
func Fn17434(m*base.Module)int32{return 24145528
}
func Fn17436(m*base.Module)int32{return 24145608
}
func Fn17438(m*base.Module)int32{return 24145708
}
func Fn17440(m*base.Module)int32{return 24145804
}
func Fn17442(m*base.Module)int32{return 24145884
}
func Fn17443(m*base.Module)int32{return 24145960
}
func Fn17444(m*base.Module)int32{return 24146212
}
func Fn17488(m*base.Module)int32{return 24146660
}
func Fn17494(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17495(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(0<a)
}
func Fn17544(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+12))
if a==0{b= -1
}else{d= *(*int32)(unsafe.Add(c,uint32(a)))
b=d
}
return b
}
func Fn17589(m*base.Module,l0 int32,l1 int32)int32{return l1-48
}
func Fn17594(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(uint32(l1-48)<10)
}
func Fn17623(m*base.Module,l0 int32){var a int32
Fn19451(m,l0,11133)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17635(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17634(m,0,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17677(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l1)+16)
c= *_i32(a,uint32(b)+4)
return base.B2i32(c==0)
}
func Fn17692(m*base.Module)int32{return 24167388
}
func Fn17693(m*base.Module)int32{return 24167484
}
func Fn17694(m*base.Module)int32{return 24167128
}
func Fn17695(m*base.Module)int32{return 24167288
}
func Fn17711(m*base.Module)int32{return 24167580
}
func Fn17712(m*base.Module)int32{return 24167708
}
func Fn17713(m*base.Module)int32{return 24167892
}
func Fn17714(m*base.Module)int32{return 24167784
}
func Fn17725(m*base.Module)int32{var a,b,c int32
a=0
b=Fn17752(m,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn17727(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17722(m,l0,135)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17741(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+48))
return a
}
func Fn17765(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+4)
return c
}
func Fn17766(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+28))
return a
}
func Fn17830(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,aa,A,ab,g,c,B,C,D,h,E,F,i int32
var j,G,H,k,l,I,n,o,J,p,q,K,L,N,O,P int32
var Q,R,S,ac,r,T,U,s,V,t,u,W,v,w,X,x int32
var y,Y,Z,z int32
b= *_i32(a,uint32(l0)+40)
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
return z
}
func Fn17860(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
c=Fn17213(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn17908(m*base.Module,l0 int32)int32{a:=m.M
var b int32
b= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=b+1
return l0
}
func Fn17936(m*base.Module)int32{return 24169640
}
func Fn17937(m*base.Module)int32{return 24169720
}
func Fn17938(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24169720)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17941(m*base.Module)int32{return 24169800
}
func Fn17942(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24169800)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17944(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24169560)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn17948(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17949(m,l0,512)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17954(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17949(m,l0,1024)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn17991(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17987(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18009(m*base.Module)int32{return 24170696
}
func Fn18066(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18067(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18068(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18069(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18085(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return a&l1
}
func Fn18149(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+96))
return a
}
func Fn18157(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+68))
return a
}
func Fn18159(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+76))
return a&4096
}
func Fn18161(m*base.Module,l0 int32)int32{return l0+8
}
func Fn18165(m*base.Module)int32{return 24179092
}
func Fn18166(m*base.Module)int32{return 24179120
}
func Fn18179(m*base.Module)int32{return 24179412
}
func Fn18194(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,f,c int32
d= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(d)+8)
if b==0{c= -1
}else{e=Fn17304(m,b)
a=m.M
f=base.I32_div_s(e+7,int32(8))
c=f
}
return c
}
func Fn18195(m*base.Module,l0 int32)int32{a:=m.M
var d,b,e,c int32
d= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(d)+8)
if b==0{c= -1
}else{e=Fn17304(m,b)
a=m.M
c=e
}
return c
}
func Fn18196(m*base.Module,l0 int32)int32{a:=m.M
var b,c,i,d,e,f,g,j,k,h int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+12)
if c!=0{i=Fn17304(m,c)
a=m.M
f=i
}else{d= *_i32(a,uint32(b)+64)
if d!=0{e=d
}else{e= -1
}
f=e
}
g= *_i32(a,uint32(b)+8)
if g==0{h= -1
}else{j=Fn17304(m,g)
a=m.M
k=Fn17334(m,j,f)
a=m.M
h=k
}
return h
}
func Fn18203(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn18147(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn18206(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn18134(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18207(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+108)
return c
}
func Fn18209(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18210(m,l0,l1,28)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18212(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return-2
}
func Fn18213(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18210(m,l0,l1,920)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18249(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn18216(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18250(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,g,h,i,j,c int32
b= *_i32(a,uint32(l0)+12)
d= -1
e= *_i32(a,uint32(b)+8)
if e==0{c=d
}else{f= *_i32(a,uint32(b)+12)
if f==0{c=d
}else{g=Fn17304(m,e)
a=m.M
h= *_i32(a,uint32(b)+12)
i=Fn17304(m,h)
a=m.M
j=Fn17334(m,g,i)
a=m.M
c=j
}
}
return c
}
func Fn18252(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn18235(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18258(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn18226(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn18261(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn18233(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18262(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+104)
return c
}
func Fn18275(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn17710(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18279(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn17701(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18284(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn17726(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn18287(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn17700(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18289(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn17734(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18291(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+52)
return c
}
func Fn18327(m*base.Module,l0 int32){var a int32
Fn18832(m,l0,56)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18334(m*base.Module,l0 int32){var a int32
Fn18832(m,l0,256)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18361(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn18343(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn18368(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18369(m,l0,l1,1034)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18372(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18369(m,l0,l1,1035)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18378(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18369(m,l0,l1,1087)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18382(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18369(m,l0,l1,1088)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18474(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18475(m,0,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18477(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18478(m,0,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18480(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24237788)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18585(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn18392(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn18609(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18610(m,l0,2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18611(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18610(m,l0,4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18648(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18649(m,l0,0,16)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18651(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18649(m,l0,0,32)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18655(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+44)
m.T0[b].(func(*base.Module,int32))(m,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn18761(m*base.Module,l0 int32){var a int32
Fn19451(m,l0,11617)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18776(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-48)<10)
}
func Fn18777(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-65)<26)
}
func Fn18792(m*base.Module)int32{return 24252988
}
func Fn18793(m*base.Module)int32{return 24255716
}
func Fn18794(m*base.Module)int32{return 24256212
}
func Fn18795(m*base.Module)int32{return 24256708
}
func Fn18796(m*base.Module)int32{return 24257452
}
func Fn18797(m*base.Module)int32{return 24257576
}
func Fn18798(m*base.Module)int32{return 24258320
}
func Fn18799(m*base.Module)int32{return 24258444
}
func Fn18800(m*base.Module)int32{return 24259188
}
func Fn18801(m*base.Module)int32{return 24259312
}
func Fn18802(m*base.Module)int32{return 24259560
}
func Fn18806(m*base.Module){a:=m.M
*(*int32)(unsafe.Add(a,_consts[29]))=1
return
}
func Fn18808(m*base.Module){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,_consts[30]))=uint8(a)
return
}
func Fn18810(m*base.Module){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,_consts[31]))=uint8(a)
return
}
func Fn18812(m*base.Module){b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,_consts[32]))=uint8(a)
return
}
func Fn18833(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18826(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18834(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18827(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18835(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn18829(m,l0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18851(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18850(m,l0,l1,58)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18933(m*base.Module,l0 int32)int32{return int32(uint32(l0+7)>>3)
}
func Fn18950(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18054(m,l1,l0,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18982(m*base.Module,l0 int32)int32{return 24269248
}
func Fn18984(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18825(m,l0,l2,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18986(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a int32
Fn17929(m,l1,l2,l3)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn18989(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17935(m)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18990(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17933(m)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18991(m*base.Module,l0 int32)int32{var a,b int32
a=Fn17934(m)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn18992(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn19011(m,l0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19004(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+20))
return a
}
func Fn19005(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
if l0==0{a=0
}else{b= *(*int32)(unsafe.Add(c,uint32(l0)+108))
a=b
}
return a
}
func Fn19028(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l1))
*_i32(a,uint32(l0))=b
return
}
func Fn19030(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
return base.B2i32(a==1)
}
func Fn19082(m*base.Module)int32{return 24336368
}
func Fn19083(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24336368)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19084(m*base.Module)int32{return 24336480
}
func Fn19085(m*base.Module)int32{return 24336672
}
func Fn19088(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24336744)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19089(m*base.Module)int32{return 24336824
}
func Fn19091(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24336824)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19092(m*base.Module)int32{return 24336904
}
func Fn19093(m*base.Module)int32{return 24336984
}
func Fn19094(m*base.Module)int32{return 24337084
}
func Fn19095(m*base.Module)int32{return 24337220
}
func Fn19096(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24337348)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19097(m*base.Module)int32{return 24337456
}
func Fn19098(m*base.Module)int32{return 24337548
}
func Fn19099(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn17006(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn19128(m*base.Module)int32{return 24338204
}
func Fn19144(m*base.Module)int32{return 24338412
}
func Fn19145(m*base.Module)int32{return 24338508
}
func Fn19146(m*base.Module)int32{return 24338584
}
func Fn19148(m*base.Module)int32{return 24338780
}
func Fn19149(m*base.Module)int32{return 24338908
}
func Fn19171(m*base.Module)int32{return 24339304
}
func Fn19176(m*base.Module)int32{return 24339412
}
func Fn19177(m*base.Module)int32{return 24339560
}
func Fn19178(m*base.Module)int32{return 24339768
}
func Fn19179(m*base.Module)int32{return 24339848
}
func Fn19180(m*base.Module)int32{return 24339948
}
func Fn19181(m*base.Module)int32{return 24340092
}
func Fn19182(m*base.Module)int32{return 24340188
}
func Fn19183(m*base.Module)int32{return 24340364
}
func Fn19184(m*base.Module)int32{return 24340440
}
func Fn19185(m*base.Module)int32{return 24340656
}
func Fn19200(m*base.Module,l0 int32)int32{var a int32
if l0!=0{a=l0+24
}else{a=0
}
return a
}
func Fn19212(m*base.Module,l0 int32)int32{i:=m.M
var b,c,j,d,a,e,f,k,l,g,n,h int32
b= *(*int32)(unsafe.Add(i,uint32(l0)))
c=0
if b==c{h=c
}else{j=int32(*(*uint8)(unsafe.Add(i,uint32(b))))
if j==0{h=c
}else{d=0
a=j
e=b+1
f=256
for{k=(int32(uint32(a)>>2)^a)&15
l=f|base.I32_extend8_s(a)
g=int32(int64(d<<(uint(k)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d))>>(uint(base.I64_extend_i32_u(32-k))%64)))))^l*l
n=int32(*(*uint8)(unsafe.Add(i,uint32(e))))
if n!=0{d=g
a=n
e=e+1
f=f+256
continue
}
break
break
}
h=int32(uint32(g)>>16)^g
}
}
return h
}
func Fn19213(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18739(m,l0,14)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19222(m*base.Module,l0 int32)int32{i:=m.M
var b,c,j,d,a,e,f,k,l,g,n,h int32
b= *(*int32)(unsafe.Add(i,uint32(l0)+4))
c=0
if b==c{h=c
}else{j=int32(*(*uint8)(unsafe.Add(i,uint32(b))))
if j==0{h=c
}else{d=0
a=j
e=b+1
f=256
for{k=(int32(uint32(a)>>2)^a)&15
l=f|base.I32_extend8_s(a)
g=int32(int64(d<<(uint(k)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d))>>(uint(base.I64_extend_i32_u(32-k))%64)))))^l*l
n=int32(*(*uint8)(unsafe.Add(i,uint32(e))))
if n!=0{d=g
a=n
e=e+1
f=f+256
continue
}
break
break
}
h=int32(uint32(g)>>16)^g
}
}
return h
}
func Fn19255(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19256(m,1,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19258(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19256(m,0,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19269(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+92)
return base.B2i32(c!=0)
}
func Fn19317(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+16)
d=Fn17304(m,c)
a=m.M
e=base.I32_div_s(d+7,int32(8))
return e
}
func Fn19319(m*base.Module,l0 int32)int32{a:=m.M
var b,d,g,e,h,i,f,j,k,c int32
b= *_i32(a,uint32(l0)+12)
d=0
g= *_i32(a,uint32(b)+16)
e=Fn17304(m,g)
a=m.M
h= *_i32(a,uint32(b)+8)
if h==1{goto c
}
a:k=Fn19370(m,e)
a=m.M
c=k
b:return c
c:i= *_i32(a,uint32(b)+72)
f=Fn19452(m,i)
a=m.M
if f<=0{c=d
goto b
}
j=Fn19395(m,e)
a=m.M
if j<f+2{c=d
goto b
}
goto a
goto a
}
func Fn19322(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn19369(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn19325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn19340(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn19329(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn19356(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn19330(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(b)+112)
return c
}
func Fn19332(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19333(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19335(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19333(m,l0,l1,4096)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19336(m*base.Module)int32{return 24342156
}
func Fn19338(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24342748)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19360(m*base.Module,l0 int32)int32{a:=m.M
var b,d,e,f,aa,A,ab,g,c,B,C,D,h,E,F,i int32
var j,G,H,k,l,I,n,o,J,p,q,K,L,N,O,P int32
var Q,R,S,ac,r,T,U,s,V,t,u,W,v,w,X,x int32
var y,Y,Z,z int32
b= *_i32(a,uint32(l0)+16)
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
return z
}
func Fn19381(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+88))
return a&61440
}
func Fn19400(m*base.Module,l0 int64,l1 int32,l2 int32){var a int32
Fn19357(m,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19434(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn19433(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19446(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19447(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19460(m*base.Module,l0 int32)int32{var a,b,c int32
a=0
b=Fn19457(m,l0,a,a)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn19484(m*base.Module,l0 int32){var a int32
Fn19483(m,11940,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19485(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn17210(m,l2,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19497(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){return
}
func Fn19522(m*base.Module,l0 int32){var a int32
Fn19451(m,l0,219)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19533(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn17592(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19534(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17591(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19535(m*base.Module)int32{return 24348420
}
func Fn19539(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24348468)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19540(m*base.Module)int32{return 24348468
}
func Fn19541(m*base.Module)int32{return 24348536
}
func Fn19542(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24348536)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19543(m*base.Module)int32{return 24348616
}
func Fn19544(m*base.Module)int32{return 24348696
}
func Fn19545(m*base.Module)int32{return 24348776
}
func Fn19546(m*base.Module)int32{return 24348884
}
func Fn19547(m*base.Module)int32{return 24348952
}
func Fn19548(m*base.Module)int32{return 24349032
}
func Fn19549(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24349032)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19550(m*base.Module)int32{return 24349252
}
func Fn19552(m*base.Module)int32{return 24349480
}
func Fn19555(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24349412)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19556(m*base.Module)int32{return 24349412
}
func Fn19561(m*base.Module)int32{return 24350152
}
func Fn19564(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn19786(m,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19565(m*base.Module)int32{return 24350400
}
func Fn19569(m*base.Module)int32{return 24350844
}
func Fn19574(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24350756)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19578(m*base.Module)int32{return 24350660
}
func Fn19579(m*base.Module)int32{return 24350756
}
func Fn19580(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24350844)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19581(m*base.Module)int32{return 24350892
}
func Fn19582(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24350892)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19588(m*base.Module)int32{return 24351216
}
func Fn19592(m*base.Module)int32{return 24351768
}
func Fn19596(m*base.Module)int32{return 24351928
}
func Fn19597(m*base.Module)int32{return 24352008
}
func Fn19598(m*base.Module)int32{return 24352088
}
func Fn19599(m*base.Module)int32{return 24352168
}
func Fn19600(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24352168)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19611(m*base.Module)int32{return 24352304
}
func Fn19616(m*base.Module)int32{return 24352460
}
func Fn19617(m*base.Module)int32{return 24352536
}
func Fn19618(m*base.Module)int32{return 24352616
}
func Fn19619(m*base.Module)int32{return 24352696
}
func Fn19630(m*base.Module)int32{var a,b int32
a=Fn17054(m,4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19634(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn17099(m,24126320)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19636(m*base.Module)int32{return 24353112
}
func Fn19637(m*base.Module)int32{return 24353212
}
func Fn19638(m*base.Module)int32{return 24353260
}
func Fn19640(m*base.Module)int32{return 24353364
}
func Fn19641(m*base.Module)int32{return 24353452
}
func Fn19642(m*base.Module)int32{return 24353548
}
func Fn19647(m*base.Module)int32{return 24353848
}
func Fn19650(m*base.Module)int32{return 24354024
}
func Fn19651(m*base.Module)int32{return 24354124
}
func Fn19652(m*base.Module)int32{return 24354260
}
func Fn19653(m*base.Module)int32{return 24354348
}
func Fn19656(m*base.Module)int32{return 24354480
}
func Fn19658(m*base.Module)int32{return 24354640
}
func Fn19661(m*base.Module)int32{return 24354712
}
func Fn19662(m*base.Module)int32{return 24354792
}
func Fn19663(m*base.Module)int32{return 24354872
}
func Fn19664(m*base.Module)int32{return 24354952
}
func Fn19665(m*base.Module)int32{return 24355032
}
func Fn19670(m*base.Module)int32{return 24355396
}
func Fn19671(m*base.Module)int32{return 24355464
}
func Fn19672(m*base.Module)int32{return 24355544
}
func Fn19674(m*base.Module)int32{return 24355648
}
func Fn19675(m*base.Module)int32{return 24355720
}
func Fn19676(m*base.Module)int32{return 24355800
}
func Fn19677(m*base.Module)int32{return 24355880
}
func Fn19678(m*base.Module)int32{return 24355960
}
func Fn19685(m*base.Module)int32{return 24356620
}
func Fn19689(m*base.Module)int32{return 24356524
}
func Fn19699(m*base.Module)int32{return 24356864
}
func Fn19700(m*base.Module)int32{return 24356936
}
func Fn19702(m*base.Module)int32{return 24357072
}
func Fn19705(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24357072)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19706(m*base.Module)int32{return 24357200
}
func Fn19708(m*base.Module)int32{return 24357400
}
func Fn19711(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24357328)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19712(m*base.Module)int32{return 24357328
}
func Fn19736(m*base.Module)int32{return 24357516
}
func Fn19737(m*base.Module)int32{return 24357632
}
func Fn19747(m*base.Module)int32{return 24357912
}
func Fn19755(m*base.Module)int32{return 24358376
}
func Fn19758(m*base.Module)int32{return 24358296
}
func Fn19759(m*base.Module)int32{return 24358456
}
func Fn19760(m*base.Module)int32{return 24358536
}
func Fn19761(m*base.Module)int32{return 24358636
}
func Fn19762(m*base.Module)int32{return 24358712
}
func Fn19763(m*base.Module)int32{return 24358792
}
func Fn19764(m*base.Module)int32{return 24358932
}
func Fn19765(m*base.Module)int32{return 24359020
}
func Fn19766(m*base.Module)int32{return 24359116
}
func Fn19767(m*base.Module)int32{return 24359212
}
func Fn19768(m*base.Module)int32{return 24359348
}
func Fn19769(m*base.Module)int32{return 24359416
}
func Fn19773(m*base.Module)int32{return 24359764
}
func Fn19776(m*base.Module)int32{return 24359840
}
func Fn19805(m*base.Module)int32{return 24360600
}
func Fn19806(m*base.Module)int32{return 24360680
}
func Fn19821(m*base.Module,l0 int32)int32{return l0+4
}
func Fn19837(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,b,f,g,c,e int32
a= *(*int32)(unsafe.Add(d,uint32(l0)+28))
b=0
if a==b{e=0
}else{f=Fn19452(m,a)
d=m.M
if l1<0{c=b
}else{if f<=l1{c=b
}else{g=Fn19453(m,a,l1)
d=m.M
c=g
}
}
e=c
}
return e
}
func Fn19844(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+80)
c= *_i32(a,uint32(b))
return base.B2i32(c==1)
}
func Fn19863(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(b)+20)
c=e|l1
if l1&1920!=0{d=c|128
}else{d=c
}
*_i32(a,uint32(b)+20)=d
return
}
func Fn19868(m*base.Module,l0 int32)int32{c:=m.M
var a,d,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+24))
if a==0{b= -1
}else{d= *(*int32)(unsafe.Add(c,uint32(a)))
b=d
}
return b
}
func Fn19869(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn17001(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn19871(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c=Fn17001(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn19912(m*base.Module,l0 int32)int32{var a,b int32
a=Fn19913(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19916(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19917(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn19922(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn19723(m,l2,l1)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(a==0)
}
func Fn19923(m*base.Module,l0 int32,l1 int32)int32{return l0
}
func Fn19931(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,e,c,d int32
b= *_i32(a,uint32(l0)+20)
e= *_i32(a,uint32(b)+20)
c=e|l1
if l1&1920!=0{d=c|128
}else{d=c
}
*_i32(a,uint32(b)+20)=d
return
}
func Fn19960(m*base.Module)int32{return 24362176
}
func Fn19963(m*base.Module)int32{return 24362248
}
func Fn19964(m*base.Module)int32{return 24362348
}
func Fn19965(m*base.Module)int32{return 24362552
}
func Fn19974(m*base.Module)int32{return 24362680
}
func Fn19977(m*base.Module)int32{return 24362828
}
func Fn19979(m*base.Module)int32{return 24362904
}
func Fn19990(m*base.Module,l0 int32){var a int32
Fn19439(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19991(m*base.Module,l0 int32){var a int32
Fn19451(m,l0,12010)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19994(m*base.Module)int32{return 24363016
}
func Fn19995(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24363128)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn19996(m*base.Module)int32{return 24363064
}
func Fn19998(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24363064)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn20014(m*base.Module)int32{return 24363208
}
func Fn20020(m*base.Module)int32{return 24363480
}
func Fn20021(m*base.Module)int32{return 24363748
}
func Fn20030(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+72)
c=Fn19065(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn20032(m*base.Module,l0 int32){var a int32
Fn17094(m,l0,24363864)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn20037(m*base.Module,l0 int32)int32{return 24364064
}
func Fn20041(m*base.Module,l0 int32)int32{return 24372272
}
func Fn20046(m*base.Module,l0 int32)int32{return 24380848
}
func Fn20050(m*base.Module,l0 int32)int32{return 24381744
}
func Fn20052(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,uint32(l2)))=a
return a
}
func Fn20060(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=1
*(*int32)(unsafe.Add(b,uint32(l0)+20))=a
return a
}
func Fn20085(m*base.Module,l0 int32,l1 int32)int32{return 24390144
}
func Fn20087(m*base.Module,l0 int32,l1 int32)int32{return 24390336
}
func Fn20097(m*base.Module,l0 int32,l1 int32)int32{return 24390768
}
func Fn20098(m*base.Module,l0 int32,l1 int32)int32{return 24390816
}
func Fn20142(m*base.Module,l0 int32,l1 int32)int32{return 24394288
}
func Fn20143(m*base.Module,l0 int32,l1 int32)int32{return 24394448
}
func Fn20191(m*base.Module,l0 int32,l1 int32)int32{return 24404448
}
func Fn20193(m*base.Module,l0 int32,l1 int32)int32{return 24404528
}
func Fn20230(m*base.Module,l0 int32,l1 int32)int32{return 24405056
}
func Fn20231(m*base.Module,l0 int32,l1 int32)int32{return 24405200
}
func Fn20247(m*base.Module,l0 int32,l1 int32)int32{return 24405680
}
func Fn20248(m*base.Module,l0 int32,l1 int32)int32{return 24405760
}
func Fn20269(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
*_i32(a,uint32(l2))=0
return 1
}
func Fn20274(m*base.Module,l0 int32,l1 int32)int32{return 24407248
}
func Fn20308(m*base.Module,l0 int32,l1 int32)int32{return 24407552
}
func Fn20379(m*base.Module,l0 int32,l1 int32)int32{return 24419136
}
func Fn20380(m*base.Module,l0 int32,l1 int32)int32{return 24419296
}
func Fn20393(m*base.Module,l0 int32,l1 int32)int32{return 24423696
}
func Fn20394(m*base.Module,l0 int32,l1 int32)int32{return 24423776
}
func Fn20410(m*base.Module,l0 int32,l1 int32)int32{return 24423984
}
func Fn20411(m*base.Module,l0 int32,l1 int32)int32{return 24424112
}
func Fn20427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var a int32
a=1
*(*int32)(unsafe.Add(b,uint32(l0)))=a
return a
}
func Fn20431(m*base.Module,l0 int32,l1 int32)int32{return 24424576
}
func Fn20433(m*base.Module,l0 int32,l1 int32)int32{return 24424656
}
func Fn20463(m*base.Module,l0 int32,l1 int32)int32{return 24430400
}
func Fn20478(m*base.Module,l0 int32,l1 int32)int32{return 24433024
}
func Fn20480(m*base.Module,l0 int32,l1 int32)int32{return 24433184
}
func Fn20481(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn20536(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn20517(m*base.Module,l0 int32,l1 int32){Fn20516(m,l0,l1,1)
return
}
func Fn20526(m*base.Module,l0 int32)int32{return 24436576
}
func Fn20528(m*base.Module,l0 int32,l1 int32)int32{return 24436800
}
func Fn20529(m*base.Module,l0 int32,l1 int32)int32{return 24436960
}
func Fn20530(m*base.Module,l0 int32,l1 int32)int32{return 24437088
}
func Fn20548(m*base.Module,l0 int32,l1 int32)int32{return 24437232
}
func Fn20550(m*base.Module,l0 int32,l1 int32)int32{return 24437344
}
func Fn20565(m*base.Module,l0 int32,l1 int32)int32{return 24437504
}
func Fn20567(m*base.Module,l0 int32,l1 int32)int32{return 24437712
}
func Fn20578(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(152))
return
}
func Fn20581(m*base.Module,l0 int32,l1 int32)int32{return 24438064
}
func Fn20582(m*base.Module,l0 int32,l1 int32)int32{return 24438112
}
func Fn20589(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(296))
return
}
func Fn20593(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=l1
*(*uint8)(unsafe.Add(b,uint32(l0)))=uint8(a)
return
}
func Fn20612(m*base.Module,l0 int32,l1 int32)int32{return 24438576
}
func Fn20614(m*base.Module,l0 int32,l1 int32)int32{return 24438704
}
func Fn20620(m*base.Module,l0 int32)int32{return 24438768
}
func Fn20623(m*base.Module,l0 int32,l1 int32){a:=m.M
var a7,a8,a9,ba,b,a0,aY,d,e,I,J,au,av,aw,ax,ay int32
var az,K,aA,L,aB,aC,f,N,aD,aE,g,aF,h,aG,i,j int32
var aH,aI,k,l,n,o,aJ,aK,p,q,r,s,aL,aM,O,t int32
var u,aN,v,aO,w,aP,x,y,z,A,B,C,D,E,F,G int32
var H,P,aQ,a1,Q,R,aR,S,T,aS,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,c,aT,ah,aU,ai,aV,aj,aW,ak int32
var al,am,an,ao,ap,aq,ar,as,at,a2,aX,a3,aZ,a4,a5,a6 int32
a7= *_i32(a,uint32(l0))
a8= *_i32(a,uint32(l0)+4)
a9= *_i32(a,uint32(l0)+8)
ba= *_i32(a,uint32(l0)+12)
b=l1
a0=1
aY=a7
d=a8
e=a9
I=ba
for{J=16
au= *_i32(a,uint32(b+J))
av= *_i32(a,uint32(b+32))
aw= *_i32(a,uint32(b+48))
ax= *_i32(a,uint32(b))
ay= *_i32(a,uint32(b+36))
az= *_i32(a,uint32(b+52))
K=4
aA= *_i32(a,uint32(b+K))
L=20
aB= *_i32(a,uint32(b+L))
aC=7
f=base.I32_rotl(ax+(aY+((e^I)&d^I))-680876936,aC)+d
N=12
aD= *_i32(a,uint32(b+N))
aE= *_i32(a,uint32(b+8))
g=base.I32_rotl(I+aA+(f&(d^e)^e)-389564586,N)+f
aF=17
h=base.I32_rotl(e+aE+(g&(f^d)^d)+606105819,aF)+g
aG=22
i=base.I32_rotl(d+aD+(h&(f^g)^f)-1044525330,aG)+h
j=base.I32_rotl(au+f+(i&(g^h)^g)-176418897,aC)+i
aH= *_i32(a,uint32(b+28))
aI= *_i32(a,uint32(b+24))
k=base.I32_rotl(g+aB+(j&(i^h)^h)+1200080426,N)+j
l=base.I32_rotl(aI+h+(k&(i^j)^i)-1473231341,aF)+k
n=base.I32_rotl(aH+i+(l&(k^j)^j)-45705983,aG)+l
o=base.I32_rotl(av+j+(n&(l^k)^k)+1770035416,aC)+n
aJ= *_i32(a,uint32(b+44))
aK= *_i32(a,uint32(b+40))
p=base.I32_rotl(k+ay+(o&(l^n)^l)-1958414417,N)+o
q=base.I32_rotl(aK+l+(p&(n^o)^n)-42063,aF)+p
r=base.I32_rotl(aJ+n+(q&(p^o)^o)-1990404162,aG)+q
s=base.I32_rotl(aw+o+(r&(p^q)^p)+1804603682,aC)+r
aL= *_i32(a,uint32(b+60))
aM= *_i32(a,uint32(b+56))
O=base.I32_rotl(p+az+(s&(q^r)^q)-40341101,N)+s
t=base.I32_rotl(aM+q+(O&(r^s)^r)-1502002290,aF)+O
u=base.I32_rotl(aL+r+(t&(s^O)^s)+1236535329,aG)+t
aN=5
v=base.I32_rotl(aA+s+((u^t)&O^t)-165796510,aN)+u
aO=9
w=base.I32_rotl(O+aI+((u^v)&t^u)-1069501632,aO)+v
aP=14
x=base.I32_rotl(t+aJ+((w^v)&u^v)+643717713,aP)+w
y=base.I32_rotl(u+ax+((x^w)&v^w)-373897302,L)+x
z=base.I32_rotl(aB+v+((y^x)&w^x)-701558691,aN)+y
A=base.I32_rotl(w+aK+((y^z)&x^y)+38016083,aO)+z
B=base.I32_rotl(x+aL+((A^z)&y^z)-660478335,aP)+A
C=base.I32_rotl(y+au+((B^A)&z^A)-405537848,L)+B
D=base.I32_rotl(ay+z+((C^B)&A^B)+568446438,aN)+C
E=base.I32_rotl(A+aM+((C^D)&B^C)-1019803690,aO)+D
F=base.I32_rotl(B+aD+((E^D)&C^D)-187363961,aP)+E
G=base.I32_rotl(C+av+((F^E)&D^E)+1163531501,L)+F
H=base.I32_rotl(az+D+((G^F)&E^F)-1444681467,aN)+G
P=base.I32_rotl(E+aE+((G^H)&F^G)-51403784,aO)+H
aQ=base.I32_rotl(F+aH+((P^H)&G^H)+1735328473,aP)+P
a1=aQ^P
Q=base.I32_rotl(G+aw+(a1&H^P)-1926607734,L)+aQ
R=base.I32_rotl(aB+H+(a1^Q)-378558,K)+Q
aR=11
S=base.I32_rotl(P+av+(Q^aQ^R)-2022574463,aR)+R
T=base.I32_rotl(aQ+aJ+(S^(Q^R))+1839030562,J)+S
aS=23
U=base.I32_rotl(Q+aM+(S^R^T)-35309556,aS)+T
V=base.I32_rotl(aA+R+(T^S^U)-1530992060,K)+U
W=base.I32_rotl(S+au+(U^T^V)+1272893353,aR)+V
X=base.I32_rotl(T+aH+(W^(U^V))-155497632,J)+W
Y=base.I32_rotl(U+aK+(W^V^X)-1094730640,aS)+X
Z=base.I32_rotl(az+V+(X^W^Y)+681279174,K)+Y
aa=base.I32_rotl(W+ax+(Y^X^Z)-358537222,aR)+Z
ab=base.I32_rotl(X+aD+(aa^(Y^Z))-722521979,J)+aa
ac=base.I32_rotl(Y+aI+(aa^Z^ab)+76029189,aS)+ab
ad=base.I32_rotl(ay+Z+(ab^aa^ac)-640364487,K)+ac
ae=base.I32_rotl(aa+aw+(ac^ab^ad)-421815835,aR)+ad
af=base.I32_rotl(ab+aL+(ac^ad^ae)+530742520,J)+ae
ag=base.I32_rotl(ac+aE+(ae^ad^af)-995338651,aS)+af
c= -1
aT=6
ah=base.I32_rotl(ax+ad+(ag|(ae^c)^af)-198630844,aT)+ag
aU=10
ai=base.I32_rotl(ae+aH+(ah|(af^c)^ag)+1126891415,aU)+ah
aV=15
aj=base.I32_rotl(af+aM+(ai|(ag^c)^ah)-1416354905,aV)+ai
aW=21
ak=base.I32_rotl(ag+aB+(aj|(ah^c)^ai)-57434055,aW)+aj
al=base.I32_rotl(aw+ah+(ak|(ai^c)^aj)+1700485571,aT)+ak
am=base.I32_rotl(ai+aD+(al|(aj^c)^ak)-1894986606,aU)+al
an=base.I32_rotl(aj+aK+(am|(ak^c)^al)-1051523,aV)+am
ao=base.I32_rotl(ak+aA+(an|(al^c)^am)-2054922799,aW)+an
ap=base.I32_rotl(av+al+(ao|(am^c)^an)+1873313359,aT)+ao
aq=base.I32_rotl(am+aL+(ap|(an^c)^ao)-30611744,aU)+ap
ar=base.I32_rotl(an+aI+(aq|(ao^c)^ap)-1560198380,aV)+aq
as=base.I32_rotl(ao+az+(ar|(ap^c)^aq)+1309151649,aW)+ar
at=base.I32_rotl(au+ap+(as|(aq^c)^ar)-145523070,aT)+as
a2=aY+at
*_i32(a,uint32(l0))=a2
aX=base.I32_rotl(aq+aJ+(at|(ar^c)^as)-1120210379,aU)+at
a3=aX+I
*_i32(a,uint32(l0)+12)=a3
aZ=base.I32_rotl(ar+aE+(aX|(as^c)^at)+718787259,aV)+aX
a4=aZ+e
*_i32(a,uint32(l0)+8)=a4
a5=aZ+d+base.I32_rotl(as+ay+(aZ|(at^c)^aX)-343485551,aW)
*_i32(a,uint32(l0)+4)=a5
a6=a0-1
if a6!=0{b=b- -64
a0=a6
aY=a2
d=a5
e=a4
I=a3
continue
}
break
break
}
return
}
func Fn20630(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(92))
return
}
func Fn20632(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
base.MemoryFill(m,l0+16,int32(0),int32(76))
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return 1
}
func Fn20639(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(188))
return
}
func Fn20642(m*base.Module,l0 int32,l1 int32)int32{return 24439056
}
func Fn20675(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+52)
return c
}
func Fn20676(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+48)
return c
}
func Fn20678(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17997(m,l0,l1,64)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn20688(m*base.Module,l0 int32,l1 int32)int32{return 24440496
}
func Fn20690(m*base.Module,l0 int32,l1 int32)int32{return 24440608
}
func Fn20695(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(l0))=uint8(b)
return
}
func Fn20703(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(96))
return
}
func Fn20705(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
base.MemoryFill(m,l0+20,int32(0),int32(76))
*_i32(a,uint32(l0)+16)= -1009589776
*_i64(a,uint32(l0)+8)=1167088121787636990
*_i64(a,uint32(l0))= -1167088121787636991
return 1
}
func Fn20709(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,p,o,c int32
if l2==0{goto a
}
h= *_i32(a,uint32(l0)+36)
i= *_i32(a,uint32(l0)+32)
j=i+l2<<3
if uint32(j)<uint32(i){goto b
}
k=h
c: *_i32(a,uint32(l0)+32)=j
*_i32(a,uint32(l0)+36)=k+int32(uint32(l2)>>29)
d= *_i32(a,uint32(l0)+104)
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
*_i32(a,uint32(l0)+104)=c
if c==0{goto a
}
base.MemoryCopy(m,l0+40,o,c)
a:return
b:k=h+1
goto c
f:Fn20711(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
h:if l2!=0{goto i
}
j:p= *_i32(a,uint32(l0)+104)
*_i32(a,uint32(l0)+104)=p+l2
goto a
d:g=l0+40
l=g+d
if uint32(l2+d|l2)<64{goto h
}
e=64-d
if e!=0{goto k
}
l:Fn20711(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
k:base.MemoryCopy(m,l,l1,e)
goto l
i:base.MemoryCopy(m,l,l1,l2)
goto j
}
func Fn20712(m*base.Module,l0 int32,l1 int32){a:=m.M
var cp,b,cq,cr,cs,ct,cu,cv,cw,cx,d,bh,r,u,as,av int32
var aB,aC,aL,aM,g,aN,p,c,bi,cy,cz,cA,aO,cB,bj,cC int32
var cD,cE,cF,bk,cG,cH,cI,cJ,bl,aP,bm,aQ,bn,aR,bo,aS int32
var bp,aT,bq,aU,br,aV,bs,aW,bt,aX,bu,aY,bv,aZ,bw,a0 int32
var bx,i,j,k,by,l,n,o,z,V,bz,A,W,bA,B,X int32
var bB,C,Y,bC,D,Z,bD,E,aa,bE,F,ab,bF,G,ac,bG int32
var H,ad,bH,I,ae,bI,J,af,bJ,K,ag,bK,L,ah,bL,at int32
var aw,bM,aD,aE,bN,v,aG,bO,aH,ax,N,w,aF,bP,f,a1 int32
var h,cK,bQ,bR,aI,e,cL,a2,bS,q,a3,ai,s,O,x,aJ int32
var t,bT,bU,cM,a4,cN,cO,aK,ay,a5,bV,bW,cP,a6,cQ,a7 int32
var a8,bX,bY,cR,cS,a9,ba,bZ,b0,cT,bb,bc,b1,b2,cU,bd int32
var be,b3,P,b4,cV,bf,bg,b5,cW,aj,ak,b6,al,am,Q,cX int32
var an,b7,R,cY,ao,b8,S,cZ,ap,b9,T,c0,aq,ca,y,c1 int32
var U,cb,ar,c2,au,cc,az,c3,aA,cd,ce,cf,cg,ch,ci,cj int32
var ck,cl,cm,cn,co int32
cp=m.G0
b=cp+ -64
cq= *_i32(a,uint32(l0)+28)
cr= *_i32(a,uint32(l0)+24)
cs= *_i32(a,uint32(l0)+20)
ct= *_i32(a,uint32(l0)+16)
cu= *_i32(a,uint32(l0)+12)
cv= *_i32(a,uint32(l0)+8)
cw= *_i32(a,uint32(l0)+4)
cx= *_i32(a,uint32(l0))
d=l1
bh=1
r=cx
u=ct
as=cw
av=cs
aB=cr
aC=cv
aL=cq
aM=cu
for{g=16
aN= *_i32(a,uint32(d))
p= -16711936
c=8
bi=int32(uint32((aN^base.I32_rotr(aN,g))&p)>>(uint(c)%32))^base.I32_rotr(aN,c)
*_i32(a,uint32(b))=bi
cy=int32(*_u8(a,uint32(d)+7))
cz=int32(*_u8(a,uint32(d)+5))
cA=int32(*_u8(a,uint32(d)+4))
aO=24
cB=int32(*_u8(a,uint32(d)+6))
bj=cy|(cz<<(uint(g)%32)|cA<<(uint(aO)%32)|cB<<(uint(c)%32))
*_i32(a,uint32(b)+4)=bj
cC=int32(*_u8(a,uint32(d)+11))
cD=int32(*_u8(a,uint32(d)+9))
cE=int32(*_u8(a,uint32(d)+8))
cF=int32(*_u8(a,uint32(d)+10))
bk=cC|(cD<<(uint(g)%32)|cE<<(uint(aO)%32)|cF<<(uint(c)%32))
*_i32(a,uint32(b)+8)=bk
cG=int32(*_u8(a,uint32(d)+15))
cH=int32(*_u8(a,uint32(d)+13))
cI=int32(*_u8(a,uint32(d)+12))
cJ=int32(*_u8(a,uint32(d)+14))
bl=cG|(cH<<(uint(g)%32)|cI<<(uint(aO)%32)|cJ<<(uint(c)%32))
*_i32(a,uint32(b)+12)=bl
aP= *_i32(a,uint32(d)+16)
bm=int32(uint32((aP^base.I32_rotr(aP,g))&p)>>(uint(c)%32))^base.I32_rotr(aP,c)
*_i32(a,uint32(b)+16)=bm
aQ= *_i32(a,uint32(d)+20)
bn=int32(uint32((aQ^base.I32_rotr(aQ,g))&p)>>(uint(c)%32))^base.I32_rotr(aQ,c)
*_i32(a,uint32(b)+20)=bn
aR= *_i32(a,uint32(d)+24)
bo=int32(uint32((aR^base.I32_rotr(aR,g))&p)>>(uint(c)%32))^base.I32_rotr(aR,c)
*_i32(a,uint32(b)+24)=bo
aS= *_i32(a,uint32(d)+28)
bp=int32(uint32((aS^base.I32_rotr(aS,g))&p)>>(uint(c)%32))^base.I32_rotr(aS,c)
*_i32(a,uint32(b)+28)=bp
aT= *_i32(a,uint32(d)+32)
bq=int32(uint32((aT^base.I32_rotr(aT,g))&p)>>(uint(c)%32))^base.I32_rotr(aT,c)
*_i32(a,uint32(b)+32)=bq
aU= *_i32(a,uint32(d)+36)
br=int32(uint32((aU^base.I32_rotr(aU,g))&p)>>(uint(c)%32))^base.I32_rotr(aU,c)
*_i32(a,uint32(b)+36)=br
aV= *_i32(a,uint32(d)+40)
bs=int32(uint32((aV^base.I32_rotr(aV,g))&p)>>(uint(c)%32))^base.I32_rotr(aV,c)
*_i32(a,uint32(b)+40)=bs
aW= *_i32(a,uint32(d)+44)
bt=int32(uint32((aW^base.I32_rotr(aW,g))&p)>>(uint(c)%32))^base.I32_rotr(aW,c)
*_i32(a,uint32(b)+44)=bt
aX= *_i32(a,uint32(d)+48)
bu=int32(uint32((aX^base.I32_rotr(aX,g))&p)>>(uint(c)%32))^base.I32_rotr(aX,c)
*_i32(a,uint32(b)+48)=bu
aY= *_i32(a,uint32(d)+52)
bv=int32(uint32((aY^base.I32_rotr(aY,g))&p)>>(uint(c)%32))^base.I32_rotr(aY,c)
*_i32(a,uint32(b)+52)=bv
aZ= *_i32(a,uint32(d)+56)
bw=int32(uint32((aZ^base.I32_rotr(aZ,g))&p)>>(uint(c)%32))^base.I32_rotr(aZ,c)
*_i32(a,uint32(b)+56)=bw
a0= *_i32(a,uint32(d)+60)
bx=int32(uint32((a0^base.I32_rotr(a0,g))&p)>>(uint(c)%32))^base.I32_rotr(a0,c)
*_i32(a,uint32(b)+60)=bx
i=26
j=21
k=7
by=base.I32_rotl(u,i)^base.I32_rotl(u,j)^base.I32_rotl(u,k)+aL+((av^aB)&u^aB)+bi+1116352408
l=30
n=19
o=10
z=by+((as^aC)&r^as&aC+(base.I32_rotl(r,l)^base.I32_rotl(r,n)^base.I32_rotl(r,o)))
V=by+aM
bz=aB+(V&(u^av)^av)+(base.I32_rotl(V,i)^base.I32_rotl(V,j)^base.I32_rotl(V,k))+bj+1899447441
A=base.I32_rotl(z,l)^base.I32_rotl(z,n)^base.I32_rotl(z,o)+(z&(r^as)^r&as)+bz
W=bz+aC
bA=bk+av+(W&(V^u)^u)+(base.I32_rotl(W,i)^base.I32_rotl(W,j)^base.I32_rotl(W,k))-1245643825
B=base.I32_rotl(A,l)^base.I32_rotl(A,n)^base.I32_rotl(A,o)+(A&(z^r)^z&r)+bA
X=bA+as
bB=bl+u+(X&(V^W)^V)+(base.I32_rotl(X,i)^base.I32_rotl(X,j)^base.I32_rotl(X,k))-373957723
C=base.I32_rotl(B,l)^base.I32_rotl(B,n)^base.I32_rotl(B,o)+(B&(z^A)^z&A)+bB
Y=r+bB
bC=V+bm+(Y&(W^X)^W)+(base.I32_rotl(Y,i)^base.I32_rotl(Y,j)^base.I32_rotl(Y,k))+961987163
D=base.I32_rotl(C,l)^base.I32_rotl(C,n)^base.I32_rotl(C,o)+(C&(A^B)^A&B)+bC
Z=z+bC
bD=W+bn+(Z&(Y^X)^X)+(base.I32_rotl(Z,i)^base.I32_rotl(Z,j)^base.I32_rotl(Z,k))+1508970993
E=base.I32_rotl(D,l)^base.I32_rotl(D,n)^base.I32_rotl(D,o)+(D&(C^B)^C&B)+bD
aa=A+bD
bE=X+bo+(aa&(Y^Z)^Y)+(base.I32_rotl(aa,i)^base.I32_rotl(aa,j)^base.I32_rotl(aa,k))-1841331548
F=base.I32_rotl(E,l)^base.I32_rotl(E,n)^base.I32_rotl(E,o)+(E&(D^C)^D&C)+bE
ab=B+bE
bF=Y+bp+(ab&(Z^aa)^Z)+(base.I32_rotl(ab,i)^base.I32_rotl(ab,j)^base.I32_rotl(ab,k))-1424204075
G=base.I32_rotl(F,l)^base.I32_rotl(F,n)^base.I32_rotl(F,o)+(F&(E^D)^E&D)+bF
ac=C+bF
bG=Z+bq+(ac&(ab^aa)^aa)+(base.I32_rotl(ac,i)^base.I32_rotl(ac,j)^base.I32_rotl(ac,k))-670586216
H=base.I32_rotl(G,l)^base.I32_rotl(G,n)^base.I32_rotl(G,o)+(G&(E^F)^E&F)+bG
ad=D+bG
bH=aa+br+(ad&(ac^ab)^ab)+(base.I32_rotl(ad,i)^base.I32_rotl(ad,j)^base.I32_rotl(ad,k))+310598401
I=base.I32_rotl(H,l)^base.I32_rotl(H,n)^base.I32_rotl(H,o)+(H&(F^G)^F&G)+bH
ae=E+bH
bI=ab+bs+(ae&(ad^ac)^ac)+(base.I32_rotl(ae,i)^base.I32_rotl(ae,j)^base.I32_rotl(ae,k))+607225278
J=base.I32_rotl(I,l)^base.I32_rotl(I,n)^base.I32_rotl(I,o)+(I&(H^G)^H&G)+bI
af=F+bI
bJ=ac+bt+(af&(ad^ae)^ad)+(base.I32_rotl(af,i)^base.I32_rotl(af,j)^base.I32_rotl(af,k))+1426881987
K=base.I32_rotl(J,l)^base.I32_rotl(J,n)^base.I32_rotl(J,o)+(J&(H^I)^H&I)+bJ
ag=bJ+G
bK=ad+bu+(ag&(af^ae)^ae)+(base.I32_rotl(ag,i)^base.I32_rotl(ag,j)^base.I32_rotl(ag,k))+1925078388
L=base.I32_rotl(K,l)^base.I32_rotl(K,n)^base.I32_rotl(K,o)+(K&(J^I)^J&I)+bK
ah=bK+H
bL=ae+bv+(ah&(af^ag)^af)+(base.I32_rotl(ah,i)^base.I32_rotl(ah,j)^base.I32_rotl(ah,k))-2132889090
at=base.I32_rotl(L,l)^base.I32_rotl(L,n)^base.I32_rotl(L,o)+(L&(J^K)^J&K)+bL
aw=bL+I
bM=af+bw+(aw&(ag^ah)^ag)+(base.I32_rotl(aw,i)^base.I32_rotl(aw,j)^base.I32_rotl(aw,k))-1680079193
aD=base.I32_rotl(at,l)^base.I32_rotl(at,n)^base.I32_rotl(at,o)+(at&(L^K)^L&K)+bM
aE=J+bM
bN=ag+bx+(aE&(aw^ah)^ah)+(base.I32_rotl(aE,i)^base.I32_rotl(aE,j)^base.I32_rotl(aE,k))-1046744716
v=base.I32_rotl(aD,l)^base.I32_rotl(aD,n)^base.I32_rotl(aD,o)+(aD&(at^L)^at&L)+bN
aG=at
bO=L
aH=aw
ax=aD
N=bN+K
w=24440832
aF=aE
bP=ah
f=g
for{a1=9
h=2
cK= *_i32(a,uint32(b+(f+a1)&a1<<(uint(h)%32)))
bQ=1
bR=b+(f+bQ)&a1<<(uint(h)%32)
aI= *_i32(a,uint32(bR))
e=10
cL= *_i32(a,uint32(b+(f+e)&e<<(uint(h)%32)))
a2=8
bS=f&a2
q=b+bS<<(uint(h)%32)
a3= *_i32(a,uint32(q)+8)
ai=25
s=14
O=3
x=15
aJ= *_i32(a,uint32(b+(f-bQ)&x<<(uint(h)%32)))
t=13
bT=aI+cL+(base.I32_rotl(a3,ai)^base.I32_rotl(a3,s)^int32(uint32(a3)>>(uint(O)%32)))+(base.I32_rotl(aJ,x)^base.I32_rotl(aJ,t)^int32(uint32(aJ)>>(uint(e)%32)))
*_i32(a,uint32(bR))=bT
bU=b+(f+h)&e<<(uint(h)%32)
cM= *_i32(a,uint32(bU))
a4=11
cN= *_i32(a,uint32(b+(f+a4)&a4<<(uint(h)%32)))
cO= *_i32(a,uint32(q))
aK= *_i32(a,uint32(b+(f+s)&s<<(uint(h)%32)))
ay=cO+(cK+(base.I32_rotl(aI,ai)^base.I32_rotl(aI,s)^int32(uint32(aI)>>(uint(O)%32))))+(base.I32_rotl(aK,x)^base.I32_rotl(aK,t)^int32(uint32(aK)>>(uint(e)%32)))
a5= *_i32(a,uint32(q)+12)
bV=cM+(cN+(base.I32_rotl(ay,x)^base.I32_rotl(ay,t)^int32(uint32(ay)>>(uint(e)%32))))+(base.I32_rotl(a5,ai)^base.I32_rotl(a5,s)^int32(uint32(a5)>>(uint(O)%32)))
*_i32(a,uint32(bU))=bV
bW=b+(f+O)&a4<<(uint(h)%32)
cP= *_i32(a,uint32(bW))
a6=12
cQ= *_i32(a,uint32(b+(f+a6)&a6<<(uint(h)%32)))
a7= *_i32(a,uint32(q)+16)
a8= *_i32(a,uint32(q)+4)
bX=cP+(cQ+(base.I32_rotl(a7,ai)^base.I32_rotl(a7,s)^int32(uint32(a7)>>(uint(O)%32))))+(base.I32_rotl(a8,x)^base.I32_rotl(a8,t)^int32(uint32(a8)>>(uint(e)%32)))
*_i32(a,uint32(bW))=bX
*_i32(a,uint32(q))=ay
bY=b+(f+4)&a6<<(uint(h)%32)
cR= *_i32(a,uint32(bY))
cS= *_i32(a,uint32(b+(f+t)&t<<(uint(h)%32)))
a9= *_i32(a,uint32(q)+20)
ba= *_i32(a,uint32(q)+8)
bZ=cR+(cS+(base.I32_rotl(a9,ai)^base.I32_rotl(a9,s)^int32(uint32(a9)>>(uint(O)%32))))+(base.I32_rotl(ba,x)^base.I32_rotl(ba,t)^int32(uint32(ba)>>(uint(e)%32)))
*_i32(a,uint32(bY))=bZ
b0=b+(f+5)&t<<(uint(h)%32)
cT= *_i32(a,uint32(b0))
bb= *_i32(a,uint32(q)+24)
bc= *_i32(a,uint32(q)+12)
b1=aK+cT+(base.I32_rotl(bb,ai)^base.I32_rotl(bb,s)^int32(uint32(bb)>>(uint(O)%32)))+(base.I32_rotl(bc,x)^base.I32_rotl(bc,t)^int32(uint32(bc)>>(uint(e)%32)))
*_i32(a,uint32(b0))=b1
b2=b+(f+6)&s<<(uint(h)%32)
cU= *_i32(a,uint32(b2))
bd= *_i32(a,uint32(q)+28)
be= *_i32(a,uint32(q)+16)
b3=aJ+cU+(base.I32_rotl(bd,ai)^base.I32_rotl(bd,s)^int32(uint32(bd)>>(uint(O)%32)))+(base.I32_rotl(be,x)^base.I32_rotl(be,t)^int32(uint32(be)>>(uint(e)%32)))
*_i32(a,uint32(b2))=b3
P=7
b4=b+(f+P)&x<<(uint(h)%32)
cV= *_i32(a,uint32(b4))
bf= *_i32(a,uint32(b+(bS^a2)<<(uint(h)%32)))
bg= *_i32(a,uint32(q)+20)
b5=cV+ay+(base.I32_rotl(bf,ai)^base.I32_rotl(bf,s)^int32(uint32(bf)>>(uint(O)%32)))+(base.I32_rotl(bg,x)^base.I32_rotl(bg,t)^int32(uint32(bg)>>(uint(e)%32)))
*_i32(a,uint32(b4))=b5
cW= *_i32(a,uint32(w- -64))
aj=26
ak=21
b6=cW+(bP+(base.I32_rotl(N,aj)^base.I32_rotl(N,ak)^base.I32_rotl(N,P))+((aH^aF)&N^aH))+ay
al=30
am=19
Q=b6+(base.I32_rotl(v,al)^base.I32_rotl(v,am)^base.I32_rotl(v,e)+(v&(aG^ax)^aG&ax))
cX= *_i32(a,uint32(w+68))
an=bO+b6
b7=cX+aH+(an&(N^aF)^aF)+(base.I32_rotl(an,aj)^base.I32_rotl(an,ak)^base.I32_rotl(an,P))+bT
R=base.I32_rotl(Q,al)^base.I32_rotl(Q,am)^base.I32_rotl(Q,e)+(Q&(v^ax)^v&ax)+b7
cY= *_i32(a,uint32(w+72))
ao=aG+b7
b8=cY+aF+bV+(ao&(an^N)^N)+(base.I32_rotl(ao,aj)^base.I32_rotl(ao,ak)^base.I32_rotl(ao,P))
S=base.I32_rotl(R,al)^base.I32_rotl(R,am)^base.I32_rotl(R,e)+(R&(Q^v)^Q&v)+b8
cZ= *_i32(a,uint32(w+76))
ap=ax+b8
b9=cZ+N+bX+(ap&(ao^an)^an)+(base.I32_rotl(ap,aj)^base.I32_rotl(ap,ak)^base.I32_rotl(ap,P))
T=base.I32_rotl(S,al)^base.I32_rotl(S,am)^base.I32_rotl(S,e)+(S&(Q^R)^Q&R)+b9
c0= *_i32(a,uint32(w+80))
aq=v+b9
ca=c0+an+bZ+(aq&(ao^ap)^ao)+(base.I32_rotl(aq,aj)^base.I32_rotl(aq,ak)^base.I32_rotl(aq,P))
y=base.I32_rotl(T,al)^base.I32_rotl(T,am)^base.I32_rotl(T,e)+(T&(R^S)^R&S)+ca
c1= *_i32(a,uint32(w+84))
U=Q+ca
cb=c1+ao+b1+(U&(aq^ap)^ap)+(base.I32_rotl(U,aj)^base.I32_rotl(U,ak)^base.I32_rotl(U,P))
ar=base.I32_rotl(y,al)^base.I32_rotl(y,am)^base.I32_rotl(y,e)+(y&(T^S)^T&S)+cb
c2= *_i32(a,uint32(w+88))
au=cb+R
cc=c2+ap+b3+(au&(aq^U)^aq)+(base.I32_rotl(au,aj)^base.I32_rotl(au,ak)^base.I32_rotl(au,P))
az=base.I32_rotl(ar,al)^base.I32_rotl(ar,am)^base.I32_rotl(ar,e)+(ar&(y^T)^y&T)+cc
c3= *_i32(a,uint32(w+92))
aA=cc+S
cd=c3+aq+b5+(aA&(au^U)^U)+(base.I32_rotl(aA,aj)^base.I32_rotl(aA,ak)^base.I32_rotl(aA,P))
ce=base.I32_rotl(az,al)^base.I32_rotl(az,am)^base.I32_rotl(az,e)+(az&(ar^y)^ar&y)+cd
cf=cd+T
if uint32(f)<56{v=ce
aG=ar
bO=y
aH=au
ax=az
N=cf
w=w+32
aF=aA
bP=U
f=f+a2
continue
}
break
break
}
cg=U+aL
*_i32(a,uint32(l0)+28)=cg
ch=au+aB
*_i32(a,uint32(l0)+24)=ch
ci=aA+av
*_i32(a,uint32(l0)+20)=ci
cj=cf+u
*_i32(a,uint32(l0)+16)=cj
ck=y+aM
*_i32(a,uint32(l0)+12)=ck
cl=ar+aC
*_i32(a,uint32(l0)+8)=cl
cm=az+as
*_i32(a,uint32(l0)+4)=cm
cn=ce+r
*_i32(a,uint32(l0))=cn
co=bh-1
if co!=0{d=d- -64
bh=co
r=cn
u=cj
as=cm
av=ci
aB=ch
aC=cl
aL=cg
aM=ck
continue
}
break
break
}
return
}
func Fn20718(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,t int64
var e,g,p,f,u,d,b,h,q,i,r,j,s,k,c,l int32
if l2==0{goto a
}
n= *_i64(a,uint32(l0)+64)
o=n+base.I64_extend_i32_u(l2)<<3
if uint64(o)<uint64(n){goto d
}
e:e=l0+80
*_i64(a,uint32(l0)+64)=o
g= *_i32(a,uint32(l0)+208)
if g!=0{goto f
}
d=l1
b=l2
g:if uint32(b)<128{k=d
c=b
goto b
}
if d&7!=0{goto h
}
Fn20716(m,l0,d,int32(uint32(b)>>7))
a=m.M
s=b&127
k=d+b-s
c=s
b:if c==0{goto a
}
if c==0{l=c
goto c
}
base.MemoryCopy(m,e,k,c)
l=c
c: *_i32(a,uint32(l0)+208)=l
a:return
d:t= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l0)+72)=t+1
goto e
f:p=g+e
f=128-g
if uint32(l2)<uint32(f){goto i
}
if f!=0{goto j
}
k: *_i32(a,uint32(l0)+208)=0
Fn20716(m,l0,e,1)
a=m.M
d=l1+f
b=l2-f
goto g
i:if l2!=0{goto l
}
m:u= *_i32(a,uint32(l0)+208)
l=u+l2
goto c
l:base.MemoryCopy(m,p,l1,l2)
goto m
j:base.MemoryCopy(m,p,l1,f)
goto k
h:h=d
q=b
n:i=128
base.MemoryCopy(m,e,h,i)
Fn20716(m,l0,e,1)
a=m.M
r=h+i
j=q-i
if 127<uint32(j){h=r
q=j
goto n
}
k=r
c=j
goto b
}
func Fn20727(m*base.Module,l0 int32,l1 int32)int32{return 24442496
}
func Fn20732(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(112))
return
}
func Fn20734(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
base.MemoryFill(m,l0+32,int32(0),int32(76))
*_i32(a,uint32(l0)+108)=28
*_i64(a,uint32(l0)+24)= -4685344894838272089
*_i64(a,uint32(l0)+16)=7518782744944446257
*_i64(a,uint32(l0)+8)= -644479594506691305
*_i64(a,uint32(l0))=3926247204440088280
return 1
}
func Fn20742(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
b=32
base.MemoryFill(m,l0+b,int32(0),int32(76))
*_i32(a,uint32(l0)+108)=b
*_i64(a,uint32(l0)+24)=6620516960021240235
*_i64(a,uint32(l0)+16)= -7276294671082564993
*_i64(a,uint32(l0)+8)= -6534734903820487822
*_i64(a,uint32(l0))= -4942790177982912921
return 1
}
func Fn20753(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(216))
return
}
func Fn20755(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
func Fn20763(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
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
func Fn20789(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn20783(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn20793(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(400))
return
}
func Fn20799(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=0
base.MemoryFill(m,l0,a,int32(200))
*(*int32)(unsafe.Add(b,uint32(l0)+396))=a
*(*int32)(unsafe.Add(b,uint32(l0)+376))=a
return 1
}
func Fn20831(m*base.Module,l0 int32,l1 int32)int32{return 24444112
}
func Fn20833(m*base.Module,l0 int32,l1 int32)int32{return 24444176
}
func Fn20852(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(108))
return
}
func Fn20858(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=b
return
}
func Fn20866(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l1)+10)
*_i32(a,uint32(l0)+10)=b
return
}
func Fn20900(m*base.Module,l0 int32)int32{c:=m.M
var b,a int32
b= *(*int32)(unsafe.Add(c,uint32(l0)+140))
if b!=0{a=l0
}else{a=0
}
return a
}
func Fn20901(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+144)
c= *_i32(a,uint32(b)+12)
return c
}
func Fn20902(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+144)
c= *_i32(a,uint32(b))
return c
}
func Fn20935(m*base.Module,l0 int32)int32{return 24450848
}
func Fn21031(m*base.Module)int32{return 24453304
}
func Fn21042(m*base.Module,l0 int32)int32{return 24454608
}
func Fn21066(m*base.Module,l0 int32)int32{return 24455152
}
func Fn21070(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=1
if l1!=0{b=l1&a
}else{b=a
}
return b
}
func Fn21073(m*base.Module,l0 int32)int32{return 24455376
}
func Fn21080(m*base.Module,l0 int32)int32{return 24455488
}
func Fn21084(m*base.Module,l0 int32)int32{return 24472016
}
func Fn21087(m*base.Module,l0 int32){var a int32
Fn21465(m,24496704,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21092(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn19340(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21094(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn19342(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21096(m*base.Module,l0 int32){var a int32
Fn21465(m,24483360,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21099(m*base.Module,l0 int32){var a int32
Fn21465(m,24483552,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21102(m*base.Module,l0 int32){var a int32
Fn21465(m,24485104,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21105(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18233(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21107(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn18235(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21109(m*base.Module,l0 int32){var a int32
Fn21465(m,24486384,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21112(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn17700(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21114(m*base.Module,l0 int32){var a int32
Fn21465(m,24486592,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21122(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn17701(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21137(m*base.Module,l0 int32){var a int32
Fn21465(m,24496864,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21183(m*base.Module,l0 int32){var a int32
Fn21465(m,24492016,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21193(m*base.Module,l0 int32){var a int32
Fn21465(m,24492192,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21201(m*base.Module,l0 int32){var a int32
Fn21465(m,24491664,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21209(m*base.Module,l0 int32){var a int32
Fn21465(m,24491840,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21217(m*base.Module,l0 int32){var a int32
Fn21465(m,24498832,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21221(m*base.Module,l0 int32){var a int32
Fn21465(m,24498992,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21224(m*base.Module,l0 int32){var a int32
Fn21465(m,24499152,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21227(m*base.Module,l0 int32){var a int32
Fn21465(m,24499312,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21230(m*base.Module,l0 int32){var a int32
Fn21465(m,24499472,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21233(m*base.Module,l0 int32){var a int32
Fn21465(m,24499632,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21242(m*base.Module,l0 int32){var a int32
Fn21465(m,24499792,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21245(m*base.Module,l0 int32){var a int32
Fn21465(m,24499952,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21248(m*base.Module,l0 int32){var a int32
Fn21465(m,24500112,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21251(m*base.Module,l0 int32){var a int32
Fn21465(m,24500272,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21254(m*base.Module,l0 int32){var a int32
Fn21465(m,24500432,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21257(m*base.Module,l0 int32){var a int32
Fn21465(m,24500592,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21315(m*base.Module,l0 int32){var a int32
Fn21465(m,24494496,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21325(m*base.Module,l0 int32){var a int32
Fn21465(m,24494672,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21333(m*base.Module,l0 int32){var a int32
Fn21465(m,24494848,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21361(m*base.Module,l0 int32){var a int32
Fn21465(m,24493680,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21371(m*base.Module,l0 int32){var a int32
Fn21465(m,24493840,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21379(m*base.Module,l0 int32){var a int32
Fn21465(m,24494000,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21396(m*base.Module,l0 int32)int32{return 24472544
}
func Fn21398(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(l1&3!=0)
}
func Fn21479(m*base.Module,l0 int32,l1 int32)int32{return 24476048
}
func Fn21481(m*base.Module,l0 int32,l1 int32)int32{return 24476208
}
func Fn21491(m*base.Module,l0 int32,l1 int32)int32{return 24476432
}
func Fn21493(m*base.Module,l0 int32,l1 int32)int32{return 24476576
}
func Fn21500(m*base.Module,l0 int32,l1 int32)int32{return 28166656
}
func Fn21502(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21503(m,9284550,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21508(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+4)
c=Fn18404(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn21512(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21503(m,9286569,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21515(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21503(m,9186290,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21523(m*base.Module,l0 int32,l1 int32)int32{return 24477344
}
func Fn21525(m*base.Module,l0 int32,l1 int32)int32{return 24477616
}
func Fn21536(m*base.Module,l0 int32){var a int32
Fn21534(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21541(m*base.Module,l0 int32,l1 int32)int32{return 24478064
}
func Fn21543(m*base.Module,l0 int32,l1 int32)int32{return 24478224
}
func Fn21545(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21546(m,l0,9380371)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21547(m*base.Module,l0 int32,l1 int32)int32{return 24478368
}
func Fn21549(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21546(m,l0,9392411)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21550(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21546(m,l0,9409721)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21554(m*base.Module,l0 int32,l1 int32)int32{return 24478560
}
func Fn21561(m*base.Module,l0 int32,l1 int32)int32{return 24478848
}
func Fn21562(m*base.Module,l0 int32,l1 int32)int32{return 24478960
}
func Fn21570(m*base.Module,l0 int32,l1 int32)int32{return 24479104
}
func Fn21571(m*base.Module,l0 int32,l1 int32)int32{return 24479376
}
func Fn21579(m*base.Module,l0 int32,l1 int32)int32{return 24479504
}
func Fn21580(m*base.Module,l0 int32,l1 int32)int32{return 24479616
}
func Fn21588(m*base.Module,l0 int32,l1 int32)int32{return 24479744
}
func Fn21589(m*base.Module,l0 int32,l1 int32)int32{return 24479888
}
func Fn21597(m*base.Module,l0 int32,l1 int32)int32{return 24480016
}
func Fn21598(m*base.Module,l0 int32,l1 int32)int32{return 24480160
}
func Fn21607(m*base.Module,l0 int32,l1 int32)int32{return 24480288
}
func Fn21608(m*base.Module,l0 int32,l1 int32)int32{return 24480448
}
func Fn21616(m*base.Module,l0 int32,l1 int32)int32{return 24480576
}
func Fn21617(m*base.Module,l0 int32,l1 int32)int32{return 24480688
}
func Fn21625(m*base.Module,l0 int32,l1 int32)int32{return 24480832
}
func Fn21626(m*base.Module,l0 int32,l1 int32)int32{return 24480992
}
func Fn21634(m*base.Module,l0 int32,l1 int32)int32{return 24481120
}
func Fn21635(m*base.Module,l0 int32,l1 int32)int32{return 24481264
}
func Fn21644(m*base.Module,l0 int32,l1 int32)int32{return 24481488
}
func Fn21646(m*base.Module,l0 int32,l1 int32)int32{return 24481680
}
func Fn21650(m*base.Module,l0 int32,l1 int32)int32{return 24481728
}
func Fn21651(m*base.Module,l0 int32,l1 int32)int32{return 24481856
}
func Fn21660(m*base.Module,l0 int32,l1 int32)int32{return 24481984
}
func Fn21661(m*base.Module,l0 int32,l1 int32)int32{return 24482096
}
func Fn21668(m*base.Module,l0 int32)int32{var a,b int32
a=Fn18869(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(a!=0)
}
func Fn21676(m*base.Module,l0 int32,l1 int32)int32{return 24482224
}
func Fn21677(m*base.Module,l0 int32,l1 int32)int32{return 24482560
}
func Fn21690(m*base.Module,l0 int32,l1 int32)int32{return 24482704
}
func Fn21704(m*base.Module,l0 int32,l1 int32)int32{return 24482864
}
func Fn21716(m*base.Module,l0 int32,l1 int32)int32{return 24483008
}
func Fn21723(m*base.Module,l0 int32,l1 int32)int32{return 24483136
}
func Fn21732(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(l0!=0)
}
func Fn21733(m*base.Module,l0 int32,l1 int32)int32{return 24483264
}
func Fn21735(m*base.Module,l0 int32,l1 int32)int32{return 24483296
}
func Fn21736(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21737(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21744(m*base.Module,l0 int32,l1 int32)int32{return 24483744
}
func Fn21749(m*base.Module,l0 int32){var a int32
Fn18147(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21751(m*base.Module,l0 int32)int32{return 24483872
}
func Fn21753(m*base.Module,l0 int32)int32{return 24484240
}
func Fn21760(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18184(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21761(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21762(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21765(m*base.Module,l0 int32,l1 int32)int32{return 24484864
}
func Fn21766(m*base.Module,l0 int32)int32{return 9276512
}
func Fn21768(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
if l0==0{a=0
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=c
}
d=Fn18225(m,a)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn21772(m*base.Module,l0 int32,l1 int32)int32{return 24485328
}
func Fn21773(m*base.Module,l0 int32,l1 int32)int32{return 24485536
}
func Fn21777(m*base.Module,l0 int32){var a int32
Fn18226(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21779(m*base.Module,l0 int32)int32{return 24485568
}
func Fn21786(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18239(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21787(m*base.Module,l0 int32)int32{b:=m.M
var c,a,d,e int32
if l0==0{a=0
}else{c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
a=c
}
d=Fn17752(m,a,0)
b=m.M
e=m.ExcPending
if e!=0{return 0
}
return d
}
func Fn21793(m*base.Module,l0 int32,l1 int32)int32{return 24486976
}
func Fn21794(m*base.Module,l0 int32,l1 int32)int32{return 24487264
}
func Fn21798(m*base.Module,l0 int32){var a int32
Fn17726(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21799(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn21800(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21801(m*base.Module,l0 int32)int32{return 24487296
}
func Fn21803(m*base.Module,l0 int32)int32{return 24487968
}
func Fn21814(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn17722(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21819(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn21800(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21820(m*base.Module,l0 int32)int32{return 24491136
}
func Fn21821(m*base.Module,l0 int32)int32{return 24491616
}
func Fn21827(m*base.Module,l0 int32){var a int32
Fn18343(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21830(m*base.Module,l0 int32)int32{return 24492368
}
func Fn21832(m*base.Module,l0 int32)int32{return 24492528
}
func Fn21843(m*base.Module,l0 int32,l1 int32)int32{return 24492656
}
func Fn21846(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn18348(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21854(m*base.Module,l0 int32)int32{return 24492736
}
func Fn21855(m*base.Module,l0 int32)int32{return 24492896
}
func Fn21869(m*base.Module,l0 int32)int32{return 24493248
}
func Fn21872(m*base.Module,l0 int32)int32{return 24493296
}
func Fn21880(m*base.Module,l0 int32,l1 int32)int32{return 24493408
}
func Fn21885(m*base.Module,l0 int32)int32{return 24493456
}
func Fn21890(m*base.Module,l0 int32,l1 int32)int32{return 24493600
}
func Fn21892(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21891(m,l0,0,1457)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21893(m*base.Module,l0 int32){var a int32
Fn20671(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21901(m*base.Module,l0 int32)int32{return 24494240
}
func Fn21905(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn21906(m,l0,1457)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21908(m*base.Module,l0 int32,l1 int32)int32{return 24494432
}
func Fn21910(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21891(m,l0,0,1458)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21911(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn21906(m,l0,1458)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21912(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21891(m,l0,0,1459)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn21906(m,l0,1459)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21915(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21914(m,l0,0,1454)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21916(m*base.Module,l0 int32){var a int32
Fn20907(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21918(m*base.Module,l0 int32)int32{return 24495024
}
func Fn21920(m*base.Module,l0 int32)int32{return 24495248
}
func Fn21928(m*base.Module,l0 int32,l1 int32)int32{return 24495296
}
func Fn21937(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21914(m,l0,0,1455)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21939(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21914(m,l0,0,1456)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21945(m*base.Module,l0 int32)int32{return 24496384
}
func Fn21948(m*base.Module,l0 int32)int32{return 24496528
}
func Fn21953(m*base.Module,l0 int32,l1 int32)int32{return 24496592
}
func Fn21971(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21972(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21977(m*base.Module,l0 int32,l1 int32)int32{return 24497040
}
func Fn21982(m*base.Module,l0 int32){var a int32
Fn19369(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn21984(m*base.Module,l0 int32)int32{return 24497168
}
func Fn21992(m*base.Module,l0 int32)int32{var a,b int32
a=Fn21993(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn21995(m*base.Module,l0 int32,l1 int32)int32{return 24498608
}
func Fn21997(m*base.Module,l0 int32)int32{return 9328761
}
func Fn21999(m*base.Module,l0 int32){var a int32
Fn20896(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn22007(m*base.Module,l0 int32)int32{return 24500816
}
func Fn22011(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604120)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22014(m*base.Module,l0 int32,l1 int32)int32{return 24500976
}
func Fn22016(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8868735)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22018(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604363)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22020(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8869052)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22022(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604227)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22024(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8868865)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22026(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604074)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22028(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8868689)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22030(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604317)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22032(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8869006)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22034(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8604181)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22036(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22012(m,l0,8868819)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22044(m*base.Module,l0 int32,l1 int32)int32{return 24501136
}
func Fn22046(m*base.Module,l0 int32,l1 int32)int32{return 24501200
}
func Fn22054(m*base.Module,l0 int32,l1 int32)int32{return 24501408
}
func Fn22056(m*base.Module,l0 int32,l1 int32)int32{return 24501472
}
func Fn22068(m*base.Module,l0 int32,l1 int32)int32{return 24501712
}
func Fn22070(m*base.Module,l0 int32,l1 int32)int32{return 24501776
}
func Fn22078(m*base.Module,l0 int32)int32{return 24501952
}
func Fn22080(m*base.Module,l0 int32,l1 int32)int32{return 24502000
}
func Fn22088(m*base.Module,l0 int32,l1 int32)int32{return 24502208
}
func Fn22090(m*base.Module,l0 int32,l1 int32)int32{return 24502272
}
func Fn22091(m*base.Module,l0 int32)int32{var a,b int32
a=Fn22092(m,l0,24502576)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22101(m*base.Module,l0 int32,l1 int32)int32{return 24502672
}
func Fn22103(m*base.Module,l0 int32,l1 int32)int32{return 24502736
}
func Fn22104(m*base.Module,l0 int32)int32{var a,b int32
a=Fn22092(m,l0,24502848)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22112(m*base.Module,l0 int32)int32{return 24502992
}
func Fn22114(m*base.Module,l0 int32,l1 int32)int32{return 24503040
}
func Fn22124(m*base.Module,l0 int32,l1 int32)int32{return 24503184
}
func Fn22126(m*base.Module,l0 int32,l1 int32)int32{return 24503264
}
func Fn22136(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0)+136)=0
return 1
}
func Fn22157(m*base.Module,l0 int32,l1 int32)int32{return 24503584
}
func Fn22159(m*base.Module,l0 int32,l1 int32)int32{return 24503728
}
func Fn22175(m*base.Module,l0 int32,l1 int32)int32{return 24504192
}
func Fn22177(m*base.Module,l0 int32,l1 int32)int32{return 24504320
}
func Fn22196(m*base.Module,l0 int32,l1 int32)int32{return 24504768
}
func Fn22198(m*base.Module,l0 int32,l1 int32)int32{return 24504896
}
func Fn22203(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var a int32
a=1
*(*int32)(unsafe.Add(b,uint32(l0)+4))=a
return a
}
func Fn22204(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0)+4)=0
return 1
}
func Fn22207(m*base.Module,l0 int32,l1 int32)int32{return 24505328
}
func Fn22221(m*base.Module,l0 int32,l1 int32)int32{return 24505552
}
func Fn22222(m*base.Module,l0 int32,l1 int32)int32{return 24505680
}
func Fn22246(m*base.Module,l0 int32,l1 int32)int32{return 24507520
}
func Fn22260(m*base.Module)int32{return 27912192
}
func Fn22313(m*base.Module,l0 int32,l1 int32)int32{return 24509392
}
func Fn22315(m*base.Module,l0 int32,l1 int32)int32{return 24509504
}
func Fn22327(m*base.Module)int32{return 27912200
}
func Fn22369(m*base.Module)int32{return 27912208
}
func Fn22375(m*base.Module,l0 int32,l1 int32)int32{return 24510416
}
func Fn22377(m*base.Module,l0 int32,l1 int32)int32{return 24510464
}
func Fn22381(m*base.Module,l0 int32,l1 int32)int32{return 24510528
}
func Fn22387(m*base.Module)int32{return 27912216
}
func Fn22401(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+12)
c=Fn18465(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn22403(m*base.Module,l0 int32,l1 int32)int32{return 24510960
}
func Fn22425(m*base.Module,l0 int32,l1 int32)int32{return 24511744
}
func Fn22455(m*base.Module,l0 int32,l1 int32)int32{return 24514848
}
func Fn22471(m*base.Module)int32{return 27912224
}
func Fn22540(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn22541(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn22549(m*base.Module,l0 int32,l1 int32)int32{return 24516960
}
func Fn22551(m*base.Module,l0 int32,l1 int32)int32{return 24517072
}
func Fn22579(m*base.Module,l0 int32,l1 int32)int32{return 24517328
}
func Fn22580(m*base.Module,l0 int32,l1 int32)int32{return 24517440
}
func Fn22589(m*base.Module,l0 int32)int32{return 24517600
}
func Fn22595(m*base.Module,l0 int32)int32{return 24517760
}
func Fn22604(m*base.Module,l0 int32)int32{return 24518208
}
func Fn22655(m*base.Module,l0 int32,l1 int32)int32{return 24532624
}
func Fn22704(m*base.Module,l0 int32,l1 int32)int32{return 24534400
}
func Fn22705(m*base.Module,l0 int32,l1 int32)int32{return 24534592
}
func Fn22738(m*base.Module,l0 int32,l1 int32)int32{return 24535408
}
func Fn22739(m*base.Module,l0 int32,l1 int32)int32{return 24535488
}
func Fn22783(m*base.Module,l0 int32,l1 int32)int32{return 24540544
}
func Fn22791(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(168))
return
}
func Fn22800(m*base.Module,l0 int32,l1 int32)int32{return 24557232
}
func Fn22801(m*base.Module,l0 int32,l1 int32)int32{return 24557360
}
func Fn22811(m*base.Module,l0 int32,l1 int32)int32{return 24557488
}
func Fn22812(m*base.Module,l0 int32,l1 int32)int32{return 24557600
}
func Fn22895(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[33]))
return a
}
func Fn23005(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(b)+8)
return c
}
func Fn23024(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn23021(m,l0,l1-1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn23084(m*base.Module,l0 int32)int32{var a,b int32
a=Fn23085(m,l0,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn23087(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn23085(m,l0,1)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn23120(m*base.Module,l0 int32,l1 int32)int32{return 24563108
}
func Fn23142(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,uint32(l3)))=a
return a
}
func Fn23143(m*base.Module,l0 int32,l1 int64,l2 int32)int32{return 0
}
func Fn23146(m*base.Module)int32{return 4096
}
func Fn23147(m*base.Module,l0 int32)int32{var a int32
Fn23124(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn23148(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,uint32(l1)))=a
return a
}
func Fn23153(m*base.Module,l0 int32,l1 int32)int32{return 24563184
}
func Fn23154(m*base.Module,l0 int32,l1 int32)int32{return 24563260
}
func Fn23163(m*base.Module,l0 int32)int32{return 5633
}
func Fn23344(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var a int32
a=0
*(*int32)(unsafe.Add(b,uint32(l3)))=a
return a
}
func Fn23460(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=0
*(*uint16)(unsafe.Add(b,uint32(l0)+20))=uint16(a)
return 2
}
func Fn23636(m*base.Module,l0 int32,l1 int32){var a int32
Fn23325(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn23671(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
return base.B2i32(l1!=a)
}
func Fn23843(m*base.Module,l0 float64)float64{return base.F64_ceil(l0)
}
func Fn23845(m*base.Module,l0 float64)float64{return base.F64_floor(l0)
}
func Fn23907(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=0
Fn23902(m,l0,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn23908(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=0
Fn23903(m,l0,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn23909(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
a=0
Fn23901(m,l0,a,a)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn23934(m*base.Module,l0 int32){var a int32
Fn23935(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn23936(m*base.Module,l0 int32){var a int32
Fn23935(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn23939(m*base.Module,l0 int32){var a int32
Fn23940(m,l0,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn23941(m*base.Module,l0 int32){var a int32
Fn23940(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn23943(m*base.Module,l0 int32){Fn38023(m,l0-8)
return
}
func Fn23945(m*base.Module,l0 int32)int32{return(l0+7)& -8
}
func Fn24004(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+60))
return a&1
}
func Fn24035(m*base.Module,l0 int32)int32{var a,b int32
a=Fn23987(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn24121(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+12)=0
return
}
func Fn24144(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+96)
c= *_i32(a,uint32(b)+8)
return c
}
func Fn24145(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+12)
d= *_i32(a,uint32(c)+16)
return d
}
func Fn24221(m*base.Module,l0 int32)int32{var a int32
Fn24222(m,l0)
a=m.ExcPending
if a!=0{return 0
}
return 0
}
func Fn24235(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+4)))
return a
}
func Fn24243(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,uint32(l0)+24))=uint8(a)
return 0
}
func Fn24269(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+8)))
return a
}
func Fn24291(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a=1
*(*uint8)(unsafe.Add(b,uint32(l2)))=uint8(a)
return 0
}
func Fn24314(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{return 0
}
func Fn24407(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0+12)))
return a
}
func Fn24654(m*base.Module,l0 int32){var a int32
Fn25153(m,l0+16)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn24662(m*base.Module,l0 int32,l1 int32)int64{return-1
}
func Fn24695(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn24686(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn24715(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l1)+8)
c= *_i64(a,uint32(b)+32)
return base.B2i32(0<c)
}
func Fn24716(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l1)+8)
c= *_i64(a,uint32(b)+24)
return c
}
func Fn24730(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn37942(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(a== -1)
}
func Fn24734(m*base.Module,l0 int32,l1 int32){var a int32
Fn24732(m,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn24770(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,d,e,f,b int32
c= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+1936)=c
d= *_i32(a,uint32(l0)+296)
*_i32(a,uint32(l0)+1940)=d
e= *_i32(a,uint32(l0)+2164)
f=int32(*_u8(a,uint32(l0)+2163))
if f==4{b=65536
}else{b=0
}
*_i32(a,uint32(l0)+2164)=e&-65537|b
return
}
func Fn24780(m*base.Module,l0 int32,l1 int32,l2 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
b=base.I32_rem_s(a,l2)
return b
}
func Fn24781(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l2))
return base.B2i32(b==c)
}
func Fn24783(m*base.Module,l0 int32){var a int32
Fn24536(m,l0+256)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn24791(m*base.Module,l0 int32,l1 int32)int32{var a int32
a=Fn37990(m,l0,l1)
return a
}
func Fn24836(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return base.B2i32(a!=0)
}
func Fn24923(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=0
base.MemoryFill(m,l0+16,a,int32(76))
*(*int64)(unsafe.Add(b,uint32(l0)+8))=1167088121787636990
*(*int64)(unsafe.Add(b,uint32(l0)))= -1167088121787636991
return a
}
func Fn24924(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,k,d,g,l,e,f,b,n,p,o,c int32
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
a:return
b:k=h+1
goto c
f:Fn20622(m,l0,f,n)
a=m.M
o=f+b&-64
c=b&63
goto g
h:if l2!=0{goto i
}
j:p= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=p+l2
goto a
d:g=l0+24
l=g+d
if uint32(l2+d|l2)<64{goto h
}
e=64-d
if e!=0{goto k
}
l:Fn20622(m,l0,g,1)
a=m.M
base.MemoryFill(m,g,int32(0),int32(68))
f=l1+e
b=l2-e
goto e
k:base.MemoryCopy(m,l,l1,e)
goto l
i:base.MemoryCopy(m,l,l1,l2)
goto j
}
func Fn24925(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn20624(m,l0,l1)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn24960(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+72)))
return a&1
}
func Fn24989(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+4)=0
return
}
func Fn25004(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn25005(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn25015(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+277)))
return int32(uint32(a)>>7)
}
func Fn25029(m*base.Module,l0 int32,l1 int32,l2 int64)int32{return 26
}
func Fn25052(m*base.Module,l0 int32,l1 int32)int64{return 0
}
func Fn25054(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(b)+24)
return base.B2i32(c!=0)
}
func Fn25055(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l1)+8)
c=int64(*_u32(a,uint32(b)+20))
return c
}
func Fn25101(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var d int32
var e,f,b,g,h,c int64
d=l0+8
e= *_i64(a,uint32(l1))
f= *_i64(a,uint32(d))
b=e-f
if 9223372036853<b{c=9223372036854775807
}else{if b< -9223372036853{c=int64(-9223372036854775807-1)
}else{g=int64(*_i32(a,uint32(l1)+8))
h=int64(*_i32(a,uint32(d)+8))
c=g+b*1000000-h
}
}
return c
}
func Fn25143(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+204)))
return a&1
}
func Fn25147(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0+1256)+72)))
return a&1
}
func Fn25148(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0+1152)+72)))
return a&1
}
func Fn25167(m*base.Module,l0 int32,l1 int32){var a int32
Fn25165(m,l0,l1,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn25169(m*base.Module,l0 int32,l1 int32){var a int32
Fn25165(m,l0,l1,1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn25207(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *(*int32)(unsafe.Add(a,_consts[34]))
c= *_i32(a,uint32(b)+8)
return base.B2i32(c&16!=0)
}
func Fn25270(m*base.Module)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[35]))
return base.B2i32(a!=0)
}
func Fn25296(m*base.Module,l0 int32)int32{return base.B2i32(l0!=0)
}
func Fn25382(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a int32
if l3!=0{a=2
}else{a=1
}
return a
}
func Fn25399(m*base.Module,l0 int32,l1 int64,l2 int32)int32{var a,b int32
a=Fn37947(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn25430(m*base.Module,l0 int32)int32{return l0&2147483647
}
func Fn25431(m*base.Module,l0 int32)int32{return l0&65535
}
func Fn25447(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+28)
Fn25566(m,l1,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn25448(m*base.Module,l0 int32,l1 int32){var a int32
Fn25566(m,l1,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn25449(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+16)
Fn25566(m,l1,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn25450(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+20)
Fn25566(m,l1,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn25455(m*base.Module,l0 int32)int32{return l0<<26>>31&5
}
func Fn25468(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return base.B2i32(a==0)
}
func Fn25473(m*base.Module,l0 int32)int32{return base.B2i32(l0< -900)
}
func Fn25533(m*base.Module,l0 int32,l1 int32){c:=m.M
var a,b int32
a=8
b=(l1<<(uint(a)%32)|int32(uint32(l1)>>(uint(a)%32)))&65535
*(*uint16)(unsafe.Add(c,uint32(l0)))=uint16(b)
return
}
func Fn25534(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=8
*(*int32)(unsafe.Add(b,uint32(l0)))=int32(uint32((l1^base.I32_rotr(l1,int32(16)))&-16711936)>>(uint(a)%32))^base.I32_rotr(l1,a)
return
}
func Fn25535(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a=int32(*(*uint16)(unsafe.Add(c,uint32(l0))))
b=8
return(a<<(uint(b)%32)|int32(uint32(a)>>(uint(b)%32)))&65535
}
func Fn25536(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)))
b=8
return int32(uint32((a^base.I32_rotr(a,int32(16)))&-16711936)>>(uint(b)%32))^base.I32_rotr(a,b)
}
func Fn25558(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint16)(unsafe.Add(b,uint32(l0))))
return base.B2i32(a==256)
}
func Fn25569(m*base.Module,l0 int32,l1 int32,l2 int32)int32{g:=m.M
var c,d,e,a,b,h int32
var f int64
c=0
if l0==c{a=c
}else{f=base.I64_extend_i32_u(l0)*base.I64_extend_i32_u(l1)
d=base.I32_wrap_i64(f)
if uint32(l0|l1)<65536{a=d
}else{if base.I32_wrap_i64(int64(uint64(f)>>32))!=0{e= -1
}else{e=d
}
a=e
}
}
b=Fn38022(m,a)
g=m.M
if b==0{}else{h=int32(*(*uint8)(unsafe.Add(g,uint32(b-4))))
if h&3==0{}else{if a==0{}else{base.MemoryFill(m,b,int32(0),a)
}
}
}
return b
}
func Fn25570(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn38025(m,l0,l1)
return a
}
func Fn25578(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
return base.B2i32(a== -1)
}
func Fn25604(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0))=0
return 1
}
func Fn25609(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn18459(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn25677(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{return 0
}
func Fn25713(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{return 0
}
func Fn25785(m*base.Module,l0 int32,l1 int32){var a int32
Fn25824(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn25845(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn25846(m,l0,l1,0)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn25927(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return base.B2i32(8<uint32(a))
}
func Fn25942(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-7)<3)
}
func Fn25950(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(uint32(l0)<2)&base.B2i32(uint32(l1)<4)
}
func Fn26027(m*base.Module,l0 float32)float32{return base.F32_floor(base.F32_add(l0,float32(0.5)))
}
func Fn26074(m*base.Module,l0 int32,l1 int32)int32{var a int64
a=base.I64_div_s(base.I64_extend_i32_s(l0)<<16,base.I64_extend_i32_s(l1))
return base.I32_wrap_i64(a)
}
func Fn26112(m*base.Module,l0 int32)int32{f:=m.M
var c,d,a,e,b int32
c=0
d=11
if uint64(2147418112-base.I64_extend_i32_u(d))<uint64(base.I64_extend_i32_u(l0)){b=c
}else{a=Fn38022(m,l0+d)
f=m.M
if a==0{b=c
}else{e=(a+11)& -8
*(*int32)(unsafe.Add(f,uint32(e-4)))=a
b=e
}
}
return b
}
func Fn26116(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
return base.B2i32(a==0)
}
func Fn26117(m*base.Module,l0 int32){var a int32
Fn26118(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn26180(m*base.Module,l0 int32){a:=m.M
var b int32
if l0!=0{if l0!=0{b= *_i32(a,uint32(l0-4))
Fn38023(m,b)
a=m.M
}else{}
}else{}
return
}
func Fn26895(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l1)+uint32(_consts[36]))=0
return 1
}
func Fn26898(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l1)+224)=0
return 1
}
func Fn26940(m*base.Module,l0 int32,l1 int32)int32{return 4
}
func Fn27015(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[37])))
return a
}
func Fn27016(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0<<2)+uint32(_consts[38])))
return a
}
func Fn27025(m*base.Module,l0 int32){b:=m.M
var a int32
a=0
*(*uint16)(unsafe.Add(b,uint32(l0)))=uint16(a)
return
}
func Fn27066(m*base.Module,l0 int32)int32{e:=m.M
var c,a,f,d,b,i,g,h int32
c=l0+8
a= *(*int32)(unsafe.Add(e,uint32(c)+16))
f=int32(*(*uint16)(unsafe.Add(e,uint32(c)+20)))
d=int32(uint32(f&-256)>>1)+4
b=d<<16
i=base.B2i32(uint32(a)<uint32(b))
if uint32(a)<uint32(b){g=0
}else{g=b
}
if uint32(a)<uint32(b){h=d
}else{h=f-d
}
Fn27038(m,c,a-g,h)
e=m.M
return i
}
func Fn27073(m*base.Module,l0 int32)int32{var a,b int32
a=Fn26910(m,l0,3)
b=m.ExcPending
if b!=0{return 0
}
return base.I32_extend8_s(a)
}
func Fn27111(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){return
}
func Fn27483(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d int32
a=l0+16
c=int32(*(*int16)(unsafe.Add(b,uint32(a)+26)))
d= *(*int32)(unsafe.Add(b,uint32(a)+8))
return c+d<<3+10
}
func Fn27495(m*base.Module,l0 int32,l1 int32){var a,b,c int32
a=5
for{if 0<a{b=1
c=a-b
Fn27475(m,l1,int32(uint32(l0)>>(uint(c)%32))&b)
a=c
continue
}
break
break
}
return
}
func Fn29122(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){return
}
func Fn29132(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn29077(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(a==0)
}
func Fn29185(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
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
return int32(uint32(a)>>31)
}
func Fn29254(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0+l1<<4)+8))
return a
}
func Fn29255(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0+l1<<4)+16))
return a
}
func Fn29331(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b=int32(*_i16(a,uint32(l0)))
c=int32(*_i16(a,uint32(l1)))
return b-c
}
func Fn29667(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0))=65793
return
}
func Fn29926(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l1)))
return a
}
func Fn29927(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l1-4)))
return a
}
func Fn29948(m*base.Module,l0 int32,l1 int32)int32{return-16777216
}
func Fn29949(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
return a
}
func Fn30191(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+20))
return base.B2i32(a==0)
}
func Fn30505(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+156)=0
return
}
func Fn30591(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3))=0
return
}
func Fn30592(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3))=l2
return
}
func Fn30685(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+460)
*_i32(a,uint32(b)+32)=1
return
}
func Fn30701(m*base.Module,l0 int32,l1 int32)int32{var a int32
a=base.I32_div_s(l0+l1-1,l1)
return a
}
func Fn30704(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l1,l0,int32(128))
return
}
func Fn30725(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int32
a=Fn38025(m,l3,l2)
return a
}
func Fn30740(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l1))
return base.B2i32(b==c)
}
func Fn30859(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,j,c,d,e,f,k,l,n,o,g,p,q,h,r int32
var s,x,t,u,v,w int32
i=l0+20
b=0
if i==b{}else{if l1==0{}else{j=int32(*_u16(a,uint32(i)+2))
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
x=f+8
if uint32(x)<uint32(c+j<<3){f=x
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
*_i32(a,uint32(l1)+8)=w
*_i32(a,uint32(l1))=u
*_i32(a,uint32(l1)+12)=v
*_i32(a,uint32(l1)+4)=t
}
}
return
}
func Fn30868(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0)+56)=40
return 0
}
func Fn30876(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+24)
Fn30821(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn30880(m*base.Module,l0 int32){var a int32
Fn30881(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn30954(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+228)))
return a
}
func Fn30967(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[39]))
if c==0{goto a
}
a=25726164
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn30985(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+364))
return a
}
func Fn31017(m*base.Module,l0 int32){a:=m.M
*_i32(a,uint32(l0)+16)=0
return
}
func Fn31069(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return int32(uint32(a)>>9)&1
}
func Fn31097(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[40]))
if c==0{goto a
}
a=25733108
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31116(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return 7
}
func Fn31118(m*base.Module,l0 int32){a:=m.M
*_i64(a,uint32(l0)+16)=0
return
}
func Fn31121(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[41]))
if c==0{goto a
}
a=25735556
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31138(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[42]))
if c==0{goto a
}
a=25735876
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31153(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[43]))
if c==0{goto a
}
a=25736852
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31164(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[44]))
if c==0{goto a
}
a=25737428
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31174(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return 12
}
func Fn31175(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return 12
}
func Fn31181(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[45]))
if c==0{goto a
}
a=25738020
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31202(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[46]))
if c==0{goto a
}
a=25741860
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31203(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l0)+16)=l1
return 0
}
func Fn31305(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var v,w,c,l,x,g,h,d,n,y,i,j,o,p,q,r int32
var s,z,k,e,A,B,t,u,b,f int32
v=int32(*_u8(a,uint32(l0)+8))
if v&2==0{goto e
}
w= *_i32(a,uint32(l1))
if w!=0{goto f
}
c= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(l1)+12)
if l!=0{goto g
}
g=c
h:h= *_i32(a,uint32(l1)+8)
d=23
n= *_i32(a,uint32(l1)+16)
if n!=0{goto i
}
i=h
j:if h!=0{goto k
}
j=g
l:if c!=0{goto m
}
o=j
n:p=(o+32)& -64
if p==0{b=d
goto a
}
if c!=0{goto o
}
q=i
p:r=(q+32)& -64
if r==0{b=d
goto a
}
s= *_i32(a,uint32(l0)+28)
if s<=0{b=d
goto a
}
z= *_i32(a,uint32(l0)+32)
k=0
e=z+8
q:A= *_i32(a,uint32(e+4))
if r!=(A+32)&-64{goto c
}
B= *_i32(a,uint32(e))
if p!=(B+32)&-64{goto c
}
t=0
if l2==t{b=t
goto a
}
*_i32(a,uint32(l2))=k
f=0
b:return f
e:f=35
goto b
f:f=7
goto b
g:x=base.I32_div_s(l*c+36,int32(72))
g=x
goto h
i:y=base.I32_div_s(n*h+36,int32(72))
i=y
goto j
a:f=b
goto b
k:j=i
goto l
m:o=g
goto n
o:q=j
goto p
d:b=d
goto a
c:u=k+1
if s!=u{k=u
e=e+16
goto q
}
goto d
goto d
}
func Fn31391(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[47]))
if c==0{goto a
}
a=25765268
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31417(m*base.Module,l0 int32)int32{return l0+100
}
func Fn31418(m*base.Module,l0 int32)int32{return l0+112
}
func Fn31419(m*base.Module,l0 int32)int32{return l0+140
}
func Fn31427(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
Fn30730(m,b,l0)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn31459(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=0
*(*uint16)(unsafe.Add(b,uint32(l0)+64))=uint16(a)
return a
}
func Fn31461(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[48]))
if c==0{goto a
}
a=25765604
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31468(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[49]))
if c==0{goto a
}
a=25765796
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31483(m*base.Module,l0 int32,l1 int32){var a int32
Fn30730(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn31499(m*base.Module,l0 int32){c:=m.M
var d,e,a,j,b,i,k,f,g,h int32
d= *(*int32)(unsafe.Add(c,uint32(l0)+8))
e= *(*int32)(unsafe.Add(c,uint32(l0)))
if uint32(d)<=uint32(e){h=e
goto b
}
a=e
c:j=int32(*(*uint8)(unsafe.Add(c,uint32(a))))
switch j{case 0,9,10,12,13,32:f=a
goto a
default:h=a
case 37:goto d
}
b: *(*int32)(unsafe.Add(c,uint32(l0)))=h
return
e:h=g
goto b
a:g=f+1
if uint32(g)<uint32(d){a=g
goto c
}
goto e
d:b=a+1
i=37
f:switch i-10{case 0,3:goto g
default:}
if d!=b{goto h
}
f=d
goto a
g:f=b-1
goto a
h:k=int32(*(*uint8)(unsafe.Add(c,uint32(b))))
b=b+1
i=k
goto f
}
func Fn31587(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var c,a,d,g,h,e,f int32
if l1==0{goto a
}
c= *(*int32)(unsafe.Add(b,_consts[50]))
if c==0{goto a
}
a=25828980
d=c
b:g=Fn37990(m,d,l1)
b=m.M
if g==0{goto c
}
e= *(*int32)(unsafe.Add(b,uint32(a+4)))
if e!=0{a=a+8
d=e
goto b
}
a:f=0
d:return f
c:h= *(*int32)(unsafe.Add(b,uint32(a)))
f=h
goto d
}
func Fn31640(m*base.Module,l0 int32)int32{return 28246904
}
func Fn31641(m*base.Module,l0 int32)int32{var a,b int32
a=Fn31667(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31642(m*base.Module,l0 int32){var a,b,c int32
a=Fn31667(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn31644(m*base.Module,l0 int32)int32{return 8460865
}
func Fn31658(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34784(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31659(m*base.Module,l0 int32){var a,b,c int32
a=Fn34784(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn31660(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34814(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31661(m*base.Module,l0 int32){var a,b,c int32
a=Fn34814(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn31662(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34792(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31663(m*base.Module,l0 int32){var a,b,c int32
a=Fn34792(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn31723(m*base.Module,l0 int32)int32{return 25830128
}
func Fn31752(m*base.Module,l0 int32){var a int32
Fn33742(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn31766(m*base.Module,l0 int32)int32{return 8905932
}
func Fn31774(m*base.Module,l0 int32)int32{return 25834384
}
func Fn31788(m*base.Module,l0 int32)int32{return 28246960
}
func Fn31797(m*base.Module,l0 int32)int32{return 28246992
}
func Fn31799(m*base.Module,l0 int32)int32{var a,b int32
a=Fn31921(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31802(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3))=16
return
}
func Fn31803(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*int8)(unsafe.Add(b,uint32(l0)+97)))
return a
}
func Fn31811(m*base.Module,l0 int32)int32{return 28246993
}
func Fn31813(m*base.Module,l0 int32)int32{return 9113292
}
func Fn31818(m*base.Module,l0 int32)int32{return 1824665
}
func Fn31819(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(0<l1)
}
func Fn31821(m*base.Module,l0 int32)int32{return 284
}
func Fn31824(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32308(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31826(m*base.Module,l0 int32)int32{return 28247004
}
func Fn31833(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32298(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn31835(m*base.Module,l0 int32)int32{return 28247005
}
func Fn31837(m*base.Module,l0 int32)int32{return 8817723
}
func Fn31840(m*base.Module,l0 int32)int32{return 28247020
}
func Fn31843(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
*_i32(a,uint32(l2))=16
return 0
}
func Fn31862(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+76))
return a
}
func Fn31865(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+80))
return a
}
func Fn31876(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+84))
return int32(uint32(a)>>(uint(l1)%32))&1
}
func Fn31885(m*base.Module,l0 int32)int32{return 28247032
}
func Fn31897(m*base.Module,l0 int32)int32{return 28247033
}
func Fn31906(m*base.Module,l0 int32)int32{return 28247034
}
func Fn31984(m*base.Module,l0 int32)int32{return 28247035
}
func Fn31990(m*base.Module,l0 int32){var a int32
Fn34280(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn32006(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn35521(m,28247040)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn32019(m*base.Module,l0 int32)int32{return 28247116
}
func Fn32020(m*base.Module,l0 int32)int32{return 28247117
}
func Fn32022(m*base.Module,l0 int32)int32{return 9113940
}
func Fn32027(m*base.Module,l0 int32)int32{return 1723856
}
func Fn32029(m*base.Module,l0 int32)int32{return 8
}
func Fn32031(m*base.Module,l0 int32)int32{return 8779679
}
func Fn32033(m*base.Module,l0 int32)int32{return-285019
}
func Fn32034(m*base.Module,l0 int32,l1 int32)int32{return l1
}
func Fn32036(m*base.Module,l0 int32)int32{return 28247128
}
func Fn32059(m*base.Module,l0 int32)int32{return 28247129
}
func Fn32089(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn32082(m,l0,l1+4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn32090(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,e,b,f,g,h,d,i,j,k int32
_=j
c=l1+4
e=m.G0
b=e-16
m.G0=b
f= *_i32(a,uint32(c)+124)
g= *_i32(a,uint32(c)+4)
h=int32(*_u8(a,uint32(c)))
if h!=0{d=g
}else{d=l1+8
}
*_i32(a,uint32(b)+12)=f<<1+d
i= *_i32(a,uint32(c)+128)
j=Fn35510(m,l0,0,b+12,i)
a=m.M
k= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=k
m.G0=b+16
return
}
func Fn32103(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(b)+4)
return base.B2i32(c!= -1)
}
func Fn32109(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+16))
return base.B2i32(a<=0)
}
func Fn32110(m*base.Module,l0 int32)int32{return 28247130
}
func Fn32135(m*base.Module,l0 int32)int32{return 8766413
}
func Fn32150(m*base.Module,l0 int32)int32{return 8436115
}
func Fn32170(m*base.Module,l0 int32)int32{return-3760
}
func Fn32171(m*base.Module,l0 int32)int32{return 28247140
}
func Fn32174(m*base.Module,l0 int32)int32{return 8766600
}
func Fn32183(m*base.Module,l0 int32)int32{return 28247156
}
func Fn32184(m*base.Module,l0 int32)int32{return 79
}
func Fn32185(m*base.Module,l0 int32)int32{return 9114130
}
func Fn32198(m*base.Module,l0 int32)int32{return 1948440
}
func Fn32205(m*base.Module,l0 int32)int32{return 8796923
}
func Fn32212(m*base.Module,l0 int32)int32{return 9152365
}
func Fn32214(m*base.Module,l0 int32)int32{return 1948439
}
func Fn32215(m*base.Module,l0 int32)int32{return 9150156
}
func Fn32223(m*base.Module,l0 int32)int32{return 9149731
}
func Fn32225(m*base.Module,l0 int32)int32{return 28247177
}
func Fn32226(m*base.Module,l0 int32)int32{return 28247178
}
func Fn32227(m*base.Module,l0 int32)int32{return 28247179
}
func Fn32228(m*base.Module,l0 int32)int32{return 28247180
}
func Fn32229(m*base.Module,l0 int32)int32{return 28247181
}
func Fn32230(m*base.Module,l0 int32)int32{return 28247196
}
func Fn32232(m*base.Module,l0 int32)int32{return 9423714
}
func Fn32238(m*base.Module,l0 int32)int32{return 28247197
}
func Fn32242(m*base.Module,l0 int32)int32{return 8905990
}
func Fn32248(m*base.Module,l0 int32)float64{return float64(0)
}
func Fn32251(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32087(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32252(m*base.Module,l0 int32){var a,b,c int32
a=Fn32087(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32283(m*base.Module,l0 int32,l1 int32)int32{return l0+4
}
func Fn32284(m*base.Module,l0 int32,l1 int32)int32{return l0+72
}
func Fn32285(m*base.Module,l0 int32)int32{return 28247252
}
func Fn32286(m*base.Module,l0 int32){a:=m.M
var b,c int32
b=3
c=10
*_u8(a,uint32(l0)+10)=uint8(b)
*_u16(a,uint32(l0)+8)=uint16(c)
*_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=25849780
return
}
func Fn32304(m*base.Module,l0 int32)int32{return 28247253
}
func Fn32309(m*base.Module,l0 int32)int32{return 28247254
}
func Fn32310(m*base.Module,l0 int32)int32{return 28247255
}
func Fn32318(m*base.Module,l0 int32)int32{return l0+76
}
func Fn32345(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+108)=0
return
}
func Fn32353(m*base.Module,l0 int32){var a,b,c int32
a=Fn32061(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32362(m*base.Module,l0 int32)int32{return 28247256
}
func Fn32369(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
*_i32(a,uint32(l3)+8)=0
return
}
func Fn32400(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+40)=0-l1
return
}
func Fn32417(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+16)))
return a&1
}
func Fn32420(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return int32(uint32(a^-1)>>31)
}
func Fn32425(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+16)))
return int32(uint32(a&2)>>1)
}
func Fn32426(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+16)))
return int32(uint32(a&4)>>2)
}
func Fn32490(m*base.Module,l0 int32){var a,b,c int32
a=Fn32489(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32497(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l1))=0
return
}
func Fn32530(m*base.Module,l0 int32){var a,b,c int32
a=Fn32529(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32531(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32529(m,l0-4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32538(m*base.Module,l0 int32){var a,b,c int32
a=Fn32537(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32555(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+260)))
return a
}
func Fn32557(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+261)))
return a
}
func Fn32570(m*base.Module,l0 int32){var a,b,c int32
a=Fn31912(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32571(m*base.Module,l0 int32)int32{a:=m.M
*_i32(a,uint32(l0))=0
return l0
}
func Fn32581(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+69)))
return a
}
func Fn32586(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0+4)+128))
return a
}
func Fn32588(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+269)))
return a
}
func Fn32646(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32645(m,l0-4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32647(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+12)))
return a
}
func Fn32653(m*base.Module,l0 int32){var a,b,c int32
a=Fn32652(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32654(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32652(m,l0-4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32656(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32652(m,l0-8)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32663(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn32664(m,l1,l0,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn32670(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+205)))
return a
}
func Fn32671(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+404)))
return a
}
func Fn32672(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+364)))
return a
}
func Fn32675(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+96))
return base.B2i32(0<a)
}
func Fn32676(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+203)))
return a
}
func Fn32699(m*base.Module,l0 int32)int32{return 999
}
func Fn32704(m*base.Module,l0 int32)int32{return l0-4
}
func Fn32705(m*base.Module,l0 int32){var a int32
Fn33742(m,l0-4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn32719(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)))
return base.B2i32(a==2)
}
func Fn32756(m*base.Module,l0 int32)int32{var a,b int32
a=Fn32061(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32775(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=l1
*(*uint8)(unsafe.Add(b,uint32(l0)+96))=uint8(a)
return
}
func Fn32776(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=l1
*(*uint8)(unsafe.Add(b,uint32(l0)+97))=uint8(a)
return
}
func Fn32784(m*base.Module,l0 int32,l1 int32){b:=m.M
var a int32
a=l1
*(*uint8)(unsafe.Add(b,uint32(l0)+76))=uint8(a)
return
}
func Fn32798(m*base.Module,l0 int32)int32{return 7
}
func Fn32799(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b int32
a=Fn32783(m,l1,l2,l4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32809(m*base.Module,l0 int32){var a,b,c int32
a=Fn32845(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32822(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,c,b,p,g,j,q,k,h,r,s,d,l,e,n,t int32
var o,u,v,i int32
f= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l1))
p= *_i32(a,uint32(b)+8)
g=int32(*_i16(a,uint32(b)+4))
if g<0{goto c
}
j=g>>5
d:if uint32(j)<=uint32(c){d=65535
goto a
}
q= *_i32(a,uint32(b)+16)
if g&2!=0{goto e
}
k=q
f:h=int32(*_u16(a,uint32(c<<1+k)))
if h&64512!=55296{d=h
goto a
}
r= *_i32(a,uint32(l1)+8)
if r<=c+1{d=h
goto a
}
s=Fn35538(m,b,c)
a=m.M
e=s
g:n=base.B2i32(e==f)
if e==f{i=n
goto b
}
t=int32(*_u8(a,uint32(l1)+12))
if t&1==0{i=n
goto b
}
o=1
u=Fn34913(m,e,o)
a=m.M
v=Fn34913(m,f,o)
a=m.M
i=base.B2i32(u==v)
b:return i
a:if d&63488==55296{goto h
}
l=d
i:e=l
goto g
c:j=p
goto d
e:k=b+6
goto f
h:l= -1
goto i
}
func Fn32840(m*base.Module,l0 int32){var a,b,c int32
a=Fn32844(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn32854(m*base.Module,l0 int32,l1 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+64)=b
return
}
func Fn32859(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,l,v,n,o,p,c,d,w,i,q,x,r,j,y int32
var e,s,f,k,t,z,u,A,B,b int32
g=l0+4
h=0
l=int32(*_u16(a,uint32(g)+4))
if l&1!=0{b=h
goto a
}
v= *_i32(a,uint32(g)+8)
n=base.I32_extend16_s(l)
if n<0{goto c
}
o=n>>5
d:if o==0{b=h
goto a
}
p= *_i32(a,uint32(l1)+8)
c= *_i32(a,uint32(l1)+4)
if p==c{b=h
goto a
}
d= *_i32(a,uint32(l1))
w= *_i32(a,uint32(d)+8)
i=int32(*_i16(a,uint32(d)+4))
if i<0{goto e
}
q=i>>5
f:if uint32(q)<=uint32(c){e=65535
goto b
}
x= *_i32(a,uint32(d)+16)
if i&2!=0{goto g
}
r=x
h:j=int32(*_u16(a,uint32(c<<1+r)))
if j&64512!=55296{e=j
goto b
}
if p<=c+1{e=j
goto b
}
y=Fn35538(m,d,c)
a=m.M
f=y
i:k=Fn35538(m,g,0)
a=m.M
t=base.B2i32(f==k)
if f==k{b=t
goto a
}
z=int32(*_u8(a,uint32(l1)+12))
if z&1==0{b=t
goto a
}
u=1
A=Fn34913(m,f,u)
a=m.M
B=Fn34913(m,k,u)
a=m.M
b=base.B2i32(A==B)
a:return b
c:o=v
goto d
b:if e&63488==55296{goto j
}
s=e
k:f=s
goto i
e:q=w
goto f
g:r=d+6
goto h
j:s= -1
goto k
}
func Fn32868(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+68)))
return int32(uint32(a)>>7)
}
func Fn32873(m*base.Module,l0 int32,l1 int32)int32{d:=m.M
var a,e,c,b int32
a=1
e=int32(*(*uint8)(unsafe.Add(d,uint32(l1)+4)))
if e!=a{b=a
}else{c= *(*int32)(unsafe.Add(d,uint32(l1)+68))
if c&64!=0{b=a
}else{b=int32(uint32(c&128)>>7)
}
}
return b
}
func Fn32876(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+68)))
return int32(uint32(a&2)>>1)
}
func Fn32879(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l1)+68)))
return int32(uint32(a&4)>>2)
}
func Fn32882(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l2)+64)=b
return
}
func Fn32903(m*base.Module,l0 int32)int32{return 28248136
}
func Fn32912(m*base.Module,l0 int32)int32{return 28248137
}
func Fn32919(m*base.Module,l0 int32)int32{var a,b int32
a=Fn33564(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn32923(m*base.Module,l0 int32)int32{return 28248138
}
func Fn32945(m*base.Module,l0 int32)int32{return 8766385
}
func Fn32957(m*base.Module,l0 int32)int32{return 28248141
}
func Fn32958(m*base.Module,l0 int32)int32{return 622
}
func Fn32979(m*base.Module,l0 int32)int32{return 28248164
}
func Fn32985(m*base.Module,l0 int32)int32{return 28248165
}
func Fn32986(m*base.Module,l0 int32)int32{return 28248166
}
func Fn32988(m*base.Module,l0 int32)int32{return 28248167
}
func Fn32994(m*base.Module,l0 int32)int32{return 28248168
}
func Fn32998(m*base.Module,l0 int32)int32{return 28248169
}
func Fn32999(m*base.Module,l0 int32)int32{return 28248170
}
func Fn33003(m*base.Module,l0 int32)int32{return 28248171
}
func Fn33004(m*base.Module,l0 int32,l1 int64)int64{return l1
}
func Fn33005(m*base.Module,l0 int32,l1 float64)float64{return l1
}
func Fn33006(m*base.Module,l0 int32,l1 float64,l2 float64)float64{return l1
}
func Fn33007(m*base.Module,l0 int32)int32{return 61
}
func Fn33009(m*base.Module,l0 int32,l1 int64)int64{c:=m.M
var a,b int64
a= *(*int64)(unsafe.Add(c,uint32(l0)+16))
b=base.I64_div_s(l1,a)
return b
}
func Fn33011(m*base.Module,l0 int32,l1 float64,l2 float64)float64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+16))
return base.F64_mul(l1,base.F64_convert_i64_s(a))
}
func Fn33012(m*base.Module,l0 int32,l1 float64)float64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+16))
return base.F64_convert_i64_s(a)
}
func Fn33013(m*base.Module,l0 int32)int32{return 60
}
func Fn33014(m*base.Module,l0 int32,l1 int64)int64{c:=m.M
var a,b int64
a= *(*int64)(unsafe.Add(c,uint32(l0)+16))
b=base.I64_rem_s(l1,a)
return b
}
func Fn33017(m*base.Module,l0 int32)int32{return 62
}
func Fn33018(m*base.Module,l0 int32,l1 float64)float64{return base.F64_floor(l1)
}
func Fn33019(m*base.Module,l0 int32,l1 float64,l2 float64)float64{return base.F64_add(l1,l2)
}
func Fn33020(m*base.Module,l0 int32,l1 float64)float64{return float64(1.7976931348623157e+308)
}
func Fn33021(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32,l5 int32){return
}
func Fn33022(m*base.Module,l0 int32,l1 int64)int64{return 0
}
func Fn33023(m*base.Module,l0 int32,l1 float64)float64{return base.F64_sub(l1,base.F64_floor(l1))
}
func Fn33024(m*base.Module,l0 int32,l1 float64)float64{return float64(0)
}
func Fn33026(m*base.Module,l0 int32,l1 float64)float64{return base.F64_abs(l1)
}
func Fn33027(m*base.Module,l0 int32,l1 float64,l2 float64)float64{return base.F64_neg(l1)
}
func Fn33028(m*base.Module,l0 int32,l1 int64)int64{b:=m.M
var a int64
a= *(*int64)(unsafe.Add(b,uint32(l0)+24))
return a*l1
}
func Fn33030(m*base.Module,l0 int32,l1 float64,l2 float64)float64{return base.F64_div(l1,l2)
}
func Fn33031(m*base.Module,l0 int32,l1 float64)float64{b:=m.M
var a float64
a= *(*float64)(unsafe.Add(b,uint32(l0)+16))
return a
}
func Fn33057(m*base.Module,l0 int32)int32{return 28248172
}
func Fn33064(m*base.Module,l0 int32,l1 int64){return
}
func Fn33087(m*base.Module,l0 int32)int32{return 28248173
}
func Fn33097(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l3)+4)
*_i32(a,uint32(l3)+8)=b
return
}
func Fn33101(m*base.Module,l0 int32)int32{return 28248174
}
func Fn33102(m*base.Module,l0 int32)int32{return 28248175
}
func Fn33133(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+116))
return a
}
func Fn33137(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+54)))
return base.B2i32(a!=0)
}
func Fn33138(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+55)))
return base.B2i32(a!=0)
}
func Fn33139(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0)+52)))
return base.B2i32(a!=0)
}
func Fn33187(m*base.Module,l0 int32)int32{return 4097
}
func Fn33213(m*base.Module,l0 int32)int32{var a,b int32
a=Fn33034(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn33214(m*base.Module,l0 int32){var a,b,c int32
a=Fn33034(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn33216(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+736))
return a
}
func Fn33269(m*base.Module,l0 int32)int32{return 28248216
}
func Fn33305(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+180))
return a
}
func Fn33306(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+180)=l1
return
}
func Fn33307(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*int8)(unsafe.Add(b,uint32(l0)+184)))
return a
}
func Fn33308(m*base.Module,l0 int32)int32{return 28248217
}
func Fn33311(m*base.Module,l0 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn33742(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn33332(m*base.Module,l0 int32)int32{return 28248252
}
func Fn33341(m*base.Module,l0 int32)int32{return 28248320
}
func Fn33343(m*base.Module,l0 int32){var a,b,c int32
a=Fn33342(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn33369(m*base.Module,l0 int32)int32{return 28248321
}
func Fn33380(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(b)+20)
return c
}
func Fn33414(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+24)
c=Fn35276(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn33419(m*base.Module,l0 int32)int32{return 28248322
}
func Fn33431(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+112))
return a
}
func Fn33432(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*int8)(unsafe.Add(b,uint32(l0)+100)))
return a
}
func Fn33438(m*base.Module,l0 int32,l1 int32)int32{c:=m.M
var b,a int32
b=int32(*(*uint8)(unsafe.Add(c,uint32(l0)+100)))
if b!=0{a=2
}else{a=0
}
return a
}
func Fn33444(m*base.Module,l0 int32)int32{return 28248356
}
func Fn33467(m*base.Module,l0 int32){var a,b,c int32
a=Fn33452(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn33485(m*base.Module,l0 int32)int32{return 28248372
}
func Fn33499(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn35521(m,28248376)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn33522(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+320))
return a
}
func Fn33543(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+4)
return b-c
}
func Fn33552(m*base.Module,l0 int32)int32{return 28248488
}
func Fn33554(m*base.Module,l0 int32)int32{return 9107744
}
func Fn33577(m*base.Module,l0 int32)int32{return 28248776
}
func Fn33593(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+120)=0
return
}
func Fn33597(m*base.Module,l0 int32)int32{return 28248908
}
func Fn33641(m*base.Module,l0 int32){var a,b,c int32
a=Fn33640(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn33651(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c= *_i32(a,uint32(l1)+4)
return base.B2i32(b==c)
}
func Fn33670(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 float64,l5 int32,l6 int32){base.Wasm_trap_unreachable()
for{}
}
func Fn33673(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn33717(m,l1,l2)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn33692(m*base.Module,l0 int32)int32{return 28249120
}
func Fn33694(m*base.Module,l0 int32,l1 int32){a:=m.M
*_i32(a,uint32(l0)+112)=0
return
}
func Fn33695(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+108))
return a
}
func Fn33708(m*base.Module,l0 int32,l1 int32)int32{return base.B2i32(l0==l1)
}
func Fn33740(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int32
Fn35503(m,l3)
a=m.ExcPending
if a!=0{return 0
}
return l3
}
func Fn33750(m*base.Module,l0 int32)int32{return 28249212
}
func Fn33756(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32)int32{return 0
}
func Fn33757(m*base.Module,l0 int32)int32{return 28249213
}
func Fn33769(m*base.Module,l0 int32)int32{return 28249214
}
func Fn33782(m*base.Module,l0 int32)int32{return 28249215
}
func Fn33827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+376)
c=Fn35276(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn33828(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+376)
c=Fn35277(m,b)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn33906(m*base.Module,l0 int32)int32{return 28249400
}
func Fn33910(m*base.Module,l0 int32){var a,b,c int32
a=Fn33909(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn33942(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+380))
return a
}
func Fn33972(m*base.Module,l0 int32)int32{return 28249460
}
func Fn33989(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+1040))
return a
}
func Fn33998(m*base.Module,l0 int32)int32{return 28249461
}
func Fn34011(m*base.Module,l0 int32)int32{return 28249462
}
func Fn34033(m*base.Module,l0 int32)int32{return 28249463
}
func Fn34048(m*base.Module,l0 int32)int32{return 28249464
}
func Fn34074(m*base.Module,l0 int32)int32{return 28249465
}
func Fn34093(m*base.Module,l0 int32){var a,b int32
_=a
a=Fn35521(m,28249504)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn34096(m*base.Module,l0 int32)int32{return 28249569
}
func Fn34098(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34167(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34099(m*base.Module,l0 int32){var a,b,c int32
a=Fn34167(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34101(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+8)=b
return
}
func Fn34106(m*base.Module,l0 int32)int32{return 28249570
}
func Fn34108(m*base.Module,l0 int32)int32{return 28249571
}
func Fn34110(m*base.Module,l0 int32)int32{return 28249572
}
func Fn34113(m*base.Module,l0 int32)int32{return 28249573
}
func Fn34116(m*base.Module,l0 int32)int32{return 28249574
}
func Fn34117(m*base.Module,l0 int32,l1 int32){var a int32
Fn35473(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn34122(m*base.Module,l0 int32)int32{return 28249575
}
func Fn34127(m*base.Module,l0 int32)int32{return l0+84
}
func Fn34129(m*base.Module,l0 int32)int32{return 28249576
}
func Fn34133(m*base.Module,l0 int32)int32{return 28249577
}
func Fn34145(m*base.Module,l0 int32)int32{return 28249578
}
func Fn34157(m*base.Module,l0 int32)int32{return 28249579
}
func Fn34161(m*base.Module,l0 int32)int32{return 28249580
}
func Fn34185(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn35438(m,l1)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn34186(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn35438(m,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34207(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn34208(m,l0,1,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34211(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn34208(m,l0,0,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34212(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn34208(m,l0,3,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34218(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{var a,b int32
a=Fn34210(m,l1,l2,l4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34255(m*base.Module,l0 int32)int32{return 5
}
func Fn34256(m*base.Module,l0 int32)int32{return 16
}
func Fn34257(m*base.Module,l0 int32)int32{return 28249720
}
func Fn34297(m*base.Module,l0 int32)int32{var a,b int32
a=Fn35874(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34298(m*base.Module,l0 int32){var a,b,c int32
a=Fn35874(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34346(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b)+24)
return c
}
func Fn34349(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
c= *_i32(a,uint32(l0)+16)
return base.B2i32(b<c)
}
func Fn34353(m*base.Module,l0 int32)int32{a:=m.M
var c,f,g,d,e,b,h,i int32
c= *_i32(a,uint32(l0))
f=int32(*_u8(a,uint32(c)+4))
switch f{case 0:b=9844351
goto a
case 1:goto b
case 2:goto c
default:}
base.Wasm_trap_unreachable()
for{}
d:return i
a:h=Fn37997(m,b)
a=m.M
i=Fn35783(m,b,h)
a=m.M
goto d
c:g= *_i32(a,uint32(c)+28)
d= *_i32(a,uint32(g)+4)
if d!=0{goto e
}
e=9844351
f:b=e
goto a
b:b=c+19
goto a
e:e=d
goto f
}
func Fn34371(m*base.Module,l0 int32){var a,b,c int32
a=Fn34370(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34396(m*base.Module,l0 int32)int32{return 28249872
}
func Fn34428(m*base.Module,l0 int32)int32{return 25897752
}
func Fn34468(m*base.Module,l0 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+12)
Fn34280(m,b)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn34541(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l2)))
return base.B2i32(a<=0)
}
func Fn34557(m*base.Module,l0 int32,l1 int32)int32{return l1& -2147483648
}
func Fn34579(m*base.Module,l0 int32)int32{return 28250092
}
func Fn34587(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34586(m,0,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34589(m*base.Module,l0 int32)int32{var a int32
a=Fn34585(m,4106,l0,1)
return a
}
func Fn34602(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn35425(m,l0+4,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn34619(m*base.Module,l0 int32){var a,b,c int32
a=Fn34618(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34629(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+156)
c= *_i32(a,uint32(b)+8)
return c
}
func Fn34655(m*base.Module,l0 int32)int32{return 28250344
}
func Fn34665(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+260))
return a
}
func Fn34677(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+232))
return a
}
func Fn34707(m*base.Module,l0 int32){var a,b,c int32
a=Fn34706(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34709(m*base.Module,l0 int32){var a,b,c int32
a=Fn34708(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn34717(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+24))
return a+3
}
func Fn34735(m*base.Module,l0 int32)int32{return 28250376
}
func Fn34748(m*base.Module,l0 int32)int32{return 28250412
}
func Fn34754(m*base.Module,l0 int32)int32{return 28250413
}
func Fn34782(m*base.Module,l0 int32)int32{return 28250448
}
func Fn34790(m*base.Module,l0 int32)int32{return 28250449
}
func Fn34800(m*base.Module,l0 int32)int32{return 28250450
}
func Fn34818(m*base.Module,l0 int32)int32{return 28250516
}
func Fn34823(m*base.Module,l0 int32)int32{return 28250517
}
func Fn34916(m*base.Module,l0 int32,l1 int32)int32{return l1&31
}
func Fn34965(m*base.Module,l0 int32)int32{return 48
}
func Fn34972(m*base.Module,l0 int32)int32{return 28250788
}
func Fn34984(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+16)
return base.B2i32(b<c)
}
func Fn34986(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(l0)+12)
return base.B2i32(c<b)
}
func Fn35049(m*base.Module,l0 int32)int32{return 8450962
}
func Fn35065(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[51]))
return a
}
func Fn35067(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+4)
c=0
*_u16(a,uint32(b))=uint16(c)
return
}
func Fn35112(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i64(a,uint32(l0)+48)=4294967296
return
}
func Fn35278(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
*_i32(a,uint32(l2))=16
return
}
func Fn35282(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return base.B2i32(0<a)
}
func Fn35297(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn37990(m,l1,l2)
return a
}
func Fn35399(m*base.Module,l0 int32)int32{return 28251784
}
func Fn35415(m*base.Module,l0 int32)int32{var a,b int32
a=Fn35414(m,l0-4)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn35421(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+16))
b=base.I32_div_s(a,int32(2))
return b
}
func Fn35430(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,j,k,x,y,d,l,n,f,o,z,p,q,r,s,e int32
var g,A,h,t,u,B,C,v,w,D,b,i int32
c=l0-4
j= *_i32(a,uint32(c)+16)
k=2
x=base.I32_div_s(j,k)
if k<=j{goto f
}
g:e=0
g= *_i32(a,uint32(c)+44)
if g==e{b=e
goto a
}
A= *_i32(a,uint32(g)+4)
if A<=0{b=e
goto a
}
h=0
t=g
h:u=Fn35883(m,t,h)
a=m.M
B=int32(*_u16(a,uint32(u)+4))
if uint32(B)<32{goto b
}
C=Fn35538(m,u,0)
a=m.M
if l1!=C&255{goto b
}
i=1
c:return i
a:i=b
goto c
f:y= *_i32(a,uint32(c)+8)
d=y
l=x
i:n= *_i32(a,uint32(d))
f=255
o=n&f
z= *_i32(a,uint32(d+4))
p=z-1
q=p&f
if uint32(n^p)<=uint32(f){goto j
}
r=1
if uint32(o)<=uint32(l1){b=r
goto a
}
if uint32(l1)<=uint32(q){b=r
goto a
}
d:s=l-1
if s!=0{d=d+8
l=s
goto i
}
goto g
j:if uint32(l1)<uint32(o){goto d
}
if uint32(q)<uint32(l1){goto d
}
i=1
goto c
e:b=e
goto a
b:v=h+1
w= *_i32(a,uint32(c)+44)
D= *_i32(a,uint32(w)+4)
if v<D{h=v
t=w
goto h
}
goto e
goto e
}
func Fn35433(m*base.Module,l0 int32,l1 int32){var a int32
Fn35434(m,l1,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn35436(m*base.Module,l0 int32,l1 int32){var a int32
Fn35434(m,l1,l0-4)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn35472(m*base.Module,l0 int32,l1 int32,l2 int32){var a,b int32
_=a
a=Fn35404(m,l0,l1,l2)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn35473(m*base.Module,l0 int32,l1 int32){var a,b int32
_=a
a=Fn35407(m,l0,l1)
b=m.ExcPending
if b!=0{return
}
return
}
func Fn35500(m*base.Module,l0 int32)int32{return 28252828
}
func Fn35596(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,f,g,h,b,d,i int32
if uint32(l1)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[52])))
b=l1&31+e<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[52])))
b=l1&31+f<<2
}else{if 1114111<uint32(l1){b=3796
}else{g=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[53])))
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[52])))
b=l1&31+h<<2
}
}
}
d=1
i=int32(*_u16(a,uint32(b<<(uint(d)%32))+uint32(_consts[52])))
return int32(uint32(i)>>12)&d
}
func Fn35603(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,c,f,g,h,b,i,d int32
if uint32(l1)<=159{d=base.B2i32(l1==9)|base.B2i32(l1==32)
}else{if uint32(l1)<=55295{e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[54])))
b=l1&31+e<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[54])))
b=l1&31+f<<2
}else{if 1114111<uint32(l1){b=4756
}else{g=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[55])))
h=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+g<<1)+uint32(_consts[54])))
b=l1&31+h<<2
}
}
}
i=int32(*_u16(a,uint32(b<<1)+uint32(_consts[54])))
d=base.B2i32(i&31==12)
}
return d
}
func Fn35606(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,f,e,g,h,i,b,j,c int32
d=1
if base.B2i32(uint32(l1-97)<4294967270)&base.B2i32(uint32(l1-65)<=37)!=0{c=d
}else{if base.B2i32(uint32(l1-65345)<4294967270)&base.B2i32(uint32(l1-65313)<=37)!=0{c=d
}else{if uint32(l1)<=55295{f=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[54])))
b=l1&31+f<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{e=640
}else{e=0
}
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+e)+uint32(_consts[54])))
b=l1&31+g<<2
}else{if 1114111<uint32(l1){b=4756
}else{h=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[55])))
i=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[54])))
b=l1&31+i<<2
}
}
}
j=int32(*_u16(a,uint32(b<<1)+uint32(_consts[54])))
c=base.B2i32(j&31==9)
}
}
return c
}
func Fn35610(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return base.B2i32(uint32(l1-127462)<26)
}
func Fn35611(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return base.B2i32(l1&-2==12286)
}
func Fn35615(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l1)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[52])))
b=l1&31+d<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[52])))
b=l1&31+e<<2
}else{if 1114111<uint32(l1){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[53])))
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[52])))
b=l1&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[52])))
return h&31
}
func Fn35617(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
if uint32(l1)<1114112{a=int32(uint32(l1)>>4)
}else{a=l1
}
b=Fn35193(m,26081620,a)
return b
}
func Fn35618(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[56]))
return a&1023
}
func Fn35619(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn34501(m,l1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn35620(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+8))
return a
}
func Fn35623(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l1)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[54])))
b=l1&31+d<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[54])))
b=l1&31+e<<2
}else{if 1114111<uint32(l1){b=4756
}else{f=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[55])))
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[54])))
b=l1&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[54])))
return h&31
}
func Fn35625(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l1)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[52])))
b=l1&31+d<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[52])))
b=l1&31+e<<2
}else{if 1114111<uint32(l1){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[53])))
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[52])))
b=l1&31+g<<2
}
}
}
h=int32(*_u16(a,uint32(b<<1)+uint32(_consts[52])))
return int32(uint32(h)>>5)&7
}
func Fn35628(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,_consts[57]))
return a&1023
}
func Fn35631(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn34502(m,l1)
b=m.ExcPending
if b!=0{return 0
}
return int32(uint32(a)>>8)
}
func Fn35632(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a,b int32
a=Fn34502(m,l1)
b=m.ExcPending
if b!=0{return 0
}
return a&255
}
func Fn35633(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,c,e,f,g,b,h int32
if uint32(l1)<=55295{d=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[52])))
b=l1&31+d<<2
}else{if uint32(l1)<=65535{if uint32(l1)<56320{c=640
}else{c=0
}
e=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&268435454+c)+uint32(_consts[52])))
b=l1&31+e<<2
}else{if 1114111<uint32(l1){b=3796
}else{f=int32(*_u16(a,uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[53])))
g=int32(*_u16(a,uint32(int32(uint32(l1)>>4)&126+f<<1)+uint32(_consts[52])))
b=l1&31+g<<2
}
}
}
h=int32(*_u8(a,uint32(b<<1)+uint32(_consts[58])))
return h&3
}
func Fn35639(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(0),int32(112))
return
}
func Fn35722(m*base.Module,l0 int32)int32{return 28252912
}
func Fn35728(m*base.Module,l0 int32)int32{return 28252913
}
func Fn35731(m*base.Module,l0 int32)int32{return 28252920
}
func Fn35732(m*base.Module,l0 int32)int32{var a,b int32
a=Fn34215(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn35733(m*base.Module,l0 int32){var a,b,c int32
a=Fn34215(m,l0)
b=m.ExcPending
if b!=0{goto a
}
Fn33742(m,a)
c=m.ExcPending
if c==0{return
}
a:return
}
func Fn35734(m*base.Module,l0 int32)int32{base.Wasm_trap_unreachable()
for{}
}
func Fn35738(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+112))
return a
}
func Fn35758(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,c,d int32
b= *_i32(a,uint32(l0)+108)
c=Fn35234(m,b,l1)
a=m.M
d=m.ExcPending
if d!=0{return 0
}
return c
}
func Fn35761(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+108)
Fn35239(m,b,l1)
a=m.M
c=m.ExcPending
if c!=0{return
}
return
}
func Fn35762(m*base.Module,l0 int32)int32{return 28252921
}
func Fn35819(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int64,l4 int32,l5 int32){base.Wasm_trap_unreachable()
for{}
}
func Fn35826(m*base.Module,l0 int32)int64{b:=m.M
var a int64
a=int64(*(*int32)(unsafe.Add(b,uint32(l0)+80)))
return a
}
func Fn35834(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-127)<4294967201)
}
func Fn35847(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+52))
return base.B2i32(a==0)
}
func Fn35869(m*base.Module,l0 int32)int32{return 28252944
}
func Fn35893(m*base.Module,l0 int32)int32{return 28252945
}
func Fn35903(m*base.Module,l0 int32)int32{return 28252946
}
func Fn35945(m*base.Module,l0 int32){var a int32
Fn36083(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn35946(m*base.Module,l0 int32){var a int32
Fn36084(m,l0,0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn36018(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{return base.B2i32(l1==11)
}
func Fn36022(m*base.Module,l0 int32)int32{var a,b int32
a=Fn16470(m,24107784)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36023(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=b+1
return
}
func Fn36024(m*base.Module,l0 int32){var a int32
Fn16427(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn36028(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
_=a
a=Fn36029(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return 1
}
func Fn36030(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn16426(m,l0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36038(m*base.Module,l0 int32)int32{b:=m.M
var c,g,d,e,a,h,f int32
c=0
if l0==c{a=c
goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l0)))
if g!=0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+1896))
if d!=0{goto b
}
c:a=0
a:if a==0{goto d
}
h= *(*int32)(unsafe.Add(b,uint32(a)+56))
f=h
e:return f
b:e= *(*int32)(unsafe.Add(b,uint32(d)+716))
if e!=0{a=e
goto a
}
goto c
d:f=0
goto e
}
func Fn36041(m*base.Module,l0 int32)int32{e:=m.M
var c,f,d,b,a int32
c=0
if l0==c{b=c
goto b
}
f= *(*int32)(unsafe.Add(e,uint32(l0)))
if f!=0{b=c
goto b
}
d= *(*int32)(unsafe.Add(e,uint32(l0)+36))
switch d-768{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:b=9402257
goto b
default:}
switch d-65277{case 0:goto g
case 1:goto h
case 2:goto i
default:}
if d==256{goto j
}
h:b=8707918
b:a=b
a:return a
j:a=9364997
goto a
g:a=9412259
goto a
i:a=9413517
goto a
c:a=9396827
goto a
d:a=9413518
goto a
e:a=9425258
goto a
f:a=9412260
goto a
}
func Fn36042(m*base.Module,l0 int32)int32{b:=m.M
var c,g,d,e,a,h,f int32
c=0
if l0==c{a=c
goto a
}
g= *(*int32)(unsafe.Add(b,uint32(l0)))
if g!=0{a=c
goto a
}
d= *(*int32)(unsafe.Add(b,uint32(l0)+1896))
if d!=0{goto b
}
c:a=0
a:if a==0{goto d
}
h= *(*int32)(unsafe.Add(b,uint32(a)+4))
f=h
e:return f
b:e= *(*int32)(unsafe.Add(b,uint32(d)+716))
if e!=0{a=e
goto a
}
goto c
d:f=9542638
goto e
}
func Fn36134(m*base.Module,l0 int32,l1 int32,l2 int32)int32{Fn38023(m,l0)
return 2
}
func Fn36249(m*base.Module,l0 int32,l1 int32,l2 int32)int32{return-2
}
func Fn36252(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
return a
}
func Fn36254(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=l0
*(*uint8)(unsafe.Add(b,uint32(l1)))=uint8(a)
return 1
}
func Fn36315(m*base.Module,l0 int32)int32{return 4
}
func Fn36325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
*_i32(a,uint32(l1))=l0
return 4
}
func Fn36409(m*base.Module,l0 int32,l1 int32)int32{b:=m.M
var a int32
a=int32(*(*uint8)(unsafe.Add(b,uint32(l0))))
return base.B2i32(uint32(a)<127)
}
func Fn36431(m*base.Module,l0 int32,l1 int32,l2 int32){if l1!=0{Fn38023(m,l1)
}else{}
return
}
func Fn36432(m*base.Module,l0 int32,l1 int32,l2 int32)int32{var a int32
a=Fn38022(m,l1)
return a
}
func Fn36433(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{var a int32
a=Fn38025(m,l1,l2)
return a
}
func Fn36447(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a=int32(*(*uint16)(unsafe.Add(b,uint32(l0)+1)))
return a&1
}
func Fn36471(m*base.Module,l0 int32)int32{a:=m.M
var e,c,d,f,b int32
var g,h int64
e= *_i32(a,uint32(l0)+128)
c=0
d= *_i32(a,uint32(e)+540)
if d==c{b=c
}else{g= *_i64(a,uint32(d)+8)
h= *_i64(a,uint32(e)+112)
if g!=h{b=c
}else{f= *_i32(a,uint32(d)+20)
if 42<uint32(f){b=1
}else{b=base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(f))%64)))
}
}
}
return b&1
}
func Fn36527(m*base.Module,l0 int32)int32{c:=m.M
var a,b int32
a= *(*int32)(unsafe.Add(c,uint32(l0)+560))
if a!=0{b=a+8
}else{b=0
}
return b
}
func Fn36539(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0+36)+4))
return a
}
func Fn36540(m*base.Module,l0 int32)int32{b:=m.M
var a,c,d int32
a=l0+36
c= *(*int32)(unsafe.Add(b,uint32(a)))
d= *(*int32)(unsafe.Add(b,uint32(a)+4))
return c-d
}
func Fn36558(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
return b-c
}
func Fn36559(m*base.Module,l0 int32){a:=m.M
var b int32
b= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0))=b
return
}
func Fn36582(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+8)
return b-c
}
func Fn36635(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn36636(m,l0,l1,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36639(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn36636(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn36750(m*base.Module,l0 int32)int32{var a,b,c int32
a=Fn14085(m)
b=Fn36749(m,a,l0)
c=m.ExcPending
if c!=0{return 0
}
return b
}
func Fn36773(m*base.Module,l0 int32)int32{var a,b int32
a=2
b=base.I32_div_s(l0+a,int32(3))
return b<<(uint(a)%32)
}
func Fn36774(m*base.Module,l0 int32)int32{return l0*3>>2
}
func Fn36950(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,O,P,Q,i,j,k,R int64
var l,g,S,n,T,o,U,V,W,X,p,b,q,r,h,s int32
var t,c,u,v,w,x,y,z,A,B,C,D,E,d,F,e int32
var G,H,Y,I,J,K,L,N int32
f= *_i64(a,uint32(l0+56))
if f!=0{l=l0- -64
g=base.I32_wrap_i64(f)
S=1
*_u8(a,uint32(l+g))=uint8(S)
if 15<uint64(f+1){}else{n=15-g
if n==0{}else{base.MemoryFill(m,l0+g+65,int32(0),n)
}
}
T=1
*_u8(a,uint32(l0+80))=uint8(T)
Fn36951(m,l0,l,16)
a=m.M
}else{}
O=int64(*_u32(a,uint32(l0+52)))
P=int64(*_u32(a,uint32(l0+48)))
Q=int64(*_u32(a,uint32(l0+44)))
o=20
U= *_i32(a,uint32(l0+o))
V= *_i32(a,uint32(l0+36))
W= *_i32(a,uint32(l0+32))
X= *_i32(a,uint32(l0+28))
p= *_i32(a,uint32(l0+24))
b=26
q=X+int32(uint32(p)>>(uint(b)%32))
r=W+int32(uint32(q)>>(uint(b)%32))
h=V+int32(uint32(r)>>(uint(b)%32))
s=5
t=U+int32(uint32(h)>>(uint(b)%32))*s
c=67108863
u=t&c
v=u+s
w=p&c+int32(uint32(t)>>(uint(b)%32))
x=int32(uint32(v)>>(uint(b)%32))+w
y=q&c
z=int32(uint32(x)>>(uint(b)%32))+y
A=r&c
B=int32(uint32(z)>>(uint(b)%32))+A
C=int32(uint32(B)>>(uint(b)%32))+h&c
D=C-67108864
E=31
d=D>>(uint(E)%32)
F=int32(uint32(D)>>(uint(E)%32))-1
e=F&c
G=d&w|e&x
H=G<<(uint(b)%32)|(e&v|d&u)
Y= *_i32(a,uint32(l0+40))
I=H+Y
*_i32(a,uint32(l1))=I
J=d&y|e&z
i=base.I64_extend_i32_u(base.B2i32(uint32(I)<uint32(H)))+(Q+base.I64_extend_i32_u(int32(uint32(G)>>6)|J<<(uint(o)%32)))
*_u32(a,uint32(l1+4))=uint32(i)
K=8
L=d&A|e&B
N=12
j=32
k=P+base.I64_extend_i32_u(L<<14|int32(uint32(J)>>(uint(N)%32)))+int64(uint64(i)>>(uint(j)%64))
*_u32(a,uint32(l1+K))=uint32(k)
R=O+base.I64_extend_i32_u((F&C|d&h)<<(uint(K)%32)|int32(uint32(L)>>18))+int64(uint64(k)>>(uint(j)%64))
*_u32(a,uint32(l1+N))=uint32(R)
Fn37037(m,l0,88)
a=m.M
return 0
}
func Fn37058(m*base.Module)int32{return 8773563
}
func Fn37064(m*base.Module,l0 int32){base.MemoryFill(m,l0,int32(0),int32(1024))
return
}
func Fn37065(m*base.Module,l0 int32,l1 int32){base.MemoryCopy(m,l0,l1,int32(1024))
return
}
func Fn37133(m*base.Module,l0 int32){var a int32
Fn16142(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37152(m*base.Module,l0 int32,l1 int32){var a int32
Fn37145(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37159(m*base.Module,l0 int32,l1 int32){var a int32
Fn16157(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37161(m*base.Module,l0 int32){if l0!=0{if base.B2i32(l0!=0)&base.B2i32(l0!=26797160)&base.B2i32(l0!=26797184)&base.B2i32(l0!=28255296)&base.B2i32(l0!=28255320)!=0{Fn38023(m,l0)
}else{}
}else{}
return
}
func Fn37237(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){var a int32
Fn37098(m,l0,l1,l2)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37285(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn15163(m,1)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn37286(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn15165(m,l2,23573)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37344(m*base.Module,l0 int32,l1 int32,l2 int32){var a int32
Fn15165(m,l2,23616)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37350(m*base.Module,l0 int32,l1 int32){var a int32
Fn16141(m,l0)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37471(m*base.Module,l0 int32)int32{return l0+12
}
func Fn37474(m*base.Module,l0 int32){a:=m.M
var b,c,d int32
_=c
b= *_i32(a,uint32(l0)+28)
c=Fn37923(m,b)
a=m.M
d=m.ExcPending
if d!=0{return
}
return
}
func Fn37513(m*base.Module,l0 int32)int32{var a,b int32
a=Fn37402(m,l0+8)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn37521(m*base.Module,l0 int32,l1 int64)int32{var a,b int32
a=Fn37522(m,l0,l1,0)
b=m.ExcPending
if b!=0{return 0
}
return a
}
func Fn37531(m*base.Module,l0 int32,l1 int32)int32{var c,a,b int32
c=Fn37997(m,l1)
a=c+1
b=Fn38022(m,a)
if b==0{}else{if a==0{}else{base.MemoryCopy(m,b,l1,a)
}
}
return b
}
func Fn37593(m*base.Module,l0 int32,l1 int32){var a int32
Fn37542(m,l0,l1)
a=m.ExcPending
if a!=0{return
}
return
}
func Fn37664(m*base.Module,l0 int32)int64{return base.I64_extend_i32_u(l0)+4784
}
func Fn37683(m*base.Module,l0 int32)int64{a:=m.M
var b int32
var c int64
b= *_i32(a,uint32(l0))
c=Fn37664(m,b)
a=m.M
return c+28352+136
}
func Fn37695(m*base.Module,l0 int32)int32{b:=m.M
var a int32
a= *(*int32)(unsafe.Add(b,uint32(l0)+264))
return a
}
func Fn37702(m*base.Module,l0 int32)int32{var a int32
Fn37549(m,l0+16)
a=m.ExcPending
if a!=0{return 0
}
return 1
}
func Fn37706(m*base.Module,l0 int64)int64{var a,b,c,d,e int32
a=base.I32_wrap_i64(l0)
if uint32(a)<=4278255359{goto a
}
b:e= -72
c:return base.I64_extend_i32_u(e)
a:b=131072
if uint32(a)<uint32(b){goto d
}
c=0
e:d=int32(uint32(a)>>8)+a+c
if d!=0{e=d
goto c
}
goto b
d:c=int32(uint32(b-a)>>11)
goto e
}
func Fn37715(m*base.Module,l0 int32){var a int32
if l0!=0{goto a
}
b:return
a:Fn18030(m,l0)
a=m.ExcPending
if a==0{goto b
}
return
}
func Fn37717(m*base.Module,l0 int32,l1 int32)int32{var a,b int32
a=Fn19284(m,l0,l1)
b=m.ExcPending
if b!=0{return 0
}
return base.B2i32(a==1)
}
func Fn37730(m*base.Module,l0 int32){Fn37753(m,l0)
base.Wasm_trap_unreachable()
for{}
}
func Fn37756(m*base.Module){base.Wasm_trap_unreachable()
for{}
}
func Fn37768(m*base.Module,l0 float64)float64{return base.F64_sqrt(l0)
}
func Fn37769(m*base.Module,l0 float64)float64{return base.F64_trunc(l0)
}
func Fn37798(m*base.Module,l0 int32){return
}
func Fn37811(m*base.Module,l0 int64,l1 int64)float64{return base.F64_convert_i64_s(l0-l1)
}
func Fn37828(m*base.Module,l0 int32)int32{return base.B2i32(l0==32)|base.B2i32(l0==9)
}
func Fn37830(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-33)<94)
}
func Fn37831(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-97)<26)
}
func Fn37832(m*base.Module,l0 int32)int32{return base.B2i32(uint32(l0-32)<95)
}
func Fn37840(m*base.Module,l0 int32)int32{a:=m.M
var l,e,b,n,o,f,A,p,q,B,C,D,E,r,g,s int32
var t,h,i,u,j,v,w,c,F,x,y,G,z,k,d int32
_=G
l=0
if 131071<uint32(l0){goto b
}
e=255
b=l0&e
n=3
o=base.I32_div_u_s(b,n)
f=2
A= *_i32(a,uint32((l0-o*n)&e<<(uint(f)%32))+uint32(_consts[59]))
p=8
q=int32(uint32(l0)>>(uint(p)%32))
B=int32(*_u8(a,uint32(q)+uint32(_consts[60])))
C=int32(*_u8(a,uint32(B*86+o)+uint32(_consts[60])))
D=base.I32_rem_u_s(int32(uint32(A*C)>>11),int32(6))
E=int32(*_u8(a,uint32(q)+uint32(_consts[61])))
r= *_i32(a,uint32(D<<(uint(f)%32)+E<<(uint(f)%32))+uint32(_consts[62]))
g=r>>(uint(p)%32)
s=r&e
if uint32(s)<=1{goto c
}
t=g&255
if t==0{goto b
}
h=t
i=int32(uint32(g)>>8)
d:u=1
j=int32(uint32(h)>>(uint(u)%32))
v=j+i
w=v<<(uint(u)%32)
c=int32(*_u8(a,uint32(w)+uint32(_consts[63])))
if c==b{goto e
}
G=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto f
}
z=v
g:if uint32(b)<uint32(c){goto h
}
k=h-j
i:if k!=0{h=k
i=z
goto d
}
b:d=l0
a:return d
c:d=g&(0-(l^s))+l0
goto a
e:F=int32(*_u8(a,uint32(w)+uint32(_consts[64])))
x= *_i32(a,uint32(F<<2)+uint32(_consts[62]))
y=x&255
if!(uint32(y)<=1){d=1+l0
goto a
}
d=(0-(l^y))&(x>>8)+l0
goto a
f:z=i
goto g
h:k=j
goto i
}
func Fn37842(m*base.Module,l0 int32)int32{a:=m.M
var l,e,b,n,o,f,A,p,q,B,C,D,E,r,g,s int32
var t,h,i,u,j,v,w,c,F,x,y,G,z,k,d int32
_=G
l=1
if 131071<uint32(l0){goto b
}
e=255
b=l0&e
n=3
o=base.I32_div_u_s(b,n)
f=2
A= *_i32(a,uint32((l0-o*n)&e<<(uint(f)%32))+uint32(_consts[59]))
p=8
q=int32(uint32(l0)>>(uint(p)%32))
B=int32(*_u8(a,uint32(q)+uint32(_consts[60])))
C=int32(*_u8(a,uint32(B*86+o)+uint32(_consts[60])))
D=base.I32_rem_u_s(int32(uint32(A*C)>>11),int32(6))
E=int32(*_u8(a,uint32(q)+uint32(_consts[61])))
r= *_i32(a,uint32(D<<(uint(f)%32)+E<<(uint(f)%32))+uint32(_consts[62]))
g=r>>(uint(p)%32)
s=r&e
if uint32(s)<=1{goto c
}
t=g&255
if t==0{goto b
}
h=t
i=int32(uint32(g)>>8)
d:u=1
j=int32(uint32(h)>>(uint(u)%32))
v=j+i
w=v<<(uint(u)%32)
c=int32(*_u8(a,uint32(w)+uint32(_consts[63])))
if c==b{goto e
}
G=base.B2i32(uint32(b)<uint32(c))
if uint32(b)<uint32(c){goto f
}
z=v
g:if uint32(b)<uint32(c){goto h
}
k=h-j
i:if k!=0{h=k
i=z
goto d
}
b:d=l0
a:return d
c:d=g&(0-(l^s))+l0
goto a
e:F=int32(*_u8(a,uint32(w)+uint32(_consts[64])))
x= *_i32(a,uint32(F<<2)+uint32(_consts[62]))
y=x&255
if!(uint32(y)<=1){d= -1+l0
goto a
}
d=(0-(l^y))&(x>>8)+l0
goto a
f:z=i
goto g
h:k=j
goto i
}
func Fn37874(m*base.Module,l0 float32)float32{return base.F32_mul(l0,l0)
}
func Fn37879(m*base.Module,l0 float64)float64{var a float64
a=base.F64_sub(l0,l0)
return base.F64_div(a,a)
}
func Fn37885(m*base.Module,l0 float64)int32{return base.I32_trunc_sat_f64_s(base.F64_nearest(l0))
}
func Fn37899(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,f,g,h,i,p,j,c,k,l,n,o,q,r,b,d int32
if l0==0{goto d
}
if l1==0{goto a
}
e=int32(*_u8(a,uint32(l0)))
f=base.I32_extend8_s(e)
if 0<=f{goto e
}
g= *(*int32)(unsafe.Add(a,_consts[65]))
if g!=0{goto f
}
h=28255024
*(*int32)(unsafe.Add(a,_consts[65]))=h
i=h
g:p= *_i32(a,uint32(i))
if p==0{goto h
}
j=e-194
if 50<uint32(j){goto a
}
c= *_i32(a,uint32(j<<2)+uint32(_consts[66]))
if uint32(l1)<=3{goto i
}
j:l=int32(*_u8(a,uint32(l0)+1))
n=int32(uint32(l)>>3)
if 7<uint32(n-16|(n+c>>26)){goto a
}
o=l-128|c<<6
if 0<=o{goto k
}
q=int32(*_u8(a,uint32(l0)+2))
if 63<uint32(q-128){goto a
}
if 0<=o<<6{goto l
}
r=int32(*_u8(a,uint32(l0)+3))
if 63<uint32(r-128){goto a
}
b=4
b:d=b
c:return d
d:d=0
goto c
a: *(*int32)(unsafe.Add(a,_consts[33]))=25
b= -1
goto b
e:d=base.B2i32(f!=0)
goto c
f:i=g
goto g
h:b=1
goto b
i:k=6
if c<<(uint(l1*k-k)%32)<0{goto a
}
goto j
k:b=2
goto b
l:b=3
goto b
}
func Fn37916(m*base.Module,l0 int32)int32{a:=m.M
var b,c int32
b= *_i32(a,uint32(l0)+56)
c=Fn14042(m,b)
a=m.M
return c
}
func Fn37967(m*base.Module,l0 int32)float64{var a float64
var b int32
a=Fn38019(m,l0,0)
b=m.ExcPending
if b!=0{return float64(0)
}
return a
}
func Fn38021(m*base.Module,l0 int32)int32{var a int32
a=Fn38022(m,l0)
return a
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
