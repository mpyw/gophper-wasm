//go:build !arm64 && !amd64

package p177
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p176"
"unsafe"
)
func Fn288(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,C,D,j,e,aC,E,aD,t,u,F,G,H,k,I,l int32
var J,aE,K,L,N,O,aF,aG,P,aH,aI,aJ,aK,aL,Q,h int32
var R,S,T,n,f,aM,U,aN,v,w,V,W,X,o,Y,p int32
var Z,aO,aa,ab,ac,aP,ad,aQ,aR,ae,aS,aT,aU,af,i,ag int32
var ah,ai,q,g,aV,aj,aW,x,y,ak,al,am,r,an,s,ao int32
var aX,ap,aq,ar,aY,as,aZ,a0,at,a1,a2,a3,au,z,c,a4 int32
var A,a5,a6,a7,av,a8,a9,ba,bb,B,bc,aw,ax,ay,az,aA int32
var b int32
var aB int64
d=Fn13251(m,l1,8471742,5)
a=m.M
if d==0{goto j
}
C=int32(*_u8(a,uint32(d)+8))
if C==8{goto k
}
Q=C
l:if Q&255==1{goto f
}
return 0
j:return 0
a:return b
f:h=Fn13251(m,l1,9007401,3)
a=m.M
if h==0{goto m
}
R=int32(*_u8(a,uint32(h)+8))
if R==8{goto n
}
af=R
o:if af&255==1{goto g
}
return 0
k:D= *_i32(a,uint32(d))
j= *_i32(a,uint32(D)+16)
e= *(*int32)(unsafe.Add(a,_consts[0]))
if j!=e{goto p
}
K=D
q:L=K-8
N= *_i32(a,uint32(L))
if N==0{b=0
goto a
}
O= *_i32(a,uint32(l0))
if O!=0{goto r
}
P=N
s:aH=Fn371(m,P)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(l0))=aH
aJ= *_i32(a,uint32(d))
aK= *_i32(a,uint32(aJ)+16)
*_i32(a,uint32(l0)+4)=aK
goto f
t:aL=int32(*_u8(a,uint32(d)+8))
Q=aL
goto l
p:aC=int32(*_u8(a,uint32(e)+16))
if aC&1!=0{goto u
}
H=j
v:k= *_i32(a,uint32(H)+8)
I=base.B2i32(k==e)
if k==e{l=I
goto c
}
if k!=0{H=k
goto v
}
l=I
c:J=l
w:if J==0{goto t
}
aE= *_i32(a,uint32(d))
K=aE
goto q
u:E= *_i32(a,uint32(j)+312)
if E==0{goto x
}
aD= *_i32(a,uint32(j)+328)
t=aD
u=E-1
y:F= *_i32(a,uint32(t))
G=base.B2i32(F==e)
if F==e{l=G
goto c
}
if u!=0{t=t+4
u=u-1
goto y
}
l=G
goto c
x:J=0
goto w
r:Fn369(m,O)
a=m.M
aF=m.ExcPending
if aF==0{aG= *_i32(a,uint32(L))
P=aG
goto s
}
b:return 0
m:return 0
g:i=Fn13251(m,l1,8485641,7)
a=m.M
if i==0{goto z
}
ag=int32(*_u8(a,uint32(i)+8))
if ag==8{goto A
}
au=ag
B:if au&255==1{goto h
}
return 0
n:S=0
T= *_i32(a,uint32(h))
n= *_i32(a,uint32(T)+16)
f= *(*int32)(unsafe.Add(a,_consts[0]))
if n!=f{goto C
}
aa=T
D:ab=aa-8
ac= *_i32(a,uint32(ab))
if ac==0{b=S
goto a
}
aP= *_i32(a,uint32(l0)+4)
if aP==0{b=S
goto a
}
ad= *_i32(a,uint32(l0)+12)
if ad!=0{goto E
}
ae=ac
F:aS=Fn371(m,ae)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
*_i32(a,uint32(l0)+12)=aS
goto g
G:aU=int32(*_u8(a,uint32(h)+8))
af=aU
goto o
C:aM=int32(*_u8(a,uint32(f)+16))
if aM&1!=0{goto H
}
X=n
I:o= *_i32(a,uint32(X)+8)
Y=base.B2i32(o==f)
if o==f{p=Y
goto d
}
if o!=0{X=o
goto I
}
p=Y
d:Z=p
J:if Z==0{goto G
}
aO= *_i32(a,uint32(h))
aa=aO
goto D
H:U= *_i32(a,uint32(n)+312)
if U==0{goto K
}
aN= *_i32(a,uint32(n)+328)
v=aN
w=U-1
L:V= *_i32(a,uint32(v))
W=base.B2i32(V==f)
if V==f{p=W
goto d
}
if w!=0{v=v+4
w=w-1
goto L
}
p=W
goto d
K:Z=0
goto J
E:Fn369(m,ad)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
aR= *_i32(a,uint32(ab))
ae=aR
goto F
z:return 0
h:z=Fn13251(m,l1,8800706,8)
a=m.M
if z==0{goto M
}
c=0
a4=int32(*_u8(a,uint32(z)+8))
if a4!=8{b=c
goto a
}
A= *_i32(a,uint32(z))
a5= *_i32(a,uint32(A)+16)
a6= *(*int32)(unsafe.Add(a,_consts[1]))
if a5!=a6{b=c
goto a
}
a7=int32(*_u8(a,uint32(A-8)))
if a7!=1{b=c
goto a
}
av= *_i32(a,uint32(l0)+16)
if av!=0{goto N
}
i:a9= *_i32(a,uint32(A-16))
ba=Fn374(m,a9)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
*_i32(a,uint32(l0)+16)=ba
B=Fn13251(m,l1,8597753,11)
a=m.M
if B==0{b=c
goto a
}
bc=int32(*_u8(a,uint32(B)+8))
if bc!=4{b=c
goto a
}
aB= *_i64(a,uint32(B))
if 2147483647<uint64(aB){b=c
goto a
}
*_u32(a,uint32(l0)+20)=uint32(aB)
aw=Fn13251(m,l1,8896852,18)
a=m.M
if aw==0{b=c
goto a
}
ax=int32(*_u8(a,uint32(aw)+8))
if ax&254!=2{b=c
goto a
}
*_u8(a,uint32(l0)+25)=uint8(base.B2i32(ax==3))
ay=Fn13251(m,l1,8896908,16)
a=m.M
if ay==0{b=c
goto a
}
az=int32(*_u8(a,uint32(ay)+8))
if az&254!=2{b=c
goto a
}
aA=1
*_u8(a,uint32(l0)+24)=uint8(aA)
*_u8(a,uint32(l0)+26)=uint8(base.B2i32(az==3))
b=aA
goto a
A:ah=0
ai= *_i32(a,uint32(i))
q= *_i32(a,uint32(ai)+16)
g= *(*int32)(unsafe.Add(a,_consts[0]))
if q!=g{goto O
}
ap=ai
P:aq=ap-8
ar= *_i32(a,uint32(aq))
if ar==0{b=ah
goto a
}
aY= *_i32(a,uint32(l0)+4)
if aY==0{b=ah
goto a
}
as= *_i32(a,uint32(l0)+8)
if as!=0{goto Q
}
at=ar
R:a1=Fn371(m,at)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
*_i32(a,uint32(l0)+8)=a1
goto h
S:a3=int32(*_u8(a,uint32(i)+8))
au=a3
goto B
O:aV=int32(*_u8(a,uint32(g)+16))
if aV&1!=0{goto T
}
am=q
U:r= *_i32(a,uint32(am)+8)
an=base.B2i32(r==g)
if r==g{s=an
goto e
}
if r!=0{am=r
goto U
}
s=an
e:ao=s
V:if ao==0{goto S
}
aX= *_i32(a,uint32(i))
ap=aX
goto P
T:aj= *_i32(a,uint32(q)+312)
if aj==0{goto W
}
aW= *_i32(a,uint32(q)+328)
x=aW
y=aj-1
X:ak= *_i32(a,uint32(x))
al=base.B2i32(ak==g)
if ak==g{s=al
goto e
}
if y!=0{x=x+4
y=y-1
goto X
}
s=al
goto e
W:ao=0
goto V
Q:Fn369(m,as)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
a0= *_i32(a,uint32(aq))
at=a0
goto R
M:return 0
N:Fn373(m,av)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
goto i
goto i
}
func Fn1114(m*base.Module,l0 int64,l1 int64,l2 int64)int64{a:=m.M
var P,ag,ah,Q,ai,aj,bQ,ak,al,am,an,ao,ap,aq,ar,as int64
var bR,at,bS,bT,y,h,R,au,d,av,S,aw,ax,ay,T,az int64
var aA,bU,aB,aC,aD,aE,aF,aG,aH,aI,aJ,bV,aK,bW,bX,z int64
var i,U,aL,e,aM,V,bY,aN,aO,aP,bZ,r,W,X,aQ,j int64
var aR,Y,aS,aT,Z,aU,aV,b0,aW,aX,aY,aZ,a0,a1,a2,a3 int64
var a4,b1,a5,b2,b3,A,k,aa,a6,f,a7,ab,B,ac,a8,a9 int64
var ad,ba,bb,b4,bc,bd,be,bf,bg,bh,bi,bj,bk,b5,bl,b6 int64
var b7,C,l,ae,bm,g,bn,af,bo,b8,b9,ca,cb,cc,cd,ce int64
var c,D int64
var cf,b,s,bp,E,bq,br,bs,F,cg,t,bt,n,bu,G,bv int32
var bw,bx,H,ch,u,by,o,bz,I,ci,J,bA,v,bB,bC,bD int32
var bE,K,bF,bG,bH,L,cj,w,bI,p,bJ,ck,bK,bL,N,bM int32
var bN,bO,O,cl,x,bP,q int32
P=0
cf=m.G0
b=cf-32
m.G0=b
if uint64(l0-2147483646)<18446744071562067971{D=P
goto f
}
if uint64(l2-31)<18446744073709551586{D=P
goto f
}
s=base.I32_wrap_i64(l0)
ag=l1-1
if uint64(ag)<=5{goto r
}
bK=1
bL=b+28
N=b+8
a9=0
bM=s+bK-bK
bN=19
bO=base.I32_div_u_s(bM,bN)
*_i32(a,uint32(bL))=bO
O=bM-bO*bN
*_i32(a,uint32(b+24))=O
ad=int64(*_i32(a,uint32(bL)))
ba=ad*45971+31524
bb=int64(uint64(ba)>>16)
b4=base.I64_div_u_s(bb^9223372036854775800,int64(2744))
if uint64(ad)<=uint64(b4){goto s
}
bi=a9
bj=a9
t: *_i64(a,uint32(N))=bj
cl= *_i32(a,uint32(O<<2)+uint32(_consts[2]))
bk=bi+base.I64_extend_i32_s(cl*765433)
*_i64(a,uint32(b))=bk
b5= *_i64(a,uint32(N))
bl=25920
b6=base.I64_div_s(bk,bl)
*_i64(a,uint32(N))=b5+b6
b7= *_i64(a,uint32(b))
C=base.I64_rem_s(b7,bl)
*_i64(a,uint32(b))=C
l= *_i64(a,uint32(N))
ae=base.I64_rem_s(l,int64(7))
x=base.I32_wrap_i64(ae)
if C<=19439{goto u
}
bm=l+1
bP=x+1
if bP==7{bn=bm
goto v
}
q=bP
g=bm
b:if 5<uint32(q){af=g
goto h
}
if int32(1)<<(uint(q)%32)&41==0{af=g
goto h
}
bn=g
v:af=bn+1
h: *_u32(a,uint32(b+20))=uint32(af)
bo=l1-7
if 6<uint64(bo){D=P
goto f
}
switch base.I32_wrap_i64(bo)-1{case 0:goto w
case 1:goto x
case 2:goto y
case 3:goto z
case 4:goto A
case 5:goto B
default:}
b8=int64(*_i32(a,uint32(b)+20))
c=l2+b8-207
a:D=c+347997
f:m.G0=b+32
return D
r:switch base.I32_wrap_i64(ag)-2{case 0:goto C
case 1,2,3:goto D
default:}
bp=b+28
E=b+8
ah=0
bq=s-1
br=19
bs=base.I32_div_u_s(bq,br)
*_i32(a,uint32(bp))=bs
F=bq-bs*br
*_i32(a,uint32(b+24))=F
Q=int64(*_i32(a,uint32(bp)))
ai=Q*45971+31524
aj=int64(uint64(ai)>>16)
bQ=base.I64_div_u_s(aj^9223372036854775800,int64(2744))
if uint64(Q)<=uint64(bQ){goto E
}
aq=ah
ar=ah
F: *_i64(a,uint32(E))=ar
cg= *_i32(a,uint32(F<<2)+uint32(_consts[2]))
as=aq+base.I64_extend_i32_s(cg*765433)
*_i64(a,uint32(b))=as
bR= *_i64(a,uint32(E))
at=25920
bS=base.I64_div_s(as,at)
*_i64(a,uint32(E))=bR+bS
bT= *_i64(a,uint32(b))
y=base.I64_rem_s(bT,at)
*_i64(a,uint32(b))=y
h= *_i64(a,uint32(E))
R=base.I64_rem_s(h,int64(7))
t=base.I32_wrap_i64(R)
if y<=19439{goto G
}
au=h+1
bt=t+1
if bt==7{av=au
goto H
}
n=bt
d=au
c:if 5<uint32(n){S=d
goto i
}
if int32(1)<<(uint(n)%32)&41==0{S=d
goto i
}
av=d
H:S=av+1
i: *_u32(a,uint32(b+20))=uint32(S)
aw=int64(*_i32(a,uint32(b)+20))
ax=1
if l1==ax{c=aw+l2-ax
goto a
}
c=aw+l2+29
goto a
D:bD=1
bE=b+28
K=b+8
aT=0
bF=s+bD-bD
bG=19
bH=base.I32_div_u_s(bF,bG)
*_i32(a,uint32(bE))=bH
L=bF-bH*bG
*_i32(a,uint32(b+24))=L
Z=int64(*_i32(a,uint32(bE)))
aU=Z*45971+31524
aV=int64(uint64(aU)>>16)
b0=base.I64_div_u_s(aV^9223372036854775800,int64(2744))
if uint64(Z)<=uint64(b0){goto I
}
a2=aT
a3=aT
J: *_i64(a,uint32(K))=a3
cj= *_i32(a,uint32(L<<2)+uint32(_consts[2]))
a4=a2+base.I64_extend_i32_s(cj*765433)
*_i64(a,uint32(b))=a4
b1= *_i64(a,uint32(K))
a5=25920
b2=base.I64_div_s(a4,a5)
*_i64(a,uint32(K))=b1+b2
b3= *_i64(a,uint32(b))
A=base.I64_rem_s(b3,a5)
*_i64(a,uint32(b))=A
k= *_i64(a,uint32(K))
aa=base.I64_rem_s(k,int64(7))
w=base.I32_wrap_i64(aa)
if A<=19439{goto K
}
a6=k+1
bI=w+1
if bI==7{a7=a6
goto L
}
p=bI
f=a6
d:if 5<uint32(p){ab=f
goto j
}
if int32(1)<<(uint(p)%32)&41==0{ab=f
goto j
}
a7=f
L:ab=a7+1
j: *_u32(a,uint32(b+20))=uint32(ab)
bJ=1
ck=base.I32_rem_u_s(s-bJ,int32(19))
if bJ<<(uint(ck)%32)&187227!=0{goto M
}
B= -59
N:ac=int64(*_i32(a,uint32(b)+20))
a8=l1-4
if uint64(a8)<=1{goto O
}
c=B+l2+ac-178
goto a
C:bu=b+28
G=b+8
ay=0
bv=s-1
bw=19
bx=base.I32_div_u_s(bv,bw)
*_i32(a,uint32(bu))=bx
H=bv-bx*bw
*_i32(a,uint32(b+24))=H
T=int64(*_i32(a,uint32(bu)))
az=T*45971+31524
aA=int64(uint64(az)>>16)
bU=base.I64_div_u_s(aA^9223372036854775800,int64(2744))
if uint64(T)<=uint64(bU){goto P
}
aH=ay
aI=ay
Q: *_i64(a,uint32(G))=aI
ch= *_i32(a,uint32(H<<2)+uint32(_consts[2]))
aJ=aH+base.I64_extend_i32_s(ch*765433)
*_i64(a,uint32(b))=aJ
bV= *_i64(a,uint32(G))
aK=25920
bW=base.I64_div_s(aJ,aK)
*_i64(a,uint32(G))=bV+bW
bX= *_i64(a,uint32(b))
z=base.I64_rem_s(bX,aK)
*_i64(a,uint32(b))=z
i= *_i64(a,uint32(G))
U=base.I64_rem_s(i,int64(7))
u=base.I32_wrap_i64(U)
if z<=19439{goto R
}
aL=i+1
by=u+1
if by==7{aM=aL
goto S
}
o=by
e=aL
e:if 5<uint32(o){V=e
goto k
}
if int32(1)<<(uint(o)%32)&41==0{V=e
goto k
}
aM=e
S:V=aM+1
k: *_u32(a,uint32(b+20))=uint32(V)
bz= *_i32(a,uint32(b)+24)
I=base.I32_rem_s(bz+1,int32(19))
bY= *_i64(a,uint32(b))
ci= *_i32(a,uint32(bz<<2)+uint32(_consts[3]))
aN=bY+base.I64_extend_i32_s(ci*765433)
aO=25920
aP=base.I64_div_s(aN,aO)
bZ= *_i64(a,uint32(b)+8)
r=aP+bZ
W=base.I64_rem_s(r,int64(7))
J=base.I32_wrap_i64(W)
X=aN-aP*aO
if X<=19439{goto T
}
aQ=r+1
bA=J+1
if bA==7{aR=aQ
goto U
}
j=aQ
v=bA
g:if 5<uint32(v){Y=j
goto l
}
if int32(1)<<(uint(v)%32)&41==0{Y=j
goto l
}
aR=j
U:Y=aR+1
l:bB= *_i32(a,uint32(b)+20)
aS=base.I64_extend_i32_s(bB)
bC=base.I32_wrap_i64(Y)-bB
if base.B2i32(bC!=385)&base.B2i32(bC!=355)==0{c=l2+aS+59
goto a
}
c=l2+aS+58
goto a
E:ak=aj+Q*2744
al=25920
am=base.I64_div_u_s(ak,al)
an=16
ao=ai&65535|(am*281474976684736+ak)<<(uint(an)%64)
ap=base.I64_div_u_s(ao,al)
aq=ap*-25920+ao
ar=ap|am<<(uint(an)%64)
goto F
G:if y<9924{goto m
}
if R!=2{goto m
}
if int32(base.Ui32(int32(187227))>>(uint(F)%32))&1!=0{goto V
}
m:if y<16789{n=t
d=h
goto c
}
if R!=1{n=t
d=h
goto c
}
if int32(base.Ui32(int32(149833))>>(uint(F)%32))&1==0{n=t
d=h
goto c
}
V:n=t+1
d=h+1
goto c
P:aB=aA+T*2744
aC=25920
aD=base.I64_div_u_s(aB,aC)
aE=16
aF=az&65535|(aD*281474976684736+aB)<<(uint(aE)%64)
aG=base.I64_div_u_s(aF,aC)
aH=aG*-25920+aF
aI=aG|aD<<(uint(aE)%64)
goto Q
R:if z<9924{goto n
}
if U!=2{goto n
}
if int32(base.Ui32(int32(187227))>>(uint(H)%32))&1!=0{goto W
}
n:if z<16789{o=u
e=i
goto e
}
if U!=1{o=u
e=i
goto e
}
if int32(base.Ui32(int32(149833))>>(uint(H)%32))&1==0{o=u
e=i
goto e
}
W:o=u+1
e=i+1
goto e
T:if X<9924{goto o
}
if W!=2{goto o
}
if(int32(base.Ui32(int32(187227))>>(uint(I)%32))|base.B2i32(I<0))&1!=0{goto X
}
o:if X<16789{j=r
v=J
goto g
}
if int32(base.Ui32(int32(149833))>>(uint(I)%32))&base.B2i32(uint32(I)<18)&base.B2i32(W==1)==0{j=r
v=J
goto g
}
X:j=r+1
v=J+1
goto g
I:aW=aV+Z*2744
aX=25920
aY=base.I64_div_u_s(aW,aX)
aZ=16
a0=aU&65535|(aY*281474976684736+aW)<<(uint(aZ)%64)
a1=base.I64_div_u_s(a0,aX)
a2=a1*-25920+a0
a3=a1|aY<<(uint(aZ)%64)
goto J
K:if A<9924{goto p
}
if aa!=2{goto p
}
if int32(base.Ui32(int32(187227))>>(uint(L)%32))&1!=0{goto Y
}
p:if A<16789{p=w
f=k
goto d
}
if aa!=1{p=w
f=k
goto d
}
if int32(base.Ui32(int32(149833))>>(uint(L)%32))&1==0{p=w
f=k
goto d
}
Y:p=w+1
f=k+1
goto d
M:B= -29
goto N
O:if base.I32_wrap_i64(a8)!=1{c=B+l2+ac-237
goto a
}
c=B+l2+ac-208
goto a
s:bc=bb+ad*2744
bd=25920
be=base.I64_div_u_s(bc,bd)
bf=16
bg=ba&65535|(be*281474976684736+bc)<<(uint(bf)%64)
bh=base.I64_div_u_s(bg,bd)
bi=bh*-25920+bg
bj=bh|be<<(uint(bf)%64)
goto t
u:if C<9924{goto q
}
if ae!=2{goto q
}
if int32(base.Ui32(int32(187227))>>(uint(O)%32))&1!=0{goto Z
}
q:if C<16789{q=x
g=l
goto b
}
if ae!=1{q=x
g=l
goto b
}
if int32(base.Ui32(int32(149833))>>(uint(O)%32))&1==0{q=x
g=l
goto b
}
Z:q=x+1
g=l+1
goto b
B:ce=int64(*_i32(a,uint32(b)+20))
c=l2+ce-30
goto a
A:cd=int64(*_i32(a,uint32(b)+20))
c=l2+cd-60
goto a
z:cc=int64(*_i32(a,uint32(b)+20))
c=l2+cc-89
goto a
y:cb=int64(*_i32(a,uint32(b)+20))
c=l2+cb-119
goto a
x:ca=int64(*_i32(a,uint32(b)+20))
c=l2+ca-148
goto a
w:b9=int64(*_i32(a,uint32(b)+20))
c=l2+b9-178
goto a
}
func Fn1505(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,aq,ar,as,b,at,I,au,o,J,K,L,av,aw,c,p int32
var ax,ay,N,O,az,q,r,s,t,aA,P,u,Q,R,aB,aC int32
var aD,d,S,T,aE,aF,aG,aH,aI,aJ,U,V,W,aK,aL,e int32
var v,f,w,X,aM,aN,Y,aO,g,h,aP,x,aQ,aR,y,Z int32
var z,A,aa,aS,ab,i,B,ac,C,D,ad,aT,ae,j,aU,E int32
var aV,af,aW,aX,F,ag,ah,ai,aj,aY,aZ,a0,a1,G,ak,k int32
var al,l,a2,am,an,H,ao,a3,a4,a5,a6,a7,a8,ap,a9,ba int32
var bb,bc,bd,be,bf,bg int32
var bh,bi,bj,bk int64
n=0
aq=m.G0
ar=m.G4
if aq-ar<65536{goto n
}
as=m.G0
b=as-16
m.G0=b
at= *_i32(a,uint32(l0)+28)
if at!=2{goto o
}
o=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto p
}
aw= *_i32(a,uint32(o))
c=aw
g:p=l0- -64
ax=int32(*_u8(a,uint32(l0)+72))
if ax==6{goto q
}
N=2
O=Fn11520(m,p,N)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if O!=0{P=O
goto h
}
q=p
r=4
s=N
t=9
i:Fn11503(m,t,s,0,r,q)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
j:m.G0=b+16
return
n:base.Wasm_trap_unreachable()
for{}
h:u= *_i32(a,uint32(l0)+16)
Q=u-16
R= *_i32(a,uint32(Q))
if R==0{goto r
}
d= *_i32(a,uint32(R))
S=0
*_i32(a,uint32(b)+12)=S
*_i32(a,uint32(b)+8)=S
T=Fn1778(m,c,P,b+12,b+8)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if T!=0{goto s
}
aG= *_i32(a,uint32(d)+4)
if aG==2{goto t
}
e=0
v= *(*int32)(unsafe.Add(a,_consts[4]))
f= *_i32(a,uint32(d)+36)
if f==e{g=e
goto d
}
w= *_i32(a,uint32(f)+16)
if v==w{goto u
}
if w&1!=0{goto v
}
X=w
w:if X!=0{g=e
goto d
}
aM= *_i32(a,uint32(f)+8)
aN=Fn15581(m,aM,v)
a=m.M
if aN==0{g=e
goto d
}
Y=1
aO= *_i32(a,uint32(f)+16)
if aO!=0{g=Y
goto d
}
*_i32(a,uint32(f)+16)=v
g=Y
d:h=g
x:if c==0{x=e
goto k
}
aP= *_i32(a,uint32(c)+16)
if aP!=28{x=e
goto k
}
bh= *_i64(a,uint32(c)+20)
bi= *_i64(a,uint32(c+28))
bj= *_i64(a,uint32(c+36))
bk=int64(*_u32(a,uint32(c+44)))
x=base.B2i32(bh^8588134942460114024|(bi^8245860241316411255)|(bj^8660203526392196967|(bk^1819112552))==0)
k:if h!=x{goto y
}
if h==0{goto c
}
y= *_i32(a,uint32(d)+8)
Z=8894421
if y==Z{goto z
}
if y==0{goto A
}
z=y
A=Z
B:aa=int32(*_u8(a,uint32(z)))
aS=int32(*_u8(a,uint32(A)))
if aa!=aS{goto C
}
ab=1
if aa!=0{z=z+ab
A=A+ab
goto B
}
i=1
e:if i==0{goto c
}
B= *_i32(a,uint32(b)+12)
ac=8894421
if B==ac{goto D
}
if B==0{goto E
}
C=B
D=ac
F:ad=int32(*_u8(a,uint32(C)))
aT=int32(*_u8(a,uint32(D)))
if ad!=aT{goto G
}
ae=1
if ad!=0{C=C+ae
D=D+ae
goto F
}
j=1
f:if j!=0{goto c
}
Fn1427(m,13,8489931,1)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
b:bb= *_i32(a,uint32(b)+12)
bc= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bc].(func(*base.Module,int32))(m,bb)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be= *_i32(a,uint32(b)+8)
bf= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bf].(func(*base.Module,int32))(m,be)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto j
o:I=2
Fn11502(m,I,I)
a=m.M
au=m.ExcPending
if au==0{q=0
r=n
s=n
t=1
goto i
}
a:return
p:K=1
if J==K{c=n
goto g
}
L=Fn11520(m,o,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if L!=0{c=L
goto g
}
q=o
r=5
s=K
t=9
goto i
q:ay= *_i32(a,uint32(p))
P=ay
goto h
r:aB= *_i32(a,uint32(u)+16)
aC= *_i32(a,uint32(aB)+4)
*_i32(a,uint32(b))=aC
Fn13876(m,0,9202913,b)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto j
s:Fn1428(m,T,1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
c:E= *_i32(a,uint32(u-12))
if E==0{goto l
}
aV= *_i32(a,uint32(E)+8)
af=aV+1
if af==0{goto l
}
*_i32(a,uint32(E)+8)=af
l:aW= *_i32(a,uint32(Q)+4)
aX= *_i32(a,uint32(aW)+12)
F= *_i32(a,uint32(b)+8)
if F==0{goto H
}
ag=Fn37997(m,F)
a=m.M
ah=0
if ah<ag{goto I
}
ai=ah
J:aj=ai
K:aY=Fn1573(m,aX+8,F,aj,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(d)+36)=aY
a0= *_i32(a,uint32(d)+32)
a1= *_i32(a,uint32(a0)+80)
G= *_i32(a,uint32(d)+8)
ak= -1
if G==0{H=ak
goto m
}
k=a1
L:if k==0{H=ak
goto m
}
al= *_i32(a,uint32(k)+16)
if al!=0{goto M
}
N:an= *_i32(a,uint32(k)+20)
if an!=0{k=an
goto L
}
H=0
m:ao=H
O:if ao!=1{goto P
}
Q:a6= *_i32(a,uint32(d)+32)
a7= *_i32(a,uint32(a6)+80)
a8= *_i32(a,uint32(b)+12)
ap=Fn15102(m,a7,a8,-1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if ap!=0{goto R
}
ba= *_i32(a,uint32(b)+12)
*_i32(a,uint32(d)+8)=ba
*_i32(a,uint32(b)+12)=0
goto b
t:aH= *_i32(a,uint32(d)+20)
aI= *_i32(a,uint32(b)+12)
if c!=0{goto S
}
V=0
T:W=Fn15437(m,aH,aI,V)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if W==0{goto c
}
if d==W{goto c
}
Fn1427(m,13,8532771,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
S:aJ=int32(*_u8(a,uint32(c)+20))
if aJ!=0{goto U
}
U=0
V:V=U
goto T
U:U=c+20
goto V
u:h=1
goto x
v:X=0
goto w
y:if h!=0{goto W
}
Fn1427(m,13,8548023,1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
goto b
W:Fn1427(m,13,8548145,1)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
goto b
z:i=1
goto e
A:i=0
goto e
C:i=0
goto e
D:j=1
goto f
E:j=0
goto f
G:j=0
goto f
H:aj=0
goto K
I:ai=ag
goto J
M:l=al
X:if uint32(G)<uint32(l+20){goto Y
}
a2= *_i32(a,uint32(l)+4)
if!(uint32(a2)<uint32(G)){ao=1
goto O
}
Y:am= *_i32(a,uint32(l))
if am!=0{l=am
goto X
}
goto N
P:a3= *_i32(a,uint32(d)+8)
a4= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[a4].(func(*base.Module,int32))(m,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto Q
R: *_i32(a,uint32(d)+8)=ap
goto b
}
func Fn2087(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,l,n,z,A,B,C,D,E,o,F,p,g,G,h,q int64
var r,s,H,I,t,i,J,K,L,N,O,P,u int64
var Q,b,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae int32
var e,v,af,f,ag,w,j,k,ah,x,ai,c,aj,ak,al,am int32
var an,ao,y int32
_,_,_,_,_,_,_=S,T,V,W,X,Z,aa
d=0
Q=m.G0
b=Q+ -64
m.G0=b
R=27975224
l= *(*int64)(unsafe.Add(a,_consts[6]))
*(*int64)(unsafe.Add(a,_consts[6]))=d
S=27975232
n= *(*int64)(unsafe.Add(a,_consts[7]))
*(*int64)(unsafe.Add(a,_consts[7]))=d
T=27975240
U= *(*int32)(unsafe.Add(a,_consts[8]))
*(*int32)(unsafe.Add(a,_consts[8]))=0
V=27975200
z= *(*int64)(unsafe.Add(a,_consts[9]))
*(*int64)(unsafe.Add(a,_consts[9]))=d
W=27975208
A= *(*int64)(unsafe.Add(a,_consts[10]))
*(*int64)(unsafe.Add(a,_consts[10]))=d
X=27975216
B= *(*int64)(unsafe.Add(a,_consts[11]))
*(*int64)(unsafe.Add(a,_consts[11]))=d
Y=27975176
C= *(*int64)(unsafe.Add(a,_consts[12]))
*(*int64)(unsafe.Add(a,_consts[12]))=d
Z=27975184
D= *(*int64)(unsafe.Add(a,_consts[13]))
*(*int64)(unsafe.Add(a,_consts[13]))=d
aa=27975192
E= *(*int64)(unsafe.Add(a,_consts[14]))
*(*int64)(unsafe.Add(a,_consts[14]))=d
*_i64(a,uint32(b)+56)=B
*_i64(a,uint32(b)+48)=A
*_i64(a,uint32(b)+40)=z
*_i64(a,uint32(b)+32)=E
*_i64(a,uint32(b)+24)=D
*_i64(a,uint32(b)+16)=C
ab= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=Y
*_i32(a,uint32(b)+4)=R
ac=Fn11538(m,ab,9600970,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!= -1{goto b
}
c:m.G0=b- -64
return
a:return
b:o=32
ae= *_i32(a,uint32(l0)+16)
e= *_i32(a,uint32(ae-8))
F= *_i64(a,uint32(e)+8)
v=Fn1910(m,F)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p= *_i64(a,uint32(e)+8)
g= *_i64(a,uint32(e)+32)
if 0<g{goto d
}
t=p
i=g
e:c=Fn11470(m,1,48)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=0
*_i64(a,uint32(c)+8)=t
*_i32(a,uint32(c))=v
ak= *(*int32)(unsafe.Add(a,_consts[12]))
if ak!=0{goto f
}
Fn1936(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
g:J= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[11]))=J
K= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[10]))=K
L= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[9]))=L
N= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[14]))=N
O= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[13]))=O
P= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[12]))=P
*(*int32)(unsafe.Add(a,_consts[8]))=U
u=32
*(*int64)(unsafe.Add(a,_consts[6]))=base.I64_extend_i32_u(base.I32_wrap_i64(l))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(l)>>(uint(o)%64))))<<(uint(u)%64)
*(*int64)(unsafe.Add(a,_consts[7]))=base.I64_extend_i32_u(base.I32_wrap_i64(n))|base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(n)>>(uint(o)%64))))<<(uint(u)%64)
if c!=0{goto h
}
y=1
i: *_i32(a,uint32(l1)+8)=y
goto c
d:G= *_i64(a,uint32(e)+16)
f=v
h=G
q=g
j:ag= *_i32(a,uint32(e))
w=4
j=ag+base.I32_wrap_i64(h&(p+4294967295))<<(uint(w)%32)
k= *_i32(a,uint32(j))
ah= *_i32(a,uint32(j)+4)
x= *_i32(a,uint32(j)+8)
*_i32(a,uint32(f+8))=x
*_i32(a,uint32(f+w))=ah
*_i32(a,uint32(f))=k
if x&65280!=0{goto k
}
l:r=1
s=q-r
if s!=0{f=f+16
h=h+r
q=s
goto j
}
H= *_i64(a,uint32(e)+32)
I= *_i64(a,uint32(e)+8)
t=I
i=H
goto e
k:ai= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ai+1
goto l
f:Fn1935(m,c)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto g
h:an=Fn1992(m,c)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1))=an
y=776
goto i
}
func Fn2506(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,t,L,d,N,e,c,O,P,f,Q,u,R,j,k int32
var v,w,x,g,y,h,z,S,l,T,U,V,n,W,X,Y int32
var A,Z,o,aa,ab,ac,B,ad,p,ae,af,ag,C,ah,q,ai int32
var aj,ak,D,al,r,am,an,ao,E,ap,aq,ar,as,at,s,au int32
var F,av,i int32
var aw,ax,ay,az,aA,G,H,I,J int64
K=m.G0
b=K-96
m.G0=b
*_i64(a,uint32(b)+56)=0
t= *_i32(a,uint32(l0)+28)
if uint32(t-7)<=4294967293{goto k
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
O=int32(*_u8(a,uint32(l0)+56))
if O==8{goto l
}
l=c
m:if l==0{goto n
}
U= *_i32(a,uint32(l)+4)
Fn11503(m,3,1,U+20,0,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=b+96
return
k:Fn11502(m,5,6)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=0
Fn11503(m,1,d,d,d,d)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
c:n=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==4{goto o
}
X=Fn11526(m,n,b+88,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto f
}
A=0
Fn11503(m,9,2,A,A,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
l:if c==0{goto c
}
P= *_i32(a,uint32(e))
f= *_i32(a,uint32(P)+16)
if f==c{goto c
}
Q=int32(*_u8(a,uint32(c)+16))
if Q&1!=0{goto p
}
x=f
q:g= *_i32(a,uint32(x)+8)
y=base.B2i32(g==c)
if g==c{h=y
goto d
}
if g!=0{x=g
goto q
}
h=y
d:z=h
r:if z!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[15]))
l=S
goto m
p:u= *_i32(a,uint32(f)+312)
if u==0{goto s
}
R= *_i32(a,uint32(f)+328)
j=R
k=u-1
t:v= *_i32(a,uint32(j))
w=base.B2i32(v==c)
if v==c{h=w
goto d
}
if k!=0{j=j+4
k=k-1
goto t
}
h=w
goto d
s:z=0
goto r
n:Fn11503(m,9,1,0,18,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:o=l0+80
aa=int32(*_u8(a,uint32(l0)+88))
if aa==4{goto u
}
ab=Fn11526(m,o,b+80,3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab!=0{goto g
}
B=0
Fn11503(m,9,3,B,B,o)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
o:aw= *_i64(a,uint32(n))
*_i64(a,uint32(b)+88)=aw
goto f
g:p=l0+96
ae=int32(*_u8(a,uint32(l0)+104))
if ae==4{goto v
}
af=Fn11526(m,p,b+72,4)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af!=0{goto h
}
C=0
Fn11503(m,9,4,C,C,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
u:ax= *_i64(a,uint32(o))
*_i64(a,uint32(b)+80)=ax
goto g
h:q=l0+112
ai=int32(*_u8(a,uint32(l0)+120))
if ai==4{goto w
}
aj=Fn11526(m,q,b- -64,5)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj!=0{goto i
}
D=0
Fn11503(m,9,5,D,D,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
v:ay= *_i64(a,uint32(p))
*_i64(a,uint32(b)+72)=ay
goto h
i:if t==5{goto e
}
r=l0+128
am=int32(*_u8(a,uint32(l0)+136))
if am==4{goto x
}
an=Fn11526(m,r,b+56,6)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto e
}
E=0
Fn11503(m,9,6,E,E,r)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
w:az= *_i64(a,uint32(q))
*_i64(a,uint32(b)+64)=az
goto i
e:G= *_i64(a,uint32(b)+80)
if 256<=uint64(G){goto y
}
H= *_i64(a,uint32(b)+72)
if 256<=uint64(H){goto z
}
I= *_i64(a,uint32(b)+64)
if 256<=uint64(I){goto A
}
J= *_i64(a,uint32(b)+56)
if 128<=uint64(J){goto B
}
s= *_i32(a,uint32(b)+88)
if s<0{goto j
}
au= *_i32(a,uint32(e))
F= *_i32(a,uint32(au-8))
av= *_i32(a,uint32(F)+12)
if av<=s{goto j
}
i=F+s<<2
*_u32(a,uint32(i)+1040)=uint32(H)
*_u32(a,uint32(i)+16)=uint32(G)
*_u32(a,uint32(i)+2064)=uint32(I)
*_u32(a,uint32(i)+uint32(_consts[16]))=uint32(J)
goto b
x:aA= *_i64(a,uint32(r))
*_i64(a,uint32(b)+56)=aA
goto e
y: *_i32(a,uint32(b))=255
Fn11511(m,3,9528008,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
z: *_i32(a,uint32(b)+16)=255
Fn11511(m,4,9528008,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
A: *_i32(a,uint32(b)+32)=255
Fn11511(m,5,9528008,b+32)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
B: *_i32(a,uint32(b)+48)=127
Fn11511(m,6,9528008,b+48)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
j: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2547(m*base.Module,l0 int32,l1 int32){a:=m.M
var aP,aQ,aR,d,aS,V,aT,o,aU,p,c,aV,aW,q,aX,W int32
var aY,y,z,X,Y,Z,r,aa,s,ab,aZ,A,a0,B,a1,a2 int32
var a3,ac,a4,a5,a6,C,a7,a8,a9,ad,ba,f,D,bb,b,ae int32
var bc,af,bd,E,ag,t,u,g,be,bf,F,v,bg,bh,bi,bj int32
var ah,h,ai,aj,ak,al,G,i,am,an,H,j,ao,ap,I,k int32
var aq,bk,l,J,K,bl,ar,L,n,as,N,O,bm,at,e,P int32
var Q,w,R,bn,bo,au,bp,av,bq,aw,br,ax,ay,az,aA,aB int32
var aC,S,aD,aE,T,aF,aG,aH,bs,aI,U,aJ,aK,x,aL,aM int32
var bt,aN,bu,aO int64
aP=m.G0
aQ=m.G4
if aP-aQ<65536{goto h
}
aR=m.G0
d=aR-16
m.G0=d
aS= *_i32(a,uint32(l0)+28)
if aS!=3{goto i
}
p=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
aV=int32(*_u8(a,uint32(l0)+56))
if aV==8{goto j
}
A=c
k:if A!=0{goto l
}
Fn11503(m,9,1,0,18,p)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
b:m.G0=d+16
return
h:base.Wasm_trap_unreachable()
for{}
i:V=3
Fn11502(m,V,V)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
aU=m.ExcPending
if aU==0{goto b
}
a:return
f:C=l0+80
a7=int32(*_u8(a,uint32(l0)+88))
if a7==4{goto m
}
a8=Fn11526(m,C,d+8,3)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
if a8==0{goto n
}
bu= *_i64(a,uint32(d)+8)
aO=bu
o:f=base.I32_wrap_i64(aO)
D=0
bb= *_i32(a,uint32(p))
b= *_i32(a,uint32(bb-8))
if b==D{x=D
goto c
}
if uint32(f-256)<4294966785{x=D
goto c
}
if f==0{aL=1
goto p
}
ae= *_i32(a,uint32(b)+8)
if ae<=0{x=1
goto c
}
bc= *_i32(a,uint32(b)+uint32(_consts[17]))
if bc!=0{goto q
}
af=1752
r:bd= *_i32(a,uint32(b)+4)
E=bd
ag=ae
t=0
s:if 0<E{goto t
}
aI=E
U=ag
u:aJ=1
aK=t+aJ
if aK<U{E=aI
ag=U
t=aK
goto s
}
x=aJ
c:aL=x
p:if aL==1{goto v
}
aM=2
w: *_i32(a,uint32(l1)+8)=aM
goto b
l:a5= *_i32(a,uint32(A)+4)
Fn11503(m,3,1,a5+20,0,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
goto b
d:B=l0- -64
a1=int32(*_u8(a,uint32(l0)+72))
if a1==4{goto x
}
a2=Fn11526(m,B,d,2)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto f
}
ac=0
Fn11503(m,9,2,ac,ac,B)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
j:if c==0{goto d
}
aW= *_i32(a,uint32(p))
q= *_i32(a,uint32(aW)+16)
if q==c{goto d
}
aX=int32(*_u8(a,uint32(c)+16))
if aX&1!=0{goto y
}
Z=q
z:r= *_i32(a,uint32(Z)+8)
aa=base.B2i32(r==c)
if r==c{s=aa
goto e
}
if r!=0{Z=r
goto z
}
s=aa
e:ab=s
A:if ab!=0{goto d
}
aZ= *(*int32)(unsafe.Add(a,_consts[15]))
A=aZ
goto k
y:W= *_i32(a,uint32(q)+312)
if W==0{goto B
}
aY= *_i32(a,uint32(q)+328)
y=aY
z=W-1
C:X= *_i32(a,uint32(y))
Y=base.B2i32(X==c)
if X==c{s=Y
goto e
}
if z!=0{y=y+4
z=z-1
goto C
}
s=Y
goto e
B:ab=0
goto A
x:bt= *_i64(a,uint32(B))
*_i64(a,uint32(d))=bt
goto f
m:aN= *_i64(a,uint32(C))
*_i64(a,uint32(d)+8)=aN
aO=aN
goto o
n:ad=0
Fn11503(m,9,3,ad,ad,C)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto b
q:af=1751
goto r
t:u=0
D:g=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,b,u,t)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
bf= *_i32(a,uint32(b)+uint32(_consts[17]))
if bf!=0{goto E
}
v=g<<2
bg= *_i32(a,uint32(b+6200+v))
bh= *_i32(a,uint32(v+(b+2064)))
bi= *_i32(a,uint32(v+(b+1040)))
bj= *_i32(a,uint32(v+(b+16)))
ah=bh
h=bg
ai=bi
aj=bj
F:ak=aj+f
al=0
if al<ak{goto G
}
G=al
H:if 255<=G{goto I
}
i=G
J:am=f+ai
an=0
if an<am{goto K
}
H=an
L:if 255<=H{goto M
}
j=H
N:ao=ah+f
ap=0
if ap<ao{goto O
}
I=ap
P:if 255<=I{goto Q
}
k=I
R:aq=0
bk= *_i32(a,uint32(b)+uint32(_consts[17]))
if bk==aq{goto S
}
N=j<<8+i<<16+k+h<<24
T:if N== -1{goto U
}
aF=N
V:Fn2721(m,b,u,t,aF)
a=m.M
aG=u+1
aH= *_i32(a,uint32(b)+4)
if aG<aH{u=aG
goto D
}
bs= *_i32(a,uint32(b)+8)
aI=aH
U=bs
goto u
E:F=255
ah=g&F
h=int32(uint32(g)>>24)&127
ai=int32(uint32(g)>>8)&F
aj=int32(uint32(g)>>16)&F
goto F
G:G=ak
goto H
I:i=255
goto J
K:H=am
goto L
M:j=255
goto N
O:I=ao
goto P
Q:k=255
goto R
S:l= *_i32(a,uint32(b)+12)
if 0<l{goto W
}
X: *_i32(a,uint32(b)+12)=l+1
L=l
Y:n=b+L<<2
*_i32(a,uint32(n+1040))=j
*_i32(a,uint32(n+16))=i
*_i32(a,uint32(n+2064))=k
*_i32(a,uint32(n)+uint32(_consts[16]))=h
*_i32(a,uint32(n+3088))=0
as=L
Z:N=as
goto T
W:J=b+3088
K=aq
aa:bl= *_i32(a,uint32(J))
if bl!=0{goto ab
}
ar=K+1
if l!=ar{J=J+4
K=ar
goto aa
}
if l==256{as= -1
goto Z
}
goto X
ab:L=K
goto Y
U:O=0
bm= *_i32(a,uint32(b)+uint32(_consts[17]))
if bm==O{goto ac
}
T=j<<8+i<<16+k+h<<24
g:aF=T
goto V
ad:e=b+6200
P=1
Q= -1
w=O
R=O
ae:bn= *_i32(a,uint32(e-3112))
if bn==0{goto af
}
aC=P
S=Q
aD=w
ag:aE=R+1
if at!=aE{e=e+4
P=aC
Q=S
w=aD
R=aE
goto ae
}
T=S
goto g
ac:at= *_i32(a,uint32(b)+12)
if 0<at{goto ad
}
T= -1
goto g
af:bo= *_i32(a,uint32(e-5160))
au=bo-j
bp= *_i32(a,uint32(e-6184))
av=bp-i
bq= *_i32(a,uint32(e-4136))
aw=bq-k
br= *_i32(a,uint32(e))
ax=br-h
ay=au*au+av*av+aw*aw+ax*ax
az=P|base.B2i32(ay<w)
if az!=0{goto ah
}
aA=w
ai:if az!=0{goto aj
}
aB=Q
ak:aC=0
S=aB
aD=aA
goto ag
ah:aA=ay
goto ai
aj:aB=R
goto ak
v:aM=3
goto w
}
func Fn2569(m*base.Module,l0 int32,l1 int32){a:=m.M
var U,b,n,V,f,W,e,c,X,Y,g,Z,x,aa,o,p int32
var y,z,A,h,B,i,C,ab,q,ac,r,s,D,E,ad,ae int32
var af,ag,ah,j,F,ai,aj,t,G,H,ak,al,am,u,an,v int32
var ao,ap,I,J,d,w,K,L,aq,k,ar,l,N,as,at int32
var au,O,av,P,Q,R,S,T,aw,ax int64
U=m.G0
b=U-112
m.G0=b
n= *_i32(a,uint32(l0)+28)
if uint32(n-4)<=4294967292{goto i
}
e=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
X=int32(*_u8(a,uint32(l0)+56))
if X==8{goto j
}
q=c
k:if q!=0{goto l
}
Fn11503(m,9,1,0,18,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b+112
return
i:Fn11502(m,1,3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
W=m.ExcPending
if W==0{goto b
}
a:return
e:L=K^1
if w==0{goto f
}
if L==0{goto f
}
S= *_i64(a,uint32(b)+104)
if 4294967296<=uint64(S){goto m
}
k=base.I32_wrap_i64(S)
if k!=0{goto n
}
o:if k!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=3
goto b
r:t=l0+80
G=int32(*_u8(a,uint32(l0)+88))
if G!=4{goto s
}
av= *_i64(a,uint32(t))
P=av
H=0
t: *_i64(a,uint32(b)+96)=P
u=H
u:an= *_i32(a,uint32(e))
v= *_i32(a,uint32(an-8))
if u|j!=0{d=v
w=u
K=j
goto e
}
Q= *_i64(a,uint32(b)+104)
if 4294967296<=uint64(Q){goto v
}
R= *_i64(a,uint32(b)+96)
if 4294967296<=uint64(R){goto w
}
I=base.I32_wrap_i64(Q)
J=base.I32_wrap_i64(R)
if I!=0{goto x
}
y:if J!=0{goto z
}
A: *_i32(a,uint32(l1)+8)=3
goto b
g:ai= *_i32(a,uint32(e))
aj= *_i32(a,uint32(ai-8))
d=aj
w=r
K=F
goto e
h:if n==3{goto r
}
F=j
goto g
l:ag= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,ag+20,0,e)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
c:r=1
if n==r{F=r
goto g
}
s=l0- -64
D=int32(*_u8(a,uint32(l0)+72))
if D!=4{goto B
}
au= *_i64(a,uint32(s))
O=au
E=0
C: *_i64(a,uint32(b)+104)=O
j=E
goto h
j:if c==0{goto c
}
Y= *_i32(a,uint32(e))
g= *_i32(a,uint32(Y)+16)
if g==c{goto c
}
Z=int32(*_u8(a,uint32(c)+16))
if Z&1!=0{goto D
}
A=g
E:h= *_i32(a,uint32(A)+8)
B=base.B2i32(h==c)
if h==c{i=B
goto d
}
if h!=0{A=h
goto E
}
i=B
d:C=i
F:if C!=0{goto c
}
ab= *(*int32)(unsafe.Add(a,_consts[15]))
q=ab
goto k
D:x= *_i32(a,uint32(g)+312)
if x==0{goto G
}
aa= *_i32(a,uint32(g)+328)
o=aa
p=x-1
H:y= *_i32(a,uint32(o))
z=base.B2i32(y==c)
if y==c{i=z
goto d
}
if p!=0{o=o+4
p=p-1
goto H
}
i=z
goto d
G:C=0
goto F
I:ad=Fn11526(m,s,b+104,2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{j=0
goto h
}
Fn11503(m,9,2,0,1,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
B:if D!=1{goto I
}
O=0
E=1
goto C
J:ak=Fn11526(m,t,b+96,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if ak!=0{u=0
goto u
}
Fn11503(m,9,3,0,1,t)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
s:if G!=1{goto J
}
P=0
H=1
goto t
v: *_i32(a,uint32(b)+32)= -1
Fn11511(m,2,8446915,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
w: *_i32(a,uint32(b)+48)= -1
Fn11511(m,3,8446915,b+48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
x: *_i32(a,uint32(v)+uint32(_consts[18]))=I
goto y
z: *_i32(a,uint32(v)+uint32(_consts[19]))=J
goto A
f:if w|L==0{goto K
}
N=4
*_i32(a,uint32(b)+88)=N
*_i32(a,uint32(b)+72)=N
aw=int64(*_u32(a,uint32(d)+uint32(_consts[18])))
*_i64(a,uint32(b)+80)=aw
ax=int64(*_u32(a,uint32(d)+uint32(_consts[19])))
*_i64(a,uint32(b)+64)=ax
as=Fn13259(m,b+80,b- -64)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=as
goto b
m: *_i32(a,uint32(b))= -1
Fn11511(m,2,8446915,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
n: *_i32(a,uint32(d)+uint32(_consts[18]))=k
goto o
p: *_i32(a,uint32(d)+uint32(_consts[19]))=k
goto q
K:T= *_i64(a,uint32(b)+96)
if 4294967296<=uint64(T){goto L
}
l=base.I32_wrap_i64(T)
if l!=0{goto M
}
N:if l!=0{goto O
}
P: *_i32(a,uint32(l1)+8)=3
goto b
L: *_i32(a,uint32(b)+16)= -1
Fn11511(m,3,8446915,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
M: *_i32(a,uint32(d)+uint32(_consts[18]))=l
goto N
O: *_i32(a,uint32(d)+uint32(_consts[19]))=l
goto P
}
func Fn2790(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,aO,b,aP,aQ,aR,aS,aT,aU,g,aV,aW,f,aX,x,aY int32
var S,l,y,aZ,T,a0,a1,U,n,V,a2,h,i,W,a3,z int32
var X,Y,a4,Z,a5,aa,ab,ac,o,ad,p,ae,af,ag,ah,ai int32
var aj,d,e,ak,al,am,an,ao,ap,aq,ar,a6,k,a7,a8,a9 int32
var ba,c,A,q,as,bb,at,bc,bd,au,B,C,r,av,aw,be int32
var s,D,E,F,t,ax,bf,ay,u,az,G,H,I,aA,aB,J int32
var aC,v,aD,bg,aE,j,bh,K,aF,aG,bi,aH,bj,L,N,bk int32
var aI,aJ,bl,bm,aK int32
var bn,bo,bp,bq,br,aL,bs,bt,bu,bv,bw,bx,by,bz,bA,bB int64
var bC,aM,bD,O,aN,P,Q,R,bE,bF,bG,bH int64
w=0
aO=m.G0
b=aO-48
m.G0=b
*_i64(a,uint32(b)+32)=1
*_i64(a,uint32(b)+24)=17
aP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+12)=b+24
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
aQ=Fn11538(m,aP,8792687,b)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto b
}
bn= *_i64(a,uint32(b)+32)
bo= *_i64(a,uint32(b)+24)
aS=Fn2791(m,bn,bo,b+20,b+16)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto b
}
bp=int64(*_u32(a,uint32(b)+40))
bq= *_i64(a,uint32(b)+32)
br=base.I64_rem_s(bp,bq)
if br!=0{goto h
}
g= *(*int32)(unsafe.Add(a,_consts[20]))
aV= *_i32(a,uint32(g)+24)
aW= *_i32(a,uint32(g)+16)
f=Fn11462(m,(aV-int32(uint32(aW^-1)>>30)&1)<<4- -64)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aL=0
*_i64(a,uint32(f)+8)=aL
*_i64(a,uint32(f))=aL
x=f+16
Fn13598(m,x,g)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
S=0
*_i32(a,uint32(x)+24)=S
l= *_i32(a,uint32(g)+24)
if l==S{goto c
}
y=f+48
aZ=int32(*_u8(a,uint32(g)+19))
if aZ&2==0{goto e
}
T= *_i32(a,uint32(g)+216)
if T==0{goto e
}
a0= *(*int32)(unsafe.Add(a,_consts[21]))
a1= *_i32(a,uint32(a0+T))
U=a1
i:n= *_i32(a,uint32(U))
V=n+l<<4
a2=int32(*_u8(a,uint32(g)))
if a2!=1{goto j
}
ac=l&3
if ac!=0{goto k
}
ai=y
aj=n
l:if uint32((l-1)&268435455)<3{goto c
}
d=ai
e=aj
m:bu= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=bu
bv= *_i64(a,uint32(e))
*_i64(a,uint32(d))=bv
ak=24
bw= *_i64(a,uint32(e+ak))
*_i64(a,uint32(d+ak))=bw
al=16
bx= *_i64(a,uint32(e+al))
*_i64(a,uint32(d+al))=bx
am=40
by= *_i64(a,uint32(e+am))
*_i64(a,uint32(d+am))=by
an=32
bz= *_i64(a,uint32(e+an))
*_i64(a,uint32(d+an))=bz
ao=48
bA= *_i64(a,uint32(e+ao))
*_i64(a,uint32(d+ao))=bA
ap=56
bB= *_i64(a,uint32(e+ap))
*_i64(a,uint32(d+ap))=bB
aq= -64
ar=e-aq
if ar!=V{d=d-aq
e=ar
goto m
}
c:Fn14160(m,f)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
bC=int64(*_u32(a,uint32(b)+40))
aM= *_i64(a,uint32(b)+32)
bD=base.I64_div_s(bC,aM)
k=base.I32_wrap_i64(bD)
a7= *_i32(a,uint32(b)+20)
a8= *_i32(a,uint32(b)+16)
a9= *_i32(a,uint32(b)+44)
ba=m.G0
c=ba-16
m.G0=c
A=base.I32_wrap_i64(aM)
q=A<<3
if base.F64_le(base.F64_mul(base.F64_convert_i32_u(k),base.F64_convert_i32_u(q)),float64(2.147483576e+09))==0{goto d
}
as=q*k
if 2147483576<=uint32(as){goto d
}
bb=base.I32_div_u_s(as,int32(28))
at=Fn31610(m,c,bb+1)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if at!=0{goto n
}
if k!=0{goto o
}
v=w
aD=0
p:bg= *_i32(a,uint32(c)+12)
aE=bg+v<<2
*_i32(a,uint32(aE))=aD
j=v+1
bh= *_i32(a,uint32(c))
if j<bh{goto q
}
r:aH=0
*_i32(a,uint32(c)+8)=aH
*_i32(a,uint32(c))=j
if aH<j{goto s
}
if j!=0{goto f
}
g: *_i32(a,uint32(c)+8)=0
f:bE= *_i64(a,uint32(f)+8)
bF= *_i64(a,uint32(c)+8)
*_i64(a,uint32(f)+8)=bF
bG= *_i64(a,uint32(f))
bH= *_i64(a,uint32(c))
*_i64(a,uint32(f))=bH
*_i64(a,uint32(c))=bG
*_i64(a,uint32(c)+8)=bE
Fn31597(m,c)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
m.G0=c+16
b:m.G0=b+48
return
a:return
h:Fn11511(m,1,9527842,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto b
e:U=g+32
goto i
j:h=y
i=n
t:W=4
a3= *_i32(a,uint32(i+W))
z= *_i32(a,uint32(i))
X=8
Y= *_i32(a,uint32(i+X))
*_i32(a,uint32(h+X))=Y
*_i32(a,uint32(h+W))=a3
*_i32(a,uint32(h))=z
if Y&65280!=0{goto u
}
v:Z=12
a5= *_i32(a,uint32(i+Z))
*_i32(a,uint32(h+Z))=a5
aa=16
ab=i+aa
if ab!=V{h=h+aa
i=ab
goto t
}
goto c
u:a4= *_i32(a,uint32(z))
*_i32(a,uint32(z))=a4+1
goto v
k:o=y
ad=ac
p=n
w:bs= *_i64(a,uint32(p)+8)
*_i64(a,uint32(o)+8)=bs
bt= *_i64(a,uint32(p))
*_i64(a,uint32(o))=bt
ae=16
af=o+ae
ag=p+ae
ah=ad-1
if ah!=0{o=af
ad=ah
p=ag
goto w
}
ai=af
aj=ag
goto l
d:Fn14151(m)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:if at!= -2{goto d
}
Fn14149(m,9722699)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:au=0
B=au
O=0
C=w
r=w
x:if q!=0{goto y
}
aB=B
R=O
J=C
z:aC=r+1
if aC!=k{B=aB
O=R
C=J
r=aC
goto x
}
v=J
aD=base.I32_wrap_i64(R)
goto p
y:av=0
if av<a7{goto A
}
aw=r
B:be= *_i32(a,uint32(c)+12)
s=q
D=B
E=A-1
aN=O
F=av
t=C
C:if au<a8{goto D
}
ax=F
E:bf=int32(*_u8(a,uint32(a9+aw*A+ax)))
ay=8
if uint32(ay)<=uint32(s){goto F
}
u=s
G:P=base.I64_extend_i32_u(bf&int32(int64(int32(-1)<<(uint(u)%32))^int64(int32(-1))))<<(uint(base.I64_extend_i32_u(D))%64)|aN
az=s-u
G=D+u
if 28<=G{goto H
}
H=G
Q=P
I=t
I:aA=1
if az!=0{s=az
D=H
E=E-aA
aN=Q
F=F+aA
t=I
goto C
}
aB=H
R=Q
J=I
goto z
A:aw=k+(r^ -1)
goto B
D:ax=E
goto E
F:u=ay
goto G
H: *_i32(a,uint32(be+t<<2))=base.I32_wrap_i64(P)&268435455
H=G-28
Q=int64(uint64(P)>>28)
I=t+1
goto I
q:K=aE+4
aF=j
J: *_i32(a,uint32(K))=0
aG=aF+1
bi= *_i32(a,uint32(c))
if aG<bi{K=K+4
aF=aG
goto J
}
goto r
s:aK=2
bj= *_i32(a,uint32(c)+12)
L=bj+j<<(uint(aK)%32)-4
N=v+aK
K:bk= *_i32(a,uint32(L))
if bk!=0{goto f
}
*_i32(a,uint32(c))=N-2
aI=1
aJ=N-aI
if aI<aJ{L=L-4
N=aJ
goto K
}
goto g
goto g
}
func Fn3051(m*base.Module,l0 int32,l1 int32){a:=m.M
var Q,b,R,S,T,U,j,V,k,W,l,X,n,x,Y,Z int32
var aa,ab,y,z,ac,o,p,ad,ae,A,af,c,ag,ah,B,ai int32
var aj,ak,al,am,q,C,h,d,r,s,an,ao,D,t,u,v int32
var i,E,F,G,H,e,I,ap,f,aq,ar,as,J,at,au,av int32
var aw,ax,ay,az,K,aA,aB,w,L,N,O,g,aC,aD,P,aE int32
var aF int32
_=av
Q=m.G0
b=Q-96
m.G0=b
*_i32(a,uint32(b)+88)=0
*_i64(a,uint32(b)+72)=0
R= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+92
*_i32(a,uint32(b)+20)=b+72
*_i32(a,uint32(b)+24)=b+88
*_i32(a,uint32(b)+28)=b+84
S=Fn11538(m,R,9600102,b+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S== -1{goto b
}
U= *_i32(a,uint32(b)+88)
if U==0{goto i
}
Y= *_i32(a,uint32(b)+84)
if uint32(Y)<64{goto f
}
*_i32(a,uint32(b))=64
Fn10898(m,0,2,8553942,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+96
return
a:return
f:aa=Fn13254(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=aa
y= *_i32(a,uint32(b)+92)
z= *_i32(a,uint32(y)+16)
if z==0{goto b
}
ac= *(*int32)(unsafe.Add(a,_consts[22]))
if ac!=0{goto b
}
o=z
p=y+20
j: *_i64(a,uint32(b)+64)=0
ad= *_i32(a,uint32(b)+88)
ae= *_i32(a,uint32(b)+72)
A=Fn3050(m,b- -64,p,o,ad,b+60,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c= *_i32(a,uint32(b)+64)
if A!=0{goto k
}
if c==0{goto b
}
q= *_i32(a,uint32(c)+16)
if q==0{goto c
}
C=c+20
h=C+q
d=C
r=c
s=q-1
l:an=int32(*_u8(a,uint32(d)))
if an==58{goto m
}
w=1
L=d+w
if uint32(L)<uint32(h){d=L
r=r+w
s=s-w
goto l
}
c:N= *_i32(a,uint32(b)+60)
O=o+p-N
g= *_i32(a,uint32(b)+64)
if g==0{goto d
}
aC=int32(*_u8(a,uint32(g)+4))
if aC&64!=0{goto d
}
aD= *_i32(a,uint32(g))
P=aD-1
*_i32(a,uint32(g))=P
if P!=0{goto d
}
Fn11415(m,g)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
d:if O==0{goto b
}
aF= *(*int32)(unsafe.Add(a,_consts[22]))
if aF==0{o=O
p=N
goto j
}
goto b
i:j= *(*int32)(unsafe.Add(a,_consts[23]))
if j!=0{goto n
}
o:k= *(*int32)(unsafe.Add(a,_consts[24]))
if k!=0{goto p
}
q:l= *(*int32)(unsafe.Add(a,_consts[25]))
if l!=0{goto r
}
s:n=9370927
g:x=n
t: *_i32(a,uint32(b)+88)=x
goto f
n:V=int32(*_u8(a,uint32(j)))
if V!=0{x=j
goto t
}
goto o
p:W=int32(*_u8(a,uint32(k)))
if W!=0{n=k
goto g
}
goto q
r:X=int32(*_u8(a,uint32(l)))
if X!=0{n=l
goto g
}
goto s
k:if c==0{goto e
}
ag=int32(*_u8(a,uint32(c)+4))
if ag&64!=0{goto e
}
ah= *_i32(a,uint32(c))
B=ah-1
*_i32(a,uint32(c))=B
if B!=0{goto e
}
Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:aj= *_i32(a,uint32(b)+88)
Fn3040(m,A,aj,9335120)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(l1))
Fn13315(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
m:ao=0
*_u8(a,uint32(d))=uint8(ao)
D= *_i32(a,uint32(b)+64)
t=r-D
u=D+20
v=d+1
if uint32(h)<=uint32(v){e=v
goto h
}
i=v
E=s
u:F=int32(*_u8(a,uint32(i)))
if base.B2i32(F!=32)&base.B2i32(F!=9)!=0{e=i
goto h
}
G=1
H=E-G
if H!=0{i=i+G
E=H
goto u
}
e=h
h:I=h-e
ap= *_i32(a,uint32(l1))
f=Fn13251(m,ap,u,t)
a=m.M
if f!=0{goto v
}
Fn11556(m,l1,u,t,e,I)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto c
v:aq=int32(*_u8(a,uint32(f)+8))
if aq!=7{goto w
}
K=f
x:Fn11572(m,K,e,I)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
w:ar=Fn13254(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+48)=775
*_i32(a,uint32(b)+40)=ar
J= *_i32(a,uint32(f))
at= *_i32(a,uint32(J))
*_i32(a,uint32(J))=at+1
au= *_i32(a,uint32(b)+40)
av=Fn13301(m,au,f)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(l1))
ay=Fn13293(m,ax,u,t,b+40)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
K=ay
goto x
}
func Fn3990(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,t,k,u,l,O,v,P,Q,R,g,d,h,e,n,o int32
var S,T,w,x,y,z,p,q,U,V,A,B,C,D,E,F int32
var b,c,r,i,G,W,H,I,s,J,K,f,L,N int32
j= *_i32(a,uint32(l0)+40)
if j!=0{goto e
}
g= *_i32(a,uint32(l1))
d=g+1
*_i32(a,uint32(l1))=d
h=int32(*_i8(a,uint32(g)))
e=h&255
if 0<=h{L=e
goto f
}
if uint32(h)<=4294967263{goto g
}
if uint32(h)<=4294967279{goto h
}
if 4294967284<uint32(h){goto d
}
p=e&7
*_i32(a,uint32(l0)+24)=p
if l2==d{goto i
}
switch e-240{case 0:goto j
default:b=d
c=3
case 4:goto k
}
a:if uint32(b)<uint32(l2){goto l
}
J=b
K=c
m: *_i32(a,uint32(l1))=J
f=K
c: *_i32(a,uint32(l0)+40)=f
L=3145727
f:return L
d:return 2097151
b:N=0
*_i32(a,uint32(l0)+40)=N
*_u8(a,uint32(l0)+44)=uint8(N)
goto d
e:t=0
*_i32(a,uint32(l0)+40)=t
k= *_i32(a,uint32(l1))
u=int32(*_u8(a,uint32(l0)+44))
if u==t{b=k
c=j
goto a
}
l=int32(*_u8(a,uint32(k)))
if uint32(l)<uint32(u){goto b
}
O=int32(*_u8(a,uint32(l0)+45))
if uint32(O)<uint32(l){goto b
}
v=1
*_i32(a,uint32(l1))=k+v
P=0
*_u8(a,uint32(l0)+44)=uint8(P)
Q= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=l&63|Q<<6
R= *_i32(a,uint32(l1))
b=R
c=j-v
goto a
g:if uint32(h)<4294967234{goto d
}
*_i32(a,uint32(l0)+24)=e&31
b=d
c=1
goto a
h:n=e&15
*_i32(a,uint32(l0)+24)=n
if l2==d{goto n
}
switch e-224{case 0:goto o
default:b=d
c=2
goto a
case 13:goto p
}
n:o=2
switch e-224{case 0:goto q
default:f=o
goto c
case 13:}
T=40832
*_u16(a,uint32(l0)+44)=uint16(T)
f=o
goto c
q:S=49056
*_u16(a,uint32(l0)+44)=uint16(S)
f=o
goto c
p:y=int32(*_i8(a,uint32(d)))
if-97<y{goto b
}
z=g+2
*_i32(a,uint32(l1))=z
*_i32(a,uint32(l0)+24)=y&31|n<<6
b=z
c=1
goto a
o:w=int32(*_u8(a,uint32(d)))
if uint32((w- -64)&255)<224{goto b
}
x=g+2
*_i32(a,uint32(l1))=x
*_i32(a,uint32(l0)+24)=w&63|n<<6
b=x
c=1
goto a
i:q=3
switch e-240{case 0:goto r
default:f=q
goto c
case 4:}
V=36736
*_u16(a,uint32(l0)+44)=uint16(V)
f=q
goto c
r:U=49040
*_u16(a,uint32(l0)+44)=uint16(U)
f=q
goto c
k:D=int32(*_i8(a,uint32(d)))
if-113<D{goto b
}
E=2
F=g+E
*_i32(a,uint32(l1))=F
*_i32(a,uint32(l0)+24)=D&15|p<<6
b=F
c=E
goto a
j:A=int32(*_u8(a,uint32(d)))
if uint32((A- -64)&255)<208{goto b
}
B=2
C=g+B
*_i32(a,uint32(l1))=C
*_i32(a,uint32(l0)+24)=A&63|p<<6
b=C
c=B
goto a
l:r=c-1
i=b
s:G=int32(*_i8(a,uint32(i)))
if-64<=G{goto t
}
W= *_i32(a,uint32(l0)+24)
H=G&63|W<<6
*_i32(a,uint32(l0)+24)=H
if r==0{goto u
}
I=1
s=i+I
if s!=l2{r=r-I
i=s
goto s
}
J=s
K=b+c-l2
goto m
t: *_i32(a,uint32(l1))=i
goto b
u: *_i32(a,uint32(l1))=i+1
return H
}
func Fn4218(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,N,O,u,v,j,k,w,f,P,x,Q,y,l,z,A int32
var n,o,B,g,R,C,S,D,p,E,T,U,V,W,d,F int32
var G,X,Y,Z,aa,q,ab,ac,ad,H,ae,af,r,ag,ah,c int32
var ai,I,s,t,J,h,aj,i,ak,al,am,an,K,b,ao int32
var e int64
L=m.G0
N=m.G4
if L-N<65536{goto d
}
O=m.G0
m.G0=O-32
u=int32(*_u8(a,uint32(l1)))
switch u-45{case 0:goto e
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto f
case 15:goto g
default:}
if u==0{goto h
}
f: *_i32(a,uint32(l0))=3143
K=l1
i:b=K
a:ao=m.G0
m.G0=ao+32
return b
d:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
h:T=int32(*_u8(a,uint32(l0)+128))
if T==1{goto k
}
I= *_i32(a,uint32(l0)+72)
s= *_i32(a,uint32(l0)+68)
if uint32(I)<uint32(s+3){goto l
}
i=s
m:ak=int32(*(*uint8)(unsafe.Add(a,_consts[26])))
*_u8(a,uint32(i)+2)=uint8(ak)
al=int32(*(*uint16)(unsafe.Add(a,_consts[27])))
*_u16(a,uint32(i))=uint16(al)
*_i32(a,uint32(l0)+68)=i+3
am= *_i32(a,uint32(l0)+44)
Fn3912(m,am,l1,45)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
*_i32(a,uint32(l0))=3143
b=l1+1
goto a
n: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
o: *_i32(a,uint32(l0)+124)=2
b=l2
goto a
g:A= *_i32(a,uint32(l0)+72)
n= *_i32(a,uint32(l0)+68)
if uint32(A)<uint32(n+1){goto p
}
D=60
p=n
q: *_u8(a,uint32(p))=uint8(D)
*_i32(a,uint32(l0))=3145
E=1
*_i32(a,uint32(l0)+68)=p+E
b=l1+E
goto a
e:v= *_i32(a,uint32(l0)+72)
j= *_i32(a,uint32(l0)+68)
if uint32(v)<uint32(j+1){goto r
}
y=45
l=j
s: *_u8(a,uint32(l))=uint8(y)
*_i32(a,uint32(l0))=3146
z=1
*_i32(a,uint32(l0)+68)=l+z
b=l1+z
goto a
r:k= *_i32(a,uint32(l0)+64)
w=v-k+4097
f=Fn4328(m,k,w)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
*_i32(a,uint32(l0)+64)=f
if f==0{goto o
}
*_i32(a,uint32(l0)+72)=f+w
x=f+(j-k)
*_i32(a,uint32(l0)+68)=x
Q=int32(*_u8(a,uint32(l1)))
y=Q
l=x
goto s
b:return 0
p:o= *_i32(a,uint32(l0)+64)
B=A-o+4097
g=Fn4328(m,o,B)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l0)+64)=g
if g==0{goto n
}
*_i32(a,uint32(l0)+72)=g+B
C=g+(n-o)
*_i32(a,uint32(l0)+68)=C
S=int32(*_u8(a,uint32(l1)))
D=S
p=C
goto q
k:U= *_i32(a,uint32(l0)+44)
V= *_i32(a,uint32(l0)+80)
Fn3912(m,U,V,15)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
d= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(d)+40)=2
F= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(d)+16)=F
G= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(d)+20)=G
X= *_i32(a,uint32(l0)+80)
*_i32(a,uint32(d)+4)=X
if G==F{c=d
goto c
}
Y=int32(*_u8(a,uint32(l0)+120))
if Y&16==0{goto t
}
q=d
u:ab=int32(*_u8(a,uint32(q)+44))
if ab&1!=0{goto v
}
H=q
w:ae= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l0)+8)
r=m.T0[af].(func(*base.Module,int32,int32,int32)int32)(m,l0,H,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0)+32)=r
if r!=0{c=r
goto c
}
ah= *_i32(a,uint32(l0)+124)
if ah!=0{K=l2
goto i
}
*_i32(a,uint32(l0)+124)=1
b=l2
goto a
c:e=0
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
ai= *_i32(a,uint32(l0)+64)
*_i32(a,uint32(l0)+68)=ai
b=l2
goto a
t:Fn4163(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(l0)+32)
q=aa
goto u
v:Fn4164(m,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
ad= *_i32(a,uint32(l0)+32)
H=ad
goto w
l:t= *_i32(a,uint32(l0)+64)
J=I-t+4099
h=Fn4328(m,t,J)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
*_i32(a,uint32(l0)+64)=h
if h==0{goto j
}
*_i32(a,uint32(l0)+72)=h+J
i=h+(s-t)
goto m
}
func Fn4360(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var f,g,b,l,i,z,Q,R,S,A,B,C,q,c,n,r int32
var j,D,o,E,T,U,V,W,X,F,Y,Z,G,aa,ab,H int32
var ac,ad,s,ae,k,af,I,ag,ah,ai,t,J,u,h,v,d int32
var aj,ak,w,x,K,L,al,N,am,O,P,y,an,p,e int32
f=0
g= *_i32(a,uint32(l4))
if uint32(g)<uint32(l5){goto o
}
p:e=0
a:return e
o:b=g
l=f
q:i=int32(*_u8(a,uint32(b)))
if i!=92{goto r
}
z=1
Q= *_i32(a,uint32(l1)+8)
if Q!=z{c=b
n=l
r=z
goto d
}
s:if l6!=0{goto t
}
u:switch i-37{case 0:goto v
default:e=f
goto a
case 9:A=b
goto f
}
d:if uint32(n-3)<4294967294{e=f
goto a
}
j= *_i32(a,uint32(l2))
if uint32(j)<uint32(g){goto w
}
x:if n!=2{goto b
}
s= *_i32(a,uint32(l1)+60)
ae= *_i32(a,uint32(l1)+8)
if ae!=7{goto g
}
if s!=1{goto g
}
k= *_i32(a,uint32(l1)+52)
af= *_i32(a,uint32(l1)+56)
if uint32(af)<3{t=k
J=0
goto h
}
I=0
ag=int32(*_u8(a,uint32(k)+1))
if 25<uint32((ag&223-65)&255){u=I
h=k
goto e
}
ah=int32(*_u8(a,uint32(k)+2))
if ah!=58{u=I
h=k
goto e
}
b:if r==0{goto y
}
x=int32(*_u8(a,uint32(c)))
if x!=35{goto z
}
A: *_i32(a,uint32(l4))=c-1
p=c
i: *_i32(a,uint32(l2))=p
*_i32(a,uint32(l3))=p
goto p
j:c=b
n=l
r=1
goto d
B:c=q
n=C
r=0
goto d
r:if i!=47{goto s
}
goto j
t:if base.B2i32(i==63)|base.B2i32(i==35)!=0{goto j
}
goto u
f:B=1
C=l+B
q=A+B
if uint32(q)<uint32(l5){b=q
l=C
goto q
}
goto B
v:if uint32(l5)<uint32(b+3){e=f
goto a
}
R=int32(*_u8(a,uint32(b)+1))
if R!=50{e=f
goto a
}
S=int32(*_u8(a,uint32(b)+2))
if S|32!=101{e=f
goto a
}
A=b+2
goto f
w:D=l1+52
o=j^ -1+g
E= *_i32(a,uint32(l1)+84)
T= *_i32(a,uint32(l1)+52)
if T==0{goto C
}
W=Fn3792(m,D,E,o+2)
a=m.M
X=m.ExcPending
if X!=0{goto c
}
F=W
D:if F==0{goto E
}
Y= *_i32(a,uint32(l1)+52)
Z= *_i32(a,uint32(l1)+56)
G=Y+Z
aa=47
*_u8(a,uint32(G))=uint8(aa)
if o==0{goto k
}
if o==0{goto k
}
base.MemoryCopy(m,G+1,j,o)
k:ab= *_i32(a,uint32(l1)+56)
H=ab+(g-j)
*_i32(a,uint32(l1)+56)=H
ac= *_i32(a,uint32(l1)+52)
ad=0
*_u8(a,uint32(ac+H))=uint8(ad)
goto x
C:U=Fn3788(m,D,E,g-j)
a=m.M
V=m.ExcPending
if V==0{F=U
goto D
}
c:return 0
E:return 2
e: *_i32(a,uint32(l1)+60)=u
v= *_i32(a,uint32(l1)+56)
if v==0{goto F
}
d=v+h-1
G:aj=int32(*_u8(a,uint32(d)))
if aj!=47{goto H
}
ak=0
*_u8(a,uint32(d))=uint8(ak)
w=d
l: *_i32(a,uint32(l1)+56)=w-h
goto b
h:if t==0{goto b
}
u=J
h=t
goto e
g:if s==0{goto b
}
ai= *_i32(a,uint32(l1)+52)
t=ai
J=s-1
goto h
F:w=v+h
goto l
H:if uint32(h)<uint32(d){d=d-1
goto G
}
w=d
goto l
y: *_i32(a,uint32(l4))=l5-1
p=l5
goto i
m: *_i32(a,uint32(l4))=c
p=c+1
goto i
I:K= *_i32(a,uint32(l0)+8)
if K!=0{P=K
goto n
}
L=Fn4329(m,1,16)
a=m.M
al=m.ExcPending
if al!=0{goto c
}
*_i32(a,uint32(l0)+8)=L
N=Fn3783(m,L)
a=m.M
am=m.ExcPending
if am!=0{goto c
}
if N!=0{e=N
goto a
}
O= *_i32(a,uint32(l0)+8)
if O!=0{P=O
goto n
}
return 2
z:if x==92{goto I
}
if x!=63{goto m
}
goto A
n:y=Fn3744(m,P)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
if y!=0{*_i64(a,uint32(y)+4)=94489280512
*_i32(a,uint32(y))=c
goto m
}
return 2
}
func Fn4730(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{b:=m.M
var p,u,h,g,d,a,e,i,v,j,w,q,r,B,x,k int32
var y,z,f,A,l,C,s,c,n,t,o int32
p= *(*int32)(unsafe.Add(b,uint32(l0)))
u= *(*int32)(unsafe.Add(b,uint32(l1)))
h=p+u
if u==0{goto c
}
if l3==0{goto c
}
g=l2
d=p
h:a=d+1
e=int32(*(*int8)(unsafe.Add(b,uint32(d))))
i=e&255
if 0<=e{goto i
}
if uint32(e)<=4294967233{f=a
goto b
}
if uint32(e)<=4294967263{goto j
}
if uint32(e)<=4294967279{goto k
}
if 4294967284<uint32(e){f=a
goto b
}
if h-a<3{goto l
}
k=int32(*(*uint8)(unsafe.Add(b,uint32(d)+1)))
if k&192!=128{f=a
goto b
}
y=int32(*(*uint8)(unsafe.Add(b,uint32(d)+3)))
z=int32(*(*uint8)(unsafe.Add(b,uint32(d)+2)))
if base.B2i32(e== -16)&base.B2i32(uint32(k)<144)!=0{f=a
goto b
}
if base.B2i32(e== -12)&base.B2i32(144<=uint32(k))!=0{f=a
goto b
}
if z&192!=128{goto d
}
if y&192==128{goto m
}
f=d+3
b: *(*int32)(unsafe.Add(b,uint32(g)))= -1
c=f
a:n=g+4
if uint32(h)<=uint32(c){t=n
o=c
goto e
}
if uint32(n)<uint32(l2+l3<<2){g=n
d=c
goto h
}
t=n
o=c
e: *(*int32)(unsafe.Add(b,uint32(l0)))=o
*(*int32)(unsafe.Add(b,uint32(l1)))=h-o
return(t-l2)>>2
c:t=l2
o=p
goto e
i: *(*int32)(unsafe.Add(b,uint32(g)))=i
c=a
goto a
d: *(*int32)(unsafe.Add(b,uint32(g)))= -1
c=d+2
goto a
l: *(*int32)(unsafe.Add(b,uint32(g)))= -1
if uint32(h)<=uint32(a){c=a
goto a
}
A=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if base.B2i32(e== -16)&base.B2i32(143<uint32(A))!=0{goto f
}
if e&-5!= -16{goto f
}
if base.B2i32(e== -12)&base.B2i32(uint32(A&255)<144)==0{c=a
goto a
}
f:l=a
n:C=int32(*(*int8)(unsafe.Add(b,uint32(l))))
if-65<C{c=l
goto a
}
s=l+1
if uint32(s)<uint32(h){l=s
goto n
}
c=s
goto a
m: *(*int32)(unsafe.Add(b,uint32(g)))=z<<6&4032|y&63|(k<<12&258048|i<<18&1835008)
c=d+4
goto a
j:if uint32(h)<=uint32(a){f=a
goto b
}
v=int32(*(*uint8)(unsafe.Add(b,uint32(a))))
if v&192!=128{f=a
goto b
}
*(*int32)(unsafe.Add(b,uint32(g)))=v&63|i<<6&1984
c=d+2
goto a
k:if 2<=h-a{goto o
}
*(*int32)(unsafe.Add(b,uint32(g)))= -1
if uint32(h)<=uint32(a){c=a
goto a
}
q=int32(*(*int8)(unsafe.Add(b,uint32(a))))
switch i-224{case 0:goto p
default:case 13:goto q
}
if-65<q{c=a
goto a
}
g:r=d+2
if uint32(h)<=uint32(r){c=r
goto a
}
B=int32(*(*int8)(unsafe.Add(b,uint32(d)+2)))
if B< -64{goto r
}
x=r
s:c=x
goto a
o:j=int32(*(*uint8)(unsafe.Add(b,uint32(d)+1)))
if j&192!=128{f=a
goto b
}
w=int32(*(*uint8)(unsafe.Add(b,uint32(d)+2)))
if base.B2i32(e== -32)&base.B2i32(uint32(j)<160)!=0{f=a
goto b
}
if base.B2i32(e== -19)&base.B2i32(160<=uint32(j))!=0{f=a
goto b
}
if w&192!=128{goto d
}
*(*int32)(unsafe.Add(b,uint32(g)))=w&63|(j<<6&4032|i<<12&61440)
c=d+3
goto a
q:if q< -96{goto g
}
c=a
goto a
p:if q&-32== -96{goto g
}
c=a
goto a
r:x=d+3
goto s
}
func Fn5817(m*base.Module,l0 int32,l1 int32){a:=m.M
var K,b,L,N,r,O,P,c,e,Q,R,S,i,T,U,V int32
var f,W,X,Y,Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak int32
var al,am,an,ao,ap,aq,ar,as,at,au,av,s,aw,d,j,ax int32
var t,k,u,g,h,v,ay,az,w,l,x,n,o,p,aA,y int32
var z,A,B,aB,aC,C,aD,aE,aF,aG,aH,aI,aJ,aK,aL,D int32
var aM,E,aN,aO,F,aP,G,aQ,H,aR,aS,aT,aU,aV,aW,I int32
var aX,aY,aZ,a0,a1,a2,a3,a4 int32
var J,a5,a6,q,a7 int64
_,_,_,_,_,_,_,_,_,_,_,_=R,U,aa,ad,ah,al,at,aI,aV,aY,a3,a5
K=m.G0
b=K-48
m.G0=b
L= *_i32(a,uint32(l0)+28)
if L!=0{goto i
}
r= *_i32(a,uint32(l0)+16)
O= *_i32(a,uint32(r)+20)
P= *_i32(a,uint32(O))
c=r-P
e= *_i32(a,uint32(c))
if e==0{goto j
}
i=int32(*_u16(a,uint32(e)+122))
if i&8!=0{goto k
}
f= *_i32(a,uint32(e)+16)
if f&61440==0{goto l
}
W=int32(*(*uint8)(unsafe.Add(a,_consts[28])))
if W!=1{goto d
}
X= *_i32(a,uint32(e)+104)
Y=int32(*_u8(a,uint32(X)+268))
if Y&128!=0{goto d
}
Z= *(*int32)(unsafe.Add(a,_consts[29]))
aa=Fn11991(m,Z,0,8543993,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
b:m.G0=b+48
return
i:Fn11501(m)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
j:Q= *(*int32)(unsafe.Add(a,_consts[29]))
R=Fn11991(m,Q,0,8521345,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
k:T= *(*int32)(unsafe.Add(a,_consts[29]))
U=Fn11991(m,T,0,8738948,0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
l: *_i32(a,uint32(l1)+8)=3
goto b
d:if i&4!=0{goto m
}
if f&4096==0{goto e
}
af=int32(*(*uint8)(unsafe.Add(a,_consts[30])))
if af&1!=0{goto e
}
ag= *(*int32)(unsafe.Add(a,_consts[29]))
ah=Fn11991(m,ag,0,9066301,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
m:ac= *(*int32)(unsafe.Add(a,_consts[29]))
ad=Fn11991(m,ac,0,8946784,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
e:if f&8192==0{goto f
}
aj=int32(*(*uint8)(unsafe.Add(a,_consts[31])))
if aj&1!=0{goto f
}
ak= *(*int32)(unsafe.Add(a,_consts[29]))
al=Fn11991(m,ak,0,9066440,0)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
f:if i&256!=0{goto n
}
y=e
z=f
o:A=z&61440
if A!=4096{goto p
}
B=8692068
q:aB=Fn5897(m,y,b+44,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if aB!=0{goto r
}
D= *_i32(a,uint32(c))
aM= *_i32(a,uint32(D)+16)
*_i32(a,uint32(D)+20)=aM
E= *_i32(a,uint32(c))
aN= *_i32(a,uint32(E)+16)
*_i32(a,uint32(E)+16)=aN& -61441
aO= *_i32(a,uint32(c))
F= *_i32(a,uint32(aO)+104)
aP=int32(*_u16(a,uint32(F)+268))
G=2
aQ=aP|G
*_u16(a,uint32(F)+268)=uint16(aQ)
H= *_i32(a,uint32(c))
aR=int32(*_u16(a,uint32(H)+122))
aS=aR|G
*_u16(a,uint32(H)+122)=uint16(aS)
aT= *_i32(a,uint32(c))
aU= *_i32(a,uint32(aT)+104)
aV=Fn5833(m,aU,b+44)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
I= *_i32(a,uint32(b)+44)
if I!=0{goto s
}
*_i32(a,uint32(l1)+8)=3
goto b
n:an= *_i32(a,uint32(e)+104)
*_i32(a,uint32(b)+44)=an
ao=Fn5895(m,b+44)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao== -1{goto t
}
av= *_i32(a,uint32(b)+44)
s=av+40
aw= *_i32(a,uint32(c))
d= *_i32(a,uint32(aw)+48)
J= *_i64(a,uint32(d)+8)
if J==0{goto u
}
q=J
v:j= *_i32(a,uint32(s)+16)
ax= *_i32(a,uint32(s)+12)
t= *_i32(a,uint32(j+(ax|base.I32_wrap_i64(q))<<2))
if t== -1{goto w
}
k=t+j
u= *_i32(a,uint32(k)+24)
if u==d{n=k
goto g
}
g=k
h=u
x:a7= *_i64(a,uint32(g)+16)
if a7!=q{goto c
}
if h==0{goto c
}
v= *_i32(a,uint32(h)+16)
ay= *_i32(a,uint32(d)+16)
if v!=ay{goto c
}
az=Fn37983(m,h+20,d+20,v)
a=m.M
if az==0{n=g
goto g
}
c:w= *_i32(a,uint32(g)+12)
if w== -1{goto y
}
l=w+j
x= *_i32(a,uint32(l)+24)
if x!=d{g=l
h=x
goto x
}
n=l
g:o=n
h:p= *_i32(a,uint32(o))
*_i32(a,uint32(c))=p
aA= *_i32(a,uint32(p)+16)
y=p
z=aA
goto o
t:aq= *_i32(a,uint32(b)+44)
ar= *_i32(a,uint32(aq))
*_i32(a,uint32(b)+32)=ar
as= *(*int32)(unsafe.Add(a,_consts[32]))
at=Fn11991(m,as,0,8889906,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
u:a5=Fn13772(m,d)
a=m.M
a6= *_i64(a,uint32(d)+8)
q=a6
goto v
w:o=0
goto h
y:o=0
goto h
z:a2= *(*int32)(unsafe.Add(a,_consts[29]))
a3=Fn11991(m,a2,0,8919658,0)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto b
p:if A!=8192{goto z
}
B=9402912
goto q
r:C= *_i32(a,uint32(c))
aD= *_i32(a,uint32(C)+104)
aE= *_i32(a,uint32(aD))
aF= *_i32(a,uint32(C)+48)
*_i32(a,uint32(b)+16)=B
*_i32(a,uint32(b)+20)=aF
*_i32(a,uint32(b)+24)=aE
aG= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+28)=aG
aH= *(*int32)(unsafe.Add(a,_consts[29]))
aI=Fn11991(m,aH,0,8633132,b+16)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *_i32(a,uint32(b)+44)
Fn11415(m,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto b
s: *_i32(a,uint32(b))=I
aX= *(*int32)(unsafe.Add(a,_consts[32]))
aY=Fn11991(m,aX,0,8635152,b)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(b)+44)
Fn11415(m,a0)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
goto b
goto b
}
func Fn5870(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aK,f,c,h,aL,v,aM,aN,aO,T,U,w,x,V,aP,W int32
var aQ,X,y,Y,z,aR,aS,Z,aT,A,d,aU,g,aV,B,aW int32
var aX,o,l,aa,C,i,aY,aZ,ab,a0,ac,ad,ae,a1,a2,D int32
var a3,a4,a5,af,a6,p,ag,a7,e,E,ah,F,k,G,n,ai int32
var H,aj,ak,q,r,al,am,a8,an,I,a9,ao,J,ap,s,t int32
var aq,ba,bb,ar,K,as,L,u,at,au,bc,bd,be,bf,bg,av int32
var bh,bi,aw,bj,bk,bl,bm,ax,N,j,bn,bo,ay,bp,az,aA int32
var aB,bq,br,aC,aD,b,bs,aE int32
var O,aF,bt,P,aG,bu,Q,aH,aI,bv,bw,R,bx,by,S,aJ int64
var bz int64
_=bv
aK=m.G0
f=aK-160
m.G0=f
c= -1
h=Fn5868(m,l0,l4,l1,8685424,l2|2)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if h!=0{goto i
}
aE=c
j:m.G0=f+160
return aE
b:return 0
i:v= *_i32(a,uint32(h))
if v==0{b=c
goto a
}
aM= *_i32(a,uint32(h)+12)
if aM==0{b=c
goto a
}
aN= *_i32(a,uint32(h)+20)
if aN==0{b=c
goto a
}
aO= *_i32(a,uint32(v)+16)
if aO!=4{b=c
goto a
}
T=v+20
U=8683553
if T==U{goto k
}
w=T
x=U
V=4
l:aP=int32(*_u8(a,uint32(w)))
W=int32(*_u8(a,uint32(aP)+uint32(_consts[33])))
aQ=int32(*_u8(a,uint32(x)))
X=int32(*_u8(a,uint32(aQ)+uint32(_consts[33])))
if W==X{goto m
}
z=W-X
f:if z!=0{b=c
goto a
}
Fn5844(m)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
aS= *_i32(a,uint32(h)+20)
Z= *_i32(a,uint32(h)+12)
aT= *_i32(a,uint32(Z)+16)
A=0
d=Fn5892(m,Z+20,aT,A,A,A)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
if d==0{b=c
goto a
}
g=aS+21
aV=int32(*_u8(a,uint32(g)))
if aV==0{goto n
}
aX=int32(*_u8(a,uint32(d)+48))
if aX&8!=0{b=c
goto a
}
o=d+40
l=Fn37997(m,g)
a=m.M
aa=Fn13251(m,o,g,l)
a=m.M
if aa!=0{goto o
}
a2=Fn13251(m,d+96,g,l)
a=m.M
if a2!=0{goto p
}
a4=int32(*_u8(a,uint32(d)+160))
if a4&8!=0{b=c
goto a
}
a5= *_i32(a,uint32(d)+176)
if a5==0{b=c
goto a
}
af= *_i32(a,uint32(d)+172)
if af==0{b=c
goto a
}
a6= *_i32(a,uint32(d)+168)
p=a6+24
ag=af<<5
q:a7=int32(*_u8(a,uint32(p-16)))
if a7==0{goto c
}
e= *_i32(a,uint32(p))
E= *_i32(a,uint32(e)+16)
if uint32(l)<=uint32(E){goto c
}
if E==0{goto r
}
ah=int32(*_u8(a,uint32(e+20)))
if ah==0{goto s
}
F=e+21
k=g
G=E-1
n=ah
t:ai=int32(*_u8(a,uint32(k)))
if n!=ai{q=k
r=n
goto d
}
if ai==0{q=k
r=n
goto d
}
if G==0{q=k
r=n
goto d
}
H=1
aj=k+H
ak=int32(*_u8(a,uint32(F)))
if ak!=0{F=F+H
k=aj
G=G-H
n=ak
goto t
}
q=aj
r=0
d:al=q
am=r
u:a8=int32(*_u8(a,uint32(al)))
an=am-a8
v:if an!=0{goto c
}
aI= *_i64(a,uint32(e)+8)
if aI==0{goto w
}
R=aI
x:I= *_i32(a,uint32(o)+16)
a9= *_i32(a,uint32(o)+12)
ao= *_i32(a,uint32(I+(a9|base.I32_wrap_i64(R))<<2))
if ao== -1{goto y
}
J=ao+I
ap= *_i32(a,uint32(J)+24)
if ap==e{L=J
goto g
}
s=J
t=ap
z:bx= *_i64(a,uint32(s)+16)
if bx!=R{goto e
}
if t==0{goto e
}
aq= *_i32(a,uint32(t)+16)
ba= *_i32(a,uint32(e)+16)
if aq!=ba{goto e
}
bb=Fn37983(m,t+20,e+20,aq)
a=m.M
if bb==0{L=s
goto g
}
e:ar= *_i32(a,uint32(s)+12)
if ar== -1{goto A
}
K=ar+I
as= *_i32(a,uint32(K)+24)
if as!=e{s=K
t=as
goto z
}
L=K
g:u=L
h:if u==0{b=c
goto a
}
at= *_i32(a,uint32(u))
au= *_i32(a,uint32(at)+100)
if au==0{b=c
goto a
}
bc=int32(*_u8(a,uint32(at)+122))
if bc&16==0{b=c
goto a
}
bd= *_i32(a,uint32(e)+16)
*_i32(a,uint32(f))=au
*_i32(a,uint32(f)+4)=g+bd
be=Fn13850(m,f+156,4096,8606821,f)
a=m.M
bf=m.ExcPending
if bf!=0{goto b
}
bg= *_i32(a,uint32(f)+156)
av=0
bh=Fn11238(m,bg,av,f+8,av)
a=m.M
bi=m.ExcPending
if bi!=0{goto b
}
aw= *_i32(a,uint32(f)+156)
if bh==0{goto B
}
Fn11415(m,aw)
a=m.M
br=m.ExcPending
if br!=0{goto b
}
c:aC=32
aD=ag-aC
if aD!=0{p=p+aC
ag=aD
goto q
}
b=c
a:Fn9400(m,h)
a=m.M
bs=m.ExcPending
if bs!=0{goto b
}
aE=b
goto j
k:z=0
goto f
C:z=0
goto f
m:y=1
Y=V-y
if Y!=0{w=w+y
x=x+y
V=Y
goto l
}
goto C
n:B=0
base.MemoryFill(m,l3,B,int32(144))
*_i32(a,uint32(l3)+24)=16895
O=int64(*_u32(a,uint32(d)+212))
*_i64(a,uint32(l3)+88)=O
*_i64(a,uint32(l3)+104)=O
*_i64(a,uint32(l3)+72)=O
aW=int32(*_u8(a,uint32(d)+268))
if aW&4==B{goto D
}
E:aF= -1
*_i64(a,uint32(l3)+40)=aF
*_i64(a,uint32(l3)+16)=1
*_i64(a,uint32(l3)+64)=aF
*_i32(a,uint32(l3)+56)= -1
*_i64(a,uint32(l3))=12
b=B
goto a
D: *_i32(a,uint32(l3)+24)=16749
goto E
o:C=0
i= *_i32(a,uint32(aa))
base.MemoryFill(m,l3,C,int32(144))
aY=int32(*_u8(a,uint32(i)+122))
if aY&8==C{goto F
}
a0= *_i32(a,uint32(i)+16)
ac=a0&511|16384
*_i32(a,uint32(l3)+24)=ac
ad=ac
ae=i+4
G:P=int64(*_u32(a,uint32(ae)))
*_i64(a,uint32(l3)+88)=P
*_i64(a,uint32(l3)+104)=P
*_i64(a,uint32(l3)+72)=P
a1=int32(*_u8(a,uint32(d)+268))
if a1&4==0{goto H
}
I:aG= -1
*_i64(a,uint32(l3)+40)=aG
*_i64(a,uint32(l3)+16)=1
*_i64(a,uint32(l3))=12
bu=int64(*_u16(a,uint32(i)+120))
*_i64(a,uint32(l3)+8)=bu
*_i64(a,uint32(l3)+64)=aG
*_i32(a,uint32(l3)+56)= -1
b=C
goto a
F:bt=int64(*_u32(a,uint32(i)))
*_i64(a,uint32(l3)+48)=bt
aZ= *_i32(a,uint32(i)+16)
ab=aZ&511|32768
*_i32(a,uint32(l3)+24)=ab
ad=ab
ae=i+4
goto G
H: *_i32(a,uint32(l3)+24)=ad&65389
goto I
p:D=0
base.MemoryFill(m,l3,D,int32(144))
*_i32(a,uint32(l3)+24)=16895
Q=int64(*_u32(a,uint32(d)+212))
*_i64(a,uint32(l3)+88)=Q
*_i64(a,uint32(l3)+104)=Q
*_i64(a,uint32(l3)+72)=Q
a3=int32(*_u8(a,uint32(d)+268))
if a3&4==D{goto J
}
K:aH= -1
*_i64(a,uint32(l3)+40)=aH
*_i64(a,uint32(l3)+16)=1
*_i64(a,uint32(l3)+64)=aH
*_i32(a,uint32(l3)+56)= -1
*_i64(a,uint32(l3))=12
b=D
goto a
J: *_i32(a,uint32(l3)+24)=16749
goto K
r:an=0
goto v
s:al=g
am=0
goto u
w:bv=Fn13772(m,e)
a=m.M
bw= *_i64(a,uint32(e)+8)
R=bw
goto x
y:u=0
goto h
A:u=0
goto h
B:bj=Fn5890(m,d,aw,be,g,l)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
bl= *_i32(a,uint32(f)+156)
Fn11415(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if bj!=0{b=c
goto a
}
ax=Fn13251(m,o,g,l)
a=m.M
if ax==0{b=c
goto a
}
N=0
j= *_i32(a,uint32(ax))
base.MemoryFill(m,l3,N,int32(144))
bn=int32(*_u8(a,uint32(j)+122))
if bn&8==N{goto L
}
bp= *_i32(a,uint32(j)+16)
az=bp&511|16384
*_i32(a,uint32(l3)+24)=az
aA=az
aB=j+4
M:S=int64(*_u32(a,uint32(aB)))
*_i64(a,uint32(l3)+88)=S
*_i64(a,uint32(l3)+104)=S
*_i64(a,uint32(l3)+72)=S
bq=int32(*_u8(a,uint32(d)+268))
if bq&4==0{goto N
}
O:aJ= -1
*_i64(a,uint32(l3)+40)=aJ
*_i64(a,uint32(l3)+16)=1
*_i64(a,uint32(l3))=12
bz=int64(*_u16(a,uint32(j)+120))
*_i64(a,uint32(l3)+8)=bz
*_i64(a,uint32(l3)+64)=aJ
*_i32(a,uint32(l3)+56)= -1
b=N
goto a
L:by=int64(*_u32(a,uint32(j)))
*_i64(a,uint32(l3)+48)=by
bo= *_i32(a,uint32(j)+16)
ay=bo&511|32768
*_i32(a,uint32(l3)+24)=ay
aA=ay
aB=j+4
goto M
N: *_i32(a,uint32(l3)+24)=aA&65389
goto O
}
func Fn6047(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,aD,b,t,aE,V,F,W,u,aF,l,aG,aH,aI,y,aJ int32
var aK,aL,aM,aN,aO,aP,aQ,aR,z,aS,G,aT,aU,aV,X,H int32
var Y,j,aW,n,aX,aY,aZ,A,a0,a1,a2,a3,a4,a5,a6,a7 int32
var a8,B,a9,I,ba,bb,J,o,c,bc,Z,K,L,bd,be,aa int32
var ab,bf,ac,bg,N,bh,bi,ad,bj,ae,af,ag,bk,bl,bm,bn int32
var ah,h,p,k,C,ai,aj,bo,f,ak,bp,q,bq,br,bs,v int32
var bt,bu,bv,bw,al,bx,am,by,bz,bA,bB,bC,an,bD,bE,ao int32
var bF,O,D,bG,g,ap,bH,r,bI,bJ,bK,w,bL,bM,bN,bO int32
var aq,bP,ar,bQ,bR,bS,bT,bU,E,as,bV,P,Q,R,i,at int32
var bW,s,bX,bY,bZ,x,b0,b1,b2,b3,au,b4,av,b5,b6,b7 int32
var b8,b9,aw,ax,ca,cb,ay,cc,S,T,d,cd,ce,cf,az,cg int32
var aA,ch,ci,aB,aC,cj,ck,e int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aH,aK,aN,aQ,aU,aY,a1,a4,a7,bb,br,bu,by,bB,bJ,bM
_,_,_,_,_,_,_=bQ,bT,bY,b1,b5,b8,cj
U=0
aD=m.G0
b=aD-16
m.G0=b
t=Fn37997(m,l0)
a=m.M
if l1==U{goto i
}
j:aE=int32(*_u8(a,uint32(l0)))
switch aE-35{case 0:goto k
case 1:goto l
default:}
m:J=Fn38006(m,l0,9362338)
a=m.M
if J!=0{goto n
}
bm=Fn13708(m,l0,t)
a=m.M
bn=m.ExcPending
if bn!=0{goto b
}
ah=l0
h=0
p=U
k=t
C=bm
o:ai= *(*int32)(unsafe.Add(a,_consts[34]))
if 5<uint32(ai){d=0
goto c
}
aj=int32(1)<<(uint(ai)%32)
if aj&3==0{goto p
}
bo= *(*int32)(unsafe.Add(a,_consts[35]))
if h!=0{goto q
}
f=bo
r:ak=b+12
bp=m.G0
q=bp-16
m.G0=q
bq=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if bq&1==0{goto s
}
t:v=f+32
u:bt=Fn13335(m,f,v)
a=m.M
if bt!=3{goto v
}
w:bB=27996132
bC= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bC+1
an=0
x:m.G0=q+16
if an==0{goto e
}
*(*int32)(unsafe.Add(a,_consts[36]))=40
bD= *_i32(a,uint32(b)+12)
bE= *_i32(a,uint32(bD)+8)
ao=bE+20
bF=Fn37997(m,ao)
a=m.M
O=bF+1
D=Fn38022(m,O)
a=m.M
if D==0{goto f
}
if O==0{goto f
}
base.MemoryCopy(m,D,ao,O)
f:if D!=0{d=D
goto c
}
e:bG= *(*int32)(unsafe.Add(a,_consts[37]))
if h!=0{goto y
}
g=bG
z:ap=b+12
bH=m.G0
r=bH-16
m.G0=r
bI=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if bI&1==0{goto A
}
B:w=g+32
C:bL=Fn13335(m,g,w)
a=m.M
if bL!=3{goto D
}
E:bT=27996132
bU= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bU+1
E=0
F:m.G0=r+16
if E!=0{goto G
}
R=0
H:if R|h!=0{d=R
goto c
}
I:i= *(*int32)(unsafe.Add(a,_consts[38]))
at=b+12
bW=m.G0
s=bW-16
m.G0=s
bX=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if bX&1==0{goto J
}
K:x=i+32
L:b0=Fn13335(m,i,x)
a=m.M
if b0!=3{goto M
}
N:b8=27996132
b9= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=b9+1
aw=0
O:m.G0=s+16
if aw==0{goto P
}
ax=0
*(*int32)(unsafe.Add(a,_consts[36]))=ax
ca= *_i32(a,uint32(b)+12)
cb= *_i32(a,uint32(ca)+4)
ay=cb+20
cc=Fn37997(m,ay)
a=m.M
S=cc+1
T=Fn38022(m,S)
a=m.M
if T==ax{goto g
}
if S==0{goto g
}
base.MemoryCopy(m,T,ay,S)
g:d=T
c:Fn11415(m,C)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
if p==0{goto d
}
ce=int32(*_u8(a,uint32(p)+4))
if ce&64!=0{goto d
}
cf= *_i32(a,uint32(p))
az=cf-1
*_i32(a,uint32(p))=az
if az!=0{goto d
}
Fn11415(m,p)
a=m.M
cg=m.ExcPending
if cg!=0{goto b
}
d:if h==0{goto Q
}
if d==0{goto R
}
aA= *_i32(a,uint32(h)+4)
ch= *_i32(a,uint32(aA)+16)
ci=Fn37997(m,d)
a=m.M
aB=ch+ci+3
aC=Fn38022(m,aB)
a=m.M
*_i32(a,uint32(b)+4)=d
*_i32(a,uint32(b))=aA+20
cj=Fn11088(m,aC,aB,8609520,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto b
}
Fn38023(m,d)
a=m.M
e=aC
a:m.G0=b+16
return e
i: *(*int32)(unsafe.Add(a,_consts[34]))=0
goto j
k:aV=int32(*_u8(a,uint32(l0)+1))
if aV==91{goto m
}
X=0
H=1
Y=t-H
j= *(*int32)(unsafe.Add(a,_consts[39]))
aW=m.G0
n=aW-16
m.G0=n
aX=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if aX&H==X{goto S
}
T:A=j+32
U:a0=Fn13335(m,j,A)
a=m.M
if a0!=3{goto V
}
W:a7=27996132
a8= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=a8+1
B=0
X:m.G0=n+16
if B==0{e=X
goto a
}
a9=Fn37997(m,B)
a=m.M
I=Fn38022(m,a9+2)
a=m.M
ba=35
*_u8(a,uint32(I))=uint8(ba)
bb=Fn37985(m,I+1,B)
a=m.M
*(*int32)(unsafe.Add(a,_consts[36]))=61
e=I
goto a
l:V=0
F=1
W=t-F
u=28089216
aF=m.G0
l=aF-16
m.G0=l
aG=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if aG&F==V{goto Y
}
Z:y=28089248
aa:aJ=Fn13335(m,u,y)
a=m.M
if aJ!=3{goto ab
}
ac:aQ=27996132
aR= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=aR+1
z=0
ad:m.G0=l+16
if z==0{e=V
goto a
}
aS=Fn37997(m,z)
a=m.M
G=Fn38022(m,aS+2)
a=m.M
aT=36
*_u8(a,uint32(G))=uint8(aT)
aU=Fn37985(m,G+1,z)
a=m.M
*(*int32)(unsafe.Add(a,_consts[36]))=0
e=G
goto a
Y:Fn13329(m,u,28089248)
a=m.M
aH=27996132
aI= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=aI+1
goto Z
ab:aK=Fn13333(m,u,l+12,l,y)
a=m.M
if W!=0{goto ae
}
af:aN=Fn13331(m,u,y)
a=m.M
aO= *_i32(a,uint32(l)+12)
z=aO+20
goto ad
ag:aP=Fn13331(m,u,y)
a=m.M
if aP!= -1{goto aa
}
goto ac
ae:aL= *_i32(a,uint32(l)+12)
aM=Fn38000(m,aL+20,l0+F,W)
a=m.M
if aM!=0{goto ag
}
goto af
S:Fn13329(m,j,j+32)
a=m.M
aY=27996132
aZ= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=aZ+1
goto T
V:a1=Fn13333(m,j,n+12,n,A)
a=m.M
if Y!=0{goto ah
}
ai:a4=Fn13331(m,j,A)
a=m.M
a5= *_i32(a,uint32(n)+12)
B=a5+20
goto X
aj:a6=Fn13331(m,j,A)
a=m.M
if a6!= -1{goto U
}
goto W
ah:a2= *_i32(a,uint32(n)+12)
a3=Fn38000(m,a2+20,l0+H,Y)
a=m.M
if a3!=0{goto aj
}
goto ai
n:o=J-l0
c=Fn11462(m,(o+28)&-8)
a=m.M
bc=m.ExcPending
if bc!=0{goto b
}
*_i32(a,uint32(c)+16)=o
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
Z=c+20
if o!=0{goto ak
}
al:bf=0
*_u8(a,uint32(Z+o))=uint8(bf)
ac=Fn12028(m,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if ac==0{goto am
}
ae=2
af=J+ae
ag=t-o-ae
bk=Fn13708(m,af,ag)
a=m.M
bl=m.ExcPending
if bl==0{ah=af
h=ac
p=c
k=ag
C=bk
goto o
}
b:return 0
ak:K=l0
L=Z
an:bd=int32(*_u8(a,uint32(K)))
be=int32(*_u8(a,uint32(bd)+uint32(_consts[33])))
*_u8(a,uint32(L))=uint8(be)
aa=1
ab=K+aa
if uint32(ab)<uint32(l0+o){K=ab
L=L+aa
goto an
}
goto al
am:N=0
bh=int32(*_u8(a,uint32(c)+4))
if bh&64!=0{e=N
goto a
}
bi= *_i32(a,uint32(c))
ad=bi-1
*_i32(a,uint32(c))=ad
if ad!=0{e=N
goto a
}
Fn11415(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto b
}
e=N
goto a
p:if aj&12!=0{goto e
}
goto I
q:f=h+48
goto r
s:Fn13329(m,f,f+32)
a=m.M
br=27996132
bs= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bs+1
goto t
v:bu=Fn13333(m,f,q+12,q,v)
a=m.M
if k!=0{goto ao
}
ap:if ak!=0{goto aq
}
ar:by=Fn13331(m,f,v)
a=m.M
bz= *_i32(a,uint32(q)+12)
an=bz+20
goto x
as:bA=Fn13331(m,f,v)
a=m.M
if bA!= -1{goto u
}
goto w
ao:bv= *_i32(a,uint32(q)+12)
bw=Fn38000(m,bv+20,C,k)
a=m.M
if bw!=0{goto as
}
goto ap
aq:al=Fn13336(m,f,v)
a=m.M
if al!=0{goto at
}
am=0
au: *_i32(a,uint32(ak))=am
goto ar
at:bx= *_i32(a,uint32(al))
am=bx
goto au
y:g=h+160
goto z
A:Fn13329(m,g,g+32)
a=m.M
bJ=27996132
bK= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bK+1
goto B
D:bM=Fn13333(m,g,r+12,r,w)
a=m.M
if k!=0{goto av
}
aw:if ap!=0{goto ax
}
ay:bQ=Fn13331(m,g,w)
a=m.M
bR= *_i32(a,uint32(r)+12)
E=bR+20
goto F
az:bS=Fn13331(m,g,w)
a=m.M
if bS!= -1{goto C
}
goto E
av:bN= *_i32(a,uint32(r)+12)
bO=Fn38000(m,bN+20,ah,k)
a=m.M
if bO!=0{goto az
}
goto aw
ax:aq=Fn13336(m,g,w)
a=m.M
if aq!=0{goto aA
}
ar=0
aB: *_i32(a,uint32(ap))=ar
goto ay
aA:bP= *_i32(a,uint32(aq))
ar=bP
goto aB
G:as=0
*(*int32)(unsafe.Add(a,_consts[36]))=as
bV=Fn37997(m,E)
a=m.M
P=bV+1
Q=Fn38022(m,P)
a=m.M
if Q==as{goto h
}
if P==0{goto h
}
base.MemoryCopy(m,Q,E,P)
h:R=Q
goto H
J:Fn13329(m,i,i+32)
a=m.M
bY=27996132
bZ= *(*int32)(unsafe.Add(a,_consts[34]))
*(*int32)(unsafe.Add(a,_consts[34]))=bZ+1
goto K
M:b1=Fn13333(m,i,s+12,s,x)
a=m.M
if k!=0{goto aC
}
aD:if at!=0{goto aE
}
aF:b5=Fn13331(m,i,x)
a=m.M
b6= *_i32(a,uint32(s)+12)
aw=b6+20
goto O
aG:b7=Fn13331(m,i,x)
a=m.M
if b7!= -1{goto L
}
goto N
aC:b2= *_i32(a,uint32(s)+12)
b3=Fn38000(m,b2+20,C,k)
a=m.M
if b3!=0{goto aG
}
goto aD
aE:au=Fn13336(m,i,x)
a=m.M
if au!=0{goto aH
}
av=0
aI: *_i32(a,uint32(at))=av
goto aF
aH:b4= *_i32(a,uint32(au))
av=b4
goto aI
P:d=0
goto c
Q:e=d
goto a
R:e=d
goto a
}
func Fn7035(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,ae,af,e,f,ag,x,ah,y,ai,z,aj,A,ak,al,k int32
var B,am,b,an,C,c,D,l,ao,g,h,ap,E,aq,ar,F int32
var G,as,H,I,J,at,p,q,r,K,au,L,N,s,O,t int32
var P,av,Q,aw,u,R,ax,ay,n,S,v,az,T,U,o,aA int32
var i,j,aB,V,aC,aD,aE,W,X,w,Y,Z,aF,aa,ab,ac int32
var ad,aG,aH,aI,aJ int32
_=aI
d=Fn11492(m,1,12)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(l0)+4))
if af&64!=0{goto d
}
e= *_i32(a,uint32(l0)+16)
f=Fn11413(m,(e+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=644245094401
x=f+20
if e!=0{goto e
}
f:ah=0
*_u8(a,uint32(e+x))=uint8(ah)
y=f
g: *_i32(a,uint32(d))=y
ai= *_i32(a,uint32(l1)+24)
z=Fn11492(m,ai,24)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(d)+4)=z
A= *_i32(a,uint32(l1)+20)
if A!=0{goto h
}
i:ad= *_i32(a,uint32(d))
aG= *_i32(a,uint32(ad)+16)
aH= *(*int32)(unsafe.Add(a,_consts[40]))
aI=Fn13514(m,ad+20,aG,d,aH)
a=m.M
aJ=m.ExcPending
if aJ==0{return
}
a:return
d:y=l0
goto g
e:base.MemoryCopy(m,x,l0+20,e)
goto f
h:ak= *_i32(a,uint32(l1)+8)
al= *_i32(a,uint32(l1)+16)
k=al
B=A
j:am=int32(*_u8(a,uint32(k)+8))
if am==0{goto b
}
b= *_i32(a,uint32(k))
an=int32(*_u16(a,uint32(b)+36))
if an!=0{goto b
}
C= *_i32(a,uint32(d)+8)
c=z+C*24
D= *_i32(a,uint32(b))
l= *_i32(a,uint32(D)+8)
ao=int32(*_u8(a,uint32(l)+4))
if ao&64!=0{goto k
}
g= *_i32(a,uint32(l)+16)
h=Fn11413(m,(g+28)&-8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=644245094401
E=h+20
if g!=0{goto l
}
m:aq=0
*_u8(a,uint32(g+E))=uint8(aq)
ar= *_i32(a,uint32(b))
F=h
G=ar
n: *_i32(a,uint32(c))=F
as= *_i32(a,uint32(G)+12)
*_u16(a,uint32(c)+4)=uint16(as)
H=b+8
I= *_i32(a,uint32(H)+8)
*_i32(a,uint32(c)+12)=I
J=Fn11413(m,I<<2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
p= *_i32(a,uint32(H))
*_i32(a,uint32(b+32))=p
if p!=0{goto o
}
q=0
p:if q!=0{goto q
}
r: *_i32(a,uint32(c)+8)=J
P= *_i32(a,uint32(b)+40)
if P==0{goto c
}
av= *_i32(a,uint32(P)+24)
Q=Fn11492(m,av,8)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
*_i32(a,uint32(c)+16)=Q
u= *_i32(a,uint32(b)+40)
R= *_i32(a,uint32(u)+20)
if R==0{goto c
}
ax= *_i32(a,uint32(u)+8)
ay= *_i32(a,uint32(u)+16)
n=ay
S=R
v=Q
s:az=int32(*_u8(a,uint32(n+8)))
if az!=0{goto t
}
aa=v
u:ab=S-1
if ab!=0{n=n+(32-ax<<2&16)
S=ab
v=aa
goto s
}
c: *_i32(a,uint32(d)+8)=C+1
b:ac=B-1
if ac!=0{k=k+(32-ak<<2&16)
B=ac
goto j
}
goto i
k:F=l
G=D
goto n
l:base.MemoryCopy(m,E,l+20,g)
goto m
o:q=p+8
goto p
q:r=J
K=q
v:au= *_i32(a,uint32(K))
*_i32(a,uint32(r))=au
L=b+32
N= *_i32(a,uint32(L))
if N==0{goto w
}
s= *_i32(a,uint32(N))
*_i32(a,uint32(L))=s
if s!=0{goto x
}
O=0
y:t=O
z:if t!=0{r=r+4
K=t
goto v
}
goto r
w:t=0
goto z
x:O=s+8
goto y
t:T= *_i32(a,uint32(n))
U= *_i32(a,uint32(T))
o= *_i32(a,uint32(U)+8)
aA=int32(*_u8(a,uint32(o)+4))
if aA&64!=0{goto A
}
i= *_i32(a,uint32(o)+16)
j=Fn11413(m,(i+28)&-8)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(j)+16)=i
*_i64(a,uint32(j)+8)=0
*_i64(a,uint32(j))=644245094401
V=j+20
if i!=0{goto B
}
C:aC=0
*_u8(a,uint32(i+V))=uint8(aC)
aD= *_i32(a,uint32(c)+16)
aE= *_i32(a,uint32(T))
W=j
X=aE
w=aD
D:Y= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c)+20)=Y+1
Z=w+Y<<3
*_i32(a,uint32(Z))=W
aF= *_i32(a,uint32(X)+12)
*_u16(a,uint32(Z)+4)=uint16(aF)
aa=w
goto u
A:W=o
X=U
w=v
goto D
B:base.MemoryCopy(m,V,o+20,i)
goto C
}
func Fn7375(m*base.Module,l0 int32,l1 int32){a:=m.M
var S,T,U,b,V,W,X,w,Y,Z,aa,ab,ac,ad,ae,af int32
var x,n,e,f,ag,y,ah,ai,aj,g,ak,z,d,al,A,B int32
var C,o,p,D,am,E,an,F,q,G,r,ao,j,s,H,I int32
var t,J,u,h,i,v,ap,aq,K,L,N,k,l,ar,as,at int32
var O,au,av,P,aw,Q,ax,ay,az,aA,aB,aC,aD,aE,c,aF int32
var aG,aH,aI,aJ,aK,aL,aM,R,aN,aO int32
var aP,aQ int64
_,_,_,_=Z,ad,aD,aJ
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
b=U-320
m.G0=b
*_i32(a,uint32(b)+60)=0
V= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+60
W=Fn11538(m,V,9602934,b+48)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W== -1{goto b
}
w= *_i32(a,uint32(b)+60)
if w==0{goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[41]))
if Y==2{goto l
}
ac=int32(*(*uint8)(unsafe.Add(a,_consts[42])))
if ac!=1{goto d
}
*_i32(a,uint32(b)+32)=8941587
ad=Fn11088(m,b- -64,256,8485267,b+32)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn7365(m,b- -64)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
m: *_i32(a,uint32(l1)+8)=2
b:m.G0=b+320
return
k:base.Wasm_trap_unreachable()
for{}
a:return
d:x= *(*int32)(unsafe.Add(a,_consts[43]))
if x==0{goto e
}
n= *_i32(a,uint32(x))
if n==0{goto e
}
e=Fn37997(m,n)
a=m.M
f=Fn11462(m,(e+28)&-8)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
y=f+20
if e!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=f
ah=0
*_u8(a,uint32(y+e))=uint8(ah)
ai= *_i32(a,uint32(b)+60)
g=ai
p:if g==0{goto b
}
ak= *(*int32)(unsafe.Add(a,_consts[44]))
z= *_i32(a,uint32(ak)+140)
d= *_i32(a,uint32(z)+16)
al= *_i32(a,uint32(g)+16)
if d==al{goto q
}
j=g
r:s= -128
s:H= *_i32(a,uint32(s)+uint32(_consts[45]))
if H!=0{goto t
}
u:O=s+4
if O!=0{s=O
goto s
}
*_i32(a,uint32(b))=j
Fn10898(m,0,2,9004194,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*_u8(a,uint32(l1)+9))
if av==0{goto f
}
P= *_i32(a,uint32(l1))
aw= *_i32(a,uint32(P))
Q=aw-1
*_i32(a,uint32(P))=Q
if Q!=0{goto f
}
ax= *_i32(a,uint32(l1))
Fn11415(m,ax)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
f: *_i32(a,uint32(l1)+8)=2
goto b
l: *_i32(a,uint32(b)+16)=8941587
Z=Fn11088(m,b- -64,256,8875609,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn7367(m,2,b- -64)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto m
e: *_i32(a,uint32(l1)+8)=6
aj= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(l1))=aj
g=w
goto p
n:base.MemoryCopy(m,y,n,e)
goto o
v:Fn11511(m,1,9594520,0)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
goto b
q:A=20
B=g+A
C=z+A
if B==C{goto w
}
if d==0{goto g
}
o=B
p=C
D=d
x:am=int32(*_u8(a,uint32(o)))
E=int32(*_u8(a,uint32(am)+uint32(_consts[33])))
an=int32(*_u8(a,uint32(p)))
F=int32(*_u8(a,uint32(an)+uint32(_consts[33])))
if E==F{goto y
}
r=E-F
h:if r==0{goto v
}
ao= *_i32(a,uint32(b)+60)
j=ao
goto r
w:r=0
goto h
g:r=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto h
y:q=1
G=D-q
if G!=0{o=o+q
p=p+q
D=G
goto x
}
goto g
z:az= *(*int32)(unsafe.Add(a,_consts[47]))
if az==0{goto A
}
i:aB= *(*int32)(unsafe.Add(a,_consts[43]))
aC= *_i32(a,uint32(aB)+8)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,27996956)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
B: *(*int32)(unsafe.Add(a,_consts[47]))=0
c=Fn11439(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(c)+16)=20
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
aG=0
*_u8(a,uint32(c)+40)=uint8(aG)
aP= *(*int64)(unsafe.Add(a,_consts[48]))
*_i64(a,uint32(c)+20)=aP
aQ= *(*int64)(unsafe.Add(a,_consts[49]))
*_i64(a,uint32(c)+28)=aQ
aH= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(c)+36)=aH
aI= *_i32(a,uint32(b)+60)
aJ=Fn13409(m,c,aI,1,16)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL=int32(*_u8(a,uint32(c)+4))
if aL&64!=0{goto b
}
aM= *_i32(a,uint32(c))
R=aM-1
*_i32(a,uint32(c))=R
if R!=0{goto b
}
Fn11415(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
goto b
t:I= *_i32(a,uint32(H))
t=0
J=int32(*_u8(a,uint32(j+20)))
if J==t{k=I
l=t
goto c
}
u=j+21
h=I
i=J
C:v=int32(*_u8(a,uint32(h)))
if v==0{goto D
}
if i==v{goto j
}
ap=Fn37838(m,i)
a=m.M
aq=Fn37838(m,v)
a=m.M
if ap==aq{goto j
}
k=h
l=i
c:ar=Fn37838(m,l)
a=m.M
as=int32(*_u8(a,uint32(k)))
at=Fn37838(m,as)
a=m.M
if ar-at==0{goto z
}
goto u
E:k=L
l=t
goto c
D:k=h
l=i
goto c
j:K=1
L=h+K
N=int32(*_u8(a,uint32(u)))
if N!=0{u=u+K
h=L
i=N
goto C
}
goto E
A:aA=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if aA&1==0{goto B
}
goto i
goto i
}
func Fn7786(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,w,O,g,P,h,c,Q,R,i,S,x,T,n,o int32
var y,z,A,j,B,k,C,U,p,V,W,X,q,Y,Z,D int32
var aa,ab,e,r,ac,ad,ae,E,af,s,f,F,G,ag,ah,ai int32
var aj,l,ak,al,am,an,H,I,ao,ap,aq,ar,J,K,as,at int32
var au,av,aw,ax,ay,az,aA,aB,t,d,aC,aD,u,L,aE int32
var aF,v int64
N=m.G0
b=N-176
m.G0=b
base.MemoryFill(m,b+48,int32(0),int32(128))
*_i64(a,uint32(b)+40)=0
w= *_i32(a,uint32(l0)+28)
if w&-2!=2{goto i
}
h=l0+48
c= *(*int32)(unsafe.Add(a,_consts[52]))
Q=int32(*_u8(a,uint32(l0)+56))
if Q==8{goto j
}
p=c
k:if p==0{goto l
}
W= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,W+20,0,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:m.G0=b+176
return
i:Fn11502(m,2,3)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
g=0
Fn11503(m,1,g,g,g,g)
a=m.M
P=m.ExcPending
if P==0{goto b
}
a:return
c:q=l0- -64
Y=int32(*_u8(a,uint32(l0)+72))
if Y==6{goto m
}
D=Fn11520(m,q,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if D!=0{e=D
goto g
}
Fn11503(m,9,2,0,4,q)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
j:if c==0{goto c
}
R= *_i32(a,uint32(h))
i= *_i32(a,uint32(R)+16)
if i==c{goto c
}
S=int32(*_u8(a,uint32(c)+16))
if S&1!=0{goto n
}
A=i
o:j= *_i32(a,uint32(A)+8)
B=base.B2i32(j==c)
if j==c{k=B
goto d
}
if j!=0{A=j
goto o
}
k=B
d:C=k
p:if C!=0{goto c
}
U= *(*int32)(unsafe.Add(a,_consts[52]))
p=U
goto k
n:x= *_i32(a,uint32(i)+312)
if x==0{goto q
}
T= *_i32(a,uint32(i)+328)
n=T
o=x-1
r:y= *_i32(a,uint32(n))
z=base.B2i32(y==c)
if y==c{k=z
goto d
}
if o!=0{n=n+4
o=o-1
goto r
}
k=z
goto d
q:C=0
goto p
l:Fn11503(m,9,1,0,18,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
g:if w==2{goto e
}
r=l0+80
ac=int32(*_u8(a,uint32(l0)+88))
if ac==4{goto s
}
ad=Fn11526(m,r,b+40,3)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=0{goto e
}
E=0
Fn11503(m,9,3,E,E,r)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
m:Z= *_i32(a,uint32(q))
e=Z
goto g
e:s= *_i32(a,uint32(h))
f=s-32
F= *_i32(a,uint32(f))
if F<0{goto t
}
v= *_i64(a,uint32(b)+40)
if 65536<=uint64(v){goto u
}
ai= *_i32(a,uint32(s-28))
switch ai-1{case 0:goto v
case 1:goto w
case 2:goto x
default:}
Fn11511(m,1,9374769,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto b
s:aF= *_i64(a,uint32(r))
*_i64(a,uint32(b)+40)=aF
goto e
t:G=0
Fn11514(m,G,1,9049039,G)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
u: *_i32(a,uint32(b))=65535
Fn11511(m,3,8446915,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
f:if t!=0{goto y
}
*_i32(a,uint32(l1)+8)=3
goto b
z:az= *_i32(a,uint32(f))
aA=Fn14020(m,az,b+48,16)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
t=aA
goto f
w:ar=2
*_u16(a,uint32(b)+48)=uint16(ar)
J=base.I32_wrap_i64(v)
K=8
as=(J<<(uint(K)%32)|int32(uint32(J)>>(uint(K)%32)))&65535
*_u16(a,uint32(b)+50)=uint16(as)
at=Fn7863(m,b+48,e,f)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{goto A
}
av= *_i32(a,uint32(f))
aw=Fn14020(m,av,b+48,32)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
t=aw
goto f
v:an=1
*_u16(a,uint32(b)+48)=uint16(an)
H=base.I32_wrap_i64(v)
I=8
ao=(H<<(uint(I)%32)|int32(uint32(H)>>(uint(I)%32)))&65535
*_u16(a,uint32(b)+50)=uint16(ao)
ap=Fn7864(m,b+48,e,f)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{goto z
}
*_i32(a,uint32(l1)+8)=2
goto b
x:aj=3
*_u16(a,uint32(b)+48)=uint16(aj)
l= *_i32(a,uint32(e)+16)
if uint32(l)<=107{goto B
}
*_i32(a,uint32(b)+32)=108
Fn11511(m,2,9099411,b+32)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
B:if l!=0{goto C
}
D:ak=Fn14020(m,F,b+48,l+2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
t=ak
goto f
C:base.MemoryCopy(m,b+48|2,e+20,l)
goto D
A: *_i32(a,uint32(l1)+8)=2
goto b
y:d= *(*int32)(unsafe.Add(a,_consts[53]))
*(*int32)(unsafe.Add(a,_consts[54]))=d
*_i32(a,uint32(s-24))=d
if d==6{goto h
}
if d==26{goto h
}
if d<= -10001{goto E
}
aD=Fn37789(m,d)
a=m.M
u=aD
F:if u!=0{goto G
}
L=9844351
H: *_i32(a,uint32(b)+24)=L
*_i32(a,uint32(b)+20)=d
*_i32(a,uint32(b)+16)=8545340
Fn10898(m,0,2,8631619,b+16)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
goto b
E:aC=Fn14059(m,-10000-d)
a=m.M
u=aC
goto F
G:L=u
goto H
}
func Fn7930(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,D,E,F,G,H,I,J,n,K,L int32
var N,d,O,q,j,P,Q,r,s,t,R,c,S,T,u,U int32
var h,f,V,k,W,X,Y,v,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,i,g,ai,l,aj,ak,al,w,am,an,ao,ap,aq,x,ar int32
var o,e,p int64
_,_=L,ap
y=m.G0
b=y-80
m.G0=b
z= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
A=Fn11538(m,z,8543680,b)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto c
}
E= *_i32(a,uint32(b)+44)
if E!=12{goto d
}
H= *_i32(a,uint32(b)+40)
if H!=32{goto e
}
n= *_i32(a,uint32(b)+48)
if uint32(n+41)<=16{goto f
}
d=Fn11462(m,(n+44)&-8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=n+16
*_i32(a,uint32(d)+16)=q
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
j=d+20
P= *_i32(a,uint32(b)+72)
Q= *_i32(a,uint32(b)+76)
o=int64(*_u32(a,uint32(b)+52))
r= *_i32(a,uint32(b)+68)
s= *_i32(a,uint32(b)+64)
e=int64(*_u32(a,uint32(b)+48))
if uint64(e)<4294967280{goto g
}
Fn37036(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=b+80
return
a:return
c:C= *(*int32)(unsafe.Add(a,_consts[55]))
Fn7880(m,C)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
d:F= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,F,3,8840587,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:I= *(*int32)(unsafe.Add(a,_consts[56]))
Fn11514(m,I,4,8838151,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
f:K= *(*int32)(unsafe.Add(a,_consts[56]))
L=Fn11970(m,K,8435638,0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
h:p= *_i64(a,uint32(b)+56)
if base.B2i32(uint64(p)<=uint64(base.I64_extend_i32_u(q)))&base.B2i32(18446744069414584345<uint64(p-4294967271))==0{goto i
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
x=base.I32_wrap_i64(p)
*_i32(a,uint32(d)+16)=x
ar=0
*_u8(a,uint32(x+j))=uint8(ar)
goto b
g:t=b+56
R=m.G0
c=R-336
m.G0=c
Fn37004(m,c+16,r,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn36941(m,c+80,c+16)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u=16
U=m.G0
h=U-u
*_i32(a,uint32(h)+12)=c+u
f=0
j:V= *_i32(a,uint32(h)+12)
k=0
*_u8(a,uint32(V+f))=uint8(k)
W= *_i32(a,uint32(h)+12)
*_u8(a,uint32(W+f+1))=uint8(k)
X= *_i32(a,uint32(h)+12)
*_u8(a,uint32(X+f+2))=uint8(k)
Y= *_i32(a,uint32(h)+12)
*_u8(a,uint32(Y+f+3))=uint8(k)
v=f+4
if 64!=v{f=v
goto j
}
Fn36942(m,c+80,Q,o)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
Fn36942(m,c+80,26713232,(0-o)&15)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn37006(m,j,P,e,r,1,s)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn36942(m,c+80,j,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn36942(m,c+80,26713232,(0-e)&15)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i64(a,uint32(c)+8)=o
Fn36942(m,c+80,c+8,8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i64(a,uint32(c)+8)=e
Fn36942(m,c+80,c+8,8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn36943(m,c+80,j+base.I32_wrap_i64(e))
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=m.G0
i=ah-16
*_i32(a,uint32(i)+12)=c+80
g=0
k:ai= *_i32(a,uint32(i)+12)
l=0
*_u8(a,uint32(ai+g))=uint8(l)
aj= *_i32(a,uint32(i)+12)
*_u8(a,uint32(aj+g+1))=uint8(l)
ak= *_i32(a,uint32(i)+12)
*_u8(a,uint32(ak+g+2))=uint8(l)
al= *_i32(a,uint32(i)+12)
*_u8(a,uint32(al+g+3))=uint8(l)
w=g+4
if 256!=w{g=w
goto k
}
m.G0=c+336
if t!=0{goto l
}
m:goto h
l: *_i64(a,uint32(t))=e+16
goto m
i:Fn11415(m,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[56]))
ap=Fn11970(m,ao,8435638,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
goto b
}
func Fn8802(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,o,S,y,T,s,U,z,A,V,B,p,W,X,C,t int32
var Y,e,c,D,Z,aa,b,ab,ac,E,j,f,d,u,g,F int32
var G,ad,ae,v,w,q,H,k,af,I,h,J,ag,ah,ai,K int32
var aj,ak,al,am,l,an,ao,i,ap,L,aq,ar,n,r,as,N int32
var O,P,Q,R,at int32
x=0
o=1
S= *_i32(a,uint32(l0)+28)
if S!=o{goto j
}
s=l0+48
U=int32(*_u8(a,uint32(l0)+56))
if U!=6{goto k
}
B= *_i32(a,uint32(s))
if B!=0{p=B
goto c
}
t=0
l:Y=m.G0
e=Y-32
m.G0=e
c= *_i32(a,uint32(t)+16)
D= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(D-3)<uint32(c){goto m
}
b=Fn11465(m,4,c,24)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=39
*_u8(a,uint32(b)+20)=uint8(ac)
*_i64(a,uint32(b)+8)=0
*_i64(a,uint32(b))=94489280513
E=2
*_i32(a,uint32(b)+16)=c<<(uint(E)%32)|E
j=b+20
if c!=0{goto n
}
k=o
o:af=39
*_u16(a,uint32(k+j))=uint16(af)
I=1
h=k+I
J= *(*int32)(unsafe.Add(a,_consts[57]))
if uint32(J+I)<uint32(h){goto p
}
if uint64(base.I64_extend_i32_u(c)<<2|3-base.I64_extend_i32_u(h))<4097{goto q
}
al=int32(*_u8(a,uint32(b)+4))
if al&64!=0{goto d
}
am= *_i32(a,uint32(b))
if am!=1{goto d
}
l=Fn11467(m,b,1,h,24)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i64(a,uint32(l)+8)=0
*_i32(a,uint32(l)+16)=h
ao= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=ao& -513
n=l
b: *_i32(a,uint32(n)+16)=h
r=n
e:m.G0=e+32
*_i32(a,uint32(l1))=r
as= *_i32(a,uint32(r)+4)
if as&64!=0{goto r
}
N=262
s: *_i32(a,uint32(l1)+8)=N
return
f:Fn11503(m,Q,R,0,O,P)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
return
j:y=1
Fn11502(m,y,y)
a=m.M
T=m.ExcPending
if T==0{O=0
P=x
Q=o
R=x
goto f
}
a:return
g:O=16
P=s
Q=9
R=C
goto f
c:W= *_i32(a,uint32(p)+16)
X=Fn37997(m,p+20)
a=m.M
if W==X{t=p
goto l
}
C=1
goto g
k:z=1
A=Fn11520(m,s,z)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if A==0{C=z
goto g
}
p=A
goto c
m: *_i32(a,uint32(e))=D
Fn13880(m,8581297,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *(*int32)(unsafe.Add(a,_consts[46]))
r=aa
goto e
n:f=0
d=o
t:u=f+(t+20)
g=Fn37901(m,0,u,c-f)
a=m.M
if g<0{w=f
q=d
goto h
}
if 2<=uint32(g){goto u
}
F=int32(*_u8(a,uint32(u)))
if F==39{goto v
}
v=d
w: *_u8(a,uint32(v+j))=uint8(F)
w=f
q=v+1
h:H=w+1
if uint32(H)<uint32(c){f=H
d=q
goto t
}
k=q
goto o
u:if g!=0{goto x
}
y:w=f+g-1
q=d+g
goto h
x:base.MemoryCopy(m,d+j,u,g)
goto y
v:G=d+j
ad=23591
*_u16(a,uint32(G))=uint16(ad)
ae=39
*_u8(a,uint32(G+2))=uint8(ae)
v=d+3
goto w
p: *_i32(a,uint32(e)+16)=J
Fn13880(m,8581240,e+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=int32(*_u8(a,uint32(b)+4))
if ah&64!=0{goto i
}
ai= *_i32(a,uint32(b))
K=ai-1
*_i32(a,uint32(b))=K
if K!=0{goto i
}
Fn11415(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i:ak= *(*int32)(unsafe.Add(a,_consts[46]))
r=ak
goto e
q:n=b
goto b
d:i=Fn11462(m,(k+29)&-8)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(i)+16)=h
*_i64(a,uint32(i)+8)=0
*_i64(a,uint32(i))=94489280513
L=k+2
if L!=0{goto z
}
A:aq=int32(*_u8(a,uint32(b)+4))
if aq&64!=0{n=i
goto b
}
ar= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ar-1
n=i
goto b
z:base.MemoryCopy(m,i+20,j,L)
goto A
r:N=6
goto s
}
func Fn9293(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aG,b,t,aH,A,aI,aJ,aK,Y,aL,Z,aa,aM,aN,u,v int32
var w,aO,B,aP,aQ,aR,ab,aS,ac,ad,aT,aU,h,i,aV,aW int32
var aX,aY,p,aZ,ae,q,C,x,j,c,a0,a1,af,D,ag,ah int32
var ai,a2,aj,a3,E,r,a4,F,G,H,ak,al,am,I,an,J int32
var ao,K,a5,d,ap,e,L,f,aq,ar,as,k,N,y,a6,l int32
var at,a7,a8,au,a9,av,O,P,Q,R,aw,ba,S,ax,T,g int32
var s,bb,bc,ay,az,bd,be,aA,n,U,V,o,aB,aC,bf,W int32
var bg int32
var aD,bh,z,aE,aF,X int64
aG=m.G0
b=aG-48
m.G0=b
t= *_i32(a,uint32(l1))
aH=int32(*_u8(a,uint32(l1)+8))
if aH==6{u=l1
v=t
goto e
}
*_i32(a,uint32(b)+32)=t
A= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(b)+40)=A
aI= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(b)+36)=aI
if A&65280!=0{goto j
}
Y=A
k:if Y&255==6{goto l
}
Z=b+32
aa=Fn11532(m,Z,1)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aa!=0{u=Z
v=aa
goto e
}
Fn11508(m,1,4,b+32)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aB=b+32
aC=l2
m:Fn13803(m,aB)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
W=aC
n:if b+16==W{goto o
}
h:m.G0=b+48
return
e:w= *_i32(a,uint32(l2))
aO=int32(*_u8(a,uint32(l2)+8))
if aO==6{h=l2
i=w
goto f
}
*_i32(a,uint32(b)+16)=w
B= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(b)+24)=B
aP= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(b)+20)=aP
if B&65280!=0{goto p
}
ab=B
q:if ab&255==6{goto r
}
ac=b+16
ad=Fn11532(m,ac,2)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ad!=0{h=ac
i=ad
goto f
}
Fn11508(m,2,4,b+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
o=b+16
c:if u!=b+32{W=o
goto n
}
aB=u
aC=o
goto m
j:aJ= *_i32(a,uint32(t))
*_i32(a,uint32(t))=aJ+1
aK=int32(*_u8(a,uint32(b)+40))
Y=aK
goto k
l:aL= *_i32(a,uint32(b)+32)
u=b+32
v=aL
goto e
a:return
f:aV=int32(*_u8(a,uint32(l3)+8))
if aV==4{goto s
}
aW=Fn11527(m,l3,b+8,3)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if aW==0{goto t
}
bh= *_i64(a,uint32(b)+8)
z=bh
u:p= *_i32(a,uint32(v)+16)
aE=base.I64_extend_i32_u(p)
if z<0{goto v
}
X=z
w:if uint64(X)<=uint64(aE){goto x
}
y:Fn11511(m,3,9526658,0)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
o=h
goto c
p:aQ= *_i32(a,uint32(w))
*_i32(a,uint32(w))=aQ+1
aR=int32(*_u8(a,uint32(b)+24))
ab=aR
goto q
r:aS= *_i32(a,uint32(b)+16)
h=b+16
i=aS
goto f
s:aD= *_i64(a,uint32(l3))
*_i64(a,uint32(b)+8)=aD
z=aD
goto u
t:Fn11508(m,3,0,l3)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
o=h
goto c
x:ae=20
q=i+ae
C=v+ae
x=base.I32_wrap_i64(X)
j=C+x
c= *_i32(a,uint32(i)+16)
switch c{case 0:V=j
goto g
case 1:goto z
default:}
af=p-x
if uint32(af)<uint32(c){goto d
}
D=p+C
if base.B2i32(8<uint32(c))&base.B2i32(1024<=uint32(af))==0{goto A
}
K=0
a5=m.G0
d=a5-1024
m.G0=d
ap=c-1
if uint32(D-j)<=uint32(ap){goto B
}
e=c+1
L= -1024
C:f=d+L
*_i32(a,uint32(f+1052))=e
*_i32(a,uint32(f+1048))=e
*_i32(a,uint32(f+1044))=e
*_i32(a,uint32(f+1040))=e
*_i32(a,uint32(f+1036))=e
*_i32(a,uint32(f+1032))=e
*_i32(a,uint32(f+1028))=e
*_i32(a,uint32(f+1024))=e
aq=L+32
if aq!=0{L=aq
goto C
}
ar=3
as=c&ar
if uint32(ar)<=uint32(ap){goto D
}
P=K
E:Q=c-P
R=q+P
aw=as
F:ba=int32(*_u8(a,uint32(R)))
*_i32(a,uint32(d+ba<<2))=Q
S=1
ax=aw-S
if ax!=0{Q=Q-S
R=R+S
aw=ax
goto F
}
G:T=D-c
if uint32(T)<uint32(j){goto H
}
g=j
I:s=0
J:bb=int32(*_u8(a,uint32(q+s)))
bc=int32(*_u8(a,uint32(g+s)))
if bb!=bc{goto K
}
ay=s+1
if c!=ay{s=ay
goto J
}
n=g
b:m.G0=d+1024
U=n
L:if U!=0{V=U
goto g
}
d: *_i32(a,uint32(l0)+8)=2
o=h
goto c
v:aF=z+aE
if aF<0{goto y
}
X=aF
goto w
g: *_i32(a,uint32(l0)+8)=4
*_i64(a,uint32(l0))=base.I64_extend_i32_s(V-C)
o=h
goto c
z:a0=int32(*_i8(a,uint32(q)))
a1=Fn37982(m,j,a0,p-x)
a=m.M
U=a1
goto L
A:if p-c<x{goto d
}
ag=c-2
ah=D-c
ai=1
a2=int32(*_i8(a,uint32(i)+20))
aj=c-ai
a3=int32(*_u8(a,uint32(q+aj)))
E=j
M:r=Fn37982(m,E,a2,ah+ai-E)
a=m.M
if r==0{goto d
}
a4=int32(*_u8(a,uint32(r+aj)))
if a4==a3{goto N
}
O:ao=r+1
if uint32(ao)<=uint32(ah){E=ao
goto M
}
goto d
N:F=0
if ag==F{J=F
goto i
}
G=i+21
H=r+1
ak=ag
P:al=int32(*_u8(a,uint32(G)))
am=int32(*_u8(a,uint32(H)))
if al==am{goto Q
}
J=al-am
i:if J==0{V=r
goto g
}
goto O
Q:I=1
an=ak-I
if an!=0{G=G+I
H=H+I
ak=an
goto P
}
J=F
goto i
B:n=K
goto b
D:k=c
N=K
R:y=q+N
a6=int32(*_u8(a,uint32(y)))
l=2
*_i32(a,uint32(d+a6<<(uint(l)%32)))=k
at=1
a7=int32(*_u8(a,uint32(y+at)))
*_i32(a,uint32(d+a7<<(uint(l)%32)))=k-at
a8=int32(*_u8(a,uint32(y+l)))
*_i32(a,uint32(d+a8<<(uint(l)%32)))=k-l
au=3
a9=int32(*_u8(a,uint32(y+au)))
*_i32(a,uint32(d+a9<<(uint(l)%32)))=k-au
av=4
O=N+av
if c&-4!=O{k=k-av
N=O
goto R
}
if as==0{goto G
}
P=O
goto E
H:n=0
goto b
S:n=az
goto b
K:if c==s{goto T
}
az=0
if g==T{n=az
goto b
}
bd=int32(*_u8(a,uint32(g+c)))
be= *_i32(a,uint32(d+bd<<2))
aA=g+be
if uint32(aA)<=uint32(T){g=aA
goto I
}
goto S
T:n=g
goto b
o:Fn13803(m,W)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto h
goto h
}
func Fn9414(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,p,w,Y,q,Z,x,y,aa,z,h,ab,ac,A,B,C int32
var D,E,F,ad,e,G,H,I,ae,af,ag,i,J,K,ah,r int32
var s,f,ai,aj,ak,al,am,an,t,L,ao,ap,c,N,aq,g int32
var O,P,ar,b,as,Q,d,R,S,at,au,T,u,v,U,av int32
var aw,ax,V,ay,az,aA,aB,aC,W,aD,aE,X,j,k,l,n int32
var aF int32
_,_=ak,aD
o=0
p= *_i32(a,uint32(l0)+28)
if uint32(p-4)<=4294967292{goto j
}
q=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z!=6{goto k
}
z= *_i32(a,uint32(q))
if z!=0{h=z
goto d
}
A=0
l:B=1
if p==B{goto m
}
C=int32(*_u8(a,uint32(l0)+72))
if C==3{e=B
goto e
}
D=2
if C!=D{goto n
}
e=0
e:if p!=3{i=e
goto c
}
G=l0+80
H=9
I=int32(*_u8(a,uint32(l0)+88))
if I!=H{goto o
}
ae= *(*int32)(unsafe.Add(a,_consts[58]))
af=Fn13505(m,G,8450230,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
r=af
s=e
f:f=Fn11241(m,A+20,8685424,776,0,r)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if f==0{goto p
}
aj=int32(*_u8(a,uint32(f)+72))
if aj!=7{goto q
}
am=Fn13254(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=am
t= *_i32(a,uint32(f)+64)
L= *_i32(a,uint32(t)+20)
if L!=0{goto r
}
s:aD=Fn11207(m,f,3)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
return
b:Fn11503(m,l,k,0,n,j)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return
j:w=1
Fn11502(m,w,3)
a=m.M
Y=m.ExcPending
if Y==0{j=o
k=o
l=w
n=o
goto b
}
a:return
g:j=q
k=X
l=9
n=16
goto b
d:ab= *_i32(a,uint32(h)+16)
ac=Fn37997(m,h+20)
a=m.M
if ab==ac{A=h
goto l
}
X=1
goto g
k:x=1
y=Fn11520(m,q,x)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if y!=0{h=y
goto d
}
X=x
goto g
c:J= *(*int32)(unsafe.Add(a,_consts[59]))
if J!=0{r=J
s=i
goto f
}
K=Fn11243(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[59]))=K
r=K
s=i
goto f
m:i=0
goto c
n:E=l0- -64
F=Fn11523(m,E,2)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if F!=2{e=base.B2i32(F!=0)
goto e
}
j=E
k=2
l=9
n=D
goto b
o:if I==1{i=e
goto c
}
j=G
k=3
l=H
n=15
goto b
p: *_i32(a,uint32(l1)+8)=2
return
q:ak=Fn11207(m,f,3)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
r:ao= *_i32(a,uint32(t)+8)
ap= *_i32(a,uint32(t)+16)
c=ap
N=L
t:aq=int32(*_u8(a,uint32(c)+8))
if aq!=6{goto h
}
g= *_i32(a,uint32(c))
if s==0{goto i
}
O=58
P=Fn37989(m,g+20,O)
a=m.M
ar=int32(*_u8(a,uint32(P)))
if ar==O{goto u
}
b=0
v:if b==0{goto i
}
as=int32(*_u8(a,uint32(b)))
Q=0
*_u8(a,uint32(b))=uint8(Q)
d=Q
w:R=int32(*_u8(a,uint32(d+(b+1))))
if base.B2i32(5<=uint32(R-9))&base.B2i32(R!=32)==0{goto x
}
S=d+b+1
at= *_i32(a,uint32(l1))
au= *_i32(a,uint32(c))
T=au+20
u=Fn13251(m,at,T,b-T)
a=m.M
if u==0{goto y
}
Fn13650(m,u)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
V= *_i32(a,uint32(c))
ay= *_i32(a,uint32(V)+16)
Fn11572(m,u,S,ay+V-b-d+19)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
z: *_u8(a,uint32(b))=uint8(as)
h:W=N-1
if W!=0{c=c+(32-ao<<2&16)
N=W
goto t
}
goto s
i:aA=int32(*_u8(a,uint32(g)+4))
if aA&64==0{goto A
}
B:Fn11570(m,l1,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto h
u:b=P
goto v
x:d=d+1
goto w
y:v= *_i32(a,uint32(c))
U=v+20
av= *_i32(a,uint32(v)+16)
Fn11556(m,l1,U,b-U,S,av+v-b-d+19)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto z
A:aB= *_i32(a,uint32(g))
*_i32(a,uint32(g))=aB+1
goto B
}
func Fn10074(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,ag,b,ah,ai,aj,ak,C,al,s,am,D,E,F,t,e int32
var u,g,G,v,H,I,o,p,J,K,an,ao,ap,aq,ar,as int32
var h,f,at,L,au,N,av,aw,O,i,ax,P,ay,j,Q,az int32
var R,aA,w,d,x,aB,S,T,U,y,z,V,aC,W,aD,X int32
var A,Y,B,aE,aF,Z,aa,ab,k,aG,l,ac,aH,ad,aI,aJ int32
var q,n,ae,aK,af,aL,aM,c int32
r=0
ag=m.G0
b=ag-112
m.G0=b
*_i32(a,uint32(b)+108)=r
ah= *_i32(a,uint32(l1)+28)
ai= *_i32(a,uint32(l1)+36)
*_i32(a,uint32(b)+100)=ai
*_i32(a,uint32(b)+96)=ah+20
Fn9927(m,2,10,r,9479371,b+96)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak= *_i32(a,uint32(l1)+44)
if ak!=0{goto g
}
*_i32(a,uint32(b)+84)=l3
s=l2+20
*_i32(a,uint32(b)+80)=s
Fn9927(m,2,10,0,9479407,b+80)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
D= *_i32(a,uint32(l1)+28)
E=9439239
F=int32(*_u8(a,uint32(D+20)))
if F==0{goto h
}
t=D+21
e=E
u=6
g=F
i:G=int32(*_u8(a,uint32(e)))
if g!=G{o=e
p=g
goto c
}
if G==0{o=e
p=g
goto c
}
if u==0{o=e
p=g
goto c
}
v=1
H=e+v
I=int32(*_u8(a,uint32(t)))
if I!=0{t=t+v
e=H
u=u-v
g=I
goto i
}
o=H
p=0
c:J=o
K=p
j:an=int32(*_u8(a,uint32(J)))
if K-an!=0{goto d
}
ao=Fn10053(m,l2,b+108)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao==0{goto d
}
*_i32(a,uint32(b)+64)=s
aq= *_i32(a,uint32(b)+108)
*_i32(a,uint32(b)+68)=aq+20
Fn9927(m,2,10,0,9454097,b- -64)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(b)+108)
N=as
k:av= *_i32(a,uint32(l1)+28)
aw= *_i32(a,uint32(l1)+36)
O=20
*_i32(a,uint32(b)+56)=N+O
*_i32(a,uint32(b)+52)=aw
*_i32(a,uint32(b)+48)=av+O
*_i32(a,uint32(b)+60)=l3
i=0
Fn9927(m,2,10,i,9509411,b+48)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
P= *_i32(a,uint32(l1)+36)
if l3!=P{goto l
}
w= *_i32(a,uint32(b)+108)
d= *_i32(a,uint32(w)+16)
x= *_i32(a,uint32(l1)+28)
aB= *_i32(a,uint32(x)+16)
if d==aB{goto m
}
Z=w
aa=x
n:ab=20
*_i32(a,uint32(b)+20)=aa+ab
*_i32(a,uint32(b)+16)=Z+ab
k=0
Fn9927(m,2,10,k,9497941,b+16)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
l= *_i32(a,uint32(b)+108)
ac= *_i32(a,uint32(l)+4)
if ac&64!=0{c=k
goto b
}
aH= *_i32(a,uint32(l))
ad=aH-1
*_i32(a,uint32(l))=ad
if ad!=0{c=k
goto b
}
if ac&128==0{goto o
}
Fn38023(m,l)
a=m.M
c=k
b:m.G0=b+112
return c
a:return 0
g:C=0
Fn9927(m,2,10,C,9478525,C)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=r
goto b
d:h= *_i32(a,uint32(l2)+16)
f=Fn11462(m,(h+28)&-8)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_i32(a,uint32(f)+16)=h
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
L=f+20
if h!=0{goto p
}
q:au=0
*_u8(a,uint32(L+h))=uint8(au)
*_i32(a,uint32(b)+108)=f
N=f
goto k
h:J=E
K=0
goto j
p:base.MemoryCopy(m,L,s,h)
goto q
l: *_i32(a,uint32(b)+36)=P
*_i32(a,uint32(b)+32)=l3
Fn9927(m,2,10,0,9507568,b+32)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
j= *_i32(a,uint32(b)+108)
Q= *_i32(a,uint32(j)+4)
if Q&64!=0{c=i
goto b
}
az= *_i32(a,uint32(j))
R=az-1
*_i32(a,uint32(j))=R
if R!=0{c=i
goto b
}
if Q&128!=0{goto r
}
Fn11415(m,j)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
c=i
goto b
r:Fn38023(m,j)
a=m.M
c=i
goto b
o:Fn11415(m,l)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
c=k
goto b
s:aI= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(b))=aI+20
Fn9927(m,2,10,0,9498042,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
q=1
n= *_i32(a,uint32(b)+108)
ae= *_i32(a,uint32(n)+4)
if ae&64!=0{c=q
goto b
}
aK= *_i32(a,uint32(n))
af=aK-1
*_i32(a,uint32(n))=af
if af!=0{c=q
goto b
}
if ae&128!=0{goto t
}
Fn11415(m,n)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
c=q
goto b
m:S=20
T=x+S
U=w+S
if T==U{goto u
}
if d==0{goto e
}
y=T
z=U
V=d
v:aC=int32(*_u8(a,uint32(y)))
W=int32(*_u8(a,uint32(aC)+uint32(_consts[33])))
aD=int32(*_u8(a,uint32(z)))
X=int32(*_u8(a,uint32(aD)+uint32(_consts[33])))
if W==X{goto w
}
B=W-X
f:if B==0{goto s
}
aE= *_i32(a,uint32(l1)+28)
aF= *_i32(a,uint32(b)+108)
Z=aF
aa=aE
goto n
u:B=0
goto f
e:B=base.B2i32(uint32(d)<uint32(d))-base.B2i32(uint32(d)<uint32(d))
goto f
w:A=1
Y=V-A
if Y!=0{y=y+A
z=z+A
V=Y
goto v
}
goto e
t:Fn38023(m,n)
a=m.M
c=q
goto b
}
func Fn11907(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var S,d,T,i,U,g,B,j,V,C,W,e,X,Y,Z,aa int32
var ab,b,h,D,ac,f,ad,ae,af,ag,c,k,ah,E,l,n int32
var o,F,G,H,p,I,q,r,ai,aj,J,ak,al,am,K,an int32
var ao,s,ap,aq,t,ar,u,v,as,L,w,x,y,N,O,P int32
var z,Q,A,at,au,R,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
_,_=av,ax
S=m.G0
d=S-32
m.G0=d
T=int32(*_u16(a,uint32(l1)))
if T!=256{goto b
}
i= *_i32(a,uint32(l1)+8)
U=int32(*_u16(a,uint32(i)))
if U!=64{goto b
}
g=l2
l:B=int32(*_u16(a,uint32(g)))
if 4<=uint32(B-512){goto m
}
az= *_i32(a,uint32(g)+8)
g=az
goto l
n:Fn11863(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=d+32
return
b:aA= *(*int32)(unsafe.Add(a,_consts[60]))
if uint32(d)<=uint32(aA){goto n
}
aB= *(*int32)(unsafe.Add(a,_consts[61]))
Fn11891(m,l0,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn11892(m,aB,l0,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto c
m:if B!=256{goto b
}
j= *_i32(a,uint32(g)+8)
V=int32(*_u16(a,uint32(j)))
if V!=64{goto b
}
C=j+8
W=int32(*_u8(a,uint32(j)+16))
if W==6{goto o
}
Z=Fn13655(m,C)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l1)+8)
b=Z
h=ab
e:D=h+8
ac=int32(*_u8(a,uint32(h)+16))
if ac==6{goto p
}
af=Fn13655(m,D)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=af
f:if b==c{r=1
goto g
}
k= *_i32(a,uint32(b)+16)
ah= *_i32(a,uint32(c)+16)
if k!=ah{r=0
goto g
}
E=20
l=0
if k==l{q=l
goto h
}
n=b+E
o=c+E
F=k
q:G=int32(*_u8(a,uint32(n)))
H=int32(*_u8(a,uint32(o)))
if G==H{goto r
}
q=G-H
h:r=base.B2i32(q==0)
g:ai=int32(*_u8(a,uint32(b)+4))
if ai&64!=0{goto i
}
aj= *_i32(a,uint32(b))
J=aj-1
*_i32(a,uint32(b))=J
if J!=0{goto i
}
Fn11415(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
i:al=int32(*_u8(a,uint32(c)+4))
if al&64!=0{goto j
}
am= *_i32(a,uint32(c))
K=am-1
*_i32(a,uint32(c))=K
if K!=0{goto j
}
Fn11415(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
j:if r==0{goto b
}
ao=int32(*_u16(a,uint32(l1)))
if ao!=256{goto d
}
s= *_i32(a,uint32(l1)+8)
ap=int32(*_u16(a,uint32(s)))
if ap!=64{goto d
}
aq=int32(*_u8(a,uint32(s)+16))
if aq!=6{goto d
}
t= *_i32(a,uint32(s)+8)
ar= *(*int32)(unsafe.Add(a,_consts[44]))
u= *_i32(a,uint32(ar)+88)
if t==u{goto b
}
v= *_i32(a,uint32(t)+16)
as= *_i32(a,uint32(u)+16)
if v!=as{goto d
}
L=20
w=0
if v==w{A=w
goto k
}
x=t+L
y=u+L
N=v
s:O=int32(*_u8(a,uint32(x)))
P=int32(*_u8(a,uint32(y)))
if O==P{goto t
}
A=O-P
k:if A==0{goto b
}
d:at=Fn11893(m,d+8,l1,0)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at== -1{goto u
}
ax=Fn11887(m,l0,31,d+8,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
o:e= *_i32(a,uint32(C))
X=int32(*_u8(a,uint32(e)+4))
if X&64!=0{b=e
h=i
goto e
}
Y= *_i32(a,uint32(e))
*_i32(a,uint32(e))=Y+1
b=e
h=i
goto e
a:return
p:f= *_i32(a,uint32(D))
ad=int32(*_u8(a,uint32(f)+4))
if ad&64!=0{c=f
goto f
}
ae= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ae+1
c=f
goto f
r:p=1
I=F-p
if I!=0{n=n+p
o=o+p
F=I
goto q
}
q=l
goto h
t:z=1
Q=N-z
if Q!=0{x=x+z
y=y+z
N=Q
goto s
}
A=w
goto k
u:R=0
av=Fn11895(m,l0,l1,R,R)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
goto c
}
func Fn11945(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aD,aE,aF,o,H,aG,b,aH,e,I,z,aI,ad,j,aJ,ae int32
var af,k,aK,A,ag,ah,aL,p,aM,aN,aO,aP,aQ,ai,aR,aS int32
var J,B,aT,aj,q,r,K,L,aU,aV,ak,l,c,N,O,aW int32
var aX,al,am,aY,an,aZ,a0,ao,a1,P,a2,a3,C,ap,aq,a4 int32
var Q,s,a5,a6,a7,a8,a9,ba,bb,bc,t,bd,be,bf,bg,bh int32
var g,R,S,u,T,bi,ar,U,as,D,E,at,bj,bk,au,V int32
var av,W,F,f,bl,aw,bm,ax,X,v,bn,bo,bp,bq,br,bs int32
var bt,bu,w,bv,bw,bx,by,bz,h,Y,ay,az,bA,Z,x,bB int32
var bC,bD,bE,bF,bG,bH,bI,y,bJ,bK,bL,bM,bN,i,aa,G int32
var aA,bO,ab,bP,d,aB,bQ,bR,bS,bT,n int32
var aC,bU,bV,ac,bW int64
_=bU
aD=m.G0
aE=m.G4
if aD-aE<65536{goto y
}
aF=m.G0
o=aF-16
m.G0=o
H=int32(*_u8(a,uint32(l0)+20))
aG=base.B2i32(H==92)
if H==92{goto z
}
b=l0+20
A:aH= *_i32(a,uint32(l0)+16)
e=aH-aG
I=0
if e==I{j=I
goto j
}
z=e
B:aI=int32(*_u8(a,uint32(z+(b-1))))
if 58!=aI{goto C
}
j=b+z-1
j:if uint32(j)<=uint32(b){goto k
}
aJ=int32(*_u8(a,uint32(j-1)))
if aJ!=58{goto k
}
ae=b^ -1+j
af=e-ae
k=Fn11462(m,(af+26)&-8)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
A=af-2
*_i32(a,uint32(k)+16)=A
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ag=k+20
if A!=0{goto D
}
E:ah=0
*_u8(a,uint32(A+ag))=uint8(ah)
aL= *(*int32)(unsafe.Add(a,_consts[62]))
p=m.T0[aL].(func(*base.Module,int32,int32,int32)int32)(m,b,ae,ah)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=Fn11944(m,p,k,l1,l2)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=int32(*_u8(a,uint32(p)+4))
if aP&64!=0{goto l
}
aQ= *_i32(a,uint32(p))
ai=aQ-1
*_i32(a,uint32(p))=ai
if ai!=0{goto l
}
Fn11415(m,p)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
l:Fn11415(m,k)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
n=aN
f:m.G0=o+16
return n
y:base.Wasm_trap_unreachable()
for{}
k:J=0
if e==J{q=J
goto m
}
B=e
F:aT=int32(*_u8(a,uint32(B+(b-1))))
if 92!=aT{goto G
}
q=b+B-1
m:if q!=0{goto H
}
S= *(*int32)(unsafe.Add(a,_consts[37]))
if H==92{goto I
}
u=l0
J:if u!=0{goto K
}
ay=Fn13251(m,S,b,e)
a=m.M
if ay!=0{ab=ay
goto h
}
az=Fn11942(m,b,e)
a=m.M
bA=m.ExcPending
if bA!=0{goto a
}
if az!=0{d=az
goto e
}
if e&-2!=4{goto g
}
Z=int32(*_u8(a,uint32(b)))
if e==4{goto L
}
y=0
if Z|32!=102{i=y
goto b
}
bJ=int32(*_u8(a,uint32(b)+1))
if bJ|32!=97{i=y
goto b
}
bK=int32(*_u8(a,uint32(b)+2))
if bK|32!=108{i=y
goto b
}
bL=int32(*_u8(a,uint32(b)+3))
if bL|32!=115{i=y
goto b
}
bM=int32(*_u8(a,uint32(b)+4))
if bM|32!=101{i=y
goto b
}
bN= *(*int32)(unsafe.Add(a,_consts[63]))
i=bN
b:aa=i
n:G=aa
o:if G!=0{d=G
goto e
}
g:if l2&256!=0{goto p
}
*_i32(a,uint32(o))=b
aA=0
Fn13876(m,aA,9585378,o)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
n=aA
goto f
z:b=l0+21
goto A
C:ad=z-1
if ad!=0{z=ad
goto B
}
j=I
goto j
a:return 0
D:base.MemoryCopy(m,ag,j+1,A)
goto E
p:n=0
goto f
e:if l2&256!=0{n=d
goto f
}
aB= *_i32(a,uint32(d)+12)
if aB&20!=4{n=d
goto f
}
*_i32(a,uint32(d)+12)=aB|16
bQ= *_i32(a,uint32(d)+16)
Fn12071(m,d,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS= *_i32(a,uint32(d)+12)
*_i32(a,uint32(d)+12)=bS& -17
bT= *(*int32)(unsafe.Add(a,_consts[55]))
if bT==0{n=d
goto f
}
goto p
h:bP= *_i32(a,uint32(ab))
d=bP
goto e
G:aj=B-1
if aj!=0{B=aj
goto F
}
q=J
goto m
H:r=q-b
K=e-r
L=e+1
if 32769<=uint32(L){goto M
}
ak=o-(e+16)&-16
m.G0=ak
l=ak
N:c=q+1
if r!=0{goto O
}
P:aY=0
*_u8(a,uint32(l+r))=uint8(aY)
an=r+l
aZ=92
*_u8(a,uint32(an))=uint8(aZ)
if K!=0{goto Q
}
R:a0= *(*int32)(unsafe.Add(a,_consts[37]))
ao=Fn13251(m,a0,l,e)
a=m.M
if ao!=0{goto S
}
P=0
T:if 32769<=uint32(L){goto U
}
V:if P!=0{d=P
goto e
}
if l2&2048==0{goto g
}
a3= *(*int32)(unsafe.Add(a,_consts[37]))
C=K-1
ap=Fn13251(m,a3,c,C)
a=m.M
if ap!=0{ab=ap
goto h
}
aq=Fn11942(m,c,C)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if aq!=0{d=aq
goto e
}
if C&-2!=4{goto g
}
Q=int32(*_u8(a,uint32(c)))
if C==4{goto W
}
t=0
if Q|32!=102{g=t
goto c
}
bd=int32(*_u8(a,uint32(c)+1))
if bd|32!=97{g=t
goto c
}
be=int32(*_u8(a,uint32(c)+2))
if be|32!=108{g=t
goto c
}
bf=int32(*_u8(a,uint32(c)+3))
if bf|32!=115{g=t
goto c
}
bg=int32(*_u8(a,uint32(c)+4))
if bg|32!=101{g=t
goto c
}
bh= *(*int32)(unsafe.Add(a,_consts[63]))
g=bh
c:R=g
q:G=R
goto o
M:aU=Fn11462(m,L)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
l=aU
goto N
O:N=b
O=l
X:aW=int32(*_u8(a,uint32(N)))
aX=int32(*_u8(a,uint32(aW)+uint32(_consts[33])))
*_u8(a,uint32(O))=uint8(aX)
al=1
am=N+al
if uint32(am)<uint32(b+r){N=am
O=O+al
goto X
}
goto P
Q:base.MemoryCopy(m,an+1,c,K)
goto R
S:a1= *_i32(a,uint32(ao))
P=a1
goto T
U:Fn11415(m,l)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto V
W:s=0
switch Q-78{case 0,32:goto Y
default:g=s
goto c
case 6,38:}
Z:a9=int32(*_u8(a,uint32(c)+1))
if a9|32!=114{g=s
goto c
}
ba=int32(*_u8(a,uint32(c)+2))
if ba|32!=117{g=s
goto c
}
bb=int32(*_u8(a,uint32(c)+3))
if bb|32!=101{g=s
goto c
}
bc= *(*int32)(unsafe.Add(a,_consts[64]))
R=bc
goto q
Y:a5=int32(*_u8(a,uint32(c)+1))
if a5|32!=117{goto r
}
a6=int32(*_u8(a,uint32(c)+2))
if a6|32!=108{goto r
}
a7=int32(*_u8(a,uint32(c)+3))
if a7|32==108{a8= *(*int32)(unsafe.Add(a,_consts[65]))
R=a8
goto q
}
r:if Q!=84{g=s
goto c
}
goto Z
I:u=0
goto J
K:aC= *_i64(a,uint32(l0)+8)
if aC==0{goto aa
}
ac=aC
ab:T= *_i32(a,uint32(S)+16)
bi= *_i32(a,uint32(S)+12)
ar= *_i32(a,uint32(T+(bi|base.I32_wrap_i64(ac))<<2))
if ar== -1{goto ac
}
U=ar+T
as= *_i32(a,uint32(U)+24)
if as==l0{W=U
goto s
}
D=U
E=as
ad:bW= *_i64(a,uint32(D)+16)
if bW!=ac{goto i
}
if E==0{goto i
}
at= *_i32(a,uint32(E)+16)
bj= *_i32(a,uint32(l0)+16)
if at!=bj{goto i
}
bk=Fn37983(m,E+20,l0+20,at)
a=m.M
if bk==0{W=D
goto s
}
i:au= *_i32(a,uint32(D)+12)
if au== -1{goto ae
}
V=au+T
av= *_i32(a,uint32(V)+24)
if av!=l0{D=V
E=av
goto ad
}
W=V
s:F=W
t:if F!=0{ab=F
goto h
}
f=u+20
bl= *_i32(a,uint32(u)+16)
aw=Fn11942(m,f,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if aw!=0{d=aw
goto e
}
ax= *_i32(a,uint32(u)+16)
if ax&-2!=4{goto g
}
X=int32(*_u8(a,uint32(f)))
if ax==4{goto af
}
w=0
if X|32!=102{h=w
goto d
}
bv=int32(*_u8(a,uint32(f)+1))
if bv|32!=97{h=w
goto d
}
bw=int32(*_u8(a,uint32(f)+2))
if bw|32!=108{h=w
goto d
}
bx=int32(*_u8(a,uint32(f)+3))
if bx|32!=115{h=w
goto d
}
by=int32(*_u8(a,uint32(f)+4))
if by|32!=101{h=w
goto d
}
bz= *(*int32)(unsafe.Add(a,_consts[63]))
h=bz
d:Y=h
u:G=Y
goto o
aa:bU=Fn13772(m,l0)
a=m.M
bV= *_i64(a,uint32(l0)+8)
ac=bV
goto ab
ac:F=0
goto t
ae:F=0
goto t
af:v=0
switch X-78{case 0,32:goto ag
default:h=v
goto d
case 6,38:}
ah:br=int32(*_u8(a,uint32(f)+1))
if br|32!=114{h=v
goto d
}
bs=int32(*_u8(a,uint32(f)+2))
if bs|32!=117{h=v
goto d
}
bt=int32(*_u8(a,uint32(f)+3))
if bt|32!=101{h=v
goto d
}
bu= *(*int32)(unsafe.Add(a,_consts[64]))
Y=bu
goto u
ag:bn=int32(*_u8(a,uint32(f)+1))
if bn|32!=117{goto v
}
bo=int32(*_u8(a,uint32(f)+2))
if bo|32!=108{goto v
}
bp=int32(*_u8(a,uint32(f)+3))
if bp|32==108{bq= *(*int32)(unsafe.Add(a,_consts[65]))
Y=bq
goto u
}
v:if X!=84{h=v
goto d
}
goto ah
L:x=0
switch Z-78{case 0,32:goto ai
default:i=x
goto b
case 6,38:}
w:bF=int32(*_u8(a,uint32(b)+1))
if bF|32!=114{i=x
goto b
}
bG=int32(*_u8(a,uint32(b)+2))
if bG|32!=117{i=x
goto b
}
bH=int32(*_u8(a,uint32(b)+3))
if bH|32!=101{i=x
goto b
}
bI= *(*int32)(unsafe.Add(a,_consts[64]))
aa=bI
goto n
ai:bB=int32(*_u8(a,uint32(b)+1))
if bB|32!=117{goto x
}
bC=int32(*_u8(a,uint32(b)+2))
if bC|32!=108{goto x
}
bD=int32(*_u8(a,uint32(b)+3))
if bD|32==108{bE= *(*int32)(unsafe.Add(a,_consts[65]))
aa=bE
goto n
}
x:if Z!=84{i=x
goto b
}
goto w
goto w
}
func Fn12302(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,h,k,r,s,t,c,l,H,I,J,e,K,u,n,L int32
var N,O,o,P,Q,v,R,w,S,T,U,V,W,f,X,Y int32
var Z,aa,ab,x,ac,ad,b,i,ae,af,ag,ah,ai,y,z,aj int32
var d,ak,al,am,A,an,B,ao,ap,C,aq,j,ar,as,at,D int32
var g,au,av,aw,E,ax,ay,p,az,aA,q,F,aB,aC,aD,aE int32
*_i32(a,uint32(l0))=l1
G= *_i32(a,uint32(l1)+4)
h=l0+G
k=int32(*_u8(a,uint32(h)+8))
if k==7{goto i
}
if k==10{goto j
}
c=h
l=k
k:if l!=8{goto l
}
e= *_i32(a,uint32(c))
K= *_i32(a,uint32(e))
*_i32(a,uint32(e))=K+1
u= *_i32(a,uint32(l1)+32)
n=l0+u
L=int32(*_u8(a,uint32(n)+8))
switch L{case 0:goto m
default:o=n
case 10:goto n
}
g:Fn12278(m,e,0,o,l1,l0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
v=Q-1
*_i32(a,uint32(e))=v
if v!=0{goto b
}
Fn13596(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
b:aE= *_i32(a,uint32(l0))
return aE+56
c:aC=int32(*_u8(a,uint32(l1)+27))
if aC==0{goto b
}
aD= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aD)+8)=1
goto b
d:i= *_i32(a,uint32(b))
ae= *_i32(a,uint32(i))
if uint32(ae)<2{goto h
}
af=Fn13279(m,i)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=af
ah=int32(*_u8(a,uint32(i)+4))
if ah&64!=0{goto h
}
ai= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ai-1
h:y= *_i32(a,uint32(l1)+32)
z=l0+y
aj=int32(*_u8(a,uint32(z)+8))
if aj!=0{j=z
goto e
}
d= *_i32(a,uint32(b))
ak=int32(*_u8(a,uint32(d)+4))
if ak&64!=0{goto o
}
al= *_i32(a,uint32(d))
*_i32(a,uint32(d))=al+1
am= *_i32(a,uint32(l1)+32)
A=am
p:Fn12090(m,A,l0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
B=28089048
ao=int32(*_u8(a,uint32(d)+4))
if ao&64!=0{j=B
goto e
}
ap= *_i32(a,uint32(d))
C=ap-1
*_i32(a,uint32(d))=C
if C!=0{j=B
goto e
}
Fn13315(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
i:b=h
goto d
j:r= *_i32(a,uint32(h))
s=r+8
t=int32(*_u8(a,uint32(r)+16))
if t==7{b=s
goto d
}
c=s
l=t
goto k
q:if uint32(l)<=2{goto r
}
Fn12279(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto c
l:if l!=6{goto q
}
Fn12288(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I=int32(*_u8(a,uint32(l1)+27))
if I&6==0{goto b
}
J= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+J)+8)=0
goto b
a:return 0
n:O= *_i32(a,uint32(n))
o=O+8
goto g
m:Fn12090(m,u,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
o=28089048
goto g
r:if k!=10{goto f
}
w= *_i32(a,uint32(h))
S= *_i32(a,uint32(w)+24)
if S==0{goto f
}
T=Fn12087(m,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto f
}
V=int32(*_u8(a,uint32(l1)+27))
if V&6==0{goto b
}
W= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+W)+8)=0
goto b
f:f=Fn13254(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(c))=f
Y=int32(*_u8(a,uint32(c)+8))
*_i32(a,uint32(c)+8)=775
if Y!=2{b=c
goto d
}
Z= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Z+1
Fn13870(m,8192,9041323,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(f))
x=ab-1
*_i32(a,uint32(f))=x
if x!=0{b=c
goto d
}
Fn13315(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
e:ar= *_i32(a,uint32(b))
as=int32(*_u8(a,uint32(j)+8))
if as==10{goto s
}
D=j
t:g=Fn13301(m,ar,D)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if g==0{goto u
}
aw=int32(*_u8(a,uint32(g)+9))
if aw!=0{goto v
}
w:ay=int32(*_u8(a,uint32(l1)+27))
if ay==0{goto b
}
p= *_i32(a,uint32(g))
az= *_i32(a,uint32(g)+4)
aA= *_i32(a,uint32(l1)+12)
q=l0+aA
F= *_i32(a,uint32(g)+8)
*_i32(a,uint32(q)+8)=F
*_i32(a,uint32(q)+4)=az
*_i32(a,uint32(q))=p
if F&65280==0{goto b
}
aB= *_i32(a,uint32(p))
*_i32(a,uint32(p))=aB+1
goto b
o:A=y
goto p
s:at= *_i32(a,uint32(j))
D=at+8
goto t
u:Fn12079(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
v:E= *_i32(a,uint32(g))
ax= *_i32(a,uint32(E))
*_i32(a,uint32(E))=ax+1
goto w
}
func Fn12526(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,h,q,d,l,E,r,F,i,G,H,I,J,n,s,K int32
var j,L,t,N,b,f,u,O,k,o,P,Q,R,S,T,v int32
var U,V,W,X,Y,Z,aa,ab,ac,ad,ae,w,af,x,ag,ah int32
var y,ai,aj,ak,al,am,an,ao,ap,aq,ar,z int32
var as,at,g,A,au,e int64
var c,B,p,C float64
_,_=al,ap
D=m.G0
h=D-16
m.G0=h
*_i32(a,uint32(l0))=l1
q= *_i32(a,uint32(l1)+4)
d=l0+q
l=int32(*_u8(a,uint32(d)+8))
E=int32(*_u8(a,uint32(l1)+16))
if E&1!=0{goto h
}
if l==0{goto i
}
n=d
s=l
j:if s&255==10{goto k
}
j=n
l:L=int32(*_u8(a,uint32(j)+9))
if L==0{b=j
goto d
}
t= *_i32(a,uint32(j))
N= *_i32(a,uint32(t))
*_i32(a,uint32(t))=N+1
b=j
d:f= *_i32(a,uint32(l1)+8)
u=int32(*_u8(a,uint32(f)+8))
if u==6{y=f
goto e
}
switch u-1{case 0:goto m
case 1:e=0
goto b
case 2:goto n
case 3:goto o
case 4:goto p
default:case 8:goto q
}
Fn12533(m,f)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(b)+9))
if ae==0{goto c
}
w= *_i32(a,uint32(b))
af= *_i32(a,uint32(w))
x=af-1
*_i32(a,uint32(w))=x
if x!=0{goto c
}
ag= *_i32(a,uint32(b))
Fn13802(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c:ar= *_i32(a,uint32(l0))
z=ar+28
r:m.G0=h+16
return z
h:switch l{case 0:goto s
default:case 10:goto t
}
u:i=Fn11437(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i64(a,uint32(i))=111669149698
*_i32(a,uint32(i)+24)=0
H= *_i32(a,uint32(d)+8)
*_i32(a,uint32(d)+8)=778
as= *_i64(a,uint32(d))
*_i32(a,uint32(d))=i
*_i32(a,uint32(i)+16)=H
*_i64(a,uint32(i)+8)=as
b=d
goto d
s: *_i32(a,uint32(d)+8)=1
goto u
t:r= *_i32(a,uint32(d))
F= *_i32(a,uint32(r))
*_i32(a,uint32(r))=F+1
b=d
goto d
a:return 0
i:Fn12090(m,q,l0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
n=28089048
s=J
goto j
k:K= *_i32(a,uint32(n))
j=K+8
goto l
b:an= *_i32(a,uint32(l1)+12)
ao= *_i32(a,uint32(l0+an))
ap=Fn13303(m,ao,e,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto c
e:ai= *_i32(a,uint32(l1)+12)
aj= *_i32(a,uint32(l0+ai))
ak= *_i32(a,uint32(y))
al=Fn13286(m,aj,ak,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto c
q:aa= *_i32(a,uint32(f))
A= *_i64(a,uint32(aa)+8)
*_i64(a,uint32(h)+8)=A
*_i64(a,uint32(h))=A
Fn13870(m,2,9531794,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(f))
au= *_i64(a,uint32(ac)+8)
e=au
goto b
p:c= *_f64(a,uint32(f))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto v
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto w
}
g=base.I64_trunc_sat_f64_s(c)
f:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{e=g
goto b
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{e=g
goto b
}
if base.F64_eq(c,base.F64_convert_i64_s(g))!=0{e=g
goto b
}
Fn13652(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=g
goto b
m:O= *_i32(a,uint32(b)+4)
k= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+8)
if o&65280!=0{goto x
}
y:Fn13870(m,8192,9081252,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+8)=o
*_i32(a,uint32(b)+4)=O
*_i32(a,uint32(b))=k
S= *(*int32)(unsafe.Add(a,_consts[55]))
if S==0{y=28094516
goto e
}
if o&65280==0{goto g
}
T= *_i32(a,uint32(k))
v=T-1
*_i32(a,uint32(k))=v
if v!=0{goto g
}
U= *_i32(a,uint32(b))
Fn13802(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
g:W= *_i32(a,uint32(l0))
z=W
goto r
n:e=1
goto b
o:at= *_i64(a,uint32(f))
e=at
goto b
x:P= *_i32(a,uint32(k))
*_i32(a,uint32(k))=P+1
goto y
v:Fn13653(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
g=0
goto f
w:Fn13653(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
B=float64(1.8446744073709552e+19)
p=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),B)),c)
if base.F64_lt(p,float64(0))!=0{goto z
}
C=p
A:g=base.I64_trunc_sat_f64_u(C)
goto f
z:C=base.F64_add(p,B)
goto A
}
func Fn12544(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var N,O,P,f,d,Q,j,q,r,R,h,k,s,t,u,v int32
var g,e,S,w,T,U,V,W,b,x,X,Y,Z,aa,ab,ac int32
var ad,ae,af,y,ag,ah,z,ai,aj,ak,al,am,an,ao,ap,aq int32
var A,l,B,C,ar,D,E,as,at,F,au,G,av,aw,ax,ay int32
var az,aA,n,aB,H,aC,I,aD,aE,aF int32
var aG,i,J,aH,o int64
var c,K,p,L float64
_,_,_,_=X,aj,ao,ay
N=m.G0
O=m.G4
if N-O<65536{goto j
}
P=m.G0
f=P-16
m.G0=f
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l1)+4)
j=l0+Q
q=int32(*_u8(a,uint32(j)+8))
if q==12{goto k
}
h=j
k=q
l:s=k&255
if s!=7{goto m
}
g=h
n:e= *_i32(a,uint32(g))
S= *_i32(a,uint32(e))
if uint32(S)<2{goto o
}
w=Fn13279(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(g)+8)=775
*_i32(a,uint32(g))=w
U=int32(*_u8(a,uint32(e)+4))
if U&64!=0{b=w
goto e
}
V= *_i32(a,uint32(e))
*_i32(a,uint32(e))=V-1
W= *_i32(a,uint32(g))
b=W
e:x=int32(*_u8(a,uint32(d)+8))
if x!=6{goto p
}
z=d
q:ai= *_i32(a,uint32(z))
aj=Fn13309(m,b,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:aA= *_i32(a,uint32(l1)+4)
n=l0+aA
aB=int32(*_u8(a,uint32(n)+9))
if aB==0{goto f
}
H= *_i32(a,uint32(n))
aC= *_i32(a,uint32(H))
I=aC-1
*_i32(a,uint32(H))=I
if I!=0{goto f
}
aD= *_i32(a,uint32(n))
Fn13802(m,aD)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f:aF= *_i32(a,uint32(l0))
m.G0=f+16
return aF+28
j:base.Wasm_trap_unreachable()
for{}
k:r= *_i32(a,uint32(j))
R=int32(*_u8(a,uint32(r)+8))
h=r
k=R
goto l
c:ay=Fn13312(m,b,o)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto b
g:B=l&255
if B!=8{goto r
}
F= *_i32(a,uint32(A))
au= *_i32(a,uint32(d)+12)
if au==1{goto s
}
G=0
t:av= *_i32(a,uint32(F)+20)
aw= *_i32(a,uint32(av)+52)
m.T0[aw].(func(*base.Module,int32,int32))(m,F,d+G)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
m:if s!=10{A=h
l=k
goto g
}
t= *_i32(a,uint32(h))
u=t+8
v=int32(*_u8(a,uint32(t)+16))
if v!=7{A=u
l=v
goto g
}
g=u
goto n
o:b=e
goto e
a:return 0
u:Fn12545(m,d)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
v:al= *_i32(a,uint32(d))
J= *_i64(a,uint32(al)+8)
*_i64(a,uint32(f)+8)=J
*_i64(a,uint32(f))=J
Fn13870(m,2,9531794,f)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(d))
aH= *_i64(a,uint32(an)+8)
ao=Fn13312(m,b,aH)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
p:switch x-1{case 0:case 1:o=0
goto c
case 2:goto w
case 3:goto x
case 4:goto y
default:goto u
case 8:goto v
}
z=28094516
goto q
y:Z=int32(*_u8(a,uint32(b)+4))
if Z&64==0{goto z
}
A:c= *_f64(a,uint32(d))
if 18437736874454810624<=uint64(base.I64_reinterpret_f64(c)<<1){goto B
}
if base.F64_lt(c,float64(-9.223372036854776e+18))|base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto C
}
i=base.I64_trunc_sat_f64_s(c)
h:if base.F64_lt(c,float64(-9.223372036854776e+18))!=0{goto d
}
if base.F64_ge(c,float64(9.223372036854776e+18))!=0{goto d
}
if base.F64_eq(c,base.F64_convert_i64_s(i))!=0{goto d
}
Fn13652(m,c)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
d:ae=int32(*_u8(a,uint32(b)+4))
if ae&64!=0{goto i
}
af= *_i32(a,uint32(b))
y=af-1
*_i32(a,uint32(b))=y
if y!=0{goto i
}
Fn13315(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
w:o=1
goto c
x:aG= *_i64(a,uint32(d))
X=Fn13312(m,b,aG)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto b
z:aa= *_i32(a,uint32(b))
*_i32(a,uint32(b))=aa+1
goto A
B:Fn13653(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
i=0
goto h
C:Fn13653(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
K=float64(1.8446744073709552e+19)
p=base.F64_copysign(base.F64_sub(c,base.F64_mul(base.F64_trunc(base.F64_mul(c,float64(5.421010862427522e-20))),K)),c)
if base.F64_lt(p,float64(0))!=0{goto D
}
L=p
E:i=base.I64_trunc_sat_f64_u(L)
goto h
D:L=base.F64_add(p,K)
goto E
i:ah= *(*int32)(unsafe.Add(a,_consts[55]))
if ah==0{o=i
goto c
}
goto b
r:if B==6{goto F
}
D=l&255
if 3<=uint32(D){goto G
}
if D!=2{goto b
}
Fn13870(m,8192,9041323,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
F:C=0
Fn13876(m,C,8541829,C)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
G:E=0
Fn13876(m,E,8955043,E)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
s:G=16
goto t
}
func Fn12928(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,G,H,I,J,K,L,e,p,N,O,P,c,q,Q,R int32
var h,S,r,T,s,U,V,d,W,X,t,Y,i,Z,u,aa int32
var v,ab,ac,f,j,ad,w,ae,af,k,ag,x,ah,y,ai,aj int32
var z,A,B,ak,al,l,C,am,g,n,an,o,ao,ap,D,aq int32
var ar,E int32
var as,at,F,au int64
*_i32(a,uint32(l0))=l1
b= *_i32(a,uint32(l0)+8)
G=int32(*_u8(a,uint32(b)+204))
if G&2!=0{goto e
}
Fn13803(m,b+56)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn13803(m,b+72)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1)+4)
e=l0+L
p=int32(*_u8(a,uint32(e)+8))
N= *_i32(a,uint32(l0)+12)
O=int32(*_u8(a,uint32(N)+5))
if O&16!=0{goto f
}
f= *_i32(a,uint32(e))
if p&255==10{goto g
}
at= *_i64(a,uint32(e)+4)
*_i64(a,uint32(b)+60)=at
*_i32(a,uint32(b)+56)=f
b:z= *_i32(a,uint32(l1)+8)
A=l0+z
B=int32(*_u8(a,uint32(A)+8))
if B==0{goto h
}
l=A
C=B
i:if C&255==10{goto j
}
g=l
k:n= *_i32(a,uint32(g))
an= *_i32(a,uint32(g)+4)
o= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+80)=o
*_i32(a,uint32(b)+76)=an
*_i32(a,uint32(b)+72)=n
if o&65280!=0{goto l
}
D=o
m:if D&255!=4{goto c
}
F= *_i64(a,uint32(b)+72)
au= *_i64(a,uint32(b)+112)
if F<=au{goto c
}
*_i64(a,uint32(b)+112)=F
c:aq=int32(*_u8(a,uint32(l1)+27))
if aq!=0{goto n
}
*_i32(a,uint32(b)+104)=0
o: *_i32(a,uint32(l0))=l1
return 1
e:H=Fn12917(m,l0,l1)
a=m.M
I=m.ExcPending
if I==0{return H
}
a:return 0
f:if p&255==12{goto p
}
c=e
q:q=int32(*_u8(a,uint32(c)+8))
Q= *_i32(a,uint32(l1)+16)
if Q==1{goto r
}
if q&255!=10{goto s
}
t:s= *_i32(a,uint32(c))
U= *_i32(a,uint32(s))
*_i32(a,uint32(s))=U+1
V= *_i32(a,uint32(c))
t=V
u: *_i32(a,uint32(b)+64)=778
*_i32(a,uint32(b)+56)=t
d:Y= *_i32(a,uint32(l1)+4)
i=l0+Y
Z=int32(*_u8(a,uint32(i)+9))
if Z==0{goto b
}
u= *_i32(a,uint32(i))
aa= *_i32(a,uint32(u))
v=aa-1
*_i32(a,uint32(u))=v
if v!=0{goto b
}
ab= *_i32(a,uint32(i))
Fn13802(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
p:P= *_i32(a,uint32(e))
c=P
goto q
s:d=Fn11437(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(d))=111669149698
as= *_i64(a,uint32(c))
X= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=X
*_i64(a,uint32(d)+8)=as
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
t=d
goto u
r:if q&255==10{goto t
}
Fn13870(m,8,8990232,0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h= *_i32(a,uint32(c))
S= *_i32(a,uint32(c)+4)
r= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+64)=r
*_i32(a,uint32(b)+60)=S
*_i32(a,uint32(b)+56)=h
if r&65280==0{goto d
}
T= *_i32(a,uint32(h))
*_i32(a,uint32(h))=T+1
goto d
g:j= *_i32(a,uint32(f)+8)
ad= *_i32(a,uint32(f)+12)
w= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+64)=w
*_i32(a,uint32(b)+60)=ad
*_i32(a,uint32(b)+56)=j
if w&65280!=0{goto v
}
w:af= *_i32(a,uint32(l1)+4)
k=l0+af
ag=int32(*_u8(a,uint32(k)+9))
if ag==0{goto b
}
x= *_i32(a,uint32(k))
ah= *_i32(a,uint32(x))
y=ah-1
*_i32(a,uint32(x))=y
if y!=0{goto b
}
ai= *_i32(a,uint32(k))
Fn13802(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto b
v:ae= *_i32(a,uint32(j))
*_i32(a,uint32(j))=ae+1
goto w
h:Fn12090(m,z,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al=int32(*(*uint8)(unsafe.Add(a,_consts[66])))
l=28089048
C=al
goto i
j:am= *_i32(a,uint32(l))
g=am+8
goto k
l:ao= *_i32(a,uint32(n))
*_i32(a,uint32(n))=ao+1
ap=int32(*_u8(a,uint32(b)+80))
D=ap
goto m
n:ar= *_i32(a,uint32(l1)+12)
E=l0+ar
*_i32(a,uint32(b)+104)=E
*_i32(a,uint32(E)+8)=1
goto o
}
func Fn13039(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ac,d,ad,ae,k,C,af,ag,ah,ai,D,E,aj,b,s,ak int32
var F,t,G,l,n,H,al,am,I,u,J,v,o,an,ao,ap int32
var aq,ar,w,as,at,au,av,aw,ax,K,c,p,ay,L,az,aA int32
var aB,N,O,P,x,aC,y,aD,aE,e,Q,aF,q,R,aG,aH int32
var S,aI,T,z,U,aJ,aK,V,g,aL,h,aM,W,X,aN,aO int32
var Y,Z,aa,A,aP,f,i,aQ,j,aR,r int32
var ab,aS,aT,B,aU int64
_=aS
ac=m.G0
d=ac-32
m.G0=d
*_i32(a,uint32(l0))=l1
ad= *_i32(a,uint32(l0)+12)
ae= *_i32(a,uint32(ad)+12)
k= *_i32(a,uint32(ae)+8)
if k==0{goto h
}
D= *_i32(a,uint32(l1)+8)
E=k+104
aj= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(aj))
ab= *_i64(a,uint32(b)+8)
if ab==0{goto i
}
B=ab
j:s= *_i32(a,uint32(E)+16)
ak= *_i32(a,uint32(E)+12)
F= *_i32(a,uint32(s+(ak|base.I32_wrap_i64(B))<<2))
if F== -1{goto k
}
t=F+s
G= *_i32(a,uint32(t)+24)
if G==b{v=t
goto e
}
l=t
n=G
l:aU= *_i64(a,uint32(l)+16)
if aU!=B{goto b
}
if n==0{goto b
}
H= *_i32(a,uint32(n)+16)
al= *_i32(a,uint32(b)+16)
if H!=al{goto b
}
am=Fn37983(m,n+20,b+20,H)
a=m.M
if am==0{v=l
goto e
}
b:I= *_i32(a,uint32(l)+12)
if I== -1{goto m
}
u=I+s
J= *_i32(a,uint32(u)+24)
if J!=b{l=u
n=J
goto l
}
v=u
e:o=v
f:if o==0{goto n
}
w= *_i32(a,uint32(o))
as=int32(*_u8(a,uint32(w)+4))
if as&4!=0{goto o
}
K= *_i32(a,uint32(w)+36)
if K==0{goto g
}
c= *_i32(a,uint32(K+D<<2))
if c==0{goto g
}
p= *_i32(a,uint32(l1)+16)
ay= *_i32(a,uint32(c)+44)
L=p+ay+3
az= *_i32(a,uint32(l0)+16)
aA=int32(*_u8(a,uint32(c)))
if aA!=1{goto p
}
P=L
q:x=P<<4
aC= *(*int32)(unsafe.Add(a,_consts[67]))
y= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(aC-y)<uint32(x){goto r
}
*(*int32)(unsafe.Add(a,_consts[68]))=y+x
e=y
Q=776
s: *_i32(a,uint32(e)+28)=p
*_i32(a,uint32(e)+24)=Q
*_i32(a,uint32(e)+16)=az
*_i32(a,uint32(e)+12)=c
aF=int32(*_u8(a,uint32(c)))
if aF!=2{j=e
goto c
}
q= *_i32(a,uint32(c)+36)
R=q&1
if R!=0{goto t
}
S=q
u:if S!=0{goto v
}
Fn12102(m,c)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
T= *_i32(a,uint32(c)+36)
z=T
U=T&1
w:if U!=0{goto x
}
V=z
y: *_i32(a,uint32(e)+40)=V
j=e
c:aR= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(j)+32)=aR
*_i32(a,uint32(l0)+4)=j
r=l1+28
d:m.G0=d+32
return r
h:C=0
Fn13876(m,C,8485986,C)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=int32(*_u8(a,uint32(l1)+27))
if ag&6!=0{goto z
}
A:ai= *_i32(a,uint32(l0))
r=ai
goto d
a:return 0
z:ah= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ah)+8)=0
goto A
i:aS=Fn13772(m,b)
a=m.M
aT= *_i64(a,uint32(b)+8)
B=aT
goto j
k:o=0
goto f
m:o=0
goto f
n:an= *_i32(a,uint32(k)+4)
*_i32(a,uint32(d)+4)=b
*_i32(a,uint32(d))=an
Fn13876(m,0,9200024,d)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*_u8(a,uint32(l1)+27))
if ap&6!=0{goto B
}
C:ar= *_i32(a,uint32(l0))
r=ar
goto d
B:aq= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aq)+8)=0
goto C
o:at= *_i32(a,uint32(k)+4)
*_i32(a,uint32(d)+20)=b
*_i32(a,uint32(d)+16)=at
Fn13876(m,0,9199983,d+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av=int32(*_u8(a,uint32(l1)+27))
if av&6!=0{goto D
}
E:ax= *_i32(a,uint32(l0))
r=ax
goto d
D:aw= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+aw)+8)=0
goto E
g:g=Fn13574(m,w,D,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
h= *_i32(a,uint32(l1)+16)
aM= *_i32(a,uint32(g)+44)
W=h+aM+3
X= *_i32(a,uint32(l0)+16)
aN=int32(*_u8(a,uint32(g)))
if aN!=1{goto F
}
aa=W
G:A=aa<<4
aP= *(*int32)(unsafe.Add(a,_consts[67]))
f= *(*int32)(unsafe.Add(a,_consts[68]))
if uint32(aP-f)<uint32(A){goto H
}
*(*int32)(unsafe.Add(a,_consts[68]))=f+A
*_i32(a,uint32(f)+12)=g
*_i32(a,uint32(f)+28)=h
*_i32(a,uint32(f)+24)=776
*_i32(a,uint32(f)+16)=X
j=f
goto c
p:aB= *_i32(a,uint32(c)+60)
N= *_i32(a,uint32(c)+20)
if uint32(N)<uint32(p){goto I
}
O=p
J:P=aB+L-O
goto q
I:O=N
goto J
r:aD=Fn12045(m,x)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=aD
Q=262920
goto s
t:aG= *(*int32)(unsafe.Add(a,_consts[21]))
aH= *_i32(a,uint32(aG+q))
S=aH
goto u
v:z=q
U=R
goto w
x:aJ= *(*int32)(unsafe.Add(a,_consts[21]))
aK= *_i32(a,uint32(aJ+z))
V=aK
goto y
F:aO= *_i32(a,uint32(g)+60)
Y= *_i32(a,uint32(g)+20)
if uint32(Y)<uint32(h){goto K
}
Z=h
L:aa=aO+W-Z
goto G
K:Z=Y
goto L
H:i=Fn12045(m,A)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
*_i32(a,uint32(i)+28)=h
*_i32(a,uint32(i)+24)=262920
*_i32(a,uint32(i)+16)=X
*_i32(a,uint32(i)+12)=g
j=i
goto c
}
func Fn13162(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var K,j,d,k,l,L,N,n,o,O,z,P,Q,A,R,B int32
var S,T,U,V,C,W,c,u,X,D,Y,Z,E,aa,F,ab int32
var ac,ad,ae,f,g,af,ag,b,p,q,ah,e,ai,aj,v,ak int32
var al,am,an,G,ao,h,i,ap,aq,r,w,ar,H,as,at,I int32
var au,av,aw,s,ax,ay,t,x,az,J,aA,aB,y int32
var aC int64
_,_=P,Y
K= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l0))=l1
j=l0+K
d= *_i32(a,uint32(j)+12)
k= *_i32(a,uint32(j))
l= *_i32(a,uint32(k)+20)
L=int32(*_u8(a,uint32(k)+8))
if L&4!=0{goto f
}
if uint32(d)<uint32(l){goto g
}
h:Y=27830836
Z= *(*int32)(unsafe.Add(a,_consts[69]))
E=Z-1
*(*int32)(unsafe.Add(a,_consts[69]))=E
aa= *_i32(a,uint32(l1)+16)
if E==0{goto i
}
j:F=l1+aa
ab=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if ab!=1{y=F
goto d
}
ac=Fn12112(m,l0,F)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return ac
d:return y
c: *_i32(a,uint32(p)+8)=q
ah= *_i32(a,uint32(l1)+8)
e=l0+ah
ai=int32(*_u8(a,uint32(e)+9))
if ai==0{s=e
goto e
}
aj=int32(*_u8(a,uint32(e)+8))
if aj==10{goto k
}
h=e
l:i= *_i32(a,uint32(h))
ap=int32(*_u8(a,uint32(b)+8))
if ap==10{goto m
}
r=b
n:w= *_i32(a,uint32(r))
ar= *_i32(a,uint32(r)+4)
H= *_i32(a,uint32(r)+8)
*_i32(a,uint32(h)+8)=H
*_i32(a,uint32(h)+4)=ar
*_i32(a,uint32(h))=w
if H&65280!=0{goto o
}
p:at= *_i32(a,uint32(i))
I=at-1
*_i32(a,uint32(i))=I
if I==0{goto q
}
av= *_i32(a,uint32(i)+4)
if av&-1008!=0{goto b
}
Fn13207(m,i)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
b:aB= *_i32(a,uint32(l0))
y=aB+28
goto d
f:if uint32(d)<uint32(l){goto r
}
s:P=27830836
Q= *(*int32)(unsafe.Add(a,_consts[69]))
A=Q-1
*(*int32)(unsafe.Add(a,_consts[69]))=A
R= *_i32(a,uint32(l1)+16)
if A==0{goto t
}
u:B=l1+R
S=int32(*(*uint8)(unsafe.Add(a,_consts[70])))
if S!=1{y=B
goto d
}
T=Fn12112(m,l0,B)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return T
v: *_i32(a,uint32(j)+12)=o+1
V= *_i32(a,uint32(l1)+12)
C=l0+V
*_i64(a,uint32(C))=base.I64_extend_i32_u(o)
b=n
p=C
q=4
goto c
r:N= *_i32(a,uint32(k)+16)
n=N+d<<4
o=d
w:O= *_i32(a,uint32(n+8))
if O!=0{goto v
}
z=o+1
if l!=z{n=n+16
o=z
goto w
}
goto s
t: *(*int32)(unsafe.Add(a,_consts[69]))=65536
m.Gophper.Yield(m)
a=m.M
goto u
a:return 0
x: *_i32(a,uint32(j)+12)=u+1
ae= *_i32(a,uint32(l1)+12)
f=l0+ae
g= *_i32(a,uint32(c+24))
if g==0{goto y
}
*_i32(a,uint32(f))=g
af=int32(*_u8(a,uint32(g)+4))
if af&64!=0{b=c
p=f
q=6
goto c
}
ag= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ag+1
b=c
p=f
q=262
goto c
g:W= *_i32(a,uint32(k)+16)
c=W+d<<5
u=d
z:X= *_i32(a,uint32(c+8))
if X!=0{goto x
}
D=u+1
if l!=D{c=c+32
u=D
goto z
}
goto h
i: *(*int32)(unsafe.Add(a,_consts[69]))=65536
m.Gophper.Yield(m)
a=m.M
goto j
y:aC= *_i64(a,uint32(c+16))
*_i64(a,uint32(f))=aC
b=c
p=f
q=4
goto c
e:ax=int32(*_u8(a,uint32(b)+8))
if ax==10{goto A
}
t=b
B:x= *_i32(a,uint32(t))
az= *_i32(a,uint32(t)+4)
J= *_i32(a,uint32(t)+8)
*_i32(a,uint32(s)+8)=J
*_i32(a,uint32(s)+4)=az
*_i32(a,uint32(s))=x
if J&65280==0{goto b
}
aA= *_i32(a,uint32(x))
*_i32(a,uint32(x))=aA+1
goto b
k:v= *_i32(a,uint32(e))
ak= *_i32(a,uint32(v)+24)
if ak!=0{goto C
}
G=v+8
ao=int32(*_u8(a,uint32(v)+17))
if ao==0{s=G
goto e
}
h=G
goto l
C:al= *_i32(a,uint32(l0)+12)
am= *_i32(a,uint32(al)+4)
Fn12093(m,e,b,8,int32(uint32(am)>>31))
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto b
m:aq= *_i32(a,uint32(b))
r=aq+8
goto n
o:as= *_i32(a,uint32(w))
*_i32(a,uint32(w))=as+1
goto p
q:Fn13802(m,i)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
A:ay= *_i32(a,uint32(b))
t=ay+8
goto B
}
func Fn13315(m*base.Module,l0 int32){a:=m.M
var at,t,q,au,av,aw,ax,ay,u,az,v,g,aA,aB,l,w int32
var n,x,aC,b,aD,y,aE,z,aF,A,aG,B,C,aH,D,E int32
var o,F,aI,c,aJ,G,aK,H,aL,I,aM,J,K,aN,L,N int32
var aO,h,O,aP,aQ,d,aR,P,aS,Q,aT,R,aU,S,T,aV int32
var i,aW,aX,U,aY,V,W,aZ,j,X,a0,e,a1,Y,a2,Z int32
var a3,aa,a4,ab,ac,a5,k,a6,a7,ad,a8,ae,af,a9,ba,bb int32
var bc,ag,r,s,ah,ai,bd,aj,ak,p,be,al,am,an,ao,f int32
var bf,ap,bg,aq,bh,ar,bi,as,bj int32
_,_=av,ax
at= *_i32(a,uint32(l0)+4)
if 1024<=uint32(at){goto k
}
l: *_i32(a,uint32(l0)+4)=17
g= *_i32(a,uint32(l0)+20)
if g!=0{goto m
}
aZ=int32(*_u8(a,uint32(l0)+8))
if aZ&8!=0{goto i
}
b:a9= *_i32(a,uint32(l0)+16)
ba= *_i32(a,uint32(l0)+12)
Fn11415(m,a9+ba<<2)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
i:bc=int32(*_u8(a,uint32(l0)+10))
if bc!=0{goto n
}
o:Fn11459(m,l0)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
return
k:t= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=t&1023
q=int32(uint32(t)>>10)&1048575
au= *(*int32)(unsafe.Add(a,_consts[71]))
if 524288<=uint32(au){goto p
}
av=28093216
aw= *(*int32)(unsafe.Add(a,_consts[72]))
*(*int32)(unsafe.Add(a,_consts[72]))=q
ax=28093232
ay= *(*int32)(unsafe.Add(a,_consts[73]))
u=1
*(*int32)(unsafe.Add(a,_consts[73]))=ay-u
az= *(*int32)(unsafe.Add(a,_consts[74]))
v=2
*_i32(a,uint32(az+q<<(uint(v)%32)))=aw<<(uint(v)%32)|u
q:goto l
p:Fn13210(m,l0,q)
a=m.M
goto q
r:j=l
X=g<<5
s:a0=int32(*_u8(a,uint32(j+9)))
if a0==0{goto c
}
e= *_i32(a,uint32(j))
a1= *_i32(a,uint32(e))
Y=a1-1
*_i32(a,uint32(e))=Y
if Y==0{goto t
}
Z= *_i32(a,uint32(e)+4)
if Z==26{goto u
}
ab=e
ac=Z
v:if ac&-1008!=0{goto c
}
Fn13207(m,ab)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
c:k= *_i32(a,uint32(j+24))
if k==0{goto h
}
a6=int32(*_u8(a,uint32(k)+4))
if a6&64!=0{goto h
}
a7= *_i32(a,uint32(k))
ad=a7-1
*_i32(a,uint32(k))=ad
if ad!=0{goto h
}
Fn11415(m,k)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
h:ae=32
af=X-ae
if af!=0{j=j+ae
X=af
goto s
}
goto b
m:aA= *_i32(a,uint32(l0)+48)
if aA!=501{goto w
}
l= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(l0)+8)
if w&4!=0{goto x
}
if w&16!=0{goto y
}
aO= *_i32(a,uint32(l0)+24)
if g==aO{goto r
}
h=l
O=g<<5
z:aP=int32(*_u8(a,uint32(h+8)))
if aP==0{goto d
}
aQ=int32(*_u8(a,uint32(h+9)))
if aQ==0{goto e
}
d= *_i32(a,uint32(h))
aR= *_i32(a,uint32(d))
P=aR-1
*_i32(a,uint32(d))=P
if P==0{goto A
}
Q= *_i32(a,uint32(d)+4)
if Q==26{goto B
}
S=d
T=Q
C:if T&-1008!=0{goto e
}
Fn13207(m,S)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
e:i= *_i32(a,uint32(h+24))
if i==0{goto d
}
aW=int32(*_u8(a,uint32(i)+4))
if aW&64!=0{goto d
}
aX= *_i32(a,uint32(i))
U=aX-1
*_i32(a,uint32(i))=U
if U!=0{goto d
}
Fn11415(m,i)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
d:V=32
W=O-V
if W!=0{h=h+V
O=W
goto z
}
goto b
w:Fn13313(m,l0)
a=m.M
aB=m.ExcPending
if aB==0{goto i
}
a:return
x:n=l
x=g<<4
D:aC=int32(*_u8(a,uint32(n+9)))
if aC==0{goto f
}
b= *_i32(a,uint32(n))
aD= *_i32(a,uint32(b))
y=aD-1
*_i32(a,uint32(b))=y
if y==0{goto E
}
z= *_i32(a,uint32(b)+4)
if z==26{goto F
}
B=b
C=z
G:if C&-1008!=0{goto f
}
Fn13207(m,B)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f:D=16
E=x-D
if E!=0{n=n+D
x=E
goto D
}
goto b
E:Fn13802(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto f
F:aF=int32(*_u8(a,uint32(b)+17))
if aF&2==0{goto f
}
A= *_i32(a,uint32(b)+8)
aG= *_i32(a,uint32(A)+4)
B=A
C=aG
goto G
y:o=l
F=g<<5
H:aI=int32(*_u8(a,uint32(o+9)))
if aI==0{goto g
}
c= *_i32(a,uint32(o))
aJ= *_i32(a,uint32(c))
G=aJ-1
*_i32(a,uint32(c))=G
if G==0{goto I
}
H= *_i32(a,uint32(c)+4)
if H==26{goto J
}
J=c
K=H
K:if K&-1008!=0{goto g
}
Fn13207(m,J)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
g:L=32
N=F-L
if N!=0{o=o+L
F=N
goto H
}
goto b
I:Fn13802(m,c)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto g
J:aL=int32(*_u8(a,uint32(c)+17))
if aL&2==0{goto g
}
I= *_i32(a,uint32(c)+8)
aM= *_i32(a,uint32(I)+4)
J=I
K=aM
goto K
A:Fn13802(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto e
B:aT=int32(*_u8(a,uint32(d)+17))
if aT&2==0{goto e
}
R= *_i32(a,uint32(d)+8)
aU= *_i32(a,uint32(R)+4)
S=R
T=aU
goto C
t:Fn13802(m,e)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto c
u:a3=int32(*_u8(a,uint32(e)+17))
if a3&2==0{goto c
}
aa= *_i32(a,uint32(e)+8)
a4= *_i32(a,uint32(aa)+4)
ab=aa
ac=a4
goto v
n:ag= *(*int32)(unsafe.Add(a,_consts[75]))
if ag==0{goto j
}
r= *(*int32)(unsafe.Add(a,_consts[76]))
s=12
ah=ag*s
ai=ah-s
bd=base.I32_div_u_s(ai,s)
aj=(bd+1)&3
if aj!=0{goto L
}
ao=r
M:if uint32(ai)<36{goto j
}
f=ao
N:bf= *_i32(a,uint32(f))
if l0==bf{goto O
}
P:ap=f+12
bg= *_i32(a,uint32(ap))
if l0==bg{goto Q
}
R:aq=f+24
bh= *_i32(a,uint32(aq))
if l0==bh{goto S
}
T:ar=f+36
bi= *_i32(a,uint32(ar))
if l0==bi{goto U
}
V:as=f+48
if as!=r+ah{f=as
goto N
}
j:goto o
L:ak=aj*12
p=r
W:be= *_i32(a,uint32(p))
if l0==be{goto X
}
Y:al=12
am=p+al
an=ak-al
if an!=0{ak=an
p=am
goto W
}
ao=am
goto M
X: *_i32(a,uint32(p))= -1
goto Y
O: *_i32(a,uint32(f))= -1
goto P
Q: *_i32(a,uint32(ap))= -1
goto R
S: *_i32(a,uint32(aq))= -1
goto T
U: *_i32(a,uint32(ar))= -1
goto V
}
func Fn13366(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var e,d,q,g,i,r,s,G,H,t,u,v,I,J,w,K int32
var x,L,N,O,P,j,k,l,n,f,Q,R,y,z,S,T int32
var U,V,A,W,B,X,b,Y,Z,aa,ab,ac,ad,ae,af,ag int32
var ah,ai,aj,ak,o,h,al,am,an,ao,c,ap,aq,ar,as,at int32
var au,av,aw,ax,ay,az,C,D,aA,p int32
var aB,aC,aD,aE,E,aF,F,aG int64
_,_=ah,av
e=m.G0
d=e+ -64
m.G0=d
q=24
g=l1+q
i=l0+q
r= *_i32(a,uint32(l1)+28)
s= *_i32(a,uint32(l0)+28)
if(r^s)&262143!=0{goto f
}
G= *_i32(a,uint32(i))
H= *_i32(a,uint32(g))
if G!=H{goto f
}
f=2
g:if l3&base.B2i32(f==0)!=0{goto c
}
if l4&base.B2i32(f== -1)!=0{goto c
}
if f!=2{p=f
goto d
}
Q=int32(*_u8(a,uint32(l0)+4))
if Q&64==0{goto b
}
R= *_i32(a,uint32(l0)+36)
y= *_i32(a,uint32(R)+4)
if y==0{goto b
}
z= *_i32(a,uint32(l1)+36)
if z!=0{goto h
}
i:T= *_i32(a,uint32(y)+28)
E= *_i64(a,uint32(T)+4)
*_i64(a,uint32(d)+56)=E
U= *_i32(a,uint32(l0)+20)
V= *_i32(a,uint32(l1)+20)
*_i64(a,uint32(d)+16)=E
aF= *_i64(a,uint32(g))
*_i64(a,uint32(d)+8)=aF
A=Fn13354(m,U,e+-48,V,e+-56)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
B=0
if l3&base.B2i32(A==B)|l4&base.B2i32(A== -1)==B{goto b
}
X=m.G0
b=X-48
m.G0=b
Y= *_i32(a,uint32(l0)+36)
Z= *_i32(a,uint32(Y)+4)
aa= *_i32(a,uint32(Z)+28)
F= *_i64(a,uint32(aa)+4)
*_i64(a,uint32(b)+32)=F
ab= *_i32(a,uint32(l0)+20)
*_i64(a,uint32(b)+24)=F
ac=Fn11832(m,b+24,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l1)+20)
af= *_i32(a,uint32(ae)+4)
ag= *_i32(a,uint32(l1)+8)
ah=Fn11837(m,ag,b+44,b+40,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+40)
ak= *_i32(a,uint32(l0)+20)
o= *_i32(a,uint32(ak)+16)
if o&2!=0{goto j
}
if o&1!=0{goto k
}
if o&268435456!=0{goto l
}
h=8549002
e:al= *_i32(a,uint32(l0)+20)
am= *_i32(a,uint32(al)+4)
*_i32(a,uint32(b+16))=am
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=ac
*_i32(a,uint32(b)+4)=aj
*_i32(a,uint32(b))=af
Fn13872(m,64,9540186,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
d:m.G0=d- -64
return p
b:p=2
goto d
c:ao=m.G0
c=ao-48
m.G0=c
ap= *_i32(a,uint32(l0)+20)
aG= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(c)+32)=aG
aq=Fn11832(m,c+32,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as= *_i32(a,uint32(l1)+20)
at= *_i32(a,uint32(as)+4)
au= *_i32(a,uint32(l1)+8)
av=Fn11837(m,au,c+44,c+40,0)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(c)+40)
ay= *_i32(a,uint32(l0)+20)
az= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(c+16))=az
*_i32(a,uint32(c)+12)=aq
if l2==1{goto m
}
C=9606294
n:if l2!=0{goto o
}
D=9844351
p: *_i32(a,uint32(c)+8)=D
*_i32(a,uint32(c)+4)=ax
*_i32(a,uint32(c))=at
Fn13872(m,64,9540137,c)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
q:if l3==0{p=0
goto d
}
goto c
f:t=33554431
u=0
if base.B2i32(r&t==u)==base.B2i32(s&t!=u){goto q
}
v=2
if l2!=v{goto r
}
x=v
s:L= *_i32(a,uint32(l1)+20)
N= *_i32(a,uint32(l0)+20)
aD= *_i64(a,uint32(i))
*_i64(a,uint32(d)+32)=aD
aE= *_i64(a,uint32(g))
*_i64(a,uint32(d)+24)=aE
O=Fn13354(m,N,e+-32,L,e+-40)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=x
k=O
t:l=2
if base.B2i32(j==l)&base.B2i32(k==l)!=0{f=l
goto g
}
n=0
f=n-base.B2i32(j!=n)&base.B2i32(k!=n)
goto g
r:I= *_i32(a,uint32(l0)+20)
J= *_i32(a,uint32(l1)+20)
aB= *_i64(a,uint32(g))
*_i64(a,uint32(d)+48)=aB
aC= *_i64(a,uint32(i))
*_i64(a,uint32(d)+40)=aC
w=Fn13354(m,J,e+-16,I,e+-24)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l2==1{j=w
k=2
goto t
}
x=w
goto s
a:return 0
h:S= *_i32(a,uint32(z)+4)
if S!=0{goto b
}
goto i
j:h=8502413
goto e
k:h=8995714
goto e
l:h=8769402
goto e
m:C=9606308
goto n
o:D=C
goto p
}
func Fn13949(m*base.Module,l0 int32)int32{a:=m.M
var O,B,d,b,P,Q,C,R,l,S,c,T,g,n,D,U int32
var V,u,f,E,W,X,o,v,Y,j,e,Z,F,w,aa,ab int32
var ac,ad,h,k,x,ae,af,ag,i,ah,ai,aj,ak,al,am,an int32
var ao,G,H,ap,aq,p,q,y,r,ar,I,J,as,s,z,K int32
var A,t,L,at,N,au int32
var av,aw int64
O=m.G0
B=144
d=O-B
m.G0=d
b= *_i32(a,uint32(l0)+20)
P=int32(*_u16(a,uint32(l0)+14))
Q=int32(*_u16(a,uint32(l0)+12))
*_i32(a,uint32(b)+68)=P+Q*100
C= *_i32(a,uint32(b))
R= *_i32(a,uint32(C)+uint32(_consts[77]))
l= *_i32(a,uint32(C)+uint32(_consts[78]))
base.MemoryFill(m,d,int32(0),B)
S= *_i32(a,uint32(b)+80)
c=Fn11466(m,1,S,l+13)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l!=0{goto g
}
h:g=l+c
n= *_i32(a,uint32(b)+80)
if n!=0{goto i
}
f=g
j:E=0
*_u8(a,uint32(f))=uint8(E)
if uint32(f)<=uint32(c){r=f
goto d
}
W=Fn14104(m,c,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto k
}
o=f
v=0
l:if v!=0{goto m
}
n:j=f+1-o
e=o-1
o:Z=int32(*_u8(a,uint32(e)))
if Z==47{goto p
}
F=1
if uint32(c)<uint32(e){j=j+F
e=e-F
goto o
}
p:w=Fn11473(m,e,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=0
*_u8(a,uint32(e))=uint8(ab)
if uint32(e)<=uint32(c){p=e
q=w
y=j
goto e
}
ac=Fn14104(m,c,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{o=e
v=w
goto l
}
h=e
k=w
x=j
q:ae=int32(*_u8(a,uint32(d)+25))
if ae&64==0{p=h
q=k
y=x
goto e
}
af=int32(*_u8(a,uint32(h-1)))
if af!=47{goto r
}
i=h
s:ah=int32(*(*uint16)(unsafe.Add(a,_consts[79])))
*_u16(a,uint32(i)+8)=uint16(ah)
av= *(*int64)(unsafe.Add(a,_consts[80]))
*_i64(a,uint32(i))=av
ai=Fn14104(m,c,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto f
}
ak=int32(*_u8(a,uint32(d)+25))
if ak&128==0{goto f
}
G=9
H=23786124
t:ap= *_i32(a,uint32(H))
if ap==0{goto c
}
p=i+G
q=k
y=x
e:if q==0{r=p
goto d
}
*_i32(a,uint32(b)+92)=q
*_i32(a,uint32(b)+96)=y
r=p
d:ar= *_i32(a,uint32(b)+76)
Fn38023(m,ar)
a=m.M
I=r-g
J=Fn11473(m,g,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
*_i32(a,uint32(b)+88)=r-c
*_i32(a,uint32(b)+84)=c
*_i32(a,uint32(b)+80)=I
*_i32(a,uint32(b)+76)=J
base.MemoryCopy(m,b+240,d,int32(144))
s=J
u:if s==0{goto b
}
z=0
*_i32(a,uint32(b)+236)=z
K= *_i32(a,uint32(b)+80)
A=s+K
*_i32(a,uint32(b)+232)=A
if K==z{goto b
}
t=z
v:L=t+A
at=int32(*_u8(a,uint32(L-1)))
if at!=46{goto w
}
*_i32(a,uint32(b)+236)=0-t
*_i32(a,uint32(b)+232)=L
b:au=1
*_u8(a,uint32(b)+44)=uint8(au)
m.G0=d+144
return 0
a:return 0
g:base.MemoryCopy(m,c,R,l)
goto h
i:D= *_i32(a,uint32(b)+76)
U=int32(*_u8(a,uint32(D)))
if U!=47{goto x
}
u=g
y:if n!=0{goto z
}
A:f=u+n
goto j
x:V=47
*_u8(a,uint32(g))=uint8(V)
u=g+1
goto y
z:base.MemoryCopy(m,u,D,n)
goto A
k:h=f
k=0
x=E
goto q
m:Fn38023(m,v)
a=m.M
Y=47
*_u8(a,uint32(o))=uint8(Y)
goto n
r:ag=47
*_u8(a,uint32(h))=uint8(ag)
i=h+1
goto s
c:if k!=0{goto B
}
C:Fn38023(m,c)
a=m.M
aq= *_i32(a,uint32(b)+76)
s=aq
goto u
f:al= *(*int32)(unsafe.Add(a,_consts[81]))
*_i32(a,uint32(i)+7)=al
aw= *(*int64)(unsafe.Add(a,_consts[82]))
*_i64(a,uint32(i))=aw
am=Fn14104(m,c,d)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto c
}
ao=int32(*_u8(a,uint32(d)+25))
if ao&128==0{goto c
}
G=10
H=23786128
goto t
B:Fn38023(m,k)
a=m.M
goto C
w:N=t-1
if uint32(s)<uint32(A+N){t=N
goto v
}
goto b
goto b
}
func Fn14186(m*base.Module,l0 int32,l1 int32,l2 int64){a:=m.M
var c,b,s,t,aa,ab,u,v,ac,ad,ae,af,k,d,w,l int32
var n,ag,x,e,y,z,o,A,B,ah,C,D,f,g,p,E int32
var F,ai,G,aj,ak,al,q,H,am,an,ao,ap,aq,I,J,K int32
var ar,L,N,O,as,at,au,av,P,Q,aw,ax,R,S,ay,az int32
var T,h,r,U,V,aA,W,X,aB,aC,i,aD,aE,aF int32
var Y,aG,j,aH,aI,Z,aJ,aK,aL,aM,aN int64
c=m.G0
b=c+ -64
m.G0=b
if l2==0{goto l
}
ab= *_i32(a,uint32(l1))
if ab==0{goto m
}
ae= *_i32(a,uint32(l1)+8)
Fn14153(m,c+-44,c+-60)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
k=0
d= *_i32(a,uint32(l1))
if d==k{goto n
}
w= *_i32(a,uint32(l1)+12)
if d<=0{e=k
goto e
}
l=w
n=k
o:ag= *_i32(a,uint32(l))
if ag!=0{e=n
goto e
}
x=n+1
if d!=x{l=l+4
n=x
goto o
}
e=d
e:y=e*28
z= *_i32(a,uint32(w+e<<2))
if z&1==0{goto p
}
D=y
q:f=D
r:Y=base.I64_extend_i32_s(f)
aG=int64(*_i32(a,uint32(l1)))
if uint64(aG*28)<=uint64(Y){goto s
}
G=Fn31603(m,l1,f,c+-44,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if G==0{goto f
}
if G!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:Fn14151(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
c:m.G0=b- -64
return
f:q=0
*_i32(a,uint32(b)+28)=q
*_i32(a,uint32(b)+60)=q
*_i64(a,uint32(b)+52)=1
*_i32(a,uint32(b)+44)=q
*_i64(a,uint32(b)+36)=12884901889
*_i32(a,uint32(b)+48)=c+ -12
H=Fn31601(m,c+-28,c+-60)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if H!=0{goto t
}
ao= *_i32(a,uint32(b)+20)
if ao!=1{goto g
}
if f!=0{goto g
}
ap= *_i32(a,uint32(b)+32)
aq= *_i32(a,uint32(ap))
if aq==1{goto u
}
g:I= *_i32(a,uint32(l1))
if I==0{goto v
}
J=I-1
K=J*28
ar= *_i32(a,uint32(l1)+12)
L= *_i32(a,uint32(ar+J<<2))
if L!=0{goto w
}
N=K
x:O=N
y:if base.F64_le(base.F64_mul(base.F64_convert_i64_u(l2),base.F64_convert_i32_s(O-1)),float64(2.147483576e+09))==0{goto b
}
as= *_i32(a,uint32(b)+20)
if as!=1{goto z
}
u:at= *_i32(a,uint32(b)+32)
au= *_i32(a,uint32(at))
if au==1{goto h
}
z:j=base.I64_clz(l2)^63
A:av= *_i32(a,uint32(b)+4)
if 38347922<=av{goto b
}
P=c+ -60
Q=Fn31622(m,P,P)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if Q!=0{goto B
}
if int64(uint64(l2)>>(uint(j)%64))&1==0{goto i
}
aH=int64(*_i32(a,uint32(b)+20))
aI=int64(*_i32(a,uint32(b)+4))
if 76695843<=aH+aI{goto b
}
R=c+ -60
S=Fn31618(m,R,c+-44,R)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if S==0{goto i
}
if S!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
C:Fn14149(m,9722699)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l:s=0
*_i32(a,uint32(b)+28)=s
*_i64(a,uint32(b)+20)=1
*_i32(a,uint32(b)+44)=s
*_i64(a,uint32(b)+36)=12884901889
*_i32(a,uint32(b)+48)=c+ -44
t=Fn31601(m,c+-28,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if t==0{goto c
}
if t== -2{goto C
}
goto b
a:return
m:u=0
*_i32(a,uint32(b)+28)=u
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+44)=u
*_i64(a,uint32(b)+36)=12884901888
*_i32(a,uint32(b)+48)=c+ -44
v=Fn31601(m,c+-28,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if v==0{goto c
}
if v!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
n:f=0
goto r
p:o=z
A=y
D:B=o&15
ah= *_i32(a,uint32(B<<2)+uint32(_consts[83]))
C=ah+A
if B==0{o=int32(uint32(o)>>4)
A=C
goto D
}
D=C
goto q
s:g=c+ -44
p=0
*_i32(a,uint32(g))=p
*_i32(a,uint32(g)+8)=p
E= *_i32(a,uint32(g)+4)
if E<=p{goto j
}
F=E<<2
if F==0{goto j
}
ai= *_i32(a,uint32(g)+12)
base.MemoryFill(m,ai,int32(0),F)
j:goto f
t:if H!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:T= *_i32(a,uint32(b)+4)
if T==0{goto E
}
Z=l2*Y
aJ=base.I64_div_u_s(Z,int64(28))
if uint64(base.I64_extend_i32_s(T)+aJ-76695842)<=18446744073632855772{goto b
}
W=c+ -60
X=Fn31619(m,W,base.I32_wrap_i64(Z),W)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if X==0{goto d
}
if X!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
v:O=0
goto y
w:N=K-base.I32_clz(L)+32
goto x
B:if Q!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:if 0<j{j=j-1
goto A
}
goto h
d: *_i32(a,uint32(b)+12)=base.I32_wrap_i64(l2)&base.B2i32(ae==1)
i=c+ -60
aK= *_i64(a,uint32(l0)+8)
aL= *_i64(a,uint32(i)+8)
*_i64(a,uint32(l0)+8)=aL
aM= *_i64(a,uint32(l0))
aN= *_i64(a,uint32(i))
*_i64(a,uint32(l0))=aN
*_i64(a,uint32(i))=aM
*_i64(a,uint32(i)+8)=aK
Fn31597(m,c+-44)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn31597(m,c+-60)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto c
E:h=c+ -60
r=0
*_i32(a,uint32(h))=r
*_i32(a,uint32(h)+8)=r
U= *_i32(a,uint32(h)+4)
if U<=r{goto k
}
V=U<<2
if V==0{goto k
}
aA= *_i32(a,uint32(h)+12)
base.MemoryFill(m,aA,int32(0),V)
k:goto d
goto d
}
func Fn14237(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ar,as,j,J,K,d,L,at,s,t,N,u,au,O,P,av int32
var aw,Q,ax,ay,az,R,v,k,S,T,U,l,aA,e,aB,aC int32
var aD,aE,aF,aG,V,aH,w,W,aI,x,X,aJ,y,z,A,Y int32
var b,n,o,Z,aa,B,c,C,f,ab,D,ac,ad,p,q,ae int32
var af,aK,ag,aL,aM,aN,aO,aP,ah,ai,aQ,g,E,F,G,aj int32
var ak,h,al,aR,r,am,H,an,ao,ap,I,aq,aS,i,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8 int32
_,_,_,_,_,_,_,_=av,aE,aJ,aW,aY,a1,a4,a7
if l1!=0{goto g
}
as=Fn37997(m,l0)
a=m.M
j=Fn37984(m,l0,47,as+1)
a=m.M
J=0
*(*int32)(unsafe.Add(a,_consts[84]))=J
K= *(*int32)(unsafe.Add(a,_consts[85]))
if j!=0{goto h
}
d=J
i:L=d+1
at= *(*int32)(unsafe.Add(a,_consts[86]))
if uint32(at)<uint32(L){goto j
}
O=0
P=K
k:if d!=0{goto l
}
m:av=28158280
aw= *(*int32)(unsafe.Add(a,_consts[84]))
Q=aw+d
*(*int32)(unsafe.Add(a,_consts[84]))=Q
ax= *(*int32)(unsafe.Add(a,_consts[85]))
ay=0
*_u8(a,uint32(ax+Q))=uint8(ay)
az= *(*int32)(unsafe.Add(a,_consts[87]))
Fn38023(m,az)
a=m.M
R=1
if j!=0{goto n
}
v=l0
o:k=Fn37997(m,v)
a=m.M
S=1
T=k+S
if uint32(T)<=uint32(S){goto p
}
U=T
q:l=Fn38022(m,U)
a=m.M
if l==0{goto r
}
if k!=0{goto s
}
t: *(*int32)(unsafe.Add(a,_consts[87]))=l
aA=0
*_u8(a,uint32(k+l))=uint8(aA)
e= *(*int32)(unsafe.Add(a,_consts[88]))
if e!=0{goto u
}
v:aF= *(*int32)(unsafe.Add(a,_consts[85]))
aG= *(*int32)(unsafe.Add(a,_consts[84]))
if aG!=0{goto w
}
V=9510092
x:aH=m.G0
w=aH-16
m.G0=w
W=Fn14097(m,V,w+12,28254700,28254704,1)
a=m.M
if W== -1{goto y
}
aI= *(*int32)(unsafe.Add(a,_consts[89]))
x=Fn37757(m,W,aI,67117060)
a=m.M
if x== -1{y=0
goto d
}
X=Fn14072(m,x)
a=m.M
if X!=0{y=X
goto d
}
aJ=Fn14042(m,x)
a=m.M
y=0
d:z=y
z:m.G0=w+16
*(*int32)(unsafe.Add(a,_consts[88]))=z
A=z
A:if A==0{goto B
}
Y=A
C:b=Fn37726(m,Y)
a=m.M
if b==0{goto D
}
n=b+9
o= *(*int32)(unsafe.Add(a,_consts[87]))
Z=Fn37997(m,o)
a=m.M
if Z==0{goto E
}
aa=int32(*_u8(a,uint32(n)))
if aa==0{goto F
}
B=b+10
c=o
C=Z-1
f=aa
G:ab=int32(*_u8(a,uint32(c)))
if f!=ab{p=c
q=f
goto c
}
if ab==0{p=c
q=f
goto c
}
if C==0{p=c
q=f
goto c
}
D=1
ac=c+D
ad=int32(*_u8(a,uint32(B)))
if ad!=0{B=B+D
c=ac
C=C-D
f=ad
goto G
}
p=ac
q=0
c:ae=p
af=q
H:aK=int32(*_u8(a,uint32(ae)))
ag=af-aK
I:if ag!=0{goto e
}
aL=int32(*_u8(a,uint32(o)))
if aL!=0{goto a
}
aM=int32(*_u8(a,uint32(n)))
if aM!=46{goto a
}
aN=int32(*_u8(a,uint32(b)+10))
if aN==0{goto e
}
aO=int32(*_u8(a,uint32(b)+10))
if aO!=46{goto a
}
aP=int32(*_u8(a,uint32(b)+11))
if aP!=0{goto a
}
e:ah= *(*int32)(unsafe.Add(a,_consts[88]))
if ah!=0{Y=ah
goto C
}
f:return 0
J:a6= *(*int32)(unsafe.Add(a,_consts[90]))
a7=Fn37951(m,9722571,24,1,a6)
a=m.M
a8=m.ExcPending
if a8!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
K:a3= *(*int32)(unsafe.Add(a,_consts[90]))
a4=Fn37951(m,9722571,24,1,a3)
a=m.M
a5=m.ExcPending
if a5!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
r:a0= *(*int32)(unsafe.Add(a,_consts[90]))
a1=Fn37951(m,9722571,24,1,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
L:aX= *(*int32)(unsafe.Add(a,_consts[90]))
aY=Fn37951(m,9722571,24,1,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
g:ar= *(*int32)(unsafe.Add(a,_consts[88]))
A=ar
goto A
h:d=j-l0+1
goto i
j:s=1
t=L<<(uint(s)%32)
*(*int32)(unsafe.Add(a,_consts[86]))=t
if uint32(t)<=uint32(s){goto M
}
N=t
N:u=Fn38025(m,K,N)
a=m.M
if u==0{goto L
}
*(*int32)(unsafe.Add(a,_consts[85]))=u
au= *(*int32)(unsafe.Add(a,_consts[84]))
O=au
P=u
goto k
M:N=s
goto N
l:base.MemoryCopy(m,O+P,l0,d)
goto m
n:v=j+R
goto o
p:U=R
goto q
s:base.MemoryCopy(m,l,v,k)
goto t
u:aB= *_i32(a,uint32(e))
aC= *_i32(a,uint32(e)+16)
Fn38023(m,aC)
a=m.M
aD= *_i32(a,uint32(e)+32)
Fn38023(m,aD)
a=m.M
Fn38023(m,e)
a=m.M
aE=Fn14042(m,aB)
a=m.M
goto v
w:V=aF
goto x
y: *(*int32)(unsafe.Add(a,_consts[53]))=44
z=0
goto z
B:return 0
D:i= *(*int32)(unsafe.Add(a,_consts[88]))
if i==0{goto f
}
aT= *_i32(a,uint32(i))
aU= *_i32(a,uint32(i)+16)
Fn38023(m,aU)
a=m.M
aV= *_i32(a,uint32(i)+32)
Fn38023(m,aV)
a=m.M
Fn38023(m,i)
a=m.M
aW=Fn14042(m,aT)
a=m.M
*(*int32)(unsafe.Add(a,_consts[88]))=0
goto f
O:ai=0
aQ= *(*int32)(unsafe.Add(a,_consts[85]))
g= *(*int32)(unsafe.Add(a,_consts[84]))
E=g+1
if E!=0{goto P
}
h=ai
al=ai
Q:if g!=0{goto R
}
S:aR=0
*_u8(a,uint32(h+g))=uint8(aR)
r=Fn37997(m,n)
a=m.M
am=E+r
if uint32(al)<uint32(am){goto T
}
I=h
U:aq=I+g
if r!=0{goto V
}
W:aS=0
*_u8(a,uint32(aq+r))=uint8(aS)
return I
a:goto O
E:ag=0
goto I
F:ae=o
af=0
goto H
P:F=1
G=E<<(uint(F)%32)
if uint32(G)<=uint32(F){goto X
}
aj=G
Y:ak=Fn38022(m,aj)
a=m.M
if ak==0{goto K
}
h=ak
al=G
goto Q
X:aj=F
goto Y
R:base.MemoryCopy(m,h,aQ,g)
goto S
T:H=1
an=am<<(uint(H)%32)
if uint32(an)<=uint32(H){goto Z
}
ao=an
aa:ap=Fn38025(m,h,ao)
a=m.M
if ap==0{goto J
}
I=ap
goto U
Z:ao=H
goto aa
V:base.MemoryCopy(m,aq,n,r)
goto W
b:return 0
}
func Fn14415(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,aj,g,ak,al,am,H,an,ao,ap,aq,ar,h,I,as,at int32
var J,au,K,av,L,aw,N,ax,o,t,u,O,ay,v,P,w int32
var Q,x,az,aA,l,aB,aC,R,aD,aE,y,aF,n,S,i,aG int32
var T,aH,U,V,z,W,p,aI,c,X,aJ,d,j,q,A,r int32
var k,aK,B,Y,C,aL,aM,e,aN,aO,aP,aQ,aR,aS,aT,aU int32
var f,s,D,E,Z,aV,aW,aX,aa,ab,ac,aY,ad,aZ,b,a0 int32
var ae int32
var af,a1,a2,F,ag,ah,a3,ai int64
G=0
aj=m.G0
g=aj-16
m.G0=g
ak= *_i32(a,uint32(l0)+132)
if ak==G{goto e
}
H=G
f:an= *_i32(a,uint32(l0)+176)
if an!=0{goto g
}
h:N= *_i32(a,uint32(l0)+188)
ax= *_i32(a,uint32(l0)+184)
if N==ax{goto i
}
n=N
j: *_i32(a,uint32(l0)+188)=n+24
F=0
*_i64(a,uint32(n)+16)=F
*_i64(a,uint32(n)+8)=F
*_i64(a,uint32(n))=F
S= *_i32(a,uint32(l0)+132)
if S==2147483647{goto k
}
i=1
*_i32(a,uint32(l0)+176)=i
*_i32(a,uint32(l0)+132)=S+i
ag= *_i64(a,uint32(l0)+112)
aG= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=aG+i
T= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=T+i
aH= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=aH-i
U= *_i32(a,uint32(l0)+76)
V=int32(*_i8(a,uint32(U)))
if 0<=V{p=i
goto b
}
z=V&255
if z&224==192{p=2
goto b
}
if z&240==224{p=3
goto b
}
if z&248==240{goto l
}
W=0
m:p=W
b: *_i32(a,uint32(l0)+76)=p+U
*_i64(a,uint32(g))=0
*_i32(a,uint32(g)+8)=0
ah= *_i64(a,uint32(l0)+112)
aI= *_i32(a,uint32(l0)+120)
c=l0+148
X= *_i32(a,uint32(l0)+148)
aJ= *_i32(a,uint32(l0)+140)
if X==aJ{goto n
}
b=X
o: *_i32(a,uint32(c))=b+40
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+36)=aI
*_i32(a,uint32(b)+24)=T
a3= *_i64(a,uint32(g))
*_i64(a,uint32(b)+4)=a3
a0= *_i32(a,uint32(g)+8)
*_i32(a,uint32(b)+12)=a0
ai= -4294967296
*_i64(a,uint32(b)+28)=base.I64_extend_i32_u(base.I32_wrap_i64(ah))|ah&ai
*_i64(a,uint32(b)+16)=base.I64_extend_i32_u(base.I32_wrap_i64(ag))|ag&ai
ae=1
p:m.G0=g+16
return ae
e:al= *_i32(a,uint32(l0)+172)
am= *_i32(a,uint32(l0)+120)
H=base.B2i32(al==am)
goto f
a:ae=0
goto p
g:af= *_i64(a,uint32(l0)+112)
ao= *_i32(a,uint32(l0)+120)
ap= *_i32(a,uint32(l0)+144)
aq= *_i32(a,uint32(l0)+148)
ar= *_i32(a,uint32(l0)+152)
h= *_i32(a,uint32(l0)+188)
I=h-24
as= *_i32(a,uint32(I))
if as==0{goto q
}
at= *_i32(a,uint32(h-20))
if at!=0{J=h-12
a1= *_i64(a,uint32(J))
au= *_i32(a,uint32(J)+8)
*_i32(a,uint32(l0)+40)=au
*_i64(a,uint32(l0)+32)=a1
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
K=l0+112
a2= *_i64(a,uint32(K))
*_i64(a,uint32(l0)+16)=a2
av= *_i32(a,uint32(K)+8)
*_i32(a,uint32(l0)+24)=av
goto a
}
q: *_i32(a,uint32(I))=1
*_i32(a,uint32(h-20))=H
L=h-12
*_i32(a,uint32(L)+8)=ao
aw=base.I32_div_s(aq-ap,int32(40))
*_i32(a,uint32(h-16))=aw+ar
*_i64(a,uint32(L))=base.I64_extend_i32_u(base.I32_wrap_i64(af))|af&-4294967296
goto h
r: *_i32(a,uint32(l0))=1
goto a
i:o=l0+180
t=l0+188
u=l0+184
O=0
ay= *_i32(a,uint32(u))
v= *_i32(a,uint32(o))
P=ay-v
if 1073741822<P{y=O
goto c
}
w=1
Q=P<<(uint(w)%32)
if uint32(Q)<=uint32(w){goto s
}
x=Q
t:if v!=0{goto u
}
aA=Fn38022(m,x)
a=m.M
l=aA
v:if l==0{y=O
goto c
}
aB= *_i32(a,uint32(t))
aC= *_i32(a,uint32(o))
*_i32(a,uint32(t))=l+(aB-aC)
R=1
aD= *_i32(a,uint32(u))
aE= *_i32(a,uint32(o))
*_i32(a,uint32(u))=l+(aD-aE)<<(uint(R)%32)
*_i32(a,uint32(o))=l
y=R
c:if y==0{goto r
}
aF= *_i32(a,uint32(t))
n=aF
goto j
s:x=w
goto t
u:az=Fn38025(m,v,x)
a=m.M
l=az
goto v
k: *_i32(a,uint32(l0))=1
goto a
l:W=4
goto m
w: *_i32(a,uint32(l0))=1
goto a
n:d=l0+136
j=l0+144
q=l0+140
A= *_i32(a,uint32(q))
r= *_i32(a,uint32(c))
k= *_i32(a,uint32(d))
aK= *_i32(a,uint32(j))
if k!=aK{f=A
s=k
D=r
goto d
}
if A!=r{f=A
s=k
D=r
goto d
}
B=1
Y=(r-k)<<(uint(B)%32)
if uint32(Y)<=uint32(B){goto x
}
C=Y
y:if k!=0{goto z
}
aM=Fn38022(m,C)
a=m.M
e=aM
A:if e==0{goto B
}
aN= *_i32(a,uint32(j))
aO= *_i32(a,uint32(d))
*_i32(a,uint32(j))=e+(aN-aO)
aP= *_i32(a,uint32(c))
aQ= *_i32(a,uint32(d))
*_i32(a,uint32(c))=e+(aP-aQ)
aR= *_i32(a,uint32(q))
aS= *_i32(a,uint32(d))
*_i32(a,uint32(q))=e+(aR-aS)<<1
*_i32(a,uint32(d))=e
aT= *_i32(a,uint32(q))
aU= *_i32(a,uint32(c))
f=aT
s=e
D=aU
d:if f==D{goto C
}
D:ad=1
E:if ad==0{goto w
}
aZ= *_i32(a,uint32(c))
b=aZ
goto o
x:C=B
goto y
z:aL=Fn38025(m,k,C)
a=m.M
e=aL
goto A
B:ad=0
goto E
C:E= *_i32(a,uint32(j))
if f==E{goto F
}
Z=f-E
if Z!=0{goto G
}
H:aV= *_i32(a,uint32(d))
aW= *_i32(a,uint32(j))
aX= *_i32(a,uint32(c))
aa=aW
ab=aV
ac=aX
I: *_i32(a,uint32(c))=ac-aa+ab
aY= *_i32(a,uint32(d))
*_i32(a,uint32(j))=aY
goto D
F:aa=f
ab=s
ac=f
goto I
G:base.MemoryCopy(m,s,E,Z)
goto H
}
func Fn14794(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aA,aB,aC,h,S,j,T,U,aD,V,k,W,X,l,Y,D int32
var b,n,Z,aa,o,p,q,r,ab,s,d,t,ac,ad,u,E int32
var ae,v,w,aE,af,ag,ah,e,ai,aj,F,ak,x,al,G,am int32
var H,I,aF,J,c,an,K,L,ao,ap,aq,ar,as,y,at,z int32
var N,A,i,au,f,av,aw,ax,ay,O,P,aG,B,Q,C,R int32
var az,g int32
aA=m.G0
aB=m.G4
if aA-aB<65536{goto c
}
aC=m.G0
h=aC-16
m.G0=h
if uint32(l4)<=7{goto d
}
aD= *_i32(a,uint32(l1))
V=1
k=aD+V
W=k<<(uint(V)%32)
if W!=0{goto e
}
f:X= *_i32(a,uint32(l3))
l=X&15
if 10<uint32(l){goto g
}
*_i32(a,uint32(l2))=l+5
Y=l3+l4
D=4
b=Y-D
n=Y-7
Z=int32(32)<<(uint(l)%32)
aa=1
o=0
p=l3
q=D
r=int32(uint32(X)>>(uint(D)%32))
ab=aa
s=int32(int64(Z)|int64(aa))
d=Z
t=l+6
h:if ab&1==0{goto i
}
J=o
c=p
an=q
K=r
j:L=1
ao=K&(d-L)
ap=d<<(uint(L)%32)-L
aq=ap-s
if uint32(ao)<uint32(aq){goto k
}
ar=K&ap
if d<=ar{goto l
}
as=0
m:y=ar-as
at=t
n:z=1
N=y-z
*_u16(a,uint32(l0+J<<(uint(z)%32)))=uint16(N)
A=J+z
i=an+at
if 0<y{goto o
}
au=N
p:f=au+s
if f<d{goto q
}
aw=d
ax=t
r:if uint32(k)<=uint32(A){B=A
Q=c
C=i
R=f
goto b
}
ay=int32(uint32(i)>>3)
if base.B2i32(uint32(b)<uint32(ay+c))&base.B2i32(uint32(n)<uint32(c))==0{goto s
}
O=(i+(c-b)<<3)&31
P=b
t:aG= *_i32(a,uint32(P))
o=A
p=P
q=O
r=int32(uint32(aG)>>(uint(O)%32))
ab=base.B2i32(N!=0)
s=f
d=aw
t=ax
goto h
c:base.Wasm_trap_unreachable()
for{}
a:m.G0=h+16
return g
d: *_i64(a,uint32(h)+8)=0
if l4!=0{goto u
}
v:S=8
j=Fn14794(m,l0,l1,l2,h+S,S)
a=m.M
if uint32(l4)<uint32(j){goto w
}
T=j
x:if uint32(j)<4294967177{goto y
}
U=j
z:g=U
goto a
u:base.MemoryCopy(m,h+8,l3,l4)
goto v
w:T= -20
goto x
y:U=T
goto z
e:base.MemoryFill(m,l0,int32(0),W)
goto f
g:g= -44
goto a
A:az= -20
if R!=1{g=az
goto a
}
if uint32(k)<uint32(B){goto B
}
if 32<C{g=az
goto a
}
*_i32(a,uint32(l1))=B-1
g=Q+(C+7)>>3-l3
goto a
b:goto A
i:ac=base.I32_ctz(r^ -1| -2147483648)
if 24<=uint32(ac){goto C
}
ah=o
e=p
ai=q
aj=r
F=ac
D:ak=F&30
x=ai+ak+2
al=3
G=int32(uint32(F)>>1)*al+ah+int32(uint32(aj)>>(uint(ak)%32))&al
if uint32(k)<=uint32(G){B=G
Q=e
C=x
R=s
goto b
}
am=int32(uint32(x)>>3)
if base.B2i32(uint32(b)<uint32(am+e))&base.B2i32(uint32(n)<uint32(e))==0{goto E
}
H=((e-b)<<3+x)&31
I=b
F:aF= *_i32(a,uint32(I))
J=G
c=I
an=H
K=int32(uint32(aF)>>(uint(H)%32))
goto j
C:ad=o
u=p
E=q
G:ae=ad+36
if uint32(u)<=uint32(n){goto H
}
v=((u-n)<<3+E)&31
w=b
I:aE= *_i32(a,uint32(w))
af=int32(uint32(aE)>>(uint(v)%32))
ag=base.I32_ctz(af^ -1| -2147483648)
if 23<uint32(ag){ad=ae
u=w
E=v
goto G
}
ah=ae
e=w
ai=v
aj=af
F=ag
goto D
H:v=E
w=u+3
goto I
E:H=x&7
I=e+am
goto F
k:y=ao
at=t-1
goto n
l:as=aq
goto m
o:au=z-y
goto p
q:if f<2{B=A
Q=c
C=i
R=f
goto b
}
av=base.I32_clz(f)
aw=int32(base.Ui32(int32(-2147483648))>>(uint(av)%32))
ax=32-av
goto r
s:O=i&7
P=c+ay
goto t
B:g= -48
goto a
}
func Fn15199(m*base.Module,l0 int32)int32{a:=m.M
var Q,e,R,k,S,T,U,V,W,X,q,r,s,y,h,z int32
var i,A,B,Y,Z,C,aa,t,ab,D,b,ac,u,d,l,n int32
var ad,c,E,v,f,F,ae,G,af,ag,H,ah,ai,aj,w,x int32
var I,g,J,ak,K,al,am,L,an,ao,ap,j,aq,N,o,ar int32
var as,at,au,av,O,P,aw,ax,p int32
_=V
Q=m.G0
e=Q-16
m.G0=e
R=int32(*_u8(a,uint32(l0)+362))
k= *_i32(a,uint32(l0)+36)
S=int32(*_u8(a,uint32(k)+52))
if S&64!=0{q=k
goto g
}
T= *_i32(a,uint32(k)+20)
U= *_i32(a,uint32(k)+16)
if 249<T-U{q=k
goto g
}
V=Fn15280(m,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l0)+36)
q=X
g:r= *_i32(a,uint32(q)+16)
s=int32(*_u8(a,uint32(r)))
if uint32((s&223-65)&255)<26{goto h
}
if s==95{goto h
}
if s!=58{goto i
}
h:if R&8!=0{goto k
}
y=50000
l:h=1
m:z=h+r
i=int32(*_u8(a,uint32(z)))
if uint32((i-48)&255)<10{goto d
}
if uint32((i&223-65)&255)<26{goto d
}
A=i-45
if int32(1)<<(uint(A)%32)&8195!=0{goto n
}
B=0
o:if B!=0{goto d
}
if i==95{goto d
}
if i==0{goto i
}
if 0<=base.I32_extend8_s(i){goto p
}
i:D= *_i32(a,uint32(l0)+360)
b=Fn15284(m,l0,e+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
u=int32(uint32(D)>>17)&1
if u==0{goto q
}
switch b-47{case 0,15:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto r
default:}
if b==32{goto c
}
r:if b<=255{goto s
}
n=1
ad=Fn15188(m,b,24055140)
a=m.M
if ad!=0{c=n
goto a
}
if b==12295{c=n
goto a
}
if uint32(b-19968)<20902{c=n
goto a
}
if uint32(b-12321)<9{c=n
goto a
}
c:c=0
a:E=c
t:if E==0{p=0
goto e
}
v= *_i32(a,uint32(e)+12)
f= *_i32(a,uint32(l0)+36)
F= *_i32(a,uint32(f)+16)
ae=int32(*_u8(a,uint32(F)))
if ae==10{goto u
}
ag= *_i32(a,uint32(f)+32)
*_i32(a,uint32(f)+32)=ag+1
v:if D&524288!=0{goto w
}
H=50000
x: *_i32(a,uint32(f)+16)=v+F
ah=Fn15284(m,l0,e+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
aj=Fn15205(m,ah,u)
a=m.M
if aj!=0{goto y
}
j=v
z:if H<j{goto A
}
N= *_i32(a,uint32(l0)+36)
o= *_i32(a,uint32(N)+16)
ar= *_i32(a,uint32(N)+12)
if o-ar<j{goto B
}
at= *_i32(a,uint32(l0)+296)
au=int32(*_u8(a,uint32(o)))
if au!=10{goto j
}
av=int32(*_u8(a,uint32(o-1)))
if av!=13{goto j
}
O=j^ -1
C:P=Fn15102(m,at,O+o,j)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
if P!=0{p=P
goto e
}
D:Fn15273(m,l0)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
f:p=0
e:m.G0=e+16
return p
b:return 0
k:y=10000000
goto l
p:if uint32(y)<uint32(h){goto E
}
Z= *_i32(a,uint32(l0)+296)
C=Fn15102(m,Z,r,h)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
t= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(t)+16)=z
ab= *_i32(a,uint32(t)+32)
*_i32(a,uint32(t)+32)=ab+h
if C==0{goto D
}
p=C
goto e
d:h=h+1
goto m
n:B=base.B2i32(uint32(A)<=13)
goto o
E:Fn15278(m,l0,110,8941075)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto f
q:switch b-47{case 0,15:goto c
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14:goto F
default:}
if b==32{goto c
}
F:d=1
if uint32(b&-33-65)<26{c=d
goto a
}
if b==58{c=d
goto a
}
if b==95{c=d
goto a
}
if uint32(b-65536)<917504{c=d
goto a
}
if uint32(b-65008)<526{c=d
goto a
}
if uint32(b-63744)<1232{c=d
goto a
}
if uint32(b-12289)<43007{c=d
goto a
}
if uint32(b-11264)<1008{c=d
goto a
}
if uint32(b-8304)<288{c=d
goto a
}
if b&-2==8204{c=d
goto a
}
if uint32(b-895)<7297{c=d
goto a
}
if uint32(b-880)<14{c=d
goto a
}
if uint32(b-248)<520{c=d
goto a
}
if uint32(b-192)<23{c=d
goto a
}
if 31<=uint32(b-216){goto c
}
c=d
goto a
s:l=1
if uint32(b-192)<23{c=l
goto a
}
if uint32(b&-33-65)<26{c=l
goto a
}
if 247<b{c=l
goto a
}
if uint32(b-216)<31{c=l
goto a
}
E=base.B2i32(b==95)|base.B2i32(b==58)
goto t
u:G=1
*_i32(a,uint32(f)+32)=G
af= *_i32(a,uint32(f)+28)
*_i32(a,uint32(f)+28)=af+G
goto v
w:H=10000000
goto x
y:w=v
G:x= *_i32(a,uint32(e)+12)
if w<=x^2147483647{goto H
}
I=0
I:g= *_i32(a,uint32(l0)+36)
J= *_i32(a,uint32(g)+16)
ak=int32(*_u8(a,uint32(J)))
if ak==10{goto J
}
am= *_i32(a,uint32(g)+32)
*_i32(a,uint32(g)+32)=am+1
K:L=w+I
*_i32(a,uint32(g)+16)=x+J
an=Fn15284(m,l0,e+12)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
ap=Fn15205(m,an,u)
a=m.M
if ap!=0{w=L
goto G
}
j=L
goto z
H:I=x
goto I
J:K=1
*_i32(a,uint32(g)+32)=K
al= *_i32(a,uint32(g)+28)
*_i32(a,uint32(g)+28)=al+K
goto K
A:Fn15278(m,l0,110,8941075)
a=m.M
aq=m.ExcPending
if aq!=0{goto b
}
goto f
B:Fn15278(m,l0,1,8669942)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto f
j:O=0-j
goto C
}
func Fn15425(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,a2,c,w,Y,a3,Z,k,a4,q,aa,h,r,a5,ab,ac int32
var x,y,a6,a7,ad,a8,ae,af,ag,ah,z,ai,A,B,a9,ba int32
var aj,bb,ak,al,am,an,C,ao,D,E,bc,bd,ap,be,aq,ar int32
var as,at,bf,bg,au,s,av,aw,ax,i,f,bh,bi,bj,bk,bl int32
var ay,bm,az,g,bn,F,aA,G,H,aB,bo,aC,t,bp,u,aD int32
var I,J,aE,bq,aF,v,aG,br,bs,bt,bu,bv,bw,l,bx,by int32
var aH,bz,bA,bB,bC,bD,bE,bF,n,aI,K,L,N,bG,aJ,aK int32
var O,aL,aM,d,aN,P,Q,R,bH,aO,aP,S,aQ,aR,aS,T int32
var U,V,bI,aT,aU,W,aV,aW,o,aX,j,X,aY,aZ,bJ,bK int32
var bL,bM,a0,a1,bN,e,b int32
p=0
a2=m.G0
c=a2-16
m.G0=c
*_i32(a,uint32(c)+12)=p
w=1
if l2==p{b=w
goto a
}
Y=0
*_i32(a,uint32(l2))=Y
if l0|l1==Y{b=w
goto a
}
if l1!=0{goto o
}
p:if l0!=0{k=l0
goto h
}
Z= *_i32(a,uint32(l1)+32)
if Z!=0{k=Z
goto h
}
aw=0
ax=1
q:i=l1
f=p
r:bh= *_i32(a,uint32(i)+4)
switch bh-1{case 0:goto s
default:o=f
case 16:goto t
}
e:aX= *_i32(a,uint32(i)+20)
if aX!=0{i=aX
f=o
goto r
}
j=o
u:if ax!=0{e=j
goto c
}
X= *_i32(a,uint32(aw)+72)
if X==0{e=j
goto c
}
if j!=0{goto v
}
a0=X
w:a1=Fn15578(m,a0)
a=m.M
bN=m.ExcPending
if bN!=0{goto b
}
if a1!=0{e=a1
goto c
}
b= -1
a:m.G0=c+16
return b
o:a3= *_i32(a,uint32(l1)+4)
if a3==18{b=w
goto a
}
goto p
c: *_i32(a,uint32(l2))=e
b=0
goto a
v:aZ=Fn15467(m,j,X,c+8)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto b
}
bK= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bK].(func(*base.Module,int32))(m,j)
a=m.M
bL=m.ExcPending
if bL!=0{goto b
}
if aZ!=0{b=aZ
goto a
}
bM= *_i32(a,uint32(c)+8)
e=bM
goto c
x:aY= *_i32(a,uint32(k)+72)
if aY!=0{a0=aY
goto w
}
e=p
goto c
h:a4= *_i32(a,uint32(k)+4)
if a4==13{goto y
}
if l1==0{goto x
}
aw=k
ax=0
goto q
y:q=0
aa= *_i32(a,uint32(k)+12)
if aa==q{b=q
goto a
}
h=aa
z:r= *_i32(a,uint32(h)+8)
if r==0{b=q
goto a
}
a5= *_i32(a,uint32(h)+4)
if a5!=1{s=24
goto d
}
ab=12
ac=8792282
if r!=ac{goto A
}
B:ag=0
C:ah=ag
D:if ah==0{s=ab
goto d
}
z= *_i32(a,uint32(h)+8)
ai=9090332
if z!=ai{goto E
}
F:am=0
G:an=am
H:if an==0{s=ab
goto d
}
C= *_i32(a,uint32(h)+8)
ao=8908005
if C!=ao{goto I
}
J:as=0
K:at=as
L:if at!=0{s=24
goto d
}
bf=Fn15422(m,h,8867711,0,c+12)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
if bf<0{goto M
}
au= *_i32(a,uint32(c)+12)
if au!=0{e=au
goto c
}
b=1
goto a
N:b=q
goto a
d:av= *_i32(a,uint32(s+h))
if av!=0{h=av
goto z
}
goto N
A:if r==0{goto O
}
x=r
y=ac
P:a6=int32(*_u8(a,uint32(x)))
a7=int32(*_u8(a,uint32(a6)+uint32(_consts[91])))
ad=int32(*_u8(a,uint32(y)))
a8=int32(*_u8(a,uint32(ad)+uint32(_consts[91])))
ae=a7-a8
if ae!=0{ag=ae
goto C
}
af=1
if ad!=0{x=x+af
y=y+af
goto P
}
goto B
O:ah= -1
goto D
E:if z==0{goto Q
}
A=z
B=ai
R:a9=int32(*_u8(a,uint32(A)))
ba=int32(*_u8(a,uint32(a9)+uint32(_consts[91])))
aj=int32(*_u8(a,uint32(B)))
bb=int32(*_u8(a,uint32(aj)+uint32(_consts[91])))
ak=ba-bb
if ak!=0{am=ak
goto G
}
al=1
if aj!=0{A=A+al
B=B+al
goto R
}
goto F
Q:an= -1
goto H
I:if C==0{goto S
}
D=C
E=ao
T:bc=int32(*_u8(a,uint32(D)))
bd=int32(*_u8(a,uint32(bc)+uint32(_consts[91])))
ap=int32(*_u8(a,uint32(E)))
be=int32(*_u8(a,uint32(ap)+uint32(_consts[91])))
aq=bd-be
if aq!=0{as=aq
goto K
}
ar=1
if ap!=0{D=D+ar
E=E+ar
goto T
}
goto J
S:at= -1
goto L
b:return 0
M:b= -1
goto a
s:az= *_i32(a,uint32(i)+44)
if az==0{o=f
goto e
}
g=az
U:bn= *_i32(a,uint32(g)+36)
if bn==0{goto i
}
F= *_i32(a,uint32(g)+8)
aA=8908005
if F==aA{goto V
}
if F==0{goto W
}
G=F
H=aA
X:aB=int32(*_u8(a,uint32(G)))
bo=int32(*_u8(a,uint32(H)))
if aB!=bo{goto Y
}
aC=1
if aB!=0{G=G+aC
H=H+aC
goto X
}
t=1
f:if t==0{goto i
}
bp= *_i32(a,uint32(g)+36)
u= *_i32(a,uint32(bp)+8)
if u==8994066{goto j
}
aD=8994066
if u==aD{goto Z
}
if u==0{goto aa
}
I=u
J=aD
ab:aE=int32(*_u8(a,uint32(I)))
bq=int32(*_u8(a,uint32(J)))
if aE!=bq{goto ac
}
aF=1
if aE!=0{I=I+aF
J=J+aF
goto ab
}
v=1
g:if v!=0{goto j
}
i:aG= *_i32(a,uint32(g)+24)
if aG!=0{g=aG
goto U
}
o=f
goto e
t:bi= *_i32(a,uint32(i)+64)
if bi==0{j=f
goto u
}
bj= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bj].(func(*base.Module,int32))(m,f)
a=m.M
bk=m.ExcPending
if bk!=0{goto b
}
bl= *_i32(a,uint32(i)+64)
ay=Fn15578(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto b
}
if ay!=0{e=ay
goto c
}
b= -1
goto a
ad:br= *_i32(a,uint32(g)+4)
switch br-2{case 0:goto ae
default:case 14:goto af
}
ag:bx= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bx].(func(*base.Module,int32))(m,f)
a=m.M
by=m.ExcPending
if by!=0{goto b
}
b= -1
goto a
j:goto ad
V:t=1
goto f
W:t=0
goto f
Y:t=0
goto f
Z:v=1
goto g
aa:v=0
goto g
ac:v=0
goto g
ah:if f!=0{goto ai
}
n=l
aj: *_i32(a,uint32(c)+12)=n
aI=9439210
if n==aI{goto k
}
if n==0{goto ak
}
K=n
L=aI
N=6
al:bG=int32(*_u8(a,uint32(K)))
aJ=int32(*_u8(a,uint32(L)))
aK=bG-aJ
if aK!=0{aL=aK
goto am
}
if N==0{goto k
}
O=1
if aJ!=0{K=K+O
L=L+O
N=N-O
goto al
}
k:aL=0
am:aM=aL
an:d= *_i32(a,uint32(c)+12)
if aM==0{e=d
goto c
}
aN=9439218
if d==aN{goto l
}
if d==0{goto ao
}
P=d
Q=aN
R=5
ap:bH=int32(*_u8(a,uint32(P)))
aO=int32(*_u8(a,uint32(Q)))
aP=bH-aO
if aP!=0{aQ=aP
goto aq
}
if R==0{goto l
}
S=1
if aO!=0{P=P+S
Q=Q+S
R=R-S
goto ap
}
l:aQ=0
aq:aR=aQ
ar:if aR==0{e=d
goto c
}
aS=9361285
if d==aS{goto m
}
if d==0{goto as
}
T=d
U=aS
V=3
at:bI=int32(*_u8(a,uint32(T)))
aT=int32(*_u8(a,uint32(U)))
aU=bI-aT
if aU!=0{aV=aU
goto au
}
if V==0{goto m
}
W=1
if aT!=0{T=T+W
U=U+W
V=V-W
goto at
}
m:aV=0
au:aW=aV
av:if aW==0{e=d
goto c
}
o=d
goto e
n:if l!=0{goto ah
}
goto ag
af:bu= *_i32(a,uint32(g)+48)
bv=Fn15578(m,bu)
a=m.M
bw=m.ExcPending
if bw!=0{goto b
}
l=bv
goto n
ae:bs=Fn15408(m,g)
a=m.M
bt=m.ExcPending
if bt!=0{goto b
}
l=bs
goto n
ai:aH=Fn15467(m,f,l,c+8)
a=m.M
bz=m.ExcPending
if bz!=0{goto b
}
bA= *_i32(a,uint32(c)+12)
bB= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bB].(func(*base.Module,int32))(m,bA)
a=m.M
bC=m.ExcPending
if bC!=0{goto b
}
bD= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[bD].(func(*base.Module,int32))(m,l)
a=m.M
bE=m.ExcPending
if bE!=0{goto b
}
if aH!=0{b=aH
goto a
}
bF= *_i32(a,uint32(c)+8)
n=bF
goto aj
ak:aM= -1
goto an
ao:aR= -1
goto ar
as:aW= -1
goto av
}
func Fn15485(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var G,H,I,d,e,f,J,K,L,N,O,P,n,o,p,q int32
var g,h,r,s,t,u,v,w,Q,R,S,T,x,U,V,W int32
var y,X,Y,z,Z,i,A,j,aa,ab,ac,b,B,ad,C,ae int32
var k,D,l,af,ag,ah,c,E,ai,F,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
_,_=R,V
G=m.G0
H=m.G4
if G-H<65536{goto e
}
I=m.G0
m.G0=I-32
if l2==0{goto a
}
d=Fn37997(m,l0)
a=m.M
e=l1-d
if e<=49{goto f
}
if l3!=0{goto g
}
h:O= *_i32(a,uint32(l2))
switch O-1{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
default:}
b:F=Fn37997(m,l0)
a=m.M
if uint32(l1-F)<3{goto a
}
if l3!=0{goto m
}
n:ak= *_i32(a,uint32(l2)+4)
switch ak-2{case 0:goto o
case 1:goto p
case 2:goto q
default:}
a:ar=m.G0
m.G0=ar+32
return
e:base.Wasm_trap_unreachable()
for{}
f:if e<5{goto a
}
f=l0+d
J=int32(*_u8(a,uint32(f-1)))
if J==46{goto a
}
K=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
*_u8(a,uint32(f)+4)=uint8(K)
L= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(f))=L
goto a
g:N=40
*_u16(a,uint32(l0+d))=uint16(N)
goto h
l:C= *_i32(a,uint32(l2)+12)
ae= *_i32(a,uint32(C))
Fn15485(m,l0,l1,C,base.B2i32(uint32(ae-3)<2))
a=m.M
k=Fn37997(m,l0)
a=m.M
D=l1-k
if D<=49{goto r
}
*_i32(a,uint32(l0+k))=2128928
c= *_i32(a,uint32(l2)+16)
E= *_i32(a,uint32(c))
if E!=3{goto s
}
t:Fn15485(m,l0,l1,c,1)
a=m.M
goto b
k:z= *_i32(a,uint32(l2)+12)
Z= *_i32(a,uint32(z))
Fn15485(m,l0,l1,z,base.B2i32(uint32(Z-3)<2))
a=m.M
i=Fn37997(m,l0)
a=m.M
A=l1-i
if A<=49{goto u
}
*_i32(a,uint32(l0+i))=2108448
b= *_i32(a,uint32(l2)+16)
B= *_i32(a,uint32(b))
if B!=4{goto v
}
w:Fn15485(m,l0,l1,b,1)
a=m.M
goto b
j:n= *_i32(a,uint32(l2)+8)
if n==0{goto x
}
o=Fn37997(m,n)
a=m.M
p=0
if p<o{goto y
}
q=p
z:g=q
A:h= *_i32(a,uint32(l2)+24)
if h!=0{goto B
}
v=g
C:if v+10<=e{goto D
}
W=Fn37997(m,l0)
a=m.M
y=W+l0
X=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
*_u8(a,uint32(y)+4)=uint8(X)
Y= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(y))=Y
goto a
i:P=Fn37997(m,l0)
a=m.M
*_i64(a,uint32(P+l0))=18388512781062179
goto b
x:g=0
goto A
y:q=o
goto z
B:if h==0{goto E
}
r=Fn37997(m,h)
a=m.M
s=0
if s<r{goto F
}
t=s
G:u=t
H:v=u+g+1
goto C
E:u=0
goto H
F:t=r
goto G
D:w= *_i32(a,uint32(l2)+24)
if w!=0{goto I
}
J:x= *_i32(a,uint32(l2)+8)
if x==0{goto b
}
U=Fn37997(m,l0)
a=m.M
V=Fn37991(m,U+l0,x)
a=m.M
goto b
I:Q=Fn37997(m,l0)
a=m.M
R=Fn37991(m,Q+l0,w)
a=m.M
S=Fn37997(m,l0)
a=m.M
T=58
*_u16(a,uint32(S+l0))=uint16(T)
goto J
u:if A<5{goto a
}
j=l0+i
aa=int32(*_u8(a,uint32(j-1)))
if aa==46{goto a
}
ab=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
*_u8(a,uint32(j)+4)=uint8(ab)
ac= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(j))=ac
goto a
c:Fn15485(m,l0,l1,b,0)
a=m.M
goto b
v:if B==2{goto c
}
ad= *_i32(a,uint32(b)+4)
if ad==1{goto c
}
goto w
r:if D<5{goto a
}
l=l0+k
af=int32(*_u8(a,uint32(l-1)))
if af==46{goto a
}
ag=int32(*(*uint8)(unsafe.Add(a,_consts[92])))
*_u8(a,uint32(l)+4)=uint8(ag)
ah= *(*int32)(unsafe.Add(a,_consts[93]))
*_i32(a,uint32(l))=ah
goto a
d:Fn15485(m,l0,l1,c,0)
a=m.M
goto b
s:if E==2{goto d
}
ai= *_i32(a,uint32(c)+4)
if ai==1{goto d
}
goto t
m:aj=41
*_u16(a,uint32(l0+F))=uint16(aj)
goto n
q:ap=Fn37997(m,l0)
a=m.M
aq=43
*_u16(a,uint32(ap+l0))=uint16(aq)
goto a
p:an=Fn37997(m,l0)
a=m.M
ao=42
*_u16(a,uint32(an+l0))=uint16(ao)
goto a
o:al=Fn37997(m,l0)
a=m.M
am=63
*_u16(a,uint32(al+l0))=uint16(am)
goto a
}
func Fn15821(m*base.Module,l0 int32,l1 int32){a:=m.M
var e,am,an,ao,ap,aq,ar,x,y,z,A,B,j,C,D,E int32
var F,G,c,as,b,at,H,k,l,I,au,av,J,K,L,N int32
var n,o,aw,ax,O,f,P,ay,p,h,q,az,r,Q,R,d int32
var s,t,g,aA,S,u,aB,aC,aD,v,T,U,V,W,aE,X int32
var aF,Y,Z,aa,ab,ac,ad,i,ae,af,aG,aH,ag,aI,aJ,w int32
var ah,ai,aK,aL,aM,aN,aO,aP,aj,ak,aQ,al,aR,aS,aT,aU int32
e=0
am=m.G0
an=m.G4
if am-an<65536{goto h
}
ao=m.G0
m.G0=ao-32
if l1==0{goto c
}
ap= *_i32(a,uint32(l1))
switch ap-4{case 0,14:goto i
default:}
c:aU=m.G0
m.G0=aU+32
return
h:base.Wasm_trap_unreachable()
for{}
j:aj=0
ak= *_i32(a,uint32(l0)+12)
if ak==aj{goto k
}
al=aj
l:aR= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=aR+1
aS= *_i32(a,uint32(l0))
Fn15147(m,ak,al,aS,18,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
goto c
i:aq=int32(*_u8(a,uint32(l1)+50))
if aq&32!=0{goto c
}
ar= *_i32(a,uint32(l0)+36)
if ar!=0{goto c
}
x= *_i32(a,uint32(l1)+36)
if x==0{goto m
}
y=x
z=e
n:A=z+1
B= *_i32(a,uint32(y)+32)
if B!=0{y=B
z=A
goto n
}
j=A
o:C= *_i32(a,uint32(l1)+24)
if C!=0{goto p
}
c=j
q:as= *(*int32)(unsafe.Add(a,_consts[94]))
b=m.T0[as].(func(*base.Module,int32)int32)(m,c<<2)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if b==0{goto j
}
H= *_i32(a,uint32(l1)+36)
if H!=0{goto r
}
L=e
s:N= *_i32(a,uint32(l1)+24)
if N!=0{goto t
}
u:if c==0{goto d
}
f=e
v:P=b+f<<2
ay= *_i32(a,uint32(P))
if ay==0{goto e
}
if f==0{goto e
}
p=0
w:h= *_i32(a,uint32(b+p<<2))
if h==0{goto b
}
q= *_i32(a,uint32(P))
if q==0{goto b
}
az= *_i32(a,uint32(q))
if az==0{goto b
}
r= *_i32(a,uint32(h))
if r==0{goto b
}
Q=h+4
if r!=0{goto x
}
R=0
y:d=q
s=r
t=R
g=Q
f:if t==0{goto z
}
aB= *_i32(a,uint32(d))
aC=Fn15825(m,aB,s)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{goto A
}
v= *_i32(a,uint32(g))
T=g+4
if v==0{Y=d
Z=v
aa=T
goto g
}
U=d
V=v
W=T
B:d=U
s=V
t=1
g=W
goto f
m:j=e
goto o
p:D=C
E=j
C:F=E+1
G= *_i32(a,uint32(D)+32)
if G!=0{D=G
E=F
goto C
}
c=F
goto q
a:return
r:k=H
l=b
I=e
D:au=Fn15824(m,l0,k,1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(l))=au
J=I+1
K= *_i32(a,uint32(k)+32)
if K!=0{k=K
l=l+4
I=J
goto D
}
L=J
goto s
t:n=N
o=b+L<<2
E:aw=Fn15824(m,l0,n,1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
*_i32(a,uint32(o))=aw
O= *_i32(a,uint32(n)+32)
if O!=0{n=O
o=o+4
goto E
}
goto u
d:aM= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aM].(func(*base.Module,int32))(m,b)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=int32(*_u16(a,uint32(l1)+50))
aP=aO|32
*_u16(a,uint32(l1)+50)=uint16(aP)
goto c
F:ad=0
if c!=1{goto G
}
ah=ad
H:ai= *_i32(a,uint32(b+ah<<2))
if ai==0{goto d
}
aK= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aK].(func(*base.Module,int32))(m,ai)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto d
e:ac=f+1
if ac!=c{f=ac
goto v
}
goto F
b:ab=p+1
if ab!=f{p=ab
goto w
}
goto e
x:R=1
goto y
g:d=Y
s=Z
t=0
g=aa
goto f
A:aE= *_i32(a,uint32(l1)+4)
X=0
Fn15809(m,l0,aE,1040,9743692,X,X)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
z:aA= *_i32(a,uint32(d)+4)
if aA==0{goto b
}
S=d+4
u= *_i32(a,uint32(h))
if u==0{Y=S
Z=u
aa=g
goto g
}
U=S
V=u
W=Q
goto B
G:i=b
ae=ad
I:af= *_i32(a,uint32(i))
if af!=0{goto J
}
K:ag= *_i32(a,uint32(i+4))
if ag!=0{goto L
}
M:w=ae+2
if c&-2!=w{i=i+8
ae=w
goto I
}
if c&1==0{goto d
}
ah=w
goto H
J:aG= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aG].(func(*base.Module,int32))(m,af)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto K
L:aI= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aI].(func(*base.Module,int32))(m,ag)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto M
k:aQ= *_i32(a,uint32(l0)+4)
al=aQ
goto l
}
func Fn16223(m*base.Module,l0 int32,l1 int32){a:=m.M
var z,ab,ac,ad,d,ae,t,af,A,ag,B,ah,ai,h,C,D int32
var E,F,G,u,aj,H,I,v,J,ak,w,x,K,al,am,an int32
var e,L,N,O,ao,P,Q,ap,o,aq,p,i,R,y,S,T int32
var U,ar,c,V,j,W,as,X,f,at,au,Y,av,aw,k,q int32
var ax,ay,az,Z,l,n,aA,aB,aa,aC,b,aD,aE,aF,r,aG int32
var aH,aI,s,aJ,aK,aL,aM,aN int32
var g int64
z=0
ab=m.G0
ac=m.G4
if ab-ac<65536{goto j
}
ad=m.G0
d=ad-32
m.G0=d
if l0==0{goto d
}
if l1!=2{goto k
}
t= *_i32(a,uint32(l0)+20)
if t<=1{goto l
}
A= *_i32(a,uint32(l0)+16)
if A!=0{goto m
}
n:B=t-1
*_i32(a,uint32(l0)+20)=B
ah= *_i32(a,uint32(l0)+28)
F=t
G=B
u=ah
o:aj= *_i32(a,uint32(u+F<<2-8))
H=aj
I=u
v=G
p: *_i32(a,uint32(l0)+16)=H
J=I+v<<2
ak= *_i32(a,uint32(J))
*_i32(a,uint32(J))=0
w=v
x=ak
q:K= *_i32(a,uint32(l0)+16)
if K==0{e=w
goto h
}
al= *_i32(a,uint32(K))
if al==4{e=w
goto h
}
Fn16215(m,l0,1)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(l0)+20)
e=an
h:if e<=0{goto r
}
L=1
N=e-L
*_i32(a,uint32(l0)+20)=N
O= *_i32(a,uint32(l0)+28)
if e!=L{goto s
}
P=0
t: *_i32(a,uint32(l0)+16)=P
Q=O+N<<2
ap= *_i32(a,uint32(Q))
*_i32(a,uint32(Q))=0
o=ap
u:aq= *_i32(a,uint32(l0)+8)
if aq!=0{goto e
}
p= *_i32(a,uint32(o)+24)
i= *_i32(a,uint32(x)+24)
R=0
if p==R{goto b
}
if i==0{goto b
}
y=Fn37997(m,i)
a=m.M
if y<=0{goto v
}
S=int32(*_u8(a,uint32(p)))
if S==0{goto b
}
T=0
if T<y{goto w
}
U=T
x:ar=int32(*_u8(a,uint32(i)))
c=p
V=S
y:if V&255!=ar{goto i
}
if c==i{goto z
}
j=0
A:W=int32(*_u8(a,uint32(c+j)))
as=int32(*_u8(a,uint32(i+j)))
if W!=as{goto i
}
if j==U-1{goto B
}
if W!=0{j=j+1
goto A
}
f=c
c:if f==0{goto C
}
Y= *_i32(a,uint32(o)+24)
av=Fn15577(m,Y,f-Y)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=av
D:if k==0{goto E
}
Z= *_i32(a,uint32(l0)+12)
if Z==0{goto f
}
l= *_i32(a,uint32(Z)+200)
if l==0{goto f
}
n= *_i32(a,uint32(l)+4)
if n==0{goto f
}
*_i32(a,uint32(n))=4
aA= *_i32(a,uint32(n)+24)
*_i32(a,uint32(l)+4)=aA
*_i32(a,uint32(n)+24)=k
aB= *_i32(a,uint32(l)+16)
*_i32(a,uint32(l)+16)=aB-1
s=n
g:Fn16145(m,l0,s)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
e:aK= *_i32(a,uint32(l0)+12)
Fn16146(m,aK,o)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0)+12)
Fn16146(m,aM,x)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
d:m.G0=d+32
return
j:base.Wasm_trap_unreachable()
for{}
k: *_i32(a,uint32(d)+16)=8536904
Fn16140(m,l0,12,9742251,d+16)
a=m.M
ae=m.ExcPending
if ae==0{goto d
}
a:return
l: *_i32(a,uint32(d))=8648501
Fn16140(m,l0,23,9742251,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto d
F:Fn16215(m,l0,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h= *_i32(a,uint32(l0)+20)
if h<=0{goto G
}
C=1
D=h-C
*_i32(a,uint32(l0)+20)=D
E= *_i32(a,uint32(l0)+28)
if h==C{H=z
I=E
v=0
goto p
}
F=h
G=D
u=E
goto o
m:ag= *_i32(a,uint32(A))
if ag!=4{goto F
}
goto n
G:w=h
x=z
goto q
r:o=0
goto u
s:ao= *_i32(a,uint32(O+e<<2-8))
P=ao
goto t
b:f=R
goto c
v:f=p
goto c
w:U=y
goto x
i:X=int32(*_u8(a,uint32(c)+1))
if X!=0{c=c+1
V=X
goto y
}
goto b
z:f=c
goto c
B:f=c
goto c
C:at=Fn15578(m,9844351)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
k=at
goto D
E: *_i32(a,uint32(l0)+8)=15
q= *_i32(a,uint32(l0)+12)
if q==0{goto e
}
ax= *_i32(a,uint32(q)+132)
ay= *_i32(a,uint32(q)+128)
Fn15147(m,ax,0,ay,12,q+136)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto e
f:aa=0
aC= *(*int32)(unsafe.Add(a,_consts[94]))
b=m.T0[aC].(func(*base.Module,int32)int32)(m,48)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if b!=0{goto H
}
aE= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[aE].(func(*base.Module,int32))(m,k)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
*_i32(a,uint32(l0)+8)=15
r= *_i32(a,uint32(l0)+12)
if r==0{s=aa
goto g
}
aG= *_i32(a,uint32(r)+132)
aH= *_i32(a,uint32(r)+128)
Fn15147(m,aG,0,aH,12,r+136)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
s=aa
goto g
H:g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+16)=g
*_i64(a,uint32(b)+8)=g
*_i32(a,uint32(b)+24)=k
*_i32(a,uint32(b))=4
s=b
goto g
}
func Fn16231(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,S,T,U,b,u,V,v,W,w,X,Y,x,Z,aa,h int32
var y,z,A,ab,B,C,D,E,ac,F,p,q,ad,ae,i,af int32
var ag,ah,j,G,H,k,I,r,J,s,K,L,N,O,P,t int32
var ai,aj,l,ak,al,Q,g,d,am,an,R,ao,c,ap,n,aq int32
var ar,as,o,at,au int32
var e int64
f=0
S=m.G0
T=m.G4
if S-T<65536{goto i
}
U=m.G0
b=U-48
m.G0=b
u=0
*_i32(a,uint32(b)+44)=u
if l0==u{goto b
}
if l1!=1{goto j
}
v= *_i32(a,uint32(l0)+20)
if v<=0{goto k
}
w= *_i32(a,uint32(l0)+16)
if w==0{goto c
}
X= *_i32(a,uint32(w))
if X!=4{goto l
}
h=v
m:y=1
z=h-y
*_i32(a,uint32(l0)+20)=z
A= *_i32(a,uint32(l0)+28)
if h!=y{goto n
}
B=f
o: *_i32(a,uint32(l0)+16)=B
C=A+z<<2
D= *_i32(a,uint32(C))
E=0
*_i32(a,uint32(C))=E
ac= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(ac)+4)
if F==E{l=f
goto f
}
p= *_i32(a,uint32(D)+24)
q=F
p:ad=Fn15422(m,q,8859716,8994066,b+44)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if 0<=ad{goto g
}
*_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{goto g
}
af= *_i32(a,uint32(i)+132)
ag= *_i32(a,uint32(i)+128)
Fn15147(m,af,0,ag,12,i+136)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
g:j= *_i32(a,uint32(b)+44)
if j!=0{goto q
}
G= *_i32(a,uint32(q)+20)
if G!=0{q=G
goto p
}
l=f
f:ak= *_i32(a,uint32(l0)+12)
Fn16146(m,ak,D)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Q= *_i32(a,uint32(l0)+12)
if Q==0{goto d
}
g= *_i32(a,uint32(Q)+200)
if g==0{goto d
}
d= *_i32(a,uint32(g)+4)
if d==0{goto d
}
*_i32(a,uint32(d)+8)=l
*_i32(a,uint32(d))=2
am= *_i32(a,uint32(d)+24)
*_i32(a,uint32(g)+4)=am
*_i32(a,uint32(d)+24)=0
an= *_i32(a,uint32(g)+16)
*_i32(a,uint32(g)+16)=an-1
o=d
e:Fn16145(m,l0,o)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=b+48
return
i:base.Wasm_trap_unreachable()
for{}
j: *_i32(a,uint32(b)+32)=8536904
Fn16140(m,l0,12,9742251,b+32)
a=m.M
V=m.ExcPending
if V==0{goto b
}
a:return
k: *_i32(a,uint32(b))=8648501
Fn16140(m,l0,23,9742251,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
c: *_i32(a,uint32(b)+16)=8922361
Fn16140(m,l0,11,9742251,b+16)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
l:Fn16215(m,l0,1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
x= *_i32(a,uint32(l0)+16)
if x==0{goto c
}
Z= *_i32(a,uint32(x))
if Z!=4{goto c
}
aa= *_i32(a,uint32(l0)+20)
h=aa
goto m
n:ab= *_i32(a,uint32(A+h<<2-8))
B=ab
goto o
q:if p==0{t=f
goto h
}
H=int32(*_u8(a,uint32(p)))
if H==0{goto r
}
k=0
I=H
s:r=I&255
if uint32(r-97)<26{goto t
}
J=r
u:s=int32(*_u8(a,uint32(k+j)))
if uint32(s-97)<26{goto v
}
K=s
w:if J!=K{t=f
goto h
}
L=k+1
N=int32(*_u8(a,uint32(k+(p+1))))
if N!=0{k=L
I=N
goto s
}
O=L
x:P=int32(*_u8(a,uint32(j+O)))
t=base.B2i32(P==0)|base.B2i32(P==45)
h:ai= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[ai].(func(*base.Module,int32))(m,j)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
l=t
goto f
r:O=0
goto x
t:J=r&95
goto u
v:K=s&95
goto w
d:R=0
ao= *(*int32)(unsafe.Add(a,_consts[94]))
c=m.T0[ao].(func(*base.Module,int32)int32)(m,48)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if c!=0{goto y
}
*_i32(a,uint32(l0)+8)=15
n= *_i32(a,uint32(l0)+12)
if n==0{o=R
goto e
}
aq= *_i32(a,uint32(n)+132)
ar= *_i32(a,uint32(n)+128)
Fn15147(m,aq,0,ar,12,n+136)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
o=R
goto e
y:e=0
*_i64(a,uint32(c)+8)=e
*_i64(a,uint32(c))=e
*_i64(a,uint32(c)+40)=e
*_i64(a,uint32(c)+32)=e
*_i64(a,uint32(c)+24)=e
*_i64(a,uint32(c)+16)=e
*_i32(a,uint32(c)+8)=l
*_i32(a,uint32(c))=2
o=c
goto e
}
func Fn16380(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,au,p,Q,B,e,av,q,aw,ax,ay,R,az,i,j,aA int32
var S,aB,T,n,C,r,aC,aD,aE,s,aF,aG,U,V,aH,W int32
var aI,aJ,aK,X,aL,D,aM,E,f,aN,aO,d,aP,aQ,aR,F int32
var aS,aT,aU,aV,aW,aX,G,aY,aZ,a0,Y,a1,Z,a2,aa,a3 int32
var a4,a5,ab,a6,H,b,a7,t,ac,I,a8,ad,ae,af,ag,ah int32
var ai,a9,J,ba,bb,aj,bc,ak,K,u,bd,be,bf,v,bg,bh int32
var L,N,al,bi,bj,bk,O,bl,bm,am,o,w,bn,bo,bp,x int32
var an,bq,ao,ap,br,aq,bs,bt,P,bu,bv,ar,bw,bx,g,k int32
var h,l,y,z,A,by,as,at,bz int32
c=0
au=m.G0
p=au-16
m.G0=p
if l0!=0{goto o
}
Q=l1+216
p:B= *_i32(a,uint32(Q))
e= *_i32(a,uint32(B))
if l0!=0{goto q
}
q=l1
r:aw= *_i32(a,uint32(e))
if aw==0{goto s
}
i=l2&4
if i!=0{goto t
}
X= *_i32(a,uint32(B)+60)
if X==0{goto u
}
D=X
v:if l2&1==0{E=c
f=D
goto h
}
aM= *_i32(a,uint32(e)+8)
E=aM
f=D
h:aN= *_i32(a,uint32(q))
aO= *_i32(a,uint32(q)+672)
d=Fn19918(m,aN,aO)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
if d==0{goto w
}
aT= *_i32(a,uint32(e))
aU=Fn19921(m,d,f,aT,E)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
if aU==0{goto x
}
aZ= *_i32(a,uint32(B)+16)
a0= *_i32(a,uint32(d)+20)
Fn19941(m,a0,aZ&196608)
a=m.M
Y=Fn19905(m,d)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if l2&8==0{goto i
}
if 0<Y{goto i
}
Z=2
if l2&16==0{H=Z
goto j
}
Fn17914(m)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
H=Z
j:b=Fn19915(m,d)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
t=0
if b==t{J=t
goto k
}
ac= *_i32(a,uint32(b))
if ac==0{J=t
goto k
}
I= *_i32(a,uint32(b)+4)
a8= *_i32(a,uint32(I))
ad=1
ae=ac-ad
if ae!=0{goto y
}
ah=ad
ai=t
z: *_i32(a,uint32(b))=ai
a9= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=ah|base.B2i32(a9!=0)
J=a8
k:Fn20024(m,J)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if l2&2==0{goto c
}
if b==0{goto A
}
bb= *_i32(a,uint32(b))
aj=bb
B:if aj<=0{goto c
}
if b==0{goto C
}
bc= *_i32(a,uint32(b))
ak=bc
D:K=ak-1
u=0
if b==u{v=u
goto d
}
if K<0{v=u
goto d
}
bd= *_i32(a,uint32(b))
if bd<=K{v=u
goto d
}
be= *_i32(a,uint32(b)+4)
bf= *_i32(a,uint32(be+K<<2))
v=bf
d:bg=Fn19724(m,v)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
if bg&8192==0{goto c
}
L=0
if b==L{O=L
goto l
}
N= *_i32(a,uint32(b))
if N==0{O=L
goto l
}
al=N-1
*_i32(a,uint32(b))=al
bi= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+8)=base.B2i32(bi!=0)|base.B2i32(N<3)
bj= *_i32(a,uint32(b)+4)
bk= *_i32(a,uint32(bj+al<<2))
O=bk
l:Fn20024(m,O)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
c:if b==0{goto E
}
bm= *_i32(a,uint32(b))
am=bm
F:if am<=0{ar=H
goto m
}
o=0
G:w=0
if b==w{x=w
goto e
}
if o<0{x=w
goto e
}
bn= *_i32(a,uint32(b))
if bn<=o{x=w
goto e
}
bo= *_i32(a,uint32(b)+4)
bp= *_i32(a,uint32(bo+o<<2))
x=bp
e:an=Fn16638(m,l0,l1,x,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if an==1{goto H
}
Fn17928(m)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn17929(m,9121103,1180,8749427)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
P=0
Fn17930(m,20,an,P,P)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
Fn19522(m,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
g=P
k=f
h=d
l=i
b:if l==0{as=g
at=h
goto I
}
y=g
z=k
A=h
f:Fn19852(m,z)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
as=y
at=A
I:Fn19920(m,at)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
m.G0=p+16
return as
o:Q=l0+1784
goto p
q:av= *_i32(a,uint32(l0)+4)
q=av
goto r
s:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9121103,1104,8749427)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
R=0
Fn17930(m,20,179,R,R)
a=m.M
az=m.ExcPending
if az==0{g=c
k=c
h=c
l=l2&4
goto b
}
a:return 0
t:j=Fn19847(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if j==0{goto J
}
S= *_i32(a,uint32(e)+8)
if S==0{goto K
}
aB= *_i32(a,uint32(S))
T=aB
L:if T<=0{goto n
}
n=c
M:C= *_i32(a,uint32(e)+8)
r=0
if C==r{s=r
goto g
}
if n<0{s=r
goto g
}
aC= *_i32(a,uint32(C))
if aC<=n{s=r
goto g
}
aD= *_i32(a,uint32(C)+4)
aE= *_i32(a,uint32(aD+n<<2))
s=aE
g:aF=Fn19857(m,j,s)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF!=0{goto N
}
y=c
z=j
A=c
goto f
J:y=c
z=0
A=c
goto f
n:aI= *_i32(a,uint32(e))
aJ=Fn19857(m,j,aI)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
if aJ!=0{E=c
f=j
goto h
}
y=c
z=j
A=c
goto f
K:T= -1
goto L
N:U=n+1
V= *_i32(a,uint32(e)+8)
if V==0{goto O
}
aH= *_i32(a,uint32(V))
W=aH
P:if U<W{n=U
goto M
}
goto n
O:W= -1
goto P
u:aL= *_i32(a,uint32(q)+20)
D=aL
goto v
w:Fn17928(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
Fn17929(m,9121103,1132,8749427)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
F=0
Fn17930(m,20,524299,F,F)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
g=0
k=f
h=F
l=i
goto b
x:Fn17928(m)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn17929(m,9121103,1136,8749427)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
G=0
Fn17930(m,20,524299,G,G)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
g=G
k=f
h=d
l=i
goto b
i:if 0<Y{H=1
goto j
}
aa= *_i32(a,uint32(d)+100)
Fn17928(m)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
Fn17929(m,9121103,1154,8749427)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if uint32(aa)<=103{goto Q
}
ab=8646597
R: *_i32(a,uint32(p))=ab
Fn17930(m,20,134,8608511,p)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
g=0
k=f
h=d
l=i
goto b
Q:a5= *_i32(a,uint32(aa<<2)+uint32(_consts[95]))
ab=a5
goto R
y:af=ae<<2
if af!=0{goto S
}
T:ag= *_i32(a,uint32(b))
ah=base.B2i32(ag<3)
ai=ag-1
goto z
S:base.MemoryCopy(m,I,I+4,af)
goto T
A:aj= -1
goto B
C:ak= -1
goto D
m:bw= *_i32(a,uint32(e)+8)
Fn19522(m,bw)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
*_i32(a,uint32(e)+8)=b
g=ar
k=f
h=d
l=i
goto b
E:am= -1
goto F
H:ao=1
ap=o+ao
if b==0{goto U
}
br= *_i32(a,uint32(b))
aq=br
V:if ap<aq{o=ap
goto G
}
ar=ao
goto m
U:aq= -1
goto V
}
func Fn16710(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32,l11 int32,l12 int32,l13 int32,l14 int32,l15 int32,l16 int32)int32{a:=m.M
var b,q,h,d,g,r,s,t,u,v,w,x,y,z,A,B int32
var C,D,E,F,i,j,k,G,H,l,n,c,I,J,K,L int32
var N,O,P,Q,R,S,T,U,V,o,e,f,W,X,p,Y int32
var Z int32
b=Fn18827(m,2688,9125522,1213)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(l16))=0
if b!=0{goto i
}
o= -2
j:return o
a:return 0
d:Fn16711(m,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return-2
b:Fn17928(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn17929(m,9125522,f,8653354)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
p=0
Fn17930(m,20,e,p,p)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto d
i: *_i32(a,uint32(b)+2500)=16384
if l12==0{goto g
}
h= *_i32(a,uint32(l12))
if h==0{goto g
}
d=l12
g=h
k:r=Fn37990(m,g,8772048)
a=m.M
if r==0{goto l
}
u=Fn37990(m,g,8763120)
a=m.M
if u==0{goto m
}
x=Fn37990(m,g,9142882)
a=m.M
if x==0{goto n
}
A=Fn37990(m,g,9117882)
a=m.M
if A==0{goto o
}
D=Fn37990(m,g,8967346)
a=m.M
if D!=0{goto p
}
E=Fn18895(m,d,b+2592)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto c
}
e=316
f=1260
goto b
g: *_i32(a,uint32(b)+2612)=l7
*_i32(a,uint32(b)+24)=l5
*_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+16)=l3
*_i32(a,uint32(b)+12)=l2
*_i32(a,uint32(b)+4)=l1
*_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+2460)= -1
*_i32(a,uint32(b)+28)=l8
*_i32(a,uint32(b)+2440)=240
if l5==0{goto q
}
r:if l10!=0{goto s
}
t:G= *_i32(a,uint32(b)+40)
Fn17223(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(b)+40)=l10
if l9!=0{goto u
}
v: *_i32(a,uint32(b)+36)=l9
if l11!=0{goto w
}
x: *_i32(a,uint32(b)+2660)=l15
*_i32(a,uint32(b)+44)=l11
if l14==0{goto h
}
c=l14
e:I= *_i32(a,uint32(c))
switch I{case 0:goto h
case 1:goto y
case 2:goto z
case 3:goto A
case 4:goto B
default:}
C:c=c+8
goto e
c:i=d+20
j= *_i32(a,uint32(i))
if j!=0{d=i
g=j
goto k
}
goto g
l:s=Fn18895(m,d,b+2584)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if s!=0{goto c
}
e=316
f=1232
goto b
m:v=Fn18900(m,d,b+2500)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v!=0{goto c
}
e=316
f=1239
goto b
n:y=Fn18900(m,d,b+2504)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y!=0{goto c
}
e=316
f=1246
goto b
o:B=Fn18895(m,d,b+2588)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B!=0{goto c
}
e=316
f=1253
goto b
p:e=323
f=1264
goto b
q: *_i32(a,uint32(b)+2608)=1
goto r
s:k= *_i32(a,uint32(l10)+52)
*_i32(a,uint32(l10)+52)=k+1
if base.B2i32(0<k)==0{goto d
}
goto t
u:l= *_i32(a,uint32(l9)+52)
*_i32(a,uint32(l9)+52)=l+1
if base.B2i32(0<l)==0{goto d
}
goto v
w:n= *_i32(a,uint32(l11)+52)
*_i32(a,uint32(l11)+52)=n+1
if base.B2i32(0<n)==0{goto d
}
goto x
h:O=Fn16709(m,b,l13)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto D
}
Q=int32(*_u8(a,uint32(b)+49))
if Q&8!=0{goto f
}
R= *_i32(a,uint32(b)+12)
if 769<R{goto f
}
S=Fn18072(m,l6,9260975)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto f
}
U=Fn18072(m,l6,9389800)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U!=0{goto f
}
*_i32(a,uint32(b)+2472)=1
f: *_i32(a,uint32(l16))=b
o=1
goto j
B:N= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+2676)=N
goto C
A:L= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+2672)=L
c=c+8
goto e
z:K= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+2668)=K
c=c+8
goto e
y:J= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+2664)=J
c=c+8
goto e
D:e=316
f=1320
goto b
}
func Fn16972(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,l,n,f,g,o,p,q,r,s,h,t,u,v,w,x int32
var b,y,i,j,z,A,B,C,d,D,E,c,F,G,H,I int32
var k,J int32
e= *_i32(a,uint32(l0)+12)
l= *_i32(a,uint32(e)+116)
n= *_i32(a,uint32(l)+40)
f=n&8
if f!=0{goto d
}
g= *_i32(a,uint32(e))
if g<772{goto d
}
if g==65536{goto d
}
o= *_i32(a,uint32(l0)+116)
switch o-1{case 0:goto j
default:case 29,30:goto k
case 32:goto l
case 39,52:goto e
case 49:goto m
}
a:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto f
}
Fn17929(m,9123781,326,8717884)
a=m.M
I=m.ExcPending
if I!=0{goto f
}
k=0
Fn16899(m,l0,10,244,k,k)
a=m.M
J=m.ExcPending
if J!=0{goto f
}
return 0
d:y= *_i32(a,uint32(l0)+116)
switch y{case 0,1,23:goto n
default:case 29:goto o
case 30:goto p
case 32:goto q
case 33:goto r
case 34:goto s
case 35:goto t
case 40:goto u
}
c:if l1!=257{goto a
}
if f==0{goto a
}
*_i32(a,uint32(l0)+52)=3
d=0
*_i32(a,uint32(l0)+180)=d
if l0==d{c=d
goto g
}
D= *_i32(a,uint32(l0))
if D!=0{c=d
goto g
}
E= *_i32(a,uint32(l0)+40)
c=E
g:F= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=F& -16
G= *_i32(a,uint32(c)+28)
*_i32(a,uint32(c)+28)=G|9
return 0
b: *_i32(a,uint32(l0)+116)=b
return 1
j:v= *_i32(a,uint32(l0)+168)
if v==11{goto a
}
if l1!=11{goto h
}
w= *_i32(a,uint32(l0)+2616)
if w!=4{goto h
}
b=30
goto b
l:if l1!=20{goto a
}
b=36
goto b
k:h= *_i32(a,uint32(l0)+1896)
t= *_i32(a,uint32(h)+668)
if t!=0{goto i
}
u= *_i32(a,uint32(h)+672)
if u!=0{goto i
}
if l1!=20{goto a
}
b=36
goto b
e:s= *_i32(a,uint32(l0)+688)
if s!=0{goto v
}
if l1!=20{goto a
}
b=36
goto b
m:p= *_i32(a,uint32(l0)+1856)
if p==1{goto w
}
q= *_i32(a,uint32(l0)+2232)
if q!=2{goto e
}
r=int32(*_u8(a,uint32(l0)+225))
if r&32!=0{goto e
}
if l1!=5{goto a
}
b=53
goto b
w:if l1!=1{goto a
}
b=22
goto b
v:if l1!=11{goto a
}
b=30
goto b
i:if l1!=15{goto a
}
b=33
goto b
h:if l1!=24{goto a
}
x=int32(*_u8(a,uint32(l0)+225))
if x&32!=0{goto a
}
b=48
goto b
u:if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=35
return 1
s:if l1!=20{goto c
}
*_i32(a,uint32(l0)+116)=36
return 1
t:C= *_i32(a,uint32(l0)+904)
if C!=0{goto x
}
if l1!=20{goto c
}
*_i32(a,uint32(l0)+116)=36
return 1
r:if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=35
return 1
q:j= *_i32(a,uint32(l0)+1896)
z= *_i32(a,uint32(j)+668)
if z==0{goto y
}
z:B= *_i32(a,uint32(l0)+144)
if B==0{goto A
}
B:if l1!=257{goto a
}
*_i32(a,uint32(l0)+116)=35
return 1
p:if l1!=16{goto c
}
*_i32(a,uint32(l0)+116)=32
return 1
o:i= *_i32(a,uint32(l0)+688)
if l1==16{goto C
}
if l1!=11{goto c
}
if i==0{goto c
}
*_i32(a,uint32(l0)+116)=30
return 1
n:if l1!=1{goto c
}
*_i32(a,uint32(l0)+116)=22
return 1
C:if i!=0{goto a
}
*_i32(a,uint32(l0)+116)=32
return 1
A:if l1!=15{goto c
}
*_i32(a,uint32(l0)+116)=33
return 1
y:A= *_i32(a,uint32(j)+672)
if A==0{goto B
}
goto z
x:if l1!=67{goto c
}
*_i32(a,uint32(l0)+116)=34
return 1
f:return 0
}
func Fn17095(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,u,v,c,i,w,j,b,k,x,y,z,A,B,C,d int32
var D,E,l,F,G,H,I,J,K,L,n,N,O,P,Q,R int32
var o,e,S,T,f,U,V,p,W,q,g,r,X,h,Y,Z int32
var aa,ab,s,ac,ad,ae,af,ag,ah,ai int32
_,_=I,ad
t=m.G0
u=m.G4
if t-u<65536{goto g
}
v=m.G0
m.G0=v-32
if l0==0{goto a
}
c= *_i32(a,uint32(l1)+16)
i=int32(*_u8(a,uint32(l1)))
if i!=0{goto h
}
i:if c!=0{goto j
}
k:b=0
l:switch i{case 0:goto m
case 1,6:goto n
case 2:goto o
default:case 4:goto p
case 5:goto d
}
a:ai=m.G0
m.G0=ai+32
return
g:base.Wasm_trap_unreachable()
for{}
q:Fn18774(m,9436453,9131542,90)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
h:w= *_i32(a,uint32(l0))
if w==0{goto a
}
goto i
j:j= *_i32(a,uint32(c)+16)
if j!=0{b=j
goto l
}
goto k
n:O=Fn17133(m,l0,-1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
if O!=0{goto r
}
if b!=0{goto s
}
t:if l0==0{goto c
}
o= *_i32(a,uint32(l0))
if o==0{goto c
}
e= *_i32(a,uint32(l1)+16)
if e==0{goto c
}
S=int32(*_u8(a,uint32(e)+4))
if S&2==0{goto c
}
T= *_i32(a,uint32(e)+20)
f=o+T
U= *_i32(a,uint32(f))
Fn18829(m,U,9127103,157)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(f)+8)=1
*_i64(a,uint32(f))=0
c:p= *_i32(a,uint32(l1)+12)
if 0<p{goto u
}
v:if b!=0{goto w
}
e:if l2!=0{goto a
}
af= *_i32(a,uint32(l0))
Fn18829(m,af,9131542,119)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0))=0
goto a
p:if c==0{goto a
}
n= *_i32(a,uint32(c)+8)
if n==0{goto a
}
m.T0[n].(func(*base.Module,int32,int32))(m,l0,l1)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
goto a
o:if b!=0{goto x
}
y:B= *_i32(a,uint32(l0))
C= *_i32(a,uint32(l1)+4)
d= *_i32(a,uint32(B+C))
if d<0{goto f
}
D= *_i32(a,uint32(l1)+12)
if D<=d{goto f
}
E= *_i32(a,uint32(l1)+8)
l=E+d*20
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(l)+8)
Fn17096(m,F+G,l)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
f:if b!=0{goto z
}
A:if l2!=0{goto a
}
K= *_i32(a,uint32(l0))
Fn18829(m,K,9131542,75)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
*_i32(a,uint32(l0))=0
goto a
d:Fn17097(m,l0,l1,l2)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
goto a
m:k= *_i32(a,uint32(l1)+8)
if k==0{goto d
}
Fn17096(m,l0,k)
a=m.M
x=m.ExcPending
if x==0{goto a
}
b:return
x:z=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,l0,l1,0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
if z==2{goto a
}
goto y
z:I=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,3,l0,l1,0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto A
r:if l2!=0{goto q
}
*_i32(a,uint32(l0))=0
goto a
s:Q=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,2,l0,l1,0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if Q==2{goto a
}
goto t
u:W= *_i32(a,uint32(l1)+8)
q=20
g=W+p*q-q
r=0
B:X= *_i32(a,uint32(l0))
h=Fn17135(m,X,g,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
if h!=0{goto C
}
D:s=r+1
ac= *_i32(a,uint32(l1)+12)
if s<ac{g=g-20
r=s
goto B
}
goto v
C:Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(h)+8)
Fn17096(m,Z+aa,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
goto D
w:ad=m.T0[b].(func(*base.Module,int32,int32,int32,int32)int32)(m,3,l0,l1,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto e
goto e
}
func Fn17096(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,c,i,h,e,b,o,j,d,f,p,q,r,g,s,t int32
var u,v,k,w,l,x,y,z,A,B int32
n=m.G0
c=n-16
m.G0=c
i= *_i32(a,uint32(l1))
h=i&4096
if h!=0{goto c
}
e=l0
d:if i&6!=0{goto e
}
y= *_i32(a,uint32(l1)+16)
z=m.T0[y].(func(*base.Module)int32)(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17095(m,e,z,h)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
f:m.G0=c+16
return
c: *_i32(a,uint32(c)+12)=l0
e=c+12
goto d
e:b= *_i32(a,uint32(e))
if b==0{goto g
}
o= *_i32(a,uint32(b))
j=o
h:if 0<j{goto i
}
j:Fn19439(m,b)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
*_i32(a,uint32(e))=0
goto f
g:j= -1
goto h
i:d=0
k:f=0
if b==f{g=f
goto b
}
if d<0{g=f
goto b
}
p= *_i32(a,uint32(b))
if p<=d{g=f
goto b
}
q= *_i32(a,uint32(b)+4)
r= *_i32(a,uint32(q+d<<2))
g=r
b: *_i32(a,uint32(c)+8)=g
s= *_i32(a,uint32(l1)+16)
t=m.T0[s].(func(*base.Module)int32)(m)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
Fn17095(m,c+8,t,h)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
k=d+1
if b==0{goto l
}
w= *_i32(a,uint32(b))
l=w
m:if k<l{d=k
goto k
}
goto j
a:return
l:l= -1
goto m
}
func Fn17556(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,z,A,B,C,D,E,F,G,H,I,J,b,n,K,o int32
var L,N,O,h,P,p,Q,R,S,T,U,V,W,i,X,Y int32
var Z,aa,e,q,ab,ac,ad,g,ae,af,ag,ah,ai,aj,ak,j int32
var al,am,an,ao,ap,aq,ar,f,k,as,at,au,r,av,aw,ax int32
var ay,l,az,c,s,t,aA,aB,u,aC,aD,aE,v,aF,aG,aH int32
var w,aI,x int32
var y,aJ,aK int64
d= *_i32(a,uint32(l0)+32)
z=Fn18588(m,d,9328846)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if z==0{goto d
}
e:D=Fn17558(m,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return base.B2i32(0<D)
f:F=Fn18588(m,d,9328761)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if F==0{goto g
}
h:J=m.G0
b=J-224
m.G0=b
switch l1{case 0:goto i
case 1:goto j
default:}
Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9134415,287,8750511)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
l=0
Fn17930(m,46,125,l,l)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
c=l
b:m.G0=b+224
return base.B2i32(0<c)
a:return 0
d:B=Fn18588(m,d,9323131)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto f
}
goto e
k:s= *_i32(a,uint32(d)+8)
if s!=0{goto l
}
m:aA=Fn17558(m,l0,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
return base.B2i32(0<aA)
g:H=Fn18588(m,d,9207618)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H==0{goto k
}
goto h
i: *_i32(a,uint32(b)+220)=1
e= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+76)=b+80
q=b+216
if q!=0{goto n
}
o:if e==0{goto c
}
ac=Fn19387(m,e,b+220)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac<=0{goto p
}
g=0
ae= *_i32(a,uint32(b)+220)
switch ae-1{case 0:goto c
default:c=g
goto b
case 5:goto q
}
j:n= *_i32(a,uint32(l0)+40)
K= *_i32(a,uint32(n)+64)
o=b+32
if o!=0{goto r
}
s:N= *_i32(a,uint32(b)+32)
O= *_i32(a,uint32(N))
h=Fn19065(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if h==912{goto t
}
T=Fn18588(m,K,9207618)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto u
}
if h==6{c=1
goto b
}
Y=Fn19074(m,h,0,b+80)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+80)
c=base.B2i32(Y!=0)&base.B2i32(aa==6)
goto b
r:L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(o))=L
goto s
t:p=0
Q= *_i32(a,uint32(b)+32)
R=Fn19308(m,p,n,Q,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=base.B2i32(0<R)
goto b
u:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9134415,264,8410495)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
i=0
Fn17930(m,4,144,i,i)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=i
goto b
n:ab= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(q))=ab
goto o
q:ak= *_i32(a,uint32(e)+16)
if ak==0{goto v
}
f=b+32
*_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=128
*_i32(a,uint32(f)+8)=b+80
*_i32(a,uint32(f)+4)=5
*_i32(a,uint32(f))=9021160
k=b+12
*_i32(a,uint32(k)+16)=0
y=0
*_i64(a,uint32(k)+8)=y
*_i64(a,uint32(k))=y
as= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+68)=as
aJ= *_i64(a,uint32(b)+20)
*_i64(a,uint32(b)+60)=aJ
aK= *_i64(a,uint32(b)+12)
*_i64(a,uint32(b)+52)=aK
at=Fn18630(m,e,b+32)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{c=g
goto b
}
r= *_i32(a,uint32(b)+48)
if r==0{c=g
goto b
}
av=Fn17138(m,b+216,b+76,r)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c=base.B2i32(av!=0)
goto b
c:af= *_i32(a,uint32(b)+216)
ag=Fn19055(m,6)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn17141(m,af,ag,5,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
goto b
p:c=0
goto b
v:j=Fn19307(m,e)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if j==0{c=g
goto b
}
am= *_i32(a,uint32(b)+216)
an=Fn19055(m,912)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=Fn17141(m,am,an,16,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap!=0{c=1
goto b
}
Fn17052(m,j)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c=0
goto b
w:u=m.T0[t].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,5,l1,l0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if u== -2{goto x
}
if u<=0{goto y
}
x=1
z:return x
l:t= *_i32(a,uint32(s)+92)
if t!=0{goto w
}
goto m
x:Fn17928(m)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
Fn17929(m,9132289,284,8785820)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
v=0
Fn17930(m,46,125,v,v)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
return 0
y:Fn17928(m)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
Fn17929(m,9132289,288,8785820)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
w=0
Fn17930(m,46,111,w,w)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
x=0
goto z
}
func Fn17950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,s,b,t,u,v,w,x,y,l,z,n,A,B,j,f int32
var h,g,c,i,d,C,D,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,e,o,aa,ab int32
var p,ac,q,r,ad,ae,af,ag,ah int32
k=0
s= *_i32(a,uint32(l1)+8)
b=Fn18827(m,64,9124327,312)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
if b!=0{goto g
}
h:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9124327,338,8775460)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l=0
Fn17930(m,6,524294,l,l)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
return 0
i: *_i32(a,uint32(b))=l0
*_i32(a,uint32(b)+12)=l2
n=Fn18744(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(b)+4)=n
if n!=0{goto j
}
k:q= *_i32(a,uint32(b)+16)
r=1
*_i32(a,uint32(b)+16)=q-r
if q<=r{goto l
}
e:return 0
a:return 0
g: *_i32(a,uint32(b)+16)=1
u=Fn18966(m,l2)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if u!=0{goto i
}
Fn18829(m,b,9124327,320)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto h
j:B= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+8)=B
j=0
f=j
h=j
g=j
c=s
i=k
d=k
c:C= *_i32(a,uint32(c))
switch C{case 0:goto m
case 1:goto n
case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
case 8:goto u
case 9:goto v
case 10:goto w
case 11:goto x
default:e=d
}
b:c=c+8
d=e
goto c
m:if h!=2{goto d
}
switch g{case 0,2:goto y
default:}
d:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9124327,435,8775460)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
p=0
Fn17930(m,6,193,p,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto k
f:e=d+1
goto b
x:Y= *_i32(a,uint32(b)+60)
if Y!=0{e=d
goto b
}
Z= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+60)=Z
goto f
w:W= *_i32(a,uint32(b)+56)
if W!=0{e=d
goto b
}
X= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+56)=X
goto f
v:U= *_i32(a,uint32(b)+52)
if U!=0{e=d
goto b
}
V= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+52)=V
c=c+8
i=i+1
goto c
u:S= *_i32(a,uint32(b)+48)
if S!=0{e=d
goto b
}
T= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+48)=T
c=c+8
i=i+1
goto c
t:Q= *_i32(a,uint32(b)+44)
if Q!=0{e=d
goto b
}
R= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+44)=R
c=c+8
goto c
s:O= *_i32(a,uint32(b)+40)
if O!=0{e=d
goto b
}
P= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+40)=P
h=h+1
c=c+8
goto c
r:L= *_i32(a,uint32(b)+36)
if L!=0{e=d
goto b
}
N= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+36)=N
f=f+1
c=c+8
goto c
q:J= *_i32(a,uint32(b)+32)
if J!=0{e=d
goto b
}
K= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+32)=K
f=f+1
c=c+8
goto c
p:H= *_i32(a,uint32(b)+28)
if H!=0{e=d
goto b
}
I= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+28)=I
g=g+1
c=c+8
goto c
o:F= *_i32(a,uint32(b)+24)
if F!=0{e=d
goto b
}
G= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+24)=G
g=g+1
c=c+8
goto c
n:D= *_i32(a,uint32(b)+20)
if D!=0{e=d
goto b
}
E= *_i32(a,uint32(c+4))
*_i32(a,uint32(b)+20)=E
h=h+1
c=c+8
goto c
y:switch f{case 0,2:default:goto d
}
o=2
if base.B2i32(g!=o)&base.B2i32(f!=o)!=0{goto d
}
if i&-3!=0{goto d
}
if d&-3!=0{goto d
}
return b
l:ad= *_i32(a,uint32(b)+4)
Fn18829(m,ad,9124327,454)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+12)
Fn18963(m,af)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn18829(m,b,9124327,457)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto e
goto e
}
func Fn18511(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var u,b,n,v,w,x,i,h,y,z,A,j,k,B,C,D int32
var E,F,G,H,I,J,K,L,N,O,o,P,g,p,Q,f int32
var R,q,r,d,S,T,U,V,W,X,Y,e,s,Z,aa,ab int32
var ac,ad,ae,t,l,c int32
var af,ag int64
u=m.G0
b=u-48
m.G0=b
n=Fn18496(m,l0,l1)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if n<=0{c=n
goto b
}
switch l0-1{case 0:goto g
default:case 7:goto h
}
e:f=Fn18495(m,l0,l1,l2)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if f<=0{c=f
goto b
}
q= *_i32(a,uint32(l2)+4)
if base.B2i32(l0==7)&base.B2i32(q==2)==0{goto i
}
j:r=0
d= *_i32(a,uint32(l2)+24)
S=Fn37990(m,d,9417523)
a=m.M
if S==r{e=r
goto c
}
T=Fn37990(m,d,8926596)
a=m.M
if T==0{e=1
goto c
}
U=Fn37990(m,d,8693970)
a=m.M
if U==0{e=2
goto c
}
V=Fn37990(m,d,8695574)
a=m.M
if V==0{e=3
goto c
}
W=Fn37990(m,d,9422546)
a=m.M
if W==0{e=4
goto c
}
X=Fn37990(m,d,8543719)
a=m.M
if X==0{e=5
goto c
}
Y=Fn37990(m,d,0)
a=m.M
if Y!=0{goto k
}
e=6
c:s= *_i32(a,uint32(e<<3)+uint32(_consts[96]))
if l0==2{goto l
}
*_i32(a,uint32(l2)+20)=s
l=f
f: *_i32(a,uint32(l2)+24)=0
c=l
b:m.G0=b+48
return c
a:return 0
h:A= *_i32(a,uint32(l2)+4)
if A!=1{goto e
}
j=l2+20
k= *_i32(a,uint32(l2)+32)
B= *_i32(a,uint32(k)+4)
switch B-1{case 0:goto m
case 1:goto n
default:}
C= *_i32(a,uint32(j))
switch C-1{case 0:g=0
goto d
default:case 2:goto o
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
}
Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9131175,1327,8969415)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l2)+4)
K= *_i32(a,uint32(l2)+20)
*_i32(a,uint32(b)+24)=K
*_i32(a,uint32(b)+20)=8
*_i32(a,uint32(b)+16)=J
Fn17930(m,4,118,9098121,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
c= -2
goto b
g:w= *_i32(a,uint32(l2)+4)
switch w-1{case 0:goto t
case 1:default:goto e
}
i= *_i32(a,uint32(l2)+32)
h=b+28
y= *_i32(a,uint32(l1)+28)
*_i64(a,uint32(h)+12)= -4294967292
*_i32(a,uint32(h)+8)=l2+20
*_i32(a,uint32(h)+4)=1
*_i32(a,uint32(h))=y
z= *_i32(a,uint32(b)+44)
*_i32(a,uint32(i)+16)=z
af= *_i64(a,uint32(b)+36)
*_i64(a,uint32(i)+8)=af
ag= *_i64(a,uint32(b)+28)
*_i64(a,uint32(i))=ag
c=1
goto b
t: *_i32(a,uint32(l2)+20)=50
x= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+36)=x
*_i32(a,uint32(l2)+24)=l2+40
goto e
d:p= *_i32(a,uint32(g<<3)+uint32(_consts[97]))
*_i32(a,uint32(l2)+24)=p
Q=Fn37997(m,p)
a=m.M
*_i32(a,uint32(l2)+20)=Q
goto e
r:g=5
goto d
q:g=4
goto d
p:g=2
goto d
o:g=1
goto d
s:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9131175,1337,8969415)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
o=0
Fn17930(m,6,147,o,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c= -2
goto b
n:F=Fn18900(m,k,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
c=F
goto b
m:D=Fn18895(m,k,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
c=D
goto b
i:if l0!=2{c=f
goto b
}
if q!=1{c=f
goto b
}
goto j
k:Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9131175,1357,8969415)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l2)+4)
ad= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(b)+8)=ad
*_i32(a,uint32(b)+4)=l0
*_i32(a,uint32(b))=ac
Fn17930(m,4,118,8617873,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
t= -2
*_i32(a,uint32(l2)+20)=t
l=t
goto f
l:Z= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(Z))=s
l=f
goto f
}
func Fn21721(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var C,b,c,D,E,F,l,G,k,H,n,q,I,J,o,K int32
var L,N,r,O,P,Q,R,p,S,T,U,i,V,W,X,h int32
var Y,Z,aa,ab,ac,ad,ae,s,af,ag,ah,ai,aj,ak,al,d int32
var am,t,e,an,ao,ap,aq,u,ar,as,at,au,av,aw,ax,ay int32
var az,aA,aB,v,w,x,y,aC,aD,aE,aF,aG,aH,f,g,aI int32
var aJ,aK,z,A,B,aL,aM,j int32
C=m.G0
b=C-32
m.G0=b
c= *_i32(a,uint32(l0)+4)
D= *_i32(a,uint32(c)+24)
if uint32(D)<=1{goto d
}
k= *_i32(a,uint32(c)+12)
H= *_i32(a,uint32(k)+16)
n=H+32
if l1==0{goto e
}
q= *_i32(a,uint32(c)+8)
I= *_i32(a,uint32(q)+20)
J= *_i32(a,uint32(k)+8)
o= *_i32(a,uint32(k)+20)
if l2!=0{goto f
}
g:if I+J!=l4{goto h
}
p=c+12
*_i32(a,uint32(b)+28)=32
S= *_i32(a,uint32(k)+16)
T= *_i32(a,uint32(k)+8)
U= *_i32(a,uint32(q)+20)
i=0
V= *_i32(a,uint32(c))
W= *_i32(a,uint32(c)+16)
X= *_i32(a,uint32(c)+4)
h=Fn18623(m,V,W,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if h==0{f=i
g=i
goto b
}
Z=Fn18415(m,h,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z<=0{goto i
}
ab=Fn18416(m,h,l1+S*o,b+28,l3+o*T,U)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab<=0{goto j
}
ad= *_i32(a,uint32(b)+28)
if ad!=32{goto k
}
Fn18622(m,h)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
s= *_i32(a,uint32(c)+12)
af= *_i32(a,uint32(s)+16)
*_i32(a,uint32(b)+28)=af
ag= *_i32(a,uint32(c)+8)
ah= *_i32(a,uint32(ag)+20)
ai= *_i32(a,uint32(s)+8)
aj= *_i32(a,uint32(c))
ak= *_i32(a,uint32(c)+20)
al= *_i32(a,uint32(c)+4)
d=Fn18623(m,aj,ak,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if d==0{goto l
}
e=Fn18566(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if e==0{goto m
}
ao= *_i32(a,uint32(c)+20)
ap=Fn18559(m,e,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if ap<=0{f=d
g=e
goto b
}
u=1-o
ar=Fn18595(m,e,l3+ah*u,ai)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar<=0{f=d
g=e
goto b
}
at=Fn18398(m,d)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at<=0{f=d
g=e
goto b
}
av=Fn18399(m,d,e)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av<=0{f=d
g=e
goto b
}
ax=Fn18400(m,d,l1+u<<5,b+28)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if ax<=0{f=d
g=e
goto b
}
az= *_i32(a,uint32(b)+28)
aA= *_i32(a,uint32(p))
aB= *_i32(a,uint32(aA)+16)
if az==aB{goto n
}
v=359
w=d
x=e
y=p
o:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9126335,v,8893321)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE= *_i32(a,uint32(y))
aF= *_i32(a,uint32(aE))
*_i32(a,uint32(b))=aF
aG= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+4)=aG
Fn17930(m,57,786691,8442625,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
f=w
g=x
b:aI= *_i32(a,uint32(p))
aJ= *_i32(a,uint32(aI)+16)
Fn18832(m,l1,aJ+32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
z=i
A=f
B=g
p:Fn18622(m,A)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn18570(m,B)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
j=z
c:m.G0=b+32
return j
d:Fn17928(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
Fn17929(m,9126335,298,8893321)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
l=0
Fn17930(m,57,128,l,l)
a=m.M
G=m.ExcPending
if G==0{j=l
goto c
}
a:return 0
e:if l2!=0{*_i32(a,uint32(l2))=n
j=1
goto c
}
j=0
goto c
f:K= *_i32(a,uint32(l2))
if!(uint32(K)<uint32(n)){*_i32(a,uint32(l2))=n
goto g
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9126335,313,8893321)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
r=0
Fn17930(m,57,106,8795320,r)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
j=r
goto c
h:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9126335,320,8893321)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(b)+16)=l4
Fn17930(m,57,251,8442494,b+16)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
j=0
goto c
i:f=h
g=i
goto b
j:f=h
g=i
goto b
k:v=337
w=h
x=i
y=c+8
goto o
l:t=0
f=t
g=t
goto b
m:f=d
g=0
goto b
n:z=1
A=d
B=e
goto p
}
func Fn22596(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var c,P,b,G,d,f,g,h,i,j,p,q,r,s,Q,R int32
var S,T,U,y,V,W,X,t,u,v,w,k,l,n,o,H int32
var I,z,A,B,C,Y,Z,aa,E,ab,ac,ad,ae,F,af,ag int32
var ah,ai,x,aj,ak,J,D,al,am,K,L,an,ao,ap,aq,ar int32
var as,N,at,O,au,av,aw,ax,ay,az,e int32
_=aw
c=0
P=m.G0
b=P-48
m.G0=b
if l0==c{goto i
}
if l1==0{z=c
A=c
B=c
C=c
goto f
}
G= *_i32(a,uint32(l1))
if G==0{z=c
A=c
B=c
C=c
goto f
}
d=l1
f=G
g=c
h=c
i=c
j=c
p=c
q=c
r=c
s=c
j:Q=int32(*_u8(a,uint32(f)))
switch Q-101{case 0:goto k
default:t=g
u=h
v=i
w=j
k=p
l=q
n=r
o=s
case 4:goto l
case 11:goto m
case 14:goto n
}
c:H=d+20
I= *_i32(a,uint32(H))
if I!=0{d=H
f=I
g=t
h=u
i=v
j=w
p=k
q=l
r=n
s=o
goto j
}
z=k
A=l
B=n
C=o
f:Y= *_i32(a,uint32(l0)+8)
if Y==1{goto g
}
if B!=0{goto o
}
p:if A==0{goto g
}
ad= *_i32(a,uint32(l0)+20)
Fn18829(m,ad,9131400,318)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
F=0
*_i32(a,uint32(l0)+20)=F
af=Fn18912(m,A,l0+20,F)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{e=F
goto b
}
g:if z==0{goto h
}
ah=Fn18895(m,z,l0+40)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto h
}
e=0
b:m.G0=b+48
return e
i:e=0
goto b
d:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9112225,y,8673554)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+32)=f
Fn17930(m,57,252,9040380,b+32)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
e=0
goto b
q:if h==0{t=g
u=d
v=i
w=j
k=p
l=q
n=r
o=d
goto c
}
y=80
goto d
e:t=g
u=h
v=i
w=j
k=p
l=q
n=r
o=s
goto c
n:U=Fn37990(m,8519929,f+1)
a=m.M
if U==0{goto q
}
goto e
m:T=Fn37990(m,8594314,f+1)
a=m.M
if T!=0{goto e
}
if i==0{t=g
u=h
v=d
w=j
k=p
l=q
n=d
o=s
goto c
}
y=69
goto d
l:S=Fn37990(m,8916610,f+1)
a=m.M
if S!=0{goto e
}
if j==0{t=g
u=h
v=i
w=d
k=p
l=d
n=r
o=s
goto c
}
y=58
goto d
k:R=Fn37990(m,8518839,f+1)
a=m.M
if R!=0{goto e
}
if g==0{t=d
u=h
v=i
w=j
k=d
l=q
n=r
o=s
goto c
}
y=47
goto d
a:return 0
o:Z= *_i32(a,uint32(l0)+24)
Fn18829(m,Z,9131400,312)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
E=0
*_i32(a,uint32(l0)+24)=E
ab=Fn18912(m,B,l0+24,E)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{e=E
goto b
}
goto p
h:if C==0{goto r
}
x=0
*_i32(a,uint32(b)+44)=x
*_i32(a,uint32(b)+40)=x
*_i32(a,uint32(b)+36)=x
aj=Fn18931(m,C,b+44,b+40)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{e=x
goto b
}
J= *_i32(a,uint32(b)+40)
if J<0{e=x
goto b
}
D=Fn19980(m,b+44,J)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D==0{e=x
goto b
}
am= *_i32(a,uint32(l0)+8)
if am!=1{goto s
}
N= *_i32(a,uint32(l0))
if N==0{goto t
}
at= *_i32(a,uint32(N)+4)
O=at
u:au=Fn19820(m,D,O,0,b+36)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
*_i32(a,uint32(b))=au
aw=Fn17239(m,l0+20,9,8426651,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
v:Fn19982(m,D)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az= *_i32(a,uint32(b)+36)
if az==0{e=0
goto b
}
r:e=1
goto b
s:K=0
L=Fn19864(m,D,K,K)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9131400,342,8568212)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+20)=L
*_i32(a,uint32(b)+16)=aq
Fn17930(m,57,222,8607359,b+16)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn18829(m,L,9131400,344)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto v
t:O=0
goto u
}
func Fn23275(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var ae,b,t,af,i,u,ag,ah,ai,aj,c,ak,al,am,v,an int32
var ao,w,x,y,z,A,f,n,ap,aq,j,B,C,D,E,o int32
var F,G,H,g,d,p,ar,as,at,au,av,I,J,K,L,N int32
var O,P,Q,R,S,T,k,q,r,U,V,W,h,e,s,aw int32
var ax,ay,az,aA,X,Y,Z,aa,aB,l,ab,aC,aD,ac int32
var aE,ad int64
ae=m.G0
b=ae-272
m.G0=b
t= *_i32(a,uint32(l0)+12)
af= *_i32(a,uint32(l0)+16)
if af==0{goto e
}
w=t
f:x=int32(*_u8(a,uint32(w)+68))
if x==2{goto g
}
y=15618
h:if x==1{goto i
}
z=y
j: *_i32(a,uint32(l0)+40)=z
A= *_i32(a,uint32(l1))
base.MemoryFill(m,b,int32(0),int32(256))
if A!=0{goto k
}
l:T=0
k=T
q=T
m:r= *_i32(a,uint32(b+q<<2))
if r==0{l=k
goto b
}
if k==0{goto n
}
U=0
*_i32(a,uint32(b)+268)=U
*_i32(a,uint32(b)+264)=U
V=k
W=b+268
h=r
o:e=V
s=W
p:aw= *_i32(a,uint32(e))
ax= *_i32(a,uint32(h))
ay= *_i32(a,uint32(l0)+40)
az=m.T0[ay].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b+264,e+8,aw,h+8,ax)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if 0<az{goto q
}
*_i32(a,uint32(s))=e
X=e+4
Y= *_i32(a,uint32(e)+4)
if Y!=0{e=Y
s=X
goto p
}
*_i32(a,uint32(X))=h
r:aB= *_i32(a,uint32(b)+268)
l=aB
b:ab=q+1
if ab!=64{k=l
q=ab
goto m
}
*_i32(a,uint32(l1))=l
aC= *_i32(a,uint32(l0)+16)
aD=int32(*_u8(a,uint32(aC)+23))
ac=aD
s:m.G0=b+272
return ac
t: *_i32(a,uint32(l0)+16)=0
ac=7
goto s
e:i= *_i32(a,uint32(t)+28)
aE=int64(*_u16(a,uint32(i)+6))
ad=aE*40+72
u= *_i32(a,uint32(i)+12)
if u!=0{goto u
}
ai=Fn22859(m,ad)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c=ai
v:if c==0{goto t
}
*_i32(a,uint32(c))=i
ak=int32(*_u16(a,uint32(i)+6))
al=ak+1
*_u16(a,uint32(c)+20)=uint16(al)
*_i32(a,uint32(l0)+16)=c
am=0
*_u8(a,uint32(c)+23)=uint8(am)
*_i32(a,uint32(c)+4)=c+32
v= *_i32(a,uint32(l0)+12)
an= *_i32(a,uint32(v)+28)
ao=int32(*_u16(a,uint32(an)+6))
*_u16(a,uint32(c)+20)=uint16(ao)
w=v
goto f
u:ag=Fn22872(m,u,ad)
a=m.M
ah=m.ExcPending
if ah==0{c=ag
goto v
}
a:return 0
g:y=15617
goto h
i:z=15616
goto j
k:f=A
w:n= *_i32(a,uint32(l1)+4)
if n!=0{goto x
}
aq= *_i32(a,uint32(f)+4)
j=aq
c:B=0
*_i32(a,uint32(f)+4)=B
C= *_i32(a,uint32(b))
if C==B{goto y
}
D=f
E=C
o=0
z:F=0
*_i32(a,uint32(b)+268)=F
*_i32(a,uint32(b)+264)=F
G=D
H=b+268
g=E
A:d=G
p=H
B:ar= *_i32(a,uint32(d))
as= *_i32(a,uint32(g))
at= *_i32(a,uint32(l0)+40)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,b+264,d+8,ar,g+8,as)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if 0<au{goto C
}
*_i32(a,uint32(p))=d
I=d+4
J= *_i32(a,uint32(d)+4)
if J!=0{d=J
p=I
goto B
}
*_i32(a,uint32(I))=g
D:N= *_i32(a,uint32(b)+268)
*_i32(a,uint32(b+o<<2))=0
O=o+1
P=b+O<<2
Q= *_i32(a,uint32(P))
if Q!=0{D=N
E=Q
o=O
goto z
}
R=N
S=P
E: *_i32(a,uint32(S))=R
if j!=0{f=j
goto w
}
goto l
x:if f==n{j=0
goto c
}
ap= *_i32(a,uint32(f)+4)
j=n+ap
goto c
y:R=f
S=b
goto E
F: *_i32(a,uint32(K))=d
goto D
C: *_i32(a,uint32(p))=g
*_i32(a,uint32(b)+264)=0
K=g+4
L= *_i32(a,uint32(g)+4)
if L!=0{G=d
H=K
g=L
goto A
}
goto F
n:l=r
goto b
d: *_i32(a,uint32(Z))=e
goto r
q: *_i32(a,uint32(s))=h
*_i32(a,uint32(b)+264)=0
Z=h+4
aa= *_i32(a,uint32(h)+4)
if aa!=0{V=e
W=Z
h=aa
goto o
}
goto d
goto d
}
func Fn23420(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var o,f,b,d,g,D,E,p,F,G,q,H,r,s,t,I int32
var J,K,L,N,O,P,Q,u,v,w,i,j,k,R,S,x int32
var l,y,n,h,T,U,c,V,W,X,Y,Z,aa,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,z,ar,as int32
var at,au int32
var e,A,B,C int64
_,_,_,_=I,ak,am,as
o=0
f=m.G0
b=f+ -64
m.G0=b
d= *_i32(a,uint32(l0))
g= *_i32(a,uint32(l0)+248)
if g==o{goto c
}
D=int32(*_u8(a,uint32(d)+181))
if D!=0{goto g
}
p=o
h:F= *_i32(a,uint32(g)+4)
G=int32(*_i16(a,uint32(g)+34))
*_i32(a,uint32(b)+16)=15580
*_i32(a,uint32(b)+12)=15581
q=0
*_i32(a,uint32(b)+8)=q
H=p|4
*_u16(a,uint32(b)+28)=uint16(H)
r=12
s=F+G*r
t=s-r
if l1==q{goto d
}
I=Fn23462(m,f+-56,l1)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K=int32(*_u16(a,uint32(b)+28))
if K!=0{goto d
}
L= *_i32(a,uint32(t))
*_i32(a,uint32(b))=L
Fn22913(m,l0,8494395,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
c:z=int32(*_u8(a,uint32(l0)+220))
if 2<=uint32(z){goto i
}
j:if l1!=0{goto k
}
e:m.G0=b- -64
return
g:E=int32(*_u8(a,uint32(d)+180))
p=base.B2i32(E!=1)
goto h
d:O=int32(*_u8(a,uint32(s-2)))
if O&96!=0{goto l
}
e=0
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b)+56)=0
*_i64(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
Q=181
*_u8(a,uint32(b)+8)=uint8(Q)
u=1
v=l3-l2+u
w=l2-u
m:i=1
j=v-i
k=w+i
R=int32(*_u8(a,uint32(k)))
S=int32(*_u8(a,uint32(R)+uint32(_consts[98])))
if S&i!=0{v=j
w=k
goto m
}
x=1
l=l3-x
y=j+x
A=base.I64_extend_i32_s(j)+2
n:B=A-1
n=1
h=y-n
T=int32(*_u8(a,uint32(l)))
U=int32(*_u8(a,uint32(T)+uint32(_consts[98])))
if U&n!=0{l=l-n
y=h
A=B
goto n
}
c=Fn22872(m,d,B)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if c!=0{goto o
}
p: *_i32(a,uint32(b)+20)=l1
*_i32(a,uint32(b)+16)=c
*_i32(a,uint32(b)+12)=8192
X=Fn23499(m,d,f+-56,1,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if c==0{goto b
}
Z= *_i32(a,uint32(d)+356)
if uint32(Z)<=uint32(c){goto f
}
aa= *_i32(a,uint32(d)+348)
if uint32(aa)<=uint32(c){goto q
}
ac= *_i32(a,uint32(d)+352)
if uint32(c)<uint32(ac){goto f
}
ad= *_i32(a,uint32(d)+336)
*_i32(a,uint32(c))=ad
*_i32(a,uint32(d)+336)=c
b:Fn23491(m,l0,g,t,X)
a=m.M
aq=m.ExcPending
if aq==0{goto c
}
a:return
l:Fn22913(m,l0,8746559,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto c
o:if h!=0{goto r
}
s:W=0
*_u8(a,uint32(c+h))=uint8(W)
goto p
r:base.MemoryCopy(m,c,k,h)
goto s
f:ae= *_i32(a,uint32(d)+528)
if ae!=0{goto t
}
ag= *(*int32)(unsafe.Add(a,_consts[99]))
if ag!=0{goto u
}
v:ao= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[ao].(func(*base.Module,int32))(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
q:ab= *_i32(a,uint32(d)+344)
*_i32(a,uint32(c))=ab
*_i32(a,uint32(d)+344)=c
goto b
t:Fn22852(m,d,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
u:ah= *(*int32)(unsafe.Add(a,_consts[101]))
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=28166848
al= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=al-ai
am=28166884
an= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=an-1
goto v
i:ar=3
*_u8(a,uint32(l0)+220)=uint8(ar)
C=0
*_i64(a,uint32(b)+28)=C
*_i64(a,uint32(b)+20)=C
*_i32(a,uint32(b)+16)=15620
*_i32(a,uint32(b)+12)=15621
*_i32(a,uint32(b)+8)=l0
if l1!=0{goto w
}
x: *_u8(a,uint32(l0)+220)=uint8(z)
goto j
w:as=Fn23462(m,f+-56,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto x
k:Fn22853(m,d,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto e
goto e
}
func Fn23424(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var L,v,az,d,b,N,aA,aB,j,aC,aD,w,k,O,aE,aF int32
var x,l,y,z,P,e,Q,aG,R,S,aH,T,aI,aJ,U,i int32
var n,V,W,X,A,aK,Y,Z,o,aL,aa,ab,ac,ad,aM,aN int32
var B,C,D,ae,aO,aP,af,ag,ah,ai,p,aj,aQ,aR,E,F int32
var G,ak,aS,aT,al,am,c,aU,q,an,aV,aW,f,g,ao,H int32
var r,I,aX,aY,J,ap,s,aZ,aq,K,ar,t,a0,as,a1,a2 int32
var at,u,au,a3,av,aw,ax,ay,a4,a5,a6,a7,h,a8 int32
L=l2
v=0
az=m.G0
d=az-32
m.G0=d
b= *_i32(a,uint32(l0)+248)
if b==v{goto g
}
N= *_i32(a,uint32(b)+28)
if N&4!=0{goto o
}
*_i32(a,uint32(b)+28)=N|4
if l1==0{goto p
}
x= *_i32(a,uint32(l1))
if x<=0{goto b
}
l=v
y=v
z= -1
q:P=l1+8+y<<4
r:e= *_i32(a,uint32(P))
Q=e+12
aG=int32(*_u8(a,uint32(e)+5))
if aG&32!=0{P=Q
goto r
}
R=int32(*_u8(a,uint32(e)))
switch R-114{case 0:goto s
default:U=R
case 4:T=e
goto j
}
t:if U!=60{f=l
g=z
goto c
}
i= *_i32(a,uint32(e)+8)
n=0
if i==n{o=n
goto k
}
V=int32(*_u8(a,uint32(i)))
if V==0{o=n
goto k
}
W=V
X=n
A=i+1
u:aK=int32(*_u8(a,uint32(W&255)+uint32(_consts[104])))
Y=aK+X
Z=int32(*_u8(a,uint32(A)))
if Z!=0{W=Z
X=Y
A=A+1
goto u
}
o=Y
k:aL=int32(*_u16(a,uint32(b)+34))
aa=o&255
ab= *_i32(a,uint32(b)+4)
ac=int32(*_u8(a,uint32(b+o&15)+64))
ad=ab+ac*12
aM=int32(*_u8(a,uint32(ad)+7))
if aa!=aM{goto l
}
aN= *_i32(a,uint32(ad))
B=aN
C=i
v:D=int32(*_u8(a,uint32(B)))
ae=int32(*_u8(a,uint32(C)))
if D==ae{goto w
}
aO=int32(*_u8(a,uint32(D)+uint32(_consts[104])))
aP=int32(*_u8(a,uint32(ae)+uint32(_consts[104])))
if aO!=aP{goto l
}
x:af=1
B=B+af
C=C+af
goto v
d:m.G0=d+32
return
y:h=0
Fn23425(m,l0,h,h,h,l1,L,h,h,l4,h,2)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto d
e:a6= *_i32(a,uint32(l0))
Fn23061(m,a6,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
goto d
g:if l1==0{goto d
}
goto e
o:aA= *_i32(a,uint32(b))
*_i32(a,uint32(d)+16)=aA
Fn22913(m,l0,8414223,d+16)
a=m.M
aB=m.ExcPending
if aB==0{goto g
}
a:return
b:if l3==0{goto y
}
Fn22913(m,l0,9170985,0)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto g
h:if H==0{goto b
}
if r==0{goto b
}
if l4==1{goto b
}
aX=int32(*_u8(a,uint32(r)+4))
if aX&-16!=64{goto b
}
if l1==0{goto f
}
aY=int32(*_u8(a,uint32(l0)+220))
if uint32(aY)<2{goto f
}
J=0
ap= *_i32(a,uint32(l1)+8)
if ap==J{K=J
goto m
}
s=ap
z:aZ=int32(*_u8(a,uint32(s)+5))
if aZ&32==0{goto A
}
aq= *_i32(a,uint32(s)+12)
if aq!=0{s=aq
goto z
}
K=J
m:ar= *_i32(a,uint32(l0)+280)
if ar==0{goto f
}
t=ar
B:a0= *_i32(a,uint32(t))
if K==a0{goto C
}
as= *_i32(a,uint32(t)+12)
if as!=0{t=as
goto B
}
f: *_u8(a,uint32(b)+42)=uint8(L)
*_u16(a,uint32(b)+32)=uint16(I)
a1= *_i32(a,uint32(b)+28)
*_i32(a,uint32(b)+28)=a1|l3<<3
if l1==0{goto d
}
a2=int32(*_u8(a,uint32(l1)+16))
*_u8(a,uint32(l0)+218)=uint8(a2)
at= *_i32(a,uint32(l1))
if at<=0{goto e
}
u=l1+16
au=at
D:a3=int32(*_u8(a,uint32(u+1)))
if a3&32==0{goto E
}
aw=int32(*_u8(a,uint32(u)))
if aw==3{goto F
}
ax=9184124
G:if aw!=0{goto H
}
ay=9181954
I: *_i32(a,uint32(d))=ay
Fn22913(m,l0,8620110,d)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto e
p:j=1
aC= *_i32(a,uint32(b)+4)
aD=int32(*_i16(a,uint32(b)+34))
w=aD-j
k=aC+w*12
O=int32(*_u16(a,uint32(k)+10))
aE=O|j
*_u16(a,uint32(k)+10)=uint16(aE)
if O&96==0{H=j
r=k
I=w
goto h
}
Fn22913(m,l0,9170933,0)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
H=j
r=k
I=w
goto h
J:H=base.B2i32(x==1)
r=f
I=g
goto h
c:ao=y+1
if ao!=x{l=f
y=ao
z=g
goto q
}
goto J
j:aI=60
*_u8(a,uint32(T))=uint8(aI)
aJ=int32(*_u8(a,uint32(e)))
U=aJ
goto t
s:S= *_i32(a,uint32(Q))
aH=int32(*_u8(a,uint32(S)))
if aH!=118{f=l
g=z
goto c
}
T=S
goto j
K:if c<0{f=l
g=c
goto c
}
aU= *_i32(a,uint32(b)+4)
q=aU+c*12
an=int32(*_u16(a,uint32(q)+10))
aV=an|1
*_u16(a,uint32(q)+10)=uint16(aV)
if an&96==0{f=q
g=c
goto c
}
Fn22913(m,l0,9170933,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
f=q
g=c
goto c
i:goto K
l:ag=1
ah=base.I32_extend16_s(aL)
if ah<=ag{goto L
}
ai=ah
M:p=0
N:aj=ab+p*12
aQ=int32(*_u8(a,uint32(aj)+7))
if aQ!=aa{goto n
}
aR= *_i32(a,uint32(aj))
E=aR
F=i
O:G=int32(*_u8(a,uint32(E)))
ak=int32(*_u8(a,uint32(F)))
if G==ak{goto P
}
aS=int32(*_u8(a,uint32(G)+uint32(_consts[104])))
aT=int32(*_u8(a,uint32(ak)+uint32(_consts[104])))
if aS!=aT{goto n
}
Q:al=1
E=E+al
F=F+al
goto O
w:if D!=0{goto x
}
c=ac
goto i
L:ai=ag
goto M
R:c= -1
goto i
n:am=p+1
if am!=ai{p=am
goto N
}
goto R
P:if G!=0{goto Q
}
c=p
goto i
A:K=s
goto m
C: *_i32(a,uint32(t))=b+32
goto f
E:av=au-1
if av!=0{u=u+16
au=av
goto D
}
goto e
F:ax=9181954
goto G
H:ay=ax
goto I
}
func Fn24011(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,H,b,h,I,J,K,t,L,N,O,P,Q,R,S,T int32
var U,V,W,X,l,c,Y,Z,u,v,n,aa,w,ab,x,y int32
var ac,d,z,ad,A,B,C,ae,af,ag,D,i,o,E,p,ah int32
var ai,aj,ak,F,f,al,am,an,ao,ap,aq,e,ar,as,j,q int32
var at,au,k int32
var av,aw,G,ax,r int64
var s float64
_,_,_,_=S,U,ao,ap
g=0
H=m.G0
b=H-48
m.G0=b
*_i32(a,uint32(b)+44)=g
*_i64(a,uint32(l0)+120)=17179873234
*_i32(a,uint32(l0)+152)=10
*_i32(a,uint32(l0)+136)=1048576
*_i64(a,uint32(l0)+128)=17179869200
*_i32(a,uint32(b)+40)=g
av= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=av
h=Fn23994(m,b+40,9573038,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if h==0{goto i
}
K= *_i32(a,uint32(l0))
t=0
L=Fn22900(m,K,h,-1,128,t,b+44,t)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *(*int32)(unsafe.Add(a,_consts[99]))
if O!=0{goto j
}
k:W= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[W].(func(*base.Module,int32))(m,h)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
l=L
l:if l!=0{goto m
}
c= *_i32(a,uint32(b)+44)
Y=Fn22901(m,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==100{goto n
}
j=g
o:q=Fn22907(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if q!=0{goto d
}
if 4294967293<uint32(j-6){goto d
}
*_i64(a,uint32(b)+4)=21474836484
*_i32(a,uint32(b))=j
Fn24032(m,l0,9574543,b)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
k=1
c:m.G0=b+48
return k
a:return 0
i:J= *_i32(a,uint32(b)+40)
l=J
goto l
j:P= *(*int32)(unsafe.Add(a,_consts[101]))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=28166848
T= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=T-Q
U=28166884
V= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=V-1
goto k
m: *_i32(a,uint32(l0)+112)=0
k=l
goto c
n:u=g
p:v=24564760
n=Fn22923(m,c,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c==0{d=v
goto e
}
w= *_i32(a,uint32(c)+120)
if w==0{goto f
}
ab=int32(*_u16(a,uint32(c)+144))
if uint32(ab)<2{goto f
}
d=w+40
e:z=int32(*_u16(a,uint32(d)+16))
if z&8192!=0{goto q
}
r:if c!=0{goto s
}
t:if n==0{goto g
}
i=0
u:o=int32(*_u8(a,uint32(i+n)))
E=int32(*_u8(a,uint32(i)+uint32(_consts[105])))
if o==E{goto v
}
ah=int32(*_u8(a,uint32(o)+uint32(_consts[104])))
ai=int32(*_u8(a,uint32(E)+uint32(_consts[104])))
if ah!=ai{goto g
}
w:i=i+1
goto u
x:j=e
goto o
f:x= *_i32(a,uint32(c))
y=25
*_i32(a,uint32(x)+64)=y
Fn22921(m,x,y)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
d=v
goto e
q:ad=z&40959|16384
*_u16(a,uint32(d)+16)=uint16(ad)
goto r
s:A= *_i32(a,uint32(c))
B= *_i32(a,uint32(c)+36)
if B==0{goto y
}
z:af=Fn22912(m,A,B)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
D=af
A: *_i32(a,uint32(c)+36)=D
goto t
y:C=0
ae=int32(*_u8(a,uint32(A)+87))
if ae==C{D=C
goto A
}
goto z
b:ar=Fn22901(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==100{u=e
goto p
}
goto x
g:ap=Fn24033(m,l0,n,d,b+36)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e=u
goto b
B:if p&8!=0{goto C
}
G=0
if p&18==0{r=G
goto h
}
aj= *_i32(a,uint32(d)+8)
if aj==0{r=G
goto h
}
ak=m.G0
F=16
f=ak-F
m.G0=f
*_i64(a,uint32(f)+8)=0
al= *_i32(a,uint32(d)+8)
am= *_i32(a,uint32(d)+12)
an=int32(*_u8(a,uint32(d)+18))
ao=Fn23037(m,al,f+8,am,an)
a=m.M
ax= *_i64(a,uint32(f)+8)
m.G0=f+F
r=ax
h:e=base.I32_wrap_i64(r)
goto b
v:if o!=0{goto w
}
p=int32(*_u16(a,uint32(d)+16))
if p&36==0{goto B
}
aw= *_i64(a,uint32(d))
e=base.I32_wrap_i64(aw)
goto b
C:s= *_f64(a,uint32(d))
if base.F64_lt(s,float64(-9.223372036854775e+18))!=0{goto D
}
if base.F64_gt(s,float64(9.223372036854775e+18))!=0{goto E
}
e=base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
goto b
D:e=0
goto b
E:e= -1
goto b
d: *_i32(a,uint32(l0)+112)=j
if q!=0{k=q
goto c
}
*_i32(a,uint32(l0)+116)=l1
k=0
goto c
}
func Fn24025(m*base.Module,l0 int32,l1 int64,l2 int32)int32{a:=m.M
var s,I,d,J,K,t,u,L,b,N,O,e,P,Q,R,S int32
var T,j,c,U,v,w,x,k,y,z,l,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,n,A,ag,ah,ai,aj,ak,al,am,an int32
var ao,ap,B,aq,ar,f,as,at,au,C,av,aw,D,E,g,ax int32
var o,ay,az,aA,aB,aC,aD,aE,aF,aG,p,aH,F,aI,q,aJ int32
var aK,aL,aM,aN,r,aO,aP,h int32
var G,i,aQ,aR,H int64
_,_,_,_,_,_,_,_=Z,ab,ak,am,aB,aD,aF,aO
s=0
I=m.G0
d=I-16
m.G0=d
J= *_i32(a,uint32(l0))
K= *_i32(a,uint32(J)+56)
if K==s{goto i
}
t=0
*_i32(a,uint32(d)+12)=t
u=Fn23999(m,l0,7,d+12,t)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if u!=0{h=u
goto b
}
b= *_i32(a,uint32(d)+12)
N=Fn23021(m,b,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto c
}
e= *_i32(a,uint32(b)+100)
P=int32(*_u8(a,uint32(e)+17))
if P&144!=0{goto j
}
R=4
*_u16(a,uint32(e)+16)=uint16(R)
*_i64(a,uint32(e))=l1
c:S= *_i32(a,uint32(l0))
T= *_i32(a,uint32(S)+40)
if T!=0{goto k
}
l:aQ=int64(*_i32(a,uint32(l2)+4))
C= *_i32(a,uint32(l2))
av=Fn23021(m,b,1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av!=0{goto d
}
if C==0{goto d
}
D= *_i32(a,uint32(b)+100)
E=0
g=Fn22917(m,D+40,C,aQ,E,E)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
o= *_i32(a,uint32(b))
ay=int32(*_u8(a,uint32(o)+84))
*_u8(a,uint32(D)+58)=uint8(ay)
if g!=0{goto m
}
n:aD=Fn22901(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
o:p= *_i32(a,uint32(b))
aR= *_i64(a,uint32(b)+136)
if 0<aR{goto p
}
q:F=Fn22911(m,b)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
q=0
*_i32(a,uint32(b)+36)=q
aJ=1
*_u8(a,uint32(b)+151)=uint8(aJ)
H=0
*_i64(a,uint32(b)+40)=H
aK=65282
*_u16(a,uint32(b)+148)=uint16(aK)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=H
*_i32(a,uint32(b)+48)=q
if F==q{goto r
}
e:aM=Fn22912(m,p,F)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
r=aM
f:aO=Fn23021(m,b,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
h=r
b:m.G0=d+16
return h
i:h=s
goto b
a:return 0
j:Fn22916(m,e,l1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto c
k:j= *_i32(a,uint32(l0)+4)
c=Fn24015(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if c==0{goto s
}
v= *_i32(a,uint32(c))
w=1
*_i32(a,uint32(c))=v-w
G= *_i64(a,uint32(c)+16)
if w<v{i=G
goto g
}
x= *_i32(a,uint32(c)+28)
if 0<x{goto t
}
u:ag= *(*int32)(unsafe.Add(a,_consts[99]))
if ag!=0{goto v
}
w:ao= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[ao].(func(*base.Module,int32))(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
i=G
g:B= *_i32(a,uint32(j)+44)
*_i32(a,uint32(j)+44)=0
aq=Fn23021(m,b,2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{goto h
}
f= *_i32(a,uint32(b)+100)
as=int32(*_u8(a,uint32(f)+97))
if as&144!=0{goto x
}
au=4
*_u16(a,uint32(f)+96)=uint16(au)
*_i64(a,uint32(f)+80)=i
h:if B!=0{h=B
goto b
}
goto l
s:i=0
goto g
t:k=c+40
y=0
z=x
y:l= *_i32(a,uint32(k))
if l!=0{goto z
}
n=z
A:A=y+1
if A<n{k=k+12
y=A
z=n
goto y
}
goto u
z:V= *(*int32)(unsafe.Add(a,_consts[99]))
if V!=0{goto B
}
C:ad= *(*int32)(unsafe.Add(a,_consts[100]))
m.T0[ad].(func(*base.Module,int32))(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c)+28)
n=af
goto A
B:W= *(*int32)(unsafe.Add(a,_consts[101]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=ac-1
goto C
v:ah= *(*int32)(unsafe.Add(a,_consts[101]))
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=28166848
al= *(*int32)(unsafe.Add(a,_consts[102]))
*(*int32)(unsafe.Add(a,_consts[102]))=al-ai
am=28166884
an= *(*int32)(unsafe.Add(a,_consts[103]))
*(*int32)(unsafe.Add(a,_consts[103]))=an-1
goto w
x:Fn22916(m,f+80,i)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto h
d:aF=Fn22901(m,b)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if b!=0{goto o
}
r=0
goto f
m: *_i32(a,uint32(o)+64)=g
Fn22921(m,o,g)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b))
aB=Fn22912(m,aA,g)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto n
p:Fn22910(m,p,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto q
r:aL=int32(*_u8(a,uint32(p)+87))
if aL==0{r=0
goto f
}
goto e
goto e
}
func Fn24152(m*base.Module,l0 int32)int32{a:=m.M
var u,ac,e,ad,ae,C,af,d,ag,D,r,ah,ai,s,aj,E int32
var F,b,c,v,G,ak,H,I,J,K,al,am,L,f,N,O int32
var g,t,k,an,P,h,ao,l,w,x,n,Q,ap,i,R,S int32
var o,y,T,aq,ar,z,A,as,U,V,B,j,W,X,at,au int32
var av,aw,Y,p,q,ax,Z int32
var aa,ay,az,aA,aB,aC,aD,ab int64
u=0
ac=m.G0
e=ac-16
m.G0=e
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+12)
C= *_i32(a,uint32(l0)+52)
if C!=0{goto i
}
d=0
j:ag= *_i32(a,uint32(ae)+16)
D= *_i32(a,uint32(l0)+104)
if D==0{goto k
}
b=D
l:if d<=0{goto m
}
c=b+8
v=0
n:G=Fn24163(m,l0,v,e+12,e+8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if G!=0{Y=G
goto d
}
aa=0
*_i64(a,uint32(c))=aa
H=8
I=c+H
*_i64(a,uint32(I))=aa
J= *_i32(a,uint32(e)+8)
*_i32(a,uint32(c-4))=J
K= *_i32(a,uint32(e)+12)
*_i32(a,uint32(c-H))=K
al=Fn24092(m,K,J,c,I)
a=m.M
if al!=0{goto o
}
p:L=v+1
if L<d{c=c+24
v=L
goto n
}
f=u
e:N= -1
O=0
if d!=1{goto q
}
x=O
n=N
r:Q=b+x*24
ap=int32(*_u8(a,uint32(Q)+13))
if ap!=0{i=n
goto c
}
if 0<=n{goto s
}
t:i=x
c:R=0
if i<R{p=R
q=f
goto b
}
S= *_i32(a,uint32(l0)+116)
o=f+1
y= *_i32(a,uint32(l0)+108)
if y<=o{goto u
}
U=S
v:V=12
B=U+o*V
*_i32(a,uint32(B-V))=i
j=b+i*24
ab= *_i64(a,uint32(j)+16)
W=2147483647
*_i32(a,uint32(B-4))=base.I32_wrap_i64(ab)&W
X=base.I32_wrap_i64(int64(uint64(ab)>>32))&W
*_i32(a,uint32(B-8))=X
if ag<=X{goto w
}
at= *_i32(a,uint32(j))
au= *_i32(a,uint32(j)+4)
av=Fn24092(m,at,au,j+8,j+16)
a=m.M
if av==0{f=o
goto e
}
aw=1
*_u8(a,uint32(j)+13)=uint8(aw)
f=o
goto e
i:af= *_i32(a,uint32(C)+16)
d=af
goto j
f:m.G0=e+16
return Z
k:r=d*24
ah=Fn22857(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah==0{goto x
}
y:E=0
*_i32(a,uint32(l0)+104)=E
if r!=0{goto z
}
F=E
A:Z=F
goto f
B:if r!=0{goto C
}
D: *_i32(a,uint32(l0)+104)=s
b=s
goto l
a:return 0
x:s=Fn22859(m,base.I64_extend_i32_u(r))
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if s!=0{goto B
}
goto y
z:F=7
goto A
C:base.MemoryFill(m,s,int32(0),r)
goto D
b: *_i32(a,uint32(l0)+112)=q
ax= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=ax& -9
Z=p
goto f
d:p=Y
q=u
goto b
m:Y=u
goto d
o:am=1
*_u8(a,uint32(c+5))=uint8(am)
goto p
q:g=b+40
t=O
k=N
E:an=int32(*_u8(a,uint32(g-27)))
if an!=0{h=k
goto g
}
if 0<=k{goto F
}
G:h=t
g:ao=int32(*_u8(a,uint32(g-3)))
if ao!=0{l=h
goto h
}
if 0<=h{goto H
}
I:l=t+1
h:w=t+2
if d&2147483646!=w{g=g+48
t=w
k=l
goto E
}
if d&1==0{i=l
goto c
}
x=w
n=l
goto r
F:P=24
ay= *_i64(a,uint32(g-P))
az= *_i64(a,uint32(b+k*P)+16)
if az<=ay{h=k
goto g
}
goto G
H:aA= *_i64(a,uint32(g))
aB= *_i64(a,uint32(b+h*24)+16)
if aB<=aA{l=h
goto h
}
goto I
s:aC= *_i64(a,uint32(Q)+16)
aD= *_i64(a,uint32(b+n*24)+16)
if aD<=aC{i=n
goto c
}
goto t
u:T=7
aq=Fn22857(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{p=T
q=f
goto b
}
if y!=0{goto J
}
z=32
K:A=Fn22861(m,S,base.I64_extend_i32_u(z*12))
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if A==0{p=T
q=f
goto b
}
*_i32(a,uint32(l0)+108)=z
*_i32(a,uint32(l0)+116)=A
U=A
goto v
J:z=y<<1
goto K
w:p=267
q=o
goto b
}
func Fn25937(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var l,D,b,f,E,n,o,p,q,d,r,s,t,u,v,w int32
var F,G,H,I,J,K,L,N,O,e,P,Q,R,S,T,U int32
var V,W,x,y,g,h,X,Y,z,A,i,Z,aa,ab,j,ac int32
var ad,ae,B,C,af,ag,c int32
var k,ah,ai,aj,ak,al,am,an,ao,ap int64
l=0
D=m.G0
b=D-16
m.G0=b
*_i32(a,uint32(b)+12)=l
*_i32(a,uint32(b)+8)=l
f=1
E= *_i32(a,uint32(l1)+12)
switch E-2{case 0:o=f
p=b+12
goto b
case 1:n=f
goto c
case 2:goto e
default:q=f
}
f:d=24
r= *_i32(a,uint32(l1))
s= *_i32(a,uint32(l2)+8)
if uint32(r)<uint32(s){c=d
goto a
}
t= *_i32(a,uint32(l1)+4)
u= *_i32(a,uint32(l2)+12)
if uint32(t)<uint32(u){c=d
goto a
}
v= *_i32(a,uint32(l2))
if uint32(r-s)<uint32(v){c=d
goto a
}
w= *_i32(a,uint32(l2)+4)
if uint32(t-u)<uint32(w){c=d
goto a
}
if q!=0{goto g
}
h:H= *_i32(a,uint32(l0)+12)
if H!=0{goto i
}
j:N= *_i32(a,uint32(l0)+60)
if N!=0{goto k
}
l:ah= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l0)+16)=ah
e=0
*_i32(a,uint32(l0)+60)=e
*_i64(a,uint32(l0)+52)=0
ai= *_i64(a,uint32(l1))
*_i64(a,uint32(l0))=ai
aj= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l0)+8)=aj
P= *_i32(a,uint32(l1)+64)
*_i32(a,uint32(l0)+64)=P
Q=int32(*_u16(a,uint32(l1)+76))
*_u16(a,uint32(l0)+76)=uint16(Q)
R=int32(*_u16(a,uint32(l1)+78))
*_u16(a,uint32(l0)+78)=uint16(R)
S=int32(*_u16(a,uint32(l1)+80))
*_u16(a,uint32(l0)+80)=uint16(S)
T= *_i32(a,uint32(l1)+82)
*_i32(a,uint32(l0)+82)=T
U= *_i32(a,uint32(l1)+88)
*_i32(a,uint32(l0)+88)=U
ak= *_i64(a,uint32(l1)+92)
*_i64(a,uint32(l0)+92)=ak
al= *_i64(a,uint32(l1)+100)
*_i64(a,uint32(l0)+100)=al
am= *_i64(a,uint32(l1)+108)
*_i64(a,uint32(l0)+108)=am
an= *_i64(a,uint32(l1)+116)
*_i64(a,uint32(l0)+116)=an
ao= *_i64(a,uint32(l1)+124)
*_i64(a,uint32(l0)+124)=ao
V=int32(*_u8(a,uint32(l1)+132))
*_u8(a,uint32(l0)+132)=uint8(V)
W=int32(*_u8(a,uint32(l1)+133))
*_u8(a,uint32(l0)+133)=uint8(W)
ap= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(l0))=ap
x= *_i32(a,uint32(l1)+8)
y= *_i32(a,uint32(l1)+24)
if y==e{goto d
}
g=base.B2i32(8<uint32(x))
h= *_i32(a,uint32(l1)+36)
if h!=0{goto m
}
n:z= *_i32(a,uint32(b)+8)
A= *_i32(a,uint32(b)+12)
i= *_i32(a,uint32(l1)+40)
if i!=0{goto o
}
p:j= *_i32(a,uint32(l1)+44)
if j==0{goto d
}
ac= *_i32(a,uint32(l2)+4)
ad= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+44)=j
ae= *_i32(a,uint32(l1)+32)
*_i32(a,uint32(l0)+32)=int32(int64(ae+int32(uint32(ac)>>(uint(z)%32))*j)+int64(int32(uint32(ad)>>(uint(A)%32))<<(uint(g)%32)))
d:B= *_i32(a,uint32(l1)+52)
if B==0{c=e
goto a
}
C= *_i32(a,uint32(l1)+56)
*_i32(a,uint32(l0)+56)=C
af= *_i32(a,uint32(l2)+4)
ag= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+52)=int32(int64(B+C*af)+int64(ag<<(uint(base.B2i32(8<uint32(x)))%32)))
c=e
a:m.G0=b+16
return c
b: *_i32(a,uint32(p))=1
q=o
goto f
c: *_i32(a,uint32(b)+12)=1
o=n
p=b+8
goto b
e:n=0
goto c
g:F= *_i32(a,uint32(b)+12)
if F&v!=0{c=d
goto a
}
G= *_i32(a,uint32(b)+8)
if G&w!=0{c=d
goto a
}
goto h
i:I= *_i32(a,uint32(l0)+48)
if I!=0{goto q
}
r: *_i32(a,uint32(l0)+48)=0
k=0
*_i64(a,uint32(l0)+40)=k
*_i64(a,uint32(l0)+32)=k
*_i64(a,uint32(l0)+24)=k
goto j
q:J= *_i32(a,uint32(l0)+24)
Fn38023(m,J)
a=m.M
K= *_i32(a,uint32(l0)+28)
Fn38023(m,K)
a=m.M
L= *_i32(a,uint32(l0)+32)
Fn38023(m,L)
a=m.M
goto r
k:O= *_i32(a,uint32(l0)+52)
Fn38023(m,O)
a=m.M
goto l
m:X= *_i32(a,uint32(l2)+4)
Y= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+36)=h
*_i32(a,uint32(l0)+24)=int32(int64(y+h*X)+int64(Y<<(uint(g)%32)))
goto n
o:Z= *_i32(a,uint32(l2)+4)
aa= *_i32(a,uint32(l2))
*_i32(a,uint32(l0)+40)=i
ab= *_i32(a,uint32(l1)+28)
*_i32(a,uint32(l0)+28)=int32(int64(ab+int32(uint32(Z)>>(uint(z)%32))*i)+int64(int32(uint32(aa)>>(uint(A)%32))<<(uint(g)%32)))
goto p
}
func Fn26202(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var al,J,d,K,L,b,i,e,am,c,j,k,l,N,O,n int32
var P,o,Q,R,S,p,T,U,q,r,s,f,t,u,V,W int32
var an,X,g,v,w,ao,ap,x,Y,Z,aa,ab,ac,y,ad,ae int32
var z,A,B,C,D,E,F,af,ag,ah,G,h,H,aq,ar,as int32
var ai,aj,I,ak int32
al=m.G0
J=16
d=al-J
m.G0=d
*_i64(a,uint32(d)+8)=47244640259
K=l0+32
L=l0+J
b=0
i=l1+15
for{if l1<=b{break
}
e=0
am=m.G0
c=am-67328
m.G0=c
j=4
k=int32(uint32(L)>>(uint(j)%32))&15
l=(k+(l2-1)<<(uint(j)%32))>>(uint(j)%32)+7
base.MemoryFill(m,c+l<<8,e,int32(128))
if e<l{N=l
}else{N=e
}
O=i& -16
if l3<O{n=l3
}else{n=O
}
P=0
if P<n{o=n
}else{o=P
}
Q=int32(uint32(K)>>4)
R= -1
S=d+8
p= *_i32(a,uint32(S))
T=int32(int64(R<<(uint(16-p)%32))^int64(R))
U=1
q=c
r=b+l4+l5*-3-3
s=e
for{if s!=N{f=0
t=Q
u=Q&15
for{if f==o{break
}
V=4
W=r+u>>(uint(V)%32)
an=int32(*_u8(a,uint32(W)+3))
X=0
g=X
v=X
w=K&-256+t&15<<(uint(V)%32)
for{if g!=8{ao=int32(*_i16(a,uint32(w)))
ap=int32(*_u8(a,uint32(g+W)))
g=g+1
v=ao*ap+v
w=w+2
continue
}
break
break
}
x=(U<<(uint(p)%32)>>(uint(U)%32)+16384+an<<7+v)>>(uint(p)%32)
if x<T{Y=x
}else{Y=T
}
Z=0
if Z<=x{aa=Y
}else{aa=Z
}
*_u16(a,uint32(q+f<<1))=uint16(aa)
ab=16
f=f+1
t=t+ab
u=u+ab
continue
break
}
q=q+256
r=r+l5
s=s+1
continue
}
break
break
}
ac=1
y= *_i32(a,uint32(S)+4)
ad=0
if ad<l2{ae=l2
}else{ae=ad
}
z=0
A=c
B=b+l6
for{if z!=o{C=ae
D=k<<3
E=B
F=k
for{if C==0{break
}
ag=A+D&2147483520<<1
ah=0
G=ag
h=ah
H=ah
for{if h==16{break
}
aq=int32(*_i16(a,uint32(L&-256+F&15<<4+h)))
ar=int32(*_u16(a,uint32(G)))
G=G+256
h=h+2
H=aq*ar+H
continue
break
}
as=int32(*_u16(a,uint32(ag+768)))
ai=(H+int32(int64(ac<<(uint(y)%32)>>(uint(ac)%32))+int64(int32(-1)<<(uint(y+7)%32)))+as<<7)>>(uint(y)%32)
aj=0
if aj<ai{I=ai
}else{I=aj
}
if 255<=I{ak=255
}else{ak=I
}
*_u8(a,uint32(E))=uint8(ak)
C=C-1
D=D+128
E=l7+E
F=F+16
continue
break
}
af=1
z=z+af
A=A+2
B=B+af
continue
}
break
break
}
m.G0=c+67328
b=b+l3
i=i-l3
continue
break
}
m.G0=d+16
return
}
func Fn27585(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,z,h,A,B,C,D,N,i,j,k,l,n,o,p,O float64
var bk,E,ax,bl,bm,P,Q,R,S,T,U,V,F,bn,bo,bp float64
var ay,az,aA,bq,br,q,W,bs,bt,bu,bv,bw,X,aB,Y,aC float64
var r,aD,aE,aF,aG,aH,d,bx,G,by,bz,bA,aI,aJ,aK,bB float64
var bC,s,Z,bD,bE,bF,bG,bH,aa,aL,ab,aM,t,aN,aO,aP float64
var aQ,aR,c,aS,aT,aU,aV,aW float64
var b,aX,aY,bI,u,bJ,bK,bL,bM,H,ac,ad,ae,bN,bO,bP int32
var bQ,bR,v,w,bS,f,bT,x,aZ,a0,y,a1,a2,bU,af,a3 int32
var ag,I,ah,J,bV,ai,K,bW,g,aj,a4,a5,ak,a6,al,bX int32
var a7,a8,am,a9,bY,bZ,an,ba,bb,ao,bc,b0,bd,b1,b2,ap int32
var be,bf,aq,bg,b3,bh int32
var bi,b4,L,b5,b6,b7,b8,ar,as,b9,at,au,av,ca,aw,bj int64
e=float64(0)
b= *_i32(a,uint32(l0)+uint32(_consts[106]))
aX=int32(*_u8(a,uint32(l0)+uint32(_consts[107])))
if 95<uint32(aX){goto d
}
aY= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(aY)+uint32(_consts[108]))
u=bI+aX*80
bJ=int32(*_u8(a,uint32(u)))
if bJ==0{goto d
}
bK= *_i32(a,uint32(u)+48)
bL= *_i32(a,uint32(u)+4)
bM=int32(*_u8(a,uint32(l3)+uint32(_consts[109])))
H=int32(*_u8(a,uint32(aY)+uint32(_consts[110])))
ac=int32(*_u8(a,uint32(l0)+uint32(_consts[111])))
ad=4
ae=8
bN=base.I32_div_s(int32(int64(ac<<(uint(H)%32))+int64(ad)),ae)
bO= *_i32(a,uint32(l0)+uint32(_consts[112]))
bP=int32(*_u8(a,uint32(l3)+uint32(_consts[113])))
bQ=base.I32_div_s((l5+bP)*ac+ad,ae)
bR=base.I32_div_s(l5*ac+ad,ae)
v=l4
z=e
h=e
A=float64(1)
B=e
C=e
D=e
N=e
j:if v<l4+bM{goto k
}
if base.F64_gt(z,float64(0))==0{goto d
}
if base.F64_gt(h,float64(0))==0{goto d
}
F=base.F64_div(base.F64_sub(h,N),A)
ar=base.I64_reinterpret_f64(F)
x=base.I32_wrap_i64(int64(uint64(ar)>>52))&2047
if uint32(x-969)<63{goto l
}
if uint32(x)<969{goto m
}
if uint32(x)<1033{aZ=0
goto g
}
if ar== -4503599627370496{goto n
}
if x==2047{goto o
}
if ar<0{goto p
}
bo=Fn37871(m,0)
a=m.M
d=bo
a: *_f64(a,uint32(l1)+uint32(_consts[114]))=d
bx= *_f64(a,uint32(l0)+uint32(_consts[115]))
G=base.F64_div(base.F64_sub(h,z),A)
au=base.I64_reinterpret_f64(G)
y=base.I32_wrap_i64(int64(uint64(au)>>52))&2047
if uint32(y-969)<63{goto q
}
if uint32(y)<969{goto r
}
if uint32(y)<1033{a1=0
goto h
}
if au== -4503599627370496{goto s
}
if y==2047{goto t
}
if au<0{goto u
}
bz=Fn37871(m,0)
a=m.M
c=bz
b:bU= *_i32(a,uint32(l0)+uint32(_consts[116]))
af= *_i32(a,uint32(bU)+72)
a3=0
ag=Fn27028(m,b,a3,af)
a=m.M
I=base.I32_trunc_sat_f64_s(base.F64_nearest(base.F64_div(base.F64_convert_i32_s(ag),base.F64_sqrt(base.F64_div(bx,c)))))
if I!=ag{goto v
}
aj=a3
w:a4= *_i32(a,uint32(l0)+uint32(_consts[117]))
a5=a4*9-1
if aj<a5{goto x
}
ak=a5
y:a6=a4*-9+1
if a6<ak{goto z
}
al=a6
A:bX= *_i32(a,uint32(l0)+uint32(_consts[106]))
a7=al+bX
a8=0
if a8<a7{goto B
}
am=a8
C:if 255<=am{goto D
}
a9=am
E:bY= *_i32(a,uint32(l0)+uint32(_consts[116]))
bZ= *_i32(a,uint32(bY)+72)
switch bZ-8{case 0:an=25073424
goto e
default:bd=65535
case 2:goto F
case 4:goto G
}
H:b1= *_i32(a,uint32(l0)+uint32(_consts[116]))
b2= *_i32(a,uint32(b1)+72)
switch b2-8{case 0:ap=25073424
goto f
default:bh=65535
case 2:goto I
case 4:goto J
}
K:if l2!=0{goto L
}
M:return a9
d:return b
k:w=bR
i=z
j=h
k=A
l=B
n=C
o=D
p=N
N:if bQ<=w{goto O
}
bS= *_i32(a,uint32(l0)+uint32(_consts[118]))
if bS<=v{P=i
Q=j
R=k
S=l
T=n
U=o
V=p
goto i
}
if(bO+7)>>2&-2<=w{P=i
Q=j
R=k
S=l
T=n
U=o
V=p
goto i
}
f=bL+(v>>(uint(H)%32)*bK+w>>(uint(H)%32))*200
bi= *_i64(a,uint32(f)+8)
b4= *_i64(a,uint32(f)+24)
L=7
O=base.F64_convert_i64_s(b4<<(uint(L)%64))
bk=Fn37880(m,O)
a=m.M
E=base.F64_convert_i64_s(bi)
b5= *_i64(a,uint32(f)+72)
b6= *_i64(a,uint32(f)+64)
b7=int64(*_i32(a,uint32(u)+68))
ax=base.F64_convert_i64_s(b5<<(uint(L)%64)+(b6*b7+256)>>9)
bl=Fn37880(m,base.F64_add(base.F64_mul(O,float64(3)),ax))
a=m.M
bm=Fn37880(m,base.F64_add(O,ax))
a=m.M
bT= *_i32(a,uint32(f)+144)
b8= *_i64(a,uint32(f))
P=base.F64_add(base.F64_mul(bm,E),i)
Q=base.F64_add(base.F64_mul(bk,E),j)
R=base.F64_add(k,E)
S=base.F64_add(l,base.F64_convert_i32_s(bT<<4))
T=base.F64_add(n,base.F64_convert_i64_s(b8<<(uint(L)%64)))
U=base.F64_add(o,base.F64_convert_i64_s(bi<<(uint(L)%64)))
V=base.F64_add(base.F64_mul(bl,E),p)
i:w=w+bN
i=P
j=Q
k=R
l=S
n=T
o=U
p=V
goto N
O:v=int32(int64(v)+int64(int32(1)<<(uint(H)%32)))
z=i
h=j
A=k
B=l
C=n
D=o
N=p
goto j
g:bp= *(*float64)(unsafe.Add(a,_consts[119]))
ay= *(*float64)(unsafe.Add(a,_consts[120]))
az=base.F64_add(base.F64_mul(F,bp),ay)
aA=base.F64_sub(az,ay)
bq= *(*float64)(unsafe.Add(a,_consts[121]))
br= *(*float64)(unsafe.Add(a,_consts[122]))
q=base.F64_add(base.F64_mul(aA,bq),base.F64_add(base.F64_mul(aA,br),F))
W=base.F64_mul(q,q)
bs= *(*float64)(unsafe.Add(a,_consts[123]))
bt= *(*float64)(unsafe.Add(a,_consts[124]))
bu= *(*float64)(unsafe.Add(a,_consts[125]))
bv= *(*float64)(unsafe.Add(a,_consts[126]))
as=base.I64_reinterpret_f64(az)
a0=base.I32_wrap_i64(as)<<4&2032
bw= *_f64(a,uint32(a0)+uint32(_consts[127]))
X=base.F64_add(base.F64_mul(base.F64_mul(W,W),base.F64_add(base.F64_mul(q,bs),bt)),base.F64_add(base.F64_mul(W,base.F64_add(base.F64_mul(q,bu),bv)),base.F64_add(bw,q)))
b9= *_i64(a,uint32(a0)+uint32(_consts[128]))
at=b9+as<<45
if aZ==0{goto P
}
aH=base.F64_reinterpret_i64(at)
d=base.F64_add(base.F64_mul(aH,X),aH)
goto a
l:aZ=x
goto g
m:d=float64(1)
goto a
n:d=float64(0)
goto a
o:d=base.F64_add(F,float64(1))
goto a
p:bn=Fn37870(m,0)
a=m.M
d=bn
goto a
P:if as&2147483648==0{goto Q
}
Y=base.F64_reinterpret_i64(at+4602678819172646912)
aC=base.F64_mul(Y,X)
r=base.F64_add(aC,Y)
if base.F64_lt(r,float64(1))!=0{goto R
}
aF=r
S:aG=base.F64_mul(aF,float64(2.2250738585072014e-308))
T:d=aG
goto a
Q:aB=base.F64_reinterpret_i64(at-4544132024016830464)
aG=base.F64_mul(base.F64_add(base.F64_mul(aB,X),aB),float64(5.486124068793689e+303))
goto T
R:aD=float64(1)
aE=base.F64_add(r,aD)
aF=base.F64_add(base.F64_add(aE,base.F64_add(base.F64_add(aC,base.F64_sub(Y,r)),base.F64_add(r,base.F64_sub(aD,aE)))),float64(-1))
goto S
h:bA= *(*float64)(unsafe.Add(a,_consts[119]))
aI= *(*float64)(unsafe.Add(a,_consts[120]))
aJ=base.F64_add(base.F64_mul(G,bA),aI)
aK=base.F64_sub(aJ,aI)
bB= *(*float64)(unsafe.Add(a,_consts[121]))
bC= *(*float64)(unsafe.Add(a,_consts[122]))
s=base.F64_add(base.F64_mul(aK,bB),base.F64_add(base.F64_mul(aK,bC),G))
Z=base.F64_mul(s,s)
bD= *(*float64)(unsafe.Add(a,_consts[123]))
bE= *(*float64)(unsafe.Add(a,_consts[124]))
bF= *(*float64)(unsafe.Add(a,_consts[125]))
bG= *(*float64)(unsafe.Add(a,_consts[126]))
av=base.I64_reinterpret_f64(aJ)
a2=base.I32_wrap_i64(av)<<4&2032
bH= *_f64(a,uint32(a2)+uint32(_consts[127]))
aa=base.F64_add(base.F64_mul(base.F64_mul(Z,Z),base.F64_add(base.F64_mul(s,bD),bE)),base.F64_add(base.F64_mul(Z,base.F64_add(base.F64_mul(s,bF),bG)),base.F64_add(bH,s)))
ca= *_i64(a,uint32(a2)+uint32(_consts[128]))
aw=ca+av<<45
if a1==0{goto U
}
aR=base.F64_reinterpret_i64(aw)
c=base.F64_add(base.F64_mul(aR,aa),aR)
goto b
q:a1=y
goto h
r:c=float64(1)
goto b
s:c=float64(0)
goto b
t:c=base.F64_add(G,float64(1))
goto b
u:by=Fn37870(m,0)
a=m.M
c=by
goto b
U:if av&2147483648==0{goto V
}
ab=base.F64_reinterpret_i64(aw+4602678819172646912)
aM=base.F64_mul(ab,aa)
t=base.F64_add(aM,ab)
if base.F64_lt(t,float64(1))!=0{goto W
}
aP=t
X:aQ=base.F64_mul(aP,float64(2.2250738585072014e-308))
Y:c=aQ
goto b
V:aL=base.F64_reinterpret_i64(aw-4544132024016830464)
aQ=base.F64_mul(base.F64_add(base.F64_mul(aL,aa),aL),float64(5.486124068793689e+303))
goto Y
W:aN=float64(1)
aO=base.F64_add(t,aN)
aP=base.F64_add(base.F64_add(aO,base.F64_add(base.F64_add(aM,base.F64_sub(ab,t)),base.F64_add(t,base.F64_sub(aN,aO)))),float64(-1))
goto X
v:if I<ag{goto Z
}
if 254<b{g=b
goto c
}
ai=b
aa:K=ai+1
bW=Fn27028(m,K,0,af)
a=m.M
if 253<ai{g=K
goto c
}
if bW<I{ai=K
goto aa
}
g=K
c:aj=g-b
goto w
Z:if b<=0{g=b
goto c
}
ah=b
ab:J=ah-1
bV=Fn27028(m,J,0,af)
a=m.M
if uint32(ah)<2{g=J
goto c
}
if I<bV{ah=J
goto ab
}
g=J
goto c
x:ak=aj
goto y
z:al=ak
goto A
B:am=a7
goto C
D:a9=255
goto E
e:ba=b+0
bb=0
if bb<ba{goto ac
}
ao=bb
ad:if 255<=ao{goto ae
}
bc=ao
af:b0=int32(*_u16(a,uint32(an+bc<<1)))
bd=b0
goto H
G:an=25074448
goto e
F:an=25073936
goto e
ac:ao=ba
goto ad
ae:bc=255
goto af
f:be=b+al
bf=0
if bf<be{goto ag
}
aq=bf
ah:if 255<=aq{goto ai
}
bg=aq
aj:b3=int32(*_u16(a,uint32(ap+bg<<1)))
bh=b3
goto K
J:ap=25074448
goto f
I:ap=25073936
goto f
ag:aq=be
goto ah
ai:bg=255
goto aj
L:aS=base.F64_convert_i32_s(base.I32_extend16_s(bh))
aT=base.F64_convert_i32_s(base.I32_extend16_s(bd))
aU=base.F64_div(aS,aT)
aV=base.F64_mul(D,base.F64_mul(aU,aU))
if base.F64_lt(aV,C)!=0{goto ak
}
aW=C
al:bj=int64(*_i32(a,uint32(u)+68))
*_i64(a,uint32(l2))=base.I64_trunc_sat_f64_s(base.F64_div(base.F64_sub(aW,D),c))+bj<<1+(bj*base.I64_trunc_sat_f64_s(base.F64_sub(base.F64_mul(B,base.F64_div(aT,aS)),B))+256)>>9
goto M
ak:aW=aV
goto al
}
func Fn29346(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var aA,b,aB,aC,aD,aE,aF,aG,aH,aI,aJ,p,aK,aL,d,x int32
var y,f,aM,aN,aO,aP,aQ,aR,aS,aT,z,g,h,i,j,A int32
var B,aU,C,D,E,F,aV,G,q,r,H,I,e,J,K,L int32
var aW,aX,aY,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,k,ac,ad,aZ,c,a0,ae,a1,a2,af,ag,a3,a4,a5 int32
var ah,a6,a7,l,a8,ai,aj,ak,al,am,an,s,ao,ap,n,aq int32
var t,ar,as,o,a9,u,at,au,ba,bb,bc,av,bd,aw,be int32
var bf,ax,v,ay,w,az,bg int64
aA=m.G0
b=aA-32960
m.G0=b
aB= *_i32(a,uint32(l1)+uint32(_consts[129]))
aC= *_i32(a,uint32(aB))
aD=int32(*_u8(a,uint32(aC)))
aE=int32(*_u8(a,uint32(l3)+7))
if aE==2{goto d
}
aJ= *_i32(a,uint32(l3))
p=aJ
e:aK= *_i32(a,uint32(l2))
*_i32(a,uint32(l5))=aK
aL= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l5)+4)=aL
d=int32(*_u8(a,uint32(l4)+uint32(_consts[131])))
if uint32(l7)<=1{goto f
}
bc= *_i32(a,uint32(l0)+uint32(_consts[135]))
av=2
bd= *_i32(a,uint32(l0)+uint32(_consts[136]))
if bd==av{goto g
}
aw=av
h:Fn29343(m,l0,l1,l4,l5,p,d,l6,base.B2i32(bc==0),aw,0)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
i:m.G0=b+32960
return
d:aF= *_i32(a,uint32(aD<<4)+uint32(_consts[130]))
aG=int32(*_i8(a,uint32(l3)+5))
aH=int32(*_i8(a,uint32(l3)+4))
aI= *_i32(a,uint32(aF+aG<<6+aH<<2))
p=aI+24798208
goto e
f:x=1
y=l7^x
f=l1+y*20
aM= *_i32(a,uint32(f)+288)
bf= *_i64(a,uint32(f)+272)
aN= *_i32(a,uint32(l1)+uint32(_consts[132]))
aO= *_i32(a,uint32(aN)+140)
aP= *_i32(a,uint32(l1)+248)
aQ= *_i32(a,uint32(l1)+224)
aR= *_i32(a,uint32(l1)+244)
aS= *_i32(a,uint32(l1)+228)
aT= *_i32(a,uint32(l1)+uint32(_consts[129]))
z= *_i32(a,uint32(aT))
g= *_i32(a,uint32(f)+280)
h= *_i32(a,uint32(f)+284)
i= *_i32(a,uint32(l0)+uint32(_consts[133]))
j= *_i32(a,uint32(l0)+uint32(_consts[134]))
A= -1
if i<<(uint(x)%32)<g{goto a
}
if j<<1<h{goto a
}
if g<<4<i{goto a
}
if h<<4<j{q= -1
r=A
goto c
}
B=2
aU=base.I32_div_s(j,B)
C=14
D=base.I32_div_s(aU+h<<(uint(C)%32),j)
E=8
F=4
*_i32(a,uint32(b)+uint32(_consts[137]))=(D+E)>>(uint(F)%32)
aV=base.I32_div_s(i,B)
G=base.I32_div_s(aV+g<<(uint(C)%32),i)
*_i32(a,uint32(b)+uint32(_consts[138]))=(G+E)>>(uint(F)%32)
q=D
r=G
c: *_i32(a,uint32(b)+uint32(_consts[139]))=q
*_i32(a,uint32(b)+uint32(_consts[140]))=r
*_i64(a,uint32(b)+uint32(_consts[141]))=0
H=int32(*_u8(a,uint32(z)+22))
I=int32(*_u8(a,uint32(z)+20))
*_i32(a,uint32(b)+uint32(_consts[142]))=0
e= *_i32(a,uint32(l1)+uint32(_consts[143]))
*_i32(a,uint32(b)+uint32(_consts[144]))=e
J= *_i32(a,uint32(l1)+248)
*_i32(a,uint32(b)+uint32(_consts[145]))=J
K= *_i32(a,uint32(l1)+244)
*_i32(a,uint32(b)+uint32(_consts[146]))=K
L=2
*_i32(a,uint32(b)+uint32(_consts[147]))=aS<<(uint(L)%32)>>(uint(aR)%32)
*_i32(a,uint32(b)+uint32(_consts[148]))=aQ<<(uint(L)%32)>>(uint(aP)%32)
aW=int32(*_u8(a,uint32(l4)+uint32(_consts[149])))
*_i32(a,uint32(b)+uint32(_consts[150]))=aW
*_i32(a,uint32(b)+uint32(_consts[151]))=d
aX= *_i32(a,uint32(l1)+uint32(_consts[132]))
aY= *_i32(a,uint32(aX)+140)
N=3
O=1
*_i32(a,uint32(b)+uint32(_consts[152]))=int32(uint32(aY)>>(uint(N)%32))&O
P=4096
Q=288
R=10
*_i32(a,uint32(b)+uint32(_consts[153]))=P-int32(uint32(Q)>>(uint(K)%32))<<(uint(R)%32)
*_i32(a,uint32(b)+uint32(_consts[154]))=P-int32(uint32(Q)>>(uint(J)%32))<<(uint(R)%32)
S=25393280
if int32(base.Ui32(int32(131077))>>(uint(l4)%32))&O!=0{goto j
}
T=S
k:if I==4{goto l
}
U=T
m: *_i32(a,uint32(b)+uint32(_consts[155]))=I<<(uint(N)%32)+U
V=25393280
if int32(base.Ui32(int32(65539))>>(uint(l4)%32))&1!=0{goto n
}
W=V
o:if H==4{goto p
}
X=W
q: *_i32(a,uint32(b)+uint32(_consts[156]))=H<<3+X
*_i64(a,uint32(b)+uint32(_consts[157]))=bf
*_i32(a,uint32(b)+uint32(_consts[158]))=g
*_i32(a,uint32(b)+uint32(_consts[159]))=h
*_i32(a,uint32(b)+uint32(_consts[160]))=aM
*_i32(a,uint32(b)+uint32(_consts[161]))=0
Y=10
if e<=Y{goto r
}
Z=e
s: *_i32(a,uint32(b)+uint32(_consts[162]))=Z-7
aa=11
if e<aa{goto t
}
ab=21-e
u: *_i32(a,uint32(b)+uint32(_consts[163]))=ab
*_i32(a,uint32(b)+uint32(_consts[164]))=0
ax=0
*_i64(a,uint32(b)+uint32(_consts[165]))=ax
*_i64(a,uint32(b)+uint32(_consts[166]))=ax
*_i32(a,uint32(b)+uint32(_consts[167]))=b+32944
if aO&8!=0{goto v
}
k=b
w:ac=l5+y<<2
ad=b+32772
aZ=m.G0
c=aZ-32
m.G0=c
a0=int32(*_i16(a,uint32(ac)+2))
ae=1
a1= *_i32(a,uint32(b)+uint32(_consts[146]))
a2= *_i32(a,uint32(b)+uint32(_consts[147]))
af=4
ag=int32(int64(a0<<(uint(ae-a1)%32))+int64(a2<<(uint(af)%32)))
a3=int32(*_i16(a,uint32(ac)))
a4= *_i32(a,uint32(b)+uint32(_consts[145]))
a5= *_i32(a,uint32(b)+uint32(_consts[148]))
ah=int32(int64(a3<<(uint(ae-a4)%32))+int64(a5<<(uint(af)%32)))
a6= *_i32(a,uint32(b)+uint32(_consts[159]))
a7= *_i32(a,uint32(b)+uint32(_consts[158]))
l= *_i32(a,uint32(b)+uint32(_consts[167]))
a8=Fn26782(m,l)
a=m.M
if a8==0{goto x
}
aj= *_i32(a,uint32(l)+4)
v=base.I64_extend_i32_s(aj)*base.I64_extend_i32_s(ah)+base.I64_extend_i32_s(aj<<3-131072)
if v<0{goto y
}
ay=int64(uint64(v+128)>>8)
z:ak= *_i32(a,uint32(l))
w=base.I64_extend_i32_s(ak)*base.I64_extend_i32_s(ag)+base.I64_extend_i32_s(ak<<3-131072)
if w<0{goto A
}
az=int64(uint64(w+128)>>8)
B:al=base.I32_wrap_i64(az)
am=base.I32_wrap_i64(ay)
C:bg= *_i64(a,uint32(l)+8)
*_i64(a,uint32(c)+8)=bg
an= *_i32(a,uint32(b)+uint32(_consts[154]))
s=am+32
ao=a6<<10+4096
if s<ao{goto D
}
ap=ao
E:if s<an{goto F
}
n=ap
G: *_i32(a,uint32(c)+28)=n
*_i32(a,uint32(c)+20)=n&1023
aq= *_i32(a,uint32(b)+uint32(_consts[153]))
t=al+32
ar=a7<<10+4096
if t<ar{goto H
}
as=ar
I:if t<aq{goto J
}
o=as
K: *_i32(a,uint32(c)+24)=o
*_i32(a,uint32(c)+16)=o&1023
a9= *_i32(a,uint32(b)+uint32(_consts[168]))
u= *_i32(a,uint32(b)+uint32(_consts[160]))
at=10
au=a9+u*(n>>(uint(at)%32))+o>>(uint(at)%32)
ba= *_i32(a,uint32(b)+uint32(_consts[169]))
if uint32(ba)<=1{goto L
}
Fn26788(m,au,u,k,d,ad,c+8)
a=m.M
M:m.G0=c+32
Fn29344(m,l0,l1,l4,l5+l7<<2,k,p,d,l6,l7)
a=m.M
bb=m.ExcPending
if bb!=0{goto b
}
goto i
a:q= -1
r=A
goto c
j:T=25391872
goto k
l:U=S
goto m
n:W=25391872
goto o
p:X=V
goto q
r:Z=Y
goto s
t:ab=aa
goto u
v:k=int32(uint32(b)>>1)
goto w
x:ai=6
al=ag<<(uint(ai)%32)
am=ah<<(uint(ai)%32)
goto C
y:ay=0-int64(uint64(128-v)>>8)
goto z
A:az=0-int64(uint64(128-w)>>8)
goto B
D:ap=s
goto E
F:n=an
goto G
H:as=t
goto I
J:o=aq
goto K
L:Fn26783(m,au,u,k,d,ad,c+8)
a=m.M
goto M
b:return
g:aw=1
goto h
}
func Fn30039(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var aU,c,d,e,f,g,h,i,j,k,l,n,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var b,I,aV,J,K,L,N,O,P,Q,R,S,T,U,V,W int32
var X,Y,Z,aW,aa,ab,ac,ad,ae,af,ag,ah,aX,ai,aj,ak int32
var al,am,an,aY,ao,ap,aq,ar,aZ,as,at,a0,au,av,a1,aw int32
var ax,ay,az,a2,aA,aB,a3,aC,aD,a4,aE,aF,aG,aH,a5,aI int32
var aJ,a6,aK,aL,a7,aM,aN,aO,aP,a8,aQ,aR,a9,aS,aT int32
aU=int32(*_u16(a,uint32(l1)+6))
c=int32(*_u8(a,uint32(l0)+98))
d=int32(*_u8(a,uint32(l0)+96))
e=c+d
f=int32(*_u8(a,uint32(l0)+99))
g=int32(*_u8(a,uint32(l0)+97))
h=f+g
i=e-h
j=int32(*_u8(a,uint32(l0)+34))
k=int32(*_u8(a,uint32(l0)+32))
l=j+k
n=int32(*_u8(a,uint32(l0)+35))
o=int32(*_u8(a,uint32(l0)+33))
p=n+o
q=l-p
r=i+q
s=int32(*_u8(a,uint32(l0)+66))
t=int32(*_u8(a,uint32(l0)+64))
u=s+t
v=int32(*_u8(a,uint32(l0)+67))
w=int32(*_u8(a,uint32(l0)+65))
x=v+w
y=u-x
z=int32(*_u8(a,uint32(l0)+2))
A=int32(*_u8(a,uint32(l0)))
B=z+A
C=int32(*_u8(a,uint32(l0)+3))
D=int32(*_u8(a,uint32(l0)+1))
E=C+D
F=B-E
G=y+F
H=r+G
b=31
I=H>>(uint(b)%32)
aV=int32(*_u16(a,uint32(l1)+4))
J=d-c
K=g-f
L=J-K
N=k-j
O=o-n
P=N-O
Q=L+P
R=t-s
S=w-v
T=R-S
U=A-z
V=D-C
W=U-V
X=T+W
Y=Q+X
Z=Y>>(uint(b)%32)
aW=int32(*_u16(a,uint32(l1)+2))
aa=K+J
ab=N+O
ac=aa+ab
ad=S+R
ae=V+U
af=ad+ae
ag=ac+af
ah=ag>>(uint(b)%32)
aX=int32(*_u16(a,uint32(l1)))
ai=e+h
aj=p+l
ak=ai+aj
al=u+x
am=B+E
an=al+am
aY=int32(*_u16(a,uint32(l1)+8))
ao=aj-ai
ap=am-al
aq=ao+ap
ar=aq>>(uint(b)%32)
aZ=int32(*_u16(a,uint32(l1)+16))
as=ap-ao
at=as>>(uint(b)%32)
a0=int32(*_u16(a,uint32(l1)+24))
au=an-ak
av=au>>(uint(b)%32)
a1=int32(*_u16(a,uint32(l1)+10))
aw=ab-aa
ax=ae-ad
ay=aw+ax
az=ay>>(uint(b)%32)
a2=int32(*_u16(a,uint32(l1)+18))
aA=ax-aw
aB=aA>>(uint(b)%32)
a3=int32(*_u16(a,uint32(l1)+26))
aC=af-ac
aD=aC>>(uint(b)%32)
a4=int32(*_u16(a,uint32(l1)+12))
aE=P-L
aF=W-T
aG=aE+aF
aH=aG>>(uint(b)%32)
a5=int32(*_u16(a,uint32(l1)+20))
aI=aF-aE
aJ=aI>>(uint(b)%32)
a6=int32(*_u16(a,uint32(l1)+28))
aK=X-Q
aL=aK>>(uint(b)%32)
a7=int32(*_u16(a,uint32(l1)+14))
aM=q-i
aN=F-y
aO=aM+aN
aP=aO>>(uint(b)%32)
a8=int32(*_u16(a,uint32(l1)+22))
aQ=aN-aM
aR=aQ>>(uint(b)%32)
a9=int32(*_u16(a,uint32(l1)+30))
aS=G-r
aT=aS>>(uint(b)%32)
return aU*(H^I-I)+(aV*(Y^Z-Z)+(aW*(ag^ah-ah)+(aX*(ak+an)+aY*(aq^ar-ar)+aZ*(as^at-at)+a0*(au^av-av))+a1*(ay^az-az)+a2*(aA^aB-aB)+a3*(aC^aD-aD))+a4*(aG^aH-aH)+a5*(aI^aJ-aJ)+a6*(aK^aL-aL))+a7*(aO^aP-aP)+a8*(aQ^aR-aR)+a9*(aS^aT-aT)
}
func Fn30099(m*base.Module,l0 int32,l1 int32,l2 int64,l3 int32,l4 int32,l5 int32){a:=m.M
var S,u,v,w,T,x,U,g,y,d,h,i,V,W,z,X int32
var A,Y,B,q,Z,r,aa,C,D,ab,j,E,F,G,ac,H int32
var ad,k,I,e,l,n,ae,af,J,ag,K,ah,L,b,N,O int32
var o,ai,P,Q,c,f,aj,s,p,ak int32
var al,am,an,t,ao,R,ap,aq,ar int64
if l5<=l4{goto a
}
S= *_i32(a,uint32(l0)+4)
if 500<=S{goto e
}
q= *_i32(a,uint32(l0)+uint32(_consts[170]))
if q!=0{goto f
}
r= *_i32(a,uint32(l0)+uint32(_consts[171]))
if r!=0{goto g
}
t=1
C=32
D=0
ao=base.I64_div_u_s(int64(2147418112),t)
R=base.I64_extend_i32_u(C)
if 4294967295<uint64(t*R){j=D
goto d
}
if uint64(ao)<uint64(R){j=D
goto d
}
ab=Fn38022(m,C*base.I32_wrap_i64(t))
a=m.M
j=ab
d:if j!=0{b=j
goto b
}
E=1
F= *_i32(a,uint32(l0)+uint32(_consts[169]))
if(l5-l4)&E!=0{goto h
}
k=l4
i:if l4+E==l5{goto a
}
I=0-l3
e=F+k<<3
l=k<<1
n=k
j:aq= *_i64(a,uint32(e))
if l2<aq{goto k
}
l:J=e+8
ar= *_i64(a,uint32(J))
if l2<ar{goto m
}
n:L=n+2
if l5!=L{e=e+16
l=l+4
n=L
goto j
}
a:return
e:u=1
v= *_i32(a,uint32(l0)+uint32(_consts[169]))
if(l5-l4)&u!=0{goto o
}
g=l4
p:if l4+u==l5{goto a
}
y=0-l3
d=v+g<<3
h=g<<1
i=g
q:am= *_i64(a,uint32(d))
if l2<am{goto r
}
s:z=d+8
an= *_i64(a,uint32(z))
if l2<an{goto t
}
u:B=i+2
if l5!=B{d=d+16
h=h+4
i=B
goto q
}
goto a
o:w=v+l4<<3
al= *_i64(a,uint32(w))
if l2<al{goto v
}
w:g=l4+1
goto p
v: *_i64(a,uint32(w))=l2
T= *_i32(a,uint32(l0)+uint32(_consts[172]))
x=1
U=l4-l3+x
*_u16(a,uint32(T+l4<<(uint(x)%32)))=uint16(U)
goto w
r: *_i64(a,uint32(d))=l2
V= *_i32(a,uint32(l0)+uint32(_consts[172]))
W=i+y+1
*_u16(a,uint32(V+h))=uint16(W)
goto s
t: *_i64(a,uint32(z))=l2
X= *_i32(a,uint32(l0)+uint32(_consts[172]))
A=2
Y=i+y+A
*_u16(a,uint32(X+h+A))=uint16(Y)
goto u
b: *_i32(a,uint32(b)+16)=l3
*_i64(a,uint32(b))=l2
*_i32(a,uint32(b)+12)=l5
*_i32(a,uint32(b)+8)=l4
if l1==0{goto x
}
O=l1
y:o=O
z:ai= *_i32(a,uint32(o)+8)
if ai<=l4{Q=o
goto A
}
P= *_i32(a,uint32(o)+20)
if P!=0{o=P
goto z
}
B:Q=0
A:c=Q
C:if c==0{goto D
}
f= *_i32(a,uint32(c)+24)
if f==0{goto E
}
aj= *_i32(a,uint32(f)+8)
if aj<l4{c=f
goto C
}
*_i32(a,uint32(f)+20)=b
*_i32(a,uint32(b)+24)=f
p=c+24
c: *_i32(a,uint32(p))=b
*_i32(a,uint32(b)+20)=c
ak= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ak+1
goto a
f:Z= *_i32(a,uint32(q)+24)
*_i32(a,uint32(l0)+uint32(_consts[170]))=Z
b=q
goto b
g:aa= *_i32(a,uint32(r)+24)
*_i32(a,uint32(l0)+uint32(_consts[171]))=aa
b=r
goto b
h:G=F+l4<<3
ap= *_i64(a,uint32(G))
if l2<ap{goto F
}
G:k=l4+1
goto i
F: *_i64(a,uint32(G))=l2
ac= *_i32(a,uint32(l0)+uint32(_consts[172]))
H=1
ad=l4-l3+H
*_u16(a,uint32(ac+l4<<(uint(H)%32)))=uint16(ad)
goto G
k: *_i64(a,uint32(e))=l2
ae= *_i32(a,uint32(l0)+uint32(_consts[172]))
af=n+I+1
*_u16(a,uint32(ae+l))=uint16(af)
goto l
m: *_i64(a,uint32(J))=l2
ag= *_i32(a,uint32(l0)+uint32(_consts[172]))
K=2
ah=n+I+K
*_u16(a,uint32(ag+l+K))=uint16(ah)
goto n
x:N= *_i32(a,uint32(l0))
if N==0{goto B
}
O=N
goto y
D:s= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+24)=s
if s==0{p=l0
goto c
}
*_i32(a,uint32(s)+20)=b
p=l0
goto c
E: *_i32(a,uint32(b)+24)=0
p=c+24
goto c
}
func Fn30119(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h,i,j,k,e,l,n,o,p,N,O,P,b,d,c,f int32
var q,Q,R,S,r,s,T,U,t,g,u,v,V,w,x,W int32
var X,y,z,Y,A,Z,aa,B,C,ab,D,E,ac,ad,F,G int32
var ae,H,af,ag,I,J,ah,K,ai,aj,L int32
h=4
i=1028
j=2052
k=3076
e=3304
c:l=256
switch e-3305{case 0:b=l2+h
d=l0+h
c=l
f=l1+h
goto b
case 1:goto d
case 2:goto e
case 3:goto f
default:}
n=280
o= *_i32(a,uint32(l2)+3236)
if o<=0{goto g
}
p=int32(int64(int32(1)<<(uint(o)%32))+int64(n))
h:N= *_i32(a,uint32(l2))
O= *_i32(a,uint32(l1))
P= *_i32(a,uint32(l0))
b=N
d=P
c=p
f=O
b:q=int32(*_u8(a,uint32(l0+e)))
if l1==l2{goto i
}
s=int32(*_u8(a,uint32(l1+e)))
if q!=0{goto j
}
g=c<<2
if s!=0{goto k
}
if g==0{goto a
}
base.MemoryFill(m,b,int32(0),g)
a:u=e+1
if u!=3309{e=u
goto c
}
v=int32(*_u16(a,uint32(l0)+3240))
V=int32(*_u16(a,uint32(l1)+3240))
if v!=V{goto l
}
w=v
m: *_u16(a,uint32(l2)+3240)=uint16(w)
x=1
W=int32(*_u8(a,uint32(l0)+3304))
if W!=0{goto n
}
X=int32(*_u8(a,uint32(l1)+3304))
y=base.B2i32(X!=0)
o: *_u8(a,uint32(l2)+3304)=uint8(y)
z=int32(*_u16(a,uint32(l0)+3242))
Y=int32(*_u16(a,uint32(l1)+3242))
if z!=Y{goto p
}
A=z
q: *_u16(a,uint32(l2)+3242)=uint16(A)
Z=int32(*_u8(a,uint32(l0)+3305))
if Z!=0{goto r
}
aa=int32(*_u8(a,uint32(l1)+3305))
B=base.B2i32(aa!=0)
s: *_u8(a,uint32(l2)+3305)=uint8(B)
C=int32(*_u16(a,uint32(l0)+3244))
ab=int32(*_u16(a,uint32(l1)+3244))
if C!=ab{goto t
}
D=C
u: *_u16(a,uint32(l2)+3244)=uint16(D)
E=1
ac=int32(*_u8(a,uint32(l0)+3306))
if ac!=0{goto v
}
ad=int32(*_u8(a,uint32(l1)+3306))
F=base.B2i32(ad!=0)
w: *_u8(a,uint32(l2)+3306)=uint8(F)
G=int32(*_u16(a,uint32(l0)+3246))
ae=int32(*_u16(a,uint32(l1)+3246))
if G!=ae{goto x
}
H=G
y: *_u16(a,uint32(l2)+3246)=uint16(H)
af=int32(*_u8(a,uint32(l0)+3307))
if af!=0{goto z
}
ag=int32(*_u8(a,uint32(l1)+3307))
I=base.B2i32(ag!=0)
A: *_u8(a,uint32(l2)+3307)=uint8(I)
J=int32(*_u16(a,uint32(l0)+3248))
ah=int32(*_u16(a,uint32(l1)+3248))
if J!=ah{goto B
}
K=J
C: *_u16(a,uint32(l2)+3248)=uint16(K)
ai=int32(*_u8(a,uint32(l0)+3308))
if ai!=0{goto D
}
aj=int32(*_u8(a,uint32(l1)+3308))
L=base.B2i32(aj!=0)
E: *_u8(a,uint32(l2)+3308)=uint8(L)
return
f:b=l2+k
d=l0+k
c=40
f=l1+k
goto b
e:b=l2+j
d=l0+j
c=l
f=l1+j
goto b
d:b=l2+i
d=l0+i
c=l
f=l1+i
goto b
g:p=n
goto h
i:if q==0{goto a
}
Q=int32(*_u8(a,uint32(l2+e)))
if Q!=0{goto F
}
r=c<<2
if r==0{goto a
}
base.MemoryCopy(m,b,d,r)
goto a
F:R= *(*int32)(unsafe.Add(a,_consts[173]))
m.T0[R].(func(*base.Module,int32,int32,int32))(m,d,b,c)
a=m.M
S=m.ExcPending
if S==0{goto a
}
G:return
j:if s!=0{goto H
}
t=c<<2
if t==0{goto a
}
base.MemoryCopy(m,b,d,t)
goto a
H:T= *(*int32)(unsafe.Add(a,_consts[174]))
m.T0[T].(func(*base.Module,int32,int32,int32,int32))(m,d,f,b,c)
a=m.M
U=m.ExcPending
if U!=0{goto G
}
goto a
k:if g==0{goto a
}
base.MemoryCopy(m,b,f,g)
goto a
l:w= -1
goto m
n:y=x
goto o
p:A= -1
goto q
r:B=x
goto s
t:D= -1
goto u
v:F=E
goto w
x:H= -1
goto y
z:I=E
goto A
B:K= -1
goto C
D:L=1
goto E
}
func Fn30561(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var C,at,D,au,E,av,F,G,H,I,J,e,i,K,L,N int32
var O,P,Q,j,k,l,n,u,v,R,aw,b,S,ax,c,o int32
var ay,w,az,aA,T,aB,aC,g,p,aD,aE,q,aF,aG,x,aH int32
var d,r,aI,f,s,aJ,U,aK,aL,aM,y,aN,aO,aP,aQ,z int32
var aR,aS,aT,V,aU,aV,W,X,Y,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,ai,aj,aW,ak,al,aX,aY,am,aZ,h,an,a0,A,a1 int32
var t,ao,a2,ap,a3,aq,ar,a4,as,a5,a6,a7,B,a8,a9,ba int32
var bb int32
C=l2<<2
at= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(C+at))
au= *_i32(a,uint32(l1)+4)
E= *_i32(a,uint32(au+C))
av= *_i32(a,uint32(l1))
F=av+l2<<3
G= *_i32(a,uint32(F)+4)
H= *_i32(a,uint32(F))
I= *_i32(a,uint32(l3)+4)
J= *_i32(a,uint32(l3))
e= *_i32(a,uint32(l0)+324)
i= *_i32(a,uint32(l0)+452)
K= *_i32(a,uint32(i)+52)
L= *_i32(a,uint32(i)+48)
N= *_i32(a,uint32(i)+44)
O= *_i32(a,uint32(i)+40)
P= *_i32(a,uint32(l0)+112)
Q=int32(uint32(P)>>1)
if Q!=0{j=G
k=H
l=J
n=I
u=D
v=E
R=Q
for{aw=int32(*_i16(a,uint32(v)))
b=2
S=aw<<(uint(b)%32)
ax= *_i32(a,uint32(N+S))
c=1
o=e+ax<<(uint(c)%32)
ay=int32(*_i16(a,uint32(k+b)))
w=ay<<(uint(c)%32)
az=int32(*_i16(a,uint32(o+w)))
aA=int32(*_i16(a,uint32(u)))
T=aA<<(uint(b)%32)
aB= *_i32(a,uint32(L+T))
aC= *_i32(a,uint32(S+K))
g=16
p=e+(aB+aC)>>(uint(g)%32)<<(uint(c)%32)
aD=int32(*_u16(a,uint32(p+w)))
aE= *_i32(a,uint32(T+O))
q=e+aE<<(uint(c)%32)
aF=int32(*_u16(a,uint32(q+w)))
aG=int32(*_i16(a,uint32(k)))
x=aG<<(uint(c)%32)
aH=int32(*_u16(a,uint32(p+x)))
d=3
r=2016
aI=int32(*_u16(a,uint32(x+q)))
f=8
s=63488
aJ=int32(*_i16(a,uint32(o+x)))
U=int32(uint32(aJ)>>(uint(d)%32))
aK=aH<<(uint(d)%32)&r|aI<<(uint(f)%32)&s|U
*_u16(a,uint32(l))=uint16(aK)
aL=int32(uint32((aD<<(uint(d)%32)&r|aF<<(uint(f)%32)&s|int32(uint32(az)>>(uint(d)%32)))<<(uint(g)%32)|U)>>(uint(g)%32))
*_u16(a,uint32(l+b))=uint16(aL)
aM=int32(*_i16(a,uint32(j+b)))
y=aM<<(uint(c)%32)
aN=int32(*_i16(a,uint32(o+y)))
aO=int32(*_u16(a,uint32(p+y)))
aP=int32(*_u16(a,uint32(y+q)))
aQ=int32(*_i16(a,uint32(j)))
z=aQ<<(uint(c)%32)
aR=int32(*_u16(a,uint32(p+z)))
aS=int32(*_u16(a,uint32(z+q)))
aT=int32(*_i16(a,uint32(o+z)))
V=int32(uint32(aT)>>(uint(d)%32))
aU=aR<<(uint(d)%32)&r|aS<<(uint(f)%32)&s|V
*_u16(a,uint32(n))=uint16(aU)
aV=int32(uint32((aO<<(uint(d)%32)&r|aP<<(uint(f)%32)&s|int32(uint32(aN)>>(uint(d)%32)))<<(uint(g)%32)|V)>>(uint(g)%32))
*_u16(a,uint32(n+b))=uint16(aV)
W=4
X=j+W
Y=l+f
Z=k+W
aa=n+f
ab=u+b
ac=v+b
ad=R-c
if ad!=0{j=X
k=Z
l=Y
n=aa
u=ab
v=ac
R=ad
continue
}
break
break
}
ae=X
af=Z
ag=Y
ah=aa
ai=ab
aj=ac
}else{ae=G
af=H
ag=J
ah=I
ai=D
aj=E
}
if P&1!=0{aW=int32(*_i16(a,uint32(ai)))
ak=2
al=aW<<(uint(ak)%32)
aX= *_i32(a,uint32(L+al))
aY=int32(*_i16(a,uint32(aj)))
am=aY<<(uint(ak)%32)
aZ= *_i32(a,uint32(K+am))
h=1
an=e+(aX+aZ)>>16<<(uint(h)%32)
a0=int32(*_i16(a,uint32(af)))
A=a0<<(uint(h)%32)
a1=int32(*_u16(a,uint32(an+A)))
t=3
ao=2016
a2= *_i32(a,uint32(al+O))
ap=e+a2<<(uint(h)%32)
a3=int32(*_u16(a,uint32(ap+A)))
aq=8
ar=63488
a4= *_i32(a,uint32(am+N))
as=e+a4<<(uint(h)%32)
a5=int32(*_i16(a,uint32(as+A)))
a6=a1<<(uint(t)%32)&ao|a3<<(uint(aq)%32)&ar|int32(uint32(a5)>>(uint(t)%32))
*_u16(a,uint32(ag))=uint16(a6)
a7=int32(*_i16(a,uint32(ae)))
B=a7<<(uint(h)%32)
a8=int32(*_u16(a,uint32(an+B)))
a9=int32(*_u16(a,uint32(ap+B)))
ba=int32(*_i16(a,uint32(B+as)))
bb=a8<<(uint(t)%32)&ao|a9<<(uint(aq)%32)&ar|int32(uint32(ba)>>(uint(t)%32))
*_u16(a,uint32(ah))=uint16(bb)
}else{}
return
}
func Fn30567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,aq,F,ar,G,as,H,I,J,t,u,f,j,K,L,N int32
var O,P,Q,k,l,n,v,w,R,at,b,o,au,c,S,av int32
var d,p,aw,x,ax,ay,T,az,U,q,aA,aB,r,aC,V,s int32
var W,aD,y,aE,X,aF,Y,aG,Z,e,aH,z,aI,aJ,aK,aL int32
var A,aM,aN,aO,aa,ab,B,ac,ad,ae,af,ag,g,h,ah,ai int32
var aP,aQ,aj,ak,aR,i,al,aS,C,aT,aU,am,aV,an,aW,aX int32
var ao,aY,ap,aZ,D,a0,a1,a2 int32
E=l2<<2
aq= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E+aq))
ar= *_i32(a,uint32(l1)+4)
G= *_i32(a,uint32(ar+E))
as= *_i32(a,uint32(l1))
H=as+l2<<3
I= *_i32(a,uint32(H)+4)
J= *_i32(a,uint32(H))
t= *_i32(a,uint32(l3)+4)
u= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l0)+324)
j= *_i32(a,uint32(l0)+452)
K= *_i32(a,uint32(j)+52)
L= *_i32(a,uint32(j)+48)
N= *_i32(a,uint32(j)+44)
O= *_i32(a,uint32(j)+40)
P= *_i32(a,uint32(l0)+112)
Q=int32(uint32(P)>>1)
if Q!=0{k=0
l=I
n=J
v=F
w=G
R=Q
for{at=int32(*_i16(a,uint32(w)))
b=k+u
o=4
au=int32(*_i16(a,uint32(v)))
c=2
S=au<<(uint(c)%32)
av= *_i32(a,uint32(O+S))
d=1
p=f+av<<(uint(d)%32)
aw=int32(*_i16(a,uint32(n)))
x=aw<<(uint(d)%32)
ax=int32(*_u16(a,uint32(p+x)))
*_u16(a,uint32(b+o))=uint16(ax)
ay= *_i32(a,uint32(S+L))
T=at<<(uint(c)%32)
az= *_i32(a,uint32(K+T))
U=16
q=f+(ay+az)>>(uint(U)%32)<<(uint(d)%32)
aA=int32(*_u16(a,uint32(q+x)))
*_u16(a,uint32(b+c))=uint16(aA)
aB= *_i32(a,uint32(T+N))
r=f+aB<<(uint(d)%32)
aC=int32(*_u16(a,uint32(r+x)))
*_u16(a,uint32(b))=uint16(aC)
V=6
s=4095
*_u16(a,uint32(b+V))=uint16(s)
W=12
aD=int32(*_i16(a,uint32(n+c)))
y=aD<<(uint(d)%32)
aE=int32(*_u16(a,uint32(p+y)))
*_u16(a,uint32(b+W))=uint16(aE)
X=10
aF=int32(*_u16(a,uint32(y+q)))
*_u16(a,uint32(b+X))=uint16(aF)
Y=8
aG=int32(*_u16(a,uint32(y+r)))
*_u16(a,uint32(b+Y))=uint16(aG)
Z=14
*_u16(a,uint32(b+Z))=uint16(s)
e=k+t
aH=int32(*_i16(a,uint32(l)))
z=aH<<(uint(d)%32)
aI=int32(*_u16(a,uint32(p+z)))
*_u16(a,uint32(e+o))=uint16(aI)
aJ=int32(*_u16(a,uint32(z+q)))
*_u16(a,uint32(e+c))=uint16(aJ)
aK=int32(*_u16(a,uint32(z+r)))
*_u16(a,uint32(e))=uint16(aK)
*_u16(a,uint32(e+V))=uint16(s)
aL=int32(*_i16(a,uint32(l+c)))
A=aL<<(uint(d)%32)
aM=int32(*_u16(a,uint32(p+A)))
*_u16(a,uint32(e+W))=uint16(aM)
aN=int32(*_u16(a,uint32(A+q)))
*_u16(a,uint32(e+X))=uint16(aN)
aO=int32(*_u16(a,uint32(A+r)))
*_u16(a,uint32(e+Y))=uint16(aO)
*_u16(a,uint32(e+Z))=uint16(s)
aa=l+o
ab=n+o
B=k+U
ac=v+c
ad=w+c
ae=R-d
if ae!=0{k=B
l=aa
n=ab
v=ac
w=ad
R=ae
continue
}
break
break
}
af=aa
ag=ab
g=B+t
h=B+u
ah=ac
ai=ad
}else{af=I
ag=J
g=t
h=u
ah=F
ai=G
}
if P&1!=0{aP=int32(*_i16(a,uint32(ai)))
aQ=int32(*_i16(a,uint32(ah)))
aj=2
ak=aQ<<(uint(aj)%32)
aR= *_i32(a,uint32(O+ak))
i=1
al=f+aR<<(uint(i)%32)
aS=int32(*_i16(a,uint32(ag)))
C=aS<<(uint(i)%32)
aT=int32(*_u16(a,uint32(al+C)))
*_u16(a,uint32(h)+4)=uint16(aT)
aU= *_i32(a,uint32(ak+L))
am=aP<<(uint(aj)%32)
aV= *_i32(a,uint32(K+am))
an=f+(aU+aV)>>16<<(uint(i)%32)
aW=int32(*_u16(a,uint32(an+C)))
*_u16(a,uint32(h)+2)=uint16(aW)
aX= *_i32(a,uint32(am+N))
ao=f+aX<<(uint(i)%32)
aY=int32(*_u16(a,uint32(ao+C)))
*_u16(a,uint32(h))=uint16(aY)
ap=4095
*_u16(a,uint32(h)+6)=uint16(ap)
aZ=int32(*_i16(a,uint32(af)))
D=aZ<<(uint(i)%32)
a0=int32(*_u16(a,uint32(al+D)))
*_u16(a,uint32(g)+4)=uint16(a0)
a1=int32(*_u16(a,uint32(D+an)))
*_u16(a,uint32(g)+2)=uint16(a1)
a2=int32(*_u16(a,uint32(D+ao)))
*_u16(a,uint32(g))=uint16(a2)
*_u16(a,uint32(g)+6)=uint16(ap)
}else{}
return
}
func Fn30568(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,aq,F,ar,G,as,H,I,J,t,u,f,j,K,L,N int32
var O,P,Q,k,l,n,v,w,R,at,b,S,au,c,T,av int32
var d,o,aw,x,ax,p,ay,U,az,V,q,aA,aB,r,aC,s int32
var W,aD,y,aE,X,aF,Y,aG,Z,e,aH,z,aI,aJ,aK,aL int32
var A,aM,aN,aO,aa,ab,B,ac,ad,ae,af,ag,g,h,ah,ai int32
var aP,aQ,aj,ak,aR,i,al,aS,C,aT,aU,am,aV,an,aW,aX int32
var ao,aY,ap,aZ,D,a0,a1,a2 int32
E=l2<<2
aq= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E+aq))
ar= *_i32(a,uint32(l1)+4)
G= *_i32(a,uint32(ar+E))
as= *_i32(a,uint32(l1))
H=as+l2<<3
I= *_i32(a,uint32(H)+4)
J= *_i32(a,uint32(H))
t= *_i32(a,uint32(l3)+4)
u= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l0)+324)
j= *_i32(a,uint32(l0)+452)
K= *_i32(a,uint32(j)+52)
L= *_i32(a,uint32(j)+48)
N= *_i32(a,uint32(j)+44)
O= *_i32(a,uint32(j)+40)
P= *_i32(a,uint32(l0)+112)
Q=int32(uint32(P)>>1)
if Q!=0{k=0
l=I
n=J
v=F
w=G
R=Q
for{at=int32(*_i16(a,uint32(w)))
b=k+u
S=6
au=int32(*_i16(a,uint32(v)))
c=2
T=au<<(uint(c)%32)
av= *_i32(a,uint32(O+T))
d=1
o=f+av<<(uint(d)%32)
aw=int32(*_i16(a,uint32(n)))
x=aw<<(uint(d)%32)
ax=int32(*_u16(a,uint32(o+x)))
*_u16(a,uint32(b+S))=uint16(ax)
p=4
ay= *_i32(a,uint32(T+L))
U=at<<(uint(c)%32)
az= *_i32(a,uint32(K+U))
V=16
q=f+(ay+az)>>(uint(V)%32)<<(uint(d)%32)
aA=int32(*_u16(a,uint32(q+x)))
*_u16(a,uint32(b+p))=uint16(aA)
aB= *_i32(a,uint32(U+N))
r=f+aB<<(uint(d)%32)
aC=int32(*_u16(a,uint32(r+x)))
*_u16(a,uint32(b+c))=uint16(aC)
s=4095
*_u16(a,uint32(b))=uint16(s)
W=14
aD=int32(*_i16(a,uint32(n+c)))
y=aD<<(uint(d)%32)
aE=int32(*_u16(a,uint32(o+y)))
*_u16(a,uint32(b+W))=uint16(aE)
X=12
aF=int32(*_u16(a,uint32(y+q)))
*_u16(a,uint32(b+X))=uint16(aF)
Y=10
aG=int32(*_u16(a,uint32(y+r)))
*_u16(a,uint32(b+Y))=uint16(aG)
Z=8
*_u16(a,uint32(b+Z))=uint16(s)
e=k+t
aH=int32(*_i16(a,uint32(l)))
z=aH<<(uint(d)%32)
aI=int32(*_u16(a,uint32(o+z)))
*_u16(a,uint32(e+S))=uint16(aI)
aJ=int32(*_u16(a,uint32(z+q)))
*_u16(a,uint32(e+p))=uint16(aJ)
aK=int32(*_u16(a,uint32(z+r)))
*_u16(a,uint32(e+c))=uint16(aK)
*_u16(a,uint32(e))=uint16(s)
aL=int32(*_i16(a,uint32(l+c)))
A=aL<<(uint(d)%32)
aM=int32(*_u16(a,uint32(o+A)))
*_u16(a,uint32(e+W))=uint16(aM)
aN=int32(*_u16(a,uint32(A+q)))
*_u16(a,uint32(e+X))=uint16(aN)
aO=int32(*_u16(a,uint32(A+r)))
*_u16(a,uint32(e+Y))=uint16(aO)
*_u16(a,uint32(e+Z))=uint16(s)
aa=l+p
ab=n+p
B=k+V
ac=v+c
ad=w+c
ae=R-d
if ae!=0{k=B
l=aa
n=ab
v=ac
w=ad
R=ae
continue
}
break
break
}
af=aa
ag=ab
g=B+t
h=B+u
ah=ac
ai=ad
}else{af=I
ag=J
g=t
h=u
ah=F
ai=G
}
if P&1!=0{aP=int32(*_i16(a,uint32(ai)))
aQ=int32(*_i16(a,uint32(ah)))
aj=2
ak=aQ<<(uint(aj)%32)
aR= *_i32(a,uint32(O+ak))
i=1
al=f+aR<<(uint(i)%32)
aS=int32(*_i16(a,uint32(ag)))
C=aS<<(uint(i)%32)
aT=int32(*_u16(a,uint32(al+C)))
*_u16(a,uint32(h)+6)=uint16(aT)
aU= *_i32(a,uint32(ak+L))
am=aP<<(uint(aj)%32)
aV= *_i32(a,uint32(K+am))
an=f+(aU+aV)>>16<<(uint(i)%32)
aW=int32(*_u16(a,uint32(an+C)))
*_u16(a,uint32(h)+4)=uint16(aW)
aX= *_i32(a,uint32(am+N))
ao=f+aX<<(uint(i)%32)
aY=int32(*_u16(a,uint32(ao+C)))
*_u16(a,uint32(h)+2)=uint16(aY)
ap=4095
*_u16(a,uint32(h))=uint16(ap)
aZ=int32(*_i16(a,uint32(af)))
D=aZ<<(uint(i)%32)
a0=int32(*_u16(a,uint32(al+D)))
*_u16(a,uint32(g)+6)=uint16(a0)
a1=int32(*_u16(a,uint32(D+an)))
*_u16(a,uint32(g)+4)=uint16(a1)
a2=int32(*_u16(a,uint32(D+ao)))
*_u16(a,uint32(g)+2)=uint16(a2)
*_u16(a,uint32(g))=uint16(ap)
}else{}
return
}
func Fn30569(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var E,aq,F,ar,G,as,H,I,J,t,u,f,j,K,L,N int32
var O,P,Q,k,l,n,v,w,R,at,b,c,au,S,av,d int32
var o,aw,x,ax,p,ay,T,az,U,q,aA,V,aB,r,aC,s int32
var W,aD,y,aE,X,aF,Y,aG,Z,e,aH,z,aI,aJ,aK,aL int32
var A,aM,aN,aO,aa,ab,B,ac,ad,ae,af,ag,g,h,ah,ai int32
var aP,aQ,aj,ak,aR,i,al,aS,C,aT,aU,am,aV,an,aW,aX int32
var ao,aY,ap,aZ,D,a0,a1,a2 int32
E=l2<<2
aq= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E+aq))
ar= *_i32(a,uint32(l1)+4)
G= *_i32(a,uint32(ar+E))
as= *_i32(a,uint32(l1))
H=as+l2<<3
I= *_i32(a,uint32(H)+4)
J= *_i32(a,uint32(H))
t= *_i32(a,uint32(l3)+4)
u= *_i32(a,uint32(l3))
f= *_i32(a,uint32(l0)+324)
j= *_i32(a,uint32(l0)+452)
K= *_i32(a,uint32(j)+52)
L= *_i32(a,uint32(j)+48)
N= *_i32(a,uint32(j)+44)
O= *_i32(a,uint32(j)+40)
P= *_i32(a,uint32(l0)+112)
Q=int32(uint32(P)>>1)
if Q!=0{k=0
l=I
n=J
v=F
w=G
R=Q
for{at=int32(*_i16(a,uint32(w)))
b=k+u
c=2
au=int32(*_i16(a,uint32(v)))
S=au<<(uint(c)%32)
av= *_i32(a,uint32(O+S))
d=1
o=f+av<<(uint(d)%32)
aw=int32(*_i16(a,uint32(n)))
x=aw<<(uint(d)%32)
ax=int32(*_u16(a,uint32(o+x)))
*_u16(a,uint32(b+c))=uint16(ax)
p=4
ay= *_i32(a,uint32(S+L))
T=at<<(uint(c)%32)
az= *_i32(a,uint32(K+T))
U=16
q=f+(ay+az)>>(uint(U)%32)<<(uint(d)%32)
aA=int32(*_u16(a,uint32(q+x)))
*_u16(a,uint32(b+p))=uint16(aA)
V=6
aB= *_i32(a,uint32(T+N))
r=f+aB<<(uint(d)%32)
aC=int32(*_u16(a,uint32(r+x)))
*_u16(a,uint32(b+V))=uint16(aC)
s=4095
*_u16(a,uint32(b))=uint16(s)
W=10
aD=int32(*_i16(a,uint32(n+c)))
y=aD<<(uint(d)%32)
aE=int32(*_u16(a,uint32(o+y)))
*_u16(a,uint32(b+W))=uint16(aE)
X=12
aF=int32(*_u16(a,uint32(y+q)))
*_u16(a,uint32(b+X))=uint16(aF)
Y=14
aG=int32(*_u16(a,uint32(y+r)))
*_u16(a,uint32(b+Y))=uint16(aG)
Z=8
*_u16(a,uint32(b+Z))=uint16(s)
e=k+t
aH=int32(*_i16(a,uint32(l)))
z=aH<<(uint(d)%32)
aI=int32(*_u16(a,uint32(o+z)))
*_u16(a,uint32(e+c))=uint16(aI)
aJ=int32(*_u16(a,uint32(z+q)))
*_u16(a,uint32(e+p))=uint16(aJ)
aK=int32(*_u16(a,uint32(z+r)))
*_u16(a,uint32(e+V))=uint16(aK)
*_u16(a,uint32(e))=uint16(s)
aL=int32(*_i16(a,uint32(l+c)))
A=aL<<(uint(d)%32)
aM=int32(*_u16(a,uint32(o+A)))
*_u16(a,uint32(e+W))=uint16(aM)
aN=int32(*_u16(a,uint32(A+q)))
*_u16(a,uint32(e+X))=uint16(aN)
aO=int32(*_u16(a,uint32(A+r)))
*_u16(a,uint32(e+Y))=uint16(aO)
*_u16(a,uint32(e+Z))=uint16(s)
aa=l+p
ab=n+p
B=k+U
ac=v+c
ad=w+c
ae=R-d
if ae!=0{k=B
l=aa
n=ab
v=ac
w=ad
R=ae
continue
}
break
break
}
af=aa
ag=ab
g=B+t
h=B+u
ah=ac
ai=ad
}else{af=I
ag=J
g=t
h=u
ah=F
ai=G
}
if P&1!=0{aP=int32(*_i16(a,uint32(ai)))
aQ=int32(*_i16(a,uint32(ah)))
aj=2
ak=aQ<<(uint(aj)%32)
aR= *_i32(a,uint32(O+ak))
i=1
al=f+aR<<(uint(i)%32)
aS=int32(*_i16(a,uint32(ag)))
C=aS<<(uint(i)%32)
aT=int32(*_u16(a,uint32(al+C)))
*_u16(a,uint32(h)+2)=uint16(aT)
aU= *_i32(a,uint32(ak+L))
am=aP<<(uint(aj)%32)
aV= *_i32(a,uint32(K+am))
an=f+(aU+aV)>>16<<(uint(i)%32)
aW=int32(*_u16(a,uint32(an+C)))
*_u16(a,uint32(h)+4)=uint16(aW)
aX= *_i32(a,uint32(am+N))
ao=f+aX<<(uint(i)%32)
aY=int32(*_u16(a,uint32(ao+C)))
*_u16(a,uint32(h)+6)=uint16(aY)
ap=4095
*_u16(a,uint32(h))=uint16(ap)
aZ=int32(*_i16(a,uint32(af)))
D=aZ<<(uint(i)%32)
a0=int32(*_u16(a,uint32(al+D)))
*_u16(a,uint32(g)+2)=uint16(a0)
a1=int32(*_u16(a,uint32(D+an)))
*_u16(a,uint32(g)+4)=uint16(a1)
a2=int32(*_u16(a,uint32(D+ao)))
*_u16(a,uint32(g)+6)=uint16(a2)
*_u16(a,uint32(g))=uint16(ap)
}else{}
return
}
func Fn30639(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ae,l,af,ag,ah,ai,w,d,f,aj,b,n,g,x,h,ak int32
var y,al,z,am,an,A,k,B,C,ao,ap,p,aq,D,ar,q int32
var as,at,r,E,F,au,av,G,H,I,J,K,L,N,O,P int32
var c,s,aw,i,t,Q,u,R,v,o,S,ax,T,e,U,V int32
var ay,W,X,j,az,aA,Y,Z,aB,aC,aa,ab,aD,aE,ac,ad int32
ae=m.G0
l=ae-144
m.G0=l
af= *_i32(a,uint32(l0)+324)
ag= *_i32(a,uint32(l0)+420)
ah= *_i32(a,uint32(ag)+124)
if ah==8{ai= *_i32(a,uint32(l0)+212)
if ai==12{w=16
}else{w=1
}
d=w
}else{d=1
}
f=af+4096
aj= *_i32(a,uint32(l1)+80)
b=l2
n=0
for{g=n+l
x=96
h=n+aj
ak= *_i32(a,uint32(h+128))
y= -64
al=int32(*_i16(a,uint32(b-y)))
z=ak*(d*al)
am= *_i32(a,uint32(h))
an=int32(*_i16(a,uint32(b)))
A=am*(d<<13*an)|2048
k=12
B=(z*-11586+A)>>(uint(k)%32)
C=32
ao= *_i32(a,uint32(h+C))
ap=int32(*_i16(a,uint32(b+16)))
p=ao*(d*ap)
aq= *_i32(a,uint32(h+x))
D=48
ar=int32(*_i16(a,uint32(b+D)))
q=aq*(d*ar)
as= *_i32(a,uint32(h+160))
at=int32(*_i16(a,uint32(b+80)))
r=as*(d*at)
E=(p-(q+r))<<1
*_i32(a,uint32(g+x))=B-E
F=24
*_i32(a,uint32(g+F))=B+E
au= *_i32(a,uint32(h-y))
av=int32(*_i16(a,uint32(b+C)))
G=au*(d*10033*av)
H=z*5793+A
I=G+H
J=(p+r)*2998
K=13
L=J+(p+q)<<(uint(K)%32)
*_i32(a,uint32(g+120))=(I-L)>>(uint(k)%32)
*_i32(a,uint32(g))=(L+I)>>(uint(k)%32)
N=H-G
O=J+(r-q)<<(uint(K)%32)
*_i32(a,uint32(g+72))=(N-O)>>(uint(k)%32)
*_i32(a,uint32(g+D))=(N+O)>>(uint(k)%32)
P=n+4
if P!=F{b=b+2
n=P
continue
}
break
break
}
c=l
s=0
for{aw= *_i32(a,uint32(l3+s))
i=aw+l4<<1
t= *_i32(a,uint32(c+20))
Q=4
u= *_i32(a,uint32(c+Q))
R=(t+u)*2998
v= *_i32(a,uint32(c+12))
o=13
S=R+(v+u)<<(uint(o)%32)
ax= *_i32(a,uint32(c))
T=ax<<(uint(o)%32)+65536
e=16
U= *_i32(a,uint32(c+e))
V=T+U*5793
ay= *_i32(a,uint32(c+8))
W=ay*10033
X=V+W
j=32766
az=int32(*_u16(a,uint32(f+int32(uint32(S+X)>>(uint(e)%32))&j)))
*_u16(a,uint32(i))=uint16(az)
aA=int32(*_u16(a,uint32(f+int32(uint32(X-S)>>(uint(e)%32))&j)))
*_u16(a,uint32(i)+10)=uint16(aA)
Y=(u-(t+v))<<(uint(o)%32)
Z=U*-11586+T
aB=int32(*_u16(a,uint32(f+int32(uint32(Y+Z)>>(uint(e)%32))&j)))
*_u16(a,uint32(i)+2)=uint16(aB)
aC=int32(*_u16(a,uint32(f+int32(uint32(Z-Y)>>(uint(e)%32))&j)))
*_u16(a,uint32(i)+8)=uint16(aC)
aa=R+(t-v)<<(uint(o)%32)
ab=V-W
aD=int32(*_u16(a,uint32(f+int32(uint32(aa+ab)>>(uint(e)%32))&j)))
*_u16(a,uint32(i)+4)=uint16(aD)
aE=int32(*_u16(a,uint32(f+int32(uint32(ab-aa)>>(uint(e)%32))&j)))
*_u16(a,uint32(i)+6)=uint16(aE)
ac=24
ad=s+Q
if ad!=ac{c=c+ac
s=ad
continue
}
break
break
}
m.G0=l+144
return
}
func Fn31096(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var f,L,b,p,N,q,g,h,r,O,s,t,u,P,Q,v int32
var R,S,w,T,x,U,y,i,V,z,W,X,j,Y,Z,aa int32
var A,ab,ac,B,C,ad,ae,d,D,k,E,af,l,ag,F,ah int32
var n,ai,aj,ak,al,G,am,H,an,I,J,ao,K,ap,aq,c int32
var ar,as,at,au int32
var o,e int64
f=0
L=m.G0
b=L-48
m.G0=b
*_i32(a,uint32(b))=f
*_i32(a,uint32(b)+36)=l0
*_i32(a,uint32(b)+32)=l5
*_i32(a,uint32(b)+40)=f
p= *_i32(a,uint32(l6))
*_i32(a,uint32(b)+4)=p
N= *_i32(a,uint32(p))
o=0
*_i64(a,uint32(b)+8)=o
*_i64(a,uint32(b)+16)=o
*_i64(a,uint32(b)+24)=o
q= *_i32(a,uint32(l7)+608)
g=base.B2i32(l5==12288)|base.B2i32(l5==16384)
if g!=0{goto e
}
h=96
f:r=Fn30786(m,N,4,f,h,0,b+44)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(b)+20)=r
s= *_i32(a,uint32(b)+44)
if s!=0{c=s
goto b
}
*_i32(a,uint32(b)+24)=r
*_i32(a,uint32(b)+28)=h
base.MemoryFill(m,l0+24,int32(0),int32(156))
*_i32(a,uint32(l0)+152)=8720
*_i32(a,uint32(l0)+56)=65536
*_i64(a,uint32(l0)+40)=281474976710658
*_i32(a,uint32(l0)+32)=3342236
if g!=0{goto g
}
t=48
h: *_i32(a,uint32(l0)+180)=t
u=65535
*_i32(a,uint32(l0)+168)=u
*_i32(a,uint32(l0)+132)=u
e=281470681808895
*_i64(a,uint32(l0)+124)=e
*_i64(a,uint32(l0)+16)=e
*_i64(a,uint32(l0)+8)=e
*_i64(a,uint32(l0))=e
P= *_i32(a,uint32(l1)+12)
if P==0{goto i
}
x=Fn31039(m,l1,l2,b,b+44)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if x!=0{j=x
goto j
}
y=b+44
k:i= *_i32(a,uint32(b))
V= *_i32(a,uint32(y))
if i!=0{goto l
}
z=0
m:W=Fn31079(m,b+4,i,z)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
j=W
j:Y= *_i32(a,uint32(l1)+12)
if Y!=0{goto n
}
A=l3
o:Fn30820(m,A,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
p:if j!=0{c=j
goto b
}
ac= *_i32(a,uint32(l0)+128)
if ac!=65535{goto q
}
B=0
C=Fn31078(m,l6,l0,B,B)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if C!=0{c=C
goto b
}
if l5==12288{goto c
}
if l5==16384{goto c
}
ae= *_i32(a,uint32(l7)+128)
d= *_i32(a,uint32(ae)+60)
if d== -1{goto r
}
*_i32(a,uint32(l0)+644)=d
if d==0{goto d
}
F=d
s:ah= *_i32(a,uint32(q)+20)
n=m.T0[ah].(func(*base.Module,int32)int32)(m,F)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l7)+128)
*_i32(a,uint32(aj)+60)=n
if n<0{F=n
goto s
}
d:ak= *_i32(a,uint32(l0)+644)
if ak!=0{goto c
}
al= *_i32(a,uint32(l0)+528)
*_i32(a,uint32(l0)+644)=al
c:G= *_i32(a,uint32(l0)+532)
if G==0{goto t
}
am= *_i32(a,uint32(l0)+112)
H=Fn30803(m,l3,am+(l4+G))
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if H!=0{c=H
goto b
}
I=l0+604
J=Fn31094(m,I,l3,1,g)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if J!=0{c=J
goto b
}
K=0
ap=Fn31095(m,I,l0+640,K,K)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c=ap
b:ar= *_i32(a,uint32(b)+4)
as= *_i32(a,uint32(ar))
at= *_i32(a,uint32(b)+20)
Fn30730(m,as,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
m.G0=b+48
return c
e:h=513
goto f
a:return 0
g:t=513
goto h
i:Q= *_i32(a,uint32(l1)+20)
v=Fn30803(m,l3,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if v!=0{c=v
goto b
}
S= *_i32(a,uint32(l1)+24)
w=Fn30818(m,l3,S,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if w!=0{c=w
goto b
}
y=l1+24
goto k
l:z=i+V
goto m
n:Z= *_i32(a,uint32(l1)+32)
if Z!=0{goto p
}
aa= *_i32(a,uint32(l1))
A=aa
goto o
q:c=0
goto b
r:D= *_i32(a,uint32(l7)+96)
k= *_i32(a,uint32(D)+68)
*_i32(a,uint32(l0)+644)=k
if k==0{goto d
}
E=k
u:af= *_i32(a,uint32(q)+20)
l=m.T0[af].(func(*base.Module,int32)int32)(m,E)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(D)+68)=l
if l<0{E=l
goto u
}
goto d
t:c=0
goto b
}
func Fn34092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var aB,d,aC,r,aD,aE,aF,aG,aH,b,aI,N,aJ,s,aK,O int32
var i,j,P,aL,t,k,u,Q,R,S,e,aM,T,aN,v,w int32
var U,V,x,W,y,X,Y,Z,aa,ab,f,z,aO,ac,l,n int32
var ad,aP,A,o,B,ae,af,ag,g,aQ,ah,aR,C,D,ai,aj int32
var E,ak,F,al,am,an,ao,ap,h,aq,ar,c,aS,G,aT,aU int32
var aV,aW,H,aX,aY,aZ,a0,I,as,at,a1,a2,au,a3,a4,a5 int32
var a6,a7,av,aw,a8,a9,ba,bb,J,bc,bd,be,bf,bg,bh,bi int32
var bj,K,bk,bl,bm,bn,bo,p,bp,q,bq,br,ax,bs,ay,bt int32
var az,aA,L,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE int32
_,_,_,_,_=aE,aY,bd,bl,bv
aB=m.G0
d=aB-16
m.G0=d
*_i32(a,uint32(d)+12)=0
aC= *_i32(a,uint32(l0)+4)
r=Fn34278(m,64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if r!=0{goto h
}
i:Fn35252(m,aC,r,l5,d+12)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if l6!=0{goto j
}
bo=m.G0
p=bo-16
m.G0=p
*_i32(a,uint32(p)+12)=0
bp= *_i32(a,uint32(l0)+60)
q=Fn35250(m,bp,l2)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
if q==0{goto c
}
br= *_i32(a,uint32(q))
ax=Fn35250(m,br,l3)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
if ax==0{goto c
}
ay=Fn35887(m,l0+116,l4)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
if ay<0{goto c
}
az= *_i32(a,uint32(q))
aA=ax&base.I32_rotl(int32(-2),ay)
if aA!=0{goto k
}
Fn35259(m,az,l3)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(q))
bA= *_i32(a,uint32(bz)+24)
if bA!=0{goto c
}
bB= *_i32(a,uint32(l0)+60)
Fn35259(m,bB,l2)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
c:m.G0=p+16
bD= *_i32(a,uint32(l0)+140)
Fn35259(m,bD,l1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
f:m.G0=d+16
return
a:return
h:aE=Fn35514(m,r,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto i
j:aH=m.G0
b=aH-16
m.G0=b
*_i32(a,uint32(b)+12)=0
aI= *_i32(a,uint32(l0)+60)
N=Fn35250(m,aI,l2)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
if N==0{goto l
}
I=N
m:as=l0+116
at=Fn35887(m,as,l4)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if at<0{goto n
}
aw=at
o:a8= *_i32(a,uint32(I))
a9=Fn35250(m,a8,l3)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(I))
J=Fn34278(m,64)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if J!=0{goto p
}
q:Fn35256(m,bb,J,int32(int64(a9)|int64(int32(1)<<(uint(aw)%32))),b+12)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b:m.G0=b+16
bg= *_i32(a,uint32(l0)+140)
bh=Fn35262(m,bg,l1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
if bh!=0{goto f
}
bj= *_i32(a,uint32(l0)+140)
K=Fn34278(m,64)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if K!=0{goto r
}
s:Fn35256(m,bj,K,1,d+12)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
goto f
l:s=0
aK= *_i32(a,uint32(l2)+8)
O=int32(*_i16(a,uint32(l2)+4))
if O<s{goto t
}
i=O>>5
u:j=3
P=int32(*_u16(a,uint32(l2)+4))
if P&1!=0{f=255
goto d
}
aL= *_i32(a,uint32(l2)+8)
t=base.I32_extend16_s(P)
if t<0{goto v
}
k=t>>5
w:if s<k{goto x
}
u=k
y:Q=k-u
if i<Q{goto z
}
R=Q
A:S=0
if S<=i{goto B
}
e=S
C:aM= *_i32(a,uint32(l2)+16)
T=25891524
aN=base.B2i32(e<j)
v=base.B2i32(j<e)-aN
if e<j{goto D
}
w=j
E:if w<=0{f=v
goto d
}
if t&2!=0{goto F
}
U=aM
G:V=u<<1+U
if V==T{f=v
goto d
}
x=V
W=w+1
y=T
H:X=int32(*_u16(a,uint32(x)))
Y=int32(*_u16(a,uint32(y)))
if X==Y{goto I
}
f=int32(uint32(X-Y)>>15)|1
d: *_i32(a,uint32(b)+8)=25891524
if base.I32_extend8_s(f)!=0{goto J
}
ar=125
K:c=Fn34278(m,56)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if c==0{goto b
}
*_i32(a,uint32(c))=0
G=c+4
Fn35244(m,G,ar,b+12)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+12)
if 0<aU{goto b
}
*_i32(a,uint32(c))=G
*_i32(a,uint32(G)+16)=20621
aV= *_i32(a,uint32(b)+12)
if 0<aV{goto b
}
aW= *_i32(a,uint32(l0)+60)
H=Fn34278(m,64)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if H!=0{goto L
}
M:Fn35252(m,aW,H,c,b+12)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
I=c
goto m
t:i=aK
goto u
v:k=aL
goto w
x:u=s
goto y
z:R=i
goto A
B:e=R
goto C
D:w=e
goto E
F:U=l2+6
goto G
I:Z=2
aa=1
ab=W-aa
if aa<ab{x=x+Z
W=ab
y=y+Z
goto H
}
f=v
goto d
J:z=0
aO= *_i32(a,uint32(l2)+8)
ac=int32(*_i16(a,uint32(l2)+4))
if ac<z{goto N
}
l=ac>>5
O:n=3
ad=int32(*_u16(a,uint32(l2)+4))
if ad&1!=0{h=255
goto e
}
aP= *_i32(a,uint32(l2)+8)
A=base.I32_extend16_s(ad)
if A<0{goto P
}
o=A>>5
Q:if z<o{goto R
}
B=o
S:ae=o-B
if l<ae{goto T
}
af=ae
U:ag=0
if ag<=l{goto V
}
g=ag
W:aQ= *_i32(a,uint32(l2)+16)
ah=25891532
aR=base.B2i32(g<n)
C=base.B2i32(n<g)-aR
if g<n{goto X
}
D=n
Y:if D<=0{h=C
goto e
}
if A&2!=0{goto Z
}
ai=aQ
aa:aj=B<<1+ai
if aj==ah{h=C
goto e
}
E=aj
ak=D+1
F=ah
ab:al=int32(*_u16(a,uint32(E)))
am=int32(*_u16(a,uint32(F)))
if al==am{goto ac
}
h=int32(uint32(al-am)>>15)|1
e: *_i32(a,uint32(b)+4)=25891532
if base.I32_extend8_s(h)!=0{goto ad
}
aq=23
ae:ar=aq
goto K
N:l=aO
goto O
P:o=aP
goto Q
R:B=z
goto S
T:af=l
goto U
V:g=af
goto W
X:D=g
goto Y
Z:ai=l2+6
goto aa
ac:an=2
ao=1
ap=ak-ao
if ao<ap{E=E+an
ak=ap
F=F+an
goto ab
}
h=C
goto e
ad:aq=3
goto ae
L:aY=Fn35514(m,H,l2)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
goto M
n:a2= *_i32(a,uint32(l0)+120)
if 30<a2{goto b
}
au=Fn34278(m,64)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if au==0{goto b
}
a4=Fn35514(m,au,l4)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
Fn35879(m,as,a4,b+12)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+12)
if 0<a7{goto b
}
av= *_i32(a,uint32(l0)+120)
if av<=0{goto b
}
aw=av-1
goto o
p:bd=Fn35514(m,J,l3)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto q
r:bl=Fn35514(m,K,l1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto s
k:L=Fn34278(m,64)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
if L!=0{goto af
}
g:Fn35256(m,az,L,aA,p+12)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
goto c
af:bv=Fn35514(m,L,l3)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
goto g
goto g
}
func Fn34126(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var u,ak,al,am,c,H,an,I,J,ao,ap,aq,ar,as,d,K int32
var at,au,av,b,aw,ax,L,ay,az,aA,aB,aC,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,N,aS,g,aT,O int32
var v,p,aU,w,x,aV,y,P,h,Q,R,S,j,e,aW,T int32
var aX,aY,aZ,q,a0,z,a1,A,B,a2,C,U,i,V,W,X int32
var k,f,a3,Y,a4,a5,a6,r,a7,s,a8,a9,ba,bb,Z,bc int32
var bd,be,bf,aa,bg,l,bh,ab,ac,ad,bi,bj,ae,af,bk,ag int32
var bl,bm,bn,ah,n,D,bo,bp,ai,aj,bq,br,E,bs,F,bt int32
var bu,bv,t,G,bw,bx,by,o,bz,bA,bB int32
_,_,_=az,aO,bu
u=0
ak=m.G0
al=m.G4
if ak-al<65536{goto l
}
am=m.G0
c=am-80
m.G0=c
H=0
*_i32(a,uint32(c)+76)=H
Fn35368(m,H)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
I= *_i32(a,uint32(l0)+80)
J= *_i32(a,uint32(l0)+76)
*_i64(a,uint32(l0)+76)=0
ao= *(*int32)(unsafe.Add(a,_consts[175]))
Fn37808(m,ao)
a=m.M
if J==0{goto m
}
d=J
n:if I==0{goto o
}
b=I
p:if d==0{t=b
G=d
goto g
}
aw= *_i32(a,uint32(c)+76)
if 0<aw{t=b
G=d
goto g
}
*_i32(a,uint32(b)+4)=0
ax=2
*_u16(a,uint32(c)+16)=uint16(ax)
*_i32(a,uint32(c)+12)=26254004
L=Fn15043(m,l1,26254136,26254172,0)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if L!=0{goto q
}
aB= *_i32(a,uint32(l1))
aC= *_i32(a,uint32(aB)+32)
aD=m.T0[aC].(func(*base.Module,int32)int32)(m,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l1))
aG= *_i32(a,uint32(aF)+12)
m.T0[aG].(func(*base.Module,int32,int32,int32,int32))(m,l1,0,aD,c+12)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
r:aI= *_i32(a,uint32(d))
aJ= *_i32(a,uint32(aI)+28)
m.T0[aJ].(func(*base.Module,int32,int32))(m,d,c+12)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
aL= *_i32(a,uint32(l2)+8)
aM= *_i32(a,uint32(d))
aN= *_i32(a,uint32(aM)+64)
aO=m.T0[aN].(func(*base.Module,int32,int32)int32)(m,d,aL)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ= *_i32(a,uint32(d))
aR= *_i32(a,uint32(aQ)+52)
N=m.T0[aR].(func(*base.Module,int32)int32)(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
if N== -1{goto h
}
g=N
s:aT= *_i32(a,uint32(l2)+12)
if aT<=g{goto h
}
if g==0{goto d
}
O=1
v=c+12
p=g-O
aU= *_i32(a,uint32(v)+8)
w=int32(*_i16(a,uint32(v)+4))
if w<0{goto t
}
x=w>>5
u:if uint32(x)<=uint32(p){j=65535
goto b
}
aV= *_i32(a,uint32(v)+16)
if w&2!=0{goto v
}
y=aV
w:P=y+p<<1
h=int32(*_u16(a,uint32(P)))
if h&63488!=55296{j=h
goto b
}
if h&1024==0{goto x
}
if p<=0{j=h
goto b
}
S=int32(*_u16(a,uint32(P-2)))
if S&64512!=55296{j=h
goto b
}
j=h+S<<10-56613888
b:e=j
y:if uint32(e)<=55295{goto z
}
if uint32(e)<=65535{goto A
}
if 1114111<uint32(e){q=4756
goto e
}
aY=int32(*_u16(a,uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[176])))
aZ=int32(*_u16(a,uint32(int32(uint32(e)>>4)&126+aY<<1)+uint32(_consts[177])))
q=e&31+aZ<<2
e:a0=int32(*_u16(a,uint32(q<<1)+uint32(_consts[177])))
if O<<(uint(a0&31)%32)&510==0{goto d
}
z=c+12
a1= *_i32(a,uint32(z)+8)
A=int32(*_i16(a,uint32(z)+4))
if A<0{goto B
}
B=A>>5
C:if uint32(B)<=uint32(g){k=65535
goto c
}
a2= *_i32(a,uint32(z)+16)
if A&2!=0{goto D
}
C=a2
E:U=C+g<<1
i=int32(*_u16(a,uint32(U)))
if i&63488!=55296{k=i
goto c
}
if i&1024==0{goto F
}
if g<=0{k=i
goto c
}
X=int32(*_u16(a,uint32(U-2)))
if X&64512!=55296{k=i
goto c
}
k=i+X<<10-56613888
c:f=k
G:if uint32(f)<=55295{goto H
}
if uint32(f)<=65535{goto I
}
if 1114111<uint32(f){r=4756
goto f
}
a5=int32(*_u16(a,uint32(int32(uint32(f)>>10)&4194302)+uint32(_consts[176])))
a6=int32(*_u16(a,uint32(int32(uint32(f)>>4)&126+a5<<1)+uint32(_consts[177])))
r=f&31+a6<<2
f:a7=int32(*_u16(a,uint32(r<<1)+uint32(_consts[177])))
if int32(1)<<(uint(a7&31)%32)&510==0{goto d
}
s= *_i32(a,uint32(b)+4)
if-1<=s{goto J
}
K:a9=Fn35902(m,b,s+1,c+76)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
if a9==0{goto d
}
bb= *_i32(a,uint32(b)+4)
Z=bb
L:bc= *_i32(a,uint32(b)+16)
*_i32(a,uint32(bc+Z<<2))=g
bd= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=bd+1
d:be= *_i32(a,uint32(d))
bf= *_i32(a,uint32(be)+52)
aa=m.T0[bf].(func(*base.Module,int32)int32)(m,d)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
if aa!= -1{g=aa
goto s
}
h:l= *_i32(a,uint32(b)+4)
if l==0{n=u
D=u
goto i
}
bh= *_i32(a,uint32(l0)+92)
ab=int32(*_i16(a,uint32(l0)+88))
if ab<0{goto M
}
ac=ab>>5
N:ad=ac*l
if l<=0{n=ad
D=u
goto i
}
bi= *_i32(a,uint32(b)+16)
bj= *_i32(a,uint32(bi+l<<2-4))
ae=l
O:af=ae-1
*_i32(a,uint32(b)+4)=af
bk= *_i32(a,uint32(b)+16)
ag= *_i32(a,uint32(bk+af<<2))
bl= *_i32(a,uint32(l1))
bm= *_i32(a,uint32(bl)+16)
m.T0[bm].(func(*base.Module,int32,int32,int32,int32))(m,l1,ag,ag,l0+84)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
ah= *_i32(a,uint32(b)+4)
if 0<ah{ae=ah
goto O
}
n=ad
D=bj
i:bo= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=bo+n
bp= *_i32(a,uint32(l2)+12)
ai=bp+n
*_i32(a,uint32(l2)+12)=ai
if l3!=0{goto P
}
aj=ai
Q: *_i32(a,uint32(l2)+8)=aj
Fn35368(m,0)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
br= *_i32(a,uint32(l0)+76)
if br==0{goto R
}
E=d
S:bs= *_i32(a,uint32(l0)+80)
if bs==0{goto T
}
F=b
U:bt= *(*int32)(unsafe.Add(a,_consts[175]))
Fn37808(m,bt)
a=m.M
bu=Fn35521(m,c+12)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if F==0{o=E
goto j
}
t=F
G=E
g:bw= *_i32(a,uint32(t))
bx= *_i32(a,uint32(bw)+4)
m.T0[bx].(func(*base.Module,int32))(m,t)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
o=G
j:if o!=0{goto V
}
k:m.G0=c+80
return
l:base.Wasm_trap_unreachable()
for{}
a:return
m:ap=Fn34416(m)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
ar=Fn34207(m,ap,c+76)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=ar
goto n
o:K=Fn34278(m,20)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if K==0{o=d
goto j
}
au=Fn35894(m,K,c+76)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b=au
goto p
q:az=Fn35527(m,c+12,L)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto r
t:x=aU
goto u
v:y=c+18
goto w
x:Q=p+1
if Q==x{j=h
goto b
}
R=int32(*_u16(a,uint32(y+Q<<1)))
if R&64512!=56320{j=h
goto b
}
e=h<<10+R-56613888
goto y
z:aW=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[177])))
q=e&31+aW<<2
goto e
A:if uint32(e)<56320{goto W
}
T=0
X:aX=int32(*_u16(a,uint32(int32(uint32(e)>>4)&268435454+T)+uint32(_consts[177])))
q=e&31+aX<<2
goto e
W:T=640
goto X
B:B=a1
goto C
D:C=c+18
goto E
F:V=g+1
if V==B{k=i
goto c
}
W=int32(*_u16(a,uint32(C+V<<1)))
if W&64512!=56320{k=i
goto c
}
f=i<<10+W-56613888
goto G
H:a3=int32(*_u16(a,uint32(int32(uint32(f)>>4)&268435454)+uint32(_consts[177])))
r=f&31+a3<<2
goto f
I:if uint32(f)<56320{goto Y
}
Y=0
Z:a4=int32(*_u16(a,uint32(int32(uint32(f)>>4)&268435454+Y)+uint32(_consts[177])))
r=f&31+a4<<2
goto f
Y:Y=640
goto Z
J:a8= *_i32(a,uint32(b)+8)
if s<a8{Z=s
goto L
}
goto K
M:ac=bh
goto N
P:aj=n+D
goto Q
R: *_i32(a,uint32(l0)+76)=d
E=0
goto S
T: *_i32(a,uint32(l0)+80)=b
F=0
goto U
V:bz= *_i32(a,uint32(o))
bA= *_i32(a,uint32(bz)+4)
m.T0[bA].(func(*base.Module,int32))(m,o)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
goto k
goto k
}
func Fn34144(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var Y,Z,aa,h,i,j,x,b,ab,ac,y,d,e,z,A,B int32
var ad,ae,af,ag,ah,f,ai,aj,C,ak,D,k,l,E,al,am int32
var an,ao,n,F,ap,g,G,aq,H,I,ar,as,J,at,au,av int32
var o,K,aw,L,N,ax,ay,p,q,c,az,aA,aB,O,aC,P int32
var aD,Q,R,aE,aF,aG,aH,aI,S,aJ,aK,aL,aM,aN,r,aO int32
var T,U,aP,aQ,V,s,aR,aS,aT,aU,W,t,u,v,X,w int32
var aV,aW,aX,aY int32
_,_,_,_,_,_=aj,ar,ax,aE,aP,aX
Y=m.G0
Z=m.G4
if Y-Z<65536{goto g
}
aa=m.G0
h=aa+ -64
m.G0=h
i= *_i32(a,uint32(l2)+12)
j= *_i32(a,uint32(l2)+8)
x=l0+76
b=Fn35514(m,h,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if j<i{goto h
}
X=j
w=i
i: *_i32(a,uint32(l2)+8)=X
aV= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=w
aW= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=aW+(w-aV)
aX=Fn35521(m,b)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
m.G0=h- -64
return
g:base.Wasm_trap_unreachable()
for{}
a:return
h:ac= *_i32(a,uint32(l0)+84)
y=int32(*_i16(a,uint32(l0)+80))
if y<0{goto j
}
d=y>>5
k:e=j
z=0
A=i
l:B= *_i32(a,uint32(l1))
ad=int32(*_u8(a,uint32(l0)+212))
if ad==0{goto m
}
ah= *_i32(a,uint32(B)+40)
f=m.T0[ah].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj=base.B2i32(uint32(f)<65536)
if uint32(f)<65536{p=1
q=f
goto c
}
C=1
ak=int32(*_u8(a,uint32(l0)+212))
if ak!=0{goto n
}
D=C
o:if uint32(f)<65536{goto p
}
k=D
q:l= *_i32(a,uint32(l0)+216)
if l==0{p=k
q=f
goto c
}
E=int32(*_u16(a,uint32(b)+4))
if E&1!=0{goto r
}
ao= *_i32(a,uint32(b)+8)
n=base.I32_extend16_s(E)
if n<0{goto s
}
F=n>>5
t:if F==0{g=l
goto d
}
ap=n&30
*_u16(a,uint32(b)+4)=uint16(ap)
g=l
d:G=0
aq= *_i32(a,uint32(g)+84)
H=int32(*_i16(a,uint32(g)+80))
if H<G{goto u
}
I=H>>5
v:ar=Fn35560(m,b,g+76,G,I)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
J= *_i32(a,uint32(l0)+216)
at= *_i32(a,uint32(J)+204)
au= *_i32(a,uint32(J)+208)
Fn35833(m,b,f,at,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
o= *_i32(a,uint32(l0)+216)
K=0
aw= *_i32(a,uint32(o)+148)
L=int32(*_i16(a,uint32(o)+144))
if L<K{goto w
}
N=L>>5
x:ax=Fn35560(m,b,o+140,K,N)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
V=1
s=k
y:aR= *_i32(a,uint32(l1))
aS= *_i32(a,uint32(aR)+16)
m.T0[aS].(func(*base.Module,int32,int32,int32,int32))(m,l1,e,e+s,b)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU= *_i32(a,uint32(b)+8)
W=int32(*_i16(a,uint32(b)+4))
if W<0{goto z
}
t=W>>5
A:u=t+e
v=A-s+t
if u<v{e=u
z=V
A=v
goto l
}
X=u
w=v
goto i
j:d=ac
goto k
c:c=int32(*_i16(a,uint32(b)+4))
if z&255!=0{goto B
}
if d!=0{goto e
}
if c&1==0{goto e
}
aG=int32(*_u8(a,uint32(b)+4))
if aG&1!=0{goto C
}
b:aL= *_i32(a,uint32(l0)+204)
aM= *_i32(a,uint32(l0)+208)
Fn35833(m,b,q,aL,aM)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
r=0
aO= *_i32(a,uint32(l0)+148)
T=int32(*_i16(a,uint32(l0)+144))
if T<r{goto D
}
U=T>>5
E:aP=Fn35560(m,b,l0+140,r,U)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
V=r
s=p
goto y
m:ae= *_i32(a,uint32(B)+36)
af=m.T0[ae].(func(*base.Module,int32,int32)int32)(m,l1,e)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=1
q=af
goto c
n:D=2
goto o
p:k=C
goto q
r:al=int32(*_u8(a,uint32(b)+4))
if al&1!=0{goto F
}
G:an= *_i32(a,uint32(l0)+216)
g=an
goto d
F:am=2
*_u16(a,uint32(b)+4)=uint16(am)
goto G
s:F=ao
goto t
u:I=aq
goto v
w:N=aw
goto x
B:if c&1!=0{goto H
}
aB= *_i32(a,uint32(b)+8)
if c<0{goto I
}
O=c>>5
J:if O==0{goto f
}
aC=c&30
*_u16(a,uint32(b)+4)=uint16(aC)
f:P=0
aD= *_i32(a,uint32(l0)+84)
Q=int32(*_i16(a,uint32(l0)+80))
if Q<P{goto K
}
R=Q>>5
L:aE=Fn35560(m,b,x,P,R)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
goto b
H:az=int32(*_u8(a,uint32(b)+4))
if az&1!=0{goto M
}
N:goto f
M:aA=2
*_u16(a,uint32(b)+4)=uint16(aA)
goto N
I:O=aB
goto J
K:R=aD
goto L
e:aI= *_i32(a,uint32(b)+8)
if c<0{goto O
}
S=c>>5
P:if uint32(S)<=uint32(d){goto b
}
if base.B2i32(1023<d)==0{goto Q
}
*_i32(a,uint32(b)+8)=d
aK=c|65504
*_u16(a,uint32(b)+4)=uint16(aK)
goto b
C:aH=2
*_u16(a,uint32(b)+4)=uint16(aH)
goto b
O:S=aI
goto P
Q:aJ=c&31|d<<5
*_u16(a,uint32(b)+4)=uint16(aJ)
goto b
D:U=aO
goto E
z:t=aU
goto A
}
func Fn34202(m*base.Module){a:=m.M
var W,b,X,u,p,Y,Z,v,w,x,aa,j,ab,ac,ad,ae int32
var af,ag,ah,y,ai,h,aj,i,ak,al,am,z,an,ao,ap,aq int32
var k,g,A,c,ar,as,B,q,r,C,at,D,E,F,G,H int32
var I,J,d,e,K,au,L,av,N,aw,O,ax,l,ay,az,aA int32
var aB,P,aC,f,aD,aE,aF,s,Q,R,aG,S,aH,T,aI,aJ int32
var aK,aL,aM,aN,aO,aP,U,aQ,aR,aS,aT,n,o,aU,aV,aW int32
var aX,aY,aZ,a0,t,a1,a2,a3,V,a4 int32
var a5 int64
_=an
W=m.G0
b=W-144
m.G0=b
Fn33793(m,19,22222)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
u=0
*_i32(a,uint32(b)+132)=u
p=Fn35240(m,20637,20638,u,b+132)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[178]))=p
Z= *_i32(a,uint32(b)+132)
v=0
if p!=0{goto h
}
w=v
i:if w==0{goto j
}
*_i32(a,uint32(p)+16)=20621
x=Fn34278(m,24)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x!=0{goto k
}
l: *(*int32)(unsafe.Add(a,_consts[179]))=0
ag= *(*int32)(unsafe.Add(a,_consts[178]))
Fn35245(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[178]))=0
d:m.G0=b+144
return
a:return
h:w=base.B2i32(Z<=v)
goto i
j: *(*int32)(unsafe.Add(a,_consts[178]))=0
goto d
m: *_i32(a,uint32(j)+16)=21775
y=Fn35679(m,0,25894712,b+132)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
h=Fn35666(m,y,25894834,0,b+132)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
i=b+20
base.MemoryFill(m,i,int32(0),int32(112))
ak= *_i32(a,uint32(b)+132)
if 0<ak{goto b
}
n:if h==0{goto o
}
al= *_i32(a,uint32(h)+104)
am= *_i32(a,uint32(h)+108)
z=base.B2i32(al<am-1)
p:if z==0{goto b
}
an=Fn35654(m,h,i,b+132)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap= *_i32(a,uint32(b)+132)
if 0<ap{goto b
}
if i==0{goto q
}
aq= *_i32(a,uint32(i))
k=aq
r:g=Fn37997(m,k)
a=m.M
A=g<<1
c=Fn34278(m,A+2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if c==0{goto s
}
if g<=0{goto e
}
B=g&7
if B==0{goto t
}
q=k
r=c
C=B
u:at=int32(*_u8(a,uint32(q)))
*_u16(a,uint32(r))=uint16(at)
D=r+2
E=1
F=q+E
G=C-E
if G!=0{q=F
r=D
C=G
goto u
}
H=F
I=D
J=g& -8
v:if uint32(g)<8{goto e
}
d=H
e=I
K=J+8
w:au=int32(*_u8(a,uint32(d)))
*_u16(a,uint32(e))=uint16(au)
L=2
av=int32(*_u8(a,uint32(d+1)))
*_u16(a,uint32(e+L))=uint16(av)
N=4
aw=int32(*_u8(a,uint32(d+L)))
*_u16(a,uint32(e+N))=uint16(aw)
O=6
ax=int32(*_u8(a,uint32(d+3)))
*_u16(a,uint32(e+O))=uint16(ax)
l=8
ay=int32(*_u8(a,uint32(d+N)))
*_u16(a,uint32(e+l))=uint16(ay)
az=int32(*_u8(a,uint32(d+5)))
*_u16(a,uint32(e+10))=uint16(az)
aA=int32(*_u8(a,uint32(d+O)))
*_u16(a,uint32(e+12))=uint16(aA)
aB=int32(*_u8(a,uint32(d+7)))
*_u16(a,uint32(e+14))=uint16(aB)
P=K-l
if l<P{d=d+l
e=e+16
K=P
goto w
}
e:aC=0
*_u16(a,uint32(c+A))=uint16(aC)
f=Fn34278(m,64)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if f!=0{goto x
}
U=1
aQ= *_i32(a,uint32(b)+132)
if 0<aQ{n=U
o=c
goto c
}
*_i32(a,uint32(b)+132)=7
n=U
o=c
c:Fn34280(m,o)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if n!=0{goto b
}
aV= *_i32(a,uint32(b)+132)
if aV<=0{goto n
}
b:Fn35641(m,h)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
Fn35641(m,y)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY= *_i32(a,uint32(b)+132)
if 0<aY{goto y
}
z:Fn35641(m,i)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
goto d
k:j=Fn35873(m,x,0,21778,b+132)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[179]))=j
ac= *_i32(a,uint32(b)+132)
if ac<=0{goto m
}
ad= *_i32(a,uint32(j))
ae= *_i32(a,uint32(ad)+4)
m.T0[ae].(func(*base.Module,int32))(m,j)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto l
o:z=0
goto p
q:k=0
goto r
s: *_i32(a,uint32(b)+132)=7
Fn34280(m,0)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
t:H=k
I=c
J=g
goto v
f:aR= *_i32(a,uint32(f))
aS= *_i32(a,uint32(aR)+4)
m.T0[aS].(func(*base.Module,int32))(m,f)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
n=aI
o=c
goto c
x:aE=2
*_u16(a,uint32(f)+4)=uint16(aE)
*_i32(a,uint32(f))=26254004
aF=int32(*_u16(a,uint32(c)))
if aF==0{goto A
}
s=c+2
Q=0
B:R=Q+1
aG=int32(*_u16(a,uint32(s)))
if aG!=0{s=s+2
Q=R
goto B
}
S=R
C: *_i32(a,uint32(b)+140)=S
*_i32(a,uint32(b)+136)=c
a5= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+8)=a5
Fn35561(m,f,b+8)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
T= *_i32(a,uint32(b)+132)
aI=base.B2i32(0<T)
if 0<T{goto f
}
aJ= *(*int32)(unsafe.Add(a,_consts[178]))
aK=Fn35250(m,aJ,f)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto f
}
aM= *(*int32)(unsafe.Add(a,_consts[178]))
Fn35252(m,aM,f,c,b+132)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO= *(*int32)(unsafe.Add(a,_consts[179]))
Fn35879(m,aO,c,b+132)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
n=0
o=0
goto c
A:S=0
goto C
y:aZ= *(*int32)(unsafe.Add(a,_consts[178]))
Fn35245(m,aZ)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
t= *(*int32)(unsafe.Add(a,_consts[179]))
if t!=0{goto D
}
g:V=0
*(*int32)(unsafe.Add(a,_consts[179]))=V
*(*int32)(unsafe.Add(a,_consts[178]))=V
goto z
D:a1= *_i32(a,uint32(t))
a2= *_i32(a,uint32(a1)+4)
m.T0[a2].(func(*base.Module,int32))(m,t)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto g
goto g
}
func Fn35105(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,G,v,b,l,aX,w,x,am,H,i,I,J,K,L,aY int32
var N,O,y,P,Q,R,S,T,aZ,U,V,W,z,X,Y,Z int32
var aa,ab,n,A,e,an,ao,ac,ap,ad,a0,ae,aq,ar,as,at int32
var au,av,c,aw,d,a1,ax,a2,ay,a3,az,a4,aA,a5,aB,a6 int32
var aC,a7,aD,a8,B,aE,aF,af,a9,ba,aG,aH,aI,g,ag,o int32
var p,f,j,k,C,q,aJ,h,aK,aL,aM,aN,bb,ah,aO,bc int32
var bd,r,D,ai,aP,be,s,E,aj,aQ,bf,t,F,ak,aR,bg int32
var aS,aT,aU,aV,bh,bi,bj,aW,u,bk int32
al=0
G= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+12)
if uint32(G)<uint32(v){goto j
}
k:return
j:b= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+4)
aX= *_i32(a,uint32(l)+52)
if aX==1{goto l
}
af=l
m:a9= *_i32(a,uint32(l0)+24)
ba= *_i32(a,uint32(l0)+16)
aG= *_i32(a,uint32(af)+56)
if aG!=0{goto n
}
aH=al
aI=0
o:g=ba
ag=aI
o=a9
p=aG
f=aH
j=G
k=al
d:if ag==0{goto p
}
if uint32(v)<=uint32(f){goto q
}
aJ=int32(*_u16(a,uint32(f)))
if aJ&64512!=56320{aU=p
aV=f
goto e
}
h=p<<10+aJ-56613888
aK=f
aL=f+2
r:aM=int32(uint32(h)>>8)
aN=int32(uint32(h)>>16)&31
if uint32(g)<uint32(b){goto s
}
ah= *_i32(a,uint32(l0)+4)
aO=int32(*_i8(a,uint32(ah)+63))
bc=aO+1
*_u8(a,uint32(ah)+63)=uint8(bc)
bd=0
*_u8(a,uint32(ah+aO+76))=uint8(bd)
*_i32(a,uint32(l1))=15
r=g
D=o
t:if uint32(b)<=uint32(r){goto u
}
*_u8(a,uint32(r))=uint8(aN)
*_i32(a,uint32(D))=k
s=r+1
E=D+4
v:if uint32(b)<=uint32(s){goto w
}
*_u8(a,uint32(s))=uint8(aM)
*_i32(a,uint32(E))=k
t=s+1
F=E+4
x:if uint32(b)<=uint32(t){goto y
}
*_u8(a,uint32(t))=uint8(h)
*_i32(a,uint32(F))=k
aS=t+1
aT=F+4
z:g=aS
ag=0
o=aT
p=h
f=aK
j=aL
k=k+base.B2i32(h&2031616!=0)+1
goto d
l:w=26237432
x=4
am=l0+16
H=l0+24
i= *_i32(a,uint32(am))
if H==0{goto f
}
I= *_i32(a,uint32(H))
if I==0{goto f
}
if uint32(i)<uint32(b){goto A
}
Y=w
Z=i
aa=x
ab=I
g: *_i32(a,uint32(H))=ab
n=Y
A=Z
e=aa
b: *_i32(a,uint32(am))=A
if 0<e{goto B
}
C:aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aF)+52)=0
af=aF
goto m
A:Q=w
R=x
S=i
T=I
D:aZ=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(S))=uint8(aZ)
*_i32(a,uint32(T))= -1
U=1
V=R-U
W=T+4
z=S+U
X=Q+U
if uint32(R)<2{Y=X
Z=z
aa=V
ab=W
goto g
}
if uint32(z)<uint32(b){Q=X
R=V
S=z
T=W
goto D
}
Y=X
Z=z
aa=V
ab=W
goto g
f:if uint32(b)<=uint32(i){goto E
}
J=w
K=x
L=i
F:aY=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(L))=uint8(aY)
N=1
O=K-N
y=L+N
P=J+N
if uint32(K)<2{n=P
A=y
e=O
goto b
}
if uint32(y)<uint32(b){J=P
K=O
L=y
goto F
}
n=P
A=y
e=O
goto b
E:n=w
A=i
e=x
goto b
B:if l==0{goto h
}
*_u8(a,uint32(l)+63)=uint8(e)
an=l+76
ao=e&7
if ao==0{goto G
}
ac=n
ap=ao
ad=an
H:a0=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(ad))=uint8(a0)
ae=1
aq=ad+ae
ar=ac+ae
as=ap-ae
if as!=0{ac=ar
ap=as
ad=aq
goto H
}
at=ar
au=aq
av=e& -8
I:if uint32(e)<8{goto h
}
c=at
aw=av+8
d=au
J:a1=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(a1)
ax=1
a2=int32(*_u8(a,uint32(c+ax)))
*_u8(a,uint32(d+ax))=uint8(a2)
ay=2
a3=int32(*_u8(a,uint32(c+ay)))
*_u8(a,uint32(d+ay))=uint8(a3)
az=3
a4=int32(*_u8(a,uint32(c+az)))
*_u8(a,uint32(d+az))=uint8(a4)
aA=4
a5=int32(*_u8(a,uint32(c+aA)))
*_u8(a,uint32(d+aA))=uint8(a5)
aB=5
a6=int32(*_u8(a,uint32(c+aB)))
*_u8(a,uint32(d+aB))=uint8(a6)
aC=6
a7=int32(*_u8(a,uint32(c+aC)))
*_u8(a,uint32(d+aC))=uint8(a7)
aD=7
a8=int32(*_u8(a,uint32(c+aD)))
*_u8(a,uint32(d+aD))=uint8(a8)
B=8
aE=aw-B
if B<aE{c=c+B
aw=aE
d=d+B
goto J
}
h: *_i32(a,uint32(l1))=15
goto C
G:at=n
au=an
av=e
goto I
n: *_i32(a,uint32(af)+56)=0
aH=G
aI=1
goto o
a:if uint32(v)<=uint32(u){goto c
}
if uint32(g)<uint32(b){goto c
}
bk= *_i32(a,uint32(l1))
if 0<bk{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+24)=o
*_i32(a,uint32(l0)+8)=u
*_i32(a,uint32(l0)+16)=g
goto k
K: *_i32(a,uint32(l1))=12
u=aW
goto a
i:goto K
q:bi= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bi)+56)=p
bj=int32(*_u8(a,uint32(l0)+2))
if bj!=0{aW=f
goto i
}
u=f
goto a
e:bh= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bh)+56)=aU
aW=aV
goto i
p:if uint32(v)<=uint32(j){goto L
}
if uint32(b)<=uint32(g){goto M
}
C=j+2
q=int32(*_u16(a,uint32(j)))
if q&63488!=55296{h=q
aK=C
aL=C
goto r
}
if q&56320!=55296{aU=q
aV=C
goto e
}
ag=1
p=q
f=C
goto d
L:u=j
goto a
M:u=j
goto a
s:bb=0
*_u8(a,uint32(g))=uint8(bb)
*_i32(a,uint32(o))=k
r=g+1
D=o+4
goto t
u:ai= *_i32(a,uint32(l0)+4)
aP=int32(*_i8(a,uint32(ai)+63))
be=aP+1
*_u8(a,uint32(ai)+63)=uint8(be)
*_u8(a,uint32(ai+aP+76))=uint8(aN)
*_i32(a,uint32(l1))=15
s=r
E=D
goto v
w:aj= *_i32(a,uint32(l0)+4)
aQ=int32(*_i8(a,uint32(aj)+63))
bf=aQ+1
*_u8(a,uint32(aj)+63)=uint8(bf)
*_u8(a,uint32(aj+aQ+76))=uint8(aM)
*_i32(a,uint32(l1))=15
t=s
F=E
goto x
y:ak= *_i32(a,uint32(l0)+4)
aR=int32(*_i8(a,uint32(ak)+63))
bg=aR+1
*_u8(a,uint32(ak)+63)=uint8(bg)
*_u8(a,uint32(ak+aR+76))=uint8(h)
*_i32(a,uint32(l1))=15
aS=t
aT=F
goto z
}
func Fn35110(m*base.Module,l0 int32,l1 int32){a:=m.M
var al,G,v,b,l,aX,w,x,am,H,i,I,J,K,L,aY int32
var N,O,y,P,Q,R,S,T,aZ,U,V,W,z,X,Y,Z int32
var aa,ab,n,A,e,an,ao,ac,ap,ad,a0,ae,aq,ar,as,at int32
var au,av,c,aw,d,a1,ax,a2,ay,a3,az,a4,aA,a5,aB,a6 int32
var aC,a7,aD,a8,B,aE,aF,af,a9,ba,aG,aH,aI,ag,g,o int32
var p,f,j,k,C,q,aJ,h,aK,aL,aM,aN,ah,aO,bb,r int32
var D,ai,aP,bc,s,E,aj,aQ,bd,t,F,ak,aR,be,bf,bg int32
var aS,aT,aU,aV,bh,bi,bj,aW,u,bk int32
al=0
G= *_i32(a,uint32(l0)+8)
v= *_i32(a,uint32(l0)+12)
if uint32(G)<uint32(v){goto j
}
k:return
j:b= *_i32(a,uint32(l0)+20)
l= *_i32(a,uint32(l0)+4)
aX= *_i32(a,uint32(l)+52)
if aX==1{goto l
}
af=l
m:a9= *_i32(a,uint32(l0)+24)
ba= *_i32(a,uint32(l0)+16)
aG= *_i32(a,uint32(af)+56)
if aG!=0{goto n
}
aH=al
aI=0
o:ag=aI
g=ba
o=a9
p=aG
f=aH
j=G
k=al
d:if ag==0{goto p
}
if uint32(v)<=uint32(f){goto q
}
aJ=int32(*_u16(a,uint32(f)))
if aJ&64512!=56320{aU=p
aV=f
goto e
}
h=p<<10+aJ-56613888
aK=f
aL=f+2
r:aM=int32(uint32(h)>>8)
aN=int32(uint32(h)>>16)&31
if uint32(g)<uint32(b){goto s
}
ah= *_i32(a,uint32(l0)+4)
aO=int32(*_i8(a,uint32(ah)+63))
bb=aO+1
*_u8(a,uint32(ah)+63)=uint8(bb)
*_u8(a,uint32(ah+aO+76))=uint8(h)
*_i32(a,uint32(l1))=15
r=g
D=o
t:if uint32(b)<=uint32(r){goto u
}
*_u8(a,uint32(r))=uint8(aM)
*_i32(a,uint32(D))=k
s=r+1
E=D+4
v:if uint32(b)<=uint32(s){goto w
}
*_u8(a,uint32(s))=uint8(aN)
*_i32(a,uint32(E))=k
t=s+1
F=E+4
x:if uint32(b)<=uint32(t){goto y
}
bg=0
*_u8(a,uint32(t))=uint8(bg)
*_i32(a,uint32(F))=k
aS=t+1
aT=F+4
z:ag=0
g=aS
o=aT
p=h
f=aK
j=aL
k=k+base.B2i32(h&2031616!=0)+1
goto d
l:w=26237440
x=4
am=l0+16
H=l0+24
i= *_i32(a,uint32(am))
if H==0{goto f
}
I= *_i32(a,uint32(H))
if I==0{goto f
}
if uint32(i)<uint32(b){goto A
}
Y=w
Z=i
aa=x
ab=I
g: *_i32(a,uint32(H))=ab
n=Y
A=Z
e=aa
b: *_i32(a,uint32(am))=A
if 0<e{goto B
}
C:aF= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(aF)+52)=0
af=aF
goto m
A:Q=w
R=x
S=i
T=I
D:aZ=int32(*_u8(a,uint32(Q)))
*_u8(a,uint32(S))=uint8(aZ)
*_i32(a,uint32(T))= -1
U=1
V=R-U
W=T+4
z=S+U
X=Q+U
if uint32(R)<2{Y=X
Z=z
aa=V
ab=W
goto g
}
if uint32(z)<uint32(b){Q=X
R=V
S=z
T=W
goto D
}
Y=X
Z=z
aa=V
ab=W
goto g
f:if uint32(b)<=uint32(i){goto E
}
J=w
K=x
L=i
F:aY=int32(*_u8(a,uint32(J)))
*_u8(a,uint32(L))=uint8(aY)
N=1
O=K-N
y=L+N
P=J+N
if uint32(K)<2{n=P
A=y
e=O
goto b
}
if uint32(y)<uint32(b){J=P
K=O
L=y
goto F
}
n=P
A=y
e=O
goto b
E:n=w
A=i
e=x
goto b
B:if l==0{goto h
}
*_u8(a,uint32(l)+63)=uint8(e)
an=l+76
ao=e&7
if ao==0{goto G
}
ac=n
ap=ao
ad=an
H:a0=int32(*_u8(a,uint32(ac)))
*_u8(a,uint32(ad))=uint8(a0)
ae=1
aq=ad+ae
ar=ac+ae
as=ap-ae
if as!=0{ac=ar
ap=as
ad=aq
goto H
}
at=ar
au=aq
av=e& -8
I:if uint32(e)<8{goto h
}
c=at
aw=av+8
d=au
J:a1=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(d))=uint8(a1)
ax=1
a2=int32(*_u8(a,uint32(c+ax)))
*_u8(a,uint32(d+ax))=uint8(a2)
ay=2
a3=int32(*_u8(a,uint32(c+ay)))
*_u8(a,uint32(d+ay))=uint8(a3)
az=3
a4=int32(*_u8(a,uint32(c+az)))
*_u8(a,uint32(d+az))=uint8(a4)
aA=4
a5=int32(*_u8(a,uint32(c+aA)))
*_u8(a,uint32(d+aA))=uint8(a5)
aB=5
a6=int32(*_u8(a,uint32(c+aB)))
*_u8(a,uint32(d+aB))=uint8(a6)
aC=6
a7=int32(*_u8(a,uint32(c+aC)))
*_u8(a,uint32(d+aC))=uint8(a7)
aD=7
a8=int32(*_u8(a,uint32(c+aD)))
*_u8(a,uint32(d+aD))=uint8(a8)
B=8
aE=aw-B
if B<aE{c=c+B
aw=aE
d=d+B
goto J
}
h: *_i32(a,uint32(l1))=15
goto C
G:at=n
au=an
av=e
goto I
n: *_i32(a,uint32(af)+56)=0
aH=G
aI=1
goto o
a:if uint32(v)<=uint32(u){goto c
}
if uint32(g)<uint32(b){goto c
}
bk= *_i32(a,uint32(l1))
if 0<bk{goto c
}
*_i32(a,uint32(l1))=15
c: *_i32(a,uint32(l0)+24)=o
*_i32(a,uint32(l0)+8)=u
*_i32(a,uint32(l0)+16)=g
goto k
K: *_i32(a,uint32(l1))=12
u=aW
goto a
i:goto K
q:bi= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bi)+56)=p
bj=int32(*_u8(a,uint32(l0)+2))
if bj!=0{aW=f
goto i
}
u=f
goto a
e:bh= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(bh)+56)=aU
aW=aV
goto i
p:if uint32(v)<=uint32(j){goto L
}
if uint32(b)<=uint32(g){goto M
}
C=j+2
q=int32(*_u16(a,uint32(j)))
if q&63488!=55296{h=q
aK=C
aL=C
goto r
}
if q&56320!=55296{aU=q
aV=C
goto e
}
ag=1
p=q
f=C
goto d
L:u=j
goto a
M:u=j
goto a
s: *_u8(a,uint32(g))=uint8(h)
*_i32(a,uint32(o))=k
r=g+1
D=o+4
goto t
u:ai= *_i32(a,uint32(l0)+4)
aP=int32(*_i8(a,uint32(ai)+63))
bc=aP+1
*_u8(a,uint32(ai)+63)=uint8(bc)
*_u8(a,uint32(ai+aP+76))=uint8(aM)
*_i32(a,uint32(l1))=15
s=r
E=D
goto v
w:aj= *_i32(a,uint32(l0)+4)
aQ=int32(*_i8(a,uint32(aj)+63))
bd=aQ+1
*_u8(a,uint32(aj)+63)=uint8(bd)
*_u8(a,uint32(aj+aQ+76))=uint8(aN)
*_i32(a,uint32(l1))=15
t=s
F=E
goto x
y:ak= *_i32(a,uint32(l0)+4)
aR=int32(*_i8(a,uint32(ak)+63))
be=aR+1
*_u8(a,uint32(ak)+63)=uint8(be)
bf=0
*_u8(a,uint32(ak+aR+76))=uint8(bf)
*_i32(a,uint32(l1))=15
aS=t
aT=F
goto z
}
func Fn35113(m*base.Module,l0 int32,l1 int32){a:=m.M
var aJ,b1,dx,b2,N,gn,aK,O,R,dy,bb,bc,gp,ad,bd,gq int32
var gr,dz,aL,gs,dA,b3,dB,gt,b4,b5,S,aM,be,bf,dC,dD int32
var dE,gu,dF,dG,b6,aN,b,G,n,dH,dI,dJ,b7,b8,b9,dK int32
var dL,ca,cb,cc,dM,dN,cd,ce,cf,bg,bh,bi,dO,dP,dQ,w int32
var T,ae,gv,dR,dS,dT,gw,gx,af,ag,gy,dU,cg,bj,ch,ci int32
var dV,dW,cj,ck,aO,dX,gz,dY,aP,bk,bl,ah,dZ,gA,d0,d1 int32
var gB,d2,d3,cl,aQ,c,j,o,d4,d5,d6,cm,cn,d7,bm,d8 int32
var d9,co,cp,ea,bn,eb,cq,cr,cs,ct,ai,bo,bp,bq,ec,ed int32
var aR,x,U,aS,gC,ee,ef,eg,gD,gE,aj,ak,gF,eh,gG,cu int32
var aT,br,bs,al,gH,ei,gI,ej,ek,gJ,el,em,cv,aU,d,k int32
var p,y,am,en,eo,ep,cw,cx,eq,bt,er,es,cy,cz,et,bu int32
var eu,cA,cB,cC,cD,an,bv,bw,bx,ev,ew,V,z,W,aV,gK int32
var ex,ey,ez,gL,gM,ao,ap,aW,gN,eA,eB,eC,gO,eD,gP,cE int32
var cF,eE,cG,eF,cH,aX,eG,gQ,eH,aY,by,bz,aq,eI,gR,eJ int32
var eK,gS,eL,eM,cI,aZ,e,H,q,eN,eO,eP,cJ,cK,cL,eQ int32
var eR,cM,cN,cO,eS,eT,cP,cQ,cR,bA,bB,bC,eU,eV,eW,A int32
var X,ar,gT,eX,eY,eZ,gU,gV,as,at,gW,e0,gX,cS,a0,bD int32
var bE,au,gY,e1,gZ,e2,e3,g0,e4,e5,cT,a1,f,I,r,B int32
var av,e6,e7,e8,cU,cV,cW,e9,fa,cX,cY,cZ,fb,fc,c0,c1 int32
var c2,bF,bG,bH,fd,fe,ff,C,Y,P,g1,fg,fh,fi,g2,g3 int32
var aw,ax,a2,g4,fj,fk,fl,g5,fm,s,J,Q,fn,bI,g6,fo int32
var g7,fp,a3,bJ,bK,ay,fq,g8,fr,fs,g9,ft,fu,c3,a4,g int32
var K,t,fv,fw,fx,c4,c5,c6,fy,fz,c7,c8,c9,fA,fB,da int32
var db,dc,bL,bM,bN,fC,fD,fE,D,Z,az,ha,fF,fG,fH,hb int32
var hc,aA,aB,hd,fI,fJ,a5,bO,bP,aC,fK,he,fL,fM,hf,fN int32
var fO,dd,a6,h,l,u,fP,fQ,fR,de,df,fS,bQ,fT,fU,dg int32
var dh,fV,bR,fW,di,dj,dk,dl,aD,bS,bT,bU,fX,fY,a7,E int32
var aa,a8,hg,fZ,f0,f1,hh,hi,aE,aF,hj,f2,dm,ab,f3,a9 int32
var bV,bW,f4,f5,f6,hk,f7,f8,dn,ba,i,L,v,f9,ga,gb int32
var do,dp,dq,gc,gd,dr,ds,dt,ge,gf,du,dv,dw,bX,bY,bZ int32
var gg,gh,gi,F,ac,aG,hl,gj,gk,gl,hm,hn,aH,aI,ho,gm int32
var b0 int32
aJ= *_i32(a,uint32(l0)+24)
b1= *_i32(a,uint32(l0)+4)
dx= *_i32(a,uint32(b1)+48)
b2= *_i32(a,uint32(l0)+8)
N= *_i32(a,uint32(l0)+12)
if uint32(N)<=uint32(b2){ch=dx
ci=b2
goto K
}
gn= *_i32(a,uint32(l1))
aK=dx
O=b2
ay:R=0
if R<gn{s=aK
J=O
Q=R
goto a
}
switch aK{case 0:goto az
case 1,2,3,5,6,7:ad=aK
bd=O
goto L
default:cg=aK
bj=O
case 8:goto M
case 9:goto aA
}
aB:if uint32(bj)<uint32(N){aK=cg
O=bj
goto ay
}
ch=cg
ci=bj
K:s=ch
J=ci
Q=0
a:if aJ==0{goto r
}
if Q==0{goto r
}
fn= *_i32(a,uint32(l0)+24)
if uint32(fn)<=uint32(aJ){goto r
}
bI=aJ
aC:g6= *_i32(a,uint32(bI))
*_i32(a,uint32(bI))=g6+Q
fo=bI+4
if uint32(fo)<uint32(fn){bI=fo
goto aC
}
r: *_i32(a,uint32(l0)+8)=J
if J!=N{b0=s
goto s
}
g7=int32(*_u8(a,uint32(l0)+2))
if g7==0{b0=s
goto s
}
switch s{case 0:b0=s
goto s
default:case 8:goto aD
case 9:goto aE
}
dm=s&4+26237444
*_i32(a,uint32(l0)+8)=dm
ab=dm+s&3
*_i32(a,uint32(l0)+12)=ab
f3=0
a9= *_i32(a,uint32(l0)+4)
bV=a9+37
bW= *_i32(a,uint32(l0)+20)
f4= *_i32(a,uint32(l0)+16)
f5=int32(*_i8(a,uint32(a9)+36))
if f5<=f3{goto N
}
if uint32(bW)<=uint32(f4){goto N
}
f6=0
*_u8(a,uint32(a9)+36)=uint8(f6)
hk= *_i32(a,uint32(a9)+44)
*_i32(a,uint32(a9)+44)=f6
f7=hk-1
f8=1
aF:dn=f8
ba=f7
i=dm
L=f5
v=f4
O:if dn==0{goto aG
}
if 3<uint32(L){F=ba
ac=i
aG=L
goto b
}
if uint32(ab)<=uint32(i){bX=ba
bY=i
bZ=L
goto t
}
ga=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(L+bV))=uint8(ga)
gb=1
do=i+gb
dp=ga|ba<<8
dq=L+gb
if dq==4{goto aH
}
if uint32(ab)<=uint32(do){goto aI
}
gc=int32(*_u8(a,uint32(i)+1))
*_u8(a,uint32(dq+bV))=uint8(gc)
gd=2
dr=i+gd
ds=gc|dp<<8
dt=L+gd
if dt==4{goto aJ
}
if uint32(ab)<=uint32(dr){goto aK
}
ge=int32(*_u8(a,uint32(i)+2))
*_u8(a,uint32(dt+bV))=uint8(ge)
gf=3
du=i+gf
dv=ge|ds<<8
dw=L+gf
if dw==4{goto aL
}
if uint32(du)<uint32(ab){goto aM
}
bX=dv
bY=du
bZ=dw
t:gg= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(gg)+44)=bX+1
*_u8(a,uint32(gg)+36)=uint8(bZ)
aH=bY
aI=v
j:if uint32(ab)<=uint32(aH){goto u
}
if uint32(aI)<uint32(bW){goto u
}
ho= *_i32(a,uint32(l1))
if 0<ho{goto u
}
*_i32(a,uint32(l1))=15
u: *_i32(a,uint32(l0)+8)=aH
*_i32(a,uint32(l0)+16)=aI
*_i32(a,uint32(l0)+12)=N
*_i32(a,uint32(l0)+8)=J
aN:b0=8
s: *_i32(a,uint32(b1)+48)=b0
return
P:cH=eF
aX=eE
Q:if cH==0{goto aO
}
*_i32(a,uint32(l0)+8)=aX
if aJ==0{goto aP
}
cS=0
a0= *_i32(a,uint32(l0)+4)
bD=a0+37
bE= *_i32(a,uint32(l0)+20)
au= *_i32(a,uint32(l0)+12)
gY= *_i32(a,uint32(l0)+24)
e1= *_i32(a,uint32(l0)+16)
gZ= *_i32(a,uint32(l0)+8)
e2=int32(*_i8(a,uint32(a0)+36))
if e2<=cS{goto R
}
if uint32(bE)<=uint32(e1){goto R
}
e3=0
*_u8(a,uint32(a0)+36)=uint8(e3)
g0= *_i32(a,uint32(a0)+44)
*_i32(a,uint32(a0)+44)=e3
e4=g0-1
e5=1
aQ:cT=e5
a1=e4
f=gZ
I=e2
r=e1
B=gY
av=cS
S:if cT==0{goto aR
}
if 3<uint32(I){C=a1
Y=f
P=I
goto c
}
if uint32(au)<=uint32(f){bF=a1
bG=f
bH=I
goto v
}
e7=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(I+bD))=uint8(e7)
e8=1
cU=f+e8
cV=e7|a1<<8
cW=I+e8
if cW==4{goto aS
}
if uint32(au)<=uint32(cU){goto aT
}
e9=int32(*_u8(a,uint32(f)+1))
*_u8(a,uint32(cW+bD))=uint8(e9)
fa=2
cX=f+fa
cY=e9|cV<<8
cZ=I+fa
if cZ==4{goto aU
}
if uint32(au)<=uint32(cX){goto aV
}
fb=int32(*_u8(a,uint32(f)+2))
*_u8(a,uint32(cZ+bD))=uint8(fb)
fc=3
c0=f+fc
c1=fb|cY<<8
c2=I+fc
if c2==4{goto aW
}
if uint32(c0)<uint32(au){goto aX
}
bF=c1
bG=c0
bH=c2
v:fd= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(fd)+44)=bF+1
*_u8(a,uint32(fd)+36)=uint8(bH)
aw=bG
ax=r
a2=B
k:if uint32(au)<=uint32(aw){goto w
}
if uint32(ax)<uint32(bE){goto w
}
g4= *_i32(a,uint32(l1))
if 0<g4{goto w
}
*_i32(a,uint32(l1))=15
w: *_i32(a,uint32(l0)+24)=a2
*_i32(a,uint32(l0)+8)=aw
*_i32(a,uint32(l0)+16)=ax
g5= *_i32(a,uint32(l0)+8)
fm=g5
aY:cH=0
aX=fm
goto Q
x:eE=cE
cG=cF
eF=0
goto P
aZ:gP= *_i32(a,uint32(l0)+8)
cE=aL
cF=aL-gP
goto x
T:ck=dV
aO=dW
U:if ck==0{goto a0
}
*_i32(a,uint32(l0)+8)=aO
if aJ==0{goto a1
}
cu=0
aT= *_i32(a,uint32(l0)+4)
br=aT+37
bs= *_i32(a,uint32(l0)+20)
al= *_i32(a,uint32(l0)+12)
gH= *_i32(a,uint32(l0)+24)
ei= *_i32(a,uint32(l0)+16)
gI= *_i32(a,uint32(l0)+8)
ej=int32(*_i8(a,uint32(aT)+36))
if ej<=cu{goto V
}
if uint32(bs)<=uint32(ei){goto V
}
ek=0
*_u8(a,uint32(aT)+36)=uint8(ek)
gJ= *_i32(a,uint32(aT)+44)
*_i32(a,uint32(aT)+44)=ek
el=gJ-1
em=1
a2:cv=em
aU=el
d=gI
k=ej
p=ei
y=gH
am=cu
W:if cv==0{goto a3
}
if 3<uint32(k){goto a4
}
if uint32(al)<=uint32(d){bv=aU
bw=d
bx=k
goto y
}
eo=int32(*_u8(a,uint32(d)))
*_u8(a,uint32(k+br))=uint8(eo)
ep=1
cw=d+ep
cx=int32(int64(eo<<(uint(k<<3)%32))|int64(aU))
eq=4
bt=k+ep
if bt==eq{goto a5
}
if uint32(al)<=uint32(cw){goto a6
}
er=int32(*_u8(a,uint32(d)+1))
*_u8(a,uint32(bt+br))=uint8(er)
es=2
cy=d+es
cz=int32(int64(er<<(uint(bt<<3)%32))|int64(cx))
et=4
bu=k+es
if bu==et{goto a7
}
if uint32(al)<=uint32(cy){goto a8
}
eu=int32(*_u8(a,uint32(d)+2))
*_u8(a,uint32(bu+br))=uint8(eu)
cA=3
cB=d+cA
cC=int32(int64(eu<<(uint(bu<<(uint(cA)%32))%32))|int64(cz))
cD=4
an=k+cA
if an==cD{goto a9
}
if uint32(cB)<uint32(al){goto ba
}
bv=cC
bw=cB
bx=an
y:ev= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ev)+44)=bv+1
*_u8(a,uint32(ev)+36)=uint8(bx)
ao=bw
ap=p
aW=y
l:if uint32(al)<=uint32(ao){goto z
}
if uint32(ap)<uint32(bs){goto z
}
gN= *_i32(a,uint32(l1))
if 0<gN{goto z
}
*_i32(a,uint32(l1))=15
z: *_i32(a,uint32(l0)+24)=aW
*_i32(a,uint32(l0)+8)=ao
*_i32(a,uint32(l0)+16)=ap
gO= *_i32(a,uint32(l0)+8)
eD=gO
bb:ck=0
aO=eD
goto U
L:gq=int32(*_u8(a,uint32(bd)))
gr=int32(*_u8(a,uint32(ad)+uint32(_consts[180])))
if gq==gr{goto bc
}
dA=ad&3
b3= *_i32(a,uint32(l0)+8)
dB=bd-b3
if dA==dB{goto bd
}
gt=int32(*_u8(a,uint32(l0)+2))
b4=0
*_u8(a,uint32(l0)+2)=uint8(b4)
b5=ad&4+26237444
*_i32(a,uint32(l0)+8)=b5
S=b5+(dA-dB)
*_i32(a,uint32(l0)+12)=S
aM= *_i32(a,uint32(l0)+4)
be=aM+37
bf= *_i32(a,uint32(l0)+20)
dC= *_i32(a,uint32(l0)+16)
dD=int32(*_i8(a,uint32(aM)+36))
if dD<=b4{goto X
}
if uint32(bf)<=uint32(dC){goto X
}
dE=0
*_u8(a,uint32(aM)+36)=uint8(dE)
gu= *_i32(a,uint32(aM)+44)
*_i32(a,uint32(aM)+44)=dE
dF=gu-1
dG=1
be:b6=dG
aN=dF
b=b5
G=dD
n=dC
Y:if b6==0{goto bf
}
if 3<uint32(G){w=aN
T=b
ae=G
goto d
}
if uint32(S)<=uint32(b){bg=aN
bh=b
bi=G
goto A
}
dI=int32(*_u8(a,uint32(b)))
*_u8(a,uint32(G+be))=uint8(dI)
dJ=1
b7=b+dJ
b8=dI|aN<<8
b9=G+dJ
if b9==4{goto bg
}
if uint32(S)<=uint32(b7){goto bh
}
dK=int32(*_u8(a,uint32(b)+1))
*_u8(a,uint32(b9+be))=uint8(dK)
dL=2
ca=b+dL
cb=dK|b8<<8
cc=G+dL
if cc==4{goto bi
}
if uint32(S)<=uint32(ca){goto bj
}
dM=int32(*_u8(a,uint32(b)+2))
*_u8(a,uint32(cc+be))=uint8(dM)
dN=3
cd=b+dN
ce=dM|cb<<8
cf=G+dN
if cf==4{goto bk
}
if uint32(cd)<uint32(S){goto bl
}
bg=ce
bh=cd
bi=cf
A:dO= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(dO)+44)=bg+1
*_u8(a,uint32(dO)+36)=uint8(bi)
af=bh
ag=n
m:if uint32(S)<=uint32(af){goto B
}
if uint32(ag)<uint32(bf){goto B
}
gy= *_i32(a,uint32(l1))
if 0<gy{goto B
}
*_i32(a,uint32(l1))=15
B: *_i32(a,uint32(l0)+8)=af
*_i32(a,uint32(l0)+16)=ag
*_u8(a,uint32(l0)+2)=uint8(gt)
*_i32(a,uint32(l0)+12)=N
cE=b3
cF=R
goto x
Z:bc=O+1
if uint32(N)<=uint32(bc){ch=bb
ci=bc
goto K
}
gp= *_i32(a,uint32(l1))
if 0<gp{s=bb
J=bc
Q=R
goto a
}
ad=bb
bd=bc
goto L
M:eE=O
cG=R
eF=1
goto P
aA:dV=1
dW=O
cj=R
goto T
az:dy=int32(*_u8(a,uint32(O)))
if dy==0{bb=1
goto Z
}
if dy!=255{goto M
}
bb=5
goto Z
bc:dz=1
aL=bd+dz
switch ad-3{case 0:goto aZ
default:cg=ad+dz
bj=aL
goto aB
case 4:}
gs= *_i32(a,uint32(l0)+8)
dV=0
dW=aL
cj=aL-gs
goto T
bd:cE=b3
cF=R
goto x
X:dF=b4
dG=0
goto be
aa:b6=0
aN=w
b=T
G=ae
n=dU
goto Y
bf:if uint32(S)<=uint32(b){af=b
ag=n
goto m
}
dH=0
if uint32(bf)<=uint32(n){af=b
ag=n
goto m
}
b6=1
aN=dH
G=dH
goto Y
d:if 1114111<uint32(w){goto ab
}
if w&2095104==55296{goto ab
}
if uint32(w)<=65535{goto bm
}
gv=int32(uint32(w)>>10)-10304
*_u16(a,uint32(n))=uint16(gv)
dR=w&1023| -9216
dS=n+2
if uint32(dS)<uint32(bf){goto bn
}
*_i32(a,uint32(l1))=15
dT= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(dT)+116)=uint16(dR)
gw=1
*_u8(a,uint32(dT)+65)=uint8(gw)
af=T
ag=dS
goto m
bl:dP=int32(*_u8(a,uint32(b)+3))
*_u8(a,uint32(cf+be))=uint8(dP)
dQ=4
w=dP|ce<<8
T=b+dQ
ae=dQ
goto d
bg:w=b8
T=b7
ae=4
goto d
bh:bg=b8
bh=b7
bi=b9
goto A
bi:w=cb
T=ca
ae=4
goto d
bj:bg=cb
bh=ca
bi=cc
goto A
bk:w=ce
T=cd
ae=4
goto d
ab: *_i32(a,uint32(l1))=12
gx= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(gx)+36)=uint8(ae)
af=T
ag=n
goto m
bm: *_u16(a,uint32(n))=uint16(w)
dU=n+2
goto aa
bn: *_u16(a,uint32(n)+2)=uint16(dR)
dU=n+4
goto aa
bo:ck=1
goto U
a0:dX=9
if uint32(N)<=uint32(aO){s=dX
J=aO
Q=cj
goto a
}
gz= *_i32(a,uint32(l1))
if gz<=0{goto bo
}
s=dX
J=aO
Q=cj
goto a
a1:dY=0
aP= *_i32(a,uint32(l0)+4)
bk=aP+37
bl= *_i32(a,uint32(l0)+20)
ah= *_i32(a,uint32(l0)+12)
dZ= *_i32(a,uint32(l0)+16)
gA= *_i32(a,uint32(l0)+8)
d0=int32(*_i8(a,uint32(aP)+36))
if d0<=dY{goto ac
}
if uint32(bl)<=uint32(dZ){goto ac
}
d1=0
*_u8(a,uint32(aP)+36)=uint8(d1)
gB= *_i32(a,uint32(aP)+44)
*_i32(a,uint32(aP)+44)=d1
d2=gB-1
d3=1
bp:cl=d3
aQ=d2
c=gA
j=d0
o=dZ
ad:if cl==0{goto bq
}
if 3<uint32(j){goto br
}
if uint32(ah)<=uint32(c){bo=aQ
bp=c
bq=j
goto C
}
d5=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(j+bk))=uint8(d5)
d6=1
cm=c+d6
cn=int32(int64(d5<<(uint(j<<3)%32))|int64(aQ))
d7=4
bm=j+d6
if bm==d7{goto bs
}
if uint32(ah)<=uint32(cm){goto bt
}
d8=int32(*_u8(a,uint32(c)+1))
*_u8(a,uint32(bm+bk))=uint8(d8)
d9=2
co=c+d9
cp=int32(int64(d8<<(uint(bm<<3)%32))|int64(cn))
ea=4
bn=j+d9
if bn==ea{goto bu
}
if uint32(ah)<=uint32(co){goto bv
}
eb=int32(*_u8(a,uint32(c)+2))
*_u8(a,uint32(bn+bk))=uint8(eb)
cq=3
cr=c+cq
cs=int32(int64(eb<<(uint(bn<<(uint(cq)%32))%32))|int64(cp))
ct=4
ai=j+cq
if ai==ct{goto bw
}
if uint32(cr)<uint32(ah){goto bx
}
bo=cs
bp=cr
bq=ai
C:ec= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(ec)+44)=bo+1
*_u8(a,uint32(ec)+36)=uint8(bq)
aj=bp
ak=o
n:if uint32(ah)<=uint32(aj){goto D
}
if uint32(ak)<uint32(bl){goto D
}
gF= *_i32(a,uint32(l1))
if 0<gF{goto D
}
*_i32(a,uint32(l1))=15
D: *_i32(a,uint32(l0)+8)=aj
*_i32(a,uint32(l0)+16)=ak
gG= *_i32(a,uint32(l0)+8)
eD=gG
goto bb
ac:d2=dY
d3=0
goto bp
ae:cl=0
aQ=x
c=U
j=aS
o=eh
goto ad
bq:if uint32(ah)<=uint32(c){aj=c
ak=o
goto n
}
d4=0
if uint32(bl)<=uint32(o){aj=c
ak=o
goto n
}
cl=1
aQ=d4
j=d4
goto ad
e:if 1114111<uint32(x){goto af
}
if x&2095104==55296{goto af
}
if uint32(x)<=65535{goto by
}
gC=int32(uint32(x)>>10)-10304
*_u16(a,uint32(o))=uint16(gC)
ee=x&1023| -9216
ef=o+2
if uint32(ef)<uint32(bl){goto bz
}
*_i32(a,uint32(l1))=15
eg= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(eg)+116)=uint16(ee)
gD=1
*_u8(a,uint32(eg)+65)=uint8(gD)
aj=U
ak=ef
goto n
br:aR=j
x=aQ
U=c
aS=j
goto e
bx:ed=int32(*_u8(a,uint32(c)+3))
*_u8(a,uint32(ai+bk))=uint8(ed)
aR=ct
x=int32(int64(ed<<(uint(ai<<3)%32))|int64(cs))
U=c+4
aS=ai
goto e
bs:aR=d7
x=cn
U=cm
aS=j
goto e
bt:bo=cn
bp=cm
bq=bm
goto C
bu:aR=ea
x=cp
U=co
aS=j
goto e
bv:bo=cp
bp=co
bq=bn
goto C
bw:aR=ct
x=cs
U=cr
aS=ai
goto e
af: *_i32(a,uint32(l1))=12
gE= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(gE)+36)=uint8(aR)
aj=U
ak=o
goto n
by: *_u16(a,uint32(o))=uint16(x)
eh=o+2
goto ae
bz: *_u16(a,uint32(o)+2)=uint16(ee)
eh=o+4
goto ae
V:el=cu
em=0
goto a2
ag:cv=0
aU=z
d=W
k=aV
p=eA
y=eB
am=eC
goto W
a3:if uint32(al)<=uint32(d){ao=d
ap=p
aW=y
goto l
}
en=0
if uint32(bs)<=uint32(p){ao=d
ap=p
aW=y
goto l
}
cv=1
aU=en
k=en
goto W
f:if 1114111<uint32(z){goto ah
}
if z&2095104==55296{goto ah
}
if uint32(z)<=65535{goto bA
}
*_i32(a,uint32(y))=am
gK=int32(uint32(z)>>10)-10304
*_u16(a,uint32(p))=uint16(gK)
ex=z&1023| -9216
ey=p+2
if uint32(ey)<uint32(bs){goto bB
}
*_i32(a,uint32(l1))=15
ez= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(ez)+116)=uint16(ex)
gL=1
*_u8(a,uint32(ez)+65)=uint8(gL)
ao=W
ap=ey
aW=y+4
goto l
a4:V=k
z=aU
W=d
aV=k
goto f
ba:ew=int32(*_u8(a,uint32(d)+3))
*_u8(a,uint32(an+br))=uint8(ew)
V=cD
z=int32(int64(ew<<(uint(an<<3)%32))|int64(cC))
W=d+4
aV=an
goto f
a5:V=eq
z=cx
W=cw
aV=k
goto f
a6:bv=cx
bw=cw
bx=bt
goto y
a7:V=et
z=cz
W=cy
aV=k
goto f
a8:bv=cz
bw=cy
bx=bu
goto y
a9:V=cD
z=cC
W=cB
aV=an
goto f
ah: *_i32(a,uint32(l1))=12
gM= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(gM)+36)=uint8(V)
ao=W
ap=p
aW=y
goto l
bA: *_i32(a,uint32(y))=am
*_u16(a,uint32(p))=uint16(z)
eA=p+2
eB=y+4
eC=V+am
goto ag
bB: *_i32(a,uint32(y)+4)=am
*_u16(a,uint32(p)+2)=uint16(ex)
eA=p+4
eB=y+8
eC=V+am
goto ag
aO:eG=8
if uint32(N)<=uint32(aX){s=eG
J=aX
Q=cG
goto a
}
gQ= *_i32(a,uint32(l1))
if 0<gQ{s=eG
J=aX
Q=cG
goto a
}
cH=1
goto Q
aP:eH=0
aY= *_i32(a,uint32(l0)+4)
by=aY+37
bz= *_i32(a,uint32(l0)+20)
aq= *_i32(a,uint32(l0)+12)
eI= *_i32(a,uint32(l0)+16)
gR= *_i32(a,uint32(l0)+8)
eJ=int32(*_i8(a,uint32(aY)+36))
if eJ<=eH{goto ai
}
if uint32(bz)<=uint32(eI){goto ai
}
eK=0
*_u8(a,uint32(aY)+36)=uint8(eK)
gS= *_i32(a,uint32(aY)+44)
*_i32(a,uint32(aY)+44)=eK
eL=gS-1
eM=1
bC:cI=eM
aZ=eL
e=gR
H=eJ
q=eI
aj:if cI==0{goto bD
}
if 3<uint32(H){A=aZ
X=e
ar=H
goto g
}
if uint32(aq)<=uint32(e){bA=aZ
bB=e
bC=H
goto E
}
eO=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(H+by))=uint8(eO)
eP=1
cJ=e+eP
cK=eO|aZ<<8
cL=H+eP
if cL==4{goto bE
}
if uint32(aq)<=uint32(cJ){goto bF
}
eQ=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(cL+by))=uint8(eQ)
eR=2
cM=e+eR
cN=eQ|cK<<8
cO=H+eR
if cO==4{goto bG
}
if uint32(aq)<=uint32(cM){goto bH
}
eS=int32(*_u8(a,uint32(e)+2))
*_u8(a,uint32(cO+by))=uint8(eS)
eT=3
cP=e+eT
cQ=eS|cN<<8
cR=H+eT
if cR==4{goto bI
}
if uint32(cP)<uint32(aq){goto bJ
}
bA=cQ
bB=cP
bC=cR
E:eU= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(eU)+44)=bA+1
*_u8(a,uint32(eU)+36)=uint8(bC)
as=bB
at=q
o:if uint32(aq)<=uint32(as){goto F
}
if uint32(at)<uint32(bz){goto F
}
gW= *_i32(a,uint32(l1))
if 0<gW{goto F
}
*_i32(a,uint32(l1))=15
F: *_i32(a,uint32(l0)+8)=as
*_i32(a,uint32(l0)+16)=at
gX= *_i32(a,uint32(l0)+8)
fm=gX
goto aY
ai:eL=eH
eM=0
goto bC
ak:cI=0
aZ=A
e=X
H=ar
q=e0
goto aj
bD:if uint32(aq)<=uint32(e){as=e
at=q
goto o
}
eN=0
if uint32(bz)<=uint32(q){as=e
at=q
goto o
}
cI=1
aZ=eN
H=eN
goto aj
g:if 1114111<uint32(A){goto al
}
if A&2095104==55296{goto al
}
if uint32(A)<=65535{goto bK
}
gT=int32(uint32(A)>>10)-10304
*_u16(a,uint32(q))=uint16(gT)
eX=A&1023| -9216
eY=q+2
if uint32(eY)<uint32(bz){goto bL
}
*_i32(a,uint32(l1))=15
eZ= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(eZ)+116)=uint16(eX)
gU=1
*_u8(a,uint32(eZ)+65)=uint8(gU)
as=X
at=eY
goto o
bJ:eV=int32(*_u8(a,uint32(e)+3))
*_u8(a,uint32(cR+by))=uint8(eV)
eW=4
A=eV|cQ<<8
X=e+eW
ar=eW
goto g
bE:A=cK
X=cJ
ar=4
goto g
bF:bA=cK
bB=cJ
bC=cL
goto E
bG:A=cN
X=cM
ar=4
goto g
bH:bA=cN
bB=cM
bC=cO
goto E
bI:A=cQ
X=cP
ar=4
goto g
al: *_i32(a,uint32(l1))=12
gV= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(gV)+36)=uint8(ar)
as=X
at=q
goto o
bK: *_u16(a,uint32(q))=uint16(A)
e0=q+2
goto ak
bL: *_u16(a,uint32(q)+2)=uint16(eX)
e0=q+4
goto ak
R:e4=cS
e5=0
goto aQ
am:cT=0
a1=C
f=Y
I=P
r=fj
B=fk
av=fl
goto S
aR:if uint32(au)<=uint32(f){aw=f
ax=r
a2=B
goto k
}
e6=0
if uint32(bE)<=uint32(r){aw=f
ax=r
a2=B
goto k
}
cT=1
a1=e6
I=e6
goto S
c:if 1114111<uint32(C){goto an
}
if C&2095104==55296{goto an
}
if uint32(C)<=65535{goto bM
}
*_i32(a,uint32(B))=av
g1=int32(uint32(C)>>10)-10304
*_u16(a,uint32(r))=uint16(g1)
fg=C&1023| -9216
fh=r+2
if uint32(fh)<uint32(bE){goto bN
}
*_i32(a,uint32(l1))=15
fi= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(fi)+116)=uint16(fg)
g2=1
*_u8(a,uint32(fi)+65)=uint8(g2)
aw=Y
ax=fh
a2=B+4
goto k
aX:fe=int32(*_u8(a,uint32(f)+3))
*_u8(a,uint32(c2+bD))=uint8(fe)
ff=4
C=fe|c1<<8
Y=f+ff
P=ff
goto c
aS:C=cV
Y=cU
P=4
goto c
aT:bF=cV
bG=cU
bH=cW
goto v
aU:C=cY
Y=cX
P=4
goto c
aV:bF=cY
bG=cX
bH=cZ
goto v
aW:C=c1
Y=c0
P=4
goto c
an: *_i32(a,uint32(l1))=12
g3= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(g3)+36)=uint8(P)
aw=Y
ax=r
a2=B
goto k
bM: *_i32(a,uint32(B))=av
*_u16(a,uint32(r))=uint16(C)
fj=r+2
fk=B+4
fl=P+av
goto am
bN: *_i32(a,uint32(B)+4)=av
*_u16(a,uint32(r)+2)=uint16(fg)
fj=r+4
fk=B+8
fl=P+av
goto am
aE:fJ=0
a5= *_i32(a,uint32(l0)+4)
bO=a5+37
bP= *_i32(a,uint32(l0)+20)
aC= *_i32(a,uint32(l0)+12)
fK= *_i32(a,uint32(l0)+16)
he= *_i32(a,uint32(l0)+8)
fL=int32(*_i8(a,uint32(a5)+36))
if fL<=fJ{goto ao
}
if uint32(bP)<=uint32(fK){goto ao
}
fM=0
*_u8(a,uint32(a5)+36)=uint8(fM)
hf= *_i32(a,uint32(a5)+44)
*_i32(a,uint32(a5)+44)=fM
fN=hf-1
fO=1
bO:dd=fO
a6=fN
h=he
l=fL
u=fK
ap:if dd==0{goto bP
}
if 3<uint32(l){goto bQ
}
if uint32(aC)<=uint32(h){bS=a6
bT=h
bU=l
goto G
}
fQ=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(l+bO))=uint8(fQ)
fR=1
de=h+fR
df=int32(int64(fQ<<(uint(l<<3)%32))|int64(a6))
fS=4
bQ=l+fR
if bQ==fS{goto bR
}
if uint32(aC)<=uint32(de){goto bS
}
fT=int32(*_u8(a,uint32(h)+1))
*_u8(a,uint32(bQ+bO))=uint8(fT)
fU=2
dg=h+fU
dh=int32(int64(fT<<(uint(bQ<<3)%32))|int64(df))
fV=4
bR=l+fU
if bR==fV{goto bT
}
if uint32(aC)<=uint32(dg){goto bU
}
fW=int32(*_u8(a,uint32(h)+2))
*_u8(a,uint32(bR+bO))=uint8(fW)
di=3
dj=h+di
dk=int32(int64(fW<<(uint(bR<<(uint(di)%32))%32))|int64(dh))
dl=4
aD=l+di
if aD==dl{goto bV
}
if uint32(dj)<uint32(aC){goto bW
}
bS=dk
bT=dj
bU=aD
G:fX= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(fX)+44)=bS+1
*_u8(a,uint32(fX)+36)=uint8(bU)
aE=bT
aF=u
p:if uint32(aC)<=uint32(aE){goto H
}
if uint32(aF)<uint32(bP){goto H
}
hj= *_i32(a,uint32(l1))
if 0<hj{goto H
}
*_i32(a,uint32(l1))=15
H: *_i32(a,uint32(l0)+8)=aE
*_i32(a,uint32(l0)+16)=aF
*_i32(a,uint32(b1)+48)=9
return
aD:fp=0
a3= *_i32(a,uint32(l0)+4)
bJ=a3+37
bK= *_i32(a,uint32(l0)+20)
ay= *_i32(a,uint32(l0)+12)
fq= *_i32(a,uint32(l0)+16)
g8= *_i32(a,uint32(l0)+8)
fr=int32(*_i8(a,uint32(a3)+36))
if fr<=fp{goto aq
}
if uint32(bK)<=uint32(fq){goto aq
}
fs=0
*_u8(a,uint32(a3)+36)=uint8(fs)
g9= *_i32(a,uint32(a3)+44)
*_i32(a,uint32(a3)+44)=fs
ft=g9-1
fu=1
bX:c3=fu
a4=ft
g=g8
K=fr
t=fq
ar:if c3==0{goto bY
}
if 3<uint32(K){D=a4
Z=g
az=K
goto h
}
if uint32(ay)<=uint32(g){bL=a4
bM=g
bN=K
goto I
}
fw=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(K+bJ))=uint8(fw)
fx=1
c4=g+fx
c5=fw|a4<<8
c6=K+fx
if c6==4{goto bZ
}
if uint32(ay)<=uint32(c4){goto b0
}
fy=int32(*_u8(a,uint32(g)+1))
*_u8(a,uint32(c6+bJ))=uint8(fy)
fz=2
c7=g+fz
c8=fy|c5<<8
c9=K+fz
if c9==4{goto b1
}
if uint32(ay)<=uint32(c7){goto b2
}
fA=int32(*_u8(a,uint32(g)+2))
*_u8(a,uint32(c9+bJ))=uint8(fA)
fB=3
da=g+fB
db=fA|c8<<8
dc=K+fB
if dc==4{goto b3
}
if uint32(da)<uint32(ay){goto b4
}
bL=db
bM=da
bN=dc
I:fC= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(fC)+44)=bL+1
*_u8(a,uint32(fC)+36)=uint8(bN)
aA=bM
aB=t
q:if uint32(ay)<=uint32(aA){goto J
}
if uint32(aB)<uint32(bK){goto J
}
hd= *_i32(a,uint32(l1))
if 0<hd{goto J
}
*_i32(a,uint32(l1))=15
J: *_i32(a,uint32(l0)+8)=aA
*_i32(a,uint32(l0)+16)=aB
goto aN
aq:ft=fp
fu=0
goto bX
as:c3=0
a4=D
g=Z
K=az
t=fI
goto ar
bY:if uint32(ay)<=uint32(g){aA=g
aB=t
goto q
}
fv=0
if uint32(bK)<=uint32(t){aA=g
aB=t
goto q
}
c3=1
a4=fv
K=fv
goto ar
h:if 1114111<uint32(D){goto at
}
if D&2095104==55296{goto at
}
if uint32(D)<=65535{goto b5
}
ha=int32(uint32(D)>>10)-10304
*_u16(a,uint32(t))=uint16(ha)
fF=D&1023| -9216
fG=t+2
if uint32(fG)<uint32(bK){goto b6
}
*_i32(a,uint32(l1))=15
fH= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(fH)+116)=uint16(fF)
hb=1
*_u8(a,uint32(fH)+65)=uint8(hb)
aA=Z
aB=fG
goto q
b4:fD=int32(*_u8(a,uint32(g)+3))
*_u8(a,uint32(dc+bJ))=uint8(fD)
fE=4
D=fD|db<<8
Z=g+fE
az=fE
goto h
bZ:D=c5
Z=c4
az=4
goto h
b0:bL=c5
bM=c4
bN=c6
goto I
b1:D=c8
Z=c7
az=4
goto h
b2:bL=c8
bM=c7
bN=c9
goto I
b3:D=db
Z=da
az=4
goto h
at: *_i32(a,uint32(l1))=12
hc= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(hc)+36)=uint8(az)
aA=Z
aB=t
goto q
b5: *_u16(a,uint32(t))=uint16(D)
fI=t+2
goto as
b6: *_u16(a,uint32(t)+2)=uint16(fF)
fI=t+4
goto as
ao:fN=fJ
fO=0
goto bO
au:dd=0
a6=E
h=aa
l=a8
u=f2
goto ap
bP:if uint32(aC)<=uint32(h){aE=h
aF=u
goto p
}
fP=0
if uint32(bP)<=uint32(u){aE=h
aF=u
goto p
}
dd=1
a6=fP
l=fP
goto ap
i:if 1114111<uint32(E){goto av
}
if E&2095104==55296{goto av
}
if uint32(E)<=65535{goto b7
}
hg=int32(uint32(E)>>10)-10304
*_u16(a,uint32(u))=uint16(hg)
fZ=E&1023| -9216
f0=u+2
if uint32(f0)<uint32(bP){goto b8
}
*_i32(a,uint32(l1))=15
f1= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(f1)+116)=uint16(fZ)
hh=1
*_u8(a,uint32(f1)+65)=uint8(hh)
aE=aa
aF=f0
goto p
bQ:a7=l
E=a6
aa=h
a8=l
goto i
bW:fY=int32(*_u8(a,uint32(h)+3))
*_u8(a,uint32(aD+bO))=uint8(fY)
a7=dl
E=int32(int64(fY<<(uint(aD<<3)%32))|int64(dk))
aa=h+4
a8=aD
goto i
bR:a7=fS
E=df
aa=de
a8=l
goto i
bS:bS=df
bT=de
bU=bQ
goto G
bT:a7=fV
E=dh
aa=dg
a8=l
goto i
bU:bS=dh
bT=dg
bU=bR
goto G
bV:a7=dl
E=dk
aa=dj
a8=aD
goto i
av: *_i32(a,uint32(l1))=12
hi= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(hi)+36)=uint8(a7)
aE=aa
aF=u
goto p
b7: *_u16(a,uint32(u))=uint16(E)
f2=u+2
goto au
b8: *_u16(a,uint32(u)+2)=uint16(fZ)
f2=u+4
goto au
N:f7=f3
f8=0
goto aF
aw:dn=0
ba=F
i=ac
L=aG
v=gm
goto O
aG:if uint32(ab)<=uint32(i){aH=i
aI=v
goto j
}
f9=0
if uint32(bW)<=uint32(v){aH=i
aI=v
goto j
}
dn=1
ba=f9
L=f9
goto O
b:if 1114111<uint32(F){goto ax
}
if F&2095104==55296{goto ax
}
if uint32(F)<=65535{goto b9
}
hl=int32(uint32(F)>>10)-10304
*_u16(a,uint32(v))=uint16(hl)
gj=F&1023| -9216
gk=v+2
if uint32(gk)<uint32(bW){goto ca
}
*_i32(a,uint32(l1))=15
gl= *_i32(a,uint32(l0)+4)
*_u16(a,uint32(gl)+116)=uint16(gj)
hm=1
*_u8(a,uint32(gl)+65)=uint8(hm)
aH=ac
aI=gk
goto j
aM:gh=int32(*_u8(a,uint32(i)+3))
*_u8(a,uint32(dw+bV))=uint8(gh)
gi=4
F=gh|dv<<8
ac=i+gi
aG=gi
goto b
aH:F=dp
ac=do
aG=4
goto b
aI:bX=dp
bY=do
bZ=dq
goto t
aJ:F=ds
ac=dr
aG=4
goto b
aK:bX=ds
bY=dr
bZ=dt
goto t
aL:F=dv
ac=du
aG=4
goto b
ax: *_i32(a,uint32(l1))=12
hn= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(hn)+36)=uint8(aG)
aH=ac
aI=v
goto j
b9: *_u16(a,uint32(v))=uint16(F)
gm=v+2
goto aw
ca: *_u16(a,uint32(v)+2)=uint16(gj)
gm=v+4
goto aw
}
func Fn36904(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64,l4 int32,l5 int32)int32{a:=m.M
var o,p,b,q,r,s,t,u,K,d,c,L,f,N,O,P int32
var v,g,h,w,i,e,x,Q,y,z,j,A,B,C,D,k int32
var R,S,T,U,l int32
var E,F,G,H,V,n,I,J int64
_=S
o= -1
if uint32(l1-65)<4294967232{l=o
goto b
}
if 64<uint32(l5){l=o
goto b
}
p=m.G0
b=(p-512)& -64
m.G0=b
if base.B2i32(l2==0)&base.B2i32(l3!=0)!=0{goto a
}
if l0==0{goto a
}
if uint32((l1-65)&255)<=191{goto a
}
if l5!=0{goto d
}
q=1
e:if q==0{goto a
}
if 65<=uint32(l5){goto a
}
if l5!=0{goto f
}
base.MemoryFill(m,b- -64,int32(0),int32(293))
*_i64(a,uint32(b)+56)=6620516959819538809
*_i64(a,uint32(b)+48)=2270897969802886507
*_i64(a,uint32(b)+40)= -7276294671716946913
*_i64(a,uint32(b)+32)=5840696475078001361
*_i64(a,uint32(b)+24)= -6534734903238641935
*_i64(a,uint32(b)+16)=4354685564936845355
*_i64(a,uint32(b)+8)= -4942790177534073029
*_i64(a,uint32(b))=base.I64_extend_i32_u(l1)^7640891576939301128
g=0
g:if l3!=0{goto h
}
i:S=Fn36903(m,b,l0,l1)
a=m.M
T=m.ExcPending
if T!=0{goto c
}
m.G0=p
l=0
b:return l
a:Fn37036(m)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
base.Wasm_trap_unreachable()
for{}
d:q=l4
goto e
f:if l4==0{goto a
}
base.MemoryFill(m,b- -64,int32(0),int32(293))
*_i64(a,uint32(b)+56)=6620516959819538809
*_i64(a,uint32(b)+48)=2270897969802886507
*_i64(a,uint32(b)+40)= -7276294671716946913
*_i64(a,uint32(b)+32)=5840696475078001361
*_i64(a,uint32(b)+24)= -6534734903238641935
*_i64(a,uint32(b)+16)=4354685564936845355
*_i64(a,uint32(b)+8)= -4942790177534073029
*_i64(a,uint32(b))=base.I64_extend_i32_u(l1)|base.I64_extend_i32_u(l5)<<8^7640891576939301128
r=128
s=r-l5
if s!=0{goto j
}
k:if l5!=0{goto l
}
m:t=b+384
u=128
base.MemoryCopy(m,b+96,t,u)
*_i32(a,uint32(b)+352)=u
K=m.G0
d=K-16
*_i32(a,uint32(d)+12)=t
c=0
n:L= *_i32(a,uint32(d)+12)
f=0
*_u8(a,uint32(L+c))=uint8(f)
N= *_i32(a,uint32(d)+12)
*_u8(a,uint32(N+c+1))=uint8(f)
O= *_i32(a,uint32(d)+12)
*_u8(a,uint32(O+c+2))=uint8(f)
P= *_i32(a,uint32(d)+12)
*_u8(a,uint32(P+c+3))=uint8(f)
v=c+4
if 128!=v{c=v
goto n
}
g=r
goto g
j:base.MemoryFill(m,b+384+l5,int32(0),s)
goto k
l:base.MemoryCopy(m,b+384,l4,l5)
goto m
h:h=b+96
w=256-g
E=base.I64_extend_i32_u(w)
if uint64(E)<uint64(l3){goto o
}
C=l2
J=l3
D=g
p:k=base.I32_wrap_i64(J)
if k!=0{goto q
}
r:R= *_i32(a,uint32(b)+352)
*_i32(a,uint32(b)+352)=R+k
goto i
o:i=l2
F=l3
e=w
x=g
G=E
s:if e!=0{goto t
}
u:Q= *_i32(a,uint32(b)+352)
*_i32(a,uint32(b)+352)=Q+e
H= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=H+128
V= *_i64(a,uint32(b)+72)
*_i64(a,uint32(b)+72)=V+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(H)))
Fn36902(m,b,h)
a=m.M
y=128
base.MemoryCopy(m,h,b+224,y)
z= *_i32(a,uint32(b)+352)
j=z-y
*_i32(a,uint32(b)+352)=j
A=i+e
B=384-z
n=F-G
I=base.I64_extend_i32_u(B)
if uint64(I)<uint64(n){i=A
F=n
e=B
x=j
G=I
goto s
}
C=A
J=n
D=j
goto p
t:base.MemoryCopy(m,h+x,i,e)
goto u
q:base.MemoryCopy(m,h+D,C,k)
goto r
c:return 0
}
func Fn37031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{i:=m.M
var a,B,t,C,f,D,E,F,u,aj,G,v,H,w,g,b int32
var j,I,o,J,K,ak,p,L,al,N,O,P,x,am,Q,y int32
var R,z,h,c,k,S,q,T,U,V,an,r,W,X,A,Y int32
var Z,aa,ab,d,l,ac,s,ad,ae,ao,e,af,n,ag,ah,ai int32
a=0
if l4&-7!=1{goto b
}
if 3221225469<=uint32(l3){goto b
}
B=base.I32_div_u_s(l3,int32(3))
t=B<<2
C=B*-3+l3
if C==0{f=t
goto c
}
if l4&2==0{goto e
}
f=int32(uint32(C)>>1)+t+2
c:if uint32(l1)<=uint32(f){goto b
}
if 4<=uint32(l4){goto f
}
if l3==0{goto g
}
N=0
O=a
P=a
x=a
h:am=int32(*(*uint8)(unsafe.Add(i,uint32(l2+x))))
Q=8
y=am|P<<(uint(Q)%32)
R=N|Q
z=O
i:h=R-6
c=int32(uint32(y)>>(uint(h)%32))&63
k=8
S=int32(uint32(c+65510)>>(uint(k)%32))
q= -1
T=int32(uint32(c+65484)>>(uint(k)%32))
U=16321
V=1
an=(c+71)&(S^q)&T|S&(c+65)|int32(uint32(c+U^q)>>(uint(k)%32))&47|(c+252)&int32(uint32(c+65474)>>(uint(k)%32))&(T^q)|int32(uint32(c^U+V^q)>>(uint(k)%32))&43
*(*uint8)(unsafe.Add(i,uint32(l0+z)))=uint8(an)
r=z+V
if 5<uint32(h){R=h
z=r
goto i
}
W=x+1
if W!=l3{N=h
O=r
P=y
x=W
goto h
}
if h==0{e=r
goto a
}
X=h
A=r
Y=y
Z=47
aa=16321
ab=43
j:d=Y<<(uint(6-X)%32)&63
l=8
ac=int32(uint32(d+65510)>>(uint(l)%32))
s= -1
ad=int32(uint32(d+65484)>>(uint(l)%32))
ae=1
ao=(d+71)&(ac^s)&ad|ac&(d+65)|Z&int32(uint32(d+aa^s)>>(uint(l)%32))|(d+252)&int32(uint32(d+65474)>>(uint(l)%32))&(ad^s)|ab&int32(uint32(d^16321+ae^s)>>(uint(l)%32))
*(*uint8)(unsafe.Add(i,uint32(l0+A)))=uint8(ao)
e=A+ae
a:if uint32(f)<=uint32(e){goto k
}
af=f-e
if af==0{n=f
goto d
}
base.MemoryFill(m,l0+e,int32(61),af)
n=f
d:ag=n+1
if uint32(ag)<uint32(l1){goto l
}
ah=ag
m:ai=ah-n
if ai!=0{goto n
}
o:return l0
b:Fn37036(m)
i=m.M
al=m.ExcPending
if al!=0{goto p
}
base.Wasm_trap_unreachable()
for{}
e:f=t+4
goto c
q:D=0
E=a
F=a
u=a
r:aj=int32(*(*uint8)(unsafe.Add(i,uint32(l2+u))))
G=8
v=aj|F<<(uint(G)%32)
H=D|G
w=E
s:g=H-6
b=int32(uint32(v)>>(uint(g)%32))&63
j=8
I=int32(uint32(b+65510)>>(uint(j)%32))
o= -1
J=int32(uint32(b+65484)>>(uint(j)%32))
K=1
ak=(b+71)&(I^o)&J|I&(b+65)|int32(uint32(b+32705^o)>>(uint(j)%32))&95|(b+252)&int32(uint32(b+65474)>>(uint(j)%32))&(J^o)|int32(uint32(b^16321+K^o)>>(uint(j)%32))&45
*(*uint8)(unsafe.Add(i,uint32(l0+w)))=uint8(ak)
p=w+K
if 5<uint32(g){H=g
w=p
goto s
}
L=u+1
if L!=l3{D=g
E=p
F=v
u=L
goto r
}
if g==0{e=p
goto a
}
X=g
A=p
Y=v
Z=95
aa=32705
ab=45
goto j
f:if l3!=0{goto q
}
e=a
goto a
g:e=a
goto a
p:return 0
k:n=e
goto d
l:ah=l1
goto m
n:base.MemoryFill(m,l0+n,int32(0),ai)
goto o
}
func Fn37106(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,j,C,D,E,F,G,t,q,H,g,I,J,K,L,N int32
var k,O,P,Q,R,S,f,r,l,u,T,v,U,s,V,W int32
var X,Y,b,w,Z,c,aa,ab,ac,ad,d,ae,af,x,h,y int32
var ag,ah,z,ai,A,aj,B,ak,al,am,n,o int32
var an,i,p int64
var ao float64
e=0
j= *_i32(a,uint32(l1)+52)
if j==e{goto g
}
F= *_i32(a,uint32(j)+100)
if F==0{o=e
goto b
}
G= *_i32(a,uint32(j)+168)
if G==0{o=e
goto b
}
t= *_i32(a,uint32(l0)+76)
if t==0{o=e
goto b
}
q= *_i32(a,uint32(t))
if q<2{o=e
goto b
}
H= *(*int32)(unsafe.Add(a,_consts[94]))
g=m.T0[H].(func(*base.Module,int32)int32)(m,q<<2)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if g==0{goto h
}
N= *_i32(a,uint32(l0)+100)
k= *_i32(a,uint32(l0)+88)
O= *_i32(a,uint32(k)+56)
P= *_i32(a,uint32(k)+60)
Q= *_i32(a,uint32(k)+68)
R= *_i32(a,uint32(k)+72)
S= *_i32(a,uint32(k)+4)
f=e
r=e
i: *_i32(a,uint32(l0)+100)=l1
l= *_i32(a,uint32(l0)+88)
u=r+1
*_i32(a,uint32(l)+72)=u
*_i32(a,uint32(l)+68)=q
an= *_i64(a,uint32(j)+172)
*_i64(a,uint32(l)+56)=an
T= *_i32(a,uint32(t)+8)
v= *_i32(a,uint32(T+f))
*_i32(a,uint32(l)+4)=v
*_i32(a,uint32(l0)+72)=v
U= *_i32(a,uint32(j)+168)
s=Fn16244(m,U,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if s==0{goto e
}
W= *_i32(a,uint32(s))
if W!=4{goto j
}
b=s
k:if l2!=0{goto l
}
if b!=0{goto m
}
e: *_i32(a,uint32(l0)+92)=2
*_i32(a,uint32(f+g))=0
c:if q!=u{f=f+4
r=u
goto i
}
*_i32(a,uint32(l0)+100)=N
n= *_i32(a,uint32(l0)+88)
*_i32(a,uint32(n)+72)=R
*_i32(a,uint32(n)+68)=Q
*_i32(a,uint32(n)+4)=S
*_i32(a,uint32(n)+60)=P
*_i32(a,uint32(n)+56)=O
o=g
b:return o
g:C= *(*int32)(unsafe.Add(a,_consts[181]))
D= *(*int32)(unsafe.Add(a,_consts[182]))
m.T0[D].(func(*base.Module,int32,int32,int32))(m,C,9767671,0)
a=m.M
E=m.ExcPending
if E==0{return 0
}
a:return 0
h:J= *(*int32)(unsafe.Add(a,_consts[181]))
K= *(*int32)(unsafe.Add(a,_consts[182]))
m.T0[K].(func(*base.Module,int32,int32,int32))(m,J,9759872,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return 0
m: *_i32(a,uint32(b)+32)=r
ah= *_i32(a,uint32(b))
if ah==4{goto n
}
*_i32(a,uint32(f+g))=0
goto c
j:X=Fn16177(m,s)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
b=X
goto k
l:w=0
if b==w{goto o
}
ab= *_i32(a,uint32(b))
if ab==3{h=b
goto f
}
ao=Fn16148(m,0,b)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *(*int32)(unsafe.Add(a,_consts[94]))
d=m.T0[ad].(func(*base.Module,int32)int32)(m,48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if d!=0{goto p
}
q:Fn16142(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
x=d
r:h=x
f:if h==0{goto e
}
*_i32(a,uint32(h)+32)=r
y=f+g
ag= *_i32(a,uint32(h))
if ag==3{goto s
}
*_i32(a,uint32(y))=0
goto c
o:Z= *(*int32)(unsafe.Add(a,_consts[94]))
c=m.T0[Z].(func(*base.Module,int32)int32)(m,48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c==0{x=w
goto r
}
i=0
*_i64(a,uint32(c))=i
*_i64(a,uint32(c)+40)=i
*_i64(a,uint32(c)+32)=i
*_i64(a,uint32(c)+24)=i
*_i64(a,uint32(c)+16)=i
*_i64(a,uint32(c)+8)=i
*_i32(a,uint32(c))=3
h=c
goto f
p:p=0
*_i64(a,uint32(d))=p
*_i64(a,uint32(d)+40)=p
*_i64(a,uint32(d)+32)=p
*_i64(a,uint32(d)+24)=p
*_i64(a,uint32(d)+8)=p
*_f64(a,uint32(d)+16)=ao
*_i32(a,uint32(d))=3
goto q
s: *_i32(a,uint32(y))=h
goto c
n:if l3==0{goto d
}
z= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(l0)+292)
A=m.T0[ai].(func(*base.Module,int32,int32)int32)(m,l3,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if A==0{goto t
}
*_i32(a,uint32(b)+24)=A
al= *(*int32)(unsafe.Add(a,_consts[5]))
m.T0[al].(func(*base.Module,int32))(m,z)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d: *_i32(a,uint32(f+g))=b
goto c
t:B=0
Fn37099(m,l0,B,l1,9754473,B)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto d
goto d
}
func Fn37205(m*base.Module,l0 int32,l1 float64,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){c:=m.M
var b,S,aG,a,aH,T,aI,U,V,W,aJ,X,j,y,z,aK int32
var Y,aL,aM,k,Z,h,o,A,f,g,aa,B,ab,ac,ad,ae int32
var C,p,af,ag,ah,D,q,ai,aj,E,ak,al,r,d,am,aN int32
var s,an,ao,aO,aP,ap,aq,aQ,aR,aS,aT,t,u,F,v,ar int32
var as,G,aU,aV,aW,H,aX int32
var e,w,at,au,l float64
var n,I,i,av,aw,ax,ay,J,az,aA,aB,K,L,N,aC,aD int64
var O,P,x,Q,aE,R,aF int64
_,_=aH,aI
b=l5
S=0
aG=m.G0
a=aG-528
m.G0=a
*(*uint8)(unsafe.Add(c,uint32(a)+515))=uint8(S)
aH=base.B2i32(uint32(b)<2048)
if uint32(b)<2048{goto k
}
T= -32
l:aI=base.B2i32(65535<uint32(b))
if 65535<uint32(b){goto m
}
U=T
n:if uint32(b)<2048{goto o
}
V=12
p:if 65535<uint32(b){goto q
}
W=V
r:aJ=U|int32(uint32(b)>>(uint(W)%32))
if uint32(b)<2048{goto s
}
X=6
t:if 65535<uint32(b){goto u
}
j=X
v:y=63
z= -128
aK=int32(uint32(b)>>(uint(j)%32))&y|z
Y=12
aL=int32(uint32(b)>>(uint(j-Y)%32))&y|z
aM=int32(uint32(b)>>(uint(j-6)%32))&y|z
k=0
Z=a+Y
e=l1
h=a+515
o=k
A=S
w:if base.B2i32(l3<=o)&base.F64_lt(base.F64_abs(e),float64(1))!=0{H=h
goto e
}
if base.B2i32(o==0)|base.B2i32(base.B2i32(b!=k)&base.B2i32(k<l4)==k)!=0{g=h
goto f
}
if A!=0{g=h
goto f
}
f=h+(k-l6)
if uint32(f)<uint32(a+16){G=h
goto c
}
if b<0{goto a
}
if base.B2i32(uint32(b)<128)==0{goto x
}
*(*uint8)(unsafe.Add(c,uint32(f)))=uint8(b)
a:g=f
f:w=float64(10)
n=base.I64_reinterpret_f64(w)
I=n<<1
if I==0{goto g
}
if base.F64_ne(w,w)!=0{goto g
}
i=base.I64_reinterpret_f64(e)
aa=2047
B=base.I32_wrap_i64(int64(uint64(i)>>52))&aa
if B!=aa{goto y
}
g:at=base.F64_mul(e,w)
l=base.F64_div(at,at)
b:d=l2+base.I32_trunc_sat_f64_s(l)
if d<=127{goto z
}
aN=base.B2i32(uint32(d)<2048)
if aN==0{goto A
}
aS=d&63|128
*(*uint8)(unsafe.Add(c,uint32(a)+11))=uint8(aS)
aT=int32(uint32(d)>>6)|192
*(*uint8)(unsafe.Add(c,uint32(a)+10))=uint8(aT)
t=Z
d:u=t-(a+10)
B:F=g-u
if uint32(F)<uint32(a+16){G=g
goto c
}
if u!=0{goto C
}
D:v=F
E:ar=A+1
if l4!=ar{goto F
}
as=0
G:if uint32(a+16)<uint32(v){e=base.F64_div(e,float64(10))
h=v
o=o+1
A=as
goto w
}
H=v
e:Fn15094(m,l0,H)
c=m.M
aX=m.ExcPending
if aX!=0{goto h
}
m.G0=a+528
return
k:T= -64
goto l
m:U= -16
goto n
o:V=6
goto p
q:W=18
goto r
s:X=0
goto t
u:j=12
goto v
H:aU= *(*int32)(unsafe.Add(c,_consts[181]))
aV= *(*int32)(unsafe.Add(c,_consts[182]))
m.T0[aV].(func(*base.Module,int32,int32,int32))(m,aU,9769491,0)
c=m.M
aW=m.ExcPending
if aW!=0{goto h
}
H=G
goto e
c:goto H
x:if 1114111<uint32(b){goto a
}
*(*uint8)(unsafe.Add(c,uint32(f)+1))=uint8(aK)
*(*uint8)(unsafe.Add(c,uint32(f)))=uint8(aJ)
if uint32(j)<6{goto a
}
*(*uint8)(unsafe.Add(c,uint32(f)+2))=uint8(aM)
if uint32(b)<65536{goto a
}
*(*uint8)(unsafe.Add(c,uint32(f)+3))=uint8(aL)
goto a
y:av=i<<1
if uint64(av)<=uint64(I){goto I
}
ab=base.I32_wrap_i64(int64(uint64(n)>>52))&2047
if B==0{goto J
}
p=B
J=i&4503599627370495|4503599627370496
K:if ab==0{goto L
}
q=ab
K=n&4503599627370495|4503599627370496
M:if q<p{goto N
}
O=J
E=p
O:P=O-K
if P<0{x=O
goto i
}
if P!=0{x=P
goto i
}
l=base.F64_mul(e,float64(0))
goto b
I:if I==av{goto P
}
au=e
Q:l=au
goto b
P:au=base.F64_mul(e,float64(0))
goto Q
J:ac=0
aw=i<<12
if 0<=aw{goto R
}
C=ac
S:p=C
J=i<<(uint(base.I64_extend_i32_u(1-C))%64)
goto K
R:ax=aw
ad=ac
T:ae=ad-1
ay=ax<<1
if 0<=ay{ax=ay
ad=ae
goto T
}
C=ae
goto S
L:af=0
az=n<<12
if 0<=az{goto U
}
D=af
V:q=D
K=n<<(uint(base.I64_extend_i32_u(1-D))%64)
goto M
U:aA=az
ag=af
W:ah=ag-1
aB=aA<<1
if 0<=aB{aA=aB
ag=ah
goto W
}
D=ah
goto V
N:L=J
ai=p
X:N=L-K
if N<0{aC=L
goto j
}
if N!=0{aC=N
goto j
}
l=base.F64_mul(e,float64(0))
goto b
Y:O=aD
E=q
goto O
j:aD=aC<<1
aj=ai-1
if q<aj{L=aD
ai=aj
goto X
}
goto Y
i:if uint64(x)<=4503599627370495{goto Z
}
R=x
r=E
aa:if 0<r{goto ab
}
aF=int64(uint64(R)>>(uint(base.I64_extend_i32_u(1-r))%64))
ac:l=base.F64_reinterpret_i64(aF|i&int64(-9223372036854775807-1))
goto b
Z:Q=x
ak=E
ad:al=ak-1
aE=Q<<1
if uint64(Q)<2251799813685248{Q=aE
ak=al
goto ad
}
R=aE
r=al
goto aa
ab:aF=R-4503599627370496|base.I64_extend_i32_u(r)<<52
goto ac
z:if uint32(g)<=uint32(a+16){G=g
goto c
}
am=g-1
*(*uint8)(unsafe.Add(c,uint32(am)))=uint8(d)
v=am
goto E
A:if uint32(d)<65536{goto ae
}
if 1114111<uint32(d){u=0
goto B
}
s=12
an=18
ao=240
af:aO=ao|int32(uint32(d)>>(uint(an)%32))
*(*uint8)(unsafe.Add(c,uint32(a)+10))=uint8(aO)
aP=int32(uint32(d)>>(uint(s)%32))&63|128
*(*uint8)(unsafe.Add(c,uint32(a)+11))=uint8(aP)
if uint32(d)<2048{t=Z
goto d
}
ap=6
aq=s-ap
aQ=int32(uint32(d)>>(uint(aq)%32))&63|128
*(*uint8)(unsafe.Add(c,uint32(a)+12))=uint8(aQ)
if uint32(aq)<uint32(ap){t=a+13
goto d
}
aR=int32(uint32(d)>>(uint(s-12)%32))&63|128
*(*uint8)(unsafe.Add(c,uint32(a)+13))=uint8(aR)
t=a+14
goto d
ae:s=6
an=12
ao=224
goto af
C:base.MemoryCopy(m,F,a+10,u)
goto D
F:as=ar
goto G
h:return
}
func Fn37548(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,f,j,t,k,u,d,l,v,e,w,x,y,z,A,B int32
var C,D,E,F,G,H,I,J,K,L,N,n,O,P,Q,R int32
var i,S,g,T,U,h,V,W,c,X,Y,Z,aa,o,ab,ac int32
var p,ad,q,ae,r,b int32
var af,ag,ah int64
s=m.G0
f=s-16
m.G0=f
j= *_i32(a,uint32(l0))
if j!=0{goto c
}
t= *_i32(a,uint32(l0)+4)
if t==0{goto c
}
b=11
a:m.G0=f+16
return b
c:k= *_i32(a,uint32(l0)+16)
if k!=0{goto f
}
u= *_i32(a,uint32(l0)+20)
if u!=0{b=11
goto a
}
f:d= *_i32(a,uint32(l0)+36)
if d==0{goto g
}
if 4<uint32(l1){goto h
}
l= *_i32(a,uint32(d)+20)
if l==0{goto i
}
v=int32(*_u8(a,uint32(l1+d)+56))
if v!=1{goto j
}
e=8
w= *_i32(a,uint32(l0)+40)
if w!=0{b=e
goto a
}
x= *_i32(a,uint32(l0)+44)
if x!=0{b=e
goto a
}
y= *_i32(a,uint32(l0)+48)
if y!=0{b=e
goto a
}
z= *_i32(a,uint32(l0)+52)
if z!=0{b=e
goto a
}
af= *_i64(a,uint32(l0)+64)
if af!=0{b=e
goto a
}
A= *_i32(a,uint32(l0)+72)
if A!=0{b=e
goto a
}
B= *_i32(a,uint32(l0)+76)
if B!=0{b=e
goto a
}
C= *_i32(a,uint32(l0)+80)
if C!=0{b=e
goto a
}
D= *_i32(a,uint32(l0)+84)
if D!=0{b=e
goto a
}
E= *_i32(a,uint32(d)+48)
switch E{case 0:goto k
case 1:goto l
case 2:goto m
case 3:goto n
case 4:goto o
case 5:b=1
goto a
default:}
b=11
goto a
g:b=11
goto a
h:b=11
goto a
i:b=11
goto a
j:b=11
goto a
b:n=0
*_i32(a,uint32(f)+12)=n
*_i32(a,uint32(f)+8)=n
O= *_i32(a,uint32(d))
P= *_i32(a,uint32(l0)+32)
Q= *_i32(a,uint32(l0)+4)
R= *_i32(a,uint32(l0)+20)
i=m.T0[l].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,O,P,j,f+12,Q,k,f+8,R,l1)
a=m.M
S=m.ExcPending
if S!=0{goto p
}
g= *_i32(a,uint32(f)+12)
if g!=0{goto q
}
r:h= *_i32(a,uint32(f)+8)
if h!=0{goto s
}
t:c= *_i32(a,uint32(l0)+36)
X= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(c)+52)=X
switch i{case 0:goto u
case 1:goto v
case 2,3,4,6:goto d
case 5,7,8,9,10,11:goto w
case 12:goto x
default:}
if i==101{goto e
}
w: *_i32(a,uint32(c)+48)=6
b=i
goto a
k:if 4<=uint32(l1-1){goto b
}
*_i32(a,uint32(d)+48)=l1
goto b
o:if l1!=4{goto y
}
L= *_i32(a,uint32(d)+52)
N= *_i32(a,uint32(l0)+4)
if L==N{goto b
}
b=11
goto a
n:if l1!=3{goto z
}
J= *_i32(a,uint32(d)+52)
K= *_i32(a,uint32(l0)+4)
if J==K{goto b
}
b=11
goto a
m:if l1!=2{goto A
}
H= *_i32(a,uint32(d)+52)
I= *_i32(a,uint32(l0)+4)
if H==I{goto b
}
b=11
goto a
l:if l1!=1{goto B
}
F= *_i32(a,uint32(d)+52)
G= *_i32(a,uint32(l0)+4)
if F==G{goto b
}
b=11
goto a
B:b=11
goto a
A:b=11
goto a
z:b=11
goto a
y:b=11
goto a
p:return 0
q:T= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=T+g
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=U-g
ag= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(l0)+8)=ag+base.I64_extend_i32_u(g)
goto r
s:V= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=V+h
W= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=W-h
ah= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(l0)+24)=ah+base.I64_extend_i32_u(h)
goto t
e:r=0
*_u8(a,uint32(c)+61)=uint8(r)
b=r
goto a
d:ae=0
*_u8(a,uint32(c)+61)=uint8(ae)
b=i
goto a
v:ac= *_i32(a,uint32(c)+48)
p=ac-1
if uint32(p)<=3{goto C
}
q=5
D: *_i32(a,uint32(c)+48)=q
goto d
x:aa=0
*_u8(a,uint32(c)+61)=uint8(aa)
o=12
ab= *_i32(a,uint32(c)+48)
if ab!=3{b=o
goto a
}
*_i32(a,uint32(c)+48)=0
b=o
goto a
u:if g|h!=0{goto e
}
Y=int32(*_u8(a,uint32(c)+61))
if Y!=0{b=10
goto a
}
Z=1
*_u8(a,uint32(c)+61)=uint8(Z)
b=0
goto a
C:ad=int32(*_u8(a,uint32(p)+uint32(_consts[183])))
q=ad
goto D
}
func Fn37658(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,S,T,U,s,c,V,d,t,g,f,l,u,v,w,W int32
var x,b,n,o,X,h,Y,y,p,z,A,q,Z,aa,B,C int32
var D,E,F,e,G,ab,H,I,ac,J,ad,ae,af,ag,K,ah int32
var L,ai,i,aj,r int32
var N,j,O,P,Q,R int64
k=0
S=m.G0
T=m.G4
if S-T<65536{goto i
}
U=m.G0
s=80
c=U-s
m.G0=c
V=m.G0
d=V-s
m.G0=d
t=11
if l2==0{e=t
goto c
}
if c==0{e=t
goto c
}
N= *_i64(a,uint32(l2))
if N== -1{C=k
goto f
}
g=k
f=k
j=N
j:l=f+d
*_i64(a,uint32(l))=j
u=8
v=l2+f
w=v+u
W= *_i32(a,uint32(w))
if W!=0{goto k
}
*_i32(a,uint32(l+8))=0
g:Q= *_i64(a,uint32(v+16))
if Q== -1{goto l
}
y=f+16
if y!=64{g=g+1
f=y
j=Q
goto j
}
p=4
z=8
m:A=p
q=p<<4+d-8
n:Z= *_i32(a,uint32(q))
Fn37542(m,Z,l1)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
B=A-1
if B!=0{A=B
q=q-16
goto n
}
e=z
c:m.G0=d+80
if e!=0{r=e
goto h
}
G= *_i32(a,uint32(l0))
if uint32(G)<=1{goto o
}
if 3<uint32(G){i=11
goto d
}
af= *_i32(a,uint32(l0)+8)
ag= *_i32(a,uint32(l0)+48)
K=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,af,l1,l2,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if K!=0{i=K
goto d
}
p:L=l0+248
Fn37595(m,L,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
base.MemoryCopy(m,L,c,int32(80))
r=0
h:m.G0=c+80
return r
i:base.Wasm_trap_unreachable()
for{}
f:D=C<<4
E=d+D
*_i32(a,uint32(E)+8)=0
*_i64(a,uint32(E))= -1
F=D+16
if F!=0{goto q
}
r:e=0
goto c
s:if n==0{goto g
}
Y= *_i32(a,uint32(w))
base.MemoryCopy(m,o,Y,n)
goto g
e:if f==0{e=h
goto c
}
p=g
z=h
goto m
a:n= *_i32(a,uint32(b)+8)
o=Fn37541(m,n,l1)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(l+u))=o
if o!=0{goto s
}
h=5
goto e
t:switch base.I32_wrap_i64(O)-1{case 0:goto u
case 1:goto v
case 2:goto w
case 3:goto x
case 4:goto y
case 5:goto z
case 6:goto A
case 7:goto B
case 8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28:h=x
goto e
case 29:goto C
default:}
b=26772384
goto a
D:b=26772224
goto a
k:x=8
O=j-3
if uint64(O)<=30{goto t
}
P=j-4611686018427387905
if 1<uint64(P){h=x
goto e
}
if base.I32_wrap_i64(P)-1!=0{b=26772208
goto a
}
goto D
C:b=26772240
goto a
u:b=26772256
goto a
v:b=26772272
goto a
w:b=26772288
goto a
x:b=26772304
goto a
y:b=26772320
goto a
A:b=26772336
goto a
z:b=26772352
goto a
B:b=26772368
goto a
b:return 0
l:C=g+1
goto f
q:base.MemoryCopy(m,c,d,F)
goto r
d:Fn37595(m,c,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
r=i
goto h
o:ab=0
*_u8(a,uint32(l0)+4)=uint8(ab)
R= -1
*_i64(a,uint32(l0)+72)=R
*_i64(a,uint32(l0)+80)=R
*_i32(a,uint32(l0)+88)=c
H=l0+56
I=Fn37653(m,H)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if I!=0{goto E
}
J=Fn37654(m,l0+8,l1,H)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
*_i32(a,uint32(l0)+88)=l0+248
if J!=0{i=J
goto d
}
ae=1
*_u8(a,uint32(l0)+4)=uint8(ae)
goto p
E: *_i32(a,uint32(l0)+88)=l0+248
i=I
goto d
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
