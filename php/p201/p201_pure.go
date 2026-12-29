//go:build !arm64 && !amd64

package p201
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p200"
"math"
"unsafe"
)
func Fn562(m*base.Module,l0 int32)int64{a:=m.M
var bX,b,bY,bZ,W,b0,d,q,b1,X,b2,Y,b3,b4,b5,Z int32
var b6,f,aa,r,h,z,ab,ac,ad,b7,ae,af,ag,ah,ai,A int32
var aj,ak,al,am,b8,an,B,ao,b9,ap,s,i,C,aq,ar,as int32
var ca,at,au,av,aw,ax,D,ay,az,aA,aB,cb,aC,E,aD,cc int32
var aE,t,j,F,aF,aG,aH,cd,aI,aJ,aK,aL,aM,G,aN,aO int32
var aP,aQ,ce,aR,H,aS,cf,aT,u,k,I,aU,aV,aW,cg,aX int32
var aY,aZ,a0,a1,J,a2,a3,a4,a5,ch,a6,K,a7,ci,a8,v int32
var l,L,a9,ba,bb,cj,bc,bd,be,bf,bg,N,bh,bi,bj,bk int32
var ck,bl,O,bm,cl,cm,w,n,P,bn,bo,bp,cn,bq,br,bs int32
var bt,bu,Q,bv,bw,bx,by,co,bz,R,x,cp,y,o,S,bA int32
var bB,bC,cq,bD,bE,bF,bG,bH,T,bI,bJ,bK,bL,cr,bM,U int32
var bN,e,g,c,bO,bP,bQ,cs,bR,bS,ct,cu,cv int32
var V,cw,bT,bU,bV,cx,cy,cz,cA,cB,cC,cD,bW,cE,p int64
bX=m.G0
b=bX-80
m.G0=b
bY= *_i32(a,uint32(l0)+4)
if bY==23{goto d
}
bZ= *_i32(a,uint32(l0)+4)
if bZ==24{goto d
}
W=0
Fn10898(m,W,2,8691410,W)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
p= -1
b:m.G0=b+80
return p
d:d= *_i32(a,uint32(l0))
if d==0{goto t
}
q= *_i32(a,uint32(l0)+8)
b1=Fn37982(m,q,0,d)
a=m.M
if b1!=0{goto u
}
if 12<uint32(d){goto v
}
Y=q
w: *_i32(a,uint32(b)+4)=Y
*_i32(a,uint32(b))=d
Fn10898(m,0,2,8406454,b)
a=m.M
b3=m.ExcPending
if b3==0{p= -1
goto b
}
a:return 0
v:b4= *_i32(a,uint32(l0)+4)
if 14<uint32(d){goto e
}
if b4!=24{goto e
}
*_i32(a,uint32(b)+20)=q
*_i32(a,uint32(b)+16)=d
Fn10898(m,0,2,8406454,b+16)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
p= -1
goto b
t:Y=9844351
goto w
u:X=0
Fn10898(m,X,2,8691447,X)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
p= -1
goto b
e:Z=Fn11472(m,q,d)
a=m.M
b6=m.ExcPending
if b6!=0{goto a
}
*_i32(a,uint32(b)+76)=0
V=0
*_i64(a,uint32(b)+68)=V
*_i64(a,uint32(b)+60)=V
*_i64(a,uint32(b)+52)=V
f=d+Z
aa=f-3
r=aa
f:h=r+1
z=int32(*_i8(a,uint32(r)))
ab=z&255
if ab==32{r=h
goto f
}
if 4294967290<uint32(z-14){r=h
goto f
}
ac=1
switch ab-43{case 0:ad=ac
goto g
default:case 2:goto x
}
ae=h-1
af=z
ag=ac
y:ah=0
ai=af-48
if uint32(ai)<=9{goto z
}
B=ah
A:if ag!=0{goto B
}
ao=B
C:b9=0
*_u8(a,uint32(aa))=uint8(b9)
*_i32(a,uint32(b)+32)=ao
ap=f-5
s=ap
h:i=s+1
C=int32(*_i8(a,uint32(s)))
aq=C&255
if aq==32{s=i
goto h
}
if 4294967290<uint32(C-14){s=i
goto h
}
ar=1
switch aq-43{case 0:as=ar
goto i
default:case 2:goto D
}
at=i-1
au=C
av=ar
E:aw=0
ax=au-48
if uint32(ax)<=9{goto F
}
E=aw
G:if av!=0{goto H
}
aD=E
I:cc=0
*_u8(a,uint32(ap))=uint8(cc)
*_i32(a,uint32(b)+36)=aD
aE=f-7
t=aE
j:j=t+1
F=int32(*_i8(a,uint32(t)))
aF=F&255
if aF==32{t=j
goto j
}
if 4294967290<uint32(F-14){t=j
goto j
}
aG=1
switch aF-43{case 0:aH=aG
goto k
default:case 2:goto J
}
aI=j-1
aJ=F
aK=aG
K:aL=0
aM=aJ-48
if uint32(aM)<=9{goto L
}
H=aL
M:if aK!=0{goto N
}
aS=H
O:cf=0
*_u8(a,uint32(aE))=uint8(cf)
*_i32(a,uint32(b)+40)=aS
aT=f-9
u=aT
l:k=u+1
I=int32(*_i8(a,uint32(u)))
aU=I&255
if aU==32{u=k
goto l
}
if 4294967290<uint32(I-14){u=k
goto l
}
aV=1
switch aU-43{case 0:aW=aV
goto m
default:case 2:goto P
}
aX=k-1
aY=I
aZ=aV
Q:a0=0
a1=aY-48
if uint32(a1)<=9{goto R
}
K=a0
S:if aZ!=0{goto T
}
a7=K
U:ci=0
*_u8(a,uint32(aT))=uint8(ci)
*_i32(a,uint32(b)+44)=a7
a8=f-11
v=a8
n:l=v+1
L=int32(*_i8(a,uint32(v)))
a9=L&255
if a9==32{v=l
goto n
}
if 4294967290<uint32(L-14){v=l
goto n
}
ba=1
switch a9-43{case 0:bb=ba
goto o
default:case 2:goto V
}
bc=l-1
bd=L
be=ba
W:bf=0
bg=bd-48
if uint32(bg)<=9{goto X
}
O=bf
Y:if be!=0{goto Z
}
bm=O
aa:cl=0
*_u8(a,uint32(a8))=uint8(cl)
*_i32(a,uint32(b)+48)=bm-1
cm= *_i32(a,uint32(l0)+4)
if cm==23{goto ab
}
cp= *_i32(a,uint32(l0)+4)
if cp!=24{goto c
}
y=f-15
p:o=y+1
S=int32(*_i8(a,uint32(y)))
bA=S&255
if bA==32{y=o
goto p
}
if 4294967290<uint32(S-14){y=o
goto p
}
bB=1
switch bA-43{case 0:bC=bB
goto q
default:case 2:goto ac
}
bD=o-1
bE=S
bF=bB
ad:bG=0
bH=bE-48
if uint32(bH)<=9{goto ae
}
U=bG
af:if bF!=0{goto ag
}
bN=U
ah: *_i32(a,uint32(b)+52)=bN-1900
c: *_i32(a,uint32(b)+64)= -1
e=b+32
g=m.G0
c=g+ -64
m.G0=c
cw=Fn37818(m,e)
a=m.M
bO=g+ -16
bP=g+ -12
bQ=g+ -8
Fn37816(m,bO,bP,g+-52,bQ)
a=m.M
cs= *_i32(a,uint32(c)+12)
bR= *_i32(a,uint32(c)+52)
bS= *_i32(a,uint32(e)+32)
ct= *_i32(a,uint32(c)+48)
if bS!=ct{goto ai
}
bT=0
aj:if 0<=bS{goto ak
}
bU=0
al:bV=cw-(bU+base.I64_extend_i32_s(bR))
Fn37816(m,bO,bP,g+-52,bQ)
a=m.M
cx=int64(*_i32(a,uint32(c)+52))
cu=Fn37813(m,bV+cx,g+-48)
a=m.M
if 0<=cu{goto am
}
*(*int32)(unsafe.Add(a,_consts[0]))=61
bW= -1
an:m.G0=c- -64
cE=int64(*_i32(a,uint32(b)+68))
Fn11415(m,Z)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
p=bW+cE
goto b
g:b7=int32(*_i8(a,uint32(h)))
ae=h
af=b7
ag=ad
goto y
x:ad=0
goto g
z:A=ae+1
aj=ai
ak=ah
ao:al=10
am=ak*al-aj
b8=int32(*_i8(a,uint32(A)))
an=b8-48
if uint32(an)<uint32(al){A=A+1
aj=an
ak=am
goto ao
}
B=am
goto A
B:ao=0-B
goto C
i:ca=int32(*_i8(a,uint32(i)))
at=i
au=ca
av=as
goto E
D:as=0
goto i
F:D=at+1
ay=ax
az=aw
ap:aA=10
aB=az*aA-ay
cb=int32(*_i8(a,uint32(D)))
aC=cb-48
if uint32(aC)<uint32(aA){D=D+1
ay=aC
az=aB
goto ap
}
E=aB
goto G
H:aD=0-E
goto I
k:cd=int32(*_i8(a,uint32(j)))
aI=j
aJ=cd
aK=aH
goto K
J:aH=0
goto k
L:G=aI+1
aN=aM
aO=aL
aq:aP=10
aQ=aO*aP-aN
ce=int32(*_i8(a,uint32(G)))
aR=ce-48
if uint32(aR)<uint32(aP){G=G+1
aN=aR
aO=aQ
goto aq
}
H=aQ
goto M
N:aS=0-H
goto O
m:cg=int32(*_i8(a,uint32(k)))
aX=k
aY=cg
aZ=aW
goto Q
P:aW=0
goto m
R:J=aX+1
a2=a1
a3=a0
ar:a4=10
a5=a3*a4-a2
ch=int32(*_i8(a,uint32(J)))
a6=ch-48
if uint32(a6)<uint32(a4){J=J+1
a2=a6
a3=a5
goto ar
}
K=a5
goto S
T:a7=0-K
goto U
o:cj=int32(*_i8(a,uint32(l)))
bc=l
bd=cj
be=bb
goto W
V:bb=0
goto o
X:N=bc+1
bh=bg
bi=bf
as:bj=10
bk=bi*bj-bh
ck=int32(*_i8(a,uint32(N)))
bl=ck-48
if uint32(bl)<uint32(bj){N=N+1
bh=bl
bi=bk
goto as
}
O=bk
goto Y
Z:bm=0-O
goto aa
ab:w=f-13
r:n=w+1
P=int32(*_i8(a,uint32(w)))
bn=P&255
if bn==32{w=n
goto r
}
if 4294967290<uint32(P-14){w=n
goto r
}
bo=1
switch bn-43{case 0:bp=bo
goto s
default:case 2:goto at
}
bq=n-1
br=P
bs=bo
au:bt=0
bu=br-48
if uint32(bu)<=9{goto av
}
R=bt
aw:if bs!=0{goto ax
}
x=R
ay: *_i32(a,uint32(b)+52)=x
if 67<x{goto c
}
*_i32(a,uint32(b)+52)=x+100
goto c
s:cn=int32(*_i8(a,uint32(n)))
bq=n
br=cn
bs=bp
goto au
at:bp=0
goto s
av:Q=bq+1
bv=bu
bw=bt
az:bx=10
by=bw*bx-bv
co=int32(*_i8(a,uint32(Q)))
bz=co-48
if uint32(bz)<uint32(bx){Q=Q+1
bv=bz
bw=by
goto az
}
R=by
goto aw
ax:x=0-R
goto ay
q:cq=int32(*_i8(a,uint32(o)))
bD=o
bE=cq
bF=bC
goto ad
ac:bC=0
goto q
ae:T=bD+1
bI=bH
bJ=bG
aA:bK=10
bL=bJ*bK-bI
cr=int32(*_i8(a,uint32(T)))
bM=cr-48
if uint32(bM)<uint32(bK){T=T+1
bI=bM
bJ=bL
goto aA
}
U=bL
goto af
ag:bN=0-U
goto ah
ai:bT=base.I64_extend_i32_s(cs-bR)
goto aj
ak:bU=bT
goto al
am:cy= *_i64(a,uint32(c)+56)
*_i64(a,uint32(e)+40)=cy
cz= *_i64(a,uint32(c)+48)
*_i64(a,uint32(e)+32)=cz
cA= *_i64(a,uint32(c)+40)
*_i64(a,uint32(e)+24)=cA
cB= *_i64(a,uint32(c)+32)
*_i64(a,uint32(e)+16)=cB
cC= *_i64(a,uint32(c)+24)
*_i64(a,uint32(e)+8)=cC
cD= *_i64(a,uint32(c)+16)
*_i64(a,uint32(e))=cD
bW=bV
goto an
}
func Fn918(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,b,c,j,k,d,e,l,f,n,g,h,o,p,q,r int32
var s,t,u,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P int32
var Q,R,S,T,U,V,W,X int64
_,_,_,_,_,_,_,_,_=p,s,v,y,B,E,H,K,O
i=m.G0
b=i-32
m.G0=b
c=Fn13254(m)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=c
k=int32(*_u8(a,uint32(l1)+92))
if k&64!=0{goto b
}
d= *_i32(a,uint32(l1)+104)
e=Fn11462(m,(d+28)&-8)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
f=e+20
if d!=0{goto c
}
d:n=0
*_u8(a,uint32(d+f))=uint8(n)
g=e
h=262
e: *_i32(a,uint32(b)+8)=h
*_i32(a,uint32(b))=g
o= *(*int32)(unsafe.Add(a,_consts[1]))
p=Fn13285(m,c,o,b)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
r= *(*int32)(unsafe.Add(a,_consts[2]))
Q= *_i64(a,uint32(l1)+8)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=Q
s=Fn13285(m,c,r,b+16)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *(*int32)(unsafe.Add(a,_consts[3]))
R= *_i64(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=5
*_f64(a,uint32(b)+16)=base.F64_convert_i64_s(R)
v=Fn13285(m,c,u,b+16)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x= *(*int32)(unsafe.Add(a,_consts[4]))
S= *_i64(a,uint32(l1)+40)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=S
y=Fn13285(m,c,x,b+16)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[5]))
T= *_i64(a,uint32(l1)+32)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=T
B=Fn13285(m,c,A,b+16)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D= *(*int32)(unsafe.Add(a,_consts[6]))
U= *_i64(a,uint32(l1)+48)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=U
E=Fn13285(m,c,D,b+16)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *(*int32)(unsafe.Add(a,_consts[7]))
V= *_i64(a,uint32(l1)+56)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=V
H=Fn13285(m,c,G,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *(*int32)(unsafe.Add(a,_consts[8]))
W= *_i64(a,uint32(l1)+16)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=W
K=Fn13285(m,c,J,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[9]))
X= *_i64(a,uint32(l1)+64)
*_i32(a,uint32(b)+24)=4
*_i64(a,uint32(b)+16)=X
O=Fn13285(m,c,N,b+16)
a=m.M
P=m.ExcPending
if P==0{m.G0=b+32
return
}
a:return
b:g=l1+88
h=6
goto e
c:base.MemoryCopy(m,f,l1+108,d)
goto d
}
func Fn923(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aq,d,C,ar,as,at,b,D,E,r,i,j,F,s,f,G int32
var au,o,H,t,I,J,K,L,k,N,O,P,av,Q,c,R int32
var S,g,aw,h,ax,T,U,ay,az,V,W,X,aA,aB,e,u int32
var p,Y,Z,aC,aD,aE,aa,ab,ac,ad,v,ae,w,x,af,l int32
var ag,y,q,ah,ai,aF,aG,aH,aj,ak,al,am,z,an,A,B int32
var ao,n,ap,aI,aJ,aK,aL,aM,aN int32
_=au
aq= *_i32(a,uint32(l0)+16)
if uint32(aq)<uint32(l1){goto a
}
d=(l1+23)& -8
C=0
n:ar= *_i32(a,uint32(l0)+20)
as=Fn876(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
if as==0{goto a
}
b= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(b)+28)
if uint32(D)<uint32(d){goto d
}
E=32
o:r= *_i32(a,uint32(E+b)+8)
if r==0{goto d
}
i=r+b
j= *_i32(a,uint32(i))
if uint32(j)<uint32(d){E=r
goto o
}
F= *_i32(a,uint32(i)+8)
if F==0{c=i
goto b
}
s=F+b
f= *_i32(a,uint32(s))
if uint32(j)<=uint32(f){goto p
}
G=s
q:au=base.B2i32(uint32(f)<uint32(d))
if uint32(f)<uint32(d){goto r
}
o=G
s:H= *_i32(a,uint32(s)+8)
if H==0{c=o
goto b
}
t=b+H
I= *_i32(a,uint32(t))
if uint32(f)<uint32(j){goto t
}
J=j
u:if uint32(f)<uint32(d){goto v
}
K=J
w:if uint32(K)<=uint32(I){goto x
}
L=t
y:if uint32(I)<uint32(d){goto z
}
k=L
A:N= *_i32(a,uint32(t)+8)
if N==0{c=k
goto b
}
O=N+b
P= *_i32(a,uint32(O))
if uint32(P)<uint32(d){c=k
goto b
}
av= *_i32(a,uint32(k))
if uint32(P)<uint32(av){goto B
}
Q=k
C:c=Q
b:R= *_i32(a,uint32(c)+12)
S= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b+R)+8)=S
*_i32(a,uint32(b+S)+12)=R
g= *_i32(a,uint32(c))
if uint32(g)<uint32(d){goto g
}
aw= *_i32(a,uint32(b)+24)
if uint32(aw+d)<=uint32(g){goto g
}
*_i32(a,uint32(g+c)+4)=0
V=g
D: *_i32(a,uint32(c)+12)=d
*_i32(a,uint32(c)+8)=0
*_i32(a,uint32(b)+28)=D-V
W=c-b+16
if W== -1{goto d
}
X=W+b
if l2!=0{goto E
}
e=b
F:u=0
p= *_i32(a,uint32(e))
Y=p&128
Z=p&15
if Z==u{w=u
x=u
goto e
}
aC=28255056
aD= *(*int32)(unsafe.Add(a,_consts[10]))
if aD!=aC{goto G
}
H:aE= *(*int32)(unsafe.Add(a,_consts[11]))
aa= *_i32(a,uint32(e)+4)
if aE!=aa&1073741823{goto h
}
if p&3!=1{goto i
}
ab= *_i32(a,uint32(e)+20)
if ab==0{goto i
}
*_i32(a,uint32(e)+20)=ab-1
I:return X
a:return 0
c:return 0
d:y=0
q= *_i32(a,uint32(b))
ah=q&128
ai=q&15
if ai==y{A=y
B=y
goto f
}
aF=28255056
aG= *(*int32)(unsafe.Add(a,_consts[10]))
if aG!=aF{goto J
}
K:aH= *(*int32)(unsafe.Add(a,_consts[11]))
aj= *_i32(a,uint32(b)+4)
if aH!=aj&1073741823{goto j
}
if q&3!=1{goto k
}
ak= *_i32(a,uint32(b)+20)
if ak==0{goto k
}
*_i32(a,uint32(b)+20)=ak-1
L:if C&1!=0{goto a
}
aI= *_i32(a,uint32(l0)+8)
aJ= *_i32(a,uint32(aI))
aK= *_i32(a,uint32(l0)+4)
aL=m.T0[aK].(func(*base.Module,int32,int32)int32)(m,aJ,l1)
a=m.M
aM=m.ExcPending
if aM!=0{goto c
}
aN= *_i32(a,uint32(l0)+16)
if uint32(l1)<=uint32(aN){C=aL
goto n
}
goto a
p:G=i
goto q
r:o=i
goto s
t:J=f
goto u
v:K=j
goto w
x:L=o
goto y
z:k=o
goto A
B:Q=O
goto C
g:h=c+d
ax= *_i32(a,uint32(b)+40)
*_i32(a,uint32(h)+8)=ax
*_i32(a,uint32(c))=d
*_i32(a,uint32(h)+4)=0
T=h-b
*_i32(a,uint32(b)+40)=T
*_i32(a,uint32(h)+12)=32
U=g-d
*_i32(a,uint32(h))=U
*_i32(a,uint32(g+c)+4)=U
ay= *_i32(a,uint32(h)+8)
*_i32(a,uint32(b+ay)+12)=T
az= *_i32(a,uint32(c))
V=az
goto D
E:m.T0[l2].(func(*base.Module,int32))(m,X)
a=m.M
aA=m.ExcPending
if aA!=0{goto c
}
aB= *_i32(a,uint32(l0)+20)
e=aB
goto F
h:goto I
e:af=e+4
M:l= *_i32(a,uint32(af))
if l==l{goto N
}
ag=l
O: *_i32(a,uint32(af))=ag
if l!=l{goto M
}
if Z==0{goto l
}
if Y==0{goto l
}
*_i32(a,uint32(x)+80)=0
l:goto h
G:Fn37797(m)
a=m.M
goto H
i:if Y!=0{goto P
}
Q:ac=aa<<1&(p<<29)>>31&2147483647
ad= *_i32(a,uint32(e)+12)
v= *_i32(a,uint32(e)+16)
*_i32(a,uint32(ad))=v
ae=28255056
if v==28255128{w=ac
x=ae
goto e
}
*_i32(a,uint32(v-4))=ad
w=ac
x=ae
goto e
P: *(*int32)(unsafe.Add(a,_consts[12]))=e+16
goto Q
N:ag=w
goto O
j:goto L
f:ao=b+4
R:n= *_i32(a,uint32(ao))
if n==n{goto S
}
ap=n
T: *_i32(a,uint32(ao))=ap
if n!=n{goto R
}
if ai==0{goto m
}
if ah==0{goto m
}
*_i32(a,uint32(B)+80)=0
m:goto j
J:Fn37797(m)
a=m.M
goto K
k:if ah!=0{goto U
}
V:al=aj<<1&(q<<29)>>31&2147483647
am= *_i32(a,uint32(b)+12)
z= *_i32(a,uint32(b)+16)
*_i32(a,uint32(am))=z
an=28255056
if z==28255128{A=al
B=an
goto f
}
*_i32(a,uint32(z-4))=am
A=al
B=an
goto f
U: *(*int32)(unsafe.Add(a,_consts[12]))=b+16
goto V
S:ap=A
goto T
}
func Fn1004(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,H,b,k,I,e,J,K,l,n,L,f,g,N,O,o int32
var p,P,h,i,q,r,Q,s,R,S,T,d,t,U,u,V int32
var W,X,v,Y,w,Z,aa,ab,ac,ad,ae,af,ag,x,y,z int32
var A,B,C,D,E,F,ah int32
var G,ai,j int64
c=0
H=m.G0
b=H-288
m.G0=b
*_i32(a,uint32(b)+276)=c
*_i32(a,uint32(b)+272)=c
k= *_i32(a,uint32(l0)+28)
if k&-2!=2{goto h
}
e=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J==6{goto i
}
l=1
n=Fn11520(m,e,l)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if n==0{x=e
y=l
goto c
}
f=n
j:g=l0- -64
N=int32(*_u8(a,uint32(l0)+72))
if N==6{goto k
}
o=2
p=Fn11520(m,g,o)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if p==0{x=g
y=o
goto c
}
h=p
l:if k!=2{goto m
}
n:Q= *(*int32)(unsafe.Add(a,_consts[13]))
d=Q
o: *(*int32)(unsafe.Add(a,_consts[14]))=b+16
t=f+20
U= *_i32(a,uint32(f)+16)
u=0
V=Fn1060(m,b+276,t,t+U,d,u,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto p
}
v=h+20
Y= *_i32(a,uint32(h)+16)
w=0
Z=Fn1060(m,b+272,v,v+Y,d,w,w)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto q
}
ac= *_i32(a,uint32(b)+276)
ad= *_i32(a,uint32(b)+272)
ae=Fn1031(m,ac,ad,d,1)
a=m.M
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_s(ae)
b:Fn1045(m,b+276)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn1045(m,b+272)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[14]))=0
d:m.G0=b+288
return
e:Fn11503(m,F,E,0,D,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto d
h:Fn11502(m,2,3)
a=m.M
I=m.ExcPending
if I==0{C=c
D=0
E=c
F=1
goto e
}
a:return
f:C=z
D=A
E=B
F=9
goto e
c:z=x
A=4
B=y
goto f
i:K= *_i32(a,uint32(e))
f=K
goto j
k:O= *_i32(a,uint32(g))
h=O
goto l
g:if 2147483648<=uint64(j){goto r
}
d=base.I32_wrap_i64(j)
goto o
s:ai= *_i64(a,uint32(b)+280)
j=ai
goto g
t:G= *_i64(a,uint32(i))
*_i64(a,uint32(b)+280)=G
j=G
goto g
u:s=3
R=Fn11526(m,i,b+280,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R!=0{goto s
}
z=i
A=r
B=s
goto f
m:i=l0+80
q=int32(*_u8(a,uint32(l0)+88))
if q==4{goto t
}
r=1
if q!=r{goto u
}
*_i64(a,uint32(b)+280)=0
goto n
r: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto d
p:Fn11511(m,1,9057686,0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto b
q:Fn11511(m,2,9057686,0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn1021(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,B,aw,l,C,ax,ay,az,aA,aB,aC,aD,aE,aF,aG int64
var aH,b,D,E,aI,aJ,s,F,G,aK,aL,t,aM,H,u,I int32
var aN,J,K,f,v,aO,aP,aQ,aR,aS,j,L,k,aT,aU,N int32
var aV,n,O,aW,P,Q,aX,R,S,T,e,aY,aZ,g,a0,w int32
var a1,U,o,x,a2,V,a3,a4,W,p,X,a5,h,i,Y,a6 int32
var y,Z,aa,a7,ab,a8,ac,ad,ae,q,af,r,ag,ah,ai,aj int32
var ak,al,c,d,am,an,ao,ap,aq,ar,as,at,au,av,z,a9 int32
A=0
aH=m.G0
b=aH-16
m.G0=b
*_i64(a,uint32(b)+8)=A
D= *_i32(a,uint32(l0)+28)
if 2<=uint32(D){goto i
}
if D==0{goto j
}
s=l0+48
F=int32(*_u8(a,uint32(l0)+56))
if F!=4{goto k
}
B= *_i64(a,uint32(s))
*_i64(a,uint32(b)+8)=B
l=B
t=0
e:if 2147483648<=uint64(l){goto l
}
H= *_i32(a,uint32(l0)+16)
if t==0{goto m
}
u=H
n:I= *_i32(a,uint32(u-12))
if uint32(I)<2147483638{goto o
}
Fn13880(m,8959521,0)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
b:m.G0=b+16
return
f:Fn11503(m,av,z,0,z,au)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
goto b
i:E=1
Fn11502(m,0,E)
a=m.M
aI=m.ExcPending
if aI==0{au=0
av=E
z=0
goto f
}
a:return
g:v= *_i32(a,uint32(J-8))
aO= *_i32(a,uint32(v)+12)
*_i32(a,uint32(v)+12)=aO+1
*_i32(a,uint32(b)+4)=v
aP=Fn1059(m,b+4,f)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if aP==0{goto p
}
j= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(j)+4)
if uint32(f)<uint32(L){goto q
}
k=L
r: *_i32(a,uint32(j)+4)=k
if k==0{goto c
}
aT= *_i32(a,uint32(j)+8)
aU= *_i32(a,uint32(j))
N=aT+aU
aV=int32(*_u8(a,uint32(N+k-1)))
if aV!=0{goto c
}
n=k-1
s: *_i32(a,uint32(j)+4)=n
O=n-1
aW=int32(*_u8(a,uint32(O+N)))
if aW!=0{goto c
}
if n!=0{n=O
goto s
}
c:P= *_i32(a,uint32(b)+4)
if K!=0{goto t
}
T=f
u:e= *(*int32)(unsafe.Add(a,_consts[15]))
aY= *_i32(a,uint32(e)+24)
aZ= *_i32(a,uint32(e)+16)
g=Fn11462(m,(aY-int32(uint32(aZ^-1)>>30)&1)<<4- -64)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
C=0
*_i64(a,uint32(g)+8)=C
*_i64(a,uint32(g))=C
w=g+16
Fn13598(m,w,e)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
U=0
*_i32(a,uint32(w)+24)=U
o= *_i32(a,uint32(e)+24)
if o==U{goto d
}
x=g+48
a2=int32(*_u8(a,uint32(e)+19))
if a2&2==0{goto h
}
V= *_i32(a,uint32(e)+216)
if V==0{goto h
}
a3= *(*int32)(unsafe.Add(a,_consts[16]))
a4= *_i32(a,uint32(a3+V))
W=a4
v:p= *_i32(a,uint32(W))
X=p+o<<4
a5=int32(*_u8(a,uint32(e)))
if a5!=1{goto w
}
ae=o&3
if ae!=0{goto x
}
ak=x
al=p
y:if uint32((o-1)&268435455)<3{goto d
}
c=ak
d=al
z:az= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=az
aA= *_i64(a,uint32(d))
*_i64(a,uint32(c))=aA
am=24
aB= *_i64(a,uint32(d+am))
*_i64(a,uint32(c+am))=aB
an=16
aC= *_i64(a,uint32(d+an))
*_i64(a,uint32(c+an))=aC
ao=40
aD= *_i64(a,uint32(d+ao))
*_i64(a,uint32(c+ao))=aD
ap=32
aE= *_i64(a,uint32(d+ap))
*_i64(a,uint32(c+ap))=aE
aq=48
aF= *_i64(a,uint32(d+aq))
*_i64(a,uint32(c+aq))=aF
ar=56
aG= *_i64(a,uint32(d+ar))
*_i64(a,uint32(c+ar))=aG
as= -64
at=d-as
if at!=X{c=c-as
d=at
goto z
}
d: *_i32(a,uint32(g)+4)=T
*_i32(a,uint32(g)+8)=P
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=w
goto b
m:J=H
K=0
f=base.I32_wrap_i64(l)
goto g
j:aJ= *_i32(a,uint32(l0)+16)
u=aJ
goto n
A:aK=Fn11526(m,s,b+8,1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK==0{au=s
av=9
z=G
goto f
}
aw= *_i64(a,uint32(b)+8)
l=aw
t=0
goto e
k:G=1
if F!=G{goto A
}
*_i64(a,uint32(b)+8)=0
l=A
t=1
goto e
l: *_i32(a,uint32(b))=2147483647
Fn11511(m,1,9102204,b)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
o:J=u
K=1
f=I+10
goto g
p:Fn13880(m,9434527,0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
Fn1045(m,b+4)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
goto b
q:k=f
goto r
t:Q=10
aX= *_i32(a,uint32(P)+4)
R=f-aX
if uint32(Q)<=uint32(R){goto B
}
S=R
C:T=f-S
goto u
B:S=Q
goto C
h:W=e+32
goto v
w:h=x
i=p
D:Y=4
a6= *_i32(a,uint32(i+Y))
y= *_i32(a,uint32(i))
Z=8
aa= *_i32(a,uint32(i+Z))
*_i32(a,uint32(h+Z))=aa
*_i32(a,uint32(h+Y))=a6
*_i32(a,uint32(h))=y
if aa&65280!=0{goto E
}
F:ab=12
a8= *_i32(a,uint32(i+ab))
*_i32(a,uint32(h+ab))=a8
ac=16
ad=i+ac
if ad!=X{h=h+ac
i=ad
goto D
}
goto d
E:a7= *_i32(a,uint32(y))
*_i32(a,uint32(y))=a7+1
goto F
x:q=x
af=ae
r=p
G:ax= *_i64(a,uint32(r)+8)
*_i64(a,uint32(q)+8)=ax
ay= *_i64(a,uint32(r))
*_i64(a,uint32(q))=ay
ag=16
ah=q+ag
ai=r+ag
aj=af-1
if aj!=0{q=ah
af=aj
r=ai
goto G
}
ak=ah
al=ai
goto y
}
func Fn1136(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,q,h,r,s,t,u,i,v,w,x,y,z,A,d int32
var B,C,D,E,F,j,G,H,I,J,K,L,N,O,e,P int32
var Q,R,S,T,k,U,V,W,X,l,n,Y,Z,aa,f,ab int32
var ac,ad,ae,af,o,ag,ah,ai,aj,g,p,ak,al,am int32
_,_,_,_=z,N,Z,al
c=m.G0
b=c+ -64
m.G0=b
q=int32(*_u8(a,uint32(l0)+32))
if q==0{goto e
}
h=l0+24
r= *(*int32)(unsafe.Add(a,_consts[17]))
s= *(*int32)(unsafe.Add(a,_consts[18]))
t=Fn13506(m,h,0,r,s)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t!=0{goto e
}
if l1!=0{goto g
}
h:Fn13803(m,h)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*_i32(a,uint32(l0)+32)=0
x= *_i32(a,uint32(l0))
y= *(*int32)(unsafe.Add(a,_consts[19]))
*_i32(a,uint32(b)+48)=y
z=Fn25061(m,x,10037,c+-16)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
e:d= *_i32(a,uint32(l0)+16)
if d==0{goto b
}
B=int32(*_u8(a,uint32(d)+40))
if B==0{goto b
}
C= *(*int32)(unsafe.Add(a,_consts[17]))
D= *(*int32)(unsafe.Add(a,_consts[18]))
E=Fn13506(m,d+32,0,C,D)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
if l1!=0{goto i
}
j:H= *_i32(a,uint32(l0)+16)
Fn13803(m,H+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(J)+40)=0
K= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(K)+20)=0
L= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+32)=l0
N=Fn25061(m,L,10009,c+-32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
b:e= *_i32(a,uint32(l0)+12)
if e==0{goto c
}
P=int32(*_u8(a,uint32(e)+48))
if P==0{goto c
}
Q= *(*int32)(unsafe.Add(a,_consts[17]))
R= *(*int32)(unsafe.Add(a,_consts[18]))
S=Fn13506(m,e+40,0,Q,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{goto c
}
if l1!=0{goto k
}
l:V= *_i32(a,uint32(l0)+12)
Fn13803(m,V+40)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(l0)+12)
l=0
*_i32(a,uint32(X)+48)=l
n= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(n)+32)=7
*_i32(a,uint32(n)+20)=l
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(b)+16)=l0
Z=Fn25061(m,Y,10029,c+-48)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
c:f= *_i32(a,uint32(l0)+8)
if f==0{goto d
}
ab=int32(*_u8(a,uint32(f)+48))
if ab==0{goto d
}
ac= *(*int32)(unsafe.Add(a,_consts[17]))
ad= *(*int32)(unsafe.Add(a,_consts[18]))
ae=Fn13506(m,f+40,0,ac,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto d
}
if l1!=0{goto m
}
f:ah= *_i32(a,uint32(l0)+8)
Fn13803(m,ah+40)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+8)
g=0
*_i32(a,uint32(aj)+48)=g
p= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(p)+32)=g
*_i32(a,uint32(p)+20)=g
ak= *_i32(a,uint32(l0))
*_i32(a,uint32(b))=l0
al=Fn25061(m,ak,10001,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d:m.G0=b- -64
return
a:return
g:i=0
Fn10898(m,i,2,8636902,i)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto h
i:j=0
Fn10898(m,j,2,8497357,j)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto j
k:k=0
Fn10898(m,k,2,8497234,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto l
m:o=0
Fn10898(m,o,2,8497299,o)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto f
goto f
}
func Fn1184(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,I,J,h,K,u,L,i,N,n,c,O,P,j,Q,v int32
var R,o,p,w,x,y,k,z,l,A,S,q,T,U,V,r int32
var W,X,B,Y,Z,s,t,C,e,aa,b,D,ab,ac,E,ad int32
var ae,af,ag,ah,F,d,f,g,ai,G,aj,ak int32
H=m.G0
I=m.G4
if H-I<65536{goto g
}
J=m.G0
h=J-16
m.G0=h
K= *_i32(a,uint32(l0)+28)
if K!=2{goto h
}
n=l0+48
c= *(*int32)(unsafe.Add(a,_consts[20]))
O=int32(*_u8(a,uint32(l0)+56))
if O==8{goto i
}
q=c
j:if q==0{goto k
}
U= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,U+20,0,n)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:m.G0=h+16
return
g:base.Wasm_trap_unreachable()
for{}
h:u=2
Fn11502(m,u,u)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=0
Fn11503(m,1,i,i,i,i)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
c:r=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==6{goto l
}
B=Fn11520(m,r,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if B!=0{s=B
goto f
}
Fn11503(m,9,2,0,4,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
i:if c==0{goto c
}
P= *_i32(a,uint32(n))
j= *_i32(a,uint32(P)+16)
if j==c{goto c
}
Q=int32(*_u8(a,uint32(c)+16))
if Q&1!=0{goto m
}
y=j
n:k= *_i32(a,uint32(y)+8)
z=base.B2i32(k==c)
if k==c{l=z
goto d
}
if k!=0{y=k
goto n
}
l=z
d:A=l
o:if A!=0{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[20]))
q=S
goto j
m:v= *_i32(a,uint32(j)+312)
if v==0{goto p
}
R= *_i32(a,uint32(j)+328)
o=R
p=v-1
q:w= *_i32(a,uint32(o))
x=base.B2i32(w==c)
if w==c{l=x
goto d
}
if p!=0{o=o+4
p=p-1
goto q
}
l=x
goto d
p:A=0
goto o
k:Fn11503(m,9,1,0,18,n)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
f:t= *_i32(a,uint32(s)+16)
if t<0{goto r
}
C=h+12
e=0
aa=m.G0
b=aa-16
m.G0=b
*_i32(a,uint32(b)+12)=e
D=s+20
if D==e{d=e
goto e
}
if t<0{d=e
goto e
}
ab=Fn24527(m,D,t,b+12,b+8,2)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{goto s
}
F=e
t:d=F
e:m.G0=b+16
if d!=0{goto u
}
*_i32(a,uint32(l1)+8)=2
goto b
l:X= *_i32(a,uint32(r))
s=X
goto f
r: *_i32(a,uint32(l1)+8)=2
goto b
s:if C!=0{goto v
}
w:ah= *_i32(a,uint32(b)+12)
F=ah
goto t
v:E= *_i32(a,uint32(b)+8)
if 0<=E{goto x
}
ae= *_i32(a,uint32(b)+12)
af= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[af].(func(*base.Module,int32))(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(b)+12)=0
goto w
x: *_i32(a,uint32(C))=E&2147483647
ad= *_i32(a,uint32(b)+12)
d=ad
goto e
u:f= *_i32(a,uint32(h)+12)
g=Fn11462(m,(f+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(g)+16)=f
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
G=g+20
if f!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=g
aj=0
*_u8(a,uint32(f+G))=uint8(aj)
Fn24417(m,d)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
y:base.MemoryCopy(m,G,d,f)
goto z
}
func Fn2357(m*base.Module,l0 int32,l1 int64,l2 int32,l3 int32)int32{a:=m.M
var D,c,E,e,q,r,F,s,t,G,f,H,g,I,J,h int32
var i,j,u,v,K,L,N,w,O,k,x,y,z,A,P,l int32
var B,Q,n,R,S,T,U,V,o,W,p,X,Y,Z,d,C int32
var aa,ab,ac,ad,ae,af,ag,ah,b int32
D=m.G0
c=D-16
m.G0=c
if l2==0{goto c
}
E= *_i32(a,uint32(l2))
e=Fn13251(m,E,8686756,6)
a=m.M
if e==0{goto c
}
q=int32(*_u8(a,uint32(e)+8))
if q==10{goto f
}
s=e
t=q
g:if t&255!=6{goto c
}
G= *_i32(a,uint32(s))
f=Fn694(m,G,c+12)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if f!=0{goto h
}
g=0
I= *(*int32)(unsafe.Add(a,_consts[23]))
if I!=0{b=g
goto a
}
if l1&268435456==0{goto i
}
Fn13803(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
a:m.G0=c+16
return b
h:V= *_i32(a,uint32(c)+12)
o=Fn695(m,V,f)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
if o==0{goto j
}
d=0
C= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(C)+16)
ab= *(*int32)(unsafe.Add(a,_consts[24]))
ac=Fn675(m,f,C+20,aa,d,d,o,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
Fn696(m,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
if 0<=ac{b=d
goto a
}
af= *(*int32)(unsafe.Add(a,_consts[23]))
if af!=0{b=d
goto a
}
if l1&268435456!=0{goto k
}
Fn13803(m,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if l1&134217728!=0{goto l
}
*_i32(a,uint32(l0)+8)=2
b=d
goto a
i:Fn13803(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto b
}
if l1&134217728!=0{goto m
}
*_i32(a,uint32(l0)+8)=2
b=g
goto a
c:h=0
i= *(*int32)(unsafe.Add(a,_consts[22]))
if i==h{l=h
goto d
}
j= *_i32(a,uint32(i)+12)
u=int32(*_u8(a,uint32(j)))
if u==1{A=j
goto e
}
v= *_i32(a,uint32(i))
K=int32(*_u8(a,uint32(v)+24))
if K&252==204{goto n
}
k=j
x=u
o:switch x-1{case 0:A=k
goto e
case 1:goto p
default:l=h
}
d:B=l
q: *_i32(a,uint32(c))=B
Fn13880(m,8845130,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
n=0
R= *(*int32)(unsafe.Add(a,_consts[23]))
if R!=0{b=n
goto a
}
if l1&268435456!=0{goto r
}
Fn13803(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if l1&134217728!=0{goto s
}
*_i32(a,uint32(l0)+8)=2
b=n
goto a
f:r= *_i32(a,uint32(e))
F=int32(*_u8(a,uint32(r)+16))
s=r+8
t=F
goto g
b:return 0
e:P= *_i32(a,uint32(A)+8)
l=P+20
goto d
p:y= *_i32(a,uint32(k)+8)
if y!=0{goto t
}
z=8749315
u:B=z
goto q
n:L= *(*int32)(unsafe.Add(a,_consts[25]))
N= *_i32(a,uint32(v)+16)
w= *_i32(a,uint32(L+N<<2))
O=int32(*_u8(a,uint32(w)))
k=w
x=O
goto o
t:z=y+20
goto u
r:Fn13803(m,l0)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
s: *_i32(a,uint32(l0)+8)=1
b=n
goto a
m: *_i32(a,uint32(l0)+8)=1
b=g
goto a
j:p=0
X= *(*int32)(unsafe.Add(a,_consts[23]))
if X!=0{b=p
goto a
}
if l1&268435456!=0{goto v
}
Fn13803(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
if l1&134217728!=0{goto w
}
*_i32(a,uint32(l0)+8)=2
b=p
goto a
v:Fn13803(m,l0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
w: *_i32(a,uint32(l0)+8)=1
b=p
goto a
k:Fn13803(m,l0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
*_i32(a,uint32(l0)+8)=1
b= -1
goto a
l: *_i32(a,uint32(l0)+8)=1
b=d
goto a
}
func Fn2382(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,e,c,p,q,r,s,t,u,b,v,w,x,y,z,A int32
var B,d,C,D,h,E,F,G,H,I,J,i,j,k,l,K int32
var L,N,n,o,f,O,P int32
var Q int64
_=w
g=0
e=m.G0
c=e+ -64
m.G0=c
p= *_i32(a,uint32(l0)+28)
q= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(c)+20)=q
*_i32(a,uint32(e+-32))=e+ -12
*_i32(a,uint32(c)+16)=e+ -4
*_i32(a,uint32(c)+24)=e+ -24
*_i32(a,uint32(c)+28)=e+ -8
r=Fn11538(m,p,8691879,e+-48)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
if r== -1{goto c
}
t= *_i32(a,uint32(c)+60)
u= *_i32(a,uint32(t))
b= *_i32(a,uint32(u-8))
if b==0{goto f
}
y= *_i32(a,uint32(c)+40)
z= *_i32(a,uint32(c)+56)
A= *_i32(a,uint32(c)+52)
B=m.G0
d=B-16
m.G0=d
if b==0{f=g
goto b
}
if A==0{f=g
goto b
}
*_i32(a,uint32(d)+4)=z
*_i32(a,uint32(d))=y
C=Fn13850(m,d+12,0,8615122,d)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
h= *_i32(a,uint32(d)+12)
if h==0{f=g
goto b
}
E=Fn2415(m,b,9291406,4,h,C)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(d)+12)
Fn11415(m,G)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if E==0{f=g
goto b
}
*_i32(a,uint32(b)+144)=0
I=Fn2408(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{f=g
goto b
}
i=b+148
g:j=int32(*_u8(a,uint32(i)))
if 9<uint32((j-48)&255){goto d
}
k=int32(*_u8(a,uint32(b)+149))
if 9<uint32((k-48)&255){goto d
}
l=int32(*_u8(a,uint32(b)+150))
if 9<uint32((l-48)&255){goto d
}
K=int32(*_u8(a,uint32(b)+151))
if K==32{goto h
}
d:L=Fn2408(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto g
}
f=g
b:m.G0=d+16
if f==0{goto i
}
*_i32(a,uint32(l1)+8)=4
Q= *_i64(a,uint32(c)+40)
*_i64(a,uint32(l1))=Q
c:m.G0=c- -64
return
a:return
f:v= *(*int32)(unsafe.Add(a,_consts[27]))
w=Fn11970(m,v,9048492,0)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto c
h:n=j*100+k*10+l-5328
*_i32(a,uint32(b)+144)=n
base.MemoryCopy(m,i,b+152,int32(4092))
o= *_i32(a,uint32(b)+uint32(_consts[28]))
if o!=0{goto j
}
k:f=base.B2i32(n==200)
goto b
j: *_i32(a,uint32(b)+uint32(_consts[28]))=o-4
goto k
i:O=int32(*_u8(a,uint32(b)+148))
if O!=0{goto l
}
e: *_i32(a,uint32(l1)+8)=2
goto c
l: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto e
goto e
}
func Fn2498(m*base.Module,l0 int32,l1 int32){a:=m.M
var d,b,S,x,T,h,U,i,c,V,W,j,X,y,Y,n int32
var o,z,A,B,k,C,l,D,Z,p,aa,ab,ac,q,ad,ae int32
var af,E,ag,r,ah,ai,aj,F,ak,s,al,am,an,G,ao,ap int32
var aq,ar,as,e,H,I,J,K,at,f,t,u,au,L,v,g int32
var N,O,w int32
var av,aw,ax,P,Q,R int64
d=m.G0
b=d+ -64
m.G0=b
S= *_i32(a,uint32(l0)+28)
if S!=4{goto h
}
i=l0+48
c= *(*int32)(unsafe.Add(a,_consts[29]))
V=int32(*_u8(a,uint32(l0)+56))
if V==8{goto i
}
p=c
j:if p==0{goto k
}
ab= *_i32(a,uint32(p)+4)
Fn11503(m,3,1,ab+20,0,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:m.G0=b- -64
return
h:x=4
Fn11502(m,x,x)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
U=m.ExcPending
if U==0{goto b
}
a:return
c:q=l0- -64
ad=int32(*_u8(a,uint32(l0)+72))
if ad==4{goto l
}
ae=Fn11526(m,q,d+-8,2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae!=0{goto e
}
E=0
Fn11503(m,9,2,E,E,q)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
i:if c==0{goto c
}
W= *_i32(a,uint32(i))
j= *_i32(a,uint32(W)+16)
if j==c{goto c
}
X=int32(*_u8(a,uint32(c)+16))
if X&1!=0{goto m
}
B=j
n:k= *_i32(a,uint32(B)+8)
C=base.B2i32(k==c)
if k==c{l=C
goto d
}
if k!=0{B=k
goto n
}
l=C
d:D=l
o:if D!=0{goto c
}
Z= *(*int32)(unsafe.Add(a,_consts[29]))
p=Z
goto j
m:y= *_i32(a,uint32(j)+312)
if y==0{goto p
}
Y= *_i32(a,uint32(j)+328)
n=Y
o=y-1
q:z= *_i32(a,uint32(n))
A=base.B2i32(z==c)
if z==c{l=A
goto d
}
if o!=0{n=n+4
o=o-1
goto q
}
l=A
goto d
p:D=0
goto o
k:Fn11503(m,9,1,0,18,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
e:r=l0+80
ah=int32(*_u8(a,uint32(l0)+88))
if ah==4{goto r
}
ai=Fn11526(m,r,d+-16,3)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto f
}
F=0
Fn11503(m,9,3,F,F,r)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
l:av= *_i64(a,uint32(q))
*_i64(a,uint32(b)+56)=av
goto e
f:s=l0+96
al=int32(*_u8(a,uint32(l0)+104))
if al==4{goto s
}
am=Fn11526(m,s,d+-24,4)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{goto g
}
G=0
Fn11503(m,9,4,G,G,s)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto b
r:aw= *_i64(a,uint32(r))
*_i64(a,uint32(b)+48)=aw
goto f
g:P= *_i64(a,uint32(b)+56)
if 256<=uint64(P){goto t
}
Q= *_i64(a,uint32(b)+48)
if 256<=uint64(Q){goto u
}
R= *_i64(a,uint32(b)+40)
if 256<=uint64(R){goto v
}
as= *_i32(a,uint32(i))
e= *_i32(a,uint32(as-8))
H=base.I32_wrap_i64(P)
I=base.I32_wrap_i64(Q)
J=base.I32_wrap_i64(R)
K=0
at= *_i32(a,uint32(e)+uint32(_consts[30]))
if at==K{goto w
}
w=I<<8+H<<16+J
x:if w<0{goto y
}
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=base.I64_extend_i32_u(w)
goto b
s:ax= *_i64(a,uint32(s))
*_i64(a,uint32(b)+40)=ax
goto g
t: *_i32(a,uint32(b))=255
Fn11511(m,2,9528008,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
u: *_i32(a,uint32(b)+16)=255
Fn11511(m,3,9528008,d+-48)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
v: *_i32(a,uint32(b)+32)=255
Fn11511(m,4,9528008,d+-32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto b
w:f= *_i32(a,uint32(e)+12)
if 0<f{goto z
}
A: *_i32(a,uint32(e)+12)=f+1
v=f
B:g=e+v<<2
*_i32(a,uint32(g+1040))=I
*_i32(a,uint32(g+16))=H
*_i32(a,uint32(g+2064))=J
N=0
*_i32(a,uint32(g)+uint32(_consts[31]))=N
*_i32(a,uint32(g+3088))=N
O=v
C:w=O
goto x
z:t=e+3088
u=K
D:au= *_i32(a,uint32(t))
if au!=0{goto E
}
L=u+1
if f!=L{t=t+4
u=L
goto D
}
if f==256{O= -1
goto C
}
goto A
E:v=u
goto B
y: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn2819(m*base.Module,l0 int32,l1 int32){a:=m.M
var aZ,d,a0,K,a1,n,a2,a3,L,a4,N,O,a5,P,Q,a6 int32
var a7,a8,R,c,a9,C,D,S,ba,s,bb,T,bc,U,V,bd int32
var k,be,bf,i,bg,E,bh,W,t,F,bi,X,bj,bk,Y,u int32
var Z,bl,o,p,aa,bm,G,ab,ac,bn,ad,bo,ae,af,ag,v int32
var ah,w,ai,aj,ak,al,am,an,e,f,ao,ap,aq,ar,as,at int32
var au,av,bp,l,bq,br,j,bs,H,bt,aw,x,I,bu,ax,bv int32
var bw,ay,y,az,bx,q,r,aA,by,J,aB,aC,bz,aD,bA,aE int32
var aF,aG,z,aH,A,aI,aJ,aK,aL,aM,aN,g,h,aO,aP,aQ int32
var aR,aS,aT,aU,aV,bB,bC,bD,bE,b,bF,bG,bH,bI,aW,bJ int32
var bK,bL,B,bM,bN,bO,bP int32
var aX,bQ,bR,bS,bT,bU,bV,bW,bX,bY,bZ,aY,b0,b1,b2,b3 int64
var b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int64
aZ=m.G0
d=aZ-48
m.G0=d
a0= *_i32(a,uint32(l0)+28)
if a0!=1{goto j
}
n=l0+48
a2=Fn2785(m,n,d+44,1,0)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2!=0{goto k
}
L=1
a4= *(*int32)(unsafe.Add(a,_consts[23]))
if a4!=0{C=n
D=L
goto e
}
N=int32(*_u8(a,uint32(n)+8))
if N==10{goto l
}
P=n
Q=N
m:switch Q&255-2{case 0:goto n
case 1:goto o
case 2:goto p
case 3:goto q
case 4:goto r
case 5:goto s
case 6:goto t
case 7:goto u
case 8,9,13,15:goto v
case 10:goto w
case 11:goto x
case 12:goto y
case 14:goto z
case 16:goto A
case 17:goto B
default:R=8793884
}
C:c=R
b: *_i32(a,uint32(d))=c
Fn11510(m,1,8752155,d)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
C=n
D=L
e:S=0
Fn11503(m,1,D,S,S,C)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
f:m.G0=d+48
return
k:s= *_i32(a,uint32(d)+44)
bb= *_i32(a,uint32(s))
if bb==0{goto D
}
T=1
bc= *_i32(a,uint32(s)+8)
if bc==T{goto E
}
U=T
F:V=U
G:if V<0{goto H
}
k= *(*int32)(unsafe.Add(a,_consts[32]))
be= *_i32(a,uint32(k)+24)
bf= *_i32(a,uint32(k)+16)
i=Fn11462(m,(be-int32(uint32(bf^-1)>>30)&1)<<4- -64)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
aX=0
*_i64(a,uint32(i)+8)=aX
*_i64(a,uint32(i))=aX
E=i+16
Fn13598(m,E,k)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
W=0
*_i32(a,uint32(E)+24)=W
t= *_i32(a,uint32(k)+24)
if t==W{goto c
}
F=i+48
bi=int32(*_u8(a,uint32(k)+19))
if bi&2==0{goto g
}
X= *_i32(a,uint32(k)+216)
if X==0{goto g
}
bj= *(*int32)(unsafe.Add(a,_consts[16]))
bk= *_i32(a,uint32(bj+X))
Y=bk
I:u= *_i32(a,uint32(Y))
Z=u+t<<4
bl=int32(*_u8(a,uint32(k)))
if bl!=1{goto J
}
ag=t&3
if ag!=0{goto K
}
am=F
an=u
L:if uint32((t-1)&268435455)<3{goto c
}
e=am
f=an
M:bS= *_i64(a,uint32(f)+8)
*_i64(a,uint32(e)+8)=bS
bT= *_i64(a,uint32(f))
*_i64(a,uint32(e))=bT
ao=24
bU= *_i64(a,uint32(f+ao))
*_i64(a,uint32(e+ao))=bU
ap=16
bV= *_i64(a,uint32(f+ap))
*_i64(a,uint32(e+ap))=bV
aq=40
bW= *_i64(a,uint32(f+aq))
*_i64(a,uint32(e+aq))=bW
ar=32
bX= *_i64(a,uint32(f+ar))
*_i64(a,uint32(e+ar))=bX
as=48
bY= *_i64(a,uint32(f+as))
*_i64(a,uint32(e+as))=bY
at=56
bZ= *_i64(a,uint32(f+at))
*_i64(a,uint32(e+at))=bZ
au= -64
av=f-au
if av!=Z{e=e-au
f=av
goto M
}
c:Fn14160(m,i)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i32(a,uint32(d)+32)=776
*_i32(a,uint32(d)+24)=E
l= *(*int32)(unsafe.Add(a,_consts[32]))
bq= *_i32(a,uint32(l)+24)
br= *_i32(a,uint32(l)+16)
j=Fn11462(m,(bq-int32(uint32(br^-1)>>30)&1)<<4- -64)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
aY=0
*_i64(a,uint32(j)+8)=aY
*_i64(a,uint32(j))=aY
H=j+16
Fn13598(m,H,l)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
aw=0
*_i32(a,uint32(H)+24)=aw
x= *_i32(a,uint32(l)+24)
if x==aw{goto d
}
I=j+48
bu=int32(*_u8(a,uint32(l)+19))
if bu&2==0{goto h
}
ax= *_i32(a,uint32(l)+216)
if ax==0{goto h
}
bv= *(*int32)(unsafe.Add(a,_consts[16]))
bw= *_i32(a,uint32(bv+ax))
ay=bw
N:y= *_i32(a,uint32(ay))
az=y+x<<4
bx=int32(*_u8(a,uint32(l)))
if bx!=1{goto O
}
aG=x&3
if aG!=0{goto P
}
aM=I
aN=y
Q:if uint32((x-1)&268435455)<3{goto d
}
g=aM
h=aN
R:b2= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g)+8)=b2
b3= *_i64(a,uint32(h))
*_i64(a,uint32(g))=b3
aO=24
b4= *_i64(a,uint32(h+aO))
*_i64(a,uint32(g+aO))=b4
aP=16
b5= *_i64(a,uint32(h+aP))
*_i64(a,uint32(g+aP))=b5
aQ=40
b6= *_i64(a,uint32(h+aQ))
*_i64(a,uint32(g+aQ))=b6
aR=32
b7= *_i64(a,uint32(h+aR))
*_i64(a,uint32(g+aR))=b7
aS=48
b8= *_i64(a,uint32(h+aS))
*_i64(a,uint32(g+aS))=b8
aT=56
b9= *_i64(a,uint32(h+aT))
*_i64(a,uint32(g+aT))=b9
aU= -64
aV=h-aU
if aV!=az{g=g-aU
h=aV
goto R
}
d:Fn14160(m,j)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
*_i32(a,uint32(d)+16)=776
*_i32(a,uint32(d)+8)=H
bC=Fn13259(m,d+24,d+8)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=bC
bE=m.G0
b=bE-32
m.G0=b
bF= *_i32(a,uint32(s)+8)
if bF!=1{goto S
}
Fn14149(m,9743272)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:K=1
Fn11502(m,K,K)
a=m.M
a1=m.ExcPending
if a1==0{C=0
D=0
goto e
}
a:return
A:R=8787396
goto C
o:c=8879606
goto b
n:c=8905609
goto b
v:base.Wasm_trap_unreachable()
for{}
B:c=8524527
goto b
z:c=9023364
goto b
y:c=9017202
goto b
s:c=8423666
goto b
x:c=8952703
goto b
w:c=8952984
goto b
u:c=8987399
goto b
r:c=8850815
goto b
q:c=8524692
goto b
p:c=8482294
goto b
t:a6= *_i32(a,uint32(P))
a7= *_i32(a,uint32(a6)+16)
a8= *_i32(a,uint32(a7)+4)
c=a8+20
goto b
l:O= *_i32(a,uint32(n))
a5=int32(*_u8(a,uint32(O)+16))
P=O+8
Q=a5
goto m
D:V=0
goto G
E:U= -1
goto F
H:Fn11511(m,1,9434711,0)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto f
g:Y=k+32
goto I
J:o=F
p=u
T:aa=4
bm= *_i32(a,uint32(p+aa))
G= *_i32(a,uint32(p))
ab=8
ac= *_i32(a,uint32(p+ab))
*_i32(a,uint32(o+ab))=ac
*_i32(a,uint32(o+aa))=bm
*_i32(a,uint32(o))=G
if ac&65280!=0{goto U
}
V:ad=12
bo= *_i32(a,uint32(p+ad))
*_i32(a,uint32(o+ad))=bo
ae=16
af=p+ae
if af!=Z{o=o+ae
p=af
goto T
}
goto c
U:bn= *_i32(a,uint32(G))
*_i32(a,uint32(G))=bn+1
goto V
K:v=F
ah=ag
w=u
W:bQ= *_i64(a,uint32(w)+8)
*_i64(a,uint32(v)+8)=bQ
bR= *_i64(a,uint32(w))
*_i64(a,uint32(v))=bR
ai=16
aj=v+ai
ak=w+ai
al=ah-1
if al!=0{v=aj
ah=al
w=ak
goto W
}
am=aj
an=ak
goto L
h:ay=l+32
goto N
O:q=I
r=y
X:aA=4
by= *_i32(a,uint32(r+aA))
J= *_i32(a,uint32(r))
aB=8
aC= *_i32(a,uint32(r+aB))
*_i32(a,uint32(q+aB))=aC
*_i32(a,uint32(q+aA))=by
*_i32(a,uint32(q))=J
if aC&65280!=0{goto Y
}
Z:aD=12
bA= *_i32(a,uint32(r+aD))
*_i32(a,uint32(q+aD))=bA
aE=16
aF=r+aE
if aF!=az{q=q+aE
r=aF
goto X
}
goto d
Y:bz= *_i32(a,uint32(J))
*_i32(a,uint32(J))=bz+1
goto Z
P:z=I
aH=aG
A=y
aa:b0= *_i64(a,uint32(A)+8)
*_i64(a,uint32(z)+8)=b0
b1= *_i64(a,uint32(A))
*_i64(a,uint32(z))=b1
aI=16
aJ=z+aI
aK=A+aI
aL=aH-1
if aL!=0{z=aJ
aH=aL
A=aK
goto aa
}
aM=aJ
aN=aK
goto Q
ab:Fn14149(m,9722699)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
S:Fn14153(m,b+16,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
Fn14192(m,b+16,s)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI= *_i32(a,uint32(b)+16)
if bI<38347922{goto ac
}
i:Fn14151(m)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ad:Fn14157(m,b,s,b)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
B=b+16
ca= *_i64(a,uint32(i)+8)
cb= *_i64(a,uint32(B)+8)
*_i64(a,uint32(i)+8)=cb
cc= *_i64(a,uint32(i))
cd= *_i64(a,uint32(B))
*_i64(a,uint32(i))=cd
*_i64(a,uint32(B))=cc
*_i64(a,uint32(B)+8)=ca
ce= *_i64(a,uint32(j)+8)
cf= *_i64(a,uint32(b)+8)
*_i64(a,uint32(j)+8)=cf
cg= *_i64(a,uint32(j))
ch= *_i64(a,uint32(b))
*_i64(a,uint32(j))=ch
*_i64(a,uint32(b))=cg
*_i64(a,uint32(b)+8)=ce
Fn31597(m,b+16)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
Fn31597(m,b)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
m.G0=b+32
goto f
ac:aW=Fn31622(m,b+16,b)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
if aW==0{goto ad
}
if aW== -2{goto ab
}
goto i
goto i
}
func Fn3064(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,q,r,O,i,j,s,P,t,u,k,Q,v,w,R int32
var S,x,T,U,y,z,V,W,A,l,B,X,C,f,D,n int32
var Y,E,F,G,H,e,Z,aa,ab,ac,g,I,J,ad,h,ae int32
var af,o,K,L,p,ag,N,ah,ai,d int32
c=m.G0
b=c+ -64
m.G0=b
q=int32(*_u8(a,uint32(l2)+8))
if q==12{goto e
}
i=l2
j=q
f:if j&255==10{goto g
}
t=i
u=j
h:k=Fn11437(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if k!=0{goto i
}
Fn13870(m,2,8997848,0)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d=1
b:m.G0=b- -64
return d
e:r= *_i32(a,uint32(l2))
O=int32(*_u8(a,uint32(r)+8))
i=r
j=O
goto f
g:s= *_i32(a,uint32(i))
P=int32(*_u8(a,uint32(s)+16))
t=s+8
u=P
goto h
a:return 0
i:v=0
*_i32(a,uint32(b)+48)=v
*_i64(a,uint32(b)+8)=137438953472
*_i32(a,uint32(b)+4)=k
w=base.B2i32(uint32((u-9)&255)<254)
*_u8(a,uint32(b)+16)=uint8(w)
if w==v{goto j
}
y=k
z=0
k: *_u8(a,uint32(b)+17)=uint8(z)
*_i32(a,uint32(y))=33554432
*_i32(a,uint32(b)+8)=4
V=Fn3073(m,c+-60,t)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{goto l
}
m:g=1
I=int32(*_u8(a,uint32(b)+16))
J= *_i32(a,uint32(b)+4)
if J!=0{goto n
}
if I&1!=0{d=g
goto b
}
h=g
c:Fn3083(m,c+-44)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn3086(m,c+-32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
o= *_i32(a,uint32(b)+52)
if o==0{d=h
goto b
}
K= *_i32(a,uint32(b)+56)
if K!=0{goto o
}
d:Fn11415(m,o)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=h
goto b
j:Fn3082(m,c+-44)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn3085(m,c+-32)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
x=0
*_i32(a,uint32(b)+44)=x
*_i32(a,uint32(b)+60)=x
*_i64(a,uint32(b)+52)=0
T=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
U= *_i32(a,uint32(b)+4)
y=U
z=T
goto k
l:A= *_i32(a,uint32(b)+8)
l=A+1
B= *_i32(a,uint32(b)+12)
if uint32(l)<uint32(B){goto p
}
C=B
q:f=C<<1
if uint32(f)<=uint32(l){C=f
goto q
}
*_i32(a,uint32(b)+12)=f
D= *_i32(a,uint32(b)+4)
n=Fn11463(m,D,f)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(b)+4)=n
if n==0{goto r
}
E= *_i32(a,uint32(b)+8)
F=E+1
G=n
H=E
s: *_i32(a,uint32(b)+8)=F
e=0
*_u8(a,uint32(G+H))=uint8(e)
Z= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0))=Z
aa= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l1))=aa-1
*_i32(a,uint32(b)+4)=e
ab=int32(*_u8(a,uint32(b)+16))
if ab==e{h=e
goto c
}
d=e
goto b
r:Fn11415(m,D)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto m
p:X= *_i32(a,uint32(b)+4)
F=l
G=X
H=A
goto s
n:Fn11415(m,J)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if I&1==0{h=g
goto c
}
d=g
goto b
o:L=K
p=o
t:Fn13803(m,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
N=L-1
if N!=0{L=N
p=p+16
goto t
}
goto d
goto d
}
func Fn3124(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,d,t,u,f,v,g,w,x,y,z,A,B,C int32
var h,D,E,F,i,G,j,H,k,I,l,e,J,b,K,L int32
var N,O,P,n,Q,o,R,S,T,p,c int32
var U,V,W,X,Y,Z int64
q=m.G0
r=m.G4
if q-r<65536{goto d
}
s=m.G0
d=s-16
m.G0=d
*_i32(a,uint32(d)+12)=0
t=int32(*_u8(a,uint32(l0)+8))
if t!=8{goto e
}
g= *_i32(a,uint32(l0))
w= *_i32(a,uint32(g)+20)
x= *_i32(a,uint32(w)+72)
y=m.T0[x].(func(*base.Module,int32,int32,int32)int32)(m,g,l1,6)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if y== -1{goto f
}
if l1==0{goto g
}
j= *_i32(a,uint32(l1))
H= *_i32(a,uint32(j)+16)
k=Fn3089(m,j+20,H,d+12)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
l= *_i32(a,uint32(d)+12)
if 0<l{goto h
}
P=int32(*_u8(a,uint32(l1)+9))
if P==0{goto c
}
n= *_i32(a,uint32(l1))
Q= *_i32(a,uint32(n))
o=Q-1
*_i32(a,uint32(n))=o
if o!=0{goto c
}
R= *_i32(a,uint32(l1))
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
c: *_i32(a,uint32(l1))=k
T= *_i32(a,uint32(k)+4)
if T&64!=0{goto i
}
p=262
j: *_i32(a,uint32(l1)+8)=p
c=l1
a:m.G0=d+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:u=int32(*_u8(a,uint32(l0)+9))
if u!=0{f= *_i32(a,uint32(l0))
v= *_i32(a,uint32(f))
*_i32(a,uint32(f))=v+1
c=l0
goto a
}
c=l0
goto a
b:return 0
f:Fn13803(m,l1)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
B= *(*int32)(unsafe.Add(a,_consts[23]))
if B!=0{goto k
}
C=int32(*_u8(a,uint32(l0)+9))
if C==0{goto l
}
h= *_i32(a,uint32(l0))
D= *_i32(a,uint32(h))
*_i32(a,uint32(h))=D+1
c=l0
goto a
k:c=0
goto a
l:c=l0
goto a
g:E= *(*int32)(unsafe.Add(a,_consts[23]))
if E!=0{goto m
}
F=int32(*_u8(a,uint32(l0)+9))
if F==0{goto n
}
i= *_i32(a,uint32(l0))
G= *_i32(a,uint32(i))
*_i32(a,uint32(i))=G+1
c=l0
goto a
m:c=0
goto a
n:c=l0
goto a
h:e= *(*int32)(unsafe.Add(a,_consts[34]))
Fn3096(m,e)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(e)+4)=l
b=Fn11442(m)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
*_i64(a,uint32(b))=94489280513
L=0
*_u8(a,uint32(b)+71)=uint8(L)
U= *(*int64)(unsafe.Add(a,_consts[35]))
*_i64(a,uint32(b)+20)=U
V= *(*int64)(unsafe.Add(a,_consts[36]))
*_i64(a,uint32(b)+28)=V
W= *(*int64)(unsafe.Add(a,_consts[37]))
*_i64(a,uint32(b)+36)=W
X= *(*int64)(unsafe.Add(a,_consts[38]))
*_i64(a,uint32(b)+44)=X
Y= *(*int64)(unsafe.Add(a,_consts[39]))
*_i64(a,uint32(b)+52)=Y
Z= *(*int64)(unsafe.Add(a,_consts[40]))
*_i64(a,uint32(b)+60)=Z
N= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(b)+67)=N
*_i32(a,uint32(b)+16)=51
*_i64(a,uint32(b)+8)=0
*_i32(a,uint32(e))=b
Fn13803(m,l1)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(l1)+8)=1
c=0
goto a
i:p=6
goto j
}
func Fn4297(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,b,h,v,n,w,x,y,z,A,B,C,D,E,F,G int32
var H,o,I,J,K,p,L,d,i,g,j,N,q,r,s,k int32
var l,O,P,Q,t,R,S,T,U,c int32
var e,f int64
u=m.G0
b=u-48
m.G0=b
h= *_i32(a,uint32(l1)+40)
v=int32(*_u8(a,uint32(l1)+44))
if v&1!=0{goto f
}
switch h-2{case 0:goto g
case 1:goto d
case 2:goto h
case 3:goto i
default:}
switch h-97{case 0:goto j
default:case 4:goto k
}
d:f=0
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+16)=f
*_i64(a,uint32(b)+8)=f
*_i64(a,uint32(b))=f
*_i32(a,uint32(b)+40)=97
t=Fn4268(m,l0,b,2)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if t==0{goto l
}
*_i32(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+48)=3191
U= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(U)+128)=t
c=0
a:m.G0=b+48
return c
f:switch h-97{case 0,4:goto m
case 1,2,3:goto e
default:}
if 2<=uint32(h-31){goto e
}
m:e=0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b)+8)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(b)+40)=97
n=Fn4268(m,l0,b,2)
a=m.M
w=m.ExcPending
if w!=0{goto b
}
if n==0{goto n
}
*_i32(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+48)=3191
z= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(z)+128)=n
c=0
goto a
e:Fn4265(m,l0,l1,9)
a=m.M
A=m.ExcPending
if A==0{c=1
goto a
}
b:return 0
n: *_i32(a,uint32(l0)+60)=2
x= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(x)+8)=0
y= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(y)+144)=3
c=1
goto a
g:d= *_i32(a,uint32(l1)+16)
i= *_i32(a,uint32(l1)+20)
if uint32(i)<=uint32(d){goto o
}
g=d
j=d
p:N=int32(*_u8(a,uint32(g)))
q=N-9
if 23<uint32(q){goto q
}
if int32(1)<<(uint(q)%32)&8388627==0{goto r
}
r=1
s=g+r
if s!=i{g=s
j=j+r
goto p
}
k=i
l=i
c: *_i32(a,uint32(l1)+16)=l
O= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=O+(k-d)
*_i32(a,uint32(l0)+60)=0
P= *_i32(a,uint32(l1)+16)
Q= *_i32(a,uint32(l1)+20)
if P!=Q{goto d
}
c=1
goto a
j:o=Fn4268(m,l0,l1,2)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if o==0{goto s
}
*_i32(a,uint32(l0)+60)=0
*_i32(a,uint32(l0)+48)=3191
p=1
*_u8(a,uint32(l0)+44)=uint8(p)
L= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(L)+128)=o
c=p
goto a
k:G=Fn4303(m,l0,l1)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
c=G
goto a
i:Fn4265(m,l0,l1,8)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
c=1
goto a
h:B=Fn4274(m,l0,l1,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if B==0{*_i32(a,uint32(l0)+60)=2
D= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(D)+8)=0
E= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(E)+144)=3
c=1
goto a
}
c=1
goto a
s: *_i32(a,uint32(l0)+60)=2
J= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(J)+8)=0
K= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(K)+144)=3
c=1
goto a
o:k=d
l=d
goto c
q:k=j
l=g
goto c
r:k=j
l=g
goto c
l: *_i32(a,uint32(l0)+60)=2
S= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(S)+8)=0
T= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(T)+144)=3
c=1
goto a
}
func Fn4576(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{d:=m.M
var k,s,h,l,e,g,n,o,c,t,u,p,f,q,v,w int32
var x,y,b,a,i,r,j int32
k= *(*int32)(unsafe.Add(d,uint32(l0)))
s= *(*int32)(unsafe.Add(d,uint32(l1)))
h=k+s
if s==0{goto b
}
if l3==0{goto b
}
l=l2
e=k
g:g=e+1
n=int32(*(*uint8)(unsafe.Add(d,uint32(e))))
o=base.I32_extend8_s(n)
if 0<=o{b=n
a=g
goto a
}
if 93<uint32((o+95)&255){goto c
}
if uint32(h)<=uint32(g){goto c
}
c=e+2
t=int32(*(*uint8)(unsafe.Add(d,uint32(e)+1)))
if 93<uint32((t+95)&255){goto h
}
u=n*94+t
p=u-15295
f=u-15134
if uint32(f)<=298{goto i
}
if uint32(f-1289)<=93{q=f<<1+22653982
goto d
}
if 7968<uint32(f){goto j
}
e:q=p<<1+22573120
d:v=int32(*(*uint16)(unsafe.Add(d,uint32(q))))
if v!=0{b=v
a=c
goto a
}
k:b= -1
a=c
a: *(*int32)(unsafe.Add(d,uint32(l)))=b
i=l+4
if uint32(h)<=uint32(a){r=i
j=a
goto f
}
if uint32(i)<uint32(l2+l3<<2){l=i
e=a
goto g
}
r=i
j=a
f: *(*int32)(unsafe.Add(d,uint32(l0)))=j
*(*int32)(unsafe.Add(d,uint32(l1)))=h-j
return(r-l2)>>2
b:r=l2
j=k
goto f
c:w= -1
if o!= -114{b=w
a=g
goto a
}
if uint32(h)<=uint32(g){b=w
a=g
goto a
}
x=int32(*(*uint8)(unsafe.Add(d,uint32(e)+1)))
if 63<=uint32((x+95)&255){goto l
}
y=x+65216
m:b=y
a=e+2
goto a
h:b= -1
a=c
goto a
j:if 375<uint32(f-8433){goto k
}
q=f<<1+22640222
goto d
i:switch p-31{case 0:b=65340
a=c
goto a
case 1:goto n
case 2:goto o
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto e
case 29:goto p
case 49:goto q
case 50:goto r
default:}
if p!=137{goto e
}
b=65506
a=c
goto a
r:b=65505
a=c
goto a
q:b=65504
a=c
goto a
p:b=65293
a=c
goto a
o:b=8741
a=c
goto a
n:b=65374
a=c
goto a
l:y= -1
goto m
}
func Fn4701(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var k,l,n,x,y,z,A,B,C,q,ac,ad,D,E,r,s int32
var t,F,d,b,e,c,G,ae,H,I,J,K,L,N,u,af int32
var ag,O,P,Q,f,R,S,ah,ai,aj,v,o,p,T,U,V int32
var W,X,Y,w,ak,al,Z,aa,g,h,ab,i,j int32
k=l1<<1
l= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(l-n)<uint32(k){goto d
}
r=l
s=n
e:if l1==0{i=r
j=s
goto a
}
t=l0
F=l1
d=r
b=s
e=k+2
f:c= *_i32(a,uint32(t))
if uint32(c)<=65535{goto g
}
if uint32(c)<=1114111{goto h
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=b
Fn4757(m,c,3499,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
v=e-4
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(v)<=uint32(o-p){g=o
h=p
goto c
}
T= *_i32(a,uint32(l2)+24)
U=1
V=o-T-20
W=int32(uint32(V)>>(uint(U)%32))
if uint32(v)<uint32(W){goto i
}
X=v
j:Y=X+V
w=Fn11479(m,T,U,Y,21)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
if w==0{i=o
j=p
goto a
}
al= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=w
Z=20
aa=w+Z
g=aa+Y
h=aa+(p-al)-Z
c:ab=F-1
if ab!=0{t=t+4
F=ab
d=g
b=h
e=e-2
goto f
}
i=g
j=h
a: *_i32(a,uint32(l2)+4)=i
*_i32(a,uint32(l2))=j
return
d:x= *_i32(a,uint32(l2)+24)
y=1
z=l-x-20
A=int32(uint32(z)>>(uint(y)%32))
if uint32(k)<uint32(A){goto k
}
B=k
l:C=B+z
q=Fn11479(m,x,y,C,21)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
if q==0{i=l
j=n
goto a
}
ad= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
D=20
E=q+D
r=C+E
s=E+(n-ad)-D
goto e
k:B=A
goto l
b:return
g:G=8
ae=c<<(uint(G)%32)|int32(uint32(c&65280)>>(uint(G)%32))
*_u16(a,uint32(b))=uint16(ae)
g=d
h=b+2
goto c
h:if uint32(d-b)<uint32(e){goto m
}
Q=d
f=b
n: *_u8(a,uint32(f)+3)=uint8(c)
R=int32(uint32(c)>>10)+16320
*_u8(a,uint32(f)+1)=uint8(R)
S=8
ah=int32(uint32(c)>>(uint(S)%32))&3|220
*_u8(a,uint32(f)+2)=uint8(ah)
ai=int32(uint32(R)>>(uint(S)%32))|216
*_u8(a,uint32(f))=uint8(ai)
g=Q
h=f+4
goto c
m:H= *_i32(a,uint32(l2)+24)
I=1
J=d-H-20
K=int32(uint32(J)>>(uint(I)%32))
if uint32(e)<uint32(K){goto o
}
L=e
p:N=L+J
u=Fn11479(m,H,I,N,21)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
if u==0{i=d
j=b
goto a
}
ag= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
O=20
P=u+O
Q=P+N
f=b-ag+P-O
goto n
o:L=K
goto p
i:X=W
goto j
}
func Fn5005(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,v,w,b,x,y,z,f,A,B,C,d,e,D,E,F int32
var G,H,I,J,c,g,K,h,L,N,i,O,P,j,Q,k int32
var l,R,S,T,U,V,n,W,X,Y,Z,o,aa,ab,ac,ad int32
var p,ae,af,ag,ah,q,ai,aj,ak,al,am int32
var r,s,t int64
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
b=w-80
m.G0=b
x= *_i32(a,uint32(l0)+28)
y=int32(*_u8(a,uint32(l0)+24))
z= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(b)+36)=z
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b+48
*_i32(a,uint32(b)+44)=b- -64
if y==8{goto f
}
f=0
g:A=Fn11539(m,x,f,8796769,b+32)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if A== -1{goto b
}
C= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(C))
e= *_i32(a,uint32(d-8))
if e==0{goto h
}
G= *_i32(a,uint32(e)+8)
if uint32(G)<=1{goto i
}
r= *_i64(a,uint32(b)+48)
if uint64(r)<=1{goto j
}
P=int32(*_u8(a,uint32(l0)+24))
if P==8{goto k
}
j=2
l:Fn11511(m,j,9296133,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=b+80
return
e:base.Wasm_trap_unreachable()
for{}
f:f=l0+16
goto g
a:return
h:D= *_i32(a,uint32(d)+16)
E= *_i32(a,uint32(D)+4)
*_i32(a,uint32(b))=E
Fn13876(m,0,9048228,b)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:H= *_i32(a,uint32(d)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b)+16)=I
Fn13876(m,0,9022407,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
c:l= *_i32(a,uint32(c))
R= *_i32(a,uint32(l)+4)
S= *_i32(a,uint32(R)+124)
T=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,l,g,k)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==1{goto m
}
*_i32(a,uint32(l1)+8)=3
goto b
n: *_u8(a,uint32(b)+60)=uint8(s)
k=b+60
goto c
j:c= *_i32(a,uint32(e))
g=base.I32_wrap_i64(r)
if g!=1{goto o
}
t= *_i64(a,uint32(b)+64)
if 2<=uint64(t){goto p
}
*_u32(a,uint32(b)+60)=uint32(t)
k=b+60
goto c
o:s= *_i64(a,uint32(b)+64)
if uint64(s)<2{goto n
}
K=int32(*_u8(a,uint32(l0)+24))
if K==8{goto q
}
h=3
r:Fn11511(m,h,9273482,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto b
q:h=2
goto r
p:N=int32(*_u8(a,uint32(l0)+24))
if N==8{goto s
}
i=3
t:Fn11511(m,i,9296215,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
s:i=2
goto t
k:j=1
goto l
m:V=int32(*(*uint8)(unsafe.Add(a,_consts[43])))
if V&1==0{goto d
}
n= *_i32(a,uint32(c))
W= *_i32(a,uint32(n)+4)
X= *_i32(a,uint32(W)+108)
Y=m.T0[X].(func(*base.Module,int32)int32)(m,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto d
}
o= *_i32(a,uint32(c))
aa= *_i32(a,uint32(o)+4)
ab= *_i32(a,uint32(aa)+116)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,o)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
p= *_i32(a,uint32(c))
ae= *_i32(a,uint32(p)+4)
af= *_i32(a,uint32(ae)+108)
ag=m.T0[af].(func(*base.Module,int32)int32)(m,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
q= *_i32(a,uint32(c))
ai= *_i32(a,uint32(q)+4)
aj= *_i32(a,uint32(ai)+112)
ak=m.T0[aj].(func(*base.Module,int32)int32)(m,q)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn5089(m,ac,ag,ak)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5126(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,t,u,b,v,w,x,y,z,d,e,A,B,C,D,E int32
var F,G,c,g,H,I,J,K,h,i,L,N,j,O,P,k int32
var Q,R,S,T,U,l,V,W,X,Y,Z,n,aa,ab,ac,ad int32
var ae,o,af,ag,ah,ai,aj,ak,p,al,am,an,ao,ap,f,aq int32
var ar int32
var q,r int64
s=m.G0
t=m.G4
if s-t<65536{goto f
}
u=m.G0
b=u-80
m.G0=b
*_i64(a,uint32(b)+64)=0
v= *_i32(a,uint32(l0)+28)
w= *(*int32)(unsafe.Add(a,_consts[44]))
*_i32(a,uint32(b)+52)=w
*_i32(a,uint32(b)+56)=b- -64
*_i32(a,uint32(b)+48)=b+76
x=Fn11538(m,v,8784391,b+48)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{goto b
}
z= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(z))
e= *_i32(a,uint32(d-8))
if e==0{goto g
}
D= *_i32(a,uint32(e)+8)
if uint32(D)<=1{goto h
}
c= *_i32(a,uint32(e))
g= *_i32(a,uint32(c))
if g==0{goto i
}
q= *_i64(a,uint32(b)+64)
if uint64(q)<=1{goto j
}
Fn11511(m,2,9190955,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b:m.G0=b+80
return
f:base.Wasm_trap_unreachable()
for{}
a:return
g:A= *_i32(a,uint32(d)+16)
B= *_i32(a,uint32(A)+4)
*_i32(a,uint32(b))=B
Fn13876(m,0,9048228,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
h:E= *_i32(a,uint32(d)+16)
F= *_i32(a,uint32(E)+4)
*_i32(a,uint32(b)+16)=F
Fn13876(m,0,9022407,b+16)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
i:H= *_i32(a,uint32(d)+16)
I= *_i32(a,uint32(H)+4)
*_i32(a,uint32(b)+32)=I
Fn13876(m,0,9022407,b+32)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
c:i= *_i32(a,uint32(g))
L= *_i32(a,uint32(i)+864)
N= *_i32(a,uint32(L+h))
j=m.T0[N].(func(*base.Module,int32)int32)(m,i)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r= *(*int64)(unsafe.Add(a,_consts[43]))
if j==0{goto k
}
if r&4!=0{goto l
}
d:f=Fn11470(m,1,12)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(f)+8)=2
*_i32(a,uint32(f))=j
ar= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(ar-8))=f
goto b
m:h=24
goto c
j:if base.I32_wrap_i64(q)-1!=0{h=28
goto c
}
goto m
k:if r&1==0{goto e
}
P= *_i32(a,uint32(c))
k= *_i32(a,uint32(P))
Q= *_i32(a,uint32(k)+864)
R= *_i32(a,uint32(Q)+68)
S=m.T0[R].(func(*base.Module,int32)int32)(m,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto e
}
U= *_i32(a,uint32(c))
l= *_i32(a,uint32(U))
V= *_i32(a,uint32(l)+864)
W= *_i32(a,uint32(V)+76)
X=m.T0[W].(func(*base.Module,int32)int32)(m,l)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c))
n= *_i32(a,uint32(Z))
aa= *_i32(a,uint32(n)+864)
ab= *_i32(a,uint32(aa)+68)
ac=m.T0[ab].(func(*base.Module,int32)int32)(m,n)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(c))
o= *_i32(a,uint32(ae))
af= *_i32(a,uint32(o)+864)
ag= *_i32(a,uint32(af)+72)
ah=m.T0[ag].(func(*base.Module,int32)int32)(m,o)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn5089(m,X,ac,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
l:ak= *_i32(a,uint32(c))
p= *_i32(a,uint32(ak))
al= *_i32(a,uint32(p)+864)
am= *_i32(a,uint32(al)+136)
an=m.T0[am].(func(*base.Module,int32)int32)(m,p)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn5090(m,8404477,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto d
goto d
}
func Fn5322(m*base.Module,l0 int32){a:=m.M
var aH,aI,aJ,b,aK,T,aL,U,aM,V,z,p,aN,W,aO,X int32
var aP,Y,A,q,aQ,r,s,Z,B,aR,C,aa,D,E,aS,ab int32
var aT,ac,l,c,n,aU,ad,ae,af,F,f,G,g,H,aV,aW int32
var I,ag,ah,ai,t,u,aX,aY,aZ,aj,ak,J,h,K,i,L int32
var a0,a1,N,al,am,an,v,w,a2,a3,a4,a5,ao,a6,ap,a7 int32
var aq,d,ar,as,a8,a9,O,at,ba,bb,au,av,bc,bd,o,aw int32
var ax,ay,P,j,Q,k,R,be,bf,S,az,aA,aB,x,y,bg int32
var bh,bi,e,bj,bk,bl,aC,aD,aE,bm,bn,aF,aG,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx int32
var by,bz int64
_,_=bq,bu
aH=m.G0
aI=m.G4
if aH-aI<65536{goto j
}
aJ=m.G0
b=aJ-192
m.G0=b
aK= *(*int32)(unsafe.Add(a,_consts[45]))
T=Fn13251(m,aK,8400270,14)
a=m.M
if T!=0{goto k
}
z=0
l:if z!=0{goto m
}
p=0
n:aN= *(*int32)(unsafe.Add(a,_consts[45]))
W=Fn13251(m,aN,8968013,12)
a=m.M
if W!=0{goto o
}
A=0
p:if A!=0{goto q
}
q=0
r:Fn9005(m)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
r=9317794
s=0
Fn37763(m)
a=m.M
Z=Fn37989(m,r,61)
a=m.M
if r==Z{goto s
}
B=Z-r
aR=int32(*_u8(a,uint32(B)+uint32(_consts[46])))
if aR!=0{l=s
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[47]))
if C==0{l=s
goto c
}
aa= *_i32(a,uint32(C))
if aa==0{l=s
goto c
}
D=aa
E=C+4
t:aS=Fn38000(m,r,D,B)
a=m.M
if aS==0{goto u
}
v:ac= *_i32(a,uint32(E))
if ac!=0{D=ac
E=E+4
goto t
}
l=s
c:c=l
w:if c!=0{goto x
}
a5= *(*int32)(unsafe.Add(a,_consts[45]))
ao=Fn13251(m,a5,9066081,12)
a=m.M
if ao==0{goto y
}
a6= *_i32(a,uint32(ao))
ap= *_i32(a,uint32(20+a6))
a7= *(*int32)(unsafe.Add(a,_consts[48]))
if ap!=0{goto z
}
aq=a7
A:d=aq
B:if d==0{goto C
}
ar= *_i32(a,uint32(d)+16)
if ar==4{goto D
}
O=ar
E:if O==3{goto F
}
au=O
G:if au!=2{goto i
}
av=2
bc=Fn13678(m,d+20,av,8746113,av)
a=m.M
if bc!=0{goto i
}
o=1
d:if o!=0{goto e
}
e=9065922
b: *_i32(a,uint32(b)+116)=e
*_i32(a,uint32(b)+112)=8466868
Fn9006(m,2,b+112)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+100)=8438474
*_i32(a,uint32(b)+96)=8742271
Fn9007(m,2,b+96)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
if p!=0{goto H
}
I:aC= *(*int32)(unsafe.Add(a,_consts[49]))
if aC!=0{goto J
}
aD=8696961
K:aE=aD
L: *_i32(a,uint32(b)+84)=aE
*_i32(a,uint32(b)+80)=8400270
Fn9007(m,2,b+80)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if q!=0{goto M
}
aG=8926596
N: *_i32(a,uint32(b)+68)=aG
*_i32(a,uint32(b)+64)=8968013
Fn9007(m,2,b- -64)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
by=Fn13411(m,8401976,19)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*_i64(a,uint32(b)+48)=by
bq=Fn11088(m,b+128,64,8583328,b+48)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
*_i32(a,uint32(b)+32)=8401976
*_i32(a,uint32(b)+36)=b+128
Fn9007(m,2,b+32)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bz=Fn13411(m,8592103,18)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
*_i64(a,uint32(b)+16)=bz
bu=Fn11088(m,b+128,64,9012999,b+16)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
*_i32(a,uint32(b))=8592103
*_i32(a,uint32(b)+4)=b+128
Fn9007(m,2,b)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn9008(m)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
m.G0=b+192
return
j:base.Wasm_trap_unreachable()
for{}
k:aL= *_i32(a,uint32(T))
U= *_i32(a,uint32(aL+20))
aM= *(*int32)(unsafe.Add(a,_consts[48]))
if U!=0{goto O
}
V=aM
P:z=V
goto l
O:V=U
goto P
m:p=z+20
goto n
o:aO= *_i32(a,uint32(W))
X= *_i32(a,uint32(aO+20))
aP= *(*int32)(unsafe.Add(a,_consts[48]))
if X!=0{goto Q
}
Y=aP
R:A=Y
goto p
Q:Y=X
goto R
q:q=A+20
goto r
a:return
e:e=9067000
goto b
S:aw=8746113
ax=int32(*_u8(a,uint32(c)))
if ax!=0{goto T
}
aB=aw
U:x=aB
y=0
f:bg=Fn37838(m,y)
a=m.M
bh=int32(*_u8(a,uint32(x)))
bi=Fn37838(m,bh)
a=m.M
if bg-bi!=0{e=n
goto b
}
goto e
s:c=0
goto w
V:l=ab+1
goto c
u:ab=D+B
aT=int32(*_u8(a,uint32(ab)))
if aT==61{goto V
}
goto v
x:n=9065922
aU=Fn37997(m,c)
a=m.M
switch aU-1{case 0:goto W
case 1:goto S
case 2:default:e=n
goto b
}
ae=8866974
af=int32(*_u8(a,uint32(c)))
if af!=0{goto X
}
ai=ae
Y:t=ai
u=0
g:aX=Fn37838(m,u)
a=m.M
aY=int32(*_u8(a,uint32(t)))
aZ=Fn37838(m,aY)
a=m.M
if aX-aZ==0{e=n
goto b
}
aj=8578816
ak=int32(*_u8(a,uint32(c)))
if ak!=0{goto Z
}
an=aj
aa:v=an
w=0
h:a2=Fn37838(m,w)
a=m.M
a3=int32(*_u8(a,uint32(v)))
a4=Fn37838(m,a3)
a=m.M
if a2-a4==0{goto e
}
e=n
goto b
W:ad=int32(*_u8(a,uint32(c)))
if base.B2i32(ad==49)|base.B2i32(ad==121)!=0{goto e
}
e=n
goto b
X:F=c+1
f=ae
G=2
g=af
ab:H=int32(*_u8(a,uint32(f)))
if H==0{t=f
u=g
goto g
}
if G==0{t=f
u=g
goto g
}
if g!=H{goto ac
}
ad:I=1
ag=f+I
ah=int32(*_u8(a,uint32(F)))
if ah!=0{F=F+I
f=ag
G=G-I
g=ah
goto ab
}
ai=ag
goto Y
ac:aV=Fn37838(m,g)
a=m.M
aW=Fn37838(m,H)
a=m.M
if aV!=aW{t=f
u=g
goto g
}
goto ad
Z:J=c+1
h=aj
K=2
i=ak
ae:L=int32(*_u8(a,uint32(h)))
if L==0{v=h
w=i
goto h
}
if K==0{v=h
w=i
goto h
}
if i!=L{goto af
}
ag:N=1
al=h+N
am=int32(*_u8(a,uint32(J)))
if am!=0{J=J+N
h=al
K=K-N
i=am
goto ae
}
an=al
goto aa
af:a0=Fn37838(m,i)
a=m.M
a1=Fn37838(m,L)
a=m.M
if a0!=a1{v=h
w=i
goto h
}
goto ag
y:d=0
goto B
z:aq=ap
goto A
C:o=0
goto d
D:as=4
a8=Fn13678(m,d+20,as,8879606,as)
a=m.M
if a8!=0{a9= *_i32(a,uint32(d)+16)
O=a9
goto E
}
o=1
goto d
i:bd=Fn37968(m,d+20)
a=m.M
o=base.B2i32(bd!=0)
goto d
F:at=3
ba=Fn13678(m,d+20,at,8578816,at)
a=m.M
if ba!=0{bb= *_i32(a,uint32(d)+16)
au=bb
goto G
}
o=1
goto d
T:ay=1
P=c+ay
j=aw
Q=ay
k=ax
ah:R=int32(*_u8(a,uint32(j)))
if R==0{x=j
y=k
goto f
}
if Q==0{x=j
y=k
goto f
}
if k!=R{goto ai
}
aj:S=1
az=j+S
aA=int32(*_u8(a,uint32(P)))
if aA!=0{P=P+S
j=az
Q=Q-S
k=aA
goto ah
}
aB=az
goto U
ai:be=Fn37838(m,k)
a=m.M
bf=Fn37838(m,R)
a=m.M
if be!=bf{x=j
y=k
goto f
}
goto aj
H:bl=int32(*_u8(a,uint32(p)))
if bl!=0{aE=p
goto L
}
goto I
J:aD=aC+20
goto K
M:bn=int32(*_u8(a,uint32(q)))
if bn!=0{goto ak
}
aF=8926596
al:aG=aF
goto N
ak:aF=q
goto al
}
func Fn5660(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var s,k,O,P,t,Q,R,u,S,f,T,g,b,U,V,h int32
var W,v,X,l,n,w,x,y,i,z,j,A,Y,o,Z,aa int32
var ab,p,ac,ad,B,ae,af,C,ag,D,E,ah,F,G,H,ai int32
var aj,q,r,I,J,ak,al,K,am,an,ao,c,L,ap,d,e int32
var aq,N,ar int32
s= *_i32(a,uint32(l0)+28)
switch s{case 0:goto h
case 1:goto i
default:}
if uint32(s)<3{goto j
}
h:u=2
Fn11502(m,u,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=0
Fn11503(m,1,f,f,f,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return
d:if c==0{goto k
}
d=Fn37997(m,c)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
N=e+20
if d!=0{goto l
}
m: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
ar=0
*_u8(a,uint32(d+N))=uint8(ar)
Fn38023(m,c)
a=m.M
return
n:an=Fn36683(m,r,I,J)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
c=an
goto d
o:K=0
Fn13876(m,K,8505735,K)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
e:I=q+20
J= *_i32(a,uint32(q)+16)
if l2==0{goto n
}
ak=Fn36681(m,r,I,J)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
c=ak
goto d
f:G= *(*int32)(unsafe.Add(a,_consts[50]))
H=0
Fn10898(m,H,8192,9042920,H)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if G==0{goto o
}
aj= *_i32(a,uint32(G-16))
q=F
r=aj
goto e
j:g=l0+48
b= *(*int32)(unsafe.Add(a,_consts[51]))
U=int32(*_u8(a,uint32(l0)+56))
if U==8{goto p
}
o=b
q:if o==0{goto r
}
aa= *_i32(a,uint32(o)+4)
Fn11503(m,3,1,aa+20,0,g)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
i:k=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto s
}
t=Fn11520(m,k,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if t!=0{F=t
goto f
}
Fn11503(m,9,1,0,4,k)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return
s:P= *_i32(a,uint32(k))
F=P
goto f
a:return
b:p=l0- -64
ac=int32(*_u8(a,uint32(l0)+72))
if ac==6{goto t
}
B=Fn11520(m,p,2)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if B!=0{C=B
goto g
}
Fn11503(m,9,2,0,4,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
p:if b==0{goto b
}
V= *_i32(a,uint32(g))
h= *_i32(a,uint32(V)+16)
if h==b{goto b
}
W=int32(*_u8(a,uint32(b)+16))
if W&1!=0{goto u
}
y=h
v:i= *_i32(a,uint32(y)+8)
z=base.B2i32(i==b)
if i==b{j=z
goto c
}
if i!=0{y=i
goto v
}
j=z
c:A=j
w:if A!=0{goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[51]))
o=Y
goto q
u:v= *_i32(a,uint32(h)+312)
if v==0{goto x
}
X= *_i32(a,uint32(h)+328)
l=X
n=v-1
y:w= *_i32(a,uint32(l))
x=base.B2i32(w==b)
if w==b{j=x
goto c
}
if n!=0{l=l+4
n=n-1
goto y
}
j=x
goto c
x:A=0
goto w
r:Fn11503(m,9,1,0,18,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return
g:ag= *_i32(a,uint32(g))
D= *_i32(a,uint32(ag-16))
if D!=0{q=C
r=D
goto e
}
E=0
Fn13876(m,E,9048978,E)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
return
t:ad= *_i32(a,uint32(p))
C=ad
goto g
k:L=0
Fn10898(m,L,2,8925670,L)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
return
l:base.MemoryCopy(m,N,c,d)
goto m
}
func Fn6419(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var f,aj,b,ak,al,am,D,n,E,an,F,g,e,G,h,ao int32
var ap,i,H,o,aq,j,I,J,K,p,q,L,ar,N,as,O int32
var r,P,s,at,au,av,Q,R,S,t,u,T,aw,U,ax,V int32
var v,W,w,ay,az,X,aA,Y,Z,x,y,aa,aB,ab,aC,ac int32
var z,ad,A,c,d,ae,k,B,af,ag,C,l,ah,aD,aE,aF int32
var aG,aH,aI,aJ,aK,ai int32
var aL,aM int64
f=0
aj=m.G0
b=aj-48
m.G0=b
*_i32(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=0
*_i32(a,uint32(b)+20)=f
ak= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=b+44
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b)+8)=b+20
al=Fn11538(m,ak,9140591,b)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if al!= -1{goto g
}
ai= -1
h:m.G0=b+48
return ai
b:return 0
g:D= *_i32(a,uint32(b)+20)
if D==0{k=f
B=f
goto c
}
n= *_i32(a,uint32(D))
E= *_i32(a,uint32(n)+20)
if E==0{k=f
B=f
goto c
}
an= *_i32(a,uint32(n)+16)
F=0
g=f
e=f
G=E
h=an
i:ao=int32(*_u8(a,uint32(n)+8))
if ao&4!=0{goto j
}
ap= *_i32(a,uint32(h)+24)
i=ap
H=h+32
k:o=int32(*_u8(a,uint32(h)+8))
if o==0{c=g
d=e
goto a
}
if i!=0{goto l
}
if o!=6{c=g
d=e
goto a
}
X= *_i32(a,uint32(h))
aA= *_i32(a,uint32(X)+16)
if aA!=10{c=g
d=e
goto a
}
Y=X+20
Z=9215985
if Y==Z{goto m
}
x=Y
y=Z
aa=10
n:aB=int32(*_u8(a,uint32(x)))
ab=int32(*_u8(a,uint32(aB)+uint32(_consts[52])))
aC=int32(*_u8(a,uint32(y)))
ac=int32(*_u8(a,uint32(aC)+uint32(_consts[52])))
if ab==ac{goto o
}
A=ab-ac
d:c=g
d=base.B2i32(A==0)|e
a:ae=G-1
if ae!=0{F=i
g=c
e=d
G=ae
h=H
goto i
}
k=c
B=d
c:af=1
if k!=0{goto p
}
ag=af
q:C=B&1
if C!=0{goto r
}
l=k
s:if l!=0{goto t
}
ah=af
u:Fn6483(m,b+24,ah+C,9312538,10)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
aE= *_i32(a,uint32(b)+44)
aF= *_i32(a,uint32(b)+40)
Fn6525(m,b+24,aE,aF,l1,l4)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if l!=0{goto v
}
w:if C!=0{goto x
}
y:aJ= *_i32(a,uint32(b)+24)
*_i32(a,uint32(l2))=aJ
aK= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l3))=aK
ai=0
goto h
j:i=F
H=h+16
goto k
l:if o==10{goto z
}
j=h
A:I= *_i32(a,uint32(i)+16)
if I==5{goto B
}
Q=I
C:if Q!=10{c=g
d=e
goto a
}
R=i+20
S=8579779
if R==S{goto D
}
t=R
u=S
T=10
E:aw=int32(*_u8(a,uint32(t)))
U=int32(*_u8(a,uint32(aw)+uint32(_consts[52])))
ax=int32(*_u8(a,uint32(u)))
V=int32(*_u8(a,uint32(ax)+uint32(_consts[52])))
if U==V{goto F
}
w=U-V
e:if w!=0{c=g
d=e
goto a
}
ay=Fn13668(m,j)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
c=g
d=ay
goto a
z:aq= *_i32(a,uint32(h))
j=aq+8
goto A
B:J=i+20
K=8478461
if J==K{goto G
}
p=J
q=K
L=5
H:ar=int32(*_u8(a,uint32(p)))
N=int32(*_u8(a,uint32(ar)+uint32(_consts[52])))
as=int32(*_u8(a,uint32(q)))
O=int32(*_u8(a,uint32(as)+uint32(_consts[52])))
if N==O{goto I
}
s=N-O
f:if s==0{goto J
}
av= *_i32(a,uint32(i)+16)
Q=av
goto C
G:s=0
goto f
K:s=0
goto f
I:r=1
P=L-r
if P!=0{p=p+r
q=q+r
L=P
goto H
}
goto K
J:at=int32(*_u8(a,uint32(j)+8))
if at==4{goto L
}
aM=Fn13641(m,j,0)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
c=base.I32_wrap_i64(aM)
d=e
goto a
L:aL= *_i64(a,uint32(j))
c=base.I32_wrap_i64(aL)
d=e
goto a
D:w=0
goto e
M:w=0
goto e
F:v=1
W=T-v
if W!=0{t=t+v
u=u+v
T=W
goto E
}
goto M
m:A=0
goto d
N:A=0
goto d
o:z=1
ad=aa-z
if ad!=0{x=x+z
y=y+z
aa=ad
goto n
}
goto N
p:ag=k
goto q
r:l=ag
goto s
t:ah=2
goto u
v:Fn6521(m,b+24,base.I64_extend_i32_s(l))
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
*_i32(a,uint32(l5))= -559038242
goto w
x:Fn6484(m,b+24,9215985,10)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
*_i32(a,uint32(l5))= -559038241
goto y
}
func Fn7030(m*base.Module,l0 float64,l1 float64,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var n,J,f,o,b,K,p,L,q,N,O,d,r,s,t,P int32
var u,v,w,Q,x,g,R,S,T,U,V,y,z,A,W,B int32
var X,C,D,h,e,E,Y,Z,c,F,aa,ab,ac,j,G,H int32
var I,ad,ae,i,k,l,af int32
n=0
J=m.G0
f=J-16
m.G0=f
if base.F64_gt(l0,float64(2.147483647e+09))!=0{goto f
}
if base.F64_gt(l1,float64(2.147483647e+09))!=0{goto g
}
o= *_i32(a,uint32(l2)+24)
if o==0{goto h
}
b=Fn11440(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
p=0
Fn13253(m,b,o,p,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
q= *_i32(a,uint32(l2)+20)
if q!=0{goto i
}
j:z= *_i32(a,uint32(b)+24)
if z!=0{goto k
}
I=n
l:Fn13313(m,b)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn11459(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
i=I
m:if l4==0{l=i
goto c
}
if i!=0{l=i
goto c
}
k=9037370
d: *_i32(a,uint32(l4))=k
e:l=0
c:m.G0=f+16
return l
n:Fn13872(m,1,8829994,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:if l4==0{goto e
}
k=8453500
goto d
g:if l4==0{goto e
}
k=8453516
goto d
h:i=n
goto m
a:return 0
i:N= *_i32(a,uint32(l2)+8)
O= *_i32(a,uint32(l2)+16)
d=O
r=q
o:s=int32(*_u8(a,uint32(d+8)))
switch s{case 0:goto b
default:u=s
v=d
case 10:goto p
}
q:if u&255!=6{goto r
}
x= *_i32(a,uint32(v))
g=x+20
R=Fn37997(m,g)
a=m.M
S=Fn37984(m,g,58,R+1)
a=m.M
if S==0{goto s
}
U= *_i32(a,uint32(x)+16)
Fn13299(m,b,g,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b:y=r-1
if y!=0{d=d+(32-N<<2&16)
r=y
goto o
}
goto j
p:t= *_i32(a,uint32(d))
P=int32(*_u8(a,uint32(t)+16))
u=P
v=t+8
goto q
r:w=0
Fn10898(m,w,2,8422350,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
s: *_i32(a,uint32(f))=g
Fn10898(m,0,2,8851535,f)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto b
k:A=Fn11470(m,z,4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
B= *_i32(a,uint32(b)+20)
if B==0{goto t
}
X= *_i32(a,uint32(b)+16)
C=0
D=C
h=C
e=X
E=B
u:Y=int32(*_u8(a,uint32(b)+8))
if Y&4!=0{goto v
}
Z= *_i32(a,uint32(e)+24)
c=Z
F=e+32
w:aa=int32(*_u8(a,uint32(e)+8))
if aa!=0{goto x
}
j=h
y:G=E-1
if G!=0{D=c
h=j
e=F
E=G
goto u
}
H=j
z: *_i32(a,uint32(l3))=H
I=A
goto l
t:H=0
goto z
v:c=D
F=e+16
goto w
x:if c==0{goto n
}
ab=int32(*_u8(a,uint32(c)+4))
if ab&64==0{goto A
}
B: *_i32(a,uint32(A+h<<2))=c
j=h+1
goto y
A:ac= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ac+1
goto B
}
func Fn7496(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,h,i,b,j,k,l,n,o,p,c,q,r,d,e,s int32
var t,u,f,v,w,x,y int32
g=m.G0
h=m.G4
if g-h<65536{goto b
}
i=m.G0
b=i-400
m.G0=b
j= *(*int32)(unsafe.Add(a,_consts[53]))
k= *(*int32)(unsafe.Add(a,_consts[54]))
l= *(*int32)(unsafe.Add(a,_consts[55]))
base.MemoryFill(m,b+24,int32(0),int32(376))
n= *(*int32)(unsafe.Add(a,_consts[56]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,8492953,16,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
*_i32(a,uint32(b)+384)=23378768
*_i32(a,uint32(b)+304)=23768808
*_i32(a,uint32(b)+28)=o
c=Fn11597(m,b+24,0,536870912)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*_i32(a,uint32(b)+8)=l
*_i32(a,uint32(b)+4)=k
*_i32(a,uint32(b))=j
Fn11598(m,c,3,b)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[57]))=c
*_i32(a,uint32(c)+292)=5687
*_i32(a,uint32(c)+296)=5688
d=27997416
*_i32(a,uint32(c)+280)=d
base.MemoryCopy(m,d,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[58]))=5689
*(*int32)(unsafe.Add(a,_consts[59]))=5690
*(*int32)(unsafe.Add(a,_consts[60]))=5691
*(*int32)(unsafe.Add(a,_consts[61]))=5692
*(*int32)(unsafe.Add(a,_consts[62]))=5693
*(*int32)(unsafe.Add(a,_consts[63]))=5694
*(*int32)(unsafe.Add(a,_consts[64]))=5695
*(*int32)(unsafe.Add(a,_consts[65]))=5696
*(*int32)(unsafe.Add(a,_consts[66]))=5697
*(*int32)(unsafe.Add(a,_consts[67]))=5698
*(*int32)(unsafe.Add(a,_consts[68]))=5699
*(*int32)(unsafe.Add(a,_consts[69]))=5700
*(*int32)(unsafe.Add(a,_consts[70]))=5701
*(*int32)(unsafe.Add(a,_consts[71]))=72
*(*int32)(unsafe.Add(a,_consts[72]))=5702
*(*int32)(unsafe.Add(a,_consts[73]))=5703
*(*int32)(unsafe.Add(a,_consts[74]))=5704
e=0
*(*int32)(unsafe.Add(a,_consts[75]))=e
base.MemoryFill(m,b+24,e,int32(376))
s= *(*int32)(unsafe.Add(a,_consts[56]))
t=m.T0[s].(func(*base.Module,int32,int32,int32)int32)(m,8642007,17,1)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
f=0
*_i32(a,uint32(b)+384)=f
*_i32(a,uint32(b)+304)=23768808
*_i32(a,uint32(b)+28)=t
v=Fn11597(m,b+24,c,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[76]))=v
x= *(*int32)(unsafe.Add(a,_consts[57]))
Fn441(m,x,5705)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
m.G0=b+400
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn7628(m*base.Module,l0 int32){a:=m.M
var b,s,t,u,v,w,N,O,x,P,Q,c,R,S,T,y int32
var U,d,z,V,e,A,W,f,B,X,g,C,Y,h,D,Z int32
var i,E,aa,j,F,ab,k,G,ac,l,H,ad,n,o,I,ae int32
var p,q,J,af,r,K,ag,ah,ai,aj,L int32
b= *_i32(a,uint32(l0))
s= *_i32(a,uint32(b)+8)
if s!=0{goto c
}
d:t= *_i32(a,uint32(b)+12)
if t!=0{goto e
}
f:u= *_i32(a,uint32(b)+36)
if u!=0{goto g
}
h:v= *_i32(a,uint32(b)+40)
if v!=0{goto i
}
j:w= *_i32(a,uint32(b)+16)
if w!=0{goto k
}
l:x= *_i32(a,uint32(b)+20)
if x!=0{goto m
}
n:c= *_i32(a,uint32(b)+32)
if c!=0{goto o
}
p:d= *_i32(a,uint32(b)+24)
if d!=0{goto q
}
r:Fn38023(m,b)
a=m.M
return
c:Fn38023(m,s)
a=m.M
goto d
e:Fn38023(m,t)
a=m.M
goto f
g:Fn38023(m,u)
a=m.M
goto h
i:Fn38023(m,v)
a=m.M
goto j
k:Fn13313(m,w)
a=m.M
N=m.ExcPending
if N==0{O= *_i32(a,uint32(b)+16)
Fn38023(m,O)
a=m.M
goto l
}
a:return
m:Fn13313(m,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+20)
Fn38023(m,Q)
a=m.M
goto n
o:R= *_i32(a,uint32(c))
switch R-1{case 0,1,2:goto s
case 3:goto t
default:}
u:Fn38023(m,c)
a=m.M
goto p
b:U= *_i32(a,uint32(y))
Fn38023(m,U)
a=m.M
goto u
t:y=c+12
goto b
s:S= *_i32(a,uint32(c)+12)
Fn13313(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
y=c+12
goto b
q:z= *_i32(a,uint32(d)+4)
if z!=0{goto v
}
e=d
w:A= *_i32(a,uint32(e)+8)
if A!=0{goto x
}
f=e
y:B= *_i32(a,uint32(f)+12)
if B!=0{goto z
}
g=f
A:C= *_i32(a,uint32(g)+16)
if C!=0{goto B
}
h=g
C:D= *_i32(a,uint32(h)+20)
if D!=0{goto D
}
i=h
E:E= *_i32(a,uint32(i)+24)
if E!=0{goto F
}
j=i
G:F= *_i32(a,uint32(j)+28)
if F!=0{goto H
}
k=j
I:G= *_i32(a,uint32(k)+32)
if G!=0{goto J
}
l=k
K:H= *_i32(a,uint32(l)+36)
if H!=0{goto L
}
n=l
M:o= *_i32(a,uint32(n)+40)
if o!=0{goto N
}
p=n
O:q= *_i32(a,uint32(p)+44)
if q!=0{goto P
}
r=p
Q:K= *_i32(a,uint32(r))
if K!=0{goto R
}
L=r
S:Fn38023(m,L)
a=m.M
goto r
v:Fn38023(m,z)
a=m.M
V= *_i32(a,uint32(b)+24)
e=V
goto w
x:Fn38023(m,A)
a=m.M
W= *_i32(a,uint32(b)+24)
f=W
goto y
z:Fn38023(m,B)
a=m.M
X= *_i32(a,uint32(b)+24)
g=X
goto A
B:Fn38023(m,C)
a=m.M
Y= *_i32(a,uint32(b)+24)
h=Y
goto C
D:Fn38023(m,D)
a=m.M
Z= *_i32(a,uint32(b)+24)
i=Z
goto E
F:Fn38023(m,E)
a=m.M
aa= *_i32(a,uint32(b)+24)
j=aa
goto G
H:Fn38023(m,F)
a=m.M
ab= *_i32(a,uint32(b)+24)
k=ab
goto I
J:Fn38023(m,G)
a=m.M
ac= *_i32(a,uint32(b)+24)
l=ac
goto K
L:Fn38023(m,H)
a=m.M
ad= *_i32(a,uint32(b)+24)
n=ad
goto M
N:I= *_i32(a,uint32(o))
if I!=0{goto T
}
U:Fn38023(m,o)
a=m.M
ae= *_i32(a,uint32(b)+24)
p=ae
goto O
T:Fn38023(m,I)
a=m.M
goto U
P:J= *_i32(a,uint32(q))
if J!=0{goto V
}
W:Fn38023(m,q)
a=m.M
af= *_i32(a,uint32(b)+24)
r=af
goto Q
V:Fn38023(m,J)
a=m.M
goto W
R:Fn13313(m,K)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+24)
ai= *_i32(a,uint32(ah))
Fn38023(m,ai)
a=m.M
aj= *_i32(a,uint32(b)+24)
L=aj
goto S
}
func Fn7900(m*base.Module,l0 int32,l1 int32){a:=m.M
var Z,c,aa,ab,ac,ad,ae,af,ag,ah,r,ai,aj,ak,d,al int32
var f,am,y,z,b,an,ao,A,ap,aq,B,s,g,ar,C,D int32
var l,t,E,h,u,F,as,at,G,au,H,I,v,i,av,J int32
var K,n,w,L,j,x,N,aw,ax,O,ay,P,az,aA,aB,aC int32
var aD,k,e,aE,o,aF,aG,aH,Q,R,aI,aJ,aK,aL,aM,aN int32
var aO int32
var S,p,T,U,aP,V,q,W,X,aQ,Y,aR,aS,aT,aU int64
_,_,_,_=aj,ap,az,aL
Z=m.G0
c=Z-32
m.G0=c
aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+12)=c+16
*_i32(a,uint32(c)+8)=c+24
*_i32(a,uint32(c)+4)=c+20
*_i32(a,uint32(c))=c+28
ab=Fn11538(m,aa,8549570,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab== -1{goto c
}
af= *_i32(a,uint32(c)+16)
if af!=32{goto d
}
r= *_i32(a,uint32(c)+20)
if uint32(r+73)<=48{goto e
}
d=Fn11462(m,(r+76)&-8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(d)+16)=r+48
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
f=d+20
am= *_i32(a,uint32(c)+28)
S=int64(*_u32(a,uint32(c)+20))
y= *_i32(a,uint32(c)+24)
z=m.G0
b=(z-512)& -64
m.G0=b
if uint64(S)<4294967280{goto f
}
Fn37036(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
b:m.G0=c+32
return
a:return
c:ad= *(*int32)(unsafe.Add(a,_consts[23]))
Fn7880(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto b
d:ag= *(*int32)(unsafe.Add(a,_consts[77]))
Fn11514(m,ag,2,8838859,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
e:ai= *(*int32)(unsafe.Add(a,_consts[77]))
aj=Fn11970(m,ai,8435638,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
g:if R!=0{goto h
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
aN= *_i32(a,uint32(c)+20)
aO=0
*_u8(a,uint32(f+aN+48))=uint8(aO)
goto b
f:an=Fn36892(m,b- -64,b+32)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto i
}
R= -1
j:m.G0=z
goto g
i:A=0
ap=Fn36905(m,b+128,A,A,24)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
B=b+128
s=b+224
g=b+480
ar= *_i32(a,uint32(g))
C=B- -64
D=b+200
l=b- -64
p=32
t=ar
k:E=s+t
h=256-t
T=base.I64_extend_i32_u(h)
if uint64(p)<=uint64(T){goto l
}
if h!=0{goto m
}
n:at= *_i32(a,uint32(g))
*_i32(a,uint32(g))=at+h
U= *_i64(a,uint32(C))
*_i64(a,uint32(C))=U+128
aP= *_i64(a,uint32(D))
*_i64(a,uint32(D))=aP+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(U)))
Fn36902(m,B,s)
a=m.M
G=128
base.MemoryCopy(m,s,b+352,G)
au= *_i32(a,uint32(g))
H=au-G
*_i32(a,uint32(g))=H
V=p-T
if V!=0{l=l+h
p=V
t=H
goto k
}
o:I=b+128
v=b+224
i=b+480
av= *_i32(a,uint32(i))
J=I- -64
K=b+200
n=y
q=32
w=av
p:L=v+w
j=256-w
W=base.I64_extend_i32_u(j)
if uint64(q)<=uint64(W){goto q
}
if j!=0{goto r
}
s:ax= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ax+j
X= *_i64(a,uint32(J))
*_i64(a,uint32(J))=X+128
aQ= *_i64(a,uint32(K))
*_i64(a,uint32(K))=aQ+base.I64_extend_i32_u(base.B2i32(18446744073709551487<uint64(X)))
Fn36902(m,I,v)
a=m.M
O=128
base.MemoryCopy(m,v,b+352,O)
ay= *_i32(a,uint32(i))
P=ay-O
*_i32(a,uint32(i))=P
Y=q-W
if Y!=0{n=n+j
q=Y
w=P
goto p
}
t:az=Fn36907(m,b+128,b+96,24)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
aB=Fn36890(m,d+52,am,S,b+96,y,b+32)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aR= *_i64(a,uint32(b)+88)
*_i64(a,uint32(f)+24)=aR
aS= *_i64(a,uint32(b)+80)
*_i64(a,uint32(f)+16)=aS
aT= *_i64(a,uint32(b)+72)
*_i64(a,uint32(f)+8)=aT
aU= *_i64(a,uint32(b)+64)
*_i64(a,uint32(f))=aU
aD=m.G0
k=aD-16
*_i32(a,uint32(k)+12)=b+32
e=0
u:aE= *_i32(a,uint32(k)+12)
o=0
*_u8(a,uint32(aE+e))=uint8(o)
aF= *_i32(a,uint32(k)+12)
*_u8(a,uint32(aF+e+1))=uint8(o)
aG= *_i32(a,uint32(k)+12)
*_u8(a,uint32(aG+e+2))=uint8(o)
aH= *_i32(a,uint32(k)+12)
*_u8(a,uint32(aH+e+3))=uint8(o)
Q=e+4
if 32!=Q{e=Q
goto u
}
R=aB
goto j
l:u=base.I32_wrap_i64(p)
if u!=0{goto v
}
w:F=b+480
as= *_i32(a,uint32(F))
*_i32(a,uint32(F))=as+u
goto o
v:base.MemoryCopy(m,E,l,u)
goto w
m:base.MemoryCopy(m,E,l,h)
goto n
q:x=base.I32_wrap_i64(q)
if x!=0{goto x
}
y:N=b+480
aw= *_i32(a,uint32(N))
*_i32(a,uint32(N))=aw+x
goto t
x:base.MemoryCopy(m,L,n,x)
goto y
r:base.MemoryCopy(m,L,n,j)
goto s
h:Fn11415(m,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK= *(*int32)(unsafe.Add(a,_consts[77]))
aL=Fn11970(m,aK,8647430,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
goto b
}
func Fn7956(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,z,b,A,B,C,D,E,F,G,H,I,h,J,K,L int32
var N,e,o,p,i,j,k,q,r,s,c,t,u,v,O,w int32
var P,Q,R,S,T,f,d,U,l,x,y int32
var g int64
_=R
n=0
z=m.G0
b=z-48
m.G0=b
A= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+40
*_i32(a,uint32(b))=b+44
B=Fn11538(m,A,8785246,b)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B== -1{goto c
}
g= *_i64(a,uint32(b)+24)
if g<=0{goto d
}
if 4294967296<=uint64(g){goto e
}
h= *_i32(a,uint32(b)+40)
if uint64(base.I64_extend_i32_u(h))<uint64(g){goto f
}
L= *_i32(a,uint32(b)+44)
N=m.G0
e=N-16
*_i32(a,uint32(e)+12)=0
o=base.I32_wrap_i64(g)
if uint32(o-1)<uint32(h){goto g
}
w= -1
h:if w==0{goto i
}
j:Q= *(*int32)(unsafe.Add(a,_consts[77]))
R=Fn11970(m,Q,8859210,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
b:m.G0=b+48
return
a:return
c:D= *(*int32)(unsafe.Add(a,_consts[23]))
Fn7880(m,D)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
d:F= *(*int32)(unsafe.Add(a,_consts[77]))
Fn11514(m,F,2,9435437,0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto b
e:H= *(*int32)(unsafe.Add(a,_consts[77]))
Fn11514(m,H,2,8959646,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
f:J= *(*int32)(unsafe.Add(a,_consts[77]))
Fn11514(m,J,1,8871754,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto b
k:T= *_i32(a,uint32(b)+44)
f= *_i32(a,uint32(b)+40)
d=Fn11462(m,(f+28)&-8)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
l=d+20
if f!=0{goto l
}
m:x=0
*_u8(a,uint32(f+l))=uint8(x)
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=d
y= *_i32(a,uint32(b)+36)
*_i32(a,uint32(d)+16)=y
*_u8(a,uint32(y+l))=uint8(x)
goto b
g:p=h-1
i=L+p
j=0
k=n
q=n
n:r= *_i32(a,uint32(e)+12)
s=int32(*_u8(a,uint32(i)))
c=1
t=int32(uint32((s^128-c)&((r-c)&(j-c)))>>8)&c
*_i32(a,uint32(e)+12)=r|(0-t)&k
u=q|t
v=k+c
if o!=v{i=i-c
j=j|s
k=v
q=u
goto n
}
O= *_i32(a,uint32(e)+12)
*_i32(a,uint32(b+36))=p-O
w=u-1
goto h
i:P= *_i32(a,uint32(b)+36)
if 0<=P{goto k
}
goto j
l:base.MemoryCopy(m,l,T,f)
goto m
}
func Fn8245(m*base.Module,l0 int32,l1 int32){a:=m.M
var A,b,B,C,D,s,t,e,E,F,j,c,G,k,l,H int32
var u,I,J,d,K,g,L,v,h,w,i,f,n,o,N,x int32
var O,p,P int32
var q,y,z,r int64
A=m.G0
b=A-32
m.G0=b
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+16
C=Fn11538(m,B,8391719,b)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
q= *_i64(a,uint32(b)+16)
if 0<=q{goto d
}
e:E= *(*int32)(unsafe.Add(a,_consts[78]))
Fn11514(m,E,1,8961243,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:m.G0=b+32
return
a:return
f:if q==y{goto g
}
d=Fn11436(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
g= *_i32(a,uint32(t))
L= *_i32(a,uint32(s-12))
v=L<<1&4
h= *_i32(a,uint32(g+v))
z= *_i64(a,uint32(b)+16)
if z<=0{f=h
goto c
}
if h==0{f=h
goto c
}
w=h
r=1
h:i= *_i32(a,uint32(w+(v^4)))
if i==0{f=i
goto c
}
if r<z{w=i
r=r+1
goto h
}
f=i
c:n= *_i32(a,uint32(b)+28)
o= *_i32(a,uint32(n))
N= *_i32(a,uint32(n)+4)
x= *_i32(a,uint32(n)+8)
*_i32(a,uint32(d)+16)=x
*_i32(a,uint32(d)+12)=N
*_i32(a,uint32(d)+8)=o
if x&65280!=0{goto i
}
j: *_i32(a,uint32(d)+20)=1
*_i32(a,uint32(d)+4)=f
p= *_i32(a,uint32(f))
*_i32(a,uint32(d))=p
if p==0{goto k
}
*_i32(a,uint32(p)+4)=d
l: *_i32(a,uint32(f))=d
P= *_i32(a,uint32(g)+8)
*_i32(a,uint32(g)+8)=P+1
goto b
d:s= *_i32(a,uint32(l0)+16)
t=s-24
e= *_i32(a,uint32(t))
y=int64(*_i32(a,uint32(e)+8))
if q<=y{goto f
}
goto e
g:j= *_i32(a,uint32(b)+28)
c=Fn11436(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+4)=0
k= *_i32(a,uint32(e)+4)
*_i32(a,uint32(c))=k
l= *_i32(a,uint32(j))
H= *_i32(a,uint32(j)+4)
u= *_i32(a,uint32(j)+8)
*_i32(a,uint32(c)+16)=u
*_i32(a,uint32(c)+12)=H
*_i32(a,uint32(c)+8)=l
if u&65280!=0{goto m
}
n: *_i32(a,uint32(c)+20)=1
if k!=0{goto o
}
*_i32(a,uint32(e))=c
p: *_i32(a,uint32(e)+4)=c
J= *_i32(a,uint32(e)+8)
*_i32(a,uint32(e)+8)=J+1
goto b
m:I= *_i32(a,uint32(l))
*_i32(a,uint32(l))=I+1
goto n
o: *_i32(a,uint32(k)+4)=c
goto p
i:O= *_i32(a,uint32(o))
*_i32(a,uint32(o))=O+1
goto j
k: *_i32(a,uint32(g))=d
goto l
}
func Fn8469(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,V,b,W,B,X,Y,Z,aa,ab,ac,d,t,ad,C,u int32
var D,i,j,E,ae,af,F,v,G,w,k,H,ag,ah,I,ai int32
var J,aj,K,L,l,ak,N,x,n,O,al,c,am,y,an,P int32
var ao,ap,aq,Q,ar,R,o,z,as,p,q,r,S,at,au,av int32
var aw,ax,e,ay,az,aA,aB,aC,aD,aE,aF,f,aG,aH,aI,T int32
var aJ,g int32
var U,aK,aL,A,aM,s,aN,aO,aP,aQ int64
_=aK
h=0
V=m.G0
b=V-32
m.G0=b
W= *(*int32)(unsafe.Add(a,_consts[79]))
if W!=0{goto m
}
Y=int32(*_u8(a,uint32(l0)+72))
if Y&2==0{goto n
}
ab=Fn8471(m,b,l0,l1)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab== -1{g=h
goto b
}
d= *_i32(a,uint32(b)+8)
if d!=0{goto o
}
s= *_i64(a,uint32(b))
H=0
ag=int32(*_u8(a,uint32(l0)+8))
if ag&4!=0{goto p
}
J= *_i32(a,uint32(l0)+16)
aj= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(J+(aj|base.I32_wrap_i64(s))<<2))
if K== -1{x=H
goto c
}
L=K
q:l=L+J
aO= *_i64(a,uint32(l)+16)
if aO!=s{goto e
}
ak= *_i32(a,uint32(l)+24)
if ak!=0{goto e
}
n=l
f:if n!=0{O=n
goto g
}
c=0
h:if c!=0{goto r
}
Q=1
ar= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=ar+Q
if l2==0{p=Q
q=h
r=h
goto i
}
R= *_i32(a,uint32(l2)+4)
o= *_i32(a,uint32(l2))
z= *_i32(a,uint32(l2)+8)
if z&65280==0{p=z
q=o
r=R
goto i
}
as= *_i32(a,uint32(o))
*_i32(a,uint32(o))=as+1
p=z
q=o
r=R
i:S= *_i32(a,uint32(b)+8)
if S!=0{goto s
}
aQ= *_i64(a,uint32(b))
aB=int32(*_u8(a,uint32(l0)+4))
if aB&128!=0{goto t
}
aE=Fn11436(m)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
f=aE
u: *_i32(a,uint32(f)+16)=p
*_i32(a,uint32(f)+12)=r
*_i32(a,uint32(f)+8)=q
*_i32(a,uint32(f))=l1
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=f
aG=Fn13303(m,l0,aQ,b+16)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI= *_i32(a,uint32(aG))
T=aI
v:Fn8472(m,b)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
g=T
b:m.G0=b+32
return g
m:B=0
Fn13876(m,B,9035678,B)
a=m.M
X=m.ExcPending
if X==0{g=h
goto b
}
a:return 0
n:Z=Fn8470(m,l0,l1,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
g=Z
goto b
g:al= *_i32(a,uint32(O))
c=al
goto h
o:U= *_i64(a,uint32(d)+8)
if U==0{goto w
}
A=U
x:t= *_i32(a,uint32(l0)+16)
ad= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(t+(ad|base.I32_wrap_i64(A))<<2))
if C== -1{goto y
}
u=C+t
D= *_i32(a,uint32(u)+24)
if D==d{w=u
goto j
}
i=u
j=D
z:aM= *_i64(a,uint32(i)+16)
if aM!=A{goto d
}
if j==0{goto d
}
E= *_i32(a,uint32(j)+16)
ae= *_i32(a,uint32(d)+16)
if E!=ae{goto d
}
af=Fn37983(m,j+20,d+20,E)
a=m.M
if af==0{w=i
goto j
}
d:F= *_i32(a,uint32(i)+12)
if F== -1{goto A
}
v=F+t
G= *_i32(a,uint32(v)+24)
if G!=d{i=v
j=G
goto z
}
w=v
j:k=w
k:if k!=0{O=k
goto g
}
c=0
goto h
w:aK=Fn13772(m,d)
a=m.M
aL= *_i64(a,uint32(d)+8)
A=aL
goto x
y:k=0
goto k
A:k=0
goto k
c:n=x
goto f
p:aN=int64(*_u32(a,uint32(l0)+20))
if uint64(s)<uint64(aN){goto B
}
C:n=0
goto f
B:ah= *_i32(a,uint32(l0)+16)
I=ah+base.I32_wrap_i64(s)<<4
ai=int32(*_u8(a,uint32(I)+8))
if ai!=0{x=I
goto c
}
goto C
D:x=H
goto c
e:N= *_i32(a,uint32(l)+12)
if N!= -1{L=N
goto q
}
goto D
r:aP= *_i64(a,uint32(c)+8)
am= *_i32(a,uint32(c)+16)
*_i32(a,uint32(b)+24)=am
*_i64(a,uint32(b)+16)=aP
if l2!=0{goto E
}
*_i32(a,uint32(c)+16)=1
l:Fn8472(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn13803(m,b+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
g=c
goto b
E:y= *_i32(a,uint32(l2))
an= *_i32(a,uint32(l2)+4)
P= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(c)+16)=P
*_i32(a,uint32(c)+12)=an
*_i32(a,uint32(c)+8)=y
if P&65280==0{goto l
}
ao= *_i32(a,uint32(y))
*_i32(a,uint32(y))=ao+1
goto l
s:at=int32(*_u8(a,uint32(l0)+4))
if at&128!=0{goto F
}
aw=Fn11436(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
e=aw
G: *_i32(a,uint32(e)+16)=p
*_i32(a,uint32(e)+12)=r
*_i32(a,uint32(e)+8)=q
*_i32(a,uint32(e))=l1
*_i32(a,uint32(b)+24)=13
*_i32(a,uint32(b)+16)=e
ay=Fn13286(m,l0,S,b+16)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(ay))
T=aA
goto v
F:au=Fn11413(m,24)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=au
goto G
t:aC=Fn11413(m,24)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
f=aC
goto u
}
func Fn8700(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,S,T,U,l,V,n,z,A,B,W,C,o,D,E,X int32
var b,p,F,G,H,I,J,Y,q,i,Z,d,e,aa,K,ab int32
var ac,ad,ae,af,ag,j,L,r,ah,s,N,t,u,ai,O,aj int32
var P,f,k,g,h,ak,Q,al,R,v,w,x,y,am,an int32
c=0
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
m.G0=U-32
l= *_i32(a,uint32(l0)+28)
if 3<=uint32(l){goto l
}
if l==0{goto d
}
n=l0+48
z=int32(*_u8(a,uint32(l0)+56))
if z!=6{goto m
}
C= *_i32(a,uint32(n))
if C!=0{o=C
goto g
}
b=0
p=c
h:F=0
if l!=2{q=F
goto i
}
G=int32(*_u8(a,uint32(l0)+72))
if G==3{goto n
}
H=2
if G==H{q=F
goto i
}
I=l0- -64
J=Fn11523(m,I,2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if J==2{goto o
}
q=base.B2i32(J!=0)
i:if b==0{goto d
}
if q!=0{goto e
}
i=Fn11080(m,b,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if i==0{goto e
}
d=Fn37997(m,i)
a=m.M
e=Fn11462(m,(d+28)&-8)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=94489280513
K=e+20
if d!=0{goto p
}
q: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=e
ab=0
*_u8(a,uint32(K+d))=uint8(ab)
Fn11415(m,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
b:an=m.G0
m.G0=an+32
return
k:base.Wasm_trap_unreachable()
for{}
f:Fn11503(m,y,x,0,w,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto b
l:Fn11502(m,0,2)
a=m.M
V=m.ExcPending
if V==0{v=c
w=c
x=c
y=1
goto f
}
a:return
j:v=n
w=17
x=R
y=9
goto f
e:j=0
Fn37763(m)
a=m.M
L=Fn37989(m,b,61)
a=m.M
if b==L{goto r
}
r=L-b
ah=int32(*_u8(a,uint32(b+r)))
if ah!=0{f=j
goto c
}
s= *(*int32)(unsafe.Add(a,_consts[47]))
if s==0{f=j
goto c
}
N= *_i32(a,uint32(s))
if N==0{f=j
goto c
}
t=N
u=s+4
s:ai=Fn38000(m,b,t,r)
a=m.M
if ai==0{goto t
}
u:P= *_i32(a,uint32(u))
if P!=0{t=P
u=u+4
goto s
}
f=j
c:k=f
v:if k!=0{goto w
}
*_i32(a,uint32(l1)+8)=2
goto b
d:ad=Fn13254(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1))=ad
*_i32(a,uint32(l1)+8)=775
af= *(*int32)(unsafe.Add(a,_consts[80]))
m.T0[af].(func(*base.Module,int32))(m,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
g:D= *_i32(a,uint32(o)+16)
E=o+20
X=Fn37997(m,E)
a=m.M
if D==X{b=E
p=D
goto h
}
R=1
goto j
m:A=1
if z==A{b=c
p=c
goto h
}
B=Fn11520(m,n,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if B!=0{o=B
goto g
}
R=A
goto j
n:if b!=0{goto e
}
goto d
o:v=I
w=H
x=2
y=9
goto f
p:base.MemoryCopy(m,K,i,d)
goto q
r:k=0
goto v
x:f=O+1
goto c
t:O=t+r
aj=int32(*_u8(a,uint32(O)))
if aj==61{goto x
}
goto u
w:g=Fn37997(m,k)
a=m.M
h=Fn11462(m,(g+28)&-8)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(h)+16)=g
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
Q=h+20
if g!=0{goto y
}
z: *_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=h
al=0
*_u8(a,uint32(Q+g))=uint8(al)
goto b
y:base.MemoryCopy(m,Q,k,g)
goto z
}
func Fn8753(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var al,b,am,F,an,G,f,t,l,ao,u,g,H,v,I,J int32
var K,w,ap,L,N,O,aq,e,ar,as,at,au,h,P,Q,i int32
var av,aw,R,S,ax,j,T,ay,az,U,aA,V,aB,W,X,n int32
var aC,Y,x,o,aD,aE,aF,aG,aH,d,Z,y,aI,aa,z,ab int32
var p,q,ac,aJ,aK,ad,A,ae,B,r,aL,aM,aN,aO,aP,aQ int32
var c,aR,aS,af,aT,ag,aU,aV,aW,aX,aY,aZ,a0,a1,ah,a2 int32
var a3,a4,a5,a6,a7,a8 int32
var ai,C,aj,D,s,a9,k,ba,bb,ak,bc,bd,E,be int64
_,_,_,_,_=ar,at,a4,a7,bc
al=m.G0
b=al-16
m.G0=b
switch l3-1{case 0:goto o
default:case 2:goto p
}
b:m.G0=b+16
return
p:if l1==0{goto b
}
h= *_i32(a,uint32(l0))
P= *_i32(a,uint32(h)+16)
Q=int32(*_i8(a,uint32(h)+20))
if base.B2i32(1<uint32(P))&base.B2i32(Q==48)!=0{d=h
goto e
}
if 57<base.I32_extend8_s(Q){d=h
goto e
}
i=0
av=Fn13637(m,h+20,P,i,i,i,i,i)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
R= *_i32(a,uint32(l0))
if av!=4{d=R
goto e
}
S=0
k=Fn37978(m,R+20,S,S)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
j= *_i32(a,uint32(l4))
T=0
ay=int32(*_u8(a,uint32(j)+8))
if ay&4!=0{goto q
}
V= *_i32(a,uint32(j)+16)
aB= *_i32(a,uint32(j)+12)
W= *_i32(a,uint32(V+(aB|base.I32_wrap_i64(k))<<2))
if W== -1{x=T
goto f
}
X=W
r:n=X+V
bb= *_i64(a,uint32(n)+16)
if bb!=k{goto i
}
aC= *_i32(a,uint32(n)+24)
if aC!=0{goto i
}
o=n
j:if o!=0{c=o
goto g
}
aD=Fn13254(m)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aD
aF= *_i32(a,uint32(l4))
aG=Fn13300(m,aF,k,b)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
c=aG
g:aR=int32(*_u8(a,uint32(c)+8))
if aR!=7{goto s
}
t:if l2!=0{goto u
}
v:a1=int32(*_u8(a,uint32(l1)+9))
if a1!=0{goto w
}
x:a3= *_i32(a,uint32(c))
a4=Fn13301(m,a3,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
goto b
o:if l1==0{goto b
}
am=int32(*_u8(a,uint32(l1)+9))
if am!=0{goto y
}
z:G= *_i32(a,uint32(l4))
f= *_i32(a,uint32(l0))
t=int32(*_i8(a,uint32(f)+20))
if 57<t{goto d
}
l= *_i32(a,uint32(f)+16)
if t<=47{goto A
}
B:u=f+20
g=0
H=int32(*_u8(a,uint32(u)))
v=base.B2i32(H==45)
I=u+v
ai=int64(*_i8(a,uint32(I)))
if base.B2i32(1<uint32(l))&base.B2i32(ai==48)!=0{e=g
goto c
}
if 19<l-v{e=g
goto c
}
C=ai-48
*_i64(a,uint32(b))=C
if H==45{goto C
}
J=1
D:if l!=J{goto E
}
s=C
F:aq=int32(*_u8(a,uint32(u)))
if aq==45{goto G
}
if s<0{e=g
goto c
}
H:e=1
c:if e==0{goto d
}
a9= *_i64(a,uint32(b))
ar=Fn13303(m,G,a9,l1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
goto b
y:F= *_i32(a,uint32(l1))
an= *_i32(a,uint32(F))
*_i32(a,uint32(F))=an+1
goto z
d:at=Fn13286(m,G,f,l1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto b
A:if t!=45{goto d
}
ao=int32(*_u8(a,uint32(f)+21))
if uint32((ao-58)&255)<246{goto d
}
goto B
C:J=2
goto D
E:K=v^ -1+l
aj=C
w=I+1
I:ap=int32(*_u8(a,uint32(w)))
L=ap-48
if 9<uint32(L&255){e=g
goto c
}
D=aj*10+base.I64_extend_i32_u(L)&255
*_i64(a,uint32(b))=D
N=1
O=K-N
if O!=0{K=O
aj=D
w=w+N
goto I
}
s=D
goto F
G:if s-1<0{e=g
goto c
}
*_i64(a,uint32(b))=0-s
goto H
a:return
e:Z= *_i32(a,uint32(l4))
ak= *_i64(a,uint32(d)+8)
if ak==0{goto J
}
E=ak
K:y= *_i32(a,uint32(Z)+16)
aI= *_i32(a,uint32(Z)+12)
aa= *_i32(a,uint32(y+(aI|base.I32_wrap_i64(E))<<2))
if aa== -1{goto L
}
z=aa+y
ab= *_i32(a,uint32(z)+24)
if ab==d{B=z
goto k
}
p=z
q=ab
M:be= *_i64(a,uint32(p)+16)
if be!=E{goto h
}
if q==0{goto h
}
ac= *_i32(a,uint32(q)+16)
aJ= *_i32(a,uint32(d)+16)
if ac!=aJ{goto h
}
aK=Fn37983(m,q+20,d+20,ac)
a=m.M
if aK==0{B=p
goto k
}
h:ad= *_i32(a,uint32(p)+12)
if ad== -1{goto N
}
A=ad+y
ae= *_i32(a,uint32(A)+24)
if ae!=d{p=A
q=ae
goto M
}
B=A
k:r=B
l:if r!=0{c=r
goto g
}
aL=Fn13254(m)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
*_i32(a,uint32(b)+8)=775
*_i32(a,uint32(b))=aL
aN= *_i32(a,uint32(l4))
aO= *_i32(a,uint32(l0))
aP=Fn13285(m,aN,aO,b)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
c=aP
goto g
f:o=x
goto j
q:ba=int64(*_u32(a,uint32(j)+20))
if uint64(k)<uint64(ba){goto O
}
P:o=0
goto j
O:az= *_i32(a,uint32(j)+16)
U=az+base.I32_wrap_i64(k)<<4
aA=int32(*_u8(a,uint32(U)+8))
if aA!=0{x=U
goto f
}
goto P
Q:x=T
goto f
i:Y= *_i32(a,uint32(n)+12)
if Y!= -1{X=Y
goto r
}
goto Q
J:bc=Fn13772(m,d)
a=m.M
bd= *_i64(a,uint32(d)+8)
E=bd
goto K
L:r=0
goto l
N:r=0
goto l
s:aS=int32(*_u8(a,uint32(c)+9))
if aS==0{goto m
}
af= *_i32(a,uint32(c))
aT= *_i32(a,uint32(af))
ag=aT-1
*_i32(a,uint32(af))=ag
if ag!=0{goto m
}
aU= *_i32(a,uint32(c))
Fn13802(m,aU)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
m:aW=Fn13254(m)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=aW
goto t
n:a6= *_i32(a,uint32(c))
a7=Fn11573(m,a6,l2,l1)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
goto b
u:aY=int32(*_u8(a,uint32(l2)+8))
if aY!=6{goto n
}
aZ= *_i32(a,uint32(l2))
a0= *_i32(a,uint32(aZ)+16)
if a0!=0{goto n
}
goto v
w:ah= *_i32(a,uint32(l1))
a2= *_i32(a,uint32(ah))
*_i32(a,uint32(ah))=a2+1
goto x
}
func Fn8772(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,o,p,G,g,H,q,r,I,s,J,e,t,K,c,u int32
var v,w,x,L,N,O,y,z,P,h,A,b,Q,R,f,B int32
var S,T,U,V,W,C,d,X,D,Y,Z,E,aa,ab,ac,ad int32
var ae,F,i,j,k,l,af int32
_=V
n=0
o= *_i32(a,uint32(l0)+28)
if uint32(o-3)<=4294967293{goto g
}
g=l0+48
H=int32(*_u8(a,uint32(l0)+56))
if H!=6{goto h
}
s= *_i32(a,uint32(g))
if s!=0{e=s
goto c
}
J= *_i32(a,16)
c=J
u=0
i:if o==1{goto d
}
v=l0- -64
w=9
x=int32(*_u8(a,uint32(l0)+72))
if x!=w{goto j
}
L= *(*int32)(unsafe.Add(a,_consts[81]))
N=Fn13505(m,v,8450230,L)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
h=N
e:A=u+20
b=Fn11239(m,A,8,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if b==0{goto k
}
R= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+100)=R|128
f= *_i32(a,uint32(b)+104)
B= *(*int32)(unsafe.Add(a,_consts[82]))
if B!=0{goto l
}
m:if f!=0{goto n
}
o: *(*int32)(unsafe.Add(a,_consts[82]))=f
if l2!=0{goto p
}
ac= *_i32(a,uint32(b)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ac
ad=int32(*_u16(a,uint32(b)+80))
ae=ad|16
*_u16(a,uint32(b)+80)=uint16(ae)
return
b:Fn11503(m,j,k,0,l,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
g:p=1
Fn11502(m,p,2)
a=m.M
G=m.ExcPending
if G==0{i=n
j=p
k=n
l=0
goto b
}
a:return
f:i=g
j=9
k=F
l=16
goto b
c:t= *_i32(a,uint32(e)+16)
K=Fn37997(m,e+20)
a=m.M
if t==K{c=t
u=e
goto i
}
F=1
goto f
h:q=1
r=Fn11520(m,g,q)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if r!=0{e=r
goto c
}
F=q
goto f
d:y= *(*int32)(unsafe.Add(a,_consts[83]))
if y!=0{h=y
goto e
}
z=Fn11243(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[83]))=z
h=z
goto e
j:if x==1{goto d
}
i=v
j=w
k=2
l=15
goto b
k: *_i32(a,uint32(l1)+8)=2
return
l:Fn13499(m,B)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto m
n:T= *_i32(a,uint32(f))
*_i32(a,uint32(f))=T+1
goto o
p:U= *(*int32)(unsafe.Add(a,_consts[84]))
V=Fn11547(m,l1,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
C= *_i32(a,uint32(l1))
d=Fn11462(m,(c+28)&-8)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
D=d+20
if c!=0{goto q
}
r:Y=0
*_u8(a,uint32(D+c))=uint8(Y)
*_i32(a,uint32(C)+40)=262
*_i32(a,uint32(C)+32)=d
Z= *_i32(a,uint32(b)+104)
E= *_i32(a,uint32(l1))
*_i32(a,uint32(E)+56)=265
*_i32(a,uint32(E)+48)=Z
aa=int32(*_u16(a,uint32(b)+80))
ab=aa|16
*_u16(a,uint32(b)+80)=uint16(ab)
return
q:base.MemoryCopy(m,D,A,c)
goto r
}
func Fn8797(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var k,l,s,I,t,n,J,u,v,K,w,i,L,N,e,x int32
var y,z,b,o,O,P,Q,p,R,S,A,T,c,d,U,V int32
var W,X,Y,B,Z,aa,j,ab,f,ac,ad,ae,g,af,ag,C int32
var ah,ai,q,r,h,aj,ak,al,D,E,F,G,H,am int32
if l2!=0{goto h
}
k=3
i:l= *_i32(a,uint32(l0)+28)
if uint32(k)<=uint32(l-1){goto j
}
n=l0+48
J=int32(*_u8(a,uint32(l0)+56))
if J!=6{goto k
}
w= *_i32(a,uint32(n))
if w!=0{i=w
goto c
}
e=0
l:x=0
if l2!=0{goto m
}
if l==1{goto n
}
y=3
z=64
b=l0- -64
o:if uint32(y)<=uint32(l){goto p
}
o=x
q:O= *_i32(a,uint32(e)+16)
if O==0{goto d
}
if b!=0{goto r
}
C=o
s:ah=Fn8795(m,l2,e+20,0,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
q=C
r=ah
t:if q==0{goto e
}
h= *_i32(a,uint32(q))
aj= *_i32(a,uint32(h)+24)
if aj!=0{goto u
}
Fn13804(m,h+8)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i32(a,uint32(h)+16)=4
*_i64(a,uint32(h)+8)=base.I64_extend_i32_s(r)
e:return
f:Fn11503(m,E,G,0,H,F)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
return
h:k=2
goto i
j:s=1
Fn11502(m,s,k)
a=m.M
I=m.ExcPending
if I==0{t=0
E=s
F=t
G=0
H=t
goto f
}
a:return
g:E=9
F=n
G=D
H=16
goto f
c:L= *_i32(a,uint32(i)+16)
N=Fn37997(m,i+20)
a=m.M
if L==N{e=i
goto l
}
D=1
goto g
k:u=1
v=Fn11520(m,n,u)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if v!=0{i=v
goto c
}
D=u
goto g
r:p= *_i32(a,uint32(b))
R=int32(*_u8(a,uint32(p)+16))
if R==7{goto v
}
B=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(b)+8))
if aa==10{goto w
}
f=b
x:Fn13804(m,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
*_i32(a,uint32(f)+8)=775
*_i32(a,uint32(f))=B
g=f
b:af=Fn8795(m,2,e+20,g,l1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q=o
r=af
goto t
d:Fn11516(m,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
n:P= *_i32(a,uint32(e)+16)
if P!=0{C=x
goto s
}
goto d
m:y=2
z=48
b=0
goto o
p:o=l0+z+16
goto q
v:S=int32(*_u8(a,uint32(b)+8))
if S==10{goto y
}
c=p
d=b
z:U= *_i32(a,uint32(c))
if uint32(U)<2{g=d
goto b
}
V=Fn13279(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(d)+8)=775
*_i32(a,uint32(d))=V
X=int32(*_u8(a,uint32(c)+4))
if X&64!=0{g=d
goto b
}
Y= *_i32(a,uint32(c))
*_i32(a,uint32(c))=Y-1
g=d
goto b
y:A=p+8
T= *_i32(a,uint32(A))
c=T
d=A
goto z
A:ad=Fn11622(m,j,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad== -1{goto e
}
g=j+8
goto b
w:j= *_i32(a,uint32(b))
ab= *_i32(a,uint32(j)+24)
if ab!=0{goto A
}
f=j+8
goto x
u:Fn11616(m,h,base.I64_extend_i32_s(r))
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
return
}
func Fn8816(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,P,c,Q,r,R,f,S,s,t,T,u,g,U,V,v int32
var j,W,X,w,x,Y,y,z,A,k,l,n,o,Z,p,B int32
var d,b,aa,h,C,q,ab,ac,ad,ae,D,af,E,F,G,H int32
var I,ag,ah,ai,aj,ak,al,e,am,J,K,L,N,O,an,ao int32
var ap,aq,ar,as,at,au,av int32
i=0
P=m.G0
c=P-32
m.G0=c
Q= *_i32(a,uint32(l0)+28)
if Q!=2{goto h
}
f=l0+48
S=int32(*_u8(a,uint32(l0)+56))
if S!=6{goto i
}
u= *_i32(a,uint32(f))
if u!=0{g=u
goto d
}
v=0
j:j=l0- -64
W=int32(*_u8(a,uint32(l0)+72))
if W==6{goto k
}
w=2
x=Fn11520(m,j,w)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if x!=0{p=x
goto e
}
y=j
z=w
A=4
l:k=y
l=A
n=z
o=9
f:Fn11503(m,o,n,0,l,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g:m.G0=c+32
return
e:B=p+20
d= *_i32(a,uint32(p)+16)
b=Fn11472(m,B,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
h=Fn37982(m,b,98,d)
a=m.M
if h!=0{goto m
}
q=d
n:if 2<uint32(q){goto b
}
switch q-1{case 0:goto o
case 1:goto p
default:}
c:D=Fn14082(m,v+20,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if D==0{goto q
}
Fn11185(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
e=Fn11162(m,D,B)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if e==0{goto r
}
ar= *_i32(a,uint32(e)+104)
*_i32(a,uint32(l1)+8)=265
*_i32(a,uint32(l1))=ar
as=int32(*_u16(a,uint32(e)+80))
at=as|16
*_u16(a,uint32(e)+80)=uint16(at)
s:Fn11188(m,e)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
t:Fn11415(m,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto g
h:r=2
Fn11502(m,r,r)
a=m.M
R=m.ExcPending
if R==0{k=i
l=i
n=i
o=1
goto f
}
a:return
d:U= *_i32(a,uint32(g)+16)
V=Fn37997(m,g+20)
a=m.M
if U==V{v=g
goto j
}
k=f
l=16
n=1
o=9
goto f
i:s=1
t=Fn11520(m,f,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{g=t
goto d
}
y=f
z=s
A=16
goto l
k:X= *_i32(a,uint32(j))
p=X
goto e
m:C=d+b-h
if C!=0{goto u
}
v:q=d-1
goto n
u:base.MemoryCopy(m,h,h+1,C)
goto v
b:Fn11511(m,2,9595492,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto t
p:ac=int32(*_u16(a,uint32(b)))
if ac==25202{goto c
}
ad=int32(*_u16(a,uint32(b)))
if ad==25207{goto c
}
goto b
o:ab=int32(*_u8(a,uint32(b)))
switch ab-114{case 0,5:goto c
default:goto b
}
q:E= *(*int32)(unsafe.Add(a,_consts[0]))
F= *(*int32)(unsafe.Add(a,_consts[85]))
if F==0{goto w
}
H=F
x:if uint32(E)<=76{goto y
}
I=0
z:ag=int32(*_u16(a,uint32(I<<1)+uint32(_consts[86])))
ah= *_i32(a,uint32(H)+20)
ai=Fn37851(m,ag+26781896,ah)
a=m.M
*_i32(a,uint32(c))=ai
Fn10898(m,0,2,8635152,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
Fn11415(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto g
w:G=28255024
*(*int32)(unsafe.Add(a,_consts[85]))=G
H=G
goto x
y:I=E
goto z
r:J= *(*int32)(unsafe.Add(a,_consts[0]))
K= *(*int32)(unsafe.Add(a,_consts[85]))
if K==0{goto A
}
N=K
B:if uint32(J)<=76{goto C
}
O=0
D:an=int32(*_u16(a,uint32(O<<1)+uint32(_consts[86])))
ao= *_i32(a,uint32(N)+20)
ap=Fn37851(m,an+26781896,ao)
a=m.M
*_i32(a,uint32(c)+16)=ap
Fn10898(m,0,2,8635152,c+16)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto s
A:L=28255024
*(*int32)(unsafe.Add(a,_consts[85]))=L
N=L
goto B
C:O=J
goto D
}
func Fn9774(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,t,k,u,f,v,w,x,y,l,z,h,n,i,A,B int32
var C,D,E,o,F,G,H,I,J,K,L,p,N,O,P,j int32
var e,Q,g,R,c,S,q,T,r,s,d,U,V,W,X int32
_=T
if uint32(l2)<=uint32(l1){e=l1
goto b
}
b=l1
f:t=int32(*_u8(a,uint32(b)))
switch t-33{case 0,3,5,6,7,8,9,10,11,12,13,15,16,17,18,19,20,21,22,23,24,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:goto g
default:case 4:goto h
case 14:goto i
}
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I))
K=Fn9776(m,l0,J,b,l3)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
p= *_i32(a,uint32(l0))
if K==0{goto j
}
*_i32(a,uint32(p))=0
O=Fn9778(m,l0,b,l2,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
j=O
c:return j
b:Q= *_i32(a,uint32(l0))
g= *_i32(a,uint32(Q))
R= *_i32(a,uint32(l3)+4)
c=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,l3,1,16)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if c!=0{goto k
}
V= *_i32(a,uint32(l0))
Fn9780(m,V,l3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
return 0
i:v= *_i32(a,uint32(l0))
w= *_i32(a,uint32(v))
x=Fn9776(m,l0,w,b,l3)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
l= *_i32(a,uint32(l0))
if x==0{goto l
}
h=0
*_i32(a,uint32(l))=h
n=b+1
i=Fn9775(m,l0,n,l2,l3)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if i==0{j=h
goto c
}
B=Fn9776(m,l0,n,i,l3)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if B==0{goto m
}
o=Fn9777(m,l0,i,l2,l3)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if o==0{j=h
goto c
}
G=Fn9778(m,l0,o,l2,l3)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
return G
d:if uint32(f)<uint32(l2){b=f
goto f
}
e=f
goto b
g:f=b+1
goto d
h:k=Fn9773(m,l0,b,l2,l3)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if k!=0{f=k
goto d
}
return 0
a:return 0
l:Fn9780(m,l,l3)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
return 0
m:D= *_i32(a,uint32(l0))
Fn9780(m,D,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
return 0
j:Fn9780(m,p,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i64(a,uint32(l0)+4)=3
return 0
e: *_i32(a,uint32(d))=0
return l2
n:X= *_i32(a,uint32(d)+52)
*_i32(a,uint32(X)+8)=c
*_i32(a,uint32(d)+52)=c
goto e
k:q= *(*int32)(unsafe.Add(a,_consts[87]))
T=base.B2i32(e==g)
if e==g{goto o
}
r=e
p: *_i32(a,uint32(c)+4)=r
if e==g{goto q
}
s=g
r: *_i32(a,uint32(c))=s
d= *_i32(a,uint32(l0))
U= *_i32(a,uint32(d)+48)
if U!=0{goto n
}
*_i32(a,uint32(d)+52)=c
*_i32(a,uint32(d)+48)=c
goto e
o:r=q
goto p
q:s=q
goto r
}
func Fn9802(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var Q,R,c,S,d,s,t,T,l,U,V,W,X,Y,i,u int32
var Z,aa,ab,n,v,w,ac,f,o,ad,ae,af,x,y,z,j int32
var g,A,ag,B,C,ah,D,ai,E,aj,F,ak,al,am,p,G int32
var q,H,k,an,e,ao,ap,aq,I,J,ar,K,as,at,au,L int32
var av,aw,ax,ay,az,aA,aB,N,aC,aD,aE,r,O,h,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,P,b int32
var aO int64
_=T
Q=m.G0
R=m.G4
if Q-R<65536{goto m
}
c=23633176
S=m.G0
d=S-96
m.G0=d
s=2
if l0==0{b=s
goto a
}
t=0
if base.B2i32(l1==t)==base.B2i32(l2!=t){b=s
goto a
}
T=23633176
l=0
U= *(*int32)(unsafe.Add(a,_consts[88]))
if U==0{i=l
goto d
}
V= *(*int32)(unsafe.Add(a,_consts[89]))
if V==0{i=l
goto d
}
W= *(*int32)(unsafe.Add(a,_consts[90]))
if W==0{i=l
goto d
}
X= *(*int32)(unsafe.Add(a,_consts[91]))
if X==0{i=l
goto d
}
Y= *(*int32)(unsafe.Add(a,_consts[92]))
i=base.B2i32(Y!=0)
d:if i!=1{goto n
}
if l1!=0{goto o
}
A=Fn9739(m,l0,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if A!=0{b=A
goto a
}
B=0
*_i32(a,uint32(l0)+72)=B
b=B
a:m.G0=d+96
return b
m:base.Wasm_trap_unreachable()
for{}
n:b=10
goto a
p:C=Fn9739(m,l0,c)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
if C!=0{b=C
goto a
}
D=0
*_i32(a,uint32(l0)+72)=D
ai= *_i32(a,uint32(l0)+76)
if ai==D{goto q
}
r:if l0==0{goto s
}
F=1
ak= *_i32(a,uint32(l0)+16)
if ak!=0{p=F
goto g
}
al= *_i32(a,uint32(l0)+24)
if al!=0{p=F
goto g
}
am= *_i32(a,uint32(l0)+28)
p=base.B2i32(am!=0)
g:G=p
t:if G==1{goto u
}
if l1!=l2{q=l1
goto h
}
b=0
goto a
o:if l0==0{goto v
}
u=1
Z= *_i32(a,uint32(l0)+16)
if Z!=0{n=u
goto i
}
aa= *_i32(a,uint32(l0)+24)
if aa!=0{n=u
goto i
}
ab= *_i32(a,uint32(l0)+28)
n=base.B2i32(ab!=0)
i:v=n
w:if l1==0{goto x
}
if l2==0{goto y
}
w=1
if v!=w{goto j
}
if uint32(l2)<=uint32(l1){goto z
}
ac=int32(*_u8(a,uint32(l1)))
if ac==47{goto j
}
g=0
c:if g!=0{goto p
}
b=1
goto a
v:v=0
goto w
x:g=0
goto c
y:g=0
goto c
j:if uint32(l2)<=uint32(l1){j=w
goto e
}
f=l1
A:o=0
ad=int32(*_u8(a,uint32(f)))
switch ad-33{case 0,3,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48,49,50,51,52,53,54,55,56,57,62,64,65,66,67,68,69,70,71,72,73,74,75,76,77,78,79,80,81,82,83,84,85,86,87,88,89,93:x=f
goto k
default:j=o
case 4:goto B
}
e:g=j
goto c
z:g=0
goto c
C:j=y
goto e
k:y=1
z=x+y
if uint32(z)<uint32(l2){f=z
goto A
}
goto C
B:if l2-f<3{goto D
}
ae=int32(*_u8(a,uint32(f)+1))
switch ae-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:goto E
default:j=o
goto e
}
D:g=0
goto c
E:af=int32(*_u8(a,uint32(f)+2))
switch af-48{case 0,1,2,3,4,5,6,7,8,9,17,18,19,20,21,22,49,50,51,52,53,54:x=f+2
goto k
default:j=o
goto e
}
b:return 0
q:E=Fn9771(m,l0,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if E!=0{b=E
goto a
}
goto r
h:H=3
k=l2-q
if 4294967291<uint32(k){b=H
goto a
}
an= *(*int32)(unsafe.Add(a,_consts[88]))
e=m.T0[an].(func(*base.Module,int32,int32)int32)(m,c,k+4)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
if e==0{b=H
goto a
}
ap=int32(*(*uint8)(unsafe.Add(a,_consts[93])))
*_u8(a,uint32(e)+2)=uint8(ap)
aq=int32(*(*uint16)(unsafe.Add(a,_consts[94])))
*_u16(a,uint32(e))=uint16(aq)
I=e+3
if k!=0{goto F
}
G:J=k+I
ar=0
*_u8(a,uint32(J))=uint8(ar)
K=Fn9781(m,d+12,e,J,c)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
if K!=0{goto H
}
L=Fn9771(m,d+12,c)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
if L!=0{goto I
}
*_i32(a,uint32(l0)+72)=0
aO= *_i64(a,uint32(d)+60)
*_i64(a,uint32(l0)+48)=aO
*_i64(a,uint32(d)+60)=0
Fn9780(m,d+12,c)
a=m.M
az=m.ExcPending
if az!=0{goto b
}
aA= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[aA].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto b
}
if l0==0{goto J
}
N=1
aC= *_i32(a,uint32(l0)+16)
if aC!=0{r=N
goto l
}
aD= *_i32(a,uint32(l0)+24)
if aD!=0{r=N
goto l
}
aE= *_i32(a,uint32(l0)+28)
r=base.B2i32(aE!=0)
l:O=r
K:if O==1{goto f
}
h= *_i32(a,uint32(l0)+48)
if h==0{goto f
}
aF= *_i32(a,uint32(h))
aG= *_i32(a,uint32(h)+4)
if aF!=aG{goto f
}
*_i64(a,uint32(h))=0
aH= *_i32(a,uint32(h)+8)
*_i32(a,uint32(l0)+48)=aH
aI= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[aI].(func(*base.Module,int32,int32))(m,c,h)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
*_i32(a,uint32(l0)+72)=1
f:aK=Fn9749(m,l0,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK==0{goto L
}
aM=Fn9750(m,l0,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto b
}
if aM!=0{goto M
}
P=3
N:b=P
goto a
s:G=0
goto t
u:q=l1+1
goto h
F:base.MemoryCopy(m,I,q,k)
goto G
H:at= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[at].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
b=K
goto a
I:Fn9780(m,d+12,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
ax= *(*int32)(unsafe.Add(a,_consts[92]))
m.T0[ax].(func(*base.Module,int32,int32))(m,c,e)
a=m.M
ay=m.ExcPending
if ay!=0{goto b
}
b=L
goto a
J:O=0
goto K
L:b=3
goto a
M:P=0
goto N
}
func Fn9866(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var bB,c,bC,L,v,bD,N,bE,aF,d,bF,O,P,aG,w,aH int32
var x,bG,aI,y,aJ,z,aK,Q,bH,bI,aL,aM,bJ,bK,bL,u int32
var p,aN,aO,R,bM,n,S,aP,aQ,aR,A,bN,aS,B,aT,C int32
var aU,T,bO,bP,aV,aW,bQ,bR,bS,o,b,U,e,bT,V,W int32
var aX,bU,bV,aY,D,bW,aZ,a0,X,Y,bX,bY,a1,bZ,b0,a2 int32
var Z,f,b1,aa,ab,a3,b2,b3,a4,E,b4,a5,a6,ac,ad,b5 int32
var b6,a7,b7,b8,g,q,ae,af,b9,ca,a8,F,cb,a9,ba,ag int32
var ah,cc,cd,ce,cf,h,r,cg,ai,aj,ch,ci,bb,G,cj,bc int32
var bd,ak,al,ck,cl,cm,cn,i,s,co,am,an,cp,cq,be,H int32
var cr,bf,bg,ao,ap,cs,ct,cu,cv,j,t,aq,ar,cw,cx,bh int32
var I,cy,bi,bj,as,at,cz,cA,cB,cC,k,cD,au,av,bk,cE int32
var cF,bl,J,cG,bm,bn,aw,ax,cH,cI,bo,cJ,cK,l,cL,ay int32
var az,bp,cM,cN,bq,K,cO,br,bs,aA,aB,cP,cQ,bt,cR,cS int32
var aC,cT,bu,bv,cU,bw,bx,aD,cV,aE,by,cW,cX,bz,cY,bA int32
var cZ int32
var c0,c1 int64
bB=m.G0
c=bB-32
m.G0=c
*_i32(a,uint32(c))=47
bC= *(*int32)(unsafe.Add(a,_consts[95]))
*_i32(a,uint32(c)+24)=bC
c0= *(*int64)(unsafe.Add(a,_consts[96]))
*_i64(a,uint32(c)+16)=c0
c1= *(*int64)(unsafe.Add(a,_consts[97]))
*_i64(a,uint32(c)+8)=c1
L=l2+20
v=Fn9949(m,9136224,c)
a=m.M
bD=m.ExcPending
if bD!=0{goto t
}
N= *(*int32)(unsafe.Add(a,_consts[98]))
if N!=0{goto u
}
v:aF=l1
w:d=Fn38022(m,8)
a=m.M
*_i64(a,uint32(d))=0
Fn9870(m,v,L,d,-1)
a=m.M
bF= *_i32(a,uint32(d)+4)
O= *_i32(a,uint32(d))
P=O-1
aG=2
w= *_i32(a,uint32(bF+P<<(uint(aG)%32)))
if aG<=O{goto x
}
bL=0
u=Fn37997(m,w)
a=m.M
p=Fn38022(m,20)
a=m.M
*_u8(a,uint32(p)+16)=uint8(bL)
aN=1
*_i32(a,uint32(p)+12)=aN
aO=u+aN
*_i32(a,uint32(p)+4)=aO
*_i32(a,uint32(p))=u
R=Fn38022(m,aO)
a=m.M
*_i32(a,uint32(p)+8)=R
if u!=0{goto y
}
z:bM=0
*_u8(a,uint32(u+R))=uint8(bM)
n=p
A:S= *_i32(a,uint32(d))
if 3<=S{goto B
}
bS= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=bS+1
o=n
C:b=aF
a:U=int32(*_u8(a,uint32(b)))
if U!=37{goto D
}
a2=b+1
Z=int32(*_u8(a,uint32(b)+1))
switch Z-97{case 0:goto E
case 1,2,3,4,6,7,8,9,10,11,12,14,16,17:aC=a2
goto b
case 5:goto F
case 13:goto G
case 15:goto H
case 18:goto I
default:}
if Z==0{goto J
}
if Z!=37{aC=a2
goto b
}
f=c+8
b1=37
aa= *_i32(a,uint32(f)+4)
if aa==0{goto c
}
ab= *_i32(a,uint32(f))
if ab==0{goto c
}
a3=1
if uint32(aa-a3)<uint32(ab+a3){goto c
}
b2= *_i32(a,uint32(f)+8)
ac=b2
ad=ab
k: *_u8(a,uint32(ac+ad))=uint8(b1)
b5= *_i32(a,uint32(f)+8)
b6= *_i32(a,uint32(f))
a7=1
b7=0
*_u8(a,uint32(b5+b6+a7))=uint8(b7)
b8= *_i32(a,uint32(f))
*_i32(a,uint32(f))=b8+a7
b=b+2
goto a
t:return
u:bE=int32(*_u8(a,uint32(N)))
if bE!=0{aF=N
goto w
}
goto v
x:aH=O-2
x=Fn9951(m)
a=m.M
bG= *_i32(a,uint32(d))
aI=bG-1
if P<aI{goto K
}
y=aI
L:aJ=0
if aJ<aH{goto M
}
z=aJ
N:if z<y{goto O
}
P:bJ= *_i32(a,uint32(d)+4)
bK= *_i32(a,uint32(bJ+y<<2))
Fn9941(m,x,bK,0)
a=m.M
n=x
goto A
K:y=P
goto L
M:z=aH
goto N
O:aK=y-z
Q=z<<2
Q:bH= *_i32(a,uint32(d)+4)
bI= *_i32(a,uint32(bH+Q))
aL=0
Fn9941(m,x,bI,aL)
a=m.M
Fn9941(m,x,v,aL)
a=m.M
aM=aK-1
if aM!=0{aK=aM
Q=Q+4
goto Q
}
goto P
y:base.MemoryCopy(m,R,w,u)
goto z
B:aP=S-3
aQ=1
aR=S-aQ
A=Fn9951(m)
a=m.M
bN= *_i32(a,uint32(d))
aS=bN-aQ
if aR<aS{goto R
}
B=aS
S:aT=0
if aT<aP{goto T
}
C=aT
U:if C<B{goto V
}
W:bQ= *_i32(a,uint32(d)+4)
bR= *_i32(a,uint32(bQ+B<<2))
Fn9941(m,A,bR,0)
a=m.M
o=A
goto C
R:B=aR
goto S
T:C=aP
goto U
V:aU=B-C
T=C<<2
X:bO= *_i32(a,uint32(d)+4)
bP= *_i32(a,uint32(bO+T))
aV=0
Fn9941(m,A,bP,aV)
a=m.M
Fn9941(m,A,v,aV)
a=m.M
aW=aU-1
if aW!=0{aU=aW
T=T+4
goto X
}
goto W
Y:Fn38023(m,v)
a=m.M
cT= *_i32(a,uint32(o)+12)
bu=cT-1
*_i32(a,uint32(o)+12)=bu
if bu==0{goto Z
}
aa:cU= *_i32(a,uint32(n)+12)
bw=cU-1
*_i32(a,uint32(n)+12)=bw
if bw==0{goto ab
}
ac:aD=0
cV= *_i32(a,uint32(d))
if aD<cV{goto ad
}
ae:bA= *_i32(a,uint32(d)+4)
if bA!=0{goto af
}
ag:Fn38023(m,d)
a=m.M
cZ= *_i32(a,uint32(c)+16)
*_i32(a,uint32(l0))=cZ
m.G0=c+32
return
b:b=aC+1
goto a
l:aC=b
goto b
D:if U==0{goto Y
}
e=c+8
bT=base.I32_extend8_s(U)
V= *_i32(a,uint32(e)+4)
if V==0{goto d
}
W= *_i32(a,uint32(e))
if W==0{goto d
}
aX=1
if uint32(V-aX)<uint32(W+aX){goto d
}
bU= *_i32(a,uint32(e)+8)
X=bU
Y=W
m: *_u8(a,uint32(X+Y))=uint8(bT)
bX= *_i32(a,uint32(e)+8)
bY= *_i32(a,uint32(e))
a1=1
bZ=0
*_u8(a,uint32(bX+bY+a1))=uint8(bZ)
b0= *_i32(a,uint32(e))
*_i32(a,uint32(e))=b0+a1
goto l
d:bV= *_i32(a,uint32(e)+8)
aY=1025
D=Fn38025(m,bV,V+aY)
a=m.M
*_i32(a,uint32(e)+8)=D
bW= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bW+aY
aZ= *_i32(a,uint32(e))
if aZ!=0{X=D
Y=aZ
goto m
}
a0=0
*_u8(a,uint32(D))=uint8(a0)
X=D
Y=a0
goto m
J:l=c+8
cL=37
ay= *_i32(a,uint32(l)+4)
if ay==0{goto e
}
az= *_i32(a,uint32(l))
if az==0{goto e
}
bp=1
if uint32(ay-bp)<uint32(az+bp){goto e
}
cM= *_i32(a,uint32(l)+8)
aA=cM
aB=az
n: *_u8(a,uint32(aA+aB))=uint8(cL)
cP= *_i32(a,uint32(l)+8)
cQ= *_i32(a,uint32(l))
bt=1
cR=0
*_u8(a,uint32(cP+cQ+bt))=uint8(cR)
cS= *_i32(a,uint32(l))
*_i32(a,uint32(l))=cS+bt
goto l
I:k=c+8
cD=47
au= *_i32(a,uint32(k)+4)
if au==0{goto f
}
av= *_i32(a,uint32(k))
if av==0{goto f
}
bk=1
if uint32(au-bk)<uint32(av+bk){goto f
}
cE= *_i32(a,uint32(k)+8)
aw=cE
ax=av
o: *_u8(a,uint32(aw+ax))=uint8(cD)
cH= *_i32(a,uint32(k)+8)
cI= *_i32(a,uint32(k))
bo=1
cJ=0
*_u8(a,uint32(cH+cI+bo))=uint8(cJ)
cK= *_i32(a,uint32(k))
*_i32(a,uint32(k))=cK+bo
b=b+2
goto a
F:j=c+8
t=Fn37997(m,L)
a=m.M
aq= *_i32(a,uint32(j)+4)
if aq==0{goto g
}
ar= *_i32(a,uint32(j))
if ar==0{goto g
}
if uint32(aq-1)<uint32(t+ar){goto g
}
cw= *_i32(a,uint32(j)+8)
as=cw
at=ar
p:if t!=0{goto ah
}
ai:cz= *_i32(a,uint32(j)+8)
cA= *_i32(a,uint32(j))
cB=0
*_u8(a,uint32(cz+cA+t))=uint8(cB)
cC= *_i32(a,uint32(j))
*_i32(a,uint32(j))=cC+t
b=b+2
goto a
E:i=c+8
s= *_i32(a,uint32(o))
co= *_i32(a,uint32(o)+8)
am= *_i32(a,uint32(i)+4)
if am==0{goto h
}
an= *_i32(a,uint32(i))
if an==0{goto h
}
if uint32(am-1)<uint32(an+s){goto h
}
cp= *_i32(a,uint32(i)+8)
ao=an
ap=cp
q:if s!=0{goto aj
}
ak:cs= *_i32(a,uint32(i)+8)
ct= *_i32(a,uint32(i))
cu=0
*_u8(a,uint32(cs+ct+s))=uint8(cu)
cv= *_i32(a,uint32(i))
*_i32(a,uint32(i))=cv+s
b=b+2
goto a
H:h=c+8
r= *_i32(a,uint32(n))
cg= *_i32(a,uint32(n)+8)
ai= *_i32(a,uint32(h)+4)
if ai==0{goto i
}
aj= *_i32(a,uint32(h))
if aj==0{goto i
}
if uint32(ai-1)<uint32(aj+r){goto i
}
ch= *_i32(a,uint32(h)+8)
ak=aj
al=ch
r:if r!=0{goto al
}
am:ck= *_i32(a,uint32(h)+8)
cl= *_i32(a,uint32(h))
cm=0
*_u8(a,uint32(ck+cl+r))=uint8(cm)
cn= *_i32(a,uint32(h))
*_i32(a,uint32(h))=cn+r
b=b+2
goto a
G:g=c+8
q=Fn37997(m,w)
a=m.M
ae= *_i32(a,uint32(g)+4)
if ae==0{goto j
}
af= *_i32(a,uint32(g))
if af==0{goto j
}
if uint32(ae-1)<uint32(q+af){goto j
}
b9= *_i32(a,uint32(g)+8)
ag=b9
ah=af
s:if q!=0{goto an
}
ao:cc= *_i32(a,uint32(g)+8)
cd= *_i32(a,uint32(g))
ce=0
*_u8(a,uint32(cc+cd+q))=uint8(ce)
cf= *_i32(a,uint32(g))
*_i32(a,uint32(g))=cf+q
b=b+2
goto a
c:b3= *_i32(a,uint32(f)+8)
a4=1025
E=Fn38025(m,b3,aa+a4)
a=m.M
*_i32(a,uint32(f)+8)=E
b4= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=b4+a4
a5= *_i32(a,uint32(f))
if a5!=0{ac=E
ad=a5
goto k
}
a6=0
*_u8(a,uint32(E))=uint8(a6)
ac=E
ad=a6
goto k
j:ca= *_i32(a,uint32(g)+8)
a8=q+1024
F=Fn38025(m,ca,ae+a8)
a=m.M
*_i32(a,uint32(g)+8)=F
cb= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=cb+a8
a9= *_i32(a,uint32(g))
if a9!=0{ag=F
ah=a9
goto s
}
ba=0
*_u8(a,uint32(F))=uint8(ba)
ag=F
ah=ba
goto s
an:base.MemoryCopy(m,ag+ah,w,q)
goto ao
i:ci= *_i32(a,uint32(h)+8)
bb=r+1024
G=Fn38025(m,ci,ai+bb)
a=m.M
*_i32(a,uint32(h)+8)=G
cj= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=cj+bb
bc= *_i32(a,uint32(h))
if bc!=0{ak=bc
al=G
goto r
}
bd=0
*_u8(a,uint32(G))=uint8(bd)
ak=bd
al=G
goto r
al:base.MemoryCopy(m,ak+al,cg,r)
goto am
h:cq= *_i32(a,uint32(i)+8)
be=s+1024
H=Fn38025(m,cq,am+be)
a=m.M
*_i32(a,uint32(i)+8)=H
cr= *_i32(a,uint32(i)+4)
*_i32(a,uint32(i)+4)=cr+be
bf= *_i32(a,uint32(i))
if bf!=0{ao=bf
ap=H
goto q
}
bg=0
*_u8(a,uint32(H))=uint8(bg)
ao=bg
ap=H
goto q
aj:base.MemoryCopy(m,ao+ap,co,s)
goto ak
g:cx= *_i32(a,uint32(j)+8)
bh=t+1024
I=Fn38025(m,cx,aq+bh)
a=m.M
*_i32(a,uint32(j)+8)=I
cy= *_i32(a,uint32(j)+4)
*_i32(a,uint32(j)+4)=cy+bh
bi= *_i32(a,uint32(j))
if bi!=0{as=I
at=bi
goto p
}
bj=0
*_u8(a,uint32(I))=uint8(bj)
as=I
at=bj
goto p
ah:base.MemoryCopy(m,as+at,L,t)
goto ai
f:cF= *_i32(a,uint32(k)+8)
bl=1025
J=Fn38025(m,cF,au+bl)
a=m.M
*_i32(a,uint32(k)+8)=J
cG= *_i32(a,uint32(k)+4)
*_i32(a,uint32(k)+4)=cG+bl
bm= *_i32(a,uint32(k))
if bm!=0{aw=J
ax=bm
goto o
}
bn=0
*_u8(a,uint32(J))=uint8(bn)
aw=J
ax=bn
goto o
e:cN= *_i32(a,uint32(l)+8)
bq=1025
K=Fn38025(m,cN,ay+bq)
a=m.M
*_i32(a,uint32(l)+8)=K
cO= *_i32(a,uint32(l)+4)
*_i32(a,uint32(l)+4)=cO+bq
br= *_i32(a,uint32(l))
if br!=0{aA=K
aB=br
goto n
}
bs=0
*_u8(a,uint32(K))=uint8(bs)
aA=K
aB=bs
goto n
Z:bv= *_i32(a,uint32(o)+8)
if bv!=0{goto ap
}
aq:Fn38023(m,o)
a=m.M
goto aa
ap:Fn38023(m,bv)
a=m.M
goto aq
ab:bx= *_i32(a,uint32(n)+8)
if bx!=0{goto ar
}
as:Fn38023(m,n)
a=m.M
goto ac
ar:Fn38023(m,bx)
a=m.M
goto as
ad:aE=aD
by=aD
at:cW= *_i32(a,uint32(d)+4)
cX= *_i32(a,uint32(cW+aE))
Fn38023(m,cX)
a=m.M
bz=by+1
cY= *_i32(a,uint32(d))
if bz<cY{aE=aE+4
by=bz
goto at
}
goto ae
af:Fn38023(m,bA)
a=m.M
goto ag
}
func Fn10236(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var E,b,F,g,G,H,h,I,J,i,j,K,L,k,N,O int32
var l,n,o,P,Q,p,R,S,q,r,T,U,s,V,W,t int32
var u,v,X,c,Y,Z,d,aa,ab,e,ac,ad,f,ae,af,w int32
var ag,x,ah,ai,aj,y,ak,z,al,am,an,A,ao,B,ap,aq int32
var ar,C,as,D,at,au int32
E=m.G0
b=E-80
m.G0=b
if l0==0{goto b
}
F= *_i32(a,uint32(l0)+132)
if F==0{goto b
}
*_i32(a,uint32(b)+8)=776
*_i32(a,uint32(b))=l0+288
g=2
if l1!=0{goto g
}
j=g
h: *_i32(a,uint32(b)+24)=j
if l2!=0{goto i
}
n=g
j: *_i32(a,uint32(b)+40)=n
o=2
if l3!=0{goto k
}
r=o
l: *_i32(a,uint32(b)+56)=r
if l4!=0{goto m
}
u=o
n: *_i32(a,uint32(b)+72)=u
v= *_i32(a,uint32(l0)+132)
X=int32(*_u8(a,uint32(v)+6))
if X&4==0{e=v
goto c
}
c=Fn11446(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(l0)+132)
base.MemoryCopy(m,c,Z,int32(156))
d= *_i32(a,uint32(c)+8)
aa=int32(*_u8(a,uint32(d)+4))
if aa&64!=0{e=c
goto c
}
ab= *_i32(a,uint32(d))
*_i32(a,uint32(d))=ab+1
e=c
c:ac= *_i32(a,uint32(l0)+144)
ad= *_i32(a,uint32(l0)+140)
f=0
Fn12023(m,e,ac,ad,f,5,b,f,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af=int32(*_u8(a,uint32(b)+25))
if af==0{goto d
}
w= *_i32(a,uint32(b)+16)
ag= *_i32(a,uint32(w))
x=ag-1
*_i32(a,uint32(w))=x
if x!=0{goto d
}
ah= *_i32(a,uint32(b)+16)
Fn11415(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
d:aj=int32(*_u8(a,uint32(b)+41))
if aj==0{goto e
}
y= *_i32(a,uint32(b)+32)
ak= *_i32(a,uint32(y))
z=ak-1
*_i32(a,uint32(y))=z
if z!=0{goto e
}
al= *_i32(a,uint32(b)+32)
Fn11415(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
e:an=int32(*_u8(a,uint32(b)+57))
if an==0{goto f
}
A= *_i32(a,uint32(b)+48)
ao= *_i32(a,uint32(A))
B=ao-1
*_i32(a,uint32(A))=B
if B!=0{goto f
}
ap= *_i32(a,uint32(b)+48)
Fn11415(m,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
f:ar=int32(*_u8(a,uint32(b)+73))
if ar==0{goto b
}
C= *_i32(a,uint32(b)+64)
as= *_i32(a,uint32(C))
D=as-1
*_i32(a,uint32(C))=D
if D!=0{goto b
}
at= *_i32(a,uint32(b)+64)
Fn11415(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
b:m.G0=b+80
return
g:G=Fn37997(m,l1)
a=m.M
H= *_i32(a,uint32(l0)+4)
h=Fn10228(m,l1,G,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+16)=h
J=int32(*_u8(a,uint32(h)+4))
if J&64!=0{goto o
}
i=262
p:j=i
goto h
a:return
o:i=6
goto p
i:K=Fn37997(m,l2)
a=m.M
L= *_i32(a,uint32(l0)+4)
k=Fn10228(m,l2,K,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+32)=k
O=int32(*_u8(a,uint32(k)+4))
if O&64!=0{goto q
}
l=262
r:n=l
goto j
q:l=6
goto r
k:P=Fn37997(m,l3)
a=m.M
Q= *_i32(a,uint32(l0)+4)
p=Fn10228(m,l3,P,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(b)+48)=p
S=int32(*_u8(a,uint32(p)+4))
if S&64!=0{goto s
}
q=262
t:r=q
goto l
s:q=6
goto t
m:T=Fn37997(m,l4)
a=m.M
U= *_i32(a,uint32(l0)+4)
s=Fn10228(m,l4,T,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(b)+64)=s
W=int32(*_u8(a,uint32(s)+4))
if W&64!=0{goto u
}
t=262
v:u=t
goto n
u:t=6
goto v
}
func Fn10263(m*base.Module,l0 int32,l1 int32){a:=m.M
var ag,b,ah,ai,aj,ak,k,H,I,J,al,K,L,am,an,ao int32
var N,c,ap,aq,d,ar,as,at,au,O,av,aw,ax,ay,t,az int32
var aA,aB,u,aC,aD,aE,aF,P,l,v,Q,w,R,x,e,f int32
var y,aG,aH,S,T,U,n,o,aI,aJ,aK,V,z,W,A,g int32
var h,B,aL,aM,X,Y,Z,p,q,aN,aO,aP,aa,C,ab,D int32
var i,j,E,aQ,aR,ac,ad,ae,r,s,aS,aT,aU,F,aV,aW int32
var aX,aY,aZ,a0 int32
var a1,af,a2,a3,G int64
ag=m.G0
b=ag-80
m.G0=b
ah= *_i32(a,uint32(l0)+28)
ai= *(*int32)(unsafe.Add(a,_consts[99]))
*_i32(a,uint32(b)+36)=ai
*_i32(a,uint32(b)+32)=b+76
*_i32(a,uint32(b)+40)=b- -64
*_i32(a,uint32(b)+44)=b+60
aj=Fn11538(m,ah,8391713,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj== -1{goto c
}
k= *_i32(a,uint32(b)+60)
H=int32(*_u8(a,uint32(k)+8))
if uint32(H-2)<3{goto h
}
if H==6{goto h
}
I=int32(*_u8(a,uint32(k)+8))
if I==10{goto n
}
K=k
L=I
o:switch L&255-2{case 0,1,16:goto p
case 2:goto q
case 3:goto r
case 4:goto s
case 5:goto t
case 6:goto u
case 7:goto v
case 8,9,13,15:goto w
case 10:goto x
case 11:goto y
case 12:goto z
case 14:goto A
case 17:goto B
default:N=8793884
}
C:c=N
b: *_i32(a,uint32(b)+16)=c
Fn10898(m,0,2,8755272,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h:a1= *_i64(a,uint32(b)+64)
af=a1-1
if uint64(af)<=4{goto D
}
Fn11511(m,2,8494657,0)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
c:m.G0=b+80
return
a:return
p:N=8787396
goto C
w:base.Wasm_trap_unreachable()
for{}
B:c=8524527
goto b
A:c=9023364
goto b
z:c=9017202
goto b
t:c=8423666
goto b
y:c=8952703
goto b
x:c=8952984
goto b
v:c=8987399
goto b
s:c=8850815
goto b
r:c=8524692
goto b
q:c=8482294
goto b
u:am= *_i32(a,uint32(K))
an= *_i32(a,uint32(am)+16)
ao= *_i32(a,uint32(an)+4)
c=ao+20
goto b
n:J= *_i32(a,uint32(k))
al=int32(*_u8(a,uint32(J)+16))
K=J+8
L=al
goto o
E:Fn11511(m,3,8856387,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto c
d: *_i32(a,uint32(l1)+8)=3
goto c
F:aX= *_i32(a,uint32(b)+60)
aY=Fn13668(m,aX)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_u8(a,uint32(d-8))=uint8(aY)
goto d
D:aq= *_i32(a,uint32(b)+76)
d= *_i32(a,uint32(aq))
switch base.I32_wrap_i64(af)-1{case 0:case 1:goto G
case 2:goto H
case 3:goto I
default:goto F
}
u= *_i32(a,uint32(b)+60)
aC=int32(*_u8(a,uint32(u)+8))
if aC!=6{goto J
}
P=u
K:l= *_i32(a,uint32(P))
v=l+20
Q=9425719
w=0
R=int32(*_u8(a,uint32(v)))
if R==w{n=Q
o=w
goto e
}
x=l+21
e=Q
f=R
L:y=int32(*_u8(a,uint32(e)))
if y==0{goto M
}
if f==y{goto i
}
aG=Fn37838(m,f)
a=m.M
aH=Fn37838(m,y)
a=m.M
if aG==aH{goto i
}
n=e
o=f
e:aI=Fn37838(m,o)
a=m.M
aJ=int32(*_u8(a,uint32(n)))
aK=Fn37838(m,aJ)
a=m.M
if aI-aK==0{F=23642096
goto j
}
V=9272072
z=0
W=int32(*_u8(a,uint32(v)))
if W==z{p=V
q=z
goto f
}
A=l+21
g=V
h=W
N:B=int32(*_u8(a,uint32(g)))
if B==0{goto O
}
if h==B{goto k
}
aL=Fn37838(m,h)
a=m.M
aM=Fn37838(m,B)
a=m.M
if aL==aM{goto k
}
p=g
q=h
f:aN=Fn37838(m,q)
a=m.M
aO=int32(*_u8(a,uint32(p)))
aP=Fn37838(m,aO)
a=m.M
if aN-aP==0{F=23642108
goto j
}
aa=9370927
C=0
ab=int32(*_u8(a,uint32(v)))
if ab==C{r=aa
s=C
goto g
}
D=l+21
i=aa
j=ab
P:E=int32(*_u8(a,uint32(i)))
if E==0{goto Q
}
if j==E{goto l
}
aQ=Fn37838(m,j)
a=m.M
aR=Fn37838(m,E)
a=m.M
if aQ==aR{goto l
}
r=i
s=j
g:aS=Fn37838(m,s)
a=m.M
aT=int32(*_u8(a,uint32(r)))
aU=Fn37838(m,aT)
a=m.M
if aS-aU!=0{goto E
}
F=23642120
j:aV= *_i32(a,uint32(F))
*_i32(a,uint32(d-284))=aV
goto d
G:t= *_i32(a,uint32(b)+60)
az=int32(*_u8(a,uint32(t)+8))
if az==4{goto R
}
a3=Fn13641(m,t,0)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
G=a3
S:if uint64(G)<=2147483647{goto T
}
*_i32(a,uint32(b))=2147483647
Fn10898(m,0,2,9186140,b)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
I:au=int32(*_u8(a,uint32(d-10)))
if au==1{goto U
}
aw= *_i32(a,uint32(b)+60)
ax=Fn13668(m,aw)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_u8(a,uint32(d-9))=uint8(ax)
goto d
H:ar= *_i32(a,uint32(b)+60)
as=Fn13668(m,ar)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
*_u8(a,uint32(d-11))=uint8(as)
goto d
U:O=0
Fn13876(m,O,8846160,O)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto c
R:a2= *_i64(a,uint32(t))
G=a2
goto S
T: *_u32(a,uint32(d-36))=uint32(G)
goto d
J:aD=Fn13648(m,u)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD==0{goto c
}
aF= *_i32(a,uint32(b)+60)
P=aF
goto K
V:n=T
o=w
goto e
M:n=e
o=f
goto e
i:S=1
T=e+S
U=int32(*_u8(a,uint32(x)))
if U!=0{x=x+S
e=T
f=U
goto L
}
goto V
W:p=Y
q=z
goto f
O:p=g
q=h
goto f
k:X=1
Y=g+X
Z=int32(*_u8(a,uint32(A)))
if Z!=0{A=A+X
g=Y
h=Z
goto N
}
goto W
m:r=ad
s=C
goto g
Q:r=i
s=j
goto g
l:ac=1
ad=i+ac
ae=int32(*_u8(a,uint32(D)))
if ae!=0{D=D+ac
i=ad
j=ae
goto P
}
goto m
goto m
}
func Fn10423(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aH,b,N,aI,O,aJ,aK,h,aL,aM,c,aN,P,C,aO,u int32
var Q,R,S,aP,aQ,D,T,U,V,W,X,Y,Z,v,aR,g int32
var k,aS,aT,d,aU,aa,E,aV,w,ab,ac,ad,aW,aX,F,ae int32
var af,ag,ah,ai,aj,ak,x,aY,G,aZ,a0,i,a1,a2,a3,e int32
var a4,al,H,a5,y,am,an,ao,a6,a7,I,ap,aq,ar,as,at int32
var au,av,z,a8,j,a9,ba,bb,f,bc,aw,J,bd,A,ax,ay int32
var az,be,bf,K,aA,aB,aC,aD,aE,aF,aG,B,bg,bh,bi,bj int32
var q,bk,bl,bm,bn int32
var r,l,L,n,s,o,t,p int64
_=bi
aH=m.G0
b=aH-80
m.G0=b
*_i32(a,uint32(b)+68)=l0
N=Fn11440(m)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+72)=N
O=0
Fn13253(m,N,8,O,O)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn10424(m,b+68,l1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(b)+76)=l3
h=b+12
r=0
*_i64(a,uint32(h)+24)=r
*_i64(a,uint32(h)+16)=r
*_i64(a,uint32(h)+8)=r
*_i64(a,uint32(h)+32)=r
*_i32(a,uint32(h))=1
*_i64(a,uint32(h)+40)=r
*_i64(a,uint32(h)+48)=r
*_i32(a,uint32(h)+4)=l2
aL=Fn14388(m,l0,h)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
if aL==0{goto o
}
g=b+12
k=0
*_i32(a,uint32(g)+52)=k
L=0
*_i64(a,uint32(g)+44)=L
*_i32(a,uint32(g)+40)=k
*_i64(a,uint32(g)+32)=L
*_i32(a,uint32(g)+28)=k
*_i64(a,uint32(g)+20)=L
*_i32(a,uint32(g))=3
*_i32(a,uint32(g)+16)=k
*_i32(a,uint32(g)+12)=k
*_i32(a,uint32(g)+8)=k
*_i32(a,uint32(g)+4)=k
aS=Fn14388(m,l0,g)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if aS==0{goto p
}
G= -1
aZ=Fn10426(m,b+68,l1,0)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
if aZ== -1{q=G
goto b
}
i=b+12
s=0
*_i64(a,uint32(i)+24)=s
*_i64(a,uint32(i)+16)=s
*_i64(a,uint32(i)+8)=s
*_i64(a,uint32(i)+32)=s
*_i32(a,uint32(i))=4
*_i64(a,uint32(i)+40)=s
*_i64(a,uint32(i)+48)=s
*_i32(a,uint32(i)+4)=0
a1= *_i32(a,uint32(b)+68)
a2=Fn14388(m,a1,i)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
if a2==0{goto q
}
j=b+12
*_i32(a,uint32(j)+28)=0
t=0
*_i64(a,uint32(j)+20)=t
*_i64(a,uint32(j)+12)=t
*_i64(a,uint32(j)+4)=t
*_i64(a,uint32(j)+32)=t
*_i32(a,uint32(j))=2
*_i64(a,uint32(j)+40)=t
*_i64(a,uint32(j)+48)=t
a9= *_i32(a,uint32(b)+68)
ba=Fn14388(m,a9,j)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
if ba==0{goto r
}
bh= *_i32(a,uint32(b)+68)
bi=Fn14424(m,bh)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
q=0
b:bk= *_i32(a,uint32(b)+72)
Fn13313(m,bk)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm= *_i32(a,uint32(b)+72)
Fn11459(m,bm)
a=m.M
bn=m.ExcPending
if bn==0{m.G0=b+80
return q
}
a:return 0
o:c=b+12
aN= *_i32(a,uint32(c))
switch aN-3{case 0:goto s
default:case 2:goto t
case 3:goto u
case 4:goto v
case 6:goto w
}
c:l=0
*_i64(a,uint32(c)+48)=l
*_i64(a,uint32(c)+40)=l
*_i64(a,uint32(c)+32)=l
*_i64(a,uint32(c)+24)=l
*_i64(a,uint32(c)+16)=l
*_i64(a,uint32(c)+8)=l
*_i64(a,uint32(c))=l
Fn10425(m,b+68)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
q= -1
goto b
g:Fn38023(m,v)
a=m.M
goto c
h:Z= *_i32(a,uint32(c)+8)
if Z==0{goto c
}
v=Z
goto g
w:Y= *_i32(a,uint32(c)+4)
if Y==0{goto h
}
Fn38023(m,Y)
a=m.M
goto h
v:X= *_i32(a,uint32(c)+4)
if X==0{goto h
}
Fn38023(m,X)
a=m.M
goto h
u:U= *_i32(a,uint32(c)+4)
if U!=0{goto x
}
y:V= *_i32(a,uint32(c)+8)
if V!=0{goto z
}
A:W= *_i32(a,uint32(c)+12)
if W!=0{v=W
goto g
}
goto c
t:T= *_i32(a,uint32(c)+4)
if T!=0{v=T
goto g
}
goto c
s:P= *_i32(a,uint32(c)+4)
if P!=0{goto B
}
C:C= *_i32(a,uint32(c)+8)
aO= *_i32(a,uint32(c)+12)
if C!=aO{goto D
}
D=C
E:if D!=0{v=D
goto g
}
goto c
B:Fn38023(m,P)
a=m.M
goto C
D:u=C
F:Q= *_i32(a,uint32(u))
if Q!=0{goto G
}
H:R= *_i32(a,uint32(u+4))
if R!=0{goto I
}
J:S=u+8
aP= *_i32(a,uint32(c)+12)
if S!=aP{u=S
goto F
}
aQ= *_i32(a,uint32(c)+8)
D=aQ
goto E
G:Fn38023(m,Q)
a=m.M
goto H
I:Fn38023(m,R)
a=m.M
goto J
x:Fn38023(m,U)
a=m.M
goto y
z:Fn38023(m,V)
a=m.M
goto A
p:d=b+12
aU= *_i32(a,uint32(d))
switch aU-3{case 0:goto K
default:case 2:goto L
case 3:goto M
case 4:goto N
case 6:goto O
}
d:n=0
*_i64(a,uint32(d)+48)=n
*_i64(a,uint32(d)+40)=n
*_i64(a,uint32(d)+32)=n
*_i64(a,uint32(d)+24)=n
*_i64(a,uint32(d)+16)=n
*_i64(a,uint32(d)+8)=n
*_i64(a,uint32(d))=n
Fn10425(m,b+68)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
q= -1
goto b
i:Fn38023(m,x)
a=m.M
goto d
j:ak= *_i32(a,uint32(d)+8)
if ak==0{goto d
}
x=ak
goto i
O:aj= *_i32(a,uint32(d)+4)
if aj==0{goto j
}
Fn38023(m,aj)
a=m.M
goto j
N:ai= *_i32(a,uint32(d)+4)
if ai==0{goto j
}
Fn38023(m,ai)
a=m.M
goto j
M:af= *_i32(a,uint32(d)+4)
if af!=0{goto P
}
Q:ag= *_i32(a,uint32(d)+8)
if ag!=0{goto R
}
S:ah= *_i32(a,uint32(d)+12)
if ah!=0{x=ah
goto i
}
goto d
L:ae= *_i32(a,uint32(d)+4)
if ae!=0{x=ae
goto i
}
goto d
K:aa= *_i32(a,uint32(d)+4)
if aa!=0{goto T
}
U:E= *_i32(a,uint32(d)+8)
aV= *_i32(a,uint32(d)+12)
if E!=aV{goto V
}
F=E
W:if F!=0{x=F
goto i
}
goto d
T:Fn38023(m,aa)
a=m.M
goto U
V:w=E
X:ab= *_i32(a,uint32(w))
if ab!=0{goto Y
}
Z:ac= *_i32(a,uint32(w+4))
if ac!=0{goto aa
}
ab:ad=w+8
aW= *_i32(a,uint32(d)+12)
if ad!=aW{w=ad
goto X
}
aX= *_i32(a,uint32(d)+8)
F=aX
goto W
Y:Fn38023(m,ab)
a=m.M
goto Z
aa:Fn38023(m,ac)
a=m.M
goto ab
P:Fn38023(m,af)
a=m.M
goto Q
R:Fn38023(m,ag)
a=m.M
goto S
q:e=b+12
a4= *_i32(a,uint32(e))
switch a4-3{case 0:goto ac
default:case 2:goto ad
case 3:goto ae
case 4:goto af
case 6:goto ag
}
e:o=0
*_i64(a,uint32(e)+48)=o
*_i64(a,uint32(e)+40)=o
*_i64(a,uint32(e)+32)=o
*_i64(a,uint32(e)+24)=o
*_i64(a,uint32(e)+16)=o
*_i64(a,uint32(e)+8)=o
*_i64(a,uint32(e))=o
Fn10425(m,b+68)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
q=G
goto b
k:Fn38023(m,z)
a=m.M
goto e
l:av= *_i32(a,uint32(e)+8)
if av==0{goto e
}
z=av
goto k
ag:au= *_i32(a,uint32(e)+4)
if au==0{goto l
}
Fn38023(m,au)
a=m.M
goto l
af:at= *_i32(a,uint32(e)+4)
if at==0{goto l
}
Fn38023(m,at)
a=m.M
goto l
ae:aq= *_i32(a,uint32(e)+4)
if aq!=0{goto ah
}
ai:ar= *_i32(a,uint32(e)+8)
if ar!=0{goto aj
}
ak:as= *_i32(a,uint32(e)+12)
if as!=0{z=as
goto k
}
goto e
ad:ap= *_i32(a,uint32(e)+4)
if ap!=0{z=ap
goto k
}
goto e
ac:al= *_i32(a,uint32(e)+4)
if al!=0{goto al
}
am:H= *_i32(a,uint32(e)+8)
a5= *_i32(a,uint32(e)+12)
if H!=a5{goto an
}
I=H
ao:if I!=0{z=I
goto k
}
goto e
al:Fn38023(m,al)
a=m.M
goto am
an:y=H
ap:am= *_i32(a,uint32(y))
if am!=0{goto aq
}
ar:an= *_i32(a,uint32(y+4))
if an!=0{goto as
}
at:ao=y+8
a6= *_i32(a,uint32(e)+12)
if ao!=a6{y=ao
goto ap
}
a7= *_i32(a,uint32(e)+8)
I=a7
goto ao
aq:Fn38023(m,am)
a=m.M
goto ar
as:Fn38023(m,an)
a=m.M
goto at
ah:Fn38023(m,aq)
a=m.M
goto ai
aj:Fn38023(m,ar)
a=m.M
goto ak
r:f=b+12
bc= *_i32(a,uint32(f))
switch bc-3{case 0:goto au
default:case 2:goto av
case 3:goto aw
case 4:goto ax
case 6:goto ay
}
f:p=0
*_i64(a,uint32(f)+48)=p
*_i64(a,uint32(f)+40)=p
*_i64(a,uint32(f)+32)=p
*_i64(a,uint32(f)+24)=p
*_i64(a,uint32(f)+16)=p
*_i64(a,uint32(f)+8)=p
*_i64(a,uint32(f))=p
Fn10425(m,b+68)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
q=G
goto b
m:Fn38023(m,B)
a=m.M
goto f
n:aG= *_i32(a,uint32(f)+8)
if aG==0{goto f
}
B=aG
goto m
ay:aF= *_i32(a,uint32(f)+4)
if aF==0{goto n
}
Fn38023(m,aF)
a=m.M
goto n
ax:aE= *_i32(a,uint32(f)+4)
if aE==0{goto n
}
Fn38023(m,aE)
a=m.M
goto n
aw:aB= *_i32(a,uint32(f)+4)
if aB!=0{goto az
}
aA:aC= *_i32(a,uint32(f)+8)
if aC!=0{goto aB
}
aC:aD= *_i32(a,uint32(f)+12)
if aD!=0{B=aD
goto m
}
goto f
av:aA= *_i32(a,uint32(f)+4)
if aA!=0{B=aA
goto m
}
goto f
au:aw= *_i32(a,uint32(f)+4)
if aw!=0{goto aD
}
aE:J= *_i32(a,uint32(f)+8)
bd= *_i32(a,uint32(f)+12)
if J!=bd{goto aF
}
K=J
aG:if K!=0{B=K
goto m
}
goto f
aD:Fn38023(m,aw)
a=m.M
goto aE
aF:A=J
aH:ax= *_i32(a,uint32(A))
if ax!=0{goto aI
}
aJ:ay= *_i32(a,uint32(A+4))
if ay!=0{goto aK
}
aL:az=A+8
be= *_i32(a,uint32(f)+12)
if az!=be{A=az
goto aH
}
bf= *_i32(a,uint32(f)+8)
K=bf
goto aG
aI:Fn38023(m,ax)
a=m.M
goto aJ
aK:Fn38023(m,ay)
a=m.M
goto aL
az:Fn38023(m,aB)
a=m.M
goto aA
aB:Fn38023(m,aC)
a=m.M
goto aC
}
func Fn10542(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int64)int32{a:=m.M
var A,L,aq,ar,as,N,b,at,c,o,d,B,O,P,au,p int32
var h,Q,q,R,S,T,C,U,i,e,D,r,V,E,W,av int32
var s,j,X,t,Y,Z,aa,F,ab,k,f,u,ac,G,ad,aw int32
var v,l,ae,w,af,ag,ah,H,ai,g,x,aj,I,ak,ax,y int32
var n,al,z,am,an,ao,J,ap,ay,az,aA,aB,aC,aD,aE,aF int32
var aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb int32
var bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,K int32
A=0
*_i32(a,uint32(l1))=A
if uint32(l7)<=19{L= *_i32(a,uint32(l2)+136)
aq= *_i32(a,uint32(L)+556)
ar= *_i32(a,uint32(aq)+4)
m.T0[ar].(func(*base.Module,int32,int32,int32,int32))(m,L,2027,9431854,8949793)
a=m.M
as=m.ExcPending
if as!=0{return 0
}
return 0
}
if l4==0{K=A
}else{if l5==0{K=A
}else{N=20
b=Fn38022(m,N)
a=m.M
*_i32(a,uint32(l1))=N
at=m.G0
c=at-144
m.G0=c
o=c+52
*_i32(a,uint32(o)+24)=0
*_i64(a,uint32(o)+16)=3285377520
*_i64(a,uint32(o)+8)=1167088121787636990
*_i64(a,uint32(o))= -1167088121787636991
d=c+52
B= *_i32(a,uint32(d)+20)
O=3
P=B+l5<<(uint(O)%32)
*_i32(a,uint32(d)+20)=P
au= *_i32(a,uint32(d)+24)
*_i32(a,uint32(d)+24)=au+base.B2i32(uint32(P)<uint32(B))+int32(uint32(l5)>>29)
p=int32(uint32(B)>>(uint(O)%32))&63
h=64-p
if uint32(h)<=uint32(l5){Q=c+80
if h!=0{base.MemoryCopy(m,Q+p,l4,h)
}else{}
Fn9191(m,d,Q)
a=m.M
if uint32(p^127)<uint32(l5){q=h
for{Fn9191(m,d,l4+q)
a=m.M
R=q- -64
if uint32(q+127)<uint32(l5){q=R
continue
}
break
break
}
S=R
}else{S=h
}
T=0
C=S
}else{T=p
C=0
}
U=l5-C
if U!=0{base.MemoryCopy(m,d+T+28,l4+C,U)
}else{}
i=c+52
Fn9192(m,c+32,i)
a=m.M
*_i32(a,uint32(i)+24)=0
*_i64(a,uint32(i)+16)=3285377520
*_i64(a,uint32(i)+8)=1167088121787636990
*_i64(a,uint32(i))= -1167088121787636991
e=c+52
D=c+32
r=20
V=0
E= *_i32(a,uint32(e)+20)
W=E+160
*_i32(a,uint32(e)+20)=W
av= *_i32(a,uint32(e)+24)
*_i32(a,uint32(e)+24)=av+base.B2i32(uint32(W)<uint32(E))+V
s=int32(uint32(E)>>3)&63
j=64-s
if uint32(j)<=uint32(r){X=c+80
if j!=0{base.MemoryCopy(m,X+s,D,j)
}else{}
Fn9191(m,e,X)
a=m.M
if uint32(s^127)<uint32(r){t=j
for{Fn9191(m,e,D+t)
a=m.M
Y=t- -64
if uint32(t+127)<uint32(r){t=Y
continue
}
break
break
}
Z=Y
}else{Z=j
}
aa=0
F=Z
}else{aa=s
F=V
}
ab=r-F
if ab!=0{base.MemoryCopy(m,e+aa+28,D+F,ab)
}else{}
k=c+52
Fn9192(m,c,k)
a=m.M
*_i32(a,uint32(k)+24)=0
*_i64(a,uint32(k)+16)=3285377520
*_i64(a,uint32(k)+8)=1167088121787636990
*_i64(a,uint32(k))= -1167088121787636991
f=c+52
u=20
ac=0
G= *_i32(a,uint32(f)+20)
ad=G+160
*_i32(a,uint32(f)+20)=ad
aw= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=aw+base.B2i32(uint32(ad)<uint32(G))+ac
v=int32(uint32(G)>>3)&63
l=64-v
if uint32(l)<=uint32(u){ae=c+80
if l!=0{base.MemoryCopy(m,ae+v,l6,l)
}else{}
Fn9191(m,f,ae)
a=m.M
if uint32(v^127)<uint32(u){w=l
for{Fn9191(m,f,l6+w)
a=m.M
af=w- -64
if uint32(w+127)<uint32(u){w=af
continue
}
break
break
}
ag=af
}else{ag=l
}
ah=0
H=ag
}else{ah=v
H=ac
}
ai=u-H
if ai!=0{base.MemoryCopy(m,f+ah+28,l6+H,ai)
}else{}
g=c+52
x=20
aj=0
I= *_i32(a,uint32(g)+20)
ak=I+160
*_i32(a,uint32(g)+20)=ak
ax= *_i32(a,uint32(g)+24)
*_i32(a,uint32(g)+24)=ax+base.B2i32(uint32(ak)<uint32(I))+aj
y=int32(uint32(I)>>3)&63
n=64-y
if uint32(n)<=uint32(x){al=c+80
if n!=0{base.MemoryCopy(m,al+y,c,n)
}else{}
Fn9191(m,g,al)
a=m.M
if uint32(y^127)<uint32(x){z=n
for{Fn9191(m,g,c+z)
a=m.M
am=z- -64
if uint32(z+127)<uint32(x){z=am
continue
}
break
break
}
an=am
}else{an=n
}
ao=0
J=an
}else{ao=y
J=aj
}
ap=x-J
if ap!=0{base.MemoryCopy(m,g+ao+28,c+J,ap)
}else{}
Fn9192(m,b,c+52)
a=m.M
ay=int32(*_u8(a,uint32(c)+32))
az=int32(*_u8(a,uint32(b)))
aA=ay^az
*_u8(a,uint32(b))=uint8(aA)
aB=int32(*_u8(a,uint32(c)+33))
aC=int32(*_u8(a,uint32(b)+1))
aD=aB^aC
*_u8(a,uint32(b)+1)=uint8(aD)
aE=int32(*_u8(a,uint32(c)+34))
aF=int32(*_u8(a,uint32(b)+2))
aG=aE^aF
*_u8(a,uint32(b)+2)=uint8(aG)
aH=int32(*_u8(a,uint32(c)+35))
aI=int32(*_u8(a,uint32(b)+3))
aJ=aH^aI
*_u8(a,uint32(b)+3)=uint8(aJ)
aK=int32(*_u8(a,uint32(c)+36))
aL=int32(*_u8(a,uint32(b)+4))
aM=aK^aL
*_u8(a,uint32(b)+4)=uint8(aM)
aN=int32(*_u8(a,uint32(c)+37))
aO=int32(*_u8(a,uint32(b)+5))
aP=aN^aO
*_u8(a,uint32(b)+5)=uint8(aP)
aQ=int32(*_u8(a,uint32(c)+38))
aR=int32(*_u8(a,uint32(b)+6))
aS=aQ^aR
*_u8(a,uint32(b)+6)=uint8(aS)
aT=int32(*_u8(a,uint32(c)+39))
aU=int32(*_u8(a,uint32(b)+7))
aV=aT^aU
*_u8(a,uint32(b)+7)=uint8(aV)
aW=int32(*_u8(a,uint32(c)+40))
aX=int32(*_u8(a,uint32(b)+8))
aY=aW^aX
*_u8(a,uint32(b)+8)=uint8(aY)
aZ=int32(*_u8(a,uint32(c)+41))
a0=int32(*_u8(a,uint32(b)+9))
a1=aZ^a0
*_u8(a,uint32(b)+9)=uint8(a1)
a2=int32(*_u8(a,uint32(c)+42))
a3=int32(*_u8(a,uint32(b)+10))
a4=a2^a3
*_u8(a,uint32(b)+10)=uint8(a4)
a5=int32(*_u8(a,uint32(c)+43))
a6=int32(*_u8(a,uint32(b)+11))
a7=a5^a6
*_u8(a,uint32(b)+11)=uint8(a7)
a8=int32(*_u8(a,uint32(c)+44))
a9=int32(*_u8(a,uint32(b)+12))
ba=a8^a9
*_u8(a,uint32(b)+12)=uint8(ba)
bb=int32(*_u8(a,uint32(c)+45))
bc=int32(*_u8(a,uint32(b)+13))
bd=bb^bc
*_u8(a,uint32(b)+13)=uint8(bd)
be=int32(*_u8(a,uint32(c)+46))
bf=int32(*_u8(a,uint32(b)+14))
bg=be^bf
*_u8(a,uint32(b)+14)=uint8(bg)
bh=int32(*_u8(a,uint32(c)+47))
bi=int32(*_u8(a,uint32(b)+15))
bj=bh^bi
*_u8(a,uint32(b)+15)=uint8(bj)
bk=int32(*_u8(a,uint32(c)+48))
bl=int32(*_u8(a,uint32(b)+16))
bm=bk^bl
*_u8(a,uint32(b)+16)=uint8(bm)
bn=int32(*_u8(a,uint32(c)+49))
bo=int32(*_u8(a,uint32(b)+17))
bp=bn^bo
*_u8(a,uint32(b)+17)=uint8(bp)
bq=int32(*_u8(a,uint32(c)+50))
br=int32(*_u8(a,uint32(b)+18))
bs=bq^br
*_u8(a,uint32(b)+18)=uint8(bs)
bt=int32(*_u8(a,uint32(c)+51))
bu=int32(*_u8(a,uint32(b)+19))
bv=bt^bu
*_u8(a,uint32(b)+19)=uint8(bv)
m.G0=c+144
K=b
}
}
return K
}
func Fn11140(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,c,l,b,d,A,n,o,p,e,B,g,C,D,f,E int32
var q,r,s,t,F,G,i,u,v,w,h,H,x,I,y,J int32
var K,z,L,N,O,j int32
k= -1
c= *_i32(a,uint32(l0)+4)
l= *_i32(a,uint32(c)+8)
if l&1!=0{j=k
goto a
}
b= *_i32(a,uint32(c))
d= *_i32(a,uint32(b)+16)
if l&4==0{goto f
}
*_i32(a,uint32(c)+4)=d
n=d
g:o= *_i32(a,uint32(b)+4)
p=o&64
e=l2+n
if uint32(d)<uint32(e){goto h
}
if p==0{goto i
}
j:h=Fn11462(m,(d+28)&-8)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
*_i32(a,uint32(h)+16)=d
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=94489280513
x=h+20
if d!=0{goto k
}
l:I=0
*_u8(a,uint32(x+d))=uint8(I)
y=h
m: *_i32(a,uint32(c))=y
c:if l2==0{goto n
}
if l2!=0{goto o
}
p:z= *_i32(a,uint32(c))
L= *_i32(a,uint32(z)+16)
N=0
*_u8(a,uint32(z+L)+20)=uint8(N)
O= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=O+l2
j=l2
a:return j
f:A= *_i32(a,uint32(c)+4)
n=A
goto g
h:if p!=0{goto d
}
B= *_i32(a,uint32(b))
if B!=1{goto d
}
g=Fn11479(m,b,1,e,24)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
if g==0{j=k
goto a
}
*_i64(a,uint32(g)+8)=0
*_i32(a,uint32(g)+16)=e
D= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=D& -513
i=g
e: *_i32(a,uint32(c))=i
u= *_i32(a,uint32(c)+4)
if uint32(u)<=uint32(d){goto c
}
v=u-d
if v==0{goto c
}
base.MemoryFill(m,i+d+20,int32(0),v)
goto c
d:f=Fn11474(m,(e+28)&-8)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if f==0{j=k
goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f))=94489280513
*_i64(a,uint32(f)+8)=0
q= *_i32(a,uint32(b)+16)
if uint32(e)<uint32(q){goto q
}
r=q
r:s=r+1
if s!=0{goto s
}
t:F=int32(*_u8(a,uint32(b)+4))
if F&64!=0{i=f
goto e
}
G= *_i32(a,uint32(b))
*_i32(a,uint32(b))=G-1
i=f
goto e
b:return 0
q:r=e
goto r
s:t=20
base.MemoryCopy(m,f+t,b+t,s)
goto t
u: *_i64(a,uint32(b)+8)=0
*_i32(a,uint32(b)+4)=o& -577
y=b
goto m
i:w= *_i32(a,uint32(b))
if uint32(w)<2{goto u
}
*_i32(a,uint32(b))=w-1
goto j
k:base.MemoryCopy(m,x,b+20,d)
goto l
n:return 0
o:J= *_i32(a,uint32(c))
K= *_i32(a,uint32(c)+4)
base.MemoryCopy(m,J+K+20,l1,l2)
goto p
}
func Fn11424(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,i,b,J,K,L,j,k,t,e,u,l,v,w,x,c int32
var d,n,y,o,z,p,q,A,B,C,r,f,D,E,F,N int32
var h,g,G,H,I int32
s=l1<<2
i= *_i32(a,uint32(s)+uint32(_consts[100]))
b=Fn11455(m,l0,i)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if b==0{goto c
}
j=b& -2097152
k=int32(uint32(b)>>12)&511
*_i32(a,uint32(j|k<<2)+432)=l1| -2147483648
t=1
if t<<(uint(l1)%32)&1072889856==0{goto a
}
e=l1| -1073741824
u=2
if uint32(i)<=uint32(u){goto d
}
l=i
e:v=l-1
w=3
x=v&w
if uint32(w)<=uint32(l-2){goto f
}
o=t
g:z=2
p=o<<(uint(z)%32)+k<<(uint(z)%32)+j+432
q=o<<16
A=x
h: *_i32(a,uint32(p))=q|e
B=A-1
if B!=0{p=p+4
q=q+65536
A=B
goto h
}
a:C=2
r=l1<<(uint(C)%32)
f= *_i32(a,uint32(r)+uint32(_consts[101]))
D=b+f
*_i32(a,uint32(l0+r)+20)=D
E= *_i32(a,uint32(r)+uint32(_consts[102]))
F=1
N= *_i32(a,uint32(l0)+16)
h=0
i:g=b+f<<(uint(F)%32)+h
*_i32(a,uint32(h+D))=g
G=g-4
H=8
*_i32(a,uint32(G))=G^(int32(uint32((g^base.I32_rotr(g,int32(16)))&-16711936)>>(uint(H)%32))^base.I32_rotr(g,H)^N)
I=h+f
if f*(E-C)!=I{h=I
goto i
}
*_i32(a,uint32(b+f*(E-F)))=0
return b
b:return 0
c:K= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(s)+uint32(_consts[101]))
*_i32(a,uint32(l0)+8)=K-L
return b
d:l=u
goto e
f:c=j+k<<2
d=262144
n=0
j: *_i32(a,uint32(c+448))=d|e
*_i32(a,uint32(c+444))=d-65536|e
*_i32(a,uint32(c+440))=d-131072|e
*_i32(a,uint32(c+436))=d-196608|e
y=n+4
if v&-4!=y{c=c+16
d=d+262144
n=y
goto j
}
if x==0{goto a
}
o=n+5
goto g
}
func Fn11915(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var x,b,y,k,g,z,A,B,C,D,l,E,n,F,G,H int32
var I,J,K,o,L,p,N,O,P,Q,R,c,S,T,d,q int32
var U,V,r,W,s,X,t,u,e,Y,v,h,i,j,Z,aa int32
var w,ab,ac int32
var ad,ae,af,ag,ah,ai,f,aj,ak,al,am,an int64
_,_,_,_=A,G,I,S
x=m.G0
b=x-48
m.G0=b
y= *(*int32)(unsafe.Add(a,_consts[103]))
if y==1{goto l
}
d= *(*int32)(unsafe.Add(a,_consts[104]))
f=base.I64_extend_i32_u(l1)
q=0
U=int32(*_u8(a,uint32(d)+8))
if U&4!=0{goto m
}
s= *_i32(a,uint32(d)+16)
X= *_i32(a,uint32(d)+12)
t= *_i32(a,uint32(s+(X|base.I32_wrap_i64(f))<<2))
if t== -1{h=q
goto b
}
u=t
n:e=u+s
ak= *_i64(a,uint32(e)+16)
if ak!=f{goto d
}
Y= *_i32(a,uint32(e)+24)
if Y!=0{goto d
}
i=e
e:j= *_i32(a,uint32(i))
al= *_i64(a,uint32(j))
*_i64(a,uint32(l0))=al
am= *_i64(a,uint32(j)+16)
*_i64(a,uint32(l0)+16)=am
an= *_i64(a,uint32(j)+8)
*_i64(a,uint32(l0)+8)=an
Z=int32(*_u8(a,uint32(l0)))
if Z!=1{goto c
}
aa=int32(*_u8(a,uint32(l0)+17))
if aa==0{goto c
}
w= *_i32(a,uint32(l0)+8)
ab= *_i32(a,uint32(w))
*_i32(a,uint32(w))=ab+1
c:m.G0=b+48
return
f:Fn11863(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
l: *(*int32)(unsafe.Add(a,_consts[103]))=0
k= *(*int32)(unsafe.Add(a,_consts[105]))
g=int32(*_u16(a,uint32(l1)))
switch g-512{case 0,1,2,3,4,38:goto g
case 5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37:goto h
default:}
if uint32(g-768)<3{goto g
}
if g!=256{goto h
}
g:if uint32(b)<=uint32(k){goto f
}
z= *(*int32)(unsafe.Add(a,_consts[106]))
A=Fn11900(m,l0,l1,l2,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
l=z
o:Fn11892(m,l,l0,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
n=1
*(*int32)(unsafe.Add(a,_consts[103]))=n
F=int32(*_u8(a,uint32(l0)))
switch F-n{case 0:goto p
case 1:goto q
default:case 3:goto r
}
i:ad= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+24)=ad
ae= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+16)=ae
af= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+8)=af
j:p= *(*int32)(unsafe.Add(a,_consts[104]))
N=int32(*_u8(a,uint32(p)+4))
if N&128!=0{goto s
}
Q=Fn11436(m)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
c=Q
t:ag= *_i64(a,uint32(b)+24)
*_i64(a,uint32(c)+16)=ag
ah= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=ah
ai= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=ai
*_i32(a,uint32(b)+40)=13
*_i32(a,uint32(b)+32)=c
S=Fn13303(m,p,base.I64_extend_i32_u(l1),b+32)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
h:if uint32(b)<=uint32(k){goto f
}
C= *(*int32)(unsafe.Add(a,_consts[106]))
Fn11891(m,l0,l1)
a=m.M
D=m.ExcPending
if D==0{l=C
goto o
}
a:return
p:K=int32(*_u8(a,uint32(l0)+17))
if K==0{goto i
}
o= *_i32(a,uint32(l0)+8)
L= *_i32(a,uint32(o))
*_i32(a,uint32(o))=L+1
goto i
q:I=Fn11887(m,b+8,167,l0,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto j
r:G=Fn11847(m,b+8,167,l0,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto j
s:O=Fn11413(m,24)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
c=O
goto t
b:i=h
goto e
m:aj=int64(*_u32(a,uint32(d)+20))
if uint64(f)<uint64(aj){goto u
}
v:i=0
goto e
u:V= *_i32(a,uint32(d)+16)
r=V+base.I32_wrap_i64(f)<<4
W=int32(*_u8(a,uint32(r)+8))
if W!=0{h=r
goto b
}
goto v
k:h=q
goto b
d:v= *_i32(a,uint32(e)+12)
if v!= -1{u=v
goto n
}
goto k
goto k
}
func Fn12613(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,c,A,B,C,D,b,f,g,p,q,E,r,h int32
var F,G,s,H,d,j,I,J,k,K,L,N,e,O,P,i int32
var Q,R,S,T,U,l,t,n,V,W,X,Y,u,Z,aa,ab int32
var o,ac,v,ad,w,ae,af,ag int32
var ah int64
x=m.G0
y=m.G4
if x-y<65536{goto g
}
z=m.G0
c=z-16
m.G0=c
*_i32(a,uint32(l0))=l1
A= *_i32(a,uint32(l1)+16)
B= *_i32(a,uint32(l1)+4)
C= *_i32(a,uint32(l1)+8)
D= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(c)+8)=0
*_i64(a,uint32(c))=0
b=l0+D
f=l0+C
g=l0+B
p=int32(*_u8(a,uint32(g)+8))
if p!=8{goto h
}
r=g
i:h= *_i32(a,uint32(r))
F=int32(*_u8(a,uint32(f)+8))
if F==6{goto j
}
s=Fn13655(m,f)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
d=s
j=s
k:I= *_i32(a,uint32(h)+20)
J= *_i32(a,uint32(I)+36)
k=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,h,j,1,c)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
if k==0{goto l
}
U=int32(*_u8(a,uint32(k)+8))
if U!=15{l=k
goto d
}
*_i32(a,uint32(b)+8)=15
a:if d==0{goto c
}
X=int32(*_u8(a,uint32(d)+4))
if X&64!=0{goto c
}
Y= *_i32(a,uint32(d))
u=Y-1
*_i32(a,uint32(d))=u
if u!=0{goto c
}
Fn11415(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
c:ab= *_i32(a,uint32(l1)+8)
o=l0+ab
ac=int32(*_u8(a,uint32(o)+9))
if ac==0{goto e
}
v= *_i32(a,uint32(o))
ad= *_i32(a,uint32(v))
w=ad-1
*_i32(a,uint32(v))=w
if w!=0{goto e
}
ae= *_i32(a,uint32(o))
Fn13802(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
e:ag= *_i32(a,uint32(l0))
m.G0=c+16
return ag+28
g:base.Wasm_trap_unreachable()
for{}
f:Fn12307(m,g,f,l1,l0)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
*_i32(a,uint32(b)+8)=15
goto c
d: *_i32(a,uint32(b)+8)=12
*_i32(a,uint32(b))=l
t=A&3
if t==0{goto a
}
n= *_i32(a,uint32(c)+8)
if n==0{goto a
}
V= *_i32(a,uint32(n)+28)
if V&33554431==0{goto a
}
Fn12089(m,b,l,n,t)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
goto a
h:if p!=10{goto f
}
q= *_i32(a,uint32(g))
E=int32(*_u8(a,uint32(q)+16))
if E!=8{goto f
}
r=q+8
goto i
j:G= *_i32(a,uint32(f))
d=0
j=G
goto k
b:return 0
l:L= *_i32(a,uint32(h)+20)
N= *_i32(a,uint32(L)+20)
e=m.T0[N].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,h,j,1,c,b)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
if b==e{goto m
}
T= *(*int32)(unsafe.Add(a,_consts[23]))
if T==0{l=e
goto d
}
*_i32(a,uint32(b)+8)=15
goto a
m:P=int32(*_u8(a,uint32(e)+8))
if P!=10{goto a
}
i= *_i32(a,uint32(e))
Q= *_i32(a,uint32(i))
if Q!=1{goto a
}
ah= *_i64(a,uint32(i)+8)
R= *_i32(a,uint32(i)+16)
*_i32(a,uint32(e)+8)=R
*_i64(a,uint32(e))=ah
Fn11458(m,i)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
goto a
goto a
}
func Fn12770(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var L,N,O,P,b,Q,R,t,S,T,k,u,v,U,V,W int32
var X,c,Y,Z,aa,ab,ac,ad,ae,af,ag,w,ah,l,ai,aj int32
var x,ak,d,al,am,y,z,f,an,A,ao,n,o,B,C,D int32
var g,E,h,F,ap,p,i,j,aq,G,ar,as,H,I,J,q int32
var at,r,au,av,e,K,aw,ax,ay,s,az int32
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
m.G0=O-32
*_i32(a,uint32(l0))=l1
P= *_i32(a,uint32(l1)+4)
b= *_i32(a,uint32(l0+P))
Q= *_i32(a,uint32(l0)+40)
R= *_i32(a,uint32(l1)+12)
t=Q+R
S= *_i32(a,uint32(t))
if b==S{goto i
}
k= *_i32(a,uint32(l1)+8)
u= *_i32(a,uint32(k))
v= *_i32(a,uint32(b)+300)
if v!=0{goto j
}
W=Fn13580(m,b,u,k+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=W
k:if c==0{goto l
}
ac=int32(*_u8(a,uint32(c)+6))
if ac&12!=0{goto d
}
ad= *_i32(a,uint32(c)+12)
ae=int32(*_u8(a,uint32(ad)+16))
if ae&2!=0{goto d
}
af= *_i32(a,uint32(l0)+40)
ag= *_i32(a,uint32(l1)+12)
w=af+ag
*_i32(a,uint32(w)+4)=c
*_i32(a,uint32(w))=b
d:ah=int32(*_u8(a,uint32(c)))
if ah!=2{d=c
goto b
}
l= *_i32(a,uint32(c)+36)
if l&1!=0{goto m
}
x=l
n:if x!=0{d=c
goto b
}
Fn12102(m,c)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d=c
b:al=int32(*_u8(a,uint32(d)+4))
if al&16!=0{p=b
i=0
goto e
}
am=int32(*_u8(a,uint32(l0)+24))
if am!=8{goto f
}
y=776
z= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(z)+16)
if b==f{goto o
}
an=int32(*_u8(a,uint32(b)+16))
if an&1!=0{goto p
}
D=f
q:g= *_i32(a,uint32(D)+8)
E=base.B2i32(g==b)
if g==b{h=E
goto c
}
if g!=0{D=g
goto q
}
h=E
c:F=h
r:if F==0{goto f
}
ap= *_i32(a,uint32(l0)+16)
p=ap
i=y
e:j= *_i32(a,uint32(l1)+16)
aq= *_i32(a,uint32(d)+44)
G=j+aq+3
ar=int32(*_u8(a,uint32(d)))
if ar!=1{goto s
}
J=G
t:q=J<<4
at= *(*int32)(unsafe.Add(a,_consts[107]))
r= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(at-r)<uint32(q){goto u
}
*(*int32)(unsafe.Add(a,_consts[108]))=r+q
e=r
K=i
v: *_i32(a,uint32(e)+28)=j
*_i32(a,uint32(e)+24)=K
*_i32(a,uint32(e)+16)=p
*_i32(a,uint32(e)+12)=d
aw= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=e
*_i32(a,uint32(e)+32)=aw
s=l1+28
g:az=m.G0
m.G0=az+32
return s
h:base.Wasm_trap_unreachable()
for{}
i:T= *_i32(a,uint32(t+4))
d=T
goto b
j:U=m.T0[v].(func(*base.Module,int32,int32)int32)(m,b,u)
a=m.M
V=m.ExcPending
if V==0{c=U
goto k
}
a:return 0
l:Y= *(*int32)(unsafe.Add(a,_consts[23]))
if Y==0{goto w
}
x:ab= *_i32(a,uint32(l0))
s=ab
goto g
w:Z= *_i32(a,uint32(k))
Fn12076(m,b,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto x
m:ai= *(*int32)(unsafe.Add(a,_consts[16]))
aj= *_i32(a,uint32(ai+l))
x=aj
goto n
f:Fn12077(m,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(l0))
s=ay
goto g
o:p=z
i=y
goto e
p:A= *_i32(a,uint32(f)+312)
if A==0{goto y
}
ao= *_i32(a,uint32(f)+328)
n=ao
o=A-1
z:B= *_i32(a,uint32(n))
C=base.B2i32(B==b)
if B==b{h=C
goto c
}
if o!=0{n=n+4
o=o-1
goto z
}
h=C
goto c
y:F=0
goto r
s:as= *_i32(a,uint32(d)+60)
H= *_i32(a,uint32(d)+20)
if uint32(H)<uint32(j){goto A
}
I=j
B:J=as+G-I
goto t
A:I=H
goto B
u:au=Fn12045(m,q)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
e=au
K=i|262144
goto v
}
func Fn12804(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var e,G,b,H,I,J,K,L,q,c,r,s,N,i,t,u int32
var f,O,g,j,v,k,P,Q,w,x,R,S,T,U,V,W int32
var X,Y,Z,aa,y,l,ab,z,A,h,ac,B,C,D,E,n int32
var ad,o,ae,af,d,F,ag,p int32
e=0
G=m.G0
b=G-32
m.G0=b
*_i32(a,uint32(l0))=l1
*_i32(a,uint32(b)+8)=e
H= *_i32(a,uint32(l1)+8)
I=Fn11607(m,H,e,e,e,b+12,b+8)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I!=0{goto h
}
S= *_i32(a,uint32(l1)+4)
T= *_i32(a,uint32(S))
*_i32(a,uint32(b))=T
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=U
Fn13878(m,8633979,b)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+8)
Fn11415(m,W)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0))
p=Y
b:m.G0=b+32
return p
c: *_i32(a,uint32(d)+28)=D
*_i32(a,uint32(d)+24)=F
*_i32(a,uint32(d)+16)=j
*_i32(a,uint32(d)+12)=c
ag= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=d
*_i32(a,uint32(d)+32)=ag
p=l1+28
goto b
d:n=E<<4
ad= *(*int32)(unsafe.Add(a,_consts[107]))
o= *(*int32)(unsafe.Add(a,_consts[108]))
if uint32(ad-o)<uint32(n){goto i
}
*(*int32)(unsafe.Add(a,_consts[108]))=o+n
d=o
F=g
goto c
e:ac= *_i32(a,uint32(c)+60)
B= *_i32(a,uint32(c)+20)
if uint32(B)<uint32(h){goto j
}
C=h
k:D=h
E=ac+A-C
goto d
f:l= *_i32(a,uint32(l1)+16)
ab= *_i32(a,uint32(c)+44)
z=l+ab+3
if y&255==1{D=l
E=z
goto d
}
A=z
h=l
goto e
l:Fn12102(m,c)
a=m.M
Z=m.ExcPending
if Z==0{aa=int32(*_u8(a,uint32(c)))
y=aa
goto f
}
a:return 0
h:K= *(*int32)(unsafe.Add(a,_consts[23]))
if K!=0{goto m
}
q= *_i32(a,uint32(b)+20)
c= *_i32(a,uint32(b)+12)
r= *_i32(a,uint32(c)+4)
if r&4194304!=0{goto n
}
f= *_i32(a,uint32(b)+24)
if f==0{goto o
}
O= *_i32(a,uint32(f))
*_i32(a,uint32(f))=O+1
g=35652360
j=f
g:v=int32(*_u8(a,uint32(c)))
if v!=2{y=v
goto f
}
k= *_i32(a,uint32(c)+36)
if k&1!=0{goto p
}
w=k
q:if w==0{goto l
}
x= *_i32(a,uint32(l1)+16)
R= *_i32(a,uint32(c)+44)
A=x+R+3
h=x
goto e
m:L= *_i32(a,uint32(l0))
p=L
goto b
n:s=c-48
N= *_i32(a,uint32(s))
*_i32(a,uint32(s))=N+1
i= *_i32(a,uint32(b)+24)
if i!=0{goto r
}
t=37748736
s:if i!=0{goto t
}
u=q
u:g=r&8388608|t
j=u
goto g
r:t=37749512
goto s
t:u=i
goto u
o:g=33554432
j=q
goto g
p:P= *(*int32)(unsafe.Add(a,_consts[16]))
Q= *_i32(a,uint32(P+k))
w=Q
goto q
j:C=B
goto k
i:ae=Fn12045(m,n)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d=ae
F=g|262144
goto c
}
func Fn13152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,Q,f,s,t,u,R,j,S,c,T,U,v,V,W,X int32
var k,Y,w,Z,x,y,aa,z,A,g,ab,B,l,d,C,D int32
var E,ac,n,F,ad,h,ae,G,af,ag,o,ah,H,ai,I,J int32
var aj,K,ak,al,p,am,L,an,N,ao,ap,aq,q,ar,O,as int32
var P,i,at,au,av,r int32
var e,aw,ax,ay int64
b= *_i32(a,uint32(l1)+8)
Q= *_i32(a,uint32(l1)+4)
f=l0+Q
s=int32(*_u8(a,uint32(f)+8))
if s!=7{goto i
}
j=f
j:S=int32(*_u8(a,uint32(b)+8))
if S==4{goto k
}
*_i32(a,uint32(l0))=l1
Fn12572(m,j,b,1,l1,l0)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(l1)+4)
k=l0+X
Y=int32(*_u8(a,uint32(k)+9))
if Y==0{goto a
}
w= *_i32(a,uint32(k))
Z= *_i32(a,uint32(w))
x=Z-1
*_i32(a,uint32(w))=x
if x==0{i=k
goto c
}
a:av= *_i32(a,uint32(l0))
r=av
e:return r+28
c:at= *_i32(a,uint32(i))
Fn13802(m,at)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
goto a
d:ao= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ao)+8)=1
*_i32(a,uint32(l0))=l1
Fn12073(m,e)
a=m.M
ap=m.ExcPending
if ap!=0{goto b
}
aq= *_i32(a,uint32(l1)+4)
q=l0+aq
ar=int32(*_u8(a,uint32(q)+9))
if ar==0{goto a
}
O= *_i32(a,uint32(q))
as= *_i32(a,uint32(O))
P=as-1
*_i32(a,uint32(O))=P
if P!=0{goto a
}
i=q
goto c
f: *_i32(a,uint32(l0))=l1
aj= *_i32(a,uint32(b)+12)
if aj==1{goto l
}
K=0
m:Fn12576(m,J,b+K,l1,l0)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
al= *_i32(a,uint32(l1)+4)
p=l0+al
am=int32(*_u8(a,uint32(p)+9))
if am==0{goto a
}
L= *_i32(a,uint32(p))
an= *_i32(a,uint32(L))
N=an-1
*_i32(a,uint32(L))=N
if N!=0{goto a
}
i=p
goto c
i:if s!=10{J=f
goto f
}
t= *_i32(a,uint32(f))
u=t+8
R=int32(*_u8(a,uint32(t)+16))
if R!=7{J=u
goto f
}
j=u
goto j
g:C= *_i32(a,uint32(d)+8)
if C&65280==0{h=d
goto h
}
if C&255==10{goto n
}
n=d
o:F= *_i32(a,uint32(n))
ad= *_i32(a,uint32(F))
*_i32(a,uint32(F))=ad+1
h=n
h:ay= *_i64(a,uint32(h))
ae= *_i32(a,uint32(l1)+12)
G=l0+ae
af= *_i32(a,uint32(h)+8)
*_i32(a,uint32(G)+8)=af
*_i64(a,uint32(G))=ay
*_i32(a,uint32(l0))=l1
ag= *_i32(a,uint32(l1)+4)
o=l0+ag
ah=int32(*_u8(a,uint32(o)+9))
if ah==0{r=l1
goto e
}
H= *_i32(a,uint32(o))
ai= *_i32(a,uint32(H))
I=ai-1
*_i32(a,uint32(H))=I
if I==0{i=o
goto c
}
r=l1
goto e
p:y= *_i32(a,uint32(c)+16)
aa= *_i32(a,uint32(c)+12)
z= *_i32(a,uint32(y+(aa|base.I32_wrap_i64(e))<<2))
if z!= -1{goto q
}
r:l=0
s:if l==0{goto d
}
d=l
goto g
k:e= *_i64(a,uint32(b))
c= *_i32(a,uint32(j))
T=int32(*_u8(a,uint32(c)+8))
if T&4==0{goto p
}
aw=int64(*_u32(a,uint32(c)+20))
if uint64(aw)<=uint64(e){goto d
}
U= *_i32(a,uint32(c)+16)
v=U+base.I32_wrap_i64(e)<<4
V=int32(*_u8(a,uint32(v)+8))
if V!=0{d=v
goto g
}
goto d
b:return 0
q:A=z
t:g=A+y
ax= *_i64(a,uint32(g)+16)
if ax!=e{goto u
}
ab= *_i32(a,uint32(g)+24)
if ab==0{l=g
goto s
}
u:B= *_i32(a,uint32(g)+12)
if B!= -1{A=B
goto t
}
goto r
n:D= *_i32(a,uint32(d))
E=D+8
ac=int32(*_u8(a,uint32(D)+17))
if ac==0{h=E
goto h
}
n=E
goto o
l:K=16
goto m
}
func Fn13344(m*base.Module,l0 int32)int32{a:=m.M
var q,G,d,H,r,I,f,s,J,K,t,u,L,N,g,c int32
var O,v,P,k,w,Q,b,h,x,y,R,S,z,i,A,T int32
var e,U,V,W,l,B,n,X,C,Y,j,D,Z,o,aa,ab int32
var E,p int32
var ac,F int64
_=aa
q=0
G=m.G0
d=G-16
m.G0=d
H=int32(*_u8(a,uint32(l0)+8))
if H&4!=0{goto b
}
r= *_i32(a,uint32(l0)+20)
if r!=0{goto i
}
j:L=int32(*_u8(a,uint32(l0)+4))
if L&64!=0{p=l0
goto c
}
N= *_i32(a,uint32(l0))
*_i32(a,uint32(l0))=N+1
p=l0
c:m.G0=d+16
return p
b:g= *_i32(a,uint32(l0)+24)
c=Fn11440(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(c)+48)=501
*_i64(a,uint32(c)+40)=int64(-9223372036854775807-1)
*_i32(a,uint32(c)+32)=0
*_i64(a,uint32(c)+20)=0
*_i32(a,uint32(c)+16)=23707240
*_i64(a,uint32(c)+8)= -8589934584
*_i64(a,uint32(c))=30064771073
if uint32(g)<9{k=8
goto d
}
if 33554433<=uint32(g){goto k
}
k=int32(2)<<(uint(base.I32_clz(g-1)^31)%32)
d: *_i32(a,uint32(c)+28)=k
w= *_i32(a,uint32(l0)+20)
if w!=0{goto l
}
m:p=c
goto c
i:I= *_i32(a,uint32(l0)+16)
f=I+24
s=r<<5
n:J=int32(*_u8(a,uint32(f-16)))
if J!=0{goto o
}
p:t=32
u=s-t
if u!=0{f=f+t
s=u
goto n
}
goto j
o:K= *_i32(a,uint32(f))
if K==0{goto b
}
goto p
a:return 0
k: *_i64(a,uint32(d)+4)=137438953504
*_i32(a,uint32(d))=g
v=0
Fn11410(m,v,9514060,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
k=v
goto d
l:Q= *_i32(a,uint32(l0)+16)
b=Q
h=q
x=w
y=q
q:R=int32(*_u8(a,uint32(l0)+8))
if R&4!=0{goto r
}
S= *_i32(a,uint32(b)+24)
ac= *_i64(a,uint32(b)+16)
z=h
i=S
F=ac
A=b+32
s:T=int32(*_u8(a,uint32(b)+8))
if T!=0{goto t
}
e:E=x-1
if E!=0{b=A
h=z
x=E
y=i
goto q
}
goto m
r:z=h+1
i=y
F=base.I64_extend_i32_u(h)
A=b+16
goto s
t:if i!=0{l=i
goto f
}
e=Fn13647(m,F)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(e)+4))
if V&64!=0{l=e
goto f
}
W= *_i32(a,uint32(e))
*_i32(a,uint32(e))=W-1
l=e
f:B= *_i32(a,uint32(b)+8)
if B&65280==0{o=b
goto g
}
if B&255!=10{j=b
goto h
}
n= *_i32(a,uint32(b))
X= *_i32(a,uint32(n))
if X!=1{j=b
goto h
}
C=n+8
Y=int32(*_u8(a,uint32(n)+17))
if Y==0{o=C
goto g
}
j=C
h:D= *_i32(a,uint32(j))
Z= *_i32(a,uint32(D))
*_i32(a,uint32(D))=Z+1
o=j
g:aa=Fn13286(m,c,l,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto e
goto e
}
func Fn13688(m*base.Module,l0 int64,l1 int32)int32{a:=m.M
var T,b,x,U,V,l,W,X,y,z,A,Y,B,Z,n,aa int32
var o,ab,ac,C,p,ad,q,d,e,ae,D,af,c,f,g,ag int32
var r,s,t,u,E,F,G,v,H,h,i,I,ah,J,ai,K int32
var w int32
var L,j,N,O,k,P,Q int64
var R,S float64
T=m.G0
b=T-48
m.G0=b
x=l1+20
U=int32(*_i8(a,uint32(l1)+20))
if 57<U{goto f
}
V= *_i32(a,uint32(l1)+16)
l=0
W=Fn13637(m,x,V,b+8,b,l,l,l)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
switch W-4{case 0:goto g
case 1:goto h
default:}
f:if uint64(l0)<=9{goto i
}
B=b+36
if l0<0{goto j
}
ac=0
*_u8(a,uint32(b)+36)=uint8(ac)
k=l0
C=B
k:p=C-1
P=10
Q=base.I64_div_u_s(k,P)
ad=base.I32_wrap_i64(k-Q*P)|48
*_u8(a,uint32(p))=uint8(ad)
if 9<uint64(k){k=Q
C=p
goto k
}
q=p
l:d=B-q
e=Fn11462(m,(d+28)&-8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(e)+16)=d
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
D=e+20
if d!=0{goto m
}
n: *_i32(a,uint32(e)+4)=534
af=0
*_u8(a,uint32(d+D))=uint8(af)
c=e
f=d
o:if l1==c{goto p
}
g= *_i32(a,uint32(l1)+16)
ag=base.B2i32(uint32(f)<uint32(g))
if uint32(f)<uint32(g){goto q
}
r=g
r:s=0
if r==s{h=s
goto c
}
t=c+20
u=x
E=r
s:F=int32(*_u8(a,uint32(t)))
G=int32(*_u8(a,uint32(u)))
if F==G{goto t
}
h=F-G
c:if h!=0{i=h
goto d
}
i=base.B2i32(uint32(g)<uint32(f))-ag
d:I= *_i32(a,uint32(c)+4)
if I&64!=0{goto b
}
ah= *_i32(a,uint32(c))
J=ah-1
*_i32(a,uint32(c))=J
if J!=0{goto b
}
if I&128!=0{goto u
}
Fn11415(m,c)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
b:K=0
w=base.B2i32(K<i)-base.B2i32(i<K)
e:m.G0=b+48
return w
h:R= *_f64(a,uint32(b))
S=base.F64_convert_i64_s(l0)
if base.F64_gt(R,S)!=0{goto v
}
y=1
w:if base.F64_ne(R,S)!=0{goto x
}
z=0
y:w=z
goto e
g:L= *_i64(a,uint32(b)+8)
w=base.B2i32(L<l0)-base.B2i32(l0<L)
goto e
a:return 0
v:y= -1
goto w
x:z=y
goto y
i:A= *_i32(a,uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[109]))
Y= *_i32(a,uint32(A)+16)
c=A
f=Y
goto o
j:Z=0
*_u8(a,uint32(b)+36)=uint8(Z)
j=0-l0
n=b+35
z:N=10
O=base.I64_div_u_s(j,N)
aa=base.I32_wrap_i64(j-O*N)|48
*_u8(a,uint32(n))=uint8(aa)
o=n-1
if 9<uint64(j){j=O
n=o
goto z
}
ab=45
*_u8(a,uint32(o))=uint8(ab)
q=o
goto l
m:base.MemoryCopy(m,D,q,d)
goto n
p:i=0
goto d
q:r=f
goto r
t:v=1
H=E-v
if H!=0{t=t+v
u=u+v
E=H
goto s
}
h=s
goto c
u:Fn38023(m,c)
a=m.M
goto b
}
func Fn14236(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var P,Q,R,n,u,S,o,p,q,d,v,w,x,y,z,b int32
var A,B,C,D,h,E,T,U,V,W,X,Y,Z,F,aa,G int32
var r,i,ab,e,f,ac,g,ad,ae,H,j,I,J,K,k,af int32
var L,c,s,N,O,l,ag,ah,ai,aj,t,ak int32
_,_,_=V,Y,ai
P=m.G0
Q=m.G4
if P-Q<65536{goto f
}
R=m.G0
m.G0=R-32
n=Fn38022(m,8)
a=m.M
if n!=0{goto g
}
U= *(*int32)(unsafe.Add(a,_consts[19]))
V=Fn37951(m,9722571,24,1,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
f:base.Wasm_trap_unreachable()
for{}
b:ak=m.G0
m.G0=ak+32
return t
h:G=3
if uint32(h)<=uint32(G){goto i
}
r=h
j:i= *_i32(a,uint32(b)+4)
ab=Fn37997(m,i)
a=m.M
e=ab
f=2
c:if e!=0{goto k
}
J=0
K=f+1
if K!=r{e=J
f=K
goto c
}
c=J
d:s=1
N=c+s
if uint32(N)<=uint32(s){goto l
}
O=N
m:l=Fn38022(m,O)
a=m.M
if l!=0{goto n
}
ah= *(*int32)(unsafe.Add(a,_consts[19]))
ai=Fn37951(m,9722571,24,1,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
o:aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b))=aa
t=b
goto b
e:Fn38023(m,F)
a=m.M
t=0
goto b
p:X= *(*int32)(unsafe.Add(a,_consts[19]))
Y=Fn37951(m,9722571,24,1,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
g:u=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,l0,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if u==0{F=n
goto e
}
o=1
p=4
q=n
d=2
v=u
q:if uint32(d)<uint32(o+2){goto r
}
b=q
A=d
s:B=p+b
*_i32(a,uint32(B))=v
C=4
*_i32(a,uint32(B+C))=0
D=1
h=o+D
E=m.T0[l1].(func(*base.Module,int32,int32)int32)(m,l0,D)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if E!=0{o=h
p=p+C
q=b
d=A
v=E
goto q
}
switch h-1{case 0:F=b
goto e
case 1:goto o
default:goto h
}
a:return 0
r:w=1
x=d<<3
if uint32(x)<=uint32(w){goto t
}
y=x
u:z=Fn38025(m,q,y)
a=m.M
if z==0{goto p
}
b=z
A=d<<1
goto s
t:y=w
goto u
i:r=G
goto j
v:if j!=0{goto w
}
x:c=0
goto d
k:ac= *_i32(a,uint32(b+f<<2))
g=0
y:ad=int32(*_u8(a,uint32(g+ac)))
ae=int32(*_u8(a,uint32(g+i)))
if ad!=ae{goto z
}
H=g+1
if e!=H{g=H
goto y
}
j=e
A:I=f+1
if I==r{goto v
}
e=j
f=I
goto c
z:j=g
goto A
w:k=j
B:af=int32(*_i8(a,uint32(k+i)))
if-65<af{c=k
goto d
}
L=k-1
if L!=0{k=L
goto B
}
goto x
l:O=s
goto m
n:if c!=0{goto C
}
D:ag=0
*_u8(a,uint32(l+c))=uint8(ag)
*_i32(a,uint32(b))=l
t=b
goto b
C:base.MemoryCopy(m,l,i,c)
goto D
}
func Fn14268(m*base.Module,l0 int32)int32{a:=m.M
var bN,d,Z,F,aa,x,aB,G,aC,H,ab,ac,ad,ae,aD,af int32
var I,aE,p,aF,aG,y,J,aH,aI,aJ,aK,aL,e,l,ag,ah int32
var aM,ai,K,aN,q,aO,aP,z,L,aQ,aR,aS,aT,aU,f,b int32
var aV,aW,aX,aY,bO,aZ,bP,bQ,bR,a0,a1,r,k,aj,ak,a2 int32
var al,N,a3,s,a4,a5,A,O,a6,a7,a8,a9,ba,g,am,bS int32
var bb,an,P,Q,ao,B,bc,R,bd,ap,S,aq,ar,as,be,at int32
var T,bf,t,bg,bh,C,U,bi,bj,bk,bl,bm,h,n,au,av int32
var bn,aw,V,bo,u,bp,bq,D,W,br,bs,bt,bu,bv,i,c int32
var bw,bx,by,bz,bT,bA,bU,bV,bW,bB,bC,v,o,ax,ay,bD int32
var az,X,bE,w,bF,bG,E,Y,bH,bI,bJ,bK,bL,j,aA,bX int32
var bM int32
bN=m.G0
d=bN-16
m.G0=d
if l0<=0{goto z
}
Z=l0
A:F= *(*int32)(unsafe.Add(a,_consts[110]))
aa= *(*int32)(unsafe.Add(a,_consts[111]))
x=Z
B:if x<=0{k=x
goto j
}
aB=3
G=x-1
if uint32(aB)<=uint32(G){goto C
}
aC=G
D:H=G
ab=0
E:ac=ab+1
ad=H+aa
ae=ab+(F+1-x)
aD=d+12
if ae==0{goto F
}
af=int32(*_u8(a,uint32(ad)))
I=base.I32_extend8_s(af)
if 0<=I{goto G
}
aE=I+62
if uint32(aE&255)<30{p=2
goto s
}
if I&-16== -32{p=3
goto s
}
if uint32((I+11)&255)<251{goto H
}
p=4
s:if ae==1{goto I
}
aF=int32(*_u8(a,uint32(ad)+1))
if aF&192!=128{goto J
}
aG=int32(base.Ui32(int32(127))>>(uint(p)%32))&af
y=aF&63|aG<<6
switch p-3{case 0:goto K
case 1:goto L
default:}
k:if 30<=uint32(aE&255){goto M
}
aL=y
N: *_i32(a,uint32(aD))=aL
e=p
a:if ac==e{l=H
goto O
}
if ac!=aC+1{H=H-1
ab=ac
goto E
}
l=G
O:ag=l+aa
ah=F-l
aM=d+12
if ah==0{goto P
}
ai=int32(*_u8(a,uint32(ag)))
K=base.I32_extend8_s(ai)
if 0<=K{goto Q
}
aN=K+62
if uint32(aN&255)<30{q=2
goto t
}
if K&-16== -32{q=3
goto t
}
if uint32((K+11)&255)<251{goto R
}
q=4
t:if ah==1{goto S
}
aO=int32(*_u8(a,uint32(ag)+1))
if aO&192!=128{goto T
}
aP=int32(base.Ui32(int32(127))>>(uint(q)%32))&ai
z=aO&63|aP<<6
switch q-3{case 0:goto U
case 1:goto V
default:}
l:if 30<=uint32(aN&255){goto W
}
aU=z
X: *_i32(a,uint32(aM))=aU
f=q
b:if f<=0{k=l
goto j
}
b= *_i32(a,uint32(d)+12)
if b<128{k=l
goto j
}
if uint32(b)<=254{goto Y
}
if uint32(b&-65538)<=65533{goto Z
}
a1=65534
if b&a1==a1{goto aa
}
if b&-131072==131072{goto ab
}
r=base.B2i32(uint32(b-917631)<4294967201)&base.B2i32(uint32(b-917999)<4294967057)&base.B2i32(b!=917505)
g:if r==0{x=l
goto B
}
k=l
j:if F<=k{goto m
}
aj=k+aa
ak=F-k
a2=d+12
if ak==0{goto ac
}
al=int32(*_u8(a,uint32(aj)))
N=base.I32_extend8_s(al)
if 0<=N{goto ad
}
a3=N+62
if uint32(a3&255)<30{s=2
goto u
}
if N&-16== -32{s=3
goto u
}
if uint32((N+11)&255)<251{goto ae
}
s=4
u:if ak==1{goto af
}
a4=int32(*_u8(a,uint32(aj)+1))
if a4&192!=128{goto ag
}
a5=int32(base.Ui32(int32(127))>>(uint(s)%32))&al
A=a4&63|a5<<6
switch s-3{case 0:goto ah
case 1:goto ai
default:}
n:if 30<=uint32(a3&255){goto aj
}
ba=A
ak: *_i32(a,uint32(a2))=ba
g=s
c:if g<=0{goto m
}
am= *_i32(a,uint32(d)+12)
if am== -1{goto m
}
if 10<=uint32(am-48){goto al
}
bb=1
am:if bb!=0{an=Z
goto v
}
m:if 0<k{Z=k
goto A
}
an=k
v:P=an
an:if P<=0{goto i
}
Q= *(*int32)(unsafe.Add(a,_consts[110]))
ao= *(*int32)(unsafe.Add(a,_consts[111]))
B=P
ao:if B<=0{o=B
goto o
}
bc=3
R=B-1
if uint32(bc)<=uint32(R){goto ap
}
bd=R
aq:ap=0
S=R
ar:aq=ap+1
ar=S+ao
as=ap+(Q+1-B)
be=d+12
if as==0{goto as
}
at=int32(*_u8(a,uint32(ar)))
T=base.I32_extend8_s(at)
if 0<=T{goto at
}
bf=T+62
if uint32(bf&255)<30{t=2
goto w
}
if T&-16== -32{t=3
goto w
}
if uint32((T+11)&255)<251{goto au
}
t=4
w:if as==1{goto av
}
bg=int32(*_u8(a,uint32(ar)+1))
if bg&192!=128{goto aw
}
bh=int32(base.Ui32(int32(127))>>(uint(t)%32))&at
C=bg&63|bh<<6
switch t-3{case 0:goto ax
case 1:goto ay
default:}
p:if 30<=uint32(bf&255){goto az
}
bm=C
aA: *_i32(a,uint32(be))=bm
h=t
d:if aq==h{n=S
goto aB
}
if aq!=bd+1{ap=aq
S=S-1
goto ar
}
n=R
aB:au=n+ao
av=Q-n
bn=d+12
if av==0{goto aC
}
aw=int32(*_u8(a,uint32(au)))
V=base.I32_extend8_s(aw)
if 0<=V{goto aD
}
bo=V+62
if uint32(bo&255)<30{u=2
goto x
}
if V&-16== -32{u=3
goto x
}
if uint32((V+11)&255)<251{goto aE
}
u=4
x:if av==1{goto aF
}
bp=int32(*_u8(a,uint32(au)+1))
if bp&192!=128{goto aG
}
bq=int32(base.Ui32(int32(127))>>(uint(u)%32))&aw
D=bp&63|bq<<6
switch u-3{case 0:goto aH
case 1:goto aI
default:}
q:if 30<=uint32(bo&255){goto aJ
}
bv=D
aK: *_i32(a,uint32(bn))=bv
i=u
e:if i<=0{o=n
goto o
}
c= *_i32(a,uint32(d)+12)
if c<128{o=n
goto o
}
if uint32(c)<=254{goto aL
}
if uint32(c&-65538)<=65533{goto aM
}
bC=65534
if c&bC==bC{goto aN
}
if c&-131072==131072{goto aO
}
v=base.B2i32(uint32(c-917631)<4294967201)&base.B2i32(uint32(c-917999)<4294967057)&base.B2i32(c!=917505)
h:if v==0{B=n
goto ao
}
o=n
o:if Q<=o{goto i
}
ax=o+ao
ay=Q-o
bD=d+12
if ay==0{goto aP
}
az=int32(*_u8(a,uint32(ax)))
X=base.I32_extend8_s(az)
if 0<=X{goto aQ
}
bE=X+62
if uint32(bE&255)<30{w=2
goto y
}
if X&-16== -32{w=3
goto y
}
if uint32((X+11)&255)<251{goto aR
}
w=4
y:if ay==1{goto aS
}
bF=int32(*_u8(a,uint32(ax)+1))
if bF&192!=128{goto aT
}
bG=int32(base.Ui32(int32(127))>>(uint(w)%32))&az
E=bF&63|bG<<6
switch w-3{case 0:goto aU
case 1:goto aV
default:}
r:if 30<=uint32(bE&255){goto aW
}
bL=E
aX: *_i32(a,uint32(bD))=bL
j=w
f:if j<=0{goto i
}
aA= *_i32(a,uint32(d)+12)
if aA== -1{goto i
}
if 10<=uint32(aA-48){goto aY
}
bM=1
aZ:if bM!=0{P=o
goto an
}
i:m.G0=d+16
return P
z:an=l0
goto v
C:aC=aB
goto D
F:e=0
goto a
G: *_i32(a,uint32(aD))=af
e=1
goto a
H:e=0
goto a
I:e= -1
goto a
J:e=0
goto a
K:if uint32(y)<32{goto a0
}
if 13<uint32(aG){goto k
}
if uint32(y)<=863{goto k
}
e=0
goto a
L:if 4294967040<=uint32(y-272){goto k
}
e=0
goto a
a0:e=0
goto a
M:J=2
aH=y
a1:if ae==J{goto a2
}
aI=int32(*_u8(a,uint32(ad+J)))
if aI&192!=128{goto a3
}
aJ=aI&63|aH<<6
aK=J+1
if p!=aK{J=aK
aH=aJ
goto a1
}
aL=aJ
goto N
a2:e= -1
goto a
a3:e=0
goto a
P:f=0
goto b
Q: *_i32(a,uint32(aM))=ai
f=1
goto b
R:f=0
goto b
S:f= -1
goto b
T:f=0
goto b
U:if uint32(z)<32{goto a4
}
if 13<uint32(aP){goto l
}
if uint32(z)<=863{goto l
}
f=0
goto b
V:if 4294967040<=uint32(z-272){goto l
}
f=0
goto b
a4:f=0
goto b
W:L=2
aQ=z
a5:if ah==L{goto a6
}
aR=int32(*_u8(a,uint32(ag+L)))
if aR&192!=128{goto a7
}
aS=aR&63|aQ<<6
aT=L+1
if q!=aT{L=aT
aQ=aS
goto a5
}
aU=aS
goto X
a6:f= -1
goto b
a7:f=0
goto b
Y:if b!=0{goto a8
}
aV=0
a9:if 32<uint32((b+1)&127){goto ba
}
aW=aV
bb:r=aW
goto g
a8:aV= -1
goto a9
ba:aW=1
goto bb
Z:aX=int32(1)<<(uint(b&7)%32)
aY=b>>8
bO=int32(*_u8(a,uint32(aY)+uint32(_consts[112])))
aZ=int32(uint32(b)>>3)&31
bP=int32(*_u8(a,uint32(bO<<5|aZ)+uint32(_consts[112])))
if aX&bP!=0{goto bc
}
bQ=int32(*_u8(a,uint32(aY)+uint32(_consts[113])))
bR=int32(*_u8(a,uint32(bQ<<5|aZ)+uint32(_consts[113])))
if aX&bR!=0{goto bd
}
a0=1
be:r=a0
goto g
bc:r=0
goto g
bd:a0=2
goto be
aa:r= -1
goto g
ab:r=2
goto g
ac:g=0
goto c
ad: *_i32(a,uint32(a2))=al
g=1
goto c
ae:g=0
goto c
af:g= -1
goto c
ag:g=0
goto c
ah:if uint32(A)<32{goto bf
}
if 13<uint32(a5){goto n
}
if uint32(A)<=863{goto n
}
g=0
goto c
ai:if 4294967040<=uint32(A-272){goto n
}
g=0
goto c
bf:g=0
goto c
aj:O=2
a6=A
bg:if ak==O{goto bh
}
a7=int32(*_u8(a,uint32(aj+O)))
if a7&192!=128{goto bi
}
a8=a7&63|a6<<6
a9=O+1
if s!=a9{O=a9
a6=a8
goto bg
}
ba=a8
goto ak
bh:g= -1
goto c
bi:g=0
goto c
al:bS=Fn37836(m,am)
a=m.M
bb=base.B2i32(bS!=0)
goto am
ap:bd=bc
goto aq
as:h=0
goto d
at: *_i32(a,uint32(be))=at
h=1
goto d
au:h=0
goto d
av:h= -1
goto d
aw:h=0
goto d
ax:if uint32(C)<32{goto bj
}
if 13<uint32(bh){goto p
}
if uint32(C)<=863{goto p
}
h=0
goto d
ay:if 4294967040<=uint32(C-272){goto p
}
h=0
goto d
bj:h=0
goto d
az:U=2
bi=C
bk:if as==U{goto bl
}
bj=int32(*_u8(a,uint32(ar+U)))
if bj&192!=128{goto bm
}
bk=bj&63|bi<<6
bl=U+1
if t!=bl{U=bl
bi=bk
goto bk
}
bm=bk
goto aA
bl:h= -1
goto d
bm:h=0
goto d
aC:i=0
goto e
aD: *_i32(a,uint32(bn))=aw
i=1
goto e
aE:i=0
goto e
aF:i= -1
goto e
aG:i=0
goto e
aH:if uint32(D)<32{goto bn
}
if 13<uint32(bq){goto q
}
if uint32(D)<=863{goto q
}
i=0
goto e
aI:if 4294967040<=uint32(D-272){goto q
}
i=0
goto e
bn:i=0
goto e
aJ:W=2
br=D
bo:if av==W{goto bp
}
bs=int32(*_u8(a,uint32(au+W)))
if bs&192!=128{goto bq
}
bt=bs&63|br<<6
bu=W+1
if u!=bu{W=bu
br=bt
goto bo
}
bv=bt
goto aK
bp:i= -1
goto e
bq:i=0
goto e
aL:if c!=0{goto br
}
bw=0
bs:if 32<uint32((c+1)&127){goto bt
}
bx=bw
bu:v=bx
goto h
br:bw= -1
goto bs
bt:bx=1
goto bu
aM:by=int32(1)<<(uint(c&7)%32)
bz=c>>8
bT=int32(*_u8(a,uint32(bz)+uint32(_consts[112])))
bA=int32(uint32(c)>>3)&31
bU=int32(*_u8(a,uint32(bT<<5|bA)+uint32(_consts[112])))
if by&bU!=0{goto bv
}
bV=int32(*_u8(a,uint32(bz)+uint32(_consts[113])))
bW=int32(*_u8(a,uint32(bV<<5|bA)+uint32(_consts[113])))
if by&bW!=0{goto bw
}
bB=1
bx:v=bB
goto h
bv:v=0
goto h
bw:bB=2
goto bx
aN:v= -1
goto h
aO:v=2
goto h
aP:j=0
goto f
aQ: *_i32(a,uint32(bD))=az
j=1
goto f
aR:j=0
goto f
aS:j= -1
goto f
aT:j=0
goto f
aU:if uint32(E)<32{goto by
}
if 13<uint32(bG){goto r
}
if uint32(E)<=863{goto r
}
j=0
goto f
aV:if 4294967040<=uint32(E-272){goto r
}
j=0
goto f
by:j=0
goto f
aW:Y=2
bH=E
bz:if ay==Y{goto bA
}
bI=int32(*_u8(a,uint32(ax+Y)))
if bI&192!=128{goto bB
}
bJ=bI&63|bH<<6
bK=Y+1
if w!=bK{Y=bK
bH=bJ
goto bz
}
bL=bJ
goto aX
bA:j= -1
goto f
bB:j=0
goto f
aY:bX=Fn37836(m,aA)
a=m.M
bM=base.B2i32(bX!=0)
goto aZ
}
func Fn15163(m*base.Module,l0 int32)int32{a:=m.M
var E,F,G,H,I,b,J,K,L,g,N,k,q,c,l,O int32
var d,P,n,r,f,s,Q,t,u,h,R,S,T,v,e,w int32
var x,o,U,y,z,i,V,j,W,A,X,B,C,Y,Z,aa int32
var p,ab int32
var D,ac,ad int64
_,_=K,L
E=m.G0
F=m.G4
if E-F<65536{goto f
}
G=m.G0
m.G0=G-32
Fn15344(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[I].(func(*base.Module,int32)int32)(m,20)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b!=0{goto g
}
h:p=0
b:ab=m.G0
m.G0=ab+32
return p
f:base.Wasm_trap_unreachable()
for{}
a:return 0
c: *_i32(a,uint32(b)+4)=c
*_i32(a,uint32(b))=d
p=b
goto b
d:e=v
w=0
i:x= *_i32(a,uint32(e))
if x!=0{goto j
}
k:A=e+20
if uint32(s)<=uint32(A){goto l
}
B=A
m:C=w+1
if C!=n{e=B
w=C
goto i
}
Y= *_i32(a,uint32(b))
Z= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[Z].(func(*base.Module,int32))(m,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto c
g:D=0
*_i64(a,uint32(b)+8)=D
*_i64(a,uint32(b))=D
K=28159936
L=28159932
g= *(*int32)(unsafe.Add(a,_consts[116]))
N= *(*int32)(unsafe.Add(a,_consts[117]))
k=g^N
*(*int32)(unsafe.Add(a,_consts[117]))=base.I32_rotl(k,int32(13))
q=9
*(*int32)(unsafe.Add(a,_consts[116]))=k<<(uint(q)%32)^base.I32_rotl(g,int32(26))^k
*_i32(a,uint32(b)+16)=(g*-957401248|int32(uint32(g*-1640531525)>>27))*5
if l0<q{goto n
}
c=16
o:if uint32(c)<uint32(l0){goto p
}
q:if 214748364<uint32(c){goto e
}
l=c*20
O= *(*int32)(unsafe.Add(a,_consts[114]))
d=m.T0[O].(func(*base.Module,int32)int32)(m,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d==0{goto e
}
if l!=0{goto r
}
s:n= *_i32(a,uint32(b)+4)
if n==0{goto c
}
r=20
f= *_i32(a,uint32(b))
s=f+n*r
Q= *_i32(a,uint32(f))
if Q==0{goto t
}
t=f
u:u=t+20
if uint32(u)<uint32(s){goto v
}
h=f
w:R= *_i32(a,uint32(h))
if R!=0{t=h
goto u
}
v=h
goto d
n:p=b
goto b
p:if 0<=c{c=c<<1
goto o
}
goto q
e:S= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[S].(func(*base.Module,int32))(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto h
r:base.MemoryFill(m,d,int32(0),l)
goto s
t:v=f
goto d
v:h=u
goto w
j:o=d+x&(c-1)*20
U= *_i32(a,uint32(o))
if U!=0{goto x
}
j=o
y:W= *_i32(a,uint32(e)+16)
*_i32(a,uint32(j)+16)=W
ac= *_i64(a,uint32(e)+8)
*_i64(a,uint32(j)+8)=ac
ad= *_i64(a,uint32(e))
*_i64(a,uint32(j))=ad
goto k
x:y=o
z:z=y+20
if uint32(z)<uint32(d+c*r){goto A
}
i=d
B:V= *_i32(a,uint32(i))
if V!=0{y=i
goto z
}
j=i
goto y
A:i=z
goto B
l:X= *_i32(a,uint32(b))
B=X
goto m
}
func Fn15283(m*base.Module,l0 int32){b:=m.M
var A,f,h,B,p,q,C,D,k,l,r,c,d,i,e,s int32
var t,u,E,F,n,G,v,H,I,w,J,o,K,L,x,a int32
var g,N,j,O,P,y,z int32
_=C
A=m.G0
f=A-16
m.G0=f
if l0==0{goto c
}
h= *(*int32)(unsafe.Add(b,uint32(l0)+36))
if h==0{goto c
}
B= *(*int32)(unsafe.Add(b,uint32(h)+20))
p= *(*int32)(unsafe.Add(b,uint32(h)+16))
q=B-p
if uint32(q)<=249{goto f
}
c=h
d=p
i=q
g:e=int32(*(*int8)(unsafe.Add(b,uint32(d))))
s=e&255
if 0<=e{goto h
}
I= *(*int32)(unsafe.Add(b,uint32(c)+32))
*(*int32)(unsafe.Add(b,uint32(c)+32))=I+1
if uint32(i)<2{goto b
}
w=int32(*(*uint8)(unsafe.Add(b,uint32(d)+1)))
if w&192!=128{goto b
}
if uint32(e)<=4294967263{goto i
}
if i==2{goto b
}
J=int32(*(*int8)(unsafe.Add(b,uint32(d)+2)))
if-65<J{goto b
}
o=s<<8|w
if uint32(e)<=4294967279{goto j
}
if uint32(i)<4{goto b
}
K=int32(*(*int8)(unsafe.Add(b,uint32(d)+3)))
if-65<K{goto b
}
if uint32(o-62608)<4294966272{goto b
}
*(*int32)(unsafe.Add(b,uint32(c)+16))=d+4
c:m.G0=f+16
return
f:C=Fn15280(m,l0)
b=m.M
D=m.ExcPending
if D!=0{goto d
}
k= *(*int32)(unsafe.Add(b,uint32(l0)+36))
l= *(*int32)(unsafe.Add(b,uint32(k)+16))
r= *(*int32)(unsafe.Add(b,uint32(k)+20))
if uint32(r)<=uint32(l){goto c
}
c=k
d=l
i=r-l
goto g
d:return
h:t=d+1
switch s-10{case 0:goto k
default:case 3:goto l
}
*(*int32)(unsafe.Add(b,uint32(c)+16))=t
H= *(*int32)(unsafe.Add(b,uint32(c)+32))
*(*int32)(unsafe.Add(b,uint32(c)+32))=H+1
goto c
l:F=int32(*(*uint8)(unsafe.Add(b,uint32(d)+1)))
n=1
*(*int32)(unsafe.Add(b,uint32(c)+32))=n
G= *(*int32)(unsafe.Add(b,uint32(c)+28))
*(*int32)(unsafe.Add(b,uint32(c)+28))=G+n
if F==10{goto m
}
v=n
n: *(*int32)(unsafe.Add(b,uint32(c)+16))=d+v
goto c
k: *(*int32)(unsafe.Add(b,uint32(c)+16))=t
u=1
*(*int32)(unsafe.Add(b,uint32(c)+32))=u
E= *(*int32)(unsafe.Add(b,uint32(c)+28))
*(*int32)(unsafe.Add(b,uint32(c)+28))=E+u
goto c
m:v=2
goto n
b:L=int32(*(*uint8)(unsafe.Add(b,uint32(c)+52)))
if L&32==0{goto o
}
y=c
z=d
p: *(*int32)(unsafe.Add(b,uint32(y)+16))=z+1
goto c
i:if uint32(e)<4294967234{goto b
}
*(*int32)(unsafe.Add(b,uint32(c)+16))=d+2
goto c
j:if uint32(o)<57504{goto b
}
if base.B2i32(uint32(e)<=4294967277)&base.B2i32(60831<uint32(o))!=0{goto b
}
*(*int32)(unsafe.Add(b,uint32(c)+16))=d+3
goto c
o:switch int32(80){case 0:goto q
case 1,2,9,10,11,12,13,14,15,16,21,25,26,27,28,29,30,34,39,40,41,44,46,52,57,62,64,65,67,71,75,76,86,89,90,92,93,96,97,98,99,100,101,102,103,104,105,106,107,108,110,111,112:goto r
case 3:goto s
case 4:goto t
case 5:x=8883099
goto u
case 6:goto v
case 7:goto w
case 8:goto x
case 17:goto y
case 18:goto z
case 19:goto A
case 20:goto B
case 22:goto C
case 23:goto D
case 24:goto E
case 31:goto F
case 32:goto G
case 33:goto H
case 35,36:goto I
case 37:goto J
case 38:goto K
case 42:goto L
case 43:goto M
case 45:goto N
case 47:goto O
case 48:goto P
case 49:goto Q
case 50:goto R
case 51:goto S
case 53:goto T
case 54:goto U
case 55:goto V
case 56:goto W
case 58:goto X
case 59:goto Y
case 60:goto Z
case 61:goto aa
case 63:goto ab
case 66:goto ac
case 68:goto ad
case 69:goto ae
case 70:goto af
case 72:goto ag
case 73:goto ah
case 74:goto ai
case 77:goto aj
case 78:goto ak
case 79:goto al
case 80:goto am
case 81:goto an
case 82:goto ao
case 83:goto ap
case 84:goto aq
case 85:goto ar
case 87:goto as
case 88:goto at
case 91:goto au
case 94:goto av
case 95:goto aw
case 109:goto ax
case 113:goto ay
case 114:goto e
case 115:goto az
case 116:goto aA
case 117:goto aB
default:}
switch int32(-1419){case 0:goto aC
case 1:goto aD
case 2:goto aE
case 3:goto aF
case 4:goto aG
case 5:goto aH
case 6:goto aI
case 7:goto aJ
case 8:goto aK
case 9:goto aL
case 10:goto aM
case 11:goto aN
case 12:goto aO
case 13:goto aP
case 14:goto aQ
case 15:goto e
case 16:goto aR
case 17:goto aS
case 18:goto aT
case 19:goto aU
case 20:goto aV
case 21:goto aW
case 22:goto aX
case 23:goto aY
case 24:goto aZ
case 25:goto a0
case 26:goto a1
case 27:goto a2
case 28:goto a3
case 29:goto a4
case 30:goto a5
case 31:goto a6
case 32:goto a7
case 33:goto a8
case 34:goto a9
case 35:goto ba
case 36:goto bb
case 37:goto bc
case 38:goto bd
case 39:goto be
case 40:goto bf
case 41:goto bg
case 42:goto bh
case 43:goto bi
case 44:goto bj
case 45:goto bk
case 46:goto bl
case 47:goto bm
case 48:goto bn
case 49:goto bo
case 50:goto bp
case 51:goto bq
case 52:goto br
case 53:goto bs
case 54:goto bt
case 55:goto bu
case 56:goto bv
case 57:goto bw
default:}
r:x=8965022
u:a=x
a:g=0
*(*int32)(unsafe.Add(b,uint32(f)+4))=g
*(*int32)(unsafe.Add(b,uint32(f)))=a
Fn15275(m,l0,8,81,3,g,g,g,g,9742251,f)
b=m.M
N=m.ExcPending
if N!=0{goto d
}
j= *(*int32)(unsafe.Add(b,uint32(l0)+36))
O= *(*int32)(unsafe.Add(b,uint32(j)+52))
*(*int32)(unsafe.Add(b,uint32(j)+52))=O|32
P= *(*int32)(unsafe.Add(b,uint32(j)+16))
y=j
z=P
goto p
bw:a=8787806
goto a
bv:a=8409473
goto a
bu:a=8901728
goto a
bt:a=8901802
goto a
bs:a=8806164
goto a
br:a=9045684
goto a
bq:a=9039155
goto a
bp:a=8512433
goto a
bo:a=8647886
goto a
bn:a=8794115
goto a
bm:a=8452425
goto a
bl:a=8647964
goto a
bk:a=8647644
goto a
bj:a=8645848
goto a
bi:a=8396465
goto a
bh:a=8807967
goto a
bg:a=8453898
goto a
bf:a=8546509
goto a
be:a=8808976
goto a
bd:a=8778283
goto a
bc:a=8959337
goto a
bb:a=8925436
goto a
ba:a=9027454
goto a
a9:a=8545182
goto a
a8:a=8730351
goto a
a7:a=9032687
goto a
a6:a=8394202
goto a
a5:a=8400999
goto a
a4:a=9035292
goto a
a3:a=8992767
goto a
a2:a=8994910
goto a
a1:a=8954023
goto a
a0:a=8645244
goto a
aZ:a=8400506
goto a
aY:a=8992791
goto a
aX:a=8778210
goto a
aW:a=8842196
goto a
aV:a=8825046
goto a
aU:a=8572677
goto a
aT:a=8592207
goto a
aS:a=8401125
goto a
aR:a=8644837
goto a
aQ:a=8796114
goto a
aP:a=8544986
goto a
aO:a=8959873
goto a
aN:a=8545393
goto a
aM:a=8533453
goto a
aL:a=8646801
goto a
aK:a=9074315
goto a
aJ:a=8586881
goto a
aI:a=9065352
goto a
aH:a=8398486
goto a
aG:a=8965354
goto a
aF:a=8638062
goto a
aE:a=8953029
goto a
aD:a=9067831
goto a
aC:a=8649245
goto a
x:a=8661031
goto a
F:a=8857146
goto a
aA:a=8396496
goto a
az:a=8597662
goto a
e:a=8487519
goto a
ay:a=9074777
goto a
am:a=8856671
goto a
ax:a=8842295
goto a
aw:a=8741849
goto a
ar:a=8807405
goto a
aq:a=9076110
goto a
t:a=8488001
goto a
s:a=8394469
goto a
aj:a=9572346
goto a
ak:a=8938641
goto a
G:a=9599145
goto a
H:a=9581444
goto a
ai:a=9576886
goto a
ah:a=9002826
goto a
Z:a=9039574
goto a
C:a=9577189
goto a
an:a=8926623
goto a
W:a=9038780
goto a
V:a=9051539
goto a
X:a=9048598
goto a
av:a=9038396
goto a
Y:a=8507841
goto a
aB:a=8507981
goto a
ao:a=9038705
goto a
ag:a=9576873
goto a
B:a=8507920
goto a
U:a=9038859
goto a
T:a=9038897
goto a
ad:a=9038742
goto a
S:a=9038819
goto a
R:a=8730860
goto a
ac:a=8730820
goto a
Q:a=8730778
goto a
au:a=9023870
goto a
ap:a=9051353
goto a
P:a=8731552
goto a
O:a=8913724
goto a
ab:a=8939402
goto a
N:a=8937370
goto a
al:a=9525911
goto a
af:a=8845089
goto a
ae:a=8845402
goto a
aa:a=8482982
goto a
M:a=9038962
goto a
L:a=9038932
goto a
J:a=8580054
goto a
K:a=9039038
goto a
as:a=8507878
goto a
I:a=9039009
goto a
at:a=8690002
goto a
E:a=9577214
goto a
D:a=8938179
goto a
A:a=8836639
goto a
z:a=8836601
goto a
y:a=8487946
goto a
q:a=8647430
goto a
w:a=8884539
goto a
v:a=8883134
goto a
}
func Fn15555(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,C,D,E,c,F,g,G,H,j,I,J,p,q,K,e int32
var k,b,L,l,r,f,s,n,N,O,t,P,Q,R,S,T int32
var u,v,U,V,o,W,w,X,Y,Z,aa,x,ab,ac,y,z int32
var ad,A,ae,af,B,h,i,ag,ah int32
var ai int64
_,_,_,_=S,X,ac,ae
d=0
C=m.G0
D=m.G4
if C-D<65536{goto h
}
E=m.G0
c=E-32
m.G0=c
Fn15344(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if l0==0{h=d
i=d
goto d
}
g=Fn15461(m,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if g==0{goto i
}
H= *_i32(a,uint32(g))
if H!=0{p=l0
q=d
goto e
}
j=Fn15458(m,l0,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if j!=0{p=j
q=j
goto e
}
Fn15450(m,g)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
h=d
i=d
d:ag= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[ag].(func(*base.Module,int32))(m,i)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
m.G0=c+32
return h
h:base.Wasm_trap_unreachable()
for{}
a:return 0
f:b=Fn15549(m,l1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b!=0{goto j
}
B=d
k:h=B
i=k
goto d
i:e=l0
k=d
goto f
e:Fn15450(m,g)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=p
k=q
goto f
j:l= *(*int32)(unsafe.Add(a,_consts[118]))
if l<=0{goto c
}
r=1
f=l<<4+28160288
s=l+r
l:n= *_i32(a,uint32(f))
if n==10374{goto m
}
if n==0{goto b
}
Y=m.T0[n].(func(*base.Module,int32)int32)(m,e)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto b
}
aa= *_i32(a,uint32(f+4))
x=m.T0[aa].(func(*base.Module,int32)int32)(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
*_i32(a,uint32(b))=x
if x==0{goto b
}
ai= *_i64(a,uint32(f+8))
*_i64(a,uint32(b)+4)=ai
c:ad= *_i32(a,uint32(b))
if ad!=0{goto n
}
A=0
*_i32(a,uint32(b)+12)=A
ae=Fn15550(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
B=A
goto k
b:y=1
z=s-y
if uint32(y)<uint32(z){f=f-16
s=z
goto l
}
goto c
o:ac=Fn14042(m,u)
a=m.M
goto b
m:N=int32(*_u8(a,uint32(e)))
if N!=45{goto g
}
O=int32(*_u8(a,uint32(e)+1))
if O!=0{goto g
}
t=Fn14065(m,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(c)+28)=t
if!(0<=t){goto b
}
p:if base.B2i32(8<uint32(l2-r))==0{goto q
}
V= *(*int32)(unsafe.Add(a,_consts[114]))
o=m.T0[V].(func(*base.Module,int32)int32)(m,4)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
w= *_i32(a,uint32(c)+28)
if o==0{goto r
}
*_i32(a,uint32(b)+8)=10372
*_i32(a,uint32(b)+4)=10376
*_i32(a,uint32(b))=o
*_i32(a,uint32(o))=w
goto c
g:Q=Fn15553(m,e,1,c+28)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
goto p
q: *_i32(a,uint32(c))=l2
S=Fn37958(m,c+13,15,9091813,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
u= *_i32(a,uint32(c)+28)
v=Fn15026(m,u,c+13)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if v==0{goto o
}
*_i32(a,uint32(b)+8)=10370
*_i32(a,uint32(b)+4)=10375
*_i32(a,uint32(b))=v
goto c
r:X=Fn14042(m,w)
a=m.M
goto b
n:h=b
i=k
goto d
}
func Fn15695(m*base.Module,l0 int32)int32{a:=m.M
var C,b,h,i,K,L,j,N,O,P,D,Q,k,R,S,l int32
var T,U,V,W,X,n,Y,Z,o,aa,ab,p,ac,ad,q,ae int32
var af,ag,ah,g,E,ai,aj,r,ak,al,s,am,an,t,ao,ap int32
var u,aq,F,ar,as,at,v,au,G,H,e,av,c,f,aw,I int32
var ax,ay,d,az,w,aA,aB,x,aC,aD,y,aE,aF,z,aG,aH int32
var aI,A,aJ,aK,B,J,aL,aM,aN int32
C= *_i32(a,uint32(l0)+28)
if C==0{goto c
}
b= *_i32(a,uint32(C)+16)
if b==0{goto c
}
h= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)= -1
q:i=0
if b==i{j=i
goto g
}
K=int32(*_u8(a,uint32(b)+20))
if K&3!=0{j=i
goto g
}
L= *_i32(a,uint32(b)+8)
j=L
g:N= *_i32(a,uint32(l0)+60)
if uint32(N+512)<=uint32(j){goto f
}
O= *_i32(a,uint32(l0))
if O!=3{goto r
}
s: *_i32(a,uint32(l0)+16)=h
t:if h==5{goto a
}
w=0
if b==w{x=w
goto h
}
aA=int32(*_u8(a,uint32(b)+20))
if aA&3!=0{x=w
goto h
}
aB= *_i32(a,uint32(b)+8)
x=aB
h:aC= *_i32(a,uint32(l0)+60)
aD= *_i32(a,uint32(l0)+20)
y=0
if b==y{z=y
goto i
}
aE=int32(*_u8(a,uint32(b)+20))
if aE&3!=0{z=y
goto i
}
aF= *_i32(a,uint32(b))
z=aF
i:aG= *_i32(a,uint32(l0)+60)
aH=Fn15253(m,aD,z+aG,x-aC,1)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
A=0
if b==A{B=A
goto j
}
aJ=int32(*_u8(a,uint32(b)+20))
if aJ&3!=0{B=A
goto j
}
aK= *_i32(a,uint32(b)+8)
B=aK
j: *_i32(a,uint32(l0)+16)=5
*_i32(a,uint32(l0)+60)=B
if aH==0{goto a
}
J= *_i32(a,uint32(l0)+20)
aL= *_i32(a,uint32(J)+12)
if aL==0{goto c
}
*_i32(a,uint32(J)+12)=0
a:aM= *_i32(a,uint32(l0)+20)
aN= *_i32(a,uint32(aM)+12)
if aN!=0{goto u
}
*_i32(a,uint32(l0))=3
c:return-1
d: *_i32(a,uint32(l0)+16)=h
av= *_i32(a,uint32(l0))
switch av-1{case 0:goto v
default:goto a
case 2:goto t
}
k: *_i32(a,uint32(H)+12)=0
e=G
goto d
w:r=0
if b==r{s=r
goto l
}
ak=int32(*_u8(a,uint32(b)+20))
if ak&3!=0{s=r
goto l
}
al= *_i32(a,uint32(b)+8)
s=al
l:am= *_i32(a,uint32(l0)+60)
an= *_i32(a,uint32(l0)+20)
t=0
if b==t{u=t
goto m
}
ao=int32(*_u8(a,uint32(b)+20))
if ao&3!=0{u=t
goto m
}
ap= *_i32(a,uint32(b))
u=ap
m:aq= *_i32(a,uint32(l0)+60)
F=s-am
ar=Fn15253(m,an,u+aq,F,0)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
at= *_i32(a,uint32(l0)+60)
v=at+F
*_i32(a,uint32(l0)+60)=v
if ar==0{e=v
goto d
}
au= *_i32(a,uint32(l0)+20)
G=v
H=au
goto k
f:n=0
if b==n{o=n
goto n
}
Y=int32(*_u8(a,uint32(b)+20))
if Y&3!=0{o=n
goto n
}
Z= *_i32(a,uint32(b)+8)
o=Z
n:aa= *_i32(a,uint32(l0)+60)
if uint32(aa+512)<=uint32(o){goto x
}
goto w
y:if 0<=D{goto f
}
U= *_i32(a,uint32(l0)+20)
V= *_i32(a,uint32(l0)+28)
W= *_i32(a,uint32(V)+28)
Fn15274(m,U,W)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
*_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
goto c
r:P= *_i32(a,uint32(l0)+28)
D=Fn15571(m,P,4096)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if D!=0{goto y
}
k=0
if b==k{l=k
goto o
}
R=int32(*_u8(a,uint32(b)+20))
if R&3!=0{l=k
goto o
}
S= *_i32(a,uint32(b)+8)
l=S
o:T= *_i32(a,uint32(l0)+60)
if l!=T{goto f
}
*_i32(a,uint32(l0))=3
goto s
b:return 0
x:ab= *_i32(a,uint32(l0)+20)
p=0
if b==p{q=p
goto p
}
ac=int32(*_u8(a,uint32(b)+20))
if ac&3!=0{q=p
goto p
}
ad= *_i32(a,uint32(b))
q=ad
p:ae= *_i32(a,uint32(l0)+60)
af=Fn15253(m,ab,q+ae,512,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
ah= *_i32(a,uint32(l0)+60)
g=ah+512
*_i32(a,uint32(l0)+60)=g
E= *_i32(a,uint32(l0)+20)
if af!=0{G=g
H=E
goto k
}
ai= *_i32(a,uint32(E)+12)
if ai==0{e=g
goto d
}
aj= *_i32(a,uint32(l0)+16)
if aj!= -1{e=g
goto d
}
goto q
v:if uint32(e)<81{goto a
}
c=e-80
f=0
if b==f{d=f
goto e
}
if c==0{d=f
goto e
}
aw= *_i32(a,uint32(b)+20)
if aw&3!=0{d=f
goto e
}
I= *_i32(a,uint32(b)+8)
if uint32(I)<uint32(c){d=f
goto e
}
*_i32(a,uint32(b)+8)=I-c
ax= *_i32(a,uint32(b))
*_i32(a,uint32(b))=ax+c
ay= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ay-c
d=c
e:if d<0{goto a
}
az= *_i32(a,uint32(l0)+60)
*_i32(a,uint32(l0)+60)=az-d
goto a
u:return 0
}
func Fn15699(m*base.Module,l0 int32)int32{a:=m.M
var G,e,f,p,j,H,q,r,I,J,s,K,L,k,N,l int32
var O,P,Q,t,R,S,T,g,U,V,u,d,b,v,n,W int32
var w,h,x,y,z,A,X,Y,B,o,C,D,Z,E,aa,F int32
var ab,i,ac,c int32
G=m.G0
e=G+ -64
m.G0=e
f= *_i32(a,uint32(l0)+64)
p= *_i32(a,uint32(l0)+8)
if p==1{goto f
}
u=p
g:d=0
if u!=2{c=d
goto b
}
b= *_i32(a,uint32(l0)+120)
if b==0{c=d
goto b
}
v= *_i32(a,uint32(l0)+132)
if v!=0{goto h
}
n= -1
if b==0{i=n
goto d
}
if f==0{i=n
goto d
}
W= *_i32(a,uint32(b)+84)
if W==0{i=n
goto d
}
w=0
h= *_i32(a,uint32(b)+88)
if w<h{goto i
}
o=w
j:C=0
D=Fn15741(m,o,C,C)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if D==0{goto k
}
F=D>>31|1
l:Fn15740(m,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
i=F
d:if i==1{c=d
goto b
}
ac= *_i32(a,uint32(l0)+128)
*_i32(a,uint32(l0)+128)=ac+1
c=d
b:m.G0=e- -64
return c
f:j= *_i32(a,uint32(l0)+20)
if j==0{goto c
}
H= *_i32(a,uint32(j)+104)
if H!=1{goto c
}
q= *_i32(a,uint32(f)+36)
if q!=0{goto m
}
n:I=Fn15527(m,j+108)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s= *_i32(a,uint32(l0)+20)
K= *_i32(a,uint32(s)+100)
*_i32(a,uint32(s)+100)=I&K
c:V= *_i32(a,uint32(l0)+8)
u=V
goto g
o:L= *_i32(a,uint32(f)+8)
k=Fn15346(m,L,r,e,50)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l= *_i32(a,uint32(l0)+20)
if k==0{goto p
}
P=Fn15527(m,l+108)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
t= *_i32(a,uint32(l0)+20)
R= *_i32(a,uint32(t)+100)
*_i32(a,uint32(t)+100)=P&R
if k==e{goto c
}
S= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[S].(func(*base.Module,int32))(m,k)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto c
m:r= *_i32(a,uint32(q)+12)
if r!=0{goto o
}
goto n
a:return 0
e: *_i32(a,uint32(l0)+16)=6
*_i32(a,uint32(l0))=2
c= -1
goto b
q:g=0
Fn15147(m,g,g,g,1,g)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto e
p:if l==0{goto q
}
Fn15273(m,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto e
h:if f!=v{c=d
goto b
}
*_i32(a,uint32(l0)+132)=0
c=d
goto b
i:x=1
y=h-x
*_i32(a,uint32(b)+88)=y
z= *_i32(a,uint32(b)+96)
A=z+y<<2
X= *_i32(a,uint32(A))
*_i32(a,uint32(A))=0
if h!=x{goto r
}
B=0
s: *_i32(a,uint32(b)+84)=B
o=X
goto j
r:Y= *_i32(a,uint32(z+h<<2-8))
B=Y
goto s
k:E=0
Fn15828(m,b,22,9844351,E,E)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
F= -1
goto l
}
func Fn15824(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,O,c,P,t,u,v,b,d,g,h,Q,w,R,p,S int32
var x,T,l,i,y,j,z,U,A,V,W,B,C,D,X,Y int32
var Z,q,r,e,E,F,n,G,s,H,o,I,aa,J,ab,ac int32
var K,L,N,ad,f int32
k=0
O=m.G0
c=O-16
m.G0=c
*_i32(a,uint32(c)+12)=k
P= *_i32(a,uint32(l0)+36)
if P!=0{f=k
goto a
}
t=l1
u=k
v=k
g:b=t
d=u
g=v
d:h= *_i32(a,uint32(b))
switch l2-1{case 0:goto h
case 1:goto i
default:}
if 2<=uint32(h-3){goto c
}
e:if d==0{goto j
}
p=g+1
S= *_i32(a,uint32(c)+12)
if p<S{goto k
}
x=Fn15576(m,d,4,c+12,10)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if x==0{goto l
}
l=p
i=x
f:y=2
*_i32(a,uint32(i+g<<(uint(y)%32)))=b
*_i32(a,uint32(i+l<<(uint(y)%32)))=0
r=l
e=i
m:if l1==b{f=e
goto a
}
E= *_i32(a,uint32(b)+32)
if E!=0{t=E
u=e
v=r
goto g
}
F=b
n:n= *_i32(a,uint32(F)+28)
if n==0{f=e
goto a
}
if l1==n{f=e
goto a
}
G= *_i32(a,uint32(n)+32)
if G==0{F=n
goto n
}
b=G
d=e
g=r
goto d
a:m.G0=c+16
return f
o:o=0
if l0!=0{goto p
}
K=o
L=o
N=o
q:Fn15147(m,N,K,L,18,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
f=0
goto a
r:s=q
s: *_i32(a,uint32(s)+28)=b
H= *_i32(a,uint32(s)+32)
if H!=0{s=H
goto s
}
b=q
goto d
c:if uint32(h-10)<=9{goto t
}
u:r=g
e=d
goto m
i:if 8<uint32(h){goto c
}
if int32(1)<<(uint(h)%32)&440==0{goto c
}
goto e
h:if h==9{goto e
}
goto c
l:j=0
if l0!=0{goto v
}
B=j
C=j
D=j
w:Fn15147(m,D,C,B,18,0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[Y].(func(*base.Module,int32))(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
f=j
goto a
j: *_i32(a,uint32(c)+12)=10
Q= *(*int32)(unsafe.Add(a,_consts[114]))
w=m.T0[Q].(func(*base.Module,int32)int32)(m,40)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
if w==0{goto o
}
l=g+1
i=w
goto f
b:return 0
k:l=p
i=d
goto f
v:z= *_i32(a,uint32(l0)+12)
if z==0{goto x
}
A=j
y:V= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=V+1
W= *_i32(a,uint32(l0))
B=W
C=A
D=z
goto w
x:U= *_i32(a,uint32(l0)+4)
A=U
goto y
t:q= *_i32(a,uint32(b)+24)
if q!=0{goto r
}
goto u
p:I= *_i32(a,uint32(l0)+12)
if I==0{goto z
}
J=o
A:ab= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=ab+1
ac= *_i32(a,uint32(l0))
K=J
L=ac
N=I
goto q
z:aa= *_i32(a,uint32(l0)+4)
J=aa
goto A
}
func Fn15868(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,y,z,e,k,l,A,B,C,c,D,n,E,o,F,G int32
var H,b,p,I,q,g,r,J,h,K,s,L,t,N,O,P int32
var Q,R,i,S,u,T,v,U,V,W,X,j,Y,w,Z,d int32
var aa int32
var f,ab,ac,ad int64
x=m.G0
y=m.G4
if x-y<65536{goto f
}
z=m.G0
m.G0=z-32
if l1==0{goto g
}
e= *_i32(a,uint32(l0)+68)
if e==0{goto c
}
k= *_i32(a,uint32(e))
if k<=0{goto c
}
l=k-1
*_i32(a,uint32(e))=l
A= *_i32(a,uint32(e)+8)
B= *_i32(a,uint32(A+l<<2))
b=B
h:p= *_i32(a,uint32(b)+12)
ab= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=ab
I= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+24)=I
ac= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=ac
ad= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=ad
*_i32(a,uint32(b)+12)=p
q= *_i32(a,uint32(l1)+8)
if q<=0{goto d
}
g= *_i32(a,uint32(b)+28)
if g==0{goto i
}
if q<=p{j=g
goto e
}
Q= *_i32(a,uint32(l1)+12)
R= *(*int32)(unsafe.Add(a,_consts[119]))
i=m.T0[R].(func(*base.Module,int32,int32)int32)(m,g,Q<<2)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if i==0{goto j
}
*_i32(a,uint32(b)+28)=i
X= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=X
j=i
e:Y= *_i32(a,uint32(l1)+8)
w=Y<<2
if w==0{goto d
}
Z= *_i32(a,uint32(l1)+28)
base.MemoryCopy(m,j,Z,w)
d:d=b
b:aa=m.G0
m.G0=aa+32
return d
f:base.Wasm_trap_unreachable()
for{}
g:d=0
goto b
c:C= *(*int32)(unsafe.Add(a,_consts[114]))
c=m.T0[C].(func(*base.Module,int32)int32)(m,32)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c==0{goto k
}
f=0
*_i64(a,uint32(c)+24)=f
*_i64(a,uint32(c)+16)=f
*_i64(a,uint32(c)+8)=f
*_i64(a,uint32(c))=f
b=c
goto h
a:return 0
k:n= *_i32(a,uint32(l0)+12)
if n==0{goto l
}
o=0
m:F= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=F+1
G= *_i32(a,uint32(l0))
Fn15147(m,n,o,G,19,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
d=0
goto b
l:E= *_i32(a,uint32(l0)+4)
o=E
goto m
i:r= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(b)+12)=r
J= *(*int32)(unsafe.Add(a,_consts[114]))
h=m.T0[J].(func(*base.Module,int32)int32)(m,r<<2)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+28)=h
if h!=0{j=h
goto e
}
s= *_i32(a,uint32(l0)+12)
if s==0{goto n
}
t=0
o:N= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=N+1
O= *_i32(a,uint32(l0))
Fn15147(m,s,t,O,19,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+8)=0
d=b
goto b
n:L= *_i32(a,uint32(l0)+4)
t=L
goto o
j:u= *_i32(a,uint32(l0)+12)
if u==0{goto p
}
v=0
q:U= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=U+1
V= *_i32(a,uint32(l0))
Fn15147(m,u,v,V,19,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+8)=0
d=b
goto b
p:T= *_i32(a,uint32(l0)+4)
v=T
goto q
}
func Fn15915(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var z,aj,A,n,o,B,ak,C,g,c,D,E,F,G,d,H int32
var al,b,am,I,p,q,J,an,K,h,L,N,r,s,O,ao int32
var P,i,Q,R,t,u,S,ap,T,j,U,V,v,w,W,aq int32
var X,k,Y,Z,aa,x,y,ab,ar,ac,l,ad,f,e,as,at int32
var ae,au,av,af,ag,ah,ai int32
z=0
if l0==z{goto m
}
aj=int32(*_u8(a,uint32(l0)))
if aj==0{goto n
}
A=8796677
if l0==A{goto o
}
if l0==0{goto p
}
n=l0
o=A
q:B=int32(*_u8(a,uint32(n)))
ak=int32(*_u8(a,uint32(o)))
if B!=ak{goto r
}
C=1
if B!=0{n=n+C
o=o+C
goto q
}
g=1
d:if g==0{goto s
}
av= *_i32(a,uint32(l1))
if l2!= -1{goto t
}
af=0
u:if l4!= -1{goto v
}
ag=0
w:if l5!= -1{goto x
}
ah=0
y:ai=av|af|ag|ah|l3
*_i32(a,uint32(l1))=ai
if l6== -1{goto e
}
*_i32(a,uint32(l1))=ai|l6
return 0
m:return-1
n:return 0
e:return z
o:g=1
goto d
p:g=0
goto d
r:g=0
goto d
s:c=l0
k:D=int32(*_u8(a,uint32(c)))
E=D-9
if int32(1)<<(uint(E)%32)&8388627!=0{goto z
}
F=0
A:if F!=0{goto B
}
G=D
d=0
C:switch G&255{case 0,9,10,13,32:goto D
default:}
H=1
al=int32(*_u8(a,uint32(c+d+H)))
G=al
d=d+H
goto C
z:F=base.B2i32(uint32(E)<=23)
goto A
B:c=c+1
goto k
D:if d==0{goto e
}
b=Fn15577(m,c,d)
a=m.M
am=m.ExcPending
if am!=0{goto l
}
I=8744901
if b==I{goto E
}
if b==0{goto F
}
p=b
q=I
G:J=int32(*_u8(a,uint32(p)))
an=int32(*_u8(a,uint32(q)))
if J!=an{goto H
}
K=1
if J!=0{p=p+K
q=q+K
goto G
}
h=1
f:if h!=0{goto I
}
N=8722263
if b==N{goto J
}
if b==0{goto K
}
r=b
s=N
L:O=int32(*_u8(a,uint32(r)))
ao=int32(*_u8(a,uint32(s)))
if O!=ao{goto M
}
P=1
if O!=0{r=r+P
s=s+P
goto L
}
i=1
g:if i!=0{goto N
}
R=8712170
if b==R{goto O
}
if b==0{goto P
}
t=b
u=R
Q:S=int32(*_u8(a,uint32(t)))
ap=int32(*_u8(a,uint32(u)))
if S!=ap{goto R
}
T=1
if S!=0{t=t+T
u=u+T
goto Q
}
j=1
h:if j!=0{goto S
}
V=8460850
if b==V{goto T
}
if b==0{goto U
}
v=b
w=V
V:W=int32(*_u8(a,uint32(v)))
aq=int32(*_u8(a,uint32(w)))
if W!=aq{goto W
}
X=1
if W!=0{v=v+X
w=w+X
goto V
}
k=1
i:if k!=0{goto X
}
Z=0
aa=8745532
if b==aa{goto Y
}
if b==0{goto Z
}
x=b
y=aa
aa:ab=int32(*_u8(a,uint32(x)))
ar=int32(*_u8(a,uint32(y)))
if ab!=ar{goto ab
}
ac=1
if ab!=0{x=x+ac
y=y+ac
goto aa
}
l=1
j:if l6== -1{e=Z
goto a
}
if l==0{e=Z
goto a
}
ad= *_i32(a,uint32(l1))
if ad&l6!=0{goto b
}
f=l6|ad
c: *_i32(a,uint32(l1))=f
b:e=1
a:if b!=0{goto ac
}
ad:if e==0{goto ae
}
ae=c+d
au=int32(*_u8(a,uint32(ae)))
if au!=0{c=ae
goto k
}
goto e
l:return 0
E:h=1
goto f
F:h=0
goto f
H:h=0
goto f
I:if l2== -1{goto af
}
L= *_i32(a,uint32(l1))
if L&l2!=0{goto b
}
f=l2|L
goto c
af:e=0
goto a
J:i=1
goto g
K:i=0
goto g
M:i=0
goto g
N:Q= *_i32(a,uint32(l1))
if Q&l3!=0{goto b
}
f=l3|Q
goto c
O:j=1
goto h
P:j=0
goto h
R:j=0
goto h
S:if l4== -1{goto ag
}
U= *_i32(a,uint32(l1))
if U&l4!=0{goto b
}
f=l4|U
goto c
ag:e=0
goto a
T:k=1
goto i
U:k=0
goto i
W:k=0
goto i
X:if l5== -1{goto ah
}
Y= *_i32(a,uint32(l1))
if Y&l5!=0{goto b
}
f=l5|Y
goto c
ah:e=0
goto a
Y:l=1
goto j
Z:l=0
goto j
ab:l=0
goto j
ac:as= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[as].(func(*base.Module,int32))(m,b)
a=m.M
at=m.ExcPending
if at!=0{goto l
}
goto ad
ae:return 1
t:af=l2
goto u
v:ag=l4
goto w
x:ah=l5
goto y
}
func Fn15999(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,o,c,p,q,d,r,s,e,t,u,f,v,w,g,x int32
var y,h,z,A,i,B,C,j,D,E,k,F,b,I,G,l int32
var H int32
if l0==0{goto a
}
if l1==0{goto a
}
n= *_i32(a,uint32(l0))
switch n-2{case 0,19:goto b
case 1,7,8,9,10,11,17,18:goto c
case 2,3:goto d
case 4,5,6:goto e
case 12:goto f
case 13:goto g
case 14:goto h
case 15:goto i
case 16:goto j
case 20,21,22,23:goto k
default:}
if uint32(n-1000)<12{goto l
}
c:b=0
Fn15919(m,b,3069,b,b,8486340,b,b,b)
a=m.M
I=m.ExcPending
if I!=0{goto m
}
a:return
l:G= *_i32(a,uint32(l0)+16)
if G==0{goto n
}
l=G
o:H= *_i32(a,uint32(l))
if H!=0{l=H
goto o
}
*_i32(a,uint32(l))=l1
return
e:E= *_i32(a,uint32(l0)+4)
if E==0{goto p
}
k=E
q:F= *_i32(a,uint32(k))
if F!=0{k=F
goto q
}
*_i32(a,uint32(k))=l1
return
i:C= *_i32(a,uint32(l0)+4)
if C==0{goto r
}
j=C
s:D= *_i32(a,uint32(j))
if D!=0{j=D
goto s
}
*_i32(a,uint32(j))=l1
return
d:A= *_i32(a,uint32(l0)+24)
if A==0{goto t
}
i=A
u:B= *_i32(a,uint32(i))
if B!=0{i=B
goto u
}
*_i32(a,uint32(i))=l1
return
j:y= *_i32(a,uint32(l0)+8)
if y==0{goto v
}
h=y
w:z= *_i32(a,uint32(h))
if z!=0{h=z
goto w
}
*_i32(a,uint32(h))=l1
return
h:w= *_i32(a,uint32(l0)+24)
if w==0{goto x
}
g=w
y:x= *_i32(a,uint32(g))
if x!=0{g=x
goto y
}
*_i32(a,uint32(g))=l1
return
k:u= *_i32(a,uint32(l0)+4)
if u==0{goto z
}
f=u
A:v= *_i32(a,uint32(f))
if v!=0{f=v
goto A
}
*_i32(a,uint32(f))=l1
return
b:s= *_i32(a,uint32(l0)+8)
if s==0{goto B
}
e=s
C:t= *_i32(a,uint32(e))
if t!=0{e=t
goto C
}
*_i32(a,uint32(e))=l1
return
g:q= *_i32(a,uint32(l0)+32)
if q==0{goto D
}
d=q
E:r= *_i32(a,uint32(d))
if r!=0{d=r
goto E
}
*_i32(a,uint32(d))=l1
return
f:o= *_i32(a,uint32(l0)+24)
if o==0{goto F
}
c=o
G:p= *_i32(a,uint32(c))
if p!=0{c=p
goto G
}
*_i32(a,uint32(c))=l1
return
F: *_i32(a,uint32(l0)+24)=l1
return
D: *_i32(a,uint32(l0)+32)=l1
return
B: *_i32(a,uint32(l0)+8)=l1
return
z: *_i32(a,uint32(l0)+4)=l1
return
x: *_i32(a,uint32(l0)+24)=l1
return
v: *_i32(a,uint32(l0)+8)=l1
return
t: *_i32(a,uint32(l0)+24)=l1
return
r: *_i32(a,uint32(l0)+4)=l1
return
p: *_i32(a,uint32(l0)+4)=l1
return
m:return
n: *_i32(a,uint32(l0)+16)=l1
return
}
func Fn16007(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var w,x,y,b,S,j,z,k,l,A,T,B,f,C,D,U int32
var V,W,n,X,c,Y,Z,aa,ab,ac,ad,ae,af,E,o,p int32
var F,ag,G,g,H,I,ah,d,h,J,ai,K,q,r,L,N int32
var s,t,u,O,i,P,v,Q,aj,R,ak,e int32
w=0
x=1
y= *_i32(a,uint32(l1)+44)
if y==w{e=x
goto b
}
b=y
g:S= *_i32(a,uint32(b)+36)
if S==0{goto h
}
i:C= *_i32(a,uint32(b)+24)
if C!=0{b=C
goto g
}
e=x
b:return e
j:D=Fn15408(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if D==0{goto k
}
n=D
l:X= *_i32(a,uint32(l0)+80)
c=Fn15102(m,X,n,-1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[Z].(func(*base.Module,int32))(m,n)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if c==0{goto m
}
E=9073234
if c==E{goto n
}
if c==0{goto o
}
o=c
p=E
p:F=int32(*_u8(a,uint32(o)))
ag=int32(*_u8(a,uint32(p)))
if F!=ag{goto q
}
G=1
if F!=0{o=o+G
p=p+G
goto p
}
g=1
c:if g==0{goto r
}
H=1073741824
if l3==H{e=H
goto b
}
I=0
Fn15914(m,l0,3037,b,I,l4,c,I)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
e:e=1
goto b
h:j= *_i32(a,uint32(b)+8)
z=8549608
if j==z{goto s
}
if j==0{goto t
}
k=j
l=z
u:A=int32(*_u8(a,uint32(k)))
T=int32(*_u8(a,uint32(l)))
if A!=T{goto v
}
B=1
if A!=0{k=k+B
l=l+B
goto u
}
f=1
d:if f!=0{goto j
}
goto i
s:f=1
goto d
t:f=0
goto d
v:f=0
goto d
a:return 0
k:V=Fn15578(m,9844351)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
n=V
goto l
m: *_i32(a,uint32(l0)+16)=2
ab= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=ab+1
ac= *_i32(a,uint32(l0)+24)
ad= *_i32(a,uint32(l0)+8)
ae= *_i32(a,uint32(l0)+4)
Fn15147(m,ac,ad,ae,16,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return 1
r:d=c
w:h=int32(*_u8(a,uint32(d)))
switch h{case 0:goto x
default:case 9,10,13,32:goto y
}
if uint32((h-48)&255)<=9{goto z
}
O=d
i=0
P=h
A:v=O+1
Q=P
B:switch Q{case 0:goto C
default:case 9,10,13,32:goto D
}
f:R=0
Fn15914(m,l0,3037,b,R,l4,c,R)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto e
n:g=1
goto c
o:g=0
goto c
q:g=0
goto c
x:J=0
Fn15914(m,l0,3037,b,J,l4,c,J)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto e
y:d=d+1
goto w
z:K=d
q=h
r=w
E:if r<=214748364{goto F
}
s=2147483647
G:t=K+1
u=int32(*_u8(a,uint32(t)))
if uint32((u-48)&255)<10{K=t
q=u
r=s
goto E
}
O=t
i=s
P=u
goto A
F:L=r*10
if-2147483601-q<L{goto H
}
N=q+L-48
I:s=N
goto G
H:N=2147483647
goto I
C:if i<l2{goto f
}
if i<=l3{e=i
goto b
}
goto f
D:aj=int32(*_u8(a,uint32(v)))
v=v+1
Q=aj
goto B
}
func Fn16042(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,g,D,b,c,o,p,q,r,s,E,F,G,H,t,I int32
var d,u,J,v,h,K,L,i,N,O,P,Q,R,S,T,w int32
var j,x,U,V,W,X,y,k,Y,Z,aa,z,A,e,B,ab int32
var l,n,C,ac,ad,ae,af,ag int32
f=0
g= *_i32(a,uint32(l0)+116)
if g==f{goto d
}
D= *_i32(a,uint32(l0)+96)
b=g
c=f
o=f
e:p= *_i32(a,uint32(b)+32)
q= *_i32(a,uint32(l0)+108)
r= *_i32(a,uint32(q)+16)
s= *_i32(a,uint32(q)+12)
if base.B2i32(l1!=1)==0{goto f
}
G=Fn15688(m,p,s,r,2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
t=G
g:switch t+1{case 0:goto h
case 1:e=c
goto b
default:}
d= *_i32(a,uint32(b)+20)
u= *_i32(a,uint32(b)+16)
if u<d{goto i
}
if d<=0{goto j
}
if 536870911<uint32(d){goto k
}
v=1
h=int32(uint32(d+v)>>(uint(v)%32))+d
l:K= *_i32(a,uint32(b)+12)
L= *(*int32)(unsafe.Add(a,_consts[119]))
i=m.T0[L].(func(*base.Module,int32,int32)int32)(m,K,h<<2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if i==0{goto m
}
*_i32(a,uint32(b)+20)=h
*_i32(a,uint32(b)+12)=i
T= *_i32(a,uint32(b)+16)
w=i
j=T
n:x=1
*_i32(a,uint32(b)+16)=j+x
*_i32(a,uint32(w+j<<2))=D+base.B2i32(l1==2)
U= *_i32(a,uint32(b))
switch U-x{case 0:goto o
case 1:goto p
default:e=c
}
b:B= *_i32(a,uint32(b)+4)
if B==0{goto q
}
l=B
n=o
r:if l!=n{b=l
c=e
o=n
goto e
}
C=e
s:return C
d:return 0
k: *_i32(a,uint32(l0)+52)=2
ac= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=ac+1
ad= *_i32(a,uint32(l0)+16)
ae= *_i32(a,uint32(l0)+8)
af= *_i32(a,uint32(l0)+4)
Fn15147(m,ad,ae,af,17,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
return-1
h:Fn15891(m,l0,8891477,9555636)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return-1
f:E=Fn15688(m,p,s,r,1)
a=m.M
F=m.ExcPending
if F==0{t=E
goto g
}
a:return 0
i:J= *_i32(a,uint32(b)+12)
w=J
j=u
goto n
j:h=5
goto l
m: *_i32(a,uint32(l0)+52)=2
O= *_i32(a,uint32(l0)+56)
*_i32(a,uint32(l0)+56)=O+1
P= *_i32(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+8)
R= *_i32(a,uint32(l0)+4)
Fn15147(m,P,Q,R,17,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return-1
p:if c!=0{goto c
}
z= *_i32(a,uint32(l0)+108)
A= *_i32(a,uint32(z)+32)
if A&16!=0{goto c
}
*_i32(a,uint32(z)+32)=A|16
c:e=c+1
goto b
o:V= *_i32(a,uint32(b)+24)
W= *_i32(a,uint32(V)+16)
X= *_i32(a,uint32(W)+4)
y=X+28
t:k= *_i32(a,uint32(y))
if k==0{e=c
goto b
}
Y= *_i32(a,uint32(b)+24)
Z=Fn16041(m,l0,Y,k,2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!= -1{y=k
goto t
}
C= -1
goto s
q:ab= *_i32(a,uint32(l0)+116)
l=ab
n=g
goto r
}
func Fn16108(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,F,e,G,n,H,I,h,J,i,o,K,L,l,N,O int32
var P,p,Q,q,j,R,f,S,T,c,U,V,r,W,X,d int32
var Y,Z,aa,ab,ac,ad,ae,af,s,t,u,v,w,x,k,y int32
var z,ag,ah,ai,aj,A,B,C,ak,D,al,am,E,an,b int32
_,_,_=U,Y,ad
g=0
F=m.G0
e=F-32
m.G0=e
if l0==g{goto d
}
if l1==0{goto e
}
G=int32(*_u8(a,uint32(l1)))
if G==0{goto f
}
n= *_i32(a,uint32(l0)+4)
if n==0{goto g
}
H= *_i32(a,uint32(n))
I= *_i32(a,uint32(H))
h=I
h:if h==0{goto i
}
if h==0{goto j
}
J= *_i32(a,uint32(h)+8)
i=J
k:if i==0{j=g
goto c
}
o= -1
K= *_i32(a,uint32(i)+4)
switch K{case 0,8:j=g
goto c
default:b=o
case 7:goto l
}
a:m.G0=e+32
return b
d:b= -1
goto a
e:b= -1
goto a
f:b= -1
goto a
g:h=0
goto h
i:b= -1
goto a
c:R= *(*int32)(unsafe.Add(a,_consts[114]))
f=m.T0[R].(func(*base.Module,int32)int32)(m,8)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if f==0{goto m
}
r=Fn15578(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(f))=r
if r==0{goto n
}
*_i32(a,uint32(f)+4)=9
ac= *_i32(a,uint32(l0)+4)
ad=Fn15480(m,ac,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(l0)+16)
if af!=0{goto o
}
C=j
p:ak= *_i32(a,uint32(l0))
D=Fn15573(m,ak,9607875)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if D<0{goto q
}
am= *_i32(a,uint32(l0))
E=Fn15573(m,am,l1)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if E<0{b= -1
goto a
}
b=C+D+E
goto a
j:i=0
goto k
l:L= *_i32(a,uint32(l0))
l=Fn15573(m,L,9165945)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if l<0{goto r
}
O= *_i32(a,uint32(l0)+16)
if O!=0{goto s
}
q=l
t: *_i32(a,uint32(i)+4)=8
j=q
goto c
b:return 0
r:b=o
goto a
s:P= *_i32(a,uint32(l0))
p=Fn15573(m,P,9843598)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if!(p<0){q=p+l
goto t
}
b= -1
goto a
m:T= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e))=9830444
c=0
U=Fn15158(m,c,c,c,T,c,25,2,3,c,c,c,c,c,8635152,e)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
b= -1
goto a
n:X= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e)+16)=9830444
d=0
Y=Fn15158(m,d,d,d,X,d,25,2,3,d,d,d,d,d,8635152,e+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[aa].(func(*base.Module,int32))(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b= -1
goto a
o:s= *_i32(a,uint32(l0)+4)
if s==0{goto u
}
t= *_i32(a,uint32(s))
u=t
v= -1
v:w=v+1
x= *_i32(a,uint32(u))
if x!=t{u=x
v=w
goto v
}
k=w
w:if k<=0{goto x
}
if k!=1{goto y
}
B=g
z:C=j+B
goto p
u:k= -1
goto w
x:b= -1
goto a
y:y=k-1
z=y
A:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l0)+24)
ai=Fn15573(m,ag,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai== -1{b= -1
goto a
}
A=z-1
if A!=0{z=A
goto A
}
B=y
goto z
q:b= -1
goto a
}
func Fn16109(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var g,F,e,G,n,H,I,h,J,i,o,K,L,l,N,O int32
var P,p,Q,q,j,R,f,S,T,c,U,V,r,W,X,d int32
var Y,Z,aa,ab,ac,ad,ae,af,s,t,u,v,w,x,k,y int32
var z,ag,ah,ai,aj,A,B,C,ak,D,al,am,E,an,b int32
_,_,_=U,Y,ad
g=0
F=m.G0
e=F-32
m.G0=e
if l0==g{goto d
}
if l1==0{goto e
}
G=int32(*_u8(a,uint32(l1)))
if G==0{goto f
}
n= *_i32(a,uint32(l0)+4)
if n==0{goto g
}
H= *_i32(a,uint32(n))
I= *_i32(a,uint32(H))
h=I
h:if h==0{goto i
}
if h==0{goto j
}
J= *_i32(a,uint32(h)+8)
i=J
k:if i==0{j=g
goto c
}
o= -1
K= *_i32(a,uint32(i)+4)
switch K{case 0,8:j=g
goto c
default:b=o
case 7:goto l
}
a:m.G0=e+32
return b
d:b= -1
goto a
e:b= -1
goto a
f:b= -1
goto a
g:h=0
goto h
i:b= -1
goto a
c:R= *(*int32)(unsafe.Add(a,_consts[114]))
f=m.T0[R].(func(*base.Module,int32)int32)(m,8)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
if f==0{goto m
}
r=Fn15578(m,l1)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(f))=r
if r==0{goto n
}
*_i32(a,uint32(f)+4)=11
ac= *_i32(a,uint32(l0)+4)
ad=Fn15480(m,ac,f)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(l0)+16)
if af!=0{goto o
}
C=j
p:ak= *_i32(a,uint32(l0))
D=Fn15573(m,ak,9607850)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if D<0{goto q
}
am= *_i32(a,uint32(l0))
E=Fn15573(m,am,l1)
a=m.M
an=m.ExcPending
if an!=0{goto b
}
if E<0{b= -1
goto a
}
b=C+D+E
goto a
j:i=0
goto k
l:L= *_i32(a,uint32(l0))
l=Fn15573(m,L,9165945)
a=m.M
N=m.ExcPending
if N!=0{goto b
}
if l<0{goto r
}
O= *_i32(a,uint32(l0)+16)
if O!=0{goto s
}
q=l
t: *_i32(a,uint32(i)+4)=8
j=q
goto c
b:return 0
r:b=o
goto a
s:P= *_i32(a,uint32(l0))
p=Fn15573(m,P,9843598)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if!(p<0){q=p+l
goto t
}
b= -1
goto a
m:T= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e))=9830353
c=0
U=Fn15158(m,c,c,c,T,c,25,2,3,c,c,c,c,c,8635152,e)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
b= -1
goto a
n:X= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(e)+16)=9830353
d=0
Y=Fn15158(m,d,d,d,X,d,25,2,3,d,d,d,d,d,8635152,e+16)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[aa].(func(*base.Module,int32))(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b= -1
goto a
o:s= *_i32(a,uint32(l0)+4)
if s==0{goto u
}
t= *_i32(a,uint32(s))
u=t
v= -1
v:w=v+1
x= *_i32(a,uint32(u))
if x!=t{u=x
v=w
goto v
}
k=w
w:if k<=0{goto x
}
if k!=1{goto y
}
B=g
z:C=j+B
goto p
u:k= -1
goto w
x:b= -1
goto a
y:y=k-1
z=y
A:ag= *_i32(a,uint32(l0))
ah= *_i32(a,uint32(l0)+24)
ai=Fn15573(m,ag,ah)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai== -1{b= -1
goto a
}
A=z-1
if A!=0{z=A
goto A
}
B=y
goto z
q:b= -1
goto a
}
func Fn16841(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var G,d,o,H,k,e,p,I,q,b,J,r,s,t,h,l int32
var u,K,L,v,w,x,i,f,j,y,z,N,A,B,O,g int32
var P,Q,R,n,C,S,D,T,E,U,V,W,X,Y,Z,aa int32
var F,ab,c int32
G=m.G0
d=G-16
m.G0=d
*_i32(a,uint32(d)+12)=0
o= *_i32(a,uint32(l0)+1784)
if l1&384!=0{goto g
}
k=2
h:e=1
p= *_i32(a,uint32(o)+72)
if p==0{c=e
goto a
}
I= *_i32(a,uint32(o)+68)
q=p
b=I
i:J=int32(*_u16(a,uint32(b)))
if J==l2{goto j
}
k:s=q-1
if s!=0{q=s
b=b+36
goto i
}
c=e
a:m.G0=d+16
return c
g:H= *_i32(a,uint32(l0)+60)
k=base.B2i32(H!=0)
goto h
l:t=8
h= *_i32(a,uint32(b+t))
l=l1&2048
u= *_i32(a,uint32(l0)+12)
K= *_i32(a,uint32(u)+116)
L= *_i32(a,uint32(K)+40)
v=L&t
if l|v==0{goto m
}
x=int32(uint32(l)>>11)
if h&4==0{f=x
goto e
}
i=0
if base.B2i32(v==i)&base.B2i32(l!=i)==i{g=i
goto c
}
f=x
e:j=0
if f!=0{goto n
}
y=j
o:if y!=0{g=j
goto c
}
z=h&32
if base.B2i32(z==0)|int32(uint32(l1&128)>>7)|f!=1{g=j
goto c
}
if z!=0{goto p
}
q:B=0
O= *_i32(a,uint32(l0)+952)
g=base.B2i32(h&64==B)|base.B2i32(O==B)
c:if g==0{c=e
goto a
}
if l1&1792==0{goto f
}
P=int32(*_u8(a,uint32(b+12)))
if P&2!=0{goto f
}
Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
Fn17929(m,9120936,141,8902075)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
n=0
C=110
Fn16899(m,l0,C,C,n,n)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
c=n
goto a
d:goto l
j:if k==2{goto d
}
r= *_i32(a,uint32(b+4))
if k==r{goto d
}
if r==2{goto d
}
goto k
m:w= *_i32(a,uint32(u))
f=base.B2i32(771<w)&base.B2i32(w!=65536)
goto e
n:y=h&16
goto o
p:N= *_i32(a,uint32(l0)+60)
A=0
if f|base.B2i32(N==A)==A{g=j
goto c
}
goto q
f:if l1&16512!=0{goto r
}
s:E= *_i32(a,uint32(b+28))
if E==0{c=e
goto a
}
U= *_i32(a,uint32(l0)+32)
V= *_i32(a,uint32(b+32))
W=m.T0[E].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,U,l2,l1,l3,l4,l5,l6,d+12,V)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if 0<W{c=e
goto a
}
Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Fn17929(m,9120936,162,8902075)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
aa= *_i32(a,uint32(d)+12)
F=0
Fn16899(m,l0,aa,110,F,F)
a=m.M
ab=m.ExcPending
if ab==0{c=0
goto a
}
b:return 0
r:D=b+12
T= *_i32(a,uint32(D))
*_i32(a,uint32(D))=T|1
goto s
}
func Fn16946(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,c,x,i,j,y,k,z,A,B,C,D,E,F int32
var G,d,l,n,o,H,g,I,J,e,K,b,L,N,O,P int32
var Q,p,R,q,S,T,r,s,U,V,W,X,Y,t,Z,aa int32
var h,f,ab int32
u=m.G0
v=m.G4
if u-v<65536{goto h
}
w=m.G0
m.G0=w-32
c= *_i32(a,uint32(l0)+60)
if c!=0{goto e
}
x= *_i32(a,uint32(l0)+2616)
if x==4{goto e
}
*_i32(a,uint32(l0)+140)=1
e:i= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(i)+116)
y=int32(*_u8(a,uint32(j)+40))
if y&8!=0{d=c
goto b
}
if c!=0{d=c
goto b
}
k= *_i32(a,uint32(i))
if k<772{d=c
goto b
}
if k==65536{d=c
goto b
}
z=int32(*_u8(a,uint32(l0)+225))
if z&32!=0{goto c
}
A= *_i32(a,uint32(l0)+168)
if A==0{goto i
}
j:C= *_i32(a,uint32(l0)+644)
if C!=0{goto c
}
D= *_i32(a,uint32(j)+8)
E=m.T0[D].(func(*base.Module,int32,int32)int32)(m,l0,146)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto k
}
G= *_i32(a,uint32(l0)+60)
d=G
b:if d==0{goto c
}
l=24
n=28
l:o=0
H= *_i32(a,uint32(l0)+12)
g= *_i32(a,uint32(H)+116)
I= *_i32(a,uint32(g+l))
J= *_i32(a,uint32(g+n))
e=l0+336
K= *_i32(a,uint32(g)+12)
b=m.T0[K].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,I,J,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if b==0{h=o
goto f
}
*_i32(a,uint32(l0)+464)=b
N=Fn18872(m,l1,e,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N==0{goto m
}
q= *_i32(a,uint32(l0)+12)
S= *_i32(a,uint32(q)+116)
T=int32(*_u8(a,uint32(S)+40))
if T&8!=0{goto g
}
r= *_i32(a,uint32(q))
if r<772{goto g
}
if r!=65536{goto n
}
g:s= *_i32(a,uint32(l0)+1896)
U= *_i32(a,uint32(s)+4)
V=Fn16505(m,l0,9253857,s+72,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V==0{h=o
goto f
}
n:if 65<=uint32(b){goto o
}
aa= *_i32(a,uint32(l0)+60)
if aa==0{goto p
}
if b!=0{goto q
}
r: *_i32(a,uint32(l0)+896)=b
s:h=1
f:f=h
d:ab=m.G0
m.G0=ab+32
return f
h:base.Wasm_trap_unreachable()
for{}
c:l=16
n=20
goto l
i:B=int32(*_u8(a,uint32(l0)+2010))
if B&16==0{goto c
}
goto j
a:return 0
k:f=0
goto d
m:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133899,652,9070488)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
p=0
Fn16899(m,l0,80,786691,p,p)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=0
goto d
o:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9133899,671,9070488)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
t=0
Fn16899(m,l0,80,786691,t,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f=0
goto d
p:if b!=0{goto t
}
u: *_i32(a,uint32(l0)+828)=b
goto s
t:base.MemoryCopy(m,l0+764,e,b)
goto u
q:base.MemoryCopy(m,l0+832,e,b)
goto r
}
func Fn17214(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,D,E,c,o,F,G,p,H,q,I,J,K,r,L,N int32
var O,s,P,g,t,h,Q,R,S,T,i,U,V,W,u,X int32
var Y,Z,e,aa,d,j,k,v,w,ab,ac,ad,l,n,x,y int32
var z,A,f,ae,B,b int32
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
c=E-16
m.G0=c
o=0
*_i32(a,uint32(c)+12)=o
if l0==o{goto d
}
q= *_i32(a,uint32(l0)+4)
if q!=0{goto e
}
f:Fn17928(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
Fn17929(m,9133859,571,8542301)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
r=0
Fn17930(m,32,121,r,r)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b= -2
b:m.G0=c+16
return b
c:base.Wasm_trap_unreachable()
for{}
d:Fn17928(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
Fn17929(m,9133859,567,8542301)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
p=0
Fn17930(m,32,786690,p,p)
a=m.M
H=m.ExcPending
if H==0{b= -1
goto b
}
a:return 0
g:if l2<0{goto h
}
g= *_i32(a,uint32(l0)+12)
t= *_i32(a,uint32(l0)+8)
if t==0{goto i
}
if g==0{goto j
}
k:h=0
Q=m.T0[g].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,5,l1,l2,h,h,1,h)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
i=Q
l:if i<=0{b=i
goto b
}
m:U= *_i32(a,uint32(l0)+20)
if U==0{goto n
}
Y= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(Y)+28)
e=m.T0[Z].(func(*base.Module,int32,int32,int32)int32)(m,l0,l1,l2)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if e<=0{goto o
}
*_i32(a,uint32(c)+12)=e
d=1
j=e
p:k= *_i32(a,uint32(l0)+12)
v= *_i32(a,uint32(l0)+8)
if v==0{goto q
}
if k==0{goto r
}
s:w=0
ab=m.T0[k].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,l0,133,l1,l2,w,w,d,c+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c)+12)
l=ab
n=ad
t:if uint32(l2)<uint32(n){goto u
}
x=n
v:if 0<l{goto w
}
y=l
x:b=y
goto b
e:I= *_i32(a,uint32(q)+28)
if I!=0{goto g
}
goto f
h:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9133859,576,8542301)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s=0
Fn17930(m,32,125,s,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b= -1
goto b
j:S=m.T0[t].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,5,l1,l2,0,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
i=S
goto l
i:if g!=0{goto k
}
goto m
n:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133859,587,8542301)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
u=0
Fn17930(m,32,120,u,u)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b= -1
goto b
o:d=e
j=0
goto p
r:z=0
if z<d{goto y
}
A=d
z:f=m.T0[v].(func(*base.Module,int32,int32,int32,int32,int32,int32)int32)(m,l0,133,l1,l2,z,A)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if f<=0{b=f
goto b
}
if uint32(l2)<uint32(f){goto A
}
B=f
B:b=B
goto b
q:if k!=0{goto s
}
l=d
n=j
goto t
u:x= -1
goto v
w:y=x
goto x
y:A=j
goto z
A:B= -1
goto B
}
func Fn17451(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,aG,aH,aI,q,b,aJ,r,y,c,k,aK,J,aL,aM,aN int32
var aO,K,aP,L,aQ,N,O,P,Q,R,S,T,U,V,W,X int32
var Y,z,Z,aa,ab,aR,aS,A,i,aT,ac,l,aU,aV,ad,ae int32
var g,af,B,aW,ag,ah,ai,C,D,aX,E,aj,ak,n,s,t int32
var u,aY,al,aZ,a0,am,a1,an,h,ao,F,ap,aq,d,ar,a2 int32
var as,G,H,at,I,au,av,v,w,aw,ax,a3,a4,a5,o,a6 int32
var ay,a7,az,aA,e,a8,aB,aC,aD,x,p,a9,aE,ba,bb,bc int32
var aF,bd,f int32
j=0
aG=m.G0
aH=m.G4
if aG-aH<65536{goto f
}
aI=m.G0
q=aI-16
m.G0=q
b= *_i32(a,uint32(l0)+40)
if l0==0{goto g
}
aJ= *_i32(a,uint32(l0)+44)
r=aJ
h:if l1==0{f=j
goto a
}
if l2<0{f=j
goto a
}
if b==0{f=j
goto a
}
if r==0{f=j
goto a
}
y=l1
c=l2
k=j
b:aK= *_i32(a,uint32(b))
switch aK{case 0:goto i
case 1:goto j
case 2:goto k
case 3:goto l
case 4:goto m
case 5,6:goto n
default:goto b
}
f:base.Wasm_trap_unreachable()
for{}
g:r=0
goto h
a:m.G0=q+16
return f
n:bd= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=bd& -16
f=0
goto a
o:a9= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=a9& -16
aE= *_i32(a,uint32(l0)+44)
ba= *_i32(a,uint32(aE)+32)
*_i32(a,uint32(l0)+32)=ba
bb= *_i32(a,uint32(l0)+28)
bc= *_i32(a,uint32(aE)+28)
*_i32(a,uint32(l0)+28)=bb|bc&15
if 0<p{goto p
}
aF=x
q:f=aF
goto a
c:goto o
m:az= *_i32(a,uint32(b)+20)
if c<az{goto r
}
aA=az
s:e=Fn17210(m,r,y,aA)
a=m.M
a8=m.ExcPending
if a8!=0{goto d
}
if e<=0{x=e
p=k
goto c
}
aB= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=aB-e
aC=c-e
if e==aB{goto t
}
u:aD=e+k
if aC!=0{y=y+e
c=aC
k=aD
goto b
}
x=e
p=aD
goto c
l:a3= *_i32(a,uint32(b)+4)
a4= *_i32(a,uint32(b)+12)
a5= *_i32(a,uint32(b)+16)
o=Fn17210(m,r,a3+a4,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto d
}
if o<=0{x=o
p=k
goto c
}
ay= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=ay-o
if o!=ay{goto v
}
*_i32(a,uint32(b))=4
*_i32(a,uint32(b)+12)=0
goto b
k:N= *_i32(a,uint32(b)+28)
if c<0{goto w
}
O=1
if 31<=N{goto x
}
T=O
y:U=T+1
if uint32(c)<128{z=U
goto z
}
V=U
W=c
A:X=V+1
Y=int32(uint32(W)>>8)
if Y!=0{V=X
W=Y
goto A
}
z=X
z:if c^2147483647<=z{goto B
}
Z=c+z
C:aa=Z
D:ab=aa-c
*_i32(a,uint32(b)+16)=ab
aR= *_i32(a,uint32(b)+8)
if aR<ab{goto E
}
aS= *_i32(a,uint32(b)+4)
*_i32(a,uint32(q)+12)=aS
A=q+12
i= *_i32(a,uint32(b)+28)
aT= *_i32(a,uint32(b)+24)
ac=aT&192|0
l= *_i32(a,uint32(A))
if i<=30{goto F
}
aV=ac|31
*_u8(a,uint32(l))=uint8(aV)
ad= -1
ae=i
G:g=ad+1
af=int32(uint32(ae)>>7)
if af!=0{ad=g
ae=af
goto G
}
B=g+l
aW=i&127
*_u8(a,uint32(B+1))=uint8(aW)
if g==0{goto e
}
ag=g&3
if ag!=0{goto H
}
aj=i
ak=g
I:if uint32(g)<4{goto e
}
n=aj
s=ak-3
J:t=s+l
u=128
aY=int32(uint32(n)>>14)|u
*_u8(a,uint32(t+2))=uint8(aY)
al=3
aZ=int32(uint32(n)>>7)|u
*_u8(a,uint32(t+al))=uint8(aZ)
a0=int32(uint32(n)>>21)|u
*_u8(a,uint32(t+1))=uint8(a0)
am=int32(uint32(n)>>28)
a1=am|u
*_u8(a,uint32(t))=uint8(a1)
an=4
if an<s+al{n=am
s=s-an
goto J
}
e:h=B+2
K:if 128<=c{goto L
}
*_u8(a,uint32(h))=uint8(c)
*_i32(a,uint32(A))=h+1
M: *_i32(a,uint32(b))=3
*_i32(a,uint32(b)+20)=c
goto b
j:aP= *_i32(a,uint32(b)+36)
L=Fn17452(m,l0,b,aP,2)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto d
}
if 0<L{goto b
}
x=L
p=k
goto c
i:J= *_i32(a,uint32(b)+32)
if J==0{goto N
}
aL=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+48,b+52,b+60)
a=m.M
aM=m.ExcPending
if aM!=0{goto d
}
if aL==0{aN= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aN& -16
f= -1
goto a
}
N:aO= *_i32(a,uint32(b)+52)
if aO<=0{goto O
}
K=1
P: *_i32(a,uint32(b))=K
goto b
d:return 0
O:K=2
goto P
w:aa= -1
goto D
x:P=N
Q=O
Q:R=Q+1
S=int32(uint32(P)>>7)
if S!=0{P=S
Q=R
goto Q
}
T=R
goto y
B:Z= -1
goto C
E:f= -1
goto a
F:aU=ac|i&31
*_u8(a,uint32(l))=uint8(aU)
h=l+1
goto K
H:ah=0
ai=i
C=ah
R:D=int32(uint32(ai)>>7)
aX=D|128
*_u8(a,uint32(C+B))=uint8(aX)
E=C-1
if ah-ag!=E{ai=D
C=E
goto R
}
aj=D
ak=g+E
goto I
L:ao=0
F=1
ap=c
S:aq=1
d=ao+aq
ar=int32(uint32(ap)>>8)
if ar!=0{ao=d
F=F+aq
ap=ar
goto S
}
a2=d|128
*_u8(a,uint32(h))=uint8(a2)
if d&3!=0{goto T
}
au=c
av=d
U:if 3<=uint32(d-1){goto V
}
W: *_i32(a,uint32(A))=d+h+1
goto M
T:as=0
G=c
H=as
X: *_u8(a,uint32(H+(d+h)))=uint8(G)
at=int32(uint32(G)>>8)
I=H-1
if as-F&3!=I{G=at
H=I
goto X
}
au=at
av=d+I
goto U
V:v=au
w=av-3
Y:aw=8
*_i32(a,uint32(w+h))=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(aw)%32))^base.I32_rotr(v,aw)
ax=4
if ax<w+3{v=0
w=w-ax
goto Y
}
goto W
v:a7= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=a7+o
goto b
r:aA=c
goto s
t: *_i32(a,uint32(b))=2
goto u
p:aF=p
goto q
}
func Fn17787(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,aa,b,B,C,n,D,ab,E,F,o,ac,ad,ae,af,p int32
var ag,ah,G,q,H,ai,I,J,g,aj,e,ak,al,am,K,r int32
var s,j,t,an,u,ao,L,N,ap,O,k,v,aq,w,ar,P int32
var Q,as,R,S,T,U,f,at,au,x,av,aw,l,V,y,W int32
var ax,X,Y,h,ay,i,Z,az,aA,z,aB,aC,aD,A,aE,c int32
d=0
aa=m.G0
b=aa-16
m.G0=b
B= -1
*_i32(a,uint32(b)+12)=B
*_i32(a,uint32(b)+8)=B
if l1==d{goto d
}
C= *_i32(a,uint32(l1))
if C==0{goto d
}
n=l1
D=C
j:ab=Fn37990(m,8525067,D)
a=m.M
if ab==0{goto k
}
E=n+20
F= *_i32(a,uint32(E))
if F!=0{n=E
D=F
goto j
}
d:o=0
l:if o!=0{goto m
}
n:if l1==0{goto e
}
G= *_i32(a,uint32(l1))
if G==0{goto e
}
q=l1
H=G
o:ai=Fn37990(m,8857443,H)
a=m.M
if ai==0{goto p
}
I=q+20
J= *_i32(a,uint32(I))
if J!=0{q=I
H=J
goto o
}
e:g=0
q:if g!=0{goto r
}
s:l=1
if l1==0{goto f
}
V= *_i32(a,uint32(l1))
if V==0{goto f
}
y=l1
W=V
t:ax=Fn37990(m,9072615,W)
a=m.M
if ax==0{goto u
}
X=y+20
Y= *_i32(a,uint32(X))
if Y!=0{y=X
W=Y
goto t
}
f:h=0
v:if h==0{c=l
goto b
}
ay= *_i32(a,uint32(h)+4)
if ay!=5{goto g
}
i= *_i32(a,uint32(h)+12)
Z= *_i32(a,uint32(h)+8)
az= *_i32(a,uint32(l0)+32)
Fn18829(m,az,9134136,560)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
*_i64(a,uint32(l0)+32)=0
if Z==0{c=l
goto b
}
if i==0{c=l
goto b
}
z=Fn18826(m,i,9134136,567)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(l0)+32)=z
if z==0{goto g
}
if i!=0{goto w
}
x: *_i32(a,uint32(l0)+36)=i
c=l
b:m.G0=b+16
return c
k:o=n
goto l
m:ac=Fn17721(m,o,b+8)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto y
}
ah= *_i32(a,uint32(b)+8)
*_i32(a,uint32(l0)+28)=ah
goto n
a:return 0
y:Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9134136,1539,8569180)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
p=0
Fn17930(m,16,104,p,p)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c=p
goto b
p:g=q
goto q
r:aj=m.G0
e=aj-16
m.G0=e
*_i32(a,uint32(e)+12)=0
ak= *_i32(a,uint32(g)+4)
switch ak-4{case 0:goto z
default:f=d
case 2:goto A
}
c:m.G0=e+16
if f==0{goto B
}
aw= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+20)=aw
goto s
h: *_i32(a,uint32(b+12))=U
f=1
goto c
i:j=s
t=8501600
C:an=int32(*_i8(a,uint32(j)))
u=Fn18778(m,an)
a=m.M
ao=int32(*_i8(a,uint32(t)))
L=Fn18778(m,ao)
a=m.M
if u!=L{O=L
goto D
}
N=1
ap=int32(*_u8(a,uint32(j)))
if ap!=0{j=j+N
t=t+N
goto C
}
O=u
D:if u-O!=0{goto E
}
S=24168096
F:T= *_i32(a,uint32(S))
if T<0{f=d
goto c
}
U=T
goto h
z:r= *_i32(a,uint32(g)+8)
*_i32(a,uint32(e)+12)=r
if r==0{f=d
goto c
}
s=r
goto i
A:al=Fn18920(m,g,e+12)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{f=d
goto c
}
K= *_i32(a,uint32(e)+12)
if K!=0{s=K
goto i
}
U=1
goto h
E:k=s
v=8873764
G:aq=int32(*_i8(a,uint32(k)))
w=Fn18778(m,aq)
a=m.M
ar=int32(*_i8(a,uint32(v)))
P=Fn18778(m,ar)
a=m.M
if w!=P{R=P
goto H
}
Q=1
as=int32(*_u8(a,uint32(k)))
if as!=0{k=k+Q
v=v+Q
goto G
}
R=w
H:if w-R!=0{f=d
goto c
}
S=24168104
goto F
B:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9134136,1548,8569180)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
x=0
Fn17930(m,16,104,x,x)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
c=x
goto b
u:h=y
goto v
g:Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9134136,1559,8569180)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
A=0
Fn17930(m,16,175,A,A)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
c=A
goto b
w:base.MemoryCopy(m,z,Z,i)
goto x
}
func Fn17926(m*base.Module,l0 int32,l1 int32){a:=m.M
var ak,l,g,al,B,C,D,am,E,F,G,H,an,I,n,ao int32
var ap,h,o,aq,i,J,p,K,q,L,b,ar,r,N,O,as int32
var at,f,c,P,e,Q,au,R,S,j,T,U,V,k,s,t int32
var av,u,aw,W,X,v,Y,d,ax,Z,aa,ab,ac,ad,w,ay int32
var ae,az,x,af,y,z,aA,A,ag,aB,aC,ah,ai,aj,aD int32
_=aw
ak=m.G0
l=ak-16
m.G0=l
*_i32(a,uint32(l)+12)=l1
g=Fn17915(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if g==0{goto b
}
B= *_i32(a,uint32(g)+576)
C=g+B<<2
D=C+320
am= *_i32(a,uint32(D))
E=3
if am&E!=E{goto c
}
F=C+192
G= *_i32(a,uint32(F))
if G==0{goto c
}
H=0
*_i32(a,uint32(F))=H
*_i32(a,uint32(D))=H
an= *_i32(a,uint32(g+B<<2+256))
h=G
o=an
h:if l0<=0{goto i
}
aq=Fn37997(m,h)
a=m.M
i=h
J=aq
p=l1
K=l0+1
q=o
j:L= *_i32(a,uint32(p))
if L!=0{goto k
}
b=9357623
l:ar=Fn37997(m,b)
a=m.M
r=ar+J
if uint32(r)<uint32(q){goto m
}
N=r+20
O=Fn18828(m,i,N,9123943,845)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if O!=0{f=O
c=N
goto d
}
Fn18829(m,i,9123943,847)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:m.G0=l+16
return
a:return
c:I=81
n=Fn18826(m,I,9123943,829)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if n==0{goto b
}
ap=0
*_u8(a,uint32(n))=uint8(ap)
h=n
o=I
goto h
e:d=Fn17915(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if d!=0{goto n
}
Fn18829(m,v,9123943,855)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
i:v=h
Y=o
goto e
o:v=f
Y=c
goto e
d:P=0
if c==P{goto p
}
e=P
q:Q=f+e
au=int32(*_u8(a,uint32(Q)))
if au==0{goto r
}
R=e+1
if c!=R{e=R
goto q
}
u=b
f:aw=Fn37997(m,u)
a=m.M
W=1
X=K-W
if uint32(W)<uint32(X){i=f
J=r
p=p+4
K=X
q=c
goto j
}
goto o
k:b=L
goto l
m:f=i
c=q
goto d
p:u=b
goto f
r:if e==c-1{goto s
}
S=f+e
j=0
t:T=j+S
U=b+j
V=int32(*_u8(a,uint32(U)))
if V==0{goto u
}
*_u8(a,uint32(T))=uint8(V)
k=j+1
if e^-1+c!=k{j=k
goto t
}
s=b+k
t=k+S
g:av=0
*_u8(a,uint32(t))=uint8(av)
u=s
goto f
s:s=b
t=Q
goto g
u:s=U
t=T
goto g
n:Z= *_i32(a,uint32(d)+576)
aa=Z<<2
ab=d+aa
ac=ab+192
ad=d+320
w=ad+aa
ay=int32(*_u8(a,uint32(w)))
if ay&1!=0{goto v
}
x=0
*_i32(a,uint32(ac))=x
*_i32(a,uint32(ab)+256)=x
af=x
w: *_i32(a,uint32(w))=af
y= *_i32(a,uint32(d)+576)
z=ad+y<<2
aA=int32(*_u8(a,uint32(z)))
if aA&1==0{ah=y
ai=z
goto x
}
A=y
ag=z
y:aB= *_i32(a,uint32(d+A<<2)+192)
Fn18829(m,aB,8835466,96)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
ah=A
ai=ag
x: *_i32(a,uint32(ai))=3
aj=d+ah<<2
*_i32(a,uint32(aj)+256)=Y
*_i32(a,uint32(aj)+192)=v
goto b
v:ae= *_i32(a,uint32(ac))
if ae==0{A=Z
ag=w
goto y
}
az=0
*_u8(a,uint32(ae))=uint8(az)
af=1
goto w
}
func Fn17945(m*base.Module,l0 int32)int32{a:=m.M
var f,t,e,b,u,v,w,j,x,y,z,A,B,k,C,D int32
var E,F,G,H,l,I,J,n,K,L,N,g,O,d,P,Q int32
var R,h,S,T,o,U,V,W,p,X,Y,Z,aa,ab,ac,ad int32
var q,ae,af,ag,ah,r,ai,aj,ak,al,i,am,c,an,ao,s int32
f=0
t=m.G0
e=t-32
m.G0=e
b=Fn17099(m,24169720)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if b==0{goto d
}
y=Fn19956(m,l0,24236220,e,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto e
}
D= *_i32(a,uint32(b))
E=Fn17049(m,D,e,20)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E==0{goto f
}
J= *_i32(a,uint32(b)+4)
if J!=0{goto c
}
n=Fn17099(m,24169640)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+4)=n
if n!=0{goto c
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9133577,93,8498824)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
Fn17930(m,54,524342,g,g)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
c=g
b:Fn19549(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17938(m,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
s=0
g:m.G0=e+32
return s
a:return 0
d:Fn17928(m)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
Fn17929(m,9133577,75,8498824)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
j=0
Fn17930(m,54,524342,j,j)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
c=f
goto b
e:Fn17928(m)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
Fn17929(m,9133577,79,8498824)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
k=0
Fn17930(m,54,524299,k,k)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=f
goto b
f:Fn17928(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn17929(m,9133577,83,8498824)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
l=0
Fn17930(m,54,524301,l,l)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
c=f
goto b
c:d=Fn17099(m,24349032)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if d==0{goto h
}
*_i32(a,uint32(d))=4
T= *_i32(a,uint32(l0)+28)
o=Fn19983(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(d)+4)=o
if o==0{goto i
}
Y= *_i32(a,uint32(b)+4)
Z= *_i32(a,uint32(Y))
aa=Fn19448(m,Z,d)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto j
}
af= *_i32(a,uint32(b)+4)
ag= *_i32(a,uint32(af)+4)
Fn17052(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
r=Fn17050(m,l0+4)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+4)
*_i32(a,uint32(aj)+4)=r
if r!=0{s=b
goto g
}
Fn17928(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
Fn17929(m,9133577,114,8498824)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
i=0
Fn17930(m,54,524301,i,i)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
c=i
goto b
h:Fn17928(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn17929(m,9133577,97,8498824)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=0
Fn17930(m,54,524301,h,h)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=h
goto b
i:Fn17928(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
Fn17929(m,9133577,102,8498824)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
p=0
Fn17930(m,54,524299,p,p)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
c=d
goto b
j:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9133577,106,8498824)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
q=0
Fn17930(m,54,524303,q,q)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=d
goto b
}
func Fn17966(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var j,b,w,c,k,e,x,y,z,A,B,l,C,D,E,F int32
var G,n,H,I,J,K,o,L,N,O,P,f,g,p,h,Q int32
var q,r,R,S,i,T,U,V,s,W,X,Y,Z,aa,ab,ac int32
var t,ad,ae,af,ag,u,ah,ai,aj,v,ak,al,am,d int32
j=0
b= *_i32(a,uint32(l0)+40)
if l0==j{goto d
}
w= *_i32(a,uint32(l0)+44)
c=w
e:if b==0{goto f
}
switch l1-1{case 0:goto g
case 1:goto h
case 2,3,4,5,6,7,8:goto i
case 9:goto j
case 10:goto c
case 11:goto k
case 12:goto l
default:}
switch l1-101{case 0:goto m
default:case 12:goto n
case 28:goto o
}
i:al=Fn17205(m,c,l1,l2,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
d=al
b:return d
d:c=0
goto e
f:return base.B2i32(l1==2)
k:ah= *_i32(a,uint32(l3)+40)
ai= *_i32(a,uint32(ah)+20)
aj= *_i32(a,uint32(b)+20)
v=Fn18048(m,ai,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if v==0{goto p
}
*_i32(a,uint32(l3)+20)=1
return v
o:ag= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l3))=ag
u=1
*_i32(a,uint32(l0)+20)=u
return u
m:aa= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=aa& -16
ab=Fn17205(m,c,101,l2,l3)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
t= *_i32(a,uint32(l0)+44)
ad= *_i32(a,uint32(t)+32)
*_i32(a,uint32(l0)+32)=ad
ae= *_i32(a,uint32(l0)+28)
af= *_i32(a,uint32(t)+28)
*_i32(a,uint32(l0)+28)=ae|af&15
return ab
n:Z= *_i32(a,uint32(b)+16)
return Z
c:O= *_i32(a,uint32(b)+4)
P= *_i32(a,uint32(b))
f=O
g=P
q:if f!=g{goto r
}
R= *_i32(a,uint32(b)+12)
if R==0{goto s
}
U=Fn17205(m,c,11,l2,l3)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
s= *_i32(a,uint32(l0)+44)
W= *_i32(a,uint32(s)+32)
*_i32(a,uint32(l0)+32)=W
X= *_i32(a,uint32(l0)+28)
Y= *_i32(a,uint32(s)+28)
*_i32(a,uint32(l0)+28)=X|Y&15
return U
j:J= *_i32(a,uint32(b))
K= *_i32(a,uint32(b)+4)
o=J-K
if 0<o{d=o
goto b
}
L=Fn17205(m,c,10,l2,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
return L
l:F= *_i32(a,uint32(b))
G= *_i32(a,uint32(b)+4)
n=F-G
if 0<n{d=n
goto b
}
H=Fn17205(m,c,13,l2,l3)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
return H
h:l=1
C= *_i32(a,uint32(b)+8)
if C<=0{d=l
goto b
}
if c==0{d=l
goto b
}
D=Fn17205(m,c,2,l2,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return D
g: *_i64(a,uint32(b)+12)=4294967296
k= *_i32(a,uint32(b)+20)
e=0
x= *_i32(a,uint32(k)+4)
y=Fn18031(m,k,e,e,e,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{d=j
goto b
}
A=Fn17205(m,c,1,l2,l3)
a=m.M
B=m.ExcPending
if B==0{return A
}
a:return 0
r:p=0
h=Fn17964(m,l0,p,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if h<0{d=h
goto b
}
q= *_i32(a,uint32(b))
r= *_i32(a,uint32(b)+4)
if g-f!=q-r{f=r
g=q
goto q
}
d=h
goto b
s: *_i32(a,uint32(b)+4)=0
*_i32(a,uint32(b)+12)=1
S= *_i32(a,uint32(b)+20)
i=Fn18038(m,S,b+32,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+16)=i
if 0<i{goto c
}
d=i
goto b
p:return 0
}
func Fn18906(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,p,q,e,r,b,s,t,f,u,g,v,w,x,y,h int32
var z,A,i,B,C,D,j,E,F,G,H,I,J,k,K,L int32
var N,l,O,P,Q,n,R int32
var S,T,o int64
var c float64
if l1!=0{goto c
}
d=0
d:if d==0{goto e
}
b= *_i32(a,uint32(l0)+8)
if b==0{goto f
}
g= *_i32(a,uint32(l0)+4)
if g!=2{goto g
}
v= *_i32(a,uint32(l0)+12)
switch v-4{case 0:goto h
default:case 4:goto i
}
w=Fn18901(m,l0,l1,8)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
return w
c:d=l0
goto d
e:Fn17928(m)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
Fn17929(m,9123201,863,9392869)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
e=0
Fn17930(m,15,786690,e,e)
a=m.M
r=m.ExcPending
if r==0{return 0
}
a:return 0
f:Fn17928(m)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
Fn17929(m,9123201,868,9392869)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
f=0
Fn17930(m,15,786690,f,f)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
return 0
j:Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9123201,934,9392869)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
n=0
Fn17930(m,15,129,n,n)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
return 0
k:H= *_i32(a,uint32(l0)+12)
if H==8{goto l
}
Fn17928(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn17929(m,9123201,930,9392869)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
l=0
Fn17930(m,15,130,l,l)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
return 0
m:y= *_i32(a,uint32(l0)+12)
switch y-4{case 0:goto n
default:case 4:goto o
}
F=Fn18901(m,l0,l1,8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
return F
g:switch g-1{case 0:goto m
default:goto j
case 2:goto k
}
i:T= *_i64(a,uint32(b))
*_i64(a,uint32(l1))=T
return 1
h:S=int64(*_u32(a,uint32(b)))
*_i64(a,uint32(l1))=S
return 1
o:o= *_i64(a,uint32(b))
if 0<=o{goto p
}
Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9123201,904,9392869)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
j=0
Fn17930(m,15,125,j,j)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
return 0
n:h= *_i32(a,uint32(b))
if 0<=h{goto q
}
Fn17928(m)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
Fn17929(m,9123201,896,9392869)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
i=0
Fn17930(m,15,125,i,i)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
return 0
q: *_i64(a,uint32(l1))=base.I64_extend_i32_u(h)
return 1
p: *_i64(a,uint32(l1))=o
return 1
l:c= *_f64(a,uint32(b))
if base.F64_ge(c,float64(0))==0{goto b
}
if base.F64_lt(c,float64(1.8446744073709552e+19))==0{goto b
}
if base.F64_ne(c,base.F64_trunc(c))==0{*_i64(a,uint32(l1))=base.I64_trunc_sat_f64_u(c)
return 1
}
b:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9123201,927,9392869)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
k=0
Fn17930(m,15,123,k,k)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
return 0
}
func Fn18967(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,h,C,D,E,j,F,k,l,n,f,o,G,H,p int32
var q,i,r,I,J,s,K,d,t,L,N,O,u,v,P,w int32
var Q,g,c,R,S,x,T,U,y,z,V,W,X,Y,e int32
var A,Z,aa,ab,ac int64
B=m.G0
b=B-32
m.G0=b
h=Fn18739(m,l0,1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
if h==0{goto f
}
k=0
*_i32(a,uint32(b)+24)=k
A=0
*_i64(a,uint32(b)+16)=A
*_i64(a,uint32(b)+8)=A
if l2==k{goto g
}
*_i32(a,uint32(b)+16)=l2
h:Q= *_i32(a,uint32(b)+16)
g= *_i32(a,uint32(b)+20)
c=Fn18970(m,l1,Q,g)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if g!=0{goto i
}
j:if c==0{goto k
}
x= *_i32(a,uint32(b)+12)
T= *_i32(a,uint32(c)+24)
Fn18829(m,T,9131519,800)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
y=0
*_i32(a,uint32(c)+24)=y
if x==y{goto d
}
z=Fn18840(m,x,9131519,804)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(c)+24)=z
if z!=0{goto d
}
Fn18963(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=0
b:m.G0=b+32
return e
a:return 0
f:Fn17928(m)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
Fn17929(m,9131519,335,8912418)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
j=0
Fn17930(m,15,786691,j,j)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
e=0
goto b
g:l=1
n= *(*int32)(unsafe.Add(a,_consts[120]))
if n==0{i=l
goto e
}
f=24269328
o=n
l:G=Fn37990(m,o,l1)
a=m.M
if G==0{goto m
}
p=f+20
q= *_i32(a,uint32(p))
if q!=0{f=p
o=q
goto l
}
i=l
e:r=0
I= *_i32(a,uint32(h)+16)
J= *_i32(a,uint32(I))
if base.B2i32(J==1)==0{e=r
goto b
}
s= *_i32(a,uint32(h)+28)
if s==0{goto c
}
K= *_i32(a,uint32(h)+24)
d=K
t=s
n:L= *_i32(a,uint32(d))
N=Fn37990(m,L,l1)
a=m.M
if N==0{goto o
}
w=t-1
if w!=0{d=d+20
t=w
goto n
}
c:goto h
m:H= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+24)=H
Z= *_i64(a,uint32(f)+8)
*_i64(a,uint32(b)+16)=Z
aa= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=aa
i=0
goto e
o:if i!=0{goto p
}
q:u= *_i32(a,uint32(d+12))
if u==0{goto r
}
v=Fn19433(m,u,11665,11658)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+20)=v
if v!=0{goto c
}
e=r
goto b
p:O= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+24)=O
ab= *_i64(a,uint32(d)+8)
*_i64(a,uint32(b)+16)=ab
ac= *_i64(a,uint32(d))
*_i64(a,uint32(b)+8)=ac
goto q
r: *_i32(a,uint32(b)+20)=0
goto c
i:if g!=0{goto s
}
t:Fn19451(m,g,11658)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto j
s: *_i32(a,uint32(g)+24)=11657
goto t
k:e=0
goto b
d: *_i32(a,uint32(c)+40)=l0
X=Fn17925(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(c)+48)=X
e=c
goto b
}
func Fn19447(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,D,E,F,d,c,e,q,G,l,g,H,r,I,n,h int32
var i,J,s,t,u,K,L,N,O,v,P,w,o,x,Q,j int32
var R,S,f,T,y,U,V,k,z,A,W,X,Y,Z,B,aa int32
var C,ab,ac,ad,b int32
p=0
D=m.G0
E=m.G4
if D-E<65536{goto d
}
F=m.G0
d=F-16
m.G0=d
*_i32(a,uint32(d)+12)=l1
c= -1
if l0==0{b=c
goto a
}
e= *_i32(a,uint32(l0))
if e==0{b=c
goto a
}
q= *_i32(a,uint32(l0)+16)
if q==0{goto e
}
if l1==0{b=c
goto a
}
I= *_i32(a,uint32(l0)+8)
if I==0{goto f
}
R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(l0)+20)
f=Fn19051(m,d+12,R,e,4,q,S,2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if l2==0{goto c
}
y=0
*_i32(a,uint32(l2))=y
if f==y{b=c
goto a
}
U= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(l0))
if uint32(U+V<<2)<=uint32(f){goto g
}
k=f
h:z= *_i32(a,uint32(l0)+16)
A= *_i32(a,uint32(l0)+20)
if A==0{goto i
}
Y=m.T0[A].(func(*base.Module,int32,int32,int32)int32)(m,z,d+12,k)
a=m.M
Z=m.ExcPending
if Z!=0{goto b
}
B=Y
j:if B!=0{goto c
}
aa= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=aa+1
C=k+4
ab= *_i32(a,uint32(l0)+4)
ac= *_i32(a,uint32(l0))
if uint32(C)<uint32(ab+ac<<2){k=C
goto h
}
c:if f==0{b=c
goto a
}
g:ad= *_i32(a,uint32(l0)+4)
b=(f-ad)>>2
a:m.G0=d+16
return b
d:base.Wasm_trap_unreachable()
for{}
e:if 0<e{goto k
}
l:if l2==0{b=c
goto a
}
*_i32(a,uint32(l2))=0
b=c
goto a
k:G= *_i32(a,uint32(l0)+4)
l=G
g=p
m:H= *_i32(a,uint32(l))
if l1==H{goto n
}
r=g+1
if e!=r{l=l+4
g=r
goto m
}
goto l
n:if l2!=0{*_i32(a,uint32(l2))=1
b=g
goto a
}
b=g
goto a
f:if 0<e{goto o
}
j=c
p:if l2==0{b=j
goto a
}
if j!= -1{b=j
goto a
}
*_i32(a,uint32(l2))=0
b= -1
goto a
o:n=0
h=p
i=c
q:J= *_i32(a,uint32(l0)+4)
s=J+n
t= *_i32(a,uint32(l0)+16)
u= *_i32(a,uint32(l0)+20)
if u==0{goto r
}
N=m.T0[u].(func(*base.Module,int32,int32,int32)int32)(m,t,d+12,s)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
v=N
s:if v==0{goto t
}
o=i
u:x=h+1
Q= *_i32(a,uint32(l0))
if x<Q{n=n+4
h=x
i=o
goto q
}
j=o
goto p
r:K=m.T0[t].(func(*base.Module,int32,int32)int32)(m,d+12,s)
a=m.M
L=m.ExcPending
if L==0{v=K
goto s
}
b:return 0
t:if l2==0{goto v
}
P= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=P+1
if i== -1{goto w
}
w=i
x:o=w
goto u
v:b=h
goto a
w:w=h
goto x
i:W=m.T0[z].(func(*base.Module,int32,int32)int32)(m,d+12,k)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
B=W
goto j
}
func Fn20000(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,b,k,x,y,f,z,A,c,B,C,D,g,E int32
var F,l,G,H,I,J,n,K,L,o,p,N,O,P,Q,R int32
var S,T,h,U,V,W,X,Y,i,Z,d,aa,ab,q,ac,ad int32
var r,ae,s,af,ag,ah,t,ai,e,aj,j int32
u=m.G0
v=m.G4
if u-v<65536{goto f
}
w=m.G0
b=w-16
m.G0=b
if l1!=0{goto g
}
k=0
h:if k==0{goto i
}
A= *_i32(a,uint32(l1)+8)
if A!=0{goto j
}
L= *_i32(a,uint32(l1)+48)
if L!=0{goto k
}
l:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9118740,365,8508374)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
i=0
Fn17930(m,11,111,i,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
e=i
b:Fn17094(m,e,24363064)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
j=0
c:m.G0=b+16
return j
f:base.Wasm_trap_unreachable()
for{}
g:k=l0
goto h
i:Fn17928(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
Fn17929(m,9118740,329,8508374)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
f=0
Fn17930(m,11,786690,f,f)
a=m.M
z=m.ExcPending
if z==0{j=f
goto c
}
a:return 0
m:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9118740,344,8508374)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
t=0
Fn17930(m,11,124,t,t)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e=c
goto b
d:aa= *_i32(a,uint32(l0))
Fn17094(m,aa,24363064)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
q= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l1)+20)=q+1
if base.B2i32(0<q)==0{goto n
}
*_i32(a,uint32(l0))=d
s= *_i32(a,uint32(d)+8)
if s!=0{goto o
}
e: *_i32(a,uint32(d)+8)=l1
j=1
goto c
j:c=Fn17099(m,24363064)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if c==0{goto p
}
F= *_i32(a,uint32(l1)+8)
l= *_i32(a,uint32(F)+24)
if l==0{goto m
}
G=m.T0[l].(func(*base.Module,int32,int32)int32)(m,c,l1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{d=c
goto d
}
Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9118740,340,8508374)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
n=0
Fn17930(m,11,126,n,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
e=c
goto b
p:Fn17928(m)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
Fn17929(m,9118740,335,8508374)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
g=0
Fn17930(m,11,524301,g,g)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=g
goto b
k:o=0
*_i32(a,uint32(b)+12)=o
*_i32(a,uint32(b)+8)=o
p=Fn18118(m,l1,134,9234060,8705029)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn18100(m,p,b+12,b+8)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto q
}
h=0
r:Fn18110(m,p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+12)
Fn18829(m,V,9118740,361)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if h!=0{d=h
goto d
}
goto l
q:Q= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=Q
R= *_i32(a,uint32(b)+8)
S=Fn17080(m,0,b+4,R,24363064)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
h=S
goto r
n:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9118740,371,8508374)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r=0
Fn17930(m,11,786691,r,r)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=d
goto b
o:Fn18570(m,s)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto e
goto e
}
func Fn20031(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,i,j,k,l,n,o,p,q,r,s,t,u,v,w,x int32
var y,z,A,B,C,D,d,E,F,G,H,I,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad int32
var g,ae,af,ag,e,h,ah,ai,aj,f int32
var c int64
b= *_i32(a,uint32(l1))
switch l0-1{case 0:goto c
default:case 2:goto e
case 3:goto f
case 14:goto g
case 15:goto h
case 16:goto i
}
b:f=1
d:return f
i:aj= *_i32(a,uint32(b)+220)
*_i32(a,uint32(l3))=aj
goto b
h:ai= *_i32(a,uint32(b)+216)
*_i32(a,uint32(l3))=ai
goto b
g:if b==0{goto b
}
g= *_i32(a,uint32(l3)+220)
ae= *_i32(a,uint32(l3)+216)
*_i32(a,uint32(b)+216)=ae
af= *_i32(a,uint32(b)+220)
Fn18829(m,af,9134655,144)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
e=0
*_i32(a,uint32(b)+220)=e
if g==e{goto b
}
h=Fn18840(m,g,9134655,147)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(b)+220)=h
if h!=0{goto b
}
f=e
goto d
e:Fn18789(m,3,b,b+116)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *_i32(a,uint32(b)+200)
Fn20032(m,H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(b)+148)
Fn17052(m,J)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(b)+152)
Fn19566(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(b)+160)
Fn19580(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+156)
Fn19891(m,Q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S= *_i32(a,uint32(b)+164)
Fn19551(m,S)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+168)
Fn19690(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+172)
Fn19451(m,W,12040)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+176)
Fn19620(m,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+212)
Fn17052(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+220)
Fn18829(m,ac,9134655,98)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
c:c=0
*_i64(a,uint32(b)+132)=c
d=0
*_i32(a,uint32(b)+208)=d
*_i64(a,uint32(b)+140)=c
*_i32(a,uint32(b)+212)=d
*_i64(a,uint32(b)+124)= -1
*_i32(a,uint32(b)+200)=d
*_i64(a,uint32(b)+148)=c
*_i64(a,uint32(b)+156)=c
*_i64(a,uint32(b)+164)=c
*_i64(a,uint32(b)+172)=c
E=Fn18786(m,3,b,b+116)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=0{goto b
}
f=d
goto d
f:Fn18789(m,3,b,b+116)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j= *_i32(a,uint32(b)+200)
Fn20032(m,j)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
l= *_i32(a,uint32(b)+148)
Fn17052(m,l)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
o= *_i32(a,uint32(b)+152)
Fn19566(m,o)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
q= *_i32(a,uint32(b)+160)
Fn19580(m,q)
a=m.M
r=m.ExcPending
if r!=0{goto a
}
s= *_i32(a,uint32(b)+156)
Fn19891(m,s)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
u= *_i32(a,uint32(b)+164)
Fn19551(m,u)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
w= *_i32(a,uint32(b)+168)
Fn19690(m,w)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
y= *_i32(a,uint32(b)+172)
Fn19451(m,y,12040)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A= *_i32(a,uint32(b)+176)
Fn19620(m,A)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+212)
Fn17052(m,C)
a=m.M
D=m.ExcPending
if D==0{goto c
}
a:return 0
}
func Fn20262(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var u,v,w,b,c,e,o,x,p,j,q,k,r,f,l,y int32
var d,z,A,B,C,D,E,F,G,s,t,g int32
var H,n,h,i,I,J,K int64
u=m.G0
v=m.G4
if u-v<65536{goto c
}
w=m.G0
b=w-16
m.G0=b
if l4<=0{goto d
}
c=(l4+7)& -8
if l1!=0{goto e
}
n=2790873510
f:e=c-l4
if c==8{goto g
}
if l4!=0{goto h
}
i:if e!=0{goto j
}
k:if uint32(c+2147483647)<2147483663{g=0
goto a
}
p=l2+8
if c!=0{goto l
}
m:i=base.I64_extend_i32_u(l4)
*_i64(a,uint32(b))=n|(i<<56|i&65280<<40|(i&16711680<<24|i&4278190080<<8))
j=1
q=int32(uint32(l4-j)>>3)+j
k=j
r=0
n:f=p
l=0
o:I= *_i64(a,uint32(f))
*_i64(a,uint32(b)+8)=I
m.T0[l5].(func(*base.Module,int32,int32,int32))(m,b,b,l0)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
d=k+l
z=int32(*_u8(a,uint32(b)+7))
A=d^z
*_u8(a,uint32(b)+7)=uint8(A)
if 256<=uint32(d){goto p
}
q:J= *_i64(a,uint32(b)+8)
*_i64(a,uint32(f))=J
s=l+1
if q!=s{f=f+8
l=s
goto o
}
t=r+1
if t!=6{k=k+q
r=t
goto n
}
K= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=K
g=c+8
a:m.G0=b+16
return g
c:base.Wasm_trap_unreachable()
for{}
d:g=0
goto a
e:H=int64(*_u32(a,uint32(l1)))
n=H
goto f
g:o=l2+8
if l4!=0{goto r
}
s:h=base.I64_extend_i32_u(l4)
*_i64(a,uint32(l2))=n|(h<<56|h&65280<<40|(h&16711680<<24|h&4278190080<<8))
if e!=0{goto t
}
u:m.T0[l5].(func(*base.Module,int32,int32,int32))(m,l2,l2,l0)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
g=16
goto a
r:base.MemoryCopy(m,o,l3,l4)
goto s
t:base.MemoryFill(m,o+l4,int32(0),e)
goto u
b:return 0
h:base.MemoryCopy(m,l2,l3,l4)
goto i
j:base.MemoryFill(m,l2+l4,int32(0),e)
goto k
l:base.MemoryCopy(m,p,l2,c)
goto m
p:B=int32(*_u8(a,uint32(b)+6))
C=B^int32(uint32(d)>>8)
*_u8(a,uint32(b)+6)=uint8(C)
D=int32(*_u8(a,uint32(b)+5))
E=D^int32(uint32(d)>>16)
*_u8(a,uint32(b)+5)=uint8(E)
F=int32(*_u8(a,uint32(b)+4))
G=F^int32(uint32(d)>>24)
*_u8(a,uint32(b)+4)=uint8(G)
goto q
}
func Fn20913(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,b,c,o,C,i,j,k,d,l,D,p,q,E,r,s int32
var t,u,v,f,F,g,w,G,x,H,e,I,J,K,L,N int32
var O,n,P,y,z,Q,R,S,T,U,h,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,A int32
var af,ag,ah,ai int64
B=m.G0
b=B-32
m.G0=b
c= *_i32(a,uint32(l2))
o= *_i32(a,uint32(c)+40)
if 0<o{goto e
}
f:f= *_i32(a,uint32(l2)+24)
F= *_i32(a,uint32(c)+24)
g=l0+F
af= *_i64(a,uint32(g)+24)
*_i64(a,uint32(f)+24)=af
ag= *_i64(a,uint32(g)+16)
*_i64(a,uint32(f)+16)=ag
ah= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=ah
ai= *_i64(a,uint32(g))
*_i64(a,uint32(f))=ai
w= *_i32(a,uint32(l2)+28)
G= *_i32(a,uint32(c)+12)
x=0
H=m.G0
e=H-16
m.G0=e
I= *_i32(a,uint32(l2)+16)
J=Fn17991(m,l1,I)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if J==0{h=x
goto b
}
*_i32(a,uint32(e)+12)=32
L=Fn17992(m,l1,l0,G)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{h=x
goto b
}
if l1==0{goto g
}
O= *_i32(a,uint32(l1))
n=O
h:if n==0{goto i
}
P= *_i32(a,uint32(n)+12)
y=1
z=int32(uint32(P)>>(uint(y)%32))&y
j:if z!=0{goto k
}
S=Fn17994(m,l1,w,e+12)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(e)+12)
h=base.B2i32(S!=0)&base.B2i32(U==32)
b:m.G0=e+16
if h!=0{goto l
}
c:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9126479,1319,8413094)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(c))
*_i32(a,uint32(b))=Z
Fn17930(m,15,786691,8416558,b)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
m:A=0
n:m.G0=b+32
return A
d:Fn17928(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn17929(m,9126479,1306,8413094)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(c))
*_i32(a,uint32(b)+16)=ad
Fn17930(m,57,158,8639607,b+16)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto m
e:C= *_i32(a,uint32(l2)+32)
i=l0
j=o
k=C
o:d=i
l=0
p:D=int32(*_u8(a,uint32(d)))
p=l+k
q=2
E=int32(*_u8(a,uint32(d+q)))
r=4
s=int32(*_u8(a,uint32(d+1)))
t=E<<(uint(r)%32)|int32(uint32(s)>>(uint(r)%32))
*_u16(a,uint32(p+q))=uint16(t)
u=D|s<<8&3840
*_u16(a,uint32(p))=uint16(u)
if 3328<uint32(u){goto d
}
if 3328<uint32(t){goto d
}
v=l+4
if v!=512{d=d+3
l=v
goto p
}
if 1<j{i=i+384
j=j-1
k=k+512
goto o
}
goto f
a:return 0
g:n=0
goto h
i:z=0
goto j
k:Q=Fn17995(m,l1,w,32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
h=base.B2i32(Q!=0)
goto b
l:V=Fn20914(m,l1,l2)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if V!=0{A=1
goto n
}
goto c
goto c
}
func Fn21795(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,X,b,Y,Z,aa,ab,h,ac,ad,ae,af,e,ag,f,ah int32
var ai,aj,ak,al,am,c,an,D,ao,ap,q,aq,ar,as,i,at int32
var E,F,au,av,aw,ax,d,r,G,ay,j,s,H,az,aA,aB int32
var aC,t,aD,aE,aF,aG,k,I,u,g,l,v,aH,w,aI,J int32
var K,aJ,L,n,x,aK,y,aL,N,O,aM,P,o,z,aN,A int32
var aO,Q,R,aP,S,B,T,U,aQ,aR,aS,aT,V,W,C,aU int32
p=0
if l0==p{C=p
goto g
}
X= *_i32(a,uint32(l0))
b=Fn17752(m,X,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if b==0{C=p
goto g
}
Z= *_i32(a,uint32(l0)+68)
if Z==0{goto m
}
h= *_i32(a,uint32(l0)+8)
if h!=0{goto n
}
o:f= *_i32(a,uint32(l0)+12)
if f==0{goto h
}
if f==0{goto p
}
ah=Fn18852(m,f,9046385)
a=m.M
if ah==0{goto q
}
aj=Fn18852(m,f,9046869)
a=m.M
if aj==0{goto r
}
al=Fn18852(m,f,9017062)
a=m.M
if al!=0{goto s
}
am= *(*int32)(unsafe.Add(a,_consts[121]))
c=am
c:if c<0{goto b
}
an= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(an)+28)=c
h:D= *_i32(a,uint32(l0)+68)
if D==0{goto t
}
ar=Fn17742(m,b,D)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
i=base.B2i32(0<ar)
u:at=int32(*_u8(a,uint32(l0)+60))
if at&3==0{d=i
goto d
}
E= *_i32(a,uint32(l0)+72)
if E==0{goto i
}
F= *_i32(a,uint32(l0)+76)
if F==0{goto i
}
if i==0{goto v
}
au=Fn17731(m,b,E,F)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d=base.B2i32(au!=0)
d:r= *_i32(a,uint32(l0)+64)
if r!= -1{goto w
}
u=d
x:g= *_i32(a,uint32(l0)+16)
if g!=0{goto y
}
W=u
z:if W==0{goto b
}
C=b
g:return C
b:Fn17726(m,b)
a=m.M
aU=m.ExcPending
if aU==0{return 0
}
a:return 0
m:aa=Fn21796(m,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa!=0{goto h
}
goto b
n:if h==0{goto A
}
ac=Fn18852(m,h,8501600)
a=m.M
if ac==0{goto B
}
ae=Fn18852(m,h,8873764)
a=m.M
if ae!=0{goto C
}
af= *(*int32)(unsafe.Add(a,_consts[122]))
e=af
e:if e<0{goto b
}
ag= *_i32(a,uint32(l0)+68)
*_i32(a,uint32(ag)+20)=e
goto o
A:e=1
goto e
B:ad= *(*int32)(unsafe.Add(a,_consts[123]))
e=ad
goto e
C:e= -1
goto e
p:c=4
goto c
q:ai= *(*int32)(unsafe.Add(a,_consts[124]))
c=ai
goto c
r:ak= *(*int32)(unsafe.Add(a,_consts[125]))
c=ak
goto c
s:c= -1
goto c
t:Fn17928(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn17929(m,9121902,1255,8687397)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
q=0
Fn17930(m,57,177,q,q)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
i=q
goto u
i:if i==0{goto D
}
aw=Fn17729(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
d=base.B2i32(aw!=0)
goto d
v:d=0
goto d
D:d=0
goto d
w:if d==0{goto b
}
G=0
ay= *_i32(a,uint32(b)+8)
if 1<uint32(r){k=G
goto f
}
j= *_i32(a,uint32(ay)+12)
if j==0{k=G
goto f
}
s=1
H=0
az= *_i32(a,uint32(j)+4)
if az!=s{t=H
goto j
}
aA= *_i32(a,uint32(j))
aB= *_i32(a,uint32(aA))
if aB!=1{t=H
goto j
}
aC= *_i32(a,uint32(j)+12)
t=base.B2i32(aC==0)
j:if t!=0{k=s
goto f
}
if r==1{goto E
}
aF= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aF& -4097
aG= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aG+1
k=s
f:I=k
F:u=base.B2i32(I!=0)
goto x
E:aD= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aD|4096
aE= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aE+1
I=1
goto F
y:if u==0{goto b
}
if g==0{goto G
}
l=g
v=8497425
H:aH=int32(*_i8(a,uint32(l)))
w=Fn18778(m,aH)
a=m.M
aI=int32(*_i8(a,uint32(v)))
J=Fn18778(m,aI)
a=m.M
if w!=J{L=J
goto I
}
K=1
aJ=int32(*_u8(a,uint32(l)))
if aJ!=0{l=l+K
v=v+K
goto H
}
L=w
I:if w-L==0{B=24168112
goto k
}
n=g
x=9057743
J:aK=int32(*_i8(a,uint32(n)))
y=Fn18778(m,aK)
a=m.M
aL=int32(*_i8(a,uint32(x)))
N=Fn18778(m,aL)
a=m.M
if y!=N{P=N
goto K
}
O=1
aM=int32(*_u8(a,uint32(n)))
if aM!=0{n=n+O
x=x+O
goto J
}
P=y
K:if y-P==0{B=24168120
goto k
}
o=g
z=8457891
L:aN=int32(*_i8(a,uint32(o)))
A=Fn18778(m,aN)
a=m.M
aO=int32(*_i8(a,uint32(z)))
Q=Fn18778(m,aO)
a=m.M
if A!=Q{S=Q
goto M
}
R=1
aP=int32(*_u8(a,uint32(o)))
if aP!=0{o=o+R
z=z+R
goto L
}
S=A
M:if A-S!=0{goto N
}
B=24168128
k:T= *_i32(a,uint32(B))
if T!= -1{U=T
goto l
}
N:V=0
O:W=base.B2i32(V!=0)
goto z
l:aQ= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aQ& -24577
aR= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aR+1
aS= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=aS|U
aT= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aT+1
V=1
goto O
G:U=0
goto l
}
func Fn22065(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,H,s,w,c,d,h,l,i,j,n,o,I,J,x,y int32
var K,t,L,u,N,O,P,p,b,q,r,g,k,z,A,B int32
var Q,C,D,R,S,E,T,F,U,V,v,W,X,Y,Z,aa int32
var G,ab,ac,ad,ae,af,e int32
f=0
H=m.G0
s=H-16
m.G0=s
if l0==f{goto i
}
if l1==0{goto f
}
w= *_i32(a,uint32(l1))
if w==0{goto f
}
c=l1
d=w
h=f
l=f
i=f
j=f
n=f
o=f
j:I=int32(*_u8(a,uint32(d)))
switch I-99{case 0:goto k
default:p=h
b=l
q=i
r=j
g=n
k=o
case 8:goto l
case 13:goto m
}
c:z=c+20
A= *_i32(a,uint32(z))
if A!=0{c=z
d=A
h=p
l=b
i=q
j=r
n=g
o=k
goto j
}
B= *_i32(a,uint32(l0))
if B==0{goto n
}
Q= *_i32(a,uint32(B)+4)
C=Q
o:if g==0{goto g
}
D=l0+8
R=Fn20066(m,D,g,k,C)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if R==0{goto p
}
E= *_i32(a,uint32(D))
if E==0{goto q
}
T= *_i32(a,uint32(E)+16)
F=T&983047
r:if F==2{goto g
}
Fn17928(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
Fn17929(m,9120084,258,8568294)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v=0
Fn17930(m,57,125,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e=v
b:m.G0=s+16
return e
i:e=0
goto b
f:af= *_i32(a,uint32(l0))
if af!=0{}
s:e=1
goto b
d:p=h
b=l
q=i
r=j
g=n
k=o
goto c
e:Fn17928(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn17929(m,9109188,u,8673768)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(s))=d
Fn17930(m,57,252,9040380,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
e=0
goto b
m:L=Fn37990(m,8594314,d+1)
a=m.M
if L!=0{goto d
}
if i==0{p=h
b=l
q=c
r=j
g=n
k=c
goto c
}
u=161
goto e
l:x=int32(*_u8(a,uint32(d)+1))
if x!=101{goto t
}
y=int32(*_u8(a,uint32(d)+2))
if y!=121{goto u
}
K=int32(*_u8(a,uint32(d)+3))
t=K
h:if t!=0{goto d
}
if j==0{p=h
b=c
q=i
r=c
g=n
k=o
goto c
}
u=150
goto e
k:J=Fn37990(m,8667469,d+1)
a=m.M
if J!=0{goto d
}
if h==0{p=c
b=l
q=i
r=j
g=c
k=o
goto c
}
u=126
goto e
t:t=101-x
goto h
u:t=121-y
goto h
a:return 0
n:C=0
goto o
g:if b==0{goto v
}
X= *_i32(a,uint32(b)+4)
if X!=5{goto w
}
Y= *_i32(a,uint32(l0)+4)
Z= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(b)+12)
G=l0+8
ab= *_i32(a,uint32(G))
ac=Fn22059(m,Y,Z,aa,ab)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn20064(m,G)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e=ac
goto b
p:e=0
goto b
q:F=0
goto r
v:e=1
goto b
w:e=0
goto b
goto s
}
func Fn22855(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,b,k,e,l,n,h,o,c,p,q,r,s,t,u,v int32
var w,x,y,z,A,B,C,D,E,F,G,i,f,H,d,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var j int32
_,_,_,_=A,C,U,W
if l0==0{goto d
}
if l1==0{goto d
}
g=l0+l1*40
b= *_i32(a,uint32(l0)+20)
k= *_i32(a,uint32(b)+528)
if k==0{goto g
}
f=l0
h:H= *_i32(a,uint32(f+24))
if H==0{goto b
}
d= *_i32(a,uint32(f+32))
if d==0{goto b
}
I= *_i32(a,uint32(b)+356)
if uint32(I)<=uint32(d){goto e
}
J= *_i32(a,uint32(b)+348)
if uint32(J)<=uint32(d){goto i
}
L= *_i32(a,uint32(b)+352)
if uint32(d)<uint32(L){goto e
}
N= *_i32(a,uint32(b)+336)
*_i32(a,uint32(d))=N
*_i32(a,uint32(b)+336)=d
b:j=f+40
if uint32(j)<uint32(g){f=j
goto h
}
d:return
g:e=l0
j:l=int32(*_u8(a,uint32(e+17)))
if l&144!=0{goto k
}
h=e+24
o= *_i32(a,uint32(h))
if o==0{goto l
}
c= *_i32(a,uint32(e+32))
p= *_i32(a,uint32(b)+356)
if uint32(p)<=uint32(c){goto f
}
q= *_i32(a,uint32(b)+348)
if uint32(q)<=uint32(c){goto m
}
s= *_i32(a,uint32(b)+352)
if uint32(c)<uint32(s){goto f
}
t= *_i32(a,uint32(b)+336)
*_i32(a,uint32(c))=t
*_i32(a,uint32(b)+336)=c
c: *_i32(a,uint32(h))=0
n:G=0
*_u16(a,uint32(e+16))=uint16(G)
l:i=e+40
if uint32(i)<uint32(g){e=i
goto j
}
goto d
k:Fn22978(m,e)
a=m.M
n=m.ExcPending
if n==0{goto n
}
a:return
f:u= *_i32(a,uint32(b)+528)
if u!=0{goto o
}
if c==0{goto c
}
w= *(*int32)(unsafe.Add(a,_consts[126]))
if w!=0{goto p
}
q:E= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[E].(func(*base.Module,int32))(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto c
m:r= *_i32(a,uint32(b)+344)
*_i32(a,uint32(c))=r
*_i32(a,uint32(b)+344)=c
goto c
o:Fn22852(m,b,c)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
goto c
p:x= *(*int32)(unsafe.Add(a,_consts[128]))
y=m.T0[x].(func(*base.Module,int32)int32)(m,c)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
A=28166848
B= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=B-y
C=28166884
D= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=D-1
goto q
e:O= *_i32(a,uint32(b)+528)
if O!=0{goto r
}
Q= *(*int32)(unsafe.Add(a,_consts[126]))
if Q!=0{goto s
}
t:Y= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[Y].(func(*base.Module,int32))(m,d)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
goto b
i:K= *_i32(a,uint32(b)+344)
*_i32(a,uint32(d))=K
*_i32(a,uint32(b)+344)=d
goto b
r:Fn22852(m,b,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
goto b
s:R= *(*int32)(unsafe.Add(a,_consts[128]))
S=m.T0[R].(func(*base.Module,int32)int32)(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=28166848
V= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=V-S
W=28166884
X= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=X-1
goto t
}
func Fn23400(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,r,s,t,u,v,w,d,x,y,z,h,A,B,C,b int32
var D,E,F,G,H,I,J,K,L,N,O,i,j,P,Q,R int32
var e,S,T,k,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,l int32
var af,ag,n,f,ah int32
var g,o,c,p int64
_,_,_,_=H,J,Z,ab
q=m.G0
r=m.G4
if q-r<65536{goto f
}
s=m.G0
m.G0=s-32
g= *_i64(a,uint32(l0)+8)
o=base.I64_extend_i32_u(l1)
if uint64(o)<uint64(g){goto g
}
c=o+g+10
h:t=int32(*_u8(a,uint32(l0)+24))
if t!=0{goto i
}
R= *_i32(a,uint32(l0)+4)
e=R-8
S=Fn22857(m)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto j
}
k:V= *(*int32)(unsafe.Add(a,_consts[126]))
if V!=0{goto l
}
m:ad= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[ad].(func(*base.Module,int32))(m,e)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
l=1
*_u8(a,uint32(l0)+24)=uint8(l)
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=100
*_i32(a,uint32(l0)+4)=l0+26
af=int32(*_u8(a,uint32(l0)+25))
ag=af|l
*_u8(a,uint32(l0)+25)=uint8(ag)
f=7
b:ah=m.G0
m.G0=ah+32
return f
f:base.Wasm_trap_unreachable()
for{}
g:c=g<<1
goto h
c:f=n
goto b
d: *_i64(a,uint32(l0)+8)=c
n=0
goto c
i:u=int32(*_u8(a,uint32(l0)+25))
if u!=0{n=1
goto c
}
v=Fn22857(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v==0{goto n
}
o:y=int32(*_u8(a,uint32(l0)+25))
z=y|1
*_u8(a,uint32(l0)+25)=uint8(z)
h= *_i32(a,uint32(l0))
if h!=0{goto p
}
q:B=int32(*_u8(a,uint32(l0)+24))
if B!=0{goto e
}
C= *_i32(a,uint32(l0)+4)
b=C-8
p= *_i64(a,uint32(b))
if 2<=uint64(p){goto r
}
D= *(*int32)(unsafe.Add(a,_consts[126]))
if D!=0{goto s
}
t:L= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[L].(func(*base.Module,int32))(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e:O=1
*_u8(a,uint32(l0)+24)=uint8(O)
*_i64(a,uint32(l0)+16)=0
*_i64(a,uint32(l0)+8)=100
*_i32(a,uint32(l0)+4)=l0+26
f=7
goto b
u: *_i64(a,uint32(d))=1
i=d+8
j= *_i32(a,uint32(l0)+16)
if j!=0{goto v
}
w:Q=0
*_u8(a,uint32(l0)+24)=uint8(Q)
*_i32(a,uint32(l0)+4)=i
goto d
a:return 0
n:d=Fn22859(m,c+9)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if d!=0{goto u
}
goto o
p:Fn22993(m,h)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
goto q
r: *_i64(a,uint32(b))=p-1
goto e
s:E= *(*int32)(unsafe.Add(a,_consts[128]))
F=m.T0[E].(func(*base.Module,int32)int32)(m,b)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=28166848
I= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=I-F
J=28166884
K= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=K-1
goto t
v:P= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,i,P,j)
goto w
x: *_i32(a,uint32(l0)+4)=k+8
goto d
j:k=Fn22861(m,e,c+9)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if k!=0{goto x
}
goto k
l:W= *(*int32)(unsafe.Add(a,_consts[128]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=ac-1
goto m
}
func Fn23815(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var t,u,v,w,x,c,n,f,q int64
var r,y,g,o,H,I,z,J,K,L,i,A,N,O,j,P int32
var Q,B,p,h,b,k,R,S,C,T,U,V,D,d,e,E int32
var F,W,X,Y,Z,s,l,G,aa,ab int32
t=0
if 0<l1{goto j
}
w=t
k:N=Fn22857(m)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if N!=0{goto e
}
x=base.I64_extend_i32_s(l3)
j=Fn22859(m,x*base.I64_extend_i32_s(l1-1)+w+1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if j==0{goto e
}
if 0<l1{goto l
}
q=0
m:aa=0
*_u8(a,uint32(j+base.I32_wrap_i64(q)))=uint8(aa)
Fn23000(m,l0,j,q,15565,16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
return
j:r=l2
u=t
y=l1
n:g= *_i32(a,uint32(r))
o=int32(*_u16(a,uint32(g)+16))
if o&2==0{goto f
}
H=int32(*_u8(a,uint32(g)+18))
if H!=1{goto f
}
I= *_i32(a,uint32(g)+12)
i=I
b:v=u+base.I64_extend_i32_s(i)
A=y-1
if A!=0{r=r+4
u=v
y=A
goto n
}
w=v
goto k
f:if o&16!=0{goto o
}
if o&1!=0{i=0
goto b
}
K=Fn22983(m,g,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
i=K
goto b
o:z= *_i32(a,uint32(g)+12)
if o&1024==0{i=z
goto b
}
J= *_i32(a,uint32(g))
i=J+z
goto b
a:return
l:B=l1
p=l2
c=0
h=0
p:b= *_i32(a,uint32(p))
k=int32(*_u16(a,uint32(b)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&-6148914691236517206!=0{f=c
l=h
goto c
}
if k&2==0{goto g
}
R=int32(*_u8(a,uint32(b)+18))
if R!=1{goto g
}
S= *_i32(a,uint32(b)+12)
d=b
e=S
d:E=int32(*_u16(a,uint32(d)+16))
F=514
if E&F!=F{goto h
}
W=int32(*_u8(a,uint32(d)+18))
if W!=1{goto h
}
X= *_i32(a,uint32(d)+8)
s=X
q:if s==0{f=c
l=h
goto c
}
if l3<=0{n=c
goto i
}
if h==0{n=c
goto i
}
if l3!=0{goto r
}
s:n=c+x
i:if e!=0{goto t
}
u:f=n+base.I64_extend_i32_s(e)
l=1
c:G=B-1
if G!=0{B=G
p=p+4
c=f
h=l
goto p
}
q=f
goto m
e:Fn22993(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
return
g:if k&16!=0{goto v
}
if k&1!=0{d=b
e=0
goto d
}
U=Fn22983(m,b,1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
D= *_i32(a,uint32(p))
if D==0{f=c
l=h
goto c
}
d=D
e=U
goto d
v:C= *_i32(a,uint32(b)+12)
if k&1024==0{d=b
e=C
goto d
}
T= *_i32(a,uint32(b))
d=b
e=T+C
goto d
h:if E&1!=0{f=c
l=h
goto c
}
Y=Fn22866(m,d,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
s=Y
goto q
r:base.MemoryCopy(m,j+base.I32_wrap_i64(c),l4,l3)
goto s
t:base.MemoryCopy(m,j+base.I32_wrap_i64(n),s,e)
goto u
}
func Fn23975(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,y,z,A,c,o,B,C,D,d,p,q,E,F,G,H int32
var e,j,f,r,s,I,J,K,L,h,t,u,N,O,g,P int32
var k,v,w,Q,R,S,x,l,T,b,U,V,i,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af int32
_,_,_=C,aa,ac
n=0
y=m.G0
z=m.G4
if y-z<65536{goto h
}
A=m.G0
c=A-16
m.G0=c
if uint32(l1-3)<=4294967293{goto i
}
d= *_i32(a,uint32(l2))
if d==0{e=n
goto c
}
p=int32(*_u16(a,uint32(d)+16))
q=514
if p&q!=q{goto e
}
E=int32(*_u8(a,uint32(d)+18))
if E!=1{goto e
}
F= *_i32(a,uint32(d)+8)
e=F
c:if l1==1{goto j
}
j=0
f= *_i32(a,uint32(l2)+4)
if f==j{h=j
goto d
}
r=int32(*_u16(a,uint32(f)+16))
s=514
if r&s!=s{goto f
}
I=int32(*_u8(a,uint32(f)+18))
if I!=1{goto f
}
J= *_i32(a,uint32(f)+8)
h=J
d:t=h
u=e
k:N= *_i32(a,uint32(l0))
O= *_i32(a,uint32(N)+20)
g=Fn24210(m,O,u,t,c+12)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if g==0{goto l
}
*_i32(a,uint32(l0)+20)=g
R= *_i32(a,uint32(l0))
S=int32(*_u8(a,uint32(R)+16))
if S&1!=0{goto m
}
n:V= *_i32(a,uint32(c)+12)
i=V
o:if i==0{goto g
}
W= *(*int32)(unsafe.Add(a,_consts[126]))
if W!=0{goto p
}
q:ae= *(*int32)(unsafe.Add(a,_consts[127]))
m.T0[ae].(func(*base.Module,int32))(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g:m.G0=c+16
return
h:base.Wasm_trap_unreachable()
for{}
i:o=1
*_i32(a,uint32(l0)+20)=o
B= *_i32(a,uint32(l0))
C=Fn22917(m,B,9555454,-1,o,-1)
a=m.M
D=m.ExcPending
if D==0{goto g
}
a:return
e:if p&1!=0{e=n
goto c
}
G=Fn22866(m,d,1)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=G
goto c
j:t=e
u=8749315
goto k
f:if r&1!=0{h=j
goto d
}
K=Fn22866(m,f,1)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=K
goto d
l:k= *_i32(a,uint32(c)+12)
if k!=0{goto r
}
v=8807152
s:w= -1
Fn22991(m,l0,v,w,1,w)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
i=k
goto o
r:v=k
goto s
m:switch g-100{case 0:goto t
case 1:goto u
default:}
if g==516{b=9269090
goto b
}
x=8646069
l=g&255
if 28<uint32(l){b=x
goto b
}
if int32(1)<<(uint(l)%32)&21037060!=0{b=x
goto b
}
T= *_i32(a,uint32(l<<2)+uint32(_consts[131]))
b=T
b:Fn22991(m,l0,b,-1,1,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto n
u:b=8953956
goto b
t:b=8953370
goto b
p:X= *(*int32)(unsafe.Add(a,_consts[128]))
Y=m.T0[X].(func(*base.Module,int32)int32)(m,i)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=28166848
ab= *(*int32)(unsafe.Add(a,_consts[129]))
*(*int32)(unsafe.Add(a,_consts[129]))=ab-Y
ac=28166884
ad= *(*int32)(unsafe.Add(a,_consts[130]))
*(*int32)(unsafe.Add(a,_consts[130]))=ad-1
goto q
}
func Fn24076(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var w,x,y,c,f,j,z,G,H,p,d,I,q,J,K,L int32
var N,A,O,k,B,P,Q,b,R,r,s,t,g,S,h,C int32
var D,T,U,l,V,E,n,o,u,W,X,Y,e,F int32
var i,v int64
w=0
x= *_i32(a,uint32(l0)+8)
if x==w{goto g
}
F=x
h:return F
g:y=32768
if y<=l3{goto i
}
c=l3
j:f= *_i32(a,uint32(l0))
if f==0{goto k
}
j= *_i32(a,uint32(f)+16)
if l1&1==0{goto c
}
if j<=0{goto c
}
z=7
G=Fn22857(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G!=0{e=z
goto b
}
p=c+37
d=Fn22859(m,base.I64_extend_i32_u(p))
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d==0{e=z
goto b
}
if p!=0{goto l
}
m: *_i32(a,uint32(d)+12)=c
*_i32(a,uint32(d)+8)=c
q=d+36
*_i32(a,uint32(d)+4)=q
if c!=0{goto n
}
o:J= *_i32(a,uint32(l0)+4)
K= *_i32(a,uint32(J)+60)
if K!=0{goto p
}
q:N= *_i32(a,uint32(f)+16)
A=f+N*24+16
O= *_i32(a,uint32(A))
*_i32(a,uint32(d)+20)=O
*_i32(a,uint32(A))=d
r:e=0
b: *_i32(a,uint32(l0)+8)=e
F=e
goto h
i:c=y
goto j
d: *_i32(a,uint32(r)+16)=s+1
t=r+s*24
g=t+20
v=0
*_i64(a,uint32(g))=v
*_i64(a,uint32(t+28))=v
*_i64(a,uint32(t+36))=v
if l3<0{goto s
}
h=c
t:C=0
D=7
T=Fn22857(m)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto u
}
l=Fn22859(m,base.I64_extend_i32_s(h)+1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if l==0{goto v
}
if h!=0{goto w
}
x:E=0
*_u8(a,uint32(l+h))=uint8(E)
n=l
o=E
u=1
e: *_i32(a,uint32(g)+12)=c
*_i32(a,uint32(g)+8)=c
*_i32(a,uint32(g)+4)=n
if u==0{e=o
goto b
}
W= *_i32(a,uint32(l0)+4)
X= *_i32(a,uint32(W)+60)
if X==0{e=o
goto b
}
Y=Fn37997(m,n)
a=m.M
*_i32(a,uint32(g)+8)=Y
goto r
f:B=7
P=Fn22857(m)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P!=0{e=B
goto b
}
b=Fn22861(m,f,base.I64_extend_i32_u(k*24+236))
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b==0{e=B
goto b
}
if f==0{goto y
}
z: *_i32(a,uint32(b)+16)=k
*_i32(a,uint32(l0))=b
r=b
s=k
goto d
k:k=w
goto f
c:if j&7==0{k=j
goto f
}
r=f
s=j
goto d
a:return 0
l:base.MemoryFill(m,d,int32(0),p)
goto m
n:base.MemoryCopy(m,q,l2,c)
goto o
p:L=Fn37997(m,q)
a=m.M
*_i32(a,uint32(d)+8)=L
goto q
y: *_i32(a,uint32(b)+40)=0
i=0
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b)+24)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
*_i64(a,uint32(b))=i
goto z
s:S=Fn37997(m,l2)
a=m.M
h=S
goto t
u:n=0
o=D
u=C
goto e
v:n=0
o=D
u=C
goto e
w:base.MemoryCopy(m,l,l2,h)
goto x
}
func Fn24210(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var u,b,e,v,w,x,y,f,z,g,h,c,A,B,i,C int32
var D,E,F,j,G,k,l,H,n,I,o,p,q,J,K,L int32
var r,s,N,O,P,t,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad int32
var d,ae,af int64
_,_,_,_=x,U,X,aa
u=m.G0
b=u-80
m.G0=b
d=0
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+40)=d
*_i32(a,uint32(b)+36)=l2
*_i32(a,uint32(b)+32)=l1
*_i32(a,uint32(b)+28)=l0
*_i32(a,uint32(b)+16)=l1
*_i32(a,uint32(b)+20)=l2
e=Fn24212(m,b+28,9574614,b+16)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if e!=0{goto f
}
f=7
z= *_i32(a,uint32(b)+68)
if z==f{goto g
}
g=0
h: *_i32(a,uint32(b)+68)=g
h= -1
i: *_i32(a,uint32(b)+4)=l2
*_i32(a,uint32(b))=l1
c=Fn24212(m,b+28,9236208,b)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if c==0{goto b
}
B=int32(*_u16(a,uint32(c)+144))
i=h+B
C=base.I32_div_s(i,int32(2))
*_i32(a,uint32(b)+44)=C
if i<=1{goto j
}
E=Fn22901(m,c)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if E!=100{goto c
}
j= *_i32(a,uint32(c)+120)
if j==0{goto d
}
G=int32(*_u16(a,uint32(c)+144))
if uint32(G)<2{goto d
}
n=j+40
k:I=int32(*_u16(a,uint32(n)+16))
o= *_i32(a,uint32(c))
p= *_i32(a,uint32(c)+36)
if p==0{goto l
}
m:K=Fn22912(m,o,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
r=K
n: *_i32(a,uint32(c)+36)=r
*_i32(a,uint32(b)+40)=base.I32_wrap_i64(int64(base.Ui64(int64(1347440720))>>(uint(base.I64_extend_i32_u(I&63))%64)))&1
c:s=Fn22907(m,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if s==11{goto b
}
*_i32(a,uint32(b)+68)=s
b:O= *_i32(a,uint32(b)+44)
if 0<O{goto o
}
p:T= *_i32(a,uint32(b)+48)
U=Fn22907(m,T)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+52)
X=Fn22907(m,W)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+56)
aa=Fn22907(m,Z)
a=m.M
ab=m.ExcPending
if ab==0{ac= *_i32(a,uint32(b)+72)
*_i32(a,uint32(l3))=ac
ad= *_i32(a,uint32(b)+68)
m.G0=b+80
return ad
}
a:return 0
f:w=int32(*_u16(a,uint32(e)+144))
x=Fn22907(m,e)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
h=1-w
goto i
g:g=f
goto h
j:Fn24213(m,b+28,8967354,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto c
d:k= *_i32(a,uint32(c))
l=25
*_i32(a,uint32(k)+64)=l
Fn22921(m,k,l)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=24564760
goto k
l:q=0
J=int32(*_u8(a,uint32(o)+87))
if J==q{r=q
goto n
}
goto m
o:P= *_i32(a,uint32(b)+68)
if P==0{goto q
}
e:ae=int64(*_i32(a,uint32(b)+60))
Fn24215(m,b+28,9016554,ae)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
af=int64(*_i32(a,uint32(b)+64))
Fn24215(m,b+28,8485787,af)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto p
q:t=0
Fn24214(m,b+28,t,t,1)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto e
goto e
}
func Fn24490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32){a:=m.M
var e,q,b,r,l,s,t,u,v,w,x,y,z,A,B,C int32
var c,D,E,F,d,n,o,G,H,I,J,f,K,L,h,N int32
var O,p,i,j,P,Q,R int32
var g,k int64
e=0
q=m.G0
b=q-2144
m.G0=b
r=int32(*_u8(a,uint32(l0)+1075))
if r&64==e{c=e
goto b
}
l= *_i32(a,uint32(l0)+2064)
if l!=0{goto d
}
u= *(*int32)(unsafe.Add(a,_consts[132]))
if u<=0{c=e
goto b
}
e:g= *_i64(a,uint32(l0)+1568)
k= *_i64(a,uint32(l0)+80)
if 0<=k{goto f
}
if 0<=g{goto g
}
B=Fn24725(m,b+96,2048,9607218,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
c=B
b:if l1!=0{goto h
}
d=c
i:if l2==0{f=d
goto c
}
n=2048-d
o=b+96+d
if 0<l3{goto j
}
*_i32(a,uint32(b)+16)=l2
I=Fn24725(m,o,n,9607260,b+16)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=I+d
c:K=Fn24721(m,b+96+f,2048-f,l4,l5)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
h=K+f
if 2046<=uint32(h){goto k
}
p=h
i=h+1
l:j=b+96
P=0
*_u8(a,uint32(i+j))=uint8(P)
Q=10
*_u8(a,uint32(j+p))=uint8(Q)
Fn24487(m,l0,j,i)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
m.G0=b+2144
return
d:s= *_i32(a,uint32(l)+4)
if s<=0{c=e
goto b
}
t= *(*int32)(unsafe.Add(a,_consts[132]))
if 0<t{goto e
}
c=e
goto b
f:if 0<=g{goto m
}
*_i64(a,uint32(b)+64)=k
x=Fn24725(m,b+96,2048,9607225,b- -64)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
c=x
goto b
m: *_i64(a,uint32(b)+56)=g
*_i64(a,uint32(b)+48)=k
v=Fn24725(m,b+96,2048,9607376,b+48)
a=m.M
w=m.ExcPending
if w==0{c=v
goto b
}
a:return
g: *_i64(a,uint32(b)+80)=g
z=Fn24725(m,b+96,2048,9607366,b+80)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
c=z
goto b
h:D= *_i32(a,uint32(l1))
*_i32(a,uint32(b)+32)=D
E=Fn24725(m,b+96+c,2048-c,9607260,b+32)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=E+c
goto i
j: *_i32(a,uint32(b)+4)=l3
*_i32(a,uint32(b))=l2
G=Fn24725(m,o,n,9607389,b)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
f=G+d
goto c
k:N=46
*_u8(a,uint32(b)+2141)=uint8(N)
O=11822
*_u16(a,uint32(b)+2139)=uint16(O)
p=2046
i=2047
goto l
}
func Fn24663(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32)int32{a:=m.M
var B,k,C,e,D,f,E,c,F,d,G,g,h,r,s,H int32
var I,J,K,t,j,u,L,b,N,n,v,o,w,p,x,q int32
var y,z,A,l,i int32
B=l5
k=0
if l0!=0{goto j
}
e=k
k:if l1!=0{goto l
}
f=k
m:if l2!=0{goto n
}
c=k
o:if l3!=0{goto p
}
d=k
q:if l4!=0{goto r
}
g=0
s:h= *_i32(a,uint32(l6))
if h==0{goto e
}
*_i32(a,uint32(l6))=0
r= *_i32(a,uint32(h)+20)
if r!=0{goto t
}
u:H= *_i32(a,uint32(h)+28)
Fn25406(m,h,H+36)
a=m.M
I=m.ExcPending
if I!=0{goto c
}
J= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[J].(func(*base.Module,int32))(m,h)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
e:if l0!=0{goto b
}
if l1!=0{goto b
}
if c!=0{goto b
}
if d!=0{goto b
}
t=0
if g==t{l=t
goto d
}
b:j=43
if 8000000<uint32(e){i=j
goto a
}
if 8000000<uint32(f){i=j
goto a
}
if 8000000<uint32(c){i=j
goto a
}
if 8000000<uint32(d){i=j
goto a
}
if 8000000<uint32(g){i=j
goto a
}
u=e+f+c+d+g
L= *(*int32)(unsafe.Add(a,_consts[133]))
b=m.T0[L].(func(*base.Module,int32,int32)int32)(m,1,u+40)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if b==0{goto v
}
*_u8(a,uint32(b)+24)=uint8(B)
*_i32(a,uint32(b)+20)=1
*_i32(a,uint32(b)+28)=u+4
n=b+32
*_i32(a,uint32(b))=n
if e==0{goto f
}
v=e+1
if v==0{goto f
}
base.MemoryCopy(m,n,l0,v)
f:o=n+e+1
*_i32(a,uint32(b)+4)=o
if f==0{goto g
}
w=f+1
if w==0{goto g
}
base.MemoryCopy(m,o,l1,w)
g:p=o+f+1
*_i32(a,uint32(b)+8)=p
if c==0{goto h
}
x=c+1
if x==0{goto h
}
base.MemoryCopy(m,p,l2,x)
h:q=p+c+1
*_i32(a,uint32(b)+12)=q
if d==0{goto i
}
y=d+1
if y==0{goto i
}
base.MemoryCopy(m,q,l3,y)
i:z=q+d+1
*_i32(a,uint32(b)+16)=z
if g==0{l=b
goto d
}
A=g+1
if A==0{l=b
goto d
}
base.MemoryCopy(m,z,l4,A)
l=b
d: *_i32(a,uint32(l6))=l
i=0
a:return i
j:C=Fn37997(m,l0)
a=m.M
e=C
goto k
l:D=Fn37997(m,l1)
a=m.M
f=D
goto m
n:E=Fn37997(m,l2)
a=m.M
c=E
goto o
p:F=Fn37997(m,l3)
a=m.M
d=F
goto q
r:G=Fn37997(m,l4)
a=m.M
g=G
goto s
t:s=r-1
*_i32(a,uint32(h)+20)=s
if s!=0{goto e
}
goto u
c:return 0
v:return 27
}
func Fn24966(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,y,z,A,B,C,D,E,F,G,H,n,I,c,J,o int32
var K,p,L,N,O,P,d,Q,R,j,S,q,T,U,V,W int32
var e,X,Y,Z,aa,ab,ac,ad,ae,af,f,b,ag,ah,r,ai int32
var aj,s,ak,g,k,t,l,u,al,am,an,ao,v int32
var i,w,x int64
h=0
i=0
*_i64(a,uint32(l0)+16)=i
*_i64(a,uint32(l0)+24)=i
*_i32(a,uint32(l0)+124)=h
*_u16(a,uint32(l0)+76)=uint16(h)
*_i64(a,uint32(l0)+56)=i
*_i64(a,uint32(l0)+64)=i
y=int32(*_u8(a,uint32(l0)+159))
z=y&247
*_u8(a,uint32(l0)+159)=uint8(z)
A=int32(*_u16(a,uint32(l0)+157))
B=A&63620
*_u16(a,uint32(l0)+157)=uint16(B)
C= *_i32(a,uint32(l0)+144)
D= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[D].(func(*base.Module,int32))(m,C)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(l0)+144)=0
F= *_i32(a,uint32(l0)+148)
G= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[G].(func(*base.Module,int32))(m,F)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
*_i32(a,uint32(l0)+148)=n
I=m.G0
c=I-16
m.G0=c
J=int32(*_u8(a,uint32(l1)+277))
if J&128==n{f=h
goto c
}
o= *_i32(a,uint32(l1)+208)
K=int32(*_u8(a,uint32(l1)+1075))
if K&64==0{goto b
}
p= *_i32(a,uint32(l1)+2064)
if p!=0{goto e
}
O= *(*int32)(unsafe.Add(a,_consts[134]))
if O<=0{goto b
}
f:Fn24495(m,l1,8556926,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
b:if o!=0{goto g
}
h:T=int32(*_u16(a,uint32(l1)+277))
U=T&65407
*_u16(a,uint32(l1)+277)=uint16(U)
V=int32(*_u8(a,uint32(l1)+279))
W=V&223
*_u8(a,uint32(l1)+279)=uint8(W)
i:e= *_i32(a,uint32(l1)+208)
if e==0{f=h
goto c
}
X= *_i32(a,uint32(e)+4)
*_i32(a,uint32(l1)+208)=X
Y= *_i32(a,uint32(e))
Z= *_i32(a,uint32(Y)+12)
m.T0[Z].(func(*base.Module,int32,int32))(m,l1,e)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[ab].(func(*base.Module,int32))(m,e)
a=m.M
ac=m.ExcPending
if ac==0{goto i
}
a:return 0
c:m.G0=c+16
if f!=0{goto d
}
b=l0+92
ag=int32(*_u8(a,uint32(l0)+159))
if ag&4==0{goto j
}
s= *_i32(a,uint32(b))
if s!=0{goto k
}
l: *_i32(a,uint32(b)+4)=0
al= *_i32(a,uint32(l1)+740)
am= *_i32(a,uint32(l0)+116)
if al==am{goto d
}
Fn24276(m,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(l1)+740)
v=1
*_i32(a,uint32(b)+16)=0
x=0
*_i64(a,uint32(b)+8)=x
*_i64(a,uint32(b))=x
*_i32(a,uint32(b)+24)=ao
*_i32(a,uint32(b)+28)=v
*_i32(a,uint32(b)+20)=v
d:return f
e:L= *_i32(a,uint32(p)+4)
if L<=0{goto b
}
N= *(*int32)(unsafe.Add(a,_consts[134]))
if 0<N{goto f
}
goto b
m:ad= *_i32(a,uint32(d))
ae= *_i32(a,uint32(ad))
*_i32(a,uint32(c)+4)=j
*_i32(a,uint32(c))=ae
Fn24486(m,l1,9105856,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
f=j
goto c
g:d=o
n:Q= *_i32(a,uint32(d))
R= *_i32(a,uint32(Q)+28)
j=m.T0[R].(func(*base.Module,int32,int32,int32)int32)(m,l1,d,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if j!=0{goto m
}
q= *_i32(a,uint32(d)+4)
if q!=0{d=q
goto n
}
goto h
j:ah= *_i32(a,uint32(l1)+740)
r=1
*_i32(a,uint32(b)+16)=0
w=0
*_i64(a,uint32(b)+8)=w
*_i64(a,uint32(b))=w
*_i32(a,uint32(b)+24)=ah
*_i32(a,uint32(b)+28)=r
*_i32(a,uint32(b)+20)=r
ai=int32(*_u8(a,uint32(l0)+159))
aj=ai|4
*_u8(a,uint32(l0)+159)=uint8(aj)
return f
k:ak= *_i32(a,uint32(b)+8)
k=s
l=ak
g=k
t=l
o:u= *_i32(a,uint32(g))
*_i32(a,uint32(g))=t
if u!=0{k=u
l=g
g=k
t=l
goto o
}
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b))=0
goto l
}
func Fn25179(m*base.Module,l0 int32){a:=m.M
var b,j,k,l,n,o,p,e,g,h,q,r,s,f,i,t int32
var u,c,v,w,x,y,z,A,B,C,D,E,F,G,H,I int32
var J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var aa,ab,ac,ad,ae,af,ag,ah,ai int32
var d int64
b=l0+804
Fn25169(m,b,46)
a=m.M
j=m.ExcPending
if j!=0{goto a
}
Fn25169(m,b,3)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
Fn25169(m,b,61)
a=m.M
l=m.ExcPending
if l!=0{goto a
}
Fn25169(m,b,49)
a=m.M
n=m.ExcPending
if n!=0{goto a
}
Fn25169(m,b,16)
a=m.M
o=m.ExcPending
if o!=0{goto a
}
p= *_i32(a,uint32(b))
e=0
g=p
h= -1
c:q= *_i32(a,uint32(e+g))
r= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[r].(func(*base.Module,int32))(m,q)
a=m.M
s=m.ExcPending
if s!=0{goto a
}
f= *_i32(a,uint32(b))
*_i32(a,uint32(f+e))=0
i=h+1
t=int32(*_u8(a,uint32(b)+62))
u=int32(*_u8(a,uint32(t)+uint32(_consts[135])))
if uint32(i)<uint32(u){e=e+4
g=f
h=i
goto c
}
c=l0+816
if c!=f{goto d
}
b: *_i32(a,uint32(c)+48)=0
d=0
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
*_i32(a,uint32(b))=c
x=3
*_u8(a,uint32(b)+62)=uint8(x)
*_i32(a,uint32(b)+8)=l0+856
*_i32(a,uint32(b)+4)=l0+848
y= *_i32(a,uint32(l0)+316)
z= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[z].(func(*base.Module,int32))(m,y)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*_i32(a,uint32(l0)+316)=0
B= *_i32(a,uint32(l0)+868)
C= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[C].(func(*base.Module,int32))(m,B)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
*_i32(a,uint32(l0)+868)=0
E= *_i32(a,uint32(l0)+872)
F= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[F].(func(*base.Module,int32))(m,E)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(l0)+872)=0
H= *_i32(a,uint32(l0)+876)
I= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[I].(func(*base.Module,int32))(m,H)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
*_i32(a,uint32(l0)+876)=0
K= *_i32(a,uint32(l0)+880)
L= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[L].(func(*base.Module,int32))(m,K)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+880)=0
O= *_i32(a,uint32(l0)+884)
P= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[P].(func(*base.Module,int32))(m,O)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(l0)+884)=0
R= *_i32(a,uint32(l0)+888)
S= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[S].(func(*base.Module,int32))(m,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+888)=0
U= *_i32(a,uint32(l0)+892)
V= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[V].(func(*base.Module,int32))(m,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(l0)+892)=0
X= *_i32(a,uint32(l0)+896)
Y= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[Y].(func(*base.Module,int32))(m,X)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+896)=0
Fn24512(m,l0+1972)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn24512(m,l0+1960)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(l0)+496)
Fn24679(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(l0)+496)
af= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[af].(func(*base.Module,int32))(m,ae)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l0)+496)=0
ah= *_i32(a,uint32(l0)+2060)
Fn25070(m,ah)
a=m.M
ai=m.ExcPending
if ai==0{*_i32(a,uint32(l0)+2060)=0
return
}
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[21]))
m.T0[v].(func(*base.Module,int32))(m,f)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
goto b
}
func Fn25275(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var B,b,C,g,D,n,o,E,F,G,p,q,r,c,h,H int32
var i,I,J,j,K,s,k,t,u,v,L,l,w,x,d,e int32
var f,y,z,N,O,P,A,Q int32
_=E
B=m.G0
b=B-1104
m.G0=b
if l6==0{goto a
}
C= *_i32(a,uint32(l6)+8)
g= *_i32(a,uint32(C)+36)
if g==0{goto a
}
D= *_i32(a,uint32(g)+360)
if D==0{goto a
}
if 1<uint32(l0){goto a
}
n=l1-768
if 5<=uint32(n){goto j
}
G= *_i32(a,uint32(n<<2)+uint32(_consts[136]))
p=G
k:if l1==0{goto d
}
if 4294967293<uint32(l2-258){goto d
}
q=9844351
r=l1>>8
if r!=3{c=q
goto e
}
if l2==0{c=q
goto e
}
switch l2-20{case 0:h=8667326
goto f
case 1:i=8470242
goto g
case 2:k=8957160
goto h
case 3:goto l
default:c=8707957
}
e:switch l2-20{case 0:h=c
goto f
case 1:i=c
goto g
default:k=c
}
h:if l4==0{goto m
}
t=int32(*_u8(a,uint32(l3)))
u=8707961
if r!=3{l=u
goto i
}
v=(t+2)&255
if 69<uint32(v){l=u
goto i
}
L= *_i32(a,uint32(v<<2)+uint32(_consts[137]))
l=L
i:w=t
x=l
n:d=k
e=w
f=x
b: *_i32(a,uint32(b+16))=e
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+8)=d
*_i32(a,uint32(b))=p
if l0!=0{goto o
}
y=9249839
p: *_i32(a,uint32(b)+4)=y
z=b+48
N=Fn24725(m,z,1024,9792845,b)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
Fn24485(m,g,0,z,N)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
d:if l0==1{goto q
}
A=5
r:Fn24485(m,g,A,l3,l4)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
a:m.G0=b+1104
return
j: *_i32(a,uint32(b)+32)=l1
o=32
E=Fn24725(m,b+1072,o,9513085,b+o)
a=m.M
F=m.ExcPending
if F==0{p=b+1072
goto k
}
c:return
l:k=9145398
goto h
g:if uint32(l4)<2{goto s
}
I=int32(*_u8(a,uint32(l3)+1))
J=int32(*_u8(a,uint32(l3)))
j=I|J<<8
if uint32(j&255)<=121{goto t
}
s=8707918
u:d=i
e=j
f=s
goto b
f:if l4!=0{H=int32(*_u8(a,uint32(l3)))
d=h
e=H
f=9116273
goto b
}
d=h
e=0
f=8965336
goto b
s:d=i
e=0
f=8965336
goto b
t:K= *_i32(a,uint32(j&127<<2)+uint32(_consts[138]))
s=K
goto u
m:w=0
x=8965336
goto n
o:y=9181724
goto p
q:A=6
goto r
}
func Fn26192(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32){a:=m.M
var v,U,c,V,g,w,W,X,Y,x,y,Z,h,z,A,B int32
var C,d,aa,ab,i,j,k,l,n,o,p,e,q,r,s,t int32
var ac,ad,D,E,F,G,ae,H,I,af,J,K,L,b,N,O int32
var P,Q,R,S,f,u,T int32
_=V
v=0
U=m.G0
c=U-16
m.G0=c
V=Fn26190(m,l0,l1,l2,l3,l8,l8+646352,l1,l4,l9,l10)
a=m.M
g=c+8
w=l4<<4
W= *_i32(a,uint32(w)+uint32(_consts[139]))
if W==v{goto c
}
Y= *_i32(a,uint32(w)+uint32(_consts[140]))
x= *_i32(a,uint32(l5))
*_i32(a,uint32(g))=x
y=0
if Y==y{h=y
goto a
}
Z= *_i32(a,uint32(l5)+4)
h=128-(x+Z)
a: *_i32(a,uint32(g)+4)=h
z=0
if z<l2{goto d
}
A=z
e:B=0
if B<l1{goto f
}
C=B
g:d=1
aa= *_i32(a,uint32(c)+12)
ab= *_i32(a,uint32(c)+8)
i=l0
j=l6
k=l8
l=l0<<(uint(d)%32)
n=l6<<(uint(d)%32)
o=v
h:if o==A{goto i
}
p=C
e=k
q=n
r=l
s=i
t=j
j:if p!=0{goto k
}
i=i+l3
j=j+l7
k=k+l1<<2
l=l+l3<<(uint(d)%32)
n=n+l7<<(uint(d)%32)
o=o+1
goto h
c: *_i32(a,uint32(g))=0
X= *_i32(a,uint32(l5)+4)
h=128-X
goto a
d:A=l2
goto e
f:C=l1
goto g
i:m.G0=c+16
return
k:if l10!=0{goto l
}
ad=int32(*_u8(a,uint32(s)))
D=ad
m:E=D&65535
F=E<<11
G=E<<4
if base.B2i32(4294967291<uint32(l4-14))==0{goto n
}
I=F
o:af= *_i32(a,uint32(e)+uint32(_consts[141]))
J=(af-G)*aa+I
p:K=(J<<5+32768)>>16
L=0
if L<K{goto q
}
b=L
r:switch l9-10{case 0:goto s
default:case 2:goto t
}
N=255
if uint32(N)<=uint32(b){goto u
}
O=b
v:f=O
b:if l10!=0{goto w
}
*_u8(a,uint32(t))=uint8(f)
x:u=1
T=2
p=p-u
e=e+4
q=q+T
r=r+T
s=s+u
t=t+u
goto j
l:ac=int32(*_u16(a,uint32(r)))
D=ac
goto m
n:ae= *_i32(a,uint32(e))
H=(ae-G)*ab+F
if 4294967293<uint32(l4-16){J=H
goto p
}
I=H
goto o
q:b=K
goto r
t:R=4095
if uint32(R)<=uint32(b){goto y
}
S=b
z:f=S
goto b
s:P=1023
if uint32(P)<=uint32(b){goto A
}
Q=b
B:f=Q
goto b
u:O=N
goto v
A:Q=P
goto B
y:S=R
goto z
w: *_u16(a,uint32(q))=uint16(f)
goto x
}
func Fn28199(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int64{d:=m.M
var Q,b,e,w,x,y,z,A,c,i,j,B,C,D,E,F int32
var G,H,I,a,k,J,K,L,R,f,l,n,g,N,o,p int32
var q,r,h,s,t,S,T,O,U int32
var u,v,P int64
Q=m.G0
b=Q-33808
m.G0=b
e=1
w=l2<<(uint(e)%32)
x= -2
if l2<=x{y=x
}else{y=l2
}
z= -2
if l3<=z{A=z
}else{A=l3
}
c= -1
i=b
for{if c==A+1{break
}
F=0
G=c+1
if G!=0{H=c
}else{H=F
}
if l3==c{I=l3-e
}else{I=H
}
a=F
k=i
for{if a==y+2{break
}
if a!=0{J=a-1
}else{J=0
}
if a==l2+e{K=l2-e
}else{K=J
}
L=1
R=int32(*(*uint16)(unsafe.Add(d,uint32(l0+I*l1<<1+K<<(uint(L)%32)))))
*(*uint16)(unsafe.Add(d,uint32(k)))=uint16(R)
a=a+L
k=k+2
continue
break
}
c=G
i=i+(w+4)
continue
break
}
j=0
if j<l3{B=l3
}else{B=j
}
C=0
if C<l2{D=l2
}else{D=C
}
E=l2<<1+4
f=j
l=b
u=0
for{if f!=B{n=l
g=0
v=u
for{if g==D{break
}
N=0
o=N
p=25358080
q=N
r=n
for{if o!=3{h=0
s=p
t=q
for{if h==6{break
}
S= *(*int32)(unsafe.Add(d,uint32(s)))
T=int32(*(*uint16)(unsafe.Add(d,uint32(h+r))))
h=h+2
s=s+4
t=S*T+t
continue
break
}
o=o+1
p=p+12
q=t
r=E+r
continue
}
break
break
}
O=1
U=int32(*(*uint16)(unsafe.Add(d,uint32(w+b+6+f*(l2+2)<<1+g<<(uint(O)%32)))))
P=base.I64_extend_i32_s(U-q>>4)
n=n+2
g=g+O
v=v+P*P
continue
break
}
f=f+1
l=E+l
u=v
continue
}
break
break
}
m.G0=b+33808
return u<<4
}
func Fn29650(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,x,y,b,d,c,z,k,e,l,A,n,o,h,p,B int32
var q,C,D,E,F,G,H,I,J,i,K,f,L,r,s,t int32
var u,v,N,g,O,P int32
var j,Q,R,S int64
_=Q
w=m.G0
x=m.G4
if w-x<65536{goto d
}
y=m.G0
b=y-48
m.G0=b
d= *_i32(a,uint32(l6)+4)
c=d+l0*72
z= *_i32(a,uint32(c)+40)
k= *_i32(a,uint32(c)+24)
e=d+l0*1336
l=e+268
A= *_i32(a,uint32(l))
n=e+252
o= *_i32(a,uint32(n))
h= *_i32(a,uint32(l6))
p=d+224
Fn26779(m,h+243744,p,l0,l3,l2,l5)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
q=int32(*_u8(a,uint32(l5)+uint32(_consts[142])))
C=int32(*_u8(a,uint32(l6)+24))
if C==0{goto e
}
f:E= *_i32(a,uint32(c)+24)
F= *_i32(a,uint32(c)+40)
G= *_i32(a,uint32(n))
H= *_i32(a,uint32(l))
I= *_i32(a,uint32(h))
J= *_i32(a,uint32(I+l4*56)+uint32(_consts[143]))
i=m.T0[J].(func(*base.Module,int32,int32,int32,int32)int32)(m,E,F,G,H)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
f= *_i32(a,uint32(l6)+20)
L=int32(*_u8(a,uint32(l6)+24))
if L!=1{goto b
}
if f== -1{goto b
}
if uint32(i)<=uint32(int32(uint32(f)>>4)+f){goto b
}
r= *_i32(a,uint32(l6)+16)
*_i64(a,uint32(r)+8)=9223372036854775807
*_i32(a,uint32(r))=2147483647
g:m.G0=b+48
return
d:base.Wasm_trap_unreachable()
for{}
a:return
c:s=2
*_i32(a,uint32(c)+24)=k+(l2*z+l3)<<(uint(s)%32)
*_i32(a,uint32(e+252))=o+(l2*A+l3)<<(uint(s)%32)
t=0
*_u8(a,uint32(b)+40)=uint8(t)
j=9223372036854775807
*_i64(a,uint32(b)+32)=j
*_i64(a,uint32(b)+24)=j
*_i64(a,uint32(b)+16)=j
*_i64(a,uint32(b)+8)=2147483647
if l0==t{goto h
}
Q=Fn29649(m,h,q,d,p,b+8,l0,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
i: *_i32(a,uint32(c)+24)=k
*_i32(a,uint32(e+252))=o
g= *_i32(a,uint32(l6)+16)
O= *_i32(a,uint32(g))
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(g))=O+P
R= *_i64(a,uint32(g)+8)
S= *_i64(a,uint32(b)+16)
*_i64(a,uint32(g)+8)=R+S
goto g
e:D=int32(*_u8(a,uint32(l6)+25))
if D!=1{goto c
}
goto f
b:if uint32(f)<=uint32(i){goto c
}
*_i32(a,uint32(l6)+20)=i
goto c
h:u=2
if uint32(u)<=uint32(l5){goto j
}
v=l5
k:Fn29648(m,d,b+8,l6+12,q,v)
a=m.M
goto i
j:v=u
goto k
}
func Fn29661(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var ax,b,ay,az,aA,e,aB,aC,aD,A,B,C,D,E,aE,g int32
var F,G,h,i,r,s,H,j,k,aF,aG,aH,aI,aJ,c,I int32
var J,K,L,N,t,O,P,Q,aK,R,l,S,T,U,n,V int32
var aL,aM,aN,aO,aP,aQ,aR,W,aS,aT,aU,X,aV,Y,aW,aX int32
var Z,aY,u,aa,ab,d,aZ,f,a0,ac,a1,a2,ad,ae,a3,a4 int32
var a5,af,a6,a7,o,a8,ag,ah,ai,aj,ak,al,v,am,an,p int32
var ao,w,ap,aq,q,a9,x,ar,as,ba,at int32
var bb,bc,au,y,av,z,aw,bd int64
ax=m.G0
b=ax-192
m.G0=b
ay= *_i32(a,uint32(l0)+4)
az= *_i32(a,uint32(l0))
aA= *_i32(a,uint32(l0)+4048)
e= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(l0)+uint32(_consts[144]))
aC=int32(*_i8(a,uint32(l2+e+16)))
aD=int32(*_u8(a,uint32(aB+aC*36)+32))
A=int32(*_u8(a,uint32(e)+2))
B=int32(*_u8(a,uint32(e)))
C=int32(*_u8(a,uint32(B)+uint32(_consts[145])))
D=int32(*_u8(a,uint32(B)+uint32(_consts[146])))
if uint32(C)<uint32(D){goto c
}
E=D
d: *_i32(a,uint32(b)+184)=base.B2i32(1<uint32(aD))&(base.B2i32(A==15)|base.B2i32(A==23))&base.B2i32(7<uint32(E))
aE=int32(*_u8(a,uint32(e)+24))
g=2
*_i32(a,uint32(b)+188)=base.B2i32(aE==g)
F=20
G=l2<<(uint(g)%32)
h=l0+24
i=0
r=l4
s=l3
e:if 0<i{goto f
}
H=4
j= *_i32(a,uint32(h-H))
k= *_i32(a,uint32(h))
aF= *_i32(a,uint32(l0+G)+uint32(_consts[147]))
aG= *_i32(a,uint32(l0)+uint32(_consts[148]))
aH= *_i32(a,uint32(l0)+uint32(_consts[149]))
aI= *_i32(a,uint32(aH)+140)
aJ= *_i32(a,uint32(e+F))
*_i32(a,uint32(b)+4)=aJ
c=b+12
I=1
J=int32(*_u8(a,uint32(k+(l1<<(uint(g)%32)+24791040+j<<(uint(I)%32)))))
K=int32(*_u8(a,uint32(J)+uint32(_consts[145])))
L=int32(*_u8(a,uint32(J)+uint32(_consts[146])))
N=0
t=h+l2*F+24
*_i32(a,uint32(c)+160)=N
*_i32(a,uint32(c)+144)=int32(uint32(aI)>>3)&I
*_i32(a,uint32(c)+140)=aG
*_i32(a,uint32(c)+132)=k
*_i32(a,uint32(c)+128)=j
*_i32(a,uint32(c)+104)=ay<<(uint(g)%32)>>(uint(j)%32)
*_i32(a,uint32(c)+100)=az<<(uint(g)%32)>>(uint(k)%32)
*_i32(a,uint32(c)+96)=L
*_i32(a,uint32(c)+92)=K
*_i64(a,uint32(c))=0
O=4096
P=288
Q=10
*_i32(a,uint32(c)+168)=O-int32(uint32(P)>>(uint(j)%32))<<(uint(Q)%32)
*_i32(a,uint32(c)+164)=O-int32(uint32(P)>>(uint(k)%32))<<(uint(Q)%32)
Fn29653(m,b+96,b+H,K,L,N)
a=m.M
*_i32(a,uint32(c)+136)=aF
bb= *_i64(a,uint32(t))
*_i64(a,uint32(c)+108)=bb
bc= *_i64(a,uint32(t)+8)
*_i64(a,uint32(c)+116)=bc
aK= *_i32(a,uint32(t)+16)
*_i32(a,uint32(c)+124)=aK
au=0
*_i64(a,uint32(b)+80)=au
*_i32(a,uint32(b)+64)=0
*_i64(a,uint32(b)+56)=au
R=11
l= *_i32(a,uint32(l0)+uint32(_consts[148]))
if l<R{goto g
}
S=21-l
h: *_i32(a,uint32(b)+72)=S
T=10
if l<=T{goto i
}
U=l
j: *_i32(a,uint32(b)+68)=U-7
*_i32(a,uint32(b)+76)=i
n=b+12
V=b+184
aL= *_i32(a,uint32(n)+96)
if aL<8{goto a
}
aM= *_i32(a,uint32(n)+92)
if aM<8{goto a
}
aN= *_i32(a,uint32(l0)+uint32(_consts[150]))
if aN!=0{goto a
}
aO=int32(*_i8(a,uint32(l2+e+16)))
aP= *_i32(a,uint32(l0)+uint32(_consts[144]))
aQ= *_i32(a,uint32(n)+136)
aR=Fn26782(m,aQ)
a=m.M
if aR!=0{goto a
}
W=b+20
base.MemoryCopy(m,W,int32(24797592),int32(36))
aS= *_i32(a,uint32(V)+4)
if aS==0{goto b
}
aT=int32(*_u8(a,uint32(e)+61))
if aT!=0{goto b
}
Y=e+28
k:base.MemoryCopy(m,W,Y,int32(36))
*_i32(a,uint32(n))=1
a:aW= *_i32(a,uint32(l0)+uint32(_consts[149]))
aX= *_i32(a,uint32(aW)+140)
Z= *_i32(a,uint32(s))
aY= *_i32(a,uint32(G+e+8))
*_i32(a,uint32(b)+8)=aY
if aX&8!=0{goto l
}
u=Z
m:aa= *_i32(a,uint32(r))
ab=b+8
d=b+12
aZ=m.G0
f=aZ-32
m.G0=f
a0=int32(*_i16(a,uint32(ab)+2))
ac=1
a1= *_i32(a,uint32(d)+128)
a2= *_i32(a,uint32(d)+104)
ad=4
ae=int32(int64(a0<<(uint(ac-a1)%32))+int64(a2<<(uint(ad)%32)))
a3=int32(*_i16(a,uint32(ab)))
a4= *_i32(a,uint32(d)+132)
a5= *_i32(a,uint32(d)+100)
af=int32(int64(a3<<(uint(ac-a4)%32))+int64(a5<<(uint(ad)%32)))
a6= *_i32(a,uint32(d)+120)
a7= *_i32(a,uint32(d)+116)
o= *_i32(a,uint32(d)+136)
a8=Fn26782(m,o)
a=m.M
if a8==0{goto n
}
ah= *_i32(a,uint32(o)+4)
y=base.I64_extend_i32_s(ah)*base.I64_extend_i32_s(af)+base.I64_extend_i32_s(ah<<3-131072)
if y<0{goto o
}
av=int64(uint64(y+128)>>8)
p:ai= *_i32(a,uint32(o))
z=base.I64_extend_i32_s(ai)*base.I64_extend_i32_s(ae)+base.I64_extend_i32_s(ai<<3-131072)
if z<0{goto q
}
aw=int64(uint64(z+128)>>8)
r:aj=base.I32_wrap_i64(aw)
ak=base.I32_wrap_i64(av)
s:bd= *_i64(a,uint32(o)+8)
*_i64(a,uint32(f)+8)=bd
al= *_i32(a,uint32(d)+164)
v=ak+32
am=a6<<10+4096
if v<am{goto t
}
an=am
u:if v<al{goto v
}
p=an
w: *_i32(a,uint32(f)+28)=p
*_i32(a,uint32(f)+20)=p&1023
ao= *_i32(a,uint32(d)+168)
w=aj+32
ap=a7<<10+4096
if w<ap{goto x
}
aq=ap
y:if w<ao{goto z
}
q=aq
A: *_i32(a,uint32(f)+24)=q
*_i32(a,uint32(f)+16)=q&1023
a9= *_i32(a,uint32(d)+112)
x= *_i32(a,uint32(d)+124)
ar=10
as=a9+x*(p>>(uint(ar)%32))+q>>(uint(ar)%32)
ba= *_i32(a,uint32(d)+4)
if uint32(ba)<=1{goto B
}
Fn26788(m,as,x,u,aa,d,f+8)
a=m.M
C:m.G0=f+32
at=4
h=h+1336
i=i+1
r=r+at
s=s+at
goto e
c:E=C
goto d
f:m.G0=b+192
return
g:S=R
goto h
i:U=T
goto j
b:aU= *_i32(a,uint32(V))
if aU==0{goto a
}
X=aP+aO*36
aV=int32(*_u8(a,uint32(X)+33))
if aV!=0{goto a
}
Y=X
goto k
l:u=int32(uint32(Z)>>1)
goto m
n:ag=6
aj=ae<<(uint(ag)%32)
ak=af<<(uint(ag)%32)
goto s
o:av=0-int64(uint64(128-y)>>8)
goto p
q:aw=0-int64(uint64(128-z)>>8)
goto r
t:an=v
goto u
v:p=al
goto w
x:aq=w
goto y
z:q=ao
goto A
B:Fn26783(m,as,x,u,aa,d,f+8)
a=m.M
goto C
}
func Fn29789(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var aU,b,f,aV,Y,aW,B,aX,aY,Z,aa,aZ,C,ab,a0,ac int32
var ad,a1,ae,a2,n,af,ag,ah,ai,a3,aj,a4,ak,a5,a6,a7 int32
var a8,al,am,an,ao,ap,o,a9,ba,aq,D,ar,bb,E,i,F int32
var as,bc,G,at,au,av,H,aw,p,q,ax,c,j,g,I,ay int32
var r,s,bd,az,be,aA,J,aB,aC,aD,k,K,aE,t,aF,L int32
var u,N,aG,aH,bf,l,aI,O,v,aJ,w,P,Q,aK,aL,bg int32
var R,S,T,aM,U,bh,bi,bj,aN,x,aO,bk,bl,bm,V,bn int32
var aP,y,bo,d,W,bp,z,aQ,bq,br,aR,aS,X,bs,aT,bt int32
var bu,e,bv,bw,h,bx,by,bz,bA,A int32
aU=m.G0
b=aU-48
m.G0=b
f=int32(*_u8(a,uint32(l2)+130))
aV=int32(*_u16(a,uint32(l2)+155))
Y=int32(*_u8(a,uint32(l2)+79))
aW=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
B=int32(*_u8(a,uint32(l2)))
if base.B2i32(B&253!=13)&base.B2i32(2<uint32(B))&(base.B2i32(aW!=0)&base.B2i32(B&254!=14))==0{d=l4
goto a
}
aX=int32(*_u8(a,uint32(l2)+2))
if aX!=0{d=l4
goto a
}
aY=int32(*_u8(a,uint32(l3)+uint32(_consts[152])))
Z= *_i32(a,uint32(l1)+uint32(_consts[153]))
aa= *_i32(a,uint32(l1)+uint32(_consts[154]))
if aa!=0{goto h
}
C=0
i:ab=aY-6
if Z!=0{goto j
}
ac=C
k:ad=0
a1= *_i32(a,uint32(l1+ab*24+ac<<3+base.B2i32(f!=ad)<<2)+uint32(_consts[155]))
ae=a1+l4
if f==ad{d=ae
goto a
}
a2= *_i32(a,uint32(l1)+352)
n=l1+224
af=b+36
ag=b+32
ah= *_i32(a,uint32(l1)+uint32(_consts[156]))
ai= *_i32(a,uint32(l1)+uint32(_consts[157]))
a3= *_i32(a,uint32(n)+24)
aj=int32(*_u8(a,uint32(l3)+uint32(_consts[158])))
a4= *_i32(a,uint32(n)+20)
*_i32(a,uint32(b+44))=int32(uint32(aj)>>(uint(a4)%32))
ak=int32(*_u8(a,uint32(l3)+uint32(_consts[159])))
*_i32(a,uint32(b+40))=int32(uint32(ak)>>(uint(a3)%32))
if af!=0{goto l
}
m:if ag!=0{goto n
}
o:a7= *_i32(a,uint32(l1+ab*28+f<<2)+uint32(_consts[160]))
a8=int32(*_u8(a,uint32(a2)))
if f==0{goto p
}
al=32-base.I32_clz(f)
am=al<<9
if a8<int32(1)<<(uint(al)%32)-f{goto q
}
an=am
r:ao=an
s:ap=l2+82
o=0
a9= *_i32(a,uint32(l1)+uint32(_consts[161]))
if(o-a9)&504==o{goto t
}
aq= *_i32(a,uint32(l1)+uint32(_consts[153]))
D= *_i32(a,uint32(l1)+uint32(_consts[154]))
if D!=0{goto u
}
ar=aq
v:E=o
i=ar
F=0
w:as=0
if i!=0{goto x
}
G=o
y:if F|G==0{U=as
goto d
}
at=82
au=0
av=as
H=au
aw=F
p=G
q=au
z:ax=1
c=av
j=H
g=aw
I=E+at+H<<(uint(ax)%32)
A:if p!=0{goto B
}
ay=0
C:if ay==0{goto D
}
r=int32(*_u16(a,uint32(i+at+q<<(uint(ax)%32))))
s=int32(*_u16(a,uint32(I)))
if uint32(r)<uint32(s){goto E
}
if 0<c{goto F
}
G:aA=1
*_u16(a,uint32(b+c<<(uint(aA)%32)))=uint16(s)
J=c+aA
H:aB=1
aC=g-aB
aD=j+aB
if s!=r{c=J
j=aD
g=aC
I=I+2
goto A
}
R=J
S=aD
T=aC
e:aM=1
av=R
H=S
aw=T
p=p-aM
q=q+aM
goto z
a:W=int32(*_u8(a,uint32(l2)+2))
if W!=0{e=d
goto b
}
bp=int32(*_u8(a,uint32(l2)+130))
if bp!=0{e=d
goto b
}
z=int32(*_u8(a,uint32(l2)))
aQ=0
if z==255{X=aQ
goto f
}
bq= *_i32(a,uint32(l0)+uint32(_consts[162]))
br=int32(*_u8(a,uint32(bq)+60))
if br==0{X=aQ
goto f
}
aR=1
if aR<<(uint(z)%32)&2033663!=0{goto I
}
aS=0
J:X=aS
f:if X==0{e=d
goto b
}
bs= *_i32(a,uint32(l1+z<<3+Y<<2)+uint32(_consts[163]))
aT=bs+d
if Y==0{e=aT
goto b
}
bt=int32(*_u8(a,uint32(l2)+78))
bu= *_i32(a,uint32(l1+bt<<2)+uint32(_consts[164]))
e=bu+aT
b:if uint32(l3)<3{h=e
goto g
}
if uint32((W-9)&255)<248{h=e
goto g
}
bv=int32(*_i8(a,uint32(l2)+76))
bw= *_i32(a,uint32(l1+W*28+bv<<2)+uint32(_consts[165]))
h=bw+e
g:bx=int32(*_u8(a,uint32(l0)+uint32(_consts[166])))
if bx&253!=0{A=h
goto c
}
by=int32(*_u8(a,uint32(l0)+uint32(_consts[151])))
if by!=1{A=h
goto c
}
bz=int32(*_u8(a,uint32(l0)+uint32(_consts[167])))
if bz==0{A=h
goto c
}
bA= *_i32(a,uint32(l1+int32(uint32(aV)>>7)&1<<2)+uint32(_consts[160]))
A=bA+h
c:m.G0=b+48
return A
h:aZ=int32(*_u8(a,uint32(aa)+130))
C=base.B2i32(aZ!=0)
goto i
j:a0=int32(*_u8(a,uint32(Z)+130))
ac=C+base.B2i32(a0!=0)
goto k
l:a5= *_i32(a,uint32(n)+24)
*_i32(a,uint32(af))=(ah&(ah>>31)>>3+ak)>>(uint(a5)%32)
goto m
n:a6= *_i32(a,uint32(n)+20)
*_i32(a,uint32(ag))=(ai&(ai>>31)>>3+aj)>>(uint(a6)%32)
goto o
p:ao=0
goto s
q:an=am-512
goto r
K:bh= *_i32(a,uint32(l0)+uint32(_consts[162]))
bi= *_i32(a,uint32(bh)+72)
bj=m.G0
aN=48
x=bj-aN
m.G0=x
aO=x+16
bk=int32(*_u8(a,uint32(ap)+48))
bl=Fn29319(m,b,U,ap,bk,x,aO)
a=m.M
bm=Fn29322(m,aO,bl,bi,1)
a=m.M
m.G0=x+aN
V=0
bn=m.G0
aP=32
y=bn-aP
m.G0=y
Fn29698(m,l1,V,l3,y)
a=m.M
bo=Fn29699(m,y,V,1,V)
a=m.M
m.G0=y+aP
d=a7+ae+ao+(bm+U)<<9+bo
goto a
u:bb=int32(*_u8(a,uint32(D+0)+130))
E=D
i=aq
F=bb
goto w
t:ba= *_i32(a,uint32(l1)+uint32(_consts[153]))
ar=ba
goto v
x:bc=int32(*_u8(a,uint32(i+0)+130))
G=bc
goto y
d:goto K
D:k=c
K=j
aE=g
L:t=1
aF=b+k<<(uint(t)%32)
L=E+82+K<<(uint(t)%32)
u=aE-t
N=K+t
M:if u+1<=0{goto N
}
aG=int32(*_u16(a,uint32(L)))
if 0<k{goto O
}
P: *_u16(a,uint32(aF))=uint16(aG)
k=k+1
K=N
aE=u
goto L
B:ay=g
goto C
E:if 0<c{goto Q
}
R:az=1
*_u16(a,uint32(b+c<<(uint(az)%32)))=uint16(r)
R=c+az
S=j
T=g
goto e
Q:bd=int32(*_u16(a,uint32(b+c<<1-2)))
if r==bd{R=c
S=j
T=g
goto e
}
goto R
F:be=int32(*_u16(a,uint32(b+c<<1-2)))
if s==be{J=c
goto H
}
goto G
N:l=k
aI=p
O=q
S:v=1
aJ=b+l<<(uint(v)%32)
w=aI-v
P=i+82+O<<(uint(v)%32)
Q=O+v
T:if w+1<=0{U=l
goto d
}
aK=int32(*_u16(a,uint32(P)))
if 0<l{goto U
}
V: *_u16(a,uint32(aJ))=uint16(aK)
l=l+1
aI=w
O=Q
goto S
O:aH=1
bf=int32(*_u16(a,uint32(aF-2)))
if bf==aG&65535{L=L+2
u=u-aH
N=N+aH
goto M
}
goto P
U:aL=1
bg=int32(*_u16(a,uint32(aJ-2)))
if bg==aK&65535{w=w-aL
P=P+2
Q=Q+aL
goto T
}
goto V
I:aS=int32(base.Ui32(int32(3083263))>>(uint(z)%32))&aR
goto J
}
func Fn29906(m*base.Module,l0 int32){b:=m.M
var a int64
a= -9187201950435737472
*(*int64)(unsafe.Add(b,uint32(l0)+8))=a
*(*int64)(unsafe.Add(b,uint32(l0)))=a
*(*int64)(unsafe.Add(b,uint32(l0)+32))=a
*(*int64)(unsafe.Add(b,uint32(l0)+40))=a
*(*int64)(unsafe.Add(b,uint32(l0)+64))=a
*(*int64)(unsafe.Add(b,uint32(l0)+72))=a
*(*int64)(unsafe.Add(b,uint32(l0)+96))=a
*(*int64)(unsafe.Add(b,uint32(l0)+104))=a
*(*int64)(unsafe.Add(b,uint32(l0)+128))=a
*(*int64)(unsafe.Add(b,uint32(l0)+136))=a
*(*int64)(unsafe.Add(b,uint32(l0)+160))=a
*(*int64)(unsafe.Add(b,uint32(l0)+168))=a
*(*int64)(unsafe.Add(b,uint32(l0)+192))=a
*(*int64)(unsafe.Add(b,uint32(l0)+200))=a
*(*int64)(unsafe.Add(b,uint32(l0)+232))=a
*(*int64)(unsafe.Add(b,uint32(l0)+224))=a
*(*int64)(unsafe.Add(b,uint32(l0)+264))=a
*(*int64)(unsafe.Add(b,uint32(l0)+256))=a
*(*int64)(unsafe.Add(b,uint32(l0)+296))=a
*(*int64)(unsafe.Add(b,uint32(l0)+288))=a
*(*int64)(unsafe.Add(b,uint32(l0)+328))=a
*(*int64)(unsafe.Add(b,uint32(l0)+320))=a
*(*int64)(unsafe.Add(b,uint32(l0)+360))=a
*(*int64)(unsafe.Add(b,uint32(l0)+352))=a
*(*int64)(unsafe.Add(b,uint32(l0)+392))=a
*(*int64)(unsafe.Add(b,uint32(l0)+384))=a
*(*int64)(unsafe.Add(b,uint32(l0)+424))=a
*(*int64)(unsafe.Add(b,uint32(l0)+416))=a
*(*int64)(unsafe.Add(b,uint32(l0)+456))=a
*(*int64)(unsafe.Add(b,uint32(l0)+448))=a
*(*int64)(unsafe.Add(b,uint32(l0)+488))=a
*(*int64)(unsafe.Add(b,uint32(l0)+480))=a
return
}
func Fn30281(m*base.Module,l0 int32,l1 int32){a:=m.M
var g,C,D,E,b,F,c,h,i,j,k,G,H,l,I,J int32
var d,n,o,e,f,p,K,L,N,q,O,P,Q,r,s,R int32
var S,t,T,u,v,w,x,U,V,y,W,z,A,B,X,Y int32
var Z int32
g=0
C=m.G0
D=m.G4
if C-D<65536{goto c
}
E=m.G0
m.G0=E-32
b= *_i32(a,uint32(l0)+364)
if l1==0{goto d
}
*_i32(a,uint32(b)+16)=19145
*_i32(a,uint32(b)+4)=19146
J= *_i32(a,uint32(l0)+244)
if J<=0{goto b
}
d=248
n=g
e:o= *_i32(a,uint32(l0+d))
e= *_i32(a,uint32(o)+24)
f= *_i32(a,uint32(o)+20)
if 4<=uint32(f){goto f
}
g:if 4<=uint32(e){goto h
}
i:r=b+84+f<<2
s= *_i32(a,uint32(r))
if s==0{goto j
}
u=s
k:v=0
base.MemoryFill(m,u,v,int32(1028))
w=b+100+e<<2
x= *_i32(a,uint32(w))
if x==v{goto l
}
z=x
m:A=0
base.MemoryFill(m,z,A,int32(1028))
*_i32(a,uint32(d+b-220))=A
B=n+1
X= *_i32(a,uint32(l0)+244)
if B<X{d=d+4
n=B
goto e
}
b: *_i64(a,uint32(b)+20)=137438953472
*_i32(a,uint32(b)+48)=0
Y= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+44)=Y
Z=m.G0
m.G0=Z+32
return
c:base.Wasm_trap_unreachable()
for{}
d: *_i32(a,uint32(b)+16)=19143
*_i32(a,uint32(b)+4)=19144
F= *_i32(a,uint32(l0)+244)
if F<=0{goto b
}
c=248
h=g
n:i= *_i32(a,uint32(l0+c))
j= *_i32(a,uint32(i)+24)
k= *_i32(a,uint32(i)+20)
Fn30279(m,l0,1,k,b+52+k<<2)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn30279(m,l0,0,j,b+68+j<<2)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c+b-220))=0
l=h+1
I= *_i32(a,uint32(l0)+244)
if l<I{c=c+4
h=l
goto n
}
goto b
a:return
f:p= *_i32(a,uint32(l0))
*_i32(a,uint32(p)+24)=f
*_i32(a,uint32(p)+20)=50
K= *_i32(a,uint32(l0))
L= *_i32(a,uint32(K))
m.T0[L].(func(*base.Module,int32))(m,l0)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto g
h:q= *_i32(a,uint32(l0))
*_i32(a,uint32(q)+24)=e
*_i32(a,uint32(q)+20)=50
O= *_i32(a,uint32(l0))
P= *_i32(a,uint32(O))
m.T0[P].(func(*base.Module,int32))(m,l0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto i
j:R= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(R))
t=m.T0[S].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1028)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(r))=t
u=t
goto k
l:U= *_i32(a,uint32(l0)+4)
V= *_i32(a,uint32(U))
y=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,l0,1,1028)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(w))=y
z=y
goto m
}
func Fn30516(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,J,K,l,n,L,N,O,P,Q,R,S,T,b int32
var d,U,c,V,o,W,X,Y,Z,aa,ab,ac,ad,p,q,r int32
var e,s,t,ae,af,ag,ah,ai,f,g,h,u,i,aj,ak,al int32
var j,k,v,am,w,x,y,an,z,A,B,C,ao,ap,D,aq int32
var E,F,ar int32
G=m.G0
H=m.G4
if G-H<65536{goto d
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+320)
K= *_i32(a,uint32(l0)+428)
e:l= *_i32(a,uint32(l0)+144)
n= *_i32(a,uint32(l0)+152)
if n<=l{goto f
}
g:O= *_i32(a,uint32(l0)+436)
P= *_i32(a,uint32(O))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto e
}
F=0
h:ar=m.G0
m.G0=ar+32
return F
d:base.Wasm_trap_unreachable()
for{}
c:S= *_i32(a,uint32(l0)+36)
if 0<S{goto i
}
j:ap= *_i32(a,uint32(l0)+156)
D=ap+1
*_i32(a,uint32(l0)+156)=D
aq= *_i32(a,uint32(l0)+320)
if uint32(D)<uint32(aq){goto k
}
E=4
l:F=E
goto h
f:if l!=n{goto c
}
L= *_i32(a,uint32(l0)+148)
N= *_i32(a,uint32(l0)+156)
if uint32(N)<uint32(L){goto c
}
goto g
a:return 0
i:T= *_i32(a,uint32(l0)+216)
b=T
d=0
m:U= *_i32(a,uint32(b)+48)
if U==0{goto b
}
c=d<<2
V= *_i32(a,uint32(K+96+c))
o= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(l0)+156)
X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X)+32)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,V,o*W,o,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+156)
if uint32(ab)<uint32(J-1){goto n
}
ad= *_i32(a,uint32(b)+32)
p= *_i32(a,uint32(b)+12)
q=base.I32_rem_u_s(ad,p)
if q!=0{goto o
}
r=p
p:e=r
q:if e<=0{goto b
}
s= *_i32(a,uint32(l0)+420)
t=s+c
ae= *_i32(a,uint32(t)+24)
af= *_i32(a,uint32(t)+64)
if uint32(af)<uint32(ae){goto b
}
ag= *_i32(a,uint32(l0)+448)
ah= *_i32(a,uint32(ag+c)+44)
ai= *_i32(a,uint32(l1+c))
f=ai
g=0
h=s
r:u=c+h
i= *_i32(a,uint32(u)+24)
aj= *_i32(a,uint32(u)+64)
if uint32(aj)<uint32(i){goto s
}
al= *_i32(a,uint32(Z+g<<2))
j=al+i<<7
k=0
v=i
t:m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,b,j,f,k)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w= *_i32(a,uint32(b)+36)
x=v+1
y= *_i32(a,uint32(l0)+420)
an= *_i32(a,uint32(y+c)+64)
if uint32(x)<=uint32(an){j=j+128
k=w+k
v=x
goto t
}
z=y
A=w
u:B=g+1
if B!=e{f=f+A<<2
g=B
h=z
goto r
}
b:C=d+1
ao= *_i32(a,uint32(l0)+36)
if C<ao{b=b+84
d=C
goto m
}
goto j
n:ac= *_i32(a,uint32(b)+12)
e=ac
goto q
o:r=q
goto p
s:ak= *_i32(a,uint32(b)+36)
z=h
A=ak
goto u
k:E=3
goto l
}
func Fn30521(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,H,I,J,K,l,n,L,N,O,P,Q,R,S,T,b int32
var d,U,c,V,o,W,X,Y,Z,aa,ab,ac,ad,p,q,r int32
var e,s,t,ae,af,ag,ah,ai,f,g,h,u,i,aj,ak,al int32
var j,k,v,am,w,x,y,an,z,A,B,C,ao,ap,D,aq int32
var E,F,ar int32
G=m.G0
H=m.G4
if G-H<65536{goto d
}
I=m.G0
m.G0=I-32
J= *_i32(a,uint32(l0)+320)
K= *_i32(a,uint32(l0)+428)
e:l= *_i32(a,uint32(l0)+144)
n= *_i32(a,uint32(l0)+152)
if n<=l{goto f
}
g:O= *_i32(a,uint32(l0)+436)
P= *_i32(a,uint32(O))
Q=m.T0[P].(func(*base.Module,int32)int32)(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto e
}
F=0
h:ar=m.G0
m.G0=ar+32
return F
d:base.Wasm_trap_unreachable()
for{}
c:S= *_i32(a,uint32(l0)+36)
if 0<S{goto i
}
j:ap= *_i32(a,uint32(l0)+156)
D=ap+1
*_i32(a,uint32(l0)+156)=D
aq= *_i32(a,uint32(l0)+320)
if uint32(D)<uint32(aq){goto k
}
E=4
l:F=E
goto h
f:if l!=n{goto c
}
L= *_i32(a,uint32(l0)+148)
N= *_i32(a,uint32(l0)+156)
if uint32(N)<uint32(L){goto c
}
goto g
a:return 0
i:T= *_i32(a,uint32(l0)+216)
b=T
d=0
m:U= *_i32(a,uint32(b)+48)
if U==0{goto b
}
c=d<<2
V= *_i32(a,uint32(K+96+c))
o= *_i32(a,uint32(b)+12)
W= *_i32(a,uint32(l0)+156)
X= *_i32(a,uint32(l0)+4)
Y= *_i32(a,uint32(X)+32)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,V,o*W,o,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(l0)+156)
if uint32(ab)<uint32(J-1){goto n
}
ad= *_i32(a,uint32(b)+32)
p= *_i32(a,uint32(b)+12)
q=base.I32_rem_u_s(ad,p)
if q!=0{goto o
}
r=p
p:e=r
q:if e<=0{goto b
}
s= *_i32(a,uint32(l0)+420)
t=s+c
ae= *_i32(a,uint32(t)+24)
af= *_i32(a,uint32(t)+64)
if uint32(af)<uint32(ae){goto b
}
ag= *_i32(a,uint32(l0)+448)
ah= *_i32(a,uint32(ag+c)+4)
ai= *_i32(a,uint32(l1+c))
f=ai
g=0
h=s
r:u=c+h
i= *_i32(a,uint32(u)+24)
aj= *_i32(a,uint32(u)+64)
if uint32(aj)<uint32(i){goto s
}
al= *_i32(a,uint32(Z+g<<2))
j=al+i<<7
k=0
v=i
t:m.T0[ah].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,b,j,f,k)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
w= *_i32(a,uint32(b)+36)
x=v+1
y= *_i32(a,uint32(l0)+420)
an= *_i32(a,uint32(y+c)+64)
if uint32(x)<=uint32(an){j=j+128
k=w+k
v=x
goto t
}
z=y
A=w
u:B=g+1
if B!=e{f=f+A<<2
g=B
h=z
goto r
}
b:C=d+1
ao= *_i32(a,uint32(l0)+36)
if C<ao{b=b+84
d=C
goto m
}
goto j
n:ac= *_i32(a,uint32(b)+12)
e=ac
goto q
o:r=q
goto p
s:ak= *_i32(a,uint32(b)+36)
z=h
A=ak
goto u
k:E=3
goto l
}
func Fn30973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var r,b,d,h,i,s,c,k,t,u,v,w,x,y,z,l int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,n,P int32
var Q,R,S,T,U,V,W,X,f,Y,Z,o,p,q,aa,ab int32
var ac,ad,ae,af,j,ag,ah,e,ai,aj,ak,al,g int32
var am,an,ao int64
r=m.G0
b=r-1312
m.G0=b
d= *_i32(a,uint32(l0)+4)
h= *_i32(a,uint32(d)+492)
i= *_i32(a,uint32(h)+12)
s= *_i32(a,uint32(d)+128)
c= *_i32(a,uint32(s)+52)
am= *_i64(a,uint32(d)+448)
*_i64(a,uint32(l0)+1388)=am
an= *_i64(a,uint32(d)+440)
*_i64(a,uint32(l0)+1380)=an
ao= *_i64(a,uint32(d)+456)
*_i64(a,uint32(l0)+1396)=ao
if c==0{goto e
}
*_i32(a,uint32(l2))=0
x= *_i32(a,uint32(c)+4)
y= *_i32(a,uint32(c))
z= *_i32(a,uint32(y))
l=m.T0[z].(func(*base.Module,int32,int32,int32)int32)(m,x,l1,l2)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if l!=0{e=l
goto b
}
f:B=int32(*_u8(a,uint32(l0)+70))
if B!=0{goto g
}
H= *_i32(a,uint32(h)+24)
m.T0[H].(func(*base.Module,int32,int32,int32))(m,b+656,l0,1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(h)+28)
m.T0[J].(func(*base.Module,int32,int32,int32))(m,d,d+168,b+8)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*_i32(a,uint32(b)+1192)=b+8
L= *_i32(a,uint32(l2))
N= *_i32(a,uint32(l2)+4)
O= *_i32(a,uint32(i)+12)
n=m.T0[O].(func(*base.Module,int32,int32,int32)int32)(m,b+656,L,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if n&255!=164{f=n
goto d
}
Q= *_i32(a,uint32(l0)+8)
R=0
*_u8(a,uint32(Q)+160)=uint8(R)
S=1
*_u8(a,uint32(l3))=uint8(S)
T= *_i32(a,uint32(l2))
U= *_i32(a,uint32(l2)+4)
V= *_i32(a,uint32(i)+12)
W=m.T0[V].(func(*base.Module,int32,int32,int32)int32)(m,b+656,T,U)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
f=W
d:if c==0{e=f
goto b
}
if f!=0{e=f
goto b
}
Y= *_i32(a,uint32(c))
Z= *_i32(a,uint32(Y)+8)
if Z==0{goto h
}
o= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+12)=0
*_i32(a,uint32(b)+8)=(o+o>>31+32768)& -65536>>16
p= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(b)+16)=(p+p>>31+32768)& -65536>>16
q= *_i32(a,uint32(l0)+44)
*_i32(a,uint32(b)+20)=(q+q>>31+32768)& -65536>>16
aa= *_i32(a,uint32(c)+4)
ab= *_i32(a,uint32(c))
ac= *_i32(a,uint32(ab)+8)
ad=m.T0[ac].(func(*base.Module,int32,int32,int32,int32)int32)(m,aa,l1,0,b+8)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+8)
j=16
*_i32(a,uint32(l0)+32)=af<<(uint(j)%32)
ag= *_i32(a,uint32(b)+16)
*_i32(a,uint32(l0)+40)=ag<<(uint(j)%32)
ah= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+44)=ah<<(uint(j)%32)
e=ad
b:if c==0{g=e
goto c
}
if e==0{g=e
goto c
}
ai= *_i32(a,uint32(c)+4)
aj= *_i32(a,uint32(c))
ak= *_i32(a,uint32(aj)+4)
m.T0[ak].(func(*base.Module,int32,int32))(m,ai,l2)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
g=e
c:m.G0=b+1312
return g
e:k=l1<<2
t= *_i32(a,uint32(d)+428)
u= *_i32(a,uint32(k+t))
*_i32(a,uint32(l2))=u
v= *_i32(a,uint32(d)+432)
w= *_i32(a,uint32(v+k))
*_i32(a,uint32(l2)+4)=w
goto f
a:return 0
g:C= *_i32(a,uint32(l2))
D= *_i32(a,uint32(l2)+4)
E= *_i32(a,uint32(i)+8)
F=m.T0[E].(func(*base.Module,int32,int32,int32)int32)(m,l0,C,D)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
f=F
goto d
h:g=0
goto c
}
func Fn31317(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,U,V,W,b,l,h,n,c,X,i,o,Y,p,q,f int32
var r,s,Z,t,u,j,v,g,w,x,y,z,A,B,C,aa int32
var ab,ac,D,E,k,ad,ae,af,F,G,H,I,ag,ah,ai,J int32
var K,aj,ak,al,am,an,ao,L,N,O,P,Q,ap,R,S,T int32
var e,aq int32
d=0
U=m.G0
V=m.G4
if U-V<65536{goto c
}
W=m.G0
m.G0=W-32
b= *_i32(a,uint32(l0)+928)
if b==0{e=d
goto a
}
if l2==0{e=d
goto a
}
l= *_i32(a,uint32(b)+80)
if l==0{e=d
goto a
}
h= *_i32(a,uint32(l2)+4)
n= *_i32(a,uint32(l2))
if uint32(n)<=uint32(h){e=d
goto a
}
c= *_i32(a,uint32(l2)+8)
X= *_i32(a,uint32(b)+36)
if uint32(c)<uint32(X){e=d
goto a
}
i=int32(*_u8(a,uint32(l2)+12))
if i!=0{goto d
}
o=6
e:Y= *_i32(a,uint32(b)+84)
if i!=0{goto f
}
p= -6
g:if uint32(l+Y+p)<uint32(c+(n+(h^-1))*o){e=d
goto a
}
q=int32(*_u16(a,uint32(c)))
f=8
r=base.I32_extend16_s(q<<(uint(f)%32)|int32(uint32(q)>>(uint(f)%32)))<<2
*_i32(a,uint32(l1))=r
s=int32(*_u16(a,uint32(c)+2))
Z=s<<(uint(f)%32)|int32(uint32(s)>>(uint(f)%32))
*_u16(a,uint32(l1)+4)=uint16(Z)
t=int32(*_u16(a,uint32(c)+4))
u=t<<(uint(f)%32)|int32(uint32(t)>>(uint(f)%32))
*_u16(a,uint32(l1)+6)=uint16(u)
if i!=0{goto h
}
R=h
S=c+6
i: *_i32(a,uint32(l2)+8)=S
T=1
*_i32(a,uint32(l2)+4)=R+T
e=T
a:aq=m.G0
m.G0=aq+32
return e
c:base.Wasm_trap_unreachable()
for{}
d:o=10
goto e
f:p= -10
goto g
h:j= *_i32(a,uint32(c)+6)
v=8
g=int32(uint32((j^base.I32_rotr(j,int32(16)))&-16711936)>>(uint(v)%32))^base.I32_rotr(j,v)
if g== -1{goto j
}
x=b+40
y= *_i32(a,uint32(l0)+588)
z= *_i32(a,uint32(b)+76)
if z!=0{goto k
}
D=d
E=g
l:k=g+1
ad= *_i32(a,uint32(y)+56)
ae=m.T0[ad].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,D,E)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
F= *_i32(a,uint32(b)+76)
if F!=0{goto m
}
J=k
K=0
n:aj= *_i32(a,uint32(y)+56)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,x,K,J)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
am= *_i32(a,uint32(l2)+4)
an=int32(*_u16(a,uint32(l1)+6))
ao= *_i32(a,uint32(l1))
L=ao
N=ak
O=ae<<2
P=an
Q=am
o:ap=N+P
*_u16(a,uint32(l1)+6)=uint16(ap)
*_i32(a,uint32(l1))=L+O
R=Q
S=c+10
goto i
j:w=0
L=r
N=w
O=w
P=u
Q=h
goto o
k:A= *_i32(a,uint32(b)+68)
if uint32(g)<uint32(A){goto p
}
B=A-1
q:C=B<<2
aa= *_i32(a,uint32(z+C))
ab= *_i32(a,uint32(b)+72)
ac= *_i32(a,uint32(ab+C))
D=ac
E=aa
goto l
p:B=g
goto q
b:return 0
m:G= *_i32(a,uint32(b)+68)
if uint32(k)<uint32(G){goto r
}
H=G-1
s:I=H<<2
ag= *_i32(a,uint32(F+I))
ah= *_i32(a,uint32(b)+72)
ai= *_i32(a,uint32(ah+I))
J=ag
K=ai
goto n
r:H=k
goto s
}
func Fn31454(m*base.Module,l0 int32)int32{a:=m.M
var g,b,h,d,l,n,o,G,H,r,I,J,s,t,K,u int32
var v,w,p,i,L,e,c,N,q,j,x,y,z,f,A,k int32
var B,C,O,D,E,F,P,Q int32
g= *_i32(a,uint32(l0)+32)
b= *_i32(a,uint32(l0)+68)
h=b+28
d=(g-h)>>2
if d<0{goto b
}
if h!=g{goto c
}
d:return 0
b: *_i32(a,uint32(l0)+36)=99
return 1
e: *_i32(a,uint32(l0)+36)=98
return 1
c: *_i32(a,uint32(b)+12)=d
l= *_i32(a,uint32(l0)+4)
n= *_i32(a,uint32(l0)+48)
o=int32(*_u16(a,uint32(b)+20))
if o&8!=0{goto f
}
I= *_i32(a,uint32(l0)+8)
if I<=(n+l-1)&(0-l)-n{goto g
}
h:s=1
t=d-s
*_i32(a,uint32(b)+8)=t
K= *_i32(a,uint32(b)+16)
u=K+s
v=u-d
*_i32(a,uint32(b)+16)=v
w=h+t<<2
p=u
i=v
i:L= *_i32(a,uint32(w))
*_i32(a,uint32(b)+24)=L
e= *_i32(a,uint32(l0)+28)
c= *_i32(a,uint32(l0)+64)
if c!=0{goto j
}
k: *_i32(a,uint32(e+c<<2))=p
l:if c==0{goto m
}
q=c<<2+e-4
j=c
n:x= *_i32(a,uint32(q))
if x<=i{goto o
}
y=j-1
if y!=0{q=q-4
j=y
goto n
}
f= -1
a:A=e-4
*_i32(a,uint32(l0)+28)=A
if uint32(A)<=uint32(g){goto e
}
k=e+f<<2
B=f+1
C=i
p:O= *_i32(a,uint32(k))
*_i32(a,uint32(k))=C
D=B-1
if 0<=D{k=k-4
B=D
C=O
goto p
}
*_i32(a,uint32(l0)+64)=c+1
q:E= *_i32(a,uint32(l0)+76)
if E==0{goto r
}
F=E
s: *_i32(a,uint32(b))=g
*_i32(a,uint32(b)+4)=F
P=int32(*_u16(a,uint32(l0)+60))
Q=P+1
*_u16(a,uint32(l0)+60)=uint16(Q)
goto d
f:G= *_i32(a,uint32(l0)+8)
if G<=(l-1)&n{goto t
}
u: *_i32(a,uint32(b)+8)=0
r= *_i32(a,uint32(b)+16)
w=h
p=r+d
i=r
goto i
t:H=o|16
*_u16(a,uint32(b)+20)=uint16(H)
goto u
g:J=o|32
*_u16(a,uint32(b)+20)=uint16(J)
goto h
j:N= *_i32(a,uint32(e+c<<2))
if p<=N{goto l
}
goto k
m:f= -1
goto a
o:z=j-1
if j<=0{f=z
goto a
}
if i<=x{goto q
}
f=z
goto a
r: *_i32(a,uint32(l0)+76)=b
F=b
goto s
}
func Fn31638(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var af,h,ag,u,ah,v,w,x,b,ai,aj,y,ak,al,c,f int32
var z,A,g,B,C,D,E,F,d,e,l,G,H,I,J,K int32
var L,N,O,P,n,o,Q,R,S,am,T,p,U,V,W,X int32
var Y,i,an,q,r,ao,Z,aa,s int32
var j,ab,ap,aq,ar,as,at,au,av,aw,t,ac,ad,ax,ay,ae int64
var k int64
af=m.G0
h=af-2048
m.G0=h
if l3<0{goto f
}
ag= *_i32(a,uint32(l2)+4)
if ag<l3{goto g
}
h:v= *_i32(a,uint32(l1))
w= *_i32(a,uint32(l0))
x=v+w
if l3<x{goto i
}
b=x
j:if b<=0{goto k
}
y=v-1
ak= *_i32(a,uint32(l1)+12)
al= *_i32(a,uint32(l0)+12)
c=0
j=0
l:if c<y{goto m
}
f=y
n:z=c-f
A=w-z
if f<A{goto o
}
g=A
p:if g<=0{k=j
goto a
}
B=g&3
C=2
D=al+z<<(uint(C)%32)
E=ak+f<<(uint(C)%32)
if 4<=uint32(g){goto q
}
N=D
O=E
ac=j
r:P=B
n=N
o=O
ad=ac
s:ax=int64(*_u32(a,uint32(o)))
ay=int64(*_u32(a,uint32(n)))
ae=ax*ay+ad
Q=4
R=P-1
if R!=0{P=R
n=n+Q
o=o-Q
ad=ae
goto s
}
k=ae
a: *_i32(a,uint32(h+c<<2))=base.I32_wrap_i64(k)&268435455
S=c+1
if S!=b{c=S
j=int64(uint64(k)>>28)
goto l
}
am= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=b
T= *_i32(a,uint32(l2)+12)
p=b<<2
if p!=0{goto t
}
u:U=am
V=b
W=p+T
v:X=U-V
if X<=0{goto b
}
Y=X<<2
if Y==0{goto b
}
base.MemoryFill(m,W,int32(0),Y)
b:i= *_i32(a,uint32(l2))
if 0<i{goto w
}
if i!=0{goto c
}
d: *_i32(a,uint32(l2)+8)=0
c:s=0
e:m.G0=h+2048
return s
f:s= -3
goto e
g:u=Fn31607(m,l2,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto x
}
if u!=0{s=u
goto e
}
goto h
x:return 0
i:b=l3
goto j
k:ai= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=b
aj= *_i32(a,uint32(l2)+12)
U=ai
V=0
W=aj
goto v
m:f=c
goto n
o:g=f+1
goto p
q:F=g&2147483644
d=D
e=E
ab=j
y:ap=int64(*_u32(a,uint32(e)))
aq=int64(*_u32(a,uint32(d)))
l=4
ar=int64(*_u32(a,uint32(e-l)))
as=int64(*_u32(a,uint32(d+l)))
G=8
at=int64(*_u32(a,uint32(e-G)))
au=int64(*_u32(a,uint32(d+G)))
H=12
av=int64(*_u32(a,uint32(e-H)))
aw=int64(*_u32(a,uint32(d+H)))
t=ap*aq+ab+ar*as+at*au+av*aw
I=16
J=e-I
K=d+I
L=F-l
if L!=0{F=L
d=K
e=J
ab=t
goto y
}
if B==0{k=t
goto a
}
N=K
O=J
ac=t
goto r
t:base.MemoryCopy(m,T,h,p)
goto u
w:an= *_i32(a,uint32(l2)+12)
q=an+i<<2-4
r=i+1
z:ao= *_i32(a,uint32(q))
if ao!=0{goto c
}
*_i32(a,uint32(l2))=r-2
Z=1
aa=r-Z
if Z<aa{q=q-4
r=aa
goto z
}
goto d
goto d
}
func Fn31753(m*base.Module,l0 int32,l1 int32,l2 float64,l3 float64,l4 int32)float64{a:=m.M
var h,i,j,k,l,n,o,b,f,p,g,q,r,s,t,u float64
var v,c,w,x,d,y,e,z float64
var A,B,C,D,E,F,G,H,I int32
if l4!=0{goto b
}
h=float64(-6.283185307179586)
c:i=base.F64_mul(l3,float64(8.64e+07))
d:A= *_i32(a,uint32(l1))
B= *_i32(a,uint32(A))
j=m.T0[B].(func(*base.Module,int32,int32)float64)(m,l1,l0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
k=base.F64_sub(l2,j)
l=float64(6.283185307179586)
n= *_f64(a,uint32(l0))
o=base.F64_div(base.F64_mul(i,base.F64_add(h,base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(k,l)),float64(-6.283185307179586)),k))),l)
*_f64(a,uint32(l0))=base.F64_add(n,base.F64_ceil(o))
D=0
*_u8(a,uint32(l0)+56)=uint8(D)
b=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(l0)+32)=b
*_f64(a,uint32(l0)+24)=b
*_f64(a,uint32(l0)+16)=b
*_f64(a,uint32(l0)+8)=b
f=o
p=j
e:E= *_i32(a,uint32(l1))
F= *_i32(a,uint32(E))
g=m.T0[F].(func(*base.Module,int32,int32)float64)(m,l1,l0)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
q=float64(3.141592653589793)
r=base.F64_add(base.F64_sub(g,p),q)
s=float64(6.283185307179586)
t=float64(-6.283185307179586)
u=float64(-3.141592653589793)
v=base.F64_add(base.F64_sub(l2,g),q)
c=base.F64_mul(base.F64_abs(base.F64_div(f,base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(r,s)),t),r),u))),base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(v,s)),t),v),u))
if base.F64_gt(base.F64_abs(c),base.F64_abs(f))!=0{goto f
}
y= *_f64(a,uint32(l0))
*_f64(a,uint32(l0))=base.F64_add(y,base.F64_ceil(c))
I=0
*_u8(a,uint32(l0)+56)=uint8(I)
e=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(l0)+32)=e
*_f64(a,uint32(l0)+24)=e
*_f64(a,uint32(l0)+16)=e
*_f64(a,uint32(l0)+8)=e
if base.F64_gt(base.F64_abs(c),float64(60000))!=0{f=c
p=g
goto e
}
z= *_f64(a,uint32(l0))
return z
b:h=float64(0)
goto c
a:return float64(0)
f:w=base.F64_ceil(base.F64_mul(i,float64(0.125)))
if l4!=0{goto g
}
x=base.F64_neg(w)
h: *_f64(a,uint32(l0))=base.F64_add(n,x)
H=0
*_u8(a,uint32(l0)+56)=uint8(H)
d=math.Float64frombits(uint64(0x7ff8000000000000))
*_f64(a,uint32(l0)+32)=d
*_f64(a,uint32(l0)+24)=d
*_f64(a,uint32(l0)+16)=d
*_f64(a,uint32(l0)+8)=d
goto d
g:x=w
goto h
}
func Fn31915(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,r,s,c,t,u,v,w,x,y,z,A,B,C,D int32
var E,F,G,H,f,I,J,d,g,h,e,K,i,j,k,L int32
var N,O,P,Q,R,S,T,U,V,W,X,l,n,o,Y,Z int32
var aa,ab,ac,ad,ae,af,b,ag int32
var ah float64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
m.G0=r-32
s= *_i32(a,uint32(l2))
if s<=0{goto e
}
f:b= -1
a:ag=m.G0
m.G0=ag+32
return b
d:base.Wasm_trap_unreachable()
for{}
e:c= *_i32(a,uint32(l0)+112)
if c==0{goto g
}
switch l1{case 0:goto h
case 1:goto i
case 2:goto j
case 3:goto k
case 4,5:goto l
case 6:goto m
case 7,8:goto n
case 9:goto o
case 10:goto p
case 11:goto q
case 12,20:goto r
case 13:goto s
case 14:goto t
case 15:goto u
case 16:goto v
case 17:goto w
case 18:goto x
case 19:goto y
case 21:goto z
case 22:goto A
case 23:goto B
default:}
switch l1-4096{case 0:goto C
case 1:goto D
case 2:goto E
case 3:goto F
case 4:goto G
default:}
r: *_i32(a,uint32(l2))=16
goto f
g: *_i32(a,uint32(l2))=7
b= -1
goto a
C:af=int32(*_u8(a,uint32(c)+56))
b=af
goto a
G:ae=int32(*_u8(a,uint32(c)+740))
b=ae
goto a
F:ad=int32(*_u8(a,uint32(c)+444))
b=ad
goto a
A:ac= *_i32(a,uint32(c)+96)
b=ac
goto a
B:aa=int32(*_u8(a,uint32(c)+44))
if aa!=0{goto H
}
ab= *_i32(a,uint32(c)+48)
b=ab
goto a
E:Z=int32(*_u8(a,uint32(c)+52))
b=Z
goto a
D:Y=int32(*_u8(a,uint32(c)+456))
b=Y
goto a
u:l= *_i32(a,uint32(c)+736)
n=0
if n<l{goto I
}
o=n
J:b=o
goto a
t:U= *_i32(a,uint32(l0))
V= *_i32(a,uint32(U)+224)
W=m.T0[V].(func(*base.Module,int32)int32)(m,l0)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
b=W
goto a
s:Q= *_i32(a,uint32(l0))
R= *_i32(a,uint32(Q)+208)
S=m.T0[R].(func(*base.Module,int32)int32)(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
b=S
goto a
q:L= *_i32(a,uint32(l0))
N= *_i32(a,uint32(L)+136)
O=m.T0[N].(func(*base.Module,int32)int32)(m,l0)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
b=O
goto a
p:i= *_i32(a,uint32(c)+64)
j=0
if j<i{goto K
}
k=j
L:b=k
goto a
z:K= *_i32(a,uint32(c)+112)
b=K
goto a
o:f= *_i32(a,uint32(l0)+112)
if f==0{goto M
}
d=f+8
N:g= *_i32(a,uint32(d)+100)
if g!=1{e=g
goto c
}
h= *_i32(a,uint32(d)+64)
if h==0{e=1
goto c
}
ah=Fn37887(m,float64(10),base.F64_convert_i32_s(h))
a=m.M
e=base.I32_trunc_sat_f64_s(ah)
c:b=e
goto a
w:H= *_i32(a,uint32(c)+3488)
b=H
goto a
x:G= *_i32(a,uint32(c)+3468)
b=G
goto a
v:E= *_i32(a,uint32(c)+104)
if E!= -1{goto O
}
F= *_i32(a,uint32(c)+84)
b=base.B2i32(F!= -1)
goto a
n:D= *_i32(a,uint32(l0)+92)
b=D
goto a
m:C= *_i32(a,uint32(l0)+88)
b=C
goto a
l:B= *_i32(a,uint32(l0)+84)
b=B
goto a
k:A= *_i32(a,uint32(l0)+80)
b=A
goto a
j:z=int32(*_u8(a,uint32(c)+53))
b=z
goto a
i:y=int32(*_i8(a,uint32(l0)+76))
b=y
goto a
h:x=int32(*_i8(a,uint32(l0)+96))
b=x
goto a
y:t= *_i32(a,uint32(l0))
u= *_i32(a,uint32(t)+100)
v=m.T0[u].(func(*base.Module,int32)int32)(m,l0)
a=m.M
w=m.ExcPending
if w==0{b=v
goto a
}
b:return 0
O:b=1
goto a
M:I=Fn32441(m)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
d=I
goto N
K:k=i
goto L
I:o=l
goto J
H:b=0
goto a
}
func Fn32573(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,H,b,I,J,K,L,N,O,s,t,P,Q,R,S,e int32
var u,T,U,f,V,v,W,X,o,Y,Z,aa,ab,ac,w,g int32
var x,ad,ae,h,af,y,ag,ah,p,ai,aj,ak,al,am,z,i int32
var A,an,ao,j,ap,B,aq,ar,q,as,at,au,av,aw,C,k int32
var D,ax,ay,l,az,E,aA,aB,r,aC,n,aD,aE,aF,aG,F int32
var G,c int32
d=0
H=m.G0
b=H-32
m.G0=b
*_i32(a,uint32(b+20))=d
*_i32(a,uint32(b+8))=0
I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+28)
m.T0[J].(func(*base.Module,int32,int32))(m,l0,b+20)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l1))
N= *_i32(a,uint32(L)+28)
m.T0[N].(func(*base.Module,int32,int32))(m,l1,b+8)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
s= *_i32(a,uint32(b)+20)
t= *_i32(a,uint32(b)+8)
if s|t==0{goto d
}
if s==0{c=d
goto b
}
if t==0{c=d
goto b
}
e=0
e:u= *_i32(a,uint32(b)+20)
T= *_i32(a,uint32(u))
U= *_i32(a,uint32(T)+8)
f=m.T0[U].(func(*base.Module,int32,int32,int32)int32)(m,u,0,e)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
v= *_i32(a,uint32(b)+8)
W= *_i32(a,uint32(v))
X= *_i32(a,uint32(W)+8)
o=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,v,0,e)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if f!=o{goto f
}
g:w=e+1
if w!=8{e=w
goto e
}
g=0
h:x= *_i32(a,uint32(b)+20)
ad= *_i32(a,uint32(x))
ae= *_i32(a,uint32(ad)+8)
h=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,x,1,g)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
y= *_i32(a,uint32(b)+8)
ag= *_i32(a,uint32(y))
ah= *_i32(a,uint32(ag)+8)
p=m.T0[ah].(func(*base.Module,int32,int32,int32)int32)(m,y,1,g)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if h!=p{goto i
}
j:z=g+1
if z!=8{g=z
goto h
}
i=0
k:A= *_i32(a,uint32(b)+20)
an= *_i32(a,uint32(A))
ao= *_i32(a,uint32(an)+8)
j=m.T0[ao].(func(*base.Module,int32,int32,int32)int32)(m,A,2,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
B= *_i32(a,uint32(b)+8)
aq= *_i32(a,uint32(B))
ar= *_i32(a,uint32(aq)+8)
q=m.T0[ar].(func(*base.Module,int32,int32,int32)int32)(m,B,2,i)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if j!=q{goto l
}
m:C=i+1
if C!=8{i=C
goto k
}
k=0
n:D= *_i32(a,uint32(b)+20)
ax= *_i32(a,uint32(D))
ay= *_i32(a,uint32(ax)+8)
l=m.T0[ay].(func(*base.Module,int32,int32,int32)int32)(m,D,3,k)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
E= *_i32(a,uint32(b)+8)
aA= *_i32(a,uint32(E))
aB= *_i32(a,uint32(aA)+8)
r=m.T0[aB].(func(*base.Module,int32,int32,int32)int32)(m,E,3,k)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if l!=r{goto o
}
c:F=1
G=k+F
if G!=8{k=G
goto n
}
c=F
b:m.G0=b+32
return c
a:return 0
d:P= *_i32(a,uint32(l0))
Q= *_i32(a,uint32(P)+32)
R=m.T0[Q].(func(*base.Module,int32,int32)int32)(m,l0,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
c=R
goto b
f:if f==0{c=d
goto b
}
if o==0{c=d
goto b
}
Z= *_i32(a,uint32(f))
aa= *_i32(a,uint32(Z)+32)
ab=m.T0[aa].(func(*base.Module,int32,int32)int32)(m,f,o)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if ab==0{c=d
goto b
}
goto g
i:if h==0{c=d
goto b
}
if p==0{c=d
goto b
}
aj= *_i32(a,uint32(h))
ak= *_i32(a,uint32(aj)+32)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,h,p)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{c=d
goto b
}
goto j
l:if j==0{c=d
goto b
}
if q==0{c=d
goto b
}
at= *_i32(a,uint32(j))
au= *_i32(a,uint32(at)+32)
av=m.T0[au].(func(*base.Module,int32,int32)int32)(m,j,q)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av==0{c=d
goto b
}
goto m
o:n=0
if l==n{c=n
goto b
}
if r==0{c=n
goto b
}
aD= *_i32(a,uint32(l))
aE= *_i32(a,uint32(aD)+32)
aF=m.T0[aE].(func(*base.Module,int32,int32)int32)(m,l,r)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{c=n
goto b
}
goto c
goto c
}
func Fn33286(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var V,W,X,b,j,Y,Z,aa,ab,ac,x,y,z,A,k,ad int32
var B,l,C,d,ae,af,D,f,g,ag,c,n,ah,E,ai,aj int32
var F,ak,o,G,al,am,an,ao,ap,p,aq,h,H,I,ar,as int32
var at,q,r,s,t,au,J,K,L,N,O,u,v,av,P,Q int32
var e,R,aw,ax,ay,az,S,w,aA,i,T,U,aB,aC,aD,aE int32
var aF int32
_,_=as,aC
V=m.G0
W=m.G4
if V-W<65536{goto g
}
X=m.G0
b=X-80
m.G0=b
if l2<0{goto c
}
j= *_i32(a,uint32(l1)+192)
if j==0{goto c
}
Y= *_i32(a,uint32(j))
Z= *_i32(a,uint32(Y)+12)
aa=m.T0[Z].(func(*base.Module,int32)int32)(m,j)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa<=l2{goto c
}
ac=int32(*_u8(a,uint32(l3)+4))
switch ac{case 0:l=9844351
goto d
case 1:goto h
case 2:goto i
default:}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
e:m.G0=b+80
return
c:aE=2
*_u16(a,uint32(l0)+4)=uint16(aE)
*_i32(a,uint32(l0))=26254004
Fn35503(m,l0)
a=m.M
aF=m.ExcPending
if aF==0{goto e
}
a:return
f:d=Fn35512(m,b+16,C,-1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(d)+8)
D=int32(*_i16(a,uint32(d)+4))
if D<0{goto j
}
f=D>>5
k:g=Fn35525(m,d,f+1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if 0<=f{goto l
}
m:R= *_i32(a,uint32(l1)+192)
aw= *_i32(a,uint32(R))
ax= *_i32(a,uint32(aw)+16)
ay=m.T0[ax].(func(*base.Module,int32,int32)int32)(m,R,l2)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(b)+8)=ay
S=8
*_u16(a,uint32(l0)+4)=uint16(S)
*_i32(a,uint32(l0))=26254004
w= *_i32(a,uint32(b+S))
if w==0{goto n
}
i=Fn35766(m,w)
a=m.M
T=int32(*_u16(a,uint32(l0)+4))
if i<=1023{goto o
}
*_i32(a,uint32(l0)+8)=i
U=T| -32
p: *_i32(a,uint32(l0)+16)=w
*_u16(a,uint32(l0)+4)=uint16(U)
*_i32(a,uint32(l0)+12)=i+1
q:aB= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b))=aB
aC=Fn35521(m,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto e
d:C=l
goto f
h:l=l3+19
goto d
i:x= *_i32(a,uint32(l3)+28)
y= *_i32(a,uint32(x)+8)
if y!=0{l=y
goto d
}
z=9844351
A= *_i32(a,uint32(x)+4)
if A!=0{goto r
}
k=z
s:ad=int32(*_u8(a,uint32(k)))
if ad==64{goto t
}
B=k
u:C=B
goto f
r:k=A
goto s
t:B=z
goto u
j:f=af
goto k
l:c=f
v:n=c<<1
ah=0
*_u16(a,uint32(g+n))=uint16(ah)
E= *_i32(a,uint32(l1)+192)
ai= *_i32(a,uint32(E))
aj= *_i32(a,uint32(ai)+32)
F=m.T0[aj].(func(*base.Module,int32,int32)int32)(m,E,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if F<0{goto w
}
G= *_i32(a,uint32(l1)+192)
al= *_i32(a,uint32(G))
am= *_i32(a,uint32(al)+28)
an=m.T0[am].(func(*base.Module,int32,int32,int32)int32)(m,G,F,l2)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(b)+12)=an
ap=8
*_u16(a,uint32(l0)+4)=uint16(ap)
*_i32(a,uint32(l0))=26254004
p= *_i32(a,uint32(b+12))
if p==0{goto x
}
h=Fn35766(m,p)
a=m.M
H=int32(*_u16(a,uint32(l0)+4))
if h<=1023{goto y
}
*_i32(a,uint32(l0)+8)=h
I=H| -32
z: *_i32(a,uint32(l0)+16)=p
*_u16(a,uint32(l0)+4)=uint16(I)
*_i32(a,uint32(l0)+12)=h+1
A:ar= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+4)=ar
as=Fn35521(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto e
b:if 0<=e{c=e
goto v
}
goto m
B:q=n+(g-4)
r=c
s=n+(g-2)
t=c+1
C:au=int32(*_u16(a,uint32(s)))
if au==95{goto D
}
J=2
K=1
L=t-K
if 3<=L{q=q-J
r=r-K
s=s-J
t=L
goto C
}
e=o
goto b
w:if c!=0{goto E
}
o= -1
F:if 2<=uint32(c){goto B
}
e=o
goto b
E:o=0
goto F
x:aq=2
*_u16(a,uint32(l0)+4)=uint16(aq)
goto A
y:I=H&31|h<<5
goto z
D:N=t-2
if 0<N{goto G
}
O=N
H:u=q
v=r
I:av=int32(*_u16(a,uint32(u)))
if av!=95{goto J
}
P=1
Q=v-P
if P<Q{u=u-2
v=Q
goto I
}
e=O-1
goto b
G:O=1
goto H
J:e=v-1
goto b
n:aA=2
*_u16(a,uint32(l0)+4)=uint16(aA)
goto q
o:U=T&31|i<<5
goto p
}
func Fn34759(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var H,f,I,J,K,L,N,q,b,O,r,P,j,Q,R,s int32
var t,k,u,l,n,S,T,U,g,V,W,X,Y,v,w,Z int32
var e,aa,x,ab,ac,y,c,ad,ae,d,af,ag,z,A,B,C int32
var D,ah,E,h,o,ai,F,i,p,aj,ak,al,am,an,ao,G int32
var ap,aq,ar,as,at,au,av,aw,ax,ay int32
H=m.G0
f=H-16
m.G0=f
Fn35875(m,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J= *_i32(a,uint32(l2))
if J<=0{goto j
}
k:m.G0=f+16
return
a:return
j:K= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l1)+16)=20621
Fn35368(m,28250416)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(l2))
if 0<N{c=0
goto b
}
q= *_i32(a,uint32(l0)+84)
if q!=0{c=q
goto b
}
b=Fn34278(m,56)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if b!=0{goto l
}
*_i32(a,uint32(l2))=7
c:y=0
*_i32(a,uint32(l0)+84)=y
c=y
b:if c==0{goto d
}
ad= *_i32(a,uint32(l0))
ae= *_i32(a,uint32(ad)+52)
d=m.T0[ae].(func(*base.Module,int32,int32,int32)int32)(m,l0,0,l2)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(f)+12)= -1
ag= *_i32(a,uint32(l2))
if 0<ag{goto e
}
m:z= *_i32(a,uint32(c))
A=f+12
B= *_i32(a,uint32(A))
C=B+1
D= *_i32(a,uint32(z)+28)
if D<=C{goto n
}
ah= *_i32(a,uint32(z))
E=12
h=ah+B*E+E
o=C
o:ai= *_i32(a,uint32(h))
if 0<=ai{goto p
}
F=o+1
if F<D{h=h+12
o=F
goto o
}
i=0
f:if i==0{goto e
}
p= *_i32(a,uint32(i)+8)
if d!=0{goto q
}
r:an= *_i32(a,uint32(p))
ao= *_i32(a,uint32(an)+28)
G=m.T0[ao].(func(*base.Module,int32)int32)(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if G!=0{goto g
}
aq= *_i32(a,uint32(l2))
if 0<aq{goto g
}
*_i32(a,uint32(l2))=7
g:Fn35879(m,l1,G,l2)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
s:as= *_i32(a,uint32(l2))
if as<=0{goto m
}
e:if d==0{goto d
}
at= *_i32(a,uint32(d))
au= *_i32(a,uint32(at)+4)
m.T0[au].(func(*base.Module,int32))(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
d:aw= *(*int32)(unsafe.Add(a,_consts[168]))
Fn37808(m,aw)
a=m.M
ax= *_i32(a,uint32(l2))
if 0<ax{goto t
}
h: *_i32(a,uint32(l1)+16)=K
goto k
l:r=0
*_i32(a,uint32(b))=r
P= *_i32(a,uint32(l2))
if r<P{goto u
}
j=b+4
Fn35243(m,j,20637,20638,0,l2)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(l2))
if!(0<R){*_i32(a,uint32(b))=j
*_i32(a,uint32(j)+16)=20621
}
u: *_i32(a,uint32(l0)+84)=b
s= *_i32(a,uint32(l0)+76)
if s==0{c=b
goto b
}
t= *_i32(a,uint32(s)+4)
if 0<t{goto v
}
e=b
w:aa= *_i32(a,uint32(l2))
if aa<=0{c=e
goto b
}
if e==0{goto c
}
x= *_i32(a,uint32(e))
if x!=0{goto x
}
y:Fn33742(m,e)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto c
v:k=t+1
z:u= *_i32(a,uint32(l0)+76)
l=k-2
n=0
if l<n{g=n
goto i
}
S= *_i32(a,uint32(u)+4)
if S<=l{g=n
goto i
}
T= *_i32(a,uint32(u)+12)
U= *_i32(a,uint32(T+l<<2))
g=U
i:V= *_i32(a,uint32(l0)+84)
W= *_i32(a,uint32(g))
X= *_i32(a,uint32(W)+16)
m.T0[X].(func(*base.Module,int32,int32,int32))(m,g,V,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
v=1
w=k-v
if uint32(v)<uint32(w){k=w
goto z
}
Z= *_i32(a,uint32(l0)+84)
e=Z
goto w
x:Fn35245(m,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto y
n:i=0
goto f
p: *_i32(a,uint32(A))=o
i=h
goto f
q:aj= *_i32(a,uint32(d))
ak= *_i32(a,uint32(aj)+32)
al=m.T0[ak].(func(*base.Module,int32,int32)int32)(m,d,p)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto s
}
goto r
t:Fn35875(m,l1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto h
goto h
}
func Fn35344(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,l,y,z,A,B,f,b,n,C,D,g,o,E,p int32
var F,G,H,I,h,c,q,J,K,r,s,L,t,N,O,P int32
var Q,i,d,u,R,S,j,v,e,k int32
w= *_i32(a,uint32(l0))
switch w{case 0:goto j
case 1:goto k
case 2:goto l
default:e=0
}
a:return e
b: *_i32(a,uint32(l0))=k
return 1
l:if l2<0{goto m
}
t=l2
n:if t!=2{goto c
}
N=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((N&223-65)&255)<26)==0{goto o
}
p:P=int32(*_i8(a,uint32(l1)+1))
if base.B2i32(uint32((P&223-65)&255)<26)==0{goto c
}
k=1
goto b
k:if l2<0{goto q
}
p=l2
r:if p!=2{goto d
}
F=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((F&223-65)&255)<26)==0{goto s
}
t:H=int32(*_i8(a,uint32(l1)+1))
if uint32((H&223-65)&255)<26{e=1
goto a
}
d:if l2<0{goto u
}
h=l2
v:if 5<uint32(h-3){goto w
}
c=l1
q=h
x:J=int32(*_i8(a,uint32(c)))
if uint32((J&223-65)&255)<26{goto e
}
K=int32(*_u8(a,uint32(c)))
if uint32((K-48)&255)<=9{goto e
}
return 0
j:if l2<0{goto y
}
l=l2
z:if l!=2{goto f
}
y=int32(*_i8(a,uint32(l1)))
if base.B2i32(uint32((y&223-65)&255)<26)==0{goto A
}
B:A=int32(*_i8(a,uint32(l1)+1))
if base.B2i32(uint32((A&223-65)&255)<26)!=0{k=1
goto b
}
f:if l2<0{goto C
}
f=l2
D:if 5<uint32(f-3){goto E
}
b=l1
n=f
F:C=int32(*_i8(a,uint32(b)))
if uint32((C&223-65)&255)<26{goto g
}
D=int32(*_u8(a,uint32(b)))
if uint32((D-48)&255)<=9{goto g
}
return 0
y:x=Fn37997(m,l1)
a=m.M
l=x
goto z
A:z=int32(*_u8(a,uint32(l1)))
if 9<uint32((z-48)&255){goto f
}
goto B
C:B=Fn37997(m,l1)
a=m.M
f=B
goto D
E:return 0
G:e=g
goto a
g:g=1
o=n-g
if o!=0{b=b+g
n=o
goto F
}
goto G
q:E=Fn37997(m,l1)
a=m.M
p=E
goto r
s:G=int32(*_u8(a,uint32(l1)))
if 9<uint32((G-48)&255){goto d
}
goto t
u:I=Fn37997(m,l1)
a=m.M
h=I
goto v
w:return 0
H:k=2
goto b
e:r=1
s=q-r
if s!=0{c=c+r
q=s
goto x
}
goto H
c:if l2<0{goto I
}
i=l2
J:if 5<uint32(i-3){goto K
}
d=l1
u=i
L:R=int32(*_i8(a,uint32(d)))
if uint32((R&223-65)&255)<26{goto h
}
S=int32(*_u8(a,uint32(d)))
if uint32((S-48)&255)<=9{goto h
}
return 0
m:L=Fn37997(m,l1)
a=m.M
t=L
goto n
o:O=int32(*_u8(a,uint32(l1)))
if 9<uint32((O-48)&255){goto c
}
goto p
I:Q=Fn37997(m,l1)
a=m.M
i=Q
goto J
K:return 0
i:e=j
goto a
h:j=1
v=u-j
if v!=0{d=d+j
u=v
goto L
}
goto i
goto i
}
func Fn35374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var bt,p,bu,aM,aN,S,G,aO,aP,aQ,aR,T,U,bv,V,aS int32
var W,X,aT,aU,Y,bw,bx,by,bz,Z,v,aa,g,h,H,ab int32
var w,aV,ac,ad,x,aW,aX,aY,aZ,ae,af,ag,I,ah,a0,a1 int32
var bA,ai,aj,bB,a2,bC,a3,ak,a4,al,J,bD,y,z,a5,am int32
var a6,an,K,bE,A,B,a7,ao,a8,ap,L,bF,q,i,N,a9 int32
var ba,C,aq,b,c,j,bb,bc,bd,r,be,bG,bH,bf,O,D int32
var ar,s,bI,E,as,bg,bh,bi,t,bj,bJ,bK,bk,P,F,at int32
var au,av,bl,aw,ax,ay,az,aA,aB,bm,Q,aC,aD,bn,bo,bp int32
var aE,aF,bq,br,bs,aG,aH,aI,R,aJ,u,k,l,n,o,d int32
var e,f,bL,aK,bM,aL int32
_=bv
bt=m.G0
p=bt-160
m.G0=p
bu= *_i32(a,uint32(l0)+4)
aM=l0+bu
aN=aM+2
S=int32(*_u16(a,uint32(aM)))
if uint32(S)<=1{goto l
}
G=int32(uint32(l1)>>5)
aO=0
aP=S
aQ=0
aR=S
m:T=int32(uint32(aO+aP)>>1)
U=int32(*_u16(a,uint32(aN+T*6)))
bv=base.B2i32(uint32(G)<uint32(U))
if uint32(G)<uint32(U){goto n
}
V=aR
o:aS=V&65535
if uint32(G)<uint32(U){goto p
}
W=T
q:X=W&65535
if X<aS-1{aO=X
aP=aS
aQ=W
aR=V
goto m
}
aT=G
aU=X*6
r:Y=aU+aN
bw=int32(*_u16(a,uint32(Y)))
if bw==aT{goto s
}
aK=0
if l4==aK{aL=aK
goto d
}
bM=0
*_u8(a,uint32(l3))=uint8(bM)
aL=aK
d:m.G0=p+160
return aL
l:aT=int32(uint32(l1)>>5)
aU=0
goto r
n:V=T
goto o
p:W=aQ
goto q
s:bx=int32(*_u16(a,uint32(Y)+4))
by= *_i32(a,uint32(l0)+8)
bz=int32(*_u16(a,uint32(Y)+2))
Z=0
v=Z
aa=Z
g=p
h=p+80
H=Z
ab=bx+(l0+by+bz<<16)
t:w=int32(*_u8(a,uint32(ab)))
if 12<=uint32(aa&65535){goto u
}
if 191<uint32(w){goto v
}
ac=int32(uint32(w&240)>>4)
w: *_u16(a,uint32(g))=uint16(ac)
*_u16(a,uint32(h))=uint16(v)
ad=v+ac
x=w&15
if 11<uint32(x){goto x
}
*_u16(a,uint32(g)+2)=uint16(x)
*_u16(a,uint32(h)+2)=uint16(ad)
aX=4
ae=ad+x
af=x
ag=g+aX
I=H+2
ah=h+aX
e:a0=ab+1
if uint32(I&65535)<32{v=ae
aa=af
g=ag
h=ah
H=I
ab=a0
goto t
}
a1=l1<<1&62
bA=int32(*_u16(a,uint32(a1+(p+80))))
ai=a0+bA
aj=int32(*_u16(a,uint32(a1+p)))
bB= *_i32(a,uint32(l0))
a2=int32(*_u16(a,uint32(l0)+16))
if l2&-3==0{q=ai
i=aj
goto b
}
if uint32(a2&65535)<60{goto f
}
bC=int32(*_u16(a,uint32(l0)+136))
if bC==65535{goto f
}
d=l3
e=l4
f=0
a:if e&65535!=0{goto y
}
z:aL=f&65535
goto d
v: *_u16(a,uint32(h))=uint16(v)
aY=w&63+12
*_u16(a,uint32(g))=uint16(aY)
aZ=2
ae=v+aY
af=0
ag=g+aZ
I=H+1
ah=h+aZ
goto e
u:aV=4
ac=aa<<(uint(aV)%32)&48|int32(uint32(w&240)>>(uint(aV)%32))+12
goto w
x:aW=2
ae=ad
af=x
ag=g+aW
I=H+1
ah=h+aW
goto e
b:if i&65535==0{goto A
}
N=l0+18
a9=l0+bB
ba=a2&65535
C=q
aq=i
b=l3
c=l4
j=0
B:bb=1
bc=C+bb
bd=aq-bb
r=int32(*_u8(a,uint32(C)))
if uint32(ba)<=uint32(r){goto C
}
be=int32(*_u16(a,uint32(N+r<<1)))
if be==65534{goto D
}
O=bc
D=bd
ar=be
E:if ar!=65535{goto F
}
if r!=59{goto G
}
if l2!=2{d=b
e=c
f=j
goto a
}
if j&65535!=0{d=b
e=c
f=j
goto a
}
s=0
bI=int32(*_u16(a,uint32(l0)+136))
if bI!=65535{d=b
e=c
f=s
goto a
}
if D&65535==0{d=b
e=c
f=s
goto a
}
E=O
as=D
H:bg=1
bh=E+bg
bi=as-bg
t=int32(*_u8(a,uint32(E)))
if uint32(ba)<=uint32(t){goto I
}
bj=int32(*_u16(a,uint32(N+t<<1)))
if bj==65534{goto J
}
P=bh
F=bi
at=bj
K:if at!=65535{goto L
}
if t!=59{goto M
}
if F&65535!=0{E=P
as=F
goto H
}
d=b
e=c
f=s
goto a
f:if aj==0{goto N
}
a3=aj
ak=ai
O:a4=1
al=ak+a4
J=a3-a4
bD=int32(*_u8(a,uint32(ak)))
if bD==59{y=al
z=J
goto g
}
if J&65535!=0{a3=J
ak=al
goto O
}
y=al
z=J
g:if l2<2{q=y
i=z
goto b
}
if z&65535==0{goto P
}
a5=z
am=y
Q:a6=1
an=am+a6
K=a5-a6
bE=int32(*_u8(a,uint32(am)))
if bE==59{A=an
B=K
goto h
}
if K&65535!=0{a5=K
am=an
goto Q
}
A=an
B=K
h:if l2==2{q=A
i=B
goto b
}
if B&65535==0{goto R
}
a7=B
ao=A
S:a8=1
ap=ao+a8
L=a7-a8
bF=int32(*_u8(a,uint32(ao)))
if bF==59{q=ap
i=L
goto b
}
if L&65535!=0{a7=L
ao=ap
goto S
}
q=ap
i=L
goto b
N:y=ai
z=0
goto g
P:A=y
B=0
goto h
R:q=A
i=0
goto b
A:d=l3
e=l4
f=0
goto a
T:d=l
e=n
f=o
goto a
c:if k&65535!=0{C=u
aq=k
b=l
c=n
j=o
goto B
}
goto T
i:if aI==59{d=b
e=c
f=R
goto a
}
if c&65535==0{goto U
}
*_u8(a,uint32(b))=uint8(aI)
aJ=1
u=aG
k=aH
l=b+aJ
n=c-aJ
o=R+aJ
goto c
C:aG=bc
aH=bd
aI=r
R=j
goto i
D:bG=int32(*_u8(a,uint32(C)+1))
bH=int32(*_u16(a,uint32(N+r<<9+bG<<1)))
bf=2
O=C+bf
D=aq-bf
ar=bH
goto E
j:bm=int32(*_u8(a,uint32(a9+aB)))
if bm==0{u=ay
k=az
l=b
n=c
o=aA
goto c
}
Q=b
aC=c
aD=aB+(a9+1)
bn=aA
bo=bm
V:if aC&65535!=0{goto W
}
aE=Q
aF=0
X:bq=1
br=bn+bq
bs=int32(*_u8(a,uint32(aD)))
if bs!=0{Q=aE
aC=aF
aD=aD+bq
bn=br
bo=bs
goto V
}
u=ay
k=az
l=aE
n=aF
o=br
goto c
F:ay=O
az=D
aA=j
aB=ar
goto j
k:if c&65535==0{goto Y
}
*_u8(a,uint32(b))=uint8(bl)
ax=1
u=au
k=av
l=b+ax
n=c-ax
o=aw+ax
goto c
G:au=O
av=D
bl=r
aw=j
goto k
I:aG=bh
aH=bi
aI=t
R=s
goto i
J:bJ=int32(*_u8(a,uint32(E)+1))
bK=int32(*_u16(a,uint32(N+t<<9+bJ<<1)))
bk=2
P=E+bk
F=as-bk
at=bK
goto K
L:ay=P
az=F
aA=s
aB=at
goto j
M:au=P
av=F
bl=t
aw=s
goto k
Y:u=au
k=av
l=b
n=0
o=aw+1
goto c
W: *_u8(a,uint32(Q))=uint8(bo)
bp=1
aE=Q+bp
aF=aC-bp
goto X
U:u=aG
k=aH
l=b
n=0
o=R+1
goto c
y:bL=0
*_u8(a,uint32(d))=uint8(bL)
goto z
}
func Fn35419(m*base.Module,l0 int32)int32{a:=m.M
var s,t,u,b,v,w,c,h,x,y,z,i,j,A,B,k int32
var C,l,D,d,E,F,G,H,I,J,K,L,N,O,P,n int32
var Q,o,R,S,p,e,q,T,f,U,r,V,W,X,Y int32
var g int64
s=m.G0
t=m.G4
if s-t<65536{goto g
}
u=m.G0
m.G0=u-32
b=Fn34278(m,152)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
if b!=0{goto h
}
i:Y=m.G0
m.G0=Y+32
return b
g:base.Wasm_trap_unreachable()
for{}
a:return 0
h:w=m.G0
c=w-16
m.G0=c
g=0
*_i64(a,uint32(b)+24)=g
*_i64(a,uint32(b)+12)=4294967321
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b)+40)=g
h=0
*_i32(a,uint32(b)+48)=h
*_u8(a,uint32(b)+20)=uint8(h)
*_i32(a,uint32(b)+8)=b+52
*_i32(a,uint32(b)+4)=26253776
*_i32(a,uint32(b))=26253720
x= *_i32(a,uint32(l0)+16)
y=Fn35405(m,b,x)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto b
}
i= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(b)+16)=i
j=i<<2
if j!=0{goto j
}
k:k= *_i32(a,uint32(l0)+44)
if k==0{goto c
}
C= *_i32(a,uint32(k)+4)
if C==0{goto c
}
*_i32(a,uint32(c)+12)=0
l=Fn34278(m,24)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if l==0{goto l
}
d=Fn35871(m,l,20621,20638,1,c+12)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+44)=d
F= *_i32(a,uint32(c)+12)
if 0<F{goto m
}
J= *_i32(a,uint32(l0)+44)
Fn35876(m,d,J,c+12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(c)+12)
if L<=0{goto c
}
d:N= *_i32(a,uint32(b)+24)
O= *_i32(a,uint32(b)+48)
if N|O!=0{goto e
}
P= *_i32(a,uint32(b)+8)
*_i32(a,uint32(P))=1114112
*_i32(a,uint32(b)+16)=1
n= *_i32(a,uint32(b)+36)
if n!=0{goto n
}
o:o= *_i32(a,uint32(b)+44)
if o==0{goto e
}
Fn35875(m,o)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e:S=1
*_u8(a,uint32(b)+20)=uint8(S)
b:m.G0=c+16
goto i
j:A= *_i32(a,uint32(b)+8)
B= *_i32(a,uint32(l0)+8)
base.MemoryCopy(m,A,B,j)
goto k
c:p= *_i32(a,uint32(l0)+36)
if p==0{goto b
}
e= *_i32(a,uint32(l0)+40)
q= *_i32(a,uint32(b)+36)
if q!=0{goto p
}
q:f=Fn34278(m,e<<1+2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+36)=f
if f==0{goto b
}
*_i32(a,uint32(b)+40)=e
if e<=0{goto f
}
r=e<<1
if r==0{goto f
}
base.MemoryCopy(m,f,p,r)
f:V= *_i32(a,uint32(b)+36)
W= *_i32(a,uint32(b)+40)
X=0
*_u16(a,uint32(V+W<<1))=uint16(X)
goto b
l: *_i32(a,uint32(b)+44)=0
*_i32(a,uint32(c)+12)=7
goto d
m:G= *_i32(a,uint32(d))
H= *_i32(a,uint32(G)+4)
m.T0[H].(func(*base.Module,int32))(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*_i32(a,uint32(b)+44)=0
goto d
n:Fn34280(m,n)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i64(a,uint32(b)+36)=0
goto o
p:Fn34280(m,q)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i64(a,uint32(b)+36)=0
goto q
}
func Fn35543(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{b:=m.M
var l,d,a,n,c,o,f,g,p,e,h,i,j,k int32
l= *(*int32)(unsafe.Add(b,uint32(l0)+8))
d=int32(*(*int16)(unsafe.Add(b,uint32(l0)+4)))
if d<0{goto f
}
a=d>>5
g:n= *(*int32)(unsafe.Add(b,uint32(l3)))
if n<=0{goto h
}
i:return a
f:a=l
goto g
h:if l2<0{goto c
}
if d&1!=0{goto c
}
c= *(*int32)(unsafe.Add(b,uint32(l1)))
if l2==0{goto d
}
if c!=0{goto d
}
c: *(*int32)(unsafe.Add(b,uint32(l3)))=1
return a
d:if a<=0{e=c
goto b
}
if l2<a{e=c
goto b
}
o= *(*int32)(unsafe.Add(b,uint32(l0)+16))
if d&2!=0{goto j
}
f=o
k:if f==c{e=c
goto b
}
if a<=0{goto e
}
g=a<<1
if g==0{goto e
}
base.MemoryCopy(m,c,f,g)
e:p= *(*int32)(unsafe.Add(b,uint32(l1)))
e=p
b:if l3==0{goto a
}
if a<0{goto a
}
h= *(*int32)(unsafe.Add(b,uint32(l3)))
if 0<h{goto a
}
if a<l2{goto l
}
if l2==a{goto m
}
j=15
n:k=j
o: *(*int32)(unsafe.Add(b,uint32(l3)))=k
a:goto i
j:f=l0+6
goto k
l:i=0
*(*uint16)(unsafe.Add(b,uint32(e+a<<1)))=uint16(i)
if h== -124{k=i
goto o
}
goto a
m:j= -124
goto n
}
func Fn35794(m*base.Module,l0 int32)int64{a:=m.M
var g,y,o,e,z,A,B,C,D,E,F,G,H,I,i,f int32
var p,q,J,K,L,N,O,r,P,h,s,Q,t,b,R,S int32
var T,U,V,j,W,X,Y,Z,aa,ab,k,u,l,v,ac,ad int32
var ae,af,ag,ah,ai,aj,n,w,ak int32
var al,am,x,an,ao,ap,c,aq,ar,d int64
g= *_i32(a,uint32(l0)+40)
if 0<g{goto d
}
x= *_i64(a,uint32(l0)+32)
if g==0{goto e
}
f:F= *_i32(a,uint32(l0)+52)
G= *_i32(a,uint32(F)+24)
H=m.T0[G].(func(*base.Module,int32,int64,int32)int32)(m,l0,x,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
i= *_i32(a,uint32(l0)+40)
if H==0{b=i
goto c
}
f=i-1
p=i
g: *_i32(a,uint32(l0)+40)=f
q= *_i32(a,uint32(l0)+48)
J=int32(*_u16(a,uint32(q+f<<1)))
if J&64512!=56320{goto h
}
if p<=1{goto i
}
h=f
s=q
j:Q=int32(*_u16(a,uint32(s+h<<1-2)))
if Q&64512!=55296{goto k
}
t=h-1
*_i32(a,uint32(l0)+40)=t
b=t
c:R= *_i32(a,uint32(l0)+28)
if b<=R{goto l
}
S= *_i32(a,uint32(l0)+52)
T= *_i32(a,uint32(S)+40)
ap=m.T0[T].(func(*base.Module,int32)int64)(m,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+40)
j=V
c=ap
m:W= *_i32(a,uint32(l0)+44)
if W<=j{goto n
}
k=j
o:u=1
l=k+u
*_i32(a,uint32(l0)+40)=l
v= *_i32(a,uint32(l0)+48)
ac=int32(*_u16(a,uint32(v+k<<(uint(u)%32))))
if ac&64512!=55296{d=c
goto b
}
ad= *_i32(a,uint32(l0)+44)
if ad<=l{goto p
}
n=l
w=v
q:ak=int32(*_u16(a,uint32(w+n<<1)))
if ak&64512!=56320{d=c
goto b
}
*_i32(a,uint32(l0)+40)=n+1
d=c
b:return d
d:y= *_i32(a,uint32(l0)+48)
o=1
e=g-o
z=int32(*_u16(a,uint32(y+e<<(uint(o)%32))))
if z&64512==56320{f=e
p=g
goto g
}
A= *_i32(a,uint32(l0)+28)
if e<=A{goto r
}
*_i32(a,uint32(l0)+40)=e
B= *_i32(a,uint32(l0)+52)
C= *_i32(a,uint32(B)+40)
am=m.T0[C].(func(*base.Module,int32)int64)(m,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+40)=E+1
return am
r:al= *_i64(a,uint32(l0)+32)
return al+base.I64_extend_i32_u(e)
a:return 0
e:if x==0{d=0
goto b
}
goto f
h:b=f
goto c
i:an= *_i64(a,uint32(l0)+32)
K= *_i32(a,uint32(l0)+52)
L= *_i32(a,uint32(K)+24)
N=m.T0[L].(func(*base.Module,int32,int64,int32)int32)(m,l0,an,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r= *_i32(a,uint32(l0)+40)
if N!=0{P= *_i32(a,uint32(l0)+48)
h=r
s=P
goto j
}
b=r
goto c
k:b=h
goto c
l:ao= *_i64(a,uint32(l0)+32)
j=b
c=ao+base.I64_extend_i32_s(b)
goto m
n:aq= *_i64(a,uint32(l0)+16)
X= *_i32(a,uint32(l0)+52)
Y= *_i32(a,uint32(X)+24)
Z=m.T0[Y].(func(*base.Module,int32,int64,int32)int32)(m,l0,aq,1)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{d=c
goto b
}
ab= *_i32(a,uint32(l0)+40)
k=ab
goto o
p:ar= *_i64(a,uint32(l0)+16)
ae= *_i32(a,uint32(l0)+52)
af= *_i32(a,uint32(ae)+24)
ag=m.T0[af].(func(*base.Module,int32,int64,int32)int32)(m,l0,ar,1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag==0{d=c
goto b
}
ai= *_i32(a,uint32(l0)+48)
aj= *_i32(a,uint32(l0)+40)
n=aj
w=ai
goto q
}
func Fn35950(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var h,n,i,o,j,p,b,d,c,e,q,A,B,r,s,k int32
var t,C,u,v,w,x,l,f,y,z,g,D,E int32
h=0
if l0!=0{goto h
}
Fn37790(m,9260736,9126149,2056,8762792)
a=m.M
E=m.ExcPending
if E!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
h:if l2!=0{goto i
}
Fn37790(m,9260621,9126149,2057,8762792)
a=m.M
D=m.ExcPending
if D!=0{goto d
}
base.Wasm_trap_unreachable()
for{}
i:n=0
*_i32(a,uint32(l2))=n
i= *_i32(a,uint32(l0))
if i==n{g=h
goto b
}
if 0<i{goto j
}
z=h
k: *_i32(a,uint32(l2))=z
g=0
b:return g
j:if l1&256!=0{goto l
}
o=3
m:j= *_i32(a,uint32(l0)+4)
p=j+i-1
b=j
d=h
n:c=int32(*_u8(a,uint32(b)))
if c==0{goto a
}
if 0<=base.I32_extend8_s(c){goto e
}
e=int32(*_i8(a,uint32(c&127)+uint32(_consts[169])))
q=e&255
if uint32(q)<3{goto f
}
A=int32(*_u8(a,uint32(b)+1))
B=int32(*_u8(a,uint32(c&31)+uint32(_consts[170])))
if A&B!=0{goto f
}
return-1
l:o=1
goto m
o:z=f
goto k
c:y=b+l
if uint32(y)<=uint32(p){b=y
d=f
goto n
}
goto o
a:l=1
f=d+3
goto c
e:switch c-34{case 0,9,10,25,26,27,28,58:goto a
default:}
if b!=j{goto g
}
w=c-9
if 26<uint32(w){goto g
}
if int32(1)<<(uint(w)%32)&75497491!=0{goto a
}
g:if b!=p{goto p
}
switch c-9{case 0,1,4,23,25,34,35,50,51,83:goto a
default:}
p:x=1
l=x
f=d+x
goto c
f:r= -1
switch q{case 0:g=r
goto b
case 1:goto e
default:}
s=1
k=b+s
t=e-s
q:C=int32(*_i8(a,uint32(k)))
if-64<=C{g=r
goto b
}
u=1
v=t-u
if v!=0{k=k+u
t=v
goto q
}
l=e
f=e*o+d
goto c
d:return 0
}
func Fn36475(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,B,j,C,D,s,E,F,G,b,t,H,u,e,o,f int32
var p,I,k,g,h,v,J,l,n,q,K,w,L,x,r,N int32
var y,z,i,O,P,A,Q,d int32
var R,S,T,U int64
c=0
B=m.G0
j=B-368
m.G0=j
if l0==c{goto k
}
C=int32(*_u8(a,uint32(l0)+2))
if C&4!=0{goto l
}
if l1!=0{b=l1
goto f
}
D=int32(*_u8(a,uint32(l0)+451))
if D&2!=0{goto m
}
F=Fn36536(m,l0,l0+128)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
b=F
f:if l2!=0{goto n
}
o: *_i32(a,uint32(j)+364)=0
t=Fn36503(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if t==0{goto p
}
u=49
e=c
o=t
f=c
q:p=Fn36535(m,o,j,350,b)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
if l2!=0{goto r
}
k=p
s:switch p{case 0:goto t
default:l=k
n=e
q=f
case 3:goto u
case 16,46:g=e
h=f
goto c
case 21:goto v
case 31:goto w
}
g:if l2!=0{goto x
}
w=l
y:if w!=16{goto h
}
S= *_i64(a,uint32(b)+64)
if S==0{goto h
}
if l2==0{goto d
}
i=21
e: *_i32(a,uint32(l2))=i
d:O=int32(*_u8(a,uint32(b)+323))
if O&1!=0{goto z
}
*_i64(a,uint32(b)+64)=0
A=b+36
Q= *_i32(a,uint32(A)+4)
*_i32(a,uint32(A))=Q
i:d=0
a:m.G0=j+368
return d
k:if l2==0{d=c
goto a
}
*_i32(a,uint32(l2))=38
d=c
goto a
l:if l2==0{d=c
goto a
}
*_i32(a,uint32(l2))=28
d=c
goto a
m:s=Fn36536(m,l0,0)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if s!=0{b=s
goto f
}
if l2==0{d=c
goto a
}
*_i32(a,uint32(l2))=17
d=c
goto a
b:return 0
n: *_i32(a,uint32(l2))=49
goto o
p:l=49
n=c
q=c
goto g
A:l=k
n=g
q=h
goto g
r: *_i32(a,uint32(l2))=p
k=u
goto s
c:v=Fn36503(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
if v!=0{u=k
e=g
o=v
f=h
goto q
}
goto A
w:g=e
h=1
goto c
v: *_i32(a,uint32(o)+12)=0
g=e
h=f
goto c
t:R= *_i64(a,uint32(b)+64)
*_i64(a,uint32(b)+64)=R+1
d=b
goto a
u:g=1
h=f
goto c
h:if l2!=0{goto B
}
x=l
C:if x!=49{goto j
}
T= *_i64(a,uint32(b)+64)
if T==0{goto j
}
if l2==0{goto d
}
i=21
goto e
x:K= *_i32(a,uint32(l2))
w=K
goto y
j:if l2==0{goto d
}
r= *_i32(a,uint32(l2))
N=base.B2i32(r==49)
if N|n|q!=0{goto D
}
if r==0{i=21
goto e
}
U= *_i64(a,uint32(b)+64)
if U!=0{goto d
}
i=16
goto e
B:L= *_i32(a,uint32(l2))
x=L
goto C
D:if n!=0{goto E
}
y=31
F:if r==49{goto G
}
z=y
H:i=z
goto e
E:y=3
goto F
G:z=16
goto H
z:Fn36538(m,b)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
goto i
goto i
}
func Fn36490(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,u,v,w,x,i,j,k,y,z,A,B,C,D,E,d int32
var F,G,b,e,f,H,I,l,n,J,o,p,q,g,K,L int32
var N,O,P,Q,R,S,T,r,s,U int32
var c,h,V int64
_=y
t=l3
u=m.G0
v=m.G4
if u-v<65536{goto b
}
w=m.G0
m.G0=w-32
x= *_i32(a,uint32(l2))
i= *_i32(a,uint32(l2)+4)
j=0
if uint32(i)<255{goto c
}
k=j
d:if k==0{goto e
}
if l1==0{goto f
}
G=0
*_u8(a,uint32(l1))=uint8(G)
b=l1
g:c=0
*_i64(a,uint32(b)+76)=c
*_i64(a,uint32(b)+56)=c
e=0
*_i32(a,uint32(b)+48)=e
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+28)=c
*_i64(a,uint32(b)+20)=4294967295
*_u16(a,uint32(b)+16)=uint16(t)
*_i32(a,uint32(b)+12)=e
*_i32(a,uint32(b)+6)=e
f=1
*_i32(a,uint32(b)+1)=f
*_i64(a,uint32(b)+84)=c
H=255
*_u8(a,uint32(b)+94)=uint8(H)
*_i32(a,uint32(b)+96)=l5
*_i32(a,uint32(b)+144)=e
I=65535
*_u16(a,uint32(b)+92)=uint16(I)
*_i32(a,uint32(b)+100)=b+148
if uint32(l4)<=uint32(f){goto h
}
l=l4
i: *_i32(a,uint32(b)+64)=l
h=0
*_i64(a,uint32(b)+104)=h
n=0
*_i32(a,uint32(b)+72)=n
*_i64(a,uint32(b)+112)=h
*_i64(a,uint32(b)+120)=h
*_i32(a,uint32(b)+128)=l0
if l0==n{goto j
}
J= *_i32(a,uint32(l0)+32)
o=J+1
*_i32(a,uint32(l0)+32)=o
p=o
k: *_i64(a,uint32(b)+136)=0
*_i32(a,uint32(b)+68)=p
q=b+16540
g= *_i32(a,uint32(l2)+4)
if g!=0{goto l
}
O=0
*_u8(a,uint32(b)+uint32(_consts[171]))=uint8(O)
P=int32(*(*uint8)(unsafe.Add(a,_consts[172])))
*_u8(a,uint32(b)+uint32(_consts[173]))=uint8(P)
V= *(*int64)(unsafe.Add(a,_consts[174]))
*_i64(a,uint32(b)+uint32(_consts[175]))=V
m:if l0==0{goto a
}
Q=int32(*_u8(a,uint32(l0)+2))
if Q&4==0{goto a
}
*_i32(a,uint32(b)+108)=8
R=0
*_u16(a,uint32(b)+uint32(_consts[176]))=uint16(R)
S=256
*_u16(a,uint32(b)+uint32(_consts[177]))=uint16(S)
T=0
*_u16(a,uint32(b)+uint32(_consts[178]))=uint16(T)
a:r=b
n:s=r
o:U=m.G0
m.G0=U+32
return s
b:base.Wasm_trap_unreachable()
for{}
c:k=x|base.B2i32(i==j)
goto d
e:y=Fn36456(m,l0,38,9388377,9074054,25)
a=m.M
z=m.ExcPending
if z==0{s=0
goto o
}
p:return 0
f:if l0!=0{goto q
}
E=Fn38022(m,16800)
a=m.M
d=E
r:if d==0{r=0
goto n
}
F=1
*_u8(a,uint32(d))=uint8(F)
b=d
goto g
q:A= *_i32(a,uint32(l0)+508)
B= *_i32(a,uint32(l0)+500)
C=m.T0[B].(func(*base.Module,int32,int32,int32)int32)(m,l0,16800,A)
a=m.M
D=m.ExcPending
if D!=0{goto p
}
d=C
goto r
h:l=f
goto i
j:p= -1
goto k
l:if g!=0{goto s
}
t:L= *_i32(a,uint32(l2)+4)
N=0
*_u8(a,uint32(q+L))=uint8(N)
goto m
s:K= *_i32(a,uint32(l2))
base.MemoryCopy(m,q,K,g)
goto t
}
func Fn37153(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var i,ao,c,j,H,ap,p,I,q,aq,ar,J,as,r,at,au int32
var av,aw,k,s,K,ax,t,L,u,ay,az,N,g,aA,aB,O int32
var aC,v,aD,aE,d,e,h,aF,l,aG,n,aH,P,Q,R,S int32
var w,T,U,V,x,W,X,Y,Z,o,y,aa,z,ab,ac,ad int32
var A,ae,af,B,C,D,ag,ah,E,F,G,ai,aI,aJ,aK,b int32
var aL,aM,aN,aO,aP,aQ,aR,aS,aj,ak,aT,al,am,aU,an,aV int32
var f int32
i=0
ao=m.G0
c=ao-48
m.G0=c
if l0==i{f=i
goto b
}
if l1==0{f=i
goto b
}
j= *_i32(a,uint32(l0)+28)
if j!=0{goto h
}
d=l1
e=l2
i:h= *_i32(a,uint32(l0)+96)
if h==0{goto c
}
aF= *_i32(a,uint32(l0)+88)
if aF==0{goto c
}
l=0
aG=m.G0
n=aG-16
m.G0=n
if h==l{b=l
goto d
}
if d==0{b=l
goto d
}
aH= *_i32(a,uint32(h)+4)
if aH==0{b=l
goto d
}
P= *_i32(a,uint32(h)+16)
Q=base.I32_rotl(P,int32(15))
R=P^15104
S=int32(*_u8(a,uint32(d)))
if S!=0{goto j
}
Y=Q
Z=R
k:o=Z*9
y=base.I32_rotl(Y+o,int32(7))*5
if e==0{B=y
C=o
goto e
}
aa=int32(*_u8(a,uint32(e)))
if aa==0{B=y
C=o
goto e
}
z=e+1
ab=aa
ac=y
ad=o
l:A=(ad+ab&255)*9
ae=base.I32_rotl(A+ac,int32(7))*5
af=int32(*_u8(a,uint32(z)))
if af!=0{z=z+1
ab=af
ac=ae
ad=A
goto l
}
B=ae
C=A
e:D=0
ag=C*9
ah=5
E=base.I32_rotl(B+ag,int32(7))*ah
F=E^ag+base.I32_rotl(E,int32(14))
G=F^E+base.I32_rotl(F,int32(26))
ai=G^F+base.I32_rotl(G,ah)
aI=Fn15170(m,h,d,e,D,ai^G+base.I32_rotl(ai,int32(24)),n+12)
a=m.M
aJ= *_i32(a,uint32(n)+12)
if aJ==D{b=D
goto d
}
aK= *_i32(a,uint32(aI)+16)
b=aK
d:m.G0=n+16
if b==0{goto c
}
aL= *_i32(a,uint32(b)+8)
if aL==0{goto m
}
aS= *_i32(a,uint32(b)+28)
aj=aS
n:ak=Fn16170(m,aj)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
if ak!=0{f=ak
goto b
}
c:al= *_i32(a,uint32(l0)+100)
if e!=0{goto o
}
*_i32(a,uint32(c))=d
an=0
Fn37099(m,l0,an,al,9814754,c)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
f=an
b:m.G0=c+48
return f
h:H= *_i32(a,uint32(l0)+40)
if H<j{goto p
}
q:as= *_i32(a,uint32(l0)+204)
r=Fn15102(m,as,l1,-1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if l2!=0{goto r
}
k=0
s:if base.B2i32(r==l1)&base.B2i32(l2==k)!=0{goto f
}
s= *_i32(a,uint32(l0)+28)
K= *_i32(a,uint32(l0)+40)
if s<=K{goto f
}
ax= *_i32(a,uint32(l0)+36)
t=ax+s<<2-4
L=s
t:u= *_i32(a,uint32(t))
ay= *_i32(a,uint32(u)+12)
if r==ay{goto u
}
v:N=L-1
if K<N{t=t-4
L=N
goto t
}
f:d=r
e=k
goto i
g:aA= *_i32(a,uint32(g)+8)
if aA!=0{goto w
}
O=Fn37148(m,l0,g,0)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
*_i32(a,uint32(g)+8)=1
*_i32(a,uint32(g)+28)=O
v=O
x:if v==0{f=i
goto b
}
aD=Fn16170(m,v)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
f=aD
goto b
p:ap= *_i32(a,uint32(l0)+36)
p=ap+j<<2-4
I=j
y:q= *_i32(a,uint32(p))
aq= *_i32(a,uint32(q)+12)
if l1==aq{goto z
}
A:J=I-1
if H<J{p=p-4
I=J
goto y
}
goto q
z:ar= *_i32(a,uint32(q)+16)
if ar==l2{g=q
goto g
}
goto A
a:return 0
r:au= *_i32(a,uint32(l0)+204)
av=Fn15102(m,au,l2,-1)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
k=av
goto s
u:az= *_i32(a,uint32(u)+16)
if az==k{g=u
goto g
}
goto v
w:aB= *_i32(a,uint32(g)+28)
v=aB
goto x
j:w=d+1
T=S
U=Q
V=R
B:x=(V+T&255)*9
W=base.I32_rotl(x+U,int32(7))*5
X=int32(*_u8(a,uint32(w)))
if X!=0{w=w+1
T=X
U=W
V=x
goto B
}
Y=W
Z=x
goto k
m:aM= *_i32(a,uint32(b)+12)
if aM==9027294{goto C
}
aQ=Fn37146(m,b,l0)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aj=aQ
goto n
C:aN= *_i32(a,uint32(b)+4)
aO= *_i32(a,uint32(aN)+12)
*_i32(a,uint32(c)+32)=d
Fn37099(m,l0,0,aO,9737551,c+32)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
goto c
o: *_i32(a,uint32(c)+20)=d
*_i32(a,uint32(c)+16)=e
am=0
Fn37099(m,l0,am,al,9814712,c+16)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f=am
goto b
}
func Fn37224(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var aA,aB,j,b,aC,O,aD,P,f,k,Q,g,h,l,aE,n int32
var aF,R,S,T,U,t,V,W,X,u,Y,Z,aa,ab,o,v int32
var ac,w,ad,ae,af,x,ag,ah,y,z,A,ai,aj,B,C,D int32
var ak,aG,aH,aI,d,al,E,am,an,p,ao,ap,aJ,aK,F,aq int32
var aL,aM,c,e,aN,aO,ar,G,as,H,I,at,aP,au,q,J int32
var av,K,L,aw,aQ,ax,r,N,aR,aS,aT,aU,aV,aW,aX,aY int32
var aZ,i,ay,s,az,a0,a1,a2 int32
aA=m.G0
aB=m.G4
if aA-aB<65536{goto l
}
j=m.G0
b=j+ -64
m.G0=b
aC= *_i32(a,uint32(l0)+84)
if aC==0{goto b
}
if l3==0{goto m
}
P= *_i32(a,uint32(l3)+96)
if P!=0{F=P
goto i
}
f= *_i32(a,uint32(l3)+68)
k= *_i32(a,uint32(l3)+76)
if l0==0{goto d
}
if f==0{goto d
}
Q= *_i32(a,uint32(l0))
if Q==0{goto d
}
g=Q
j:h= *_i32(a,uint32(g)+216)
if h!=0{goto n
}
o:al= *_i32(a,uint32(g)+8)
if al!=0{g=al
goto j
}
E=g
p:am= *_i32(a,uint32(E)+4)
if am!=0{g=am
goto j
}
an= *_i32(a,uint32(E))
if an!=0{E=an
goto p
}
d:p=0
q: *_i32(a,uint32(l3)+96)=p
if p!=0{F=p
goto i
}
ao= *_i32(a,uint32(l3)+68)
ap= *_i32(a,uint32(l3)+76)
if ap!=0{goto r
}
*_i32(a,uint32(b))=ao
Fn37099(m,l0,0,l2,9813987,b)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
b:m.G0=b- -64
return
l:base.Wasm_trap_unreachable()
for{}
m:O=0
Fn37099(m,l0,O,l2,9815311,O)
a=m.M
aD=m.ExcPending
if aD==0{goto b
}
a:return
i:aq= *_i32(a,uint32(l2)+12)
if aq==0{goto s
}
c=aq
e=0
t:aN= *_i32(a,uint32(l0)+92)
if aN!=2{goto u
}
s=e
v:az= *_i32(a,uint32(l3)+96)
a0= *_i32(a,uint32(az)+32)
Fn37241(m,l0,l1,a0,az,s)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if s==0{goto b
}
Fn37144(m,s)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto b
n:l=0
aE=m.G0
n=aE-16
m.G0=n
if h==l{d=l
goto c
}
if f==0{d=l
goto c
}
aF= *_i32(a,uint32(h)+4)
if aF==0{d=l
goto c
}
R= *_i32(a,uint32(h)+16)
S=base.I32_rotl(R,int32(15))
T=R^15104
U=int32(*_u8(a,uint32(f)))
if U!=0{goto w
}
aa=S
ab=T
x:o=ab*9
v=base.I32_rotl(aa+o,int32(7))*5
if k==0{y=v
z=o
goto k
}
ac=int32(*_u8(a,uint32(k)))
if ac==0{y=v
z=o
goto k
}
w=k+1
ad=ac
ae=v
af=o
y:x=(af+ad&255)*9
ag=base.I32_rotl(x+ae,int32(7))*5
ah=int32(*_u8(a,uint32(w)))
if ah!=0{w=w+1
ad=ah
ae=ag
af=x
goto y
}
y=ag
z=x
k:A=0
ai=z*9
aj=5
B=base.I32_rotl(y+ai,int32(7))*aj
C=B^ai+base.I32_rotl(B,int32(14))
D=C^B+base.I32_rotl(C,int32(26))
ak=D^C+base.I32_rotl(D,aj)
aG=Fn15170(m,h,f,k,A,ak^D+base.I32_rotl(ak,int32(24)),n+12)
a=m.M
aH= *_i32(a,uint32(n)+12)
if aH==A{d=A
goto c
}
aI= *_i32(a,uint32(aG)+16)
d=aI
c:m.G0=n+16
if d!=0{p=d
goto q
}
goto o
w:t=f+1
V=U
W=S
X=T
z:u=(X+V&255)*9
Y=base.I32_rotl(u+W,int32(7))*5
Z=int32(*_u8(a,uint32(t)))
if Z!=0{t=t+1
V=Z
W=Y
X=u
goto z
}
aa=Y
ab=u
goto x
r: *_i32(a,uint32(b)+20)=ao
*_i32(a,uint32(b)+16)=ap
Fn37099(m,l0,0,l2,9813942,j+-48)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
s:aL= *_i32(a,uint32(F)+32)
Fn37241(m,l0,l1,aL,F,0)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
u:aO= *_i32(a,uint32(c)+4)
if aO!=1{goto e
}
ar= *_i32(a,uint32(c)+36)
if ar==0{goto e
}
G= *_i32(a,uint32(ar)+8)
as=8772801
if G==as{goto A
}
if G==0{goto B
}
H=G
I=as
C:at=int32(*_u8(a,uint32(H)))
aP=int32(*_u8(a,uint32(I)))
if at!=aP{goto D
}
au=1
if at!=0{H=H+au
I=I+au
goto C
}
q=1
f:if q==0{goto e
}
J= *_i32(a,uint32(c)+8)
av=8781034
if J==av{goto E
}
if J==0{goto F
}
K=J
L=av
G:aw=int32(*_u8(a,uint32(K)))
aQ=int32(*_u8(a,uint32(L)))
if aw!=aQ{goto H
}
ax=1
if aw!=0{K=K+ax
L=L+ax
goto G
}
r=1
g:if r!=0{goto I
}
aS= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+48)=aS
aT= *(*int32)(unsafe.Add(a,_consts[179]))
aU= *(*int32)(unsafe.Add(a,_consts[180]))
m.T0[aU].(func(*base.Module,int32,int32,int32))(m,aT,9733550,j+-16)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
i=e
h:ay= *_i32(a,uint32(c)+24)
if ay!=0{c=ay
e=i
goto t
}
s=i
goto v
e:aW= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+32)=aW
aX= *(*int32)(unsafe.Add(a,_consts[179]))
aY= *(*int32)(unsafe.Add(a,_consts[180]))
m.T0[aY].(func(*base.Module,int32,int32,int32))(m,aX,9726839,j+-32)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
i=e
goto h
A:q=1
goto f
B:q=0
goto f
D:q=0
goto f
E:r=1
goto g
F:r=0
goto g
H:r=0
goto g
I:N=Fn37149(m,l0,c)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if N==0{i=e
goto h
}
*_i32(a,uint32(N))=e
i=N
goto h
}
func Fn37323(m*base.Module,l0 int32,l1 int32){a:=m.M
var i,H,I,J,K,f,L,x,N,j,c,O,P,Q,R,S int32
var T,U,V,b,W,X,Y,Z,aa,ab,r,y,ac,ad,k,ae int32
var af,ag,ah,d,ai,aj,ak,al,am,an,ao,ap,aq,g,z,s int32
var t,l,h,A,u,v,n,B,w,o,p,e,ar,as,at,au int32
var C,av,aw,ax,ay,az,aA,aB,D,aC,aD,aE,aF,aG,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,aQ int32
var E int64
var aR,aS,q,F,G float64
i=0
H=m.G0
I=m.G4
if H-I<65536{goto j
}
J=m.G0
m.G0=J-32
if l1!=1{goto k
}
f= *_i32(a,uint32(l0)+16)
if f==0{j=i
goto h
}
L= *_i32(a,uint32(f)+8)
if L==0{j=i
goto h
}
x=0
*_i32(a,uint32(f)+8)=x
N= *_i32(a,uint32(f)+28)
*_i32(a,uint32(f)+28)=x
j=N
h:c=Fn16153(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(l0)+8)
if P!=0{goto b
}
if c!=0{goto l
}
aN=Fn16175(m,9844351)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn16145(m,l0,aN)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
b:aQ=m.G0
m.G0=aQ+32
return
j:base.Wasm_trap_unreachable()
for{}
k:Fn16139(m,l0,12)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if l0==0{goto b
}
*_i32(a,uint32(l0)+8)=12
goto b
a:return
l:Q= *_i32(a,uint32(c))
if Q==0{goto m
}
V= *(*int32)(unsafe.Add(a,_consts[114]))
b=m.T0[V].(func(*base.Module,int32)int32)(m,16)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b!=0{goto n
}
Y= *(*int32)(unsafe.Add(a,_consts[179]))
Z= *(*int32)(unsafe.Add(a,_consts[180]))
m.T0[Z].(func(*base.Module,int32,int32,int32))(m,Y,9722426,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn16157(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
m:R=Fn16175(m,9844351)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn16145(m,l0,R)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn16157(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
i:D=Fn37334(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
aD= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[aD].(func(*base.Module,int32))(m,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
Fn16157(m,c)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
if j!=0{goto o
}
p:if D==0{goto q
}
aK=Fn16176(m,D)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
Fn16145(m,l0,aK)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
goto b
r:r=i
y=i
s:ac= *_i32(a,uint32(c)+8)
ad= *_i32(a,uint32(ac+r))
k=Fn15408(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if k==0{goto t
}
d=Fn37329(m,k)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if d==0{goto u
}
g= *_i32(a,uint32(b))
if 0<g{goto v
}
s= *_i32(a,uint32(d))
if g==0{t=s
goto d
}
if-2147483648-g<s{t=s
goto d
}
e=0
c:ar= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[ar].(func(*base.Module,int32))(m,d)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[at].(func(*base.Module,int32))(m,k)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if e!=0{goto w
}
aw= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[aw].(func(*base.Module,int32))(m,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn16157(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn16175(m,9844351)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn16145(m,l0,az)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
n:E=0
*_i64(a,uint32(b)+8)=E
*_i64(a,uint32(b))=E
X= *_i32(a,uint32(c))
if X<=0{goto i
}
goto r
t:Fn16157(m,c)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[ag].(func(*base.Module,int32))(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto b
u:aj= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[aj].(func(*base.Module,int32))(m,k)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *(*int32)(unsafe.Add(a,_consts[115]))
m.T0[al].(func(*base.Module,int32))(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
Fn16157(m,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn16175(m,9844351)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn16145(m,l0,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto b
d:l=g+t
*_i32(a,uint32(b))=l
h= *_i32(a,uint32(b)+4)
if 0<h{goto x
}
u= *_i32(a,uint32(d)+4)
if h==0{v=u
goto e
}
if-2147483648-h<u{v=u
goto e
}
e=0
goto c
v:z= *_i32(a,uint32(d))
if z<=g^2147483647{t=z
goto d
}
e=0
goto c
e:n=h+v
*_i32(a,uint32(b)+4)=n
aR= *_f64(a,uint32(b)+8)
aS= *_f64(a,uint32(d)+8)
q=base.F64_add(aR,aS)
*_f64(a,uint32(b)+8)=q
if base.F64_ge(q,float64(86400))!=0{goto y
}
w=n
G=q
z:o=0
if o<=w{goto A
}
if 0<l{p=o
goto f
}
g:p=1
f:e=p
goto c
x:A= *_i32(a,uint32(d)+4)
if A<=h^2147483647{v=A
goto e
}
e=0
goto c
y:if n!=2147483647{B=n+1
*_i32(a,uint32(b)+4)=B
F=base.F64_add(q,float64(-86400))
*_f64(a,uint32(b)+8)=F
w=B
G=F
goto z
}
e=0
goto c
A:if w==0{goto B
}
if 0<=l{goto g
}
p=o
goto f
B:if base.F64_gt(G,float64(0))==0{goto g
}
if 0<=l{goto g
}
p=o
goto f
w:C=y+1
av= *_i32(a,uint32(c))
if av<=C{goto i
}
r=r+4
y=C
goto s
o:Fn15364(m,j)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto p
q:aH=Fn16175(m,9844351)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn16145(m,l0,aH)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
goto b
}
func Fn37407(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,s,Q,R,f,S,at,j,b,T,au,d,U,av,aw,V int32
var W,X,ax,t,ay,az,Y,Z,aa,aA,u,g,aB,ab,ac,k int32
var aC,aD,v,l,ad,aE,c,ae,w,x,n,y,aF,aG,o,af int32
var aH,z,aI,h,aJ,ag,aK,aL,ah,ai,p,A,B,C,D,aj int32
var ak,al,E,am,F,aM,aN,G,q,an,aO,aP,aQ,ao,r,ap int32
var aR,e int32
var H,aS,aT,aq,I,ar,aU,J,as,aV,K,L,aW,aX,aY,aZ int64
var a0,N,O,P,a1 int64
i=0
H=base.I64_extend_i32_u(l1)
if 4294967295<uint64(H){j=i
goto b
}
if l0==0{goto q
}
R=Fn38022(m,24)
a=m.M
if R==0{j=i
goto b
}
f=R
S=l0
r: *_i64(a,uint32(f)+16)=0
*_i64(a,uint32(f)+8)=H
*_i32(a,uint32(f)+4)=S
at=1
*_u8(a,uint32(f))=uint8(at)
*_u8(a,uint32(f)+1)=uint8(base.B2i32(l0==0))
j=f
b:b=j
s:if b!=0{goto t
}
if l4!=0{goto u
}
v:return 0
q:s=Fn38022(m,base.I32_wrap_i64(H))
a=m.M
if s==0{j=i
goto b
}
Q=Fn38022(m,24)
a=m.M
if Q!=0{f=Q
S=s
goto r
}
Fn38023(m,s)
a=m.M
b=0
goto s
t:T=0
au=int32(*_u8(a,uint32(b)))
if au==T{h=T
goto c
}
d=0
U=i
w:av=int32(*_u8(a,uint32(b)))
if av==1{goto x
}
aq=0
y:if uint64(aq)<4{goto z
}
aw=int32(*_u8(a,uint32(b)))
if aw!=1{goto d
}
I= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(I){goto d
}
ar=I+2
aU= *_i64(a,uint32(b)+8)
if uint64(ar)<=uint64(aU){goto A
}
d:V=0
*_u8(a,uint32(b))=uint8(V)
t=V
e:ay=t&65535
az=int32(*_u8(a,uint32(b)))
if az!=1{goto f
}
J= *_i64(a,uint32(b)+16)
if 18446744073709551613<uint64(J){goto f
}
as=J+2
aV= *_i64(a,uint32(b)+8)
if uint64(as)<=uint64(aV){goto B
}
f:Y=0
*_u8(a,uint32(b))=uint8(Y)
u=Y
g:g=u&65535
aB=int32(*_u8(a,uint32(b)))
if aB!=1{goto h
}
K= *_i64(a,uint32(b)+16)
L=K+base.I64_extend_i32_u(g)
if uint64(L)<uint64(K){goto h
}
aW= *_i64(a,uint32(b)+8)
if uint64(L)<=uint64(aW){goto C
}
h:ab=0
*_u8(a,uint32(b))=uint8(ab)
k=ab
i:if k==0{goto D
}
c=Fn38022(m,16)
a=m.M
if c!=0{goto E
}
F:y=0
if l4!=0{goto G
}
H:if b!=0{goto I
}
J:if d==0{e=y
goto a
}
o=d
K:af= *_i32(a,uint32(o))
aH= *_i32(a,uint32(o)+12)
Fn38023(m,aH)
a=m.M
Fn38023(m,o)
a=m.M
if af!=0{o=af
goto K
}
e=y
a:return e
c:aJ=int32(*_u8(a,uint32(b)))
if aJ==1{goto L
}
ag=0
M:if ag!=0{goto j
}
aK=int32(*_u8(a,uint32(b)))
if aK==1{goto N
}
N=0
O:aL=int32(*_u8(a,uint32(b)))
if aL!=1{goto k
}
O= *_i64(a,uint32(b)+16)
P=O+N&4294967295
if uint64(P)<uint64(O){goto k
}
a1= *_i64(a,uint32(b)+8)
if uint64(P)<=uint64(a1){goto P
}
k:ah=0
*_u8(a,uint32(b))=uint8(ah)
p=ah
l:A=base.I32_wrap_i64(N)
if 3<uint32(A){goto m
}
if p==0{goto m
}
B=0
if A==B{F=B
goto n
}
C=p
D=26754531
aj=A
Q:ak=int32(*_u8(a,uint32(C)))
al=int32(*_u8(a,uint32(D)))
if ak==al{goto R
}
F=ak-al
n:if F==0{goto j
}
m:if l4!=0{goto S
}
T:if b!=0{goto U
}
V:G=0
if h==G{e=G
goto a
}
q=h
W:an= *_i32(a,uint32(q))
aO= *_i32(a,uint32(q)+12)
Fn38023(m,aO)
a=m.M
Fn38023(m,q)
a=m.M
if an!=0{q=an
goto W
}
e=G
goto a
X:h=z
goto c
x:aS= *_i64(a,uint32(b)+8)
aT= *_i64(a,uint32(b)+16)
aq=aS-aT
goto y
z:h=d
goto c
A:W=0
X= *_i32(a,uint32(b)+4)
if X==W{t=W
goto e
}
*_i64(a,uint32(b)+16)=ar
ax=int32(*_u16(a,uint32(X+base.I32_wrap_i64(I))))
t=ax
goto e
B:Z=0
aa= *_i32(a,uint32(b)+4)
if aa==Z{u=Z
goto g
}
*_i64(a,uint32(b)+16)=as
aA=int32(*_u16(a,uint32(aa+base.I32_wrap_i64(J))))
u=aA
goto g
C:ac= *_i32(a,uint32(b)+4)
if ac!=0{*_i64(a,uint32(b)+16)=L
k=ac+base.I32_wrap_i64(K)
goto i
}
k=0
goto i
D:if l4!=0{goto Y
}
Z:if b!=0{goto aa
}
ab:v=0
if d==v{e=v
goto a
}
l=d
ac:ad= *_i32(a,uint32(l))
aE= *_i32(a,uint32(l)+12)
Fn38023(m,aE)
a=m.M
Fn38023(m,l)
a=m.M
if ad!=0{l=ad
goto ac
}
e=v
goto a
Y: *_i32(a,uint32(l4)+4)=18
*_i32(a,uint32(l4))=21
goto Z
aa:aC=int32(*_u8(a,uint32(b)+1))
if aC==1{goto ad
}
ae:Fn38023(m,b)
a=m.M
goto ab
ad:aD= *_i32(a,uint32(b)+4)
Fn38023(m,aD)
a=m.M
goto ae
o:if d!=0{goto af
}
z=c
ag:aI=int32(*_u8(a,uint32(b)))
if aI!=0{d=z
U=c
goto w
}
goto X
ah: *_i32(a,uint32(c)+12)=0
goto o
E: *_u16(a,uint32(c)+10)=uint16(g)
*_u16(a,uint32(c)+8)=uint16(ay)
*_i32(a,uint32(c)+4)=l2
ae=0
*_i32(a,uint32(c))=ae
if g==ae{goto ah
}
if g==0{goto ai
}
w=Fn38022(m,g)
a=m.M
if w==0{goto aj
}
if g!=0{goto ak
}
al:n=w
p: *_i32(a,uint32(c)+12)=n
if n!=0{goto o
}
Fn38023(m,c)
a=m.M
goto F
ai:n=0
goto p
aj:x=0
Fn37398(m,x,14,x)
a=m.M
n=x
goto p
ak:base.MemoryCopy(m,w,k,g)
goto al
G: *_i32(a,uint32(l4)+4)=y
*_i32(a,uint32(l4))=14
goto H
I:aF=int32(*_u8(a,uint32(b)+1))
if aF==1{goto am
}
an:Fn38023(m,b)
a=m.M
goto J
am:aG= *_i32(a,uint32(b)+4)
Fn38023(m,aG)
a=m.M
goto an
af: *_i32(a,uint32(U))=c
z=d
goto ag
j:if b!=0{goto ao
}
ap:if l3!=0{goto aq
}
ao=1
if h==0{e=ao
goto a
}
r=h
ar:ap= *_i32(a,uint32(r))
aR= *_i32(a,uint32(r)+12)
Fn38023(m,aR)
a=m.M
Fn38023(m,r)
a=m.M
if ap!=0{r=ap
goto ar
}
e=ao
goto a
L:aX= *_i64(a,uint32(b)+16)
aY= *_i64(a,uint32(b)+8)
ag=base.B2i32(aX==aY)
goto M
N:aZ= *_i64(a,uint32(b)+8)
a0= *_i64(a,uint32(b)+16)
N=aZ-a0
goto O
P:ai= *_i32(a,uint32(b)+4)
if ai!=0{*_i64(a,uint32(b)+16)=P
p=ai+base.I32_wrap_i64(O)
goto l
}
p=0
goto l
R:E=1
am=aj-E
if am!=0{C=C+E
D=D+E
aj=am
goto Q
}
F=B
goto n
S: *_i32(a,uint32(l4)+4)=17
*_i32(a,uint32(l4))=21
goto T
U:aM=int32(*_u8(a,uint32(b)+1))
if aM==1{goto as
}
at:Fn38023(m,b)
a=m.M
goto V
as:aN= *_i32(a,uint32(b)+4)
Fn38023(m,aN)
a=m.M
goto at
ao:aP=int32(*_u8(a,uint32(b)+1))
if aP==1{goto au
}
av:Fn38023(m,b)
a=m.M
goto ap
au:aQ= *_i32(a,uint32(b)+4)
Fn38023(m,aQ)
a=m.M
goto av
aq: *_i32(a,uint32(l3))=h
return 1
u: *_i32(a,uint32(l4)+4)=0
*_i32(a,uint32(l4))=14
goto v
}
func Fn38017(m*base.Module,l0 int32,l1 int32)int64{a:=m.M
var h,E,F,G,H,b,i,I,J,K,L,d,s,j,N,e int32
var k,l,t,u,n,O,P,Q,R,f,v,w,o,x,p,S int32
var T,U,V,q,y,r,W,X,Y,Z,z,aa,ab int32
var ac,A,B,g,c,ad,C,ae,D int64
h= *_i32(a,uint32(l0)+4)
E= *_i32(a,uint32(l0)+92)
if h!=E{goto e
}
G=Fn37976(m,l0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=G
f:switch b-43{case 0,2:goto g
default:}
e=b
k=b-58
l=0
d:if uint32(k)<4294967286{goto b
}
if 9<uint32(e-48){c=0
goto c
}
t=e
u=0
h:n= *_i32(a,uint32(l0)+4)
O= *_i32(a,uint32(l0)+92)
if n!=O{goto i
}
Q=Fn37976(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
f=Q
j:v=48
w=f-v
o=t+u*10-v
if base.B2i32(uint32(w)<=9)&base.B2i32(o<214748364)!=0{t=f
u=o
goto h
}
A=base.I64_extend_i32_s(o)
if 9<uint32(w){c=A
goto c
}
x=f
B=A
k:p= *_i32(a,uint32(l0)+4)
S= *_i32(a,uint32(l0)+92)
if p!=S{goto l
}
U=Fn37976(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
q=U
m:y=q-48
g=base.I64_extend_i32_u(x)+B*10-48
if base.B2i32(uint32(y)<=9)&base.B2i32(g<92233720368547758)!=0{x=q
B=g
goto k
}
if 9<uint32(y){c=g
goto c
}
n:r= *_i32(a,uint32(l0)+4)
W= *_i32(a,uint32(l0)+92)
if r!=W{goto o
}
Y=Fn37976(m,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z=Y
p:if uint32(z-48)<10{goto n
}
c=g
c:ad= *_i64(a,uint32(l0)+96)
if 0<=ad{goto q
}
r:if l!=0{goto s
}
C=c
t:D=C
u:return D
b:ae= *_i64(a,uint32(l0)+96)
if ae<0{D=int64(-9223372036854775807-1)
goto u
}
ab= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=ab-1
return int64(-9223372036854775807-1)
g:i= *_i32(a,uint32(l0)+4)
I= *_i32(a,uint32(l0)+92)
if i!=I{goto v
}
K=Fn37976(m,l0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
d=K
w:s=base.B2i32(b==45)
j=d-58
if l1==0{e=d
k=j
l=s
goto d
}
if 4294967285<uint32(j){e=d
k=j
l=s
goto d
}
ac= *_i64(a,uint32(l0)+96)
if ac<0{goto b
}
N= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=N-1
goto b
e: *_i32(a,uint32(l0)+4)=h+1
F=int32(*_u8(a,uint32(h)))
b=F
goto f
a:return 0
v: *_i32(a,uint32(l0)+4)=i+1
J=int32(*_u8(a,uint32(i)))
d=J
goto w
i: *_i32(a,uint32(l0)+4)=n+1
P=int32(*_u8(a,uint32(n)))
f=P
goto j
l: *_i32(a,uint32(l0)+4)=p+1
T=int32(*_u8(a,uint32(p)))
q=T
goto m
o: *_i32(a,uint32(l0)+4)=r+1
X=int32(*_u8(a,uint32(r)))
z=X
goto p
q:aa= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=aa-1
goto r
s:C=0-c
goto t
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
