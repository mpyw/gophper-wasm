//go:build !arm64 && !amd64

package p214
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p213"
"unsafe"
)
func Fn266(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,b,i,x,j,y,g,z,A,k,l,B,n,o,p int32
var q,C,c,D,r,s,d,E,t,F,h,u,G,H,v,I int32
var J,K,L,N,O,P,Q,e,R,S,T,U,V,W,X,Y int32
_=P
f=0
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+28)=f
i=1
x= *_i32(a,uint32(l0)+28)
if x!=i{goto e
}
g=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto f
}
k=1
l=Fn11520(m,g,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l!=0{c=l
goto b
}
n=g
o=k
p=9
q=4
g:Fn11503(m,p,o,0,q,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h:m.G0=b+32
return
b:D= *_i32(a,uint32(c)+16)
r= *(*int32)(unsafe.Add(a,_consts[0]))
if r!=0{goto i
}
s=10236884
j:d=Fn337(m,c+20,D,b+28,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t= *_i32(a,uint32(b)+28)
F= *_i32(a,uint32(t)+8)
if 0<F{goto k
}
J= *_i32(a,uint32(d)+188)
if J!=0{goto c
}
K= *_i32(a,uint32(d)+184)
if K!=0{goto c
}
L= *_i32(a,uint32(d)+192)
if L==0{goto l
}
c: *_i32(a,uint32(b)+16)=c
Fn10898(m,0,2,8538429,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
d:Fn369(m,d)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+28)
Fn378(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto h
e:j=1
Fn11502(m,j,j)
a=m.M
y=m.ExcPending
if y==0{n=f
o=f
p=i
q=0
goto g
}
a:return
f:A= *_i32(a,uint32(g))
c=A
goto b
i:s=r
goto j
k:h= *_i32(a,uint32(t))
u=int32(*_u8(a,uint32(h)+8))
G= *_i32(a,uint32(h)+4)
H= *_i32(a,uint32(h)+12)
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+4)=G
*_i32(a,uint32(b))=c
if u!=0{goto m
}
v=32
n: *_i32(a,uint32(b)+8)=base.I32_extend8_s(v)
Fn10898(m,0,2,8632343,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
m:v=u
goto n
l:O= *(*int32)(unsafe.Add(a,_consts[1]))
P=Fn11547(m,l1,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
e= *_i32(a,uint32(l1))
R=Fn374(m,d+72)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(e-16))=R
T=257
*_u16(a,uint32(e-8))=uint16(T)
*_i32(a,uint32(e-12))=1
U=int32(*_u8(a,uint32(c)+4))
if U&64==0{goto o
}
p: *_i32(a,uint32(e-4))=c
goto d
o:V= *_i32(a,uint32(c))
*_i32(a,uint32(c))=V+1
goto p
}
func Fn267(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,w,b,i,x,j,y,g,z,A,k,l,B,n,o,p int32
var q,C,c,D,r,s,d,E,t,F,h,u,G,H,v,I int32
var J,K,L,N,O,P,Q,R,S,e,T,U,V,W,X,Y int32
var Z,aa int32
_=R
f=0
w=m.G0
b=w-32
m.G0=b
*_i32(a,uint32(b)+28)=f
i=1
x= *_i32(a,uint32(l0)+28)
if x!=i{goto e
}
g=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z==6{goto f
}
k=1
l=Fn11520(m,g,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if l!=0{c=l
goto b
}
n=g
o=k
p=9
q=4
g:Fn11503(m,p,o,0,q,n)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
h:m.G0=b+32
return
b:D= *_i32(a,uint32(c)+16)
r= *(*int32)(unsafe.Add(a,_consts[0]))
if r!=0{goto i
}
s=10236884
j:d=Fn337(m,c+20,D,b+28,s)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
t= *_i32(a,uint32(b)+28)
F= *_i32(a,uint32(t)+8)
if 0<F{goto k
}
K= *_i32(a,uint32(d)+188)
if K!=0{goto c
}
L= *_i32(a,uint32(d)+184)
if L!=0{goto c
}
N= *_i32(a,uint32(d)+192)
if N==0{goto l
}
c: *_i32(a,uint32(b)+16)=c
O= *(*int32)(unsafe.Add(a,_consts[2]))
Fn13876(m,O,8538429,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
d:Fn369(m,d)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+28)
Fn378(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto h
e:j=1
Fn11502(m,j,j)
a=m.M
y=m.ExcPending
if y==0{n=f
o=f
p=i
q=0
goto g
}
a:return
f:A= *_i32(a,uint32(g))
c=A
goto b
i:s=r
goto j
k:h= *_i32(a,uint32(t))
u=int32(*_u8(a,uint32(h)+8))
G= *_i32(a,uint32(h)+12)
H= *_i32(a,uint32(h)+4)
*_i32(a,uint32(b))=c
*_i32(a,uint32(b)+4)=H
*_i32(a,uint32(b)+12)=G
if u!=0{goto m
}
v=32
n: *_i32(a,uint32(b)+8)=base.I32_extend8_s(v)
I= *(*int32)(unsafe.Add(a,_consts[2]))
Fn13876(m,I,8632343,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto d
m:v=u
goto n
l:Q= *(*int32)(unsafe.Add(a,_consts[1]))
R=Fn11547(m,l1,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e= *_i32(a,uint32(l1))
T=Fn374(m,d+72)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(e-16))=T
V=257
*_u16(a,uint32(e-8))=uint16(V)
*_i32(a,uint32(e-12))=1
W=int32(*_u8(a,uint32(c)+4))
if W&64==0{goto o
}
p: *_i32(a,uint32(e-4))=c
goto d
o:X= *_i32(a,uint32(c))
*_i32(a,uint32(c))=X+1
goto p
}
func Fn712(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int64,l8 int64)int32{a:=m.M
var g,A,b,l,h,B,C,n,D,i,E,o,p,F,q,e int32
var r,c,G,H,s,f,t,u,j,I,J,v,d,k,K,L int32
var w,N,O,P,Q,R,S,x,T,y,U int32
var V,z int64
_,_=N,P
g=0
A=m.G0
b=A-32
m.G0=b
*_i32(a,uint32(b)+28)=g
if l5!=0{goto e
}
D= *_i32(a,uint32(l6)+24)
i=Fn13257(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=i
o= *_i32(a,uint32(l6)+20)
if o==0{goto b
}
if 2147483647<uint64(l7){goto f
}
p=base.I32_wrap_i64(l7)
g:F= *_i32(a,uint32(l6)+16)
q=o
e=g
r=g
c=F
h:G=int32(*_u8(a,uint32(l6)+8))
if G&4!=0{goto i
}
H= *_i32(a,uint32(c)+24)
V= *_i64(a,uint32(c)+16)
z=V
s=e
f=H
t=c+32
j:u=int32(*_u8(a,uint32(c)+8))
if u!=6{goto k
}
J= *_i32(a,uint32(c))
v=J
d=0
l:k=Fn713(m,l1,l2,l3,l4,v,p,b+28,l8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if k==0{goto d
}
*_i32(a,uint32(b)+8)=k
L= *_i32(a,uint32(k)+4)
if L&64!=0{goto m
}
w=262
n: *_i32(a,uint32(b)+16)=w
if f!=0{goto o
}
P=Fn13300(m,i,z,b+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:if d==0{goto c
}
R=int32(*_u8(a,uint32(d)+4))
if R&64!=0{goto c
}
S= *_i32(a,uint32(d))
x=S-1
*_i32(a,uint32(d))=x
if x!=0{goto c
}
Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
c:y=q-1
if y!=0{q=y
e=s
r=f
c=t
goto h
}
b:U= *_i32(a,uint32(b)+28)
m.G0=b+32
return U
e:if 2147483647<uint64(l7){goto p
}
l=base.I32_wrap_i64(l7)
q:h=Fn713(m,l1,l2,l3,l4,l5,l,b+28,l8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if h!=0{goto r
}
*_i32(a,uint32(l0)+8)=1
goto b
p:l= -1
goto q
a:return 0
r: *_i32(a,uint32(l0))=h
C= *_i32(a,uint32(h)+4)
if C&64!=0{goto s
}
n=262
t: *_i32(a,uint32(l0)+8)=n
goto b
s:n=6
goto t
f:p= -1
goto g
i:z=base.I64_extend_i32_u(e)
s=e+1
f=r
t=c+16
goto j
k:if u==0{goto c
}
j=Fn13649(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j==0{goto b
}
v=j
d=j
goto l
m:w=6
goto n
o:N=Fn13285(m,i,f,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto d
goto d
}
func Fn1009(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,c,i,j,w,x,g,k,l,y,z,A,B,f,b,C int32
var D,E,d,F,G,H,n,I,o,J,p,K,q,L,e,r int32
var s,h,N int32
var O,t,u,P,Q int64
_=G
v=m.G0
c=v-16
m.G0=c
i= *_i32(a,uint32(l0)+28)
if 2<=uint32(i){goto f
}
if i==0{goto g
}
g=l0+48
k=int32(*_u8(a,uint32(l0)+56))
if k!=4{goto h
}
t= *_i64(a,uint32(g))
*_i64(a,uint32(c)+8)=t
u=t
i:if 2147483648<=uint64(u){goto j
}
f= *(*int32)(unsafe.Add(a,_consts[3]))
b=Fn11438(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(b)+16)=12
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
D=0
*_u8(a,uint32(b)+32)=uint8(D)
P= *(*int64)(unsafe.Add(a,_consts[4]))
*_i64(a,uint32(b)+20)=P
E= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+28)=E
Q= *_i64(a,uint32(c)+8)
d=Fn13647(m,Q)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn13409(m,b,d,1,16)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n= *_i32(a,uint32(d)+4)
if n&64!=0{goto c
}
I= *_i32(a,uint32(d))
o=I-1
*_i32(a,uint32(d))=o
if o!=0{goto c
}
if n&128!=0{goto k
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:p= *_i32(a,uint32(b)+4)
if p&64!=0{e=f
goto b
}
K= *_i32(a,uint32(b))
q=K-1
*_i32(a,uint32(b))=q
if q!=0{e=f
goto b
}
if p&128!=0{goto l
}
Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
e=f
b: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(e)
d:m.G0=c+16
return
e:Fn11503(m,r,h,0,h,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto d
f:j=1
Fn11502(m,0,j)
a=m.M
w=m.ExcPending
if w==0{r=j
s=0
h=0
goto e
}
a:return
g:x= *(*int32)(unsafe.Add(a,_consts[3]))
e=x
goto b
h:l=1
if k==l{goto m
}
z=Fn11526(m,g,c+8,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{r=9
s=g
h=l
goto e
}
O= *_i64(a,uint32(c)+8)
u=O
goto i
m:y= *(*int32)(unsafe.Add(a,_consts[3]))
e=y
goto b
j: *_i32(a,uint32(c))=2147483647
Fn11511(m,1,9102204,c)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto d
k:Fn38023(m,d)
a=m.M
goto c
l:Fn38023(m,b)
a=m.M
e=f
goto b
}
func Fn1107(m*base.Module,l0 int32,l1 int32){a:=m.M
var c9,b,da,db,dc,E,aS,R,S,dd,aT,aU,aV,aW,aX,aY int32
var aZ,a0,de,T,U,V,W,df,a1,a2,a3,a4,a5,dg,a6,a7 int32
var a8,X,dh,a9,ba,bb,bc,bd,di,be,bf,bg,Y,d,j,bh int32
var dj,e,Z,aa,dk,bi,bj,bk,ab,ac,dl,l,ad,bl,ae,af int32
var t,k,bm,bn,u,bo,bp,dm,bq,br,dn,F,bs,G,bt,v int32
var bu,bv,ag,bw,do,dp,bx,by,dq,bz,dr,bA,bB,bC,bD,bE int32
var bF,ah,ai,ds,aj,ak,H,I,bG,w,bH,al,bI,h,bJ,dt int32
var du,bK,am,bL,bM,bN,bO,bP,bQ,dv,bR,dw,bS,bT,bU,J int32
var bV,an,ao,dx,bW,bX,bY,bZ,b0,b1,b2,b3,dy,ap,aq,ar int32
var x,dz,dA,as,y,z,dB,b4,dC int32
var f,dD,b5,b6,b7,at,b8,b9,ca,au,cb,cc,cd,av,ce,cf int64
var aw,cg,ch,ci,cj,ck,ax,cl,cm,cn,co,cp,cq,cr,ay,p int64
var K,cs,ct,cu,cv,cw,cx,A,n,L,cy,az,aA,aB,o,aC int64
var B,c,cz,q,cA,g,i,cB,cC,cD,C,aD,aE,cE,r,cF int64
var aF,cG,aG,cH,aH,cI,cJ,dE,cK,cL,cM,cN,cO,cP,N,aI int64
var cQ,cR,cS,cT,cU,cV,cW,aJ,O,aK,cX,cY,cZ,c0,c1,c2 int64
var aL,P,aM,aN,D,aO,aP,c3,s,c4,aQ,Q,c5,c6,c7,c8 int64
var aR int64
_=dm
c9=m.G0
b=c9-48
m.G0=b
da= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+32
*_i32(a,uint32(b))=b+40
db=Fn11538(m,da,8796888,b)
a=m.M
dc=m.ExcPending
if dc!=0{goto g
}
if db!= -1{goto q
}
r:m.G0=b+48
return
g:return
q:f= *_i64(a,uint32(b)+40)
dD= *_i64(a,uint32(b)+32)
b5=dD-1
if uint64(b5)<=4{goto s
}
J=0
if uint64(f-78435229598420)<18446665638479953197{goto t
}
c7=f<<2+128179
c8=146097
aR=base.I64_div_u_s(c7,c8)
bV=base.I32_wrap_i64(c7-aR*c8)|3
an=base.I32_div_u_s(bV,int32(1461))
if uint64(base.I64_extend_i32_u(21474836-an))<uint64(aR){ap=J
aq=J
ar=0
goto h
}
ao=bV-an*1461
dx=base.B2i32(1223<uint32(ao))
bW=dx+(an+base.I32_wrap_i64(aR)*100)
if bW<4801{goto u
}
bX= -4800
v:if 1223<uint32(ao){goto w
}
bY=3
x:bZ=2
b0=5
b1=int32(uint32(ao)>>(uint(bZ)%32))*b0+bZ
b2=153
b3=base.I32_div_u_s(b1&65535,b2)
dy=base.I32_div_u_s((b1-b3*b2)&255,b0)
ap=bY+b3
aq=bX+bW
ar=dy+1
h: *_i32(a,uint32(b+20))=aq
*_i32(a,uint32(b+28))=ap
*_i32(a,uint32(b+24))=ar
y:x=10393520
c:dz= *_i32(a,uint32(b)+28)
dA= *_i32(a,uint32(x+dz<<2))
as=dA
z:y=Fn37997(m,as)
a=m.M
z=Fn11462(m,(y+28)&-8)
a=m.M
dB=m.ExcPending
if dB!=0{goto g
}
*_i32(a,uint32(z)+16)=y
*_i64(a,uint32(z)+8)=0
*_i64(a,uint32(z))=94489280513
b4=z+20
if y!=0{goto A
}
B: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=z
dC=0
*_u8(a,uint32(y+b4))=uint8(dC)
goto r
s:switch base.I32_wrap_i64(b5)-1{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
default:}
E=0
if uint64(f-78435229598420)<18446665638479953197{goto G
}
b6=f<<2+128179
b7=146097
at=base.I64_div_u_s(b6,b7)
aS=base.I32_wrap_i64(b6-at*b7)|3
R=base.I32_div_u_s(aS,int32(1461))
if uint64(base.I64_extend_i32_u(21474836-R))<uint64(at){T=E
U=E
V=0
goto i
}
S=aS-R*1461
dd=base.B2i32(1223<uint32(S))
aT=dd+(R+base.I32_wrap_i64(at)*100)
if aT<4801{goto H
}
aU= -4800
I:if 1223<uint32(S){goto J
}
aV=3
K:aW=2
aX=5
aY=int32(uint32(S)>>(uint(aW)%32))*aX+aW
aZ=153
a0=base.I32_div_u_s(aY&65535,aZ)
de=base.I32_div_u_s((aY-a0*aZ)&255,aX)
T=aV+a0
U=aU+aT
V=de+1
i: *_i32(a,uint32(b+20))=U
*_i32(a,uint32(b+28))=T
*_i32(a,uint32(b+24))=V
x=10393584
goto c
F:am=0
if 18446744073709546503<=uint64(f-2380953){goto L
}
bS=am
bT=am
bU=am
M: *_i32(a,uint32(b+20))=bT
*_i32(a,uint32(b+28))=bU
*_i32(a,uint32(b+24))=bS
x=10393456
goto c
E:Y=b+20
d=b+28
j=b+24
bh=0
dj=m.G0
e=dj-32
m.G0=e
if uint64(f-324542847)<=18446744073385356766{goto N
}
aa=base.I32_div_u_s(base.I32_wrap_i64(f)-347687,int32(6940))
ce=base.I64_extend_i32_u(aa)
cf=ce*45971+31524
aw=16
cg=int64(uint64(cf)>>(uint(aw)%64))+ce*2744
dk=base.I32_div_u_s(base.I32_wrap_i64(cg),int32(25920))
ch=base.I64_extend_i32_u(dk)
ci=(ch*281474976684736+cg)<<(uint(aw)%64)|cf&65535
cj=base.I64_div_u_s(ci,int64(25920))
ck=cj*-25920+ci
ax=cj|ch<<(uint(aw)%64)
cl=f-354627
if ax<cl{goto O
}
p=ax
K=ck
bk=aa
P:cs=f-348071
if p<=cs{goto Q
}
*_i32(a,uint32(e)+8)=0
*_i64(a,uint32(e)+16)=K
*_i64(a,uint32(e)+24)=p
cy=base.I64_rem_u_s(p,int64(7))
az=p
aA=cy
ae=base.I32_wrap_i64(cy)
aB=K
af=bh
j:o=az
aC=aA
t=ae
B=aB
k=af
bm=1
R:c=f-347997
if B<=19439{goto S
}
cz=o+1
bn=t+1
if bn==7{cA=cz
goto T
}
q=cz
u=bn
d:if 5<uint32(u){g=q
goto k
}
if int32(1)<<(uint(u)%32)&41==0{g=q
goto k
}
cA=q
T:g=cA+1
k:bo=bk*19
i=g<<32
bp=base.I32_wrap_i64(g)
if base.I64_extend32_s(g)<=c{goto U
}
bu=bo+k
*_i32(a,uint32(Y))=bu
if(i-760209211392)>>32<=c{goto V
}
*_i32(a,uint32(d))=7
ag=base.I32_wrap_i64(c-g)+207
*_i32(a,uint32(j))=ag
bw=1
do=base.I32_rem_s(bu-bw,int32(19))
if bw<<(uint(do)%32)&337060!=0{goto W
}
if 0<ag{goto b
}
by= -2
X:dq= *_i32(a,uint32(d))
*_i32(a,uint32(d))=by+dq
bz= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bz+30
if-30<bz{goto b
}
dr= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dr-1
bA= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bA+29
if-29<bA{goto b
}
cG=0
bB=0
aG=o-365
cH=base.I64_div_s(aG+310,int64(6940))
aH=base.I64_extend32_s(cH)
cI=aH*45971+31524
cJ=int64(uint64(cI)>>16)
dE=base.I64_div_u_s(cJ^9223372036854775800,int64(2744))
if uint64(aH)<=uint64(dE){goto Y
}
N=cG
aI=cG
Z:bC=base.I32_wrap_i64(cH)
cQ=aG-6630
if N<cQ{goto aa
}
O=N
aK=aI
bF=bC
ab:cX=aG-74
if cX<O{aM=O
ak=bB
aN=aK
goto l
}
cY=O
ah=bB
cZ=aK
ai=10393648
ac:ds= *_i32(a,uint32(ai))
c0=cZ+base.I64_extend_i32_s(ds*765433)
c1=25920
c2=base.I64_div_s(c0,c1)
aL=c0-c2*c1
aj=ah+1
P=cY+c2
if 16<uint32(ah){aM=P
ak=aj
aN=aL
goto l
}
if P<=cX{cY=P
ah=aj
cZ=aL
ai=ai+4
goto ac
}
aM=P
ak=aj
aN=aL
l: *_i32(a,uint32(e+12))=bF
*_i64(a,uint32(e+24))=aM
*_i32(a,uint32(e+8))=ak
*_i64(a,uint32(e+16))=aN
H= *_i32(a,uint32(e)+8)
D= *_i64(a,uint32(e)+24)
aO=base.I64_rem_s(D,int64(7))
I=base.I32_wrap_i64(aO)
aP= *_i64(a,uint32(e)+16)
if aP<=19439{goto ad
}
c3=D+1
bG=I+1
if bG==7{c4=c3
goto ae
}
s=c3
w=bG
e:if 5<uint32(w){aQ=s
goto m
}
if int32(1)<<(uint(w)%32)&41==0{aQ=s
goto m
}
c4=s
ae:aQ=c4+1
m:bH=bp
al=base.I32_wrap_i64(aQ)
af:Q=c-base.I64_extend_i32_s(al)
c5=Q-29
bI=bH-al
if base.B2i32(bI!=385)&base.B2i32(bI!=355)==0{goto ag
}
if Q<=58{goto ah
}
c6= -58
ai: *_i32(a,uint32(d))=3
h=base.I32_wrap_i64(Q+c6)
a: *_i32(a,uint32(j))=h
b:m.G0=e+32
bJ= *_i32(a,uint32(b)+20)
if bJ<=0{as=9844351
goto z
}
dt=base.I32_rem_u_s(bJ-1,int32(19))
du= *_i32(a,uint32(dt<<2)+uint32(_consts[6]))
if du==13{goto aj
}
bK=10393792
ak:x=bK
goto c
D:X=0
if 18446743289341181267<=uint64(f-784368370350){goto al
}
be=X
bf=X
bg=X
am: *_i32(a,uint32(b+20))=bf
*_i32(a,uint32(b+28))=bg
*_i32(a,uint32(b+24))=be
x=10393584
goto c
C:W=0
if 18446743289341181267<=uint64(f-784368370350){goto an
}
a6=W
a7=W
a8=W
ao: *_i32(a,uint32(b+20))=a7
*_i32(a,uint32(b+28))=a8
*_i32(a,uint32(b+24))=a6
goto y
G:T=E
U=E
V=0
goto i
H:aU= -4801
goto I
J:aV= -9
goto K
an:b8=f<<2+128331
b9=1461
ca=base.I64_div_u_s(b8,b9)
au=b8-ca*b9
df=base.B2i32(1223<uint64(au))
a1=df+base.I32_wrap_i64(ca)
if uint32(a1)<4801{goto ap
}
a2= -4800
aq:a3=base.I32_wrap_i64(int64(uint64(au)>>2))*5+2
a4=base.I32_div_u_s(a3&65535,int32(153))
if 1223<uint64(au){goto ar
}
a5=3
as:dg=base.I32_div_u_s((a3-a4*153)&255,int32(5))
a6=dg+1
a7=a2+a1
a8=a4+a5
goto ao
ap:a2= -4801
goto aq
ar:a5= -9
goto as
al:cb=f<<2+128331
cc=1461
cd=base.I64_div_u_s(cb,cc)
av=cb-cd*cc
dh=base.B2i32(1223<uint64(av))
a9=dh+base.I32_wrap_i64(cd)
if uint32(a9)<4801{goto at
}
ba= -4800
au:bb=base.I32_wrap_i64(int64(uint64(av)>>2))*5+2
bc=base.I32_div_u_s(bb&65535,int32(153))
if 1223<uint64(av){goto av
}
bd=3
aw:di=base.I32_div_u_s((bb-bc*153)&255,int32(5))
be=di+1
bf=ba+a9
bg=bc+bd
goto am
at:ba= -4801
goto au
av:bd= -9
goto aw
N:Z=0
*_i32(a,uint32(Y))=Z
*_i32(a,uint32(d))=Z
h=Z
goto a
O:cm=ax
cn=ck
bi=aa
ax:co=cn+179876755
cp=25920
cq=base.I64_div_s(co,cp)
cr=co-cq*cp
bj=bi+1
ay=cm+cq
if ay<cl{cm=ay
cn=cr
bi=bj
goto ax
}
p=ay
K=cr
bk=bj
goto P
Q:ct=p
ab=bh
cu=K
ac=10393648
ay:dl= *_i32(a,uint32(ac))
cv=cu+base.I64_extend_i32_s(dl*765433)
cw=25920
cx=base.I64_div_s(cv,cw)
A=cv-cx*cw
l=ab+1
n=ct+cx
if 16<uint32(ab){goto az
}
if n<=cs{ct=n
ab=l
cu=A
ac=ac+4
goto ay
}
az: *_i32(a,uint32(e)+8)=l
*_i64(a,uint32(e)+16)=A
*_i64(a,uint32(e)+24)=n
L=base.I64_rem_s(n,int64(7))
ad=base.I32_wrap_i64(L)
if 18<uint32(l){az=n
aA=L
ae=ad
aB=A
af=l
goto j
}
bl=0
if int32(1)<<(uint(l)%32)&337060==bl{az=n
aA=L
ae=ad
aB=A
af=l
goto j
}
o=n
aC=L
t=ad
B=A
k=l
bm=bl
goto R
S:if base.B2i32(aC==2)&bm&base.B2i32(9924<=B)!=0{goto aA
}
if B<16789{goto aB
}
if int32(base.Ui32(int32(149833))>>(uint(k)%32))&base.B2i32(uint32(k)<18)&base.B2i32(aC==1)==0{q=o
u=t
goto d
}
aA:q=o+1
u=t+1
goto d
aB:q=o
u=t
goto d
U: *_i32(a,uint32(Y))=bo+k+1
if c<(i+253403070464)>>32{goto aC
}
dn= *_i32(a,uint32(k<<2)+uint32(_consts[6]))
cB=B+base.I64_extend_i32_s(dn*765433)
cC=25920
cD=base.I64_div_s(cB,cC)
C=cD+o
aD=base.I64_rem_s(C,int64(7))
F=base.I32_wrap_i64(aD)
aE=cB-cD*cC
if aE<=19439{goto aD
}
cE=C+1
bt=F+1
if bt==7{cF=cE
goto aE
}
r=cE
v=bt
f:if 5<uint32(v){aF=r
goto n
}
if int32(1)<<(uint(v)%32)&41==0{aF=r
goto n
}
cF=r
aE:aF=cF+1
n:bH=base.I32_wrap_i64(aF)
al=bp
goto af
aC:dm=base.B2i32(c<(i+128849018880)>>32)
if c<(i+128849018880)>>32{goto aF
}
bq=2
aG: *_i32(a,uint32(d))=bq
if c<(i+128849018880)>>32{goto aH
}
br= -29
aI:h=base.I32_wrap_i64(c-g)+br
goto a
aF:bq=1
goto aG
aH:br=1
goto aI
aD:if uint32(k)<18{goto aJ
}
bs= -18
aK:G=bs+k
if aE<9924{goto o
}
if aD!=2{goto o
}
if(int32(base.Ui32(int32(187227))>>(uint(G)%32))|base.B2i32(18<uint32(G)))&1!=0{goto aL
}
o:if aE<16789{r=C
v=F
goto f
}
if int32(base.Ui32(int32(149833))>>(uint(G)%32))&base.B2i32(uint32(G)<18)&base.B2i32(aD==1)==0{r=C
v=F
goto f
}
aL:r=C+1
v=F+1
goto f
aJ:bs=1
goto aK
V:if(i-128849018880)>>32<c{goto aM
}
if(i-257698037760)>>32<c{goto aN
}
if(i-382252089344)>>32<c{goto aO
}
if(i-511101108224)>>32<c{goto aP
}
bv=base.I32_wrap_i64(c-g)
if(i-635655159808)>>32<c{goto aQ
}
*_i32(a,uint32(d))=8
h=bv+178
goto a
aM: *_i32(a,uint32(d))=13
h=base.I32_wrap_i64(c-g)+30
goto a
aN: *_i32(a,uint32(d))=12
h=base.I32_wrap_i64(c-g)+60
goto a
aO: *_i32(a,uint32(d))=11
h=base.I32_wrap_i64(c-g)+89
goto a
aP: *_i32(a,uint32(d))=10
h=base.I32_wrap_i64(c-g)+119
goto a
aQ: *_i32(a,uint32(d))=9
h=bv+148
goto a
W:if 0<ag{goto b
}
dp= *_i32(a,uint32(d))
*_i32(a,uint32(d))=dp-1
bx= *_i32(a,uint32(j))
*_i32(a,uint32(j))=bx+30
if bx<= -30{by= -1
goto X
}
goto b
Y:cK=cJ+aH*2744
cL=25920
cM=base.I64_div_u_s(cK,cL)
cN=16
cO=cI&65535|(cM*281474976684736+cK)<<(uint(cN)%64)
cP=base.I64_div_u_s(cO,cL)
N=cP|cM<<(uint(cN)%64)
aI=cP*-25920+cO
goto Z
aa:cR=N
cS=aI
bD=bC
aR:cT=cS+179876755
cU=25920
cV=base.I64_div_s(cT,cU)
cW=cT-cV*cU
bE=bD+1
aJ=cR+cV
if aJ<cQ{cR=aJ
cS=cW
bD=bE
goto aR
}
O=aJ
aK=cW
bF=bE
goto ab
ad:if aP<9924{goto p
}
if aO!=2{goto p
}
if(int32(base.Ui32(int32(187227))>>(uint(H)%32))|base.B2i32(18<uint32(H)))&1!=0{goto aS
}
p:if aP<16789{s=D
w=I
goto e
}
if int32(base.Ui32(int32(149833))>>(uint(H)%32))&base.B2i32(uint32(H)<18)&base.B2i32(aO==1)==0{s=D
w=I
goto e
}
aS:s=D+1
w=I+1
goto e
ah: *_i32(a,uint32(d))=2
h=base.I32_wrap_i64(c5)
goto a
ag:if 59<Q{c6= -59
goto ai
}
*_i32(a,uint32(d))=2
h=base.I32_wrap_i64(c5)
goto a
aj:bK=10393728
goto ak
L:bL=2
bM=base.I32_wrap_i64(f)<<(uint(bL)%32)+823
bN=65535
bO=1461
bP=base.I32_div_u_s(bM&bN,bO)
bQ=(bM-bP*bO)&bN
dv=base.I32_div_u_s(bQ,int32(120))
bR=1
dw=base.I32_rem_u_s(int32(uint32(bQ)>>(uint(bL)%32)),int32(30))
bS=dw+bR
bT=bP
bU=dv+bR
goto M
t:ap=J
aq=J
ar=0
goto h
u:bX= -4801
goto v
w:bY= -9
goto x
A:base.MemoryCopy(m,b4,as,y)
goto B
}
func Fn1158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,d,u,v,w,x,y,z,g,h,j,i,A,f,k int32
var B,C,l,D,n,o,p,E,F,e,G,q,H,I,J,K int32
var L,N,O,r,P,Q,c int32
var R,S,s int64
_=v
t=m.G0
b=t-48
m.G0=b
d= *_i32(a,uint32(l3)+8)
u= *_i32(a,uint32(d)+32)
switch u{case 0:goto c
case 1:goto d
case 2:goto e
default:c=l2
case 4:goto f
}
b:m.G0=b+48
return c
e:F= *_i32(a,uint32(l3)+504)
*_i32(a,uint32(l3)+504)=F+1
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l3+504
e=Fn11462(m,(l2+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(e)+16)=l2
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
q=e+20
if l2!=0{goto g
}
h:H=0
*_u8(a,uint32(l2+q))=uint8(H)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=e
Fn1191(m,l3,d,b,2,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*_u8(a,uint32(b)+8))
if J!=0{goto i
}
r= -1
j:Fn13803(m,b+16)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn13803(m,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
c=r
goto b
f:if l2==0{goto k
}
g=d+24
h= *_i32(a,uint32(d)+24)
if h!=0{goto l
}
f=l2
m:k= -1
B=Fn13743(m,g,f,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if f== -1{c=k
goto b
}
if B==0{c=k
goto b
}
l= *_i32(a,uint32(g))
D= *_i32(a,uint32(l)+16)
n=l
o=f
p=D
n:if l2!=0{goto o
}
p:E= *_i32(a,uint32(g))
*_i32(a,uint32(E)+16)=o
c=l2
goto b
d:x= *_i32(a,uint32(d)+20)
y=Fn37951(m,l0,1,l2,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c=y
goto b
c:v=Fn10962(m,l0,l2)
a=m.M
w=m.ExcPending
if w==0{c=l2
goto b
}
a:return 0
k:c=0
goto b
l:j= *_i32(a,uint32(h)+16)
i=j+l2
A= *_i32(a,uint32(d)+28)
if uint32(i)<uint32(A){n=h
o=i
p=j
goto n
}
f=i
goto m
o:base.MemoryCopy(m,n+p+20,l0,l2)
goto p
g:base.MemoryCopy(m,q,l0,l2)
goto h
i:Fn1136(m,l3,1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=int32(*_u8(a,uint32(b)+8))
if L==4{goto q
}
S=Fn13641(m,b,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13803(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=S
r:r=base.I32_wrap_i64(s)
goto j
q:R= *_i64(a,uint32(b))
s=R
goto r
}
func Fn1160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,b,f,u,e,v,g,h,k,i,w,j,x,y,l,z int32
var n,o,p,A,B,C,D,E,F,G,d,H,q,I,J,K int32
var L,N,O,P,r,Q,R,c int32
var S,T,s int64
_,_=x,B
t=m.G0
b=t-48
m.G0=b
f= *_i32(a,uint32(l3)+12)
u= *_i32(a,uint32(f)+32)
switch u{case 0:goto d
case 1:goto e
case 2:goto f
default:case 7:c=l2
goto b
}
c= -1
b:m.G0=b+48
return c
f:G= *_i32(a,uint32(l3)+504)
*_i32(a,uint32(l3)+504)=G+1
*_i32(a,uint32(b)+24)=776
*_i32(a,uint32(b)+16)=l3+504
d=Fn11462(m,(l2+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(d)+16)=l2
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if l2!=0{goto g
}
h:I=0
*_u8(a,uint32(l2+q))=uint8(I)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=d
Fn1191(m,l3,f,b,2,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u8(a,uint32(b)+8))
if K!=0{goto i
}
r= -1
j:Fn13803(m,b+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=r
goto b
e:D= *_i32(a,uint32(f)+20)
E=Fn37951(m,l0,1,l2,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
c=E
goto b
d:if l2==0{goto c
}
e= *_i32(a,uint32(l3)+8)
v= *_i32(a,uint32(e)+32)
if v!=4{goto c
}
g=e+24
h= *_i32(a,uint32(e)+24)
if h!=0{goto k
}
j=l2
l:x=Fn13743(m,g,j,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l= *_i32(a,uint32(g))
z= *_i32(a,uint32(l)+16)
n=j
o=l
p=z
m:if l2!=0{goto n
}
o:A= *_i32(a,uint32(g))
*_i32(a,uint32(A)+16)=n
c=l2
goto b
c:B=Fn10962(m,l0,l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=l2
goto b
k:k= *_i32(a,uint32(h)+16)
i=k+l2
w= *_i32(a,uint32(e)+28)
if uint32(i)<uint32(w){n=i
o=h
p=k
goto m
}
j=i
goto l
a:return 0
n:base.MemoryCopy(m,o+p+20,l0,l2)
goto o
g:base.MemoryCopy(m,q,l0,l2)
goto h
i:Fn1136(m,l3,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=int32(*_u8(a,uint32(b)+8))
if N==4{goto p
}
T=Fn13641(m,b,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn13803(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
s=T
q:r=base.I32_wrap_i64(s)
goto j
p:S= *_i64(a,uint32(b))
s=S
goto q
}
func Fn1447(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,b,x,y,f,k,z,A,B,l,e,C,D,n,E,o int32
var g,h,c,F,G,H,I,i,d,J,p,K,q,L,N,r int32
var s,j,t,O,P,u,Q,R,v int32
_,_=L,Q
w=m.G0
b=w-32
m.G0=b
x= *_i32(a,uint32(l0)+28)
if x!=0{goto d
}
f= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(f-16))
if k==0{goto e
}
l= *_i32(a,uint32(k))
e=Fn13254(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=e
Fn13263(m,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
n= *_i32(a,uint32(f-12))
if n!=0{goto f
}
g:o= *_i32(a,uint32(l)+48)
if o==0{goto c
}
g=o
h:h= *_i32(a,uint32(g)+12)
if h==0{goto i
}
i=Fn37997(m,h)
a=m.M
d=Fn11465(m,1,i,32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
p=i+1
*_i32(a,uint32(d)+16)=i+6
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
base.MemoryCopy(m,d+20,int32(8565601),int32(5))
K=58
*_u8(a,uint32(d+25))=uint8(K)
if p!=0{goto j
}
k:q=d
l: *_i32(a,uint32(b)+24)=262
*_i32(a,uint32(b)+16)=q
L=Fn13301(m,e,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r= *_i32(a,uint32(g))
if r!=0{g=r
goto h
}
c:s= *_i32(a,uint32(l)+44)
if s==0{goto b
}
j=s
m:t=Fn1589(m,j,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+16)=t
P= *_i32(a,uint32(t)+4)
if P&64!=0{goto n
}
u=262
o: *_i32(a,uint32(b)+24)=u
Q=Fn13301(m,e,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
v= *_i32(a,uint32(j)+24)
if v!=0{j=v
goto m
}
b:m.G0=b+32
return
d:Fn11501(m)
a=m.M
y=m.ExcPending
if y==0{goto b
}
a:return
e:z= *_i32(a,uint32(f)+16)
A= *_i32(a,uint32(z)+4)
*_i32(a,uint32(b))=A
Fn13876(m,0,9202913,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
f:E=int32(*_u8(a,uint32(n)+24))
if E==2{goto c
}
goto g
i:c=Fn11437(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(c)+16)=5
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
G=0
*_u8(a,uint32(c)+25)=uint8(G)
H= *(*int32)(unsafe.Add(a,_consts[7]))
*_i32(a,uint32(c)+20)=H
I=int32(*(*uint8)(unsafe.Add(a,_consts[8])))
*_u8(a,uint32(c)+24)=uint8(I)
q=c
goto l
j:base.MemoryCopy(m,d+26,h,p)
goto k
n:u=6
goto o
}
func Fn1842(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,z,d,n,A,p,B,k,C,h,q,D,l,E,F,r int32
var G,H,I,J,K,L,N,s,O,P,i,Q,R,t,S,o int32
var T,u,b,e,U,V,W,j,X,Y,f,Z,v,w,x,y int32
var aa,ab,ac,c int32
g=0
z=m.G0
d=z-16
m.G0=d
*_i64(a,uint32(d)+8)=0
n=Fn15666(m,1228,d+8,l3,l1|32)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if n!=0{goto e
}
f:i= *_i32(a,uint32(d)+8)
if i==0{c=g
goto b
}
Q=int32(*_u8(a,uint32(i)+4))
if Q&64!=0{c=g
goto b
}
R= *_i32(a,uint32(i))
t=R-1
*_i32(a,uint32(i))=t
if t!=0{c=g
goto b
}
Fn11415(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=g
b:m.G0=d+16
return c
g:o= *_i32(a,uint32(d)+8)
if o!=0{goto h
}
ac= *(*int32)(unsafe.Add(a,_consts[9]))
c=ac
goto b
a:return 0
e:p=Fn15124(m,l3)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=Fn15561(m,1228,0,d+8,p)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if k!=0{goto i
}
Fn15129(m,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
s= -1
j:O=Fn15681(m,n)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if 0<=O|s{goto g
}
goto f
i:h=0
if l0==h{l=h
goto c
}
q= *_i32(a,uint32(l0))
if q==0{l=h
goto c
}
D= *_i32(a,uint32(q)+8)
l=D
c:if l!=0{goto k
}
r=h
l:G=Fn1845(m,n,k,l0,l2,h,r)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn15551(m,k)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn15550(m,k)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
s=G|I|K
goto j
k:E= *_i32(a,uint32(l)+4)
F= *_i32(a,uint32(E)+12)
r=F
goto l
h:T= *_i32(a,uint32(o)+16)
u=0
*_u8(a,uint32(o+T)+20)=uint8(u)
b= *_i32(a,uint32(d)+8)
if b==u{c=g
goto b
}
e= *_i32(a,uint32(b)+16)
U= *_i32(a,uint32(d)+12)
if uint32(U)<=uint32(e){goto m
}
V=int32(*_u8(a,uint32(b)+4))
if V&64!=0{goto d
}
W= *_i32(a,uint32(b))
if W!=1{goto d
}
j=Fn11467(m,b,1,e,24)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=e
Y= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=Y& -513
c=j
goto b
m:c=b
goto b
d:f=Fn11462(m,(e+28)&-8)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
v= *_i32(a,uint32(b)+16)
if uint32(e)<uint32(v){goto n
}
w=v
o:x=w+1
if x!=0{goto p
}
q:aa=int32(*_u8(a,uint32(b)+4))
if aa&64!=0{c=f
goto b
}
ab= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ab-1
c=f
goto b
n:w=e
goto o
p:y=20
base.MemoryCopy(m,f+y,b+y,x)
goto q
}
func Fn1974(m*base.Module,l0 int32)int32{a:=m.M
var f,e,c,x,j,y,g,k,z,l,n,d,b,o,A,p int32
var B,C,D,h,q,E,r,i,F,s,G,H,I,J,t,u int32
var v,K,w,L int32
f= *_i32(a,uint32(l0))
e= *_i32(a,uint32(f)+16)
c=Fn11470(m,1,28)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
j=Fn11470(m,e,32)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
*_i32(a,uint32(c))=j
g=e<<2
k=Fn11462(m,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+20)=e
*_i32(a,uint32(c)+16)=e
*_i32(a,uint32(c)+4)=k
*_i64(a,uint32(c)+8)=0
if g!=0{goto b
}
c:l= *_i32(a,uint32(f)+8)
if l!=0{goto d
}
e:K= *_i32(a,uint32(f)+12)
*_i32(a,uint32(c)+12)=K
w=Fn11470(m,1,4)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(w))=c
return w
}
a:return 0
b:base.MemoryFill(m,k,int32(255),g)
goto c
d:n= *_i32(a,uint32(f))
d=n+l<<5-32
b=j
f:o=d+8
A=int32(*_u8(a,uint32(o)))
if A!=0{goto g
}
u=b
h:v=d-32
if uint32(n)<=uint32(v){d=v
b=u
goto f
}
goto e
g:p=d+12
B= *_i32(a,uint32(p))
C= *_i32(a,uint32(d+4))
D= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(d))
q= *_i32(a,uint32(o))
*_i32(a,uint32(b)+8)=q
*_i32(a,uint32(b)+4)=C
*_i32(a,uint32(b))=h
if q&65280!=0{goto i
}
j:r=B&(e-1)<<2+D
i= *_i32(a,uint32(d+16))
F= *_i32(a,uint32(d+20))
s= *_i32(a,uint32(d+24))
*_i32(a,uint32(b)+24)=s
*_i32(a,uint32(b)+20)=F
*_i32(a,uint32(b)+16)=i
if s&65280!=0{goto k
}
l:H= *_i32(a,uint32(d+28))
*_i32(a,uint32(b)+28)=H
I= *_i32(a,uint32(p))
*_i32(a,uint32(b)+12)=I
J= *_i32(a,uint32(r))
*_i32(a,uint32(b)+28)=J
t= *_i32(a,uint32(c)+8)
*_i32(a,uint32(r))=t
*_i32(a,uint32(c)+8)=t+1
u=b+32
goto h
i:E= *_i32(a,uint32(h))
*_i32(a,uint32(h))=E+1
goto j
k:G= *_i32(a,uint32(i))
*_i32(a,uint32(i))=G+1
goto l
}
func Fn2001(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,r,s,t,b,k,u,f,g,v,c,w,x,y,z,A int32
var B,C,D,E,h,F,G,i,H,j,l,I,J,K,n,L int32
var N,O,P,Q,o,R,p,S,T,d,U,q,V,W int32
e=Fn1958(m)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(e))
t=m.G0
b=t-16
m.G0=b
*_i32(a,uint32(b)+4)=l2
k=Fn9432(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(b)+8)=k
if l3!=0{goto e
}
n=k
f:Fn9433(m,n)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
o=0
g:m.G0=b+16
if o== -1{goto h
}
p= *(*int32)(unsafe.Add(a,_consts[10]))
S= *_i32(a,uint32(p)+24)
T= *_i32(a,uint32(p)+16)
d=Fn11462(m,(S-int32(uint32(T^-1)>>30)&1)<<4+56)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i64(a,uint32(d))=0
q=d+8
V= *(*int32)(unsafe.Add(a,_consts[10]))
Fn13598(m,q,V)
a=m.M
W=m.ExcPending
if W==0{*_i32(a,uint32(d))=e
*_i32(a,uint32(d)+28)=27974840
*_i32(a,uint32(l0)+8)=776
*_i32(a,uint32(l0))=q
return 0
}
a:return 0
b:N= *_i32(a,uint32(b)+8)
Fn9433(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[11]))
Fn1920(m,P,9146344,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
o= -1
goto g
e:f=l2+l3
i:g=Fn9439(m,b+8)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=Fn9439(m,b+8)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn9440(m,g,b+4,f,b+8)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x==0{goto b
}
Fn9438(m,b+8,g)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn9440(m,c,b+4,f,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto b
}
Fn9438(m,b+8,c)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn1954(m,s,g,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto c
}
h= *_i32(a,uint32(b)+12)
F=int32(*_u8(a,uint32(h)+24))
if F==0{goto c
}
Fn13803(m,h+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(h)+24)=0
c:if c==0{goto d
}
i= *_i32(a,uint32(c))
H= *_i32(a,uint32(c)+4)
j= *_i32(a,uint32(b)+12)
l= *_i32(a,uint32(c)+8)
*_i32(a,uint32(j)+24)=l
*_i32(a,uint32(j)+20)=H
*_i32(a,uint32(j)+16)=i
if l&65280==0{goto d
}
I= *_i32(a,uint32(i))
*_i32(a,uint32(i))=I+1
d:J= *_i32(a,uint32(b)+4)
if J!=f{goto i
}
K= *_i32(a,uint32(b)+8)
n=K
goto f
h:Fn1972(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return-1
}
func Fn2334(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,u,b,h,p,v,i,w,q,x,y,f,r,s,z,A int32
var j,k,l,n,B,C,d,D,g,o,E,F,G,H,I int32
var J,K,e,L,t,N int64
c=0
u=m.G0
b=u-32
m.G0=b
*_i64(a,uint32(b)+24)=516
*_i64(a,uint32(b)+16)=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-4)<=4294967292{goto g
}
if h==1{d=c
goto b
}
i=l0- -64
w=int32(*_u8(a,uint32(l0)+72))
if w==4{goto h
}
q=2
x=Fn11526(m,i,b+24,q)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=0{goto d
}
j=9
k=i
l=q
n=0
e:Fn11503(m,j,l,0,n,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f:m.G0=b+32
return
b:e= *_i64(a,uint32(b)+24)
if uint64(e-512)<12{goto c
}
if e==1024{goto c
}
if uint64(e-256)<22{goto c
}
*_i64(a,uint32(b))=e
Fn10898(m,0,2,9012612,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto f
i:C= *_i32(a,uint32(f))
d=C
goto b
g:p=1
Fn11502(m,p,3)
a=m.M
v=m.ExcPending
if v==0{j=p
k=c
l=c
n=0
goto e
}
a:return
d:if h!=3{d=c
goto b
}
f=l0+80
r=int32(*_u8(a,uint32(l0)+88))
if r==7{goto i
}
if r==4{goto j
}
s=3
z=Fn11526(m,f,b+16,s)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{d=c
goto b
}
j=9
k=f
l=s
n=8
goto e
h:J= *_i64(a,uint32(i))
*_i64(a,uint32(b)+24)=J
goto d
j:K= *_i64(a,uint32(f))
*_i64(a,uint32(b)+16)=K
d=c
goto b
c:g= *_i32(a,uint32(l0)+48)
o= *_i32(a,uint32(l0)+56)
if o&255==7{goto k
}
if o&65280!=0{goto l
}
m:H= *_i32(a,uint32(l0)+52)
*_i32(a,uint32(l1)+8)=o
*_i32(a,uint32(l1)+4)=H
*_i32(a,uint32(l1))=g
t=e
n:N= *_i64(a,uint32(b)+16)
Fn2332(m,l1,t,d,N,3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto f
k:E=Fn13279(m,g)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=E
L= *_i64(a,uint32(b)+24)
t=L
goto n
l:G= *_i32(a,uint32(g))
*_i32(a,uint32(g))=G+1
goto m
}
func Fn2355(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var ag,D,E,b,F,ah,ai,aj,q,aU,ak,al,am,G,an,ao int32
var ap,H,d,I,e,J,aV,aW,K,aq,ar,as,r,s,aX,aY int32
var aZ,at,au,L,f,N,g,O,a0,a1,P,av,aw,ax,t,u int32
var a2,a3,a4,ay,az,Q,h,R,i,S,a5,a6,T,aA,aB,aC int32
var v,w,a7,a8,a9,aD,aE,U,j,V,k,W,ba,bb,X,aF int32
var aG,aH,x,y,bc,bd,be,aI,aJ,Y,l,Z,n,aa,bf,bg int32
var ab,aK,aL,aM,z,A,bh,bi,bj,aN,aO,aP,ac,o,ad,p int32
var ae,bk,bl,af,aQ,aR,aS,B,C,bm,bn,bo,bp,bq,br,c int32
var bs,aT int32
ag=2
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+16)
if E==0{c=ag
goto a
}
b=D+20
F=0-E
k:ah=int32(*_u8(a,uint32(b)))
ai=ah-9
if int32(1)<<(uint(ai)%32)&8388631!=0{goto l
}
aj=0
m:if aj==0{goto n
}
al=1
am=F+al
if am!=0{b=b+al
F=am
goto k
}
c=ag
a:Fn13803(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto i
}
*_i32(a,uint32(l0)+8)=c
aT=0
o:return aT
p:G=2
switch q-F{case 0:c=G
goto a
case 1:goto q
case 2:goto r
case 3:goto s
case 4:goto t
case 5:goto u
default:}
b:bp= *(*int32)(unsafe.Add(a,_consts[12]))
if bp!=0{aT=0
goto o
}
if l1&268435456!=0{goto v
}
Fn13803(m,l0)
a=m.M
br=m.ExcPending
if br!=0{goto i
}
if l1&134217728!=0{goto w
}
*_i32(a,uint32(l0)+8)=2
return 0
j:goto p
l:aj=base.B2i32(uint32(ai)<=23)
goto m
n:q=0
x:aU=int32(*_u8(a,uint32(q+(D+E+19))))
ak=aU-9
if 23<uint32(ak){goto j
}
if int32(1)<<(uint(ak)%32)&8388631==0{goto j
}
q=q-1
goto x
y:c=2
goto a
z:aN=8699616
aO=int32(*_u8(a,uint32(b)))
if aO!=0{goto A
}
aS=aN
B:B=aS
C=0
c:bm=Fn37838(m,C)
a=m.M
bn=int32(*_u8(a,uint32(B)))
bo=Fn37838(m,bn)
a=m.M
if bm-bo==0{c=G
goto a
}
goto b
t:aI=8879606
aJ=int32(*_u8(a,uint32(b)))
if aJ!=0{goto C
}
aM=aI
D:z=aM
A=0
d:bh=Fn37838(m,A)
a=m.M
bi=int32(*_u8(a,uint32(z)))
bj=Fn37838(m,bi)
a=m.M
if bh-bj!=0{goto b
}
c=3
goto a
u:aD=8905609
aE=int32(*_u8(a,uint32(b)))
if aE!=0{goto E
}
aH=aD
F:x=aH
y=0
e:bc=Fn37838(m,y)
a=m.M
bd=int32(*_u8(a,uint32(x)))
be=Fn37838(m,bd)
a=m.M
if bc-be!=0{goto b
}
c=G
goto a
s:at=8578816
au=int32(*_u8(a,uint32(b)))
if au!=0{goto G
}
ax=at
H:t=ax
u=0
f:a2=Fn37838(m,u)
a=m.M
a3=int32(*_u8(a,uint32(t)))
a4=Fn37838(m,a3)
a=m.M
if a2-a4==0{c=3
goto a
}
ay=8866974
az=int32(*_u8(a,uint32(b)))
if az!=0{goto I
}
aC=ay
J:v=aC
w=0
g:a7=Fn37838(m,w)
a=m.M
a8=int32(*_u8(a,uint32(v)))
a9=Fn37838(m,a8)
a=m.M
if a7-a9!=0{goto b
}
c=2
goto a
r:an=8746113
ao=int32(*_u8(a,uint32(b)))
if ao!=0{goto K
}
as=an
L:r=as
s=0
h:aX=Fn37838(m,s)
a=m.M
aY=int32(*_u8(a,uint32(r)))
aZ=Fn37838(m,aY)
a=m.M
if aX-aZ!=0{goto z
}
c=3
goto a
q:switch ah-48{case 0:goto y
case 1:c=3
goto a
default:goto b
}
K:ap=1
H=b+ap
d=an
I=ap
e=ao
M:J=int32(*_u8(a,uint32(d)))
if J==0{r=d
s=e
goto h
}
if I==0{r=d
s=e
goto h
}
if e!=J{goto N
}
O:K=1
aq=d+K
ar=int32(*_u8(a,uint32(H)))
if ar!=0{H=H+K
d=aq
I=I-K
e=ar
goto M
}
as=aq
goto L
N:aV=Fn37838(m,e)
a=m.M
aW=Fn37838(m,J)
a=m.M
if aV!=aW{r=d
s=e
goto h
}
goto O
G:L=b+1
f=at
N=2
g=au
P:O=int32(*_u8(a,uint32(f)))
if O==0{t=f
u=g
goto f
}
if N==0{t=f
u=g
goto f
}
if g!=O{goto Q
}
R:P=1
av=f+P
aw=int32(*_u8(a,uint32(L)))
if aw!=0{L=L+P
f=av
N=N-P
g=aw
goto P
}
ax=av
goto H
Q:a0=Fn37838(m,g)
a=m.M
a1=Fn37838(m,O)
a=m.M
if a0!=a1{t=f
u=g
goto f
}
goto R
I:Q=b+1
h=ay
R=2
i=az
S:S=int32(*_u8(a,uint32(h)))
if S==0{v=h
w=i
goto g
}
if R==0{v=h
w=i
goto g
}
if i!=S{goto T
}
U:T=1
aA=h+T
aB=int32(*_u8(a,uint32(Q)))
if aB!=0{Q=Q+T
h=aA
R=R-T
i=aB
goto S
}
aC=aA
goto J
T:a5=Fn37838(m,i)
a=m.M
a6=Fn37838(m,S)
a=m.M
if a5!=a6{v=h
w=i
goto g
}
goto U
E:U=b+1
j=aD
V=4
k=aE
V:W=int32(*_u8(a,uint32(j)))
if W==0{x=j
y=k
goto e
}
if V==0{x=j
y=k
goto e
}
if k!=W{goto W
}
X:X=1
aF=j+X
aG=int32(*_u8(a,uint32(U)))
if aG!=0{U=U+X
j=aF
V=V-X
k=aG
goto V
}
aH=aF
goto F
W:ba=Fn37838(m,k)
a=m.M
bb=Fn37838(m,W)
a=m.M
if ba!=bb{x=j
y=k
goto e
}
goto X
C:Y=b+1
l=aI
Z=3
n=aJ
Y:aa=int32(*_u8(a,uint32(l)))
if aa==0{z=l
A=n
goto d
}
if Z==0{z=l
A=n
goto d
}
if n!=aa{goto Z
}
aa:ab=1
aK=l+ab
aL=int32(*_u8(a,uint32(Y)))
if aL!=0{Y=Y+ab
l=aK
Z=Z-ab
n=aL
goto Y
}
aM=aK
goto D
Z:bf=Fn37838(m,n)
a=m.M
bg=Fn37838(m,aa)
a=m.M
if bf!=bg{z=l
A=n
goto d
}
goto aa
A:aP=1
ac=b+aP
o=aN
ad=aP
p=aO
ab:ae=int32(*_u8(a,uint32(o)))
if ae==0{B=o
C=p
goto c
}
if ad==0{B=o
C=p
goto c
}
if p!=ae{goto ac
}
ad:af=1
aQ=o+af
aR=int32(*_u8(a,uint32(ac)))
if aR!=0{ac=ac+af
o=aQ
ad=ad-af
p=aR
goto ab
}
aS=aQ
goto B
ac:bk=Fn37838(m,p)
a=m.M
bl=Fn37838(m,ae)
a=m.M
if bk!=bl{B=o
C=p
goto c
}
goto ad
v:Fn13803(m,l0)
a=m.M
bq=m.ExcPending
if bq==0{*_i32(a,uint32(l0)+8)=1
return-1
}
i:return 0
w: *_i32(a,uint32(l0)+8)=1
return 0
}
func Fn2590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var q,b,g,r,h,s,i,t,j,u,v,w,x,y,k,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,S,T,U,d,V,W,l,e,X,n,c,Y,Z,o,aa int32
var ab,ac,ad,p,ae,f int32
q=m.G0
b=q-16
m.G0=b
g=Fn2648(m,l0)
a=m.M
r=m.ExcPending
if r!=0{goto b
}
if g== -1{goto a
}
*_u8(a,uint32(b)+11)=uint8(g)
h=Fn2648(m,l0)
a=m.M
s=m.ExcPending
if s!=0{goto b
}
if h== -1{goto a
}
*_u8(a,uint32(b)+12)=uint8(h)
i=Fn2648(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
if i== -1{goto a
}
*_u8(a,uint32(b)+13)=uint8(i)
j=Fn2648(m,l0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
if j== -1{goto a
}
*_u8(a,uint32(b)+14)=uint8(j)
v= *_i32(a,uint32(b)+11)
if v!=3302503{goto a
}
w=Fn2650(m,l4,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w!=1{goto a
}
y= *_i32(a,uint32(l4))
k=1
if uint32(k)<uint32(y-k){goto a
}
z=Fn2650(m,l1,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==0{goto a
}
B=Fn2650(m,l2,l0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{goto a
}
D=Fn2650(m,l3,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D!=1{goto a
}
F= *_i32(a,uint32(l3))
if uint32(F-4097)<4294963263{goto a
}
G=Fn2650(m,l5,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if G!=1{goto a
}
I= *_i32(a,uint32(l5))
if 3<uint32(I-1){goto a
}
J=Fn2650(m,l6,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if J!=1{goto a
}
L=Fn2650(m,l7,l0)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if L!=1{goto a
}
O= *_i32(a,uint32(l5))
switch O-2{case 0,2:goto f
default:f=1
}
d:m.G0=b+16
return f
e: *_i32(a,uint32(l8))=e
f=1
goto d
a:f=0
goto d
b:return 0
f:P= *_i32(a,uint32(l6))
Q= *_i32(a,uint32(l7))
R=Fn2686(m,P,Q)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if R!=0{goto a
}
T= *_i32(a,uint32(l7))
U= *_i32(a,uint32(l6))
d=T*U
V=Fn2686(m,8,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if V!=0{goto a
}
l=d<<3
if l<=0{goto a
}
e=Fn11475(m,l,1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if e==0{f=0
goto d
}
if d<=0{goto e
}
n=d
c=e
g:Y=Fn2652(m,c,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if Y!=1{goto c
}
o=c+4
aa=Fn2652(m,o,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
if aa!=1{goto c
}
ac= *_i32(a,uint32(c))
if ac<0{goto c
}
ad= *_i32(a,uint32(o))
if 2147483646<uint32(ad){goto c
}
p=n-1
if p!=0{n=p
c=c+8
goto g
}
goto e
h:Fn11415(m,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto a
c:goto h
}
func Fn2788(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,al,b,u,v,am,i,w,x,an,ao,ap,p,aq,y,ar int32
var as,z,A,B,C,D,E,F,at,au,e,av,aw,f,ax,q int32
var ay,G,j,r,az,H,aA,aB,I,k,J,aC,g,h,K,aD int32
var s,L,N,aE,O,aF,P,Q,R,l,S,n,T,U,V,W int32
var X,Y,c,d,Z,aa,ab,ac,ad,ae,af,ag,aG,ah,aH,aI int32
var aJ int32
var ai,aK,aj,aL,t,ak,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int64
var aW,aX int64
_=aH
o=0
ai=0
al=m.G0
b=al-32
m.G0=b
*_i32(a,uint32(b)+28)=o
*_i64(a,uint32(b)+16)=ai
*_i64(a,uint32(b)+8)=ai
u= *_i32(a,uint32(l0)+28)
if uint32(u-3)<=4294967293{goto h
}
i=l0+48
w=int32(*_u8(a,uint32(l0)+56))
if w!=6{goto i
}
ap= *_i32(a,uint32(i))
*_i32(a,uint32(b)+28)=ap
e:if u==1{goto c
}
p=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==4{goto j
}
y=2
ar=Fn11526(m,p,b+8,y)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{goto k
}
z=p
A=y
B=0
l:C=9
D=B
E=z
F=A
m:Fn11503(m,C,F,0,D,E)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b+32
return
c:e= *(*int32)(unsafe.Add(a,_consts[13]))
av= *_i32(a,uint32(e)+24)
aw= *_i32(a,uint32(e)+16)
f=Fn11462(m,(av-int32(uint32(aw^-1)>>30)&1)<<4- -64)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ak=0
*_i64(a,uint32(f)+8)=ak
*_i64(a,uint32(f))=ak
q=f+16
Fn13598(m,q,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
G=0
*_i32(a,uint32(q)+24)=G
j= *_i32(a,uint32(e)+24)
if j==G{goto d
}
r=f+48
az=int32(*_u8(a,uint32(e)+19))
if az&2==0{goto f
}
H= *_i32(a,uint32(e)+216)
if H==0{goto f
}
aA= *(*int32)(unsafe.Add(a,_consts[14]))
aB= *_i32(a,uint32(aA+H))
I=aB
n:k= *_i32(a,uint32(I))
J=k+j<<4
aC=int32(*_u8(a,uint32(e)))
if aC!=1{goto o
}
R=j&3
if R!=0{goto p
}
X=r
Y=k
q:if uint32((j-1)&268435455)<3{goto d
}
c=X
d=Y
r:aO= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aO
aP= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aP
Z=24
aQ= *_i64(a,uint32(d+Z))
*_i64(a,uint32(c+Z))=aQ
aa=16
aR= *_i64(a,uint32(d+aa))
*_i64(a,uint32(c+aa))=aR
ab=40
aS= *_i64(a,uint32(d+ab))
*_i64(a,uint32(c+ab))=aS
ac=32
aT= *_i64(a,uint32(d+ac))
*_i64(a,uint32(c+ac))=aT
ad=48
aU= *_i64(a,uint32(d+ad))
*_i64(a,uint32(c+ad))=aU
ae=56
aV= *_i64(a,uint32(d+ae))
*_i64(a,uint32(c+ae))=aV
af= -64
ag=d-af
if ag!=J{c=c-af
d=ag
goto r
}
d:Fn14160(m,f)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=q
ah= *_i32(a,uint32(b)+28)
if ah!=0{goto s
}
aX= *_i64(a,uint32(b)+16)
Fn14161(m,f,aX)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
g:if t==0{goto c
}
if uint64(t-2)<61{goto c
}
*_i32(a,uint32(b))=62
Fn11511(m,2,9101520,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
k:aL= *_i64(a,uint32(b)+8)
t=aL
goto g
h:v=1
Fn11502(m,v,2)
a=m.M
am=m.ExcPending
if am==0{C=v
D=0
E=o
F=o
goto m
}
a:return
i:if w==4{goto t
}
x=1
an=Fn11533(m,i,b+28,b+16,x)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto e
}
z=i
A=x
B=28
goto l
t: *_i32(a,uint32(b)+28)=0
aK= *_i64(a,uint32(i))
*_i64(a,uint32(b)+16)=aK
goto e
j:aj= *_i64(a,uint32(p))
*_i64(a,uint32(b)+8)=aj
t=aj
goto g
f:I=e+32
goto n
o:g=r
h=k
u:K=4
aD= *_i32(a,uint32(h+K))
s= *_i32(a,uint32(h))
L=8
N= *_i32(a,uint32(h+L))
*_i32(a,uint32(g+L))=N
*_i32(a,uint32(g+K))=aD
*_i32(a,uint32(g))=s
if N&65280!=0{goto v
}
w:O=12
aF= *_i32(a,uint32(h+O))
*_i32(a,uint32(g+O))=aF
P=16
Q=h+P
if Q!=J{g=g+P
h=Q
goto u
}
goto d
v:aE= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aE+1
goto w
p:l=r
S=R
n=k
x:aM= *_i64(a,uint32(n)+8)
*_i64(a,uint32(l)+8)=aM
aN= *_i64(a,uint32(n))
*_i64(a,uint32(l))=aN
T=16
U=l+T
V=n+T
W=S-1
if W!=0{l=U
S=W
n=V
goto x
}
X=U
Y=V
goto q
s:aW= *_i64(a,uint32(b)+8)
aH=Fn2789(m,f,ah,aW,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
goto b
}
func Fn3575(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var f,v,e,d,w,l,n,x,i,y,o,p,j,g,z,q int32
var b,A,B int32
var h,r,s,t,u,c,k int64
if l1==0{k=l2
goto b
}
f= *_i32(a,uint32(l1)+16)
if f<0{goto e
}
e=int32(*_i8(a,uint32(l1)+20))
h=base.I64_extend_i32_u(e)&255
d=1
if 0<=e{c=h
b=d
goto a
}
if f==1{goto f
}
if 4294967264<=uint32(e){goto g
}
if uint32(e)<4294967234{goto h
}
g=d
u=h&31
i:z=int32(*_u8(a,uint32(l1+20+g)))
q=z^ -128
if 63<uint32(q&255){goto j
}
c=base.I64_extend_i32_u(q)&255|u<<6
b=g+1
a:if b==f{k=c
goto b
}
*(*int32)(unsafe.Add(a,_consts[15]))=1
Fn3097(m,0,9466733)
a=m.M
A=m.ExcPending
if A!=0{goto c
}
return-1
k: *_u32(a,uint32(l0))=uint32(k)
return 0
d: *(*int32)(unsafe.Add(a,_consts[15]))=1
Fn3097(m,0,8960947)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
return-1
b:if uint64(k)<1114112{goto k
}
goto d
e: *(*int32)(unsafe.Add(a,_consts[15]))=1
Fn3097(m,0,9467014)
a=m.M
v=m.ExcPending
if v==0{return-1
}
c:return 0
f:c= -1
b=d
goto a
g:if uint32(e)<=4294967279{goto l
}
if 4294967284<uint32(e){goto m
}
n=int32(*_u8(a,uint32(l1)+21))
x=int32(*_i8(a,uint32(int32(uint32(n)>>4))+uint32(_consts[16])))
s=h-240
if int32(uint32(x)>>(uint(base.I32_wrap_i64(s))%32))&1==0{goto n
}
i=2
if f==i{goto o
}
y=int32(*_u8(a,uint32(l1)+22))
o=y^ -128
if 63<uint32(o&255){goto p
}
t=base.I64_extend_i32_u(n&63)|s<<6
p=o
j=3
q:if j==f{goto d
}
g=j
u=base.I64_extend_i32_u(p)&255|t<<6
goto i
l:r=h&15
w=int32(*_u8(a,uint32(base.I32_wrap_i64(r))+uint32(_consts[17])))
l=int32(*_u8(a,uint32(l1)+21))
if int32(uint32(w)>>(uint(int32(uint32(l)>>5))%32))&1!=0{t=r
p=l&63
j=2
goto q
}
c= -1
b=d
goto a
m:c= -1
b=d
goto a
n:c= -1
b=d
goto a
o:c= -1
b=i
goto a
p:c= -1
b=i
goto a
h:c= -1
b=d
goto a
j:c= -1
b=g
goto a
}
func Fn3688(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,g,h,r,s,t int64
var H,b,I,J,K,L,N,O,P,e,Q,u,R,S,T,U int32
var V,W,i,X,v,Y,c,Z,aa,d,ab,j,w,x,ac,f int32
var ad,ae,af,k,y,ag,ah,ai,l,z,A,n,aj,o,B,p int32
var C,D,E,ak,al,am,an,ao,ap,aq,ar,as,F,at,G,au int32
var av int32
_=am
q=0
H=m.G0
b=H-48
m.G0=b
I= *_i32(a,uint32(l0)+28)
J= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+4)=J
K= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+12)=K
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+8)=b+40
L=Fn11538(m,I,9241041,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto b
}
O= *_i32(a,uint32(b)+44)
P= *_i32(a,uint32(O))
e=P-24
Q= *_i32(a,uint32(e))
if Q==0{goto d
}
S= *_i32(a,uint32(b)+40)
T= *_i32(a,uint32(S))
U=Fn13254(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=U
W= *_i32(a,uint32(e))
i=T-24
X= *_i32(a,uint32(i))
v=Fn35959(m,W,X,b+36)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if v!=0{goto e
}
t=q
f:G= *_i32(a,uint32(b)+36)
if G!=0{goto g
}
c:Fn11550(m,l1,8478461,5,t)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:m.G0=b+48
return
a:return
d:u=0
Fn13876(m,u,9048938,u)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
e:c=v
g=q
h:Z= *_i32(a,uint32(e))
aa= *_i32(a,uint32(i))
d=Fn35961(m,Z,aa,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if d==0{goto i
}
j=d
w= -1
j:x=w+1
ac= *_i32(a,uint32(j))
if ac!=0{j=j+4
w=x
goto j
}
f=x
k:ad=Fn13254(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+24)=775
*_i32(a,uint32(b)+16)=ad
Fn11550(m,b+16,8478461,5,base.I64_extend_i32_s(f))
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if 0<f{goto l
}
m:if d!=0{goto n
}
o:ak= *_i32(a,uint32(l1))
al=Fn37997(m,c)
a=m.M
am=Fn13293(m,ak,c,al,b+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn11563(m,l1,g,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn35945(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
s=g+1
aq= *_i32(a,uint32(e))
ar= *_i32(a,uint32(i))
as= *_i32(a,uint32(b)+36)
F=Fn35960(m,aq,ar,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if F!=0{c=F
g=s
goto h
}
t=s
goto f
i:f=0
goto k
l:k=d
h=0
p:y= *_i32(a,uint32(k))
ag= *_i32(a,uint32(y)+4)
ah= *_i32(a,uint32(y))
Fn11564(m,b+16,h,ag,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
r=h+1
if base.I64_extend_i32_u(f)!=r{k=k+4
h=r
goto p
}
goto m
n:l=d-8
z=0
q:A=l+4
n=z+1
aj= *_i32(a,uint32(l+8))
if aj!=0{l=A
z=n
goto q
}
if n!=1{goto r
}
s:Fn38023(m,d)
a=m.M
goto o
r:o=A
B=n
t:p= *_i32(a,uint32(o))
if p!=0{goto u
}
v:D=1
E=B-D
if D<E{o=o-4
B=E
goto t
}
goto s
u:C= *_i32(a,uint32(p)+4)
if C!=0{goto w
}
x:Fn38023(m,p)
a=m.M
goto v
w:Fn38023(m,C)
a=m.M
goto x
g:Fn36070(m,G,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto c
goto c
}
func Fn3717(m*base.Module,l0 int32,l1 int32){a:=m.M
var q,b,r,s,t,u,v,w,x,f,j,y,z,A,c,k int32
var B,C,D,E,l,n,e,F,o,G,H,I,g,J,K,L int32
var h,i,N,d,p,O int32
_=K
q=m.G0
b=q-32
m.G0=b
r= *_i32(a,uint32(l0)+28)
s= *(*int32)(unsafe.Add(a,_consts[18]))
*_i32(a,uint32(b)+4)=s
t= *(*int32)(unsafe.Add(a,_consts[20]))
*_i32(a,uint32(b)+12)=t
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
u=Fn11538(m,r,9241041,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto b
}
w= *_i32(a,uint32(b)+28)
x= *_i32(a,uint32(w))
f= *_i32(a,uint32(x-24))
if f==0{goto d
}
z= *_i32(a,uint32(b)+24)
A= *_i32(a,uint32(z))
c= *_i32(a,uint32(A-8))
if c==0{goto e
}
if f!=0{goto f
}
Fn37790(m,9260851,9123493,32,8989141)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+32
return
a:return
d:j=0
Fn13876(m,j,9048938,j)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
goto b
e:k=0
Fn13876(m,k,9048812,k)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto b
c:if g==0{goto g
}
J= *(*int32)(unsafe.Add(a,_consts[19]))
K=Fn11547(m,l1,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h= *_i32(a,uint32(b)+24)
i= *_i32(a,uint32(h))
N= *_i32(a,uint32(h)+4)
d= *_i32(a,uint32(l1))
p= *_i32(a,uint32(h)+8)
*_i32(a,uint32(d-8))=p
*_i32(a,uint32(d-12))=N
*_i32(a,uint32(d-16))=i
if p&65280!=0{goto h
}
i: *_i32(a,uint32(d-24))=g
*_i32(a,uint32(d-20))=0
goto b
j:Fn37790(m,9260606,9123493,34,8989141)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:Fn37790(m,9560263,9123493,33,8989141)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:C= *_i32(a,uint32(f))
D=int32(*_u16(a,uint32(C)+48))
if D!=2{goto k
}
if c==0{goto j
}
E= *_i32(a,uint32(c)+4)
if E!=115{goto l
}
o=c
m:g=o
goto c
l:l=c
n:n=0
e= *_i32(a,uint32(l)+12)
if e==n{g=n
goto c
}
F= *_i32(a,uint32(e)+4)
if F!=115{l=e
goto n
}
o=e
goto m
g: *_i32(a,uint32(l1)+8)=2
goto b
h:O= *_i32(a,uint32(i))
*_i32(a,uint32(i))=O+1
goto i
}
func Fn3911(m*base.Module,l0 int32)int32{a:=m.M
var t,u,v,i,w,x,b,y,z,d,j,e,A,B,h,C int32
var k,D,l,E,F,n,o,G,c,H,I,g,J,p,K,q int32
var L,N,r,O,s,f,P int32
t=m.G0
u=m.G4
if t-u<65536{goto d
}
v=m.G0
m.G0=v-32
i= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(l0)+28)
x= *_i32(a,uint32(l0))
b=Fn3761(m,x)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
if b==0{goto e
}
z= *_i32(a,uint32(l0)+12)
if z==0{goto f
}
g:d= *_i32(a,uint32(l0)+16)
if d!=0{goto h
}
i: *_i32(a,uint32(l0)+16)=b
c=w
j: *_i32(a,uint32(b))=c
if uint32(i)<=uint32(c){goto k
}
H=int32(*_u8(a,uint32(c)))
I= *_i32(a,uint32(H<<2)+uint32(_consts[21]))
g=m.T0[I].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b,c,i)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if g==0{goto l
}
p= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+60)=p
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=g
q=g-K
*_i32(a,uint32(b)+4)=q
*_i32(a,uint32(l0)+44)=q+p
L= *_i32(a,uint32(b)+56)
if L==9{goto m
}
c:f=b
a:P=m.G0
m.G0=P+32
return f
d:base.Wasm_trap_unreachable()
for{}
b:return 0
e: *_i32(a,uint32(l0)+52)=2
f=0
goto a
f: *_i32(a,uint32(l0)+12)=b
goto g
h:j= *_i32(a,uint32(d)+56)
if 10<=uint32(j-1){goto n
}
e=d
o:A= *_i32(a,uint32(l0)+8)
B= *_i32(a,uint32(e)+16)
h=Fn3779(m,A,B+1)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if h==0{goto p
}
D= *_i32(a,uint32(e)+16)
l=D+1
if l!=0{goto q
}
r:F=1
*_u8(a,uint32(d)+64)=uint8(F)
*_i32(a,uint32(e)+12)=h
n=0
s:o=n
t:if o!=0{goto u
}
G= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(G)+68)=b
goto i
n:if j!=11{n=0
goto s
}
e=d+32
goto o
p:k=2
*_i32(a,uint32(l0)+52)=k
o=k
goto t
q:E= *_i32(a,uint32(e)+12)
base.MemoryCopy(m,h,E,l)
goto r
u:f=0
goto a
k: *_i32(a,uint32(b)+56)=27
r= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+60)=r
O= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=c
s=c-O
*_i32(a,uint32(b)+4)=s
*_i32(a,uint32(l0)+44)=s+r
f=b
goto a
l:f=0
goto a
m:N=int32(*_u8(a,uint32(l0)+56))
if N!=1{c=g
goto j
}
goto c
goto c
}
func Fn4415(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,J,K,L,b,n,o,N,i,O,P,p,q,Q,c,j int32
var r,s,t,R,u,v,w,x,y,z,A,S,T,f,g,U int32
var V,B,W,X,Y,Z,k,C,D,l,aa,E,F,G,h,H int32
var ab,ac,ad,I,ae,e int32
d=0
J=m.G0
K=m.G4
if J-K<65536{goto g
}
L=m.G0
b=L-528
m.G0=b
n= *_i32(a,uint32(l0)+28)
if uint32(n-3)<=4294967293{goto h
}
i=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto i
}
p=1
q=Fn11520(m,i,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if q!=0{c=q
goto d
}
u=i
v=p
w=4
j:x=9
y=u
z=w
A=v
k:Fn11503(m,x,A,0,z,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e:m.G0=b+528
return
g:base.Wasm_trap_unreachable()
for{}
b:g=Fn4414(m,f,2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if g==0{goto e
}
V= *_i32(a,uint32(g)+20)
B=V&7
if B!=0{goto l
}
Y= *_i32(a,uint32(g))
if 4<uint32(Y-21){goto f
}
Z=int32(*_u8(a,uint32(c)+5))
if Z&2==0{goto f
}
k= *_i32(a,uint32(c)+16)
if k==0{goto m
}
C=c+20
D=k
l=C
n:aa=int32(*_i8(a,uint32(l)))
E=D-base.B2i32(aa< -64)
F=l+1
if uint32(F)<uint32(C+k){D=E
l=F
goto n
}
e=E
c: *_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(e)
goto e
o:T= *_i32(a,uint32(j))
f=T
goto b
h:o=1
Fn11502(m,o,2)
a=m.M
N=m.ExcPending
if N==0{x=o
y=d
z=d
A=d
goto k
}
a:return
d:if n==1{f=d
goto b
}
j=l0- -64
r=int32(*_u8(a,uint32(l0)+72))
if r==6{goto o
}
if r==1{f=d
goto b
}
s=2
t=Fn11520(m,j,s)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if t!=0{f=t
goto b
}
u=j
v=s
w=5
goto j
i:P= *_i32(a,uint32(i))
c=P
goto d
l:W= *_i32(a,uint32(c)+16)
X=base.I32_div_u_s(W,B)
e=X
goto c
f: *_i32(a,uint32(b)+12)=c+20
G= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+8)=G
h=0
*_i32(a,uint32(b)+4)=h
if G==h{e=h
goto c
}
H=h
p:ab= *_i32(a,uint32(g)+32)
ac=m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+12,b+8,b+16,128,b+4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
I=ac+H
ae= *_i32(a,uint32(b)+8)
if ae!=0{H=I
goto p
}
e=I
goto c
m:e=0
goto c
}
func Fn4886(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,n,b,i,j,o,p,q,r,s,e,t,u,v,w,x int32
var f,y,z,A,c,B,C,k,D,l,E,F,G,g int32
var d,H int64
h=0
n=m.G0
b=n-24672
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[22]))=h
if l2==h{goto g
}
i=0
*_i32(a,uint32(b)+uint32(_consts[23]))=i
d=0
*_i64(a,uint32(b)+uint32(_consts[24]))=d
*_i64(a,uint32(b)+40)=d
*_i32(a,uint32(b)+32)=i
j=b+8240
*_i64(a,uint32(b)+uint32(_consts[25]))=d
*_i64(a,uint32(b)+uint32(_consts[26]))=d
*_i32(a,uint32(b)+28)=l1+l2
*_i32(a,uint32(b)+24)=l0
*_i32(a,uint32(b)+uint32(_consts[27]))=0
o=Fn4884(m,b+24,l1,l2,b+24668)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
switch o+2{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
default:}
A=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if A!=1{goto b
}
c=8496436
c: *_i32(a,uint32(b))=8872560
Fn13870(m,2,c,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:C=int32(*_u8(a,uint32(l0)+9))
if C==0{goto d
}
k= *_i32(a,uint32(l0))
D= *_i32(a,uint32(k))
l=D-1
*_i32(a,uint32(k))=l
if l!=0{goto d
}
E= *_i32(a,uint32(l0))
Fn13802(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d:Fn4899(m,j,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+8)=2
l:g= -1
e:m.G0=b+24672
return g
g: *_i32(a,uint32(l0)+8)=1
goto l
k:e=0
Fn4899(m,j,e)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+uint32(_consts[22]))
if uint32(l2)<=uint32(u){goto f
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if v&1==0{goto f
}
*_i32(a,uint32(b)+16)=8872560
Fn13870(m,2,8583597,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
f:x=int32(*_u8(a,uint32(l0)+8))
if x!=10{g=e
goto e
}
f= *_i32(a,uint32(l0))
y= *_i32(a,uint32(f)+8)
H= *_i64(a,uint32(f)+12)
*_i64(a,uint32(l0)+4)=H
*_i32(a,uint32(l0))=y
Fn11458(m,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
g=e
goto e
j:s=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if s==0{goto b
}
c=8842589
goto c
i:r=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if r==0{goto b
}
c=8648249
goto c
h:q=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if q==0{goto b
}
c=8644551
goto c
a:return 0
}
func Fn5509(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,c,b,t,u,v,w,i,x,y,z,j,A,B,C,D int32
var f,E,g,F,d,G,H,I,k,J,K,L,l,N,O,P int32
var n,Q,o,R,h,S,T,p,U,V,e,W,X,Y,q,Z int32
var r,aa,ab,ac,ad,ae int32
_,_=y,ab
s=m.G0
c=s-256
m.G0=c
b= *_i32(a,uint32(l0))
t=int32(*_u8(a,uint32(l0)+59))
if t!=1{goto b
}
u= *_i32(a,uint32(b)+64)
if u!=l0{goto b
}
v= *_i32(a,uint32(l0)+4)
if v==0{goto b
}
if uint32(l1)<4{goto b
}
w= *_i32(a,uint32(b))
i=Fn36588(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn36589(m,i,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn38023(m,i)
a=m.M
b:j= *_i32(a,uint32(l0)+4)
if j!=0{goto j
}
k:B=int32(*_u8(a,uint32(l0)+59))
if B!=1{goto e
}
C= *_i32(a,uint32(b)+64)
if C!=l0{goto e
}
D= *_i32(a,uint32(b))
f=Fn36648(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+4)=f
if f==0{goto c
}
g=f
l:if g==0{goto m
}
F= *_i32(a,uint32(g)+28)
d=F
n:G= *_i32(a,uint32(l0)+4)
Fn36628(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
switch d-3{case 0:goto f
case 1,5:goto o
default:}
g:R= *_i32(a,uint32(b))
h=Fn36648(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l0)+4)=h
if h!=0{g=h
goto l
}
c:T=0
*_u8(a,uint32(l0)+59)=uint8(T)
e:p= *_i32(a,uint32(l0)+16)
if p==0{goto d
}
if l1&2==0{goto d
}
U=int32(*_u8(a,uint32(l0)+56))
if U&1==0{goto d
}
V= *_i32(a,uint32(b))
e=Fn36656(m,V,p)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if e!=0{goto p
}
q:ae=0
*_u8(a,uint32(l0)+56)=uint8(ae)
d:m.G0=c+256
return
a:return
j:Fn36628(m,j)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
goto k
m:d=7
goto n
f:L= *_i32(a,uint32(b))
l=Fn36660(m,L,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<l{goto h
}
o=l
r:if o< -1{goto c
}
goto g
o:I= *_i32(a,uint32(b))
if d==4{goto s
}
k=0
t:J=Fn36651(m,I,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J<0{goto c
}
if d!=8{goto g
}
goto f
s:k=9242423
goto t
h:O= *_i32(a,uint32(c))
Fn38023(m,O)
a=m.M
P= *_i32(a,uint32(b))
n=Fn36660(m,P,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if 0<n{goto h
}
o=n
goto r
p:X= *_i32(a,uint32(b)+40)
if X==0{goto i
}
if e==0{goto u
}
Y= *_i32(a,uint32(e)+28)
q=Y
v:if q!=1{goto i
}
Z= *_i32(a,uint32(b)+40)
r= *_i32(a,uint32(l0)+16)
aa=Fn37997(m,r)
a=m.M
ab=Fn13311(m,Z,r,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
i:Fn36628(m,e)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto q
u:q=7
goto v
}
func Fn5596(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,D,b,E,F,G,H,l,I,n,J,o,h,K,L,p int32
var q,N,r,s,t,u,O,P,Q,v,w,R,i,S,x,y int32
var T,U,j,z,f,A,g,V,W,X,c,d,e,Y,B,Z int32
var C,aa int32
k=0
D=m.G0
b=D-32
m.G0=b
*_i32(a,uint32(b)+28)=k
E= *_i32(a,uint32(l0)+28)
F= *(*int32)(unsafe.Add(a,_consts[29]))
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b))=b+28
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+12)=b+20
G=Fn11534(m,E,8603560,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G== -1{goto f
}
P= *_i32(a,uint32(b)+28)
Q= *_i32(a,uint32(P))
v= *_i32(a,uint32(Q-16))
if v!=0{j=v
goto d
}
w=0
Fn13876(m,w,9048978,w)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:m.G0=b+32
return
g: *_i32(a,uint32(l1)+8)=2
goto b
h:C=0
Fn13876(m,C,8505735,C)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
d:z= *_i32(a,uint32(b)+24)
f=0
if j==f{c=f
goto c
}
if z==0{c=f
goto c
}
A=j+740
i:g= *_i32(a,uint32(A))
if g==0{c=f
goto c
}
V= *_i32(a,uint32(g)+4)
W=Fn37990(m,V,z)
a=m.M
if W!=0{A=g
goto i
}
X= *_i32(a,uint32(g)+8)
c=X
c: *_i32(a,uint32(b)+24)=c
if c==0{goto g
}
d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
B=e+20
if d!=0{goto j
}
k: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
Z=0
*_u8(a,uint32(d+B))=uint8(Z)
goto b
e: *_i32(a,uint32(b)+24)=i+20
S= *_i32(a,uint32(i)+16)
*_i32(a,uint32(b)+20)=S
x= *(*int32)(unsafe.Add(a,_consts[30]))
y=0
Fn10898(m,y,8192,9042920,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if x==0{goto h
}
U= *_i32(a,uint32(x-16))
j=U
goto d
a:return
f:l=1
I= *_i32(a,uint32(l0)+28)
if I!=l{goto l
}
h=l0+48
K=int32(*_u8(a,uint32(l0)+56))
if K==6{goto m
}
p=1
q=Fn11520(m,h,p)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if q!=0{i=q
goto e
}
r=h
s=9
t=p
u=4
n:Fn11503(m,s,t,0,u,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
l:n=1
Fn11502(m,n,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
o=0
r=o
s=l
t=k
u=o
goto n
m:L= *_i32(a,uint32(h))
i=L
goto e
j:base.MemoryCopy(m,B,c,d)
goto k
}
func Fn5775(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,c,b,o,p,q,h,r,s,d,e,t,u,v,w,x int32
var y,z,A,B,C,D,i,j,k,E,F,G,H,I,J,K int32
var l,L,N,O,P,Q,R,S,T,U,V,W,X int32
var f,Y,n int64
_,_,_,_,_,_=u,z,J,N,S,W
g=0
c=m.G0
b=c+ -64
m.G0=b
*_i32(a,uint32(b)+48)=g
*_i32(a,uint32(b)+44)=g
o= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=c+ -8
*_i32(a,uint32(b)+36)=c+ -16
*_i32(a,uint32(b)+40)=c+ -20
p=Fn11538(m,o,9599881,c+-32)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p!=0{goto b
}
h= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(h)+20)
s= *_i32(a,uint32(r))
d=h-s
e= *_i32(a,uint32(d))
if e==0{goto e
}
w=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if w!=1{goto c
}
x=int32(*_u8(a,uint32(e)+268))
if x&128!=0{goto c
}
y= *(*int32)(unsafe.Add(a,_consts[33]))
z=Fn11991(m,y,0,8407890,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b- -64
return
a:return
e:t= *(*int32)(unsafe.Add(a,_consts[31]))
u=Fn11991(m,t,0,8520894,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto b
c:f= *_i64(a,uint32(b)+56)
if 18<uint64(f){goto d
}
if int64(1)<<(uint(f)%64)&458782==0{goto d
}
B=int32(*_u8(a,uint32(e)+269))
if B&1!=0{goto f
}
j=e
n=f
g: *_u32(a,uint32(j)+228)=uint32(n)
k= *_i32(a,uint32(d))
E=int32(*_u16(a,uint32(k)+268))
F=E|2
*_u16(a,uint32(k)+268)=uint16(F)
G= *_i32(a,uint32(b)+48)
*(*int32)(unsafe.Add(a,_consts[34]))=G
H= *_i32(a,uint32(b)+44)
*(*int32)(unsafe.Add(a,_consts[35]))=H
I= *_i32(a,uint32(d))
J=Fn5833(m,I,c+-12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l= *_i32(a,uint32(b)+52)
if l==0{goto b
}
*_i32(a,uint32(b))=l
L= *(*int32)(unsafe.Add(a,_consts[36]))
N=Fn11991(m,L,0,8635152,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+52)
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
h:U= *_i32(a,uint32(i))
*_i32(a,uint32(b)+16)=U
V= *(*int32)(unsafe.Add(a,_consts[36]))
W=Fn11991(m,V,0,8889906,c+-48)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
d:R= *(*int32)(unsafe.Add(a,_consts[33]))
S=Fn11991(m,R,0,9069711,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:C=Fn5895(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i= *_i32(a,uint32(d))
if C== -1{goto h
}
Y= *_i64(a,uint32(b)+56)
j=i
n=Y
goto g
}
func Fn5814(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,b,G,H,p,I,J,c,e,K,L,N,O,P,Q,R int32
var S,T,U,V,W,X,q,Y,Z,r,h,aa,ab,ac,ad,ae int32
var af,ag,ah,ai,aj,s,ak,d,i,al,t,j,u,f,g,v int32
var am,an,w,k,x,l,n,y,z,ao,A,ap,B,aq,ar,C int32
var as,at,au,av,aw,ax,D,ay,az,aA,aB,aC int32
var E,aD,aE,o,aF int64
_,_,_,_,_,_,_=L,S,W,ah,aw,az,aD
F=m.G0
b=F-32
m.G0=b
G= *_i32(a,uint32(l0)+28)
if G!=0{goto g
}
p= *_i32(a,uint32(l0)+16)
I= *_i32(a,uint32(p)+20)
J= *_i32(a,uint32(I))
c=p-J
e= *_i32(a,uint32(c))
if e==0{goto h
}
O=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if O!=1{goto d
}
P= *_i32(a,uint32(e)+104)
Q=int32(*_u8(a,uint32(P)+268))
if Q&128!=0{goto d
}
R= *(*int32)(unsafe.Add(a,_consts[31]))
S=Fn11991(m,R,0,8407218,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
b:m.G0=b+32
return
g:Fn11501(m)
a=m.M
H=m.ExcPending
if H==0{goto b
}
a:return
h:K= *(*int32)(unsafe.Add(a,_consts[31]))
L=Fn11991(m,K,0,8521345,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
d:U=int32(*_u16(a,uint32(e)+122))
if U&32!=0{goto i
}
q=e+24
Y=int32(*_u8(a,uint32(q)+8))
if Y!=0{goto j
}
Z= *_i32(a,uint32(q)+16)
r=base.B2i32(Z!=0)
k:if r!=0{goto l
}
*_i32(a,uint32(l1)+8)=3
goto b
i:V= *(*int32)(unsafe.Add(a,_consts[31]))
W=Fn11991(m,V,0,9142619,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
j:r=1
goto k
l:h= *_i32(a,uint32(c))
aa=int32(*_u8(a,uint32(h)+123))
if aa&1!=0{goto m
}
z=h
n:Fn5827(m,z+24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
A= *_i32(a,uint32(c))
ap=int32(*_u16(a,uint32(A)+122))
B=2
aq=ap|B
*_u16(a,uint32(A)+122)=uint16(aq)
ar= *_i32(a,uint32(c))
C= *_i32(a,uint32(ar)+104)
as=int32(*_u16(a,uint32(C)+268))
at=as|B
*_u16(a,uint32(C)+268)=uint16(at)
au= *_i32(a,uint32(c))
av= *_i32(a,uint32(au)+104)
aw=Fn5833(m,av,b+28)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
D= *_i32(a,uint32(b)+28)
if D!=0{goto o
}
*_i32(a,uint32(l1)+8)=3
goto b
m:ab= *_i32(a,uint32(h)+104)
*_i32(a,uint32(b)+28)=ab
ac=Fn5895(m,b+28)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac== -1{goto p
}
aj= *_i32(a,uint32(b)+28)
s=aj+40
ak= *_i32(a,uint32(c))
d= *_i32(a,uint32(ak)+48)
E= *_i64(a,uint32(d)+8)
if E==0{goto q
}
o=E
r:i= *_i32(a,uint32(s)+16)
al= *_i32(a,uint32(s)+12)
t= *_i32(a,uint32(i+(al|base.I32_wrap_i64(o))<<2))
if t== -1{goto s
}
j=t+i
u= *_i32(a,uint32(j)+24)
if u==d{l=j
goto e
}
f=j
g=u
t:aF= *_i64(a,uint32(f)+16)
if aF!=o{goto c
}
if g==0{goto c
}
v= *_i32(a,uint32(g)+16)
am= *_i32(a,uint32(d)+16)
if v!=am{goto c
}
an=Fn37983(m,g+20,d+20,v)
a=m.M
if an==0{l=f
goto e
}
c:w= *_i32(a,uint32(f)+12)
if w== -1{goto u
}
k=w+i
x= *_i32(a,uint32(k)+24)
if x!=d{f=k
g=x
goto t
}
l=k
e:n=l
f:y= *_i32(a,uint32(n))
*_i32(a,uint32(c))=y
z=y
goto n
p:ae= *_i32(a,uint32(b)+28)
af= *_i32(a,uint32(ae))
*_i32(a,uint32(b)+16)=af
ag= *(*int32)(unsafe.Add(a,_consts[36]))
ah=Fn11991(m,ag,0,8889906,b+16)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
q:aD=Fn13772(m,d)
a=m.M
aE= *_i64(a,uint32(d)+8)
o=aE
goto r
s:n=0
goto f
u:n=0
goto f
o: *_i32(a,uint32(b))=D
ay= *(*int32)(unsafe.Add(a,_consts[36]))
az=Fn11991(m,ay,0,8635152,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB= *_i32(a,uint32(b)+28)
Fn11415(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
goto b
}
func Fn5903(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,c,v,w,d,x,k,y,l,z,n,A,o,p,B,q int32
var C,D,E,F,G,H,r,s,g,f,I,J,e,K,L,t int32
var N,b,h,O,P,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var i,ab,ac,j int32
_,_,_=F,V,ab
u=m.G0
c=u-16
m.G0=c
v=Fn5897(m,l0,l2,1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{j= -1
goto d
}
d= *_i32(a,uint32(l1)+108)
if d==0{goto e
}
k= *_i32(a,uint32(d)+4)
if k&64!=0{goto c
}
y= *_i32(a,uint32(d))
l=y-1
*_i32(a,uint32(d))=l
if l!=0{goto c
}
if k&128!=0{goto f
}
Fn11415(m,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
c: *_i32(a,uint32(l1)+108)=0
n=int32(*_u16(a,uint32(l1)+122))
A=n<<25>>31&48
*_u8(a,uint32(l1)+112)=uint8(A)
o=n
g: *_i64(a,uint32(l1)+64)=0
p=2
*_i32(a,uint32(l1)+88)=p
B=o|p
*_u16(a,uint32(l1)+122)=uint16(B)
q=Fn11160(m,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*_i32(a,uint32(l1)+80)=q
if q==0{goto h
}
F=Fn5888(m,l0,0,1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(l0)+108)
if H==0{b=l0
goto b
}
r=l0
s=l0
i:g=0
f=Fn5885(m,r)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if f==0{b=g
goto b
}
J= *_i32(a,uint32(f)+108)
if J==0{goto j
}
e=Fn5885(m,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if e==0{b=g
goto b
}
L= *_i32(a,uint32(e)+108)
if L==0{goto k
}
t=Fn5885(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if t!=e{r=e
s=t
goto i
}
b=g
b:if b!=0{goto l
}
h=l0
m:O=Fn5886(m,h,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l1)+80)
R= *_i32(a,uint32(h))
S=Fn11230(m,O,Q,R,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{j=0
goto d
}
U= *_i32(a,uint32(l1)+80)
V=Fn11207(m,U,3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l1)+88)=0
X= *_i32(a,uint32(l0)+104)
Y= *_i32(a,uint32(X))
Z= *_i32(a,uint32(l0)+48)
aa= *_i32(a,uint32(l1)+48)
i=20
*_i32(a,uint32(c)+4)=aa+i
*_i32(a,uint32(c))=Z+i
*_i32(a,uint32(c)+8)=Y+i
ab=Fn13850(m,l2,4096,9591304,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n:j= -1
d:m.G0=c+16
return j
a:return 0
e:x=int32(*_u16(a,uint32(l1)+122))
o=x
goto g
f:Fn38023(m,d)
a=m.M
goto c
h:D=Fn11471(m,8944369)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l2))=D
goto n
j:b=f
goto b
k:b=e
goto b
l:h=b
goto m
}
func Fn7112(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,b,t,u,v,e,o,w,x,p,y,h,z,A,B,C int32
var D,E,F,G,c,i,H,f,j,I,g,J,k,l,K,n int32
var d,L,q,N,r,O,P,Q,R,S int32
_=R
s=m.G0
b=s-16
m.G0=b
t= *_i32(a,uint32(l0)+28)
if t!=0{goto g
}
v= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(v-16))
if e==0{goto h
}
h= *_i32(a,uint32(e)+12)
z=int32(*_u8(a,uint32(h)))
if z==1{goto i
}
F= *_i32(a,uint32(e))
G= *_i32(a,uint32(h)+68)
c=G
j:i=int32(*_u8(a,uint32(c+24)))
if base.B2i32(2<=uint32(i-63))&base.B2i32(i!=164)==0{goto k
}
f:c=c+28
goto j
a:m.G0=b+16
return
g:Fn11501(m)
a=m.M
u=m.ExcPending
if u==0{goto a
}
b:return
h:o= *(*int32)(unsafe.Add(a,_consts[12]))
if o!=0{goto l
}
m:p=0
Fn13876(m,p,8521472,p)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
l:w= *_i32(a,uint32(o)+16)
x= *(*int32)(unsafe.Add(a,_consts[37]))
if w==x{goto a
}
goto m
c:Q= *(*int32)(unsafe.Add(a,_consts[37]))
R=Fn11991(m,Q,0,8881320,0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
e:if k&255!=11{d=2
goto d
}
l=3
K= *_i32(a,uint32(b))
n=int32(*_u16(a,uint32(K)+8))
if n==2{d=l
goto d
}
if n==65{d=l
goto d
}
if n==517{d=l
goto d
}
d=2
d: *_i32(a,uint32(l1)+8)=d
L=int32(*_u8(a,uint32(b)+9))
if L==0{goto a
}
q= *_i32(a,uint32(b))
N= *_i32(a,uint32(q))
r=N-1
*_i32(a,uint32(q))=r
if r!=0{goto a
}
O= *_i32(a,uint32(b))
Fn13802(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto a
i:A=int32(*_u8(a,uint32(h)+7))
if A&4!=0{goto c
}
B= *_i32(a,uint32(e)+8)
C=Fn11646(m,b,B)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if C== -1{goto c
}
E=int32(*_u8(a,uint32(b)+8))
k=E
goto e
n:if i!=64{goto c
}
f= *_i32(a,uint32(c+8))
if f==0{goto c
}
j= *_i32(a,uint32(f))
I= *_i32(a,uint32(f)+4)
g= *_i32(a,uint32(f)+8)
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=j
if g&65280==0{k=g
goto e
}
J= *_i32(a,uint32(j))
*_i32(a,uint32(j))=J+1
k=g
goto e
k:H= *_i32(a,uint32(c+4))
if H==F+1{goto n
}
goto f
goto f
}
func Fn7325(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,f,q,K,r,L,s,t,l,N,O,u,v,P,w,x int32
var y,z,Q,c,R,S,A,d,b,T,B,e,n,g,U,C int32
var h,D,i,o,p,V,W,E,F,X,j,G,H,Y,Z,aa int32
var I,ab,ac,ad,ae,k,af,ag,ah int32
_=ad
J=m.G0
f=J-16
m.G0=f
q=1
K= *_i32(a,uint32(l0)+28)
if K!=q{goto f
}
t= *_i32(a,uint32(l0)+16)
l=l0+48
N=int32(*_u8(a,uint32(l0)+56))
if N==6{goto g
}
u=1
v=Fn11520(m,l,u)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if v!=0{c=v
goto c
}
w=l
x=9
y=u
z=4
h:Fn11503(m,x,y,0,z,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=f+16
return
c:R= *_i32(a,uint32(c)+16)
S=int32(*_u8(a,uint32(c)+20))
A=base.B2i32(S==92)
d=R-A
b=Fn11462(m,(d+28)&-8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
B=c+20
e=B+A
n=0
if d==n{h=n
goto d
}
g=d
i:U=int32(*_u8(a,uint32(g+(e-1))))
if 92!=U{goto j
}
h=e+g-1
d:if h==0{goto k
}
D=b+20
i=h-B
if i!=0{goto l
}
m:X=0
*_u8(a,uint32(D+i))=uint8(X)
j=i
n:G=d-j
if G!=0{goto o
}
p:H=Fn11943(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=int32(*_u8(a,uint32(b)+4))
if Z&64!=0{goto e
}
aa= *_i32(a,uint32(b))
I=aa-1
*_i32(a,uint32(b))=I
if I!=0{goto e
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
e:if H==0{goto q
}
*_i32(a,uint32(t-8))=0
*_i32(a,uint32(t-16))=H
k= *_i32(a,uint32(l0)+16)
Fn13803(m,k+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(k)+32)=c
ag=int32(*_u8(a,uint32(c)+4))
if ag&64!=0{goto r
}
ah= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ah+1
*_i32(a,uint32(k)+40)=262
goto b
f:r=1
Fn11502(m,r,r)
a=m.M
L=m.ExcPending
if L==0{s=0
w=s
x=q
y=0
z=s
goto h
}
a:return
g:O= *_i32(a,uint32(l))
c=O
goto c
j:C=g-1
if C!=0{g=C
goto i
}
h=n
goto d
k:j=0
goto n
l:o=e
p=D
s:V=int32(*_u8(a,uint32(o)))
W=int32(*_u8(a,uint32(V)+uint32(_consts[38])))
*_u8(a,uint32(p))=uint8(W)
E=1
F=o+E
if uint32(F)<uint32(e+i){o=F
p=p+E
goto s
}
goto m
o:base.MemoryCopy(m,b+j+20,j+e,G)
goto p
q: *_i32(a,uint32(f))=c
ac= *(*int32)(unsafe.Add(a,_consts[37]))
ad=Fn11991(m,ac,0,8457266,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
r: *_i32(a,uint32(k)+40)=6
goto b
}
func Fn7340(m*base.Module,l0 int32){a:=m.M
var i,b,r,e,s,f,t,u,j,v,w,x,y,d,k,z int32
var l,A,B,C,D,g,E,F,n,G,H,h,I,J,o,K int32
var L,c,p,N,q,O,P,Q,R,S int32
i=l0-16
b= *_i32(a,uint32(i))
if b==0{goto b
}
r= *_i32(a,uint32(l0-8))
switch r-1{case 0:goto i
default:case 3:goto j
case 4:goto k
case 5:goto l
case 7:goto m
}
b: *_i32(a,uint32(i))=0
Fn13803(m,l0-32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13600(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return
m:c= *_i32(a,uint32(b)+12)
if c==0{goto c
}
p= *_i32(a,uint32(c)+4)
if p&64!=0{goto c
}
N= *_i32(a,uint32(c))
q=N-1
*_i32(a,uint32(c))=q
if q!=0{goto c
}
if p&128!=0{goto n
}
Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:P= *_i32(a,uint32(i))
Fn11415(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:h= *_i32(a,uint32(b)+4)
I=int32(*_u8(a,uint32(h)+4))
if I&64!=0{goto e
}
J= *_i32(a,uint32(h))
o=J-1
*_i32(a,uint32(h))=o
if o!=0{goto e
}
Fn11415(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e:Fn11415(m,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
i:D=int32(*_u8(a,uint32(b)+6))
if D&4==0{goto b
}
g= *_i32(a,uint32(b)+8)
E=int32(*_u8(a,uint32(g)+4))
if E&64!=0{goto f
}
F= *_i32(a,uint32(g))
n=F-1
*_i32(a,uint32(g))=n
if n!=0{goto f
}
Fn11415(m,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f:Fn13573(m,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
k:y=int32(*_u8(a,uint32(b)+7))
if y&1==0{goto d
}
d= *_i32(a,uint32(b))
k= *_i32(a,uint32(d)+4)
if k&64!=0{goto d
}
z= *_i32(a,uint32(d))
l=z-1
*_i32(a,uint32(d))=l
if l!=0{goto d
}
if k&128!=0{goto o
}
Fn11415(m,d)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
d:Fn11415(m,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
j:e= *_i32(a,uint32(b)+12)
if e==0{goto g
}
s=int32(*_u8(a,uint32(e)+6))
if s&4==0{goto g
}
f= *_i32(a,uint32(e)+8)
t=int32(*_u8(a,uint32(f)+4))
if t&64!=0{goto h
}
u= *_i32(a,uint32(f))
j=u-1
*_i32(a,uint32(f))=j
if j!=0{goto h
}
Fn11415(m,f)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
h:Fn13573(m,e)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
g:Fn11415(m,b)
a=m.M
x=m.ExcPending
if x==0{goto b
}
a:return
o:Fn38023(m,d)
a=m.M
Fn11415(m,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto b
n:Fn38023(m,c)
a=m.M
goto c
}
func Fn7377(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,b,k,l,n,o,p,q,r,s,t,u,v,w,f,d int32
var e,x,g,h,y,c,z,A,B,C,D,E,F,G,i,H int32
var I,J int64
_,_,_=q,u,D
j=m.G0
b=j-304
m.G0=b
*_i32(a,uint32(b)+44)=0
k= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
l=Fn11538(m,k,9602934,b+32)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
if l== -1{goto b
}
o= *_i32(a,uint32(b)+44)
if o==0{goto c
}
p= *(*int32)(unsafe.Add(a,_consts[40]))
if p==2{goto d
}
t=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if t!=1{goto c
}
*_i32(a,uint32(b)+16)=8827578
u=Fn11088(m,b+48,256,8485267,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn7365(m,b+48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+304
return
a:return
c:f= *(*int32)(unsafe.Add(a,_consts[39]))
d= *_i32(a,uint32(f)+16)
e=Fn11462(m,(d+28)&-8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
g=e+20
if d!=0{goto f
}
g: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
h=0
*_u8(a,uint32(d+g))=uint8(h)
y= *_i32(a,uint32(b)+44)
if y==h{goto b
}
c=Fn11438(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i32(a,uint32(c)+16)=17
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
A=0
*_u8(a,uint32(c)+37)=uint8(A)
I= *(*int64)(unsafe.Add(a,_consts[42]))
*_i64(a,uint32(c)+20)=I
J= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(c)+28)=J
B=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
*_u8(a,uint32(c)+36)=uint8(B)
C= *_i32(a,uint32(b)+44)
D=Fn13409(m,c,C,1,16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=int32(*_u8(a,uint32(c)+4))
if F&64!=0{goto b
}
G= *_i32(a,uint32(c))
i=G-1
*_i32(a,uint32(c))=i
if i!=0{goto b
}
Fn11415(m,c)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
d: *_i32(a,uint32(b))=8827578
q=Fn11088(m,b+48,256,8875609,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
Fn7367(m,2,b+48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
goto e
f:base.MemoryCopy(m,g,f+20,d)
goto g
}
func Fn7433(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,b,t,e,f,d,u,c,N,v,k,g,h,w,i,l int32
var x,y,O,z,P,A,n,B,C,o,D,E,Q,F,R,p int32
var q,G,S,T,H,U,I,V,r,W,s,J,X,Y,K,Z int32
var aa,j int32
_=V
L=m.G0
b=L-4096
m.G0=b
t= -1
e= *_i32(a,uint32(l1)+16)
f= *_i32(a,uint32(l0))
d= *_i32(a,uint32(f)+8)
if uint32(e)<=uint32(d){j=t
goto a
}
u= *_i32(a,uint32(f)+4)
c= *_i32(a,uint32(u)+16)
if uint32(c+(e+d<<1)-4086)<4294963199{j=t
goto a
}
if c!=0{goto d
}
e:N=47
*_u8(a,uint32(c+b))=uint8(N)
v=c+1
k=l1+20
if d<=0{p=c
q=v
goto c
}
if d==1{goto f
}
g=c
h=k
w=d&2147483646
g:i=g+b
l=2
x=47
*_u8(a,uint32(i+l))=uint8(x)
y=1
O=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(i+y))=uint8(O)
z=4
*_u8(a,uint32(i+z))=uint8(x)
P=int32(*_u8(a,uint32(h+y)))
*_u8(a,uint32(i+3))=uint8(P)
A=h+l
n=g+z
B=w-l
if B!=0{g=n
h=A
w=B
goto g
}
C=g+5
if d&1==0{p=n
q=C
goto c
}
o=n
D=A
E=C
h:Q=int32(*_u8(a,uint32(D)))
*_u8(a,uint32(E+b))=uint8(Q)
F=o+2
R=47
*_u8(a,uint32(b+F))=uint8(R)
p=F
q=o+3
c:G=q+b
S=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(G)+4)=uint8(S)
T= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(G))=T
H=p+b+6
if e!=0{goto i
}
j:U=0
*_u8(a,uint32(H+e))=uint8(U)
I= *_i32(a,uint32(f)+20)
if I== -1{goto b
}
V=Fn14042(m,I)
a=m.M
r= -1
*_i32(a,uint32(f)+20)=r
W=m.G0
s=W-16
m.G0=s
J=Fn14097(m,b,s+12,28254700,28254704,1)
a=m.M
if J==r{goto k
}
X= *(*int32)(unsafe.Add(a,_consts[47]))
Y=Fn37760(m,J,X)
a=m.M
K=Y
l:m.G0=s+16
if K!= -1{goto b
}
Z=Fn14106(m,b,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto m
}
if Z!=0{goto b
}
j= -1
a:m.G0=b+4096
return j
d:base.MemoryCopy(m,b,u+20,c)
goto e
f:o=c
D=k
E=v
goto h
i:base.MemoryCopy(m,H,k,e)
goto j
b:j=0
goto a
k: *(*int32)(unsafe.Add(a,_consts[48]))=44
K=r
goto l
m:return 0
}
func Fn7437(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var J,b,q,r,e,d,s,c,K,t,i,f,g,u,h,j int32
var v,w,L,x,N,y,k,z,A,B,l,C,D,O,E,P int32
var n,o,F,Q,R,G,H,S,T,I,p int32
J=m.G0
b=J-4240
m.G0=b
q= *_i32(a,uint32(l0))
base.MemoryFill(m,b,int32(0),int32(144))
r= -1
e= *_i32(a,uint32(l1)+16)
d= *_i32(a,uint32(q)+8)
if uint32(e)<=uint32(d){p=r
goto a
}
s= *_i32(a,uint32(q)+4)
c= *_i32(a,uint32(s)+16)
if uint32(c+(e+d<<1)-4086)<4294963199{p=r
goto a
}
if c!=0{goto c
}
d:K=47
*_u8(a,uint32(b+144+c))=uint8(K)
t=c+1
i=l1+20
if d<=0{n=c
o=t
goto b
}
if d==1{goto e
}
f=i
g=c
u=d&2147483646
f:h=b+144+g
j=2
v=47
*_u8(a,uint32(h+j))=uint8(v)
w=1
L=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(h+w))=uint8(L)
x=4
*_u8(a,uint32(h+x))=uint8(v)
N=int32(*_u8(a,uint32(f+w)))
*_u8(a,uint32(h+3))=uint8(N)
y=f+j
k=g+x
z=u-j
if z!=0{f=y
g=k
u=z
goto f
}
A=g+5
if d&1==0{n=k
o=A
goto b
}
B=y
l=k
C=A
g:D=b+144
O=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(D+C))=uint8(O)
E=l+2
P=47
*_u8(a,uint32(E+D))=uint8(P)
n=E
o=l+3
b:F=b+144+o
Q=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
*_u8(a,uint32(F)+4)=uint8(Q)
R= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(F))=R
G=n+b+150
if e!=0{goto h
}
i:H=0
*_u8(a,uint32(G+e))=uint8(H)
S=Fn14104(m,b+144,b)
a=m.M
T=m.ExcPending
if T!=0{goto j
}
if S!=0{goto k
}
I=H
l:p=I
a:m.G0=b+4240
return p
c:base.MemoryCopy(m,b+144,s+20,c)
goto d
e:B=i
l=c
C=t
goto g
h:base.MemoryCopy(m,G,i,e)
goto i
j:return 0
k:I= -1
goto l
}
func Fn7495(m*base.Module,l0 int32,l1 int32){a:=m.M
var aw,b,ax,ay,az,aA,aB,h,aC,aD,aE,F,aF,G,H,k int32
var aG,I,l,aH,t,J,u,aI,aJ,K,aK,f,v,aL,L,w int32
var N,n,o,O,aM,aN,P,x,Q,y,z,R,aO,aP,A,aQ int32
var S,aR,aS,e,aT,aU,g,aV,T,B,aW,U,p,C,aX,V int32
var aY,aZ,W,q,X,a0,i,j,Y,a1,D,Z,aa,a2,ab,a3 int32
var ac,ad,ae,r,af,s,ag,ah,ai,aj,ak,al,c,d,am,an int32
var ao,ap,aq,ar,as,at,a4,a5,a6,a7,au,a8 int32
var av,a9,ba,E,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl int64
_=a9
aw=m.G0
b=aw-16
m.G0=b
ax= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+8)=ax
ay= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+12
*_i32(a,uint32(b)+4)=b+8
az=Fn11538(m,ay,9603046,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az== -1{goto b
}
aB= *_i32(a,uint32(b)+12)
h=Fn442(m,aB)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if h==0{goto k
}
aE= *_i32(a,uint32(h)+32)
if aE==0{goto l
}
G= *_i32(a,uint32(h)+4)
switch G-9{case 0,4:goto m
default:t=h
J=G
}
n:if J!=1{goto e
}
u= *_i32(a,uint32(b)+8)
if u==0{goto o
}
aJ=int32(*_u8(a,uint32(u)))
if aJ==2{goto p
}
q:A=0
f:aQ= *_i32(a,uint32(b)+12)
S= *_i32(a,uint32(aQ))
aR= *_i32(a,uint32(S)+20)
aS= *_i32(a,uint32(aR))
e= *_i32(a,uint32(b)+8)
aT= *_i32(a,uint32(e)+24)
aU= *_i32(a,uint32(e)+16)
g=Fn11462(m,(aT-int32(uint32(aU^-1)>>30)&1)<<4+120)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
T=72
base.MemoryFill(m,g,int32(0),T)
*_i32(a,uint32(g)+64)=A
B=g+T
Fn13598(m,B,e)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
U=0
*_i32(a,uint32(B)+24)=U
p= *_i32(a,uint32(e)+24)
if p==U{goto c
}
C=g+104
aX=int32(*_u8(a,uint32(e)+19))
if aX&2==0{goto g
}
V= *_i32(a,uint32(e)+216)
if V==0{goto g
}
aY= *(*int32)(unsafe.Add(a,_consts[14]))
aZ= *_i32(a,uint32(aY+V))
W=aZ
r:q= *_i32(a,uint32(W))
X=q+p<<4
a0=int32(*_u8(a,uint32(e)))
if a0!=1{goto s
}
ae=p&3
if ae!=0{goto t
}
ak=C
al=q
u:if uint32((p-1)&268435455)<3{goto c
}
c=ak
d=al
v:be= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=be
bf= *_i64(a,uint32(d))
*_i64(a,uint32(c))=bf
am=24
bg= *_i64(a,uint32(d+am))
*_i64(a,uint32(c+am))=bg
an=16
bh= *_i64(a,uint32(d+an))
*_i64(a,uint32(c+an))=bh
ao=40
bi= *_i64(a,uint32(d+ao))
*_i64(a,uint32(c+ao))=bi
ap=32
bj= *_i64(a,uint32(d+ap))
*_i64(a,uint32(c+ap))=bj
aq=48
bk= *_i64(a,uint32(d+aq))
*_i64(a,uint32(c+aq))=bk
ar=56
bl= *_i64(a,uint32(d+ar))
*_i64(a,uint32(c+ar))=bl
as= -64
at=d-as
if at!=X{c=c-as
d=at
goto v
}
c:a4= *_i32(a,uint32(S-aS)+4)
*_i32(a,uint32(g)+4)=a4
a5= *_i32(a,uint32(t)+32)
Fn445(m,g,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
Fn443(m,g,t,0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=B
b:m.G0=b+16
return
a:return
k:Fn11510(m,1,8968912,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
l:F=0
Fn10898(m,F,2,8488703,F)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
e:au=0
Fn10898(m,au,2,8468014,au)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l1)+8)=1
goto b
m:if h==0{goto h
}
H= *_i32(a,uint32(h)+12)
if H==0{goto h
}
k=H
w:aG= *_i32(a,uint32(k)+4)
if aG==1{goto x
}
I= *_i32(a,uint32(k)+24)
if I!=0{k=I
goto w
}
h:l=0
y:if l==0{goto e
}
aH= *_i32(a,uint32(l)+4)
t=l
J=aH
goto n
x:l=k
goto y
o:aI= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(b)+8)=aI
A=0
goto f
p:K=u+48
aK= *(*int32)(unsafe.Add(a,_consts[50]))
f= *_i32(a,uint32(aK)+304)
av= *_i64(a,uint32(f)+8)
if av==0{goto z
}
E=av
A:v= *_i32(a,uint32(K)+16)
aL= *_i32(a,uint32(K)+12)
L= *_i32(a,uint32(v+(aL|base.I32_wrap_i64(E))<<2))
if L== -1{goto B
}
w=L+v
N= *_i32(a,uint32(w)+24)
if N==f{y=w
goto i
}
n=w
o=N
C:bb= *_i64(a,uint32(n)+16)
if bb!=E{goto d
}
if o==0{goto d
}
O= *_i32(a,uint32(o)+16)
aM= *_i32(a,uint32(f)+16)
if O!=aM{goto d
}
aN=Fn37983(m,o+20,f+20,O)
a=m.M
if aN==0{y=n
goto i
}
d:P= *_i32(a,uint32(n)+12)
if P== -1{goto D
}
x=P+v
Q= *_i32(a,uint32(x)+24)
if Q!=f{n=x
o=Q
goto C
}
y=x
i:z=y
j:R= *_i32(a,uint32(z))
aO= *_i32(a,uint32(R)+12)
aP= *(*int32)(unsafe.Add(a,_consts[49]))
if aO!=aP{A=R
goto f
}
goto q
z:a9=Fn13772(m,f)
a=m.M
ba= *_i64(a,uint32(f)+8)
E=ba
goto A
B:z=0
goto j
D:z=0
goto j
g:W=e+32
goto r
s:i=C
j=q
E:Y=4
a1= *_i32(a,uint32(j+Y))
D= *_i32(a,uint32(j))
Z=8
aa= *_i32(a,uint32(j+Z))
*_i32(a,uint32(i+Z))=aa
*_i32(a,uint32(i+Y))=a1
*_i32(a,uint32(i))=D
if aa&65280!=0{goto F
}
G:ab=12
a3= *_i32(a,uint32(j+ab))
*_i32(a,uint32(i+ab))=a3
ac=16
ad=j+ac
if ad!=X{i=i+ac
j=ad
goto E
}
goto c
F:a2= *_i32(a,uint32(D))
*_i32(a,uint32(D))=a2+1
goto G
t:r=C
af=ae
s=q
H:bc= *_i64(a,uint32(s)+8)
*_i64(a,uint32(r)+8)=bc
bd= *_i64(a,uint32(s))
*_i64(a,uint32(r))=bd
ag=16
ah=r+ag
ai=s+ag
aj=af-1
if aj!=0{r=ah
af=aj
s=ai
goto H
}
ak=ah
al=ai
goto u
}
func Fn7539(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,n,b,o,c,p,q,r,s,t,u,v,w,x,y,z int32
var h,i,A,j,B,C,D,d,E,F,G,H,I,k,J,K int32
var L,N,O,P,Q,R,S,e,T,U,l,V int32
var W float64
var X,Y,Z,f int64
_,_,_,_=q,v,x,R
g=0
n=m.G0
b=n-272
m.G0=b
o= *_i32(a,uint32(l3)+32)
c=Fn15378(m,o,g,9205761,g)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn15399(m,l3,c)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if l1==0{goto e
}
s=int32(*_u8(a,uint32(l1)+8))
switch s-1{case 0:goto e
default:case 3:goto f
case 4:goto g
case 7:goto h
}
i:Z=Fn13641(m,l1,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
f=Z
c:d=Fn13647(m,f)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d)+16)
Fn15428(m,c,d+20,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*_u8(a,uint32(d)+4))
if H&64!=0{goto d
}
I= *_i32(a,uint32(d))
k=I-1
*_i32(a,uint32(d))=k
if k!=0{goto d
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:if l2!=1{goto b
}
K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=0
Fn7537(m,c,L,K,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+16)
P=Fn7534(m,c,8991167)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn15420(m,c,P,8922776,O+20)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
e= *_i32(a,uint32(b)+16)
if e==0{goto b
}
T=int32(*_u8(a,uint32(e)+4))
if T&64!=0{goto b
}
U= *_i32(a,uint32(e))
l=U-1
*_i32(a,uint32(e))=l
if l!=0{goto b
}
Fn11415(m,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+272
return c
a:return 0
f:Y= *_i64(a,uint32(l1))
f=Y
goto c
h:h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+16)
A=int32(*_u8(a,uint32(i)+19))
if A&16==0{goto i
}
j= *_i32(a,uint32(i)+348)
if j!=4{goto j
}
X= *_i64(a,uint32(h)+48)
f=X
goto c
g:W= *_f64(a,uint32(l1))
*_f64(a,uint32(b))=base.F64_floor(W)
x=Fn11088(m,b+16,256,9286853,b)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn15427(m,c,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto d
e:if l2!=1{goto b
}
t=Fn7534(m,c,8991167)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
v=Fn15420(m,c,t,8796988,8879606)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
j:if j==0{goto k
}
Fn13880(m,8481848,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
f=0
goto c
k:Fn13880(m,8726849,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f=0
goto c
}
func Fn7569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,o,d,p,c,q,r,s,t,u,v,w,x,h,i,y int32
var z,A,B,C,D,E,F,b,G,e,H,j,I,k,J,K int32
var L,N,O,P,Q,R,l,S,T,U,V,W,X,Y,Z,aa int32
var f,ab,ac,n,ad int32
_,_,_,_=r,w,O,Z
g=0
o=m.G0
d=o-16
m.G0=d
p= *_i32(a,uint32(l3)+32)
c=Fn15378(m,p,g,9205761,g)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r=Fn15399(m,l3,c)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if l1==0{goto d
}
t=int32(*_u8(a,uint32(l1)+8))
switch t-1{case 0:goto d
default:case 7:goto g
}
h:E=Fn13655(m,l1)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=E
e:G= *_i32(a,uint32(b)+16)
e=Fn8685(m,b+20,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
j= *_i32(a,uint32(b)+4)
if j&64!=0{goto c
}
I= *_i32(a,uint32(b))
k=I-1
*_i32(a,uint32(b))=k
if k!=0{goto c
}
if j&128!=0{goto i
}
Fn11415(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c:K= *_i32(a,uint32(e)+16)
L=Fn15385(m,e+20,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn15399(m,c,L)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=int32(*_u8(a,uint32(e)+4))
if Q&64!=0{goto f
}
R= *_i32(a,uint32(e))
l=R-1
*_i32(a,uint32(e))=l
if l!=0{goto f
}
Fn11415(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f:if l2!=1{goto b
}
T= *_i32(a,uint32(l0)+4)
U= *_i32(a,uint32(l0)+8)
*_i64(a,uint32(d)+8)=0
Fn7537(m,c,U,T,d+8)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(d)+8)
X=Fn7534(m,c,8991167)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn15420(m,c,X,8922776,W+20)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
f= *_i32(a,uint32(d)+8)
if f==0{goto b
}
ab=int32(*_u8(a,uint32(f)+4))
if ab&64!=0{goto b
}
ac= *_i32(a,uint32(f))
n=ac-1
*_i32(a,uint32(f))=n
if n!=0{goto b
}
Fn11415(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b:m.G0=d+16
return c
a:return 0
g:h= *_i32(a,uint32(l1))
i= *_i32(a,uint32(h)+16)
y=int32(*_u8(a,uint32(i)+19))
if y&16==0{goto h
}
z= *_i32(a,uint32(i)+348)
if z==0{goto j
}
C=Fn13655(m,h+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b=C
goto e
d:if l2!=1{goto b
}
u=Fn7534(m,c,8991167)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn15420(m,c,u,8796988,8879606)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
j:Fn13880(m,8726849,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *(*int32)(unsafe.Add(a,_consts[9]))
b=B
goto e
i:Fn38023(m,b)
a=m.M
goto c
}
func Fn7794(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,b,p,D,e,E,f,c,F,G,g,H,q,I,j,k int32
var r,s,t,h,u,i,v,J,l,K,L,N,n,O,P,Q int32
var w,R,x,y,z,S,T,U,V,d,W,X,o,A,Y int32
var Z,B int64
C=m.G0
b=C-32
m.G0=b
*_i64(a,uint32(b)+24)=2
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto g
}
f=l0+48
c= *(*int32)(unsafe.Add(a,_consts[51]))
F=int32(*_u8(a,uint32(l0)+56))
if F==8{goto h
}
l=c
i:if l==0{goto j
}
L= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,L+20,0,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
b:m.G0=b+32
return
g:Fn11502(m,1,2)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=0
Fn11503(m,1,e,e,e,e)
a=m.M
E=m.ExcPending
if E==0{goto b
}
a:return
c:if p==1{goto d
}
n=l0- -64
O=int32(*_u8(a,uint32(l0)+72))
if O==4{goto k
}
P=Fn11526(m,n,b+24,2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{goto d
}
w=0
Fn11503(m,9,2,w,w,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto b
h:if c==0{goto c
}
G= *_i32(a,uint32(f))
g= *_i32(a,uint32(G)+16)
if g==c{goto c
}
H=int32(*_u8(a,uint32(c)+16))
if H&1!=0{goto l
}
t=g
m:h= *_i32(a,uint32(t)+8)
u=base.B2i32(h==c)
if h==c{i=u
goto e
}
if h!=0{t=h
goto m
}
i=u
e:v=i
n:if v!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[51]))
l=J
goto i
l:q= *_i32(a,uint32(g)+312)
if q==0{goto o
}
I= *_i32(a,uint32(g)+328)
j=I
k=q-1
p:r= *_i32(a,uint32(j))
s=base.B2i32(r==c)
if r==c{i=s
goto e
}
if k!=0{j=j+4
k=k-1
goto p
}
i=s
goto e
o:v=0
goto n
j:Fn11503(m,9,1,0,18,f)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
d:x= *_i32(a,uint32(f))
y= *_i32(a,uint32(x-32))
if y<0{goto q
}
B= *_i64(a,uint32(b)+24)
if 3<=uint64(B){goto r
}
U=Fn14041(m,y,base.I32_wrap_i64(B)+1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto s
}
*_i32(a,uint32(l1)+8)=3
goto b
k:Z= *_i64(a,uint32(n))
*_i64(a,uint32(b)+24)=Z
goto d
q:z=0
Fn11514(m,z,1,9049039,z)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
r:Fn11511(m,2,9223370,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
s:d= *(*int32)(unsafe.Add(a,_consts[48]))
*(*int32)(unsafe.Add(a,_consts[52]))=d
*_i32(a,uint32(x-24))=d
if d==6{goto f
}
if d==26{goto f
}
if d<= -10001{goto t
}
X=Fn37789(m,d)
a=m.M
o=X
u:if o!=0{goto v
}
A=9844351
w: *_i32(a,uint32(b)+8)=A
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=8511717
Fn10898(m,0,2,8631619,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
t:W=Fn14059(m,-10000-d)
a=m.M
o=W
goto u
v:A=o
goto w
}
func Fn8244(m*base.Module,l0 int32,l1 int32){a:=m.M
var X,c,s,Y,Z,aa,d,z,ab,ac,A,ad,B,ae,C,D int32
var l,af,E,t,e,f,F,ag,ah,G,ai,H,aj,I,J,n int32
var ak,K,u,g,h,L,al,am,N,an,O,ao,P,Q,o,ap int32
var R,v,i,aq,ar,as,at,au,av,w,S,aw,ax,j,T,U int32
var ay,k,b,az,x,aA,y,V,aB,aC,W,aD,aE int32
var p,aF,aG,q,aH,aI,r,aJ,aK,aL int64
_=au
X=m.G0
c=X-16
m.G0=c
s= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c))=c+12
Z=Fn11538(m,Y,8835491,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z== -1{goto f
}
d= *_i32(a,uint32(c)+12)
p=0
z=0
ab=int32(*_u8(a,uint32(d)+8))
if ab&4!=0{goto m
}
B= *_i32(a,uint32(d)+16)
ae= *_i32(a,uint32(d)+12)
C= *_i32(a,uint32(B+(ae|base.I32_wrap_i64(p))<<2))
if C== -1{t=z
goto c
}
D=C
n:l=D+B
aG= *_i64(a,uint32(l)+16)
if aG!=p{goto g
}
af= *_i32(a,uint32(l)+24)
if af!=0{goto g
}
e=l
h:f= *_i32(a,uint32(c)+12)
q=1
F=0
ag=int32(*_u8(a,uint32(f)+8))
if ag&4!=0{goto o
}
H= *_i32(a,uint32(f)+16)
aj= *_i32(a,uint32(f)+12)
I= *_i32(a,uint32(H+(aj|base.I32_wrap_i64(q))<<2))
if I== -1{u=F
goto d
}
J=I
p:n=J+H
aI= *_i64(a,uint32(n)+16)
if aI!=q{goto i
}
ak= *_i32(a,uint32(n)+24)
if ak!=0{goto i
}
g=n
j:h= *_i32(a,uint32(c)+12)
r=2
L=0
al=int32(*_u8(a,uint32(h)+8))
if al&4!=0{goto q
}
O= *_i32(a,uint32(h)+16)
ao= *_i32(a,uint32(h)+12)
P= *_i32(a,uint32(O+(ao|base.I32_wrap_i64(r))<<2))
if P== -1{v=L
goto e
}
Q=P
r:o=Q+O
aK= *_i64(a,uint32(o)+16)
if aK!=r{goto k
}
ap= *_i32(a,uint32(o)+24)
if ap!=0{goto k
}
i=o
l:if e==0{goto a
}
if g==0{goto a
}
if i==0{goto a
}
aq=int32(*_u8(a,uint32(e)+8))
if aq!=4{goto a
}
ar=int32(*_u8(a,uint32(g)+8))
if ar!=7{goto a
}
as=int32(*_u8(a,uint32(i)+8))
if as==7{goto s
}
a:at= *(*int32)(unsafe.Add(a,_consts[33]))
au=Fn11970(m,at,9145576,0)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
f:m.G0=c+16
return
b:return
c:e=t
goto h
m:aF=int64(*_u32(a,uint32(d)+20))
if uint64(p)<uint64(aF){goto t
}
u:e=0
goto h
t:ac= *_i32(a,uint32(d)+16)
A=ac+base.I32_wrap_i64(p)<<4
ad=int32(*_u8(a,uint32(A)+8))
if ad!=0{t=A
goto c
}
goto u
v:t=z
goto c
g:E= *_i32(a,uint32(l)+12)
if E!= -1{D=E
goto n
}
goto v
d:g=u
goto j
o:aH=int64(*_u32(a,uint32(f)+20))
if uint64(q)<uint64(aH){goto w
}
x:g=0
goto j
w:ah= *_i32(a,uint32(f)+16)
G=ah+base.I32_wrap_i64(q)<<4
ai=int32(*_u8(a,uint32(G)+8))
if ai!=0{u=G
goto d
}
goto x
y:u=F
goto d
i:K= *_i32(a,uint32(n)+12)
if K!= -1{J=K
goto p
}
goto y
e:i=v
goto l
q:aJ=int64(*_u32(a,uint32(h)+20))
if uint64(r)<uint64(aJ){goto z
}
A:i=0
goto l
z:am= *_i32(a,uint32(h)+16)
N=am+base.I32_wrap_i64(r)<<4
an=int32(*_u8(a,uint32(N)+8))
if an!=0{v=N
goto e
}
goto A
B:v=L
goto e
k:R= *_i32(a,uint32(o)+12)
if R!= -1{Q=R
goto r
}
goto B
s:aL= *_i64(a,uint32(e))
*_u32(a,uint32(s-12))=uint32(aL)
w= *_i32(a,uint32(g))
S= *_i32(a,uint32(w)+20)
if S!=0{goto C
}
D:aD= *_i32(a,uint32(i))
Fn11546(m,s,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto f
C:aw= *_i32(a,uint32(w)+8)
ax= *_i32(a,uint32(w)+16)
j=ax
T=S
E:U=j+8
ay=int32(*_u8(a,uint32(U)))
if ay!=0{goto F
}
G:W=T-1
if W!=0{j=j+(32-aw<<2&16)
T=W
goto E
}
goto D
F:k= *_i32(a,uint32(s-24))
b=Fn11436(m)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
*_i32(a,uint32(b)+4)=0
x= *_i32(a,uint32(k)+4)
*_i32(a,uint32(b))=x
aA= *_i32(a,uint32(j+4))
y= *_i32(a,uint32(j))
V= *_i32(a,uint32(U))
*_i32(a,uint32(b)+16)=V
*_i32(a,uint32(b)+12)=aA
*_i32(a,uint32(b)+8)=y
if V&65280!=0{goto H
}
I: *_i32(a,uint32(b)+20)=1
if x!=0{goto J
}
*_i32(a,uint32(k))=b
K: *_i32(a,uint32(k)+4)=b
aC= *_i32(a,uint32(k)+8)
*_i32(a,uint32(k)+8)=aC+1
goto G
H:aB= *_i32(a,uint32(y))
*_i32(a,uint32(y))=aB+1
goto I
J: *_i32(a,uint32(x)+4)=b
goto K
}
func Fn8441(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,x,y,z,A,b,B,k,C,D,e,f,E,F,G,H int32
var l,I,J,c,K,g,L,n,N,h,o,O,p,P,Q,R int32
var q,r,S,i,s,t,u,T,j,v,U,d,V,W int32
var X,Y int64
w=m.G0
x=m.G4
if w-x<65536{goto f
}
y=m.G0
m.G0=y-32
z= *_i32(a,uint32(l0)+28)
if z!=0{goto g
}
b= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(b-56))
if B== -1{goto h
}
Fn8376(m,b-128)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
e=b-104
f= *_i32(a,uint32(e))
if f==0{goto b
}
E= *_i32(a,uint32(f)+64)
F= *_i32(a,uint32(E)+4)
G=m.T0[F].(func(*base.Module,int32)int32)(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto b
}
l= *_i32(a,uint32(e))
I= *_i32(a,uint32(l)+64)
J= *_i32(a,uint32(I)+8)
c=m.T0[J].(func(*base.Module,int32)int32)(m,l)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==0{goto d
}
g= *_i32(a,uint32(c))
L= *_i32(a,uint32(c)+4)
n= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b-88))=n
*_i32(a,uint32(b-92))=L
*_i32(a,uint32(b-96))=g
if n&65280==0{goto d
}
N= *_i32(a,uint32(g))
*_i32(a,uint32(g))=N+1
d:h=b-80
o= *_i32(a,uint32(e))
O= *_i32(a,uint32(o)+64)
p= *_i32(a,uint32(O)+12)
if p!=0{goto i
}
X= *_i64(a,uint32(b+-64))
*_i64(a,uint32(h))=X
q=4
j: *_i32(a,uint32(b-72))=q
b:r=b-88
S=int32(*_u8(a,uint32(r)))
if S!=0{goto k
}
*_i32(a,uint32(l1)+8)=1
c:W=m.G0
m.G0=W+32
return
f:base.Wasm_trap_unreachable()
for{}
g:Fn11501(m)
a=m.M
A=m.ExcPending
if A==0{goto c
}
a:return
h:k=0
Fn13876(m,k,9057933,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto c
i:m.T0[p].(func(*base.Module,int32,int32))(m,o,h)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[12]))
if Q==0{goto b
}
Fn13803(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
q=0
goto j
k:i=b-96
s= *_i32(a,uint32(r))
if s&65280==0{d=i
goto e
}
if s&255==10{goto l
}
j=i
m:v= *_i32(a,uint32(j))
U= *_i32(a,uint32(v))
*_i32(a,uint32(v))=U+1
d=j
e:Y= *_i64(a,uint32(d))
V= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=V
*_i64(a,uint32(l1))=Y
goto c
l:t= *_i32(a,uint32(i))
u=t+8
T=int32(*_u8(a,uint32(t)+17))
if T==0{d=u
goto e
}
j=u
goto m
}
func Fn8530(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6591
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6595
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6594
goto c
p:if k&8==0{goto s
}
x=6590
t:d=x
goto c
n:if k&8==0{goto u
}
w=6593
v:d=w
goto c
u:w=6592
goto v
s:x=6589
goto t
q:Fn13340(m,f,309,d,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8536(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6596
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6602
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6601
goto c
p:if k&8==0{goto s
}
x=6600
t:d=x
goto c
n:if k&8==0{goto u
}
w=6598
v:d=w
goto c
u:w=6597
goto v
s:x=6599
goto t
q:Fn13340(m,f,309,d,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8544(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6591
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6595
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6594
goto c
p:if k&8==0{goto s
}
x=6590
t:d=x
goto c
n:if k&8==0{goto u
}
w=6593
v:d=w
goto c
u:w=6592
goto v
s:x=6589
goto t
q:Fn13340(m,f,309,d,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8545(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6596
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6602
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6601
goto c
p:if k&8==0{goto s
}
x=6600
t:d=x
goto c
n:if k&8==0{goto u
}
w=6598
v:d=w
goto c
u:w=6597
goto v
s:x=6599
goto t
q:Fn13340(m,f,309,d,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8546(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6603
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6609
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6608
goto c
p:if k&8==0{goto s
}
x=6607
t:d=x
goto c
n:if k&8==0{goto u
}
w=6605
v:d=w
goto c
u:w=6604
goto v
s:x=6606
goto t
q:Fn13340(m,f,309,d,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8554(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,A,c,p,q,B,r,n,s,t,C,D,b,E,e,F int32
var u,G,H,I,J,K,f,o,L,v,N,O,w,x,d,P int32
var Q,R,g,h,i,j,S int32
var y,T,k,z int64
l=0
A=m.G0
c=A-16
m.G0=c
*_i64(a,uint32(c)+8)=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-3)<=4294967293{goto f
}
r=l0+48
n=9
s=6
t=1
C=int32(*_u8(a,uint32(l0)+56))
if C==10{goto g
}
b=r
h:E=int32(*_u8(a,uint32(b)+8))
if E!=7{g=b
h=n
i=s
j=t
goto b
}
e= *_i32(a,uint32(b))
F= *_i32(a,uint32(e))
if 2<=uint32(F){goto i
}
j:K= *_i32(a,uint32(b))
f=K
k:if p==1{goto d
}
o=l0- -64
L=int32(*_u8(a,uint32(l0)+72))
if L==4{goto l
}
v=2
N=Fn11526(m,o,c+8,v)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{g=o
h=n
i=0
j=v
goto b
}
T= *_i64(a,uint32(c)+8)
k=T
m:z=k&-9-1
if 5<uint64(z){goto d
}
switch base.I32_wrap_i64(z)-1{case 0:goto n
case 1,2:goto d
case 3:goto o
case 4:goto p
default:d=6610
}
c:P= *_i32(a,uint32(f)+24)
if uint32(P)<=1{goto q
}
Fn13341(m,f,d,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=3
r:m.G0=c+16
return
b:Fn11503(m,h,j,0,i,g)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto r
f:q=1
Fn11502(m,q,2)
a=m.M
B=m.ExcPending
if B==0{g=l
h=q
i=l
j=l
goto b
}
a:return
g:D= *_i32(a,uint32(r))
b=D+8
goto h
i:u=Fn13279(m,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=u
H=int32(*_u8(a,uint32(e)+4))
if H&64!=0{f=u
goto k
}
I= *_i32(a,uint32(e))
*_i32(a,uint32(e))=I-1
J=int32(*_u8(a,uint32(b)+8))
if J!=7{g=b
h=n
i=s
j=t
goto b
}
goto j
d:d=6616
goto c
l:y= *_i64(a,uint32(o))
*_i64(a,uint32(c)+8)=y
k=y
goto m
o:d=6615
goto c
p:if k&8==0{goto s
}
x=6614
t:d=x
goto c
n:if k&8==0{goto u
}
w=6612
v:d=w
goto c
u:w=6611
goto v
s:x=6613
goto t
q:Fn13340(m,f,309,d,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn8556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,j,S,z,T,k,U,l,V,W,A,n,X,o,p int32
var d,q,Y,B,Z,r,aa,s,ab,ac,C,t,ad,u,v,e int32
var ae,D,E,F,w,G,H,I int32
var x,f,J,K,g,L,N,y,h,O,P,i,Q,R int64
c=m.G0
b=c+ -64
m.G0=b
j= *_i32(a,uint32(l0)+24)
if j!=0{S= *_i32(a,uint32(j)+16)
p=j+20
d=S
}else{z=c+ -12
x= *_i64(a,uint32(l0)+16)
if x<0{T=0
*_u8(a,uint32(b)+52)=uint8(T)
f=0-x
k=c+ -13
for{J=10
K=base.I64_div_u_s(f,J)
U=base.I32_wrap_i64(f-K*J)|48
*_u8(a,uint32(k))=uint8(U)
l=k-1
if 9<uint64(f){f=K
k=l
continue
}
break
break
}
V=45
*_u8(a,uint32(l))=uint8(V)
o=l
}else{W=0
*_u8(a,uint32(b)+52)=uint8(W)
g=x
A=z
for{n=A-1
L=10
N=base.I64_div_u_s(g,L)
X=base.I32_wrap_i64(g-N*L)|48
*_u8(a,uint32(n))=uint8(X)
if 9<uint64(g){g=N
A=n
continue
}
break
break
}
o=n
}
p=o
d=z-o
}
q= *_i32(a,uint32(l1)+24)
if q!=0{Y= *_i32(a,uint32(q)+16)
v=q+20
e=Y
}else{B=c+ -44
y= *_i64(a,uint32(l1)+16)
if y<0{Z=0
*_u8(a,uint32(b)+20)=uint8(Z)
h=0-y
r=c+ -45
for{O=10
P=base.I64_div_u_s(h,O)
aa=base.I32_wrap_i64(h-P*O)|48
*_u8(a,uint32(r))=uint8(aa)
s=r-1
if 9<uint64(h){h=P
r=s
continue
}
break
break
}
ab=45
*_u8(a,uint32(s))=uint8(ab)
u=s
}else{ac=0
*_u8(a,uint32(b)+20)=uint8(ac)
i=y
C=B
for{t=C-1
Q=10
R=base.I64_div_u_s(i,Q)
ad=base.I32_wrap_i64(i-R*Q)|48
*_u8(a,uint32(t))=uint8(ad)
if 9<uint64(i){i=R
C=t
continue
}
break
break
}
u=t
}
v=u
e=B-u
}
if p==v{w=0
}else{ae=base.B2i32(uint32(d)<uint32(e))
if uint32(d)<uint32(e){D=d
}else{D=e
}
E=Fn37983(m,p,v,D)
a=m.M
if E!=0{F=E
}else{F=base.B2i32(uint32(e)<uint32(d))-ae
}
w=F
}
if w==0{G= *_i32(a,uint32(l0)+12)
H= *_i32(a,uint32(l1)+12)
I=base.B2i32(uint32(H)<uint32(G))-base.B2i32(uint32(G)<uint32(H))
}else{I=w
}
m.G0=b- -64
return I
}
func Fn8557(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,b,k,X,D,Y,l,Z,n,aa,ab,E,o,ac,p,q int32
var d,r,ad,F,ae,s,af,t,ag,ah,G,u,ai,v,w,e int32
var aj,x,y,z,H,ak,I,al,J,A,K,f,L,N,O int32
var B,g,P,Q,h,R,S,C,i,T,U,j,V,W int64
c=m.G0
b=c+ -64
m.G0=b
k= *_i32(a,uint32(l0)+24)
if k!=0{goto c
}
D=c+ -12
B= *_i64(a,uint32(l0)+16)
if B<0{goto d
}
ab=0
*_u8(a,uint32(b)+52)=uint8(ab)
h=B
E=D
e:o=E-1
R=10
S=base.I64_div_u_s(h,R)
ac=base.I32_wrap_i64(h-S*R)|48
*_u8(a,uint32(o))=uint8(ac)
if 9<uint64(h){h=S
E=o
goto e
}
p=o
f:q=p
d=D-p
g:r= *_i32(a,uint32(l1)+24)
if r!=0{goto h
}
F=c+ -44
C= *_i64(a,uint32(l1)+16)
if C<0{goto i
}
ah=0
*_u8(a,uint32(b)+20)=uint8(ah)
j=C
G=F
j:u=G-1
V=10
W=base.I64_div_u_s(j,V)
ai=base.I32_wrap_i64(j-W*V)|48
*_u8(a,uint32(u))=uint8(ai)
if 9<uint64(j){j=W
G=u
goto j
}
v=u
k:w=v
e=F-v
l:if q==w{goto m
}
aj=base.B2i32(uint32(d)<uint32(e))
if uint32(d)<uint32(e){goto n
}
x=e
o:if x==0{goto a
}
y=q
z=w
H=x
p:ak=int32(*_u8(a,uint32(y)))
I=int32(*_u8(a,uint32(ak)+uint32(_consts[38])))
al=int32(*_u8(a,uint32(z)))
J=int32(*_u8(a,uint32(al)+uint32(_consts[38])))
if I==J{goto q
}
f=I-J
b:if f==0{goto r
}
O=f
s:m.G0=b- -64
return O
c:X= *_i32(a,uint32(k)+16)
q=k+20
d=X
goto g
d:Y=0
*_u8(a,uint32(b)+52)=uint8(Y)
g=0-B
l=c+ -13
t:P=10
Q=base.I64_div_u_s(g,P)
Z=base.I32_wrap_i64(g-Q*P)|48
*_u8(a,uint32(l))=uint8(Z)
n=l-1
if 9<uint64(g){g=Q
l=n
goto t
}
aa=45
*_u8(a,uint32(n))=uint8(aa)
p=n
goto f
h:ad= *_i32(a,uint32(r)+16)
w=r+20
e=ad
goto l
i:ae=0
*_u8(a,uint32(b)+20)=uint8(ae)
i=0-C
s=c+ -45
u:T=10
U=base.I64_div_u_s(i,T)
af=base.I32_wrap_i64(i-U*T)|48
*_u8(a,uint32(s))=uint8(af)
t=s-1
if 9<uint64(i){i=U
s=t
goto u
}
ag=45
*_u8(a,uint32(t))=uint8(ag)
v=t
goto k
m:f=0
goto b
a:f=base.B2i32(uint32(e)<uint32(d))-aj
goto b
n:x=d
goto o
q:A=1
K=H-A
if K!=0{y=y+A
z=z+A
H=K
goto p
}
goto a
r:L= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l1)+12)
O=base.B2i32(uint32(N)<uint32(L))-base.B2i32(uint32(L)<uint32(N))
goto s
}
func Fn8833(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,F,G,H,c,l,n,I,d,J,o,p,K,q,e,L int32
var N,r,s,t,u,f,g,h,i,O,P,Q,R,S,T,v int32
var w,U,b,x,y,j,V,z,W,A,X,B,Y,Z,C,D int32
var aa,ab,ac,E,ad int32
k=0
F=m.G0
G=m.G4
if F-G<65536{goto g
}
H=m.G0
c=H-16
m.G0=c
l= *_i32(a,uint32(l0)+28)
if uint32(l-3)<=4294967293{goto h
}
d=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto i
}
q= *_i32(a,uint32(d))
if q!=0{e=q
goto e
}
r=0
j:if l==1{goto f
}
s=l0- -64
t=9
u=int32(*_u8(a,uint32(l0)+72))
if u==t{goto k
}
if u==1{goto f
}
f=t
g=s
h=2
i=15
b:Fn11503(m,f,h,0,i,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c:m.G0=c+16
return
g:base.Wasm_trap_unreachable()
for{}
d:x=r+20
y=0
j=Fn11236(m,x,y,y)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if j!=0{goto l
}
m:Fn11186(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
A=0
Fn10898(m,A,2,8661919,A)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
f:Fn11185(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v= *(*int32)(unsafe.Add(a,_consts[53]))
if v!=0{b=v
goto d
}
w=Fn11243(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[53]))=w
b=w
goto d
k:Fn11185(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[54]))
R=Fn13505(m,s,8450230,Q)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=R
goto d
h:n=1
Fn11502(m,n,2)
a=m.M
I=m.ExcPending
if I==0{f=n
g=k
h=k
i=0
goto b
}
a:return
e:L= *_i32(a,uint32(e)+16)
N=Fn37997(m,e+20)
a=m.M
if L==N{r=e
goto j
}
f=9
g=d
h=1
i=16
goto b
i:o=1
p=Fn11520(m,d,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p!=0{e=p
goto e
}
f=9
g=d
h=o
i=16
goto b
n:B= *_i32(a,uint32(z)+24)
if B==0{goto o
}
ab=m.T0[B].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,x,8,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto p
}
E=2
q: *_i32(a,uint32(l1)+8)=E
Fn11186(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
l:z= *_i32(a,uint32(j))
if z!=0{goto n
}
goto m
o:Fn11186(m,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(j))
C= *_i32(a,uint32(Z)+20)
if C!=0{goto r
}
D=8662029
s: *_i32(a,uint32(c))=D
Fn10898(m,0,2,8854245,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
r:D=C
goto s
p:E=3
goto q
}
func Fn8861(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,S,T,U,b,V,v,W,f,X,w,x,Y,y,g,Z int32
var aa,z,l,ab,A,ac,ad,n,o,p,B,C,D,E,ae,c int32
var F,h,af,G,q,d,r,e,s,ag,ah,t,H,I,J,i int32
var j,ai,aj,ak,al,am,an,K,ao,ap,L,aq,ar,as,at,N int32
var O,P,Q,R,au,av,aw,ax,u,ay int32
var az int64
k=0
S=m.G0
T=m.G4
if S-T<65536{goto h
}
U=m.G0
b=U-16
m.G0=b
V= *_i32(a,uint32(l0)+28)
if V!=2{goto i
}
f=l0+48
X=int32(*_u8(a,uint32(l0)+56))
if X!=6{goto j
}
y= *_i32(a,uint32(f))
if y!=0{g=y
goto d
}
z=0
k:l=l0- -64
ab=int32(*_u8(a,uint32(l0)+72))
if ab==4{goto l
}
A=2
ac=Fn11526(m,l,b+8,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto e
}
n=l
o=A
p=0
f:B=n
C=p
D=o
E=9
m:Fn11503(m,E,D,0,C,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b:m.G0=b+16
return
h:base.Wasm_trap_unreachable()
for{}
e:c=z+20
F=0
h=Fn11236(m,c,F,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if h==27830676{goto n
}
if h==0{goto g
}
o:an= *_i32(a,uint32(h))
K= *_i32(a,uint32(an)+40)
if K==0{goto g
}
ao=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,c,6,b+8,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=0{goto p
}
*_i32(a,uint32(l1)+8)=2
goto b
i:v=2
Fn11502(m,v,v)
a=m.M
W=m.ExcPending
if W==0{B=k
C=k
D=k
E=1
goto m
}
a:return
d:Z= *_i32(a,uint32(g)+16)
aa=Fn37997(m,g+20)
a=m.M
if Z==aa{z=g
goto k
}
n=f
o=1
p=16
goto f
j:w=1
x=Fn11520(m,f,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if x!=0{g=x
goto d
}
n=f
o=w
p=16
goto f
l:az= *_i64(a,uint32(l))
*_i64(a,uint32(b)+8)=az
goto e
q:ar= *_i32(a,uint32(b)+8)
as=Fn14107(m,c,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as== -1{goto r
}
u=0
Fn8856(m,u,u,u)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
g:L=0
Fn10898(m,L,2,8782984,L)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
n:G=int32(*(*uint8)(unsafe.Add(a,_consts[55])))
if G!=0{goto s
}
J=c
t:i=J
j=0
c:ai=Fn37838(m,j)
a=m.M
aj=int32(*_u8(a,uint32(i)))
ak=Fn37838(m,aj)
a=m.M
if ai-ak==0{goto o
}
al=Fn10881(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto q
}
*_i32(a,uint32(l1)+8)=2
goto b
s:q=9439287
d=c
r=6
e=G
u:s=int32(*_u8(a,uint32(d)))
if s==0{i=d
j=e
goto c
}
if r==0{i=d
j=e
goto c
}
if e!=s{goto v
}
w:t=1
H=d+t
I=int32(*_u8(a,uint32(q)))
if I!=0{q=q+t
d=H
r=r-t
e=I
goto u
}
J=H
goto t
v:ag=Fn37838(m,e)
a=m.M
ah=Fn37838(m,s)
a=m.M
if ag!=ah{i=d
j=e
goto c
}
goto w
p: *_i32(a,uint32(l1)+8)=3
goto b
r:N= *(*int32)(unsafe.Add(a,_consts[48]))
O= *(*int32)(unsafe.Add(a,_consts[56]))
if O==0{goto x
}
Q=O
y:if uint32(N)<=76{goto z
}
R=0
A:au=int32(*_u16(a,uint32(R<<1)+uint32(_consts[57])))
av= *_i32(a,uint32(Q)+20)
aw=Fn37851(m,au+26781896,av)
a=m.M
*_i32(a,uint32(b))=aw
Fn10898(m,0,2,8635152,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
x:P=28255024
*(*int32)(unsafe.Add(a,_consts[56]))=P
Q=P
goto y
z:R=N
goto A
}
func Fn8967(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,g,h,c,i,P,u,j,k,v,Q,w,R,x,l,y int32
var n,d,z,A,o,B,p,S,q,T,U,C,V,e,D,E int32
var F,r,W,X,Y,G,Z,H,I,aa,ab,f,s,J,K,L int32
var t,N,O,ac int32
_,_=T,X
b=l0
a:g=int32(*_u8(a,uint32(b)))
if g==9{goto b
}
if g==32{goto b
}
h=g
c=1
g:i=h&255
if 13<uint32(i){goto c
}
if int32(1)<<(uint(i)%32)&9217==0{goto c
}
K=h
L=b+c-1
h:t=L
N=K
i:switch N&255{case 0:goto j
default:b=t
goto a
case 10,13:goto k
}
b:b=b+1
goto a
l:if c!=20{goto d
}
u=9361350
if b==u{goto m
}
j=b
k=u
v=20
n:Q=int32(*_u8(a,uint32(j)))
w=int32(*_u8(a,uint32(Q)+uint32(_consts[38])))
R=int32(*_u8(a,uint32(k)))
x=int32(*_u8(a,uint32(R)+uint32(_consts[38])))
if w==x{goto o
}
n=w-x
e:if n!=0{goto d
}
d=c
p:z=int32(*_u8(a,uint32(b+d)))
if int32(1)<<(uint(z)%32)&9217!=0{goto q
}
A=0
r:if A==0{goto s
}
o= *_i32(a,uint32(l1))
if o!=0{goto t
}
q=d
u:T=Fn13743(m,l1,q,0)
a=m.M
U=m.ExcPending
if U!=0{goto f
}
C= *_i32(a,uint32(l1))
V= *_i32(a,uint32(C)+16)
e=q
D=C
E=V
v:if d!=0{goto w
}
x:F= *_i32(a,uint32(l1))
*_i32(a,uint32(F)+16)=e
r=e+2
W= *_i32(a,uint32(l1)+4)
if uint32(W)<=uint32(r){goto y
}
H=F
I=e
z:aa=2573
*_u16(a,uint32(H+I)+20)=uint16(aa)
ab= *_i32(a,uint32(l1))
*_i32(a,uint32(ab)+16)=r
return 0
c:if i==58{goto l
}
P=int32(*_u8(a,uint32(b+c)))
h=P
c=c+1
goto g
d:f=b+c
A:s=int32(*_u8(a,uint32(f)))
if int32(1)<<(uint(s)%32)&9217!=0{goto B
}
J=0
C:if J==0{goto D
}
K=s
L=f
goto h
m:n=0
goto e
E:n=0
goto e
o:l=1
y=v-l
if y!=0{j=j+l
k=k+l
v=y
goto n
}
goto E
q:A=base.B2i32(uint32(z)<=13)
goto r
s:d=d+1
goto p
t:B= *_i32(a,uint32(o)+16)
p=B+d
S= *_i32(a,uint32(l1)+4)
if uint32(p)<uint32(S){e=p
D=o
E=B
goto v
}
q=p
goto u
f:return 0
w:base.MemoryCopy(m,D+E+20,b,d)
goto x
y:X=Fn13743(m,l1,r,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto f
}
G= *_i32(a,uint32(l1))
Z= *_i32(a,uint32(G)+16)
H=G
I=Z
goto z
B:J=base.B2i32(uint32(s)<=13)
goto C
D:f=f+1
goto A
j:return-1
k:O=t+1
ac=int32(*_u8(a,uint32(O)))
t=O
N=ac
goto i
}
func Fn9205(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,t,e,u,f,g,v,w,c,x,y,z,A,h,i,j int32
var k,l,n,o,B,b,C,D,E,F,G,H,I,J,K,L int32
var N,p,O,P,q,Q,R,S,T,U,V,W,X,Y,Z,aa int32
var r,ab,s,ac,ad int32
var ae,af int64
d=1
t= *_i32(a,uint32(l0)+28)
if t!=d{goto d
}
g=l0+48
v=int32(*_u8(a,uint32(l0)+56))
if v==9{goto e
}
f:h= *(*int32)(unsafe.Add(a,_consts[12]))
if h!=0{goto g
}
i=9
h:if h!=0{goto i
}
j=14
j:k=j
l=g
n=i
o=1
k:Fn11503(m,n,o,0,k,l)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return
b:b= *_i32(a,uint32(c)+20)
C=Fn13254(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=C
Fn11185(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11214(m,b,11,0,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F!=0{goto l
}
m:N=int32(*_u8(a,uint32(b)+72))
if N!=0{goto n
}
o:q= *_i32(a,uint32(b)+56)
if q!=0{goto p
}
q:T= *_i32(a,uint32(b))
U= *_i32(a,uint32(T)+16)
Fn11555(m,l1,8916091,11,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn11555(m,l1,8972887,4,b+82)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
ae= *_i64(a,uint32(b)+144)
af= *_i64(a,uint32(b)+136)
Fn11550(m,l1,8581077,12,ae-af)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b))
Z= *_i32(a,uint32(Y)+20)
if Z!=0{goto r
}
r=1
s:Fn11552(m,l1,8954584,8,base.B2i32(r==0))
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
s= *_i32(a,uint32(b)+112)
if s!=0{goto t
}
c:Fn11188(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
d:e=1
Fn11502(m,e,e)
a=m.M
u=m.ExcPending
if u==0{f=0
k=f
l=0
n=d
o=f
goto k
}
a:return
e:w= *(*int32)(unsafe.Add(a,_consts[58]))
c= *_i32(a,uint32(g))
x= *_i32(a,uint32(c)+16)
if w==x{goto b
}
y= *(*int32)(unsafe.Add(a,_consts[59]))
z= *_i32(a,uint32(c)+16)
if y==z{goto b
}
Fn11510(m,1,8987137,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto f
g:i=1
goto h
i:j=0
goto j
l:Fn11552(m,l1,8453756,9,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn11552(m,l1,9067409,7,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11213(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
Fn11552(m,l1,8864804,3,J)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto m
n:p= *_i32(a,uint32(b)+64)
O= *_i32(a,uint32(p))
*_i32(a,uint32(p))=O+1
Fn11557(m,l1,9143368,12,b- -64)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto o
p:Q= *_i32(a,uint32(q))
R= *_i32(a,uint32(Q)+20)
Fn11555(m,l1,8915945,12,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto q
r:aa=int32(*_u8(a,uint32(b)+100))
r=aa&1
goto s
t:Fn11555(m,l1,8814545,3,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
goto c
}
func Fn9424(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,y,b,z,k,A,f,B,C,l,n,D,e,o,p,E int32
var F,g,h,i,j,G,H,I,J,K,L,N,d,q,r,O int32
var P,s,Q,R,S,T,t,U,V,u,v,W,w,X,Y,x int32
var Z,aa,ab int32
_=aa
c=0
y=m.G0
b=y-32
m.G0=b
*_i32(a,uint32(b)+12)=c
z= *_i32(a,uint32(l0)+28)
if z!=2{goto e
}
f=l0+48
B=int32(*_u8(a,uint32(l0)+56))
if B==6{goto f
}
l=1
n=Fn11520(m,f,l)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if n!=0{e=n
goto c
}
g=f
h=l
i=4
j=9
d:Fn11503(m,j,h,0,i,g)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
b:m.G0=b+32
return
g:H= *_i32(a,uint32(e)+16)
if H==0{goto h
}
J= *_i32(a,uint32(b)+12)
K= *_i32(a,uint32(J)+16)
if K&268435539!=0{goto i
}
N=m.G0
d=N-16
m.G0=d
q= *(*int32)(unsafe.Add(a,_consts[60]))
if q==0{goto j
}
t=q
k: *_i32(a,uint32(d)+8)=13
*_i32(a,uint32(d))=23615748
U=Fn13284(m,t,e,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
m.G0=d+16
if U==0{goto l
}
u= *(*int32)(unsafe.Add(a,_consts[61]))
if u==0{goto m
}
x=u
n:Z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=Z
aa=Fn13285(m,x,e,b+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
e:k=2
Fn11502(m,k,k)
a=m.M
A=m.ExcPending
if A==0{g=c
h=c
i=c
j=1
goto d
}
a:return
c:o=2
p=l0- -64
E=Fn11519(m,p,b+12,o,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto g
}
g=p
h=o
i=c
j=1
goto d
f:C= *_i32(a,uint32(f))
e=C
goto c
h:Fn11511(m,1,8847737,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:Fn11511(m,2,8548699,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
j:r=Fn11440(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[60]))=r
P= *(*int32)(unsafe.Add(a,_consts[62]))
s=0
Fn13253(m,r,P+1,s,s)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[60]))
Fn13322(m,R,28087776,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[60]))
t=T
goto k
l: *_i32(a,uint32(l1)+8)=2
goto b
m:v=Fn11440(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[61]))=v
w=0
Fn13253(m,v,8,w,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[61]))
x=Y
goto n
}
func Fn9469(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aN,aO,ab,d,ac,q,aP,ad,aQ,aR,C,D,aS,aT,cf,aU int32
var aV,ae,e,af,r,aW,ag,aX,aY,E,F,aZ,a0,cg,ch,a1 int32
var a2,ah,f,ai,s,a3,aj,a4,a5,G,H,a6,a7,ci,cj,a8 int32
var a9,ba,ak,g,al,t,bb,am,bc,bd,I,J,be,bf,ck,bg int32
var bh,bi,an,h,ao,u,bj,ap,bk,bl,K,L,bm,bn,cl,cm int32
var bo,bp,bq,aq,i,ar,v,br,as,bs,bt,N,O,bu,bv,cn int32
var co,b,cp,at,bw,bx,au,j,av,w,by,aw,bz,bA,P,Q int32
var bB,bC,cq,bD,bE,ax,k,ay,x,bF,az,bG,bH,R,S,bI int32
var bJ,cr,cs,bK,bL,aA,l,aB,y,bM,aC,bN,bO,T,U,bP int32
var bQ,ct,cu,bR,bS,bT,aD,n,aE,z,bU,aF,bV,bW,V,W int32
var bX,bY,cv,bZ,b0,b1,aG,o,aH,A,b2,aI,b3,b4,X,Y int32
var b5,b6,cw,cx,b7,b8,b9,aJ,p,aK,B,ca,aL,cb,cc,Z int32
var aa,cd,ce,cy,cz,c,cA,aM int32
aN=8438497
aO=int32(*_u8(a,uint32(l0)))
if aO==0{goto o
}
ab=l0+1
d=aN
ac=2
q=aO
p:aP=int32(*_u8(a,uint32(d)))
if q!=aP{C=d
D=q
goto c
}
if aP==0{C=d
D=q
goto c
}
if ac==0{C=d
D=q
goto c
}
ad=1
aQ=d+ad
aR=int32(*_u8(a,uint32(ab)))
if aR!=0{ab=ab+ad
d=aQ
ac=ac-ad
q=aR
goto p
}
C=aQ
D=0
c:aS=C
aT=D
q:cf=int32(*_u8(a,uint32(aS)))
if aT-cf==0{b=23616208
goto a
}
aU=9153394
aV=int32(*_u8(a,uint32(l0)))
if aV==0{goto r
}
ae=l0+1
e=aU
af=4
r=aV
s:aW=int32(*_u8(a,uint32(e)))
if r!=aW{E=e
F=r
goto d
}
if aW==0{E=e
F=r
goto d
}
if af==0{E=e
F=r
goto d
}
ag=1
aX=e+ag
aY=int32(*_u8(a,uint32(ae)))
if aY!=0{ae=ae+ag
e=aX
af=af-ag
r=aY
goto s
}
E=aX
F=0
d:aZ=E
a0=F
t:cg=int32(*_u8(a,uint32(aZ)))
if a0-cg==0{b=23616220
goto a
}
ch=int32(*_u8(a,uint32(l0)))
if ch==97{b=23616232
goto a
}
a1=9141399
a2=int32(*_u8(a,uint32(l0)))
if a2==0{goto u
}
ah=l0+1
f=a1
ai=3
s=a2
v:a3=int32(*_u8(a,uint32(f)))
if s!=a3{G=f
H=s
goto e
}
if a3==0{G=f
H=s
goto e
}
if ai==0{G=f
H=s
goto e
}
aj=1
a4=f+aj
a5=int32(*_u8(a,uint32(ah)))
if a5!=0{ah=ah+aj
f=a4
ai=ai-aj
s=a5
goto v
}
G=a4
H=0
e:a6=G
a7=H
w:ci=int32(*_u8(a,uint32(a6)))
if a7-ci==0{b=23616244
goto a
}
cj=int32(*_u8(a,uint32(l0)))
if cj==98{b=23616256
goto a
}
a8=9321026
a9=int32(*_u8(a,uint32(l0)))
if a9==0{goto x
}
ba=1
ak=l0+ba
g=a8
al=ba
t=a9
y:bb=int32(*_u8(a,uint32(g)))
if t!=bb{I=g
J=t
goto f
}
if bb==0{I=g
J=t
goto f
}
if al==0{I=g
J=t
goto f
}
am=1
bc=g+am
bd=int32(*_u8(a,uint32(ak)))
if bd!=0{ak=ak+am
g=bc
al=al-am
t=bd
goto y
}
I=bc
J=0
f:be=I
bf=J
z:ck=int32(*_u8(a,uint32(be)))
if bf-ck==0{b=23616268
goto a
}
bg=9107391
bh=int32(*_u8(a,uint32(l0)))
if bh==0{goto A
}
bi=1
an=l0+bi
h=bg
ao=bi
u=bh
B:bj=int32(*_u8(a,uint32(h)))
if u!=bj{K=h
L=u
goto g
}
if bj==0{K=h
L=u
goto g
}
if ao==0{K=h
L=u
goto g
}
ap=1
bk=h+ap
bl=int32(*_u8(a,uint32(an)))
if bl!=0{an=an+ap
h=bk
ao=ao-ap
u=bl
goto B
}
K=bk
L=0
g:bm=K
bn=L
C:cl=int32(*_u8(a,uint32(bm)))
if bn-cl==0{b=23616280
goto a
}
cm=int32(*_u8(a,uint32(l0)))
if cm==35{b=23616292
goto a
}
bo=8786687
bp=int32(*_u8(a,uint32(l0)))
if bp==0{goto D
}
bq=1
aq=l0+bq
i=bo
ar=bq
v=bp
E:br=int32(*_u8(a,uint32(i)))
if v!=br{N=i
O=v
goto h
}
if br==0{N=i
O=v
goto h
}
if ar==0{N=i
O=v
goto h
}
as=1
bs=i+as
bt=int32(*_u8(a,uint32(aq)))
if bt!=0{aq=aq+as
i=bs
ar=ar-as
v=bt
goto E
}
N=bs
O=0
h:bu=N
bv=O
F:cn=int32(*_u8(a,uint32(bu)))
if bv-cn==0{b=23616304
goto a
}
co=int32(*_u8(a,uint32(l0)))
if co!=112{at= -1
goto G
}
b=23616316
a:cp= *_i32(a,uint32(b)+8)
at=cp
G:bw=8438497
bx=int32(*_u8(a,uint32(l1)))
if bx==0{goto H
}
au=l1+1
j=bw
av=2
w=bx
I:by=int32(*_u8(a,uint32(j)))
if w!=by{P=j
Q=w
goto i
}
if by==0{P=j
Q=w
goto i
}
if av==0{P=j
Q=w
goto i
}
aw=1
bz=j+aw
bA=int32(*_u8(a,uint32(au)))
if bA!=0{au=au+aw
j=bz
av=av-aw
w=bA
goto I
}
P=bz
Q=0
i:bB=P
bC=Q
J:cq=int32(*_u8(a,uint32(bB)))
if bC-cq==0{c=23616208
goto b
}
bD=9153394
bE=int32(*_u8(a,uint32(l1)))
if bE==0{goto K
}
ax=l1+1
k=bD
ay=4
x=bE
L:bF=int32(*_u8(a,uint32(k)))
if x!=bF{R=k
S=x
goto j
}
if bF==0{R=k
S=x
goto j
}
if ay==0{R=k
S=x
goto j
}
az=1
bG=k+az
bH=int32(*_u8(a,uint32(ax)))
if bH!=0{ax=ax+az
k=bG
ay=ay-az
x=bH
goto L
}
R=bG
S=0
j:bI=R
bJ=S
M:cr=int32(*_u8(a,uint32(bI)))
if bJ-cr==0{c=23616220
goto b
}
cs=int32(*_u8(a,uint32(l1)))
if cs==97{c=23616232
goto b
}
bK=9141399
bL=int32(*_u8(a,uint32(l1)))
if bL==0{goto N
}
aA=l1+1
l=bK
aB=3
y=bL
O:bM=int32(*_u8(a,uint32(l)))
if y!=bM{T=l
U=y
goto k
}
if bM==0{T=l
U=y
goto k
}
if aB==0{T=l
U=y
goto k
}
aC=1
bN=l+aC
bO=int32(*_u8(a,uint32(aA)))
if bO!=0{aA=aA+aC
l=bN
aB=aB-aC
y=bO
goto O
}
T=bN
U=0
k:bP=T
bQ=U
P:ct=int32(*_u8(a,uint32(bP)))
if bQ-ct==0{c=23616244
goto b
}
cu=int32(*_u8(a,uint32(l1)))
if cu==98{c=23616256
goto b
}
bR=9321026
bS=int32(*_u8(a,uint32(l1)))
if bS==0{goto Q
}
bT=1
aD=l1+bT
n=bR
aE=bT
z=bS
R:bU=int32(*_u8(a,uint32(n)))
if z!=bU{V=n
W=z
goto l
}
if bU==0{V=n
W=z
goto l
}
if aE==0{V=n
W=z
goto l
}
aF=1
bV=n+aF
bW=int32(*_u8(a,uint32(aD)))
if bW!=0{aD=aD+aF
n=bV
aE=aE-aF
z=bW
goto R
}
V=bV
W=0
l:bX=V
bY=W
S:cv=int32(*_u8(a,uint32(bX)))
if bY-cv==0{c=23616268
goto b
}
bZ=9107391
b0=int32(*_u8(a,uint32(l1)))
if b0==0{goto T
}
b1=1
aG=l1+b1
o=bZ
aH=b1
A=b0
U:b2=int32(*_u8(a,uint32(o)))
if A!=b2{X=o
Y=A
goto m
}
if b2==0{X=o
Y=A
goto m
}
if aH==0{X=o
Y=A
goto m
}
aI=1
b3=o+aI
b4=int32(*_u8(a,uint32(aG)))
if b4!=0{aG=aG+aI
o=b3
aH=aH-aI
A=b4
goto U
}
X=b3
Y=0
m:b5=X
b6=Y
V:cw=int32(*_u8(a,uint32(b5)))
if b6-cw==0{c=23616280
goto b
}
cx=int32(*_u8(a,uint32(l1)))
if cx==35{c=23616292
goto b
}
b7=8786687
b8=int32(*_u8(a,uint32(l1)))
if b8==0{goto W
}
b9=1
aJ=l1+b9
p=b7
aK=b9
B=b8
X:ca=int32(*_u8(a,uint32(p)))
if B!=ca{Z=p
aa=B
goto n
}
if ca==0{Z=p
aa=B
goto n
}
if aK==0{Z=p
aa=B
goto n
}
aL=1
cb=p+aL
cc=int32(*_u8(a,uint32(aJ)))
if cc!=0{aJ=aJ+aL
p=cb
aK=aK-aL
B=cc
goto X
}
Z=cb
aa=0
n:cd=Z
ce=aa
Y:cy=int32(*_u8(a,uint32(cd)))
if ce-cy==0{c=23616304
goto b
}
cz=int32(*_u8(a,uint32(l1)))
if cz!=112{aM= -1
goto Z
}
c=23616316
b:cA= *_i32(a,uint32(c)+8)
aM=cA
Z:return base.B2i32(aM<at)-base.B2i32(at<aM)
o:aS=aN
aT=0
goto q
r:aZ=aU
a0=0
goto t
u:a6=a1
a7=0
goto w
x:be=a8
bf=0
goto z
A:bm=bg
bn=0
goto C
D:bu=bo
bv=0
goto F
H:bB=bw
bC=0
goto J
K:bI=bD
bJ=0
goto M
N:bP=bK
bQ=0
goto P
Q:bX=bR
bY=0
goto S
T:b5=bZ
b6=0
goto V
W:cd=b7
ce=0
goto Y
}
func Fn9999(m*base.Module,l0 int32){a:=m.M
var ac,f,ad,l,s,t,ae,af,u,v,ag,ah,g,ai,aj,ak int32
var al,am,h,an,b,w,x,c,ao,y,i,z,A,n,ap,aq int32
var B,C,ar,as,D,E,d,at,F,j,G,H,o,au,av,I int32
var J,aw,ax,K,L,e,ay,N,k,O,P,p,az,aA,Q,R int32
var aB,aC,aD,aE,aF,aG,S,T,aH,aI,aJ,aK,U,V,aL,aM int32
var aN,aO,W,X,q,aP,r,Y,aQ,aR,Z,aS,aa,aT,aU,aV int32
var aW,ab,aX,aY,aZ,a0 int32
_,_,_,_=ak,aE,aI,aM
ac=m.G0
f=ac-32
m.G0=f
ad=Fn37990(m,l0,8984177)
a=m.M
if ad==0{goto f
}
*_i32(a,uint32(f)+16)=47
h=Fn9949(m,9136224,f+16)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b=Fn38022(m,8)
a=m.M
*_i64(a,uint32(b))=0
Fn9870(m,h,l0,b,-1)
a=m.M
w= *_i32(a,uint32(b))
if w<2{goto b
}
x=w-2
c=Fn9951(m)
a=m.M
ao= *_i32(a,uint32(b))
y=ao-1
if x<y{goto g
}
i=y
h:z=0
if z<i{goto i
}
j:ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(ar+i<<2))
Fn9941(m,c,as,0)
a=m.M
D= *_i32(a,uint32(b))
if D<3{goto c
}
E=D-3
d=Fn9951(m)
a=m.M
at= *_i32(a,uint32(b))
F=at-1
if E<F{goto k
}
j=F
l:G=0
if G<j{goto m
}
n:aw= *_i32(a,uint32(b)+4)
ax= *_i32(a,uint32(aw+j<<2))
Fn9941(m,d,ax,0)
a=m.M
K= *_i32(a,uint32(b))
if K<4{goto d
}
L=K-4
e=Fn9951(m)
a=m.M
ay= *_i32(a,uint32(b))
N=ay-1
if L<N{goto o
}
k=N
p:O=0
if O<k{goto q
}
r:aB= *_i32(a,uint32(b)+4)
aC= *_i32(a,uint32(aB+k<<2))
Fn9941(m,e,aC,0)
a=m.M
if e==0{goto d
}
aD= *_i32(a,uint32(e)+8)
aE=Fn10001(m,aD,8835653)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(e)+12)
S=aG-1
*_i32(a,uint32(e)+12)=S
if S==0{goto s
}
d:if d==0{goto c
}
aH= *_i32(a,uint32(d)+8)
aI=Fn10001(m,aH,8835653)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(d)+12)
U=aK-1
*_i32(a,uint32(d)+12)=U
if U==0{goto t
}
c:if c==0{goto b
}
aL= *_i32(a,uint32(c)+8)
aM=Fn10001(m,aL,8835653)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(c)+12)
W=aO-1
*_i32(a,uint32(c)+12)=W
if W==0{goto u
}
b:Fn38023(m,h)
a=m.M
q=0
aP= *_i32(a,uint32(b))
if q<aP{goto v
}
w:aa= *_i32(a,uint32(b)+4)
if aa!=0{goto x
}
y:Fn38023(m,b)
a=m.M
aT= *(*int32)(unsafe.Add(a,_consts[64]))
aU= *_i32(a,uint32(aT))
aV= *_i32(a,uint32(aU)+16)
*_i32(a,uint32(f))=aV
Fn9927(m,8,10,9220392,8591237,f)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[64]))
aX= *_i32(a,uint32(ab))
Fn9890(m,aX,0,7682)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(ab)+4)
Fn9890(m,aZ,0,7682)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
z:m.G0=f+32
return
f:l=f+28
s= *(*int32)(unsafe.Add(a,_consts[63]))
if s==0{goto A
}
u= *(*int32)(unsafe.Add(a,_consts[65]))
if u==0{goto B
}
*_i32(a,uint32(l))=s
ag=Fn11471(m,u)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g=ag
e:ai=Fn10000(m,g,8835653)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto C
}
D:Fn11415(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto z
A: *_i32(a,uint32(l))=1
t=Fn11434(m)
a=m.M
ae=m.ExcPending
if ae==0{af=47
*_u16(a,uint32(t))=uint16(af)
g=t
goto e
}
a:return
B:v=0
*_i32(a,uint32(l))=v
g=v
goto e
C:ak=Fn10001(m,g,8835653)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto D
g:i=x
goto h
i:A=i-z
n=0
E:ap= *_i32(a,uint32(b)+4)
aq= *_i32(a,uint32(ap+n))
B=0
Fn9941(m,c,aq,B)
a=m.M
Fn9941(m,c,h,B)
a=m.M
C=A-1
if C!=0{A=C
n=n+4
goto E
}
goto j
k:j=E
goto l
m:H=j-G
o=0
F:au= *_i32(a,uint32(b)+4)
av= *_i32(a,uint32(au+o))
I=0
Fn9941(m,d,av,I)
a=m.M
Fn9941(m,d,h,I)
a=m.M
J=H-1
if J!=0{H=J
o=o+4
goto F
}
goto n
o:k=L
goto p
q:P=k-O
p=0
G:az= *_i32(a,uint32(b)+4)
aA= *_i32(a,uint32(az+p))
Q=0
Fn9941(m,e,aA,Q)
a=m.M
Fn9941(m,e,h,Q)
a=m.M
R=P-1
if R!=0{P=R
p=p+4
goto G
}
goto r
s:T= *_i32(a,uint32(e)+8)
if T!=0{goto H
}
I:Fn38023(m,e)
a=m.M
goto d
H:Fn38023(m,T)
a=m.M
goto I
t:V= *_i32(a,uint32(d)+8)
if V!=0{goto J
}
K:Fn38023(m,d)
a=m.M
goto c
J:Fn38023(m,V)
a=m.M
goto K
u:X= *_i32(a,uint32(c)+8)
if X!=0{goto L
}
M:Fn38023(m,c)
a=m.M
goto b
L:Fn38023(m,X)
a=m.M
goto M
v:r=q
Y=q
N:aQ= *_i32(a,uint32(b)+4)
aR= *_i32(a,uint32(aQ+r))
Fn38023(m,aR)
a=m.M
Z=Y+1
aS= *_i32(a,uint32(b))
if Z<aS{r=r+4
Y=Z
goto N
}
goto w
x:Fn38023(m,aa)
a=m.M
goto y
}
func Fn10083(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var at,d,au,b,G,f,av,s,H,I,g,aw,t,J,K,L int32
var h,ax,u,N,O,P,c,v,w,o,Q,R,S,T,U,q int32
var V,ay,e,az,aA,aB,W,X,aC,Y,i,aD,x,Z,y,aE int32
var aF,aa,j,aG,z,ab,p,ac,aH,ad,aI,aJ,A,aK,aL,ae int32
var k,aM,B,af,C,aN,aO,ag,l,aP,D,ah,E,ai,aj,n int32
var aQ,F,ak,aR,aS,aT,aU,al,am,an,aV,aW,r,aX,ao,aY int32
var aZ,ap int32
var aq,ar,as int64
at=m.G0
d=at-32
m.G0=d
*_i32(a,uint32(d)+28)=l3
au= *_i32(a,uint32(l0)+100)
if au!=0{goto e
}
ap=0
f:m.G0=d+32
return ap
e:b=Fn38022(m,24)
a=m.M
aq=0
*_i64(a,uint32(b)+4)=aq
*_i32(a,uint32(b))=8410325
*_i64(a,uint32(b)+12)=aq
*_i32(a,uint32(b)+20)=0
G=0
f=Fn38022(m,20)
a=m.M
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=8565601
av=Fn9952(m,9413470,24)
a=m.M
*_i32(a,uint32(f)+16)=G
*_i32(a,uint32(f)+12)=G
*_i32(a,uint32(f)+8)=av
s=b+8
g:H= *_i32(a,uint32(s))
if H!=0{s=H+12
goto g
}
*_i32(a,uint32(s))=f
I=0
g=Fn38022(m,20)
a=m.M
*_i32(a,uint32(g)+4)=12
*_i32(a,uint32(g))=8835609
aw=Fn9952(m,8835622,30)
a=m.M
*_i32(a,uint32(g)+16)=I
*_i32(a,uint32(g)+12)=I
*_i32(a,uint32(g)+8)=aw
t=b+8
h:J= *_i32(a,uint32(t))
if J!=0{t=J+12
goto h
}
*_i32(a,uint32(t))=g
K=4
L=0
h=Fn38022(m,20)
a=m.M
*_i32(a,uint32(h)+4)=K
*_i32(a,uint32(h))=8939413
ax=Fn9952(m,8661596,K)
a=m.M
*_i32(a,uint32(h)+16)=L
*_i32(a,uint32(h)+12)=L
*_i32(a,uint32(h)+8)=ax
u=b+8
i:N= *_i32(a,uint32(u))
if N!=0{u=N+12
goto i
}
*_i32(a,uint32(u))=h
O=1
P=0
c=Fn38022(m,36)
a=m.M
*_i32(a,uint32(c)+24)=O
*_i32(a,uint32(c)+12)=P
*_i64(a,uint32(c)+16)=0
v= *(*int32)(unsafe.Add(a,_consts[66]))
*_i32(a,uint32(c))=v
w= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(c)+4)=w
o= *(*int32)(unsafe.Add(a,_consts[68]))
*_i32(a,uint32(c)+8)=o
if v== -1{goto j
}
if 0<v{goto k
}
Q=P
l: *_i32(a,uint32(c))=Q
k:if w== -1{goto m
}
R=0
if R<w{goto n
}
S=R
o: *_i32(a,uint32(c)+4)=S
n:T=1023
if o== -1{q=T
goto c
}
if 1023<o{q=T
goto c
}
U=0
if U<o{V=o
goto p
}
q=U
c: *_i32(a,uint32(c)+8)=q
V=q
p:ay=Fn38024(m,V+1,16)
a=m.M
*_i32(a,uint32(c)+32)=0
*_i32(a,uint32(c)+28)=ay
*_i32(a,uint32(c)+16)=1
e=Fn38022(m,24)
a=m.M
ar=0
*_i64(a,uint32(e)+4)=ar
*_i32(a,uint32(e))=8734431
*_i64(a,uint32(e)+12)=ar
*_i32(a,uint32(e)+20)=0
if l1==0{goto b
}
*_i32(a,uint32(d)+24)=0
az=Fn10053(m,l1,d+24)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az!=0{goto q
}
aJ= *_i32(a,uint32(l1)+16)
A=Fn9861(m,l1+20,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=Fn37997(m,A)
a=m.M
ae=0
k=Fn38022(m,20)
a=m.M
*_i32(a,uint32(k)+4)=8
*_i32(a,uint32(k))=8934998
aM=Fn9952(m,A,aL)
a=m.M
*_i32(a,uint32(k)+16)=ae
*_i32(a,uint32(k)+12)=ae
*_i32(a,uint32(k)+8)=aM
Fn38023(m,A)
a=m.M
B=e+8
r:af= *_i32(a,uint32(B))
if af!=0{B=af+12
goto r
}
*_i32(a,uint32(B))=k
*_i32(a,uint32(d)+16)=l2
C=Fn9949(m,8442666,d+16)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn37997(m,C)
a=m.M
ag=0
l=Fn38022(m,20)
a=m.M
*_i32(a,uint32(l)+4)=6
*_i32(a,uint32(l))=8699416
aP=Fn9952(m,C,aO)
a=m.M
*_i32(a,uint32(l)+16)=ag
*_i32(a,uint32(l)+12)=ag
*_i32(a,uint32(l)+8)=aP
Fn38023(m,C)
a=m.M
D=e+8
s:ah= *_i32(a,uint32(D))
if ah!=0{D=ah+12
goto s
}
*_i32(a,uint32(D))=l
b:E=b+12
t:ai= *_i32(a,uint32(E))
if ai!=0{E=ai+16
goto t
}
*_i32(a,uint32(E))=e
aj=0
n=Fn38022(m,24)
a=m.M
as=0
*_i64(a,uint32(n)+4)=as
*_i32(a,uint32(n))=8394058
*_i64(a,uint32(n)+12)=as
*_i32(a,uint32(n)+20)=aj
Fn9984(m,d+28,aj,n,c,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
F=b+12
u:ak= *_i32(a,uint32(F))
if ak!=0{F=ak+16
goto u
}
*_i32(a,uint32(F))=n
Fn10068(m,l0,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=m.G0
aT=m.G4
if aS-aT<65536{goto v
}
aU=m.G0
m.G0=aU-32
al= *_i32(a,uint32(b)+16)
if al!=0{goto w
}
x:am= *_i32(a,uint32(b)+12)
if am!=0{goto y
}
z:an= *_i32(a,uint32(b)+8)
if an!=0{goto A
}
B:aV= *_i32(a,uint32(b)+20)
if aV!=0{goto C
}
D:r= *_i32(a,uint32(b)+4)
if r!=0{goto E
}
F:Fn38023(m,b)
a=m.M
aY=m.G0
m.G0=aY+32
aZ= *_i32(a,uint32(c)+28)
Fn38023(m,aZ)
a=m.M
Fn38023(m,c)
a=m.M
ap=O
goto f
j:Q=2147483647
goto l
m:S=2147483647
goto o
a:return 0
q:aB= *_i32(a,uint32(d)+24)
W=20
X=aB+W
aC=Fn37997(m,X)
a=m.M
Y=0
i=Fn38022(m,W)
a=m.M
*_i32(a,uint32(i)+4)=8
*_i32(a,uint32(i))=8934998
aD=Fn9952(m,X,aC)
a=m.M
*_i32(a,uint32(i)+16)=Y
*_i32(a,uint32(i)+12)=Y
*_i32(a,uint32(i)+8)=aD
x=e+8
G:Z= *_i32(a,uint32(x))
if Z!=0{x=Z+12
goto G
}
*_i32(a,uint32(x))=i
*_i32(a,uint32(d))=l2
y=Fn9949(m,8442666,d)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn37997(m,y)
a=m.M
aa=0
j=Fn38022(m,20)
a=m.M
*_i32(a,uint32(j)+4)=6
*_i32(a,uint32(j))=8699416
aG=Fn9952(m,y,aF)
a=m.M
*_i32(a,uint32(j)+16)=aa
*_i32(a,uint32(j)+12)=aa
*_i32(a,uint32(j)+8)=aG
Fn38023(m,y)
a=m.M
z=e+8
H:ab= *_i32(a,uint32(z))
if ab!=0{z=ab+12
goto H
}
*_i32(a,uint32(z))=j
p= *_i32(a,uint32(d)+24)
ac= *_i32(a,uint32(p)+4)
if ac&64!=0{goto b
}
aH= *_i32(a,uint32(p))
ad=aH-1
*_i32(a,uint32(p))=ad
if ad!=0{goto b
}
if ac&128!=0{goto I
}
Fn11415(m,p)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
I:Fn38023(m,p)
a=m.M
goto b
v:base.Wasm_trap_unreachable()
for{}
w:Fn9997(m,al)
a=m.M
goto x
y:Fn9997(m,am)
a=m.M
goto z
A:Fn9998(m,an)
a=m.M
goto B
C:aW= *_i32(a,uint32(b))
Fn38023(m,aW)
a=m.M
goto D
E:aX= *_i32(a,uint32(r)+4)
if aX==0{goto d
}
ao= *_i32(a,uint32(r))
if ao==0{goto d
}
Fn38023(m,ao)
a=m.M
d:Fn38023(m,r)
a=m.M
goto F
}
func Fn10488(m*base.Module,l0 int32,l1 int32){a:=m.M
var au,g,av,aw,ax,ay,C,c,az,aA,K,aB,h,aC,L,N int32
var O,D,E,F,P,q,Q,R,S,T,d,U,w,V,aD,aE int32
var aF,b,x,W,G,aG,r,y,e,z,i,X,s,H,aH,I int32
var J,A,aI,aJ,Y,aK,t,l,n,Z,aa,ab,j,k,o,ac int32
var ad,ae,af,ag,ah,ai,p,aj,ak,aL,aM,f,B,aN,aO,v int32
var al,am,an,aP,aQ,aR,aS,ao,ap,aT,aq,aU,aV,ar,aW,as int32
var u,at int32
_=aH
au=m.G0
g=au-16
m.G0=g
av= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(g)+4)=g+12
*_i32(a,uint32(g))=g+8
aw=Fn11538(m,av,8635180,g)
a=m.M
ax=m.ExcPending
if ax!=0{goto f
}
if aw== -1{goto g
}
ay= *_i32(a,uint32(l0)+16)
C= *_i32(a,uint32(ay-32))
if C!=0{goto n
}
o:Fn13880(m,8521288,0)
a=m.M
az=m.ExcPending
if az!=0{goto f
}
g:m.G0=g+16
return
f:return
p:aA=int32(*_u8(a,uint32(C)+14))
if aA==1{goto q
}
h= *_i32(a,uint32(g)+12)
if 65536<=uint32(h){goto r
}
L=2
N= *_i32(a,uint32(g)+8)
O= *_i32(a,uint32(c)+24)
if O&L!=0{goto s
}
if O&8!=0{goto t
}
if N!=0{goto h
}
if h==0{goto h
}
F=c+8
if F!=0{goto u
}
v:u= -1
a:if u!=0{goto w
}
at=3
x: *_i32(a,uint32(l1)+8)=at
goto g
n:c= *_i32(a,uint32(C))
if c!=0{goto p
}
goto o
q:K=0
Fn13876(m,K,9049254,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto f
}
goto g
r:Fn11511(m,1,8583778,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto f
}
goto g
s:D=c+8
if D!=0{goto y
}
z:u= -1
goto a
y: *_i32(a,uint32(D)+4)=0
*_i32(a,uint32(D))=25
goto z
t:E=c+8
if E!=0{goto A
}
B:u= -1
goto a
A: *_i32(a,uint32(E)+4)=0
*_i32(a,uint32(E))=34
goto B
h:P=0
if h==P{f=P
goto i
}
q=c+8
if h!=0{goto C
}
D:b=0
b:if b==0{as= -1
goto j
}
x=0
if b==x{goto E
}
W= *_i32(a,uint32(b)+8)
if W==0{goto F
}
aj=W
G:ak=aj
H:if ak!=4{f=b
goto i
}
if b!=0{goto I
}
J:if q!=0{goto K
}
L:u= -1
goto a
u: *_i32(a,uint32(F)+4)=0
*_i32(a,uint32(F))=18
goto v
j:u=as
goto a
i:B= *_i32(a,uint32(c)+36)
if B!=0{goto M
}
N: *_i32(a,uint32(c)+36)=0
v= *_i32(a,uint32(c)+32)
if v!=0{goto O
}
aq=1
P:if f!=0{goto k
}
if aq==0{goto k
}
Q:if f!=0{goto R
}
S:ar=0
*_u8(a,uint32(c)+40)=uint8(ar)
u=ar
goto a
C:switch int32(-1){case 0:goto T
case 1:goto U
case 2:goto V
default:S=1
T=0
}
W:d=Fn38022(m,20)
a=m.M
if d==0{goto X
}
w=Fn38022(m,h+1)
a=m.M
*_i32(a,uint32(d))=w
if w==0{goto Y
}
if h!=0{goto Z
}
aa:V=0
*_i32(a,uint32(d)+16)=V
*_i64(a,uint32(d)+8)=0
*_u16(a,uint32(d)+4)=uint16(h)
*_u8(a,uint32(h+w))=uint8(V)
if S!=0{goto ab
}
aD=Fn37525(m,d,T)
a=m.M
if aD!=5{goto ac
}
aE= *_i32(a,uint32(d))
Fn38023(m,aE)
a=m.M
aF= *_i32(a,uint32(d)+12)
Fn38023(m,aF)
a=m.M
Fn38023(m,d)
a=m.M
Fn37398(m,q,18,0)
a=m.M
goto D
l:S=0
T=R
goto W
T:R=2
goto l
V:Q=0
Fn37398(m,q,18,Q)
a=m.M
b=Q
goto b
U:R=4
goto l
X:U=0
Fn37398(m,q,14,U)
a=m.M
b=U
goto b
Y:Fn38023(m,d)
a=m.M
b=0
goto b
Z:base.MemoryCopy(m,w,N,h)
goto aa
ab:b=d
goto b
ac:b=d
goto b
E:ak=1
goto H
F:G=int32(*_u16(a,uint32(b)+4))
if G==0{goto ad
}
aG= *_i32(a,uint32(b))
r=0
y=1
e=x
ae:z=r+aG
i=int32(*_u8(a,uint32(z)))
if 0<=base.I32_extend8_s(i){goto af
}
s=1
H=0
aH=base.B2i32(i&224==192)
if i&224==192{I=H
J=s
goto m
}
if i&240==224{goto ag
}
if i&248!=240{goto ah
}
I=H
J=3
m:A=J+r
if uint32(G)<=uint32(A){goto ai
}
aI=int32(*_i8(a,uint32(z)+1))
if-64<=aI{goto aj
}
if i&224==192{goto ak
}
aJ=int32(*_i8(a,uint32(z)+2))
if-65<aJ{goto al
}
if I!=0{goto am
}
Y=0
aK=int32(*_i8(a,uint32(z)+3))
if-64<=aK{j=Y
k=e
o=s
goto c
}
t=A
l=Y
n=e
d:Z=t+1
if uint32(Z)<uint32(G){r=Z
y=l
e=n
goto ae
}
aa=l
ab=n
an:j=aa
k=ab
o=0
c:switch x{case 0:goto ao
case 1:goto ap
case 2,3:goto aq
default:p=4
case 5:goto ar
}
e: *_i32(a,uint32(b)+8)=p
aj=p
goto G
ad:aa=1
ab=x
goto an
af:if 31<uint32(i){t=r
l=y
n=e
goto d
}
if int32(1)<<(uint(i)%32)&9728!=0{goto as
}
X=0
at:if X!=0{t=r
l=y
n=e
goto d
}
t=r
l=y
n=1
goto d
as:X=base.B2i32(uint32(i)<=13)
goto at
ag:I=1
J=2
goto m
ah:j=H
k=e
o=s
goto c
ai:j=0
k=e
o=s
goto c
aj:j=0
k=e
o=s
goto c
ak:t=A
l=0
n=e
goto d
al:j=0
k=e
o=s
goto c
am:t=A
l=0
n=e
goto d
ar:p=5
goto e
ao:af=1
if(j^-1|k)&af==0{p=af
goto e
}
ag=4
if j&k!=0{goto au
}
ah=3
av:if o!=0{goto aw
}
ai=ah
ax:p=ai
goto e
ap:if k!=0{goto ay
}
ad=1
az:if j!=0{goto aA
}
ae=5
aB:p=ae
goto e
aq:if o!=0{goto aC
}
ac=2
aD:p=ac
goto e
aC:ac=5
goto aD
ay:ad=5
goto az
aA:ae=ad
goto aB
au:ah=ag
goto av
aw:ai=ag
goto ax
I:aL= *_i32(a,uint32(b))
Fn38023(m,aL)
a=m.M
aM= *_i32(a,uint32(b)+12)
Fn38023(m,aM)
a=m.M
Fn38023(m,b)
a=m.M
goto J
K: *_i32(a,uint32(q)+4)=0
*_i32(a,uint32(q))=18
goto L
M:aN= *_i32(a,uint32(B))
Fn38023(m,aN)
a=m.M
aO= *_i32(a,uint32(B)+12)
Fn38023(m,aO)
a=m.M
Fn38023(m,B)
a=m.M
goto N
k:aW=1
*_u8(a,uint32(c)+40)=uint8(aW)
*_i32(a,uint32(c)+36)=f
as=0
goto j
O:al=0
if f!=0{goto aE
}
am=al
aF:if am==0{goto aG
}
an=int32(*_u16(a,uint32(v)+4))
aP=int32(*_u16(a,uint32(f)+4))
if an==aP{goto aH
}
ao=al
aI:ap=ao
aJ:if ap!=0{goto Q
}
aT= *_i32(a,uint32(c)+32)
aq=base.B2i32(aT==0)
goto P
aE:am=v
goto aF
aG:ap=base.B2i32(v==f)
goto aJ
aH:aQ= *_i32(a,uint32(v))
aR= *_i32(a,uint32(f))
aS=Fn37983(m,aQ,aR,an)
a=m.M
ao=base.B2i32(aS==0)
goto aI
R:aU= *_i32(a,uint32(f))
Fn38023(m,aU)
a=m.M
aV= *_i32(a,uint32(f)+12)
Fn38023(m,aV)
a=m.M
Fn38023(m,f)
a=m.M
goto S
w:at=L
goto x
}
func Fn10640(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var t,u,v,d,w,x,y,z,i,A,B,j,k,C,e,l int32
var D,E,F,G,H,n,b,o,I,f,p,J,K,L,N,O int32
var q,c,r,g,P,Q,R,S,T,U,V,s,W,h int32
_=R
t=m.G0
u=m.G4
if t-u<65536{goto c
}
v=m.G0
d=v-16
m.G0=d
if l1!=33{h=1
goto b
}
w= *_i32(a,uint32(l0)+724)
x= *_i32(a,uint32(w)+24)
if x==0{goto d
}
e:e=Fn37997(m,l2)
a=m.M
l=(e+28)& -8
D=int32(*_u8(a,uint32(l0)+868))
if D==1{goto f
}
G=Fn11462(m,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=22
b=G
g: *_i32(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=n
*_i32(a,uint32(b))=1
o=b+20
if e!=0{goto h
}
i:I=0
*_u8(a,uint32(e+o))=uint8(I)
f=Fn37997(m,l3)
a=m.M
p=(f+28)& -8
J=int32(*_u8(a,uint32(l0)+868))
if J==1{goto j
}
N=Fn11462(m,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=22
c=N
k: *_i32(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=0
*_i32(a,uint32(c)+4)=q
*_i32(a,uint32(c))=1
r=c+20
if f!=0{goto l
}
m:g=0
*_u8(a,uint32(f+r))=uint8(g)
*_i32(a,uint32(d)+8)=262
*_i32(a,uint32(d))=c
P= *_i32(a,uint32(l0)+724)
Q= *_i32(a,uint32(P)+24)
R=Fn13286(m,Q,b,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u8(a,uint32(b)+4))
if T&64!=0{h=g
goto b
}
U=int32(*_u8(a,uint32(l0)+868))
V= *_i32(a,uint32(b))
s=V-1
*_i32(a,uint32(b))=s
if s!=0{h=g
goto b
}
if U&1!=0{goto n
}
Fn11415(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=g
b:m.G0=d+16
return h
c:base.Wasm_trap_unreachable()
for{}
d:y=int32(*_u8(a,uint32(l0)+868))
z= *(*int32)(unsafe.Add(a,_consts[69]))
i=m.T0[z].(func(*base.Module,int32,int32)int32)(m,56,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(l0)+724)
*_i32(a,uint32(B)+24)=i
j=int32(*_u8(a,uint32(l0)+868))
if j!=0{goto o
}
k=501
p:Fn13253(m,i,0,k,j)
a=m.M
C=m.ExcPending
if C==0{goto e
}
a:return 0
o:k=8150
goto p
f:E=Fn11413(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
n=150
b=E
goto g
h:base.MemoryCopy(m,o,l2,e)
goto i
j:K=Fn11413(m,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
q=150
c=K
goto k
l:base.MemoryCopy(m,r,l3,f)
goto m
n:Fn38023(m,b)
a=m.M
h=g
goto b
}
func Fn11051(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,R,S,T,v,U,w,g,x,c,V,W,b,y,z,X int32
var n,Y,A,o,B,h,i,C,Z,aa,D,p,E,q,j,F int32
var ab,ac,G,ad,H,ae,I,J,k,af,K,r,l,d,ag,ah int32
var L,ai,aj,ak,al,am,an,ao,N,ap,aq,ar,e,as,O,at int32
var au,av,aw,s,ax,ay,P,az int32
var aA,f,Q,aB,aC,t,aD,aE,aF int64
_,_,_=am,aq,aB
u=0
R=m.G0
S=m.G4
if R-S<65536{goto l
}
T=m.G0
m.G0=T-32
v= *_i32(a,uint32(l1)+20)
if v!=0{goto m
}
n:az=m.G0
m.G0=az+32
return
l:base.Wasm_trap_unreachable()
for{}
m:U= *_i32(a,uint32(l1)+16)
w=u
g=u
x=v
c=U
o:V=int32(*_u8(a,uint32(l1)+8))
if V&4!=0{goto p
}
W= *_i32(a,uint32(c)+24)
aA= *_i64(a,uint32(c)+16)
b=W
y=g
f=aA
z=c+32
q:X=int32(*_u8(a,uint32(c)+8))
switch X{case 0:goto a
default:case 7:goto r
}
c:ah=int32(*_u8(a,uint32(c)+9))
if ah!=0{goto s
}
t:if b!=0{goto u
}
aq=Fn13303(m,l0,f,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
a:P=x-1
if P!=0{w=b
g=y
x=P
c=z
goto o
}
goto n
p:b=w
y=g+1
f=base.I64_extend_i32_u(g)
z=c+16
goto q
v:e= *_i32(a,uint32(d))
as= *_i32(a,uint32(e))
if uint32(as)<2{goto w
}
O=Fn13279(m,e)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=O
au=int32(*_u8(a,uint32(e)+4))
if au&64!=0{s=O
goto f
}
av= *_i32(a,uint32(e))
*_i32(a,uint32(e))=av-1
aw= *_i32(a,uint32(d))
s=aw
f:ax= *_i32(a,uint32(c))
Fn11051(m,s,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
goto a
r:if b!=0{goto x
}
F=0
ab=int32(*_u8(a,uint32(l0)+8))
if ab&4!=0{goto y
}
H= *_i32(a,uint32(l0)+16)
ae= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H+(ae|base.I32_wrap_i64(f))<<2))
if I== -1{r=F
goto d
}
J=I
z:k=J+H
aF= *_i64(a,uint32(k)+16)
if aF!=f{goto g
}
af= *_i32(a,uint32(k)+24)
if af!=0{goto g
}
l=k
h:if l==0{goto c
}
d=l
A:ag=int32(*_u8(a,uint32(d)+8))
if ag==7{goto v
}
goto c
x:Q= *_i64(a,uint32(b)+8)
if Q==0{goto B
}
t=Q
C:n= *_i32(a,uint32(l0)+16)
Y= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(n+(Y|base.I32_wrap_i64(t))<<2))
if A== -1{goto D
}
o=A+n
B= *_i32(a,uint32(o)+24)
if B==b{q=o
goto i
}
h=o
i=B
E:aD= *_i64(a,uint32(h)+16)
if aD!=t{goto e
}
if i==0{goto e
}
C= *_i32(a,uint32(i)+16)
Z= *_i32(a,uint32(b)+16)
if C!=Z{goto e
}
aa=Fn37983(m,i+20,b+20,C)
a=m.M
if aa==0{q=h
goto i
}
e:D= *_i32(a,uint32(h)+12)
if D== -1{goto F
}
p=D+n
E= *_i32(a,uint32(p)+24)
if E!=b{h=p
i=E
goto E
}
q=p
i:j=q
j:if j!=0{d=j
goto A
}
goto c
B:aB=Fn13772(m,b)
a=m.M
aC= *_i64(a,uint32(b)+8)
t=aC
goto C
D:j=0
goto j
F:j=0
goto j
d:l=r
goto h
y:aE=int64(*_u32(a,uint32(l0)+20))
if uint64(f)<uint64(aE){goto G
}
H:l=0
goto h
G:ac= *_i32(a,uint32(l0)+16)
G=ac+base.I32_wrap_i64(f)<<4
ad=int32(*_u8(a,uint32(G)+8))
if ad!=0{r=G
goto d
}
goto H
I:r=F
goto d
g:K= *_i32(a,uint32(k)+12)
if K!= -1{J=K
goto z
}
goto I
s:L= *_i32(a,uint32(c))
ai= *_i32(a,uint32(L))
*_i32(a,uint32(L))=ai+1
goto t
u:if l0!=28089216{goto k
}
aj= *_i32(a,uint32(b)+16)
if aj!=7{goto k
}
ak= *_i32(a,uint32(b)+20)
al= *_i32(a,uint32(b+23))
if ak^1112493127|(al^1397506370)==0{goto J
}
k:am=Fn13286(m,l0,b,c)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
goto a
J:ao=int32(*_u8(a,uint32(c)+9))
if ao==0{goto a
}
N= *_i32(a,uint32(c))
ap= *_i32(a,uint32(N))
*_i32(a,uint32(N))=ap-1
goto a
b:return
w:s=e
goto f
}
func Fn11057(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,d,F,G,v,j,k,l,H,e,f,n,o,g,p,q int32
var w,x,y,r,I,c,z,J,s,K,h,i,t,A,L,B int32
var C,D,E,u,N int32
b=l1
f:d=int32(*_u8(a,uint32(b)))
if uint32(d-9)<5{goto b
}
switch d{case 0:goto g
default:case 32:goto b
case 34,39:goto h
}
c=1
z=d
i:switch z&255{case 0,9,10,11,12,13,32:goto j
default:}
J=int32(*_u8(a,uint32(b+c)))
c=c+1
z=J
goto i
h:v=1
j=b+v
k=Fn37997(m,j)
a=m.M
l=Fn11462(m,k+v)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if k==0{r=l
goto c
}
e=l
f=0
k:n=int32(*_u8(a,uint32(f+j)))
if n==d{r=e
goto c
}
if n==92{goto l
}
m:p=n
q=f
d: *_u8(a,uint32(e))=uint8(p)
w=1
x=e+w
y=q+w
if uint32(y)<uint32(k){e=x
f=y
goto k
}
r=x
c:I=0
*_u8(a,uint32(r))=uint8(I)
return l
g:F=Fn11471(m,9844351)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return F
b:b=b+1
goto f
a:return 0
l:o=f+1
g=int32(*_u8(a,uint32(j+o)))
if g==92{p=g
q=o
goto d
}
if d==g{p=g
q=o
goto d
}
goto m
j:s=Fn11462(m,c)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if c==1{u=s
goto e
}
h=s
i=0
n:t=int32(*_u8(a,uint32(b+i)))
if t!=92{goto o
}
A=i+1
L=int32(*_u8(a,uint32(b+A)))
if L==92{B=A
goto p
}
q:B=i
p: *_u8(a,uint32(h))=uint8(t)
C=1
D=h+C
E=B+C
if uint32(E)<uint32(c-1){h=D
i=E
goto n
}
u=D
e:N=0
*_u8(a,uint32(u))=uint8(N)
return s
o:if t!=0{goto q
}
u=h
goto e
}
func Fn11284(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,z,d,b,q,f,A,r,B,s,C,t,D,k,u,E int32
var F,l,G,H,I,J,g,h,i,K,L,N,O,P,Q,v int32
var n,e,R,S,w,o,T,U,c int32
var j,V,x,y,W,X int64
_=C
p=0
z=m.G0
d=z-16
m.G0=d
b= *_i32(a,uint32(l0)+4)
if b==p{c= -1
goto a
}
q= -1
f= *_i32(a,uint32(b))
if f==q{c=q
goto a
}
A=int32(*_u8(a,uint32(b)+4))
if A!=1{g=f
h=p
goto c
}
r=64
B=int32(*_u8(a,uint32(l0)+80))
if B&128!=0{g=f
h=r
goto c
}
j= *_i64(a,uint32(b)+8)
if j==0{goto g
}
h:s=0
*_u8(a,uint32(b)+5)=uint8(s)
C=base.B2i32(j== -1)
if j== -1{goto i
}
t=64
e:D= *_i32(a,uint32(b))
*_i32(a,uint32(d)+12)=12289
*_i32(a,uint32(d)+8)=D
if j== -1{k= -1
goto f
}
x= *_i64(a,uint32(b)+8)
if 2147482<uint64(x){k= -1
goto f
}
y=1000
W= *_i64(a,uint32(b)+16)
X=base.I64_div_s(W,y)
k=base.I32_wrap_i64(x*y+X)
f:u=Fn14047(m,d+8,1,k)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
F=int32(*_i16(a,uint32(d)+14))
if 0<u{goto j
}
l=u
k:if l==0{goto l
}
if l<0{goto m
}
n:I=int32(*_u8(a,uint32(b)+5))
if I!=0{c= -1
goto a
}
J= *_i32(a,uint32(b))
g=J
h=t
c:i=Fn14031(m,g,l1,l2,h)
a=m.M
K=m.ExcPending
if K!=0{goto d
}
if i<0{goto o
}
if i==0{goto p
}
v= *_i32(a,uint32(l0)+116)
if v==0{goto b
}
n= *_i32(a,uint32(v)+20)
if n==0{goto b
}
e= *_i32(a,uint32(n))
if e==0{goto b
}
R=int32(*_u8(a,uint32(e)+12))
if R&1==0{goto b
}
S= *_i32(a,uint32(e)+16)
w=S+i
*_i32(a,uint32(e)+16)=w
o=0
T= *_i32(a,uint32(e)+20)
Fn11210(m,n,7,o,o,o,w,T)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
b:c=i
a:m.G0=d+16
return c
g:V= *_i64(a,uint32(b)+16)
if V==0{g=f
h=r
goto c
}
goto h
i:t=s
goto e
d:return 0
j:l=F
goto k
l:G=1
*_u8(a,uint32(b)+5)=uint8(G)
c= -1
goto a
m:H= *(*int32)(unsafe.Add(a,_consts[48]))
if H==27{goto e
}
goto n
o:L= *(*int32)(unsafe.Add(a,_consts[48]))
if L==6{c=0
goto a
}
N=int32(*_u16(a,uint32(l0)+80))
O=N|8
*_u16(a,uint32(l0)+80)=uint16(O)
goto b
p:P=int32(*_u16(a,uint32(l0)+80))
Q=P|8
*_u16(a,uint32(l0)+80)=uint16(Q)
c=0
goto a
}
func Fn11390(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,k,C,c,l,D,E,F,n,o,p,q,d,G,b,r int32
var H,s,e,I,f,J,K,L,N,t,u,v,O,w,g,P int32
var x,Q,j,h,R,S,T,i,U,V,W,y,z,A int32
Fn11391(m,l0+4,l1,l2)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
k= *_i32(a,uint32(l0)+180)
if k!=0{goto g
}
h:p= *_i32(a,uint32(l0)+236)
if p!=0{goto i
}
j:return
b:return
g:C= *_i32(a,uint32(l0)+176)
c=C
l=k<<5
k:D=int32(*_u8(a,uint32(c+8)))
if D!=0{goto l
}
m:n=32
o=l-n
if o!=0{c=c+n
l=o
goto k
}
goto h
l:E= *_i32(a,uint32(c))
Fn11391(m,E,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
goto m
i:q= *_i32(a,uint32(l0)+232)
d=q
n:G=int32(*_u8(a,uint32(d)+8))
switch G{case 0,14:goto e
default:}
b= *_i32(a,uint32(d))
r= *_i32(a,uint32(b)+68)
if r!=0{goto o
}
f:v= *_i32(a,uint32(b)+124)
if v==0{goto e
}
O= *_i32(a,uint32(b)+120)
w=v<<5
g=O
p:P=int32(*_u8(a,uint32(g+8)))
if P==0{goto a
}
x= *_i32(a,uint32(g))
Q= *_i32(a,uint32(x)+20)
if Q!=b{goto a
}
j= *_i32(a,uint32(x)+36)
if j==0{goto a
}
h= *_i32(a,uint32(j))
if h==0{goto d
}
R= *_i32(a,uint32(h)+12)
if R!=b{goto d
}
S=int32(*_u8(a,uint32(h)+6))
if S&16!=0{goto d
}
Fn11391(m,h,l1,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
d:i= *_i32(a,uint32(j)+4)
if i==0{goto a
}
U= *_i32(a,uint32(i)+12)
if U!=b{goto a
}
V=int32(*_u8(a,uint32(i)+6))
if V&16!=0{goto a
}
Fn11391(m,i,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
a:y=32
z=w-y
if z!=0{w=z
g=g+y
goto p
}
e:A=d+32
if A!=q+p<<5{d=A
goto n
}
goto j
o:H= *_i32(a,uint32(b)+64)
s=r<<5
e=H
q:I=int32(*_u8(a,uint32(e+8)))
if I==0{goto c
}
f= *_i32(a,uint32(e))
J= *_i32(a,uint32(f)+12)
if J!=b{goto c
}
K=int32(*_u8(a,uint32(f)))
if K!=2{goto c
}
L= *_i32(a,uint32(f)+4)
if L&1048640!=0{goto c
}
Fn11391(m,f,l1,l2)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
c:t=32
u=s-t
if u!=0{s=u
e=e+t
goto q
}
goto f
goto f
}
func Fn11677(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,z,A,B,C,D,b,c,d,E,e,F,f,G,H,I int32
var g,t,J,K,L,N,u,O,v,P,h,Q,i,R,j,S int32
var T,U,k,w,V,W,X,Y,l,n,o,Z,p,aa,q,ab int32
var ac,ad,r,x,ae,af,ag,ah,y,ai,aj int32
_,_,_=G,S,ab
s=0
z=m.G0
A=m.G4
if z-A<65536{goto c
}
B=m.G0
m.G0=B-32
C=int32(*_u16(a,uint32(l1)))
switch C-144{case 0:goto d
case 1:goto e
default:}
v=1
P=int32(*_u8(a,uint32(l1)+3))
if P&v!=0{goto f
}
g:Fn11685(m,l0,l1,l2)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:aj=m.G0
m.G0=aj+32
return
c:base.Wasm_trap_unreachable()
for{}
d:Y= *_i32(a,uint32(l1)+8)
if Y==0{goto b
}
l=l1+12
n=s
h:if n!=0{goto i
}
j:ag= *_i32(a,uint32(l))
Fn11677(m,l0,ag,l2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
y=n+1
ai= *_i32(a,uint32(l1)+8)
if uint32(y)<uint32(ai){l=l+4
n=y
goto h
}
goto b
e:D= *_i32(a,uint32(l1)+8)
if D==0{goto b
}
b=l1+12
c=s
k:if c!=0{goto l
}
m:L= *_i32(a,uint32(b))
Fn11677(m,l0,L,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u=c+1
O= *_i32(a,uint32(l1)+8)
if uint32(u)<uint32(O){b=b+4
c=u
goto k
}
goto b
l:d= *_i32(a,uint32(l0))
if d==0{goto n
}
E= *_i32(a,uint32(d)+16)
e=E+1
F= *_i32(a,uint32(l0)+4)
if uint32(e)<uint32(F){g=e
t=d
goto o
}
f=e
p:G=Fn13743(m,l0,f,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0))
g=f
t=I
o:J=38
*_u8(a,uint32(g+t+19))=uint8(J)
K= *_i32(a,uint32(l0))
*_i32(a,uint32(K)+16)=g
goto m
n:f=1
goto p
a:return
f:h= *_i32(a,uint32(l0))
if h!=0{goto q
}
j=v
r:S=Fn13743(m,l0,j,0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l0))
k=j
w=U
s:V=63
*_u8(a,uint32(k+w+19))=uint8(V)
W= *_i32(a,uint32(l0))
*_i32(a,uint32(W)+16)=k
goto g
q:Q= *_i32(a,uint32(h)+16)
i=Q+1
R= *_i32(a,uint32(l0)+4)
if uint32(i)<uint32(R){k=i
w=h
goto s
}
j=i
goto r
i:o= *_i32(a,uint32(l0))
if o==0{goto t
}
Z= *_i32(a,uint32(o)+16)
p=Z+1
aa= *_i32(a,uint32(l0)+4)
if uint32(p)<uint32(aa){r=p
x=o
goto u
}
q=p
v:ab=Fn13743(m,l0,q,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0))
r=q
x=ad
u:ae=124
*_u8(a,uint32(r+x+19))=uint8(ae)
af= *_i32(a,uint32(l0))
*_i32(a,uint32(af)+16)=r
goto j
t:q=1
goto v
}
func Fn11729(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,u,v,w,x,d,y,k,z,A,B,c,C,D,E int32
var l,F,n,G,H,h,o,I,i,J,e,K,p,q,r,L int32
var j,s,N,g,O int32
var f,P,Q int64
t=m.G0
b=t-32
m.G0=b
u= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+24
v=Fn11538(m,u,8805266,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if v== -1{goto a
}
f= *_i64(a,uint32(b)+24)
if f<0{goto e
}
d= *_i32(a,uint32(l0)+32)
if d==0{goto c
}
y=int32(*_u8(a,uint32(d)+26))
if y&1==0{goto c
}
k=0
Fn13876(m,k,8925300,k)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
a:m.G0=b+32
return
b:return
e:Fn11511(m,1,9434711,0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
c:A= *(*int32)(unsafe.Add(a,_consts[70]))
B=int32(*_u8(a,uint32(A)+27))
if B&2!=0{goto f
}
P=int64(*_u32(a,uint32(d)+28))
if uint64(P)<=uint64(f){goto g
}
h= *_i32(a,uint32(d)+12)
o= *_i32(a,uint32(h)+20)
if uint64(base.I64_extend_i32_u(o))<=uint64(f){goto h
}
e=d+base.I32_wrap_i64(f)<<4+48
i:K=int32(*_u8(a,uint32(e)+8))
if K==0{goto a
}
p= *_i32(a,uint32(e)+8)
if p&65280==0{g=e
goto d
}
if p&255==10{goto j
}
j=e
k:s= *_i32(a,uint32(j))
N= *_i32(a,uint32(s))
*_i32(a,uint32(s))=N+1
g=j
d:Q= *_i64(a,uint32(g))
O= *_i32(a,uint32(g)+8)
*_i32(a,uint32(l1)+8)=O
*_i64(a,uint32(l1))=Q
goto a
f:c=Fn12010(m)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
D= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+4)=c+20
*_i32(a,uint32(b))=D
Fn13876(m,0,8409371,b)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
l= *_i32(a,uint32(c)+4)
if l&64!=0{goto a
}
F= *_i32(a,uint32(c))
n=F-1
*_i32(a,uint32(c))=n
if n!=0{goto a
}
if l&128!=0{goto l
}
Fn11415(m,c)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
goto a
l:Fn38023(m,c)
a=m.M
goto a
g:Fn11511(m,1,8721389,0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
goto a
h:I= *_i32(a,uint32(h)+60)
i=4
J= *_i32(a,uint32(h)+44)
e=d+I<<(uint(i)%32)+J<<(uint(i)%32)+(base.I32_wrap_i64(f)-o)<<(uint(i)%32)+48
goto i
j:q= *_i32(a,uint32(e))
r=q+8
L=int32(*_u8(a,uint32(q)+17))
if L==0{g=r
goto d
}
j=r
goto k
}
func Fn11745(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var g,w,S,h,T,U,x,y,V,d,z,A,B,C,W,X int32
var Y,D,Z,aa,E,ab,ac,ad,ae,c,i,j,af,F,k,l int32
var n,G,H,I,o,J,p,b,ag,ah,K,ai,q,r,L,N int32
var O,e,P,f,Q,R,s,t,u,v,aj int32
g=0
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto l
}
h=l0- -64
T=int32(*_u8(a,uint32(l0)+72))
if T==6{goto m
}
x=2
y=Fn11520(m,h,x)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if y!=0{d=y
goto e
}
s=h
t=9
u=4
v=x
f:Fn11503(m,t,v,0,u,s)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return
l:Fn11502(m,2,3)
a=m.M
S=m.ExcPending
if S==0{s=g
t=1
u=g
v=g
goto f
}
a:return
e:if w!=2{goto n
}
if l2==0{goto b
}
g:X=int32(*_u8(a,uint32(l0)+56))
if X!=6{goto b
}
Y= *_i32(a,uint32(l0)+48)
D=Fn12028(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if D!=0{c=D
goto h
}
*_i32(a,uint32(l1)+8)=2
return
m:U= *_i32(a,uint32(h))
d=U
goto e
i:return
h:if l2!=0{goto c
}
i= *_i32(a,uint32(c)+4)
if d!=i{goto o
}
p: *_i32(a,uint32(l1)+8)=3
return
b:aa=int32(*_u8(a,uint32(l0)+56))
switch aa-6{case 0:goto q
default:case 2:goto r
}
*_i32(a,uint32(l1)+8)=2
return
n:z=int32(*_u8(a,uint32(l0)+88))
if z==3{goto g
}
if z==2{goto b
}
A=3
B=l0+80
C=Fn11523(m,B,A)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
switch C{case 0:goto b
default:goto g
case 2:s=B
t=9
u=C
v=A
goto f
}
r:ad= *_i32(a,uint32(l0)+48)
ae= *_i32(a,uint32(ad)+16)
c=ae
goto h
q:if l2!=0{goto s
}
E=8905499
t:Fn13870(m,8192,E,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[12]))
if ac!=0{goto i
}
*_i32(a,uint32(l1)+8)=2
return
s:E=8905432
goto t
c:b=Fn12027(m,d,0,128)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if b==0{goto u
}
if l2==0{goto j
}
if c!=b{goto j
}
*_i32(a,uint32(l1)+8)=2
return
o:j= *_i32(a,uint32(i)+16)
af= *_i32(a,uint32(d)+16)
if j!=af{goto c
}
F=20
k=0
if j==k{p=k
goto k
}
l=i+F
n=d+F
G=j
v:H=int32(*_u8(a,uint32(l)))
I=int32(*_u8(a,uint32(n)))
if H==I{goto w
}
p=H-I
k:if p!=0{goto c
}
goto p
w:o=1
J=G-o
if J!=0{l=l+o
n=n+o
G=J
goto v
}
p=k
goto k
u: *_i32(a,uint32(l1)+8)=2
return
j:if c!=b{goto x
}
y:R=3
z: *_i32(a,uint32(l1)+8)=R
goto i
x:ah=int32(*_u8(a,uint32(b)+16))
if ah&1!=0{goto A
}
O=c
B:e= *_i32(a,uint32(O)+8)
P=base.B2i32(e==b)
if e==b{f=P
goto d
}
if e!=0{O=e
goto B
}
f=P
d:Q=f
C:if Q==0{R=2
goto z
}
goto y
A:K= *_i32(a,uint32(c)+312)
if K==0{goto D
}
ai= *_i32(a,uint32(c)+328)
q=ai
r=K-1
E:L= *_i32(a,uint32(q))
N=base.B2i32(L==b)
if L==b{f=N
goto d
}
if r!=0{q=q+4
r=r-1
goto E
}
f=N
goto d
D:Q=0
goto C
}
func Fn11848(m*base.Module,l0 int32,l1 int32){a:=m.M
var p,b,c,q,r,s,g,t,u,d,v,h,w,x,i,j int32
var y,z,k,l,e,f,A,B,C,n,D,E,o,F,G int32
_=A
p=m.G0
b=p-80
m.G0=b
c= *_i32(a,uint32(l1)+8)
if c&33554431==0{goto b
}
if c&16384!=0{goto c
}
if c&131072!=0{goto d
}
if l0==0{goto e
}
if c&114687==1022{goto f
}
h=0
g:if h!=0{goto b
}
if l0!=0{goto h
}
f=0
A=Fn11847(m,f,124,f,f)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b:m.G0=b+80
return
i: *_i32(a,uint32(b)+16)=d
Fn13872(m,64,9543637,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:E= *(*int32)(unsafe.Add(a,_consts[71]))
if E!=0{goto j
}
o=8721985
k: *_i32(a,uint32(b)+32)=o
Fn13872(m,64,8708916,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:C= *(*int32)(unsafe.Add(a,_consts[71]))
if C!=0{goto m
}
n=8721985
n: *_i32(a,uint32(b)+48)=n
Fn13872(m,64,9543731,b+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:if l0==0{goto b
}
q=int32(*_u8(a,uint32(l0)))
if q==1{goto o
}
p:s= *(*int32)(unsafe.Add(a,_consts[71]))
if s!=0{goto q
}
g=8721985
r: *_i32(a,uint32(b)+64)=g
Fn13872(m,64,8884750,b- -64)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:r=int32(*_u8(a,uint32(l0)+16))
if r==1{goto l
}
goto p
q:g=9001613
goto r
a:return
e:u= *(*int32)(unsafe.Add(a,_consts[71]))
if u!=0{goto s
}
d=8721985
t:if c&2!=0{goto i
}
*_i32(a,uint32(b))=d
Fn13872(m,64,8884708,b)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:d=9001613
goto t
f:h=l0
goto g
h:w=int32(*_u8(a,uint32(l0)))
if w==1{goto u
}
v:i=0
j=Fn11847(m,i,124,l0,i)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l0)))
if z!=1{goto b
}
k=2
*_u8(a,uint32(j)+27)=uint8(k)
l= *(*int32)(unsafe.Add(a,_consts[72]))
e= *_i32(a,uint32(l)+44)
*_i32(a,uint32(l)+44)=e+1
*_u8(a,uint32(l0))=uint8(k)
*_i32(a,uint32(l0)+8)=e
*_i32(a,uint32(j)+12)=e
goto b
u:x=int32(*_u8(a,uint32(l0)+16))
if int32(uint32(c)>>(uint(x)%32))&1!=0{goto b
}
goto v
m:n=9001613
goto n
j:o=9001613
goto k
}
func Fn12611(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,b,n,o,p,x,y,h,q,z,A,f,B,r int32
var C,d,i,c,D,E,j,F,G,H,e,I,J,g,K,L int32
var N,O,P,k,s,l,Q,R,S,T,t,U,V int32
var W int64
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
b=w-16
m.G0=b
*_i32(a,uint32(l0))=l1
n= *_i32(a,uint32(l1)+8)
o=l0+n
p=int32(*_u8(a,uint32(o)+8))
if p==0{goto f
}
h=o
q=p
g:z= *_i32(a,uint32(l1)+16)
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=0
*_i64(a,uint32(b))=0
f= *_i32(a,uint32(l0)+16)
if q&255==6{goto h
}
r=Fn13655(m,h)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
d=r
i=r
i:c=l0+A
D= *_i32(a,uint32(f)+20)
E= *_i32(a,uint32(D)+36)
j=m.T0[E].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,i,1,b)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
if j==0{goto j
}
P=int32(*_u8(a,uint32(j)+8))
if P!=15{k=j
goto d
}
*_i32(a,uint32(c)+8)=15
a:if d==0{goto c
}
S=int32(*_u8(a,uint32(d)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(d))
t=T-1
*_i32(a,uint32(d))=t
if t!=0{goto c
}
Fn11415(m,d)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
c:V= *_i32(a,uint32(l0))
m.G0=b+16
return V+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,n,l0)
a=m.M
x=m.ExcPending
if x==0{y=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
h=28089048
q=y
goto g
}
b:return 0
h:B= *_i32(a,uint32(h))
d=0
i=B
goto i
d: *_i32(a,uint32(c)+8)=12
*_i32(a,uint32(c))=k
s=z&3
if s==0{goto a
}
l= *_i32(a,uint32(b)+8)
if l==0{goto a
}
Q= *_i32(a,uint32(l)+28)
if Q&33554431==0{goto a
}
Fn12089(m,c,k,l,s)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto a
j:G= *_i32(a,uint32(f)+20)
H= *_i32(a,uint32(G)+20)
e=m.T0[H].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,f,i,1,b,c)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if c==e{goto k
}
O= *(*int32)(unsafe.Add(a,_consts[12]))
if O==0{k=e
goto d
}
*_i32(a,uint32(c)+8)=15
goto a
k:J=int32(*_u8(a,uint32(e)+8))
if J!=10{goto a
}
g= *_i32(a,uint32(e))
K= *_i32(a,uint32(g))
if K!=1{goto a
}
W= *_i64(a,uint32(g)+8)
L= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=L
*_i64(a,uint32(e))=W
Fn11458(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
goto a
}
func Fn12853(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,u,v,b,k,w,e,l,n,x,y,d,o,p,z,q int32
var g,A,B,C,D,h,E,F,G,c,i,H,I,f,J,K int32
var L,N,j,O,P,r,Q,R,S,T,s,U,V int32
t=m.G0
u=m.G4
if t-u<65536{goto e
}
v=m.G0
b=v-16
m.G0=b
*_i32(a,uint32(l0))=l1
k=0
*_i32(a,uint32(b)+8)=k
*_i64(a,uint32(b))=0
w= *_i32(a,uint32(l1)+4)
e=l0+w
l= *_i32(a,uint32(l1)+8)
n=l0+l
x=int32(*_u8(a,uint32(n)+8))
if x==k{goto f
}
d=n
g:o=int32(*_u8(a,uint32(e)+8))
if o!=8{goto h
}
q=e
i:g= *_i32(a,uint32(q))
A=int32(*_u8(a,uint32(d)+8))
if A!=6{goto j
}
B= *_i32(a,uint32(d))
c=0
i=B
k:H= *_i32(a,uint32(g)+20)
I= *_i32(a,uint32(H)+36)
f=m.T0[I].(func(*base.Module,int32,int32,int32,int32)int32)(m,g,i,2,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if f!=0{goto l
}
Fn12845(m,g,i,b,l1,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c:if c==0{goto b
}
S=int32(*_u8(a,uint32(c)+4))
if S&64!=0{goto b
}
T= *_i32(a,uint32(c))
s=T-1
*_i32(a,uint32(c))=s
if s!=0{goto b
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:V= *_i32(a,uint32(l0))
m.G0=b+16
return V+28
e:base.Wasm_trap_unreachable()
for{}
f:Fn12090(m,l,l0)
a=m.M
y=m.ExcPending
if y==0{d=28089048
goto g
}
a:return 0
j:h=Fn13649(m,d)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if h!=0{c=h
i=h
goto k
}
F=int32(*_u8(a,uint32(l1)+27))
if F&6==0{goto b
}
G= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+G)+8)=0
goto b
d:Fn12307(m,e,d,l1,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m:Fn12084(m,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto d
h:switch o{case 0:goto m
default:goto d
case 10:}
p= *_i32(a,uint32(e))
z=int32(*_u8(a,uint32(p)+16))
if z!=8{goto d
}
q=p+8
goto i
l:K=int32(*_u8(a,uint32(f)+8))
if K==15{goto n
}
j= *_i32(a,uint32(b)+8)
if j==0{goto o
}
P= *_i32(a,uint32(j)+28)
if P&33554431!=0{goto p
}
r=0
q:Fn12419(m,f,r,l1,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
n:L=int32(*_u8(a,uint32(l1)+27))
if L==0{goto c
}
N= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+N)+8)=1
goto c
o:Fn12419(m,f,0,l1,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
p:r=j
goto q
}
func Fn12900(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,b,i,r,j,k,e,s,t,u,v,w,x,y,z,A int32
var B,c,C,D,E,f,F,G,g,l,H,I,J,n,o,K int32
var L,N,p int32
var h,O,q float64
var P,Q int64
_=I
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+4)
b=d
d:i=int32(*_u8(a,uint32(b)+8))
if i!=10{goto e
}
B= *_i32(a,uint32(b))
b=B+8
goto d
a:C= *(*int32)(unsafe.Add(a,_consts[12]))
if C!=0{goto f
}
if c!=0{goto g
}
p=l1+28
h:return p
i:Q= *_i64(a,uint32(b))
c=base.B2i32(Q!=0)
goto a
e:switch i-3{case 0:goto b
case 1:goto i
case 2:goto j
case 3:goto k
case 4:goto l
case 5:goto m
case 6:goto n
default:}
o:c=0
goto a
n:A= *_i32(a,uint32(b))
P= *_i64(a,uint32(A)+8)
c=base.B2i32(P!=0)
goto a
p:y=Fn13669(m,b)
a=m.M
z=m.ExcPending
if z!=0{goto c
}
c=y
goto a
b:c=1
goto a
m:v= *_i32(a,uint32(b))
w= *_i32(a,uint32(v)+20)
x= *_i32(a,uint32(w)+72)
if x!=3658{goto p
}
goto b
l:t= *_i32(a,uint32(b))
u= *_i32(a,uint32(t)+24)
c=base.B2i32(u!=0)
goto a
k:j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+16)
if 1<uint32(k){goto b
}
e=0
if k==e{c=e
goto a
}
s=int32(*_u8(a,uint32(j)+20))
if s!=48{goto b
}
c=e
goto a
j:h= *_f64(a,uint32(b))
if base.F64_ne(h,h)!=0{goto q
}
q=h
r:if base.F64_ne(q,float64(0))!=0{goto b
}
goto o
q:Fn13644(m,18)
a=m.M
r=m.ExcPending
if r==0{O= *_f64(a,uint32(b))
q=O
goto r
}
c:return 0
f:D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+D)+8)=0
E= *_i32(a,uint32(l0))
return E
g:f= *_i32(a,uint32(d))
F= *_i32(a,uint32(d)+4)
G= *_i32(a,uint32(l1)+12)
g=l0+G
l= *_i32(a,uint32(d)+8)
*_i32(a,uint32(g)+8)=l
*_i32(a,uint32(g)+4)=F
*_i32(a,uint32(g))=f
if l&65280!=0{goto s
}
t:I=27830836
J= *(*int32)(unsafe.Add(a,_consts[74]))
n=J-1
*(*int32)(unsafe.Add(a,_consts[74]))=n
o= *_i32(a,uint32(l1)+8)
if n==0{goto u
}
v:K=int32(*(*uint8)(unsafe.Add(a,_consts[75])))
if K!=1{p=o
goto h
}
L=Fn12112(m,l0,o)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
return L
s:H= *_i32(a,uint32(f))
*_i32(a,uint32(f))=H+1
goto t
u: *(*int32)(unsafe.Add(a,_consts[74]))=65536
m.Gophper.Yield(m)
a=m.M
goto v
}
func Fn12920(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,v,w,x,y,z,A,B,C,d,j,D,k,e,l,E int32
var n,f,F,o,p,q,G,H,g,r,I,c,h,J,i,K int32
var L,s,N,O,t int32
var u,P int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
v=int32(*_u8(a,uint32(b)+204))
if v&2!=0{goto d
}
Fn13803(m,b+56)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn13803(m,b+72)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(l0)+12)
B=int32(*_u8(a,uint32(A)+5))
if B&16!=0{goto e
}
e= *_i32(a,uint32(l1)+4)
l= *_i32(a,uint32(e))
E= *_i32(a,uint32(e)+4)
n= *_i32(a,uint32(e)+8)
*_i32(a,uint32(b)+64)=n
*_i32(a,uint32(b)+60)=E
*_i32(a,uint32(b)+56)=l
if n&65280==0{goto b
}
f=l
f:F= *_i32(a,uint32(f))
*_i32(a,uint32(f))=F+1
b:o= *_i32(a,uint32(l1)+8)
p=l0+o
q=int32(*_u8(a,uint32(p)+8))
if q==0{goto g
}
g=p
r=q
h:if r&255==10{goto i
}
c=g
j:h= *_i32(a,uint32(c))
J= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+80)=i
*_i32(a,uint32(b)+76)=J
*_i32(a,uint32(b)+72)=h
if i&65280!=0{goto k
}
s=i
l:if s&255!=4{goto c
}
u= *_i64(a,uint32(b)+72)
P= *_i64(a,uint32(b)+112)
if u<=P{goto c
}
*_i64(a,uint32(b)+112)=u
c:N=int32(*_u8(a,uint32(l1)+27))
if N!=0{goto m
}
*_i32(a,uint32(b)+104)=0
n: *_i32(a,uint32(l0))=l1
return 1
d:w=Fn12917(m,l0,l1)
a=m.M
x=m.ExcPending
if x==0{return w
}
a:return 0
e:Fn13870(m,8,8990232,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
d= *_i32(a,uint32(l1)+4)
j= *_i32(a,uint32(d))
D= *_i32(a,uint32(d)+4)
k= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+64)=k
*_i32(a,uint32(b)+60)=D
*_i32(a,uint32(b)+56)=j
if k&65280!=0{f=j
goto f
}
goto b
g:Fn12090(m,o,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
g=28089048
r=H
goto h
i:I= *_i32(a,uint32(g))
c=I+8
goto j
k:K= *_i32(a,uint32(h))
*_i32(a,uint32(h))=K+1
L=int32(*_u8(a,uint32(b)+80))
s=L
goto l
m:O= *_i32(a,uint32(l1)+12)
t=l0+O
*_i32(a,uint32(b)+104)=t
*_i32(a,uint32(t)+8)=1
goto n
}
func Fn13240(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var r,s,t,b,u,e,v,w,x,y,f,z,A,l,c,B int32
var C,D,E,g,F,G,n,d,H,I,J,K,h,L,N,o int32
var i,O,P,Q,R,j,S,p,T,U,k,V,W,X,Y,q int32
var Z int32
var aa,ab,ac int64
r= *_i32(a,uint32(l0)+48)
if r==0{goto b
}
U=int32(*_u8(a,uint32(l0)+204))
if U&1!=0{goto c
}
V=28090392
W= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[77]))=W
X=Fn13223(m,V,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(l1))=q
Z= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(l2))=(Z-q)>>4
return X
b:s= *_i32(a,uint32(l0)+200)
t=int32(*_u8(a,uint32(s)+6))
if t&64==0{*_i32(a,uint32(l1))=l0+56
*_i32(a,uint32(l2))=3
return 0
}
b=28090392
u= *(*int32)(unsafe.Add(a,_consts[76]))
*(*int32)(unsafe.Add(a,_consts[77]))=u
e= *(*int32)(unsafe.Add(a,_consts[77]))
v=int32(*_u8(a,uint32(l0)+65))
if v!=0{goto d
}
c=e
e:B=int32(*_u8(a,uint32(l0)+81))
if B!=0{goto f
}
d=c
g:H=int32(*_u8(a,uint32(l0)+97))
if H!=0{goto h
}
i=d
i:O= *_i32(a,uint32(l0)+200)
P= *(*int32)(unsafe.Add(a,_consts[78]))
if P==i{goto j
}
j=i
k: *_i32(a,uint32(j)+8)=776
*_i32(a,uint32(j))=O-48
S= *(*int32)(unsafe.Add(a,_consts[77]))
*(*int32)(unsafe.Add(a,_consts[77]))=S+16
p= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(l1))=p
T= *(*int32)(unsafe.Add(a,_consts[77]))
*_i32(a,uint32(l2))=(T-p)>>4
return 0
d:w= *(*int32)(unsafe.Add(a,_consts[78]))
if w==e{goto l
}
f=e
m:aa= *_i64(a,uint32(l0)+56)
z= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(f)+8)=z
*_i64(a,uint32(f))=aa
A= *(*int32)(unsafe.Add(a,_consts[77]))
l=A+16
*(*int32)(unsafe.Add(a,_consts[77]))=l
c=l
goto e
l:Fn13218(m,b)
a=m.M
x=m.ExcPending
if x==0{y= *(*int32)(unsafe.Add(a,_consts[77]))
f=y
goto m
}
a:return 0
f:C= *(*int32)(unsafe.Add(a,_consts[78]))
if C==c{goto n
}
g=c
o:ab= *_i64(a,uint32(l0)+72)
F= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(g)+8)=F
*_i64(a,uint32(g))=ab
G= *(*int32)(unsafe.Add(a,_consts[77]))
n=G+16
*(*int32)(unsafe.Add(a,_consts[77]))=n
d=n
goto g
n:Fn13218(m,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[77]))
g=E
goto o
h:I= *(*int32)(unsafe.Add(a,_consts[78]))
if I==d{goto p
}
h=d
q:ac= *_i64(a,uint32(l0)+88)
L= *_i32(a,uint32(l0)+96)
*_i32(a,uint32(h)+8)=L
*_i64(a,uint32(h))=ac
N= *(*int32)(unsafe.Add(a,_consts[77]))
o=N+16
*(*int32)(unsafe.Add(a,_consts[77]))=o
i=o
goto i
p:Fn13218(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *(*int32)(unsafe.Add(a,_consts[77]))
h=K
goto q
j:Fn13218(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *(*int32)(unsafe.Add(a,_consts[77]))
j=R
goto k
c:k=0
*_i32(a,uint32(l1))=k
*_i32(a,uint32(l2))=k
return k
}
func Fn13251(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,S,T,U,V,W,X,Y,Z,e,w,c,aa,x,ab int64
var y,ac,z,ad,A,ae,B,af,C,ag,g,ah int64
var b,D,E,F,G,h,d,H,i,j,k,l,n,I,J,ai int32
var K,L,f,o,aj,p,q,r,N,O,P,s,Q,t,R int32
u=5381
if 8<=uint32(l2){goto i
}
d=l1
c=u
H=l2
j:switch H-1{case 0:I=d
C=c
goto b
case 1:n=d
B=c
goto c
case 2:l=d
A=c
goto d
case 3:k=d
z=c
goto e
case 4:j=d
y=c
goto f
case 5:i=d
x=c
goto g
case 6:goto k
default:g=c
}
l:J= *_i32(a,uint32(l0)+16)
ai= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(J+(ai|base.I32_wrap_i64(g))<<2))
if K!= -1{goto m
}
n:return 0
i:b=l1
v=u
D=l2
o:E=7
S=int64(*_i8(a,uint32(b+E)))
T=int64(*_i8(a,uint32(b+6)))
U=int64(*_i8(a,uint32(b+5)))
V=int64(*_i8(a,uint32(b+4)))
W=int64(*_i8(a,uint32(b+3)))
X=int64(*_i8(a,uint32(b+2)))
Y=int64(*_i8(a,uint32(b+1)))
Z=int64(*_i8(a,uint32(b)))
e=33
w=S+(T+(U+(V+(W+(X+(Y+(Z+v*e)*e)*e)*e)*e)*e)*e)*e
F=8
G=b+F
h=D-F
if uint32(E)<uint32(h){b=G
v=w
D=h
goto o
}
d=G
c=w
H=h
goto j
b:ag=int64(*_i8(a,uint32(I)))
g=ag+C*33
goto l
c:af=int64(*_i8(a,uint32(n)))
I=n+1
C=af+B*33
goto b
d:ae=int64(*_i8(a,uint32(l)))
n=l+1
B=ae+A*33
goto c
e:ad=int64(*_i8(a,uint32(k)))
l=k+1
A=ad+z*33
goto d
f:ac=int64(*_i8(a,uint32(j)))
k=j+1
z=ac+y*33
goto e
g:ab=int64(*_i8(a,uint32(i)))
j=i+1
y=ab+x*33
goto f
k:aa=int64(*_i8(a,uint32(d)))
i=d+1
x=aa+c*33
goto g
m:L=K
p:f=L+J
ah= *_i64(a,uint32(f)+16)
if ah!=g|int64(-9223372036854775807-1){goto a
}
o= *_i32(a,uint32(f)+24)
if o==0{goto a
}
aj= *_i32(a,uint32(o)+16)
if aj!=l2{goto a
}
p=0
if l2==p{t=p
goto h
}
q=o+20
r=l1
N=l2
q:O=int32(*_u8(a,uint32(q)))
P=int32(*_u8(a,uint32(r)))
if O==P{goto r
}
t=O-P
h:if t==0{return f
}
a:R= *_i32(a,uint32(f)+12)
if R!= -1{L=R
goto p
}
goto n
r:s=1
Q=N-s
if Q!=0{q=q+s
r=r+s
N=Q
goto q
}
t=p
goto h
}
func Fn13267(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b1,U,b2,V,b3,b4,b5,b6,b7,b8,b9,J,ca,aB,W,aC int32
var X,c,k,aD,cb,aE,aF,aG,cc,aH,aI,aJ,v,Y,cd,aK int32
var ce,cf,Z,cg,ch,aL,ci,aM,aN,cj,aO,ck,aP,aa,ab,aQ int32
var aR,cl,aS,K,aT,cm,aU,aV,aW,aX,d,cn,co,cp,cq,aY int32
var cr,aZ,a0,cs,w,x,ct,a1,L,a2,a3,cu,cv,a4,cw,cx int32
var cy,a5,cz,cA,N,a6,ac,cB,cC,a7,cD,cE,cF,ad,ae,a8 int32
var cG,b,e,y,cH,a9,l,af,ba,n,i,bb,cI,cJ,bc,cK int32
var cL,cM,bd,cN,ag,ah,be,bf,bg,z,ai,bh,bi,cO,cP,aj int32
var bj,bk,bl,bm,ak,o,A,cQ,al,bn,bo,B,cR,am,bp,bq int32
var an,br,ao,bs,j,C,bt,D,f,p,bu,cS,cT,bv,cU,cV int32
var cW,bw,cX,g,O,E,ap,bx,by,aq,cY,bz,F,cZ,c0,c1 int32
var P,q,c2,bA,c3,c4,bB,c5,bC,h,ar,c6,as,bD,bE,at int32
var Q,G,r,c7,au,bF,bG,H,c8,av,bH,bI,aw,bJ,bK,R int32
var s,bL,bM,bN,ax,bO,ay,bP,I,S,c9,bQ,t,az,bR,bS int32
var da,db,dc,bT,u,dd,bU,de,df,bV,dg,bW int32
var bX,T,dh,di,aA,bY,dj,dk,bZ,dl,b0 int64
b1= *_i32(a,uint32(l0)+28)
U=b1*40
b2= *_i32(a,uint32(l0)+12)
V= *_i32(a,uint32(l0)+16)
b3=int32(*_u8(a,uint32(l0)+4))
if b3&128!=0{goto r
}
if l1!=0{goto s
}
b8=Fn11462(m,U)
a=m.M
b9=m.ExcPending
if b9!=0{goto b
}
J=b8
f:if J==0{goto t
}
ca= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(l0)+8)=ca& -5
aB= *_i32(a,uint32(l0)+28)
W=J+aB<<3
*_i32(a,uint32(l0)+16)=W
aC=0
*_i32(a,uint32(l0)+12)=aC-aB<<1
X= *_i32(a,uint32(l0)+20)
if X==aC{goto g
}
if X==1{goto u
}
bX=base.I64_extend_i32_u(X)
c=W
k=V
T=0
v:aD=8
cb= *_i32(a,uint32(k+aD))
dh= *_i64(a,uint32(k))
aE=24
aF=0
*_i32(a,uint32(c+aE))=aF
aG=16
*_i64(a,uint32(c+aG))=T
*_i32(a,uint32(c+aD))=cb
*_i64(a,uint32(c))=dh
di= *_i64(a,uint32(k+aG))
cc= *_i32(a,uint32(k+aE))
*_i32(a,uint32(c+56))=aF
*_i64(a,uint32(c+48))=T+1
*_i32(a,uint32(c+40))=cc
aH=32
*_i64(a,uint32(c+aH))=di
aI=k+aH
aJ=c- -64
aA=T+2
if aA!=bX&4294967294{c=aJ
k=aI
T=aA
goto v
}
if bX&1==0{goto g
}
v=aJ
Y=aI
bY=aA
w:dj= *_i64(a,uint32(Y))
cd= *_i32(a,uint32(Y)+8)
*_i32(a,uint32(v)+24)=0
*_i64(a,uint32(v)+16)=bY
*_i32(a,uint32(v)+8)=cd
*_i64(a,uint32(v))=dj
g:aK=V+b2<<2
ce=int32(*_u8(a,uint32(l0)+4))
if ce&128!=0{goto x
}
Fn11415(m,aK)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
y:Z=0
cg= *_i32(a,uint32(l0)+24)
if cg==Z{goto z
}
cr= *_i32(a,uint32(l0)+12)
aZ=cr<<2
a0=0-aZ
if a0!=0{goto A
}
B:w= *_i32(a,uint32(l0)+16)
x= *_i32(a,uint32(l0)+20)
ct= *_i32(a,uint32(l0)+24)
if x==ct{goto C
}
cA=int32(*_u8(a,uint32(w)+8))
if cA==0{goto D
}
N=0
a6=Z
E:ac=N+w
cB= *_i32(a,uint32(l0)+12)
cC= *_i32(a,uint32(ac+16))
a7=(cB|cC)<<2
cD= *_i32(a,uint32(l0)+16)
cE= *_i32(a,uint32(a7+cD))
*_i32(a,uint32(ac+12))=cE
cF= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cF+a7))=N
ad=a6+1
ae= *_i32(a,uint32(l0)+20)
if uint32(ae)<=uint32(ad){goto F
}
a8=N+32
cG=int32(*_u8(a,uint32(ac+40)))
if cG!=0{N=a8
a6=ad
goto E
}
b=ae
e=ad
y=a8+w
G:cH=int32(*_u8(a,uint32(l0)+10))
if cH==0{goto H
}
bg= *(*int32)(unsafe.Add(a,_consts[79]))
if bg==0{ao=b
goto h
}
z= *(*int32)(unsafe.Add(a,_consts[80]))
ai=12
bh=bg*ai
bi=bh-ai
cO=base.I32_div_u_s(bi,ai)
if cO&1==0{goto I
}
bm=z
ak=b
J:if uint32(bi)<12{ao=ak
goto h
}
o=bm
A=ak
K:cQ= *_i32(a,uint32(o))
if l0==cQ{goto L
}
B=A
M:cR= *_i32(a,uint32(o+12))
if l0==cR{goto N
}
an=B
O:br=o+24
if br!=z+bh{o=br
A=an
goto K
}
ao=an
h:bs=e+1
if uint32(b)<=uint32(bs){I=e
goto c
}
j=y
C=bs
bt=b
D=ao
f=e
p=y
P:bu= *_i32(a,uint32(p)+40)
if bu!=0{goto Q
}
bN=j
ax=bt
bO=D
ay=f
R:bP=C+1
if uint32(bP)<uint32(ax){j=bN
C=bP
bt=ax
D=bO
f=ay
p=p+32
goto P
}
I=ay
c: *_i32(a,uint32(l0)+20)=I
S=I
S:c9=int32(*_u8(a,uint32(l0)+10))
if c9==0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[79]))
if bQ==0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[80]))
az=12
bR=bQ*az
bS=bR-az
da=base.I32_div_u_s(bS,az)
if da&1==0{goto T
}
bT=t
U:if uint32(bS)<12{goto a
}
u=bT
V:dd= *_i32(a,uint32(u))
if dd!=l0{goto i
}
bU=u+4
de= *_i32(a,uint32(bU))
if de!=x{goto i
}
*_i32(a,uint32(bU))=S
i:df= *_i32(a,uint32(u+12))
if df!=l0{goto j
}
bV=u+16
dg= *_i32(a,uint32(bV))
if dg!=x{goto j
}
*_i32(a,uint32(bV))=S
j:bW=u+24
if bW!=t+bR{u=bW
goto V
}
a:return 0
r:b4=Fn11413(m,U)
a=m.M
b5=m.ExcPending
if b5==0{J=b4
goto f
}
b:return 0
s:b6=Fn11474(m,U)
a=m.M
b7=m.ExcPending
if b7!=0{goto b
}
J=b6
goto f
t:return-1
u:v=W
Y=V
bY=0
goto w
x:Fn38023(m,aK)
a=m.M
goto y
z:ch=int32(*_u8(a,uint32(l0)+8))
if ch&8!=0{goto a
}
aL=0
*_i32(a,uint32(l0)+20)=aL
ci= *_i32(a,uint32(l0)+12)
aM=ci<<2
aN=aL-aM
if aN!=0{goto W
}
X:aO=0
*_i32(a,uint32(l0)+32)=aO
ck=int32(*_u8(a,uint32(l0)+10))
if ck==aO{goto a
}
aP= *(*int32)(unsafe.Add(a,_consts[79]))
if aP==0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[80]))
ab=12
aQ=aP*ab
aR=aQ-ab
cl=base.I32_div_u_s(aR,ab)
aS=(cl+1)&3
if aS!=0{goto Y
}
aX=aa
Z:if uint32(aR)<36{goto a
}
d=aX
aa:cn= *_i32(a,uint32(d))
if l0==cn{goto ab
}
ac:co= *_i32(a,uint32(d+12))
if l0==co{goto ad
}
ae:cp= *_i32(a,uint32(d+24))
if l0==cp{goto af
}
ag:cq= *_i32(a,uint32(d+36))
if l0==cq{goto ah
}
ai:aY=d+48
if aY!=aQ+aa{d=aY
goto aa
}
goto a
W:cj= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cj+aM,int32(255),aN)
goto X
Y:K=aa
aT=aS*12
aj:cm= *_i32(a,uint32(K))
if l0==cm{goto ak
}
al:aU=12
aV=K+aU
aW=aT-aU
if aW!=0{K=aV
aT=aW
goto aj
}
aX=aV
goto Z
ak: *_i32(a,uint32(K+4))=0
goto al
ab: *_i32(a,uint32(d+4))=0
goto ac
ad: *_i32(a,uint32(d+16))=0
goto ae
af: *_i32(a,uint32(d+28))=0
goto ag
ah: *_i32(a,uint32(d+40))=0
goto ai
A:cs= *_i32(a,uint32(l0)+16)
base.MemoryFill(m,cs+aZ,int32(255),a0)
goto B
C:a1=0
L=a1
a2=a1
am:a3=L+w
cu= *_i32(a,uint32(l0)+12)
cv= *_i32(a,uint32(a3+16))
a4=(cu|cv)<<2
cw= *_i32(a,uint32(l0)+16)
cx= *_i32(a,uint32(a4+cw))
*_i32(a,uint32(a3+12))=cx
cy= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cy+a4))=L
a5=a2+1
cz= *_i32(a,uint32(l0)+20)
if uint32(a5)<uint32(cz){L=L+32
a2=a5
goto am
}
goto a
F:S=ae
goto S
D:b=x
e=Z
y=w
goto G
H:a9=e+1
if uint32(b)<=uint32(a9){I=e
goto c
}
l=y+32
af=a9
ba=b
n=e
i=y
an:bb= *_i32(a,uint32(l+8))
if bb!=0{goto ao
}
ag=ba
ah=n
be=i
ap:bf=af+1
if uint32(bf)<uint32(ag){l=l+32
af=bf
ba=ag
n=ah
i=be
goto an
}
I=ah
goto c
ao:dk= *_i64(a,uint32(l))
*_i32(a,uint32(i)+8)=bb
*_i64(a,uint32(i))=dk
bZ= *_i64(a,uint32(l+16))
*_i64(a,uint32(i)+16)=bZ
cI= *_i32(a,uint32(l+24))
*_i32(a,uint32(i)+24)=cI
cJ= *_i32(a,uint32(l0)+12)
bc=(cJ|base.I32_wrap_i64(bZ))<<2
cK= *_i32(a,uint32(l0)+16)
cL= *_i32(a,uint32(bc+cK))
*_i32(a,uint32(i)+12)=cL
cM= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cM+bc))=n<<5
bd= *_i32(a,uint32(l0)+32)
if uint32(bd)<=uint32(n){goto k
}
if uint32(af)<uint32(bd){goto k
}
*_i32(a,uint32(l0)+32)=n
k:cN= *_i32(a,uint32(l0)+20)
ag=cN
ah=n+1
be=i+32
goto ap
I:cP= *_i32(a,uint32(z))
if l0==cP{goto aq
}
bl=b
ar:bm=z+12
ak=bl
goto J
aq:aj= *_i32(a,uint32(z)+4)
if uint32(aj)<uint32(b){goto as
}
bj=b
at:if uint32(e)<uint32(aj){goto au
}
bk=b
av:bl=bk
goto ar
as:bj=aj
goto at
au:bk=bj
goto av
L:al= *_i32(a,uint32(o+4))
if uint32(al)<uint32(A){goto aw
}
bn=A
ax:if uint32(e)<uint32(al){goto ay
}
bo=A
az:B=bo
goto M
aw:bn=al
goto ax
ay:bo=bn
goto az
N:am= *_i32(a,uint32(o+16))
if uint32(am)<uint32(B){goto aA
}
bp=B
aB:if uint32(e)<uint32(am){goto aC
}
bq=B
aD:an=bq
goto O
aA:bp=am
goto aB
aC:bq=bp
goto aD
Q:dl= *_i64(a,uint32(p)+32)
*_i32(a,uint32(j)+8)=bu
*_i64(a,uint32(j))=dl
b0= *_i64(a,uint32(p)+48)
*_i64(a,uint32(j)+16)=b0
cS= *_i32(a,uint32(p)+56)
*_i32(a,uint32(j)+24)=cS
cT= *_i32(a,uint32(l0)+12)
bv=(cT|base.I32_wrap_i64(b0))<<2
cU= *_i32(a,uint32(l0)+16)
cV= *_i32(a,uint32(bv+cU))
*_i32(a,uint32(j)+12)=cV
cW= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(cW+bv))=f<<5
bw= *_i32(a,uint32(l0)+32)
if uint32(bw)<=uint32(f){goto l
}
if uint32(C)<uint32(bw){goto l
}
*_i32(a,uint32(l0)+32)=f
l:if uint32(C)<uint32(D){goto aE
}
g= *(*int32)(unsafe.Add(a,_consts[80]))
O=12
E=g+O
ap= *(*int32)(unsafe.Add(a,_consts[79]))
bx=ap*O
by=g+bx
aq=bx-O
cY=base.I32_div_u_s(aq,O)
bz=cY&1
F=D
aF:cZ=int32(*_u8(a,uint32(l0)+10))
if cZ==0{goto m
}
if ap==0{goto aG
}
if bz!=0{P=g
goto d
}
c0= *_i32(a,uint32(g))
if c0!=l0{P=E
goto d
}
c1= *_i32(a,uint32(g)+4)
if c1!=F{P=E
goto d
}
*_i32(a,uint32(g)+4)=f
P=E
d:if uint32(aq)<12{goto m
}
q=P
aH:c2= *_i32(a,uint32(q))
if c2!=l0{goto n
}
bA=q+4
c3= *_i32(a,uint32(bA))
if c3!=F{goto n
}
*_i32(a,uint32(bA))=f
n:c4= *_i32(a,uint32(q+12))
if c4!=l0{goto o
}
bB=q+16
c5= *_i32(a,uint32(bB))
if c5!=F{goto o
}
*_i32(a,uint32(bB))=f
o:bC=q+24
if bC!=by{q=bC
goto aH
}
m:h= *_i32(a,uint32(l0)+20)
if ap==0{goto aI
}
ar=F+1
if bz!=0{at=g
Q=h
goto p
}
c6= *_i32(a,uint32(g))
if c6!=l0{at=E
Q=h
goto p
}
as= *_i32(a,uint32(g)+4)
if uint32(as)<uint32(h){goto aJ
}
bD=h
aK:if uint32(as)<uint32(ar){goto aL
}
bE=bD
aM:at=E
Q=bE
p:if uint32(aq)<12{R=h
s=Q
goto e
}
G=Q
r=at
aN:c7= *_i32(a,uint32(r))
if l0==c7{goto aO
}
H=G
aP:c8= *_i32(a,uint32(r+12))
if l0==c8{goto aQ
}
aw=H
aR:bJ=r+24
if bJ!=by{G=aw
r=bJ
goto aN
}
R=h
s=aw
e:if uint32(s)<=uint32(C){F=s
goto aF
}
bL=R
bM=s
aS:bN=j+32
ax=bL
bO=bM
ay=f+1
goto R
aE:cX= *_i32(a,uint32(l0)+20)
bL=cX
bM=D
goto aS
aG:bK= *_i32(a,uint32(l0)+20)
R=bK
s=bK
goto e
aI:R=h
s=h
goto e
aJ:bD=as
goto aK
aL:bE=h
goto aM
aO:au= *_i32(a,uint32(r+4))
if uint32(au)<uint32(G){goto aT
}
bF=G
aU:if uint32(au)<uint32(ar){goto aV
}
bG=bF
aW:H=bG
goto aP
aT:bF=au
goto aU
aV:bG=G
goto aW
aQ:av= *_i32(a,uint32(r+16))
if uint32(av)<uint32(H){goto aX
}
bH=H
aY:if uint32(av)<uint32(ar){goto aZ
}
bI=bH
a0:aw=bI
goto aR
aX:bH=av
goto aY
aZ:bI=H
goto a0
T:db= *_i32(a,uint32(t))
if db!=l0{goto q
}
dc= *_i32(a,uint32(t)+4)
if dc!=x{goto q
}
*_i32(a,uint32(t)+4)=S
q:bT=t+12
goto U
}
func Fn13712(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,g,j,b,k,l,o,B,p,C,D,E,F,q,d,r int32
var n,s,h,G,H,i,t,u,e,f,I,J,v,K,L,w int32
var N,O,x,P,Q,y,z,R,A,S,T int32
c= *_i32(a,uint32(l0)+16)
if c!=0{goto b
}
c:S=int32(*_u8(a,uint32(l0)+4))
if S&64==0{goto d
}
e:return l0
b:g=l0+20
j=g+c
b=0
k=c
f:l=g+b
o=int32(*_u8(a,uint32(l)))
B=int32(*_u8(a,uint32(o)+uint32(_consts[38])))
if o!=B{goto g
}
A=b+1
if uint32(g+A)<uint32(j){b=A
k=k+3
goto f
}
goto c
g:p=(c+28)& -8
if l1!=0{goto h
}
E=Fn11462(m,p)
a=m.M
F=m.ExcPending
if F!=0{goto i
}
q=22
d=E
j: *_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i32(a,uint32(d)+4)=q
*_i32(a,uint32(d))=1
r=d+20
if b!=0{goto k
}
l:if uint32(j)<=uint32(l){goto a
}
n=d+b
if(c-b)&3!=0{goto m
}
t=l
u=n+20
n:if 4294967292<uint32(b-c){goto a
}
e=u
f=t
o:I=int32(*_u8(a,uint32(f)))
J=int32(*_u8(a,uint32(I)+uint32(_consts[38])))
*_u8(a,uint32(e))=uint8(J)
v=1
K=int32(*_u8(a,uint32(f+v)))
L=int32(*_u8(a,uint32(K)+uint32(_consts[38])))
*_u8(a,uint32(e+v))=uint8(L)
w=2
N=int32(*_u8(a,uint32(f+w)))
O=int32(*_u8(a,uint32(N)+uint32(_consts[38])))
*_u8(a,uint32(e+w))=uint8(O)
x=3
P=int32(*_u8(a,uint32(f+x)))
Q=int32(*_u8(a,uint32(P)+uint32(_consts[38])))
*_u8(a,uint32(e+x))=uint8(Q)
y=4
z=f+y
if z!=j{e=e+y
f=z
goto o
}
a:R=0
*_u8(a,uint32(r+c))=uint8(R)
return d
h:C=Fn11413(m,p)
a=m.M
D=m.ExcPending
if D==0{q=150
d=C
goto j
}
i:return 0
k:base.MemoryCopy(m,r,g,b)
goto l
m:s=g+b
h=0
p:G=int32(*_u8(a,uint32(h+s)))
H=int32(*_u8(a,uint32(G)+uint32(_consts[38])))
*_u8(a,uint32(h+n+20))=uint8(H)
i=h+1
if k&3!=i{h=i
goto p
}
t=i+s
u=i+n+20
goto n
d:T= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=T+1
goto e
}
func Fn14144(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var g,l,c,n,o,b,h,i,p,q,r,j,k,e,f,d int32
var s,t,u,v,w,x,y,z,A int64
g=0
l=m.G0
c=l-112
m.G0=c
if 17<uint32(l2){b=g
}else{if int32(1)<<(uint(l2)%32)&204806==0{b=g
}else{*_i32(a,uint32(c))=l3+4
n= *_i32(a,uint32(l3))
o= *_i32(a,uint32(n))
b=o
}
}
switch l2{case 0:k=m.Gophper.Ipc_remove(m,int32(2),l0)
a=m.M
if k==0{d=0
}else{*(*int32)(unsafe.Add(a,_consts[48]))=k
d= -1
}
case 1:p= *_i32(a,uint32(b)+4)
q= *_i32(a,uint32(b)+8)
r= *_i32(a,uint32(b)+20)
j=m.Gophper.Ipc_set(m,int32(2),l0,p,q,r,int64(0))
a=m.M
if j==0{d=0
}else{*(*int32)(unsafe.Add(a,_consts[48]))=j
d= -1
}
case 2:h=m.Gophper.Ipc_stat(m,int32(2),l0,c)
a=m.M
if h!=0{*(*int32)(unsafe.Add(a,_consts[48]))=h
d= -1
}else{s= *_i64(a,uint32(c)+40)
t= *_i64(a,uint32(c)+48)
u= *_i64(a,uint32(c)+56)
v= *_i64(a,uint32(c)+64)
i=0
*_i32(a,uint32(b)+44)=i
*_u32(a,uint32(b)+40)=uint32(v)
w= *_i64(a,uint32(c)+32)
*_i64(a,uint32(b)+32)=u
x= *_i64(a,uint32(c)+24)
*_i64(a,uint32(b)+24)=t
*_u32(a,uint32(b)+20)=uint32(s)
*_u32(a,uint32(b)+16)=uint32(w)
*_u32(a,uint32(b)+12)=uint32(x)
y= *_i64(a,uint32(c)+16)
*_u32(a,uint32(b)+8)=uint32(y)
z= *_i64(a,uint32(c)+8)
*_u32(a,uint32(b)+4)=uint32(z)
A= *_i64(a,uint32(c))
*_u32(a,uint32(b))=uint32(A)
d=i
}
default:f=m.Gophper.Sem_ctl(m,l0,l1,l2,b)
a=m.M
if 0<=f{d=f
}else{*(*int32)(unsafe.Add(a,_consts[48]))=0-f
d= -1
}
case 13,17:e=m.Gophper.Sem_ctl(m,l0,l1,l2,b)
a=m.M
if 0<=e{d=e
}else{*(*int32)(unsafe.Add(a,_consts[48]))=0-e
d= -1
}
}
m.G0=c+112
return d
}
func Fn14399(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,v,j,w,x,y,g,k,z,A,b,B,C,D,E,d int32
var c,l,F,n,o,G,p,H,q,h,I,r,J,s,K,e int32
var f,t,i,L int32
u= *_i32(a,uint32(l0)+172)
if u==0{goto c
}
d:if l2!=0{goto e
}
f: *_i64(a,uint32(l0)+172)=0
return 1
c:v= *_i32(a,uint32(l0)+32)
j= *_i32(a,uint32(l0)+36)
if uint32(v)<=uint32(j+5){goto g
}
g=j
h:k=1
*_i32(a,uint32(l0)+36)=g+k
z=32
*_u8(a,uint32(g))=uint8(z)
A= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=A+k
goto d
g:w=Fn14424(m,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
if w==0{goto i
}
y= *_i32(a,uint32(l0)+36)
g=y
goto h
b:return 0
i:return 0
e:b=l1
j:B= *_i32(a,uint32(l0)+32)
C= *_i32(a,uint32(l0)+36)
if uint32(C+5)<uint32(B){goto k
}
D=Fn14424(m,l0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D==0{return 0
}
k:d=int32(*_u8(a,uint32(b)))
c=base.I32_extend8_s(d)
if 0<=c{e=c
f=b+1
goto a
}
if d&224==192{goto l
}
if d&240==224{goto m
}
if d&248!=240{i=b
goto n
}
q= *_i32(a,uint32(l0)+36)
h=1
*_i32(a,uint32(l0)+36)=q+h
*_u8(a,uint32(q))=uint8(c)
I=int32(*_u8(a,uint32(b)+1))
r= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=r+h
*_u8(a,uint32(r))=uint8(I)
J=int32(*_u8(a,uint32(b)+2))
s= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=s+h
*_u8(a,uint32(s))=uint8(J)
K=int32(*_u8(a,uint32(b)+3))
e=K
f=b+4
a:t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=t+1
*_u8(a,uint32(t))=uint8(e)
i=f
n:L= *_i32(a,uint32(l0)+168)
*_i32(a,uint32(l0)+168)=L+1
if i!=l1+l2{b=i
goto j
}
goto f
l:l= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=l+1
*_u8(a,uint32(l))=uint8(c)
F=int32(*_u8(a,uint32(b)+1))
e=F
f=b+2
goto a
m:n= *_i32(a,uint32(l0)+36)
o=1
*_i32(a,uint32(l0)+36)=n+o
*_u8(a,uint32(n))=uint8(c)
G=int32(*_u8(a,uint32(b)+1))
p= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=p+o
*_u8(a,uint32(p))=uint8(G)
H=int32(*_u8(a,uint32(b)+2))
e=H
f=b+3
goto a
}
func Fn15399(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,D,E,F,p,q,r,G,s,H,b,t,u,v,f,w int32
var g,I,x,y,h,z,J,i,K,L,c,N,O,P,Q,R int32
var S,T,j,k,U,A,l,B,V,n,d,C,W,X,Y,o int32
var Z int32
e=0
D=m.G0
E=m.G4
if D-E<65536{goto i
}
F=m.G0
m.G0=F-32
if l0==0{d=e
goto a
}
if l1==0{d=e
goto a
}
p= *_i32(a,uint32(l0)+4)
if p==18{d=e
goto a
}
if l0==l1{d=e
goto a
}
q= *_i32(a,uint32(l1)+4)
if q==18{d=e
goto a
}
if p==3{goto j
}
if q==2{goto k
}
V= *_i32(a,uint32(l0)+16)
n=V
l:if l1!=n{C=n
goto e
}
d=l1
a:o=d
f:Z=m.G0
m.G0=Z+32
return o
i:base.Wasm_trap_unreachable()
for{}
e:W= *_i32(a,uint32(l0)+32)
X=Fn15395(m,W,l1,l0,C,0,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
o=X
goto f
j:r= *_i32(a,uint32(l1)+40)
if r!=0{goto m
}
n:c= *_i32(a,uint32(l1)+20)
if c!=0{goto o
}
p:j= *_i32(a,uint32(l1)+28)
k= *_i32(a,uint32(l1)+24)
if k!=0{goto q
}
r:if j!=0{goto s
}
t: *_i64(a,uint32(l1)+24)=0
Fn15359(m,l1)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
o=l0
goto f
m:G= *_i32(a,uint32(l0)+40)
s=Fn15591(m,G,r,-1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if s==0{d=e
goto a
}
b= *_i32(a,uint32(l0)+40)
if b==0{goto c
}
if b==l0+44{goto c
}
t= *_i32(a,uint32(l0)+32)
if t==0{i=b
goto g
}
u= *_i32(a,uint32(t)+80)
if u==0{i=b
goto g
}
v= -1
if b==0{h=v
goto h
}
f=u
u:if f==0{h=v
goto h
}
w= *_i32(a,uint32(f)+16)
if w!=0{goto v
}
w:y= *_i32(a,uint32(f)+20)
if y!=0{f=y
goto u
}
h=0
h:z=h
x:if z!=0{goto c
}
J= *_i32(a,uint32(l0)+40)
i=J
g:K= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[K].(func(*base.Module,int32))(m,i)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
c: *_i32(a,uint32(l0)+44)=0
*_i32(a,uint32(l0)+40)=s
goto n
b:return 0
v:g=w
y:if uint32(b)<uint32(g+20){goto z
}
I= *_i32(a,uint32(g)+4)
if!(uint32(I)<uint32(b)){z=1
goto x
}
z:x= *_i32(a,uint32(g))
if x!=0{g=x
goto y
}
goto w
o:N= *_i32(a,uint32(l1)+4)
if N==2{goto A
}
Q= *_i32(a,uint32(c)+12)
if l1==Q{goto B
}
C:S= *_i32(a,uint32(c)+16)
if S!=l1{goto d
}
T= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(c)+16)=T
d: *_i32(a,uint32(l1)+20)=0
goto p
A:O= *_i32(a,uint32(c)+44)
if O!=l1{goto d
}
P= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+44)=P
goto d
B:R= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(c)+12)=R
goto C
q: *_i32(a,uint32(k)+28)=j
goto r
s: *_i32(a,uint32(j)+24)=k
goto t
k:A= *_i32(a,uint32(l0)+44)
if A==0{goto D
}
l=A
E:B= *_i32(a,uint32(l)+24)
if B!=0{l=B
goto E
}
n=l
goto l
D:C=0
goto e
}
func Fn15458(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,A,B,C,p,f,D,g,E,b,h,i,q,c,k,F int32
var d,r,s,t,e,j,u,v,l,w,x,y,G,n,z,H int32
o=0
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
if l0==0{goto f
}
if l1<=0{goto g
}
f=l1
h:D= *(*int32)(unsafe.Add(a,_consts[82]))
g=m.T0[D].(func(*base.Module,int32)int32)(m,f+1)
a=m.M
E=m.ExcPending
if E!=0{goto i
}
if g==0{n=o
goto c
}
if f!=0{goto j
}
y=g
k:G=0
*_u8(a,uint32(y))=uint8(G)
n=g
c:z=n
l:H=m.G0
m.G0=H+32
return z
e:base.Wasm_trap_unreachable()
for{}
f:z=0
goto l
g:p=Fn37997(m,l0)
a=m.M
if p<0{n=o
goto c
}
f=p
goto h
i:return 0
j:b=l0
h=f
i=g
m:q=int32(*_u8(a,uint32(b)))
if uint32(h)<3{goto a
}
if q!=37{goto a
}
c=int32(*_u8(a,uint32(b)+1))
k=c-48
F=base.B2i32(uint32(k&255)<10)
if F==0{goto n
}
o:d=int32(*_u8(a,uint32(b)+2))
r=d-48
s=r&255
if 10<=uint32(s){goto p
}
q:if uint32(k&255)<10{e=k
goto d
}
if uint32((c-97)&255)<=5{goto r
}
if uint32((c-65)&255)<6{goto s
}
t=0
t:e=t
d:if uint32(s)<=9{goto u
}
if uint32((d-97)&255)<=5{goto v
}
if 5<uint32((d-65)&255){j=e
goto b
}
j=d+e<<4-55
b: *_u8(a,uint32(i))=uint8(j)
u=3
l=h-u
w=b+u
w:x=i+1
if l!=0{b=w
h=l
i=x
goto m
}
y=x
goto k
a: *_u8(a,uint32(i))=uint8(q)
v=1
l=h-v
w=b+v
goto w
n:if uint32((c&-33-71)&255)<250{goto a
}
goto o
p:if uint32((d&-33-71)&255)<250{goto a
}
goto q
r:e=c-87
goto d
s:t=c-55
goto t
u:j=e<<4|r
goto b
v:j=d+e<<4-87
goto b
}
func Fn16111(m*base.Module,l0 int32){a:=m.M
var g,h,z,c,i,A,B,C,D,E,F,G,j,H,I,k int32
var J,K,l,e,n,o,L,b,p,N,O,q,P,Q,r,R int32
var S,T,U,V,f,s,t,W,X,u,Y,d,v,Z,aa,ab int32
var ac,ad,ae,af,ag,w,ah,ai,x,aj,ak,y,al,am,an int32
g=0
if l0!=0{goto c
}
d:return
c:h= *_i32(a,uint32(l0)+36)
if h!=0{goto e
}
f:l= *_i32(a,uint32(l0)+4)
if 0<l{goto g
}
h:t= *_i32(a,uint32(l0)+12)
if t!=0{goto i
}
j:u= *_i32(a,uint32(l0)+24)
if u!=0{goto k
}
l:y= *_i32(a,uint32(l0)+72)
if y!=0{goto m
}
b:am= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[am].(func(*base.Module,int32))(m,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto d
e:z= *_i32(a,uint32(l0)+28)
if 0<z{goto n
}
k=h
o:J= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[J].(func(*base.Module,int32))(m,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto f
n:c=4
i=g
p:A= *_i32(a,uint32(l0)+36)
B= *_i32(a,uint32(A+c-4))
Fn15366(m,B)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *_i32(a,uint32(l0)+36)
E= *_i32(a,uint32(D+c))
F= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[F].(func(*base.Module,int32))(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
j=i+1
H= *_i32(a,uint32(l0)+28)
if j<H{c=c+12
i=j
goto p
}
I= *_i32(a,uint32(l0)+36)
k=I
goto o
a:return
g:e=0
n=l
o=g
q:L= *_i32(a,uint32(l0)+12)
b= *_i32(a,uint32(L+e))
if b!=0{goto r
}
f=n
s:s=o+1
if s<f{e=e+4
n=f
o=s
goto q
}
goto h
r:p= *_i32(a,uint32(b))
if p!=0{goto t
}
u:q= *_i32(a,uint32(b)+4)
if q!=0{goto v
}
w:r= *_i32(a,uint32(b)+8)
if r!=0{goto x
}
y:T= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[T].(func(*base.Module,int32))(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+4)
f=V
goto s
t:N= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[N].(func(*base.Module,int32))(m,p)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto u
v:P= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[P].(func(*base.Module,int32))(m,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto w
x:R= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[R].(func(*base.Module,int32))(m,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto y
i:W= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[W].(func(*base.Module,int32))(m,t)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto j
k:Y= *_i32(a,uint32(l0)+16)
if 0<Y{goto z
}
x=u
A:aj= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[aj].(func(*base.Module,int32))(m,x)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto l
z:d=4
v=0
B:Z= *_i32(a,uint32(l0)+24)
aa= *_i32(a,uint32(Z+d-4))
ab= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[ab].(func(*base.Module,int32))(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(l0)+24)
ae= *_i32(a,uint32(ad+d))
af= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[af].(func(*base.Module,int32))(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
w=v+1
ah= *_i32(a,uint32(l0)+16)
if w<ah{d=d+8
v=w
goto B
}
ai= *_i32(a,uint32(l0)+24)
x=ai
goto A
m:Fn16180(m,y)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
goto b
}
func Fn16609(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,C,g,D,n,E,F,o,G,H,I,J,p,q,r,s int32
var K,L,j,t,k,N,O,P,u,Q,R,S,T,v,w,x int32
var d,l,U,h,e,i,V,W,X,f,Y,Z,aa,y,z,ab int32
var ac,ad,A,B,ae,af,ag,ah,b int32
c=0
C=m.G0
g=C-16
m.G0=g
if l2==c{b=c
goto a
}
D= *_i32(a,uint32(l2)+36)
if D==0{b=c
goto a
}
n= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(n)+116)
F=int32(*_u8(a,uint32(E)+40))
if F&8!=0{goto c
}
o= *_i32(a,uint32(n))
if o<772{goto g
}
if o==65536{goto g
}
G= *_i32(a,uint32(l2)+20)
if G==116{b=c
goto a
}
g:H= *_i32(a,uint32(l0)+60)
if H!=0{goto c
}
I= *_i32(a,uint32(l0)+756)
if I<772{goto c
}
J= *_i32(a,uint32(l2)+20)
if J==116{b=c
goto a
}
p= *_i32(a,uint32(l2)+16)
if 10<uint32(p){goto c
}
if int32(1)<<(uint(p)%32)&1027!=0{b=c
goto a
}
c:q= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l2)+24)
if 8<uint32(r){goto l
}
s=Fn16386(m,r,q)
a=m.M
if s==0{goto m
}
K= *_i32(a,uint32(q)+1012)
L= *_i32(a,uint32(s)+4)
j=base.B2i32(K&L!=0)
h:if j!=0{b=c
goto a
}
t= *_i32(a,uint32(l2)+20)
if base.B2i32(2<=uint32(t-979))&base.B2i32(t!=811)!=0{goto b
}
k= *_i32(a,uint32(l0)+12)
N= *_i32(a,uint32(l0)+60)
if N!=0{goto n
}
Q= *_i32(a,uint32(k))
if Q!=65536{goto b
}
R= *_i32(a,uint32(l0)+760)
if R<772{goto b
}
S= *_i32(a,uint32(l0)+756)
if 771<S{b=c
goto a
}
if l0==0{goto d
}
T= *_i32(a,uint32(l0))
if T!=0{goto d
}
v= *_i32(a,uint32(l0)+1000)
if v!=0{d=v
goto i
}
w= *_i32(a,uint32(l0)+4)
if w==0{goto d
}
x= *_i32(a,uint32(w)+8)
if x!=0{d=x
goto i
}
d:d=0
i:if d==0{b=c
goto a
}
l=0
if d==l{goto o
}
U= *_i32(a,uint32(d))
h=U
p:if h<=0{z=l
goto j
}
e=l
q:i=0
if d==i{f=i
goto e
}
if e<0{f=i
goto e
}
V= *_i32(a,uint32(d))
if V<=e{f=i
goto e
}
W= *_i32(a,uint32(d)+4)
X= *_i32(a,uint32(W+e<<2))
f=X
e:Y=Fn16617(m,l0,f,65537,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto f
}
if Y==0{goto r
}
k:y=e+1
if h!=y{e=y
goto q
}
b=0
a:m.G0=g+16
return b
l:j=0
goto h
m:j=1
goto h
b:ab= *_i32(a,uint32(l0)+4)
ac=Fn16614(m,ab,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto f
}
A=int32(*_u16(a,uint32(l2)+8))
B=8
ae=A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32))
*_u16(a,uint32(g)+14)=uint16(ae)
af= *_i32(a,uint32(l2)+12)
ag=Fn16383(m,l0,l1,ac,af,g+14)
a=m.M
ah=m.ExcPending
if ah!=0{goto f
}
b=ag
goto a
n:O= *_i32(a,uint32(k)+116)
P=int32(*_u8(a,uint32(O)+40))
if P&8!=0{goto b
}
u= *_i32(a,uint32(k))
if u<772{goto b
}
if u==65536{goto b
}
b=c
goto a
j:if z==h{b=0
goto a
}
goto b
o:h= -1
goto p
f:return 0
r:aa=int32(*_u16(a,uint32(f)+16))
if aa&528!=0{z=e
goto j
}
goto k
goto k
}
func Fn16949(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,n,o,p,e,q,r,f,s,t,u,g,v,w,x,y int32
var h,z,A,B,c,C,D,E,i,F,G,H,I,J,K,L int32
var j,N,O,P,Q,R,d,S,T,k,U,V,W,X,Y,l int32
var Z,aa int32
b= *_i32(a,uint32(l1)+8)
n= *_i32(a,uint32(l0)+12)
o= *_i32(a,uint32(n)+116)
p=int32(*_u8(a,uint32(o)+40))
if p&8!=0{goto f
}
if b==0{goto b
}
Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9133899,793,9116103)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
g=0
Fn16899(m,l0,50,103,g,g)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
return 0
b:w= *_i32(a,uint32(l0)+608)
if w==0{goto g
}
*_i32(a,uint32(l0)+300)=1
A= *_i32(a,uint32(l0)+60)
B= *_i32(a,uint32(l0)+664)
if B!=0{goto c
}
c= *_i32(a,uint32(l0)+1896)
if c!=0{goto h
}
i:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9129720,26,9116134)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
i=0
Fn17930(m,20,133,i,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=0
d:if d==0{goto j
}
V= *_i32(a,uint32(l0)+12)
W= *_i32(a,uint32(V)+116)
X=int32(*_u8(a,uint32(W)+40))
if X&8==0{goto e
}
Y= *_i32(a,uint32(l0)+36)
if Y!=256{goto e
}
l= *_i32(a,uint32(l0)+940)
Z=int32(*_u16(a,uint32(l)+268))
aa=Z+1
*_u16(a,uint32(l)+268)=uint16(aa)
e:return 3
f:e= *_i32(a,uint32(l0)+36)
if base.B2i32(e==256)&base.B2i32(b!=2)==0{goto k
}
l:Fn17928(m)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
Fn17929(m,9133899,788,9116103)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
f=0
Fn16899(m,l0,50,103,f,f)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
return 0
k:if e==256{goto b
}
if b==0{goto b
}
goto l
a:return 0
g:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9133899,800,9116103)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=0
Fn16899(m,l0,10,133,h,h)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
c:if A!=0{goto m
}
j=17
n:N= *_i32(a,uint32(l0)+12)
O= *_i32(a,uint32(N)+116)
P= *_i32(a,uint32(O)+8)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l0,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
d=base.B2i32(Q!=0)
goto d
o:G= *_i32(a,uint32(l0)+608)
*_i32(a,uint32(c)+716)=G
H= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(H)+116)
J= *_i32(a,uint32(I))
K=m.T0[J].(func(*base.Module,int32)int32)(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if K!=0{goto c
}
d=0
goto d
h:C= *_i32(a,uint32(c)+4)
if C!=0{goto o
}
goto i
m:j=33
goto n
j:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn17929(m,9133899,806,9116103)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
k=0
Fn16899(m,l0,80,786691,k,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return 0
}
func Fn17388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,t,O,P,Q,u,j,k,l,v,n,d,w,x,y,e int32
var z,f,g,b,A,B,C,o,p,q,D,h,i,E,F,G int32
var H,r,I,J,s,K,L,N,R,S int32
c=base.I32_div_s(l2,int32(32))
t=c+1
O= *_i32(a,uint32(l1)+4)
P=Fn17313(m,l0,t+O)
a=m.M
Q=m.ExcPending
if Q!=0{return 0
}
if P==0{return 0
}
u= *_i32(a,uint32(l1)+4)
if u!=0{j= *_i32(a,uint32(l0))
k=2
l=j+c<<(uint(k)%32)
v=u<<(uint(k)%32)
n= *_i32(a,uint32(l1))
d= *_i32(a,uint32(n+v-4))
w=0
x=w-l2
y=31
e=x&y
z=w-e
f=int32(uint32(z)>>8)|z
*_i32(a,uint32(l+v))=int32(uint32(d)>>(uint(x)%32))&f
g=l2&y
b= *_i32(a,uint32(l1)+4)
if b<k{s=d
}else{if b&1!=0{o=b
p=d
}else{A=b-1
B=2
C= *_i32(a,uint32(n+b<<(uint(B)%32)-8))
*_i32(a,uint32(l+A<<(uint(B)%32)))=int32(int64(d<<(uint(g)%32))|int64(int32(uint32(C)>>(uint(e)%32))&f))
o=A
p=C
}
if b==2{s=p
}else{q=2
D=o<<(uint(q)%32)
h=D+c<<(uint(q)%32)+j-8
i=n+D-12
E=o+q
F=p
for{G=4
H= *_i32(a,uint32(i+G))
*_i32(a,uint32(h+G))=int32(int64(int32(uint32(H)>>(uint(e)%32))&f)|int64(F<<(uint(g)%32)))
r= *_i32(a,uint32(i))
*_i32(a,uint32(h))=int32(int64(int32(uint32(r)>>(uint(e)%32))&f)|int64(H<<(uint(g)%32)))
I=8
J=E-2
if 3<J{h=h-I
i=i-I
E=J
F=r
continue
}
break
break
}
s=r
}
}
*_i32(a,uint32(l))=s<<(uint(g)%32)
L=j
}else{K= *_i32(a,uint32(l0))
*_i32(a,uint32(K+c<<2))=0
L=K
}
if uint32(l2+31)<63{}else{N=c<<2
if N==0{}else{base.MemoryFill(m,L,int32(0),N)
}
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=R
S= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0)+4)=t+S
return 1
}
func Fn17404(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var r,s,d,c,t,u,W,v,X,w,Y,i,j,Z,x,y int32
var z,A,k,l,B,aa,n,C,o,D,E,b,e,F,G,H int32
var ab,ac,I,J,ad,K,ae,L,N,af,O,ag,p,f,ah,P int32
var ai,Q,R,S,T,g,h,U,aj,ak,q,V int32
if l1!=0{goto b
}
o=int32(uint32(l2)>>1)
if o==0{goto a
}
D=o&3
E=l0+l2
if 8<=uint32(l2){goto c
}
S=l0
T=E
d:g=S
h=T-1
U=D
e:aj=int32(*_u8(a,uint32(h)))
ak=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(h))=uint8(ak)
*_u8(a,uint32(g))=uint8(aj)
q=1
V=U-q
if V!=0{g=g+q
h=h-q
U=V
goto e
}
a:return
b:if l2==0{goto a
}
r=l2&3
s=l0+l2
if 4<=uint32(l2){goto f
}
z=s
A=l1
g:k=z-1
l=A
B=r
h:aa=int32(*_u8(a,uint32(l)))
*_u8(a,uint32(k))=uint8(aa)
n=1
C=B-n
if C!=0{k=k-n
l=l+n
B=C
goto h
}
goto a
f:d=s
c=l1
t=l2& -4
i:u=1
W=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d-u))=uint8(W)
v=2
X=int32(*_u8(a,uint32(c+u)))
*_u8(a,uint32(d-v))=uint8(X)
w=3
Y=int32(*_u8(a,uint32(c+v)))
*_u8(a,uint32(d-w))=uint8(Y)
i=4
j=d-i
Z=int32(*_u8(a,uint32(c+w)))
*_u8(a,uint32(j))=uint8(Z)
x=c+i
y=t-i
if y!=0{d=j
c=x
t=y
goto i
}
if r==0{goto a
}
z=j
A=x
goto g
c:b=l0
e=E
F=o&2147483644
j:G=1
H=e-G
ab=int32(*_u8(a,uint32(H)))
ac=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(H))=uint8(ac)
*_u8(a,uint32(b))=uint8(ab)
I=2
J=e-I
ad=int32(*_u8(a,uint32(J)))
K=b+G
ae=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(ae)
*_u8(a,uint32(K))=uint8(ad)
L=3
N=e-L
af=int32(*_u8(a,uint32(N)))
O=b+I
ag=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(N))=uint8(ag)
*_u8(a,uint32(O))=uint8(af)
p=4
f=e-p
ah=int32(*_u8(a,uint32(f)))
P=b+L
ai=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(f))=uint8(ai)
*_u8(a,uint32(P))=uint8(ah)
Q=b+p
R=F-p
if R!=0{b=Q
e=f
F=R
goto j
}
if D==0{goto a
}
S=Q
T=f
goto d
}
func Fn17633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,A,B,C,r,D,E,s,F,G,n,H,l,b,I,t int32
var J,K,u,L,N,O,v,w,P,Q,c,R,x,o,S,p int32
var T,U,V,W,d,e,f,g,X,Y,q,Z,h,i,j,aa int32
var ab,y,z,ac int32
k=0
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
m.G0=C-32
if l0!=0{goto f
}
g:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9128174,61,8810462)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
s=0
Fn17930(m,16,786690,s,s)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
z=0
h:ac=m.G0
m.G0=ac+32
return z
e:base.Wasm_trap_unreachable()
for{}
i:G=int32(*_u8(a,uint32(r)))
if G&2==0{goto j
}
y=1
k:z=y
goto h
f:r= *_i32(a,uint32(l0))
if r!=0{goto i
}
goto g
a:return 0
j:if l1!=0{l=l1
b=0
goto d
}
n=Fn17282(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if n!=0{l=n
b=n
goto d
}
d=72
e=0
f=k
g=524291
b:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9128174,d,8810462)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
q=0
Fn17930(m,16,g,q,q)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h=q
i=e
j=f
c:Fn17285(m,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17756(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
y=h
goto k
d:I= *_i32(a,uint32(l0))
t= *_i32(a,uint32(I)+40)
if t==0{goto l
}
N=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l0,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
v=N
m:if v==0{goto n
}
w= *_i32(a,uint32(l0)+4)
if w==0{goto o
}
P=Fn17775(m,l0,w,l)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{goto p
}
c=Fn17759(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if c==0{goto q
}
o= *_i32(a,uint32(l0)+8)
if o==0{goto r
}
S= *_i32(a,uint32(o)+4)
if S==0{goto s
}
p=0
T=Fn17781(m,l0,c,o,p,p,l)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{h=p
i=b
j=c
goto c
}
V=Fn17777(m,l0,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{goto t
}
d=107
e=b
f=c
g=122
goto b
l:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9134136,645,8495037)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
u=0
Fn17930(m,16,786689,u,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
v=0
goto m
n:d=79
e=b
f=k
g=118
goto b
o:d=85
e=b
f=k
g=113
goto b
p:d=89
e=b
f=k
g=107
goto b
q:x=0
h=x
i=b
j=x
goto c
r:h=0
i=b
j=c
goto c
s:d=100
e=b
f=c
g=128
goto b
t:h=1
i=b
j=c
goto c
}
func Fn17771(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var bn,bo,bp,am,an,bq,br,bs,ao,ap,bt,K,bu,b,aq,bv int32
var L,e,bw,f,bx,g,by,h,bz,i,bA,d,bB,bC,bD,bE int32
var bF,bG,bH,bI,bJ,ar,as,N,t,bK,o,at,au,av,bL,bM int32
var O,P,aw,ax,ay,az,aA,u,v,aB,aC,Q,w,bN,p,aD int32
var aE,aF,bO,bP,R,S,aG,aH,aI,aJ,aK,x,y,aL,aM,T int32
var z,bQ,q,aN,aO,aP,bR,bS,U,V,aQ,aR,aS,aT,aU,A int32
var B,bT,bU,bV,bW,j,k,aV,aW,W,C,bX,r,aX,aY,aZ int32
var bY,bZ,X,Y,a0,a1,a2,a3,a4,D,E,l,Z,n,b0,b1 int32
var a5,a6,aa,F,b2,s,a7,a8,a9,b3,b4,ab,ac,ba,bb,bc int32
var bd,be,G,H,c,bf,b5,bg,ad,b6,I,bh,J,ae,af,bi int32
var bj,b7,b8,ag,ah,ai,bk,b9,ca,aj,cb,cc,bl,bm,cd,ak int32
var al,ce int32
bn=m.G0
bo=m.G4
if bn-bo<65536{goto y
}
bp=m.G0
m.G0=bp-32
am=1
an= *_i32(a,uint32(l0))
bq= *_i32(a,uint32(an)+4)
br= *_i32(a,uint32(l1))
bs= *_i32(a,uint32(br)+4)
if bq!=bs{ak=am
goto h
}
ao= *_i32(a,uint32(l0)+16)
if ao==0{goto n
}
ap= *_i32(a,uint32(l1)+16)
if ap==0{goto n
}
if ao!=ap{ak=am
goto h
}
n:bt=int32(*_u8(a,uint32(an)))
if bt&2!=0{goto z
}
if l2!=0{b=l2
aq=0
goto o
}
K=Fn17282(m)
a=m.M
bu=m.ExcPending
if bu!=0{goto b
}
if K!=0{b=K
aq=K
goto o
}
al= -1
p:ce=m.G0
m.G0=ce+32
return al
y:base.Wasm_trap_unreachable()
for{}
h:al=ak
goto p
z:al=0
goto p
o:Fn17286(m,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto b
}
L= -1
e=Fn17288(m,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
f=Fn17288(m,b)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
g=Fn17288(m,b)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
h=Fn17288(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
i=Fn17288(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto b
}
d=Fn17288(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto b
}
if d==0{c=L
goto a
}
bC= *_i32(a,uint32(l0))
bD= *_i32(a,uint32(bC)+28)
bE=m.T0[bD].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,e,f,g,b)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
if bE==0{goto A
}
bG= *_i32(a,uint32(l1))
bH= *_i32(a,uint32(bG)+28)
bI=m.T0[bH].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l1,h,i,d,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
if bI==0{goto B
}
if h!=0{goto C
}
ar=0
D:if ar==0{goto E
}
N= *_i32(a,uint32(e)+12)
if N!=0{goto F
}
t=1
G:bK= *_i32(a,uint32(h)+12)
if N!=bK{u=t
goto c
}
o= *_i32(a,uint32(e)+4)
at= *_i32(a,uint32(h)+4)
if at<o{u=t
goto c
}
if N!=0{goto H
}
au= -1
I:if o<at{goto q
}
if o<=0{goto J
}
av=o<<2-4
bL= *_i32(a,uint32(e))
bM= *_i32(a,uint32(h))
O=av+bL
P=bM+av
aw=o+1
K:ax= *_i32(a,uint32(O))
ay= *_i32(a,uint32(P))
if uint32(ay)<uint32(ax){u=t
goto c
}
if uint32(ax)<uint32(ay){goto q
}
az=4
aA=aw-1
if 2<=aA{O=O-az
P=P-az
aw=aA
goto K
}
v=0
i:if v!=0{goto L
}
if i!=0{goto M
}
aB=0
N:if aB==0{goto O
}
Q= *_i32(a,uint32(f)+12)
if Q!=0{goto P
}
w=1
Q:bN= *_i32(a,uint32(i)+12)
if Q!=bN{x=w
goto d
}
p= *_i32(a,uint32(f)+4)
aD= *_i32(a,uint32(i)+4)
if aD<p{x=w
goto d
}
if Q!=0{goto R
}
aE= -1
S:if p<aD{goto r
}
if p<=0{goto T
}
aF=p<<2-4
bO= *_i32(a,uint32(f))
bP= *_i32(a,uint32(i))
R=aF+bO
S=bP+aF
aG=p+1
U:aH= *_i32(a,uint32(R))
aI= *_i32(a,uint32(S))
if uint32(aI)<uint32(aH){x=w
goto d
}
if uint32(aH)<uint32(aI){goto r
}
aJ=4
aK=aG-1
if 2<=aK{R=R-aJ
S=S-aJ
aG=aK
goto U
}
y=0
j:if y!=0{goto V
}
if d!=0{goto W
}
aL=0
X:if aL==0{goto Y
}
T= *_i32(a,uint32(g)+12)
if T!=0{goto Z
}
z=1
aa:bQ= *_i32(a,uint32(d)+12)
if T!=bQ{A=z
goto e
}
q= *_i32(a,uint32(g)+4)
aN= *_i32(a,uint32(d)+4)
if aN<q{A=z
goto e
}
if T!=0{goto ab
}
aO= -1
ac:if q<aN{goto s
}
if q<=0{goto ad
}
aP=q<<2-4
bR= *_i32(a,uint32(g))
bS= *_i32(a,uint32(d))
U=aP+bR
V=bS+aP
aQ=q+1
ae:aR= *_i32(a,uint32(U))
aS= *_i32(a,uint32(V))
if uint32(aS)<uint32(aR){A=z
goto e
}
if uint32(aR)<uint32(aS){goto s
}
aT=4
aU=aQ-1
if 2<=aU{U=U-aT
V=V-aT
aQ=aU
goto ae
}
B=0
k:if B!=0{goto af
}
bT= *_i32(a,uint32(l0)+4)
bU= *_i32(a,uint32(l1)+4)
bV=Fn17772(m,l0,bT,bU,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
if bV!=0{goto ag
}
j= *_i32(a,uint32(l0)+8)
if j==0{c=L
goto a
}
k= *_i32(a,uint32(l1)+8)
if k==0{c=L
goto a
}
if k!=0{goto ah
}
aV=0
ai:if aV==0{goto aj
}
W= *_i32(a,uint32(j)+12)
if W!=0{goto ak
}
C=1
al:bX= *_i32(a,uint32(k)+12)
if W!=bX{D=C
goto f
}
r= *_i32(a,uint32(j)+4)
aX= *_i32(a,uint32(k)+4)
if aX<r{D=C
goto f
}
if W!=0{goto am
}
aY= -1
an:if r<aX{goto t
}
if r<=0{goto ao
}
aZ=r<<2-4
bY= *_i32(a,uint32(j))
bZ= *_i32(a,uint32(k))
X=aZ+bY
Y=bZ+aZ
a0=r+1
ap:a1= *_i32(a,uint32(X))
a2= *_i32(a,uint32(Y))
if uint32(a2)<uint32(a1){D=C
goto f
}
if uint32(a1)<uint32(a2){goto t
}
a3=4
a4=a0-1
if 2<=a4{X=X-a3
Y=Y-a3
a0=a4
goto ap
}
E=0
l:if E!=0{c=1
goto a
}
l= *_i32(a,uint32(l1)+12)
Z=0
n= *_i32(a,uint32(l0)+12)
b0= *_i32(a,uint32(n)+4)
if b0==Z{c=Z
goto a
}
b1= *_i32(a,uint32(l)+4)
if b1==0{c=Z
goto a
}
if l!=0{goto aq
}
a5=0
ar:if a5==0{goto as
}
aa= *_i32(a,uint32(n)+12)
if aa!=0{goto at
}
F=1
au:b2= *_i32(a,uint32(l)+12)
if aa!=b2{G=F
goto g
}
s= *_i32(a,uint32(n)+4)
a7= *_i32(a,uint32(l)+4)
if a7<s{G=F
goto g
}
if aa!=0{goto av
}
a8= -1
aw:if s<a7{goto u
}
if s<=0{goto ax
}
a9=s<<2-4
b3= *_i32(a,uint32(n))
b4= *_i32(a,uint32(l))
ab=a9+b3
ac=b4+a9
ba=s+1
ay:bb= *_i32(a,uint32(ab))
bc= *_i32(a,uint32(ac))
if uint32(bc)<uint32(bb){G=F
goto g
}
if uint32(bb)<uint32(bc){goto u
}
bd=4
be=ba-1
if 2<=be{ab=ab-bd
ac=ac-bd
ba=be
goto ay
}
H=0
m:c=base.B2i32(H!=0)
a:if b!=0{goto az
}
v:Fn17285(m,aq)
a=m.M
cd=m.ExcPending
if cd==0{ak=c
goto h
}
b:return 0
A:c=1
goto a
B:c=1
goto a
C:ar=e
goto D
E:if e!=0{goto aA
}
as=base.B2i32(h!=0)
aB:v=as
goto i
aA:as= -1
goto aB
F:t= -1
goto G
c:v=u
goto i
H:au=1
goto I
q:u=au
goto c
J:v=0
goto i
L:c=1
goto a
M:aB=f
goto N
O:if f!=0{goto aC
}
aC=base.B2i32(i!=0)
aD:y=aC
goto j
aC:aC= -1
goto aD
P:w= -1
goto Q
d:y=x
goto j
R:aE=1
goto S
r:x=aE
goto d
T:y=0
goto j
V:c=1
goto a
W:aL=g
goto X
Y:if g!=0{goto aE
}
aM=base.B2i32(d!=0)
aF:B=aM
goto k
aE:aM= -1
goto aF
Z:z= -1
goto aa
e:B=A
goto k
ab:aO=1
goto ac
s:A=aO
goto e
ad:B=0
goto k
af:c=1
goto a
ag:c=1
goto a
ah:aV=j
goto ai
aj:if j!=0{goto aG
}
aW=base.B2i32(k!=0)
aH:E=aW
goto l
aG:aW= -1
goto aH
ak:C= -1
goto al
f:E=D
goto l
am:aY=1
goto an
t:D=aY
goto f
ao:E=0
goto l
aq:a5=n
goto ar
as:if n!=0{goto aI
}
a6=base.B2i32(l!=0)
aJ:H=a6
goto m
aI:a6= -1
goto aJ
at:F= -1
goto au
g:H=G
goto m
av:a8=1
goto aw
u:G=a8
goto g
ax:H=0
goto m
az:bf= *_i32(a,uint32(b)+36)
if bf!=0{goto aK
}
b5= *_i32(a,uint32(b)+24)
bg=b5-1
*_i32(a,uint32(b)+24)=bg
ad= *_i32(a,uint32(b)+32)
b6= *_i32(a,uint32(b)+20)
I= *_i32(a,uint32(b6+bg<<2))
if uint32(ad)<=uint32(I){goto w
}
bh= *_i32(a,uint32(b)+12)
J=ad-I
*_i32(a,uint32(b)+12)=bh-J
ae=1
af=(bh-ae)&15
if J&ae==0{ag=J
ah=af
goto x
}
bi=1
bj=J-bi
if af!=0{ag=bj
ah=af-bi
goto x
}
b7= *_i32(a,uint32(b)+4)
b8= *_i32(a,uint32(b7)+320)
*_i32(a,uint32(b)+4)=b8
ag=bj
ah=15
x:if ad==I+ae{goto w
}
ai=ah
bk=ag
aL:if ai==0{goto aM
}
aj=ai-1
aN:if aj!=0{goto aO
}
cb= *_i32(a,uint32(b)+4)
cc= *_i32(a,uint32(cb)+320)
*_i32(a,uint32(b)+4)=cc
bl=15
aP:bm=bk-2
if bm!=0{ai=bl
bk=bm
goto aL
}
w: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=I
goto v
aK: *_i32(a,uint32(b)+36)=bf-1
goto v
aM:b9= *_i32(a,uint32(b)+4)
ca= *_i32(a,uint32(b9)+320)
*_i32(a,uint32(b)+4)=ca
aj=15
goto aN
aO:bl=aj-1
goto aP
}
func Fn18486(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var p,q,r,d,e,s,t,u,h,v,j,w,x,y,z,A int32
var B,C,D,k,E,F,G,H,I,J,K,l,L,f,N,O int32
var P,Q,R,i,S,T,U,g,V,W,X,Y,Z,aa,ab,ac int32
var n,ad,ae,af,o,ag,ah,ai,b,c,aj,ak int32
_,_=O,T
p=m.G0
q=m.G4
if p-q<65536{goto c
}
r=m.G0
d=r-96
m.G0=d
e=Fn17040(m,24146952,l3)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if e==0{goto d
}
j=0
w= *_i32(a,uint32(e))
x= *_i32(a,uint32(w))
y=Fn19065(m,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn18095(m,2,y,0,d+12)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A==0{goto e
}
F= *_i32(a,uint32(e)+4)
G= *_i32(a,uint32(F))
H=Fn19064(m,d+16,80,G,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{goto f
}
f=Fn18049(m,l7,d+16,l8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==0{goto g
}
T=Fn17933(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=0
V=Fn18031(m,l0,f,g,g,l6)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{b=g
c=f
goto b
}
X= *_i32(a,uint32(e)+4)
Y= *_i32(a,uint32(X)+4)
Z=Fn18068(m,l0,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<=0{goto h
}
ae= *_i32(a,uint32(e))
af= *_i32(a,uint32(ae)+4)
o=0
ag= *_i32(a,uint32(d)+12)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,l1,l2,af,o,o,l6,l7,l8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b=ah
c=f
b:Fn18028(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn17094(m,e,24146952)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
m.G0=d+96
return b
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:Fn17928(m)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
Fn17929(m,9135276,128,8430037)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
h=0
Fn17930(m,6,114,h,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
b=0
c=h
goto b
e:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9135276,135,8430037)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn17930(m,6,124,k,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=0
c=j
goto b
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9135276,143,8430037)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
l=0
Fn17930(m,6,107,l,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=0
c=j
goto b
g:O=Fn17935(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9135276,151,8430037)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=0
Fn17930(m,6,107,i,i)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=0
c=i
goto b
h:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9135276,160,8430037)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n=0
Fn17930(m,6,122,n,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
b=g
c=f
goto b
}
func Fn18830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var f,r,s,t,g,e,u,v,w,h,x,y,i,z,A,j int32
var B,C,k,l,D,E,F,n,G,H,o,I,d,J,p,K int32
var q,c,b,L int32
f=0
r=m.G0
s=m.G4
if r-s<65536{goto i
}
t=m.G0
m.G0=t-32
if l0==0{goto j
}
if l2==0{goto k
}
if uint32(l2)<uint32(l1){goto l
}
k= *(*int32)(unsafe.Add(a,_consts[83]))
if k!=11643{goto m
}
E=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if E==0{goto n
}
o:n=Fn38022(m,l2)
a=m.M
if n!=0{d=n
goto d
}
p:if l3!=0{goto e
}
if l4!=0{goto e
}
b=0
b:L=m.G0
m.G0=L+32
return b
i:base.Wasm_trap_unreachable()
for{}
c:b=c
goto b
j:g= *(*int32)(unsafe.Add(a,_consts[83]))
if g!=11643{goto q
}
if l2==0{c=f
goto c
}
v=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
if v==0{goto r
}
s:h=Fn38022(m,l2)
a=m.M
if h!=0{c=h
goto c
}
t:if l3!=0{goto f
}
if l4!=0{goto f
}
b=0
goto b
q:e=m.T0[g].(func(*base.Module,int32,int32,int32)int32)(m,l2,l3,l4)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if l2==0{c=e
goto c
}
if e==0{goto t
}
c=e
goto c
a:return 0
r:w=1
*(*uint8)(unsafe.Add(a,_consts[84]))=uint8(w)
goto s
f:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,l3,l4,0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
i=0
Fn17930(m,15,786688,i,i)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
b=0
goto b
g:Fn38023(m,l0)
a=m.M
c=q
goto c
k:if l1!=0{goto u
}
v:j= *(*int32)(unsafe.Add(a,_consts[85]))
if j==11645{q=f
goto g
}
m.T0[j].(func(*base.Module,int32,int32,int32))(m,l0,l3,l4)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=0
goto b
u:Fn18832(m,l0,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto v
l:Fn18832(m,l0+l2,l1-l2)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
b=l0
goto b
d:if l1!=0{goto w
}
x:if l1!=0{goto y
}
h:p= *(*int32)(unsafe.Add(a,_consts[85]))
if p==11645{q=d
goto g
}
m.T0[p].(func(*base.Module,int32,int32,int32))(m,l0,l3,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=d
goto b
m:l=m.T0[k].(func(*base.Module,int32,int32,int32)int32)(m,l2,l3,l4)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l==0{goto p
}
d=l
goto d
n:F=1
*(*uint8)(unsafe.Add(a,_consts[84]))=uint8(F)
goto o
e:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,l3,l4,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
o=0
Fn17930(m,15,786688,o,o)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=0
goto b
w:base.MemoryCopy(m,d,l0,l1)
goto x
y:Fn18832(m,l0,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto h
goto h
}
func Fn19590(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var d,c,i,p,j,q,r,e,s,t,u,k,v,w,x,y int32
var z,f,A,B,C,l,D,E,F,G,H,g,I,J,K,n int32
var L,N,O,P,Q,h,R,S,T,o,U,V,W,X,b int32
d=m.G0
c=d+ -64
m.G0=c
i= *_i32(a,uint32(l1))
if i!=0{goto c
}
d:j= *_i32(a,uint32(l1)+4)
if j!=0{goto e
}
f:r= *_i32(a,uint32(l1)+12)
if r!=0{goto g
}
h:z= *_i32(a,uint32(l1)+16)
if z!=0{goto i
}
j:H= *_i32(a,uint32(l1)+20)
if H!=0{goto k
}
l:Q= *_i32(a,uint32(l1)+24)
if Q!=0{goto m
}
n:b=1
b:m.G0=c- -64
return b
c:Fn19576(m,l2,i,l3)
a=m.M
p=m.ExcPending
if p==0{goto d
}
a:return 0
e:Fn19577(m,l2,8561035,j,l3)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
goto f
g: *_i32(a,uint32(c)+52)=9844351
*_i32(a,uint32(c)+48)=l3
e=0
s=Fn17237(m,l2,9614624,d+-16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s<=0{b=e
goto b
}
u= *_i32(a,uint32(l1)+12)
if u!=0{goto o
}
k=9294062
p:v=Fn17213(m,l2,k)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v<=0{b=e
goto b
}
x=Fn17213(m,l2,9843598)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x<=0{b=e
goto b
}
goto h
o:k=9289887
goto p
i: *_i32(a,uint32(c)+36)=9844351
*_i32(a,uint32(c)+32)=l3
f=0
A=Fn17237(m,l2,9612629,d+-32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A<=0{b=f
goto b
}
C= *_i32(a,uint32(l1)+16)
if C!=0{goto q
}
l=9294062
r:D=Fn17213(m,l2,l)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D<=0{b=f
goto b
}
F=Fn17213(m,l2,9843598)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F<=0{b=f
goto b
}
goto j
q:l=9289887
goto r
k: *_i32(a,uint32(c)+20)=9844351
*_i32(a,uint32(c)+16)=l3
g=0
I=Fn17237(m,l2,9612671,d+-48)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I<=0{b=g
goto b
}
K= *_i32(a,uint32(l1)+20)
if K!=0{goto s
}
n=9294062
t:L=Fn17213(m,l2,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<=0{b=g
goto b
}
O=Fn17213(m,l2,9843598)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O<=0{b=g
goto b
}
goto l
s:n=9289887
goto t
m: *_i32(a,uint32(c)+4)=9844351
*_i32(a,uint32(c))=l3
h=0
R=Fn17237(m,l2,9612565,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R<=0{b=h
goto b
}
T= *_i32(a,uint32(l1)+24)
if T!=0{goto u
}
o=9294062
v:U=Fn17213(m,l2,o)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{b=h
goto b
}
W=Fn17213(m,l2,9843598)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W<=0{b=h
goto b
}
goto n
u:o=9289887
goto v
}
func Fn19657(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,n,b,o,i,d,f,p,q,g,r,s,t,c,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,H,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,W,j,k,X,l,e int32
_,_,_,_,_,_,_,_,_=v,y,A,C,E,I,L,R,T
h=0
n=m.G0
b=n-96
m.G0=b
if l1==h{goto d
}
o= *_i32(a,uint32(l1))
i=o
e:if i<=0{e=1
goto b
}
d=l3+4
f=h
f: *_i32(a,uint32(b)+84)=9844351
*_i32(a,uint32(b)+80)=l3
p=Fn17237(m,l2,9791798,b+80)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
if p<=0{goto g
}
g=0
if l1==g{c=g
goto c
}
if f<0{c=g
goto c
}
r= *_i32(a,uint32(l1))
if r<=f{c=g
goto c
}
s= *_i32(a,uint32(l1)+4)
t= *_i32(a,uint32(s+f<<2))
c=t
c:u= *_i32(a,uint32(c))
if u!=0{goto h
}
*_i32(a,uint32(b)+52)=9844351
*_i32(a,uint32(b)+48)=d
C=Fn17237(m,l2,9783731,b+48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i: *_i32(a,uint32(b)+36)=9844351
*_i32(a,uint32(b)+32)=d
E=Fn17237(m,l2,9613527,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn17067(m,l2,c+4)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G<=0{goto j
}
I=Fn17213(m,l2,9843598)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(c)+20)
if K!=0{goto k
}
*_i32(a,uint32(b)+4)=9844351
*_i32(a,uint32(b))=d
T=Fn17237(m,l2,9783756,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
l:V=Fn17213(m,l2,9843598)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V<=0{e=0
goto b
}
j=1
k=f+j
if l1==0{goto m
}
X= *_i32(a,uint32(l1))
l=X
n:if k<l{f=k
goto f
}
e=j
b:m.G0=b+96
return e
d:i= -1
goto e
a:return 0
g:e=0
goto b
h: *_i32(a,uint32(b)+68)=9844351
*_i32(a,uint32(b)+64)=d
v=Fn17237(m,l2,9792028,b- -64)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *_i32(a,uint32(c))
y=Fn19803(m,l2,x,d)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn17213(m,l2,9843598)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto i
j:e=0
goto b
k: *_i32(a,uint32(b)+20)=9844351
*_i32(a,uint32(b)+16)=d
L=Fn17237(m,l2,9614650,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+20)
P=Fn19628(m,l2,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P<=0{goto o
}
R=Fn17213(m,l2,9843598)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto l
o:e=0
goto b
m:l= -1
goto n
}
func Fn19744(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,K,j,b,L,e,k,N,O,P,d,q,r,s,t,u int32
var v,w,Q,x,y,R,z,A,S,B,C,T,U,D,c,V int32
var W,l,X,Y,f,g,h,Z,aa,E,ab,ac,i,n,ad,ae int32
var af,o,ag,ah,F,ai,G,H,aj,ak,al,I,am,an,J,ao int32
var ap int32
_,_=ag,ak
p=0
if l2==p{goto i
}
K= *_i32(a,uint32(l2))
j=K
j:b=Fn19436(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b!=0{goto k
}
l:if b!=0{goto m
}
Fn17928(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn17929(m,9126157,310,8498065)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
J=0
Fn17930(m,34,524303,J,J)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
return 0
g:Fn19451(m,b,301)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return 0
i:j= -1
goto j
a:return 0
k: *_i32(a,uint32(b)+20)=12168
goto l
m:if 0<j{goto n
}
o:return b
n:e=p
p:k=0
if l2==k{d=k
goto d
}
if e<0{d=k
goto d
}
N= *_i32(a,uint32(l2))
if N<=e{d=k
goto d
}
O= *_i32(a,uint32(l2)+4)
P= *_i32(a,uint32(O+e<<2))
d=P
d:q= *_i32(a,uint32(d)+4)
r=8655574
s=Fn37997(m,r)
a=m.M
t=Fn38000(m,q,r,s)
a=m.M
if t!=0{goto q
}
u=int32(*_u8(a,uint32(q+s)))
v=base.B2i32(u!=46)&base.B2i32(u!=0)
r:if v!=0{goto e
}
w= *_i32(a,uint32(d)+8)
if w==0{goto e
}
Q=Fn37990(m,w,8406078)
a=m.M
if Q!=0{goto e
}
x=127
y=346
if l1==0{goto s
}
R=int32(*_u8(a,uint32(l1)))
if R&1!=0{goto b
}
z= *_i32(a,uint32(l1)+4)
if z==0{goto t
}
A=Fn19840(m,z,85,-1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if A<0{goto b
}
B=126
C=354
T= *_i32(a,uint32(l1)+4)
U= *_i32(a,uint32(T)+56)
D=Fn19877(m,U,A)
a=m.M
if D==0{goto u
}
c=Fn19682(m,D)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c==0{goto v
}
if c==0{goto w
}
W= *_i32(a,uint32(c))
l=W
x:X=Fn19440(m,b,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto y
}
f=c
g=524303
h=360
c:Fn17928(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn17929(m,9126157,h,8655244)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
E=0
Fn17930(m,34,g,E,E)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn19439(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto g
b:I=e+1
if I!=j{e=I
goto p
}
goto o
e:G=0
H=Fn19743(m,G,l1,d,G)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if H==0{goto g
}
ak=Fn19448(m,b,H)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
q:v=t
goto r
y:if 0<l{goto z
}
h:Fn19439(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
s:f=0
g=x
h=y
goto c
t:f=0
g=x
h=y
goto c
u:f=0
g=B
h=C
goto c
v:f=0
g=B
h=C
goto c
w:l= -1
goto x
z:i=0
A:n=0
if c==n{o=n
goto f
}
if i<0{o=n
goto f
}
ad= *_i32(a,uint32(c))
if ad<=i{o=n
goto f
}
ae= *_i32(a,uint32(c)+4)
af= *_i32(a,uint32(ae+i<<2))
o=af
f:ag=Fn19448(m,b,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
F=i+1
if l!=F{i=F
goto A
}
goto h
goto h
}
func Fn19775(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var I,b,c,J,K,s,L,N,l,O,e,g,P,Q,R,d int32
var t,S,f,h,n,T,o,U,u,v,V,w,i,p,W,q int32
var X,x,y,Y,z,A,Z,B,aa,C,ab,ac,ad,r,ae,af int32
var ag,ah,D,j,ai,aj,ak,al,am,E,an,F,ao,ap,G,aq int32
var H,ar,as,k int32
I=m.G0
b=I-32
m.G0=b
c=Fn19435(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c!=0{goto g
}
h:if c!=0{goto i
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9130350,97,9294554)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,34,524303,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=l
b:m.G0=b+32
return k
j:e=0
k:g=0
if l2==g{d=g
goto c
}
if e<0{d=g
goto c
}
P= *_i32(a,uint32(l2))
if P<=e{d=g
goto c
}
Q= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(Q+e<<2))
d=R
c:t= *_i32(a,uint32(d)+8)
if t==0{goto l
}
f=t
m:h=f
n=8461627
n:T=int32(*_i8(a,uint32(h)))
o=Fn18778(m,T)
a=m.M
U=int32(*_i8(a,uint32(n)))
u=Fn18778(m,U)
a=m.M
if o!=u{w=u
goto o
}
v=1
V=int32(*_u8(a,uint32(h)))
if V!=0{h=h+v
n=n+v
goto n
}
w=o
o:if o-w!=0{goto p
}
A=24359824
q:Z= *_i32(a,uint32(A))
D=Z
r:j=Fn17054(m,2)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if j==0{goto d
}
aj=Fn17000(m,j,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto d
}
al=Fn19448(m,c,j)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al<=0{goto d
}
E=e+1
if l2==0{goto s
}
an= *_i32(a,uint32(l2))
F=an
t:if F<=E{k=c
goto b
}
e=E
goto k
a:return 0
g: *_i32(a,uint32(c)+24)=12199
goto h
i:if l2==0{goto u
}
K= *_i32(a,uint32(l2))
s=K
v:if s<=0{k=c
goto b
}
goto j
u:s= -1
goto v
e:Fn19451(m,c,12200)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17052(m,H)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
k=0
goto b
w:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9130350,125,9294554)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
G=0
Fn17930(m,34,524301,G,G)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
H=j
goto e
l:S= *_i32(a,uint32(d)+4)
f=S
goto m
x:B=Fn37981(m,f,b+28,10)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
C= *_i32(a,uint32(b)+28)
ab=int32(*_u8(a,uint32(C)))
if ab!=0{goto f
}
if f==C{goto f
}
if uint32(B)<65536{D=B
goto r
}
f:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9130350,116,9294554)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=0
Fn17930(m,34,143,r,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(d)+4)
ag= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+12)=ag
*_i32(a,uint32(b)+8)=9358681
*_i32(a,uint32(b)+4)=af
*_i32(a,uint32(b))=9358730
Fn17926(m,4,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
H=r
goto e
p:i=f
p=9403095
y:W=int32(*_i8(a,uint32(i)))
q=Fn18778(m,W)
a=m.M
X=int32(*_i8(a,uint32(p)))
x=Fn18778(m,X)
a=m.M
if q!=x{z=x
goto z
}
y=1
Y=int32(*_u8(a,uint32(i)))
if Y!=0{i=i+y
p=p+y
goto y
}
z=q
z:if q-z!=0{goto x
}
A=24359832
goto q
d:goto w
s:F= -1
goto t
}
func Fn20204(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab int32
var f,n,o,p,q,r,s,t,g,ac,ad,y,z,u,c,i int64
var v,d,e,h,C,j,k,D,E,l,F,w,G,A,x,H int64
var I,B,J int64
K=m.G0
b=K-16
m.G0=b
if l1&7!=0{L=int32(*_u8(a,uint32(l1)+15))
*_u8(a,uint32(b))=uint8(L)
N=int32(*_u8(a,uint32(l1)+14))
*_u8(a,uint32(b)+1)=uint8(N)
O=int32(*_u8(a,uint32(l1)+13))
*_u8(a,uint32(b)+2)=uint8(O)
P=int32(*_u8(a,uint32(l1)+12))
*_u8(a,uint32(b)+3)=uint8(P)
Q=int32(*_u8(a,uint32(l1)+11))
*_u8(a,uint32(b)+4)=uint8(Q)
R=int32(*_u8(a,uint32(l1)+10))
*_u8(a,uint32(b)+5)=uint8(R)
S=int32(*_u8(a,uint32(l1)+9))
*_u8(a,uint32(b)+6)=uint8(S)
T=int32(*_u8(a,uint32(l1)+8))
*_u8(a,uint32(b)+7)=uint8(T)
U=int32(*_u8(a,uint32(l1)+7))
*_u8(a,uint32(b)+8)=uint8(U)
V=int32(*_u8(a,uint32(l1)+6))
*_u8(a,uint32(b)+9)=uint8(V)
W=int32(*_u8(a,uint32(l1)+5))
*_u8(a,uint32(b)+10)=uint8(W)
X=int32(*_u8(a,uint32(l1)+4))
*_u8(a,uint32(b)+11)=uint8(X)
Y=int32(*_u8(a,uint32(l1)+3))
*_u8(a,uint32(b)+12)=uint8(Y)
Z=int32(*_u8(a,uint32(l1)+2))
*_u8(a,uint32(b)+13)=uint8(Z)
aa=int32(*_u8(a,uint32(l1)+1))
*_u8(a,uint32(b)+14)=uint8(aa)
ab=int32(*_u8(a,uint32(l1)))
*_u8(a,uint32(b)+15)=uint8(ab)
f= *_i64(a,uint32(b))
n=56
o=65280
p=40
q=16711680
r=24
s=4278190080
t=8
g= *_i64(a,uint32(b)+8)
y=f<<(uint(n)%64)|f&o<<(uint(p)%64)|(f&q<<(uint(r)%64)|f&s<<(uint(t)%64))|(int64(uint64(f)>>(uint(t)%64))&s|int64(uint64(f)>>(uint(r)%64))&q|(int64(uint64(f)>>(uint(p)%64))&o|int64(uint64(f)>>(uint(n)%64))))
z=g<<(uint(n)%64)|g&o<<(uint(p)%64)|(g&q<<(uint(r)%64)|g&s<<(uint(t)%64))|(int64(uint64(g)>>(uint(t)%64))&s|int64(uint64(g)>>(uint(r)%64))&q|(int64(uint64(g)>>(uint(p)%64))&o|int64(uint64(g)>>(uint(n)%64))))
}else{ac= *_i64(a,uint32(l1)+8)
ad= *_i64(a,uint32(l1))
y=ac
z=ad
}
u=63
c=1
*_i64(a,uint32(b)+8)=y<<(uint(u)%64)|int64(uint64(z)>>(uint(c)%64))
i=0
v= -2233785415175766016
*_i64(a,uint32(b))=(i-z&c)&v^int64(uint64(y)>>(uint(c)%64))
*_i64(a,uint32(l0)+8)=i
*_i64(a,uint32(l0))=i
d= *_i64(a,uint32(b))
e= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l0)+136)=e
*_i64(a,uint32(l0)+128)=d
h=d<<(uint(u)%64)|int64(uint64(e)>>(uint(c)%64))
*_i64(a,uint32(l0)+72)=h
*_i64(a,uint32(l0)+200)=e^h
C=int64(uint64(d)>>(uint(c)%64))
j=C^(i-e&c)&v
*_i64(a,uint32(l0)+64)=j
k=C<<(uint(u)%64)|int64(uint64(h)>>(uint(c)%64))
*_i64(a,uint32(l0)+40)=k
*_i64(a,uint32(l0)+192)=d^j
*_i64(a,uint32(l0)+168)=e^k
D=k^h
*_i64(a,uint32(l0)+104)=D
E=int64(uint64(j)>>(uint(c)%64))
l=E^(i-h&c)&v
*_i64(a,uint32(l0)+32)=l
*_i64(a,uint32(l0)+232)=e^D
*_i64(a,uint32(l0)+160)=d^l
F=j^l
*_i64(a,uint32(l0)+96)=F
w=E<<(uint(u)%64)|int64(uint64(k)>>(uint(c)%64))
*_i64(a,uint32(l0)+24)=w
*_i64(a,uint32(l0)+224)=d^F
*_i64(a,uint32(l0)+152)=e^w
G=w^h
*_i64(a,uint32(l0)+88)=G
A=k^w
*_i64(a,uint32(l0)+56)=A
x=(i-k&c)&v^int64(uint64(l)>>(uint(c)%64))
*_i64(a,uint32(l0)+16)=x
*_i64(a,uint32(l0)+216)=e^G
*_i64(a,uint32(l0)+184)=e^A
*_i64(a,uint32(l0)+144)=x^d
H=A^h
*_i64(a,uint32(l0)+120)=H
I=x^j
*_i64(a,uint32(l0)+80)=I
B=x^l
*_i64(a,uint32(l0)+48)=B
*_i64(a,uint32(l0)+248)=e^H
*_i64(a,uint32(l0)+208)=d^I
*_i64(a,uint32(l0)+176)=d^B
J=B^j
*_i64(a,uint32(l0)+112)=J
*_i64(a,uint32(l0)+240)=J^d
m.G0=b+16
return
}
func Fn20795(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b int32
var c,d,e,f,g,h,i,j,k,l,n,o,p,q,r,s int64
var t,u,v,w,x,y,z,A,B,C,D,E,F,G int64
if l2==0{goto b
}
if l3==0{goto a
}
b= *_i32(a,uint32(l3))
if 424<=uint32(b){goto a
}
return 0
b:if l3!=0{*_i32(a,uint32(l3))=424
return 1
}
return 0
a: *_i64(a,uint32(l2))=3564118898783765835
*_i64(a,uint32(l2)+8)=base.I64_extend_i32_u(l1)
c=int64(*_u32(a,uint32(l0)+372))
*_i64(a,uint32(l2)+16)=c
d=int64(*_u32(a,uint32(l0)+368))
*_i64(a,uint32(l2)+24)=d
e=int64(*_u32(a,uint32(l0)+376))
*_i64(a,uint32(l2)+32)=e
f=int64(*_u8(a,uint32(l0)+380))
*_i64(a,uint32(l2)+40)=f
g=int64(*_i32(a,uint32(l0)+396))
*_i64(a,uint32(l2)+48)=g
h= *_i64(a,uint32(l0))
*_i64(a,uint32(l2)+56)=h
i= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l2)+64)=i
j= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l2)+72)=j
k= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l2)+80)=k
l= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l2)+88)=l
n= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(l2)+96)=n
o= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l2)+104)=o
p= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l2)+112)=p
q= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l2)+120)=q
r= *_i64(a,uint32(l0)+72)
*_i64(a,uint32(l2)+128)=r
s= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l2)+136)=s
t= *_i64(a,uint32(l0)+88)
*_i64(a,uint32(l2)+144)=t
u= *_i64(a,uint32(l0)+96)
*_i64(a,uint32(l2)+152)=u
v= *_i64(a,uint32(l0)+104)
*_i64(a,uint32(l2)+160)=v
w= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l2)+168)=w
x= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l2)+176)=x
y= *_i64(a,uint32(l0)+128)
*_i64(a,uint32(l2)+184)=y
z= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l2)+192)=z
A= *_i64(a,uint32(l0)+144)
*_i64(a,uint32(l2)+200)=A
B= *_i64(a,uint32(l0)+152)
*_i64(a,uint32(l2)+208)=B
C= *_i64(a,uint32(l0)+160)
*_i64(a,uint32(l2)+216)=C
D= *_i64(a,uint32(l0)+168)
*_i64(a,uint32(l2)+224)=D
E= *_i64(a,uint32(l0)+176)
*_i64(a,uint32(l2)+232)=E
F= *_i64(a,uint32(l0)+184)
*_i64(a,uint32(l2)+240)=F
G= *_i64(a,uint32(l0)+192)
*_i64(a,uint32(l2)+248)=G
if l3!=0{goto c
}
d:base.MemoryCopy(m,l2+256,l0+200,int32(168))
return 1
c: *_i32(a,uint32(l3))=424
goto d
}
func Fn21551(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var f,p,c,q,r,d,s,t,l,u,v,n,w,h,x,y int32
var z,A,B,i,C,o,e,D,j,k,E,F,g,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,b int32
f=0
p=m.G0
c=p-128
m.G0=c
q=Fn21552(m,l0,l3)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
if q==0{b=f
goto b
}
d= *_i32(a,uint32(l0+8))
if d==0{goto d
}
v= *_i32(a,uint32(l0)+4)
switch v-1{case 0:goto e
case 1:goto f
default:b=f
}
b:m.G0=c+128
return b
a:return 0
d:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9130851,943,8877765)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
l=0
Fn17930(m,57,129,l,l)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
b=f
goto b
f:T= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(l0)+28)
V= *_i32(a,uint32(l0)+32)
W= *_i32(a,uint32(l0)+36)
X= *_i32(a,uint32(l0)+40)
Y= *_i32(a,uint32(l0)+44)
Z= *_i32(a,uint32(l0)+48)
aa= *_i32(a,uint32(l0)+52)
ab=Fn21553(m,d,T,U,V,W,X,Y,Z,aa,l1,l2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b=ab
goto b
e:n= *_i32(a,uint32(l0))
if n==0{goto g
}
w= *_i32(a,uint32(n)+4)
h=w
h:x= *_i32(a,uint32(l0)+44)
y= *_i32(a,uint32(l0)+40)
z= *_i32(a,uint32(l0)+36)
A= *_i32(a,uint32(l0)+32)
B= *_i32(a,uint32(l0)+28)
i= *_i32(a,uint32(l0)+24)
C= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(l0)+16)
e=Fn18082(m,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if e<=0{b=f
goto b
}
if i!=0{goto i
}
j=e
j:if i!=0{goto k
}
k=24478496
l:if o==0{goto m
}
g=Fn17984(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if g==0{goto c
}
H=Fn17991(m,g,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H<=0{goto c
}
J=Fn17994(m,g,c,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if 0<J{goto n
}
c:Fn17985(m,g)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b=f
goto b
g:h=0
goto h
i:j=B
goto j
k:k=i
goto l
m:E=Fn21539(m,h,d,24478496,e,k,j,l1,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b=E
goto b
n:Fn17985(m,g)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn21553(m,d,o,C,A,z,y,x,c,e,c- -64,e)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{b=f
goto b
}
Q=Fn21539(m,h,d,c- -64,e,k,j,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn18832(m,c- -64,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b=Q
goto b
}
func Fn21688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,p,d,q,e,r,s,t,u,v,w,x,y,z,A,g int32
var B,C,b,D,E,F,G,f,H,I,J,j,K,k,L,N int32
var l,O,P,Q,R,S,n,T,U,V,W,h,X,Y,Z,o int32
var aa,c int32
i=0
p=m.G0
d=p-144
m.G0=d
q= *_i32(a,uint32(l0)+16)
if q==1{goto e
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9126502,788,8893303)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
o=0
Fn17930(m,57,125,o,o)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c= -2
b:m.G0=d+144
return c
e:e= *_i32(a,uint32(l0)+36)
if l1==0{goto f
}
s= *_i32(a,uint32(l2))
t= *_i32(a,uint32(e)+16)
if uint32(s)<uint32(t){goto g
}
x= *_i32(a,uint32(e)+24)
if x!=l4{goto h
}
g= *_i32(a,uint32(l0))
B= *_i32(a,uint32(g)+44)
C= *_i32(a,uint32(g)+48)
b=Fn17752(m,B,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if b==0{goto c
}
E= *_i32(a,uint32(g)+8)
F=Fn17742(m,b,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto c
}
f=0
H=Fn17747(m,b,l3,l4,f)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto i
}
c:Fn17726(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
j=0
Fn17726(m,j)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
c=j
goto b
f:r= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l2))=r
c=1
goto b
g:Fn17928(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17929(m,9126502,734,8695925)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17930(m,57,142,8795603,0)
a=m.M
w=m.ExcPending
if w==0{c=i
goto b
}
a:return 0
h:Fn17928(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
Fn17929(m,9126502,738,8695925)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17930(m,57,158,8417222,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=i
goto b
i:k= *_i32(a,uint32(l0))
L= *_i32(a,uint32(k)+8)
N= *_i32(a,uint32(k)+12)
l=Fn17793(m,L,N,4,d,133,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l==0{h=f
goto d
}
if l4!=l{goto j
}
n= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l0)+4)
U=Fn21686(m,l0,l1,n,b,n,T,l3,d)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{h=f
goto d
}
W= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l2))=W
h=1
d:Fn17726(m,b)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=h
goto b
j:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9126502,749,8695925)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17930(m,57,158,8416452,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn17726(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=f
goto b
}
func Fn21729(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bW,bX,bY,bZ,U,b0,b1,at,b2,b3,b4,au,b5,b6,b7,b8 int32
var av,b9,ca,aw,b,cb,e,cc,cd,ce,cf,cg,ch,ci,cj,ck int32
var cl,ax,cm,c,u,v,cn,co,j,k,f,V,ay,W,az,o int32
var p,aA,aB,X,aC,aD,Y,aE,aF,aG,aH,aI,w,cp,aJ,Z int32
var aK,aa,aL,ab,aM,aN,aO,aP,aQ,x,aR,cq,y,aS,aT,ac int32
var ad,z,aU,aV,cr,A,aW,aX,cs,B,aY,aZ,a0,a1,q,a2 int32
var ct,C,a3,ae,af,D,a4,a5,cu,E,a6,a7,cv,F,a8,a9 int32
var ba,h,bb,G,cw,d,bc,bd,H,I,cx,cy,l,n,g,ag int32
var be,ah,bf,r,s,bg,bh,ai,bi,bj,aj,bk,bl,bm,bn,bo int32
var J,cz,bp,ak,bq,al,br,am,bs,bt,bu,bv,bw,K,bx,cA int32
var L,by,bz,an,ao,N,bA,bB,cB,O,bC,bD,cC,P,bE,bF int32
var bG,bH,t,bI,cD,Q,bJ,ap,aq,R,bK,bL,cE,S,bM,bN int32
var cF,T,bO,bP,bQ,i,ar,bR,bS,bT,cG,cH,cI,cJ,bU,cK int32
var cL,as,cM,bV int32
_=cl
bW= *_i32(a,uint32(l0)+8)
if bW!=0{goto i
}
bX= *_i32(a,uint32(l0)+4)
bY= *_i32(a,uint32(bX)+16)
bZ=Fn17304(m,bY)
a=m.M
U=base.I32_div_s(bZ+7,int32(8))
if l1==0{goto j
}
if l4!=U{goto k
}
if l2==0{goto e
}
b6= *_i32(a,uint32(l2))
if uint32(l4)<=uint32(b6){goto e
}
Fn17928(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17929(m,9126541,399,8654897)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
av=0
Fn17930(m,57,217,av,av)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
return 0
i:bV= -2
l:return bV
j:if U!=0{*_i32(a,uint32(l2))=U
return 1
}
Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9126541,377,8654897)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
at=0
Fn17930(m,57,158,at,at)
a=m.M
b2=m.ExcPending
if b2==0{return 0
}
a:return 0
k:Fn17928(m)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
Fn17929(m,9126541,389,8654897)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
au=0
Fn17930(m,57,142,au,au)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
return 0
e:ca= *_i32(a,uint32(l0)+4)
aw= *_i32(a,uint32(ca)+16)
b=Fn17308(m)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
e=Fn17308(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if aw==0{goto d
}
if b==0{goto d
}
if e==0{goto d
}
cd=Fn17317(m,l3,l4,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd==0{goto d
}
cf=Fn17312(m,e,aw)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf==0{goto d
}
ch=Fn17398(m,e,1)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch!=0{goto m
}
d:Fn17307(m,b)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
Fn17307(m,e)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
return 0
m:cl=24142280
ax=0
cm=m.G0
c=cm-16
if b==0{goto n
}
u= *(*int32)(unsafe.Add(a,_consts[86]))
v= *_i32(a,uint32(b))
cn=int32(*_u8(a,uint32(b)+16))
if cn&4==0{goto o
}
p:j= *_i32(a,uint32(b)+4)
k= *(*int32)(unsafe.Add(a,_consts[87]))
if j<k{goto q
}
f=k
r:if f<=0{x=ax
goto s
}
V=v
ay=ax
W=u
az=f
t:o= *_i32(a,uint32(V))
p= *_i32(a,uint32(W))
aA=o^p
aB=31
X=(o-p^p|aA^o)>>(uint(aB)%32)
*_i32(a,uint32(c)+12)=X
aC= -1
aD=X^aC
*_i32(a,uint32(c)+12)=aD
Y=(p^(o^(p-o)|aA))>>(uint(aB)%32)
*_i32(a,uint32(c)+12)=Y
aE=Y^aC
*_i32(a,uint32(c)+12)=aE
aF=1
aG=aE&(X|ay&aD)|Y&aF
aH=4
aI=az-aF
if aI!=0{V=V+aH
ay=aG
W=W+aH
az=aI
goto t
}
x=aG
s:if j<=k{q=x
goto f
}
aR=j-f
if aR&1!=0{goto u
}
ac=x
ad=f
v:if aR==1{q=ac
goto f
}
z=v+ad<<2
aU=j-ad
aV=ac
w:cr= *_i32(a,uint32(z))
if cr!=0{goto x
}
A= -1
y: *_i32(a,uint32(c)+12)=A
aW= -1
aX=A^aW
*_i32(a,uint32(c)+12)=aX
cs= *_i32(a,uint32(z+4))
if cs!=0{goto z
}
B=aW
A: *_i32(a,uint32(c)+12)=B
aY=B^ -1
*_i32(a,uint32(c)+12)=aY
aZ=1
a0=aY&aZ|B&(aX&aZ|aV&A)
a1=aU-2
if a1!=0{z=z+8
aU=a1
aV=a0
goto w
}
q=a0
f:if k<=j{h=q
goto b
}
a2=k-f
if a2&1!=0{goto B
}
ae=q
af=f
C:if a2==1{h=ae
goto b
}
D=u+af<<2
a4=k-af
a5=ae
D:cu= *_i32(a,uint32(D))
if cu!=0{goto E
}
E= -1
F: *_i32(a,uint32(c)+12)=E
a6= -1
a7=E^a6
*_i32(a,uint32(c)+12)=a7
cv= *_i32(a,uint32(D+4))
if cv!=0{goto G
}
F=a6
H: *_i32(a,uint32(c)+12)=F
a8=F^ -1
*_i32(a,uint32(c)+12)=a8
a9=a8|F&(a7|a5&E)
ba=a4-2
if ba!=0{D=D+8
a4=ba
a5=a9
goto D
}
h=a9
b:bb=h
I:if bb<=0{goto J
}
G=0
cw=m.G0
d=cw-16
if e!=0{goto K
}
bc=G
L:if bc==0{goto M
}
H= *_i32(a,uint32(e))
I= *_i32(a,uint32(b))
cx=int32(*_u8(a,uint32(b)+16))
if cx&4==0{goto N
}
O:l= *_i32(a,uint32(b)+4)
n= *_i32(a,uint32(e)+4)
if l<n{goto P
}
g=n
Q:if g<=0{K=G
goto R
}
ag=I
be=G
ah=H
bf=g
S:r= *_i32(a,uint32(ag))
s= *_i32(a,uint32(ah))
bg=r^s
bh=31
ai=(r-s^s|bg^r)>>(uint(bh)%32)
*_i32(a,uint32(d)+12)=ai
bi= -1
bj=ai^bi
*_i32(a,uint32(d)+12)=bj
aj=(s^(r^(s-r)|bg))>>(uint(bh)%32)
*_i32(a,uint32(d)+12)=aj
bk=aj^bi
*_i32(a,uint32(d)+12)=bk
bl=1
bm=bk&(ai|be&bj)|aj&bl
bn=4
bo=bf-bl
if bo!=0{ag=ag+bn
be=bm
ah=ah+bn
bf=bo
goto S
}
K=bm
R:if l<=n{t=K
goto g
}
bx=l-g
if bx&1!=0{goto T
}
an=K
ao=g
U:if bx==1{t=an
goto g
}
N=I+ao<<2
bA=l-ao
bB=an
V:cB= *_i32(a,uint32(N))
if cB!=0{goto W
}
O= -1
X: *_i32(a,uint32(d)+12)=O
bC= -1
bD=O^bC
*_i32(a,uint32(d)+12)=bD
cC= *_i32(a,uint32(N+4))
if cC!=0{goto Y
}
P=bC
Z: *_i32(a,uint32(d)+12)=P
bE=P^ -1
*_i32(a,uint32(d)+12)=bE
bF=1
bG=bE&bF|P&(bD&bF|bB&O)
bH=bA-2
if bH!=0{N=N+8
bA=bH
bB=bG
goto V
}
t=bG
g:if n<=l{i=t
goto c
}
bI=n-g
if bI&1!=0{goto aa
}
ap=t
aq=g
ab:if bI==1{i=ap
goto c
}
R=H+aq<<2
bK=n-aq
bL=ap
ac:cE= *_i32(a,uint32(R))
if cE!=0{goto ad
}
S= -1
ae: *_i32(a,uint32(d)+12)=S
bM= -1
bN=S^bM
*_i32(a,uint32(d)+12)=bN
cF= *_i32(a,uint32(R+4))
if cF!=0{goto af
}
T=bM
ag: *_i32(a,uint32(d)+12)=T
bO=T^ -1
*_i32(a,uint32(d)+12)=bO
bP=bO|T&(bN|bL&S)
bQ=bK-2
if bQ!=0{R=R+8
bK=bQ
bL=bP
goto ac
}
i=bP
c:ar=i
ah:if 0<=ar{goto ai
}
bR=G
aj:bS=bR
bT=int32(uint32(ar)>>31)
ak:Fn17307(m,b)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn17307(m,e)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if bT==0{goto al
}
cL= *_i32(a,uint32(l0)+4)
as=Fn19364(m,l4,l3,l1,cL,3)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if l2==0{goto h
}
if as<=0{goto h
}
*_i32(a,uint32(l2))=as
h:bV=base.B2i32(0<as)
goto l
n:bb=0-base.B2i32(b==0)
goto I
am:w= *_i32(a,uint32(b)+4)
cp= *(*int32)(unsafe.Add(a,_consts[87]))
aJ=w-cp
if aJ!=0{h=aJ
goto b
}
Z=0
if w<=Z{h=Z
goto b
}
aK=w<<2-4
aa=aK+u
aL=w+1
ab=v+aK
an:aM= *_i32(a,uint32(ab))
aN= *_i32(a,uint32(aa))
if aM==aN{goto ao
}
if uint32(aN)<uint32(aM){goto ap
}
aQ= -1
aq:h=aQ
goto b
o:co=int32(*(*uint8)(unsafe.Add(a,_consts[88])))
if co&4==0{goto am
}
goto p
q:f=j
goto r
ao:aO=4
aP=aL-1
if 2<=aP{aa=aa-aO
aL=aP
ab=ab-aO
goto an
}
h=Z
goto b
ap:aQ=1
goto aq
u:cq= *_i32(a,uint32(v+f<<2))
if cq!=0{goto ar
}
y= -1
as: *_i32(a,uint32(c)+12)=y
aS=y^ -1
*_i32(a,uint32(c)+12)=aS
aT=1
ac=aS&aT|y&x
ad=f+aT
goto v
ar:y=0
goto as
x:A=0
goto y
z:B=0
goto A
B:ct= *_i32(a,uint32(u+f<<2))
if ct!=0{goto at
}
C= -1
au: *_i32(a,uint32(c)+12)=C
a3=C^ -1
*_i32(a,uint32(c)+12)=a3
ae=a3|C&q
af=f+1
goto C
at:C=0
goto au
E:E=0
goto F
G:F=0
goto H
J:bS=111
bT=0
goto ak
K:bc=b
goto L
M:bd=0
ar=base.B2i32(e==bd)-base.B2i32(b==bd)
goto ah
av:J= *_i32(a,uint32(b)+4)
cz= *_i32(a,uint32(e)+4)
bp=J-cz
if bp!=0{i=bp
goto c
}
ak=0
if J<=ak{i=ak
goto c
}
bq=J<<2-4
al=bq+H
br=J+1
am=I+bq
aw:bs= *_i32(a,uint32(am))
bt= *_i32(a,uint32(al))
if bs==bt{goto ax
}
if uint32(bt)<uint32(bs){goto ay
}
bw= -1
az:i=bw
goto c
N:cy=int32(*_u8(a,uint32(e)+16))
if cy&4==0{goto av
}
goto O
P:g=l
goto Q
ax:bu=4
bv=br-1
if 2<=bv{al=al-bu
br=bv
am=am-bu
goto aw
}
i=ak
goto c
ay:bw=1
goto az
T:cA= *_i32(a,uint32(I+g<<2))
if cA!=0{goto aA
}
L= -1
aB: *_i32(a,uint32(d)+12)=L
by=L^ -1
*_i32(a,uint32(d)+12)=by
bz=1
an=by&bz|L&K
ao=g+bz
goto U
aA:L=0
goto aB
W:O=0
goto X
Y:P=0
goto Z
aa:cD= *_i32(a,uint32(H+g<<2))
if cD!=0{goto aC
}
Q= -1
aD: *_i32(a,uint32(d)+12)=Q
bJ=Q^ -1
*_i32(a,uint32(d)+12)=bJ
ap=bJ|Q&t
aq=g+1
goto ab
aC:Q=0
goto aD
ad:S=0
goto ae
af:T=0
goto ag
ai:bR=132
goto aj
al:Fn17928(m)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
Fn17929(m,9126541,435,8654897)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
bU=0
Fn17930(m,4,bS,bU,bU)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
return 0
}
func Fn21924(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,h,l,n,c,o,d,p,q,r,s,t,u,v,i int32
var w,x,y,z,A,B,C,j,D,E,F,G,H,e int32
var f,g,I,J,K,L,N,O,P,Q int64
k=m.G0
b=k-112
m.G0=b
h=1
l= *_i32(a,uint32(l0)+40)
if l==0{e=h
goto c
}
if l1&3==0{e=h
goto c
}
n= *_i32(a,uint32(l0)+32)
if n==0{e=h
goto c
}
c= *_i32(a,uint32(l0))
o= *_i32(a,uint32(c)+20)
d=Fn18826(m,o,9121808,116)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
if d==0{goto b
}
f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
if l1&1!=0{goto d
}
g=6148914691236517205
*_i64(a,uint32(b)+104)=g
*_i64(a,uint32(b)+96)=g
*_i64(a,uint32(b)+88)=g
*_i64(a,uint32(b)+80)=g
t= *_i32(a,uint32(c)+20)
u=Fn20921(m,d,t,b+48,b+80,l0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
i=u
e:if i!=1{goto b
}
w= *_i32(a,uint32(c)+20)
x=Fn20925(m,b+16,d,w,l0)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x!=1{goto b
}
I= *_i64(a,uint32(b)+16)
J= *_i64(a,uint32(b)+48)
K= *_i64(a,uint32(b)+24)
L= *_i64(a,uint32(b)+56)
N= *_i64(a,uint32(b+32))
O= *_i64(a,uint32(b- -64))
P= *_i64(a,uint32(b+40))
Q= *_i64(a,uint32(b+72))
if I^J|(K^L)|(N^O|(P^Q))!=0{goto b
}
j=1
f:Fn18832(m,b+80,32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn18832(m,b+48,32)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn18832(m,b+16,32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(c)+20)
Fn18831(m,d,G,9121808,159)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=j
c:m.G0=b+112
return e
b:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9121808,151,8464056)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B= *_i32(a,uint32(c))
*_i32(a,uint32(b))=B
Fn17930(m,57,158,8891171,b)
a=m.M
C=m.ExcPending
if C==0{j=0
goto f
}
a:return 0
d:q= *_i32(a,uint32(c)+20)
r=Fn20924(m,d,q,b+48,l0)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
i=r
goto e
}
func Fn22066(m*base.Module,l0 int32,l1 int32,l2 int32)int32{b:=m.M
var f,c,K,i,L,z,p,A,N,a,q,B,C,g,O,D int32
var P,Q,R,j,d,r,k,s,t,E,F,S,T,U,G,H int32
var u,l,v,n,V,w,W,X,x,I,Y,Z,aa,J,y,o int32
var h,e int32
f=0
c= *(*int32)(unsafe.Add(b,uint32(l0)+4))
K=m.G0
i=K-2048
m.G0=i
L= *(*int32)(unsafe.Add(b,uint32(c)+132))
if L== -1{e=f
goto a
}
if l2==0{goto d
}
z= *(*int32)(unsafe.Add(b,uint32(c)))
p=0
if z==p{a=p
goto e
}
A= *(*int32)(unsafe.Add(b,uint32(z)))
if A==0{a=p
goto e
}
N= *(*int32)(unsafe.Add(b,uint32(A)+4))
a=N
e:if a==0{e=f
goto a
}
q= *(*int32)(unsafe.Add(b,uint32(c)+132))
if 0<q{goto f
}
j=l1
d=l2
g:r=base.I32_div_u_s(d-1,a)
k=base.I32_div_s(int32(2048),a)
if k!=0{goto h
}
if uint32(d)<=uint32(a){o=j
h=d
goto c
}
x=j
I=d
i:Y= *(*int32)(unsafe.Add(b,uint32(c)))
Z=Fn18075(m,Y,c+68,x,a)
b=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if Z<=0{e=f
goto a
}
J=x+a
y=I-a
if uint32(a)<uint32(y){x=J
I=y
goto i
}
o=J
h=y
c:if h!=0{goto j
}
k: *(*int32)(unsafe.Add(b,uint32(c)+132))=h
d:e=1
a:m.G0=i+2048
return e
f:B=c+100
C=a-q
if uint32(l2)<uint32(C){goto l
}
g=C
m:if g!=0{goto n
}
o:O= *(*int32)(unsafe.Add(b,uint32(c)+132))
*(*int32)(unsafe.Add(b,uint32(c)+132))=O+g
D=l2-g
if D==0{goto d
}
P= *(*int32)(unsafe.Add(b,uint32(c)))
Q=Fn18075(m,P,c+68,B,a)
b=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q<=0{e=f
goto a
}
j=g+l1
d=D
goto g
l:g=l2
goto m
n:base.MemoryCopy(m,q+B,l1,g)
goto o
b:return 0
h:if uint32(k)<uint32(r){goto p
}
l=j
v=d
n=r
q:if n==0{o=l
h=v
goto c
}
V= *(*int32)(unsafe.Add(b,uint32(c)))
w=a*n
W=Fn18075(m,V,i,l,w)
b=m.M
X=m.ExcPending
if X!=0{goto b
}
if W<=0{e=f
goto a
}
if a!=0{goto r
}
s:o=w+l
h=v-w
goto c
p:s=a*k
t=j
E=d
F=r
t:S= *(*int32)(unsafe.Add(b,uint32(c)))
T=Fn18075(m,S,i,t,s)
b=m.M
U=m.ExcPending
if U!=0{goto b
}
if T<=0{e=f
goto a
}
G=s+t
H=E-s
u=F-k
if uint32(k)<uint32(u){t=G
E=H
F=u
goto t
}
l=G
v=H
n=u
goto q
r:base.MemoryCopy(m,c+68,i+(n-1)*a,a)
goto s
j:base.MemoryCopy(m,c+100,o,h)
goto k
}
func Fn22671(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var R,e,x,y,z,A,d,f,p,g,q,B,r,b,s,S int32
var C,T,c,D,U,h,i,t,u,E,F,V,W,G,j,H int32
var I,k,v,w,J,K,X,L,Y,l,N,O,n,o,P,Z int32
var Q int32
var aa,ab,ac,ad int64
R=m.G0
e=R-16
m.G0=e
x= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(e)+12)=x
if l3!=0{y=l0+128
z=1073741824
if uint32(z)<=uint32(l3){A=z
}else{A=l3
}
d=l0+32
p=l1
q=l2
r=l3
s=A
f=p
g=q
B=r
b=s
for{S=int32(*_u8(a,uint32(l0)+80))
C=1
T=m.G0
c=T-16
m.G0=c
D=e+12
U= *_i32(a,uint32(D))
h=U&7
if int32(uint32(S)>>(uint(C)%32))&C!=0{if b==0{n=h
}else{i=h
t=g
u=f
E=b
for{if i==0{aa= *_i64(a,uint32(d))
*_i64(a,uint32(c)+8)=aa
Fn20497(m,c+8,y,1)
a=m.M
ab= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d))=ab
}else{}
F=i+d
V=int32(*_u8(a,uint32(F)))
W=int32(*_u8(a,uint32(t)))
G=V^W
*_u8(a,uint32(u))=uint8(G)
*_u8(a,uint32(F))=uint8(G)
j=1
H=(i+j)&7
I=E-j
if I!=0{i=H
t=t+j
u=u+j
E=I
continue
}
break
break
}
n=H
}
}else{if b==0{n=h
}else{k=h
v=g
w=f
J=b
for{if k==0{ac= *_i64(a,uint32(d))
*_i64(a,uint32(c)+8)=ac
Fn20497(m,c+8,y,1)
a=m.M
ad= *_i64(a,uint32(c)+8)
*_i64(a,uint32(d))=ad
}else{}
K=k+d
X=int32(*_u8(a,uint32(K)))
L=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(K))=uint8(L)
Y=L^X
*_u8(a,uint32(w))=uint8(Y)
l=1
N=(k+l)&7
O=J-l
if O!=0{k=N
v=v+l
w=w+l
J=O
continue
}
break
break
}
n=N
}
}
*_i32(a,uint32(D))=n
m.G0=c+16
o=B-b
if uint32(o)<uint32(b){P=o
}else{P=b
}
if o!=0{p=f+b
q=g+b
r=o
s=P
f=p
g=q
B=r
b=s
continue
}
break
break
}
Z= *_i32(a,uint32(e)+12)
Q=Z
}else{Q=x
}
*_i32(a,uint32(l0)+108)=Q
m.G0=e+16
return 1
}
func Fn22721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a5,o,af,b,ag,ah,k,t,R,u,S,ai,T,c,U,a6 int32
var aj,a7,d,ak,a8,v,w,V,W,al,x,am,an,ao,e,p int32
var X,y,f,ap,Y,a9,ba,z,A,aq,ar,g,bb,bc,as,l int32
var at,q,au,B,av,aw,Z,ax,C,D,bd,ay,be,az,bf,aA int32
var bg,aB,aC,aD,bh,bi,aE,E,aF,aG,F,aa,ab,aH,G,aI int32
var aJ,aK,h,r,ac,H,i,aL,ad,bj,bk,I,J,aM,aN,j int32
var bl,bm,aO,n,aP,s,aQ,K,aR,aS,ae,aT,L,N,bn,aU int32
var bo,aV,bp,aW,bq,aX,aY,aZ,br,a0,bs,O,a1,a2,P,Q int32
var a3,bt,a4 int32
var bu,bv,bw,bx int64
a5=m.G0
o=a5-16
m.G0=o
af= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(o)+12)=af
if l3!=0{b=l0+128
ag=1073741824
if uint32(ag)<=uint32(l3){ah=ag
}else{ah=l3
}
k=l0+32
R=l1
S=l2
T=l3
U=ah
t=R
u=S
ai=T
c=U
for{a6=int32(*_u8(a,uint32(l0)+80))
aj=1
a7=m.G0
d=a7-16
m.G0=d
ak=o+12
a8= *_i32(a,uint32(ak))
v=a8&7
if int32(uint32(a6)>>(uint(aj)%32))&aj!=0{if c==0{P=v
}else{w=v
V=u
W=t
al=c
for{if w==0{bu= *_i64(a,uint32(k))
*_i64(a,uint32(d)+8)=bu
x=d+8
am= *_i32(a,uint32(x)+4)
an=16
ao= *_i32(a,uint32(x))
e=int32(uint32(am)>>(uint(an)%32))
p=am
X=ao
y=int32(uint32(ao)>>(uint(an)%32))
f=b
ap=3
Y=5
for{a9= *_i32(a,uint32(f+12))
ba= *_i32(a,uint32(f))
z= -1
A=65535
aq=(ba+(y&(e^z)+X+e&p))&A
ar=1
g=aq<<(uint(ar)%32)|int32(uint32(aq)>>15)
bb= *_i32(a,uint32(f+8))
bc= *_i32(a,uint32(f+4))
as=(bc+y+p&(g^z)+e&g)&A
l=as<<2|int32(uint32(as)>>14)
at=(bb+p+e&(l^z)+g&l)&A
q=at<<3|int32(uint32(at)>>13)
au=(a9+e+g&(q^z)+q&l)&A
B=au<<5|int32(uint32(au)>>11)
av=f+16
aw=Y-ar
if aw!=0{e=B
p=q
X=g
y=l
f=av
Y=aw
continue
}
Z=ap-1
if Z!=0{if Z==2{ax=6
}else{ax=5
}
C=63
D=2
bd= *_i32(a,uint32(b+B&C<<(uint(D)%32)))
ay=bd+g
be= *_i32(a,uint32(b+ay&C<<(uint(D)%32)))
az=be+l
bf= *_i32(a,uint32(b+az&C<<(uint(D)%32)))
aA=bf+q
bg= *_i32(a,uint32(b+aA&C<<(uint(D)%32)))
e=bg+B
p=aA
X=ay
y=az
f=av
ap=Z
Y=ax
continue
}
break
break
}
aB=65535
aC=16
*_i32(a,uint32(x)+4)=q&aB|B<<(uint(aC)%32)
*_i32(a,uint32(x))=g&aB|l<<(uint(aC)%32)
bv= *_i64(a,uint32(d)+8)
*_i64(a,uint32(k))=bv
}else{}
aD=w+k
bh=int32(*_u8(a,uint32(aD)))
bi=int32(*_u8(a,uint32(V)))
aE=bh^bi
*_u8(a,uint32(W))=uint8(aE)
*_u8(a,uint32(aD))=uint8(aE)
E=1
aF=(w+E)&7
aG=al-E
if aG!=0{w=aF
V=V+E
W=W+E
al=aG
continue
}
break
break
}
P=aF
}
}else{if c==0{P=v
}else{F=v
aa=u
ab=t
aH=c
for{if F==0{bw= *_i64(a,uint32(k))
*_i64(a,uint32(d)+8)=bw
G=d+8
aI= *_i32(a,uint32(G)+4)
aJ=16
aK= *_i32(a,uint32(G))
h=int32(uint32(aI)>>(uint(aJ)%32))
r=aI
ac=aK
H=int32(uint32(aK)>>(uint(aJ)%32))
i=b
aL=3
ad=5
for{bj= *_i32(a,uint32(i+12))
bk= *_i32(a,uint32(i))
I= -1
J=65535
aM=(bk+(H&(h^I)+ac+h&r))&J
aN=1
j=aM<<(uint(aN)%32)|int32(uint32(aM)>>15)
bl= *_i32(a,uint32(i+8))
bm= *_i32(a,uint32(i+4))
aO=(bm+H+r&(j^I)+h&j)&J
n=aO<<2|int32(uint32(aO)>>14)
aP=(bl+r+h&(n^I)+j&n)&J
s=aP<<3|int32(uint32(aP)>>13)
aQ=(bj+h+j&(s^I)+s&n)&J
K=aQ<<5|int32(uint32(aQ)>>11)
aR=i+16
aS=ad-aN
if aS!=0{h=K
r=s
ac=j
H=n
i=aR
ad=aS
continue
}
ae=aL-1
if ae!=0{if ae==2{aT=6
}else{aT=5
}
L=63
N=2
bn= *_i32(a,uint32(b+K&L<<(uint(N)%32)))
aU=bn+j
bo= *_i32(a,uint32(b+aU&L<<(uint(N)%32)))
aV=bo+n
bp= *_i32(a,uint32(b+aV&L<<(uint(N)%32)))
aW=bp+s
bq= *_i32(a,uint32(b+aW&L<<(uint(N)%32)))
h=bq+K
r=aW
ac=aU
H=aV
i=aR
aL=ae
ad=aT
continue
}
break
break
}
aX=65535
aY=16
*_i32(a,uint32(G)+4)=s&aX|K<<(uint(aY)%32)
*_i32(a,uint32(G))=j&aX|n<<(uint(aY)%32)
bx= *_i64(a,uint32(d)+8)
*_i64(a,uint32(k))=bx
}else{}
aZ=F+k
br=int32(*_u8(a,uint32(aZ)))
a0=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(aZ))=uint8(a0)
bs=a0^br
*_u8(a,uint32(ab))=uint8(bs)
O=1
a1=(F+O)&7
a2=aH-O
if a2!=0{F=a1
aa=aa+O
ab=ab+O
aH=a2
continue
}
break
break
}
P=a1
}
}
*_i32(a,uint32(ak))=P
m.G0=d+16
Q=ai-c
if uint32(Q)<uint32(c){a3=Q
}else{a3=c
}
if Q!=0{R=t+c
S=u+c
T=Q
U=a3
t=R
u=S
ai=T
c=U
continue
}
break
break
}
bt= *_i32(a,uint32(o)+12)
a4=bt
}else{a4=af
}
*_i32(a,uint32(l0)+108)=a4
m.G0=o+16
return 1
}
func Fn23192(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,x,y,z,A,B,C,f,D,h,k,E,F,c,G,H int32
var e,I,b,d,J,g,K,l,L,o,N,O,P,Q,n,R int32
var S,T,U,V,W,X,i,r,p,s,Y int32
var Z,t,aa,u,j,ab,v,ac,ad,w,ae int64
q=0
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
A= *_i32(a,uint32(l0)+228)
B= *_i32(a,uint32(A)+52)
C= *(*int32)(unsafe.Add(a,_consts[89]))
f=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,B,l1,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if f==0{i=q
goto b
}
h= *_i32(a,uint32(l0)+228)
k= *_i32(a,uint32(f)+4)
E= *_i32(a,uint32(k))
if E!=0{goto g
}
F= *_i32(a,uint32(f)+4)
c=F
h:j=0
*_i64(a,uint32(c)+40)=j
*_i64(a,uint32(c)+32)=j
*_i64(a,uint32(c)+24)=j
*_i64(a,uint32(c)+16)=j
G= *_i32(a,uint32(f))
*_i64(a,uint32(c)+48)=j
*_i32(a,uint32(c))=f
*_i32(a,uint32(c)+12)=h
*_i32(a,uint32(c)+8)=c+48
H=1
*_u16(a,uint32(c)+28)=uint16(H)
*_i32(a,uint32(c)+24)=l1
*_i32(a,uint32(c)+4)=G
e= *_i32(a,uint32(f)+4)
I= *_i32(a,uint32(e))
if I==0{c=e
goto h
}
ab= *_i64(a,uint32(h)+16)
v=1
*_i64(a,uint32(h)+16)=ab+v
ac= *_i64(a,uint32(e)+32)
*_i64(a,uint32(e)+32)=ac+v
if e==0{i=q
goto b
}
ad= *_i64(a,uint32(e)+32)
b=e
w=ad
i:if w==1{goto j
}
o=Fn23188(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if o==0{goto k
}
l:Q=int32(*_u8(a,uint32(b)+28))
if Q&32!=0{goto m
}
Fn22906(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=o
b:r= *_i32(a,uint32(l0)+96)
if r!=0{goto n
}
d:Y=m.G0
m.G0=Y+32
return i
f:base.Wasm_trap_unreachable()
for{}
a:return 0
g:Z= *_i64(a,uint32(h)+16)
t=1
*_i64(a,uint32(h)+16)=Z+t
aa= *_i64(a,uint32(k)+32)
u=aa+t
*_i64(a,uint32(k)+32)=u
b=k
w=u
goto i
c:ae= *_i64(a,uint32(d)+16)
*_i64(a,uint32(d)+16)=ae-1
U= *_i32(a,uint32(d)+52)
V= *_i32(a,uint32(b))
W= *(*int32)(unsafe.Add(a,_consts[90]))
m.T0[W].(func(*base.Module,int32,int32,int32))(m,U,V,1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
i=0
goto b
e: *_i32(a,uint32(g)+40)=l
goto c
j:d= *_i32(a,uint32(b)+12)
J=int32(*_u8(a,uint32(b)+28))
if J&2==0{goto c
}
g= *_i32(a,uint32(b)+44)
K= *_i32(a,uint32(d)+8)
if b==K{goto o
}
p:l= *_i32(a,uint32(b)+40)
if l==0{goto q
}
*_i32(a,uint32(l)+44)=g
if g!=0{goto e
}
*_i32(a,uint32(d))=l
goto c
o: *_i32(a,uint32(d)+8)=g
goto p
r:L=2
*_u8(a,uint32(d)+41)=uint8(L)
*_i32(a,uint32(d))=0
goto c
q: *_i32(a,uint32(d)+4)=g
if g==0{goto r
}
goto e
k:O= *_i32(a,uint32(l0)+216)
m.T0[O].(func(*base.Module,int32))(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto l
m:n= *_i32(a,uint32(b)+20)
R= *_i32(a,uint32(n)+144)
*_i32(a,uint32(n)+144)=b
*_i32(a,uint32(b)+16)=R
S= *_i32(a,uint32(n)+128)
*_i32(a,uint32(n)+128)=S-1
i=o
goto b
n:p=r
s: *_i32(a,uint32(p)+20)=1
s= *_i32(a,uint32(p)+48)
if s!=0{p=s
goto s
}
goto d
goto d
}
func Fn23332(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var h,F,b,G,i,s,j,t,u,H,v,w,I,k,d,e int32
var f,g,l,n,J,c,K,L,x,N,y,o,p,O,q,P int32
var z,A,Q,R,B,S,C,D,E,r int32
h=0
F=m.G0
b=F-16
m.G0=b
if l5<=h{r=h
goto a
}
G= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l0)+56)
s=l6+40
j=s
t= -1
d:u=t+1
H= *_i32(a,uint32(j))
v=j+4
if H<=l4{j=v
t=u
goto d
}
w=1
I= *_i32(a,uint32(v-28))
k=l3
d=l4+w
e=I
f=u
g=G
l=l4<<(uint(w)%32)
n=l4<<2
e:J= *_i32(a,uint32(l6)+12)
c=int32(*_u16(a,uint32(J+l)))
K=int32(*_u8(a,uint32(i)+1))
if K==0{goto f
}
g:x=Fn23304(m,l0,c,b+12)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if x!=0{o=x
p=g
goto h
}
i:if g-l1<c{goto j
}
y=g-c
o=y
p=y
h:O= *_i32(a,uint32(l6)+8)
q= *_i32(a,uint32(O+n))
if uint32(e)<=uint32(q){goto c
}
if uint32(c+q)<=uint32(e){goto c
}
*_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=81002
*_i32(a,uint32(b))=8713303
Fn22847(m,11,9158234,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
j:r=1
a:m.G0=b+16
return r
k: *_i32(a,uint32(l2))=p
r=h
goto a
c:if c!=0{goto l
}
m:z=o-i
A=8
Q=z<<(uint(A)%32)|int32(uint32(z&65280)>>(uint(A)%32))
*_u16(a,uint32(k))=uint16(Q)
if d<l4+l5{goto n
}
goto k
f:L=int32(*_u8(a,uint32(i)+2))
if L==0{goto i
}
goto g
b:return 0
l:base.MemoryCopy(m,o,q,c)
goto m
n:R= *_i32(a,uint32(s+f<<2))
if R<=d{goto o
}
C=e
D=f
p:E=2
k=k+E
d=d+1
e=C
f=D
g=p
l=l+E
n=n+4
goto e
o:B=f+1
S= *_i32(a,uint32(l6+16+B<<2))
C=S
D=B
goto p
}
func Fn23502(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var A,c,B,C,k,l,n,f,o,D,p,q,r,E,F,b int32
var G,d,s,H,I,t,J,K,L,N,O,u,v,e,P,g int32
var h,i,w,Q,R,x,y,z,S,T,U,j int32
A=m.G0
c=A-16
m.G0=c
B=int32(*_u8(a,uint32(l1)+23))
if B&1!=0{goto e
}
q=l1+52
f:r=0
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(q))
b=Fn23040(m,l0,r,E,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d= *_i32(a,uint32(l1)+16)
if d==0{goto b
}
s= *_i32(a,uint32(l0))
H= *_i32(a,uint32(s)+528)
if H==0{goto g
}
h:Fn22849(m,s,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
b: *_i32(a,uint32(l1)+16)=b
K=int32(*_u16(a,uint32(l1)+21))
L=K|1024
*_u16(a,uint32(l1)+21)=uint16(L)
if b==0{j=r
goto c
}
N= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=N+1
O=int32(*_u8(a,uint32(l1)+21))
if O&2==0{goto d
}
u= *_i32(a,uint32(l1)+40)
v= *_i32(a,uint32(b)+8)
if v!=0{goto i
}
j:z=0
*_i32(a,uint32(c)+4)=z
*_i32(a,uint32(c))=u
Fn22913(m,l0,8621073,c)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=int32(*_u16(a,uint32(l0)+27))
U=T|256
*_u16(a,uint32(l0)+27)=uint16(U)
j=z
c:m.G0=c+16
return j
e:C= *_i32(a,uint32(l0))
k= *_i32(a,uint32(C)+16)
l= *_i32(a,uint32(l1)+52)
if l==0{goto k
}
n= -1
f=k+12
l:o=n+1
D= *_i32(a,uint32(f))
if D!=l{n=o
f=f+16
goto l
}
p=o
m:q=k+p<<4
goto f
k:p= -32768
goto m
a:return 0
g:I= *_i32(a,uint32(d)+24)
t=I-1
*_i32(a,uint32(d)+24)=t
if t!=0{goto b
}
goto h
d:j=b
goto c
i:e=v
n:P= *_i32(a,uint32(e))
g=u
h=P
o:i=int32(*_u8(a,uint32(h)))
w=int32(*_u8(a,uint32(g)))
if i==w{goto p
}
Q=int32(*_u8(a,uint32(i)+uint32(_consts[91])))
R=int32(*_u8(a,uint32(w)+uint32(_consts[91])))
if Q!=R{goto q
}
r:x=1
g=g+x
h=h+x
goto o
q:y= *_i32(a,uint32(e)+20)
if y!=0{e=y
goto n
}
goto j
p:if i!=0{goto r
}
*_i32(a,uint32(l1)+44)=e
goto d
}
func Fn23716(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var r,s,t,c,i,u,v,j,w,d,k,g,x,e,y,z int32
var A,B,l,C,D,f,E,F,n,h,G,H,I,J,b,K int32
var o,L,N,p,O,P,q,Q,R int32
var S int64
_,_=z,Q
r=m.G0
s=m.G4
if r-s<65536{goto c
}
t=m.G0
c=t-32
m.G0=c
i=int32(*_u8(a,uint32(l2)))
if i==44{goto d
}
d=l2
k=i
e:switch k&255-45{case 0,9:goto f
default:}
a:m.G0=c+32
return
c:base.Wasm_trap_unreachable()
for{}
f:g= *_i32(a,uint32(d)+12)
x=int32(*_u8(a,uint32(g)))
if x!=168{goto a
}
e= *_i32(a,uint32(d)+16)
*_i32(a,uint32(c)+12)=15580
*_i32(a,uint32(c)+8)=15581
*_i32(a,uint32(c)+4)=0
y=1
*_u16(a,uint32(c)+24)=uint16(y)
if e!=0{goto g
}
h:l=Fn23080(m,l0,d)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if l!=0{goto i
}
j:f=int32(*_i16(a,uint32(g)+32))
if f<0{goto a
}
E= *_i32(a,uint32(l1)+12)
F= *_i32(a,uint32(E)+4)
n=int32(*_u8(a,uint32(F+f*12)+5))
if uint32(n)<66{goto a
}
if l5!=0{goto k
}
if 62<uint32(f){goto a
}
S= *_i64(a,uint32(l3))
*_i64(a,uint32(l3))=S&base.I64_rotl(int64(-2),base.I64_extend_i32_u(f))
goto a
d:u= *_i32(a,uint32(l2)+16)
Fn23716(m,l0,l1,u,l3,l4,l5)
a=m.M
v=m.ExcPending
if v==0{j= *_i32(a,uint32(l2)+12)
w=int32(*_u8(a,uint32(j)))
d=j
k=w
goto e
}
b:return
g:z=Fn23462(m,c+4,e)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
B=int32(*_u16(a,uint32(c)+24))
if B==0{goto a
}
goto h
i:D= *_i32(a,uint32(l)+12)
if D!=15583{goto a
}
goto j
k:h= *_i32(a,uint32(l0))
if h!=0{goto l
}
I=Fn22859(m,24)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
b=I
m:if b==0{goto a
}
K=int32(*_u8(a,uint32(l5)+12))
if e!=0{goto n
}
p=0
o: *_i32(a,uint32(b))=p
*_i32(a,uint32(b)+8)=l4
*_u8(a,uint32(b)+17)=uint8(n)
O= *_i32(a,uint32(l5)+16)
*_i32(a,uint32(b)+4)=O
*_u8(a,uint32(b)+16)=uint8(base.B2i32(K&72!=0))
P=int32(*_i16(a,uint32(g)+32))
*_i32(a,uint32(b)+12)=P
q= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=b
*_i32(a,uint32(b)+20)=q
if q!=0{goto a
}
Q=Fn23516(m,l0,15674,l0+84)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
goto a
l:G=Fn22872(m,h,24)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
b=G
goto m
n:o=0
L=Fn23499(m,h,e,o,o)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
p=L
goto o
}
func Fn24249(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,b,u,v,d,w,x,y,l,z,A,n,o,e,B,f int32
var C,D,E,F,G,H,I,J,K,g,h,L,p,N,i,O int32
var P,Q,R,S,c,T,U,V,W,q,X,j int32
var k,Y,Z,r,aa,s int64
_,_,_,_=F,H,J,T
t= *_i32(a,uint32(l1)+20)
if t!=0{goto g
}
h:j=0
c:return j
g:k= *_i64(a,uint32(l1)+8)
b= *_i32(a,uint32(l0)+76)
u=Fn23021(m,b,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if k==0{goto b
}
if u!=0{goto b
}
d= *_i32(a,uint32(b)+100)
w=int32(*_u8(a,uint32(d)+17))
if w&144!=0{goto i
}
y=4
*_u16(a,uint32(d)+16)=uint16(y)
*_i64(a,uint32(d))=k
b:Y=int64(*_i32(a,uint32(l0)+16))
l= *_i32(a,uint32(l1)+24)
z=Fn23021(m,b,1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z!=0{goto d
}
if l==0{goto d
}
n= *_i32(a,uint32(b)+100)
o=0
e=Fn22917(m,n+40,l,Y,o,o)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f= *_i32(a,uint32(b))
C=int32(*_u8(a,uint32(f)+84))
*_u8(a,uint32(n)+58)=uint8(C)
if e!=0{goto j
}
k:H=Fn22901(m,b)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(l1)+20)=0
l:h= *_i32(a,uint32(b))
Z= *_i64(a,uint32(b)+136)
if 0<Z{goto m
}
n:p=Fn22911(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i=0
*_i32(a,uint32(b)+36)=i
O=1
*_u8(a,uint32(b)+151)=uint8(O)
r=0
*_i64(a,uint32(b)+40)=r
P=65282
*_u16(a,uint32(b)+148)=uint16(P)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=r
*_i32(a,uint32(b)+48)=i
if p==i{goto o
}
e:R=Fn22912(m,h,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
f:T=Fn23021(m,b,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
aa= *_i64(a,uint32(l1)+8)
if aa!=0{j=c
goto c
}
if c!=0{j=c
goto c
}
V= *_i32(a,uint32(l0)+12)
s= *_i64(a,uint32(V)+40)
W=base.I32_rem_u_s(base.I32_wrap_i64(s),int32(97))
q=l0+W<<2
X= *_i32(a,uint32(q)+112)
*_i32(a,uint32(l1)+28)=X
*_i64(a,uint32(l1)+8)=s
*_i32(a,uint32(q)+112)=l1
goto h
a:return 0
i:Fn22916(m,d,k)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto b
d:J=Fn22901(m,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g=0
*_i32(a,uint32(l1)+20)=g
if b==g{c=g
goto f
}
goto l
j: *_i32(a,uint32(f)+64)=e
Fn22921(m,f,e)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(b))
F=Fn22912(m,E,e)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto k
m:Fn22910(m,h,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto n
o:Q=int32(*_u8(a,uint32(h)+87))
if Q==0{c=0
goto f
}
goto e
goto e
}
func Fn24378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{c:=m.M
var a,b,o,p,t,u,v,z,w,d,q,x,f,e,y,g int32
var h,i,j,k,l,r,s,n int32
a=0
if l2!=0{goto h
}
i:if l3!=0{goto j
}
k:if l1==0{g=a
h=a
i=a
j=a
goto a
}
b=a
l:o=l0+b
p=int32(*(*uint8)(unsafe.Add(c,uint32(o))))
if p==0{goto m
}
if uint32((p-48)&255)<10{goto d
}
switch p-37{case 0:goto n
default:g=b
h=b
i=a
j=a
case 9,21,28,29,30,31,32,33,60,61,62,63,64,65:goto d
}
a:if l1!=h{n=a
goto c
}
k=g
l=i
r=j
e:if l2==0{goto f
}
if k==0{goto f
}
*(*int32)(unsafe.Add(c,uint32(l2)+4))=k
*(*int32)(unsafe.Add(c,uint32(l2)))=l0
f:s=1
if l3==0{n=s
goto c
}
if l==0{n=s
goto c
}
*(*int32)(unsafe.Add(c,uint32(l3)+4))=l
*(*int32)(unsafe.Add(c,uint32(l3)))=r
n=s
c:return n
h: *(*int64)(unsafe.Add(c,uint32(l2)))=0
goto i
j: *(*int64)(unsafe.Add(c,uint32(l3)))=0
goto k
n:u=1
v=int32(*(*uint8)(unsafe.Add(c,uint32(o+u))))
if v!=50{goto o
}
z=int32(*(*uint8)(unsafe.Add(c,uint32(o+2))))
w=53-z
p:if w!=0{goto q
}
d=b+3
r:q=d+l0
if uint32(l1)<=uint32(d){g=b
h=d
i=a
j=q
goto a
}
x=l1-d
f=a
s:e=int32(*(*uint8)(unsafe.Add(c,uint32(f+(l0+d)))))
if e==0{goto g
}
if uint32((e&223-65)&255)<26{goto b
}
if uint32((e-48)&255)<10{goto b
}
if uint32(e-45)<2{goto b
}
if e==126{goto b
}
if e!=95{goto g
}
b:y=f+1
if x!=y{f=y
goto s
}
k=b
l=x
r=q
goto e
t:k=l1
l=a
r=a
goto e
m:g=b
h=b
i=a
j=a
goto a
d:t=b+1
if l1!=t{b=t
goto l
}
goto t
o:w=50-v
goto p
q:d=b+u
goto r
g:g=b
h=d+f
i=f
j=q
goto a
}
func Fn25103(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var o,s,g,c,t,u,v,k,d,l,e,w,x,h,y,f int32
var z,A,i,B,b,C,D,E,F,n,p,G,H,j int32
var q,I,J,r int64
o= *_i32(a,uint32(l0))
s=m.G0
g=s-32
c=l1+1768
t= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(c)+24)=t
*_i64(a,uint32(c)+16)=l2
*_i32(a,uint32(c)+8)=0
u=int32(*_u8(a,uint32(c)+28))
v=u|1
*_u8(a,uint32(c)+28)=uint8(v)
if o!=0{goto e
}
*_i64(a,uint32(c))=0
j=c
a: *_i32(a,uint32(l0))=j
return
b:C= *_i32(a,uint32(b))
*_i32(a,uint32(k)+4)=C
D= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l))=D
E= *_i32(a,uint32(g)+4)
*_i32(a,uint32(b))=E
F= *_i32(a,uint32(g))
*_i32(a,uint32(b)+4)=F
r= *_i64(a,uint32(b)+16)
if r==l2{goto f
}
if l2<r{goto g
}
H= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=H
*_i32(a,uint32(c))=b
*_i32(a,uint32(b)+4)=0
j=c
goto a
c:b=d
goto b
e: *_i64(a,uint32(g))=0
k=g
d=o
l=g
d:q= *_i64(a,uint32(d)+16)
if l2<q{goto h
}
if l2<=q{goto c
}
f= *_i32(a,uint32(d)+4)
if f==0{goto c
}
J= *_i64(a,uint32(f)+16)
if l2<=J{goto i
}
z= *_i32(a,uint32(f))
*_i32(a,uint32(d)+4)=z
*_i32(a,uint32(f))=d
A= *_i32(a,uint32(f)+4)
if A==0{b=f
goto b
}
i=f
j: *_i32(a,uint32(k)+4)=i
B= *_i32(a,uint32(i+4))
k=i
d=B
goto d
h:e= *_i32(a,uint32(d))
if e==0{goto c
}
I= *_i64(a,uint32(e)+16)
if I<=l2{goto k
}
w= *_i32(a,uint32(e)+4)
*_i32(a,uint32(d))=w
*_i32(a,uint32(e)+4)=d
x= *_i32(a,uint32(e))
if x==0{b=e
goto b
}
h=e
l: *_i32(a,uint32(l))=h
y= *_i32(a,uint32(h))
d=y
l=h
goto d
k:h=d
goto l
i:i=d
goto j
f:n=b
m:p= *_i32(a,uint32(n)+8)
if p!=0{n=p
goto m
}
*_i32(a,uint32(n)+8)=c
j=b
goto a
g:G= *_i32(a,uint32(b))
*_i32(a,uint32(c))=G
*_i32(a,uint32(c)+4)=b
*_i32(a,uint32(b))=0
j=c
goto a
}
func Fn25165(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,e,P,u,v,w,Q,R,f,b,x,S,T,y,z,A int32
var U,V,B,g,C,W,X,Y,Z,d,aa,ab,ac,D,ad,E int32
var ae,af,h,F,i,j,c,k,G,l,H,n,I,o,ag,ah int32
var p,q,J,ai,K,aj,L,ak,al,r,am,an,N,ao,ap,s int32
var O int32
t=0
e= *_i32(a,uint32(l0))
P=int32(*_u8(a,uint32(l0)+62))
u=int32(*_u8(a,uint32(P)+uint32(_consts[92])))
v=u&l1
w= *_i32(a,uint32(e+v<<2))
if w==t{goto a
}
Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l0)+8)
f=t
b=v
x=w
b:S=int32(*_u8(a,uint32(b+R)))
if uint32(S)<uint32(f&255){goto a
}
T=int32(*_u8(a,uint32(b+Q)))
if l1!=T{goto c
}
if l2!=0{goto d
}
B=e
e:g=b&255
C=g<<2
W= *_i32(a,uint32(B+C))
X= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[X].(func(*base.Module,int32))(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto f
}
Z= *_i32(a,uint32(l0))
d=0
*_i32(a,uint32(Z+C))=d
aa= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(aa+g))=uint8(d)
ab= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(ab+g))=uint8(d)
ac=int32(*_u16(a,uint32(l0)+60))
D=1
ad=ac-D
*_u16(a,uint32(l0)+60)=uint16(ad)
E= *_i32(a,uint32(l0))
ae=int32(*_u8(a,uint32(l0)+62))
af=int32(*_u8(a,uint32(ae)+uint32(_consts[92])))
h=af&(b+D)
F= *_i32(a,uint32(E+h<<2))
if F==d{goto a
}
j=h
k=h
l=E
n=b
o=F
i=j
c=k
G=l
H=n
I=o
g:ag= *_i32(a,uint32(l0)+8)
ah=int32(*_u8(a,uint32(ag+c)))
if ah==0{goto a
}
p=H&255
q=2
*_i32(a,uint32(G+p<<(uint(q)%32)))=I
J= *_i32(a,uint32(l0)+4)
ai=int32(*_u8(a,uint32(c+J)))
*_u8(a,uint32(J+p))=uint8(ai)
K= *_i32(a,uint32(l0)+8)
aj=int32(*_u8(a,uint32(c+K)))
L=1
ak=aj-L
*_u8(a,uint32(K+p))=uint8(ak)
al= *_i32(a,uint32(l0))
r=0
*_i32(a,uint32(al+c<<(uint(q)%32)))=r
am= *_i32(a,uint32(l0)+8)
*_u8(a,uint32(am+c))=uint8(r)
an= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(an+c))=uint8(r)
N= *_i32(a,uint32(l0))
ao=int32(*_u8(a,uint32(l0)+62))
ap=int32(*_u8(a,uint32(ao)+uint32(_consts[92])))
s=ap&(i+L)
O= *_i32(a,uint32(N+s<<(uint(q)%32)))
if O!=0{j=s
k=s
l=N
n=i
o=O
i=j
c=k
G=l
H=n
I=o
goto g
}
a:return
c:y=1
z=(b+y)&u
A= *_i32(a,uint32(e+z<<2))
if A!=0{f=f+y
b=z
x=A
goto b
}
goto a
d:Fn25407(m,x)
a=m.M
U=m.ExcPending
if U==0{V= *_i32(a,uint32(l0))
B=V
goto e
}
f:return
}
func Fn25341(m*base.Module,l0 int32){a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah int32
b=int32(*_u8(a,uint32(l0)+78))
if b&32!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0))
d= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[d].(func(*base.Module,int32))(m,c)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
*_i32(a,uint32(l0))=0
f= *_i32(a,uint32(l0)+4)
g= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[g].(func(*base.Module,int32))(m,f)
a=m.M
h=m.ExcPending
if h!=0{goto a
}
*_i32(a,uint32(l0)+4)=0
i= *_i32(a,uint32(l0)+8)
j= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[j].(func(*base.Module,int32))(m,i)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i32(a,uint32(l0)+8)=0
l= *_i32(a,uint32(l0)+12)
n= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[n].(func(*base.Module,int32))(m,l)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
*_i32(a,uint32(l0)+12)=0
p= *_i32(a,uint32(l0)+16)
q= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[q].(func(*base.Module,int32))(m,p)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
s= *_i32(a,uint32(l0)+20)
t= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[t].(func(*base.Module,int32))(m,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
v= *_i32(a,uint32(l0)+28)
w= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[w].(func(*base.Module,int32))(m,v)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+28)=0
y= *_i32(a,uint32(l0)+52)
z= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+52)=0
B= *_i32(a,uint32(l0)+56)
C= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[C].(func(*base.Module,int32))(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+56)=0
E= *_i32(a,uint32(l0)+60)
F= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[F].(func(*base.Module,int32))(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+60)=0
H= *_i32(a,uint32(l0)+64)
I= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[I].(func(*base.Module,int32))(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+64)=0
K= *_i32(a,uint32(l0)+68)
L= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[L].(func(*base.Module,int32))(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+68)=0
O= *_i32(a,uint32(l0)+24)
P= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[P].(func(*base.Module,int32))(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
R= *_i32(a,uint32(l0)+32)
S= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[S].(func(*base.Module,int32))(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
U= *_i32(a,uint32(l0)+36)
V= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+36)=0
X= *_i32(a,uint32(l0)+40)
Y= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[Y].(func(*base.Module,int32))(m,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+40)=0
aa= *_i32(a,uint32(l0)+44)
ab= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[ab].(func(*base.Module,int32))(m,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+44)=0
ad= *_i32(a,uint32(l0)+48)
ae= *(*int32)(unsafe.Add(a,_consts[93]))
m.T0[ae].(func(*base.Module,int32))(m,ad)
a=m.M
af=m.ExcPending
if af==0{*_i32(a,uint32(l0)+48)=0
ag=int32(*_u8(a,uint32(l0)+78))
ah=ag&223
*_u8(a,uint32(l0)+78)=uint8(ah)
goto c
}
a:return
}
func Fn25873(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,e,p,q,D,E,k,F,r,G,H,s,I,c,f,J int32
var K,b,L,N,i,t,l,d,n,j,g,O,P,Q,u,v int32
var R,S,w,x,T,y,U,V,W,X,Y,Z,o,z,aa,ab int32
var A,ac,h int32
var B int64
C=m.G0
e=C-16
m.G0=e
p= *_i32(a,uint32(l0)+792)
if uint32(l2)<uint32(p){goto g
}
aa= *_i32(a,uint32(l0)+256)
if aa==0{goto h
}
i:h= -4
c:m.G0=e+16
return h
d:Fn25824(m,l0,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(l0)+228)=0
h=A
goto c
g:q=p+(l2^ -1)
D= *_i32(a,uint32(l3))
if uint32(q)<uint32(D){goto j
}
k:E= *_i32(a,uint32(l0)+388)
k=Fn25859(m,l0,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if k==0{goto l
}
if k==1{goto m
}
z=k
n:h=z
goto c
j: *_i32(a,uint32(l3))=q
goto k
a:return 0
l:r=l1-l2
*_i32(a,uint32(e)+12)=r
G= *_i32(a,uint32(l0)+388)
H= *_i32(a,uint32(l0)+820)
s=Fn25886(m,l0,G,H+l2,e+12,0,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if s!=1{o=s
goto e
}
c=l0+232
f= -2
if c==0{d=f
goto b
}
J= *_i32(a,uint32(c)+32)
if J==0{d=f
goto b
}
K= *_i32(a,uint32(c)+36)
if K==0{d=f
goto b
}
b= *_i32(a,uint32(c)+28)
if b==0{d=f
goto b
}
L= *_i32(a,uint32(b))
if L!=c{d=f
goto b
}
N= *_i32(a,uint32(b)+4)
if 31<uint32(N-16180){d=f
goto b
}
i=0
*_i32(a,uint32(b)+52)=i
B=0
*_i64(a,uint32(b)+44)=B
*_i32(a,uint32(b)+32)=i
*_i32(a,uint32(c)+44)=i
*_i64(a,uint32(c)+20)=B
*_i32(a,uint32(c)+8)=i
t= *_i32(a,uint32(b)+12)
if t!=0{goto o
}
p: *_i64(a,uint32(b)+60)=0
*_i32(a,uint32(b)+36)=0
*_i32(a,uint32(b)+24)=32768
*_i64(a,uint32(b)+16)= -4294967296
*_i64(a,uint32(b)+4)=16180
*_i64(a,uint32(b)+uint32(_consts[94]))= -4294967295
l=b+1332
*_i32(a,uint32(b)+112)=l
*_i32(a,uint32(b)+84)=l
*_i32(a,uint32(b)+80)=l
d=i
b:if d==0{goto q
}
Y= *_i32(a,uint32(l0)+256)
if Y==0{goto r
}
s:o= -7
e: *_i32(a,uint32(l0)+228)=0
h=o
goto c
o: *_i32(a,uint32(c)+48)=t&1
goto p
q:n= *_i32(a,uint32(l3))
j=l2+n+1
g=Fn25827(m,l0,j)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if g!=0{goto t
}
W= *_i32(a,uint32(l0)+256)
if W==0{goto u
}
v: *_i32(a,uint32(l0)+228)=0
h= -4
goto c
t:if j!=0{goto w
}
x:P= *_i32(a,uint32(l0)+388)
Q= *_i32(a,uint32(l0)+820)
u=l2+g
v=Fn25886(m,l0,P,Q+l2,e+12,u,l3)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if v!=1{A=v
goto d
}
S= *_i32(a,uint32(l3))
if n!=S{A= -7
goto d
}
w=0
*_u8(a,uint32(n+u))=uint8(w)
x= *_i32(a,uint32(l0)+820)
if l2==w{goto f
}
if l2==0{goto f
}
base.MemoryCopy(m,g,x,l2)
f: *_i32(a,uint32(l0)+824)=j
*_i32(a,uint32(l0)+820)=g
Fn25824(m,l0,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y=1
U= *_i32(a,uint32(e)+12)
if r==U{o=y
goto e
}
Fn25816(m,l0,9147095)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+228)=0
h=y
goto c
w:base.MemoryFill(m,g,int32(0),j)
goto x
u:X= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(l0)+256)=X
goto v
r:Z= *(*int32)(unsafe.Add(a,_consts[96]))
*_i32(a,uint32(l0)+256)=Z
goto s
m:z= -7
goto n
h:ab= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(l0)+256)=ab
goto i
}
func Fn25891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var b,n,c,e,h,o,f,p,q,r,s,t,g,u,v,w int32
var x,i,j,d,y,z,A,B,C,D,E,k,l,F,G int32
var H int64
b=l3
n=m.G0
c=n-256
m.G0=c
if l0==0{goto d
}
if l1==0{goto d
}
if l2==0{goto e
}
if uint32(b-1)<=255{goto f
}
Fn25791(m,l0,l1,8192,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(l0)+580)
Fn25824(m,l0,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(l0)+580)=0
e:if l4!=0{goto g
}
*_u16(a,uint32(l1)+22)=uint16(b)
if b==0{goto d
}
h:F= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=F|8192
G= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=G|16
d:m.G0=c+256
return
f:e=0
h=base.B2i32(b==e)
if h==e{goto i
}
j:Fn25791(m,l0,l1,8192,0)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
f=Fn25826(m,l0,256)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(l1)+116)=f
base.MemoryFill(m,f,int32(255),int32(256))
if h==0{goto k
}
l:q= *_i32(a,uint32(l1)+200)
*_i32(a,uint32(l1)+200)=q|8192
r= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=r|16
s= *_i32(a,uint32(l0)+580)
Fn25824(m,l0,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
g=Fn25826(m,l0,256)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*_i32(a,uint32(l0)+580)=g
base.MemoryFill(m,g,int32(255),int32(256))
if b==e{goto e
}
base.MemoryCopy(m,g,c,b)
goto e
i:base.MemoryCopy(m,c,l2,b)
goto j
a:return
k:base.MemoryCopy(m,f,c,b)
goto l
g:i=int32(*_u8(a,uint32(l1)+24))
if 15<uint32(i){goto b
}
j= -1
d=int32(int64(j<<(uint(i)%32))^int64(j))
y=int32(*_u8(a,uint32(l1)+25))
switch y{case 0:goto m
default:case 2:goto n
}
b:E=int32(*_u16(a,uint32(l4)+8))
*_u16(a,uint32(l1)+128)=uint16(E)
H= *_i64(a,uint32(l4))
*_i64(a,uint32(l1)+120)=H
k=1
if uint32(b)<=uint32(k){goto o
}
l=b
p: *_u16(a,uint32(l1)+22)=uint16(l)
goto h
c:Fn25808(m,l0,8822266)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
n:A=int32(*_u16(a,uint32(l4)+2))
if uint32(d)<uint32(A){goto c
}
B=int32(*_u16(a,uint32(l4)+4))
if uint32(d)<uint32(B){goto c
}
C=int32(*_u16(a,uint32(l4)+6))
if uint32(C)<=uint32(d){goto b
}
goto c
m:z=int32(*_u16(a,uint32(l4)+8))
if uint32(d)<uint32(z){goto c
}
goto b
o:l=k
goto p
}
func Fn25912(m*base.Module,l0 int32)int32{e:=m.M
var u,v,b,R,a,w,d,c,g,x,y,h,z,i,A,B int32
var j,k,C,D,E,l,F,n,G,H,o,p,I,J,K,q int32
var r,L,N,s,t,O,P,Q,f int32
u= -1
v= *(*int32)(unsafe.Add(e,uint32(l0)+376))
if 32767<uint32(v){f=u
goto a
}
b= *(*int32)(unsafe.Add(e,uint32(l0)+364))
if 32767<uint32(b){f=u
goto a
}
R=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+436)))
if R!=0{goto b
}
f=(v+1)*b
a:return f
b:a=int32(*(*uint8)(unsafe.Add(e,uint32(l0)+442)))
w=3
d=int32(uint32(a)>>(uint(w)%32))
c= *(*int32)(unsafe.Add(e,uint32(l0)+360))
g=int32(uint32(c+7)>>(uint(w)%32))
if g!=0{goto c
}
h=0
d:z=3
i=int32(uint32(c+z)>>(uint(z)%32))
if i!=0{goto e
}
j=h
f:k=int32(uint32(c+3)>>2)
if k!=0{goto g
}
l=j
h:F=c+1
n=int32(uint32(F)>>2)
if n!=0{goto i
}
o=l
j:p=int32(uint32(F)>>1)
if p!=0{goto k
}
q=o
l:r=int32(uint32(c)>>1)
if r!=0{goto m
}
t=q
n:if c==0{f=t
goto a
}
O=7
if uint32(O)<uint32(a){goto o
}
P=int32(uint32(c*a+O)>>3)
p:Q=1
return(P+Q)*int32(uint32(b)>>(uint(Q)%32))+t
c:x=7
if uint32(x)<uint32(a){goto q
}
y=int32(uint32(g*a+x)>>3)
r:h=(y+1)*int32(uint32(b+7)>>3)
goto d
q:y=g*d
goto r
e:A=7
if uint32(A)<uint32(a){goto s
}
B=int32(uint32(a*i+A)>>3)
t:j=(B+1)*int32(uint32(b+7)>>3)+h
goto f
s:B=i*d
goto t
g:C=7
if uint32(C)<uint32(a){goto u
}
D=int32(uint32(a*k+C)>>3)
v:E=3
l=(D+1)*int32(uint32(b+E)>>(uint(E)%32))+j
goto h
u:D=k*d
goto v
i:G=7
if uint32(G)<uint32(a){goto w
}
H=int32(uint32(a*n+G)>>3)
x:o=(H+1)*int32(uint32(b+3)>>2)+l
goto j
w:H=n*d
goto x
k:I=7
if uint32(I)<uint32(a){goto y
}
J=int32(uint32(a*p+I)>>3)
z:K=1
q=(J+K)*int32(uint32(b+K)>>2)+o
goto l
y:J=p*d
goto z
m:L=7
if uint32(L)<uint32(a){goto A
}
N=int32(uint32(a*r+L)>>3)
B:s=1
t=(N+s)*int32(uint32(b+s)>>(uint(s)%32))+q
goto n
A:N=r*d
goto B
o:P=c*d
goto p
}
func Fn26191(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32){a:=m.M
var b3,c,b4,d,e,b5,aa,b6,b,b7,b8,ab,b9,w,ac,ca int32
var cb,cc,cd,ce,cf,l,x,y,ad,ae,f,dP,cg,ch,ci,cj int32
var ck,z,af,n,ag,A,ah,ai,aj,B,ak,al,am,an,ao,ap int32
var aq,dQ,ar,cl,as,cm,cn,at,au,C,h,co,cp,cq,cr,cs int32
var ct,dR,D,av,o,aw,E,ax,F,ay,G,az,aA,aB,aC,aD int32
var dS,aE,aF,cu,aG,aH,H,j,dT,cv,cw,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,aR,cx,aS,cy,cz,dU,cA,aT,cB,cC,aU,cD int32
var aV,I,p,cE,cF,dV,J,aW,aX,aY,aZ,a0,cG,a1,a2,a3 int32
var cH,cI,dW,cJ,cK,cL,cM,a4,cN,K,a5,cO,L,a6,a7,k int32
var cP,cQ,cR,cS,cT,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,cU int32
var bi,cV,cW,cX,cY,cZ,c0,c1,c2,c3,c4,q,N,O,bj,bk int32
var g,c5,c6,c7,c8,c9,da,db,dc,dd,de,r,bl,P,bm,Q int32
var bn,bo,bp,R,bq,br,bs,bt,bu,bv,bw,df,bx,dg,by,dh int32
var di,bz,bA,S,i,dj,dk,dl,dm,dn,do,dX,T,bB,s,bC int32
var U,bD,V,bE,W,bF,bG,bH,bI,bJ,dY,bK,bL,bM,dp,dq int32
var bN,dr,bO,X,t,ds,dt,dZ,Y,bP,bQ,bR,bS,bT,du,bU int32
var bV,bW,dv,dw,d0,dx,bX,dy,dz,dA,dB,dC,dD,dE,u,bY int32
var dF,dG,bZ,b0,b1,v,Z,b2,d1,d2,dH,d3,dI,dJ,dK,dL int32
var dM,dN,d4,d5,dO int32
b3=0
c=l0+l3*-12-12
b4=6
d=l1+b4
e=l2+b4
b5=l5<<4+l6<<2
aa= *_i32(a,uint32(b5)+uint32(_consts[97]))
b6=l1+9
b=b6&-4+16
switch aa-1{case 0:b7=0
if b7<d{b8=d
}else{b8=b7
}
ab=3
b9=l3<<2
if e<=ab{w=ab
}else{w=e
}
ac=2
cu=b<<2
aG=c+l3*12
aH=l9+cu
H=b3
for{if H==b8{break
}
j=H<<2
dT= *_i32(a,uint32(c+l3<<(uint(ab)%32)+j))
cv= *_i32(a,uint32(j+(c+b9)))
cw= *_i32(a,uint32(c+j))
*_i32(a,uint32(l9+j))=cv+cw
aJ=dT
aL=cv
aN=w-3
aP=aH
aR=aG
aS=cw
aI=aJ
aK=aL
aM=aN
aO=aP
aQ=aR
cx=aS
for{cy=aI+aK
cz=cy+cx
if aM!=0{*_i32(a,uint32(aO))=cz
dU= *_i32(a,uint32(aQ))
aJ=dU
aL=aI
aN=aM-1
aP=aO+cu
aR=aQ+b9
aS=aK
aI=aJ
aK=aL
aM=aN
aO=aP
aQ=aR
cx=aS
continue
}
break
break
}
*_i32(a,uint32(j+(l9+b*(w-ac)<<(uint(ac)%32))))=cz
*_i32(a,uint32(j+(l9+b*(w-1)<<(uint(ac)%32))))=cy
cA=4
aG=aG+cA
aH=aH+cA
H=H+1
continue
break
}
aT=0
if aT<e{cB=e
}else{cB=aT
}
cC=3
if d<=cC{aU=cC
}else{aU=d
}
cD=2
aV=l9+12
I=aT
for{if cB==I{break
}
p=l9+b*I<<2
cE= *_i32(a,uint32(p+4))
cF= *_i32(a,uint32(p))
*_i32(a,uint32(p))=cE+cF
dV= *_i32(a,uint32(p+8))
aW=aV
aY=cE
a0=dV
a1=cF
a3=aU-3
J=aW
aX=aY
aZ=a0
cG=a1
a2=a3
for{cH=aX+aZ
cI=cH+cG
if a2!=0{*_i32(a,uint32(J-8))=cI
dW= *_i32(a,uint32(J))
aW=J+4
aY=aZ
a0=dW
a1=aX
a3=a2-1
J=aW
aX=aY
aZ=a0
cG=a1
a2=a3
continue
}
break
break
}
cJ=p+(aU-cD)<<(uint(cD)%32)
*_i32(a,uint32(cJ))=cI
*_i32(a,uint32(cJ+4))=cH
aV=aV+b<<2
I=I+1
continue
break
}
case 1:ca=0
if ca<d{cb=d
}else{cb=ca
}
cc=2
cd=b<<(uint(cc)%32)
ce=l3<<(uint(cc)%32)
cf=5
if e<=cf{l=cf
}else{l=e
}
x=2
y=b3
ad=c+l3*20
ae=l9+b<<3
for{if y==cb{break
}
f=y<<2
dP= *_i32(a,uint32(c+l3<<4+f))
cg= *_i32(a,uint32(f+(c+l3*12)))
ch= *_i32(a,uint32(f+(c+l3<<3)))
ci= *_i32(a,uint32(f+(c+ce)))
cj= *_i32(a,uint32(c+f))
ck=ch+(ci+cj)
*_i32(a,uint32(l9+f))=ck
*_i32(a,uint32(f+(l9+cd)))=cg+ck
af=cg
ag=ci
ah=dP
aj=l-5
ak=ch
am=ad
ao=ae
aq=cj
z=af
n=ag
A=ah
ai=aj
B=ak
al=am
an=ao
ap=aq
for{if ai!=0{*_i32(a,uint32(an))=n+A+ap+B+z
dQ= *_i32(a,uint32(al))
af=A
ag=B
ah=dQ
aj=ai-1
ak=z
am=al+ce
ao=an+cd
aq=n
z=af
n=ag
A=ah
ai=aj
B=ak
al=am
an=ao
ap=aq
continue
}
break
break
}
ar=z+B+A
*_i32(a,uint32(f+(l9+b*(l-3)<<(uint(x)%32))))=ar+(n+ap)
*_i32(a,uint32(f+(l9+b*(l-x)<<(uint(x)%32))))=ar+n
*_i32(a,uint32(f+(l9+b*(l-1)<<(uint(x)%32))))=ar
cl=4
y=y+1
ad=ad+cl
ae=ae+cl
continue
break
}
as=0
if as<e{cm=e
}else{cm=as
}
cn=5
if d<=cn{at=cn
}else{at=d
}
au=l9+20
C=as
for{if cm==C{break
}
h=l9+b*C<<2
co= *_i32(a,uint32(h+8))
cp=h+4
cq= *_i32(a,uint32(cp))
cr= *_i32(a,uint32(h))
cs=co+(cq+cr)
*_i32(a,uint32(h))=cs
ct= *_i32(a,uint32(h+12))
*_i32(a,uint32(cp))=cs+ct
dR= *_i32(a,uint32(h+16))
av=au
aw=cq
ax=co
ay=dR
az=ct
aB=at-5
aD=cr
D=av
o=aw
E=ax
F=ay
G=az
aA=aB
aC=aD
for{if aA!=0{*_i32(a,uint32(D-12))=o+F+aC+E+G
dS= *_i32(a,uint32(D))
av=D+4
aw=E
ax=G
ay=dS
az=F
aB=aA-1
aD=o
D=av
o=aw
E=ax
F=ay
G=az
aA=aB
aC=aD
continue
}
break
break
}
aE=h+(at-3)<<2
aF=E+G+F
*_i32(a,uint32(aE+8))=aF
*_i32(a,uint32(aE+4))=o+aF
*_i32(a,uint32(aE))=aF+(o+aC)
au=b<<2+au
C=C+1
continue
break
}
default:}
cK=0
switch aa-1{case 0:cL=0
if cL<d{cM=d
}else{cM=cL
}
a4=3
cN=l3<<2
if e<=a4{K=a4
}else{K=e
}
a5=2
cO=b<<2
L=cK
a6=c+l3*12
a7=l8+cO
for{if L==cM{break
}
k=L<<2
cP= *_i32(a,uint32(c+l3<<(uint(a4)%32)+k))
cQ= *_i32(a,uint32(k+(c+cN)))
cR=cQ*cQ
cS= *_i32(a,uint32(c+k))
cT=cS*cS
*_i32(a,uint32(l8+k))=cR+cT
a9=cR
bb=cP*cP
bd=K-3
bf=a7
bh=a6
bi=cT
a8=a9
ba=bb
bc=bd
be=bf
bg=bh
cU=bi
for{cV=a8+ba
cW=cV+cU
if bc!=0{*_i32(a,uint32(be))=cW
cX= *_i32(a,uint32(bg))
a9=ba
bb=cX*cX
bd=bc-1
bf=be+cO
bh=bg+cN
bi=a8
a8=a9
ba=bb
bc=bd
be=bf
bg=bh
cU=bi
continue
}
break
break
}
*_i32(a,uint32(k+(l8+b*(K-a5)<<(uint(a5)%32))))=cW
*_i32(a,uint32(k+(l8+b*(K-1)<<(uint(a5)%32))))=cV
cY=4
L=L+1
a6=a6+cY
a7=a7+cY
continue
break
}
bM=0
if bM<e{dp=e
}else{dp=bM
}
dq=3
if d<=dq{bN=dq
}else{bN=d
}
dr=2
bO=l8+12
X=bM
for{if dp==X{break
}
t=l8+b*X<<2
ds= *_i32(a,uint32(t+4))
dt= *_i32(a,uint32(t))
*_i32(a,uint32(t))=ds+dt
dZ= *_i32(a,uint32(t+8))
bP=bO
bR=ds
bT=dZ
bU=dt
bW=bN-3
Y=bP
bQ=bR
bS=bT
du=bU
bV=bW
for{dv=bQ+bS
dw=dv+du
if bV!=0{*_i32(a,uint32(Y-8))=dw
d0= *_i32(a,uint32(Y))
bP=Y+4
bR=bS
bT=d0
bU=bQ
bW=bV-1
Y=bP
bQ=bR
bS=bT
du=bU
bV=bW
continue
}
break
break
}
dx=t+(bN-dr)<<(uint(dr)%32)
*_i32(a,uint32(dx))=dw
*_i32(a,uint32(dx+4))=dv
bO=bO+b<<2
X=X+1
continue
break
}
case 1:cZ=0
if cZ<d{c0=d
}else{c0=cZ
}
c1=2
c2=b<<(uint(c1)%32)
c3=l3<<(uint(c1)%32)
c4=5
if e<=c4{q=c4
}else{q=e
}
N=2
O=cK
bj=c+l3*20
bk=l8+b<<3
for{if O==c0{break
}
g=O<<2
c5= *_i32(a,uint32(c+l3<<4+g))
c6= *_i32(a,uint32(g+(c+l3*12)))
c7= *_i32(a,uint32(g+(c+c3)))
c8=c7*c7
c9= *_i32(a,uint32(c+g))
da=c9*c9
db= *_i32(a,uint32(g+(c+l3<<3)))
dc=db*db
dd=c8+da+dc
*_i32(a,uint32(l8+g))=dd
de=c6*c6
*_i32(a,uint32(g+(l8+c2)))=dd+de
bl=c8
bm=dc
bn=de
bp=q-5
bq=c5*c5
bs=bj
bu=bk
bw=da
r=bl
P=bm
Q=bn
bo=bp
R=bq
br=bs
bt=bu
bv=bw
for{if bo!=0{*_i32(a,uint32(bt))=r+R+bv+P+Q
df= *_i32(a,uint32(br))
bl=P
bm=Q
bn=R
bp=bo-1
bq=df*df
bs=br+c3
bu=bt+c2
bw=r
r=bl
P=bm
Q=bn
bo=bp
R=bq
br=bs
bt=bu
bv=bw
continue
}
break
break
}
bx=P+Q+R
*_i32(a,uint32(g+(l8+b*(q-3)<<(uint(N)%32))))=bx+(r+bv)
*_i32(a,uint32(g+(l8+b*(q-N)<<(uint(N)%32))))=r+bx
*_i32(a,uint32(g+(l8+b*(q-1)<<(uint(N)%32))))=bx
dg=4
O=O+1
bj=bj+dg
bk=bk+dg
continue
break
}
by=0
if by<e{dh=e
}else{dh=by
}
di=5
if d<=di{bz=di
}else{bz=d
}
bA=l8+20
S=by
for{if dh==S{break
}
i=l8+b*S<<2
dj= *_i32(a,uint32(i+8))
dk=i+4
dl= *_i32(a,uint32(dk))
dm= *_i32(a,uint32(i))
dn=dj+(dl+dm)
*_i32(a,uint32(i))=dn
do= *_i32(a,uint32(i+12))
*_i32(a,uint32(dk))=dn+do
dX= *_i32(a,uint32(i+16))
bB=bA
bC=dl
bD=dj
bE=dX
bF=do
bH=bz-5
bJ=dm
T=bB
s=bC
U=bD
V=bE
W=bF
bG=bH
bI=bJ
for{if bG!=0{*_i32(a,uint32(T-12))=s+V+bI+U+W
dY= *_i32(a,uint32(T))
bB=T+4
bC=U
bD=W
bE=dY
bF=V
bH=bG-1
bJ=s
T=bB
s=bC
U=bD
V=bE
W=bF
bG=bH
bI=bJ
continue
}
break
break
}
bK=i+(bz-3)<<2
bL=U+W+V
*_i32(a,uint32(bK+8))=bL
*_i32(a,uint32(bK+4))=s+bL
*_i32(a,uint32(bK))=bL+(s+bI)
bA=b<<2+bA
S=S+1
continue
break
}
default:}
if l7!=0{bX=2
}else{bX=1
}
dy=2
dz=bX*b<<(uint(dy)%32)
dA=1
dB=aa<<(uint(dA)%32)|dA
dC=dB*dB
dD= -2
if l1<=dD{dE=dD
}else{dE=l1
}
u=1
bY=l4-8
dF=bY<<(uint(u)%32)
dG=b6<<3&-32+136
bZ= -1
b0=l9+dG
b1=dG+l8
for{if base.B2i32(l2<bZ)==0{v=b0
Z=b1
b2=dE+2
for{if b2!=0{d1= *_i32(a,uint32(b5)+uint32(_consts[98]))
d2= *_i32(a,uint32(Z))
dH=(d2+int32(uint32(u<<(uint(dF)%32))>>(uint(u)%32)))>>(uint(dF)%32)*dC
d3= *_i32(a,uint32(v))
dI=(d3+u<<(uint(bY)%32)>>(uint(u)%32))>>(uint(bY)%32)
dJ=dH-dI*dI
if uint32(dJ)<=uint32(dH){dK=dJ
}else{dK=0
}
dL=int32(uint32(d1*dK+524288)>>20)
if 255<=uint32(dL){dM=255
}else{dM=dL
}
dN= *_i32(a,uint32(dM<<2)+uint32(_consts[99]))
*_i32(a,uint32(Z))=dN
d4= *_i32(a,uint32(dC<<(uint(dy)%32))+uint32(_consts[100]))
d5= *_i32(a,uint32(v))
*_i32(a,uint32(v))=int32(uint32(d4*(d5*(256-dN))+2048)>>12)
dO=4
v=v+dO
Z=Z+dO
b2=b2-1
continue
}
break
break
}
bZ=bZ+bX
b0=b0+dz
b1=b1+dz
continue
}
break
break
}
return
}
func Fn26215(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,A,B,n,h,o,e,C,D,p,E,q,F,G,H,I int32
var J,K,L,d,b,i,N,O,j,r,c,P,Q,R,s,S int32
var t,u,k,v,f,T,U,w,x,l,y,g,V,W int32
z= *_i32(a,uint32(l0)+uint32(_consts[101]))
A=int32(*_u8(a,uint32(z)+77))
if l1==0{goto b
}
B= *_i32(a,uint32(l0)+uint32(_consts[102]))
if B!=0{goto b
}
n=0
if uint64(2147418112-base.I64_extend_i32_u(int32(19)))<uint64(base.I64_extend_i32_u(int32(1292704))){e=n
goto c
}
h=Fn38022(m,1292723)
a=m.M
if h==0{e=n
goto c
}
o=(h+19)& -16
*_i32(a,uint32(o-4))=h
e=o
c: *_i32(a,uint32(l0)+uint32(_consts[102]))=e
if e!=0{goto b
}
C= *_i32(a,uint32(l0)+44)
Fn26098(m,C,2,8863465,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
b:if A!=0{goto i
}
p=3
j:E= *_i32(a,uint32(l0)+uint32(_consts[103]))
if E!=0{goto d
}
q=Fn26111(m,8,4704)
a=m.M
*_i32(a,uint32(l0)+uint32(_consts[103]))=q
if q!=0{goto d
}
F= *_i32(a,uint32(l0)+44)
Fn26098(m,F,2,8602286,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
d:H= *_i32(a,uint32(l0)+480)
I=base.I32_div_s(H<<2+71,int32(64))
J= *_i32(a,uint32(l0)+64)
K= *_i32(a,uint32(l0)+uint32(_consts[101]))
L=int32(*_u8(a,uint32(K)+76))
d=0
k:if d!=p*44{goto l
}
return
a:return
i:p=1
goto j
l:b=l0+d
i= *_i32(a,uint32(b)+uint32(_consts[104]))
if d!=0{goto m
}
j=0
n:r=((j+J)>>(uint(j)%32)+39)& -32
c=I<<1*r<<(uint(L)%32)
P= *_i32(a,uint32(b)+uint32(_consts[105]))
if c!=P{goto e
}
if i==0{goto e
}
Q= *_i32(a,uint32(b)+uint32(_consts[106]))
if Q!=0{goto o
}
e:if i!=0{goto p
}
q:s= *_i32(a,uint32(b)+uint32(_consts[106]))
if s!=0{goto r
}
s:t=0
u=35
if uint64(2147418112-base.I64_extend_i32_u(u))<uint64(base.I64_extend_i32_u(c)){f=t
goto f
}
k=Fn38022(m,int32(int64(c)+int64(u)))
a=m.M
if k==0{f=t
goto f
}
v=(k+35)& -32
*_i32(a,uint32(v-4))=k
f=v
f: *_i32(a,uint32(b)+uint32(_consts[104]))=f
if f==0{goto t
}
u:w=0
x=35
if uint64(2147418112-base.I64_extend_i32_u(x))<uint64(base.I64_extend_i32_u(c)){g=w
goto g
}
l=Fn38022(m,int32(int64(c)+int64(x)))
a=m.M
if l==0{g=w
goto g
}
y=(l+35)& -32
*_i32(a,uint32(y-4))=l
g=y
g: *_i32(a,uint32(b)+uint32(_consts[106]))=g
if g==0{goto v
}
h: *_i32(a,uint32(b)+uint32(_consts[105]))=c
o: *_i32(a,uint32(b)+uint32(_consts[107]))=r
d=d+44
goto k
m:N= *_i32(a,uint32(l0)+uint32(_consts[101]))
O= *_i32(a,uint32(N)+96)
j=base.B2i32(O!=0)
goto n
p:R= *_i32(a,uint32(i-4))
Fn38023(m,R)
a=m.M
goto q
r:S= *_i32(a,uint32(s-4))
Fn38023(m,S)
a=m.M
goto s
t:T= *_i32(a,uint32(l0)+44)
Fn26098(m,T,2,8874221,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto u
v:V= *_i32(a,uint32(l0)+44)
Fn26098(m,V,2,8435734,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto h
goto h
}
func Fn26901(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,Z,c,t,u,v,w,x,y,aa,z,ab,A,e,l,B int32
var C,ac,ad,D,ae,af,E,F,G,ag,ah,ai,aj,ak,b,H int32
var d,I,al,J,am,g,K,L,h,i,N,an,ao,O,P,f int32
var ap,j,n,aq,Q,o,ar,p,R,q,S,T,as,U,at,V int32
var W,r,X,Y,au,s,av int32
var aw int64
k=0
Z=m.G0
c=Z-16
m.G0=c
t=l1+256
u=k
v= -1
w=k
x=k
e:if v!=1{goto f
}
A=u
e=w
l=x
g:if A!=0{goto h
}
C=1
*_i32(a,uint32(l1)+252)=C
ac= *_i32(a,uint32(e)+uint32(_consts[101]))
ad=int32(*_u8(a,uint32(ac)+77))
if ad!=0{goto i
}
D=3
a:ae=int32(*_u8(a,uint32(l0)+16))
if ae!=0{goto b
}
af= *_i32(a,uint32(l0)+4)
if af!=0{goto b
}
E= *_i32(a,uint32(l0)+8)
F=E+1
*_i32(a,uint32(l0)+8)=F
*_i32(a,uint32(c)+12)=E
if F==l{goto j
}
k:G= *_i32(a,uint32(l1)+4)
ag= *_i32(a,uint32(l1)+20)
ah= *_i32(a,uint32(c)+12)
ai= *_i32(a,uint32(l1)+36)
Fn26888(m,e,G,l1+24,l1+8,ag,ah,ai,l0)
a=m.M
aj=m.ExcPending
if aj!=0{goto l
}
ak= *_i32(a,uint32(l1)+40)
if ak==0{goto a
}
b=0
m:if b==D{goto a
}
H= *_i32(a,uint32(e)+216)
d=H+1228
I=2
al= *_i32(a,uint32(G+b*1336)+24)
J=int32(16)<<(uint(I-al)%32)
am= *_i32(a,uint32(c)+12)
g=J*am
K=int32(int64(J)+int64(g))
L= *_i32(a,uint32(H+base.B2i32(b!=0)<<(uint(I)%32))+1252)
if K<L{goto n
}
h=L
o:i=0
N= *_i32(a,uint32(d)+84)
an= *_i32(a,uint32(d)+96)
ao=base.B2i32(i<b)
if i<b{goto p
}
O=i
q:P=N>>(uint(O)%32)
f=d+ao<<2
ap= *_i32(a,uint32(f)+8)
j= *_i32(a,uint32(f)+24)
if h==j{goto r
}
n=0
s:aq= *_i32(a,uint32(d)+92)
if i<b{goto t
}
Q=0
u:o=N>>(uint(Q)%32)
ar= *_i32(a,uint32(f))
p= *_i32(a,uint32(f)+16)
R=o+ar-p
if g!=0{goto v
}
q=P
w:S= *_i32(a,uint32(f)+32)
T= *_i32(a,uint32(d+b<<2+40))
as=int32(*_u8(a,uint32(d)+140))
if as&8!=0{goto x
}
Fn26131(m,T,S,p,j,q,o,n,R,g,h)
a=m.M
y:b=b+1
goto m
f:y= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(y)+480)
z=c+8
if z!=0{*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=z
ab=base.I32_div_s(aa+15,int32(16))
A=0
e=y
l=ab
goto g
}
base.Wasm_trap_unreachable()
for{}
l:at=int32(m.ExcTag)
aw=int64(m.ExcVals[0])
m.ExcPending=0
if at==0{goto z
}
m.ExcPending=1
A:return 0
c:m.G0=c+16
return U
h:B=0
*_i32(a,uint32(l1)+252)=B
U=B
goto c
i:D=C
goto a
B: *_i32(a,uint32(l1)+252)=0
U=1
goto c
b:goto B
j: *_i32(a,uint32(l0)+4)=1
goto k
n:h=K
goto o
p:O=an
goto q
r:n=P+ap-j
goto s
t:Q=aq
goto u
v:q=0
goto w
x:Fn26130(m,T,S,p,j,q,o,n,R,g,h)
a=m.M
goto y
z:V=int32(aw)
m.G0=c
W= *_i32(a,uint32(V+4))
r= *_i32(a,uint32(V))
X=c+8
Y= *_i32(a,uint32(r)+4)
if Y==0{goto d
}
if X==0{goto d
}
au= *_i32(a,uint32(r))
if au==X{goto C
}
s=0
D:if s==0{goto E
}
u=W
v=s
w=e
x=l
goto e
d:base.Wasm_trap_unreachable()
for{}
C:s=Y
goto D
E:Fn14365(m,r,W)
a=m.M
av=m.ExcPending
if av!=0{goto A
}
base.Wasm_trap_unreachable()
for{}
}
func Fn26925(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var f,g,k,d,e,c,h,l,n,o,p,q,r,s,t,u int32
var v,w,x,i,y,z,A,b,B,C,D,E,F,j,G,H int32
var I,J int64
f= *_i32(a,uint32(l1)+96)
if f==0{g= *_i32(a,uint32(l1)+92)
if g==0{*_i32(a,uint32(l0))=262
d=0
e=2310
c=24
}else{*_i32(a,uint32(l0))=261
d=g
e=2309
c=16
}
}else{*_i32(a,uint32(l0))=258
k= *_i32(a,uint32(l1)+92)
d=k
e=2306
c=12
}
h=8
*_i32(a,uint32(l0)+36)=h
l= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+4)=l
I= *_i64(a,uint32(l1)+108)
*_i64(a,uint32(l0)+8)=I
n=int32(*_u8(a,uint32(l1)+116))
*_i32(a,uint32(l0)+16)=n
J= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+20)=J
o= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=o
p= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+32)=p
q= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+40)=q
r= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+44)=r
s= *_i32(a,uint32(l1)+128)
*_i32(a,uint32(l0)+48)=s
*_i32(a,uint32(l0)+60)=f
*_i32(a,uint32(l0)+56)=d
t= *_i32(a,uint32(l1)+132)
*_i32(a,uint32(l0)+52)=t
u= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+64)=u
v= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+68)=v
w= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+72)=w
x= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+76)=x
i= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+84)=i
*_i32(a,uint32(l0)+80)=i
y=int32(*_u8(a,uint32(l1)+140))
if y&h!=0{*_i32(a,uint32(l0))=e
z= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0)+36)=z
A= *_i32(a,uint32(l1)+40)
b=1
*_i32(a,uint32(l0)+64)=A<<(uint(b)%32)
B= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+68)=B<<(uint(b)%32)
C= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+72)=C<<(uint(b)%32)
D= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+76)=D<<(uint(b)%32)
E= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+80)=E<<(uint(b)%32)
F= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+84)=F<<(uint(b)%32)
j=c<<(uint(b)%32)
}else{j=c
}
*_i32(a,uint32(l0)+104)=l2
*_i32(a,uint32(l0)+92)=j
*_i64(a,uint32(l0)+112)=0
*_i32(a,uint32(l0)+120)=0
G= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+108)=G
H= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=H
return
}
func Fn27035(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,p,c,j,q,r,f,g,k,s,l,t,b,d,e,u int32
var B,v,n,h,w,x,y,z,C,D,A,o int32
i=0
if i<l1{goto d
}
p=i
e:c=i
j=l0
f:if c!=16{goto g
}
return
d:p=l1
goto e
h:c=c+1
j=j+228
goto f
g:q=c*6688
r=c*228
f=0
g=j
k=l0
i:if f==p{goto h
}
s=f*76
l=0
t=base.B2i32(f!=l)*3344
b= -76
d=l
e=l
j:if b==0{goto k
}
B= *_i32(a,uint32(b)+uint32(_consts[108]))
v=3
switch e-11{case 0,1:n=v
goto a
case 2,3,4,5:goto l
case 6:goto m
case 7:goto n
default:}
if e==4{n=v
goto a
}
l:n=e
a:h=n
b:if base.B2i32(c!=15)==0{goto o
}
if h!=e{goto p
}
A=b+g
*_i32(a,uint32(A+200))=d+(q+25176896+t)
*_i32(a,uint32(A+3848))=d+(t+(q+25076576))
o=d+B
c:b=b+4
d=o
e=e+1
goto j
k:u=76
f=f+1
g=g+u
k=k+u
goto i
m:h=9
goto b
n:h=10
goto b
o:w=b+k
x=0
*_i32(a,uint32(w+3620))=x
*_i32(a,uint32(w)+uint32(_consts[109]))=x
o=d
goto c
p:y=b+g
z=h<<2
C= *_i32(a,uint32(s+(r+(l0+3772))+z))
*_i32(a,uint32(y+3848))=C
D= *_i32(a,uint32(z+(l0+124+r+s)))
*_i32(a,uint32(y+200))=D
o=d
goto c
}
func Fn27246(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,g,l,d,e,c,h,n,o,p,q,r,s,t,u,v int32
var w,x,y,i,z,A,B,b,C,D,E,F,G,j,k,H int32
var I int32
var J,K int64
f= *_i32(a,uint32(l1)+96)
if f==0{g= *_i32(a,uint32(l1)+92)
if g==0{*_i32(a,uint32(l0))=262
d=0
e=2310
c=24
}else{*_i32(a,uint32(l0))=261
d=g
e=2309
c=16
}
}else{*_i32(a,uint32(l0))=258
l= *_i32(a,uint32(l1)+92)
d=l
e=2306
c=12
}
h=8
*_i32(a,uint32(l0)+36)=h
n= *_i32(a,uint32(l1)+104)
*_i32(a,uint32(l0)+4)=n
J= *_i64(a,uint32(l1)+108)
*_i64(a,uint32(l0)+8)=J
o=int32(*_u8(a,uint32(l1)+116))
*_i32(a,uint32(l0)+16)=o
K= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l0)+20)=K
p= *_i32(a,uint32(l1))
*_i32(a,uint32(l0)+28)=p
q= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+32)=q
r= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+40)=r
s= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+44)=s
t= *_i32(a,uint32(l1)+128)
*_i32(a,uint32(l0)+48)=t
*_i32(a,uint32(l0)+60)=f
*_i32(a,uint32(l0)+56)=d
u= *_i32(a,uint32(l1)+132)
*_i32(a,uint32(l0)+52)=u
v= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(l0)+64)=v
w= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+68)=w
x= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+72)=x
y= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+76)=y
i= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+84)=i
*_i32(a,uint32(l0)+80)=i
z=int32(*_u8(a,uint32(l1)+140))
if z&h!=0{*_i32(a,uint32(l0))=e
A= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l0)+36)=A
B= *_i32(a,uint32(l1)+40)
b=1
*_i32(a,uint32(l0)+64)=B<<(uint(b)%32)
C= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(l0)+68)=C<<(uint(b)%32)
D= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(l0)+72)=D<<(uint(b)%32)
E= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+76)=E<<(uint(b)%32)
F= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+80)=F<<(uint(b)%32)
G= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(l0)+84)=G<<(uint(b)%32)
j=c<<(uint(b)%32)
}else{j=c
}
k=0
*_i32(a,uint32(l0)+104)=k
*_i32(a,uint32(l0)+92)=j
*_i64(a,uint32(l0)+112)=0
*_i32(a,uint32(l0)+120)=k
H= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l0)+108)=H
I= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=I
return
}
func Fn29245(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,d,v,b,w,x,e,y,z,A,B,C,f,D,g,E int32
var F,h,G,H,I,J,K,L,N,i,j,O,k,l,n int32
var P,Q,R,o,p,q,r,S,T,s,t,U float64
var V,u,W,X int64
c=l0+l1*1968
d=int32(*_u8(a,uint32(c)+uint32(_consts[110])))
if d==7{goto b
}
if d!=0{return 19
}
b:v= *_i32(a,uint32(l0)+60)
b=l1*80
w= *_i32(a,uint32(b)+uint32(_consts[111]))
if w<v{goto c
}
x= *_i32(a,uint32(l0)+64)
e=b+25383696
y= *_i32(a,uint32(b)+uint32(_consts[112]))
if y<x{goto d
}
z= *_i32(a,uint32(l0)+68)
A= *_i32(a,uint32(b)+uint32(_consts[113]))
if A<z{goto e
}
B= *_i32(a,uint32(l0)+84)
C= *_i32(a,uint32(b)+uint32(_consts[114]))
if C<B{goto f
}
f= *_i32(a,uint32(b)+uint32(_consts[115]))
D= *_i32(a,uint32(l0)+80)
if f<D{goto g
}
g= *_i32(a,uint32(l0)+72)
E= *_i32(a,uint32(b)+uint32(_consts[116]))
if E<g{goto h
}
P= *_f64(a,uint32(c)+uint32(_consts[117]))
V= *_i64(a,uint32(b)+uint32(_consts[118]))
if base.F64_gt(P,base.F64_convert_i64_s(V))!=0{goto i
}
u= *_i64(a,uint32(l0)+96)
W= *_i64(a,uint32(b)+uint32(_consts[119]))
if W<u{goto j
}
F= *_i32(a,uint32(l0)+76)
if f*120<F{goto k
}
h= *_i32(a,uint32(l0)+4)
if 9437184<h{goto l
}
G= *_i32(a,uint32(l0)+8)
if 4096<G{goto m
}
H= *_i32(a,uint32(l0)+12)
if H<8{goto n
}
I= *_i32(a,uint32(l0)+16)
if I<8{goto o
}
J= *_i32(a,uint32(l0)+24)
if J<16{goto p
}
K= *_i32(a,uint32(l0)+28)
if K<16{goto q
}
L= *_i32(a,uint32(l0)+20)
if L==0{goto r
}
Q= *_f64(a,uint32(l0)+48)
if l3!=0{goto s
}
N=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
if uint32(N)<8{goto t
}
i=72
u:if l2!=0{goto v
}
j=64
w:R= *_f64(a,uint32(e+j))
X= *_i64(a,uint32(b)+uint32(_consts[118]))
o=base.F64_mul(R,base.F64_div(base.F64_convert_i64_s(u),base.F64_convert_i64_s(X)))
p=float64(0.8)
if base.F64_gt(o,p)!=0{goto x
}
q=p
y:r=q
z:if base.F64_lt(Q,r)!=0{goto A
}
if l5==0{goto a
}
S= *_f64(a,uint32(l0)+32)
T= *_f64(a,uint32(l0)+40)
if l4==1{goto B
}
s=float64(3)
C:if l4!=0{goto D
}
t=float64(1)
E:O=int32(*_u8(a,uint32(b)+uint32(_consts[120])))
if uint32(O)<8{goto F
}
k=56
G:if l2!=0{goto H
}
l=48
I:U= *_f64(a,uint32(e+l))
if base.F64_gt(base.F64_div(base.F64_mul(S,float64(8)),T),base.F64_mul(t,base.F64_mul(U,float64(1e+06))))==0{goto a
}
return 18
c:return 0
d:return 1
e:return 2
f:return 5
g:return 6
h:return 13
i:return 14
j:return 15
k:return 7
l:return 8
m:return 9
n:return 10
o:return 11
p:return 3
q:return 4
r:return 12
s:r=float64(0.8)
goto z
t:i=64
goto u
v:j=i
goto w
x:q=o
goto y
A:return 16
a:if int32(1)<<(uint(l1)%32)&268422348==0{goto J
}
if h*g<588251137{goto K
}
n=17
L:return n
B:s=float64(2)
goto C
D:t=s
goto E
F:k=48
goto G
H:l=k
goto I
J:return 21
K:n=21
goto L
}
func Fn29634(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var g,d,e,h,i,j,k,E,F,l,n,o,p,q,r,s int32
var f,G,c,t,u,v,w,x,y,z,A,B,C,H,I,D int32
var J,K,L,N,O,b int32
g= *_i32(a,uint32(l0)+uint32(_consts[121]))
d= *_i32(a,uint32(l0)+uint32(_consts[122]))
if 3<=d{goto f
}
if d<=0{goto c
}
if 39<=uint32(g-1){goto g
}
c=12
h:t=3
u=c<<1
v=int32(*_i16(a,uint32(l3)))
w=v>>31
x=v^w-w
if u<=x{b=t
goto b
}
y=int32(*_i16(a,uint32(l3)+2))
z=y>>31
A=y^z-z
if uint32(u)<=uint32(A){b=t
goto b
}
B=2
if c<=x{b=B
goto b
}
if c<=A{b=B
goto b
}
c:C= *_i32(a,uint32(l0)+uint32(_consts[125]))
if 2<=C{goto i
}
if C!=1{goto a
}
if l6==0{goto a
}
J=int32(*_u16(a,uint32(l4)))
if J!=0{goto a
}
K=int32(*_u16(a,uint32(l4)+2))
if K!=0{goto a
}
L=int32(*_u16(a,uint32(l5)))
if L!=0{goto a
}
N=int32(*_u16(a,uint32(l5)+2))
if N==0{goto d
}
a:O=int32(*_u8(a,uint32(l0)+uint32(_consts[126])))
b=O
b:return b
d:return 2
f:e=2
h=6
if uint32(h)<uint32(l2){goto j
}
i=h
k:if 9<uint32(l2){goto l
}
j=i
m:if uint32(g-1)<39{goto n
}
k=j
o:E= *_i32(a,uint32(l0)+uint32(_consts[123]))
F= *_i32(a,uint32(l0)+uint32(_consts[124]))
l=int32(uint32(k)>>(uint(base.B2i32(E*F<76801))%32))
n=int32(*_i16(a,uint32(l3)))
o=n>>31
if uint32(l)<=uint32(n^o-o){b=e
goto b
}
p=int32(*_i16(a,uint32(l3)+2))
q=p>>31
if uint32(p^q-q)<uint32(l){goto c
}
b=e
goto b
j:i=4
goto k
l:j=e
goto m
n:k=12
goto o
g:r=d-1
if 9<=uint32(l2){f=r*12+25572000
goto e
}
s=r*12
if 6<=uint32(l2){f=s+25572004
goto e
}
f=s+25572008
e:G= *_i32(a,uint32(f))
c=G
goto h
i:if uint32(l2)<7{goto a
}
H= *_i32(a,uint32(l1)+uint32(_consts[127]))
if 1<uint32(H){goto a
}
I= *_i32(a,uint32(l1)+uint32(_consts[128]))
if uint32(I)<64{goto a
}
D= *_i32(a,uint32(l1)+uint32(_consts[129]))
if uint32(D)<500{goto p
}
if 5000<=uint32(D){goto a
}
goto d
p:return 3
}
func Fn29827(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var n,H,I,J,g,r,K,s,b,h,o,L,t,N,O,u int32
var i,P,v,w,x,Q,R,y,S,T,U,V,z,W,X,A int32
var B,C,j,Y,Z,k,aa,ab,ac,ad,ae,c,p,d,af,q int32
var ag,ah,ai,aj,ak,al,am,an,D,ao,ap,aq,ar,as,at,au int32
var E,av,l,aw,ax,e,f,F,G,ay int32
_=W
n=0
H=m.G0
I=m.G4
if H-I<65536{goto c
}
J=m.G0
m.G0=J-32
g= *_i32(a,uint32(l0)+16)
if g<=0{goto d
}
r=1
K= *_i32(a,uint32(l1)+24)
s=K
b=n
h=n
o=n
e:L= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(l0)+32)
N=Fn30187(m,s,g-h,L+t*h,t)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u= *_i32(a,uint32(l1)+28)
i=(g+r)>>(uint(r)%32)-b
P= *_i32(a,uint32(u)+24)
v= *_i32(a,uint32(u)+32)
w=base.I32_div_s(P+v-1,v)
if w<i{goto f
}
x=i
g:if x!=0{goto h
}
A=b
i:B=N+h
C=0
j= *_i32(a,uint32(l1)+24)
Y= *_i32(a,uint32(j)+64)
Z= *_i32(a,uint32(j)+56)
if Z<=Y{e=j
f=C
goto b
}
k= *_i32(a,uint32(l1))
aa= *_i32(a,uint32(k))
ab= *_i32(a,uint32(aa<<2)+uint32(_consts[130]))
ac= *_i32(a,uint32(k)+16)
ad= *_i32(a,uint32(k)+20)
ae= *_i32(a,uint32(l1)+16)
c=j
p=ac+ad*(ae+o)
d=C
j:af= *_i32(a,uint32(c)+24)
if 0<af{e=c
f=d
goto b
}
q= *_i32(a,uint32(l1)+28)
ag= *_i32(a,uint32(q)+64)
ah= *_i32(a,uint32(q)+56)
if ah<=ag{e=c
f=d
goto b
}
ai= *_i32(a,uint32(q)+24)
if 0<ai{e=c
f=d
goto b
}
Fn29970(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1)+28)
Fn29970(m,ak)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l1)+32)
Fn29970(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
D= *_i32(a,uint32(l1)+24)
ao= *_i32(a,uint32(D)+68)
ap= *_i32(a,uint32(l1)+28)
aq= *_i32(a,uint32(ap)+68)
ar= *_i32(a,uint32(l1)+32)
as= *_i32(a,uint32(ar)+68)
at= *_i32(a,uint32(D)+52)
m.T0[ab].(func(*base.Module,int32,int32,int32,int32,int32))(m,ao,aq,as,p,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
E=d+1
av= *_i32(a,uint32(k)+20)
l= *_i32(a,uint32(l1)+24)
aw= *_i32(a,uint32(l)+64)
ax= *_i32(a,uint32(l)+56)
if aw<ax{c=l
p=p+av
d=E
goto j
}
e=l
f=E
b:F=f+o
if B<g{s=e
b=A
h=B
o=F
goto e
}
G=F
k:ay=m.G0
m.G0=ay+32
return G
c:base.Wasm_trap_unreachable()
for{}
d:G=0
goto k
a:return 0
f:x=w
goto g
h:Q= *_i32(a,uint32(l1)+28)
R= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+36)
S=Fn30187(m,Q,i,R+y*b,y)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1)+32)
V= *_i32(a,uint32(l0)+28)
z= *_i32(a,uint32(l0)+36)
W=Fn30187(m,U,i,V+z*b,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
A=S+b
goto i
}
func Fn30116(m*base.Module,l0 int32)int64{a:=m.M
var z,k,F,G,A,B,f,H,I,C,J,K,l,L,N,g int64
var n,o,O,P,p,D,h int64
var i,Q,b,d,q,r,s,t,j,c,u,v,R,S,e,w int32
var x,E,T,U,y,V,W int32
z=0
i=0
Q=m.G0
b=Q-32
m.G0=b
d=b+8
*_i64(a,uint32(d)+8)=z
*_i64(a,uint32(d)+16)=281470681743360
k=z
q=i
r=l0
s=i
t=i
j=i
e:c= *_i32(a,uint32(r))
if c==0{f=k
e=q
w=t
x=j
goto b
}
*_i32(a,uint32(d)+20)=s
u=c+q
*_i32(a,uint32(d)+8)=u
v=t+1
*_i32(a,uint32(d)+12)=v
if uint32(c)<=255{goto f
}
R= *(*int32)(unsafe.Add(a,_consts[131]))
G=m.T0[R].(func(*base.Module,int32)int64)(m,c)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
A=G
g:B=A+k
if uint32(c)<=uint32(j){f=B
e=u
w=v
x=j
goto b
}
*_i32(a,uint32(d)+16)=c
f=B
e=u
w=v
x=c
b:E=s+1
if E!=256{k=f
q=e
r=r+4
s=E
t=w
j=x
goto e
}
if uint32(e)<=255{goto h
}
T= *(*int32)(unsafe.Add(a,_consts[131]))
I=m.T0[T].(func(*base.Module,int32)int64)(m,e)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
C=I
i: *_i64(a,uint32(d))=C-f
y= *_i32(a,uint32(b)+20)
if 4<y{goto j
}
if y<2{h=0
goto a
}
switch y-2{case 0:goto k
case 1:g=950
goto d
default:}
g=700
d:n= *_i64(a,uint32(b)+8)
V= *_i32(a,uint32(b)+16)
W= *_i32(a,uint32(b)+24)
o=n*(1000-g)+g*base.I64_extend_i32_u(V<<1-W)<<23
if 0<=o{goto l
}
P=base.I64_div_u_s(500-o,int64(1000))
p=0-P
m:if uint64(p)<uint64(n){goto n
}
D=p
o:h=D
a:m.G0=b+32
return h
f:F= *_i64(a,uint32(c<<3)+uint32(_consts[132]))
A=F
goto g
c:return 0
h:H= *_i64(a,uint32(e<<3)+uint32(_consts[132]))
C=H
goto i
j:g=627
goto d
k:J= *_i64(a,uint32(b)+8)
K=int64(*_u32(a,uint32(b)+16))
l=J+K*830472192
if!(0<=l){N=base.I64_div_u_s(50-l,int64(100))
h=0-N
goto a
}
L=base.I64_div_u_s(l+50,int64(100))
h=L
goto a
l:O=base.I64_div_u_s(o+500,int64(1000))
p=O
goto m
n:D=n
goto o
}
func Fn30415(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var d,u,g,h,i,H,v,w,j,b,k,e,l,x,f,y int32
var z,n,A,o,p,B,q,C,D,c,r,E,s,I,t,F int32
var G int32
if l4<=0{goto a
}
d= *_i32(a,uint32(l0)+112)
if d==0{goto a
}
u=d&3
g=l2
h=l3
i=l4
b:H= *_i32(a,uint32(l1))
v= *_i32(a,uint32(H+g<<2))
w= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(d)<4)==j{goto c
}
C=w
D=j
d:c=C
r=D+v
E=u
e:s=int32(*_u8(a,uint32(r)))
I=255
*_u8(a,uint32(c+3))=uint8(I)
*_u8(a,uint32(c+2))=uint8(s)
t=1
*_u8(a,uint32(c+t))=uint8(s)
*_u8(a,uint32(c))=uint8(s)
F=E-t
if F!=0{c=c+4
r=r+t
E=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:b=w
k=j
g:e=k+v
l=int32(*_u8(a,uint32(e)))
x=3
f=255
*_u8(a,uint32(b+x))=uint8(f)
y=2
*_u8(a,uint32(b+y))=uint8(l)
z=1
*_u8(a,uint32(b+z))=uint8(l)
*_u8(a,uint32(b))=uint8(l)
n=int32(*_u8(a,uint32(e+z)))
*_u8(a,uint32(b+7))=uint8(f)
*_u8(a,uint32(b+6))=uint8(n)
*_u8(a,uint32(b+5))=uint8(n)
A=4
*_u8(a,uint32(b+A))=uint8(n)
o=int32(*_u8(a,uint32(e+y)))
*_u8(a,uint32(b+11))=uint8(f)
*_u8(a,uint32(b+10))=uint8(o)
*_u8(a,uint32(b+9))=uint8(o)
*_u8(a,uint32(b+8))=uint8(o)
p=int32(*_u8(a,uint32(e+x)))
*_u8(a,uint32(b+15))=uint8(f)
*_u8(a,uint32(b+14))=uint8(p)
*_u8(a,uint32(b+13))=uint8(p)
*_u8(a,uint32(b+12))=uint8(p)
B=b+16
q=k+A
if d&-4!=q{b=B
k=q
goto g
}
if u==0{goto f
}
C=B
D=q
goto d
}
func Fn30442(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,x,k,l,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,E,s,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:E=2
s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+E))=uint16(s)
*_u16(a,uint32(d+4))=uint16(s)
I=4095
*_u16(a,uint32(d+6))=uint16(I)
*_u16(a,uint32(d))=uint16(s)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:x=2
k=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+x))=uint16(k)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=6
f=4095
*_u16(a,uint32(b+y))=uint16(f)
*_u16(a,uint32(b))=uint16(k)
n=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+10))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+14))=uint16(f)
z=8
*_u16(a,uint32(b+z))=uint16(n)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+22))=uint16(f)
*_u16(a,uint32(b+16))=uint16(o)
p=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+30))=uint16(f)
*_u16(a,uint32(b+24))=uint16(p)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30445(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,x,k,l,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,s,E,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+6))=uint16(s)
*_u16(a,uint32(d+4))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
I=4095
*_u16(a,uint32(d))=uint16(I)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:x=6
k=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+x))=uint16(k)
l=4
*_u16(a,uint32(b+l))=uint16(k)
y=2
*_u16(a,uint32(b+y))=uint16(k)
f=4095
*_u16(a,uint32(b))=uint16(f)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(f)
o=int32(*_u16(a,uint32(c+l)))
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(f)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+30))=uint16(p)
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(f)
A=b+32
q=w+l
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30446(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var e,H,t,g,h,i,u,v,j,c,b,w,k,l,x,y int32
var f,n,z,o,p,A,q,B,C,r,d,D,s,E,I,F int32
var G int32
if l4<=0{goto a
}
e= *_i32(a,uint32(l0)+112)
if e==0{goto a
}
H= *_i32(a,uint32(l1))
t=e&3
g=l2
h=l3
i=l4
b:u= *_i32(a,uint32(H+g<<2))
v= *_i32(a,uint32(h))
j=0
if base.B2i32(uint32(e)<4)==j{goto c
}
B=v
C=j
d:r=u+C<<1
d=B
D=t
e:s=int32(*_u16(a,uint32(r)))
*_u16(a,uint32(d+4))=uint16(s)
*_u16(a,uint32(d+6))=uint16(s)
E=2
*_u16(a,uint32(d+E))=uint16(s)
I=4095
*_u16(a,uint32(d))=uint16(I)
F=D-1
if F!=0{r=r+E
d=d+8
D=F
goto e
}
f:G=1
if 2<=i{g=g+G
h=h+4
i=i-G
goto b
}
a:return
c:c=u
b=v
w=j
g:k=4
l=int32(*_u16(a,uint32(c)))
*_u16(a,uint32(b+k))=uint16(l)
x=6
*_u16(a,uint32(b+x))=uint16(l)
y=2
*_u16(a,uint32(b+y))=uint16(l)
f=4095
*_u16(a,uint32(b))=uint16(f)
n=int32(*_u16(a,uint32(c+y)))
*_u16(a,uint32(b+12))=uint16(n)
*_u16(a,uint32(b+14))=uint16(n)
*_u16(a,uint32(b+10))=uint16(n)
z=8
*_u16(a,uint32(b+z))=uint16(f)
o=int32(*_u16(a,uint32(c+k)))
*_u16(a,uint32(b+20))=uint16(o)
*_u16(a,uint32(b+22))=uint16(o)
*_u16(a,uint32(b+18))=uint16(o)
*_u16(a,uint32(b+16))=uint16(f)
p=int32(*_u16(a,uint32(c+x)))
*_u16(a,uint32(b+28))=uint16(p)
*_u16(a,uint32(b+30))=uint16(p)
*_u16(a,uint32(b+26))=uint16(p)
*_u16(a,uint32(b+24))=uint16(f)
A=b+32
q=w+k
if e&-4!=q{c=c+z
b=A
w=q
goto g
}
if t==0{goto f
}
B=A
C=q
goto d
}
func Fn30593(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var v,O,P,o,f,w,c,d,x,Q,R,h,y,i,z,S int32
var A,B,T,j,U,V,W,p,C,q,D,e,g,E,F,b int32
var X,G,H,k,Y,Z,I,aa,ab,l,ac,J,ad,ae,r,af int32
var ag,K,n,s,t,u,ah,L,ai,N,aj int32
v=0
O= *_i32(a,uint32(l0)+312)
if v<O{P= *_i32(a,uint32(l3))
o=v
for{f=2
w=o<<(uint(f)%32)
c= *_i32(a,uint32(P+w))
d= *_i32(a,uint32(l2+w))
x=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(c))=uint8(x)
Q=int32(*_u8(a,uint32(d)+1))
R=int32(uint32(Q+x*3+f)>>(uint(f)%32))
*_u8(a,uint32(c)+1)=uint8(R)
h=c+f
y=d+1
i= *_i32(a,uint32(l1)+40)
z=i-f
if z==0{n=y
s=c
t=h
}else{if i&1==0{p=y
C=c
q=h
D=z
}else{S=int32(*_u8(a,uint32(d)+1))
A=3
B=S*A
T=int32(*_u8(a,uint32(d)))
j=2
U=int32(uint32(B+T+1)>>(uint(j)%32))
*_u8(a,uint32(c)+2)=uint8(U)
V=int32(*_u8(a,uint32(d)+2))
W=int32(uint32(B+V+j)>>(uint(j)%32))
*_u8(a,uint32(c)+3)=uint8(W)
p=d+j
C=h
q=c+4
D=i-A
}
if i==3{n=p
s=h
t=q
}else{e=p
g=q-2
E=C
F=D
for{b=2
X=int32(*_u8(a,uint32(e)))
G=3
H=X*G
k=1
Y=int32(*_u8(a,uint32(e-k)))
Z=int32(uint32(H+Y+k)>>(uint(b)%32))
*_u8(a,uint32(g+b))=uint8(Z)
I=e+k
aa=int32(*_u8(a,uint32(I)))
ab=int32(uint32(H+aa+b)>>(uint(b)%32))
*_u8(a,uint32(E)+3)=uint8(ab)
l=g+4
ac=int32(*_u8(a,uint32(I)))
J=ac*G
ad=int32(*_u8(a,uint32(e)))
ae=int32(uint32(J+ad+k)>>(uint(b)%32))
*_u8(a,uint32(l))=uint8(ae)
r=e+b
af=int32(*_u8(a,uint32(r)))
ag=int32(uint32(J+af+b)>>(uint(b)%32))
*_u8(a,uint32(g+5))=uint8(ag)
K=F-b
if K!=0{e=r
g=l
E=l
F=K
continue
}
break
break
}
n=r
s=l
t=g+6
}
}
u=1
ah=int32(*_u8(a,uint32(n-u)))
L=int32(*_u8(a,uint32(n)))
ai=int32(uint32(ah+L*3+u)>>2)
*_u8(a,uint32(t))=uint8(ai)
*_u8(a,uint32(s)+3)=uint8(L)
N=o+u
aj= *_i32(a,uint32(l0)+312)
if N<aj{o=N
continue
}
break
break
}
}else{}
return
}
func Fn30598(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var h,l,j,ap,aq,x,d,b,e,y,n,o,z,A,B,ar int32
var p,q,as,C,at,r,D,i,s,E,F,G,au,t,u,av int32
var H,aw,c,I,J,K,L,v,N,w,ax,ay,O,P,Q,R int32
var S,T,U,f,g,V,W,k,az,aA,X,aB,aC,Y,aD,aE int32
var Z,aF,aG,aa,ab,ac,ad,aH,ae,aI,af,ag,ah,ai,aj,ak int32
var al,am,aJ,aK,an,ao int32
h=0
l= *_i32(a,uint32(l0)+312)
if l<=h{goto a
}
j= *_i32(a,uint32(l3))
ap= *_i32(a,uint32(l0)+452)
aq= *_i32(a,uint32(l1)+4)
x=ap+aq
d=int32(*_u8(a,uint32(x+174)))
b=d-1
e=int32(*_u8(a,uint32(x+164)))
if e!=0{goto e
}
if 2<=uint32(d){goto f
}
aK= *_i32(a,uint32(l0)+112)
an=0
g:if aK!=0{goto b
}
ao=an+d
if ao<l{an=ao
goto g
}
a:return
b:goto b
e:if uint32(d)<=1{goto h
}
i=h
s=h
i:E= *_i32(a,uint32(l0)+112)
if E!=0{goto j
}
c=0
k:if b<=0{goto c
}
I=2
J=j+i<<(uint(I)%32)
K=j+(i+1)<<(uint(I)%32)
L=b&3
if L==0{goto l
}
v=J
N=L
w=K
m:if c!=0{goto n
}
o:O=4
P=w+O
Q=v+O
R=N-1
if R!=0{v=Q
N=R
w=P
goto m
}
S=b& -4
T=Q
U=P
p:if uint32(b)<4{goto c
}
f=T
g=U
V=S+4
q:W=0
k=base.B2i32(c==W)
if k==W{goto r
}
s:if k==0{goto t
}
u:if k==0{goto v
}
w:if k==0{goto x
}
y:aa=16
ab=4
ac=V-ab
if ab<ac{f=f+aa
g=g+aa
V=ac
goto q
}
c:ad=i+d
aH= *_i32(a,uint32(l0)+312)
if ad<aH{i=ad
s=s+1
goto i
}
goto a
h:y=l
n=h
o=h
z:z= *_i32(a,uint32(l0)+112)
if z!=0{goto A
}
r=y
B:D=n+d
if D<r{y=r
n=D
o=o+1
goto z
}
goto a
A:A=2
B= *_i32(a,uint32(j+n<<(uint(A)%32)))
ar= *_i32(a,uint32(l2+o<<(uint(A)%32)))
p=ar
q=B
C:if e!=0{goto D
}
E:C=e+q
if uint32(C)<uint32(B+z){p=p+1
q=C
goto C
}
at= *_i32(a,uint32(l0)+312)
r=at
goto B
D:as=int32(*_u8(a,uint32(p)))
base.MemoryFill(m,q,as,e)
goto E
j:F=2
G= *_i32(a,uint32(j+i<<(uint(F)%32)))
au= *_i32(a,uint32(l2+s<<(uint(F)%32)))
t=au
u=G
F:if e!=0{goto G
}
H:H=e+u
if uint32(H)<uint32(G+E){t=t+1
u=H
goto F
}
aw= *_i32(a,uint32(l0)+112)
c=aw
goto k
G:av=int32(*_u8(a,uint32(t)))
base.MemoryFill(m,u,av,e)
goto H
l:S=b
T=J
U=K
goto p
n:ax= *_i32(a,uint32(w))
ay= *_i32(a,uint32(v))
base.MemoryCopy(m,ax,ay,c)
goto o
r:az= *_i32(a,uint32(g))
aA= *_i32(a,uint32(f))
base.MemoryCopy(m,az,aA,c)
goto s
t:X=4
aB= *_i32(a,uint32(g+X))
aC= *_i32(a,uint32(f+X))
base.MemoryCopy(m,aB,aC,c)
goto u
v:Y=8
aD= *_i32(a,uint32(g+Y))
aE= *_i32(a,uint32(f+Y))
base.MemoryCopy(m,aD,aE,c)
goto w
x:Z=12
aF= *_i32(a,uint32(g+Z))
aG= *_i32(a,uint32(f+Z))
base.MemoryCopy(m,aF,aG,c)
goto y
f:ae=0
I:aI= *_i32(a,uint32(l0)+112)
if aI!=0{goto b
}
if b<=0{goto d
}
af=b&3
if af==0{goto J
}
ag=af
K:ah=ag-1
if ah!=0{ag=ah
goto K
}
ai=b& -4
L:if uint32(b)<4{goto d
}
aj=ai+4
M:ak=4
al=aj-ak
if ak<al{aj=al
goto M
}
d:am=ae+d
aJ= *_i32(a,uint32(l0)+312)
if am<aJ{ae=am
goto I
}
goto a
J:ai=b
goto L
}
func Fn30896(m*base.Module,l0 int32){a:=m.M
var d,i,c,f,e,j,k,l,p,q,n,g,h,r,s,t int32
var o,u,v,w,x,y,b int32
d=int32(*_i16(a,uint32(l0)+252))
i=int32(*_i16(a,uint32(l0)+248))
c=int32(*_i16(a,uint32(l0)+254))
f=int32(*_i16(a,uint32(l0)+250))
e=(d*i+c*f- -8192)>>14
if e<=16381{goto g
}
k=2
*_i32(a,uint32(l0)+472)=c<<(uint(k)%32)
*_i32(a,uint32(l0)+468)=d<<(uint(k)%32)
if d==16384{goto h
}
if c!=16384{goto b
}
g=19685
h=19684
c: *_i32(a,uint32(l0)+492)=h
*_i32(a,uint32(l0)+488)=g
if i==16384{goto i
}
if f==16384{goto j
}
*_i32(a,uint32(l0)+476)=19690
d:r=int32(*_u16(a,uint32(l0)+244))
if r==16384{goto k
}
s=int32(*_u16(a,uint32(l0)+246))
if s==16384{goto l
}
*_i32(a,uint32(l0)+480)=19691
e:if c|f!=0{b=0
goto a
}
t= *_i32(a,uint32(l0)+516)
if t!=0{b=0
goto a
}
o= *_i32(a,uint32(l0))
u= *_i32(a,uint32(o)+96)
v= *_i32(a,uint32(u)+56)
if v!=40{b=0
goto a
}
w= *_i32(a,uint32(l0)+308)
if w!=3{b=0
goto a
}
x= *_i32(a,uint32(l0)+520)
if x==2{b=0
goto a
}
y=int32(*_u8(a,uint32(o)+9))
b=base.B2i32(y&32==0)
a: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(b)
return
b:g=19687
h=19686
goto c
f: *_i32(a,uint32(l0)+472)=n
goto b
m:l=16
p=base.I32_div_s(d<<(uint(l)%32),e)
*_i32(a,uint32(l0)+468)=p
q=base.I32_div_s(c<<(uint(l)%32),e)
n=q
goto f
g:if 10920<uint32(e+5460){goto m
}
j=0
*_i32(a,uint32(l0)+468)=j
n=j
goto f
h:g=19683
h=19682
goto c
i: *_i32(a,uint32(l0)+476)=19688
goto d
j: *_i32(a,uint32(l0)+476)=19689
goto d
k: *_i32(a,uint32(l0)+480)=19688
goto e
l: *_i32(a,uint32(l0)+480)=19689
goto e
}
func Fn31013(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,C,b,o,D,E,f,F,p,q,e,G,r,s,g int32
var t,j,H,d,h,u,k,I,v,l,w,i,x,J,n,K int32
var y,L,N,z,O,P,c int32
A=m.G0
B=m.G4
if A-B<65536{goto c
}
C=m.G0
b=C-80
m.G0=b
o= *_i32(a,uint32(l0)+100)
D= *_i32(a,uint32(l1)+60)
m.T0[D].(func(*base.Module,int32,int32,int32,int32))(m,l1,b+16,4,b+12)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
f= *_i32(a,uint32(b)+12)
if f<0{goto d
}
if uint32(f-5)<4294967292{goto e
}
F= *_i32(a,uint32(l0)+100)
p=0
*_i32(a,uint32(b)+76)=p
q= *_i32(a,uint32(l0)+532)
if q==p{goto f
}
g=q
g:t= *_i32(a,uint32(g)+4)
if t!=0{goto h
}
i: *_i32(a,uint32(g)+4)=f
j=0
*_i32(a,uint32(b)+8)=j
H= *_i32(a,uint32(b)+12)
if H<=j{c=j
goto a
}
d=b+16
h=g+8
u=0
j:k= *_i32(a,uint32(d))
I=int32(*_u8(a,uint32(k)))
if I==47{goto k
}
l=k
l:w= *_i32(a,uint32(d+4))
if l==w{goto m
}
i=w-l
x= *_i32(a,uint32(h))
if x!=0{goto n
}
o:n=Fn30775(m,o,i+1,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(h))=n
y= *_i32(a,uint32(b)+8)
if y!=0{c=y
goto a
}
if i!=0{goto p
}
q:N=0
*_u8(a,uint32(i+n))=uint8(N)
z=u+1
O= *_i32(a,uint32(b)+12)
if z<O{d=d+12
h=h+4
u=z
goto j
}
P= *_i32(a,uint32(b)+8)
c=P
a: *_i32(a,uint32(l1)+12)=c
m.G0=b+80
return
c:base.Wasm_trap_unreachable()
for{}
b:return
d:c=162
goto a
e:c=3
goto a
f:e=Fn30728(m,F,420,b+76)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
r= *_i32(a,uint32(b)+76)
if r!=0{c=r
goto a
}
*_i64(a,uint32(e)+136)=0
s=0
*_i32(a,uint32(e)+416)=s
*_i32(a,uint32(e)+24)=s
*_i32(a,uint32(l0)+532)=e
g=e
goto g
h:if t!=f{c=3
goto a
}
goto i
k:v=k+1
*_i32(a,uint32(d))=v
l=v
goto l
m:c=3
goto a
n:Fn30730(m,o,x)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto o
p:L= *_i32(a,uint32(d))
base.MemoryCopy(m,n,L,i)
goto q
}
func Fn31032(m*base.Module,l0 int32)int32{a:=m.M
var I,cn,co,cp,d,bk,cq,bl,bm,ar,bn,bo,as,bp,cr,cs int32
var ct,bq,J,br,at,cu,bs,T,h,g,cv,cw,b,e,U,i int32
var bt,j,au,V,cx,W,K,cy,cz,cA,cB,cC,cD,cE,bu,av int32
var aw,ax,bv,cF,cG,bw,k,bx,l,ay,X,cH,Y,L,cI,cJ int32
var cK,cL,cM,cN,cO,by,az,aA,aB,bz,cP,cQ,bA,n,bB,o int32
var aC,Z,cR,aa,N,cS,cT,cU,cV,cW,cX,cY,bC,aD,aE,aF int32
var bD,cZ,c0,bE,p,bF,q,aG,ab,c1,ac,O,c2,c3,c4,c5 int32
var c6,c7,c8,bG,aH,aI,aJ,bH,c9,da,bI,db,dc,dd,r,bJ int32
var s,aK,ad,de,df,dg,dh,bK,aL,aM,aN,bL,di,bM,t,bN int32
var u,aO,ae,dj,dk,dl,dm,bO,aP,aQ,aR,bP,dn,bQ,do,dp int32
var dq,dr,bR,ds,aS,bS,aT,aU,bT,c,f,af,v,bU,w,aV int32
var ag,dt,ah,P,du,dv,dw,dx,dy,dz,dA,bV,aW,aX,aY,bW int32
var dB,dC,bX,x,bY,y,aZ,ai,dD,aj,Q,dE,dF,dG,dH,dI int32
var dJ,dK,bZ,a0,a1,a2,b0,dL,dM,b1,z,b2,A,a3,ak,dN int32
var al,R,dO,dP,dQ,dR,dS,dT,dU,b3,a4,a5,a6,b4,dV,dW int32
var b5,B,b6,C,a7,am,dX,an,S,dY,dZ,d0,d1,d2,d3,d4 int32
var b7,a8,a9,ba,b8,d5,d6,b9,d7,d8,d9,D,ca,E,bb,ao int32
var ea,eb,ec,ed,cb,bc,bd,be,cc,ee,cd,F,ce,G,bf,ap int32
var ef,eg,eh,ei,cf,bg,bh,bi,cg,ej,ch,ek,el,em,en,ci int32
var eo,cj,ck,bj,cl,aq,ep,eq,cm,er,es,et,eu,ev,H int32
var ew,ex int64
I=0
cn=m.G0
co=m.G4
if cn-co<65536{goto r
}
cp=m.G0
d=cp-208
m.G0=d
bk=0
*_i32(a,uint32(d)+204)=bk
cq= *_i32(a,uint32(l0))
bl= *_i32(a,uint32(cq)+760)
bm= *_i32(a,uint32(bl)+3076)
ar= *_i32(a,uint32(bl))
if ar==bk{goto s
}
bn= *_i32(a,uint32(ar)+16)
if bn==0{goto t
}
bo=ar+20
as=bo
u:bp= *_i32(a,uint32(as))
cr= *_i32(a,uint32(bp))
cs= *_i32(a,uint32(cr)+8)
ct=Fn37990(m,cs,8657792)
a=m.M
if ct==0{goto v
}
bq=as+4
if uint32(bq)<uint32(bo+bn<<2){as=bq
goto u
}
J=0
c:if J==0{H=I
goto b
}
if bm==0{H=I
goto b
}
br= *_i32(a,uint32(bm))
if br==0{H=I
goto b
}
at=m.T0[br].(func(*base.Module,int32)int32)(m,J)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if at==0{H=I
goto b
}
bs= *_i32(a,uint32(l0))
T= *_i32(a,uint32(bs)+760)
h= *_i32(a,uint32(bs)+100)
g=Fn30728(m,h,1028,d+204)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw= *_i32(a,uint32(d)+204)
if cw!=0{goto d
}
b=T+1372
e=d+8
U=0
base.MemoryFill(m,e,U,int32(196))
i=int32(*_u8(a,uint32(b)+184))
*_u8(a,uint32(e)+8)=uint8(i)
if i==U{goto e
}
bt=i&3
if 4<=uint32(i){goto w
}
av=U
x:aw=av<<1+e+12
ax=av<<2+b+188
bv=bt
y:cF= *_i32(a,uint32(ax))
cG=int32(uint32(cF+32768)>>16)
*_u16(a,uint32(aw))=uint16(cG)
bw=bv-1
if bw!=0{aw=aw+2
ax=ax+4
bv=bw
goto y
}
e:k=int32(*_u8(a,uint32(b)+185))
*_u8(a,uint32(e)+9)=uint8(k)
if k==0{goto f
}
bx=k&3
if 4<=uint32(k){goto z
}
az=0
A:aA=az<<1+e+40
aB=az<<2+b+244
bz=bx
B:cP= *_i32(a,uint32(aB))
cQ=int32(uint32(cP+32768)>>16)
*_u16(a,uint32(aA))=uint16(cQ)
bA=bz-1
if bA!=0{aA=aA+2
aB=aB+4
bz=bA
goto B
}
f:n=int32(*_u8(a,uint32(b)+186))
*_u8(a,uint32(e)+10)=uint8(n)
if n==0{goto g
}
bB=n&3
if 4<=uint32(n){goto C
}
aD=0
D:aE=aD<<1+e+60
aF=aD<<2+b+284
bD=bB
E:cZ= *_i32(a,uint32(aF))
c0=int32(uint32(cZ+32768)>>16)
*_u16(a,uint32(aE))=uint16(c0)
bE=bD-1
if bE!=0{aE=aE+2
aF=aF+4
bD=bE
goto E
}
g:p=int32(*_u8(a,uint32(b)+187))
*_u8(a,uint32(e)+11)=uint8(p)
if p==0{goto h
}
bF=p&3
if 4<=uint32(p){goto F
}
aH=0
G:aI=aH<<1+e+88
aJ=aH<<2+b+340
bH=bF
H:c9= *_i32(a,uint32(aJ))
da=int32(uint32(c9+32768)>>16)
*_u16(a,uint32(aI))=uint16(da)
bI=bH-1
if bI!=0{aI=aI+2
aJ=aJ+4
bH=bI
goto H
}
h:db= *_i32(a,uint32(b)+380)
*_i32(a,uint32(e)+108)=db
ew= *_i64(a,uint32(b)+384)
*_i64(a,uint32(e)+112)=ew
dc= *_i32(a,uint32(b)+392)
*_u16(a,uint32(e)+120)=uint16(dc)
dd= *_i32(a,uint32(b)+396)
*_u16(a,uint32(e)+122)=uint16(dd)
r=int32(*_u8(a,uint32(b)+400))
*_u8(a,uint32(e)+124)=uint8(r)
if r==0{goto i
}
bJ=r&3
if 4<=uint32(r){goto I
}
aL=0
J:aM=aL<<1+e+128
aN=aL<<2+b+404
bL=bJ
K:di= *_i32(a,uint32(aN))
*_u16(a,uint32(aM))=uint16(di)
bM=bL-1
if bM!=0{aM=aM+2
aN=aN+4
bL=bM
goto K
}
i:t=int32(*_u8(a,uint32(b)+401))
*_u8(a,uint32(e)+125)=uint8(t)
if t==0{goto j
}
bN=t&3
if 4<=uint32(t){goto L
}
aP=0
M:aQ=aP<<1+e+154
aR=aP<<2+b+456
bP=bN
N:dn= *_i32(a,uint32(aR))
*_u16(a,uint32(aQ))=uint16(dn)
bQ=bP-1
if bQ!=0{aQ=aQ+2
aR=aR+4
bP=bQ
goto N
}
j:do=int32(*_u8(a,uint32(b)+508))
*_u8(a,uint32(e)+126)=uint8(do)
dp= *_i32(a,uint32(b)+520)
*_i32(a,uint32(e)+184)=dp
dq= *_i32(a,uint32(b)+516)
*_i32(a,uint32(e)+4)=dq
dr= *_i32(a,uint32(at))
bR=m.T0[dr].(func(*base.Module,int32,int32,int32)int32)(m,h,d+8,g)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(d)+204)=bR
if bR!=0{goto d
}
aS= *_i32(a,uint32(T)+2020)
if aS==0{goto O
}
bS=aS<<2
aT=g+bS
aU=bS+T+2020
bT=aS
P:c= *_i32(a,uint32(aU))
f=d+8
af=0
base.MemoryFill(m,f,af,int32(196))
v=int32(*_u8(a,uint32(c)+184))
*_u8(a,uint32(f)+8)=uint8(v)
if v==af{goto k
}
bU=v&3
if 4<=uint32(v){goto Q
}
aW=af
R:aX=aW<<1+f+12
aY=aW<<2+c+188
bW=bU
S:dB= *_i32(a,uint32(aY))
dC=int32(uint32(dB+32768)>>16)
*_u16(a,uint32(aX))=uint16(dC)
bX=bW-1
if bX!=0{aX=aX+2
aY=aY+4
bW=bX
goto S
}
k:x=int32(*_u8(a,uint32(c)+185))
*_u8(a,uint32(f)+9)=uint8(x)
if x==0{goto l
}
bY=x&3
if 4<=uint32(x){goto T
}
a0=0
U:a1=a0<<1+f+40
a2=a0<<2+c+244
b0=bY
V:dL= *_i32(a,uint32(a2))
dM=int32(uint32(dL+32768)>>16)
*_u16(a,uint32(a1))=uint16(dM)
b1=b0-1
if b1!=0{a1=a1+2
a2=a2+4
b0=b1
goto V
}
l:z=int32(*_u8(a,uint32(c)+186))
*_u8(a,uint32(f)+10)=uint8(z)
if z==0{goto m
}
b2=z&3
if 4<=uint32(z){goto W
}
a4=0
X:a5=a4<<1+f+60
a6=a4<<2+c+284
b4=b2
Y:dV= *_i32(a,uint32(a6))
dW=int32(uint32(dV+32768)>>16)
*_u16(a,uint32(a5))=uint16(dW)
b5=b4-1
if b5!=0{a5=a5+2
a6=a6+4
b4=b5
goto Y
}
m:B=int32(*_u8(a,uint32(c)+187))
*_u8(a,uint32(f)+11)=uint8(B)
if B==0{goto n
}
b6=B&3
if 4<=uint32(B){goto Z
}
a8=0
aa:a9=a8<<1+f+88
ba=a8<<2+c+340
b8=b6
ab:d5= *_i32(a,uint32(ba))
d6=int32(uint32(d5+32768)>>16)
*_u16(a,uint32(a9))=uint16(d6)
b9=b8-1
if b9!=0{a9=a9+2
ba=ba+4
b8=b9
goto ab
}
n:d7= *_i32(a,uint32(c)+380)
*_i32(a,uint32(f)+108)=d7
ex= *_i64(a,uint32(c)+384)
*_i64(a,uint32(f)+112)=ex
d8= *_i32(a,uint32(c)+392)
*_u16(a,uint32(f)+120)=uint16(d8)
d9= *_i32(a,uint32(c)+396)
*_u16(a,uint32(f)+122)=uint16(d9)
D=int32(*_u8(a,uint32(c)+400))
*_u8(a,uint32(f)+124)=uint8(D)
if D==0{goto o
}
ca=D&3
if 4<=uint32(D){goto ac
}
bc=0
ad:bd=bc<<1+f+128
be=bc<<2+c+404
cc=ca
ae:ee= *_i32(a,uint32(be))
*_u16(a,uint32(bd))=uint16(ee)
cd=cc-1
if cd!=0{bd=bd+2
be=be+4
cc=cd
goto ae
}
o:F=int32(*_u8(a,uint32(c)+401))
*_u8(a,uint32(f)+125)=uint8(F)
if F==0{goto p
}
ce=F&3
if 4<=uint32(F){goto af
}
bg=0
ag:bh=bg<<1+f+154
bi=bg<<2+c+456
cg=ce
ah:ej= *_i32(a,uint32(bi))
*_u16(a,uint32(bh))=uint16(ej)
ch=cg-1
if ch!=0{bh=bh+2
bi=bi+4
cg=ch
goto ah
}
p:ek=int32(*_u8(a,uint32(c)+508))
*_u8(a,uint32(f)+126)=uint8(ek)
el= *_i32(a,uint32(c)+520)
*_i32(a,uint32(f)+184)=el
em= *_i32(a,uint32(c)+516)
*_i32(a,uint32(f)+4)=em
en= *_i32(a,uint32(at))
ci=m.T0[en].(func(*base.Module,int32,int32,int32)int32)(m,h,d+8,aT)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*_i32(a,uint32(d)+204)=ci
if ci!=0{goto d
}
cj=4
ck=bT-1
if ck!=0{aT=aT-cj
aU=aU-cj
bT=ck
goto P
}
O: *_i32(a,uint32(l0)+44)= -1
ev= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(ev))=g
H=I
b:m.G0=d+208
return H
r:base.Wasm_trap_unreachable()
for{}
s:J=0
goto c
t:J=0
goto c
v:J=bp
goto c
a:return 0
d:if g!=0{goto ai
}
aj:Fn30730(m,h,g)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu= *_i32(a,uint32(d)+204)
H=eu
goto b
w:j=d+26
au=U
ak:V=b+au
cx= *_i32(a,uint32(V+188))
W=32768
K=16
cy=int32(uint32(cx+W)>>(uint(K)%32))
*_u16(a,uint32(j-6))=uint16(cy)
cz= *_i32(a,uint32(V+192))
cA=int32(uint32(cz+W)>>(uint(K)%32))
*_u16(a,uint32(j-4))=uint16(cA)
cB= *_i32(a,uint32(V+196))
cC=int32(uint32(cB+W)>>(uint(K)%32))
*_u16(a,uint32(j-2))=uint16(cC)
cD= *_i32(a,uint32(V+200))
cE=int32(uint32(cD+W)>>(uint(K)%32))
*_u16(a,uint32(j))=uint16(cE)
bu=au+K
if i<<2&1008!=bu{j=j+8
au=bu
goto ak
}
if bt==0{goto e
}
av=i&252
goto x
z:l=d+54
ay=0
al:X=b+ay
cH= *_i32(a,uint32(X+244))
Y=32768
L=16
cI=int32(uint32(cH+Y)>>(uint(L)%32))
*_u16(a,uint32(l-6))=uint16(cI)
cJ= *_i32(a,uint32(X+248))
cK=int32(uint32(cJ+Y)>>(uint(L)%32))
*_u16(a,uint32(l-4))=uint16(cK)
cL= *_i32(a,uint32(X+252))
cM=int32(uint32(cL+Y)>>(uint(L)%32))
*_u16(a,uint32(l-2))=uint16(cM)
cN= *_i32(a,uint32(X+256))
cO=int32(uint32(cN+Y)>>(uint(L)%32))
*_u16(a,uint32(l))=uint16(cO)
by=ay+L
if k<<2&1008!=by{l=l+8
ay=by
goto al
}
if bx==0{goto f
}
az=k&252
goto A
C:o=d+74
aC=0
am:Z=b+aC
cR= *_i32(a,uint32(Z+284))
aa=32768
N=16
cS=int32(uint32(cR+aa)>>(uint(N)%32))
*_u16(a,uint32(o-6))=uint16(cS)
cT= *_i32(a,uint32(Z+288))
cU=int32(uint32(cT+aa)>>(uint(N)%32))
*_u16(a,uint32(o-4))=uint16(cU)
cV= *_i32(a,uint32(Z+292))
cW=int32(uint32(cV+aa)>>(uint(N)%32))
*_u16(a,uint32(o-2))=uint16(cW)
cX= *_i32(a,uint32(Z+296))
cY=int32(uint32(cX+aa)>>(uint(N)%32))
*_u16(a,uint32(o))=uint16(cY)
bC=aC+N
if n<<2&1008!=bC{o=o+8
aC=bC
goto am
}
if bB==0{goto g
}
aD=n&252
goto D
F:q=d+102
aG=0
an:ab=b+aG
c1= *_i32(a,uint32(ab+340))
ac=32768
O=16
c2=int32(uint32(c1+ac)>>(uint(O)%32))
*_u16(a,uint32(q-6))=uint16(c2)
c3= *_i32(a,uint32(ab+344))
c4=int32(uint32(c3+ac)>>(uint(O)%32))
*_u16(a,uint32(q-4))=uint16(c4)
c5= *_i32(a,uint32(ab+348))
c6=int32(uint32(c5+ac)>>(uint(O)%32))
*_u16(a,uint32(q-2))=uint16(c6)
c7= *_i32(a,uint32(ab+352))
c8=int32(uint32(c7+ac)>>(uint(O)%32))
*_u16(a,uint32(q))=uint16(c8)
bG=aG+O
if p<<2&1008!=bG{q=q+8
aG=bG
goto an
}
if bF==0{goto h
}
aH=p&252
goto G
I:s=d+142
aK=0
ao:ad=b+aK
de= *_i32(a,uint32(ad+404))
*_u16(a,uint32(s-6))=uint16(de)
df= *_i32(a,uint32(ad+408))
*_u16(a,uint32(s-4))=uint16(df)
dg= *_i32(a,uint32(ad+412))
*_u16(a,uint32(s-2))=uint16(dg)
dh= *_i32(a,uint32(ad+416))
*_u16(a,uint32(s))=uint16(dh)
bK=aK+16
if r<<2&1008!=bK{s=s+8
aK=bK
goto ao
}
if bJ==0{goto i
}
aL=r&252
goto J
L:u=d+168
aO=0
ap:ae=b+aO
dj= *_i32(a,uint32(ae+456))
*_u16(a,uint32(u-6))=uint16(dj)
dk= *_i32(a,uint32(ae+460))
*_u16(a,uint32(u-4))=uint16(dk)
dl= *_i32(a,uint32(ae+464))
*_u16(a,uint32(u-2))=uint16(dl)
dm= *_i32(a,uint32(ae+468))
*_u16(a,uint32(u))=uint16(dm)
bO=aO+16
if t<<2&1008!=bO{u=u+8
aO=bO
goto ap
}
if bN==0{goto j
}
aP=t&252
goto M
Q:w=d+26
aV=af
aq:ag=c+aV
dt= *_i32(a,uint32(ag+188))
ah=32768
P=16
du=int32(uint32(dt+ah)>>(uint(P)%32))
*_u16(a,uint32(w-6))=uint16(du)
dv= *_i32(a,uint32(ag+192))
dw=int32(uint32(dv+ah)>>(uint(P)%32))
*_u16(a,uint32(w-4))=uint16(dw)
dx= *_i32(a,uint32(ag+196))
dy=int32(uint32(dx+ah)>>(uint(P)%32))
*_u16(a,uint32(w-2))=uint16(dy)
dz= *_i32(a,uint32(ag+200))
dA=int32(uint32(dz+ah)>>(uint(P)%32))
*_u16(a,uint32(w))=uint16(dA)
bV=aV+P
if v<<2&1008!=bV{w=w+8
aV=bV
goto aq
}
if bU==0{goto k
}
aW=v&252
goto R
T:y=d+54
aZ=0
ar:ai=c+aZ
dD= *_i32(a,uint32(ai+244))
aj=32768
Q=16
dE=int32(uint32(dD+aj)>>(uint(Q)%32))
*_u16(a,uint32(y-6))=uint16(dE)
dF= *_i32(a,uint32(ai+248))
dG=int32(uint32(dF+aj)>>(uint(Q)%32))
*_u16(a,uint32(y-4))=uint16(dG)
dH= *_i32(a,uint32(ai+252))
dI=int32(uint32(dH+aj)>>(uint(Q)%32))
*_u16(a,uint32(y-2))=uint16(dI)
dJ= *_i32(a,uint32(ai+256))
dK=int32(uint32(dJ+aj)>>(uint(Q)%32))
*_u16(a,uint32(y))=uint16(dK)
bZ=aZ+Q
if x<<2&1008!=bZ{y=y+8
aZ=bZ
goto ar
}
if bY==0{goto l
}
a0=x&252
goto U
W:A=d+74
a3=0
as:ak=c+a3
dN= *_i32(a,uint32(ak+284))
al=32768
R=16
dO=int32(uint32(dN+al)>>(uint(R)%32))
*_u16(a,uint32(A-6))=uint16(dO)
dP= *_i32(a,uint32(ak+288))
dQ=int32(uint32(dP+al)>>(uint(R)%32))
*_u16(a,uint32(A-4))=uint16(dQ)
dR= *_i32(a,uint32(ak+292))
dS=int32(uint32(dR+al)>>(uint(R)%32))
*_u16(a,uint32(A-2))=uint16(dS)
dT= *_i32(a,uint32(ak+296))
dU=int32(uint32(dT+al)>>(uint(R)%32))
*_u16(a,uint32(A))=uint16(dU)
b3=a3+R
if z<<2&1008!=b3{A=A+8
a3=b3
goto as
}
if b2==0{goto m
}
a4=z&252
goto X
Z:C=d+102
a7=0
at:am=c+a7
dX= *_i32(a,uint32(am+340))
an=32768
S=16
dY=int32(uint32(dX+an)>>(uint(S)%32))
*_u16(a,uint32(C-6))=uint16(dY)
dZ= *_i32(a,uint32(am+344))
d0=int32(uint32(dZ+an)>>(uint(S)%32))
*_u16(a,uint32(C-4))=uint16(d0)
d1= *_i32(a,uint32(am+348))
d2=int32(uint32(d1+an)>>(uint(S)%32))
*_u16(a,uint32(C-2))=uint16(d2)
d3= *_i32(a,uint32(am+352))
d4=int32(uint32(d3+an)>>(uint(S)%32))
*_u16(a,uint32(C))=uint16(d4)
b7=a7+S
if B<<2&1008!=b7{C=C+8
a7=b7
goto at
}
if b6==0{goto n
}
a8=B&252
goto aa
ac:E=d+142
bb=0
au:ao=c+bb
ea= *_i32(a,uint32(ao+404))
*_u16(a,uint32(E-6))=uint16(ea)
eb= *_i32(a,uint32(ao+408))
*_u16(a,uint32(E-4))=uint16(eb)
ec= *_i32(a,uint32(ao+412))
*_u16(a,uint32(E-2))=uint16(ec)
ed= *_i32(a,uint32(ao+416))
*_u16(a,uint32(E))=uint16(ed)
cb=bb+16
if D<<2&1008!=cb{E=E+8
bb=cb
goto au
}
if ca==0{goto o
}
bc=D&252
goto ad
af:G=d+168
bf=0
av:ap=c+bf
ef= *_i32(a,uint32(ap+456))
*_u16(a,uint32(G-6))=uint16(ef)
eg= *_i32(a,uint32(ap+460))
*_u16(a,uint32(G-4))=uint16(eg)
eh= *_i32(a,uint32(ap+464))
*_u16(a,uint32(G-2))=uint16(eh)
ei= *_i32(a,uint32(ap+468))
*_u16(a,uint32(G))=uint16(ei)
cf=bf+16
if F<<2&1008!=cf{G=G+8
bf=cf
goto av
}
if ce==0{goto p
}
bg=F&252
goto ag
ai:bj= *_i32(a,uint32(T)+2020)
if bj!=0{goto aw
}
q:er= *_i32(a,uint32(g))
Fn30730(m,h,er)
a=m.M
es=m.ExcPending
if es!=0{goto a
}
*_i32(a,uint32(g))=0
goto aj
aw:cl=bj
aq=g+bj<<2
ax:ep= *_i32(a,uint32(aq))
Fn30730(m,h,ep)
a=m.M
eq=m.ExcPending
if eq!=0{goto a
}
*_i32(a,uint32(aq))=0
cm=cl-1
if cm!=0{cl=cm
aq=aq-4
goto ax
}
goto q
goto q
}
func Fn31300(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,i,y,z,o,f,R,c,A,d,j,B,S,T,C,k int32
var U,V,p,D,E,W,X,Y,F,g,Z,q,r,s,G,t int32
var H,l,aa,u,v,n,I,w,J,K,L,N,x,O,b,P int32
var Q,h int32
_=aa
e=0
i= *_i32(a,uint32(l0)+864)
if i==e{h=e
goto b
}
y= *_i32(a,uint32(l0)+872)
if y==0{h=e
goto b
}
z= *_i32(a,uint32(l0)+868)
if uint32(z)<10{h=e
goto b
}
o=z+i
f=l1<<16|l2
R= *_i32(a,uint32(l0)+876)
c=i+4
A=i+10
d=e
j=1
B=y
d:S=int32(*_u8(a,uint32(c)+3))
T=int32(*_u8(a,uint32(c)+2))
C=S+(c+T<<8)
if uint32(o)<uint32(C){goto e
}
k=C
f:if j&R==0{b=d
goto a
}
U=int32(*_u8(a,uint32(c)+4))
if U!=0{b=d
goto a
}
V=int32(*_u8(a,uint32(c)+5))
p=c+14
D=k-p
E=6
W=base.I32_div_s(D,E)
X=int32(*_u8(a,uint32(c)+7))
Y=int32(*_u8(a,uint32(A)))
F=X|Y<<8
if D<F*E{goto g
}
g=F
h:Z= *_i32(a,uint32(l0)+880)
if Z&j!=0{goto i
}
if g==0{b=d
goto a
}
n=p
I=g
j:w= *_i32(a,uint32(n))
J=8
if f==int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(J)%32))^base.I32_rotr(w,J){goto k
}
K=I-1
if K!=0{n=n+6
I=K
goto j
}
b=d
a:P=B-1
if P==0{h=b
goto b
}
Q=k+6
if uint32(Q)<=uint32(o){c=k
A=Q
d=b
j=j<<1
B=P
goto d
}
h=b
b:return h
e:k=o
goto f
g:g=W
goto h
c:N=int32(*_u16(a,uint32(L)+4))
x=8
if V&x!=0{goto l
}
O=d
m:b=base.I32_extend16_s(N<<(uint(x)%32)|int32(uint32(N)>>(uint(x)%32)))+O
goto a
i:if g==0{b=d
goto a
}
q=g
r=0
n:s=int32(uint32(q+r)>>1)
G=p+s*6
t= *_i32(a,uint32(G))
H=8
l=int32(uint32((t^base.I32_rotr(t,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(t,H)
if l==f{L=G
goto c
}
aa=base.B2i32(uint32(l)<uint32(f))
if uint32(l)<uint32(f){goto o
}
u=r
p:if uint32(l)<uint32(f){goto q
}
v=s
r:if uint32(u)<uint32(v){q=v
r=u
goto n
}
b=d
goto a
o:u=s+1
goto p
q:v=q
goto r
k:L=n
goto c
l:O=0
goto m
}
func Fn31476(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,D,E,b,k,l,g,F,n,o,G,p,q,H,r,I int32
var s,t,J,K,u,v,L,N,O,c,P,w,d,Q,x,y int32
var R,e int32
var h,z,A,i,f,j,B,S int64
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
b=E-48
m.G0=b
h= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=h
z= *_i64(a,uint32(l1)+8)
k=base.I32_wrap_i64(z)
l=k+base.I32_wrap_i64(h)
g=2
F=base.I32_div_s(l,g)
*_i32(a,uint32(b)+8)=F
A= *_i64(a,uint32(l1)+16)
n=base.I32_wrap_i64(A)
*_i32(a,uint32(b)+32)=n
o=n+k
G=base.I32_div_s(o,g)
*_i32(a,uint32(b)+24)=G
i=32
p=base.I32_wrap_i64(int64(uint64(z)>>(uint(i)%64)))
q=p+base.I32_wrap_i64(int64(uint64(h)>>(uint(i)%64)))
H=base.I32_div_s(q,g)
*_i32(a,uint32(b)+12)=H
r=4
I=base.I32_div_s(o+l,r)
*_i32(a,uint32(b)+16)=I
s=base.I32_wrap_i64(int64(uint64(A)>>(uint(i)%64)))
*_i32(a,uint32(b)+36)=s
t=s+p
J=base.I32_div_s(t,g)
*_i32(a,uint32(b)+28)=J
K=base.I32_div_s(t+q,r)
*_i32(a,uint32(b)+20)=K
if 3<=uint32(l2){goto d
}
*_i32(a,uint32(b)+44)=0
c=Fn30775(m,l0,40,b+44)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
w= *_i32(a,uint32(b)+44)
if w!=0{e=w
goto a
}
f=0
*_i64(a,uint32(c)+32)=f
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
*_i32(a,uint32(b)+44)=0
d=Fn30775(m,l0,40,b+44)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
x= *_i32(a,uint32(b)+44)
if x!=0{e=x
goto a
}
j=0
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
y=1
*_i32(a,uint32(c)+32)=y
B= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=B
*_i64(a,uint32(c))=h
*_i64(a,uint32(d))=B
S= *_i64(a,uint32(b)+32)
*_i64(a,uint32(d)+8)=S
*_i32(a,uint32(c)+36)=d
R= *_i32(a,uint32(l3))
*_i32(a,uint32(d)+36)=R
*_i32(a,uint32(d)+32)=y
*_i32(a,uint32(l3))=c
e=0
a:m.G0=b+48
return e
c:base.Wasm_trap_unreachable()
for{}
d:u=int32(uint32(l2)>>1)
v=Fn31476(m,l0,b,u,l3)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if v!=0{e=v
goto a
}
N=Fn31476(m,l0,b+16,u,l3)
a=m.M
O=m.ExcPending
if O==0{e=N
goto a
}
b:return 0
}
func Fn31890(m*base.Module,l0 int32)int32{a:=m.M
var b,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=b,d,f,h,j,l,o,q,s,u,w,y,A,C,E,G
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=I,K,N,P,R,T,V,X,Z,ab,ad,af,ah,aj,al,an
_,_,_,_,_,_,_=ap,ar,at,av,ax,az,aB
*_i32(a,uint32(l0))=25837984
b=Fn35521(m,l0+2360)
a=m.M
c=m.ExcPending
if c!=0{goto a
}
d=Fn35521(m,l0+2296)
a=m.M
e=m.ExcPending
if e!=0{goto a
}
f=Fn35521(m,l0+2232)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn35521(m,l0+2168)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn35521(m,l0+2104)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l=Fn35521(m,l0+2040)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o=Fn34397(m,l0+2000)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q=Fn34397(m,l0+1964)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s=Fn34397(m,l0+1928)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u=Fn35521(m,l0+1860)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w=Fn35521(m,l0+1796)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y=Fn35521(m,l0+1732)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=Fn35521(m,l0+1668)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C=Fn35521(m,l0+1604)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E=Fn35521(m,l0+1540)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G=Fn35521(m,l0+1476)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=Fn35521(m,l0+1412)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=Fn35521(m,l0+1348)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=Fn35521(m,l0+1284)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=Fn35521(m,l0+1220)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R=Fn35521(m,l0+1156)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=Fn35521(m,l0+1092)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn35521(m,l0+1028)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn35521(m,l0+964)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn35521(m,l0+900)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,l0+836)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn35521(m,l0+772)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=Fn35521(m,l0+708)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn35521(m,l0+644)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=Fn35521(m,l0+580)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35521(m,l0+516)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn35521(m,l0+452)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn35521(m,l0+388)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn35521(m,l0+324)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=Fn35521(m,l0+260)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=Fn35521(m,l0+196)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=Fn35521(m,l0+132)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,l0+68)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn35521(m,l0+4)
a=m.M
aC=m.ExcPending
if aC==0{return l0
}
a:return 0
}
func Fn31937(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var w,x,y,b,z,e,f,A,i,j,k,l,n,o,p,c int32
var B,q,C,r,D,E,F,G,H,d,I,J,s,g,t,K int32
var L,N,h,O,P,Q,R,u,S,v,T,U,V,W,X,Y int32
var Z,aa int32
_,_,_=V,X,Z
w=m.G0
x=m.G4
if w-x<65536{goto e
}
y=m.G0
b=y-224
m.G0=b
z= *_i32(a,uint32(l0)+112)
if z==0{goto c
}
e=int32(*_i16(a,uint32(l1)+4))
f= *_i32(a,uint32(l3)+4)
if f<0{goto f
}
i= *_i32(a,uint32(l1)+8)
j=e>>5
if e<0{goto g
}
k=j
h:if f<k{goto i
}
l=j
n=i
j:if e<0{goto k
}
o=l
l:if f!=o{goto c
}
*_i32(a,uint32(l3)+8)=f
c:m.G0=b+224
return
e:base.Wasm_trap_unreachable()
for{}
i: *_i32(a,uint32(b)+220)=0
*_i32(a,uint32(b)+216)=25895776
p=b+220
c=Fn32853(m,b+8)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q= *_i32(a,uint32(l3)+4)
C= *_i32(a,uint32(l0)+112)
r= *_i32(a,uint32(C)+992)
if r!=0{h=r
goto d
}
D= *_i32(a,uint32(l0)+112)
E= *_i32(a,uint32(l0))
F= *_i32(a,uint32(E)+156)
G=m.T0[F].(func(*base.Module,int32)int32)(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=Fn32846(m,D+8,G,0,p)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+220)
if 0<J{goto b
}
if d==0{goto m
}
s= *_i32(a,uint32(l0)+112)
g= *_i32(a,uint32(s)+992)
if g!=0{goto n
}
t=d
o: *_i32(a,uint32(s)+992)=t
if g==0{goto p
}
K= *_i32(a,uint32(d))
L= *_i32(a,uint32(K)+4)
m.T0[L].(func(*base.Module,int32))(m,d)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
h=g
d:O= *_i32(a,uint32(b)+220)
if 0<O{goto b
}
Fn32850(m,h,l1,q,c,p)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+220)
if 0<Q{goto b
}
R= *_i32(a,uint32(c)+68)
u=0
S= *_i32(a,uint32(c)+64)
v= *_i32(a,uint32(c)+64)
if base.B2i32(R&256==u)&base.B2i32(u<S)!=0{goto q
}
*_i32(a,uint32(l3)+8)=v+q
b:V=Fn35521(m,c+136)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X=Fn35521(m,c+72)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=Fn32393(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
f:A= *_i32(a,uint32(l1)+8)
l=e>>5
n=A
goto j
g:k=i
goto h
k:o=n
goto l
a:return
m: *_i32(a,uint32(b)+220)=7
goto b
n:t=g
goto o
p:h=d
goto d
q: *_i32(a,uint32(l3)+4)=v
T= *_i32(a,uint32(h)+4)
Fn32857(m,c,l2,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
goto b
}
func Fn32107(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var b,p,f,q,g,r,s,t,u,k,v,w,c,h,x,y int32
var z,A,l,B,C,D,d,i,E,F,G,H,n,I,J,K int32
var e,j,L,N,O,P,o,Q,R,S,T,U int32
b= *_i32(a,uint32(l0)+12)
if b==0{goto b
}
if l3<=l2{goto b
}
p= *_i32(a,uint32(l0)+16)
if 0<p{goto b
}
f=l0+16
q= *_i32(a,uint32(l0)+20)
g= *_i32(a,uint32(b)+4)
if-1<=g{goto d
}
e:s=Fn35902(m,b,g+1,f)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s==0{goto f
}
u= *_i32(a,uint32(b)+4)
k=u
g:v= *_i32(a,uint32(b)+16)
*_i32(a,uint32(v+k<<2))=q
w= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=w+1
f:c= *_i32(a,uint32(l0)+12)
h= *_i32(a,uint32(c)+4)
if-1<=h{goto h
}
i:y=Fn35902(m,c,h+1,f)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto j
}
A= *_i32(a,uint32(c)+4)
l=A
k:B= *_i32(a,uint32(c)+16)
*_i32(a,uint32(B+l<<2))=l1
C= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=C+1
j:D= *_i32(a,uint32(l0)+4)
d= *_i32(a,uint32(l0)+12)
i= *_i32(a,uint32(d)+4)
if-1<=i{goto l
}
m:F=Fn35902(m,d,i+1,f)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto n
}
H= *_i32(a,uint32(d)+4)
n=H
o:I= *_i32(a,uint32(d)+16)
*_i32(a,uint32(I+n<<2))=l2+D
J= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=J+1
n:K= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(e)+4)
if-1<=j{goto p
}
c:N=Fn35902(m,e,j+1,f)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto q
}
P= *_i32(a,uint32(e)+4)
o=P
r:Q= *_i32(a,uint32(e)+16)
*_i32(a,uint32(Q+o<<2))=K+l3
R= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=R+1
q:S= *_i32(a,uint32(f))
if S<=0{goto b
}
T= *_i32(a,uint32(l0)+12)
Fn35898(m,T,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:return
d:r= *_i32(a,uint32(b)+8)
if g<r{k=g
goto g
}
goto e
a:return
h:x= *_i32(a,uint32(c)+8)
if h<x{l=h
goto k
}
goto i
l:E= *_i32(a,uint32(d)+8)
if i<E{n=i
goto o
}
goto m
p:L= *_i32(a,uint32(e)+8)
if j<L{o=j
goto r
}
goto c
goto c
}
func Fn32332(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,L,N,O,f,P,w,Q,R,g,S,T,j,h,x,y int32
var z,k,l,A,n,B,o,U,p,q,V,d,W,C,r,i int32
var D,E,s,F,G,H,t,I,u,v,X,Y,J,Z,aa,ab int32
var ac,ad,ae,b,af,ag,ah,K,ai,aj,ak,al,am,an,ao,e int32
_,_=X,ab
c=0
L=m.G0
N=m.G4
if L-N<65536{goto g
}
O=m.G0
f=O+ -64
m.G0=f
P= *_i32(a,uint32(l1))
if 0<P{e=c
goto b
}
w=Fn34278(m,24)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if w==0{goto h
}
g=Fn35870(m,w,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *_i32(a,uint32(l1))
if 0<T{goto c
}
*_i32(a,uint32(g)+16)=20621
j=l0+120
h=c
i:x= *_i32(a,uint32(l0)+188)
if h!=0{goto j
}
k=0
k:l=x+k<<4+24
A=k
l:n=l+16
B=1
o=A+B
U= *_i32(a,uint32(l-8))
switch U-B{case 0:goto d
default:l=n
A=o
goto l
case 4:goto m
}
g:base.Wasm_trap_unreachable()
for{}
b:m.G0=f- -64
return e
a:return 0
h:R= *_i32(a,uint32(l1))
if 0<R{e=c
goto b
}
*_i32(a,uint32(l1))=7
e=c
goto b
c:am= *_i32(a,uint32(g))
an= *_i32(a,uint32(am)+4)
m.T0[an].(func(*base.Module,int32))(m,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
e=c
goto b
n:b=Fn34278(m,116)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if b==0{goto o
}
*_i32(a,uint32(b)+104)=32
ah=2
*_u16(a,uint32(b)+8)=uint16(ah)
*_i32(a,uint32(b)+100)=b+68
*_i32(a,uint32(b)+4)=26254004
*_i32(a,uint32(b))=26274720
*_i32(a,uint32(b)+112)=g
K=0
*_i32(a,uint32(b)+108)=K
*_i32(a,uint32(b))=25852604
ai= *_i32(a,uint32(l1))
if ai<=K{goto p
}
aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(aj)+4)
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=c
goto b
j:y= *_i32(a,uint32(x+h<<4)+12)
if h<y{goto q
}
z=h
r:k=z
goto k
q:z=y
goto r
d:goto n
m:if o-1< -1{goto d
}
p= *_i32(a,uint32(n-4))
q=int32(*_u16(a,uint32(n)))
V=m.G0
d=V-16
m.G0=d
W= *_i32(a,uint32(j)+8)
C=int32(*_u16(a,uint32(j)+4))
r=base.I32_extend16_s(C)
if r<0{goto s
}
i=r>>5
t:if p<i{goto u
}
D=i
v:E=0
if E<=p{goto w
}
s=E
x:if C&17==0{goto y
}
z:u= -2
v=l0+126
e: *_i32(a,uint32(d)+12)=v+s<<1
X=Fn35510(m,f,0,d+12,u)
a=m.M
Y= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+8)=Y
m.G0=d+16
J=Fn35520(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if J!=0{goto f
}
aa= *_i32(a,uint32(l1))
if 0<aa{goto f
}
*_i32(a,uint32(l1))=7
f:ab=Fn35521(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn35879(m,g,J,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1))
if ae<=0{h=o
goto i
}
goto c
s:i=W
goto t
u:D=p
goto v
w:s=D
goto x
y:F=i-s
if q<F{goto A
}
G=F
B:H=0
if H<=q{goto C
}
t=H
D:if r&2!=0{goto E
}
I= *_i32(a,uint32(j)+16)
if I!=0{u=t
v=I
goto e
}
goto z
A:G=q
goto B
C:t=G
goto D
E:u=t
v=l0+126
goto e
o:ag= *_i32(a,uint32(l1))
if 0<ag{goto c
}
*_i32(a,uint32(l1))=7
goto c
p:e=b
goto b
}
func Fn32650(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var D,E,b,r,F,u,G,H,I,v,e,k,J,K,L,N int32
var O,h,l,w,P,Q,R,S,c,s,T,x,U,V,W,y int32
var f,n,X,Y,Z,aa,ab,i,o,z,ac,ad,d,t,ae,A int32
var af,ag,ah,B,g,p,ai,aj,ak,al,am,j,q,C,an,ao int32
var ap int32
_,_,_=H,V,ag
D= *_i32(a,uint32(l1)+36)
switch D{case 0:goto k
case 1:goto l
default:case 3:goto m
case 4:goto n
case 5:goto o
case 6:goto p
}
Fn32543(m,l0,l1+40,l2)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
return
p:ao=2
*_u16(a,uint32(l0)+4)=uint16(ao)
*_i32(a,uint32(l0))=26254004
return
o:ad=m.G0
d=ad-16
m.G0=d
*_i32(a,uint32(d)+12)=0
t=l1+56
ae= *_i32(a,uint32(l1+40)+24)
A=Fn35199(m,t,ae,4,d+12,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if A==t{goto q
}
*_i32(a,uint32(d)+8)=A
B=8
g= *_i32(a,uint32(d)+12)
*_u16(a,uint32(l0)+4)=uint16(B)
*_i32(a,uint32(l0))=26254004
p= *_i32(a,uint32(d+B))
if p==0{goto r
}
if g< -1{goto b
}
if 0&base.B2i32(g== -1)!=0{goto b
}
if g== -1{goto s
}
aj=int32(*_u16(a,uint32(p+g<<1)))
if aj!=0{goto b
}
j=g
q=8
e:if j<=1023{goto t
}
*_i32(a,uint32(l0)+8)=j
C=q| -32
u: *_i32(a,uint32(l0)+16)=p
*_u16(a,uint32(l0)+4)=uint16(C)
*_i32(a,uint32(l0)+12)=j+1
f:an= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+4)=an
v:m.G0=d+16
return
n:S=m.G0
c=S-16
m.G0=c
*_i32(a,uint32(c)+12)=0
s=l1+56
T= *_i32(a,uint32(l1+40)+24)
x=Fn35199(m,s,T,3,c+12,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if x==s{goto w
}
*_i32(a,uint32(c)+8)=x
y=8
f= *_i32(a,uint32(c)+12)
*_u16(a,uint32(l0)+4)=uint16(y)
*_i32(a,uint32(l0))=26254004
n= *_i32(a,uint32(c+y))
if n==0{goto x
}
if f< -1{goto c
}
if 0&base.B2i32(f== -1)!=0{goto c
}
if f== -1{goto y
}
Y=int32(*_u16(a,uint32(n+f<<1)))
if Y!=0{goto c
}
i=f
o=8
g:if i<=1023{goto z
}
*_i32(a,uint32(l0)+8)=i
z=o| -32
A: *_i32(a,uint32(l0)+16)=n
*_u16(a,uint32(l0)+4)=uint16(z)
*_i32(a,uint32(l0)+12)=i+1
h:ac= *_i32(a,uint32(c)+8)
*_i32(a,uint32(c)+4)=ac
B:m.G0=c+16
return
m:Fn32544(m,l0,l1+40)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
l:Fn32543(m,l0,l1+40,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
k:E=m.G0
b=E-16
m.G0=b
*_i32(a,uint32(b)+12)=0
r=l1+56
F= *_i32(a,uint32(l1+40)+24)
u=Fn35199(m,r,F,2,b+12,l2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if u==r{goto C
}
*_i32(a,uint32(b)+8)=u
v=8
e= *_i32(a,uint32(b)+12)
*_u16(a,uint32(l0)+4)=uint16(v)
*_i32(a,uint32(l0))=26254004
k= *_i32(a,uint32(b+v))
if k==0{goto D
}
if e< -1{goto d
}
if 0&base.B2i32(e== -1)!=0{goto d
}
if e== -1{goto E
}
K=int32(*_u16(a,uint32(k+e<<1)))
if K!=0{goto d
}
h=e
l=8
i:if h<=1023{goto F
}
*_i32(a,uint32(l0)+8)=h
w=l| -32
G: *_i32(a,uint32(l0)+16)=k
*_u16(a,uint32(l0)+4)=uint16(w)
*_i32(a,uint32(l0)+12)=h+1
j:P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=P
H:m.G0=b+16
return
a:return
C:H=Fn35508(m,l0,r,3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto H
D:J=2
*_u16(a,uint32(l0)+4)=uint16(J)
goto j
E:if e!= -1{h=e
l=8
goto i
}
N=Fn35766(m,k)
a=m.M
O=int32(*_u16(a,uint32(l0)+4))
h=N
l=O
goto i
d:L=1
*_u16(a,uint32(l0)+4)=uint16(L)
*_i64(a,uint32(l0)+12)=0
goto j
F:w=l&31|h<<5
goto G
w:V=Fn35508(m,l0,s,3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto B
x:X=2
*_u16(a,uint32(l0)+4)=uint16(X)
goto h
y:if f!= -1{i=f
o=8
goto g
}
aa=Fn35766(m,n)
a=m.M
ab=int32(*_u16(a,uint32(l0)+4))
i=aa
o=ab
goto g
c:Z=1
*_u16(a,uint32(l0)+4)=uint16(Z)
*_i64(a,uint32(l0)+12)=0
goto h
z:z=o&31|i<<5
goto A
q:ag=Fn35508(m,l0,t,3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto v
r:ai=2
*_u16(a,uint32(l0)+4)=uint16(ai)
goto f
s:if g!= -1{j=g
q=8
goto e
}
al=Fn35766(m,p)
a=m.M
am=int32(*_u16(a,uint32(l0)+4))
j=al
q=am
goto e
b:ak=1
*_u16(a,uint32(l0)+4)=uint16(ak)
*_i64(a,uint32(l0)+12)=0
goto f
t:C=q&31|j<<5
goto u
}
func Fn32810(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var w,x,y,g,b,z,l,n,o,A,p,q,r,B,C,D int32
var E,s,F,G,H,I,J,d,f,h,K,L,N,O,P,i int32
var Q,R,S,t,T,u,v,e,U,V,W,X,j,Y,c,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai,k,aj,ak,al,am,an,ao int32
var ap,aq,ar,as int64
_,_,_,_,_,_=ad,af,ah,aj,al,an
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
g=y-208
m.G0=g
b=Fn32395(m,g,l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
ap= *_i64(a,uint32(l2)+64)
*_i64(a,uint32(b)+64)=ap
l=72
n=l2+l
o=Fn35514(m,b+l,n)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
p=136
q=l2+p
r=Fn35514(m,b+p,q)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
aq= *_i64(a,uint32(l2)+200)
*_i64(a,uint32(b)+200)=aq
C= *_i32(a,uint32(l1)+4)
D= *_i32(a,uint32(l0))
E= *_i32(a,uint32(D)+28)
s=m.T0[E].(func(*base.Module,int32)int32)(m,l0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(G)+32)
I=m.T0[H].(func(*base.Module,int32)int32)(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if uint32(I)<=uint32(s){k=1
goto c
}
d=s
e:f= *_i32(a,uint32(d))
h= *_i32(a,uint32(l1)+4)
K= *_i32(a,uint32(l1)+8)
if K-h!=0{goto f
}
i=1
g:Q= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(f))
S= *_i32(a,uint32(R)+8)
t=m.T0[S].(func(*base.Module,int32)int32)(m,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=base.B2i32(Q==h)
if t!=0{goto h
}
v=1
i:if v==0{c=d
goto b
}
if u==0{goto j
}
if t==0{goto k
}
c=d+4
b:Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+32)
ab=m.T0[aa].(func(*base.Module,int32)int32)(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if uint32(c)<uint32(ab){d=c
goto e
}
k=i
c:aj=Fn35521(m,r)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=Fn35521(m,o)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn32393(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
m.G0=g+208
return k
d:base.Wasm_trap_unreachable()
for{}
a:return 0
k: *_i32(a,uint32(l1)+4)=C
ad=Fn32396(m,l2,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
ar= *_i64(a,uint32(b)+64)
*_i64(a,uint32(l2)+64)=ar
af=Fn35527(m,n,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn35527(m,q,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
as= *_i64(a,uint32(b)+200)
*_i64(a,uint32(l2)+200)=as
k=i
goto c
f:L= *_i32(a,uint32(f))
N= *_i32(a,uint32(L)+12)
O=m.T0[N].(func(*base.Module,int32,int32,int32,int32)int32)(m,f,l1,l2,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
i=O
goto g
h:v=u
goto i
j:e=d+4
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+32)
W=m.T0[V].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if uint32(W)<=uint32(e){c=e
goto b
}
j= *_i32(a,uint32(l2)+64)
Y= *_i32(a,uint32(l1)+4)
if j==Y{c=e
goto b
}
if j<=h{c=e
goto b
}
*_i32(a,uint32(l1)+4)=j
c=e
goto b
}
func Fn33450(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var j,e,k,l,i,v,f,n,g,o,w,p,q,r,b,c int32
var d,s,h,t,x,y,z,u int32
_=y
if l2==0{goto d
}
*_i32(a,uint32(l1))=l3
j=1
if uint32(l3)<=uint32(j){goto e
}
e=l3
f:k=e<<6
if 67108863<uint32(l3){goto g
}
l=k|4
h:i=Fn34278(m,l)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if i==0{goto b
}
*_i32(a,uint32(i))=e
f=i+4
n=e&7
if n!=0{goto i
}
r=f
j:if 7<=uint32((e-1)&67108863){goto k
}
l: *_i32(a,uint32(l0))=f
if 0<l3{goto m
}
c:return
b: *_i32(a,uint32(l0))=0
return
d: *_i32(a,uint32(l1))=0
goto b
e:e=j
goto f
g:l= -1
goto h
a:return
i:g=f
o=n
n:w=2
*_u16(a,uint32(g+4))=uint16(w)
*_i32(a,uint32(g))=26254004
p=g- -64
q=o-1
if q!=0{g=p
o=q
goto n
}
r=p
goto j
k:b=r
o:c=2
*_u16(a,uint32(b+452))=uint16(c)
d=26254004
*_i32(a,uint32(b+448))=d
*_u16(a,uint32(b+388))=uint16(c)
*_i32(a,uint32(b+384))=d
*_u16(a,uint32(b+324))=uint16(c)
*_i32(a,uint32(b+320))=d
*_u16(a,uint32(b+260))=uint16(c)
*_i32(a,uint32(b+256))=d
*_u16(a,uint32(b+196))=uint16(c)
*_i32(a,uint32(b+192))=d
*_u16(a,uint32(b+132))=uint16(c)
*_i32(a,uint32(b+128))=d
*_u16(a,uint32(b+68))=uint16(c)
*_i32(a,uint32(b- -64))=d
*_u16(a,uint32(b+4))=uint16(c)
*_i32(a,uint32(b))=d
s=b+512
if s!=f+k{b=s
goto o
}
goto l
m:h=0
t=l3
p:x= *_i32(a,uint32(l0))
y=Fn35528(m,x+h,h+l2)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
u=t-1
if u!=0{h=h- -64
t=u
goto p
}
goto c
goto c
}
func Fn33801(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,I,J,b,K,c,L,s,t,u,v,h,N,w,i,x int32
var O,P,Q,y,R,S,e,T,j,z,U,V,W,X,Y,d int32
var Z,k,A,aa,ab,ac,ad,ae,af,ag,l,B,ah,f,n,ai int32
var aj,C,ak,al,D,E,o,am,an,F,G,p,ao,H,ap,aq int32
var ar,as,at,au,av,aw,ax,q,ay,az,r,aA,aB,aC,aD,aE int32
var aF,aG,aH int32
var aI,aJ int64
_,_,_=ae,au,ay
g=0
I= *_i32(a,uint32(l1)+120)
if I==g{goto i
}
aA= *_i32(a,uint32(l1)+124)
if aA==0{goto j
}
aD= *_i32(a,uint32(l1)+128)
if aD==0{goto k
}
aG=Fn33804(m,l1,l2)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
return aG
i:J=m.G0
b=J-112
m.G0=b
K= *_i32(a,uint32(l2))
if 0<K{r=g
goto c
}
c=l1+44
L=int32(*_u8(a,uint32(c)+4))
switch L{case 0:i=9844351
goto d
case 1:goto l
case 2:goto m
default:}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b+112
return r
h:O=Fn35678(m,8794451,x,l2)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1)+120)=O
Q= *_i32(a,uint32(l2))
if Q==2{goto n
}
e=Fn34402(m,b+20,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
j= *_i32(a,uint32(l1)+120)
z=0
if l2==z{goto o
}
U= *_i32(a,uint32(l2))
if U<=0{goto p
}
q:d=0
b:Z= *_i32(a,uint32(l2))
if 0<Z{q=g
goto e
}
k=0
A=Fn34401(m,b- -64,d,k,k,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn34405(m,l1+8,A)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn34404(m,c,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn34397(m,A)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(l1)+80))
if ag!=0{goto r
}
s:C=9844351
ak=int32(*_u8(a,uint32(e)+4))
switch ak{case 0:o=C
goto f
case 1:goto t
case 2:goto u
default:}
v:base.Wasm_trap_unreachable()
for{}
d:x=i
goto h
l:i=l1+63
goto d
m:s= *_i32(a,uint32(c)+28)
t= *_i32(a,uint32(s)+8)
if t!=0{i=t
goto d
}
u=9844351
v= *_i32(a,uint32(s)+4)
if v!=0{goto w
}
h=u
x:N=int32(*_u8(a,uint32(h)))
if N==64{goto y
}
w=h
z:x=w
goto h
w:h=v
goto x
y:w=u
goto z
a:return 0
n: *_i32(a,uint32(l2))= -127
y= *_i32(a,uint32(l1)+4)
R= *_i32(a,uint32(y)+8)
*_i32(a,uint32(y)+8)=R+1
S= *_i32(a,uint32(l1)+4)
r=S
goto c
o:d=0
goto b
p:if j==0{goto A
}
switch z{case 0:goto B
case 1:goto C
default:}
*_i32(a,uint32(l2))=1
goto q
A: *_i32(a,uint32(l2))=1
d=0
goto b
C:X= *_i32(a,uint32(j)+12)
Y= *_i32(a,uint32(X))
d=Y
goto b
B:V= *_i32(a,uint32(j)+4)
W= *_i32(a,uint32(V))
d=W
goto b
e:ay=Fn34397(m,e)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
r=q
goto c
r:l=b- -64
B=8733193
*_i32(a,uint32(l))=B
ah=Fn37997(m,B)
a=m.M
*_i32(a,uint32(l)+4)=ah
f=b+56
n=l1+80
*_i32(a,uint32(f))=n
if n==0{goto D
}
ai=Fn37997(m,n)
a=m.M
*_i32(a,uint32(f)+4)=ai
E:aI= *_i64(a,uint32(l))
*_i64(a,uint32(b)+8)=aI
aJ= *_i64(a,uint32(f))
*_i64(a,uint32(b))=aJ
Fn34422(m,c,b+8,b,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto s
D: *_i32(a,uint32(f)+4)=0
goto E
F:if base.B2i32(ao==0)==0{goto G
}
aw=Fn33802(m,l1,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
q=aw
goto e
g:ao=Fn37990(m,o,p)
a=m.M
goto F
H:p=l1+63
goto g
f:am=int32(*_u8(a,uint32(c)+4))
switch am{case 0:p=C
goto g
case 1:goto H
case 2:goto I
default:goto v
}
t:o=e+19
goto f
u:al= *_i32(a,uint32(e)+28)
D= *_i32(a,uint32(al)+4)
if D!=0{goto J
}
E=9844351
K:o=E
goto f
J:E=D
goto K
I:an= *_i32(a,uint32(c)+28)
F= *_i32(a,uint32(an)+4)
if F!=0{goto L
}
G=9844351
M:p=G
goto g
L:G=F
goto M
G:H=0
*_u8(a,uint32(b)+72)=uint8(H)
*_i32(a,uint32(b)+68)=H
*_i32(a,uint32(b)+64)=25888124
ap=Fn34402(m,b+76,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b)+56)=0
ar= *_i32(a,uint32(l1))
Fn31671(m,ar,b- -64,l1,b+56,l2)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+64)=25888124
at= *_i32(a,uint32(b)+56)
au=Fn34397(m,ap)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q=at
goto e
j:aB=Fn33802(m,l1,l2)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
return aB
k:aE=Fn33803(m,l1,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return aE
}
func Fn34254(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,x,y,b,l,c,z,A,B,C,D,E,F,n,o,p int32
var G,h,H,i,q,j,e,k,r,d,f,I,J,K,s,g int32
var L,N,t,u,O,v int32
w=m.G0
x=m.G4
if w-x<65536{goto c
}
y=m.G0
b=y-16
m.G0=b
l= *_i32(a,uint32(l0)+32)
c=l-l1
if c<=191{goto d
}
if uint32(c)<=12287{goto e
}
if uint32(c)<=917503{goto f
}
if uint32(c)<16777216{goto g
}
F=int32(uint32(c)>>24)
*_u8(a,uint32(b)+12)=uint8(F)
n=b+13
o=255
p=3
h:G=int32(uint32(c)>>16)
*_u8(a,uint32(n))=uint8(G)
*_u8(a,uint32(b)+11)=uint8(o)
h=p
i:H=int32(uint32(c)>>8)
*_u8(a,uint32(b+11+h))=uint8(H)
i=h+1
j: *_u8(a,uint32(i+(b+11)))=uint8(c)
q= *_i32(a,uint32(l0)+24)
if q==0{goto a
}
j=i+1
e=j+l
k= *_i32(a,uint32(l0)+28)
if k<e{goto k
}
t=k
u=q
l: *_i32(a,uint32(l0)+32)=e
if j==0{goto a
}
base.MemoryCopy(m,u+(t-e),b+11,j)
a:O= *_i32(a,uint32(l0)+32)
v=O
m:m.G0=b+16
return v
c:base.Wasm_trap_unreachable()
for{}
d:z= *_i32(a,uint32(l0))
A= *_i32(a,uint32(z)+60)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,c)
a=m.M
C=m.ExcPending
if C==0{v=B
goto m
}
b:return 0
e:D=int32(uint32(c)>>8)|192
*_u8(a,uint32(b)+11)=uint8(D)
i=1
goto j
f:E=int32(uint32(c)>>16)|240
*_u8(a,uint32(b)+11)=uint8(E)
h=1
goto i
g:n=b+12
o=254
p=2
goto h
k:r=k
n:d=r<<1
if d<=e{r=d
goto n
}
f=Fn34278(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if f==0{goto o
}
s= *_i32(a,uint32(l0)+24)
g= *_i32(a,uint32(l0)+32)
if g!=0{goto p
}
q:Fn34280(m,s)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
*_i32(a,uint32(l0)+28)=d
*_i32(a,uint32(l0)+24)=f
t=d
u=f
goto l
o:J= *_i32(a,uint32(l0)+24)
Fn34280(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i64(a,uint32(l0)+24)=0
goto a
p:L= *_i32(a,uint32(l0)+28)
base.MemoryCopy(m,f+(d-g),s+(L-g),g)
goto q
}
func Fn34467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var d,e,b,f,h,i,j,u,k,l,v,n,w,c,o,x int32
var p,y,z,A,B,C,D,E,F,G,H,I,J,g,K,L int32
var N,O,P int32
var q,r,s,t int64
_,_,_=A,F,I
d=0
q=0
e=m.G0
b=e+ -64
m.G0=b
*_i64(a,uint32(l0)+8)=q
*_i64(a,uint32(l0))=q
f= *_i32(a,uint32(l3))
h=int32(*_i8(a,uint32(f)))
if uint32((h-48)&255)<=9{goto d
}
l=h-65
if 25<uint32(l){c=d
goto a
}
v=int32(*_i8(a,uint32(f)+1))
n=v-65
if 25<uint32(n){c=d
goto a
}
w=int32(*_u8(a,uint32(f)+2))
if w!=0{c=d
goto a
}
c=l*26+n+1001
a:o=0
*_i32(a,uint32(l0)+24)=o
*_i32(a,uint32(l0)+20)=l4
*_i32(a,uint32(l0)+16)=c
x= *_i32(a,uint32(l5))
if o<x{goto c
}
p=0
*_i32(a,uint32(b)+60)=p
*_i32(a,uint32(b)+12)=40
*_u16(a,uint32(b)+16)=uint16(p)
*_i32(a,uint32(b)+8)=e+ -47
r= *_i64(a,uint32(l1))
y=Fn34270(m,e+-56,base.I32_wrap_i64(r),base.I32_wrap_i64(int64(uint64(r)>>32)),l5)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
A=Fn34273(m,y,0,l5)
a=m.M
B=m.ExcPending
if B!=0{goto b
}
C= *_i32(a,uint32(b)+60)
s= *_i64(a,uint32(l2))
D=Fn34270(m,e+-56,base.I32_wrap_i64(s),base.I32_wrap_i64(int64(uint64(s)>>32)),l5)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
F=Fn34273(m,D,0,l5)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(b)+60)
t= *_i64(a,uint32(l3))
I=Fn34270(m,e+-56,base.I32_wrap_i64(t),base.I32_wrap_i64(int64(uint64(t)>>32)),l5)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
g=Fn34266(m,e+-56,l5)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i32(a,uint32(l0)+12)=g
L= *_i32(a,uint32(l5))
if L<=0{goto e
}
f:N=int32(*_u8(a,uint32(b)+16))
if N==0{goto c
}
O= *_i32(a,uint32(b)+8)
Fn34280(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
c:m.G0=b- -64
return
d:i=int32(*_i8(a,uint32(f)+1))
if uint32((i-58)&255)<246{c=d
goto a
}
j=int32(*_i8(a,uint32(f)+2))
if uint32((j-58)&255)<246{c=d
goto a
}
u=int32(*_u8(a,uint32(f)+3))
if u!=0{c=d
goto a
}
k=10
c=(h*k+i)*k+j-5327
goto a
b:return
e: *_i32(a,uint32(l0))=g
*_i32(a,uint32(l0)+8)=g+H
*_i32(a,uint32(l0)+4)=g+C
goto f
}
func Fn34516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,b,K,L,r,s,N,O,P,e,l,Q,R,g,S,t int32
var T,u,v,n,w,x,U,o,y,z,V,A,W,B,X,h int32
var i,Y,c,C,Z,j,aa,D,E,ab,ac,F,G,p,ad,H int32
var I,J,q,ae,d,f int32
k=1
b= *_i32(a,uint32(l0)+4)
K=int32(*_u16(a,uint32(b)+4))
if l1<K{d=k
goto a
}
if uint32(l1)<=65535{goto e
}
e= *_i32(a,uint32(b)+32)
l= *_i32(a,uint32(e)+4)
if uint32(l1)<=1114111{goto f
}
X= *_i32(a,uint32(e)+12)
h=X-1
i=l
c:Y=int32(*_u16(a,uint32(i+h<<1)))
c=Y
g:C=c&65535
Z=int32(*_u16(a,uint32(b)+10))
if uint32(C)<=uint32(Z){f=1
goto b
}
j=1
aa=int32(*_u16(a,uint32(b)+12))
if C==aa|j{d=j
goto a
}
D=c&65535
E=int32(*_u16(a,uint32(b)+22))
if uint32(D)<uint32(E){goto h
}
ac=int32(*_u16(a,uint32(b)+30))
if uint32(ac)<=uint32(D){goto i
}
G=int32(*_u16(a,uint32(b)+26))
if uint32(G)<=uint32(c&65535){p=G
goto d
}
f=base.B2i32(uint32(c&6)<3)
b:return f
a:f=d
goto b
e:L= *_i32(a,uint32(b)+40)
r=int32(*_u8(a,uint32(L+int32(uint32(l1)>>8))))
if r==0{d=k
goto a
}
if int32(1)<<(uint(int32(uint32(l1)>>5)&7)%32)&r==0{d=k
goto a
}
if l1&64512==55296{c=1
goto g
}
s= *_i32(a,uint32(b)+32)
N= *_i32(a,uint32(s))
O=int32(*_u16(a,uint32(N+int32(uint32(l1)>>5)&134217726)))
P= *_i32(a,uint32(s)+4)
h=O+l1&63
i=P
goto c
f:Q= *_i32(a,uint32(e)+16)
if Q<=l1{goto j
}
g= *_i32(a,uint32(e))
S=int32(*_u8(a,uint32(e)+22))
if S!=0{goto k
}
t=2040
l:T=int32(*_u16(a,uint32(g+l1>>14<<1+t)))
u=int32(*_i16(a,uint32(g+int32(uint32(l1)>>8)&62+T<<1)))
v=u&65535
n=int32(uint32(l1)>>4)
w=n&31
if 0<=u{goto m
}
o=1
y=2
z=g+v&32767<<(uint(o)%32)+n&24<<(uint(o)%32)+int32(uint32(w)>>(uint(y)%32))&6
V=int32(*_u16(a,uint32(z)))
A=n&7<<(uint(o)%32)
W=int32(*_u16(a,uint32(z+A)+2))
B=V<<(uint(A+y)%32)&196608|W
n:h=B+l1&15
i=l
goto c
j:R= *_i32(a,uint32(e)+12)
h=R-2
i=l
goto c
k:t=128
goto l
m:x=1
U=int32(*_u16(a,uint32(g+w<<(uint(x)%32)+v<<(uint(x)%32))))
B=U
goto n
d:ad= *_i32(a,uint32(b)+36)
H=65535
if uint32(c&H)<uint32(p&H){goto o
}
I=c+E-p
p:J=ad+I&65534
q=int32(*_u16(a,uint32(J)))
if 511<uint32(q){f=0
goto b
}
if uint32(q)<256{d=j
goto a
}
if q&128==0{d=j
goto a
}
ae=int32(*_u16(a,uint32(J-2)))
d=base.B2i32(uint32(ae)<256)
goto a
h:ab=int32(*_u16(a,uint32(b)+26))
p=ab
goto d
i:F=c&65535
f=base.B2i32(uint32(F)<64513)|base.B2i32(F==65024)
goto b
o:I=c
goto p
}
func Fn34549(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var C,c,aa,ab,d,ac,D,E,e,l,ad,F,g,ae,h,n int32
var af,t,u,G,o,H,ag,v,I,J,ah,ai,w,x,K,p int32
var aj,L,ak,al,N,i,am,O,P,y,an,ao,Q,ap,z,q int32
var aq,A,j,ar,R,S,b,T,as,f,at,au,av,aw,ax,ay int32
var az,r,U,V,W,s,X,aA,B,k,aB,Y,aC,Z int32
C=l1
c=l2
aa= *_i32(a,uint32(l0)+20)
if aa==0{goto i
}
j:i= *_i32(a,uint32(l0)+16)
if c!=0{goto k
}
l: *_u16(a,uint32(i))=uint16(C)
*_u8(a,uint32(l0)+24)=uint8(c)
O=2
P=i+O
*_i32(a,uint32(l0)+16)=P
if uint32(c)<uint32(O){Y=P
goto e
}
f:aC= *_i32(a,uint32(l0)+20)
Z=1
*_i32(a,uint32(l0)+20)=aC-Z
return Z
i:ab= *_i32(a,uint32(l0)+12)
d= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0)+16)
D= *_i32(a,uint32(l0)+8)
E=ac-D
e=E>>1
if e< -1{goto g
}
l=int32(*_u16(a,uint32(d)+4))
if l&16==0{goto g
}
ad= *_i32(a,uint32(d)+12)
F=l&2
if F!=0{goto m
}
g=ad
n:if e== -1{goto o
}
if e<g{goto p
}
G=g
q:o=G
r:if o<=1023{goto s
}
*_i32(a,uint32(d)+8)=o
H=l| -32
t:ag=H&65519
*_u16(a,uint32(d)+4)=uint16(ag)
g:v= *_i32(a,uint32(l0)+4)
I=1
J=e+I
ah= *_i32(a,uint32(v)+12)
ai=int32(*_u16(a,uint32(v)+4))
if ai&2!=0{goto u
}
w=ah<<(uint(I)%32)
v:if w<J{goto w
}
x=w
x:if x<=256{goto y
}
K=x
z:p=Fn35525(m,v,K)
a=m.M
aj=m.ExcPending
if aj!=0{goto A
}
*_i32(a,uint32(l0)+8)=p
if p==0{goto B
}
*_i32(a,uint32(l0)+16)=p+E
*_i32(a,uint32(l0)+12)=p+(ab-D)
L= *_i32(a,uint32(l0)+4)
ak= *_i32(a,uint32(L)+12)
al=int32(*_u16(a,uint32(L)+4))
if al&2!=0{goto C
}
N=ak
D: *_i32(a,uint32(l0)+20)=N-e
goto j
m:g=29
goto n
o:ae= *_i32(a,uint32(d)+16)
if F!=0{goto E
}
h=ae
F:if g<=0{u=h
goto h
}
n=h
G:af=int32(*_u16(a,uint32(n)))
if af==0{u=n
goto h
}
t=n+2
if uint32(t)<uint32(h+g<<1){n=t
goto G
}
u=t
h:o=(u-h)>>1
goto r
E:h=d+6
goto F
p:G=e
goto q
s:H=l&31|o<<5
goto t
u:w=58
goto v
w:x=J
goto x
y:K=256
goto z
A:return 0
B: *_i32(a,uint32(l3))=7
return 0
C:N=29
goto D
e: *_i32(a,uint32(l0)+12)=Y
goto f
H: *_i32(a,uint32(l0)+32)=i
y=i-2
*_i32(a,uint32(l0)+28)=y
an=int32(*_u16(a,uint32(y)))
if an&64512!=56320{goto a
}
ao= *_i32(a,uint32(l0)+8)
if uint32(y)<=uint32(ao){goto a
}
Q=i-4
ap=int32(*_u16(a,uint32(Q)))
if ap&64512!=55296{goto a
}
*_i32(a,uint32(l0)+28)=Q
a:z=0
q= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+32)=q
aq= *_i32(a,uint32(l0)+12)
if uint32(q)<=uint32(aq){s=z
goto b
}
A=q-2
*_i32(a,uint32(l0)+28)=A
j=int32(*_u16(a,uint32(A)))
if j&64512!=56320{b=j
goto c
}
ar= *_i32(a,uint32(l0)+8)
if uint32(A)<=uint32(ar){b=j
goto c
}
R=q-4
S=int32(*_u16(a,uint32(R)))
if S&64512!=55296{b=j
goto c
}
*_i32(a,uint32(l0)+28)=R
b=j+S<<10-56613888
c:if b&-1024==55296{s=z
goto b
}
T= *_i32(a,uint32(l0))
as=int32(*_u16(a,uint32(T)+6))
if uint32(b)<uint32(as){s=z
goto b
}
f= *_i32(a,uint32(T)+32)
at= *_i32(a,uint32(f)+4)
if uint32(b)<=65535{goto I
}
if uint32(b)<=1114111{goto J
}
az= *_i32(a,uint32(f)+12)
r=az-1
d:U=1
V=int32(*_u16(a,uint32(at+r<<(uint(U)%32))))
if 64511<uint32(V){goto K
}
W=0
L:s=W
b:if uint32(c)<uint32(s&255){goto a
}
X= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=X+2
aA= *_i32(a,uint32(l0)+32)
B=X
M:k=B-2
aB=int32(*_u16(a,uint32(k)))
*_u16(a,uint32(B))=uint16(aB)
if k!=aA{B=k
goto M
}
*_u16(a,uint32(k))=uint16(C)
if 1<uint32(c){goto f
}
Y=k+2
goto e
k:am=int32(*_u8(a,uint32(l0)+24))
if uint32(c)<uint32(am){goto H
}
goto l
I:au= *_i32(a,uint32(f))
av=int32(*_u16(a,uint32(au+int32(uint32(b)>>5)&134217726)))
r=av+b&63
goto d
J:aw= *_i32(a,uint32(f)+16)
if!(aw<=b){ay=Fn35190(m,f,b)
a=m.M
r=ay
goto d
}
ax= *_i32(a,uint32(f)+12)
r=ax-2
goto d
K:W=int32(uint32(V)>>(uint(U)%32))
goto L
}
func Fn34830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var x,f,y,g,i,d,b,h,e,j,z,k,l,n,A,o int32
var p,B,C,D,q,r,s,E,t,u,F,G,v,w,H,I int32
var c int32
_,_,_=B,F,H
x=m.G0
f=x-16
m.G0=f
y= *_i32(a,uint32(l6))
if 0<y{goto b
}
if l1<2{goto b
}
g=1
e:i=1
d=g+i
b=int32(*_u16(a,uint32(l0+g<<(uint(i)%32))))
if uint32(b)<=255{goto f
}
v=l0+d<<1
w=b-256
H=Fn35502(m,l3,v,0,w)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
*_i32(a,uint32(f)+12)=v
c=w+d
a:if c<l1{g=c
goto e
}
b:m.G0=f+16
return
g: *_i32(a,uint32(l6))=1
goto b
d:goto g
f:h=b<<2
e= *_i32(a,uint32(l2+h))
if e==0{goto d
}
if l3==e{goto h
}
if b<0{goto i
}
j:s=0
E= *_i32(a,uint32(e)+8)
t=int32(*_i16(a,uint32(e)+4))
if t<s{goto k
}
u=t>>5
l:F=Fn35560(m,l3,e,s,u)
a=m.M
G=m.ExcPending
if G!=0{goto c
}
c=d
goto a
h:if l5!=0{goto d
}
if d==2{goto m
}
if b<0{goto n
}
o:n=0
A= *_i32(a,uint32(l4)+8)
o=int32(*_i16(a,uint32(l4)+4))
if o<n{goto p
}
p=o>>5
q:B=Fn35560(m,l3,l4,n,p)
a=m.M
C=m.ExcPending
if C!=0{goto c
}
c=d
goto a
m:if 0<=b{c=2
goto a
}
j=2
*_i32(a,uint32(b<<(uint(j)%32)))=0
c=j
goto a
n:z= *_i32(a,uint32(l3)+8)
k=int32(*_i16(a,uint32(l3)+4))
if k<0{goto r
}
l=k>>5
s: *_i32(a,uint32(h))=l
goto o
r:l=z
goto s
p:p=A
goto q
c:return
i:D= *_i32(a,uint32(l3)+8)
q=int32(*_i16(a,uint32(l3)+4))
if q<0{goto t
}
r=q>>5
u: *_i32(a,uint32(h))=r
goto j
t:r=D
goto u
k:u=E
goto l
}
func Fn35642(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,A,o,B,C,D,p,q,E,d,F,r,G,s,H,h int32
var I,t,b,i,j,u,k,J,l,e,K,L,v,N,w,x int32
var f,O,P,y,g,Q,z,R,c int32
_,_=L,N
n=0
if l1==n{c=l0
goto b
}
if l0==l1{c=l0
goto b
}
A= *_i32(a,uint32(l2))
if 0<A{c=l0
goto b
}
if l0==0{goto f
}
C= *_i32(a,uint32(l0)+96)
if C==19700503{goto g
}
p=1
h:q= *_i32(a,uint32(l0)+4)
if q!=0{goto i
}
j:s= *_i32(a,uint32(l0)+8)
if s!=0{goto k
}
l:h= *_i32(a,uint32(l0)+16)
if h==0{goto c
}
if h==l0+20{goto c
}
Fn34280(m,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c:t=0
*_i32(a,uint32(l0)+84)=t
*_i32(a,uint32(l0)+16)=t
b=l0
i=p
m:base.MemoryCopy(m,b,l1,int32(112))
j=0
*_i32(a,uint32(b)+16)=j
*_i32(a,uint32(b)+84)=j
u= *_i32(a,uint32(l1)+16)
if u==j{goto d
}
k= *_i32(a,uint32(l1)+84)
*_i32(a,uint32(b)+84)=k
J=0
*_u8(a,uint32(b)+20)=uint8(J)
l=b+20
*_i32(a,uint32(b)+16)=l
if 63<=k{goto n
}
v=l
o:N=Fn37985(m,v,u)
a=m.M
d:if i!=0{goto p
}
w=19641227
q: *_i32(a,uint32(b)+100)=w
if i!=0{goto r
}
x=19700503
s: *_i32(a,uint32(b)+96)=x
f= *_i32(a,uint32(b)+4)
if f==0{c=b
goto b
}
Fn35368(m,28252868)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=P+1
y= *_i32(a,uint32(f)+8)
if y!=0{goto t
}
e:R= *(*int32)(unsafe.Add(a,_consts[133]))
Fn37808(m,R)
a=m.M
c=b
b:return c
f:o=Fn34278(m,112)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if o!=0{b=o
i=n
goto m
}
*_i32(a,uint32(l2))=7
return 0
a:return 0
g:D= *_i32(a,uint32(l0)+100)
p=base.B2i32(D!=19641227)
goto h
i:Fn35368(m,28252868)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d=q
u:F= *_i32(a,uint32(d)+64)
*_i32(a,uint32(d)+64)=F-1
r= *_i32(a,uint32(d)+8)
if r!=0{d=r
goto u
}
G= *(*int32)(unsafe.Add(a,_consts[133]))
Fn37808(m,G)
a=m.M
goto j
k:Fn34280(m,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto l
n:e=Fn34278(m,k+1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+16)=e
if e!=0{L=Fn37985(m,e,l)
a=m.M
v=e
goto o
}
*_i32(a,uint32(l2))=7
goto d
p:w=0
goto q
r:x=0
goto s
t:g=y
v:Q= *_i32(a,uint32(g)+64)
*_i32(a,uint32(g)+64)=Q+1
z= *_i32(a,uint32(g)+8)
if z!=0{g=z
goto v
}
goto e
goto e
}
func Fn36211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ay,az,aA,L,N,c,O,v,P,aB,aC,aD,Q,R,d,S int32
var w,aE,aF,T,aG,r,aH,aI,aJ,aK,U,aL,V,aM,aN,aO int32
var aP,aQ,W,aR,aS,aT,aU,aV,aW,x,k,y,X,g,aX,Y int32
var aY,s,aZ,a0,Z,a1,a2,a3,aa,ab,e,ac,z,a4,a5,ad int32
var a6,t,a7,a8,a9,ba,ae,bb,af,bc,bd,be,bf,bg,ag,bh int32
var bi,bj,bk,bl,bm,A,l,B,ah,h,bn,ai,bo,C,bp,bq int32
var br,aj,ak,f,al,D,bs,bt,am,bu,u,bv,bw,bx,by,an int32
var bz,ao,bA,bB,bC,bD,bE,ap,bF,bG,bH,bI,bJ,bK,E,n int32
var F,aq,i,bL,bM,bN,bO,bP,ar,bQ,bR,bS,bT,bU,bV,bW int32
var bX,b,G,bY,H,bZ,b0,as,b1,b2,at,b3,b4,b5,au,b6 int32
var b7,b8,av,b9,ca,cb,cc,I,aw,p,q,cd,J,o,K,ax int32
var j,ce int32
ay=m.G0
az=m.G4
if ay-az<65536{goto v
}
aA=m.G0
m.G0=aA-32
L= *_i32(a,uint32(l0))
if 10<uint32(L){goto w
}
N=l1<<2
c=l0
O=L
x:switch O-4{case 0:goto y
case 1:goto z
case 2:goto A
case 3,4:goto B
case 5:goto C
case 6:goto D
default:o=0
}
e:j=o
a:ce=m.G0
m.G0=ce+32
return j
v:base.Wasm_trap_unreachable()
for{}
w:j=1
goto a
E:j=1
goto a
k:ax= *_i32(a,uint32(K))
if uint32(ax)<=10{c=K
O=ax
goto x
}
goto E
l:if J!=0{K=J
goto k
}
o=0
goto e
C:bT=int32(*_u8(a,uint32(c)+4))
if bT&64!=0{goto F
}
bU= *_i32(a,uint32(c)+12)
bV=m.G0
bW=m.G4
if bV-bW<65536{goto G
}
bX=m.G0
m.G0=bX-32
b=bU
G=0
m:bY= *_i32(a,uint32(b))
switch bY-4{case 0:goto H
case 1:goto I
case 2:goto J
case 3,4:goto K
default:p=G
case 6:goto L
}
i:q=p
j:cd=m.G0
m.G0=cd+32
o=q
goto e
D:ar=1
bQ=int32(*_u8(a,uint32(c)+7))
if bQ&ar!=0{o=ar
goto e
}
bR= *_i32(a,uint32(c)+12)
if bR!=1{goto M
}
bS= *_i32(a,uint32(c)+16)
if bS!=0{goto N
}
*_i32(a,uint32(l2))=1
j=0
goto a
A:bN= *_i32(a,uint32(N)+uint32(_consts[134]))
bO= *_i32(a,uint32(c)+16)
if bN&bO==0{goto O
}
bP= *_i32(a,uint32(c)+12)
J=bP
goto l
z:s=1
aZ= *_i32(a,uint32(N)+uint32(_consts[135]))
a0= *_i32(a,uint32(c)+16)
if int32(uint32(aZ)>>(uint(a0)%32))&s==0{o=s
goto e
}
Z= *_i32(a,uint32(c)+12)
a1=m.G0
a2=m.G4
if a1-a2<65536{goto P
}
a3=m.G0
m.G0=a3-32
aa= *_i32(a,uint32(Z))
if 10<uint32(aa){goto Q
}
ab=l1<<2
e=Z
ac=aa
R:switch ac-4{case 0:goto S
case 1:goto T
case 2:goto U
case 3,4:goto V
case 5:goto W
case 6:goto X
default:l=0
}
f:h=l
b:bn=m.G0
m.G0=bn+32
if h!=0{o=s
goto e
}
ai= *_i32(a,uint32(c)+16)
if ai!=3{goto Y
}
C= *_i32(a,uint32(c)+20)
if C!=0{goto Z
}
aa:bM= *_i32(a,uint32(c)+24)
J=bM
goto l
y:aY= *_i32(a,uint32(c)+12)
K=aY
goto k
B:v=c
ab:P= *_i32(a,uint32(v)+12)
aB=m.G0
aC=m.G4
if aB-aC<65536{goto ac
}
aD=m.G0
m.G0=aD-32
Q= *_i32(a,uint32(P))
if 10<uint32(Q){goto ad
}
R=l1<<2
d=P
S=Q
ae:switch S-4{case 0:goto af
case 1:goto ag
case 2:goto ah
case 3,4:goto ai
case 5:goto aj
case 6:goto ak
default:k=0
}
g:g=k
c:aX=m.G0
m.G0=aX+32
if g!=0{goto al
}
Y= *_i32(a,uint32(v)+16)
if Y!=0{v=Y
goto ab
}
j=0
goto a
ac:base.Wasm_trap_unreachable()
for{}
ad:g=1
goto c
am:g=1
goto c
n:X= *_i32(a,uint32(y))
if uint32(X)<=10{d=y
S=X
goto ae
}
goto am
o:if x!=0{y=x
goto n
}
k=0
goto g
aj:aU=int32(*_u8(a,uint32(d)+4))
if aU&64!=0{goto an
}
aV= *_i32(a,uint32(d)+12)
aW=Fn36216(m,aV)
a=m.M
k=aW
goto g
ak:W=1
aR=int32(*_u8(a,uint32(d)+7))
if aR&W!=0{k=W
goto g
}
aS= *_i32(a,uint32(d)+12)
if aS!=1{goto ao
}
aT= *_i32(a,uint32(d)+16)
if aT!=0{goto ap
}
*_i32(a,uint32(l2))=1
g=0
goto c
ah:aO= *_i32(a,uint32(R)+uint32(_consts[134]))
aP= *_i32(a,uint32(d)+16)
if aO&aP==0{goto aq
}
aQ= *_i32(a,uint32(d)+12)
x=aQ
goto o
ag:r=1
aH= *_i32(a,uint32(R)+uint32(_consts[135]))
aI= *_i32(a,uint32(d)+16)
if int32(uint32(aH)>>(uint(aI)%32))&r==0{k=r
goto g
}
aJ= *_i32(a,uint32(d)+12)
aK=Fn36211(m,aJ,l1,l2)
a=m.M
if aK!=0{k=r
goto g
}
U= *_i32(a,uint32(d)+16)
if U!=3{goto ar
}
V= *_i32(a,uint32(d)+20)
if V!=0{goto as
}
at:aN= *_i32(a,uint32(d)+24)
x=aN
goto o
af:aG= *_i32(a,uint32(d)+12)
y=aG
goto n
ai:w=d
au:aE= *_i32(a,uint32(w)+12)
aF=Fn36211(m,aE,l1,l2)
a=m.M
if aF!=0{goto av
}
T= *_i32(a,uint32(w)+16)
if T!=0{w=T
goto au
}
g=0
goto c
av:g=1
goto c
ar:if U!=0{goto aw
}
aL= *_i32(a,uint32(d)+4)
if aL&67174528==0{goto ax
}
*_i32(a,uint32(l2))=1
g=0
goto c
aw:g=0
goto c
ax:g=0
goto c
as:aM=Fn36211(m,V,l1,l2)
a=m.M
if aM!=0{k=r
goto g
}
goto at
aq:g=1
goto c
ao:g=0
goto c
ap:g=0
goto c
an: *_i32(a,uint32(l2))=1
g=0
goto c
al:j=1
goto a
P:base.Wasm_trap_unreachable()
for{}
Q:h=1
goto b
ay:h=1
goto b
p:ah= *_i32(a,uint32(B))
if uint32(ah)<=10{e=B
ac=ah
goto R
}
goto ay
q:if A!=0{B=A
goto p
}
l=0
goto f
W:bk=int32(*_u8(a,uint32(e)+4))
if bk&64!=0{goto az
}
bl= *_i32(a,uint32(e)+12)
bm=Fn36216(m,bl)
a=m.M
l=bm
goto f
X:ag=1
bh=int32(*_u8(a,uint32(e)+7))
if bh&ag!=0{l=ag
goto f
}
bi= *_i32(a,uint32(e)+12)
if bi!=1{goto aA
}
bj= *_i32(a,uint32(e)+16)
if bj!=0{goto aB
}
*_i32(a,uint32(l2))=1
h=0
goto b
U:be= *_i32(a,uint32(ab)+uint32(_consts[134]))
bf= *_i32(a,uint32(e)+16)
if be&bf==0{goto aC
}
bg= *_i32(a,uint32(e)+12)
A=bg
goto q
T:t=1
a7= *_i32(a,uint32(ab)+uint32(_consts[135]))
a8= *_i32(a,uint32(e)+16)
if int32(uint32(a7)>>(uint(a8)%32))&t==0{l=t
goto f
}
a9= *_i32(a,uint32(e)+12)
ba=Fn36211(m,a9,l1,l2)
a=m.M
if ba!=0{l=t
goto f
}
ae= *_i32(a,uint32(e)+16)
if ae!=3{goto aD
}
af= *_i32(a,uint32(e)+20)
if af!=0{goto aE
}
aF:bd= *_i32(a,uint32(e)+24)
A=bd
goto q
S:a6= *_i32(a,uint32(e)+12)
B=a6
goto p
V:z=e
aG:a4= *_i32(a,uint32(z)+12)
a5=Fn36211(m,a4,l1,l2)
a=m.M
if a5!=0{goto aH
}
ad= *_i32(a,uint32(z)+16)
if ad!=0{z=ad
goto aG
}
h=0
goto b
aH:h=1
goto b
aD:if ae!=0{goto aI
}
bb= *_i32(a,uint32(e)+4)
if bb&67174528==0{goto aJ
}
*_i32(a,uint32(l2))=1
h=0
goto b
aI:h=0
goto b
aJ:h=0
goto b
aE:bc=Fn36211(m,af,l1,l2)
a=m.M
if bc!=0{l=t
goto f
}
goto aF
aC:h=1
goto b
aA:h=0
goto b
aB:h=0
goto b
az: *_i32(a,uint32(l2))=1
h=0
goto b
Y:if ai!=0{goto aK
}
bo= *_i32(a,uint32(c)+4)
if bo&67174528==0{goto aL
}
*_i32(a,uint32(l2))=1
j=0
goto a
aK:j=0
goto a
aL:j=0
goto a
Z:bp=m.G0
bq=m.G4
if bp-bq<65536{goto aM
}
br=m.G0
m.G0=br-32
aj= *_i32(a,uint32(C))
if 10<uint32(aj){goto aN
}
ak=l1<<2
f=C
al=aj
aO:switch al-4{case 0:goto aP
case 1:goto aQ
case 2:goto aR
case 3,4:goto aS
case 5:goto aT
case 6:goto aU
default:n=0
}
h:i=n
d:bL=m.G0
m.G0=bL+32
if i!=0{o=s
goto e
}
goto aa
aM:base.Wasm_trap_unreachable()
for{}
aN:i=1
goto d
aV:i=1
goto d
r:aq= *_i32(a,uint32(F))
if uint32(aq)<=10{f=F
al=aq
goto aO
}
goto aV
s:if E!=0{F=E
goto r
}
n=0
goto h
aT:bI=int32(*_u8(a,uint32(f)+4))
if bI&64!=0{goto aW
}
bJ= *_i32(a,uint32(f)+12)
bK=Fn36216(m,bJ)
a=m.M
n=bK
goto h
aU:ap=1
bF=int32(*_u8(a,uint32(f)+7))
if bF&ap!=0{n=ap
goto h
}
bG= *_i32(a,uint32(f)+12)
if bG!=1{goto aX
}
bH= *_i32(a,uint32(f)+16)
if bH!=0{goto aY
}
*_i32(a,uint32(l2))=1
i=0
goto d
aR:bC= *_i32(a,uint32(ak)+uint32(_consts[134]))
bD= *_i32(a,uint32(f)+16)
if bC&bD==0{goto aZ
}
bE= *_i32(a,uint32(f)+12)
E=bE
goto s
aQ:u=1
bv= *_i32(a,uint32(ak)+uint32(_consts[135]))
bw= *_i32(a,uint32(f)+16)
if int32(uint32(bv)>>(uint(bw)%32))&u==0{n=u
goto h
}
bx= *_i32(a,uint32(f)+12)
by=Fn36211(m,bx,l1,l2)
a=m.M
if by!=0{n=u
goto h
}
an= *_i32(a,uint32(f)+16)
if an!=3{goto a0
}
ao= *_i32(a,uint32(f)+20)
if ao!=0{goto a1
}
a2:bB= *_i32(a,uint32(f)+24)
E=bB
goto s
aP:bu= *_i32(a,uint32(f)+12)
F=bu
goto r
aS:D=f
a3:bs= *_i32(a,uint32(D)+12)
bt=Fn36211(m,bs,l1,l2)
a=m.M
if bt!=0{goto a4
}
am= *_i32(a,uint32(D)+16)
if am!=0{D=am
goto a3
}
i=0
goto d
a4:i=1
goto d
a0:if an!=0{goto a5
}
bz= *_i32(a,uint32(f)+4)
if bz&67174528==0{goto a6
}
*_i32(a,uint32(l2))=1
i=0
goto d
a5:i=0
goto d
a6:i=0
goto d
a1:bA=Fn36211(m,ao,l1,l2)
a=m.M
if bA!=0{n=u
goto h
}
goto a2
aZ:i=1
goto d
aX:i=0
goto d
aY:i=0
goto d
aW: *_i32(a,uint32(l2))=1
i=0
goto d
O:j=1
goto a
M:j=0
goto a
N:j=0
goto a
F: *_i32(a,uint32(l2))=1
j=0
goto a
G:base.Wasm_trap_unreachable()
for{}
t:aw=0
if I!=0{b=I
G=aw
goto m
}
p=aw
goto i
L:cc=int32(*_u8(a,uint32(b)+7))
p=cc&1
goto i
J:cb= *_i32(a,uint32(b)+12)
I=cb
goto t
I:b2= *_i32(a,uint32(b)+16)
if b2==0{goto a7
}
au=1
b6= *_i32(a,uint32(b)+12)
b7=Fn36216(m,b6)
a=m.M
if b7!=0{p=au
goto i
}
b8= *_i32(a,uint32(b)+16)
if b8!=3{goto a8
}
av= *_i32(a,uint32(b)+20)
if av!=0{goto a9
}
u:ca= *_i32(a,uint32(b)+24)
I=ca
goto t
H:b1= *_i32(a,uint32(b)+12)
b=b1
goto m
K:H=b
ba:bZ= *_i32(a,uint32(H)+12)
b0=Fn36216(m,bZ)
a=m.M
if b0!=0{goto bb
}
as= *_i32(a,uint32(H)+16)
if as!=0{H=as
goto ba
}
q=0
goto j
bb:q=1
goto j
a7:at= *_i32(a,uint32(b)+4)
if at&8!=0{p=G
goto i
}
*_i32(a,uint32(b)+4)=at|8
b3= *_i32(a,uint32(b)+12)
b4=Fn36216(m,b3)
a=m.M
b5= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=b5& -9
q=b4
goto j
a8:q=0
goto j
a9:b9=Fn36216(m,av)
a=m.M
if b9!=0{p=au
goto i
}
goto u
goto u
}
func Fn36728(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var n,F,G,e,H,I,d,J,c,K,q,r,j,L,N,O int32
var s,t,u,P,Q,v,k,R,S,T,w,x,y,U,V,z int32
var W,X,Y,o,b,Z,aa,h,A,l,ab,ac,ad,ae,B,af int32
var ag,i,ah,ai,aj,ak,al,p,am,an,C,D,ao,ap,E,f int32
var g,aq,ar int32
n=0
F=int32(*_u8(a,uint32(l0)+867))
if F==1{goto i
}
aq=Fn36729(m,l0,l1,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
return aq
i:G=m.G0
e=G-304
m.G0=e
j: *(*int32)(unsafe.Add(a,_consts[48]))=0
Fn17914(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+872)
d=Fn16457(m,I,l1,l2)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
c= *_i32(a,uint32(l0)+872)
if c!=0{goto k
}
b=base.B2i32(d<=0)
b:if d<0{goto f
}
if b!=0{goto f
}
f=d
g=n
c: *(*int32)(unsafe.Add(a,_consts[48]))=g
m.G0=e+304
return f
l:switch b{case 0:goto m
case 1:goto n
case 2:f=0
g=n
goto c
default:case 5:goto o
case 6:goto p
}
*_i32(a,uint32(e))=b
Fn36713(m,l0,9105674,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
q:E= -1
r:f=E
g=15
goto c
a:return 0
k:if 0<d{o=0
goto d
}
K= *_i32(a,uint32(c))
if K!=0{goto s
}
q= *_i32(a,uint32(c)+124)
switch q-1{case 0:o=q
goto d
case 1:goto e
default:}
r= *_i32(a,uint32(c)+52)
if r==3{goto t
}
v=r
u:if v==2{goto v
}
w:V= *_i32(a,uint32(c)+52)
z=V-4
if uint32(z)<5{goto x
}
g:W=int32(*_u8(a,uint32(c)+72))
if W&2==0{goto e
}
X= *_i32(a,uint32(c)+304)
if X!=0{goto e
}
b=6
goto b
d:b=o
goto b
s:b=1
goto b
x:Y=int32(*_u8(a,uint32(z)+uint32(_consts[136])))
o=Y
goto d
e:b=5
goto b
t:j= *_i32(a,uint32(c)+40)
L=Fn17203(m,j,1)
a=m.M
if L!=0{goto y
}
N=Fn17203(m,j,2)
a=m.M
if N!=0{goto z
}
O=Fn17203(m,j,4)
a=m.M
if O!=0{goto A
}
P= *_i32(a,uint32(c))
if P!=0{goto g
}
Q= *_i32(a,uint32(c)+52)
v=Q
goto u
y:b=2
goto b
z:b=3
goto b
A:s= *_i32(a,uint32(j)+32)
if s==3{goto B
}
t=5
C:if s==2{goto D
}
u=t
E:b=u
goto b
B:t=8
goto C
D:u=7
goto E
v:k= *_i32(a,uint32(c)+44)
R=Fn17203(m,k,2)
a=m.M
if R!=0{goto F
}
S=Fn17203(m,k,1)
a=m.M
if S!=0{goto G
}
T=Fn17203(m,k,4)
a=m.M
if T!=0{goto H
}
U= *_i32(a,uint32(c))
if U!=0{goto g
}
goto w
F:b=3
goto b
G:b=2
goto b
H:w= *_i32(a,uint32(k)+32)
if w==3{goto I
}
x=5
J:if w==2{goto K
}
y=x
L:b=y
goto b
I:x=8
goto J
K:y=7
goto L
f:Z=Fn17917(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if b==3{goto j
}
goto l
p:Fn36713(m,l0,8409767,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto q
n:p=Fn36752(m,Z)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(e)+32)=p
Fn36713(m,l0,8623662,e+32)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
C= -1
D=15
if p==27959216{f=C
g=D
goto c
}
Fn38023(m,p)
a=m.M
f=C
g=D
goto c
o:if 0<=d{goto h
}
i= *(*int32)(unsafe.Add(a,_consts[48]))
if i==0{goto h
}
if base.B2i32(i!=64)&base.B2i32(i!=15)==0{goto M
}
ai=Fn36871(m,i,e+48,256)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(e)+16)=ai
Fn36713(m,l0,8623676,e+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=d
g=i
goto c
m:if 0<=d{goto N
}
h=l0+884
A=9745364
l=Fn37997(m,A)
a=m.M
ab=Fn36743(m,h,l)
a=m.M
if ab!=0{goto O
}
P:f=d
g=15
goto c
N:f=d
g=n
goto c
O:if l!=0{goto Q
}
R:ae= *_i32(a,uint32(h)+4)
B=ae+l
*_i32(a,uint32(h)+4)=B
af= *_i32(a,uint32(h))
ag=0
*_u8(a,uint32(af+B))=uint8(ag)
goto P
Q:ac= *_i32(a,uint32(h))
ad= *_i32(a,uint32(h)+4)
base.MemoryCopy(m,ac+ad,A,l)
goto R
h:Fn36713(m,l0,9037625,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
E= -1
goto r
M:Fn36713(m,l0,9444252,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
f=d
g=i
goto c
}
func Fn37044(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var b3,b,c,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1,r int32
var ac,ad,s,ae,af,a2,t,a3,a4,a5,a6,u,a7,a8,a9,ba int32
var d,v,e,ag,f,bb,w,ah,bc,g,ai,x,y,z,aj,A int32
var ak,bd,al,be,am,B,C,an,bf,bg,ao,D,E,ap,bh,aq int32
var F,G,ar,bi,bj,b4,bk,b5,l,bl,b6,bm,b7,bn,b8,bo int32
var b9,bp,ca,bq,cb,cc,br,as,at,bs,bt,bu,bv,bw,bx,by int32
var bz,bA,bB,bC,bD,H,au,av,I,aw,ax,bE,J,bF,bG,bH int32
var bI,K,bJ,bK,bL,bM,h,L,i,ay,j,bN,N,az,bO,k int32
var aA,O,P,Q,aB,R,aC,bP,aD,bQ,aE,S,T,aF,bR,bS int32
var aG,U,V,aH,bT,aI,W,X,aJ,bU,bV,bW,bX,Y,cd,aK int32
var aL,aM,bY,aN,ce,aO,bZ,cf,p,n,cg,Z,ch,ci,cj,b0 int32
var ck,q,o,cl,aa,cm,cn,co,b1 int32
var cp,cq,cr,cs,ct,b2,ab,aP int64
b3=m.G0
b=b3-112
m.G0=b
if l1!=0{goto b
}
c:m.G0=b+112
return 0
b: *_i64(a,uint32(b)+104)=0
cp= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(b)+24)=cp
cq= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+16)=cq
cr= *_i64(a,uint32(l3)+8)
*_i64(a,uint32(b)+8)=cr
cs= *_i64(a,uint32(l3))
*_i64(a,uint32(b))=cs
ct= *_i64(a,uint32(l2))
*_i64(a,uint32(b)+96)=ct
if 64<=uint64(l1){goto d
}
as=l0
aP=l1
e:at=0
bs= *_i32(a,uint32(b))
bt= *_i32(a,uint32(b+4))
bu= *_i32(a,uint32(b+8))
bv= *_i32(a,uint32(b+12))
bw= *_i32(a,uint32(b+96))
bx= *_i32(a,uint32(b+100))
by= *_i32(a,uint32(b+104))
bz= *_i32(a,uint32(b+108))
bA= *_i32(a,uint32(b+16))
bB= *_i32(a,uint32(b+28))
bC= *_i32(a,uint32(b+24))
bD= *_i32(a,uint32(b+20))
H=2036477234
au=bD
av=bA
I=1634760805
aw=bs
ax=bw
bE=bx
J=1797285236
bF=bt
bG=bu
bH=bv
bI=by
K=857760878
bJ=bC
bK=bz
bL=bB
bM=at
f:h=7
L=base.I32_rotl(au+I,h)^bH
i=9
ay=base.I32_rotl(L+I,i)^bI
j=13
bN=base.I32_rotl(ay+L,j)^au
N=bG^base.I32_rotl(av+J,h)
az=base.I32_rotl(N+J,i)^bE
bO=base.I32_rotl(az+N,j)^av
k=18
aA=base.I32_rotl(bO+az,k)^J
O=base.I32_rotl(H+ax,h)^bL
P=bN^base.I32_rotl(aA+O,h)
Q=base.I32_rotl(aw+K,h)^bK
aB=base.I32_rotl(Q+K,i)^bJ
R=base.I32_rotl(P+aA,i)^aB
aC=base.I32_rotl(R+P,j)^O
bP=base.I32_rotl(aC+R,k)^aA
aD=base.I32_rotl(H+O,i)^bF
bQ=base.I32_rotl(O+aD,j)^ax
aE=base.I32_rotl(bQ+aD,k)^H
S=base.I32_rotl(aE+Q,h)^bO
T=base.I32_rotl(S+aE,i)^ay
aF=base.I32_rotl(T+S,j)^Q
bR=base.I32_rotl(aF+T,k)^aE
bS=base.I32_rotl(Q+aB,j)^aw
aG=base.I32_rotl(aB+bS,k)^K
U=base.I32_rotl(aG+L,h)^bQ
V=az^base.I32_rotl(U+aG,i)
aH=base.I32_rotl(V+U,j)^L
bT=base.I32_rotl(aH+V,k)^aG
aI=base.I32_rotl(ay+bN,k)^I
W=base.I32_rotl(aI+N,h)^bS
X=base.I32_rotl(W+aI,i)^aD
aJ=base.I32_rotl(X+W,j)^N
bU=base.I32_rotl(aJ+X,k)^aI
bV=bM+2
if uint32(bV)<20{H=bR
au=P
av=S
I=bU
aw=W
ax=U
bE=V
J=bP
bF=X
bG=aJ
bH=aH
bI=T
K=bT
bJ=R
bK=aF
bL=aC
bM=bV
goto f
}
*_i32(a,uint32(b+92))=bP+1797285236
*_i32(a,uint32(b+88))=aC+bB
*_i32(a,uint32(b+84))=R+bC
*_i32(a,uint32(b+80))=P+bD
*_i32(a,uint32(b+76))=S+bA
*_i32(a,uint32(b+72))=bR+2036477234
*_i32(a,uint32(b+68))=aF+bz
*_i32(a,uint32(b+64))=T+by
*_i32(a,uint32(b+60))=V+bx
*_i32(a,uint32(b+56))=U+bw
*_i32(a,uint32(b+52))=bT+857760878
*_i32(a,uint32(b+48))=aH+bv
*_i32(a,uint32(b+44))=aJ+bu
*_i32(a,uint32(b+40))=X+bt
*_i32(a,uint32(b+36))=W+bs
*_i32(a,uint32(b+32))=bU+1634760805
bW=base.I32_wrap_i64(aP)
bX=bW&3
if 4<=uint64(aP){goto g
}
aL=at
h:aM=as+aL
bY=bX
aN=b+32+aL
i:ce=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(aM))=uint8(ce)
aO=1
bZ=bY-aO
if bZ!=0{aM=aM+aO
bY=bZ
aN=aN+aO
goto i
}
a:cf=m.G0
p=cf-16
*_i32(a,uint32(p)+12)=b+32
n=0
j:cg= *_i32(a,uint32(p)+12)
Z=0
*_u8(a,uint32(cg+n))=uint8(Z)
ch= *_i32(a,uint32(p)+12)
*_u8(a,uint32(ch+n+1))=uint8(Z)
ci= *_i32(a,uint32(p)+12)
*_u8(a,uint32(ci+n+2))=uint8(Z)
cj= *_i32(a,uint32(p)+12)
*_u8(a,uint32(cj+n+3))=uint8(Z)
b0=n+4
if 64!=b0{n=b0
goto j
}
ck=m.G0
q=ck-16
*_i32(a,uint32(q)+12)=b
o=0
k:cl= *_i32(a,uint32(q)+12)
aa=0
*_u8(a,uint32(cl+o))=uint8(aa)
cm= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cm+o+1))=uint8(aa)
cn= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cn+o+2))=uint8(aa)
co= *_i32(a,uint32(q)+12)
*_u8(a,uint32(co+o+3))=uint8(aa)
b1=o+4
if 32!=b1{o=b1
goto k
}
goto c
d:c=l0
b2=l1
l:aQ= *_i32(a,uint32(b))
aR= *_i32(a,uint32(b+4))
aS= *_i32(a,uint32(b+8))
aT= *_i32(a,uint32(b+12))
aU= *_i32(a,uint32(b+96))
aV= *_i32(a,uint32(b+100))
aW= *_i32(a,uint32(b+104))
aX= *_i32(a,uint32(b+108))
aY= *_i32(a,uint32(b+16))
aZ= *_i32(a,uint32(b+28))
a0= *_i32(a,uint32(b+24))
a1= *_i32(a,uint32(b+20))
r=2036477234
ac=a1
ad=aY
s=1634760805
ae=aQ
af=aU
a2=aV
t=1797285236
a3=aR
a4=aS
a5=aT
a6=aW
u=857760878
a7=a0
a8=aX
a9=aZ
ba=0
m:d=7
v=base.I32_rotl(ac+s,d)^a5
e=9
ag=base.I32_rotl(v+s,e)^a6
f=13
bb=base.I32_rotl(ag+v,f)^ac
w=a4^base.I32_rotl(ad+t,d)
ah=base.I32_rotl(w+t,e)^a2
bc=base.I32_rotl(ah+w,f)^ad
g=18
ai=base.I32_rotl(bc+ah,g)^t
x=base.I32_rotl(r+af,d)^a9
y=bb^base.I32_rotl(ai+x,d)
z=base.I32_rotl(ae+u,d)^a8
aj=base.I32_rotl(z+u,e)^a7
A=base.I32_rotl(y+ai,e)^aj
ak=base.I32_rotl(A+y,f)^x
bd=base.I32_rotl(ak+A,g)^ai
al=base.I32_rotl(r+x,e)^a3
be=base.I32_rotl(x+al,f)^af
am=base.I32_rotl(be+al,g)^r
B=base.I32_rotl(am+z,d)^bc
C=base.I32_rotl(B+am,e)^ag
an=base.I32_rotl(C+B,f)^z
bf=base.I32_rotl(an+C,g)^am
bg=base.I32_rotl(z+aj,f)^ae
ao=base.I32_rotl(aj+bg,g)^u
D=base.I32_rotl(ao+v,d)^be
E=ah^base.I32_rotl(D+ao,e)
ap=base.I32_rotl(E+D,f)^v
bh=base.I32_rotl(ap+E,g)^ao
aq=base.I32_rotl(ag+bb,g)^s
F=base.I32_rotl(aq+w,d)^bg
G=base.I32_rotl(F+aq,e)^al
ar=base.I32_rotl(G+F,f)^w
bi=base.I32_rotl(ar+G,g)^aq
bj=ba+2
if uint32(bj)<20{r=bf
ac=y
ad=B
s=bi
ae=F
af=D
a2=E
t=bd
a3=G
a4=ar
a5=ap
a6=C
u=bh
a7=A
a8=an
a9=ak
ba=bj
goto m
}
*_i32(a,uint32(c+60))=bd+1797285236
*_i32(a,uint32(c+56))=ak+aZ
*_i32(a,uint32(c+52))=A+a0
*_i32(a,uint32(c+48))=y+a1
*_i32(a,uint32(c+44))=B+aY
*_i32(a,uint32(c+40))=bf+2036477234
*_i32(a,uint32(c+36))=an+aX
*_i32(a,uint32(c+32))=C+aW
*_i32(a,uint32(c+28))=E+aV
*_i32(a,uint32(c+24))=D+aU
*_i32(a,uint32(c+20))=bh+857760878
*_i32(a,uint32(c+16))=ap+aT
*_i32(a,uint32(c+12))=ar+aS
*_i32(a,uint32(c+8))=G+aR
*_i32(a,uint32(c+4))=F+aQ
*_i32(a,uint32(c))=bi+1634760805
b4=int32(*_u8(a,uint32(b)+104))
bk=b4+1
*_u8(a,uint32(b)+104)=uint8(bk)
b5=int32(*_u8(a,uint32(b)+105))
l=8
bl=b5+int32(uint32(bk)>>(uint(l)%32))
*_u8(a,uint32(b)+105)=uint8(bl)
b6=int32(*_u8(a,uint32(b)+106))
bm=b6+int32(uint32(bl)>>(uint(l)%32))
*_u8(a,uint32(b)+106)=uint8(bm)
b7=int32(*_u8(a,uint32(b)+107))
bn=b7+int32(uint32(bm)>>(uint(l)%32))
*_u8(a,uint32(b)+107)=uint8(bn)
b8=int32(*_u8(a,uint32(b)+108))
bo=b8+int32(uint32(bn)>>(uint(l)%32))
*_u8(a,uint32(b)+108)=uint8(bo)
b9=int32(*_u8(a,uint32(b)+109))
bp=b9+int32(uint32(bo)>>(uint(l)%32))
*_u8(a,uint32(b)+109)=uint8(bp)
ca=int32(*_u8(a,uint32(b)+110))
bq=ca+int32(uint32(bp)>>(uint(l)%32))
*_u8(a,uint32(b)+110)=uint8(bq)
cb=int32(*_u8(a,uint32(b)+111))
cc=cb+int32(uint32(bq)>>(uint(l)%32))
*_u8(a,uint32(b)+111)=uint8(cc)
br=c- -64
ab=b2+ -64
if 63<uint64(ab){c=br
b2=ab
goto l
}
if ab==0{goto a
}
as=br
aP=ab
goto e
g:Y=at
n:cd= *_i32(a,uint32(b+32+Y))
*_i32(a,uint32(as+Y))=cd
aK=Y+4
if bW&60!=aK{Y=aK
goto n
}
if bX==0{goto a
}
aL=aK
goto h
}
func Fn37506(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int64,l5 int32,l6 int32,l7 int32,l8 int64,l9 int32,l10 int32)int32{a:=m.M
var y,e,l,n,c,o,p,b,g,z,A,q,r,s,B,t int32
var j,u,C,D,E,F,G,h,H,I,f int32
var v,i,J,K,L,N,k,w,x,d,O,P,Q,R,S int64
y=m.G0
e=y-32
m.G0=e
if l0==0{goto b
}
if l2< -1{goto b
}
if l7!=0{goto c
}
if l8==0{goto c
}
b:l=0
if l10!=0{goto e
}
f:f=l
a:m.G0=e+32
return f
c:if l2<0{goto d
}
if uint64(l2)<=uint64(l1^-1){goto d
}
n=0
if l10!=0{goto g
}
h:f=n
goto a
e: *_i32(a,uint32(l10)+4)=l
*_i32(a,uint32(l10))=18
goto f
d:c=Fn38022(m,176)
a=m.M
if c==0{goto i
}
*_i64(a,uint32(c))=l1
if l2== -1{goto j
}
*_i64(a,uint32(c)+8)=l1+l2
p=1
k: *_u8(a,uint32(c)+16)=uint8(p)
b=c+40
v= -1
*_i64(a,uint32(b)+16)=v
*_i32(a,uint32(b)+8)=0
i=0
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+48)=i
*_i64(a,uint32(b)+40)=v
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(c)+104)=l4
g=c+112
if l5!=0{goto l
}
z=1
*_u8(a,uint32(g)+8)=uint8(z)
*_i64(a,uint32(g))=0
m:if l6!=0{goto n
}
q=0
o: *_i64(a,uint32(c)+24)=l8
*_i32(a,uint32(c)+20)=l7
*_u8(a,uint32(c)+140)=uint8(q)
r=c+144
*_i32(a,uint32(r)+8)=0
*_i64(a,uint32(r))=0
N= *_i64(a,uint32(l0)+24)
s=16
*_i32(a,uint32(e+s))= -1
*_i64(a,uint32(e)+8)=21474836487
*_i64(a,uint32(e))=60129542165
B=m.G0
t=B-s
*_i32(a,uint32(t)+12)=e
j=e
k=int64(1)<<(uint(base.I64_extend_i32_u(int32(19)))%64)
p:u=j+4
*_i32(a,uint32(t)+12)=u
w=int64(*_i32(a,uint32(j)))
if 0<=w{j=u
k=k|int64(1)<<(uint(w)%64)
goto p
}
x=k|N&16639
*_i64(a,uint32(c)+160)=x
C=int32(uint32(base.I32_wrap_i64(x))>>6)&1
*_u8(a,uint32(c)+168)=uint8(C)
if l3==0{goto q
}
d= *_i64(a,uint32(l3))
if d&2!=0{goto r
}
s:if d&4!=0{goto t
}
u:if d&8!=0{goto v
}
w:if d&16!=0{goto x
}
y:if d&32!=0{goto z
}
A:if d&64!=0{goto B
}
C:if d&128!=0{goto D
}
E:if d&256!=0{goto F
}
G:S= *_i64(a,uint32(b))
*_i64(a,uint32(b))=S|d
q:h=Fn37487(m,l0,23646,c,l10)
a=m.M
H=m.ExcPending
if H!=0{goto H
}
if l9!=0{f=h
goto a
}
if h==0{f=h
goto a
}
I= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=I+1
f=h
goto a
g: *_i32(a,uint32(l10)+4)=n
*_i32(a,uint32(l10))=18
goto h
i:o=0
if l10!=0{goto I
}
J:f=o
goto a
I: *_i32(a,uint32(l10)+4)=o
*_i32(a,uint32(l10))=14
goto J
j:p=0
goto k
l:J= *_i64(a,uint32(l5)+16)
*_i64(a,uint32(g)+16)=J
K= *_i64(a,uint32(l5)+8)
*_i64(a,uint32(g)+8)=K
L= *_i64(a,uint32(l5))
*_i64(a,uint32(g))=L
goto m
n:A= *_i32(a,uint32(l6))
*_i32(a,uint32(c)+136)=A
q=1
goto o
r:O= *_i64(a,uint32(l3)+16)
*_i64(a,uint32(b)+16)=O
goto s
t:P= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(b)+24)=P
goto u
v:Q= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(b)+32)=Q
goto w
x:R= *_i64(a,uint32(l3)+40)
*_i64(a,uint32(b)+40)=R
goto y
z:D= *_i32(a,uint32(l3)+48)
*_i32(a,uint32(b)+48)=D
goto A
B:E=int32(*_u16(a,uint32(l3)+52))
*_u16(a,uint32(b)+52)=uint16(E)
goto C
D:F=int32(*_u16(a,uint32(l3)+54))
*_u16(a,uint32(b)+54)=uint16(F)
goto E
F:G= *_i32(a,uint32(l3)+56)
*_i32(a,uint32(b)+56)=G
goto G
H:return 0
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
