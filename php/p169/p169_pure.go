//go:build !arm64 && !amd64

package p169
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p168"
"math"
"unsafe"
)
func Fn497(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,aj,b,ak,al,am,an,F,ao,p,ap,aq,q,ar,as,G int32
var at,g,au,H,av,c,aw,I,ax,J,K,ay,k,L,az,r int32
var aA,aB,N,aC,w,aD,O,aE,aF,aG,aH,aI,aJ,P,aK,Q int32
var aL,aM,x,aN,R,aO,y,aP,aQ,aR,aS,aT,S,aU,z,aV int32
var s,h,aW,i,aX,o,aY,T,aZ,a0,a1,a2,a3,t,A,a4 int32
var a5,l,u,B,U,V,W,X,a6,a7,C,a8,a9,Y,Z,aa int32
var ba,d,v,ab,bb,bc,ac,bd,ad,ae,af,be,bf,bg,D,bh int32
var E,bi,bj,n,bk,ag,bl,bm,ah,bn,bo,bp,ai,e,f,bq int32
var br,bs int32
var bt int64
_,_,_=a1,a5,ba
j=0
aj=m.G0
b=aj-48
m.G0=b
*_i32(a,uint32(b)+40)=j
*_i64(a,uint32(b)+32)=2
*_i32(a,uint32(b)+28)=j
ak= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+32
al= *(*int32)(unsafe.Add(a,_consts[0]))
*_i32(a,uint32(b)+4)=al
*_i32(a,uint32(b)+12)=b+44
*_i32(a,uint32(b)+8)=b+40
*_i32(a,uint32(b))=b+28
am=Fn11538(m,ak,8784305,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto c
}
*_i32(a,uint32(l1)+8)=2
F= *_i32(a,uint32(b)+44)
if F<0{goto h
}
p=0
ap= *_i32(a,uint32(b)+28)
aq= *_i32(a,uint32(b)+40)
q=Fn577(m,ap,p,aq,F,1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if q==0{goto i
}
bt= *_i64(a,uint32(b)+32)
g=Fn591(m,bt)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if g==0{goto j
}
c=Fn17099(m,24127064)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if c==0{goto k
}
O= *_i32(a,uint32(b)+40)
if O==0{goto d
}
aE= *_i32(a,uint32(c))
aF= *_i32(a,uint32(aE)+4)
aG= *_i32(a,uint32(b)+44)
aH=Fn17049(m,aF,O,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH!=0{goto d
}
Fn492(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
P=0
Fn10898(m,P,2,9146519,P)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
e=c
f=g
b:Fn592(m,f)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn18570(m,q)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if e==0{goto c
}
Fn17173(m,e)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
c:m.G0=b+48
return
a:return
h:Fn11511(m,2,8841560,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
i:as= *(*int32)(unsafe.Add(a,_consts[1]))
if as!=0{e=p
f=j
goto b
}
G=0
Fn10898(m,G,2,8415640,G)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=p
f=j
goto b
j:H=0
Fn10898(m,H,2,8775899,H)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=p
f=0
goto b
k:I=Fn17917(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if I!=0{goto l
}
m:w=0
Fn10898(m,w,2,9324213,w)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=w
f=g
goto b
l:J= *(*int32)(unsafe.Add(a,_consts[2]))
if J==0{goto n
}
k=J
o:L=I
p:az= *_i32(a,uint32(k)+64)
r=base.I32_rem_s(az+1,int32(16))
*_i32(a,uint32(k)+64)=r
aA= *_i32(a,uint32(k)+68)
if aA==r{goto q
}
r: *_i32(a,uint32(k+r<<2))=L
N=Fn17917(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if N!=0{L=N
goto p
}
goto m
n:K=Fn11492(m,1,72)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[2]))=K
k=K
goto o
q:aB=base.I32_rem_s(base.I32_extend8_s(r+1),int32(16))
*_i32(a,uint32(k)+68)=aB
goto r
d:if c==0{x=j
goto e
}
Q= *_i32(a,uint32(c))
if Q==0{x=j
goto e
}
aL=Fn20000(m,Q,q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
x=aL
e:if x==0{goto s
}
y=0
aP= *_i32(a,uint32(c)+12)
aQ= *_i32(a,uint32(c))
aR=Fn17549(m,24126992,c+4,y,aP,aQ,q,g,y,y)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if aR==0{goto t
}
z=0
aV=m.G0
s=aV-16
m.G0=s
h=Fn17172(m,c,z)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if h<=0{n=z
goto f
}
i=Fn18826(m,h,9128593,63)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
o=Fn18720(m,h,2,9128593,64)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if o!=0{goto u
}
T=0
v:if T==0{goto w
}
*_i32(a,uint32(s)+12)=i
a1=Fn17172(m,c,s+12)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
a3=m.G0
t=a3-16
m.G0=t
*_i32(a,uint32(t)+12)=0
A=24173120
a4= *_i32(a,uint32(t+12))
a5=base.I32_div_s(a4,int32(4))
if h<3{goto x
}
l=o
u=0
y:B=i+u
U=int32(*_u8(a,uint32(B+1)))
V=2
W=int32(*_u8(a,uint32(B+V)))
X=int32(*_u8(a,uint32(B)))
a6=int32(*_u8(a,uint32(X)+uint32(_consts[3])))
*_u8(a,uint32(l))=uint8(a6)
a7=int32(*_u8(a,uint32(W)+uint32(_consts[4])))
*_u8(a,uint32(l)+3)=uint8(a7)
C=4
a8=int32(*_u8(a,uint32(A+X<<(uint(C)%32)&48+int32(uint32(U)>>(uint(C)%32)))))
*_u8(a,uint32(l)+1)=uint8(a8)
a9=int32(*_u8(a,uint32(A+U<<(uint(V)%32)&60+int32(uint32(W)>>6))))
*_u8(a,uint32(l)+2)=uint8(a9)
Y=l+C
Z=u+3
if u+5<h{l=Y
u=Z
goto y
}
aa=3
ba=base.I32_rem_u_s(h-aa,aa)
d=Y
v=Z
z:switch v^ -1+h{case 0:goto A
case 1:goto B
default:E=d
}
g:bi=0
*_u8(a,uint32(E))=uint8(bi)
m.G0=t+16
Fn18829(m,i,9128593,73)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
n=o
f:m.G0=s+16
if n==0{goto C
}
bm=Fn37997(m,n)
a=m.M
ah=Fn13785(m,9358951,6,n,bm)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Fn18829(m,n,9127275,1049)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
*_i32(a,uint32(l1))=ah
bp= *_i32(a,uint32(ah)+4)
if bp&64!=0{goto D
}
ai=262
E: *_i32(a,uint32(l1)+8)=ai
e=c
f=g
goto b
s:Fn492(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
R=0
Fn10898(m,R,2,8417141,R)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=c
f=g
goto b
t:Fn492(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
S=0
Fn10898(m,S,2,8775986,S)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
e=c
f=g
goto b
u:T=i
goto v
w:Fn18829(m,i,9128593,66)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
Fn18829(m,o,9128593,67)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
n=z
goto f
x:d=o
v=0
goto z
B:ad=i+v
ae=int32(*_u8(a,uint32(ad)+1))
af=int32(*_u8(a,uint32(ad)))
be=61
*_u8(a,uint32(d)+3)=uint8(be)
bf=int32(*_u8(a,uint32(af)+uint32(_consts[3])))
*_u8(a,uint32(d))=uint8(bf)
bg=int32(*_u8(a,uint32(ae<<2&60)+uint32(_consts[4])))
*_u8(a,uint32(d)+2)=uint8(bg)
D=4
bh=int32(*_u8(a,uint32(A+af<<(uint(D)%32)&48+int32(uint32(ae)>>(uint(D)%32)))))
*_u8(a,uint32(d)+1)=uint8(bh)
E=d+D
goto g
A:ab=int32(*_u8(a,uint32(i+v)))
bb=15677
*_u16(a,uint32(d)+2)=uint16(bb)
bc=int32(*_u8(a,uint32(ab)+uint32(_consts[3])))
*_u8(a,uint32(d))=uint8(bc)
ac=4
bd=int32(*_u8(a,uint32(ab<<(uint(ac)%32)&48)+uint32(_consts[4])))
*_u8(a,uint32(d)+1)=uint8(bd)
E=d+ac
goto g
C:Fn492(m)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
ag=0
Fn10898(m,ag,2,9324240,ag)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
e=c
f=g
goto b
D:ai=6
goto E
}
func Fn1079(m*base.Module,l0 int32,l1 int32){a:=m.M
var J,K,b,L,N,O,P,Q,R,S,s,e,T,t,U,u int32
var V,W,c,y,X,q,l,Y,Z,g,aa,ab,h,ac,v,z int32
var A,B,C,ad,ae,n,w,af,ag,o,p,d,ah,ai,aj,i int32
var ak,al,j,am,an,f,ao,x,D,E,F,G,ap,aq,k,ar int32
var as,H,at,I,au,av,r,aw,ax,ay int32
_,_=au,ax
J=0
K=m.G0
b=K-96
m.G0=b
*_u8(a,uint32(b)+87)=uint8(J)
L= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+24)=b+87
*_i32(a,uint32(b)+20)=b+88
*_i32(a,uint32(b)+16)=b+92
N=Fn11538(m,L,9136243,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N== -1{goto c
}
*_i64(a,uint32(b)+72)=0
P=int32(*_u8(a,uint32(b)+87))
Q=Fn15062(m,b+36,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto i
}
S= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+36)=S
s= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+40)=s
e=Fn11476(m,s,2,24)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if e!=0{goto j
}
k:ax=Fn15065(m,b+36)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
c:m.G0=b+96
return
a:return
i: *_i32(a,uint32(l1)+8)=2
goto c
j: *_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
t=1
*_i32(a,uint32(e)+16)=s<<(uint(t)%32)|t
U= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+56)=U<<(uint(t)%32)
*_i32(a,uint32(b)+52)=e+20
u=Fn15064(m,b+36)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if u!=0{o=e
p=u
goto d
}
W= *_i32(a,uint32(b)+40)
if W==0{o=e
p=u
goto d
}
c=e
l:y= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+56)=y
X= *_i32(a,uint32(b)+64)
if X!=0{d=c
goto e
}
q=y+1
l= *_i32(a,uint32(b)+60)
Y=int32(*_u8(a,uint32(c)+4))
if Y&64!=0{goto f
}
Z= *_i32(a,uint32(c))
if Z!=1{goto f
}
g=Fn11479(m,c,1,q,(l+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if g==0{r=c
goto b
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=q+l
ab= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=ab& -513
n=g
m: *_i32(a,uint32(b)+52)=l+n+20
w=Fn15064(m,b+36)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if w!=0{o=n
p=w
goto d
}
ag= *_i32(a,uint32(b)+40)
if ag!=0{c=n
goto l
}
o=n
p=w
d:switch p{case 0,4:d=o
goto e
default:}
Fn11415(m,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i64(a,uint32(l1))=base.I64_extend_i32_s(p)
n:I=4
o: *_i32(a,uint32(l1)+8)=I
au=Fn15065(m,b+36)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
b:Fn11415(m,r)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto k
e:ah= *_i32(a,uint32(b)+64)
if ah!=0{goto p
}
i= *_i32(a,uint32(b)+60)
ak=int32(*_u8(a,uint32(d)+4))
if ak&64!=0{goto g
}
al= *_i32(a,uint32(d))
if al!=1{goto g
}
j=Fn11479(m,d,1,i,24)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if j==0{r=d
goto b
}
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(j)+16)=i+1
an= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=an& -513
k=j
h: *_i32(a,uint32(k)+16)=i
ar=0
*_u8(a,uint32(k+i)+20)=uint8(ar)
*_i32(a,uint32(l1))=k
as=int32(*_u8(a,uint32(k)+4))
if as&64!=0{goto q
}
H=262
r:I=H
goto o
f:h=Fn11476(m,1,q,(l+28)&-8)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if h==0{r=c
goto b
}
*_i64(a,uint32(h))=94489280513
v=q+l
*_i32(a,uint32(h)+16)=v
*_i64(a,uint32(h)+8)=0
z= *_i32(a,uint32(c)+16)
if uint32(v)<uint32(z){goto s
}
A=z
t:B=A+1
if B!=0{goto u
}
v:ad=int32(*_u8(a,uint32(c)+4))
if ad&64==0{goto w
}
x:n=h
goto m
s:A=v
goto t
u:C=20
base.MemoryCopy(m,h+C,c+C,B)
goto v
w:ae= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ae-1
goto x
p: *_i32(a,uint32(b))= -1
Fn10898(m,0,2,8439566,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn11415(m,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i64(a,uint32(l1))= -3
goto n
g:f=Fn11476(m,1,i,24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if f==0{r=d
goto b
}
*_i64(a,uint32(f))=94489280513
x=i+1
*_i32(a,uint32(f)+16)=x
*_i64(a,uint32(f)+8)=0
D= *_i32(a,uint32(d)+16)
if uint32(x)<uint32(D){goto y
}
E=D
z:F=E+1
if F!=0{goto A
}
B:ap=int32(*_u8(a,uint32(d)+4))
if ap&64!=0{k=f
goto h
}
aq= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aq-1
k=f
goto h
y:E=x
goto z
A:G=20
base.MemoryCopy(m,f+G,d+G,F)
goto B
q:H=6
goto r
}
func Fn2804(m*base.Module,l0 int32,l1 int32){a:=m.M
var az,bT,o,aA,bU,F,p,bV,bW,bX,aB,aC,bY,aD,aE,bZ int32
var b0,b1,aF,c,b2,G,H,aG,b3,d,b4,g,aH,aI,aJ,aK int32
var b5,k,b6,b7,e,b8,I,b9,aL,y,J,ca,aM,cb,cc,aN int32
var z,aO,cd,q,r,aP,ce,K,aQ,aR,cf,aS,cg,aT,aU,aV int32
var A,aW,B,aX,aY,aZ,a0,a1,a2,h,i,a3,a4,a5,a6,a7 int32
var a8,a9,ba,ch,L,ci,b,N,O,cj,bb,bc,ck,cl,P,bd int32
var Q,R,cm,be,bf,cn,co,S,cp,T,cq,bg,bh,bi,cr,bj int32
var bk,bl,bm,U,bn,bo,V,W,cs,bp,bq,ct,cu,X,br,Y int32
var bs,Z,bt,f,bu,s,l,aa,ab,bv,ac,ad,bw,C,ae,bx int32
var af,ag,by,D,bz,ah,bA,ai,aj,bB,n,ak,bC,bD,bE,bF int32
var bG,bH,cv,cw,cx,t,E,cy,cz,cA,bI,bJ,cB int32
var bK,bL,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,bM,cM,bN,cN int64
var al,bO,cO,bP,cP,am,u,j,an,bQ,ao,cQ,v,ap,aq,ar int64
var bR,as,cR,w,at,au,av,bS,aw,cS,x,ax,ay int64
az=0
bT=m.G0
o=bT-16
m.G0=o
aA= *_i32(a,uint32(l0)+28)
if uint32(aA-3)<=4294967293{goto s
}
F=1
p=l0+48
bV=Fn2785(m,p,o+12,F,0)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV!=0{goto t
}
bX= *(*int32)(unsafe.Add(a,_consts[1]))
if bX!=0{G=F
H=p
goto j
}
aB=int32(*_u8(a,uint32(p)+8))
if aB==10{goto u
}
aD=p
aE=aB
v:switch aE&255-2{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
case 6:goto C
case 7:goto D
case 8,9,13,15:goto E
case 10:goto F
case 11:goto G
case 12:goto H
case 14:goto I
case 16:goto J
case 17:goto K
default:aF=8793884
}
L:c=aF
b: *_i32(a,uint32(o))=c
Fn11510(m,1,8752155,o)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
G=F
H=p
j:aG=0
Fn11503(m,1,G,aG,aG,H)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
e:m.G0=o+16
return
t:d= *_i32(a,uint32(o)+12)
b4=m.G0
g=b4-32
m.G0=g
*_i64(a,uint32(g)+8)=3
aH=268435455
aI=base.I32_wrap_i64(int64(2))&aH
*_i32(a,uint32(g)+20)=aI
bK=0
aJ=base.I32_wrap_i64(bK)&aH
*_i32(a,uint32(g)+24)=aJ
*_u32(a,uint32(g)+28)=uint32(bK)
if aJ!=0{goto M
}
aK=base.B2i32(aI!=0)
N: *_i32(a,uint32(g)+4)=aK
*_i32(a,uint32(g)+16)=g+20
b5=Fn31598(m,d,g+4)
a=m.M
m.G0=g+32
if 0<b5{goto O
}
Fn11511(m,1,9412856,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto e
s:Fn11502(m,1,2)
a=m.M
bU=m.ExcPending
if bU==0{G=az
H=az
goto j
}
a:return
J:aF=8787396
goto L
x:c=8879606
goto b
w:c=8905609
goto b
E:base.Wasm_trap_unreachable()
for{}
K:c=8524527
goto b
I:c=9023364
goto b
H:c=9017202
goto b
B:c=8423666
goto b
G:c=8952703
goto b
F:c=8952984
goto b
D:c=8987399
goto b
A:c=8850815
goto b
z:c=8524692
goto b
y:c=8482294
goto b
C:bZ= *_i32(a,uint32(aD))
b0= *_i32(a,uint32(bZ)+16)
b1= *_i32(a,uint32(b0)+4)
c=b1+20
goto b
u:aC= *_i32(a,uint32(p))
bY=int32(*_u8(a,uint32(aC)+16))
aD=aC+8
aE=bY
goto v
M:aK=2
goto N
O:k= *(*int32)(unsafe.Add(a,_consts[5]))
b6= *_i32(a,uint32(k)+24)
b7= *_i32(a,uint32(k)+16)
e=Fn11462(m,(b6-int32(uint32(b7^-1)>>30)&1)<<4- -64)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
bL=0
*_i64(a,uint32(e)+8)=bL
*_i64(a,uint32(e))=bL
I=e+16
Fn13598(m,I,k)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
aL=0
*_i32(a,uint32(I)+24)=aL
y= *_i32(a,uint32(k)+24)
if y==aL{goto f
}
J=e+48
ca=int32(*_u8(a,uint32(k)+19))
if ca&2==0{goto k
}
aM= *_i32(a,uint32(k)+216)
if aM==0{goto k
}
cb= *(*int32)(unsafe.Add(a,_consts[6]))
cc= *_i32(a,uint32(cb+aM))
aN=cc
P:z= *_i32(a,uint32(aN))
aO=z+y<<4
cd=int32(*_u8(a,uint32(k)))
if cd!=1{goto Q
}
aV=y&3
if aV!=0{goto R
}
a1=J
a2=z
S:if uint32((y-1)&268435455)<3{goto f
}
h=a1
i=a2
T:cE= *_i64(a,uint32(i)+8)
*_i64(a,uint32(h)+8)=cE
cF= *_i64(a,uint32(i))
*_i64(a,uint32(h))=cF
a3=24
cG= *_i64(a,uint32(i+a3))
*_i64(a,uint32(h+a3))=cG
a4=16
cH= *_i64(a,uint32(i+a4))
*_i64(a,uint32(h+a4))=cH
a5=40
cI= *_i64(a,uint32(i+a5))
*_i64(a,uint32(h+a5))=cI
a6=32
cJ= *_i64(a,uint32(i+a6))
*_i64(a,uint32(h+a6))=cJ
a7=48
cK= *_i64(a,uint32(i+a7))
*_i64(a,uint32(h+a7))=cK
a8=56
cL= *_i64(a,uint32(i+a8))
*_i64(a,uint32(h+a8))=cL
a9= -64
ba=i-a9
if ba!=aO{h=h-a9
i=ba
goto T
}
f:Fn14160(m,e)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=I
L=0
ci=m.G0
b=ci-32
m.G0=b
*_i32(a,uint32(b)+28)=L
*_i64(a,uint32(b)+20)=2
*_i32(a,uint32(b)+12)=L
*_i64(a,uint32(b)+4)=12884901889
*_i32(a,uint32(b)+16)=b+20
N=b+4
O= *_i32(a,uint32(d)+8)
cj= *_i32(a,uint32(N)+8)
if O!=cj{goto U
}
if O==1{goto V
}
cl=Fn31599(m,d,N)
a=m.M
P=cl
l:if P<=0{t=L
goto c
}
bd=0
*_i32(a,uint32(b)+28)=bd
*_i64(a,uint32(b)+20)=68719476751
*_i32(a,uint32(b)+12)=bd
*_i64(a,uint32(b)+4)=12884901890
*_i32(a,uint32(b)+16)=b+20
Q=b+4
R= *_i32(a,uint32(d)+8)
cm= *_i32(a,uint32(Q)+8)
if R!=cm{goto W
}
if R==1{goto X
}
co=Fn31599(m,d,Q)
a=m.M
S=co
m:if 0<S{goto Y
}
bo=0
*_i32(a,uint32(b)+28)=bo
*_i64(a,uint32(b)+20)=64692944895
*_i32(a,uint32(b)+12)=bo
*_i64(a,uint32(b)+4)=12884901890
*_i32(a,uint32(b)+16)=b+20
V=b+4
W= *_i32(a,uint32(d)+8)
cs= *_i32(a,uint32(V)+8)
if W!=cs{goto Z
}
if W==1{goto aa
}
cu=Fn31599(m,d,V)
a=m.M
X=cu
n:if 0<X{Z= -1
goto o
}
br= *_i32(a,uint32(d))
if br<=0{goto ab
}
Y= *_i32(a,uint32(d)+12)
bO=int64(*_u32(a,uint32(Y)))
bs=br-1
if bs==0{am=bO
goto p
}
cO=int64(*_u32(a,uint32(Y)+4))
bP=cO<<28|bO
if bs==1{am=bP
goto p
}
cP=int64(*_u32(a,uint32(Y)+8))
am=cP<<56|bP
p:Z=base.I32_wrap_i64(am)
o:bt=Z
ac:f=bt-1
if uint32(f)<2{goto g
}
bu=1
if base.B2i32(f&bu==0)&base.B2i32(f!=2)!=0{goto g
}
if f==2{n=bu
goto d
}
s=f-1
u=base.I64_extend_i32_u(s)
j=base.I64_extend_i32_u(f)
l=base.I32_ctz(s)
aa=int32(uint32(s)>>(uint(l)%32))
an=1
ab=aa
bQ=2
ad:ao=base.I64_rem_u_s(bQ,j)
if ab&1!=0{goto ae
}
v=an
af:bv=int32(uint32(ab)>>1)
if bv!=0{an=v
ab=bv
bQ=ao*ao
goto ad
}
ac=base.B2i32(s==base.I32_wrap_i64(v))|base.B2i32(v==1)
if uint32(l)<2{C=ac
goto h
}
if ac!=0{C=ac
goto h
}
ap=v
ad=2
ag:aq=base.I64_rem_u_s(ap*ap,j)
bw=base.B2i32(aq==u)
if uint32(l)<=uint32(ad){C=bw
goto h
}
if aq!=u{ap=aq
ad=ad+1
goto ag
}
C=bw
h:if C==0{goto g
}
if f==7{goto ah
}
ar=1
ae=aa
bR=7
ai:as=base.I64_rem_u_s(bR,j)
if ae&1!=0{goto aj
}
w=ar
ak:bx=int32(uint32(ae)>>1)
if bx!=0{ar=w
ae=bx
bR=as*as
goto ai
}
af=base.B2i32(s==base.I32_wrap_i64(w))|base.B2i32(w==1)
if uint32(l)<2{D=af
goto i
}
if af!=0{D=af
goto i
}
at=w
ag=2
al:au=base.I64_rem_u_s(at*at,j)
by=base.B2i32(au==u)
if uint32(l)<=uint32(ag){D=by
goto i
}
if au!=u{at=au
ag=ag+1
goto al
}
D=by
i:bz=0
if D==bz{n=bz
goto d
}
if f==61{goto am
}
av=1
bS=61
ah=aa
an:aw=base.I64_rem_u_s(bS,j)
if ah&1!=0{goto ao
}
x=av
ap:bA=int32(uint32(ah)>>1)
if bA!=0{av=x
bS=aw*aw
ah=bA
goto an
}
ai=base.B2i32(s==base.I32_wrap_i64(x))|base.B2i32(x==1)
if uint32(l)<2{n=ai
goto d
}
if ai!=0{n=ai
goto d
}
aj=2
ax=x
aq:ay=base.I64_rem_u_s(ax*ax,j)
bB=base.B2i32(ay==u)
if uint32(l)<=uint32(aj){n=bB
goto d
}
if ay!=u{aj=aj+1
ax=ay
goto aq
}
n=bB
d:ak=n
q:if ak==0{bt=f
goto ac
}
*_i64(a,uint32(b)+8)=3
bC=f&268435455
*_i32(a,uint32(b)+20)=bC
bD=0
*_i32(a,uint32(b)+28)=bD
bE=int32(uint32(f)>>28)
*_i32(a,uint32(b)+24)=bE
bF=2
if bE!=0{goto ar
}
bG=base.B2i32(bC!=bD)
as: *_i32(a,uint32(b)+4)=bG
*_i32(a,uint32(b)+16)=b+20
bH=Fn31601(m,b+4,e)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
if bH==0{t=bF
goto c
}
if bH!= -2{goto at
}
Fn14149(m,9722699)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
k:aN=k+32
goto P
Q:q=J
r=z
au:aP=4
ce= *_i32(a,uint32(r+aP))
K= *_i32(a,uint32(r))
aQ=8
aR= *_i32(a,uint32(r+aQ))
*_i32(a,uint32(q+aQ))=aR
*_i32(a,uint32(q+aP))=ce
*_i32(a,uint32(q))=K
if aR&65280!=0{goto av
}
aw:aS=12
cg= *_i32(a,uint32(r+aS))
*_i32(a,uint32(q+aS))=cg
aT=16
aU=r+aT
if aU!=aO{q=q+aT
r=aU
goto au
}
goto f
av:cf= *_i32(a,uint32(K))
*_i32(a,uint32(K))=cf+1
goto aw
R:A=J
aW=aV
B=z
ax:cC= *_i64(a,uint32(B)+8)
*_i64(a,uint32(A)+8)=cC
cD= *_i64(a,uint32(B))
*_i64(a,uint32(A))=cD
aX=16
aY=A+aX
aZ=B+aX
a0=aW-1
if a0!=0{A=aY
aW=a0
B=aZ
goto ax
}
a1=aY
a2=aZ
goto S
c:m.G0=b+32
if aA==1{goto e
}
E= *_i32(a,uint32(l0)+64)
cy= *_i32(a,uint32(E)+24)
if cy!=0{goto ay
}
Fn13804(m,E+8)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
bI=2
if t==bI{goto az
}
bJ=bI
aA: *_i32(a,uint32(E)+16)=bJ
goto e
U:bb=1
if O==bb{goto aB
}
bc=bb
aC:P=bc
goto l
aB:bc= -1
goto aC
V:ck=Fn31599(m,N,d)
a=m.M
P=ck
goto l
W:be=1
if R==be{goto aD
}
bf=be
aE:S=bf
goto m
aD:bf= -1
goto aE
X:cn=Fn31599(m,Q,d)
a=m.M
S=cn
goto m
Y:Fn14205(m,e,d,0)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
T=1
cq= *_i32(a,uint32(e)+8)
if cq==T{t=T
goto c
}
bg= *_i32(a,uint32(e))
if bg==0{goto aF
}
bh=bg-1
bi=bh*28
cr= *_i32(a,uint32(e)+12)
bj= *_i32(a,uint32(cr+bh<<2))
if bj!=0{goto aG
}
bk=bi
aH:bl=bk
aI:if 64<bl{t=T
goto c
}
bm= *_i32(a,uint32(e))
if 0<bm{goto aJ
}
aK:t=2
goto c
aF:bl=0
goto aI
aG:bk=bi-base.I32_clz(bj)+32
goto aH
aJ:U= *_i32(a,uint32(e)+12)
bM=int64(*_u32(a,uint32(U)))
bn=bm-1
if bn==0{al=bM
goto r
}
cM=int64(*_u32(a,uint32(U)+4))
bN=cM<<28|bM
if bn==1{al=bN
goto r
}
cN=int64(*_u32(a,uint32(U)+8))
al=cN<<56|bN
r:if 2462906046218231<uint64(al){t=1
goto c
}
goto aK
Z:bp=1
if W==bp{goto aL
}
bq=bp
aM:X=bq
goto n
aL:bq= -1
goto aM
aa:ct=Fn31599(m,V,d)
a=m.M
X=ct
goto n
ab:Z=0
goto o
g:n=0
goto d
ae:cQ=base.I64_rem_u_s(an*ao,j)
v=cQ
goto af
ah:ak=1
goto q
aj:cR=base.I64_rem_u_s(ar*as,j)
w=cR
goto ak
am:ak=1
goto q
ao:cS=base.I64_rem_u_s(av*aw,j)
x=cS
goto ap
ar:bG=bF
goto as
at:Fn14151(m)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ay:Fn11615(m,E,1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
goto e
az:bJ=3
goto aA
}
func Fn3243(m*base.Module,l0 int32,l1 int32){a:=m.M
var h,ad,b,ae,af,B,ag,C,ah,p,ai,aj,D,E,ak,F int32
var G,H,I,al,q,am,an,ao,ap,aq,ar,d,as,c,r,e int32
var f,g,J,at,au,i,av,j,K,aw,L,ax,ay,N,O,az int32
var aA,aB,P,s,aC,Q,k,aD,R,t,aE,S,l,u,T,aF int32
var v,U,V,W,w,X,n,aG,Y,Z,o,x,y,aH,aI,z int32
var aJ,aK,aa,aL,aM,aN,ab,aO,aP,aQ,aR,aS,ac,A,aT,aU int32
var aV,aW int32
_,_,_,_,_,_,_=an,ax,az,aH,aJ,aT,aV
h=0
ad=m.G0
b=ad-144
m.G0=b
ae=2
*_u16(a,uint32(b)+84)=uint16(ae)
*_i32(a,uint32(b)+80)=26254004
*_i32(a,uint32(b)+76)=h
Fn3096(m,h)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
B=1
ag= *_i32(a,uint32(l0)+28)
if ag!=B{goto g
}
p=l0+48
ai=int32(*_u8(a,uint32(l0)+56))
if ai==6{goto h
}
D=1
E=Fn11520(m,p,D)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if E!=0{q=E
goto b
}
F=p
G=9
H=D
I=4
i:Fn11503(m,G,H,0,I,F)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c:aV=Fn35521(m,b+80)
a=m.M
aW=m.ExcPending
if aW==0{m.G0=b+144
return
}
a:return
b:am= *_i32(a,uint32(q)+16)
an=Fn3115(m,b+80,q+20,am,b+76)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[7]))=ap
aq= *_i32(a,uint32(b)+76)
if 0<aq{goto j
}
d=b+12
as=m.G0
c=as-3488
m.G0=c
*_i32(a,uint32(c)+276)=25840696
r= -3200
k:e=c+276+r
f=2
*_u16(a,uint32(e+3464))=uint16(f)
g=26254004
*_i32(a,uint32(e+3460))=g
*_u16(a,uint32(e+3400))=uint16(f)
*_i32(a,uint32(e+3396))=g
*_u16(a,uint32(e+3336))=uint16(f)
*_i32(a,uint32(e+3332))=g
*_u16(a,uint32(e+3272))=uint16(f)
*_i32(a,uint32(e+3268))=g
*_u16(a,uint32(e+3208))=uint16(f)
*_i32(a,uint32(e+3204))=g
J=r+320
if J!=0{r=J
goto k
}
*_i64(a,uint32(c)+3480)=0
*_i32(a,uint32(c))=25840716
base.MemoryFill(m,c+68,int32(0),int32(65))
Fn31995(m,c+136,b+80,c+276,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=m.G0
i=au-16
m.G0=i
av=2
*_u16(a,uint32(d)+4)=uint16(av)
*_i32(a,uint32(d))=26254004
j=0
l:K=int32(*_i8(a,uint32(j+(c+116))))
if 0<K{goto m
}
n:O=j+1
if O!=16{j=O
goto l
}
az=Fn35527(m,d,d)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=int32(*_u8(a,uint32(c)+132))
if aB==0{goto d
}
P=97
s=0
aC= *_i32(a,uint32(d)+8)
Q=int32(*_i16(a,uint32(d)+4))
if Q<s{goto o
}
k=Q>>5
p:aD= *_i32(a,uint32(d)+16)
R=int32(*_u16(a,uint32(d)+4))
if R&2!=0{goto q
}
t=aD
r:aE= *_i32(a,uint32(d)+8)
S=base.I32_extend16_s(R)
if S<0{goto s
}
l=S>>5
t:if s<l{goto u
}
u=l
v:T=0
aF=m.G0
v=aF-16
m.G0=v
*_u16(a,uint32(v)+14)=uint16(P)
U=l-u
if k<U{goto w
}
V=U
x:W=0
if W<=k{goto y
}
w=W
z:if w<=0{o=T
goto e
}
X=w<<1
n=t+u<<1
A:aG=int32(*_u16(a,uint32(n)))
if P==aG{goto B
}
Y=2
Z=X-Y
if Z!=0{X=Z
n=n+Y
goto A
}
o=T
e:m.G0=v+16
if o!=0{goto C
}
x= -1
D:if x<0{goto d
}
y=0
aH=Fn35518(m,d,x,1,y,y,y)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d:m.G0=i+16
*_i32(a,uint32(c)+276)=25840696
z=3140
E:aJ=Fn35521(m,c+276+z)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aa=z+ -64
if aa!= -60{z=aa
goto E
}
m.G0=c+3488
aL= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[7]))=aL
aM= *_i32(a,uint32(b)+76)
if 0<aM{goto F
}
ab=Fn3116(m,b+12,b+76)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP= *_i32(a,uint32(b)+76)
*(*int32)(unsafe.Add(a,_consts[7]))=aP
aQ= *_i32(a,uint32(b)+76)
if 0<aQ{goto G
}
*_i32(a,uint32(l1))=ab
aS=int32(*_u8(a,uint32(ab)+4))
if aS&64!=0{goto H
}
ac=262
I:A=ac
f: *_i32(a,uint32(l1)+8)=A
aT=Fn35521(m,b+12)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto c
g:C=1
Fn11502(m,C,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
F=h
G=B
H=h
I=0
goto i
h:aj= *_i32(a,uint32(p))
q=aj
goto b
j:Fn3097(m,0,8850496)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:aw=int32(*_i8(a,uint32(j+(c+100))))
L=K
J: *_u16(a,uint32(i)+14)=uint16(aw)
ax=Fn35502(m,d,i+14,0,1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
N=L-1
if N!=0{L=N
goto J
}
goto n
o:k=aC
goto p
q:t=b+18
goto r
s:l=aE
goto t
u:u=s
goto v
w:V=k
goto x
y:w=V
goto z
B:o=n
goto e
C:x=(o-t)>>1
goto D
F:Fn3097(m,0,8710471)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
A=2
goto f
G:Fn3097(m,0,9370461)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
A=2
goto f
H:ac=6
goto I
}
func Fn3316(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,an,b,D,E,F,G,ao,s,ap,aq,H,I,ar,t,u int32
var J,K,L,as,N,O,P,Q,R,S,T,at,au,h,av,aw int32
var ax,ay,az,U,i,v,aA,c,j,V,W,e,aB,d,aC,aD int32
var aE,aF,k,aG,X,l,Y,w,Z,aH,n,aI,x,o,y,aa int32
var ab,ac,p,aJ,ad,aK,q,ae,aL,aM,aN,aO,af,f,aP,aQ int32
var ag,ah,ai,aj,z,ak,al,A,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,a0,a1,a2,r,B,a3,am,a4,C,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd int32
_,_,_,_=aD,aM,ba,bc
g=0
an=m.G0
b=an-144
m.G0=b
D=2
*_u16(a,uint32(b)+84)=uint16(D)
E=26254004
*_i32(a,uint32(b)+80)=E
*_u16(a,uint32(b)+20)=uint16(D)
*_i32(a,uint32(b)+16)=E
F= *_i32(a,uint32(l0)+28)
if uint32(F-3)<=4294967293{goto h
}
s=l0+48
ap=int32(*_u8(a,uint32(l0)+56))
if ap==6{goto i
}
H=1
I=Fn11520(m,s,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if I!=0{t=I
goto e
}
N=s
O=H
P=4
j:Q=9
R=N
S=P
T=O
k:Fn11503(m,Q,T,0,S,R)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
c:ba=Fn35521(m,b+16)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn35521(m,b+80)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
m.G0=b+144
return
d: *_i32(a,uint32(b)+12)=0
av= *_i32(a,uint32(t)+16)
aw=Fn3115(m,b+80,t+20,av,b+12)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw== -1{goto l
}
U=0
*_i32(a,uint32(b)+12)=U
i=b+80
if h!=0{goto m
}
v=U
n:aA=m.G0
c=aA-160
m.G0=c
j=b+16
V=int32(*_u16(a,uint32(j)+4))
if V&1!=0{goto o
}
W=V&30
p: *_u16(a,uint32(j)+4)=uint16(W)
e=b+12
aB= *_i32(a,uint32(e))
if aB<=0{goto q
}
r:m.G0=c+160
aZ= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[7]))=aZ
a0= *_i32(a,uint32(b)+12)
if 0<a0{goto s
}
a2= *_i32(a,uint32(b)+24)
r=int32(*_i16(a,uint32(b)+20))
if r<0{goto t
}
B=r>>5
u:if B==0{goto v
}
am=0
*_i32(a,uint32(b)+12)=am
if r&17!=0{C=am
goto f
}
if r&2!=0{C=b+22
goto f
}
a4= *_i32(a,uint32(b)+32)
C=a4
f:a5=Fn3090(m,C,B,b+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+12)
*(*int32)(unsafe.Add(a,_consts[7]))=a7
a8= *_i32(a,uint32(b)+12)
if 0<a8{goto w
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=a5
goto c
x:au= *_i32(a,uint32(u))
h=au
goto d
h:G=1
Fn11502(m,G,2)
a=m.M
ao=m.ExcPending
if ao==0{Q=G
R=g
S=g
T=g
goto k
}
a:return
e:if F==1{h=g
goto d
}
u=l0- -64
J=int32(*_u8(a,uint32(l0)+72))
if J==6{goto x
}
if J==1{h=g
goto d
}
K=2
L=Fn11520(m,u,K)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if L!=0{h=L
goto d
}
N=u
O=K
P=5
goto j
i:aq= *_i32(a,uint32(s))
t=aq
goto e
l:ay= *_i32(a,uint32(b)+12)
Fn3101(m,ay,9383050)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
m:v=h+20
goto n
o:W=2
goto p
q:d=Fn35679(m,0,8588741,e)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD=Fn35666(m,d,8588728,d,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(e))
if 0<aF{goto b
}
k=0
*_i32(a,uint32(c)+156)=k
aG= *_i32(a,uint32(i)+8)
X=int32(*_i16(a,uint32(i)+4))
if X<k{goto y
}
l=X>>5
z:Y=16
w=c+Y
Z=127
aH=m.G0
n=aH-Y
m.G0=n
if w==0{q=0
goto A
}
aI= *_i32(a,uint32(i)+8)
x=int32(*_i16(a,uint32(i)+4))
if x<0{goto B
}
o=x>>5
C:if k<o{goto D
}
y=o
E:aa=o-y
if l<aa{goto F
}
ab=aa
G:ac=0
if ac<=l{goto H
}
p=ac
I:if p<=Z{goto J
}
K: *_i32(a,uint32(n)+12)=0
aK=Fn35781(m,w,Z,p,n+12)
a=m.M
q=aK
A:m.G0=n+16
if q==0{goto b
}
if 128<=q{goto b
}
ae=c+16
aL=0
*_u8(a,uint32(ae+q))=uint8(aL)
aM=Fn35666(m,d,ae,d,c+156)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *_i32(a,uint32(c)+156)
if 0<aO{goto b
}
af=0
*_i32(a,uint32(c)+12)=af
if v==af{goto g
}
f=Fn35668(m,d,v,c+12,c+156)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(c)+156)
if 0<aQ{goto g
}
ag=32
ah=int32(*_u16(a,uint32(f)))
if ah==ag{al=f
goto L
}
ai=f
aj=ah
M:if aj==0{goto N
}
z=ai+2
ak=int32(*_u16(a,uint32(z)))
if ak!=ag{ai=z
aj=ak
goto M
}
al=z
L:A=al
O:if A==0{goto P
}
Fn32795(m,j,f,(A-f)>>1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
b:Fn35641(m,d)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto r
y:l=aG
goto z
B:o=aI
goto C
D:y=k
goto E
F:ab=l
goto G
H:p=ab
goto I
J:aJ= *_i32(a,uint32(i)+16)
if x&2!=0{goto Q
}
ad=aJ
R:Fn35272(m,y<<1+ad,w,p)
a=m.M
goto K
Q:ad=b+86
goto R
g:aT=Fn35668(m,d,9424170,c+12,e)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(e))
if 0<aV{goto b
}
aW= *_i32(a,uint32(c)+12)
Fn32795(m,j,aT,aW)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto b
N:A=0
goto O
P:Fn32795(m,j,f,-1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
s:Fn3097(m,0,8926059)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
t:B=a2
goto u
v:Fn3101(m,1,8926034)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
w:Fn3097(m,0,9370642)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
}
func Fn3657(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,Q,b,l,u,R,n,S,v,T,U,o,V,w,W,X int32
var x,y,z,A,B,C,Y,Z,aa,ab,ac,D,f,ad,ae,E int32
var af,j,g,ag,ah,F,ai,aj,p,k,ak,al,G,am,an,q int32
var r,ao,c,d,ap,aq,ar,h,as,at,i,au,H,I,J,K int32
var av,aw,ax,e,ay,L int32
var N,az,aA,O,P,s int64
_,_=ab,am
t=0
N=0
Q=m.G0
b=Q-48
m.G0=b
*_i64(a,uint32(b)+24)=N
*_i64(a,uint32(b)+16)=N
*_i64(a,uint32(b)+8)=512
l= *_i32(a,uint32(l0)+28)
if uint32(l-4)<=4294967292{goto i
}
if l==1{goto b
}
n=l0- -64
S=int32(*_u8(a,uint32(l0)+72))
if S==4{goto j
}
v=2
T=Fn11526(m,n,b+16,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{x=n
y=v
goto k
}
l:if l!=3{goto b
}
o=l0+80
V=int32(*_u8(a,uint32(l0)+88))
if V==4{goto m
}
w=3
W=Fn11526(m,o,b+8,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W!=0{goto b
}
x=o
y=w
k:z=9
A=x
B=y
n:C=0
Fn11503(m,z,B,C,C,A)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
c:m.G0=b+48
return
b:O= *_i64(a,uint32(b)+8)
if uint64(O-2147483648)<=18446744069414584319{goto o
}
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+40)=0
*_u32(a,uint32(b)+36)=uint32(O)
aa= *_i32(a,uint32(b)+16)
ab=Fn3635(m,b+24,l0+48,aa,b+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
P= *_i64(a,uint32(b)+16)
if P&4194816!=4194304{goto p
}
j= *_i32(a,uint32(b)+40)
if j==0{goto e
}
g= *_i32(a,uint32(b)+24)
if g!=0{goto q
}
k=j
r: *_i32(a,uint32(b)+28)=0
ak= *(*int32)(unsafe.Add(a,_consts[8]))
if uint32(k)<=11{goto s
}
G=8646096
t:am=Fn11970(m,ak,G,base.I64_extend_i32_u(k))
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto c
i:u=1
Fn11502(m,u,3)
a=m.M
R=m.ExcPending
if R==0{z=u
A=t
B=t
goto n
}
a:return
j:az= *_i64(a,uint32(n))
*_i64(a,uint32(b)+16)=az
goto l
m:aA= *_i64(a,uint32(o))
*_i64(a,uint32(b)+8)=aA
goto b
o: *_i64(a,uint32(b))=9223372034707292160
Fn11511(m,3,9101494,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto c
e:q= *_i32(a,uint32(b)+24)
if q!=0{goto u
}
ax= *(*int32)(unsafe.Add(a,_consts[9]))
e=ax
d: *_i32(a,uint32(l1))=e
ay= *_i32(a,uint32(e)+4)
if ay&64!=0{goto v
}
L=262
w: *_i32(a,uint32(l1)+8)=L
goto c
p:s=0
*(*int64)(unsafe.Add(a,_consts[10]))=s
D= *_i32(a,uint32(b)+40)
*(*int32)(unsafe.Add(a,_consts[11]))=D
*(*int64)(unsafe.Add(a,_consts[12]))=s
*(*int32)(unsafe.Add(a,_consts[13]))=0
if P&512!=s{goto e
}
if D==0{goto e
}
f= *_i32(a,uint32(b)+24)
if f==0{goto f
}
ad=int32(*_u8(a,uint32(f)+4))
if ad&64!=0{goto f
}
ae= *_i32(a,uint32(f))
E=ae-1
*_i32(a,uint32(f))=E
if E!=0{goto f
}
Fn11415(m,f)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto c
q:ag=int32(*_u8(a,uint32(g)+4))
if ag&64!=0{p=j
goto g
}
ah= *_i32(a,uint32(g))
F=ah-1
*_i32(a,uint32(g))=F
if F!=0{p=j
goto g
}
Fn11415(m,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+40)
p=aj
g: *_i32(a,uint32(b)+24)=0
k=p
goto r
s:al= *_i32(a,uint32(k<<2)+uint32(_consts[14]))
G=al
goto t
u:r=0
ao= *_i32(a,uint32(q)+16)
*_u8(a,uint32(q+ao)+20)=uint8(r)
c= *_i32(a,uint32(b)+24)
if c==r{e=r
goto d
}
d= *_i32(a,uint32(c)+16)
ap= *_i32(a,uint32(b)+28)
if uint32(ap)<=uint32(d){goto x
}
aq=int32(*_u8(a,uint32(c)+4))
if aq&64!=0{goto h
}
ar= *_i32(a,uint32(c))
if ar!=1{goto h
}
h=Fn11467(m,c,1,d,24)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i64(a,uint32(h)+8)=0
*_i32(a,uint32(h)+16)=d
at= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=at& -513
*_i32(a,uint32(b)+28)=d
e=h
goto d
x:e=c
goto d
h:i=Fn11462(m,(d+28)&-8)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(i)+16)=d
*_i64(a,uint32(i))=94489280513
*_i64(a,uint32(i)+8)=0
H= *_i32(a,uint32(c)+16)
if uint32(d)<uint32(H){goto y
}
I=H
z:J=I+1
if J!=0{goto A
}
B:av=int32(*_u8(a,uint32(c)+4))
if av&64==0{goto C
}
D: *_i32(a,uint32(b)+28)=d
e=i
goto d
y:I=d
goto z
A:K=20
base.MemoryCopy(m,i+K,c+K,J)
goto B
C:aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw-1
goto D
v:L=6
goto w
}
func Fn4312(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aA,x,y,h,aB,i,z,j,A,B,aC,C,D,c,aD int32
var aE,E,F,aF,G,H,I,k,aG,l,J,n,K,L,aH,N int32
var O,aI,d,aJ,aK,P,Q,aL,R,S,T,o,aM,p,U,q int32
var V,W,aN,X,Y,Z,r,aO,s,aa,t,ab,ac,aP,ad,ae int32
var e,aQ,aR,af,ag,aS,ah,ai,aj,ak,g,aT,aU,al,am,aV int32
var an,aW,aX,aY,ao,aZ,a0,a1,a2,ap,aq,u,a3,v,ar,w int32
var as,at,a4,au,av,a5,f,a6,a7,aw,ax,a8,ay,az,a9,ba int32
var bb int32
b= *_i32(a,uint32(l1)+40)
aA=int32(*_u8(a,uint32(l1)+44))
if aA&1!=0{goto r
}
aj=b-179
if 10<uint32(aj){goto d
}
ak=int32(1)<<(uint(aj)%32)
if ak&1185!=0{goto e
}
if ak&66==0{goto d
}
s:g= *_i32(a,uint32(l0)+16)
aT= *_i32(a,uint32(g))
aU= *_i32(a,uint32(g)+8)
al= *_i32(a,uint32(aT+aU<<2-4))
am= *_i32(a,uint32(al)+4)
switch am-181{case 0,8:goto t
case 1,2,3,4,5,6,7:goto f
default:}
if am!=101{goto f
}
t:aV= *_i32(a,uint32(al)+12)
if aV==2{goto u
}
f:an= *_i32(a,uint32(g)+8)
if an==0{goto v
}
*_i32(a,uint32(g)+8)=an-1
v:goto s
c:ba=Fn4315(m,l0,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
return ba
b:Fn4265(m,l0,l1,1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
return 1
g:if b!=101{goto c
}
goto b
r:switch b-178{case 0:goto w
case 1,6,8:goto x
case 2,7:goto b
case 3,4,5,9,10:goto c
case 11:goto y
default:}
x=b-31
if!(uint32(x)<=10){goto g
}
if int32(1)<<(uint(x)%32)&1553==0{goto g
}
goto b
x:T= *_i32(a,uint32(l0)+16)
o= *_i32(a,uint32(T)+8)
if o==0{goto h
}
aM= *_i32(a,uint32(T))
p=aM+o<<2-4
U=o
z:q= *_i32(a,uint32(p))
V= *_i32(a,uint32(q)+12)
W= *_i32(a,uint32(q)+4)
if base.B2i32(b==W)&base.B2i32(V==2)!=0{Y=q
goto A
}
aN=Fn4148(m,W,V,64)
a=m.M
if aN!=0{goto h
}
X=U-1
if X!=0{p=p-4
U=X
goto z
}
h:Y=0
A:if Y==0{goto b
}
Z= *_i32(a,uint32(l0)+16)
r= *_i32(a,uint32(Z)+8)
if r==0{goto i
}
aO= *_i32(a,uint32(Z))
s=aO+r<<2-4
aa=r
B:t= *_i32(a,uint32(s))
ab= *_i32(a,uint32(t)+12)
ac= *_i32(a,uint32(t)+4)
if base.B2i32(189==ac)&base.B2i32(ab==2)!=0{ae=t
goto C
}
aP=Fn4148(m,ac,ab,64)
a=m.M
if aP!=0{goto i
}
ad=aa-1
if ad!=0{s=s-4
aa=ad
goto B
}
i:ae=0
C:if ae==0{goto D
}
E:e= *_i32(a,uint32(l0)+16)
aQ= *_i32(a,uint32(e))
aR= *_i32(a,uint32(e)+8)
af= *_i32(a,uint32(aQ+aR<<2-4))
ag= *_i32(a,uint32(af)+4)
switch ag-181{case 0,8:goto F
case 1,2,3,4,5,6,7:goto j
default:}
if ag!=101{goto j
}
F:aS= *_i32(a,uint32(af)+12)
if aS==2{goto G
}
j:ah= *_i32(a,uint32(e)+8)
if ah==0{goto H
}
*_i32(a,uint32(e)+8)=ah-1
H:goto E
w:I= *_i32(a,uint32(l0)+16)
k= *_i32(a,uint32(I)+8)
if k==0{goto k
}
aG= *_i32(a,uint32(I))
l=aG+k<<2-4
J=k
I:n= *_i32(a,uint32(l))
K= *_i32(a,uint32(n)+12)
L= *_i32(a,uint32(n)+4)
if base.B2i32(189==L)&base.B2i32(K==2)!=0{O=n
goto J
}
aH=Fn4148(m,L,K,64)
a=m.M
if aH!=0{goto k
}
N=J-1
if N!=0{l=l-4
J=N
goto I
}
k:O=0
J:if O==0{goto K
}
L:d= *_i32(a,uint32(l0)+16)
aJ= *_i32(a,uint32(d))
aK= *_i32(a,uint32(d)+8)
P= *_i32(a,uint32(aJ+aK<<2-4))
Q= *_i32(a,uint32(P)+4)
switch Q-181{case 0,8:goto M
case 1,2,3,4,5,6,7:goto l
default:}
if Q!=101{goto l
}
M:aL= *_i32(a,uint32(P)+12)
if aL==2{goto N
}
l:R= *_i32(a,uint32(d)+8)
if R==0{goto O
}
*_i32(a,uint32(d)+8)=R-1
O:goto L
y:y= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(y)+8)
if h==0{goto m
}
aB= *_i32(a,uint32(y))
i=aB+h<<2-4
z=h
P:j= *_i32(a,uint32(i))
A= *_i32(a,uint32(j)+12)
B= *_i32(a,uint32(j)+4)
if base.B2i32(189==B)&base.B2i32(A==2)!=0{D=j
goto Q
}
aC=Fn4148(m,B,A,64)
a=m.M
if aC!=0{goto m
}
C=z-1
if C!=0{i=i-4
z=C
goto P
}
m:D=0
Q:if D==0{goto b
}
R:c= *_i32(a,uint32(l0)+16)
aD= *_i32(a,uint32(c))
aE= *_i32(a,uint32(c)+8)
E= *_i32(a,uint32(aD+aE<<2-4))
F= *_i32(a,uint32(E)+4)
switch F-181{case 0,8:goto S
case 1,2,3,4,5,6,7:goto n
default:}
if F!=101{goto n
}
S:aF= *_i32(a,uint32(E)+12)
if aF==2{goto T
}
n:G= *_i32(a,uint32(c)+8)
if G==0{goto U
}
*_i32(a,uint32(c)+8)=G-1
U:goto R
T:H= *_i32(a,uint32(c)+8)
if H==0{goto V
}
*_i32(a,uint32(c)+8)=H-1
V: *_i32(a,uint32(l0)+48)=3187
return 1
K:Fn4265(m,l0,l1,0)
a=m.M
aI=m.ExcPending
if aI==0{return 1
}
a:return 0
N:S= *_i32(a,uint32(d)+8)
if S==0{goto W
}
*_i32(a,uint32(d)+8)=S-1
W: *_i32(a,uint32(l0)+48)=3187
return 0
D:return 1
G:ai= *_i32(a,uint32(e)+8)
if ai==0{goto X
}
*_i32(a,uint32(e)+8)=ai-1
X: *_i32(a,uint32(l0)+48)=3187
return 0
e:aq= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(aq)+8)
if u==0{goto o
}
a3= *_i32(a,uint32(aq))
v=a3+u<<2-4
ar=u
Y:w= *_i32(a,uint32(v))
as= *_i32(a,uint32(w)+12)
at= *_i32(a,uint32(w)+4)
if base.B2i32(189==at)&base.B2i32(as==2)!=0{av=w
goto Z
}
a4=Fn4148(m,at,as,64)
a=m.M
if a4!=0{goto o
}
au=ar-1
if au!=0{v=v-4
ar=au
goto Y
}
o:av=0
Z:if av==0{goto aa
}
ab:f= *_i32(a,uint32(l0)+16)
a6= *_i32(a,uint32(f))
a7= *_i32(a,uint32(f)+8)
aw= *_i32(a,uint32(a6+a7<<2-4))
ax= *_i32(a,uint32(aw)+4)
switch ax-181{case 0,8:goto ac
case 1,2,3,4,5,6,7:goto p
default:}
if ax!=101{goto p
}
ac:a8= *_i32(a,uint32(aw)+12)
if a8==2{goto ad
}
p:ay= *_i32(a,uint32(f)+8)
if ay==0{goto ae
}
*_i32(a,uint32(f)+8)=ay-1
ae:goto ab
d:ap=b-35
if 6<uint32(ap){goto c
}
if int32(1)<<(uint(ap)%32)&97==0{goto c
}
goto e
u:aW=Fn4268(m,l0,l1,2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto af
}
*_i32(a,uint32(l0)+48)=3185
aY= *_i32(a,uint32(l0)+20)
ao=Fn3749(m,aY,27983344)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l0)+60)=ao
if ao==0{return 1
}
ag:a0= *_i32(a,uint32(l0)+60)
if a0==0{goto ah
}
ai:a1= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(a1)+8)=0
a2= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(a2)+144)=3
return 1
af: *_i32(a,uint32(l0)+60)=2
goto ag
ah: *_i32(a,uint32(l0)+60)=16
goto ai
aa:Fn4265(m,l0,l1,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
return 1
ad:az= *_i32(a,uint32(f)+8)
if az==0{goto q
}
*_i32(a,uint32(f)+8)=az-1
q: *_i32(a,uint32(l0)+48)=3187
return 0
goto q
}
func Fn5168(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var A,B,l,C,D,E,F,G,n,c,aV,H,aW,I,aX,J int32
var aY,K,aZ,L,a0,N,a1,O,a2,P,a3,Q,a4,R,a5,S int32
var a6,T,a7,U,a8,V,a9,W,ba,o,X,Y,Z,aa,ab,ac int32
var ad,p,f,e,g,h,ae,b,af,ag,bb,ah,bc,ai,bd,aj int32
var be,ak,bf,al,bg,am,bh,an,bi,ao,bj,ap,bk,aq,bl,ar int32
var bm,as,bn,at,bo,au,bp,av,bq,i,q,aw,ax,j,r,s int32
var k,ay,t,az,aA,aB,aC,aD,br,u,aE,aF,aG,v,w,d int32
var aH,aI,bs,aJ,bt,aK,bu,aL,bv,aM,bw,aN,bx,aO,by,aP int32
var bz,x,aQ,aR,y,z,aS,bA,bB,aT,aU int32
A=int32(uint32(l0)>>16)
B=l0&65535
if 5552<=uint32(l2){goto b
}
f=l1
e=l2
g=A
h=B
c:if e!=0{goto d
}
aT=g
aU=h
e:return aT<<16|aU
b:l=l1
C=l2
D=A
E=B
f:F=D
G=E
n= -5552
g:c=l+n
aV=int32(*_u8(a,uint32(c)+uint32(_consts[15])))
H=G+aV
aW=int32(*_u8(a,uint32(c)+uint32(_consts[16])))
I=H+aW
aX=int32(*_u8(a,uint32(c)+uint32(_consts[17])))
J=I+aX
aY=int32(*_u8(a,uint32(c)+uint32(_consts[18])))
K=J+aY
aZ=int32(*_u8(a,uint32(c)+uint32(_consts[19])))
L=K+aZ
a0=int32(*_u8(a,uint32(c)+uint32(_consts[20])))
N=L+a0
a1=int32(*_u8(a,uint32(c)+uint32(_consts[21])))
O=N+a1
a2=int32(*_u8(a,uint32(c)+uint32(_consts[22])))
P=O+a2
a3=int32(*_u8(a,uint32(c)+uint32(_consts[23])))
Q=P+a3
a4=int32(*_u8(a,uint32(c)+uint32(_consts[24])))
R=Q+a4
a5=int32(*_u8(a,uint32(c)+uint32(_consts[25])))
S=R+a5
a6=int32(*_u8(a,uint32(c)+uint32(_consts[26])))
T=S+a6
a7=int32(*_u8(a,uint32(c)+uint32(_consts[27])))
U=T+a7
a8=int32(*_u8(a,uint32(c)+uint32(_consts[28])))
V=U+a8
a9=int32(*_u8(a,uint32(c)+uint32(_consts[29])))
W=V+a9
ba=int32(*_u8(a,uint32(c)+uint32(_consts[30])))
o=W+ba
X=H+F+I+J+K+L+N+O+P+Q+R+S+T+U+V+W+o
Y=n+16
if Y!=0{F=X
G=o
n=Y
goto g
}
Z=65521
aa=base.I32_rem_u_s(X,Z)
ab=base.I32_rem_u_s(o,Z)
ac=5552
ad=l+ac
p=C-ac
if 5551<uint32(p){l=ad
C=p
D=aa
E=ab
goto f
}
f=ad
e=p
g=aa
h=ab
goto c
d:if uint32(e)<16{goto h
}
ae=f+e&8176
b=f
af=g
ag=h
i:bb=int32(*_u8(a,uint32(b)))
ah=ag+bb
bc=int32(*_u8(a,uint32(b+1)))
ai=ah+bc
bd=int32(*_u8(a,uint32(b+2)))
aj=ai+bd
be=int32(*_u8(a,uint32(b+3)))
ak=aj+be
bf=int32(*_u8(a,uint32(b+4)))
al=ak+bf
bg=int32(*_u8(a,uint32(b+5)))
am=al+bg
bh=int32(*_u8(a,uint32(b+6)))
an=am+bh
bi=int32(*_u8(a,uint32(b+7)))
ao=an+bi
bj=int32(*_u8(a,uint32(b+8)))
ap=ao+bj
bk=int32(*_u8(a,uint32(b+9)))
aq=ap+bk
bl=int32(*_u8(a,uint32(b+10)))
ar=aq+bl
bm=int32(*_u8(a,uint32(b+11)))
as=ar+bm
bn=int32(*_u8(a,uint32(b+12)))
at=as+bn
bo=int32(*_u8(a,uint32(b+13)))
au=at+bo
bp=int32(*_u8(a,uint32(b+14)))
av=au+bp
bq=int32(*_u8(a,uint32(b+15)))
i=av+bq
q=ah+af+ai+aj+ak+al+am+an+ao+ap+aq+ar+as+at+au+av+i
aw=b+16
if aw!=ae{b=aw
af=q
ag=i
goto i
}
ax=e&15
if ax==0{y=q
z=i
goto a
}
j=ax
r=q
s=i
k=ae
j:ay=j&7
if ay==0{goto k
}
t=k
az=r
aA=s
aB=ay
l:aC=1
aD=t+aC
br=int32(*_u8(a,uint32(t)))
u=aA+br
aE=u+az
aF=aB-aC
if aF!=0{t=aD
az=aE
aA=u
aB=aF
goto l
}
aG=aD
v=aE
w=u
m:if uint32(j)<8{y=v
z=w
goto a
}
d=aG
aH=v
aI=w
n:bs=int32(*_u8(a,uint32(d)))
aJ=aI+bs
bt=int32(*_u8(a,uint32(d+1)))
aK=aJ+bt
bu=int32(*_u8(a,uint32(d+2)))
aL=aK+bu
bv=int32(*_u8(a,uint32(d+3)))
aM=aL+bv
bw=int32(*_u8(a,uint32(d+4)))
aN=aM+bw
bx=int32(*_u8(a,uint32(d+5)))
aO=aN+bx
by=int32(*_u8(a,uint32(d+6)))
aP=aO+by
bz=int32(*_u8(a,uint32(d+7)))
x=aP+bz
aQ=x+(aP+(aO+(aN+(aM+(aL+(aK+(aH+aJ)))))))
aR=d+8
if aR!=j+k{d=aR
aH=aQ
aI=x
goto n
}
y=aQ
z=x
a:aS=65521
bA=base.I32_rem_u_s(z,aS)
bB=base.I32_rem_u_s(y,aS)
aT=bB
aU=bA
goto e
h:j=e
r=g
s=h
k=f
goto j
k:aG=k
v=r
w=s
goto m
}
func Fn5490(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Y,b,Z,aa,ab,ac,ad,c,ae,x,y,z,j,af,A,g int32
var B,ag,ah,C,ai,D,aj,E,F,k,ak,G,p,f,al,am int32
var H,q,an,I,r,ao,ap,aq,ar,d,h,as,s,at,au,av int32
var aw,e,t,l,ax,ay,J,az,aA,aB,aC,aD,K,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,u,L,aO,aP,N,aQ,O,aR,aS int32
var aT,P,aU,aV,aW,Q,aX,i,aY,aZ,R,a0,v,S,a1,T int32
var w,a2,U,a3,a4,a5,V,a6,a7,W int32
var X,n,a8,a9,ba,bb,o int64
_=ax
Y=m.G0
b=Y-48
m.G0=b
*_i64(a,uint32(b)+40)=0
Z=int32(*_u8(a,uint32(l0)+16))
if Z&1!=0{goto l
}
ac=Fn11470(m,1,72)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
c=ac
m:ae=56
*_u8(a,uint32(l0)+17)=uint8(ae)
*_i32(a,uint32(l0)+4)=c
*_i64(a,uint32(c)+16)=0
x= *_i32(a,uint32(l0)+24)
y= *_i32(a,uint32(l0)+28)
z=Fn37982(m,x,59,y)
a=m.M
if z!=0{goto n
}
o:X=30
if l1==0{o=X
goto b
}
g= *_i32(a,uint32(l1))
n=2
B=0
ag=int32(*_u8(a,uint32(g)+8))
if ag&4!=0{goto p
}
D= *_i32(a,uint32(g)+16)
aj= *_i32(a,uint32(g)+12)
E= *_i32(a,uint32(D+(aj|base.I32_wrap_i64(n))<<2))
if E== -1{p=B
goto c
}
F=E
q:k=F+D
a9= *_i64(a,uint32(k)+16)
if a9!=n{goto f
}
ak= *_i32(a,uint32(k)+24)
if ak!=0{goto f
}
f=k
g:if f==0{o=X
goto b
}
al=int32(*_u8(a,uint32(f)+8))
if al==4{goto r
}
bb=Fn13641(m,f,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
o=bb
b:H=0
q= *_i32(a,uint32(l0)+24)
an=Fn38006(m,q,9358463)
a=m.M
if an!=0{goto s
}
I=0
r= *_i32(a,uint32(l0)+8)
if r==I{d=I
h=q
goto h
}
ao=Fn37997(m,r)
a=m.M
ap=Fn9322(m,r,ao,9575773,3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(l0)+24)
d=ap
h=ar
h:as=Fn38006(m,h,9358766)
a=m.M
if as!=0{e=H
t=h
goto i
}
s= *_i32(a,uint32(l0)+12)
if s==0{e=H
t=h
goto i
}
at=Fn37997(m,s)
a=m.M
au=Fn9322(m,s,at,9575773,3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(l0)+24)
e=au
t=aw
i:l= *_i32(a,uint32(l0)+28)
ax=Fn13743(m,b+40,l,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if l!=0{goto t
}
u:aA= *_i32(a,uint32(b)+40)
*_i32(a,uint32(aA)+16)=l
*_i64(a,uint32(b)+32)=o
Fn13747(m,b+40,9010635,b+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if d!=0{goto v
}
w:if e!=0{goto x
}
y:K= *_i32(a,uint32(b)+40)
aE= *_i32(a,uint32(K)+16)
aF=0
*_u8(a,uint32(K+aE)+20)=uint8(aF)
aG= *_i32(a,uint32(b)+40)
aH=Fn36602(m,aG+20)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(c))=aH
aJ=int32(*_u8(a,uint32(l0)+16))
if aJ&1!=0{goto z
}
aM=Fn11440(m)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
u=aM
A: *_i32(a,uint32(c)+36)=u
L=0
Fn13253(m,u,L,L,1)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*_u8(a,uint32(l0)+16))
if aP&1!=0{goto B
}
C:if d==0{goto d
}
aS=int32(*_u8(a,uint32(d)+4))
if aS&64!=0{goto d
}
aT= *_i32(a,uint32(d))
P=aT-1
*_i32(a,uint32(d))=P
if P!=0{goto d
}
Fn11415(m,d)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
d:if e==0{goto e
}
aV=int32(*_u8(a,uint32(e)+4))
if aV&64!=0{goto e
}
aW= *_i32(a,uint32(e))
Q=aW-1
*_i32(a,uint32(e))=Q
if Q!=0{goto e
}
Fn11415(m,e)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
e:i= *_i32(a,uint32(b)+40)
if i!=0{goto D
}
E:v=0
*_i32(a,uint32(b)+44)=v
S= *_i32(a,uint32(c))
if S==v{goto F
}
a1= *_i32(a,uint32(S)+256)
T=a1
G:if T==0{goto H
}
V=0
Fn5482(m,l0,V,7,9383542,V,9124182,1565)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l0))=23285584
Fn5492(m,l0)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
W=v
I:m.G0=b+48
return W
l:aa=Fn11492(m,1,72)
a=m.M
ab=m.ExcPending
if ab==0{c=aa
goto m
}
a:return 0
n:j=z
J:af=32
*_u8(a,uint32(j))=uint8(af)
A=Fn37982(m,j,59,x+y-j)
a=m.M
if A!=0{j=A
goto J
}
goto o
c:f=p
goto g
p:a8=int64(*_u32(a,uint32(g)+20))
if uint64(n)<uint64(a8){goto K
}
L:f=0
goto g
K:ah= *_i32(a,uint32(g)+16)
C=ah+base.I32_wrap_i64(n)<<4
ai=int32(*_u8(a,uint32(C)+8))
if ai!=0{p=C
goto c
}
goto L
M:p=B
goto c
f:G= *_i32(a,uint32(k)+12)
if G!= -1{F=G
goto q
}
goto M
r:ba= *_i64(a,uint32(f))
o=ba
goto b
s:d=0
h=q
goto h
t:J= *_i32(a,uint32(b)+40)
az= *_i32(a,uint32(J)+16)
base.MemoryCopy(m,J+az+20,t,l)
goto u
v: *_i32(a,uint32(b)+16)=d
Fn13747(m,b+40,9576253,b+16)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto w
x: *_i32(a,uint32(b))=e
Fn13747(m,b+40,9576265,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto y
z:aK=Fn11413(m,56)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
u=aK
goto A
B:N=Fn11413(m,56)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(c)+40)=N
O=0
Fn13253(m,N,O,O,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto C
D:aY=int32(*_u8(a,uint32(i)+4))
if aY&64!=0{goto j
}
aZ= *_i32(a,uint32(i))
R=aZ-1
*_i32(a,uint32(i))=R
if R!=0{goto j
}
Fn11415(m,i)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
j: *_i32(a,uint32(b)+40)=0
goto E
F:T=1
goto G
H:w= *_i32(a,uint32(c))
if w==0{goto k
}
*_i32(a,uint32(w)+240)=l0
*_i32(a,uint32(w)+236)=4088
k: *_i32(a,uint32(c)+24)= -1
a2=2
*_u8(a,uint32(l0)+22)=uint8(a2)
*_i32(a,uint32(l0))=23285584
U=1
a3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a3|U
a4=int32(*_u8(a,uint32(l0)+16))
a5=a4|8
*_u8(a,uint32(l0)+16)=uint8(a5)
W=U
goto I
goto k
}
func Fn5601(m*base.Module,l0 int32,l1 int32){a:=m.M
var am,f,w,k,an,ao,x,y,ap,z,l,aq,ar,A,B,as int32
var C,D,at,g,c,au,av,h,aw,E,ax,n,o,F,G,H int32
var i,I,j,J,ay,p,az,aA,aB,q,aC,aD,K,aE,aF,aG int32
var L,r,aH,aI,N,aJ,aK,O,aL,P,Q,aM,R,S,T,aN int32
var aO,U,b,V,aP,aQ,W,X,Y,Z,aR,aa,aS,ab,aT,ac int32
var aU,ad,s,aV,aW,aX,ae,aY,aZ,af,a0,a1,d,a2,ag,ah int32
var a3,a4,ai,t,a5,a6,u,e,a7,a8,aj,a9,ak,ba,bb,bc int32
var bd,be,v,bf,al,bg int32
_=bd
am=m.G0
f=am-16
m.G0=f
w= *_i32(a,uint32(l0)+28)
if w!=3{goto n
}
g=l0+48
c= *(*int32)(unsafe.Add(a,_consts[31]))
au=int32(*_u8(a,uint32(l0)+56))
if au==8{goto o
}
p=c
p:if p==0{goto q
}
aA= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,aA+20,0,g)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:m.G0=f+16
return
r:al=0
Fn10898(m,al,8,8971465,al)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
f:if d!=0{goto s
}
Fn36628(m,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:if 7<uint32(t){goto f
}
if int32(1)<<(uint(t)%32)&225==0{goto f
}
if b==0{goto t
}
a5= *_i32(a,uint32(b)+892)
if a5==0{goto u
}
a6= *_i32(a,uint32(b)+884)
u=a6
h:e=Fn5583(m,u)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
*_i32(a,uint32(f))=e+20
Fn10898(m,0,2,8628983,f)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
aj= *_i32(a,uint32(e)+4)
if aj&64!=0{goto c
}
a9= *_i32(a,uint32(e))
ak=a9-1
*_i32(a,uint32(e))=ak
if ak!=0{goto c
}
if aj&128!=0{goto v
}
Fn11415(m,e)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
c:Fn36628(m,d)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
w:if b==0{goto x
}
a4= *_i32(a,uint32(b)+256)
ai=a4
y:t=ai
goto g
z:ah=0
Fn13876(m,ah,8505735,ah)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
i:aP=Fn36676(m,b,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP!=0{goto r
}
W=20
X=U+W
Y=V+W
Z=Fn36648(m,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if Z!=0{goto A
}
B:ad=0
s=Fn36653(m,b,Y,X,ad,ad)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if aW&2==0{d=s
goto j
}
if b==0{goto C
}
aX= *_i32(a,uint32(b)+256)
ae=aX
D:if ae==0{d=s
goto j
}
Fn36628(m,s)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn36614(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
af=0
a0=Fn36653(m,b,Y,X,af,af)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
d=a0
j:if d==0{goto w
}
if d==0{goto E
}
a2= *_i32(a,uint32(d)+28)
ag=a2
F:t=ag
goto g
k:S= *(*int32)(unsafe.Add(a,_consts[33]))
T=0
Fn10898(m,T,8192,9042920,T)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if S==0{goto z
}
aO= *_i32(a,uint32(S-16))
U=R
b=aO
V=z
goto i
l:r=l0+80
aH=int32(*_u8(a,uint32(l0)+88))
if aH==6{goto G
}
N=Fn11520(m,r,3)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if N!=0{O=N
goto m
}
Fn11503(m,9,3,0,4,r)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
H:Fn11502(m,2,3)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
n:if w!=2{goto H
}
k=l0+48
an=int32(*_u8(a,uint32(l0)+56))
if an==6{goto I
}
x=1
y=Fn11520(m,k,x)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if y==0{C=k
D=x
goto J
}
z=y
K:l=l0- -64
aq=int32(*_u8(a,uint32(l0)+72))
if aq==6{goto L
}
A=2
B=Fn11520(m,l,A)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if B!=0{R=B
goto k
}
C=l
D=A
J:Fn11503(m,9,D,0,4,C)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
I:ao= *_i32(a,uint32(k))
z=ao
goto K
a:return
L:ar= *_i32(a,uint32(l))
R=ar
goto k
d:q=l0- -64
aC=int32(*_u8(a,uint32(l0)+72))
if aC==6{goto M
}
K=Fn11520(m,q,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if K!=0{L=K
goto l
}
Fn11503(m,9,2,0,4,q)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
o:if c==0{goto d
}
av= *_i32(a,uint32(g))
h= *_i32(a,uint32(av)+16)
if h==c{goto d
}
aw=int32(*_u8(a,uint32(c)+16))
if aw&1!=0{goto N
}
H=h
O:i= *_i32(a,uint32(H)+8)
I=base.B2i32(i==c)
if i==c{j=I
goto e
}
if i!=0{H=i
goto O
}
j=I
e:J=j
P:if J!=0{goto d
}
ay= *(*int32)(unsafe.Add(a,_consts[31]))
p=ay
goto p
N:E= *_i32(a,uint32(h)+312)
if E==0{goto Q
}
ax= *_i32(a,uint32(h)+328)
n=ax
o=E-1
R:F= *_i32(a,uint32(n))
G=base.B2i32(F==c)
if F==c{j=G
goto e
}
if o!=0{n=n+4
o=o-1
goto R
}
j=G
goto e
Q:J=0
goto P
q:Fn11503(m,9,1,0,18,g)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
M:aD= *_i32(a,uint32(q))
L=aD
goto l
m:aL= *_i32(a,uint32(g))
P= *_i32(a,uint32(aL-16))
if P!=0{U=O
b=P
V=L
goto i
}
Q=0
Fn13876(m,Q,9048978,Q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
G:aI= *_i32(a,uint32(r))
O=aI
goto m
A:aa=Z
S:Fn36628(m,aa)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ab=Fn36648(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ab!=0{aa=ab
goto S
}
ac=0
Fn10898(m,ac,8,8454520,ac)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto B
C:ae=1
goto D
E:ag=7
goto F
x:ai=1
goto y
t:u=9775526
goto h
u:u=9722635
goto h
v:Fn38023(m,e)
a=m.M
goto c
s:bc= *(*int32)(unsafe.Add(a,_consts[34]))
bd=Fn11547(m,l1,bc)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
v= *_i32(a,uint32(l1))
*_i32(a,uint32(v-8))=0
*_i32(a,uint32(v-12))=d
*_i32(a,uint32(v-16))=b
goto b
}
func Fn5823(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var J,b,n,K,L,j,N,O,P,v,Q,w,x,R,S,T int32
var U,V,W,y,k,z,o,X,e,Y,A,Z,p,aa,ab,f int32
var g,q,B,C,ac,r,ad,D,s,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,E,ao,ap,aq,ar,F,l,t,as,h,at,G,au int32
var u,av,aw,i,H,ax,ay,az,aA,I,aB,aC int32
var c,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,d int64
_,_,_=ap,az,aA
J=m.G0
b=J-16
m.G0=b
n=l1+20
*(*int32)(unsafe.Add(a,_consts[35]))=n
if l5!=1{goto b
}
K=int32(*_u8(a,uint32(n)))
if K==0{goto b
}
L=58
*_u16(a,uint32(b)+10)=uint16(L)
j=Fn11471(m,n)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=1
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(O)
Fn13509(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[37]))=1
v=28088176
Q=Fn13251(m,v,9402912,3)
a=m.M
w=0
*(*uint8)(unsafe.Add(a,_consts[38]))=uint8(base.B2i32(Q!=w))
x=4
R=Fn13251(m,v,9138593,x)
a=m.M
*(*uint8)(unsafe.Add(a,_consts[39]))=uint8(base.B2i32(R!=w))
Fn13253(m,27992888,x,4412,1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn13253(m,27992832,4,0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn13253(m,27992512,4,4412,1)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn13253(m,27992576,4,0,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=257
*(*uint16)(unsafe.Add(a,_consts[40]))=uint16(W)
y=b+10
k=b+12
if j!=0{o=j
goto e
}
z= *_i32(a,uint32(k))
if z!=0{o=z
goto e
}
f=0
c:if f!=0{goto f
}
g:H=0
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(H)
*(*uint8)(unsafe.Add(a,_consts[41]))=uint8(H)
Fn13313(m,27992888)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn13313(m,27992832)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
aD= *(*int64)(unsafe.Add(a,_consts[42]))
*(*int64)(unsafe.Add(a,_consts[43]))=aD
aE= *(*int64)(unsafe.Add(a,_consts[44]))
*(*int64)(unsafe.Add(a,_consts[45]))=aE
aF= *(*int64)(unsafe.Add(a,_consts[46]))
*(*int64)(unsafe.Add(a,_consts[47]))=aF
aG= *(*int64)(unsafe.Add(a,_consts[48]))
*(*int64)(unsafe.Add(a,_consts[49]))=aG
aH= *(*int64)(unsafe.Add(a,_consts[50]))
*(*int64)(unsafe.Add(a,_consts[51]))=aH
az=27992520
aI= *(*int64)(unsafe.Add(a,_consts[52]))
*(*int64)(unsafe.Add(a,_consts[53]))=aI
aJ= *(*int64)(unsafe.Add(a,_consts[54]))
*(*int64)(unsafe.Add(a,_consts[55]))=aJ
aK= *(*int64)(unsafe.Add(a,_consts[56]))
*(*int64)(unsafe.Add(a,_consts[57]))=aK
aA=27992584
aL= *(*int64)(unsafe.Add(a,_consts[58]))
*(*int64)(unsafe.Add(a,_consts[59]))=aL
aM= *(*int64)(unsafe.Add(a,_consts[60]))
*(*int64)(unsafe.Add(a,_consts[61]))=aM
aN= *(*int64)(unsafe.Add(a,_consts[62]))
*(*int64)(unsafe.Add(a,_consts[63]))=aN
aO= *(*int64)(unsafe.Add(a,_consts[64]))
*(*int64)(unsafe.Add(a,_consts[65]))=aO
aP= *(*int64)(unsafe.Add(a,_consts[66]))
*(*int64)(unsafe.Add(a,_consts[67]))=aP
aQ= *(*int64)(unsafe.Add(a,_consts[68]))
*(*int64)(unsafe.Add(a,_consts[69]))=aQ
I=8
*(*int32)(unsafe.Add(a,_consts[58]))=I
*(*int32)(unsafe.Add(a,_consts[52]))=I
Fn13317(m,28089512)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
d=0
*(*int64)(unsafe.Add(a,_consts[70]))=d
*(*int64)(unsafe.Add(a,_consts[37]))=d
*(*int64)(unsafe.Add(a,_consts[71]))=d
*(*int64)(unsafe.Add(a,_consts[72]))=d
*(*int64)(unsafe.Add(a,_consts[73]))=d
*(*int64)(unsafe.Add(a,_consts[74]))=d
*(*int64)(unsafe.Add(a,_consts[75]))=d
Fn11415(m,j)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b:m.G0=b+16
return 0
a:return 0
e:X=Fn38005(m,o,y)
a=m.M
e=X+o
Y=int32(*_u8(a,uint32(e)))
if Y==0{goto h
}
Z=Fn37992(m,e,y)
a=m.M
p=Z+e
aa=int32(*_u8(a,uint32(p)))
if aa!=0{goto i
}
*_i32(a,uint32(k))=0
f=e
goto c
h:A=0
*_i32(a,uint32(k))=A
f=A
goto c
i:ab=0
*_u8(a,uint32(p))=uint8(ab)
*_i32(a,uint32(k))=p+1
f=e
goto c
f:g=f
q=0
j:B=58
C=Fn37989(m,g,B)
a=m.M
ac=int32(*_u8(a,uint32(C)))
if ac==B{goto k
}
r=0
l:if r!=0{goto m
}
ad=Fn37997(m,g)
a=m.M
D=ad
n:s=0
ae=Fn5825(m,g,D,s,s,b+4,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto o
}
E= *_i32(a,uint32(b)+4)
*_i32(a,uint32(E)+264)=q
ao= *_i32(a,uint32(E)+220)
ap=Fn11207(m,ao,3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *_i32(a,uint32(b)+4)
*_i32(a,uint32(ar)+220)=0
F=b+10
l=b+12
t= *_i32(a,uint32(l))
if t!=0{goto p
}
i=0
d:if i!=0{g=i
q=q+1
goto j
}
goto g
k:r=C
goto l
m:D=r-g
goto n
o:ag=0
*(*uint16)(unsafe.Add(a,_consts[40]))=uint16(ag)
Fn11415(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn13313(m,27992512)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[52]))=8
Fn13313(m,27992576)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[58]))=8
Fn13313(m,27992888)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn13313(m,27992832)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13317(m,28089512)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=0
*(*int64)(unsafe.Add(a,_consts[70]))=c
*(*int64)(unsafe.Add(a,_consts[37]))=c
*(*int64)(unsafe.Add(a,_consts[71]))=c
*(*int64)(unsafe.Add(a,_consts[72]))=c
*(*int64)(unsafe.Add(a,_consts[73]))=c
*(*int64)(unsafe.Add(a,_consts[74]))=c
*(*int64)(unsafe.Add(a,_consts[75]))=c
an=0
*(*uint8)(unsafe.Add(a,_consts[36]))=uint8(an)
goto b
p:as=Fn38005(m,t,F)
a=m.M
h=as+t
at=int32(*_u8(a,uint32(h)))
if at==0{goto q
}
au=Fn37992(m,h,F)
a=m.M
u=au+h
av=int32(*_u8(a,uint32(u)))
if av!=0{goto r
}
*_i32(a,uint32(l))=0
i=h
goto d
q:G=0
*_i32(a,uint32(l))=G
i=G
goto d
r:aw=0
*_u8(a,uint32(u))=uint8(aw)
*_i32(a,uint32(l))=u+1
i=h
goto d
}
func Fn6695(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var E,bD,b,ax,d,j,bE,ay,bF,F,az,aA,G,H,aB,aC int32
var bG,aD,aE,aF,aG,aH,aI,aJ,h,i,aK,aL,bH,aM,aN,bI int32
var aO,aP,bJ,aQ,aR,bK,aS,aT,I,bL,bM,aU,aV,J,bN,aW int32
var bO,K,aX,bP,bQ,aY,c,L,r,s,bR,bS,aZ,a0,N,A int32
var bT,bU,O,P,bV,a1,bW,Q,R,bX,a2,S,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,a3,a4,e,t,b7,a5,b8,T,U,b9,a6 int32
var ca,V,W,cb,a7,k,a8,cc,cd,X,Y,ce,a9,Z,aa,cf int32
var ba,u,bb,bc,n,o,cg,bd,ch,ab,ac,ci,be,bf,cj,ad int32
var ae,ck,bg,v,cl,af,cm,cn,bh,B,bi,ag,ah,co,cp,cq int32
var cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,bj,bk,bl,f,w,cB int32
var bm,cC,ai,aj,cD,bn,cE,ak,al,cF,bo,l,bp,cG,cH,am int32
var an,cI,bq,ao,ap,cJ,br,x,bs,p,q,cK,bt,cL,aq,ar int32
var cM,bu,bv,cN,as,at,cO,bw,y,cP,au,cQ,cR,bx,C,by int32
var bz,cS,cT,bA,cU,cV,cW,cX,cY,cZ,c0,c1,D,c2,c3,z int32
var c4,c5,bB,c6,av,c7,bC,c8,c9,da,db,g int32
var aw,dc,dd,de,df,dg int64
_,_,_=bP,cl,cP
E=0
bD=m.G0
b=bD-96
m.G0=b
ax= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+92)=E
aw=0
*_i64(a,uint32(b)+84)=aw
*_i64(a,uint32(b)+76)=aw
*_i64(a,uint32(b)+68)=aw
d= *_i32(a,uint32(l0)+28)
if d==E{goto w
}
j=Fn11470(m,d,16)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
ay= *(*int32)(unsafe.Add(a,_consts[76]))
bF= *_i32(a,uint32(ay)+28)
if uint32(bF)<uint32(d){I= -1
goto i
}
F=0
if d==F{I=F
goto i
}
az=ay+48
aA=d&3
if aA==0{goto x
}
G=j
H=az
aB=aA
y:dc= *_i64(a,uint32(H))
aC=8
bG= *_i32(a,uint32(H+aC))
*_i32(a,uint32(G+aC))=bG
*_i64(a,uint32(G))=dc
aD=16
aE=H+aD
aF=G+aD
aG=aB-1
if aG!=0{G=aF
H=aE
aB=aG
goto y
}
aH=aF
aI=aE
aJ=d& -4
z:if uint32(d)<4{I=F
goto i
}
h=aH
i=aI
aK=aJ
A:dd= *_i64(a,uint32(i))
aL=8
bH= *_i32(a,uint32(i+aL))
*_i32(a,uint32(h+aL))=bH
*_i64(a,uint32(h))=dd
aM=16
de= *_i64(a,uint32(i+aM))
aN=24
bI= *_i32(a,uint32(i+aN))
*_i32(a,uint32(h+aN))=bI
*_i64(a,uint32(h+aM))=de
aO=32
df= *_i64(a,uint32(i+aO))
aP=40
bJ= *_i32(a,uint32(i+aP))
*_i32(a,uint32(h+aP))=bJ
*_i64(a,uint32(h+aO))=df
aQ=48
dg= *_i64(a,uint32(i+aQ))
aR=56
bK= *_i32(a,uint32(i+aR))
*_i32(a,uint32(h+aR))=bK
*_i64(a,uint32(h+aQ))=dg
aS= -64
aT=aK-4
if aT!=0{h=h-aS
i=i-aS
aK=aT
goto A
}
I=F
i:if I== -1{goto B
}
if d!=1{goto o
}
bM=int32(*_u8(a,uint32(j)+8))
if bM!=7{goto o
}
aU= *_i32(a,uint32(j))
aV= *_i32(a,uint32(aU)+24)
if aV!=0{c=aU
L=aV
r=1
goto j
}
k:Fn11415(m,j)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
g= -1
b:m.G0=b+96
return g
w:g= -1
goto b
a:return 0
x:aH=j
aI=az
aJ=d
goto z
B:Fn11415(m,j)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
g= -1
goto b
j:s=ax-83320
if l3==4{goto C
}
aZ=0
D: *_u16(a,uint32(ax-83304))=uint16(aZ)
*_i32(a,uint32(b)+64)=l3
*_i32(a,uint32(b)+60)=l2
a0=4
N=b+a0
A= *_i32(a,uint32(c)+20)
bT=int32(*_u8(a,uint32(c)+8))
if bT&a0!=0{goto E
}
if A!=0{goto F
}
*_i32(a,uint32(N))=0
p:bY=Fn6699(m,s,c,b+4,b+8)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY<0{goto G
}
b1= *_i32(a,uint32(b)+32)
b2= *_i32(a,uint32(b)+36)
Fn6964(m,b+60,b1,b2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4= *_i32(a,uint32(b)+40)
if b4!=0{goto H
}
I:a3=4
a4=b+a3
e= *_i32(a,uint32(c)+20)
t= *_i32(a,uint32(a4))
b7= *_i32(a,uint32(c)+8)
a5=b7&a3
if a5!=0{goto J
}
if uint32(e)<=uint32(t){goto c
}
ca= *_i32(a,uint32(c)+16)
V=t
W=ca+t<<5+8
K:cb=int32(*_u8(a,uint32(W)))
if cb!=0{k=V
goto q
}
a7=V+1
if e!=a7{V=a7
W=W+32
goto K
}
c:bb=int32(*_u16(a,uint32(b)+44))
bc=4
n= *_i32(a,uint32(c)+20)
o= *_i32(a,uint32(b+bc))
cg= *_i32(a,uint32(c)+8)
bd=cg&bc
if bd==0{goto L
}
bf=3
if uint32(n)<=uint32(o){B=bf
goto g
}
cj= *_i32(a,uint32(c)+16)
ad=o
ae=cj+o<<4+8
M:ck=int32(*_u8(a,uint32(ae)))
if ck!=0{v=ad
goto l
}
bg=ad+1
if n!=bg{ad=bg
ae=ae+16
goto M
}
B=bf
g:bi=B
N:if bi!=3{goto O
}
bz=bb
P:Fn11415(m,j)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cT= *_i32(a,uint32(b)+68)
if cT<=0{goto r
}
bA= -1
cU=Fn6700(m,l0,l1,s,base.I32_extend16_s(bz),b+60,l4,1,l5)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
if 0<=cU{goto r
}
Fn6963(m,b+60)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
if r!=0{g=bA
goto b
}
Fn13313(m,c)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn11415(m,c)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
g=bA
goto b
o:J=Fn11440(m)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
aW=0
Fn13253(m,J,d,aW,aW)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if d<=0{c=J
L=d
r=E
goto j
}
K=j
aX=d
Q:bP=Fn13301(m,J,K)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
aY=aX-1
if aY!=0{K=K+16
aX=aY
goto Q
}
c=J
L=d
r=E
goto j
C:bR= *_i32(a,uint32(s))
bS=int32(*_u16(a,uint32(bR)+148))
aZ=base.B2i32(bS!=1)
goto D
m: *_i32(a,uint32(N))=S
goto p
s:S=A
goto m
F:bW= *_i32(a,uint32(c)+16)
Q=0
R=bW+8
R:bX=int32(*_u8(a,uint32(R)))
if bX!=0{S=Q
goto m
}
a2=Q+1
if A!=a2{Q=a2
R=R+32
goto R
}
goto s
S:bU= *_i32(a,uint32(c)+16)
O=0
P=bU+8
T:bV=int32(*_u8(a,uint32(P)))
if bV!=0{S=O
goto m
}
a1=O+1
if A!=a1{O=a1
P=P+16
goto T
}
goto s
E:if A!=0{goto S
}
*_i32(a,uint32(N))=0
goto p
G:Fn11415(m,j)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
g= -1
goto b
H:b5= *_i32(a,uint32(b)+32)
Fn11415(m,b5)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
goto I
q:if uint32(e)<=uint32(k){goto c
}
a8=e-1
if a5!=0{goto U
}
if k==a8{u=e
goto d
}
cd= *_i32(a,uint32(c)+16)
Z=cd+k<<5+40
aa=k+1
V:cf=int32(*_u8(a,uint32(Z)))
if cf==0{goto W
}
u=aa
d: *_i32(a,uint32(a4))=u
goto c
J:if uint32(e)<=uint32(t){goto c
}
b8= *_i32(a,uint32(c)+16)
T=t
U=b8+t<<4+8
X:b9=int32(*_u8(a,uint32(U)))
if b9!=0{k=T
goto q
}
a6=T+1
if e!=a6{T=a6
U=U+16
goto X
}
goto c
Y:X=cc+k<<4+24
Y=k+1
Z:ce=int32(*_u8(a,uint32(X)))
if ce==0{goto aa
}
u=Y
goto d
U:if k==a8{u=e
goto d
}
cc= *_i32(a,uint32(c)+16)
goto Y
aa:a9=Y+1
if a9!=e{X=X+16
Y=a9
goto Z
}
u=e
goto d
W:ba=aa+1
if ba!=e{Z=Z+32
aa=ba
goto V
}
u=e
goto d
t:Fn13313(m,c)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn11415(m,c)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
goto k
l:cl=base.B2i32(uint32(n)<=uint32(v))
if uint32(n)<=uint32(v){goto ab
}
af=2
ac:if bd!=0{B=af
goto g
}
if uint32(n)<=uint32(v){B=af
goto g
}
cm= *_i32(a,uint32(c)+16)
cn= *_i32(a,uint32(cm+v<<5)+24)
if cn!=0{goto ad
}
bh=2
ae:B=bh
goto g
L:if uint32(n)<=uint32(o){v=o
goto l
}
ch= *_i32(a,uint32(c)+16)
ab=o
ac=ch+o<<5+8
af:ci=int32(*_u8(a,uint32(ac)))
if ci!=0{v=ab
goto l
}
be=ab+1
if n!=be{ab=be
ac=ac+32
goto af
}
bi=3
goto N
ab:af=3
goto ac
ad:bh=1
goto ae
O:ag=bb
ah=L-1
ag:co=Fn6699(m,s,c,b+4,b+8)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
if co<0{goto ah
}
cr=int32(*_u16(a,uint32(b)+44))
if cr==ag&65535{goto u
}
cs=Fn6700(m,l0,l1,s,base.I32_extend16_s(ag),b+60,l4,base.B2i32(ah==0),l5)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if 0<=cs{goto u
}
Fn6963(m,b+60)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
if r!=0{goto k
}
goto t
ai:bz=bj
goto P
ah:Fn6963(m,b+60)
a=m.M
cq=m.ExcPending
if cq!=0{goto a
}
if r!=0{goto k
}
goto t
u:cv= *_i32(a,uint32(b)+32)
cw= *_i32(a,uint32(b)+36)
Fn6964(m,b+60,cv,cw)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy= *_i32(a,uint32(b)+40)
if cy!=0{goto aj
}
ak:bj=int32(*_u16(a,uint32(b)+44))
bk=4
bl=b+bk
f= *_i32(a,uint32(c)+20)
w= *_i32(a,uint32(bl))
cB= *_i32(a,uint32(c)+8)
bm=cB&bk
if bm!=0{goto al
}
if uint32(f)<=uint32(w){goto e
}
cE= *_i32(a,uint32(c)+16)
ak=w
al=cE+w<<5+8
am:cF=int32(*_u8(a,uint32(al)))
if cF!=0{l=ak
goto v
}
bo=ak+1
if f!=bo{ak=bo
al=al+32
goto am
}
e:bs=4
p= *_i32(a,uint32(c)+20)
q= *_i32(a,uint32(b+bs))
cK= *_i32(a,uint32(c)+8)
bt=cK&bs
if bt==0{goto an
}
bv=3
if uint32(p)<=uint32(q){C=bv
goto h
}
cN= *_i32(a,uint32(c)+16)
as=q
at=cN+q<<4+8
ao:cO=int32(*_u8(a,uint32(at)))
if cO!=0{y=as
goto n
}
bw=as+1
if p!=bw{as=bw
at=at+16
goto ao
}
C=bv
h:by=C
ap:if by!=3{ag=bj
ah=ah-1
goto ag
}
goto ai
aj:cz= *_i32(a,uint32(b)+32)
Fn11415(m,cz)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
goto ak
v:if uint32(f)<=uint32(l){goto e
}
bp=f-1
if bm!=0{goto aq
}
if l==bp{x=f
goto f
}
cH= *_i32(a,uint32(c)+16)
ao=cH+l<<5+40
ap=l+1
ar:cJ=int32(*_u8(a,uint32(ao)))
if cJ==0{goto as
}
x=ap
f: *_i32(a,uint32(bl))=x
goto e
al:if uint32(f)<=uint32(w){goto e
}
cC= *_i32(a,uint32(c)+16)
ai=w
aj=cC+w<<4+8
at:cD=int32(*_u8(a,uint32(aj)))
if cD!=0{l=ai
goto v
}
bn=ai+1
if f!=bn{ai=bn
aj=aj+16
goto at
}
goto e
au:am=cG+l<<4+24
an=l+1
av:cI=int32(*_u8(a,uint32(am)))
if cI==0{goto aw
}
x=an
goto f
aq:if l==bp{x=f
goto f
}
cG= *_i32(a,uint32(c)+16)
goto au
aw:bq=an+1
if bq!=f{am=am+16
an=bq
goto av
}
x=f
goto f
as:br=ap+1
if br!=f{ao=ao+32
ap=br
goto ar
}
x=f
goto f
n:cP=base.B2i32(uint32(p)<=uint32(y))
if uint32(p)<=uint32(y){goto ax
}
au=2
ay:if bt!=0{C=au
goto h
}
if uint32(p)<=uint32(y){C=au
goto h
}
cQ= *_i32(a,uint32(c)+16)
cR= *_i32(a,uint32(cQ+y<<5)+24)
if cR!=0{goto az
}
bx=2
aA:C=bx
goto h
an:if uint32(p)<=uint32(q){y=q
goto n
}
cL= *_i32(a,uint32(c)+16)
aq=q
ar=cL+q<<5+8
aB:cM=int32(*_u8(a,uint32(ar)))
if cM!=0{y=aq
goto n
}
bu=aq+1
if p!=bu{aq=bu
ar=ar+32
goto aB
}
by=3
goto ap
ax:au=3
goto ay
az:bx=1
goto aA
r:Fn6963(m,b+60)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if r==0{goto aC
}
aD:D=0
c2= *_i32(a,uint32(s))
c3=int32(*_u16(a,uint32(c2)+148))
if c3!=1{g=D
goto b
}
z= *_i32(a,uint32(l0)+16)
c4=int32(*_u8(a,uint32(l0)+24))
if c4!=10{goto aE
}
av= *_i32(a,uint32(z)+8)
c7= *_i32(a,uint32(z)+12)
bC= *_i32(a,uint32(z)+16)
*_i32(a,uint32(l1)+8)=bC
*_i32(a,uint32(l1)+4)=c7
*_i32(a,uint32(l1))=av
if bC&65280==0{g=D
goto b
}
c8= *_i32(a,uint32(av))
*_i32(a,uint32(av))=c8+1
g=D
goto b
aC:Fn13313(m,c)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn11415(m,c)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto aD
aE:c5= *_i32(a,uint32(l0)+20)
bB= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=bB
*_i32(a,uint32(l1)+4)=c5
*_i32(a,uint32(l1))=z
if bB&65280==0{g=D
goto b
}
c6= *_i32(a,uint32(z))
*_i32(a,uint32(z))=c6+1
g=D
goto b
}
func Fn7254(m*base.Module,l0 int32,l1 int32){a:=m.M
var ax,ay,az,n,I,aA,J,aB,K,g,aC,L,N,O,P,aD int32
var Q,c,R,aE,aF,S,aG,T,h,w,f,aH,U,aI,x,y int32
var V,W,X,o,Y,p,Z,aa,aJ,q,ab,aK,ac,i,aL,ad int32
var ae,af,aM,z,ag,aN,r,aO,j,aP,e,aQ,ah,A,aR,ai int32
var B,aj,s,t,ak,aS,aT,al,C,am,D,u,aU,k,aV,aW int32
var aX,aY,an,aZ,a0,a1,a2,ao,a3,a4,a5,b,a6,ap,aq,ar int32
var a7,E,as,a8,a9,l,at,ba,bb,F,G,bc,au,bd,d,be int32
var bf,bg,bh,av,bi,v,bj,bk,bl,bm int32
var bn,aw,bo,bp,H,bq,br,bs int64
_,_,_,_=aX,a0,bl,bo
ax=m.G0
ay=m.G4
if ax-ay<65536{goto l
}
az=m.G0
n=az-16
m.G0=n
I=1
aA= *_i32(a,uint32(l0)+28)
if aA!=I{goto m
}
g=l0+48
aC=int32(*_u8(a,uint32(l0)+56))
if aC==8{goto n
}
L=1
N=9
O=g
P=18
o:Fn11503(m,N,L,0,P,O)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
b:m.G0=n+16
return
l:base.Wasm_trap_unreachable()
for{}
n:Q= *_i32(a,uint32(l0)+16)
c= *_i32(a,uint32(Q-16))
if c==0{goto p
}
T= *_i32(a,uint32(g))
h= *_i32(a,uint32(T)+16)
w=Q-12
f= *_i32(a,uint32(w))
if h!=f{goto q
}
q=h
ab=T
r:aK= *_i32(a,uint32(c)+8)
if aK!=q{goto d
}
ac= *_i32(a,uint32(c)+12)
if ac<16{goto d
}
i=ac+ab
aL=int32(*_u8(a,uint32(i)+8))
if aL==0{goto d
}
ad= *_i32(a,uint32(i)+8)
if ad&65280==0{r=i
goto h
}
if ad&255==10{goto s
}
z=i
t:ag= *_i32(a,uint32(z))
aN= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=aN+1
r=z
h:bn= *_i64(a,uint32(r))
aO= *_i32(a,uint32(r)+8)
*_i32(a,uint32(l1)+8)=aO
*_i64(a,uint32(l1))=bn
goto b
m:J=1
Fn11502(m,J,J)
a=m.M
aB=m.ExcPending
if aB==0{K=0
L=K
N=I
O=0
P=K
goto o
}
a:return
p:R= *(*int32)(unsafe.Add(a,_consts[1]))
if R!=0{goto u
}
v:S=0
Fn13876(m,S,8521472,S)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
u:aE= *_i32(a,uint32(R)+16)
aF= *(*int32)(unsafe.Add(a,_consts[77]))
if aE==aF{goto b
}
goto v
w:bk= *(*int32)(unsafe.Add(a,_consts[77]))
bl=Fn11970(m,bk,8749854,0)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
q:aH=int32(*_u8(a,uint32(f)+16))
if aH&1!=0{goto x
}
X=h
y:o= *_i32(a,uint32(X)+8)
Y=base.B2i32(o==f)
if o==f{p=Y
goto e
}
if o!=0{X=o
goto y
}
p=Y
e:Z=p
z:if Z==0{goto w
}
aa= *_i32(a,uint32(g))
aJ= *_i32(a,uint32(aa)+16)
q=aJ
ab=aa
goto r
x:U= *_i32(a,uint32(h)+312)
if U==0{goto A
}
aI= *_i32(a,uint32(h)+328)
x=aI
y=U-1
B:V= *_i32(a,uint32(x))
W=base.B2i32(V==f)
if V==f{p=W
goto e
}
if y!=0{x=x+4
y=y-1
goto B
}
p=W
goto e
A:Z=0
goto z
d:j= *_i32(a,uint32(c))
aP= *_i32(a,uint32(w))
if q!=aP{goto C
}
if j==0{goto f
}
k=j
i:aV=int32(*_u8(a,uint32(k)+4))
if aV&16!=0{goto D
}
an= *_i32(a,uint32(k)+36)
if an==0{goto f
}
aZ= *_i32(a,uint32(an))
if aZ!=0{goto E
}
f:a0=28089396
a1= *(*int32)(unsafe.Add(a,_consts[78]))
a2= *_i32(a,uint32(w))
*(*int32)(unsafe.Add(a,_consts[78]))=a2
ao= *_i32(a,uint32(g))
a3= *_i32(a,uint32(c)+4)
a4= *_i32(a,uint32(ao)+20)
a5= *_i32(a,uint32(a4)+20)
b=m.T0[a5].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,ao,a3,0,c+8,n)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[78]))=a1
if b!=n{goto F
}
a9=int32(*_u8(a,uint32(b)+8))
if a9!=10{d=b
goto c
}
l= *_i32(a,uint32(b))
at= *_i32(a,uint32(l))
if at==1{goto G
}
*_i32(a,uint32(l))=at-1
F= *_i32(a,uint32(b))
G= *_i32(a,uint32(F)+8)
bc= *_i32(a,uint32(F)+12)
au= *_i32(a,uint32(F)+16)
*_i32(a,uint32(b)+8)=au
*_i32(a,uint32(b)+4)=bc
*_i32(a,uint32(b))=G
if au&65280==0{d=b
goto c
}
bd= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bd+1
d=b
c:bs= *_i64(a,uint32(d))
be= *_i32(a,uint32(d)+8)
*_i32(a,uint32(l1)+8)=be
*_i64(a,uint32(l1))=bs
goto b
s:ae= *_i32(a,uint32(i))
af=ae+8
aM=int32(*_u8(a,uint32(ae)+17))
if aM==0{r=af
goto h
}
z=af
goto t
E:bf= *_i32(a,uint32(c)+4)
bg=Fn13574(m,k,0,bf)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
av= *_i32(a,uint32(g))
bi= *_i32(a,uint32(av)+16)
v=0
Fn12023(m,bg,av,bi,l1,v,v,v,v)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
C:e= *_i32(a,uint32(c)+4)
if j!=0{goto H
}
I:ah=q+104
aw= *_i64(a,uint32(e)+8)
if aw==0{goto J
}
H=aw
K:A= *_i32(a,uint32(ah)+16)
aR= *_i32(a,uint32(ah)+12)
ai= *_i32(a,uint32(A+(aR|base.I32_wrap_i64(H))<<2))
if ai== -1{goto L
}
B=ai+A
aj= *_i32(a,uint32(B)+24)
if aj==e{D=B
goto j
}
s=B
t=aj
M:bq= *_i64(a,uint32(s)+16)
if bq!=H{goto g
}
if t==0{goto g
}
ak= *_i32(a,uint32(t)+16)
aS= *_i32(a,uint32(e)+16)
if ak!=aS{goto g
}
aT=Fn37983(m,t+20,e+20,ak)
a=m.M
if aT==0{D=s
goto j
}
g:al= *_i32(a,uint32(s)+12)
if al== -1{goto N
}
C=al+A
am= *_i32(a,uint32(C)+24)
if am!=e{s=C
t=am
goto M
}
D=C
j:u=D
k:if u==0{goto f
}
aU= *_i32(a,uint32(u))
k=aU
goto i
H:aQ=int32(*_u8(a,uint32(j)+4))
if aQ&4!=0{k=j
goto i
}
goto I
J:bo=Fn13772(m,e)
a=m.M
bp= *_i64(a,uint32(e)+8)
H=bp
goto K
L:u=0
goto k
N:u=0
goto k
D:aW= *(*int32)(unsafe.Add(a,_consts[77]))
aX=Fn11970(m,aW,8594186,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
goto b
F:ap= *_i32(a,uint32(b)+8)
if ap&65280==0{d=b
goto c
}
if ap&255==10{goto O
}
E=b
P:as= *_i32(a,uint32(E))
a8= *_i32(a,uint32(as))
*_i32(a,uint32(as))=a8+1
d=E
goto c
O:aq= *_i32(a,uint32(b))
ar=aq+8
a7=int32(*_u8(a,uint32(aq)+17))
if a7==0{d=ar
goto c
}
E=ar
goto P
G:br= *_i64(a,uint32(l)+8)
ba= *_i32(a,uint32(l)+16)
*_i32(a,uint32(b)+8)=ba
*_i64(a,uint32(b))=br
Fn11458(m,l)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
d=b
goto c
}
func Fn8412(m*base.Module,l0 int32){a:=m.M
var A,B,C,b,D,i,E,F,G,H,o,I,J,f,K,j int32
var L,p,N,k,q,O,r,P,Q,R,s,S,t,T,U,V int32
var u,W,X,Y,Z,aa,g,ab,ac,ad,ae,af,ag,ah,ai,aj int32
var ak,al,am,an,ao,h,ap,aq,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,v,aC,aD,aE,aF,l,aG,aH,d,aI,aJ,aK,aL int32
var w,aM,e,aN,aO,aP,aQ,c,n,x,aR,aS,aT,aU int32
var aV,y,aW,aX,z,aY,aZ int64
_,_,_=W,ab,ap
A=m.G0
B=m.G4
if A-B<65536{goto i
}
C=m.G0
b=C-48
m.G0=b
Fn8376(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
i= *_i32(a,uint32(l0)+24)
if i==0{goto d
}
E= *_i32(a,uint32(i)+64)
F= *_i32(a,uint32(E)+4)
G=m.T0[F].(func(*base.Module,int32)int32)(m,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{goto d
}
o= *_i32(a,uint32(l0)+24)
I= *_i32(a,uint32(o)+64)
J= *_i32(a,uint32(I)+8)
f=m.T0[J].(func(*base.Module,int32)int32)(m,o)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if f==0{goto f
}
j= *_i32(a,uint32(f))
L= *_i32(a,uint32(f)+4)
p= *_i32(a,uint32(f)+8)
*_i32(a,uint32(l0)+40)=p
*_i32(a,uint32(l0)+36)=L
*_i32(a,uint32(l0)+32)=j
if p&65280==0{goto f
}
N= *_i32(a,uint32(j))
*_i32(a,uint32(j))=N+1
f:k=l0+48
q= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(q)+64)
r= *_i32(a,uint32(O)+12)
if r!=0{goto j
}
aV= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+48)=aV
s=4
k: *_i32(a,uint32(l0)+56)=s
S= *(*int32)(unsafe.Add(a,_consts[1]))
if S!=0{goto d
}
l:y= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=y|65536
if y&256!=0{goto m
}
n:Y= *_i32(a,uint32(l0)+72)
if Y!=3{goto e
}
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(l0)+16)
g=0
ab=Fn13433(m,Z,aa,g,8761134,11,b+32,g,g,g)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[1]))
if ad!=0{goto o
}
ak=Fn13668(m,b+32)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn13803(m,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if ak==0{goto e
}
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(l0)+16)
h=0
ap=Fn13433(m,an,ao,h,8761118,11,b,h,h,h)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar= *(*int32)(unsafe.Add(a,_consts[1]))
if ar!=0{goto p
}
*_i32(a,uint32(b)+24)=4
aW=int64(*_u16(a,uint32(l0)+80))
*_i64(a,uint32(b)+16)=aW
ay= *(*int32)(unsafe.Add(a,_consts[79]))
az=Fn11548(m,l0+96,ay,2,b,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn13803(m,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if az!= -1{goto e
}
v=0
aX= *_i64(a,uint32(l0)+80)
if aX&16==0{l=v
goto g
}
aC= *(*int32)(unsafe.Add(a,_consts[1]))
aD= *_i32(a,uint32(aC)+16)
if aD==28091176{l=v
goto g
}
aE= *(*int32)(unsafe.Add(a,_consts[1]))
aF= *_i32(a,uint32(aE)+16)
l=base.B2i32(aF==28091552)^1
g:if l==0{goto b
}
h:Fn11968(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e:z= *_i64(a,uint32(l0)+80)
if z&9!=0{goto q
}
r:n= *_i32(a,uint32(l0)+24)
if n==0{goto s
}
aS= *_i32(a,uint32(n)+64)
aT= *_i32(a,uint32(aS)+16)
m.T0[aT].(func(*base.Module,int32))(m,n)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aY= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+64)=aY+1
b:m.G0=b+48
return
i:base.Wasm_trap_unreachable()
for{}
a:return
d:aZ= *_i64(a,uint32(l0)+80)
*_i64(a,uint32(l0)+80)=aZ& -65537
goto b
j:m.T0[r].(func(*base.Module,int32,int32))(m,q,k)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[1]))
if Q==0{goto l
}
Fn13803(m,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=0
goto k
m:t=l0+32
T= *_i32(a,uint32(l0)+112)
U=int32(*_u8(a,uint32(l0)+40))
if U==10{goto t
}
u=t
u:W=Fn11573(m,T,k,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto n
t:V= *_i32(a,uint32(t))
u=V+8
goto u
o:Fn13803(m,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l0)+80))
if af&16==0{goto b
}
ag= *(*int32)(unsafe.Add(a,_consts[1]))
ah= *_i32(a,uint32(ag)+16)
if ah==28091176{goto b
}
ai= *(*int32)(unsafe.Add(a,_consts[1]))
aj= *_i32(a,uint32(ai)+16)
if base.B2i32(aj==28091552)==0{goto h
}
goto b
p:Fn13803(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at=int32(*_u8(a,uint32(l0)+80))
if at&16==0{goto b
}
au= *(*int32)(unsafe.Add(a,_consts[1]))
av= *_i32(a,uint32(au)+16)
if av==28091176{goto b
}
aw= *(*int32)(unsafe.Add(a,_consts[1]))
ax= *_i32(a,uint32(aw)+16)
if base.B2i32(ax==28091552)==0{goto h
}
goto b
q:if z&8!=0{goto v
}
w=l0+32
aM=int32(*_u8(a,uint32(l0)+40))
if aM==6{goto w
}
aP=Fn13655(m,w)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c=aP
c: *_i32(a,uint32(l0)+88)=c
goto r
v:aH=int32(*_u8(a,uint32(l0)+8))
if aH==6{goto x
}
aK=Fn13655(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=aK
goto c
x:d= *_i32(a,uint32(l0))
aI=int32(*_u8(a,uint32(d)+4))
if aI&64!=0{c=d
goto c
}
aJ= *_i32(a,uint32(d))
*_i32(a,uint32(d))=aJ+1
c=d
goto c
w:e= *_i32(a,uint32(w))
aN=int32(*_u8(a,uint32(e)+4))
if aN&64!=0{c=e
goto c
}
aO= *_i32(a,uint32(e))
*_i32(a,uint32(e))=aO+1
c=e
goto c
s:x=0
Fn13876(m,x,8991209,x)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
goto b
}
func Fn8666(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,P,b,l,Q,i,R,n,S,T,U,o,x,V,W,p int32
var y,z,X,Y,q,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,A int32
var h,r,B,aj,C,D,c,j,ak,al,d,E,F,am,an,G int32
var H,ao,ap,aq,ar,as,at,au,av,aw,ax,ay,az,I,aA,aB int32
var aC,aD,e,aE,g,s,aF,t,aG,J,aH,u,v,K int32
var f,L,aI,N,aJ,aK,w,O int64
_=ar
k=0
f=0
P=m.G0
b=P-128
m.G0=b
*_i64(a,uint32(b)+72)=f
*_i64(a,uint32(b)+64)=f
*_i64(a,uint32(b)+56)=f
*_i64(a,uint32(b)+48)=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
l= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+96)=k
if uint32(l-4)<=4294967292{goto j
}
n=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S!=7{goto k
}
if l==1{goto d
}
U=int32(*_u8(a,uint32(l0)+72))
if U==1{goto l
}
x=l0- -64
V=Fn11608(m,x,b+24,b+4,b+96)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto e
}
p= *_i32(a,uint32(b)+96)
if p!=0{goto m
}
y=9
n:if p!=0{goto o
}
z=13
p:Fn11503(m,y,2,p,z,x)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+128
return
j:Fn11502(m,1,3)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
R=m.ExcPending
if R==0{goto b
}
a:return
k:Fn11503(m,9,1,0,6,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:if 3<=uint64(N){goto q
}
af= *_i32(a,uint32(n))
ag= *_i32(a,uint32(af)+24)
if ag==0{goto r
}
ah=Fn13254(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ah
A= *_i32(a,uint32(b)+24)
if A==0{h=k
goto g
}
aJ= *_i64(a,uint32(b)+72)
*_i32(a,uint32(b)+48)=b+80
if aJ==1{goto s
}
*_i32(a,uint32(b)+60)=1
h=b+96
g:r= *_i32(a,uint32(n))
B= *_i32(a,uint32(r)+20)
if B==0{goto b
}
aj= *_i32(a,uint32(r)+16)
C=0
D=B
c=aj
j=k
t:ak=int32(*_u8(a,uint32(r)+8))
if ak&4!=0{goto u
}
al= *_i32(a,uint32(c)+24)
aK= *_i64(a,uint32(c)+16)
d=al
w=aK
E=j
F=c+32
v:am=int32(*_u8(a,uint32(c)+8))
if am==0{goto c
}
if A!=0{goto w
}
ay=Fn13668(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto c
}
h:I= *_i32(a,uint32(l1))
if d!=0{goto x
}
aC=Fn13300(m,I,w,c)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=aC
y:aE=int32(*_u8(a,uint32(e)+9))
if aE==0{goto c
}
g= *_i32(a,uint32(e))
s= *_i32(a,uint32(g))
aF=int32(*_u8(a,uint32(e)+8))
if aF!=10{goto z
}
if s!=1{goto A
}
t= *_i32(a,uint32(g)+8)
aG= *_i32(a,uint32(g)+12)
J= *_i32(a,uint32(g)+16)
*_i32(a,uint32(e)+8)=J
*_i32(a,uint32(e)+4)=aG
*_i32(a,uint32(e))=t
if J&65280==0{goto c
}
aH= *_i32(a,uint32(t))
u=aH
v=t
i: *_i32(a,uint32(v))=u+1
c:K=D-1
if K!=0{C=d
D=K
c=F
j=E
goto t
}
goto b
d:aI= *_i64(a,uint32(b)+72)
N=aI
goto f
e:Fn11603(m,b+4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if l!=3{goto d
}
q=l0+80
Z=int32(*_u8(a,uint32(l0)+88))
if Z==4{goto B
}
aa=Fn11526(m,q,b+72,3)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto d
}
ac= *_i32(a,uint32(b)+96)
Fn11503(m,9,3,ac,0,q)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
l:o=0
*_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+96)=o
goto e
m:y=11
goto n
o:z=0
goto p
B:L= *_i64(a,uint32(q))
*_i64(a,uint32(b)+72)=L
N=L
goto f
q:Fn11511(m,3,9273071,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
r: *_i32(a,uint32(l1)+8)=7
*_i32(a,uint32(l1))=23707240
goto b
s: *_i32(a,uint32(b)+60)=2
h=b+112
goto g
u:d=C
w=base.I64_extend_i32_u(j)
E=j+1
F=c+16
goto v
w:O= *_i64(a,uint32(b)+72)
if O!=0{goto C
}
D:ao= *_i32(a,uint32(c))
ap= *_i32(a,uint32(c)+4)
aq= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+104)=aq
*_i32(a,uint32(b)+100)=ap
*_i32(a,uint32(b)+96)=ao
E: *_i32(a,uint32(b)+52)=b+96
ar=Fn12021(m,b+24,b+4)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[1]))
if at!=0{goto b
}
au=int32(*_u8(a,uint32(b)+88))
switch au-2{case 0:goto c
case 1:goto h
default:}
av=Fn13668(m,b+80)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn13803(m,b+80)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if av!=0{goto h
}
goto c
C:if d==0{goto F
}
*_i32(a,uint32(h))=d
an=int32(*_u8(a,uint32(d)+4))
if an&64!=0{goto G
}
G=262
H:H=G
I: *_i32(a,uint32(h)+8)=H
if O==2{goto E
}
goto D
F: *_i64(a,uint32(h))=w
H=4
goto I
G:G=6
goto H
x:aA=Fn13285(m,I,d,c)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e=aA
goto y
z:u=s
v=g
goto i
A:u=s
v=g
goto i
}
func Fn8791(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b8,av,f,aw,ax,b9,h,ca,ay,az,cb,aA,cc,i,aB int32
var cd,aC,k,l,ce,cf,aD,aE,cg,n,o,p,aF,aG,aH,aI int32
var ch,b,ci,aJ,aK,aL,aM,q,r,aN,cj,aO,ck,aP,s,aQ int32
var t,cl,u,aR,aS,aT,v,w,aU,cm,aV,cn,aW,x,aX,y int32
var aY,aZ,a0,z,A,a1,co,a2,cp,a3,B,a4,C,cq,j,a5 int32
var a6,D,E,a7,cr,a8,cs,a9,F,ba,G,bb,d,bc,H,I int32
var bd,ct,be,cu,bf,J,bg,K,bh,bi,L,N,bj,cv,bk,cw int32
var bl,O,bm,P,bn,bo,Q,R,bp,cx,bq,cy,br,S,bs,T int32
var bt,bu,U,V,bv,cz,bw,cA,bx,W,by,X,cB,e,bz,bA int32
var bB,Y,Z,bC,cC,bD,cD,bE,aa,bF,ab,cE,ac,bG,bH,ad int32
var ae,bI,cF,bJ,cG,bK,af,bL,ag,cH,ah,bM,bN,ai,aj,bO int32
var cI,bP,cJ,bQ,ak,bR,al,cK,am,bS,bT,an,ao,bU,cL,bV int32
var cM,bW,ap,bX,aq,cN,bY,bZ,b0,ar,as,b1,cO,b2,cP,b3 int32
var at,b4,au,c,cQ,b5,b6,b7,cR int32
g=0
b8=m.G0
av=65536
f=b8-av
m.G0=f
base.MemoryFill(m,f,g,av)
aw= *_i32(a,uint32(l0)+28)
if uint32(aw-3)<=4294967293{goto x
}
h=l0+48
ca=int32(*_u8(a,uint32(l0)+56))
if ca!=6{goto y
}
aA= *_i32(a,uint32(h))
if aA!=0{i=aA
goto e
}
cc= *_i32(a,16)
aC=0
k=cc
z:if aw==1{goto A
}
l=l0- -64
ce=int32(*_u8(a,uint32(l0)+72))
if ce==6{goto B
}
aD=2
aE=Fn11520(m,l,aD)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
if aE!=0{b=aE
goto f
}
n=l
o=aD
p=4
g:aF=9
aG=n
aH=p
aI=o
C:Fn11503(m,aF,aI,0,aH,aG)
a=m.M
ch=m.ExcPending
if ch!=0{goto b
}
d:m.G0=f+65536
return
h:Fn11511(m,2,8922246,0)
a=m.M
cR=m.ExcPending
if cR!=0{goto b
}
goto d
a:cQ=Fn14112(m,aC+20,c,f)
a=m.M
if cQ<0{goto D
}
b5=int32(*_u16(a,uint32(f)+6))
b6=8
if(b5<<(uint(b6)%32)|int32(uint32(b5)>>(uint(b6)%32)))&65535!=0{goto E
}
b7=2
F: *_i32(a,uint32(l1)+8)=b7
goto d
G:if b==0{c=15
goto a
}
aJ=1
aK= *_i32(a,uint32(b)+16)
if aK==aJ{goto H
}
u=aK
I:aR=2
if u!=aR{j=u
goto i
}
aS=b+20
aT=9212304
if aS==aT{goto J
}
v=aS
w=aT
aU=2
K:cm=int32(*_u8(a,uint32(v)))
aV=int32(*_u8(a,uint32(cm)+uint32(_consts[80])))
cn=int32(*_u8(a,uint32(w)))
aW=int32(*_u8(a,uint32(cn)+uint32(_consts[80])))
if aV==aW{goto L
}
y=aV-aW
j:if y==0{c=aR
goto a
}
aY= *_i32(a,uint32(b)+16)
if aY!=2{j=aY
goto i
}
aZ=b+20
a0=9174106
if aZ==a0{goto M
}
z=aZ
A=a0
a1=2
N:co=int32(*_u8(a,uint32(z)))
a2=int32(*_u8(a,uint32(co)+uint32(_consts[80])))
cp=int32(*_u8(a,uint32(A)))
a3=int32(*_u8(a,uint32(cp)+uint32(_consts[80])))
if a2==a3{goto O
}
C=a2-a3
k:if C==0{c=15
goto a
}
cq= *_i32(a,uint32(b)+16)
j=cq
i:if j!=3{e=j
goto c
}
a5=b+20
a6=9223924
if a5==a6{goto P
}
D=a5
E=a6
a7=3
Q:cr=int32(*_u8(a,uint32(D)))
a8=int32(*_u8(a,uint32(cr)+uint32(_consts[80])))
cs=int32(*_u8(a,uint32(E)))
a9=int32(*_u8(a,uint32(cs)+uint32(_consts[80])))
if a8==a9{goto R
}
G=a8-a9
l:if G==0{goto S
}
bb= *_i32(a,uint32(b)+16)
if bb!=3{e=bb
goto c
}
d=b+20
bc=9168895
if d==bc{goto T
}
H=d
I=bc
bd=3
U:ct=int32(*_u8(a,uint32(H)))
be=int32(*_u8(a,uint32(ct)+uint32(_consts[80])))
cu=int32(*_u8(a,uint32(I)))
bf=int32(*_u8(a,uint32(cu)+uint32(_consts[80])))
if be==bf{goto V
}
K=be-bf
m:if K==0{goto W
}
bh= *_i32(a,uint32(b)+16)
if bh!=3{e=bh
goto c
}
bi=9328998
if d==bi{goto X
}
L=d
N=bi
bj=3
Y:cv=int32(*_u8(a,uint32(L)))
bk=int32(*_u8(a,uint32(cv)+uint32(_consts[80])))
cw=int32(*_u8(a,uint32(N)))
bl=int32(*_u8(a,uint32(cw)+uint32(_consts[80])))
if bk==bl{goto Z
}
P=bk-bl
n:if P==0{goto aa
}
bn= *_i32(a,uint32(b)+16)
if bn!=3{e=bn
goto c
}
bo=9332352
if d==bo{goto ab
}
Q=d
R=bo
bp=3
ac:cx=int32(*_u8(a,uint32(Q)))
bq=int32(*_u8(a,uint32(cx)+uint32(_consts[80])))
cy=int32(*_u8(a,uint32(R)))
br=int32(*_u8(a,uint32(cy)+uint32(_consts[80])))
if bq==br{goto ad
}
T=bq-br
o:if T==0{goto ae
}
bt= *_i32(a,uint32(b)+16)
if bt!=3{e=bt
goto c
}
bu=9180208
if d==bu{goto af
}
U=d
V=bu
bv=3
ag:cz=int32(*_u8(a,uint32(U)))
bw=int32(*_u8(a,uint32(cz)+uint32(_consts[80])))
cA=int32(*_u8(a,uint32(V)))
bx=int32(*_u8(a,uint32(cA)+uint32(_consts[80])))
if bw==bx{goto ah
}
X=bw-bx
p:if X==0{goto ai
}
cB= *_i32(a,uint32(b)+16)
e=cB
c:bz=5
if e==bz{goto aj
}
ac=e
ak:if ac==4{goto al
}
ah=ac
am:if ah==3{goto an
}
am=ah
ao:if am==5{goto ap
}
bY=am
aq:if bY!=2{goto h
}
bZ=b+20
b0=9374901
if bZ==b0{goto ar
}
ar=bZ
as=b0
b1=2
as:cO=int32(*_u8(a,uint32(ar)))
b2=int32(*_u8(a,uint32(cO)+uint32(_consts[80])))
cP=int32(*_u8(a,uint32(as)))
b3=int32(*_u8(a,uint32(cP)+uint32(_consts[80])))
if b2==b3{goto at
}
au=b2-b3
q:if au!=0{goto h
}
c=38
goto a
r:Fn11516(m,1)
a=m.M
ci=m.ExcPending
if ci!=0{goto b
}
goto d
f:if k!=0{goto G
}
goto r
A:if k==0{goto r
}
c=15
goto a
x:ax=1
Fn11502(m,ax,2)
a=m.M
b9=m.ExcPending
if b9==0{aF=ax
aG=g
aH=g
aI=g
goto C
}
b:return
e:aB= *_i32(a,uint32(i)+16)
cd=Fn37997(m,i+20)
a=m.M
if aB==cd{aC=i
k=aB
goto z
}
n=h
o=1
p=16
goto g
y:ay=1
az=Fn11520(m,h,ay)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
if az!=0{i=az
goto e
}
n=h
o=ay
p=16
goto g
B:cf= *_i32(a,uint32(l))
b=cf
goto f
H:aL=b+20
aM=9332724
if aL==aM{goto au
}
q=aL
r=aM
aN=1
av:cj=int32(*_u8(a,uint32(q)))
aO=int32(*_u8(a,uint32(cj)+uint32(_consts[80])))
ck=int32(*_u8(a,uint32(r)))
aP=int32(*_u8(a,uint32(ck)+uint32(_consts[80])))
if aO==aP{goto aw
}
t=aO-aP
s:if t==0{c=aJ
goto a
}
cl= *_i32(a,uint32(b)+16)
u=cl
goto I
au:t=0
goto s
ax:t=0
goto s
aw:s=1
aQ=aN-s
if aQ!=0{q=q+s
r=r+s
aN=aQ
goto av
}
goto ax
J:y=0
goto j
ay:y=0
goto j
L:x=1
aX=aU-x
if aX!=0{v=v+x
w=w+x
aU=aX
goto K
}
goto ay
M:C=0
goto k
az:C=0
goto k
O:B=1
a4=a1-B
if a4!=0{z=z+B
A=A+B
a1=a4
goto N
}
goto az
P:G=0
goto l
aA:G=0
goto l
R:F=1
ba=a7-F
if ba!=0{D=D+F
E=E+F
a7=ba
goto Q
}
goto aA
S:c=12
goto a
T:K=0
goto m
aB:K=0
goto m
V:J=1
bg=bd-J
if bg!=0{H=H+J
I=I+J
bd=bg
goto U
}
goto aB
W:c=255
goto a
X:P=0
goto n
aC:P=0
goto n
Z:O=1
bm=bj-O
if bm!=0{L=L+O
N=N+O
bj=bm
goto Y
}
goto aC
aa:c=6
goto a
ab:T=0
goto o
aD:T=0
goto o
ad:S=1
bs=bp-S
if bs!=0{Q=Q+S
R=R+S
bp=bs
goto ac
}
goto aD
ae:c=257
goto a
af:X=0
goto p
aE:X=0
goto p
ah:W=1
by=bv-W
if by!=0{U=U+W
V=V+W
bv=by
goto ag
}
goto aE
ai:c=16
goto a
aj:bA=b+20
bB=9301521
if bA==bB{goto aF
}
Y=bA
Z=bB
bC=5
aG:cC=int32(*_u8(a,uint32(Y)))
bD=int32(*_u8(a,uint32(cC)+uint32(_consts[80])))
cD=int32(*_u8(a,uint32(Z)))
bE=int32(*_u8(a,uint32(cD)+uint32(_consts[80])))
if bD==bE{goto aH
}
ab=bD-bE
t:if ab==0{c=bz
goto a
}
cE= *_i32(a,uint32(b)+16)
ac=cE
goto ak
aF:ab=0
goto t
aI:ab=0
goto t
aH:aa=1
bF=bC-aa
if bF!=0{Y=Y+aa
Z=Z+aa
bC=bF
goto aG
}
goto aI
al:bG=b+20
bH=9332367
if bG==bH{goto aJ
}
ad=bG
ae=bH
bI=4
aK:cF=int32(*_u8(a,uint32(ad)))
bJ=int32(*_u8(a,uint32(cF)+uint32(_consts[80])))
cG=int32(*_u8(a,uint32(ae)))
bK=int32(*_u8(a,uint32(cG)+uint32(_consts[80])))
if bJ==bK{goto aL
}
ag=bJ-bK
u:if ag==0{goto aM
}
cH= *_i32(a,uint32(b)+16)
ah=cH
goto am
aJ:ag=0
goto u
aN:ag=0
goto u
aL:af=1
bL=bI-af
if bL!=0{ad=ad+af
ae=ae+af
bI=bL
goto aK
}
goto aN
aM:c=28
goto a
an:bM=b+20
bN=9178468
if bM==bN{goto aO
}
ai=bM
aj=bN
bO=3
aP:cI=int32(*_u8(a,uint32(ai)))
bP=int32(*_u8(a,uint32(cI)+uint32(_consts[80])))
cJ=int32(*_u8(a,uint32(aj)))
bQ=int32(*_u8(a,uint32(cJ)+uint32(_consts[80])))
if bP==bQ{goto aQ
}
al=bP-bQ
v:if al==0{goto aR
}
cK= *_i32(a,uint32(b)+16)
am=cK
goto ao
aO:al=0
goto v
aS:al=0
goto v
aQ:ak=1
bR=bO-ak
if bR!=0{ai=ai+ak
aj=aj+ak
bO=bR
goto aP
}
goto aS
aR:c=33
goto a
ap:bS=b+20
bT=9223922
if bS==bT{goto aT
}
an=bS
ao=bT
bU=5
aU:cL=int32(*_u8(a,uint32(an)))
bV=int32(*_u8(a,uint32(cL)+uint32(_consts[80])))
cM=int32(*_u8(a,uint32(ao)))
bW=int32(*_u8(a,uint32(cM)+uint32(_consts[80])))
if bV==bW{goto aV
}
aq=bV-bW
w:if aq==0{goto aW
}
cN= *_i32(a,uint32(b)+16)
bY=cN
goto aq
aT:aq=0
goto w
aX:aq=0
goto w
aV:ap=1
bX=bU-ap
if bX!=0{an=an+ap
ao=ao+ap
bU=bX
goto aU
}
goto aX
aW:c=35
goto a
ar:au=0
goto q
aY:au=0
goto q
at:at=1
b4=b1-at
if b4!=0{ar=ar+at
as=as+at
b1=b4
goto as
}
goto aY
D: *_i32(a,uint32(l1)+8)=2
goto d
E:b7=3
goto F
}
func Fn8862(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,au,av,e,b,u,D,aw,j,ax,E,F,ay,G,az,k int32
var H,aA,I,J,v,w,K,L,N,aB,aC,f,x,O,P,Q int32
var aD,aE,l,n,o,R,S,T,U,aF,g,d,V,W,aG,p int32
var c,X,q,aH,Y,y,h,z,i,A,aI,aJ,B,Z,aa,ab int32
var r,s,aK,aL,aM,aN,aO,aP,ac,aQ,aR,ad,ae,aS,af,ag int32
var aT,aU,aV,aW,aX,ah,aY,ai,aj,ak,al,am,aZ,a0,a1,a2 int32
var a3,a4,a5,a6,an,ao,ap,aq,ar,a7,a8,a9,ba,C,bb int32
var as,bc,bd,at,be,bf int64
_,_=aU,a3
t=0
au=m.G0
av=m.G4
if au-av<65536{goto k
}
e=m.G0
b=e+ -64
m.G0=b
as=0
*_i64(a,uint32(b)+56)=as
*_i64(a,uint32(b)+48)=as
u= *_i32(a,uint32(l0)+28)
if uint32(u-4)<=4294967292{goto l
}
j=l0+48
ax=int32(*_u8(a,uint32(l0)+56))
if ax!=6{goto m
}
G= *_i32(a,uint32(j))
if G!=0{k=G
goto f
}
az= *_i32(a,16)
I=0
J=az
n:v=1
if u==v{g=v
d=v
goto c
}
w=l0- -64
K=int32(*_u8(a,uint32(l0)+72))
if K!=4{goto o
}
bc= *_i64(a,uint32(w))
*_i64(a,uint32(b)+56)=bc
f=0
g:if u!=3{g=f
d=1
goto c
}
x=l0+80
O=int32(*_u8(a,uint32(l0)+88))
if O!=4{goto p
}
bd= *_i64(a,uint32(x))
*_i64(a,uint32(b)+48)=bd
g=f
d=0
c:if J==0{goto q
}
V=d&g
if V!=0{p=0
goto h
}
W=base.B2i32(g==0)
if W&d!=0{goto r
}
if W|d==0{goto s
}
be= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+40)=be
bf= *_i64(a,uint32(b)+48)
*_i64(a,uint32(b)+32)=bf
p=e+ -32
h:c=I+20
X=0
q=Fn11236(m,c,X,X)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if q==27830676{goto t
}
if q==0{goto i
}
u:aP= *_i32(a,uint32(q))
ac= *_i32(a,uint32(aP)+40)
if ac==0{goto i
}
aQ=m.T0[ac].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,q,c,1,p,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ!=0{goto v
}
ad=2
w: *_i32(a,uint32(l1)+8)=ad
b:m.G0=b- -64
return
k:base.Wasm_trap_unreachable()
for{}
x:g=f
d=0
goto c
j:Fn11503(m,R,T,0,U,S)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
l:D=1
Fn11502(m,D,3)
a=m.M
aw=m.ExcPending
if aw==0{R=D
S=t
T=t
U=t
goto j
}
a:return
d:R=9
S=l
T=n
U=o
goto j
f:H= *_i32(a,uint32(k)+16)
aA=Fn37997(m,k+20)
a=m.M
if H==aA{I=k
J=H
goto n
}
l=j
n=1
o=16
goto d
m:E=1
F=Fn11520(m,j,E)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if F!=0{k=F
goto f
}
l=j
n=E
o=16
goto d
y:N=2
aB=Fn11526(m,w,e+-8,N)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB==0{l=w
n=N
o=L
goto d
}
f=0
goto g
o:L=1
if K!=L{goto y
}
*_i64(a,uint32(b)+56)=0
f=1
goto g
z:Q=3
aD=Fn11526(m,x,e+-16,Q)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{goto x
}
l=x
n=Q
o=P
goto d
p:P=1
if O!=P{goto z
}
*_i64(a,uint32(b)+48)=0
g=f
d=1
goto c
q: *_i32(a,uint32(l1)+8)=2
goto b
r:at= *_i64(a,uint32(b)+56)
*_i64(a,uint32(b)+40)=at
*_i64(a,uint32(b)+32)=at
p=e+ -32
goto h
s:Fn11511(m,2,8668474,0)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
A:aW=Fn14106(m,c,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW!=0{goto B
}
C:a5=Fn14101(m,c,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
if a5== -1{goto D
}
C=0
Fn8856(m,C,C,C)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
i:if V==0{goto E
}
af=0
ag=Fn11241(m,c,9136225,8,af,af)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ag!=0{goto F
}
*_i32(a,uint32(l1)+8)=2
goto b
t:Y=int32(*(*uint8)(unsafe.Add(a,_consts[81])))
if Y!=0{goto G
}
ab=c
H:r=ab
s=0
e:aK=Fn37838(m,s)
a=m.M
aL=int32(*_u8(a,uint32(r)))
aM=Fn37838(m,aL)
a=m.M
if aK-aM==0{goto u
}
aN=Fn10881(m,c)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if aN==0{goto A
}
*_i32(a,uint32(l1)+8)=2
goto b
G:y=9439287
h=c
z=6
i=Y
I:A=int32(*_u8(a,uint32(h)))
if A==0{r=h
s=i
goto e
}
if z==0{r=h
s=i
goto e
}
if i!=A{goto J
}
K:B=1
Z=h+B
aa=int32(*_u8(a,uint32(y)))
if aa!=0{y=y+B
h=Z
z=z-B
i=aa
goto I
}
ab=Z
goto H
J:aI=Fn37838(m,i)
a=m.M
aJ=Fn37838(m,A)
a=m.M
if aI!=aJ{r=h
s=i
goto e
}
goto K
v:ad=3
goto w
E:ae=0
Fn10898(m,ae,2,8782938,ae)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
F:aU=Fn11207(m,ag,3)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l1)+8)=3
goto b
B:ah=Fn37934(m,c,8437053)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if ah==0{goto L
}
a3=Fn37923(m,ah)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto C
L:ai= *(*int32)(unsafe.Add(a,_consts[82]))
aj= *(*int32)(unsafe.Add(a,_consts[83]))
if aj==0{goto M
}
al=aj
N:if uint32(ai)<=76{goto O
}
am=0
P:aZ=int32(*_u16(a,uint32(am<<1)+uint32(_consts[84])))
a0= *_i32(a,uint32(al)+20)
a1=Fn37851(m,aZ+26781896,a0)
a=m.M
*_i32(a,uint32(b)+20)=a1
*_i32(a,uint32(b)+16)=c
Fn10898(m,0,2,8617332,e+-48)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
M:ak=28255024
*(*int32)(unsafe.Add(a,_consts[83]))=ak
al=ak
goto N
O:am=ai
goto P
D:an= *(*int32)(unsafe.Add(a,_consts[82]))
ao= *(*int32)(unsafe.Add(a,_consts[83]))
if ao==0{goto Q
}
aq=ao
R:if uint32(an)<=76{goto S
}
ar=0
T:a7=int32(*_u16(a,uint32(ar<<1)+uint32(_consts[84])))
a8= *_i32(a,uint32(aq)+20)
a9=Fn37851(m,a7+26781896,a8)
a=m.M
*_i32(a,uint32(b))=a9
Fn10898(m,0,2,8629415,b)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
Q:ap=28255024
*(*int32)(unsafe.Add(a,_consts[83]))=ap
aq=ap
goto R
S:ar=an
goto T
}
func Fn9336(m*base.Module,l0 int32,l1 int32){a:=m.M
var j,ae,b,E,F,af,t,ag,ah,G,H,ai,k,l,I,J int32
var K,aj,u,v,w,x,ak,n,L,al,am,e,N,O,an,ao int32
var f,ap,aq,c,y,ar,z,as,A,at,au,av,g,P,aw,Q int32
var B,o,ax,ay,az,R,aA,S,T,U,V,p,aB,aC,aD,aE int32
var W,aF,aG,X,aH,Y,aI,Z,C,aJ,aK,aL,aa,q,aM,ab int32
var r,s,h,d,aN,D,ac,aO,aP,aQ,i,aR,aS,ad,aT int32
_,_,_=at,ay,aC
j=0
ae=m.G0
b=ae-16
m.G0=b
*_i64(a,uint32(b)+8)=0
E= *_i32(a,uint32(l0)+28)
if uint32(E-3)<=4294967293{goto j
}
t=l0+48
ag=int32(*_u8(a,uint32(l0)+56))
if ag==6{goto k
}
G=1
H=Fn11520(m,t,G)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if H!=0{k=H
goto g
}
u=9
v=t
w=G
x=4
h:Fn11503(m,u,w,0,x,v)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
l:m.G0=b+16
return
b:h= *_i32(a,uint32(k)+16)
d=Fn11462(m,(h+28)&-8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(d)+16)=h
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
D=d+20
if h!=0{goto m
}
n:ac=0
*_u8(a,uint32(h+D))=uint8(ac)
aO= *_i32(a,uint32(k)+16)
aP=Fn9337(m,D,aO,s,r,ac)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(d)+16)=aP
i= *_i32(a,uint32(b)+8)
if i==0{goto e
}
aR=int32(*_u8(a,uint32(i)+4))
if aR&64!=0{goto e
}
aS= *_i32(a,uint32(i))
ad=aS-1
*_i32(a,uint32(i))=ad
if ad!=0{goto e
}
Fn11415(m,i)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
goto l
c:ab=0
r=ab
s=ab
goto b
f:aM= *_i32(a,uint32(q)+16)
r=aM
s=q+20
goto b
o:aa= *_i32(a,uint32(l))
if aa!=0{q=aa
goto f
}
r=0
s=j
goto b
p:n= *_i32(a,uint32(l))
if n==0{goto c
}
L= *_i32(a,uint32(n)+20)
if L==0{goto c
}
al= *_i32(a,uint32(n)+8)
am= *_i32(a,uint32(n)+16)
e=am
N=L
q:O=int32(*_u8(a,uint32(e+8)))
if O!=6{goto r
}
f= *_i32(a,uint32(e))
ap=int32(*_u8(a,uint32(f)+4))
if ap&64!=0{c=f
goto i
}
aq= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aq+1
c=f
i:y= *_i32(a,uint32(b)+8)
if y==0{goto s
}
ar= *_i32(a,uint32(y)+16)
z=ar+1
as= *_i32(a,uint32(b)+12)
if uint32(z)<uint32(as){g=z
P=y
goto t
}
A=z
u:at=Fn13743(m,b+8,A,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b)+8)
g=A
P=av
t:aw=60
*_u8(a,uint32(g+P+19))=uint8(aw)
Q= *_i32(a,uint32(b)+8)
*_i32(a,uint32(Q)+16)=g
B= *_i32(a,uint32(c)+16)
o=B+g
ax= *_i32(a,uint32(b)+12)
if uint32(ax)<=uint32(o){goto v
}
S=g
T=Q
w:if B!=0{goto x
}
y:V= *_i32(a,uint32(b)+8)
*_i32(a,uint32(V)+16)=o
p=o+1
aB= *_i32(a,uint32(b)+12)
if uint32(aB)<=uint32(p){goto z
}
W=V
A:aF=62
*_u8(a,uint32(p+W+19))=uint8(aF)
aG= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aG)+16)=p
X= *_i32(a,uint32(c)+4)
if X&64!=0{goto d
}
aH= *_i32(a,uint32(c))
Y=aH-1
*_i32(a,uint32(c))=Y
if Y!=0{goto d
}
if X&128!=0{goto B
}
Fn11415(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
d:Z=N-1
if Z!=0{e=e+(32-al<<2&16)
N=Z
goto q
}
C= *_i32(a,uint32(b)+8)
if C==0{goto c
}
aJ= *_i32(a,uint32(C)+16)
aK=0
*_u8(a,uint32(C+aJ)+20)=uint8(aK)
aL= *_i32(a,uint32(b)+8)
q=aL
goto f
j:F=1
Fn11502(m,F,2)
a=m.M
af=m.ExcPending
if af==0{u=F
v=j
w=j
x=0
goto h
}
a:return
g:if E==1{goto c
}
l=l0- -64
I=int32(*_u8(a,uint32(l0)+72))
if I==6{goto o
}
switch I-1{case 0:r=0
s=j
goto b
default:case 6:goto p
}
J=2
K=Fn11520(m,l,J)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if K!=0{q=K
goto f
}
u=9
v=l
w=J
x=27
goto h
k:ah= *_i32(a,uint32(t))
k=ah
goto g
r:if O==0{goto d
}
an=Fn13655(m,e)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=an
goto i
s:A=1
goto u
v:ay=Fn13743(m,b+8,o,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
R= *_i32(a,uint32(b)+8)
aA= *_i32(a,uint32(R)+16)
S=aA
T=R
goto w
x:U=20
base.MemoryCopy(m,S+T+U,c+U,B)
goto y
z:aC=Fn13743(m,b+8,p,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(b)+8)
W=aE
goto A
B:Fn38023(m,c)
a=m.M
goto d
m:base.MemoryCopy(m,D,k+20,h)
goto n
}
func Fn9575(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32){a:=m.M
var J,b,K,L,p,N,O,P,c,Q,R,S,T,U,V,W int32
var X,Y,Z,aa,ab,ac,h,ad,q,e,ae,af,ag,ah,ai,aj int32
var ak,i,r,al,am,an,s,ao,t,ap,aq,ar,as,u,d,at int32
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,j,aG,k,aH int32
var v,aI,l,f,g,aJ,aK,aL,aM,aN,aO,w,aP,x,aQ,aR int32
var y,z,A,n,B,aS,aT,C,o,D,aU,aV,E,F,G,aW int32
var aX,H,aY,I,aZ,a0,a1,a2,a3 int32
var a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int64
var bk,bl,bm,bn,bo,bp,bq,br,bs,bt int64
_,_,_,_=N,V,ay,aS
J=m.G0
b=J-224
m.G0=b
if base.I32_wrap_i64(l2&1)!=0{goto g
}
*_i32(a,uint32(b)+208)=l1
ar=int32(*_u8(a,uint32(l1)+4))
if ar&64!=0{goto h
}
as= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=as+1
u=262
i: *_i32(a,uint32(b)+216)=u
d=b+72
bh= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(d))=bh
bi= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(d)+8)=bi
bj= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(d)+16)=bj
bk= *(*int64)(unsafe.Add(a,_consts[88]))
*_i64(a,uint32(d)+36)=bk
at=28094044
bl= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(d)+28)=bl
Fn13752(m,at,4)
a=m.M
bm= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(d)+72)=bm
au=28094080
bn= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(d)+64)=bn
Fn13752(m,au,8)
a=m.M
av= *(*int32)(unsafe.Add(a,_consts[92]))
*_i32(a,uint32(d)+60)=av
bo= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(d)+52)=bo
bp= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(d)+44)=bp
Fn13740(m)
a=m.M
bq= *(*int64)(unsafe.Add(a,_consts[95]))
*_i64(a,uint32(d)+104)=bq
br= *(*int64)(unsafe.Add(a,_consts[96]))
*_i64(a,uint32(d)+96)=br
bs= *(*int64)(unsafe.Add(a,_consts[97]))
*_i64(a,uint32(d)+112)=bs
aw= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(d)+80)=aw
ax= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(d)+24)=ax
ay=28088588
bt= *(*int64)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=0
az= *(*int32)(unsafe.Add(a,_consts[101]))
*_i32(a,uint32(d)+92)=az
*_i64(a,uint32(d)+84)=base.I64_rotl(bt,int64(32))
aA= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(d)+120)=aA
aB= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(d)+124)=aB
aC= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(d)+128)=aC
aD= *(*int32)(unsafe.Add(a,_consts[105]))
*_i32(a,uint32(d)+132)=aD
aE= *(*int32)(unsafe.Add(a,_consts[9]))
Fn13480(m,b+208,aE)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[99]))=8
j=0
Fn13253(m,b,j,j,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
k=Fn13254(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=k
v=Fn13483(m,b+56,0)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if v==0{goto b
}
l=1
f=v
g= -1
j:aJ= *(*int32)(unsafe.Add(a,_consts[86]))
aK= *(*int32)(unsafe.Add(a,_consts[85]))
aL=Fn9577(m,k,f,aJ,aK,l,l3,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto b
}
aN=int32(*_u8(a,uint32(b)+64))
if aN!=0{goto k
}
l:if g!= -1{goto m
}
if f==335{goto n
}
C= -1
o:o=C
d:D= *(*int32)(unsafe.Add(a,_consts[106]))
aU=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if aU==1{goto p
}
F=D
q:G=Fn13483(m,b+56,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if G!=0{l=F
f=G
g=o
goto j
}
b:aX=int32(*_u8(a,uint32(b)+217))
if aX==0{goto e
}
H= *_i32(a,uint32(b)+208)
aY= *_i32(a,uint32(H))
I=aY-1
*_i32(a,uint32(H))=I
if I!=0{goto e
}
aZ= *_i32(a,uint32(b)+208)
Fn11415(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
e:Fn13469(m,b+72)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
Fn13313(m,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
Fn11968(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
c:m.G0=b+224
return
g: *_i32(a,uint32(b))=l1
K=int32(*_u8(a,uint32(l1)+4))
if K&64==0{goto r
}
p=6
s:N=28088613
O=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
P=1
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(P)
*_i32(a,uint32(b)+8)=p
c=b+72
a4= *(*int64)(unsafe.Add(a,_consts[85]))
*_i64(a,uint32(c))=a4
a5= *(*int64)(unsafe.Add(a,_consts[86]))
*_i64(a,uint32(c)+8)=a5
a6= *(*int64)(unsafe.Add(a,_consts[87]))
*_i64(a,uint32(c)+16)=a6
a7= *(*int64)(unsafe.Add(a,_consts[88]))
*_i64(a,uint32(c)+36)=a7
Q=28094044
a8= *(*int64)(unsafe.Add(a,_consts[89]))
*_i64(a,uint32(c)+28)=a8
Fn13752(m,Q,4)
a=m.M
a9= *(*int64)(unsafe.Add(a,_consts[90]))
*_i64(a,uint32(c)+72)=a9
R=28094080
ba= *(*int64)(unsafe.Add(a,_consts[91]))
*_i64(a,uint32(c)+64)=ba
Fn13752(m,R,8)
a=m.M
S= *(*int32)(unsafe.Add(a,_consts[92]))
*_i32(a,uint32(c)+60)=S
bb= *(*int64)(unsafe.Add(a,_consts[93]))
*_i64(a,uint32(c)+52)=bb
bc= *(*int64)(unsafe.Add(a,_consts[94]))
*_i64(a,uint32(c)+44)=bc
Fn13740(m)
a=m.M
bd= *(*int64)(unsafe.Add(a,_consts[95]))
*_i64(a,uint32(c)+104)=bd
be= *(*int64)(unsafe.Add(a,_consts[96]))
*_i64(a,uint32(c)+96)=be
bf= *(*int64)(unsafe.Add(a,_consts[97]))
*_i64(a,uint32(c)+112)=bf
T= *(*int32)(unsafe.Add(a,_consts[98]))
*_i32(a,uint32(c)+80)=T
U= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(c)+24)=U
V=28088588
bg= *(*int64)(unsafe.Add(a,_consts[100]))
*(*int32)(unsafe.Add(a,_consts[100]))=0
W= *(*int32)(unsafe.Add(a,_consts[101]))
*_i32(a,uint32(c)+92)=W
*_i64(a,uint32(c)+84)=base.I64_rotl(bg,int64(32))
X= *(*int32)(unsafe.Add(a,_consts[102]))
*_i32(a,uint32(c)+120)=X
Y= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(c)+124)=Y
Z= *(*int32)(unsafe.Add(a,_consts[104]))
*_i32(a,uint32(c)+128)=Z
aa= *(*int32)(unsafe.Add(a,_consts[105]))
*_i32(a,uint32(c)+132)=aa
ab= *(*int32)(unsafe.Add(a,_consts[9]))
Fn13480(m,b,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
h=Fn13254(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q=0
*(*int32)(unsafe.Add(a,_consts[104]))=q
*_i32(a,uint32(b)+216)=775
*_i32(a,uint32(b)+208)=h
*_u8(a,uint32(b)+64)=uint8(q)
*_i32(a,uint32(b)+60)=l3
*_i32(a,uint32(b)+56)=h
e=Fn11454(m,32768)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(e)+8)=0
*(*int32)(unsafe.Add(a,_consts[105]))=e
*(*int32)(unsafe.Add(a,_consts[102]))=7434
*(*int32)(unsafe.Add(a,_consts[99]))=8
*_i32(a,uint32(e)+4)=e+32768
*_i32(a,uint32(e))=e+16
*(*int32)(unsafe.Add(a,_consts[103]))=b+56
af=Fn13464(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{goto t
}
Fn13803(m,b+208)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
u:ai= *(*int32)(unsafe.Add(a,_consts[104]))
Fn11670(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *(*int32)(unsafe.Add(a,_consts[105]))
i=ak
v:r= *_i32(a,uint32(i)+8)
Fn11415(m,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if r!=0{i=r
goto v
}
Fn13469(m,b+72)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*(*uint8)(unsafe.Add(a,_consts[108]))=uint8(O)
an=int32(*_u8(a,uint32(b)+9))
if an==0{goto c
}
s= *_i32(a,uint32(b))
ao= *_i32(a,uint32(s))
t=ao-1
*_i32(a,uint32(s))=t
if t!=0{goto c
}
ap= *_i32(a,uint32(b))
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
r:L= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=L+1
p=262
goto s
a:return
t: *_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=h
goto u
h:u=6
goto i
k:aO=int32(*_u8(a,uint32(b)+65))
if aO==0{goto f
}
w= *_i32(a,uint32(b)+56)
aP= *_i32(a,uint32(w))
x=aP-1
*_i32(a,uint32(w))=x
if x!=0{goto f
}
aQ= *_i32(a,uint32(b)+56)
Fn13802(m,aQ)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
f: *_i32(a,uint32(b)+64)=0
goto l
m:y=f-392
if int32(1)<<(uint(y)%32)&39!=0{goto w
}
z=0
x:if z!=0{o=g
goto d
}
A=g-1
if A!=0{o=A
goto d
}
n= *(*int32)(unsafe.Add(a,_consts[109]))
B= *(*int32)(unsafe.Add(a,_consts[110]))
if uint32(B)<=uint32(n){goto b
}
aS=Fn9577(m,k,267,n,B-n,l,l3,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto b
w:z=base.B2i32(uint32(y)<=5)
goto x
n:C=3
goto o
p:aV=0
*(*uint8)(unsafe.Add(a,_consts[107]))=uint8(aV)
E=D+1
*(*int32)(unsafe.Add(a,_consts[106]))=E
F=E
goto q
}
func Fn10322(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,S,b,T,U,V,t,k,g,u,v,W,w,X,x,y int32
var Y,l,z,Z,A,B,aa,ab,ac,n,C,D,ad,c,ae,E int32
var F,af,ag,ah,e,G,o,H,ai,aj,I,p,J,ak,K,al int32
var am,an,ao,d,ap,L,q,aq,N,ar,O,as,P,at,h,i int32
var au,av,aw,ax,ay,r,az,aA,aB,aC,aD,aE,aF,s,aG,aH int32
var aI,aJ,aK,Q,aL,R,aM,aN int32
var j int64
_,_,_,_,_=ap,aq,ar,as,at
f=0
S=m.G0
b=S-4160
m.G0=b
*_i32(a,uint32(b)+uint32(_consts[111]))=f
*_i32(a,uint32(b)+uint32(_consts[112]))=f
*_i64(a,uint32(b)+uint32(_consts[113]))=0
*_i32(a,uint32(b)+uint32(_consts[114]))=f
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+16))=b+4144
*_i32(a,uint32(b)+12)=b+4152
*_i32(a,uint32(b)+8)=b+4136
*_i32(a,uint32(b)+4)=b+4156
*_i32(a,uint32(b))=b+4140
U=Fn11538(m,T,8805204,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U== -1{goto b
}
t=int32(*_u8(a,uint32(l0)+24))
if t!=8{l=f
goto d
}
k= *_i32(a,uint32(l0)+16)
g=k-16
u=k-12
v= *_i32(a,uint32(u))
if v!=0{goto g
}
h:w= *_i32(a,uint32(g))
if w!=0{goto i
}
j:x=k-8
y= *_i32(a,uint32(x))
if y==0{l=g
goto d
}
Fn15790(m,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(x))=0
l=g
d:z= *_i32(a,uint32(b)+uint32(_consts[111]))
if z==0{goto k
}
A= *_i32(a,uint32(b)+uint32(_consts[114]))
if A!=0{goto l
}
n=z
m:C=0
D= *_i32(a,uint32(b)+uint32(_consts[115]))
if D==C{goto c
}
if n<0{goto c
}
ad= *(*int32)(unsafe.Add(a,_consts[116]))
c=m.T0[ad].(func(*base.Module,int32)int32)(m,36)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if c==0{goto c
}
j=0
*_i64(a,uint32(c)+24)=j
E=0
*_i32(a,uint32(c)+32)=E
*_i64(a,uint32(c)+16)=j
*_i64(a,uint32(c)+8)=j
*_i64(a,uint32(c))=j
*_i32(a,uint32(c)+24)= -1
F=Fn15071(m,D,n,E)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(c)+16)=F
if F!=0{e=c
goto n
}
ag= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ag].(func(*base.Module,int32))(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:e=0
n:if e!=0{goto o
}
p:if l3!=0{goto q
}
R=0
Fn10898(m,R,2,9146640,R)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+4160
return
a:return
g:Fn15548(m,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(u))=0
goto h
i:Fn15716(m,w)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(g))=0
goto j
k:Fn11516(m,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
r:Fn11511(m,2,8856707,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
l:B=Fn15124(m,A)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if B==0{goto r
}
Fn15129(m,B)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+uint32(_consts[111]))
n=ac
goto m
o:G=b+32
o= *(*int32)(unsafe.Add(a,_consts[118]))
if G==0{goto s
}
ai=Fn37997(m,o)
a=m.M
if 4096<uint32(ai+1){goto t
}
aj=Fn37991(m,G,o)
a=m.M
I=aj
u:p=I
e:if p!=0{goto v
}
d=C
w:ap=28160004
L= *(*int32)(unsafe.Add(a,_consts[119]))
q=0
*(*int32)(unsafe.Add(a,_consts[119]))=q
aq=28159992
N= *(*int32)(unsafe.Add(a,_consts[120]))
*(*int32)(unsafe.Add(a,_consts[120]))=q
ar=28160008
O= *(*int32)(unsafe.Add(a,_consts[121]))
*(*int32)(unsafe.Add(a,_consts[121]))=q
as=28160012
P= *(*int32)(unsafe.Add(a,_consts[122]))
*(*int32)(unsafe.Add(a,_consts[122]))=0
at=28160000
h= *(*int32)(unsafe.Add(a,_consts[123]))
*(*int32)(unsafe.Add(a,_consts[123]))=1
i=Fn15708(m,e,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if i==0{goto f
}
av= *_i32(a,uint32(b)+uint32(_consts[114]))
aw= *_i32(a,uint32(b)+uint32(_consts[113]))
ax=Fn15737(m,i,d,av,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto f
}
if t!=8{goto x
}
*_i32(a,uint32(l1)+8)=3
s=l
y: *_i32(a,uint32(s))=i
*_i32(a,uint32(s)+4)=e
if d!=0{goto z
}
A: *(*int32)(unsafe.Add(a,_consts[119]))=L
*(*int32)(unsafe.Add(a,_consts[120]))=N
*(*int32)(unsafe.Add(a,_consts[121]))=O
*(*int32)(unsafe.Add(a,_consts[122]))=P
*(*int32)(unsafe.Add(a,_consts[123]))=h
if h==0{goto B
}
C:goto b
s:H=Fn37993(m,o)
a=m.M
if H!=0{I=H
goto u
}
*(*int32)(unsafe.Add(a,_consts[82]))=48
p=0
goto e
t: *(*int32)(unsafe.Add(a,_consts[82]))=68
p=0
goto e
v:J=b+32
ak=Fn37997(m,J)
a=m.M
K=ak+J
al=int32(*_u8(a,uint32(K-1)))
if al!=47{goto D
}
E:an=Fn15470(m,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
d=an
goto w
D:am=47
*_u16(a,uint32(K))=uint16(am)
goto E
f: *(*int32)(unsafe.Add(a,_consts[119]))=L
*(*int32)(unsafe.Add(a,_consts[120]))=N
*(*int32)(unsafe.Add(a,_consts[121]))=O
*(*int32)(unsafe.Add(a,_consts[122]))=P
*(*int32)(unsafe.Add(a,_consts[123]))=h
if h==0{goto F
}
G:if d!=0{goto H
}
I:Fn15548(m,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto p
x:r=0
az=Fn11548(m,l1,l2,r,r,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if az==0{aF= *_i32(a,uint32(l1))
s=aF-16
goto y
}
aB= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aB].(func(*base.Module,int32))(m,d)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn15548(m,e)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn15716(m,i)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
z:aG= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aG].(func(*base.Module,int32))(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto A
B: *(*int32)(unsafe.Add(a,_consts[124]))=1
goto C
F: *(*int32)(unsafe.Add(a,_consts[124]))=1
goto G
H:aI= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aI].(func(*base.Module,int32))(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto I
q:Q=0
Fn13876(m,Q,9146640,Q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
goto b
}
func Fn10461(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var C,i,D,E,F,G,H,I,b,J,r,K,L,u,N,O int32
var v,P,w,Q,x,y,p,R,z,s,t,A,n,o,S,B int32
var T,U,c,V,W,X,Y,d,Z,aa,ab,ac,e,ad,ae,af int32
var ag,j,ah,ai,f,aj,ak,al,k,am,an,g,ao,ap,aq,h int32
var ar,as,at,l int32
var q,au,av,aw,ax,ay,az,aA int64
_=L
C=m.G0
i=C-16
m.G0=i
D= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(i))=i+12
E=Fn11538(m,D,8685424,i)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E== -1{goto e
}
G= *_i32(a,uint32(i)+12)
H= *_i32(a,uint32(G))
I= *(*int32)(unsafe.Add(a,_consts[125]))
b=Fn13504(m,H,8399737,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b==0{goto e
}
r=2
K= *_i32(a,uint32(b))
if K==0{l=r
goto c
}
L=28089512
q= *_i64(a,uint32(b)+72)
u=0
N=int32(*(*uint8)(unsafe.Add(a,_consts[74])))
if N&4!=0{goto h
}
w= *(*int32)(unsafe.Add(a,_consts[73]))
Q= *(*int32)(unsafe.Add(a,_consts[126]))
x= *_i32(a,uint32(w+(Q|base.I32_wrap_i64(q))<<2))
if x== -1{s=u
goto d
}
y=x
i:p=y+w
av= *_i64(a,uint32(p)+16)
if av!=q{goto f
}
R= *_i32(a,uint32(p)+24)
if R!=0{goto f
}
t=p
g:if t==0{l=r
goto c
}
switch l2-1{case 0:goto j
case 1:goto k
case 2:goto l
default:}
A= *_i32(a,uint32(b)+16)
n=Fn37997(m,A)
a=m.M
o=Fn11462(m,(n+28)&-8)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(o)+16)=n
*_i64(a,uint32(o)+8)=0
*_i64(a,uint32(o))=94489280513
B=o+20
if n!=0{goto m
}
n: *_i32(a,uint32(l1))=o
T=0
*_u8(a,uint32(n+B))=uint8(T)
b:l=262
c: *_i32(a,uint32(l1)+8)=l
e:m.G0=i+16
return
a:return
d:t=s
goto g
h:au=int64(*(*uint32)(unsafe.Add(a,_consts[127])))
if uint64(q)<uint64(au){goto o
}
p:t=0
goto g
o:O= *(*int32)(unsafe.Add(a,_consts[73]))
v=O+base.I32_wrap_i64(q)<<4
P=int32(*_u8(a,uint32(v)+8))
if P!=0{s=v
goto d
}
goto p
q:s=u
goto d
f:z= *_i32(a,uint32(p)+12)
if z!= -1{y=z
goto i
}
goto q
l:U=int32(*_u16(a,uint32(b)+60))
switch U{case 0:goto r
case 1:goto s
case 2,3,4,5:goto t
case 6:goto u
case 7:goto v
case 8:goto w
case 9:goto x
case 10:goto y
default:l=r
goto c
}
k:ax= *_i64(a,uint32(b)+32)
*_i64(a,uint32(l1))=ax
l=4
goto c
j:aw= *_i64(a,uint32(b)+40)
*_i64(a,uint32(l1))=aw
l=4
goto c
m:base.MemoryCopy(m,B,A,n)
goto n
y:h=Fn11437(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(h)+16)=9
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
as=0
*_u8(a,uint32(h)+29)=uint8(as)
*_i32(a,uint32(l1))=h
aA= *(*int64)(unsafe.Add(a,_consts[128]))
*_i64(a,uint32(h)+20)=aA
at=int32(*(*uint8)(unsafe.Add(a,_consts[129])))
*_u8(a,uint32(h)+28)=uint8(at)
goto b
x:g=Fn11437(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(g)+16)=9
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
ap=0
*_u8(a,uint32(g)+29)=uint8(ap)
*_i32(a,uint32(l1))=g
az= *(*int64)(unsafe.Add(a,_consts[130]))
*_i64(a,uint32(g)+20)=az
aq=int32(*(*uint8)(unsafe.Add(a,_consts[131])))
*_u8(a,uint32(g)+28)=uint8(aq)
goto b
w:k=Fn11437(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=0
*_u8(a,uint32(k)+28)=uint8(an)
*_i64(a,uint32(k)+20)=7234316338219869540
*_i32(a,uint32(k)+16)=8
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
*_i32(a,uint32(l1))=k
goto b
v:f=Fn11437(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(f)+16)=9
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
ak=0
*_u8(a,uint32(f)+29)=uint8(ak)
*_i32(a,uint32(l1))=f
ay= *(*int64)(unsafe.Add(a,_consts[132]))
*_i64(a,uint32(f)+20)=ay
al=int32(*(*uint8)(unsafe.Add(a,_consts[133])))
*_u8(a,uint32(f)+28)=uint8(al)
goto b
u:j=Fn11437(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=0
*_u8(a,uint32(j)+28)=uint8(ai)
*_i64(a,uint32(j)+20)=7234298806164024681
*_i32(a,uint32(j)+16)=8
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=94489280513
*_i32(a,uint32(l1))=j
goto b
t:e=Fn11437(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(e)+16)=7
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
ae=0
*_u8(a,uint32(e)+27)=uint8(ae)
*_i32(a,uint32(l1))=e
af= *(*int32)(unsafe.Add(a,_consts[134]))
*_i32(a,uint32(e)+20)=af
ag= *(*int32)(unsafe.Add(a,_consts[135]))
*_i32(a,uint32(e)+23)=ag
goto b
s:d=Fn11437(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+16)=6
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
aa=0
*_u8(a,uint32(d)+26)=uint8(aa)
*_i32(a,uint32(l1))=d
ab= *(*int32)(unsafe.Add(a,_consts[136]))
*_i32(a,uint32(d)+20)=ab
ac=int32(*(*uint16)(unsafe.Add(a,_consts[137])))
*_u16(a,uint32(d)+24)=uint16(ac)
goto b
r:c=Fn11437(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+16)=6
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
W=0
*_u8(a,uint32(c)+26)=uint8(W)
*_i32(a,uint32(l1))=c
X= *(*int32)(unsafe.Add(a,_consts[138]))
*_i32(a,uint32(c)+20)=X
Y=int32(*(*uint16)(unsafe.Add(a,_consts[139])))
*_u16(a,uint32(c)+24)=uint16(Y)
goto b
}
func Fn11665(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ag,r,d,J,K,y,j,L,z,N,O,A,e,ah,P,s int32
var ai,t,k,Q,aj,ak,f,R,S,B,l,T,C,U,V,D int32
var g,al,W,u,am,v,n,o,X,E,Y,Z,F,b,an,c int32
var ao,h,aa,ab,G,p,ac,H,ad,ae,I,i,ap,af,w,aq int32
var q,x int32
ag=int32(*_u16(a,uint32(l0)))
if ag==3{goto f
}
Q=int32(*_u16(a,uint32(l1)))
if Q!=4{goto g
}
h:f= *_i32(a,uint32(l0)+8)
if uint32(f)<4{goto i
}
if 1<uint32(base.I32_popcnt(f)){goto j
}
R=f<<2+12
S=f<<3
B=S+16
l= *(*int32)(unsafe.Add(a,_consts[105]))
T= *_i32(a,uint32(l)+4)
C= *_i32(a,uint32(l))
if uint32(B)<=uint32(T-C){goto k
}
U=S+32
V=T-l
if uint32(V)<uint32(U){goto l
}
D=V
m:g=Fn11462(m,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(g)+8)=l
*(*int32)(unsafe.Add(a,_consts[105]))=g
*_i32(a,uint32(g)+4)=D+g
W=g+16
*_i32(a,uint32(g))=W+B
u=W
n:if R!=0{goto o
}
p:am= *_i32(a,uint32(u)+8)
v=am
n=u
b: *_i32(a,uint32(n)+8)=v+1
*_i32(a,uint32(n+v<<2)+12)=l1
o= *(*int32)(unsafe.Add(a,_consts[105]))
X= *_i32(a,uint32(o)+4)
E= *_i32(a,uint32(o))
if 24<=uint32(X-E){goto q
}
Y=40
Z=X-o
if uint32(Z)<=uint32(Y){goto r
}
F=Z
s:b=Fn11462(m,F)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+8)=o
*(*int32)(unsafe.Add(a,_consts[105]))=b
*_i32(a,uint32(b)+4)=b+F
*_i32(a,uint32(b))=b+40
c=b+16
t: *_i32(a,uint32(c))=3
*_i32(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=n
*_i64(a,uint32(c)+8)=0
ao= *(*int32)(unsafe.Add(a,_consts[106]))
*_i32(a,uint32(c)+4)=ao
return c
f:r= *_i32(a,uint32(l0)+16)
d= *_i32(a,uint32(r)+8)
if uint32(d)<4{goto u
}
if 1<uint32(base.I32_popcnt(d)){goto v
}
J=d<<2+12
K=d<<3
y=K+16
j= *(*int32)(unsafe.Add(a,_consts[105]))
L= *_i32(a,uint32(j)+4)
z= *_i32(a,uint32(j))
if uint32(y)<=uint32(L-z){goto w
}
N=K+32
O=L-j
if uint32(O)<uint32(N){goto x
}
A=O
y:e=Fn11462(m,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(e)+8)=j
*(*int32)(unsafe.Add(a,_consts[105]))=e
*_i32(a,uint32(e)+4)=A+e
P=e+16
*_i32(a,uint32(e))=P+y
s=P
z:if J!=0{goto A
}
B:ai= *_i32(a,uint32(s)+8)
t=ai
k=s
c: *_i32(a,uint32(k+t<<2)+12)=l1
*_i32(a,uint32(k)+8)=t+1
*_i32(a,uint32(l0)+16)=k
return l0
u:t=d
k=r
goto c
v:t=d
k=r
goto c
w: *_i32(a,uint32(j))=z+y
s=z
goto z
x:A=N
goto y
a:return 0
A:base.MemoryCopy(m,s,r,J)
goto B
d:h= *_i32(a,uint32(l0)+8)
if uint32(h)<4{q=l0
x=h
goto e
}
if 1<uint32(base.I32_popcnt(h)){q=l0
x=h
goto e
}
aa=h<<2+12
ab=h<<3
G=ab+16
p= *(*int32)(unsafe.Add(a,_consts[105]))
ac= *_i32(a,uint32(p)+4)
H= *_i32(a,uint32(p))
if uint32(G)<=uint32(ac-H){goto C
}
ad=ab+32
ae=ac-p
if uint32(ae)<uint32(ad){goto D
}
I=ae
E:i=Fn11462(m,I)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(i)+8)=p
*(*int32)(unsafe.Add(a,_consts[105]))=i
*_i32(a,uint32(i)+4)=I+i
af=i+16
*_i32(a,uint32(i))=af+G
w=af
F:if aa!=0{goto G
}
H:aq= *_i32(a,uint32(w)+8)
q=w
x=aq
e: *_i32(a,uint32(q)+8)=x+1
*_i32(a,uint32(q+x<<2)+12)=l1
return q
g:if Q!=549{goto d
}
aj= *_i32(a,uint32(l1)+12)
ak=int32(*_u16(a,uint32(aj)))
if ak!=4{goto d
}
goto h
i:v=f
n=l0
goto b
j:v=f
n=l0
goto b
k: *_i32(a,uint32(l))=C+B
u=C
goto n
l:D=U
goto m
o:base.MemoryCopy(m,u,l0,R)
goto p
q: *_i32(a,uint32(o))=E+24
c=E
goto t
r:F=Y
goto s
C: *_i32(a,uint32(p))=H+G
w=H
goto F
D:I=ad
goto E
G:base.MemoryCopy(m,w,l0,aa)
goto H
}
func Fn11705(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,T,c,U,s,V,W,A,b,h,X,B,Y,Z,aa,ab int32
var ac,i,C,j,ad,ae,f,k,g,l,D,E,af,n,F,G int32
var ag,ah,ai,aj,ak,H,I,al,am,an,J,t,ao,ap,aq,u int32
var v,K,ar,o,p,q,as,at,au,w,x,y,L,z,N,av int32
var O,aw,ax,ay,az,aA,e,P,aB,Q,R,aC,aD,aE,S,aF int32
var aG,aH,aI int32
var r,aJ,aK int64
_,_,_,_,_=Z,ao,aA,aC,aG
d=0
T=m.G0
c=T-176
m.G0=c
if l4!=0{goto f
}
i=d
g:C= *_i32(a,uint32(l2)+24)
if C==0{goto h
}
j=Fn11462(m,C<<4)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l2)+24)
if ae==0{goto i
}
f=l2
k=d
g=d
l=j
D=d
j:E= *_i32(a,uint32(f+48))
*_i32(a,uint32(c)+8)=E
af= *_i32(a,uint32(f+44))
*_i32(a,uint32(c)+4)=af
n= *_i32(a,uint32(f+40))
*_i32(a,uint32(c))=n
if E&65280==0{goto c
}
F= *_i32(a,uint32(n)+4)
if F&15!=8{goto k
}
G=0
l:if G==0{goto m
}
Fn13807(m,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ai=int32(*_u8(a,uint32(c)+8))
if ai==11{goto n
}
o:H=f+32
I= *_i32(a,uint32(H))
if I!=0{goto p
}
aJ= *_i64(a,uint32(c))
*_i64(a,uint32(l))=aJ
aq= *_i32(a,uint32(c)+8)
*_i32(a,uint32(l+8))=aq
u=k+1
v=g
q:K=D+1
ar= *_i32(a,uint32(l2)+24)
if uint32(K)<uint32(ar){f=f+24
k=u
g=v
l=l+16
D=K
goto j
}
o=u
p=v
q=j
d:as=Fn11548(m,l0,l1,o,q,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
w=o
x=p
y=q
L=as
r:if w!=0{goto s
}
t:Fn11415(m,y)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if x!=0{goto u
}
v:if l4==0{goto b
}
ay= *_i32(a,uint32(i)+32)
*(*int32)(unsafe.Add(a,_consts[76]))=ay
az=int32(*_u8(a,uint32(i)+26))
if az&4!=0{goto w
}
*(*int32)(unsafe.Add(a,_consts[140]))=i
b:m.G0=c+176
return L
f:U= *(*int32)(unsafe.Add(a,_consts[141]))
s= *(*int32)(unsafe.Add(a,_consts[140]))
if uint32(U-s)<=239{goto x
}
*(*int32)(unsafe.Add(a,_consts[140]))=s+240
A=d
b=s
y:h=0
*_i32(a,uint32(b)+72)=h
r=0
*_i64(a,uint32(b)+56)=r
*_i64(a,uint32(b)+64)=r
*_i64(a,uint32(b)+48)=r
*_i32(a,uint32(b)+28)=h
*_i32(a,uint32(b)+24)=A
*_i32(a,uint32(b)+16)=h
*_i64(a,uint32(b)+4)=r
X=60
*_u8(a,uint32(b)+72)=uint8(X)
B=b+76
*_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b))=b+48
Y= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+68)=Y
Z=28089392
aa= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(b)+32)=aa
base.MemoryFill(m,B,h,int32(156))
ab=2
*_u8(a,uint32(b)+76)=uint8(ab)
ac= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(b)+180)=l4
*_i32(a,uint32(b)+80)=ac<<30&-2147483648|262144
*(*int32)(unsafe.Add(a,_consts[76]))=b
i=b
goto g
x:V=Fn12045(m,240)
a=m.M
W=m.ExcPending
if W==0{A=262144
b=V
goto y
}
a:return 0
z:Fn13803(m,c)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
w=k
x=g
y=j
L= -1
goto r
h:o=d
p=d
q=d
goto d
i:o=d
p=d
q=j
goto d
k:G=F&128
goto l
m:ag= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ag+1
goto c
n:aj=Fn12019(m,c,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto z
}
goto o
p:if g==0{goto A
}
J=I
t=g
B:ao=Fn13285(m,t,J,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
u=k
v=t
goto q
A:al=Fn13254(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(H))
J=an
t=al
goto B
s:z=y
N=w
C:Fn13803(m,z)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
O=N-1
if O!=0{z=z+16
N=O
goto C
}
goto t
u:Fn13315(m,x)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto v
w:aA=28089384
e= *(*int32)(unsafe.Add(a,_consts[142]))
P= *_i32(a,uint32(e)+8)
*(*int32)(unsafe.Add(a,_consts[142]))=P
aK= *_i64(a,uint32(P))
*(*int64)(unsafe.Add(a,_consts[140]))=aK
aB= *_i32(a,uint32(e)+4)
Q=aB-e
if Q==16384{goto D
}
S= *(*int32)(unsafe.Add(a,_consts[143]))
if 31<uint32(S){goto e
}
aF= *(*int32)(unsafe.Add(a,_consts[144]))
if Q!=aF{goto e
}
aG=28090640
aH= *(*int32)(unsafe.Add(a,_consts[145]))
*_i32(a,uint32(e)+8)=aH
*(*int32)(unsafe.Add(a,_consts[143]))=S+1
*(*int32)(unsafe.Add(a,_consts[145]))=e
goto b
D:R= *(*int32)(unsafe.Add(a,_consts[146]))
if uint32(R)<=31{goto E
}
Fn11415(m,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
E:aC=28090648
aD= *(*int32)(unsafe.Add(a,_consts[147]))
*_i32(a,uint32(e)+8)=aD
*(*int32)(unsafe.Add(a,_consts[146]))=R+1
*(*int32)(unsafe.Add(a,_consts[147]))=e
goto b
e:Fn11415(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto b
goto b
}
func Fn11984(m*base.Module,l0 int32,l1 int32){a:=m.M
var ao,ap,aq,b,ar,as,c,at,au,av,aw,j,C,k,ax,l int32
var ay,az,D,aA,E,f,F,G,H,I,aB,aC,n,aD,o,aE int32
var aF,J,p,aG,q,r,s,aH,aI,aJ,K,aK,L,N,aL,t int32
var O,u,aM,v,aN,aO,P,aP,Q,R,S,T,aQ,aR,aS,U int32
var aT,aU,d,aV,w,V,x,aW,y,aX,aY,W,aZ,X,g,Y int32
var Z,a0,a1,aa,ab,z,e,a2,a3,a4,ac,a5,ad,ae,af,A int32
var a6,a7,a8,ag,a9,ah,ai,ba,bb,bc,bd,aj,be int32
var bf,bg,B,h,ak,al,i,am,an int64
_,_,_,_,_,_=ay,aI,aN,aX,a3,a7
ao=m.G0
ap=m.G4
if ao-ap<65536{goto c
}
aq=m.G0
b=aq-32
m.G0=b
ar=int32(*_u8(a,uint32(l0)+8))
if ar==10{goto d
}
c=l0
e:at= *(*int32)(unsafe.Add(a,_consts[148]))
au=Fn13749(m,l1,c,at)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto b
}
aw=int32(*_u8(a,uint32(c)+8))
switch aw-7{case 0:goto f
case 1:goto g
case 2:goto h
default:}
b:m.G0=b+32
return
c:base.Wasm_trap_unreachable()
for{}
d:as= *_i32(a,uint32(l0))
c=as+8
goto e
a:return
g:U= *_i32(a,uint32(c))
aT= *_i32(a,uint32(U)+20)
aU= *_i32(a,uint32(aT)+68)
d=m.T0[aU].(func(*base.Module,int32)int32)(m,U)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
w= *_i32(a,uint32(l1))
if w==0{goto i
}
V= *_i32(a,uint32(w)+16)
x=V+7
aW= *_i32(a,uint32(l1)+4)
if uint32(x)<uint32(aW){X=w
g=x
Y=V
goto j
}
y=x
k:aX=Fn13743(m,l1,y,0)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
W= *_i32(a,uint32(l1))
aZ= *_i32(a,uint32(W)+16)
X=W
g=y
Y=aZ
j:Z=X+Y
a0= *(*int32)(unsafe.Add(a,_consts[149]))
*_i32(a,uint32(Z)+23)=a0
a1= *(*int32)(unsafe.Add(a,_consts[150]))
*_i32(a,uint32(Z)+20)=a1
aa= *_i32(a,uint32(l1))
*_i32(a,uint32(aa)+16)=g
ab=d+20
z=Fn37997(m,ab)
a=m.M
e=z+g
a2= *_i32(a,uint32(l1)+4)
if uint32(a2)<=uint32(e){goto l
}
ad=g
ae=aa
m:if z!=0{goto n
}
o:af= *_i32(a,uint32(l1))
*_i32(a,uint32(af)+16)=e
A=e+1
a6= *_i32(a,uint32(l1)+4)
if uint32(a6)<=uint32(A){goto p
}
ah=af
ai=e
q:ba=41
*_u8(a,uint32(ai+ah)+20)=uint8(ba)
bb= *_i32(a,uint32(l1))
*_i32(a,uint32(bb)+16)=A
bc=int32(*_u8(a,uint32(d)+4))
if bc&64!=0{goto b
}
bd= *_i32(a,uint32(d))
aj=bd-1
*_i32(a,uint32(d))=aj
if aj!=0{goto b
}
Fn11415(m,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto b
f:t= *_i32(a,uint32(l1))
if t==0{goto r
}
O= *_i32(a,uint32(t)+16)
u=O+5
aM= *_i32(a,uint32(l1)+4)
if uint32(u)<uint32(aM){Q=t
R=u
S=O
goto s
}
v=u
t:aN=Fn13743(m,l1,v,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
P= *_i32(a,uint32(l1))
aP= *_i32(a,uint32(P)+16)
Q=P
R=v
S=aP
s:T=Q+S
aQ=int32(*(*uint8)(unsafe.Add(a,_consts[151])))
*_u8(a,uint32(T)+24)=uint8(aQ)
aR= *(*int32)(unsafe.Add(a,_consts[152]))
*_i32(a,uint32(T)+20)=aR
aS= *_i32(a,uint32(l1))
*_i32(a,uint32(aS)+16)=R
goto b
h:j= *_i32(a,uint32(l1))
if j==0{goto u
}
C= *_i32(a,uint32(j)+16)
k=C+13
ax= *_i32(a,uint32(l1)+4)
if uint32(k)<uint32(ax){E=j
f=k
F=C
goto v
}
l=k
w:ay=Fn13743(m,l1,l,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
D= *_i32(a,uint32(l1))
aA= *_i32(a,uint32(D)+16)
E=D
f=l
F=aA
v:G=E+F
bf= *(*int64)(unsafe.Add(a,_consts[153]))
*_i64(a,uint32(G)+25)=bf
bg= *(*int64)(unsafe.Add(a,_consts[154]))
*_i64(a,uint32(G)+20)=bg
H= *_i32(a,uint32(l1))
*_i32(a,uint32(H)+16)=f
I=b+31
aB= *_i32(a,uint32(c))
B= *_i64(a,uint32(aB)+8)
if B<0{goto x
}
aF=0
*_u8(a,uint32(b)+31)=uint8(aF)
J=I
i=B
y:p=J-1
am=10
an=base.I64_div_u_s(i,am)
aG=base.I32_wrap_i64(i-an*am)|48
*_u8(a,uint32(p))=uint8(aG)
if 9<uint64(i){J=p
i=an
goto y
}
q=p
z:r=I-q
s=r+f
aH= *_i32(a,uint32(l1)+4)
if uint32(aH)<=uint32(s){goto A
}
L=f
N=H
B:if r!=0{goto C
}
D:aL= *_i32(a,uint32(l1))
*_i32(a,uint32(aL)+16)=s
goto b
u:l=13
goto w
x:aC=0
*_u8(a,uint32(b)+31)=uint8(aC)
n=b+30
h=0-B
E:ak=10
al=base.I64_div_u_s(h,ak)
aD=base.I32_wrap_i64(h-al*ak)|48
*_u8(a,uint32(n))=uint8(aD)
o=n-1
if 9<uint64(h){n=o
h=al
goto E
}
aE=45
*_u8(a,uint32(o))=uint8(aE)
q=o
goto z
A:aI=Fn13743(m,l1,s,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
K= *_i32(a,uint32(l1))
aK= *_i32(a,uint32(K)+16)
L=aK
N=K
goto B
C:base.MemoryCopy(m,L+N+20,q,r)
goto D
r:v=5
goto t
i:y=7
goto k
l:a3=Fn13743(m,l1,e,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
ac= *_i32(a,uint32(l1))
a5= *_i32(a,uint32(ac)+16)
ad=a5
ae=ac
goto m
n:base.MemoryCopy(m,ad+ae+20,ab,z)
goto o
p:a7=Fn13743(m,l1,A,0)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ag= *_i32(a,uint32(l1))
a9= *_i32(a,uint32(ag)+16)
ah=ag
ai=a9
goto q
}
func Fn12289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var R,j,u,v,S,g,h,w,x,y,z,b,k,A,T,U int32
var l,V,B,W,C,X,Y,Z,aa,d,ab,ac,ad,ae,n,af int32
var D,ag,E,ah,ai,aj,F,ak,G,al,am,an,ao,o,ap,H int32
var aq,I,ar,as,at,au,e,av,aw,ax,ay,az,J,aA,aB,c int32
var f,aC,K,aD,aE,aF,aG,p,aH,i,aI,aJ,aK,q,aL,aM int32
var r,L,aN,aO,s,aP,N,aQ,O,aR,aS,aT,aU,aV,t,aW int32
var P,aX,Q,aY,aZ,a0 int32
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+4)
j=l0+R
u=int32(*_u8(a,uint32(j)+8))
if u==12{goto l
}
g=j
h=u
m:w=h&255
if w==7{goto n
}
if w==10{goto o
}
b=g
k=h
p:A=k&255
if A!=8{goto q
}
d= *_i32(a,uint32(b))
ab= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ab+1
ac= *_i32(a,uint32(l1)+32)
Fn12278(m,d,0,l0+ac,l1,l0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1)+32)
n=l0+ae
af=int32(*_u8(a,uint32(n)+9))
if af==0{goto f
}
D= *_i32(a,uint32(n))
ag= *_i32(a,uint32(D))
E=ag-1
*_i32(a,uint32(D))=E
if E!=0{goto f
}
ah= *_i32(a,uint32(n))
Fn13802(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
f:aj= *_i32(a,uint32(d))
F=aj-1
*_i32(a,uint32(d))=F
if F!=0{goto b
}
Fn13596(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:aV= *_i32(a,uint32(l1)+4)
t=l0+aV
aW=int32(*_u8(a,uint32(t)+9))
if aW==0{goto g
}
P= *_i32(a,uint32(t))
aX= *_i32(a,uint32(P))
Q=aX-1
*_i32(a,uint32(P))=Q
if Q!=0{goto g
}
aY= *_i32(a,uint32(t))
Fn13802(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
g:a0= *_i32(a,uint32(l0))
return a0+56
l:v= *_i32(a,uint32(j))
S=int32(*_u8(a,uint32(v)+8))
g=v
h=S
goto m
c:aO= *_i32(a,uint32(l1)+32)
s=l0+aO
aP=int32(*_u8(a,uint32(s)+9))
if aP==0{goto h
}
N= *_i32(a,uint32(s))
aQ= *_i32(a,uint32(N))
O=aQ-1
*_i32(a,uint32(N))=O
if O!=0{goto h
}
aR= *_i32(a,uint32(s))
Fn13802(m,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
h:aT=int32(*_u8(a,uint32(l1)+27))
if aT==0{goto b
}
aU= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aU)+8)=1
goto b
d:f= *_i32(a,uint32(c))
aC= *_i32(a,uint32(f))
if uint32(aC)<2{goto r
}
K=Fn13279(m,f)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=K
aE=int32(*_u8(a,uint32(f)+4))
if aE&64!=0{p=K
goto i
}
aF= *_i32(a,uint32(f))
*_i32(a,uint32(f))=aF-1
aG= *_i32(a,uint32(c))
p=aG
i:aH= *_i32(a,uint32(l1)+32)
i=Fn13301(m,p,l0+aH)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if i==0{goto s
}
aK=int32(*_u8(a,uint32(l1)+27))
if aK==0{goto b
}
q= *_i32(a,uint32(i))
aL= *_i32(a,uint32(i)+4)
aM= *_i32(a,uint32(l1)+12)
r=l0+aM
L= *_i32(a,uint32(i)+8)
*_i32(a,uint32(r)+8)=L
*_i32(a,uint32(r)+4)=aL
*_i32(a,uint32(r))=q
if L&65280==0{goto b
}
aN= *_i32(a,uint32(q))
*_i32(a,uint32(q))=aN+1
goto b
n:c=g
goto d
o:x= *_i32(a,uint32(g))
y=x+8
z=int32(*_u8(a,uint32(x)+16))
if z==7{c=y
goto d
}
b=y
k=z
goto p
t:if uint32(k&255)<=2{goto u
}
Fn12279(m)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
q:if A!=6{goto t
}
Fn12288(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(l1)+32)
l=l0+U
V=int32(*_u8(a,uint32(l)+9))
if V==0{goto j
}
B= *_i32(a,uint32(l))
W= *_i32(a,uint32(B))
C=W-1
*_i32(a,uint32(B))=C
if C!=0{goto j
}
X= *_i32(a,uint32(l))
Fn13802(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
j:Z=int32(*_u8(a,uint32(l1)+27))
if Z&6==0{goto b
}
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aa)+8)=0
goto b
a:return 0
u:if h&255!=10{goto e
}
G= *_i32(a,uint32(g))
al= *_i32(a,uint32(G)+24)
if al==0{goto e
}
am=Fn12087(m,G)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto e
}
ao= *_i32(a,uint32(l1)+32)
o=l0+ao
ap=int32(*_u8(a,uint32(o)+9))
if ap==0{goto k
}
H= *_i32(a,uint32(o))
aq= *_i32(a,uint32(H))
I=aq-1
*_i32(a,uint32(H))=I
if I!=0{goto k
}
ar= *_i32(a,uint32(o))
Fn13802(m,ar)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
k:at=int32(*_u8(a,uint32(l1)+27))
if at&6==0{goto b
}
au= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+au)+8)=0
goto b
e:e=Fn13254(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b))=e
aw=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if aw!=2{c=b
goto d
}
ax= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ax+1
Fn13870(m,8192,9041323,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(e))
J=az-1
*_i32(a,uint32(e))=J
if J!=0{c=b
goto d
}
Fn13315(m,e)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
r:p=f
goto i
s:Fn12079(m)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto c
goto c
}
func Fn12297(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,f,L,k,n,x,y,z,b,o,N,O,P,g,Q,R int32
var S,T,U,A,V,B,W,X,Y,Z,aa,h,ab,ac,ad,ae int32
var af,C,ag,ah,c,i,ai,D,aj,ak,al,am,q,an,d,ao int32
var p,ap,aq,r,ar,as,at,au,av,E,aw,s,ax,e,t,ay int32
var F,az,l,aA,u,aB,aC,v,G,aD,j,aE,H,aF,aG,aH int32
var aI,aJ,aK,w,aL,I,aM,J,aN,aO,aP int32
K=m.G0
f=K-16
m.G0=f
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(f)+12)=0
L= *_i32(a,uint32(l1)+4)
k=l0+L
n=int32(*_u8(a,uint32(k)+8))
if n==7{goto k
}
if n==10{goto l
}
b=k
o=n
m:if o!=8{goto n
}
g= *_i32(a,uint32(b))
Q= *_i32(a,uint32(g))
*_i32(a,uint32(g))=Q+1
R= *_i32(a,uint32(l1)+8)
S= *_i32(a,uint32(l1)+32)
Fn12278(m,g,l0+R,S,l1,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(g))
A=U-1
*_i32(a,uint32(g))=A
if A!=0{goto b
}
Fn13596(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:aK= *_i32(a,uint32(l1)+8)
w=l0+aK
aL=int32(*_u8(a,uint32(w)+9))
if aL==0{goto f
}
I= *_i32(a,uint32(w))
aM= *_i32(a,uint32(I))
J=aM-1
*_i32(a,uint32(I))=J
if J!=0{goto f
}
aN= *_i32(a,uint32(w))
Fn13802(m,aN)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
f:aP= *_i32(a,uint32(l0))
m.G0=f+16
return aP+56
d:aI=int32(*_u8(a,uint32(l1)+27))
if aI==0{goto b
}
aJ= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aJ)+8)=1
goto b
c:i= *_i32(a,uint32(c))
ai= *_i32(a,uint32(i))
if uint32(ai)<2{goto o
}
D=Fn13279(m,i)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=D
ak=int32(*_u8(a,uint32(i)+4))
if ak&64!=0{q=D
goto g
}
al= *_i32(a,uint32(i))
*_i32(a,uint32(i))=al-1
am= *_i32(a,uint32(c))
q=am
g:an= *_i32(a,uint32(l1)+8)
d=Fn12284(m,q,l0+an,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if d==0{goto d
}
p= *_i32(a,uint32(l1)+32)
ap=int32(*_u8(a,uint32(d)+9))
if ap==0{e=d
goto h
}
aq=int32(*_u8(a,uint32(d)+8))
if aq==10{goto p
}
s=d
q:ax= *_i32(a,uint32(s))
*_i32(a,uint32(f)+12)=ax
e=s
h:t= *_i32(a,uint32(p))
ay= *_i32(a,uint32(p)+4)
F= *_i32(a,uint32(p)+8)
*_i32(a,uint32(e)+8)=F
*_i32(a,uint32(e)+4)=ay
*_i32(a,uint32(e))=t
if F&65280==0{l=e
goto i
}
az= *_i32(a,uint32(t))
*_i32(a,uint32(t))=az+1
l=e
i:aA=int32(*_u8(a,uint32(l1)+27))
if aA==0{goto j
}
u= *_i32(a,uint32(l))
aB= *_i32(a,uint32(l)+4)
aC= *_i32(a,uint32(l1)+12)
v=l0+aC
G= *_i32(a,uint32(l)+8)
*_i32(a,uint32(v)+8)=G
*_i32(a,uint32(v)+4)=aB
*_i32(a,uint32(v))=u
if G&65280==0{goto j
}
aD= *_i32(a,uint32(u))
*_i32(a,uint32(u))=aD+1
j:j= *_i32(a,uint32(f)+12)
if j==0{goto b
}
aE= *_i32(a,uint32(j))
H=aE-1
*_i32(a,uint32(j))=H
if H==0{goto r
}
aG= *_i32(a,uint32(j)+4)
if aG&-1008!=0{goto b
}
Fn13207(m,j)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto b
k:c=k
goto c
l:x= *_i32(a,uint32(k))
y=x+8
z=int32(*_u8(a,uint32(x)+16))
if z==7{c=y
goto c
}
b=y
o=z
goto m
s:if uint32(o)<=2{goto t
}
Fn12279(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
n:if o!=6{goto s
}
N= *_i32(a,uint32(l1)+8)
O= *_i32(a,uint32(l1)+32)
Fn12277(m,b,l0+N,O,l1,l0)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return 0
t:if n!=10{goto e
}
B= *_i32(a,uint32(k))
W= *_i32(a,uint32(B)+24)
if W==0{goto e
}
X=Fn12087(m,B)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto e
}
Z=int32(*_u8(a,uint32(l1)+27))
if Z&6==0{goto b
}
aa= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aa)+8)=0
goto b
e:h=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b))=h
ac=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if ac!=2{c=b
goto c
}
ad= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ad+1
Fn13870(m,8192,9041323,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(h))
C=af-1
*_i32(a,uint32(h))=C
if C!=0{c=b
goto c
}
Fn13315(m,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto d
o:q=i
goto g
p:r= *_i32(a,uint32(d))
ar= *_i32(a,uint32(r)+24)
if ar!=0{goto u
}
E=r+8
aw=int32(*_u8(a,uint32(r)+17))
if aw==0{e=E
goto h
}
s=E
goto q
u:as= *_i32(a,uint32(l0)+12)
at= *_i32(a,uint32(as)+4)
au=Fn12092(m,d,p,1,int32(uint32(at)>>31),f+12)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
l=au
goto i
r:Fn13802(m,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
goto b
}
func Fn12549(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ag,ah,ai,d,aj,e,ak,o,r,D,E,F,i,g,al,G int32
var am,an,ao,ap,c,H,f,s,p,aq,t,u,j,I,v,J int32
var K,L,w,ar,N,O,P,as,h,at,au,av,aw,ax,ay,az int32
var aA,aB,Q,aC,aD,aE,k,aF,aG,aH,aI,aJ,aK,x,R,aL int32
var aM,y,S,T,U,aN,V,W,aO,aP,X,aQ,aR,aS,aT,aU int32
var aV,z,aW,Y,aX,Z,aY,aZ,a0 int32
var aa,A,ab,B,q,a1,a2,l,ac,a3,n,ad int64
var b,ae,C,af float64
_,_,_=at,aF,aT
ag=m.G0
ah=m.G4
if ag-ah<65536{goto m
}
ai=m.G0
d=ai-32
m.G0=d
*_i32(a,uint32(l0))=l1
aj= *_i32(a,uint32(l1)+8)
e=l0+aj
ak= *_i32(a,uint32(l1)+4)
o=l0+ak
r=int32(*_u8(a,uint32(o)+8))
if r!=7{goto n
}
i=o
o:g= *_i32(a,uint32(i))
al= *_i32(a,uint32(g))
if uint32(al)<2{goto p
}
G=Fn13279(m,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(i)+8)=775
*_i32(a,uint32(i))=G
an=int32(*_u8(a,uint32(g)+4))
if an&64!=0{c=G
goto g
}
ao= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ao-1
ap= *_i32(a,uint32(i))
c=ap
g:H=int32(*_u8(a,uint32(e)+8))
if H!=6{goto q
}
f= *_i32(a,uint32(e))
s=int32(*_i8(a,uint32(f)+20))
if 57<s{k=f
goto c
}
p= *_i32(a,uint32(f)+16)
if s<=47{goto r
}
s:t=f+20
u=d+24
j=0
I=int32(*_u8(a,uint32(t)))
v=base.B2i32(I==45)
J=t+v
aa=int64(*_i8(a,uint32(J)))
if base.B2i32(1<uint32(p))&base.B2i32(aa==48)!=0{h=j
goto d
}
if 19<p-v{h=j
goto d
}
A=aa-48
*_i64(a,uint32(u))=A
if I==45{goto t
}
K=1
u:if p!=K{goto v
}
q=A
w:as=int32(*_u8(a,uint32(t)))
if as==45{goto x
}
if q<0{h=j
goto d
}
y:h=1
d:if h==0{k=f
goto c
}
a1= *_i64(a,uint32(d)+24)
at=Fn13312(m,c,a1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:aV= *_i32(a,uint32(l1)+8)
z=l0+aV
aW=int32(*_u8(a,uint32(z)+9))
if aW==0{goto h
}
Y= *_i32(a,uint32(z))
aX= *_i32(a,uint32(Y))
Z=aX-1
*_i32(a,uint32(Y))=Z
if Z!=0{goto h
}
aY= *_i32(a,uint32(z))
Fn13802(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
h:a0= *_i32(a,uint32(l0))
m.G0=d+32
return a0+28
m:base.Wasm_trap_unreachable()
for{}
i:aT=Fn13312(m,c,ad)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
e: *_i64(a,uint32(d)+24)=n
ad=n
goto i
j:if x==0{goto z
}
y=x
S=R
A:T=y&255
if T!=8{goto B
}
X= *_i32(a,uint32(S))
aQ= *_i32(a,uint32(X)+20)
aR= *_i32(a,uint32(aQ)+52)
m.T0[aR].(func(*base.Module,int32,int32))(m,X,e)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
n:if r!=10{x=r
R=o
goto j
}
D= *_i32(a,uint32(o))
E=D+8
F=int32(*_u8(a,uint32(D)+16))
if F!=7{x=F
R=E
goto j
}
i=E
goto o
p:c=g
goto g
a:return 0
C:Fn12545(m,e)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
D:aH= *_i32(a,uint32(e))
ac= *_i64(a,uint32(aH)+8)
*_i64(a,uint32(d)+8)=ac
*_i64(a,uint32(d))=ac
Fn13870(m,2,9531794,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(e))
a3= *_i64(a,uint32(aJ)+8)
n=a3
goto e
E:n=1
goto e
F:n=0
goto e
c:aF=Fn13309(m,c,k)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto b
G:aE= *(*int32)(unsafe.Add(a,_consts[9]))
k=aE
goto c
H:av=int32(*_u8(a,uint32(c)+4))
if av&64==0{goto I
}
J:b= *_f64(a,uint32(e))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(b)<<1){goto K
}
if base.F64_lt(b,float64(-9.223372036854776e+18))|base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto L
}
l=base.I64_trunc_sat_f64_s(b)
k:if base.F64_lt(b,float64(-9.223372036854776e+18))!=0{goto f
}
if base.F64_ge(b,float64(9.223372036854776e+18))!=0{goto f
}
if base.F64_eq(b,base.F64_convert_i64_s(l))!=0{goto f
}
Fn13652(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f: *_i64(a,uint32(d)+24)=l
aA=int32(*_u8(a,uint32(c)+4))
if aA&64!=0{goto l
}
aB= *_i32(a,uint32(c))
Q=aB-1
*_i32(a,uint32(c))=Q
if Q!=0{goto l
}
Fn13315(m,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
M:a2= *_i64(a,uint32(e))
n=a2
goto e
q:switch H-1{case 0:goto G
case 1:goto F
case 2:goto E
case 3:goto M
case 4:goto H
default:goto C
case 8:goto D
}
r:if s!=45{k=f
goto c
}
aq=int32(*_u8(a,uint32(f)+21))
if uint32((aq-58)&255)<246{k=f
goto c
}
goto s
t:K=2
goto u
v:L=v^ -1+p
ab=A
w=J+1
N:ar=int32(*_u8(a,uint32(w)))
N=ar-48
if 9<uint32(N&255){h=j
goto d
}
B=ab*10+base.I64_extend_i32_u(N)&255
*_i64(a,uint32(u))=B
O=1
P=L-O
if P!=0{L=P
ab=B
w=w+O
goto N
}
q=B
goto w
x:if q-1<0{h=j
goto d
}
*_i64(a,uint32(u))=0-q
goto y
I:aw= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aw+1
goto J
K:Fn13653(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
l=0
goto k
L:Fn13653(m,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
ae=float64(1.8446744073709552e+19)
C=base.F64_copysign(base.F64_sub(b,base.F64_mul(base.F64_trunc(base.F64_mul(b,float64(5.421010862427522e-20))),ae)),b)
if base.F64_lt(C,float64(0))!=0{goto O
}
af=C
P:l=base.I64_trunc_sat_f64_u(af)
goto k
O:af=base.F64_add(C,ae)
goto P
l:aD= *(*int32)(unsafe.Add(a,_consts[1]))
if aD==0{ad=l
goto i
}
goto b
z:Fn12084(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=int32(*(*uint8)(unsafe.Add(a,_consts[155])))
y=aM
S=28089048
goto A
B:if T==6{goto Q
}
V=y&255
if 3<=uint32(V){goto R
}
if V!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto b
Q:U=0
Fn13876(m,U,8541829,U)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
R:W=0
Fn13876(m,W,8955043,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
goto b
}
func Fn12820(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,aH,A,R,S,aI,T,b,U,V,aJ,g,B,W,h,aK int32
var X,aL,aM,C,aN,Y,D,aO,i,n,Z,aP,c,E,o,aQ int32
var aa,F,ab,ac,j,aR,aS,aT,aU,aV,aW,p,aX,aY,ad,aZ int32
var ae,af,a0,ag,a1,d,a2,q,a3,ah,a4,G,H,ai,aj,ak int32
var r,al,s,am,an,t,a5,a6,ao,a7,ap,aq,a8,ar,a9,e int32
var ba,u,bb,as,bc,I,J,at,au,av,v,aw,w,ax,K,k int32
var bd,be,bf,ay,l,L,bg,bh,N,bi,bj,az,aA,f,bk,x int32
var bl,aB,bm,O,P,aC,aD,aE,y,aF,z,aG,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz int32
var bA int64
Q= *_i32(a,uint32(l0)+12)
aH= *_i32(a,uint32(l1)+4)
A=l0+aH
R=int32(*_u8(a,uint32(A)+8))
if R==12{goto p
}
T=R
b=A
q:U= *_i32(a,uint32(Q)+28)
V=T&255
if V==10{goto r
}
g=b
s:B=U-12
W= *_i32(a,uint32(B))
if int32(uint32(W)>>(uint(V)%32))&1!=0{goto t
}
if b==g{goto u
}
h= *_i32(a,uint32(b))
aK=int32(*_u8(a,uint32(Q)+5))
if aK&16!=0{goto v
}
X= *_i32(a,uint32(h))
if X==1{goto w
}
*_i32(a,uint32(h))=X-1
C= *_i32(a,uint32(g))
aN= *_i32(a,uint32(g)+4)
Y= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+8)=Y
*_i32(a,uint32(b)+4)=aN
*_i32(a,uint32(b))=C
D=0
if Y&65280==D{i=b
n=D
goto d
}
aO= *_i32(a,uint32(C))
*_i32(a,uint32(C))=aO+1
i=b
n=D
d:Z= *_i32(a,uint32(B))
aP=int32(*_u8(a,uint32(i)+8))
if int32(uint32(Z)>>(uint(aP)%32))&1==0{c=i
E=n
o=Z
goto k
}
return l1+28
p:S= *_i32(a,uint32(A))
aI=int32(*_u8(a,uint32(S)+8))
T=aI
b=S
goto q
r:aJ= *_i32(a,uint32(b))
g=aJ+8
goto s
t:return l1+28
k: *_i32(a,uint32(l0))=l1
if o&29360128==0{goto c
}
aQ=int32(*_u8(a,uint32(c)+8))
if aQ!=8{goto c
}
aa=U-16
if o&4194304!=0{goto x
}
t= *_i32(a,uint32(aa))
a5=int32(*_u8(a,uint32(t)+4))
if a5&32!=0{goto y
}
ar=Fn12035(m,t,388)
a=m.M
a9=m.ExcPending
if a9!=0{goto b
}
if ar==0{goto c
}
e=ar
l:ba= *_i32(a,uint32(c))
u= *_i32(a,uint32(ba)+16)
if u==e{goto a
}
bb=int32(*_u8(a,uint32(e)+16))
if bb&1!=0{goto z
}
av=u
A:v= *_i32(a,uint32(av)+8)
aw=base.B2i32(v==e)
if v==e{w=aw
goto e
}
if v!=0{av=v
goto A
}
w=aw
e:ax=w
B:if ax!=0{goto a
}
c:K= *_i32(a,uint32(B))
if K&4096!=0{goto C
}
D:if K&32768==0{goto f
}
bf=int32(*_u8(a,uint32(c)+8))
if bf!=8{goto f
}
ay= *(*int32)(unsafe.Add(a,_consts[76]))
if ay==0{goto g
}
l=ay
E:L= *_i32(a,uint32(l)+16)
bg=int32(*_u8(a,uint32(l)+24))
if bg==8{goto F
}
if L!=0{aA=L
goto G
}
N= *_i32(a,uint32(l)+12)
if N!=0{goto H
}
I:az= *_i32(a,uint32(l)+32)
if az!=0{l=az
goto E
}
g:aA=0
G:f=aA
J:if f==0{goto f
}
bk= *_i32(a,uint32(c))
x= *_i32(a,uint32(bk)+16)
if x==f{goto a
}
bl=int32(*_u8(a,uint32(f)+16))
if bl&1!=0{goto K
}
aE=x
L:y= *_i32(a,uint32(aE)+8)
aF=base.B2i32(y==f)
if y==f{z=aF
goto h
}
if y!=0{aE=y
goto L
}
z=aF
h:aG=z
M:if aG!=0{goto a
}
f:if E!=0{goto N
}
m:bo= *(*int32)(unsafe.Add(a,_consts[76]))
bp= *_i32(a,uint32(bo)+12)
bq= *_i32(a,uint32(bp)+4)
br=Fn12049(m,K,c,int32(uint32(bq)>>31),0)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
if br!=0{goto a
}
n:bx= *_i32(a,uint32(l0)+12)
Fn12063(m,bx,c)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
bz= *_i32(a,uint32(l0))
return bz
u:c=g
E=0
o=W
goto k
v:i=g
n=h
goto d
w:bA= *_i64(a,uint32(h)+8)
aL= *_i32(a,uint32(h)+16)
*_i32(a,uint32(b)+8)=aL
*_i64(a,uint32(b))=bA
Fn11458(m,h)
a=m.M
aM=m.ExcPending
if aM==0{i=b
n=0
goto d
}
b:return 0
a:return l1+28
O:bt= *_i32(a,uint32(c))
bu= *_i32(a,uint32(bt)+16)
bv=Fn12061(m,F,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
if bv==0{goto n
}
goto a
x:F= *_i32(a,uint32(aa))
if o&524288!=0{goto O
}
ab= *_i32(a,uint32(F))
if ab==0{goto c
}
ac=F+4
j=ac
P:aR=int32(*_u8(a,uint32(j+6)))
if aR&8!=0{goto Q
}
p= *_i32(a,uint32(j))
aX=int32(*_u8(a,uint32(p)+4))
if aX&32!=0{goto R
}
ag=Fn12035(m,p,388)
a=m.M
a1=m.ExcPending
if a1!=0{goto b
}
if ag==0{goto i
}
d=ag
o:a2= *_i32(a,uint32(c))
q= *_i32(a,uint32(a2)+16)
if q==d{goto a
}
a3=int32(*_u8(a,uint32(d)+16))
if a3&1!=0{goto S
}
ak=q
T:r= *_i32(a,uint32(ak)+8)
al=base.B2i32(r==d)
if r==d{s=al
goto j
}
if r!=0{ak=r
goto T
}
s=al
j:am=s
U:if am!=0{goto a
}
i:an=j+8
if uint32(an)<uint32(ac+ab<<3){j=an
goto P
}
goto c
Q:aS= *_i32(a,uint32(j))
aT= *_i32(a,uint32(c))
aU= *_i32(a,uint32(aT)+16)
aV=Fn12061(m,aS,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
if aV==0{goto i
}
goto a
R:aY= *(*int32)(unsafe.Add(a,_consts[156]))
ad= *_i32(a,uint32(p))
if uint32(int32(uint32(ad-1)>>2))<uint32(aY){goto V
}
W:af=Fn12027(m,p,0,128)
a=m.M
a0=m.ExcPending
if a0!=0{goto b
}
if af!=0{d=af
goto o
}
goto i
V:aZ= *(*int32)(unsafe.Add(a,_consts[6]))
ae= *_i32(a,uint32(aZ+ad))
if ae!=0{d=ae
goto o
}
goto W
S:ah= *_i32(a,uint32(q)+312)
if ah==0{goto X
}
a4= *_i32(a,uint32(q)+328)
G=a4
H=ah-1
Y:ai= *_i32(a,uint32(G))
aj=base.B2i32(ai==d)
if ai==d{s=aj
goto j
}
if H!=0{G=G+4
H=H-1
goto Y
}
s=aj
goto j
X:am=0
goto U
y:a6= *(*int32)(unsafe.Add(a,_consts[156]))
ao= *_i32(a,uint32(t))
if uint32(int32(uint32(ao-1)>>2))<uint32(a6){goto Z
}
aa:aq=Fn12027(m,t,0,128)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
if aq!=0{e=aq
goto l
}
goto c
Z:a7= *(*int32)(unsafe.Add(a,_consts[6]))
ap= *_i32(a,uint32(a7+ao))
if ap!=0{e=ap
goto l
}
goto aa
z:as= *_i32(a,uint32(u)+312)
if as==0{goto ab
}
bc= *_i32(a,uint32(u)+328)
I=bc
J=as-1
ac:at= *_i32(a,uint32(I))
au=base.B2i32(at==e)
if at==e{w=au
goto e
}
if J!=0{I=I+4
J=J-1
goto ac
}
w=au
goto e
ab:ax=0
goto B
C:k=0
bd=Fn11607(m,c,k,k,k,k,k)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd!=0{goto a
}
goto D
F:bh= *_i32(a,uint32(L)+16)
f=bh
goto J
H:bi=int32(*_u8(a,uint32(N)))
if bi!=1{goto g
}
bj= *_i32(a,uint32(N)+12)
if bj!=0{goto g
}
goto I
K:aB= *_i32(a,uint32(x)+312)
if aB==0{goto ad
}
bm= *_i32(a,uint32(x)+328)
O=bm
P=aB-1
ae:aC= *_i32(a,uint32(O))
aD=base.B2i32(aC==f)
if aC==f{z=aD
goto h
}
if P!=0{O=O+4
P=P-1
goto ae
}
z=aD
goto h
ad:aG=0
goto M
N:bn= *_i32(a,uint32(E)+24)
if bn!=0{goto n
}
goto m
goto m
}
func Fn12832(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var W,X,Y,o,i,t,u,p,Z,B,k,aa,g,b,ab,C int32
var l,f,ac,ad,ae,D,af,E,c,ag,q,F,ah,G,ai,aj int32
var ak,al,d,am,an,ao,ap,H,aq,v,ar,as,I,at,au,av int32
var J,aw,ax,ay,K,az,aA,aB,w,aC,r,aD,aE,L,aF,aG int32
var N,x,aH,aI,O,aJ,P,aK,Q,aL,s,y,aM,j,R,z int32
var aN,S,aO,T,U,V,A,aP,h,n,aQ,e int32
W=m.G0
X=m.G4
if W-X<65536{goto j
}
Y=m.G0
o=Y-16
m.G0=o
i=l0+20
t= *_i32(a,uint32(l0)+16)
u=0
if t==u{k=u
goto c
}
p=t
k:Z=int32(*_u8(a,uint32(p+(i-1))))
if 58!=Z{goto l
}
k=i+p-1
c:if uint32(k)<=uint32(i){goto d
}
aa=int32(*_u8(a,uint32(k-1)))
if aa!=58{goto d
}
g=k+(i^ -1)
b=Fn11462(m,(g+28)&-8)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
C=b+20
if g!=0{goto m
}
n:l=0
*_u8(a,uint32(C+g))=uint8(l)
f=Fn12039(m,b,l,512)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if f==0{goto o
}
E=t-g
c=Fn11462(m,(E+26)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q=E-2
*_i32(a,uint32(c)+16)=q
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
F=c+20
if q!=0{goto p
}
q:ah=0
*_u8(a,uint32(q+F))=uint8(ah)
G= *_i32(a,uint32(f)+300)
if G!=0{goto r
}
ak=Fn13580(m,f,c,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=ak
s:if d==0{goto t
}
au=int32(*_u8(a,uint32(b)+4))
if au&64!=0{goto e
}
av= *_i32(a,uint32(b))
J=av-1
*_i32(a,uint32(b))=J
if J!=0{goto e
}
Fn11415(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
e:ax=int32(*_u8(a,uint32(c)+4))
if ax&64!=0{goto f
}
ay= *_i32(a,uint32(c))
K=ay-1
*_i32(a,uint32(c))=K
if K!=0{goto f
}
Fn11415(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
f:aA=int32(*_u8(a,uint32(d)+4))
if aA&16==0{goto u
}
N=int32(*_u8(a,uint32(d)))
if N!=2{j=d
R=N
z=f
goto v
}
x= *_i32(a,uint32(d)+36)
if x&1!=0{goto w
}
O=x
x:if O!=0{s=d
y=f
goto g
}
Fn12102(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
s=d
y=f
g:aM=int32(*_u8(a,uint32(s)))
j=s
R=aM
z=y
v:aN= *_i32(a,uint32(j)+44)
S=l1+aN+3
if R&255!=1{goto y
}
V=S
z:A=V<<4
aP= *(*int32)(unsafe.Add(a,_consts[141]))
h= *(*int32)(unsafe.Add(a,_consts[140]))
if uint32(aP-h)<uint32(A){goto A
}
*(*int32)(unsafe.Add(a,_consts[140]))=h+A
*_i32(a,uint32(h)+12)=j
*_i32(a,uint32(h)+28)=l1
*_i32(a,uint32(h)+24)=33554432
*_i32(a,uint32(h)+16)=z
e=h
b:m.G0=o+16
return e
j:base.Wasm_trap_unreachable()
for{}
d:P=Fn12100(m,l0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if P!=0{s=P
y=0
goto g
}
*_i32(a,uint32(o))=l0
Q=0
Fn13876(m,Q,9557515,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
e=Q
goto b
l:B=p-1
if B!=0{p=B
goto k
}
k=u
goto c
a:return 0
m:base.MemoryCopy(m,C,i,g)
goto n
o:ad=int32(*_u8(a,uint32(b)+4))
if ad&64!=0{e=l
goto b
}
ae= *_i32(a,uint32(b))
D=ae-1
*_i32(a,uint32(b))=D
if D!=0{e=l
goto b
}
Fn11415(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=l
goto b
p:base.MemoryCopy(m,F,i+g+2,q)
goto q
r:ai=m.T0[G].(func(*base.Module,int32,int32)int32)(m,f,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d=ai
goto s
t:am= *(*int32)(unsafe.Add(a,_consts[1]))
if am==0{goto B
}
C:ao=int32(*_u8(a,uint32(b)+4))
if ao&64!=0{goto h
}
ap= *_i32(a,uint32(b))
H=ap-1
*_i32(a,uint32(b))=H
if H!=0{goto h
}
Fn11415(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
h:v=0
ar=int32(*_u8(a,uint32(c)+4))
if ar&64!=0{e=v
goto b
}
as= *_i32(a,uint32(c))
I=as-1
*_i32(a,uint32(c))=I
if I!=0{e=v
goto b
}
Fn11415(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=v
goto b
B:Fn12076(m,f,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto C
u:Fn12077(m,d)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
w=0
aC=int32(*_u8(a,uint32(d)+6))
if aC&4==w{e=w
goto b
}
r= *_i32(a,uint32(d)+8)
aD=int32(*_u8(a,uint32(r)+4))
if aD&64!=0{goto i
}
aE= *_i32(a,uint32(r))
L=aE-1
*_i32(a,uint32(r))=L
if L!=0{goto i
}
Fn11415(m,r)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
i:Fn13573(m,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e=w
goto b
w:aH= *(*int32)(unsafe.Add(a,_consts[6]))
aI= *_i32(a,uint32(aH+x))
O=aI
goto x
y:aO= *_i32(a,uint32(j)+60)
T= *_i32(a,uint32(j)+20)
if uint32(T)<uint32(l1){goto D
}
U=l1
E:V=aO+S-U
goto z
D:U=T
goto E
A:n=Fn12045(m,A)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(n)+28)=l1
*_i32(a,uint32(n)+24)=33816576
*_i32(a,uint32(n)+16)=z
*_i32(a,uint32(n)+12)=j
e=n
goto b
}
func Fn13041(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aN,g,R,S,h,z,T,aO,aP,aQ,aR,U,aS,V,W,X int32
var l,A,aT,B,C,c,D,E,Y,Z,j,aU,aV,aW,aX,aY int32
var aZ,n,a0,a1,aa,a2,ab,ac,a3,ad,a4,d,a5,o,a6,ae int32
var a7,F,G,af,ag,ah,p,ai,q,aj,ak,r,a8,a9,al,ba int32
var am,an,bb,ao,bc,e,bd,s,be,ap,bf,H,I,aq,ar,as int32
var t,at,u,au,J,v,bg,bh,bi,av,k,K,bj,bk,L,bl int32
var bm,aw,ax,f,bn,w,bo,ay,bp,N,O,az,aA,aB,x,aC int32
var y,aD,bq,P,br,aE,aF,bs,Q,bt,bu,bv,bw,bx,by,i int32
var bz,aG,aH,bA,aI,aJ,bB,bC,bD,aK,b,bE,aL,bF,aM,bG int32
var bH int32
var bI int64
aN=m.G0
g=aN-16
m.G0=g
*_i32(a,uint32(l0))=l1
R= *_i32(a,uint32(l1)+8)
S=int32(*_u8(a,uint32(l1)+26))
if base.B2i32(S&6==0)&base.B2i32(S==1)!=0{goto o
}
h=l0+R
p:z=int32(*_u8(a,uint32(h)+8))
T= *_i32(a,uint32(l1)+16)
if z==T&255{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[157]))
aP= *_i32(a,uint32(aO)+16)
aQ= *_i32(a,uint32(l1)+4)
aR= *_i32(a,uint32(aQ)+12)
U= *_i32(a,uint32(aP+aR<<5))
aS= *_i32(a,uint32(U)+28)
V=int32(uint32(T)>>16)
W=aS+V*20
X=W-12
l= *_i32(a,uint32(X))
if z==10{goto q
}
B=z
C=0
c=h
r:if int32(uint32(l)>>(uint(B)%32))&1!=0{goto a
}
D=W-16
if l&29360128==0{goto d
}
if B&255!=8{goto d
}
if l&4194304!=0{goto s
}
r= *_i32(a,uint32(D))
a8=int32(*_u8(a,uint32(r)+4))
if a8&32!=0{goto t
}
ao=Fn12035(m,r,388)
a=m.M
bc=m.ExcPending
if bc!=0{goto c
}
if ao==0{goto d
}
e=ao
l:bd= *_i32(a,uint32(c))
s= *_i32(a,uint32(bd)+16)
if s==e{goto a
}
be=int32(*_u8(a,uint32(e)+16))
if be&1!=0{goto u
}
as=s
v:t= *_i32(a,uint32(as)+8)
at=base.B2i32(t==e)
if t==e{u=at
goto e
}
if t!=0{as=t
goto v
}
u=at
e:au=u
w:if au!=0{goto a
}
d:J= *_i32(a,uint32(X))
if J&4096!=0{goto x
}
y:if J&32768==0{goto f
}
bi=int32(*_u8(a,uint32(c)+8))
if bi!=8{goto f
}
av= *(*int32)(unsafe.Add(a,_consts[76]))
if av==0{goto g
}
k=av
z:K= *_i32(a,uint32(k)+16)
bj=int32(*_u8(a,uint32(k)+24))
if bj==8{goto A
}
if K!=0{ax=K
goto B
}
L= *_i32(a,uint32(k)+12)
if L!=0{goto C
}
D:aw= *_i32(a,uint32(k)+32)
if aw!=0{k=aw
goto z
}
g:ax=0
B:f=ax
E:if f==0{goto f
}
bn= *_i32(a,uint32(c))
w= *_i32(a,uint32(bn)+16)
if w==f{goto a
}
bo=int32(*_u8(a,uint32(f)+16))
if bo&1!=0{goto F
}
aB=w
G:x= *_i32(a,uint32(aB)+8)
aC=base.B2i32(x==f)
if x==f{y=aC
goto h
}
if x!=0{aB=x
goto G
}
y=aC
h:aD=y
H:if aD!=0{goto a
}
f:if C!=0{goto I
}
J:P=0
br= *(*int32)(unsafe.Add(a,_consts[76]))
aE= *_i32(a,uint32(br)+32)
if aE==P{Q=P
goto m
}
aF= *_i32(a,uint32(aE)+12)
if aF==0{Q=P
goto m
}
bs= *_i32(a,uint32(aF)+4)
Q=int32(uint32(bs)>>31)
m:bt=Fn12049(m,J,c,Q,1)
a=m.M
bu=m.ExcPending
if bu!=0{goto c
}
if bt==0{goto i
}
a:bH= *_i32(a,uint32(l0))
m.G0=g+16
return bH+28
o:h=R
goto p
q:A= *_i32(a,uint32(h))
aT=int32(*_u8(a,uint32(A)+16))
B=aT
C=A
c=A+8
goto r
i:bI= *_i64(a,uint32(D))
*_i64(a,uint32(g)+8)=bI
i=Fn11835(m,g+8)
a=m.M
bz=m.ExcPending
if bz!=0{goto c
}
aG=int32(*_u8(a,uint32(h)+8))
if aG==10{goto K
}
aI=h
aJ=aG
L:switch aJ&255-2{case 0:goto M
case 1:goto N
case 2:goto O
case 3:goto P
case 4:goto Q
case 5:goto R
case 6:goto S
case 7:goto T
case 8,9,13,15:goto U
case 10:goto V
case 11:goto W
case 12:goto X
case 14:goto Y
case 16:goto Z
case 17:goto aa
default:aK=8793884
}
ab:b=aK
b: *_i32(a,uint32(g)+4)=b
*_i32(a,uint32(g))=i
Fn11515(m,U,V,8757278,g)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
aL= *_i32(a,uint32(i)+4)
if aL&64!=0{goto a
}
bF= *_i32(a,uint32(i))
aM=bF-1
*_i32(a,uint32(i))=aM
if aM!=0{goto a
}
if aL&128!=0{goto ac
}
Fn11415(m,i)
a=m.M
bG=m.ExcPending
if bG!=0{goto c
}
goto a
ad:bv= *_i32(a,uint32(c))
bw= *_i32(a,uint32(bv)+16)
bx=Fn12061(m,E,bw)
a=m.M
by=m.ExcPending
if by!=0{goto c
}
if bx!=0{goto a
}
goto i
s:E= *_i32(a,uint32(D))
if l&524288!=0{goto ad
}
Y= *_i32(a,uint32(E))
if Y==0{goto d
}
Z=E+4
j=Z
ae:aU=int32(*_u8(a,uint32(j+6)))
if aU&8!=0{goto af
}
n= *_i32(a,uint32(j))
a0=int32(*_u8(a,uint32(n)+4))
if a0&32!=0{goto ag
}
ad=Fn12035(m,n,388)
a=m.M
a4=m.ExcPending
if a4!=0{goto c
}
if ad==0{goto j
}
d=ad
n:a5= *_i32(a,uint32(c))
o= *_i32(a,uint32(a5)+16)
if o==d{goto a
}
a6=int32(*_u8(a,uint32(d)+16))
if a6&1!=0{goto ah
}
ah=o
ai:p= *_i32(a,uint32(ah)+8)
ai=base.B2i32(p==d)
if p==d{q=ai
goto k
}
if p!=0{ah=p
goto ai
}
q=ai
k:aj=q
aj:if aj!=0{goto a
}
j:ak=j+8
if uint32(ak)<uint32(Z+Y<<3){j=ak
goto ae
}
goto d
af:aV= *_i32(a,uint32(j))
aW= *_i32(a,uint32(c))
aX= *_i32(a,uint32(aW)+16)
aY=Fn12061(m,aV,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto c
}
if aY==0{goto j
}
goto a
c:return 0
ag:a1= *(*int32)(unsafe.Add(a,_consts[156]))
aa= *_i32(a,uint32(n))
if uint32(int32(uint32(aa-1)>>2))<uint32(a1){goto ak
}
al:ac=Fn12027(m,n,0,128)
a=m.M
a3=m.ExcPending
if a3!=0{goto c
}
if ac!=0{d=ac
goto n
}
goto j
ak:a2= *(*int32)(unsafe.Add(a,_consts[6]))
ab= *_i32(a,uint32(a2+aa))
if ab!=0{d=ab
goto n
}
goto al
ah:ae= *_i32(a,uint32(o)+312)
if ae==0{goto am
}
a7= *_i32(a,uint32(o)+328)
F=a7
G=ae-1
an:af= *_i32(a,uint32(F))
ag=base.B2i32(af==d)
if af==d{q=ag
goto k
}
if G!=0{F=F+4
G=G-1
goto an
}
q=ag
goto k
am:aj=0
goto aj
t:a9= *(*int32)(unsafe.Add(a,_consts[156]))
al= *_i32(a,uint32(r))
if uint32(int32(uint32(al-1)>>2))<uint32(a9){goto ao
}
ap:an=Fn12027(m,r,0,128)
a=m.M
bb=m.ExcPending
if bb!=0{goto c
}
if an!=0{e=an
goto l
}
goto d
ao:ba= *(*int32)(unsafe.Add(a,_consts[6]))
am= *_i32(a,uint32(ba+al))
if am!=0{e=am
goto l
}
goto ap
u:ap= *_i32(a,uint32(s)+312)
if ap==0{goto aq
}
bf= *_i32(a,uint32(s)+328)
H=bf
I=ap-1
ar:aq= *_i32(a,uint32(H))
ar=base.B2i32(aq==e)
if aq==e{u=ar
goto e
}
if I!=0{H=H+4
I=I-1
goto ar
}
u=ar
goto e
aq:au=0
goto w
x:v=0
bg=Fn11607(m,c,v,2,v,v,v)
a=m.M
bh=m.ExcPending
if bh!=0{goto c
}
if bg!=0{goto a
}
goto y
A:bk= *_i32(a,uint32(K)+16)
f=bk
goto E
C:bl=int32(*_u8(a,uint32(L)))
if bl!=1{goto g
}
bm= *_i32(a,uint32(L)+12)
if bm!=0{goto g
}
goto D
F:ay= *_i32(a,uint32(w)+312)
if ay==0{goto as
}
bp= *_i32(a,uint32(w)+328)
N=bp
O=ay-1
at:az= *_i32(a,uint32(N))
aA=base.B2i32(az==f)
if az==f{y=aA
goto h
}
if O!=0{N=N+4
O=O-1
goto at
}
y=aA
goto h
as:aD=0
goto H
I:bq= *_i32(a,uint32(C)+24)
if bq!=0{goto i
}
goto J
Z:aK=8787396
goto ab
N:b=8879606
goto b
M:b=8905609
goto b
U:base.Wasm_trap_unreachable()
for{}
aa:b=8524527
goto b
Y:b=9023364
goto b
X:b=9017202
goto b
R:b=8423666
goto b
W:b=8952703
goto b
V:b=8952984
goto b
T:b=8987399
goto b
Q:b=8850815
goto b
P:b=8524692
goto b
O:b=8482294
goto b
S:bB= *_i32(a,uint32(aI))
bC= *_i32(a,uint32(bB)+16)
bD= *_i32(a,uint32(bC)+4)
b=bD+20
goto b
K:aH= *_i32(a,uint32(h))
bA=int32(*_u8(a,uint32(aH)+16))
aI=aH+8
aJ=bA
goto L
ac:Fn38023(m,i)
a=m.M
goto a
}
func Fn13672(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var K,L,N,e,o,O,P,b,Q,R,c,p,S,q,h,r int32
var n,T,U,V,s,W,t,X,Y,Z,aa,ab,u,ac,ad,ae int32
var af,ag,v,w,ah,ai,x,aj,ak,al,am,an,y,ao,i,j int32
var k,f,ap,z,aq,g,A,ar,as,at,au,B,C,av,l,D int32
var aw,E,F,ax,G,ay,H,az,aA,d int32
var aB,aC,aD,aE,I,aF,aG,J int64
K=m.G0
L=m.G4
if K-L<65536{goto k
}
N=m.G0
e=N-16
m.G0=e
o=int32(*_u8(a,uint32(l1)+8))
if o!=4{goto l
}
P=int32(*_u8(a,uint32(l2)+8))
if P!=4{b=l1
goto c
}
aB= *_i64(a,uint32(l2))
aC= *_i64(a,uint32(l1))
*_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=aB|aC
d:d=0
b:m.G0=e+16
return d
k:base.Wasm_trap_unreachable()
for{}
c:Q=int32(*_u8(a,uint32(l2)+8))
if Q==10{goto m
}
c=l2
n:p=int32(*_u8(a,uint32(b)+8))
switch p-4{case 0:goto o
default:case 2:goto p
}
if p!=8{goto e
}
aa= *_i32(a,uint32(b))
ab= *_i32(a,uint32(aa)+20)
u= *_i32(a,uint32(ab)+92)
if u==0{goto e
}
ac=m.T0[u].(func(*base.Module,int32,int32,int32,int32)int32)(m,9,l0,b,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{d=0
goto b
}
e:aD=Fn13639(m,b,e+15)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(e)+15))
if af!=1{I=aD
goto i
}
Fn13659(m,8390833,b,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
v= -1
if l0==b{d=v
goto b
}
*_i32(a,uint32(l0)+8)=0
d=v
goto b
l:if o!=10{b=l1
goto c
}
O= *_i32(a,uint32(l1))
b=O+8
goto c
m:R= *_i32(a,uint32(l2))
c=R+8
goto n
f:f=Fn11462(m,(j+28)&-8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(f)+16)=j
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
z= *_i32(a,uint32(k))
aq= *_i32(a,uint32(z)+16)
if aq!=0{goto q
}
l=0
r:D= *_i32(a,uint32(i))
aw= *_i32(a,uint32(D)+16)
E=aw-l+1
if E!=0{goto s
}
t:if l0!=b{goto g
}
ax=int32(*_u8(a,uint32(l0)+9))
if ax==0{goto g
}
G= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(G))
H=ay-1
*_i32(a,uint32(G))=H
if H!=0{goto g
}
az= *_i32(a,uint32(l0))
Fn11415(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
g: *_i32(a,uint32(l0)+8)=262
*_i32(a,uint32(l0))=f
goto d
i:w=int32(*_u8(a,uint32(c)+8))
if w!=4{goto u
}
aG= *_i64(a,uint32(c))
J=aG
v:if l0==b{goto w
}
x: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=I|J
goto d
o:aE= *_i64(a,uint32(b))
I=aE
goto i
p:S=int32(*_u8(a,uint32(c)+8))
if S!=6{goto e
}
q= *_i32(a,uint32(b))
h= *_i32(a,uint32(q)+16)
r= *_i32(a,uint32(c))
n= *_i32(a,uint32(r)+16)
if uint32(h)<uint32(n){goto y
}
if h!=1{goto z
}
if n!=1{i=b
j=h
k=c
goto f
}
T=int32(*_u8(a,uint32(r)+20))
U=int32(*_u8(a,uint32(q)+20))
if l0!=b{goto h
}
V=int32(*_u8(a,uint32(l0)+9))
if V==0{goto h
}
s= *_i32(a,uint32(l0))
W= *_i32(a,uint32(s))
t=W-1
*_i32(a,uint32(s))=t
if t!=0{goto h
}
X= *_i32(a,uint32(l0))
Fn11415(m,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
h:Z= *_i32(a,uint32((T|U)&255<<2)+uint32(_consts[158]))
*_i32(a,uint32(l0)+8)=6
*_i32(a,uint32(l0))=Z
goto d
y:i=c
j=n
k=b
goto f
z:i=b
j=h
k=c
goto f
a:return 0
u:if w!=8{goto j
}
ah= *_i32(a,uint32(c))
ai= *_i32(a,uint32(ah)+20)
x= *_i32(a,uint32(ai)+92)
if x==0{goto j
}
aj=m.T0[x].(func(*base.Module,int32,int32,int32,int32)int32)(m,9,l0,b,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{d=0
goto b
}
j:aF=Fn13639(m,c,e+14)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(e)+14))
if am!=1{J=aF
goto v
}
Fn13659(m,8390833,b,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
y= -1
if l0==b{d=y
goto b
}
*_i32(a,uint32(l0)+8)=0
d=y
goto b
w:Fn13803(m,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto x
q:g=20
A=z
A:ar=int32(*_u8(a,uint32(g+A)))
as= *_i32(a,uint32(i))
at=int32(*_u8(a,uint32(as+g)))
au=ar|at
*_u8(a,uint32(g+f))=uint8(au)
B=g+1
C= *_i32(a,uint32(k))
av= *_i32(a,uint32(C)+16)
if uint32(g-19)<uint32(av){g=B
A=C
goto A
}
l=B-20
goto r
s:F=20
base.MemoryCopy(m,l+f+F,D+l+F,E)
goto t
}
func Fn13932(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,X,d,c,Y,z,h,Z,aa,i,ab,A,B,ac,C,D int32
var ad,ae,af,ag,ah,ai,b,aj,E,v,ak,g,F,j,k,al int32
var G,am,H,an,p,I,J,ao,K,ap,l,aq,ar,q,n,as int32
var at,au,av,aw,ax,ay,az,o,L,w,N,x,aA,O,aB,P int32
var aC,aD,Q,aE,R,aF,S,T,r,aG,U,y,s,V,aH,aI int32
var aJ,aK,aL,aM,e int32
var f,W,t,aN,aO int64
_,_,_,_=ai,ay,aI,aL
u=0
X=m.G0
d=X-48
m.G0=d
c= *_i32(a,uint32(l0))
Y= *_i32(a,uint32(c))
if l1==Y{goto i
}
t=base.I64_extend_i32_s(l1)
P=0
aC=int32(*_u8(a,uint32(c)+uint32(_consts[159])))
if aC&4!=0{goto j
}
R= *_i32(a,uint32(c)+uint32(_consts[160]))
aF= *_i32(a,uint32(c)+uint32(_consts[161]))
S= *_i32(a,uint32(R+(aF|base.I32_wrap_i64(t))<<2))
if S== -1{y=P
goto c
}
T=S
k:r=T+R
aO= *_i64(a,uint32(r)+16)
if aO!=t{goto e
}
aG= *_i32(a,uint32(r)+24)
if aG!=0{goto e
}
s=r
f:if s==0{e=u
goto b
}
V= *_i32(a,uint32(s))
if l2&1!=0{goto l
}
g:if l2&2==0{e=u
goto b
}
aK= *_i32(a,uint32(l0)+8)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,c,V)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
e=u
b:m.G0=d+48
return e
i:z= *_i32(a,uint32(c)+uint32(_consts[162]))
*_i32(a,uint32(d)+28)=z
h=Fn11492(m,1,z)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(c))
i=Fn14022(m,aa,h,d+28)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i<0{goto m
}
ag=Fn10951(m,i,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto n
}
b=Fn11413(m,400)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b)+4)=i
*_i32(a,uint32(b))=c
E= *_i32(a,uint32(d)+28)
*_i32(a,uint32(b)+12)=E
v=0
*_i32(a,uint32(d)+32)=v
Fn10945(m,h,E,d+32,v,v)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g= *_i32(a,uint32(d)+32)
if g!=0{goto o
}
l=Fn11413(m,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=45
*_u16(a,uint32(l)+20)=uint16(ar)
*_i32(a,uint32(l)+16)=1
*_i64(a,uint32(l)+8)=0
*_i64(a,uint32(l))=644245094401
*_i32(a,uint32(b)+16)=l
d:q=b+20
n=0
*_i32(a,uint32(q)+4)=n
*_u16(a,uint32(q)+18)=uint16(n)
*_u8(a,uint32(q))=uint8(n)
as=17
*_u8(a,uint32(q)+1)=uint8(as)
f=0
*_i64(a,uint32(b)+100)=f
*_i64(a,uint32(b)+92)=f
*_i64(a,uint32(b)+84)=f
*_i64(a,uint32(b)+76)=f
*_i64(a,uint32(b)+68)=f
*_i64(a,uint32(b)+44)=f
*_i64(a,uint32(b)+52)=f
*_i32(a,uint32(b)+60)=n
Fn13253(m,b+112,n,10029,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn13253(m,b+168,0,10029,1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
W=0
*_i64(a,uint32(b)+232)=W
*_i64(a,uint32(b)+224)=W
*_i32(a,uint32(b)+396)= -1
av=0
*_u8(a,uint32(b)+384)=uint8(av)
aw= *_i32(a,uint32(b)+16)
*_i32(a,uint32(d))=aw+20
Fn13927(m,3,9034693,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(d)+40)=13
*_i32(a,uint32(d)+32)=b
ay=Fn13303(m,c+16448,base.I64_extend_i32_u(i),d+32)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
o= *_i32(a,uint32(b)+4)
if 1023<o{goto h
}
L=c+8
w= *_i32(a,uint32(c)+4)
N=L+w<<2
if w!=0{goto p
}
q: *_i32(a,uint32(N))=o
*_i32(a,uint32(c)+4)=w+1
h:aB= *_i32(a,uint32(c)+uint32(_consts[163]))
if aB<o{goto r
}
s:e=0
goto b
a:return 0
m:Fn38023(m,h)
a=m.M
A= *(*int32)(unsafe.Add(a,_consts[82]))
if A==6{e=0
goto b
}
B= -1
ac= *(*int32)(unsafe.Add(a,_consts[164]))
if ac<2{e=B
goto b
}
C=0
D=Fn10949(m,A,C,C)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(d)+16)=D
Fn13927(m,2,9522892,d+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn11415(m,D)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=B
goto b
n:Fn38023(m,h)
a=m.M
ai=Fn14042(m,i)
a=m.M
e= -1
goto b
o:F= *_i32(a,uint32(g)+4)
if F&64!=0{goto t
}
j= *_i32(a,uint32(g)+16)
k=Fn11413(m,(j+28)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=644245094401
G=k+20
if j!=0{goto u
}
v:am=0
*_u8(a,uint32(j+G))=uint8(am)
H= *_i32(a,uint32(d)+32)
an= *_i32(a,uint32(H)+4)
p=H
I=k
J=an
w: *_i32(a,uint32(b)+16)=I
if J&64!=0{goto d
}
ao= *_i32(a,uint32(p))
K=ao-1
*_i32(a,uint32(p))=K
if K!=0{goto d
}
Fn11415(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
t:p=g
I=g
J=F
goto w
u:base.MemoryCopy(m,G,g+20,j)
goto v
p:x=L
x:aA= *_i32(a,uint32(x))
if aA==o{goto h
}
O=x+4
if uint32(O)<uint32(N){x=O
goto x
}
goto q
r: *_i32(a,uint32(c)+uint32(_consts[163]))=o
goto s
c:s=y
goto f
j:aN=int64(*_u32(a,uint32(c)+uint32(_consts[165])))
if uint64(t)<uint64(aN){goto y
}
z:s=0
goto f
y:aD= *_i32(a,uint32(c)+uint32(_consts[160]))
Q=aD+base.I32_wrap_i64(t)<<4
aE=int32(*_u8(a,uint32(Q)+8))
if aE!=0{y=Q
goto c
}
goto z
A:y=P
goto c
e:U= *_i32(a,uint32(r)+12)
if U!= -1{T=U
goto k
}
goto A
l:aH= *_i32(a,uint32(l0)+4)
aI=m.T0[aH].(func(*base.Module,int32,int32)int32)(m,c,V)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto g
goto g
}
func Fn14171(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var ao,ap,aq,b,ar,n,as,at,au,av,E,aw,ax,F,ay,az int32
var aA,aB,o,p,G,aC,q,k,c,H,I,h,J,K,L,N int32
var O,P,Q,r,s,t,u,R,v,w,l,x,y,S,aD,z int32
var i,e,d,T,U,A,V,W,X,Y,Z,B,f,aa,j,C int32
var ab int32
var g,ac,ad,aE,ae,af,ag,aF,ah,ai,aj,D,ak,aG,al,am int64
var an int64
ao=m.G0
ap=m.G4
if ao-ap<65536{goto d
}
aq=m.G0
b=aq-1040
m.G0=b
if 6<=l3{goto e
}
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l1))
G=p<<2
if G!=0{goto f
}
g:q=o<<(uint(l3)%32)
if p!=0{goto h
}
e=q
i:if l4==0{j=e
goto b
}
if e==0{j=e
goto b
}
d=int32(*_u8(a,uint32(l5)))
T=e&7
if T!=0{goto j
}
Y=e
k:Z=0
if uint32(e)<8{j=Z
goto b
}
B=Y
l:f=B+(b-8)
*_u8(a,uint32(f))=uint8(d)
*_u8(a,uint32(f+6))=uint8(d)
*_u8(a,uint32(f+7))=uint8(d)
*_u8(a,uint32(f+5))=uint8(d)
*_u8(a,uint32(f+4))=uint8(d)
*_u8(a,uint32(f+3))=uint8(d)
*_u8(a,uint32(f+2))=uint8(d)
*_u8(a,uint32(f+1))=uint8(d)
aa=B-8
if aa!=0{B=aa
goto l
}
j=Z
b:C=q-j
if C!=0{goto m
}
n:ab=l0+C
o:m.G0=b+1040
return ab
d:base.Wasm_trap_unreachable()
for{}
e:Fn14153(m,b,b+896)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
n=l3-1
as=Fn14172(m,l2,n)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn14154(m,b,b+896,l1,as)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(b))
E=l4|base.B2i32(av!=0)
if E==1{goto p
}
F=l0
q:ay=Fn14171(m,F,b+896,l2,n,E,l5)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn31597(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn31597(m,b+896)
a=m.M
aB=m.ExcPending
if aB==0{ab=ay
goto o
}
a:return 0
p:aw=Fn14171(m,l0,b,l2,n,l4,l5)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
F=aw
goto q
f:aC= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,b+896,aC,G)
goto g
h:k=q
c=p
r:H=0
if H<c{goto s
}
r=H
t:s=b+892+c<<2
t=c
u:u= *_i32(a,uint32(s))
if u!=0{v=t
goto v
}
R=t-1
if R!=0{s=s-4
t=R
goto u
}
v=0
v:if o<=0{i=k
goto c
}
if r|u==0{i=k
goto c
}
w= *_i32(a,uint32(l2))
l=r
x=k
y=1
w:S=base.I32_div_u_s(l,w)
aD=int32(*_u8(a,uint32(l5+(l-S*w))))
*_u8(a,uint32(x+(b-1)))=uint8(aD)
z=x-1
if o<=y{i=z
goto c
}
if u|base.B2i32(uint32(w)<=uint32(l))!=0{l=S
x=z
y=y+1
goto w
}
i=z
c:if v!=0{k=i
c=v
goto r
}
e=i
goto i
s:g=int64(*_u32(a,uint32(l2)+8))
ac=0
if c!=1{goto x
}
P=c
ak=ac
y:Q=P<<2+b+892
aG=int64(*_u32(a,uint32(Q)))
al=aG|ak<<28
am=base.I64_div_u_s(al,g)
*_u32(a,uint32(Q))=uint32(am)
an=al-am&4294967295*g
z:r=base.I32_wrap_i64(an)
goto t
x:I=c
h=b+888+c<<2
J=c&2147483646
ad=ac
A:K=h+4
aE=int64(*_u32(a,uint32(K)))
ae=28
af=aE|ad<<(uint(ae)%64)
ag=base.I64_div_u_s(af,g)
*_u32(a,uint32(K))=uint32(ag)
aF=int64(*_u32(a,uint32(h)))
ah=4294967295
ai=aF|(af-ag&ah*g)<<(uint(ae)%64)
aj=base.I64_div_u_s(ai,g)
*_u32(a,uint32(h))=uint32(aj)
D=ai-aj&ah*g
L=2
N=I-L
O=J-L
if O!=0{I=N
h=h-8
J=O
ad=D
goto A
}
if c&1==0{an=D
goto z
}
P=N
ak=D
goto y
j:U=T
A=e
B: *_u8(a,uint32(A+(b-1)))=uint8(d)
V=1
W=A-V
X=U-V
if X!=0{U=X
A=W
goto B
}
Y=W
goto k
m:base.MemoryCopy(m,l0,b+j,C)
goto n
}
func Fn14295(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,ar,b,K,c,f,n,g,as,at,au,L,N,O,o,av int32
var aw,w,ax,ay,az,P,Q,d,R,i,aA,aB,p,q,S,x int32
var aC,T,r,y,aD,z,aE,U,aF,aG,aH,V,W,e,j,X int32
var k,aI,s,t,Y,A,aJ,Z,u,B,aK,C,aL,aa,aM,D int32
var aN,h,ab,ac,ad,ae,af,ag,aO,aP,E,ah,ai,v,F,aQ int32
var aR,aS,aj,ak,G,al,am,aT,H,aU,aV,an,ao,I,ap,aq int32
var aW,J,aX,aY,aZ,a0 int32
var a1,a2 int64
_,_,_,_,_,_,_=at,av,ay,aB,aG,aI,aO
l=0
ar=m.G0
b=ar-368
m.G0=b
K= -1
c=l
f=l
n=l
g=l
f:switch K-1{case 0:e=c
j=f
X=n
k=g
goto g
case 1:d=f
R=n
i=g
goto h
case 2:O=n
o=g
goto i
default:}
*_i32(a,uint32(b)+360)=f
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+364)=g
*(*int32)(unsafe.Add(a,_consts[166]))=0
as= *(*int32)(unsafe.Add(a,_consts[167]))
if as!=2{w=g
goto j
}
at=28089328
au= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=b+192
L=b+192
N=b+12
if N==0{goto k
}
*_i32(a,uint32(L)+4)=3
*_i32(a,uint32(L))=N
O=0
o=au
i:if O==0{goto l
}
*(*int32)(unsafe.Add(a,_consts[167]))=1
m: *(*int32)(unsafe.Add(a,_consts[168]))=o
w=o
j: *_i32(a,uint32(b)+360)=f
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+364)=w
Fn14339(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=28089328
az= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=b+16
P=b+16
Q=b+12
if Q==0{goto n
}
*_i32(a,uint32(P)+4)=2
*_i32(a,uint32(P))=Q
d=az
R=0
i=w
h:if R==0{goto o
}
*(*int32)(unsafe.Add(a,_consts[168]))=d
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+364)=i
aB=28089748
p= *(*int32)(unsafe.Add(a,_consts[169]))
if p==0{goto b
}
q= *(*int32)(unsafe.Add(a,_consts[170]))
if uint32(q)<2{goto b
}
S=p+4
if q&1==0{goto p
}
T=S
q:if q&1073741823==2{goto b
}
r=T
r:y= *_i32(a,uint32(r))
if y&1==0{goto s
}
t:z= *_i32(a,uint32(r+4))
if z&1==0{goto u
}
v:U=r+8
if U!=p+q<<2{r=U
goto r
}
b: *(*int32)(unsafe.Add(a,_consts[168]))=d
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+364)=i
Fn14339(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=28089328
aH= *(*int32)(unsafe.Add(a,_consts[168]))
*(*int32)(unsafe.Add(a,_consts[168]))=b+16
V=b+16
W=b+12
if W==0{goto w
}
*_i32(a,uint32(V)+4)=1
*_i32(a,uint32(V))=W
e=aH
j=d
X=0
k=i
g:if X!=0{goto x
}
*_i32(a,uint32(b)+360)=j
*_i32(a,uint32(b)+356)=e
*_i32(a,uint32(b)+364)=k
Fn13593(m,28089748)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
y: *(*int32)(unsafe.Add(a,_consts[168]))=e
*_i32(a,uint32(b)+356)=e
*_i32(a,uint32(b)+360)=j
*_i32(a,uint32(b)+364)=k
D=0
aN=m.G0
h=aN-192
m.G0=h
ab= -1
ac=D
ad=D
ae=D
z:if ab!=1{goto A
}
ai=ac
v=ad
F=ae
B:if ai==0{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[168]))=F
E:m.G0=h+192
*_i32(a,uint32(b)+360)=j
*_i32(a,uint32(b)+356)=e
*_i32(a,uint32(b)+364)=k
*(*int32)(unsafe.Add(a,_consts[166]))=0
m.G0=b+368
return 0
a:aV=int32(m.ExcTag)
a2=int64(m.ExcVals[0])
m.ExcPending=0
if aV==0{goto F
}
m.ExcPending=1
G:return 0
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+360)=f
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+364)=o
av=Fn7371(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto m
n:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(b)+360)=d
*_i32(a,uint32(b)+356)=c
*_i32(a,uint32(b)+364)=i
Fn13593(m,28089748)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
p:x= *_i32(a,uint32(S))
if x&1==0{goto H
}
I:T=p+8
goto q
H:aC= *_i32(a,uint32(x)+4)
*_i32(a,uint32(x)+4)=aC|256
goto I
s:aD= *_i32(a,uint32(y)+4)
*_i32(a,uint32(y)+4)=aD|256
goto t
u:aE= *_i32(a,uint32(z)+4)
*_i32(a,uint32(z)+4)=aE|256
goto v
w:base.Wasm_trap_unreachable()
for{}
x: *(*int32)(unsafe.Add(a,_consts[168]))=e
*_i32(a,uint32(b)+356)=e
*_i32(a,uint32(b)+360)=j
*_i32(a,uint32(b)+364)=k
aI=28089748
s= *(*int32)(unsafe.Add(a,_consts[169]))
if s==0{goto c
}
t= *(*int32)(unsafe.Add(a,_consts[170]))
if uint32(t)<2{goto c
}
Y=s+4
if t&1==0{goto J
}
Z=Y
K:if t&1073741823==2{goto c
}
u=Z
L:B= *_i32(a,uint32(u))
if B&1==0{goto M
}
N:C= *_i32(a,uint32(u+4))
if C&1==0{goto O
}
P:aa=u+8
if aa!=s+t<<2{u=aa
goto L
}
c:goto y
J:A= *_i32(a,uint32(Y))
if A&1==0{goto Q
}
R:Z=s+8
goto K
Q:aJ= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A)+4)=aJ|256
goto R
M:aK= *_i32(a,uint32(B)+4)
*_i32(a,uint32(B)+4)=aK|256
goto N
O:aL= *_i32(a,uint32(C)+4)
*_i32(a,uint32(C)+4)=aL|256
goto P
A:af= *(*int32)(unsafe.Add(a,_consts[171]))
if af==0{goto E
}
ag=0
*(*int32)(unsafe.Add(a,_consts[171]))=ag
aO=28089328
aP= *(*int32)(unsafe.Add(a,_consts[168]))
E=h+16
*(*int32)(unsafe.Add(a,_consts[168]))=E
ah=h+12
if ah!=0{*_i32(a,uint32(E)+4)=1
*_i32(a,uint32(E))=ah
ai=ag
v=af
F=aP
goto B
}
base.Wasm_trap_unreachable()
for{}
C:Fn13313(m,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto S
}
Fn11459(m,v)
a=m.M
aR=m.ExcPending
if aR==0{goto D
}
S:aS=int32(m.ExcTag)
a1=int64(m.ExcVals[0])
m.ExcPending=0
if aS!=0{m.ExcPending=1
goto a
}
aj=int32(a1)
m.G0=h
ak= *_i32(a,uint32(aj+4))
G= *_i32(a,uint32(aj))
al=h+12
am= *_i32(a,uint32(G)+4)
if am==0{goto d
}
if al==0{goto d
}
aT= *_i32(a,uint32(G))
if aT==al{goto T
}
H=0
U:if H==0{goto V
}
ab=H
ac=ak
ad=v
ae=F
goto z
d:base.Wasm_trap_unreachable()
for{}
T:H=am
goto U
V:Fn14365(m,G,ak)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
F:an=int32(a2)
m.G0=b
ao= *_i32(a,uint32(an+4))
I= *_i32(a,uint32(an))
ap=b+12
aq= *_i32(a,uint32(I)+4)
if aq==0{goto e
}
if ap==0{goto e
}
aW= *_i32(a,uint32(I))
if aW==ap{goto W
}
J=0
X:if J!=0{goto Y
}
Fn14365(m,I,ao)
a=m.M
a0=m.ExcPending
if a0!=0{goto G
}
base.Wasm_trap_unreachable()
for{}
e:base.Wasm_trap_unreachable()
for{}
W:J=aq
goto X
Y:aX= *_i32(a,uint32(b)+364)
aY= *_i32(a,uint32(b)+360)
aZ= *_i32(a,uint32(b)+356)
K=J
c=aZ
f=aY
n=ao
g=aX
goto f
}
func Fn14410(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aG,b,h,aH,aI,aJ,K,q,L,c,d,N,aK,O,P,Q int32
var R,r,aL,aM,S,s,aN,t,u,T,aO,aP,aQ,i,U,V int32
var W,aR,X,Y,Z,aa,v,aS,aT,ab,w,aU,x,y,ac,aV int32
var aW,aX,j,ad,ae,f,af,ag,aY,aZ,a0,a1,k,a2,a3,a4 int32
var ah,ai,aj,ak,z,a5,a6,al,a7,A,a8,B,C,am,a9,ba int32
var bb,l,an,ao,bc,n,ap,bd,D,aq,E,ar,F,be,bf,g int32
var bg,bh,as,bi,bj,G,bk,H,o,bl,at,bm,bn,bo,au,av int32
var e,aw,ax,ay,I,az,aA,aB,aC,aD,J,p,aE int32
var bp,bq,br,bs,bt,bu,aF,bv,bw,bx int64
aG=m.G0
b=aG-96
m.G0=b
*_i64(a,uint32(b)+88)=0
h=Fn38022(m,128)
a=m.M
*_i32(a,uint32(b)+84)=h
if h!=0{goto m
}
*_i32(a,uint32(l0))=1
b:e=0
a:if e!=0{goto n
}
o:aw=0
ax= *_i32(a,uint32(b)+84)
ay= *_i32(a,uint32(b)+92)
if ax==ay{J=aw
p=ax
goto g
}
I=ay
p:az= *_i32(a,uint32(I-4))
aA=I-8
*_i32(a,uint32(b)+92)=aA
aB= *_i32(a,uint32(aA))
if aB!=0{goto q
}
r:if az!=0{goto s
}
t:aC= *_i32(a,uint32(b)+84)
aD= *_i32(a,uint32(b)+92)
if aC!=aD{I=aD
goto p
}
J=aw
p=aC
g:if p!=0{goto u
}
v:aE=J
w:m.G0=b+96
return aE
m: *_i32(a,uint32(b)+92)=h
*_i32(a,uint32(b)+88)=h+128
aH= *_i32(a,uint32(l0)+156)
if aH==0{goto x
}
y:K= *_i32(a,uint32(l0)+144)
if K==0{goto b
}
q=b+88
L=b+92
c=K
d=0
z:N= *_i32(a,uint32(c))
if 2<=uint32(N-3){goto A
}
if N==3{goto B
}
aF= *_i64(a,uint32(c)+4)
*_i64(a,uint32(b)+16)=aF
*_i64(a,uint32(b)+72)=aF
a4= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+8)=a4
bv= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b))=bv
ah=b+16
ai= *_i32(a,uint32(ah))
aj= *_i32(a,uint32(l0)+220)
ak= *_i32(a,uint32(l0)+228)
if aj==ak{goto h
}
z=aj
C:a5= *_i32(a,uint32(z))
a6=Fn37990(m,ai,a5)
a=m.M
if a6!=0{goto D
}
*_i32(a,uint32(l0)+4)=8874880
*_i32(a,uint32(l0))=4
bw= *_i64(a,uint32(b))
*_i64(a,uint32(l0)+16)=bw
a7= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+24)=a7
E:an=0
F:if an==0{e=d
goto a
}
ao= *_i32(a,uint32(b)+92)
bc= *_i32(a,uint32(b)+88)
if ao==bc{goto G
}
H=ao
H: *_i32(a,uint32(b)+92)=H+8
bx= *_i64(a,uint32(b)+72)
*_i64(a,uint32(H))=bx
o=d
I: *_i32(a,uint32(l0)+156)=0
bl= *_i32(a,uint32(l0)+152)
*_i32(a,uint32(l0)+152)=bl+1
at= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=at+40
bm= *_i32(a,uint32(at))
*_i32(a,uint32(l0)+128)=base.B2i32(bm==2)
bn=Fn14413(m,l0)
a=m.M
bo=m.ExcPending
if bo!=0{goto i
}
if bn==0{e=o
goto a
}
au= *_i32(a,uint32(l0)+144)
if au!=0{c=au
d=o
goto z
}
e=o
goto a
x:aI=Fn14413(m,l0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto i
}
if aI==0{goto b
}
goto y
i:return 0
c:av=1
if l1==0{J=av
p=d
goto g
}
aE=av
goto w
J:if f!=0{goto K
}
L: *_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b)+84)=0
goto c
M: *_i32(a,uint32(l2))=f
*_i32(a,uint32(l3))=af
goto c
N: *_i32(a,uint32(l0))=1
e=d
goto a
A:bp= *(*int64)(unsafe.Add(a,_consts[172]))
*_i64(a,uint32(b)+64)=bp
bq= *_i64(a,uint32(c)+16)
*_i64(a,uint32(b)+48)=bq
aK= *_i32(a,uint32(c)+24)
*_i32(a,uint32(b)+56)=aK
O=b- -64
P= *_i32(a,uint32(O))
Q= *_i32(a,uint32(l0)+220)
R= *_i32(a,uint32(l0)+228)
if Q==R{goto j
}
r=Q
O:aL= *_i32(a,uint32(r))
aM=Fn37990(m,P,aL)
a=m.M
if aM!=0{goto P
}
U=1
Q:V=U
R:if V==0{e=d
goto a
}
br= *(*int64)(unsafe.Add(a,_consts[173]))
*_i64(a,uint32(b)+40)=br
W=c+16
bs= *_i64(a,uint32(W))
*_i64(a,uint32(b)+24)=bs
aR= *_i32(a,uint32(W)+8)
*_i32(a,uint32(b)+32)=aR
X=b+40
Y= *_i32(a,uint32(X))
Z= *_i32(a,uint32(l0)+220)
aa= *_i32(a,uint32(l0)+228)
if Z==aa{goto k
}
v=Z
S:aS= *_i32(a,uint32(v))
aT=Fn37990(m,Y,aS)
a=m.M
if aT!=0{goto T
}
ad=1
U:ae=ad
V:if ae==0{e=d
goto a
}
if l1!=0{goto W
}
X:f= *_i32(a,uint32(b)+84)
if l2==0{goto J
}
af= *_i32(a,uint32(b)+92)
if f!=af{goto M
}
ag=0
*_i32(a,uint32(l3))=ag
*_i32(a,uint32(l2))=ag
if f!=0{goto Y
}
Z: *_i32(a,uint32(b)+92)=0
*_i64(a,uint32(b)+84)=0
goto c
aa:U=0
goto Q
j:s=Fn14367(m,P)
a=m.M
aN= *_i32(a,uint32(O)+4)
t=Fn14367(m,aN)
a=m.M
if s==0{goto d
}
if t==0{goto d
}
u=l0+228
T= *_i32(a,uint32(l0)+228)
aO= *_i32(a,uint32(l0)+224)
if T==aO{goto ab
}
i=T
ac: *_i32(a,uint32(i)+4)=t
*_i32(a,uint32(i))=s
*_i32(a,uint32(u))=i+8
V=1
goto R
P:S=r+8
if R!=S{r=S
goto O
}
goto j
d: *_i32(a,uint32(l0))=1
Fn909(m,s)
a=m.M
Fn909(m,t)
a=m.M
goto aa
ab:aP=Fn14370(m,l0+220,u,l0+224)
a=m.M
if aP==0{goto d
}
aQ= *_i32(a,uint32(u))
i=aQ
goto ac
ad:ad=0
goto U
k:w=Fn14367(m,Y)
a=m.M
aU= *_i32(a,uint32(X)+4)
x=Fn14367(m,aU)
a=m.M
if w==0{goto e
}
if x==0{goto e
}
y=l0+228
ac= *_i32(a,uint32(l0)+228)
aV= *_i32(a,uint32(l0)+224)
if ac==aV{goto ae
}
j=ac
af: *_i32(a,uint32(j)+4)=x
*_i32(a,uint32(j))=w
*_i32(a,uint32(y))=j+8
ae=1
goto V
T:ab=v+8
if aa!=ab{v=ab
goto S
}
goto k
e: *_i32(a,uint32(l0))=1
Fn909(m,w)
a=m.M
Fn909(m,x)
a=m.M
goto ad
ae:aW=Fn14370(m,l0+220,y,l0+224)
a=m.M
if aW==0{goto e
}
aX= *_i32(a,uint32(y))
j=aX
goto af
W: *_i32(a,uint32(l1))=d
goto X
Y:Fn38023(m,f)
a=m.M
goto Z
B:if d!=0{goto ag
}
aZ= *_i32(a,uint32(c)+4)
if aZ==1{goto ah
}
ai:bu= *_i64(a,uint32(c)+16)
a1= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+24)=a1
*_i64(a,uint32(l0)+16)=bu
*_i32(a,uint32(l0)+4)=8488439
*_i32(a,uint32(l0))=4
goto b
ag:bt= *_i64(a,uint32(c)+16)
aY= *_i32(a,uint32(c)+24)
*_i32(a,uint32(l0)+24)=aY
*_i64(a,uint32(l0)+16)=bt
*_i32(a,uint32(l0)+4)=8874786
*_i32(a,uint32(l0))=4
e=d
goto a
aj:k=Fn38022(m,8)
a=m.M
if k==0{goto ak
}
a2= *_i32(a,uint32(c)+4)
*_i32(a,uint32(k))=a2
a3= *_i32(a,uint32(c)+8)
*_i32(a,uint32(k)+4)=a3
o=k
goto I
ah:a0= *_i32(a,uint32(c)+8)
if uint32(a0-1)<2{goto aj
}
goto ai
ak: *_i32(a,uint32(l0))=1
goto b
h:A=Fn14367(m,ai)
a=m.M
a8= *_i32(a,uint32(ah)+4)
B=Fn14367(m,a8)
a=m.M
if A==0{goto f
}
if B==0{goto f
}
C=l0+228
am= *_i32(a,uint32(l0)+228)
a9= *_i32(a,uint32(l0)+224)
if am==a9{goto al
}
l=am
am: *_i32(a,uint32(l)+4)=B
*_i32(a,uint32(l))=A
*_i32(a,uint32(C))=l+8
an=1
goto F
D:al=z+8
if ak!=al{z=al
goto C
}
goto h
f: *_i32(a,uint32(l0))=1
Fn909(m,A)
a=m.M
Fn909(m,B)
a=m.M
goto E
al:ba=Fn14370(m,l0+220,C,l0+224)
a=m.M
if ba==0{goto f
}
bb= *_i32(a,uint32(C))
l=bb
goto am
G:n=b+84
ap=0
bd= *_i32(a,uint32(q))
D= *_i32(a,uint32(n))
aq=bd-D
if 1073741822<aq{G=ap
goto l
}
E=1
ar=aq<<(uint(E)%32)
if uint32(ar)<=uint32(E){goto an
}
F=ar
ao:if D!=0{goto ap
}
bf=Fn38022(m,F)
a=m.M
g=bf
aq:if g==0{G=ap
goto l
}
bg= *_i32(a,uint32(L))
bh= *_i32(a,uint32(n))
*_i32(a,uint32(L))=g+(bg-bh)
as=1
bi= *_i32(a,uint32(q))
bj= *_i32(a,uint32(n))
*_i32(a,uint32(q))=g+(bi-bj)<<(uint(as)%32)
*_i32(a,uint32(n))=g
G=as
l:if G==0{goto N
}
bk= *_i32(a,uint32(b)+92)
H=bk
goto H
an:F=E
goto ao
ap:be=Fn38025(m,D,F)
a=m.M
g=be
goto aq
K:Fn38023(m,f)
a=m.M
goto L
n:Fn38023(m,e)
a=m.M
goto o
q:Fn38023(m,aB)
a=m.M
goto r
s:Fn38023(m,az)
a=m.M
goto t
u:Fn38023(m,p)
a=m.M
goto v
}
func Fn14498(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,c,o,ah,B,ai,aj,d,j,p,C,e,D,ak,al,am int32
var q,an,E,F,G,H,I,J,f,g,ao,ap,K,aq,ar,r int32
var s,t,u,L,as,N,O,P,v,k,b,at,au,av,aw,l int32
var Q,w,R,S,T,x,U,h,V,ax,ay,az,y,aA,W,X int32
var aB,aC,Y,Z,aa,n,ab,z,ac,i,ad,aD,aE,aF,A,aG int32
var ae,af,aH,aI int32
ag=m.G0
c=ag-16
m.G0=c
o= *_i32(a,uint32(l1)+32)
ah= *_i32(a,uint32(l0)+412)
B= *_i32(a,uint32(l0)+uint32(_consts[174]))
ai=int32(*(*uint8)(unsafe.Add(a,_consts[175])))
if ai==0{d=0
goto h
}
aj=Fn37997(m,9437775)
a=m.M
d=aj+1
h:j=B+d
p= *_i32(a,uint32(l0)+uint32(_consts[176]))
if uint32(j)<uint32(p){goto b
}
if p!=0{goto i
}
C=256
j:e=C
k:if uint32(e)<=uint32(j){e=e<<1
goto k
}
D= *_i32(a,uint32(l0)+uint32(_consts[177]))
ak= *_i32(a,uint32(l0)+uint32(_consts[178]))
al= *_i32(a,uint32(D))
am= *_i32(a,uint32(al)+4)
q=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,D,ak,e<<2)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if q==0{goto b
}
E= *_i32(a,uint32(l0)+uint32(_consts[176]))
F=(e-E)<<2
if F!=0{goto l
}
m: *_i32(a,uint32(l0)+uint32(_consts[178]))=q
*_i32(a,uint32(l0)+uint32(_consts[176]))=e
b:if d==0{goto c
}
G=d&3
H=B<<2
I= *_i32(a,uint32(l0)+uint32(_consts[178]))
J=0
if 4<=uint32(d){goto n
}
s=J
o:t=s+9437774
u=I+(s<<2+H)
L=G
p:as=int32(*_i8(a,uint32(t)))
*_i32(a,uint32(u))=as
N=1
O=L-N
if O!=0{t=t+N
u=u+4
L=O
goto p
}
c: *_i32(a,uint32(l0)+uint32(_consts[174]))=j
if o==0{n=j
goto d
}
P=int32(*_u8(a,uint32(o)))
if P==0{n=j
goto d
}
v=P
k=o
q:b=v&255
*_i32(a,uint32(c)+12)=b
if base.I32_extend8_s(v)<0{goto r
}
if ah!=0{goto s
}
Q=b
t:w=k
R=Q
u:S= *_i32(a,uint32(l0)+uint32(_consts[174]))
T=S+1
x= *_i32(a,uint32(l0)+uint32(_consts[176]))
if uint32(T)<uint32(x){goto e
}
if x!=0{goto v
}
U=256
w:h=U
x:if uint32(h)<=uint32(T){h=h<<1
goto x
}
V= *_i32(a,uint32(l0)+uint32(_consts[177]))
ax= *_i32(a,uint32(l0)+uint32(_consts[178]))
ay= *_i32(a,uint32(V))
az= *_i32(a,uint32(ay)+4)
y=m.T0[az].(func(*base.Module,int32,int32,int32)int32)(m,V,ax,h<<2)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if y==0{goto e
}
W= *_i32(a,uint32(l0)+uint32(_consts[176]))
X=(h-W)<<2
if X!=0{goto y
}
z: *_i32(a,uint32(l0)+uint32(_consts[178]))=y
*_i32(a,uint32(l0)+uint32(_consts[176]))=h
e:aB= *_i32(a,uint32(l0)+uint32(_consts[178]))
*_i32(a,uint32(aB+S<<2))=R
aC= *_i32(a,uint32(l0)+uint32(_consts[174]))
Y=1
Z=aC+Y
*_i32(a,uint32(l0)+uint32(_consts[174]))=Z
aa=int32(*_u8(a,uint32(w)+1))
if aa!=0{v=aa
k=w+Y
goto q
}
n=Z
d:ab=n+1
z= *_i32(a,uint32(l0)+uint32(_consts[176]))
if uint32(ab)<uint32(z){goto f
}
if z!=0{goto A
}
ac=256
B:i=ac
C:if uint32(i)<=uint32(ab){i=i<<1
goto C
}
ad= *_i32(a,uint32(l0)+uint32(_consts[177]))
aD= *_i32(a,uint32(l0)+uint32(_consts[178]))
aE= *_i32(a,uint32(ad))
aF= *_i32(a,uint32(aE)+4)
A=m.T0[aF].(func(*base.Module,int32,int32,int32)int32)(m,ad,aD,i<<2)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if A==0{goto f
}
ae= *_i32(a,uint32(l0)+uint32(_consts[176]))
af=(i-ae)<<2
if af!=0{goto D
}
E: *_i32(a,uint32(l0)+uint32(_consts[178]))=A
*_i32(a,uint32(l0)+uint32(_consts[176]))=i
f:aH= *_i32(a,uint32(l0)+uint32(_consts[178]))
*_i32(a,uint32(aH+n<<2))=62
aI= *_i32(a,uint32(l0)+uint32(_consts[174]))
*_i32(a,uint32(l0)+uint32(_consts[174]))=aI+1
m.G0=c+16
return
i:C=p
goto j
a:return
l:base.MemoryFill(m,q+E<<2,int32(0),F)
goto m
n:f=J
g=H+I
F:ao=int32(*_i8(a,uint32(f)+uint32(_consts[179])))
*_i32(a,uint32(g+12))=ao
ap=int32(*_i8(a,uint32(f)+uint32(_consts[180])))
*_i32(a,uint32(g+8))=ap
K=4
aq=int32(*_i8(a,uint32(f)+uint32(_consts[181])))
*_i32(a,uint32(g+K))=aq
ar=int32(*_i8(a,uint32(f)+uint32(_consts[175])))
*_i32(a,uint32(g))=ar
r=f+K
if d&-4!=r{f=r
g=g+16
goto F
}
if G==0{goto c
}
s=r
goto o
r:at=Fn14453(m,k,c+12)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(c)+12)
w=at+k
R=av
goto u
s:if 127<uint32(b){l=b
goto g
}
aw= *_i32(a,uint32(b<<2)+uint32(_consts[182]))
if aw&32==0{l=b
goto g
}
l=b-32
g: *_i32(a,uint32(c)+12)=l
Q=l
goto t
v:U=x
goto w
y:base.MemoryFill(m,y+W<<2,int32(0),X)
goto z
A:ac=z
goto B
D:base.MemoryFill(m,A+ae<<2,int32(0),af)
goto E
}
func Fn14817(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var N,cM,b,f,g,j,aV,O,o,P,Q,R,aW,aX,cN,aY int32
var S,T,cO,aZ,cP,a0,U,s,a1,a2,h,a3,cQ,cR,cS,a4 int32
var cT,cU,t,V,a5,W,cV,a6,cW,a7,a8,a9,X,ba,u,cX int32
var bb,bc,bd,v,be,Y,k,bf,bg,bh,bi,Z,aa,ab,w,ac int32
var bj,bk,ad,ae,bl,bm,af,bn,cY,ag,bo,x,cZ,c0,bp,bq int32
var br,bs,ah,bt,p,ai,bu,c1,bv,bw,aj,c2,bx,by,bz,bA int32
var ak,bB,al,bC,bD,y,c,z,am,bE,an,c3,bF,c4,bG,bH int32
var bI,ao,bJ,A,c5,bK,bL,bM,B,bN,ap,l,bO,bP,bQ,bR int32
var aq,ar,as,C,at,bS,bT,au,av,bU,bV,aw,bW,c6,ax,bX int32
var D,c7,bY,bZ,b0,b1,ay,E,b2,q,az,b3,c8,b4,b5,aA int32
var c9,b6,b7,b8,b9,aB,ca,aC,cb,cc,F,d,i,G,aD,cd int32
var aE,da,ce,db,cf,cg,ch,aF,ci,H,dc,cj,ck,cl,I,cm int32
var aG,n,cn,co,cp,cq,aH,aI,aJ,J,aK,cr,cs,aL,aM,ct int32
var cu,aN,cv,dd,aO,cw,K,de,df,cx,cy,cz,cA,aP,aQ,cB int32
var r,aR,cC,dg,cD,cE,aS,dh,cF,cG,cH,cI,aT,cJ,aU,cK int32
var cL,L,e int32
N=0
cM=m.G0
b=cM-16
m.G0=b
*_i32(a,uint32(l0)+16)=N
f= *_i32(a,uint32(l1)+20)
g= *_i32(a,uint32(l1)+16)
j= *_i32(a,uint32(l1)+24)
aV= *_i32(a,uint32(l1)+4)
O= *_i32(a,uint32(l1))
if aV!=O{goto n
}
a2=N
o:h=l4+2224
a3= *_i32(a,uint32(l1)+36)
if a3==1{goto p
}
a4=a3
q:if a4==2{goto r
}
s: *_i32(a,uint32(l0)+20)=a2
*_i32(a,uint32(b)+12)=35
t=b+12
if uint32(l2)<=1499{goto t
}
if l9&3!=0{goto u
}
if uint32(l10)<4096{goto v
}
cY=Fn14786(m,l8,t,g,l2,0,l9)
a=m.M
ag=cY
k:x=ag
d:cZ= *_i32(a,uint32(l3)+3548)
*_i32(a,uint32(l4)+3548)=cZ
c0= *_i32(a,uint32(b)+12)
bp=9
bq=l3+2224
br=24029568
bs=6
ah=Fn14838(m,l4+3548,l8,c0,x,l2,bp,bq,br,bs,1,l7)
a=m.M
*_i32(a,uint32(l0))=ah
bt=l6-l5
p= *_i32(a,uint32(b)+12)
switch ah{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
default:y= -1
}
e:c=y
a:if uint32(c)<=4294967176{goto A
}
*_i32(a,uint32(l0)+12)=c
f:m.G0=b+16
return
n:o=O
P=j
Q=g
R=f
aW=N
aX=(aV-O)>>3
B:cN= *_i32(a,uint32(o))
aY=31-base.I32_clz(cN)
S=int32(*_u16(a,uint32(o+6)))
T=int32(*_u16(a,uint32(o+4)))
if 64<=uint32(T){goto C
}
cO=int32(*_u8(a,uint32(T)+uint32(_consts[183])))
aZ=cO
D: *_u8(a,uint32(Q))=uint8(aZ)
*_u8(a,uint32(P))=uint8(aY)
if 128<=uint32(S){goto E
}
cP=int32(*_u8(a,uint32(S)+uint32(_consts[184])))
a0=cP
F: *_u8(a,uint32(R))=uint8(a0)
if 24<uint32(aY){goto G
}
U=aW
H:s=1
a1=aX-s
if a1!=0{o=o+8
P=P+s
Q=Q+s
R=R+s
aW=U
aX=a1
goto B
}
a2=U
goto o
C:aZ=50-base.I32_clz(T)
goto D
E:a0=67-base.I32_clz(S)
goto F
G:U=1
goto H
p:cQ= *_i32(a,uint32(l1)+40)
cR=35
*_u8(a,uint32(g+cQ))=uint8(cR)
cS= *_i32(a,uint32(l1)+36)
a4=cS
goto q
r:cT= *_i32(a,uint32(l1)+40)
cU=52
*_u8(a,uint32(f+cT))=uint8(cU)
goto s
I:bo=0
*_i32(a,uint32(t))=bo
x=bo
goto d
t:V= *_i32(a,uint32(t))
a5=V<<2+4
if a5!=0{goto J
}
K:if l2==0{goto I
}
W=g
L:cV=int32(*_u8(a,uint32(W)))
a6=l8+cV<<2
cW= *_i32(a,uint32(a6))
a7=1
*_i32(a,uint32(a6))=cW+a7
a8=W+a7
if uint32(a8)<uint32(g+l2){W=a8
goto L
}
a9=2
X=l8+V<<(uint(a9)%32)
ba=V+a9
M:u=ba-1
cX= *_i32(a,uint32(X))
if cX==0{X=X-4
ba=u
goto M
}
bb=u-1
*_i32(a,uint32(t))=bb
bc=3
bd=u&bc
v=0
if uint32(bc)<=uint32(bb){goto N
}
bj=v
bk=v
O:ad=bk
ae=l8+bj<<2
bl=bd
P:bm= *_i32(a,uint32(ae))
if uint32(ad)<uint32(bm){goto Q
}
af=ad
R:bn=bl-1
if bn!=0{ad=af
ae=ae+4
bl=bn
goto P
}
ag=af
goto k
J:base.MemoryFill(m,l8,int32(0),a5)
goto K
N:be=v
Y=v
k=l8
S:bf= *_i32(a,uint32(k+12))
bg= *_i32(a,uint32(k+8))
bh= *_i32(a,uint32(k+4))
bi= *_i32(a,uint32(k))
if uint32(Y)<uint32(bi){goto T
}
Z=Y
U:if uint32(Z)<uint32(bh){goto V
}
aa=Z
W:if uint32(aa)<uint32(bg){goto X
}
ab=aa
Y:if uint32(ab)<uint32(bf){goto Z
}
w=ab
aa:ac=be+4
if u&-4!=ac{be=ac
Y=w
k=k+16
goto S
}
if bd==0{ag=w
goto k
}
bj=ac
bk=w
goto O
T:Z=bi
goto U
V:aa=bh
goto W
X:ab=bg
goto Y
Z:w=bf
goto aa
Q:af=bm
goto R
u:x= -1
goto d
v:x= -66
goto d
ab: *_i32(a,uint32(l0)+12)=e
goto f
ac: *_i32(a,uint32(l0)+12)=d
goto f
y:aj=Fn14790(m,bp,l2,p)
a=m.M
c2=int32(*_u8(a,uint32(g+l2-1)))
bx=2
by=l8+c2<<(uint(bx)%32)
bz= *_i32(a,uint32(by))
if uint32(bx)<=uint32(bz){goto ad
}
ak=l2
ae:bB=Fn14791(m,l9,aj,l8,ak,p,base.B2i32(2047<uint32(ak)))
a=m.M
if 4294967176<uint32(bB){y=bB
goto e
}
al=Fn14789(m,l5,bt,l9,p,aj)
a=m.M
if 4294967176<uint32(al){y=al
goto e
}
bC=Fn14788(m,h,l9,p,aj,l9+108,1140)
a=m.M
if uint32(bC)<4294967177{goto af
}
bD=bC
ag:y=bD
goto e
w:bv=Fn14788(m,h,br,35,bs,l9,l10)
a=m.M
if 4294967177<=uint32(bv){goto ah
}
bw=0
ai:c=bw
goto a
z:base.MemoryCopy(m,h,bq,int32(1316))
c=0
goto a
x:ai=0
*_i32(a,uint32(h)+4)=ai
bu=p&255
*_u16(a,uint32(h)+2)=uint16(bu)
*_u16(a,uint32(h))=uint16(ai)
*_i64(a,uint32(h+bu<<3)+8)=0
if bt!=ai{c1=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(l5))=uint8(c1)
c=1
goto a
}
c= -70
goto a
ah:bw=bv
goto ai
ad:bA=1
*_i32(a,uint32(by))=bz-bA
ak=l2-bA
goto ae
af:bD=al
goto ag
A:if ah==2{goto aj
}
ak: *_i32(a,uint32(b)+8)=31
z=b+8
if uint32(l2)<=1499{goto al
}
if l9&3!=0{goto am
}
if uint32(l10)<4096{goto an
}
c6=Fn14786(m,l8,z,j,l2,0,l9)
a=m.M
ax=c6
l:D=ax
g:c7= *_i32(a,uint32(l3)+3540)
*_i32(a,uint32(l4)+3540)=c7
bY= *_i32(a,uint32(b)+8)
bZ=8
b0=24029648
b1=5
ay=Fn14838(m,l4+3540,l8,bY,D,l2,bZ,l3,b0,b1,base.B2i32(uint32(bY)<29),l7)
a=m.M
*_i32(a,uint32(l0)+4)=ay
E=l5+c
b2=l6-E
q= *_i32(a,uint32(b)+8)
switch ay{case 0:goto ao
case 1:goto ap
case 2:goto aq
case 3:goto ar
default:F= -1
}
h:d=F
b:if 4294967176<uint32(d){goto ac
}
i=l4+772
if ay==2{goto as
}
at: *_i32(a,uint32(b)+4)=52
G=b+4
if uint32(l2)<=1499{goto au
}
if l9&3!=0{goto av
}
if uint32(l10)<4096{goto aw
}
dd=Fn14786(m,l8,G,f,l2,0,l9)
a=m.M
aO=dd
m:K=aO
i:de= *_i32(a,uint32(l3)+3544)
*_i32(a,uint32(l4)+3544)=de
df= *_i32(a,uint32(b)+4)
cx=9
cy=l3+772
cz=24029712
cA=6
aP=Fn14838(m,l4+3544,l8,df,K,l2,cx,cy,cz,cA,1,l7)
a=m.M
*_i32(a,uint32(l0)+8)=aP
aQ=E+d
cB=l6-aQ
r= *_i32(a,uint32(b)+4)
switch aP{case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
default:L= -1
}
j:e=L
c:if 4294967176<uint32(e){goto ab
}
if aP==2{goto aB
}
aC: *_i32(a,uint32(l0)+12)=c+d+e
goto f
aj: *_i32(a,uint32(l0)+16)=c
goto ak
aD:bX=0
*_i32(a,uint32(z))=bX
D=bX
goto g
al:am= *_i32(a,uint32(z))
bE=am<<2+4
if bE!=0{goto aE
}
aF:if l2==0{goto aD
}
an=j
aG:c3=int32(*_u8(a,uint32(an)))
bF=l8+c3<<2
c4= *_i32(a,uint32(bF))
bG=1
*_i32(a,uint32(bF))=c4+bG
bH=an+bG
if uint32(bH)<uint32(j+l2){an=bH
goto aG
}
bI=2
ao=l8+am<<(uint(bI)%32)
bJ=am+bI
aH:A=bJ-1
c5= *_i32(a,uint32(ao))
if c5==0{ao=ao-4
bJ=A
goto aH
}
bK=A-1
*_i32(a,uint32(z))=bK
bL=3
bM=A&bL
B=0
if uint32(bL)<=uint32(bK){goto aI
}
bS=B
bT=B
aJ:au=bT
av=l8+bS<<2
bU=bM
aK:bV= *_i32(a,uint32(av))
if uint32(au)<uint32(bV){goto aL
}
aw=au
aM:bW=bU-1
if bW!=0{au=aw
av=av+4
bU=bW
goto aK
}
ax=aw
goto l
aE:base.MemoryFill(m,l8,int32(0),bE)
goto aF
aI:bN=B
ap=B
l=l8
aN:bO= *_i32(a,uint32(l+12))
bP= *_i32(a,uint32(l+8))
bQ= *_i32(a,uint32(l+4))
bR= *_i32(a,uint32(l))
if uint32(ap)<uint32(bR){goto aO
}
aq=ap
aP:if uint32(aq)<uint32(bQ){goto aQ
}
ar=aq
aR:if uint32(ar)<uint32(bP){goto aS
}
as=ar
aT:if uint32(as)<uint32(bO){goto aU
}
C=as
aV:at=bN+4
if A&-4!=at{bN=at
ap=C
l=l+16
goto aN
}
if bM==0{ax=C
goto l
}
bS=at
bT=C
goto aJ
aO:aq=bR
goto aP
aQ:ar=bQ
goto aR
aS:as=bP
goto aT
aU:C=bO
goto aV
aL:aw=bV
goto aM
am:D= -1
goto g
an:D= -66
goto g
aq:aA=Fn14790(m,bZ,l2,q)
a=m.M
c9=int32(*_u8(a,uint32(j+l2-1)))
b6=2
b7=l8+c9<<(uint(b6)%32)
b8= *_i32(a,uint32(b7))
if uint32(b6)<=uint32(b8){goto aW
}
aB=l2
aX:ca=Fn14791(m,l9,aA,l8,aB,q,base.B2i32(2047<uint32(aB)))
a=m.M
if 4294967176<uint32(ca){F=ca
goto h
}
aC=Fn14789(m,E,b2,l9,q,aA)
a=m.M
if 4294967176<uint32(aC){F=aC
goto h
}
cb=Fn14788(m,l4,l9,q,aA,l9+108,1140)
a=m.M
if uint32(cb)<4294967177{goto aY
}
cc=cb
aZ:F=cc
goto h
ao:b4=Fn14788(m,l4,b0,28,b1,l9,l10)
a=m.M
if 4294967177<=uint32(b4){goto a0
}
b5=0
a1:d=b5
goto b
ar:base.MemoryCopy(m,l4,l3,int32(772))
d=0
goto b
ap:az=0
*_i32(a,uint32(l4)+4)=az
b3=q&255
*_u16(a,uint32(l4)+2)=uint16(b3)
*_u16(a,uint32(l4))=uint16(az)
*_i64(a,uint32(l4+b3<<3)+8)=0
if b2!=az{c8=int32(*_u8(a,uint32(j)))
*_u8(a,uint32(E))=uint8(c8)
d=1
goto b
}
d= -70
goto b
a0:b5=b4
goto a1
aW:b9=1
*_i32(a,uint32(b7))=b8-b9
aB=l2-b9
goto aX
aY:cc=aC
goto aZ
as: *_i32(a,uint32(l0)+16)=d
goto at
a2:cw=0
*_i32(a,uint32(G))=cw
K=cw
goto i
au:aD= *_i32(a,uint32(G))
cd=aD<<2+4
if cd!=0{goto a3
}
a4:if l2==0{goto a2
}
aE=f
a5:da=int32(*_u8(a,uint32(aE)))
ce=l8+da<<2
db= *_i32(a,uint32(ce))
cf=1
*_i32(a,uint32(ce))=db+cf
cg=aE+cf
if uint32(cg)<uint32(f+l2){aE=cg
goto a5
}
ch=2
aF=l8+aD<<(uint(ch)%32)
ci=aD+ch
a6:H=ci-1
dc= *_i32(a,uint32(aF))
if dc==0{aF=aF-4
ci=H
goto a6
}
cj=H-1
*_i32(a,uint32(G))=cj
ck=3
cl=H&ck
I=0
if uint32(ck)<=uint32(cj){goto a7
}
cr=I
cs=I
a8:aL=cs
aM=l8+cr<<2
ct=cl
a9:cu= *_i32(a,uint32(aM))
if uint32(aL)<uint32(cu){goto ba
}
aN=aL
bb:cv=ct-1
if cv!=0{aL=aN
aM=aM+4
ct=cv
goto a9
}
aO=aN
goto m
a3:base.MemoryFill(m,l8,int32(0),cd)
goto a4
a7:cm=I
aG=I
n=l8
bc:cn= *_i32(a,uint32(n+12))
co= *_i32(a,uint32(n+8))
cp= *_i32(a,uint32(n+4))
cq= *_i32(a,uint32(n))
if uint32(aG)<uint32(cq){goto bd
}
aH=aG
be:if uint32(aH)<uint32(cp){goto bf
}
aI=aH
bg:if uint32(aI)<uint32(co){goto bh
}
aJ=aI
bi:if uint32(aJ)<uint32(cn){goto bj
}
J=aJ
bk:aK=cm+4
if H&-4!=aK{cm=aK
aG=J
n=n+16
goto bc
}
if cl==0{aO=J
goto m
}
cr=aK
cs=J
goto a8
bd:aH=cq
goto be
bf:aI=cp
goto bg
bh:aJ=co
goto bi
bj:J=cn
goto bk
ba:aN=cu
goto bb
av:K= -1
goto i
aw:K= -66
goto i
az:aS=Fn14790(m,cx,l2,r)
a=m.M
dh=int32(*_u8(a,uint32(f+l2-1)))
cF=2
cG=l8+dh<<(uint(cF)%32)
cH= *_i32(a,uint32(cG))
if uint32(cF)<=uint32(cH){goto bl
}
aT=l2
bm:cJ=Fn14791(m,l9,aS,l8,aT,r,base.B2i32(2047<uint32(aT)))
a=m.M
if 4294967176<uint32(cJ){L=cJ
goto j
}
aU=Fn14789(m,aQ,cB,l9,r,aS)
a=m.M
if 4294967176<uint32(aU){L=aU
goto j
}
cK=Fn14788(m,i,l9,r,aS,l9+108,1140)
a=m.M
if uint32(cK)<4294967177{goto bn
}
cL=cK
bo:L=cL
goto j
ax:cD=Fn14788(m,i,cz,52,cA,l9,l10)
a=m.M
if 4294967177<=uint32(cD){goto bp
}
cE=0
bq:e=cE
goto c
aA:base.MemoryCopy(m,i,cy,int32(1452))
e=0
goto c
ay:aR=0
*_i32(a,uint32(i)+4)=aR
cC=r&255
*_u16(a,uint32(i)+2)=uint16(cC)
*_u16(a,uint32(i))=uint16(aR)
*_i64(a,uint32(i+cC<<3)+8)=0
if cB!=aR{dg=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(aQ))=uint8(dg)
e=1
goto c
}
e= -70
goto c
bp:cE=cD
goto bq
bl:cI=1
*_i32(a,uint32(cG))=cH-cI
aT=l2-cI
goto bm
bn:cL=aU
goto bo
aB: *_i32(a,uint32(l0)+16)=e
goto aC
}
func Fn15959(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var W,X,Y,b,e,j,s,Z,aa,t,ab,u,ac,f,ad,v int32
var ae,af,ag,ah,w,x,ai,aj,y,ak,z,al,g,am,A,an int32
var ao,ap,i,B,C,k,l,D,E,n,F,G,o,aq,H,ar int32
var as,I,at,J,au,h,av,K,aw,ax,ay,d,az,L,aA,aB int32
var aC,aD,aE,aF,N,p,aG,O,P,Q,R,S,aH,q,T,U int32
var V,aI,aJ,aK,aL,aM,r,aN,c int32
W=m.G0
X=m.G4
if W-X<65536{goto d
}
Y=m.G0
b=Y-16
m.G0=b
e= *_i32(a,uint32(l0)+108)
j= *_i32(a,uint32(e)+32)
if j&4!=0{goto e
}
ah= *_i32(a,uint32(e)+28)
w= *_i32(a,uint32(ah)+52)
switch w-1{case 0:goto f
case 1:goto g
default:}
d=0
if l2==d{c=d
goto b
}
az=int32(*_u8(a,uint32(l2)))
if az==0{c=d
goto b
}
if w==3{goto h
}
i:aB= *_i32(a,uint32(e)+20)
if aB==0{goto j
}
if l3<0{goto k
}
q=l3
T=e
U=j
l:V= *_i32(a,uint32(T)+20)
if U&2!=0{goto m
}
aL=Fn15591(m,V,l2,q)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
r= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(r)+20)=aL
aN= *_i32(a,uint32(r)+32)
*_i32(a,uint32(r)+32)=aN|2
c=d
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:s=0
*_i32(a,uint32(b)+4)=s
Fn15903(m,b+4,l0,s)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+4)
t=Fn15592(m,aa,9574898)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b)+4)=t
u=Fn15592(m,t,9822789)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(b)+4)=u
f=0
Fn15894(m,l0,2,1848,f,f,u,f,f,f,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
v= *_i32(a,uint32(b)+4)
if v!=0{goto n
}
o:ag= *_i32(a,uint32(l0)+52)
c=ag
goto b
a:return 0
n:ae= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ae].(func(*base.Module,int32))(m,v)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto o
g:if l1!=3{goto c
}
i=0
if l2==i{c=i
goto b
}
if 0<=l3{goto p
}
o=l2
q:aq=int32(*_u8(a,uint32(o)))
switch aq{case 0:c=i
goto b
default:case 9,10,13,32:goto r
}
c:H=0
*_i32(a,uint32(b)+12)=H
Fn15903(m,b+12,l0,H)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+12)
I=Fn15592(m,as,9560844)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(b)+12)=I
J=Fn15592(m,I,9822789)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(b)+12)=J
h=0
Fn15894(m,l0,2,1843,h,h,J,h,h,h,h)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
K= *_i32(a,uint32(b)+12)
if K!=0{goto s
}
t:ay= *_i32(a,uint32(l0)+52)
c=ay
goto b
f:x=0
*_i32(a,uint32(b)+8)=x
Fn15903(m,b+8,l0,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+8)
y=Fn15592(m,aj,8394656)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+8)=y
z=Fn15592(m,y,9822789)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(b)+8)=z
g=0
Fn15894(m,l0,2,1841,g,g,z,g,g,g,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
A= *_i32(a,uint32(b)+8)
if A!=0{goto u
}
v:ap= *_i32(a,uint32(l0)+52)
c=ap
goto b
u:an= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[an].(func(*base.Module,int32))(m,A)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto v
p:if l3==0{c=i
goto b
}
B=int32(*_u8(a,uint32(l2)))
if B==0{c=i
goto b
}
C=1
k=l2+C
l=l3-C
D=B
w:E=D&255-9
if 23<uint32(E){goto c
}
if int32(1)<<(uint(E)%32)&8388627==0{goto c
}
n=0
F=int32(*_u8(a,uint32(k)))
if F==n{c=n
goto b
}
G=1
if l!=0{k=k+G
l=l-G
D=F
goto w
}
c=n
goto b
r:o=o+1
goto q
s:aw= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aw].(func(*base.Module,int32))(m,K)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto t
h:L= *_i32(a,uint32(e)+44)
if L==0{c=d
goto b
}
aA= *_i32(a,uint32(L)+76)
if aA==0{c=d
goto b
}
goto i
j:switch l4-2{case 0:goto x
case 1:goto y
default:}
*_i32(a,uint32(e)+20)=l2
*_i32(a,uint32(e)+32)=j& -7
c=d
goto b
y:if l3!= -1{goto z
}
aE=Fn15578(m,l2)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
N=aE
A:p= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(p)+20)=N
aG= *_i32(a,uint32(p)+32)
*_i32(a,uint32(p)+32)=aG|2
c=d
goto b
x: *_i32(a,uint32(e)+20)=l2
*_i32(a,uint32(e)+32)=j|2
c=d
goto b
z:aC=Fn15577(m,l2,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
N=aC
goto A
k:if l2==0{goto B
}
O=Fn37997(m,l2)
a=m.M
P=0
if P<O{goto C
}
Q=P
D:R=Q
E:S= *_i32(a,uint32(l0)+108)
aH= *_i32(a,uint32(S)+32)
q=R
T=S
U=aH
goto l
B:R=0
goto E
C:Q=O
goto D
m:aI=Fn15590(m,V,l2,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(aK)+20)=aI
c=d
goto b
}
func Fn16146(m*base.Module,l0 int32,l1 int32){a:=m.M
var W,X,Y,b,Z,aa,c,ab,s,ac,ad,t,u,p,v,k int32
var ae,e,af,w,ag,x,ah,ai,y,aj,ak,al,am,an,f,z int32
var ao,A,ap,aq,ar,as,B,at,au,C,av,D,aw,E,l,F int32
var G,q,H,n,ax,g,ay,I,az,J,aA,aB,K,aC,aD,aE int32
var aF,aG,h,L,d,N,O,P,r,Q,o,aH,i,aI,R,aJ int32
var S,aK,aL,T,aM,aN,aO,aP,aQ,j,U,aR,V,aS,aT,aU int32
var aV,aW,aX,aY int32
W=m.G0
X=m.G4
if W-X<65536{goto j
}
Y=m.G0
m.G0=Y-32
if l1==0{goto f
}
if l0!=0{goto k
}
l:Fn16142(m,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g:aY=m.G0
m.G0=aY+32
return
j:base.Wasm_trap_unreachable()
for{}
f:goto g
m:aa= *_i32(a,uint32(l1))
switch aa-1{case 0,8:goto n
case 1,2:goto b
case 3:goto o
default:}
p:d= *_i32(a,uint32(l1)+4)
if d!=0{goto q
}
r:aW= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aW].(func(*base.Module,int32))(m,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
goto f
k:b= *_i32(a,uint32(l0)+200)
if b!=0{goto m
}
goto l
a:return
h:F= *_i32(a,uint32(l))
if 0<F{goto s
}
t: *_i32(a,uint32(l))=0
goto g
b:C= *_i32(a,uint32(b)+16)
av= *_i32(a,uint32(b)+20)
if av<=C{goto p
}
D=0
*_i32(a,uint32(l1)+8)=D
aw= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l1)+24)=aw
*_i32(a,uint32(b)+16)=C+1
*_i32(a,uint32(b)+4)=l1
E= *_i32(a,uint32(l1)+4)
if E==D{goto f
}
l=E
goto h
o:B= *_i32(a,uint32(l1)+24)
if B!=0{goto u
}
v: *_i32(a,uint32(l1)+24)=0
goto b
n:c= *_i32(a,uint32(l1)+4)
if c==0{goto b
}
ab= *_i32(a,uint32(c)+4)
if 40<ab{goto w
}
s= *_i32(a,uint32(b)+8)
ac= *_i32(a,uint32(b)+12)
if!(ac<=s){*_i32(a,uint32(l1)+8)=0
ad= *_i32(a,uint32(b))
*_i32(a,uint32(l1)+24)=ad
*_i32(a,uint32(b)+8)=s+1
*_i32(a,uint32(b))=l1
l=c
goto h
}
w:t= *_i32(a,uint32(c)+8)
if t!=0{goto x
}
y:ar= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ar].(func(*base.Module,int32))(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(l1)+4)=0
goto b
x:u= *_i32(a,uint32(c))
if 0<u{goto z
}
A=t
A:ap= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ap].(func(*base.Module,int32))(m,A)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto y
z:p=0
v=0
k=u
B:ae= *_i32(a,uint32(c)+8)
e= *_i32(a,uint32(ae+p))
if e==0{f=k
goto c
}
af= *_i32(a,uint32(e)+4)
if af!=18{f=k
goto c
}
w= *_i32(a,uint32(e))
if w==0{f=k
goto c
}
ag= *_i32(a,uint32(w)+4)
if ag==18{f=k
goto c
}
x= *_i32(a,uint32(e)+8)
if x!=0{goto C
}
D:y= *_i32(a,uint32(e)+12)
if y!=0{goto E
}
F:al= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[al].(func(*base.Module,int32))(m,e)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c))
f=an
c:z=v+1
if z<f{p=p+4
v=z
k=f
goto B
}
ao= *_i32(a,uint32(c)+8)
A=ao
goto A
C:ah= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ah].(func(*base.Module,int32))(m,x)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto D
E:aj= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aj].(func(*base.Module,int32))(m,y)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto F
u:at= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[at].(func(*base.Module,int32))(m,B)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto v
s:G=0
q=G
H=G
n=F
G:ax= *_i32(a,uint32(l)+8)
g= *_i32(a,uint32(ax+q))
if g==0{h=n
goto d
}
ay= *_i32(a,uint32(g)+4)
if ay!=18{h=n
goto d
}
I= *_i32(a,uint32(g))
if I==0{h=n
goto d
}
az= *_i32(a,uint32(I)+4)
if az==18{h=n
goto d
}
J= *_i32(a,uint32(g)+8)
if J!=0{goto H
}
I:K= *_i32(a,uint32(g)+12)
if K!=0{goto J
}
K:aE= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aE].(func(*base.Module,int32))(m,g)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG= *_i32(a,uint32(l))
h=aG
d:L=H+1
if L<h{q=q+4
H=L
n=h
goto G
}
goto t
H:aA= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aA].(func(*base.Module,int32))(m,J)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto I
J:aC= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aC].(func(*base.Module,int32))(m,K)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto K
q:N= *_i32(a,uint32(d)+8)
if N!=0{goto L
}
M:aU= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aU].(func(*base.Module,int32))(m,d)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto r
L:O= *_i32(a,uint32(d))
if 0<O{goto N
}
V=N
O:aS= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aS].(func(*base.Module,int32))(m,V)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto M
N:P=0
r=P
Q=P
o=O
P:aH= *_i32(a,uint32(d)+8)
i= *_i32(a,uint32(aH+r))
if i==0{j=o
goto e
}
aI= *_i32(a,uint32(i)+4)
if aI!=18{j=o
goto e
}
R= *_i32(a,uint32(i))
if R==0{j=o
goto e
}
aJ= *_i32(a,uint32(R)+4)
if aJ==18{j=o
goto e
}
S= *_i32(a,uint32(i)+8)
if S!=0{goto Q
}
R:T= *_i32(a,uint32(i)+12)
if T!=0{goto S
}
i:aO= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aO].(func(*base.Module,int32))(m,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(d))
j=aQ
e:U=Q+1
if U<j{r=r+4
Q=U
o=j
goto P
}
aR= *_i32(a,uint32(d)+8)
V=aR
goto O
Q:aK= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aK].(func(*base.Module,int32))(m,S)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto R
S:aM= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aM].(func(*base.Module,int32))(m,T)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto i
goto i
}
func Fn16268(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ai,aj,ak,al,am,y,z,l,A,b,n,B,an,k,ao,ap int32
var aq,ar,o,p,q,r,C,as,D,h,at,E,au,F,av,aw int32
var G,ax,ay,az,aA,H,I,c,aB,J,K,L,N,s,aC,aD int32
var t,aE,aF,u,O,P,Q,aG,R,S,T,v,i,U,aH,d int32
var aI,V,aJ,W,aK,aL,X,aM,aN,aO,aP,aQ,e,Y,aR,Z int32
var aS,aT,aa,aU,aV,ab,w,j,ac,aW,f,aX,ad,aY,ae,aZ int32
var a0,af,a1,a2,a3,a4,a5,g,ag,x,ah,a6 int32
ai=m.G0
aj=m.G4
if ai-aj<65536{goto j
}
ak=m.G0
m.G0=ak-32
al= *_i32(a,uint32(l1))
if al<=0{x=l0
goto g
}
am= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l0))
z=am
l=0
k:A=l<<2
b= *_i32(a,uint32(z+A))
if base.B2i32(y<=0)==0{goto l
}
m:I= *_i32(a,uint32(l0))
c= *_i32(a,uint32(l0)+4)
if I<c{goto n
}
if c<=0{goto o
}
if 9999999<uint32(c){goto h
}
J=10000000
K=1
L=int32(uint32(c+K)>>(uint(K)%32))
if uint32(J-L)<uint32(c){goto p
}
N=L+c
q:s=N
r:aC= *_i32(a,uint32(l0)+8)
aD= *(*int32)(unsafe.Add(a,_consts[185]))
t=m.T0[aD].(func(*base.Module,int32,int32)int32)(m,aC,s<<2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if t==0{goto h
}
*_i32(a,uint32(l0)+8)=t
*_i32(a,uint32(l0)+4)=s
aF= *_i32(a,uint32(l0))
u=aF
O=t
s: *_i32(a,uint32(l0))=u+1
*_i32(a,uint32(O+u<<2))=b
b:P= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(P+A))=0
Q=l+1
aG= *_i32(a,uint32(l1))
if Q<aG{z=P
l=Q
goto k
}
x=l0
g: *_i32(a,uint32(l1))=0
ah=x
t:a6=m.G0
m.G0=a6+32
return ah
j:base.Wasm_trap_unreachable()
for{}
h:R= *_i32(a,uint32(l0)+8)
if R!=0{goto u
}
v:aa=0
aU= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aU].(func(*base.Module,int32))(m,l0)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
ab= *_i32(a,uint32(l1))
if ab<=0{ah=aa
goto t
}
w=aa
j=ab
ac=0
w:aW= *_i32(a,uint32(l1)+8)
f= *_i32(a,uint32(aW+w))
if f==0{g=j
goto c
}
aX= *_i32(a,uint32(f)+4)
if aX!=18{g=j
goto c
}
ad= *_i32(a,uint32(f))
if ad==0{g=j
goto c
}
aY= *_i32(a,uint32(ad)+4)
if aY==18{g=j
goto c
}
ae= *_i32(a,uint32(f)+8)
if ae!=0{goto x
}
y:af= *_i32(a,uint32(f)+12)
if af!=0{goto z
}
i:a3= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[a3].(func(*base.Module,int32))(m,f)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
a5= *_i32(a,uint32(l1))
g=a5
c:ag=ac+1
if ag<g{w=w+4
j=g
ac=ag
goto w
}
x=0
goto g
l:n=0
B=y
A:an= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(an+n))
if k==b{goto b
}
ao= *_i32(a,uint32(k)+4)
if ao!=18{goto d
}
ap= *_i32(a,uint32(b)+4)
if ap!=18{goto d
}
aq= *_i32(a,uint32(k))
ar= *_i32(a,uint32(b))
if aq!=ar{goto d
}
o= *_i32(a,uint32(k)+12)
p= *_i32(a,uint32(b)+12)
if o==p{goto B
}
if o==0{goto C
}
if p==0{goto D
}
q=o
r=p
E:C=int32(*_u8(a,uint32(q)))
as=int32(*_u8(a,uint32(r)))
if C!=as{goto F
}
D=1
if C!=0{q=q+D
r=r+D
goto E
}
h=1
e:if h==0{goto d
}
at= *_i32(a,uint32(b)+4)
if at!=18{goto b
}
E= *_i32(a,uint32(b))
if E==0{goto b
}
au= *_i32(a,uint32(E)+4)
if au==18{goto b
}
F= *_i32(a,uint32(b)+8)
if F!=0{goto G
}
H:G= *_i32(a,uint32(b)+12)
if G!=0{goto I
}
J:az= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[az].(func(*base.Module,int32))(m,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
d:H=B-1
if H!=0{n=n+4
B=H
goto A
}
goto m
B:h=1
goto e
C:h=0
goto e
D:h=0
goto e
F:h=0
goto e
G:av= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[av].(func(*base.Module,int32))(m,F)
a=m.M
aw=m.ExcPending
if aw==0{goto H
}
a:return 0
I:ax= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ax].(func(*base.Module,int32))(m,G)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto J
n:aB= *_i32(a,uint32(l0)+8)
u=I
O=aB
goto s
o:s=10
goto r
p:N=J
goto q
u:S= *_i32(a,uint32(l0))
if 0<S{goto K
}
Z=R
L:aS= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aS].(func(*base.Module,int32))(m,Z)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto v
K:T=0
v=T
i=S
U=T
M:aH= *_i32(a,uint32(l0)+8)
d= *_i32(a,uint32(aH+v))
if d==0{e=i
goto f
}
aI= *_i32(a,uint32(d)+4)
if aI!=18{e=i
goto f
}
V= *_i32(a,uint32(d))
if V==0{e=i
goto f
}
aJ= *_i32(a,uint32(V)+4)
if aJ==18{e=i
goto f
}
W= *_i32(a,uint32(d)+8)
if W!=0{goto N
}
O:X= *_i32(a,uint32(d)+12)
if X!=0{goto P
}
Q:aO= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aO].(func(*base.Module,int32))(m,d)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(l0))
e=aQ
f:Y=U+1
if Y<e{v=v+4
i=e
U=Y
goto M
}
aR= *_i32(a,uint32(l0)+8)
Z=aR
goto L
N:aK= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aK].(func(*base.Module,int32))(m,W)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto O
P:aM= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aM].(func(*base.Module,int32))(m,X)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto Q
x:aZ= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aZ].(func(*base.Module,int32))(m,ae)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto y
z:a1= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[a1].(func(*base.Module,int32))(m,af)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto i
goto i
}
func Fn16726(m*base.Module,l0 int32)int32{a:=m.M
var V,W,X,v,Y,w,n,x,y,Z,b,z,i,e,aa,A int32
var ab,B,ac,ad,C,ae,af,g,ag,D,ah,ai,E,q,aj,F int32
var h,G,r,ak,H,j,I,al,am,an,J,ao,ap,aq,K,o int32
var L,ar,N,O,P,as,at,au,av,aw,ax,ay,az,aA,c,f int32
var k,aB,aC,s,t,aD,aE,aF,aG,aH,aI,Q,aJ,R,p,aK int32
var aL,l,S,T,aM,aN,aO,U,d,u,aP int32
V=m.G0
W=m.G4
if V-W<65536{goto g
}
X=m.G0
m.G0=X-32
v= *_i32(a,uint32(l0)+984)
Y= *_i32(a,uint32(l0)+988)
if uint32(Y)<=uint32(v){d=1
goto b
}
*(*int32)(unsafe.Add(a,_consts[82]))=0
w=l0+60
n=w+v*28
x=n+16
y= *_i32(a,uint32(l0)+40)
if y!=0{goto h
}
O=n
P=x
i:Fn17928(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
Fn17929(m,9125522,1910,8598787)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn16699(m,l0,80,128)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
c=O
f= -2
k=P
c:aB= *_i32(a,uint32(c)+20)
if aB==0{goto d
}
aC=int32(*_u8(a,uint32(l0)+56))
if aC&2==0{goto d
}
s= *_i32(a,uint32(k))
t=Fn18826(m,s,9125522,1943)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if t==0{goto j
}
if s!=0{goto k
}
l:Q=0
*_i32(a,uint32(c)+20)=Q
*_i32(a,uint32(c)+12)=Q
*_i32(a,uint32(c))=t
d:aJ= *_i32(a,uint32(l0)+8)
if aJ==0{d=f
goto b
}
*_i32(a,uint32(k))=0
R= *_i32(a,uint32(l0)+984)
p=R+1
*_i32(a,uint32(l0)+984)=p
aK= *_i32(a,uint32(l0)+988)
if p!=aK{d=f
goto b
}
aL=int32(*_u8(a,uint32(l0)+56))
if aL&16==0{d=f
goto b
}
if p!=0{goto m
}
n: *_i32(a,uint32(l0)+988)=0
u=f
e:aP=m.G0
m.G0=aP+32
return u
g:base.Wasm_trap_unreachable()
for{}
b:u=d
goto e
o:av= *_i32(a,uint32(l0)+40)
aw= *_i32(a,uint32(av)+28)
if aw&8!=0{c=b
f=0
k=e
goto c
}
Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9125522,1904,8598787)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *(*int32)(unsafe.Add(a,_consts[82]))
Fn17930(m,2,az,8910820,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=b
f= -2
k=e
goto c
h:Z= *_i32(a,uint32(n)+16)
b=n
z=y
i=Z
e=x
p:aa= *_i32(a,uint32(l0)+2684)
A= *_i32(a,uint32(aa)+68)
if A!=0{goto q
}
C=z
r:ae= *_i32(a,uint32(b))
af= *_i32(a,uint32(b)+12)
g=Fn17210(m,C,ae+af,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if g<0{goto o
}
D=1
if g!=0{q=D
goto f
}
if i==0{q=D
goto f
}
ah= *_i32(a,uint32(l0)+40)
ai= *_i32(a,uint32(ah)+28)
if ai&8!=0{goto s
}
E= -2
t:q=E
f:if g==i{goto u
}
if g==0{c=b
f=q
k=e
goto c
}
ao= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ao+g
ap= *_i32(a,uint32(e))
*_i32(a,uint32(e))=ap-g
aq= *_i32(a,uint32(l0)+984)
K=aq
v: *(*int32)(unsafe.Add(a,_consts[82]))=0
o=w+K*28
L=o+16
ar= *_i32(a,uint32(o)+16)
N= *_i32(a,uint32(l0)+40)
if N!=0{b=o
z=N
i=ar
e=L
goto p
}
O=o
P=L
goto i
q:ab= *_i32(a,uint32(b)+24)
B=m.T0[A].(func(*base.Module,int32,int32)int32)(m,l0,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if B!=1{d=B
goto b
}
ad= *_i32(a,uint32(l0)+40)
C=ad
goto r
a:return 0
s:E=0
goto t
u: *_i32(a,uint32(e))=0
aj= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=aj+i
F= *_i32(a,uint32(l0)+984)
h=F+1
*_i32(a,uint32(l0)+984)=h
G= *_i32(a,uint32(l0)+988)
if uint32(h)<uint32(G){K=h
goto v
}
r=1
if h!=G{d=r
goto b
}
ak=int32(*_u8(a,uint32(l0)+56))
if ak&16==0{d=r
goto b
}
if h!=0{goto w
}
x: *_i32(a,uint32(l0)+988)=0
d=r
goto b
w:H=h
j=l0+F*28+60
y:I=j+20
al= *_i32(a,uint32(I))
if al!=0{goto z
}
am= *_i32(a,uint32(j))
Fn18829(m,am,9125522,136)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
A: *_i32(a,uint32(j))=0
J=H-1
if J!=0{H=J
j=j-28
goto y
}
goto x
z: *_i32(a,uint32(I))=0
goto A
j:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9125522,1945,8598787)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
Fn16699(m,l0,80,786691)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
u= -2
goto e
k:aH= *_i32(a,uint32(c))
aI= *_i32(a,uint32(c)+12)
base.MemoryCopy(m,t,aH+aI,s)
goto l
m:l=R*28+l0+60
S=p
B:T=l+20
aM= *_i32(a,uint32(T))
if aM!=0{goto C
}
aN= *_i32(a,uint32(l))
Fn18829(m,aN,9125522,136)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
D: *_i32(a,uint32(l))=0
U=S-1
if U!=0{l=l-28
S=U
goto B
}
goto n
C: *_i32(a,uint32(T))=0
goto D
}
func Fn16950(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var V,o,W,X,f,Y,Z,x,aa,ab,ac,y,ad,ae,z,af int32
var ag,d,ah,g,A,ai,aj,B,ak,al,h,i,C,am,an,ao int32
var p,ap,D,c,aq,ar,as,E,at,F,j,e,k,G,H,au int32
var I,av,J,aw,ax,q,r,s,K,ay,az,L,N,aA,aB,t int32
var aC,aD,aE,u,aF,O,P,v,aG,Q,aH,aI,aJ,aK,R,S int32
var l,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,T,aY int32
var aZ,w,a0,n,a1,a2,a3,U,a4,a5,b int32
V=m.G0
o=V-16
m.G0=o
W= *_i32(a,uint32(l0)+464)
if W!=0{goto j
}
f=1
k:Y= *_i32(a,uint32(l0)+60)
if Y==0{goto c
}
Z= *_i32(a,uint32(l0)+2720)
x= *_i32(a,uint32(Z)+52)
if x!=0{goto l
}
m:ac= *_i32(a,uint32(l0)+2616)
if ac!=4{goto n
}
o:y= *_i32(a,uint32(l0)+12)
ad= *_i32(a,uint32(y)+116)
ae=int32(*_u8(a,uint32(ad)+40))
if ae&8!=0{goto c
}
z= *_i32(a,uint32(y))
if z<772{goto c
}
if z==65536{goto c
}
af=Fn16951(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto c
}
b=0
b:m.G0=o+16
return b
j:X= *_i32(a,uint32(l0)+596)
f=base.B2i32(X==0)
goto k
c:d= *_i32(a,uint32(l0)+12)
ah= *_i32(a,uint32(d)+116)
g= *_i32(a,uint32(ah)+40)
if g&8!=0{h=d
i=g
goto e
}
A= *_i32(a,uint32(d))
if A<772{h=d
i=g
goto e
}
if A==65536{h=d
i=g
goto e
}
ai=Fn16670(m,l0+2708)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto p
}
B= *_i32(a,uint32(l0)+12)
ak= *_i32(a,uint32(B)+116)
al= *_i32(a,uint32(ak)+40)
h=B
i=al
e:if i&8!=0{goto g
}
C= *_i32(a,uint32(h))
if C<772{goto g
}
if C!=65536{goto h
}
g:am= *_i32(a,uint32(l0)+300)
if am!=0{goto h
}
Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9133899,865,9070511)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
p=0
Fn16899(m,l0,10,154,p,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
b=p
goto b
l:aa= *_i32(a,uint32(l0)+2728)
m.T0[x].(func(*base.Module,int32,int32))(m,aa,0)
a=m.M
ab=m.ExcPending
if ab==0{goto m
}
a:return 0
n: *_i32(a,uint32(l0)+140)=1
goto o
f:n=1
a1= *_i32(a,uint32(l0)+464)
if a1==0{b=n
goto b
}
a2= *_i32(a,uint32(l0)+596)
if a2==0{b=n
goto b
}
a3= *_i32(a,uint32(l0)+2720)
U= *_i32(a,uint32(a3)+56)
if U==0{b=n
goto b
}
a4= *_i32(a,uint32(l0)+2728)
m.T0[U].(func(*base.Module,int32,int32))(m,a4,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
b=n
goto b
p:Fn17928(m)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn17929(m,9133899,859,9070511)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
w=0
Fn16899(m,l0,10,182,w,w)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b=w
goto b
h:D=0
*_i32(a,uint32(l0)+300)=D
c= *_i32(a,uint32(l0)+596)
aq= *_i32(a,uint32(l1)+8)
if c!=aq{goto q
}
F= *_i32(a,uint32(l1))
j=l0+468
e=0
if c==e{goto r
}
if c!=1{goto s
}
s=e
K=e
t:ay=int32(*_u8(a,uint32(F+s)))
az=int32(*_u8(a,uint32(j+s)))
L=K|(ay^az)
u:N=L
v:if N!=0{goto w
}
if 65<=uint32(c){goto x
}
O= *_i32(a,uint32(l0)+60)
if O!=0{goto y
}
if c!=0{goto z
}
A: *_i32(a,uint32(l0)+896)=c
B:P= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(P)+116)
aG=int32(*_u8(a,uint32(v)+40))
if aG&8!=0{goto d
}
Q= *_i32(a,uint32(P))
if Q<772{goto d
}
if Q==65536{goto d
}
if O!=0{goto C
}
l=0
aL= *_i32(a,uint32(v)+4)
aM=m.T0[aL].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,l0+1144,l0+1080,l,o+12)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM==0{b=l
goto b
}
aO=Fn16650(m,l0)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if aO==0{b=l
goto b
}
aQ=int32(*_u8(a,uint32(l0)+225))
if aQ&32==0{goto D
}
i:aW=Fn16925(m,l0)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
T=base.B2i32(aW!=0)
if T&f!=0{goto f
}
b=T
goto b
q:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9133899,873,9070511)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
E=0
Fn16899(m,l0,50,111,E,E)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b=D
goto b
r:N=0
goto v
s:k=e
G=e
E:H=F+k
au=int32(*_u8(a,uint32(H)))
I=j+k
av=int32(*_u8(a,uint32(I)))
J=1
aw=int32(*_u8(a,uint32(H+J)))
ax=int32(*_u8(a,uint32(I+J)))
q=G|(au^av)|(aw^ax)
r=k+2
if c&-2!=r{k=r
G=q
goto E
}
if c&1==0{L=q
goto u
}
s=r
K=q
goto t
w:Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9133899,887,9070511)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
t=0
Fn16899(m,l0,51,149,t,t)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
b=t
goto b
x:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9133899,895,9070511)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
u=0
Fn16899(m,l0,80,786691,u,u)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
b=u
goto b
y:if c!=0{goto F
}
G: *_i32(a,uint32(l0)+828)=c
goto B
F:base.MemoryCopy(m,l0+764,j,c)
goto G
z:base.MemoryCopy(m,l0+832,j,c)
goto A
d:if f!=0{goto f
}
b=1
goto b
C:aH= *_i32(a,uint32(l0)+2616)
if aH==4{goto d
}
aI= *_i32(a,uint32(v)+8)
aJ=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,l0,289)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
R=0
S=base.B2i32(aJ!=R)
if S&f==R{b=S
goto b
}
goto f
D:aR= *_i32(a,uint32(l0)+12)
aS= *_i32(a,uint32(aR)+116)
aT= *_i32(a,uint32(aS)+8)
aU=m.T0[aT].(func(*base.Module,int32,int32)int32)(m,l0,273)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{b=l
goto b
}
goto i
goto i
}
func Fn17325(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var w,ay,b,I,J,j,k,az,aA,e,f,c,x,K,y,L int32
var g,h,N,O,z,P,Q,A,R,S,T,U,V,l,aB,W int32
var B,X,C,Y,D,Z,aa,ab,ac,ad,n,ae,aC,o,af,ag int32
var E,F,p,ah,ai,aD,q,aj,ak,aE,r,al,am,an,ao,i int32
var ap,aF,s,aq,G,H,t,ar,as,aG,u,at,au,aH,v,av int32
var aw,ax,d int32
w=0
ay=m.G0
b=ay-16
if l1!=0{goto c
}
I=w
d:if I==0{goto e
}
j= *_i32(a,uint32(l1))
k= *_i32(a,uint32(l0))
az=int32(*_u8(a,uint32(l0)+16))
if az&4==0{goto f
}
g:e= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l1)+4)
if e<f{goto h
}
c=f
i:if c<=0{n=w
goto j
}
x=k
K=w
y=j
L=c
k:g= *_i32(a,uint32(x))
h= *_i32(a,uint32(y))
N=g^h
O=31
z=(g-h^h|N^g)>>(uint(O)%32)
*_i32(a,uint32(b)+12)=z
P= -1
Q=z^P
*_i32(a,uint32(b)+12)=Q
A=(h^(g^(h-g)|N))>>(uint(O)%32)
*_i32(a,uint32(b)+12)=A
R=A^P
*_i32(a,uint32(b)+12)=R
S=1
T=R&(z|K&Q)|A&S
U=4
V=L-S
if V!=0{x=x+U
K=T
y=y+U
L=V
goto k
}
n=T
j:if e<=f{i=n
goto b
}
ae=e-c
if ae&1!=0{goto l
}
E=n
F=c
m:if ae==1{i=E
goto b
}
p=k+F<<2
ah=e-F
ai=E
n:aD= *_i32(a,uint32(p))
if aD!=0{goto o
}
q= -1
p: *_i32(a,uint32(b)+12)=q
aj= -1
ak=q^aj
*_i32(a,uint32(b)+12)=ak
aE= *_i32(a,uint32(p+4))
if aE!=0{goto q
}
r=aj
r: *_i32(a,uint32(b)+12)=r
al=r^ -1
*_i32(a,uint32(b)+12)=al
am=1
an=al&am|r&(ak&am|ai&q)
ao=ah-2
if ao!=0{p=p+8
ah=ao
ai=an
goto n
}
i=an
b:if f<=e{d=i
goto a
}
ap=f-c
if ap&1!=0{goto s
}
G=i
H=c
t:if ap==1{d=G
goto a
}
t=j+H<<2
ar=f-H
as=G
u:aG= *_i32(a,uint32(t))
if aG!=0{goto v
}
u= -1
w: *_i32(a,uint32(b)+12)=u
at= -1
au=u^at
*_i32(a,uint32(b)+12)=au
aH= *_i32(a,uint32(t+4))
if aH!=0{goto x
}
v=at
y: *_i32(a,uint32(b)+12)=v
av=v^ -1
*_i32(a,uint32(b)+12)=av
aw=av|v&(au|as&u)
ax=ar-2
if ax!=0{t=t+8
ar=ax
as=aw
goto u
}
d=aw
a:return d
c:I=l0
goto d
e:J=0
return base.B2i32(l1==J)-base.B2i32(l0==J)
z:l= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(l1)+4)
W=l-aB
if W!=0{d=W
goto a
}
B=0
if l<=B{d=B
goto a
}
X=l<<2-4
C=X+j
Y=l+1
D=k+X
A:Z= *_i32(a,uint32(D))
aa= *_i32(a,uint32(C))
if Z==aa{goto B
}
if uint32(aa)<uint32(Z){goto C
}
ad= -1
D:d=ad
goto a
f:aA=int32(*_u8(a,uint32(l1)+16))
if aA&4==0{goto z
}
goto g
h:c=e
goto i
B:ab=4
ac=Y-1
if 2<=ac{C=C-ab
Y=ac
D=D-ab
goto A
}
d=B
goto a
C:ad=1
goto D
l:aC= *_i32(a,uint32(k+c<<2))
if aC!=0{goto E
}
o= -1
F: *_i32(a,uint32(b)+12)=o
af=o^ -1
*_i32(a,uint32(b)+12)=af
ag=1
E=af&ag|o&n
F=c+ag
goto m
E:o=0
goto F
o:q=0
goto p
q:r=0
goto r
s:aF= *_i32(a,uint32(j+c<<2))
if aF!=0{goto G
}
s= -1
H: *_i32(a,uint32(b)+12)=s
aq=s^ -1
*_i32(a,uint32(b)+12)=aq
G=aq|s&i
H=c+1
goto t
G:s=0
goto H
v:u=0
goto w
x:v=0
goto y
}
func Fn18036(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var c,s,t,u,d,v,w,h,x,i,y,z,A,j,B,e int32
var C,D,k,E,F,l,f,G,H,n,I,J,o,p,K,q int32
var L,N,g,O,P,Q,r,R,b int32
c=0
s=m.G0
t=m.G4
if s-t<65536{goto c
}
u=m.G0
d=u-16
m.G0=d
if l4<0{goto d
}
if l2!=0{goto e
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133085,665,8896452)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=0
Fn17930(m,6,786690,r,r)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b=c
b:m.G0=d+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9133085,658,8896452)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
h=0
Fn17930(m,6,221,h,h)
a=m.M
x=m.ExcPending
if x==0{b=c
goto b
}
a:return 0
e:i=0
*_i32(a,uint32(l2))=i
y= *_i32(a,uint32(l0)+4)
if y==i{goto f
}
e= *_i32(a,uint32(l0))
if e==0{goto g
}
F= *_i32(a,uint32(e)+36)
if F==0{goto h
}
l= *_i32(a,uint32(e)+56)
if l!=0{goto i
}
j:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133085,686,8896452)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
Fn17930(m,6,189,n,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=c
goto b
f:Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9133085,671,8896452)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
j=0
Fn17930(m,6,148,j,j)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
b=c
goto b
g:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9133085,676,8896452)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k=0
Fn17930(m,6,131,k,k)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
b=c
goto b
h:b=c
goto b
k:J= *_i32(a,uint32(l0)+144)
if f!=1{goto l
}
o=0
m:p=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,J,l1,d+12,o+l4,l3,l4)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if p==0{b=c
goto b
}
q= *_i32(a,uint32(d)+12)
if q<0{goto n
}
*_i32(a,uint32(l2))=q
b=p
goto b
i:f= *_i32(a,uint32(e)+4)
if 0<f{goto k
}
goto j
l:o=f
goto m
n:Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133085,696,8896452)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,6,189,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b=g
goto b
}
func Fn18612(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,K,L,N,e,k,O,r,i,P,Q,R,s,S,t,j int32
var u,v,T,U,V,W,X,Y,Z,aa,w,ab,ac,x,ad,ae int32
var y,g,b,af,c,z,l,ag,ah,ai,aj,ak,al,am,an,A int32
var ao,ap,aq,ar,as,at,au,av,aw,h,ax,ay,az,aA,B,aB int32
var aC,aD,C,n,aE,aF,D,aG,aH,aI,E,aJ,aK,d,F,aL int32
var aM,G,aN,H,I,J,aO,aP,aQ,aR,aS,o,p,aT,aU,f int32
_,_=al,av
q=0
K=m.G0
L=m.G4
if K-L<65536{goto j
}
N=m.G0
e=N-16
m.G0=e
k= -1
if l1==0{f=k
goto b
}
if l0==0{n=q
goto c
}
O=int32(*_u8(a,uint32(l0)))
if O&6==0{goto k
}
r= *_i32(a,uint32(l1))
if r!=0{t=r
j=q
goto d
}
i=Fn18566(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l1))=i
if i!=0{t=i
j=i
goto d
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9126013,123,8892930)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
s=0
Fn17930(m,6,524294,s,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=k
b:m.G0=e+16
return f
j:base.Wasm_trap_unreachable()
for{}
e:if o==0{goto l
}
*_i32(a,uint32(l1))=0
Fn18570(m,o)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f=p
goto b
f:aR= *_i32(a,uint32(l1))
aS= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(aR))=aS
o=j
p=0
goto e
m: *_i32(a,uint32(l0)+52)=0
goto f
n:d= *_i32(a,uint32(l1))
F= *_i32(a,uint32(d)+8)
if F==0{goto o
}
H=F
p:I= *_i32(a,uint32(d)+16)
if I!=0{goto q
}
r:J= *_i32(a,uint32(H)+88)
if J!=0{goto s
}
t: *_i32(a,uint32(d)+12)=0
g:aP= *_i32(a,uint32(l1))
aQ= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(aP))=aQ
f=1
goto b
k:Fn17928(m)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
Fn17929(m,9126013,195,8892930)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
E=0
Fn17930(m,6,151,E,E)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn18570(m,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
f=k
goto b
c:Fn17928(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn17929(m,9126013,191,8892930)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
D=0
Fn17930(m,6,150,D,D)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
o=n
p= -2
goto e
d:u= *_i32(a,uint32(l0)+20)
if u==0{n=j
goto c
}
*_i32(a,uint32(l0)+56)=2
*_i32(a,uint32(l0)+52)=e+8
v= *_i32(a,uint32(l0)+64)
if v!=0{goto u
}
y=u
g=t
v:b= *_i32(a,uint32(l0)+16)
af=m.G0
c=af-32
m.G0=c
z= *_i32(a,uint32(b)+16)
if z!=0{goto w
}
l=9844351
x:ag= *_i32(a,uint32(b)+80)
if ag==0{goto y
}
al=Fn17932(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(b)+80)
A=m.T0[an].(func(*base.Module,int32,int32,int32)int32)(m,y,11589,l0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if A!=0{goto h
}
ap=Fn17934(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto h
}
Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9128906,468,8764990)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+20)=l
*_i32(a,uint32(c)+16)=at
Fn17930(m,6,233,8608733,c+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
h:av=Fn17935(m)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
h=A
z:m.G0=c+32
if h!=0{goto A
}
B:Fn18439(m,b,h)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
C=0
C: *_i32(a,uint32(l0)+52)=0
if C!=0{goto n
}
goto f
a:return 0
u:T= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(e)+4)=T
U= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0)+8)
W=Fn18564(m,v,U,e+4,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(e)+4)
if Y==0{n=j
goto c
}
Z= *_i32(a,uint32(l0)+20)
aa= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(aa)+60)
if w==0{x=1
goto D
}
ab=m.T0[w].(func(*base.Module,int32,int32)int32)(m,Z,W)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
x=ab
D:if x==0{goto m
}
ad= *_i32(a,uint32(l0)+20)
ae= *_i32(a,uint32(l1))
y=ad
g=ae
goto v
w:l=z
goto x
y:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9128906,460,8764990)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c)+4)=l
*_i32(a,uint32(c))=aj
Fn17930(m,6,236,8608733,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=0
goto z
E: *_i32(a,uint32(g)+52)=h
Fn18418(m,g)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
C=h
goto C
A:if g==0{goto i
}
if b==0{goto i
}
ax=Fn18562(m,g,b)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax!=0{goto E
}
i:Fn17928(m)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn17929(m,9133552,65,8412346)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
B=0
Fn17930(m,6,786691,B,B)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto B
o:aL= *_i32(a,uint32(d)+16)
if aL==0{goto g
}
aM= *_i32(a,uint32(d))
G=Fn18383(m,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if G==0{goto g
}
H=G
goto p
q: *_i32(a,uint32(d)+16)=0
*_i32(a,uint32(d)+12)=I
goto r
s:m.T0[J].(func(*base.Module,int32))(m,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto t
l:Fn18570(m,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
f=p
goto b
}
func Fn18758(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,P,Q,R,r,t,u,S,b,T,i,v,x,U,w,V int32
var y,h,z,k,W,c,A,d,X,Y,Z,aa,l,B,e,ab int32
var ac,ad,ae,n,C,f,af,ag,ah,ai,o,D,g,aj,ak,al int32
var am,p,an,q,ao,ap,E,aq,ar,as,at,F,au,G,av,aw int32
var ax,ay,az,aA,j int32
var H,I,J,K,L,N,O int64
s=0
P=m.G0
Q=m.G4
if P-Q<65536{goto j
}
R=m.G0
r=R-16
m.G0=r
t=l0+36
u= *_i32(a,uint32(t))
S= *_i32(a,uint32(l0)+20)
if S!=0{j=s
goto b
}
b=Fn18827(m,16,9131873,489)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(r)+12)=b
if b==0{j=s
goto b
}
i=l1<<1
v=b+4
x=Fn18722(m,i,v)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if x!=0{h=x
goto h
}
w=Fn18720(m,i,64,9131873,166)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(v))=w
if w!=0{h=w
goto h
}
y=0
*_i32(a,uint32(b))=y
E=y
k:Fn18829(m,E,9131873,566)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn18829(m,b,9131873,567)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
j=s
b:m.G0=r+16
return j
j:base.Wasm_trap_unreachable()
for{}
a:return 0
i: *_i32(a,uint32(t))=b
Fn18759(m,u)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j=1
goto b
c:av= *_i32(a,uint32(b)+4)
Fn18829(m,av,9131873,525)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
Fn18829(m,b,9131873,526)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn18758(m,l0,i)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
j=ay
goto b
l: *_i32(a,uint32(l0)+40)=i
as= *_i32(a,uint32(l0)+24)
if as!=0{goto i
}
at= *_i32(a,uint32(r+12))
*_i32(a,uint32(t))=at
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(q)+4)=u
*_i32(a,uint32(q))=11614
au= *_i32(a,uint32(F))
*_i32(a,uint32(F))=q
*_i32(a,uint32(q)+8)=au
G=1
*_i32(a,uint32(l0)+48)=G
j=G
goto b
h:z=l1<<7
if z!=0{goto m
}
n:k=i-1
*_i64(a,uint32(b)+8)=base.I64_extend_i32_u(k)
*_i32(a,uint32(b))=h
H=int64(*_u32(a,uint32(l0)+40))
if H!=0{goto o
}
p:an= *_i32(a,uint32(l0)+24)
if an!=0{goto q
}
q=Fn19026(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if q!=0{goto l
}
ap= *_i32(a,uint32(v))
E=ap
goto k
m:base.MemoryFill(m,h,int32(0),z)
goto n
o:W= *_i32(a,uint32(u))
c=W
I=H
r:A= *_i32(a,uint32(c+8))
if A!=0{goto s
}
t:B= *_i32(a,uint32(c+24))
if B!=0{goto u
}
v:C= *_i32(a,uint32(c+40))
if C!=0{goto w
}
x:D= *_i32(a,uint32(c+56))
if D!=0{goto y
}
z:O=I-1
if O!=0{c=c- -64
I=O
goto r
}
goto p
s:J= *_i64(a,uint32(c))
d=h+k&base.I32_wrap_i64(J)<<6
X= *_i32(a,uint32(d)+8)
if X==0{l=d
goto d
}
Y= *_i32(a,uint32(d)+24)
if Y==0{goto A
}
Z= *_i32(a,uint32(d)+40)
if Z==0{goto B
}
aa= *_i32(a,uint32(d)+56)
if aa!=0{goto c
}
l=d+48
d: *_i64(a,uint32(l))=J
*_i32(a,uint32(l)+8)=A
goto t
A:l=d+16
goto d
B:l=d+32
goto d
u:K= *_i64(a,uint32(c+16))
e=h+k&base.I32_wrap_i64(K)<<6
ab= *_i32(a,uint32(e)+8)
if ab==0{n=e
goto e
}
ac= *_i32(a,uint32(e)+24)
if ac==0{goto C
}
ad= *_i32(a,uint32(e)+40)
if ad==0{goto D
}
ae= *_i32(a,uint32(e)+56)
if ae!=0{goto c
}
n=e+48
e: *_i64(a,uint32(n))=K
*_i32(a,uint32(n)+8)=B
goto v
C:n=e+16
goto e
D:n=e+32
goto e
w:L= *_i64(a,uint32(c+32))
f=h+k&base.I32_wrap_i64(L)<<6
af= *_i32(a,uint32(f)+8)
if af==0{o=f
goto f
}
ag= *_i32(a,uint32(f)+24)
if ag==0{goto E
}
ah= *_i32(a,uint32(f)+40)
if ah==0{goto F
}
ai= *_i32(a,uint32(f)+56)
if ai!=0{goto c
}
o=f+48
f: *_i64(a,uint32(o))=L
*_i32(a,uint32(o)+8)=C
goto x
E:o=f+16
goto f
F:o=f+32
goto f
y:N= *_i64(a,uint32(c+48))
g=h+k&base.I32_wrap_i64(N)<<6
aj= *_i32(a,uint32(g)+8)
if aj==0{p=g
goto g
}
ak= *_i32(a,uint32(g)+24)
if ak==0{goto G
}
al= *_i32(a,uint32(g)+40)
if al==0{goto H
}
am= *_i32(a,uint32(g)+56)
if am!=0{goto c
}
p=g+48
g: *_i64(a,uint32(p))=N
*_i32(a,uint32(p)+8)=D
goto z
G:p=g+16
goto g
H:p=g+32
goto g
q: *_i32(a,uint32(l0)+40)=i
goto i
}
func Fn19118(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bk,cC,v,bl,cD,bm,bn,S,h,T,w,bo,U,bp,bq,A int32
var B,br,bs,cE,f,i,cF,cG,j,V,cH,W,X,bt,cI,bu int32
var bv,bw,Y,Z,cJ,aa,bx,ab,ac,by,cK,ad,ae,cL,cM,k int32
var cN,cO,l,af,cP,ag,ah,bz,cQ,bA,bB,bC,ai,aj,cR,ak int32
var bD,al,am,bE,cS,an,ao,bF,bG,ap,n,aq,x,bH,ar,bI int32
var bJ,C,D,bK,bL,cT,c,cU,cV,o,as,cW,at,au,bM,cX int32
var bN,bO,bP,av,aw,cY,ax,bQ,ay,az,bR,cZ,aA,c0,c1,bS int32
var c2,c3,c4,p,aB,c5,aC,aD,bT,c6,bU,bV,bW,aE,aF,c7 int32
var aG,bX,aH,aI,bY,c8,aJ,E,c9,da,db,bZ,dc,b0,b1,aK int32
var q,aL,y,b2,aM,b3,b4,F,G,b5,b6,dd,r,de,df,s int32
var aN,dg,aO,aP,b7,dh,b8,b9,ca,aQ,aR,di,aS,cb,aT,aU int32
var cc,dj,aV,g,dk,dl,e,aW,dm,dn,aX,aY,cd,do,ce,cf int32
var cg,aZ,a0,dp,a1,ch,H,d,dq,dr,t,ds,dt,du,u,a2 int32
var dv,a3,a4,ci,dw,cj,ck,cl,a5,a6,dx,a7,cm,a8,a9,cn int32
var dy,ba,I,dz,dA,co,dB,dC,bb,dD,dE,dF,bc,dG,dH,dI int32
var dJ,bd,dK,cp,cq,dL,z,be,bf,cr,cs,J,bg,dM,ct,dN int32
var bh,dO,dP,cu,dQ,cv,cw,dR,cx,dS,bi,cy,cz,dT,dU,bj int32
var dV,dW,dX,cA,dY,b int32
var cB,K,L,N,O,P,Q,R int64
_,_,_,_,_,_,_=cF,cN,cU,c3,de,dk,dt
bk=0
cC=m.G0
v=cC-16
m.G0=v
*_i32(a,uint32(l1)+16)=bk
cB=0
*_i64(a,uint32(l1)+8)=cB
*_i64(a,uint32(l1))=cB
bl=1
if l0==bk{b=bl
goto b
}
cD=int32(*_u8(a,uint32(l0)))
switch cD{case 0,10:b=bl
goto b
default:}
bm=9361762
bn=int32(*_u8(a,uint32(l0)))
if bn==0{goto t
}
S=l0+1
h=bm
T=9
w=bn
u:bo=int32(*_u8(a,uint32(h)))
if w!=bo{A=h
B=w
goto c
}
if bo==0{A=h
B=w
goto c
}
if T==0{A=h
B=w
goto c
}
U=1
bp=h+U
bq=int32(*_u8(a,uint32(S)))
if bq!=0{S=S+U
h=bp
T=T-U
w=bq
goto u
}
A=bp
B=0
c:br=A
bs=B
v:cE=int32(*_u8(a,uint32(br)))
if bs-cE==0{goto w
}
Fn17928(m)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn17929(m,9133923,529,9241801)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
bj=0
Fn17930(m,9,107,bj,bj)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
b=bj
b:m.G0=v+16
return b
x:Fn17928(m)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn17929(m,9133923,554,9241801)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
cA=0
Fn17930(m,9,105,cA,cA)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
b=f
goto b
t:br=bm
bs=0
goto v
w:f=0
i=l0+10
cF=9844178
cG=m.G0
j=cG-32
K=0
*_i64(a,uint32(j)+24)=K
*_i64(a,uint32(j)+16)=K
*_i64(a,uint32(j)+8)=K
*_i64(a,uint32(j))=K
V=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if V==f{goto y
}
cH=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if cH!=0{goto z
}
ac=0
A:by=ac+1
cK=int32(*_u8(a,uint32(i+ac)))
if cK==V{ac=by
goto A
}
ad=by-1
h:ae=ad+i
cL=int32(*_u8(a,uint32(ae)))
if cL!=52{b=f
goto b
}
cM=int32(*_u8(a,uint32(ae)+1))
if cM!=44{b=f
goto b
}
k=ae+2
cN=9844178
cO=m.G0
l=cO-32
L=0
*_i64(a,uint32(l)+24)=L
*_i64(a,uint32(l)+16)=L
*_i64(a,uint32(l)+8)=L
*_i64(a,uint32(l))=L
af=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if af==0{goto B
}
cP=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if cP!=0{goto C
}
am=0
D:bE=am+1
cS=int32(*_u8(a,uint32(k+am)))
if cS==af{am=bE
goto D
}
an=bE-1
i:ao=an+k
bF=9315260
bG=int32(*_u8(a,uint32(ao)))
if bG==0{goto E
}
ap=ao+1
n=bF
aq=8
x=bG
F:bH=int32(*_u8(a,uint32(n)))
if x!=bH{C=n
D=x
goto d
}
if bH==0{C=n
D=x
goto d
}
if aq==0{C=n
D=x
goto d
}
ar=1
bI=n+ar
bJ=int32(*_u8(a,uint32(ap)))
if bJ!=0{ap=ap+ar
n=bI
aq=aq-ar
x=bJ
goto F
}
C=bI
D=0
d:bK=C
bL=D
G:cT=int32(*_u8(a,uint32(bK)))
if bL-cT==0{goto H
}
I:Fn17928(m)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17929(m,9133923,540,9241801)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
bS=0
Fn17930(m,9,106,bS,bS)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
b=f
goto b
y:ad=0
goto h
z:W=9844179
X=V
J:bt=j+int32(uint32(X)>>3)&28
cI= *_i32(a,uint32(bt))
bu=1
*_i32(a,uint32(bt))=int32(int64(cI)|int64(bu<<(uint(X)%32)))
bv=int32(*_u8(a,uint32(W)))
if bv!=0{W=W+bu
X=bv
goto J
}
bw=int32(*_u8(a,uint32(i)))
if bw==0{ab=i
goto j
}
Y=i
Z=bw
K:cJ= *_i32(a,uint32(j+int32(uint32(Z)>>3)&28))
if int32(uint32(cJ)>>(uint(Z)%32))&1==0{ab=Y
goto j
}
aa=Y+1
bx=int32(*_u8(a,uint32(aa)))
if bx!=0{Y=aa
Z=bx
goto K
}
ab=aa
j:ad=ab-i
goto h
L:c3=9718168
c4=m.G0
p=c4-32
O=0
*_i64(a,uint32(p)+24)=O
*_i64(a,uint32(p)+16)=O
*_i64(a,uint32(p)+8)=O
*_i64(a,uint32(p))=O
aB=int32(*(*uint8)(unsafe.Add(a,_consts[188])))
if aB==0{goto M
}
c5=int32(*(*uint8)(unsafe.Add(a,_consts[189])))
if c5!=0{goto N
}
aI=0
O:bY=aI+1
c8=int32(*_u8(a,uint32(c+aI)))
if c8==aB{aI=bY
goto O
}
aJ=bY-1
k:E=aJ+c
c9=int32(*_u8(a,uint32(E)))
if c9!=10{goto P
}
b0=9361275
b1=int32(*_u8(a,uint32(E+1)))
if b1==0{goto Q
}
aK=E+2
q=b0
aL=8
y=b1
R:b2=int32(*_u8(a,uint32(q)))
if y!=b2{F=q
G=y
goto e
}
if b2==0{F=q
G=y
goto e
}
if aL==0{F=q
G=y
goto e
}
aM=1
b3=q+aM
b4=int32(*_u8(a,uint32(aK)))
if b4!=0{aK=aK+aM
q=b3
aL=aL-aM
y=b4
goto R
}
F=b3
G=0
e:b5=F
b6=G
S:dd=int32(*_u8(a,uint32(b5)))
if b6-dd!=0{goto x
}
r=E+10
de=9844178
df=m.G0
s=df-32
P=0
*_i64(a,uint32(s)+24)=P
*_i64(a,uint32(s)+16)=P
*_i64(a,uint32(s)+8)=P
*_i64(a,uint32(s))=P
aN=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if aN==0{goto T
}
dg=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if dg!=0{goto U
}
aU=0
V:cc=aU+1
dj=int32(*_u8(a,uint32(r+aU)))
if dj==aN{aU=cc
goto V
}
aV=cc-1
l:g=aV+r
dk=9510908
dl=m.G0
e=dl-32
m.G0=e
aW=int32(*(*uint8)(unsafe.Add(a,_consts[190])))
if aW!=0{goto W
}
X:dn=Fn37989(m,g,base.I32_extend8_s(aW))
a=m.M
H=dn
f:m.G0=e+32
d=H-g+g
dq=int32(*_u8(a,uint32(d)))
dr=0
*_u8(a,uint32(d))=uint8(dr)
t=Fn18474(m,g)
a=m.M
ds=m.ExcPending
if ds!=0{goto a
}
*_i32(a,uint32(l1))=t
*_u8(a,uint32(d))=uint8(dq)
dt=9844178
du=m.G0
u=du-32
R=0
*_i64(a,uint32(u)+24)=R
*_i64(a,uint32(u)+16)=R
*_i64(a,uint32(u)+8)=R
*_i64(a,uint32(u))=R
a2=int32(*(*uint8)(unsafe.Add(a,_consts[186])))
if a2==0{goto Y
}
dv=int32(*(*uint8)(unsafe.Add(a,_consts[187])))
if dv!=0{goto Z
}
a9=0
aa:cn=a9+1
dy=int32(*_u8(a,uint32(d+a9)))
if dy==a2{a9=cn
goto aa
}
ba=cn-1
m:I=ba+d
*_i32(a,uint32(v)+12)=I
if t==0{goto ab
}
if t==0{goto ac
}
dC= *_i32(a,uint32(t)+12)
bb=dC
ad:if 0<bb{goto ae
}
if bb!=0{goto g
}
dH=int32(*_u8(a,uint32(I)))
if dH!=44{goto g
}
Fn17928(m)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn17929(m,9133923,580,9241801)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
bd=0
Fn17930(m,9,130,bd,bd)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
b=bd
goto b
B:an=0
goto i
C:ag=9844179
ah=af
af:bz=l+int32(uint32(ah)>>3)&28
cQ= *_i32(a,uint32(bz))
bA=1
*_i32(a,uint32(bz))=int32(int64(cQ)|int64(bA<<(uint(ah)%32)))
bB=int32(*_u8(a,uint32(ag)))
if bB!=0{ag=ag+bA
ah=bB
goto af
}
bC=int32(*_u8(a,uint32(k)))
if bC==0{al=k
goto n
}
ai=k
aj=bC
ag:cR= *_i32(a,uint32(l+int32(uint32(aj)>>3)&28))
if int32(uint32(cR)>>(uint(aj)%32))&1==0{al=ai
goto n
}
ak=ai+1
bD=int32(*_u8(a,uint32(ak)))
if bD!=0{ai=ak
aj=bD
goto ag
}
al=ak
n:an=al-k
goto i
E:bK=bF
bL=0
goto G
H:c=ao+9
cU=9836294
cV=m.G0
o=cV-32
N=0
*_i64(a,uint32(o)+24)=N
*_i64(a,uint32(o)+16)=N
*_i64(a,uint32(o)+8)=N
*_i64(a,uint32(o))=N
as=int32(*(*uint8)(unsafe.Add(a,_consts[191])))
if as==0{goto ah
}
cW=int32(*(*uint8)(unsafe.Add(a,_consts[192])))
if cW!=0{goto ai
}
az=0
aj:bR=az+1
cZ=int32(*_u8(a,uint32(c+az)))
if cZ==as{az=bR
goto aj
}
aA=bR-1
o:if aA!=0{goto L
}
goto I
ah:aA=0
goto o
ai:at=9836295
au=as
ak:bM=o+int32(uint32(au)>>3)&28
cX= *_i32(a,uint32(bM))
bN=1
*_i32(a,uint32(bM))=int32(int64(cX)|int64(bN<<(uint(au)%32)))
bO=int32(*_u8(a,uint32(at)))
if bO!=0{at=at+bN
au=bO
goto ak
}
bP=int32(*_u8(a,uint32(c)))
if bP==0{ay=c
goto p
}
av=c
aw=bP
al:cY= *_i32(a,uint32(o+int32(uint32(aw)>>3)&28))
if int32(uint32(cY)>>(uint(aw)%32))&1==0{ay=av
goto p
}
ax=av+1
bQ=int32(*_u8(a,uint32(ax)))
if bQ!=0{av=ax
aw=bQ
goto al
}
ay=ax
p:aA=ay-c
goto o
a:return 0
M:aJ=0
goto k
N:aC=9718169
aD=aB
am:bT=p+int32(uint32(aD)>>3)&28
c6= *_i32(a,uint32(bT))
bU=1
*_i32(a,uint32(bT))=int32(int64(c6)|int64(bU<<(uint(aD)%32)))
bV=int32(*_u8(a,uint32(aC)))
if bV!=0{aC=aC+bU
aD=bV
goto am
}
bW=int32(*_u8(a,uint32(c)))
if bW==0{aH=c
goto q
}
aE=c
aF=bW
an:c7= *_i32(a,uint32(p+int32(uint32(aF)>>3)&28))
if int32(uint32(c7)>>(uint(aF)%32))&1==0{aH=aE
goto q
}
aG=aE+1
bX=int32(*_u8(a,uint32(aG)))
if bX!=0{aE=aG
aF=bX
goto an
}
aH=aG
q:aJ=aH-c
goto k
P:Fn17928(m)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn17929(m,9133923,545,9241801)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
bZ=0
Fn17930(m,9,112,bZ,bZ)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
b=f
goto b
Q:b5=b0
b6=0
goto S
T:aV=0
goto l
U:aO=9844179
aP=aN
ao:b7=s+int32(uint32(aP)>>3)&28
dh= *_i32(a,uint32(b7))
b8=1
*_i32(a,uint32(b7))=int32(int64(dh)|int64(b8<<(uint(aP)%32)))
b9=int32(*_u8(a,uint32(aO)))
if b9!=0{aO=aO+b8
aP=b9
goto ao
}
ca=int32(*_u8(a,uint32(r)))
if ca==0{aT=r
goto r
}
aQ=r
aR=ca
ap:di= *_i32(a,uint32(s+int32(uint32(aR)>>3)&28))
if int32(uint32(di)>>(uint(aR)%32))&1==0{aT=aQ
goto r
}
aS=aQ+1
cb=int32(*_u8(a,uint32(aS)))
if cb!=0{aQ=aS
aR=cb
goto ap
}
aT=aS
r:aV=aT-r
goto l
aq:Q=0
*_i64(a,uint32(e)+24)=Q
*_i64(a,uint32(e)+16)=Q
*_i64(a,uint32(e)+8)=Q
*_i64(a,uint32(e))=Q
aX=9510909
aY=aW
ar:cd=e+int32(uint32(aY)>>3)&28
do= *_i32(a,uint32(cd))
ce=1
*_i32(a,uint32(cd))=int32(int64(do)|int64(ce<<(uint(aY)%32)))
cf=int32(*_u8(a,uint32(aX)))
if cf!=0{aX=aX+ce
aY=cf
goto ar
}
cg=int32(*_u8(a,uint32(g)))
if cg==0{H=g
goto f
}
aZ=g
a0=cg
as:dp= *_i32(a,uint32(e+int32(uint32(a0)>>3)&28))
if int32(uint32(dp)>>(uint(a0)%32))&1!=0{H=aZ
goto f
}
a1=aZ+1
ch=int32(*_u8(a,uint32(a1)))
if ch!=0{aZ=a1
a0=ch
goto as
}
H=a1
goto f
W:dm=int32(*(*uint8)(unsafe.Add(a,_consts[193])))
if dm!=0{goto aq
}
goto X
Y:ba=0
goto m
Z:a3=9844179
a4=a2
at:ci=u+int32(uint32(a4)>>3)&28
dw= *_i32(a,uint32(ci))
cj=1
*_i32(a,uint32(ci))=int32(int64(dw)|int64(cj<<(uint(a4)%32)))
ck=int32(*_u8(a,uint32(a3)))
if ck!=0{a3=a3+cj
a4=ck
goto at
}
cl=int32(*_u8(a,uint32(d)))
if cl==0{a8=d
goto s
}
a5=d
a6=cl
au:dx= *_i32(a,uint32(u+int32(uint32(a6)>>3)&28))
if int32(uint32(dx)>>(uint(a6)%32))&1==0{a8=a5
goto s
}
a7=a5+1
cm=int32(*_u8(a,uint32(a7)))
if cm!=0{a5=a7
a6=cm
goto au
}
a8=a7
s:ba=a8-d
goto m
ab:Fn17928(m)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
Fn17929(m,9133923,572,9241801)
a=m.M
dA=m.ExcPending
if dA!=0{goto a
}
co=0
Fn17930(m,9,114,co,co)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
b=f
goto b
g:cp=v+12
cq=l1+4
if t==0{goto av
}
dL= *_i32(a,uint32(t)+12)
z=dL
aw:be= *_i32(a,uint32(cp))
if 0<z{goto ax
}
cy=be
ay: *_i32(a,uint32(cp))=cy
cz=1
az:b=cz
goto b
ac:bb=0
goto ad
ae: *_i32(a,uint32(v)+12)=I+1
dD=int32(*_u8(a,uint32(I)))
if dD==44{goto g
}
Fn17928(m)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn17929(m,9133923,577,9241801)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
bc=0
Fn17930(m,9,129,bc,bc)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
b=bc
goto b
av:z=0
goto aw
ax:if z!=0{goto aA
}
aB:bf=1
cr=z<<(uint(bf)%32)
if cr<=bf{goto aC
}
cs=cr
aD:J=0
bg=0
aE:dM=int32(*_u8(a,uint32(J+be)))
ct=(dM-48)&255
if uint32(ct)<=54{goto aF
}
bh= -1
aG:if bh<0{goto aH
}
cv=1
cw=cq+int32(uint32(J)>>(uint(cv)%32))
dR=int32(*_u8(a,uint32(cw)))
cx=4
dS=int32(int64(dR)|int64(bh<<(uint((bg^-1)&cx)%32)))
*_u8(a,uint32(cw))=uint8(dS)
bi=J+cv
if cs!=bi{J=bi
bg=bg+cx
goto aE
}
cy=bi+be
goto ay
aA:base.MemoryFill(m,cq,int32(0),z)
goto aB
aC:cs=bf
goto aD
aF:dN= *_i32(a,uint32(ct<<2)+uint32(_consts[194]))
bh=dN
goto aG
aH:Fn17928(m)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn17929(m,9133923,602,8438264)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
cu=0
Fn17930(m,9,103,cu,cu)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
cz=0
goto az
}
func Fn19401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var I,fN,fO,fP,x,ar,as,at,fQ,cs,fR,au,J,ct,cu,cv int32
var av,cw,cx,aw,ax,cy,cz,ay,az,cA,aA,aB,cB,aC,aD,cC int32
var cD,cE,cF,cG,cH,cI,cJ,fS,aE,cK,cL,aF,cM,aG,aH,cN int32
var aI,aJ,cO,aK,aL,cP,cQ,aM,fT,fU,cR,fV,q,r,aN,fW int32
var d,cS,cT,K,L,fX,fY,s,t,g,aO,cU,aP,cV,y,z int32
var cW,cX,aQ,cY,cZ,aR,c0,c1,c2,c3,c4,N,fZ,c5,aS,c6 int32
var aT,c7,aU,c8,c9,da,db,dc,O,dd,f0,P,de,df,aV,aW int32
var Q,dg,dh,f1,R,di,dj,f2,S,dk,dl,dm,dn,A,do,f3 int32
var T,dp,aX,aY,U,dq,dr,f4,V,ds,dt,f5,W,du,dv,dw int32
var o,dx,f6,f7,dy,f8,B,aZ,a0,a1,f9,dz,ga,a2,X,dA int32
var dB,dC,a3,dD,dE,a4,a5,dF,dG,a6,a7,dH,a8,a9,dI,ba int32
var bb,dJ,dK,dL,dM,dN,dO,dP,dQ,gb,bc,dR,dS,bd,dT,be int32
var bf,dU,bg,bh,dV,bi,bj,dW,dX,bk,C,bl,bm,bn,gc,dY int32
var gd,bo,Y,dZ,d0,d1,bp,d2,d3,bq,br,d4,d5,bs,bt,d6 int32
var bu,bv,d7,bw,bx,d8,d9,ea,eb,ec,ed,ee,ef,ge,by,eg int32
var eh,bz,ei,bA,bB,ej,bC,bD,ek,bE,bF,el,em,bG,gf,gg int32
var en,gh,l,gi,b,gj,gk,n,gl,bH,gm,D,bI,bJ,bK,gn int32
var eo,gp,bL,Z,ep,eq,er,bM,es,et,bN,bO,eu,ev,bP,bQ int32
var ew,bR,bS,ex,bT,bU,ey,ez,eA,eB,eC,eD,eE,eF,gq,bV int32
var eG,eH,bW,eI,bX,bY,eJ,bZ,b0,eK,b1,b2,eL,eM,b3,c int32
var f,gr,gs,aa,gt,gu,gv,gw,gx,gy,eN,gz,eO,gA,gB,eP int32
var gC,gD,gE,eQ,gF,gG,b4,b5,gH,gI,eR,E,gJ,gK,gL,gM int32
var eS,eT,eU,b6,eV,eW,ab,b7,b8,gN,gO,u,b9,gP,e,eX int32
var eY,ac,ad,gQ,gR,v,w,h,ca,eZ,cb,e0,F,G,e1,e2 int32
var cc,e3,e4,cd,e5,e6,e7,e8,e9,ae,gS,fa,ce,fb,cf,fc int32
var cg,fd,fe,ff,fg,fh,af,fi,gT,ag,fj,fk,ch,ci,ah,fl int32
var fm,gU,ai,fn,fo,gV,aj,fp,fq,fr,fs,H,ft,gW,ak,fu int32
var cj,ck,al,fv,fw,gX,am,fx,fy,gY,an,fz,fA,fB,p,fC int32
var gZ,g0,fD,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,hd int32
var he,fE,i,j,k,fF,hf,fG,cl,hg,ao,fH,ap,cm,cn,fI int32
var fJ,hh,hi,co,cp,cq,fK,hj,hk,cr,hl,hm,fL,fM,hn,ho int32
var aq,hp int32
I=0
fN=m.G0
fO=m.G4
if fN-fO<65536{goto t
}
fP=m.G0
m.G0=fP-32
x= *_i32(a,uint32(l3)+16)
ar=0
as= *_i32(a,uint32(x)+4)
at=as-1
fQ=int32(*_u8(a,uint32(x)+16))
if fQ&4!=0{goto u
}
if as==0{goto v
}
fS= *_i32(a,uint32(x))
aE= *_i32(a,uint32(fS+at<<2))
cK=0
cL=16
aF=int32(uint32(aE)>>(uint(cL)%32))
if aF!=0{goto w
}
cM=cK
x:if aF!=0{goto y
}
aG=aE
z:aH=int32(uint32(aG)>>8)
if aH!=0{goto A
}
cN=0
B:if aH!=0{goto C
}
aI=aG
D:aJ=int32(uint32(aI)>>4)
if aJ!=0{goto E
}
cO=0
F:if aJ!=0{goto G
}
aK=aI
H:aL=int32(uint32(aK)>>2)
if aL!=0{goto I
}
cP=0
J:if aL!=0{goto K
}
cQ=aK
L:aM=at<<5|base.B2i32(aE!=cK)|cM|cN|cO|cP+base.B2i32(1<uint32(cQ))
h:if 16385<=aM{goto M
}
q= *_i32(a,uint32(l3)+16)
r= *_i32(a,uint32(l3)+20)
aN=0
fW=m.G0
d=fW-16
if r!=0{goto N
}
cS=aN
O:if cS==0{goto P
}
K= *_i32(a,uint32(r))
L= *_i32(a,uint32(q))
fX=int32(*_u8(a,uint32(q)+16))
if fX&4==0{goto Q
}
R:s= *_i32(a,uint32(q)+4)
t= *_i32(a,uint32(r)+4)
if s<t{goto S
}
g=t
T:if g<=0{O=aN
goto U
}
aO=L
cU=aN
aP=K
cV=g
V:y= *_i32(a,uint32(aO))
z= *_i32(a,uint32(aP))
cW=y^z
cX=31
aQ=(y-z^z|cW^y)>>(uint(cX)%32)
*_i32(a,uint32(d)+12)=aQ
cY= -1
cZ=aQ^cY
*_i32(a,uint32(d)+12)=cZ
aR=(z^(y^(z-y)|cW))>>(uint(cX)%32)
*_i32(a,uint32(d)+12)=aR
c0=aR^cY
*_i32(a,uint32(d)+12)=c0
c1=1
c2=c0&(aQ|cU&cZ)|aR&c1
c3=4
c4=cV-c1
if c4!=0{aO=aO+c3
cU=c2
aP=aP+c3
cV=c4
goto V
}
O=c2
U:if s<=t{A=O
goto i
}
dd=s-g
if dd&1!=0{goto W
}
aV=O
aW=g
X:if dd==1{A=aV
goto i
}
Q=L+aW<<2
dg=s-aW
dh=aV
Y:f1= *_i32(a,uint32(Q))
if f1!=0{goto Z
}
R= -1
aa: *_i32(a,uint32(d)+12)=R
di= -1
dj=R^di
*_i32(a,uint32(d)+12)=dj
f2= *_i32(a,uint32(Q+4))
if f2!=0{goto ab
}
S=di
ac: *_i32(a,uint32(d)+12)=S
dk=S^ -1
*_i32(a,uint32(d)+12)=dk
dl=1
dm=dk&dl|S&(dj&dl|dh&R)
dn=dg-2
if dn!=0{Q=Q+8
dg=dn
dh=dm
goto Y
}
A=dm
i:if t<=s{o=A
goto c
}
do=t-g
if do&1!=0{goto ad
}
aX=A
aY=g
ae:if do==1{o=aX
goto c
}
U=K+aY<<2
dq=t-aY
dr=aX
af:f4= *_i32(a,uint32(U))
if f4!=0{goto ag
}
V= -1
ah: *_i32(a,uint32(d)+12)=V
ds= -1
dt=V^ds
*_i32(a,uint32(d)+12)=dt
f5= *_i32(a,uint32(U+4))
if f5!=0{goto ai
}
W=ds
aj: *_i32(a,uint32(d)+12)=W
du=W^ -1
*_i32(a,uint32(d)+12)=du
dv=du|W&(dt|dr&V)
dw=dq-2
if dw!=0{U=U+8
dq=dw
dr=dv
goto af
}
o=dv
c:dx=o
ak:if dx<=0{goto al
}
B= *_i32(a,uint32(l3)+16)
aZ=0
a0= *_i32(a,uint32(B)+4)
a1=a0-1
f9=int32(*_u8(a,uint32(B)+16))
if f9&4!=0{goto am
}
if a0==0{goto an
}
gb= *_i32(a,uint32(B))
bc= *_i32(a,uint32(gb+a1<<2))
dR=0
dS=16
bd=int32(uint32(bc)>>(uint(dS)%32))
if bd!=0{goto ao
}
dT=dR
ap:if bd!=0{goto aq
}
be=bc
ar:bf=int32(uint32(be)>>8)
if bf!=0{goto as
}
dU=0
at:if bf!=0{goto au
}
bg=be
av:bh=int32(uint32(bg)>>4)
if bh!=0{goto aw
}
dV=0
ax:if bh!=0{goto ay
}
bi=bg
az:bj=int32(uint32(bi)>>2)
if bj!=0{goto aA
}
dW=0
aB:if bj!=0{goto aC
}
dX=bi
aD:bk=a1<<5|base.B2i32(bc!=dR)|dT|dU|dV|dW+base.B2i32(1<uint32(dX))
j:if bk<3073{goto k
}
C= *_i32(a,uint32(l3)+20)
bl=0
bm= *_i32(a,uint32(C)+4)
bn=bm-1
gc=int32(*_u8(a,uint32(C)+16))
if gc&4!=0{goto aE
}
if bm==0{goto aF
}
ge= *_i32(a,uint32(C))
by= *_i32(a,uint32(ge+bn<<2))
eg=0
eh=16
bz=int32(uint32(by)>>(uint(eh)%32))
if bz!=0{goto aG
}
ei=eg
aH:if bz!=0{goto aI
}
bA=by
aJ:bB=int32(uint32(bA)>>8)
if bB!=0{goto aK
}
ej=0
aL:if bB!=0{goto aM
}
bC=bA
aN:bD=int32(uint32(bC)>>4)
if bD!=0{goto aO
}
ek=0
aP:if bD!=0{goto aQ
}
bE=bC
aR:bF=int32(uint32(bE)>>2)
if bF!=0{goto aS
}
el=0
aT:if bF!=0{goto aU
}
em=bE
aV:bG=bn<<5|base.B2i32(by!=eg)|ei|ej|ek|el+base.B2i32(1<uint32(em))
l:if bG<65{goto k
}
Fn17928(m)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
Fn17929(m,9127193,127,8473110)
a=m.M
gg=m.ExcPending
if gg!=0{goto a
}
en=0
Fn17930(m,4,101,en,en)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
aq= -1
e:hp=m.G0
m.G0=hp+32
return aq
t:base.Wasm_trap_unreachable()
for{}
u:cs= *_i32(a,uint32(x)+8)
if 0<cs{goto aW
}
cI=ar
aX:if as!=0{goto aY
}
cJ=0
aZ:aM=cJ
goto h
aW:fR= *_i32(a,uint32(x))
au=fR
J=at
ct=ar
cu=cs
cv=ar
a0:if J!=0{goto a1
}
av= -1
a2:cw=0
cx=16
aw= *_i32(a,uint32(au))
ax=int32(uint32(aw)>>(uint(cx)%32))
if ax!=0{goto a3
}
cy=cw
a4:cz=0
if ax!=0{goto a5
}
ay=aw
a6:az=int32(uint32(ay)>>8)
if az!=0{goto a7
}
cA=cz
a8:if az!=0{goto a9
}
aA=ay
ba:aB=int32(uint32(aA)>>4)
if aB!=0{goto bb
}
cB=0
bc:if aB!=0{goto bd
}
aC=aA
be:aD=int32(uint32(aC)>>2)
if aD!=0{goto bf
}
cC=0
bg:if aD!=0{goto bh
}
cD=aC
bi:if J!=0{goto bj
}
cE=cy|base.B2i32(aw!=cz)|cA|cB|cC+base.B2i32(1<uint32(cD))
bk:cF=(av^-1)&32+ct+cE
cG=1
cH=cu-cG
if cH!=0{au=au+4
J=J-cG
ct=cF
cu=cH
cv=av
goto a0
}
cI=cF
goto aX
a1:av=cv
goto a2
a3:cy=cx
goto a4
a5:ay=ax
goto a6
a7:cA=8
goto a8
a9:aA=az
goto ba
bb:cB=4
goto bc
bd:aC=aB
goto be
bf:cC=2
goto bg
bh:cD=aD
goto bi
bj:cE=cw
goto bk
aY:cJ=cI
goto aZ
v:aM=0
goto h
w:cM=cL
goto x
y:aG=aF
goto z
A:cN=8
goto B
C:aI=aH
goto D
E:cO=4
goto F
G:aK=aJ
goto H
I:cP=2
goto J
K:cQ=aL
goto L
M:Fn17928(m)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
Fn17929(m,9127193,115,8473110)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
cR=0
Fn17930(m,4,105,cR,cR)
a=m.M
fV=m.ExcPending
if fV==0{aq= -1
goto e
}
a:return 0
N:cS=q
goto O
P:cT=0
dx=base.B2i32(r==cT)-base.B2i32(q==cT)
goto ak
bl:N= *_i32(a,uint32(q)+4)
fZ= *_i32(a,uint32(r)+4)
c5=N-fZ
if c5!=0{o=c5
goto c
}
aS=0
if N<=aS{o=aS
goto c
}
c6=N<<2-4
aT=c6+K
c7=N+1
aU=L+c6
bm:c8= *_i32(a,uint32(aU))
c9= *_i32(a,uint32(aT))
if c8==c9{goto bn
}
if uint32(c9)<uint32(c8){goto bo
}
dc= -1
bp:o=dc
goto c
Q:fY=int32(*_u8(a,uint32(r)+16))
if fY&4==0{goto bl
}
goto R
S:g=s
goto T
bn:da=4
db=c7-1
if 2<=db{aT=aT-da
c7=db
aU=aU-da
goto bm
}
o=aS
goto c
bo:dc=1
goto bp
W:f0= *_i32(a,uint32(L+g<<2))
if f0!=0{goto bq
}
P= -1
br: *_i32(a,uint32(d)+12)=P
de=P^ -1
*_i32(a,uint32(d)+12)=de
df=1
aV=de&df|P&O
aW=g+df
goto X
bq:P=0
goto br
Z:R=0
goto aa
ab:S=0
goto ac
ad:f3= *_i32(a,uint32(K+g<<2))
if f3!=0{goto bs
}
T= -1
bt: *_i32(a,uint32(d)+12)=T
dp=T^ -1
*_i32(a,uint32(d)+12)=dp
aX=dp|T&A
aY=g+1
goto ae
bs:T=0
goto bt
ag:V=0
goto ah
ai:W=0
goto aj
al:Fn17928(m)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
Fn17929(m,9127193,120,8473110)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
dy=0
Fn17930(m,4,101,dy,dy)
a=m.M
f8=m.ExcPending
if f8!=0{goto a
}
aq= -1
goto e
k:l= -1
gi= *_i32(a,uint32(l3)+4)
b=Fn17281(m,gi)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
if b==0{i=I
j=I
k=l
goto b
}
Fn17286(m,b)
a=m.M
gk=m.ExcPending
if gk!=0{goto a
}
n=Fn17288(m,b)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
bH=Fn17288(m,b)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
D= *_i32(a,uint32(l3)+16)
bI=0
bJ= *_i32(a,uint32(D)+4)
bK=bJ-1
gn=int32(*_u8(a,uint32(D)+16))
if gn&4!=0{goto bu
}
if bJ==0{goto bv
}
gq= *_i32(a,uint32(D))
bV= *_i32(a,uint32(gq+bK<<2))
eG=0
eH=16
bW=int32(uint32(bV)>>(uint(eH)%32))
if bW!=0{goto bw
}
eI=eG
bx:if bW!=0{goto by
}
bX=bV
bz:bY=int32(uint32(bX)>>8)
if bY!=0{goto bA
}
eJ=0
bB:if bY!=0{goto bC
}
bZ=bX
bD:b0=int32(uint32(bZ)>>4)
if b0!=0{goto bE
}
eK=0
bF:if b0!=0{goto bG
}
b1=bZ
bH:b2=int32(uint32(b1)>>2)
if b2!=0{goto bI
}
eL=0
bJ:if b2!=0{goto bK
}
eM=b1
bL:b3=bK<<5|base.B2i32(bV!=eG)|eI|eJ|eK|eL+base.B2i32(1<uint32(eM))
m:c=base.I32_div_s(b3+7,int32(8))
f=Fn18826(m,c,9127193,138)
a=m.M
gr=m.ExcPending
if gr!=0{goto a
}
if bH==0{i=c
j=f
k=l
goto b
}
if f==0{i=c
j=f
k=l
goto b
}
switch l4-1{case 0:goto bM
default:case 2:goto bN
case 3:goto bO
}
Fn17928(m)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
Fn17929(m,9127193,156,8473110)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
eN=0
Fn17930(m,4,118,eN,eN)
a=m.M
gz=m.ExcPending
if gz!=0{goto a
}
i=c
j=f
k=l
b:if b!=0{goto bP
}
n:Fn17285(m,b)
a=m.M
hn=m.ExcPending
if hn!=0{goto a
}
Fn18831(m,j,i,9127193,221)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
aq=k
goto e
am:dz= *_i32(a,uint32(B)+8)
if 0<dz{goto bQ
}
dP=aZ
bR:if a0!=0{goto bS
}
dQ=0
bT:bk=dQ
goto j
bQ:ga= *_i32(a,uint32(B))
a2=ga
X=a1
dA=aZ
dB=dz
dC=aZ
bU:if X!=0{goto bV
}
a3= -1
bW:dD=0
dE=16
a4= *_i32(a,uint32(a2))
a5=int32(uint32(a4)>>(uint(dE)%32))
if a5!=0{goto bX
}
dF=dD
bY:dG=0
if a5!=0{goto bZ
}
a6=a4
b0:a7=int32(uint32(a6)>>8)
if a7!=0{goto b1
}
dH=dG
b2:if a7!=0{goto b3
}
a8=a6
b4:a9=int32(uint32(a8)>>4)
if a9!=0{goto b5
}
dI=0
b6:if a9!=0{goto b7
}
ba=a8
b8:bb=int32(uint32(ba)>>2)
if bb!=0{goto b9
}
dJ=0
ca:if bb!=0{goto cb
}
dK=ba
cc:if X!=0{goto cd
}
dL=dF|base.B2i32(a4!=dG)|dH|dI|dJ+base.B2i32(1<uint32(dK))
ce:dM=(a3^-1)&32+dA+dL
dN=1
dO=dB-dN
if dO!=0{a2=a2+4
X=X-dN
dA=dM
dB=dO
dC=a3
goto bU
}
dP=dM
goto bR
bV:a3=dC
goto bW
bX:dF=dE
goto bY
bZ:a6=a5
goto b0
b1:dH=8
goto b2
b3:a8=a7
goto b4
b5:dI=4
goto b6
b7:ba=a9
goto b8
b9:dJ=2
goto ca
cb:dK=bb
goto cc
cd:dL=dD
goto ce
bS:dQ=dP
goto bT
an:bk=0
goto j
ao:dT=dS
goto ap
aq:be=bd
goto ar
as:dU=8
goto at
au:bg=bf
goto av
aw:dV=4
goto ax
ay:bi=bh
goto az
aA:dW=2
goto aB
aC:dX=bj
goto aD
aE:dY= *_i32(a,uint32(C)+8)
if 0<dY{goto cf
}
ee=bl
cg:if bm!=0{goto ch
}
ef=0
ci:bG=ef
goto l
cf:gd= *_i32(a,uint32(C))
bo=gd
Y=bn
dZ=bl
d0=dY
d1=bl
cj:if Y!=0{goto ck
}
bp= -1
cl:d2=0
d3=16
bq= *_i32(a,uint32(bo))
br=int32(uint32(bq)>>(uint(d3)%32))
if br!=0{goto cm
}
d4=d2
cn:d5=0
if br!=0{goto co
}
bs=bq
cp:bt=int32(uint32(bs)>>8)
if bt!=0{goto cq
}
d6=d5
cr:if bt!=0{goto cs
}
bu=bs
ct:bv=int32(uint32(bu)>>4)
if bv!=0{goto cu
}
d7=0
cv:if bv!=0{goto cw
}
bw=bu
cx:bx=int32(uint32(bw)>>2)
if bx!=0{goto cy
}
d8=0
cz:if bx!=0{goto cA
}
d9=bw
cB:if Y!=0{goto cC
}
ea=d4|base.B2i32(bq!=d5)|d6|d7|d8+base.B2i32(1<uint32(d9))
cD:eb=(bp^-1)&32+dZ+ea
ec=1
ed=d0-ec
if ed!=0{bo=bo+4
Y=Y-ec
dZ=eb
d0=ed
d1=bp
goto cj
}
ee=eb
goto cg
ck:bp=d1
goto cl
cm:d4=d3
goto cn
co:bs=br
goto cp
cq:d6=8
goto cr
cs:bu=bt
goto ct
cu:d7=4
goto cv
cw:bw=bv
goto cx
cy:d8=2
goto cz
cA:d9=bx
goto cB
cC:ea=d2
goto cD
ch:ef=ee
goto ci
aF:bG=0
goto l
aG:ei=eh
goto aH
aI:bA=bz
goto aJ
aK:ej=8
goto aL
aM:bC=bB
goto aN
aO:ek=4
goto aP
aQ:bE=bD
goto aR
aS:el=2
goto aT
aU:em=bF
goto aV
bu:eo= *_i32(a,uint32(D)+8)
if 0<eo{goto cE
}
eE=bI
cF:if bJ!=0{goto cG
}
eF=0
cH:b3=eF
goto m
cE:gp= *_i32(a,uint32(D))
bL=gp
Z=bK
ep=bI
eq=eo
er=bI
cI:if Z!=0{goto cJ
}
bM= -1
cK:es=0
et=16
bN= *_i32(a,uint32(bL))
bO=int32(uint32(bN)>>(uint(et)%32))
if bO!=0{goto cL
}
eu=es
cM:ev=0
if bO!=0{goto cN
}
bP=bN
cO:bQ=int32(uint32(bP)>>8)
if bQ!=0{goto cP
}
ew=ev
cQ:if bQ!=0{goto cR
}
bR=bP
cS:bS=int32(uint32(bR)>>4)
if bS!=0{goto cT
}
ex=0
cU:if bS!=0{goto cV
}
bT=bR
cW:bU=int32(uint32(bT)>>2)
if bU!=0{goto cX
}
ey=0
cY:if bU!=0{goto cZ
}
ez=bT
c0:if Z!=0{goto c1
}
eA=eu|base.B2i32(bN!=ev)|ew|ex|ey+base.B2i32(1<uint32(ez))
c2:eB=(bM^-1)&32+ep+eA
eC=1
eD=eq-eC
if eD!=0{bL=bL+4
Z=Z-eC
ep=eB
eq=eD
er=bM
goto cI
}
eE=eB
goto cF
cJ:bM=er
goto cK
cL:eu=et
goto cM
cN:bP=bO
goto cO
cP:ew=8
goto cQ
cR:bR=bQ
goto cS
cT:ex=4
goto cU
cV:bT=bS
goto cW
cX:ey=2
goto cY
cZ:ez=bU
goto c0
c1:eA=es
goto c2
cG:eF=eE
goto cH
bv:b3=0
goto m
bw:eI=eH
goto bx
by:bX=bW
goto bz
bA:eJ=8
goto bB
bC:bZ=bY
goto bD
bE:eK=4
goto bF
bG:b1=b0
goto bH
bI:eL=2
goto bJ
bK:eM=b2
goto bL
f:if b8<=0{i=c
j=f
k=l
goto b
}
gN=Fn17317(m,f,c,n)
a=m.M
gO=m.ExcPending
if gO!=0{goto a
}
if gN==0{i=c
j=f
k=l
goto b
}
u= *_i32(a,uint32(l3)+16)
b9=0
gP=m.G0
e=gP-16
if u!=0{goto c3
}
eX=b9
c4:if eX==0{goto c5
}
ac= *_i32(a,uint32(u))
ad= *_i32(a,uint32(n))
gQ=int32(*_u8(a,uint32(n)+16))
if gQ&4==0{goto c6
}
c7:v= *_i32(a,uint32(n)+4)
w= *_i32(a,uint32(u)+4)
if v<w{goto c8
}
h=w
c9:if h<=0{af=b9
goto da
}
ca=ad
eZ=b9
cb=ac
e0=h
db:F= *_i32(a,uint32(ca))
G= *_i32(a,uint32(cb))
e1=F^G
e2=31
cc=(F-G^G|e1^F)>>(uint(e2)%32)
*_i32(a,uint32(e)+12)=cc
e3= -1
e4=cc^e3
*_i32(a,uint32(e)+12)=e4
cd=(G^(F^(G-F)|e1))>>(uint(e2)%32)
*_i32(a,uint32(e)+12)=cd
e5=cd^e3
*_i32(a,uint32(e)+12)=e5
e6=1
e7=e5&(cc|eZ&e4)|cd&e6
e8=4
e9=e0-e6
if e9!=0{ca=ca+e8
eZ=e7
cb=cb+e8
e0=e9
goto db
}
af=e7
da:if v<=w{H=af
goto o
}
fi=v-h
if fi&1!=0{goto dc
}
ch=af
ci=h
dd:if fi==1{H=ch
goto o
}
ah=ad+ci<<2
fl=v-ci
fm=ch
de:gU= *_i32(a,uint32(ah))
if gU!=0{goto df
}
ai= -1
dg: *_i32(a,uint32(e)+12)=ai
fn= -1
fo=ai^fn
*_i32(a,uint32(e)+12)=fo
gV= *_i32(a,uint32(ah+4))
if gV!=0{goto dh
}
aj=fn
di: *_i32(a,uint32(e)+12)=aj
fp=aj^ -1
*_i32(a,uint32(e)+12)=fp
fq=1
fr=fp&fq|aj&(fo&fq|fm&ai)
fs=fl-2
if fs!=0{ah=ah+8
fl=fs
fm=fr
goto de
}
H=fr
o:if w<=v{p=H
goto d
}
ft=w-h
if ft&1!=0{goto dj
}
cj=H
ck=h
dk:if ft==1{p=cj
goto d
}
al=ac+ck<<2
fv=w-ck
fw=cj
dl:gX= *_i32(a,uint32(al))
if gX!=0{goto dm
}
am= -1
dn: *_i32(a,uint32(e)+12)=am
fx= -1
fy=am^fx
*_i32(a,uint32(e)+12)=fy
gY= *_i32(a,uint32(al+4))
if gY!=0{goto do
}
an=fx
dp: *_i32(a,uint32(e)+12)=an
fz=an^ -1
*_i32(a,uint32(e)+12)=fz
fA=fz|an&(fy|fw&am)
fB=fv-2
if fB!=0{al=al+8
fv=fB
fw=fA
goto dl
}
p=fA
d:fC=p
dq:if 0<=fC{goto dr
}
g2=int32(*_u8(a,uint32(l3)+88))
if g2&2!=0{goto ds
}
dt:g7= *_i32(a,uint32(l3)+20)
g8= *_i32(a,uint32(l3)+16)
g9= *_i32(a,uint32(l3)+92)
ha= *_i32(a,uint32(l3)+12)
hb= *_i32(a,uint32(ha)+24)
hc=m.T0[hb].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,bH,n,g7,g8,b,g9)
a=m.M
hd=m.ExcPending
if hd!=0{goto a
}
if hc==0{i=c
j=f
k=l
goto b
}
if c<0{goto du
}
he=Fn17320(m,bH,l2,c,0,1)
a=m.M
fE=he
dv:i=c
j=f
k=fE
goto b
bM:eO= *_i32(a,uint32(l3)+4)
if c-11<l0{goto dw
}
if l0<0{goto dx
}
gG=512
*_u16(a,uint32(f))=uint16(gG)
b4=f+2
b5=c-l0-3
gH=Fn19282(m,eO,b4,b5,0)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
if gH<=0{ab=I
goto g
}
if 0<b5{goto dy
}
b6=b4
dz:eV=0
*_u8(a,uint32(b6))=uint8(eV)
eW=1
if l0==eV{ab=eW
goto g
}
base.MemoryCopy(m,b6+1,l1,l0)
ab=eW
g:b7=ab
p:b8=b7
goto f
bN:gv=Fn19399(m,f,c,l1,l0)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
b8=gv
goto f
bO:gs= *_i32(a,uint32(l3)+4)
aa=0
gt=Fn19396(m,gs,f,c,l1,l0,aa,aa,aa,aa)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
b8=gt
goto f
dw:Fn17928(m)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
Fn17929(m,9135599,132,8430662)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
eP=0
Fn17930(m,4,110,eP,eP)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
b7=0
goto p
dx:Fn17928(m)
a=m.M
gD=m.ExcPending
if gD!=0{goto a
}
Fn17929(m,9135599,135,8430662)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
eQ=0
Fn17930(m,4,181,eQ,eQ)
a=m.M
gF=m.ExcPending
if gF!=0{goto a
}
b7=0
goto p
dy:eR=0
E=b4
dA:gJ=int32(*_u8(a,uint32(E)))
if gJ==0{goto q
}
dB:eS=1
eT=E+eS
eU=eR+eS
if eU!=b5{eR=eU
E=eT
goto dA
}
b6=eT
goto dz
q:gK=Fn19282(m,eO,E,1,0)
a=m.M
gL=m.ExcPending
if gL!=0{goto a
}
if gK<=0{ab=I
goto g
}
gM=int32(*_u8(a,uint32(E)))
if gM==0{goto q
}
goto dB
c3:eX=n
goto c4
c5:eY=0
fC=base.B2i32(u==eY)-base.B2i32(n==eY)
goto dq
dC:ae= *_i32(a,uint32(n)+4)
gS= *_i32(a,uint32(u)+4)
fa=ae-gS
if fa!=0{p=fa
goto d
}
ce=0
if ae<=ce{p=ce
goto d
}
fb=ae<<2-4
cf=fb+ac
fc=ae+1
cg=ad+fb
dD:fd= *_i32(a,uint32(cg))
fe= *_i32(a,uint32(cf))
if fd==fe{goto dE
}
if uint32(fe)<uint32(fd){goto dF
}
fh= -1
dG:p=fh
goto d
c6:gR=int32(*_u8(a,uint32(u)+16))
if gR&4==0{goto dC
}
goto c7
c8:h=v
goto c9
dE:ff=4
fg=fc-1
if 2<=fg{cf=cf-ff
fc=fg
cg=cg-ff
goto dD
}
p=ce
goto d
dF:fh=1
goto dG
dc:gT= *_i32(a,uint32(ad+h<<2))
if gT!=0{goto dH
}
ag= -1
dI: *_i32(a,uint32(e)+12)=ag
fj=ag^ -1
*_i32(a,uint32(e)+12)=fj
fk=1
ch=fj&fk|ag&af
ci=h+fk
goto dd
dH:ag=0
goto dI
df:ai=0
goto dg
dh:aj=0
goto di
dj:gW= *_i32(a,uint32(ac+h<<2))
if gW!=0{goto dJ
}
ak= -1
dK: *_i32(a,uint32(e)+12)=ak
fu=ak^ -1
*_i32(a,uint32(e)+12)=fu
cj=fu|ak&H
ck=h+1
goto dk
dJ:ak=0
goto dK
dm:am=0
goto dn
do:an=0
goto dp
dr:Fn17928(m)
a=m.M
gZ=m.ExcPending
if gZ!=0{goto a
}
Fn17929(m,9127193,199,8473110)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
fD=0
Fn17930(m,4,132,fD,fD)
a=m.M
g1=m.ExcPending
if g1!=0{goto a
}
i=c
j=f
k=l
goto b
ds:g3= *_i32(a,uint32(l3)+108)
g4= *_i32(a,uint32(l3)+16)
g5=Fn17376(m,l3+92,g3,g4,b)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
if g5==0{i=c
j=f
k=l
goto b
}
goto dt
du:fE= -1
goto dv
bP:fF= *_i32(a,uint32(b)+36)
if fF!=0{goto dL
}
hf= *_i32(a,uint32(b)+24)
fG=hf-1
*_i32(a,uint32(b)+24)=fG
cl= *_i32(a,uint32(b)+32)
hg= *_i32(a,uint32(b)+20)
ao= *_i32(a,uint32(hg+fG<<2))
if uint32(cl)<=uint32(ao){goto r
}
fH= *_i32(a,uint32(b)+12)
ap=cl-ao
*_i32(a,uint32(b)+12)=fH-ap
cm=1
cn=(fH-cm)&15
if ap&cm==0{co=ap
cp=cn
goto s
}
fI=1
fJ=ap-fI
if cn!=0{co=fJ
cp=cn-fI
goto s
}
hh= *_i32(a,uint32(b)+4)
hi= *_i32(a,uint32(hh)+320)
*_i32(a,uint32(b)+4)=hi
co=fJ
cp=15
s:if cl==ao+cm{goto r
}
cq=cp
fK=co
dM:if cq==0{goto dN
}
cr=cq-1
dO:if cr!=0{goto dP
}
hl= *_i32(a,uint32(b)+4)
hm= *_i32(a,uint32(hl)+320)
*_i32(a,uint32(b)+4)=hm
fL=15
dQ:fM=fK-2
if fM!=0{cq=fL
fK=fM
goto dM
}
r: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=ao
goto n
dL: *_i32(a,uint32(b)+36)=fF-1
goto n
dN:hj= *_i32(a,uint32(b)+4)
hk= *_i32(a,uint32(hj)+320)
*_i32(a,uint32(b)+4)=hk
cr=15
goto dO
dP:fL=cr-1
goto dQ
}
func Fn21633(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,K,s,v,p,o,g,h,i,j,k,l,L,N,O,P int32
var Q,R,S,T,U,V,W,X,Y,Z,t,aa,ab,ac,b,c int32
var d,e,f,n,w,x,y,ad,z,A,ae,af,B,ag,C,D int32
var ah,ai,u,aj,ak,al,am,E,an,ao,ap,aq,ar,F,as,at int32
var au,av,aw,G,ax,ay,az,aA,H,aB,I,aC,aD,J,aE,aF int32
var q int32
r=0
K=m.G0
s=K-16
m.G0=s
if l0==r{goto c
}
if l1==0{goto f
}
v= *_i32(a,uint32(l1))
if v==0{goto f
}
p=l1
o=v
g=r
h=r
i=r
j=r
k=r
l=r
h:L=int32(*_u8(a,uint32(o)))
switch L-100{case 0:goto i
default:b=g
c=h
d=i
e=j
f=k
n=l
case 7:goto j
case 12:goto k
case 15:goto l
case 16:goto m
case 20:goto n
}
a:w=p+20
x= *_i32(a,uint32(w))
if x!=0{p=w
o=x
g=b
h=c
i=d
j=e
k=f
l=n
goto h
}
y= *_i32(a,uint32(l0))
if y==0{goto o
}
ad= *_i32(a,uint32(y)+4)
z=ad
p:if f==0{goto g
}
A=l0+4
ae=Fn20070(m,A,f,n,z)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if ae==0{goto c
}
B= *_i32(a,uint32(A))
if B==0{goto q
}
ag= *_i32(a,uint32(B)+12)
C=1
D=int32(uint32(ag)>>(uint(C)%32))&C
r:if D==0{goto g
}
Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
Fn17929(m,9130811,245,8568113)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
u=0
Fn17930(m,57,183,u,u)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
q=u
d:m.G0=s+16
return q
f:aF= *_i32(a,uint32(l0))
if aF!=0{}
s:q=1
goto d
t: *_u8(a,uint32(l0)+28)=uint8(I)
q=1
goto d
c:q=0
goto d
e:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
Fn17929(m,9111880,t,8673396)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(s))=o
Fn17930(m,57,252,9040380,s)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
goto c
n:Z=Fn37990(m,8829586,o+1)
a=m.M
if Z!=0{goto u
}
if h==0{b=g
c=p
d=i
e=j
f=k
n=l
goto a
}
t=184
goto e
m:Y=Fn37990(m,8924492,o+1)
a=m.M
if Y!=0{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
if g==0{b=p
c=h
d=i
e=j
f=k
n=l
goto a
}
t=173
goto e
l:X=Fn37990(m,9020337,o+1)
a=m.M
if X!=0{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
if i==0{b=g
c=h
d=p
e=j
f=k
n=l
goto a
}
t=162
goto e
k:W=Fn37990(m,8594314,o+1)
a=m.M
if W!=0{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
if l==0{b=g
c=h
d=i
e=j
f=k
n=p
goto a
}
t=151
goto e
j:T=int32(*_u8(a,uint32(o)+1))
if T!=101{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
U=int32(*_u8(a,uint32(o)+2))
if U!=121{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
V=int32(*_u8(a,uint32(o)+3))
if V!=0{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
if j==0{b=g
c=h
d=i
e=p
f=k
n=l
goto a
}
t=138
goto e
i:N=int32(*_u8(a,uint32(o)+1))
if N!=105{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
O=int32(*_u8(a,uint32(o)+2))
if O!=103{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
P=int32(*_u8(a,uint32(o)+3))
if P!=101{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
Q=int32(*_u8(a,uint32(o)+4))
if Q!=115{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
R=int32(*_u8(a,uint32(o)+5))
if R!=116{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
S=int32(*_u8(a,uint32(o)+6))
if S!=0{b=g
c=h
d=i
e=j
f=k
n=l
goto a
}
if k==0{b=g
c=h
d=i
e=j
f=p
n=l
goto a
}
t=99
goto e
u:b=g
c=h
d=i
e=j
f=k
n=l
goto a
b:return 0
o:z=0
goto p
g:if e!=0{goto v
}
w:if c!=0{goto x
}
y:if d!=0{goto z
}
A:if b==0{goto B
}
az=Fn18929(m,b,s+12)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if az==0{goto c
}
H= *_i32(a,uint32(s)+12)
if H==0{goto c
}
aB= *_i32(a,uint32(b)+12)
if aB!=1{goto c
}
I=int32(*_u8(a,uint32(H)))
if 249<uint32((I-71)&255){goto t
}
Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
Fn17929(m,9130811,282,8568113)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
J=0
Fn17930(m,57,138,J,J)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
goto c
q:D=0
goto r
v:ak= *_i32(a,uint32(l0)+12)
al= *_i32(a,uint32(l0)+16)
Fn18831(m,ak,al,9130811,133)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
*_i64(a,uint32(l0)+12)=0
E=0
an=Fn18914(m,e,l0+12,E,l0+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if an==0{q=E
goto d
}
goto w
x:ap= *_i32(a,uint32(l0)+20)
aq= *_i32(a,uint32(l0)+24)
Fn18831(m,ap,aq,9130811,133)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
*_i64(a,uint32(l0)+20)=0
F=0
as=Fn18914(m,c,l0+20,F,l0+24)
a=m.M
at=m.ExcPending
if at!=0{goto b
}
if as==0{q=F
goto d
}
goto y
z:au= *_i32(a,uint32(l0)+32)
av= *_i32(a,uint32(l0)+36)
Fn18831(m,au,av,9130811,133)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
*_i64(a,uint32(l0)+32)=0
G=0
ax=Fn18914(m,d,l0+32,G,l0+36)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
if ax==0{q=G
goto d
}
goto A
B:q=1
goto d
goto s
}
func Fn23116(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,ar,as,b,o,E,at,au,av,aw,ax,ay,az,aA,bE,F int32
var G,H,I,J,aB,aC,p,K,bF,aD,aE,aF,L,N,q,aG int32
var h,aH,aI,aJ,r,aK,aL,O,aM,aN,P,aO,aP,aQ,aR,i int32
var s,j,k,t,Q,aS,R,aT,aU,S,aV,T,U,V,W,aW int32
var aX,aY,aZ,c,a0,u,v,X,bG,d,Y,bH,Z,a1,bI,a2 int32
var a3,a4,aa,a5,ab,ac,bJ,a6,a7,a8,w,e,x,bK,y,a9 int32
var ba,ad,ae,af,bb,bL,bc,z,bd,bM,ag,be,bf,bN,ah int32
var ai,aj,l,A,ak,bg,B,bh,bO,bi,f,bj,bk,C,al,bl int64
var am,bm,bn,an,ao,bo,bp,bq,br,bs,bt,bu,D,bv,bw,ap int64
var bx,by,bz,bA,bB int64
var bC,n,aq,bD float64
g=0
ar=int32(*_u8(a,uint32(l0)))
as=ar-48
if 10<=uint32(as){goto k
}
aE=l0
aF=as
l:L=aE
N=aF
q=g
b:aG=1
h=L+aG
ai=base.I64_extend_i32_u(N)
m:aH=int32(*_u8(a,uint32(h)))
aI=aH-48
if 9<uint32(aI){goto n
}
r=h+1
aj=base.I64_extend_i32_u(aI)+ai*10
if uint64(aj)<1844674407370955160{h=r
ai=aj
goto m
}
aK=0
aL=int32(*_u8(a,uint32(r)))
if 246<=uint32((aL-58)&255){goto o
}
aP=r
aQ=aL
aR=aK
p:i=aP
s=aQ
j=aR
k=9
l=aj
t=0
Q=q
c:if s&255==46{goto q
}
if t==0{c=i
a0=s
u=j
v=k
B=l
goto d
}
*_i64(a,uint32(l1))=0
return 0
k:b=l0
o=ar
r:switch o&255-43{case 0:goto s
default:case 2:goto t
}
aA=1
bE=int32(*_u8(a,uint32(o)+uint32(_consts[195])))
if bE&aA!=0{goto u
}
F=b
G=o
H=aA
I=g
J=0
e:i=F
s=G
j=J
k=g
l=0
t=H
Q=I
goto c
v:aE=p
aF=aD
goto l
u:aB=b
w:aC=1
p=aB+aC
K=int32(*_u8(a,uint32(p)))
bF=int32(*_u8(a,uint32(K)+uint32(_consts[195])))
if bF&aC!=0{aB=p
goto w
}
aD=K-48
if 9<uint32(aD){b=p
o=K
goto r
}
goto v
s:aw=1
ax=b+aw
ay=int32(*_u8(a,uint32(b)+1))
az=ay-48
if uint32(az)<10{goto x
}
F=ax
G=ay
H=aw
I=g
J=0
goto e
t:E=1
at=b+E
au=int32(*_u8(a,uint32(b)+1))
av=au-48
if!(uint32(av)<10){F=at
G=au
H=1
I=E
J=0
goto e
}
L=at
N=av
q=E
goto b
x:L=ax
N=az
q=g
goto b
n:aJ=0
i=h
s=aH
j=aJ
k=aG
l=ai
t=aJ
Q=q
goto c
o:O=h+2
aM=aK
y:aN=1
P=aM+aN
aO=int32(*_u8(a,uint32(O)))
if 246<=uint32((aO-58)&255){O=O+aN
aM=P
goto y
}
aP=r+P
aQ=aO
aR=P
goto p
d:if(a0|32)&255!=101{w=c
e=u
x=v
goto f
}
X=1
bG=int32(*_u8(a,uint32(c)+1))
switch bG-43{case 0:goto z
default:d=c+X
Y=X
case 2:goto A
}
g:bH=int32(*_u8(a,uint32(d)))
Z=bH-48
if uint32(Z)<=9{goto B
}
w=d-1
e=u
x=v
f:if B==0{goto C
}
bC=float64(0)
bK=m.G0
y=bK-16
m.G0=y
if e< -348{n=bC
goto a
}
if 347<e{goto D
}
bh=base.I64_clz(B)
a9=base.I32_wrap_i64(bh)
ba=e*108853>>15
ad=a9-ba-11
if 1075<=ad{goto E
}
ae=ad
F:bO=Fn22870(m,e,y+12)
a=m.M
af= *_i32(a,uint32(y)+12)
bi=bO+base.I64_extend_i32_u(base.B2i32(af!=0))
f=32
bj=int64(uint64(bi)>>(uint(f)%64))
bk=B<<(uint(bh)%64)
C=4294967295
al=bk&C
bl=bj*al
am=int64(uint64(bk)>>(uint(f)%64))
bm=bi&C
bn=bm*am
an=bl&C+int64(uint64(bm*al)>>(uint(f)%64))+bn&C
ao=int64(uint64(bl)>>(uint(f)%64))+bj*am+int64(uint64(bn)>>(uint(f)%64))+int64(uint64(an)>>(uint(f)%64))
bo= -1
bp=base.I64_extend_i32_u(a9-(ae+ba)-3)
if ao&(bo<<(uint(bp)%64)^bo)!=0{goto G
}
if af!=0{goto H
}
bb=0
I:bq=base.I64_extend_i32_u(bb)
br=32
bs=int64(uint64(int64(uint64(al*bq)>>(uint(br)%64))+bq*am)>>(uint(br)%64))
bt=ao-base.I64_extend_i32_u(base.B2i32(uint64(an&4294967295)<uint64(bs)))
bu=base.I64_extend_i32_u(base.B2i32(1<uint32(base.I32_wrap_i64(an)-base.I32_wrap_i64(bs))))
J:D=int64(uint64(bt)>>(uint(bp)%64))
bL=base.B2i32(36028797018963965<uint64(D))
bc=ae-bL
if bc< -971{n=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
}
bv=D|bu
bw=1
if 36028797018963965<uint64(D){goto K
}
ap=bv
L:bx=2
by=1
bz=ap+int64(uint64(ap)>>(uint(bx)%64))&by+by
bA=int64(uint64(bz)>>(uint(bx)%64))
if bz&18014398509481984!=0{goto M
}
bB=bA
N:n=base.F64_reinterpret_i64(bB)
a:m.G0=y+16
z=x
aq=n
O:if Q!=0{goto P
}
bD=aq
Q: *_f64(a,uint32(l1))=bD
bd=int32(*_u8(a,uint32(w)))
if bd==0{ah=z
goto h
}
bM=int32(*_u8(a,uint32(bd)+uint32(_consts[195])))
if bM&1!=0{goto R
}
i:ah=z| -16
h:return ah
j:c=aW
a0=aX
u=aY
v=aZ|2
B=bg
goto d
q:aS=i+1
R=int32(*_u8(a,uint32(i)+1))
if 246<=uint32((R-58)&255){goto S
}
if t==0{aW=aS
aX=R
aY=j
aZ=k
bg=l
goto j
}
*_i64(a,uint32(l1))=0
return 0
S:aT=aS
aU=R
S=j
aV=k|1
A=l
T:if 1844674407370955159<uint64(A){goto U
}
T=S-1
U=aV
ak=A*10+base.I64_extend_i32_u(aU)&255-48
V:V=aT+1
W=int32(*_u8(a,uint32(V)))
if 246<=uint32((W-58)&255){aT=V
aU=W
S=T
aV=U
A=ak
goto T
}
aW=V
aX=W
aY=T
aZ=U
bg=ak
goto j
U:T=S
U=11
ak=A
goto V
z:d=c+2
Y=X
goto g
A:d=c+2
Y= -1
goto g
B:a1=d+1
bI=int32(*_u8(a,uint32(d)+1))
a2=bI-48
if uint32(a2)<=9{goto W
}
a7=a1
a8=Z
X:w=a7
e=a8*Y+u
x=v|2
goto f
W:a3=a1
a4=a2
aa=Z
Y:a5=10000
if a5<=aa{goto Z
}
ab=a4+aa*10
aa:ac=a3+1
bJ=int32(*_u8(a,uint32(ac)))
a6=bJ-48
if uint32(a6)<10{a3=ac
a4=a6
aa=ab
goto Y
}
a7=ac
a8=ab
goto X
Z:ab=a5
goto aa
C:z=x|4
aq=float64(0)
goto O
D:n=math.Float64frombits(uint64(0x7ff0000000000000))
goto a
E:if 1129<uint32(ad){n=bC
goto a
}
ae=1074
goto F
G:bt=ao
bu=1
goto J
H:bb=af^ -1
goto I
K:ap=bv&bw|int64(uint64(D)>>(uint(bw)%64))
goto L
M:bB=bA&4607182418800017407|base.I64_extend_i32_u(1075-bc)<<52
goto N
P:bD=base.F64_neg(aq)
goto Q
R:ag=w+1
ab:be=int32(*_u8(a,uint32(ag)))
bf=1
bN=int32(*_u8(a,uint32(be)+uint32(_consts[195])))
if bN&bf!=0{ag=ag+bf
goto ab
}
if be==0{ah=z
goto h
}
goto i
goto i
}
func Fn23292(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var v,U,V,g,c,W,w,X,x,Y,b,Z,aa,ab,y,z int32
var A,ac,B,ad,n,C,ae,af,ag,D,ah,ai,o,aj,p,E int32
var F,ak,al,am,an,ao,G,ap,H,I,J,aq,ar,q,K,L int32
var as,at,au,N,av,aw,ax,ay,az,O,aA,e,aB,r,j,f int32
var aC,aD,P,h,Q,aE,s,aF,aG,aH,R,t,aI,aJ,u,S int32
var T,aK,aL,d,i,aM,k,aN,aO,aP,l int32
var aQ int64
_=aI
v=0
U=m.G0
V=m.G4
if U-V<65536{goto g
}
g=m.G0
c=g+ -64
m.G0=c
W= *_i32(a,uint32(l0)+48)
if uint32(W)<uint32(l1){goto h
}
x=Fn23297(m,l0,l1,g+-4,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if x!=0{l=x
goto c
}
b= *_i32(a,uint32(c)+60)
Z=int32(*_u8(a,uint32(l0)+16))
if Z&4!=0{goto e
}
aa= *_i32(a,uint32(b)+72)
ab= *_i32(a,uint32(aa)+32)
y=1
if l1==y{goto i
}
z=y
j:if ab==z{goto e
}
*_i32(a,uint32(c)+24)=9116851
*_i32(a,uint32(c)+20)=83458
*_i32(a,uint32(c)+16)=8713303
A=11
Fn22847(m,A,9158234,g+-48)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=A
b:i= *_i32(a,uint32(b)+72)
aM=int32(*_u8(a,uint32(i)+28))
if aM&32!=0{goto k
}
Fn22906(m,i)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
l=d
c:m.G0=c- -64
return l
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(c)+8)=9116851
*_i32(a,uint32(c)+4)=83451
*_i32(a,uint32(c))=8713303
w=11
Fn22847(m,w,9158234,c)
a=m.M
X=m.ExcPending
if X==0{l=w
goto c
}
a:return 0
e:B=int32(*_u8(a,uint32(b)+9))
ad=int32(*_u16(a,uint32(b)+24))
if ad!=0{goto l
}
J=v
m:aq=int32(*_u8(a,uint32(b)+8))
if aq==0{goto n
}
if l3==0{goto d
}
N=J
o:aQ= *_i64(a,uint32(l3))
*_i64(a,uint32(l3))=aQ+base.I64_extend_i32_u(N)&65535
d:if l2!=0{goto p
}
az= *_i32(a,uint32(b)+72)
O=Fn22952(m,az)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if O!=0{d=O
goto b
}
e= *_i32(a,uint32(b)+56)
aB=int32(*_u8(a,uint32(e+B)))
r=aB|8
j=int32(*_u8(a,uint32(b)+9))
f= *_i32(a,uint32(b)+52)
aC=int32(*_u8(a,uint32(f)+24))
if aC&12==0{goto f
}
aD= *_i32(a,uint32(f)+40)
P=aD-j
if P==0{goto f
}
base.MemoryFill(m,e+j,int32(0),P)
f:h=e+j
Q=0
*_u8(a,uint32(h)+7)=uint8(Q)
*_i32(a,uint32(h)+1)=Q
*_u8(a,uint32(h))=uint8(r)
aE= *_i32(a,uint32(f)+40)
s=8
aF=int32(uint32(aE)>>(uint(s)%32))
*_u8(a,uint32(h)+5)=uint8(aF)
aG= *_i32(a,uint32(f)+40)
*_u8(a,uint32(h)+6)=uint8(aG)
aH= *_i32(a,uint32(f)+40)
if r&s!=0{goto q
}
R=12
r:t=R+j
*_i32(a,uint32(b)+20)=(aH-t)&65535
aI=Fn23198(m,b,r)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_u16(a,uint32(b)+18)=uint16(t)
*_i32(a,uint32(b)+64)=t+e
u=0
*_u8(a,uint32(b)+12)=uint8(u)
*_u16(a,uint32(b)+24)=uint16(u)
S=1
*_u8(a,uint32(b))=uint8(S)
T= *_i32(a,uint32(f)+36)
*_i32(a,uint32(b)+60)=e+T
aK=int32(*_u8(a,uint32(b)+10))
*_i32(a,uint32(b)+68)=e+aK
aL=T-S
*_u16(a,uint32(b)+26)=uint16(aL)
d=u
goto b
i:z=2
goto j
l:n=1
C=v
s:ae= *_i32(a,uint32(b)+56)
af=int32(*_u16(a,uint32(b)+26))
ag= *_i32(a,uint32(b)+64)
D=ag+n
ah=int32(*_u8(a,uint32(D-1)))
ai=int32(*_u8(a,uint32(D)))
o=ae+af&(ah<<8|ai)
aj=int32(*_u8(a,uint32(b)+8))
if aj==0{goto t
}
u:al= *_i32(a,uint32(b)+80)
m.T0[al].(func(*base.Module,int32,int32,int32))(m,b,o,g+-32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c)+44)
ao=int32(*_u16(a,uint32(c)+48))
if an!=ao{goto v
}
w:H=C+1
I=int32(*_u16(a,uint32(b)+24))
if uint32(H)<uint32(I){n=n+2
C=H
goto s
}
J=I
goto m
t:p= *_i32(a,uint32(o))
E=8
F=Fn23292(m,l0,int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(p,E),1,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if F!=0{d=F
goto b
}
goto u
v:G=Fn23302(m,b,o,g+-32)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if G!=0{d=G
goto b
}
goto w
n:ar= *_i32(a,uint32(b)+56)
q= *_i32(a,uint32(ar+B)+8)
K=8
L=Fn23292(m,l0,int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(K)%32))^base.I32_rotr(q,K),1,l3)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if L!=0{d=L
goto b
}
if l3==0{goto d
}
at=int32(*_u8(a,uint32(b)+1))
if at!=0{goto d
}
au=int32(*_u16(a,uint32(b)+24))
N=au
goto o
p:av= *_i32(a,uint32(b)+52)
aw= *_i32(a,uint32(b)+4)
ax=Fn23266(m,av,b,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=ax
goto b
q:R=s
goto r
k:k= *_i32(a,uint32(i)+20)
aN= *_i32(a,uint32(k)+144)
*_i32(a,uint32(k)+144)=i
*_i32(a,uint32(i)+16)=aN
aO= *_i32(a,uint32(k)+128)
*_i32(a,uint32(k)+128)=aO-1
l=d
goto c
}
func Fn23343(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var F,G,H,p,I,h,q,r,J,i,s,f,K,L,t,N int32
var b,O,P,j,Q,R,S,T,U,V,W,X,Y,Z,aa,ab int32
var u,v,w,x,ac,ad,y,ae,af,ag,g,ah,ai,aj,ak,al int32
var k,am,an,ao,l,ap,aq,z,ar,A,c,n,o,as int32
var at,d,au,B,C,D,E,e,av int64
_,_,_,_=V,X,ab,an
F=m.G0
G=m.G4
if F-G<65536{goto j
}
H=m.G0
m.G0=H-32
p=0
*_i32(a,uint32(l2)+8)=p
*_i64(a,uint32(l2))=0
if l1==p{goto b
}
I=Fn37997(m,l1)
a=m.M
h=I&1073741823
if uint32(h)<2{goto b
}
q=int32(*_u8(a,uint32(l1)))
if base.B2i32(q!=92)&base.B2i32(q!=47)!=0{goto b
}
r= *(*int32)(unsafe.Add(a,_consts[196]))
if r<=0{goto e
}
J= *(*int32)(unsafe.Add(a,_consts[197]))
i=J
s=r
k:f= *_i32(a,uint32(i))
K= *_i32(a,uint32(f)+52)
L=Fn37990(m,K,l1)
a=m.M
if L!=0{goto l
}
N= *_i32(a,uint32(f)+48)
*_i32(a,uint32(f)+48)=N+1
n=f
f: *_i32(a,uint32(l2)+4)=n
if l4!=0{goto m
}
n: *_i32(a,uint32(l2))=24563336
o=0
g:as=m.G0
m.G0=as+32
return o
j:base.Wasm_trap_unreachable()
for{}
c:e=0
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+48)=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
*_i32(a,uint32(c)+36)=3
av= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(c)+16)=av
n=c
goto f
h:o=A
goto g
b:ac= *(*int32)(unsafe.Add(a,_consts[199]))
if ac!=0{goto o
}
aq= *(*int32)(unsafe.Add(a,_consts[200]))
z=m.T0[aq].(func(*base.Module,int32)int32)(m,56)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if z!=0{c=z
goto c
}
i:A=7
goto h
e:b=Fn22859(m,base.I64_extend_i32_u(h+59))
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b==0{A=7
goto h
}
P= *(*int32)(unsafe.Add(a,_consts[197]))
at=int64(*(*int32)(unsafe.Add(a,_consts[196])))
j=Fn22861(m,P,at<<2+4)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if j==0{goto p
}
ab=28167208
u= *(*int32)(unsafe.Add(a,_consts[196]))
*_i32(a,uint32(j+u<<2))=b
d=0
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+16)=d
*(*int32)(unsafe.Add(a,_consts[197]))=j
v=1
*(*int32)(unsafe.Add(a,_consts[196]))=u+v
w=b+56
*_i32(a,uint32(b)+52)=w
*_i32(a,uint32(b)+36)=3
au= *(*int64)(unsafe.Add(a,_consts[198]))
*_i64(a,uint32(b)+16)=au
x=h+v
if x!=0{goto q
}
r: *_i32(a,uint32(b)+48)=1
*_i32(a,uint32(b)+28)=8
n=b
goto f
l:t=s-1
if t!=0{i=i+4
s=t
goto k
}
goto e
a:return 0
p:R= *(*int32)(unsafe.Add(a,_consts[199]))
if R!=0{goto s
}
t:Z= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[Z].(func(*base.Module,int32))(m,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
o=7
goto g
s:S= *(*int32)(unsafe.Add(a,_consts[202]))
T=m.T0[S].(func(*base.Module,int32)int32)(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=28166848
W= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=W-T
X=28166884
Y= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=Y-1
goto t
q:base.MemoryCopy(m,w,l1,x)
goto r
o:ad= *(*int32)(unsafe.Add(a,_consts[205]))
y=m.T0[ad].(func(*base.Module,int32)int32)(m,56)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *(*int32)(unsafe.Add(a,_consts[206]))
if uint32(af)<=55{goto u
}
v:B= *(*int64)(unsafe.Add(a,_consts[207]))
if B<=0{goto d
}
C=base.I64_extend_i32_s(y)
D=int64(*(*uint32)(unsafe.Add(a,_consts[203])))
if B-C<=D{goto w
}
*(*int32)(unsafe.Add(a,_consts[208]))=0
d:ag= *(*int32)(unsafe.Add(a,_consts[200]))
g=m.T0[ag].(func(*base.Module,int32)int32)(m,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto i
}
ai= *(*int32)(unsafe.Add(a,_consts[202]))
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[203]))
k=aj+al
*(*int32)(unsafe.Add(a,_consts[203]))=k
am= *(*int32)(unsafe.Add(a,_consts[209]))
if uint32(am)<uint32(k){goto x
}
y:an=28166884
ao= *(*int32)(unsafe.Add(a,_consts[204]))
l=ao+1
*(*int32)(unsafe.Add(a,_consts[204]))=l
ap= *(*int32)(unsafe.Add(a,_consts[210]))
if uint32(l)<=uint32(ap){c=g
goto c
}
*(*int32)(unsafe.Add(a,_consts[210]))=l
c=g
goto c
u: *(*int32)(unsafe.Add(a,_consts[206]))=56
goto v
w: *(*int32)(unsafe.Add(a,_consts[208]))=1
E= *(*int64)(unsafe.Add(a,_consts[211]))
if E==0{goto d
}
if D<E-C{goto d
}
goto i
x: *(*int32)(unsafe.Add(a,_consts[209]))=k
goto y
m: *_i32(a,uint32(l4))=l3|128
goto n
}
func Fn23407(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var B,q,C,l,r,D,n,E,F,s,G,o,t,u,v,H int64
var I,J,K int64
var L,N,O,P,e,c,d,i,Q,R,S,T,U,V,W,X int32
var w,j,k,Y,Z,x,b,h,aa,ab,ac,ad,ae,p,g,f int32
var af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au int32
var av,aw,ax,ay,az,aA,aB,y,aC,aD,aE,aF,z,aG,aH,aI int32
var aJ,A int32
if l1==0{goto b
}
B= *_i64(a,uint32(l0)+8)
q= *_i64(a,uint32(l0)+16)
if uint64(B)<=uint64(q+base.I64_extend_i32_u(l2)+2){goto f
}
l=q
g: *_i64(a,uint32(l0)+16)=l+1
O= *_i32(a,uint32(l0)+4)
P=34
*_u8(a,uint32(O+base.I32_wrap_i64(l)))=uint8(P)
e=l1
c=l2
h:if 4<=uint32(c){goto i
}
j=0
j:if uint32(c)<=uint32(j){goto k
}
k=j
l:Y=int32(*_u8(a,uint32(e+k)))
Z=int32(*_u8(a,uint32(Y)+uint32(_consts[212])))
if Z!=0{goto m
}
b=k
a:if uint32(b)<uint32(c){goto n
}
h=b
o:r= *_i64(a,uint32(l0)+16)
if h!=0{goto p
}
n=r
q: *_i64(a,uint32(l0)+16)=n+1
ab= *_i32(a,uint32(l0)+4)
ac=34
*_u8(a,uint32(ab+base.I32_wrap_i64(n)))=uint8(ac)
b:return
f:L=Fn23400(m,l0,l2+2)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L!=0{goto b
}
C= *_i64(a,uint32(l0)+16)
l=C
goto g
c:return
n:if b!=0{goto r
}
p=e
g=c
s:f=int32(*_u8(a,uint32(p)))
switch f-34{case 0:goto t
case 1,2,3,4:goto e
case 5:goto u
default:}
if f!=92{goto e
}
t:F= *_i64(a,uint32(l0)+8)
s= *_i64(a,uint32(l0)+16)
if uint64(F)<uint64(s+base.I64_extend_i32_u(g)+3){goto v
}
o=s
w:t=1
*_i64(a,uint32(l0)+16)=o+t
ah= *_i32(a,uint32(l0)+4)
ai=92
*_u8(a,uint32(ah+base.I32_wrap_i64(o)))=uint8(ai)
u= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=u+t
aj= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(aj+base.I32_wrap_i64(u)))=uint8(f)
d:A=1
e=p+A
c=g-A
goto h
x:b=d+3
goto a
y:b=d+1
goto a
z:b=d+2
goto a
i:d=0
A:i=e+d
Q=int32(*_u8(a,uint32(i)))
R=int32(*_u8(a,uint32(Q)+uint32(_consts[212])))
if R==0{b=d
goto a
}
S=int32(*_u8(a,uint32(i+1)))
T=int32(*_u8(a,uint32(S)+uint32(_consts[212])))
if T==0{goto y
}
U=int32(*_u8(a,uint32(i+2)))
V=int32(*_u8(a,uint32(U)+uint32(_consts[212])))
if V==0{goto z
}
W=int32(*_u8(a,uint32(i+3)))
X=int32(*_u8(a,uint32(W)+uint32(_consts[212])))
if X==0{goto x
}
w=d+4
if uint32(d+7)<uint32(c){d=w
goto A
}
j=w
goto j
k:b=j
goto a
m:x=k+1
if x!=c{k=x
goto l
}
h=c
goto o
p:if h!=0{goto B
}
C:D= *_i64(a,uint32(l0)+16)
n=D+base.I64_extend_i32_u(h)
goto q
B:aa= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,aa+base.I32_wrap_i64(r),e,h)
goto C
r:if b!=0{goto D
}
E:E= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=E+base.I64_extend_i32_u(b)
p=e+b
g=c-b
goto s
D:ad= *_i32(a,uint32(l0)+4)
ae= *_i32(a,uint32(l0)+16)
base.MemoryCopy(m,ad+ae,e,b)
goto E
e:H= *_i64(a,uint32(l0)+8)
I= *_i64(a,uint32(l0)+16)
if uint64(H)<uint64(I+base.I64_extend_i32_u(g)+7){goto F
}
G:if int32(1)<<(uint(f)%32)&-14081==0{goto H
}
au= *_i32(a,uint32(l0)+4)
av= *_i32(a,uint32(l0)+16)
aw=92
*_u8(a,uint32(au+av))=uint8(aw)
ax= *_i32(a,uint32(l0)+4)
ay= *_i32(a,uint32(l0)+16)
az=117
*_u8(a,uint32(ax+ay+1))=uint8(az)
aA= *_i32(a,uint32(l0)+4)
aB= *_i32(a,uint32(l0)+16)
y=48
*_u8(a,uint32(aA+aB+2))=uint8(y)
aC= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(l0)+16)
*_u8(a,uint32(aC+aD+3))=uint8(y)
aE= *_i32(a,uint32(l0)+4)
aF= *_i32(a,uint32(l0)+16)
z=4
aG=int32(*_u8(a,uint32(int32(uint32(f)>>(uint(z)%32)))+uint32(_consts[213])))
*_u8(a,uint32(aE+aF+z))=uint8(aG)
aH= *_i32(a,uint32(l0)+4)
aI= *_i32(a,uint32(l0)+16)
aJ=int32(*_u8(a,uint32(f&15)+uint32(_consts[213])))
*_u8(a,uint32(aH+aI+5))=uint8(aJ)
K= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=K+6
goto d
u:v= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=v+1
ak= *_i32(a,uint32(l0)+4)
al=39
*_u8(a,uint32(ak+base.I32_wrap_i64(v)))=uint8(al)
goto d
v:af=Fn23400(m,l0,g+3)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
if af!=0{goto b
}
G= *_i64(a,uint32(l0)+16)
o=G
goto w
F:am=Fn23400(m,l0,g+7)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
if am!=0{goto b
}
goto G
H:ao= *_i32(a,uint32(l0)+4)
ap= *_i32(a,uint32(l0)+16)
aq=92
*_u8(a,uint32(ao+ap))=uint8(aq)
ar= *_i32(a,uint32(l0)+4)
as= *_i32(a,uint32(l0)+16)
at=int32(*_u8(a,uint32(f)+uint32(_consts[214])))
*_u8(a,uint32(ar+as+1))=uint8(at)
J= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(l0)+16)=J+2
goto d
}
func Fn23445(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,e,b,A,B,C,D,E,F,G,H,I,J,h,K,L int32
var i,N,O,P,Q,R,S,T,o,U,V,W,f,X,Y,Z int32
var aa,ab,j,ac,ad,ae,k,af,ag,ah,ai,g,aj,c,ak,al int32
var am,p,an,ao,ap,l,aq,ar,n,as,at,au,av,aw,ax,q int32
var ay,r,az,s,t,d,aA,u int32
var v,w,x,y int64
_,_=ad,ak
z=m.G0
e=z-16
m.G0=e
b= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+256)
if A!=0{goto g
}
h:C=int32(*_u16(a,uint32(l0)+27))
D=C|8
*_u16(a,uint32(l0)+27)=uint16(D)
if b!=0{goto i
}
S= *(*int32)(unsafe.Add(a,_consts[199]))
if S!=0{goto j
}
ag= *(*int32)(unsafe.Add(a,_consts[200]))
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,140)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
g=ah
f:if g!=0{c=g
goto c
}
d:if l1==0{goto b
}
Fn23061(m,b,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
b:m.G0=e+16
return
g:Fn22913(m,l0,8667938,0)
a=m.M
B=m.ExcPending
if B==0{goto h
}
a:return
c:base.MemoryFill(m,c,int32(0),int32(140))
*_i32(a,uint32(l0)+188)=c
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=l0
ak=Fn23516(m,l0,15640,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(b)+87))
if am!=0{goto b
}
*_i32(a,uint32(e))=l0
p=Fn22878(m,40,c+100,8696384,e)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=1
*_u8(a,uint32(c)+18)=uint8(ao)
ap=663
*_u16(a,uint32(c)+16)=uint16(ap)
*_i32(a,uint32(c)+8)=p
*_i32(a,uint32(c)+64)=l1
l=c+8
*_i32(a,uint32(c)+48)=l
aq=151
*_u8(a,uint32(c)+44)=uint8(aq)
*_i32(a,uint32(c)+36)=c+44
ar= *_i32(a,uint32(b)+16)
n= *_i32(a,uint32(ar)+28)
*_i32(a,uint32(c)+32)=n
*_i32(a,uint32(c)+28)=n
as=Fn23095(m,n+40,p,l)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as!=l{goto b
}
au=int32(*_u8(a,uint32(b)+87))
if au!=0{goto b
}
av=int32(*_u8(a,uint32(b)+88))
if av!=0{goto b
}
aw=1
*_u8(a,uint32(b)+87)=uint8(aw)
ax= *_i32(a,uint32(b)+200)
if 0<ax{goto k
}
l:q=0
*_u16(a,uint32(b)+308)=uint16(q)
ay= *_i32(a,uint32(b)+304)
*_i32(a,uint32(b)+304)=ay+1
r= *_i32(a,uint32(b)+268)
if r==q{goto b
}
Fn22913(m,r,8402340,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
s= *_i32(a,uint32(b)+268)
*_i32(a,uint32(s)+12)=7
t= *_i32(a,uint32(s)+168)
if t==0{goto b
}
d=t
m: *_i32(a,uint32(d)+12)=7
aA= *_i32(a,uint32(d)+40)
*_i32(a,uint32(d)+40)=aA+1
u= *_i32(a,uint32(d)+168)
if u!=0{d=u
goto m
}
goto b
i:E=int32(*_u16(a,uint32(b)+308))
if uint32(E)<=139{goto n
}
h= *_i32(a,uint32(b)+336)
if h!=0{goto o
}
i= *_i32(a,uint32(b)+332)
if i!=0{goto p
}
P= *_i32(a,uint32(b)+328)
*_i32(a,uint32(b)+328)=P+1
Q=Fn23054(m,b,140)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
g=Q
goto f
n:F= *_i32(a,uint32(b)+304)
if F==0{goto q
}
H=int32(*_u8(a,uint32(b)+87))
if H!=0{goto d
}
r:I=Fn23054(m,b,140)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
g=I
goto f
q:G= *_i32(a,uint32(b)+324)
*_i32(a,uint32(b)+324)=G+1
goto r
o:K= *_i32(a,uint32(h))
*_i32(a,uint32(b)+336)=K
L= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=L+1
c=h
goto c
p:N= *_i32(a,uint32(i))
*_i32(a,uint32(b)+332)=N
O= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=O+1
c=i
goto c
j:T= *(*int32)(unsafe.Add(a,_consts[205]))
o=m.T0[T].(func(*base.Module,int32)int32)(m,140)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *(*int32)(unsafe.Add(a,_consts[206]))
if uint32(V)<=139{goto s
}
t:v= *(*int64)(unsafe.Add(a,_consts[207]))
if v<=0{goto e
}
w=base.I64_extend_i32_s(o)
x=int64(*(*uint32)(unsafe.Add(a,_consts[203])))
if v-w<=x{goto u
}
*(*int32)(unsafe.Add(a,_consts[208]))=0
e:W= *(*int32)(unsafe.Add(a,_consts[200]))
f=m.T0[W].(func(*base.Module,int32)int32)(m,o)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if f==0{goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[202]))
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,f)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[203]))
j=Z+ab
*(*int32)(unsafe.Add(a,_consts[203]))=j
ac= *(*int32)(unsafe.Add(a,_consts[209]))
if uint32(ac)<uint32(j){goto v
}
w:ad=28166884
ae= *(*int32)(unsafe.Add(a,_consts[204]))
k=ae+1
*(*int32)(unsafe.Add(a,_consts[204]))=k
af= *(*int32)(unsafe.Add(a,_consts[210]))
if uint32(k)<=uint32(af){c=f
goto c
}
*(*int32)(unsafe.Add(a,_consts[210]))=k
c=f
goto c
s: *(*int32)(unsafe.Add(a,_consts[206]))=140
goto t
u: *(*int32)(unsafe.Add(a,_consts[208]))=1
y= *(*int64)(unsafe.Add(a,_consts[211]))
if y==0{goto e
}
if x<y-w{goto e
}
goto d
v: *(*int32)(unsafe.Add(a,_consts[209]))=j
goto w
k: *_i32(a,uint32(b)+296)=1
goto l
}
func Fn23981(m*base.Module,l0 int32){a:=m.M
var c,n,o,p,f,q,r,g,z,A,B,C,D,E,F,G int32
var H,I,J,h,s,K,L,N,O,P,Q,R,S,T,U,V int32
var W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am,an,ao,ap,aq,ar,as,b,i,t,j,at,u,d,v,au int32
var av,aw,ax,ay,az,aA,aB,aC,aD,aE,e,w,x,y,aF,k int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,l,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=D,F,P,R,W,Z,ac,af,ai,al,ao,ar,ay,aA,aK,aM
_,_,_,_,_,_=aU,aW,a4,a6,be,bg
if l0!=0{goto b
}
c:return
b:c= *_i32(a,uint32(l0)+104)
if c!=0{goto d
}
e:V= *_i32(a,uint32(l0)+56)
W=Fn22907(m,V)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+60)
Z=Fn22907(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+64)
ac=Fn22907(m,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+68)
af=Fn22907(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(l0)+72)
ai=Fn22907(m,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l0)+76)
al=Fn22907(m,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+88)
ao=Fn22907(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+84)
ar=Fn22907(m,aq)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
b= *_i32(a,uint32(l0)+12)
if b!=0{goto f
}
g:l= *_i32(a,uint32(l0)+4)
if l!=0{goto h
}
i:ba= *(*int32)(unsafe.Add(a,_consts[199]))
if ba!=0{goto j
}
k:bi= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[bi].(func(*base.Module,int32))(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto c
d:n= *_i32(a,uint32(c))
o=1
*_i32(a,uint32(c))=n-o
if n<=o{goto l
}
m: *_i32(a,uint32(l0)+104)=0
goto e
l:p= *_i32(a,uint32(c)+28)
if 0<p{goto n
}
o:K= *(*int32)(unsafe.Add(a,_consts[199]))
if K!=0{goto p
}
q:T= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[T].(func(*base.Module,int32))(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto m
n:f=c+40
q=0
r=p
r:g= *_i32(a,uint32(f))
if g!=0{goto s
}
h=r
t:s=q+1
if s<h{f=f+12
q=s
r=h
goto r
}
goto o
s:z= *(*int32)(unsafe.Add(a,_consts[199]))
if z!=0{goto u
}
v:H= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[H].(func(*base.Module,int32))(m,g)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(c)+28)
h=J
goto t
u:A= *(*int32)(unsafe.Add(a,_consts[202]))
B=m.T0[A].(func(*base.Module,int32)int32)(m,g)
a=m.M
C=m.ExcPending
if C==0{D=28166848
E= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=E-B
F=28166884
G= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=G-1
goto v
}
a:return
p:L= *(*int32)(unsafe.Add(a,_consts[202]))
N=m.T0[L].(func(*base.Module,int32)int32)(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P=28166848
Q= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=Q-N
R=28166884
S= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=S-1
goto q
f:i= *_i32(a,uint32(b)+12)
if 0<i{goto w
}
x=i
x:y=x<<2
if y!=0{goto y
}
z: *_i32(a,uint32(b)+8)=0
k= *_i32(a,uint32(b)+20)
if k!=0{goto A
}
B:aQ= *(*int32)(unsafe.Add(a,_consts[199]))
if aQ!=0{goto C
}
D:aY= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[aY].(func(*base.Module,int32))(m,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto g
w:t=i
j=0
E:at= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(at+j<<2))
if u!=0{goto F
}
e=t
G:w=j+1
if w<e{t=e
j=w
goto E
}
x=e
goto x
F:d=u
H:v= *_i32(a,uint32(d))
au= *(*int32)(unsafe.Add(a,_consts[199]))
if au!=0{goto I
}
J:aC= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[aC].(func(*base.Module,int32))(m,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if v!=0{d=v
goto H
}
aE= *_i32(a,uint32(b)+12)
e=aE
goto G
I:av= *(*int32)(unsafe.Add(a,_consts[202]))
aw=m.T0[av].(func(*base.Module,int32)int32)(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=28166848
az= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=az-aw
aA=28166884
aB= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=aB-1
goto J
y:aF= *_i32(a,uint32(b)+20)
base.MemoryFill(m,aF,int32(0),y)
goto z
A:aG= *(*int32)(unsafe.Add(a,_consts[199]))
if aG!=0{goto K
}
L:aO= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[aO].(func(*base.Module,int32))(m,k)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto B
K:aH= *(*int32)(unsafe.Add(a,_consts[202]))
aI=m.T0[aH].(func(*base.Module,int32)int32)(m,k)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=28166848
aL= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=aL-aI
aM=28166884
aN= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=aN-1
goto L
C:aR= *(*int32)(unsafe.Add(a,_consts[202]))
aS=m.T0[aR].(func(*base.Module,int32)int32)(m,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=28166848
aV= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=aV-aS
aW=28166884
aX= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=aX-1
goto D
h:a0= *(*int32)(unsafe.Add(a,_consts[199]))
if a0!=0{goto M
}
N:a8= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[a8].(func(*base.Module,int32))(m,l)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto i
M:a1= *(*int32)(unsafe.Add(a,_consts[202]))
a2=m.T0[a1].(func(*base.Module,int32)int32)(m,l)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=28166848
a5= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=a5-a2
a6=28166884
a7= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=a7-1
goto N
j:bb= *(*int32)(unsafe.Add(a,_consts[202]))
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,l0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=28166848
bf= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=bf-bc
bg=28166884
bh= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=bh-1
goto k
}
func Fn24006(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,ao,ap,aq,f,D,c,d,j,o,ar,as,at,au,t,av int32
var O,P,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,u,E,Q,R int32
var h,aG,aH,g,k,v,S,aI,aJ,w,F,T,x,y,e,U int32
var G,aK,aL,aM,aN,aO,aP,V,aQ,W,H,X,aR,Y,Z,aS int32
var aT,aa,aU,ab,aV,I,ac,aW,aX,aY,z,ad,aZ,a0,a1,J int32
var a2,ae,af,a3,A,ag,a4,a5,a6,K,a7,ah,B,a8,a9,i int32
var p,ba,bb,bc,bd,be,bf,bg,bh,bi,bj int32
var bk,ai,C,l,aj,bl,L,ak,b,q,N,al,am,r,an,s int64
_,_,_,_=aA,aC,be,bg
n=0
ao=m.G0
ap=m.G4
if ao-ap<65536{goto k
}
aq=m.G0
f=aq-112
m.G0=f
if l0==0{goto l
}
D=l0
c=f+16
d=n
j=4
m:o= *_i32(a,uint32(D)+16)
ar=int32(*_u8(a,uint32(o)+16))
if ar!=0{g=c
k=d
v=j
goto c
}
bk= *_i64(a,uint32(o))
if bk!=l1{g=c
k=d
v=j
goto c
}
as= *_i32(a,uint32(o)+12)
if as==0{g=c
k=d
v=j
goto c
}
if d!=j{goto n
}
at=Fn22857(m)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at!=0{goto o
}
t=Fn22859(m,base.I64_extend_i32_u(d*48))
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if t==0{goto p
}
O=d*24
if O!=0{goto q
}
r:P=d<<1
if c==f+16{u=t
E=P
goto f
}
aw= *(*int32)(unsafe.Add(a,_consts[199]))
if aw!=0{goto s
}
t:aE= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[aE].(func(*base.Module,int32))(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
u=t
E=P
f:Q= *_i32(a,uint32(o)+8)
R= *_i32(a,uint32(o)+12)
h=u+d*24
ai=0
*_i64(a,uint32(h)+16)=ai
*_i64(a,uint32(h)+8)=ai
*_i32(a,uint32(h)+4)=R
*_i32(a,uint32(h))=Q
aG=Fn24092(m,Q,R,h+8,h+16)
a=m.M
if aG!=0{goto u
}
v:g=u
k=d+1
v=E
c:S= *_i32(a,uint32(D)+20)
if S!=0{D=S
c=g
d=k
j=v
goto m
}
if k!=1{w=g
F=k
goto g
}
aI= *_i32(a,uint32(g))
*_i32(a,uint32(l3))=aI
aJ= *_i32(a,uint32(g)+4)
*_i32(a,uint32(l4))=aJ
i=g
p=n
b:if f+16!=i{goto w
}
x:m.G0=f+112
return p
k:base.Wasm_trap_unreachable()
for{}
g:T=0
*_i32(a,uint32(l2)+4)=T
*_i64(a,uint32(f)+8)=0
if F<=T{B=n
goto h
}
x=0
y=n
C= -1
d:e=w+16
U=F
l=9223372036854775807
y:G=e-3
aK=int32(*_u8(a,uint32(G)))
if aK!=0{b=l
goto e
}
aj= *_i64(a,uint32(e))
if C==aj{goto z
}
L=aj
A:if L<l{goto B
}
ak=l
C:b=ak
e:V=U-1
if V!=0{e=e+24
U=V
l=b
goto y
}
if(x|base.B2i32(b==9223372036854775807))&1!=0{B=y
goto h
}
aQ= *_i32(a,uint32(l2)+4)
W=aQ+15
H= *_i32(a,uint32(l2)+8)
if uint32(H)<uint32(W){goto D
}
E:ab=f+8
N= *_i64(a,uint32(ab))
if N<=b{goto F
}
G:ah=0
x=ah
y=ah
C=b
goto d
l:w=f+16
F=n
goto g
n:u=c
E=j
goto f
a:return 0
o:i=c
p=7
goto b
p:i=c
p=7
goto b
q:base.MemoryCopy(m,t,c,O)
goto r
s:ax= *(*int32)(unsafe.Add(a,_consts[202]))
ay=m.T0[ax].(func(*base.Module,int32)int32)(m,c)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=28166848
aB= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=aB-ay
aC=28166884
aD= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=aD-1
goto t
u:aH=1
*_u8(a,uint32(h)+13)=uint8(aH)
goto v
h:if B!=0{i=w
p=B
goto b
}
a8= *_i32(a,uint32(l2))
*_i32(a,uint32(l3))=a8
a9= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l4))=a9
i=w
p=B
goto b
z:aL= *_i32(a,uint32(e-16))
aM= *_i32(a,uint32(e-12))
aN=Fn24092(m,aL,aM,e-8,e)
a=m.M
if aN!=0{goto H
}
aP=int32(*_u8(a,uint32(G)))
if aP!=0{b=l
goto e
}
bl= *_i64(a,uint32(e))
L=bl
goto A
H:aO=1
*_u8(a,uint32(G))=uint8(aO)
b=l
goto e
B:ak=L
goto C
D:if H!=0{goto I
}
X=64
J:q=base.I64_extend_i32_s(X)
K:if uint64(q)<uint64(base.I64_extend_i32_u(W)){q=q<<1
goto K
}
aR= *_i32(a,uint32(l2))
Y=7
Z=1
aS=Fn22857(m)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS!=0{x=Z
y=Y
C=b
goto d
}
aa=Fn22861(m,aR,q)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if aa==0{x=Z
y=Y
C=b
goto d
}
*_i32(a,uint32(l2))=aa
*_u32(a,uint32(l2)+8)=uint32(q)
goto E
I:X=H
goto J
F:al=9223372032559808512
am=b&al
if am==N&al{goto L
}
I=1
ac= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=ac+I
aW= *_i32(a,uint32(l2))
*_u8(a,uint32(ac+aW))=uint8(I)
aX= *_i32(a,uint32(l2))
aY= *_i32(a,uint32(l2)+4)
z=aX+aY
r=b>>32
if uint64(r)<=127{goto M
}
if uint64(r)<=16383{goto N
}
a1=Fn23282(m,z,r)
a=m.M
J=a1
i:a2= *_i32(a,uint32(l2)+4)
ae=a2+J
*_i32(a,uint32(l2)+4)=ae
af=ae
an=am
O:a3= *_i32(a,uint32(l2))
A=a3+af
s=b-an+2
if uint64(s)<=127{goto P
}
if uint64(s)<=16383{goto Q
}
a6=Fn23282(m,A,s)
a=m.M
K=a6
j: *_i64(a,uint32(ab))=b
a7= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=a7+K
goto G
L:aV= *_i32(a,uint32(l2)+4)
af=aV
an=N
goto O
M: *_u8(a,uint32(z))=uint8(r)
J=I
goto i
N:ad=base.I32_wrap_i64(r)
aZ=ad&127
*_u8(a,uint32(z)+1)=uint8(aZ)
a0=int32(uint32(ad)>>7)|128
*_u8(a,uint32(z))=uint8(a0)
J=2
goto i
P: *_u8(a,uint32(A))=uint8(s)
K=1
goto j
Q:ag=base.I32_wrap_i64(s)
a4=ag&127
*_u8(a,uint32(A)+1)=uint8(a4)
a5=int32(uint32(ag)>>7)|128
*_u8(a,uint32(A))=uint8(a5)
K=2
goto j
w:ba= *(*int32)(unsafe.Add(a,_consts[199]))
if ba!=0{goto R
}
S:bi= *(*int32)(unsafe.Add(a,_consts[201]))
m.T0[bi].(func(*base.Module,int32))(m,i)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto x
R:bb= *(*int32)(unsafe.Add(a,_consts[202]))
bc=m.T0[bb].(func(*base.Module,int32)int32)(m,i)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=28166848
bf= *(*int32)(unsafe.Add(a,_consts[203]))
*(*int32)(unsafe.Add(a,_consts[203]))=bf-bc
bg=28166884
bh= *(*int32)(unsafe.Add(a,_consts[204]))
*(*int32)(unsafe.Add(a,_consts[204]))=bh-1
goto S
}
func Fn24104(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var a9,b,X,B,c,Y,C,Z,aa,ab,e,D,ac,ad,ae,E int32
var af,n,ag,s,ah,F,ai,aj,G,t,ak,al,am,an,ao,ap int32
var ba,aq,f,bb,g,bc,bd,be,bf,ar,bg,bh,as,H,bi,at int32
var bj,bk,bl,I,bm,bn,au,av,bo,bp,J,K,aw,d,ax,L int32
var ay,az,aA,h,N,aB,aC,aD,O,aE,o,aF,u,aG,P,aH int32
var aI,Q,v,aJ,aK,aL,aM,aN,aO,bq,aP,i,br,w,x,bs int32
var bt,R,bu,aQ,bv,j,k,S,aR,aS,aT,T,aU,p,aV,y int32
var aW,U,aX,aY,V,z,aZ,a0,a1,a2,a3,a4,bw,a5,l,bx int32
var by,bz,bA,a6,bB,bC int32
var a7,A,a8,q,bD,r,bE,W int64
a9=m.G0
b=a9-48
m.G0=b
X= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(X))
a7= *_i64(a,uint32(l1)+24)
c=B+base.I32_wrap_i64(a7)
Y=int32(*_i8(a,uint32(c)))
C=Y&255
if 0<=Y{g=C
A=1
goto e
}
Z=int32(*_i8(a,uint32(c)+1))
aa=Z&255
if 0<=Z{goto k
}
ab=int32(*_i8(a,uint32(c)+2))
if 0<=ab{goto l
}
e=b+40
D=int32(*_i8(a,uint32(c)))
if 0<=D{goto m
}
ac=255
ad=D&ac
ae=int32(*_i8(a,uint32(c)+1))
E=ae&ac
if 0<=ae{goto n
}
af=int32(*_i8(a,uint32(c)+2))
n=(af&127|ad<<14)&2080895
if 0<=af{goto o
}
ag=int32(*_i8(a,uint32(c)+3))
s=(E<<14|ag&127)&2080895
if 0<=ag{goto p
}
ah=int32(*_u8(a,uint32(c)+4))
F=ah|n<<14
ai=base.I32_extend8_s(ah)
if 0<=ai{goto q
}
aj=int32(*_i8(a,uint32(c)+5))
G=aj&255|s<<14
t=s|n<<7
if 0<=aj{goto r
}
ak=int32(*_i8(a,uint32(c)+6))
al=ak&255|F<<14
if 0<=ak{goto s
}
an=int32(*_i8(a,uint32(c)+7))
ao=an&255|G<<14
ap=al&2080895
if 0<=an{goto t
}
ba=int32(*_u8(a,uint32(c)+8))
aq=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(ao<<8&532709120|(ba|ap<<(uint(aq)%32)))|base.I64_extend_i32_u(int32(uint32(ai)>>3)&aq|t<<4)<<32
f=9
a:bb= *_i32(a,uint32(b)+40)
g=bb&2147483647
A=base.I64_extend_i32_u(f)
e:a8=A+a7
q=a8+base.I64_extend_i32_u(g)
bD=int64(*_i32(a,uint32(X)+8))
if bD<q{goto h
}
if g==0{goto h
}
bc= *_i32(a,uint32(l1)+76)
if l2<=bc{goto u
}
h: *_i32(a,uint32(l0)+44)=267
bd= *_i32(a,uint32(l1)+8)
be= *_i32(a,uint32(l1))
bf= *_i32(a,uint32(be))
ar= *_i32(a,uint32(l0))
bg= *_i32(a,uint32(ar)+12)
*_i32(a,uint32(b)+8)=bg
*_i32(a,uint32(b)+4)=bf
*_i32(a,uint32(b))=bd
Fn24032(m,ar,9593278,b)
a=m.M
bh=m.ExcPending
if bh!=0{goto d
}
f:m.G0=b+48
return
u: *_i32(a,uint32(l1)+76)=l2
as=l2+g
H= *_i32(a,uint32(l1)+80)
if uint32(as)<=uint32(H){goto v
}
if H!=0{goto w
}
at=64
x:r=base.I64_extend_i32_s(at)
y:if uint64(r)<uint64(base.I64_extend_i32_u(as)){r=r<<1
goto y
}
bj= *_i32(a,uint32(l1)+72)
bk=Fn22857(m)
a=m.M
bl=m.ExcPending
if bl!=0{goto d
}
if bk!=0{goto i
}
I=Fn22861(m,bj,r)
a=m.M
bm=m.ExcPending
if bm!=0{goto d
}
if I==0{goto i
}
*_i32(a,uint32(l1)+72)=I
*_u32(a,uint32(l1)+80)=uint32(r)
bn= *_i32(a,uint32(l1)+76)
au=bn
av=I
z:if g!=0{goto A
}
B:bo= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(l1)+76)=bo+g
C: *_u32(a,uint32(l1)+44)=uint32(q)
*_i64(a,uint32(l1)+24)=q
bp= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+40)=bp
J= *_i32(a,uint32(l1)+48)
K= *_i32(a,uint32(l1)+12)
aw= *_i32(a,uint32(K)+4)
if aw<=J{goto D
}
d=J+B
ax=int32(*_i8(a,uint32(d)))
L=ax&255
if 0<=ax{w=1
x=L
goto g
}
ay=int32(*_i8(a,uint32(d)+1))
az=ay&255
if 0<=ay{goto E
}
aA=int32(*_i8(a,uint32(d)+2))
if 0<=aA{goto F
}
h=b+40
N=int32(*_i8(a,uint32(d)))
if 0<=N{goto G
}
aB=255
aC=N&aB
aD=int32(*_i8(a,uint32(d)+1))
O=aD&aB
if 0<=aD{goto H
}
aE=int32(*_i8(a,uint32(d)+2))
o=(aE&127|aC<<14)&2080895
if 0<=aE{goto I
}
aF=int32(*_i8(a,uint32(d)+3))
u=(O<<14|aF&127)&2080895
if 0<=aF{goto J
}
aG=int32(*_u8(a,uint32(d)+4))
P=aG|o<<14
aH=base.I32_extend8_s(aG)
if 0<=aH{goto K
}
aI=int32(*_i8(a,uint32(d)+5))
Q=aI&255|u<<14
v=u|o<<7
if 0<=aI{goto L
}
aJ=int32(*_i8(a,uint32(d)+6))
aK=aJ&255|P<<14
if 0<=aJ{goto M
}
aM=int32(*_i8(a,uint32(d)+7))
aN=aM&255|Q<<14
aO=aK&2080895
if 0<=aM{goto N
}
bq=int32(*_u8(a,uint32(d)+8))
aP=15
*_i64(a,uint32(h))=base.I64_extend_i32_u(aN<<8&532709120|(bq|aO<<(uint(aP)%32)))|base.I64_extend_i32_u(int32(uint32(aH)>>3)&aP|v<<4)<<32
i=9
b:br= *_i32(a,uint32(b)+40)
w=i
x=br&2147483647
g: *_i32(a,uint32(l1)+48)=w+J
bs= *_i32(a,uint32(l1)+52)
*_i32(a,uint32(l1)+52)=bs+x
O:bE=int64(*_i32(a,uint32(K)+8))
if bE<=q{goto j
}
aQ=K
W=q
P:bv= *_i32(a,uint32(aQ))
j=bv+base.I32_wrap_i64(W)
k=l1+88
S=int32(*_i8(a,uint32(j)))
if 0<=S{goto Q
}
aR=255
aS=S&aR
aT=int32(*_i8(a,uint32(j)+1))
T=aT&aR
if 0<=aT{goto R
}
aU=int32(*_i8(a,uint32(j)+2))
p=(aU&127|aS<<14)&2080895
if 0<=aU{goto S
}
aV=int32(*_i8(a,uint32(j)+3))
y=(T<<14|aV&127)&2080895
if 0<=aV{goto T
}
aW=int32(*_u8(a,uint32(j)+4))
U=aW|p<<14
aX=base.I32_extend8_s(aW)
if 0<=aX{goto U
}
aY=int32(*_i8(a,uint32(j)+5))
V=aY&255|y<<14
z=y|p<<7
if 0<=aY{goto V
}
aZ=int32(*_i8(a,uint32(j)+6))
a0=aZ&255|U<<14
if 0<=aZ{goto W
}
a2=int32(*_i8(a,uint32(j)+7))
a3=a2&255|V<<14
a4=a0&2080895
if 0<=a2{goto X
}
bw=int32(*_u8(a,uint32(j)+8))
a5=15
*_i64(a,uint32(k))=base.I64_extend_i32_u(a3<<8&532709120|(bw|a4<<(uint(a5)%32)))|base.I64_extend_i32_u(int32(uint32(aX)>>3)&a5|z<<4)<<32
l=9
c: *_i64(a,uint32(l1)+24)=W+base.I64_extend_i32_u(l)
goto f
k:g=C<<7&16256|aa
A=2
goto e
l:g=aa<<7&16256|C<<14&2080768|ab
A=3
goto e
m: *_i64(a,uint32(e))=base.I64_extend_i32_u(D)&255
f=1
goto a
n: *_i64(a,uint32(e))=base.I64_extend_i32_u(ad<<7&16256|E)
f=2
goto a
o: *_i64(a,uint32(e))=base.I64_extend_i32_u(n|E<<7&16256)
f=3
goto a
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(s|n<<7)
f=4
goto a
q: *_i64(a,uint32(e))=base.I64_extend_i32_u(F|s<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
f=5
goto a
r: *_i64(a,uint32(e))=base.I64_extend_i32_u(G|F<<7&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>18))<<32
f=6
goto a
s:am=7
*_i64(a,uint32(e))=base.I64_extend_i32_u(al&-266354561|G<<(uint(am)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(t)>>11))<<32
f=am
goto a
t: *_i64(a,uint32(e))=base.I64_extend_i32_u(ao&-266354561|ap<<7)|base.I64_extend_i32_u(int32(uint32(t)>>4))<<32
f=8
goto a
d:return
i: *_i32(a,uint32(l0)+44)=7
goto C
v:bi= *_i32(a,uint32(l1)+72)
au=l2
av=bi
goto z
w:at=H
goto x
A:base.MemoryCopy(m,au+av,B+base.I32_wrap_i64(a8),g)
goto B
D: *_i32(a,uint32(l1)+52)=aw+1
goto O
E:w=2
x=L<<7&16256|az
goto g
F:w=3
x=az<<7&16256|L<<14&2080768|aA
goto g
G: *_i64(a,uint32(h))=base.I64_extend_i32_u(N)&255
i=1
goto b
H: *_i64(a,uint32(h))=base.I64_extend_i32_u(aC<<7&16256|O)
i=2
goto b
I: *_i64(a,uint32(h))=base.I64_extend_i32_u(o|O<<7&16256)
i=3
goto b
J: *_i64(a,uint32(h))=base.I64_extend_i32_u(u|o<<7)
i=4
goto b
K: *_i64(a,uint32(h))=base.I64_extend_i32_u(P|u<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
i=5
goto b
L: *_i64(a,uint32(h))=base.I64_extend_i32_u(Q|P<<7&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>18))<<32
i=6
goto b
M:aL=7
*_i64(a,uint32(h))=base.I64_extend_i32_u(aK&-266354561|Q<<(uint(aL)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(v)>>11))<<32
i=aL
goto b
N: *_i64(a,uint32(h))=base.I64_extend_i32_u(aN&-266354561|aO<<7)|base.I64_extend_i32_u(int32(uint32(v)>>4))<<32
i=8
goto b
Y:bx= *_i32(a,uint32(l0)+44)
if bx!=0{goto f
}
*_i32(a,uint32(l0)+44)=267
by= *_i32(a,uint32(l1)+8)
bz= *_i32(a,uint32(l1))
bA= *_i32(a,uint32(bz))
a6= *_i32(a,uint32(l0))
bB= *_i32(a,uint32(a6)+12)
*_i32(a,uint32(b)+24)=bB
*_i32(a,uint32(b)+20)=bA
*_i32(a,uint32(b)+16)=by
Fn24032(m,a6,9593278,b+16)
a=m.M
bC=m.ExcPending
if bC!=0{goto d
}
goto f
j:Fn24085(m,l0,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto d
}
R= *_i32(a,uint32(l1)+12)
if R==0{goto Y
}
bu= *_i32(a,uint32(R)+8)
if bu<=4{goto j
}
aQ=R
W=4
goto P
Q: *_i64(a,uint32(k))=base.I64_extend_i32_u(S)&255
l=1
goto c
R: *_i64(a,uint32(k))=base.I64_extend_i32_u(aS<<7&16256|T)
l=2
goto c
S: *_i64(a,uint32(k))=base.I64_extend_i32_u(p|T<<7&16256)
l=3
goto c
T: *_i64(a,uint32(k))=base.I64_extend_i32_u(y|p<<7)
l=4
goto c
U: *_i64(a,uint32(k))=base.I64_extend_i32_u(U|y<<7)|base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
l=5
goto c
V: *_i64(a,uint32(k))=base.I64_extend_i32_u(V|U<<7&266354560)|base.I64_extend_i32_u(int32(uint32(z)>>18))<<32
l=6
goto c
W:a1=7
*_i64(a,uint32(k))=base.I64_extend_i32_u(a0&-266354561|V<<(uint(a1)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(z)>>11))<<32
l=a1
goto c
X: *_i64(a,uint32(k))=base.I64_extend_i32_u(a3&-266354561|a4<<7)|base.I64_extend_i32_u(int32(uint32(z)>>4))<<32
l=8
goto c
}
func Fn24205(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var A,U,V,W,X,r,b,Y,c,B,Z,d,s,C,aa,ab int32
var ac,ad,ae,n,j,af,ag,D,E,F,ah,G,ai,aj,w,t int32
var H,ak,al,am,an,ao,k,o,ap,aq,I,J,ar,as,at,e int32
var f,x,u,K,au,av,aw,ax,ay,v,p,az,aA,L,N,aB int32
var aC,aD,l,aE,aF,y,aG,aH,O,P,g,h,i,aI,Q,R int32
var aJ,z,aK,S,aL,T,aM,aN,aO,aP,aQ,q,aR,aS int32
A=0
U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+28)
Fn24204(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l1&256!=0{goto p
}
r=0
b=A
q:if l1&512!=0{goto r
}
c=A
B=r
s:if l1&1024!=0{goto t
}
d=0
u: *_i32(a,uint32(l0)+32)=l1&255
if b!=0{goto v
}
w=0
if c==w{goto w
}
t=int32(*_u16(a,uint32(c)+16))
H=514
if t&H!=H{goto g
}
ak=int32(*_u8(a,uint32(c)+18))
if ak!=1{goto g
}
al= *_i32(a,uint32(c)+8)
k=al
o=t
h:if o&2==0{goto i
}
ap=int32(*_u8(a,uint32(c)+18))
if ap!=1{goto i
}
aq= *_i32(a,uint32(c)+12)
e=aq
f=k
c:x=8
if d==0{g=e
h=f
i=x
goto b
}
u=int32(*_u16(a,uint32(d)+16))
K=514
if u&K!=K{goto j
}
au=int32(*_u8(a,uint32(d)+18))
if au!=1{goto j
}
av= *_i32(a,uint32(d)+8)
v=av
p=u
k:if p&2==0{goto l
}
az=int32(*_u8(a,uint32(d)+18))
if az!=1{goto l
}
aA= *_i32(a,uint32(d)+12)
l=aA
d: *_i32(a,uint32(l0)+24)=l
aE=Fn22857(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if aE!=0{goto x
}
y=Fn22859(m,base.I64_extend_i32_s(l)+1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(l0)+28)=y
if y==0{goto y
}
aH= *_i32(a,uint32(l0)+24)
O=aH+1
if O==0{g=e
h=f
i=x
goto b
}
if v!=0{goto z
}
P=9844351
A:base.MemoryCopy(m,y,P,O)
g=e
h=f
i=x
b:aI= *_i32(a,uint32(l0)+8)
Q= *_i32(a,uint32(aI)+16)
R=Fn24099(m,Q,h,g,i,0,l0+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if R!=0{q=R
goto e
}
z= *_i32(a,uint32(Q)+104)
*_i32(a,uint32(l0)+20)=z
aK= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aK+1
if V==2{goto B
}
aQ= *_i32(a,uint32(l0)+12)
if aQ==0{goto f
}
q=0
e:return q
a:return 0
p:X= *_i32(a,uint32(l4))
r=1
b=X
goto q
r:Y= *_i32(a,uint32(l4+r<<2))
c=Y
B=r+1
goto s
t:Z= *_i32(a,uint32(l4+B<<2))
d=Z
goto u
v:s=int32(*_u16(a,uint32(b)+16))
C=514
if s&C!=C{goto m
}
aa=int32(*_u8(a,uint32(b)+18))
if aa!=1{goto m
}
ab= *_i32(a,uint32(b)+8)
n=s
j=ab
n:if n&2==0{goto o
}
af=int32(*_u8(a,uint32(b)+18))
if af!=1{goto o
}
ag= *_i32(a,uint32(b)+12)
g=ag
h=j
i=128
goto b
m:if s&1!=0{n=s
j=0
goto n
}
ac=Fn22866(m,b,1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u16(a,uint32(b)+16))
n=ae
j=ac
goto n
o:D=n&65535
if n&16!=0{goto C
}
G=128
if D&1!=0{g=0
h=j
i=G
goto b
}
ai=Fn22983(m,b,1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g=ai
h=j
i=G
goto b
C:E= *_i32(a,uint32(b)+12)
F=128
if D&1024==0{g=E
h=j
i=F
goto b
}
ah= *_i32(a,uint32(b))
g=ah+E
h=j
i=F
goto b
w:e=w
f=0
goto c
g:if t&1!=0{k=0
o=t
goto h
}
am=Fn22866(m,c,1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=int32(*_u16(a,uint32(c)+16))
k=am
o=ao
goto h
i:I=o&65535
if o&16!=0{goto D
}
if I&1!=0{e=w
f=k
goto c
}
as=Fn22983(m,c,1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
e=as
f=k
goto c
D:J= *_i32(a,uint32(c)+12)
if I&1024==0{e=J
f=k
goto c
}
ar= *_i32(a,uint32(c))
e=ar+J
f=k
goto c
j:if u&1!=0{v=0
p=u
goto k
}
aw=Fn22866(m,d,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=int32(*_u16(a,uint32(d)+16))
v=aw
p=ay
goto k
l:L=p&65535
if p&16!=0{goto E
}
if L&1!=0{l=0
goto d
}
aC=Fn22983(m,d,1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
l=aC
goto d
E:N= *_i32(a,uint32(d)+12)
if L&1024==0{l=N
goto d
}
aB= *_i32(a,uint32(d))
l=aB+N
goto d
x: *_i32(a,uint32(l0)+28)=0
return 7
y:return 7
z:P=v
goto A
f:aR=Fn24207(m,l0)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
return aR
B:S=Fn24206(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if S!=0{q=S
goto e
}
T=0
aM= *_i32(a,uint32(l0)+12)
if aM!=0{q=T
goto e
}
aN= *_i32(a,uint32(l0)+8)
aO= *_i32(a,uint32(aN)+12)
aP= *_i32(a,uint32(aO)+68)
if aP==1{q=T
goto e
}
goto f
goto f
}
func Fn24866(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var o,g,R,S,h,p,q,r,s,t,T,u int64
var U,b,v,V,w,W,x,X,y,Y,Z,aa,ab,ac,ad,ae int32
var i,z,A,c,e,j,af,B,C,D,E,ag,ah,ai,aj,F int32
var k,f,ak,al,am,an,l,ao,ap,G,aq,ar,H,as,I,at int32
var au,av,J,aw,K,ax,ay,az,aA,aB,L,aC,N,n,aD,O int32
var aE,P,aF,Q,aG,aH,aI,aJ,aK,aL,d int32
o=0
U=m.G0
b=U-4176
m.G0=b
g= *_i64(a,uint32(l0)+1920)
if l3!=0{goto k
}
v=base.B2i32(g!=o)
l:if v==1{goto m
}
aC= *_i32(a,uint32(l0)+1072)
if aC&16384!=0{goto n
}
N=8620185
o:n=N
i:aD= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(b)+64)=aD
O=Fn24833(m,l0,l1,n,b- -64)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if O!=0{d=O
goto c
}
P=int32(*_u8(a,uint32(l1)+152))
if P==35{goto b
}
aF=int32(*_u8(a,uint32(l0)+1075))
if aF&64==0{goto b
}
Q= *_i32(a,uint32(l0)+2064)
if Q!=0{goto p
}
aI= *(*int32)(unsafe.Add(a,_consts[215]))
if aI<=0{goto b
}
q: *_i32(a,uint32(b)+52)=9225182
aJ= *_i32(a,uint32(P<<2)+uint32(_consts[216]))
*_i32(a,uint32(b)+48)=aJ
Fn24498(m,l0,9158798,b+48)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:aL=35
*_u8(a,uint32(l1)+152)=uint8(aL)
r:d=0
c:m.G0=b+4176
return d
k:v=base.B2i32(o<g)
goto l
m:if g<0{goto s
}
ae= *_i32(a,uint32(l0)+320)
if ae==0{goto h
}
i=b+80
z=0
A=16402
*_u16(a,uint32(i)+4)=uint16(z)
if l0==0{goto f
}
c= *_i32(a,uint32(l0)+20)
if c==0{goto f
}
e=int32(*_u16(a,uint32(c)+84))
if e==0{goto t
}
j=e<<1
u:af=int32(*_u16(a,uint32(j+(c+84))))
if A==af{goto f
}
B=j-2
if B!=0{j=B
goto u
}
if 14<uint32(e){goto f
}
C=e
v:D=1
*_u16(a,uint32(c+C<<(uint(D)%32))+86)=uint16(A)
*_i32(a,uint32(i))=c
E=e+D
*_u16(a,uint32(c)+84)=uint16(E)
*_u16(a,uint32(i)+4)=uint16(E)
f:ag= *_i32(a,uint32(l0)+400)
R= *_i64(a,uint32(l0)+1920)
ah= *_i32(a,uint32(l0)+320)
ai=m.T0[ah].(func(*base.Module,int32,int64,int32)int32)(m,ag,R,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
F=b+80
k=int32(*_u16(a,uint32(F)+4))
if k==0{goto g
}
f= *_i32(a,uint32(F))
if f==0{goto g
}
ak= *_i32(a,uint32(f))
if ak!=764702{goto g
}
al=int32(*_u16(a,uint32(f)+84))
if uint32(al)<uint32(k){goto g
}
am=k-1
*_u16(a,uint32(f)+84)=uint16(am)
g:switch ai{case 0:goto h
default:case 2:goto w
}
Fn24486(m,l0,8782503,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=31
goto c
s:V= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(b)+16)=V
w=Fn24833(m,l0,l1,8620396,b+16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if w!=0{d=w
goto c
}
x=int32(*_u8(a,uint32(l1)+152))
if x==27{goto d
}
X=int32(*_u8(a,uint32(l0)+1075))
if X&64==0{goto d
}
y= *_i32(a,uint32(l0)+2064)
if y!=0{goto x
}
aa= *(*int32)(unsafe.Add(a,_consts[215]))
if aa<=0{goto d
}
y: *_i32(a,uint32(b)+4)=9287402
ab= *_i32(a,uint32(x<<2)+uint32(_consts[216]))
*_i32(a,uint32(b))=ab
Fn24498(m,l0,9158798,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d:ad=27
*_u8(a,uint32(l1)+152)=uint8(ad)
goto r
a:return 0
x:Y= *_i32(a,uint32(y)+4)
if Y<=0{goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[215]))
if 0<Z{goto y
}
goto d
h:H=8620420
t= *_i64(a,uint32(l0)+1928)
if t<=0{n=H
goto i
}
T= *_i64(a,uint32(l0)+1920)
u=t-T
*_i64(a,uint32(l0)+1928)=u
if 0<u{n=H
goto i
}
as=int32(*_u8(a,uint32(l0)+1075))
if as&64==0{goto j
}
I= *_i32(a,uint32(l0)+2064)
if I!=0{goto z
}
A:Fn24489(m,l0,9075504,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
j:Fn25138(m,l0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l2)+8)=2
J=int32(*_u8(a,uint32(l1)+152))
if J==0{goto e
}
aw=int32(*_u8(a,uint32(l0)+1075))
if aw&64==0{goto e
}
K= *_i32(a,uint32(l0)+2064)
if K!=0{goto B
}
az= *(*int32)(unsafe.Add(a,_consts[215]))
if az<=0{goto e
}
C: *_i32(a,uint32(b)+36)=9237888
aA= *_i32(a,uint32(J<<2)+uint32(_consts[216]))
*_i32(a,uint32(b)+32)=aA
Fn24498(m,l0,9158798,b+32)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
e:L=0
*_u8(a,uint32(l1)+152)=uint8(L)
d=L
goto c
t:C=z
goto v
w:S= *_i64(a,uint32(l0)+1920)
h=0
p=S
D:q=p-h
if q<=4096{goto E
}
l=4096
F:ao= *_i32(a,uint32(l0)+1940)
ap= *_i32(a,uint32(l0)+1936)
G=m.T0[ap].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+80,1,l,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if uint32(l)<=uint32(G-1){goto G
}
r=h+base.I64_extend_i32_u(G)
s= *_i64(a,uint32(l0)+1920)
if r<s{h=r
p=s
goto D
}
goto h
E:l=base.I32_wrap_i64(q)
goto F
G:Fn24486(m,l0,9147457,0)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=31
goto c
z:at= *_i32(a,uint32(I)+4)
if at<=0{goto j
}
goto A
B:ax= *_i32(a,uint32(K)+4)
if ax<=0{goto e
}
ay= *(*int32)(unsafe.Add(a,_consts[215]))
if 0<ay{goto C
}
goto e
n:N=8620420
goto o
p:aG= *_i32(a,uint32(Q)+4)
if aG<=0{goto b
}
aH= *(*int32)(unsafe.Add(a,_consts[215]))
if 0<aH{goto q
}
goto b
goto b
}
func Fn25044(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var V,W,X,c,b,o,Y,u,Z,aa,v,w,x,y,z,i int32
var ab,p,A,B,f,j,q,ac,C,D,E,F,ad,ae,k,af int32
var G,r,n,ag,ah,ai,aj,g,ak,H,I,al,am,an,J,K int32
var ao,ap,aq,ar,as,at,au,L,av,aw,ax,ay,az,l,aA,N int32
var aB,aC,aD,O,P,aE,aF,aG,aH,aI,h,d,aJ,Q,aK,aL int32
var aM,aN,aO,aP,e int32
var R,aQ,s,t,S,aR,T,U,aS,aT int64
V=m.G0
W=m.G4
if V-W<65536{goto j
}
X=m.G0
c=X-80
m.G0=c
b= *_i32(a,uint32(l1)+8)
o=int32(*_u8(a,uint32(b)+44))
Y=o&247
*_u8(a,uint32(b)+44)=uint8(Y)
if o&2!=0{goto k
}
if o&1!=0{goto l
}
R= *_i64(a,uint32(b)+24)
if 0<=R{goto m
}
i=l3
n:ab= *_i32(a,uint32(b)+16)
if ab==0{goto g
}
if i==0{goto g
}
p=c+72
A=0
B=16387
*_u16(a,uint32(p)+4)=uint16(A)
if l0==0{goto c
}
f= *_i32(a,uint32(l0)+20)
if f==0{goto c
}
j=int32(*_u16(a,uint32(f)+84))
if j==0{goto o
}
q=j<<1
p:ac=int32(*_u16(a,uint32(q+(f+84))))
if B==ac{goto c
}
C=q-2
if C!=0{q=C
goto p
}
if 14<uint32(j){goto c
}
D=j
q:E=1
*_u16(a,uint32(f+D<<(uint(E)%32))+86)=uint16(B)
*_i32(a,uint32(p))=f
F=j+E
*_u16(a,uint32(f)+84)=uint16(F)
*_u16(a,uint32(p)+4)=uint16(F)
c:ad= *_i32(a,uint32(b)+20)
ae= *_i32(a,uint32(b)+16)
k=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,l2,1,i,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
G=c+72
r=int32(*_u16(a,uint32(G)+4))
if r==0{goto d
}
n= *_i32(a,uint32(G))
if n==0{goto d
}
ag= *_i32(a,uint32(n))
if ag!=764702{goto d
}
ah=int32(*_u16(a,uint32(n)+84))
if uint32(ah)<uint32(r){goto d
}
ai=r-1
*_u16(a,uint32(n)+84)=uint16(ai)
d:aj=int32(*_u8(a,uint32(b)+44))
g=aj|4
*_u8(a,uint32(b)+44)=uint8(g)
switch k-268435456{case 0:goto r
case 1:goto s
default:}
if k!=0{goto t
}
g:t= *_i64(a,uint32(b)+24)
if t<0{goto h
}
S= *_i64(a,uint32(b)+32)
if t<=S{goto h
}
*_i64(a,uint32(c)+56)=t
*_i64(a,uint32(c)+48)=S
Fn24486(m,l0,9089831,c+48)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
h=26
e:if l0==0{e=h
goto b
}
d=h
i:aJ=int32(*_u8(a,uint32(l0)+1075))
if aJ&64==0{e=d
goto b
}
Q= *_i32(a,uint32(l0)+2064)
if Q!=0{goto u
}
aM= *(*int32)(unsafe.Add(a,_consts[217]))
if aM<=0{e=d
goto b
}
v:aS= *_i64(a,uint32(b)+24)
aT= *_i64(a,uint32(b)+32)
aN= *_i32(a,uint32(l4))
aO=int32(*_u8(a,uint32(l5)))
*_i32(a,uint32(c+32))=aO
*_i32(a,uint32(c+28))=aN
*_i32(a,uint32(c+24))=d
*_i64(a,uint32(c+16))=aT
*_i64(a,uint32(c)+8)=aS
*_i32(a,uint32(c))=i
Fn24495(m,l0,9092587,c)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
e=d
b:m.G0=c+80
return e
j:base.Wasm_trap_unreachable()
for{}
k:u=0
*_u8(a,uint32(l5))=uint8(u)
*_i32(a,uint32(l4))=u
Z= *_i32(a,uint32(b)+40)
e=Z
goto b
l:aa=1
*_u8(a,uint32(l5))=uint8(aa)
v=0
*_i32(a,uint32(l4))=v
e=v
goto b
m:aQ= *_i64(a,uint32(b)+32)
s=R-aQ
if 0<=s{goto w
}
y=0
x:z=y
y:i=z
goto n
w:if 4294967295<uint64(s){goto z
}
w=base.I32_wrap_i64(s)
if uint32(w)<uint32(l3){goto A
}
x=l3
B:y=x
goto x
z:z=l3
goto y
A:x=w
goto B
t:if uint32(i)<uint32(k){goto C
}
aR= *_i64(a,uint32(b)+32)
T=aR+base.I64_extend_i32_u(k)
*_i64(a,uint32(b)+32)=T
U= *_i64(a,uint32(b)+24)
if 0<=U{goto D
}
E: *_i32(a,uint32(l4))=k
aH=int32(*_u8(a,uint32(b)+44))
aI=aH&1
*_u8(a,uint32(l5))=uint8(aI)
h=0
goto e
s:aq= *_i32(a,uint32(l0)+16)
ar= *_i32(a,uint32(aq)+36)
as=int32(*_u8(a,uint32(ar)+24))
if as&16!=0{goto F
}
au=int32(*_u8(a,uint32(l0)+1075))
if au&64==0{l=g
goto f
}
L= *_i32(a,uint32(l0)+2064)
if L!=0{goto G
}
ax= *(*int32)(unsafe.Add(a,_consts[217]))
if ax<=0{l=g
goto f
}
H:Fn24495(m,l0,9293288,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=int32(*_u8(a,uint32(b)+44))
l=az
f:aA=l|8
*_u8(a,uint32(b)+44)=uint8(aA)
N=0
*_u8(a,uint32(l5))=uint8(N)
*_i32(a,uint32(l4))=N
aB=Fn25149(m,l0,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
d=aB
goto i
r:Fn24486(m,l0,8811629,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
J=0
*_u8(a,uint32(l5))=uint8(J)
*_i32(a,uint32(l4))=J
K=42
*_i32(a,uint32(b)+40)=K
ao=int32(*_u8(a,uint32(b)+44))
ap=ao|2
*_u8(a,uint32(b)+44)=uint8(ap)
h=K
goto e
o:D=A
goto q
a:return 0
h:H=1
*_u8(a,uint32(l5))=uint8(H)
I=0
*_i32(a,uint32(l4))=I
al=int32(*_u8(a,uint32(b)+44))
am=al|H
*_u8(a,uint32(b)+44)=uint8(am)
h=I
goto e
F:Fn24486(m,l0,9031117,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d=26
goto i
G:av= *_i32(a,uint32(L)+4)
if av<=0{l=g
goto f
}
aw= *(*int32)(unsafe.Add(a,_consts[217]))
if 0<aw{goto H
}
l=g
goto f
C:Fn24486(m,l0,8880982,0)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
O=0
*_u8(a,uint32(l5))=uint8(O)
*_i32(a,uint32(l4))=O
P=26
*_i32(a,uint32(b)+40)=P
aE=int32(*_u8(a,uint32(b)+44))
aF=aE|2
*_u8(a,uint32(b)+44)=uint8(aF)
h=P
goto e
D:aG=g&254|base.B2i32(U<=T)
*_u8(a,uint32(b)+44)=uint8(aG)
goto E
u:aK= *_i32(a,uint32(Q)+4)
if aK<=0{e=d
goto b
}
aL= *(*int32)(unsafe.Add(a,_consts[217]))
if 0<aL{goto v
}
e=d
goto b
}
func Fn25086(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var X,b,c,Y,g,i,Z,aa,v,ab,j,ac,ad,w,ae,af int32
var ag,ah,ai,aj,ak,al,am,k,x,an,y,l,e,h,z,ao int32
var A,ap,B,n,f,C,aq,ar,o,as,D,E,F,G,p,H int32
var at,au,av,aw,I,ax,ay,az,aA,J,K,q,aB,L,aC,aD int32
var aE,r,s,aF,aG,N,aH,aI,O,P,Q,t,aJ,aK,R,aL int32
var aM,S,aN,aO,aP,aQ,aR,T,u,U,V,d int32
var W int64
X=m.G0
b=X-32
m.G0=b
c= *_i32(a,uint32(l1)+8)
Y=int32(*_u8(a,uint32(c)+56))
if Y&1!=0{goto c
}
g=c+16
i= *_i32(a,uint32(g))
if i==0{goto i
}
Z= *_i32(a,uint32(i)+8)
aa= *_i32(a,uint32(i)+12)
v=base.B2i32(uint32(aa)<=uint32(Z))
j:if v==0{goto c
}
ab= *_i32(a,uint32(l1)+4)
j=Fn25027(m,l0,ab,l2,l3,b+28,b+23)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l0==0{goto d
}
ad=int32(*_u8(a,uint32(l0)+1075))
if ad&64==0{goto d
}
w= *_i32(a,uint32(l0)+2064)
if w!=0{goto k
}
ag= *(*int32)(unsafe.Add(a,_consts[218]))
if ag<=0{goto d
}
l: *_i32(a,uint32(b))=l3
*_i32(a,uint32(b)+4)=j
ah= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+8)=ah
ai=int32(*_u8(a,uint32(b)+23))
*_i32(a,uint32(b)+12)=ai
Fn24499(m,l0,9092401,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
d:if j!=0{d=j
goto e
}
ak=int32(*_u8(a,uint32(b)+23))
al=int32(*_u8(a,uint32(c)+56))
am=ak|al&254
*_u8(a,uint32(c)+56)=uint8(am)
k= *_i32(a,uint32(b)+28)
if k==0{goto c
}
x= *_i32(a,uint32(c)+48)
if x!=0{goto g
}
an=Fn37982(m,l2,13,k)
a=m.M
if an!=0{goto g
}
*_i32(a,uint32(l4))=k
y=0
U=y
V=y
m: *_u8(a,uint32(l5))=uint8(V)
d=U
e:m.G0=b+32
return d
c:au=0
*_u8(a,uint32(l5))=uint8(au)
av=int32(*_u8(a,uint32(c)+56))
if av&3==1{goto n
}
o:r=c+16
s= *_i32(a,uint32(r))
if s==0{goto p
}
aF= *_i32(a,uint32(s)+8)
aG= *_i32(a,uint32(s)+12)
N=base.B2i32(uint32(aG)<=uint32(aF))
q:if N==0{goto r
}
O=0
*_i32(a,uint32(l4))=O
P=O
s:Q=int32(*_u8(a,uint32(c)+56))
if Q&1==0{u=Q
goto h
}
t= *_i32(a,uint32(r))
if t==0{goto t
}
aJ= *_i32(a,uint32(t)+8)
aK= *_i32(a,uint32(t)+12)
R=base.B2i32(uint32(aK)<=uint32(aJ))
u:if R==0{goto v
}
if l0==0{goto b
}
aM=int32(*_u8(a,uint32(l0)+1075))
if aM&64==0{goto b
}
S= *_i32(a,uint32(l0)+2064)
if S!=0{goto w
}
aP= *(*int32)(unsafe.Add(a,_consts[218]))
if aP<=0{goto b
}
x:Fn24499(m,l0,9211063,0)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
b:aR=int32(*_u8(a,uint32(c)+56))
T=aR|4
*_u8(a,uint32(c)+56)=uint8(T)
u=T
h:U=P
V=int32(uint32(u)>>2)&1
goto m
i:v=1
goto j
a:return 0
k:ae= *_i32(a,uint32(w)+4)
if ae<=0{goto d
}
af= *(*int32)(unsafe.Add(a,_consts[218]))
if 0<af{goto l
}
goto d
g:l=x
e=0
h=0
y:if 3<=uint32(l){goto z
}
n=l
f=h
A:C=l2+e
aq=int32(*_u8(a,uint32(C)))
ar=int32(*_u8(a,uint32(n)+uint32(_consts[219])))
if aq!=ar{goto B
}
D=n
C:E=D+1
*_i32(a,uint32(c)+48)=E
F=E
D:G=e+1
p= *_i32(a,uint32(b)+28)
if uint32(G)<uint32(p){l=F
e=G
h=f
goto y
}
if uint32(p)<=uint32(f){goto c
}
H=Fn24281(m,g,l2+f,p-f,b+24)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if H!=0{d=H
goto e
}
goto c
z:z=Fn24281(m,g,l2+h,e-h,b+24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if z!=0{d=z
goto e
}
A=Fn24281(m,g,9510092,1,b+24)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if A!=0{d=A
goto e
}
B=0
*_i32(a,uint32(c)+48)=B
W= *_i64(a,uint32(l0)+1928)
if 0<W{goto E
}
F:n=B
f=e
goto A
E: *_i64(a,uint32(l0)+1928)=W+1
goto F
B:o=0
*_i32(a,uint32(c)+48)=o
as=int32(*_u8(a,uint32(C)))
if as!=13{F=o
goto D
}
D=o
goto C
n:if l0==0{goto f
}
aw=int32(*_u8(a,uint32(l0)+1075))
if aw&64==0{goto f
}
I= *_i32(a,uint32(l0)+2064)
if I!=0{goto G
}
az= *(*int32)(unsafe.Add(a,_consts[218]))
if az<=0{goto f
}
H:Fn24499(m,l0,9572764,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
f:J= *_i32(a,uint32(c)+48)
if J==3{goto I
}
K=9836148
J:if J==2{goto K
}
q=K
L:aB=Fn37997(m,q)
a=m.M
L=Fn24281(m,c+16,q,aB,b+24)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if L!=0{d=L
goto e
}
aD=int32(*_u8(a,uint32(c)+56))
aE=aD|2
*_u8(a,uint32(c)+56)=uint8(aE)
goto o
G:ax= *_i32(a,uint32(I)+4)
if ax<=0{goto f
}
ay= *(*int32)(unsafe.Add(a,_consts[218]))
if 0<ay{goto H
}
goto f
I:K=9836147
goto J
K:q=9836150
goto L
p:N=1
goto q
r:aH=Fn24283(m,r,l2,l3,l4)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
P=aH
goto s
t:R=1
goto u
v:aL=int32(*_u8(a,uint32(c)+56))
u=aL
goto h
w:aN= *_i32(a,uint32(S)+4)
if aN<=0{goto b
}
aO= *(*int32)(unsafe.Add(a,_consts[218]))
if 0<aO{goto x
}
goto b
goto b
}
func Fn25219(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var v,U,V,k,b,c,W,X,Y,h,Z,aa,i,p,ab,ac int32
var w,x,ad,ae,af,y,ag,ah,ai,aj,z,A,B,C,d,ak int32
var D,al,am,an,ao,q,ap,aq,E,ar,as,F,n,at,au,av int32
var aw,G,ax,H,ay,az,I,J,r,aA,aB,K,aC,L,aD,aE int32
var aF,s,aG,N,aH,aI,O,aJ,aK,aL,aM,aN,aO,e,aP,P int32
var aQ,aR,t,aS,aT,Q,aU,aV,R,S,u,o,f,aW,T,aX int32
var aY,aZ,a0,a1,a2,g int32
var l,a3,j,a4,a5 int64
_=av
v=0
U=m.G0
V=m.G4
if U-V<65536{goto i
}
k=m.G0
b=k+ -64
m.G0=b
c= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l4))=0
W=int32(*_u8(a,uint32(c)+16))
if W&2!=0{goto j
}
Y= *_i32(a,uint32(l0)+16)
h=Fn25192(m,Y,8746137)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if h==0{goto k
}
i=h+128
p= *_i32(a,uint32(i))
if p==0{goto l
}
ab= *_i32(a,uint32(p)+8)
ac= *_i32(a,uint32(p)+12)
w=base.B2i32(uint32(ac)<=uint32(ab))
m:if w==0{e=l3
goto c
}
x=int32(*_u8(a,uint32(c)+16))
if x&1!=0{goto n
}
l= *_i64(a,uint32(h)+72)
if l!=0{goto o
}
d=l3
p:ak= *_i32(a,uint32(l1)+4)
D=Fn25027(m,l0,ak,l2,d,k+-4,k+-9)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D!=0{g=D
goto b
}
am=int32(*_u8(a,uint32(b)+55))
an=int32(*_u8(a,uint32(c)+16))
ao=am|an&254
*_u8(a,uint32(c)+16)=uint8(ao)
q= *_i32(a,uint32(i))
if q==0{goto q
}
ap= *_i32(a,uint32(q)+8)
aq= *_i32(a,uint32(q)+12)
E=base.B2i32(uint32(aq)<=uint32(ap))
r:if E==0{goto s
}
ax= *_i32(a,uint32(b)+60)
if ax!=0{goto f
}
H=int32(*_u8(a,uint32(c)+16))
if H&1!=0{goto t
}
u: *_i32(a,uint32(l4))=0
az=int32(*_u8(a,uint32(c)+16))
I=1
R=d
S=int32(uint32(az)>>(uint(I)%32))&I
v: *_u8(a,uint32(l5))=uint8(S)
u=R
g:o=u
f=0
e:aW=int32(*_u8(a,uint32(l0)+1075))
if aW&64==0{g=f
goto b
}
T= *_i32(a,uint32(l0)+2064)
if T!=0{goto w
}
aZ= *(*int32)(unsafe.Add(a,_consts[217]))
if aZ<=0{g=f
goto b
}
x:a0= *_i32(a,uint32(l4))
a1=int32(*_u8(a,uint32(l5)))
*_i32(a,uint32(b)+12)=a1
*_i32(a,uint32(b)+8)=a0
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=o
Fn24495(m,l0,9092497,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
g=f
b:m.G0=b- -64
return g
i:base.Wasm_trap_unreachable()
for{}
j:X=1
*_u8(a,uint32(l5))=uint8(X)
g=v
goto b
a:return 0
k:Fn24486(m,l0,8669143,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=2
goto b
c:aP=0
*_u8(a,uint32(l5))=uint8(aP)
P=Fn24283(m,i,l2,e,l4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if P!=0{o=e
f=P
goto e
}
aR=int32(*_u8(a,uint32(c)+16))
if aR&1==0{u=e
goto g
}
t= *_i32(a,uint32(i))
if t==0{goto y
}
aS= *_i32(a,uint32(t)+8)
aT= *_i32(a,uint32(t)+12)
Q=base.B2i32(uint32(aT)<=uint32(aS))
z:if Q==0{u=e
goto g
}
aU=int32(*_u8(a,uint32(c)+16))
aV=aU|2
*_u8(a,uint32(c)+16)=uint8(aV)
R=e
S=1
goto v
l:w=1
goto m
n:ad=x|2
*_u8(a,uint32(c)+16)=uint8(ad)
ae=1
*_u8(a,uint32(l5))=uint8(ae)
g=v
goto b
o:af=int32(*_u8(a,uint32(l0)+1075))
if af&64==0{j=l
goto d
}
y= *_i32(a,uint32(l0)+2064)
if y!=0{goto A
}
ai= *(*int32)(unsafe.Add(a,_consts[220]))
if ai<=0{j=l
goto d
}
B: *_i64(a,uint32(b)+32)=l
Fn24502(m,l0,8852840,k+-32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
a3= *_i64(a,uint32(h)+72)
j=a3
d:if 0<=j{goto C
}
B=0
D:C=B
E:d=C
goto p
A:ag= *_i32(a,uint32(y)+4)
if ag<=0{j=l
goto d
}
ah= *(*int32)(unsafe.Add(a,_consts[220]))
if 0<ah{goto B
}
j=l
goto d
C:if 4294967295<uint64(j){goto F
}
z=base.I32_wrap_i64(j)
if uint32(z)<uint32(l3){goto G
}
A=l3
H:B=A
goto D
F:C=l3
goto E
G:A=z
goto H
f:J=h- -64
a4= *_i64(a,uint32(h)+72)
if a4!=0{goto h
}
r= *_i32(a,uint32(i))
if r==0{goto I
}
aA= *_i32(a,uint32(r)+8)
aB= *_i32(a,uint32(r)+12)
K=base.B2i32(uint32(aB)<=uint32(aA))
J:if K==0{goto h
}
a5=int64(*_u32(a,uint32(b)+60))
aC= *_i32(a,uint32(h)+192)
if aC!=0{goto K
}
L:aE=Fn25212(m,l0,J,2,a5,i)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
s=aE
M:if s!=0{o=d
f=s
goto e
}
h:aG= *_i32(a,uint32(b)+60)
N=Fn25213(m,J,l0,l2,aG,i,k+-8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if N!=0{o=d
f=N
goto e
}
aI=int32(*_u8(a,uint32(l0)+1075))
if aI&64==0{e=d
goto c
}
O= *_i32(a,uint32(l0)+2064)
if O!=0{goto N
}
aL= *(*int32)(unsafe.Add(a,_consts[217]))
if aL<=0{e=d
goto c
}
O:aM= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+16)=aM
aN= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+20)=aN
Fn24495(m,l0,8439199,k+-48)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
e=d
goto c
q:E=1
goto r
s:ar=int32(*_u8(a,uint32(c)+16))
as=ar&254
*_u8(a,uint32(c)+16)=uint8(as)
F= *_i32(a,uint32(l1)+4)
if F!=0{goto P
}
Q:goto f
P:n=F
R:at= *_i32(a,uint32(n))
au= *_i32(a,uint32(at)+28)
av=m.T0[au].(func(*base.Module,int32,int32,int32)int32)(m,l0,n,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
G= *_i32(a,uint32(n)+4)
if G!=0{n=G
goto R
}
goto Q
t:ay=H|2
*_u8(a,uint32(c)+16)=uint8(ay)
goto u
I:K=1
goto J
K:L=Fn25211(m,l0,h)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if L!=0{s=L
goto M
}
goto L
N:aJ= *_i32(a,uint32(O)+4)
if aJ<=0{e=d
goto c
}
aK= *(*int32)(unsafe.Add(a,_consts[217]))
if 0<aK{goto O
}
e=d
goto c
y:Q=1
goto z
w:aX= *_i32(a,uint32(T)+4)
if aX<=0{g=f
goto b
}
aY= *(*int32)(unsafe.Add(a,_consts[217]))
if 0<aY{goto x
}
g=f
goto b
}
func Fn25702(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32)int32{a:=m.M
var H,c,i,t,u,I,J,b,K,L,N,O,f,j,P,k int32
var Q,R,S,T,v,U,V,W,X,Y,w,Z,aa,ab,x,y int32
var ac,l,n,z,ad,o,ae,af,ag,ah,ai,aj,ak,al,am,an int32
var A,ao,p,ap,aq,ar,as,at,au,q,B,av,r,aw,ax,ay int32
var az,aA,aB,g,s,aC,aD,aE,aF,aG,e,d,C,aH,aI,D int32
var aJ,aK,E,aL,aM,F,aN,aO,G,aP,aQ,aR,aS,h int32
H=m.G0
c=H-16
m.G0=c
i=Fn37997(m,l1)
a=m.M
t= *_i32(a,uint32(l0))
u=l9&3932160
if u==0{goto g
}
b=Fn25725(m,t,76)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if b==0{goto h
}
*_i32(a,uint32(b)+24)=l9
f= *_i32(a,uint32(l0))
switch l9&65535-1{case 0,2:goto i
case 1:goto j
default:}
aC=Fn25714(m,f,-33,8921268)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
e=aC
b:d= *_i32(a,uint32(l0))
C= *_i32(a,uint32(b)+48)
if C!=0{goto k
}
l:D= *_i32(a,uint32(b)+40)
if D!=0{goto m
}
n:E= *_i32(a,uint32(b)+36)
if E!=0{goto o
}
p:F= *_i32(a,uint32(b)+28)
if F!=0{goto q
}
r:G= *_i32(a,uint32(b)+12)
if G!=0{goto s
}
d:aR= *_i32(a,uint32(d)+12)
m.T0[aR].(func(*base.Module,int32,int32))(m,b,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
h=e
c:m.G0=c+16
return h
g:I=Fn25714(m,t,-34,8510251)
a=m.M
J=m.ExcPending
if J==0{h=I
goto c
}
a:return 0
h:L= *_i32(a,uint32(l0))
N=Fn25714(m,L,-6,8399154)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h=N
goto c
t:aE= *_i32(a,uint32(l0))
aF=Fn25714(m,aE,-6,8416250)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
e=aF
goto b
e: *_i32(a,uint32(y+b))=x
if l9&131072!=0{goto u
}
ak= *_i32(a,uint32(l0))
al=Fn25722(m,ak,l5,l6,c+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto t
}
an= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+36)=an
v:if l3==0{goto f
}
if u!=3932160{goto f
}
A= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(A)+4)
p=m.T0[ao].(func(*base.Module,int32,int32)int32)(m,l4+1,A)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(b)+40)=p
if p==0{goto w
}
if l4!=0{goto x
}
y:at= *_i32(a,uint32(b)+40)
au=0
*_u8(a,uint32(at+l4))=uint8(au)
*_i32(a,uint32(b)+44)=l4
f:if l7!=0{goto z
}
*_i32(a,uint32(b)+48)=0
A:g=l0+4
*_i32(a,uint32(b))=0
*_i32(a,uint32(b)+8)=g
s= *_i32(a,uint32(g))
*_i32(a,uint32(g))=b
*_i32(a,uint32(b)+4)=s
if s!=0{goto B
}
*_i32(a,uint32(g)+4)=b
C:h=0
goto c
j:v=Fn25721(m,f,c+12,c+8,l1,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if v!=0{e=v
goto b
}
V= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+12)=V
W= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+16)=W
X= *_i32(a,uint32(l0))
Y=Fn37997(m,l2)
a=m.M
w=Fn25721(m,X,c+12,c+8,l2,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if w!=0{e=w
goto b
}
aa= *_i32(a,uint32(c)+12)
*_i32(a,uint32(b)+28)=aa
ab= *_i32(a,uint32(c)+8)
x=ab
y=32
goto e
i:j=i+1
P= *_i32(a,uint32(f)+4)
k=m.T0[P].(func(*base.Module,int32,int32)int32)(m,j,f)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+12)=k
if k==0{goto D
}
if j!=0{goto E
}
F:x=i
y=16
goto e
D:R= *_i32(a,uint32(l0))
S=Fn25714(m,R,-6,8937013)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
e=S
goto b
E:base.MemoryCopy(m,k,l1,j)
goto F
u:if l6==0{goto G
}
l=l6
H:n=l+1
z= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(z)+4)
o=m.T0[ad].(func(*base.Module,int32,int32)int32)(m,n,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+36)=o
if o==0{goto I
}
if n!=0{goto J
}
K:ai= *_i32(a,uint32(b)+36)
aj=0
*_u8(a,uint32(ai+l))=uint8(aj)
goto v
G:ac=Fn37997(m,l5)
a=m.M
l=ac
goto H
I:af= *_i32(a,uint32(l0))
ag=Fn25714(m,af,-6,8414542)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e=ag
goto b
J:base.MemoryCopy(m,o,l5,n)
goto K
w:aq= *_i32(a,uint32(l0))
ar=Fn25714(m,aq,-6,8917038)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e=ar
goto b
x:base.MemoryCopy(m,p,l3,l4)
goto y
z:q=l8+1
B= *_i32(a,uint32(l0))
av= *_i32(a,uint32(B)+4)
r=m.T0[av].(func(*base.Module,int32,int32)int32)(m,q,B)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(b)+48)=r
if r==0{goto L
}
if q!=0{goto M
}
N:aA= *_i32(a,uint32(b)+48)
aB=0
*_u8(a,uint32(aA+l8))=uint8(aB)
*_i32(a,uint32(b)+52)=l8
goto A
L:ax= *_i32(a,uint32(l0))
ay=Fn25714(m,ax,-6,8489275)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
e=ay
goto b
M:base.MemoryCopy(m,r,l7,q)
goto N
B: *_i32(a,uint32(s))=b
goto C
k:aH= *_i32(a,uint32(d)+12)
m.T0[aH].(func(*base.Module,int32,int32))(m,C,d)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
goto l
m:aJ= *_i32(a,uint32(d)+12)
m.T0[aJ].(func(*base.Module,int32,int32))(m,D,d)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto n
o:aL= *_i32(a,uint32(d)+12)
m.T0[aL].(func(*base.Module,int32,int32))(m,E,d)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto p
q:aN= *_i32(a,uint32(d)+12)
m.T0[aN].(func(*base.Module,int32,int32))(m,F,d)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto r
s:aP= *_i32(a,uint32(d)+12)
m.T0[aP].(func(*base.Module,int32,int32))(m,G,d)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto d
goto d
}
func Fn27002(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,ak,b,al,E,am,F,j,G,d,e,r,f,g,an,ao int32
var ap,aq,ar,s,h,k,c,t,H,I,as,at,J,au,K,i int32
var L,u,v,w,x,y,l,n,av,N,O,P,aw,o,z,A int32
var Q,R,S,p,ax,T,U,V,ay,az,W,X,Y,Z,B,aa int32
var ab,aA,ac,ad,aB,ae,af,q,ag,ah,ai,aj int32
var C int64
D=0
ak=m.G0
b=ak-128
m.G0=b
al= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(l0)+uint32(_consts[221]))
am= *_i32(a,uint32(E)+44)
*_i32(a,uint32(b)+24)=D
C=0
*_i64(a,uint32(b)+16)=C
*_i64(a,uint32(b)+8)=C
*_i64(a,uint32(b))=C
F=E+40
j=int32(1)<<(uint(am)%32)
G= -1
d=D
e=b+32
r=l0+396
f=G
g=G
d:if d==8{goto e
}
*_i32(a,uint32(e))=d
Z=e+8
*_i32(a,uint32(Z))= -1
B= *_i32(a,uint32(r))
*_i32(a,uint32(e+4))=B
if B!=0{goto f
}
ai=f
aj=g
g:d=d+1
e=e+12
r=r+4
f=ai
g=aj
goto d
e:if base.B2i32(g!= -1)&base.B2i32(g<j)==0{goto h
}
i:if base.B2i32(f!= -1)&base.B2i32(f<j)==0{goto j
}
k:Fn37972(m,b+32,8,12,17298)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
s=0
h=s
k=s
c=s
l:if h==96{i=7
goto a
}
t=b+32+h
H= *_i32(a,uint32(t+8))
if H== -1{goto m
}
if j<=H{goto n
}
I=c
o:h=h+12
k=k+1
c=I
goto l
h:an= *_i32(a,uint32(l0)+44)
Fn26098(m,an,7,9184081,0)
a=m.M
ao=m.ExcPending
if ao==0{goto i
}
b:return
j:ap= *_i32(a,uint32(l0)+44)
Fn26098(m,ap,7,9250787,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto k
a:L=0
u=c
v=b+32+c*12
w=L
x=L
p:if i<u{goto q
}
W= *_i32(a,uint32(v))
if l2==W{goto r
}
X=w
s:if l3==W{goto t
}
Y=x
u:u=u+1
v=v+12
w=X
x=Y
goto p
n:as= *_i32(a,uint32(b)+116)
*_i32(a,uint32(l1)+24)=as
*_i32(a,uint32(b)+24)=1
if h==84{i=6
goto a
}
at= *_i32(a,uint32(t))
*_i32(a,uint32(l1)+16)=at
*_i32(a,uint32(b)+16)=1
J=5
if uint32(J)<uint32(k){i=J
goto a
}
au= *_i32(a,uint32(t+12))
*_i32(a,uint32(l1)+20)=au
K=1
*_i32(a,uint32(b)+20)=K
i=k-K
goto a
m:I=c+1
goto o
q: *_i32(a,uint32(b))=w
*_i32(a,uint32(b)+12)=x
y= -5
l=i
n=0
v:if n==5{goto c
}
av=int32(*_i8(a,uint32(n)+uint32(_consts[222])))
N=1
O=(av-N)<<2
P=b+O
aw= *_i32(a,uint32(P))
if aw!=N{goto w
}
R=l
x:S=1
y=y+S
l=R
n=n+S
goto v
y:p=y
z:if p!=0{goto A
}
m.G0=b+128
return
c:goto y
w:o=l
z=b+32+l*12
B:if o<c{goto c
}
A= *_i32(a,uint32(z))
if base.B2i32(l2!=A)&base.B2i32(l3!=A)!=0{Q=1
*_i32(a,uint32(P))=Q
*_i32(a,uint32(l1+O))=A
R=o-Q
goto x
}
o=o-1
z=z-12
goto B
A:ax=int32(*_i8(a,uint32(p)+uint32(_consts[223])))
T=1
U=(ax-T)<<2
V=b+U
ay= *_i32(a,uint32(V))
if ay!=T{goto C
}
D:p=p+1
goto z
C: *_i32(a,uint32(V))=1
az= *_i32(a,uint32(b+32+c*12))
*_i32(a,uint32(l1+U))=az
goto D
r: *_i32(a,uint32(l1))=l2
X=1
goto s
t: *_i32(a,uint32(l1)+12)=l3
Y=1
goto u
f:aa= -1
ab= *_i32(a,uint32(B)+4)
if ab!=aa{goto E
}
q=aa
F: *_i32(a,uint32(Z))=q
if l3==d{goto G
}
ag=f
H:if l2==d{goto I
}
ah=g
J:ai=ag
aj=ah
goto g
E:aA= *_i32(a,uint32(F))
if aA==0{goto K
}
ac=ab-al
ad=1
aB= *_i32(a,uint32(F)+4)
ae=ad<<(uint(aB)%32)
af=ac&(ae-ad)-ae&ac
L:q=int32(int64(af)+int64(j))
goto F
K:af=0
goto L
G:ag=q
goto H
I:ah=q
goto J
}
func Fn27565(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ab,r,j,ac,aR,aS,ad,s,ae,k,t,aT,af,aU,ag,ah int32
var ai,aV,aW,u,aj,ak,al,v,w,x,y,z,b,g,A,B int32
var am,C,an,ao,aX,l,D,ap,aY,aq,E,aZ,ar,a0,a1,F int32
var as,at,G,au,a2,c,a3,av,aw,H,n,I,o,a4,ax,ay int32
var az,a5,aA,a6,J,aB,K,a7,a8,aC,aD,L,h,aE,N,O int32
var P,Q,R,d,i,S,e,a9,T,ba,U,aF,aG,aH,bb,V int32
var aI,aJ,bc,W,bd,X,aK,aL,Y,aM,be,f,bf,aN,aO,Z int32
var p,aa,q,bg,aP,aQ int32
_,_=a3,bf
ab=l2<<16
r=l0+l2*72
j= *_i32(a,uint32(r)+24)
ac= *_i32(a,uint32(l0)+uint32(_consts[224]))
aR= *_i32(a,uint32(l0)+uint32(_consts[225]))
aS=int32(*_u8(a,uint32(aR)+140))
if aS&8!=0{goto f
}
az=2
a5=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
aA=l0+l2*1336
a6= *_i32(a,uint32(aA)+244)
J=int32(uint32(a5)>>(uint(a6)%32))
if uint32(J)<=uint32(az){goto g
}
aB=J
h:K=2
a7=int32(*_u8(a,uint32(l1)+uint32(_consts[227])))
a8= *_i32(a,uint32(aA)+248)
aC=int32(uint32(a7)>>(uint(a8)%32))
if uint32(aC)<=uint32(K){goto i
}
aD=aC
j:L=1
h= *_i32(a,uint32(r)+40)
aE=J<<2
N=j
O=L
P=j+h
Q=j+h<<(uint(L)%32)
R=ab+aE+ac+7
k:if O==aD-L{goto a
}
d=0
i=R
l:if d==aB-K{goto m
}
S=d+N
e=1
a9=int32(*_u8(a,uint32(S+e)))
T=d+Q
ba=int32(*_u8(a,uint32(T+e)))
U=2
aF=int32(*_u8(a,uint32(T+U)))
aG=int32(*_u8(a,uint32(S+U)))
aH=d+P
bb=int32(*_u8(a,uint32(aH+U)))
V=aF+(aG+bb<<(uint(e)%32))
aI=int32(*_u8(a,uint32(T)))
aJ=int32(*_u8(a,uint32(S)))
bc=int32(*_u8(a,uint32(aH)))
W=aI+(aJ+bc<<(uint(e)%32))
bd=base.B2i32(V==W)
*_u8(a,uint32(i))=uint8(bd)
X=aI+aF-(aJ+aG)+(ba-a9)<<(uint(e)%32)
aK=31
aL=X>>(uint(aK)%32)
Y=V-W
aM=Y>>(uint(aK)%32)
be=X^aL-aL+(Y^aM-aM)
*_u16(a,uint32(i-3))=uint16(be)
if V==W{goto n
}
f=base.I32_div_s(X<<16,Y)
if f< -72302{goto o
}
if f< -3193{goto p
}
bf=base.B2i32(f<59426)
if f<59426{goto q
}
aN=31
r:if f<59426{goto s
}
aO=24
t:Z=aN
p=aO
b:aa=p<<2+25355616
q=p
u:if uint32(Z)<uint32(q){goto v
}
bg= *_i32(a,uint32(aa))
if f<=bg{aP=q
goto c
}
aa=aa+4
q=q+1
goto u
a:return
f:ad=1
s=j<<(uint(ad)%32)
ae= *_i32(a,uint32(r)+40)
k=ae<<(uint(ad)%32)
t=2
aT=int32(*_u8(a,uint32(l1)+uint32(_consts[227])))
af=l0+l2*1336
aU= *_i32(a,uint32(af)+248)
ag=int32(uint32(aT)>>(uint(aU)%32))
if uint32(ag)<=uint32(t){goto w
}
ah=ag
x:ai=2
aV=int32(*_u8(a,uint32(l1)+uint32(_consts[226])))
aW= *_i32(a,uint32(af)+244)
u=int32(uint32(aV)>>(uint(aW)%32))
if uint32(u)<=uint32(ai){goto y
}
aj=u
z:ak=1
al=u<<2
v=s
w=ak
x=s+k
y=s+ae<<(uint(t)%32)
z=ab+al+ac+7
A:if w==ah-1{goto a
}
b=0
g=z
B:if b==aj<<(uint(ak)%32)-4{goto C
}
A=b+y
B=4
am=int32(*_u16(a,uint32(A+B)))
C=b+v
an=int32(*_u16(a,uint32(C+B)))
ao=b+x
aX=int32(*_u16(a,uint32(ao+B)))
l=1
D=am+(an+aX<<(uint(l)%32))
ap=int32(*_u16(a,uint32(A)))
aY=int32(*_u16(a,uint32(ao)))
aq=int32(*_u16(a,uint32(C)))
E=ap+(aY<<(uint(l)%32)+aq)
aZ=base.B2i32(D==E)
*_u8(a,uint32(g))=uint8(aZ)
ar=2
a0=int32(*_u16(a,uint32(A+ar)))
a1=int32(*_u16(a,uint32(C+ar)))
F=am+ap-(aq+an)+(a0-a1)<<(uint(l)%32)
as=31
at=F>>(uint(as)%32)
G=D-E
au=G>>(uint(as)%32)
a2=F^at-at+(G^au-au)
*_u16(a,uint32(g-3))=uint16(a2)
if D==E{goto D
}
c=base.I32_div_s(F<<16,G)
if c< -72302{goto E
}
if c< -3193{goto F
}
a3=base.B2i32(c<59426)
if c<59426{goto G
}
av=31
H:if c<59426{goto I
}
aw=24
J:H=av
n=aw
d:I=n<<2+25355616
o=n
K:if uint32(H)<uint32(o){goto L
}
a4= *_i32(a,uint32(I))
if c<=a4{ax=o
goto e
}
I=I+4
o=o+1
goto K
w:ah=t
goto x
y:aj=ai
goto z
C:v=v+k
w=w+1
x=k+x
y=k+y
z=z+al
goto A
D:ay=255
M: *_u8(a,uint32(g-l))=uint8(ay)
b=b+2
g=g+4
goto B
N:ay=ax
goto M
E:H=7
n=0
goto d
F:H=15
n=8
goto d
G:av=23
goto H
I:aw=16
goto J
e:goto N
L:ax=31
goto e
g:aB=az
goto h
i:aD=K
goto j
m:N=N+h
O=O+1
P=h+P
Q=h+Q
R=R+aE
goto k
n:aQ=255
O: *_u8(a,uint32(i-e))=uint8(aQ)
d=d+1
i=i+4
goto l
P:aQ=aP
goto O
o:Z=7
p=0
goto b
p:Z=15
p=8
goto b
q:aN=23
goto r
s:aO=16
goto t
c:goto P
v:aP=31
goto c
}
func Fn30289(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var as,at,au,k,d,F,G,l,H,av,aw,I,ax,ay,az,aA int32
var aB,J,K,L,N,O,aC,aD,f,P,q,g,r,n,s,Q int32
var aE,o,R,S,h,t,T,U,V,e,aF,u,v,W,X,i int32
var w,x,aG,Y,y,z,Z,aa,A,ab,B,c,b,ac,ad,ae int32
var af,ag,C,ah,aH,aI,aJ,aK,ai,aj,aL,D,ak,al,am,aM int32
var p,an,E,ao,aN,j,ap,aO,aP,aQ,aR,aq,ar int32
as=m.G0
at=m.G4
if as-at<65536{goto d
}
au=m.G0
k=au-16
m.G0=k
d= *_i32(a,uint32(l0)+344)
F= *_i32(a,uint32(l0)+244)
if 0<F{goto e
}
L=F
f:N= *_i32(a,uint32(d)+24)
O= *_i32(a,uint32(d)+28)
if N<O{goto g
}
p=l0
an=L
E=d
ao=k
h:aN= *_i32(a,uint32(E)+16)
*_i32(a,uint32(E)+16)=aN+1
j= *_i32(a,uint32(p)+344)
if 2<=an{goto i
}
ap= *_i32(a,uint32(p)+248)
aO= *_i32(a,uint32(j)+16)
aP= *_i32(a,uint32(p)+240)
if uint32(aO)<uint32(aP-1){goto j
}
aR= *_i32(a,uint32(ap)+72)
*_i32(a,uint32(j)+28)=aR
a: *_i64(a,uint32(j)+20)=0
aq=ao
ar=1
k:m.G0=aq+16
return ar
d:base.Wasm_trap_unreachable()
for{}
e:G=0
l=0
l:H= *_i32(a,uint32(l0+l+248))
av= *_i32(a,uint32(H)+4)
aw= *_i32(a,uint32(d+72+av<<2))
I= *_i32(a,uint32(H)+12)
ax= *_i32(a,uint32(d)+16)
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(ay)+32)
aA=m.T0[az].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,aw,I*ax,I,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
*_i32(a,uint32(l+k))=aA
J=G+1
K= *_i32(a,uint32(l0)+244)
if J<K{G=J
l=l+4
goto l
}
L=K
goto f
b:return 0
g:aC= *_i32(a,uint32(l0)+264)
aD= *_i32(a,uint32(d)+20)
f=l0
P=O
q=aC
g=d
r=aD
n=N
s=k
Q=d+32
aE=l0+248
m:if uint32(r)<uint32(q){goto n
}
D=P
ak=q
o:al=0
*_i32(a,uint32(g)+20)=al
am=n+1
if am<D{P=D
q=ak
r=al
n=am
goto m
}
aM= *_i32(a,uint32(f)+244)
p=f
an=aM
E=g
ao=s
goto h
n:o=r
p:R= *_i32(a,uint32(f)+244)
if 0<R{goto q
}
r:aH= *_i32(a,uint32(f)+364)
aI= *_i32(a,uint32(aH)+4)
aJ=m.T0[aI].(func(*base.Module,int32,int32)int32)(m,f,Q)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
if aJ==0{goto s
}
ai=o+1
aj= *_i32(a,uint32(f)+264)
if uint32(ai)<uint32(aj){o=ai
goto p
}
aL= *_i32(a,uint32(g)+28)
D=aL
ak=aj
goto o
q:S=0
h=S
t=S
t:T=t<<2
U= *_i32(a,uint32(aE+T))
V= *_i32(a,uint32(U)+56)
if V<=0{C=h
goto c
}
e= *_i32(a,uint32(U)+52)
if e<=0{C=h
goto c
}
aF= *_i32(a,uint32(T+s))
u=2
v=0
W=7
X=e&W
i=h
w=v
x=Q+h<<(uint(u)%32)
u:aG= *_i32(a,uint32(aF+n<<(uint(u)%32)+w<<2))
Y=aG+o*e<<(uint(W)%32)
if X!=0{goto v
}
ab=Y
B=i
w:if base.B2i32(uint32(e)<8)==0{goto x
}
y:af=i+e
ag=w+1
if ag!=V{i=af
w=ag
x=x+e<<(uint(u)%32)
goto u
}
C=af
c:ah=t+1
if ah!=R{h=C
t=ah
goto t
}
goto r
v:y=x
z=Y
Z=0
z: *_i32(a,uint32(y))=z
aa=z+128
A=Z-1
if v-X!=A{y=y+4
z=aa
Z=A
goto z
}
ab=aa
B=i-A
goto w
x:c=g+B<<2
b=ab
ac=B+(v-e)
A: *_i32(a,uint32(c+60))=b+896
*_i32(a,uint32(c+56))=b+768
*_i32(a,uint32(c+52))=b+640
*_i32(a,uint32(c+48))=b+512
*_i32(a,uint32(c+44))=b+384
*_i32(a,uint32(c+40))=b+256
*_i32(a,uint32(c+36))=b+128
ad=c+32
*_i32(a,uint32(ad))=b
ae=ac+8
if i!=ae{c=ad
b=b+1024
ac=ae
goto A
}
goto y
s: *_i32(a,uint32(g)+20)=o
*_i32(a,uint32(g)+24)=n
aq=s
ar=0
goto k
i: *_i32(a,uint32(j)+28)=1
goto a
j:aQ= *_i32(a,uint32(ap)+12)
*_i32(a,uint32(j)+28)=aQ
goto a
}
func Fn30378(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var l,aF,aG,aH,L,N,n,c,b,O,P,Q,d,R,S,h int32
var aI,T,aJ,aK,U,aL,aM,V,aN,aO,W,aP,o,X,p,Y int32
var aQ,Z,aR,aa,aS,ab,e,f,ac,q,i,ad,ae,af,r,ag int32
var s,t,u,aT,v,aU,ah,ai,aV,aW,aX,aj,aY,w,x,y int32
var z,A,B,j,C,D,E,ak,F,al,G,am,g,H,aZ,a0 int32
var a1,I,a2,an,ao,ap,a3,a4,J,k,aq,ar,as,at,au,K int32
var av,aw,a5,a6,ax,ay,a7,a8,a9,az,aA,aB,ba,aC,aD,bb int32
var aE,bc int32
l=0
aF= *_i32(a,uint32(l1)+28)
aG= *_i32(a,uint32(l0)+332)
aH= *_i32(a,uint32(aG)+20)
if aH!=0{goto c
}
L=3
d:N=aF<<(uint(L)%32)
n= *_i32(a,uint32(l0)+236)
if n< -1{goto a
}
c= *_i32(a,uint32(l0)+28)
b=N-c
if b<=0{goto a
}
O=n+2
P=3
Q=O&P
if uint32(P)<=uint32(n+1){goto e
}
X=l
f:p=X<<2+l2-4
Y=Q
g:if b!=0{goto h
}
i:aa=Y-1
if aa!=0{p=p+4
Y=aa
goto g
}
a:aS= *_i32(a,uint32(l1)+12)
if aS<=0{goto b
}
ab= *_i32(a,uint32(l0)+192)
e=ab<<6
f=65536-ab<<9
ac=N-2
if ac!=0{goto j
}
J=l3
k=l2-4
aq=0
k:ar= *_i32(a,uint32(k))
as= *_i32(a,uint32(J))
at=4
au=k+at
K= *_i32(a,uint32(au))
av=int32(*_u8(a,uint32(K)))
aw= *_i32(a,uint32(k+8))
a5=int32(*_u8(a,uint32(aw)))
a6=int32(*_u8(a,uint32(ar)))
ax=a5+a6
ay=ax+av
a7=int32(*_u8(a,uint32(K)+1))
a8=int32(*_u8(a,uint32(aw)+1))
a9=int32(*_u8(a,uint32(ar)+1))
az=a7+(a8+a9)
aA=32768
aB=16
ba=int32(uint32(f*av+(ay+ax+az)*e+aA)>>(uint(aB)%32))
*_u8(a,uint32(as))=uint8(ba)
aC=int32(*_u8(a,uint32(K)+1))
aD=1
bb=int32(uint32(f*aC+(az<<(uint(aD)%32)+ay-aC)*e+aA)>>(uint(aB)%32))
*_u8(a,uint32(as)+1)=uint8(bb)
aE=aq+aD
bc= *_i32(a,uint32(l1)+12)
if aE<bc{J=J+at
k=au
aq=aE
goto k
}
b:return
c:L=l
goto d
e:d=l2-4
R=l
l:S=0
h=base.B2i32(b==S)
if h==S{goto m
}
n:if h==0{goto o
}
p:if h==0{goto q
}
r:if h==0{goto s
}
t:o=R+4
if O&-4!=o{d=d+16
R=o
goto l
}
if Q==0{goto a
}
X=o
goto f
m:aI= *_i32(a,uint32(d))
T=aI+c
aJ=int32(*_u8(a,uint32(T-1)))
base.MemoryFill(m,T,aJ,b)
goto n
o:aK= *_i32(a,uint32(d+4))
U=aK+c
aL=int32(*_u8(a,uint32(U-1)))
base.MemoryFill(m,U,aL,b)
goto p
q:aM= *_i32(a,uint32(d+8))
V=aM+c
aN=int32(*_u8(a,uint32(V-1)))
base.MemoryFill(m,V,aN,b)
goto r
s:aO= *_i32(a,uint32(d+12))
W=aO+c
aP=int32(*_u8(a,uint32(W-1)))
base.MemoryFill(m,W,aP,b)
goto t
h:aQ= *_i32(a,uint32(p))
Z=aQ+c
aR=int32(*_u8(a,uint32(Z-1)))
base.MemoryFill(m,Z,aR,b)
goto i
j:q=0
u:i=2
ad=q<<(uint(i)%32)
ae= *_i32(a,uint32(l3+ad))
af=l2+ad
r= *_i32(a,uint32(af))
ag=int32(*_u8(a,uint32(r)))
s=1
t=q+s
u= *_i32(a,uint32(l2+t<<(uint(i)%32)))
aT=int32(*_u8(a,uint32(u)))
v= *_i32(a,uint32(af-4))
aU=int32(*_u8(a,uint32(v)))
ah=aT+aU
ai=ah+ag
aV=int32(*_u8(a,uint32(r)+1))
aW=int32(*_u8(a,uint32(u)+1))
aX=int32(*_u8(a,uint32(v)+1))
aj=aV+(aW+aX)
aY=int32(uint32(f*ag+(ai+ah+aj)*e+32768)>>16)
*_u8(a,uint32(ae))=uint8(aY)
x=r+s
z=ae+s
B=v+i
C=aj
E=u+i
F=ac
G=ai
w=x
y=z
A=B
j=C
D=E
ak=F
al=G
v:am=int32(*_u8(a,uint32(w)))
g=1
H=w+g
aZ=int32(*_u8(a,uint32(H)))
a0=int32(*_u8(a,uint32(D)))
a1=int32(*_u8(a,uint32(A)))
I=aZ+(a0+a1)
a2=int32(uint32(f*am+(al+j-am+I)*e+32768)>>16)
*_u8(a,uint32(y))=uint8(a2)
an=y+g
ao=ak-g
if ao!=0{x=H
z=an
B=A+g
C=I
E=D+g
F=ao
G=j
w=x
y=z
A=B
j=C
D=E
ak=F
al=G
goto v
}
ap=int32(*_u8(a,uint32(H)))
a3=int32(uint32(f*ap+(I<<1+j-ap)*e+32768)>>16)
*_u8(a,uint32(an))=uint8(a3)
a4= *_i32(a,uint32(l1)+12)
if t<a4{q=t
goto u
}
goto b
goto b
}
func Fn31268(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var f,av,j,g,aw,R,C,S,ax,d,D,T,ay,e,E,az int32
var aA,aB,aC,p,F,aD,q,U,k,l,V,r,G,W,n,o int32
var H,b,h,c,X,Y,s,Z,I,J,aa,aE,ab,ac,K,ad int32
var ae,t,af,u,v,aF,L,aG,ag,aH,ah,aI,ai,i,w,aj int32
var x,ak,N,O,al,aJ,am,an,P,ao,ap,y,aq,z,A,aK int32
var Q,aL,ar,aM,as,aN,at,au,B int32
f=0
av=m.G0
j=av-16
m.G0=j
g= *_i32(a,uint32(l0))
aw= *_i32(a,uint32(g)+100)
*_i32(a,uint32(j)+12)=f
R= *_i32(a,uint32(g)+552)
if l1!=0{goto d
}
d=f
e:if l2!=0{goto f
}
e=f
g:if uint32(e^-1)<=uint32(d){B=f
goto a
}
if d|e==0{B=f
goto a
}
E=d+e+1
if uint32(R)<uint32(E){goto h
}
i:p=0
if d==p{goto j
}
F=0
if e==F{b=p
h=f
c=F
goto b
}
aD= *_i32(a,uint32(g)+548)
q=p
U=f
k=aD
l=F
k:V=2
r= *_i32(a,uint32(l1+q<<(uint(V)%32)))
G= *_i32(a,uint32(l2+l<<(uint(V)%32)))
if uint32(r)<uint32(G){goto l
}
if uint32(G)<uint32(r){goto m
}
*_i32(a,uint32(k))=r
W=l+1
n:n=q+1
o=W
o:H=U+1
if uint32(d)<=uint32(n){b=n
h=H
c=o
goto b
}
if uint32(o)<uint32(e){q=n
U=H
k=k+4
l=o
goto k
}
b=n
h=H
c=o
b:if uint32(b)<uint32(d){goto p
}
i=h
q:w= *_i32(a,uint32(g)+548)
if uint32(c)<uint32(e){goto r
}
au=i
s: *_i32(a,uint32(w+au<<2))=0
B=w
a:m.G0=j+16
return B
d:C=0
t:S=C+4
ax= *_i32(a,uint32(l1+C))
if ax!=0{C=S
goto t
}
d=(S-4)>>2
goto e
f:D=0
u:T=D+4
ay= *_i32(a,uint32(l2+D))
if ay!=0{D=T
goto u
}
e=(T-4)>>2
goto g
h:az= *_i32(a,uint32(g)+548)
aA=Fn30786(m,aw,4,R,E,az,j+12)
a=m.M
aB=m.ExcPending
if aB!=0{goto v
}
*_i32(a,uint32(g)+548)=aA
aC= *_i32(a,uint32(j)+12)
if aC!=0{B=f
goto a
}
*_i32(a,uint32(g)+552)=E
goto i
v:return 0
j:b=p
h=f
c=0
goto b
l: *_i32(a,uint32(k))=r
W=l
goto n
m: *_i32(a,uint32(k))=G
n=q
o=l+1
goto o
p:X=h+d
Y= *_i32(a,uint32(g)+548)
s=(d-b)&3
if s==0{goto w
}
Z=2
I=Y+h<<(uint(Z)%32)
J=l1+b<<(uint(Z)%32)
aa=s
x:aE= *_i32(a,uint32(J))
*_i32(a,uint32(I))=aE
ab=4
ac=aa-1
if ac!=0{I=I+ab
J=J+ab
aa=ac
goto x
}
K=h+s
ad=b+s
y:if uint32(b-d)<=4294967292{goto z
}
A:i=X-b
goto q
w:K=h
ad=b
goto y
z:ae=2
t=0
af=X-K-b
B:u=t+(Y+K<<(uint(ae)%32))
v=t+(l1+ad<<(uint(ae)%32))
aF= *_i32(a,uint32(v))
*_i32(a,uint32(u))=aF
L=4
aG= *_i32(a,uint32(v+L))
*_i32(a,uint32(u+L))=aG
ag=8
aH= *_i32(a,uint32(v+ag))
*_i32(a,uint32(u+ag))=aH
ah=12
aI= *_i32(a,uint32(v+ah))
*_i32(a,uint32(u+ah))=aI
ai=af-L
if ai!=0{t=t+16
af=ai
goto B
}
goto A
r:aj=i+e
x=(e-c)&3
if x==0{goto C
}
ak=2
N=l2+c<<(uint(ak)%32)
O=w+i<<(uint(ak)%32)
al=x
D:aJ= *_i32(a,uint32(N))
*_i32(a,uint32(O))=aJ
am=4
an=al-1
if an!=0{N=N+am
O=O+am
al=an
goto D
}
P=i+x
ao=c+x
E:if uint32(c-e)<=4294967292{goto F
}
c:au=aj-c
goto s
C:P=i
ao=c
goto E
F:ap=2
y=0
aq=aj-P-c
G:z=y+(w+P<<(uint(ap)%32))
A=y+(l2+ao<<(uint(ap)%32))
aK= *_i32(a,uint32(A))
*_i32(a,uint32(z))=aK
Q=4
aL= *_i32(a,uint32(A+Q))
*_i32(a,uint32(z+Q))=aL
ar=8
aM= *_i32(a,uint32(A+ar))
*_i32(a,uint32(z+ar))=aM
as=12
aN= *_i32(a,uint32(A+as))
*_i32(a,uint32(z+as))=aN
at=aq-Q
if at!=0{y=y+16
aq=at
goto G
}
goto c
goto c
}
func Fn31386(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{c:=m.M
var k,r,g,am,A,a,l,n,B,h,C,D,E,F,G,o int32
var H,I,J,p,an,i,ao,s,K,q,t,L,N,O,P,Q int32
var R,S,j,T,U,V,W,X,d,Y,Z,aa,ab,ac,ad,e int32
var ap,u,ae,af,v,ag,ah,ai,f,aq,ar,w,as,x,aj,y int32
var b,ak,al,z int32
_,_=an,ao
k= *(*int32)(unsafe.Add(c,uint32(l0)+2752))
if k&4==0{z=l2
goto c
}
r= *(*int32)(unsafe.Add(c,uint32(l0)+2756))
g=r+l1*516+48
am=int32(*(*uint8)(unsafe.Add(c,uint32(g)+212)))
if am!=0{z=l2
goto c
}
A=l2>>31
a=l2^A-A
if l1!=0{goto g
}
if k&1==0{goto b
}
h:l= *(*int32)(unsafe.Add(c,uint32(g)+8))
if l!=0{goto i
}
U=(a+32)&2147483584
V=a
j:if a<U|48{goto k
}
W=a
l:d=W
m:if l1!=0{goto n
}
if k&8!=0{goto o
}
if d<=47{goto p
}
if uint32(d)<=127{goto q
}
b=(d+32)&2147483584
a:ak=0
if l2<ak{goto r
}
al=b
s:z=al
c:return z
b:if uint32(a)<80{goto t
}
ab=a
u:ac=56
if uint32(a)<=uint32(ac){goto v
}
ad=a
w:if l4&1!=0{goto x
}
e=ad
y:ap= *(*int32)(unsafe.Add(c,uint32(g)+8))
if ap==0{b=e
goto a
}
u= *(*int32)(unsafe.Add(c,uint32(g)+16))
if uint32(e-u+39)<=78{goto z
}
if uint32(e)<=191{goto A
}
f=0
if base.B2i32(base.B2i32(f<l2)&base.B2i32(f<l3)==f)&base.B2i32(f<=l2&l3)!=0{y=f
goto d
}
aq= *(*int32)(unsafe.Add(c,uint32(r)+4))
ar= *(*int32)(unsafe.Add(c,uint32(aq)+88))
w=int32(*(*uint16)(unsafe.Add(c,uint32(ar)+12)))
if 10<=uint32(w){goto B
}
x=l3
C:aj=x>>31
y=x^aj-aj
d:b=(e-y+32)& -64
goto a
g:if k&2!=0{goto h
}
if l5&2==0{goto b
}
if 192<=uint32(a){goto b
}
b=a
goto a
D:if T-48<a{goto E
}
X=a
F:d=X
goto m
e:T=(j+32)& -64
if a<j{goto D
}
U=T
V=j
goto j
f:P= *(*int32)(unsafe.Add(c,uint32(g+L*12)+16))
Q=a-P
R=Q>>31
if uint32(Q^R-R)<uint32(N){goto G
}
S=O
H:j=S
goto e
I:n=l1*516+r+76
B=0
h=98
C=a
J:D= *(*int32)(unsafe.Add(c,uint32(n)))
E=a-D
F=31
G=E>>(uint(F)%32)
o=E^G-G
H= *(*int32)(unsafe.Add(c,uint32(n-12)))
I=a-H
J=I>>(uint(F)%32)
p=I^J-J
an=base.B2i32(uint32(p)<uint32(h))
if uint32(p)<uint32(h){goto K
}
i=h
L:ao=base.B2i32(uint32(o)<uint32(i))
if uint32(o)<uint32(i){goto M
}
s=i
N:if uint32(p)<uint32(h){goto O
}
K=C
P:if uint32(o)<uint32(i){goto Q
}
q=K
R:t=B+2
if l&-2!=t{n=n+24
B=t
h=s
C=q
goto J
}
if l&1==0{j=q
goto e
}
L=t
N=s
O=q
goto f
i:if l!=1{goto I
}
L=0
N=98
O=a
goto f
K:i=p
goto L
M:s=o
goto N
O:K=H
goto P
Q:q=D
goto R
G:S=P
goto H
k:W=V
goto l
E:X=j
goto F
n:Y=64
if d<Y{b=Y
goto a
}
b=(d+16)&2147483584
goto a
o:Z=64
if d<Z{b=Z
goto a
}
b=(d+32)&2147483584
goto a
p:b=d>>1+32
goto a
q:aa=(d+22)&192
if 4294967264<uint32(aa-a-16){b=aa
goto a
}
if!(47<uint32(a)){b=int32(uint32(a)>>1)|32
goto a
}
b=a
goto a
t:ab=64
goto u
v:ad=ac
goto w
x:e=ab
goto y
z:ae=48
if u<=ae{goto S
}
af=u
T:b=af
goto a
S:af=ae
goto T
A:v=e&63
if uint32(v)<10{b=e
goto a
}
ag=e&192
if uint32(v)<=31{goto U
}
ah=54
if uint32(v)<uint32(ah){goto V
}
ai=e
W:b=ai
goto a
U:b=ag|10
goto a
V:ai=ag|ah
goto W
B:if 29<uint32(w&65535){y=f
goto d
}
as=base.I32_div_s(l3*((30-w)&65535),int32(20))
x=as
goto C
r:al=ak-b
goto s
}
func Fn32931(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var am,an,ao,l,C,D,n,E,ap,aq,F,G,ar,H,g,h int32
var I,o,p,f,i,as,J,q,K,at,au,L,r,av,aw,ax int32
var N,O,s,P,Q,ay,az,t,b,R,S,aA,T,U,aB,V int32
var W,X,j,k,aC,c,aD,aE,u,Y,v,Z,aa,aF,aG,w int32
var ab,x,ac,ad,d,ae,af,aH,ag,aI,ah,aJ,aK,aL,ai,aj int32
var ak,al,aM,y,aN int32
var z float64
var aO,aP,aQ,aR,aS,A,aT,aU,aV,aW,aX,e,B int64
am=int32(*_u16(a,uint32(l0)+72))
an=int32(*_u16(a,uint32(l0)+70))
ao=int32(*_u16(a,uint32(l0)+68))
l=base.I32_extend16_s(am+(an+ao))
if 0<l{goto f
}
al= *_i32(a,uint32(l0)+92)
aM= *_i32(a,uint32(al))
*_i32(a,uint32(l5))=aM*1000
y=al+4
b:aN= *_i32(a,uint32(y))
*_i32(a,uint32(l6))=aN*1000
return
f:z=base.F64_floor(base.F64_div(l1,float64(1000)))
if l2!=0{goto g
}
C=int32(*_i16(a,uint32(l0)+68))
if 0<C{goto h
}
n=base.I32_extend16_s(0-C)
E=int32(*_i16(a,uint32(l0)+70))
if n<E{goto i
}
aq= *_i32(a,uint32(l0)+84)
F=aq+base.I32_extend16_s(n-E)<<3
aR=int64(*_u32(a,uint32(F)))
aS=int64(*_u32(a,uint32(F+4)))
A=aR<<32|aS
c:if base.F64_lt(z,base.F64_convert_i64_s(A))!=0{G= *_i32(a,uint32(l0)+92)
ar= *_i32(a,uint32(G))
*_i32(a,uint32(l5))=ar*1000
y=G+4
goto b
}
g:H=3
g=l4&H
h=l3&H
I=int32(*_i16(a,uint32(l0)+68))
o=12
p=l
f=l&65535-1
j:i=p-1
if base.I32_extend16_s(p)<=I{goto k
}
q=base.I32_extend16_s(i-I)
K=int32(*_i16(a,uint32(l0)+70))
if q<K{goto l
}
au= *_i32(a,uint32(l0)+84)
L=au+base.I32_extend16_s(q-K)<<3
aW=int64(*_u32(a,uint32(L)))
aX=int64(*_u32(a,uint32(L+4)))
e=aW<<32|aX
d:if l2==0{B=e
goto e
}
if base.F64_ge(z,base.F64_convert_i64_s(e-86400))==0{B=e
goto e
}
if f==0{goto m
}
N= *_i32(a,uint32(l0)+92)
O= *_i32(a,uint32(l0)+96)
s=1
P=int32(*_u8(a,uint32(O+(f-s)&65535)))
Q=N+P<<3
ay= *_i32(a,uint32(Q)+4)
az= *_i32(a,uint32(Q))
t=N
b=ay+az
R=O
S=P<<(uint(s)%32)|s
n:aA= *_i32(a,uint32(S<<2+t))
T=0
U=base.B2i32(aA==T)
aB=int32(*_u8(a,uint32(R+i&65535)))
V=t+aB<<3
W= *_i32(a,uint32(V)+4)
X=base.B2i32(W!=T)
j=U&X
k=X|U^1
aC= *_i32(a,uint32(V))
c=W+aC
if b<=c{goto o
}
aF=base.B2i32(g==1)
if k&aF!=0{goto p
}
aG=base.B2i32(g==3)
if j&aG!=0{goto q
}
if l4&o==4{goto r
}
w=c
s:if k!=0{goto t
}
ab=w
u:if g==3{goto v
}
x=w
w:if j!=0{goto x
}
ac=x
y:if g==1{goto z
}
ad=x
A:d=ad
a:B=e+base.I64_extend_i32_s(d)
e:if base.F64_ge(z,base.F64_convert_i64_s(B))!=0{goto B
}
ae=base.I32_extend16_s(f)
if 0<ae{p=ae
f=f-1
goto j
}
af= *_i32(a,uint32(l0)+92)
aH= *_i32(a,uint32(af))
*_i32(a,uint32(l5))=aH*1000
aj=af
ak=1
C:y=ak<<2+aj
goto b
h:D= *_i32(a,uint32(l0)+76)
aO=int64(*_u32(a,uint32(D)))
aP=int64(*_u32(a,uint32(D+4)))
A=aO<<32|aP
goto c
i:ap= *_i32(a,uint32(l0)+80)
aQ=int64(*_i32(a,uint32(ap+n<<2)))
A=aQ
goto c
B:ag= *_i32(a,uint32(l0)+92)
aI= *_i32(a,uint32(l0)+96)
ah=aI+i&65535
aJ=int32(*_u8(a,uint32(ah)))
aK= *_i32(a,uint32(ag+aJ<<3))
*_i32(a,uint32(l5))=aK*1000
aL=int32(*_u8(a,uint32(ah)))
ai=1
aj=ag
ak=aL<<(uint(ai)%32)|ai
goto C
k:as= *_i32(a,uint32(l0)+76)
J=as+i&65535<<3
aT=int64(*_u32(a,uint32(J)))
aU=int64(*_u32(a,uint32(J+4)))
e=aT<<32|aU
goto d
l:at= *_i32(a,uint32(l0)+80)
aV=int64(*_i32(a,uint32(at+q<<2)))
e=aV
goto d
m:r= *_i32(a,uint32(l0)+92)
av= *_i32(a,uint32(r)+4)
aw= *_i32(a,uint32(r))
ax= *_i32(a,uint32(l0)+96)
t=r
b=av+aw
R=ax
S=1
goto n
o:aD=base.B2i32(h==1)
if aD&k!=0{d=b
goto a
}
aE=base.B2i32(h==3)
if aE&j!=0{d=b
goto a
}
if l3&o!=o{goto D
}
u=b
E:if k!=0{goto F
}
Y=u
G:if h==3{goto H
}
v=u
I:if j!=0{goto J
}
Z=v
K:if h==1{goto L
}
aa=v
M:d=aa
goto a
D:u=c
goto E
F:Y=c
goto G
H:v=Y
goto I
J:Z=c
goto K
L:aa=Z
goto M
p:d=c
goto a
q:d=c
goto a
r:w=b
goto s
t:ab=b
goto u
v:x=ab
goto w
x:ac=b
goto y
z:ad=ac
goto A
}
func Fn34638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var ao,bo,b,ap,bp,H,bq,aq,ar,as,at,y,I,aa,au,ab int32
var g,J,K,br,av,aw,ax,ay,u,az,ac,ad,L,bs,ae,af int32
var aA,ag,c,v,bt,l,bu,bv,bw,aB,aC,aD,bx,aE,N,O int32
var e,f,aF,aG,aH,d,by,aI,aJ,k,bz,bA,bB,aK,aL,aM int32
var bC,z,A,ah,aN,aO,P,aP,n,aQ,bD,aR,aS,aT,aU,B int32
var aV,ai,C,bE,aW,aX,aY,aZ,o,bF,p,bG,bH,bI,a0,a1 int32
var a2,bJ,D,a3,Q,R,a4,bK,q,h,S,a5,a6,a7,E,T int32
var U,aj,V,ak,al,a8,w,W,X,Y,bL,a9,ba,bb,bc,x int32
var bd,am,be,bf,bM,bg,F,r,bN,bh,bi,bj,s,bO,t,bP int32
var bQ,bR,bk,bl,bm,bS,G,an,Z,bn,bT,i,j,bU,bV int32
var bW,bX,bY int64
_=bU
ao=0
bo=m.G0
b=bo-16
m.G0=b
*_i32(a,uint32(b)+12)= -1
*_i32(a,uint32(b))=ao
ap= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+8)=ap
*_i32(a,uint32(b)+4)=ap
bW=Fn35792(m,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
H=Fn35789(m,l1)
a=m.M
bq=m.ExcPending
if bq!=0{goto c
}
if H<0{i=0
j=ao
goto a
}
aq=base.I32_wrap_i64(bW)
ar= *_i32(a,uint32(l0)+8)
if ar&2130706432!=16777216{goto t
}
switch H-8204{case 0:goto u
case 1:y=255
goto j
default:}
as=H-ar&2097151
if 253<uint32(as){goto v
}
at=as
w:y=at
j: *_i32(a,uint32(b)+12)= -1
I=int32(uint32(y)>>23)&256+y
aa= *_i32(a,uint32(b)+4)
au=aa+1
ab=int32(*_u8(a,uint32(aa)))
if 16<=uint32(ab){goto x
}
ad=ab
L=au
y:if ad!=0{goto z
}
bs=int32(*_u8(a,uint32(L)))
ae=bs
af=L+1
A:aA=ae+1
if 5<=ae{goto B
}
aF=aA
aG=af
C:aH=aF+1
d=aG
D:by=int32(*_u8(a,uint32(d)))
if by==I{goto E
}
aO=d+2
P=int32(*_u8(a,uint32(d)+1))
if uint32(P)<162{n=aO
goto k
}
if uint32(P)<=215{n=d+3
goto k
}
if uint32(P)<=251{n=d+4
goto k
}
aP=1
n=aO+int32(uint32(P)>>(uint(aP)%32))&aP+3
k:aQ=aH-1
if 2<aQ{aH=aQ
d=n
goto D
}
bD=int32(*_u8(a,uint32(n)))
if bD==I{goto F
}
aT=0
*_i32(a,uint32(b)+8)=aT
aU=aT
G:B=aU
e:C=B
q:bX=Fn35792(m,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto c
}
aW=base.I32_wrap_i64(bX)-aq
if C<=1{goto H
}
if l3<=0{goto I
}
if l6!=0{goto J
}
K:if l4!=0{goto L
}
M:a3=1
if l5==0{Q=a3
goto r
}
*_i32(a,uint32(l5))=1
Q=a3
r:if C==2{i=Q
j=1
goto a
}
R=Q
N:if l2<=aW{goto O
}
a4=Fn35789(m,l1)
a=m.M
bK=m.ExcPending
if bK!=0{goto c
}
if a4<0{goto P
}
q=2
h=R
S=a4
Q:a5= *_i32(a,uint32(l0)+8)
if a5&2130706432!=16777216{goto R
}
switch S-8204{case 0:goto S
case 1:E=255
goto l
default:}
a6=S-a5&2097151
if 253<uint32(a6){goto T
}
a7=a6
U:E=a7
l:T= *_i32(a,uint32(b)+8)
if T==0{goto V
}
U=T+1
aj=int32(uint32(E)>>23)&256+E
V=int32(*_u8(a,uint32(T)))
ak= *_i32(a,uint32(b)+12)
if 0<=ak{goto W
}
if 16<=uint32(V){goto X
}
be=V
bf=U
Y:bM=Fn34231(m,b,bf,be,aj)
a=m.M
r=bM
f:bY=Fn35792(m,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto c
}
bh=base.I32_wrap_i64(bY)-aq
if 2<=r{goto Z
}
if r==0{i=h
j=q
goto a
}
Z=h
aa:if l2<=bh{i=Z
j=q
goto a
}
bn=Fn35789(m,l1)
a=m.M
bT=m.ExcPending
if bT!=0{goto c
}
if 0<=bn{q=q+1
h=Z
S=bn
goto Q
}
i=Z
j=q
a:if l7!=0{goto ab
}
ac:bU=Fn32234(m,b)
a=m.M
bV=m.ExcPending
if bV==0{m.G0=b+16
return i
}
c:return 0
t:y=H
goto j
u:y=254
goto j
v:at= -1
goto w
m:C=ai
goto q
s:aV=0
*_i32(a,uint32(b)+8)=aV
ai=aV
goto m
x:g=ab
J=au
K=aa
ad:if uint32(g)<=31{goto ae
}
if g&1!=0{goto s
}
if uint32(g)<162{u=J
goto n
}
if uint32(g)<=215{u=K+2
goto n
}
if uint32(g)<=251{u=K+3
goto n
}
ay=1
u=J+int32(uint32(g)>>(uint(ay)%32))&ay+3
n:az=u+1
ac=int32(*_u8(a,uint32(u)))
if 16<=uint32(ac){g=ac
J=az
K=u
goto ad
}
ad=ac
L=az
goto y
ae:br=int32(*_u8(a,uint32(J)))
if I!=br{goto s
}
av=K+2
*_i32(a,uint32(b)+8)=av
*_i32(a,uint32(b)+12)=g-17
aw=1
if g!=16{ai=aw
goto m
}
ax=int32(*_u8(a,uint32(av)))
if uint32(ax)<32{ai=aw
goto m
}
C=ax&1^3
goto q
z:ae=ad
af=L
goto A
B:ag=aA
c=af
af:v=int32(uint32(ag)>>1)
bt=int32(*_u8(a,uint32(c)))
if I<bt{goto ag
}
aE=c+2
N=ag-v
O=int32(*_u8(a,uint32(c)+1))
if uint32(O)<192{e=N
f=aE
goto b
}
if uint32(O)<=239{e=N
f=c+3
goto b
}
if uint32(O)<=253{e=N
f=c+4
goto b
}
e=N
f=aE+O&1+3
b:if 5<e{ag=e
c=f
goto af
}
aF=e
aG=f
goto C
ag:l=int32(*_u8(a,uint32(c)+1))
if uint32(l)<192{goto ah
}
if uint32(l)<=239{goto ai
}
if uint32(l)<=253{goto aj
}
aB=int32(*_u8(a,uint32(c)+4))
aC=int32(*_u8(a,uint32(c)+3))
aD=int32(*_u8(a,uint32(c)+2))
if l==254{e=v
f=c+5+(aC<<8|aD<<16|aB)
goto b
}
bx=int32(*_u8(a,uint32(c)+5))
e=v
f=c+6+(bx|(aC<<16|aD<<24|aB<<8))
goto b
ah:e=v
f=c+2+l
goto b
ai:bu=int32(*_u8(a,uint32(c)+2))
e=v
f=bu|l<<8+c-49149
goto b
aj:bv=int32(*_u8(a,uint32(c)+3))
bw=int32(*_u8(a,uint32(c)+2))
e=v
f=bv|(l<<16|bw<<8)+c-15728636
goto b
E:aI=1
aJ=d+aI
k=int32(*_u8(a,uint32(aJ)))
if k&aI!=0{goto ak
}
if uint32(k)<=161{goto al
}
if uint32(k)<=215{goto am
}
if uint32(k)<=251{goto an
}
aK=int32(*_u8(a,uint32(d)+4))
aL=int32(*_u8(a,uint32(d)+3))
aM=int32(*_u8(a,uint32(d)+2))
if k==252{goto ao
}
bC=int32(*_u8(a,uint32(d)+5))
z=bC|(aL<<16|aM<<24|aK<<8)
A=d+6
g:ah=z+A
aN=int32(*_u8(a,uint32(ah)))
if uint32(aN)<32{goto ap
}
*_i32(a,uint32(b)+8)=ah
B=aN&1^3
goto e
ak: *_i32(a,uint32(b)+8)=aJ
B=2
goto e
al:z=int32(uint32(k)>>1)-16
A=d+2
goto g
am:bz=int32(*_u8(a,uint32(d)+2))
z=bz+k<<7-20736
A=d+3
goto g
an:bA=int32(*_u8(a,uint32(d)+3))
bB=int32(*_u8(a,uint32(d)+2))
z=bA|(k<<15+bB<<8)-7077888
A=d+4
goto g
ao:z=aL<<8|aM<<16|aK
A=d+5
goto g
ap: *_i32(a,uint32(b)+8)=ah
B=1
goto e
F:aR=1
*_i32(a,uint32(b)+8)=n+aR
aS=int32(*_u8(a,uint32(n)+1))
if uint32(aS)<32{aU=aR
goto G
}
B=aS&1^3
goto e
H:aX=0
if C!=0{R=aX
goto N
}
i=aX
j=1
goto a
I:Q=0
goto r
J:aY= *_i32(a,uint32(b)+8)
aZ=1
o=aY+aZ
bF=int32(*_u8(a,uint32(aY)))
p=int32(uint32(bF)>>(uint(aZ)%32))
if p<=80{goto aq
}
if uint32(p)<=107{goto ar
}
if uint32(p)<=125{goto as
}
a0=int32(*_u8(a,uint32(o)+2))
a1=int32(*_u8(a,uint32(o)+1))
a2=int32(*_u8(a,uint32(o)))
if p==126{goto at
}
bJ=int32(*_u8(a,uint32(o)+3))
D=bJ|(a1<<16|a2<<24|a0<<8)
h: *_i32(a,uint32(l6))=D
goto K
aq:D=p-16
goto h
ar:bG=int32(*_u8(a,uint32(o)))
D=bG|p<<8-20736
goto h
as:bH=int32(*_u8(a,uint32(o)+1))
bI=int32(*_u8(a,uint32(o)))
D=bH|(p<<16|bI<<8)-7077888
goto h
at:D=a1<<8|a2<<16|a0
goto h
L: *_i32(a,uint32(l4))=aW
goto M
O:i=R
j=1
goto a
P:i=R
j=1
goto a
R:E=S
goto l
S:E=254
goto l
T:a7= -1
goto U
V:r=0
goto f
d:r=F
goto f
o:bg=0
*_i32(a,uint32(b)+8)=bg
F=bg
goto d
W:if V!=aj{goto o
}
*_i32(a,uint32(b)+8)=U
al=1
*_i32(a,uint32(b)+12)=ak-al
if ak!=0{F=al
goto d
}
a8=int32(*_u8(a,uint32(U)))
if uint32(a8)<32{F=al
goto d
}
r=a8&1^3
goto f
X:w=V
W=T
X=U
au:Y=w&255
if uint32(Y)<=31{goto av
}
if w&1!=0{goto o
}
if uint32(Y)<162{x=X
goto p
}
if uint32(Y)<=215{x=W+2
goto p
}
if uint32(Y)<=251{x=W+3
goto p
}
bc=1
x=X+int32(uint32(w)>>(uint(bc)%32))&bc+3
p:bd=x+1
am=int32(*_u8(a,uint32(x)))
if 16<=uint32(am){w=am
W=x
X=bd
goto au
}
be=am
bf=bd
goto Y
av:bL=int32(*_u8(a,uint32(X)))
if aj!=bL{goto o
}
a9=W+2
*_i32(a,uint32(b)+8)=a9
*_i32(a,uint32(b)+12)=w-17
ba=1
if w&255!=16{F=ba
goto d
}
bb=int32(*_u8(a,uint32(a9)))
if uint32(bb)<32{F=ba
goto d
}
r=bb&1^3
goto f
Z:if h<l3{goto aw
}
an=h
ax:if r!=2{Z=an
goto aa
}
i=an
j=q
goto a
aw:if l6!=0{goto ay
}
az:if l4!=0{goto aA
}
aB:if l5!=0{goto aC
}
aD:an=h+1
goto ax
ay:bi= *_i32(a,uint32(b)+8)
bj=1
s=bi+bj
bO=int32(*_u8(a,uint32(bi)))
t=int32(uint32(bO)>>(uint(bj)%32))
if t<=80{goto aE
}
if uint32(t)<=107{goto aF
}
if uint32(t)<=125{goto aG
}
bk=int32(*_u8(a,uint32(s)+2))
bl=int32(*_u8(a,uint32(s)+1))
bm=int32(*_u8(a,uint32(s)))
if t==126{goto aH
}
bS=int32(*_u8(a,uint32(s)+3))
G=bS|(bl<<16|bm<<24|bk<<8)
i: *_i32(a,uint32(l6+h<<2))=G
goto az
aE:G=t-16
goto i
aF:bP=int32(*_u8(a,uint32(s)))
G=bP|t<<8-20736
goto i
aG:bQ=int32(*_u8(a,uint32(s)+1))
bR=int32(*_u8(a,uint32(s)))
G=bQ|(t<<16|bR<<8)-7077888
goto i
aH:G=bl<<8|bm<<16|bk
goto i
aA: *_i32(a,uint32(l4+h<<2))=bh
goto aB
aC: *_i32(a,uint32(l5+h<<2))=q
goto aD
ab: *_i32(a,uint32(l7))=j
goto ac
}
func Fn35461(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aw,b,ax,ay,j,o,az,q,r,aA,s,I,d,J,K,L int32
var f,N,aB,k,i,aC,O,P,aD,t,u,aE,v,Q,e,R int32
var S,T,g,U,l,w,x,aF,V,aG,W,X,y,Y,z,aH int32
var Z,aa,aI,ab,A,n,B,c,C,aJ,D,ac,aK,ad,ae,af int32
var aL,aM,aN,E,aO,aP,ag,ah,aQ,aR,aS,aT,ai,aj,ak,aU int32
var aV,p,aW,aX,aY,aZ,al,am,a0,a1,an,a2,a3,a4,a5,a6 int32
var ao,a7,ap,F,a8,aq,a9,ar,as,G,ba,at,au,bb,av,H int32
var bc,bd,be,bf,bg,bh,bi,h int32
_,_,_,_,_,_,_=aM,aX,a0,a5,bd,bf,bh
aw=m.G0
b=aw-80
m.G0=b
ax= *_i32(a,uint32(l3))
if 0<ax{h= -1
goto b
}
ay=0
*_u8(a,uint32(l2))=uint8(ay)
g:j= *_i32(a,uint32(l0)+12)
if j!=0{goto k
}
aB= *_i32(a,uint32(l0)+4)
k= *_i32(a,uint32(aB)+4)
i= *_i32(a,uint32(l0))
aC= *_i32(a,uint32(i)+8)
O=int32(*_i16(a,uint32(i)+4))
if O<0{goto l
}
P=O>>5
m:if P<=k{goto n
}
aD= *_i32(a,uint32(i)+8)
t=int32(*_i16(a,uint32(i)+4))
if t<0{goto o
}
u=t>>5
p:if uint32(u)<=uint32(k){g=65535
goto c
}
aE= *_i32(a,uint32(i)+16)
if t&2!=0{goto q
}
v=aE
r:Q=v+k<<1
e=int32(*_u16(a,uint32(Q)))
if e&63488!=55296{g=e
goto c
}
if e&1024==0{goto s
}
if k<=0{g=e
goto c
}
T=int32(*_u16(a,uint32(Q-2)))
if T&64512!=55296{g=e
goto c
}
g=e+T<<10-56613888
c:U=g
t:l=U
u:if uint32(l)<65536{goto v
}
w=2
w:x= *_i32(a,uint32(l0)+12)
if x==0{y=l
Y=w
goto h
}
aF= *_i32(a,uint32(l0)+16)
V=aF+w
*_i32(a,uint32(l0)+16)=V
aG= *_i32(a,uint32(x)+8)
W=int32(*_i16(a,uint32(x)+4))
if W<0{goto x
}
X=W>>5
y:if V!=X{c=l
goto e
}
*_i32(a,uint32(l0)+12)=0
n=l
i:if n!=36{c=n
goto e
}
if l1&1==0{c=n
goto e
}
B= *_i32(a,uint32(l0)+8)
if B!=0{goto z
}
c=36
e:if l1&4!=0{goto A
}
B:if c!=92{h=c
goto b
}
if l1&2==0{h=92
goto b
}
aK=2
*_u16(a,uint32(b)+20)=uint16(aK)
*_i32(a,uint32(b)+16)=26254004
ad=0
*_i32(a,uint32(b)+12)=ad
ae= *_i32(a,uint32(l0)+12)
if ae==ad{goto C
}
af=0
aL= *_i32(a,uint32(l0)+16)
aM=Fn35558(m,b+16,af,af,ae,aL,12)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
D:ao=Fn35531(m,b+16,b+12)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
ap= *_i32(a,uint32(b)+12)
F= *_i32(a,uint32(l0)+12)
if F!=0{goto E
}
G= *_i32(a,uint32(l0)+4)
ba= *_i32(a,uint32(G)+4)
at=ba+ap
*_i32(a,uint32(G)+4)=at
au= *_i32(a,uint32(l0))
bb= *_i32(a,uint32(au)+8)
av=int32(*_i16(a,uint32(au)+4))
if av<0{goto F
}
H=av>>5
G:if at<=H{goto f
}
*_i32(a,uint32(G)+4)=H
f:bc=1
*_u8(a,uint32(l2))=uint8(bc)
if ao<0{goto H
}
bf=Fn35521(m,b+16)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
h=ao
b:m.G0=b+80
return h
I:bh=Fn35521(m,b+16)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
h=36
goto b
C:an=0
a2= *_i32(a,uint32(l0))
a3= *_i32(a,uint32(l0)+4)
a4= *_i32(a,uint32(a3)+4)
a5=Fn35558(m,b+16,an,an,a2,a4,12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto D
z:E= *_i32(a,uint32(l0))
aO= *_i32(a,uint32(l0)+4)
aP= *_i32(a,uint32(E)+8)
ag=int32(*_i16(a,uint32(E)+4))
if ag<0{goto J
}
ah=ag>>5
K:aQ= *_i32(a,uint32(B))
aR= *_i32(a,uint32(aQ)+16)
m.T0[aR].(func(*base.Module,int32,int32,int32,int32,int32))(m,b+16,B,E,aO,ah)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(b)+24)
ai=int32(*_i16(a,uint32(b)+20))
if ai<0{goto L
}
aj=ai>>5
M:if aj==0{goto I
}
*_i32(a,uint32(l0)+16)=0
ak= *_i32(a,uint32(l0)+8)
aU= *_i32(a,uint32(ak))
aV= *_i32(a,uint32(aU)+8)
p=m.T0[aV].(func(*base.Module,int32,int32)int32)(m,ak,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
*_i32(a,uint32(l0)+12)=p
if p==0{goto N
}
aZ= *_i32(a,uint32(p)+8)
al=int32(*_i16(a,uint32(p)+4))
if al<0{goto O
}
am=al>>5
P:if am==0{goto Q
}
R:a0=Fn35521(m,b+16)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto g
h:z= *_i32(a,uint32(l0)+4)
aH= *_i32(a,uint32(z)+4)
Z=aH+Y
*_i32(a,uint32(z)+4)=Z
aa= *_i32(a,uint32(l0))
aI= *_i32(a,uint32(aa)+8)
ab=int32(*_i16(a,uint32(aa)+4))
if ab<0{goto S
}
A=ab>>5
T:if Z<=A{n=y
goto i
}
*_i32(a,uint32(z)+4)=A
n=y
goto i
k:o= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(j)+8)
q=int32(*_i16(a,uint32(j)+4))
if q<0{goto U
}
r=q>>5
V:if uint32(r)<=uint32(o){f=65535
goto d
}
aA= *_i32(a,uint32(j)+16)
if q&2!=0{goto W
}
s=aA
X:I=s+o<<1
d=int32(*_u16(a,uint32(I)))
if d&63488!=55296{f=d
goto d
}
if d&1024==0{goto Y
}
if o<=0{f=d
goto d
}
L=int32(*_u16(a,uint32(I-2)))
if L&64512!=55296{f=d
goto d
}
f=d+L<<10-56613888
d:N=f
Z:l=N
goto u
U:r=az
goto V
W:s=j+6
goto X
Y:J=o+1
if J==r{f=d
goto d
}
K=int32(*_u16(a,uint32(s+J<<1)))
if K&64512!=56320{f=d
goto d
}
N=d<<10+K-56613888
goto Z
l:P=aC
goto m
n:y= -1
Y=2
goto h
o:u=aD
goto p
q:v=i+6
goto r
s:R=k+1
if R==u{g=e
goto c
}
S=int32(*_u16(a,uint32(v+R<<1)))
if S&64512!=56320{g=e
goto c
}
U=e<<10+S-56613888
goto t
v:w=1
goto w
x:X=aG
goto y
S:A=aI
goto T
A:C=0
if c<C{D=C
goto j
}
if uint32(c)<=255{goto aa
}
if 27<uint32(c-8206){D=C
goto j
}
D=base.B2i32(uint32(c-8232)<4294967272)
j:ac=D
ab:if ac!=0{goto g
}
goto B
aa:aJ=int32(*_u8(a,uint32(c)+uint32(_consts[228])))
ac=int32(uint32(aJ)>>2)&1
goto ab
a:return 0
J:ah=aP
goto K
L:aj=aT
goto M
N: *_i32(a,uint32(l3))=65554
aX=Fn35521(m,b+16)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h= -1
goto b
O:am=aZ
goto P
Q: *_i32(a,uint32(l0)+12)=0
goto R
E:a8= *_i32(a,uint32(l0)+16)
aq=a8+ap
*_i32(a,uint32(l0)+16)=aq
a9= *_i32(a,uint32(F)+8)
ar=int32(*_i16(a,uint32(F)+4))
if ar<0{goto ac
}
as=ar>>5
ad:if aq!=as{goto f
}
*_i32(a,uint32(l0)+12)=0
goto f
ac:as=a9
goto ad
F:H=bb
goto G
H: *_i32(a,uint32(l3))=65540
bd=Fn35521(m,b+16)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
h= -1
goto b
}
func Fn35810(m*base.Module,l0 int32,l1 int64,l2 int64,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var C,aT,h,aU,p,k,ab,u,ac,v,ad,ae,af,i,l,ag int32
var w,ah,x,ai,aj,ak,j,y,e,b,al,D,J,n,o,am int32
var K,c,an,aV,ao,L,aW,ap,N,aX,aq,ar,as,aY,O,aZ int32
var at,a0,au,f,P,Q,z,a1,av,a2,a3,r,aw,E,s,t int32
var A,R,S,ax,ay,T,q,d,az,a4,aA,U,a5,aB,V,a6 int32
var aC,aD,aE,a7,W,a8,aF,a9,aG,g,X,Y,aH,aI,ba,Z int32
var aa,aJ,B,aK,aL,aM,aN,bb,F int32
var G,aO,aP,H,aQ,aR,I,aS int64
_=bb
C=0
aT=m.G0
h=aT-16
m.G0=h
aU= *_i32(a,uint32(l5))
if C<aU{F=C
goto g
}
if 0<=l4{goto l
}
m: *_i32(a,uint32(l5))=1
F=C
g:m.G0=h+16
return F
j:G=int64(*_i32(a,uint32(l0)+88))
if l1<G{goto n
}
aO=G
o:aP=0
if aP<=l1{goto p
}
H=aP
q:if l2<G{goto r
}
aQ=G
s:aR=0
if aR<=l2{goto t
}
I=aR
u:if I<H{goto v
}
p= *_i32(a,uint32(l0)+60)
k=base.I32_wrap_i64(H)
aS= *_i64(a,uint32(l0)+16)
if aS<=H{goto w
}
ab=int32(*_i8(a,uint32(k+p)))
if 0<=ab{goto x
}
if uint32((ab+62)&255)<51{goto y
}
if k==0{goto z
}
u=k-1
ac=int32(*_i8(a,uint32(p+u)))
if 0<=ac{i=u
goto c
}
if uint32((ac+62)&255)<51{i=u
goto c
}
if u==0{i=u
goto c
}
v=k-2
ad=int32(*_i8(a,uint32(p+v)))
if 0<=ad{i=v
goto c
}
if v!=0{goto A
}
ae=v
B:if uint32((ad+62)&255)<51{goto C
}
af=ae
D:i=af
c:l=base.I32_wrap_i64(I)
if aS<=I{goto E
}
ag=int32(*_i8(a,uint32(l+p)))
if 0<=ag{goto F
}
if uint32((ag+62)&255)<51{goto G
}
if l==0{goto H
}
w=l-1
ah=int32(*_i8(a,uint32(p+w)))
if 0<=ah{j=w
goto d
}
if uint32((ah+62)&255)<51{j=w
goto d
}
if w==0{j=w
goto d
}
x=l-2
ai=int32(*_i8(a,uint32(p+x)))
if 0<=ai{j=x
goto d
}
if x!=0{goto I
}
aj=x
J:if uint32((ai+62)&255)<51{goto K
}
ak=aj
L:j=ak
d:y=0
*_i32(a,uint32(h)+12)=y
e=i+p
b=j-i
if b<=y{goto M
}
al=0
if l3!=0{goto N
}
D=al
O:if uint32(D)<=uint32(l3){s=y
t=al
A=l3
goto e
}
J=y
n=l3
P: *_i32(a,uint32(h)+12)=J+1
o=int32(*_u8(a,uint32(J+e)))
am=base.I32_extend8_s(o)
if 0<=am{goto Q
}
K=h+12
c= *_i32(a,uint32(K))
if 244<o{f=c
goto a
}
if b==c{f=c
goto a
}
if 240<=o{goto R
}
if 224<=o{goto S
}
if o<194{f=c
goto a
}
a0=int32(*_u8(a,uint32(e+c)))
au=(a0^ -128)&255
if 63<uint32(au){f=c
goto a
}
*_i32(a,uint32(K))=c+1
z=o<<6+au-12288
T:if uint32(z)<=65535{goto U
}
a1=int32(uint32(z)>>10)-10304
*_u16(a,uint32(n))=uint16(a1)
av=n+2
if uint32(D)<=uint32(av){goto V
}
a3=z&1023|56320
*_u16(a,uint32(n)+2)=uint16(a3)
r=n+4
k:aw=0
E= *_i32(a,uint32(h)+12)
if b<=E{s=E
t=aw
A=r
goto e
}
if uint32(r)<uint32(D){J=E
n=r
goto P
}
s=E
t=aw
A=r
e:if s<b{goto W
}
aJ=t
X:B=aJ+(A-l3)>>1
if l5==0{goto f
}
if B<0{goto f
}
aK= *_i32(a,uint32(l5))
if 0<aK{goto f
}
if B<l4{goto Y
}
if l4==B{goto Z
}
aM=15
aa:aN=aM
ab: *_i32(a,uint32(l5))=aN
f:bb=Fn35809(m,l0,base.I64_extend_i32_s(j),1)
a=m.M
F=B
goto g
l:if l3!=0{goto j
}
if l4==0{goto j
}
goto m
n:aO=l1
goto o
p:H=aO
goto q
r:aQ=l2
goto s
t:I=aQ
goto u
v: *_i32(a,uint32(l5))=8
F=C
goto g
w:i=k
goto c
x:i=k
goto c
y:i=k
goto c
z:i=k
goto c
A:ae=k-3
goto B
C:af=v
goto D
E:j=l
goto d
F:j=l
goto d
G:j=l
goto d
H:j=l
goto d
I:aj=l-3
goto J
K:ak=x
goto L
M:s=y
t=0
A=l3
goto e
N:D=l3+l4<<1
goto O
Q: *_u16(a,uint32(n))=uint16(am)
r=n+2
goto k
h: *_i32(a,uint32(K))=Q
z=P
goto T
ac:P=65533
Q=f
goto h
a:goto ac
R:an=int32(*_u8(a,uint32(e+c)))
aV=int32(*_u8(a,uint32(int32(uint32(an)>>4))+uint32(_consts[229])))
ao=o&7
if int32(uint32(aV)>>(uint(ao)%32))&1==0{f=c
goto a
}
L=c+1
if b==L{goto ad
}
aW=int32(*_u8(a,uint32(e+L)))
ap=aW^128
if 63<uint32(ap){f=L
goto a
}
N=c+2
if b==N{f=b
goto a
}
aX=int32(*_u8(a,uint32(N+e)))
aq=(aX^ -128)&255
if 63<uint32(aq){f=N
goto a
}
P=ap<<6|aq|(an<<12&258048|ao<<18)
Q=c+3
goto h
ad:f=b
goto a
S:ar=o&15
as=int32(*_u8(a,uint32(e+c)))
aY=int32(*_u8(a,uint32(ar)+uint32(_consts[230])))
if int32(uint32(aY)>>(uint(int32(uint32(as)>>5))%32))&1==0{f=c
goto a
}
O=c+1
if O==b{f=b
goto a
}
aZ=int32(*_u8(a,uint32(O+e)))
at=(aZ^ -128)&255
if 63<uint32(at){f=O
goto a
}
P=as<<6&4032|ar<<12|at
Q=c+2
goto h
U: *_u16(a,uint32(n))=uint16(z)
r=n+2
goto k
V:a2= *_i32(a,uint32(h)+12)
s=a2
t=1
A=av
goto e
W:R=s
S=t
ae:ax=R+1
*_i32(a,uint32(h)+12)=ax
ay=int32(*_i8(a,uint32(R+e)))
if 0<=ay{goto af
}
T=h+12
q=ay&255
d= *_i32(a,uint32(T))
if 244<q{g=d
goto b
}
if b==d{g=d
goto b
}
if 240<=q{goto ag
}
if 224<=q{goto ah
}
if q<194{g=d
goto b
}
a9=int32(*_u8(a,uint32(e+d)))
aG=(a9^ -128)&255
if 63<uint32(aG){g=d
goto b
}
*_i32(a,uint32(T))=d+1
aH=q<<6+aG-12288
ai:if uint32(aH)<65536{goto aj
}
aI=2
ak:ba= *_i32(a,uint32(h)+12)
Z=aI+S
aa=ba
al:if aa<b{R=aa
S=Z
goto ae
}
aJ=Z
goto X
af:Z=S+1
aa=ax
goto al
i: *_i32(a,uint32(T))=Y
aH=X
goto ai
am:X=65533
Y=g
goto i
b:goto am
ag:az=int32(*_u8(a,uint32(e+d)))
a4=int32(*_u8(a,uint32(int32(uint32(az)>>4))+uint32(_consts[229])))
aA=q&7
if int32(uint32(a4)>>(uint(aA)%32))&1==0{g=d
goto b
}
U=d+1
if b==U{goto an
}
a5=int32(*_u8(a,uint32(e+U)))
aB=a5^128
if 63<uint32(aB){g=U
goto b
}
V=d+2
if b==V{g=b
goto b
}
a6=int32(*_u8(a,uint32(V+e)))
aC=(a6^ -128)&255
if 63<uint32(aC){g=V
goto b
}
X=aB<<6|aC|(az<<12&258048|aA<<18)
Y=d+3
goto i
an:g=b
goto b
ah:aD=q&15
aE=int32(*_u8(a,uint32(e+d)))
a7=int32(*_u8(a,uint32(aD)+uint32(_consts[230])))
if int32(uint32(a7)>>(uint(int32(uint32(aE)>>5))%32))&1==0{g=d
goto b
}
W=d+1
if W==b{g=b
goto b
}
a8=int32(*_u8(a,uint32(W+e)))
aF=(a8^ -128)&255
if 63<uint32(aF){g=W
goto b
}
X=aE<<6&4032|aD<<12|aF
Y=d+2
goto i
aj:aI=1
goto ak
Y:aL=0
*_u16(a,uint32(l3+B<<1))=uint16(aL)
if aK== -124{aN=aL
goto ab
}
goto f
Z:aM= -124
goto aa
}
func Fn36711(m*base.Module,l0 int32)int32{a:=m.M
var am,i,E,an,ao,q,o,F,G,ap,H,I,aq,J,r,ar int32
var K,L,s,j,k,N,O,P,as,Q,at,R,c,au,S,av int32
var T,d,aw,U,t,u,ax,ay,V,v,W,az,aA,w,aB,x int32
var aC,y,X,aD,Y,aE,Z,aF,aG,z,aH,A,aI,aJ,aa,aK int32
var g,h,aL,aM,ab,ac,B,l,n,ad,ae,af,aN,ag,aO,ah int32
var e,aP,ai,aQ,aj,f,aR,ak,C,D,aS,aT,p,aU,aV,aW int32
var al,aX,b int32
am=m.G0
i=am-16
m.G0=i
E= -1
an= *_i32(a,uint32(l0)+332)
if an==E{goto q
}
q= *_i32(a,uint32(l0)+808)
o= *_i32(a,uint32(l0)+800)
if o<q{goto r
}
*_i64(a,uint32(l0)+804)=0
J=0
s: *_i32(a,uint32(l0)+800)=0
r=J
t:ar= *_i32(a,uint32(l0)+796)
if 8191<ar-r{goto l
}
K=r- -8192
L=0
s= *_i32(a,uint32(l0)+796)
if uint32(K)<=uint32(s){t=L
goto f
}
j= *_i32(a,uint32(l0)+800)
k=K-j
N= *_i32(a,uint32(l0)+808)
if j<N{goto u
}
*_i64(a,uint32(l0)+804)=0
v: *_i32(a,uint32(l0)+800)=0
w:if uint32(k)<=uint32(s){t=L
goto f
}
R=s
x:c=R<<1
if 0<c{goto y
}
z:if uint32(c)<uint32(k){goto g
}
if c<=0{goto g
}
au= *_i32(a,uint32(l0)+792)
S=Fn38025(m,au,c)
a=m.M
if S==0{goto g
}
*_i32(a,uint32(l0)+796)=c
*_i32(a,uint32(l0)+792)=S
u=0
m:if u==0{goto l
}
ax= *_i32(a,uint32(l0)+796)
ay= *_i32(a,uint32(l0)+808)
if ax-ay<100{goto a
}
l:V=0
v=1
n:W= *_i32(a,uint32(l0)+808)
az= *_i32(a,uint32(l0)+792)
aA= *_i32(a,uint32(l0)+796)
w=Fn36728(m,l0,W+az,aA-W)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if w<0{goto A
}
if w!=0{goto B
}
X=1
if v&X==0{g=X
goto d
}
aD=int32(*_u8(a,uint32(l0)+867))
if aD!=0{goto C
}
Y=Fn36712(m,l0,1,0,0)
a=m.M
aE=m.ExcPending
if aE!=0{goto b
}
switch Y{case 0:b=Y
goto c
case 1:goto o
default:}
D:Fn36713(m,l0,9444252,0)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
e:Fn36594(m,l0,0)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
*_i32(a,uint32(l0)+256)=1
a:b= -1
c:m.G0=i+16
return b
q:Fn36713(m,l0,8761883,0)
a=m.M
ao=m.ExcPending
if ao==0{b=E
goto c
}
b:return 0
r:if o<=0{r=q
goto t
}
F=q-o
if F!=0{goto E
}
F:ap= *_i32(a,uint32(l0)+808)
H= *_i32(a,uint32(l0)+800)
I=ap-H
*_i32(a,uint32(l0)+808)=I
aq= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=aq-H
J=I
goto s
E:G= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,G,o+G,F)
goto F
f:u=t
goto m
u:if j<=0{goto w
}
O=N-j
if O!=0{goto G
}
H:as= *_i32(a,uint32(l0)+808)
Q= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+808)=as-Q
at= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=at-Q
goto v
G:P= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,P,j+P,O)
goto H
y:if uint32(c)<uint32(k){R=c
goto x
}
goto z
g:av= *_i32(a,uint32(l0)+796)
T=av
I:d=T- -8192
if 0<d{goto J
}
K:if uint32(d)<uint32(k){goto h
}
if d<=0{goto h
}
aw= *_i32(a,uint32(l0)+792)
U=Fn38025(m,aw,d)
a=m.M
if U==0{goto h
}
*_i32(a,uint32(l0)+796)=d
*_i32(a,uint32(l0)+792)=U
u=0
goto m
J:if uint32(d)<uint32(k){T=d
goto I
}
goto K
h:Fn36746(m,l0+884,9743031)
a=m.M
t= -1
goto f
L:if x!=65536{goto a
}
goto e
M:b=0
goto c
N:if A==65536{goto e
}
goto a
O:h=Fn36730(m,l0)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if 0<h{goto P
}
if h!=0{goto Q
}
al=g
R:b=al
goto c
d:goto O
S:aa=1
aK= *_i32(a,uint32(l0)+796)
if 8191<aK-y{V=aa
v=0
goto n
}
g=aa
goto d
T:if v&1==0{g=V
goto d
}
b=0
goto c
A:x= *(*int32)(unsafe.Add(a,_consts[82]))
if x==27{goto n
}
switch x-6{case 0:goto T
case 1,2,3,4,5,6,8,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,59,60,61,62,63,64,65,66:goto a
case 7,9,17,32,33,34,58,67:goto e
default:goto L
}
B:aC= *_i32(a,uint32(l0)+808)
y=aC+w
*_i32(a,uint32(l0)+808)=y
if 32769<=y{goto S
}
g=1
goto d
C:b=0
goto c
o:Z= *_i32(a,uint32(l0)+808)
aF= *_i32(a,uint32(l0)+792)
aG= *_i32(a,uint32(l0)+796)
z=Fn36728(m,l0,Z+aF,aG-Z)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if 0<=z{goto U
}
A= *(*int32)(unsafe.Add(a,_consts[82]))
if A==27{goto o
}
switch A-6{case 0:goto M
case 1,2,3,4,5,6,8,10,11,12,13,14,15,16,18,19,20,21,22,23,24,25,26,27,28,29,30,31,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,59,60,61,62,63,64,65,66:goto a
case 7,9,17,32,33,34,58,67:goto e
default:goto N
}
U:if z==0{goto D
}
aI= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(l0)+808)=aI+z
g=1
goto d
P:aM= *_i32(a,uint32(l0)+808)
ab=aM+h
ac=0
B= *_i32(a,uint32(l0)+796)
if uint32(ab)<=uint32(B){C=ac
goto i
}
l= *_i32(a,uint32(l0)+800)
n=ab-l
ad= *_i32(a,uint32(l0)+808)
if l<ad{goto V
}
*_i64(a,uint32(l0)+804)=0
W: *_i32(a,uint32(l0)+800)=0
X:if uint32(n)<=uint32(B){C=ac
goto i
}
ah=B
Y:e=ah<<1
if 0<e{goto Z
}
aa:if uint32(e)<uint32(n){goto j
}
if e<=0{goto j
}
aP= *_i32(a,uint32(l0)+792)
ai=Fn38025(m,aP,e)
a=m.M
if ai==0{goto j
}
*_i32(a,uint32(l0)+796)=e
*_i32(a,uint32(l0)+792)=ai
D=0
p:if D!=0{goto a
}
aS= *_i32(a,uint32(l0)+792)
aT= *_i32(a,uint32(l0)+808)
p=Fn36728(m,l0,aS+aT,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if p<0{goto a
}
aV= *_i32(a,uint32(l0)+808)
*_i32(a,uint32(l0)+808)=aV+p
if h==p{b=g
goto c
}
*_i32(a,uint32(i)+4)=h
*_i32(a,uint32(i))=p
Fn36713(m,l0,8670018,i)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
goto a
i:D=C
goto p
V:if l<=0{goto X
}
ae=ad-l
if ae!=0{goto ab
}
ac:aN= *_i32(a,uint32(l0)+808)
ag= *_i32(a,uint32(l0)+800)
*_i32(a,uint32(l0)+808)=aN-ag
aO= *_i32(a,uint32(l0)+804)
*_i32(a,uint32(l0)+804)=aO-ag
goto W
ab:af= *_i32(a,uint32(l0)+792)
base.MemoryCopy(m,af,l+af,ae)
goto ac
Z:if uint32(e)<uint32(n){ah=e
goto Y
}
goto aa
j:aQ= *_i32(a,uint32(l0)+796)
aj=aQ
ad:f=aj- -8192
if 0<f{goto ae
}
af:if uint32(f)<uint32(n){goto k
}
if f<=0{goto k
}
aR= *_i32(a,uint32(l0)+792)
ak=Fn38025(m,aR,f)
a=m.M
if ak==0{goto k
}
*_i32(a,uint32(l0)+796)=f
*_i32(a,uint32(l0)+792)=ak
D=0
goto p
ae:if uint32(f)<uint32(n){aj=f
goto ad
}
goto af
k:Fn36746(m,l0+884,9743031)
a=m.M
C= -1
goto i
Q:al= -1
goto R
}
func Fn37057(m*base.Module,l0 int32){a:=m.M
var au,av,aw,ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ int32
var w,x,y,z,f,g,h,i,N,O,P,Q,R,S,T,U int32
var V,b,j,c,A,d,W,k,B,X,e,C,l,n,o,D int32
var p,E,Y,F,Z,G,q,r,H,aa,ab,I,s,t,J,ac int32
var K,u,v,L,ad,ae,aK,af,aL,ag,aM,ah,aN,ai,aO,aj int32
var aP,ak,aQ,al,aR,am,aS,an,aT,ao,aU,ap,aV,aq,aW,ar int32
var aX,as,aY,at,aZ int32
au= *_i32(a,uint32(l0+60))
av= *_i32(a,uint32(l0+56))
aw= *_i32(a,uint32(l0+52))
ax= *_i32(a,uint32(l0+48))
ay= *_i32(a,uint32(l0+44))
az= *_i32(a,uint32(l0+40))
aA= *_i32(a,uint32(l0+36))
aB= *_i32(a,uint32(l0+32))
aC= *_i32(a,uint32(l0+28))
aD= *_i32(a,uint32(l0+24))
aE= *_i32(a,uint32(l0+20))
aF= *_i32(a,uint32(l0+16))
aG= *_i32(a,uint32(l0+12))
aH= *_i32(a,uint32(l0+8))
aI= *_i32(a,uint32(l0+4))
aJ= *_i32(a,uint32(l0))
w=aD
x=aI
y=ax
z=ay
f=az
g=aE
h=aJ
i=au
N=aC
O=aF
P=aG
Q=aH
R=aB
S=aw
T=av
U=aA
V= -2
for{b=7
j=base.I32_rotl(y+h,b)^O
c=9
A=base.I32_rotl(j+h,c)^R
d=13
W=base.I32_rotl(A+j,d)^y
k=base.I32_rotl(z+i,b)^P
B=base.I32_rotl(k+i,c)^N
X=base.I32_rotl(B+k,d)^z
e=18
C=base.I32_rotl(X+B,e)^i
l=base.I32_rotl(w+f,b)^T
n=W^base.I32_rotl(C+l,b)
o=base.I32_rotl(x+g,b)^U
D=base.I32_rotl(o+g,c)^S
p=base.I32_rotl(n+C,c)^D
E=base.I32_rotl(p+n,d)^l
Y=base.I32_rotl(E+p,e)^C
F=base.I32_rotl(l+f,c)^Q
Z=base.I32_rotl(l+F,d)^w
G=base.I32_rotl(Z+F,e)^f
q=X^base.I32_rotl(G+o,b)
r=base.I32_rotl(q+G,c)^A
H=base.I32_rotl(r+q,d)^o
aa=base.I32_rotl(H+r,e)^G
ab=base.I32_rotl(o+D,d)^x
I=base.I32_rotl(D+ab,e)^g
s=Z^base.I32_rotl(I+j,b)
t=B^base.I32_rotl(s+I,c)
J=base.I32_rotl(t+s,d)^j
ac=base.I32_rotl(J+t,e)^I
K=base.I32_rotl(A+W,e)^h
u=base.I32_rotl(k+K,b)^ab
v=base.I32_rotl(u+K,c)^F
L=base.I32_rotl(v+u,d)^k
ad=base.I32_rotl(L+v,e)^K
ae=V+2
if uint32(ae)<6{w=s
x=u
y=n
z=q
f=aa
g=ac
h=ad
i=Y
N=t
O=J
P=L
Q=v
R=r
S=p
T=E
U=H
V=ae
continue
}
break
break
}
aK= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=aK+ad
af=l0+4
aL= *_i32(a,uint32(af))
*_i32(a,uint32(af))=aL+u
ag=l0+8
aM= *_i32(a,uint32(ag))
*_i32(a,uint32(ag))=aM+v
ah=l0+12
aN= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=aN+L
ai=l0+16
aO= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=aO+J
aj=l0+20
aP= *_i32(a,uint32(aj))
*_i32(a,uint32(aj))=aP+ac
ak=l0+24
aQ= *_i32(a,uint32(ak))
*_i32(a,uint32(ak))=aQ+s
al=l0+28
aR= *_i32(a,uint32(al))
*_i32(a,uint32(al))=aR+t
am=l0+32
aS= *_i32(a,uint32(am))
*_i32(a,uint32(am))=aS+r
an=l0+36
aT= *_i32(a,uint32(an))
*_i32(a,uint32(an))=aT+H
ao=l0+40
aU= *_i32(a,uint32(ao))
*_i32(a,uint32(ao))=aU+aa
ap=l0+44
aV= *_i32(a,uint32(ap))
*_i32(a,uint32(ap))=aV+q
aq=l0+48
aW= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=aW+n
ar=l0+52
aX= *_i32(a,uint32(ar))
*_i32(a,uint32(ar))=aX+p
as=l0+56
aY= *_i32(a,uint32(as))
*_i32(a,uint32(as))=aY+E
at=l0+60
aZ= *_i32(a,uint32(at))
*_i32(a,uint32(at))=aZ+Y
return
}
func Fn37225(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var ao,ap,aq,b,H,I,ar,J,e,as,K,at,g,h,au,L int32
var N,r,O,av,i,P,aw,ax,ay,az,aA,aB,aC,aD,aE,j int32
var s,aF,aG,aH,aI,Q,aJ,aK,k,aL,R,aM,d,aN,S,aO int32
var aP,t,aQ,T,U,l,aR,aS,aT,aU,aV,u,aW,aX,c,V int32
var v,w,W,aY,X,n,Y,aZ,Z,x,y,aa,a0,ab,o,z int32
var ac,A,B,ad,a1,ae,p,a2,af,a3,ag,a4,a5,f,C,ah int32
var D,E,ai,a6,aj,q,ak,a7,a8,a9,ba,bb,bc,bd,be,F int32
var bf,bg,al,bh,bi,bj,am,bk,G,bl,bm,bn,bo,an,bp,bq int32
_=bh
ao=m.G0
ap=m.G4
if ao-ap<65536{goto n
}
aq=m.G0
b=aq-48
m.G0=b
H=0
*_i32(a,uint32(b)+44)=H
I= *_i32(a,uint32(l0)+84)
if I==H{goto c
}
ar= *_i32(a,uint32(l3)+72)
if ar==0{goto c
}
J= *_i32(a,uint32(l3)+68)
if J==0{goto o
}
aC= *_i32(a,uint32(l0)+204)
aD=Fn37104(m,aC,J,b+44)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
j=aD
p:s= *_i32(a,uint32(l0)+80)
aF= *_i32(a,uint32(s)+80)
aG= *_i32(a,uint32(l0)+204)
if aF==aG{goto q
}
Q=0
aJ=Fn15378(m,s,Q,j,Q)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
k=aJ
r:if k==0{goto s
}
R= *_i32(a,uint32(l0)+84)
if R==0{goto t
}
d=Fn15399(m,R,k)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if d!=0{goto u
}
v:S=0
Fn37099(m,l0,S,l2,9768002,S)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
c:m.G0=b+48
return
n:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(l0)+84)=I
goto c
o:e=Fn37138(m,l0,l2,8939413,8772801)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if e==0{goto w
}
if e==0{goto x
}
g=1
h=Fn15204(m,e,-1,g)
a=m.M
if h==0{i=g
goto e
}
if e==h{i=g
goto e
}
au=int32(*_u8(a,uint32(h)))
if au==58{goto y
}
O=h
z:av=int32(*_u8(a,uint32(O)))
i=base.B2i32(av&255!=0)
e:P=i
A:if P!=0{goto B
}
C:ax= *_i32(a,uint32(l0)+204)
ay=Fn37104(m,ax,e,b+44)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aA].(func(*base.Module,int32))(m,e)
a=m.M
aB=m.ExcPending
if aB==0{j=ay
goto p
}
a:return
w:K=0
Fn37099(m,l0,K,l2,9808405,K)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
x:P= -1
goto A
y:L=1
N=h+L
r=Fn15204(m,N,-1,L)
a=m.M
if r==0{i=g
goto e
}
if N==r{i=g
goto e
}
O=r
goto z
B: *_i32(a,uint32(b)+32)=e
Fn37099(m,l0,0,l2,9811569,b+32)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto C
q:aH=Fn15379(m,s,0,j)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
k=aH
goto r
s: *_i32(a,uint32(b))=j
Fn37099(m,l0,0,l2,9767525,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto c
u:aP= *_i32(a,uint32(l3)+80)
if aP!=0{goto D
}
a2= *_i32(a,uint32(b)+44)
af=Fn15433(m,l2,a2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if af==0{goto E
}
a5= *_i32(a,uint32(af)+8)
f=a5
g:if f==0{goto h
}
C= *_i32(a,uint32(b)+44)
ah=8565601
if C==ah{goto F
}
if C==0{goto G
}
D=C
E=ah
H:ai=int32(*_u8(a,uint32(D)))
a6=int32(*_u8(a,uint32(E)))
if ai!=a6{goto I
}
aj=1
if ai!=0{D=D+aj
E=E+aj
goto H
}
q=1
i:if q!=0{goto J
}
bc= *_i32(a,uint32(b)+44)
bd=Fn37183(m,l0,l2,f,bc,d)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
*_i32(a,uint32(d)+36)=bd
b: *_i32(a,uint32(l0)+84)=d
bj= *_i32(a,uint32(l3)+60)
if bj==0{goto f
}
am= *_i32(a,uint32(l3)+56)
if am!=0{goto K
}
G=Fn37138(m,l0,l2,8542144,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
if G==0{goto f
}
Fn37191(m,l0,l1,l2,G)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[bn].(func(*base.Module,int32))(m,G)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
f:an= *_i32(a,uint32(l2)+12)
if an==0{goto d
}
bp= *_i32(a,uint32(l0)+72)
Fn37243(m,l0,bp,an,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
goto d
t:Fn15359(m,k)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto v
h:F= *_i32(a,uint32(d)+20)
if F==0{goto b
}
bf= *_i32(a,uint32(F)+4)
if bf!=1{goto b
}
bg= *_i32(a,uint32(F)+36)
if bg==0{goto b
}
al=0
bh=Fn37183(m,l0,l2,al,al,d)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto b
D:t= *_i32(a,uint32(l3)+76)
if t!=0{goto L
}
U=0
l=Fn37138(m,l0,l2,8994363,8772801)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if l==0{u=U
goto m
}
aS=int32(*_u8(a,uint32(l)))
if aS==0{u=U
goto m
}
aT= *_i32(a,uint32(l0)+204)
aU=Fn15102(m,aT,l,-1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
u=aU
m:aW= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[aW].(func(*base.Module,int32))(m,l)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
c=u
M:V=9437078
if c==V{goto N
}
if c==0{goto O
}
v=c
w=V
P:W=int32(*_u8(a,uint32(v)))
aY=int32(*_u8(a,uint32(w)))
if W!=aY{goto Q
}
X=1
if W!=0{v=v+X
w=w+X
goto P
}
n=1
j:if n!=0{goto R
}
Z=8994066
if c==Z{goto S
}
if c==0{goto T
}
x=c
y=Z
U:aa=int32(*_u8(a,uint32(x)))
a0=int32(*_u8(a,uint32(y)))
if aa!=a0{goto V
}
ab=1
if aa!=0{x=x+ab
y=y+ab
goto U
}
o=1
k:if o!=0{goto W
}
z= *_i32(a,uint32(b)+44)
ac=8792038
if z==ac{goto X
}
if z==0{goto Y
}
A=z
B=ac
Z:ad=int32(*_u8(a,uint32(A)))
a1=int32(*_u8(a,uint32(B)))
if ad!=a1{goto aa
}
ae=1
if ad!=0{A=A+ae
B=B+ae
goto Z
}
p=1
l:if p==0{f=c
goto g
}
*_i32(a,uint32(b)+44)=0
f=c
goto g
L:aQ=int32(*_u8(a,uint32(t)))
if aQ!=0{goto ab
}
T=0
ac:c=T
goto M
ab:T=t
goto ac
N:n=1
goto j
O:n=0
goto j
Q:n=0
goto j
R:Y=0
Fn37099(m,l0,Y,l2,9807483,Y)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto d
S:o=1
goto k
T:o=0
goto k
V:o=0
goto k
W: *_i32(a,uint32(b)+44)=8792038
f=c
goto g
X:p=1
goto l
Y:p=0
goto l
aa:p=0
goto l
E:ag= *_i32(a,uint32(b)+44)
if ag==0{goto h
}
*_i32(a,uint32(b)+20)=j
*_i32(a,uint32(b)+16)=ag
Fn37099(m,l0,0,l2,9808764,b+16)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto h
F:q=1
goto i
G:q=0
goto i
I:q=0
goto i
J:ak=Fn15578(m,9419242)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn37183(m,l0,l2,f,ak,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
*_i32(a,uint32(d)+36)=a8
ba= *(*int32)(unsafe.Add(a,_consts[117]))
m.T0[ba].(func(*base.Module,int32))(m,ak)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
goto b
K:Fn37191(m,l0,l1,l2,am)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
goto f
goto f
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
