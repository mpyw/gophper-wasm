//go:build !arm64 && !amd64

package p133
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p132"
"unsafe"
)
func Fn2354(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var C,au,g,av,h,aw,ax,ab,D,ay,o,az,aA,p,q,r int32
var c,E,aB,aC,aD,s,d,t,ac,ad,e,F,u,ae,aE,af int32
var G,ag,H,aF,aG,aH,I,aI,J,aJ,aK,aL,ah,K,i,ai int32
var L,aj,N,aM,O,aN,aO,aP,ak,P,al,j,Q,v,k,w int32
var x,R,am,S,aQ,an,ao,T,U,V,ap,aq,W,aR,aS,aT int32
var aU,b int32
var y,aV,aW,l,aX,aY,z,A,X,ar,aZ,as,Y,n,B,a0 int64
var a1,Z,aa,at,f int64
C=0
y=0
au=m.G0
g=au-16
m.G0=g
if l2==C{goto o
}
av= *_i32(a,uint32(l2))
h=Fn13251(m,av,8960151,9)
a=m.M
if h==0{l=y
goto g
}
aw=int32(*_u8(a,uint32(h)+8))
if aw==4{goto p
}
aW=Fn13641(m,h,0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
l=aW
g:ab=0
D=base.B2i32(h==ab)
ay= *_i32(a,uint32(l2))
o=Fn13251(m,ay,8960141,9)
a=m.M
if o==ab{p=D
z=l
A=y
q=C
goto e
}
az=int32(*_u8(a,uint32(o)+8))
if az==4{goto q
}
aY=Fn13641(m,o,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
p=D
z=l
A=aY
q=1
e:r= *_i32(a,uint32(l0))
c= *_i32(a,uint32(r)+16)
if c==0{goto r
}
*_i64(a,uint32(g)+8)=0
s=0
s:d=s+r
t=int32(*_u8(a,uint32(d+20)))
ac=t-9
if int32(1)<<(uint(ac)%32)&8388631!=0{goto t
}
ad=0
u:if ad==0{goto v
}
ag=s+1
if c!=ag{s=ag
goto s
}
H=0
aF= *(*int32)(unsafe.Add(a,_consts[0]))
if aF!=0{b=H
goto a
}
if l1&268435456!=0{goto w
}
Fn13803(m,l0)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if l1&134217728!=0{goto x
}
*_i32(a,uint32(l0)+8)=2
b=H
a:m.G0=g+16
return b
o:p=1
z=y
A=y
q=C
goto e
p:aV= *_i64(a,uint32(h))
l=aV
goto g
b:return 0
q:aX= *_i64(a,uint32(o))
p=D
z=l
A=aX
q=1
goto e
r:E=0
aB= *(*int32)(unsafe.Add(a,_consts[0]))
if aB!=0{b=E
goto a
}
if l1&268435456!=0{goto y
}
Fn13803(m,l0)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if l1&134217728!=0{goto z
}
*_i32(a,uint32(l0)+8)=2
b=E
goto a
y:Fn13803(m,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
z: *_i32(a,uint32(l0)+8)=1
b=E
goto a
h:if t==48{goto A
}
ak=0
switch t-43{case 0:P=ak
goto i
default:case 2:goto B
}
v=d+20
k=d+21
w=ak
x=t
R=d+20
j:am=ae+20
if uint32(am)<=uint32(v){goto c
}
if uint32((x-58)&255)<247{goto c
}
if 19<c-k-u{goto c
}
as=base.I64_extend_i32_u(x-48)&255
if w!=0{goto C
}
Y=as
D:if uint32(am)<=uint32(k){f=Y
goto d
}
S=k
n=Y
E:aQ=int32(*_u8(a,uint32(S)))
an=aQ-48
if 9<uint32(an&255){goto c
}
B=base.I64_extend_i32_u(an)&255
if w==0{goto F
}
a1=base.I64_div_u_s(int64(-9223372036854775807-1)-B,int64(10))
if n<0-a1{goto c
}
Z=n*10-B
G:ao=S+1
if v-R+c-u!=ao{S=ao
n=Z
goto E
}
f=Z
d:if(p^-1)&base.B2i32(f<z)!=0{goto c
}
if q&base.B2i32(A<f)==0{goto H
}
c:W=0
aR= *(*int32)(unsafe.Add(a,_consts[0]))
if aR!=0{b=W
goto a
}
if l1&268435456!=0{goto I
}
Fn13803(m,l0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if l1&134217728!=0{goto J
}
*_i32(a,uint32(l0)+8)=2
b=W
goto a
t:ad=base.B2i32(uint32(ac)<=23)
goto u
v:e=s
F=r
u= -20-r
K:ae=F+c
aE=int32(*_u8(a,uint32(ae+19)))
af=aE-9
if 23<uint32(af){goto h
}
if int32(1)<<(uint(af)%32)&8388631==0{goto h
}
G=1
e=e+G
F=F-G
u=u+G
goto K
w:Fn13803(m,l0)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
x: *_i32(a,uint32(l0)+8)=1
b=H
goto a
H:Fn13803(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=f
b=0
goto a
f:f=0
goto d
k:if T==0{goto f
}
V=U
aa=0
L:ap=int32(*_u8(a,uint32(V)))
if ap&248!=48{goto c
}
if 2305843009213693952<=uint64(aa){goto c
}
at=base.I64_extend_i32_u(ap-48)&255|aa<<3
aq=V+1
if uint32(aq)<uint32(T+U){V=aq
aa=at
goto L
}
f=at
goto d
M:if c-1!=e{goto c
}
goto f
A:I=d+21
if l1&2==0{goto l
}
aI=int32(*_u8(a,uint32(I)))
if aI|32!=120{goto l
}
if e==c-2{goto N
}
ah=d+22
K=ah
X=0
O:i=int32(*_u8(a,uint32(K)))
ai=i-48
if uint32(ai&255)<10{L=ai
goto m
}
if uint32((i-97)&255)<=5{goto P
}
if 5<uint32((i-65)&255){N=0
goto n
}
L=i-55
m:if 1152921504606846975<uint64(X){N=0
goto n
}
ar=base.I64_extend_i32_u(L)&255+X<<4
aj=K+1
if uint32(aj)<uint32(ah+(c-e-2)){K=aj
X=ar
goto O
}
*_i64(a,uint32(g+8))=ar
N=1
n:if N==0{goto c
}
aZ= *_i64(a,uint32(g)+8)
f=aZ
goto d
l:if base.I32_wrap_i64(l1)&1==0{goto M
}
aM=int32(*_u8(a,uint32(I)))
if aM|32!=111{goto Q
}
if e!=c-2{goto R
}
O=0
aN= *(*int32)(unsafe.Add(a,_consts[0]))
if aN!=0{b=O
goto a
}
if l1&268435456!=0{goto S
}
Fn13803(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if l1&134217728!=0{goto T
}
*_i32(a,uint32(l0)+8)=2
b=O
goto a
N:J=0
aJ= *(*int32)(unsafe.Add(a,_consts[0]))
if aJ!=0{b=J
goto a
}
if l1&268435456!=0{goto U
}
Fn13803(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if l1&134217728!=0{goto V
}
*_i32(a,uint32(l0)+8)=2
b=J
goto a
U:Fn13803(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
V: *_i32(a,uint32(l0)+8)=1
b=J
goto a
P:L=i-87
goto m
Q:T=e^ -1+c
U=I
goto k
R:T=c-e-2
U=d+22
goto k
S:Fn13803(m,l0)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
T: *_i32(a,uint32(l0)+8)=1
b=O
goto a
i:al=d+22
j=d+21
Q=int32(*_u8(a,uint32(j)))
if e!=c-2{v=j
k=al
w=P
x=Q
R=j
goto j
}
if Q!=48{v=j
k=al
w=P
x=Q
R=j
goto j
}
goto f
B:P=1
goto i
C:Y=0-as
goto D
F:a0=base.I64_div_u_s(B^9223372036854775806,int64(10))
if a0<n{goto c
}
Z=n*10+B
goto G
I:Fn13803(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
J: *_i32(a,uint32(l0)+8)=1
b=W
goto a
}
func Fn2511(m*base.Module,l0 int32,l1 int32){a:=m.M
var bI,b,bJ,az,bK,z,bL,A,f,bM,bN,B,bO,aA,bP,R int32
var S,aB,aC,aD,C,aE,D,aF,bQ,T,bR,U,bS,bT,bU,aG int32
var bV,bW,bX,V,bY,bZ,b0,aH,b1,W,b2,b3,b4,aI,b5,X int32
var b6,b7,b8,aJ,b9,Y,ca,cb,cc,aK,cd,j,ce,i,aL,p int32
var q,E,aM,aN,k,r,s,F,aO,l,Z,aP,aQ,G,t,H int32
var cf,u,aa,cg,g,n,I,aR,v,ab,ac,aS,ad,aT,aU,aV int32
var aW,aX,aY,aZ,ae,J,af,ch,a0,a1,ag,a2,a3,ah,a4,a5 int32
var a6,a7,a8,a9,ai,K,aj,ci,ba,bb,ak,bc,bd,al,be,bf int32
var h,o,L,w,bg,am,an,bh,ao,bi,bj,bk,bl,bm,ap,bn int32
var bo,N,aq,cj,bp,bq,ar,br,bs,as,bt,bu,bv,bw,at,bx int32
var by,O,au,ck,bz,bA,av,bB,bC,aw,bD,bE int32
var cl,cm,cn,co,bF,cp,bG,bH,ax int64
var e,x,cq,cr,cs,y,ct,ay,c,cu,P,Q,cv,cw,cx,cy float64
var d float64
bI=m.G0
b=bI-48
m.G0=b
bJ= *_i32(a,uint32(l0)+28)
if bJ!=6{goto q
}
A=l0+48
f= *(*int32)(unsafe.Add(a,_consts[1]))
bM=int32(*_u8(a,uint32(l0)+56))
if bM==8{goto r
}
T=f
s:if T!=0{goto t
}
Fn11503(m,9,1,0,18,A)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c:m.G0=b+48
return
q:az=6
Fn11502(m,az,az)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
z=0
Fn11503(m,1,z,z,z,z)
a=m.M
bL=m.ExcPending
if bL==0{goto c
}
a:return
i:V=l0+80
bY=int32(*_u8(a,uint32(l0)+88))
if bY==4{goto u
}
bZ=Fn11526(m,V,b+32,3)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ!=0{goto j
}
aH=0
Fn11503(m,9,3,aH,aH,V)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
goto c
t:bW= *_i32(a,uint32(T)+4)
Fn11503(m,3,1,bW+20,0,A)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
goto c
f:U=l0- -64
bS=int32(*_u8(a,uint32(l0)+72))
if bS==4{goto v
}
bT=Fn11526(m,U,b+40,2)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
if bT!=0{goto i
}
aG=0
Fn11503(m,9,2,aG,aG,U)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
goto c
r:if f==0{goto f
}
bN= *_i32(a,uint32(A))
B= *_i32(a,uint32(bN)+16)
if B==f{goto f
}
bO=int32(*_u8(a,uint32(f)+16))
if bO&1!=0{goto w
}
aD=B
x:C= *_i32(a,uint32(aD)+8)
aE=base.B2i32(C==f)
if C==f{D=aE
goto g
}
if C!=0{aD=C
goto x
}
D=aE
g:aF=D
y:if aF!=0{goto f
}
bQ= *(*int32)(unsafe.Add(a,_consts[1]))
T=bQ
goto s
w:aA= *_i32(a,uint32(B)+312)
if aA==0{goto z
}
bP= *_i32(a,uint32(B)+328)
R=bP
S=aA-1
A:aB= *_i32(a,uint32(R))
aC=base.B2i32(aB==f)
if aB==f{D=aC
goto g
}
if S!=0{R=R+4
S=S-1
goto A
}
D=aC
goto g
z:aF=0
goto y
v:cl= *_i64(a,uint32(U))
*_i64(a,uint32(b)+40)=cl
goto i
j:W=l0+96
b2=int32(*_u8(a,uint32(l0)+104))
if b2==4{goto B
}
b3=Fn11526(m,W,b+24,4)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if b3!=0{goto k
}
aI=0
Fn11503(m,9,4,aI,aI,W)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto c
u:cm= *_i64(a,uint32(V))
*_i64(a,uint32(b)+32)=cm
goto j
k:X=l0+112
b6=int32(*_u8(a,uint32(l0)+120))
if b6==4{goto C
}
b7=Fn11526(m,X,b+16,5)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto l
}
aJ=0
Fn11503(m,9,5,aJ,aJ,X)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
goto c
B:cn= *_i64(a,uint32(W))
*_i64(a,uint32(b)+24)=cn
goto k
l:Y=l0+128
ca=int32(*_u8(a,uint32(l0)+136))
if ca==4{goto D
}
cb=Fn11526(m,Y,b+8,6)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{goto E
}
cp= *_i64(a,uint32(b)+8)
bG=cp
F:j=base.I32_wrap_i64(bG)
ce= *_i32(a,uint32(A))
i= *_i32(a,uint32(ce-8))
aL= *_i32(a,uint32(i)+uint32(_consts[2]))
p= *_i32(a,uint32(b)+16)
q= *_i32(a,uint32(b)+32)
E=p-q
aM=31
aN=E>>(uint(aM)%32)
k=E^aN-aN
e=base.F64_convert_i32_u(k)
r= *_i32(a,uint32(b)+24)
s= *_i32(a,uint32(b)+40)
F=r-s
aO=F>>(uint(aM)%32)
l=F^aO-aO
x=base.F64_convert_i32_u(l)
if base.F64_eq(x,x)&base.F64_eq(e,e)==0{goto G
}
bH=base.I64_reinterpret_f64(x)
Z=base.I32_wrap_i64(int64(uint64(bH)>>32))
aP=base.I32_wrap_i64(bH)
if Z-1072693248|aP==0{goto H
}
aQ=int32(uint32(Z)>>30)&2
ax=base.I64_reinterpret_f64(e)
G=aQ|base.I32_wrap_i64(int64(uint64(ax)>>63))
t=base.I32_wrap_i64(int64(uint64(ax)>>32))&2147483647
if t|base.I32_wrap_i64(ax)==0{goto I
}
H=Z&2147483647
if H|aP==0{goto J
}
if H!=2146435072{goto K
}
if t!=2146435072{goto L
}
cr= *_f64(a,uint32(G<<3)+uint32(_consts[3]))
c=cr
b:cf=m.G0
u=cf-16
m.G0=u
aa=base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c))>>32))&2147483647
if uint32(aa)<=1072243195{goto M
}
if 2146435072<=uint32(aa){goto N
}
cg=Fn37864(m,c,u)
a=m.M
P= *_f64(a,uint32(u)+8)
Q= *_f64(a,uint32(u))
switch cg&3-1{case 0:goto O
case 1:goto P
case 2:goto Q
default:}
cv=Fn37865(m,Q,P,1)
a=m.M
d=cv
e:m.G0=u+16
if uint32(k)<=uint32(l){goto R
}
if base.F64_ne(d,float64(0))!=0{goto S
}
h=1
T:if q<=p{goto U
}
o=p
L=r
w=q
bg=0-F
V:am=l<<1
an=base.I32_div_s(h,int32(-2))
if 0<h{goto W
}
X:bj=(l-k)<<1
bk=am-k
if bg<=0{goto Y
}
if w<=o{goto d
}
bv=1
bw=o
at=bv
bx=bv
by=L
O=bk
Z:au=bw+1
ck=base.B2i32(0<=O)
bz=by+ck
if 0<=O{goto aa
}
bA=am
ab:av=bx+1
bB=base.B2i32(av==4)
if at==bB{goto m
}
if h<=0{goto m
}
bC=bz+an
aw=bC
ac:Fn2721(m,i,aw,au,j)
a=m.M
bD=aw+1
if bD<bC+h{aw=bD
goto ac
}
m:if av==4{goto ad
}
bE=av
ae:if au!=w{bw=au
at=at^bB
bx=bE
by=bz
O=O+bA
goto Z
}
d: *_i32(a,uint32(l1)+8)=3
goto c
C:co= *_i64(a,uint32(X))
*_i64(a,uint32(b)+16)=co
goto l
D:bF= *_i64(a,uint32(Y))
*_i64(a,uint32(b)+8)=bF
bG=bF
goto F
E:aK=0
Fn11503(m,9,6,aK,aK,Y)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto c
G:c=base.F64_add(e,x)
goto b
H:cq=Fn37860(m,e)
a=m.M
c=cq
goto b
h:c=ay
goto b
L:ct= *_f64(a,uint32(G<<3)+uint32(_consts[4]))
ay=ct
goto h
K:if base.B2i32(t!=2146435072)&base.B2i32(uint32(t)<=uint32(H+67108864))==0{goto af
}
if aQ!=0{goto ag
}
ah:cs=Fn37860(m,base.F64_abs(base.F64_div(e,x)))
a=m.M
y=cs
ai:switch G-1{case 0:goto aj
case 1:goto ak
case 2:goto al
default:ay=y
goto h
}
am:c=float64(-3.141592653589793)
goto b
an:c=float64(3.141592653589793)
goto b
I:switch G-2{case 0:goto an
case 1:goto am
default:ay=e
goto h
}
J:c=base.F64_copysign(float64(1.5707963267948966),e)
goto b
af:c=base.F64_copysign(float64(1.5707963267948966),e)
goto b
ag:if uint32(t+67108864)<uint32(H){y=float64(0)
goto ai
}
goto ah
al:c=base.F64_add(base.F64_add(y,float64(-1.2246467991473532e-16)),float64(-3.141592653589793))
goto b
ak:c=base.F64_sub(float64(3.141592653589793),base.F64_add(y,float64(-1.2246467991473532e-16)))
goto b
aj:c=base.F64_neg(y)
goto b
M:if uint32(aa)<1045430272{d=c
goto e
}
cu=Fn37865(m,c,float64(0),0)
a=m.M
d=cu
goto e
N:d=base.F64_sub(c,c)
goto e
Q:cy=Fn37863(m,Q,P)
a=m.M
d=base.F64_neg(cy)
goto e
P:cx=Fn37865(m,Q,P,1)
a=m.M
d=base.F64_neg(cx)
goto e
O:cw=Fn37863(m,Q,P)
a=m.M
d=cw
goto e
R:if base.F64_ne(d,float64(0))!=0{goto ao
}
g=1
ap:if s<=r{goto aq
}
n=r
I=p
aR=0-E
v=s
ar:ab=k<<1
ac=base.I32_div_s(g,int32(-2))
if 0<g{goto as
}
at:aU=(k-l)<<1
aV=ab-l
if aR<=0{goto au
}
if v<=n{goto d
}
a6=1
a7=n
a8=I
a9=a6
ai=a6
K=aV
av:aj=a7+1
ci=base.B2i32(0<=K)
ba=a8+ci
if 0<=K{goto aw
}
bb=ab
ax:ak=a9+1
bc=base.B2i32(ak==4)
if ai==bc{goto n
}
if g<=0{goto n
}
bd=ba+ac
al=bd
ay:Fn2721(m,i,aj,al,j)
a=m.M
be=al+1
if be<bd+g{al=be
goto ay
}
n:if ak==4{goto az
}
bf=ak
aA:if aj!=v{a7=aj
a8=ba
a9=bf
ai=ai^bc
K=K+bb
goto av
}
goto d
ao:g=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aL),d))
goto ap
aq:n=s
I=q
aR=E
v=r
goto ar
as:aS=I+ac
ad=aS
aB:Fn2721(m,i,n,ad,j)
a=m.M
aT=ad+1
if aT<aS+g{ad=aT
goto aB
}
goto at
au:if v<=n{goto d
}
aW=1
aX=n
aY=I
aZ=aW
ae=aW
J=aV
aC:af=aX+1
ch=base.B2i32(0<=J)
a0=aY-ch
if 0<=J{goto aD
}
a1=ab
aE:ag=aZ+1
a2=base.B2i32(ag==4)
if ae==a2{goto o
}
if g<=0{goto o
}
a3=a0+ac
ah=a3
aF:Fn2721(m,i,af,ah,j)
a=m.M
a4=ah+1
if a4<a3+g{ah=a4
goto aF
}
o:if ag==4{goto aG
}
a5=ag
aH:if af!=v{aX=af
aY=a0
aZ=a5
ae=ae^a2
J=J+a1
goto aC
}
goto d
aD:a1=aU
goto aE
aG:a5=0
goto aH
aw:bb=aU
goto ax
az:bf=0
goto aA
S:h=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(aL),d))
goto T
U:o=q
L=s
w=p
bg=F
goto V
W:bh=L+an
ao=bh
aI:Fn2721(m,i,ao,o,j)
a=m.M
bi=ao+1
if bi<bh+h{ao=bi
goto aI
}
goto X
Y:if w<=o{goto d
}
bl=1
bm=o
ap=bl
bn=bl
bo=L
N=bk
aJ:aq=bm+1
cj=base.B2i32(0<=N)
bp=bo-cj
if 0<=N{goto aK
}
bq=am
aL:ar=bn+1
br=base.B2i32(ar==4)
if ap==br{goto p
}
if h<=0{goto p
}
bs=bp+an
as=bs
aM:Fn2721(m,i,as,aq,j)
a=m.M
bt=as+1
if bt<bs+h{as=bt
goto aM
}
p:if ar==4{goto aN
}
bu=ar
aO:if aq!=w{bm=aq
ap=ap^br
bn=bu
bo=bp
N=N+bq
goto aJ
}
goto d
aK:bq=bj
goto aL
aN:bu=0
goto aO
aa:bA=bj
goto ab
ad:bE=0
goto ae
}
func Fn3310(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,am,an,ao,b,l,ap,aq,ar,as,E,F,at,au,av,t int32
var u,aw,G,H,ax,I,J,ay,az,d,K,aA,i,aB,g,o int32
var e,v,aC,c,aD,L,n,aE,f,aF,aG,w,aH,aI,aJ,aK int32
var N,O,aL,aM,aN,aO,P,Q,aP,aQ,aR,j,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,x,ba int32
var y,bb,R,S,bc,bd,be,T,U,V,k,bf,bg,p,bh,bi int32
var bj,z,W,X,bk,Y,Z,aa,bl,bm,bn,bo,bp,bq,q,br int32
var bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH int32
var A,bI,bJ,bK,bL,bM,bN,bO,ab,ac,bP,bQ,bR,bS,bT,bU int32
var bV,bW,bX,bY,bZ,B,b0,b1,h,b2,b3,b4,b5,ad,ae,b6 int32
var b7,r,b8,C,b9,af,D,ca,cb,cc,cd,ce,ag,cf,cg,ah int32
var ch int32
var ai,ci,aj,cj,ck,ak,cl,cm int64
var al float64
_,_,_,_,_,_=aE,aJ,bo,bN,b6,cf
s=0
am=m.G0
an=m.G4
if am-an<65536{goto m
}
ao=m.G0
b=ao-160
m.G0=b
l=0
*_u8(a,uint32(b)+159)=uint8(l)
*_i64(a,uint32(b)+144)=2
*_i32(a,uint32(b)+140)=l
*_i32(a,uint32(b)+136)=l
*_i32(a,uint32(b)+132)=l
Fn3096(m,l)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+28)
ar=int32(*_u8(a,uint32(l0)+24))
as= *(*int32)(unsafe.Add(a,_consts[5]))
*_i32(a,uint32(b)+4)=as
E=16
*_i32(a,uint32(b+E))=b+140
*_i32(a,uint32(b+20))=b+136
*_i32(a,uint32(b))=b+132
*_i32(a,uint32(b)+8)=b+159
*_i32(a,uint32(b)+12)=b+144
if ar==8{goto n
}
F=0
o:at=Fn11539(m,aq,F,9600114,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at== -1{goto d
}
av= *_i32(a,uint32(b)+132)
t= *_i32(a,uint32(av))
u=t-16
Fn3096(m,u)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G=t-8
H= *_i32(a,uint32(G))
if H!=0{goto p
}
ah=0
Fn13876(m,ah,8927173,ah)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d:m.G0=b+160
return
m:base.Wasm_trap_unreachable()
for{}
a:return
n:F=l0+E
goto o
p:ai= *_i64(a,uint32(b)+144)
if 8<=uint64(ai-1){goto q
}
I= *_i32(a,uint32(b)+140)
if I==0{goto r
}
d=H
K=I
aj=ai
s:aA=2
*_u16(a,uint32(b)+72)=uint16(aA)
*_i32(a,uint32(b)+68)=26254004
i=int32(*_i8(a,uint32(b)+159))
Fn34412(m,b+32,K)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
g=base.I32_wrap_i64(aj)
o=b+32
e=b+68
v=0
aC=m.G0
c=aC-96
m.G0=c
*_i32(a,uint32(c)+84)=v
aD=m.G0
L=16
n=aD-L
m.G0=n
aE=Fn37732(m,n)
a=m.M
cj= *_i64(a,uint32(n))
ck= *_i64(a,uint32(n)+8)
m.G0=n+L
ak=1000
cl=base.I64_div_s(ck,ak)
al=base.F64_convert_i64_s(cj*ak+cl)
*_i32(a,uint32(c)+80)=0
if 8<uint32(g){goto e
}
if int32(1)<<(uint(g)%32)&280==0{goto e
}
f=Fn33608(m,o,c+84)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(c)+84)
if aG<=0{goto t
}
P=int32(*_u16(a,uint32(e)+4))
if P&1!=0{goto u
}
Q=P&30
v: *_u16(a,uint32(e)+4)=uint16(Q)
if f==0{goto b
}
aP= *_i32(a,uint32(f))
aQ= *_i32(a,uint32(aP)+4)
m.T0[aQ].(func(*base.Module,int32))(m,f)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:m.G0=c+96
b6=Fn34397(m,b+32)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
r=int32(*_i16(a,uint32(b)+72))
if r&17!=0{C=0
goto f
}
if r&2!=0{C=b+74
goto f
}
b8= *_i32(a,uint32(b)+84)
C=b8
f:b9= *_i32(a,uint32(b)+76)
if r<0{goto w
}
af=r>>5
x:D=t-12
ca=Fn3090(m,C,af,D)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc= *_i32(a,uint32(D))
*(*int32)(unsafe.Add(a,_consts[6]))=cc
cd= *_i32(a,uint32(D))
if 0<cd{goto y
}
*_i32(a,uint32(l1))=ca
ag=262
z: *_i32(a,uint32(l1)+8)=ag
cf=Fn35521(m,b+68)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
goto d
q:Fn3102(m,u,1,8917365)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
r:J=Fn3107(m)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(b)+140)=J
ci= *_i64(a,uint32(b)+144)
az= *_i32(a,uint32(G))
d=az
K=J
aj=ci
goto s
c:b2= *_i32(a,uint32(h))
b3= *_i32(a,uint32(b2)+4)
m.T0[b3].(func(*base.Module,int32))(m,h)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
b5= *_i32(a,uint32(c)+84)
if b5<=0{goto b
}
ad=int32(*_u16(a,uint32(e)+4))
if ad&1!=0{goto A
}
ae=ad&30
B: *_u16(a,uint32(e)+4)=uint16(ae)
goto b
g:if g==3{goto C
}
Fn33613(m,f,B,e,c+84)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
h=f
goto c
D:bS= *_i32(a,uint32(d))
bT= *_i32(a,uint32(bS)+32)
bU=m.T0[bT].(func(*base.Module,int32)int32)(m,d)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(d))
bX= *_i32(a,uint32(bW)+52)
bY=m.T0[bX].(func(*base.Module,int32)int32)(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
B=bU+bY
goto g
h:k=Fn33672(m,o,c+84)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg= *_i32(a,uint32(c)+84)
if bg<=0{goto E
}
ab=int32(*_u16(a,uint32(e)+4))
if ab&1!=0{goto F
}
ac=ab&30
G: *_u16(a,uint32(e)+4)=uint16(ac)
if k==0{goto b
}
bP= *_i32(a,uint32(k))
bQ= *_i32(a,uint32(bP)+4)
m.T0[bQ].(func(*base.Module,int32))(m,k)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
goto b
H:if i!=0{goto I
}
U=2
J:V=U
goto h
i:base.Wasm_trap_unreachable()
for{}
e:if uint32(g-5)<=1{goto K
}
switch g-1{case 0,6:goto L
case 1:goto H
default:goto i
}
t:switch g-3{case 0:goto M
case 1:goto N
default:goto i
case 5:w=v
}
j:aH= *_i32(a,uint32(f))
aI= *_i32(a,uint32(aH)+32)
aJ=m.T0[aI].(func(*base.Module,int32,int32,int32,float64,int32,int32)int32)(m,f,w,d,al,e,c+80)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
N= *_i32(a,uint32(c)+80)
if N==1{goto O
}
O=0
P:if O!=0{goto D
}
if i!=0{h=f
goto c
}
if N!=2{h=f
goto c
}
aL= *_i32(a,uint32(d))
aM= *_i32(a,uint32(aL)+32)
aN=m.T0[aM].(func(*base.Module,int32)int32)(m,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
B=aN
goto g
N:w=1
goto j
M:w=2
goto j
O:O=i
goto P
u:Q=2
goto v
K:j=Fn33608(m,o,c+84)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(c)+84)
if aT<=0{goto Q
}
R=int32(*_u16(a,uint32(e)+4))
if R&1!=0{goto R
}
S=R&30
S: *_u16(a,uint32(e)+4)=uint16(S)
if j==0{goto b
}
bc= *_i32(a,uint32(j))
bd= *_i32(a,uint32(bc)+4)
m.T0[bd].(func(*base.Module,int32))(m,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
Q:if i==0{goto k
}
aU= *_i32(a,uint32(d))
aV= *_i32(a,uint32(aU)+36)
aW=m.T0[aV].(func(*base.Module,int32)int32)(m,d)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto k
}
aY= *_i32(a,uint32(d))
aZ= *_i32(a,uint32(aY)+32)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2= *_i32(a,uint32(d))
a3= *_i32(a,uint32(a2)+52)
a4=m.T0[a3].(func(*base.Module,int32)int32)(m,d)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
x=a0+a4
T:if g==6{goto U
}
y=0
Fn33612(m,x,1,y,y,y,e,c+84)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
h=j
goto c
k:a6= *_i32(a,uint32(d))
a7= *_i32(a,uint32(a6)+32)
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
x=a8
goto T
U:Fn33613(m,j,x,e,c+84)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
h=j
goto c
R:S=2
goto S
L:if i!=0{goto V
}
T=16
W:V=T
goto h
V:T=32
goto W
I:U=4
goto J
E:p=Fn34197(m,d)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=2
*_u16(a,uint32(c)+20)=uint16(bi)
*_i32(a,uint32(c)+16)=26254004
if p!=0{goto X
}
Z=v
aa=s
Y: *_i32(a,uint32(c)+92)=aa
*_i32(a,uint32(c)+88)=Z
cm= *_i64(a,uint32(c)+88)
*_i64(a,uint32(c)+8)=cm
Fn35561(m,c+16,c+8)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(k))
bn= *_i32(a,uint32(bm)+48)
bo=m.T0[bn].(func(*base.Module,int32,int32,int32,float64,int32)int32)(m,k,c+16,V,al,e)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=int32(*_u16(a,uint32(e)+4))
if uint32(bq)<=31{goto Z
}
aa:bN=Fn35521(m,c+16)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
h=k
goto c
X:bj=int32(*_u16(a,uint32(p)))
if bj!=0{goto ab
}
Y=s
ac:Z=p
aa=Y
goto Y
ab:z=p+2
W=s
ad:X=W+1
bk=int32(*_u16(a,uint32(z)))
if bk!=0{z=z+2
W=X
goto ad
}
Y=X
goto ac
Z:q=Fn33608(m,o,c+84)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if i==0{goto l
}
bs= *_i32(a,uint32(d))
bt= *_i32(a,uint32(bs)+36)
bu=m.T0[bt].(func(*base.Module,int32)int32)(m,d)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto l
}
bw= *_i32(a,uint32(d))
bx= *_i32(a,uint32(bw)+32)
by=m.T0[bx].(func(*base.Module,int32)int32)(m,d)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(d))
bB= *_i32(a,uint32(bA)+52)
bC=m.T0[bB].(func(*base.Module,int32)int32)(m,d)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
A=by+bC
ae:if g==2{goto af
}
Fn33614(m,q,A,e,c+84)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
ag:bK= *_i32(a,uint32(q))
bL= *_i32(a,uint32(bK)+4)
m.T0[bL].(func(*base.Module,int32))(m,q)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
goto aa
l:bE= *_i32(a,uint32(d))
bF= *_i32(a,uint32(bE)+32)
bG=m.T0[bF].(func(*base.Module,int32)int32)(m,d)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
A=bG
goto ae
af:Fn33613(m,q,A,e,c+84)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto ag
F:ac=2
goto G
C:Fn33614(m,f,B,e,c+84)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
h=f
goto c
A:ae=2
goto B
w:af=b9
goto x
y:Fn3104(m,u,9383091)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
ag=2
goto z
}
func Fn4248(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aP,ab,aQ,aR,aS,n,C,e,o,ac,ad,p,b,aT,ae,D int32
var af,f,E,ag,q,aU,ah,aV,ai,F,aj,aW,c,aX,ak,aY int32
var G,aZ,al,a0,a1,a2,a3,am,H,an,ao,g,I,ap,r,a4 int32
var aq,a5,ar,J,s,d,t,h,i,K,as,u,a6,at,a7,L int32
var au,j,N,av,v,a8,aw,a9,O,ax,ay,w,az,P,ba,aA int32
var aB,bb,aC,bc,aD,bd,be,bf,aE,Q,aF,k,R,aG,x,bg int32
var aH,bh,aI,S,y,aJ,T,aK,z,bi,A,bj,bk,bl,bm,U int32
var V,bn,W,X,aL,Y,l,Z,aM,B,bo,aN,bp,aO,aa int32
_=ba
aP= *_i32(a,uint32(l0)+32)
ab= *_i32(a,uint32(aP)+28)
aQ= *_i32(a,uint32(ab)+8)
if aQ!=0{goto b
}
aR=int32(*_u8(a,uint32(l0)+128))
if aR!=0{goto b
}
*_i32(a,uint32(ab)+8)=l1
aS= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=aS
b: *_i32(a,uint32(l0)+76)=l1
n=l1
d:C=n+4
if uint32(l2)<uint32(C){p=n
goto e
}
e= *_i32(a,uint32(n))
o=16843009
ac=(e^572662306-o|(e^640034342-o|(e^218959117-o|(e-o))))&(e^ -1)& -2139062144
if ac==0{n=C
goto d
}
ad=16843009
p=C+int32(uint32((ac-1)&ad*ad)>>24)-5
e:if l2!=p{goto f
}
W=l1
X=p
g:aL= *_i32(a,uint32(l0)+72)
Y= *_i32(a,uint32(l0)+68)
l=X-W
if uint32(aL)<uint32(Y+l){goto h
}
aO=W
aa=Y
i:if l!=0{goto j
}
k: *_i32(a,uint32(l0)+68)=l+aa
return X
l: *_i32(a,uint32(l0)+124)=2
return l2
m: *_i32(a,uint32(l0)+124)=2
return l2
n: *_i32(a,uint32(l0)+124)=2
return l2
o: *_i32(a,uint32(l0)+124)=2
return l2
p: *_i32(a,uint32(l0)+124)=2
return l2
q: *_i32(a,uint32(l0)+124)=2
return l2
r: *_i32(a,uint32(l0)+124)=2
return l2
f:b=p
s:aT=int32(*_u8(a,uint32(b)))
switch aT{case 0:goto t
default:U=b
case 13:goto u
case 34:goto v
case 38:goto w
}
c:V=U+1
if V!=l2{b=V
goto s
}
bn= *_i32(a,uint32(l0)+76)
W=bn
X=V
goto g
t:bb=int32(*_u8(a,uint32(l0)+128))
if bb==1{goto x
}
aE= *_i32(a,uint32(l0)+72)
Q= *_i32(a,uint32(l0)+68)
aF= *_i32(a,uint32(l0)+76)
k=b-aF
if uint32(aE)<uint32(Q+k){goto y
}
aI=aF
S=Q
z:if k!=0{goto A
}
B: *_i32(a,uint32(l0)+76)=b+1
y=k+S
*_i32(a,uint32(l0)+68)=y
aJ= *_i32(a,uint32(l0)+72)
if uint32(aJ)<uint32(y+3){goto C
}
A=y
D:bj=int32(*(*uint8)(unsafe.Add(a,_consts[7])))
*_u8(a,uint32(A)+2)=uint8(bj)
bk=int32(*(*uint16)(unsafe.Add(a,_consts[8])))
*_u16(a,uint32(A))=uint16(bk)
*_i32(a,uint32(l0)+68)=A+3
bl= *_i32(a,uint32(l0)+44)
Fn3912(m,bl,b,45)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
U=b
goto c
u:s= *_i32(a,uint32(l0)+72)
d= *_i32(a,uint32(l0)+68)
t= *_i32(a,uint32(l0)+76)
h=b+1
if uint32(l2)<=uint32(h){goto E
}
j=h-t
if uint32(s)<uint32(d+j){goto F
}
O=d
ax=t
G:if j!=0{goto H
}
I:ay=j+O
*_i32(a,uint32(l0)+68)=ay
w=10
*_u8(a,uint32(ay-1))=uint8(w)
az=b+2
*_i32(a,uint32(l0)+76)=az
P=int32(*_u8(a,uint32(b)+1))
ba=base.B2i32(P==w)
if P==w{goto J
}
aA=h
K: *_i32(a,uint32(l0)+76)=aA
if P==w{goto L
}
aB=b
M:U=aB
goto c
w:am= *_i32(a,uint32(l0)+72)
H= *_i32(a,uint32(l0)+68)
an=b+1
ao= *_i32(a,uint32(l0)+76)
g=an-ao
if uint32(am)<uint32(H+g){goto N
}
ar=ao
J=H
O:if g!=0{goto P
}
Q: *_i32(a,uint32(l0)+4)=3161
*_i32(a,uint32(l0))=3178
*_i32(a,uint32(l0)+68)=g+J
return an
v:ae= *_i32(a,uint32(l0)+72)
D= *_i32(a,uint32(l0)+68)
af= *_i32(a,uint32(l0)+76)
f=b-af
if uint32(ae)<uint32(D+f){goto R
}
ai=af
F=D
S:if f!=0{goto T
}
U:aj=f+F
*_i32(a,uint32(l0)+68)=aj
aW= *_i32(a,uint32(l0)+32)
c= *_i32(a,uint32(aW)+28)
*_i32(a,uint32(c)+12)=b
aX= *_i32(a,uint32(l0)+64)
ak=aj-aX
*_i32(a,uint32(c)+24)=ak
aY= *_i32(a,uint32(l0)+24)
G=Fn3779(m,aY,ak+1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(c)+20)=G
if G==0{goto V
}
al= *_i32(a,uint32(c)+24)
if al!=0{goto W
}
X:a1= *_i32(a,uint32(c)+20)
a2= *_i32(a,uint32(c)+24)
a3=0
*_u8(a,uint32(a1+a2))=uint8(a3)
*_i32(a,uint32(l0))=3177
return b+1
R:E= *_i32(a,uint32(l0)+64)
ag=f+ae-E+4096
q=Fn4328(m,E,ag)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(l0)+64)=q
if q==0{goto r
}
*_i32(a,uint32(l0)+72)=q+ag
ah=q+(D-E)
*_i32(a,uint32(l0)+68)=ah
aV= *_i32(a,uint32(l0)+76)
ai=aV
F=ah
goto S
a:return 0
T:base.MemoryCopy(m,F,ai,f)
goto U
V: *_i32(a,uint32(l0)+124)=2
return l2
W:a0= *_i32(a,uint32(l0)+64)
base.MemoryCopy(m,G,a0,al)
goto X
N:I= *_i32(a,uint32(l0)+64)
ap=g+am-I+4096
r=Fn4328(m,I,ap)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l0)+64)=r
if r==0{goto q
}
*_i32(a,uint32(l0)+72)=r+ap
aq=r+(H-I)
*_i32(a,uint32(l0)+68)=aq
a5= *_i32(a,uint32(l0)+76)
ar=a5
J=aq
goto O
P:base.MemoryCopy(m,J,ar,g)
goto Q
E:i=b-t
if uint32(s)<uint32(d+i){goto Y
}
L=d
au=t
Z:if i!=0{goto aa
}
ab: *_i32(a,uint32(l0)+4)=3161
*_i32(a,uint32(l0))=3097
*_i32(a,uint32(l0)+68)=L+i
return h
Y:K= *_i32(a,uint32(l0)+64)
as=i+s-K+4096
u=Fn4328(m,K,as)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0)+64)=u
if u==0{goto p
}
*_i32(a,uint32(l0)+72)=u+as
at=u+(d-K)
*_i32(a,uint32(l0)+68)=at
a7= *_i32(a,uint32(l0)+76)
L=at
au=a7
goto Z
aa:base.MemoryCopy(m,L,au,i)
goto ab
F:N= *_i32(a,uint32(l0)+64)
av=j+s-N+4096
v=Fn4328(m,N,av)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
*_i32(a,uint32(l0)+64)=v
if v==0{goto o
}
*_i32(a,uint32(l0)+72)=v+av
aw=v+(d-N)
*_i32(a,uint32(l0)+68)=aw
a9= *_i32(a,uint32(l0)+76)
O=aw
ax=a9
goto G
H:base.MemoryCopy(m,O,ax,j)
goto I
J:aA=az
goto K
L:aB=h
goto M
x:aC= *_i32(a,uint32(l0)+80)
bc= *_i32(a,uint32(l0)+32)
aD= *_i32(a,uint32(bc)+28)
bd= *_i32(a,uint32(aD)+8)
if bd!=0{goto ac
}
ad:be= *_i32(a,uint32(l0)+44)
Fn3912(m,be,aC,16)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
return l2
ac: *_i32(a,uint32(aD)+12)=aC
goto ad
y:R= *_i32(a,uint32(l0)+64)
aG=k+aE-R+4096
x=Fn4328(m,R,aG)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l0)+64)=x
if x==0{goto n
}
*_i32(a,uint32(l0)+72)=x+aG
aH=x+(Q-R)
*_i32(a,uint32(l0)+68)=aH
bh= *_i32(a,uint32(l0)+76)
aI=bh
S=aH
goto z
A:base.MemoryCopy(m,S,aI,k)
goto B
C:T= *_i32(a,uint32(l0)+64)
aK=aJ-T+4099
z=Fn4328(m,T,aK)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+64)=z
if z==0{goto m
}
*_i32(a,uint32(l0)+72)=z+aK
A=z+(y-T)
goto D
h:Z= *_i32(a,uint32(l0)+64)
aM=l+aL-Z+4096
B=Fn4328(m,Z,aM)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l0)+64)=B
if B==0{goto l
}
*_i32(a,uint32(l0)+72)=B+aM
aN=B+(Y-Z)
*_i32(a,uint32(l0)+68)=aN
bp= *_i32(a,uint32(l0)+76)
aO=bp
aa=aN
goto i
j:base.MemoryCopy(m,aa,aO,l)
goto k
}
func Fn4566(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var z,A,ak,al,am,an,ao,ap,J,a6,a7,aq,ar,as,at,au int32
var av,e,f,K,b,d,g,aw,a8,j,i,a9,ba,bb,bc,o int32
var ax,ay,L,bd,az,aA,N,O,aB,aC,h,c,aD,P,p,q int32
var be,aE,bf,r,Q,R,S,aF,s,bg,bh,T,U,aG,bi,bj int32
var k,aH,V,W,aI,X,aJ,Y,Z,bk,l,aa,ab,aK,ac,aL int32
var ad,ae,bl,t,u,v,n,bm,B,C,aM,aN,aO,aP,aQ,aR int32
var af,bn,bo,aS,aT,ag,D,w,aU,aV,bp,ah,aW,ai,aX,aY int32
var aZ,a0,a1,a2,aj,bq,br,a3,a4,E,a5,F,G,H,I,x int32
var y int32
z= *_i32(a,uint32(l2)+4)
A= *_i32(a,uint32(l2))
if uint32(z-A)<uint32(l1){goto p
}
as=A
at=z
q:au= *_i32(a,uint32(l2)+8)
if au!=0{goto r
}
av=0
s:e=l0
f=l1
K=av
b=au
d=as
g=at
k:if K==0{goto t
}
if uint32(b-12363)<9{goto c
}
if b==230{goto c
}
if uint32(b-596)<150{goto c
}
if b==12791{goto c
}
if 29<uint32(b-12459){h=e
c=f
goto l
}
c:j=22927152
i=3
u:a9=int32(*_u16(a,uint32(j)))
if a9==b{goto v
}
if i==27{h=e
c=f
goto l
}
ba=int32(*_u16(a,uint32(j+4)))
if b==ba{goto w
}
bb=int32(*_u16(a,uint32(j+8)))
if bb!=b{goto x
}
o=i-1
f:if f==0{goto y
}
ax= *_i32(a,uint32(e))
ay=2
L=o+(base.B2i32(b==596)|base.B2i32(b==652)|base.B2i32(uint32(b-601)<uint32(ay)))&base.B2i32(ax==769)
bd=int32(*_u16(a,uint32(L<<(uint(ay)%32))+uint32(_consts[9])))
if ax==bd{goto z
}
az=L
A:N=e
O=f
aB=az<<1+22951104
B:aC=int32(*_u16(a,uint32(aB)))
if aC!=0{u=N
v=O
n=aC
goto g
}
h=N
c=O
l:aD=0
if uint32(b)<=1119{p=aD
q=aD
goto d
}
P=0
if uint32(b)<12288{r=P
goto m
}
if uint32(b)<12544{p=1
q= -12288
goto d
}
if uint32(b)<19968{r=P
goto m
}
if uint32(b)<40960{p=2
q= -19968
goto d
}
if 65280<=uint32(b){goto C
}
if uint32(b-64107)<4294967204{goto n
}
p=4
q= -64015
d:be= *_i32(a,uint32(p<<2)+uint32(_consts[10]))
aE=1
bf=int32(*_u16(a,uint32(be+q<<(uint(aE)%32)+b<<(uint(aE)%32))))
r=bf
m:if 12287<uint32(b-7680){l=r
goto a
}
if r!=0{l=r
goto a
}
Q=408
R=0
D:S=Q+R
aF=1
s=S>>(uint(aF)%32)
bg=int32(*_u16(a,uint32(S&2147483646<<(uint(aF)%32))+uint32(_consts[11])))
if uint32(b)<uint32(bg){goto E
}
bh=int32(*_u16(a,uint32(S<<1|2)+uint32(_consts[11])))
if uint32(b&65535)<=uint32(bh){goto F
}
T=Q
U=s+1
G:if U<=T{Q=T
R=U
goto D
}
k=0
h:if 42663<uint32(b-131083){l=k
goto a
}
if k!=0{l=k
goto a
}
aH=b-131072
V=302
W=0
H:aI=V+W
X=int32(uint32(aI)>>1)
aJ=int32(*_u16(a,uint32(aI&-2)+uint32(_consts[12])))
if aH<aJ{goto I
}
if uint32(aH)<=uint32(aJ){goto J
}
Y=V
Z=X+1
K:if Z<=Y{V=Y
W=Z
goto H
}
n:switch b-65093{case 0:ag=h
D=c
w=9022
goto i
case 1:goto L
default:}
if 191<uint32(b-63773){t=0
goto o
}
aa=6
ab=0
M:aK=aa+ab
ac=int32(uint32(aK)>>1)
aL=int32(*_u16(a,uint32(aK&-2)+uint32(_consts[13])))
if b<aL{goto N
}
if uint32(b)<=uint32(aL){goto O
}
ad=aa
ae=ac+1
P:if ae<=ad{aa=ad
ab=ae
goto M
}
t=0
o:if b==0{u=h
v=c
n=t
goto g
}
if t==0{goto Q
}
u=h
v=c
n=t
g:if 255<uint32(n){ag=u
D=v
w=n
goto i
}
*_u8(a,uint32(d))=uint8(n)
F=u
G=v
H=d+1
I=g
j:e=F
f=G
K=0
d=H
g=I
goto k
b: *_i32(a,uint32(l2)+4)=y
*_i32(a,uint32(l2))=x
return
p:ak= *_i32(a,uint32(l2)+24)
al=1
am=z-ak-20
an=int32(uint32(am)>>(uint(al)%32))
if uint32(l1)<uint32(an){goto R
}
ao=l1
S:ap=ao+am
J=Fn11479(m,ak,al,ap,21)
a=m.M
a6=m.ExcPending
if a6!=0{goto e
}
if J==0{x=A
y=z
goto b
}
a7= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=J
aq=20
ar=J+aq
as=ar+(A-a7)-aq
at=ap+ar
goto q
R:ao=an
goto S
e:return
T:av=1
goto s
r: *_i32(a,uint32(l2)+8)=0
goto T
t:if f==0{x=d
y=g
goto b
}
aw=1
a8= *_i32(a,uint32(e))
e=e+4
f=f-aw
K=aw
b=a8
goto k
U: *_i32(a,uint32(l2)+8)=b
x=d
y=g
goto b
i:aU=int32(uint32(w)>>8)&255
if uint32(aU)<95{goto V
}
aV=177
W:bp=int32(uint32(aU+511)>>1)+aV
ah=w&255
if w&256!=0{goto X
}
aW=ah+126
Y:ai=D+2
if uint32(g-d)<uint32(ai){goto Z
}
E=d
a5=g
aa: *_u8(a,uint32(E)+1)=uint8(aW)
*_u8(a,uint32(E))=uint8(bp)
F=ag
G=D
H=E+2
I=a5
goto j
L:ag=h
D=c
w=9021
goto i
Q: *_i32(a,uint32(l2)+4)=g
*_i32(a,uint32(l2))=d
Fn4757(m,b,3347,l2)
a=m.M
bm=m.ExcPending
if bm!=0{goto e
}
B= *_i32(a,uint32(l2)+4)
C= *_i32(a,uint32(l2))
if uint32(c)<=uint32(B-C){F=h
G=c
H=C
I=B
goto j
}
aM= *_i32(a,uint32(l2)+24)
aN=1
aO=B-aM-20
aP=int32(uint32(aO)>>(uint(aN)%32))
if uint32(c)<uint32(aP){goto ab
}
aQ=c
ac:aR=aQ+aO
af=Fn11479(m,aM,aN,aR,21)
a=m.M
bn=m.ExcPending
if bn!=0{goto e
}
if af==0{x=C
y=B
goto b
}
bo= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=af
aS=20
aT=af+aS
F=h
G=c
H=aT+(C-bo)-aS
I=aT+aR
goto j
w:o=i-2
goto f
v:o=i-3
goto f
x:bc=int32(*_u16(a,uint32(j+12)))
if b==bc{o=i
goto f
}
j=j+16
i=i+4
goto u
z:aA=1
N=e+4
O=f-aA
aB=L<<(uint(aA)%32)+22927088
goto B
y:if l3==0{goto U
}
az=o
goto A
a:if l!=0{u=h
v=c
n=l
goto g
}
goto n
C:if uint32(b)<=65509{p=3
q= -65280
goto d
}
k=P
goto h
F:aG=0
if s<aG{k=aG
goto h
}
bi=int32(*_u16(a,uint32(s<<1)+uint32(_consts[14])))
bj=int32(*_u16(a,uint32(s<<2)+uint32(_consts[11])))
k=b+bi-bj
goto h
E:T=s-1
U=R
goto G
J:bk=int32(*_u16(a,uint32(X<<1)+uint32(_consts[15])))
l=bk
goto a
I:Y=X-1
Z=W
goto K
O:bl=int32(*_u16(a,uint32(ac<<1)+uint32(_consts[16])))
t=bl
goto o
N:ad=ac-1
ae=ab
goto P
ab:aQ=aP
goto ac
V:aV=113
goto W
X:aW=ah-base.B2i32(uint32(ah)<96)+32
goto Y
Z:aX= *_i32(a,uint32(l2)+24)
aY=1
aZ=g-aX-20
a0=int32(uint32(aZ)>>(uint(aY)%32))
if uint32(ai)<uint32(a0){goto ad
}
a1=ai
ae:a2=a1+aZ
aj=Fn11479(m,aX,aY,a2,21)
a=m.M
bq=m.ExcPending
if bq!=0{goto e
}
if aj==0{x=d
y=g
goto b
}
br= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=aj
a3=20
a4=aj+a3
E=a4+(d-br)-a3
a5=a4+a2
goto aa
ad:a1=a0
goto ae
}
func Fn4870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var av,aw,ax,c,F,b,S,ay,az,aA,k,l,aB,aC,aD,o int32
var aE,T,aF,G,aG,aH,aI,aJ,aK,aL,aM,U,j,V,aN,aO int32
var W,X,aP,n,Y,Z,aa,aQ,ab,aR,aS,aT,aU,aV,ac,aW int32
var aX,f,g,aY,d,ad,h,H,ae,aZ,I,J,af,u,ag,a0 int32
var K,L,a1,N,v,a2,w,a3,a4,ah,a5,a6,a7,a8,a9,x int32
var ai,aj,ak,p,ba,e,bb,bc,bd,be,al,bf,bg,bh,bi,bj int32
var bk,bl,bm,bn,bo,O,bp,bq,br,bs,bt,bu,bv,bw,bx,by int32
var y,am,bz,bA,bB,bC,P,bD,i,bE,bF,an,q,r,bG,ao int32
var Q,bH,bI,bJ,s,bK,bL,bM,bN,bO,bP,z,bQ,A int32
var B,C,ap,aq,bR,bS,D,bT,bU,t,E,ar,as,at,R,bV int64
var bW,au int64
_,_,_=aE,bi,bq
av=m.G0
aw=m.G4
if av-aw<65536{goto p
}
ax=m.G0
c=ax-48
m.G0=c
F=0
*_i32(a,uint32(c)+40)=F
*_i32(a,uint32(c)+36)=F
b= *_i32(a,uint32(l0))
if b==F{goto q
}
az=int32(*(*uint8)(unsafe.Add(a,_consts[17])))
if az!=1{goto g
}
if b==0{goto r
}
aA= *_i32(a,uint32(b)+104)
k=aA
s: *_i32(a,uint32(c)+32)=l1+20
l=Fn13850(m,c+44,0,8610151,c+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
B= *(*int64)(unsafe.Add(a,_consts[18]))
if 0<B{goto t
}
C=Fn13411(m,8930201,18)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if C<=0{goto u
}
if uint64(C)<2592001{D=C
goto c
}
ap=C
v:aD=m.G0
o=aD-16
m.G0=o
*_i64(a,uint32(o)+8)=0
aq=1000000000
aE=Fn37745(m,0,aq,o+8)
a=m.M
bR= *_i64(a,uint32(o)+8)
bS=base.I64_div_u_s(bR,aq)
m.G0=o+16
D=bS+ap
c:T=(l+28)& -8
bT= *(*int64)(unsafe.Add(a,_consts[19]))
bU= *(*int64)(unsafe.Add(a,_consts[20]))
t=bU
E=bT
w:aF= *_i32(a,uint32(c)+44)
G=Fn36553(m,b,aF,l,9426750,1,D,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
switch G{case 0:goto x
default:case 12,14:goto y
}
if 48<uint32(G){goto z
}
aQ= *_i32(a,uint32(G<<2)+uint32(_consts[21]))
ab=aQ
A: *_i32(a,uint32(c)+16)=ab
Fn10898(m,0,2,8625786,c+16)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
R=t
h:aS=int32(*_u8(a,uint32(k)+2))
if aS!=0{goto i
}
if 0<E{t=R
E=E-1
goto w
}
i:aT= *_i32(a,uint32(c)+44)
Fn11415(m,aT)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=int32(*_u8(a,uint32(k)+2))
if aV!=0{goto g
}
ac=0
Fn10898(m,ac,2,8999472,ac)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
j:A= -1
d:m.G0=c+48
return A
p:base.Wasm_trap_unreachable()
for{}
q:S=0
Fn10898(m,S,2,8883298,S)
a=m.M
ay=m.ExcPending
if ay==0{goto j
}
a:return 0
g:aX= *_i32(a,uint32(l1)+16)
f=c+40
g=c+36
aY=m.G0
d=aY-352
m.G0=d
*_i32(a,uint32(d)+344)=aX
*_i32(a,uint32(d)+348)=l1+20
ad=c+44
if ad!=0{goto B
}
h=d+340
C:H=0
ae=Fn36477(m,b,H,H,d+348,d+344,1,H)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(h))=ae
switch ae{case 0,15,21,22,23,24,25,32,42:goto D
default:}
if b==0{goto k
}
I=0
J= *_i32(a,uint32(b)+540)
if J==I{u=I
goto e
}
bV= *_i64(a,uint32(J)+8)
bW= *_i64(a,uint32(b)+112)
if bV!=bW{u=I
goto e
}
af= *_i32(a,uint32(J)+20)
if 42<uint32(af){u=1
goto e
}
u=base.I32_wrap_i64(int64(base.Ui64(int64(4393686499326))>>(uint(base.I64_extend_i32_u(af))%64)))
e:if u&1==0{goto k
}
if b==0{goto E
}
ag= *_i32(a,uint32(b)+540)
if ag==0{goto F
}
a0= *_i32(a,uint32(ag)+20)
K=a0
l: *_i32(a,uint32(h))=K
k:L=0
if f==L{i=L
goto b
}
*_i32(a,uint32(f))=0
i=L
b:m.G0=d+352
bE= *_i32(a,uint32(c)+44)
switch bE{case 0:goto G
default:case 16:goto H
}
if b!=0{goto I
}
bP=Fn36554(m,38)
a=m.M
z=bP
f: *_i32(a,uint32(c))=z
Fn10898(m,0,2,8630771,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
goto j
r:k=0
goto s
t:if 2592001<=uint64(B){ap=B
goto v
}
D=B
goto c
u:D=0
goto c
y:if E<=0{goto i
}
W=1000
X=base.I32_wrap_i64(t)*W
aP=m.G0
n=aP-16
m.G0=n
*_i32(a,uint32(n)+12)=0
Y=1000000
Z=base.I32_div_u_s(X,Y)
*_i64(a,uint32(n))=base.I64_extend_i32_u(Z)
*_i32(a,uint32(n)+8)=(X-Z*Y)*W
aa=Fn37735(m,n)
a=m.M
if aa!=0{goto J
}
K:m.G0=n+16
ar= *(*int64)(unsafe.Add(a,_consts[22]))
as=t<<1
if ar<as{goto L
}
at=as
M:R=at
goto h
x:aH= *_i32(a,uint32(c)+44)
aI=int32(*_u8(a,uint32(k)))
if aI==1{goto N
}
aL=Fn11462(m,T)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
U=22
j=aL
O: *_i32(a,uint32(j)+16)=l
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=U
*_i32(a,uint32(j))=1
V=j+20
if l!=0{goto P
}
Q:aN=0
*_u8(a,uint32(l+V))=uint8(aN)
aO=1
*_u8(a,uint32(k)+2)=uint8(aO)
*_i32(a,uint32(k)+4)=j
R=t
goto h
N:aJ=Fn11413(m,T)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
U=150
j=aJ
goto O
P:base.MemoryCopy(m,V,aH,l)
goto Q
J: *(*int32)(unsafe.Add(a,_consts[23]))=aa
goto K
L:at=ar
goto M
z:ab=8527166
goto A
B:h=ad
goto C
D:a1=m.G0
N=a1-16
m.G0=N
if h!=0{goto R
}
v=N+12
S:a2=int32(*_u8(a,uint32(b)+2))
if a2&4!=0{goto T
}
w=Fn36475(m,b,b+128,v)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if w==0{goto U
}
a4= *_i32(a,uint32(v))
switch a4{case 0,15,21,22,23,24,25,32,42:goto V
default:}
U:if f!=0{goto W
}
X:if g!=0{goto Y
}
Z:x=0
m:m.G0=N+16
ai= *_i32(a,uint32(h))
if ai==21{goto aa
}
ak=ai
ab:if x!=0{i=x
goto b
}
p=0
ba= *_i32(a,uint32(b)+520)
if ba==p{i=p
goto b
}
if ak!=16{i=p
goto b
}
e=Fn36536(m,b,d+8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc= *_i32(a,uint32(d)+348)
bd= *_i32(a,uint32(d)+344)
be= *_i32(a,uint32(b)+520)
al=m.T0[be].(func(*base.Module,int32,int32,int32,int32)int32)(m,b,bc,bd,e)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if al!=0{goto ac
}
bs= *_i32(a,uint32(d)+348)
bt= *_i32(a,uint32(d)+344)
bu= *_i32(a,uint32(e+36)+4)
bv=Fn36558(m,e+36)
a=m.M
bw= *_i32(a,uint32(e))
bx=Fn36551(m,b,bs,bt,bu,bv,0,bw)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
y=bx
n:if y&-33!=0{P=p
goto o
}
am=y
ad: *_i32(a,uint32(h))=am
if f!=0{goto ae
}
af:if g!=0{goto ag
}
ah:bB=Fn36561(m,e+36)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
P=bB
o:Fn36538(m,e)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
i=P
goto b
E:K=38
goto l
F:K=0
goto l
R:v=h
goto S
T:if f!=0{goto ai
}
aj:if g!=0{goto ak
}
al: *_i32(a,uint32(v))=28
x=0
goto m
ai: *_i32(a,uint32(f))=0
goto aj
ak: *_i32(a,uint32(g))=0
goto al
V:if f!=0{goto am
}
an:if g!=0{goto ao
}
ap:a8=Fn36561(m,w+36)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
x=a8
goto m
W: *_i32(a,uint32(f))=0
goto X
Y: *_i32(a,uint32(g))=0
goto Z
am:ah=w+36
a5= *_i32(a,uint32(ah))
a6= *_i32(a,uint32(ah)+4)
*_i32(a,uint32(f))=a5-a6
goto an
ao:a7= *_i32(a,uint32(w))
*_i32(a,uint32(g))=a7
goto ap
aa:aj=16
*_i32(a,uint32(h))=aj
ak=aj
goto ab
ac:if al!=32{P=p
goto o
}
au=Fn36448(m,b,10)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh=base.B2i32(au!=0)
if bh==0{goto aq
}
ar:bk= *_i32(a,uint32(d)+348)
bl= *_i32(a,uint32(d)+344)
bm= *_i32(a,uint32(e+36)+4)
bn=Fn36558(m,e+36)
a=m.M
bo= *_i32(a,uint32(e))
O=Fn36551(m,b,bk,bl,bm,bn,0,bo)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if au!=0{y=O
goto n
}
if O!=32{y=O
goto n
}
bq=Fn36443(m,b,10,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
am=32
goto ad
aq:bi=Fn36443(m,b,10,1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto ar
ae:bz=Fn36558(m,e+36)
a=m.M
*_i32(a,uint32(f))=bz
goto af
ag:bA= *_i32(a,uint32(e))
*_i32(a,uint32(g))=bA
goto ah
H:bJ= *(*int32)(unsafe.Add(a,_consts[24]))
*_i32(a,uint32(l2))=bJ
A=0
goto d
G:if b==0{goto as
}
bF= *_i32(a,uint32(b)+104)
an=bF
at:q= *_i32(a,uint32(c)+40)
r=Fn11462(m,(q+28)&-8)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(r)+16)=q
*_i64(a,uint32(r)+8)=0
*_i64(a,uint32(r))=94489280513
ao=r+20
if q!=0{goto au
}
av:Q=0
*_u8(a,uint32(q+ao))=uint8(Q)
*_i32(a,uint32(l2))=r
bH=int32(*_u8(a,uint32(an)))
if bH==1{goto aw
}
Fn11415(m,i)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
A=Q
goto d
as:an=0
goto at
au:base.MemoryCopy(m,ao,i,q)
goto av
aw:Fn38023(m,i)
a=m.M
A=Q
goto d
I:s= *_i32(a,uint32(b)+540)
if s==0{bO=Fn36554(m,0)
a=m.M
z=bO
goto f
}
bK= *_i32(a,uint32(s)+28)
if bK==0{goto ax
}
bL=int32(*_u8(a,uint32(s)+32))
if bL!=0{z=s+32
goto f
}
ax:bM= *_i32(a,uint32(s)+20)
bN=Fn36554(m,bM)
a=m.M
z=bN
goto f
}
func Fn5707(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var x,Z,b,aa,y,i,ab,ac,ad,o,z,ae,af,ag,A,ah int32
var ai,aj,ak,j,c,al,p,am,an,ao,ap,aq,B,C,q,r int32
var D,ar,E,as,F,s,G,t,at,au,H,av,I,e,aw,J int32
var K,ax,ay,az,aA,aB,aC,aD,L,k,aE,aF,aG,aH,aI,aJ int32
var aK,aL,N,O,P,aM,aN,aO,aP,u,aQ,Q,aR,aS,aT,aU int32
var aV,aW,R,aX,aY,aZ,a0,a1,a2,a3,S,T,g,a4,l,v int32
var a5,U,a6,V,W,a7,X,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,d,bi,n,bj,bk,Y,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var f int32
var h,w,bu,bv,bw,bx,by,bz,bA,bB,bC int64
_,_=bj,bn
x=0
Z=m.G0
b=Z-272
m.G0=b
aa=Fn37997(m,l1)
a=m.M
y=2
i=Fn5851(m,l1,aa,x,y,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto i
}
ad= *_i32(a,uint32(i)+16)
o=0
z=Fn5892(m,i+20,ad,o,o,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(i)+4))
if af&64!=0{goto c
}
ag= *_i32(a,uint32(i))
A=ag-1
*_i32(a,uint32(i))=A
if A!=0{goto c
}
Fn11415(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ai=int32(*(*uint8)(unsafe.Add(a,_consts[25])))
if ai!=1{goto d
}
if z!=0{goto j
}
k: *_i32(a,uint32(b)+16)=l1
Fn11194(m,l0,l4,l3,37,9065526,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
f=0
b:m.G0=b+272
return f
a:return 0
i: *_i32(a,uint32(b))=l1
Fn11194(m,l0,l4,l3,16,9069822,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
f=x
goto b
d:j=0
c=Fn5868(m,l0,l4,l1,8437053,l3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{f=j
goto b
}
p= *_i32(a,uint32(c))
if p==0{goto e
}
am= *_i32(a,uint32(c)+12)
if am==0{goto e
}
an= *_i32(a,uint32(c)+20)
if an!=0{goto l
}
e:Fn9400(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+32)=l1
Fn11194(m,l0,l4,l3,61,9590796,b+32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
f=j
goto b
j:aj=int32(*_u8(a,uint32(z)+268))
if aj&128!=0{goto d
}
goto k
l:aq= *_i32(a,uint32(p)+16)
if aq==4{goto m
}
n:Fn9400(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+160)=l1
Fn11194(m,l0,l4,l3,44,9590617,b+160)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
f=j
goto b
o:H= *_i32(a,uint32(c)+12)
av= *_i32(a,uint32(H)+16)
I=0
e=Fn5892(m,H+20,av,I,I,b+172)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
J= *_i32(a,uint32(c)+20)
K=J+21
if e==0{goto p
}
aD= *_i32(a,uint32(J)+16)
L=1
k=Fn5894(m,e,K,aD-L,2,b+172,L)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if k!=0{goto q
}
N= *_i32(a,uint32(c)+20)
O=N+21
P= *_i32(a,uint32(b)+172)
if P!=0{goto r
}
u=0
aQ= *_i32(a,uint32(N)+16)
Q=1
aR=Fn5894(m,e,O,aQ-Q,u,b+172,Q)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto s
}
R= *_i32(a,uint32(b)+172)
if R!=0{goto t
}
h=0
*_i64(a,uint32(b)+248)=h
*_i64(a,uint32(b)+240)=h
*_i64(a,uint32(b)+232)=h
*_i64(a,uint32(b)+176)=h
*_i64(a,uint32(b)+184)=h
*_i64(a,uint32(b)+192)=h
*_i64(a,uint32(b)+200)=h
*_i64(a,uint32(b)+208)=h
*_i64(a,uint32(b)+216)=h
*_i32(a,uint32(b)+224)=0
a3=int32(*_u16(a,uint32(e)+268))
S= *_i32(a,uint32(c)+20)
T= *_i32(a,uint32(S)+16)
g=Fn11462(m,(T+27)&-8)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
l=T-1
*_i32(a,uint32(g)+16)=l
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
v=g+20
if l!=0{goto u
}
v:a5=0
*_u8(a,uint32(l+v))=uint8(a5)
U=int32(*_u16(a,uint32(e)+268))
Fn9400(m,c)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(b)+264)=13
*_i32(a,uint32(b)+256)=0
V=e+40
W=Fn13284(m,V,g,b+256)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
if W!=0{goto w
}
bd= *_i32(a,uint32(e))
*_i32(a,uint32(b)+68)=bd
*_i32(a,uint32(b)+64)=g
Fn11194(m,l0,l4,l3,26,9058443,b- -64)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn11415(m,g)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
f=0
goto b
m:B=p+20
C=8683553
if B==C{goto x
}
q=B
r=C
D=4
y:ar=int32(*_u8(a,uint32(q)))
E=int32(*_u8(a,uint32(ar)+uint32(_consts[26])))
as=int32(*_u8(a,uint32(r)))
F=int32(*_u8(a,uint32(as)+uint32(_consts[26])))
if E==F{goto z
}
t=E-F
f:if t==0{goto o
}
goto n
x:t=0
goto f
A:t=0
goto f
z:s=1
G=D-s
if G!=0{q=q+s
r=r+s
D=G
goto y
}
goto A
p:ax= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+48)=K
*_i32(a,uint32(b)+52)=ax
ay= *_i32(a,uint32(b)+172)
*_i32(a,uint32(b)+56)=ay
Fn11194(m,l0,l4,l3,26,8625177,b+48)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+172)
Fn11415(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn9400(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
f=j
goto b
g:Fn9400(m,c)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
f=0
goto b
q:aF=int32(*_u8(a,uint32(k)+122))
if aF&32!=0{goto B
}
C:aJ= *_i32(a,uint32(c)+20)
aK= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+148)=aK
*_i32(a,uint32(b)+144)=aJ+21
Fn11194(m,l0,l4,l3,18,8532241,b+144)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto g
B:aG= *_i32(a,uint32(k)+48)
Fn11415(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn11415(m,k)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto C
r:aM= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+136)=P
*_i32(a,uint32(b)+132)=aM
*_i32(a,uint32(b)+128)=O
Fn11194(m,l0,l4,l3,26,8634406,b+128)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(b)+172)
Fn11415(m,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto g
s:aT= *_i32(a,uint32(c)+20)
aU= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+116)=aU
*_i32(a,uint32(b)+112)=aT+21
Fn11194(m,l0,l4,l3,18,8532675,b+112)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn9400(m,c)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f=u
goto b
t:aX= *_i32(a,uint32(c)+20)
aY= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+104)=R
*_i32(a,uint32(b)+100)=aY
*_i32(a,uint32(b)+96)=aX+21
Fn11194(m,l0,l4,l3,26,8634406,b+96)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+172)
Fn11415(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn9400(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
f=u
goto b
u:base.MemoryCopy(m,v,S+21,l)
goto v
h: *_i32(a,uint32(W))=d
w=0
*_i64(a,uint32(d)+8)=w
*_i64(a,uint32(d))=w
*_i64(a,uint32(d)+16)=2194728288767
bu= *_i64(a,uint32(b)+232)
*_i64(a,uint32(d)+24)=bu
bv= *_i64(a,uint32(b)+240)
*_i64(a,uint32(d)+32)=bv
bw= *_i64(a,uint32(b)+248)
*_i64(a,uint32(d)+40)=bw
*_i32(a,uint32(d)+48)=g
bx= *_i64(a,uint32(b)+176)
*_i64(a,uint32(d)+52)=bx
by= *_i64(a,uint32(b)+184)
*_i64(a,uint32(d)+60)=by
bz= *_i64(a,uint32(b)+192)
*_i64(a,uint32(d)+68)=bz
bA= *_i64(a,uint32(b)+200)
*_i64(a,uint32(d)+76)=bA
bB= *_i64(a,uint32(b)+208)
*_i64(a,uint32(d)+84)=bB
bC= *_i64(a,uint32(b)+216)
*_i64(a,uint32(d)+92)=bC
bi= *_i32(a,uint32(b)+224)
*_i32(a,uint32(d)+100)=bi
*_u8(a,uint32(d)+112)=uint8(a9)
n=0
*_i32(a,uint32(d)+108)=n
*_i32(a,uint32(d)+104)=e
*_i64(a,uint32(d)+113)=w
*_u8(a,uint32(d)+121)=uint8(n)
*_i32(a,uint32(d)+124)=n
*_u16(a,uint32(d)+122)=uint16(a8)
bj=Fn5833(m,e,b+172)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
Y= *_i32(a,uint32(b)+172)
if Y!=0{goto D
}
br= *_i32(a,uint32(g)+16)
Fn5902(m,e,v,br)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
f=1
goto b
E:bg=Fn11445(m)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
d=bg
goto h
w:X=128
a8=a3<<2&X|U&64|11
a9=U<<25>>31&53
ba=int32(*_u8(a,uint32(e)+44))
if ba&X==0{goto E
}
bb=Fn11413(m,128)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
d=bb
goto h
D:bl= *_i32(a,uint32(e))
*_i32(a,uint32(b)+88)=Y
*_i32(a,uint32(b)+84)=bl
*_i32(a,uint32(b)+80)=g
Fn11194(m,l0,l4,l3,26,8634525,b+80)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn13309(m,V,g)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *_i32(a,uint32(b)+172)
Fn11415(m,bp)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
f=n
goto b
}
func Fn5897(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var X,Y,Z,b,c,aa,r,s,j,ab,ac,f,ad,ae,t,af int32
var p,ag,ah,k,ai,aj,ak,al,u,am,an,ao,ap,aq,ar,as int32
var at,au,av,aw,v,q,ax,ay,az,aA,aB,aC,aD,w,x,aE int32
var aF,aG,aH,y,aI,aJ,aK,aL,z,aM,aN,aO,aP,aQ,A,aR int32
var B,aS,g,aT,aU,aV,aW,aX,aY,C,aZ,a0,a1,D,a2,a3 int32
var a4,a5,a6,E,a7,h,a8,a9,ba,F,bb,bc,bd,be,G,H int32
var bf,I,J,l,bg,bh,K,bi,bj,e,L,i,bk,bl,bm,N int32
var bn,bo,bp,bq,br,bs,bt,bu,bv,bw,O,bx,by,bz,bA,bB int32
var bC,bD,n,bE,bF,bG,bH,bI,bJ,bK,bL,bM,P,bN,bO,bP int32
var bQ,bR,bS,Q,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,R,b3 int32
var b4,b5,b6,b7,b8,b9,ca,cb,S,T,cc,cd,ce,U,d int32
var cf,cg,o,ch,ci,cj,ck,V,cl,cm,cn,W int64
_,_,_,_,_,_,_,_,_,_=aC,a2,bi,bn,bp,bF,bT,bW,bY,b3
X=m.G0
Y=m.G4
if X-Y<65536{goto i
}
Z=m.G0
b=Z-128
m.G0=b
c= *_i32(a,uint32(l0)+104)
if l2==0{goto c
}
aa= *_i32(a,uint32(l0)+108)
if aa==0{goto c
}
r=l0
s=l0
j:j=Fn5885(m,r)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if j==0{goto c
}
ac= *_i32(a,uint32(j)+108)
if ac==0{p=j
goto e
}
f=Fn5885(m,j)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if f==0{goto c
}
ae= *_i32(a,uint32(f)+108)
if ae==0{p=f
goto e
}
t=Fn5885(m,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if t!=f{r=f
s=t
goto j
}
c:k=0
ai=int32(*_u8(a,uint32(l0)+122))
if ai&2!=0{d=k
goto b
}
aj= *_i32(a,uint32(l0)+88)
switch aj{case 0:goto k
default:d=k
case 3:goto l
}
b:m.G0=b+128
return d
i:base.Wasm_trap_unreachable()
for{}
m:if l0==p{goto c
}
ag=Fn5897(m,p,l1,1)
a=m.M
ah=m.ExcPending
if ah==0{d=ag
goto b
}
a:return 0
e:goto m
k:ao=int32(*_u8(a,uint32(c)+269))
if ao&1==0{goto n
}
aq= *(*int32)(unsafe.Add(a,_consts[27]))
ar= *_i32(a,uint32(c)+264)
as= *_i32(a,uint32(aq+ar*12))
if as!=0{goto d
}
o:at= *_i32(a,uint32(c))
au=Fn10881(m,at+20)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto p
}
q:aB= *_i32(a,uint32(c))
*_i32(a,uint32(b))=aB+20
aC=Fn13850(m,l1,4096,8859359,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
d= -1
goto b
l:ak= *_i32(a,uint32(l0)+80)
if ak!=0{d=k
goto b
}
al= *_i32(a,uint32(l0)+100)
u=0
am=Fn11241(m,al,9137603,16,u,u)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l0)+80)=am
d=k
goto b
d:w= *_i32(a,uint32(l0)+20)
if w&61440!=0{goto r
}
x=w
s:if x==0{goto t
}
u: *_i32(a,uint32(b)+120)=l0
cf= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+112)=cf
*_i32(a,uint32(b)+96)=c
aF=int32(*_u8(a,uint32(c)+269))
if aF&1!=0{goto v
}
y=c+220
w:aI= *_i32(a,uint32(y))
*_i32(a,uint32(b)+100)=aI
aJ= *_i32(a,uint32(l0)+12)
aK=Fn5853(m,b+96,aJ,l1,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK== -1{goto x
}
z=0
y:d=z
goto b
n:ap= *_i32(a,uint32(c)+220)
if ap==0{goto o
}
goto d
p:aw= *_i32(a,uint32(c))
v=0
q=Fn11241(m,aw+20,9137603,18,v,v)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u8(a,uint32(c)+269))
if ay&1==0{goto z
}
az= *(*int32)(unsafe.Add(a,_consts[27]))
aA= *_i32(a,uint32(c)+264)
*_i32(a,uint32(az+aA*12))=q
A:if q!=0{goto d
}
goto q
z: *_i32(a,uint32(c)+220)=q
goto A
B:aM=int32(*_u8(a,uint32(l0)+123))
if aM&1==0{goto C
}
aO= *(*int32)(unsafe.Add(a,_consts[27]))
aP= *_i32(a,uint32(l0)+104)
aQ= *_i32(a,uint32(aP)+264)
A=aO+aQ*12+4
D:aR= *_i32(a,uint32(A))
if aR!=0{goto f
}
B=Fn11160(m,0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g= *_i32(a,uint32(l0)+104)
aT=int32(*_u8(a,uint32(g)+269))
if aT&1==0{goto E
}
aU= *(*int32)(unsafe.Add(a,_consts[27]))
aV= *_i32(a,uint32(g)+264)
*_i32(a,uint32(aU+aV*12)+4)=B
F:aW=int32(*_u8(a,uint32(l0)+123))
if aW&1!=0{goto G
}
C=g+224
H:aZ= *_i32(a,uint32(C))
if aZ!=0{goto f
}
a0= *_i32(a,uint32(c))
a1= *_i32(a,uint32(l0)+48)
D=20
*_i32(a,uint32(b)+20)=a1+D
*_i32(a,uint32(b)+16)=a0+D
a2=Fn13850(m,l1,4096,9592843,b+16)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
d= -1
goto b
r:x=0
goto s
t:aE=int32(*_u8(a,uint32(l0)+17))
if aE&240!=0{goto B
}
goto u
v:aG= *(*int32)(unsafe.Add(a,_consts[27]))
aH= *_i32(a,uint32(c)+264)
y=aG+aH*12
goto w
x:z= -1
goto y
f: *_i32(a,uint32(b)+120)=l0
cg= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(b)+112)=cg
*_i32(a,uint32(b)+96)=c
a4=int32(*_u8(a,uint32(c)+269))
if a4&1!=0{goto I
}
E=c+220
J:a7= *_i32(a,uint32(E))
*_i32(a,uint32(b)+100)=a7
h= -1
a8= *_i32(a,uint32(l0)+12)
a9=Fn5853(m,b+96,a8,l1,1)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9== -1{d=h
goto b
}
F=int32(*_u16(a,uint32(l0)+122))
if F&256==0{goto K
}
bc= *(*int32)(unsafe.Add(a,_consts[27]))
bd= *_i32(a,uint32(l0)+104)
be= *_i32(a,uint32(bd)+264)
G=bc+be*12+4
L:if F&2!=0{goto M
}
H=16
N:bf=int32(*_u16(a,uint32(l0+H)))
I=bf&61440
if I==8192{goto O
}
J=0
P:if I==4096{goto Q
}
l=J
R:if l==0{goto S
}
e= *_i32(a,uint32(G))
L=0
i=Fn11126(m,l,L,L)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if i==0{goto T
}
bp=Fn11225(m,e,0,2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
o= *_i64(a,uint32(e)+120)
Fn11132(m,e+32,i)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=int32(*_u8(a,uint32(l0)+123))
if bs&1==0{goto U
}
bu= *(*int32)(unsafe.Add(a,_consts[27]))
bv= *_i32(a,uint32(l0)+104)
bw= *_i32(a,uint32(bv)+264)
O=bu+bw*12
V:bx= *_i32(a,uint32(O))
by=int32(*_u8(a,uint32(l0)+123))
if by&1==0{goto W
}
bz= *(*int32)(unsafe.Add(a,_consts[27]))
bA= *_i32(a,uint32(l0)+104)
bB= *_i32(a,uint32(bA)+264)
bC= *_i32(a,uint32(bz+bB*12)+8)
bD= *_i32(a,uint32(l0)+116)
n=bC+bD<<4
bE= *_i32(a,uint32(n))
if bE!=0{goto g
}
ci= *_i64(a,uint32(n)+8)
if ci!=0{goto g
}
cj= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(n)+8)=cj
g:ck= *_i64(a,uint32(n+8))
V=ck
X:bF=Fn11225(m,bx,V,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0))
if bH==0{goto h
}
bI=int32(*_u8(a,uint32(l0)+123))
if bI&1==0{goto Y
}
bK= *(*int32)(unsafe.Add(a,_consts[27]))
bL= *_i32(a,uint32(l0)+104)
bM= *_i32(a,uint32(bL)+264)
P=bK+bM*12
Z:bN= *_i32(a,uint32(P))
bO= *_i32(a,uint32(l0)+8)
bP=Fn11230(m,bN,e,bO,0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP==0{goto h
}
bR= *_i32(a,uint32(c))
bS= *_i32(a,uint32(l0)+48)
Q=20
*_i32(a,uint32(b)+84)=bS+Q
*_i32(a,uint32(b)+80)=bR+Q
bT=Fn13850(m,l1,4096,9559585,b+80)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn11134(m,i)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d=h
goto b
C:aN= *_i32(a,uint32(l0)+104)
A=aN+224
goto D
E: *_i32(a,uint32(g)+224)=B
goto F
G:aX= *(*int32)(unsafe.Add(a,_consts[27]))
aY= *_i32(a,uint32(g)+264)
C=aX+aY*12+4
goto H
I:a5= *(*int32)(unsafe.Add(a,_consts[27]))
a6= *_i32(a,uint32(c)+264)
E=a5+a6*12
goto J
K:bb= *_i32(a,uint32(l0)+104)
G=bb+224
goto L
M:H=20
goto N
O:J=8543976
goto P
Q:l=8894499
goto R
S:bg= *_i32(a,uint32(c))
bh= *_i32(a,uint32(l0)+48)
K=20
*_i32(a,uint32(b)+36)=bh+K
*_i32(a,uint32(b)+32)=bg+K
bi=Fn13850(m,l1,4096,9526076,b+32)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
d=h
goto b
T:bl= *_i32(a,uint32(c))
bm= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(b)+52)=l
N=20
*_i32(a,uint32(b)+56)=bm+N
*_i32(a,uint32(b)+48)=bl+N
bn=Fn13850(m,l1,4096,9559745,b+48)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d=h
goto b
U:bt= *_i32(a,uint32(l0)+104)
O=bt+220
goto V
W:ch= *_i64(a,uint32(l0- -64))
V=ch
goto X
h:bW=Fn11133(m,i)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn11223(m,e)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
Fn11134(m,i)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
cl=int64(*_u32(a,uint32(l0)))
cm= *_i64(a,uint32(e)+120)
if cl!=cm-o{goto aa
}
b5= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+20)=b5
b6=int32(*_u8(a,uint32(l0)+123))
if b6&1==0{goto ab
}
b7= *(*int32)(unsafe.Add(a,_consts[27]))
b8= *_i32(a,uint32(l0)+104)
b9= *_i32(a,uint32(b8)+264)
ca= *_i32(a,uint32(b7+b9*12)+8)
cb= *_i32(a,uint32(l0)+116)
S=ca+cb<<4
*_i64(a,uint32(S)+8)=o
*_i32(a,uint32(S))=1
cn= *_i64(a,uint32(l0)+64)
W=cn
ac: *_i32(a,uint32(b)+100)=e
*_i64(a,uint32(b)+112)=W
T=0
cc= *_i32(a,uint32(l0)+12)
cd=Fn5853(m,b+96,cc,l1,T)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
if cd== -1{goto ad
}
U=T
ae:d=U
goto b
Y:bJ= *_i32(a,uint32(l0)+104)
P=bJ+220
goto Z
aa:b1= *_i32(a,uint32(c))
b2= *_i32(a,uint32(l0)+48)
R=20
*_i32(a,uint32(b)+68)=b2+R
*_i32(a,uint32(b)+64)=b1+R
b3=Fn13850(m,l1,4096,9559585,b- -64)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
d=h
goto b
ab: *_i64(a,uint32(l0)+64)=o
*_i32(a,uint32(l0)+88)=1
W=o
goto ac
ad:U= -1
goto ae
}
func Fn7366(m*base.Module){a:=m.M
var cw,f,cx,cy,cz,aU,cA,aV,cB,aW,ad,k,cC,ae,af,aX int32
var ag,aY,ah,l,n,ai,cD,cE,aZ,a0,a1,D,E,cF,cG,cH int32
var a2,a3,cI,cJ,a4,cK,a5,cL,a6,aj,o,cM,a7,ak,al,am int32
var a8,an,p,q,ao,cN,cO,a9,ba,bb,F,G,cP,cQ,cR,bc int32
var bd,be,cS,bf,cT,bg,cU,bh,H,bi,bj,cV,bk,bl,bm,c int32
var ap,cW,bn,aq,bo,I,J,bp,cX,cY,bq,ar,br,as,g,bs int32
var bt,cZ,bu,bv,r,c0,c1,at,bw,c2,c3,K,bx,by,c4,bz int32
var bA,bB,d,au,c5,bC,av,bD,L,N,bE,c6,c7,bF,aw,bG int32
var ax,h,bH,bI,c8,bJ,bK,bL,s,c9,da,O,ay,db,bM,P int32
var bN,bO,dc,bP,bQ,bR,e,az,dd,bS,aA,bT,Q,R,bU,de int32
var df,bV,aB,bW,aC,i,bX,bY,dg,bZ,b0,b1,t,dh,di,S int32
var aD,dj,b2,dk,dl,dm,dn,aE,do,b3,dp,dq,dr,T,ds,dt int32
var b4,b5,j,b6,du,b7,dv,b8,dw,dx,b9,ca,dy,dz,dA,cb int32
var dB,dC,dD,b,aF,cc,aG,u,v,aH,dE,dF,cd,ce,cf,U int32
var V,dG,dH,dI,dJ,dK,dL,dM,dN,dO,dP,w,dQ,dR,cg,dS int32
var aI,ch,aJ,x,y,aK,dT,dU,ci,cj,ck,W,X,dV,dW,dX int32
var aL,cl,aM,z,A,aN,dY,dZ,cm,cn,co,Y,Z,d0,d1,d2 int32
var aO,cp,aP,B,C,aQ,d3,d4,cq,cr,cs,aa,ab,d5,d6,d7 int32
var ac,d8,d9 int32
var ct,ea,eb,aR,ec,cu,ed,ee,aS,ef,cv,eg,eh,aT,ei int64
_,_,_,_=dN,ea,ed,eg
cw=m.G0
f=cw-32
m.G0=f
cx= *(*int32)(unsafe.Add(a,_consts[28]))
switch cx{case 0:goto L
default:case 2:goto M
}
N:bf=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
cT=bf^1
*(*uint8)(unsafe.Add(a,_consts[30]))=uint8(cT)
bg=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
cU=bf|bg
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(cU)
bh= *(*int32)(unsafe.Add(a,_consts[33]))
if bh==0{goto O
}
j=bh
P:b6=j+20
du=Fn37992(m,b6,9165825)
a=m.M
b7=du+b6
dv=int32(*_u8(a,uint32(b7)))
if dv!=0{goto Q
}
b8=0
R:if b8==0{goto t
}
dw=int32(*_u8(a,uint32(j)+4))
if dw&64!=0{goto d
}
dx= *_i32(a,uint32(j))
b9=dx-1
*_i32(a,uint32(j))=b9
if b9!=0{goto d
}
ca=j
S:Fn11415(m,ca)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
d: *(*int32)(unsafe.Add(a,_consts[33]))=0
t:dz=Fn7368(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
if dz!= -1{goto T
}
U: *(*int32)(unsafe.Add(a,_consts[28]))=1
w= *(*int32)(unsafe.Add(a,_consts[33]))
if w!=0{goto V
}
b:m.G0=f+32
return
L:cz= *(*int32)(unsafe.Add(a,_consts[34]))
aU=Fn13251(m,cz,8663889,20)
a=m.M
if aU!=0{goto W
}
ad=0
X:if ad!=0{goto Y
}
k=0
Z:cC= *(*int32)(unsafe.Add(a,_consts[35]))
if cC!=0{goto h
}
if k==0{goto h
}
ae= -128
aa:af= *_i32(a,uint32(ae)+uint32(_consts[36]))
if af!=0{goto ab
}
ac:a2=ae+4
if a2!=0{ae=a2
goto aa
}
a3=0
*(*int32)(unsafe.Add(a,_consts[35]))=a3
*_i32(a,uint32(f))=k
Fn10898(m,a3,2,9059879,f)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
goto b
M:Fn7367(m,8,9034073)
a=m.M
cy=m.ExcPending
if cy==0{goto b
}
a:return
W:cA= *_i32(a,uint32(aU))
aV= *_i32(a,uint32(cA+20))
cB= *(*int32)(unsafe.Add(a,_consts[24]))
if aV!=0{goto ad
}
aW=cB
ae:ad=aW
goto X
ad:aW=aV
goto ae
Y:k=ad+20
goto Z
h:cJ= *(*int32)(unsafe.Add(a,_consts[34]))
a4=Fn13251(m,cJ,8663838,25)
a=m.M
if a4!=0{goto af
}
aj=0
ag:if aj!=0{goto ah
}
o=0
ai:cM= *(*int32)(unsafe.Add(a,_consts[37]))
if cM!=0{goto i
}
if o==0{goto i
}
a7= *(*int32)(unsafe.Add(a,_consts[38]))
if a7!=0{goto aj
}
ak:be=0
*(*int32)(unsafe.Add(a,_consts[37]))=be
*_i32(a,uint32(f)+16)=o
Fn10898(m,be,2,9059807,f+16)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
goto b
al: *(*int32)(unsafe.Add(a,_consts[35]))=af
goto h
ab:aX= *_i32(a,uint32(af))
ag=0
aY=int32(*_u8(a,uint32(k)))
if aY==ag{D=aX
E=ag
goto j
}
ah=k+1
l=aX
n=aY
am:ai=int32(*_u8(a,uint32(l)))
if ai==0{goto an
}
if n==ai{goto u
}
cD=Fn37838(m,n)
a=m.M
cE=Fn37838(m,ai)
a=m.M
if cD==cE{goto u
}
D=l
E=n
j:cF=Fn37838(m,E)
a=m.M
cG=int32(*_u8(a,uint32(D)))
cH=Fn37838(m,cG)
a=m.M
if cF-cH==0{goto al
}
goto ac
ao:D=a0
E=ag
goto j
an:D=l
E=n
goto j
u:aZ=1
a0=l+aZ
a1=int32(*_u8(a,uint32(ah)))
if a1!=0{ah=ah+aZ
l=a0
n=a1
goto am
}
goto ao
af:cK= *_i32(a,uint32(a4))
a5= *_i32(a,uint32(cK+20))
cL= *(*int32)(unsafe.Add(a,_consts[24]))
if a5!=0{goto ap
}
a6=cL
aq:aj=a6
goto ag
ap:a6=a5
goto aq
ah:o=aj+20
goto ai
i: *(*int32)(unsafe.Add(a,_consts[28]))=1
goto N
ar: *(*int32)(unsafe.Add(a,_consts[37]))=al
goto i
aj:ak=a7
al=27822576
as:am=0
a8=int32(*_u8(a,uint32(o)))
if a8==am{F=ak
G=am
goto k
}
an=o+1
p=ak
q=a8
at:ao=int32(*_u8(a,uint32(p)))
if ao==0{goto au
}
if q==ao{goto v
}
cN=Fn37838(m,q)
a=m.M
cO=Fn37838(m,ao)
a=m.M
if cN==cO{goto v
}
F=p
G=q
k:cP=Fn37838(m,G)
a=m.M
cQ=int32(*_u8(a,uint32(F)))
cR=Fn37838(m,cQ)
a=m.M
if cP-cR==0{goto ar
}
bc=al+12
bd= *_i32(a,uint32(bc))
if bd!=0{ak=bd
al=bc
goto as
}
goto ak
av:F=ba
G=am
goto k
au:F=p
G=q
goto k
v:a9=1
ba=p+a9
bb=int32(*_u8(a,uint32(an)))
if bb!=0{an=an+a9
p=ba
q=bb
goto at
}
goto av
O:if bg&1==0{goto e
}
H=Fn13251(m,28089216,9304530,7)
a=m.M
if H==0{goto e
}
bi=int32(*_u8(a,uint32(H)+8))
if bi==10{goto aw
}
bk=H
bl=bi
ax:if bl&255!=7{goto e
}
bm= *_i32(a,uint32(bk))
c= *(*int32)(unsafe.Add(a,_consts[39]))
ct= *_i64(a,uint32(c)+8)
if ct==0{goto ay
}
aR=ct
az:ap= *_i32(a,uint32(bm)+16)
cW= *_i32(a,uint32(bm)+12)
bn= *_i32(a,uint32(ap+(cW|base.I32_wrap_i64(aR))<<2))
if bn== -1{goto aA
}
aq=bn+ap
bo= *_i32(a,uint32(aq)+24)
if bo==c{as=aq
goto w
}
I=aq
J=bo
aB:ec= *_i64(a,uint32(I)+16)
if ec!=aR{goto l
}
if J==0{goto l
}
bp= *_i32(a,uint32(J)+16)
cX= *_i32(a,uint32(c)+16)
if bp!=cX{goto l
}
cY=Fn37983(m,J+20,c+20,bp)
a=m.M
if cY==0{as=I
goto w
}
l:bq= *_i32(a,uint32(I)+12)
if bq== -1{goto aC
}
ar=bq+ap
br= *_i32(a,uint32(ar)+24)
if br!=c{I=ar
J=br
goto aB
}
as=ar
w:g=as
x:if g==0{goto e
}
bs=int32(*_u8(a,uint32(g)+8))
if bs==10{goto aD
}
bu=g
bv=bs
aE:if bv&255!=6{at=0
goto y
}
r= *_i32(a,uint32(bu))
c0=int32(*_u8(a,uint32(r)+4))
if c0&64!=0{at=r
goto y
}
c1= *_i32(a,uint32(r))
*_i32(a,uint32(r))=c1+1
at=r
y:bw=0
*(*uint8)(unsafe.Add(a,_consts[30]))=uint8(bw)
*(*uint8)(unsafe.Add(a,_consts[32]))=uint8(bw)
*(*int32)(unsafe.Add(a,_consts[33]))=at
e:c2=int32(*(*uint8)(unsafe.Add(a,_consts[29])))
if c2!=0{goto c
}
c3= *(*int32)(unsafe.Add(a,_consts[33]))
if c3==0{goto aF
}
aG:dk= *(*int32)(unsafe.Add(a,_consts[40]))
dl=int32(*_u8(a,uint32(dk)))
if dl==0{goto c
}
dm=int32(*(*uint8)(unsafe.Add(a,_consts[41])))
if dm==0{goto c
}
dn= *(*int32)(unsafe.Add(a,_consts[42]))
aE=Fn13251(m,dn,9231846,12)
a=m.M
if aE==0{goto c
}
do=int32(*_u8(a,uint32(aE)+8))
if do!=6{goto c
}
b3= *_i32(a,uint32(aE))
dp= *_i32(a,uint32(b3)+16)
if dp==0{goto c
}
dq= *(*int32)(unsafe.Add(a,_consts[40]))
dr=Fn38006(m,b3+20,dq)
a=m.M
if dr!=0{goto c
}
T= *(*int32)(unsafe.Add(a,_consts[33]))
ds=int32(*_u8(a,uint32(T)+4))
if ds&64!=0{goto d
}
dt= *_i32(a,uint32(T))
b4=dt-1
*_i32(a,uint32(T))=b4
if b4==0{ca=T
goto S
}
goto d
aw:bj= *_i32(a,uint32(H))
cV=int32(*_u8(a,uint32(bj)+16))
bk=bj+8
bl=cV
goto ax
ay:ea=Fn13772(m,c)
a=m.M
eb= *_i64(a,uint32(c)+8)
aR=eb
goto az
aA:g=0
goto x
aC:g=0
goto x
aD:bt= *_i32(a,uint32(g))
cZ=int32(*_u8(a,uint32(bt)+16))
bu=bt+8
bv=cZ
goto aE
c:b5= *(*int32)(unsafe.Add(a,_consts[33]))
if b5==0{goto t
}
j=b5
goto P
aF:K=Fn13251(m,28089216,9195895,4)
a=m.M
if K==0{goto m
}
bx=int32(*_u8(a,uint32(K)+8))
if bx==10{goto aH
}
bz=K
bA=bx
aI:if bA&255!=7{goto m
}
bB= *_i32(a,uint32(bz))
d= *(*int32)(unsafe.Add(a,_consts[39]))
cu= *_i64(a,uint32(d)+8)
if cu==0{goto aJ
}
aS=cu
aK:au= *_i32(a,uint32(bB)+16)
c5= *_i32(a,uint32(bB)+12)
bC= *_i32(a,uint32(au+(c5|base.I32_wrap_i64(aS))<<2))
if bC== -1{goto aL
}
av=bC+au
bD= *_i32(a,uint32(av)+24)
if bD==d{ax=av
goto z
}
L=av
N=bD
aM:ef= *_i64(a,uint32(L)+16)
if ef!=aS{goto n
}
if N==0{goto n
}
bE= *_i32(a,uint32(N)+16)
c6= *_i32(a,uint32(d)+16)
if bE!=c6{goto n
}
c7=Fn37983(m,N+20,d+20,bE)
a=m.M
if c7==0{ax=L
goto z
}
n:bF= *_i32(a,uint32(L)+12)
if bF== -1{goto aN
}
aw=bF+au
bG= *_i32(a,uint32(aw)+24)
if bG!=d{L=aw
N=bG
goto aM
}
ax=aw
z:h=ax
A:if h==0{goto m
}
bH=int32(*_u8(a,uint32(h)+8))
if bH==10{goto aO
}
bJ=h
bK=bH
aP:if bK&255!=6{goto aQ
}
bL=0
s= *_i32(a,uint32(bJ))
c9=int32(*_u8(a,uint32(s)+4))
if c9&64!=0{O=s
ay=bL
goto B
}
da= *_i32(a,uint32(s))
*_i32(a,uint32(s))=da+1
O=s
ay=bL
B: *(*uint8)(unsafe.Add(a,_consts[32]))=uint8(ay)
*(*int32)(unsafe.Add(a,_consts[33]))=O
bM=O
aR:if bM!=0{goto f
}
P=Fn13251(m,28089216,9182097,5)
a=m.M
if P==0{goto f
}
bN=int32(*_u8(a,uint32(P)+8))
if bN==10{goto aS
}
bP=P
bQ=bN
aT:if bQ&255!=7{goto f
}
bR= *_i32(a,uint32(bP))
e= *(*int32)(unsafe.Add(a,_consts[39]))
cv= *_i64(a,uint32(e)+8)
if cv==0{goto aU
}
aT=cv
aV:az= *_i32(a,uint32(bR)+16)
dd= *_i32(a,uint32(bR)+12)
bS= *_i32(a,uint32(az+(dd|base.I32_wrap_i64(aT))<<2))
if bS== -1{goto aW
}
aA=bS+az
bT= *_i32(a,uint32(aA)+24)
if bT==e{aC=aA
goto C
}
Q=aA
R=bT
aX:ei= *_i64(a,uint32(Q)+16)
if ei!=aT{goto o
}
if R==0{goto o
}
bU= *_i32(a,uint32(R)+16)
de= *_i32(a,uint32(e)+16)
if bU!=de{goto o
}
df=Fn37983(m,R+20,e+20,bU)
a=m.M
if df==0{aC=Q
goto C
}
o:bV= *_i32(a,uint32(Q)+12)
if bV== -1{goto aY
}
aB=bV+az
bW= *_i32(a,uint32(aB)+24)
if bW!=e{Q=aB
R=bW
goto aX
}
aC=aB
C:i=aC
D:if i==0{goto f
}
bX=int32(*_u8(a,uint32(i)+8))
if bX==10{goto aZ
}
bZ=i
b0=bX
a0:if b0&255!=6{goto a1
}
b1=0
t= *_i32(a,uint32(bZ))
dh=int32(*_u8(a,uint32(t)+4))
if dh&64!=0{S=t
aD=b1
goto E
}
di= *_i32(a,uint32(t))
*_i32(a,uint32(t))=di+1
S=t
aD=b1
E: *(*uint8)(unsafe.Add(a,_consts[32]))=uint8(aD)
*(*int32)(unsafe.Add(a,_consts[33]))=S
b2=S
a2:if b2==0{goto c
}
goto aG
m:db= *(*int32)(unsafe.Add(a,_consts[33]))
bM=db
goto aR
aH:by= *_i32(a,uint32(K))
c4=int32(*_u8(a,uint32(by)+16))
bz=by+8
bA=c4
goto aI
aJ:ed=Fn13772(m,d)
a=m.M
ee= *_i64(a,uint32(d)+8)
aS=ee
goto aK
aL:h=0
goto A
aN:h=0
goto A
aO:bI= *_i32(a,uint32(h))
c8=int32(*_u8(a,uint32(bI)+16))
bJ=bI+8
bK=c8
goto aP
aQ:O=0
ay=1
goto B
f:dj= *(*int32)(unsafe.Add(a,_consts[33]))
b2=dj
goto a2
aS:bO= *_i32(a,uint32(P))
dc=int32(*_u8(a,uint32(bO)+16))
bP=bO+8
bQ=dc
goto aT
aU:eg=Fn13772(m,e)
a=m.M
eh= *_i64(a,uint32(e)+8)
aT=eh
goto aV
aW:i=0
goto D
aY:i=0
goto D
aZ:bY= *_i32(a,uint32(i))
dg=int32(*_u8(a,uint32(bY)+16))
bZ=bY+8
b0=dg
goto a0
a1:S=0
aD=1
goto E
Q:b8=b7
goto R
g:d8= *_i32(a,uint32(ac)+4)
m.T0[d8].(func(*base.Module))(m)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
goto b
a3:aI=0
ch=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if ch==aI{W=b
X=aI
goto p
}
aJ=8891406
x=b
y=ch
a4:aK=int32(*_u8(a,uint32(x)))
if aK==0{goto a5
}
if y==aK{goto F
}
dT=Fn37838(m,y)
a=m.M
dU=Fn37838(m,aK)
a=m.M
if dT==dU{goto F
}
W=x
X=y
p:dV=Fn37838(m,X)
a=m.M
dW=int32(*_u8(a,uint32(W)))
dX=Fn37838(m,dW)
a=m.M
if dV-dX==0{ac=23374856
goto g
}
aL=0
cl=int32(*(*uint8)(unsafe.Add(a,_consts[44])))
if cl==aL{Y=b
Z=aL
goto q
}
aM=8913300
z=b
A=cl
a6:aN=int32(*_u8(a,uint32(z)))
if aN==0{goto a7
}
if A==aN{goto G
}
dY=Fn37838(m,A)
a=m.M
dZ=Fn37838(m,aN)
a=m.M
if dY==dZ{goto G
}
Y=z
Z=A
q:d0=Fn37838(m,Z)
a=m.M
d1=int32(*_u8(a,uint32(Y)))
d2=Fn37838(m,d1)
a=m.M
if d0-d2==0{ac=23374864
goto g
}
aO=0
cp=int32(*(*uint8)(unsafe.Add(a,_consts[45])))
if cp==aO{aa=b
ab=aO
goto r
}
aP=8958089
B=b
C=cp
a8:aQ=int32(*_u8(a,uint32(B)))
if aQ==0{goto a9
}
if C==aQ{goto H
}
d3=Fn37838(m,C)
a=m.M
d4=Fn37838(m,aQ)
a=m.M
if d3==d4{goto H
}
aa=B
ab=C
r:d5=Fn37838(m,ab)
a=m.M
d6=int32(*_u8(a,uint32(aa)))
d7=Fn37838(m,d6)
a=m.M
if d5-d7!=0{goto b
}
ac=23374872
goto g
T:cb= *(*int32)(unsafe.Add(a,_consts[46]))
dB= *_i32(a,uint32(cb)+16)
if dB==0{goto b
}
dC= *(*int32)(unsafe.Add(a,_consts[28]))
if dC!=2{goto b
}
dD=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
if dD==0{goto ba
}
dJ= *(*int32)(unsafe.Add(a,_consts[48]))
if dJ==0{goto bb
}
bc:dL= *(*int32)(unsafe.Add(a,_consts[35]))
dM= *_i32(a,uint32(dL)+8)
dN=m.T0[dM].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
bd: *(*int32)(unsafe.Add(a,_consts[28]))=1
Fn7365(m,8484836)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
goto U
ba:b=cb+20
aF=0
cc=int32(*(*uint8)(unsafe.Add(a,_consts[49])))
if cc==aF{U=b
V=aF
goto s
}
aG=9114400
u=b
v=cc
be:aH=int32(*_u8(a,uint32(u)))
if aH==0{goto bf
}
if v==aH{goto I
}
dE=Fn37838(m,v)
a=m.M
dF=Fn37838(m,aH)
a=m.M
if dE==dF{goto I
}
U=u
V=v
s:dG=Fn37838(m,V)
a=m.M
dH=int32(*_u8(a,uint32(U)))
dI=Fn37838(m,dH)
a=m.M
if dG-dI!=0{goto a3
}
ac=23374848
goto g
bg:U=ce
V=aF
goto s
bf:U=u
V=v
goto s
I:cd=1
ce=u+cd
cf=int32(*_u8(a,uint32(aG)))
if cf!=0{aG=aG+cd
u=ce
v=cf
goto be
}
goto bg
bb:dK=int32(*(*uint8)(unsafe.Add(a,_consts[50])))
if dK&1==0{goto bd
}
goto bc
V:dQ=int32(*_u8(a,uint32(w)+4))
if dQ&64!=0{goto J
}
dR= *_i32(a,uint32(w))
cg=dR-1
*_i32(a,uint32(w))=cg
if cg!=0{goto J
}
Fn11415(m,w)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
J: *(*int32)(unsafe.Add(a,_consts[33]))=0
goto b
bh:W=cj
X=aI
goto p
a5:W=x
X=y
goto p
F:ci=1
cj=x+ci
ck=int32(*_u8(a,uint32(aJ)))
if ck!=0{aJ=aJ+ci
x=cj
y=ck
goto a4
}
goto bh
bi:Y=cn
Z=aL
goto q
a7:Y=z
Z=A
goto q
G:cm=1
cn=z+cm
co=int32(*_u8(a,uint32(aM)))
if co!=0{aM=aM+cm
z=cn
A=co
goto a6
}
goto bi
K:aa=cr
ab=aO
goto r
a9:aa=B
ab=C
goto r
H:cq=1
cr=B+cq
cs=int32(*_u8(a,uint32(aP)))
if cs!=0{aP=aP+cq
B=cr
C=cs
goto a8
}
goto K
goto K
}
func Fn8616(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,bd,b,aq,be,ar,bf,C,c,as,at,au,bg,bh,bi,D int32
var av,E,aw,ax,ay,bj,bk,az,aA,R,S,T,U,bl,bm,l int32
var F,aB,bn,bo,d,G,aC,bp,bq,br,aD,n,o,V,bs,bt int32
var p,bu,aE,bv,bw,aF,W,aG,bx,H,aH,by,q,X,Y,I int32
var bz,Z,aa,r,aI,ab,aJ,aK,aL,ac,bA,aM,aN,aO,bB,g int32
var h,aP,bC,bD,e,J,aQ,bE,bF,bG,s,K,i,aR,bH,bI int32
var aS,bJ,ad,bK,bL,L,ae,aT,bM,N,aU,bN,t,af,ag,O int32
var bO,ah,ai,u,aV,aj,aW,aX,aY,ak,bP,aZ,a0,a1,bQ,j int32
var v,bR,bS,a2,bT,bU,w,a3,bV,bW,f,bX,a4,bY,bZ,a5 int32
var b0,x,b1,al,b2,a6,b3,b4,b5,b6,b7,b8,a7 int32
var a8,b9,ca,cb,y,a9,am,ba,an,P,cc,z,cd,ce,A,bb int64
var ao,bc,ap,Q,cf,B,cg,ch int64
_,_=b3,b7
k=0
a8=0
bd=m.G0
b=bd-112
m.G0=b
*_i32(a,uint32(b)+92)=k
*_i64(a,uint32(b)+80)=a8
*_i32(a,uint32(b)+76)=k
*_i64(a,uint32(b)+64)=a8
aq= *_i32(a,uint32(l0)+28)
if aq&-2!=2{goto n
}
ar=9
bf=int32(*_u8(a,uint32(l0)+56))
if bf!=7{goto o
}
C=l0- -64
c= *_i32(a,uint32(l0)+48)
as=int32(*_u8(a,uint32(l0)+72))
if as!=6{goto p
}
bi= *_i32(a,uint32(C))
*_i32(a,uint32(b)+92)=bi
q:D=0
i:av=1
if aq==2{l=av
goto e
}
E=l0+80
aw=int32(*_u8(a,uint32(l0)+88))
if aw==6{goto r
}
switch aw-1{case 0:goto s
default:case 3:goto t
}
ay=3
bj=Fn11533(m,E,b+76,b- -64,ay)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto j
}
az=E
aA=ay
u:R=az
S=aA
T=ar
U=29
k:Fn11503(m,T,S,0,U,R)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
b:m.G0=b+112
return
e:F= *_i32(a,uint32(c)+24)
if F==0{goto v
}
if l&D==1{goto w
}
y= *_i64(a,uint32(b)+80)
*_i64(a,uint32(b)+56)=y
q= *_i32(a,uint32(b)+92)
if q==0{goto x
}
X=1
Y=int32(*_i8(a,uint32(q)+20))
if 57<Y{h=X
z=y
goto f
}
I= *_i32(a,uint32(q)+16)
if Y<=47{goto y
}
z:Z=q+20
aa=b+56
r=0
aI=int32(*_u8(a,uint32(Z)))
ab=base.B2i32(aI==45)
aJ=Z+ab
a9=int64(*_i8(a,uint32(aJ)))
if base.B2i32(1<uint32(I))&base.B2i32(a9==48)!=0{g=r
goto c
}
if 19<I-ab{g=r
goto c
}
am=a9-48
*_i64(a,uint32(aa))=am
if aI==45{goto A
}
aK=1
B:if I!=aK{goto C
}
P=am
D:bB=int32(*_u8(a,uint32(Z)))
if bB==45{goto E
}
if P<0{g=r
goto c
}
F:g=1
c:cc= *_i64(a,uint32(b)+56)
h=g^1
z=cc
f: *_i64(a,uint32(b)+80)=z
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=0
if l!=0{goto G
}
A= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+32)=A
t= *_i32(a,uint32(b)+76)
if t==0{goto H
}
af=1
ag=int32(*_i8(a,uint32(t)+20))
if 57<ag{B=A
v=af
goto g
}
O= *_i32(a,uint32(t)+16)
if ag<=47{goto I
}
J:ah=t+20
ai=b+32
u=0
aV=int32(*_u8(a,uint32(ah)))
aj=base.B2i32(aV==45)
aW=ah+aj
bb=int64(*_i8(a,uint32(aW)))
if base.B2i32(1<uint32(O))&base.B2i32(bb==48)!=0{j=u
goto d
}
if 19<O-aj{j=u
goto d
}
ao=bb-48
*_i64(a,uint32(ai))=ao
if aV==45{goto K
}
aX=1
L:if O!=aX{goto M
}
Q=ao
N:bQ=int32(*_u8(a,uint32(ah)))
if bQ==45{goto O
}
if Q<0{j=u
goto d
}
P:j=1
d:cf= *_i64(a,uint32(b)+32)
B=cf
v=j^1
g: *_i64(a,uint32(b)+64)=B
*_i32(a,uint32(b)+24)=0
*_i64(a,uint32(b)+16)=0
bR=Fn13257(m,F)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bR
a2= *_i32(a,uint32(c)+20)
if a2==0{goto b
}
bT= *_i32(a,uint32(c)+8)
bU= *_i32(a,uint32(c)+16)
w=bU
a3=a2
Q:bV=int32(*_u8(a,uint32(w+8)))
switch bV{case 0:goto h
default:f=w
case 10:goto R
}
S:if D!=0{goto T
}
bZ= *_i32(a,uint32(b)+92)
cg= *_i64(a,uint32(b)+80)
a5=Fn8617(m,f,bZ,cg,h,b+40,b+96)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if a5==0{goto h
}
x=a5
l:b1= *_i32(a,uint32(b)+76)
ch= *_i64(a,uint32(b)+64)
al=Fn8617(m,f,b1,ch,v,b+16,b)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
a6= *_i32(a,uint32(l1))
if al!=0{goto U
}
b7=Fn13301(m,a6,x)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
h:a7=a3-1
if a7!=0{w=w+(32-bT<<2&16)
a3=a7
goto Q
}
goto b
j:l=0
goto e
r:bm= *_i32(a,uint32(E))
*_i32(a,uint32(b)+76)=bm
goto j
n:Fn11502(m,2,3)
a=m.M
be=m.ExcPending
if be==0{R=k
S=k
T=1
U=0
goto k
}
a:return
o:R=l0+48
S=1
T=ar
U=6
goto k
p:switch as-1{case 0:goto V
default:case 3:goto W
}
au=2
bg=Fn11533(m,C,b+92,b+80,au)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto q
}
az=C
aA=au
goto u
V: *_i32(a,uint32(b)+92)=0
D=1
goto i
W:at=0
*_i32(a,uint32(b)+92)=at
b9= *_i64(a,uint32(C))
*_i64(a,uint32(b)+80)=b9
D=at
goto i
s: *_i32(a,uint32(b)+76)=0
l=av
goto e
t:ax=0
*_i32(a,uint32(b)+76)=ax
ca= *_i64(a,uint32(E))
*_i64(a,uint32(b)+64)=ca
l=ax
goto e
v: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
w:aB=Fn13257(m,F)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aB
Fn13263(m,aB)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
d= *_i32(a,uint32(l1))
G= *_i32(a,uint32(d)+20)
aC= *_i32(a,uint32(c)+20)
if aC!=0{goto X
}
H=G
aH=G
Y: *_i32(a,uint32(d)+20)=H
*_i32(a,uint32(d)+32)=0
*_i64(a,uint32(d)+40)=base.I64_extend_i32_u(H)
by= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=by+(H-aH)
goto b
X:bp= *_i32(a,uint32(c)+8)
bq= *_i32(a,uint32(d)+16)
br= *_i32(a,uint32(c)+16)
aD=aC
n=br
o=bq+G<<4
V=G
Z:bs=int32(*_u8(a,uint32(n+8)))
switch bs{case 0:aF=o
W=V
goto aa
default:p=n
case 10:goto ab
}
ac:bu=int32(*_u8(a,uint32(p)+9))
if bu!=0{goto ad
}
ae:cb= *_i64(a,uint32(p))
bw= *_i32(a,uint32(p)+8)
*_i32(a,uint32(o)+8)=bw
*_i64(a,uint32(o))=cb
aF=o+16
W=V+1
aa:aG=aD-1
if aG!=0{aD=aG
n=n+(32-bp<<2&16)
o=aF
V=W
goto Z
}
bx= *_i32(a,uint32(d)+20)
H=W
aH=bx
goto Y
ab:bt= *_i32(a,uint32(n))
p=bt+8
goto ac
ad:aE= *_i32(a,uint32(p))
bv= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=bv+1
goto ae
x:h=0
z=y
goto f
y:if Y!=45{h=X
z=y
goto f
}
bz=int32(*_u8(a,uint32(q)+21))
if uint32((bz-58)&255)<246{h=X
z=y
goto f
}
goto z
A:aK=2
goto B
C:aL=ab^ -1+I
ba=am
ac=aJ+1
af:bA=int32(*_u8(a,uint32(ac)))
aM=bA-48
if 9<uint32(aM&255){g=r
goto c
}
an=ba*10+base.I64_extend_i32_u(aM)&255
*_i64(a,uint32(aa))=an
aN=1
aO=aL-aN
if aO!=0{aL=aO
ba=an
ac=ac+aN
goto af
}
P=an
goto D
E:if P-1<0{g=r
goto c
}
*_i64(a,uint32(aa))=0-P
goto F
G:aP=Fn13257(m,F)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aP
Fn13263(m,aP)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
e= *_i32(a,uint32(l1))
J= *_i32(a,uint32(e)+20)
aQ= *_i32(a,uint32(c)+20)
if aQ!=0{goto ag
}
N=J
aU=J
ah: *_i32(a,uint32(e)+20)=N
*_i32(a,uint32(e)+32)=0
*_i64(a,uint32(e)+40)=base.I64_extend_i32_u(N)
bN= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=bN+(N-aU)
goto b
ag:bE= *_i32(a,uint32(c)+8)
bF= *_i32(a,uint32(e)+16)
bG= *_i32(a,uint32(c)+16)
s=bG
K=J
i=bF+J<<4
aR=aQ
ai:bH=int32(*_u8(a,uint32(s+8)))
switch bH{case 0:L=K
ae=i
goto m
default:aS=s
case 10:goto aj
}
ak:bJ= *_i32(a,uint32(b)+92)
cd= *_i64(a,uint32(b)+80)
ad=Fn8617(m,aS,bJ,cd,h,b+40,b+96)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
if ad==0{L=K
ae=i
goto m
}
ce= *_i64(a,uint32(ad))
bL= *_i32(a,uint32(ad)+8)
*_i32(a,uint32(i)+8)=bL
*_i64(a,uint32(i))=ce
L=K+1
ae=i+16
m:aT=aR-1
if aT!=0{s=s+(32-bE<<2&16)
K=L
i=ae
aR=aT
goto ai
}
bM= *_i32(a,uint32(e)+20)
N=L
aU=bM
goto ah
aj:bI= *_i32(a,uint32(s))
aS=bI+8
goto ak
H:B=A
v=k
goto g
I:if ag!=45{B=A
v=af
goto g
}
bO=int32(*_u8(a,uint32(t)+21))
if uint32((bO-58)&255)<246{B=A
v=af
goto g
}
goto J
K:aX=2
goto L
M:aY=aj^ -1+O
bc=ao
ak=aW+1
al:bP=int32(*_u8(a,uint32(ak)))
aZ=bP-48
if 9<uint32(aZ&255){j=u
goto d
}
ap=bc*10+base.I64_extend_i32_u(aZ)&255
*_i64(a,uint32(ai))=ap
a0=1
a1=aY-a0
if a1!=0{aY=a1
bc=ap
ak=ak+a0
goto al
}
Q=ap
goto N
O:if Q-1<0{j=u
goto d
}
*_i64(a,uint32(ai))=0-Q
goto P
R:bW= *_i32(a,uint32(w))
f=bW+8
goto S
T:bX=int32(*_u8(a,uint32(f)+9))
if bX==0{x=f
goto l
}
a4= *_i32(a,uint32(f))
bY= *_i32(a,uint32(a4))
*_i32(a,uint32(a4))=bY+1
x=f
goto l
U:b3=Fn11573(m,a6,al,x)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
Fn13803(m,x)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
Fn13803(m,al)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto h
goto h
}
func Fn8622(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,aK,aL,U,e,V,W,aM,h,X,aN,I,aO,Y,aP,aQ int32
var J,K,L,N,aR,f,Z,aS,aa,aT,ab,aU,aV,aW,O,ac int32
var aX,ad,b,A,ae,aY,aZ,af,B,ag,a0,a1,a2,a3,i,a4 int32
var C,a5,a6,a7,ah,a8,o,a9,ai,ba,j,bb,aj,bc,ak,bd int32
var be,bf,bg,al,bh,am,an,k,bi,bj,ao,bk,bl,bm,ap,aq int32
var ar,bn,as,at,bo,bp,bq,br,bs,c,D,l,bt,bu,p,E int32
var au,bv,bw,q,P,av,aw,r,d,ax,bx,s,t,ay,by,u int32
var F,az,aA,v,n,bz,w,g,aB,bA,bB,bC,x,y,G,bD int32
var bE,Q,R,bF,aC,aD,S,aE,bG,bH,bI,bJ,aF,bK,bL,bM int32
var bN,aG,bO int32
var bP,H,bQ,aH,aI,T,bR,aJ,bS,bT,bU,bV,bW,bX,bY,bZ int64
var b0,b1,b2,b3,b4 int64
_,_,_,_,_=bd,bf,bF,bG,bI
z=0
aK=m.G0
aL=m.G4
if aK-aL<65536{goto m
}
U=m.G0
e=U+ -64
m.G0=e
*_i64(a,uint32(e)+56)=2
V= *_i32(a,uint32(l0)+28)
if uint32(V-3)<=4294967293{goto n
}
h=l0+48
X=9
aN=int32(*_u8(a,uint32(l0)+56))
if aN!=7{goto o
}
if V==1{goto f
}
I=l0- -64
aO=int32(*_u8(a,uint32(l0)+72))
if aO==4{goto p
}
Y=2
aP=Fn11526(m,I,U+-8,Y)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto f
}
J=X
K=Y
L=I
N=0
h:Fn11503(m,J,K,0,N,L)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
b:m.G0=e- -64
return
m:base.Wasm_trap_unreachable()
for{}
f:f= *_i32(a,uint32(h))
Z= *_i32(a,uint32(f)+24)
if uint32(Z)<=1{goto q
}
H= *_i64(a,uint32(e)+56)
if H==2{goto r
}
aI=H&-9-1
if 5<uint64(aI){goto i
}
switch base.I32_wrap_i64(aI)-1{case 0:goto s
case 1,2:goto i
case 3:goto t
case 4:goto u
default:k=6619
}
d:bi=int32(*_u8(a,uint32(l0)+57))
if bi==0{goto j
}
bj=int32(*_u8(a,uint32(f)+4))
if bj&192!=0{goto j
}
ao=1
bk= *_i32(a,uint32(f))
if bk==ao{ap=f
aq=ao
goto v
}
j:bl=Fn13279(m,f)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
ap=bl
aq=0
v: *_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ap
ar= *_i32(a,uint32(h))
bn= *_i32(a,uint32(ar)+24)
as=40
at=bn*as+as
bo=int32(*_u8(a,uint32(ar)+4))
if bo&128!=0{goto w
}
br=Fn11462(m,at)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
c=br
x:D= *_i32(a,uint32(h))
l= *_i32(a,uint32(D)+20)
bt=int32(*_u8(a,uint32(D)+8))
if bt&4!=0{goto y
}
if l==0{goto z
}
av= *_i32(a,uint32(D)+16)
aw=0
if l!=1{goto A
}
v=aw
n=av
B:bz=int32(*_u8(a,uint32(n)+8))
if bz==0{g=v
goto c
}
w=c+v*40
b0= *_i64(a,uint32(n)+24)
*_i64(a,uint32(w)+24)=b0
b1= *_i64(a,uint32(n)+16)
*_i64(a,uint32(w)+16)=b1
b2= *_i64(a,uint32(n)+8)
*_i64(a,uint32(w)+8)=b2
b3= *_i64(a,uint32(n))
*_i64(a,uint32(w))=b3
*_i32(a,uint32(w)+32)=v
g=v+1
c:aB=40
*_i32(a,uint32(c+g*aB)+8)=0
Fn13751(m,c,g,aB,k,6626)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *(*int32)(unsafe.Add(a,_consts[0]))
if bB!=0{goto k
}
bC=int32(*_u8(a,uint32(c)+48))
if bC==0{goto k
}
x=c
y=c+88
C:G=y-48
bD=m.T0[k].(func(*base.Module,int32,int32)int32)(m,x,G)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
if bD!=0{goto D
}
Q= *_i32(a,uint32(x)+32)
R= *_i32(a,uint32(y-16))
bF=base.B2i32(uint32(R)<uint32(Q))
if uint32(R)<uint32(Q){goto E
}
aC=x
F:aD= *_i32(a,uint32(l1))
if uint32(R)<uint32(Q){goto G
}
S=G
H:aE= *_i32(a,uint32(S)+24)
if aE==0{goto I
}
bI=Fn13309(m,aD,aE)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
J:aF=aC
K:bK=int32(*_u8(a,uint32(y)))
if bK!=0{x=aF
y=y+40
goto C
}
k:bL= *_i32(a,uint32(h))
bM=int32(*_u8(a,uint32(bL)+4))
if bM&128!=0{goto L
}
Fn11415(m,c)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
M:if aq==0{goto b
}
aG= *_i32(a,uint32(l1))
bO= *_i32(a,uint32(aG))
*_i32(a,uint32(aG))=bO+1
goto b
n:W=1
Fn11502(m,W,2)
a=m.M
aM=m.ExcPending
if aM==0{J=W
K=z
L=z
N=0
goto h
}
a:return
o:J=X
K=1
L=h
N=6
goto h
p:bP= *_i64(a,uint32(I))
*_i64(a,uint32(e)+56)=bP
goto f
q:aS= *_i32(a,uint32(l0)+52)
aa= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l1)+8)=aa
*_i32(a,uint32(l1)+4)=aS
*_i32(a,uint32(l1))=f
if aa&65280==0{goto b
}
aT= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aT+1
goto b
r:ab=0
Fn13253(m,e,Z,ab,ab)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV=Fn13254(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aV
O= *_i32(a,uint32(h))
ac= *_i32(a,uint32(O)+20)
if ac!=0{goto N
}
O:Fn13313(m,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
N:aX= *_i32(a,uint32(O)+16)
ad=ac
b=aX
A=z
ae=z
P:aY=int32(*_u8(a,uint32(O)+8))
if aY&4!=0{goto Q
}
aZ= *_i32(a,uint32(b)+24)
bQ= *_i64(a,uint32(b)+16)
af=A
aH=bQ
B=aZ
ag=b+32
R:a0=int32(*_u8(a,uint32(b)+8))
switch a0{case 0:goto g
default:case 6:goto S
}
i=Fn13655(m,b)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
C=Fn13298(m,e,i)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if i==0{o=C
goto e
}
a6=int32(*_u8(a,uint32(i)+4))
if a6&64!=0{o=C
goto e
}
a7= *_i32(a,uint32(i))
ah=a7-1
*_i32(a,uint32(i))=ah
if ah!=0{o=C
goto e
}
Fn11415(m,i)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
o=C
e:if o==0{goto g
}
a9=int32(*_u8(a,uint32(b)+8))
if a9!=10{j=b
goto l
}
ai= *_i32(a,uint32(b))
ba= *_i32(a,uint32(ai))
if ba!=1{j=b
goto l
}
j=ai+8
l:bb=int32(*_u8(a,uint32(j)+9))
if bb!=0{goto T
}
U:ak= *_i32(a,uint32(l1))
if B!=0{goto V
}
bf=Fn13300(m,ak,aH,j)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
g:al=ad-1
if al!=0{ad=al
b=ag
A=af
ae=B
goto P
}
goto O
Q:af=A+1
aH=base.I64_extend_i32_u(A)
B=ae
ag=b+16
goto R
S:a1= *_i32(a,uint32(b))
a2=Fn13298(m,e,a1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
o=a2
goto e
T:aj= *_i32(a,uint32(j))
bc= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=bc+1
goto U
V:bd=Fn13285(m,ak,B,j)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto g
i:k=6625
goto d
t:k=6624
goto d
u:if H&8==0{goto W
}
an=6623
X:k=an
goto d
s:if H&8==0{goto Y
}
am=6621
Z:k=am
goto d
Y:am=6620
goto Z
W:an=6622
goto X
w:bp=Fn11413(m,at)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
c=bp
goto x
y:if l==0{goto aa
}
bu= *_i32(a,uint32(D)+16)
p=0
E=bu
T=0
ab:au=E+8
bv=int32(*_u8(a,uint32(au)))
if bv!=0{goto ac
}
P=p
ad:aJ=T+1
if uint64(aJ)<uint64(base.I64_extend_i32_u(l)){p=P
E=E+16
T=aJ
goto ab
}
g=P
goto c
aa:g=0
goto c
ac:bw= *_i32(a,uint32(au))
bR= *_i64(a,uint32(E))
q=c+p*40
*_i32(a,uint32(q)+32)=p
*_i32(a,uint32(q)+24)=0
*_i64(a,uint32(q)+16)=T
*_i32(a,uint32(q)+8)=bw
*_i64(a,uint32(q))=bR
P=p+1
goto ad
z:g=0
goto c
A:r=aw
d=av
ax=l& -2
ae:bx=int32(*_u8(a,uint32(d+8)))
if bx!=0{goto af
}
t=r
ag:ay=d+40
by=int32(*_u8(a,uint32(ay)))
if by!=0{goto ah
}
F=t
ai:az=d- -64
aA=ax-2
if aA!=0{r=F
d=az
ax=aA
goto ae
}
if l&1==0{g=F
goto c
}
v=F
n=az
goto B
af:s=c+r*40
bS= *_i64(a,uint32(d)+24)
*_i64(a,uint32(s)+24)=bS
bT= *_i64(a,uint32(d)+16)
*_i64(a,uint32(s)+16)=bT
bU= *_i64(a,uint32(d)+8)
*_i64(a,uint32(s)+8)=bU
bV= *_i64(a,uint32(d))
*_i64(a,uint32(s))=bV
*_i32(a,uint32(s)+32)=r
t=r+1
goto ag
ah:u=c+t*40
bW= *_i64(a,uint32(d+56))
*_i64(a,uint32(u)+24)=bW
bX= *_i64(a,uint32(d+48))
*_i64(a,uint32(u)+16)=bX
bY= *_i64(a,uint32(ay))
*_i64(a,uint32(u)+8)=bY
bZ= *_i64(a,uint32(d+32))
*_i64(a,uint32(u))=bZ
*_i32(a,uint32(u)+32)=t
F=t+1
goto ai
D:aF=G
goto K
E:aC=G
goto F
G:S=x
goto H
I:b4= *_i64(a,uint32(S)+16)
bG=Fn13312(m,aD,b4)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
goto J
L:Fn38023(m,c)
a=m.M
goto M
}
func Fn10108(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var cC,b,cD,d,e,cE,cF,a4,cG,a5,r,cH,aj,a6,cI,cJ int32
var a7,cK,a8,s,cL,ak,a9,al,cM,cN,ba,t,cO,am,bb,bc int32
var cP,an,K,cQ,L,aa,cR,bd,cS,ao,be,cT,ap,bf,c,bg int32
var cU,cV,cW,u,bh,cX,cY,cZ,N,ab,aq,bi,c0,c1,f,ar int32
var O,ac,as,bj,c2,c3,P,bk,at,bl,c4,bm,bn,bo,g,h int32
var c5,c6,bp,c7,bq,v,c8,au,br,c9,da,bs,db,bt,w,dc int32
var av,bu,aw,dd,de,bv,x,df,ax,bw,bx,dg,ay,Q,dh,R int32
var ad,di,by,dj,az,bz,dk,aA,bA,i,j,dl,dm,bB,dn,bC int32
var y,do,aB,bD,dp,dq,bE,dr,bF,z,ds,aC,bG,aD,dt,du int32
var bH,A,dv,aE,bI,bJ,dw,aF,S,dx,T,ae,dy,bK,dz,aG int32
var bL,dA,aH,bM,dB,dC,dD,bN,dE,af,bO,dF,dG,dH,bP,dI int32
var dJ,aI,dK,k,l,dL,dM,bQ,dN,bR,B,dO,aJ,bS,dP,dQ int32
var bT,dR,bU,C,dS,aK,bV,aL,dT,dU,bW,D,dV,aM,bX,bY int32
var dW,aN,U,dX,V,ag,dY,bZ,dZ,aO,b0,d0,aP,b1,d1,d2 int32
var d3,d4,n,o,d5,d6,b2,d7,b3,E,d8,aQ,b4,d9,ea,b5 int32
var eb,b6,F,ec,aR,b7,aS,ed,ee,b8,G,ef,aT,b9,ca,eg int32
var aU,W,eh,X,ah,ei,cb,ej,aV,cc,ek,aW,cd,el,em,en int32
var eo,p,q,ep,eq,ce,er,cf,H,es,aX,cg,et,eu,ch,ev int32
var ci,I,ew,aY,cj,aZ,ex,ey,ck,J,ez,a0,cl,cm,eA,a1 int32
var Y,eB,Z,ai,eC,cn,eD,a2,co,eE,a3,cp int32
var cq,cr,cs,ct,cu,cv,cw,cx,eF,eG,cy,cz,cA,cB int64
cC=m.G0
b=cC-112
m.G0=b
cD= *_i32(a,uint32(l2)+52)
if cD==0{goto v
}
c= *_i32(a,uint32(l1)+8)
bg= *_i32(a,uint32(l2)+12)
if bg!=0{goto w
}
u=0
x:bh= *_i32(a,uint32(l2)+8)
if bh==0{goto e
}
cX= *_i32(a,uint32(bh)+8)
cY=Fn37981(m,cX,0,10)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
switch cY{case 0:goto e
case 1:bm=28089216
goto f
case 2:bn=1
goto g
default:}
i=Fn38022(m,24)
a=m.M
cu=0
*_i64(a,uint32(i)+4)=cu
*_i32(a,uint32(i))=8649546
*_i64(a,uint32(i)+12)=cu
*_i32(a,uint32(i)+20)=0
j=Fn38022(m,24)
a=m.M
cv=0
*_i64(a,uint32(j)+4)=cv
*_i32(a,uint32(j))=8965495
*_i64(a,uint32(j)+12)=cv
*_i32(a,uint32(j)+20)=0
dl= *_i32(a,uint32(l0))
dm= *(*int32)(unsafe.Add(a,_consts[51]))
bB= *_i32(a,uint32(dm<<2)+uint32(_consts[52]))
dn=Fn37997(m,bB)
a=m.M
bC=0
y=Fn38022(m,20)
a=m.M
*_i32(a,uint32(y)+4)=6
*_i32(a,uint32(y))=8530283
do=Fn9952(m,bB,dn)
a=m.M
*_i32(a,uint32(y)+16)=bC
*_i32(a,uint32(y)+12)=bC
*_i32(a,uint32(y)+8)=do
aB=dl+8
y:bD= *_i32(a,uint32(aB))
if bD!=0{aB=bD+12
goto y
}
*_i32(a,uint32(aB))=y
dp= *_i32(a,uint32(l0))
dq= *(*int32)(unsafe.Add(a,_consts[53]))
bE= *_i32(a,uint32(dq<<2)+uint32(_consts[54]))
dr=Fn37997(m,bE)
a=m.M
bF=0
z=Fn38022(m,20)
a=m.M
*_i32(a,uint32(z)+4)=6
*_i32(a,uint32(z))=8711517
ds=Fn9952(m,bE,dr)
a=m.M
*_i32(a,uint32(z)+16)=bF
*_i32(a,uint32(z)+12)=bF
*_i32(a,uint32(z)+8)=ds
aC=dp+8
z:bG= *_i32(a,uint32(aC))
if bG!=0{aC=bG+12
goto z
}
*_i32(a,uint32(aC))=z
*_i32(a,uint32(b)+80)=3
aD=Fn9949(m,8447544,b+80)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=Fn37997(m,aD)
a=m.M
bH=0
A=Fn38022(m,20)
a=m.M
*_i32(a,uint32(A)+4)=4
*_i32(a,uint32(A))=8984818
dv=Fn9952(m,aD,du)
a=m.M
*_i32(a,uint32(A)+16)=bH
*_i32(a,uint32(A)+12)=bH
*_i32(a,uint32(A)+8)=dv
Fn38023(m,aD)
a=m.M
aE=i+8
A:bI= *_i32(a,uint32(aE))
if bI!=0{aE=bI+12
goto A
}
*_i32(a,uint32(aE))=A
bJ=8561648
dw=Fn37997(m,bJ)
a=m.M
aF=dw+1
S=Fn38022(m,aF)
a=m.M
if S==0{goto h
}
if aF==0{goto h
}
base.MemoryCopy(m,S,bJ,aF)
h:dx=Fn37997(m,S)
a=m.M
T=Fn38022(m,16)
a=m.M
*_i64(a,uint32(T)+4)=1
ae= *_i32(a,uint32(j)+4)
if ae!=0{goto B
}
C: *_i32(a,uint32(T)+12)=dx
*_i32(a,uint32(T))=S
*_i32(a,uint32(j)+4)=T
dz=Fn38006(m,S,9357596)
a=m.M
if dz!=0{goto D
}
E:aG=i+12
F:bL= *_i32(a,uint32(aG))
if bL!=0{aG=bL+16
goto F
}
*_i32(a,uint32(aG))=j
dA= *_i32(a,uint32(l0))
aH=dA+12
G:bM= *_i32(a,uint32(aH))
if bM!=0{aH=bM+16
goto G
}
*_i32(a,uint32(aH))=i
b:m.G0=b+112
return
v:d=Fn38022(m,24)
a=m.M
cq=0
*_i64(a,uint32(d)+4)=cq
*_i32(a,uint32(d))=8649546
*_i64(a,uint32(d)+12)=cq
*_i32(a,uint32(d)+20)=0
e=Fn38022(m,24)
a=m.M
cr=0
*_i64(a,uint32(e)+4)=cr
*_i32(a,uint32(e))=8965495
*_i64(a,uint32(e)+12)=cr
*_i32(a,uint32(e)+20)=0
cE= *_i32(a,uint32(l0))
cF= *(*int32)(unsafe.Add(a,_consts[51]))
a4= *_i32(a,uint32(cF<<2)+uint32(_consts[52]))
cG=Fn37997(m,a4)
a=m.M
a5=0
r=Fn38022(m,20)
a=m.M
*_i32(a,uint32(r)+4)=6
*_i32(a,uint32(r))=8530283
cH=Fn9952(m,a4,cG)
a=m.M
*_i32(a,uint32(r)+16)=a5
*_i32(a,uint32(r)+12)=a5
*_i32(a,uint32(r)+8)=cH
aj=cE+8
H:a6= *_i32(a,uint32(aj))
if a6!=0{aj=a6+12
goto H
}
*_i32(a,uint32(aj))=r
cI= *_i32(a,uint32(l0))
cJ= *(*int32)(unsafe.Add(a,_consts[53]))
a7= *_i32(a,uint32(cJ<<2)+uint32(_consts[54]))
cK=Fn37997(m,a7)
a=m.M
a8=0
s=Fn38022(m,20)
a=m.M
*_i32(a,uint32(s)+4)=6
*_i32(a,uint32(s))=8711517
cL=Fn9952(m,a7,cK)
a=m.M
*_i32(a,uint32(s)+16)=a8
*_i32(a,uint32(s)+12)=a8
*_i32(a,uint32(s)+8)=cL
ak=cI+8
I:a9= *_i32(a,uint32(ak))
if a9!=0{ak=a9+12
goto I
}
*_i32(a,uint32(ak))=s
*_i32(a,uint32(b))=3
al=Fn9949(m,8447544,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN=Fn37997(m,al)
a=m.M
ba=0
t=Fn38022(m,20)
a=m.M
*_i32(a,uint32(t)+4)=4
*_i32(a,uint32(t))=8984818
cO=Fn9952(m,al,cN)
a=m.M
*_i32(a,uint32(t)+16)=ba
*_i32(a,uint32(t)+12)=ba
*_i32(a,uint32(t)+8)=cO
Fn38023(m,al)
a=m.M
am=d+8
J:bb= *_i32(a,uint32(am))
if bb!=0{am=bb+12
goto J
}
*_i32(a,uint32(am))=t
bc=8561648
cP=Fn37997(m,bc)
a=m.M
an=cP+1
K=Fn38022(m,an)
a=m.M
if K==0{goto i
}
if an==0{goto i
}
base.MemoryCopy(m,K,bc,an)
i:cQ=Fn37997(m,K)
a=m.M
L=Fn38022(m,16)
a=m.M
*_i64(a,uint32(L)+4)=1
aa= *_i32(a,uint32(e)+4)
if aa!=0{goto K
}
L: *_i32(a,uint32(L)+12)=cQ
*_i32(a,uint32(L))=K
*_i32(a,uint32(e)+4)=L
cS=Fn38006(m,K,9357596)
a=m.M
if cS!=0{goto M
}
N:ao=d+12
O:be= *_i32(a,uint32(ao))
if be!=0{ao=be+16
goto O
}
*_i32(a,uint32(ao))=e
cT= *_i32(a,uint32(l0))
ap=cT+12
P:bf= *_i32(a,uint32(ap))
if bf!=0{ap=bf+16
goto P
}
*_i32(a,uint32(ap))=d
goto b
a:return
K:cR= *_i32(a,uint32(aa)+4)
if cR==0{goto j
}
bd= *_i32(a,uint32(aa))
if bd==0{goto j
}
Fn38023(m,bd)
a=m.M
j:Fn38023(m,aa)
a=m.M
goto L
M: *_i32(a,uint32(L)+8)=1
goto N
w:cU= *_i32(a,uint32(bg)+8)
cV=Fn37981(m,cU,0,10)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
u=cV
goto x
k:dE= *_i32(a,uint32(c)+28)
*_i32(a,uint32(dE))=bN
af= *_i32(a,uint32(c)+4)
bO= *_i32(a,uint32(l2)+48)
if bO!=0{goto Q
}
R:if bn!=0{goto S
}
*(*int32)(unsafe.Add(a,_consts[55]))=1
el= *_i32(a,uint32(l0))
em= *_i32(a,uint32(l2)+52)
en=Fn10099(m,el,em,c)
a=m.M
eo=m.ExcPending
if eo!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[55]))=0
if en!= -1{goto l
}
*_i32(a,uint32(c)+4)=af
p=Fn38022(m,24)
a=m.M
cA=0
*_i64(a,uint32(p)+4)=cA
*_i32(a,uint32(p))=8649546
*_i64(a,uint32(p)+12)=cA
*_i32(a,uint32(p)+20)=0
q=Fn38022(m,24)
a=m.M
cB=0
*_i64(a,uint32(q)+4)=cB
*_i32(a,uint32(q))=8965495
*_i64(a,uint32(q)+12)=cB
*_i32(a,uint32(q)+20)=0
ep= *_i32(a,uint32(l0))
eq= *(*int32)(unsafe.Add(a,_consts[51]))
ce= *_i32(a,uint32(eq<<2)+uint32(_consts[52]))
er=Fn37997(m,ce)
a=m.M
cf=0
H=Fn38022(m,20)
a=m.M
*_i32(a,uint32(H)+4)=6
*_i32(a,uint32(H))=8530283
es=Fn9952(m,ce,er)
a=m.M
*_i32(a,uint32(H)+16)=cf
*_i32(a,uint32(H)+12)=cf
*_i32(a,uint32(H)+8)=es
aX=ep+8
T:cg= *_i32(a,uint32(aX))
if cg!=0{aX=cg+12
goto T
}
*_i32(a,uint32(aX))=H
et= *_i32(a,uint32(l0))
eu= *(*int32)(unsafe.Add(a,_consts[53]))
ch= *_i32(a,uint32(eu<<2)+uint32(_consts[54]))
ev=Fn37997(m,ch)
a=m.M
ci=0
I=Fn38022(m,20)
a=m.M
*_i32(a,uint32(I)+4)=6
*_i32(a,uint32(I))=8711517
ew=Fn9952(m,ch,ev)
a=m.M
*_i32(a,uint32(I)+16)=ci
*_i32(a,uint32(I)+12)=ci
*_i32(a,uint32(I)+8)=ew
aY=et+8
U:cj= *_i32(a,uint32(aY))
if cj!=0{aY=cj+12
goto U
}
*_i32(a,uint32(aY))=I
*_i32(a,uint32(b)+64)=300
aZ=Fn9949(m,8447544,b- -64)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=Fn37997(m,aZ)
a=m.M
ck=0
J=Fn38022(m,20)
a=m.M
*_i32(a,uint32(J)+4)=4
*_i32(a,uint32(J))=8984818
ez=Fn9952(m,aZ,ey)
a=m.M
*_i32(a,uint32(J)+16)=ck
*_i32(a,uint32(J)+12)=ck
*_i32(a,uint32(J)+8)=ez
Fn38023(m,aZ)
a=m.M
a0=p+8
V:cl= *_i32(a,uint32(a0))
if cl!=0{a0=cl+12
goto V
}
*_i32(a,uint32(a0))=J
cm=8392802
eA=Fn37997(m,cm)
a=m.M
a1=eA+1
Y=Fn38022(m,a1)
a=m.M
if Y==0{goto m
}
if a1==0{goto m
}
base.MemoryCopy(m,Y,cm,a1)
m:eB=Fn37997(m,Y)
a=m.M
Z=Fn38022(m,16)
a=m.M
*_i64(a,uint32(Z)+4)=1
ai= *_i32(a,uint32(q)+4)
if ai!=0{goto W
}
X: *_i32(a,uint32(Z)+12)=eB
*_i32(a,uint32(Z))=Y
*_i32(a,uint32(q)+4)=Z
eD=Fn38006(m,Y,9357596)
a=m.M
if eD!=0{goto Y
}
Z:a2=p+12
aa:co= *_i32(a,uint32(a2))
if co!=0{a2=co+16
goto aa
}
*_i32(a,uint32(a2))=q
eE= *_i32(a,uint32(l0))
a3=eE+12
ab:cp= *_i32(a,uint32(a3))
if cp!=0{a3=cp+16
goto ab
}
*_i32(a,uint32(a3))=p
goto b
ac:dB= *_i32(a,uint32(bo)+8)
dC=Fn37981(m,dB,0,10)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
bN=dC
goto k
ad:g=Fn38022(m,24)
a=m.M
cs=0
*_i64(a,uint32(g)+4)=cs
*_i32(a,uint32(g))=8649546
*_i64(a,uint32(g)+12)=cs
*_i32(a,uint32(g)+20)=0
h=Fn38022(m,24)
a=m.M
ct=0
*_i64(a,uint32(h)+4)=ct
*_i32(a,uint32(h))=8965495
*_i64(a,uint32(h)+12)=ct
*_i32(a,uint32(h)+20)=0
c5= *_i32(a,uint32(l0))
c6= *(*int32)(unsafe.Add(a,_consts[51]))
bp= *_i32(a,uint32(c6<<2)+uint32(_consts[52]))
c7=Fn37997(m,bp)
a=m.M
bq=0
v=Fn38022(m,20)
a=m.M
*_i32(a,uint32(v)+4)=6
*_i32(a,uint32(v))=8530283
c8=Fn9952(m,bp,c7)
a=m.M
*_i32(a,uint32(v)+16)=bq
*_i32(a,uint32(v)+12)=bq
*_i32(a,uint32(v)+8)=c8
au=c5+8
ae:br= *_i32(a,uint32(au))
if br!=0{au=br+12
goto ae
}
*_i32(a,uint32(au))=v
c9= *_i32(a,uint32(l0))
da= *(*int32)(unsafe.Add(a,_consts[53]))
bs= *_i32(a,uint32(da<<2)+uint32(_consts[54]))
db=Fn37997(m,bs)
a=m.M
bt=0
w=Fn38022(m,20)
a=m.M
*_i32(a,uint32(w)+4)=6
*_i32(a,uint32(w))=8711517
dc=Fn9952(m,bs,db)
a=m.M
*_i32(a,uint32(w)+16)=bt
*_i32(a,uint32(w)+12)=bt
*_i32(a,uint32(w)+8)=dc
av=c9+8
af:bu= *_i32(a,uint32(av))
if bu!=0{av=bu+12
goto af
}
*_i32(a,uint32(av))=w
*_i32(a,uint32(b)+16)=301
aw=Fn9949(m,8447544,b+16)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=Fn37997(m,aw)
a=m.M
bv=0
x=Fn38022(m,20)
a=m.M
*_i32(a,uint32(x)+4)=4
*_i32(a,uint32(x))=8984818
df=Fn9952(m,aw,de)
a=m.M
*_i32(a,uint32(x)+16)=bv
*_i32(a,uint32(x)+12)=bv
*_i32(a,uint32(x)+8)=df
Fn38023(m,aw)
a=m.M
ax=g+8
ag:bw= *_i32(a,uint32(ax))
if bw!=0{ax=bw+12
goto ag
}
*_i32(a,uint32(ax))=x
bx=9018704
dg=Fn37997(m,bx)
a=m.M
ay=dg+1
Q=Fn38022(m,ay)
a=m.M
if Q==0{goto n
}
if ay==0{goto n
}
base.MemoryCopy(m,Q,bx,ay)
n:dh=Fn37997(m,Q)
a=m.M
R=Fn38022(m,16)
a=m.M
*_i64(a,uint32(R)+4)=1
ad= *_i32(a,uint32(h)+4)
if ad!=0{goto ah
}
ai: *_i32(a,uint32(R)+12)=dh
*_i32(a,uint32(R))=Q
*_i32(a,uint32(h)+4)=R
dj=Fn38006(m,Q,9357596)
a=m.M
if dj!=0{goto aj
}
ak:az=g+12
al:bz= *_i32(a,uint32(az))
if bz!=0{az=bz+16
goto al
}
*_i32(a,uint32(az))=h
dk= *_i32(a,uint32(l0))
aA=dk+12
am:bA= *_i32(a,uint32(aA))
if bA!=0{aA=bA+16
goto am
}
*_i32(a,uint32(aA))=g
goto b
g:bo= *_i32(a,uint32(l2)+60)
if bo!=0{goto ac
}
bN=0
goto k
f: *(*int32)(unsafe.Add(a,_consts[56]))=bm
bn=0
goto g
e:N=0
if u<N{f=N
goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[57]))
if ab==0{f=N
goto c
}
aq= *_i32(a,uint32(ab)+4)
if uint32(aq)<=uint32(u){f=N
goto c
}
bi=aq+(u^ -1)
if uint32(aq)<=uint32(bi){f=N
goto c
}
c0= *_i32(a,uint32(ab)+12)
c1= *_i32(a,uint32(ab)+8)
f=c0+c1*bi
c:if f==0{goto ad
}
ar=u-1
O=0
if ar<O{P=O
goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[57]))
if ac==0{P=O
goto d
}
as= *_i32(a,uint32(ac)+4)
if uint32(as)<=uint32(ar){P=O
goto d
}
bj=as+(ar^ -1)
if uint32(as)<=uint32(bj){P=O
goto d
}
c2= *_i32(a,uint32(ac)+12)
c3= *_i32(a,uint32(ac)+8)
P=c2+c3*bj
d:if u<=0{goto an
}
bk=P+48
ao:at= *_i32(a,uint32(bk))
*(*int32)(unsafe.Add(a,_consts[58]))=at
if at!=0{goto ap
}
bl=0
aq: *(*int32)(unsafe.Add(a,_consts[59]))=bl
*(*int32)(unsafe.Add(a,_consts[60]))=f
c4= *_i32(a,uint32(f)+44)
bm=c4
goto f
an:bk=28089392
goto ao
ap:bl=at+16
goto aq
ah:di= *_i32(a,uint32(ad)+4)
if di==0{goto o
}
by= *_i32(a,uint32(ad))
if by==0{goto o
}
Fn38023(m,by)
a=m.M
o:Fn38023(m,ad)
a=m.M
goto ai
aj: *_i32(a,uint32(R)+8)=1
goto ak
B:dy= *_i32(a,uint32(ae)+4)
if dy==0{goto p
}
bK= *_i32(a,uint32(ae))
if bK==0{goto p
}
Fn38023(m,bK)
a=m.M
p:Fn38023(m,ae)
a=m.M
goto C
D: *_i32(a,uint32(T)+8)=1
goto E
Q:dF= *_i32(a,uint32(bO)+8)
dG=Fn37981(m,dF,0,10)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
*_i32(a,uint32(c)+4)=dG
goto R
l: *_i32(a,uint32(c)+4)=af
goto b
S:bP= *_i32(a,uint32(l2)+52)
dI= *_i32(a,uint32(bP)+8)
dJ= *_i32(a,uint32(bP))
aI=Fn11941(m,dI,dJ)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
if aI==0{goto ar
}
eF= *_i64(a,uint32(aI)+8)
*_i64(a,uint32(b)+104)=eF
eG= *_i64(a,uint32(aI))
*_i64(a,uint32(b)+96)=eG
d1= *_i32(a,uint32(l0))
d2= *_i32(a,uint32(l2)+52)
d3=Fn10100(m,d1,d2,b+96,c)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
if d3!= -1{goto l
}
*_i32(a,uint32(c)+4)=af
n=Fn38022(m,24)
a=m.M
cy=0
*_i64(a,uint32(n)+4)=cy
*_i32(a,uint32(n))=8649546
*_i64(a,uint32(n)+12)=cy
*_i32(a,uint32(n)+20)=0
o=Fn38022(m,24)
a=m.M
cz=0
*_i64(a,uint32(o)+4)=cz
*_i32(a,uint32(o))=8965495
*_i64(a,uint32(o)+12)=cz
*_i32(a,uint32(o)+20)=0
d5= *_i32(a,uint32(l0))
d6= *(*int32)(unsafe.Add(a,_consts[51]))
b2= *_i32(a,uint32(d6<<2)+uint32(_consts[52]))
d7=Fn37997(m,b2)
a=m.M
b3=0
E=Fn38022(m,20)
a=m.M
*_i32(a,uint32(E)+4)=6
*_i32(a,uint32(E))=8530283
d8=Fn9952(m,b2,d7)
a=m.M
*_i32(a,uint32(E)+16)=b3
*_i32(a,uint32(E)+12)=b3
*_i32(a,uint32(E)+8)=d8
aQ=d5+8
as:b4= *_i32(a,uint32(aQ))
if b4!=0{aQ=b4+12
goto as
}
*_i32(a,uint32(aQ))=E
d9= *_i32(a,uint32(l0))
ea= *(*int32)(unsafe.Add(a,_consts[53]))
b5= *_i32(a,uint32(ea<<2)+uint32(_consts[54]))
eb=Fn37997(m,b5)
a=m.M
b6=0
F=Fn38022(m,20)
a=m.M
*_i32(a,uint32(F)+4)=6
*_i32(a,uint32(F))=8711517
ec=Fn9952(m,b5,eb)
a=m.M
*_i32(a,uint32(F)+16)=b6
*_i32(a,uint32(F)+12)=b6
*_i32(a,uint32(F)+8)=ec
aR=d9+8
at:b7= *_i32(a,uint32(aR))
if b7!=0{aR=b7+12
goto at
}
*_i32(a,uint32(aR))=F
*_i32(a,uint32(b)+48)=300
aS=Fn9949(m,8447544,b+48)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=Fn37997(m,aS)
a=m.M
b8=0
G=Fn38022(m,20)
a=m.M
*_i32(a,uint32(G)+4)=4
*_i32(a,uint32(G))=8984818
ef=Fn9952(m,aS,ee)
a=m.M
*_i32(a,uint32(G)+16)=b8
*_i32(a,uint32(G)+12)=b8
*_i32(a,uint32(G)+8)=ef
Fn38023(m,aS)
a=m.M
aT=n+8
au:b9= *_i32(a,uint32(aT))
if b9!=0{aT=b9+12
goto au
}
*_i32(a,uint32(aT))=G
ca=8392802
eg=Fn37997(m,ca)
a=m.M
aU=eg+1
W=Fn38022(m,aU)
a=m.M
if W==0{goto q
}
if aU==0{goto q
}
base.MemoryCopy(m,W,ca,aU)
q:eh=Fn37997(m,W)
a=m.M
X=Fn38022(m,16)
a=m.M
*_i64(a,uint32(X)+4)=1
ah= *_i32(a,uint32(o)+4)
if ah!=0{goto av
}
aw: *_i32(a,uint32(X)+12)=eh
*_i32(a,uint32(X))=W
*_i32(a,uint32(o)+4)=X
ej=Fn38006(m,W,9357596)
a=m.M
if ej!=0{goto ax
}
ay:aV=n+12
az:cc= *_i32(a,uint32(aV))
if cc!=0{aV=cc+16
goto az
}
*_i32(a,uint32(aV))=o
ek= *_i32(a,uint32(l0))
aW=ek+12
aA:cd= *_i32(a,uint32(aW))
if cd!=0{aW=cd+16
goto aA
}
*_i32(a,uint32(aW))=n
goto b
ar: *_i32(a,uint32(c)+4)=af
k=Fn38022(m,24)
a=m.M
cw=0
*_i64(a,uint32(k)+4)=cw
*_i32(a,uint32(k))=8649546
*_i64(a,uint32(k)+12)=cw
*_i32(a,uint32(k)+20)=0
l=Fn38022(m,24)
a=m.M
cx=0
*_i64(a,uint32(l)+4)=cx
*_i32(a,uint32(l))=8965495
*_i64(a,uint32(l)+12)=cx
*_i32(a,uint32(l)+20)=0
dL= *_i32(a,uint32(l0))
dM= *(*int32)(unsafe.Add(a,_consts[51]))
bQ= *_i32(a,uint32(dM<<2)+uint32(_consts[52]))
dN=Fn37997(m,bQ)
a=m.M
bR=0
B=Fn38022(m,20)
a=m.M
*_i32(a,uint32(B)+4)=6
*_i32(a,uint32(B))=8530283
dO=Fn9952(m,bQ,dN)
a=m.M
*_i32(a,uint32(B)+16)=bR
*_i32(a,uint32(B)+12)=bR
*_i32(a,uint32(B)+8)=dO
aJ=dL+8
aB:bS= *_i32(a,uint32(aJ))
if bS!=0{aJ=bS+12
goto aB
}
*_i32(a,uint32(aJ))=B
dP= *_i32(a,uint32(l0))
dQ= *(*int32)(unsafe.Add(a,_consts[53]))
bT= *_i32(a,uint32(dQ<<2)+uint32(_consts[54]))
dR=Fn37997(m,bT)
a=m.M
bU=0
C=Fn38022(m,20)
a=m.M
*_i32(a,uint32(C)+4)=6
*_i32(a,uint32(C))=8711517
dS=Fn9952(m,bT,dR)
a=m.M
*_i32(a,uint32(C)+16)=bU
*_i32(a,uint32(C)+12)=bU
*_i32(a,uint32(C)+8)=dS
aK=dP+8
aC:bV= *_i32(a,uint32(aK))
if bV!=0{aK=bV+12
goto aC
}
*_i32(a,uint32(aK))=C
*_i32(a,uint32(b)+32)=300
aL=Fn9949(m,8447544,b+32)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn37997(m,aL)
a=m.M
bW=0
D=Fn38022(m,20)
a=m.M
*_i32(a,uint32(D)+4)=4
*_i32(a,uint32(D))=8984818
dV=Fn9952(m,aL,dU)
a=m.M
*_i32(a,uint32(D)+16)=bW
*_i32(a,uint32(D)+12)=bW
*_i32(a,uint32(D)+8)=dV
Fn38023(m,aL)
a=m.M
aM=k+8
aD:bX= *_i32(a,uint32(aM))
if bX!=0{aM=bX+12
goto aD
}
*_i32(a,uint32(aM))=D
bY=8392802
dW=Fn37997(m,bY)
a=m.M
aN=dW+1
U=Fn38022(m,aN)
a=m.M
if U==0{goto r
}
if aN==0{goto r
}
base.MemoryCopy(m,U,bY,aN)
r:dX=Fn37997(m,U)
a=m.M
V=Fn38022(m,16)
a=m.M
*_i64(a,uint32(V)+4)=1
ag= *_i32(a,uint32(l)+4)
if ag!=0{goto aE
}
aF: *_i32(a,uint32(V)+12)=dX
*_i32(a,uint32(V))=U
*_i32(a,uint32(l)+4)=V
dZ=Fn38006(m,U,9357596)
a=m.M
if dZ!=0{goto aG
}
aH:aO=k+12
aI:b0= *_i32(a,uint32(aO))
if b0!=0{aO=b0+16
goto aI
}
*_i32(a,uint32(aO))=l
d0= *_i32(a,uint32(l0))
aP=d0+12
aJ:b1= *_i32(a,uint32(aP))
if b1!=0{aP=b1+16
goto aJ
}
*_i32(a,uint32(aP))=k
goto b
aE:dY= *_i32(a,uint32(ag)+4)
if dY==0{goto s
}
bZ= *_i32(a,uint32(ag))
if bZ==0{goto s
}
Fn38023(m,bZ)
a=m.M
s:Fn38023(m,ag)
a=m.M
goto aF
aG: *_i32(a,uint32(V)+8)=1
goto aH
av:ei= *_i32(a,uint32(ah)+4)
if ei==0{goto t
}
cb= *_i32(a,uint32(ah))
if cb==0{goto t
}
Fn38023(m,cb)
a=m.M
t:Fn38023(m,ah)
a=m.M
goto aw
ax: *_i32(a,uint32(X)+8)=1
goto ay
W:eC= *_i32(a,uint32(ai)+4)
if eC==0{goto u
}
cn= *_i32(a,uint32(ai))
if cn==0{goto u
}
Fn38023(m,cn)
a=m.M
u:Fn38023(m,ai)
a=m.M
goto X
Y: *_i32(a,uint32(Z)+8)=1
goto Z
}
func Fn10918(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,a1,b,aa,F,G,d,e,ab,a2,a3,ac,ad,c,ae,af int32
var a4,ag,ah,H,a5,a6,a7,ai,t,a8,u,aj,f,a9,ak,I int32
var ba,J,bb,bc,al,am,an,v,g,ao,w,bd,x,be,bf,bg int32
var h,ap,bh,bi,bj,K,L,y,bk,bl,aq,ar,as,bm,at,bn int32
var au,av,N,aw,ax,o,bo,bp,bq,br,bs,bt,bu,bv,bw,ay int32
var i,bx,by,bz,z,bA,bB,p,j,bC,az,bD,bE,bF,q,O int32
var bG,bH,aA,bI,k,P,bJ,bK,aB,bL,l,aC,bM,bN,bO,bP int32
var aD,aE,bQ,aF,aG,bR,bS,A,aH,bT,bU,Q,bV,bW,B,bX int32
var bY,bZ,aI,aJ,R,C,S,aK,b0,b1,b2,b3,aL,aM,T,b4 int32
var b5,aN,U,b6,D,b7,b8,b9,n,aO,ca,cb,cc,V,W,E int32
var cd,ce,aP,aQ,aR,cf,aS,cg,aT,aU,X,aV,aW,r,ch,ci int32
var cj,ck,cl,cm,cn,co,cp,aX,aY,Y,aZ,a0,cq,Z,cr,cs int32
var ct,cu int32
var cv,cw,cx,cy,cz,cA int64
_,_,_,_,_,_,_,_,_=a2,a7,br,bs,bE,bY,b2,ck,cl
s=0
a1=m.G0
b=a1-8640
m.G0=b
aa= -1
F=s
G=s
d=s
e=s
r:switch aa-1{case 0:aJ=F
R=G
C=d
S=e
goto s
case 1:ad=F
c=G
goto t
default:}
ab=0
*_u8(a,uint32(b)+16)=uint8(ab)
a2=28089328
a3= *(*int32)(unsafe.Add(a,_consts[61]))
*(*int32)(unsafe.Add(a,_consts[61]))=b+8384
ac=b+12
if ac==0{goto u
}
*_i32(a,uint32(b)+uint32(_consts[62]))=2
*_i32(a,uint32(b)+uint32(_consts[63]))=ac
ad=ab
c=a3
t:if ad==0{goto v
}
*(*int32)(unsafe.Add(a,_consts[61]))=c
B=0
f:bX= *(*int32)(unsafe.Add(a,_consts[0]))
if bX==0{goto w
}
bY=28089328
bZ= *(*int32)(unsafe.Add(a,_consts[61]))
*(*int32)(unsafe.Add(a,_consts[61]))=b+4112
aI=b+12
if aI==0{goto x
}
*_i32(a,uint32(b)+uint32(_consts[64]))=1
*_i32(a,uint32(b)+uint32(_consts[65]))=aI
aJ=0
R=c
C=bZ
S=B
s:if aJ==0{goto y
}
z: *(*int32)(unsafe.Add(a,_consts[61]))=C
aL=R
aM=C
T=S
A:b4=int32(*_u8(a,uint32(b)+16))
if b4==0{goto B
}
*_i32(a,uint32(b)+uint32(_consts[66]))=aM
*_i32(a,uint32(b)+uint32(_consts[67]))=aL
b5=T&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(b5)
aN=b+16
U=0
b6=m.G0
D=b6-4096
m.G0=D
b7=int32(*_u8(a,uint32(aN)))
if b7==U{goto C
}
b8=Fn37794(m,aN,D)
a=m.M
if b8==0{goto g
}
b9=m.G0
n=b9-160
m.G0=n
aO=Fn14097(m,D,n+156,28254672,28254676,1)
a=m.M
if aO== -1{goto c
}
ca= *(*int32)(unsafe.Add(a,_consts[69]))
cb=Fn37762(m,aO,ca,n+8,0)
a=m.M
if cb== -1{goto c
}
cc= *_i32(a,uint32(n)+32)
if cc&61440!=16384{goto D
}
V= *_i32(a,uint32(n)+156)
W=Fn37997(m,V)
a=m.M
E= *(*int32)(unsafe.Add(a,_consts[69]))
cd=int32(*_u8(a,uint32(E)))
if cd!=46{goto h
}
ce=int32(*_u8(a,uint32(E)+1))
if ce!=0{goto h
}
aP=1
aQ=W+aP
aT=aQ
aU=aQ
X=U
aV=aP
aW=0
E:r=Fn38022(m,aT+aW+1)
a=m.M
if r==0{goto F
}
ch=47
*_u8(a,uint32(r))=uint8(ch)
ci=Fn37991(m,r+1,V)
a=m.M
if X!=0{goto G
}
H:if aV==0{goto I
}
J:cl=27962932
cm= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=r
cn=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if cn!=0{goto K
}
L:co=1
*(*uint8)(unsafe.Add(a,_consts[71]))=uint8(co)
c:m.G0=n+160
g:m.G0=D+4096
B:m.G0=b+8640
return T&1
a:cp=int32(m.ExcTag)
cA=int64(m.ExcVals[0])
m.ExcPending=0
if cp==0{goto M
}
m.ExcPending=1
N:return 0
u:base.Wasm_trap_unreachable()
for{}
v:ae=0
*(*uint8)(unsafe.Add(a,_consts[72]))=uint8(ae)
af= *_i32(a,uint32(l0)+20)
if af==ae{goto b
}
a4=int32(*(*uint8)(unsafe.Add(a,_consts[73])))
if a4&1==0{goto O
}
i=af
P:bx= *_i32(a,uint32(i)+16)
if bx==19{goto Q
}
R:by= *_i32(a,uint32(l0)+24)
if by!=0{goto b
}
bz=int32(*_u8(a,uint32(l0)+28))
if bz==0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
z=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(z)
bA=Fn10879(m,i+20,b+4288)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA==0{goto b
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(z)
p=Fn37997(m,b+4288)
a=m.M
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(z)
j=Fn11462(m,(p+28)&-8)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(j)+16)=p
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
az=j+20
if p!=0{goto S
}
T: *_i32(a,uint32(l0)+24)=j
bD=0
*_u8(a,uint32(p+az))=uint8(bD)
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(z)
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bE=Fn13298(m,28089272,j)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
b:q=0
O= *(*int32)(unsafe.Add(a,_consts[74]))
if O==q{k=q
goto i
}
bG=int32(*_u8(a,uint32(O)))
if bG==0{k=q
goto i
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bH=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(bH)
aA=b+8588
Fn13761(m,aA,O)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
k=aA
i:P= *(*int32)(unsafe.Add(a,_consts[75]))
if P==0{l=q
goto j
}
bJ=int32(*_u8(a,uint32(P)))
if bJ==0{l=q
goto j
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bK=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(bK)
aB=b+8548
Fn13761(m,aB,P)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
l=aB
j:cy= *(*int64)(unsafe.Add(a,_consts[76]))
if cy!= -1{goto U
}
V:if k==0{goto k
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bN=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(bN)
bO=Fn13882(m,0,k)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto k
}
*(*int32)(unsafe.Add(a,_consts[61]))=c
aH=0
W: *_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bT=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(bT)
Fn13768(m,k)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Q=aH
X:if l==0{B=Q
goto f
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
bV=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(bV)
Fn13768(m,l)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
B=Q
goto f
O: *_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
ag=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(ag)
ah=b+16
H= *(*int32)(unsafe.Add(a,_consts[70]))
if ah==0{goto Y
}
a6=Fn37997(m,H)
a=m.M
if 4095<uint32(a6+1){goto Z
}
a7=Fn37991(m,ah,H)
a=m.M
e: *_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(ag)
ai=0
t=m.G0
a8= *_i32(a,uint32(l0)+20)
u=a8+20
aj=Fn37997(m,u)
a=m.M
if aj==ai{goto aa
}
f=aj-1
ab:a9=int32(*_u8(a,uint32(f+u)))
if a9!=47{goto ac
}
I=f+1
if f==0{goto ad
}
if uint32(f)<32768{al=f
am=I
goto l
}
bb=Fn11462(m,I)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
v=f
g=bb
ao=1
ae:if v!=0{goto af
}
ag:w=0
*_u8(a,uint32(v+g))=uint8(w)
bd=m.G0
x=bd-4096
m.G0=x
be=int32(*_u8(a,uint32(g)))
if be==w{goto ah
}
bf=Fn37794(m,g,x)
a=m.M
if bf==0{goto m
}
bg=m.G0
h=bg-160
m.G0=h
ap=Fn14097(m,x,h+156,28254672,28254676,1)
a=m.M
if ap== -1{goto d
}
bh= *(*int32)(unsafe.Add(a,_consts[69]))
bi=Fn37762(m,ap,bh,h+8,0)
a=m.M
if bi== -1{goto d
}
bj= *_i32(a,uint32(h)+32)
if bj&61440!=16384{goto ai
}
K= *_i32(a,uint32(h)+156)
L=Fn37997(m,K)
a=m.M
y= *(*int32)(unsafe.Add(a,_consts[69]))
bk=int32(*_u8(a,uint32(y)))
if bk!=46{goto n
}
bl=int32(*_u8(a,uint32(y)+1))
if bl!=0{goto n
}
aq=1
ar=L+aq
au=ar
av=ar
N=w
aw=aq
ax=0
aj:o=Fn38022(m,au+ax+1)
a=m.M
if o==0{goto ak
}
bo=47
*_u8(a,uint32(o))=uint8(bo)
bp=Fn37991(m,o+1,K)
a=m.M
if N!=0{goto al
}
am:if aw==0{goto an
}
ao:bs=27962932
bt= *(*int32)(unsafe.Add(a,_consts[70]))
*(*int32)(unsafe.Add(a,_consts[70]))=o
bu=int32(*(*uint8)(unsafe.Add(a,_consts[71])))
if bu!=0{goto ap
}
aq:bv=1
*(*uint8)(unsafe.Add(a,_consts[71]))=uint8(bv)
d:m.G0=h+160
m:m.G0=x+4096
if ao!=0{goto ar
}
as:m.G0=t
o:ay= *_i32(a,uint32(l0)+20)
if ay==0{goto b
}
i=ay
goto P
Y:a5=Fn37993(m,H)
a=m.M
if a5!=0{goto e
}
*(*int32)(unsafe.Add(a,_consts[23]))=48
goto e
Z: *(*int32)(unsafe.Add(a,_consts[23]))=68
goto e
aa:m.G0=t
goto o
l:an=t-(am+15)&-16
m.G0=an
v=al
g=an
ao=ai
goto ae
at: *(*int32)(unsafe.Add(a,_consts[23]))=44
m.G0=t
goto o
ac:ak=f-1
if ak!= -1{f=ak
goto ab
}
goto at
ad:ba=int32(*_u8(a,uint32(u)))
if ba==47{goto au
}
J=0
av:al=J
am=J+1
goto l
au:J=I
goto av
af:base.MemoryCopy(m,g,u,v)
goto ag
ah: *(*int32)(unsafe.Add(a,_consts[23]))=44
goto m
ai: *(*int32)(unsafe.Add(a,_consts[23]))=54
goto d
n:as=L+1
bm=int32(*_u8(a,uint32(K)))
at=base.B2i32(bm!=0)
bn=Fn37997(m,y)
a=m.M
au=as+at
av=as
N=at
aw=w
ax=bn
goto aj
ak: *(*int32)(unsafe.Add(a,_consts[23]))=48
goto d
al:bq=47
*_u8(a,uint32(o+av))=uint8(bq)
goto am
an:br=Fn37991(m,bp+L+N,y)
a=m.M
goto ao
ap:Fn38023(m,bt)
a=m.M
goto aq
ar:Fn11415(m,g)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto as
Q:cv= *_i64(a,uint32(i)+20)
cw= *_i64(a,uint32(i+28))
cx= *_i64(a,uint32(i+31))
if cv^7237954635114312787|(cw^7142837056755886368)|(cx^7306086967038735728)==0{goto b
}
goto R
S:base.MemoryCopy(m,az,b+4288,p)
goto T
U: *_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
aC=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(aC)
cz=Fn13411(m,8930201,18)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(aC)
Fn12033(m,cz)
a=m.M
goto V
k: *_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
aD=e&1
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(aD)
aE=Fn13882(m,l1,l0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aF=0
aG=base.B2i32(aE==aF)
if l==aF{A=aG
goto p
}
if aE!=0{A=aG
goto p
}
*_i32(a,uint32(b)+uint32(_consts[66]))=d
*_i32(a,uint32(b)+uint32(_consts[67]))=c
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(aD)
bR=Fn13882(m,0,l)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
A=base.B2i32(bR==0)
p: *(*int32)(unsafe.Add(a,_consts[61]))=c
if k==0{Q=A
goto X
}
aH=A
goto W
w:aL=c
aM=d
T=B
goto A
x:base.Wasm_trap_unreachable()
for{}
y: *_i32(a,uint32(b)+uint32(_consts[66]))=C
*_i32(a,uint32(b)+uint32(_consts[67]))=R
aK=1
b0=S&aK
*_u8(a,uint32(b)+uint32(_consts[68]))=uint8(b0)
b1= *(*int32)(unsafe.Add(a,_consts[0]))
b2=Fn11966(m,b1,aK)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
goto z
C: *(*int32)(unsafe.Add(a,_consts[23]))=44
goto g
D: *(*int32)(unsafe.Add(a,_consts[23]))=54
goto c
h:aR=W+1
cf=int32(*_u8(a,uint32(V)))
aS=base.B2i32(cf!=0)
cg=Fn37997(m,E)
a=m.M
aT=aR+aS
aU=aR
X=aS
aV=U
aW=cg
goto E
F: *(*int32)(unsafe.Add(a,_consts[23]))=48
goto c
G:cj=47
*_u8(a,uint32(r+aU))=uint8(cj)
goto H
I:ck=Fn37991(m,ci+W+X,E)
a=m.M
goto J
K:Fn38023(m,cm)
a=m.M
goto L
M:aX=int32(cA)
m.G0=b
aY= *_i32(a,uint32(aX+4))
Y= *_i32(a,uint32(aX))
aZ=b+12
a0= *_i32(a,uint32(Y)+4)
if a0==0{goto q
}
if aZ==0{goto q
}
cq= *_i32(a,uint32(Y))
if cq==aZ{goto aw
}
Z=0
ax:if Z!=0{goto ay
}
Fn14365(m,Y,aY)
a=m.M
cu=m.ExcPending
if cu!=0{goto N
}
base.Wasm_trap_unreachable()
for{}
q:base.Wasm_trap_unreachable()
for{}
aw:Z=a0
goto ax
ay:cr= *_i32(a,uint32(b)+uint32(_consts[67]))
cs=int32(*_u8(a,uint32(b)+uint32(_consts[68])))
ct= *_i32(a,uint32(b)+uint32(_consts[66]))
aa=Z
F=aY
G=cr
d=ct
e=cs
goto r
}
func Fn10965(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aq,ar,c,b,D,E,F,f,as,G,at,k,au,av,H,p int32
var q,I,r,J,s,t,K,aw,ax,ay,az,u,L,N,aA,aB int32
var aC,O,aD,aE,aF,P,Q,aG,d,aH,g,h,aI,R,S,T int32
var l,U,aJ,n,aK,aL,v,aM,aN,w,V,aO,aP,aQ,aR,aS int32
var aT,aU,W,X,aV,i,aW,aX,x,aY,y,Y,aZ,Z,a0,e int32
var a1,a2,aa,ab,a3,a4,ac,a5,a6,a7,a8,a9,ba,bb,bc,z int32
var ad,bd,be,A,bf,bg,bh,bi,ae,bj,af,ag,bk,ah,bl,ai int32
var aj,bm,ak,bn,bo,al,bp,bq,B,C,br,am,an,bs,bt,bu int32
var bv,bw,ao,ap,j int32
var bx,o int64
_=au
aq=m.G0
ar=m.G4
if aq-ar<65536{goto s
}
c=m.G0
b=c+ -64
m.G0=b
D= *_i32(a,uint32(l0)+4)
if D&8192!=0{j=0
goto c
}
E= *(*int32)(unsafe.Add(a,_consts[77]))
F= *(*int32)(unsafe.Add(a,_consts[78]))
f= *_i32(a,uint32(l1))
if f==0{goto d
}
if F==0{goto d
}
if E==0{goto d
}
Fn10956(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
G=0
Fn10898(m,8786758,1,8554785,G)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
j=G
c:m.G0=b- -64
return j
s:base.Wasm_trap_unreachable()
for{}
d:if f!=0{goto e
}
if F==0{goto e
}
if E==0{goto e
}
*_i32(a,uint32(l0)+4)=D|32768
e:k= *_i32(a,uint32(l1)+12)
if k!=0{goto t
}
P=f
u:if P!=0{goto f
}
*_i32(a,uint32(l1))=f
j=2
goto c
a:return 0
f:Q= *_i32(a,uint32(l0)+4)
if Q&4096==0{goto v
}
w:d=l1+4
*(*int32)(unsafe.Add(a,_consts[77]))=l0
if Q&1!=0{goto x
}
ba= *_i32(a,uint32(l0)+24)
bb= *_i32(a,uint32(l0)+20)
bc= *_i32(a,uint32(l0)+16)
z= *_i32(a,uint32(l1)+16)
if z&1==0{A=z
goto g
}
ad= *_i32(a,uint32(d))
if ad==0{A=z
goto g
}
Fn11415(m,ad)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(l1)+16)
A=be
g: *_i32(a,uint32(l1)+12)=ba
*_i32(a,uint32(l1)+4)=bc
*_i32(a,uint32(l1)+8)=bb
*_i32(a,uint32(l1)+16)=A& -2
bf= *_i32(a,uint32(l0)+40)
bg=m.T0[bf].(func(*base.Module,int32,int32)int32)(m,l0+32,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg!=0{goto h
}
bi= *_i32(a,uint32(l0)+4)
ae=bi|4096
bj= *_i32(a,uint32(l1)+28)
if bj==0{goto y
}
*(*int32)(unsafe.Add(a,_consts[77]))=0
B=ae
C=1
i: *_i32(a,uint32(l0)+24)=0
*_i32(a,uint32(l0)+4)=B|16384
ap=C
z: *_i32(a,uint32(l1))=f
j=ap
goto c
t:au=28086648
av= *(*int32)(unsafe.Add(a,_consts[79]))
*(*int32)(unsafe.Add(a,_consts[79]))=av|4
H= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0)+20)
q= *_i32(a,uint32(l0)+24)
if uint32(p-q)<=uint32(k){goto A
}
u=k
L=H
N=q
B:if u!=0{goto C
}
D:aB= *_i32(a,uint32(l0)+24)
aC= *_i32(a,uint32(l1)+12)
O=aB+aC
*_i32(a,uint32(l0)+24)=O
aD= *_i32(a,uint32(l0)+12)
if uint32(aD-1)<uint32(O){goto E
}
F:aF= *_i32(a,uint32(l1))
P=aF
goto u
A:I= *_i32(a,uint32(l0)+12)
if I!=0{goto G
}
r=16384
H:J=q-p+k
if J!=0{goto I
}
s=16384
J:if uint32(s)<uint32(r){goto K
}
t=s
L:K=Fn11467(m,H,1,p,t)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(l0)+16)=K
ax= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=t+ax
ay= *_i32(a,uint32(l0)+24)
az= *_i32(a,uint32(l1)+12)
u=az
L=K
N=ay
goto B
G:r=(I+4095)& -4096
goto H
I:s=(J+4095)& -4096
goto J
K:t=r
goto L
C:aA= *_i32(a,uint32(l1)+4)
base.MemoryCopy(m,L+N,aA,u)
goto D
E:aE= *(*int32)(unsafe.Add(a,_consts[77]))
if aE==0{goto f
}
goto F
v:aG= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=aG|1
goto w
j: *_i32(a,uint32(l0)+4)=am|8192
an= *_i32(a,uint32(l1)+20)
if an==0{goto k
}
bs=int32(*_u8(a,uint32(l1)+32))
if bs&1==0{goto k
}
Fn11415(m,an)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
k:bu= *_i32(a,uint32(l0)+24)
bv= *_i32(a,uint32(l0)+16)
bw= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=bw|1
*_i32(a,uint32(l1)+20)=bv
*_i32(a,uint32(l1)+28)=bu
ao=0
*_i32(a,uint32(l0)+24)=ao
*_i64(a,uint32(l0)+16)=0
ap=ao
goto z
h: *(*int32)(unsafe.Add(a,_consts[77]))=0
br= *_i32(a,uint32(l0)+4)
am=br|4096
goto j
l:bm=int32(*_u8(a,uint32(l1)+16))
if bm&1==0{goto m
}
ak= *_i32(a,uint32(d))
if ak==0{goto m
}
Fn11415(m,ak)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
*_i32(a,uint32(d))=0
m:bo=int32(*_u8(a,uint32(l1)+32))
if bo&1==0{goto n
}
al= *_i32(a,uint32(l1)+20)
if al==0{goto n
}
Fn11415(m,al)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
n:o=0
*_i64(a,uint32(d)+24)=o
*_i64(a,uint32(d)+16)=o
*_i64(a,uint32(d)+8)=o
*_i64(a,uint32(d))=o
bq= *_i32(a,uint32(l0)+4)
B=bq
C=2
goto i
y: *(*int32)(unsafe.Add(a,_consts[77]))=0
*_i32(a,uint32(l0)+4)=ae
goto l
o: *(*int32)(unsafe.Add(a,_consts[77]))=0
j=aj
goto c
p:Fn13803(m,c+-48)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if e==0{aj=af
goto o
}
ah=0
*(*int32)(unsafe.Add(a,_consts[77]))=ah
bl= *_i32(a,uint32(l0)+4)
ai=bl|4096
*_i32(a,uint32(l0)+4)=ai
if ag==ah{goto l
}
am=ai
goto j
q:af=2
ag=0
goto p
x:aH= *_i32(a,uint32(l0)+16)
g= *_i32(a,uint32(l0)+24)
h=Fn11462(m,(g+28)&-8)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
R=h+20
if g!=0{goto M
}
N:S=0
*_u8(a,uint32(g+R))=uint8(S)
*_i32(a,uint32(b)+40)=262
*_i32(a,uint32(b)+32)=h
bx=int64(*_i32(a,uint32(l1)))
*_i64(a,uint32(b)+48)=bx
T=4
*_i32(a,uint32(b)+56)=T
l= *_i32(a,uint32(l0)+40)
U= *_i32(a,uint32(l))
aJ=int32(*_u8(a,uint32(U)+6))
if aJ&T==S{w=U
goto r
}
n=Fn11446(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l))
base.MemoryCopy(m,n,aL,int32(156))
v= *_i32(a,uint32(n)+8)
aM=int32(*_u8(a,uint32(v)+4))
if aM&64!=0{w=n
goto r
}
aN= *_i32(a,uint32(v))
*_i32(a,uint32(v))=aN+1
w=n
r:V=1
aO= *_i32(a,uint32(l)+12)
aP= *_i32(a,uint32(l)+8)
Fn12023(m,w,aO,aP,c+-48,2,c+-32,0,V)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn13803(m,c+-32)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn13803(m,c+-16)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT=int32(*_u8(a,uint32(b)+24))
if aT==0{goto O
}
W= *_i32(a,uint32(l0)+4)
if W&32768==0{e=V
goto b
}
X=8192
*_i32(a,uint32(l0)+4)=W&-40961|X
aV= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=aV+20
i=0
Fn10898(m,i,X,9042341,b)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX= *(*int32)(unsafe.Add(a,_consts[78]))
if aX==0{e=i
goto b
}
x= *(*int32)(unsafe.Add(a,_consts[80]))
if x==0{e=i
goto b
}
aY= *(*int32)(unsafe.Add(a,_consts[81]))
if x<=0{e=i
goto b
}
y=aY
Y=x
P:aZ= *_i32(a,uint32(y))
if l0!=aZ{goto Q
}
a0= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=a0& -8193
e=1
b:a1=int32(*_u8(a,uint32(b)+24))
switch a1-2{case 0:af=0
ag=1
goto p
case 1:goto q
default:case 4:goto R
}
Fn13646(m,c+-48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
R:aa= *_i32(a,uint32(b)+16)
ab= *_i32(a,uint32(aa)+16)
if ab==0{goto q
}
a3=Fn11472(m,aa+20,ab)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(l1)+20)=a3
ac=1
a5= *_i32(a,uint32(b)+16)
a6= *_i32(a,uint32(a5)+16)
a7= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l1)+32)=a7|ac
*_i32(a,uint32(l1)+28)=a6
Fn13803(m,c+-48)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
if e==0{aj=ac
goto o
}
*(*int32)(unsafe.Add(a,_consts[77]))=0
a9= *_i32(a,uint32(l0)+4)
B=a9|4096
C=1
goto i
M:base.MemoryCopy(m,R,aH,g)
goto N
O:Fn13803(m,c+-48)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto h
Q:Z=Y-1
if Z!=0{y=y+4
Y=Z
goto P
}
e=i
goto b
}
func Fn11296(m*base.Module,l0 int32){a:=m.M
var A,aZ,a0,B,p,a1,a2,C,T,b,a3,a4,i,a5,a6,U int32
var c,V,a7,D,f,a8,a9,W,X,Y,ba,bb,Z,aa,ab,bc int32
var bd,ac,ad,ae,be,bf,af,E,bg,ag,ah,ai,aj,ak,al,g int32
var d,am,j,F,q,an,ao,ap,aq,ar,as,G,H,r,I,at int32
var au,e,k,l,s,av,J,aw,ax,ay,az,aA,aB,aC,K,aD int32
var aE,aF,t,L,aG,aH,u,bh,bi,bj,N,aI,bk,O,aJ,bl int32
var h,bm,aK,bn,bo,bp,aL,bq,br,bs,aM,bt,bu,aN,bv,bw int32
var v,aO,P,aP,Q,bx,w,by,bz,aQ,bA,bB,x,aR,aS,R int32
var bC,aT,y,aU,z,bD,n,aV,bE,bF,aW,bG,bH,o,aX,S int32
var bI,bJ,bK,bL int32
var bM,bN,bO,bP,aY,bQ,bR,bS,bT int64
A=m.G0
aZ= *_i32(a,uint32(l0)+60)
a0= *_i32(a,uint32(l0)+44)
B=aZ+a0+63
p=int32(uint32(B)>>3)&536870904
if 262208<=uint32(B){goto k
}
C=A-(p+15)&1073741808
m.G0=C
T=C
b=C
l:a3= *_i32(a,uint32(l0)+44)
a4= *_i32(a,uint32(l0)+60)
i=(a3+a4)<<2
if 32769<=uint32(i){goto m
}
U=T-(i+15)&-16
m.G0=U
c=U
n:if p!=0{goto o
}
p:V= *_i32(a,uint32(l0)+64)
if V!=0{goto q
}
r:g=0
d= *_i32(a,uint32(l0)+60)
if d<=g{e=g
goto d
}
am=0
if d!=1{goto s
}
r=am
I=g
t:bQ= *_i64(a,uint32(b+int32(uint32(r)>>3)&536870904))
at=base.I32_wrap_i64(int64(uint64(bQ)>>(uint(base.I64_extend_i32_u(r))%64)))&1
if at!=0{goto u
}
au= -1
v: *_i32(a,uint32(c+r<<2))=au
e=at+I
d:k= *_i32(a,uint32(l0)+44)
if uint32(k+d)<=uint32(d){u=g
goto e
}
if k!=1{goto w
}
t=d
L=g
x:bT= *_i64(a,uint32(b+int32(uint32(t)>>3)&536870904))
aG=base.I32_wrap_i64(int64(uint64(bT)>>(uint(base.I64_extend_i32_u(t))%64)))&1
if aG!=0{goto y
}
aH= -1
z: *_i32(a,uint32(c+t<<2))=aH
u=aG+L
e:if 262208<=uint32(B){goto A
}
N=d
aI=k
B:if e!=N{goto f
}
if u!=aI{goto f
}
if 32768<uint32(i){goto g
}
h:m.G0=A
return
k:a1=Fn11462(m,p)
a=m.M
a2=m.ExcPending
if a2==0{T=A
b=a1
goto l
}
a:return
m:a5=Fn11462(m,i)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
c=a5
goto n
o:base.MemoryFill(m,b,int32(0),p)
goto p
q:a7= *_i32(a,uint32(l0)+68)
D=0
C:f=a7+D*28
a8=int32(*_u8(a,uint32(f)+25))
if a8&14!=0{goto D
}
E:ba=int32(*_u8(a,uint32(f)+26))
if ba&14!=0{goto F
}
G:bc=int32(*_u8(a,uint32(f)+27))
if bc&14==0{goto b
}
bd= *_i32(a,uint32(f)+12)
ac=3
ad=int32(uint32(bd)>>4)-ac
ae=b+int32(uint32(ad)>>(uint(ac)%32))&536870904
bO= *_i64(a,uint32(ae))
*_i64(a,uint32(ae))=bO|int64(1)<<(uint(base.I64_extend_i32_u(ad))%64)
be=int32(*_u8(a,uint32(f)+24))
if be!=54{goto b
}
bf= *_i32(a,uint32(f)+16)
af=bf<<2+12
if uint32(af)<32{goto b
}
E=int32(uint32(af)>>4)
H:bg= *_i32(a,uint32(f)+12)
ag=4
ah=E+int32(uint32(bg)>>(uint(ag)%32))-ag
ai=b+int32(uint32(ah)>>3)&536870904
bP= *_i64(a,uint32(ai))
*_i64(a,uint32(ai))=bP|int64(1)<<(uint(base.I64_extend_i32_u(ah))%64)
aj=1
ak=E-aj
if uint32(aj)<uint32(ak){E=ak
goto H
}
b:al=D+1
if al!=V{D=al
goto C
}
goto r
D:a9= *_i32(a,uint32(f)+4)
W=3
X=int32(uint32(a9)>>4)-W
Y=b+int32(uint32(X)>>(uint(W)%32))&536870904
bM= *_i64(a,uint32(Y))
*_i64(a,uint32(Y))=bM|int64(1)<<(uint(base.I64_extend_i32_u(X))%64)
goto E
F:bb= *_i32(a,uint32(f)+8)
Z=3
aa=int32(uint32(bb)>>4)-Z
ab=b+int32(uint32(aa)>>(uint(Z)%32))&536870904
bN= *_i64(a,uint32(ab))
*_i64(a,uint32(ab))=bN|int64(1)<<(uint(base.I64_extend_i32_u(aa))%64)
goto G
s:j=am
F=g
q=c
I:aY= *_i64(a,uint32(b+int32(uint32(j)>>3)&536870904))
an=base.I32_wrap_i64(int64(uint64(aY)>>(uint(base.I64_extend_i32_u(j&62))%64)))&1
if an!=0{goto J
}
ao= -1
K: *_i32(a,uint32(q))=ao
ap=F+an
aq=1
ar=base.I32_wrap_i64(int64(uint64(aY)>>(uint(base.I64_extend_i32_u(j+aq))%64)))&aq
if ar!=0{goto L
}
as= -1
M: *_i32(a,uint32(q+4))=as
G=ap+ar
H=j+2
if d&2147483646!=H{j=H
F=G
q=q+8
goto I
}
if d&1==0{e=G
goto d
}
r=H
I=G
goto t
J:ao=F
goto K
L:as=ap
goto M
u:au=I
goto v
w:l=d
s=c+d<<2
av=k& -2
J=g
N:bR= *_i64(a,uint32(b+int32(uint32(l)>>3)&536870904))
aw=base.I32_wrap_i64(int64(uint64(bR)>>(uint(base.I64_extend_i32_u(l))%64)))&1
if aw!=0{goto O
}
ax= -1
P: *_i32(a,uint32(s))=ax
ay=J+aw
az=1
aA=l+az
bS= *_i64(a,uint32(b+int32(uint32(aA)>>3)&536870904))
aB=base.I32_wrap_i64(int64(uint64(bS)>>(uint(base.I64_extend_i32_u(aA))%64)))&az
if aB!=0{goto Q
}
aC= -1
R: *_i32(a,uint32(s+4))=aC
K=ay+aB
aD=2
aE=l+aD
aF=av-aD
if aF!=0{l=aE
s=s+8
av=aF
J=K
goto N
}
if k&1==0{u=K
goto e
}
t=aE
L=K
goto x
O:ax=e+J
goto P
Q:aC=ay+e
goto R
y:aH=e+L
goto z
A:Fn11415(m,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi= *_i32(a,uint32(l0)+44)
bj= *_i32(a,uint32(l0)+60)
N=bj
aI=bi
goto B
g:Fn11415(m,c)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
goto h
f:bk= *_i32(a,uint32(l0)+64)
if bk!=0{goto S
}
v=N
T:if e!=v{goto U
}
V:bK= *(*int32)(unsafe.Add(a,_consts[82]))
*_i32(a,uint32(l0)+44)=u+base.B2i32(bK!= -1)
if uint32(i)<32769{goto h
}
goto g
S:O=27
aJ=0
W:bl= *_i32(a,uint32(l0)+68)
h=bl+O
bm=int32(*_u8(a,uint32(h-2)))
if bm&14!=0{goto X
}
Y:bp=int32(*_u8(a,uint32(h-1)))
if bp&14!=0{goto Z
}
aa:bs=int32(*_u8(a,uint32(h)))
if bs&14!=0{goto ab
}
ac:aN=aJ+1
bv= *_i32(a,uint32(l0)+64)
if uint32(aN)<uint32(bv){O=O+28
aJ=aN
goto W
}
bw= *_i32(a,uint32(l0)+60)
v=bw
goto T
X:aK=h-23
bn= *_i32(a,uint32(aK))
bo= *_i32(a,uint32(c+int32(uint32(bn)>>2)&1073741820-12))
*_i32(a,uint32(aK))=bo<<4+48
goto Y
Z:aL=h-19
bq= *_i32(a,uint32(aL))
br= *_i32(a,uint32(c+int32(uint32(bq)>>2)&1073741820-12))
*_i32(a,uint32(aL))=br<<4+48
goto aa
ab:aM=h-15
bt= *_i32(a,uint32(aM))
bu= *_i32(a,uint32(c+int32(uint32(bt)>>2)&1073741820-12))
*_i32(a,uint32(aM))=bu<<4+48
goto ac
U:if e==0{goto ad
}
aS=0
R=Fn11465(m,4,e,aS)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
aT= *_i32(a,uint32(l0)+60)
if aT<=0{S=R
goto i
}
y=aS
aU=0
z=aT
ae:bD= *_i32(a,uint32(l0)+80)
n= *_i32(a,uint32(bD+y))
aV= *_i32(a,uint32(y+c))
if aV!= -1{goto af
}
bE=int32(*_u8(a,uint32(n)+4))
if bE&64!=0{o=z
goto c
}
bF= *_i32(a,uint32(n))
aW=bF-1
*_i32(a,uint32(n))=aW
if aW!=0{o=z
goto c
}
Fn11415(m,n)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *_i32(a,uint32(l0)+60)
o=bH
c:aX=aU+1
if aX<o{y=y+4
aU=aX
z=o
goto ae
}
S=R
i:bI= *_i32(a,uint32(l0)+80)
Fn11415(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
*_i32(a,uint32(l0)+60)=e
*_i32(a,uint32(l0)+80)=S
goto V
ad:if 0<v{goto ag
}
ah:S=0
goto i
ag:aO=0
P=aO
aP=aO
Q=v
ai:bx= *_i32(a,uint32(l0)+80)
w= *_i32(a,uint32(bx+P))
by=int32(*_u8(a,uint32(w)+4))
if by&64!=0{x=Q
goto j
}
bz= *_i32(a,uint32(w))
aQ=bz-1
*_i32(a,uint32(w))=aQ
if aQ!=0{x=Q
goto j
}
Fn11415(m,w)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
bB= *_i32(a,uint32(l0)+60)
x=bB
j:aR=aP+1
if aR<x{P=P+4
aP=aR
Q=x
goto ai
}
goto ah
af: *_i32(a,uint32(R+aV<<2))=n
o=z
goto c
}
func Fn11305(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var cr,cs,ct,cu,cv,av,aw,ax,cw,ay,cx,cy,w,az,aA,cz int32
var cA,cB,aB,aC,aD,cC,aE,g,U,cD,V,W,h,p,aF,cE int32
var x,aG,aH,cF,cG,X,aI,aJ,aK,q,k,i,cH,aL,aM,f int32
var cI,cJ,aN,cK,cL,cM,cN,aO,cO,cP,cQ,cR,aP,cS,aQ,cT int32
var cU,aR,y,cV,cW,Y,aS,cX,cY,r,aT,cZ,c0,c1,aU,c2 int32
var c3,aV,c4,Z,c5,aW,c6,c7,c8,c9,s,z,aX,aY,da,aZ int32
var a0,a1,a2,j,l,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd int32
var be,A,bf,bg,bh,B,aa,ab,bi,bj,C,ac,bk,bl,bm,bn int32
var ad,ae,bo,bp,bq,af,br,ag,bs,bt,db,bu,b,ah,dc,dd int32
var de,D,bv,df,dg,bw,dh,bx,by,bz,bA,ai,E,di,dj,bB int32
var dk,dl,F,bC,dm,bD,dn,do,G,bE,bF,H,bG,t,dp,bH int32
var bI,dq,aj,bJ,bK,dr,bL,ds,dt,I,J,bM,K,L,bN,du int32
var bO,dv,bP,ak,al,am,bQ,bR,dw,dx,bS,dy,bT,bU,dz,bV int32
var dA,dB,n,dC,dD,bW,N,dE,bX,o,bY,bZ,b0,O,P,b1 int32
var dF,dG,dH,an,ao,b2,dI,b3,dJ,ap,b4,dK,b5,dL,aq,b6 int32
var dM,b7,dN,dO,dP,dQ,dR,ar,as,b8,b9,dS,dT,dU,dV,ca int32
var dW,d,dX,Q,cb,e,dY,dZ,d0,R,d1,S,cc,d2,cd,d3 int32
var d4,d5,d6,u,T,ce,cf,v,cg,ch,d7,d8,d9,ea,at,ci int32
var cj,eb,ec,ck,cl,ed,cm,c,ee,ef,cn,eg,co,eh,au,ei int32
var cp,ej,cq int32
cr= *_i32(a,uint32(l2)+20)
if cr!=1{goto b
}
cs= *_i32(a,uint32(l1)+32)
ct= *_i32(a,uint32(cs+l3<<2))
if ct!=0{goto b
}
cu= *_i32(a,uint32(l1)+12)
cv= *_i32(a,uint32(l2)+24)
av=2
aw=cu+cv<<(uint(av)%32)
ax=0
cw=int32(*_u8(a,uint32(l2)+4))
if cw&av==ax{g=ax
goto c
}
ay=0
cx= *_i32(a,uint32(l1)+8)
cy= *_i32(a,uint32(aw))
w=cx+cy*56
az= *_i32(a,uint32(w)+12)
if az==ay{g=ay
goto c
}
aA=0
cz= *_i32(a,uint32(w)+4)
if aA<=cz{g=aA
goto c
}
cA= *_i32(a,uint32(l0)+68)
cB= *_i32(a,uint32(w)+8)
aB=28
aC=cA+cB*aB+az*aB
aD=int32(*_u8(a,uint32(aC-4)))
if aD!=126{goto k
}
l:cC=int32(*_u8(a,uint32(aC-2)))
if cC==8{goto m
}
aE=0
n:g=aE
c:U=0
o:cD= *_i32(a,uint32(l2))
V= *_i32(a,uint32(cD))
W= *_i32(a,uint32(l1)+8)
h= *_i32(a,uint32(aw+U<<2))
p=W+h*56
aF= *_i32(a,uint32(p)+16)
if aF!=0{goto p
}
q:aJ=V*56
aK= *_i32(a,uint32(p)+12)
if aK==0{goto a
}
q=W+l3*56
k=W+aJ
i= *_i32(a,uint32(l0)+68)
cH= *_i32(a,uint32(p)+8)
aL=cH+aK
aM=aL*28
f=i+aM
cI=int32(*_u8(a,uint32(f-4)))
switch cI-42{case 0,120:goto r
case 1,2,4,5,35,83,109,110,127,156,161,166:goto s
default:case 36,84:goto t
case 65:goto u
case 145,146,153:goto v
}
a:c9= *_i32(a,uint32(l1)+8)
s=c9+aJ
z= *_i32(a,uint32(s)+20)
aX=z&3
aY= *_i32(a,uint32(l1)+12)
da= *_i32(a,uint32(s)+24)
aZ=da<<2
a0=aY+aZ
if uint32(z)<4{goto w
}
a2= -1
j=0
l=a0
a3=a2
a4=a2
x:a5=j+3
a6=j+2
a7=j+1
a8= *_i32(a,uint32(l))
if a8==h{goto y
}
a9=a3
z:ba= *_i32(a,uint32(l+4))
if ba==h{goto A
}
bb=a9
B:bc= *_i32(a,uint32(l+8))
if bc==h{goto C
}
bd=bb
D:be= *_i32(a,uint32(l+12))
if be==h{goto E
}
A=bd
F:if l3==a8{goto G
}
bf=a4
H:if l3==ba{goto I
}
bg=bf
J:if l3==bc{goto K
}
bh=bg
L:if l3==be{goto M
}
B=bh
N:aa=j+4
if aa!=z&-4{j=aa
l=l+16
a3=A
a4=B
goto x
}
if aX==0{bq=A
af=B
goto O
}
ab=aa
bi=A
bj=B
P:C=ab
ac=aY+(ab<<2+aZ)
bk=aX
bl=bi
bm=bj
Q:bn= *_i32(a,uint32(ac))
if bn==h{goto R
}
ad=bl
S:if l3==bn{goto T
}
ae=bm
U:bo=1
bp=bk-bo
if bp!=0{C=C+bo
ac=ac+4
bk=bp
bl=ad
bm=ae
goto Q
}
bq=ad
af=ae
O:br=af<<2
ag=a0+br
if bq== -1{goto V
}
bs=af^ -1
bt=(z+bs)<<2
if bt!=0{goto W
}
X:db= *_i32(a,uint32(l1)+32)
bu= *_i32(a,uint32(db+V<<2))
if bu!=0{goto Y
}
Z:dz= *_i32(a,uint32(s)+20)
*_i32(a,uint32(s)+20)=dz-1
aa:bV=U+1
dA= *_i32(a,uint32(l2)+20)
if uint32(bV)<uint32(dA){U=bV
goto o
}
dB= *_i32(a,uint32(l1)+8)
n=dB+l3*56
dC= *_i32(a,uint32(n)+4)
*_i32(a,uint32(n)+4)=dC&2147483647
dD= *_i32(a,uint32(l1)+32)
bW= *_i32(a,uint32(dD+l3<<2))
if bW!=0{goto ab
}
ac:o= *_i32(a,uint32(n)+8)
bY= *_i32(a,uint32(n)+12)
if uint32(o)<uint32(o+bY){goto ad
}
ae:Fn11409(m,l1,l3)
a=m.M
if g==0{goto b
}
b9= *_i32(a,uint32(g))
dS= *_i32(a,uint32(b9))
dT= *_i32(a,uint32(b9)+4)
if dS!=dT{goto b
}
dU= *_i32(a,uint32(l1)+36)
dV= *_i32(a,uint32(g)+8)
ca=36
dW= *_i32(a,uint32(g)+12)
d= *_i32(a,uint32(dU+dV*ca+dW*ca-20))
if d<0{goto b
}
dX= *_i32(a,uint32(l1)+40)
Q=dX+d<<5
cb= *_i32(a,uint32(Q)+20)
if cb==0{goto g
}
e=cb
af:dY= *_i32(a,uint32(e)+4)
if dY<0{goto ag
}
d5= *_i32(a,uint32(e)+72)
d6= *_i32(a,uint32(d5))
u=1
T=d6
h:ce= *_i32(a,uint32(e)+80)
cf=0
if u!=1{goto ah
}
ci=cf
ai:cj=ci<<2
eb= *_i32(a,uint32(ce+cj))
if eb!=d{goto i
}
ec= *_i32(a,uint32(e)+72)
*_i32(a,uint32(ec+cj))=0
i:if T!=0{e=T
goto af
}
g:ck=0
*_i32(a,uint32(Q)+20)=ck
cl= *_i32(a,uint32(Q)+12)
if ck<=cl{goto aj
}
ak: *_i32(a,uint32(Q)+12)= -1
b:return
k:if aD!=78{g=0
goto c
}
goto l
m:aE=w
goto n
p:cE= *_i32(a,uint32(p))
x=cE
aG=0
aH=aF
al:cF= *_i32(a,uint32(x))
if l3==cF{goto am
}
X=aH
an:aI=aG+1
if uint32(aI)<uint32(X){x=x+4
aG=aI
aH=X
goto al
}
goto q
am: *_i32(a,uint32(x))=V
cG= *_i32(a,uint32(p)+16)
X=cG
goto an
v:y=f-28
cV= *_i32(a,uint32(l0)+124)
cW= *_i32(a,uint32(f-20))
Y= *_i32(a,uint32(cV+cW<<4))
aS= *_i32(a,uint32(Y)+20)
if aS!=0{goto ao
}
Z=i
ap:c5= *_i32(a,uint32(q)+8)
aW=f-12
c6= *_i32(a,uint32(aW))
c7=base.I32_div_s(y+c6-Z,int32(28))
if c5!=c7{goto a
}
c8= *_i32(a,uint32(k)+8)
*_i32(a,uint32(aW))=Z+c8*28-y
goto a
t:cR= *_i32(a,uint32(q)+8)
aP=f-12
cS= *_i32(a,uint32(aP))
aQ=28
cT=base.I32_div_s(aM+cS-aQ,aQ)
if cR!=cT{goto a
}
cU= *_i32(a,uint32(k)+8)
aR=28
*_i32(a,uint32(aP))=(cU-aL)*aR+aR
goto a
u:cN=int32(*_u8(a,uint32(f-12)))
if cN&1!=0{goto a
}
aO=f-20
cO= *_i32(a,uint32(aO))
cP= *_i32(a,uint32(q)+8)
if cO!=i+cP*28{goto a
}
cQ= *_i32(a,uint32(k)+8)
*_i32(a,uint32(aO))=i+cQ*28
goto a
s:aN=f-20
cK= *_i32(a,uint32(aN))
cL= *_i32(a,uint32(q)+8)
if cK!=i+cL*28{goto a
}
cM= *_i32(a,uint32(k)+8)
*_i32(a,uint32(aN))=i+cM*28
goto a
r:cJ= *_i32(a,uint32(k)+8)
*_i32(a,uint32(f-24))=i+cJ*28
goto a
ao:cX= *_i32(a,uint32(Y)+8)
cY= *_i32(a,uint32(Y)+16)
r=cY
aT=aS
aq:cZ=int32(*_u8(a,uint32(r+8)))
if cZ==0{goto j
}
c0= *_i32(a,uint32(q)+8)
c1= *_i32(a,uint32(r))
aU= *_i32(a,uint32(l0)+68)
c2=base.I32_div_s(y+c1-aU,int32(28))
if c0!=c2{goto j
}
c3= *_i32(a,uint32(k)+8)
*_i64(a,uint32(r))=base.I64_extend_i32_s(aU+c3*28-y)
j:aV=aT-1
if aV!=0{r=r+(32-cX<<2&16)
aT=aV
goto aq
}
c4= *_i32(a,uint32(l0)+68)
Z=c4
goto ap
w:a1= -1
ab=0
bi=a1
bj=a1
goto P
y:a9=j
goto z
A:bb=a7
goto B
C:bd=a6
goto D
E:A=a5
goto F
G:bf=j
goto H
I:bg=a7
goto J
K:bh=a6
goto L
M:B=a5
goto N
R:ad=C
goto S
T:ae=C
goto U
V: *_i32(a,uint32(ag))=h
goto aa
W:base.MemoryCopy(m,ag,ag+4,bt)
goto X
Y:b=bu
ar:ah= *_i32(a,uint32(b)+4)
if 0<=ah{goto as
}
dx= *_i32(a,uint32(s)+20)
bS=(dx+bs)<<2
if bS==0{goto d
}
dy= *_i32(a,uint32(b)+80)
bT=dy+br
base.MemoryCopy(m,bT,bT+4,bS)
d:bU= *_i32(a,uint32(b))
if bU!=0{b=bU
goto ar
}
goto Z
as:if base.B2i32(l3!=ah)&base.B2i32(ah!=h)!=0{goto d
}
dc= *_i32(a,uint32(b)+60)
dd= *_i32(a,uint32(b)+80)
de= *_i32(a,uint32(dd))
D=0
Fn11406(m,l1,dc,de,D)
a=m.M
bv= *_i32(a,uint32(l1)+40)
df= *_i32(a,uint32(b)+60)
dg= *_i32(a,uint32(b)+4)
bw=base.B2i32(D<=dg)
if bw==D{goto at
}
bz=1
au:bA= *_i32(a,uint32(b)+80)
ai=D
av:E= *_i32(a,uint32(bA+ai<<2))
if bw==0{goto aw
}
dk= *_i32(a,uint32(b)+72)
dl= *_i32(a,uint32(dk))
G=dl
e:bE=bv+E<<5
bF=bE+20
H= *_i32(a,uint32(bE)+20)
bG=base.B2i32(H==0)
if H==0{K=bF
L=bG
goto f
}
if b==H{K=bF
L=bG
goto f
}
t=H
ax:dp= *_i32(a,uint32(t)+4)
if dp<0{goto ay
}
dt= *_i32(a,uint32(t)+72)
I=dt
az:J= *_i32(a,uint32(I))
bM=base.B2i32(J==0)
if J==0{K=I
L=bM
goto f
}
if b!=J{t=J
goto ax
}
K=I
L=bM
f:if L==0{goto aA
}
aB:bN=ai+1
if bN!=bz{ai=bN
goto av
}
du= *_i32(a,uint32(b)+64)
bO=du
aC:dv= *_i32(a,uint32(l1)+32)
bP=dv+bO<<2
ak= *_i32(a,uint32(bP))
if b!=ak{goto aD
}
bQ=ak
bR=bP
aE:dw= *_i32(a,uint32(bQ))
*_i32(a,uint32(bR))=dw
*_i32(a,uint32(b)+60)= -1
*_i32(a,uint32(bv+df<<5)+16)=0
goto d
at:dh= *_i32(a,uint32(l1)+8)
bx= *_i32(a,uint32(b)+64)
by= *_i32(a,uint32(dh+bx*56)+20)
if by==0{bO=bx
goto aC
}
bz=by
goto au
aF:F=0
bC=bB
aG:dm= *_i32(a,uint32(F+bA))
if dm==E{goto aH
}
bD=bC-1
if bD!=0{F=F+4
bC=bD
goto aG
}
G=0
goto e
aw:di= *_i32(a,uint32(l1)+8)
dj= *_i32(a,uint32(b)+64)
bB= *_i32(a,uint32(di+dj*56)+20)
if bB!=0{goto aF
}
G=0
goto e
aH:dn= *_i32(a,uint32(b)+72)
do= *_i32(a,uint32(dn+F))
G=do
goto e
ay:bH=0
bI= *_i32(a,uint32(t)+80)
dq= *_i32(a,uint32(bI))
if E!=dq{goto aI
}
bL=bH
aJ:ds= *_i32(a,uint32(t)+72)
I=ds+bL<<2
goto az
aI:aj=bI+4
bJ=bH
aK:bK=bJ+1
dr= *_i32(a,uint32(aj))
if E!=dr{aj=aj+4
bJ=bK
goto aK
}
bL=bK
goto aJ
aA: *_i32(a,uint32(K))=G
goto aB
aD:al=ak
aL:am= *_i32(a,uint32(al))
if am!=b{al=am
goto aL
}
bQ=am
bR=al
goto aE
ab:N=bW
aM:dE= *_i32(a,uint32(N)+60)
Fn11403(m,l1,dE)
a=m.M
Fn11404(m,l1,N)
a=m.M
bX= *_i32(a,uint32(N))
if bX!=0{N=bX
goto aM
}
goto ac
ad:bZ=o
b0=bY
O=o*28
P=o*36
b1=o
aN:dF= *_i32(a,uint32(l0)+68)
dG=int32(*_u8(a,uint32(dF+O+24)))
if dG!=0{goto aO
}
ar=bZ
as=b0
aP:b8=b1+1
if uint32(b8)<uint32(ar+as){bZ=ar
b0=as
O=O+28
P=P+36
b1=b8
goto aN
}
goto ae
aO:dH= *_i32(a,uint32(l1)+36)
an=dH+P
ao=an+12
b2= *_i32(a,uint32(ao))
if 0<=b2{goto aQ
}
aR:ap=an+16
b4= *_i32(a,uint32(ap))
if 0<=b4{goto aS
}
aT:aq=an+20
b6= *_i32(a,uint32(aq))
if 0<=b6{goto aU
}
aV:dO= *_i32(a,uint32(l0)+68)
dP= *_i32(a,uint32(l1)+36)
Fn11402(m,l1,dO+O,dP+P)
a=m.M
dQ= *_i32(a,uint32(n)+12)
dR= *_i32(a,uint32(n)+8)
ar=dR
as=dQ
goto aP
aQ:Fn11403(m,l1,b2)
a=m.M
dI= *_i32(a,uint32(ao))
b3= -1
*_i32(a,uint32(ao))=b3
dJ= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(dJ+dI<<5)+8)=b3
goto aR
aS:Fn11403(m,l1,b4)
a=m.M
dK= *_i32(a,uint32(ap))
b5= -1
*_i32(a,uint32(ap))=b5
dL= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(dL+dK<<5)+8)=b5
goto aT
aU:Fn11403(m,l1,b6)
a=m.M
dM= *_i32(a,uint32(aq))
b7= -1
*_i32(a,uint32(aq))=b7
dN= *_i32(a,uint32(l1)+40)
*_i32(a,uint32(dN+dM<<5)+8)=b7
goto aV
ag:dZ= *_i32(a,uint32(l1)+8)
d0= *_i32(a,uint32(e)+64)
R= *_i32(a,uint32(dZ+d0*56)+20)
if R==0{goto g
}
d1= *_i32(a,uint32(e)+80)
S=0
cc=R
aW:d2= *_i32(a,uint32(S+d1))
if d2==d{goto aX
}
cd=cc-1
if cd!=0{S=S+4
cc=cd
goto aW
}
u=R
T=0
goto h
aX:d3= *_i32(a,uint32(e)+72)
d4= *_i32(a,uint32(d3+S))
u=R
T=d4
goto h
ah:v=0
cg=cf
aY:ch=v+ce
d7= *_i32(a,uint32(ch))
if d==d7{goto aZ
}
a0:d9= *_i32(a,uint32(ch+4))
if d==d9{goto a1
}
a2:at=cg+2
if u&-2!=at{v=v+8
cg=at
goto aY
}
if u&1==0{goto i
}
ci=at
goto ai
aZ:d8= *_i32(a,uint32(e)+72)
*_i32(a,uint32(d8+v))=0
goto a0
a1:ea= *_i32(a,uint32(e)+72)
*_i32(a,uint32(ea+v+4))=0
goto a2
aj:ed= *_i32(a,uint32(l1)+36)
cm=cl
a3:c=ed+cm*36
ee= *_i32(a,uint32(c))
if d!=ee{goto a4
}
co= -1
*_i32(a,uint32(c))=co
eh= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=co
au=eh
a5:ei= *_i32(a,uint32(c)+4)
if d==ei{goto a6
}
a7:ej= *_i32(a,uint32(c)+8)
if d==ej{goto a8
}
a9:if 0<=au{cm=au
goto a3
}
goto ak
a4:ef= *_i32(a,uint32(c)+4)
if ef==d{goto ba
}
cn=32
bb:eg= *_i32(a,uint32(c+cn))
au=eg
goto a5
ba:cn=28
goto bb
a6:cp= -1
*_i32(a,uint32(c)+28)=cp
*_i32(a,uint32(c)+4)=cp
goto a7
a8:cq= -1
*_i32(a,uint32(c)+32)=cq
*_i32(a,uint32(c)+8)=cq
goto a9
}
func Fn12538(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,ad,ae,g,x,y,af,ag,e,ah,b,ai,aj,ak,al,l int32
var am,z,an,A,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az int32
var n,aA,aB,aC,aD,o,p,aE,aF,q,B,aG,aH,aI,aJ,aK int32
var aL,C,aM,aN,aO,D,aP,E,aQ,aR,aS,F,r,aT,s,aU int32
var aV,c,G,aW,aX,aY,aZ,H,a0,a1,a2,I,a3,J,a4,K int32
var a5,h,a6,a7,L,t,a8,i,a9,ba,N,bb,O,bc,P,bd int32
var be,Q,bf,bg,u,bh,R,bi,S,bj,bk,bl,bm,bn,bo,bp int32
var bq,d,T,br,U,V,bs,bt,bu,W,bv,bw,bx,by,bz,bA int32
var bB,bC,X,bD,bE,bF,v,bG,Y,bH,Z,bI,bJ,bK,bL,bM int32
var j,bN,w,bO,aa,bP,ab,bQ,bR,bS,k,bT,f,bU int32
var bV int64
_,_,_=bq,bs,bw
ac=m.G0
ad=m.G4
if ac-ad<65536{goto n
}
ae=m.G0
m.G0=ae-32
*_i32(a,uint32(l0))=l1
g= *_i32(a,uint32(l1)+4)
x=int32(*_u8(a,uint32(l1)+25))
if x&6!=0{goto o
}
switch x-1{case 0:goto p
default:e=0
case 7:goto q
}
c:ah= *_i32(a,uint32(l1)+16)
b=Fn12537(m,e,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *(*int32)(unsafe.Add(a,_consts[0]))
if aj!=0{goto r
}
switch b+1{case 0:goto s
case 1:goto t
default:}
az= *_i32(a,uint32(b)+64)
if az!=1{goto d
}
n= *_i32(a,uint32(b)+68)
aA=int32(*_u8(a,uint32(n)+24))
if aA!=62{goto d
}
aB=int32(*_u8(a,uint32(n)+25))
if aB!=1{goto d
}
aC= *(*int32)(unsafe.Add(a,_consts[83]))
if aC!=8755{goto d
}
aD=int32(*_u8(a,uint32(l1)+27))
if aD==0{goto l
}
o= *_i32(a,uint32(n)+4)
p= *_i32(a,uint32(o))
aE= *_i32(a,uint32(o)+4)
aF= *_i32(a,uint32(l1)+12)
q=l0+aF
B= *_i32(a,uint32(o)+8)
*_i32(a,uint32(q)+8)=B
*_i32(a,uint32(q)+4)=aE
*_i32(a,uint32(q))=p
if B&65280==0{goto l
}
aG= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aG+1
l:Fn13624(m,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn13619(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn11460(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
b:j=int32(*_u8(a,uint32(l1)+25))
if j&6==0{k=j
goto g
}
bN= *_i32(a,uint32(l1)+4)
w=l0+bN
bO=int32(*_u8(a,uint32(w)+9))
if bO==0{k=j
goto g
}
aa= *_i32(a,uint32(w))
bP= *_i32(a,uint32(aa))
ab=bP-1
*_i32(a,uint32(aa))=ab
if ab!=0{k=j
goto g
}
bQ= *_i32(a,uint32(w))
Fn13802(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=int32(*_u8(a,uint32(l1)+25))
k=bS
g:if k&1!=0{goto u
}
bT= *_i32(a,uint32(l0))
f=bT+28
e:bU=m.G0
m.G0=bU+32
return f
n:base.Wasm_trap_unreachable()
for{}
o:e=l0+g
goto c
q:y=l0+g
af=int32(*_u8(a,uint32(y)+8))
if af!=0{e=y
goto c
}
Fn12090(m,g,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=28089048
goto c
p:e=g
goto c
a:return 0
r:ak=int32(*_u8(a,uint32(l1)+25))
if ak&6==0{goto h
}
al= *_i32(a,uint32(l1)+4)
l=l0+al
am=int32(*_u8(a,uint32(l)+9))
if am==0{goto h
}
z= *_i32(a,uint32(l))
an= *_i32(a,uint32(z))
A=an-1
*_i32(a,uint32(z))=A
if A!=0{goto h
}
ao= *_i32(a,uint32(l))
Fn13802(m,ao)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:if uint32(b-1)<=4294967293{goto v
}
w:as=int32(*_u8(a,uint32(l1)+27))
if as&6!=0{goto x
}
y:au= *_i32(a,uint32(l0))
f=au
goto e
v:Fn13619(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn11460(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto w
x:at= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+at)+8)=0
goto y
t:ax=int32(*_u8(a,uint32(l1)+27))
if ax==0{goto b
}
ay= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ay)+8)=2
goto b
s:av=int32(*_u8(a,uint32(l1)+27))
if av==0{goto b
}
aw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aw)+8)=3
goto b
d:aK=int32(*_u8(a,uint32(l1)+27))
if aK!=0{goto z
}
C=0
A:aM= *_i32(a,uint32(l0)+12)
aN= *_i32(a,uint32(aM)+12)
*_i32(a,uint32(b)+12)=aN
aO= *_i32(a,uint32(b)+44)
D=aO+3
aP= *_i32(a,uint32(l0)+24)
E=aP&776
aQ= *_i32(a,uint32(l0)+16)
aR=int32(*_u8(a,uint32(b)))
if aR!=1{goto B
}
F=D
C:r=F<<4
aT= *(*int32)(unsafe.Add(a,_consts[84]))
s= *(*int32)(unsafe.Add(a,_consts[85]))
if uint32(aT-s)<uint32(r){goto D
}
*(*int32)(unsafe.Add(a,_consts[85]))=s+r
c=s
G=E|1114112
E: *_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+24)=G
*_i32(a,uint32(c)+16)=aQ
*_i32(a,uint32(c)+12)=b
aW=int32(*_u8(a,uint32(l0)+26))
if aW&16!=0{goto F
}
aY=Fn12041(m)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
H=aY
G: *_i32(a,uint32(c)+32)=l0
*_i32(a,uint32(c)+36)=H
*_i32(a,uint32(c)+8)=C
*_i32(a,uint32(c)+4)=0
a0= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c))=a0
a1= *_i32(a,uint32(b)+60)
if a1!=0{goto H
}
I:I= *_i32(a,uint32(b)+36)
if I==0{goto J
}
h=I
K:if h&1!=0{goto L
}
L=h
M: *(*int32)(unsafe.Add(a,_consts[86]))=c
*_i32(a,uint32(c)+40)=L
t= *_i32(a,uint32(c)+12)
a8=int32(*_u16(a,uint32(t)+6))
if a8&260!=0{goto i
}
i= *_i32(a,uint32(t)+36)
if i==0{goto i
}
if i&1!=0{goto N
}
N=i
O:bb=int32(*_u8(a,uint32(t)))
if bb==1{goto P
}
O=28094504
Q:bc= *_i32(a,uint32(O))
P=N+bc<<2
bd= *_i32(a,uint32(P))
if bd==3{goto i
}
Fn13607(m,c,P)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
i:Q= *(*int32)(unsafe.Add(a,_consts[83]))
if Q==8755{goto R
}
bn= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=bn|131072
m.T0[Q].(func(*base.Module,int32))(m,c)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp=int32(*_u8(a,uint32(c)+26))
if bp&4!=0{goto S
}
*(*int32)(unsafe.Add(a,_consts[85]))=c
f:Fn13624(m,b)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
Fn13619(m,b)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn11460(m,b)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC= *(*int32)(unsafe.Add(a,_consts[0]))
if bC==0{goto b
}
X= *_i32(a,uint32(l0))
bD=int32(*_u8(a,uint32(X)+24))
if bD!=149{goto T
}
U:bE=int32(*_u8(a,uint32(l1)+25))
if bE&6==0{goto j
}
bF= *_i32(a,uint32(l1)+4)
v=l0+bF
bG=int32(*_u8(a,uint32(v)+9))
if bG==0{goto j
}
Y= *_i32(a,uint32(v))
bH= *_i32(a,uint32(Y))
Z=bH-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto j
}
bI= *_i32(a,uint32(v))
Fn13802(m,bI)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
j:bK=int32(*_u8(a,uint32(l1)+27))
if bK&6!=0{goto V
}
W:bM= *_i32(a,uint32(l0))
f=bM
goto e
z:aL= *_i32(a,uint32(l1)+12)
C=l0+aL
goto A
B:aS= *_i32(a,uint32(b)+60)
F=aS+D
goto C
D:aU=Fn12045(m,r)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
c=aU
G=E|1376256
goto E
F:aX= *_i32(a,uint32(l0)+36)
H=aX
goto G
H:Fn12042(m,c)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto I
J:a3= *_i32(a,uint32(b)+56)
J=Fn11462(m,a3)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
*_i32(a,uint32(b)+36)=J
K= *_i32(a,uint32(b)+56)
if K!=0{goto X
}
Y:a5= *_i32(a,uint32(b)+36)
h=a5
goto K
X:base.MemoryFill(m,J,int32(0),K)
goto Y
L:a6= *(*int32)(unsafe.Add(a,_consts[87]))
a7= *_i32(a,uint32(a6+h))
L=a7
goto M
N:a9= *(*int32)(unsafe.Add(a,_consts[87]))
ba= *_i32(a,uint32(a9+i))
N=ba
goto O
P:O=28094508
goto Q
R:bf=int32(*_u8(a,uint32(l1)+25))
if bf&6==0{goto k
}
bg= *_i32(a,uint32(l1)+4)
u=l0+bg
bh=int32(*_u8(a,uint32(u)+9))
if bh==0{goto k
}
R= *_i32(a,uint32(u))
bi= *_i32(a,uint32(R))
S=bi-1
*_i32(a,uint32(R))=S
if S!=0{goto k
}
bj= *_i32(a,uint32(u))
Fn13802(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
k:bl= *(*int32)(unsafe.Add(a,_consts[86]))
bm= *_i32(a,uint32(bl))
f=bm|1
goto e
S:bq=28089384
d= *(*int32)(unsafe.Add(a,_consts[88]))
T= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[88]))=T
bV= *_i64(a,uint32(T))
*(*int64)(unsafe.Add(a,_consts[85]))=bV
br= *_i32(a,uint32(d)+4)
U=br-d
if U==16384{goto Z
}
W= *(*int32)(unsafe.Add(a,_consts[89]))
if 31<uint32(W){goto m
}
bv= *(*int32)(unsafe.Add(a,_consts[90]))
if U!=bv{goto m
}
bw=28090640
bx= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(d)+8)=bx
*(*int32)(unsafe.Add(a,_consts[89]))=W+1
*(*int32)(unsafe.Add(a,_consts[91]))=d
goto f
Z:V= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(V)<=31{goto aa
}
Fn11415(m,d)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
goto f
aa:bs=28090648
bt= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(d)+8)=bt
*(*int32)(unsafe.Add(a,_consts[92]))=V+1
*(*int32)(unsafe.Add(a,_consts[93]))=d
goto f
m:Fn11415(m,d)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
goto f
T: *(*int32)(unsafe.Add(a,_consts[94]))=X
*_i32(a,uint32(l0))=28089832
goto U
V:bL= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bL)+8)=0
goto W
u:f=l1+28
goto e
}
func Fn12539(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var S,T,U,V,W,b,X,Y,Z,h,aa,t,ab,u,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,i,ao,ap,aq,ar,j int32
var k,as,at,l,v,au,av,aw,ax,ay,az,w,aA,aB,aC,x int32
var aD,y,aE,aF,aG,z,n,aH,o,aI,aJ,c,A,aK,aL,aM int32
var aN,B,aO,aP,aQ,C,aR,f,aS,D,e,aT,aU,E,F,aV int32
var p,aW,G,aX,H,aY,aZ,a0,q,a1,a2,a3,a4,a5,d,I int32
var a6,J,K,a7,a8,a9,L,ba,bb,bc,bd,be,bf,bg,bh,N int32
var bi,bj,r,bk,O,bl,P,bm,bn,bo,bp,bq,br,s,bs,Q int32
var bt,R,bu,bv,bw,g,bx int32
var by int64
_,_,_=a5,a7,bb
S=m.G0
T=m.G4
if S-T<65536{goto n
}
U=m.G0
m.G0=U-32
*_i32(a,uint32(l0))=l1
V= *_i32(a,uint32(l1)+4)
W= *_i32(a,uint32(l1)+16)
b=Fn12537(m,l0+V,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[0]))
if Y!=0{goto o
}
switch b+1{case 0:goto p
case 1:goto q
default:}
an= *_i32(a,uint32(b)+64)
if an!=1{goto c
}
i= *_i32(a,uint32(b)+68)
ao=int32(*_u8(a,uint32(i)+24))
if ao!=62{goto c
}
ap=int32(*_u8(a,uint32(i)+25))
if ap!=1{goto c
}
aq= *(*int32)(unsafe.Add(a,_consts[83]))
if aq!=8755{goto c
}
ar=int32(*_u8(a,uint32(l1)+27))
if ar==0{goto g
}
j= *_i32(a,uint32(i)+4)
k= *_i32(a,uint32(j))
as= *_i32(a,uint32(j)+4)
at= *_i32(a,uint32(l1)+12)
l=l0+at
v= *_i32(a,uint32(j)+8)
*_i32(a,uint32(l)+8)=v
*_i32(a,uint32(l)+4)=as
*_i32(a,uint32(l))=k
if v&65280==0{goto g
}
au= *_i32(a,uint32(k))
*_i32(a,uint32(k))=au+1
g:Fn13624(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn13619(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn11460(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
b:br= *_i32(a,uint32(l1)+4)
s=l0+br
bs=int32(*_u8(a,uint32(s)+9))
if bs==0{goto h
}
Q= *_i32(a,uint32(s))
bt= *_i32(a,uint32(Q))
R=bt-1
*_i32(a,uint32(Q))=R
if R!=0{goto h
}
bu= *_i32(a,uint32(s))
Fn13802(m,bu)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
h:bw= *_i32(a,uint32(l0))
g=bw+28
e:bx=m.G0
m.G0=bx+32
return g
n:base.Wasm_trap_unreachable()
for{}
a:return 0
f:bq= *_i32(a,uint32(l0))
g=bq
goto e
o:Z= *_i32(a,uint32(l1)+4)
h=l0+Z
aa=int32(*_u8(a,uint32(h)+9))
if aa==0{goto i
}
t= *_i32(a,uint32(h))
ab= *_i32(a,uint32(t))
u=ab-1
*_i32(a,uint32(t))=u
if u!=0{goto i
}
ac= *_i32(a,uint32(h))
Fn13802(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i:if uint32(b-1)<=4294967293{goto r
}
s:ag=int32(*_u8(a,uint32(l1)+27))
if ag&6==0{goto f
}
ah= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ah)+8)=0
ai= *_i32(a,uint32(l0))
g=ai
goto e
r:Fn13619(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn11460(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto s
q:al=int32(*_u8(a,uint32(l1)+27))
if al==0{goto b
}
am= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+am)+8)=2
goto b
p:aj=int32(*_u8(a,uint32(l1)+27))
if aj==0{goto b
}
ak= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ak)+8)=3
goto b
c:ay=int32(*_u8(a,uint32(l1)+27))
if ay!=0{goto t
}
w=0
u:aA= *_i32(a,uint32(l0)+12)
aB= *_i32(a,uint32(aA)+12)
*_i32(a,uint32(b)+12)=aB
aC= *_i32(a,uint32(b)+44)
x=aC+3
aD= *_i32(a,uint32(l0)+24)
y=aD&776
aE= *_i32(a,uint32(l0)+16)
aF=int32(*_u8(a,uint32(b)))
if aF!=1{goto v
}
z=x
w:n=z<<4
aH= *(*int32)(unsafe.Add(a,_consts[84]))
o= *(*int32)(unsafe.Add(a,_consts[85]))
if uint32(aH-o)<uint32(n){goto x
}
*(*int32)(unsafe.Add(a,_consts[85]))=o+n
c=o
A=y|1114112
y: *_i32(a,uint32(c)+28)=0
*_i32(a,uint32(c)+24)=A
*_i32(a,uint32(c)+16)=aE
*_i32(a,uint32(c)+12)=b
aK=int32(*_u8(a,uint32(l0)+26))
if aK&16!=0{goto z
}
aM=Fn12041(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
B=aM
A: *_i32(a,uint32(c)+32)=l0
*_i32(a,uint32(c)+36)=B
*_i32(a,uint32(c)+8)=w
*_i32(a,uint32(c)+4)=0
aO= *_i32(a,uint32(b)+68)
*_i32(a,uint32(c))=aO
aP= *_i32(a,uint32(b)+60)
if aP!=0{goto B
}
C:C= *_i32(a,uint32(b)+36)
if C!=0{e=C
goto j
}
aR= *_i32(a,uint32(b)+56)
f=Fn11462(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(b)+36)=f
D= *_i32(a,uint32(b)+56)
if D==0{e=f
goto j
}
base.MemoryFill(m,f,int32(0),D)
e=f
j:if e&1!=0{goto D
}
E=e
E: *(*int32)(unsafe.Add(a,_consts[86]))=c
*_i32(a,uint32(c)+40)=E
F= *(*int32)(unsafe.Add(a,_consts[83]))
if F==8755{goto F
}
a2= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=a2|131072
m.T0[F].(func(*base.Module,int32))(m,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=int32(*_u8(a,uint32(c)+26))
if a4&4!=0{goto G
}
*(*int32)(unsafe.Add(a,_consts[85]))=c
d:Fn13624(m,b)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn13619(m,b)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
Fn11460(m,b)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
bh= *(*int32)(unsafe.Add(a,_consts[0]))
if bh==0{goto b
}
N= *_i32(a,uint32(l0))
bi=int32(*_u8(a,uint32(N)+24))
if bi!=149{goto H
}
I:bj= *_i32(a,uint32(l1)+4)
r=l0+bj
bk=int32(*_u8(a,uint32(r)+9))
if bk==0{goto k
}
O= *_i32(a,uint32(r))
bl= *_i32(a,uint32(O))
P=bl-1
*_i32(a,uint32(O))=P
if P!=0{goto k
}
bm= *_i32(a,uint32(r))
Fn13802(m,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
k:bo=int32(*_u8(a,uint32(l1)+27))
if bo&6==0{goto f
}
bp= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+bp)+8)=0
goto f
t:az= *_i32(a,uint32(l1)+12)
w=l0+az
goto u
v:aG= *_i32(a,uint32(b)+60)
z=aG+x
goto w
x:aI=Fn12045(m,n)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
c=aI
A=y|1376256
goto y
z:aL= *_i32(a,uint32(l0)+36)
B=aL
goto A
B:Fn12042(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto C
D:aT= *(*int32)(unsafe.Add(a,_consts[87]))
aU= *_i32(a,uint32(aT+e))
E=aU
goto E
F:aV= *_i32(a,uint32(l1)+4)
p=l0+aV
aW=int32(*_u8(a,uint32(p)+9))
if aW==0{q=c
goto l
}
G= *_i32(a,uint32(p))
aX= *_i32(a,uint32(G))
H=aX-1
*_i32(a,uint32(G))=H
if H!=0{q=c
goto l
}
aY= *_i32(a,uint32(p))
Fn13802(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *(*int32)(unsafe.Add(a,_consts[86]))
q=a0
l:a1= *_i32(a,uint32(q))
g=a1|1
goto e
G:a5=28089384
d= *(*int32)(unsafe.Add(a,_consts[88]))
I= *_i32(a,uint32(d)+8)
*(*int32)(unsafe.Add(a,_consts[88]))=I
by= *_i64(a,uint32(I))
*(*int64)(unsafe.Add(a,_consts[85]))=by
a6= *_i32(a,uint32(d)+4)
J=a6-d
if J==16384{goto J
}
L= *(*int32)(unsafe.Add(a,_consts[89]))
if 31<uint32(L){goto m
}
ba= *(*int32)(unsafe.Add(a,_consts[90]))
if J!=ba{goto m
}
bb=28090640
bc= *(*int32)(unsafe.Add(a,_consts[91]))
*_i32(a,uint32(d)+8)=bc
*(*int32)(unsafe.Add(a,_consts[89]))=L+1
*(*int32)(unsafe.Add(a,_consts[91]))=d
goto d
J:K= *(*int32)(unsafe.Add(a,_consts[92]))
if uint32(K)<=31{goto K
}
Fn11415(m,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto d
K:a7=28090648
a8= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(d)+8)=a8
*(*int32)(unsafe.Add(a,_consts[92]))=K+1
*(*int32)(unsafe.Add(a,_consts[93]))=d
goto d
m:Fn11415(m,d)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto d
H: *(*int32)(unsafe.Add(a,_consts[94]))=N
*_i32(a,uint32(l0))=28089832
goto I
}
func Fn12977(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aR,e,aS,d,h,O,r,aT,aU,s,aV,aW,aX,g,P,aY int32
var aZ,Q,a0,a1,t,a2,R,a3,S,a4,a5,a6,c,a7,T,U int32
var u,v,V,a8,W,a9,X,w,Y,x,ba,Z,i,bb,bc,aa int32
var bd,be,y,bf,ab,bg,ac,bh,bi,bj,ad,bk,ae,af,bl,bm int32
var j,z,bn,ag,A,ah,k,l,ai,bo,bp,aj,B,ak,C,n int32
var b,bq,al,am,an,br,bs,bt,ao,ap,aq,ar,as,bu,bv,bw int32
var at,bx,by,D,bz,au,bA,av,bB,bC,bD,E,bE,bF,bG,aw int32
var bH,bI,F,bJ,ax,bK,ay,bL,bM,bN,G,bO,bP,bQ,bR,bS int32
var bT,bU,bV,o,bW,bX,bY,bZ,b0,az,b1,b2,H,b3,aA,b4 int32
var aB,b5,b6,b7,b8,aC,b9,ca,I,cb,aD,cc,aE,cd,ce,cf int32
var cg,ch,ci,cj,ck,aF,cl,cm,J,cn,aG,co,aH,cp,cq,cr int32
var cs,ct,cu,aI,cv,cw,K,cx,aJ,cy,aK,cz,cA,cB,p,cC int32
var cD,q,aL,aM,aN,cE,cF,cG,cH,L,cI,aO,cJ,aP,cK,cL int32
var f int32
var aQ,cM,cN,N,cO int64
_=cM
aR=m.G0
e=aR-48
m.G0=e
*_i32(a,uint32(l0))=l1
aS= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(l0+aS))
h= *_i32(a,uint32(l1)+8)
O=int32(*_u8(a,uint32(l1)+26))
if O&6!=0{goto x
}
s=l0+h
aV=int32(*_u8(a,uint32(s)+8))
switch aV{case 0:goto y
default:g=s
case 10:goto z
}
c:P=int32(*_u8(a,uint32(g)+8))
if P!=6{goto A
}
c= *_i32(a,uint32(g))
a7= *_i32(a,uint32(c)+16)
if a7!=5{goto o
}
T=c+20
U=8549002
if T==U{goto B
}
u=T
v=U
V=5
C:a8=int32(*_u8(a,uint32(u)))
W=int32(*_u8(a,uint32(a8)+uint32(_consts[26])))
a9=int32(*_u8(a,uint32(v)))
X=int32(*_u8(a,uint32(a9)+uint32(_consts[26])))
if W==X{goto D
}
x=W-X
p:if x!=0{goto o
}
ba= *_i32(a,uint32(l1)+12)
Z=l0+ba
i= *_i32(a,uint32(d)+4)
*_i32(a,uint32(Z))=i
bb=int32(*_u8(a,uint32(i)+4))
if bb&64!=0{goto E
}
bc= *_i32(a,uint32(i))
*_i32(a,uint32(i))=bc+1
aa=262
F: *_i32(a,uint32(Z)+8)=aa
bd=int32(*_u8(a,uint32(l1)+26))
if bd&6==0{goto e
}
be= *_i32(a,uint32(l1)+8)
y=l0+be
bf=int32(*_u8(a,uint32(y)+9))
if bf==0{goto e
}
ab= *_i32(a,uint32(y))
bg= *_i32(a,uint32(ab))
ac=bg-1
*_i32(a,uint32(ab))=ac
if ac!=0{goto e
}
bh= *_i32(a,uint32(y))
Fn13802(m,bh)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
e:f=l1+28
b:m.G0=e+48
return f
x:if O==2{goto G
}
r=l0+h
aT=int32(*_u8(a,uint32(r)+8))
if aT!=10{g=r
goto c
}
aU= *_i32(a,uint32(r))
g=aU+8
goto c
G:g=l0+h
goto c
z:aX= *_i32(a,uint32(s))
g=aX+8
goto c
y:Fn12090(m,h,l0)
a=m.M
aW=m.ExcPending
if aW==0{g=28089048
goto c
}
a:return 0
A:Fn12055(m,P)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aZ= *_i32(a,uint32(l1)+12)
Q=0
*_i32(a,uint32(l0+aZ)+8)=Q
a0=int32(*_u8(a,uint32(l1)+26))
if a0&6==Q{goto f
}
a1= *_i32(a,uint32(l1)+8)
t=l0+a1
a2=int32(*_u8(a,uint32(t)+9))
if a2==0{goto f
}
R= *_i32(a,uint32(t))
a3= *_i32(a,uint32(R))
S=a3-1
*_i32(a,uint32(R))=S
if S!=0{goto f
}
a4= *_i32(a,uint32(t))
Fn13802(m,a4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
f:a6= *_i32(a,uint32(l0))
f=a6
goto b
o:bj=int32(*_u8(a,uint32(d)+19))
if bj&1==0{goto q
}
ad= *_i32(a,uint32(d)+216)
if ad==0{goto q
}
bk= *(*int32)(unsafe.Add(a,_consts[87]))
ae= *_i32(a,uint32(bk+ad))
if ae!=0{goto H
}
I:bl=Fn11541(m,d)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
j=bl
r:aQ= *_i64(a,uint32(c)+8)
if aQ==0{goto J
}
N=aQ
K:z= *_i32(a,uint32(j)+16)
bn= *_i32(a,uint32(j)+12)
ag= *_i32(a,uint32(z+(bn|base.I32_wrap_i64(N))<<2))
if ag== -1{goto L
}
A=ag+z
ah= *_i32(a,uint32(A)+24)
if ah==c{C=A
goto s
}
k=A
l=ah
M:cO= *_i64(a,uint32(k)+16)
if cO!=N{goto g
}
if l==0{goto g
}
ai= *_i32(a,uint32(l)+16)
bo= *_i32(a,uint32(c)+16)
if ai!=bo{goto g
}
bp=Fn37983(m,l+20,c+20,ai)
a=m.M
if bp==0{C=k
goto s
}
g:aj= *_i32(a,uint32(k)+12)
if aj== -1{goto N
}
B=aj+z
ak= *_i32(a,uint32(B)+24)
if ak!=c{k=B
l=ak
goto M
}
C=B
s:n=C
t:if n!=0{goto O
}
cs= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e)+4)=c
*_i32(a,uint32(e))=cs
Fn13876(m,0,9198916,e)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu= *_i32(a,uint32(l1)+12)
aI=0
*_i32(a,uint32(l0+cu)+8)=aI
cv=int32(*_u8(a,uint32(l1)+26))
if cv&6==aI{goto h
}
cw= *_i32(a,uint32(l1)+8)
K=l0+cw
cx=int32(*_u8(a,uint32(K)+9))
if cx==0{goto h
}
aJ= *_i32(a,uint32(K))
cy= *_i32(a,uint32(aJ))
aK=cy-1
*_i32(a,uint32(aJ))=aK
if aK!=0{goto h
}
cz= *_i32(a,uint32(K))
Fn13802(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
h:cB= *_i32(a,uint32(l0))
f=cB
goto b
B:x=0
goto p
P:x=0
goto p
D:w=1
Y=V-w
if Y!=0{u=u+w
v=v+w
V=Y
goto C
}
goto P
E:aa=6
goto F
q:j=d+160
goto r
H:af= *_i32(a,uint32(ae)+4)
if af!=0{j=af
goto r
}
goto I
u:p= *_i32(a,uint32(b))
cC= *_i32(a,uint32(b)+4)
cD= *_i32(a,uint32(l1)+12)
q=l0+cD
aL= *_i32(a,uint32(b)+8)
*_i32(a,uint32(q)+8)=aL
*_i32(a,uint32(q)+4)=cC
*_i32(a,uint32(q))=p
if aL&65280==0{goto v
}
aM= *_i32(a,uint32(p)+4)
if aM&15!=8{goto Q
}
aN=0
R:if aN==0{goto S
}
Fn13807(m,q)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
v:cG=int32(*_u8(a,uint32(l1)+26))
if cG&6==0{goto i
}
cH= *_i32(a,uint32(l1)+8)
L=l0+cH
cI=int32(*_u8(a,uint32(L)+9))
if cI==0{goto i
}
aO= *_i32(a,uint32(L))
cJ= *_i32(a,uint32(aO))
aP=cJ-1
*_i32(a,uint32(aO))=aP
if aP!=0{goto i
}
cK= *_i32(a,uint32(L))
Fn13802(m,cK)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
i:f=l1+28
goto b
J:cM=Fn13772(m,c)
a=m.M
cN= *_i64(a,uint32(c)+8)
N=cN
goto K
L:n=0
goto t
N:n=0
goto t
O:b= *_i32(a,uint32(n))
bq= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(bq)+12)
am=1
an= *_i32(a,uint32(b)+12)
if an&am!=0{goto T
}
if an&4!=0{goto U
}
bs= *_i32(a,uint32(b)+24)
bt=Fn13571(m,bs,al)
a=m.M
ao=bt
V:ap=ao
W:if ap==0{goto X
}
E= *_i32(a,uint32(d)+16)
if E&2!=0{goto Y
}
G= *_i32(a,uint32(b)+12)
if G&2048==0{o=E
goto w
}
if G&16!=0{o=E
goto w
}
bO= *_i32(a,uint32(b)+24)
bP=int32(*_u8(a,uint32(bO)))
if bP==2{goto Z
}
aa:Fn12070(m,b,c)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
bR= *_i32(a,uint32(b)+24)
bS=int32(*_u8(a,uint32(bR)))
if bS==2{goto ab
}
ac:bU= *(*int32)(unsafe.Add(a,_consts[0]))
if bU!=0{goto ad
}
bV= *_i32(a,uint32(d)+16)
o=bV
w:if o&268435456==0{goto d
}
bW= *_i32(a,uint32(d)+348)
if bW==0{goto d
}
if o&4096!=0{goto d
}
bX=int32(*_u8(a,uint32(d)))
if bX!=2{goto d
}
bY=Fn11543(m,d)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!= -1{goto d
}
b0= *_i32(a,uint32(l1)+12)
az=0
*_i32(a,uint32(l0+b0)+8)=az
b1=int32(*_u8(a,uint32(l1)+26))
if b1&6==az{goto j
}
b2= *_i32(a,uint32(l1)+8)
H=l0+b2
b3=int32(*_u8(a,uint32(H)+9))
if b3==0{goto j
}
aA= *_i32(a,uint32(H))
b4= *_i32(a,uint32(aA))
aB=b4-1
*_i32(a,uint32(aA))=aB
if aB!=0{goto j
}
b5= *_i32(a,uint32(H))
Fn13802(m,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
j:b7= *_i32(a,uint32(l0))
f=b7
goto b
T:ao=am
goto V
U:br= *_i32(a,uint32(b)+24)
ap=base.B2i32(br==al)
goto W
X:aq= *_i32(a,uint32(b)+12)
if aq&4!=0{goto ae
}
ar=9037322
af:if aq&1!=0{goto ag
}
as=ar
ah:bu= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e)+40)=c
*_i32(a,uint32(e)+36)=bu
*_i32(a,uint32(e)+32)=as
Fn13876(m,0,9198782,e+32)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw= *_i32(a,uint32(l1)+12)
at=0
*_i32(a,uint32(l0+bw)+8)=at
bx=int32(*_u8(a,uint32(l1)+26))
if bx&6==at{goto k
}
by= *_i32(a,uint32(l1)+8)
D=l0+by
bz=int32(*_u8(a,uint32(D)+9))
if bz==0{goto k
}
au= *_i32(a,uint32(D))
bA= *_i32(a,uint32(au))
av=bA-1
*_i32(a,uint32(au))=av
if av!=0{goto k
}
bB= *_i32(a,uint32(D))
Fn13802(m,bB)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
k:bD= *_i32(a,uint32(l0))
f=bD
goto b
ae:ar=8891405
goto af
ag:as=9114399
goto ah
Y:bE= *_i32(a,uint32(d)+4)
*_i32(a,uint32(e)+20)=c
*_i32(a,uint32(e)+16)=bE
Fn13876(m,0,8406595,e+16)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(l1)+12)
aw=0
*_i32(a,uint32(l0+bG)+8)=aw
bH=int32(*_u8(a,uint32(l1)+26))
if bH&6==aw{goto l
}
bI= *_i32(a,uint32(l1)+8)
F=l0+bI
bJ=int32(*_u8(a,uint32(F)+9))
if bJ==0{goto l
}
ax= *_i32(a,uint32(F))
bK= *_i32(a,uint32(ax))
ay=bK-1
*_i32(a,uint32(ax))=ay
if ay!=0{goto l
}
bL= *_i32(a,uint32(F))
Fn13802(m,bL)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
l:bN= *_i32(a,uint32(l0))
f=bN
goto b
d:cg=int32(*_u8(a,uint32(b)+8))
if cg!=11{goto u
}
ch= *_i32(a,uint32(b)+24)
ci=Fn11542(m,b,c,ch)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
if ci==0{goto u
}
ck= *_i32(a,uint32(l1)+12)
aF=0
*_i32(a,uint32(l0+ck)+8)=aF
cl=int32(*_u8(a,uint32(l1)+26))
if cl&6==aF{goto m
}
cm= *_i32(a,uint32(l1)+8)
J=l0+cm
cn=int32(*_u8(a,uint32(J)+9))
if cn==0{goto m
}
aG= *_i32(a,uint32(J))
co= *_i32(a,uint32(aG))
aH=co-1
*_i32(a,uint32(aG))=aH
if aH!=0{goto m
}
cp= *_i32(a,uint32(J))
Fn13802(m,cp)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
m:cr= *_i32(a,uint32(l0))
f=cr
goto b
ad:b8= *_i32(a,uint32(l1)+12)
aC=0
*_i32(a,uint32(l0+b8)+8)=aC
b9=int32(*_u8(a,uint32(l1)+26))
if b9&6==aC{goto n
}
ca= *_i32(a,uint32(l1)+8)
I=l0+ca
cb=int32(*_u8(a,uint32(I)+9))
if cb==0{goto n
}
aD= *_i32(a,uint32(I))
cc= *_i32(a,uint32(aD))
aE=cc-1
*_i32(a,uint32(aD))=aE
if aE!=0{goto n
}
cd= *_i32(a,uint32(I))
Fn13802(m,cd)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
n:cf= *_i32(a,uint32(l0))
f=cf
goto b
Z: *_i32(a,uint32(b)+12)=G|16
goto aa
ab:bT= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=bT& -17
goto ac
Q:aN=aM&128
goto R
S:cE= *_i32(a,uint32(p))
*_i32(a,uint32(p))=cE+1
goto v
}
func Fn14076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var bj,b,y,q,ag,E,ah,bk,bl,ai,F,z,bm,G,aj,d int32
var bn,h,bo,ak,al,am,H,an,ao,ap,aq,bp,bq,br,bs,I int32
var bt,ar,bu,J,bv,bw,bx,by,as,at,bz,bA,i,au,bB,j int32
var av,K,L,A,k,N,bC,aw,ax,ay,bD,O,c,e,r,bE int32
var bF,az,bG,bH,aA,B,l,aB,bI,aC,aD,aE,bJ,s,aF,aG int32
var aH,bK,t,C,aI,aJ,aK,aL,aM,bL,aN,aO,P,aP,D,aQ int32
var aR,aS,Q,bM,aT,aU,p,aV,aW,n,R,aX,S,T,U,bN int32
var V,aY,W,X,bO,o,aZ,a0,a1,Y,bP,a2,a3,u,a4,a5 int32
var v,a6,Z,aa,ab,bQ,ac,a7,bR,a8,bS,w,bT,bU,bV,ad int32
var bW,f,g,ae,a9,bX,bY,ba,bZ,af int32
var bb,bc,b0,x,bd,be,bf,bg,bh,bi int64
_,_,_,_=bw,bz,bI,bY
bj=m.G0
b=bj-6208
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[95]))=2
*_i64(a,uint32(b)+uint32(_consts[96]))=4294967296
y= -224
q:q=b+5936+y
*_i32(a,uint32(q+252))= -1
bb= -1
*_i64(a,uint32(q+244))=bb
*_i64(a,uint32(q+236))=bb
if y!=0{goto r
}
ag=b+1584
E= *(*int32)(unsafe.Add(a,_consts[70]))
if ag==0{goto s
}
bk=Fn37997(m,E)
a=m.M
if 4096<uint32(bk+1){goto t
}
bl=Fn37991(m,ag,E)
a=m.M
ai=bl
u:F=ai
h:if F!=0{goto v
}
bZ= *(*int32)(unsafe.Add(a,_consts[23]))
af=bZ
i:m.G0=b+6208
return af
r: *_i32(a,uint32(q+264))= -1
*_i64(a,uint32(q+256))= -1
y=y+32
goto q
s:ah=Fn37993(m,E)
a=m.M
if ah!=0{ai=ah
goto u
}
*(*int32)(unsafe.Add(a,_consts[23]))=48
F=0
goto h
t: *(*int32)(unsafe.Add(a,_consts[23]))=68
F=0
goto h
v:z=0
if l3==z{j=z
goto j
}
bm= *_i32(a,uint32(l3))
if bm<=0{j=z
goto j
}
G=0
aj=0
d=z
w:bn= *_i32(a,uint32(l3)+8)
h=bn+G
bo= *_i32(a,uint32(h))
switch bo{case 0:goto x
case 1:goto y
case 2:goto z
case 3:goto A
default:i=d
}
b:au=aj+1
bB= *_i32(a,uint32(l3))
if au<bB{G=G+24
aj=au
d=i
goto w
}
j=i
j:av=0
K=av
L=b+5936
A=av
B:k= *_i32(a,uint32(L))
if 0<=k{goto C
}
P=A
D:aP=K+1
if aP!=64{K=aP
L=L+4
A=P
goto B
}
D=0
if l4==D{p=D
goto k
}
aQ= *_i32(a,uint32(l4))
if aQ==0{p=D
goto k
}
aR=D
aS=aQ
Q=l4+4
E:bM=Fn37997(m,aS)
a=m.M
aT=bM+aR+1
aU= *_i32(a,uint32(Q))
if aU!=0{aR=aT
aS=aU
Q=Q+4
goto E
}
p=aT
k:aV=1
if uint32(p)<=uint32(aV){goto F
}
aW=p
G:n=Fn38022(m,aW)
a=m.M
if n!=0{goto H
}
R=0
I:if l4==0{W=R
goto l
}
if n==0{W=R
goto l
}
aX= *_i32(a,uint32(l4))
if aX!=0{goto J
}
K:W=p
l:X=0
bO= *(*int32)(unsafe.Add(a,_consts[97]))
if l5!=0{goto L
}
o=bO
M:if o==0{u=X
goto m
}
aZ= *_i32(a,uint32(o))
if aZ==0{u=X
goto m
}
a0=X
a1=aZ
Y=o+4
N:bP=Fn37997(m,a1)
a=m.M
a2=bP+a0+1
a3= *_i32(a,uint32(Y))
if a3!=0{a0=a2
a1=a3
Y=Y+4
goto N
}
u=a2
m:a4=1
if uint32(u)<=uint32(a4){goto O
}
a5=u
P:v=Fn38022(m,a5)
a=m.M
if v!=0{goto Q
}
R:Fn38023(m,n)
a=m.M
Fn38023(m,v)
a=m.M
f=48
g=j
a:if g<=0{af=f
goto i
}
ae=b+5680
a9=g
S:bX= *_i32(a,uint32(ae))
bY=Fn14042(m,bX)
a=m.M
ba=a9-1
if ba!=0{ae=ae+4
a9=ba
goto S
}
af=f
goto i
T:as=b+1584
at=Fn37997(m,as)
a=m.M
*_i32(a,uint32(b)+32)=J
bz=Fn37958(m,at+as,4096-at,8609774,b+32)
a=m.M
bA=m.ExcPending
if bA!=0{goto e
}
i=d
goto b
U:by= *(*int32)(unsafe.Add(a,_consts[23]))
f=by
g=d
goto a
A:J= *_i32(a,uint32(h+12))
bv=int32(*_u8(a,uint32(J)))
if bv!=47{goto T
}
*_i32(a,uint32(b)+16)=J
bw=Fn37958(m,b+1584,4096,8635152,b+16)
a=m.M
bx=m.ExcPending
if bx!=0{goto e
}
i=d
goto b
z:ap=8
aq=h+4
bp= *_i32(a,uint32(aq))
if 63<bp{f=ap
g=d
goto a
}
if d==64{f=ap
g=d
goto a
}
bq= *_i32(a,uint32(h+16))
br= *_i32(a,uint32(h+12))
bs= *_i32(a,uint32(h+20))
*_i32(a,uint32(b))=bs
I=Fn14064(m,br,bq,b)
a=m.M
bt=m.ExcPending
if bt!=0{goto e
}
if I<0{goto U
}
ar=2
*_i32(a,uint32(b+5680+d<<(uint(ar)%32)))=I
bu= *_i32(a,uint32(aq))
*_i32(a,uint32(b+5936+bu<<(uint(ar)%32)))=I
i=d+1
goto b
y:al=8
am= *_i32(a,uint32(h+al))
if 63<am{f=al
g=d
goto a
}
H= *_i32(a,uint32(h+4))
if H<=63{goto V
}
W:ao=H
X: *_i32(a,uint32(b+5936+am<<2))=ao
i=d
goto b
x:ak= *_i32(a,uint32(h+4))
if 63<ak{i=d
goto b
}
*_i32(a,uint32(b+5936+ak<<2))= -1
i=d
goto b
V:an= *_i32(a,uint32(b+5936+H<<2))
if 0<=an{ao=an
goto X
}
goto W
e:return 0
C:N=8
if k<0{goto Y
}
bC= *(*int32)(unsafe.Add(a,_consts[98]))
if bC<=k{goto Z
}
aw= *(*int32)(unsafe.Add(a,_consts[99]))
if aw==0{goto aa
}
ax=aw+k*20
ay= *_i32(a,uint32(ax))
if 0<=ay{O=ay
goto n
}
bD=int32(*_u8(a,uint32(ax)+8))
if bD!=1{O=k
goto n
}
*(*int32)(unsafe.Add(a,_consts[23]))=8
O= -1
n:c=O
f:if c<0{f=N
g=j
goto a
}
e=b+48+A*24
r=0
*_i32(a,uint32(e)+20)=r
bc=0
*_i64(a,uint32(e)+12)=bc
*_i64(a,uint32(e)+4)=bc
*_i32(a,uint32(e))=K
if c<r{B=r
goto g
}
bE= *(*int32)(unsafe.Add(a,_consts[100]))
if bE<=c{B=r
goto g
}
bF= *(*int32)(unsafe.Add(a,_consts[101]))
az=bF+c*12
bG=int32(*_u8(a,uint32(az)))
if bG!=1{B=r
goto g
}
bH=int32(*_u8(a,uint32(az)+2))
if bH!=0{goto ab
}
aA=1
ac:B=aA
g:if B!=0{goto ad
}
l=0
aB= *(*int32)(unsafe.Add(a,_consts[98]))
bI=base.B2i32(c<l)
if c<l{goto o
}
if aB<=c{goto o
}
aC= *(*int32)(unsafe.Add(a,_consts[99]))
if aC==0{goto ae
}
aD=aC+c*20
aE= *_i32(a,uint32(aD))
if 0<=aE{s=aE
goto d
}
bJ=int32(*_u8(a,uint32(aD)+8))
if bJ!=1{s=c
goto d
}
*(*int32)(unsafe.Add(a,_consts[23]))=8
C=0
af:if C!=0{goto ag
}
if 2<uint32(c){f=N
g=j
goto a
}
*_i32(a,uint32(e+4))=2
aN=c
aO=N
ah: *_i32(a,uint32(e+aO))=aN
ai:P=A+1
goto D
Y:c=k
goto f
Z:c=k
goto f
aa:c=k
goto f
ab:aA=2
goto ac
ad: *_i32(a,uint32(e)+8)=c
*_i32(a,uint32(e)+4)=1
goto ai
c:C=t
goto af
d:if aB<=s{t=l
goto c
}
aF= *(*int32)(unsafe.Add(a,_consts[99]))
if aF==0{t=l
goto c
}
aG=aF+s*20
aH= *_i32(a,uint32(aG)+12)
if aH==0{t=l
goto c
}
bK= *_i32(a,uint32(aG)+16)
*_i32(a,uint32(b)+uint32(_consts[102]))=bK
t=aH
goto c
o:if c<l{t=l
goto c
}
s=c
goto d
ae:s=c
goto d
ag: *_i32(a,uint32(e)+8)=c
aI=3
*_i32(a,uint32(e)+4)=aI
*_i32(a,uint32(e)+16)=C
aJ= *_i32(a,uint32(b)+uint32(_consts[102]))
aK=aJ&503316480
if aK==268435456{goto aj
}
aL=aI
ak:if aK==67108864{goto al
}
aM=aL
am: *_i32(a,uint32(e)+12)=aM|aJ<<2&4
bL=Fn37997(m,C)
a=m.M
aN=bL
aO=20
goto ah
aj:aL=2
goto ak
al:aM=1
goto am
F:aW=aV
goto G
H:R=p
goto I
J:S=aX
T=l4+4
U=n
an:bN=Fn37997(m,S)
a=m.M
V=bN+1
if V!=0{goto ao
}
ap:aY= *_i32(a,uint32(T))
if aY!=0{S=aY
T=T+4
U=U+V
goto an
}
goto K
ao:base.MemoryCopy(m,U,S,V)
goto ap
L:o=l5
goto M
aq: *_i32(a,uint32(b)+44)=0
bR=Fn37997(m,l1)
a=m.M
a8=b+1584
bS=Fn37997(m,a8)
a=m.M
b0= *(*int64)(unsafe.Add(a,_consts[103]))
w=28142888
x=1
bd=b0
ar:bT= *_i32(a,uint32(w-272))
if bT==1{goto as
}
be=0
at:bU= *_i32(a,uint32(w-136))
if bU==1{goto au
}
bf=0
av:bV= *_i32(a,uint32(w))
if bV==1{goto aw
}
bg=0
ax:bh=be|bd|bf|bg
bi=x+3
if bi!=64{w=w+408
x=bi
bd=bh
goto ar
}
ad=m.Gophper.Proc_spawn(m,l1,bR,l2,n,W,v,u,a8,bS,b+48,P,bh&-532993,b+44)
a=m.M
Fn38023(m,n)
a=m.M
Fn38023(m,v)
a=m.M
if l0==0{f=ad
g=j
goto a
}
if ad!=0{f=ad
g=j
goto a
}
bW= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l0))=bW
f=0
g=j
goto a
O:a5=a4
goto P
Q:if o==0{goto p
}
a6= *_i32(a,uint32(o))
if a6==0{goto p
}
Z=a6
aa=o+4
ab=v
ay:bQ=Fn37997(m,Z)
a=m.M
ac=bQ+1
if ac!=0{goto az
}
aA:a7= *_i32(a,uint32(aa))
if a7!=0{Z=a7
aa=aa+4
ab=ab+ac
goto ay
}
p:if n!=0{goto aq
}
goto R
az:base.MemoryCopy(m,ab,Z,ac)
goto aA
as:be=int64(1)<<(uint(x)%64)
goto at
au:bf=int64(2)<<(uint(x)%64)
goto av
aw:bg=int64(4)<<(uint(x)%64)
goto ax
}
func Fn14830(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var di,e,Y,u,d,bd,be,bf,g,dj,bg,bh,Z,aa,bi,dk int32
var dl,A,dm,v,bj,ab,ac,dn,bk,do,bl,bm,bn,ad,bo,bp int32
var ae,af,dp,bq,dq,br,bs,w,bt,bu,bv,bw,bx,by,bz,bA int32
var dr,bB,bC,bD,bE,ds,dt,f,bF,bG,ag,ah,du,bH,dv,bI int32
var bJ,dw,ai,bK,dx,bL,bM,B,bN,bO,bP,dy,dz,dA,bQ,aj int32
var dB,dC,dD,c,h,dE,dF,dG,x,ak,bR,bS,al,dH,dI,dJ int32
var dK,l,bT,bU,bV,am,an,C,bW,bX,D,E,bY,dL,bZ,dM int32
var b0,ao,F,b1,b2,ap,dN,b3,dO,b4,aq,ar,G,b5,b6,b7 int32
var b8,as,b9,dP,ca,H,dQ,y,dR,cb,b,cc,at,dS,cd,dT int32
var dU,ce,cf,au,cg,n,I,o,av,ch,aw,ax,p,ci,cj,ck int32
var cl,cm,ay,cn,J,az,dV,dW,co,aA,cp,cq,K,aB,L,aC int32
var aD,dX,dY,cr,dZ,d0,aE,aF,N,cs,aG,ct,cu,i,O,cv int32
var z,aH,aI,P,Q,j,R,cw,d1,cx,cy,d2,cz,d3,cA,aJ int32
var cB,d4,d5,aK,d6,cC,cD,cE,d7,aL,cF,aM,d8,aN,d9,cG int32
var cH,aO,cI,S,aP,ea,eb,cJ,aQ,T,q,cK,cL,cM,aR,cN int32
var cO,aS,cP,aT,ec,ed,cQ,aU,cR,r,U,s,cS,aV,aW,ee int32
var ef,cT,aX,cU,cV,V,aY,aZ,W,a0,eg,eh,ei,ej,a1,a2 int32
var X,cW,a3,cX,cY,cZ,c0,c1,a4,a5,c2,c3,ek,c4,a6,c5 int32
var a7,el,c6,c7,a8,c8,a9,em,c9,da,ba,db,bb,dc,dd,de int32
var df,bc,dg,t,dh,k int32
_=dr
di=m.G0
e=di-32
m.G0=e
Y= *_i32(a,uint32(l4)+4)
u= *_i32(a,uint32(l4))
d=(Y-u)>>3
bd= *_i32(a,uint32(l4)+20)
be= *_i32(a,uint32(l4)+16)
bf= *_i32(a,uint32(l4)+24)
g= *_i32(a,uint32(l7)+28)
if u==Y{goto n
}
dj=base.I32_div_u_s(l3,d)
bg=base.B2i32(19<uint32(dj))
o:bh=212
Z=l9-bh
aa=l8+bh
bi=0
dk= *_i32(a,uint32(l7)+64)
switch dk-1{case 0:A=bi
goto c
case 1:goto p
default:}
if g!=1{A=bi
goto c
}
dl= *_i32(a,uint32(l7)+24)
A=base.B2i32(dl!=0)
c:dm=m.G0
v=dm-16
m.G0=v
base.MemoryCopy(m,l6,l5,int32(1032))
if A!=0{goto q
}
bl=3
bm=9-g
if bl<=bm{goto r
}
bn=bm
s:ad= *_i32(a,uint32(l5)+1028)
if ad==2{goto t
}
bo=int32(8)<<(uint(bn)%32)
u:if uint32(l3)<uint32(bo){goto v
}
br= -70
if 1023<uint32(l3){goto w
}
bs=3
x:w=base.B2i32(16383<uint32(l3))+bs
if uint32(l1)<=uint32(w){c=br
goto a
}
*_i32(a,uint32(v)+12)=ad
bt=l0+w
bu=l1-w
bv=255
bw=11
bx=v+12
by=4
if uint32(g)<uint32(by){goto y
}
bz=0
z:if uint32(l3)<1025{goto A
}
bA=0
B:dr=base.B2i32(7<uint32(g))
if 7<uint32(g){goto C
}
bB=0
D:if bg!=0{goto E
}
bC=0
F:bD=bA|bB|bC
bE=(base.B2i32(ad!=2)|base.B2i32(1023<uint32(l3)))&base.B2i32(255<uint32(l3))
if bE!=0{goto G
}
dt=Fn14805(m,bt,bu,l2,l3,bv,bw,0,aa,Z,l6,bx,bD)
a=m.M
f=dt
H:if uint32(f-1)<=4294967175{goto I
}
J:base.MemoryCopy(m,l6,l5,int32(1032))
if 31<uint32(l3){goto K
}
bG=1
L:ag=base.B2i32(4095<uint32(l3))+bG
ah=ag+l3
if uint32(l1)<uint32(ah){c=br
goto a
}
switch ag-2{case 0:goto M
case 1:goto N
default:}
du=l3<<3
*_u8(a,uint32(l0))=uint8(du)
d:if l3==0{goto O
}
base.MemoryCopy(m,l0+ag,l2,l3)
c=ah
a:m.G0=v+16
if 4294967176<uint32(c){goto P
}
if l1-c<4{k= -70
goto b
}
h=l0+c
if uint32(d)<=127{goto Q
}
if uint32(d)<=32511{goto R
}
dF=255
*_u8(a,uint32(h))=uint8(dF)
dG=d-32512
*_u16(a,uint32(h)+1)=uint16(dG)
x=h+3
e:ak=l6+1032
if u==Y{goto S
}
bR=x+1
bS=l0+l1
Fn14817(m,e+8,l4,d,l5+1032,ak,bR,bS,g,l8,aa,Z)
a=m.M
al= *_i32(a,uint32(e)+20)
if 4294967176<uint32(al){k=al
goto b
}
dH= *_i32(a,uint32(e)+12)
dI= *_i32(a,uint32(e)+8)
dJ= *_i32(a,uint32(e)+16)
dK=dH<<4+dI<<6+dJ<<2
*_u8(a,uint32(x))=uint8(dK)
l=bR+al
bT= *_i32(a,uint32(e)+24)
bU=bS-l
bV= *_i32(a,uint32(e)+28)
if uint32(bU)<5{t= -70
goto f
}
am=l6+1808
an=1
C=int32(*_u16(a,uint32(l6+1804)))
if C!=0{goto T
}
bW=an
U:bX=am+bW<<2
D=1
E=d-D
bY=bd+E
dL=int32(*_u8(a,uint32(bY)))
bZ=bX+dL<<3
dM= *_i32(a,uint32(bZ))
b0= *_i32(a,uint32(bZ)+4)
ao=l6+1036
F=int32(*_u16(a,uint32(ak)))
if F!=0{goto V
}
b1=D
W:b2=ao+b1<<2
ap=bf+E
dN=int32(*_u8(a,uint32(ap)))
b3=b2+dN<<3
dO= *_i32(a,uint32(b3))
b4= *_i32(a,uint32(b3)+4)
aq=l6+3260
ar=1
G=int32(*_u16(a,uint32(l6+3256)))
if G!=0{goto X
}
b5=ar
Y:b6=2
b7=aq+b5<<(uint(b6)%32)
b8=int32(*_u8(a,uint32(be+E)))
as=3
b9=b7+b8<<(uint(as)%32)
dP= *_i32(a,uint32(b9))
ca= *_i32(a,uint32(b9)+4)
H=int32(*_u8(a,uint32(b8)+uint32(_consts[104])))
dQ= *_i32(a,uint32(H<<(uint(b6)%32))+uint32(_consts[105]))
y=u+E<<(uint(as)%32)
dR=int32(*_u16(a,uint32(y)+4))
cb=dQ&dR
*_i32(a,uint32(l))=cb
b=l+bU-4
cc=l+int32(uint32(H)>>(uint(as)%32))
if uint32(b)<uint32(cc){goto Z
}
at=cc
aa:dS=int32(*_u8(a,uint32(bY)))
cd=int32(*_u8(a,uint32(dS)+uint32(_consts[106])))
dT= *_i32(a,uint32(cd<<2)+uint32(_consts[105]))
dU=int32(*_u16(a,uint32(y)+6))
ce=H&7
cf=int32(int64(dT&dU<<(uint(ce)%32))|int64(int32(uint32(cb)>>(uint(H&248)%32))))
*_i32(a,uint32(at))=cf
au=cd+ce
cg=at+int32(uint32(au)>>3)
if uint32(b)<uint32(cg){goto ab
}
n=cg
ac:I=int32(uint32(cf)>>(uint(au&504)%32))
o=au&7
av=32768
ch=ca+av
aw= -65536
ax=16
p=1
ci=int32(*_u16(a,uint32(aq+(ch&aw-ca)>>(uint(int32(uint32(ch)>>(uint(ax)%32)))%32)<<(uint(p)%32)+dP<<(uint(p)%32))))
cj=b4+av
ck=int32(*_u16(a,uint32(ao+(cj&aw-b4)>>(uint(int32(uint32(cj)>>(uint(ax)%32)))%32)<<(uint(p)%32)+dO<<(uint(p)%32))))
cl=b0+av
cm=int32(*_u16(a,uint32(am+(cl&aw-b0)>>(uint(int32(uint32(cl)>>(uint(ax)%32)))%32)<<(uint(p)%32)+dM<<(uint(p)%32))))
if bV!=0{goto ad
}
cr=int32(*_u8(a,uint32(ap)))
dZ= *_i32(a,uint32(cr<<2)+uint32(_consts[105]))
d0= *_i32(a,uint32(y))
aE=int32(int64(dZ&d0<<(uint(o)%32))|int64(I))
aF=n
N=o+cr
ae: *_i32(a,uint32(aF))=aE
cs=aF+int32(uint32(N)>>3)
if uint32(b)<uint32(cs){goto af
}
aG=cs
ag:ct=N&7
cu=int32(uint32(aE)>>(uint(N&504)%32))
if 2<=uint32(d){goto ah
}
c0=ci
c1=cu
a4=aG
a5=ct
c2=cm
c3=ck
ai:ek= *_i32(a,uint32(C<<2)+uint32(_consts[105]))
c4=int32(int64(ek&c2<<(uint(a5)%32))|int64(c1))
*_i32(a,uint32(a4))=c4
a6=a5+C
c5=a4+int32(uint32(a6)>>3)
if uint32(b)<uint32(c5){goto aj
}
a7=c5
ak:el= *_i32(a,uint32(F<<2)+uint32(_consts[105]))
c6=a6&7
c7=int32(int64(int32(uint32(c4)>>(uint(a6&131064)%32)))|int64(el&c3<<(uint(c6)%32)))
*_i32(a,uint32(a7))=c7
a8=c6+F
c8=a7+int32(uint32(a8)>>3)
if uint32(b)<uint32(c8){goto al
}
a9=c8
am:em= *_i32(a,uint32(G<<2)+uint32(_consts[105]))
c9=a8&7
da=int32(int64(em&c0<<(uint(c9)%32))|int64(int32(uint32(c7)>>(uint(a8&131064)%32))))
*_i32(a,uint32(a9))=da
ba=c9+G
db=a9+int32(uint32(ba)>>3)
if uint32(b)<uint32(db){goto an
}
bb=db
ao:dc=1
dd=ba&7
*_i32(a,uint32(bb))=int32(int64(int32(uint32(da)>>(uint(ba&131064)%32)))|int64(dc<<(uint(dd)%32)))
de=dd+dc
df=bb+int32(uint32(de)>>3)
if uint32(b)<uint32(df){goto ap
}
bc=df
aq:if uint32(bc)<uint32(b){goto ar
}
as:t= -70
f:if 4294967176<uint32(t){goto at
}
if uint32(t+bT)<4{goto au
}
dh=0
av:if dh!=0{k=0
goto b
}
k=l+t-l0
b:m.G0=e+32
return k
n:bg=1
goto o
p:A=1
goto c
q:if 31<uint32(l3){goto aw
}
bj=1
ax:ab=base.B2i32(4095<uint32(l3))+bj
ac=ab+l3
if uint32(l1)<uint32(ac){goto ay
}
switch ab-2{case 0:goto az
case 1:goto aA
default:}
dn=l3<<3
*_u8(a,uint32(l0))=uint8(dn)
g:if l3==0{c=ac
goto a
}
base.MemoryCopy(m,l0+ab,l2,l3)
c=ac
goto a
aw:bj=2
goto ax
ay:c= -70
goto a
aA: *_i32(a,uint32(l0))=l3<<4|12
goto g
az:bk=4
do=l3<<(uint(bk)%32)|bk
*_u16(a,uint32(l0))=uint16(do)
goto g
r:bn=bl
goto s
t:bo=6
goto u
v:if 31<uint32(l3){goto aB
}
bp=1
aC:ae=base.B2i32(4095<uint32(l3))+bp
af=ae+l3
if uint32(l1)<uint32(af){goto aD
}
switch ae-2{case 0:goto aE
case 1:goto aF
default:}
dp=l3<<3
*_u8(a,uint32(l0))=uint8(dp)
h:if l3==0{c=af
goto a
}
base.MemoryCopy(m,l0+ae,l2,l3)
c=af
goto a
aB:bp=2
goto aC
aD:c= -70
goto a
aF: *_i32(a,uint32(l0))=l3<<4|12
goto h
aE:bq=4
dq=l3<<(uint(bq)%32)|bq
*_u16(a,uint32(l0))=uint16(dq)
goto h
w:bs=4
goto x
aG:bI= *_i32(a,uint32(v)+12)
if f!=1{goto i
}
if 7<uint32(l3){goto aH
}
bJ=1
dw=int32(*_u8(a,uint32(l2)))
ai=l2+bJ
bK=l3-bJ
aI:dx=int32(*_u8(a,uint32(ai)))
if dx!=dw{goto i
}
bL=1
bM=bK-bL
if bM!=0{ai=ai+bL
bK=bM
goto aI
}
aH:base.MemoryCopy(m,l6,l5,int32(1032))
if 31<uint32(l3){goto aJ
}
bQ=1
aK:aj=base.B2i32(4095<uint32(l3))+bQ
switch aj-2{case 0:goto aL
case 1:goto aM
default:}
dB=l3<<3|1
*_u8(a,uint32(l0))=uint8(dB)
j:dD=int32(*_u8(a,uint32(l2)))
*_u8(a,uint32(l0+aj))=uint8(dD)
c=aj+1
goto a
y:bz=by
goto z
A:bA=bz
goto B
C:bB=2
goto D
E:bC=8
goto F
G:ds=Fn14805(m,bt,bu,l2,l3,bv,bw,1,aa,Z,l6,bx,bD)
a=m.M
f=ds
goto H
I:if 7<uint32(g){goto aN
}
bF=7
aO:if uint32(f)<uint32(l3-int32(uint32(l3)>>(uint(bF-1)%32))-2){goto aG
}
goto J
aN:bF=g
goto aO
K:bG=2
goto L
N: *_i32(a,uint32(l0))=l3<<4|12
goto d
M:bH=4
dv=l3<<(uint(bH)%32)|bH
*_u16(a,uint32(l0))=uint16(dv)
goto d
O:c=ah
goto a
i:if bI==0{goto aP
}
aQ:if bI!=0{goto aR
}
B=2
aS:switch w-4{case 0:goto aT
case 1:goto aU
default:}
bN=4
if bE!=0{goto aV
}
bO=0
aW:bP=l3<<(uint(bN)%32)|bO+f<<14
dy=int32(uint32(bP)>>16)
*_u8(a,uint32(l0)+2)=uint8(dy)
dz=bP|B
*_u16(a,uint32(l0))=uint16(dz)
k:c=f+w
goto a
aP: *_i32(a,uint32(l6)+1028)=1
goto aQ
aR:B=3
goto aS
aU:dA=int32(uint32(f)>>10)
*_u8(a,uint32(l0)+4)=uint8(dA)
*_i32(a,uint32(l0))=f<<22+l3<<4|B|12
goto k
aT: *_i32(a,uint32(l0))=f<<18+l3<<4|B|8
goto k
aV:bO=bN
goto aW
aM: *_i32(a,uint32(l0))=l3<<4|13
goto j
aL:dC=l3<<4|5
*_u16(a,uint32(l0))=uint16(dC)
goto j
aJ:bQ=2
goto aK
P:k=c
goto b
Q: *_u8(a,uint32(h))=uint8(d)
x=h+1
goto e
R: *_u8(a,uint32(h)+1)=uint8(d)
dE=int32(uint32(d)>>8)|128
*_u8(a,uint32(h))=uint8(dE)
x=h+2
goto e
S:base.MemoryCopy(m,ak,l5+1032,int32(3552))
k=x-l0
goto b
T:bW=an<<(uint(C-an)%32)
goto U
V:b1=D<<(uint(F-D)%32)
goto W
X:b5=ar<<(uint(G-ar)%32)
goto Y
Z:at=b
goto aa
ab:n=b
goto ac
ad:ay=24
cn=0
J=int32(*_u8(a,uint32(ap)))
if uint32(J)<uint32(ay){goto aX
}
if J==24{K=o
aB=n
L=ay
aC=cn
aD=I
goto l
}
az=J-24
dV= *_i32(a,uint32(az<<2)+uint32(_consts[105]))
dW= *_i32(a,uint32(y))
co=int32(int64(dV&dW<<(uint(o)%32))|int64(I))
*_i32(a,uint32(n))=co
aA=o+az
cp=n+int32(uint32(aA)>>3)
if uint32(b)<uint32(cp){goto aY
}
cq=cp
aZ:K=aA&7
aB=cq
L=ay
aC=az
aD=int32(uint32(co)>>(uint(aA&-8)%32))
l:dX= *_i32(a,uint32(L<<2)+uint32(_consts[105]))
dY= *_i32(a,uint32(y))
aE=int32(int64(dX&int32(uint32(dY)>>(uint(aC)%32))<<(uint(K)%32))|int64(aD))
aF=aB
N=K+L
goto ae
aX:K=o
aB=n
L=J
aC=cn
aD=I
goto l
aY:cq=b
goto aZ
af:aG=b
goto ag
ah:i=d<<3+u-16
O=ci
cv=cu
z=d-2
aH=aG
aI=ct
P=cm
Q=ck
a0:j=int32(*_u8(a,uint32(bf+z)))
R=3
cw=b2+j<<(uint(R)%32)
d1= *_i32(a,uint32(cw))
cx=int32(*_u8(a,uint32(bd+z)))
cy=bX+cx<<(uint(R)%32)
d2= *_i32(a,uint32(cy))
cz=int32(*_u8(a,uint32(z+be)))
d3= *_i32(a,uint32(cw)+4)
cA=16
aJ=int32(uint32(d3+Q)>>(uint(cA)%32))
cB=2
d4= *_i32(a,uint32(aJ<<(uint(cB)%32))+uint32(_consts[105]))
d5= *_i32(a,uint32(cy)+4)
aK=int32(uint32(d5+P)>>(uint(cA)%32))
d6= *_i32(a,uint32(aK<<(uint(cB)%32))+uint32(_consts[105]))
cC=aI+aJ
cD=int32(int64(int32(int64(d4&Q<<(uint(aI)%32))|int64(cv)))|int64(d6&P<<(uint(cC)%32)))
*_i32(a,uint32(aH))=cD
cE=b7+cz<<(uint(R)%32)
d7= *_i32(a,uint32(cE))
aL=cC+aK
cF=aH+int32(uint32(aL)>>(uint(R)%32))
if uint32(b)<uint32(cF){goto a1
}
aM=cF
a2:d8= *_i32(a,uint32(cE)+4)
aN=int32(uint32(d8+O)>>16)
d9= *_i32(a,uint32(aN<<2)+uint32(_consts[105]))
cG=aL&7
cH=int32(int64(d9&O<<(uint(cG)%32))|int64(int32(uint32(cD)>>(uint(aL&262136)%32))))
*_i32(a,uint32(aM))=cH
aO=aN+cG
cI=aM+int32(uint32(aO)>>3)
if uint32(b)<uint32(cI){goto a3
}
S=cI
a4:aP=int32(*_u8(a,uint32(cz)+uint32(_consts[104])))
ea= *_i32(a,uint32(aP<<2)+uint32(_consts[105]))
eb=int32(*_u16(a,uint32(i+4)))
cJ=aO&7
aQ=int32(int64(ea&eb<<(uint(cJ)%32))|int64(int32(uint32(cH)>>(uint(aO&131064)%32))))
T=aP+cJ
q=1
cK=int32(*_u16(a,uint32(am+int32(uint32(P)>>(uint(aK)%32))<<(uint(q)%32)+d2<<(uint(q)%32))))
cL=int32(*_u16(a,uint32(ao+int32(uint32(Q)>>(uint(aJ)%32))<<(uint(q)%32)+d1<<(uint(q)%32))))
cM=int32(*_u16(a,uint32(aq+int32(uint32(O)>>(uint(aN)%32))<<(uint(q)%32)+d7<<(uint(q)%32))))
aR=int32(*_u8(a,uint32(cx)+uint32(_consts[106])))
if uint32(aR+aP)<25{goto a5
}
*_i32(a,uint32(S))=aQ
cN=S+int32(uint32(T)>>3)
if uint32(b)<uint32(cN){goto a6
}
cO=cN
a7:aS=cO
cP=int32(uint32(aQ)>>(uint(T&504)%32))
aT=T&7
a8:ec= *_i32(a,uint32(aR<<2)+uint32(_consts[105]))
ed=int32(*_u16(a,uint32(i+6)))
cQ=int32(int64(ec&ed<<(uint(aT)%32))|int64(cP))
*_i32(a,uint32(aS))=cQ
aU=aR+aT
cR=aS+int32(uint32(aU)>>3)
if uint32(b)<uint32(cR){goto a9
}
r=cR
ba:U=int32(uint32(cQ)>>(uint(aU&1016)%32))
s=aU&7
if bV!=0{goto bb
}
ei= *_i32(a,uint32(j<<2)+uint32(_consts[105]))
ej= *_i32(a,uint32(i))
a1=r
a2=int32(int64(ei&ej<<(uint(s)%32))|int64(U))
X=s+j
bc: *_i32(a,uint32(a1))=a2
cW=a1+int32(uint32(X)>>3)
if uint32(b)<uint32(cW){goto bd
}
a3=cW
be:cX=X&7
cY=int32(uint32(a2)>>(uint(X&504)%32))
cZ=z-1
if uint32(cZ)<uint32(d){i=i-8
O=cM
cv=cY
z=cZ
aH=a3
aI=cX
P=cK
Q=cL
goto a0
}
c0=cM
c1=cY
a4=a3
a5=cX
c2=cK
c3=cL
goto ai
a1:aM=b
goto a2
a3:S=b
goto a4
a5:aS=S
cP=aQ
aT=T
goto a8
a6:cO=b
goto a7
a9:r=b
goto ba
bb:cS=0
if uint32(j)<24{goto bf
}
aV=24
if j==aV{V=s
aY=r
aZ=U
W=aV
a0=cS
goto m
}
aW=j-24
ee= *_i32(a,uint32(aW<<2)+uint32(_consts[105]))
ef= *_i32(a,uint32(i))
cT=int32(int64(ee&ef<<(uint(s)%32))|int64(U))
*_i32(a,uint32(r))=cT
aX=s+aW
cU=r+int32(uint32(aX)>>3)
if uint32(b)<uint32(cU){goto bg
}
cV=cU
bh:V=aX&7
aY=cV
aZ=int32(uint32(cT)>>(uint(aX&-8)%32))
W=aV
a0=aW
m:eg= *_i32(a,uint32(W<<2)+uint32(_consts[105]))
eh= *_i32(a,uint32(i))
a1=aY
a2=int32(int64(eg&int32(uint32(eh)>>(uint(a0)%32))<<(uint(V)%32))|int64(aZ))
X=V+W
goto bc
bf:V=s
aY=r
aZ=U
W=j
a0=cS
goto m
bg:cV=b
goto bh
bd:a3=b
goto be
aj:a7=b
goto ak
al:a9=b
goto am
an:bb=b
goto ao
ap:bc=b
goto aq
ar:dg=bc+base.B2i32(de&7!=0)-l
if dg!=0{t=dg
goto f
}
goto as
at:k=t
goto b
au:dh=bT
goto av
}
func Fn14869(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bg,p,c,b,bh,ab,C,ac,bi,ad,ae,af,D,q,r,bj int32
var s,i,t,ag,ah,ai,aj,ak,E,al,bk,am,an,F,ao,ap int32
var bl,bm,G,H,d,aq,ar,as,at,au,av,I,bn,u,aw,ax int32
var ay,v,J,K,bo,bp,j,az,aA,aB,aC,L,aD,bq,aE,aF int32
var N,aG,aH,aI,br,k,aJ,bs,aK,aL,w,O,P,aM,bt,aN int32
var x,aO,aP,bu,aQ,aR,aS,aT,l,Q,aU,aV,aW,y,R,n int32
var aX,aY,aZ,S,a0,a1,T,a2,U,e,V,W,a3,bv,bw,a4 int32
var a5,z,a6,X,a7,a8,a9,f,o,bx,by,ba,g,Y,bz,bA int32
var bb,h,A,bc,Z int32
var bd,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,be,aa,B int64
var bf int64
bg=m.G0
p=bg-256
m.G0=p
c= *_i32(a,uint32(l0)+4)
b=l1-c
bh= *_i32(a,uint32(l0)+184)
ab=int32(1)<<(uint(bh)%32)
C= *_i32(a,uint32(l0)+16)
if uint32(ab)<uint32(b-C){goto h
}
ac=C
i:bi= *_i32(a,uint32(l0)+24)
ad=6
ae= *_i32(a,uint32(l0)+196)
if uint32(ad)<=uint32(ae){goto j
}
af=ae
k:bd= *_i64(a,uint32(l0)+80)
D= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+92)
bj= *_i32(a,uint32(l0)+220)
if bj==0{goto l
}
*_i32(a,uint32(l0)+28)=b
bM= *_i64(a,uint32(l1))
k=base.I32_wrap_i64(int64(uint64(bM*-3523014627271114752^bd)>>(uint(base.I64_extend_i32_u(56-D))%64)))
m:if bi!=0{goto n
}
aJ=ac
o:bs= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bs+k
aK=k&255*16843009
aL=int32(uint32(k)>>2)&1073741760
w=q+aL
O=int32(*_u8(a,uint32(w)))
P=72
be=0
p:aM=P+w
bt= *_i32(a,uint32(aM-12))
aN=bt^aK
x= -2139062144
aO=16843009
aP=2113665
bu= *_i32(a,uint32(aM-16))
aQ=bu^aK
aa=base.I64_extend_i32_u(int32(uint32((aN|x-aO|aN)&x*aP)>>24)&240)|be<<8|base.I64_extend_i32_u(int32(uint32((aQ|x-aO|aQ)&x*aP)>>28))
aR=P-8
if 11<aR{P=aR
be=aa
goto p
}
aS=r+aL<<2
aT=0
if aa== -1{n=aT
goto a
}
l=aT
B=base.I64_rotr(aa^-1,base.I64_extend_i32_u(O))
Q=int32(1)<<(uint(af)%32)
q:aU=(base.I32_wrap_i64(base.I64_ctz(B))+O)&63
if aU!=0{goto r
}
y=l
R=Q
s:bf=(B-1)&B
if bf==0{n=y
goto a
}
if R!=0{l=y
B=bf
Q=R
goto q
}
n=y
a:aX=63
aY=(O-1)&aX
if aY!=0{goto t
}
aZ=aX
u:S=aZ+aY
*_u8(a,uint32(w))=uint8(S)
*_u8(a,uint32(S+w))=uint8(k)
a0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a0+1
*_i32(a,uint32(aS+S<<2))=a0
if n==0{goto v
}
a1=4
T=3
a2=l2-T
U=0
e=T
w:V= *_i32(a,uint32(p+U<<2))
W=c+V
a3=3
bv= *_i32(a,uint32(W+e-a3))
bw= *_i32(a,uint32(l1+e-a3))
if bv!=bw{A=e
goto b
}
if uint32(a2)<=uint32(l1){goto x
}
a4= *_i32(a,uint32(W))
a5= *_i32(a,uint32(l1))
if a4==a5{goto y
}
h=int32(uint32(base.I32_ctz(a4^a5))>>3)
c:if uint32(h)<=uint32(e){A=e
goto b
}
*_i32(a,uint32(l3))=b+T-V
if l1+h==l2{Z=h
goto d
}
A=h
b:bc=U+1
if bc!=n{U=bc
e=A
goto w
}
Z=A
d:m.G0=p+256
return Z
h:ac=b-ab
goto i
j:af=ad
goto k
l:s=l0+44
i= *_i32(a,uint32(l0)+28)
if uint32(b-i)<385{goto z
}
if uint32(i)<=4294967199{goto A
}
G=q
H=r
B:d=b-32
aq=8
ar=1
as=l1+ar
at=d+c
au=as-at+ar
if uint32(aq)<=uint32(au){goto C
}
av=au
D:if uint32(at)<=uint32(as){goto E
}
I=0
F:if uint32(d+I)<=uint32(d){v=d
J=G
K=H
goto e
}
bn= *_i32(a,uint32(l0)+36)
bE= *_i64(a,uint32(l0)+80)
u=d
aw=I
G:bF= *_i64(a,uint32(u+c))
bG=int64(uint64(bF*-3523014627271114752^bE)>>(uint(base.I64_extend_i32_u(56-bn))%64))
*_u32(a,uint32(s+u&7<<2))=uint32(bG)
ax=1
ay=aw-ax
if ay!=0{u=u+ax
aw=ay
goto G
}
v=d
J=G
K=H
e:if uint32(v)<uint32(b){goto H
}
I: *_i32(a,uint32(l0)+28)=b
aI=s+b&7<<2
br= *_i32(a,uint32(aI))
bK= *_i64(a,uint32(b+c)+8)
bL=int64(uint64(bK*-3523014627271114752^bd)>>(uint(base.I64_extend_i32_u(56-D))%64))
*_u32(a,uint32(aI))=uint32(bL)
k=br
goto m
z:v=i
J=q
K=r
goto e
A:t=0
J:ag=i+t
ah=2
ai=s+ag&7<<(uint(ah)%32)
aj= *_i32(a,uint32(ai))
bB= *_i64(a,uint32(l0)+80)
bC= *_i64(a,uint32(t+(i+c+8)))
bD=int64(uint64(bB^bC*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-D))%64))
*_u32(a,uint32(ai))=uint32(bD)
ak=int32(uint32(aj)>>(uint(ah)%32))&1073741760
E=q+ak
al=63
bk=int32(*_u8(a,uint32(E)))
am=(bk-1)&al
if am!=0{goto K
}
an=al
L:F=an+am
*_u8(a,uint32(E))=uint8(F)
*_u8(a,uint32(E+F))=uint8(aj)
ao=2
*_i32(a,uint32(r+ak<<(uint(ao)%32)+F<<(uint(ao)%32)))=ag
ap=t+1
if ap!=96{t=ap
goto J
}
bl= *_i32(a,uint32(l0)+92)
bm= *_i32(a,uint32(l0)+40)
G=bm
H=bl
goto B
K:an=0
goto L
C:av=aq
goto D
E:I=av
goto F
H:bo= *_i32(a,uint32(l0)+4)
bp= *_i32(a,uint32(l0)+36)
j=v
M:az=2
aA=s+j&7<<(uint(az)%32)
aB= *_i32(a,uint32(aA))
bH= *_i64(a,uint32(l0)+80)
bI= *_i64(a,uint32(j+(bo+8)))
bJ=int64(uint64(bH^bI*-3523014627271114752)>>(uint(base.I64_extend_i32_u(56-bp))%64))
*_u32(a,uint32(aA))=uint32(bJ)
aC=int32(uint32(aB)>>(uint(az)%32))&1073741760
L=J+aC
aD=63
bq=int32(*_u8(a,uint32(L)))
aE=(bq-1)&aD
if aE!=0{goto N
}
aF=aD
O:N=aF+aE
*_u8(a,uint32(L))=uint8(N)
*_u8(a,uint32(L+N))=uint8(aB)
aG=2
*_i32(a,uint32(K+aC<<(uint(aG)%32)+N<<(uint(aG)%32)))=j
aH=j+1
if uint32(aH)<uint32(b){j=aH
goto M
}
goto I
N:aF=0
goto O
n:aJ=C
goto o
r:aV= *_i32(a,uint32(aS+aU<<2))
if uint32(aV)<uint32(aJ){n=l
goto a
}
*_i32(a,uint32(p+l<<2))=aV
aW=1
y=l+aW
R=Q-aW
goto s
t:aZ=0
goto u
v:Z=3
goto d
f:if uint32(l2-1)<=uint32(f){g=f
Y=o
goto g
}
bx=int32(*_u16(a,uint32(o)))
by=int32(*_u16(a,uint32(f)))
if bx!=by{g=f
Y=o
goto g
}
ba=2
g=f+ba
Y=o+ba
g:if uint32(g)<uint32(l2){goto P
}
bb=g
Q:h=bb-l1
goto c
x:f=l1
o=W
goto f
y:z=0
R:a6=V+(c+a1)+z
X=z+(l1+a1)
if uint32(a2)<=uint32(X){f=X
o=a6
goto f
}
a7=z+4
a8= *_i32(a,uint32(a6))
a9= *_i32(a,uint32(X))
if a8==a9{z=a7
goto R
}
h=int32(uint32(base.I32_ctz(a9^a8))>>3)+a7
goto c
P:bz=int32(*_u8(a,uint32(Y)))
bA=int32(*_u8(a,uint32(g)))
bb=g+base.B2i32(bz==bA)
goto Q
}
func Fn14872(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bg,p,c,b,bh,ab,C,ac,bi,ad,ae,af,D,q,r,bj int32
var s,i,t,ag,ah,ai,aj,ak,E,al,bk,am,an,F,ao,ap int32
var bl,bm,G,H,d,aq,ar,as,at,au,av,I,bn,u,aw,ax int32
var ay,v,J,K,bo,bp,j,az,aA,aB,aC,L,aD,bq,aE,aF int32
var N,aG,aH,aI,br,k,aJ,bs,aK,aL,w,O,P,aM,bt,aN int32
var x,aO,aP,bu,aQ,aR,aS,aT,l,Q,aU,aV,aW,y,R,n int32
var aX,aY,aZ,S,a0,a1,T,a2,U,e,V,W,a3,bv,bw,a4 int32
var a5,z,a6,X,a7,a8,a9,f,o,bx,by,ba,g,Y,bz,bA int32
var bb,h,A,bc,Z int32
var bd,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,be,aa,B int64
var bf int64
bg=m.G0
p=bg-256
m.G0=p
c= *_i32(a,uint32(l0)+4)
b=l1-c
bh= *_i32(a,uint32(l0)+184)
ab=int32(1)<<(uint(bh)%32)
C= *_i32(a,uint32(l0)+16)
if uint32(ab)<uint32(b-C){goto h
}
ac=C
i:bi= *_i32(a,uint32(l0)+24)
ad=6
ae= *_i32(a,uint32(l0)+196)
if uint32(ad)<=uint32(ae){goto j
}
af=ae
k:bd= *_i64(a,uint32(l0)+80)
D= *_i32(a,uint32(l0)+36)
q= *_i32(a,uint32(l0)+40)
r= *_i32(a,uint32(l0)+92)
bj= *_i32(a,uint32(l0)+220)
if bj==0{goto l
}
*_i32(a,uint32(l0)+28)=b
bM= *_i64(a,uint32(l1))
k=base.I32_wrap_i64(int64(uint64(bM*-3523014627193847808^bd)>>(uint(base.I64_extend_i32_u(56-D))%64)))
m:if bi!=0{goto n
}
aJ=ac
o:bs= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(l0)+88)=bs+k
aK=k&255*16843009
aL=int32(uint32(k)>>2)&1073741760
w=q+aL
O=int32(*_u8(a,uint32(w)))
P=72
be=0
p:aM=P+w
bt= *_i32(a,uint32(aM-12))
aN=bt^aK
x= -2139062144
aO=16843009
aP=2113665
bu= *_i32(a,uint32(aM-16))
aQ=bu^aK
aa=base.I64_extend_i32_u(int32(uint32((aN|x-aO|aN)&x*aP)>>24)&240)|be<<8|base.I64_extend_i32_u(int32(uint32((aQ|x-aO|aQ)&x*aP)>>28))
aR=P-8
if 11<aR{P=aR
be=aa
goto p
}
aS=r+aL<<2
aT=0
if aa== -1{n=aT
goto a
}
l=aT
B=base.I64_rotr(aa^-1,base.I64_extend_i32_u(O))
Q=int32(1)<<(uint(af)%32)
q:aU=(base.I32_wrap_i64(base.I64_ctz(B))+O)&63
if aU!=0{goto r
}
y=l
R=Q
s:bf=(B-1)&B
if bf==0{n=y
goto a
}
if R!=0{l=y
B=bf
Q=R
goto q
}
n=y
a:aX=63
aY=(O-1)&aX
if aY!=0{goto t
}
aZ=aX
u:S=aZ+aY
*_u8(a,uint32(w))=uint8(S)
*_u8(a,uint32(S+w))=uint8(k)
a0= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a0+1
*_i32(a,uint32(aS+S<<2))=a0
if n==0{goto v
}
a1=4
T=3
a2=l2-T
U=0
e=T
w:V= *_i32(a,uint32(p+U<<2))
W=c+V
a3=3
bv= *_i32(a,uint32(W+e-a3))
bw= *_i32(a,uint32(l1+e-a3))
if bv!=bw{A=e
goto b
}
if uint32(a2)<=uint32(l1){goto x
}
a4= *_i32(a,uint32(W))
a5= *_i32(a,uint32(l1))
if a4==a5{goto y
}
h=int32(uint32(base.I32_ctz(a4^a5))>>3)
c:if uint32(h)<=uint32(e){A=e
goto b
}
*_i32(a,uint32(l3))=b+T-V
if l1+h==l2{Z=h
goto d
}
A=h
b:bc=U+1
if bc!=n{U=bc
e=A
goto w
}
Z=A
d:m.G0=p+256
return Z
h:ac=b-ab
goto i
j:af=ad
goto k
l:s=l0+44
i= *_i32(a,uint32(l0)+28)
if uint32(b-i)<385{goto z
}
if uint32(i)<=4294967199{goto A
}
G=q
H=r
B:d=b-32
aq=8
ar=1
as=l1+ar
at=d+c
au=as-at+ar
if uint32(aq)<=uint32(au){goto C
}
av=au
D:if uint32(at)<=uint32(as){goto E
}
I=0
F:if uint32(d+I)<=uint32(d){v=d
J=G
K=H
goto e
}
bn= *_i32(a,uint32(l0)+36)
bE= *_i64(a,uint32(l0)+80)
u=d
aw=I
G:bF= *_i64(a,uint32(u+c))
bG=int64(uint64(bF*-3523014627193847808^bE)>>(uint(base.I64_extend_i32_u(56-bn))%64))
*_u32(a,uint32(s+u&7<<2))=uint32(bG)
ax=1
ay=aw-ax
if ay!=0{u=u+ax
aw=ay
goto G
}
v=d
J=G
K=H
e:if uint32(v)<uint32(b){goto H
}
I: *_i32(a,uint32(l0)+28)=b
aI=s+b&7<<2
br= *_i32(a,uint32(aI))
bK= *_i64(a,uint32(b+c)+8)
bL=int64(uint64(bK*-3523014627193847808^bd)>>(uint(base.I64_extend_i32_u(56-D))%64))
*_u32(a,uint32(aI))=uint32(bL)
k=br
goto m
z:v=i
J=q
K=r
goto e
A:t=0
J:ag=i+t
ah=2
ai=s+ag&7<<(uint(ah)%32)
aj= *_i32(a,uint32(ai))
bB= *_i64(a,uint32(l0)+80)
bC= *_i64(a,uint32(t+(i+c+8)))
bD=int64(uint64(bB^bC*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-D))%64))
*_u32(a,uint32(ai))=uint32(bD)
ak=int32(uint32(aj)>>(uint(ah)%32))&1073741760
E=q+ak
al=63
bk=int32(*_u8(a,uint32(E)))
am=(bk-1)&al
if am!=0{goto K
}
an=al
L:F=an+am
*_u8(a,uint32(E))=uint8(F)
*_u8(a,uint32(E+F))=uint8(aj)
ao=2
*_i32(a,uint32(r+ak<<(uint(ao)%32)+F<<(uint(ao)%32)))=ag
ap=t+1
if ap!=96{t=ap
goto J
}
bl= *_i32(a,uint32(l0)+92)
bm= *_i32(a,uint32(l0)+40)
G=bm
H=bl
goto B
K:an=0
goto L
C:av=aq
goto D
E:I=av
goto F
H:bo= *_i32(a,uint32(l0)+4)
bp= *_i32(a,uint32(l0)+36)
j=v
M:az=2
aA=s+j&7<<(uint(az)%32)
aB= *_i32(a,uint32(aA))
bH= *_i64(a,uint32(l0)+80)
bI= *_i64(a,uint32(j+(bo+8)))
bJ=int64(uint64(bH^bI*-3523014627193847808)>>(uint(base.I64_extend_i32_u(56-bp))%64))
*_u32(a,uint32(aA))=uint32(bJ)
aC=int32(uint32(aB)>>(uint(az)%32))&1073741760
L=J+aC
aD=63
bq=int32(*_u8(a,uint32(L)))
aE=(bq-1)&aD
if aE!=0{goto N
}
aF=aD
O:N=aF+aE
*_u8(a,uint32(L))=uint8(N)
*_u8(a,uint32(L+N))=uint8(aB)
aG=2
*_i32(a,uint32(K+aC<<(uint(aG)%32)+N<<(uint(aG)%32)))=j
aH=j+1
if uint32(aH)<uint32(b){j=aH
goto M
}
goto I
N:aF=0
goto O
n:aJ=C
goto o
r:aV= *_i32(a,uint32(aS+aU<<2))
if uint32(aV)<uint32(aJ){n=l
goto a
}
*_i32(a,uint32(p+l<<2))=aV
aW=1
y=l+aW
R=Q-aW
goto s
t:aZ=0
goto u
v:Z=3
goto d
f:if uint32(l2-1)<=uint32(f){g=f
Y=o
goto g
}
bx=int32(*_u16(a,uint32(o)))
by=int32(*_u16(a,uint32(f)))
if bx!=by{g=f
Y=o
goto g
}
ba=2
g=f+ba
Y=o+ba
g:if uint32(g)<uint32(l2){goto P
}
bb=g
Q:h=bb-l1
goto c
x:f=l1
o=W
goto f
y:z=0
R:a6=V+(c+a1)+z
X=z+(l1+a1)
if uint32(a2)<=uint32(X){f=X
o=a6
goto f
}
a7=z+4
a8= *_i32(a,uint32(a6))
a9= *_i32(a,uint32(X))
if a8==a9{z=a7
goto R
}
h=int32(uint32(base.I32_ctz(a9^a8))>>3)+a7
goto c
P:bz=int32(*_u8(a,uint32(Y)))
bA=int32(*_u8(a,uint32(g)))
bb=g+base.B2i32(bz==bA)
goto Q
}
func Fn14970(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var D,t,E,F,G,H,d,n,I,a5,J,K,L,N,O,u int32
var P,Q,R,S,f,o,T,U,a6,V,W,X,Y,k,Z,p int32
var v,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,e,g,ak,a7,al int32
var am,an,ao,ap,aq,ar,as,at,au,av,aw,ax,l,ay,w,x int32
var az,aA,aB,aC,aD,aE,aF,aG,aH,h,i,aI,a8,aJ,aK,aL int32
var aM,aN,aO,aP,aQ,aR,aS,aT,aU,y,z,aV,aW,aX,j,aY int32
var aZ,a0,A,c,B,C,a1 int32
var q,r,s,a2,a3,a4,b int64
_,_,_,_=a5,a6,a7,a8
D=(l4-l3)&31
switch D{case 0:if l1==l2{}else{l=l6<<24+l3<<16
ay=(l2-l1)&3
if ay==0{aG=l0
aH=l1
}else{w=l0
x=l1
az=ay
for{aA=int32(*_u8(a,uint32(x)))
if l6==1{aB=aA
}else{aB=aA<<8|l5
}
*_i32(a,uint32(w))=aB|l
aC=1
aD=x+aC
aE=w+4
aF=az-aC
if aF!=0{w=aE
x=aD
az=aF
continue
}
break
break
}
aG=aE
aH=aD
}
if 4294967292<uint32(l1-l2){}else{h=aG
i=aH
for{aI=int32(*_u8(a,uint32(i)))
a8=base.B2i32(l6==1)
if l6==1{aJ=aI
}else{aJ=aI<<8|l5
}
*_i32(a,uint32(h))=aJ|l
aK=int32(*_u8(a,uint32(i+1)))
if l6==1{aL=aK
}else{aL=aK<<8|l5
}
*_i32(a,uint32(h+4))=aL|l
aM=8
aN=int32(*_u8(a,uint32(i+2)))
if l6==1{aO=aN
}else{aO=aN<<(uint(aM)%32)|l5
}
*_i32(a,uint32(h+aM))=aO|l
aP=int32(*_u8(a,uint32(i+3)))
if l6==1{aQ=aP
}else{aQ=aP<<8|l5
}
*_i32(a,uint32(h+12))=aQ|l
aR=i+4
if aR!=l2{h=h+16
i=aR
continue
}
break
break
}
}
}
case 1:if l1==l2{}else{k=l6<<24+l3<<16
Z=(l2-l1)&3
if Z==0{ai=l0
aj=l1
}else{p=l0
v=l1
aa=Z
for{ab=int32(*_u8(a,uint32(v)))
if l6==1{ac=ab
}else{ac=ab<<8|l5
}
ad=ac|k
*_i32(a,uint32(p+4))=ad
*_i32(a,uint32(p))=ad
ae=1
af=v+ae
ag=p+8
ah=aa-ae
if ah!=0{p=ag
v=af
aa=ah
continue
}
break
break
}
ai=ag
aj=af
}
if 4294967292<uint32(l1-l2){}else{e=ai
g=aj
for{ak=int32(*_u8(a,uint32(g)))
a7=base.B2i32(l6==1)
if l6==1{al=ak
}else{al=ak<<8|l5
}
am=al|k
*_i32(a,uint32(e+4))=am
*_i32(a,uint32(e))=am
an=int32(*_u8(a,uint32(g+1)))
if l6==1{ao=an
}else{ao=an<<8|l5
}
ap=ao|k
*_i32(a,uint32(e+12))=ap
aq=8
*_i32(a,uint32(e+aq))=ap
ar=int32(*_u8(a,uint32(g+2)))
if l6==1{as=ar
}else{as=ar<<(uint(aq)%32)|l5
}
at=as|k
*_i32(a,uint32(e+20))=at
*_i32(a,uint32(e+16))=at
au=int32(*_u8(a,uint32(g+3)))
if l6==1{av=au
}else{av=au<<8|l5
}
aw=av|k
*_i32(a,uint32(e+28))=aw
*_i32(a,uint32(e+24))=aw
ax=g+4
if ax!=l2{e=e+32
g=ax
continue
}
break
break
}
}
}
case 2:if l1==l2{}else{u=l6<<24+l3<<16
if(l2-l1)&1!=0{P=int32(*_u8(a,uint32(l1)))
if l6==1{Q=P
}else{Q=P<<8|l5
}
a2=base.I64_extend_i32_u(Q|u)*4294967297
*_i64(a,uint32(l0)+8)=a2
*_i64(a,uint32(l0))=a2
R=l0+16
S=l1+1
}else{R=l0
S=l1
}
if l2-1==l1{}else{f=R
o=S
for{T=8
U=int32(*_u8(a,uint32(o)))
a6=base.B2i32(l6==1)
if l6==1{V=U
}else{V=U<<(uint(T)%32)|l5
}
a3=base.I64_extend_i32_u(V|u)*4294967297
*_i64(a,uint32(f+T))=a3
*_i64(a,uint32(f))=a3
W=int32(*_u8(a,uint32(o+1)))
if l6==1{X=W
}else{X=W<<8|l5
}
a4=base.I64_extend_i32_u(X|u)*4294967297
*_i64(a,uint32(f+24))=a4
*_i64(a,uint32(f+16))=a4
Y=o+2
if Y!=l2{f=f+32
o=Y
continue
}
break
break
}
}
}
case 3:if l1==l2{}else{t=l6<<24+l3<<16
if(l2-l1)&1!=0{E=int32(*_u8(a,uint32(l1)))
if l6==1{F=E
}else{F=E<<8|l5
}
q=base.I64_extend_i32_u(F|t)*4294967297
*_i64(a,uint32(l0)+24)=q
*_i64(a,uint32(l0)+16)=q
*_i64(a,uint32(l0)+8)=q
*_i64(a,uint32(l0))=q
G=l0+32
H=l1+1
}else{G=l0
H=l1
}
if l2-1==l1{}else{d=G
n=H
for{I=int32(*_u8(a,uint32(n)))
a5=base.B2i32(l6==1)
if l6==1{J=I
}else{J=I<<8|l5
}
r=base.I64_extend_i32_u(J|t)*4294967297
*_i64(a,uint32(d+24))=r
*_i64(a,uint32(d+16))=r
K=8
*_i64(a,uint32(d+K))=r
*_i64(a,uint32(d))=r
L=int32(*_u8(a,uint32(n+1)))
if l6==1{N=L
}else{N=L<<(uint(K)%32)|l5
}
s=base.I64_extend_i32_u(N|t)*4294967297
*_i64(a,uint32(d+56))=s
*_i64(a,uint32(d+48))=s
*_i64(a,uint32(d+40))=s
*_i64(a,uint32(d+32))=s
O=n+2
if O!=l2{d=d- -64
n=O
continue
}
break
break
}
}
}
default:if l1==l2{}else{aS=int32(4)<<(uint(D)%32)
aT=aS-32
aU=(int32(uint32(aT)>>5)+1)&3
y=l0
z=l1
aV=l0
for{aW=int32(*_u8(a,uint32(z)))
if l6==1{aX=aW
}else{aX=aW<<8|l5
}
b=base.I64_extend_i32_u(aX|(l6<<24+l3<<16))*4294967297
if aU!=0{j=y
aY=aU
for{*_i64(a,uint32(j))=b
*_i64(a,uint32(j+24))=b
*_i64(a,uint32(j+16))=b
*_i64(a,uint32(j+8))=b
aZ=j+32
a0=aY-1
if a0!=0{j=aZ
aY=a0
continue
}
break
break
}
A=aZ
}else{A=aV
}
if base.B2i32(uint32(aT)<96)==0{c=A
for{*_i64(a,uint32(c))=b
*_i64(a,uint32(c+120))=b
*_i64(a,uint32(c+112))=b
*_i64(a,uint32(c+104))=b
*_i64(a,uint32(c+96))=b
*_i64(a,uint32(c+88))=b
*_i64(a,uint32(c+80))=b
*_i64(a,uint32(c+72))=b
*_i64(a,uint32(c- -64))=b
*_i64(a,uint32(c+56))=b
*_i64(a,uint32(c+48))=b
*_i64(a,uint32(c+40))=b
*_i64(a,uint32(c+32))=b
*_i64(a,uint32(c+24))=b
*_i64(a,uint32(c+16))=b
*_i64(a,uint32(c+8))=b
B=c+128
if B!=int32(int64(y)+int64(aS)){c=B
continue
}
break
break
}
C=B
}else{C=A
}
a1=z+1
if a1!=l2{y=C
z=a1
aV=C
continue
}
break
break
}
}
}
return
}
func Fn16944(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var z,bc,b,q,bd,V,be,bf,W,bg,r,X,Y,Z,aa,bh int32
var bi,bj,A,bk,f,B,bl,bm,bn,bo,ab,bp,bq,br,bs,ac int32
var bt,bu,C,bv,ad,ae,af,ag,bw,bx,by,bz,bA,bB,ah,bC int32
var D,ai,bD,bE,aj,ak,al,am,bF,bG,E,bH,bI,bJ,bK,an int32
var bL,bM,bN,ao,bO,ap,aq,ar,bP,bQ,F,bR,G,bS,bT,as int32
var j,s,bU,bV,H,bW,at,bX,bY,I,bZ,e,k,b0,b1,t int32
var u,au,l,J,b2,av,b3,aw,b4,v,K,b5,ax,b6,b7,ay int32
var b8,b9,ca,cb,cc,cd,az,ce,aA,g,cf,aB,aC,n,i,aD int32
var aE,cg,aF,ch,aG,ci,L,N,cj,aH,aI,aJ,aK,O,P,aL int32
var ck,Q,aM,R,aN,aO,h,o,aP,aQ,aR,cl,cm,aS,aT,cn int32
var aU,co,aV,aW,cp,aX,cq,S,w,cr,aY,cs,aZ,a0,a1,a2 int32
var x,y,a3,ct,cu,T,a4,p,a5,a6,cv,cw,cx,cy,cz,cA int32
var cB,cC,cD,U,cE,cF,cG,cH,cI,cJ,cK,a7,cL,cM,a8,cN int32
var cO,a9,cP,ba,c,d,cQ,cR,cS,cT,cU int32
var cV,cW,bb,cX,cY int64
_=cR
z=0
bc=m.G0
b=bc-272
m.G0=b
*_i32(a,uint32(b)+268)=z
*_i32(a,uint32(b)+264)=z
q=Fn17984(m)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
V=0
*_i32(a,uint32(b)+92)=V
if q==V{goto m
}
r= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(l0)+1896)
Y= *_i32(a,uint32(X)+668)
if Y!=0{f=Y
goto h
}
Z= *_i32(a,uint32(X)+672)
if Z!=0{goto n
}
o:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9133899,456,8410452)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
A=0
Fn16899(m,l0,80,786691,A,A)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
c=0
d=A
b:cQ= *_i32(a,uint32(l0)+292)
cR=Fn17198(m,cQ)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
*_i32(a,uint32(l0)+292)=0
Fn17985(m,q)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
Fn18829(m,c,9133899,598)
a=m.M
cU=m.ExcPending
if cU==0{m.G0=b+272
return d
}
a:return 0
m:Fn17928(m)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn17929(m,9133899,450,8410452)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
W=0
Fn16899(m,l0,80,524294,W,W)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
c=0
d=z
goto b
h:B=0
bl=Fn16385(m,f,B,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if bl==0{goto p
}
bq= *_i32(a,uint32(l0)+12)
br= *_i32(a,uint32(bq)+116)
bs=int32(*_u8(a,uint32(br)+40))
if bs&2!=0{goto q
}
by=Fn16607(m,l0,f)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
if by!=0{goto i
}
Fn17928(m)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
Fn17929(m,9133899,479,8410452)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
ah=0
Fn16899(m,l0,80,333,ah,ah)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c=0
d=B
goto b
n:aa=Fn19828(m,Z)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if aa!=0{f=aa
goto h
}
goto o
p:Fn17928(m)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn17929(m,9133899,462,8410452)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
ab=0
Fn16899(m,l0,47,220,ab,ab)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
c=0
d=B
goto b
e:ba=0
c=ba
d=ba
goto b
i:D= *_i32(a,uint32(l0)+740)
ai=b+268
if D!=0{goto r
}
s:al=0
t:am=al
u:if am==0{goto v
}
bI= *_i32(a,uint32(l0)+12)
bJ= *_i32(a,uint32(bI)+116)
bK=int32(*_u8(a,uint32(bJ)+40))
if bK&2!=0{goto f
}
an= *_i32(a,uint32(l1)+8)
if an==64{goto w
}
ao=an
x:if ao!=128{goto f
}
bO= *_i32(a,uint32(f))
if bO!=980{goto f
}
j:ap= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=0
aq= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ap+aq
e=ap
k=aq
y:b0=Fn16943(m,l0,b+96,b+260,b+264)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if b0==0{goto e
}
t=b+32
*_i64(a,uint32(t)+12)= -4294967292
*_i32(a,uint32(t)+8)=l0+36
*_i32(a,uint32(t)+4)=1
*_i32(a,uint32(t))=8740806
u=b+52
au= *_i32(a,uint32(b)+268)
if au!=0{goto z
}
v=u
A:K=b+12
*_i32(a,uint32(K)+16)=0
bb=0
*_i64(a,uint32(K)+8)=bb
*_i64(a,uint32(K))=bb
b5= *_i32(a,uint32(b)+28)
*_i32(a,uint32(v)+16)=b5
cX= *_i64(a,uint32(b)+20)
*_i64(a,uint32(v)+8)=cX
cY= *_i64(a,uint32(b)+12)
*_i64(a,uint32(v))=cY
ax= *_i32(a,uint32(b)+268)
if ax!=0{goto B
}
ay=0
C:b8= *_i32(a,uint32(r))
b9= *_i32(a,uint32(r)+672)
ca=Fn18450(m,q,b+92,ay,b8,b9,f,b+32)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
if ca<=0{goto D
}
aA= *_i32(a,uint32(f))
if uint32(aA-979)<2{goto k
}
if aA==811{goto k
}
p=0
a5=k
E:a6= *_i32(a,uint32(l0)+740)
if a6==0{goto g
}
cv= *_i32(a,uint32(a6)+20)
if cv!=912{goto g
}
cw= *_i32(a,uint32(b)+92)
cx=Fn19386(m,cw,6)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if 0<cx{goto F
}
G:Fn17928(m)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
Fn17929(m,9133899,565,8410452)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
U=0
Fn16899(m,l0,80,524294,U,U)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
c=p
d=U
goto b
q:ac= *_i32(a,uint32(l1)+8)
if uint32(ac)<=1{goto H
}
ad= *_i32(a,uint32(l1))
ae=int32(*_u16(a,uint32(ad)))
af=2
*_i32(a,uint32(l1))=ad+af
*_i32(a,uint32(l1)+8)=ac-af
ag=8
bw=Fn16611(m,l0,(ae<<(uint(ag)%32)|int32(uint32(ae)>>(uint(ag)%32)))&65535,f)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if 0<bw{goto i
}
goto e
H:Fn17928(m)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn17929(m,9133899,470,8410452)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
C=0
Fn16899(m,l0,50,240,C,C)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
c=0
d=C
goto b
l:if ai==0{al=1
goto t
}
*_i32(a,uint32(ai))=ak
am=1
goto u
r:bD= *_i32(a,uint32(D)+12)
if bD==0{goto I
}
bE= *_i32(a,uint32(D)+16)
aj=Fn16391(m,r,bE)
a=m.M
if aj!=0{ak=aj
goto l
}
goto s
I:ak=0
goto l
v:Fn17928(m)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
Fn17929(m,9133899,484,8410452)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
E=0
Fn16899(m,l0,80,786691,E,E)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
c=0
d=E
goto b
f:ar= *_i32(a,uint32(l1)+8)
if uint32(ar)<=1{goto J
}
G= *_i32(a,uint32(l1))
bS=int32(*_u8(a,uint32(G)+1))
bT=int32(*_u8(a,uint32(G)))
as=2
j=ar-as
*_i32(a,uint32(l1)+8)=j
*_i32(a,uint32(l1))=G+as
s=bS|bT<<8
if uint32(j)<uint32(s){goto K
}
*_i32(a,uint32(l1)+8)=j-s
at= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=at+s
if s==j{e=j
k=at
goto y
}
Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9133899,517,8410452)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
I=0
Fn16899(m,l0,50,159,I,I)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
c=0
d=I
goto b
w:bL= *_i32(a,uint32(f))
if bL==811{goto j
}
bM= *_i32(a,uint32(f))
if bM==979{goto j
}
bN= *_i32(a,uint32(l1)+8)
ao=bN
goto x
J:Fn17928(m)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
Fn17929(m,9133899,508,8410452)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
F=0
Fn16899(m,l0,50,159,F,F)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
c=0
d=F
goto b
K:Fn17928(m)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
Fn17929(m,9133899,513,8410452)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
H=0
Fn16899(m,l0,50,159,H,H)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
c=0
d=H
goto b
z:l=b+12
J=Fn18080(m,au)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
av=0
if J==av{aw=av
goto L
}
b3=Fn37997(m,J)
a=m.M
aw=b3
L: *_i32(a,uint32(l)+16)= -1
*_i32(a,uint32(l)+12)=aw
*_i32(a,uint32(l)+8)=J
*_i32(a,uint32(l)+4)=4
*_i32(a,uint32(l))=8464842
b4= *_i32(a,uint32(b)+28)
*_i32(a,uint32(u)+16)=b4
cV= *_i64(a,uint32(b)+20)
*_i64(a,uint32(u)+8)=cV
cW= *_i64(a,uint32(b)+12)
*_i64(a,uint32(u))=cW
v=b+72
goto A
B:b6=Fn18080(m,ax)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
ay=b6
goto C
D:Fn17928(m)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
Fn17929(m,9133899,543,8410452)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
az=0
Fn16899(m,l0,80,524294,az,az)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
c=0
d=0
goto b
k:g=Fn18826(m,e,9133899,552)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if g==0{goto e
}
if k!=0{goto M
}
R=int32(uint32(e)>>1)
if R==0{goto c
}
aN=R&3
aO=g+e
if 8<=uint32(e){goto N
}
a1=g
a2=aO
O:x=a1
y=a2-1
a3=aN
P:ct=int32(*_u8(a,uint32(y)))
cu=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(y))=uint8(cu)
*_u8(a,uint32(x))=uint8(ct)
T=1
a4=a3-T
if a4!=0{x=x+T
y=y-T
a3=a4
goto P
}
c:p=g
a5=g
goto E
M:if e==0{goto c
}
aB=e&3
aC=g+e
if 4<=uint32(e){goto Q
}
aJ=aC
aK=k
R:O=aJ-1
P=aK
aL=aB
S:ck=int32(*_u8(a,uint32(P)))
*_u8(a,uint32(O))=uint8(ck)
Q=1
aM=aL-Q
if aM!=0{O=O-Q
P=P+Q
aL=aM
goto S
}
goto c
Q:n=aC
i=k
aD=e& -4
T:aE=1
cg=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(n-aE))=uint8(cg)
aF=2
ch=int32(*_u8(a,uint32(i+aE)))
*_u8(a,uint32(n-aF))=uint8(ch)
aG=3
ci=int32(*_u8(a,uint32(i+aF)))
*_u8(a,uint32(n-aG))=uint8(ci)
L=4
N=n-L
cj=int32(*_u8(a,uint32(i+aG)))
*_u8(a,uint32(N))=uint8(cj)
aH=i+L
aI=aD-L
if aI!=0{n=N
i=aH
aD=aI
goto T
}
if aB==0{goto c
}
aJ=N
aK=aH
goto R
N:h=g
o=aO
aP=R&2147483644
U:aQ=1
aR=o-aQ
cl=int32(*_u8(a,uint32(aR)))
cm=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(aR))=uint8(cm)
*_u8(a,uint32(h))=uint8(cl)
aS=2
aT=o-aS
cn=int32(*_u8(a,uint32(aT)))
aU=h+aQ
co=int32(*_u8(a,uint32(aU)))
*_u8(a,uint32(aT))=uint8(co)
*_u8(a,uint32(aU))=uint8(cn)
aV=3
aW=o-aV
cp=int32(*_u8(a,uint32(aW)))
aX=h+aS
cq=int32(*_u8(a,uint32(aX)))
*_u8(a,uint32(aW))=uint8(cq)
*_u8(a,uint32(aX))=uint8(cp)
S=4
w=o-S
cr=int32(*_u8(a,uint32(w)))
aY=h+aV
cs=int32(*_u8(a,uint32(aY)))
*_u8(a,uint32(w))=uint8(cs)
*_u8(a,uint32(aY))=uint8(cr)
aZ=h+S
a0=aP-S
if a0!=0{h=aZ
o=w
aP=a0
goto U
}
if aN==0{goto c
}
a1=aZ
a2=w
goto O
g:cF= *_i32(a,uint32(b)+260)
cG= *_i32(a,uint32(b)+264)
cH=Fn18457(m,q,a5,e,cF,cG)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
if cH<=0{goto V
}
cM= *_i32(a,uint32(l0)+60)
if cM!=0{goto d
}
a8= *_i32(a,uint32(l0)+12)
cN= *_i32(a,uint32(a8)+116)
cO=int32(*_u8(a,uint32(cN)+40))
if cO&8!=0{goto d
}
a9= *_i32(a,uint32(a8))
if a9<772{goto d
}
if a9==65536{goto d
}
cP= *_i32(a,uint32(l0)+644)
if cP==1{c=p
d=2
goto b
}
d:c=p
d=3
goto b
F:cz= *_i32(a,uint32(b)+92)
cA=Fn19391(m,cz,-1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
if 0<cA{goto g
}
goto G
V:Fn17928(m)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
Fn17929(m,9133899,577,8410452)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
a7=0
Fn16899(m,l0,51,123,a7,a7)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
c=p
d=0
goto b
}
func Fn17508(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,aj,b,e,ak,w,al,F,n,u,am,an,ao,G,ap,aq int32
var ar,as,at,H,au,av,aw,ax,ay,az,aA,aB,r,aC,aD,c int32
var aE,aF,aG,aH,o,x,I,aI,aJ,aK,aL,J,aM,y,aN,K int32
var aO,aP,z,aQ,aR,aS,aT,L,aU,aV,v,aW,aX,aY,N,aZ int32
var O,a0,a1,a2,a3,a4,a5,a6,P,a7,a8,Q,a9,ba,R,bb int32
var S,bc,bd,be,bf,bg,bh,A,bi,T,p,s,bj,d,bk,bl int32
var t,bm,U,bn,bo,bp,B,bq,br,V,W,q,C,D,X,bs int32
var bt,bu,bv,bw,bx,Y,by,bz,bA,bB,bC,i,bD,bE,bF,bG int32
var bH,bI,Z,bJ,aa,bK,bL,bM,ab,bN,bO,ac,bP,ad,bQ,bR int32
var bS,bT,bU,bV,bW,bX,bY,ae,bZ,b0,b1,af,b2,b3,b4,b5 int32
var b6,b7,b8,b9,ag,ca,cb,cc,cd,ce,cf,cg,ah,ch,f,g int32
var j,k,l,ci,cj,ck,cl,ai,cm,cn,co,E int32
_,_,_,_,_=aq,as,aF,b6,cn
h=0
aj=m.G0
b=aj-48
m.G0=b
e= *_i32(a,uint32(l0)+4)
if l1==h{goto n
}
ak= *_i32(a,uint32(l1))
w=ak
o:if l1==0{goto p
}
al= *_i32(a,uint32(l1)+4)
F=al
q:n= *_i32(a,uint32(l0)+12)
u=Fn17197(m,24169956)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if u==0{goto r
}
aq=Fn17205(m,u,129,0,b+44)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn17932(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if n!=0{goto s
}
av= *_i32(a,uint32(e))
aw=Fn19065(m,av)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn19057(m,aw)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn18474(m,ay)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
r=aA
g:if r!=0{goto t
}
b6=Fn17935(m)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
Fn17928(m)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
Fn17929(m,9133064,73,8700640)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ag=0
Fn17930(m,46,148,ag,ag)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
f=h
g=0
b:j=f
k=0
l=g
c:Fn18028(m,l)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
cj= *_i32(a,uint32(l0)+16)
ck= *_i32(a,uint32(l0)+20)
Fn18831(m,cj,ck,9133064,206)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
ai=0
*_i32(a,uint32(l0)+16)=ai
Fn18831(m,j,k,9133064,209)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn=Fn17198(m,u)
a=m.M
co=m.ExcPending
if co!=0{goto a
}
E=ai
h:m.G0=b+48
return E
n:w=0
goto o
p:F=0
goto q
a:return 0
r:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9133064,48,8700640)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
G=0
Fn17930(m,46,524320,G,G)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
E=0
goto h
s:H= *_i32(a,uint32(l0)+12)
au= *_i32(a,uint32(l0)+16)
if au==0{r=H
goto g
}
*_i32(a,uint32(l0)+12)=0
r=H
goto g
u:Fn17928(m)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
Fn17929(m,9133064,119,8700640)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ah=0
Fn17930(m,46,194,ah,ah)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
f=h
g=c
goto b
i:E=u
goto h
v:cb= *_i32(a,uint32(l0)+16)
cc= *_i32(a,uint32(l0)+20)
Fn18831(m,cb,cc,9133064,206)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
*_i32(a,uint32(l0)+16)=0
Fn18831(m,i,d,9133064,209)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
goto i
t:aC=Fn18079(m,r)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
c=Fn18049(m,w,aC,F)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF=Fn17933(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH= *_i32(a,uint32(b)+44)
if c!=0{goto w
}
o=r
x:x=0
I=base.B2i32(n!=x)
aI=Fn18031(m,aH,o,x,x,I)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if aI<=0{goto y
}
y= *_i32(a,uint32(b)+44)
if n!=0{goto z
}
a2= *_i32(a,uint32(e)+4)
a3=Fn18069(m,y,a2,b+20)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if a3<=0{goto A
}
if o==0{goto B
}
a8= *_i32(a,uint32(o)+16)
Q=a8
C:if Q&2097152!=0{goto D
}
if l2!=0{goto u
}
T=0
p=T
s=T
d:bj= *_i32(a,uint32(b)+44)
d=Fn18078(m,bj)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if d<=0{goto E
}
if n==0{goto j
}
bl= *_i32(a,uint32(l0)+16)
if bl==0{goto j
}
V=1
W=l0+16
F:q=0
C=V
D=W
k:X= *_i32(a,uint32(l0)+20)
if X==d{i=q
goto e
}
bs= *_i32(a,uint32(b)+44)
bt=Fn18043(m,bs,X)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if 0<bt{i=q
goto e
}
if n==0{goto G
}
H:Fn17928(m)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn17929(m,9133064,155,8700640)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Y=0
Fn17930(m,46,118,Y,Y)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
j=q
k=d
l=c
goto c
w:o=c
goto x
y:Fn17928(m)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
Fn17929(m,9133064,79,8700640)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
J=0
Fn17930(m,46,101,J,J)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
f=h
g=c
goto b
z:if y==0{goto I
}
aN= *_i32(a,uint32(y))
K=aN
J:aO=Fn18073(m,K)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
z=Fn19055(m,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(e))=z
if z!=0{goto K
}
L:Fn17928(m)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Fn17929(m,9133064,86,8700640)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
L=0
Fn17930(m,46,194,L,L)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f=h
g=c
goto b
I:K=0
goto J
M:aV= *_i32(a,uint32(b)+44)
v=Fn18070(m,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if v<0{goto N
}
if v==0{goto O
}
a0=Fn19282(m,w,b,v,0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0<=0{f=h
g=c
goto b
}
p=v
s=b
goto d
K:aR= *_i32(a,uint32(z)+8)
if aR!=0{goto M
}
goto L
N:Fn17928(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
Fn17929(m,9133064,92,8700640)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
N=0
Fn17930(m,46,524294,N,N)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
f=h
g=c
goto b
O:O=0
p=O
s=O
goto d
A:Fn17928(m)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn17929(m,9133064,103,8700640)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
P=0
Fn17930(m,46,102,P,P)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
f=h
g=c
goto b
B:Q=0
goto C
D:if l2==0{goto P
}
S= *_i32(a,uint32(l0)+28)
if uint32(S-17)<4294967283{goto l
}
bc= *_i32(a,uint32(b)+44)
bd= *_i32(a,uint32(l0)+24)
be=Fn18045(m,bc,17,S,bd)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if be<=0{goto l
}
p=0
s=b+20
goto d
P:Fn17928(m)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn17929(m,9133064,108,8700640)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
R=0
Fn17930(m,46,200,R,R)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
f=h
g=c
goto b
l:Fn17928(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
Fn17929(m,9133064,115,8700640)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
A=0
Fn17930(m,46,184,A,A)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
f=A
g=c
goto b
E:f=0
g=c
goto b
j:t=Fn18826(m,d,9133064,130)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if t==0{goto Q
}
U=1
bn= *_i32(a,uint32(b)+44)
bo=Fn18047(m,bn,t)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if bo<=0{j=t
k=d
l=c
goto c
}
B=l0+16
bq= *_i32(a,uint32(l0)+16)
if bq!=0{q=t
C=U
D=B
goto k
}
*_i32(a,uint32(l0)+20)=d
*_i32(a,uint32(l0)+16)=t
if n!=0{goto R
}
Fn17914(m)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
V=U
W=B
goto F
Q:j=0
k=d
l=c
goto c
R:q=0
C=0
D=B
goto k
e:bD= *_i32(a,uint32(b)+44)
bE= *_i32(a,uint32(D))
bF=Fn18031(m,bD,0,bE,s,I)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF<=0{goto S
}
if n==0{goto f
}
aa=Fn17099(m,24126376)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
*_i32(a,uint32(e)+4)=aa
if aa==0{goto T
}
if o==0{goto U
}
bO= *_i32(a,uint32(o)+16)
ac=bO
V:if ac&2097152==0{goto m
}
if p!=0{goto W
}
X: *_i32(a,uint32(b)+36)=p
bP= *_i32(a,uint32(b)+44)
ad=Fn18077(m,bP)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
*_i32(a,uint32(b)+40)=ad
if ad!=0{goto m
}
bR= *_i32(a,uint32(e)+4)
Fn17124(m,bR)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
*_i32(a,uint32(e)+4)=0
j=i
k=d
l=c
goto c
Y:bz= *_i32(a,uint32(l0)+16)
bA= *_i32(a,uint32(l0)+20)
Fn18831(m,bz,bA,9133064,159)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(l0)+20)=d
*_i32(a,uint32(l0)+16)=q
Fn17914(m)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
i=0
goto e
G:bv= *_i32(a,uint32(l0)+32)
if bv==0{goto Y
}
goto H
S:Fn17928(m)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
Fn17929(m,9133064,169,8700640)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
Z=0
Fn17930(m,46,101,Z,Z)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
j=i
k=d
l=c
goto c
f:Fn18028(m,c)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if C!=0{goto v
}
Fn18831(m,i,d,9133064,209)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
goto i
T:Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9133064,175,8700640)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
ab=0
Fn17930(m,46,524301,ab,ab)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
j=i
k=d
l=c
goto c
m:bT= *_i32(a,uint32(b)+44)
bU= *_i32(a,uint32(e)+4)
bV=Fn18067(m,bT,bU,b+20)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV<=0{goto Z
}
af= *_i32(a,uint32(e)+4)
b2= *_i32(a,uint32(af))
if b2!= -1{goto f
}
Fn17124(m,af)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
*_i32(a,uint32(e)+4)=0
goto f
U:ac=0
goto V
W:base.MemoryCopy(m,b+20,s,p)
goto X
Z:Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9133064,190,8700640)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
ae=0
Fn17930(m,46,102,ae,ae)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0= *_i32(a,uint32(e)+4)
Fn17124(m,b0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
*_i32(a,uint32(e)+4)=0
j=i
k=d
l=c
goto c
}
func Fn18313(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a1,en,b,a2,a3,t,B,ab,ac,ad,a4,c,a5,a6,a7,a8 int32
var a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,u,C int32
var ae,bn,bo,bp,af,bq,br,ag,bs,bt int32
var D,eo,ep,E,eq,er,F,es,et,G,bu,eu,bv,bw,ev,bx int64
var ew,ex,H,by,ey,bz,bA,ez,bB,ah,ai,bC,bD,bE,bF,aj int64
var bG,d,bH,bI,I,bJ,bK,bL,bM,bN,ak,bO,e,bP,bQ,J int64
var bR,bS,bT,bU,bV,al,bW,f,bX,bY,K,bZ,b0,b1,b2,b3 int64
var eA,b4,am,b5,eB,b6,an,b7,b8,b9,ao,ca,ap,g,cb,cc int64
var L,cd,ce,cf,cg,ch,aq,ci,h,cj,ck,N,cl,cm,cn,co int64
var cp,ar,cq,as,i,cr,cs,O,ct,cu,cv,cw,cx,eC,cy,at int64
var cz,eD,cA,au,cB,eE,cC,av,cD,aw,cE,ax,j,cF,cG,P int64
var cH,cI,cJ,cK,cL,ay,cM,k,cN,cO,Q,cP,cQ,cR,cS,cT int64
var az,cU,aA,l,cV,cW,R,cX,cY,cZ,c0,c1,eF,c2,aB,c3 int64
var eG,c4,aC,c5,eH,c6,aD,c7,aE,c8,aF,n,c9,da,S,db int64
var dc,dd,de,df,aG,dg,o,dh,di,T,dj,dk,dl,dm,dn,aH int64
var do,aI,p,dp,dq,U,dr,ds,dt,du,dv,eI,dw,dx,eJ,dy int64
var dz,eK,dA,dB,v,w,x,y,z,A,dC,dD,dE,dF,dG,dH int64
var aJ,dI,aK,q,dJ,dK,V,dL,dM,dN,dO,dP,aL,dQ,aM,r int64
var dR,dS,W,dT,dU,dV,dW,dX,aN,dY,aO,s,dZ,d0,X,d1 int64
var d2,d3,d4,d5,eL,d6,aP,d7,eM,d8,aQ,d9,eN,ea,aR,eb int64
var Y,aS,aT,ec,ed,aU,ee,ef,aV,eg,Z,aW,eh,aa,ei,ej int64
var aX,aY,eO,aZ,ek,eP,a0,eQ,el,em,eR int64
a1=0
D=0
en=m.G0
b=en-336
m.G0=b
eo= *_i64(a,uint32(l1)+32)
ep= *_i64(a,uint32(l1))
E=eo+ep
*_i64(a,uint32(b)+304)=E
a2=l1+40
eq= *_i64(a,uint32(a2))
er= *_i64(a,uint32(l1)+8)
F=eq+er
*_i64(a,uint32(b)+312)=F
es= *_i64(a,uint32(l1)+48)
et= *_i64(a,uint32(l1)+16)
G=es+et
*_i64(a,uint32(b)+320)=G
bu= *_i64(a,uint32(l2)+32)
eu= *_i64(a,uint32(l2))
bv=bu+eu
*_i64(a,uint32(b)+272)=bv
*_i64(a,uint32(b)+240)=bu+bv
bw= *_i64(a,uint32(l2)+40)
ev= *_i64(a,uint32(l2)+8)
bx=bw+ev
*_i64(a,uint32(b)+280)=bx
*_i64(a,uint32(b)+248)=bw+bx
ew= *_i64(a,uint32(l1)+56)
ex= *_i64(a,uint32(l1)+24)
H=ew+ex
*_i64(a,uint32(b)+328)=H
by= *_i64(a,uint32(l2)+48)
ey= *_i64(a,uint32(l2)+16)
bz=by+ey
*_i64(a,uint32(b)+288)=bz
*_i64(a,uint32(b)+256)=by+bz
a3=l2+56
bA= *_i64(a,uint32(a3))
ez= *_i64(a,uint32(l2)+24)
bB=bA+ez
*_i64(a,uint32(b)+296)=bB
*_i64(a,uint32(b)+264)=bA+bB
ah= *_i64(a,uint32(l1)+32)
ai= *_i64(a,uint32(l1))
bC=D
bD=D
bE=D
bF=D
t=1
B=a1
ab=a2
ac=b+304|8
ad=a1
for{a4=b+208
c=B<<3
a5=l2+c
aj= *_i64(a,uint32(a5))
bG=0
d=32
bH=int64(uint64(ai)>>(uint(d)%64))
bI=int64(uint64(aj)>>(uint(d)%64))
I=4294967295
bJ=ai&I
bK=aj&I
bL=bJ*bK
bM=int64(uint64(bL)>>(uint(d)%64))+bJ*bI
bN=bK*bH+bM&I
*_i64(a,uint32(a4)+8)=aj*bG+bG*ai+bH*bI+int64(uint64(bM)>>(uint(d)%64))+int64(uint64(bN)>>(uint(d)%64))
*_i64(a,uint32(a4))=bL&I|bN<<(uint(d)%64)
a6=b+192
ak= *_i64(a,uint32(b+272+c))
bO=0
e=32
bP=int64(uint64(E)>>(uint(e)%64))
bQ=int64(uint64(ak)>>(uint(e)%64))
J=4294967295
bR=E&J
bS=ak&J
bT=bR*bS
bU=int64(uint64(bT)>>(uint(e)%64))+bR*bQ
bV=bS*bP+bU&J
*_i64(a,uint32(a6)+8)=ak*bO+bO*E+bP*bQ+int64(uint64(bU)>>(uint(e)%64))+int64(uint64(bV)>>(uint(e)%64))
*_i64(a,uint32(a6))=bT&J|bV<<(uint(e)%64)
a7=b+224
al= *_i64(a,uint32(a5)+32)
bW=0
f=32
bX=int64(uint64(ah)>>(uint(f)%64))
bY=int64(uint64(al)>>(uint(f)%64))
K=4294967295
bZ=ah&K
b0=al&K
b1=bZ*b0
b2=int64(uint64(b1)>>(uint(f)%64))+bZ*bY
b3=b0*bX+b2&K
*_i64(a,uint32(a7)+8)=al*bW+bW*ah+bX*bY+int64(uint64(b2)>>(uint(f)%64))+int64(uint64(b3)>>(uint(f)%64))
*_i64(a,uint32(a7))=b1&K|b3<<(uint(f)%64)
eA= *_i64(a,uint32(b)+232)
b4= *_i64(a,uint32(b)+224)
am=b4+bE
b5=eA+bD+base.I64_extend_i32_u(base.B2i32(uint64(am)<uint64(b4)))
eB= *_i64(a,uint32(b)+200)
b6= *_i64(a,uint32(b)+192)
an=b6+bC
b7=eB+bF+base.I64_extend_i32_u(base.B2i32(uint64(an)<uint64(b6)))
b8= *_i64(a,uint32(b)+208)
b9= *_i64(a,uint32(b)+216)
if t==1{v=b8
w=am
x=b5
y=b7
z=an
A=b9
}else{a8=b+144
a9=c-8
ba=l2+a9
ao= *_i64(a,uint32(ba))
ca=0
ap= *_i64(a,uint32(l1)+8)
g=32
cb=int64(uint64(ap)>>(uint(g)%64))
cc=int64(uint64(ao)>>(uint(g)%64))
L=4294967295
cd=ap&L
ce=ao&L
cf=cd*ce
cg=int64(uint64(cf)>>(uint(g)%64))+cd*cc
ch=ce*cb+cg&L
*_i64(a,uint32(a8)+8)=ao*ca+ca*ap+cb*cc+int64(uint64(cg)>>(uint(g)%64))+int64(uint64(ch)>>(uint(g)%64))
*_i64(a,uint32(a8))=cf&L|ch<<(uint(g)%64)
bb=b+176
aq= *_i64(a,uint32(b+272+a9))
ci=0
h=32
cj=int64(uint64(F)>>(uint(h)%64))
ck=int64(uint64(aq)>>(uint(h)%64))
N=4294967295
cl=F&N
cm=aq&N
cn=cl*cm
co=int64(uint64(cn)>>(uint(h)%64))+cl*ck
cp=cm*cj+co&N
*_i64(a,uint32(bb)+8)=aq*ci+ci*F+cj*ck+int64(uint64(co)>>(uint(h)%64))+int64(uint64(cp)>>(uint(h)%64))
*_i64(a,uint32(bb))=cn&N|cp<<(uint(h)%64)
bc=b+160
ar= *_i64(a,uint32(ba)+32)
cq=0
as= *_i64(a,uint32(l1)+40)
i=32
cr=int64(uint64(as)>>(uint(i)%64))
cs=int64(uint64(ar)>>(uint(i)%64))
O=4294967295
ct=as&O
cu=ar&O
cv=ct*cu
cw=int64(uint64(cv)>>(uint(i)%64))+ct*cs
cx=cu*cr+cw&O
*_i64(a,uint32(bc)+8)=ar*cq+cq*as+cr*cs+int64(uint64(cw)>>(uint(i)%64))+int64(uint64(cx)>>(uint(i)%64))
*_i64(a,uint32(bc))=cv&O|cx<<(uint(i)%64)
eC= *_i64(a,uint32(b)+168)
cy= *_i64(a,uint32(b)+160)
at=cy+am
cz=eC+b5+base.I64_extend_i32_u(base.B2i32(uint64(at)<uint64(cy)))
eD= *_i64(a,uint32(b)+184)
cA= *_i64(a,uint32(b)+176)
au=cA+an
cB=eD+b7+base.I64_extend_i32_u(base.B2i32(uint64(au)<uint64(cA)))
eE= *_i64(a,uint32(b)+152)
cC= *_i64(a,uint32(b)+144)
av=cC+b8
cD=eE+b9+base.I64_extend_i32_u(base.B2i32(uint64(av)<uint64(cC)))
if t==2{v=av
w=at
x=cz
y=cB
z=au
A=cD
}else{bd=b+96
be=c-16
bf=l2+be
aw= *_i64(a,uint32(bf))
cE=0
ax= *_i64(a,uint32(l1)+16)
j=32
cF=int64(uint64(ax)>>(uint(j)%64))
cG=int64(uint64(aw)>>(uint(j)%64))
P=4294967295
cH=ax&P
cI=aw&P
cJ=cH*cI
cK=int64(uint64(cJ)>>(uint(j)%64))+cH*cG
cL=cI*cF+cK&P
*_i64(a,uint32(bd)+8)=aw*cE+cE*ax+cF*cG+int64(uint64(cK)>>(uint(j)%64))+int64(uint64(cL)>>(uint(j)%64))
*_i64(a,uint32(bd))=cJ&P|cL<<(uint(j)%64)
bg=b+128
ay= *_i64(a,uint32(b+272+be))
cM=0
k=32
cN=int64(uint64(G)>>(uint(k)%64))
cO=int64(uint64(ay)>>(uint(k)%64))
Q=4294967295
cP=G&Q
cQ=ay&Q
cR=cP*cQ
cS=int64(uint64(cR)>>(uint(k)%64))+cP*cO
cT=cQ*cN+cS&Q
*_i64(a,uint32(bg)+8)=ay*cM+cM*G+cN*cO+int64(uint64(cS)>>(uint(k)%64))+int64(uint64(cT)>>(uint(k)%64))
*_i64(a,uint32(bg))=cR&Q|cT<<(uint(k)%64)
bh=b+112
az= *_i64(a,uint32(bf)+32)
cU=0
aA= *_i64(a,uint32(l1)+48)
l=32
cV=int64(uint64(aA)>>(uint(l)%64))
cW=int64(uint64(az)>>(uint(l)%64))
R=4294967295
cX=aA&R
cY=az&R
cZ=cX*cY
c0=int64(uint64(cZ)>>(uint(l)%64))+cX*cW
c1=cY*cV+c0&R
*_i64(a,uint32(bh)+8)=az*cU+cU*aA+cV*cW+int64(uint64(c0)>>(uint(l)%64))+int64(uint64(c1)>>(uint(l)%64))
*_i64(a,uint32(bh))=cZ&R|c1<<(uint(l)%64)
eF= *_i64(a,uint32(b)+120)
c2= *_i64(a,uint32(b)+112)
aB=c2+at
c3=eF+cz+base.I64_extend_i32_u(base.B2i32(uint64(aB)<uint64(c2)))
eG= *_i64(a,uint32(b)+136)
c4= *_i64(a,uint32(b)+128)
aC=c4+au
c5=eG+cB+base.I64_extend_i32_u(base.B2i32(uint64(aC)<uint64(c4)))
eH= *_i64(a,uint32(b)+104)
c6= *_i64(a,uint32(b)+96)
aD=c6+av
c7=eH+cD+base.I64_extend_i32_u(base.B2i32(uint64(aD)<uint64(c6)))
if t==3{v=aD
w=aB
x=c3
y=c5
z=aC
A=c7
}else{bi=b+48
bj=c-24
bk=l2+bj
aE= *_i64(a,uint32(bk))
c8=0
aF= *_i64(a,uint32(l1)+24)
n=32
c9=int64(uint64(aF)>>(uint(n)%64))
da=int64(uint64(aE)>>(uint(n)%64))
S=4294967295
db=aF&S
dc=aE&S
dd=db*dc
de=int64(uint64(dd)>>(uint(n)%64))+db*da
df=dc*c9+de&S
*_i64(a,uint32(bi)+8)=aE*c8+c8*aF+c9*da+int64(uint64(de)>>(uint(n)%64))+int64(uint64(df)>>(uint(n)%64))
*_i64(a,uint32(bi))=dd&S|df<<(uint(n)%64)
bl=b+80
aG= *_i64(a,uint32(b+272+bj))
dg=0
o=32
dh=int64(uint64(H)>>(uint(o)%64))
di=int64(uint64(aG)>>(uint(o)%64))
T=4294967295
dj=H&T
dk=aG&T
dl=dj*dk
dm=int64(uint64(dl)>>(uint(o)%64))+dj*di
dn=dk*dh+dm&T
*_i64(a,uint32(bl)+8)=aG*dg+dg*H+dh*di+int64(uint64(dm)>>(uint(o)%64))+int64(uint64(dn)>>(uint(o)%64))
*_i64(a,uint32(bl))=dl&T|dn<<(uint(o)%64)
bm=b- -64
aH= *_i64(a,uint32(bk)+32)
do=0
aI= *_i64(a,uint32(l1)+56)
p=32
dp=int64(uint64(aI)>>(uint(p)%64))
dq=int64(uint64(aH)>>(uint(p)%64))
U=4294967295
dr=aI&U
ds=aH&U
dt=dr*ds
du=int64(uint64(dt)>>(uint(p)%64))+dr*dq
dv=ds*dp+du&U
*_i64(a,uint32(bm)+8)=aH*do+do*aI+dp*dq+int64(uint64(du)>>(uint(p)%64))+int64(uint64(dv)>>(uint(p)%64))
*_i64(a,uint32(bm))=dt&U|dv<<(uint(p)%64)
eI= *_i64(a,uint32(b)+72)
dw= *_i64(a,uint32(b)+64)
dx=dw+aB
eJ= *_i64(a,uint32(b)+88)
dy= *_i64(a,uint32(b)+80)
dz=dy+aC
eK= *_i64(a,uint32(b)+56)
dA= *_i64(a,uint32(b)+48)
dB=dA+aD
v=dB
w=dx
x=eI+c3+base.I64_extend_i32_u(base.B2i32(uint64(dx)<uint64(dw)))
y=eJ+c5+base.I64_extend_i32_u(base.B2i32(uint64(dz)<uint64(dy)))
z=dz
A=eK+c7+base.I64_extend_i32_u(base.B2i32(uint64(dB)<uint64(dA)))
}
}
}
if uint32(B)<=2{dC=v
dD=A
dE=w
dF=x
dG=y
dH=z
u=0
C=ab
ae=ac
for{bn=32
bo=b+bn
aJ= *_i64(a,uint32(u+a3))
dI=0
aK= *_i64(a,uint32(C-bn))
q=32
dJ=int64(uint64(aK)>>(uint(q)%64))
dK=int64(uint64(aJ)>>(uint(q)%64))
V=4294967295
dL=aK&V
dM=aJ&V
dN=dL*dM
dO=int64(uint64(dN)>>(uint(q)%64))+dL*dK
dP=dM*dJ+dO&V
*_i64(a,uint32(bo)+8)=aJ*dI+dI*aK+dJ*dK+int64(uint64(dO)>>(uint(q)%64))+int64(uint64(dP)>>(uint(q)%64))
*_i64(a,uint32(bo))=dN&V|dP<<(uint(q)%64)
bp=b+16
aL= *_i64(a,uint32(u+(b+264)))
dQ=0
aM= *_i64(a,uint32(ae))
r=32
dR=int64(uint64(aM)>>(uint(r)%64))
dS=int64(uint64(aL)>>(uint(r)%64))
W=4294967295
dT=aM&W
dU=aL&W
dV=dT*dU
dW=int64(uint64(dV)>>(uint(r)%64))+dT*dS
dX=dU*dR+dW&W
*_i64(a,uint32(bp)+8)=aL*dQ+dQ*aM+dR*dS+int64(uint64(dW)>>(uint(r)%64))+int64(uint64(dX)>>(uint(r)%64))
*_i64(a,uint32(bp))=dV&W|dX<<(uint(r)%64)
aN= *_i64(a,uint32(u+(b+296)))
dY=0
aO= *_i64(a,uint32(C))
s=32
dZ=int64(uint64(aO)>>(uint(s)%64))
d0=int64(uint64(aN)>>(uint(s)%64))
X=4294967295
d1=aO&X
d2=aN&X
d3=d1*d2
d4=int64(uint64(d3)>>(uint(s)%64))+d1*d0
d5=d2*dZ+d4&X
*_i64(a,uint32(b)+8)=aN*dY+dY*aO+dZ*d0+int64(uint64(d4)>>(uint(s)%64))+int64(uint64(d5)>>(uint(s)%64))
*_i64(a,uint32(b))=d3&X|d5<<(uint(s)%64)
eL= *_i64(a,uint32(b)+8)
d6= *_i64(a,uint32(b))
aP=d6+dE
d7=eL+dF+base.I64_extend_i32_u(base.B2i32(uint64(aP)<uint64(d6)))
eM= *_i64(a,uint32(b)+24)
d8= *_i64(a,uint32(b)+16)
aQ=d8+dH
d9=eM+dG+base.I64_extend_i32_u(base.B2i32(uint64(aQ)<uint64(d8)))
eN= *_i64(a,uint32(b)+40)
ea= *_i64(a,uint32(b)+32)
aR=ea+dC
eb=eN+dD+base.I64_extend_i32_u(base.B2i32(uint64(aR)<uint64(ea)))
af=8
bq=u-af
if ad+bq!= -24{dC=aR
dD=eb
dE=aP
dF=d7
dG=d9
dH=aQ
u=bq
C=C+af
ae=ae+af
continue
}
break
break
}
Y=aR
aS=eb
aT=aP
ec=d7
ed=d9
aU=aQ
}else{Y=v
aS=A
aT=w
ec=x
ed=y
aU=z
}
br=l0+c
ee=aU-Y
ef=72057594037927935
*_i64(a,uint32(br)+32)=ee&ef
aV=Y+aT
*_i64(a,uint32(br))=aV&ef
eg=ed-aS-base.I64_extend_i32_u(base.B2i32(uint64(aU)<uint64(Y)))
Z=56
aW=int64(uint64(eg)>>(uint(Z)%64))
eh=8
aa=eg<<(uint(eh)%64)|int64(uint64(ee)>>(uint(Z)%64))
ei=base.I64_extend_i32_u(base.B2i32(uint64(aV)<uint64(aT)))+(aS+ec)
ej=int64(uint64(ei)>>(uint(Z)%64))
aX=ei<<(uint(eh)%64)|int64(uint64(aV)>>(uint(Z)%64))
ag=8
bs=1
bt=B+bs
if bt!=4{bC=aa
bD=ej
bE=aX
bF=aW
t=t+bs
B=bt
ab=ab+ag
ac=ac+ag
ad=ad-ag
continue
}
break
break
}
aY=aa+aX
eO= *_i64(a,uint32(l0)+32)
aZ=aY+eO
ek=72057594037927935
*_i64(a,uint32(l0)+32)=aZ&ek
eP= *_i64(a,uint32(l0))
a0=aa+eP
*_i64(a,uint32(l0))=a0&ek
eQ= *_i64(a,uint32(l0)+40)
el=8
em=56
*_i64(a,uint32(l0)+40)=eQ+((base.I64_extend_i32_u(base.B2i32(uint64(aZ)<uint64(aY)))+(base.I64_extend_i32_u(base.B2i32(uint64(aY)<uint64(aX)))+(ej+aW)))<<(uint(el)%64)|int64(uint64(aZ)>>(uint(em)%64)))
eR= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=eR+((aW+base.I64_extend_i32_u(base.B2i32(uint64(a0)<uint64(aa))))<<(uint(el)%64)|int64(uint64(a0)>>(uint(em)%64)))
m.G0=b+336
return
}
func Fn19402(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,f4,f5,f6,B,aA,aB,aC,f7,cx,f8,aD,Q,cy,cz,cA int32
var aE,cB,cC,aF,aG,cD,cE,aH,aI,cF,aJ,aK,cG,aL,aM,cH int32
var cI,cJ,cK,cL,cM,cN,cO,f9,aN,cP,cQ,aO,cR,aP,aQ,cS int32
var aR,aS,cT,aT,aU,cU,cV,aV,ga,gb,cW,gc,q,r,aW,gd int32
var c,cX,cY,R,S,ge,gf,s,t,g,aX,cZ,aY,c0,C,D int32
var c1,c2,aZ,c3,c4,a0,c5,c6,c7,c8,c9,T,gg,da,a1,db int32
var a2,dc,a3,dd,de,df,dg,dh,U,di,gh,V,dj,dk,a4,a5 int32
var W,dl,dm,gi,X,dn,do,gj,Y,dp,dq,dr,ds,E,dt,gk int32
var Z,du,a6,a7,aa,dv,dw,gl,ab,dx,dy,gm,ac,dz,dA,dB int32
var n,dC,gn,gp,dD,gq,F,a8,a9,ba,gr,dE,gs,bb,ad,dF int32
var dG,dH,bc,dI,dJ,bd,be,dK,dL,bf,bg,dM,bh,bi,dN,bj int32
var bk,dO,dP,dQ,dR,dS,dT,dU,dV,gt,bl,dW,dX,bm,dY,bn int32
var bo,dZ,bp,bq,d0,br,bs,d1,d2,bt,G,bu,bv,bw,gu,d3 int32
var gv,bx,ae,d4,d5,d6,by,d7,d8,bz,bA,d9,ea,bB,bC,eb int32
var bD,bE,ec,bF,bG,ed,ee,ef,eg,eh,ei,ej,ek,gw,bH,el int32
var em,bI,en,bJ,bK,eo,bL,bM,ep,bN,bO,eq,er,bP,gx,gy int32
var es,gz,h,gA,b,gB,gC,l,gD,u,gE,gF,gG,et,gH,H int32
var bQ,bR,bS,gI,eu,gJ,bT,af,ev,ew,ex,bU,ey,ez,bV,bW int32
var eA,eB,bX,bY,eC,bZ,b0,eD,b1,b2,eE,eF,eG,eH,eI,eJ int32
var eK,eL,gK,b3,eM,eN,b4,eO,b5,b6,eP,b7,b8,eQ,b9,ca int32
var eR,eS,cb,d,i,gL,gM,gN,eT,gO,gP,gQ,v,cc,gR,e int32
var eU,eV,ag,ah,gS,gT,w,x,j,cd,eW,ce,eX,I,J,eY int32
var eZ,cf,e0,e1,cg,e2,e3,e4,e5,e6,ai,gU,e7,ch,e8,ci int32
var e9,cj,fa,fb,fc,fd,fe,aj,ff,gV,ak,fg,fh,ck,cl,al int32
var fi,fj,gW,am,fk,fl,gX,an,fm,fn,fo,fp,K,fq,gY,ao int32
var fr,cm,cn,ap,fs,ft,gZ,aq,fu,fv,g0,ar,fw,fx,fy,o int32
var fz,g1,g2,fA,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd,he int32
var hf,hg,hh,hi,hj,hk,hl,k,fB,hm,hn,fC,ho,fD,L,fE int32
var fF,hp,hq,fG,hr,fH,hs,ht,fI,hu,as,y,hv,hw,hx,fJ int32
var hy,N,hz,hA,fK,hB,hC,hD,hE,fL,hF,fM,co,O,hG,hH int32
var hI,fN,hJ,z,fO,fP,hK,hL,fQ,hM,fR,hN,hO,fS,hP,hQ int32
var hR,fT,hS,P,hT,hU,fU,hV,cp,p,at,hW,hX,fV,hY,f int32
var au,av,aw,fW,hZ,fX,cq,h0,ax,fY,ay,cr,cs,fZ,f0,h1 int32
var h2,ct,cu,cv,f1,h3,h4,cw,h5,h6,f2,f3,h7,h8,az,h9 int32
A=0
f4=m.G0
f5=m.G4
if f4-f5<65536{goto x
}
f6=m.G0
m.G0=f6-32
B= *_i32(a,uint32(l3)+16)
aA=0
aB= *_i32(a,uint32(B)+4)
aC=aB-1
f7=int32(*_u8(a,uint32(B)+16))
if f7&4!=0{goto y
}
if aB==0{goto z
}
f9= *_i32(a,uint32(B))
aN= *_i32(a,uint32(f9+aC<<2))
cP=0
cQ=16
aO=int32(uint32(aN)>>(uint(cQ)%32))
if aO!=0{goto A
}
cR=cP
B:if aO!=0{goto C
}
aP=aN
D:aQ=int32(uint32(aP)>>8)
if aQ!=0{goto E
}
cS=0
F:if aQ!=0{goto G
}
aR=aP
H:aS=int32(uint32(aR)>>4)
if aS!=0{goto I
}
cT=0
J:if aS!=0{goto K
}
aT=aR
L:aU=int32(uint32(aT)>>2)
if aU!=0{goto M
}
cU=0
N:if aU!=0{goto O
}
cV=aT
P:aV=aC<<5|base.B2i32(aN!=cP)|cR|cS|cT|cU+base.B2i32(1<uint32(cV))
j:if 16385<=aV{goto Q
}
q= *_i32(a,uint32(l3)+16)
r= *_i32(a,uint32(l3)+20)
aW=0
gd=m.G0
c=gd-16
if r!=0{goto R
}
cX=aW
S:if cX==0{goto T
}
R= *_i32(a,uint32(r))
S= *_i32(a,uint32(q))
ge=int32(*_u8(a,uint32(q)+16))
if ge&4==0{goto U
}
V:s= *_i32(a,uint32(q)+4)
t= *_i32(a,uint32(r)+4)
if s<t{goto W
}
g=t
X:if g<=0{U=aW
goto Y
}
aX=S
cZ=aW
aY=R
c0=g
Z:C= *_i32(a,uint32(aX))
D= *_i32(a,uint32(aY))
c1=C^D
c2=31
aZ=(C-D^D|c1^C)>>(uint(c2)%32)
*_i32(a,uint32(c)+12)=aZ
c3= -1
c4=aZ^c3
*_i32(a,uint32(c)+12)=c4
a0=(D^(C^(D-C)|c1))>>(uint(c2)%32)
*_i32(a,uint32(c)+12)=a0
c5=a0^c3
*_i32(a,uint32(c)+12)=c5
c6=1
c7=c5&(aZ|cZ&c4)|a0&c6
c8=4
c9=c0-c6
if c9!=0{aX=aX+c8
cZ=c7
aY=aY+c8
c0=c9
goto Z
}
U=c7
Y:if s<=t{E=U
goto k
}
di=s-g
if di&1!=0{goto aa
}
a4=U
a5=g
ab:if di==1{E=a4
goto k
}
W=S+a5<<2
dl=s-a5
dm=a4
ac:gi= *_i32(a,uint32(W))
if gi!=0{goto ad
}
X= -1
ae: *_i32(a,uint32(c)+12)=X
dn= -1
do=X^dn
*_i32(a,uint32(c)+12)=do
gj= *_i32(a,uint32(W+4))
if gj!=0{goto af
}
Y=dn
ag: *_i32(a,uint32(c)+12)=Y
dp=Y^ -1
*_i32(a,uint32(c)+12)=dp
dq=1
dr=dp&dq|Y&(do&dq|dm&X)
ds=dl-2
if ds!=0{W=W+8
dl=ds
dm=dr
goto ac
}
E=dr
k:if t<=s{n=E
goto c
}
dt=t-g
if dt&1!=0{goto ah
}
a6=E
a7=g
ai:if dt==1{n=a6
goto c
}
aa=R+a7<<2
dv=t-a7
dw=a6
aj:gl= *_i32(a,uint32(aa))
if gl!=0{goto ak
}
ab= -1
al: *_i32(a,uint32(c)+12)=ab
dx= -1
dy=ab^dx
*_i32(a,uint32(c)+12)=dy
gm= *_i32(a,uint32(aa+4))
if gm!=0{goto am
}
ac=dx
an: *_i32(a,uint32(c)+12)=ac
dz=ac^ -1
*_i32(a,uint32(c)+12)=dz
dA=dz|ac&(dy|dw&ab)
dB=dv-2
if dB!=0{aa=aa+8
dv=dB
dw=dA
goto aj
}
n=dA
c:dC=n
ao:if dC<=0{goto ap
}
F= *_i32(a,uint32(l3)+16)
a8=0
a9= *_i32(a,uint32(F)+4)
ba=a9-1
gr=int32(*_u8(a,uint32(F)+16))
if gr&4!=0{goto aq
}
if a9==0{goto ar
}
gt= *_i32(a,uint32(F))
bl= *_i32(a,uint32(gt+ba<<2))
dW=0
dX=16
bm=int32(uint32(bl)>>(uint(dX)%32))
if bm!=0{goto as
}
dY=dW
at:if bm!=0{goto au
}
bn=bl
av:bo=int32(uint32(bn)>>8)
if bo!=0{goto aw
}
dZ=0
ax:if bo!=0{goto ay
}
bp=bn
az:bq=int32(uint32(bp)>>4)
if bq!=0{goto aA
}
d0=0
aB:if bq!=0{goto aC
}
br=bp
aD:bs=int32(uint32(br)>>2)
if bs!=0{goto aE
}
d1=0
aF:if bs!=0{goto aG
}
d2=br
aH:bt=ba<<5|base.B2i32(bl!=dW)|dY|dZ|d0|d1+base.B2i32(1<uint32(d2))
l:if bt<3073{goto m
}
G= *_i32(a,uint32(l3)+20)
bu=0
bv= *_i32(a,uint32(G)+4)
bw=bv-1
gu=int32(*_u8(a,uint32(G)+16))
if gu&4!=0{goto aI
}
if bv==0{goto aJ
}
gw= *_i32(a,uint32(G))
bH= *_i32(a,uint32(gw+bw<<2))
el=0
em=16
bI=int32(uint32(bH)>>(uint(em)%32))
if bI!=0{goto aK
}
en=el
aL:if bI!=0{goto aM
}
bJ=bH
aN:bK=int32(uint32(bJ)>>8)
if bK!=0{goto aO
}
eo=0
aP:if bK!=0{goto aQ
}
bL=bJ
aR:bM=int32(uint32(bL)>>4)
if bM!=0{goto aS
}
ep=0
aT:if bM!=0{goto aU
}
bN=bL
aV:bO=int32(uint32(bN)>>2)
if bO!=0{goto aW
}
eq=0
aX:if bO!=0{goto aY
}
er=bN
aZ:bP=bw<<5|base.B2i32(bH!=el)|en|eo|ep|eq+base.B2i32(1<uint32(er))
n:if bP<65{goto m
}
Fn17928(m)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17929(m,9127193,724,8473881)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
es=0
Fn17930(m,4,101,es,es)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
az= -1
g:h9=m.G0
m.G0=h9+32
return az
x:base.Wasm_trap_unreachable()
for{}
y:cx= *_i32(a,uint32(B)+8)
if 0<cx{goto a0
}
cN=aA
a1:if aB!=0{goto a2
}
cO=0
a3:aV=cO
goto j
a0:f8= *_i32(a,uint32(B))
aD=f8
Q=aC
cy=aA
cz=cx
cA=aA
a4:if Q!=0{goto a5
}
aE= -1
a6:cB=0
cC=16
aF= *_i32(a,uint32(aD))
aG=int32(uint32(aF)>>(uint(cC)%32))
if aG!=0{goto a7
}
cD=cB
a8:cE=0
if aG!=0{goto a9
}
aH=aF
ba:aI=int32(uint32(aH)>>8)
if aI!=0{goto bb
}
cF=cE
bc:if aI!=0{goto bd
}
aJ=aH
be:aK=int32(uint32(aJ)>>4)
if aK!=0{goto bf
}
cG=0
bg:if aK!=0{goto bh
}
aL=aJ
bi:aM=int32(uint32(aL)>>2)
if aM!=0{goto bj
}
cH=0
bk:if aM!=0{goto bl
}
cI=aL
bm:if Q!=0{goto bn
}
cJ=cD|base.B2i32(aF!=cE)|cF|cG|cH+base.B2i32(1<uint32(cI))
bo:cK=(aE^-1)&32+cy+cJ
cL=1
cM=cz-cL
if cM!=0{aD=aD+4
Q=Q-cL
cy=cK
cz=cM
cA=aE
goto a4
}
cN=cK
goto a1
a5:aE=cA
goto a6
a7:cD=cC
goto a8
a9:aH=aG
goto ba
bb:cF=8
goto bc
bd:aJ=aI
goto be
bf:cG=4
goto bg
bh:aL=aK
goto bi
bj:cH=2
goto bk
bl:cI=aM
goto bm
bn:cJ=cB
goto bo
a2:cO=cN
goto a3
z:aV=0
goto j
A:cR=cQ
goto B
C:aP=aO
goto D
E:cS=8
goto F
G:aR=aQ
goto H
I:cT=4
goto J
K:aT=aS
goto L
M:cU=2
goto N
O:cV=aU
goto P
Q:Fn17928(m)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
Fn17929(m,9127193,712,8473881)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
cW=0
Fn17930(m,4,105,cW,cW)
a=m.M
gc=m.ExcPending
if gc==0{az= -1
goto g
}
a:return 0
R:cX=q
goto S
T:cY=0
dC=base.B2i32(r==cY)-base.B2i32(q==cY)
goto ao
bp:T= *_i32(a,uint32(q)+4)
gg= *_i32(a,uint32(r)+4)
da=T-gg
if da!=0{n=da
goto c
}
a1=0
if T<=a1{n=a1
goto c
}
db=T<<2-4
a2=db+R
dc=T+1
a3=S+db
bq:dd= *_i32(a,uint32(a3))
de= *_i32(a,uint32(a2))
if dd==de{goto br
}
if uint32(de)<uint32(dd){goto bs
}
dh= -1
bt:n=dh
goto c
U:gf=int32(*_u8(a,uint32(r)+16))
if gf&4==0{goto bp
}
goto V
W:g=s
goto X
br:df=4
dg=dc-1
if 2<=dg{a2=a2-df
dc=dg
a3=a3-df
goto bq
}
n=a1
goto c
bs:dh=1
goto bt
aa:gh= *_i32(a,uint32(S+g<<2))
if gh!=0{goto bu
}
V= -1
bv: *_i32(a,uint32(c)+12)=V
dj=V^ -1
*_i32(a,uint32(c)+12)=dj
dk=1
a4=dj&dk|V&U
a5=g+dk
goto ab
bu:V=0
goto bv
ad:X=0
goto ae
af:Y=0
goto ag
ah:gk= *_i32(a,uint32(R+g<<2))
if gk!=0{goto bw
}
Z= -1
bx: *_i32(a,uint32(c)+12)=Z
du=Z^ -1
*_i32(a,uint32(c)+12)=du
a6=du|Z&E
a7=g+1
goto ai
bw:Z=0
goto bx
ak:ab=0
goto al
am:ac=0
goto an
ap:Fn17928(m)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
Fn17929(m,9127193,717,8473881)
a=m.M
gp=m.ExcPending
if gp!=0{goto a
}
dD=0
Fn17930(m,4,101,dD,dD)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
az= -1
goto g
m:h= -1
gA= *_i32(a,uint32(l3)+4)
b=Fn17281(m,gA)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
if b==0{au=h
av=A
aw=A
goto h
}
Fn17286(m,b)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
l=Fn17288(m,b)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
u=Fn17288(m,b)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
if u==0{goto by
}
H= *_i32(a,uint32(l3)+16)
bQ=0
bR= *_i32(a,uint32(H)+4)
bS=bR-1
gI=int32(*_u8(a,uint32(H)+16))
if gI&4!=0{goto bz
}
if bR==0{goto bA
}
gK= *_i32(a,uint32(H))
b3= *_i32(a,uint32(gK+bS<<2))
eM=0
eN=16
b4=int32(uint32(b3)>>(uint(eN)%32))
if b4!=0{goto bB
}
eO=eM
bC:if b4!=0{goto bD
}
b5=b3
bE:b6=int32(uint32(b5)>>8)
if b6!=0{goto bF
}
eP=0
bG:if b6!=0{goto bH
}
b7=b5
bI:b8=int32(uint32(b7)>>4)
if b8!=0{goto bJ
}
eQ=0
bK:if b8!=0{goto bL
}
b9=b7
bM:ca=int32(uint32(b9)>>2)
if ca!=0{goto bN
}
eR=0
bO:if ca!=0{goto bP
}
eS=b9
bQ:cb=bS<<5|base.B2i32(b3!=eM)|eO|eP|eQ|eR+base.B2i32(1<uint32(eS))
o:d=base.I32_div_s(cb+7,int32(8))
i=Fn18826(m,d,9127193,739)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if i==0{au=h
av=d
aw=A
goto h
}
if d<l0{goto bR
}
gP=Fn17317(m,l1,l0,l)
a=m.M
gQ=m.ExcPending
if gQ!=0{goto a
}
if gP==0{f=h
goto b
}
v= *_i32(a,uint32(l3)+16)
cc=0
gR=m.G0
e=gR-16
if v!=0{goto bS
}
eU=cc
bT:if eU==0{goto bU
}
ag= *_i32(a,uint32(v))
ah= *_i32(a,uint32(l))
gS=int32(*_u8(a,uint32(l)+16))
if gS&4==0{goto bV
}
bW:w= *_i32(a,uint32(l)+4)
x= *_i32(a,uint32(v)+4)
if w<x{goto bX
}
j=x
bY:if j<=0{aj=cc
goto bZ
}
cd=ah
eW=cc
ce=ag
eX=j
b0:I= *_i32(a,uint32(cd))
J= *_i32(a,uint32(ce))
eY=I^J
eZ=31
cf=(I-J^J|eY^I)>>(uint(eZ)%32)
*_i32(a,uint32(e)+12)=cf
e0= -1
e1=cf^e0
*_i32(a,uint32(e)+12)=e1
cg=(J^(I^(J-I)|eY))>>(uint(eZ)%32)
*_i32(a,uint32(e)+12)=cg
e2=cg^e0
*_i32(a,uint32(e)+12)=e2
e3=1
e4=e2&(cf|eW&e1)|cg&e3
e5=4
e6=eX-e3
if e6!=0{cd=cd+e5
eW=e4
ce=ce+e5
eX=e6
goto b0
}
aj=e4
bZ:if w<=x{K=aj
goto p
}
ff=w-j
if ff&1!=0{goto b1
}
ck=aj
cl=j
b2:if ff==1{K=ck
goto p
}
al=ah+cl<<2
fi=w-cl
fj=ck
b3:gW= *_i32(a,uint32(al))
if gW!=0{goto b4
}
am= -1
b5: *_i32(a,uint32(e)+12)=am
fk= -1
fl=am^fk
*_i32(a,uint32(e)+12)=fl
gX= *_i32(a,uint32(al+4))
if gX!=0{goto b6
}
an=fk
b7: *_i32(a,uint32(e)+12)=an
fm=an^ -1
*_i32(a,uint32(e)+12)=fm
fn=1
fo=fm&fn|an&(fl&fn|fj&am)
fp=fi-2
if fp!=0{al=al+8
fi=fp
fj=fo
goto b3
}
K=fo
p:if x<=w{o=K
goto d
}
fq=x-j
if fq&1!=0{goto b8
}
cm=K
cn=j
b9:if fq==1{o=cm
goto d
}
ap=ag+cn<<2
fs=x-cn
ft=cm
ca:gZ= *_i32(a,uint32(ap))
if gZ!=0{goto cb
}
aq= -1
cc: *_i32(a,uint32(e)+12)=aq
fu= -1
fv=aq^fu
*_i32(a,uint32(e)+12)=fv
g0= *_i32(a,uint32(ap+4))
if g0!=0{goto cd
}
ar=fu
ce: *_i32(a,uint32(e)+12)=ar
fw=ar^ -1
*_i32(a,uint32(e)+12)=fw
fx=fw|ar&(fv|ft&aq)
fy=fs-2
if fy!=0{ap=ap+8
fs=fy
ft=fx
goto ca
}
o=fx
d:fz=o
cf:if 0<=fz{goto cg
}
g4=int32(*_u8(a,uint32(l3)+88))
if g4&2!=0{goto ch
}
ci:g9= *_i32(a,uint32(l3)+20)
ha= *_i32(a,uint32(l3)+16)
hb= *_i32(a,uint32(l3)+92)
hc= *_i32(a,uint32(l3)+12)
hd= *_i32(a,uint32(hc)+24)
he=m.T0[hd].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,u,l,g9,ha,b,hb)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
if he==0{f=h
goto b
}
if l4!=5{goto q
}
hg= *_i32(a,uint32(u))
hh= *_i32(a,uint32(hg))
if hh&15==12{goto q
}
hi= *_i32(a,uint32(l3)+16)
hj=Fn17351(m,u,hi,u)
a=m.M
hk=m.ExcPending
if hk!=0{goto a
}
if hj==0{f=h
goto b
}
q:if d<0{goto cj
}
hl=Fn17320(m,u,i,d,0,1)
a=m.M
k=hl
ck:if k<0{f=h
goto b
}
switch l4-1{case 0:goto cl
default:case 2:goto cm
case 4:goto cn
}
Fn17928(m)
a=m.M
hz=m.ExcPending
if hz!=0{goto a
}
Fn17929(m,9127193,789,8473881)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
fK=0
Fn17930(m,4,118,fK,fK)
a=m.M
hB=m.ExcPending
if hB!=0{goto a
}
f=h
b:au=f
av=d
aw=i
h:if b!=0{goto co
}
r:Fn17285(m,b)
a=m.M
h7=m.ExcPending
if h7!=0{goto a
}
Fn18831(m,aw,av,9127193,798)
a=m.M
h8=m.ExcPending
if h8!=0{goto a
}
az=au
goto g
aq:dE= *_i32(a,uint32(F)+8)
if 0<dE{goto cp
}
dU=a8
cq:if a9!=0{goto cr
}
dV=0
cs:bt=dV
goto l
cp:gs= *_i32(a,uint32(F))
bb=gs
ad=ba
dF=a8
dG=dE
dH=a8
ct:if ad!=0{goto cu
}
bc= -1
cv:dI=0
dJ=16
bd= *_i32(a,uint32(bb))
be=int32(uint32(bd)>>(uint(dJ)%32))
if be!=0{goto cw
}
dK=dI
cx:dL=0
if be!=0{goto cy
}
bf=bd
cz:bg=int32(uint32(bf)>>8)
if bg!=0{goto cA
}
dM=dL
cB:if bg!=0{goto cC
}
bh=bf
cD:bi=int32(uint32(bh)>>4)
if bi!=0{goto cE
}
dN=0
cF:if bi!=0{goto cG
}
bj=bh
cH:bk=int32(uint32(bj)>>2)
if bk!=0{goto cI
}
dO=0
cJ:if bk!=0{goto cK
}
dP=bj
cL:if ad!=0{goto cM
}
dQ=dK|base.B2i32(bd!=dL)|dM|dN|dO+base.B2i32(1<uint32(dP))
cN:dR=(bc^-1)&32+dF+dQ
dS=1
dT=dG-dS
if dT!=0{bb=bb+4
ad=ad-dS
dF=dR
dG=dT
dH=bc
goto ct
}
dU=dR
goto cq
cu:bc=dH
goto cv
cw:dK=dJ
goto cx
cy:bf=be
goto cz
cA:dM=8
goto cB
cC:bh=bg
goto cD
cE:dN=4
goto cF
cG:bj=bi
goto cH
cI:dO=2
goto cJ
cK:dP=bk
goto cL
cM:dQ=dI
goto cN
cr:dV=dU
goto cs
ar:bt=0
goto l
as:dY=dX
goto at
au:bn=bm
goto av
aw:dZ=8
goto ax
ay:bp=bo
goto az
aA:d0=4
goto aB
aC:br=bq
goto aD
aE:d1=2
goto aF
aG:d2=bs
goto aH
aI:d3= *_i32(a,uint32(G)+8)
if 0<d3{goto cO
}
ej=bu
cP:if bv!=0{goto cQ
}
ek=0
cR:bP=ek
goto n
cO:gv= *_i32(a,uint32(G))
bx=gv
ae=bw
d4=bu
d5=d3
d6=bu
cS:if ae!=0{goto cT
}
by= -1
cU:d7=0
d8=16
bz= *_i32(a,uint32(bx))
bA=int32(uint32(bz)>>(uint(d8)%32))
if bA!=0{goto cV
}
d9=d7
cW:ea=0
if bA!=0{goto cX
}
bB=bz
cY:bC=int32(uint32(bB)>>8)
if bC!=0{goto cZ
}
eb=ea
c0:if bC!=0{goto c1
}
bD=bB
c2:bE=int32(uint32(bD)>>4)
if bE!=0{goto c3
}
ec=0
c4:if bE!=0{goto c5
}
bF=bD
c6:bG=int32(uint32(bF)>>2)
if bG!=0{goto c7
}
ed=0
c8:if bG!=0{goto c9
}
ee=bF
da:if ae!=0{goto db
}
ef=d9|base.B2i32(bz!=ea)|eb|ec|ed+base.B2i32(1<uint32(ee))
dc:eg=(by^-1)&32+d4+ef
eh=1
ei=d5-eh
if ei!=0{bx=bx+4
ae=ae-eh
d4=eg
d5=ei
d6=by
goto cS
}
ej=eg
goto cP
cT:by=d6
goto cU
cV:d9=d8
goto cW
cX:bB=bA
goto cY
cZ:eb=8
goto c0
c1:bD=bC
goto c2
c3:ec=4
goto c4
c5:bF=bE
goto c6
c7:ed=2
goto c8
c9:ee=bG
goto da
db:ef=d7
goto dc
cQ:ek=ej
goto cR
aJ:bP=0
goto n
aK:en=em
goto aL
aM:bJ=bI
goto aN
aO:eo=8
goto aP
aQ:bL=bK
goto aR
aS:ep=4
goto aT
aU:bN=bM
goto aV
aW:eq=2
goto aX
aY:er=bO
goto aZ
by:Fn17928(m)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
Fn17929(m,9127193,735,8473881)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
et=0
Fn17930(m,4,524291,et,et)
a=m.M
gH=m.ExcPending
if gH!=0{goto a
}
au=h
av=A
aw=A
goto h
bz:eu= *_i32(a,uint32(H)+8)
if 0<eu{goto dd
}
eK=bQ
de:if bR!=0{goto df
}
eL=0
dg:cb=eL
goto o
dd:gJ= *_i32(a,uint32(H))
bT=gJ
af=bS
ev=bQ
ew=eu
ex=bQ
dh:if af!=0{goto di
}
bU= -1
dj:ey=0
ez=16
bV= *_i32(a,uint32(bT))
bW=int32(uint32(bV)>>(uint(ez)%32))
if bW!=0{goto dk
}
eA=ey
dl:eB=0
if bW!=0{goto dm
}
bX=bV
dn:bY=int32(uint32(bX)>>8)
if bY!=0{goto do
}
eC=eB
dp:if bY!=0{goto dq
}
bZ=bX
dr:b0=int32(uint32(bZ)>>4)
if b0!=0{goto ds
}
eD=0
dt:if b0!=0{goto du
}
b1=bZ
dv:b2=int32(uint32(b1)>>2)
if b2!=0{goto dw
}
eE=0
dx:if b2!=0{goto dy
}
eF=b1
dz:if af!=0{goto dA
}
eG=eA|base.B2i32(bV!=eB)|eC|eD|eE+base.B2i32(1<uint32(eF))
dB:eH=(bU^-1)&32+ev+eG
eI=1
eJ=ew-eI
if eJ!=0{bT=bT+4
af=af-eI
ev=eH
ew=eJ
ex=bU
goto dh
}
eK=eH
goto de
di:bU=ex
goto dj
dk:eA=ez
goto dl
dm:bX=bW
goto dn
do:eC=8
goto dp
dq:bZ=bY
goto dr
ds:eD=4
goto dt
du:b1=b0
goto dv
dw:eE=2
goto dx
dy:eF=b2
goto dz
dA:eG=ey
goto dB
df:eL=eK
goto dg
bA:cb=0
goto o
bB:eO=eN
goto bC
bD:b5=b4
goto bE
bF:eP=8
goto bG
bH:b7=b6
goto bI
bJ:eQ=4
goto bK
bL:b9=b8
goto bM
bN:eR=2
goto bO
bP:eS=ca
goto bQ
bR:Fn17928(m)
a=m.M
gM=m.ExcPending
if gM!=0{goto a
}
Fn17929(m,9127193,748,8473881)
a=m.M
gN=m.ExcPending
if gN!=0{goto a
}
eT=0
Fn17930(m,4,108,eT,eT)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
f=h
goto b
bS:eU=l
goto bT
bU:eV=0
fz=base.B2i32(v==eV)-base.B2i32(l==eV)
goto cf
dC:ai= *_i32(a,uint32(l)+4)
gU= *_i32(a,uint32(v)+4)
e7=ai-gU
if e7!=0{o=e7
goto d
}
ch=0
if ai<=ch{o=ch
goto d
}
e8=ai<<2-4
ci=e8+ag
e9=ai+1
cj=ah+e8
dD:fa= *_i32(a,uint32(cj))
fb= *_i32(a,uint32(ci))
if fa==fb{goto dE
}
if uint32(fb)<uint32(fa){goto dF
}
fe= -1
dG:o=fe
goto d
bV:gT=int32(*_u8(a,uint32(v)+16))
if gT&4==0{goto dC
}
goto bW
bX:j=w
goto bY
dE:fc=4
fd=e9-1
if 2<=fd{ci=ci-fc
e9=fd
cj=cj-fc
goto dD
}
o=ch
goto d
dF:fe=1
goto dG
b1:gV= *_i32(a,uint32(ah+j<<2))
if gV!=0{goto dH
}
ak= -1
dI: *_i32(a,uint32(e)+12)=ak
fg=ak^ -1
*_i32(a,uint32(e)+12)=fg
fh=1
ck=fg&fh|ak&aj
cl=j+fh
goto b2
dH:ak=0
goto dI
b4:am=0
goto b5
b6:an=0
goto b7
b8:gY= *_i32(a,uint32(ag+j<<2))
if gY!=0{goto dJ
}
ao= -1
dK: *_i32(a,uint32(e)+12)=ao
fr=ao^ -1
*_i32(a,uint32(e)+12)=fr
cm=fr|ao&K
cn=j+1
goto b9
dJ:ao=0
goto dK
cb:aq=0
goto cc
cd:ar=0
goto ce
cg:Fn17928(m)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
Fn17929(m,9127193,756,8473881)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
fA=0
Fn17930(m,4,132,fA,fA)
a=m.M
g3=m.ExcPending
if g3!=0{goto a
}
f=h
goto b
ch:g5= *_i32(a,uint32(l3)+108)
g6= *_i32(a,uint32(l3)+16)
g7=Fn17376(m,l3+92,g5,g6,b)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
if g7==0{f=h
goto b
}
goto ci
cj:k= -1
goto ck
s:if 0<=at{f=at
goto b
}
Fn17928(m)
a=m.M
hW=m.ExcPending
if hW!=0{goto a
}
Fn17929(m,9127193,793,8473881)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
fV=0
Fn17930(m,4,114,fV,fV)
a=m.M
hY=m.ExcPending
if hY!=0{goto a
}
f=at
goto b
cl:if d<11{cp= -1
goto i
}
if d==k{goto dL
}
co=i
O=k
dM:if O+1==d{goto dN
}
dO:Fn17928(m)
a=m.M
hH=m.ExcPending
if hH!=0{goto a
}
Fn17929(m,9135599,85,9419247)
a=m.M
hI=m.ExcPending
if hI!=0{goto a
}
fN=0
Fn17930(m,4,106,fN,fN)
a=m.M
hJ=m.ExcPending
if hJ!=0{goto a
}
p= -1
e:at=p
goto s
cm:if k==0{goto dP
}
base.MemoryCopy(m,l2,i,k)
f=k
goto b
cn:if d==k{goto dQ
}
dR:Fn17928(m)
a=m.M
hm=m.ExcPending
if hm!=0{goto a
}
Fn17929(m,9135686,87,9422551)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
fC=0
Fn17930(m,4,137,fC,fC)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
N= -1
f:at=N
goto s
dS:if fB==107{goto dT
}
as=i+1
y=d-2
t:hv=int32(*_u8(a,uint32(y+as)))
if hv!=204{goto dU
}
if y!=0{goto dV
}
dW:N=y
goto f
dQ:fB=int32(*_u8(a,uint32(i)))
if fB&254==106{goto dS
}
goto dR
dT:if d<4{goto u
}
fD=d-3
L=0
dX:fE=L+i
fF=int32(*_u8(a,uint32(fE+1)))
if fF!=187{goto dY
}
fH=L+1
if fD!=fH{L=fH
goto dX
}
as=d+i-2
y=0
goto t
u:Fn17928(m)
a=m.M
hs=m.ExcPending
if hs!=0{goto a
}
Fn17929(m,9135686,106,9422551)
a=m.M
ht=m.ExcPending
if ht!=0{goto a
}
fI=0
Fn17930(m,4,138,fI,fI)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
N= -1
goto f
dZ:if L==0{goto u
}
as=fE+2
y=fD-L
goto t
dY:if fF==186{goto dZ
}
Fn17928(m)
a=m.M
hp=m.ExcPending
if hp!=0{goto a
}
Fn17929(m,9135686,98,9422551)
a=m.M
hq=m.ExcPending
if hq!=0{goto a
}
fG=0
Fn17930(m,4,138,fG,fG)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
N= -1
goto f
dU:Fn17928(m)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
Fn17929(m,9135686,115,9422551)
a=m.M
hx=m.ExcPending
if hx!=0{goto a
}
fJ=0
Fn17930(m,4,139,fJ,fJ)
a=m.M
hy=m.ExcPending
if hy!=0{goto a
}
N= -1
goto f
dV:base.MemoryCopy(m,l2,as,y)
goto dW
dP:f=k
goto b
i:p=cp
goto e
dL:hC=int32(*_u8(a,uint32(i)))
if hC==0{fM=1
co=i+fM
O=d-fM
goto dM
}
Fn17928(m)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
Fn17929(m,9135599,78,9419247)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
fL=0
Fn17930(m,4,138,fL,fL)
a=m.M
hF=m.ExcPending
if hF!=0{goto a
}
p= -1
goto e
d0:z=0
d1:fO=z+co
fP=int32(*_u8(a,uint32(fO+1)))
if fP!=255{goto d2
}
fR=z+1
if O-1!=fR{z=fR
goto d1
}
d3:Fn17928(m)
a=m.M
hN=m.ExcPending
if hN!=0{goto a
}
Fn17929(m,9135599,105,9419247)
a=m.M
hO=m.ExcPending
if hO!=0{goto a
}
fS=0
Fn17930(m,4,113,fS,fS)
a=m.M
hP=m.ExcPending
if hP!=0{goto a
}
p= -1
goto e
dN:hG=int32(*_u8(a,uint32(co)))
if hG==1{goto d0
}
goto dO
d4:if uint32(z)<=7{goto d5
}
P=O-z-2
if d<P{goto d6
}
if P==0{cp=P
goto i
}
base.MemoryCopy(m,l2,fO+2,P)
cp=P
goto i
d7:if O-1!=z{goto d4
}
goto d3
d2:if fP==0{goto d7
}
Fn17928(m)
a=m.M
hK=m.ExcPending
if hK!=0{goto a
}
Fn17929(m,9135599,97,9419247)
a=m.M
hL=m.ExcPending
if hL!=0{goto a
}
fQ=0
Fn17930(m,4,102,fQ,fQ)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
p= -1
goto e
d5:Fn17928(m)
a=m.M
hQ=m.ExcPending
if hQ!=0{goto a
}
Fn17929(m,9135599,110,9419247)
a=m.M
hR=m.ExcPending
if hR!=0{goto a
}
fT=0
Fn17930(m,4,103,fT,fT)
a=m.M
hS=m.ExcPending
if hS!=0{goto a
}
p= -1
goto e
d6:Fn17928(m)
a=m.M
hT=m.ExcPending
if hT!=0{goto a
}
Fn17929(m,9135599,116,9419247)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
fU=0
Fn17930(m,4,109,fU,fU)
a=m.M
hV=m.ExcPending
if hV!=0{goto a
}
p= -1
goto e
co:fW= *_i32(a,uint32(b)+36)
if fW!=0{goto d8
}
hZ= *_i32(a,uint32(b)+24)
fX=hZ-1
*_i32(a,uint32(b)+24)=fX
cq= *_i32(a,uint32(b)+32)
h0= *_i32(a,uint32(b)+20)
ax= *_i32(a,uint32(h0+fX<<2))
if uint32(cq)<=uint32(ax){goto v
}
fY= *_i32(a,uint32(b)+12)
ay=cq-ax
*_i32(a,uint32(b)+12)=fY-ay
cr=1
cs=(fY-cr)&15
if ay&cr==0{ct=ay
cu=cs
goto w
}
fZ=1
f0=ay-fZ
if cs!=0{ct=f0
cu=cs-fZ
goto w
}
h1= *_i32(a,uint32(b)+4)
h2= *_i32(a,uint32(h1)+320)
*_i32(a,uint32(b)+4)=h2
ct=f0
cu=15
w:if cq==ax+cr{goto v
}
cv=cu
f1=ct
d9:if cv==0{goto ea
}
cw=cv-1
eb:if cw!=0{goto ec
}
h5= *_i32(a,uint32(b)+4)
h6= *_i32(a,uint32(h5)+320)
*_i32(a,uint32(b)+4)=h6
f2=15
ed:f3=f1-2
if f3!=0{cv=f2
f1=f3
goto d9
}
v: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=ax
goto r
d8: *_i32(a,uint32(b)+36)=fW-1
goto r
ea:h3= *_i32(a,uint32(b)+4)
h4= *_i32(a,uint32(h3)+320)
*_i32(a,uint32(b)+4)=h4
cw=15
goto eb
ec:f2=cw-1
goto ed
}
func Fn19624(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,bF,b,g,bG,bH,az,q,r,bI,bJ,bK,c,aA,aB,aC int32
var aD,aE,C,aF,aG,aH,aI,aJ,aK,bL,bM,D,bN,bO,bP,bQ int32
var aL,d,bR,bS,E,bT,bU,aM,s,aN,aO,bV,aP,bW,bX,aQ int32
var bY,bZ,b0,b1,F,b2,b3,b4,b5,b6,b7,i,G,b8,H,I int32
var aR,b9,aS,aT,aU,J,K,ca,L,aV,N,O,aW,cb,t,j int32
var cc,cd,ce,k,P,cf,Q,R,aX,cg,aY,aZ,a0,S,T,ch int32
var U,a1,V,W,a2,ci,X,a3,cj,ck,cl,Y,cm,cn,co,cp int32
var a4,u,cq,cr,l,Z,cs,aa,ab,a5,ct,a6,a7,a8,ac,ad int32
var cu,ae,a9,af,ag,ba,cv,ah,bb,n,cw,cx,o,ai,cy,aj int32
var ak,bc,cz,bd,be,bf,al,am,cA,an,bg,ao,ap,bh,cB,aq int32
var cC,cD,cE,ar,cF,cG,cH,cI,bi,cJ,cK,cL,cM,bj,cN,v int32
var cO,cP,cQ,cR,p,cS,cT,as,bk,cU,cV,bl,cW,cX,bm,at int32
var cY,bn,bo,bp,bq,cZ,c0,br,c1,w,bs,bt,h,bu,c2,bv int32
var c3,au,c4,c5,av,c6,c7,bw,f,c8,c9,da,db,dc,aw,dd int32
var de,df,dg,dh,di,dj,dk,bx,by,dl,dm,dn,do,dp,ax,bz int32
var dq,dr,bA,ds,bB,dt,bC,bD,du,dv,dw,dx,dy,dz,dA,dB int32
var bE,dC,e,dD,dE,dF,dG,ay int32
var x,y,z,A int64
_,_,_,_=b6,cd,cq,cw
B=0
bF=m.G0
b=bF-80
m.G0=b
*_i32(a,uint32(b)+76)=B
g=Fn17099(m,24352696)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if g!=0{goto u
}
Fn17928(m)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
Fn17929(m,9132601,504,8555239)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
bE=0
Fn17930(m,34,524322,bE,bE)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
ay=B
f:m.G0=b+80
return ay
b:Fn17094(m,g,24352696)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE= *_i32(a,uint32(b)+76)
Fn17052(m,dE)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
Fn17052(m,e)
a=m.M
dG=m.ExcPending
if dG==0{ay=0
goto f
}
a:return 0
u:if l2==0{goto v
}
bH= *_i32(a,uint32(l2))
az=bH
w:if 0<az{goto x
}
y:bD=0
du= *_i32(a,uint32(g))
dv=Fn19623(m,du)
a=m.M
dw=m.ExcPending
if dw!=0{goto a
}
if dv==0{e=bD
goto b
}
dx= *_i32(a,uint32(g)+4)
dy=Fn19623(m,dx)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
if dy==0{e=bD
goto b
}
ay=g
goto f
v:az= -1
goto w
x:q=B
z:r=0
if l2==r{c=r
goto d
}
if q<0{c=r
goto d
}
bI= *_i32(a,uint32(l2))
if bI<=q{c=r
goto d
}
bJ= *_i32(a,uint32(l2)+4)
bK= *_i32(a,uint32(bJ+q<<2))
c=bK
d:aA= *_i32(a,uint32(c)+4)
aB=9222772
aC=Fn37997(m,aB)
a=m.M
aD=Fn38000(m,aA,aB,aC)
a=m.M
if aD!=0{goto A
}
aE=int32(*_u8(a,uint32(aA+aC)))
C=base.B2i32(aE!=46)&base.B2i32(aE!=0)
B:if C==0{aL=r
goto g
}
aF= *_i32(a,uint32(c)+4)
aG=9272240
aH=Fn37997(m,aG)
a=m.M
aI=Fn38000(m,aF,aG,aH)
a=m.M
if aI!=0{goto C
}
aJ=int32(*_u8(a,uint32(aF+aH)))
aK=base.B2i32(aJ!=46)&base.B2i32(aJ!=0)
D:if aK==0{aL=1
goto g
}
Fn17928(m)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
Fn17929(m,9132601,520,8555239)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
D=0
Fn17930(m,34,115,D,D)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO= *_i32(a,uint32(c)+4)
bP= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+60)=bP
*_i32(a,uint32(b)+56)=9358681
*_i32(a,uint32(b)+52)=bO
*_i32(a,uint32(b)+48)=9358730
Fn17926(m,4,b+48)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
e=D
goto b
g:d= *_i32(a,uint32(c)+8)
if d==0{goto E
}
bU=Fn37990(m,d,8498361)
a=m.M
if bU==0{goto F
}
b6=9363049
b7=m.G0
i=b7-32
x=0
*_i64(a,uint32(i)+24)=x
*_i64(a,uint32(i)+16)=x
*_i64(a,uint32(i)+8)=x
*_i64(a,uint32(i))=x
G=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if G==0{goto G
}
b8=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if b8!=0{goto H
}
O=0
I:aW=O+1
cb=int32(*_u8(a,uint32(d+O)))
if cb==G{O=aW
goto I
}
t=aW-1
h:j=d+t
cc=int32(*_u8(a,uint32(j)))
if cc!=0{goto J
}
bi=0
cJ=Fn19789(m,c,b+76)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
if cJ!=0{w=bi
goto i
}
Fn17928(m)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
Fn17929(m,9132601,570,8555239)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
bj=0
Fn17930(m,34,524322,bj,bj)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
e=bi
goto b
A:C=aD
goto B
C:aK=aI
goto D
E:Fn17928(m)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
Fn17929(m,9132601,526,8555239)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
E=0
Fn17930(m,34,116,E,E)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
e=E
goto b
e:bB=q+1
if l2==0{goto K
}
dt= *_i32(a,uint32(l2))
bC=dt
L:if bB<bC{q=bB
goto z
}
goto y
F:if C!=0{goto M
}
aM=0
N:s=g+aM
aN= *_i32(a,uint32(s))
if aN==0{goto O
}
bZ= *_i32(a,uint32(aN))
if bZ==0{goto e
}
j:Fn17928(m)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
Fn17929(m,9132601,536,8555239)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
F=0
Fn17930(m,34,165,F,F)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *_i32(a,uint32(c)+4)
b4= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+12)=b4
*_i32(a,uint32(b)+8)=9358681
*_i32(a,uint32(b)+4)=b3
*_i32(a,uint32(b))=9358730
Fn17926(m,4,b)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
e=F
goto b
M:aM=4
goto N
O:aO=Fn17099(m,24352616)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
*_i32(a,uint32(s))=aO
if aO==0{goto j
}
aP=Fn17099(m,24126320)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX= *_i32(a,uint32(s))
*_i32(a,uint32(bX)+4)=aP
aQ= *_i32(a,uint32(s))
if aP!=0{*_i32(a,uint32(aQ))=0
goto e
}
Fn17094(m,aQ,24352616)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(s))=0
goto j
i:bs= *_i32(a,uint32(b)+76)
bt=0
if g==bt{goto c
}
switch aL{case 0:h=g
goto k
case 1:goto P
default:ax=bt
}
l:bz=ax
Q:if bz==0{goto R
}
*_i32(a,uint32(b)+76)=0
goto e
S:v=Fn18840(m,d,9132601,574)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if v==0{goto T
}
cP=0
*_u8(a,uint32(v+t))=uint8(cP)
cQ=Fn19786(m,v)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*_i32(a,uint32(b)+76)=cQ
p=Fn19786(m,v+bb)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
Fn18829(m,v,9132601,580)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
as= *_i32(a,uint32(b)+76)
if p!=0{goto U
}
bk=0
V:if bk==0{goto W
}
cX= *_i32(a,uint32(as)+4)
bm=256
at=cX&bm
cY= *_i32(a,uint32(p)+4)
if at!=cY&bm{goto X
}
bo=Fn17056(m,as,p)
a=m.M
if at!=0{goto Y
}
bp=bo
Z:bq=bp
aa:if bq<=0{w=p
goto i
}
Fn17928(m)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17929(m,9132601,586,8555239)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
br=0
Fn17930(m,34,116,br,br)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
e=p
goto b
G:t=0
goto h
H:H=9363050
I=G
ab:aR=i+int32(uint32(I)>>3)&28
b9= *_i32(a,uint32(aR))
aS=1
*_i32(a,uint32(aR))=int32(int64(b9)|int64(aS<<(uint(I)%32)))
aT=int32(*_u8(a,uint32(H)))
if aT!=0{H=H+aS
I=aT
goto ab
}
aU=int32(*_u8(a,uint32(d)))
if aU==0{N=d
goto m
}
J=d
K=aU
ac:ca= *_i32(a,uint32(i+int32(uint32(K)>>3)&28))
if int32(uint32(ca)>>(uint(K)%32))&1==0{N=J
goto m
}
L=J+1
aV=int32(*_u8(a,uint32(L)))
if aV!=0{J=L
K=aV
goto ac
}
N=L
m:t=N-d
goto h
J:cd=9844178
ce=m.G0
k=ce-32
y=0
*_i64(a,uint32(k)+24)=y
*_i64(a,uint32(k)+16)=y
*_i64(a,uint32(k)+8)=y
*_i64(a,uint32(k))=y
P=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if P==0{goto ad
}
cf=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if cf!=0{goto ae
}
W=0
af:a2=W+1
ci=int32(*_u8(a,uint32(j+W)))
if ci==P{W=a2
goto af
}
X=a2-1
n:a3=X+t
cj=int32(*_u8(a,uint32(d+a3)))
if cj!=45{goto ag
}
a4=a3+1
u=d+a4
cq=9844178
cr=m.G0
l=cr-32
z=0
*_i64(a,uint32(l)+24)=z
*_i64(a,uint32(l)+16)=z
*_i64(a,uint32(l)+8)=z
*_i64(a,uint32(l))=z
Z=int32(*(*uint8)(unsafe.Add(a,_consts[109])))
if Z==0{goto ah
}
cs=int32(*(*uint8)(unsafe.Add(a,_consts[110])))
if cs!=0{goto ai
}
ag=0
aj:ba=ag+1
cv=int32(*_u8(a,uint32(u+ag)))
if cv==Z{ag=ba
goto aj
}
ah=ba-1
o:bb=ah+a4
n=d+bb
cw=9363049
cx=m.G0
o=cx-32
A=0
*_i64(a,uint32(o)+24)=A
*_i64(a,uint32(o)+16)=A
*_i64(a,uint32(o)+8)=A
*_i64(a,uint32(o))=A
ai=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if ai==0{goto ak
}
cy=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if cy!=0{goto al
}
ap=0
am:bh=ap+1
cB=int32(*_u8(a,uint32(n+ap)))
if cB==ai{ap=bh
goto am
}
aq=bh-1
p:cC=int32(*_u8(a,uint32(aq+n)))
if cC==0{goto S
}
Fn17928(m)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn17929(m,9132601,559,8555239)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
ar=0
Fn17930(m,34,163,ar,ar)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG= *_i32(a,uint32(c)+4)
cH= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+28)=cH
*_i32(a,uint32(b)+24)=9358681
*_i32(a,uint32(b)+20)=cG
*_i32(a,uint32(b)+16)=9358730
Fn17926(m,4,b+16)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
e=ar
goto b
ad:X=0
goto n
ae:Q=9844179
R=P
an:aX=k+int32(uint32(R)>>3)&28
cg= *_i32(a,uint32(aX))
aY=1
*_i32(a,uint32(aX))=int32(int64(cg)|int64(aY<<(uint(R)%32)))
aZ=int32(*_u8(a,uint32(Q)))
if aZ!=0{Q=Q+aY
R=aZ
goto an
}
a0=int32(*_u8(a,uint32(j)))
if a0==0{V=j
goto q
}
S=j
T=a0
ao:ch= *_i32(a,uint32(k+int32(uint32(T)>>3)&28))
if int32(uint32(ch)>>(uint(T)%32))&1==0{V=S
goto q
}
U=S+1
a1=int32(*_u8(a,uint32(U)))
if a1!=0{S=U
T=a1
goto ao
}
V=U
q:X=V-j
goto n
ag:Fn17928(m)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
Fn17929(m,9132601,551,8555239)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
Y=0
Fn17930(m,34,162,Y,Y)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
cn= *_i32(a,uint32(c)+4)
co= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+44)=co
*_i32(a,uint32(b)+40)=9358681
*_i32(a,uint32(b)+36)=cn
*_i32(a,uint32(b)+32)=9358730
Fn17926(m,4,b+32)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
e=Y
goto b
ah:ah=0
goto o
ai:aa=9844179
ab=Z
ap:a5=l+int32(uint32(ab)>>3)&28
ct= *_i32(a,uint32(a5))
a6=1
*_i32(a,uint32(a5))=int32(int64(ct)|int64(a6<<(uint(ab)%32)))
a7=int32(*_u8(a,uint32(aa)))
if a7!=0{aa=aa+a6
ab=a7
goto ap
}
a8=int32(*_u8(a,uint32(u)))
if a8==0{af=u
goto r
}
ac=u
ad=a8
aq:cu= *_i32(a,uint32(l+int32(uint32(ad)>>3)&28))
if int32(uint32(cu)>>(uint(ad)%32))&1==0{af=ac
goto r
}
ae=ac+1
a9=int32(*_u8(a,uint32(ae)))
if a9!=0{ac=ae
ad=a9
goto aq
}
af=ae
r:ah=af-u
goto o
ak:aq=0
goto p
al:aj=9363050
ak=ai
ar:bc=o+int32(uint32(ak)>>3)&28
cz= *_i32(a,uint32(bc))
bd=1
*_i32(a,uint32(bc))=int32(int64(cz)|int64(bd<<(uint(ak)%32)))
be=int32(*_u8(a,uint32(aj)))
if be!=0{aj=aj+bd
ak=be
goto ar
}
bf=int32(*_u8(a,uint32(n)))
if bf==0{ao=n
goto s
}
al=n
am=bf
as:cA= *_i32(a,uint32(o+int32(uint32(am)>>3)&28))
if int32(uint32(cA)>>(uint(am)%32))&1==0{ao=al
goto s
}
an=al+1
bg=int32(*_u8(a,uint32(an)))
if bg!=0{al=an
am=bg
goto as
}
ao=an
s:aq=ao-n
goto p
T:e=0
goto b
U:bk=as
goto V
W:Fn17928(m)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
Fn17929(m,9132601,582,8555239)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
bl=0
Fn17930(m,34,524322,bl,bl)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
e=p
goto b
X:if at!=0{goto at
}
bn=1
au:bq=bn
goto aa
at:bn= -1
goto au
Y:bp=0-bo
goto Z
c:ax=0
goto l
k:bu= *_i32(a,uint32(h))
if bu!=0{goto av
}
bv=Fn17099(m,24352616)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
*_i32(a,uint32(h))=bv
if bv==0{goto c
}
au=Fn19438(m,12048)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
if au!=0{goto aw
}
ax:c5= *_i32(a,uint32(h))
*_i32(a,uint32(c5)+4)=au
av= *_i32(a,uint32(h))
c6= *_i32(a,uint32(av)+4)
if c6==0{goto ay
}
*_i32(a,uint32(av))=1
az:f=Fn17099(m,24352536)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
if f==0{goto c
}
c9= *_i32(a,uint32(h))
da= *_i32(a,uint32(c9)+4)
db=Fn19440(m,da,1)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
if db==0{goto t
}
if w==0{goto aA
}
*_i32(a,uint32(f))=1
aw=Fn17099(m,24352460)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*_i32(a,uint32(f)+4)=aw
if aw==0{goto t
}
de= *_i32(a,uint32(aw))
Fn17052(m,de)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg= *_i32(a,uint32(f)+4)
*_i32(a,uint32(dg))=bs
dh= *_i32(a,uint32(f)+4)
di= *_i32(a,uint32(dh)+4)
Fn17052(m,di)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk= *_i32(a,uint32(f)+4)
bx=w
by=dk
aB: *_i32(a,uint32(by)+4)=bx
dl= *_i32(a,uint32(h))
dm= *_i32(a,uint32(dl)+4)
dn=Fn19448(m,dm,f)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
if dn!=0{ax=1
goto l
}
t:Fn17094(m,f,24352536)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
goto c
P:h=g+4
goto k
av:c2= *_i32(a,uint32(bu))
if c2==1{goto az
}
goto c
aw: *_i32(a,uint32(au)+20)=12049
goto ax
ay:Fn17094(m,av,24352616)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
bw=0
*_i32(a,uint32(h))=bw
bz=bw
goto Q
aA: *_i32(a,uint32(f))=0
bx=bs
by=f
goto aB
R:Fn17928(m)
a=m.M
dq=m.ExcPending
if dq!=0{goto a
}
Fn17929(m,9132601,591,8555239)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
bA=0
Fn17930(m,34,524322,bA,bA)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
e=w
goto b
K:bC= -1
goto L
}
func Fn23257(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var L,bU,b,N,au,av,bV,O,P,bW,bX,bY,aw,bZ,Q,ax int32
var b0,b1,b2,ay,b3,b4,b5,b6,az,aA,b7,R,S,aB,b8,b9 int32
var ca,T,aC,aD,U,V,aE,p,aF,aG,cb,cc,cd,s,aH,ce int32
var W,e,cf,aI,aJ,cg,C,aK,aL,aM,k,X,aN,Y,aO,aP int32
var t,aQ,D,aR,Z,aS,aT,aa,E,aU,aV,aW,aX,aY,aZ,ch int32
var a0,l,a1,ab,ac,F,ci,a2,q,u,ad,ae,a3,cj,g,G int32
var a4,a5,a6,n,af,a7,ag,a8,a9,v,ba,H,bb,ah,bc,bd int32
var ai,I,be,bf,bg,bh,bi,bj,ck,bk,i,aj,w,bl,bm,ak int32
var bn,bo,al,cl,bp,o,bq,am,cm,br,cn,c,d,bs,co,cp int32
var cq,cr,cs,ct,cu,cv,cw,cx,an,cy,bt,cz,cA,cB,bu,bv int32
var bw,bx,cC,ao,cD,cE,ap,aq,cF,cG,by,cH,cI,bz,cJ,x int32
var cK,bA,bB,j,f,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,bC int32
var cV,bD,y,z,bE,bF,r,bG,cW,cX,h,cY int32
var bH,ar,J,A,bI,B,bJ,bK,K,bL,cZ,c0,c1,c2,c3,c4 int64
var c5,bM,c6,bN,c7,c8,bO,c9,da,bP,db,bQ,bR,as,at,bS int64
var bT int64
_,_=cP,cR
L=0
bH=0
bU=m.G0
b=bU-96
m.G0=b
*_i32(a,uint32(b)+44)=1
N=int32(*_u16(a,uint32(l1)+52))
if N==L{goto o
}
au=64
if uint32(au)<=uint32(N){goto p
}
av=N
q:bV= *_i32(a,uint32(l1)+4)
O=bV
ar=bH
J=bH
r:P=int32(*_i16(a,uint32(O)))
if P!= -2{goto s
}
t:A=int64(1)<<(uint(ar)%64)|J
k:bI=ar+1
if base.I64_extend_i32_u(av)!=bI{O=O+2
ar=bI
J=A
goto r
}
aw=0
if A==0{h=aw
goto b
}
bZ=int32(*_u8(a,uint32(l0)))
if bZ!=0{h=aw
goto b
}
Q=0
ax=L
u:b0=0
*_u16(a,uint32(l0)+50)=uint16(b0)
b1=int32(*_u8(a,uint32(l0)+1))
b2=b1&241
*_u8(a,uint32(l0)+1)=uint8(b2)
ay=int32(*_u16(a,uint32(l0)+70))
if ay!=0{goto v
}
w:b5=Fn23272(m,l0)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
az=int32(*_u8(a,uint32(l0)))
R=b5
S=az
aB=base.B2i32(az==0)
x:if aB!=0{goto y
}
z:if R==101{goto A
}
T=R
aC=20
aD=S
B:if aD&255!=0{h=T
goto b
}
U=T
V=aC
C:aE= *_i32(a,uint32(b)+44)
if U!=0{y=U
z=aE
goto g
}
p=aE
aF=0
D:B=0
*_i64(a,uint32(b)+64)=B
*_i64(a,uint32(b)+80)=B
*_i64(a,uint32(b)+72)=B
*_i64(a,uint32(b)+56)=B
*_i64(a,uint32(b)+48)=B
aG= *_i32(a,uint32(l2))
cb=int32(*_u8(a,uint32(aG)+4))
*_u8(a,uint32(b)+66)=uint8(cb)
cc= *_i32(a,uint32(aG)+12)
*_i32(a,uint32(b)+68)=cc
Fn23008(m,l0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
s= *_i32(a,uint32(l0)+44)
if s<0{goto E
}
W=s+5
e=Fn22859(m,base.I64_extend_i32_u(W))
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
if e!=0{goto F
}
*_i32(a,uint32(b)+44)=p
h=7
b:cY= *_i32(a,uint32(b)+44)
*_i32(a,uint32(l3))=cY
m.G0=b+96
return h
o:h=L
goto b
p:av=au
goto q
s:if P<0{A=J
goto k
}
bW= *_i32(a,uint32(l1)+12)
bX= *_i32(a,uint32(bW)+4)
bY=int32(*_u8(a,uint32(bX+P*12)+10))
if bY&32==0{A=J
goto k
}
goto t
G:aA=1
b7=ay-aA
*_u16(a,uint32(l0)+70)=uint16(b7)
R=0
S=ax
aB=aA
goto x
v:b3= *_i32(a,uint32(l0)+116)
b4=int32(*_u8(a,uint32(b3)+8))
if b4!=0{goto G
}
goto w
a:return 0
y:if uint32(Q)<9{Q=Q+1
ax=S
goto u
}
goto z
A:b8=Fn23007(m,l0,b+44)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=int32(*_u8(a,uint32(l0)))
T=b8
aC= -1
aD=ca
goto B
H:h=bG
goto b
l:if l4!=0{h=r
goto b
}
if V<0{h=r
goto b
}
if r!=0{h=r
goto b
}
if bF==0{h=r
goto b
}
bG=Fn23007(m,l0,b+44)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
cX=int32(*_u8(a,uint32(l0)))
if cX==0{U=bG
V= -1
goto C
}
goto H
I: *_i32(a,uint32(b)+44)=f
bF=f
r=0
goto l
g: *_i32(a,uint32(b)+44)=z
if y!=101{goto J
}
bE=0
K:bF=z
r=bE
goto l
E: *_i32(a,uint32(b))=8713303
*_i32(a,uint32(b)+44)=p
*_i32(a,uint32(b)+4)=93335
*_i32(a,uint32(b)+8)=9116851
aH=11
Fn22847(m,aH,9158234,b)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
h=aH
goto b
d:cL= *(*int32)(unsafe.Add(a,_consts[111]))
if cL!=0{goto L
}
M:cT= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[cT].(func(*base.Module,int32))(m,e)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
if j!=0{y=j
z=f
goto g
}
if f==0{y=j
z=f
goto g
}
bC=Fn23006(m,l0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if bC!=0{y=bC
z=f
goto g
}
bD=aF+1
if V!=bD{p=f
aF=bD
goto D
}
goto I
i:ci= *_i32(a,uint32(l2))
bK=int64(*_u16(a,uint32(ci)+8))
if bK==0{goto N
}
q=ac
K=0
u=F
ad=20
ae=0
O:if uint32(F)<=uint32(q){goto P
}
g=q+e
G=int32(*_i8(a,uint32(g)))
if 0<=G{goto Q
}
a4=int32(*_i8(a,uint32(g)+1))
a5=a4&255
if 0<=a4{goto R
}
a6=int32(*_i8(a,uint32(g)+2))
if 0<=a6{goto S
}
n=b+88
af=int32(*_u8(a,uint32(g)))
a7=base.I32_extend8_s(af)
if 0<=a7{goto T
}
ag=int32(*_i8(a,uint32(g)+1))
if 0<=ag{goto U
}
a8=ag&255
a9=int32(*_i8(a,uint32(g)+2))
v=(a9&127|af<<14)&2080895
if 0<=a9{goto V
}
ba=int32(*_i8(a,uint32(g)+3))
H=(ba&127|a8<<14)&2080895
if 0<=ba{goto W
}
bb=int32(*_u8(a,uint32(g)+4))
ah=bb|v<<14
bc=base.I32_extend8_s(bb)
if 0<=bc{goto X
}
bd=int32(*_i8(a,uint32(g)+5))
ai=bd&255|H<<14
I=H|v<<7
if 0<=bd{goto Y
}
be=int32(*_i8(a,uint32(g)+6))
bf=be&255|ah<<14
if 0<=be{goto Z
}
bh=int32(*_i8(a,uint32(g)+7))
bi=bh&255|ai<<14
bj=bf&2080895
if 0<=bh{goto aa
}
ck=int32(*_u8(a,uint32(g)+8))
bk=15
*_i64(a,uint32(n))=base.I64_extend_i32_u(bi<<8&532709120|(ck|bj<<(uint(bk)%32)))|base.I64_extend_i32_u(int32(uint32(bc)>>3)&bk|I<<4)<<32
i=9
e:bL= *_i64(a,uint32(b)+88)
if 4294967296<=uint64(bL){goto ab
}
aj=i
w=base.I32_wrap_i64(bL)
m:bl=q+aj
if uint32(w)<128{bo=bl
al=w
goto n
}
bm=bl
ak=w
ac:bn=1
bp=bm
o=ak
bq=bn
am=int32(uint32(ak-12)>>(uint(bn)%32))
ad:cm=base.B2i32(uint32(am+u)<=uint32(s))
if cm==0{goto ae
}
c=e+u
d=b+48
switch o{case 0,11:goto af
case 1:goto ag
case 2:goto ah
case 3:goto ai
case 4:goto aj
case 5:goto ak
case 6,7:goto al
case 8,9:goto am
case 10:goto an
default:}
*_i32(a,uint32(d)+8)=c
ao=1
*_i32(a,uint32(d)+12)=int32(uint32(o-12)>>(uint(ao)%32))
cD=int32(*_u16(a,uint32(o&ao<<(uint(ao)%32))+uint32(_consts[113])))
*_u16(a,uint32(d)+16)=uint16(cD)
c:cE= *_i32(a,uint32(l2)+4)
ap=cE+ae
if 63<uint64(K){goto h
}
if int64(uint64(A)>>(uint(K)%64))&1==0{goto h
}
aq=0
if l4==aq{x=aq
goto j
}
cF=int32(*_u8(a,uint32(ap+16)))
if cF&8==0{goto h
}
cG=int32(*_u8(a,uint32(b)+64))
if cG&8==0{goto h
}
as= *_i64(a,uint32(ap))
at= *_i64(a,uint32(b)+48)
if uint64(at)<uint64(as){goto ao
}
bS=at-as
ap:if uint64(bS)<3{x=aq
goto j
}
h:by=0
cH= *_i32(a,uint32(l2))
cI= *_i32(a,uint32(cH+ad))
bz=Fn23249(m,b+48,ap,cI)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
if bz!=0{j=by
f=bz
goto d
}
x=by
j:if bq!=0{goto aq
}
cK=int32(*_u8(a,uint32(o)+uint32(_consts[114])))
bA=cK
ar:bB=0
bT=K+1
if uint64(bK)<=uint64(bT){j=x
f=bB
goto d
}
if uint32(am+u)<=uint32(s){q=bp
K=bT
u=bA+u
ad=ad+4
ae=ae+40
goto O
}
j=x
f=bB
goto d
F:if W!=0{goto as
}
at:aI=0
aJ=Fn23065(m,l0,aI,s,e,aI)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if aJ!=0{j=aJ
f=p
goto d
}
C=int32(*_i8(a,uint32(e)))
if 0<=C{goto au
}
aK=int32(*_i8(a,uint32(e)+1))
aL=aK&255
if 0<=aK{goto av
}
aM=int32(*_i8(a,uint32(e)+2))
if 0<=aM{goto aw
}
k=b+88
X=int32(*_u8(a,uint32(e)))
aN=base.I32_extend8_s(X)
if 0<=aN{goto ax
}
Y=int32(*_i8(a,uint32(e)+1))
if 0<=Y{goto ay
}
aO=Y&255
aP=int32(*_i8(a,uint32(e)+2))
t=(aP&127|X<<14)&2080895
if 0<=aP{goto az
}
aQ=int32(*_i8(a,uint32(e)+3))
D=(aQ&127|aO<<14)&2080895
if 0<=aQ{goto aA
}
aR=int32(*_u8(a,uint32(e)+4))
Z=aR|t<<14
aS=base.I32_extend8_s(aR)
if 0<=aS{goto aB
}
aT=int32(*_i8(a,uint32(e)+5))
aa=aT&255|D<<14
E=D|t<<7
if 0<=aT{goto aC
}
aU=int32(*_i8(a,uint32(e)+6))
aV=aU&255|Z<<14
if 0<=aU{goto aD
}
aX=int32(*_i8(a,uint32(e)+7))
aY=aX&255|aa<<14
aZ=aV&2080895
if 0<=aX{goto aE
}
ch=int32(*_u8(a,uint32(e)+8))
a0=15
*_i64(a,uint32(k))=base.I64_extend_i32_u(aY<<8&532709120|(ch|aZ<<(uint(a0)%32)))|base.I64_extend_i32_u(int32(uint32(aS)>>3)&a0|E<<4)<<32
l=9
f:bJ= *_i64(a,uint32(b)+88)
if 4294967296<=uint64(bJ){goto aF
}
a1=l
ab=base.I32_wrap_i64(bJ)
aG:if uint32(ab)<=98307{ac=a1
F=ab
goto i
}
j=11
f=p
goto d
as:base.MemoryFill(m,e,int32(0),W)
goto at
au:ac=1
F=C
goto i
av:ac=2
F=C&127<<7|aL
goto i
aF:j=11
f=p
goto d
aw:a1=3
ab=aL<<7&16256|C&127<<14|aM
goto aG
ax: *_i64(a,uint32(k))=base.I64_extend_i32_u(X)
l=1
goto f
ay: *_i64(a,uint32(k))=base.I64_extend_i32_u(Y)&255|base.I64_extend_i32_u(aN)&127<<7
l=2
goto f
az: *_i64(a,uint32(k))=base.I64_extend_i32_u(t|aO<<7&16256)
l=3
goto f
aA: *_i64(a,uint32(k))=base.I64_extend_i32_u(D|t<<7)
l=4
goto f
aB: *_i64(a,uint32(k))=base.I64_extend_i32_u(Z|D<<7)|base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
l=5
goto f
aC: *_i64(a,uint32(k))=base.I64_extend_i32_u(aa|Z<<7&266354560)|base.I64_extend_i32_u(int32(uint32(E)>>18))<<32
l=6
goto f
aD:aW=7
*_i64(a,uint32(k))=base.I64_extend_i32_u(aV&-266354561|aa<<(uint(aW)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(E)>>11))<<32
l=aW
goto f
aE: *_i64(a,uint32(k))=base.I64_extend_i32_u(aY&-266354561|aZ<<7)|base.I64_extend_i32_u(int32(uint32(E)>>4))<<32
l=8
goto f
N:a2=0
j=a2
f=a2
goto d
P: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=93366
*_i32(a,uint32(b)+32)=8713303
a3=11
Fn22847(m,a3,9158234,b+32)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
j=a3
f=0
goto d
n:cl=int32(*_u8(a,uint32(al)+uint32(_consts[114])))
bp=bo
o=al
bq=0
am=cl
goto ad
Q:bo=q+1
al=G
goto n
ab:bm=q+i
ak= -1
goto ac
R:aj=2
w=G&127<<7|a5
goto m
S:aj=3
w=a5<<7&16256|G&127<<14|a6
goto m
T: *_i64(a,uint32(n))=base.I64_extend_i32_u(af)
i=1
goto e
U: *_i64(a,uint32(n))=base.I64_extend_i32_u(ag)&255|base.I64_extend_i32_u(a7)&127<<7
i=2
goto e
V: *_i64(a,uint32(n))=base.I64_extend_i32_u(v|a8<<7&16256)
i=3
goto e
W: *_i64(a,uint32(n))=base.I64_extend_i32_u(H|v<<7)
i=4
goto e
X: *_i64(a,uint32(n))=base.I64_extend_i32_u(ah|H<<7)|base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
i=5
goto e
Y: *_i64(a,uint32(n))=base.I64_extend_i32_u(ai|ah<<7&266354560)|base.I64_extend_i32_u(int32(uint32(I)>>18))<<32
i=6
goto e
Z:bg=7
*_i64(a,uint32(n))=base.I64_extend_i32_u(bf&-266354561|ai<<(uint(bg)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(I)>>11))<<32
i=bg
goto e
aa: *_i64(a,uint32(n))=base.I64_extend_i32_u(bi&-266354561|bj<<7)|base.I64_extend_i32_u(int32(uint32(I)>>4))<<32
i=8
goto e
ae: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=93372
*_i32(a,uint32(b)+16)=8713303
br=11
Fn22847(m,br,9158234,b+16)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
x=br
goto j
am:cC=4
*_u16(a,uint32(d)+16)=uint16(cC)
*_i64(a,uint32(d))=base.I64_extend_i32_u(o-8)
goto c
al:c4=int64(*_u8(a,uint32(c)+7))
c5=int64(*_u8(a,uint32(c)+5))
bM=16
c6=int64(*_u8(a,uint32(c)+4))
bN=24
c7=int64(*_u8(a,uint32(c)+1))
c8=int64(*_u8(a,uint32(c)))
bO=c7<<(uint(bM)%64)|c8<<(uint(bN)%64)
c9=int64(*_u8(a,uint32(c)+3))
da=int64(*_u8(a,uint32(c)+2))
bP=8
db=int64(*_u8(a,uint32(c)+6))
bQ=c4|(c5<<(uint(bM)%64)|c6<<(uint(bN)%64)|(bO|(c9|da<<(uint(bP)%64)))<<32)|db<<(uint(bP)%64)
if o!=6{goto aH
}
bx=4
aI: *_u16(a,uint32(d)+16)=uint16(bx)
*_i64(a,uint32(d))=bQ
goto c
ak:cz=int32(*_u8(a,uint32(c)+1))
cA=int32(*_i8(a,uint32(c)))
c0=int64(*_u8(a,uint32(c)+5))
c1=int64(*_u8(a,uint32(c)+4))
c2=int64(*_u8(a,uint32(c)+3))
c3=int64(*_u8(a,uint32(c)+2))
cB=4
*_u16(a,uint32(d)+16)=uint16(cB)
*_i64(a,uint32(d))=c0|(c2<<16|c3<<24|c1<<8)|base.I64_extend_i32_u(cz|cA<<8)<<32
goto c
aj:an= *_i32(a,uint32(c))
cy=4
*_u16(a,uint32(d)+16)=uint16(cy)
bt=8
*_i64(a,uint32(d))=base.I64_extend_i32_s(int32(uint32((an^base.I32_rotr(an,int32(16)))&-16711936)>>(uint(bt)%32))^base.I32_rotr(an,bt))
goto c
ai:cu=int32(*_u8(a,uint32(c)+2))
cv=int32(*_u8(a,uint32(c)+1))
cw=int32(*_i8(a,uint32(c)))
cx=4
*_u16(a,uint32(d)+16)=uint16(cx)
*_i64(a,uint32(d))=base.I64_extend_i32_s(cu|(cv<<8|cw<<16))
goto c
ah:cr=int32(*_u8(a,uint32(c)+1))
cs=int32(*_i8(a,uint32(c)))
ct=4
*_u16(a,uint32(d)+16)=uint16(ct)
*_i64(a,uint32(d))=base.I64_extend_i32_s(cr|cs<<8)
goto c
ag:cZ=int64(*_i8(a,uint32(c)))
cq=4
*_u16(a,uint32(d)+16)=uint16(cq)
*_i64(a,uint32(d))=cZ
goto c
af:cp=1
*_u16(a,uint32(d)+16)=uint16(cp)
goto c
an:bs=0
*_i32(a,uint32(d)+12)=bs
co=1025
*_u16(a,uint32(d)+16)=uint16(co)
*_i32(a,uint32(d))=bs
goto c
aH:bu=8
if bQ&4503599627370495!=0{goto aJ
}
bv=bu
aK:bR=2146435072
if bO&bR!=bR{goto aL
}
bw=bv
aM:bx=bw
goto aI
aJ:bv=1
goto aK
aL:bw=bu
goto aM
ao:bS=as-at
goto ap
aq:bA=int32(uint32(o-12)>>1)
goto ar
L:cM= *(*int32)(unsafe.Add(a,_consts[115]))
cN=m.T0[cM].(func(*base.Module,int32)int32)(m,e)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=28166848
cQ= *(*int32)(unsafe.Add(a,_consts[116]))
*(*int32)(unsafe.Add(a,_consts[116]))=cQ-cN
cR=28166884
cS= *(*int32)(unsafe.Add(a,_consts[117]))
*(*int32)(unsafe.Add(a,_consts[117]))=cS-1
goto M
J:bE=y
goto K
}
func Fn23467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var aj,b,c,ak,al,w,am,x,an,ao,y,z,ap,l,A,n int32
var o,aq,ar,as,B,at,C,au,av,aw,ax,p,ay,az,aA,D int32
var E,aB,F,aC,aD,aE,aF,q,aG,aH,aI,G,aJ,aK,d,aL int32
var aM,f,aN,aO,H,I,J,aP,K,aQ,aR,aS,r,aT,aU,aV int32
var L,N,aW,aX,g,aY,aZ,h,a0,a1,O,P,Q,a2,R,a3 int32
var a4,a5,s,a6,a7,a8,S,a9,ba,bb,bc,T,t,U,bd,be int32
var bf,V,bg,u,bh,W,X,bi,Y,bj,bk,bl,bm,bn,bo,bp int32
var e,Z,aa,ab,ac,i,bq,br,bs,ad,ae,af,bt,ag,v,bu int32
var ah,bv,bw,bx,j,ai,by,bz,bA,bB int32
var k int64
_,_,_,_=aE,aR,a4,bv
aj=m.G0
b=aj-112
m.G0=b
c= *_i32(a,uint32(l0))
ak=int32(*_u8(a,uint32(c)+181))
if ak!=0{goto e
}
al= *_i32(a,uint32(c)+16)
w= *_i32(a,uint32(al)+12)
am=int32(*_u8(a,uint32(w)+77))
*_u8(a,uint32(c)+84)=uint8(am)
x=l0+4
an= *_i32(a,uint32(c)+24)
ao=int32(*_u8(a,uint32(w)+78))
if ao&1==0{goto l
}
m:l= *_i32(a,uint32(c)+20)
if 2<=l{goto n
}
o:if an&1==0{goto p
}
q:av=int32(*_u8(a,uint32(c)+95))
if av==0{goto e
}
aw= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=aw|16
e:ax= *_i32(a,uint32(l0)+40)
if ax!=0{goto b
}
k=0
*_i64(a,uint32(b)+76)=k
*_i64(a,uint32(b)+68)=k
*_i64(a,uint32(b)+60)=k
*_i64(a,uint32(b)+52)=k
*_i32(a,uint32(b)+48)=l0
p=0
if l4==p{d=p
goto f
}
ay=int32(*_u8(a,uint32(l4)))
if ay!=60{goto r
}
aD=118
*_u8(a,uint32(l4))=uint8(aD)
d=p
f:if l5==0{g=d
goto g
}
aL=int32(*_u8(a,uint32(l5)))
if aL==60{goto s
}
f= *_i32(a,uint32(b)+48)
aN= *_i32(a,uint32(f)+228)
aO= *_i32(a,uint32(l5)+24)
H=aN+aO
*_i32(a,uint32(f)+228)=H
*_i32(a,uint32(b)+88)=15644
*_i32(a,uint32(b)+84)=f
*_i32(a,uint32(b)+72)=d& -134254609
I=0
*_i32(a,uint32(b)+96)=I
if d&524288!=0{goto t
}
J=15643
u: *_i32(a,uint32(b)+92)=J
*_i32(a,uint32(b)+108)=b+48
aP= *_i32(a,uint32(f))
K= *_i32(a,uint32(aP)+132)
if K<H{goto v
}
aR=Fn23462(m,b+84,l5)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
r= *_i32(a,uint32(b)+84)
aT= *_i32(a,uint32(r)+228)
aU= *_i32(a,uint32(l5)+24)
*_i32(a,uint32(r)+228)=aT-aU
aV= *_i32(a,uint32(l5)+4)
L= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l5)+4)=aV|L&32784
N=L|d&134254608
*_i32(a,uint32(b)+72)=N
aW= *_i32(a,uint32(b)+68)
if 0<aW{goto b
}
aX= *_i32(a,uint32(r)+40)
if 0<aX{goto b
}
g=N
g:if l6==0{goto h
}
aY=int32(*_u8(a,uint32(l6)))
if aY==60{goto w
}
h= *_i32(a,uint32(b)+48)
a0= *_i32(a,uint32(h)+228)
a1= *_i32(a,uint32(l6)+24)
O=a0+a1
*_i32(a,uint32(h)+228)=O
*_i32(a,uint32(b)+88)=15644
*_i32(a,uint32(b)+84)=h
*_i32(a,uint32(b)+72)=g& -134254609
P=0
*_i32(a,uint32(b)+96)=P
if g&524288!=0{goto x
}
Q=15643
y: *_i32(a,uint32(b)+92)=Q
*_i32(a,uint32(b)+108)=b+48
a2= *_i32(a,uint32(h))
R= *_i32(a,uint32(a2)+132)
if R<O{goto z
}
a4=Fn23462(m,b+84,l6)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
s= *_i32(a,uint32(b)+84)
a6= *_i32(a,uint32(s)+228)
a7= *_i32(a,uint32(l6)+24)
*_i32(a,uint32(s)+228)=a6-a7
a8= *_i32(a,uint32(l6)+4)
S= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l6)+4)=a8|S&32784
*_i32(a,uint32(b)+72)=S|g&134254608
a9= *_i32(a,uint32(b)+68)
if 0<a9{goto b
}
ba= *_i32(a,uint32(s)+40)
if 0<ba{goto b
}
h:if l3==0{goto c
}
bb=int32(*_u8(a,uint32(l3)))
if bb==118{goto A
}
T=0
B:t= *_i32(a,uint32(l0))
U= *_i32(a,uint32(t)+364)
if U==0{goto c
}
bd=int32(*_u8(a,uint32(t)+181))
if bd!=0{goto c
}
be=int32(*_u8(a,uint32(l0)+220))
if be!=0{goto c
}
bf= *_i32(a,uint32(t)+368)
V=0
bg= *_i32(a,uint32(l0)+260)
u=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bf,l1,T,V,V,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if u==1{goto C
}
if u&-3==0{goto D
}
W=1
X=8720278
E:Fn22913(m,l0,X,0)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(l0)+12)=W
b:if l4==0{goto F
}
d:Fn22853(m,c,l4)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
F:if l5!=0{goto G
}
H:if l6!=0{goto I
}
i:m.G0=b+112
return
j: *_i32(a,uint32(l0)+12)=ai
by= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=by+1
goto b
l:y=0
z=Fn23049(m,c,y,x,y)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if z!=0{ai=z
goto j
}
goto m
a:return
n:A=4
n=l<<(uint(A)%32)-A
o=l+1
J:aq= *_i32(a,uint32(c)+16)
ar= *_i32(a,uint32(aq+n))
as=int32(*_u8(a,uint32(ar)+78))
if as&1==0{goto K
}
L:C=o-1
if 2<uint32(C){n=n-16
o=C
goto J
}
goto o
K:B=Fn23049(m,c,o-2,x,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if B!=0{ai=B
goto j
}
goto L
p:au= *_i32(a,uint32(c)+24)
*_i32(a,uint32(c)+24)=au& -2
goto q
M:aE=Fn23462(m,b+84,l4)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
q= *_i32(a,uint32(b)+84)
aG= *_i32(a,uint32(q)+228)
aH= *_i32(a,uint32(l4)+24)
*_i32(a,uint32(q)+228)=aG-aH
aI= *_i32(a,uint32(l4)+4)
G= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l4)+4)=aI|G&32784
aJ= *_i32(a,uint32(b)+68)
if 0<aJ{goto d
}
aK= *_i32(a,uint32(q)+40)
if 0<aK{goto d
}
d=G
goto f
r:az= *_i32(a,uint32(l0)+228)
aA= *_i32(a,uint32(l4)+24)
D=az+aA
*_i32(a,uint32(l0)+228)=D
E=0
*_i32(a,uint32(b)+72)=E
*_i32(a,uint32(b)+96)=E
*_i32(a,uint32(b)+92)=15643
*_i32(a,uint32(b)+88)=15644
*_i32(a,uint32(b)+84)=l0
aB= *_i32(a,uint32(l0))
F= *_i32(a,uint32(aB)+132)
*_i32(a,uint32(b)+108)=b+48
if D<=F{goto M
}
*_i32(a,uint32(b)+32)=F
Fn22913(m,l0,9538071,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto d
s:aM=118
*_u8(a,uint32(l5))=uint8(aM)
g=d
goto g
t:J=I
goto u
v: *_i32(a,uint32(b)+16)=K
Fn22913(m,f,9538071,b+16)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
w:aZ=118
*_u8(a,uint32(l6))=uint8(aZ)
goto h
x:Q=P
goto y
z: *_i32(a,uint32(b))=R
Fn22913(m,h,9538071,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
c:Y= *_i32(a,uint32(l0)+8)
if Y==0{goto N
}
e=Y
O:Z= *_i32(a,uint32(l0)+32)
if 4<=Z{goto P
}
ac= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=ac+4
i=ac+1
Q:Fn23480(m,l0,l4,i)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn23480(m,l0,l5,i+1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn23480(m,l0,l6,i+2)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if e==0{goto b
}
ad=0
ae=i+3
af=int32(*_i16(a,uint32(l2)))
Fn23651(m,l0,ad,ae-af,ae,af,l2,ad)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
ag=base.B2i32(l1==24)
v= *_i32(a,uint32(e)+108)
bu= *_i32(a,uint32(e)+112)
if bu<=v{goto R
}
*_i32(a,uint32(e)+108)=v+1
bx= *_i32(a,uint32(e)+104)
j=bx+v*20
*_i32(a,uint32(j)+16)=0
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+4)=ag
*_i32(a,uint32(j))=168
goto b
A:bc= *_i32(a,uint32(l3)+8)
T=bc
goto B
D:if u!=0{goto b
}
goto c
C:W=23
X=9021922
goto E
N:bj= *_i32(a,uint32(l0)+120)
if bj!=0{goto k
}
bk= *_i32(a,uint32(l0))
bl=int32(*_u8(a,uint32(bk)+80))
if bl&8!=0{goto k
}
bm=int32(*_u16(a,uint32(l0)+27))
bn=bm|128
*_u16(a,uint32(l0)+27)=uint16(bn)
k:bo=Fn23043(m,l0)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
e=bo
goto O
P:aa=4
*_i32(a,uint32(l0)+32)=Z-aa
ab= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ab+aa
i=ab
goto Q
R:ah=0
bv=Fn23055(m,e,168,ag,ah,ah)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto b
G:Fn22853(m,c,l5)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto H
I:Fn22853(m,c,l6)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto i
goto i
}
func Fn24350(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var ad,ae,af,b,ag,ah,c,ai,y,z,A,aj,ak,al,e,am int32
var an,B,ao,ap,aq,C,ar,as,at,au,av,aw,ax,ay,az,aA int32
var aB,aC,D,i,aD,aE,E,aF,aG,aH,aI,aJ,aK,q,F,G int32
var aL,f,aM,H,aN,aO,aP,aQ,aR,aS,aT,aU,I,J,aV,aW int32
var K,r,L,s,aX,N,aY,aZ,a0,O,a1,a2,a3,a4,a5,a6 int32
var P,a7,a8,a9,ba,bb,bc,Q,R,bd,be,S,bf,T,bg,g int32
var bh,U,bi,bj,bk,bl,t,l,u,bm,n,bn,bo,bp,j,o int32
var bq,br,v,V,W,h,k,w,bs,X,Y,Z,aa,bt,bu,bv int32
var bw,ab,x,p,bx,by,bz,bA,bB,bC,ac,bD,bE,bF,bG,bH int32
var bI,bJ,bK,d int32
var bL,bM int64
_,_,_=bn,bv,bB
ad=m.G0
ae=m.G4
if ad-ae<65536{goto o
}
af=m.G0
b=af-384
m.G0=b
ag=int32(*_u8(a,uint32(l0)+17))
if ag&1!=0{goto p
}
c= *_i32(a,uint32(l0)+8)
ai=0
*_u8(a,uint32(l2))=uint8(ai)
y= -1
z= *_i32(a,uint32(c)+160)
if z==y{goto q
}
q=7
F=z
r:G=Fn24986(m,y,F,0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
switch G{case 0:goto s
default:case 2:goto t
}
aS= *_i32(a,uint32(l0)+12)
aT=int32(*_u8(a,uint32(aS)+441))
if aT&128==0{goto u
}
t:aU= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b)+112)=0
I=4
*_i32(a,uint32(b)+376)=I
J=b+112
aV=Fn14029(m,aU,2147483647,I,J,b+376)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto v
}
K=J
w:r= *_i32(a,uint32(K))
*_i32(a,uint32(c)+312)=r
if r!=0{goto x
}
L=0
y:if L!=0{l=q
goto h
}
s=l1+1096
Fn25425(m,s)
a=m.M
bL= *_i64(a,uint32(s)+8)
*_i64(a,uint32(c)+288)=bL
bM= *_i64(a,uint32(s))
*_i64(a,uint32(c)+280)=bM
Fn24352(m,l0,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
N=1
*_u8(a,uint32(l2))=uint8(N)
aY=int32(*_u8(a,uint32(l0)+17))
aZ=aY|N
*_u8(a,uint32(l0)+17)=uint8(aZ)
if l1==0{goto z
}
a0=int32(*_u8(a,uint32(l1)+1075))
if a0&64==0{goto A
}
O= *_i32(a,uint32(l1)+2064)
if O==0{goto l
}
a1= *_i32(a,uint32(O)+4)
if 0<a1{goto l
}
d=0
b:m.G0=b+384
return d
o:base.Wasm_trap_unreachable()
for{}
p:ah=1
*_u8(a,uint32(l2))=uint8(ah)
d=0
goto b
i:Fn24352(m,l0,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
n= *_i32(a,uint32(c)+312)
if n!=0{goto B
}
base.MemoryCopy(m,b+112,int32(9048719),int32(11))
bp=0
*_u8(a,uint32(b+123))=uint8(bp)
C:j= *_i32(a,uint32(c)+160)
if j!= -1{goto D
}
E:if l1==0{goto j
}
bC=int32(*_u8(a,uint32(l1)+1075))
if bC&64==0{goto j
}
ac= *_i32(a,uint32(l1)+2064)
if ac!=0{goto F
}
m:bE=int32(*_u16(a,uint32(c)+256))
bF=int32(*_u16(a,uint32(c)+258))
bG= *_i32(a,uint32(c)+312)
bH=Fn25408(m,bG,b+112,256)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
*_i32(a,uint32(b+16))=bH
*_i32(a,uint32(b)+12)=bF
*_i32(a,uint32(b)+8)=c+210
*_i32(a,uint32(b)+4)=bE
*_i32(a,uint32(b))=c+164
Fn24489(m,l1,8629529,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
j:bK=0
*_u8(a,uint32(l2))=uint8(bK)
d=u
goto b
h:if l!=0{u=l
goto i
}
d=0
goto b
G: *_i32(a,uint32(c)+312)=i
T=0
bg=m.G0
g=bg-272
m.G0=g
if i==6{t=T
goto n
}
if i==26{t=T
goto n
}
if l1==0{goto k
}
bh=int32(*_u8(a,uint32(l1)+1075))
if bh&64==0{goto k
}
U= *_i32(a,uint32(l1)+2064)
if U!=0{goto H
}
I:bj=Fn25408(m,i,g+16,256)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(g)+4)=bj
*_i32(a,uint32(g))=c+164
Fn24489(m,l1,8622999,g)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
k: *_i32(a,uint32(l1)+1620)=i
t=7
n:m.G0=g+272
l=t
goto h
u:if G&4==0{l=q
goto h
}
if l1==0{goto d
}
a6=int32(*_u8(a,uint32(l1)+1075))
if a6&64==0{goto d
}
P= *_i32(a,uint32(l1)+2064)
if P!=0{goto J
}
K:a8= *_i32(a,uint32(l0))
a9= *_i32(a,uint32(a8)+8)
if a9<=0{goto d
}
ba= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b)+32)=ba
Fn24491(m,l1,l0,9093854,b+32)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d:bc= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b)+112)=0
Q=4
*_i32(a,uint32(b)+376)=Q
R=b+112
bd=Fn14029(m,bc,2147483647,Q,R,b+376)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
if bd!=0{goto L
}
S=R
M:bf= *_i32(a,uint32(S))
*_i32(a,uint32(c)+312)=bf
u=7
goto i
s:f=0
if l1==f{d=f
goto b
}
aM=int32(*_u8(a,uint32(l1)+1075))
if aM&64==0{d=f
goto b
}
H= *_i32(a,uint32(l1)+2064)
if H!=0{goto N
}
O:aO= *_i32(a,uint32(l0))
aP= *_i32(a,uint32(aO)+8)
if aP<=0{d=f
goto b
}
aQ= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b)+64)=aQ
Fn24491(m,l1,l0,9093827,b- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
d=f
goto b
q:A=Fn24351(m,l0,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if A!=0{u=A
goto i
}
ak=int32(*_u8(a,uint32(l0)+17))
if ak&1!=0{goto P
}
e= *_i32(a,uint32(l0)+8)
am= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(am)+440)
*_i32(a,uint32(b)+112)=1
B= *_i32(a,uint32(e)+160)
if an&32768!=0{goto Q
}
aA= *_i32(a,uint32(e)+28)
aB=Fn14018(m,B,e+32,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
D=aB
R:i= *(*int32)(unsafe.Add(a,_consts[23]))
Fn24352(m,l0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if l1==0{goto e
}
aE=int32(*_u8(a,uint32(l1)+1075))
if aE&64==0{goto e
}
E= *_i32(a,uint32(l1)+2064)
if E!=0{goto S
}
T:aG= *_i32(a,uint32(l0))
aH= *_i32(a,uint32(aG)+8)
if aH<=0{goto e
}
aI=int32(*_u16(a,uint32(c)+258))
*_i32(a,uint32(b)+84)=aI
*_i32(a,uint32(b)+80)=c+210
Fn24491(m,l1,l0,9490530,b+80)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e:if D== -1{goto G
}
aK= *_i32(a,uint32(c)+160)
q=0
F=aK
goto r
a:return 0
P:al=1
*_u8(a,uint32(l2))=uint8(al)
d=0
goto b
Q:ao=Fn14030(m,B,6,30,b+112,4)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if l1==0{goto c
}
if 0<=ao{goto c
}
aq=int32(*_u8(a,uint32(l1)+1075))
if aq&64==0{goto c
}
C= *_i32(a,uint32(l1)+2064)
if C!=0{goto U
}
V:as= *_i32(a,uint32(l0))
at= *_i32(a,uint32(as)+8)
if at<=0{goto c
}
au= *_i32(a,uint32(e)+160)
*_i32(a,uint32(b)+96)=au
Fn24491(m,l1,l0,9102252,b+96)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c:aw= *_i32(a,uint32(e)+160)
ax= *_i32(a,uint32(e)+28)
ay=Fn14018(m,aw,e+32,ax)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
D=ay
goto R
U:ar= *_i32(a,uint32(C)+4)
if ar<=0{goto c
}
goto V
S:aF= *_i32(a,uint32(E)+4)
if aF<=0{goto e
}
goto T
N:aN= *_i32(a,uint32(H)+4)
if aN<=0{d=f
goto b
}
goto O
v:K=28254668
goto w
x:L=base.B2i32(r!=30)
goto y
z:d=0
goto b
A:d=0
goto b
l:a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(a2)+8)
if a3<=0{goto W
}
a4= *_i32(a,uint32(c)+160)
*_i32(a,uint32(b)+48)=a4
Fn24491(m,l1,l0,9093881,b+48)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
d=0
goto b
W:d=0
goto b
J:a7= *_i32(a,uint32(P)+4)
if a7<=0{goto d
}
goto K
L:S=28254668
goto M
H:bi= *_i32(a,uint32(U)+4)
if bi<=0{goto k
}
goto I
B: *(*int32)(unsafe.Add(a,_consts[23]))=n
*_i32(a,uint32(l1)+1620)=n
bn=Fn25408(m,n,b+112,256)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
goto C
D:o= *_i32(a,uint32(l0)+12)
if o!=0{goto X
}
Y:bB=Fn14042(m,j)
a=m.M
Z: *_i32(a,uint32(c)+160)= -1
goto E
X:bq= *_i32(a,uint32(o)+264)
if bq!=0{goto aa
}
Fn24762(m,l1,j)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
goto Y
aa:Fn24762(m,l1,j)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
v=b+376
V=0
W=16386
*_u16(a,uint32(v)+4)=uint16(V)
if l1==0{goto f
}
h= *_i32(a,uint32(l1)+20)
if h==0{goto f
}
k=int32(*_u16(a,uint32(h)+84))
if k==0{goto ab
}
w=k<<1
ac:bs=int32(*_u16(a,uint32(w+(h+84))))
if W==bs{goto f
}
X=w-2
if X!=0{w=X
goto ac
}
if 14<uint32(k){goto f
}
Y=k
ad:Z=1
*_u16(a,uint32(h+Y<<(uint(Z)%32))+86)=uint16(W)
*_i32(a,uint32(v))=h
aa=k+Z
*_u16(a,uint32(h)+84)=uint16(aa)
*_u16(a,uint32(v)+4)=uint16(aa)
f:bt= *_i32(a,uint32(o)+268)
bu= *_i32(a,uint32(o)+264)
bv=m.T0[bu].(func(*base.Module,int32,int32)int32)(m,bt,j)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
ab=b+376
x=int32(*_u16(a,uint32(ab)+4))
if x==0{goto g
}
p= *_i32(a,uint32(ab))
if p==0{goto g
}
bx= *_i32(a,uint32(p))
if bx!=764702{goto g
}
by=int32(*_u16(a,uint32(p)+84))
if uint32(by)<uint32(x){goto g
}
bz=x-1
*_u16(a,uint32(p)+84)=uint16(bz)
g:goto Z
ab:Y=V
goto ad
F:bD= *_i32(a,uint32(ac)+4)
if bD<=0{goto j
}
goto m
goto m
}
func Fn25123(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aM,b,c,aN,u,v,aO,aP,aQ,aR,w,aS,aT,aU,aV,aW int32
var aX,aY,x,aZ,a0,y,z,a1,A,a2,B,C,D,a3,a4,a5 int32
var a6,a7,E,F,a8,a9,f,ba,bb,bc,bd,be,bf,bg,G,H int32
var bh,I,J,K,L,N,bi,g,bj,bk,bl,O,h,P,bm,Q int32
var R,S,T,U,bn,i,bo,bp,bq,V,j,W,br,X,Y,Z int32
var aa,ab,bs,k,bt,bu,bv,ac,l,ad,bw,ae,af,ag,ah,ai int32
var bx,n,by,bz,bA,aj,o,ak,bB,al,am,an,ao,ap,bC,p int32
var aq,q,ar,bD,as,at,au,av,aw,bE,r,bF,s,bG,ax,bH int32
var bI,ay,bJ,bK,bL,bM,bN,bO,bP,bQ,az,aA,bR,bS,aB,bT int32
var bU,bV,aC,bW,bX,aD,bY,bZ,b0,b1,aE,b2,b3,aF,b4,b5 int32
var b6,b7,aG,b8,b9,aH,ca,cb,cc,cd,ce,cf,cg,ch,e,ci int32
var aI,cj,ck,cl,d int32
var t,aJ,aK,aL int64
_,_,_,_,_=bf,bk,bp,bu,bz
aM=m.G0
b=aM-480
m.G0=b
c= *_i32(a,uint32(l0)+280)
aN= *_i32(a,uint32(l0)+264)
switch aN{case 0:goto s
case 1:goto t
case 2:goto u
case 3:goto v
default:}
*_i32(a,uint32(b))=8648302
Fn24486(m,c,8635152,b)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
c:d=71
b:m.G0=b+480
return d
v:e=0
if c==e{d=e
goto b
}
ci=int32(*_u8(a,uint32(c)+1075))
if ci&64==0{d=e
goto b
}
aI= *_i32(a,uint32(c)+2064)
if aI!=0{goto w
}
e: *_i32(a,uint32(b)+192)=9070891
Fn24489(m,c,8635152,b+192)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
d=e
goto b
u:cg=Fn25131(m,l0,l1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
d=cg
goto b
t:ce=Fn25132(m,l0,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
d=ce
goto b
s:u= *_i32(a,uint32(c)+2164)
switch l1{case 0,7:goto x
default:case 3:goto y
case 4:goto z
case 5:goto A
case 6:goto B
}
Fn24486(m,c,8647350,0)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
goto c
A: *_i32(a,uint32(l0)+264)=3
d=0
goto b
y:b7=int32(*_u8(a,uint32(c)+1075))
if b7&64==0{goto f
}
aG= *_i32(a,uint32(c)+2064)
if aG!=0{goto C
}
D: *_i32(a,uint32(b)+176)=8879183
Fn24489(m,c,8635152,b+176)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
f: *_i32(a,uint32(l0)+264)=1
aH=Fn25128(m,l0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if aH!=0{d=aH
goto b
}
cb=Fn25132(m,l0,3)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
d=cb
goto b
z:b1=int32(*_u8(a,uint32(c)+1075))
if b1&64==0{goto g
}
aE= *_i32(a,uint32(c)+2064)
if aE!=0{goto E
}
F: *_i32(a,uint32(b)+160)=8500361
Fn24489(m,c,8635152,b+160)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
g: *_i32(a,uint32(l0)+264)=2
aF=Fn25128(m,l0)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if aF!=0{d=aF
goto b
}
b5=Fn25131(m,l0,4)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
d=b5
goto b
B:bQ= *_i32(a,uint32(c)+1072)
az=bQ&1073741824
if u&65536!=0{goto G
}
if az==0{goto h
}
aC= *_i32(a,uint32(c)+2064)
if aC!=0{goto H
}
I: *_i32(a,uint32(b)+128)=8879183
Fn24489(m,c,8635152,b+128)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
h: *_i32(a,uint32(l0)+264)=1
aD=Fn25128(m,l0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
if aD!=0{d=aD
goto b
}
bZ=Fn25132(m,l0,6)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
d=bZ
goto b
x:v= *_i32(a,uint32(l0)+288)
*_i32(a,uint32(l0)+288)=v+1
aO= *_i32(a,uint32(l0)+296)
if aO<=v{goto J
}
aP= *_i32(a,uint32(c)+2164)
aQ= *_i32(a,uint32(l0)+260)
aR=0
*_u8(a,uint32(aQ))=uint8(aR)
w= *_i32(a,uint32(l0)+260)
if aP&65536!=0{goto K
}
aX=1
*_u8(a,uint32(w)+1)=uint8(aX)
i:aY= *_i32(a,uint32(l0)+280)
x= *_i32(a,uint32(aY)+1952)
aZ=int32(*_u8(a,uint32(x)+1))
if aZ==0{goto L
}
y=0
z=Fn24527(m,x+1,y,b+472,y,4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if z!=0{d=z
goto b
}
A= *_i32(a,uint32(b)+472)
a2=Fn37997(m,A)
a=m.M
B=u&8192
if B!=0{goto M
}
C=9
N:D= *_i32(a,uint32(l0)+324)
if uint32(D)<uint32(a2+C){goto O
}
a7= *_i32(a,uint32(l0)+260)
*_i32(a,uint32(b)+124)=0
if B!=0{goto P
}
E=8506047
Q: *_i32(a,uint32(b)+120)=E
*_i32(a,uint32(b)+116)=0
*_i32(a,uint32(b)+112)=A
F=2
a8=Fn24725(m,a7+F,D,9135808,b+112)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
f=a8+2
*_i32(a,uint32(b)+476)=f
ba= *_i32(a,uint32(b)+472)
bb= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[bb].(func(*base.Module,int32))(m,ba)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
bd=int32(*_u8(a,uint32(c)+1072))
if bd&32!=0{goto j
}
be=int32(*_u8(a,uint32(c)+2166))
if be&1!=0{goto R
}
aL=0
S: *_i64(a,uint32(b)+96)=aL
bf=Fn24725(m,b+208,64,9012999,b+96)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
G=b+476
H=8869377
bh= *_i32(a,uint32(l0)+260)
I=Fn37997(m,H)
a=m.M
J=71
K= *_i32(a,uint32(l0)+324)
if uint32(K)<=uint32(f){g=J
goto k
}
L=I+1
N=K-f
if uint32(N)<uint32(L){g=J
goto k
}
Fn25403(m,f+bh,N,H,I)
a=m.M
bi= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bi+L
g=0
k:if g!=0{goto T
}
O=b+476
h= *_i32(a,uint32(b)+476)
P=b+208
bm= *_i32(a,uint32(l0)+260)
Q=Fn37997(m,P)
a=m.M
R=71
S= *_i32(a,uint32(l0)+324)
if uint32(S)<=uint32(h){i=R
goto l
}
T=Q+1
U=S-h
if uint32(U)<uint32(T){i=R
goto l
}
Fn25403(m,h+bm,U,P,Q)
a=m.M
bn= *_i32(a,uint32(O))
*_i32(a,uint32(O))=bn+T
i=0
l:bo= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+64)=bo
bp=Fn24725(m,b+208,64,8447544,b- -64)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if i!=0{goto m
}
V=b+476
j= *_i32(a,uint32(b)+476)
W=8869383
br= *_i32(a,uint32(l0)+260)
X=Fn37997(m,W)
a=m.M
Y=71
Z= *_i32(a,uint32(l0)+324)
if uint32(Z)<=uint32(j){k=Y
goto n
}
aa=X+1
ab=Z-j
if uint32(ab)<uint32(aa){k=Y
goto n
}
Fn25403(m,j+br,ab,W,X)
a=m.M
bs= *_i32(a,uint32(V))
*_i32(a,uint32(V))=bs+aa
k=0
n:if k==0{goto U
}
m:bt= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(b)+48)=bt
bu=Fn24725(m,b+208,64,9106399,b+48)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
d:Fn24486(m,c,8561540,0)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
goto c
J: *_i32(a,uint32(l0)+264)=3
*_i32(a,uint32(l0)+272)= -98
d=0
goto b
K:aS=2
*_u8(a,uint32(w)+1)=uint8(aS)
t= *_i64(a,uint32(c)+1928)
if t== -1{goto i
}
if 0<=t{goto V
}
*_i64(a,uint32(c)+1128)=0
aV=int32(*_u8(a,uint32(c)+1564))
aW=aV& -3
*_u8(a,uint32(c)+1564)=uint8(aW)
W:goto i
V: *_i64(a,uint32(c)+1128)=t
aT=int32(*_u8(a,uint32(c)+1564))
aU=aT|2
*_u8(a,uint32(c)+1564)=uint8(aU)
goto W
L:Fn24486(m,c,8934935,0)
a=m.M
a0=m.ExcPending
if a0==0{goto c
}
a:return 0
M:C=12
goto N
O:Fn24486(m,c,8842173,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4= *_i32(a,uint32(b)+472)
a5= *(*int32)(unsafe.Add(a,_consts[118]))
m.T0[a5].(func(*base.Module,int32))(m,a4)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto c
P:E=8817512
goto Q
j:s=Fn24335(m,c)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if s==0{d=F
goto b
}
ax=0
bH= *_i32(a,uint32(l0)+284)
bI= *_i32(a,uint32(l0)+260)
ay= *_i32(a,uint32(b)+476)
bJ= *_i32(a,uint32(s)+12)
bK=Fn14039(m,bH,bI,ay,ax,s+16,bJ)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if bK==ay{d=ax
goto b
}
bM= *(*int32)(unsafe.Add(a,_consts[23]))
bN=Fn25408(m,bM,b+208,256)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
*_i32(a,uint32(b)+16)=bN
Fn24486(m,c,8635152,b+16)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
d=55
goto b
R:aJ= *_i64(a,uint32(c)+1928)
if aJ!= -1{goto X
}
aK=0
Y:aL=aK
goto S
X:aK=aJ
goto Y
U:ac=b+476
l= *_i32(a,uint32(b)+476)
ad=b+208
bw= *_i32(a,uint32(l0)+260)
ae=Fn37997(m,ad)
a=m.M
af=71
ag= *_i32(a,uint32(l0)+324)
if uint32(ag)<=uint32(l){n=af
goto o
}
ah=ae+1
ai=ag-l
if uint32(ai)<uint32(ah){n=af
goto o
}
Fn25403(m,l+bw,ai,ad,ae)
a=m.M
bx= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=bx+ah
n=0
o:by= *_i32(a,uint32(l0)+292)
*_i32(a,uint32(b)+32)=by
bz=Fn24725(m,b+208,64,9106399,b+32)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if n!=0{goto d
}
aj=b+476
o= *_i32(a,uint32(b)+476)
ak=8453565
bB= *_i32(a,uint32(l0)+260)
al=Fn37997(m,ak)
a=m.M
am=71
an= *_i32(a,uint32(l0)+324)
if uint32(an)<=uint32(o){p=am
goto p
}
ao=al+1
ap=an-o
if uint32(ap)<uint32(ao){p=am
goto p
}
Fn25403(m,o+bB,ap,ak,al)
a=m.M
bC= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=bC+ao
p=0
p:if p!=0{goto d
}
aq=b+476
q= *_i32(a,uint32(b)+476)
ar=b+208
bD= *_i32(a,uint32(l0)+260)
as=Fn37997(m,ar)
a=m.M
at=71
au= *_i32(a,uint32(l0)+324)
if uint32(au)<=uint32(q){r=at
goto q
}
av=as+1
aw=au-q
if uint32(aw)<uint32(av){r=at
goto q
}
Fn25403(m,q+bD,aw,ar,as)
a=m.M
bE= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=bE+av
r=0
q:if r==0{goto j
}
goto d
T:bj= *_i32(a,uint32(l0)+328)
*_i32(a,uint32(b)+80)=bj
bk=Fn24725(m,b+208,64,8447544,b+80)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto m
G:if az==0{goto r
}
aA= *_i32(a,uint32(c)+2064)
if aA!=0{goto Z
}
aa: *_i32(a,uint32(b)+144)=8500361
Fn24489(m,c,8635152,b+144)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
r: *_i32(a,uint32(l0)+264)=2
aB=Fn25128(m,l0)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if aB!=0{d=aB
goto b
}
bU=Fn25131(m,l0,6)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
d=bU
goto b
Z:bR= *_i32(a,uint32(aA)+4)
if bR<=0{goto r
}
goto aa
H:bW= *_i32(a,uint32(aC)+4)
if bW<=0{goto h
}
goto I
E:b2= *_i32(a,uint32(aE)+4)
if b2<=0{goto g
}
goto F
C:b8= *_i32(a,uint32(aG)+4)
if b8<=0{goto f
}
goto D
w:cj= *_i32(a,uint32(aI)+4)
if cj<=0{d=e
goto b
}
goto e
goto e
}
func Fn29329(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32,l17 int32,l18 int32,l19 int32,l20 int32,l21 int32,l22 int32,l23 int32){a:=m.M
var h,b,bG,ah,bH,bI,ai,p,aj,ak,al,bJ,am,an,k,q int32
var y,z,bK,bL,ao,ap,r,bM,aq,ar,bN,as,at,au,A,B int32
var c,av,aw,bO,ax,ay,az,aA,bP,C,D,E,aB,aC,F,aD int32
var aE,bQ,G,H,I,aF,aG,i,aH,aI,aJ,aK,aL,aM,J,aN int32
var e,aO,aP,aQ,bR,aR,aS,aT,bS,aU,aV,aW,aX,bT,bU,f int32
var j,aY,aZ,a0,a1,a2,l,a3,a4,bV,bW,a5,bX,a6,a7,K int32
var s,L,bY,bZ,a8,a9,ba,bb,d,t,bc,bd,N,be,O,u int32
var P,bf,Q,R,bg,b0,bh,b1,b2,b3,bi,b4,bj,b5,S,b6 int32
var b7,b8,T,b9,ca,cb,U,bk,bl,cc,cd,ce,cf,bm,V,cg int32
var ch,bn,W,X,ci,cj,ck,cl,Y,cm,cn,bo,Z,co,cp,cq int32
var cr,aa,bp,bq,br,bs,bt,bu,cs,ab,ct,bv,ac,cu,cv,n int32
var ad,ae,af,ag,v,g,bw,bx,by,w,x,cw,bz,cx,cy,cz int32
var cA,cB,cC,bA,cD,bB,bC,bD,bE,cE,cF,cG int32
var bF,cH,cI,cJ,cK,o,cL,cM,cN int64
_=bM
h=m.G0
b=h+ -64
m.G0=b
if l22!=0{goto n
}
o:ah=1
bH= *_i32(a,uint32(l0)+uint32(_consts[119]))
bI= *_i32(a,uint32(bH)+72)
ai=0
if l9<=ai{goto e
}
p=ai
p:if l7*ah<=p{goto e
}
aj=1
ak=l6+p<<(uint(aj)%32)
al=int32(*_i16(a,uint32(ak)))
bJ=int32(*_u16(a,uint32(l8)))
am=al-bJ
an=am>>31
k=am^an-an
q=aj
y=0
z=l8+2
q:if l9==q{goto r
}
bL=int32(*_u16(a,uint32(z)))
ao=al-bL
ap=ao>>31
r=ao^ap-ap
bM=base.B2i32(uint32(r)<uint32(k))
if uint32(r)<uint32(k){goto s
}
aq=k
t:if uint32(r)<uint32(k){goto u
}
ar=y
v:k=aq
q=q+1
y=ar
z=z+2
goto q
n:bG=0
*_u8(a,uint32(l22))=uint8(bG)
goto o
w:Fn37972(m,l6,l7,2,18763)
a=m.M
bN=m.ExcPending
if bN!=0{goto c
}
as=1
if l7<=as{goto x
}
at=l7
y:au=1
A=at-au
B=l6
c=au
z:if A!=0{goto A
}
if c<2{goto a
}
az=l2+82
aA= *_i32(a,uint32(l0)+uint32(_consts[119]))
bP=int32(*_u8(a,uint32(aA)+76))
if bP==0{goto B
}
bQ= *_i32(a,uint32(aA)+72)
G=az
H=l6
I=c
C:if I==0{goto f
}
aF=int32(*_i16(a,uint32(H)))
aG=0
if aG<aF{goto D
}
i=aG
E:switch bQ-10{case 0:goto F
default:case 2:goto G
}
aH=255
if uint32(aH)<=uint32(i){goto H
}
aI=i
I:J=aI
g: *_u16(a,uint32(G))=uint16(J)
aN=2
G=G+aN
H=H+aN
I=I-1
goto C
e:goto w
r:if k<=int32(4)<<(uint(bI-8)%32){goto J
}
K:p=ah+p
goto p
J:bK=int32(*_u16(a,uint32(l8+y<<1)))
*_u16(a,uint32(ak))=uint16(bK)
goto K
s:aq=r
goto t
u:ar=q
goto v
c:return
x:at=as
goto y
A:av=B+2
aw=int32(*_u16(a,uint32(av)))
bO=int32(*_u16(a,uint32(B)))
if aw!=bO{goto L
}
ay=c
M:A=A-1
B=av
c=ay
goto z
L:ax=1
*_u16(a,uint32(l6+c<<(uint(ax)%32)))=uint16(aw)
ay=c+ax
goto M
a:m.G0=b- -64
return
f: *_u8(a,uint32(l2)+130)=uint8(c)
e= *_i32(a,uint32(l1)+352)
aO=l1+224
aP=h+ -20
aQ=h+ -24
bR= *_i32(a,uint32(aO)+24)
aR= *_i32(a,uint32(l1)+uint32(_consts[120]))
aS= *_i32(a,uint32(l1)+uint32(_consts[121]))
aT=int32(*_u8(a,uint32(l3)+uint32(_consts[122])))
bS= *_i32(a,uint32(aO)+20)
aU=0
*_i32(a,uint32(h+-12))=aU+int32(uint32(aT)>>(uint(bS)%32))
aV=int32(*_u8(a,uint32(l3)+uint32(_consts[123])))
aW=0
*_i32(a,uint32(h+-16))=aW+int32(uint32(aV)>>(uint(bR)%32))
aX=l1+240
if aP!=0{goto N
}
O:if aQ!=0{goto P
}
Q:f= *_i32(a,uint32(b)+40)
j= *_i32(a,uint32(b)+44)
aY=f*j
aZ=0
if aZ<aY{goto R
}
a0=aZ
S:a1=1
if c<=a1{goto T
}
a2=c
U:l=0
V:if l!=a0{goto W
}
d= *_i32(a,uint32(b)+52)
t= *_i32(a,uint32(b)+48)
if base.B2i32(f==d)&base.B2i32(j==t)!=0{goto h
}
bc=0
bd=d-f
N=j-1
be=d*N
O=N
u=e+be
P=e+f*N
X:if O<0{goto Y
}
if f!=0{goto Z
}
aa:if bd!=0{goto ab
}
ac:O=O-1
u=u+(bc-d)
P=P+(bc-f)
goto X
B:C=az
D=l6
E=c
ad:if E==0{goto f
}
aB=int32(*_i16(a,uint32(D)))
aC=0
if aC<aB{goto ae
}
F=aC
af:if 255<=F{goto ag
}
aD=F
ah: *_u16(a,uint32(C))=uint16(aD)
aE=2
C=C+aE
D=D+aE
E=E-1
goto ad
ae:F=aB
goto af
ag:aD=255
goto ah
D:i=aF
goto E
G:aL=4095
if uint32(aL)<=uint32(i){goto ai
}
aM=i
aj:J=aM
goto g
F:aJ=1023
if uint32(aJ)<=uint32(i){goto ak
}
aK=i
al:J=aK
goto g
H:aI=aH
goto I
ak:aK=aJ
goto al
ai:aM=aL
goto aj
N:bT= *_i32(a,uint32(aX)+8)
*_i32(a,uint32(aP))=(aR&(aR>>31)>>3+aV)>>(uint(bT)%32)+aW
goto O
P:bU= *_i32(a,uint32(aX)+4)
*_i32(a,uint32(aQ))=(aS&(aS>>31)>>3+aT)>>(uint(bU)%32)+aU
goto Q
R:a0=aY
goto S
T:a2=a1
goto U
W:a3=1
a4=l5+l<<(uint(a3)%32)
bV=int32(*_i16(a,uint32(a4)))
bW=int32(*_i16(a,uint32(l6)))
a5=e+l
bX=0
*_u8(a,uint32(a5))=uint8(bX)
a6=bV-bW
a7=a6>>31
K=l6+2
s=a3
L=a6^a7-a7
am:if s==a2{goto an
}
bY=int32(*_i16(a,uint32(a4)))
bZ=int32(*_i16(a,uint32(K)))
a8=bY-bZ
a9=a8>>31
ba=a8^a9-a9
if uint32(ba)<uint32(L){goto ao
}
bb=L
ap:K=K+2
s=s+1
L=bb
goto am
an:l=l+1
goto V
ao: *_u8(a,uint32(a5))=uint8(s)
bb=ba
goto ap
aq:if l10!=0{goto ar
}
cI= *_i64(a,uint32(l13))
Fn29740(m,l0,l1,b,l3,cI)
a=m.M
b4=m.ExcPending
if b4!=0{goto c
}
bj= *_i32(a,uint32(b))
if bj==2147483647{goto a
}
b5=Fn29333(m,l0,l1,l2,l3,l4,l23)
a=m.M
S=b5+bj
as:cJ= *_i64(a,uint32(b)+8)
cK=int64(*_i32(a,uint32(l1)+uint32(_consts[124])))
o=cJ<<7+(cK*base.I64_extend_i32_s(S)+256)>>9
b6=int32(*_u16(a,uint32(l2)+155))
b7= *_i32(a,uint32(l1+b6&7<<2)+uint32(_consts[125]))
if b7!=0{goto i
}
b8=int32(*_u8(a,uint32(l2)))
if b8==0{goto i
}
T=0
if l3==T{ab=T
goto j
}
b9=int32(*_u8(a,uint32(l1)+uint32(_consts[126])))
if b9!=2{ab=T
goto j
}
ca=int32(*_u8(a,uint32(l3)+uint32(_consts[127])))
cb=int32(*_u8(a,uint32(l2)+133))
U=ca*60+l1+31764
bk=l3+25390512
at:bl=int32(*_u8(a,uint32(bk)))
if bl!=cb{goto au
}
cc= *_i32(a,uint32(l1)+uint32(_consts[128]))
cd= *_i32(a,uint32(cc))
ce=int32(*_u8(a,uint32(cd)))
cf=int32(*_u8(a,uint32(ce)+uint32(_consts[129])))
bm=cf<<2
V=int32(*_u8(a,uint32(l1)+uint32(_consts[130])))
cg= *_i32(a,uint32(l1)+uint32(_consts[131]))
ch= *_i32(a,uint32(l1)+uint32(_consts[132]))
bn=int32(*_u8(a,uint32(ch)))
W=int32(*_u8(a,uint32(l1)+uint32(_consts[133])))
if W!=1{Y=bn
goto k
}
X= *_i32(a,uint32(l1)+uint32(_consts[134]))
ci=int32(*_u8(a,uint32(X)+155))
if ci&128==0{goto av
}
aw:ck=int32(*_u8(a,uint32(X)))
cl=int32(*_u8(a,uint32(ck)+uint32(_consts[122])))
Y=cl
k:cm= *_i32(a,uint32(bm)+uint32(_consts[135]))
cn= *_i32(a,uint32(bm)+uint32(_consts[136]))
bo=int32(*_u8(a,uint32(cg)))
if V&1==0{aa=bo
goto l
}
Z= *_i32(a,uint32(l1)+uint32(_consts[137]))
co=int32(*_u8(a,uint32(Z)+155))
if co&128==0{goto ax
}
ay:cq=int32(*_u8(a,uint32(Z)))
cr=int32(*_u8(a,uint32(cq)+uint32(_consts[123])))
aa=cr
l:bp=255
bq=base.B2i32(cm<=aa&bp)
br=base.B2i32(cn<=Y&bp)
if V&1!=0{goto az
}
bs=0
aA:if W!=0{goto aB
}
bt=bs
aC:if V&W!=0{goto aD
}
bu=bt
aE:cs= *_i32(a,uint32(U+bu*20))
ab=cs
j:ct= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ct-ab
i:if o==9223372036854775807{goto b
}
bv=int32(*_u8(a,uint32(l0)+uint32(_consts[138])))
if bv==0{goto b
}
ac= *_i32(a,uint32(l1)+uint32(_consts[139]))
cu=int32(*_u8(a,uint32(l0)+uint32(_consts[140])))
if cu&253!=0{goto aF
}
aG:n= *_i32(a,uint32(bv<<2)+uint32(_consts[141]))
ad= *_i32(a,uint32(l1)+uint32(_consts[142]))
if ad==0{goto aH
}
ae=0
if ae<ad{goto aI
}
af=ae
aJ:ag=ac+200
v=ae
aK:if v!=af{goto aL
}
g=af
aM:if n==g{goto b
}
if n-1<=g{w=g
goto d
}
bw=(n+(g^ -1))*16608
if bw==0{w=g
goto d
}
bx=16608
by=ac+g*bx
base.MemoryCopy(m,by+bx,by,bw)
w=g
d:x=ac+w*16608
base.MemoryCopy(m,x,l2,int32(160))
cw=156
*_u8(a,uint32(x)+uint32(_consts[143]))=uint8(cw)
*_i64(a,uint32(x)+200)=o
if e==0{goto m
}
bz=l1+224
cx= *_i32(a,uint32(bz)+24)
cy=int32(*_u8(a,uint32(l3)+uint32(_consts[122])))
cz= *_i32(a,uint32(bz)+20)
*_i32(a,uint32(h+-4))=0+int32(uint32(cy)>>(uint(cz)%32))
cA=int32(*_u8(a,uint32(l3)+uint32(_consts[123])))
*_i32(a,uint32(h+-8))=0+int32(uint32(cA)>>(uint(cx)%32))
cB= *_i32(a,uint32(b)+56)
cC= *_i32(a,uint32(b)+60)
bA=cB*cC
if bA==0{goto m
}
base.MemoryCopy(m,x+216,e,bA)
m:cD= *_i32(a,uint32(l1)+uint32(_consts[142]))
bB=cD+1
if bB<n{goto aN
}
bC=n
aO: *_i32(a,uint32(l1)+uint32(_consts[142]))=bC
b:cM= *_i64(a,uint32(l13))
if cM<=o{goto a
}
*_i64(a,uint32(l13))=o
if l18!=0{goto aP
}
aQ:bD=t*d
if bD!=0{goto aR
}
aS:base.MemoryCopy(m,l11,l2,int32(160))
bE= *_i32(a,uint32(l19)+316)
if bE!=0{goto aT
}
aU:if l14!=0{goto aV
}
aW:if l15!=0{goto aX
}
aY:if l16!=0{goto aZ
}
a0:if l17!=0{goto a1
}
a2:if l21==0{goto a
}
*_i32(a,uint32(l21))=1
goto a
h:goto aq
Y:if j<t{goto a3
}
bf=j
a4:Q=bf-j
R=e+j*d
a5:if Q==0{goto h
}
if d!=0{goto a6
}
a7:Q=Q-1
R=d+R
goto a5
a3:bf=t
goto a4
a6:base.MemoryCopy(m,R,e+be,d)
goto a7
Z:base.MemoryCopy(m,u,P,f)
goto aa
ab:bg=f+u
b0=int32(*_u8(a,uint32(bg-1)))
base.MemoryFill(m,bg,b0,bd)
goto ac
ar:bh=Fn29333(m,l0,l1,l2,l3,l4,l23)
a=m.M
bF= *_i64(a,uint32(l13))
cH=int64(*_i32(a,uint32(l1)+uint32(_consts[124])))
b1= *_i32(a,uint32(l0)+uint32(_consts[144]))
if bF<(cH*base.I64_extend_i32_s(bh)+256)>>9>>(uint(base.I64_extend_i32_u(base.B2i32(b1==1)))%64){goto a8
}
Fn29740(m,l0,l1,b,l3,bF)
a=m.M
b3=m.ExcPending
if b3!=0{goto c
}
bi= *_i32(a,uint32(b))
if bi==2147483647{goto a
}
S=bi+bh
goto as
a8:b2=1
*_u8(a,uint32(l22))=uint8(b2)
goto a
au:U=U+4
bk=bl+25390544
goto at
av:cj=int32(*_i8(a,uint32(X)+16))
if cj<=0{Y=bn
goto k
}
goto aw
ax:cp=int32(*_i8(a,uint32(Z)+16))
if cp<=0{aa=bo
goto l
}
goto ay
az:bs=bq
goto aA
aB:bt=br
goto aC
aD:bu=bq+br
goto aE
aF:cv=int32(*_u8(a,uint32(l2)+130))
if cv!=0{goto b
}
goto aG
aH:w=0
goto d
aI:af=ad
goto aJ
a9:ag=ag+16608
v=v+1
goto aK
aL:cL= *_i64(a,uint32(ag))
if cL<=o{goto a9
}
g=v
goto aM
aN:bC=bB
goto aO
aP: *_i32(a,uint32(l18))=1
goto aQ
aR:base.MemoryCopy(m,l12,e,bD)
goto aS
aT:cE= *_i32(a,uint32(l1)+uint32(_consts[145]))
base.MemoryCopy(m,l20,cE,bE)
goto aU
aV: *_i32(a,uint32(l14))=S
goto aW
aX:cF= *_i32(a,uint32(b))
*_i32(a,uint32(l15))=cF
goto aY
aZ:cN= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l16))=cN
goto a0
a1:cG=int32(*_u8(a,uint32(b)+32))
*_u8(a,uint32(l17))=uint8(cG)
goto a2
}
func Fn29347(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var c,d,s,by,b,ag,ah,bz,bA,ai,bB,bC,aj,ak,bD,al int32
var am,bE,bF,an,ao,t,bG,bH,g,ap,E,aq,j,u,F,G int32
var bI,ar,H,bJ,bK,bL,bM,bN,I,as,at,J,au,av,aw,ax int32
var ay,K,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var aN,aO,aP,aQ,v,w,aR,bO,aS,aT,aU,bP,aV,aW,x,y int32
var k,L,aX,aY,z,l,N,O,P,Q,R,bQ,bR,aZ,n,a0 int32
var a1,a2,a3,bS,e,S,A,bT,a4,bU,B,a5,h,a6,T,a7 int32
var bV,U,a8,f,bW,bX,a9,ba,i,bb,bc,bd,o,p,bY,bZ int32
var b0,b1,V,b2,b3,b4,be,b5,b6,bf,bg,bh,W,bi,bj,bk int32
var X,bl,bm,b7,bn,q,r,b8,b9,ca,cb,Y,cc,cd,ce,bo int32
var cf,cg,bp,Z,ch,ci,cj,ck,cl,aa,bq,br,ab,ac,ad,cm int32
var cn,co,cp,ae,bs,cq,cr,cs,ct,cu,cv,bt,bu,cw,C,cx int32
var cy,cz,cA,D,cB,bv,bw,cC,cD,bx,cE,cF,cG,cH,cI,cJ int32
var cK,cL,af,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var cZ,c0,c1,c2 int64
_,_=bT,cJ
c=l5
d=l6
s=0
by=m.G0
b=by-336
m.G0=b
ag= *_i32(a,uint32(l1)+uint32(_consts[146]))
*_i32(a,uint32(l2)+uint32(_consts[147]))=ag
ah=l3*ag+l4
bz= *_i32(a,uint32(l1)+uint32(_consts[148]))
*_i32(a,uint32(l2)+uint32(_consts[145]))=ah+bz
bA= *_i32(a,uint32(l1)+uint32(_consts[149]))
ai=bA+ah<<2
*_i32(a,uint32(l2)+uint32(_consts[128]))=ai
bB= *_i32(a,uint32(l1)+uint32(_consts[150]))
bC=int32(*_u8(a,uint32(l1)+uint32(_consts[151])))
aj=int32(*_u8(a,uint32(bC)+uint32(_consts[152])))
ak=base.I32_div_s(l3,aj)
bD= *_i32(a,uint32(l1)+uint32(_consts[153]))
al=160
am=base.I32_div_s(l4,aj)
*_i32(a,uint32(ai))=bB+ak*bD*al+am*al
bE= *_i32(a,uint32(l1)+uint32(_consts[154]))
bF= *_i32(a,uint32(l1)+uint32(_consts[155]))
an=84
*_i32(a,uint32(l2)+uint32(_consts[156]))=bE+bF*ak*an+am*an
ao=l1+243960
t= *_i32(a,uint32(l1)+uint32(_consts[157]))
bG= *_i32(a,uint32(l1)+uint32(_consts[119]))
bH=int32(*_u8(a,uint32(bG)+77))
if bH!=0{goto l
}
g=3
m:ap=3
if ap<=g{goto n
}
E=g
o:if E<s{goto p
}
aq=E
q:j=l2+248
u=s
F=t+1268
r:if u==aq{goto s
}
G=4
bI= *_i32(a,uint32(F))
ar=0
H=base.B2i32(ar<u)<<2
bJ= *_i32(a,uint32(t+1244+H))
bK= *_i32(a,uint32(H+(t+1252)))
bL= *_i32(a,uint32(H+(t+1260)))
bM= *_i32(a,uint32(j-G))
bN= *_i32(a,uint32(j))
Fn26793(m,j+G,c,bI,bJ,bK,bL,l3,l4,ar,bM,bN)
a=m.M
j=j+1336
u=u+1
F=F+G
goto r
l:g=1
goto m
s:I= *_i32(a,uint32(l1)+uint32(_consts[158]))
as=2
at=8-(I+l3<<(uint(as)%32))
J=int32(*_u8(a,uint32(c)+uint32(_consts[159])))
au=l3+J
av= -8-au<<(uint(as)%32)
if av<at{goto t
}
aw=av
u: *_i32(a,uint32(l2)+uint32(_consts[160]))=aw
ax=2
ay=8-(I+l4<<(uint(ax)%32))
K=int32(*_u8(a,uint32(c)+uint32(_consts[152])))
az=l4+K
aA= -8-az<<(uint(ax)%32)
if aA<ay{goto v
}
aB=aA
w: *_i32(a,uint32(l2)+uint32(_consts[161]))=aB
aC=8
aD=I-aC
aE= *_i32(a,uint32(l1)+uint32(_consts[162]))
aF=aE-l3
aG=2
aH=aD+(aF-J)<<(uint(aG)%32)
aI=aF<<(uint(aG)%32)+aC
if aH<aI{goto x
}
aJ=aI
y: *_i32(a,uint32(l2)+uint32(_consts[163]))=aJ
aK= *_i32(a,uint32(l1)+uint32(_consts[164]))
aL=aK-l4
aM=2
aN=(aL-K)<<(uint(aM)%32)+aD
aO=aL<<(uint(aM)%32)+8
if aN<aO{goto z
}
aP=aO
A: *_i32(a,uint32(l2)+uint32(_consts[165]))=aP
aQ=2
v=s
B:if v!=g*1336{goto C
}
*_i32(a,uint32(l2)+228)=l4
*_i32(a,uint32(l2)+224)=l3
x=5
*_i32(a,uint32(l2)+uint32(_consts[120]))=(aE-au)<<(uint(x)%32)
y=0
*_i32(a,uint32(l2)+uint32(_consts[166]))=y-l3<<(uint(x)%32)
*_i32(a,uint32(l2)+uint32(_consts[121]))=(aK-az)<<(uint(x)%32)
*_i32(a,uint32(l2)+uint32(_consts[167]))=y-l4<<(uint(x)%32)
k= *_i32(a,uint32(l1)+uint32(_consts[168]))
*_i32(a,uint32(l2)+uint32(_consts[169]))=k
if y<g{goto D
}
L=y
E:if 3<=L{goto F
}
aX=L
G:aY=int32(1)<<(uint(c)%32)
z=0
l=z
N=z
O=k+40
H:if l!=aX*72{goto I
}
bS= *_i32(a,uint32(l2)+uint32(_consts[128]))
e= *_i32(a,uint32(bS))
S=0
*_u8(a,uint32(e)+24)=uint8(S)
A=255
*_u8(a,uint32(e)+17)=uint8(A)
*_u8(a,uint32(e)+16)=uint8(d)
*_u8(a,uint32(e))=uint8(c)
*_i32(a,uint32(e)+20)=S
bT=base.B2i32(7<uint32((d-1)&A))
if 7<uint32((d-1)&A){B=S
goto d
}
a4= *_i32(a,uint32(ao+d&255<<2))
if a4== -1{B=0
goto d
}
bU= *_i32(a,uint32(l1+a4<<2)+uint32(_consts[170]))
B=bU
d:a5=l2+224
h=l1+243744
a6=0
T= *_i32(a,uint32(l1+d<<2)+uint32(_consts[171]))
if 7<uint32((d-1)&255){U=a6
goto e
}
a7= *_i32(a,uint32(l1+d&255<<2)+uint32(_consts[157]))
if a7== -1{U=0
goto e
}
bV= *_i32(a,uint32(l1+a7<<2)+uint32(_consts[170]))
U=bV
e:if U!=T{goto J
}
a8=a6
K:if T!=0{goto L
}
f=0
M:bW= *_i32(a,uint32(l1)+uint32(_consts[172]))
bX= *_i32(a,uint32(l1)+uint32(_consts[173]))
a9=bW+bX
ba=0
*_i32(a,uint32(b)+308)=ba
if B!=0{goto N
}
i=ba
O:if 7<uint32((d-1)&A){goto f
}
bb= *_i32(a,uint32(ao+d&255<<2))
if bb== -1{goto f
}
bc=l1+bb<<4+244012
P:bd=0
if i==bd{goto g
}
o=0
p=l2+248
Q:if o==4{goto g
}
bY= *_i32(a,uint32(l2)+uint32(_consts[128]))
bZ= *_i32(a,uint32(bY))
b0=int32(*_u8(a,uint32(bZ)))
b1= *_i32(a,uint32(o+(i+40)))
V=base.B2i32(o!=0)<<2
b2= *_i32(a,uint32(i+16+V))
b3= *_i32(a,uint32(V+(i+24)))
b4= *_i32(a,uint32(V+(i+32)))
be=4
b5= *_i32(a,uint32(p-be))
b6= *_i32(a,uint32(p))
Fn26793(m,p+24,b0,b1,b2,b3,b4,l3,l4,bc,b5,b6)
a=m.M
o=o+be
p=p+1336
goto Q
n:E=ap
goto o
p:aq=s
goto q
t:aw=at
goto u
v:aB=ay
goto w
x:aJ=aH
goto y
z:aP=aN
goto A
C:w=l2+v
aR=4
bO= *_i32(a,uint32(w+248))
aS=int32(uint32(J<<(uint(aQ)%32))>>(uint(bO)%32))&255
if uint32(aS)<=uint32(aR){goto R
}
aT=aS
S: *_u8(a,uint32(w+357))=uint8(aT)
aU=4
bP= *_i32(a,uint32(w+244))
aV=int32(uint32(K<<(uint(aQ)%32))>>(uint(bP)%32))&255
if uint32(aV)<=uint32(aU){goto T
}
aW=aV
U: *_u8(a,uint32(w+356))=uint8(aW)
v=v+1336
goto B
R:aT=aR
goto S
T:aW=aU
goto U
D:L=g
goto E
F:aX=3
goto G
I:P=0
Q=2
R=base.B2i32(l!=P)<<(uint(Q)%32)
bQ= *_i32(a,uint32(k+16+R))
bR= *_i32(a,uint32(R+(k+24)))
aZ= *_i32(a,uint32(O))
n=l2+l
a0= *_i32(a,uint32(R+(k+32)))
*_i32(a,uint32(n+40))=a0
*_i32(a,uint32(n+36))=bR
*_i32(a,uint32(n+32))=bQ
*_i32(a,uint32(n+28))=aZ
a1=l2+N
a2= *_i32(a,uint32(a1+248))
a3= *_i32(a,uint32(a1+244))
*_i32(a,uint32(n+24))=aZ+a0*((l3-base.B2i32(a2!=P)&l3&base.B2i32(aY&131077!=z))<<(uint(Q)%32)>>(uint(a2)%32))+(l4-base.B2i32(a3!=P)&l4&base.B2i32(aY&65539!=z))<<(uint(Q)%32)>>(uint(a3)%32)
l=l+72
N=N+1336
O=O+4
goto H
J:a8=T+1228
goto K
L:f=a8
goto M
N:i=B+1228
goto O
f:bc=0
goto P
V:bf=int32(*_i8(a,uint32(e)+17))
bg=1
bh=int32(*_i8(a,uint32(e)+16))
if bh<=bg{goto W
}
W=bh
X:if 7<uint32((W-1)&255){goto h
}
bi= *_i32(a,uint32(h+W<<2+216))
if bi== -1{goto h
}
bj=h+bi<<4+268
Y: *_i32(a,uint32(l2)+uint32(_consts[174]))=bj
bk=1
if bf<=bk{goto Z
}
X=bf
aa:if 7<uint32((X-1)&255){goto i
}
bl= *_i32(a,uint32(h+X<<2+216))
if bl== -1{goto i
}
bm=h+bl<<4+268
ab: *_i32(a,uint32(l2)+uint32(_consts[175]))=bm
if f!=0{goto ac
}
ad:if a9<9{goto ae
}
bp=9
af:Z=0
ch= *_i32(a,uint32(l1)+uint32(_consts[176]))
if ch==Z{aa=Z
goto j
}
ci= *_i32(a,uint32(l1))
cj=int32(*_u8(a,uint32(l1)+uint32(_consts[177])))
ck=int32(*_u8(a,uint32(ci+cj)+256))
if ck!=3{aa=Z
goto j
}
cl= *_i32(a,uint32(l1)+uint32(_consts[178]))
aa=base.B2i32(cl<3)
j:bq=int32(*_u8(a,uint32(c)+uint32(_consts[179])))
br=int32(*_u8(a,uint32(c)+uint32(_consts[180])))
if uint32(bq)<uint32(br){goto ag
}
ab=br
ah:ac=int32(*_u8(a,uint32(l1)+uint32(_consts[181])))
ad= *_i32(a,uint32(l1)+uint32(_consts[182]))
if uint32(ad-1)<=2{goto ai
}
if ad!=4{goto b
}
if uint32(ab)<16{goto b
}
cn= *_i32(a,uint32(l2)+uint32(_consts[183]))
if 3<uint32(cn){goto b
}
co= *_i32(a,uint32(l2)+uint32(_consts[184]))
if 191<co{goto b
}
aj:if 8<uint32(ac){ae=0
goto k
}
cp=int32(*_u8(a,uint32(ac)+uint32(_consts[185])))
ae=cp
k:bs=ae&255
cq=Fn29340(m,l1,l2,bs)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs= *_i32(a,uint32(l7))
*_i32(a,uint32(b)+8)=cs
Fn29256(m,b+132,l1,l2,c,b+308,b+8,cq,bs,aa)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=int32(*_u8(a,uint32(l1)+uint32(_consts[186])))
if cu!=0{goto ak
}
bu=bd
al:cw= *_i32(a,uint32(l7))
*_i32(a,uint32(b)+4)=cw
C=0
cx=Fn29272(m,b+4,b+132,bp,bu,l0,b+276,C)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
if cx==2147483647{D=C
goto c
}
if l8==0{D=C
goto c
}
cz=int32(*_u8(a,uint32(l1)+uint32(_consts[187])))
if cz&1!=0{D=C
goto c
}
cA=int32(*_u8(a,uint32(l1)+uint32(_consts[188])))
D=base.B2i32(cA!=3)
c:if f!=0{goto am
}
an:if D!=0{goto ao
}
cV=int32(*_u16(a,uint32(l0)))
cW=int32(*_u16(a,uint32(l0)+2))
*_i32(a,uint32(l0))=cV<<3&65528|cW<<19
cX= *_i32(a,uint32(b)+280)
*_i32(a,uint32(l10))=cX
cY= *_i32(a,uint32(b)+284)
*_i32(a,uint32(l9))=cY
ap:m.G0=b+336
return
g:goto V
W:W=bg
goto X
h:bj=0
goto Y
Z:X=bk
goto aa
i:bm=0
goto ab
ac:b7= *_i32(a,uint32(l2)+288)
*_i32(a,uint32(b)+328)=b7
cZ= *_i64(a,uint32(l2)+280)
*_i64(a,uint32(b)+320)=cZ
c0= *_i64(a,uint32(l2)+272)
*_i64(a,uint32(b)+312)=c0
bn=0
if f==bn{goto aq
}
q=0
r=l2+248
ar:if q!=4{b8= *_i32(a,uint32(l2)+uint32(_consts[128]))
b9= *_i32(a,uint32(b8))
ca=int32(*_u8(a,uint32(b9)))
cb= *_i32(a,uint32(q+(f+40)))
Y=base.B2i32(q!=0)<<2
cc= *_i32(a,uint32(f+16+Y))
cd= *_i32(a,uint32(Y+(f+24)))
ce= *_i32(a,uint32(Y+(f+32)))
bo=4
cf= *_i32(a,uint32(r-bo))
cg= *_i32(a,uint32(r))
Fn26793(m,r+24,ca,cb,cc,cd,ce,l3,l4,bn,cf,cg)
a=m.M
q=q+bo
r=r+1336
goto ar
}
aq:goto ad
ae:bp=a9
goto af
ag:ab=bq
goto ah
b:ae=ac
goto k
ai:cm= *_i32(a,uint32(ad<<2)+uint32(_consts[189]))
if ab<cm{goto b
}
goto aj
a:return
ak:cv= *_i32(a,uint32(l1)+uint32(_consts[190]))
if cv!=0{goto as
}
bt=0
at:bu=bt
goto al
as:bt=b+288
goto at
am:cB= *_i32(a,uint32(b)+328)
*_i32(a,uint32(l2)+288)=cB
c1= *_i64(a,uint32(b)+320)
*_i64(a,uint32(l2)+280)=c1
c2= *_i64(a,uint32(b)+312)
*_i64(a,uint32(l2)+272)=c2
goto an
ao:bv=0
*_i32(a,uint32(b)+128)=bv
bw=b+16
Fn29261(m,bw,l1,l2,c,b+308,b+288)
a=m.M
cC=int32(*_u8(a,uint32(l1)+uint32(_consts[188])))
*_u8(a,uint32(b)+24)=uint8(cC)
cD=int32(*_u16(a,uint32(l0)))
bx=3
cE=cD<<(uint(bx)%32)
*_u16(a,uint32(b)+12)=uint16(cE)
cF=int32(*_u16(a,uint32(l0)+2))
cG=cF<<(uint(bx)%32)
*_u16(a,uint32(b)+14)=uint16(cG)
cH= *_i32(a,uint32(l1)+uint32(_consts[191]))
cI= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b))=cI
cJ=m.T0[cH].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,a5,h,bw,b,b+276,l0,b+128,l2+d<<2+151348,bv)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
cL= *_i32(a,uint32(l0))
*_i32(a,uint32(e)+8)=cL
af=0
Fn29655(m,h,a5,l3,l4,af,c,af,af)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
cN= *_i32(a,uint32(l2)+24)
cO= *_i32(a,uint32(l2)+40)
cP= *_i32(a,uint32(l2)+252)
cQ= *_i32(a,uint32(l2)+268)
cR= *_i32(a,uint32(l1))
cS= *_i32(a,uint32(cR+c*56)+uint32(_consts[192]))
cT=m.T0[cS].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,cN,cO,cP,cQ,l9)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(l10))=cT
goto ap
}
func Fn30208(m*base.Module,l0 int32)int32{a:=m.M
var N,r,am,D,O,u,E,P,an,bn,ao,ap,bo,bp,aq,ar int32
var as,at,au,bq,br,av,Q,bs,bt,o,j,F,d,aw,G,h int32
var i,bu,ax,bv,bw,ay,bx,e,az,aA,by,bz,aB,aC,bA,aD int32
var aE,aF,bB,v,aG,aH,bC,bD,aI,bE,w,bF,bG,aJ,aK,bH int32
var b,s,p,R,bI,bJ,bK,aL,S,q,aM,T,bL,bM,bN,aN int32
var aO,bO,bP,aP,H,aQ,aR,bQ,bR,aS,aT,aU,bS,bT,aV,aW int32
var aX,bU,U,aY,aZ,a0,bV,x,a1,a2,a3,l,a4,y,I,a5 int32
var a6,V,a7,W,J,X,t,Y,z,K,Z,aa,a8,a9,bW,bX int32
var bY,bZ,ba,b0,bb,A,ab,ac,ad,ae,bc,bd,af,f,b1,L int32
var b2,be,bf,b3,b4,ag,b5,b6,b7,b8,bg,bh,b9,n,ca,bi int32
var cb,ah,bj,B,c,g,ai,cc,cd,aj,bk,k,C int32
var ak,ce,bl,cf,al,cg,bm int64
N= *_i32(a,uint32(l0)+4)
r= *_i32(a,uint32(l0))
if uint32(N-r)<8{goto u
}
*_i32(a,uint32(l0)+24)=1
am=r+4
*_i32(a,uint32(l0))=am
D= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(D+am))
u=r+8
*_i32(a,uint32(l0))=u
E=2
if uint32(O+9)<19{C=E
goto f
}
P=O&1+O
an= *_i32(a,uint32(l0)+8)
if uint32(an-u)<uint32(P){C=E
goto f
}
if uint32(N-u)<uint32(P){goto v
}
bn=int32(*_u8(a,uint32(D+u)))
ao=r+12
*_i32(a,uint32(l0))=ao
*_i32(a,uint32(l0)+28)=bn
ap=D+ao
bo=int32(*_u16(a,uint32(ap)))
bp=int32(*_u8(a,uint32(ap)+2))
aq=r+15
*_i32(a,uint32(l0))=aq
ar=16
as=1
at=bo|bp<<(uint(ar)%32)+as
*_i32(a,uint32(l0)+32)=at
au=D+aq
bq=int32(*_u16(a,uint32(au)))
br=int32(*_u8(a,uint32(au)+2))
*_i32(a,uint32(l0))=r+18
av=bq|br<<(uint(ar)%32)+as
*_i32(a,uint32(l0)+36)=av
if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(at)*base.I64_extend_i32_u(av))>>32))!=0{C=E
goto f
}
*_i32(a,uint32(l0)+20)=1
Q=P+u
*_i32(a,uint32(l0))=Q
if uint32(an-Q)<8{C=E
goto f
}
if uint32(N-Q)<8{goto w
}
bs= *_i32(a,uint32(l0)+28)
bt= *_i32(a,uint32(l0))
o=bt
j=0
x:F= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(F+o))
aw=o+4
*_i32(a,uint32(l0))=aw
G= *_i32(a,uint32(aw+F))
h=o+8
*_i32(a,uint32(l0))=h
if 4294967286<uint32(G){k=2
goto b
}
i=G&1+G
bu= *_i32(a,uint32(l0)+8)
if uint32(bu-h)<uint32(i){k=2
goto b
}
if d<=1213221952{goto y
}
if 1296649792<d{goto z
}
if d==1213221953{goto m
}
if d!=1278758998{goto g
}
m:if j==0{goto A
}
k=2
b:C=k
f:return C
u:return 1
v:return 1
w:return 1
B:k=bk
goto b
a:ai= *_i32(a,uint32(l0))
cc= *_i32(a,uint32(l0)+8)
if ai!=cc{goto C
}
bk=c
D:goto B
d:Fn38023(m,b)
a=m.M
c=B
g=w
goto a
n:c=0
g=bj
goto a
h: *_i32(a,uint32(l0))=ah+i
bj=j
goto n
o:al=1
bg=12
bh=0
cg=base.I64_div_u_s(int64(2147418112),al)
bm=base.I64_extend_i32_u(bg)
if 4294967295<uint64(al*bm){n=bh
goto p
}
if uint64(cg)<uint64(bm){n=bh
goto p
}
b9=Fn38024(m,base.I32_wrap_i64(al),bg)
a=m.M
n=b9
p:if n==0{k=2
goto b
}
ca= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(ca))=n
*_i32(a,uint32(n))=o
bi=8
*_i32(a,uint32(n)+4)=G+bi
*_i32(a,uint32(l0)+64)=n+bi
*_i32(a,uint32(n)+8)=0
cb= *_i32(a,uint32(l0))
ah=cb
goto h
E:b8= *_i32(a,uint32(l0)+28)
if int32(uint32(b8)>>(uint(ag)%32))&1==0{ah=h
goto h
}
goto o
g:b7= *_i32(a,uint32(l0)+4)
if uint32(i)<=uint32(b7-h){goto o
}
c=1
g=j
goto a
F:b6= *_i32(a,uint32(l0)+4)
if uint32(i)<=uint32(b6-h){ah=h
goto h
}
c=aH
g=j
goto a
i:b5= *_i32(a,uint32(l0)+4)
if uint32(i)<=uint32(b5-h){goto E
}
c=1
g=j
goto a
G:ag=3
goto i
H:if uint32(i)<16{goto I
}
w=1
bF= *_i32(a,uint32(l0)+4)
if uint32(bF-h)<16{goto J
}
bG= *_i32(a,uint32(l0)+28)
ak=1
aJ=60
aK=0
ce=base.I64_div_u_s(int64(2147418112),ak)
bl=base.I64_extend_i32_u(aJ)
if 4294967295<uint64(ak*bl){b=aK
goto q
}
if uint64(ce)<uint64(bl){b=aK
goto q
}
bH=Fn38024(m,base.I32_wrap_i64(ak),aJ)
a=m.M
b=bH
q:if b==0{goto K
}
s= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(l0))
R=s+p
bI=int32(*_u8(a,uint32(R)+2))
bJ=int32(*_u8(a,uint32(R)+1))
bK=int32(*_u8(a,uint32(R)))
aL=p+3
*_i32(a,uint32(l0))=aL
S=9
q=1
aM=17
*_i32(a,uint32(b))=bJ<<(uint(S)%32)|bK<<(uint(q)%32)|bI<<(uint(aM)%32)
T=s+aL
bL=int32(*_u8(a,uint32(T)+2))
bM=int32(*_u8(a,uint32(T)+1))
bN=int32(*_u8(a,uint32(T)))
aN=p+6
*_i32(a,uint32(l0))=aN
*_i32(a,uint32(b)+4)=bM<<(uint(S)%32)|bN<<(uint(q)%32)|bL<<(uint(aM)%32)
aO=s+aN
bO=int32(*_u16(a,uint32(aO)))
bP=int32(*_u8(a,uint32(aO)+2))
aP=p+S
*_i32(a,uint32(l0))=aP
H=16
aQ=bO|bP<<(uint(H)%32)+q
*_i32(a,uint32(b)+8)=aQ
aR=s+aP
bQ=int32(*_u16(a,uint32(aR)))
bR=int32(*_u8(a,uint32(aR)+2))
aS=p+12
*_i32(a,uint32(l0))=aS
aT=bQ|bR<<(uint(H)%32)+q
*_i32(a,uint32(b)+12)=aT
aU=s+aS
bS=int32(*_u16(a,uint32(aU)))
bT=int32(*_u8(a,uint32(aU)+2))
aV=p+15
*_i32(a,uint32(l0))=aV
*_i32(a,uint32(b)+20)=bS|bT<<(uint(H)%32)
aW=int32(*_u8(a,uint32(s+aV)))
aX=p+H
*_i32(a,uint32(l0))=aX
*_i32(a,uint32(b)+24)=aW&q
*_i32(a,uint32(b)+28)=int32(uint32(aW)>>(uint(q)%32))&q
if int64(uint64(base.I64_extend_i32_u(aQ)*base.I64_extend_i32_u(aT))>>32)!=0{goto L
}
bU= *_i32(a,uint32(l0)+48)
U=1
aY=bU+U
aZ=i-16
a0=0
bV=m.G0
x=bV-48
m.G0=x
a1= *_i32(a,uint32(l0)+4)
a2= *_i32(a,uint32(l0))
a3=a1-a2
if uint32(a3)<8{f=U
goto c
}
if uint32(a3)<uint32(aZ){f=U
goto c
}
l=a2
a4=a1
y=a0
I=a0
M:a5= *_i32(a,uint32(l0)+16)
a6=a5+l
V= *_i32(a,uint32(a6))
a7=l+4
*_i32(a,uint32(l0))=a7
W= *_i32(a,uint32(a7+a5))
J=l+8
*_i32(a,uint32(l0))=J
X=2
if 4294967286<uint32(W){f=X
goto c
}
t=W&1+W
Y= *_i32(a,uint32(l0)+8)
if uint32(Y-J)<uint32(t){f=X
goto c
}
z=a4-J
if uint32(t)<uint32(z){goto N
}
K=z
O:Z=K+8
if V!=540561494{goto P
}
Q:if I!=0{goto j
}
a9=Fn29854(m,a6,Z,x+8)
a=m.M
bW=base.B2i32(uint32(t)<=uint32(z))
if uint32(t)<=uint32(z){goto r
}
if a9!=7{goto r
}
f=1
c:m.G0=x+48
if f==2{B=2
goto d
}
b1= *_i32(a,uint32(l0))
if uint32(aZ)<uint32(b1-aX){goto R
}
L=f
S:if L==2{B=L
goto d
}
if bG&2==0{B=L
goto d
}
b2= *_i32(a,uint32(b)+32)
if b2<=0{goto T
}
be= *_i32(a,uint32(l0)+56)
bf= *_i32(a,uint32(be))
if bf!=0{goto U
}
V: *_i32(a,uint32(be))=b
*_i32(a,uint32(l0)+56)=b+56
*_i32(a,uint32(b)+56)=0
b4= *_i32(a,uint32(l0)+48)
*_i32(a,uint32(l0)+48)=b4+1
c=f
g=w
goto a
W:if uint32(i)<6{k=2
goto b
}
aH=1
bC= *_i32(a,uint32(l0)+4)
if uint32(bC-h)<uint32(i){c=aH
g=j
goto a
}
if j!=0{goto F
}
bD= *_i32(a,uint32(h+F))
*_i32(a,uint32(l0)+44)=bD
aI=o+12
*_i32(a,uint32(l0))=aI
bE=int32(*_u16(a,uint32(aI+F)))
*_i32(a,uint32(l0))=h+i
*_i32(a,uint32(l0)+40)=bE
bj=1
goto n
A:if bs&2!=0{k=2
goto b
}
*_i32(a,uint32(l0))=o
ax=2
bv= *_i32(a,uint32(l0)+52)
if bv!=0{v=ax
goto e
}
bw= *_i32(a,uint32(l0)+8)
ay= *_i32(a,uint32(l0))
if uint32(bw-ay)<8{v=ax
goto e
}
bx= *_i32(a,uint32(l0)+4)
if uint32(bx-ay)<8{v=1
goto e
}
e=Fn30194(m,1,60)
a=m.M
if e==0{v=2
goto e
}
az=Fn30211(m,1,0,l0,e)
a=m.M
if az==2{goto s
}
aA= *_i32(a,uint32(l0)+28)
if aA&16!=0{goto t
}
by= *_i32(a,uint32(e)+52)
if by==0{goto t
}
*_i32(a,uint32(e)+16)=0
*_i64(a,uint32(e)+48)=0
t:bz= *_i32(a,uint32(l0)+24)
if bz!=0{goto k
}
aB= *_i32(a,uint32(e)+8)
if aB<=0{goto k
}
aC= *_i32(a,uint32(e)+12)
if aC<=0{goto k
}
*_i32(a,uint32(l0)+36)=aC
*_i32(a,uint32(l0)+32)=aB
*_i32(a,uint32(l0)+20)=1
bA= *_i32(a,uint32(e)+16)
if bA!=0{goto X
}
aD=0
Y: *_i32(a,uint32(l0)+28)=aD|aA
k:aE= *_i32(a,uint32(l0)+56)
aF= *_i32(a,uint32(aE))
if aF!=0{goto Z
}
aa: *_i32(a,uint32(aE))=e
*_i32(a,uint32(l0)+48)=1
*_i32(a,uint32(l0)+56)=e+56
*_i32(a,uint32(e)+56)=0
aG=az
ab:c=aG
g=0
goto a
z:if d==1296649793{goto W
}
if d==1346585417{ag=5
goto i
}
if d!=1480085590{goto g
}
k=2
goto b
y:if d<=1179211844{goto ac
}
if d==1179211845{goto G
}
if d!=1179471425{goto g
}
if j!=0{goto H
}
k=2
goto b
ac:if d==540561494{goto m
}
if d!=542133592{goto g
}
ag=2
goto i
e:aG=v
goto ab
s:Fn38023(m,e)
a=m.M
v=2
goto e
X:aD=16
goto Y
Z:bB= *_i32(a,uint32(aF)+36)
if bB==0{goto s
}
goto aa
I:c=2
g=1
goto a
J:c=1
g=w
goto a
K:c=2
g=w
goto a
L:Fn38023(m,b)
a=m.M
c=2
g=w
goto a
ad:f=af
goto c
N:K=t
goto O
l:bc=base.B2i32(uint32(z)<uint32(t))
if A==ad{f=bc
goto c
}
bd= *_i32(a,uint32(l0)+4)
if uint32(bd-A)<8{goto ae
}
af=bc
af:if ae&base.B2i32(af==0)!=0{l=A
a4=bd
y=ab
I=ac
goto M
}
goto ad
j: *_i32(a,uint32(l0))=l
A=l
ab=y
ac=I
ad=Y
ae=0
goto l
P:if V!=1278758998{goto ag
}
if y!=0{f=X
goto c
}
goto Q
ag:if V!=1213221953{goto j
}
if y!=0{goto j
}
*_i32(a,uint32(b)+52)=Z
*_i32(a,uint32(b)+48)=l
*_i32(a,uint32(b)+32)=aY
aa=1
*_i32(a,uint32(b)+16)=aa
a8=J+K
*_i32(a,uint32(l0))=a8
A=a8
ab=aa
ac=I
ad=Y
ae=aa
goto l
r:if a9==0{*_i32(a,uint32(b)+44)=Z
*_i32(a,uint32(b)+40)=l
cf= *_i64(a,uint32(x)+8)
*_i64(a,uint32(b)+8)=cf
*_i32(a,uint32(b)+32)=aY
*_i32(a,uint32(b)+36)=bW
bX= *_i32(a,uint32(b)+16)
bY= *_i32(a,uint32(x)+16)
*_i32(a,uint32(b)+16)=bX|bY
bZ= *_i32(a,uint32(l0))
ba=bZ+K
*_i32(a,uint32(l0))=ba
b0= *_i32(a,uint32(l0)+8)
bb=1
A=ba
ab=y
ac=bb
ad=b0
ae=bb
goto l
}
f=2
goto c
ae:af=1
goto af
R:L=2
goto S
T:B=f
goto d
U:b3= *_i32(a,uint32(bf)+36)
if b3==0{B=2
goto d
}
goto V
C:cd= *_i32(a,uint32(l0)+4)
if uint32(cd-ai)<8{goto ah
}
aj=c
ai:if aj==0{o=ai
j=g
goto x
}
bk=aj
goto D
ah:aj=1
goto ai
}
func Fn30707(m*base.Module,l0 int32){a:=m.M
var aI,aJ,aK,b,t,aL,r,u,aM,v,c,aN,d,w,x,aO int32
var aP,y,aQ,aR,aS,z,aT,aU,aV,A,aW,B,e,C,s,aX int32
var aY,D,aZ,a0,a1,E,a2,a3,a4,f,F,G,a5,a6,H,a7 int32
var a8,a9,I,ba,bb,bc,bd,be,bf,g,J,K,bg,bh,L,bi int32
var bj,bk,N,bl,bm,bn,O,bo,P,h,Q,R,bp,S,bq,br int32
var bs,T,bt,bu,bv,bw,i,U,V,bx,by,W,bz,bA,bB,X int32
var bC,bD,bE,Y,j,Z,aa,bF,bG,ab,bH,bI,bJ,ac,bK,bL int32
var k,ad,ae,bM,bN,af,bO,bP,bQ,ag,bR,bS,bT,ah,ai,bU int32
var l,aj,ak,bV,bW,al,bX,bY,bZ,am,b0,b1,b2,an,b3,ao int32
var n,ap,aq,b4,b5,ar,b6,b7,b8,as,b9,ca,cb,at,o,au int32
var av,cc,cd,aw,ce,cf,cg,ax,ch,ci,ay,p,az,aA,cj,ck int32
var aB,cl,cm,cn,aC,co,cp,cq,aD,q,aE,aF,cr,cs,aG,ct int32
var cu,cv,aH,cw,cx,cy int32
aI=m.G0
aJ=m.G4
if aI-aJ<65536{goto u
}
aK=m.G0
m.G0=aK-32
b= *_i32(a,uint32(l0)+364)
t= *_i32(a,uint32(b)+20)
aL= *_i32(a,uint32(b)+24)
r=(t+aL-1)& -65536
if r<t{goto v
}
u=r
w:aM= *_i32(a,uint32(b)+36)
v=u<<(uint(aM)%32)
*_i32(a,uint32(b)+20)=v
c= *_i32(a,uint32(b)+40)
if 134217728<=uint32(v){goto x
}
if c==0{goto y
}
if c<0{goto c
}
bf= *_i32(a,uint32(b)+32)
if bf!=0{goto f
}
P=c
z:h= *_i32(a,uint32(l0)+24)
Q= *_i32(a,uint32(h))
R=1
*_i32(a,uint32(h))=Q+R
*_u8(a,uint32(Q))=uint8(P)
bp= *_i32(a,uint32(h)+4)
S=bp-R
*_i32(a,uint32(h)+4)=S
if S!=0{goto c
}
bq= *_i32(a,uint32(h)+12)
br=m.T0[bq].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if br!=0{goto c
}
T= *_i32(a,uint32(l0))
*_i32(a,uint32(T)+20)=24
bt= *_i32(a,uint32(T))
m.T0[bt].(func(*base.Module,int32))(m,l0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
c:bv= *_i32(a,uint32(b)+28)
if bv==0{goto g
}
bw= *_i32(a,uint32(b)+32)
if bw!=0{goto h
}
i:j= *_i32(a,uint32(l0)+24)
Z= *_i32(a,uint32(j))
aa=1
*_i32(a,uint32(j))=Z+aa
bF=255
*_u8(a,uint32(Z))=uint8(bF)
bG= *_i32(a,uint32(j)+4)
ab=bG-aa
*_i32(a,uint32(j)+4)=ab
if ab!=0{goto j
}
bH= *_i32(a,uint32(j)+12)
bI=m.T0[bH].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if bI!=0{goto j
}
ac= *_i32(a,uint32(l0))
*_i32(a,uint32(ac)+20)=24
bK= *_i32(a,uint32(ac))
m.T0[bK].(func(*base.Module,int32))(m,l0)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
j:k= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(k))
ae=1
*_i32(a,uint32(k))=ad+ae
bM=0
*_u8(a,uint32(ad))=uint8(bM)
bN= *_i32(a,uint32(k)+4)
af=bN-ae
*_i32(a,uint32(k)+4)=af
if af!=0{goto k
}
bO= *_i32(a,uint32(k)+12)
bP=m.T0[bO].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
if bP!=0{goto k
}
ag= *_i32(a,uint32(l0))
*_i32(a,uint32(ag)+20)=24
bR= *_i32(a,uint32(ag))
m.T0[bR].(func(*base.Module,int32))(m,l0)
a=m.M
bS=m.ExcPending
if bS!=0{goto a
}
k:bT= *_i32(a,uint32(b)+28)
ah=bT-1
*_i32(a,uint32(b)+28)=ah
if ah!=0{goto i
}
g:ai= *_i32(a,uint32(b)+20)
if ai&134215680==0{goto b
}
bU= *_i32(a,uint32(b)+32)
if bU!=0{goto l
}
ao=ai
A:n= *_i32(a,uint32(l0)+24)
ap= *_i32(a,uint32(n))
aq=1
*_i32(a,uint32(n))=ap+aq
b4=int32(uint32(ao)>>19)
*_u8(a,uint32(ap))=uint8(b4)
b5= *_i32(a,uint32(n)+4)
ar=b5-aq
*_i32(a,uint32(n)+4)=ar
if ar!=0{goto m
}
b6= *_i32(a,uint32(n)+12)
b7=m.T0[b6].(func(*base.Module,int32)int32)(m,l0)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7!=0{goto m
}
as= *_i32(a,uint32(l0))
*_i32(a,uint32(as)+20)=24
b9= *_i32(a,uint32(as))
m.T0[b9].(func(*base.Module,int32))(m,l0)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
m:cb= *_i32(a,uint32(b)+20)
at=133693440
if cb&at!=at{goto e
}
o= *_i32(a,uint32(l0)+24)
au= *_i32(a,uint32(o))
av=1
*_i32(a,uint32(o))=au+av
cc=0
*_u8(a,uint32(au))=uint8(cc)
cd= *_i32(a,uint32(o)+4)
aw=cd-av
*_i32(a,uint32(o)+4)=aw
if aw!=0{goto e
}
ce= *_i32(a,uint32(o)+12)
cf=m.T0[ce].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
if cf!=0{goto e
}
ax= *_i32(a,uint32(l0))
*_i32(a,uint32(ax)+20)=24
ch= *_i32(a,uint32(ax))
m.T0[ch].(func(*base.Module,int32))(m,l0)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
e:ay= *_i32(a,uint32(b)+20)
if ay&522240==0{goto b
}
p= *_i32(a,uint32(l0)+24)
az= *_i32(a,uint32(p))
aA=1
*_i32(a,uint32(p))=az+aA
cj=int32(uint32(ay)>>11)
*_u8(a,uint32(az))=uint8(cj)
ck= *_i32(a,uint32(p)+4)
aB=ck-aA
*_i32(a,uint32(p)+4)=aB
if aB!=0{goto n
}
cl= *_i32(a,uint32(p)+12)
cm=m.T0[cl].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
if cm!=0{goto n
}
aC= *_i32(a,uint32(l0))
*_i32(a,uint32(aC)+20)=24
co= *_i32(a,uint32(aC))
m.T0[co].(func(*base.Module,int32))(m,l0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
n:cq= *_i32(a,uint32(b)+20)
aD=522240
if cq&aD!=aD{goto b
}
q= *_i32(a,uint32(l0)+24)
aE= *_i32(a,uint32(q))
aF=1
*_i32(a,uint32(q))=aE+aF
cr=0
*_u8(a,uint32(aE))=uint8(cr)
cs= *_i32(a,uint32(q)+4)
aG=cs-aF
*_i32(a,uint32(q)+4)=aG
if aG!=0{goto b
}
ct= *_i32(a,uint32(q)+12)
cu=m.T0[ct].(func(*base.Module,int32)int32)(m,l0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if cu!=0{goto b
}
aH= *_i32(a,uint32(l0))
*_i32(a,uint32(aH)+20)=24
cw= *_i32(a,uint32(aH))
m.T0[cw].(func(*base.Module,int32))(m,l0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
b:cy=m.G0
m.G0=cy+32
return
u:base.Wasm_trap_unreachable()
for{}
v:u=r|32768
goto w
x:if c<0{goto d
}
aN= *_i32(a,uint32(b)+32)
if aN!=0{goto o
}
B=c
B:e= *_i32(a,uint32(l0)+24)
C= *_i32(a,uint32(e))
s=1
*_i32(a,uint32(e))=C+s
aX=B+s
*_u8(a,uint32(C))=uint8(aX)
aY= *_i32(a,uint32(e)+4)
D=aY-s
*_i32(a,uint32(e)+4)=D
if D!=0{goto p
}
aZ= *_i32(a,uint32(e)+12)
a0=m.T0[aZ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if a0!=0{goto p
}
E= *_i32(a,uint32(l0))
*_i32(a,uint32(E)+20)=24
a2= *_i32(a,uint32(E))
m.T0[a2].(func(*base.Module,int32))(m,l0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
p:a4= *_i32(a,uint32(b)+40)
if a4!=254{goto d
}
f= *_i32(a,uint32(l0)+24)
F= *_i32(a,uint32(f))
G=1
*_i32(a,uint32(f))=F+G
a5=0
*_u8(a,uint32(F))=uint8(a5)
a6= *_i32(a,uint32(f)+4)
H=a6-G
*_i32(a,uint32(f)+4)=H
if H!=0{goto d
}
a7= *_i32(a,uint32(f)+12)
a8=m.T0[a7].(func(*base.Module,int32)int32)(m,l0)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8!=0{goto d
}
I= *_i32(a,uint32(l0))
*_i32(a,uint32(I)+20)=24
ba= *_i32(a,uint32(I))
m.T0[ba].(func(*base.Module,int32))(m,l0)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d:bc= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=0
bd= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=bc+bd
goto g
o:d= *_i32(a,uint32(l0)+24)
w= *_i32(a,uint32(d))
x=1
*_i32(a,uint32(d))=w+x
aO=0
*_u8(a,uint32(w))=uint8(aO)
aP= *_i32(a,uint32(d)+4)
y=aP-x
*_i32(a,uint32(d)+4)=y
if y!=0{goto q
}
aQ= *_i32(a,uint32(d)+12)
aR=m.T0[aQ].(func(*base.Module,int32)int32)(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR!=0{goto q
}
z= *_i32(a,uint32(l0))
*_i32(a,uint32(z)+20)=24
aT= *_i32(a,uint32(z))
m.T0[aT].(func(*base.Module,int32))(m,l0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
q:aV= *_i32(a,uint32(b)+32)
A=aV-1
*_i32(a,uint32(b)+32)=A
if A!=0{goto o
}
aW= *_i32(a,uint32(b)+40)
B=aW
goto B
a:return
y:be= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=be+1
goto c
f:g= *_i32(a,uint32(l0)+24)
J= *_i32(a,uint32(g))
K=1
*_i32(a,uint32(g))=J+K
bg=0
*_u8(a,uint32(J))=uint8(bg)
bh= *_i32(a,uint32(g)+4)
L=bh-K
*_i32(a,uint32(g)+4)=L
if L!=0{goto r
}
bi= *_i32(a,uint32(g)+12)
bj=m.T0[bi].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if bj!=0{goto r
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(N)+20)=24
bl= *_i32(a,uint32(N))
m.T0[bl].(func(*base.Module,int32))(m,l0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
r:bn= *_i32(a,uint32(b)+32)
O=bn-1
*_i32(a,uint32(b)+32)=O
if O!=0{goto f
}
bo= *_i32(a,uint32(b)+40)
P=bo
goto z
h:i= *_i32(a,uint32(l0)+24)
U= *_i32(a,uint32(i))
V=1
*_i32(a,uint32(i))=U+V
bx=0
*_u8(a,uint32(U))=uint8(bx)
by= *_i32(a,uint32(i)+4)
W=by-V
*_i32(a,uint32(i)+4)=W
if W!=0{goto s
}
bz= *_i32(a,uint32(i)+12)
bA=m.T0[bz].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if bA!=0{goto s
}
X= *_i32(a,uint32(l0))
*_i32(a,uint32(X)+20)=24
bC= *_i32(a,uint32(X))
m.T0[bC].(func(*base.Module,int32))(m,l0)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
s:bE= *_i32(a,uint32(b)+32)
Y=bE-1
*_i32(a,uint32(b)+32)=Y
if Y!=0{goto h
}
goto i
l:l= *_i32(a,uint32(l0)+24)
aj= *_i32(a,uint32(l))
ak=1
*_i32(a,uint32(l))=aj+ak
bV=0
*_u8(a,uint32(aj))=uint8(bV)
bW= *_i32(a,uint32(l)+4)
al=bW-ak
*_i32(a,uint32(l)+4)=al
if al!=0{goto t
}
bX= *_i32(a,uint32(l)+12)
bY=m.T0[bX].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{goto t
}
am= *_i32(a,uint32(l0))
*_i32(a,uint32(am)+20)=24
b0= *_i32(a,uint32(am))
m.T0[b0].(func(*base.Module,int32))(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
t:b2= *_i32(a,uint32(b)+32)
an=b2-1
*_i32(a,uint32(b)+32)=an
if an!=0{goto l
}
b3= *_i32(a,uint32(b)+20)
ao=b3
goto A
}
func Fn31388(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var q,aI,d,aJ,aK,b,aL,O,h,e,c,aM,P,i,Q,r int32
var R,S,s,aN,T,aO,aP,t,f,aQ,U,u,aR,V,W,j int32
var v,k,aS,aT,X,aU,Y,aV,aW,w,x,aX,aY,Z,aZ,aa int32
var a0,a1,ab,ac,ad,l,y,n,a2,a3,ae,af,a4,a5,a6,z int32
var A,a7,a8,ag,ah,a9,ba,bb,ai,B,bc,C,bd,be,aj,bf int32
var bg,D,bh,bi,ak,bj,bk,E,bl,bm,al,bn,bo,F,bp,bq int32
var am,br,bs,G,bt,bu,an,bv,bw,H,bx,by,ao,bz,bA,I int32
var bB,bC,ap,bD,bE,J,bF,bG,aq,bH,bI,K,bJ,bK,ar,bL int32
var bM,L,bN,bO,as,bP,bQ,bR,o,p,at,au,g,av,aw,ax int32
var bS,ay,az,bT,N,aA,aB,aC,aD,bU,aE,aF int32
var aG,aH int64
q=0
aI=m.G0
d=aI-16
m.G0=d
aJ= *_i32(a,uint32(l0)+100)
aK= *_i32(a,uint32(l0)+16)
b=Fn30775(m,aJ,aK<<1+392,d+4)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
O= *_i32(a,uint32(d)+4)
if O==0{goto u
}
aF=O
v: *_i32(a,uint32(l1))=b
m.G0=d+16
return aF
a:return 0
u:h=0
base.MemoryFill(m,b+16,h,int32(348))
e= *_i32(a,uint32(l0)+16)
aG=0
*_i64(a,uint32(b)+368)=aG
*_i64(a,uint32(b)+376)=aG
*_i32(a,uint32(b)+384)=h
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+388)=l2
c=b+392
*_i32(a,uint32(b)+8)=c
*_u16(a,uint32(b)+364)=uint16(h)
*_i32(a,uint32(b)+4)=e
aM= *_i32(a,uint32(l0)+92)
if e==h{goto g
}
P=e&7
if 8<=uint32(e){goto w
}
R=q
x:S=P
s=R<<1+b+392
y:aN=8191
*_u16(a,uint32(s))=uint16(aN)
T=S-1
if T!=0{S=T
s=s+2
goto y
}
g:aO=Fn30785(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO!=0{goto b
}
t=25750984
f=q
z:aQ= *_i32(a,uint32(t)+8)
U= *_i32(a,uint32(aQ<<2)+uint32(_consts[193]))
u= *_i32(a,uint32(U)+4)
if u==0{goto c
}
aR= *_i32(a,uint32(t)+16)
if aR!=10{goto c
}
V= *_i32(a,uint32(u))
if V!=0{goto A
}
B:ac= *_i32(a,uint32(U)+8)
ad= *_i32(a,uint32(ac))
if ad==0{goto c
}
l=ac
y=ad
C:n=Fn30765(m,l0,y)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(d)+8)=n
if n==0{goto e
}
a3= *_i32(a,uint32(b)+4)
if uint32(a3)<=uint32(n){goto e
}
ae=c+n<<1
af=int32(*_u16(a,uint32(ae)))
if f!=af&8191{goto e
}
a4=af|16384
*_u16(a,uint32(ae))=uint16(a4)
e:a5=Fn30788(m,l0,y,d+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
z=a5
D:A= *_i32(a,uint32(d)+8)
if A==0{goto h
}
a7= *_i32(a,uint32(l)+4)
if uint32(a7)<uint32(z){goto h
}
a8= *_i32(a,uint32(b)+4)
if uint32(a8)<=uint32(A){goto i
}
ag=c+A<<1
ah=int32(*_u16(a,uint32(ag)))
if f!=ah&8191{goto i
}
a9=ah|16384
*_u16(a,uint32(ag))=uint16(a9)
i:ba=Fn30788(m,l0,z,d+8)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
z=ba
goto D
w:i=b
Q=q
E:aH=2305596714850918399
*_i64(a,uint32(i+400))=aH
*_i64(a,uint32(i+392))=aH
r=Q+8
if e&-8!=r{i=i+16
Q=r
goto E
}
if P==0{goto g
}
R=r
goto x
b:bR= *_i32(a,uint32(b)+388)
o= *_i32(a,uint32(bR)+12)
if o==8191{goto d
}
p= *_i32(a,uint32(b)+4)
if p==0{goto d
}
at=0
if p!=1{goto F
}
aA=at
G:aB=c+aA<<1
aC=int32(*_u16(a,uint32(aB)))
aD=8191
if aC&aD!=aD{goto d
}
bU=aC&57344|o
*_u16(a,uint32(aB))=uint16(bU)
d:aE=0
*_i32(a,uint32(b)+12)=aE
*_i32(a,uint32(l0)+92)=aM
aF=aE
goto v
H:C=Fn30765(m,l0,48)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
if C==0{goto j
}
be= *_i32(a,uint32(b)+4)
if uint32(be)<=uint32(C){goto j
}
aj=c+C<<1
bf=int32(*_u16(a,uint32(aj)))
bg=bf|32768
*_u16(a,uint32(aj))=uint16(bg)
j:D=Fn30765(m,l0,49)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if D==0{goto k
}
bi= *_i32(a,uint32(b)+4)
if uint32(bi)<=uint32(D){goto k
}
ak=c+D<<1
bj=int32(*_u16(a,uint32(ak)))
bk=bj|32768
*_u16(a,uint32(ak))=uint16(bk)
k:E=Fn30765(m,l0,50)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if E==0{goto l
}
bm= *_i32(a,uint32(b)+4)
if uint32(bm)<=uint32(E){goto l
}
al=c+E<<1
bn=int32(*_u16(a,uint32(al)))
bo=bn|32768
*_u16(a,uint32(al))=uint16(bo)
l:F=Fn30765(m,l0,51)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
if F==0{goto m
}
bq= *_i32(a,uint32(b)+4)
if uint32(bq)<=uint32(F){goto m
}
am=c+F<<1
br=int32(*_u16(a,uint32(am)))
bs=br|32768
*_u16(a,uint32(am))=uint16(bs)
m:G=Fn30765(m,l0,52)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if G==0{goto n
}
bu= *_i32(a,uint32(b)+4)
if uint32(bu)<=uint32(G){goto n
}
an=c+G<<1
bv=int32(*_u16(a,uint32(an)))
bw=bv|32768
*_u16(a,uint32(an))=uint16(bw)
n:H=Fn30765(m,l0,53)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
if H==0{goto o
}
by= *_i32(a,uint32(b)+4)
if uint32(by)<=uint32(H){goto o
}
ao=c+H<<1
bz=int32(*_u16(a,uint32(ao)))
bA=bz|32768
*_u16(a,uint32(ao))=uint16(bA)
o:I=Fn30765(m,l0,54)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
if I==0{goto p
}
bC= *_i32(a,uint32(b)+4)
if uint32(bC)<=uint32(I){goto p
}
ap=c+I<<1
bD=int32(*_u16(a,uint32(ap)))
bE=bD|32768
*_u16(a,uint32(ap))=uint16(bE)
p:J=Fn30765(m,l0,55)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
if J==0{goto q
}
bG= *_i32(a,uint32(b)+4)
if uint32(bG)<=uint32(J){goto q
}
aq=c+J<<1
bH=int32(*_u16(a,uint32(aq)))
bI=bH|32768
*_u16(a,uint32(aq))=uint16(bI)
q:K=Fn30765(m,l0,56)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if K==0{goto r
}
bK= *_i32(a,uint32(b)+4)
if uint32(bK)<=uint32(K){goto r
}
ar=c+K<<1
bL=int32(*_u16(a,uint32(ar)))
bM=bL|32768
*_u16(a,uint32(ar))=uint16(bM)
r:L=Fn30765(m,l0,57)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if L==0{goto b
}
bO= *_i32(a,uint32(b)+4)
if uint32(bO)<=uint32(L){goto b
}
as=c+L<<1
bP=int32(*_u16(a,uint32(as)))
bQ=bP|32768
*_u16(a,uint32(as))=uint16(bQ)
goto b
c:B=f+1
bc= *_i32(a,uint32(B<<2)+uint32(_consts[194]))
if B!=87{t=bc
f=B
goto z
}
goto H
A:W=f|8192
j=u
v=V
I:k=Fn30765(m,l0,v)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(d)+12)=k
if k==0{goto f
}
aT= *_i32(a,uint32(b)+4)
if uint32(aT)<=uint32(k){goto f
}
X=c+k<<1
aU=int32(*_u16(a,uint32(X)))
Y=8191
if aU&Y!=Y{goto f
}
*_u16(a,uint32(X))=uint16(W)
f:aV=Fn30788(m,l0,v,d+12)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
w=aV
J:x= *_i32(a,uint32(d)+12)
if x==0{goto s
}
aX= *_i32(a,uint32(j)+4)
if uint32(aX)<uint32(w){goto s
}
aY= *_i32(a,uint32(b)+4)
if uint32(aY)<=uint32(x){goto t
}
Z=c+x<<1
aZ=int32(*_u16(a,uint32(Z)))
aa=8191
if aZ&aa!=aa{goto t
}
*_u16(a,uint32(Z))=uint16(W)
t:a0=Fn30788(m,l0,w,d+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
w=a0
goto J
K:ab= *_i32(a,uint32(j)+8)
if ab!=0{j=j+8
v=ab
goto I
}
goto B
s:goto K
L:ai= *_i32(a,uint32(l)+8)
if ai!=0{l=l+8
y=ai
goto C
}
goto c
h:goto L
F:au=at
g=b+394
M:av=g-2
aw=int32(*_u16(a,uint32(av)))
ax=8191
if aw&ax==ax{goto N
}
O:ay=int32(*_u16(a,uint32(g)))
az=8191
if ay&az==az{goto P
}
Q:N=au+2
if p&-2!=N{au=N
g=g+4
goto M
}
if p&1==0{goto d
}
aA=N
goto G
N:bS=aw&57344|o
*_u16(a,uint32(av))=uint16(bS)
goto O
P:bT=ay&57344|o
*_u16(a,uint32(g))=uint16(bT)
goto Q
}
func Fn31728(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,bn,bo,bp,b,bq,br,bs,bt,bu,bv,bw,bx,by,e,bz int32
var bA,bB,bC,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,v,Z,aa int32
var bN,bO,bP,d,bQ,ab,bR,bS,w,bT,bU,ac,bV,ad,bW,x int32
var ae,bX,af,ag,bY,bZ,ah,b0,j,b1,y,ai,aj,ak,al,z int32
var b2,b3,am,b4,b5,an,A,ao,k,b6,ap,B,C,f,r,s int32
var aq,ar,b7,D,E,as,at,au,av,b8,b9,ca,cb,cc,cd,ce int32
var cf,cg,aw,ax,ay,ch,az,aA,aB,ci,cj,ck,aC,cl,cm,aD int32
var F,G,aE,aF,l,t,H,I,n,aG,aH,J,aI,K,L,N int32
var aJ,O,P,aK,aL,aM,aN,Q,aO,o,R,aP,aQ,aR,aS,aT int32
var cn,S,p,co,cp,cq,cr,T,aU,U,q,cs,ct,cu,cv,cw int32
var cx,aV,V,aW,aX,aY,aZ,cy,a0,cz,a1,cA,cB,cC,a2,cD int32
var a3,W,X,g,h,cE,cF,Y,a4,cG,a5,a6,a7,u,a8,a9 int32
var cH,c int32
var ba,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm int64
i=0
bn=m.G0
bo=m.G4
if bn-bo<65536{goto o
}
bp=m.G0
b=bp-32
m.G0=b
bq= *_i32(a,uint32(l2))
if 0<bq{c=i
goto a
}
if l1!=3{goto h
}
br=int32(*_i8(a,uint32(l0)+101))
bs=int32(*_i8(a,uint32(l0)+117))
if bs<br{goto h
}
bt= *_i32(a,uint32(l0)+72)
e=bt
p:bz=1
*_u8(a,uint32(l0)+119)=uint8(bz)
*_i32(a,uint32(l0)+80)=e
if 5368710<=e{goto q
}
bA=int32(*_u8(a,uint32(l0)+140))
if bA&8!=0{goto i
}
bB=int32(*_u8(a,uint32(l0)+102))
if bB!=0{goto i
}
bC=int32(*_u8(a,uint32(l0)+123))
if bC==0{goto r
}
i:bD= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(bD)+140)
bF=m.T0[bE].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
bG=m.ExcPending
if bG!=0{goto b
}
bH= *_i32(a,uint32(l2))
if bH<=0{v=bF
goto j
}
c=i
a:m.G0=b+32
return c
o:base.Wasm_trap_unreachable()
for{}
h:bu= *_i32(a,uint32(l0))
bv= *_i32(a,uint32(bu)+172)
bw=m.T0[bv].(func(*base.Module,int32,int32)int32)(m,l0,l2)
a=m.M
bx=m.ExcPending
if bx!=0{goto b
}
by= *_i32(a,uint32(l2))
if 0<by{c=i
goto a
}
e=bw
goto p
b:return 0
q: *_i32(a,uint32(l2))=1
c=i
goto a
j:Z=base.B2i32(l1==8)|base.B2i32(l1&-2==4)
if Z!=0{goto s
}
aa=0
t:bN= *_i32(a,uint32(l0))
bO= *_i32(a,uint32(bN)+160)
ba=m.T0[bO].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,e,aa,Z,l2)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
d=base.I32_wrap_i64(ba)
*_i32(a,uint32(b)+28)=d
bQ= *_i32(a,uint32(l2))
if 0<bQ{c=i
goto a
}
switch l1-5{case 0:goto u
case 1:goto v
default:}
bb=32
bc=base.I64_rem_s((ba<<(uint(bb)%64)+4294967296)>>(uint(bb)%64)+1,int64(7))
bZ=int32(*_u16(a,uint32(l0)+141))
ah=0
b0=m.G0
j=b0-16
m.G0=j
b1= *_i32(a,uint32(l2))
if ah<b1{k=ah
goto d
}
*_i32(a,uint32(j)+12)=0
y=int32(*_i8(a,uint32(l0)+107))
ai=int32(*_i8(a,uint32(l0)+118))
if ai!=0{goto w
}
x:if y<=0{goto e
}
al= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(j)+12)=al
z=0
b2=int32(*_u16(a,uint32(l0)+141))
b3=Fn34595(m,al,z-int32(uint32(b2)>>3)&15,j+12)
a=m.M
if b3==z{goto e
}
*_i32(a,uint32(l2))=1
k=z
d:m.G0=j+16
b6= *_i32(a,uint32(l2))
if 0<b6{c=i
goto a
}
if bc<0{goto y
}
ap=1
z:B=int32(uint32(bZ)>>3)&15
C=(base.I32_wrap_i64(bc)+ap)&255-B
if C<0{goto A
}
f=C
B:r=k-f
s=r+1
*_i32(a,uint32(b)+24)=s
if l1==8{goto C
}
if l1!=3{g=d
h=f
goto c
}
ci=int32(*_u8(a,uint32(l0)+140))
if ci&8==0{goto D
}
E:ck=25832048
aC= *(*int32)(unsafe.Add(a,_consts[195]))
if aC== -1{goto F
}
cl=int32(*_i8(a,uint32(l0)+104))
cm=int32(*_i8(a,uint32(l0)+105))
aD=aC
F=25832052
G=0
G:aE=ck+G*384
aF=0
l=aD
t=24
H=F
I=aF
n=aF
H:aG=base.B2i32(31<l)<<2
aH= *_i32(a,uint32(aG+(aE+I<<5)))
if aH== -1{goto I
}
J=0
aI=aH
K=aG+H
J:L=int32(*_i8(a,uint32(aI+(l0+100))))
if L==0{o=t
R=n
goto k
}
if L<J{goto K
}
N=L
L:aJ= *_i32(a,uint32(K))
if aJ!= -1{J=N
aI=aJ
K=K+4
goto J
}
O=N
M:if O<=n{o=t
R=n
goto k
}
if l<32{goto N
}
P=l&31
aK=base.B2i32(P!=5)|base.B2i32(base.I32_extend8_s(cl)<base.I32_extend8_s(cm))
if aK!=0{goto O
}
aL=t
P:if aK!=0{goto Q
}
aM=5
R:aN=aM
Q=aL
S:if aN==Q{goto T
}
aO=n
U:o=Q
R=aO
k:aP=I+1
aQ= *_i32(a,uint32(aE+aP<<5))
if aQ!= -1{l=aQ
t=o
H=H+32
I=aP
n=R
goto H
}
aR=G+1
aS= *_i32(a,uint32(aR*384)+uint32(_consts[195]))
if aS!= -1{goto V
}
W:aT=o
X:if aT==17{g=d
h=f
goto c
}
cn=int32(*_u8(a,uint32(l0)+117))
if cn==1{g=d
h=f
goto c
}
Y:S= *_i32(a,uint32(l0)+16)
p=0
co= *_i32(a,uint32(l0))
cp= *_i32(a,uint32(co)+160)
bf=m.T0[cp].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,e+1,p,p,l2)
a=m.M
cq=m.ExcPending
if cq!=0{goto b
}
cr= *_i32(a,uint32(l2))
if 0<cr{c=p
goto a
}
T=base.I32_wrap_i64(bf)
bg=32
bh=base.I64_rem_s((bf<<(uint(bg)%64)+4294967296)>>(uint(bg)%64)+1,int64(7))
if S==1{goto Z
}
ct= *_i32(a,uint32(l0))
cu= *_i32(a,uint32(ct)+80)
cv=m.T0[cu].(func(*base.Module,int32,int32)int32)(m,l0,3)
a=m.M
cw=m.ExcPending
if cw!=0{goto b
}
if S<cv{g=d
h=f
goto c
}
*_i32(a,uint32(b)+20)=s
cx=int32(*_u8(a,uint32(l0)+143))
if 7-f<cx{goto aa
}
V=s
ab:bi=base.I64_extend_i32_s(int32(7))*base.I64_extend_i32_s(S-1)
*_u32(a,uint32(b+16))=uint32(bi)
if uint64(bi-2147483648)<18446744069414584320{goto f
}
aW= *_i32(a,uint32(b)+16)
aX=aW+V
*_i32(a,uint32(b+20))=aX
if base.B2i32(V<0)^base.B2i32(aX<aW)!=0{goto f
}
aY= *_i32(a,uint32(b)+20)
aZ=d+aY
*_i32(a,uint32(b+20))=aZ
if base.B2i32(aY<0)^base.B2i32(aZ<d)!=0{goto f
}
cy= *_i32(a,uint32(b)+20)
if cy<=T{g=d
h=f
goto c
}
a0=e+ -1
*_i32(a,uint32(b+12))=a0
if 1^base.B2i32(a0<e)==0{goto ac
}
*_i32(a,uint32(l2))=1
c=p
goto a
r:bI= *_i32(a,uint32(l0))
bJ= *_i32(a,uint32(bI)+196)
bK=m.T0[bJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,e,l2)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
bM= *_i32(a,uint32(l2))
if 0<bM{c=i
goto a
}
v=bK
goto j
s:aa=v
goto t
v:af= *_i32(a,uint32(l0)+28)
ag=af+d
*_i32(a,uint32(b+24))=ag
if base.B2i32(d<0)^base.B2i32(ag<af)!=0{goto ad
}
bY= *_i32(a,uint32(b)+24)
c=bY
goto a
u:ab=int32(*_u8(a,uint32(l0)+105))
bR=int32(*_u8(a,uint32(l0)+140))
if ab|bR&8!=0{goto ae
}
bT= *_i32(a,uint32(l0))
bU= *_i32(a,uint32(bT)+200)
ac=m.T0[bU].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,v,l2)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
*_i32(a,uint32(b)+24)=ac
ad=0
bW= *_i32(a,uint32(l2))
if ad<bW{c=ad
goto a
}
x=ac
af:ae=x+d
*_i32(a,uint32(b+24))=ae
if base.B2i32(d<0)^base.B2i32(ae<x)!=0{goto ag
}
bX= *_i32(a,uint32(b)+24)
c=bX
goto a
ae:if 0<base.I32_extend8_s(ab){goto ah
}
w=1
ai: *_i32(a,uint32(b)+24)=w
x=w
goto af
ah:bS= *_i32(a,uint32(l0)+24)
w=bS
goto ai
ag: *_i32(a,uint32(l2))=1
c=0
goto a
ad: *_i32(a,uint32(l2))=1
c=i
goto a
e:b5= *_i32(a,uint32(j)+12)
an=7
A=base.I32_rem_s(b5,an)
if A<0{goto aj
}
ao=A
ak:k=ao
goto d
al:am= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(j)+12)=am
b4=Fn34595(m,am,-1,j+12)
a=m.M
if b4==0{goto e
}
*_i32(a,uint32(l2))=1
k=0
goto d
w:aj=0
if aj<y{goto am
}
ak=aj
an:if ak<ai{goto al
}
goto x
am:ak=y
goto an
aj:ao=A+an
goto ak
y:ap=8
goto z
A:f=C+7
goto B
l:c=p
goto a
g:a8= *_i32(a,uint32(b)+24)
a9=u+a8
*_i32(a,uint32(b+28))=a9
if base.B2i32(a8<0)^base.B2i32(a9<u)!=0{goto ao
}
cH= *_i32(a,uint32(b)+28)
c=cH
goto a
C:if 2147483647<=uint32(r){goto ap
}
ar=s
aq:b7=int32(*_i8(a,uint32(l0)+108))
if 0<b7{goto ar
}
as=1
as:bd=base.I64_extend_i32_s(as-1)*base.I64_extend_i32_s(int32(7))
*_u32(a,uint32(b+20))=uint32(bd)
if base.B2i32(uint64(bd-2147483648)<18446744069414584320)==0{goto at
}
au: *_i32(a,uint32(l2))=1
c=0
goto a
ap:aq=r+8
*_i32(a,uint32(b)+24)=aq
ar=aq
goto aq
av:b8= *_i32(a,uint32(l0))
b9= *_i32(a,uint32(b8)+144)
ca=m.T0[b9].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l2)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
cc= *_i32(a,uint32(l0))
cd= *_i32(a,uint32(cc)+164)
ce=m.T0[cd].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,e,ca,l2)
a=m.M
cf=m.ExcPending
if cf!=0{goto b
}
cg= *_i32(a,uint32(l2))
if 0<cg{c=D
goto a
}
aw=base.I32_div_s(ce-ar,int32(7))
ax=E+1
ay=aw+ax
*_i32(a,uint32(b+20))=ay
if base.B2i32(ax<0)^base.B2i32(ay<aw)!=0{goto m
}
ch= *_i32(a,uint32(b)+20)
be=base.I64_extend_i32_s(int32(7))*base.I64_extend_i32_s(ch)
*_u32(a,uint32(b+20))=uint32(be)
if uint64(be-2147483648)<18446744069414584320{goto m
}
az= *_i32(a,uint32(b)+24)
aA= *_i32(a,uint32(b)+20)
aB=az+aA
*_i32(a,uint32(b+24))=aB
if base.B2i32(aA<0)^base.B2i32(aB<az)==0{u=d
goto g
}
m: *_i32(a,uint32(l2))=1
c=D
goto a
ar:D=0
E= *_i32(a,uint32(l0)+36)
if E<D{goto av
}
as=E
goto as
at:at= *_i32(a,uint32(b)+24)
au= *_i32(a,uint32(b)+20)
av=at+au
*_i32(a,uint32(b+24))=av
if base.B2i32(au<0)^base.B2i32(av<at)==0{u=d
goto g
}
goto au
c:cE=int32(*_u8(a,uint32(l0)+143))
if 7-h<cE{goto aw
}
ax:Y= *_i32(a,uint32(l0+4+l1<<2))
*_i32(a,uint32(b)+20)=Y
a4=Y+ -1
*_i32(a,uint32(b+20))=a4
if 1^base.B2i32(a4<Y)!=0{goto n
}
cG= *_i32(a,uint32(b)+20)
bm=base.I64_extend_i32_s(cG)*base.I64_extend_i32_s(int32(7))
*_u32(a,uint32(b+20))=uint32(bm)
if uint64(bm-2147483648)<18446744069414584320{goto n
}
a5= *_i32(a,uint32(b)+24)
a6= *_i32(a,uint32(b)+20)
a7=a5+a6
*_i32(a,uint32(b+24))=a7
if base.B2i32(a6<0)^base.B2i32(a7<a5)==0{u=g
goto g
}
n: *_i32(a,uint32(l2))=1
c=0
goto a
D:cj=int32(*_u8(a,uint32(l0)+117))
if cj==0{goto Y
}
goto E
F:aT=24
goto X
I:O=0
goto M
K:N=J
goto L
N:aN=l
Q=l
goto S
O:aL=P
goto P
Q:aM=P
goto R
T:aO=O
goto U
V:if o==24{aD=aS
F=F+384
G=aR
goto G
}
goto W
Z:if bh<0{goto ay
}
aU=1
az:U=(base.I32_wrap_i64(bh)+aU)&255-B
if U<0{goto aA
}
q=U
aB:if q<=0{g=d
h=f
goto c
}
cs=int32(*_u8(a,uint32(l0)+143))
if 7-q<cs{g=d
h=f
goto c
}
*_i32(a,uint32(b)+28)=T
*_i32(a,uint32(b)+24)=k-q+1
g=T
h=q
goto c
ay:aU=8
goto az
aA:q=U+7
goto aB
aa:aV=r+8
*_i32(a,uint32(b)+20)=aV
V=aV
goto ab
ac:cz= *_i32(a,uint32(b)+12)
a1=0
cA= *_i32(a,uint32(l0))
cB= *_i32(a,uint32(cA)+160)
bj=m.T0[cB].(func(*base.Module,int32,int32,int32,int32,int32)int64)(m,l0,cz,a1,a1,l2)
a=m.M
cC=m.ExcPending
if cC!=0{goto b
}
a2=base.I32_wrap_i64(bj)
*_i32(a,uint32(b)+28)=a2
cD= *_i32(a,uint32(l2))
if 0<cD{goto l
}
bk=32
bl=base.I64_rem_s((bj<<(uint(bk)%64)+4294967296)>>(uint(bk)%64)+1,int64(7))
if bl<0{goto aC
}
a3=1
aD:W=(a3+base.I32_wrap_i64(bl))&255-B
if W<0{goto aE
}
X=W
aF: *_i32(a,uint32(b)+24)=k-X+1
g=a2
h=X
goto c
f: *_i32(a,uint32(l2))=1
goto l
aC:a3=8
goto aD
aE:X=W+7
goto aF
aw:cF= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+24)=cF+7
goto ax
ao: *_i32(a,uint32(l2))=1
c=0
goto a
}
func Fn33964(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,bm,b,j,k,R,S,x,bn,p,T,bo,U,bp,V,bq int32
var W,X,Y,y,Z,z,f,br,aa,ab,l,bs,q,g,ac,bt int32
var ad,bu,ae,bv,r,bw,af,bx,ag,n,ah,by,ai,aj,bz,bA int32
var bB,bC,bD,bE,bF,bG,bH,bI,ak,A,bJ,s,al,bK,am,bL int32
var an,bM,ao,ap,B,bN,C,aq,bO,ar,as,bP,at,au,bQ,av int32
var aw,d,bR,D,bS,ax,ay,h,bT,E,F,bU,G,az,e,aA int32
var aB,aC,i,o,bV,aD,aE,aF,bW,aG,bX,bY,bZ,H,aH,b0 int32
var aI,b1,b2,b3,aJ,I,b4,aK,aL,J,b5,aM,aN,b6,b7,K int32
var b8,b9,ca,cb,aO,L,cc,t,aP,cd,aQ,ce,aR,cf,aS,aT int32
var cg,ch,aU,N,ci,u,aV,cj,aW,ck,aX,cl,aY,aZ,cm,a0 int32
var a1,cn,a2,a3,a4,co,cp,O,cq,a5,a6,a7,cr,a8,a9,cs int32
var ct,ba,cu,bb,bc,cv,cw,cx,bd,be,bf,cy,bg,bh,bi,cz int32
var cA,bj,cB,bk,bl,cC,cD,c,cE,v,w,cF,cG,cH,cI,cJ int32
var cK,cL,cM,P,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bH,b2,b6,b8,ca,cg,co,cv,cC,cF,cH,cJ,cL,cN,cP,cR
_,_=cT,cV
Q=0
bm=m.G0
b=bm-496
m.G0=b
j=2
*_u16(a,uint32(b)+436)=uint16(j)
k=26254004
*_i32(a,uint32(b)+432)=k
*_u16(a,uint32(b)+372)=uint16(j)
*_i32(a,uint32(b)+368)=k
*_u16(a,uint32(b)+308)=uint16(j)
*_i32(a,uint32(b)+304)=k
*_u16(a,uint32(b)+244)=uint16(j)
*_i32(a,uint32(b)+240)=k
*_u16(a,uint32(b)+180)=uint16(j)
*_i32(a,uint32(b)+176)=k
R= *_i32(a,uint32(l1))
S=int32(*_u16(a,uint32(l0)+4))
x=base.I32_extend16_s(S)
if S&17!=0{p=Q
goto h
}
if x&2!=0{p=l0+6
goto h
}
bn= *_i32(a,uint32(l0)+16)
p=bn
h:T= *_i32(a,uint32(l1))
bo= *_i32(a,uint32(l0)+8)
if x<0{goto s
}
U=x>>5
t:bp=Fn34581(m,p+T<<1,U-T)
a=m.M
*_i32(a,uint32(l1))=(bp-p)>>1
V= *_i32(a,uint32(l1))
bq= *_i32(a,uint32(l0)+8)
W=int32(*_i16(a,uint32(l0)+4))
if W<0{goto u
}
X=W>>5
v:if V==X{goto c
}
Y=V
y=Q
w:Z=Y
z=0
x:f=Z
y:br= *_i32(a,uint32(b)+184)
aa=int32(*_i16(a,uint32(b)+180))
if aa<0{goto z
}
ab=aa>>5
A:if ab!=0{goto i
}
l=f+1
bs= *_i32(a,uint32(l0)+8)
q=int32(*_i16(a,uint32(l0)+4))
if q<0{goto B
}
g=q>>5
C:if g<=l{goto j
}
if uint32(g)<=uint32(f){goto j
}
ac=1
bt= *_i32(a,uint32(l0)+16)
if q&2!=0{goto D
}
ad=bt
E:bu=int32(*_u16(a,uint32(f<<(uint(ac)%32)+ad)))
if bu==91{n=ac
goto d
}
j:if g<f+5{goto e
}
if uint32(g)<=uint32(f){goto e
}
ae=0
bv= *_i32(a,uint32(l0)+16)
if q&2!=0{goto F
}
r=bv
G:bw=int32(*_u16(a,uint32(r+f<<1)))
switch bw-91{case 0:goto H
case 1:goto I
default:n=ae
}
d:ah=n
J:if ah==0{goto i
}
*_i32(a,uint32(b)+172)= -1
by= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+168)=by
*_i32(a,uint32(b)+164)=25935596
ai=0
*_i32(a,uint32(b)+160)=ai
aj=Fn35476(m,b+8,l0,b+164,ai,b+160)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA= *_i32(a,uint32(b)+160)
if 0<bA{goto K
}
bB= *_i32(a,uint32(l1))
bC= *_i32(a,uint32(b)+168)
bD= *_i32(a,uint32(l0))
bE= *_i32(a,uint32(bD)+12)
m.T0[bE].(func(*base.Module,int32,int32,int32,int32))(m,l0,bB,bC,b+176)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG= *_i32(a,uint32(b)+168)
*_i32(a,uint32(l1))=bG
bH=Fn35414(m,aj)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
ak=int32(*_u16(a,uint32(l0)+4))
A=base.I32_extend16_s(ak)
if ak&17!=0{s=0
goto k
}
if A&2!=0{s=l0+6
goto k
}
bJ= *_i32(a,uint32(l0)+16)
s=bJ
k:al= *_i32(a,uint32(l1))
bK= *_i32(a,uint32(l0)+8)
if A<0{goto L
}
am=A>>5
M:bL=Fn34581(m,s+al<<1,am-al)
a=m.M
*_i32(a,uint32(l1))=(bL-s)>>1
an= *_i32(a,uint32(l1))
bM= *_i32(a,uint32(l0)+8)
ao=int32(*_i16(a,uint32(l0)+4))
if ao<0{goto N
}
ap=ao>>5
O:if an!=ap{f=an
goto y
}
c:cm= *_i32(a,uint32(b)+440)
a0=int32(*_i16(a,uint32(b)+436))
if a0<0{goto P
}
a1=a0>>5
Q:if a1!=0{goto R
}
S:O=int32(*_i16(a,uint32(b)+308))
cq= *_i32(a,uint32(b)+376)
a5=int32(*_i16(a,uint32(b)+372))
if a5<0{goto T
}
a6=a5>>5
U:if a6==0{goto V
}
bd=O
be=1
W:bf=0
cy= *_i32(a,uint32(b)+312)
bg=base.I32_extend16_s(bd)
if bg<bf{goto X
}
bh=bg>>5
Y:if bh==0{goto Z
}
aa:c=Fn34278(m,264)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if c==0{P=bf
goto l
}
v=2
*_u16(a,uint32(c)+200)=uint16(v)
*_u16(a,uint32(c)+136)=uint16(v)
*_u16(a,uint32(c)+72)=uint16(v)
*_u16(a,uint32(c)+8)=uint16(v)
w=26254004
*_i32(a,uint32(c)+196)=w
*_i32(a,uint32(c)+132)=w
*_i32(a,uint32(c)+68)=w
*_i32(a,uint32(c)+4)=w
cF=Fn35527(m,c+4,b+368)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
cH=Fn35527(m,c+68,b+304)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
cJ=Fn35527(m,c+132,b+240)
a=m.M
cK=m.ExcPending
if cK!=0{goto a
}
*_u8(a,uint32(c)+260)=uint8(be)
cL=Fn35527(m,c+196,b+176)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
P=c
l:cN=Fn35521(m,b+176)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn35521(m,b+240)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR=Fn35521(m,b+304)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT=Fn35521(m,b+368)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV=Fn35521(m,b+432)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
m.G0=b+496
return P
s:U=bo
goto t
m:P=0
goto l
u:X=bq
goto v
n: *_i32(a,uint32(l1))=B+1
aU=int32(*_u16(a,uint32(l0)+4))
N=base.I32_extend16_s(aU)
if aU&17!=0{u=0
goto o
}
if N&2!=0{u=l0+6
goto o
}
ci= *_i32(a,uint32(l0)+16)
u=ci
o:aV= *_i32(a,uint32(l1))
cj= *_i32(a,uint32(l0)+8)
if N<0{goto ab
}
aW=N>>5
ac:ck=Fn34581(m,u+aV<<1,aW-aV)
a=m.M
*_i32(a,uint32(l1))=(ck-u)>>1
aX= *_i32(a,uint32(l1))
cl= *_i32(a,uint32(l0)+8)
aY=int32(*_i16(a,uint32(l0)+4))
if aY<0{goto ad
}
aZ=aY>>5
ae:if aX!=aZ{Z=aX
z=as
goto x
}
goto c
K: *_i32(a,uint32(l1))=R
cg=Fn35414(m,aj)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
goto m
i:if z==0{goto af
}
ag:d=b+8
bR=2
*_u16(a,uint32(d)+4)=uint16(bR)
*_i32(a,uint32(d))=26254004
D= *_i32(a,uint32(l1))
bS= *_i32(a,uint32(l0)+8)
ax=int32(*_i16(a,uint32(l0)+4))
if ax<0{goto ah
}
ay=ax>>5
ai:if ay<=D{J=D
goto p
}
h=D
aj:bT= *_i32(a,uint32(l0)+8)
E=int32(*_i16(a,uint32(l0)+4))
if E<0{goto ak
}
F=E>>5
al:if uint32(F)<=uint32(h){i=65535
goto b
}
bU= *_i32(a,uint32(l0)+16)
if E&2!=0{goto am
}
G=bU
an:az=G+h<<1
e=int32(*_u16(a,uint32(az)))
if e&63488!=55296{i=e
goto b
}
if e&1024==0{goto ao
}
if h<=0{i=e
goto b
}
aC=int32(*_u16(a,uint32(az-2)))
if aC&64512!=55296{i=e
goto b
}
i=e+aC<<10-56613888
b:o=i
ap:bV= *_i32(a,uint32(d)+8)
aD=int32(*_i16(a,uint32(d)+4))
if aD<0{goto aq
}
aE=aD>>5
ar:if aE==0{goto as
}
aI=1
b1=Fn34921(m,o,aI)
a=m.M
if int32(uint32(b1)>>25)&aI==0{J=h
goto p
}
at:b2=Fn35532(m,d,o)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if uint32(o)<65536{goto au
}
aJ=2
av:I=aJ+h
b4= *_i32(a,uint32(l0)+8)
aK=int32(*_i16(a,uint32(l0)+4))
if aK<0{goto aw
}
aL=aK>>5
ax:if I<aL{h=I
goto aj
}
J=I
p: *_i32(a,uint32(l1))=J
f:b5= *_i32(a,uint32(b)+16)
aM=int32(*_i16(a,uint32(b)+12))
if aM<0{goto ay
}
aN=aM>>5
az:if aN==0{goto aA
}
switch z-45{case 0:goto aB
case 1:goto aC
case 2:goto aD
default:}
K=b+432
q:b8=Fn35527(m,K,b+8)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn35521(m,b+8)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
aO=int32(*_u16(a,uint32(l0)+4))
L=base.I32_extend16_s(aO)
if aO&17!=0{t=0
goto r
}
if L&2!=0{t=l0+6
goto r
}
cc= *_i32(a,uint32(l0)+16)
t=cc
r:aP= *_i32(a,uint32(l1))
cd= *_i32(a,uint32(l0)+8)
if L<0{goto aE
}
aQ=L>>5
aF:ce=Fn34581(m,t+aP<<1,aQ-aP)
a=m.M
*_i32(a,uint32(l1))=(ce-t)>>1
aR= *_i32(a,uint32(l1))
cf= *_i32(a,uint32(l0)+8)
aS=int32(*_i16(a,uint32(l0)+4))
if aS<0{goto aG
}
aT=aS>>5
aH:if aR!=aT{Y=aR
y=y+1
goto w
}
goto c
z:ab=br
goto A
B:g=bs
goto C
D:ad=l0+6
goto E
I:if uint32(g)<=uint32(l){n=ae
goto d
}
ag=int32(*_u16(a,uint32(r+l<<1)))
n=base.B2i32(ag&65503==80)|base.B2i32(ag==78)
goto d
e:ah=0
goto J
H:if uint32(g)<=uint32(l){goto e
}
af=1
bx=int32(*_u16(a,uint32(r+l<<(uint(af)%32))))
if bx==58{n=af
goto d
}
goto e
F:r=l0+6
goto G
a:return 0
L:am=bK
goto M
N:ap=bM
goto O
af:B= *_i32(a,uint32(l1))
bN= *_i32(a,uint32(l0)+8)
C=int32(*_i16(a,uint32(l0)+4))
if C<0{goto aI
}
aq=C>>5
aJ:if uint32(aq)<=uint32(B){goto g
}
bO= *_i32(a,uint32(l0)+16)
if C&2!=0{goto aK
}
ar=bO
aL:as=int32(*_u16(a,uint32(B<<1+ar)))
switch as-45{case 0:goto aM
default:case 2:goto aN
}
g:if y!=0{goto c
}
goto ag
aI:aq=bN
goto aJ
aM:bQ= *_i32(a,uint32(b)+312)
av=int32(*_i16(a,uint32(b)+308))
if av<0{goto aO
}
aw=av>>5
aP:if aw==0{goto n
}
goto g
aN:bP= *_i32(a,uint32(b)+248)
at=int32(*_i16(a,uint32(b)+244))
if at<0{goto aQ
}
au=at>>5
aR:if au!=0{goto g
}
goto n
aK:ar=l0+6
goto aL
aQ:au=bP
goto aR
aO:aw=bQ
goto aP
ah:ay=bS
goto ai
ak:F=bT
goto al
am:G=l0+6
goto an
ao:aA=h+1
if aA==F{i=e
goto b
}
aB=int32(*_u16(a,uint32(G+aA<<1)))
if aB&64512!=56320{i=e
goto b
}
o=e<<10+aB-56613888
goto ap
aq:aE=bV
goto ar
as:aF=1
bW=Fn34921(m,o,aF)
a=m.M
if int32(uint32(bW)>>24)&aF!=0{goto at
}
aG=int32(*_u16(a,uint32(d)+4))
if aG&1!=0{goto aS
}
bZ= *_i32(a,uint32(d)+8)
H=base.I32_extend16_s(aG)
if H<0{goto aT
}
aH=H>>5
aU:if aH==0{goto f
}
b0=H&30
*_u16(a,uint32(d)+4)=uint16(b0)
goto f
aS:bX=int32(*_u8(a,uint32(d)+4))
if bX&1!=0{goto aV
}
aW:goto f
aV:bY=2
*_u16(a,uint32(d)+4)=uint16(bY)
goto aW
aT:aH=bZ
goto aU
au:aJ=1
goto av
aw:aL=b4
goto ax
ay:aN=b5
goto az
aA:b6=Fn35521(m,b+8)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
goto c
aC:base.Wasm_trap_unreachable()
for{}
aD:K=b+240
goto q
aB:K=b+304
goto q
aE:aQ=cd
goto aF
aG:aT=cf
goto aH
ab:aW=cj
goto ac
ad:aZ=cl
goto ae
P:a1=cm
goto Q
R:cn= *_i32(a,uint32(b)+312)
a2=int32(*_i16(a,uint32(b)+308))
if a2<0{goto aX
}
a3=a2>>5
aY:if a3!=0{goto aZ
}
a4=b+304
a0:co=Fn35527(m,a4,b+432)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
goto S
aX:a3=cn
goto aY
aZ:a4=b+368
goto a0
T:a6=cq
goto U
V:a7=0
cr= *_i32(a,uint32(b)+312)
if O<a7{goto a1
}
a8=O>>5
a2:if a8==0{goto a3
}
a9=b+368
cs=int32(*_u8(a,uint32(a9)+4))
if cs&1!=0{goto a4
}
a5:ba=0
cu= *_i32(a,uint32(b)+376)
bb=int32(*_i16(a,uint32(b)+372))
if bb<ba{goto a6
}
bc=bb>>5
a7:cv=Fn35518(m,b+368,ba,bc,25890002,0,3)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=int32(*_u16(a,uint32(b)+308))
bd=cx
be=a7
goto W
a1:a8=cr
goto a2
a3: *_i32(a,uint32(l1))=R
goto m
a4:ct=2
*_u16(a,uint32(a9)+4)=uint16(ct)
goto a5
a6:bc=cu
goto a7
X:bh=cy
goto Y
Z:bi=b+304
cz=int32(*_u8(a,uint32(bi)+4))
if cz&1!=0{goto a8
}
a9:bj=0
cB= *_i32(a,uint32(b)+312)
bk=int32(*_i16(a,uint32(b)+308))
if bk<bj{goto ba
}
bl=bk>>5
bb:cC=Fn35518(m,b+304,bj,bl,25890002,0,3)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
goto aa
a8:cA=2
*_u16(a,uint32(bi)+4)=uint16(cA)
goto a9
ba:bl=cB
goto bb
}
func Fn35747(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var O,b4,f,b5,aJ,aK,aL,aM,aN,aO,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY int32
var P,aZ,ae,af,ag,ah,ai,aj,ak,al,n,am,an,y,z,A int32
var B,ao,a0,a1,a2,ap,a3,aq,a4,b6,b7,s,d,h,o,q int32
var C,D,E,ar,a5,a6,a7,as,a8,at,a9,b8,b9,t,g,e int32
var p,r,ba,bb,au,bc,Q,bd,be,ca,bf,bg,bh,b,cb,bi int32
var bj,bk,c,av,bl,cc,bm,cd,ce,cf,F,G,bn,u,bo,k int32
var bp,bq,aw,br,bs,bt,bu,cg,bv,ch,ci,ax,bw,bx,by,cj int32
var bz,ck,cl,H,bA,i,bB,cm,bC,bD,bE,bF,bG,bH,ay,cn int32
var bI,co,cp,az,bJ,aA,aB,bK,cq,bL,cr,cs,ct,I,J,bM int32
var v,bN,l,bO,bP,aC,bQ,bR,bS,bT,cu,bU,cv,cw,aD,bV int32
var bW,bX,cx,bY,cy,cz,K,bZ,j,b0,cA,aE,aF,aG,R,cB int32
var b1,cC,cD,aH,b2,cE,cF,L,cG,cH,w,x,N,b3,aI int32
_=cb
O=0
b4=m.G0
f=b4-192
m.G0=f
b5= *_i32(a,uint32(l7))
if O<b5{aI=O
goto m
}
if l5!=0{goto G
}
H:if l3!= -1{goto I
}
aK=0
J:if l1!= -1{goto K
}
aL=0
L:aM=l4&4096
aN=8
aO=0
S=aO
T=aO
U=l2
V=l0
W=aK
X=aL
Y=l2
Z=l0
aa=l2
ab=l0
ac=O
ad=O
n:aP=S
aQ=T
aR=U
aS= -1
aT=V
aU=W
aV=X
aW=Y
aX=Z
aY=aa
P=ac
aZ=ad
M:ae=aP
af=aQ
ag=aR
ah=aS
ai= -1
aj=aT
ak=aU
al=aV
n=aW
am=aX
an=aY
y=aZ
N:if 0<=ai{s=ae
d=ai
h=aj
o=al
q=am
goto o
}
z=ae
A=aj
B=al
ao=am
O:if A!=B{goto P
}
Q:if z!=0{goto R
}
s=0
d= -1
h=A
o=B
q=ao
o:if 0<=ah{t=af
g=ag
e=ah
p=ak
r=an
goto p
}
C=af
D=ag
E=ak
ar=an
S:if D!=E{goto T
}
U:if C!=0{goto V
}
t=0
g=D
e= -1
p=E
r=ar
p:if e==d{goto W
}
if d<0{N= -1
goto f
}
if e<0{N=1
goto f
}
ca=base.B2i32(d&2147481600!=55296)
if d&2147481600!=55296{b=d
goto c
}
if d&1024==0{goto X
}
bg=h-4
if uint32(bg)<uint32(q){b=d
goto c
}
bh=int32(*_u16(a,uint32(bg)))
if bh&64512!=55296{b=d
goto c
}
b=d+bh<<10-56613888
c:cb=base.B2i32(e&2147481600!=55296)
if e&2147481600!=55296{c=e
goto d
}
if e&1024==0{goto Y
}
bj=g-4
if uint32(bj)<uint32(r){c=e
goto d
}
bk=int32(*_u16(a,uint32(bj)))
if bk&64512!=55296{c=e
goto d
}
c=e+bk<<10-56613888
d:if s!=0{goto q
}
av=f+188
bl=0
*_i32(a,uint32(av))=bl
if uint32(b)<=55295{goto Z
}
if uint32(b)<=65535{goto aa
}
if 1114111<uint32(b){F=3596
goto g
}
if 919551<uint32(b){F=13540
goto g
}
ce=int32(*_u16(a,uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[196])))
cf=int32(*_u16(a,uint32(int32(uint32(b)>>4)&126+ce<<1)+uint32(_consts[197])))
F=b&31+cf<<2
g:G=int32(*_u16(a,uint32(F<<1)+uint32(_consts[197])))
if G&8==0{goto ab
}
bn=int32(uint32(G)>>3)&8190
u=bn+26021906
bo=int32(*_i16(a,uint32(bn)+uint32(_consts[198])))
k=bo&65535
if bo<0{goto ac
}
if k&128==0{goto h
}
bp=int32(*_u8(a,uint32(k&127)+uint32(_consts[199])))
bq=2
if k&256!=0{goto ad
}
aw=u+bp<<1
ae:br=int32(*_u16(a,uint32(aw)))
bs=int32(uint32(br)>>4)&15
if bs==0{goto h
}
*_i32(a,uint32(av))=aw+br&15<<1+2
i=bs
a:if i<0{goto q
}
if ca==0{goto af
}
bC=g
bD=e
bE=n
ag:bF=bC
bG=bD
bH=bE
ay=h
ah: *_i32(a,uint32(f)+168)=o
*_i32(a,uint32(f)+164)=ay
*_i32(a,uint32(f)+160)=q
if uint32(i)<=31{goto ai
}
if uint32(i)<=65535{goto aj
}
co=i&1023|56320
*_u16(a,uint32(f)+66)=uint16(co)
cp=int32(uint32(i)>>10)-10304
*_u16(a,uint32(f)+64)=uint16(cp)
az=2
r:bJ=1
aA=f- -64
aP=bJ
aQ=t
aR=bF
aS=bG
aT=aA
aU=p
aV=aA+az<<(uint(bJ)%32)
aW=bH
aX=aA
aY=r
P=ay
aZ=y
goto M
m:m.G0=f+192
return aI
G:aJ=0
*_i32(a,uint32(l5))=aJ
*_i32(a,uint32(l6))=aJ
goto H
I:aK=l2+l3<<1
goto J
K:aL=l0+l1<<1
goto L
f:if l5==0{aI=N
goto m
}
b3=1
*_i32(a,uint32(l5))=(ab-l0)>>(uint(b3)%32)
*_i32(a,uint32(l6))=(n-l2)>>(uint(b3)%32)
aI=N
goto m
ak:if l4&32768==0{w=e
x=d
goto e
}
if uint32(d)<55296{w=e
x=d
goto e
}
if uint32(e)<55296{w=e
x=d
goto e
}
if 56319<uint32(d){goto s
}
if h==o{goto s
}
cE=int32(*_u16(a,uint32(h)))
if cE&64512==56320{L=d
goto t
}
s:if d&2147482624!=56320{goto u
}
if q==h-2{goto u
}
cF=int32(*_u16(a,uint32(h-4)))
if cF&64512==55296{L=d
goto t
}
u:L=d-10240
t:if 56319<uint32(e){goto v
}
if g==p{goto v
}
cG=int32(*_u16(a,uint32(g)))
if cG&64512==56320{w=e
x=L
goto e
}
v:if e&2147482624!=56320{goto w
}
if r==g-2{goto w
}
cH=int32(*_u16(a,uint32(g-4)))
if cH&64512==55296{w=e
x=L
goto e
}
w:w=e-10240
x=L
e:N=x-w
goto f
al:s=z
d=a0
h=A+2
o=B
q=ao
goto o
x:goto al
P:a0=int32(*_u16(a,uint32(A)))
if a0!=0{goto x
}
a1=0
if base.B2i32(aM==a1)&base.B2i32(B!=a1)!=0{goto x
}
goto Q
R:a2=z
ap=f+160|aN+z*12
am:a3=a2-1
aq=ap-12
a4= *_i32(a,uint32(ap-20))
if a4==0{a2=a3
ap=aq
goto am
}
b6= *_i32(a,uint32(aq-4))
b7= *_i32(a,uint32(aq))
z=a3
A=b6
B=b7
ao=a4
goto O
an:t=C
g=D+2
e=a5
p=E
r=ar
goto p
y:goto an
T:a5=int32(*_u16(a,uint32(D)))
if a5!=0{goto y
}
a6=0
if base.B2i32(aM==a6)&base.B2i32(E!=a6)!=0{goto y
}
goto U
V:a7=C
as=f+128|aN+C*12
ao:a8=a7-1
at=as-12
a9= *_i32(a,uint32(as-20))
if a9==0{a7=a8
as=at
goto ao
}
b8= *_i32(a,uint32(at-4))
b9= *_i32(a,uint32(at))
C=a8
D=b8
E=b9
ar=a9
goto S
W:ba=0
if d<ba{N=ba
goto f
}
if h==o{goto ap
}
bb=0
aq:if s!=0{goto ar
}
au=h
as:if au==0{S=s
T=t
U=g
V=h
W=p
X=o
Y=n
Z=q
aa=r
ac=P
ad=y
goto n
}
if g==p{goto at
}
bc=0
au:if t!=0{goto av
}
Q=g
aw:if Q!=0{goto ax
}
bd=ab
ay:if Q!=0{goto az
}
be=n
aA:S=s
T=t
U=g
V=h
W=p
X=o
Y=be
Z=q
aa=r
ab=bd
ac=P
ad=y
goto n
ap:bb=P
goto aq
ar:au=bb
goto as
at:bc=y
goto au
av:Q=bc
goto aw
ax:bd=au
goto ay
az:be=Q
goto aA
X:if h==o{b=d
goto c
}
bf=int32(*_u16(a,uint32(h)))
if bf&64512!=56320{b=d
goto c
}
b=d<<10+bf-56613888
goto c
Y:if g==p{c=e
goto d
}
bi=int32(*_u16(a,uint32(g)))
if bi&64512!=56320{c=e
goto d
}
c=e<<10+bi-56613888
goto d
q:if t!=0{goto z
}
aB=f+188
bK=0
*_i32(a,uint32(aB))=bK
if uint32(c)<=55295{goto aB
}
if uint32(c)<=65535{goto aC
}
if 1114111<uint32(c){I=3596
goto i
}
if 919551<uint32(c){I=13540
goto i
}
cs=int32(*_u16(a,uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[196])))
ct=int32(*_u16(a,uint32(int32(uint32(c)>>4)&126+cs<<1)+uint32(_consts[197])))
I=c&31+ct<<2
i:J=int32(*_u16(a,uint32(I<<1)+uint32(_consts[197])))
if J&8==0{goto aD
}
bM=int32(uint32(J)>>3)&8190
v=bM+26021906
bN=int32(*_i16(a,uint32(bM)+uint32(_consts[198])))
l=bN&65535
if bN<0{goto aE
}
if l&128==0{goto j
}
bO=int32(*_u8(a,uint32(l&127)+uint32(_consts[199])))
bP=2
if l&256!=0{goto aF
}
aC=v+bO<<1
aG:bQ=int32(*_u16(a,uint32(aC)))
bR=int32(uint32(bQ)>>4)&15
if bR==0{goto j
}
*_i32(a,uint32(aB))=aC+bQ&15<<1+2
j=bR
b:if j<0{goto z
}
if e&2147481600!=55296{aE=d
aF=h
aG=n
R=g
goto A
}
if e&1024==0{aE=d
aF=h
aG=n
R=g+2
goto A
}
b0=2
cA=int32(*_u16(a,uint32(h-4)))
aE=cA
aF=h-b0
aG=n-b0
R=g
A: *_i32(a,uint32(f)+136)=p
*_i32(a,uint32(f)+132)=R
*_i32(a,uint32(f)+128)=r
if uint32(j)<=31{goto aH
}
if uint32(j)<=65535{goto aI
}
cC=j&1023|56320
*_u16(a,uint32(f)+2)=uint16(cC)
cD=int32(uint32(j)>>10)-10304
*_u16(a,uint32(f))=uint16(cD)
aH=2
B:b2=1
ae=s
af=b2
ag=f
ah= -1
ai=aE
aj=aF
ak=f+aH<<(uint(b2)%32)
al=o
n=aG
am=q
an=f
y=R
goto N
aJ:i=b^ -1
goto a
k:if H==b{goto aK
}
bA=bl
aL:i=bA^H
goto a
Z:cc=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[197])))
F=b&31+cc<<2
goto g
aa:if uint32(b)<56320{goto aM
}
bm=0
aN:cd=int32(*_u16(a,uint32(int32(uint32(b)>>4)&268435454+bm)+uint32(_consts[197])))
F=b&31+cd<<2
goto g
aM:bm=640
goto aN
ab:if G&2==0{H=b
goto k
}
H=b+base.I32_extend16_s(G)>>7
goto k
h:if k&512!=0{goto aO
}
if G&2==0{goto C
}
if k&16==0{goto C
}
bt=int32(*_u8(a,uint32(k&15)+uint32(_consts[199])))
bu=0
if k&256==bu{goto aP
}
bv=u+bt<<2
ch=int32(*_u16(a,uint32(bv)))
ci=int32(*_u16(a,uint32(bv)+2))
ax=ch<<16|ci
aQ:if k&1024!=0{goto aR
}
bw=ax
aS:i=bw+b
goto a
ac:if l4&7==0{goto aT
}
if b==73{goto aU
}
if b!=304{goto h
}
i=105
goto a
aT:if b==73{goto aV
}
if b!=304{goto h
}
*_i32(a,uint32(av))=26020256
i=2
goto a
aV:i=105
goto a
aU:i=305
goto a
ad:aw=u+bp<<(uint(bq)%32)+bq
goto ae
aO:i=b^ -1
goto a
C:if k&2!=0{goto aW
}
if k&1==0{goto aJ
}
bx=0
aX:by=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(bx)%32))^int64(int32(-1)))&k)+uint32(_consts[199])))
if k&256==0{goto aY
}
bz=u+by<<2
ck=int32(*_u16(a,uint32(bz)))
cl=int32(*_u16(a,uint32(bz)+2))
H=ck<<16|cl
goto k
aP:cg=int32(*_u16(a,uint32(u+bt<<1)))
ax=cg
goto aQ
aR:bw=bu-ax
goto aS
aW:bx=1
goto aX
aY:cj=int32(*_u16(a,uint32(u+by<<1)))
H=cj
goto k
aK:bA= -1
goto aL
af:if d&1024==0{bF=g
bG=e
bH=n
ay=h+2
goto ah
}
bB=2
cm=int32(*_u16(a,uint32(g-4)))
bC=g-bB
bD=cm
bE=n-bB
goto ag
ai:cn= *_i32(a,uint32(f)+188)
if i<=0{goto D
}
bI=i<<1
if bI==0{goto D
}
base.MemoryCopy(m,f- -64,cn,bI)
D:az=i
goto r
aj: *_u16(a,uint32(f)+64)=uint16(i)
az=1
goto r
z:goto ak
aZ:j=c^ -1
goto b
l:if K==c{goto a0
}
bZ=bK
a1:j=bZ^K
goto b
aB:cq=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[197])))
I=c&31+cq<<2
goto i
aC:if uint32(c)<56320{goto a2
}
bL=0
a3:cr=int32(*_u16(a,uint32(int32(uint32(c)>>4)&268435454+bL)+uint32(_consts[197])))
I=c&31+cr<<2
goto i
a2:bL=640
goto a3
aD:if J&2==0{K=c
goto l
}
K=c+base.I32_extend16_s(J)>>7
goto l
j:if l&512!=0{goto a4
}
if J&2==0{goto E
}
if l&16==0{goto E
}
bS=int32(*_u8(a,uint32(l&15)+uint32(_consts[199])))
bT=0
if l&256==bT{goto a5
}
bU=v+bS<<2
cv=int32(*_u16(a,uint32(bU)))
cw=int32(*_u16(a,uint32(bU)+2))
aD=cv<<16|cw
a6:if l&1024!=0{goto a7
}
bV=aD
a8:j=bV+c
goto b
aE:if l4&7==0{goto a9
}
if c==73{goto ba
}
if c!=304{goto j
}
j=105
goto b
a9:if c==73{goto bb
}
if c!=304{goto j
}
*_i32(a,uint32(aB))=26020256
j=2
goto b
bb:j=105
goto b
ba:j=305
goto b
aF:aC=v+bO<<(uint(bP)%32)+bP
goto aG
a4:j=c^ -1
goto b
E:if l&2!=0{goto bc
}
if l&1==0{goto aZ
}
bW=0
bd:bX=int32(*_u8(a,uint32(int32(int64(int32(-1)<<(uint(bW)%32))^int64(int32(-1)))&l)+uint32(_consts[199])))
if l&256==0{goto be
}
bY=v+bX<<2
cy=int32(*_u16(a,uint32(bY)))
cz=int32(*_u16(a,uint32(bY)+2))
K=cy<<16|cz
goto l
a5:cu=int32(*_u16(a,uint32(v+bS<<1)))
aD=cu
goto a6
a7:bV=bT-aD
goto a8
bc:bW=1
goto bd
be:cx=int32(*_u16(a,uint32(v+bX<<1)))
K=cx
goto l
a0:bZ= -1
goto a1
aH:cB= *_i32(a,uint32(f)+188)
if j<=0{goto F
}
b1=j<<1
if b1==0{goto F
}
base.MemoryCopy(m,f,cB,b1)
F:aH=j
goto B
aI: *_u16(a,uint32(f))=uint16(j)
aH=1
goto B
}
func Fn36574(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var g,s,ai,aj,ak,al,y,br,am,bs,an,bt,z,A,B,ao int32
var ap,aq,C,D,E,ar,F,as,at,G,au,H,b,av,h,k int32
var l,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG,bH,bI int32
var bJ,bK,bL,bM,bN,bO,bP,bQ,bR,t,aw,ax,ay,az,I,bS int32
var aA,bT,aB,bU,J,K,L,aC,aD,aE,N,O,P,aF,Q,aG int32
var aH,R,aI,S,f,aJ,o,p,q,bV,bW,bX,bY,aK,bZ,b0 int32
var b1,b2,aL,b3,b4,b5,aM,b6,b7,b8,aN,b9,ca,aO,cb,cc int32
var i,aP,aQ,aR,aS,T,cd,ce,u,aT,cf,w,cg,U,aU,ch int32
var ci,cj,ck,cl,cm,cn,co,V,W,X,aV,aW,aX,Y,Z,aa int32
var aY,ab,aZ,a0,ac,a1,ad,n,a2,j,r,v,cp,a3,cq,a4 int32
var cr,a5,cs,a6,ct,a7,a8,cu,a9,ba,cv,bb,bc,cw,bd,be int32
var cx,bf,bg,bh,cy,bi,bj,bk,cz,bl,bm,bn,cA,d,c,e int32
var bo,ae,af,ag,ah,bp,bq,x int32
g=l1-559038724
if l0&3==0{goto t
}
if l0&1!=0{goto u
}
if uint32(l1)<13{goto v
}
t=l0
aw=l1
ax=g
ay=g
az=g
w:I=4
bS= *_i32(a,uint32(t+I))
aA=bS+ay
bT= *_i32(a,uint32(t))
aB=8
bU= *_i32(a,uint32(t+aB))
J=bU+ax
K=bT+az-J^base.I32_rotl(J,I)
L=aA-K^base.I32_rotl(K,int32(6))
aC=J+aA
aD=K+aC
aE=L+aD
N=aC-L^base.I32_rotl(L,aB)
O=aD-N^base.I32_rotl(N,int32(16))
P=aE-O^base.I32_rotl(O,int32(19))
aF=N+aE
Q=O+aF
aG=P+Q
aH=aF-P^base.I32_rotl(P,I)
R=12
aI=t+R
S=aw-R
if uint32(R)<uint32(S){t=aI
aw=S
ax=aH
ay=aG
az=Q
goto w
}
f=aI
aJ=S
o=aH
p=aG
q=Q
x:switch aJ-1{case 0:goto y
case 1:aO=q
goto c
case 2:goto z
case 3:aN=p
goto d
case 4:goto A
case 5:aM=p
goto e
case 6:goto B
case 7:aL=o
goto f
case 8:goto C
case 9:aK=o
goto g
case 10:goto D
case 11:goto E
default:x=o
}
b:return x
a:bo=14
ae=d^c-base.I32_rotl(c,bo)
af=ae^e-base.I32_rotl(ae,int32(11))
ag=af^c-base.I32_rotl(af,int32(25))
ah=ag^ae-base.I32_rotl(ag,int32(16))
bp=ah^af-base.I32_rotl(ah,int32(4))
bq=bp^ag-base.I32_rotl(bp,bo)
x=bq^ah-base.I32_rotl(bq,int32(24))
goto b
t:if uint32(l1)<13{goto F
}
s=l0
ai=l1
aj=g
ak=g
al=g
G:y=4
br= *_i32(a,uint32(s+y))
am=br+ak
bs= *_i32(a,uint32(s))
an=8
bt= *_i32(a,uint32(s+an))
z=bt+aj
A=bs+al-z^base.I32_rotl(z,y)
B=am-A^base.I32_rotl(A,int32(6))
ao=z+am
ap=A+ao
aq=B+ap
C=ao-B^base.I32_rotl(B,an)
D=ap-C^base.I32_rotl(C,int32(16))
E=aq-D^base.I32_rotl(D,int32(19))
ar=C+aq
F=D+ar
as=E+F
at=ar-E^base.I32_rotl(E,y)
G=12
au=s+G
H=ai-G
if uint32(G)<uint32(H){s=au
ai=H
aj=at
ak=as
al=F
goto G
}
b=au
av=H
h=at
k=as
l=F
H:switch av-1{case 0:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6:goto O
case 7:goto P
case 8:goto Q
case 9:goto R
case 10:goto S
case 11:goto T
default:x=h
goto b
}
F:b=l0
av=l1
h=g
k=g
l=g
goto H
I:bR=int32(*_u8(a,uint32(b)))
d=h
c=k
e=bR+l
goto a
J:bQ=int32(*_u16(a,uint32(b)))
d=h
c=k
e=bQ+l
goto a
K:bP= *_i32(a,uint32(b))
d=h
c=k
e=bP&16777215+l
goto a
L:bO= *_i32(a,uint32(b))
d=h
c=k
e=bO+l
goto a
M:bM=int32(*_u8(a,uint32(b)+4))
bN= *_i32(a,uint32(b))
d=h
c=bM+k
e=bN+l
goto a
N:bK=int32(*_u16(a,uint32(b)+4))
bL= *_i32(a,uint32(b))
d=h
c=bK+k
e=bL+l
goto a
O:bI= *_i32(a,uint32(b)+4)
bJ= *_i32(a,uint32(b))
d=h
c=bI&16777215+k
e=bJ+l
goto a
P:bG= *_i32(a,uint32(b)+4)
bH= *_i32(a,uint32(b))
d=h
c=bG+k
e=bH+l
goto a
Q:bD= *_i32(a,uint32(b)+4)
bE=int32(*_u8(a,uint32(b)+8))
bF= *_i32(a,uint32(b))
d=bE+h
c=bD+k
e=bF+l
goto a
R:bA= *_i32(a,uint32(b)+4)
bB=int32(*_u16(a,uint32(b)+8))
bC= *_i32(a,uint32(b))
d=bB+h
c=bA+k
e=bC+l
goto a
S:bx= *_i32(a,uint32(b)+4)
by= *_i32(a,uint32(b)+8)
bz= *_i32(a,uint32(b))
d=by&16777215+h
c=bx+k
e=bz+l
goto a
T:bu= *_i32(a,uint32(b)+4)
bv= *_i32(a,uint32(b)+8)
bw= *_i32(a,uint32(b))
d=bv+h
c=bu+k
e=bw+l
goto a
h:switch a2-1{case 0:bl=j
bm=r
bn=v
goto i
case 1:bi=j
bj=r
bk=v
goto j
case 2:bf=j
bg=r
bh=v
goto k
case 3:bd=j
be=r
goto l
case 4:bb=j
bc=r
goto m
case 5:a9=j
ba=r
goto n
case 6:a7=j
a8=r
goto o
case 7:a6=j
goto p
case 8:a5=j
goto q
case 9:a4=j
goto r
case 10:a3=j
goto s
case 11:goto U
default:x=j
goto b
}
V:i=l0
aP=l1
aQ=g
aR=g
aS=g
W:T=4
cd=int32(*_u8(a,uint32(i+T)))
ce=int32(*_u8(a,uint32(i+5)))
u=8
aT=6
cf=int32(*_u8(a,uint32(i+aT)))
w=16
cg=int32(*_u8(a,uint32(i+7)))
U=24
aU=aR+cd+ce<<(uint(u)%32)+cf<<(uint(w)%32)+cg<<(uint(U)%32)
ch=int32(*_u8(a,uint32(i)))
ci=int32(*_u8(a,uint32(i+1)))
cj=int32(*_u8(a,uint32(i+2)))
ck=int32(*_u8(a,uint32(i+3)))
cl=int32(*_u8(a,uint32(i+u)))
cm=int32(*_u8(a,uint32(i+9)))
cn=int32(*_u8(a,uint32(i+10)))
co=int32(*_u8(a,uint32(i+11)))
V=aQ+cl+cm<<(uint(u)%32)+cn<<(uint(w)%32)+co<<(uint(U)%32)
W=aS+ch+ci<<(uint(u)%32)+cj<<(uint(w)%32)+ck<<(uint(U)%32)-V^base.I32_rotl(V,T)
X=aU-W^base.I32_rotl(W,aT)
aV=V+aU
aW=W+aV
aX=X+aW
Y=aV-X^base.I32_rotl(X,u)
Z=aW-Y^base.I32_rotl(Y,w)
aa=aX-Z^base.I32_rotl(Z,int32(19))
aY=Y+aX
ab=Z+aY
aZ=aa+ab
a0=aY-aa^base.I32_rotl(aa,T)
ac=12
a1=i+ac
ad=aP-ac
if uint32(ac)<uint32(ad){i=a1
aP=ad
aQ=a0
aR=aZ
aS=ab
goto W
}
n=a1
a2=ad
j=a0
r=aZ
v=ab
goto h
u:if 13<=uint32(l1){goto V
}
n=l0
a2=l1
j=g
r=g
v=g
goto h
v:f=l0
aJ=l1
o=g
p=g
q=g
goto x
y:cc=int32(*_u8(a,uint32(f)))
d=o
c=p
e=q+cc
goto a
c:cb=int32(*_u16(a,uint32(f)))
d=o
c=p
e=aO+cb
goto a
z:ca=int32(*_u8(a,uint32(f)+2))
aO=ca<<16+q
goto c
d:b9= *_i32(a,uint32(f))
d=o
c=aN
e=b9+q
goto a
A:b8=int32(*_u8(a,uint32(f)+4))
aN=p+b8
goto d
e:b6=int32(*_u16(a,uint32(f)+4))
b7= *_i32(a,uint32(f))
d=o
c=aM+b6
e=b7+q
goto a
B:b5=int32(*_u8(a,uint32(f)+6))
aM=b5<<16+p
goto e
f:b3= *_i32(a,uint32(f)+4)
b4= *_i32(a,uint32(f))
d=aL
c=b3+p
e=b4+q
goto a
C:b2=int32(*_u8(a,uint32(f)+8))
aL=o+b2
goto f
g:bZ= *_i32(a,uint32(f)+4)
b0=int32(*_u16(a,uint32(f)+8))
b1= *_i32(a,uint32(f))
d=aK+b0
c=bZ+p
e=b1+q
goto a
D:bY=int32(*_u8(a,uint32(f)+10))
aK=bY<<16+o
goto g
E:bV= *_i32(a,uint32(f)+4)
bW= *_i32(a,uint32(f)+8)
bX= *_i32(a,uint32(f))
d=bW+o
c=bV+p
e=bX+q
goto a
i:cA=int32(*_u8(a,uint32(n)))
d=bl
c=bm
e=bn+cA
goto a
j:cz=int32(*_u8(a,uint32(n)+1))
bl=bi
bm=bj
bn=cz<<8+bk
goto i
k:cy=int32(*_u8(a,uint32(n)+2))
bi=bf
bj=bg
bk=cy<<16+bh
goto j
l:cx=int32(*_u8(a,uint32(n)+3))
bf=bd
bg=be
bh=cx<<24+v
goto k
m:cw=int32(*_u8(a,uint32(n)+4))
bd=bb
be=bc+cw
goto l
n:cv=int32(*_u8(a,uint32(n)+5))
bb=a9
bc=cv<<8+ba
goto m
o:cu=int32(*_u8(a,uint32(n)+6))
a9=a7
ba=cu<<16+a8
goto n
p:ct=int32(*_u8(a,uint32(n)+7))
a7=a6
a8=ct<<24+r
goto o
q:cs=int32(*_u8(a,uint32(n)+8))
a6=a5+cs
goto p
r:cr=int32(*_u8(a,uint32(n)+9))
a5=cr<<8+a4
goto q
s:cq=int32(*_u8(a,uint32(n)+10))
a4=cq<<16+a3
goto r
U:cp=int32(*_u8(a,uint32(n)+11))
a3=cp<<24+j
goto s
}
func Fn36989(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var fH,b,cp,by,cq,bz,fI,bA,fJ,fK,cr,cs,ct,cu,fL,cv int32
var A,cw,cx,bB,cy,bC,cz,cA,cB,cC,bD,bE,o,cD,cE,cF int32
var cG,cH,cI,cJ,cK,cL,p,cM,cN,cO,cP,bF,cQ,bG,cR,cS int32
var cT,cU,bH,bI,q,cV,cW,cX,bJ,cY,bK,cZ,c0,c1,c2,bL int32
var bM,bN,fM,fN,fO,fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ int32
var f0,f1,f2,f3,e,f4,f5,c,bO,f6,H,a0,f7,a1,a2,f8 int32
var a3,a4,f9,a5,bP,a6,ga,a7,c3,a8,gb,a9,bQ,ba,gc,bb int32
var c4,bc,gd,bd,bR,be,ge,bf,bS,bg,gf,bh,gg,V,c5,c6 int32
var c7,c8,c9,da,db,dc,bT,bU,f,g,ad,bV,gh,gi,bW,ae int32
var gj,bX,gk,bi,gl,af,dd,gm,gn,gp,ag,gq,de,gr,df,gs int32
var ah,dg,gt,gu,gv,ai,gw,gx,gy,aj,gz,gA,gB,ak,gC,gD int32
var gE,al,gF,gG,gH,bj,gI,gJ,gK,gL,d,gM,bk,h,dh,di int32
var dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du,bY,bZ,i,j int32
var am,b0,gN,gO,b1,an,gP,b2,gQ,bl,gR,ao,dv,gS,gT,gU int32
var ap,gV,dw,gW,dx,gX,aq,dy,gY,gZ,g0,ar,g1,g2,g3,as int32
var g4,g5,g6,at,g7,g8,g9,au,ha,hb,hc,bm,hd,he,hf,hg int32
var hh,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,dL,b3,b4 int32
var k,l,av,b5,hi,dM,hj,b6,aw,hk,b7,hl,bn,hm,ax,dN int32
var hn,ho,hp,ay,hq,dO,hr,dP,hs,az,dQ,ht,hu,hv,aA,hw int32
var hx,hy,aB,hz,hA,hB,aC,hC,hD,hE,aD,hF,hG,hH,bo,hI int32
var hJ,hK,hL,b8,hM,n,b9,bp,hN,hO,hP,hQ,hR,hS,hT,hU int32
var hV,hW,hX,hY,dR,hZ,dS,dT int32
var h0,h1,h2,h3,h4,h5,h6,h7,h8,h9,ia,ib,ic,id,ie,ig int64
var ih,ii,ij,ik,il,im,in,io,ip,dU,aE,dV,aF,dW,W,dX int64
var aG,iq,dY,dZ,d0,d1,aH,d2,ir,d3,d4,is,d5,d6,d7,d8 int64
var d9,ea,eb,ec,it,iu,ed,ee,ef,eg,iv,eh,ei,iw,ix,ej int64
var ek,iy,iz,B,ca,C,X,Y,r,I,s,J,bq,t,cb,br int64
var aI,aJ,cc,el,K,em,L,en,aK,eo,aL,ep,eq,aM,iA,er int64
var cd,ce,es,et,eu,ev,ew,ex,ey,iB,ez,eA,aN,iC,eB,eC int64
var iD,eD,eE,eF,iE,eG,eH,eI,iF,iG,eJ,eK,iH,eL,eM,iI int64
var iJ,D,cf,E,Z,aa,u,N,v,O,bs,w,cg,bt,aO,aP int64
var ch,eN,P,eO,Q,eP,aQ,eQ,aR,eR,eS,aS,iK,eT,ci,cj int64
var eU,eV,eW,eX,eY,eZ,e0,iL,e1,e2,aT,iM,e3,e4,iN,e5 int64
var e6,e7,iO,e8,e9,fa,iP,iQ,fb,fc,iR,fd,fe,iS,iT,F int64
var ck,G,ab,ac,x,R,y,S,bu,z,cl,bv,aU,aV,cm,ff int64
var T,fg,U,fh,aW,fi,aX,fj,fk,aY,iU,fl,cn,co,fm,fn int64
var fo,fp,fq,fr,fs,iV,ft,fu,aZ,iW,fv,fw,iX,fx,fy,fz int64
var iY,fA,fB,fC,iZ,i0,fD,fE,i1,fF,fG,i2,i3,bw,bx int64
fH=m.G0
b=fH-512
m.G0=b
cp=int32(*_u8(a,uint32(l1+31)))
by=0
cq=(cp^ -1)&127
for{bz=l1+by
fI=int32(*_u8(a,uint32(bz+30)))
bA=255
fJ=int32(*_u8(a,uint32(bz+29)))
fK=int32(*_u8(a,uint32(bz+28)))
cr=cq|(fI^bA)|(fJ^bA)|(fK^bA)
cs=by-3
if cs!= -30{by=cs
cq=cr
continue
}
break
break
}
ct=1
cu=int32(*_u8(a,uint32(l1)))
fL=int32(*(*uint8)(unsafe.Add(a,_consts[200])))
if(int32(uint32((cr-ct)&(236-cu))>>8)|(cu|(int32(uint32(fL)>>2)^int32(uint32(cp)>>7))))&ct==0{h0=int64(*_u8(a,uint32(l1+31)))
h1=int64(*_u8(a,uint32(l1+30)))
h2=int64(*_u8(a,uint32(l1+29)))
h3=int64(*_u8(a,uint32(l1+6)))
h4=int64(*_u8(a,uint32(l1+5)))
h5=int64(*_u8(a,uint32(l1+4)))
h6=int64(*_u8(a,uint32(l1+9)))
h7=int64(*_u8(a,uint32(l1+8)))
h8=int64(*_u8(a,uint32(l1+7)))
h9=int64(*_u8(a,uint32(l1+12)))
ia=int64(*_u8(a,uint32(l1+11)))
ib=int64(*_u8(a,uint32(l1+10)))
ic=int64(*_u8(a,uint32(l1+15)))
id=int64(*_u8(a,uint32(l1+14)))
ie=int64(*_u8(a,uint32(l1+13)))
ig=int64(*_u8(a,uint32(l1+28)))
ih=int64(*_u8(a,uint32(l1+27)))
ii=int64(*_u8(a,uint32(l1+26)))
ij=int64(*_u8(a,uint32(l1+25)))
ik=int64(*_u8(a,uint32(l1+24)))
il=int64(*_u8(a,uint32(l1+23)))
im=int64(*_u32(a,uint32(l1)))
in=int64(*_u8(a,uint32(l1+21)))
io=int64(*_u8(a,uint32(l1+20)))
ip=int64(*_u8(a,uint32(l1+22)))
dU=int64(*_u32(a,uint32(l1+16)))
aE=16777216
dV=dU+aE
aF=25
dW=in<<15|io<<7|ip<<23+int64(uint64(dV)>>(uint(aF)%64))
W=33554432
dX=dW+W
aG=4227858432
iq=dW-dX&aG
*_u32(a,uint32(b+360))=uint32(iq)
dY=13
dZ=5
d0=21
d1=ik<<(uint(dY)%64)|il<<(uint(dZ)%64)|ij<<(uint(d0)%64)
aH=26
d2=d1+aE
ir=d1+int64(uint64(dX)>>(uint(aH)%64))-d2&1040187392
*_u32(a,uint32(b+364))=uint32(ir)
d3=ih<<12|ii<<4|ig<<20+int64(uint64(d2)>>(uint(aF)%64))
d4=d3+W
is=d3-d4&aG
*_u32(a,uint32(b+368))=uint32(is)
d5=10
d6=2
d7=18
d8=19
d9=ia<<11|ib<<3|h9<<(uint(d8)%64)
ea=d9+aE
eb=id<<(uint(d5)%64)|ie<<(uint(d6)%64)|ic<<(uint(d7)%64)+int64(uint64(ea)>>(uint(aF)%64))
ec=eb+W
it=dU-dV&4261412864+int64(uint64(ec)>>(uint(aH)%64))
*_u32(a,uint32(b+356))=uint32(it)
iu=eb-ec&aG
*_u32(a,uint32(b+352))=uint32(iu)
ed=h4<<14|h5<<6|h3<<22
ee=ed+aE
ef=h7<<(uint(dY)%64)|h8<<(uint(dZ)%64)|h6<<(uint(d0)%64)+int64(uint64(ee)>>(uint(aF)%64))
eg=ef+W
iv=ef-eg&aG
*_u32(a,uint32(b+344))=uint32(iv)
eh=h0<<(uint(d7)%64)&33292288|(h1<<(uint(d5)%64)|h2<<(uint(d6)%64))
ei=eh+aE
iw=eh+int64(uint64(d4)>>(uint(aH)%64))-ei&W
*_u32(a,uint32(b+372))=uint32(iw)
ix=int64(uint64(eg)>>(uint(aH)%64))+d9-ea&234881024
*_u32(a,uint32(b+348))=uint32(ix)
ej=im+int64(uint64(ei)>>(uint(aF)%64))*d8
ek=ej+W
iy=ed-ee&2113929216+int64(uint64(ek)>>(uint(aH)%64))
*_u32(a,uint32(b+340))=uint32(iy)
iz=ej-ek&aG
*_u32(a,uint32(b+336))=uint32(iz)
cv= *_i32(a,uint32(b+348))
A=1
B=base.I64_extend_i32_s(cv<<(uint(A)%32))
ca=base.I64_extend_i32_s(cv)
cw= *_i32(a,uint32(b+352))
C=base.I64_extend_i32_s(cw)
cx= *_i32(a,uint32(b+344))
X=base.I64_extend_i32_s(cx<<(uint(A)%32))
bB= *_i32(a,uint32(b+356))
Y=base.I64_extend_i32_s(bB<<(uint(A)%32))
cy= *_i32(a,uint32(b+340))
r=base.I64_extend_i32_s(cy<<(uint(A)%32))
bC= *_i32(a,uint32(b+360))
I=base.I64_extend_i32_s(bC)
cz= *_i32(a,uint32(b+336))
s=base.I64_extend_i32_s(cz<<(uint(A)%32))
cA= *_i32(a,uint32(b+368))
cB=19
J=base.I64_extend_i32_s(cA*cB)
bq=base.I64_extend_i32_s(cA)
cC= *_i32(a,uint32(b+372))
bD=38
t=base.I64_extend_i32_s(cC*bD)
bE= *_i32(a,uint32(b+364))
cb=base.I64_extend_i32_s(bE<<(uint(A)%32))
br=base.I64_extend_i32_s(bB)
aI=base.I64_extend_i32_s(cx)
aJ=base.I64_extend_i32_s(bE*bD)
cc=base.I64_extend_i32_s(bE)
el=r*B+aI*aI+s*C+aJ*cc+J*base.I64_extend_i32_s(bC<<(uint(A)%32))+t*Y
K=33554432
em=el+K
L=26
en=r*C+X*ca+br*s+J*cb+t*I+em>>(uint(L)%64)
aK=16777216
eo=en+aK
aL=25
ep=B*ca+C*X+Y*r+I*s+J*bq+t*cb+eo>>(uint(aL)%64)
eq=ep+K
aM=4227858432
iA=ep-eq&aM
*_u32(a,uint32(b+312))=uint32(iA)
er=base.I64_extend_i32_s(cy)
cd=base.I64_extend_i32_s(bC*cB)
ce=base.I64_extend_i32_s(cw<<(uint(A)%32))
es=base.I64_extend_i32_s(cz)
et=base.I64_extend_i32_s(bB*bD)*br+es*es+cd*ce+B*aJ+J*X+r*t
eu=et+K
ev=Y*cd+s*er+C*aJ+J*B+t*aI+eu>>(uint(L)%64)
ew=ev+aK
ex=s*aI+r*er+cd*I+Y*aJ+J*ce+t*B+ew>>(uint(aL)%64)
ey=ex+K
iB=ex-ey&aM
*_u32(a,uint32(b+296))=uint32(iB)
ez=X*br+C*B+r*I+s*cc+t*bq+eq>>(uint(L)%64)
eA=ez+aK
aN=4261412864
iC=ez-eA&aN
*_u32(a,uint32(b+316))=uint32(iC)
eB=s*ca+r*aI+I*aJ+J*Y+t*C+ey>>(uint(L)%64)
eC=eB+aK
iD=eB-eC&aN
*_u32(a,uint32(b+300))=uint32(iD)
eD=base.I64_extend_i32_s(cC)
eE=I*X+C*C+B*Y+r*cb+s*bq+t*eD+eA>>(uint(aL)%64)
eF=eE+K
iE=eE-eF&aM
*_u32(a,uint32(b+320))=uint32(iE)
eG= -67108864
eH=el-em&eG+eC>>(uint(aL)%64)
eI=eH+K
iF=en-eo&aN+int64(uint64(eI)>>(uint(L)%64))
*_u32(a,uint32(b+308))=uint32(iF)
iG=eH-eI&aM
*_u32(a,uint32(b+304))=uint32(iG)
eJ=B*I+br*ce+X*cc+r*bq+s*eD+eF>>(uint(L)%64)
eK=eJ+aK
iH=eJ-eK&aN
*_u32(a,uint32(b+324))=uint32(iH)
eL=et-eu&eG+eK>>(uint(aL)%64)*19
eM=eL+K
iI=ev-ew&aN+int64(uint64(eM)>>(uint(L)%64))
*_u32(a,uint32(b+292))=uint32(iI)
iJ=eL-eM&aM
*_u32(a,uint32(b+288))=uint32(iJ)
o=0
cD= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+276)=o-cD
cE= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+272)=o-cE
cF= *_i32(a,uint32(b)+316)
*_i32(a,uint32(b)+268)=o-cF
cG= *_i32(a,uint32(b)+312)
*_i32(a,uint32(b)+264)=o-cG
cH= *_i32(a,uint32(b)+308)
*_i32(a,uint32(b)+260)=o-cH
cI= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+256)=o-cI
cJ= *_i32(a,uint32(b)+300)
*_i32(a,uint32(b)+252)=o-cJ
cK= *_i32(a,uint32(b)+296)
*_i32(a,uint32(b)+248)=o-cK
cL= *_i32(a,uint32(b)+292)
*_i32(a,uint32(b)+244)=o-cL
p=1
cM= *_i32(a,uint32(b)+288)
*_i32(a,uint32(b)+240)=p-cM
cN= *_i32(a,uint32(b+252))
D=base.I64_extend_i32_s(cN<<(uint(p)%32))
cf=base.I64_extend_i32_s(cN)
cO= *_i32(a,uint32(b+256))
E=base.I64_extend_i32_s(cO)
cP= *_i32(a,uint32(b+248))
Z=base.I64_extend_i32_s(cP<<(uint(p)%32))
bF= *_i32(a,uint32(b+260))
aa=base.I64_extend_i32_s(bF<<(uint(p)%32))
cQ= *_i32(a,uint32(b+244))
u=base.I64_extend_i32_s(cQ<<(uint(p)%32))
bG= *_i32(a,uint32(b+264))
N=base.I64_extend_i32_s(bG)
cR= *_i32(a,uint32(b+240))
v=base.I64_extend_i32_s(cR<<(uint(p)%32))
cS= *_i32(a,uint32(b+272))
cT=19
O=base.I64_extend_i32_s(cS*cT)
bs=base.I64_extend_i32_s(cS)
cU= *_i32(a,uint32(b+276))
bH=38
w=base.I64_extend_i32_s(cU*bH)
bI= *_i32(a,uint32(b+268))
cg=base.I64_extend_i32_s(bI<<(uint(p)%32))
bt=base.I64_extend_i32_s(bF)
aO=base.I64_extend_i32_s(cP)
aP=base.I64_extend_i32_s(bI*bH)
ch=base.I64_extend_i32_s(bI)
eN=u*D+aO*aO+v*E+aP*ch+O*base.I64_extend_i32_s(bG<<(uint(p)%32))+w*aa
P=33554432
eO=eN+P
Q=26
eP=u*E+Z*cf+bt*v+O*cg+w*N+eO>>(uint(Q)%64)
aQ=16777216
eQ=eP+aQ
aR=25
eR=D*cf+E*Z+aa*u+N*v+O*bs+w*cg+eQ>>(uint(aR)%64)
eS=eR+P
aS=4227858432
iK=eR-eS&aS
*_u32(a,uint32(b+168))=uint32(iK)
eT=base.I64_extend_i32_s(cQ)
ci=base.I64_extend_i32_s(bG*cT)
cj=base.I64_extend_i32_s(cO<<(uint(p)%32))
eU=base.I64_extend_i32_s(cR)
eV=base.I64_extend_i32_s(bF*bH)*bt+eU*eU+ci*cj+D*aP+O*Z+u*w
eW=eV+P
eX=aa*ci+v*eT+E*aP+O*D+w*aO+eW>>(uint(Q)%64)
eY=eX+aQ
eZ=v*aO+u*eT+ci*N+aa*aP+O*cj+w*D+eY>>(uint(aR)%64)
e0=eZ+P
iL=eZ-e0&aS
*_u32(a,uint32(b+152))=uint32(iL)
e1=Z*bt+E*D+u*N+v*ch+w*bs+eS>>(uint(Q)%64)
e2=e1+aQ
aT=4261412864
iM=e1-e2&aT
*_u32(a,uint32(b+172))=uint32(iM)
e3=v*cf+u*aO+N*aP+O*aa+w*E+e0>>(uint(Q)%64)
e4=e3+aQ
iN=e3-e4&aT
*_u32(a,uint32(b+156))=uint32(iN)
e5=base.I64_extend_i32_s(cU)
e6=N*Z+E*E+D*aa+u*cg+v*bs+w*e5+e2>>(uint(aR)%64)
e7=e6+P
iO=e6-e7&aS
*_u32(a,uint32(b+176))=uint32(iO)
e8= -67108864
e9=eN-eO&e8+e4>>(uint(aR)%64)
fa=e9+P
iP=eP-eQ&aT+int64(uint64(fa)>>(uint(Q)%64))
*_u32(a,uint32(b+164))=uint32(iP)
iQ=e9-fa&aS
*_u32(a,uint32(b+160))=uint32(iQ)
fb=D*N+bt*cj+Z*ch+u*bs+v*e5+e7>>(uint(Q)%64)
fc=fb+aQ
iR=fb-fc&aT
*_u32(a,uint32(b+180))=uint32(iR)
fd=eV-eW&e8+fc>>(uint(aR)%64)*19
fe=fd+P
iS=eX-eY&aT+int64(uint64(fe)>>(uint(Q)%64))
*_u32(a,uint32(b+148))=uint32(iS)
iT=fd-fe&aS
*_u32(a,uint32(b+144))=uint32(iT)
*_i32(a,uint32(b)+228)=cD
*_i32(a,uint32(b)+224)=cE
*_i32(a,uint32(b)+220)=cF
*_i32(a,uint32(b)+216)=cG
*_i32(a,uint32(b)+212)=cH
*_i32(a,uint32(b)+208)=cI
*_i32(a,uint32(b)+204)=cJ
*_i32(a,uint32(b)+200)=cK
*_i32(a,uint32(b)+196)=cL
q=1
*_i32(a,uint32(b)+192)=cM+q
cV= *_i32(a,uint32(b+204))
F=base.I64_extend_i32_s(cV<<(uint(q)%32))
ck=base.I64_extend_i32_s(cV)
cW= *_i32(a,uint32(b+208))
G=base.I64_extend_i32_s(cW)
cX= *_i32(a,uint32(b+200))
ab=base.I64_extend_i32_s(cX<<(uint(q)%32))
bJ= *_i32(a,uint32(b+212))
ac=base.I64_extend_i32_s(bJ<<(uint(q)%32))
cY= *_i32(a,uint32(b+196))
x=base.I64_extend_i32_s(cY<<(uint(q)%32))
bK= *_i32(a,uint32(b+216))
R=base.I64_extend_i32_s(bK)
cZ= *_i32(a,uint32(b+192))
y=base.I64_extend_i32_s(cZ<<(uint(q)%32))
c0= *_i32(a,uint32(b+224))
c1=19
S=base.I64_extend_i32_s(c0*c1)
bu=base.I64_extend_i32_s(c0)
c2= *_i32(a,uint32(b+228))
bL=38
z=base.I64_extend_i32_s(c2*bL)
bM= *_i32(a,uint32(b+220))
cl=base.I64_extend_i32_s(bM<<(uint(q)%32))
bv=base.I64_extend_i32_s(bJ)
aU=base.I64_extend_i32_s(cX)
aV=base.I64_extend_i32_s(bM*bL)
cm=base.I64_extend_i32_s(bM)
ff=x*F+aU*aU+y*G+aV*cm+S*base.I64_extend_i32_s(bK<<(uint(q)%32))+z*ac
T=33554432
fg=ff+T
U=26
fh=x*G+ab*ck+bv*y+S*cl+z*R+fg>>(uint(U)%64)
aW=16777216
fi=fh+aW
aX=25
fj=F*ck+G*ab+ac*x+R*y+S*bu+z*cl+fi>>(uint(aX)%64)
fk=fj+T
aY=4227858432
iU=fj-fk&aY
*_u32(a,uint32(b+120))=uint32(iU)
fl=base.I64_extend_i32_s(cY)
cn=base.I64_extend_i32_s(bK*c1)
co=base.I64_extend_i32_s(cW<<(uint(q)%32))
fm=base.I64_extend_i32_s(cZ)
fn=base.I64_extend_i32_s(bJ*bL)*bv+fm*fm+cn*co+F*aV+S*ab+x*z
fo=fn+T
fp=ac*cn+y*fl+G*aV+S*F+z*aU+fo>>(uint(U)%64)
fq=fp+aW
fr=y*aU+x*fl+cn*R+ac*aV+S*co+z*F+fq>>(uint(aX)%64)
fs=fr+T
iV=fr-fs&aY
*_u32(a,uint32(b+104))=uint32(iV)
ft=ab*bv+G*F+x*R+y*cm+z*bu+fk>>(uint(U)%64)
fu=ft+aW
aZ=4261412864
iW=ft-fu&aZ
*_u32(a,uint32(b+124))=uint32(iW)
fv=y*ck+x*aU+R*aV+S*ac+z*G+fs>>(uint(U)%64)
fw=fv+aW
iX=fv-fw&aZ
*_u32(a,uint32(b+108))=uint32(iX)
fx=base.I64_extend_i32_s(c2)
fy=R*ab+G*G+F*ac+x*cl+y*bu+z*fx+fu>>(uint(aX)%64)
fz=fy+T
iY=fy-fz&aY
*_u32(a,uint32(b+128))=uint32(iY)
fA= -67108864
fB=ff-fg&fA+fw>>(uint(aX)%64)
fC=fB+T
iZ=fh-fi&aZ+int64(uint64(fC)>>(uint(U)%64))
*_u32(a,uint32(b+116))=uint32(iZ)
i0=fB-fC&aY
*_u32(a,uint32(b+112))=uint32(i0)
fD=F*R+bv*co+ab*cm+x*bu+y*fx+fz>>(uint(U)%64)
fE=fD+aW
i1=fD-fE&aZ
*_u32(a,uint32(b+132))=uint32(i1)
fF=fn-fo&fA+fE>>(uint(aX)%64)*19
fG=fF+T
i2=fp-fq&aZ+int64(uint64(fG)>>(uint(U)%64))
*_u32(a,uint32(b+100))=uint32(i2)
i3=fF-fG&aY
*_u32(a,uint32(b+96))=uint32(i3)
bN=b+48
Fn36970(m,bN,26719008,b+144)
a=m.M
fM= *_i32(a,uint32(b)+96)
fN= *_i32(a,uint32(b)+48)
fO= *_i32(a,uint32(b)+100)
fP= *_i32(a,uint32(b)+52)
fQ= *_i32(a,uint32(b)+104)
fR= *_i32(a,uint32(b)+56)
fS= *_i32(a,uint32(b)+108)
fT= *_i32(a,uint32(b)+60)
fU= *_i32(a,uint32(b)+112)
fV= *_i32(a,uint32(b)+64)
fW= *_i32(a,uint32(b)+116)
fX= *_i32(a,uint32(b)+68)
fY= *_i32(a,uint32(b)+120)
fZ= *_i32(a,uint32(b)+72)
f0= *_i32(a,uint32(b)+124)
f1= *_i32(a,uint32(b)+76)
f2= *_i32(a,uint32(b)+128)
f3= *_i32(a,uint32(b)+80)
e=0
f4= *_i32(a,uint32(b)+84)
f5= *_i32(a,uint32(b)+132)
*_i32(a,uint32(b)+84)=e-(f4+f5)
*_i32(a,uint32(b)+80)=e-(f2+f3)
*_i32(a,uint32(b)+76)=e-(f0+f1)
*_i32(a,uint32(b)+72)=e-(fY+fZ)
*_i32(a,uint32(b)+68)=e-(fW+fX)
*_i32(a,uint32(b)+64)=e-(fU+fV)
*_i32(a,uint32(b)+60)=e-(fS+fT)
*_i32(a,uint32(b)+56)=e-(fQ+fR)
*_i32(a,uint32(b)+52)=e-(fP+fO)
*_i32(a,uint32(b)+48)=e-(fM+fN)
Fn36970(m,b,bN,b+96)
a=m.M
bw=0
*_i64(a,uint32(b)+388)=bw
c=1
*_i32(a,uint32(b)+384)=c
*_i64(a,uint32(b)+396)=bw
*_i64(a,uint32(b)+404)=bw
*_i64(a,uint32(b)+412)=bw
*_i32(a,uint32(b)+420)=e
bO=b+432
f6=Fn36990(m,bO,b+384,b)
a=m.M
Fn36970(m,l0,bO,b+192)
a=m.M
H=l0+40
Fn36970(m,H,bO,l0)
a=m.M
Fn36970(m,H,H,bN)
a=m.M
Fn36970(m,l0,l0,b+336)
a=m.M
a0=l0+36
f7= *_i32(a,uint32(a0))
a1=f7<<(uint(c)%32)
*_i32(a,uint32(a0))=a1
a2=l0+32
f8= *_i32(a,uint32(a2))
a3=f8<<(uint(c)%32)
*_i32(a,uint32(a2))=a3
a4=l0+28
f9= *_i32(a,uint32(a4))
a5=f9<<(uint(c)%32)
*_i32(a,uint32(a4))=a5
bP=24
a6=l0+bP
ga= *_i32(a,uint32(a6))
a7=ga<<(uint(c)%32)
*_i32(a,uint32(a6))=a7
c3=20
a8=l0+c3
gb= *_i32(a,uint32(a8))
a9=gb<<(uint(c)%32)
*_i32(a,uint32(a8))=a9
bQ=16
ba=l0+bQ
gc= *_i32(a,uint32(ba))
bb=gc<<(uint(c)%32)
*_i32(a,uint32(ba))=bb
c4=12
bc=l0+c4
gd= *_i32(a,uint32(bc))
bd=gd<<(uint(c)%32)
*_i32(a,uint32(bc))=bd
bR=8
be=l0+bR
ge= *_i32(a,uint32(be))
bf=ge<<(uint(c)%32)
*_i32(a,uint32(be))=bf
bS=4
bg=l0+bS
gf= *_i32(a,uint32(bg))
bh=gf<<(uint(c)%32)
*_i32(a,uint32(bg))=bh
gg= *_i32(a,uint32(l0))
V=gg<<(uint(c)%32)
*_i32(a,uint32(l0))=V
c5= *_i32(a,uint32(a2))
c6= *_i32(a,uint32(a4))
c7= *_i32(a,uint32(a6))
c8= *_i32(a,uint32(a8))
c9= *_i32(a,uint32(ba))
da= *_i32(a,uint32(bc))
db= *_i32(a,uint32(be))
dc= *_i32(a,uint32(bg))
bT= *_i32(a,uint32(a0))
bU=19
f=25
g=26
ad=((c5+(c6+(c7+(c8+(c9+(da+(db+(dc+(V+int32(uint32(bT*bU+16777216)>>(uint(f)%32)))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32))>>(uint(f)%32))>>(uint(g)%32)+bT)>>(uint(f)%32)*bU+V
*_u8(a,uint32(b+480))=uint8(ad)
bV=2
gh=int32(uint32(ad)>>(uint(bQ)%32))
*_u8(a,uint32(b+482))=uint8(gh)
gi=int32(uint32(ad)>>(uint(bR)%32))
*_u8(a,uint32(b+481))=uint8(gi)
bW=5
ae=dc+ad>>(uint(g)%32)
gj=int32(uint32(ae)>>14)
*_u8(a,uint32(b+485))=uint8(gj)
bX=6
gk=int32(uint32(ae)>>(uint(bX)%32))
*_u8(a,uint32(b+484))=uint8(gk)
bi=3
gl=int32(uint32(ad)>>(uint(bP)%32))&bi|ae<<(uint(bV)%32)
*_u8(a,uint32(b+483))=uint8(gl)
af=db+ae>>(uint(f)%32)
dd=13
gm=int32(uint32(af)>>(uint(dd)%32))
*_u8(a,uint32(b+488))=uint8(gm)
gn=int32(uint32(af)>>(uint(bW)%32))
*_u8(a,uint32(b+487))=uint8(gn)
gp=af<<(uint(bi)%32)|int32(uint32(ae&29360128)>>22)
*_u8(a,uint32(b+486))=uint8(gp)
ag=da+af>>(uint(g)%32)
gq=int32(uint32(ag)>>11)
*_u8(a,uint32(b+491))=uint8(gq)
de=10
gr=int32(uint32(ag)>>(uint(bi)%32))
*_u8(a,uint32(b+490))=uint8(gr)
df=21
gs=ag<<(uint(bW)%32)|int32(uint32(af&65011712)>>(uint(df)%32))
*_u8(a,uint32(b+489))=uint8(gs)
ah=c9+ag>>(uint(f)%32)
dg=18
gt=int32(uint32(ah)>>(uint(dg)%32))
*_u8(a,uint32(b+495))=uint8(gt)
gu=int32(uint32(ah)>>(uint(de)%32))
*_u8(a,uint32(b+494))=uint8(gu)
gv=int32(uint32(ah)>>(uint(bV)%32))
*_u8(a,uint32(b+493))=uint8(gv)
ai=c8+ah>>(uint(g)%32)
*_u8(a,uint32(b+496))=uint8(ai)
gw=ah<<(uint(bX)%32)|int32(uint32(ag&33030144)>>(uint(bU)%32))
*_u8(a,uint32(b+492))=uint8(gw)
gx=int32(uint32(ai)>>(uint(bQ)%32))
*_u8(a,uint32(b+498))=uint8(gx)
gy=int32(uint32(ai)>>(uint(bR)%32))
*_u8(a,uint32(b+497))=uint8(gy)
aj=c7+ai>>(uint(f)%32)
gz=int32(uint32(aj)>>15)
*_u8(a,uint32(b+501))=uint8(gz)
gA=int32(uint32(aj)>>7)
*_u8(a,uint32(b+500))=uint8(gA)
gB=int32(uint32(ai)>>(uint(bP)%32))&c|aj<<(uint(c)%32)
*_u8(a,uint32(b+499))=uint8(gB)
ak=c6+aj>>(uint(g)%32)
gC=int32(uint32(ak)>>(uint(dd)%32))
*_u8(a,uint32(b+504))=uint8(gC)
gD=int32(uint32(ak)>>(uint(bW)%32))
*_u8(a,uint32(b+503))=uint8(gD)
gE=ak<<(uint(bi)%32)|int32(uint32(aj&58720256)>>23)
*_u8(a,uint32(b+502))=uint8(gE)
al=c5+ak>>(uint(f)%32)
gF=int32(uint32(al)>>(uint(c4)%32))
*_u8(a,uint32(b+507))=uint8(gF)
gG=int32(uint32(al)>>(uint(bS)%32))
*_u8(a,uint32(b+506))=uint8(gG)
gH=al<<(uint(bS)%32)|int32(uint32(ak&31457280)>>(uint(df)%32))
*_u8(a,uint32(b+505))=uint8(gH)
bj=bT+al>>(uint(g)%32)
gI=int32(uint32(bj)>>(uint(de)%32))
*_u8(a,uint32(b+510))=uint8(gI)
gJ=int32(uint32(bj)>>(uint(bV)%32))
*_u8(a,uint32(b+509))=uint8(gJ)
gK=int32(uint32(bj&33292288)>>(uint(dg)%32))
*_u8(a,uint32(b+511))=uint8(gK)
gL=bj<<(uint(bX)%32)|int32(uint32(al&66060288)>>(uint(c3)%32))
*_u8(a,uint32(b+508))=uint8(gL)
d=0
gM=int32(*_u8(a,uint32(b)+480))
bk=1
h=d-gM&bk
*_i32(a,uint32(a0))=h&(a1^(d-a1))^a1
*_i32(a,uint32(a2))=(a3^(d-a3))&h^a3
*_i32(a,uint32(a4))=(a5^(d-a5))&h^a5
*_i32(a,uint32(a6))=(a7^(d-a7))&h^a7
*_i32(a,uint32(a8))=(a9^(d-a9))&h^a9
*_i32(a,uint32(ba))=(bb^(d-bb))&h^bb
*_i32(a,uint32(bc))=(bd^(d-bd))&h^bd
*_i32(a,uint32(be))=(bf^(d-bf))&h^bf
*_i32(a,uint32(bg))=(bh^(d-bh))&h^bh
*_i32(a,uint32(l0))=(V^(d-V))&h^V
Fn36970(m,H,b+240,H)
a=m.M
bx=0
*_i64(a,uint32(l0+84))=bx
*_i32(a,uint32(l0+80))=bk
*_i64(a,uint32(l0+92))=bx
*_i64(a,uint32(l0+100))=bx
*_i64(a,uint32(l0+108))=bx
*_i32(a,uint32(l0+116))=d
dh=l0+120
Fn36970(m,dh,l0,H)
a=m.M
di= *_i32(a,uint32(l0+152))
dj= *_i32(a,uint32(l0+148))
dk=24
dl= *_i32(a,uint32(l0+144))
dm= *_i32(a,uint32(l0+140))
dn=16
do= *_i32(a,uint32(l0+136))
dp= *_i32(a,uint32(l0+132))
dq=8
dr= *_i32(a,uint32(l0+128))
ds=4
dt= *_i32(a,uint32(l0+124))
du= *_i32(a,uint32(dh))
bY= *_i32(a,uint32(l0+156))
bZ=19
i=25
j=26
am=((di+(dj+(dl+(dm+(do+(dp+(dr+(dt+(du+int32(uint32(bY*bZ+16777216)>>(uint(i)%32)))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32))>>(uint(i)%32))>>(uint(j)%32)+bY)>>(uint(i)%32)*bZ+du
*_u8(a,uint32(b+480))=uint8(am)
b0=2
gN=int32(uint32(am)>>(uint(dn)%32))
*_u8(a,uint32(b+482))=uint8(gN)
gO=int32(uint32(am)>>(uint(dq)%32))
*_u8(a,uint32(b+481))=uint8(gO)
b1=5
an=dt+am>>(uint(j)%32)
gP=int32(uint32(an)>>14)
*_u8(a,uint32(b+485))=uint8(gP)
b2=6
gQ=int32(uint32(an)>>(uint(b2)%32))
*_u8(a,uint32(b+484))=uint8(gQ)
bl=3
gR=int32(uint32(am)>>(uint(dk)%32))&bl|an<<(uint(b0)%32)
*_u8(a,uint32(b+483))=uint8(gR)
ao=dr+an>>(uint(i)%32)
dv=13
gS=int32(uint32(ao)>>(uint(dv)%32))
*_u8(a,uint32(b+488))=uint8(gS)
gT=int32(uint32(ao)>>(uint(b1)%32))
*_u8(a,uint32(b+487))=uint8(gT)
gU=ao<<(uint(bl)%32)|int32(uint32(an&29360128)>>22)
*_u8(a,uint32(b+486))=uint8(gU)
ap=dp+ao>>(uint(j)%32)
gV=int32(uint32(ap)>>11)
*_u8(a,uint32(b+491))=uint8(gV)
dw=10
gW=int32(uint32(ap)>>(uint(bl)%32))
*_u8(a,uint32(b+490))=uint8(gW)
dx=21
gX=ap<<(uint(b1)%32)|int32(uint32(ao&65011712)>>(uint(dx)%32))
*_u8(a,uint32(b+489))=uint8(gX)
aq=do+ap>>(uint(i)%32)
dy=18
gY=int32(uint32(aq)>>(uint(dy)%32))
*_u8(a,uint32(b+495))=uint8(gY)
gZ=int32(uint32(aq)>>(uint(dw)%32))
*_u8(a,uint32(b+494))=uint8(gZ)
g0=int32(uint32(aq)>>(uint(b0)%32))
*_u8(a,uint32(b+493))=uint8(g0)
ar=dm+aq>>(uint(j)%32)
*_u8(a,uint32(b+496))=uint8(ar)
g1=aq<<(uint(b2)%32)|int32(uint32(ap&33030144)>>(uint(bZ)%32))
*_u8(a,uint32(b+492))=uint8(g1)
g2=int32(uint32(ar)>>(uint(dn)%32))
*_u8(a,uint32(b+498))=uint8(g2)
g3=int32(uint32(ar)>>(uint(dq)%32))
*_u8(a,uint32(b+497))=uint8(g3)
as=dl+ar>>(uint(i)%32)
g4=int32(uint32(as)>>15)
*_u8(a,uint32(b+501))=uint8(g4)
g5=int32(uint32(as)>>7)
*_u8(a,uint32(b+500))=uint8(g5)
g6=int32(uint32(ar)>>(uint(dk)%32))&bk|as<<(uint(bk)%32)
*_u8(a,uint32(b+499))=uint8(g6)
at=dj+as>>(uint(j)%32)
g7=int32(uint32(at)>>(uint(dv)%32))
*_u8(a,uint32(b+504))=uint8(g7)
g8=int32(uint32(at)>>(uint(b1)%32))
*_u8(a,uint32(b+503))=uint8(g8)
g9=at<<(uint(bl)%32)|int32(uint32(as&58720256)>>23)
*_u8(a,uint32(b+502))=uint8(g9)
au=di+at>>(uint(i)%32)
ha=int32(uint32(au)>>12)
*_u8(a,uint32(b+507))=uint8(ha)
hb=int32(uint32(au)>>(uint(ds)%32))
*_u8(a,uint32(b+506))=uint8(hb)
hc=au<<(uint(ds)%32)|int32(uint32(at&31457280)>>(uint(dx)%32))
*_u8(a,uint32(b+505))=uint8(hc)
bm=bY+au>>(uint(j)%32)
hd=int32(uint32(bm)>>(uint(dw)%32))
*_u8(a,uint32(b+510))=uint8(hd)
he=int32(uint32(bm)>>(uint(b0)%32))
*_u8(a,uint32(b+509))=uint8(he)
hf=int32(uint32(bm&33292288)>>(uint(dy)%32))
*_u8(a,uint32(b+511))=uint8(hf)
hg=bm<<(uint(b2)%32)|int32(uint32(au&66060288)>>20)
*_u8(a,uint32(b+508))=uint8(hg)
hh=int32(*_u8(a,uint32(b)+480))
dz= *_i32(a,uint32(l0+72))
dA= *_i32(a,uint32(l0+68))
dB=24
dC= *_i32(a,uint32(l0+64))
dD= *_i32(a,uint32(l0+60))
dE=16
dF= *_i32(a,uint32(l0+56))
dG= *_i32(a,uint32(l0+52))
dH=8
dI= *_i32(a,uint32(l0+48))
dJ=4
dK= *_i32(a,uint32(l0+44))
dL= *_i32(a,uint32(H))
b3= *_i32(a,uint32(l0+76))
b4=19
k=25
l=26
av=((dz+(dA+(dC+(dD+(dF+(dG+(dI+(dK+(dL+int32(uint32(b3*b4+16777216)>>(uint(k)%32)))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32))>>(uint(k)%32))>>(uint(l)%32)+b3)>>(uint(k)%32)*b4+dL
*_u8(a,uint32(b+480))=uint8(av)
b5=2
hi=int32(uint32(av)>>(uint(dE)%32))
*_u8(a,uint32(b+482))=uint8(hi)
dM=1
hj=int32(uint32(av)>>(uint(dH)%32))
*_u8(a,uint32(b+481))=uint8(hj)
b6=5
aw=dK+av>>(uint(l)%32)
hk=int32(uint32(aw)>>14)
*_u8(a,uint32(b+485))=uint8(hk)
b7=6
hl=int32(uint32(aw)>>(uint(b7)%32))
*_u8(a,uint32(b+484))=uint8(hl)
bn=3
hm=int32(uint32(av)>>(uint(dB)%32))&bn|aw<<(uint(b5)%32)
*_u8(a,uint32(b+483))=uint8(hm)
ax=dI+aw>>(uint(k)%32)
dN=13
hn=int32(uint32(ax)>>(uint(dN)%32))
*_u8(a,uint32(b+488))=uint8(hn)
ho=int32(uint32(ax)>>(uint(b6)%32))
*_u8(a,uint32(b+487))=uint8(ho)
hp=ax<<(uint(bn)%32)|int32(uint32(aw&29360128)>>22)
*_u8(a,uint32(b+486))=uint8(hp)
ay=dG+ax>>(uint(l)%32)
hq=int32(uint32(ay)>>11)
*_u8(a,uint32(b+491))=uint8(hq)
dO=10
hr=int32(uint32(ay)>>(uint(bn)%32))
*_u8(a,uint32(b+490))=uint8(hr)
dP=21
hs=ay<<(uint(b6)%32)|int32(uint32(ax&65011712)>>(uint(dP)%32))
*_u8(a,uint32(b+489))=uint8(hs)
az=dF+ay>>(uint(k)%32)
dQ=18
ht=int32(uint32(az)>>(uint(dQ)%32))
*_u8(a,uint32(b+495))=uint8(ht)
hu=int32(uint32(az)>>(uint(dO)%32))
*_u8(a,uint32(b+494))=uint8(hu)
hv=int32(uint32(az)>>(uint(b5)%32))
*_u8(a,uint32(b+493))=uint8(hv)
aA=dD+az>>(uint(l)%32)
*_u8(a,uint32(b+496))=uint8(aA)
hw=az<<(uint(b7)%32)|int32(uint32(ay&33030144)>>(uint(b4)%32))
*_u8(a,uint32(b+492))=uint8(hw)
hx=int32(uint32(aA)>>(uint(dE)%32))
*_u8(a,uint32(b+498))=uint8(hx)
hy=int32(uint32(aA)>>(uint(dH)%32))
*_u8(a,uint32(b+497))=uint8(hy)
aB=dC+aA>>(uint(k)%32)
hz=int32(uint32(aB)>>15)
*_u8(a,uint32(b+501))=uint8(hz)
hA=int32(uint32(aB)>>7)
*_u8(a,uint32(b+500))=uint8(hA)
hB=int32(uint32(aA)>>(uint(dB)%32))&dM|aB<<(uint(dM)%32)
*_u8(a,uint32(b+499))=uint8(hB)
aC=dA+aB>>(uint(l)%32)
hC=int32(uint32(aC)>>(uint(dN)%32))
*_u8(a,uint32(b+504))=uint8(hC)
hD=int32(uint32(aC)>>(uint(b6)%32))
*_u8(a,uint32(b+503))=uint8(hD)
hE=aC<<(uint(bn)%32)|int32(uint32(aB&58720256)>>23)
*_u8(a,uint32(b+502))=uint8(hE)
aD=dz+aC>>(uint(k)%32)
hF=int32(uint32(aD)>>12)
*_u8(a,uint32(b+507))=uint8(hF)
hG=int32(uint32(aD)>>(uint(dJ)%32))
*_u8(a,uint32(b+506))=uint8(hG)
hH=aD<<(uint(dJ)%32)|int32(uint32(aC&31457280)>>(uint(dP)%32))
*_u8(a,uint32(b+505))=uint8(hH)
bo=b3+aD>>(uint(l)%32)
hI=int32(uint32(bo)>>(uint(dO)%32))
*_u8(a,uint32(b+510))=uint8(hI)
hJ=int32(uint32(bo)>>(uint(b5)%32))
*_u8(a,uint32(b+509))=uint8(hJ)
hK=int32(uint32(bo&33292288)>>(uint(dQ)%32))
*_u8(a,uint32(b+511))=uint8(hK)
hL=bo<<(uint(b7)%32)|int32(uint32(aD&66060288)>>20)
*_u8(a,uint32(b+508))=uint8(hL)
b8=0
hM=m.G0
n=hM-16
*_u8(a,uint32(n)+15)=uint8(b8)
b9=b8
for{bp=b+480+b9
hN=int32(*_u8(a,uint32(bp)))
hO=int32(*_u8(a,uint32(n)+15))
hP=hN|hO
*_u8(a,uint32(n)+15)=uint8(hP)
hQ=int32(*_u8(a,uint32(bp+1)))
hR=int32(*_u8(a,uint32(n)+15))
hS=hQ|hR
*_u8(a,uint32(n)+15)=uint8(hS)
hT=int32(*_u8(a,uint32(bp+2)))
hU=int32(*_u8(a,uint32(n)+15))
hV=hT|hU
*_u8(a,uint32(n)+15)=uint8(hV)
hW=int32(*_u8(a,uint32(bp+3)))
hX=int32(*_u8(a,uint32(n)+15))
hY=hW|hX
*_u8(a,uint32(n)+15)=uint8(hY)
dR=b9+4
if 32!=dR{b9=dR
continue
}
break
break
}
hZ=int32(*_u8(a,uint32(n)+15))
dS=1
dT=b8-(int32(uint32(hZ-1)>>31)|(dS-f6|hh&dS))
}else{dT= -1
}
m.G0=b+512
return dT
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
