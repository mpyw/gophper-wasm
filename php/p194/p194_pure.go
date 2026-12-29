//go:build !arm64 && !amd64

package p194
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p193"
"unsafe"
)
func Fn328(m*base.Module,l0 int64,l1 int64,l2 int64,l3 int32,l4 int32){a:=m.M
var q,e,h,r,s,t,u,v,K,w,i,L,x,j,k,b int32
var y,z,l,N int32
var f,O,P,g,Q,R,S,T,A,B,c,d,U,n,o,C int64
var D,p,E,F,V,G,W,H,I,J int64
q=0
f=l0&3
if f!=0{e=q
goto a
}
O=base.I64_rem_s(l0,int64(100))
if O!=0{e=1
goto a
}
P=base.I64_rem_s(l0,int64(400))
e=base.B2i32(P==0)
a:g=l0-1
if g&3!=0{h=q
goto b
}
Q=base.I64_rem_s(g,int64(100))
if Q!=0{h=1
goto b
}
R=base.I64_rem_s(g,int64(400))
h=base.B2i32(R==0)
b:if f!=0{goto g
}
r=9854112
A=base.I64_rem_s(l0,int64(400))
if A==0{goto h
}
s=9854176
i:B=base.I64_rem_s(l0,int64(100))
if B!=0{goto j
}
t=s
k:c=B
d=A
u=t
l:v=base.I32_wrap_i64(l1)
K= *_i32(a,uint32(u+v<<2))
if f==0{goto m
}
n:i=9854432
c:U=int64(*_i32(a,uint32(i)+4))
n=63
o=c>>(uint(n)%64)&100+c
C=int64(uint64(o)>>2)
L=base.I32_div_u_s(base.I32_wrap_i64(d>>(uint(n)%64)&400+d)&65535,int32(100))
D=base.I64_extend_i32_u(L<<1)
p=7
E=base.I64_rem_s(U+(C+o-D)+p,p)
F=E>>(uint(n)%64)&p+E
if f==0{goto o
}
p:j=9854432
d:k=base.B2i32(2<l1)&e+(K+base.I32_wrap_i64(l2))
V=int64(*_i32(a,uint32(j+v<<2)))
G=base.I64_rem_s(V+(o+l2+C-D)+6,int64(7))
if F==0{goto q
}
b=base.I32_wrap_i64(F)
r:if b<5{goto e
}
if 8-b<k{goto e
}
*_i64(a,uint32(l4))=g
y=0
if base.B2i32(h&base.B2i32(b==6)==y)&base.B2i32(b!=5)==y{goto s
}
*_i64(a,uint32(l3))=52
f:W= *_i64(a,uint32(l4))
if l0==W{goto t
}
u:return
g:S=base.I64_rem_s(l0,int64(100))
T=base.I64_rem_s(l0,int64(400))
c=S
d=T
u=9854176
goto l
h:s=r
goto i
j:t=r
goto k
m:w=9854368
if c!=0{i=w
goto c
}
if d==0{i=w
goto c
}
goto n
o:x=9854368
if c!=0{j=x
goto d
}
if d==0{j=x
goto d
}
goto p
e: *_i64(a,uint32(l4))=l0
goto f
q:b=7
goto r
s: *_i64(a,uint32(l3))=53
goto f
t:if e!=0{goto v
}
z=365
w:H=G>>63&7+G
if H==0{goto x
}
l=base.I32_wrap_i64(H)
y:if z-k<4-l{goto z
}
N=base.I32_div_s(b+k-l+6,int32(7))
J=base.I64_extend_i32_s(N)-base.I64_extend_i32_u(base.B2i32(4<b))
A: *_i64(a,uint32(l3))=J
goto u
v:z=367
goto w
x:l=7
goto y
z:I=1
*_i64(a,uint32(l4))=l0+I
J=I
goto A
}
func Fn688(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var ag,i,j,b,B,ah,C,D,ai,E,aj,ak,F,al,am,p int32
var an,ao,ap,k,G,aq,H,ar,I,as,J,at,K,c,f,au int32
var av,aw,e,l,q,r,s,t,ax,L,d,N,O,u,v,P int32
var ay,Q,w,R,S,x,T,U,g,V,h,n,o,az,aA,aB int32
var aC,y,W,X,z,A,Y,Z,aa,aD,aE,ab,ac,aF,aG,ad int32
var aH,aI,aJ,ae,af,aK,aL int32
ag=m.G0
i=ag-16
m.G0=i
j=l0+20
b=int32(*_u8(a,uint32(l1)))
B=j+int32(uint32(b)>>3)
ah=int32(*_u8(a,uint32(B)))
C=1
D=b&7
ai=int32(int64(ah)|int64(C<<(uint(D)%32)))
*_u8(a,uint32(B))=uint8(ai)
E=l1+C
if l3==0{c=b
f=E
goto a
}
if uint32(b)<192{c=b
f=E
goto a
}
if b&32==0{goto d
}
if b&16==0{goto e
}
if b&8==0{goto f
}
ap=int32(*_u8(a,uint32(l1)+4))
k=63
G=ap&k
aq=int32(*_u8(a,uint32(l1)+3))
H=aq&k
ar=int32(*_u8(a,uint32(l1)+2))
I=ar&k
as=int32(*_u8(a,uint32(l1)+1))
J=as&k
if b&4==0{goto g
}
at=int32(*_u8(a,uint32(l1)+5))
K=6
c=at&63|(b<<30&1073741824|J<<24|I<<18|H<<12|G<<(uint(K)%32))
f=l1+K
a:if l2==0{goto b
}
if l3|l4!=0{goto h
}
aJ= *_i32(a,uint32(l0)+12)
ae=int32(*_u8(a,uint32(aJ+c)+256))
af=j+int32(uint32(ae)>>3)
aK=int32(*_u8(a,uint32(af)))
aL=int32(int64(aK)|int64(int32(1)<<(uint(ae&7)%32)))
*_u8(a,uint32(af))=uint8(aL)
b:m.G0=i+16
return f
d:aj=int32(*_u8(a,uint32(l1)+1))
c=b<<6&1984|aj&63
f=l1+2
goto a
e:ak=int32(*_u8(a,uint32(l1)+2))
F=63
al=int32(*_u8(a,uint32(l1)+1))
c=ak&F|(b<<12&61440|al&F<<6)
f=l1+3
goto a
f:am=int32(*_u8(a,uint32(l1)+3))
p=63
an=int32(*_u8(a,uint32(l1)+1))
ao=int32(*_u8(a,uint32(l1)+2))
c=am&p|(an&p<<12|D<<18|ao&p<<6)
f=l1+4
goto a
g:c=b<<24&50331648|J<<18|I<<12|H<<6|G
f=l1+5
goto a
h:au=int32(*_u16(a,uint32(int32(uint32(c)>>6)&33554430)+uint32(_consts[0])))
av=int32(*_u16(a,uint32(au<<8+10300960+c&127<<1)))
aw= *_i32(a,uint32(av*12)+uint32(_consts[1]))
e=aw+c
if l3!=0{goto i
}
if 255<uint32(e){goto b
}
ad=j+int32(uint32(e)>>3)
aH=int32(*_u8(a,uint32(ad)))
aI=int32(int64(aH)|int64(int32(1)<<(uint(e&7)%32)))
*_u8(a,uint32(ad))=uint8(aI)
goto b
i:l=i+10
q=0
r= *(*int32)(unsafe.Add(a,_consts[2]))
if r<=q{z=e
A=q
goto c
}
s=q
t=10256672
j:ax= *_i32(a,uint32(t))
if e<=ax{d=s
goto k
}
L=s+1
if r!=L{s=L
t=t+4
goto j
}
d=r
k:N=l+d
if d<=0{Y=e
Z=d
aa=N
goto l
}
O=d&3
if O==0{goto m
}
u=e
v=d
P=O
n:ay=u&63|128
*_u8(a,uint32(l+v))=uint8(ay)
Q=1
w=v-Q
R=int32(uint32(u)>>6)
S=P-Q
if S!=0{u=R
v=w
P=S
goto n
}
x=R
T=w
U=l+w
o:if uint32(d)<4{z=x
A=d
goto c
}
g=x
V=T+4
h=U
p:n=63
o=128
az=g&n|o
*_u8(a,uint32(h))=uint8(az)
aA=int32(uint32(g)>>6)&n|o
*_u8(a,uint32(h-1))=uint8(aA)
aB=int32(uint32(g)>>12)&n|o
*_u8(a,uint32(h-2))=uint8(aB)
aC=int32(uint32(g)>>18)&n|o
*_u8(a,uint32(h-3))=uint8(aC)
y=4
W=int32(uint32(g)>>24)
X=V-y
if y<X{g=W
V=X
h=h-y
goto p
}
z=W
A=d
c:Y=z
Z=A
aa=l
l:aD= *_i32(a,uint32(Z<<2)+uint32(_consts[3]))
aE=aD|Y
*_u8(a,uint32(aa))=uint8(aE)
ab=int32(*_u8(a,uint32(i)+10))
ac=j+int32(uint32(ab)>>3)
aF=int32(*_u8(a,uint32(ac)))
aG=int32(int64(aF)|int64(int32(1)<<(uint(ab&7)%32)))
*_u8(a,uint32(ac))=uint8(aG)
goto b
m:x=e
T=d
U=N
goto o
}
func Fn1494(m*base.Module,l0 int32,l1 int32){a:=m.M
var as,b,at,au,av,aw,s,H,I,ax,ay,az,c,J,t,K int32
var L,u,aA,v,N,aB,O,P,aC,w,f,Q,aD,x,y,R int32
var z,A,S,aE,T,l,aF,aG,B,aH,d,aI,aJ,U,aK,V int32
var aL,W,aM,aN,aO,n,X,i,Y,j,Z,aa,aP,ab,aQ,o int32
var ac,e,ad,ae,af,ag,ah,C,g,D,k,ai,E,aj,ak,p int32
var q,al,am,aR,an,ao,F,G,ap,aS,aq,r,aT,aU,aV,aW int32
var aX,aY,aZ,a0,a1,a2,ar,h,a3 int32
_,_,_,_=aN,aT,aV,aX
as=m.G0
b=as-48
m.G0=b
at=1
*_u8(a,uint32(b)+38)=uint8(at)
au= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=b+44
*_i32(a,uint32(b)+20)=b+40
*_i32(a,uint32(b)+24)=b+39
*_i32(a,uint32(b)+28)=b+38
av=Fn11538(m,au,9602760,b+16)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if av== -1{goto e
}
s= *_i32(a,uint32(l0)+16)
H=s-16
I= *_i32(a,uint32(H))
if I==0{goto m
}
c= *_i32(a,uint32(I))
J=0
t= *_i32(a,uint32(b)+44)
if t==J{goto n
}
K=1
L=0
u=Fn15204(m,t,-1,L)
a=m.M
if u==L{v=K
goto i
}
if t==u{v=K
goto i
}
aA=int32(*_u8(a,uint32(u)))
v=base.B2i32(aA&255!=0)
i:N=v
o:if N!=0{goto p
}
O=s-12
P= *_i32(a,uint32(O))
if P!=0{goto q
}
w=J
r:f=0
Q= *_i32(a,uint32(c)+32)
if Q==f{d=f
goto b
}
aD= *_i32(a,uint32(Q)+4)
if aD!=13{d=f
goto b
}
x= *_i32(a,uint32(c)+36)
if w==0{goto s
}
if x==0{d=f
goto b
}
t:y= *_i32(a,uint32(x)+8)
R=8792167
if y==R{goto u
}
if y==0{goto v
}
z=y
A=R
w:S=int32(*_u8(a,uint32(z)))
aE=int32(*_u8(a,uint32(A)))
if S!=aE{goto x
}
T=1
if S!=0{z=z+T
A=A+T
goto w
}
l=1
f:if l==0{d=f
goto b
}
y:aF= *_i32(a,uint32(b)+44)
aG= *_i32(a,uint32(b)+40)
B=Fn13711(m,aF,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if B==0{d=f
goto b
}
*_i32(a,uint32(b)+44)=B
d=B
b:aI= *_i32(a,uint32(b)+44)
aJ= *_i32(a,uint32(b)+40)
U=Fn1446(m,H,c,aI,aJ)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
V=int32(*_u8(a,uint32(b)+38))
if U==0{goto z
}
if V&1!=0{goto j
}
aZ=int32(*_u8(a,uint32(b)+39))
if aZ&1==0{goto j
}
h=3
c:if d!=0{goto A
}
k: *_i32(a,uint32(l1)+8)=h
e:m.G0=b+48
return
a:return
m:ax= *_i32(a,uint32(s)+16)
ay= *_i32(a,uint32(ax)+4)
*_i32(a,uint32(b))=ay
Fn13876(m,0,9202913,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto e
n:N= -1
goto o
p:Fn1428(m,5,1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto e
q:aC=int32(*_u8(a,uint32(P)+24))
w=base.B2i32(aC==2)
goto r
s:if x!=0{goto t
}
goto y
u:l=1
goto f
v:l=0
goto f
x:l=0
goto f
z:if V&1!=0{goto B
}
aL=int32(*_u8(a,uint32(b)+39))
if aL&1==0{h=2
goto c
}
B:if w!=0{goto C
}
n= *_i32(a,uint32(b)+44)
X=b+32
i=0
if n==i{o=i
goto d
}
if X==0{o=i
goto d
}
Y=int32(*_u8(a,uint32(n)))
if Y==58{o=i
goto d
}
j=i
Z=Y
D:aa=Z&255
if aa==0{goto l
}
if aa!=58{goto E
}
ab=n+j+1
aQ=int32(*_u8(a,uint32(ab)))
if aQ==0{goto l
}
*_i32(a,uint32(X))=j
ac=ab
F:e= *_i32(a,uint32(b)+44)
if ac!=0{goto G
}
H:ao=8565601
if e==ao{goto I
}
if e==0{goto J
}
F=e
G=ao
K:ap=int32(*_u8(a,uint32(F)))
aS=int32(*_u8(a,uint32(G)))
if ap!=aS{goto L
}
aq=1
if ap!=0{F=F+aq
G=G+aq
goto K
}
r=1
g:if r!=0{goto M
}
aV=Fn15442(m,c,e,9844351)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
N:h=3
goto c
C:W=0
aM= *_i32(a,uint32(b)+44)
aN=Fn15420(m,c,W,aM,W)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
h=3
goto c
d:ac=o
goto F
l:o=0
goto d
E:aP=int32(*_u8(a,uint32(j+(n+1))))
j=j+1
Z=aP
goto D
O:aX=Fn15353(m,c,9844351,e+ae+1)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
h=3
goto c
G:ad=9361076
ae= *_i32(a,uint32(b)+32)
af=ae+1
if af==0{goto P
}
ag=int32(*_u8(a,uint32(e)))
if ag==0{goto Q
}
ah=1
C=e+ah
g=ad
D=af-ah
k=ag
R:ai=int32(*_u8(a,uint32(g)))
if k!=ai{p=g
q=k
goto h
}
if ai==0{p=g
q=k
goto h
}
if D==0{p=g
q=k
goto h
}
E=1
aj=g+E
ak=int32(*_u8(a,uint32(C)))
if ak!=0{C=C+E
g=aj
D=D-E
k=ak
goto R
}
p=aj
q=0
h:al=p
am=q
S:aR=int32(*_u8(a,uint32(al)))
an=am-aR
T:if an==0{goto O
}
goto H
P:an=0
goto T
Q:al=ad
am=0
goto S
I:r=1
goto g
J:r=0
goto g
L:r=0
goto g
M:aT=Fn15353(m,c,9844351,0)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
goto N
j:a0= *_i32(a,uint32(O))
a1=Fn1450(m,c,U,a0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if a1!=0{goto U
}
ar=3
V:h=ar
goto c
U:ar=2
goto V
A:Fn11415(m,d)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto k
goto k
}
func Fn1686(m*base.Module,l0 int32,l1 int64,l2 int32){a:=m.M
var N,O,P,b,s,h,t,Q,c,R,u,S,v,f,T,w int32
var x,U,i,e,V,y,W,z,X,Y,Z,aa,ab,ac,ad,ae int32
var af,ag,ah,A,j,B,k,l,g,ai,C,n,D,o,E,d int32
var aj,F,ak,G,al,am,an,ao,ap,aq,ar,as,at,au,av,H int32
var p,I,q,r,aw,ax,ay,J,az int32
var aA,K,L int64
N=m.G0
O=m.G4
if N-O<65536{goto m
}
P=m.G0
b=P-32
m.G0=b
s= *_i32(a,uint32(l0))
h=0
if s==h{c=h
goto c
}
t= *_i32(a,uint32(s))
if t==0{c=h
goto c
}
Q= *_i32(a,uint32(t))
c=Q
c:if l1<0{goto b
}
if c==0{goto b
}
Fn1681(m,b+8,l0,c,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
u= *_i32(a,uint32(b)+8)
if u!=0{l=u
goto d
}
S= *_i32(a,uint32(c)+4)
switch S-9{case 0,4:goto n
default:}
U= *_i32(a,uint32(c)+12)
i=U
o:if i==0{goto b
}
e=i
e:V= *_i32(a,uint32(e)+4)
if V!=1{goto f
}
y=Fn15437(m,e,8549002,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if y!=0{goto p
}
q:ah= *_i32(a,uint32(e)+4)
if ah!=1{goto f
}
A= *_i32(a,uint32(e)+12)
if A!=0{e=A
goto e
}
f:j=e
r:B= *_i32(a,uint32(j)+24)
if B!=0{e=B
goto e
}
k= *_i32(a,uint32(j)+20)
if k==c{goto b
}
if k!=0{j=k
goto r
}
g:J=0
Fn13876(m,J,9479599,J)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
b: *_i32(a,uint32(l2)+8)=1
s:m.G0=b+32
return
m:base.Wasm_trap_unreachable()
for{}
a:return
d:aA= *_i64(a,uint32(b)+16)
if 0<aA{goto t
}
r=l
u:aw= *_i32(a,uint32(l0))
Fn1735(m,r,l2,aw)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn1682(m,l0,r,l1,l2)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto s
n:if c==0{goto h
}
v= *_i32(a,uint32(c)+12)
if v==0{goto h
}
f=v
v:T= *_i32(a,uint32(f)+4)
if T==1{goto w
}
w= *_i32(a,uint32(f)+24)
if w!=0{f=w
goto v
}
h:x=0
x:i=x
goto o
w:x=f
goto x
p:z=Fn449(m,y,b+31)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+16)
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z)+4)
ab=int32(*_u8(a,uint32(aa)+25))
ac=Fn1808(m,Y,z,base.B2i32(ab<<8==256))
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=int32(*_u8(a,uint32(b)+31))
if ae==1{goto y
}
z:if ac!=0{l=e
goto d
}
goto q
y:af= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[af].(func(*base.Module,int32))(m,z)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto z
t:g=l
A:ai= *_i32(a,uint32(g)+4)
if ai==1{goto B
}
C:n=g
D:D= *_i32(a,uint32(n)+24)
if D!=0{E=D
goto i
}
o= *_i32(a,uint32(n)+20)
if o==c{goto b
}
if o!=0{n=o
goto D
}
goto g
E:r=d
goto u
i:d=E
j:aj= *_i32(a,uint32(d)+4)
if aj!=1{goto k
}
F=Fn15437(m,d,8549002,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if F!=0{goto F
}
G:av= *_i32(a,uint32(d)+4)
if av!=1{goto k
}
H= *_i32(a,uint32(d)+12)
if H!=0{d=H
goto j
}
k:p=d
H:I= *_i32(a,uint32(p)+24)
if I!=0{d=I
goto j
}
q= *_i32(a,uint32(p)+20)
if q==c{goto b
}
if q!=0{p=q
goto H
}
goto g
B:C= *_i32(a,uint32(g)+12)
if C!=0{E=C
goto i
}
goto C
I:K= *_i64(a,uint32(b)+16)
L=1
*_i64(a,uint32(b)+16)=K-L
if L<K{g=d
goto A
}
goto E
F:G=Fn449(m,F,b+31)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(l0)+16)
an= *_i32(a,uint32(l0))
ao= *_i32(a,uint32(an)+4)
ap=int32(*_u8(a,uint32(ao)+25))
aq=Fn1808(m,am,G,base.B2i32(ap<<8==256))
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=int32(*_u8(a,uint32(b)+31))
if as==1{goto J
}
l:if aq!=0{goto I
}
goto G
J:at= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[at].(func(*base.Module,int32))(m,G)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
goto l
goto l
}
func Fn2809(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,av,e,aw,D,ax,v,j,ay,az,aA,E,F,aB,G,H int32
var aC,aD,aE,I,c,aF,w,k,aG,aH,aI,J,K,aJ,L,N int32
var aK,aL,aM,O,d,aN,o,p,P,aO,i,aP,aQ,h,aR,x int32
var aS,Q,r,y,aT,R,aU,aV,S,s,T,aW,l,n,U,aX int32
var z,V,W,aY,X,aZ,Y,Z,aa,t,ab,u,ac,ad,ae,af int32
var ag,ah,f,g,ai,aj,ak,al,am,an,ao,ap,a0,A,q,a1 int32
var b,a2,a3,aq,ar,a4,as,a5,a6,a7,at,a8,a9,ba,bb,bc int32
var B,bd,be,bf,bg int32
var au,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq,br,bs int64
C=0
av=m.G0
e=av-32
m.G0=e
aw= *_i32(a,uint32(l0)+28)
if aw!=2{goto i
}
v=1
j=l0+48
ay=Fn2785(m,j,e+28,v,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{goto j
}
w=2
k=l0- -64
aG=Fn2785(m,k,e+24,w,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG!=0{goto k
}
aI= *(*int32)(unsafe.Add(a,_consts[5]))
if aI!=0{o=k
p=w
goto d
}
J=int32(*_u8(a,uint32(k)+8))
if J==10{goto l
}
L=k
N=J
m:switch N&255-2{case 0:goto n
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
default:O=8793884
}
C:d=O
b: *_i32(a,uint32(e))=d
Fn11510(m,2,8752155,e)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
o=k
p=w
d:P=0
Fn11503(m,1,p,P,P,o)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
D:m.G0=e+32
return
k:i= *(*int32)(unsafe.Add(a,_consts[6]))
aP= *_i32(a,uint32(i)+24)
aQ= *_i32(a,uint32(i)+16)
h=Fn11462(m,(aP-int32(uint32(aQ^-1)>>30)&1)<<4- -64)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
au=0
*_i64(a,uint32(h)+8)=au
*_i64(a,uint32(h))=au
x=h+16
Fn13598(m,x,i)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Q=0
*_i32(a,uint32(x)+24)=Q
r= *_i32(a,uint32(i)+24)
if r==Q{goto e
}
y=h+48
aT=int32(*_u8(a,uint32(i)+19))
if aT&2==0{goto g
}
R= *_i32(a,uint32(i)+216)
if R==0{goto g
}
aU= *(*int32)(unsafe.Add(a,_consts[7]))
aV= *_i32(a,uint32(aU+R))
S=aV
E:s= *_i32(a,uint32(S))
T=s+r<<4
aW=int32(*_u8(a,uint32(i)))
if aW!=1{goto F
}
aa=r&3
if aa!=0{goto G
}
ag=y
ah=s
H:if uint32((r-1)&268435455)<3{goto e
}
f=ag
g=ah
I:bj= *_i64(a,uint32(g)+8)
*_i64(a,uint32(f)+8)=bj
bk= *_i64(a,uint32(g))
*_i64(a,uint32(f))=bk
ai=24
bl= *_i64(a,uint32(g+ai))
*_i64(a,uint32(f+ai))=bl
aj=16
bm= *_i64(a,uint32(g+aj))
*_i64(a,uint32(f+aj))=bm
ak=40
bn= *_i64(a,uint32(g+ak))
*_i64(a,uint32(f+ak))=bn
al=32
bo= *_i64(a,uint32(g+al))
*_i64(a,uint32(f+al))=bo
am=48
bp= *_i64(a,uint32(g+am))
*_i64(a,uint32(f+am))=bp
an=56
bq= *_i64(a,uint32(g+an))
*_i64(a,uint32(f+an))=bq
ao= -64
ap=g-ao
if ap!=T{f=f-ao
g=ap
goto I
}
e:Fn14160(m,h)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
A= *_i32(a,uint32(e)+28)
q= *_i32(a,uint32(e)+24)
a1=m.G0
b=a1-32
m.G0=b
a2= *_i32(a,uint32(A))
if a2!=0{goto J
}
K:aq=0
*_i32(a,uint32(b)+28)=aq
*_i64(a,uint32(b)+20)=0
*_i32(a,uint32(b)+12)=aq
*_i64(a,uint32(b)+4)=12884901888
*_i32(a,uint32(b)+16)=b+20
ar=Fn31601(m,b+4,h)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
if ar==0{goto h
}
if ar== -2{goto L
}
f:Fn14151(m)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
i:D=2
Fn11502(m,D,D)
a=m.M
ax=m.ExcPending
if ax==0{o=C
p=C
goto d
}
a:return
j:aA= *(*int32)(unsafe.Add(a,_consts[5]))
if aA!=0{o=j
p=v
goto d
}
E=int32(*_u8(a,uint32(j)+8))
if E==10{goto M
}
G=j
H=E
N:switch H&255-2{case 0:goto O
case 1:goto P
case 2:goto Q
case 3:goto R
case 4:goto S
case 5:goto T
case 6:goto U
case 7:goto V
case 8,9,13,15:goto W
case 10:goto X
case 11:goto Y
case 12:goto Z
case 14:goto aa
case 16:goto ab
case 17:goto ac
default:I=8793884
}
ad:c=I
c: *_i32(a,uint32(e)+16)=c
Fn11510(m,1,8752155,e+16)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
o=j
p=v
goto d
ab:I=8787396
goto ad
P:c=8879606
goto c
O:c=8905609
goto c
W:base.Wasm_trap_unreachable()
for{}
ac:c=8524527
goto c
aa:c=9023364
goto c
Z:c=9017202
goto c
T:c=8423666
goto c
Y:c=8952703
goto c
X:c=8952984
goto c
V:c=8987399
goto c
S:c=8850815
goto c
R:c=8524692
goto c
Q:c=8482294
goto c
U:aC= *_i32(a,uint32(G))
aD= *_i32(a,uint32(aC)+16)
aE= *_i32(a,uint32(aD)+4)
c=aE+20
goto c
M:F= *_i32(a,uint32(j))
aB=int32(*_u8(a,uint32(F)+16))
G=F+8
H=aB
goto N
A:O=8787396
goto C
o:d=8879606
goto b
n:d=8905609
goto b
v:base.Wasm_trap_unreachable()
for{}
B:d=8524527
goto b
z:d=9023364
goto b
y:d=9017202
goto b
s:d=8423666
goto b
x:d=8952703
goto b
w:d=8952984
goto b
u:d=8987399
goto b
r:d=8850815
goto b
q:d=8524692
goto b
p:d=8482294
goto b
t:aK= *_i32(a,uint32(L))
aL= *_i32(a,uint32(aK)+16)
aM= *_i32(a,uint32(aL)+4)
d=aM+20
goto b
l:K= *_i32(a,uint32(k))
aJ=int32(*_u8(a,uint32(K)+16))
L=K+8
N=aJ
goto m
g:S=i+32
goto E
F:l=y
n=s
ae:U=4
aX= *_i32(a,uint32(n+U))
z= *_i32(a,uint32(n))
V=8
W= *_i32(a,uint32(n+V))
*_i32(a,uint32(l+V))=W
*_i32(a,uint32(l+U))=aX
*_i32(a,uint32(l))=z
if W&65280!=0{goto af
}
ag:X=12
aZ= *_i32(a,uint32(n+X))
*_i32(a,uint32(l+X))=aZ
Y=16
Z=n+Y
if Z!=T{l=l+Y
n=Z
goto ae
}
goto e
af:aY= *_i32(a,uint32(z))
*_i32(a,uint32(z))=aY+1
goto ag
G:t=y
ab=aa
u=s
ah:bh= *_i64(a,uint32(u)+8)
*_i64(a,uint32(t)+8)=bh
bi= *_i64(a,uint32(u))
*_i64(a,uint32(t))=bi
ac=16
ad=t+ac
ae=u+ac
af=ab-1
if af!=0{t=ad
ab=af
u=ae
goto ah
}
ag=ad
ah=ae
goto H
L:Fn14149(m,9722699)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
h:m.G0=b+32
goto D
ai:as=Fn31610(m,b+4,8)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
if as!=0{goto aj
}
Fn14191(m,b+4,0,A,q)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
at=b+4
Fn14154(m,at,0,A,at)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
br=int64(*_i32(a,uint32(q)))
bs=int64(*_i32(a,uint32(b)+4))
if 76695843<=br+bs{goto f
}
if q==b+4{goto ak
}
bb=Fn31618(m,b+4,q,h)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
B=bb
al:if B!=0{goto am
}
*_i32(a,uint32(h)+8)=0
Fn31597(m,b+4)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
goto h
J:a3= *_i32(a,uint32(q))
if a3!=0{goto ai
}
goto K
aj:if as!= -2{goto f
}
Fn14149(m,9722699)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
ak:a9=Fn31622(m,b+4,h)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
B=a9
goto al
am:if B!= -2{goto f
}
Fn14149(m,9722699)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
}
func Fn2984(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var y,z,A,d,e,f,B,C,D,E,F,G,H,I,J,K int64
var p,q,r,s,L,g,h,i,t,N,u,O,v,P,w int64
var c,Q,j,x,R,k,b,n,l,o int32
if l1==0{goto a
}
y= *_i64(a,uint32(l0))
*_i64(a,uint32(l0))=y+base.I64_extend_i32_u(l2)
c= *_i32(a,uint32(l0)+72)
if uint32(c+l2)<=31{goto b
}
j=l1+l2
if c!=0{goto c
}
k=l1
d:if uint32(k+32)<=uint32(j){goto e
}
l=k
f:if uint32(j)<=uint32(l){goto a
}
o=j-l
if o!=0{goto g
}
h: *_i32(a,uint32(l0)+72)=o
a:return
b:if l2!=0{goto i
}
j:Q= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=Q+l2
return
i:base.MemoryCopy(m,l0+c+40,l1,l2)
goto j
c:x=32-c
if x!=0{goto k
}
l:R= *_i32(a,uint32(l0)+72)
*_i32(a,uint32(l0)+72)=0
z= *_i64(a,uint32(l0)+8)
A= *_i64(a,uint32(l0)+40)
d= -4417276706812531889
e=31
f= -7046029288634856825
*_i64(a,uint32(l0)+8)=base.I64_rotl(z+A*d,e)*f
B= *_i64(a,uint32(l0)+16)
C= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(l0)+16)=base.I64_rotl(B+C*d,e)*f
D= *_i64(a,uint32(l0)+24)
E= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(l0)+24)=base.I64_rotl(D+E*d,e)*f
F= *_i64(a,uint32(l0)+32)
G= *_i64(a,uint32(l0)+64)
*_i64(a,uint32(l0)+32)=base.I64_rotl(F+G*d,e)*f
k=l1-R+32
goto d
k:base.MemoryCopy(m,l0+40+c,l1,x)
goto l
e:H= *_i64(a,uint32(l0)+32)
I= *_i64(a,uint32(l0)+24)
J= *_i64(a,uint32(l0)+16)
K= *_i64(a,uint32(l0)+8)
b=k
p=H
q=I
r=J
s=K
m:L= *_i64(a,uint32(b))
g= -4417276706812531889
h=31
i= -7046029288634856825
t=base.I64_rotl(L*g+s,h)*i
*_i64(a,uint32(l0)+8)=t
N= *_i64(a,uint32(b+8))
u=base.I64_rotl(N*g+r,h)*i
*_i64(a,uint32(l0)+16)=u
O= *_i64(a,uint32(b+16))
v=base.I64_rotl(O*g+q,h)*i
*_i64(a,uint32(l0)+24)=v
P= *_i64(a,uint32(b+24))
w=base.I64_rotl(P*g+p,h)*i
*_i64(a,uint32(l0)+32)=w
n=b+32
if uint32(n)<=uint32(j-32){b=n
p=w
q=v
r=u
s=t
goto m
}
l=n
goto f
g:base.MemoryCopy(m,l0+40,l,o)
goto h
}
func Fn3420(m*base.Module,l0 int32,l1 int32){a:=m.M
var o,x,y,z,b,A,f,B,C,p,D,E,F,G,H,I int32
var q,J,r,K,d,s,t,L,N,O,e,j,P,k,c,l int32
var Q,h,R,S,T,U,V,g,i,u,W,X,Y,Z,aa,ab int32
var ac,n,v,ad,ae,af,ag int32
var ah,w,ai int64
_=ab
o=0
x=m.G0
y=m.G4
if x-y<65536{goto i
}
z=m.G0
b=z-48
m.G0=b
Fn3096(m,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
f=0
*_i32(a,uint32(b)+44)=f
*_i64(a,uint32(b)+32)=16
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+24)=f
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+16)=f
B=int32(*_u8(a,uint32(l0)+24))
C= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+44
if B==8{goto j
}
p=f
k:D=Fn11539(m,C,p,8784306,b)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
ah= *_i64(a,uint32(b)+32)
w=ah-4
if 44<uint64(w){goto d
}
switch base.I32_wrap_i64(w)-1{case 0,1,2,4,5,6,7,8,9,10,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,28,29,30,31,32,33,34,35,36,37,38,39,40,41,42:goto d
default:}
G= *_i32(a,uint32(b)+44)
H= *_i32(a,uint32(b)+28)
Fn3088(m,b+24,b+20,G,H,b+16)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q= *_i32(a,uint32(b)+16)
if 0<q{goto l
}
d= *_i32(a,uint32(b)+20)
s= *_i32(a,uint32(b)+24)
ai= *_i64(a,uint32(b)+32)
t=Fn3419(m,ai,b+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *_i32(a,uint32(b)+16)
if N<=0{goto m
}
v=1
n:ad= *_i32(a,uint32(b)+24)
Fn11415(m,ad)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(b)+16)
if 0<af{goto o
}
if v==0{goto p
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+48
return
i:base.Wasm_trap_unreachable()
for{}
a:return
j:p=l0+16
goto k
d:Fn11511(m,2,8772877,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
l: *(*int32)(unsafe.Add(a,_consts[8]))=q
Fn3097(m,0,9488813)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r= *_i32(a,uint32(b)+24)
if r!=0{goto q
}
r: *_i32(a,uint32(l1)+8)=2
goto b
q:Fn11415(m,r)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto r
m:O=m.G0
e=O-80
m.G0=e
j=b+16
P= *_i32(a,uint32(j))
if 0<P{n=o
goto e
}
if-1<=d{goto s
}
t: *_i32(a,uint32(j))=1
n=o
e:m.G0=e+80
v=base.B2i32(n==0)
goto n
u: *_i32(a,uint32(e)+12)=s
c=e+16
l=int32(uint32(d)>>31)
Q=8
*_u16(a,uint32(c)+4)=uint16(Q)
*_i32(a,uint32(c))=26254004
h= *_i32(a,uint32(e+12))
if h==0{goto v
}
if d< -1{goto c
}
if base.B2i32(l==0)&base.B2i32(d== -1)!=0{goto c
}
if l==0{goto f
}
if d== -1{goto f
}
S=int32(*_u16(a,uint32(h+d<<1)))
if S!=0{goto c
}
g=d
i=8
g:if g<=1023{goto w
}
*_i32(a,uint32(c)+8)=g
u=i| -32
x: *_i32(a,uint32(c)+16)=h
*_u16(a,uint32(c)+4)=uint16(u)
*_i32(a,uint32(c)+12)=g+base.B2i32(l!=0)
h:W= *_i32(a,uint32(e)+12)
*_i32(a,uint32(e)+8)=W
X= *_i32(a,uint32(t))
Y= *_i32(a,uint32(X)+44)
Z=m.T0[Y].(func(*base.Module,int32,int32,int32)int32)(m,t,c,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=Fn35521(m,c)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
n=Z
goto e
s:k=0
if base.B2i32(s==k)&base.B2i32(d!=k)==k{goto u
}
goto t
v:R=2
*_u16(a,uint32(c)+4)=uint16(R)
goto h
f:if d!= -1{g=d
i=8
goto g
}
U=Fn35766(m,h)
a=m.M
V=int32(*_u16(a,uint32(c)+4))
g=U
i=V
goto g
c:T=1
*_u16(a,uint32(c)+4)=uint16(T)
*_i64(a,uint32(c)+12)=0
goto h
w:u=i&31|g<<5
goto x
o:Fn3097(m,0,9464341)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
p: *_i32(a,uint32(l1)+8)=3
goto b
}
func Fn4393(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var U,V,W,X,Y,v,w,Z,aa,ab,x,h,b,y,z,A int32
var i,j,k,l,n,e,f,B,C,o,p,D,q,ac,E,ad int32
var g,F,ae,r,G,H,af,I,J,ag,c,K,L,N,s,ah int32
var O,t,P,ai,u,Q,aj,R,S,T,d,ak int32
var al,am,an,ao int64
_=ab
U=m.G0
V=m.G4
if U-V<65536{goto d
}
W=m.G0
m.G0=W-32
Fn13408(m,l1,l0)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[9]))
*(*int32)(unsafe.Add(a,_consts[10]))=Y
al= *(*int64)(unsafe.Add(a,_consts[11]))
*(*int64)(unsafe.Add(a,_consts[12]))=al
am= *(*int64)(unsafe.Add(a,_consts[13]))
*(*int64)(unsafe.Add(a,_consts[14]))=am
an= *(*int64)(unsafe.Add(a,_consts[15]))
*(*int64)(unsafe.Add(a,_consts[16]))=an
ao= *(*int64)(unsafe.Add(a,_consts[17]))
*(*int64)(unsafe.Add(a,_consts[18]))=ao
v= *(*int32)(unsafe.Add(a,_consts[19]))
if v!=0{goto e
}
f:b= *(*int32)(unsafe.Add(a,_consts[20]))
if b!=0{goto g
}
h: *(*int32)(unsafe.Add(a,_consts[20]))=0
J= *(*int32)(unsafe.Add(a,_consts[21]))
if J!=0{goto i
}
j:S= *(*int32)(unsafe.Add(a,_consts[22]))
if S<=0{goto b
}
T=S<<3
if T==0{goto b
}
base.MemoryFill(m,int32(28253072),int32(0),T)
b:d=0
*(*uint8)(unsafe.Add(a,_consts[23]))=uint8(d)
*(*int32)(unsafe.Add(a,_consts[22]))=d
*(*uint8)(unsafe.Add(a,_consts[24]))=uint8(d)
*(*int32)(unsafe.Add(a,_consts[25]))=d
ak=m.G0
m.G0=ak+32
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:w=v
k:Z= *_i32(a,uint32(w)+4)
m.T0[Z].(func(*base.Module))(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab=28253036
x= *(*int32)(unsafe.Add(a,_consts[19]))
h= *_i32(a,uint32(x))
*(*int32)(unsafe.Add(a,_consts[19]))=h
Fn38023(m,x)
a=m.M
if h!=0{w=h
goto k
}
goto f
g:y= *_i32(a,uint32(b)+8)
if y!=0{goto l
}
m:Fn38023(m,b)
a=m.M
goto h
l:z= *_i32(a,uint32(b))
if 0<z{goto n
}
I=y
o:Fn38023(m,I)
a=m.M
goto m
n:A=z
i=0
j=40
k=24
p:l= *_i32(a,uint32(b)+8)
n=l+i*76
e= *_i32(a,uint32(n)+20)
if 0<e{goto q
}
r=A
r:G=76
H=i+1
if H<r{A=r
i=H
j=j+G
k=k+G
goto p
}
af= *_i32(a,uint32(b)+8)
I=af
goto o
q:f= *_i32(a,uint32(n)+16)
B=2
C=3
o=l+(k+f<<(uint(B)%32)-e<<(uint(B)%32))
p=l+(j+f<<(uint(C)%32)-e<<(uint(C)%32))
D=f-e
q=f
s:ac= *_i32(a,uint32(o))
if ac!=4{g=q
goto c
}
E= *_i32(a,uint32(p))
if E==0{g=q
goto c
}
Fn38023(m,E)
a=m.M
ad= *_i32(a,uint32(n)+16)
g=ad
c:F=D+1
if F<g{o=o+4
p=p+8
D=F
q=g
goto s
}
ae= *_i32(a,uint32(b))
r=ae
goto r
i:Fn36273(m,J,23157,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c= *(*int32)(unsafe.Add(a,_consts[21]))
K=0
L= *_i32(a,uint32(c)+4)
if K<L{goto t
}
u:aj= *_i32(a,uint32(c)+12)
Fn38023(m,aj)
a=m.M
Fn38023(m,c)
a=m.M
R=0
*(*int32)(unsafe.Add(a,_consts[26]))=R
*(*int32)(unsafe.Add(a,_consts[21]))=R
goto j
t:N=L
s=K
v:ah= *_i32(a,uint32(c)+12)
O= *_i32(a,uint32(ah+s<<2))
if O!=0{goto w
}
u=N
x:Q=s+1
if Q<u{N=u
s=Q
goto v
}
goto u
w:t=O
y:P= *_i32(a,uint32(t)+12)
Fn38023(m,t)
a=m.M
if P!=0{t=P
goto y
}
ai= *_i32(a,uint32(c)+4)
u=ai
goto x
}
func Fn4567(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{d:=m.M
var k,q,l,h,i,n,f,r,v,e,s,w,x,b,o,t int32
var u,a,c,p,j,g int32
k= *(*int32)(unsafe.Add(d,uint32(l0)))
q= *(*int32)(unsafe.Add(d,uint32(l1)))
l=k+q
if q==0{goto f
}
if l3==0{goto g
}
h=l2
i=k
h:n=i+1
f=int32(*(*uint8)(unsafe.Add(d,uint32(i))))
r=base.I32_extend8_s(f)
if 0<=r{goto i
}
if uint32((r+95)&255)<=62{goto j
}
if l==n{goto k
}
v=int32(*(*uint8)(unsafe.Add(d,uint32(i)+1)))
e=i+2
s=1
w=int32(*(*uint16)(unsafe.Add(d,uint32(v<<(uint(s)%32))+uint32(_consts[27]))))
x=int32(*(*uint16)(unsafe.Add(d,uint32(f<<(uint(s)%32))+uint32(_consts[28]))))
b=w+x
if uint32(b)<=137{goto l
}
if uint32(b-1128)<=93{o=b<<1+22654304
goto c
}
if 7807<uint32(b){goto m
}
d:o=b<<1+22573120
c:t=int32(*(*uint16)(unsafe.Add(d,uint32(o))))
if t!=0{a=e
c=t
goto a
}
n:u= -1
if uint32(f-253)<3{goto e
}
if f==160{goto e
}
if f!=128{a=e
c=u
goto a
}
e:a=n
c=u
a: *(*int32)(unsafe.Add(d,uint32(h)))=c
p=h+4
if uint32(l)<=uint32(a){j=p
g=a
goto b
}
if uint32(p)<uint32(l2+l3<<2){h=p
i=a
goto h
}
j=p
g=a
b: *(*int32)(unsafe.Add(d,uint32(l0)))=g
*(*int32)(unsafe.Add(d,uint32(l1)))=l-g
return(j-l2)>>2
f:j=l2
g=k
goto b
g:j=l2
g=k
goto b
i:a=n
c=f
goto a
j:a=n
c=f+65216
goto a
k: *(*int32)(unsafe.Add(d,uint32(h)))= -1
j=h+4
g=l
goto b
o:if 1880<=uint32(b-8836){goto n
}
a=e
c=b+48508
goto a
m:if uint32(b-8272)<=375{o=b<<1+22640544
goto c
}
if 387<uint32(b-10716){goto o
}
o=b<<1+22636408
goto c
l:switch b-31{case 0:a=e
c=65340
goto a
case 1:goto p
case 2:goto q
case 3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,31,32,33,34,35,36,37,38,39,40,41,42,43,44,45,46,47,48:goto d
case 29:goto r
case 49:goto s
case 50:goto t
default:}
if b!=137{goto d
}
a=e
c=65506
goto a
t:a=e
c=65505
goto a
s:a=e
c=65504
goto a
r:a=e
c=65293
goto a
q:a=e
c=8741
goto a
p:a=e
c=65374
goto a
}
func Fn4624(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,q,r,b,s,t,u,v,i,w,x,y,z,j,g,h int32
var k,l,d,A,B,C,D,n,E,F,G,H,I,J,K,L int32
var o,N,O,P,Q,R,c,e,f,S int32
p=m.G0
q=m.G4
if p-q<65536{goto l
}
r=m.G0
m.G0=r-32
b= *_i32(a,uint32(l1)+28)
switch b&15-1{case 0:goto m
case 1:goto n
default:}
if l0==126{c=b+2
goto a
}
if b==16{goto o
}
if 127<uint32(l0){goto g
}
if b!=0{goto g
}
s= *_i32(a,uint32(l1)+24)
t= *_i32(a,uint32(l1)+16)
u=m.T0[t].(func(*base.Module,int32,int32)int32)(m,l0,s)
a=m.M
v=m.ExcPending
if v!=0{goto b
}
if 0<=u{goto c
}
f= -1
h:S=m.G0
m.G0=S+32
return f
l:base.Wasm_trap_unreachable()
for{}
d:f=e
goto h
c:e=0
goto d
a: *_i32(a,uint32(l1)+28)=c
goto c
n:if l0!=125{goto j
}
if b!=18{goto j
}
c=0
goto a
m: *_i32(a,uint32(l1)+28)=b& -16
if 93<uint32(l0-33){goto k
}
j= *_i32(a,uint32(l1)+32)
if 93<uint32(j-33){goto k
}
g=l0+j*192
switch g-6372{case 0:d=12539
goto e
default:case 6:goto p
case 8:goto q
}
h=g-192
if h&32736==7200{goto f
}
if uint32(h-6368)<11{goto f
}
k=g-128
if k==6499{goto f
}
if uint32(h-7547)<10{goto f
}
l=int32(*_u16(a,uint32(k<<1)+uint32(_consts[29])))
if l!=0{d=l
goto e
}
f:d= -1
e:A= *_i32(a,uint32(l1)+24)
B= *_i32(a,uint32(l1)+16)
C=m.T0[B].(func(*base.Module,int32,int32)int32)(m,d,A)
a=m.M
D=m.ExcPending
if D!=0{goto b
}
if 0<=C{goto c
}
f= -1
goto h
g:i= -1
w= *_i32(a,uint32(l1)+24)
x= *_i32(a,uint32(l1)+16)
y=m.T0[x].(func(*base.Module,int32,int32)int32)(m,i,w)
a=m.M
z=m.ExcPending
if z!=0{goto b
}
if 0<=y{goto c
}
e=i
goto d
o:if base.B2i32(71<uint32(l0-48))&base.B2i32(9<=uint32(l0-33))!=0{goto g
}
*_i32(a,uint32(l1)+32)=l0
c=17
goto a
b:return 0
k:n= -1
E= *_i32(a,uint32(l1)+24)
F= *_i32(a,uint32(l1)+16)
G=m.T0[F].(func(*base.Module,int32,int32)int32)(m,n,E)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
if 0<=G{goto c
}
e=n
goto d
q:d=8741
goto e
p:d=8213
goto e
j:switch l0-123{case 0:goto r
case 1,2:goto i
case 3:goto s
default:}
if l0==10{goto t
}
i: *_i32(a,uint32(l1)+28)=b-2
o= -1
N= *_i32(a,uint32(l1)+24)
O= *_i32(a,uint32(l1)+16)
P=m.T0[O].(func(*base.Module,int32,int32)int32)(m,o,N)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if 0<=P{goto c
}
e=o
goto d
t:c=b-2
goto a
u:R= *_i32(a,uint32(l1)+28)
c=R-2
goto a
s:if b!=2{goto i
}
I= *_i32(a,uint32(l1)+24)
J= *_i32(a,uint32(l1)+16)
K=m.T0[J].(func(*base.Module,int32,int32)int32)(m,126,I)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if 0<=K{goto u
}
f= -1
goto h
r:if b!=2{goto i
}
c=16
goto a
}
func Fn6071(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9170604,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6586(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4580
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6087(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9206186,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6088(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9276527,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6089(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9263302,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6091(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9267497,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6113(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6390(m,l0,b,9238221,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6544(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4594
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6115(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6390(m,l0,b,9238201,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6544(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4594
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6131(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6420(m,l0,b,9234432,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6534(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4596
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6135(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9231148,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6497(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4584
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6137(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9295292,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6138(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9248589,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6497(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4584
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6139(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9295316,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6140(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9285715,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6497(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4584
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6141(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6440(m,l0,l1,b,9295354,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6142(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6422(m,l0,b,9184345,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6508(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4582
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6143(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6422(m,l0,b,9240864,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6508(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4582
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6158(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9289713,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6531(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4577
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6159(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9289711,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6531(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4577
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6160(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9289686,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6165(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9288005,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6180(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6366(m,l0,b,9305456,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6533(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4602
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6181(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6366(m,l0,b,9295373,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6507(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4575
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6182(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6366(m,l0,b,9305470,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6533(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4602
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6183(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6366(m,l0,b,9295644,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6533(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4602
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6255(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9285059,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6531(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4577
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6286(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9299296,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6496(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4591
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6287(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,c,G,H,b,I,J,K,L,N,O,P,Q,d,h,R int32
var s,S,t,T,U,V,l,u,W,X,Y,Z,v,aa,ab,ac int32
var i,ad,w,x,n,e,o,g,y,p,z,A,j,k,B,C int32
var ae,af,ag,q,ah,ai,f,aj,ak,D,al,r,am,E,an int32
_,_=J,ab
F=m.G0
c=F-16
m.G0=c
*_i32(a,uint32(c)+8)=0
G=int32(*_u8(a,uint32(l0)+24))
if G==8{goto f
}
g:I= *(*int32)(unsafe.Add(a,_consts[30]))
J=Fn11970(m,I,8421528,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
h: *_i32(a,uint32(l1)+8)=2
b:m.G0=c+16
return
i:P=Fn6349(m,l0,l1,b,9301970,c,c+4,0,c+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if P== -1{goto j
}
d= *_i32(a,uint32(c)+4)
h= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(b)+148))
if R&2!=0{goto k
}
W=Fn6489(m,b,h,d)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if 0<=W{goto d
}
Fn11415(m,h)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:L=Fn6590(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<=L{goto i
}
Fn6055(m,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto h
f:H= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(H-8))
if b!=0{goto l
}
goto g
a:return
j: *_i32(a,uint32(l1)+8)=2
goto b
d:Fn11415(m,h)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
v=int32(*_u16(a,uint32(b)+148))
if v==0{goto m
}
if v&2!=0{goto e
}
i=Fn6501(m,b,c+12)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if i!=0{goto n
}
o: *_i32(a,uint32(l1)+8)=2
goto b
k:s= *_i32(a,uint32(b)+164)
if s!=0{goto p
}
q:Fn13748(m,b+164,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *_i32(a,uint32(b)+164)
V= *_i32(a,uint32(b)+168)
l=V
u=U
r:if d!=0{goto s
}
t: *_i32(a,uint32(b)+168)=d+l
goto d
p:S= *_i32(a,uint32(b)+172)
t= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(S-t){l=t
u=s
goto r
}
goto q
s:base.MemoryCopy(m,l+u,h,d)
goto t
m:aa= *_i32(a,uint32(c)+8)
ab=Fn6508(m,l0,l1,b,0,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
e:ag= *_i32(a,uint32(c)+8)
q=Fn6595(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(q)+8)=ag
*_i32(a,uint32(q))=4582
ai=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(q)+4)=uint8(ai)
f= *_i32(a,uint32(l0)+16)
aj=int32(*_u8(a,uint32(l0)+24))
if aj!=10{goto u
}
r= *_i32(a,uint32(f)+8)
am= *_i32(a,uint32(f)+12)
E= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=E
*_i32(a,uint32(l1)+4)=am
*_i32(a,uint32(l1))=r
if E&65280==0{goto b
}
an= *_i32(a,uint32(r))
*_i32(a,uint32(r))=an+1
goto b
n:w=9314852
x=int32(*_u8(a,uint32(i)))
if x==0{goto v
}
n=i+1
e=w
o=6
g=x
w:y=int32(*_u8(a,uint32(e)))
if g!=y{j=e
k=g
goto c
}
if y==0{j=e
k=g
goto c
}
if o==0{j=e
k=g
goto c
}
p=1
z=e+p
A=int32(*_u8(a,uint32(n)))
if A!=0{n=n+p
e=z
o=o-p
g=A
goto w
}
j=z
k=0
c:B=j
C=k
x:ae=int32(*_u8(a,uint32(B)))
Fn11415(m,i)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if C-ae==0{goto e
}
goto o
v:B=w
C=0
goto x
u:ak= *_i32(a,uint32(l0)+20)
D= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=D
*_i32(a,uint32(l1)+4)=ak
*_i32(a,uint32(l1))=f
if D&65280==0{goto b
}
al= *_i32(a,uint32(f))
*_i32(a,uint32(f))=al+1
goto b
}
func Fn6379(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{b:=m.M
var v,a,f,i,w,j,x,y,g,c,k,l,n,h,d,o int32
var p,q,r,z,s,t,A,B,C,D,u,e int32
var E,F int64
v=m.G0
a=v-160
m.G0=a
f= *(*int32)(unsafe.Add(b,uint32(l0)+28))
switch f-3{case 0,2:goto e
default:}
i=0
Fn10898(m,i,2,8537205,i)
b=m.M
w=m.ExcPending
if w!=0{goto a
}
e= -1
b:m.G0=a+160
return e
e: *(*int32)(unsafe.Add(b,uint32(a+108)))=a+120
*(*int32)(unsafe.Add(b,uint32(a+104)))=a+128
*(*int32)(unsafe.Add(b,uint32(a+100)))=a+136
*(*int32)(unsafe.Add(b,uint32(a+96)))=a+148
*(*int32)(unsafe.Add(b,uint32(a)+92))=a+140
*(*int32)(unsafe.Add(b,uint32(a)+88))=a+152
*(*int32)(unsafe.Add(b,uint32(a)+84))=a+144
*(*int32)(unsafe.Add(b,uint32(a)+80))=a+156
j= -1
x=Fn11538(m,f,8792678,a+80)
b=m.M
y=m.ExcPending
if y!=0{goto a
}
if x== -1{e=j
goto b
}
g= *(*int32)(unsafe.Add(b,uint32(a)+152))
c= *(*int32)(unsafe.Add(b,uint32(a)+140))
if 1<uint32(c){goto f
}
if c!=1{goto c
}
k=43
l=45
g:n=int32(*(*uint8)(unsafe.Add(b,uint32(g))))
if base.B2i32(k!=n)&base.B2i32(n!=l)!=0{goto c
}
h= *(*int32)(unsafe.Add(b,uint32(a)+148))
d= *(*int32)(unsafe.Add(b,uint32(a)+136))
if 1<uint32(d){goto h
}
if d!=1{goto c
}
o=45
p=43
i:q=int32(*(*uint8)(unsafe.Add(b,uint32(h))))
if p==q{goto d
}
if q==o{goto d
}
c:r=0
Fn10898(m,r,2,9580834,r)
b=m.M
z=m.ExcPending
if z==0{e=j
goto b
}
a:return 0
d:s= *(*int32)(unsafe.Add(b,uint32(a)+144))
t= *(*int32)(unsafe.Add(b,uint32(a)+156))
if f==3{goto j
}
*(*int32)(unsafe.Add(b,uint32(a+48)))=h
*(*int32)(unsafe.Add(b,uint32(a+52)))=d
*(*int32)(unsafe.Add(b,uint32(a+56)))=9193385
*(*int32)(unsafe.Add(b,uint32(a+60)))=5
E= *(*int64)(unsafe.Add(b,uint32(a)+128))
*(*int64)(unsafe.Add(b,uint32(a- -64)))=E
F= *(*int64)(unsafe.Add(b,uint32(a)+120))
*(*int64)(unsafe.Add(b,uint32(a+72)))=F
*(*int32)(unsafe.Add(b,uint32(a)+32))=t
*(*int32)(unsafe.Add(b,uint32(a)+36))=s
*(*int32)(unsafe.Add(b,uint32(a)+40))=g
*(*int32)(unsafe.Add(b,uint32(a)+44))=c
C=Fn6514(m,l1,l5,l3,l2,8794233,a+32)
b=m.M
D=m.ExcPending
if D!=0{goto a
}
u=C
k: *(*int32)(unsafe.Add(b,uint32(l4)))=u
e=0
goto b
f:k=91
l=40
goto g
h:o=40
p=91
goto i
j: *(*int32)(unsafe.Add(b,uint32(a+20)))=d
*(*int32)(unsafe.Add(b,uint32(a+16)))=h
*(*int32)(unsafe.Add(b,uint32(a)+12))=c
*(*int32)(unsafe.Add(b,uint32(a)+8))=g
*(*int32)(unsafe.Add(b,uint32(a)+4))=s
*(*int32)(unsafe.Add(b,uint32(a)))=t
A=Fn6514(m,l1,l5,l3,l2,8543748,a)
b=m.M
B=m.ExcPending
if B!=0{goto a
}
u=A
goto k
}
func Fn7401(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var h,s,b,i,e,j,t,u,v,k,l,d,n,w,x,c int32
var y,z,A,B,C,D,E,F,G,H,I,J,K,L,N,O int32
var P,Q,R,S,o,p,f,q,r,T,g,U,V int32
var W int64
_,_=u,w
h=0
s=m.G0
b=s-192
m.G0=b
i= -1
e=h
j=h
c:if i!=1{goto d
}
d=e
n=j
e:if n==0{goto f
}
g: *(*int32)(unsafe.Add(a,_consts[31]))=d
c=d
h: *_i32(a,uint32(b)+188)=c
Fn7351(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*(*uint8)(unsafe.Add(a,_consts[32])))
if z!=0{goto i
}
j:B=int32(*(*uint8)(unsafe.Add(a,_consts[33])))
if B!=0{goto k
}
l:D=int32(*(*uint8)(unsafe.Add(a,_consts[34])))
if D!=0{goto m
}
n:F=int32(*(*uint8)(unsafe.Add(a,_consts[35])))
if F!=0{goto o
}
p:H=int32(*(*uint8)(unsafe.Add(a,_consts[36])))
if H!=0{goto q
}
r:J=int32(*(*uint8)(unsafe.Add(a,_consts[37])))
if J!=0{goto s
}
t:L=int32(*(*uint8)(unsafe.Add(a,_consts[38])))
if L!=0{goto u
}
v:O=int32(*(*uint8)(unsafe.Add(a,_consts[39])))
if O!=0{goto w
}
x:Q=int32(*(*uint8)(unsafe.Add(a,_consts[40])))
if Q==0{goto y
}
*_i32(a,uint32(b)+188)=c
Fn13803(m,27997176)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=0
y:m.G0=b+192
return 0
a:S=int32(m.ExcTag)
W=int64(m.ExcVals[0])
m.ExcPending=0
if S==0{goto z
}
m.ExcPending=1
A:return 0
d:t= *(*int32)(unsafe.Add(a,_consts[41]))
if t!=2{c=e
goto h
}
u=28089328
v= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[31]))=b+16
k=b+16
l=b+12
if l!=0{*_i32(a,uint32(k)+4)=1
*_i32(a,uint32(k))=l
d=v
n=0
goto e
}
base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(b)+188)=d
w=Fn7371(m)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
goto g
i: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997048)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[32]))=0
goto j
k: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997064)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=0
goto l
m: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997080)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[34]))=0
goto n
o: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997096)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=0
goto p
q: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997112)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[36]))=0
goto r
s: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997128)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[37]))=0
goto t
u: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997144)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[38]))=0
goto v
w: *_i32(a,uint32(b)+188)=c
Fn13803(m,27997160)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[39]))=0
goto x
z:o=int32(W)
m.G0=b
p= *_i32(a,uint32(o+4))
f= *_i32(a,uint32(o))
q=b+12
r= *_i32(a,uint32(f)+4)
if r==0{goto b
}
if q==0{goto b
}
T= *_i32(a,uint32(f))
if T==q{goto B
}
g=0
C:if g!=0{goto D
}
Fn14365(m,f,p)
a=m.M
V=m.ExcPending
if V!=0{goto A
}
base.Wasm_trap_unreachable()
for{}
b:base.Wasm_trap_unreachable()
for{}
B:g=r
goto C
D:U= *_i32(a,uint32(b)+188)
i=g
e=U
j=p
goto c
}
func Fn7925(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,y,z,A,B,C,d,D,E int32
var F,c,G,h,i,j,H,I,J,g,k,K,L,N,e,O int32
var P,Q,R,S,l,T int32
var n,f,o,p,q int64
_,_=E,R
r=m.G0
b=r-80
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
t=Fn11538(m,s,8543680,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto d
}
x= *_i32(a,uint32(b)+44)
if x!=16{goto e
}
A= *_i32(a,uint32(b)+40)
if A!=16{goto f
}
d= *_i32(a,uint32(b)+48)
if uint32(d)<=31{goto g
}
if 4294967271<=uint32(d){goto h
}
c=Fn11462(m,(d+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
i=b+56
j= *_i32(a,uint32(b)+72)
H= *_i32(a,uint32(b)+76)
n=int64(*_u32(a,uint32(b)+52))
I= *_i32(a,uint32(b)+68)
J= *_i32(a,uint32(b)+64)
g= -1
f=int64(*_u32(a,uint32(b)+48))
if uint64(f)<32{e=g
goto c
}
o=f-32
if 4294967263<uint64(o){e=g
goto c
}
if 4294967263<uint64(n){e=g
goto c
}
k=32
K= *(*int32)(unsafe.Add(a,_consts[42]))
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,h,j,base.I32_wrap_i64(o),j+base.I32_wrap_i64(f)-k,k,H,base.I32_wrap_i64(n),I,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
c:if i!=0{goto i
}
j:if e!=0{goto k
}
q= *_i64(a,uint32(b)+56)
if uint64(base.I64_extend_i32_u(d))<uint64(q){goto l
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
l=base.I32_wrap_i64(q)
*_i32(a,uint32(c)+16)=l
T=0
*_u8(a,uint32(l+h))=uint8(T)
b:m.G0=b+80
return
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[5]))
Fn7880(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:y= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,y,3,8840529,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:B= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,B,4,8837995,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:D= *(*int32)(unsafe.Add(a,_consts[43]))
E=Fn11970(m,D,8435638,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:if e!=0{goto m
}
p=f-32
n: *_i64(a,uint32(i))=p
goto j
m:p=0
goto n
k:Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[43]))
R=Fn11970(m,Q,8435638,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
goto b
}
func Fn7927(m*base.Module,l0 int32,l1 int32){a:=m.M
var r,b,s,t,u,v,w,x,y,z,A,B,C,d,D,E int32
var F,c,G,h,i,j,H,I,J,g,k,K,L,N,e,O int32
var P,Q,R,S,l,T int32
var n,f,o,p,q int64
_,_=E,R
r=m.G0
b=r-80
m.G0=b
s= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b+28))=b+40
*_i32(a,uint32(b+24))=b- -64
*_i32(a,uint32(b+20))=b+44
*_i32(a,uint32(b+16))=b+68
*_i32(a,uint32(b)+12)=b+52
*_i32(a,uint32(b)+8)=b+76
*_i32(a,uint32(b)+4)=b+48
*_i32(a,uint32(b))=b+72
t=Fn11538(m,s,8543680,b)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
if t== -1{goto d
}
x= *_i32(a,uint32(b)+44)
if x!=32{goto e
}
A= *_i32(a,uint32(b)+40)
if A!=32{goto f
}
d= *_i32(a,uint32(b)+48)
if uint32(d)<=31{goto g
}
if 4294967271<=uint32(d){goto h
}
c=Fn11462(m,(d+28)&-8)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
*_i32(a,uint32(c)+16)=d
*_i64(a,uint32(c)+8)=0
*_i64(a,uint32(c))=94489280513
h=c+20
i=b+56
j= *_i32(a,uint32(b)+72)
H= *_i32(a,uint32(b)+76)
n=int64(*_u32(a,uint32(b)+52))
I= *_i32(a,uint32(b)+68)
J= *_i32(a,uint32(b)+64)
g= -1
f=int64(*_u32(a,uint32(b)+48))
if uint64(f)<32{e=g
goto c
}
o=f-32
if 4294967263<uint64(o){e=g
goto c
}
if 4294967263<uint64(n){e=g
goto c
}
k=32
K= *(*int32)(unsafe.Add(a,_consts[44]))
L=m.T0[K].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,h,j,base.I32_wrap_i64(o),j+base.I32_wrap_i64(f)-k,k,H,base.I32_wrap_i64(n),I,J)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
e=L
c:if i!=0{goto i
}
j:if e!=0{goto k
}
q= *_i64(a,uint32(b)+56)
if uint64(base.I64_extend_i32_u(d))<uint64(q){goto l
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=c
l=base.I32_wrap_i64(q)
*_i32(a,uint32(c)+16)=l
T=0
*_u8(a,uint32(l+h))=uint8(T)
b:m.G0=b+80
return
a:return
d:v= *(*int32)(unsafe.Add(a,_consts[5]))
Fn7880(m,v)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
goto b
e:y= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,y,3,8840728,0)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
goto b
f:B= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,B,4,8838389,0)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
goto b
g: *_i32(a,uint32(l1)+8)=2
goto b
h:D= *(*int32)(unsafe.Add(a,_consts[43]))
E=Fn11970(m,D,8435638,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto b
i:if e!=0{goto m
}
p=f-32
n: *_i64(a,uint32(i))=p
goto j
m:p=0
goto n
k:Fn11415(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
l:Fn11415(m,c)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *(*int32)(unsafe.Add(a,_consts[43]))
R=Fn11970(m,Q,8435638,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
goto b
}
func Fn8005(m*base.Module,l0 int32,l1 int32){a:=m.M
var bM,c,bN,bO,bP,bQ,bR,bS,bT,bU,w,aw,g,bV,bW,b int32
var ax,x,bX,d,Y,f,y,bY,bZ,b0,b1,ay,Z,z,b2,b3 int32
var b4,b5,az,aa,A,b6,b7,b8,b9,aA,ab,aB,e,aC,ca,cb int32
var aD,cc,cd,ce,ac,aE,cf,aF,ad,B,cg,aG,ae,C,aH,aI int32
var ch,af,aJ,aK,aL,D,ci,aM,aN,ag,aO,cj,aP,ah,E,ck int32
var aQ,ai,F,aR,aS,cl,aj,aT,aU,aV,G,cm,aW,aX,ak,aY int32
var cn,aZ,al,H,co,a0,am,I,a1,a2,cp,an,a3,a4,a5,J int32
var cq,a6,a7,ao,a8,cr,a9,ap,K,cs,ba,aq,L,bb,bc,ct int32
var ar,bd,be,bf,N,cu,bg,bh,as,bi,cv,bj,at,O,cw,bk int32
var au,P,bl,bm,cx,av,bn,bo,bp,Q,cy,bq,br,i,cz,h int32
var cA,bs,bt,bu,bv,bw,cB,R,bx,cC,cD,by,cE,cF,bz,bA int32
var cG,cH,cI,q,j,cJ,S,cK,cL,cM,bB,cN,r,k,cO,T int32
var cP,cQ,cR,bC,bD,bE,cS,s,l,cT,U,cU,cV,cW,bF,bG int32
var cX,t,n,cY,V,cZ,c0,c1,bH,bI,c2,u,o,c3,W,c4 int32
var c5,c6,bJ,c7,c8,c9,da,db,dc,dd,bK,de,v,p,df,X int32
var dg,dh,di,bL int32
var dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int64
_,_=ca,c8
bM=m.G0
c=bM-1168
m.G0=c
bN= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(c)+4)=c+8
*_i32(a,uint32(c))=c+12
bO=Fn11538(m,bN,8635180,c)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
if bO== -1{goto d
}
bS= *_i32(a,uint32(c)+8)
if bS!=1216{goto e
}
w= *_i32(a,uint32(c)+12)
aw=m.G0
g=aw+ -64
m.G0=g
Fn37028(m,g,64)
a=m.M
bV=m.ExcPending
if bV!=0{goto b
}
bW=m.G0
b=bW-1440
m.G0=b
ax= -1
x=b- -64
bX=m.G0
d=bX-1664
m.G0=d
Fn36937(m,d+128,w)
a=m.M
Y=0
f:f= -1
y=d+128+Y
bY=int32(*_u16(a,uint32(y)))
if 3328<uint32(bY){e=f
goto a
}
bZ=int32(*_u16(a,uint32(y+2)))
if 3328<uint32(bZ){e=f
goto a
}
b0=int32(*_u16(a,uint32(y+4)))
if 3328<uint32(b0){e=f
goto a
}
b1=int32(*_u16(a,uint32(y+6)))
if 3328<uint32(b1){e=f
goto a
}
ay=Y+8
if ay!=512{Y=ay
goto f
}
Z=0
g:z=d+128+Z
b2=int32(*_u16(a,uint32(z+512)))
if 3328<uint32(b2){e=f
goto a
}
b3=int32(*_u16(a,uint32(z+514)))
if 3328<uint32(b3){e=f
goto a
}
b4=int32(*_u16(a,uint32(z+516)))
if 3328<uint32(b4){e=f
goto a
}
b5=int32(*_u16(a,uint32(z+518)))
if 3328<uint32(b5){e=f
goto a
}
az=Z+8
if az!=512{Z=az
goto g
}
aa=0
h:A=d+128+aa
b6=int32(*_u16(a,uint32(A+1024)))
if 3328<uint32(b6){e=f
goto a
}
b7=int32(*_u16(a,uint32(A+1026)))
if 3328<uint32(b7){e=f
goto a
}
b8=int32(*_u16(a,uint32(A+1028)))
if 3328<uint32(b8){e=f
goto a
}
b9=int32(*_u16(a,uint32(A+1030)))
if 3328<uint32(b9){e=f
goto a
}
aA=aa+8
if aA!=512{aa=aA
goto h
}
dj= *_i64(a,uint32(g)+24)
*_i64(a,uint32(d)+88)=dj
dk= *_i64(a,uint32(g)+16)
*_i64(a,uint32(d)+80)=dk
dl= *_i64(a,uint32(g)+8)
*_i64(a,uint32(d)+72)=dl
dm= *_i64(a,uint32(g))
*_i64(a,uint32(d)+64)=dm
Fn36929(m,d+96,w)
a=m.M
ab=d- -64
Fn36930(m,d,ab,64)
a=m.M
Fn36938(m,b+96,ab,w,d+32)
a=m.M
dn= *_i64(a,uint32(d)+24)
*_i64(a,uint32(x)+24)=dn
do= *_i64(a,uint32(d)+16)
*_i64(a,uint32(x)+16)=do
dp= *_i64(a,uint32(d)+8)
*_i64(a,uint32(x)+8)=dp
dq= *_i64(a,uint32(d))
*_i64(a,uint32(x))=dq
aB=64
Fn37037(m,ab,aB)
a=m.M
Fn37037(m,d,aB)
a=m.M
e=0
a:m.G0=d+1664
if e==0{goto i
}
bG=ax
j:m.G0=b+1440
cX=m.G0
t=cX-16
*_i32(a,uint32(t)+12)=g
n=0
k:cY= *_i32(a,uint32(t)+12)
V=0
*_u8(a,uint32(cY+n))=uint8(V)
cZ= *_i32(a,uint32(t)+12)
*_u8(a,uint32(cZ+n+1))=uint8(V)
c0= *_i32(a,uint32(t)+12)
*_u8(a,uint32(c0+n+2))=uint8(V)
c1= *_i32(a,uint32(t)+12)
*_u8(a,uint32(c1+n+3))=uint8(V)
bH=n+4
if 64!=bH{n=bH
goto k
}
m.G0=g- -64
if bG!=0{goto l
}
da=Fn13254(m)
a=m.M
db=m.ExcPending
if db!=0{goto b
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=da
Fn11572(m,l1,c+48,1120)
a=m.M
dc=m.ExcPending
if dc!=0{goto b
}
Fn11572(m,l1,c+16,32)
a=m.M
dd=m.ExcPending
if dd!=0{goto b
}
bK=16
de=m.G0
v=de-bK
*_i32(a,uint32(v)+12)=c+bK
p=0
m:df= *_i32(a,uint32(v)+12)
X=0
*_u8(a,uint32(df+p))=uint8(X)
dg= *_i32(a,uint32(v)+12)
*_u8(a,uint32(dg+p+1))=uint8(X)
dh= *_i32(a,uint32(v)+12)
*_u8(a,uint32(dh+p+2))=uint8(X)
di= *_i32(a,uint32(v)+12)
*_u8(a,uint32(di+p+3))=uint8(X)
bL=p+4
if 32!=bL{p=bL
goto m
}
c:m.G0=c+1168
return
b:return
d:bQ= *(*int32)(unsafe.Add(a,_consts[5]))
Fn7880(m,bQ)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
goto c
e:bT= *(*int32)(unsafe.Add(a,_consts[43]))
Fn11514(m,bT,1,8839015,0)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
goto c
i:aC=aw+ -32
ca=Fn36997(m,b+32,aC)
a=m.M
cb=m.ExcPending
if cb!=0{goto b
}
aD=w+1184
cc=Fn36996(m,b,aC,aD)
a=m.M
cd=m.ExcPending
if cd!=0{goto b
}
if cc!=0{goto n
}
base.MemoryCopy(m,c+48,b+96,int32(1088))
dr= *_i64(a,uint32(b)+56)
*_i64(a,uint32(c+1160))=dr
ds= *_i64(a,uint32(b)+48)
*_i64(a,uint32(c+1152))=ds
dt= *_i64(a,uint32(b)+40)
*_i64(a,uint32(c+1144))=dt
du= *_i64(a,uint32(b)+32)
*_i64(a,uint32(c+1136))=du
Fn2843(m,b+1184)
a=m.M
ce=0
*_u8(a,uint32(b+1420))=uint8(ce)
*_i32(a,uint32(b+1416))=32
*_i64(a,uint32(b+1408))=584115552256
ac=b+1184
aE=b+1420
cf=int32(*_u8(a,uint32(aE)))
if cf!=0{goto o
}
p:ad=base.I32_wrap_i64(int64(32))
if ad!=0{goto q
}
r:ag=b+1184
aO=b+1420
cj=int32(*_u8(a,uint32(aO)))
if cj!=0{goto s
}
t:ah=base.I32_wrap_i64(int64(32))
if ah!=0{goto u
}
v:ak=b+1184
aY=b+1420
cn=int32(*_u8(a,uint32(aY)))
if cn!=0{goto w
}
x:al=base.I32_wrap_i64(int64(32))
if al!=0{goto y
}
z:ao=b+1184
a8=b+1420
cr=int32(*_u8(a,uint32(a8)))
if cr!=0{goto A
}
B:ap=base.I32_wrap_i64(int64(32))
if ap!=0{goto C
}
D:as=b+1184
bi=b+1420
cv=int32(*_u8(a,uint32(bi)))
if cv!=0{goto E
}
F:at=base.I32_wrap_i64(int64(6))
if at!=0{goto G
}
H:i=b+1184
cz=m.G0
h=cz-16
m.G0=h
cA=int32(*_u8(a,uint32(b+1420)))
if cA!=0{goto I
}
bs=b+1408
bt= *_i32(a,uint32(bs))
bu=b+1412
bv= *_i32(a,uint32(bu))
if bt==bv{goto J
}
R=bt
bx=bv
K:if bx-1==R{goto L
}
cD=6
*_u8(a,uint32(h)+15)=uint8(cD)
by=1
Fn36923(m,i,h+15,R,by)
a=m.M
cE=128
*_u8(a,uint32(h)+15)=uint8(cE)
cF= *_i32(a,uint32(b+1412))
bz=cF-by
M:Fn36923(m,i,h+15,bz,1)
a=m.M
Fn36922(m,i)
a=m.M
N:bA=0
cG= *_i32(a,uint32(b+1416))
Fn36924(m,i,c+16,bA,cG)
a=m.M
cH=1
*_u8(a,uint32(b+1420))=uint8(cH)
*_i32(a,uint32(b+1408))=bA
m.G0=h+16
cI=m.G0
q=cI-16
*_i32(a,uint32(q)+12)=b+1184
j=0
O:cJ= *_i32(a,uint32(q)+12)
S=0
*_u8(a,uint32(cJ+j))=uint8(S)
cK= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cK+j+1))=uint8(S)
cL= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cL+j+2))=uint8(S)
cM= *_i32(a,uint32(q)+12)
*_u8(a,uint32(cM+j+3))=uint8(S)
bB=j+4
if 256!=bB{j=bB
goto O
}
cN=m.G0
r=cN-16
*_i32(a,uint32(r)+12)=b- -64
k=0
P:cO= *_i32(a,uint32(r)+12)
T=0
*_u8(a,uint32(cO+k))=uint8(T)
cP= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cP+k+1))=uint8(T)
cQ= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cQ+k+2))=uint8(T)
cR= *_i32(a,uint32(r)+12)
*_u8(a,uint32(cR+k+3))=uint8(T)
bC=k+4
if 32!=bC{k=bC
goto P
}
bD=0
bE=b
Q:cS=m.G0
s=cS-16
*_i32(a,uint32(s)+12)=bE
l=0
R:cT= *_i32(a,uint32(s)+12)
U=0
*_u8(a,uint32(cT+l))=uint8(U)
cU= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cU+l+1))=uint8(U)
cV= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cV+l+2))=uint8(U)
cW= *_i32(a,uint32(s)+12)
*_u8(a,uint32(cW+l+3))=uint8(U)
bF=l+4
if 32!=bF{l=bF
goto R
}
bG=bD
goto j
n:bD=ax
bE=b- -64
goto Q
o:Fn36922(m,ac)
a=m.M
aF=0
*_i32(a,uint32(b+1408))=aF
*_u8(a,uint32(aE))=uint8(aF)
goto p
q:B=b+1408
cg= *_i32(a,uint32(B))
aG=b+1412
ae=cg
C=0
S:aH= *_i32(a,uint32(aG))
if aH==ae{goto T
}
af=ae
aJ=aH
U:aK=aJ-af
aL=ad-C
if uint32(aK)<uint32(aL){goto V
}
D=aL
W:Fn36923(m,ac,b- -64+C,af,D)
a=m.M
ci= *_i32(a,uint32(B))
aM=ci+D
*_i32(a,uint32(B))=aM
aN=D+C
if uint32(aN)<uint32(ad){ae=aM
C=aN
goto S
}
goto r
T:Fn36922(m,ac)
a=m.M
aI=0
*_i32(a,uint32(B))=aI
ch= *_i32(a,uint32(aG))
af=aI
aJ=ch
goto U
V:D=aK
goto W
s:Fn36922(m,ag)
a=m.M
aP=0
*_i32(a,uint32(b+1408))=aP
*_u8(a,uint32(aO))=uint8(aP)
goto t
u:E=b+1408
ck= *_i32(a,uint32(E))
aQ=b+1412
ai=ck
F=0
X:aR= *_i32(a,uint32(aQ))
if aR==ai{goto Y
}
aj=ai
aT=aR
Z:aU=aT-aj
aV=ah-F
if uint32(aU)<uint32(aV){goto aa
}
G=aV
ab:Fn36923(m,ag,b+F,aj,G)
a=m.M
cm= *_i32(a,uint32(E))
aW=cm+G
*_i32(a,uint32(E))=aW
aX=G+F
if uint32(aX)<uint32(ah){ai=aW
F=aX
goto X
}
goto v
Y:Fn36922(m,ag)
a=m.M
aS=0
*_i32(a,uint32(E))=aS
cl= *_i32(a,uint32(aQ))
aj=aS
aT=cl
goto Z
aa:G=aU
goto ab
w:Fn36922(m,ak)
a=m.M
aZ=0
*_i32(a,uint32(b+1408))=aZ
*_u8(a,uint32(aY))=uint8(aZ)
goto x
y:H=b+1408
co= *_i32(a,uint32(H))
a0=b+1412
am=co
I=0
ac:a1= *_i32(a,uint32(a0))
if a1==am{goto ad
}
an=am
a3=a1
ae:a4=a3-an
a5=al-I
if uint32(a4)<uint32(a5){goto af
}
J=a5
ag:Fn36923(m,ak,b+32+I,an,J)
a=m.M
cq= *_i32(a,uint32(H))
a6=cq+J
*_i32(a,uint32(H))=a6
a7=J+I
if uint32(a7)<uint32(al){am=a6
I=a7
goto ac
}
goto z
ad:Fn36922(m,ak)
a=m.M
a2=0
*_i32(a,uint32(H))=a2
cp= *_i32(a,uint32(a0))
an=a2
a3=cp
goto ae
af:J=a4
goto ag
A:Fn36922(m,ao)
a=m.M
a9=0
*_i32(a,uint32(b+1408))=a9
*_u8(a,uint32(a8))=uint8(a9)
goto B
C:K=b+1408
cs= *_i32(a,uint32(K))
ba=b+1412
aq=cs
L=0
ah:bb= *_i32(a,uint32(ba))
if bb==aq{goto ai
}
ar=aq
bd=bb
aj:be=bd-ar
bf=ap-L
if uint32(be)<uint32(bf){goto ak
}
N=bf
al:Fn36923(m,ao,aD+L,ar,N)
a=m.M
cu= *_i32(a,uint32(K))
bg=cu+N
*_i32(a,uint32(K))=bg
bh=N+L
if uint32(bh)<uint32(ap){aq=bg
L=bh
goto ah
}
goto D
ai:Fn36922(m,ao)
a=m.M
bc=0
*_i32(a,uint32(K))=bc
ct= *_i32(a,uint32(ba))
ar=bc
bd=ct
goto aj
ak:N=be
goto al
E:Fn36922(m,as)
a=m.M
bj=0
*_i32(a,uint32(b+1408))=bj
*_u8(a,uint32(bi))=uint8(bj)
goto F
G:O=b+1408
cw= *_i32(a,uint32(O))
bk=b+1412
au=cw
P=0
am:bl= *_i32(a,uint32(bk))
if bl==au{goto an
}
av=au
bn=bl
ao:bo=bn-av
bp=at-P
if uint32(bo)<uint32(bp){goto ap
}
Q=bp
aq:Fn36923(m,as,26718992+P,av,Q)
a=m.M
cy= *_i32(a,uint32(O))
bq=cy+Q
*_i32(a,uint32(O))=bq
br=Q+P
if uint32(br)<uint32(at){au=bq
P=br
goto am
}
goto H
an:Fn36922(m,as)
a=m.M
bm=0
*_i32(a,uint32(O))=bm
cx= *_i32(a,uint32(bk))
av=bm
bn=cx
goto ao
ap:Q=bo
goto aq
I:Fn36922(m,i)
a=m.M
goto N
J:Fn36922(m,i)
a=m.M
bw=0
*_i32(a,uint32(bs))=bw
cB= *_i32(a,uint32(bu))
R=bw
bx=cB
goto K
L:cC=134
*_u8(a,uint32(h)+15)=uint8(cC)
bz=R
goto M
l:bI=16
c2=m.G0
u=c2-bI
*_i32(a,uint32(u)+12)=c+bI
o=0
ar:c3= *_i32(a,uint32(u)+12)
W=0
*_u8(a,uint32(c3+o))=uint8(W)
c4= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c4+o+1))=uint8(W)
c5= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c5+o+2))=uint8(W)
c6= *_i32(a,uint32(u)+12)
*_u8(a,uint32(c6+o+3))=uint8(W)
bJ=o+4
if 32!=bJ{o=bJ
goto ar
}
c7= *(*int32)(unsafe.Add(a,_consts[43]))
c8=Fn11970(m,c7,8647430,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto b
}
goto c
goto c
}
func Fn8205(m*base.Module,l0 int32)int32{a:=m.M
var u,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,v,p int64
var au,w,av int64
var aw,ax,ay,e,az,aA,b,aB,aC,aD,q,aE,x,k,r,aF int32
var y,aG,aH,z,l,A,aI,f,g,B,aJ,s,C,D,aK,E int32
var aL,F,G,H,n,I,o,J,K,L,N,O,P,c,d,Q int32
var R,S,T,U,V,W,X,Y,Z,aM,i,aN,aO,j,aP,aQ int32
var aR,aS,aa,t,h,ab,aT,ac,aU,ad,aV,aW,aX,aY,ae,aZ int32
var a0,a1,a2,af,ag,a3,a4 int32
u=0
aw=m.G0
ax=m.G4
if aw-ax<65536{goto j
}
ay=m.G0
m.G0=ay-32
e= *_i32(a,uint32(l0)+16)
az= *_i32(a,uint32(e)+24)
aA= *_i32(a,uint32(e)+16)
b=Fn11462(m,(az-int32(uint32(aA^-1)>>30)&1)<<4+4216)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
base.MemoryFill(m,b,int32(0),int32(116))
aC= *(*int32)(unsafe.Add(a,_consts[45]))
*_i32(a,uint32(b)+32)=aC
aD= *(*int32)(unsafe.Add(a,_consts[46]))
*_i32(a,uint32(b)+36)=aD
q=b+4168
Fn13598(m,q,e)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
x=0
*_i32(a,uint32(b)+uint32(_consts[47]))=x
k= *_i32(a,uint32(e)+24)
if k==x{goto b
}
r=b+4200
aF=int32(*_u8(a,uint32(e)+19))
if aF&2==0{goto g
}
y= *_i32(a,uint32(e)+216)
if y==0{goto g
}
aG= *(*int32)(unsafe.Add(a,_consts[7]))
aH= *_i32(a,uint32(aG+y))
z=aH
k:l= *_i32(a,uint32(z))
A=l+k<<4
aI=int32(*_u8(a,uint32(e)))
if aI!=1{goto l
}
H=k&3
if H!=0{goto m
}
O=r
P=l
n:if uint32((k-1)&268435455)<3{goto b
}
c=O
d=P
o:aj= *_i64(a,uint32(d)+8)
*_i64(a,uint32(c)+8)=aj
ak= *_i64(a,uint32(d))
*_i64(a,uint32(c))=ak
Q=24
al= *_i64(a,uint32(d+Q))
*_i64(a,uint32(c+Q))=al
R=16
am= *_i64(a,uint32(d+R))
*_i64(a,uint32(c+R))=am
S=40
an= *_i64(a,uint32(d+S))
*_i64(a,uint32(c+S))=an
T=32
ao= *_i64(a,uint32(d+T))
*_i64(a,uint32(c+T))=ao
U=48
ap= *_i64(a,uint32(d+U))
*_i64(a,uint32(c+U))=ap
V=56
aq= *_i64(a,uint32(d+V))
*_i64(a,uint32(c+V))=aq
W= -64
X=d-W
if X!=A{c=c-W
d=X
goto o
}
b:Y=l0-4144
ar= *_i64(a,uint32(Y))
*_i64(a,uint32(b)+24)=ar
Z=l0-4168
aM= *_i32(a,uint32(l0-4148))
switch aM{case 0:goto p
case 1:goto q
default:}
c:a0= *_i32(a,uint32(Z))
*_i32(a,uint32(b))=a0
av= *_i64(a,uint32(l0-4136))
*_i64(a,uint32(b)+32)=av
a1= *_i32(a,uint32(l0-4164))
*_i32(a,uint32(b)+4)=a1
Fn13604(m,q,l0)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
af= *_i32(a,uint32(b)+4)
if af==0{goto h
}
ag= *_i32(a,uint32(af)+4)
if ag==0{goto h
}
m.T0[ag].(func(*base.Module,int32,int32))(m,Z,b)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
h:a4=m.G0
m.G0=a4+32
return q
j:base.Wasm_trap_unreachable()
for{}
a:return 0
g:z=e+32
goto k
l:f=r
g=l
r:B=4
aJ= *_i32(a,uint32(g+B))
s= *_i32(a,uint32(g))
C=8
D= *_i32(a,uint32(g+C))
*_i32(a,uint32(f+C))=D
*_i32(a,uint32(f+B))=aJ
*_i32(a,uint32(f))=s
if D&65280!=0{goto s
}
t:E=12
aL= *_i32(a,uint32(g+E))
*_i32(a,uint32(f+E))=aL
F=16
G=g+F
if G!=A{f=f+F
g=G
goto r
}
goto b
s:aK= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aK+1
goto t
m:n=r
I=H
o=l
u:ah= *_i64(a,uint32(o)+8)
*_i64(a,uint32(n)+8)=ah
ai= *_i64(a,uint32(o))
*_i64(a,uint32(n))=ai
J=16
K=n+J
L=o+J
N=I-1
if N!=0{n=K
I=N
o=L
goto u
}
O=K
P=L
goto n
q:aR= *_i32(a,uint32(l0-4160))
Fn8110(m,b,aR)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aa=l0-4120
as= *_i64(a,uint32(aa))
if 0<as{goto v
}
w=u
w: *_i64(a,uint32(b)+48)=w
goto c
p:i= *_i32(a,uint32(l0-4160))
if i!=0{goto x
}
y:j= *_i32(a,uint32(l0-4152))
if j==0{goto c
}
aP=int32(*_u8(a,uint32(j)+4))
if aP&64==0{goto z
}
A: *_i32(a,uint32(b)+16)=j
goto c
x:aN=int32(*_u8(a,uint32(i)+4))
if aN&64==0{goto B
}
C: *_i32(a,uint32(b)+8)=i
goto y
B:aO= *_i32(a,uint32(i))
*_i32(a,uint32(i))=aO+1
goto C
z:aQ= *_i32(a,uint32(j))
*_i32(a,uint32(j))=aQ+1
goto A
v:at= *_i64(a,uint32(Y))
t=b+68
v=u
d:h= *_i32(a,uint32(b)+16)
if h!=0{goto D
}
E:ad= *_i32(a,uint32(b)+40)
if ad!=0{goto F
}
i:aX=0
*_u8(a,uint32(t))=uint8(aX)
G:if at&4096==0{goto e
}
aY=int32(*_u8(a,uint32(t)))
if aY!=46{goto e
}
ae=int32(*_u8(a,uint32(b)+69))
if ae==0{goto d
}
if ae!=46{goto e
}
aZ=int32(*_u8(a,uint32(b)+70))
if aZ==0{goto d
}
e:p=v+1
au= *_i64(a,uint32(aa))
if p<au{v=p
goto d
}
w=p
goto w
D:ab= *_i32(a,uint32(h)+4)
if ab&64!=0{goto f
}
aT= *_i32(a,uint32(h))
ac=aT-1
*_i32(a,uint32(h))=ac
if ac!=0{goto f
}
if ab&128!=0{goto H
}
Fn11415(m,h)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
f: *_i32(a,uint32(b)+16)=0
goto E
H:Fn38023(m,h)
a=m.M
goto f
F:aV=Fn11240(m,ad,t)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if aV!=0{goto G
}
goto i
goto i
}
func Fn8620(m*base.Module,l0 int32,l1 int32){a:=m.M
var k,aa,b,z,ab,A,ac,l,ad,B,C,D,E,ae,af,ag int32
var ah,ai,n,F,aj,G,H,d,h,ak,al,c,I,J,K,L int32
var am,o,N,an,ao,p,ap,aq,ar,as,at,q,O,f,r,i int32
var au,s,t,g,P,u,Q,R,S,v,av,T,U,V,aw,e int32
var ax,ay,az,aA,W,aB,X int32
var aC,w,aD,Y,x,Z,y,j,aE int64
_,_,_=aq,ax,az
k=0
aa=m.G0
b=aa-32
m.G0=b
z=1
ab= *_i32(a,uint32(l0)+28)
if ab!=z{goto h
}
l=l0+48
ad=int32(*_u8(a,uint32(l0)+56))
if ad==7{goto i
}
B=l
C=9
D=1
E=6
j:Fn11503(m,C,D,0,E,B)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
e:m.G0=b+32
return
i:af= *_i32(a,uint32(l))
ag= *_i32(a,uint32(af)+24)
ah=Fn13257(m,ag)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=ah
n= *_i32(a,uint32(l))
F= *_i32(a,uint32(n)+20)
if F==0{goto e
}
aj= *_i32(a,uint32(n)+16)
G=0
H=F
d=aj
h=k
k:ak=int32(*_u8(a,uint32(n)+8))
if ak&4!=0{goto l
}
al= *_i32(a,uint32(d)+24)
aC= *_i64(a,uint32(d)+16)
c=al
I=h
w=aC
J=d+32
m:K=int32(*_u8(a,uint32(d)+8))
switch K{case 0:goto c
default:o=d
N=K
case 10:goto n
}
o:switch N&255-4{case 0:goto p
default:case 2:goto q
}
W=0
Fn10898(m,W,2,9053536,W)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
c:X=H-1
if X!=0{G=c
H=X
d=J
h=I
goto k
}
goto e
h:A=1
Fn11502(m,A,A)
a=m.M
ac=m.ExcPending
if ac==0{B=k
C=z
D=k
E=0
goto j
}
a:return
l:c=G
I=h+1
w=base.I64_extend_i32_u(h)
J=d+16
goto m
n:L= *_i32(a,uint32(d))
am=int32(*_u8(a,uint32(L)+16))
o=L+8
N=am
goto o
q:if c!=0{goto r
}
*_i64(a,uint32(b)+8)=w
q=4
f: *_i32(a,uint32(b)+16)=q
O= *_i32(a,uint32(l1))
f= *_i32(a,uint32(o))
r=int32(*_i8(a,uint32(f)+20))
if 57<r{goto d
}
i= *_i32(a,uint32(f)+16)
if r<=47{goto s
}
t:s=f+20
t=b+24
g=0
P=int32(*_u8(a,uint32(s)))
u=base.B2i32(P==45)
Q=s+u
Y=int64(*_i8(a,uint32(Q)))
if base.B2i32(1<uint32(i))&base.B2i32(Y==48)!=0{e=g
goto b
}
if 19<i-u{e=g
goto b
}
x=Y-48
*_i64(a,uint32(t))=x
if P==45{goto u
}
R=1
v:if i!=R{goto w
}
j=x
x:aw=int32(*_u8(a,uint32(s)))
if aw==45{goto y
}
if j<0{e=g
goto b
}
z:e=1
b:if e==0{goto d
}
aE= *_i64(a,uint32(b)+24)
ax=Fn13303(m,O,aE,b+8)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
goto c
p:if c!=0{goto A
}
*_i64(a,uint32(b)+8)=w
p=4
g: *_i32(a,uint32(b)+16)=p
ap= *_i32(a,uint32(l1))
aD= *_i64(a,uint32(o))
aq=Fn13303(m,ap,aD,b+8)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto c
A: *_i32(a,uint32(b)+8)=c
an=int32(*_u8(a,uint32(c)+4))
if an&64!=0{p=6
goto g
}
ao= *_i32(a,uint32(c))
*_i32(a,uint32(c))=ao+1
p=262
goto g
r: *_i32(a,uint32(b)+8)=c
as=int32(*_u8(a,uint32(c)+4))
if as&64!=0{q=6
goto f
}
at= *_i32(a,uint32(c))
*_i32(a,uint32(c))=at+1
q=262
goto f
d:az=Fn13286(m,O,f,b+8)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto c
s:if r!=45{goto d
}
au=int32(*_u8(a,uint32(f)+21))
if uint32((au-58)&255)<246{goto d
}
goto t
u:R=2
goto v
w:S=u^ -1+i
Z=x
v=Q+1
B:av=int32(*_u8(a,uint32(v)))
T=av-48
if 9<uint32(T&255){e=g
goto b
}
y=Z*10+base.I64_extend_i32_u(T)&255
*_i64(a,uint32(t))=y
U=1
V=S-U
if V!=0{S=V
Z=y
v=v+U
goto B
}
j=y
goto x
y:if j-1<0{e=g
goto b
}
*_i64(a,uint32(t))=0-j
goto z
}
func Fn8664(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,W,f,b,l,X,n,Y,o,p,Z,q,r,s,t,aa int32
var j,ab,u,ac,ad,c,v,w,x,ae,y,z,af,ag,ah,ai int32
var aj,A,B,ak,C,D,al,am,an,E,d,ao,ap,aq,ar,as int32
var at,au,av,aw,ax,ay,az,F,G,aA,H,I,aB,aC,aD,J int32
var e,aE,K int32
var h,L,i,g,N,O,k,P,Q,R,S,T,aF,U,aG int64
_,_,_=ap,aw,ay
V=m.G0
W=m.G4
if V-W<65536{goto h
}
f=m.G0
b=f+ -64
m.G0=b
l=1
X= *_i32(a,uint32(l0)+28)
if X!=l{goto i
}
p=l0+48
Z=int32(*_u8(a,uint32(l0)+56))
if Z==7{goto j
}
q=6
r=p
s=9
t=1
k:Fn11503(m,s,t,0,q,r)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
e:m.G0=b- -64
return
h:base.Wasm_trap_unreachable()
for{}
j:j= *_i32(a,uint32(p))
ab= *_i32(a,uint32(j)+24)
*_i32(a,uint32(l1)+8)=4
*_i64(a,uint32(l1))=1
if ab==0{goto e
}
u= *_i32(a,uint32(j)+20)
if u==0{goto e
}
ac= *_i32(a,uint32(j)+8)
ad= *_i32(a,uint32(j)+16)
c=ad
v=u
l:w=c+8
x=int32(*_u8(a,uint32(w)))
if x!=4{goto m
}
ae=int32(*_u8(a,uint32(l1)+8))
if ae!=4{goto f
}
y=f+ -48
h= *_i64(a,uint32(l1))
L=63
i= *_i64(a,uint32(c))
g=32
N=int64(uint64(i)>>(uint(g)%64))
O=int64(uint64(h)>>(uint(g)%64))
k=4294967295
P=i&k
Q=h&k
R=P*Q
S=int64(uint64(R)>>(uint(g)%64))+P*O
T=Q*N+S&k
*_i64(a,uint32(y)+8)=h*(i>>(uint(L)%64))+h>>(uint(L)%64)*i+N*O+int64(uint64(S)>>(uint(g)%64))+int64(uint64(T)>>(uint(g)%64))
*_i64(a,uint32(y))=R&k|T<<(uint(g)%64)
aF= *_i64(a,uint32(b)+24)
U= *_i64(a,uint32(b)+16)
if aF!=U>>63{goto n
}
*_i64(a,uint32(l1))=U
d:K=v-1
if K!=0{c=c+(32-ac<<2&16)
v=K
goto l
}
goto e
i:n=1
Fn11502(m,n,n)
a=m.M
Y=m.ExcPending
if Y==0{o=0
q=o
r=0
s=l
t=o
goto k
}
c:return
f:ar=Fn13661(m,l1,l1,c)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
if ar!= -1{goto d
}
Fn11968(m)
a=m.M
at=m.ExcPending
if at!=0{goto c
}
au=int32(*_u8(a,uint32(w)))
switch au-6{case 0:goto o
default:case 3:goto p
}
g:F=int32(*_u8(a,uint32(c)+8))
if F==10{goto q
}
H=c
I=F
r:switch I&255-2{case 0,1,16:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
case 6:goto x
case 7:goto y
case 8,9,13,15:goto z
case 10:goto A
case 11:goto B
case 12:goto C
case 14:goto D
case 17:goto E
default:J=8793884
}
F:e=J
a: *_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=8735595
Fn10898(m,0,2,8617520,b)
a=m.M
aE=m.ExcPending
if aE!=0{goto c
}
goto d
G:z= *_i32(a,uint32(c))
af= *_i32(a,uint32(z)+20)
ag= *_i32(a,uint32(af)+72)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32)int32)(m,z,f+-16,19)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
if ah!= -1{goto H
}
I:A=int32(*_u8(a,uint32(c)+8))
if A==10{goto J
}
C=c
D=A
K:switch D&255-2{case 0,1,16:goto L
case 2:goto M
case 3:goto N
case 4:goto O
case 5:goto P
case 6:goto Q
case 7:goto R
case 8,9,13,15:goto S
case 10:goto T
case 11:goto U
case 12:goto V
case 14:goto W
case 17:goto X
default:E=8793884
}
Y:d=E
b: *_i32(a,uint32(b)+36)=d
*_i32(a,uint32(b)+32)=8735595
Fn10898(m,0,2,8617520,f+-32)
a=m.M
ao=m.ExcPending
if ao!=0{goto c
}
goto d
m:switch x{case 0:goto d
default:goto f
case 8:goto G
}
n: *_i32(a,uint32(l1)+8)=5
*_f64(a,uint32(l1))=base.F64_mul(base.F64_convert_i64_s(h),base.F64_convert_i64_s(i))
goto d
Z:ap=Fn13661(m,l1,l1,f+-16)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
goto d
H:aj=int32(*_u8(a,uint32(b)+56))
if aj&254==4{goto Z
}
goto I
L:E=8787396
goto Y
S:base.Wasm_trap_unreachable()
for{}
X:d=8524527
goto b
W:d=9023364
goto b
V:d=9017202
goto b
P:d=8423666
goto b
U:d=8952703
goto b
T:d=8952984
goto b
R:d=8987399
goto b
O:d=8850815
goto b
N:d=8524692
goto b
M:d=8482294
goto b
Q:al= *_i32(a,uint32(C))
am= *_i32(a,uint32(al)+16)
an= *_i32(a,uint32(am)+4)
d=an+20
goto b
J:B= *_i32(a,uint32(c))
ak=int32(*_u8(a,uint32(B)+16))
C=B+8
D=ak
goto K
o: *_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=0
ay=Fn13661(m,l1,l1,f+-16)
a=m.M
az=m.ExcPending
if az!=0{goto c
}
goto g
p:av= *_i32(a,uint32(c))
aG= *_i64(a,uint32(av)+8)
*_i32(a,uint32(b)+56)=4
*_i64(a,uint32(b)+48)=aG
aw=Fn13661(m,l1,l1,f+-16)
a=m.M
ax=m.ExcPending
if ax!=0{goto c
}
goto g
s:J=8787396
goto F
z:base.Wasm_trap_unreachable()
for{}
E:e=8524527
goto a
D:e=9023364
goto a
C:e=9017202
goto a
w:e=8423666
goto a
B:e=8952703
goto a
A:e=8952984
goto a
y:e=8987399
goto a
v:e=8850815
goto a
u:e=8524692
goto a
t:e=8482294
goto a
x:aB= *_i32(a,uint32(H))
aC= *_i32(a,uint32(aB)+16)
aD= *_i32(a,uint32(aC)+4)
e=aD+20
goto a
q:G= *_i32(a,uint32(c))
aA=int32(*_u8(a,uint32(G)+16))
H=G+8
I=aA
goto r
}
func Fn8832(m*base.Module,l0 int32,l1 int32){a:=m.M
var n,P,Q,R,h,o,S,i,T,p,q,U,r,j,V,W int32
var s,k,X,t,u,Y,v,l,Z,aa,w,x,y,z,ab,ac int32
var ad,ae,af,A,B,ag,b,C,D,c,ah,E,ai,F,aj,ak int32
var al,am,G,H,an,I,J,ao,ap,aq,K,ar,as,at,au,av int32
var L,aw,N,O,d,e,f,g,ax int32
n=0
P=m.G0
Q=m.G4
if P-Q<65536{goto i
}
R=m.G0
h=R-16
m.G0=h
o= *_i32(a,uint32(l0)+28)
if o&-2!=2{goto j
}
i=l0+48
T=int32(*_u8(a,uint32(l0)+56))
if T!=6{goto k
}
r= *_i32(a,uint32(i))
if r!=0{j=r
goto d
}
s=0
l:k=l0- -64
X=int32(*_u8(a,uint32(l0)+72))
if X!=6{goto m
}
v= *_i32(a,uint32(k))
if v!=0{l=v
goto e
}
w=0
n:if o==2{goto f
}
x=l0+80
y=9
z=int32(*_u8(a,uint32(l0)+88))
if z!=y{goto o
}
Fn11185(m)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[48]))
ad=Fn13505(m,x,8450230,ac)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
b=ad
g:C=s+20
D=0
c=Fn11236(m,C,D,D)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if c!=0{goto p
}
q:Fn11186(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
F=0
Fn10898(m,F,2,8661919,F)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
c:m.G0=h+16
return
i:base.Wasm_trap_unreachable()
for{}
b:Fn11503(m,e,f,0,g,d)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto c
j:Fn11502(m,2,3)
a=m.M
S=m.ExcPending
if S==0{d=n
e=1
f=n
g=0
goto b
}
a:return
h:d=N
e=9
f=O
g=16
goto b
d:V= *_i32(a,uint32(j)+16)
W=Fn37997(m,j+20)
a=m.M
if V==W{s=j
goto l
}
d=i
e=9
f=1
g=16
goto b
k:p=1
q=Fn11520(m,i,p)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if q!=0{j=q
goto d
}
N=i
O=p
goto h
e:Z= *_i32(a,uint32(l)+16)
aa=Fn37997(m,l+20)
a=m.M
if Z==aa{w=l
goto n
}
d=k
e=9
f=2
g=16
goto b
m:t=2
u=Fn11520(m,k,t)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if u==0{N=k
O=t
goto h
}
l=u
goto e
f:Fn11185(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A= *(*int32)(unsafe.Add(a,_consts[49]))
if A!=0{b=A
goto g
}
B=Fn11243(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[49]))=B
b=B
goto g
o:if z==1{goto f
}
d=x
e=y
f=3
g=15
goto b
r:ak= *_i32(a,uint32(E)+28)
if ak==0{goto s
}
I=w+20
J=0
ao=Fn11236(m,I,J,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if ao!=c{goto t
}
as= *_i32(a,uint32(c))
at= *_i32(a,uint32(as)+28)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,c,C,I,8,b)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto u
}
L=2
v: *_i32(a,uint32(l1)+8)=L
Fn11186(m,b)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
goto c
p:E= *_i32(a,uint32(c))
if E!=0{goto r
}
goto q
s:Fn11186(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am= *_i32(a,uint32(c))
G= *_i32(a,uint32(am)+20)
if G!=0{goto w
}
H=8987747
x: *_i32(a,uint32(h))=H
Fn10898(m,0,2,8853371,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
w:H=G
goto x
t:Fn11186(m,b)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
K=0
Fn10898(m,K,2,8588320,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto c
u:L=3
goto v
}
func Fn10017(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var c,Q,R,S,T,n,b,U,V,h,o,i,p,W,X,w int32
var x,e,f,g,Y,q,r,y,z,Z,A,d,s,B,C,t int32
var aa,ab,D,E,F,G,j,k,l,H,ac,ad,I,J,K,ae int32
var L,af,u,ag,ah,N,ai,O,aj,v,P,ak int32
c=0
Q=m.G0
R=m.G4
if Q-R<65536{goto f
}
S=m.G0
m.G0=S-32
T= *_i32(a,uint32(l1)+24)
if uint32(T)<=4095{goto g
}
c:ak=m.G0
m.G0=ak+32
return
f:base.Wasm_trap_unreachable()
for{}
g:n=base.I32_wrap_i64(base.I64_extend_i32_u(int32(1))*base.I64_extend_i32_u(int32(12)))
b=Fn38022(m,n)
a=m.M
if b==0{goto a
}
U=int32(*_u8(a,uint32(b-4)))
if U&3==0{goto a
}
if n==0{goto a
}
base.MemoryFill(m,b,int32(0),n)
a:if l2==0{q=c
r=c
goto d
}
V= *_i32(a,uint32(l2))
if V==0{q=c
r=c
goto d
}
h=c
o=c
i=c
p=c
h:W= *_i32(a,uint32(l2)+8)
X= *_i32(a,uint32(W+h))
if o==i{goto i
}
e=i
f=p
j: *_i32(a,uint32(h+f))=X
g=o+1
Y= *_i32(a,uint32(l2))
if uint32(g)<uint32(Y){h=h+4
o=g
i=e
p=f
goto h
}
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=g
if g!=e{A=g
d=f
goto k
}
q=e
r=f
d:y=q+32
*_i32(a,uint32(b)+4)=y
z=Fn38025(m,r,y<<2)
a=m.M
*_i32(a,uint32(b)+8)=z
Z= *_i32(a,uint32(b))
A=Z
d=z
k: *_i32(a,uint32(d+A<<2))=l0
s= *_i32(a,uint32(b))
B=s+1
*_i32(a,uint32(b))=B
C= *_i32(a,uint32(l1)+16)
t=l0*272
aa= *_i32(a,uint32(C+t)+12)
if aa==0{goto e
}
ab= *_i32(a,uint32(d+B<<2-4))
D=C
E=0
F=1
l:G=D+t
j=E
m:k= *_i32(a,uint32(G+16+j<<2))
if k==0{goto b
}
if k==2147483645{goto b
}
if s!=0{goto n
}
o:Fn10017(m,k,l1,b)
a=m.M
J=j+1
K= *_i32(a,uint32(l1)+16)
ae= *_i32(a,uint32(K+t)+12)
if uint32(J)<uint32(ae){D=K
E=J
F=0
goto l
}
p:if d!=0{goto q
}
r:Fn38023(m,b)
a=m.M
goto c
i:w=i+32
x=Fn38025(m,p,w<<2)
a=m.M
*_i32(a,uint32(b)+8)=x
e=w
f=x
goto j
e:u= *_i32(a,uint32(l1)+24)
ag= *_i32(a,uint32(l1)+28)
if u!=ag{goto s
}
N=u+32
*_i32(a,uint32(l1)+28)=N
ai= *_i32(a,uint32(l1)+32)
O=Fn38025(m,ai,N<<2)
a=m.M
*_i32(a,uint32(l1)+32)=O
aj= *_i32(a,uint32(l1)+24)
v=aj
P=O
t: *_i32(a,uint32(l1)+24)=v+1
*_i32(a,uint32(P+v<<2))=b
goto c
u:if F!=0{goto e
}
goto p
b:L=j+1
af= *_i32(a,uint32(G)+12)
if uint32(L)<uint32(af){j=L
goto m
}
goto u
n:l=d
H=s
v:ac= *_i32(a,uint32(l))
if ab==ac{goto w
}
x:I=H-1
if I!=0{l=l+4
H=I
goto v
}
goto o
w:ad= *_i32(a,uint32(l+4))
if ad==k{goto b
}
goto x
q:Fn38023(m,d)
a=m.M
goto r
s:ah= *_i32(a,uint32(l1)+32)
v=u
P=ah
goto t
}
func Fn10158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aD,b,Z,aE,aF,aG,aH,aI,aJ,s,aK,aL,f,aa,ab,aM int32
var t,u,ac,aN,v,w,ad,aO,x,y,ae,aP,z,A,af,aQ int32
var B,C,ag,aR,D,E,l,aS,F,G,ah,aT,H,I,g,aU int32
var aV,ai,aW,aj,aX,ak,J,n,aY,al,aZ,am,a0,an,K,o int32
var c,h,L,N,a1,a2,ao,p,a3,ap,aq,O,P,a4,a5,a6 int32
var a7,a8,a9,ba,Q,ar,as,at,k,d,au,i,R,S,bb,bc int32
var av,q,bd,aw,ax,T,U,be,bf,bg,bh,e,j,V,W,bi int32
var bj,ay,r,bk,az,aA,X,Y,bl,bm,bn,bo,bp int32
var bq,br,bs,aB,aC,bt int64
aD=m.G0
b=aD-32
m.G0=b
Z=8647186
if l1<=127{goto y
}
if 2047<l1{goto z
}
if l1<=511{goto A
}
if l1==512{goto f
}
if l1!=1024{goto c
}
B:aE=Fn37993(m,8993159)
a=m.M
f=aE
a:aa=8644444
if l1<=127{goto C
}
if 2047<l1{goto D
}
if l1<=511{goto E
}
if l1==512{goto g
}
if l1!=1024{goto d
}
F:ab=8993089
aM=Fn37997(m,ab)
a=m.M
t=aM+1
u=Fn38022(m,t)
a=m.M
if u==0{goto n
}
if t==0{goto n
}
base.MemoryCopy(m,u,ab,t)
n:g=u
b:aU= *(*int32)(unsafe.Add(a,_consts[50]))
*_i32(a,uint32(b)+24)=aU
bq= *(*int64)(unsafe.Add(a,_consts[51]))
*_i64(a,uint32(b)+16)=bq
br= *(*int64)(unsafe.Add(a,_consts[52]))
*_i64(a,uint32(b)+8)=br
aV= *(*int32)(unsafe.Add(a,_consts[53]))
ai=Fn13251(m,aV,8847392,20)
a=m.M
if ai!=0{goto G
}
J=0
H:if J!=0{goto I
}
n=0
J:aY= *(*int32)(unsafe.Add(a,_consts[53]))
al=Fn13251(m,aY,8847372,19)
a=m.M
if al!=0{goto K
}
K=0
L:if K!=0{goto M
}
o=0
N:if n!=0{goto O
}
P:Fn10153(m,b+8,l0,g)
a=m.M
a8=m.ExcPending
if a8!=0{goto h
}
if l5!=0{goto Q
}
R:Fn10156(m,b+8,l0)
a=m.M
ba=m.ExcPending
if ba!=0{goto h
}
if l0!=0{k=23640176
goto e
}
bs= *(*int64)(unsafe.Add(a,_consts[54]))
aB=1
aC=bs-aB
if uint64(aC)<=uint64(aB){goto S
}
T:k=23640368
e:d=b+8
au= *_i32(a,uint32(k)+28)
i=Fn37997(m,au)
a=m.M
R= *_i32(a,uint32(d)+4)
if R==0{goto i
}
S= *_i32(a,uint32(d))
if S==0{goto i
}
if uint32(R-1)<uint32(i+S){goto i
}
bb= *_i32(a,uint32(d)+8)
T=bb
U=S
o:if i!=0{goto U
}
V:be= *_i32(a,uint32(d)+8)
bf= *_i32(a,uint32(d))
bg=0
*_u8(a,uint32(be+bf+i))=uint8(bg)
bh= *_i32(a,uint32(d))
*_i32(a,uint32(d))=bh+i
if o!=0{goto W
}
X:Fn38023(m,f)
a=m.M
Fn38023(m,g)
a=m.M
bp= *_i32(a,uint32(b)+16)
m.G0=b+32
return bp
c:aL=Fn37993(m,8646096)
a=m.M
f=aL
goto a
j:aK=Fn37993(m,s)
a=m.M
f=aK
goto a
Y:s=8835703
goto j
Z:aJ=Fn37993(m,8599061)
a=m.M
f=aJ
goto a
aa:aI=Fn37993(m,8648264)
a=m.M
f=aI
goto a
f:aH=Fn37993(m,8852598)
a=m.M
f=aH
goto a
z:if l1<=8191{goto ab
}
if base.B2i32(l1!=8192)&base.B2i32(l1!=16384)!=0{goto c
}
aG=Fn37993(m,9045584)
a=m.M
f=aG
goto a
y:switch l1{case 0:goto Y
case 1,16,64:s=Z
goto j
case 2,32:goto f
default:goto c
case 4:goto aa
case 8:goto B
}
A:if l1==128{goto f
}
if l1==256{s=Z
goto j
}
goto c
ab:if l1==2048{goto Z
}
if l1!=4096{goto c
}
aF=Fn37993(m,8647126)
a=m.M
f=aF
goto a
d:ah=8644418
aT=Fn37997(m,ah)
a=m.M
H=aT+1
I=Fn38022(m,H)
a=m.M
if I==0{goto p
}
if H==0{goto p
}
base.MemoryCopy(m,I,ah,H)
p:g=I
goto b
k:aS=Fn37997(m,l)
a=m.M
F=aS+1
G=Fn38022(m,F)
a=m.M
if G==0{goto q
}
if F==0{goto q
}
base.MemoryCopy(m,G,l,F)
q:g=G
goto b
ac:l=8835655
goto k
ad:ag=8599044
aR=Fn37997(m,ag)
a=m.M
D=aR+1
E=Fn38022(m,D)
a=m.M
if E==0{goto r
}
if D==0{goto r
}
base.MemoryCopy(m,E,ag,D)
r:g=E
goto b
ae:af=8644471
aQ=Fn37997(m,af)
a=m.M
B=aQ+1
C=Fn38022(m,B)
a=m.M
if C==0{goto s
}
if B==0{goto s
}
base.MemoryCopy(m,C,af,B)
s:g=C
goto b
g:ae=8852560
aP=Fn37997(m,ae)
a=m.M
z=aP+1
A=Fn38022(m,z)
a=m.M
if A==0{goto t
}
if z==0{goto t
}
base.MemoryCopy(m,A,ae,z)
t:g=A
goto b
D:if l1<=8191{goto af
}
if base.B2i32(l1!=8192)&base.B2i32(l1!=16384)!=0{goto d
}
ad=9045571
aO=Fn37997(m,ad)
a=m.M
x=aO+1
y=Fn38022(m,x)
a=m.M
if y==0{goto u
}
if x==0{goto u
}
base.MemoryCopy(m,y,ad,x)
u:g=y
goto b
C:switch l1{case 0:goto ac
case 1,16,64:l=aa
goto k
case 2,32:goto g
default:goto d
case 4:goto ae
case 8:goto F
}
E:if l1==128{goto g
}
if l1==256{l=aa
goto k
}
goto d
af:if l1==2048{goto ad
}
if l1!=4096{goto d
}
ac=8644432
aN=Fn37997(m,ac)
a=m.M
v=aN+1
w=Fn38022(m,v)
a=m.M
if w==0{goto v
}
if v==0{goto v
}
base.MemoryCopy(m,w,ac,v)
v:g=w
goto b
G:aW= *_i32(a,uint32(ai))
aj= *_i32(a,uint32(aW+20))
aX= *(*int32)(unsafe.Add(a,_consts[55]))
if aj!=0{goto ag
}
ak=aX
ah:J=ak
goto H
ag:ak=aj
goto ah
I:n=J+20
goto J
K:aZ= *_i32(a,uint32(al))
am= *_i32(a,uint32(aZ+20))
a0= *(*int32)(unsafe.Add(a,_consts[55]))
if am!=0{goto ai
}
an=a0
aj:K=an
goto L
ai:an=am
goto aj
M:o=K+20
goto N
O:c=b+8
h=Fn37997(m,n)
a=m.M
L= *_i32(a,uint32(c)+4)
if L==0{goto l
}
N= *_i32(a,uint32(c))
if N==0{goto l
}
if uint32(L-1)<uint32(h+N){goto l
}
a1= *_i32(a,uint32(c)+8)
O=a1
P=N
w:if h!=0{goto ak
}
al:a4= *_i32(a,uint32(c)+8)
a5= *_i32(a,uint32(c))
a6=0
*_u8(a,uint32(a4+a5+h))=uint8(a6)
a7= *_i32(a,uint32(c))
*_i32(a,uint32(c))=a7+h
goto P
l:a2= *_i32(a,uint32(c)+8)
ao=h+1024
p=Fn38025(m,a2,L+ao)
a=m.M
*_i32(a,uint32(c)+8)=p
a3= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=a3+ao
ap= *_i32(a,uint32(c))
if ap!=0{O=p
P=ap
goto w
}
aq=0
*_u8(a,uint32(p))=uint8(aq)
O=p
P=aq
goto w
ak:base.MemoryCopy(m,O+P,n,h)
goto al
h:return 0
Q:Fn10154(m,b+8,l0,f,l2,l3,l4)
a=m.M
a9=m.ExcPending
if a9!=0{goto h
}
goto R
S:Q=23640272
if base.I32_wrap_i64(aC)==1{k=Q
goto e
}
ar= *(*int32)(unsafe.Add(a,_consts[56]))
if ar== -1{goto am
}
at=ar
an:if at!=0{k=Q
goto e
}
bt= *(*int64)(unsafe.Add(a,_consts[54]))
if bt==2{k=Q
goto e
}
goto T
am:as=Fn14071(m,1)
a=m.M
*(*int32)(unsafe.Add(a,_consts[56]))=as
at=as
goto an
i:bc= *_i32(a,uint32(d)+8)
av=i+1024
q=Fn38025(m,bc,R+av)
a=m.M
*_i32(a,uint32(d)+8)=q
bd= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=bd+av
aw= *_i32(a,uint32(d))
if aw!=0{T=q
U=aw
goto o
}
ax=0
*_u8(a,uint32(q))=uint8(ax)
T=q
U=ax
goto o
U:base.MemoryCopy(m,T+U,au,i)
goto V
W:e=b+8
j=Fn37997(m,o)
a=m.M
V= *_i32(a,uint32(e)+4)
if V==0{goto m
}
W= *_i32(a,uint32(e))
if W==0{goto m
}
if uint32(V-1)<uint32(j+W){goto m
}
bi= *_i32(a,uint32(e)+8)
X=bi
Y=W
x:if j!=0{goto ao
}
ap:bl= *_i32(a,uint32(e)+8)
bm= *_i32(a,uint32(e))
bn=0
*_u8(a,uint32(bl+bm+j))=uint8(bn)
bo= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bo+j
goto X
m:bj= *_i32(a,uint32(e)+8)
ay=j+1024
r=Fn38025(m,bj,V+ay)
a=m.M
*_i32(a,uint32(e)+8)=r
bk= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=bk+ay
az= *_i32(a,uint32(e))
if az!=0{X=r
Y=az
goto x
}
aA=0
*_u8(a,uint32(r))=uint8(aA)
X=r
Y=aA
goto x
ao:base.MemoryCopy(m,X+Y,o,j)
goto ap
}
func Fn10201(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,aJ,b,aK,c,l,y,z,aL,aM,ae,n,aN,af,ag,A int32
var B,aO,aP,aQ,aR,aS,aT,aU,aV,aW,d,o,C,D,aX,aY int32
var ah,p,aZ,ai,aj,E,F,a0,a1,a2,a3,a4,ak,e,q,G int32
var H,a5,a6,al,r,a7,am,an,I,J,a8,a9,ba,bb,K,ao int32
var bc,f,s,L,N,bd,be,ap,t,bf,aq,ar,O,P,bg,bh int32
var bi,bj,as,bk,bl,Q,bm,i,bn,R,j,bo,at,u,au,av int32
var S,bp,bq,aw,ax,br,bs,T,bt,U,ay,bu,bv,az,bw,aA int32
var bx,by,bz,aB,aC,g,k,V,W,bA,bB,aD,v,bC,aE,aF int32
var X,Y,bD,bE,bF,bG,bH,bI,bJ,h,w,Z,aa,bK,bL,aG int32
var x,bM,aH,aI,ab,ac,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3 int64
ad=0
aJ=m.G0
b=aJ-144
m.G0=b
aK= *(*int32)(unsafe.Add(a,_consts[57]))
*_i32(a,uint32(b)+136)=aK
bX= *(*int64)(unsafe.Add(a,_consts[58]))
*_i64(a,uint32(b)+128)=bX
bY= *(*int64)(unsafe.Add(a,_consts[59]))
*_i64(a,uint32(b)+120)=bY
c=b+120
l=5
y= *_i32(a,uint32(c)+4)
if y==ad{goto b
}
z= *_i32(a,uint32(c))
if z==0{goto b
}
if uint32(y-1)<uint32(l+z){goto b
}
aL= *_i32(a,uint32(c)+8)
A=aL
B=z
h:base.MemoryCopy(m,A+B,int32(9337669),l)
aO= *_i32(a,uint32(c)+8)
aP= *_i32(a,uint32(c))
aQ=0
*_u8(a,uint32(aO+aP+l))=uint8(aQ)
aR= *_i32(a,uint32(c))
*_i32(a,uint32(c))=aR+l
aS= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(b)+112)=aS
Fn9948(m,b+120,9342307,b+112)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
bZ= *_i64(a,uint32(l1)+88)
b0= *(*int64)(unsafe.Add(a,_consts[60]))
*_f64(a,uint32(b)+96)=base.F64_div(base.F64_convert_i64_u(bZ-b0),float64(1e+09))
Fn9948(m,b+120,9342340,b+96)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
aV= *_i32(a,uint32(l1)+76)
*_i32(a,uint32(b)+80)=aV
Fn9948(m,b+120,9342280,b+80)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d=b+120
o=17
C= *_i32(a,uint32(d)+4)
if C==0{goto c
}
D= *_i32(a,uint32(d))
if D==0{goto c
}
if uint32(C-1)<uint32(o+D){goto c
}
aX= *_i32(a,uint32(d)+8)
E=aX
F=D
i:base.MemoryCopy(m,E+F,int32(9357938),o)
a0= *_i32(a,uint32(d)+8)
a1= *_i32(a,uint32(d))
a2=0
*_u8(a,uint32(a0+a1+o))=uint8(a2)
a3= *_i32(a,uint32(d))
*_i32(a,uint32(d))=a3+o
a4=int32(*_u16(a,uint32(l1)+28))
if a4&65534!=2{goto o
}
p:f=b+120
s=10
L= *_i32(a,uint32(f)+4)
if L==0{goto d
}
N= *_i32(a,uint32(f))
if N==0{goto d
}
if uint32(L-1)<uint32(s+N){goto d
}
bd= *_i32(a,uint32(f)+8)
O=bd
P=N
j:base.MemoryCopy(m,O+P,int32(9342607),s)
bg= *_i32(a,uint32(f)+8)
bh= *_i32(a,uint32(f))
bi=0
*_u8(a,uint32(bg+bh+s))=uint8(bi)
bj= *_i32(a,uint32(f))
*_i32(a,uint32(f))=bj+s
b1= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+72)=b1
b2= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+64)=b2
b3= *_i64(a,uint32(l1))
*_i64(a,uint32(b)+56)=b3
as=Fn9973(m,b+56,0)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
*_i32(a,uint32(b)+48)=as
Fn9948(m,b+120,9560460,b+48)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
Fn38023(m,as)
a=m.M
Q= *_i32(a,uint32(l1)+12)
if Q==0{goto k
}
bm= *_i32(a,uint32(l1)+16)
if bm==16{goto q
}
g=b+120
k= *_i32(a,uint32(Q)+16)
V= *_i32(a,uint32(g)+4)
if V==0{goto e
}
W= *_i32(a,uint32(g))
if W==0{goto e
}
if uint32(V-1)<uint32(k+W){goto e
}
bA= *_i32(a,uint32(g)+8)
X=bA
Y=W
l:if k!=0{goto r
}
s:bD= *_i32(a,uint32(g)+8)
bE= *_i32(a,uint32(g))
bF=0
*_u8(a,uint32(bD+bE+k))=uint8(bF)
bG= *_i32(a,uint32(g))
*_i32(a,uint32(g))=bG+k
k:bH= *_i32(a,uint32(l1)+72)
bI= *_i32(a,uint32(l1)+68)
*_i32(a,uint32(b)+20)=bI
*_i32(a,uint32(b)+16)=bH+20
Fn9948(m,b+120,9342319,b+16)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
h=b+120
w=6
Z= *_i32(a,uint32(h)+4)
if Z==0{goto f
}
aa= *_i32(a,uint32(h))
if aa==0{goto f
}
if uint32(Z-1)<uint32(w+aa){goto f
}
bK= *_i32(a,uint32(h)+8)
ab=bK
ac=aa
m:base.MemoryCopy(m,ab+ac,int32(9782703),w)
bN= *_i32(a,uint32(h)+8)
bO= *_i32(a,uint32(h))
bP=0
*_u8(a,uint32(bN+bO+w))=uint8(bP)
bQ= *_i32(a,uint32(h))
*_i32(a,uint32(h))=bQ+w
bR= *_i32(a,uint32(l0))
bS= *_i32(a,uint32(b)+128)
*_i32(a,uint32(b))=bS
Fn9881(m,bR,8635152,b)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU= *_i32(a,uint32(l0))
Fn9882(m,bU)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW= *_i32(a,uint32(b)+128)
Fn38023(m,bW)
a=m.M
m.G0=b+144
return
b:aM= *_i32(a,uint32(c)+8)
ae=1029
n=Fn38025(m,aM,y+ae)
a=m.M
*_i32(a,uint32(c)+8)=n
aN= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=aN+ae
af= *_i32(a,uint32(c))
if af!=0{A=n
B=af
goto h
}
ag=0
*_u8(a,uint32(n))=uint8(ag)
A=n
B=ag
goto h
a:return
c:aY= *_i32(a,uint32(d)+8)
ah=1041
p=Fn38025(m,aY,C+ah)
a=m.M
*_i32(a,uint32(d)+8)=p
aZ= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=aZ+ah
ai= *_i32(a,uint32(d))
if ai!=0{E=p
F=ai
goto i
}
aj=0
*_u8(a,uint32(p))=uint8(aj)
E=p
F=aj
goto i
o:ak=ad
t:e=b+120
q=13
G= *_i32(a,uint32(e)+4)
if G==0{goto g
}
H= *_i32(a,uint32(e))
if H==0{goto g
}
if uint32(G-1)<uint32(q+H){goto g
}
a5= *_i32(a,uint32(e)+8)
I=a5
J=H
n:base.MemoryCopy(m,I+J,int32(9359115),q)
a8= *_i32(a,uint32(e)+8)
a9= *_i32(a,uint32(e))
ba=0
*_u8(a,uint32(a8+a9+q))=uint8(ba)
bb= *_i32(a,uint32(e))
*_i32(a,uint32(e))=bb+q
K=1
ao=ak+K
bc=int32(*_u16(a,uint32(l1)+28))
if uint32(ao)<uint32(int32(uint32(bc)>>(uint(K)%32))-K){ak=ao
goto t
}
goto p
g:a6= *_i32(a,uint32(e)+8)
al=1037
r=Fn38025(m,a6,G+al)
a=m.M
*_i32(a,uint32(e)+8)=r
a7= *_i32(a,uint32(e)+4)
*_i32(a,uint32(e)+4)=a7+al
am= *_i32(a,uint32(e))
if am!=0{I=r
J=am
goto n
}
an=0
*_u8(a,uint32(r))=uint8(an)
I=r
J=an
goto n
d:be= *_i32(a,uint32(f)+8)
ap=1034
t=Fn38025(m,be,L+ap)
a=m.M
*_i32(a,uint32(f)+8)=t
bf= *_i32(a,uint32(f)+4)
*_i32(a,uint32(f)+4)=bf+ap
aq= *_i32(a,uint32(f))
if aq!=0{O=t
P=aq
goto j
}
ar=0
*_u8(a,uint32(t))=uint8(ar)
O=t
P=ar
goto j
q:i=Fn38022(m,8)
a=m.M
*_i64(a,uint32(i))=0
bn= *_i32(a,uint32(l1)+12)
R=99999
Fn9870(m,9843598,bn+20,i,R)
a=m.M
j=Fn9951(m)
a=m.M
bo= *_i32(a,uint32(i))
at=bo-1
if R<at{goto u
}
u=at
v:au=0
if au<u{goto w
}
x:br= *_i32(a,uint32(i)+4)
bs= *_i32(a,uint32(br+u<<2))
Fn9941(m,j,bs,0)
a=m.M
T=0
bt= *_i32(a,uint32(i))
if T<bt{goto y
}
z:aA= *_i32(a,uint32(i)+4)
if aA!=0{goto A
}
B:Fn38023(m,i)
a=m.M
bx= *_i32(a,uint32(j)+8)
*_i32(a,uint32(b)+32)=bx
Fn9948(m,b+120,9571804,b+32)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
bz= *_i32(a,uint32(j)+12)
aB=bz-1
*_i32(a,uint32(j)+12)=aB
if aB==0{goto C
}
D:goto k
u:u=R
goto v
w:av=u-au
S=0
E:bp= *_i32(a,uint32(i)+4)
bq= *_i32(a,uint32(bp+S))
aw=0
Fn9941(m,j,bq,aw)
a=m.M
Fn9941(m,j,9357855,aw)
a=m.M
ax=av-1
if ax!=0{av=ax
S=S+4
goto E
}
goto x
y:U=T
ay=T
F:bu= *_i32(a,uint32(i)+4)
bv= *_i32(a,uint32(bu+U))
Fn38023(m,bv)
a=m.M
az=ay+1
bw= *_i32(a,uint32(i))
if az<bw{U=U+4
ay=az
goto F
}
goto z
A:Fn38023(m,aA)
a=m.M
goto B
C:aC= *_i32(a,uint32(j)+8)
if aC!=0{goto G
}
H:Fn38023(m,j)
a=m.M
goto D
G:Fn38023(m,aC)
a=m.M
goto H
e:bB= *_i32(a,uint32(g)+8)
aD=k+1024
v=Fn38025(m,bB,V+aD)
a=m.M
*_i32(a,uint32(g)+8)=v
bC= *_i32(a,uint32(g)+4)
*_i32(a,uint32(g)+4)=bC+aD
aE= *_i32(a,uint32(g))
if aE!=0{X=v
Y=aE
goto l
}
aF=0
*_u8(a,uint32(v))=uint8(aF)
X=v
Y=aF
goto l
r:base.MemoryCopy(m,X+Y,Q+20,k)
goto s
f:bL= *_i32(a,uint32(h)+8)
aG=1030
x=Fn38025(m,bL,Z+aG)
a=m.M
*_i32(a,uint32(h)+8)=x
bM= *_i32(a,uint32(h)+4)
*_i32(a,uint32(h)+4)=bM+aG
aH= *_i32(a,uint32(h))
if aH!=0{ab=x
ac=aH
goto m
}
aI=0
*_u8(a,uint32(x))=uint8(aI)
ab=x
ac=aI
goto m
}
func Fn10476(m*base.Module,l0 int32,l1 int32){a:=m.M
var aO,d,aP,aQ,aR,aS,F,b,aT,aU,al,aV,n,G,aW,H int32
var aX,aY,c,aZ,a0,I,J,e,a1,f,K,am,an,ao,L,N int32
var t,ap,O,aq,P,Q,u,ar,R,as,v,S,w,at,T,au int32
var U,av,g,h,i,o,a2,V,x,y,W,aw,X,ax,ay,Y int32
var z,A,Z,az,aA,aB,aa,B,ab,aC,ac,aD,aE,ad,j,l int32
var a3,r,a4,aF,a5,a6,C,aG,a7,a8,aH,ae,af,a9,aI,ba int32
var D,E,bb,bc,aJ,ag,k,ah,s,bd,ai,be,aK,aL,aj,p int32
var bf,bg,bh,aM,bi,bj int32
var q,aN,ak int64
_=bf
aO=m.G0
d=aO-32
m.G0=d
*_i64(a,uint32(d)+16)=0
aP= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(d))=d+28
*_i32(a,uint32(d)+4)=d+24
*_i32(a,uint32(d)+8)=d+16
aQ=Fn11538(m,aP,8784306,d)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
if aQ== -1{goto c
}
aS= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(aS-32))
if F!=0{goto n
}
o:Fn13880(m,8521288,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
c:m.G0=d+32
return
a:return
p:aU=int32(*_u8(a,uint32(F)+14))
if aU==1{goto q
}
n= *_i32(a,uint32(d)+24)
if n==0{goto r
}
G= *_i32(a,uint32(d)+28)
aW=int32(*_u8(a,uint32(G+n-1)))
if aW==47{goto s
}
H=Fn11465(m,n,1,2)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if n!=0{goto t
}
u:aY=47
*_u16(a,uint32(H+n))=uint16(aY)
c=H
v:aZ= *_i32(a,uint32(d)+16)
a0=int32(*_u8(a,uint32(b)+24))
if a0&2!=0{goto w
}
if c==0{goto x
}
e=Fn37997(m,c)
a=m.M
a1=int32(*_u8(a,uint32(c+e-1)))
if a1!=47{goto y
}
r=0
z:a4=m.G0
aF=a4-16
m.G0=aF
if b!=0{goto A
}
C=0
B:m.G0=aF+16
if C==0{goto C
}
if r!=0{goto D
}
aG=c
E:q=Fn37418(m,b,-1,aG,C,aZ)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
Fn38023(m,r)
a=m.M
if q<0{goto F
}
aH=3
ae=1107230720
af=0
a9=Fn37387(m,b,q,af,af)
a=m.M
if a9==af{aj= -1
goto g
}
aI= *_i32(a,uint32(b)+24)
if aI&2!=0{goto G
}
if aI&8!=0{goto H
}
ba= *_i32(a,uint32(b)+64)
D=ba+base.I32_wrap_i64(q)<<4
E= *_i32(a,uint32(D))
if E==0{goto I
}
bb= *_i32(a,uint32(E)+68)
bc=int32(*_u8(a,uint32(E)+9))
aJ=bb
ag=bc
J:k= *_i32(a,uint32(D)+4)
if base.B2i32(aH==ag)&base.B2i32(ae==aJ)==0{goto K
}
ai=0
if k==ai{aj=ai
goto g
}
be= *_i32(a,uint32(k))
aK=be& -17
*_i32(a,uint32(k))=aK
if aK==0{goto L
}
*_i32(a,uint32(k)+68)=ae
*_u8(a,uint32(k+9))=uint8(ag)
aj=ai
g:p=aj
d:if 0<=p{aN=q
goto M
}
bf=Fn37376(m,b,q)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
f:aN= -1
M:ak=aN
N:bh= *_i32(a,uint32(l0)+16)
*_i64(a,uint32(bh-16))=ak
if ak== -1{goto O
}
if b!=0{goto P
}
Q:aM=3
R: *_i32(a,uint32(l1)+8)=aM
bi= *_i32(a,uint32(d)+28)
if c==bi{goto c
}
Fn11415(m,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto c
n:b= *_i32(a,uint32(F))
if b!=0{goto p
}
goto o
q:al=0
Fn13876(m,al,9049254,al)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
goto c
r: *_i32(a,uint32(l1)+8)=2
goto c
s:c=G
goto v
t:base.MemoryCopy(m,H,G,n)
goto u
w:I=b+8
if I!=0{goto S
}
T:goto f
S: *_i32(a,uint32(I)+4)=0
*_i32(a,uint32(I))=25
goto T
x:J=b+8
if J!=0{goto U
}
V:goto f
U: *_i32(a,uint32(J)+4)=0
*_i32(a,uint32(J))=18
goto V
y:if uint32(e)<=4294967293{goto W
}
X:K=b+8
if K!=0{goto Y
}
Z:goto f
aa:if(f^c)&3!=0{goto ab
}
am=0
an=base.B2i32(e!=am)
if c&3==am{goto ac
}
if e==0{goto ad
}
ao=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(f))=uint8(ao)
if ao==0{goto ae
}
L=1
N=f+L
t=e-L
ap=0
O=c+L
if O&3==ap{goto h
}
if t==0{goto h
}
aq=int32(*_u8(a,uint32(O)))
*_u8(a,uint32(N))=uint8(aq)
if aq==0{j=t
l=N
goto b
}
P=2
Q=f+P
u=e-P
ar=0
R=c+P
if R&3==ar{goto i
}
if u==0{goto i
}
as=int32(*_u8(a,uint32(R)))
*_u8(a,uint32(Q))=uint8(as)
if as==0{j=u
l=Q
goto b
}
v=3
S=f+v
w=e-v
at=0
T=c+v
if T&v==at{goto j
}
if w==0{goto j
}
au=int32(*_u8(a,uint32(T)))
*_u8(a,uint32(S))=uint8(au)
if au==0{j=w
l=S
goto b
}
U=4
av=e-U
g=av
h=f+U
i=c+U
o=base.B2i32(av!=0)
e:if o==0{ad=h
goto k
}
a2=int32(*_u8(a,uint32(i)))
if a2==0{goto af
}
if uint32(g)<4{z=g
A=h
Z=i
goto l
}
V=g
x=h
y=i
ag:W= *_i32(a,uint32(y))
aw= -2139062144
if(16843008-W|W)&aw!=aw{az=V
aA=x
aB=y
goto ah
}
*_i32(a,uint32(x))=W
X=4
ax=x+X
ay=y+X
Y=V-X
if 3<uint32(Y){V=Y
x=ax
y=ay
goto ag
}
z=Y
A=ax
Z=ay
l:if z==0{ad=A
goto k
}
az=z
aA=A
aB=Z
ah:aa=az
B=aA
ab=aB
ai:aC=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(B))=uint8(aC)
if aC==0{goto aj
}
ac=1
aD=B+ac
aE=aa-ac
if aE!=0{aa=aE
B=aD
ab=ab+ac
goto ai
}
ad=aD
k:j=0
l=ad
b:if j!=0{goto ak
}
al:a3=47
*_u16(a,uint32(f+e))=uint16(a3)
r=f
goto z
W:f=Fn38022(m,e+2)
a=m.M
if f!=0{goto aa
}
goto X
Y: *_i32(a,uint32(K)+4)=0
*_i32(a,uint32(K))=14
goto Z
ab:z=e
A=f
Z=c
goto l
ac:g=e
h=f
i=c
o=an
goto e
ad:g=e
h=f
i=c
o=an
goto e
ae:j=e
l=f
goto b
h:g=t
h=N
i=O
o=base.B2i32(t!=ap)
goto e
i:g=u
h=Q
i=R
o=base.B2i32(u!=ar)
goto e
j:g=w
h=S
i=T
o=base.B2i32(w!=at)
goto e
af:j=g
l=h
goto b
aj:j=aa
l=B
goto b
ak:base.MemoryFill(m,l,int32(0),j)
goto al
A:a5=Fn37451(m,0,b+8)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
C=a5
goto B
C:Fn38023(m,r)
a=m.M
goto f
D:aG=r
goto E
F:Fn37479(m,C)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
ak=q
goto N
G:Fn37398(m,b+8,25,0)
a=m.M
p= -1
goto d
H:Fn37398(m,b+8,34,0)
a=m.M
p= -1
goto d
I:aJ= -2118778880
ag=3
goto J
K:if k!=0{s=k
goto m
}
ah=Fn37381(m,E)
a=m.M
*_i32(a,uint32(D)+4)=ah
if ah!=0{s=ah
goto m
}
Fn37398(m,b+8,14,0)
a=m.M
p= -1
goto d
m: *_i32(a,uint32(s)+68)=ae
*_u8(a,uint32(s+9))=uint8(aH)
bd= *_i32(a,uint32(s))
*_i32(a,uint32(s))=bd|16
p=0
goto d
L:Fn37383(m,k)
a=m.M
aL=0
*_i32(a,uint32(D)+4)=aL
p=aL
goto d
O:aM=2
goto R
P:Fn37396(m,b+8)
a=m.M
goto Q
}
func Fn11670(m*base.Module,l0 int32){a:=m.M
var B,C,D,b,c,n,k,o,E,F,p,G,q,H,r,I int32
var J,s,K,l,t,L,N,u,O,P,Q,i,R,S,v,T int32
var e,U,V,w,W,f,X,Y,x,Z,aa,ab,ac,ad,ae,af int32
var ag,ah,g,ai,aj,y,ak,j,h,al,am,z,an,d,A,ao int32
B=m.G0
C=m.G4
if B-C<65536{goto h
}
D=m.G0
m.G0=D-32
if l0==0{goto b
}
b=l0
i:c=int32(*_u16(a,uint32(b)))
if 256<=uint32(c){goto j
}
if c==64{goto k
}
if 128<=uint32(c){goto l
}
if c!=65{goto m
}
i= *_i32(a,uint32(b)+8)
R=int32(*_u8(a,uint32(i)+4))
if R&64!=0{goto b
}
S= *_i32(a,uint32(i))
v=S-1
*_i32(a,uint32(i))=v
if v!=0{goto b
}
Fn11415(m,i)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
g:ao=m.G0
m.G0=ao+32
return
h:base.Wasm_trap_unreachable()
for{}
b:goto g
c:A= *_i32(a,uint32(b+d))
if A!=0{b=A
goto i
}
goto b
j:n=8
if uint32(c)<512{d=n
goto c
}
k=b+12
o=int32(uint32(c)>>8)-1
n:E= *_i32(a,uint32(k))
Fn11670(m,E)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
p=o-1
if p!=0{k=k+4
o=p
goto n
}
d=n
goto c
a:return
k:G=int32(*_u8(a,uint32(b)+17))
if G==0{goto b
}
q= *_i32(a,uint32(b)+8)
H= *_i32(a,uint32(q))
r=H-1
*_i32(a,uint32(q))=r
if r!=0{goto b
}
I= *_i32(a,uint32(b)+8)
Fn13802(m,I)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto g
l:s=12
K= *_i32(a,uint32(b)+8)
switch K{case 0:goto b
case 1:d=s
goto c
default:}
l=b+16
t=1
o:L= *_i32(a,uint32(l))
Fn11670(m,L)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
u=t+1
O= *_i32(a,uint32(b)+8)
if uint32(u)<uint32(O){l=l+4
t=u
goto o
}
d=s
goto c
p:if 64<=uint32(c){goto q
}
if c!=3{goto b
}
g= *_i32(a,uint32(b)+8)
if g==0{goto d
}
ai=int32(*_u8(a,uint32(g)+4))
if ai&64!=0{goto d
}
aj= *_i32(a,uint32(g))
y=aj-1
*_i32(a,uint32(g))=y
if y!=0{goto d
}
Fn11415(m,g)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
d:j=16
h= *_i32(a,uint32(b)+12)
if h==0{d=j
goto c
}
al=int32(*_u8(a,uint32(h)+4))
if al&64!=0{d=j
goto c
}
am= *_i32(a,uint32(h))
z=am-1
*_i32(a,uint32(h))=z
if z!=0{d=j
goto c
}
Fn11415(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d=j
goto c
m:if c!=66{goto p
}
P= *_i32(a,uint32(b)+8)
Fn13619(m,P)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
q:if uint32(c)<68{goto b
}
e= *_i32(a,uint32(b)+20)
if e==0{goto e
}
U=int32(*_u8(a,uint32(e)+4))
if U&64!=0{goto e
}
V= *_i32(a,uint32(e))
w=V-1
*_i32(a,uint32(e))=w
if w!=0{goto e
}
Fn11415(m,e)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e:f= *_i32(a,uint32(b)+16)
if f==0{goto f
}
X=int32(*_u8(a,uint32(f)+4))
if X&64!=0{goto f
}
Y= *_i32(a,uint32(f))
x=Y-1
*_i32(a,uint32(f))=x
if x!=0{goto f
}
Fn11415(m,f)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
f:aa= *_i32(a,uint32(b)+24)
Fn11670(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *_i32(a,uint32(b)+28)
Fn11670(m,ac)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+32)
Fn11670(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+36)
Fn11670(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
d=40
goto c
}
func Fn11708(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var A,f,B,C,D,E,F,k,G,n,H,I,J,K,b,o int32
var p,L,g,q,N,O,P,Q,r,e,s,R,h,S,T,i int32
var t,u,c,d,v,l,w,j,x,y,z,U,V,W int32
_=V
A=m.G0
f=A-16
m.G0=f
B= *_i32(a,uint32(l0))
if B==0{goto d
}
e:n=l2*24+32
if l3&1!=0{goto f
}
J=Fn11462(m,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
b=J
g:o= *_i32(a,uint32(l1)+4)
p=o&64
if(int32(uint32(o)>>7)^l3)&1==0{goto h
}
if p!=0{goto i
}
g= *_i32(a,uint32(l1)+16)
q=(g+28)& -8
if l3&1!=0{goto j
}
P=Fn11462(m,q)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r=22
e=P
k: *_i32(a,uint32(e)+16)=g
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e)+4)=r
*_i32(a,uint32(e))=1
s=e+20
if g!=0{goto l
}
m:R=0
*_u8(a,uint32(g+s))=uint8(R)
h=e
b: *_i32(a,uint32(b))=h
S=Fn13712(m,h,l3&1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(b)+24)=l2
*_i32(a,uint32(b)+20)=l4
*_i32(a,uint32(b)+16)=l5
*_i32(a,uint32(b)+12)=l3
i=0
*_i32(a,uint32(b)+8)=i
*_i32(a,uint32(b)+4)=S
if l2==i{goto c
}
t=l2&3
if 4<=uint32(l2){goto n
}
w=i
o:j=w*24+b+48
x=t
p:y=0
*_i32(a,uint32(j))=y
*_i32(a,uint32(j-16))=y
z=x-1
if z!=0{j=j+24
x=z
goto p
}
c:U= *_i32(a,uint32(l0))
*_i32(a,uint32(f)+8)=13
*_i32(a,uint32(f))=b
V=Fn13301(m,U,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
m.G0=f+16
return b
d:if l3&1!=0{goto q
}
E=Fn11440(m)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
k=E
r: *_i32(a,uint32(l0))=k
Fn13253(m,k,8,8653,l3&1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto e
q:C=Fn11413(m,56)
a=m.M
D=m.ExcPending
if D==0{k=C
goto r
}
a:return 0
f:H=Fn11413(m,n)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
b=H
goto g
h:if p==0{L= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=L+1
h=l1
goto b
}
h=l1
goto b
i:h=l1
goto b
j:N=Fn11413(m,q)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
r=150
e=N
goto k
l:base.MemoryCopy(m,s,l1+20,g)
goto m
n:u=i
c=b
s:d=0
*_i32(a,uint32(c+120))=d
*_i32(a,uint32(c+104))=d
v=c+96
*_i32(a,uint32(v))=d
*_i32(a,uint32(c+80))=d
*_i32(a,uint32(c+72))=d
*_i32(a,uint32(c+56))=d
*_i32(a,uint32(c+48))=d
*_i32(a,uint32(c+32))=d
l=u+4
if l2&-4!=l{u=l
c=v
goto s
}
if t==0{goto c
}
w=l
goto o
}
func Fn11881(m*base.Module,l0 int32,l1 int32){a:=m.M
var ad,ae,af,c,F,G,e,n,ag,H,b,o,ah,I,p,J int32
var g,h,K,ai,aj,L,q,N,r,i,j,ak,al,am,an,ao int32
var ap,s,t,aq,O,u,v,w,P,Q,R,x,S,y,ar,as int32
var at,d,f,au,z,T,av,aw,U,ax,k,ay,A,V,az,aA int32
var aB,aC,W,aD,aE,B,l,aF,aG,aH,aI,aJ,C,X,aK,aL int32
var aM,aN,aO,Y,aP,aQ,aR,aS,aT,aU,Z,D,aa,aV,aW,ab int32
var ac,aX,aY,E,aZ int64
_,_,_,_=ar,aB,aN,aX
ad=m.G0
ae=m.G4
if ad-ae<65536{goto i
}
af=m.G0
c=af+ -64
m.G0=c
if l1==0{goto a
}
F=int32(*_u16(a,uint32(l1)))
if F==256{goto j
}
d=l1
f=F
k:if f&128!=0{goto l
}
switch f-69{case 0:goto m
default:case 3:goto n
}
if f&64!=0{goto a
}
Z=int32(uint32(f)>>8)
if Z==0{goto a
}
D=d+8
aa=Z
o:aV= *_i32(a,uint32(D))
Fn11881(m,l0,aV)
a=m.M
aW=m.ExcPending
if aW!=0{goto b
}
ab=aa-1
if ab!=0{D=D+4
aa=ab
goto o
}
a:m.G0=c- -64
return
i:base.Wasm_trap_unreachable()
for{}
j:G=l1
p:e= *_i32(a,uint32(G)+8)
n=int32(*_u16(a,uint32(e)))
if n!=64{goto d
}
ag=int32(*_u8(a,uint32(e)+16))
if ag!=6{goto d
}
H= *(*int32)(unsafe.Add(a,_consts[61]))
b= *_i32(a,uint32(e)+8)
ac= *_i64(a,uint32(b)+8)
if ac==0{goto q
}
E=ac
r:o= *_i32(a,uint32(H)+16)
ah= *_i32(a,uint32(H)+12)
I= *_i32(a,uint32(o+(ah|base.I32_wrap_i64(E))<<2))
if I== -1{goto s
}
p=I+o
J= *_i32(a,uint32(p)+24)
if J==b{r=p
goto e
}
g=p
h=J
t:aZ= *_i64(a,uint32(g)+16)
if aZ!=E{goto c
}
if h==0{goto c
}
K= *_i32(a,uint32(h)+16)
ai= *_i32(a,uint32(b)+16)
if K!=ai{goto c
}
aj=Fn37983(m,h+20,b+20,K)
a=m.M
if aj==0{r=g
goto e
}
c:L= *_i32(a,uint32(g)+12)
if L== -1{goto u
}
q=L+o
N= *_i32(a,uint32(q)+24)
if N!=b{g=q
h=N
goto t
}
r=q
e:i=r
f:if i!=0{goto v
}
ap= *(*int32)(unsafe.Add(a,_consts[62]))
s= *_i32(a,uint32(ap)+88)
if b==s{goto a
}
t= *_i32(a,uint32(b)+16)
aq= *_i32(a,uint32(s)+16)
if t==aq{goto w
}
x:ar=Fn13298(m,l0,b)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
goto a
y:d=e
f=n
goto k
d:at=1
*_u8(a,uint32(l0)+56)=uint8(at)
if n==256{G=e
goto p
}
goto y
q:aX=Fn13772(m,b)
a=m.M
aY= *_i64(a,uint32(b)+8)
E=aY
goto r
s:i=0
goto f
u:i=0
goto f
v:j= *_i32(a,uint32(i))
ak=int32(*_u8(a,uint32(j)+9))
if ak!=1{goto a
}
al= *_i32(a,uint32(j))
am= *_i32(a,uint32(j)+4)
an=m.T0[am].(func(*base.Module,int32)int32)(m,al)
a=m.M
ao=m.ExcPending
if ao==0{*_u8(a,uint32(j)+9)=uint8(an)
goto a
}
b:return
w:O=20
u=0
if t==u{y=u
goto g
}
v=b+O
w=s+O
P=t
z:Q=int32(*_u8(a,uint32(v)))
R=int32(*_u8(a,uint32(w)))
if Q==R{goto A
}
y=Q-R
g:if y==0{goto a
}
goto x
A:x=1
S=P-x
if S!=0{v=v+x
w=w+x
P=S
goto z
}
y=u
goto g
l:au= *_i32(a,uint32(d)+8)
if au==0{goto a
}
z=d+12
T=0
B:av= *_i32(a,uint32(z))
Fn11881(m,l0,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
U=T+1
ax= *_i32(a,uint32(d)+8)
if uint32(U)<uint32(ax){z=z+4
T=U
goto B
}
goto a
n:aE= *_i32(a,uint32(d)+32)
B=0
l= *_i32(a,uint32(d)+24)
aF= *_i32(a,uint32(l)+8)
Fn13253(m,c,aF,B,B)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
aH=0
*_u8(a,uint32(c)+56)=uint8(aH)
Fn11881(m,c,aE)
a=m.M
aI=m.ExcPending
if aI!=0{goto b
}
aJ= *_i32(a,uint32(l)+8)
if aJ!=0{goto C
}
D:aQ=int32(*_u8(a,uint32(c)+56))
if aQ==1{goto E
}
F:aS= *_i32(a,uint32(c)+24)
if aS!=0{goto G
}
h:Fn13313(m,c)
a=m.M
aU=m.ExcPending
if aU!=0{goto b
}
goto a
m:k= *_i32(a,uint32(d)+28)
if k==0{goto a
}
ay= *_i32(a,uint32(k)+8)
if ay==0{goto a
}
A=k+12
V=0
H:az= *_i32(a,uint32(A))
aA= *_i32(a,uint32(az)+8)
aB=Fn13298(m,l0,aA)
a=m.M
aC=m.ExcPending
if aC!=0{goto b
}
W=V+1
aD= *_i32(a,uint32(k)+8)
if uint32(W)<uint32(aD){A=A+4
V=W
goto H
}
goto a
C:C=l+12
X=B
I:aK= *_i32(a,uint32(C))
aL= *_i32(a,uint32(aK)+12)
aM= *_i32(a,uint32(aL)+8)
aN=Fn13309(m,c,aM)
a=m.M
aO=m.ExcPending
if aO!=0{goto b
}
Y=X+1
aP= *_i32(a,uint32(l)+8)
if uint32(Y)<uint32(aP){C=C+4
X=Y
goto I
}
goto D
E:aR=1
*_u8(a,uint32(l0)+56)=uint8(aR)
goto F
G:Fn13322(m,l0,c,0)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
goto h
goto h
}
func Fn12300(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var x,h,i,o,p,q,b,j,y,z,A,d,B,C,D,E int32
var r,F,s,G,H,I,J,K,e,L,N,O,P,Q,t,R int32
var S,c,f,T,u,U,V,W,X,k,Y,g,Z,aa,ab,v int32
var ac,ad,l,ae,af,n,w,ag,ah,ai,aj int32
*_i32(a,uint32(l0))=l1
x= *_i32(a,uint32(l1)+4)
h=l0+x
i=int32(*_u8(a,uint32(h)+8))
if i==7{goto g
}
if i==10{goto h
}
b=h
j=i
i:if j!=8{goto j
}
d= *_i32(a,uint32(b))
B= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B+1
C= *_i32(a,uint32(l1)+32)
Fn12278(m,d,0,C,l1,l0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *_i32(a,uint32(d))
r=E-1
*_i32(a,uint32(d))=r
if r!=0{goto b
}
Fn13596(m,d)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
b:aj= *_i32(a,uint32(l0))
return aj+56
d:ah=int32(*_u8(a,uint32(l1)+27))
if ah==0{goto b
}
ai= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ai)+8)=1
goto b
c:f= *_i32(a,uint32(c))
T= *_i32(a,uint32(f))
if uint32(T)<2{goto k
}
u=Fn13279(m,f)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(c)+8)=775
*_i32(a,uint32(c))=u
V=int32(*_u8(a,uint32(f)+4))
if V&64!=0{k=u
goto f
}
W= *_i32(a,uint32(f))
*_i32(a,uint32(f))=W-1
X= *_i32(a,uint32(c))
k=X
f:Y= *_i32(a,uint32(l1)+32)
g=Fn13301(m,k,Y)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if g==0{goto l
}
ab=int32(*_u8(a,uint32(g)+9))
if ab!=0{goto m
}
n:ad=int32(*_u8(a,uint32(l1)+27))
if ad==0{goto b
}
l= *_i32(a,uint32(g))
ae= *_i32(a,uint32(g)+4)
af= *_i32(a,uint32(l1)+12)
n=l0+af
w= *_i32(a,uint32(g)+8)
*_i32(a,uint32(n)+8)=w
*_i32(a,uint32(n)+4)=ae
*_i32(a,uint32(n))=l
if w&65280==0{goto b
}
ag= *_i32(a,uint32(l))
*_i32(a,uint32(l))=ag+1
goto b
g:c=h
goto c
h:o= *_i32(a,uint32(h))
p=o+8
q=int32(*_u8(a,uint32(o)+16))
if q==7{c=p
goto c
}
b=p
j=q
goto i
o:if uint32(j)<=2{goto p
}
Fn12279(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto d
j:if j!=6{goto o
}
Fn12288(m)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=int32(*_u8(a,uint32(l1)+27))
if z&6==0{goto b
}
A= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+A)+8)=0
goto b
a:return 0
p:if i!=10{goto e
}
s= *_i32(a,uint32(h))
G= *_i32(a,uint32(s)+24)
if G==0{goto e
}
H=Fn12087(m,s)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if H!=0{goto e
}
J=int32(*_u8(a,uint32(l1)+27))
if J&6==0{goto b
}
K= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+K)+8)=0
goto b
e:e=Fn13254(m)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(b))=e
N=int32(*_u8(a,uint32(b)+8))
*_i32(a,uint32(b)+8)=775
if N!=2{c=b
goto c
}
O= *_i32(a,uint32(e))
*_i32(a,uint32(e))=O+1
Fn13870(m,8192,9041323,0)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(e))
t=Q-1
*_i32(a,uint32(e))=t
if t!=0{c=b
goto c
}
Fn13315(m,e)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto d
k:k=f
goto f
l:Fn12079(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto d
m:v= *_i32(a,uint32(g))
ac= *_i32(a,uint32(v))
*_i32(a,uint32(v))=ac+1
goto n
}
func Fn12313(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,L,g,N,O,c,n,o,P,Q,e,p,q,R int32
var r,s,S,h,T,U,i,V,W,X,Y,Z,aa,b,t,ab int32
var ac,u,ad,ae,v,af,ag,ah,w,ai,aj,d,x,y,z,ak int32
var j,A,al,f,am,B,C,D,an,k,ao,E,ap,F,aq,ar int32
var as,l,at,G,au,H,av,aw,ax,ay int32
var az int64
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+4)
g=l0+L
N=int32(*_u8(a,uint32(g)+8))
if N==12{goto k
}
c=g
l:n= *_i32(a,uint32(l1)+32)
o=l0+n
P=int32(*_u8(a,uint32(o)+8))
if P==0{goto m
}
e=o
n:p=int32(*_u8(a,uint32(c)+8))
if p!=8{goto o
}
r=c
p:s= *_i32(a,uint32(r))
S= *_i32(a,uint32(l1)+8)
h=l0+S
T=int32(*_u8(a,uint32(h)+8))
if T==6{goto q
}
i=Fn13649(m,h)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if i!=0{b=i
t=i
goto d
}
W=int32(*_u8(a,uint32(l1)+27))
if W&6==0{goto b
}
X= *_i32(a,uint32(l1)+12)
C=X
D=0
r: *_i32(a,uint32(l0+C)+8)=D
b:an= *_i32(a,uint32(l1)+8)
k=l0+an
ao=int32(*_u8(a,uint32(k)+9))
if ao==0{goto e
}
E= *_i32(a,uint32(k))
ap= *_i32(a,uint32(E))
F=ap-1
*_i32(a,uint32(E))=F
if F!=0{goto e
}
aq= *_i32(a,uint32(k))
Fn13802(m,aq)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
e:as= *_i32(a,uint32(l1)+4)
l=l0+as
at=int32(*_u8(a,uint32(l)+9))
if at==0{goto f
}
G= *_i32(a,uint32(l))
au= *_i32(a,uint32(G))
H=au-1
*_i32(a,uint32(G))=H
if H!=0{goto f
}
av= *_i32(a,uint32(l))
Fn13802(m,av)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
f:ax= *_i32(a,uint32(l0))
ay=m.G0
m.G0=ay+32
return ax+56
j:base.Wasm_trap_unreachable()
for{}
k:O= *_i32(a,uint32(g))
c=O
goto l
m:Fn12090(m,n,l0)
a=m.M
Q=m.ExcPending
if Q==0{e=28089048
goto n
}
a:return 0
g:x= *_i32(a,uint32(d)+8)
if x&65280==0{f=d
goto h
}
if x&255==10{goto s
}
j=d
t:A= *_i32(a,uint32(j))
al= *_i32(a,uint32(A))
*_i32(a,uint32(A))=al+1
f=j
h:am= *_i32(a,uint32(f)+8)
B= *_i32(a,uint32(l1)+12)
az= *_i64(a,uint32(f))
*_i64(a,uint32(l0+B))=az
C=B
D=am
goto r
d:ab=int32(*_u8(a,uint32(e)+8))
if ab==10{goto u
}
u=e
v:ad= *_i32(a,uint32(s)+20)
ae= *_i32(a,uint32(ad)+24)
v=m.T0[ae].(func(*base.Module,int32,int32,int32,int32)int32)(m,s,t,u,0)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if b==0{goto c
}
ag=int32(*_u8(a,uint32(b)+4))
if ag&64!=0{goto c
}
ah= *_i32(a,uint32(b))
w=ah-1
*_i32(a,uint32(b))=w
if w!=0{goto c
}
Fn11415(m,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
c:aj=int32(*_u8(a,uint32(l1)+27))
if aj==0{goto b
}
if v==0{goto b
}
d=v
goto g
i:Y= *_i32(a,uint32(l1)+8)
Fn12307(m,c,l0+Y,l1,l0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=int32(*_u8(a,uint32(l1)+27))
if aa==0{goto b
}
d=28089048
goto g
o:if p!=10{goto i
}
q= *_i32(a,uint32(c))
R=int32(*_u8(a,uint32(q)+16))
if R!=8{goto i
}
r=q+8
goto p
q:U= *_i32(a,uint32(h))
b=0
t=U
goto d
u:ac= *_i32(a,uint32(e))
u=ac+8
goto v
s:y= *_i32(a,uint32(d))
z=y+8
ak=int32(*_u8(a,uint32(y)+17))
if ak==0{f=z
goto h
}
j=z
goto t
}
func Fn12333(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,L,N,d,k,l,O,n,o,p,q,r,P,Q int32
var f,s,R,t,u,S,T,v,U,V,g,W,X,h,Y,w int32
var Z,x,aa,ab,ac,ad,b,y,ae,af,z,ag,ah,ai,A,aj int32
var ak,c,B,C,D,al,i,E,am,e,an,F,ao,ap,j,aq int32
var G,ar,H,as,at,au,av int32
var aw int64
I=m.G0
J=m.G4
if I-J<65536{goto h
}
K=m.G0
m.G0=K-32
*_i32(a,uint32(l0))=l1
L= *_i32(a,uint32(l1)+32)
N= *_i32(a,uint32(l1)+4)
d=l0+N
k=int32(*_u8(a,uint32(d)+8))
if k!=8{goto i
}
n=d
j:o= *_i32(a,uint32(n))
p= *_i32(a,uint32(l1)+8)
q=l0+p
r=int32(*_u8(a,uint32(q)+8))
if r==0{goto k
}
f=q
s=r
l:if s&255!=6{goto m
}
R= *_i32(a,uint32(f))
b=0
y=R
n:ae= *_i32(a,uint32(o)+20)
af= *_i32(a,uint32(ae)+24)
z=m.T0[af].(func(*base.Module,int32,int32,int32,int32)int32)(m,o,y,l0+L,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if b==0{goto c
}
ah=int32(*_u8(a,uint32(b)+4))
if ah&64!=0{goto c
}
ai= *_i32(a,uint32(b))
A=ai-1
*_i32(a,uint32(b))=A
if A!=0{goto c
}
Fn11415(m,b)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c:ak=int32(*_u8(a,uint32(l1)+27))
if ak==0{goto d
}
if z==0{goto d
}
c=z
o:B= *_i32(a,uint32(c)+8)
if B&65280==0{e=c
goto e
}
if B&255==10{goto p
}
i=c
q:E= *_i32(a,uint32(i))
am= *_i32(a,uint32(E))
*_i32(a,uint32(E))=am+1
e=i
e:aw= *_i64(a,uint32(e))
an= *_i32(a,uint32(l1)+12)
F=l0+an
ao= *_i32(a,uint32(e)+8)
*_i32(a,uint32(F)+8)=ao
*_i64(a,uint32(F))=aw
d:ap= *_i32(a,uint32(l1)+32)
j=l0+ap
aq=int32(*_u8(a,uint32(j)+9))
if aq==0{goto b
}
G= *_i32(a,uint32(j))
ar= *_i32(a,uint32(G))
H=ar-1
*_i32(a,uint32(G))=H
if H!=0{goto b
}
as= *_i32(a,uint32(j))
Fn13802(m,as)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
b:au= *_i32(a,uint32(l0))
av=m.G0
m.G0=av+32
return au+56
h:base.Wasm_trap_unreachable()
for{}
m:g=Fn13649(m,f)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if g!=0{b=g
y=g
goto n
}
X= *_i32(a,uint32(l1)+32)
h=l0+X
Y=int32(*_u8(a,uint32(h)+9))
if Y==0{goto f
}
w= *_i32(a,uint32(h))
Z= *_i32(a,uint32(w))
x=Z-1
*_i32(a,uint32(w))=x
if x!=0{goto f
}
aa= *_i32(a,uint32(h))
Fn13802(m,aa)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
f:ac=int32(*_u8(a,uint32(l1)+27))
if ac&6==0{goto b
}
ad= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+ad)+8)=0
goto b
g:t= *_i32(a,uint32(l1)+8)
u=l0+t
S=int32(*_u8(a,uint32(u)+8))
if S!=0{goto r
}
Fn12090(m,t,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
v=28089048
s:Fn12307(m,d,v,l1,l0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(l1)+27))
if V==0{goto d
}
c=28089048
goto o
i:if k!=10{goto g
}
l= *_i32(a,uint32(d))
O=int32(*_u8(a,uint32(l)+16))
if O!=8{goto g
}
n=l+8
goto j
k:Fn12090(m,p,l0)
a=m.M
P=m.ExcPending
if P==0{Q=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
f=28089048
s=Q
goto l
}
a:return 0
r:v=u
goto s
p:C= *_i32(a,uint32(c))
D=C+8
al=int32(*_u8(a,uint32(C)+17))
if al==0{e=D
goto e
}
i=D
goto q
}
func Fn12487(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,f,o,E,F,G,H,b,I,J,h,K,p,L,q,N int32
var O,P,Q,g,i,R,r,s,S,t,T,U,V,j,u,v int32
var W,c,w,x,X,Y,d,Z,aa,y,ab,k,ac,z,ad,A int32
var ae,af,ag,l,e,ah,ai,aj,B,ak,al,C,am,n int32
var an,ao,ap int64
D=m.G0
f=D-16
m.G0=f
*_i32(a,uint32(l0))=l1
o=l0+4
E= *_i32(a,uint32(l1)+8)
F= *_i32(a,uint32(E))
G= *_i32(a,uint32(l0)+40)
H= *_i32(a,uint32(l1)+12)
b=Fn12109(m,o,F,f+12,G+H)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if b==0{goto g
}
Q= *_i32(a,uint32(o))
g= *_i32(a,uint32(Q)+12)
i= *_i32(a,uint32(f)+12)
if uint32(i)<=12{goto h
}
r=i-1
s= *_i32(a,uint32(g)+20)
if uint32(s)<=uint32(r){goto i
}
t=r
j:T= *_i32(a,uint32(g)+28)
U=int32(*_u8(a,uint32(T+t*20)+11))
if U&6==0{goto c
}
k:V= *_i32(a,uint32(l1)+4)
j=l0+V
u=int32(*_u8(a,uint32(j)+8))
if u==12{goto l
}
c=j
w=u
m:if w&255==10{goto n
}
d=Fn11437(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i64(a,uint32(d))=111669149698
an= *_i64(a,uint32(c))
aa= *_i32(a,uint32(c)+8)
*_i32(a,uint32(d)+24)=0
*_i32(a,uint32(d)+16)=aa
*_i64(a,uint32(d)+8)=an
*_i32(a,uint32(c)+8)=778
*_i32(a,uint32(c))=d
y=d
o: *_i32(a,uint32(b)+8)=778
*_i32(a,uint32(b))=y
ab= *_i32(a,uint32(l1)+4)
k=l0+ab
ac=int32(*_u8(a,uint32(k)+9))
if ac==0{goto d
}
z= *_i32(a,uint32(k))
ad= *_i32(a,uint32(z))
A=ad-1
*_i32(a,uint32(z))=A
if A!=0{goto d
}
ae= *_i32(a,uint32(k))
Fn13802(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
d:n=l1+28
e:m.G0=f+16
return n
a:return 0
g:J= *_i32(a,uint32(l1)+4)
h=l0+J
K=int32(*_u8(a,uint32(h)+9))
if K==0{goto f
}
p= *_i32(a,uint32(h))
L= *_i32(a,uint32(p))
q=L-1
*_i32(a,uint32(p))=q
if q!=0{goto f
}
N= *_i32(a,uint32(h))
Fn13802(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
f:P= *_i32(a,uint32(l0))
n=P
goto e
c:ag= *_i32(a,uint32(l1)+4)
l=l0+ag
e= *_i32(a,uint32(l))
ah=int32(*_u8(a,uint32(l)+8))
if ah==10{goto p
}
ap= *_i64(a,uint32(l)+4)
*_i64(a,uint32(b)+4)=ap
*_i32(a,uint32(b))=e
b:n=l1+28
goto e
h:R= *_i32(a,uint32(g))
if int32(uint32(R)>>(uint(i<<1)%32))&192!=0{goto k
}
goto c
i:S=int32(*_u8(a,uint32(g)+5))
if S&64==0{goto c
}
t=s
goto j
l:v= *_i32(a,uint32(j))
W=int32(*_u8(a,uint32(v)+8))
c=v
w=W
goto m
n:x= *_i32(a,uint32(c))
X= *_i32(a,uint32(x))
*_i32(a,uint32(x))=X+1
Y= *_i32(a,uint32(c))
y=Y
goto o
p:ao= *_i64(a,uint32(e)+8)
ai= *_i32(a,uint32(e)+16)
*_i32(a,uint32(b)+8)=ai
*_i64(a,uint32(b))=ao
aj= *_i32(a,uint32(e))
B=aj-1
*_i32(a,uint32(e))=B
if B==0{goto q
}
al=int32(*_u8(a,uint32(b)+9))
if al==0{goto b
}
C= *_i32(a,uint32(b))
am= *_i32(a,uint32(C))
*_i32(a,uint32(C))=am+1
goto b
q:Fn11458(m,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
goto b
}
func Fn12660(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var D,E,F,G,f,l,n,H,o,p,q,r,s,I,J,g int32
var t,K,L,N,O,P,h,Q,R,c,u,S,T,U,b,V int32
var W,X,v,Y,Z,w,x,y,aa,i,z,ab,e,ac,A,ad int32
var ae,d,B,af,ag,j,k,ah,C,ai,aj,ak int32
var al,am int64
D=m.G0
E=m.G4
if D-E<65536{goto f
}
F=m.G0
m.G0=F-32
*_i32(a,uint32(l0))=l1
G= *_i32(a,uint32(l1)+4)
f=l0+G
l=int32(*_u8(a,uint32(f)+8))
if l!=8{goto g
}
o=f
h:p= *_i32(a,uint32(o))
q= *_i32(a,uint32(l1)+8)
r=l0+q
s=int32(*_u8(a,uint32(r)+8))
if s==0{goto i
}
g=r
t=s
j:if t&255!=6{goto k
}
K= *_i32(a,uint32(g))
c=0
u=K
l:S= *_i32(a,uint32(l1)+12)
T= *_i32(a,uint32(p)+20)
U= *_i32(a,uint32(T)+20)
b=m.T0[U].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,p,u,3,0,l0+S)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
if c==0{goto c
}
W=int32(*_u8(a,uint32(c)+4))
if W&64!=0{goto c
}
X= *_i32(a,uint32(c))
v=X-1
*_i32(a,uint32(c))=v
if v!=0{goto c
}
Fn11415(m,c)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
c:Z= *_i32(a,uint32(l1)+12)
if l0+Z!=b{goto m
}
ae=int32(*_u8(a,uint32(b)+8))
if ae!=10{goto a
}
d= *_i32(a,uint32(b))
B= *_i32(a,uint32(d))
if B==1{goto n
}
*_i32(a,uint32(d))=B-1
j= *_i32(a,uint32(b))
k= *_i32(a,uint32(j)+8)
ah= *_i32(a,uint32(j)+12)
C= *_i32(a,uint32(j)+16)
*_i32(a,uint32(b)+8)=C
*_i32(a,uint32(b)+4)=ah
*_i32(a,uint32(b))=k
if C&65280==0{goto a
}
ai= *_i32(a,uint32(k))
*_i32(a,uint32(k))=ai+1
a:aj= *_i32(a,uint32(l0))
ak=m.G0
m.G0=ak+32
return aj+28
f:base.Wasm_trap_unreachable()
for{}
k:h=Fn13649(m,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if h!=0{c=h
u=h
goto l
}
R= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+R)+8)=0
goto a
d:L= *_i32(a,uint32(l1)+8)
N=int32(*_u8(a,uint32(l0+L)+8))
if N==0{goto o
}
p:P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+P)+8)=1
goto a
g:if l!=10{goto d
}
n= *_i32(a,uint32(f))
H=int32(*_u8(a,uint32(n)+16))
if H!=8{goto d
}
o=n+8
goto h
i:Fn12090(m,q,l0)
a=m.M
I=m.ExcPending
if I==0{J=int32(*(*uint8)(unsafe.Add(a,_consts[63])))
g=28089048
t=J
goto j
}
b:return 0
o:Fn12086(m,l0)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto p
m:w= *_i32(a,uint32(b)+8)
if w&65280==0{e=b
goto e
}
if w&255==10{goto q
}
i=b
r:z= *_i32(a,uint32(i))
ab= *_i32(a,uint32(z))
*_i32(a,uint32(z))=ab+1
e=i
e:al= *_i64(a,uint32(e))
ac= *_i32(a,uint32(l1)+12)
A=l0+ac
ad= *_i32(a,uint32(e)+8)
*_i32(a,uint32(A)+8)=ad
*_i64(a,uint32(A))=al
goto a
q:x= *_i32(a,uint32(b))
y=x+8
aa=int32(*_u8(a,uint32(x)+17))
if aa==0{e=y
goto e
}
i=y
goto r
n:am= *_i64(a,uint32(d)+8)
af= *_i32(a,uint32(d)+16)
*_i32(a,uint32(b)+8)=af
*_i64(a,uint32(b))=am
Fn11458(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
goto a
goto a
}
func Fn13202(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,F,G,r,H,I,J,j,K,L,s,t,N,O,P,k int32
var Q,R,u,S,T,U,l,V,W,f,X,Y,v,b,c,Z int32
var w,aa,ab,ac,n,x,ad,ae,o,af,ag,p,y,ah,ai,e int32
var z,A,aj,g,ak,B,al,am,an,q,ao,ap,C,h,D,i int32
var E,aq int32
var ar,as,at int64
d=28090392
F= *(*int32)(unsafe.Add(a,_consts[64]))
*(*int32)(unsafe.Add(a,_consts[65]))=F
G=int32(*_u8(a,uint32(l0)+137))
if G!=0{goto g
}
h:s= *_i32(a,uint32(l0)+152)
if s!=0{goto i
}
j:R=int32(*_u8(a,uint32(l0)+209))
if R!=0{goto k
}
l:f=0
X= *_i32(a,uint32(l0)+72)
if X!=2{i=f
goto b
}
Y= *_i32(a,uint32(l0)+108)
if Y!=0{i=f
goto b
}
v= *_i32(a,uint32(l0)+188)
if v==0{i=f
goto b
}
b=f
c=v
m:Z=int32(*_u8(a,uint32(c)+27))
if Z&1!=0{goto n
}
n=0
x= *_i32(a,uint32(c)+12)
if x==n{o=n
goto c
}
ad=int32(*_u8(a,uint32(x)))
if ad==1{o=n
goto c
}
ae= *_i32(a,uint32(c)+4)
o=ae
c:af=Fn12108(m,c,o,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
p=af
o:if p==0{h=b
goto d
}
if b==0{goto e
}
y= *_i32(a,uint32(b)+20)
if y==0{goto e
}
ah= *_i32(a,uint32(b)+8)
ai= *_i32(a,uint32(b)+16)
e=ai
z=y
p:A=int32(*_u8(a,uint32(e+8)))
if A!=12{goto q
}
aj= *_i32(a,uint32(e))
g=aj
r:ak=int32(*_u8(a,uint32(g)+9))
if ak==0{goto f
}
B= *(*int32)(unsafe.Add(a,_consts[65]))
al= *(*int32)(unsafe.Add(a,_consts[66]))
if B==al{goto s
}
q=B
t:at= *_i64(a,uint32(g))
ao= *_i32(a,uint32(g)+8)
*_i32(a,uint32(q)+8)=ao
*_i64(a,uint32(q))=at
ap= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=ap+16
f:C=z-1
if C!=0{e=e+(32-ah<<2&16)
z=C
goto p
}
e:h=p
d:D= *_i32(a,uint32(c)+32)
if D!=0{b=h
c=D
goto m
}
i=h
b:E= *(*int32)(unsafe.Add(a,_consts[64]))
*_i32(a,uint32(l1))=E
aq= *(*int32)(unsafe.Add(a,_consts[65]))
*_i32(a,uint32(l2))=(aq-E)>>4
return i
g:r= *(*int32)(unsafe.Add(a,_consts[65]))
H= *(*int32)(unsafe.Add(a,_consts[66]))
if r==H{goto u
}
j=r
v:ar= *_i64(a,uint32(l0)+128)
K= *_i32(a,uint32(l0)+136)
*_i32(a,uint32(j)+8)=K
*_i64(a,uint32(j))=ar
L= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=L+16
goto h
u:Fn13218(m,d)
a=m.M
I=m.ExcPending
if I==0{J= *(*int32)(unsafe.Add(a,_consts[65]))
j=J
goto v
}
a:return 0
i:t= *(*int32)(unsafe.Add(a,_consts[65]))
N= *(*int32)(unsafe.Add(a,_consts[66]))
if t==N{goto w
}
k=t
x: *_i32(a,uint32(k)+8)=776
*_i32(a,uint32(k))=s
Q= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=Q+16
goto j
w:Fn13218(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[65]))
k=P
goto x
k:u= *(*int32)(unsafe.Add(a,_consts[65]))
S= *(*int32)(unsafe.Add(a,_consts[66]))
if u==S{goto y
}
l=u
z:as= *_i64(a,uint32(l0)+200)
V= *_i32(a,uint32(l0)+208)
*_i32(a,uint32(l)+8)=V
*_i64(a,uint32(l))=as
W= *(*int32)(unsafe.Add(a,_consts[65]))
*(*int32)(unsafe.Add(a,_consts[65]))=W+16
goto l
y:Fn13218(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U= *(*int32)(unsafe.Add(a,_consts[65]))
l=U
goto z
n:w= *_i32(a,uint32(c)+8)
aa=int32(*_u8(a,uint32(w)+204))
if aa&1==0{h=b
goto d
}
ab=Fn13223(m,d,w)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
p=ab
goto o
q:if A!=0{g=e
goto r
}
goto f
s:Fn13218(m,d)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *(*int32)(unsafe.Add(a,_consts[65]))
q=an
goto t
}
func Fn13642(m*base.Module,l0 int32){a:=m.M
var p,q,r,b,g,s,t,c,u,v,w,h,x,y,z,A int32
var i,B,C,D,E,F,G,H,I,J,K,j,L,d,k,N int32
var O,e,f,P,l,Q int32
var R,S,T int64
var U,n,V,o float64
p=m.G0
q=m.G4
if p-q<65536{goto d
}
r=m.G0
b=r-32
m.G0=b
c:g=int32(*_u8(a,uint32(l0)+8))
if g!=10{goto e
}
d= *_i32(a,uint32(l0))
k= *_i32(a,uint32(d))
if k==1{goto f
}
*_i32(a,uint32(d))=k-1
e= *_i32(a,uint32(l0))
f= *_i32(a,uint32(e)+8)
P= *_i32(a,uint32(e)+12)
l= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l0)+8)=l
*_i32(a,uint32(l0)+4)=P
*_i32(a,uint32(l0))=f
if l&65280==0{goto c
}
Q= *_i32(a,uint32(f))
*_i32(a,uint32(f))=Q+1
goto c
d:base.Wasm_trap_unreachable()
for{}
a:m.G0=b+32
return
g: *_i32(a,uint32(l0)+8)=5
*_i64(a,uint32(l0))=0
goto a
e:switch g-3{case 0:goto h
case 1:goto i
case 2:goto a
case 3:goto j
case 4:goto k
case 5:case 6:goto l
default:goto g
}
*_i32(a,uint32(b)+24)=0
i= *_i32(a,uint32(l0))
B= *_i32(a,uint32(i)+20)
C= *_i32(a,uint32(B)+72)
D=m.T0[C].(func(*base.Module,int32,int32,int32)int32)(m,i,b+16,5)
a=m.M
E=m.ExcPending
if E!=0{goto b
}
if D== -1{goto m
}
n:Fn13803(m,l0)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
j=5
*_i32(a,uint32(l0)+8)=j
V= *_f64(a,uint32(b)+16)
L=int32(*_u8(a,uint32(b)+24))
if L==j{goto o
}
o=float64(1)
p: *_f64(a,uint32(l0))=o
goto a
k:y= *_i32(a,uint32(l0))
z= *_i32(a,uint32(y)+24)
Fn13803(m,l0)
a=m.M
A=m.ExcPending
if A!=0{goto b
}
*_i32(a,uint32(l0)+8)=5
if z!=0{goto q
}
n=float64(0)
r: *_f64(a,uint32(l0))=n
goto a
j:c= *_i32(a,uint32(l0))
U=Fn13787(m,c+20,0)
a=m.M
u=m.ExcPending
if u!=0{goto b
}
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=U
v=int32(*_u8(a,uint32(c)+4))
if v&64!=0{goto a
}
w= *_i32(a,uint32(c))
h=w-1
*_i32(a,uint32(c))=h
if h!=0{goto a
}
Fn11415(m,c)
a=m.M
x=m.ExcPending
if x!=0{goto b
}
goto a
i: *_i32(a,uint32(l0)+8)=5
S= *_i64(a,uint32(l0))
*_f64(a,uint32(l0))=base.F64_convert_i64_s(S)
goto a
l:s= *_i32(a,uint32(l0))
R= *_i64(a,uint32(s)+8)
Fn13803(m,l0)
a=m.M
t=m.ExcPending
if t!=0{goto b
}
*_i32(a,uint32(l0)+8)=5
*_f64(a,uint32(l0))=base.F64_convert_i64_s(R)
goto a
h: *_i32(a,uint32(l0)+8)=5
*_i64(a,uint32(l0))=4607182418800017408
goto a
b:return
q:n=float64(1)
goto r
m:F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+16)
H= *_i32(a,uint32(G)+4)
I= *(*int32)(unsafe.Add(a,_consts[67]))
*_i32(a,uint32(b)+4)=I
*_i32(a,uint32(b))=H
Fn13870(m,2,8614725,b)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
goto n
o:o=V
goto p
f:T= *_i64(a,uint32(d)+8)
N= *_i32(a,uint32(d)+16)
*_i32(a,uint32(l0)+8)=N
*_i64(a,uint32(l0))=T
Fn11458(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
goto c
goto c
}
func Fn13650(m*base.Module,l0 int32){a:=m.M
var j,c,u,v,k,w,x,y,z,l,A,B,C,D,E,d int32
var F,n,G,H,I,f,b,J,o,K,L,N,O,g,P,Q int32
var R,S,T,p,U,V,W,X,Y,Z,e,q,aa,ab,h,i int32
var ac,r,ad,ae,s,af,ag,ah int32
var ai int64
var t float64
_,_=x,ag
b:j=int32(*_u8(a,uint32(l0)+8))
if j!=10{goto h
}
e= *_i32(a,uint32(l0))
q= *_i32(a,uint32(e))
if q==1{goto i
}
*_i32(a,uint32(e))=q-1
h= *_i32(a,uint32(l0))
i= *_i32(a,uint32(h)+8)
ac= *_i32(a,uint32(h)+12)
r= *_i32(a,uint32(h)+16)
*_i32(a,uint32(l0)+8)=r
*_i32(a,uint32(l0)+4)=ac
*_i32(a,uint32(l0))=i
if r&65280==0{goto b
}
ad= *_i32(a,uint32(i))
*_i32(a,uint32(i))=ad+1
goto b
c:return
e:s=Fn13254(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn13300(m,s,0,l0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=s
goto c
j:t= *_f64(a,uint32(l0))
if base.F64_eq(t,t)!=0{goto e
}
Fn13644(m,7)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
goto e
h:switch j-1{case 0:default:goto e
case 4:goto j
case 6:goto c
case 7:goto k
}
Y=Fn13254(m)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=Y
return
k:c= *_i32(a,uint32(l0))
u= *_i32(a,uint32(c)+16)
v= *(*int32)(unsafe.Add(a,_consts[68]))
if u==v{goto l
}
z= *_i32(a,uint32(c)+24)
if z!=0{goto d
}
l= *_i32(a,uint32(c)+20)
A= *_i32(a,uint32(l)+100)
if A!=0{goto d
}
B= *_i32(a,uint32(l)+56)
if B!=2583{goto d
}
C= *_i32(a,uint32(c)+12)
if C&-1073741824==1073741824{goto d
}
D=Fn13539(m,c)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
d= *_i32(a,uint32(l0))
F= *_i32(a,uint32(d))
n=F-1
*_i32(a,uint32(d))=n
if n==0{goto m
}
H= *_i32(a,uint32(d)+4)
if H&-1008!=0{goto f
}
Fn13207(m,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
f: *_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=D
return
l:k=Fn13254(m)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn13300(m,k,0,l0)
a=m.M
y=m.ExcPending
if y==0{*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=k
return
}
a:return
d:f=1
b=Fn13592(m,l0,f)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if b!=0{goto n
}
Fn13803(m,l0)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn13254(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=W
return
m:Fn13596(m,d)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
goto f
n:o= *_i32(a,uint32(l0))
K= *_i32(a,uint32(o)+16)
L= *_i32(a,uint32(K)+24)
if L!=0{g=f
goto g
}
N= *_i32(a,uint32(o)+20)
if N!=23768808{g=f
goto g
}
O=int32(*_u8(a,uint32(b)+4))
g=int32(uint32(O&32)>>5)
g:P=Fn13345(m,b,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
Fn13803(m,l0)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+8)=775
*_i32(a,uint32(l0))=P
S=int32(*_u8(a,uint32(b)+4))
if S&64!=0{goto c
}
T= *_i32(a,uint32(b))
p=T-1
*_i32(a,uint32(b))=p
if p!=0{goto c
}
Fn13315(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
return
i:ai= *_i64(a,uint32(e)+8)
aa= *_i32(a,uint32(e)+16)
*_i32(a,uint32(l0)+8)=aa
*_i64(a,uint32(l0))=ai
Fn11458(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
goto b
}
func Fn13862(m*base.Module){a:=m.M
var j,F,b,c,g,h,p,q,G,H,r,s,t,d,I,e int32
var J,K,u,L,N,O,P,Q,R,S,T,U,v,w,k,x int32
var l,V,y,z,f,A,i,W,X,Y,Z,aa,ab,B,C,n int32
var D,E,ac,o,ad,ae,af int32
var ag int64
_,_=G,T
j=0
F=m.G0
b=F-544
m.G0=b
c=j
g=j
h=j
p= -1
d:switch p-1{case 0:f=c
A=g
i=h
goto e
case 1:k=c
x=g
l=h
goto f
case 2:t=g
d=h
goto g
default:}
q=0
*(*int32)(unsafe.Add(a,_consts[69]))=q
G=28089328
H= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[31]))=b+368
r=b+368
s=b+12
if s==0{goto h
}
*_i32(a,uint32(r)+4)=3
*_i32(a,uint32(r))=s
t=q
d=H
g:if t==0{goto i
}
j: *(*int32)(unsafe.Add(a,_consts[31]))=d
*_i32(a,uint32(b)+536)=c
*_i32(a,uint32(b)+540)=d
Fn12003(m)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T=28089328
U= *(*int32)(unsafe.Add(a,_consts[31]))
*(*int32)(unsafe.Add(a,_consts[31]))=b+192
v=b+192
w=b+12
if w==0{goto k
}
*_i32(a,uint32(v)+4)=2
*_i32(a,uint32(v))=w
k=U
x=0
l=d
f:if x==0{goto l
}
m: *(*int32)(unsafe.Add(a,_consts[31]))=b+16
y=b+16
z=b+12
if z==0{goto n
}
*_i32(a,uint32(y)+4)=1
*_i32(a,uint32(y))=z
f=k
A=0
i=l
e:if A==0{goto o
}
p: *(*int32)(unsafe.Add(a,_consts[31]))=f
*_i32(a,uint32(b)+536)=f
*_i32(a,uint32(b)+540)=i
Fn13317(m,28089512)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *(*int32)(unsafe.Add(a,_consts[70]))
if Y!=0{goto q
}
r: *_i32(a,uint32(b)+540)=i
*_i32(a,uint32(b)+536)=f
Fn11414(m,28090680)
a=m.M
aa=m.ExcPending
if aa==0{m.G0=b+544
return
}
a:ab=int32(m.ExcTag)
ag=int64(m.ExcVals[0])
m.ExcPending=0
if ab==0{goto s
}
m.ExcPending=1
t:return
h:base.Wasm_trap_unreachable()
for{}
i: *_i32(a,uint32(b)+540)=d
*_i32(a,uint32(b)+536)=c
I=0
*(*uint8)(unsafe.Add(a,_consts[71]))=uint8(I)
e= *(*int32)(unsafe.Add(a,_consts[72]))
if e!=0{goto u
}
v:Fn13757(m,28094044)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
Fn13757(m,28094080)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
Fn13742(m,28094060,9874,1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn13741(m,28094060)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[73]))=0
R=0
*(*uint8)(unsafe.Add(a,_consts[74]))=uint8(R)
goto j
u:J=int32(*_u8(a,uint32(e)+4))
if J&64!=0{goto b
}
K= *_i32(a,uint32(e))
u=K-1
*_i32(a,uint32(e))=u
if u!=0{goto b
}
Fn11415(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b: *(*int32)(unsafe.Add(a,_consts[72]))=0
goto v
k:base.Wasm_trap_unreachable()
for{}
l: *_i32(a,uint32(b)+540)=l
*_i32(a,uint32(b)+536)=k
Fn13402(m)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto m
n:base.Wasm_trap_unreachable()
for{}
o: *_i32(a,uint32(b)+540)=i
*_i32(a,uint32(b)+536)=f
Fn11820(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto p
q:Z= *(*int32)(unsafe.Add(a,_consts[75]))
*(*int32)(unsafe.Add(a,_consts[76]))=Z
goto r
s:B=int32(ag)
m.G0=b
C= *_i32(a,uint32(B+4))
n= *_i32(a,uint32(B))
D=b+12
E= *_i32(a,uint32(n)+4)
if E==0{goto c
}
if D==0{goto c
}
ac= *_i32(a,uint32(n))
if ac==D{goto w
}
o=0
x:if o!=0{goto y
}
Fn14365(m,n,C)
a=m.M
af=m.ExcPending
if af!=0{goto t
}
base.Wasm_trap_unreachable()
for{}
c:base.Wasm_trap_unreachable()
for{}
w:o=E
goto x
y:ad= *_i32(a,uint32(b)+540)
ae= *_i32(a,uint32(b)+536)
c=ae
g=C
h=ad
p=o
goto d
}
func Fn14056(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var t,b,u,v,w,k,l,x,y,n,o,z,g,p,q,A int32
var r,B,C,D,s,E,c,h,d,e,F,G,H,I,J,K int32
var L,j,N,O,P,Q,i,R,S,f int32
_,_,_,_,_,_,_=v,x,C,K,N,P,R
t=m.G0
b=t-128
m.G0=b
u=int32(*_u16(a,uint32(l0)))
switch u-1{case 0:goto g
case 1:goto h
default:f= -6
}
c:m.G0=b+128
return f
d:if l1==0{goto b
}
if l2==0{goto b
}
if l5&1!=0{goto e
}
q=b+80
A=Fn37997(m,q)
a=m.M
r=m.Gophper.Dns_reverse(m,q,A,l1,l2-1)
a=m.M
if r<0{goto e
}
B=0
*_u8(a,uint32(r+l1))=uint8(B)
b:i=0
if l3==i{f=i
goto c
}
if l4==0{f=i
goto c
}
*_i32(a,uint32(b))=p
R=Fn37958(m,l3,l4,9106399,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
f=i
goto c
h:x=Fn14060(m,2,l0+8,b+80,46)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
n=int32(*_u16(a,uint32(l0)+2))
o=8
z= *_i32(a,uint32(l0)+24)
g=z
p=(n<<(uint(o)%32)|int32(uint32(n)>>(uint(o)%32)))&65535
goto d
g:v=Fn14060(m,1,l0+4,b+80,46)
a=m.M
w=m.ExcPending
if w==0{k=int32(*_u16(a,uint32(l0)+2))
l=8
g=0
p=(k<<(uint(l)%32)|int32(uint32(k)>>(uint(l)%32)))&65535
goto d
}
a:return 0
e:if l5&8!=0{goto i
}
if g==0{goto j
}
if l5&256==0{goto k
}
l: *_i32(a,uint32(b)+36)=g
*_i32(a,uint32(b)+32)=b+80
N=Fn37958(m,l1,l2,8444875,b+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
i:f= -2
goto c
j: *_i32(a,uint32(b)+16)=b+80
C=Fn37958(m,l1,l2,8635152,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
goto b
m: *_i32(a,uint32(b)+52)=b- -64
*_i32(a,uint32(b)+48)=b+80
P=Fn37958(m,l1,l2,8610597,b+48)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
k:s=b- -64
E=m.G0
c=E-32
m.G0=c
h=4096
n:d=Fn38022(m,h+1)
a=m.M
if d==0{goto o
}
e=m.Gophper.Net_interfaces(m,d,h)
a=m.M
if uint32(e)<=uint32(h){goto p
}
Fn38023(m,d)
a=m.M
if 0<=e{h=e
goto n
}
*(*int32)(unsafe.Add(a,_consts[77]))=0-e
o:j=0
f:m.G0=c+32
if j!=0{goto m
}
goto l
p:F=0
*_u8(a,uint32(d+e))=uint8(F)
*_i32(a,uint32(c)+28)=d
q:G=Fn14045(m,c+28,c+8)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{goto r
}
I= *_i32(a,uint32(c)+8)
if I!=g{goto q
}
J= *_i32(a,uint32(c)+20)
*_i32(a,uint32(c))=J
K=Fn37958(m,s,16,8635152,c)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn38023(m,d)
a=m.M
j=s
goto f
r:Fn38023(m,d)
a=m.M
*(*int32)(unsafe.Add(a,_consts[77]))=60
j=0
goto f
}
func Fn14058(m*base.Module,l0 int32)int32{a:=m.M
var d,ft,bM,B,e,fu,o,bN,aS,bO,fv,bP,aa,D,bQ,fw int32
var aT,bR,bS,bT,ab,fx,bU,bV,aU,bW,fy,bX,ac,E,bY,fz int32
var aV,bZ,b0,b1,ad,fA,b2,b3,aW,b4,fB,b5,ae,F,b6,fC int32
var aX,b7,b8,b9,af,fD,ca,cb,aY,cc,fE,cd,ag,G,ce,fF int32
var aZ,cf,cg,ch,fG,ci,fH,cj,l,r,a0,v,ck,cl,cm,cn int32
var a1,co,cp,cq,a2,cr,cs,ct,cu,cv,cw,cx,cy,cz,cA,cB int32
var cC,cD,cE,cF,ah,ai,a3,aj,a4,cG,cH,fI,a5,cI,cJ,H int32
var ak,al,a6,cK,a7,cL,cM,cN,cO,cP,w,am,cQ,f,fJ,cR int32
var fK,cS,fL,cT,fM,cU,fN,cV,fO,cW,fP,cX,fQ,fR,cY,cZ int32
var c0,j,c1,a8,c2,fS,c3,an,I,c4,fT,a9,c5,c6,c7,ao int32
var fU,c8,c9,ba,da,fV,db,ap,J,dc,fW,bb,dd,de,df,aq int32
var fX,dg,dh,bc,di,fY,dj,ar,K,dk,fZ,bd,dl,dm,dn,as int32
var f0,do,dp,be,dq,f1,dr,at,L,ds,f2,bf,dt,du,dv,f3 int32
var b,x,N,u,f4,C,dw,bg,dx,dy,bh,f5,O,f6,dz,f7 int32
var bi,f8,f9,dA,au,s,bj,g,h,ga,p,dB,bk,dC,gb,dD int32
var av,P,dE,gc,bl,dF,dG,dH,aw,gd,dI,dJ,bm,dK,ge,dL int32
var ax,Q,dM,gf,bn,dN,dO,dP,ay,gg,dQ,dR,bo,dS,gh,dT int32
var az,R,dU,gi,bp,dV,dW,dX,aA,gj,dY,dZ,bq,d0,gk,d1 int32
var aB,S,d2,gl,br,d3,d4,d5,gm,d6,gn,d7,n,t,bs,y int32
var d8,d9,ea,eb,bt,ec,ed,ee,bu,ef,eg,eh,ei,ej,ek,el int32
var em,en,eo,ep,eq,er,es,et,aC,aD,bv,aE,bw,eu,ev,gp int32
var bx,ew,ex,T,aF,aG,by,ey,bz,ez,eA,eB,eC,eD,z,aH int32
var eE,i,gq,eF,gr,eG,gs,eH,gt,eI,gu,eJ,gv,eK,gw,eL int32
var gx,gy,eM,eN,eO,k,eP,bA,eQ,gz,eR,aI,U,eS,gA,bB int32
var eT,eU,eV,aJ,gB,eW,eX,bC,eY,gC,eZ,aK,V,e0,gD,bD int32
var e1,e2,e3,aL,gE,e4,e5,bE,e6,gF,e7,aM,W,e8,gG,bF int32
var e9,fa,fb,aN,gH,fc,fd,bG,fe,gI,ff,aO,X,fg,gJ,bH int32
var fh,fi,fj,gK,c,A,aP,fk,bI,gL,Y,gM,fl,gN,bJ,gO int32
var gP,fm,aQ,gQ,Z,fn,fo,q,fp,bK,fq,aR,fr,fs,gR,gS int32
var gT,bL int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fw,fz,fC,fF,fT,fW,fZ,f2,gc,gf,gi,gl,gA,gD,gG,gJ
_=gR
d=0
ft=m.G0
bM=16
B=ft-bM
m.G0=B
e=B+12
fu=m.G0
o=fu-bM
switch d{case 0:goto u
case 1:goto v
default:}
*(*int32)(unsafe.Add(a,_consts[77]))=5
x= -1
c:if x!=1{goto w
}
gQ= *_i32(a,uint32(B)+12)
*(*int32)(unsafe.Add(a,_consts[78]))=gQ
Z=1
x:fn=Z&3
fo=0
if 4<=uint32(Z){goto y
}
fq=fo
z:aR=fq<<2
fr=fn
A: *_i32(a,uint32(aR)+uint32(_consts[79]))=aR+28118448
fs=fr-1
if fs!=0{aR=aR+4
fr=fs
goto A
}
B: *_i32(a,uint32(Z<<2)+uint32(_consts[79]))=0
*_i32(a,uint32(B))=l0
gR=Fn37958(m,28118608,256,8635152,B)
a=m.M
gS=m.ExcPending
if gS!=0{goto C
}
*(*int32)(unsafe.Add(a,_consts[80]))=28118528
*(*int64)(unsafe.Add(a,_consts[81]))=17179869185
*(*int32)(unsafe.Add(a,_consts[82]))=28118884
gT=28118864
*(*int32)(unsafe.Add(a,_consts[83]))=28118608
bL=gT
i:m.G0=B+16
return bL
a:x=b
goto c
v:ci=int32(*_u8(a,uint32(l0)))
if ci==58{goto D
}
cj=l0
E:l=0
r=cj
a0=ci
v= -1
F:ck=0
if base.B2i32(a0&255==58)&base.B2i32(v<ck)==ck{goto G
}
a2=1
cr=0
*_u16(a,uint32(o|l&7<<(uint(a2)%32)))=uint16(cr)
cs=r+a2
ct=int32(*_u8(a,uint32(r)+1))
if ct==cr{goto H
}
if l!=7{cY=ct
cZ=cs
c0=l
goto j
}
I:x=0
goto c
u:bN=int32(*_i8(a,uint32(l0)))
aS=bN-48
if 9<uint32(aS){b=d
goto a
}
bO=int32(*_i8(a,uint32(l0)+1))
if 9<uint32(bO-48){goto J
}
if bN==48{b=d
goto a
}
fv=int32(*_i8(a,uint32(l0)+2))
bP=48
aa=fv-bP
D=10
bQ=aS*D+bO-bP
fw=base.B2i32(uint32(aa)<uint32(D))
if uint32(aa)<uint32(D){goto K
}
aT=bQ
L:if 255<uint32(aT){b=d
goto a
}
if uint32(aa)<uint32(D){goto M
}
bR=2
N:bS=aT
bT=bR
O: *_u8(a,uint32(e))=uint8(bS)
ab=l0+bT
fx=int32(*_u8(a,uint32(ab)))
if fx!=46{b=d
goto a
}
bU=ab+1
bV=int32(*_i8(a,uint32(bU)))
aU=bV-48
if 9<uint32(aU){b=d
goto a
}
bW=int32(*_i8(a,uint32(ab)+2))
if 9<uint32(bW-48){goto P
}
if bV==48{b=d
goto a
}
fy=int32(*_i8(a,uint32(ab)+3))
bX=48
ac=fy-bX
E=10
bY=aU*E+bW-bX
fz=base.B2i32(uint32(ac)<uint32(E))
if uint32(ac)<uint32(E){goto Q
}
aV=bY
R:if 255<uint32(aV){b=d
goto a
}
if uint32(ac)<uint32(E){goto S
}
bZ=2
T:b0=aV
b1=bZ
U: *_u8(a,uint32(e)+1)=uint8(b0)
ad=b1+bU
fA=int32(*_u8(a,uint32(ad)))
if fA!=46{b=d
goto a
}
b2=ad+1
b3=int32(*_i8(a,uint32(b2)))
aW=b3-48
if 9<uint32(aW){b=d
goto a
}
b4=int32(*_i8(a,uint32(ad)+2))
if 9<uint32(b4-48){goto V
}
if b3==48{b=d
goto a
}
fB=int32(*_i8(a,uint32(ad)+3))
b5=48
ae=fB-b5
F=10
b6=aW*F+b4-b5
fC=base.B2i32(uint32(ae)<uint32(F))
if uint32(ae)<uint32(F){goto W
}
aX=b6
X:if 255<uint32(aX){b=d
goto a
}
if uint32(ae)<uint32(F){goto Y
}
b7=2
Z:b8=aX
b9=b7
aa: *_u8(a,uint32(e)+2)=uint8(b8)
af=b9+b2
fD=int32(*_u8(a,uint32(af)))
if fD!=46{b=d
goto a
}
ca=af+1
cb=int32(*_i8(a,uint32(ca)))
aY=cb-48
if 9<uint32(aY){b=d
goto a
}
cc=int32(*_i8(a,uint32(af)+2))
if uint32(cc-48)<=9{goto ab
}
cg=aY
ch=1
ac: *_u8(a,uint32(e)+3)=uint8(cg)
fG=int32(*_u8(a,uint32(ca+ch)))
x=base.B2i32(fG==0)
goto c
J:bS=aS
bT=1
goto O
K:aT=aa+bQ*D
goto L
M:bR=3
goto N
P:b0=aU
b1=1
goto U
Q:aV=ac+bY*E
goto R
S:bZ=3
goto T
V:b8=aW
b9=1
goto aa
W:aX=ae+b6*F
goto X
Y:b7=3
goto Z
ab:if cb==48{b=d
goto a
}
fE=int32(*_i8(a,uint32(af)+3))
cd=48
ag=fE-cd
G=10
ce=aY*G+cc-cd
fF=base.B2i32(uint32(ag)<uint32(G))
if uint32(ag)<uint32(G){goto ad
}
aZ=ce
ae:if 255<uint32(aZ){b=d
goto a
}
if uint32(ag)<uint32(G){goto af
}
cf=2
ag:cg=aZ
ch=cf
goto ac
ad:aZ=ag+ce*G
goto ae
af:cf=3
goto ag
D:fH=int32(*_u8(a,uint32(l0)+1))
if fH==58{cj=l0+1
goto E
}
x=0
goto c
ah:j=0
c1=int32(*_i8(a,uint32(w)))
a8=c1-48
if 9<uint32(a8){b=j
goto a
}
c2=int32(*_i8(a,uint32(w)+1))
if 9<uint32(c2-48){goto ai
}
if c1==48{b=j
goto a
}
fS=int32(*_i8(a,uint32(w)+2))
c3=48
an=fS-c3
I=10
c4=a8*I+c2-c3
fT=base.B2i32(uint32(an)<uint32(I))
if uint32(an)<uint32(I){goto aj
}
a9=c4
ak:if 255<uint32(a9){b=j
goto a
}
if uint32(an)<uint32(I){goto al
}
c5=2
am:c6=a9
c7=c5
an: *_u8(a,uint32(e)+12)=uint8(c6)
ao=w+c7
fU=int32(*_u8(a,uint32(ao)))
if fU!=46{b=j
goto a
}
c8=ao+1
c9=int32(*_i8(a,uint32(c8)))
ba=c9-48
if 9<uint32(ba){b=j
goto a
}
da=int32(*_i8(a,uint32(ao)+2))
if 9<uint32(da-48){goto ao
}
if c9==48{b=j
goto a
}
fV=int32(*_i8(a,uint32(ao)+3))
db=48
ap=fV-db
J=10
dc=ba*J+da-db
fW=base.B2i32(uint32(ap)<uint32(J))
if uint32(ap)<uint32(J){goto ap
}
bb=dc
aq:if 255<uint32(bb){b=j
goto a
}
if uint32(ap)<uint32(J){goto ar
}
dd=2
as:de=bb
df=dd
at: *_u8(a,uint32(e)+13)=uint8(de)
aq=df+c8
fX=int32(*_u8(a,uint32(aq)))
if fX!=46{b=j
goto a
}
dg=aq+1
dh=int32(*_i8(a,uint32(dg)))
bc=dh-48
if 9<uint32(bc){b=j
goto a
}
di=int32(*_i8(a,uint32(aq)+2))
if 9<uint32(di-48){goto au
}
if dh==48{b=j
goto a
}
fY=int32(*_i8(a,uint32(aq)+3))
dj=48
ar=fY-dj
K=10
dk=bc*K+di-dj
fZ=base.B2i32(uint32(ar)<uint32(K))
if uint32(ar)<uint32(K){goto av
}
bd=dk
aw:if 255<uint32(bd){b=j
goto a
}
if uint32(ar)<uint32(K){goto ax
}
dl=2
ay:dm=bd
dn=dl
az: *_u8(a,uint32(e)+14)=uint8(dm)
as=dn+dg
f0=int32(*_u8(a,uint32(as)))
if f0!=46{b=j
goto a
}
do=as+1
dp=int32(*_i8(a,uint32(do)))
be=dp-48
if 9<uint32(be){b=j
goto a
}
dq=int32(*_i8(a,uint32(as)+2))
if uint32(dq-48)<=9{goto aA
}
du=be
dv=1
aB: *_u8(a,uint32(e)+15)=uint8(du)
f3=int32(*_u8(a,uint32(do+dv)))
b=base.B2i32(f3==0)
goto a
j:l=l+1
r=cZ
a0=cY
v=c0
goto F
aC:fR=int32(*_u8(a,uint32(a3)+1))
cY=fR
cZ=a3+1
c0=v
goto j
e:cQ=int32(*_u16(a,uint32(o)))
f=8
fJ=cQ<<(uint(f)%32)|int32(uint32(cQ)>>(uint(f)%32))
*_u16(a,uint32(e))=uint16(fJ)
cR=int32(*_u16(a,uint32(o)+2))
fK=cR<<(uint(f)%32)|int32(uint32(cR)>>(uint(f)%32))
*_u16(a,uint32(e)+2)=uint16(fK)
cS=int32(*_u16(a,uint32(o)+4))
fL=cS<<(uint(f)%32)|int32(uint32(cS)>>(uint(f)%32))
*_u16(a,uint32(e)+4)=uint16(fL)
cT=int32(*_u16(a,uint32(o)+6))
fM=cT<<(uint(f)%32)|int32(uint32(cT)>>(uint(f)%32))
*_u16(a,uint32(e)+6)=uint16(fM)
cU=int32(*_u16(a,uint32(o)+8))
fN=cU<<(uint(f)%32)|int32(uint32(cU)>>(uint(f)%32))
*_u16(a,uint32(e)+8)=uint16(fN)
cV=int32(*_u16(a,uint32(o)+10))
fO=cV<<(uint(f)%32)|int32(uint32(cV)>>(uint(f)%32))
*_u16(a,uint32(e)+10)=uint16(fO)
cW=int32(*_u16(a,uint32(o)+12))
fP=cW<<(uint(f)%32)|int32(uint32(cW)>>(uint(f)%32))
*_u16(a,uint32(e)+12)=uint16(fP)
cX=int32(*_u16(a,uint32(o)+14))
fQ=cX<<(uint(f)%32)|int32(uint32(cX)>>(uint(f)%32))
*_u16(a,uint32(e)+14)=uint16(fQ)
if am==0{goto ah
}
x=1
goto c
k:cK=1
a7=o+a6<<(uint(cK)%32)
cL=(H-a6)<<(uint(cK)%32)+2
if cL!=0{goto aD
}
aE:if 6<H{w=ak
am=al
goto e
}
cM=1
cN=7-H
if cN<=cM{goto aF
}
cO=cN
aG:cP=cO<<1
if cP==0{w=ak
am=al
goto e
}
base.MemoryFill(m,a7,int32(0),cP)
w=ak
am=al
goto e
f: *_u16(a,uint32(o|l&7<<1))=uint16(ah)
a3=r+ai
aj=int32(*_u8(a,uint32(a3)))
if aj==0{goto aH
}
a4=0
if l==7{b=a4
goto a
}
if aj==58{goto aC
}
if aj!=46{b=a4
goto a
}
if base.B2i32(v<0)&base.B2i32(uint32(l)<=5)!=0{b=a4
goto a
}
cG=1
cH=l+cG
fI=0
*_u16(a,uint32(o|cH&7<<(uint(cG)%32)))=uint16(fI)
a5=cH
l:cI=0
cJ=base.B2i32(aj==cI)
if v<cI{w=r
am=cJ
goto e
}
H=a5
ak=r
al=cJ
a6=v
goto k
m:cv=4
cw=cu+a1<<(uint(cv)%32)
cx=int32(*_i8(a,uint32(r)+2))
cy=cx-48
if 10<=uint32(cy){goto aI
}
cA=cy
aJ:cB=cw<<(uint(cv)%32)+cA
cC=int32(*_i8(a,uint32(r)+3))
cD=cC-48
if 10<=uint32(cD){goto aK
}
cF=cD
aL:ah=cB<<4+cF
ai=4
goto f
aM:cu=cq-87
goto m
G:cl=base.I32_extend8_s(a0)
cm=cl-48
if 10<=uint32(cm){goto aN
}
a1=cm
aO:co=int32(*_i8(a,uint32(r)+1))
cp=co-48
if uint32(cp)<10{cu=cp
goto m
}
cq=co|32
if uint32(cq-97)<=5{goto aM
}
ah=a1
ai=1
goto f
aN:cn=cl|32
if 5<uint32(cn-97){goto I
}
a1=cn-87
goto aO
H:H=l
ak=cs
al=a2
a6=l
goto k
aP:ah=cB
ai=3
goto f
aQ:ah=cw
ai=2
goto f
aI:cz=cx|32
if 5<uint32(cz-97){goto aQ
}
cA=cz-87
goto aJ
aK:cE=cC|32
if 5<uint32(cE-97){goto aP
}
cF=cE-87
goto aL
aH:if 0<=v{a5=l
goto l
}
if l==7{a5=l
goto l
}
x=0
goto c
aD:base.MemoryCopy(m,a7-H<<1+14,a7,cL)
goto aE
aF:cO=cM
goto aG
ai:c6=a8
c7=1
goto an
aj:a9=an+c4*I
goto ak
al:c5=3
goto am
ao:de=ba
df=1
goto at
ap:bb=ap+dc*J
goto aq
ar:dd=3
goto as
au:dm=bc
dn=1
goto az
av:bd=ar+dk*K
goto aw
ax:dl=3
goto ay
aA:if dp==48{b=j
goto a
}
f1=int32(*_i8(a,uint32(as)+3))
dr=48
at=f1-dr
L=10
ds=be*L+dq-dr
f2=base.B2i32(uint32(at)<uint32(L))
if uint32(at)<uint32(L){goto aR
}
bf=ds
aS:if 255<uint32(bf){b=j
goto a
}
if uint32(at)<uint32(L){goto aT
}
dt=2
aU:du=bf
dv=dt
goto aB
aR:bf=at+ds*L
goto aS
aT:dt=3
goto aU
w:N=1024
aV:u=Fn38022(m,N+1)
a=m.M
if u==0{goto n
}
f4=Fn37997(m,l0)
a=m.M
C=m.Gophper.Dns_lookup(m,l0,f4,int32(4),u,N)
a=m.M
if base.B2i32(0<=C)&base.B2i32(C<=N)!=0{goto aW
}
Fn38023(m,u)
a=m.M
if N<C{N=C
goto aV
}
if C!= -1{goto n
}
dw=1
aX: *(*int32)(unsafe.Add(a,_consts[84]))=dw
bL=0
goto i
aW:bg=0
*_u8(a,uint32(u+C))=uint8(bg)
dx=9843598
if u==bg{goto aY
}
bh=u
aZ:f5=Fn38005(m,bh,dx)
a=m.M
O=f5+bh
f6=int32(*_u8(a,uint32(O)))
if f6==0{goto a0
}
f7=Fn37992(m,O,dx)
a=m.M
bi=f7+O
f8=int32(*_u8(a,uint32(bi)))
if f8!=0{goto a1
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
dA=O
a2:au=dA
o:if au!=0{goto a3
}
Fn38023(m,u)
a=m.M
a4: *(*int32)(unsafe.Add(a,_consts[84]))=4
bL=0
goto i
n:dw=3
goto aX
aY:dy= *(*int32)(unsafe.Add(a,_consts[85]))
if dy==0{dA=bg
goto a2
}
bh=dy
goto aZ
a0:dz=0
*(*int32)(unsafe.Add(a,_consts[85]))=dz
au=dz
goto o
a1: *(*int32)(unsafe.Add(a,_consts[85]))=bi+1
f9=0
*_u8(a,uint32(bi))=uint8(f9)
au=O
goto o
a3:s=au
bj=0
a5:g=bj<<2
h=0
ga=m.G0
p=ga-16
switch h{case 0:goto a6
case 1:goto a7
default:}
*(*int32)(unsafe.Add(a,_consts[77]))=5
A= -1
d:aP=bj+base.B2i32(A==1)
fk=9843598
bI= *(*int32)(unsafe.Add(a,_consts[85]))
if bI==0{fm=0
goto a8
}
gL=Fn38005(m,bI,fk)
a=m.M
Y=gL+bI
gM=int32(*_u8(a,uint32(Y)))
if gM==0{goto a9
}
gN=Fn37992(m,Y,fk)
a=m.M
bJ=gN+Y
gO=int32(*_u8(a,uint32(bJ)))
if gO!=0{goto ba
}
*(*int32)(unsafe.Add(a,_consts[85]))=0
fm=Y
a8:aQ=fm
p:if aQ==0{goto bb
}
if uint32(aP)<16{s=aQ
bj=aP
goto a5
}
bb:Fn38023(m,u)
a=m.M
if aP==0{goto a4
}
Z=aP
goto x
b:A=c
goto d
a7:d6=int32(*_u8(a,uint32(s)))
if d6==58{goto bc
}
d7=s
bd:n=0
t=d7
bs=d6
y= -1
be:d8=0
if base.B2i32(bs&255==58)&base.B2i32(y<d8)==d8{goto bf
}
bu=1
ef=0
*_u16(a,uint32(p|n&7<<(uint(bu)%32)))=uint16(ef)
eg=t+bu
eh=int32(*_u8(a,uint32(t)+1))
if eh==ef{goto bg
}
if n!=7{eM=eh
eN=eg
eO=n
goto q
}
bh:A=0
goto d
a6:dB=int32(*_i8(a,uint32(s)))
bk=dB-48
if 9<uint32(bk){c=h
goto b
}
dC=int32(*_i8(a,uint32(s)+1))
if 9<uint32(dC-48){goto bi
}
if dB==48{c=h
goto b
}
gb=int32(*_i8(a,uint32(s)+2))
dD=48
av=gb-dD
P=10
dE=bk*P+dC-dD
gc=base.B2i32(uint32(av)<uint32(P))
if uint32(av)<uint32(P){goto bj
}
bl=dE
bk:if 255<uint32(bl){c=h
goto b
}
if uint32(av)<uint32(P){goto bl
}
dF=2
bm:dG=bl
dH=dF
bn: *_u8(a,uint32(g)+uint32(_consts[78]))=uint8(dG)
aw=s+dH
gd=int32(*_u8(a,uint32(aw)))
if gd!=46{c=h
goto b
}
dI=aw+1
dJ=int32(*_i8(a,uint32(dI)))
bm=dJ-48
if 9<uint32(bm){c=h
goto b
}
dK=int32(*_i8(a,uint32(aw)+2))
if 9<uint32(dK-48){goto bo
}
if dJ==48{c=h
goto b
}
ge=int32(*_i8(a,uint32(aw)+3))
dL=48
ax=ge-dL
Q=10
dM=bm*Q+dK-dL
gf=base.B2i32(uint32(ax)<uint32(Q))
if uint32(ax)<uint32(Q){goto bp
}
bn=dM
bq:if 255<uint32(bn){c=h
goto b
}
if uint32(ax)<uint32(Q){goto br
}
dN=2
bs:dO=bn
dP=dN
bt: *_u8(a,uint32(g)+uint32(_consts[86]))=uint8(dO)
ay=dP+dI
gg=int32(*_u8(a,uint32(ay)))
if gg!=46{c=h
goto b
}
dQ=ay+1
dR=int32(*_i8(a,uint32(dQ)))
bo=dR-48
if 9<uint32(bo){c=h
goto b
}
dS=int32(*_i8(a,uint32(ay)+2))
if 9<uint32(dS-48){goto bu
}
if dR==48{c=h
goto b
}
gh=int32(*_i8(a,uint32(ay)+3))
dT=48
az=gh-dT
R=10
dU=bo*R+dS-dT
gi=base.B2i32(uint32(az)<uint32(R))
if uint32(az)<uint32(R){goto bv
}
bp=dU
bw:if 255<uint32(bp){c=h
goto b
}
if uint32(az)<uint32(R){goto bx
}
dV=2
by:dW=bp
dX=dV
bz: *_u8(a,uint32(g)+uint32(_consts[87]))=uint8(dW)
aA=dX+dQ
gj=int32(*_u8(a,uint32(aA)))
if gj!=46{c=h
goto b
}
dY=aA+1
dZ=int32(*_i8(a,uint32(dY)))
bq=dZ-48
if 9<uint32(bq){c=h
goto b
}
d0=int32(*_i8(a,uint32(aA)+2))
if uint32(d0-48)<=9{goto bA
}
d4=bq
d5=1
bB: *_u8(a,uint32(g)+uint32(_consts[88]))=uint8(d4)
gm=int32(*_u8(a,uint32(dY+d5)))
A=base.B2i32(gm==0)
goto d
bi:dG=bk
dH=1
goto bn
bj:bl=av+dE*P
goto bk
bl:dF=3
goto bm
bo:dO=bm
dP=1
goto bt
bp:bn=ax+dM*Q
goto bq
br:dN=3
goto bs
bu:dW=bo
dX=1
goto bz
bv:bp=az+dU*R
goto bw
bx:dV=3
goto by
bA:if dZ==48{c=h
goto b
}
gk=int32(*_i8(a,uint32(aA)+3))
d1=48
aB=gk-d1
S=10
d2=bq*S+d0-d1
gl=base.B2i32(uint32(aB)<uint32(S))
if uint32(aB)<uint32(S){goto bC
}
br=d2
bD:if 255<uint32(br){c=h
goto b
}
if uint32(aB)<uint32(S){goto bE
}
d3=2
bF:d4=br
d5=d3
goto bB
bC:br=aB+d2*S
goto bD
bE:d3=3
goto bF
bc:gn=int32(*_u8(a,uint32(s)+1))
if gn==58{d7=s+1
goto bd
}
A=0
goto d
bG:k=0
eP=int32(*_i8(a,uint32(z)))
bA=eP-48
if 9<uint32(bA){c=k
goto b
}
eQ=int32(*_i8(a,uint32(z)+1))
if 9<uint32(eQ-48){goto bH
}
if eP==48{c=k
goto b
}
gz=int32(*_i8(a,uint32(z)+2))
eR=48
aI=gz-eR
U=10
eS=bA*U+eQ-eR
gA=base.B2i32(uint32(aI)<uint32(U))
if uint32(aI)<uint32(U){goto bI
}
bB=eS
bJ:if 255<uint32(bB){c=k
goto b
}
if uint32(aI)<uint32(U){goto bK
}
eT=2
bL:eU=bB
eV=eT
bM: *_u8(a,uint32(g)+uint32(_consts[89]))=uint8(eU)
aJ=z+eV
gB=int32(*_u8(a,uint32(aJ)))
if gB!=46{c=k
goto b
}
eW=aJ+1
eX=int32(*_i8(a,uint32(eW)))
bC=eX-48
if 9<uint32(bC){c=k
goto b
}
eY=int32(*_i8(a,uint32(aJ)+2))
if 9<uint32(eY-48){goto bN
}
if eX==48{c=k
goto b
}
gC=int32(*_i8(a,uint32(aJ)+3))
eZ=48
aK=gC-eZ
V=10
e0=bC*V+eY-eZ
gD=base.B2i32(uint32(aK)<uint32(V))
if uint32(aK)<uint32(V){goto bO
}
bD=e0
bP:if 255<uint32(bD){c=k
goto b
}
if uint32(aK)<uint32(V){goto bQ
}
e1=2
bR:e2=bD
e3=e1
bS: *_u8(a,uint32(g)+uint32(_consts[90]))=uint8(e2)
aL=e3+eW
gE=int32(*_u8(a,uint32(aL)))
if gE!=46{c=k
goto b
}
e4=aL+1
e5=int32(*_i8(a,uint32(e4)))
bE=e5-48
if 9<uint32(bE){c=k
goto b
}
e6=int32(*_i8(a,uint32(aL)+2))
if 9<uint32(e6-48){goto bT
}
if e5==48{c=k
goto b
}
gF=int32(*_i8(a,uint32(aL)+3))
e7=48
aM=gF-e7
W=10
e8=bE*W+e6-e7
gG=base.B2i32(uint32(aM)<uint32(W))
if uint32(aM)<uint32(W){goto bU
}
bF=e8
bV:if 255<uint32(bF){c=k
goto b
}
if uint32(aM)<uint32(W){goto bW
}
e9=2
bX:fa=bF
fb=e9
bY: *_u8(a,uint32(g)+uint32(_consts[91]))=uint8(fa)
aN=fb+e4
gH=int32(*_u8(a,uint32(aN)))
if gH!=46{c=k
goto b
}
fc=aN+1
fd=int32(*_i8(a,uint32(fc)))
bG=fd-48
if 9<uint32(bG){c=k
goto b
}
fe=int32(*_i8(a,uint32(aN)+2))
if uint32(fe-48)<=9{goto bZ
}
fi=bG
fj=1
b0: *_u8(a,uint32(g)+uint32(_consts[92]))=uint8(fi)
gK=int32(*_u8(a,uint32(fc+fj)))
c=base.B2i32(gK==0)
goto b
q:n=n+1
t=eN
bs=eM
y=eO
goto be
b1:gy=int32(*_u8(a,uint32(bv)+1))
eM=gy
eN=bv+1
eO=y
goto q
g:eE=int32(*_u16(a,uint32(p)))
i=8
gq=eE<<(uint(i)%32)|int32(uint32(eE)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[78]))=uint16(gq)
eF=int32(*_u16(a,uint32(p)+2))
gr=eF<<(uint(i)%32)|int32(uint32(eF)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[87]))=uint16(gr)
eG=int32(*_u16(a,uint32(p)+4))
gs=eG<<(uint(i)%32)|int32(uint32(eG)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[93]))=uint16(gs)
eH=int32(*_u16(a,uint32(p)+6))
gt=eH<<(uint(i)%32)|int32(uint32(eH)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[94]))=uint16(gt)
eI=int32(*_u16(a,uint32(p)+8))
gu=eI<<(uint(i)%32)|int32(uint32(eI)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[95]))=uint16(gu)
eJ=int32(*_u16(a,uint32(p)+10))
gv=eJ<<(uint(i)%32)|int32(uint32(eJ)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[96]))=uint16(gv)
eK=int32(*_u16(a,uint32(p)+12))
gw=eK<<(uint(i)%32)|int32(uint32(eK)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[89]))=uint16(gw)
eL=int32(*_u16(a,uint32(p)+14))
gx=eL<<(uint(i)%32)|int32(uint32(eL)>>(uint(i)%32))
*_u16(a,uint32(g)+uint32(_consts[91]))=uint16(gx)
if aH==0{goto bG
}
A=1
goto d
r:ey=1
bz=p+by<<(uint(ey)%32)
ez=(T-by)<<(uint(ey)%32)+2
if ez!=0{goto b2
}
b3:if 6<T{z=aF
aH=aG
goto g
}
eA=1
eB=7-T
if eB<=eA{goto b4
}
eC=eB
b5:eD=eC<<1
if eD==0{z=aF
aH=aG
goto g
}
base.MemoryFill(m,bz,int32(0),eD)
z=aF
aH=aG
goto g
h: *_u16(a,uint32(p|n&7<<1))=uint16(aC)
bv=t+aD
aE=int32(*_u8(a,uint32(bv)))
if aE==0{goto b6
}
bw=0
if n==7{c=bw
goto b
}
if aE==58{goto b1
}
if aE!=46{c=bw
goto b
}
if base.B2i32(y<0)&base.B2i32(uint32(n)<=5)!=0{c=bw
goto b
}
eu=1
ev=n+eu
gp=0
*_u16(a,uint32(p|ev&7<<(uint(eu)%32)))=uint16(gp)
bx=ev
s:ew=0
ex=base.B2i32(aE==ew)
if y<ew{z=t
aH=ex
goto g
}
T=bx
aF=t
aG=ex
by=y
goto r
t:ej=4
ek=ei+bt<<(uint(ej)%32)
el=int32(*_i8(a,uint32(t)+2))
em=el-48
if 10<=uint32(em){goto b7
}
eo=em
b8:ep=ek<<(uint(ej)%32)+eo
eq=int32(*_i8(a,uint32(t)+3))
er=eq-48
if 10<=uint32(er){goto b9
}
et=er
ca:aC=ep<<4+et
aD=4
goto h
cb:ei=ee-87
goto t
bf:d9=base.I32_extend8_s(bs)
ea=d9-48
if 10<=uint32(ea){goto cc
}
bt=ea
cd:ec=int32(*_i8(a,uint32(t)+1))
ed=ec-48
if uint32(ed)<10{ei=ed
goto t
}
ee=ec|32
if uint32(ee-97)<=5{goto cb
}
aC=bt
aD=1
goto h
cc:eb=d9|32
if 5<uint32(eb-97){goto bh
}
bt=eb-87
goto cd
bg:T=n
aF=eg
aG=bu
by=n
goto r
ce:aC=ep
aD=3
goto h
cf:aC=ek
aD=2
goto h
b7:en=el|32
if 5<uint32(en-97){goto cf
}
eo=en-87
goto b8
b9:es=eq|32
if 5<uint32(es-97){goto ce
}
et=es-87
goto ca
b6:if 0<=y{bx=n
goto s
}
if n==7{bx=n
goto s
}
A=0
goto d
b2:base.MemoryCopy(m,bz-T<<1+14,bz,ez)
goto b3
b4:eC=eA
goto b5
bH:eU=bA
eV=1
goto bM
bI:bB=aI+eS*U
goto bJ
bK:eT=3
goto bL
bN:e2=bC
e3=1
goto bS
bO:bD=aK+e0*V
goto bP
bQ:e1=3
goto bR
bT:fa=bE
fb=1
goto bY
bU:bF=aM+e8*W
goto bV
bW:e9=3
goto bX
bZ:if fd==48{c=k
goto b
}
gI=int32(*_i8(a,uint32(aN)+3))
ff=48
aO=gI-ff
X=10
fg=bG*X+fe-ff
gJ=base.B2i32(uint32(aO)<uint32(X))
if uint32(aO)<uint32(X){goto cg
}
bH=fg
ch:if 255<uint32(bH){c=k
goto b
}
if uint32(aO)<uint32(X){goto ci
}
fh=2
cj:fi=bH
fj=fh
goto b0
cg:bH=aO+fg*X
goto ch
ci:fh=3
goto cj
a9:fl=0
*(*int32)(unsafe.Add(a,_consts[85]))=fl
aQ=fl
goto p
ba: *(*int32)(unsafe.Add(a,_consts[85]))=bJ+1
gP=0
*_u8(a,uint32(bJ))=uint8(gP)
aQ=Y
goto p
y:q=0
fp=fo
ck: *_i32(a,uint32(q)+uint32(_consts[97]))=q+28118460
*_i32(a,uint32(q)+uint32(_consts[98]))=q+28118456
*_i32(a,uint32(q)+uint32(_consts[99]))=q+28118452
*_i32(a,uint32(q)+uint32(_consts[79]))=q+28118448
bK=fp+4
if Z&-4!=bK{q=q+16
fp=bK
goto ck
}
if fn==0{goto B
}
fq=bK
goto z
C:return 0
}
func Fn14192(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,b,c,ab,i,u,v,ac,ad,w,x,ae,y,z,A,af int32
var B,C,j,k,D,l,n,o,f,p,E,F,ag,G,ah,ai int32
var H,aj,I,g,q,J,K,ak,L,N,O,al,am,P,an,ao int32
var Q,ap,aq,R,d,S,T,ar,as,r,s,U,V,W,X,Y int32
var e,Z,at,h,au,av,aw,ax int32
var aa,ay,az,aA,aB,aC,aD int64
t=0
b=m.G0
c=b+ -64
m.G0=c
ab= *_i32(a,uint32(l1))
if ab==t{goto j
}
Fn14153(m,b+-44,b+-60)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
w=0
*_i32(a,uint32(c)+60)=w
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=w
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
x=Fn31601(m,b+-28,b+-44)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if x!=0{goto k
}
y= *_i32(a,uint32(l1))
if y==0{goto l
}
z=y-1
A=z*28
af= *_i32(a,uint32(l1)+12)
B= *_i32(a,uint32(af+z<<2))
if B!=0{goto m
}
C=A
n:j=C
o:k=base.I32_div_s(j-1,int32(2))
if 3<=uint32(j){goto p
}
q:ao= *_i32(a,uint32(c)+20)
if 38347922<=ao{goto b
}
Q=Fn31622(m,b+-44,b+-60)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if Q!=0{goto r
}
R=b+ -60
d= *_i32(a,uint32(R))
S= *_i32(a,uint32(l1))
if S<d{goto s
}
if d<S{goto t
}
if 0<d{goto u
}
v:e=0
c:if e==1{goto w
}
d:h=b+ -44
aA= *_i64(a,uint32(l0)+8)
aB= *_i64(a,uint32(h)+8)
*_i64(a,uint32(l0)+8)=aB
aC= *_i64(a,uint32(l0))
aD= *_i64(a,uint32(h))
*_i64(a,uint32(l0))=aD
*_i64(a,uint32(h))=aC
*_i64(a,uint32(h)+8)=aA
Fn31597(m,b+-44)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
Fn31597(m,b+-60)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
x:m.G0=c- -64
return
b:Fn14151(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
y:Fn14149(m,9722699)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
j:i=0
*_i32(a,uint32(l0))=i
*_i32(a,uint32(l0)+8)=i
u= *_i32(a,uint32(l0)+4)
if u<=i{goto e
}
v=u<<2
if v==0{goto e
}
ac= *_i32(a,uint32(l0)+12)
base.MemoryFill(m,ac,int32(0),v)
e:goto x
a:return
k:if x== -2{goto y
}
goto b
l:j=0
goto o
m:C=A-base.I32_clz(B)+32
goto n
p:D=32-base.I32_clz(k)
l=t
z:n=D-1
o=k>>(uint(n)%32)
aa=base.I64_extend_i32_s(k)<<1-base.I64_extend_i32_s(o+l)+1
ay=int64(*_i32(a,uint32(l1)))
if uint64(ay*28)<=uint64(aa){goto A
}
G=Fn31603(m,l1,base.I32_wrap_i64(aa),b+-60,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if G==0{goto f
}
if G!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
B:goto q
f:H=b+ -60
Fn14154(m,H,0,H,b+-44)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
I= *_i32(a,uint32(c)+20)
if I==0{goto C
}
L=o+(l^ -1)
az=base.I64_div_u_s(base.I64_extend_i32_s(L),int64(28))
if uint64(base.I64_extend_i32_s(I)+az-76695842)<=18446744073632855772{goto b
}
N=b+ -44
O=Fn31619(m,N,L,N)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if O==0{goto g
}
if O!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
A:f=b+ -60
p=0
*_i32(a,uint32(f))=p
*_i32(a,uint32(f)+8)=p
E= *_i32(a,uint32(f)+4)
if E<=p{goto h
}
F=E<<2
if F==0{goto h
}
ag= *_i32(a,uint32(f)+12)
base.MemoryFill(m,ag,int32(0),F)
h:goto f
g:P=b+ -44
Fn14156(m,P,P,b+-60)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if 0<n{D=n
l=o
goto z
}
goto B
C:g=b+ -44
q=0
*_i32(a,uint32(g))=q
*_i32(a,uint32(g)+8)=q
J= *_i32(a,uint32(g)+4)
if J<=q{goto i
}
K=J<<2
if K==0{goto i
}
ak= *_i32(a,uint32(g)+12)
base.MemoryFill(m,ak,int32(0),K)
i:goto g
r:if Q!= -2{goto b
}
Fn14149(m,9722699)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
s:e=1
goto c
t:e= -1
goto c
u:T=d<<2-4
ar= *_i32(a,uint32(R)+12)
as= *_i32(a,uint32(l1)+12)
r=T+ar
s=as+T
U=d
D:V= *_i32(a,uint32(r))
W= *_i32(a,uint32(s))
if uint32(W)<uint32(V){goto E
}
if uint32(V)<uint32(W){goto F
}
X=4
Y=U-1
if Y!=0{r=r-X
s=s-X
U=Y
goto D
}
goto v
E:e=1
goto c
F:e= -1
goto c
w: *_i32(a,uint32(c)+60)=0
*_i64(a,uint32(c)+52)=1
*_i32(a,uint32(c)+44)=1
*_i64(a,uint32(c)+36)=12884901889
*_i32(a,uint32(c)+48)=b+ -12
Z=b+ -44
Fn14156(m,Z,Z,b+-28)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto d
goto d
}
func Fn15373(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var h,v,w,b,x,f,p,y,z,k,A,B,i,l,C,c int32
var D,q,E,F,G,H,I,g,r,J,n,s,K,L,N,t int32
var O,j,u,P,Q,R,S,o,T int32
var e,d int64
h=0
if l0==h{goto d
}
v= *_i32(a,uint32(l0)+4)
if v==1{goto d
}
o=h
e:return o
b:Fn15363(m,b)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
return 0
d:w= *(*int32)(unsafe.Add(a,_consts[100]))
b=m.T0[w].(func(*base.Module,int32)int32)(m,52)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
if b==0{o=h
goto e
}
e=0
*_i64(a,uint32(b)+16)=e
*_i64(a,uint32(b))=e
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=e
*_i64(a,uint32(b)+32)=e
*_i64(a,uint32(b)+24)=e
*_i64(a,uint32(b)+8)=e
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+4)=2
if l0!=0{goto k
}
*_i32(a,uint32(b)+36)=l1
k=h
f:A=Fn15578(m,l2)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
i=k
l=A
l: *_i32(a,uint32(b)+8)=l
if l==0{goto b
}
if l3==0{goto c
}
C= *(*int32)(unsafe.Add(a,_consts[100]))
c=m.T0[C].(func(*base.Module,int32)int32)(m,60)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if c==0{goto g
}
d=0
*_i64(a,uint32(c)+8)=d
*_i64(a,uint32(c))=d
*_i32(a,uint32(c)+56)=0
*_i64(a,uint32(c)+48)=d
*_i64(a,uint32(c)+40)=d
*_i64(a,uint32(c)+32)=d
*_i64(a,uint32(c)+24)=d
*_i64(a,uint32(c)+16)=d
*_i32(a,uint32(c)+8)=24056016
*_i32(a,uint32(c)+4)=3
q=Fn15578(m,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(c)+40)=q
if q==0{goto m
}
F= *(*int32)(unsafe.Add(a,_consts[101]))
if F==0{goto h
}
G= *(*int32)(unsafe.Add(a,_consts[102]))
if G==0{goto h
}
H= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[H].(func(*base.Module,int32))(m,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
h: *_i32(a,uint32(b)+16)=0
*_i32(a,uint32(b)+12)=c
*_i32(a,uint32(c)+32)=i
g=c
n: *_i32(a,uint32(g)+20)=b
r= *_i32(a,uint32(g)+24)
if r!=0{goto o
}
*_i32(a,uint32(b)+16)=g
J= *_i32(a,uint32(g)+24)
n=J
p:if n!=0{g=n
goto n
}
if i==0{goto c
}
s=Fn15507(m,i,l0,b)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if s<0{goto b
}
if s!=1{goto c
}
L=Fn15502(m,b,l3)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L<0{goto b
}
c:if l0==0{goto i
}
t= *_i32(a,uint32(l0)+44)
if t!=0{goto q
}
*_i32(a,uint32(l0)+44)=b
i:P= *(*int32)(unsafe.Add(a,_consts[101]))
if P==0{goto j
}
Q= *(*int32)(unsafe.Add(a,_consts[102]))
if Q==0{goto j
}
R= *(*int32)(unsafe.Add(a,_consts[102]))
m.T0[R].(func(*base.Module,int32))(m,b)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
j:o=b
goto e
a:return 0
k: *_i32(a,uint32(b)+36)=l1
f= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+32)=f
if f==0{goto r
}
p= *_i32(a,uint32(f)+80)
if p==0{k=f
goto f
}
y=Fn15102(m,p,l2,-1)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
i=f
l=y
goto l
r:k=0
goto f
q:j=t
s:u= *_i32(a,uint32(j)+24)
if u!=0{j=u
goto s
}
*_i32(a,uint32(b)+28)=j
*_i32(a,uint32(j)+24)=b
goto i
g: *_i32(a,uint32(b)+12)=0
goto b
m:Fn15359(m,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto g
o:n=r
goto p
}
func Fn15708(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var r,C,D,E,F,c,G,s,H,I,J,K,b,L,N,O int32
var P,Q,t,u,d,R,S,T,v,w,x,g,U,V,W,j int32
var X,Y,k,Z,aa,ab,l,n,ac,ad,o,y,h,ae,p,af int32
var ag,q,ah,ai,i,aj,ak,z,e,A,al,am,an,ao,ap,aq int32
var ar,as,B,f,at int32
var au int64
_=Z
r=0
C=m.G0
D=m.G4
if C-D<65536{goto f
}
E=m.G0
m.G0=E-32
if l0==0{goto g
}
F= *(*int32)(unsafe.Add(a,_consts[100]))
c=m.T0[F].(func(*base.Module,int32)int32)(m,200)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if c!=0{goto h
}
B=0
i:f=B
b:at=m.G0
m.G0=at+32
return f
f:base.Wasm_trap_unreachable()
for{}
g:f=0
goto b
a:return 0
h:base.MemoryFill(m,c,int32(0),int32(200))
*_i32(a,uint32(c)+28)=l0
s=Fn15070(m,50)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
*_i32(a,uint32(c)+84)=s
if s==0{goto j
}
K= *(*int32)(unsafe.Add(a,_consts[100]))
b=m.T0[K].(func(*base.Module,int32)int32)(m,128)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
*_i32(a,uint32(c)+24)=b
if b==0{goto k
}
if b==0{goto l
}
*_i32(a,uint32(b)+124)=0
*_i32(a,uint32(b)+120)=10351
*_i32(a,uint32(b)+116)=10352
*_i32(a,uint32(b)+60)=10334
*_i32(a,uint32(b)+56)=10333
*_i32(a,uint32(b)+108)= -554844497
*_i32(a,uint32(b)+104)=10341
*_i32(a,uint32(b))=10319
*_i32(a,uint32(b)+96)=10339
*_i32(a,uint32(b)+20)=10324
*_i32(a,uint32(b)+16)=10323
*_i32(a,uint32(b)+12)=10322
*_i32(a,uint32(b)+8)=10321
*_i32(a,uint32(b)+4)=10320
*_i32(a,uint32(b)+36)=10328
*_i32(a,uint32(b)+32)=10327
*_i32(a,uint32(b)+24)=10325
*_i32(a,uint32(b)+100)=10340
t=10336
*_i32(a,uint32(b)+68)=t
*_i32(a,uint32(b)+64)=10335
*_i32(a,uint32(b)+52)=10332
*_i32(a,uint32(b)+48)=10331
*_i32(a,uint32(b)+44)=10330
*_i32(a,uint32(b)+40)=10329
*_i32(a,uint32(b)+28)=10326
u=10317
*_i32(a,uint32(b)+92)=u
*_i32(a,uint32(b)+88)=u
*_i32(a,uint32(b)+84)=10316
*_i32(a,uint32(b)+80)=10338
*_i32(a,uint32(b)+76)=10337
*_i32(a,uint32(b)+72)=t
l:d= *_i32(a,uint32(c)+24)
au= *_i64(a,uint32(d)+56)
*_i32(a,uint32(d)+56)=10397
*_i32(a,uint32(d)+60)=10398
*_i64(a,uint32(c)+32)=au
R= *_i32(a,uint32(d)+108)
if R== -554844497{goto m
}
v=r
w=r
n: *_i32(a,uint32(c)+44)=w
*_i32(a,uint32(c)+40)=v
x=10401
*_i32(a,uint32(d)+72)=x
*_i64(a,uint32(c)+64)=0
g=0
*_i32(a,uint32(c))=g
U= *_i32(a,uint32(d)+68)
*_i32(a,uint32(d)+68)=x
*_i32(a,uint32(c)+48)=U
V= *_i32(a,uint32(d)+100)
*_i32(a,uint32(d)+100)=10402
*_i32(a,uint32(c)+52)=V
W= *_i32(a,uint32(c)+28)
j= *_i32(a,uint32(W)+16)
if j==g{k=g
goto c
}
X=int32(*_u8(a,uint32(j)+20))
if X&3!=0{k=g
goto c
}
Y= *_i32(a,uint32(j)+8)
k=Y
c:if uint32(k)<=3{goto o
}
p:ab= *_i32(a,uint32(c)+28)
l= *_i32(a,uint32(ab)+16)
n=0
if l==n{o=n
goto d
}
ac=int32(*_u8(a,uint32(l)+20))
if ac&3!=0{o=n
goto d
}
ad= *_i32(a,uint32(l)+8)
o=ad
d:y= *_i32(a,uint32(c)+24)
if 4<=uint32(o){goto q
}
i=0
aj=Fn15257(m,y,i,i,i,l1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z=i
e=aj
r: *_i32(a,uint32(c)+60)=z
A=0
*_i32(a,uint32(c)+56)=A
*_i32(a,uint32(c)+20)=e
if e==A{goto s
}
*_i32(a,uint32(e)+364)=1
*_i32(a,uint32(e)+272)=c
*_i32(a,uint32(e)+436)=5
*_i32(a,uint32(c)+12)=2
*_i64(a,uint32(c)+172)=0
*_i32(a,uint32(c)+156)=0
as= *_i32(a,uint32(e)+296)
*_i32(a,uint32(c)+88)=as
B=c
goto i
j:I= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[I].(func(*base.Module,int32))(m,c)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
f=0
goto b
k:N= *_i32(a,uint32(c)+84)
Fn15073(m,N)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[P].(func(*base.Module,int32))(m,c)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
f=0
goto b
m:S= *_i32(a,uint32(d)+116)
*_i32(a,uint32(d)+116)=10399
T= *_i32(a,uint32(d)+120)
*_i32(a,uint32(d)+120)=10400
v=S
w=T
goto n
o:Z=Fn15571(m,l0,4)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto p
q:h=0
ae= *_i32(a,uint32(c)+28)
p= *_i32(a,uint32(ae)+16)
if p==h{q=h
goto e
}
af=int32(*_u8(a,uint32(p)+20))
if af&3!=0{q=h
goto e
}
ag= *_i32(a,uint32(p))
q=ag
e:ah=Fn15257(m,y,h,q,4,l1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
z=4
e=ah
goto r
s:al= *_i32(a,uint32(c)+84)
Fn15073(m,al)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an= *_i32(a,uint32(c)+24)
ao= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[ao].(func(*base.Module,int32))(m,an)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aq].(func(*base.Module,int32))(m,c)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=0
goto b
}
func Fn15863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var S,T,U,g,l,n,o,v,V,w,d,W,X,Y,e,p int32
var Z,aa,x,ab,q,r,s,y,ac,z,f,ad,ae,af,A,ag int32
var B,ah,ai,C,D,E,aj,h,ak,F,i,G,t,H,al,I int32
var J,K,L,N,u,O,am,P,Q,R,j,an,ao,k,c,b int32
var ap int32
S=m.G0
T=m.G4
if S-T<65536{goto k
}
U=m.G0
m.G0=U-32
g= *_i32(a,uint32(l1)+8)
if g==0{goto h
}
l= *_i32(a,uint32(l2)+8)
if l==g{goto l
}
if l==0{goto m
}
if g==0{goto n
}
n=l
o=g
o:v=int32(*_u8(a,uint32(n)))
V=int32(*_u8(a,uint32(o)))
if v!=V{goto p
}
w=1
if v!=0{n=n+w
o=o+w
goto o
}
d=1
d:if d!=0{goto h
}
W= *_i32(a,uint32(l1)+8)
X= *_i32(a,uint32(l2)+8)
Fn15828(m,l0,13,W,X,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
b=0
a:ap=m.G0
m.G0=ap+32
return b
k:base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(l1)+12)
if e!=0{goto q
}
ai= *_i32(a,uint32(l2)+36)
if ai==0{goto e
}
C= *_i32(a,uint32(l1)+8)
if C==0{goto e
}
D=C
r:E=0
Fn15828(m,l0,19,D,E,E)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
b=0
goto a
l:d=1
goto d
m:d=0
goto d
n:d=0
goto d
p:d=0
goto d
b:return 0
e:h= *_i32(a,uint32(l1)+40)
if h==0{goto s
}
ak= *_i32(a,uint32(h))
switch ak-2{case 0:goto t
default:c= -1
case 15:goto u
}
c:b=c
goto a
q:p= *_i32(a,uint32(l2)+36)
Z=int32(*_u8(a,uint32(e)))
if Z!=0{goto v
}
if p==0{goto e
}
A= *_i32(a,uint32(l1)+8)
if A!=0{D=A
goto r
}
ag= *_i32(a,uint32(l2)+8)
B=0
Fn15828(m,l0,19,ag,B,B)
a=m.M
ah=m.ExcPending
if ah!=0{goto b
}
b=0
goto a
v:if p==0{goto w
}
q= *_i32(a,uint32(p)+8)
if q==e{goto x
}
if q==0{goto y
}
if e==0{goto z
}
r=q
s=e
A:y=int32(*_u8(a,uint32(r)))
ac=int32(*_u8(a,uint32(s)))
if y!=ac{goto B
}
z=1
if y!=0{r=r+z
s=s+z
goto A
}
f=1
f:if f!=0{goto e
}
ad= *_i32(a,uint32(l2)+8)
ae= *_i32(a,uint32(l1)+12)
Fn15828(m,l0,17,ad,ae,0)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
b=0
goto a
w:aa= *_i32(a,uint32(l2)+8)
x=0
Fn15828(m,l0,15,aa,x,x)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
b=0
goto a
x:f=1
goto f
y:f=0
goto f
z:f=0
goto f
B:f=0
goto f
s:b=1
goto a
u:if l0==0{goto C
}
K= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=K|1
L=K
D:N= *_i32(a,uint32(h)+40)
if N==0{goto i
}
u=N
E:O=Fn15863(m,l0,u,l2)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
if O==1{goto F
}
if 0<=O{goto G
}
R= -1
if l0!=0{k=R
goto g
}
c=R
goto c
t:if l0==0{goto H
}
F= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(l0)+28)=F|1
i=F
I:G= *_i32(a,uint32(h)+24)
if G==0{goto j
}
t=G
J:H=Fn15863(m,l0,t,l2)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
if H==1{goto K
}
if 0<=H{goto L
}
if l0==0{c= -1
goto c
}
*_i32(a,uint32(l0)+28)=i
b= -1
goto a
H:i=0
goto I
j:if l0==0{goto M
}
*_i32(a,uint32(l0)+28)=i
b=1
goto a
K:I=0
if l0==I{c=I
goto c
}
*_i32(a,uint32(l0)+28)=i
b=0
goto a
L:J= *_i32(a,uint32(t)+32)
if J==0{goto j
}
t=J
goto J
M:b=1
goto a
C:L=0
goto D
g: *_i32(a,uint32(l0)+28)=L
c=k
goto c
i:j=0
if l0==j{c=j
goto c
}
an= *_i32(a,uint32(l0)+48)
if an<=0{k=j
goto g
}
Fn15845(m,l0,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto b
}
k=j
goto g
F:P=1
if l0!=0{k=P
goto g
}
c=P
goto c
G:Q= *_i32(a,uint32(u)+32)
if Q==0{goto i
}
u=Q
goto E
}
func Fn16996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ag,ah,q,ai,h,i,r,s,aj,t,u,v,w,x,y,z int32
var c,d,ak,al,am,A,an,j,B,C,D,E,k,F,ao,G int32
var H,I,J,ap,l,b,K,L,N,O,n,o,P,Q,aq,R int32
var S,T,U,V,W,e,X,f,Y,Z,ar,aa,ab,as,ac,ad int32
var p,ae,g,at,au,af,av int32
if l3==0{goto e
}
h=int32(*_u8(a,uint32(l2)))
i=h& -128
if l1!=0{goto f
}
g:r=1
if l3==r{goto h
}
t=int32(*_u8(a,uint32(l2)))
if t==0{goto c
}
if t!=255{l=0
goto d
}
u=1
v=l3-u
w=3
x=v&w
y=0
if uint32(w)<=uint32(l3-2){goto i
}
C=y
D=u
j:E=C
k=D+l2
F=x
k:ao=int32(*_u8(a,uint32(k)))
G=E|ao
H=1
I=F-H
if I!=0{E=G
k=k+H
F=I
goto k
}
J=G
l:if J!=0{goto c
}
l=0
d:b=l+l3
if l0==0{g=b
goto b
}
K=l0+b
L=l2+l3
N=7
O=int32(uint32(h&128)>>(uint(N)%32))
n=base.I32_extend8_s(h)>>(uint(N)%32)
if b&1!=0{goto m
}
S=L
T=K
U=O
V=b
n:if b==1{g=b
goto b
}
W=2
e=S-W
X=V
f=T-W
Y=U
o:Z=1
ar=int32(*_u8(a,uint32(e+Z)))
aa=255
ab=Y+(ar^n)&aa
*_u8(a,uint32(f+Z))=uint8(ab)
as=int32(*_u8(a,uint32(e)))
ac=8
ad=(as^n)&aa+int32(uint32(ab)>>(uint(ac)%32))
*_u8(a,uint32(f))=uint8(ad)
p=2
ae=X-p
if ae!=0{e=e-p
X=ae
f=f-p
Y=int32(uint32(ad)>>(uint(ac)%32))
goto o
}
g=b
b:return g
e:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9121468,160,8863563)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
q=0
Fn17930(m,13,222,q,q)
a=m.M
ai=m.ExcPending
if ai==0{return 0
}
a:return 0
f: *_i32(a,uint32(l1))=i
goto g
p:Fn17928(m)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn17929(m,9121468,193,8863563)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
af=0
Fn17930(m,13,221,af,af)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
return 0
h:if l0==0{g=r
goto b
}
s=int32(*_u8(a,uint32(l2)))
if i==0{*_u8(a,uint32(l0))=uint8(s)
return 1
}
aj=0-s
*_u8(a,uint32(l0))=uint8(aj)
return 1
c:ap=int32(*_u8(a,uint32(l2)+1))
if i==ap&128{goto p
}
l= -1
goto d
i:z=y
c=0
q:d=l2+c
ak=int32(*_u8(a,uint32(d+1)))
al=int32(*_u8(a,uint32(d+2)))
am=int32(*_u8(a,uint32(d+3)))
A=4
an=int32(*_u8(a,uint32(d+A)))
j=z|ak|al|am|an
B=c+A
if v&-4!=B{z=j
c=B
goto q
}
if x==0{J=j
goto l
}
C=j
D=c+5
goto j
m:o=1
P=K-o
Q=L-o
aq=int32(*_u8(a,uint32(Q)))
R=O+(aq^n&255)
*_u8(a,uint32(P))=uint8(R)
S=Q
T=P
U=int32(uint32(R)>>8)
V=b-o
goto n
}
func Fn17028(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var aq,d,p,ar,as,I,at,au,av,J,aw,K,L,N,O,h int32
var b,q,ax,P,ay,Q,az,R,aA,aB,S,aC,aD,T,j,U int32
var V,W,X,Y,y,z,Z,aa,ab,ac,ad,r,s,l,f,t int32
var n,ae,A,af,B,ag,e,c,g,u,aE,C,aF,aG,v,aH int32
var D,ah,ai,aI,aJ,aK,w,aL,E,F,G,aM,aN,aO,aP,k int32
var i,H,aj,ak,aQ,al,aR,am,an,ao,aS,ap,aT,x,o int32
_,_,_=aE,aH,aL
aq=m.G0
d=aq-16
m.G0=d
p=l2&7
switch p-2{case 0:goto m
default:case 2:goto n
}
j:if l1==0{o=0
goto e
}
K= -1
if 4<uint32(p){o=K
goto e
}
if p==3{o=K
goto e
}
L=l0+l1
N=1
O=l3&N
h=l1
b=l0
q=0
o:switch p-N{case 0:goto p
case 1:goto q
default:case 3:goto r
}
if h<=0{goto s
}
T=int32(*_i8(a,uint32(b)))
j=T&255
if 0<=T{r=j
s=1
goto h
}
if j&224==192{goto t
}
if j&240==224{goto u
}
if j&248!=240{goto v
}
if uint32(h)<4{goto w
}
z= -3
Z=int32(*_u8(a,uint32(b)+1))
if Z&192!=128{l=z
goto f
}
aa=int32(*_i8(a,uint32(b)+2))
if-65<aa{l=z
goto f
}
ab=int32(*_i8(a,uint32(b)+3))
if-65<ab{l=z
goto f
}
ac=Z<<12&258048|j<<18&1835008
if uint32(ac-1114112)<4293918720{goto x
}
ad=63
r=ab&ad|aa&ad<<6|ac
s=4
h: *_i32(a,uint32(d+12))=r
l=s
f:f=l
a:if f<0{goto g
}
t=h-f
n=b+f
i:if l0==b{goto y
}
ae=0
z:if O!=0{goto A
}
A=0
B:if L==n{goto C
}
af=A
D:if O!=0{goto E
}
B=A
F:if l2&8!=0{goto G
}
aS= *_i32(a,uint32(d)+12)
ap=Fn17030(m,aS,B|l3,l4,l5)
a=m.M
aT=m.ExcPending
if aT!=0{goto b
}
if ap<0{goto g
}
x=ap+q
k:if n!=L{h=t
b=n
q=x
goto o
}
o=x
e:m.G0=d+16
return o
g:o= -1
goto e
m:if l1&1==0{goto j
}
Fn17928(m)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
Fn17929(m,9119359,156,8863609)
a=m.M
av=m.ExcPending
if av!=0{goto b
}
J=0
Fn17930(m,13,129,J,J)
a=m.M
aw=m.ExcPending
if aw!=0{goto b
}
goto g
n:if l1&3==0{goto j
}
Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto b
}
Fn17929(m,9119359,150,8863609)
a=m.M
as=m.ExcPending
if as!=0{goto b
}
I=0
Fn17930(m,13,133,I,I)
a=m.M
at=m.ExcPending
if at==0{o= -1
goto e
}
b:return 0
p:aD=int32(*_u8(a,uint32(b)))
*_i32(a,uint32(d)+12)=aD
t=h
n=b+1
goto i
q:aB=int32(*_u8(a,uint32(b)))
S=aB<<8
*_i32(a,uint32(d)+12)=S
aC=int32(*_u8(a,uint32(b)+1))
*_i32(a,uint32(d)+12)=S|aC
t=h
n=b+2
goto i
r:ax=int32(*_u8(a,uint32(b)))
P=ax<<24
*_i32(a,uint32(d)+12)=P
ay=int32(*_u8(a,uint32(b)+1))
Q=ay<<16|P
*_i32(a,uint32(d)+12)=Q
az=int32(*_u8(a,uint32(b)+2))
R=az<<8|Q
*_i32(a,uint32(d)+12)=R
aA=int32(*_u8(a,uint32(b)+3))
*_i32(a,uint32(d)+12)=R|aA
t=h
n=b+4
goto i
s:f=0
goto a
t:if h==1{goto H
}
U=int32(*_u8(a,uint32(b)+1))
if U&192!=128{goto I
}
V=j<<6&1984
if uint32(V)<128{goto J
}
r=U&63|V
s=2
goto h
H:f= -1
goto a
I:f= -3
goto a
J:f= -4
goto a
u:if uint32(h)<3{goto K
}
W= -3
X=int32(*_u8(a,uint32(b)+1))
if X&192!=128{l=W
goto f
}
Y=int32(*_i8(a,uint32(b)+2))
if-65<Y{l=W
goto f
}
y=X<<6&4032|j<<12&61440
if uint32(y)<2048{goto L
}
if y&63488!=55296{goto M
}
f= -2
goto a
K:f= -1
goto a
L:f= -4
goto a
M:r=y|Y&63
s=3
goto h
v:f= -2
goto a
w:f= -1
goto a
x:f= -4
goto a
y:ae=32
goto z
A:A=ae
goto B
C:af=64
goto D
E:B=af
goto F
G:ag=6
e=d+ag
c= *_i32(a,uint32(d)+12)
if e!=0{goto N
}
if 128<=uint32(c){g=4
goto l
}
i=1
c:if i<0{goto g
}
if i==0{x=q
goto k
}
H=d+6
aj=i
ak=q
O:aQ=int32(*_u8(a,uint32(H)))
al=Fn17030(m,aQ,B|l3,l4,l5)
a=m.M
aR=m.ExcPending
if aR!=0{goto b
}
if al<0{goto g
}
am=1
an=ak+al
ao=aj-am
if ao!=0{H=H+am
aj=ao
ak=an
goto O
}
x=an
goto k
l:if uint32(c)<=2047{goto P
}
if uint32(c)<=65535{goto Q
}
if 1114111<uint32(c){goto R
}
w=4
aL=base.B2i32(uint32(g)<uint32(w))
if uint32(g)<uint32(w){goto S
}
E=w
T:if e==0{k=E
goto d
}
if uint32(g)<uint32(w){k=E
goto d
}
F=63
G=128
aM=c&F|G
*_u8(a,uint32(e)+3)=uint8(aM)
aN=int32(uint32(c)>>18)|240
*_u8(a,uint32(e))=uint8(aN)
aO=int32(uint32(c)>>6)&F|G
*_u8(a,uint32(e)+2)=uint8(aO)
aP=int32(uint32(c)>>12)&F|G
*_u8(a,uint32(e)+1)=uint8(aP)
k=4
d:i=k
goto c
N:if 127<uint32(c){g=ag
goto l
}
*_u8(a,uint32(e))=uint8(c)
i=1
goto c
P:u=2
aE=base.B2i32(uint32(g)<uint32(u))
if uint32(g)<uint32(u){goto U
}
C=u
V:if e==0{k=C
goto d
}
if uint32(g)<uint32(u){k=C
goto d
}
aF=c&63|128
*_u8(a,uint32(e)+1)=uint8(aF)
aG=int32(uint32(c)>>6)|192
*_u8(a,uint32(e))=uint8(aG)
i=2
goto c
U:C= -1
goto V
Q:if c&63488==55296{goto W
}
v=3
aH=base.B2i32(uint32(g)<uint32(v))
if uint32(g)<uint32(v){goto X
}
D=v
Y:if e==0{k=D
goto d
}
if uint32(g)<uint32(v){k=D
goto d
}
ah=63
ai=128
aI=c&ah|ai
*_u8(a,uint32(e)+2)=uint8(aI)
aJ=int32(uint32(c)>>12)|224
*_u8(a,uint32(e))=uint8(aJ)
aK=int32(uint32(c)>>6)&ah|ai
*_u8(a,uint32(e)+1)=uint8(aK)
i=3
goto c
W:i= -2
goto c
X:D= -1
goto Y
R:i= -2
goto c
S:E= -1
goto T
}
func Fn17397(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var u,v,w,x,y,z,A,d,h,i,j,k,l,e,g,n int32
var B,o,C,p,q,r,D,E,F,s,f,t,G,H,I,J int32
var b,c,K int32
u=m.G0
v=m.G4
if u-v<65536{goto e
}
w=m.G0
m.G0=w-32
if l1==0{goto f
}
x= *_i32(a,uint32(l0)+4)
if x==0{goto g
}
A= *_i32(a,uint32(l0)+12)
if A==0{goto h
}
*_i32(a,uint32(l0)+12)=0
r=Fn17398(m,l0,l1)
a=m.M
D=m.ExcPending
if D!=0{goto c
}
E= *_i32(a,uint32(l0)+4)
if E==0{b=r
goto a
}
F= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=base.B2i32(F==0)
c=r
b:K=m.G0
m.G0=K+32
return c
e:base.Wasm_trap_unreachable()
for{}
f:c=1
goto b
g:y=Fn17316(m,l0,l1)
a=m.M
z=m.ExcPending
if z==0{c=y
goto b
}
c:return 0
a:c=b
goto b
d:if f!=t{b=d
goto a
}
G=Fn17313(m,l0,f+1)
a=m.M
H=m.ExcPending
if H!=0{goto c
}
if G==0{goto i
}
I= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(l0)+4)=I+1
J= *_i32(a,uint32(l0))
*_i32(a,uint32(J+f<<2))=s
b=d
goto a
h:d=1
h= *_i32(a,uint32(l0)+4)
if h<=0{goto j
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(i))
k=j+l1
*_i32(a,uint32(i))=k
if uint32(j)<=uint32(k){b=d
goto a
}
l=1
e=l
g=4
k:n= *_i32(a,uint32(l0)+4)
if n<=e{s=l
f=e
t=n
goto d
}
B= *_i32(a,uint32(l0))
o=B+g
C= *_i32(a,uint32(o))
p=1
q=C+p
*_i32(a,uint32(o))=q
if q==0{e=e+p
g=g+4
goto k
}
b=d
goto a
j:s=l1
f=0
t=h
goto d
i:c=0
goto b
}
func Fn17398(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var k,w,l,x,y,n,z,A,B,b,c,C,o,p,q,r int32
var g,s,t,h,u,d,i,e,f,v,D,j int32
k=0
if l1==k{goto e
}
w= *_i32(a,uint32(l0)+4)
if w==0{goto f
}
z= *_i32(a,uint32(l0)+12)
if z!=0{goto g
}
b= *_i32(a,uint32(l0))
c= *_i32(a,uint32(b))
C= *_i32(a,uint32(l0)+4)
if C!=1{goto b
}
if uint32(l1)<=uint32(c){goto b
}
*_i32(a,uint32(b))=l1-c
o=1
*_i32(a,uint32(l0)+12)=o
return o
e:return 1
a:return j
f:l=Fn17316(m,l0,l1)
a=m.M
x=m.ExcPending
if x!=0{goto c
}
if l==0{goto h
}
y= *_i32(a,uint32(l0)+4)
if y!=0{n=1
goto i
}
n=0
i: *_i32(a,uint32(l0)+12)=n
j=l
goto a
c:return 0
h:return 0
g: *_i32(a,uint32(l0)+12)=0
A=Fn17397(m,l0,l1)
a=m.M
B=m.ExcPending
if B!=0{goto c
}
*_i32(a,uint32(l0)+12)=1
return A
b:if uint32(l1)<=uint32(c){goto j
}
*_i32(a,uint32(b))=c-l1
p= *_i32(a,uint32(b)+4)
if p!=0{goto k
}
r=1
g=b+4
s=r
l: *_i32(a,uint32(g))= -1
t=s+1
h=g+4
u= *_i32(a,uint32(h))
if u==0{g=h
s=t
goto l
}
d=r
i=h
e=u
f=t
d: *_i32(a,uint32(i))=e-d
v=1
if d!=e{j=v
goto a
}
D= *_i32(a,uint32(l0)+4)
if f!=D-1{j=v
goto a
}
*_i32(a,uint32(l0)+4)=f
return 1
j:d=l1
i=b
e=c
f=k
goto d
k:q=1
d=q
i=b+4
e=p
f=q
goto d
}
func Fn17839(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a7,a8,a9,ba,bb,ag,bc,ah,bd,be,j,k,ai,aj,I,t int32
var bf,l,ak,al,am,bg,bh,J,K,an,ao,ap,aq,ar,u,v int32
var n,o,as,at,L,w,bi,p,au,av,aw,bj,bk,N,O,ax int32
var ay,az,aA,aB,x,y,aC,aD,f,bl,P,bm,b,aE,bn,Q int32
var bo,R,bp,q,bq,g,br,bs,bt,bu,bv,bw,bx,by,bz,d int32
var bA,bB,bC,bD,bE,bF,bG,bH,e,aF,aG,S,z,bI,r,aH int32
var aI,aJ,bJ,bK,T,U,aK,aL,aM,aN,aO,A,B,bL,bM,bN int32
var bO,bP,bQ,bR,bS,h,bT,bU,bV,bW,bX,bY,bZ,b0,i,aP int32
var aQ,V,C,b1,s,aR,aS,aT,b2,b3,W,X,aU,aV,aW,aX int32
var aY,D,E,c,aZ,b4,a0,Y,b5,F,a1,G,Z,aa,a2,a3 int32
var b6,b7,ab,ac,ad,a4,b8,b9,ae,ca,cb,a5,a6,cc,af,H int32
var cd int32
a7=m.G0
a8=m.G4
if a7-a8<65536{goto v
}
a9=m.G0
m.G0=a9-32
ba=Fn17777(m,l0,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
ag=Fn17777(m,l0,l2)
a=m.M
bc=m.ExcPending
if bc!=0{goto a
}
if ba!=0{goto w
}
ah=1
if ag!=0{af=ah
goto g
}
bd= *_i32(a,uint32(l1)+20)
if bd==0{goto m
}
be= *_i32(a,uint32(l2)+20)
if be==0{goto m
}
j= *_i32(a,uint32(l1)+8)
k= *_i32(a,uint32(l2)+8)
if k!=0{goto x
}
ai=0
y:if ai==0{goto z
}
I= *_i32(a,uint32(j)+12)
if I!=0{goto A
}
t=1
B:bf= *_i32(a,uint32(k)+12)
if I!=bf{u=t
goto c
}
l= *_i32(a,uint32(j)+4)
ak= *_i32(a,uint32(k)+4)
if ak<l{u=t
goto c
}
if I!=0{goto C
}
al= -1
D:if l<ak{goto n
}
if l<=0{goto E
}
am=l<<2-4
bg= *_i32(a,uint32(j))
bh= *_i32(a,uint32(k))
J=am+bg
K=bh+am
an=l+1
F:ao= *_i32(a,uint32(J))
ap= *_i32(a,uint32(K))
if uint32(ap)<uint32(ao){u=t
goto c
}
if uint32(ao)<uint32(ap){goto n
}
aq=4
ar=an-1
if 2<=ar{J=J-aq
K=K-aq
an=ar
goto F
}
v=0
h:if v!=0{af=ah
goto g
}
n= *_i32(a,uint32(l1)+12)
o= *_i32(a,uint32(l2)+12)
if o!=0{goto G
}
as=0
H:if as==0{goto I
}
L= *_i32(a,uint32(n)+12)
if L!=0{goto J
}
w=1
K:bi= *_i32(a,uint32(o)+12)
if L!=bi{x=w
goto d
}
p= *_i32(a,uint32(n)+4)
au= *_i32(a,uint32(o)+4)
if au<p{x=w
goto d
}
if L!=0{goto L
}
av= -1
M:if p<au{goto o
}
if p<=0{goto N
}
aw=p<<2-4
bj= *_i32(a,uint32(n))
bk= *_i32(a,uint32(o))
N=aw+bj
O=bk+aw
ax=p+1
O:ay= *_i32(a,uint32(N))
az= *_i32(a,uint32(O))
if uint32(az)<uint32(ay){x=w
goto d
}
if uint32(ay)<uint32(az){goto o
}
aA=4
aB=ax-1
if 2<=aB{N=N-aA
O=O-aA
ax=aB
goto O
}
y=0
i:H=base.B2i32(y!=0)
j:cd=m.G0
m.G0=cd+32
return H
v:base.Wasm_trap_unreachable()
for{}
a:return 0
w:H=base.B2i32(ag==0)
goto j
g:H=af
goto j
m:aC= *_i32(a,uint32(l0))
aD= *_i32(a,uint32(aC)+132)
f= *_i32(a,uint32(aC)+128)
if l3!=0{b=l3
aE=0
goto p
}
bl= *_i32(a,uint32(l0)+104)
P=Fn17281(m,bl)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
if P!=0{b=P
aE=P
goto p
}
H= -1
goto j
x:ai=j
goto y
z:if j!=0{goto P
}
aj=base.B2i32(k!=0)
Q:v=aj
goto h
P:aj= -1
goto Q
A:t= -1
goto B
c:v=u
goto h
C:al=1
goto D
n:u=al
goto c
E:v=0
goto h
G:as=n
goto H
I:if n!=0{goto R
}
at=base.B2i32(o!=0)
S:y=at
goto i
R:at= -1
goto S
J:w= -1
goto K
d:y=x
goto i
L:av=1
goto M
o:x=av
goto d
N:y=0
goto i
p:Fn17286(m,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
Q=Fn17288(m,b)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
R=Fn17288(m,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
q=Fn17288(m,b)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
g=Fn17288(m,b)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if g==0{goto T
}
bs= *_i32(a,uint32(l2)+20)
if bs==0{goto U
}
bz= *_i32(a,uint32(l1)+8)
d=bz
V:bA= *_i32(a,uint32(l1)+20)
if bA==0{goto W
}
bH= *_i32(a,uint32(l2)+8)
e=bH
X:if e!=0{goto Y
}
aF=0
Z:if aF==0{goto aa
}
S= *_i32(a,uint32(d)+12)
if S!=0{goto ab
}
z=1
ac:bI= *_i32(a,uint32(e)+12)
if S!=bI{A=z
goto e
}
r= *_i32(a,uint32(d)+4)
aH= *_i32(a,uint32(e)+4)
if aH<r{A=z
goto e
}
if S!=0{goto ad
}
aI= -1
ae:if r<aH{goto q
}
if r<=0{goto af
}
aJ=r<<2-4
bJ= *_i32(a,uint32(d))
bK= *_i32(a,uint32(e))
T=aJ+bJ
U=bK+aJ
aK=r+1
ag:aL= *_i32(a,uint32(T))
aM= *_i32(a,uint32(U))
if uint32(aM)<uint32(aL){A=z
goto e
}
if uint32(aL)<uint32(aM){goto q
}
aN=4
aO=aK-1
if 2<=aO{T=T-aN
U=U-aN
aK=aO
goto ag
}
B=0
k:if B!=0{c=1
goto b
}
bL= *_i32(a,uint32(l2)+20)
if bL==0{goto ah
}
bS= *_i32(a,uint32(l1)+12)
h=bS
ai:bT= *_i32(a,uint32(l1)+20)
if bT==0{goto aj
}
b0= *_i32(a,uint32(l2)+12)
i=b0
ak:if i!=0{goto al
}
aP=0
am:if aP==0{goto an
}
V= *_i32(a,uint32(h)+12)
if V!=0{goto ao
}
C=1
ap:b1= *_i32(a,uint32(i)+12)
if V!=b1{D=C
goto f
}
s= *_i32(a,uint32(h)+4)
aR= *_i32(a,uint32(i)+4)
if aR<s{D=C
goto f
}
if V!=0{goto aq
}
aS= -1
ar:if s<aR{goto r
}
if s<=0{goto as
}
aT=s<<2-4
b2= *_i32(a,uint32(h))
b3= *_i32(a,uint32(i))
W=aT+b2
X=b3+aT
aU=s+1
at:aV= *_i32(a,uint32(W))
aW= *_i32(a,uint32(X))
if uint32(aW)<uint32(aV){D=C
goto f
}
if uint32(aV)<uint32(aW){goto r
}
aX=4
aY=aU-1
if 2<=aY{W=W-aX
X=X-aX
aU=aY
goto at
}
E=0
l:c=base.B2i32(E!=0)
b:if b!=0{goto au
}
s:Fn17285(m,aE)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
af=c
goto g
T:c= -1
goto b
U:bt= *_i32(a,uint32(l2)+16)
bu=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,g,bt,b)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
if bu==0{goto av
}
bw= *_i32(a,uint32(l1)+8)
bx=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,Q,bw,g,b)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
if bx!=0{d=Q
goto V
}
c= -1
goto b
av:c= -1
goto b
W:bB= *_i32(a,uint32(l1)+16)
bC=m.T0[aD].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,q,bB,b)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
if bC==0{goto aw
}
bE= *_i32(a,uint32(l2)+8)
bF=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,R,bE,q,b)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
if bF!=0{e=R
goto X
}
c= -1
goto b
aw:c= -1
goto b
Y:aF=d
goto Z
aa:if d!=0{goto ax
}
aG=base.B2i32(e!=0)
ay:B=aG
goto k
ax:aG= -1
goto ay
ab:z= -1
goto ac
e:B=A
goto k
ad:aI=1
goto ae
q:A=aI
goto e
af:B=0
goto k
ah:bM= *_i32(a,uint32(l2)+16)
bN=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,g,g,bM,b)
a=m.M
bO=m.ExcPending
if bO!=0{goto a
}
if bN==0{goto az
}
bP= *_i32(a,uint32(l1)+12)
bQ=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,Q,bP,g,b)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ!=0{h=d
goto ai
}
c= -1
goto b
az:c= -1
goto b
aj:bU= *_i32(a,uint32(l1)+16)
bV=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,q,q,bU,b)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
if bV==0{goto aA
}
bX= *_i32(a,uint32(l2)+12)
bY=m.T0[f].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,l0,R,bX,q,b)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
if bY!=0{i=e
goto ak
}
c= -1
goto b
aA:c= -1
goto b
al:aP=h
goto am
an:if h!=0{goto aB
}
aQ=base.B2i32(i!=0)
aC:E=aQ
goto l
aB:aQ= -1
goto aC
ao:C= -1
goto ap
f:E=D
goto l
aq:aS=1
goto ar
r:D=aS
goto f
as:E=0
goto l
au:aZ= *_i32(a,uint32(b)+36)
if aZ!=0{goto aD
}
b4= *_i32(a,uint32(b)+24)
a0=b4-1
*_i32(a,uint32(b)+24)=a0
Y= *_i32(a,uint32(b)+32)
b5= *_i32(a,uint32(b)+20)
F= *_i32(a,uint32(b5+a0<<2))
if uint32(Y)<=uint32(F){goto t
}
a1= *_i32(a,uint32(b)+12)
G=Y-F
*_i32(a,uint32(b)+12)=a1-G
Z=1
aa=(a1-Z)&15
if G&Z==0{ab=G
ac=aa
goto u
}
a2=1
a3=G-a2
if aa!=0{ab=a3
ac=aa-a2
goto u
}
b6= *_i32(a,uint32(b)+4)
b7= *_i32(a,uint32(b6)+320)
*_i32(a,uint32(b)+4)=b7
ab=a3
ac=15
u:if Y==F+Z{goto t
}
ad=ac
a4=ab
aE:if ad==0{goto aF
}
ae=ad-1
aG:if ae!=0{goto aH
}
ca= *_i32(a,uint32(b)+4)
cb= *_i32(a,uint32(ca)+320)
*_i32(a,uint32(b)+4)=cb
a5=15
aI:a6=a4-2
if a6!=0{ad=a5
a4=a6
goto aE
}
t: *_i32(a,uint32(b)+40)=0
*_i32(a,uint32(b)+32)=F
goto s
aD: *_i32(a,uint32(b)+36)=aZ-1
goto s
aF:b8= *_i32(a,uint32(b)+4)
b9= *_i32(a,uint32(b8)+320)
*_i32(a,uint32(b)+4)=b9
ae=15
goto aG
aH:a5=ae-1
goto aI
}
func Fn18108(m*base.Module,l0 int32,l1 int32){a:=m.M
var C,c,i,b,d,D,k,E,F,e,G,o,p,H,I,q int32
var J,f,K,L,N,O,r,P,Q,R,l,S,T,U,V,n int32
var s,W,X,t,Y,u,g,v,Z,j,aa,ab,ac,w,ad,x int32
var ae,af,h,ag,ah,ai,aj,ak,y,z,al,A,am,an,ao,ap int32
var B,aq int32
var ar,as,at int64
_=af
C=m.G0
c=C-32
m.G0=c
*_i32(a,uint32(c)+24)=0
*_i32(a,uint32(c)+8)=l0
i=m.G0
b=i+ -64
m.G0=b
d=c+8
D= *_i32(a,uint32(d))
k=Fn18739(m,D,10)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F= *_i32(a,uint32(d))
e=Fn18764(m,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
o=0
*_i32(a,uint32(b)+60)=o
if e!=0{goto e
}
p=o
f:if p==0{goto g
}
f=Fn18763(m,e,0)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if f!=0{goto h
}
i:O= *(*int32)(unsafe.Add(a,_consts[103]))
*_i32(a,uint32(b)+56)=O
ar= *(*int64)(unsafe.Add(a,_consts[104]))
*_i64(a,uint32(b)+48)=ar
as= *(*int64)(unsafe.Add(a,_consts[105]))
*_i64(a,uint32(b)+40)=as
at= *(*int64)(unsafe.Add(a,_consts[106]))
*_i64(a,uint32(b)+32)=at
*_i32(a,uint32(d)+12)=9844351
r=0
*_i32(a,uint32(d)+8)=r
*_i32(a,uint32(d)+4)=f
P=int32(*_u8(a,uint32(d)+20))
Q=P&254
*_u8(a,uint32(d)+20)=uint8(Q)
*_i32(a,uint32(b)+28)=r
R= *_i32(a,uint32(d))
l=Fn18745(m,R,20,i+-36,i+-32,d)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(b)+60)=l
if l!=0{goto j
}
t=f
k:Y=int32(*_u8(a,uint32(d)+20))
if Y&1!=0{goto l
}
u=524556
m:g=t
v=u
n:Z= *_i32(a,uint32(b)+60)
if g==0{goto b
}
if Z!=0{goto b
}
j=0
if e==j{h=j
goto c
}
if g<=0{h=j
goto c
}
aa= *_i32(a,uint32(e)+8)
ab=Fn19030(m,aa)
a=m.M
if ab==0{h=j
goto c
}
ac= *_i32(a,uint32(e)+12)
w=Fn19453(m,ac,g-1)
a=m.M
if w!=0{goto o
}
x=0
p:ae= *_i32(a,uint32(e)+8)
af=Fn19030(m,ae)
a=m.M
h=x
c:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9128963,420,8831398)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(d))
aj=Fn18741(m,ai)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
y=9338874
*_i32(a,uint32(b)+12)=y
*_i32(a,uint32(b)+8)=g
if h!=0{goto q
}
z=y
r: *_i32(a,uint32(b)+4)=z
*_i32(a,uint32(b))=aj
Fn17930(m,59,v,9520611,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=b- -64
*_i32(a,uint32(c)+4)=l1
*_i32(a,uint32(c))=11370
A= *_i32(a,uint32(c)+24)
if A!=0{goto s
}
t:an=Fn18739(m,l0,10)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
Fn19226(m,an,11356,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
B= *_i32(a,uint32(c)+24)
if B!=0{goto u
}
d:m.G0=c+32
return
a:return
e:p=k
goto f
g:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9128963,363,8831398)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
q=0
Fn17930(m,59,524550,q,q)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
h:L=Fn19232(m,k,0,f,9844351,i+-4)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{g=f
v=524557
goto n
}
goto i
j:if f==0{goto v
}
n=f
s=l
w:W= *_i32(a,uint32(b)+28)
Fn19233(m,k,W,n,9844351,s,11354,11355)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
t=n
goto k
v:T=Fn18763(m,e,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(b)+60)
n=T
s=V
goto w
l:u=524557
goto m
o:ad=Fn19453(m,w,0)
a=m.M
x=ad
goto p
q:z=h
goto r
s:Fn19226(m,A,11356,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto t
u:Fn19216(m,B)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto d
goto d
}
func Fn19504(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var D,Y,Z,E,aa,c,F,d,G,q,i,r,H,ab,I,e int32
var s,j,ac,ad,ae,k,t,af,J,K,u,f,v,g,L,w int32
var N,O,l,n,P,Q,ag,R,x,S,ah,T,y,U,ai,V int32
var aj,o,ak,al,am,W,an,b,ao,h,ap,z,aq,ar,as,A int32
var at,au,av,aw,ax,ay,az,B,aA,aB,aC,aD,C,aE,X,p int32
var aF,aG int32
if l1==0{goto e
}
D=int32(*_u8(a,uint32(l1)))
if D==0{goto e
}
c=l1
F=D
d=l1
i:G=F&255
if G==58{goto f
}
if G==0{goto f
}
p=c
b:aF=int32(*_u8(a,uint32(d)))
if aF!=0{goto j
}
return 1
e:Fn17928(m)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Fn17929(m,9124096,173,8651673)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
E=0
Fn17930(m,11,113,E,E)
a=m.M
aa=m.ExcPending
if aa==0{return 0
}
a:return 0
f:q=d+1
if c==d{p=q
goto b
}
i=d-c
r=0
H= *_i32(a,uint32(l0)+4)
if H==r{goto k
}
ab= *_i32(a,uint32(H))
I=ab
l:if I<=0{y=r
goto g
}
e=r
m:s= *_i32(a,uint32(l0)+4)
j=0
if s==j{k=j
goto c
}
if e<0{k=j
goto c
}
ac= *_i32(a,uint32(s))
if ac<=e{k=j
goto c
}
ad= *_i32(a,uint32(s)+4)
ae= *_i32(a,uint32(ad+e<<2))
k=ae
c:t= *_i32(a,uint32(k))
af=Fn37997(m,t)
a=m.M
if af==i{goto n
}
o:x=e+1
S= *_i32(a,uint32(l0)+4)
if S==0{goto p
}
ah= *_i32(a,uint32(S))
T=ah
q:if x<T{e=x
goto m
}
y=x
g:U= *_i32(a,uint32(l0)+4)
if U==0{goto r
}
ai= *_i32(a,uint32(U))
V=ai
s:if y<V{p=q
goto b
}
aj= *_i32(a,uint32(l0)+4)
if aj!=0{goto h
}
o=Fn19435(m)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if o!=0{goto t
}
u: *_i32(a,uint32(l0)+4)=o
if o!=0{goto h
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9124096,198,8651673)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
W=0
Fn17930(m,11,524303,W,W)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
return 0
k:I= -1
goto l
n:if i==0{goto v
}
J=int32(*_u8(a,uint32(t)))
if J==0{goto w
}
K=1
u=t+K
f=c
v=i-K
g=J
x:L=int32(*_u8(a,uint32(f)))
if g!=L{l=f
n=g
goto d
}
if L==0{l=f
n=g
goto d
}
if v==0{l=f
n=g
goto d
}
w=1
N=f+w
O=int32(*_u8(a,uint32(u)))
if O!=0{u=u+w
f=N
v=v-w
g=O
goto x
}
l=N
n=0
d:P=l
Q=n
y:ag=int32(*_u8(a,uint32(P)))
R=Q-ag
z:if R==0{y=e
goto g
}
goto o
v:R=0
goto z
w:P=c
Q=0
goto y
p:T= -1
goto q
r:V= -1
goto s
h:b=Fn18826(m,12,9124096,202)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if b!=0{goto A
}
X=0
B:return X
t: *_i32(a,uint32(o)+24)=11952
goto u
A: *_i32(a,uint32(b)+4)=l2
h=Fn19438(m,11956)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if h!=0{goto C
}
D:if h!=0{goto E
}
F: *_i32(a,uint32(b)+8)=h
z=Fn18841(m,c,i,9124096,207)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
*_i32(a,uint32(b))=z
if z!=0{goto G
}
H:Fn18829(m,z,9124096,151)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
A= *_i32(a,uint32(b)+8)
if A!=0{goto I
}
J:Fn19451(m,A,11955)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
Fn18829(m,b,9124096,153)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return 0
C: *_i32(a,uint32(h)+20)=11957
goto D
E: *_i32(a,uint32(h)+24)=11954
goto F
K:av= *_i32(a,uint32(l0)+4)
aw=Fn19448(m,av,b)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{p=q
goto b
}
ay= *_i32(a,uint32(b))
Fn18829(m,ay,9124096,151)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
B= *_i32(a,uint32(b)+8)
if B!=0{goto L
}
M:Fn19451(m,B,11955)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn18829(m,b,9124096,153)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn17928(m)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn17929(m,9124096,214,8651673)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
C=0
Fn17930(m,11,524303,C,C)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
X=C
goto B
G:ar= *_i32(a,uint32(b)+8)
if ar!=0{goto K
}
goto H
I: *_i32(a,uint32(A)+24)=11954
goto J
L: *_i32(a,uint32(B)+24)=11954
goto M
j:aG=int32(*_u8(a,uint32(d)+1))
c=p
F=aG
d=d+1
goto i
}
func Fn20220(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var i,G,H,I,b,J,K,L,N,O,P,j,s,k,t,d int32
var Q,l,g,u,v,w,f,R,S,T,U,V,x,W,X,Y int32
var n,Z,y,aa,ab,ac,ad,o,ae,z,A,p,h,e,B,af int32
var ag,q,ah,ai,aj,ak,al,am,r,an,ao,ap,C,aq,D,E int32
var ar,as,at,F,c int32
i=0
G=m.G0
H=m.G4
if G-H<65536{goto d
}
I=m.G0
b=I-16
m.G0=b
J=int32(*_u8(a,uint32(l0)+780))
if J&1==0{c=i
goto b
}
K= *_i32(a,uint32(l0)+776)
switch K{case 0,3:c=i
goto b
case 1:goto e
default:}
f:if l5==0{goto g
}
*_i32(a,uint32(b)+12)=l4
*_i32(a,uint32(b)+8)=l5
if l1!=0{goto h
}
j=12501
i:if l1!=0{goto j
}
s=828
k:k=l0+s
if l1!=0{goto l
}
t=792
m:d=l0+t
Q= *_i32(a,uint32(d))
if Q==0{goto n
}
l=b+12
g=b+8
u= *_i32(a,uint32(g))
v= *_i32(a,uint32(d))
w=16-v
if uint32(u)<uint32(w){goto o
}
f=w
p:if f!=0{goto q
}
r:S= *_i32(a,uint32(g))
*_i32(a,uint32(g))=S-f
T= *_i32(a,uint32(d))
*_i32(a,uint32(d))=T+f
U= *_i32(a,uint32(l))
*_i32(a,uint32(l))=U+f
V= *_i32(a,uint32(g))
x=V& -16
W= *_i32(a,uint32(d))
if W!=16{p=l1
h=0
e=x
goto c
}
if uint32(l3)<=15{goto s
}
y=16
aa=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,k,l1,y)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto t
}
z=0
*_i32(a,uint32(d))=z
if l1!=0{goto u
}
A=z
v:p=A
h=y
e=x
c:if e!=0{goto w
}
aq= *_i32(a,uint32(b)+8)
D=aq
E=h
x:if D!=0{goto y
}
F=1
z: *_i32(a,uint32(l2))=E
c=F
b:m.G0=b+16
return c
d:base.Wasm_trap_unreachable()
for{}
e:L= *_i32(a,uint32(l0)+64)
N= *_i32(a,uint32(l0)+784)
O=Fn20211(m,l0+624,l0+32,L,N)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=1{c=i
goto b
}
*_i32(a,uint32(l0)+776)=2
goto f
a:return 0
g: *_i32(a,uint32(l2))=0
c=1
goto b
h:j=12500
goto i
j:s=812
goto k
l:t=788
goto m
n:p=l1
h=0
e=l5& -16
goto c
o:f=u
goto p
q:R= *_i32(a,uint32(l))
base.MemoryCopy(m,k+v,R,f)
goto r
s:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9134324,174,8802347)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
n=0
Fn17930(m,57,106,n,n)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=n
goto b
t:Fn17928(m)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
Fn17929(m,9134324,178,8802347)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
o=0
Fn17930(m,57,102,o,o)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c=o
goto b
u:A=l1+16
goto v
w:B=h+e
if uint32(l3)<uint32(B){goto A
}
ai= *_i32(a,uint32(b)+12)
aj=m.T0[j].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,ai,p,e)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{goto B
}
ao= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+12)=ao+e
ap= *_i32(a,uint32(b)+8)
C=ap-e
*_i32(a,uint32(b)+8)=C
D=C
E=B
goto x
A:Fn17928(m)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn17929(m,9134324,189,8802347)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
q=0
Fn17930(m,57,106,q,q)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
c=q
goto b
B:Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9134324,193,8802347)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
r=0
Fn17930(m,57,102,r,r)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
c=r
goto b
y:ar=Fn22824(m,k,d,16,b+12,b+8)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar!=0{at= *_i32(a,uint32(b)+8)
F=base.B2i32(at==0)
goto z
}
c=0
goto b
}
func Fn21467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var aV,k,b,aW,f,Z,aa,ab,ac,ad,g,h,aX,aY,i,w int32
var aZ,x,y,ae,a0,af,ag,ah,z,A,a1,B,ai,C,D,aj int32
var a2,E,c,a3,a4,a5,e,F,a6,a7,G,H,ak,a8,al,am int32
var an,I,J,a9,K,ao,n,d,ba,bb,bc,ap,o,aq,bd,be int32
var bf,bg,ar,L,bh,as,N,at,bi,bj,bk,au,p,av,bl,bm int32
var bn,bo,aw,O,bp,ax,P,ay,bq,br,bs,az,q,aA,bt,bu int32
var bv,bw,aB,Q,bx,aC,R,aD,by,bz,bA,aE,r,aF,bB,bC int32
var bD,bE,aG,S,bF,aH,T,aI,bG,bH,bI,aJ,s,aK,bJ,bK int32
var bL,bM,aL,U,bN,aM,V,aN,bO,bP,bQ,aO,t,aP,bR,bS int32
var bT,bU,aQ,W,bV,aR,X,aS,bW,bX,bY,bZ,j,aT,l,aU int32
var b0,Y int32
var u,v int64
_,_=aX,a4
aV=m.G0
k=aV-16
m.G0=k
b=Fn18721(m,7,8,9123581,45)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
if b==0{goto o
}
f=0
*_i32(a,uint32(b)+44)=f
*_i32(a,uint32(b)+36)=f
*_i32(a,uint32(b)+28)=f
*_i32(a,uint32(b)+20)=f
*_i32(a,uint32(b)+12)=f
*_i32(a,uint32(b)+4)=f
*_i32(a,uint32(b))=l1
*_i32(a,uint32(b)+40)=l1+240
*_i32(a,uint32(b)+32)=l1+192
*_i32(a,uint32(b)+24)=l1+144
*_i32(a,uint32(b)+16)=l1+96
*_i32(a,uint32(b)+8)=l1+48
if l3==f{Y=b
goto e
}
Z=b+40
aa=b+32
ab=b+24
ac=b+16
ad=b+8
g=l3
h=0
p:aX=9510904
aY=m.G0
i=aY-32
u=0
*_i64(a,uint32(i)+24)=u
*_i64(a,uint32(i)+16)=u
*_i64(a,uint32(i)+8)=u
*_i64(a,uint32(i))=u
w=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if w==0{goto q
}
aZ=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if aZ!=0{goto r
}
D=0
s:aj=D+1
a2=int32(*_u8(a,uint32(g+D)))
if a2==w{D=aj
goto s
}
E=aj-1
f:c=E+g
a3=int32(*_u8(a,uint32(c)))
if a3!=0{goto t
}
if h!=0{aU=h
goto g
}
Fn18829(m,b,9123581,82)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
Fn17928(m)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
Fn17929(m,9123581,83,8671517)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
*_i32(a,uint32(k)+4)=l2
*_i32(a,uint32(k))=l0
Fn17930(m,57,245,9066934,k)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
o:Y=0
e:m.G0=k+16
return Y
a:return 0
u:Fn37972(m,b,6,8,14324)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
*_i32(a,uint32(b+aU<<3))=0
Y=b
goto e
g:goto u
c:if l<6{g=d+c
h=l
goto p
}
aU=l
goto g
b:aT=h+1
*_i32(a,uint32(j)+4)=aT
l=aT
goto c
q:E=0
goto f
r:x=9510905
y=w
v:ae=i+int32(uint32(y)>>3)&28
a0= *_i32(a,uint32(ae))
af=1
*_i32(a,uint32(ae))=int32(int64(a0)|int64(af<<(uint(y)%32)))
ag=int32(*_u8(a,uint32(x)))
if ag!=0{x=x+af
y=ag
goto v
}
ah=int32(*_u8(a,uint32(g)))
if ah==0{C=g
goto h
}
z=g
A=ah
w:a1= *_i32(a,uint32(i+int32(uint32(A)>>3)&28))
if int32(uint32(a1)>>(uint(A)%32))&1==0{C=z
goto h
}
B=z+1
ai=int32(*_u8(a,uint32(B)))
if ai!=0{z=B
A=ai
goto w
}
C=B
h:E=C-g
goto f
t:a4=9510904
a5=m.G0
e=a5-32
m.G0=e
F=int32(*(*uint8)(unsafe.Add(a,_consts[107])))
if F!=0{goto x
}
y:a7=Fn37989(m,c,base.I32_extend8_s(F))
a=m.M
n=a7
d:m.G0=e+32
d=n-c
ba= *_i32(a,uint32(b)+4)
if ba<=0{goto z
}
A:bi= *_i32(a,uint32(b)+12)
if bi<=0{goto B
}
C:bq= *_i32(a,uint32(b)+20)
if bq<=0{goto D
}
E:by= *_i32(a,uint32(b)+28)
if by<=0{goto F
}
G:bG= *_i32(a,uint32(b)+36)
if bG<=0{goto H
}
I:bO= *_i32(a,uint32(b)+44)
if 0<bO{l=h
goto c
}
bP= *_i32(a,uint32(Z))
bQ= *_i32(a,uint32(bP))
aO=0
if d==aO{goto J
}
t=aO
K:aP=bQ+t
bR=int32(*_i8(a,uint32(aP)))
bS=Fn18778(m,bR)
a=m.M
bT=int32(*_i8(a,uint32(c+t)))
bU=Fn18778(m,bT)
a=m.M
aQ=bS-bU
if aQ!=0{X=aQ
goto i
}
W=0
bV=int32(*_u8(a,uint32(aP)))
if bV==W{X=W
goto i
}
aR=t+1
if uint32(aR)<uint32(d){t=aR
goto K
}
X=W
i:aS=X
L:if aS==0{j=Z
goto b
}
l=h
goto c
M:v=0
*_i64(a,uint32(e)+24)=v
*_i64(a,uint32(e)+16)=v
*_i64(a,uint32(e)+8)=v
*_i64(a,uint32(e))=v
G=9510905
H=F
N:ak=e+int32(uint32(H)>>3)&28
a8= *_i32(a,uint32(ak))
al=1
*_i32(a,uint32(ak))=int32(int64(a8)|int64(al<<(uint(H)%32)))
am=int32(*_u8(a,uint32(G)))
if am!=0{G=G+al
H=am
goto N
}
an=int32(*_u8(a,uint32(c)))
if an==0{n=c
goto d
}
I=c
J=an
O:a9= *_i32(a,uint32(e+int32(uint32(J)>>3)&28))
if int32(uint32(a9)>>(uint(J)%32))&1!=0{n=I
goto d
}
K=I+1
ao=int32(*_u8(a,uint32(K)))
if ao!=0{I=K
J=ao
goto O
}
n=K
goto d
x:a6=int32(*(*uint8)(unsafe.Add(a,_consts[108])))
if a6!=0{goto M
}
goto y
z:bb= *_i32(a,uint32(b))
bc= *_i32(a,uint32(bb))
ap=0
if d==ap{goto P
}
o=ap
Q:aq=bc+o
bd=int32(*_i8(a,uint32(aq)))
be=Fn18778(m,bd)
a=m.M
bf=int32(*_i8(a,uint32(c+o)))
bg=Fn18778(m,bf)
a=m.M
ar=be-bg
if ar!=0{N=ar
goto j
}
L=0
bh=int32(*_u8(a,uint32(aq)))
if bh==L{N=L
goto j
}
as=o+1
if uint32(as)<uint32(d){o=as
goto Q
}
N=L
j:at=N
R:if at==0{j=b
goto b
}
goto A
P:at=0
goto R
B:bj= *_i32(a,uint32(ad))
bk= *_i32(a,uint32(bj))
au=0
if d==au{goto S
}
p=au
T:av=bk+p
bl=int32(*_i8(a,uint32(av)))
bm=Fn18778(m,bl)
a=m.M
bn=int32(*_i8(a,uint32(c+p)))
bo=Fn18778(m,bn)
a=m.M
aw=bm-bo
if aw!=0{P=aw
goto k
}
O=0
bp=int32(*_u8(a,uint32(av)))
if bp==O{P=O
goto k
}
ax=p+1
if uint32(ax)<uint32(d){p=ax
goto T
}
P=O
k:ay=P
U:if ay==0{j=ad
goto b
}
goto C
S:ay=0
goto U
D:br= *_i32(a,uint32(ac))
bs= *_i32(a,uint32(br))
az=0
if d==az{goto V
}
q=az
W:aA=bs+q
bt=int32(*_i8(a,uint32(aA)))
bu=Fn18778(m,bt)
a=m.M
bv=int32(*_i8(a,uint32(c+q)))
bw=Fn18778(m,bv)
a=m.M
aB=bu-bw
if aB!=0{R=aB
goto l
}
Q=0
bx=int32(*_u8(a,uint32(aA)))
if bx==Q{R=Q
goto l
}
aC=q+1
if uint32(aC)<uint32(d){q=aC
goto W
}
R=Q
l:aD=R
X:if aD==0{j=ac
goto b
}
goto E
V:aD=0
goto X
F:bz= *_i32(a,uint32(ab))
bA= *_i32(a,uint32(bz))
aE=0
if d==aE{goto Y
}
r=aE
Z:aF=bA+r
bB=int32(*_i8(a,uint32(aF)))
bC=Fn18778(m,bB)
a=m.M
bD=int32(*_i8(a,uint32(c+r)))
bE=Fn18778(m,bD)
a=m.M
aG=bC-bE
if aG!=0{T=aG
goto m
}
S=0
bF=int32(*_u8(a,uint32(aF)))
if bF==S{T=S
goto m
}
aH=r+1
if uint32(aH)<uint32(d){r=aH
goto Z
}
T=S
m:aI=T
aa:if aI==0{j=ab
goto b
}
goto G
Y:aI=0
goto aa
H:bH= *_i32(a,uint32(aa))
bI= *_i32(a,uint32(bH))
aJ=0
if d==aJ{goto ab
}
s=aJ
ac:aK=bI+s
bJ=int32(*_i8(a,uint32(aK)))
bK=Fn18778(m,bJ)
a=m.M
bL=int32(*_i8(a,uint32(c+s)))
bM=Fn18778(m,bL)
a=m.M
aL=bK-bM
if aL!=0{V=aL
goto n
}
U=0
bN=int32(*_u8(a,uint32(aK)))
if bN==U{V=U
goto n
}
aM=s+1
if uint32(aM)<uint32(d){s=aM
goto ac
}
V=U
n:aN=V
ad:if aN==0{j=aa
goto b
}
goto I
ab:aN=0
goto ad
J:aS=0
goto L
}
func Fn22123(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var b,d,f,x,aC,aD,y,z,A,B,C,D,aE,E,F,G int32
var e,H int32
var aF,c,aG,aH,I,aI,J,aJ,K,aK,L,aL,N,aM,O,aN int64
var j,aO,aP,aQ,k,l,P,Q,R,S,T,U,n,V,W,o int64
var p,X,Y,Z,aa,q,r,ab,ac,ad,ae,af,ag,ah,ai,aj int64
var s,ak,al,g,t,h,i,am,u,v,an,ao,ap,aq,ar,as int64
var at,au,av,w,aw,ax,ay,az,aA,aB int64
b=l0+8
d= *_i32(a,uint32(b)+44)
if uint32(d)<=uint32(l3){goto h
}
H=0
i:return H
h: *_i32(a,uint32(l2))=d
f=0
if d==f{e=f
goto a
}
x= *_i32(a,uint32(b)+48)
if x==0{e=f
goto a
}
aC= *_i32(a,uint32(b)+44)
if d!=aC{e=f
goto a
}
aF= *_i64(a,uint32(b))
c=aF<<56
aG= *_i64(a,uint32(b)+32)
aD= *_i32(a,uint32(b)+40)
switch aD-1{case 0:O=c
goto b
case 1:N=c
goto c
case 2:L=c
goto d
case 3:K=c
goto e
case 4:J=c
goto f
case 5:I=c
goto g
case 6:goto j
default:j=c
}
k:aO= *_i64(a,uint32(b)+24)
aP= *_i64(a,uint32(b)+16)
aQ= *_i64(a,uint32(b)+8)
y=x
k=aG^j
l=aP
P=aO
Q=aQ
l:R=k+P
S=l+Q
T=S^base.I64_rotl(l,int64(13))
U=R+T
n=U^base.I64_rotl(T,int64(17))
V=base.I64_rotl(k,int64(16))^R
W=32
o=V+base.I64_rotl(S,W)
p=base.I64_rotl(V,int64(21))^o
X=base.I64_rotl(U,W)
z=y-1
if z!=0{y=z
k=p
l=n
P=X
Q=o
goto l
}
Y=j^o
if d==16{goto m
}
Z=255
n:aa=X^Z
A= *_i32(a,uint32(b)+52)
if A!=0{goto o
}
g=p
t=n
h=aa
i=Y
p: *_i64(a,uint32(l1))=t^i^h^g
D=1
aE= *_i32(a,uint32(b)+44)
if aE==8{e=D
goto a
}
am=t^221
E= *_i32(a,uint32(b)+52)
if E!=0{goto q
}
ay=g
az=am
aA=h
aB=i
r: *_i64(a,uint32(l1)+8)=az^aB^aA^ay
e=D
a:H=e
goto i
b:aN=int64(*_u8(a,uint32(b)+56))
j=O|aN
goto k
c:aM=int64(*_u8(a,uint32(b)+57))
O=aM<<8|N
goto b
d:aL=int64(*_u8(a,uint32(b)+58))
N=aL<<16|L
goto c
e:aK=int64(*_u8(a,uint32(b)+59))
L=aK<<24|K
goto d
f:aJ=int64(*_u8(a,uint32(b)+60))
K=aJ<<32|J
goto e
g:aI=int64(*_u8(a,uint32(b)+61))
J=aI<<40|I
goto f
j:aH=int64(*_u8(a,uint32(b)+62))
I=aH<<48|c
goto g
m:Z=238
goto n
o:B=A
q=p
r=n
ab=aa
ac=Y
s:ad=q+ab
ae=r+ac
af=ae^base.I64_rotl(r,int64(13))
ag=ad+af
ah=ag^base.I64_rotl(af,int64(17))
ai=base.I64_rotl(q,int64(16))^ad
aj=32
s=ai+base.I64_rotl(ae,aj)
ak=base.I64_rotl(ai,int64(21))^s
al=base.I64_rotl(ag,aj)
C=B-1
if C!=0{B=C
q=ak
r=ah
ab=al
ac=s
goto s
}
g=ak
t=ah
h=al
i=s
goto p
q:F=E
u=g
v=am
an=h
ao=i
t:ap=u+an
aq=v+ao
ar=aq^base.I64_rotl(v,int64(13))
as=ap+ar
at=as^base.I64_rotl(ar,int64(17))
au=base.I64_rotl(u,int64(16))^ap
av=32
w=au+base.I64_rotl(aq,av)
aw=base.I64_rotl(au,int64(21))^w
ax=base.I64_rotl(as,av)
G=F-1
if G!=0{F=G
u=aw
v=at
an=ax
ao=w
goto t
}
ay=aw
az=at
aA=ax
aB=w
goto r
}
func Fn22152(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var q,z,s,v,w,p,o,b,c,d,e,f,g,A,B,C int32
var D,E,F,G,H,I,J,K,L,N,O,P,Q,R,h,i int32
var j,k,l,n,x,y,r,S,T,U,t int32
var u int64
q=0
z=m.G0
s=z-16
m.G0=s
u=0
*_i64(a,uint32(l1)+24)=u
*_i64(a,uint32(l1)+16)=u
*_i64(a,uint32(l1)+8)=u
*_i64(a,uint32(l1))=u
v=1
if l0==q{t=v
goto c
}
w= *_i32(a,uint32(l0))
if w==0{t=v
goto c
}
p=l0
o=w
b=0
c=q
d=q
e=q
f=q
g=q
e:A=int32(*_u8(a,uint32(o)))
switch A-99{case 0:goto f
default:h=b
i=c
j=d
k=e
l=f
n=g
case 13:goto g
case 15:goto h
case 18:goto i
}
a:x=p+20
y= *_i32(a,uint32(x))
if y!=0{p=x
o=y
b=h
c=i
d=j
e=k
f=l
g=n
goto e
}
t=1
c:m.G0=s+16
return t
b:Fn17928(m)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
Fn17929(m,9110360,r,8672555)
a=m.M
T=m.ExcPending
if T!=0{goto d
}
*_i32(a,uint32(s))=o
Fn17930(m,57,252,9040380,s)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
t=0
goto c
i:R=Fn37990(m,8720376,o+1)
a=m.M
if R!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if g!=0{goto j
}
*_i32(a,uint32(l1)+8)=p
h=b
i=c
j=d
k=e
l=f
n=p
goto a
h:H=int32(*_u8(a,uint32(o)+1))
if H!=101{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
I=int32(*_u8(a,uint32(o)+2))
if I!=115{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
J=int32(*_u8(a,uint32(o)+3))
if J!=101{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
K=int32(*_u8(a,uint32(o)+4))
if K!=101{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
L=int32(*_u8(a,uint32(o)+5))
if L!=100{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
N=int32(*_u8(a,uint32(o)+6))
if N!=95{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
O=int32(*_u8(a,uint32(o)+7))
switch O-114{case 0:goto k
default:h=b
i=c
j=d
k=e
l=f
n=g
goto a
case 2:goto l
}
g:C=int32(*_u8(a,uint32(o)+1))
if C!=114{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
D=int32(*_u8(a,uint32(o)+2))
if D!=111{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
E=int32(*_u8(a,uint32(o)+3))
switch E-112{case 0:goto m
default:h=b
i=c
j=d
k=e
l=f
n=g
goto a
case 6:goto n
}
f:B=Fn37990(m,8667469,o+1)
a=m.M
if B!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if b==0{*_i32(a,uint32(l1)+4)=p
h=p
i=c
j=d
k=e
l=f
n=g
goto a
}
r=396
goto b
n:G=Fn37990(m,8936375,o+4)
a=m.M
if G!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if d!=0{goto o
}
*_i32(a,uint32(l1)+20)=p
h=b
i=c
j=p
k=e
l=f
n=g
goto a
m:F=Fn37990(m,8594317,o+4)
a=m.M
if F!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if c==0{*_i32(a,uint32(l1))=p
h=b
i=p
j=d
k=e
l=f
n=g
goto a
}
r=419
goto b
o:r=430
goto b
l:Q=Fn37990(m,8800647,o+8)
a=m.M
if Q!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if f!=0{goto p
}
*_i32(a,uint32(l1)+28)=p
h=b
i=c
j=d
k=e
l=p
n=g
goto a
k:P=Fn37990(m,8533634,o+8)
a=m.M
if P!=0{h=b
i=c
j=d
k=e
l=f
n=g
goto a
}
if e==0{*_i32(a,uint32(l1)+24)=p
h=b
i=c
j=d
k=p
l=f
n=g
goto a
}
r=472
goto b
p:r=483
goto b
j:r=502
goto b
d:return 0
}
func Fn23281(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,aS,j,P,aT,q,Q,R,S,f,B,T,C,U,V,l int32
var W,r,X,D,Y,Z,E,s,aa,ab,ac,ad,ae,af,aU,ag int32
var g,ah,n,t,b,k,u,v,d,w,ai,aj,ak,h,F,al int32
var G,am,an,o,ao,x,ap,H,aq,ar,I,y,as,at,au,av int32
var aw,ax,aV,ay,i,az,e,z,aW,aX,aA,c,aB,aY,aZ,a0 int32
var a1,a2,a3,a4,a5,a6,a7,J,a8,aC,a9,ba,bb,aD,aE,aF int32
var aG,bc,K,bd,be,aH,aI,bf,L,N,p,bg,aJ,O,bh,bi int32
var bj int32
var aK,aL,bk,bl,bm,bn,bo,bp,bq,aM,br,aN,bs,bt,aO,bu int64
var bv,aP,bw,aQ,aR int64
A=0
aS=m.G0
j=aS-16
m.G0=j
*_u8(a,uint32(l2)+22)=uint8(A)
P= *_i32(a,uint32(l2))
aT= *_i32(a,uint32(l2)+4)
q=int32(*_i8(a,uint32(l1)))
if A<=q{goto h
}
Q=int32(*_i8(a,uint32(l1)+1))
R=Q&255
if 0<=Q{goto i
}
S=int32(*_i8(a,uint32(l1)+2))
if 0<=S{goto j
}
f=j+8
B=int32(*_u8(a,uint32(l1)))
T=base.I32_extend8_s(B)
if 0<=T{goto k
}
C=int32(*_i8(a,uint32(l1)+1))
if 0<=C{goto l
}
U=C&255
V=int32(*_i8(a,uint32(l1)+2))
l=(V&127|B<<14)&2080895
if 0<=V{goto m
}
W=int32(*_i8(a,uint32(l1)+3))
r=(W&127|U<<14)&2080895
if 0<=W{goto n
}
X=int32(*_u8(a,uint32(l1)+4))
D=X|l<<14
Y=base.I32_extend8_s(X)
if 0<=Y{goto o
}
Z=int32(*_i8(a,uint32(l1)+5))
E=Z&255|r<<14
s=r|l<<7
if 0<=Z{goto p
}
aa=int32(*_i8(a,uint32(l1)+6))
ab=aa&255|D<<14
if 0<=aa{goto q
}
ad=int32(*_i8(a,uint32(l1)+7))
ae=ad&255|E<<14
af=ab&2080895
if 0<=ad{goto r
}
aU=int32(*_u8(a,uint32(l1)+8))
ag=15
*_i64(a,uint32(f))=base.I64_extend_i32_u(ae<<8&532709120|(aU|af<<(uint(ag)%32)))|base.I64_extend_i32_u(int32(uint32(Y)>>3)&ag|s<<4)<<32
g=9
b:aK= *_i64(a,uint32(j)+8)
if 4294967296<=uint64(aK){goto s
}
ah=base.I32_wrap_i64(aK)
t:n=ah
t=g
d:b=aT
k=n
u=t
v=A
u:if uint32(n)<=uint32(u){N=k
p=v
goto g
}
if uint32(l0)<uint32(k){N=k
p=v
goto g
}
d=l1+u
w=int32(*_i8(a,uint32(d)))
if 0<=w{goto v
}
ai=int32(*_i8(a,uint32(d)+1))
aj=ai&255
if 0<=ai{goto w
}
ak=int32(*_i8(a,uint32(d)+2))
if 0<=ak{goto x
}
h=j+8
F=int32(*_u8(a,uint32(d)))
al=base.I32_extend8_s(F)
if 0<=al{goto y
}
G=int32(*_i8(a,uint32(d)+1))
if 0<=G{goto z
}
am=G&255
an=int32(*_i8(a,uint32(d)+2))
o=(an&127|F<<14)&2080895
if 0<=an{goto A
}
ao=int32(*_i8(a,uint32(d)+3))
x=(ao&127|am<<14)&2080895
if 0<=ao{goto B
}
ap=int32(*_u8(a,uint32(d)+4))
H=ap|o<<14
aq=base.I32_extend8_s(ap)
if 0<=aq{goto C
}
ar=int32(*_i8(a,uint32(d)+5))
I=ar&255|x<<14
y=x|o<<7
if 0<=ar{goto D
}
as=int32(*_i8(a,uint32(d)+6))
at=as&255|H<<14
if 0<=as{goto E
}
av=int32(*_i8(a,uint32(d)+7))
aw=av&255|I<<14
ax=at&2080895
if 0<=av{goto F
}
aV=int32(*_u8(a,uint32(d)+8))
ay=15
*_i64(a,uint32(h))=base.I64_extend_i32_u(aw<<8&532709120|(aV|ax<<(uint(ay)%32)))|base.I64_extend_i32_u(int32(uint32(aq)>>3)&ay|y<<4)<<32
i=9
c:aL= *_i64(a,uint32(j)+8)
if 4294967296<=uint64(aL){goto G
}
az=base.I32_wrap_i64(aL)
H:e=az
z=i
e:aW=int32(*_u8(a,uint32(P)+4))
*_u8(a,uint32(b+18))=uint8(aW)
aX= *_i32(a,uint32(P)+12)
*_i32(a,uint32(b+20))=aX
aA=0
*_i32(a,uint32(b+24))=aA
*_i32(a,uint32(b+8))=aA
c=l1+k
switch e{case 0,11:goto I
case 1:goto J
case 2:goto K
case 3:goto L
case 4:goto M
case 5:goto N
case 6,7:goto O
case 8,9:goto P
case 10:goto Q
default:}
*_i32(a,uint32(b)+8)=c
K=1
*_i32(a,uint32(b)+12)=int32(uint32(e-12)>>(uint(K)%32))
bd=int32(*_u16(a,uint32(e&K<<(uint(K)%32))+uint32(_consts[109])))
*_u16(a,uint32(b)+16)=uint16(bd)
a:if 128<=uint32(e){goto R
}
be=int32(*_u8(a,uint32(e)+uint32(_consts[110])))
aH=be
S:aI=k+aH
bf=int32(*_u16(a,uint32(l2)+20))
L=v+1
if uint32(L&65535)<uint32(bf){b=b+40
k=aI
u=z+u
v=L
goto u
}
N=aI
p=L
g:if p&65535==0{goto f
}
if uint32(N)<=uint32(l0){goto f
}
bg=int32(*_u16(a,uint32(l2)+20))
if uint32(p&65535)<uint32(bg){goto T
}
aJ=0
U:O=b+aJ
bh=int32(*_u8(a,uint32(O+17)))
if bh&144!=0{goto V
}
bj=1
*_u16(a,uint32(O+16))=uint16(bj)
f: *_u16(a,uint32(l2)+20)=uint16(p)
m.G0=j+16
return
h:n=q
t=1
goto d
i:n=q&127<<7|R
t=2
goto d
j:n=R<<7&16256|q&127<<14|S
t=3
goto d
k: *_i64(a,uint32(f))=base.I64_extend_i32_u(B)
g=1
goto b
l: *_i64(a,uint32(f))=base.I64_extend_i32_u(C)&255|base.I64_extend_i32_u(T)&127<<7
g=2
goto b
m: *_i64(a,uint32(f))=base.I64_extend_i32_u(l|U<<7&16256)
g=3
goto b
n: *_i64(a,uint32(f))=base.I64_extend_i32_u(r|l<<7)
g=4
goto b
o: *_i64(a,uint32(f))=base.I64_extend_i32_u(D|r<<7)|base.I64_extend_i32_u(int32(uint32(l)>>18))<<32
g=5
goto b
p: *_i64(a,uint32(f))=base.I64_extend_i32_u(E|D<<7&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
g=6
goto b
q:ac=7
*_i64(a,uint32(f))=base.I64_extend_i32_u(ab&-266354561|E<<(uint(ac)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
g=ac
goto b
r: *_i64(a,uint32(f))=base.I64_extend_i32_u(ae&-266354561|af<<7)|base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
g=8
goto b
s:ah= -1
goto t
v:e=w
z=1
goto e
w:e=w&127<<7|aj
z=2
goto e
x:e=aj<<7&16256|w&127<<14|ak
z=3
goto e
y: *_i64(a,uint32(h))=base.I64_extend_i32_u(F)
i=1
goto c
z: *_i64(a,uint32(h))=base.I64_extend_i32_u(G)&255|base.I64_extend_i32_u(al)&127<<7
i=2
goto c
A: *_i64(a,uint32(h))=base.I64_extend_i32_u(o|am<<7&16256)
i=3
goto c
B: *_i64(a,uint32(h))=base.I64_extend_i32_u(x|o<<7)
i=4
goto c
C: *_i64(a,uint32(h))=base.I64_extend_i32_u(H|x<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
i=5
goto c
D: *_i64(a,uint32(h))=base.I64_extend_i32_u(I|H<<7&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>18))<<32
i=6
goto c
E:au=7
*_i64(a,uint32(h))=base.I64_extend_i32_u(at&-266354561|I<<(uint(au)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(y)>>11))<<32
i=au
goto c
F: *_i64(a,uint32(h))=base.I64_extend_i32_u(aw&-266354561|ax<<7)|base.I64_extend_i32_u(int32(uint32(y)>>4))<<32
i=8
goto c
G:az= -1
goto H
P:bc=4
*_u16(a,uint32(b)+16)=uint16(bc)
*_i64(a,uint32(b))=base.I64_extend_i32_u(e-8)
goto a
O:bp=int64(*_u8(a,uint32(c)+7))
bq=int64(*_u8(a,uint32(c)+5))
aM=16
br=int64(*_u8(a,uint32(c)+4))
aN=24
bs=int64(*_u8(a,uint32(c)+1))
bt=int64(*_u8(a,uint32(c)))
aO=bs<<(uint(aM)%64)|bt<<(uint(aN)%64)
bu=int64(*_u8(a,uint32(c)+3))
bv=int64(*_u8(a,uint32(c)+2))
aP=8
bw=int64(*_u8(a,uint32(c)+6))
aQ=bp|(bq<<(uint(aM)%64)|br<<(uint(aN)%64)|(aO|(bu|bv<<(uint(aP)%64)))<<32)|bw<<(uint(aP)%64)
if e!=6{goto W
}
aG=4
X: *_u16(a,uint32(b)+16)=uint16(aG)
*_i64(a,uint32(b))=aQ
goto a
N:a9=int32(*_u8(a,uint32(c)+1))
ba=int32(*_i8(a,uint32(c)))
bl=int64(*_u8(a,uint32(c)+5))
bm=int64(*_u8(a,uint32(c)+4))
bn=int64(*_u8(a,uint32(c)+3))
bo=int64(*_u8(a,uint32(c)+2))
bb=4
*_u16(a,uint32(b)+16)=uint16(bb)
*_i64(a,uint32(b))=bl|(bn<<16|bo<<24|bm<<8)|base.I64_extend_i32_u(a9|ba<<8)<<32
goto a
M:J= *_i32(a,uint32(c))
a8=4
*_u16(a,uint32(b)+16)=uint16(a8)
aC=8
*_i64(a,uint32(b))=base.I64_extend_i32_s(int32(uint32((J^base.I32_rotr(J,int32(16)))&-16711936)>>(uint(aC)%32))^base.I32_rotr(J,aC))
goto a
L:a4=int32(*_u8(a,uint32(c)+2))
a5=int32(*_u8(a,uint32(c)+1))
a6=int32(*_i8(a,uint32(c)))
a7=4
*_u16(a,uint32(b)+16)=uint16(a7)
*_i64(a,uint32(b))=base.I64_extend_i32_s(a4|(a5<<8|a6<<16))
goto a
K:a1=int32(*_u8(a,uint32(c)+1))
a2=int32(*_i8(a,uint32(c)))
a3=4
*_u16(a,uint32(b)+16)=uint16(a3)
*_i64(a,uint32(b))=base.I64_extend_i32_s(a1|a2<<8)
goto a
J:bk=int64(*_i8(a,uint32(c)))
a0=4
*_u16(a,uint32(b)+16)=uint16(a0)
*_i64(a,uint32(b))=bk
goto a
I:aZ=1
*_u16(a,uint32(b)+16)=uint16(aZ)
goto a
Q:aB=0
*_i32(a,uint32(b)+12)=aB
aY=1025
*_u16(a,uint32(b)+16)=uint16(aY)
*_i32(a,uint32(b))=aB
goto a
W:aD=8
if aQ&4503599627370495!=0{goto Y
}
aE=aD
Z:aR=2146435072
if aO&aR!=aR{goto aa
}
aF=aE
ab:aG=aF
goto X
Y:aE=1
goto Z
aa:aF=aD
goto ab
R:aH=int32(uint32(e-12)>>1)
goto S
T:aJ= -40
goto U
V:Fn22918(m,O)
a=m.M
bi=m.ExcPending
if bi==0{goto f
}
return
}
func Fn23809(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var n,v,w,c,r,o,s,p,x int64
var y,z,A,d,e,i,B,C,t,f,D,E,F,G,j,k int32
var H,l,I,J,K,L,N,O,P,Q,R,S,T,U,V,g int32
var W,X,Y,Z int32
var q,aa,ab,b,u,ac,h float64
_,_,_,_=G,K,Q,S
n=0
y=m.G0
z=m.G4
if y-z<65536{goto g
}
A=m.G0
d=A-32
m.G0=d
if l1==2{goto h
}
p=n
i:j= *_i32(a,uint32(l2))
k=int32(*_u16(a,uint32(j)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(k))%64)&-6148914691236517206!=0{goto c
}
if k&8!=0{goto j
}
if k&36!=0{goto k
}
if k&18==0{b=float64(0)
goto d
}
ab=Fn22865(m,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
b=ab
d: *_f64(a,uint32(d)+24)=b
if base.F64_gt(base.F64_abs(b),float64(4.503599627370496e+15))!=0{h=b
goto e
}
if p==0{goto l
}
*_f64(a,uint32(d)+8)=b
*_u32(a,uint32(d))=uint32(p)
l=Fn22877(m,8869209,d)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if l==0{goto m
}
K=Fn23116(m,l,d+24)
a=m.M
L= *(*int32)(unsafe.Add(a,_consts[111]))
if L!=0{goto n
}
o:U= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[U].(func(*base.Module,int32))(m,l)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
ac= *_f64(a,uint32(d)+24)
h=ac
e:g= *_i32(a,uint32(l0))
W=int32(*_u8(a,uint32(g)+17))
if W&144!=0{goto p
}
Y=1
*_u16(a,uint32(g)+16)=uint16(Y)
f:if base.F64_ne(h,h)!=0{goto c
}
Z=8
*_u16(a,uint32(g)+16)=uint16(Z)
*_f64(a,uint32(g))=h
c:m.G0=d+32
return
g:base.Wasm_trap_unreachable()
for{}
h:e= *_i32(a,uint32(l2)+4)
i=int32(*_u16(a,uint32(e)+16))
if int64(1)<<(uint(base.I64_extend_i32_u(i))%64)&-6148914691236517206!=0{goto c
}
if i&36!=0{goto q
}
if i&8!=0{goto r
}
if i&18==0{c=n
goto b
}
B= *_i32(a,uint32(e)+8)
if B==0{c=n
goto b
}
C=m.G0
t=16
f=C-t
m.G0=f
*_i64(a,uint32(f)+8)=0
D= *_i32(a,uint32(e)+8)
E= *_i32(a,uint32(e)+12)
F=int32(*_u8(a,uint32(e)+18))
G=Fn23037(m,D,f+8,E,F)
a=m.M
w= *_i64(a,uint32(f)+8)
m.G0=f+t
c=w
b:r=0
if r<c{goto s
}
o=r
t:if 30<=o{goto u
}
s=o
v:p=s
goto i
q:v= *_i64(a,uint32(e))
c=v
goto b
r:q= *_f64(a,uint32(e))
if base.F64_lt(q,float64(-9.223372036854775e+18))!=0{goto w
}
if base.F64_gt(q,float64(9.223372036854775e+18))!=0{goto x
}
c=base.I64_trunc_sat_f64_s(q)
goto b
w:c=int64(-9223372036854775807-1)
goto b
x:c=9223372036854775807
goto b
s:o=c
goto t
u:s=30
goto v
j:aa= *_f64(a,uint32(j))
b=aa
goto d
k:x= *_i64(a,uint32(j))
b=base.F64_convert_i64_s(x)
goto d
a:return
l:if base.F64_lt(b,float64(0))!=0{goto y
}
u=float64(0.5)
z:h=base.F64_convert_i64_s(base.I64_trunc_sat_f64_s(base.F64_add(b,u)))
goto e
y:u=float64(-0.5)
goto z
m:Fn22993(m,l0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto c
n:N= *(*int32)(unsafe.Add(a,_consts[113]))
O=m.T0[N].(func(*base.Module,int32)int32)(m,l)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=28166848
R= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=R-O
S=28166884
T= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=T-1
goto o
p:Fn22918(m,g)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto f
goto f
}
func Fn24038(m*base.Module,l0 int32)int32{a:=m.M
var B,C,D,n,b,o,E,F,G,d,h,i,p,H,q,e int32
var r,I,J,K,L,N,O,P,Q,R,S,T,f,s,t,u int32
var U,g,c,v,w,x,j,y,z,k,V,W,X,Y,Z,aa int32
var ab,ac,ad,ae,af,l,A,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar int32
_,_,_,_,_,_=N,P,Z,ab,ak,am
B=m.G0
C=m.G4
if B-C<65536{goto c
}
D=m.G0
m.G0=D-32
n=0
*_i32(a,uint32(l0)+8)=n
b= *_i32(a,uint32(l0)+4)
o= *_i32(a,uint32(b)+52)
if o==n{goto b
}
*_i32(a,uint32(b)+52)=0
E=Fn23062(m,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
G= *_i32(a,uint32(b)+44)
if G!=0{goto b
}
*_i32(a,uint32(b)+44)=E
b:d= *_i32(a,uint32(b)+12)
if d!=0{goto d
}
e: *_i32(a,uint32(b)+36)=0
c= *_i32(a,uint32(b)+104)
if c!=0{goto f
}
g:aq= *_i32(a,uint32(b)+44)
*_i32(a,uint32(b)+44)=0
ar=m.G0
m.G0=ar+32
return aq
c:base.Wasm_trap_unreachable()
for{}
a:return 0
d:h= *_i32(a,uint32(d)+12)
if 0<h{goto h
}
t=h
i:u=t<<2
if u!=0{goto j
}
k:g=0
*_i32(a,uint32(b)+48)=g
*_i32(a,uint32(b)+40)=g
*_i32(a,uint32(b)+16)=g
*_i32(a,uint32(d)+8)=g
goto e
h:i=0
p=h
l:H= *_i32(a,uint32(d)+20)
q= *_i32(a,uint32(H+i<<2))
if q!=0{goto m
}
f=p
n:s=i+1
if s<f{i=s
p=f
goto l
}
t=f
goto i
m:e=q
o:r= *_i32(a,uint32(e))
I= *(*int32)(unsafe.Add(a,_consts[111]))
if I!=0{goto p
}
q:R= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[R].(func(*base.Module,int32))(m,e)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if r!=0{e=r
goto o
}
T= *_i32(a,uint32(d)+12)
f=T
goto n
p:J= *(*int32)(unsafe.Add(a,_consts[113]))
K=m.T0[J].(func(*base.Module,int32)int32)(m,e)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N=28166848
O= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=O-K
P=28166884
Q= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=Q-1
goto q
j:U= *_i32(a,uint32(d)+20)
base.MemoryFill(m,U,int32(0),u)
goto k
f:v= *_i32(a,uint32(c))
w=1
*_i32(a,uint32(c))=v-w
if v<=w{goto r
}
s: *_i32(a,uint32(b)+104)=0
goto g
r:x= *_i32(a,uint32(c)+28)
if 0<x{goto t
}
u:ag= *(*int32)(unsafe.Add(a,_consts[111]))
if ag!=0{goto v
}
w:ao= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[ao].(func(*base.Module,int32))(m,c)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto s
t:j=c+40
y=x
z=0
x:k= *_i32(a,uint32(j))
if k!=0{goto y
}
l=y
z:A=z+1
if A<l{j=j+12
y=l
z=A
goto x
}
goto u
y:V= *(*int32)(unsafe.Add(a,_consts[111]))
if V!=0{goto A
}
B:ad= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[ad].(func(*base.Module,int32))(m,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
af= *_i32(a,uint32(c)+28)
l=af
goto z
A:W= *(*int32)(unsafe.Add(a,_consts[113]))
X=m.T0[W].(func(*base.Module,int32)int32)(m,k)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z=28166848
aa= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=aa-X
ab=28166884
ac= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=ac-1
goto B
v:ah= *(*int32)(unsafe.Add(a,_consts[113]))
ai=m.T0[ah].(func(*base.Module,int32)int32)(m,c)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=28166848
al= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=al-ai
am=28166884
an= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=an-1
goto w
}
func Fn24052(m*base.Module,l0 int32)int32{a:=m.M
var h,o,z,p,A,B,c,d,C,D,q,E,e,r,s,t int32
var b,F,u,G,i,H,j,k,f,v,w,I,x,l,J,g int32
var y,n int32
h=int32(*_u8(a,uint32(l0)))
switch h-39{case 0:goto i
case 1,2,3,5,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,29,30,31,32,33,34,35,36,37,38,40,41,42,43,44,45,46,47,48:j=l0
goto c
case 4,6:goto j
case 39:goto d
case 49:goto e
default:}
switch h-110{case 0:goto d
default:j=l0
case 10:goto e
}
c:k=j
k:f=k+1
v=int32(*_u8(a,uint32(k)))
if 245<uint32((v-58)&255){k=f
goto k
}
w=f-1
if v&255!=46{g=w
goto f
}
I=int32(*_u8(a,uint32(f)))
if uint32((I-58)&255)<246{g=w
goto f
}
x=f
l:l=x+1
J=int32(*_u8(a,uint32(l)))
if 245<uint32((J-58)&255){x=l
goto l
}
g=l
f:if l0!=g{goto m
}
y=0
n:n=y
g:return n
j:j=l0+1
goto c
a:return 0
i:b=l0+1
o:F=int32(*_u8(a,uint32(b)))
if F!=39{goto p
}
u=b+1
G=int32(*_u8(a,uint32(b)+1))
if G!=39{n=u
goto g
}
i=u
q:H=int32(*_u8(a,uint32(i)+1))
if H!=0{b=i+1
goto o
}
goto a
e:E=int32(*_u8(a,uint32(l0)+1))
if E!=39{goto a
}
e=0
r:r=l0+e
s=int32(*_u8(a,uint32(r+2)))
if uint32((s-48)&255)<10{goto h
}
switch s&255-39{case 0:goto s
default:goto a
case 26,27,28,29,30,31,58,59,60,61,62,63:goto h
}
d:o=l0+4
if h&223!=78{goto t
}
z=int32(*_u8(a,uint32(l0)+1))
if z&223!=85{goto u
}
p=108
A=int32(*_u8(a,uint32(l0)+2))
if A&223!=76{goto v
}
B=int32(*_u8(a,uint32(l0)+3))
if B&223==76{n=o
goto g
}
c=l0+3
d=p
b:C=int32(*_u8(a,uint32(c)))
D=int32(*_u8(a,uint32(C)+uint32(_consts[116])))
if d==D{goto w
}
q=0
x:return q
t:c=l0
d=110
goto b
u:c=l0+1
d=117
goto b
v:c=l0+2
d=p
goto b
w:q=o
goto x
s:if(e+2)&1!=0{goto y
}
t=r+3
z:return t
h:e=e+1
goto r
y:t=0
goto z
p:i=b
goto q
m:y=g
goto n
}
func Fn24133(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,G,H,I,g,q,h,r,J,c,s,t,K,L,N,i int32
var u,v,O,w,P,j,d,Q,R,x,y,e,S,k,T,U int32
var V,W,X,z,Y,Z,f,aa,ab,ac,ad,ae,af,b,l,ag int32
var A,ah,n,ai,aj,ak,al,am,o,an,ao,ap int32
var p,B,aq,ar,C,as,D,at,E int64
_,_,_=W,ae,ao
F= *_i32(a,uint32(l1)+88)
if F!=0{goto g
}
h:return
g:G= *_i32(a,uint32(l1)+72)
H= *_i32(a,uint32(G)+20)
if H<=0{goto i
}
I= *_i32(a,uint32(l1)+64)
g=base.B2i32(3<I)
j:q= *_i32(a,uint32(l1)+68)
if q<=0{goto c
}
h=0
r=q
p=68719476736
B=0
k:J= *_i32(a,uint32(l1)+72)
c=J+h
s=c+20
t= *_i32(a,uint32(s))
if t==0{goto c
}
if g!=0{goto l
}
i=r
m:u=0
*_i32(a,uint32(s))=u
*_i32(a,uint32(c+4))=u
C=B+1
if C<base.I64_extend_i32_s(i){h=h+32
r=i
p=p+2147483648
B=C
goto k
}
c:v=0
*_i32(a,uint32(l1)+64)=v
O= *_i32(a,uint32(l0)+44)
if O==v{goto n
}
o: *_i32(a,uint32(l1)+88)=0
goto h
i:g=0
goto j
l:aq=int64(*_i32(a,uint32(c)))
ar=int64(*_u32(a,uint32(l1)))
K= *_i32(a,uint32(c+16))
Fn24056(m,l0,p+(aq+ar<<37),K,t)
a=m.M
L=m.ExcPending
if L==0{N= *_i32(a,uint32(l1)+68)
i=N
goto m
}
a:return
n:w= *_i32(a,uint32(l1)+80)
if w<=0{goto p
}
P= *_i32(a,uint32(l1)+76)
j=P
q:d= *_i32(a,uint32(l0)+64)
Q=Fn23021(m,d,1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q!=0{goto b
}
if j==0{goto b
}
x= *_i32(a,uint32(d)+100)
y=0
e=Fn22917(m,x+40,j,base.I64_extend_i32_s(w),y,y)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
k= *_i32(a,uint32(d))
T=int32(*_u8(a,uint32(k)+84))
*_u8(a,uint32(x)+58)=uint8(T)
if e==0{goto b
}
*_i32(a,uint32(k)+64)=e
Fn22921(m,k,e)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(d))
W=Fn22912(m,V,e)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
b:as=int64(*_i32(a,uint32(l1)+88))
z= *_i32(a,uint32(l0)+64)
Y=Fn23021(m,z,2)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{goto d
}
D=base.I64_extend_i32_u(g)|as<<1
f= *_i32(a,uint32(z)+100)
aa=int32(*_u8(a,uint32(f)+97))
if aa&144!=0{goto r
}
ac=4
*_u16(a,uint32(f)+96)=uint16(ac)
*_i64(a,uint32(f)+80)=D
d:ad= *_i32(a,uint32(l0)+64)
ae=Fn22901(m,ad)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b= *_i32(a,uint32(l0)+64)
if b==0{goto s
}
l= *_i32(a,uint32(b))
at= *_i64(a,uint32(b)+136)
if 0<at{goto t
}
u:A=Fn22911(m,b)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
n=0
*_i32(a,uint32(b)+36)=n
ai=1
*_u8(a,uint32(b)+151)=uint8(ai)
E=0
*_i64(a,uint32(b)+40)=E
aj=65282
*_u16(a,uint32(b)+148)=uint16(aj)
*_i64(a,uint32(b)+28)= -4294967295
*_i64(a,uint32(b)+64)=E
*_i32(a,uint32(b)+48)=n
if A==n{goto v
}
e:al=Fn22912(m,l,A)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
o=al
f: *_i32(a,uint32(l0)+44)=o
an= *_i32(a,uint32(l0)+64)
ao=Fn23021(m,an,1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto o
p:j=9844351
goto q
r:Fn22916(m,f+80,D)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto d
s:o=0
goto f
t:Fn22910(m,l,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto u
v:ak=int32(*_u8(a,uint32(l)+87))
if ak==0{o=0
goto f
}
goto e
goto e
}
func Fn24136(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var D,E,F,c,i,j,G,k,H,l,e,h,n,o,I,J int32
var K,L,N,O,P,Q,R,S,T,f,p,q,U,V,b,W int32
var r,X,s,Y,Z,t,g,u,aa,ab,ac,ad,ae,af,ag,ah int32
var ai,aj,ak,al,v,am,w,x int32
var an,y,z,A,B,d,C int64
_,_,_,_=O,Q,ag,ai
D=m.G0
E=m.G4
if D-E<65536{goto c
}
F=m.G0
c=F-32
m.G0=c
i= *_i32(a,uint32(l1)+12)
an=int64(*_i32(a,uint32(i)+8))
y= *_i64(a,uint32(l1)+24)
z=an-y
j= *_i32(a,uint32(l1)+96)
A=base.I64_extend_i32_s(j)
if z<A{goto d
}
B=A
e:G= *_i32(a,uint32(i))
k= *_i32(a,uint32(l1)+8)
H=int32(*_u8(a,uint32(l1)+4))
if H&2!=0{goto f
}
l=k
g:e=0
h=base.I32_wrap_i64(B)
n=j
o=G+base.I32_wrap_i64(y)
d=base.I64_extend_i32_s(k)
h:m.T0[l3].(func(*base.Module,int32,int32,int32,int32))(m,l0,l2,o,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if e!=0{goto i
}
j:f=n-h
if f<=0{goto b
}
p= *_i32(a,uint32(l1))
if p==0{goto k
}
C=int64(*_u32(a,uint32(p)))
b=Fn24094(m,l0,d+C<<37+1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if b==0{goto b
}
r= *_i32(a,uint32(b)+4)
if r<=3{goto l
}
s= *_i32(a,uint32(b))
Y=int32(*_u8(a,uint32(s)+2))
Z=int32(*_u8(a,uint32(s)+3))
t=Y<<8|Z
*_i32(a,uint32(b)+8)=t
g=t
m:if base.B2i32(g<=r)&base.B2i32(4<=g)!=0{goto n
}
*_i32(a,uint32(l0)+44)=267
u= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(u)+12)
*_i32(a,uint32(c)+24)=aa
*_i64(a,uint32(c)+16)=C<<37+d+1
Fn24032(m,u,9593092,c+16)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac= *(*int32)(unsafe.Add(a,_consts[111]))
if ac!=0{goto o
}
p:ak= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b:m.G0=c+32
return
c:base.Wasm_trap_unreachable()
for{}
d:B=z
goto e
f:l= -1
goto g
a:return
i:J= *(*int32)(unsafe.Add(a,_consts[111]))
if J!=0{goto q
}
r:S= *(*int32)(unsafe.Add(a,_consts[112]))
m.T0[S].(func(*base.Module,int32))(m,e)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto j
q:K= *(*int32)(unsafe.Add(a,_consts[113]))
L=m.T0[K].(func(*base.Module,int32)int32)(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=28166848
P= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=P-L
Q=28166884
R= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=R-1
goto r
n:v=g-4
am= *_i32(a,uint32(b))
if d==base.I64_extend_i32_s(l){goto s
}
w=b
t:if uint32(f)<uint32(v){goto u
}
x=v
v:e=w
h=x
n=f
o=am+4
d=d+1
goto h
k: *_i32(a,uint32(l0)+44)=267
q= *_i32(a,uint32(l0))
U= *_i32(a,uint32(q)+12)
*_i32(a,uint32(c))=U
Fn24032(m,q,9593061,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto b
l:X= *_i32(a,uint32(b)+8)
g=X
goto m
o:ad= *(*int32)(unsafe.Add(a,_consts[113]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=28166848
ah= *(*int32)(unsafe.Add(a,_consts[114]))
*(*int32)(unsafe.Add(a,_consts[114]))=ah-ae
ai=28166884
aj= *(*int32)(unsafe.Add(a,_consts[115]))
*(*int32)(unsafe.Add(a,_consts[115]))=aj-1
goto p
s: *_i32(a,uint32(l1)+16)=b
w=0
goto t
u:x=f
goto v
}
func Fn25926(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,u,v,w,Z,c,x,d,y,z,l,aa,A,n,ab,ac int32
var ad,ae,af,h,i,j,B,o,e,C,D,E,F,b,f,g int32
var G,H,p,q,I,J,k,K,L,N,O,P,Q,R,S,T int32
var U,V,r,s,W,X,Y int32
t=0
u=36
v=24
w=56
Z= *_i32(a,uint32(l1)+8)
c=t
c:if c==3{goto d
}
x=l2^1
e:if x&1!=0{goto a
}
switch c{case 0:goto f
default:case 3:goto g
}
d=0
y= *_i32(a,uint32(l1)+12)
switch y-2{case 0,1:goto h
case 2:h=d
i=d
goto b
default:l=d
}
i:aa= *_i32(a,uint32(l1))
A=int32(uint32(aa+l)>>(uint(l)%32))
switch y-3{case 0:goto j
case 1:h=d
i=A
goto b
default:n=d
}
k:ab= *_i32(a,uint32(l1)+4)
h=int32(uint32(ab+n)>>(uint(n)%32))
i=A
b:j=c<<2
B= *_i32(a,uint32(l1+v+j))
if B==0{goto a
}
o=B
e=h
C=i
D=j+(l1+u)
E=j+(l0+u)
F=j+(l0+v)
l:if e==0{goto a
}
b=C<<(uint(base.B2i32(8<uint32(Z)))%32)
f= *_i32(a,uint32(D))
g= *_i32(a,uint32(E))
G=e&3
H= *_i32(a,uint32(F))
if 4<=uint32(e){goto m
}
U=o
V=H
n:r=U
s=V
W=G
o:if b!=0{goto p
}
q:X=W-1
if X!=0{r=r+f
s=s+g
W=X
goto o
}
a:Y=c+1
if Y!=4{c=Y
goto c
}
r:return
d:x=base.B2i32(l2&2==t)
goto e
f:ae= *_i32(a,uint32(l1)+4)
af= *_i32(a,uint32(l1))
h=ae
i=af
goto b
s:ac= *_i32(a,uint32(l1)+4)
ad= *_i32(a,uint32(l1))
o=z
e=ac
C=ad
D=l1+w
E=l0+w
F=l0+52
goto l
h:l=1
goto i
g:z= *_i32(a,uint32(l1)+52)
if z!=0{goto s
}
goto r
j:n=1
goto k
m:p=o
q=H
I=e& -4
t:J=0
k=base.B2i32(b==J)
if k==J{goto u
}
v:K=p+f
L=q+g
if k==0{goto w
}
x:N=K+f
O=L+g
if k==0{goto y
}
z:P=N+f
Q=O+g
if k==0{goto A
}
B:R=Q+g
S=P+f
T=I-4
if T!=0{p=S
q=R
I=T
goto t
}
if G==0{goto a
}
U=S
V=R
goto n
u:base.MemoryCopy(m,q,p,b)
goto v
w:base.MemoryCopy(m,L,K,b)
goto x
y:base.MemoryCopy(m,O,N,b)
goto z
A:base.MemoryCopy(m,Q,P,b)
goto B
p:base.MemoryCopy(m,s,r,b)
goto q
}
func Fn28553(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var d,s,t,u,i,j,L,N,k,v,w,b,O,aF,aG,P int32
var Q,R,aH,S,T,U,V,e,W,X,Y,Z,aa,ab,ac,ad int32
var ae,x,y,l,aI,n,o,z,c,af,A,B,C,ag,ah,ai int32
var aJ,aj,ak,al,am,an,ao,ap,aq,f,ar,as,at,au,av,aw int32
var ax,ay,az,D,E,p,aK,aA,aL,aB,aM,aN,aO,aP,aQ,aR int32
var aS,q,aT,F,aU,g,G,aV,aW,aC,aX,H,aY,aZ,a0,r float64
var a1,I,a2,h,J,a3,a4,aD,a5,K,a6,a7,a8,aE,a9 float64
_=aP
d=0
aS= *_f64(a,uint32(l0)+24)
s= *_i32(a,uint32(l0)+32)
if l2==d{i=d
goto a
}
if s<=0{i=d
goto a
}
*_i32(a,uint32(l2)+4)=0
t=s<<4
u=Fn26111(m,8,t)
a=m.M
*_i32(a,uint32(l2))=u
if u==0{i=d
goto a
}
*_i32(a,uint32(l2)+4)=s
if t!=0{goto e
}
f:i=1
a:if i!=0{goto g
}
aO= *(*int32)(unsafe.Add(a,_consts[117]))
aP=Fn37951(m,9725060,19,1,aO)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto h
}
return 0
e:base.MemoryFill(m,u,int32(0),t)
goto f
b:if b!=0{goto i
}
j:return 1
g:j= *_i32(a,uint32(l0)+32)
L=0
if L<j{goto k
}
N=L
l:k=d
v=8
w=d
m:if k==N{goto n
}
aL= *_i32(a,uint32(l2))
aB=aL+v
aM= *_i32(a,uint32(l0)+32)
a8= *_f64(a,uint32(l0)+24)
aE= *_f64(a,uint32(l0)+16)
*_f64(a,uint32(aB-8))=base.F64_add(base.F64_mul(base.F64_div(base.F64_convert_i32_s(k),base.F64_convert_i32_s(aM-1)),base.F64_sub(a8,aE)),aE)
aN= *_i32(a,uint32(l0)+8)
a9= *_f64(a,uint32(aN+w))
*_f64(a,uint32(aB))=a9
k=k+1
v=v+16
w=w+8
goto m
k:N=j
goto l
n:b=Fn26111(m,8,j<<3)
a=m.M
if b==0{goto o
}
aG= *_i32(a,uint32(l0)+32)
P=aG<<3
if P!=0{goto p
}
q:if l1<0{goto r
}
Q=l1
s:R= *_i32(a,uint32(l0)+32)
aH= *_i32(a,uint32(l2)+4)
S=aH-1
if R<S{goto t
}
T=S
u:U= *_i32(a,uint32(l0)+32)
V=U-1
e=1
v:if e<T{goto w
}
x:n= *_i32(a,uint32(l2)+4)
if n<3{goto b
}
o=2
z=b+8
c=1
y:if o==n{goto z
}
a6= *_f64(a,uint32(z))
a7= *_f64(a,uint32(b+c<<3))
if base.F64_lt(a6,a7)!=0{goto A
}
aA=c
B:o=o+1
z=z+8
c=aA
goto y
o:if l2!=0{goto C
}
D:return 0
C:O= *_i32(a,uint32(l2))
if O!=0{goto E
}
F: *_i64(a,uint32(l2))=0
goto D
E:aF= *_i32(a,uint32(O-4))
Fn38023(m,aF)
a=m.M
goto F
p:base.MemoryFill(m,b,int32(0),P)
goto q
r:Q=j
goto s
t:T=R
goto u
w:W= *_i32(a,uint32(l2))
X=4
Y=W+e<<(uint(X)%32)
q= *_f64(a,uint32(Y-16))
aT=Fn28546(m,l0,q)
a=m.M
Z=e+1
aa=W+Z<<(uint(X)%32)
F= *_f64(a,uint32(aa))
aU=Fn28546(m,l0,F)
a=m.M
ab=base.I32_trunc_sat_f64_s(base.F64_ceil(aU))
if ab<V{goto G
}
ac=V
H:ad=base.I32_trunc_sat_f64_s(base.F64_floor(aT))
ae=0
if ae<ad{goto I
}
x=ae
J:y=x<<3
l=x
g=float64(0)
K:if ac<l{goto L
}
G=Fn28552(m,l0,l)
a=m.M
if base.F64_lt(G,q)!=0{H=g
goto c
}
if base.F64_ge(G,F)!=0{H=g
goto c
}
aI= *_i32(a,uint32(l0)+8)
aV= *_f64(a,uint32(aI+y))
aW= *_f64(a,uint32(Y-8))
aC=base.F64_div(base.F64_sub(G,q),base.F64_sub(F,q))
aX= *_f64(a,uint32(aa)+8)
H=base.F64_add(g,base.F64_abs(base.F64_sub(aV,base.F64_add(base.F64_mul(aW,base.F64_sub(float64(1),aC)),base.F64_mul(aC,aX)))))
c:y=y+8
l=l+1
g=H
goto K
G:ac=ab
goto H
I:x=ad
goto J
L: *_f64(a,uint32(b+e<<3))=base.F64_mul(base.F64_div(float64(255),base.F64_convert_i32_s(U)),g)
e=Z
goto v
z:af=1
A=c-af
B=c+af
C= *_i32(a,uint32(l2))
if n<=Q{goto M
}
N:ah=(n+(c^ -1))<<4
if ah!=0{goto O
}
P:aJ= *_i32(a,uint32(l2)+4)
aj=1
ak=aJ-aj
*_i32(a,uint32(l2)+4)=ak
al=ak-aj
if B<al{goto Q
}
am=al
R:an=1
if A<=an{goto S
}
ao=A
T:ap= *_i32(a,uint32(l0)+32)
aq=ap-1
f=ao
U:if f<am{goto V
}
goto x
M:aY= *_f64(a,uint32(b+c<<3))
ag=4
aZ= *_f64(a,uint32(C+B<<(uint(ag)%32)))
a0= *_f64(a,uint32(C+A<<(uint(ag)%32)))
if base.F64_gt(base.F64_div(aY,base.F64_sub(aZ,a0)),base.F64_div(base.F64_mul(aS,float64(0.00625)),float64(255)))!=0{goto b
}
goto N
O:ai=C+c<<4
base.MemoryCopy(m,ai,ai+16,ah)
goto P
Q:am=B
goto R
S:ao=an
goto T
V:ar= *_i32(a,uint32(l2))
as=4
at=ar+f<<(uint(as)%32)
r= *_f64(a,uint32(at-16))
a1=Fn28546(m,l0,r)
a=m.M
au=f+1
av=ar+au<<(uint(as)%32)
I= *_f64(a,uint32(av))
a2=Fn28546(m,l0,I)
a=m.M
aw=base.I32_trunc_sat_f64_s(base.F64_ceil(a2))
if aw<aq{goto W
}
ax=aq
X:ay=base.I32_trunc_sat_f64_s(base.F64_floor(a1))
az=0
if az<ay{goto Y
}
D=az
Z:E=D<<3
p=D
h=float64(0)
aa:if ax<p{goto ab
}
J=Fn28552(m,l0,p)
a=m.M
if base.F64_lt(J,r)!=0{K=h
goto d
}
if base.F64_ge(J,I)!=0{K=h
goto d
}
aK= *_i32(a,uint32(l0)+8)
a3= *_f64(a,uint32(aK+E))
a4= *_f64(a,uint32(at-8))
aD=base.F64_div(base.F64_sub(J,r),base.F64_sub(I,r))
a5= *_f64(a,uint32(av)+8)
K=base.F64_add(h,base.F64_abs(base.F64_sub(a3,base.F64_add(base.F64_mul(a4,base.F64_sub(float64(1),aD)),base.F64_mul(aD,a5)))))
d:E=E+8
p=p+1
h=K
goto aa
W:ax=aw
goto X
Y:D=ay
goto Z
ab: *_f64(a,uint32(b+f<<3))=base.F64_mul(base.F64_div(float64(255),base.F64_convert_i32_s(ap)),h)
f=au
goto U
A:aA=o-1
goto B
h:return 0
i:aR= *_i32(a,uint32(b-4))
Fn38023(m,aR)
a=m.M
goto j
}
func Fn29155(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,V,b,q,r,s,t,W,X,c,u,v,w,x,Y,Z int32
var y,d,aa,h,z,A,e,B,C,ab,f,D,E,i,F,j int32
var ac,G,H,I,g,k,l,J,ad,ae,af,ag,ah,K,ai,L int32
var N,O,aj,P,ak,Q,al,am,an,ao,ap,aq,ar,R,S,n int32
var T,as,o,at,U int32
var au int64
p=0
V=m.G0
b=V-16
m.G0=b
q=l0+224
r=p
s= -1
t=p
h:if s!=1{goto i
}
c=t
u=r
j:if u!=0{goto k
}
*_i32(a,uint32(l0)+220)=1
l:w= *_i32(a,uint32(c)+uint32(_consts[118]))
x= *_i32(a,uint32(c)+uint32(_consts[119]))
m:Y=int32(*_u8(a,uint32(l1)+16))
if Y!=0{goto b
}
Z= *_i32(a,uint32(l1)+4)
if Z!=0{goto b
}
y=16
d= *_i32(a,uint32(c)+4)
aa= *_i32(a,uint32(d)+12)
h= *_i32(a,uint32(l1)+8)
z=h<<4
A=aa-z
if y<=A{goto n
}
e=A
o:B=0
if B<e{goto p
}
C=B
q:ab= *_i32(a,uint32(d)+16)
f= *_i32(a,uint32(l1)+12)
D=ab-f<<4
E=0
if E<D{goto r
}
i=E
s:if 16<=i{goto t
}
F=i
u:j=2
ac= *_i32(a,uint32(d)+36)
G= *_i32(a,uint32(d)+44)
H=ac+G*z<<(uint(j)%32)+f<<6
I= *_i32(a,uint32(H))
g=0
k=H
v:if g==C{goto a
}
l=0
w:J=l+4
if F<<(uint(j)%32)+4==J{goto x
}
ad= *_i32(a,uint32(l+k))
ae=int32(*_u8(a,uint32(ad)+132))
if ae!=0{l=J
goto w
}
if e<=g{goto a
}
if f&1!=0{goto y
}
z:if h&1==0{goto c
}
ag=int32(*_u8(a,uint32(I)))
if(ag-13)&253!=0{goto c
}
a:ah= *_i32(a,uint32(l1)+12)
K=ah+1
*_i32(a,uint32(l1)+12)=K
if w==K{goto A
}
d:goto m
e:m.G0=b+16
return U
B: *_i32(a,uint32(l0)+220)=0
U=1
goto e
i:W= *_i32(a,uint32(l0))
X= *_i32(a,uint32(W)+uint32(_consts[120]))
if b!=0{*_i32(a,uint32(q)+4)=1
*_i32(a,uint32(q))=b
c=X
u=0
goto j
}
base.Wasm_trap_unreachable()
for{}
k:v=0
*_i32(a,uint32(l0)+220)=v
U=v
goto e
b:goto B
n:e=y
goto o
p:C=e
goto q
r:i=D
goto s
t:F=16
goto u
x:g=g+1
k=k+G<<(uint(j)%32)
goto v
C:ar=int32(m.ExcTag)
au=int64(m.ExcVals[0])
m.ExcPending=0
if ar==0{goto D
}
m.ExcPending=1
E:return 0
c:N= *_i32(a,uint32(c)+uint32(_consts[121]))
O=1
*_i32(a,uint32(c)+uint32(_consts[121]))=N+O
*_i32(a,uint32(b)+12)=h
*_i32(a,uint32(b)+8)=f
*_i32(a,uint32(b)+4)=N
aj= *_i32(a,uint32(l1)+12)
P=aj+O
*_i32(a,uint32(l1)+12)=P
if w==P{goto F
}
f:al= *_i32(a,uint32(b)+12)
am= *_i32(a,uint32(b)+8)
an= *_i32(a,uint32(b)+4)
ao= *_i32(a,uint32(l0))
ap= *_i32(a,uint32(ao)+uint32(_consts[122]))
Fn29458(m,c,al,am,an,ap)
a=m.M
aq=m.ExcPending
if aq!=0{goto C
}
goto l
y:af=int32(*_u8(a,uint32(I)))
if af&254==14{goto a
}
goto z
A:ai= *_i32(a,uint32(l1)+8)
L=ai+1
*_i32(a,uint32(l1)+8)=L
if x!=L{*_i32(a,uint32(l1)+12)=0
goto d
}
*_i32(a,uint32(l1)+4)=1
goto d
F:ak= *_i32(a,uint32(l1)+8)
Q=ak+1
*_i32(a,uint32(l1)+8)=Q
if x!=Q{*_i32(a,uint32(l1)+12)=0
goto f
}
*_i32(a,uint32(l1)+4)=1
goto f
D:R=int32(au)
m.G0=b
S= *_i32(a,uint32(R+4))
n= *_i32(a,uint32(R))
T= *_i32(a,uint32(n)+4)
if T==0{goto g
}
if b==0{goto g
}
as= *_i32(a,uint32(n))
if as==b{goto G
}
o=0
H:if o!=0{r=S
s=o
t=c
goto h
}
Fn14365(m,n,S)
a=m.M
at=m.ExcPending
if at!=0{goto E
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
G:o=T
goto H
}
func Fn29175(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var U,b,h,p,q,f,V,r,W,s,t,i,u,X,Y,v int32
var w,j,Z,k,aa,x,ab,ac,ad,l,ae,af,y,ag,ah,ai int32
var z,aj,ak,A,al,B,am,g,C,D,an,c,E,F,G,H int32
var ao,I,ap,aq,ar,as,J,at,au,av,aw,K,ax,d,L,ay int32
var az,N,aA,n,O,P,Q,aB,aC,o,R,S,aD,e,T,aE int32
var aF int32
var aG int64
_=au
U=m.G0
b=U-240
m.G0=b
h= -1
p=int32(*_i16(a,uint32(l2)))
q=31
f=3
V=int32(uint32(p+int32(uint32(p^h)>>(uint(q)%32))+f)>>(uint(f)%32))
*_u16(a,uint32(b)+236)=uint16(V)
r=int32(*_i16(a,uint32(l2)+2))
W=int32(uint32(r+int32(uint32(r^h)>>(uint(q)%32))+f)>>(uint(f)%32))
*_u16(a,uint32(b)+238)=uint16(W)
s= *_i32(a,uint32(l0)+uint32(_consts[123]))
t= *_i32(a,uint32(l0)+uint32(_consts[124]))
if s<t{goto e
}
i=t
f:if i<=4{goto g
}
u=i
h:X= *_i32(a,uint32(l1)+uint32(_consts[125]))
Y= *_i32(a,uint32(X))
v=int32(*_u8(a,uint32(Y)))
w=h
i:j=w+1
if u<<(uint(j)%32)<1023{w=j
goto i
}
Z= *_i32(a,uint32(l0)+uint32(_consts[126]))
k= *_i32(a,uint32(l1)+288)
aa= *_i32(a,uint32(l0)+uint32(_consts[127]))
if k==aa{goto j
}
x=l1+130112
ab= *_i32(a,uint32(l1)+uint32(_consts[130]))
if k==ab{l=x
goto c
}
ac= *(*int32)(unsafe.Add(a,_consts[131]))
m.T0[ac].(func(*base.Module,int32,int32,int32))(m,l1+133288,k,0)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=x
c:ae= *_i32(a,uint32(l0)+uint32(_consts[128]))
if ae!=0{goto k
}
y=0
l:ag= *_i32(a,uint32(b)+236)
*_i32(a,uint32(b)+16)=ag
Fn29256(m,b+92,l0,l1,v,l2,b+16,l,1,y)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+236)
*_i32(a,uint32(b)+12)=ai
z=0
aj=Fn29272(m,b+12,b+92,Z+j,z,b+88,b+76,z)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==2147483647{goto d
}
A=b+20
al= *_i32(a,uint32(l0))
B=56
base.MemoryCopy(m,A,al+v*B+52144,B)
am= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+8)=am
g=b+192
C= *_i32(a,uint32(b)+104)
D= *_i32(a,uint32(b)+100)
an=m.G0
c=an-16
m.G0=c
E=8
F=b+E
G=int32(*_i16(a,uint32(F)))
H=3
ao=G<<(uint(H)%32)
*_u16(a,uint32(c)+12)=uint16(ao)
I=int32(*_i16(a,uint32(F)+2))
ap=I<<(uint(H)%32)
*_u16(a,uint32(c)+14)=uint16(ap)
aq= *_i32(a,uint32(C))
ar= *_i32(a,uint32(C)+16)
as= *_i32(a,uint32(D))
J= *_i32(a,uint32(D)+16)
at= *_i32(a,uint32(A)+12)
au=m.T0[at].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,aq,ar,I+(as+G*J),J,c+E)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(c)+8)
K=c+12
ax=m.G0
d=ax-16
m.G0=d
L=int32(*_u8(a,uint32(g)+8))
if L==4{e=0
goto b
}
aG=int64(*_i32(a,uint32(g)+24))
ay= *_i32(a,uint32(g)+12)
az=int32(*_u16(a,uint32(K)+2))
N= *_i32(a,uint32(g))
aA=int32(*_u16(a,uint32(N)+2))
n=az-aA
*_u16(a,uint32(d)+14)=uint16(n)
O=15
P=base.I32_extend16_s(n)>>(uint(O)%32)
Q=n^P-P
aB=int32(*_u16(a,uint32(K)))
aC=int32(*_u16(a,uint32(N)))
o=aB-aC
*_u16(a,uint32(d)+12)=uint16(o)
R=base.I32_extend16_s(o)>>(uint(O)%32)
S=o^R-R
switch L{case 0:goto m
case 1:goto n
default:e=0
case 3:goto o
}
b:m.G0=d+16
m.G0=c+16
T=e+aw+32
aE= *_i32(a,uint32(l4))
if aE<=T{goto d
}
*_i32(a,uint32(l4))=T
aF= *_i32(a,uint32(b)+88)
*_i32(a,uint32(l3))=aF
d:m.G0=b+240
return
e:i=s
goto f
g:u=4
goto h
j:l=l0+423716
goto c
a:return
k:af=int32(*_u8(a,uint32(l0)+uint32(_consts[129])))
y=af
goto l
o:e=(base.I32_extend16_s(Q)+base.I32_extend16_s(S))>>3
goto b
n:e=(base.I32_extend16_s(Q)+base.I32_extend16_s(S))>>2
goto b
m:aD=Fn29264(m,d+12,ay,b+208)
a=m.M
e=base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_s(aD)*aG- -8192)>>14))
goto b
}
func Fn29886(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var t,k,b,c,l,d,e,u,Q,R,v,S,w,x,n,y int32
var o,T,U,h,z,V,W,X,Y,A,f,B,Z,aa,C,ab int32
var D,E,p,F,q,ac,ad,i,G,ae,af,ag,ah,H,g,I int32
var ai,aj,J,ak,K,L,r,N,s,al,am,j,O,an,ao,ap int32
var aq,P int32
t=1
k=l2<<(uint(t)%32)|t
b= *(*int32)(unsafe.Add(a,_consts[132]))
c= *(*int32)(unsafe.Add(a,_consts[133]))
l= *(*int32)(unsafe.Add(a,_consts[134]))
d= *(*int32)(unsafe.Add(a,_consts[135]))
e=l0+5
u=16
for{Q=int32(*_u8(a,uint32(e-3)))
R=int32(*_u8(a,uint32(e)))
v=Q-R
S=int32(*_u8(a,uint32(d+v)))
w=2
x=e-w
n=int32(*_u8(a,uint32(x)))
y=e-1
o=int32(*_u8(a,uint32(y)))
T=int32(*_u8(a,uint32(d+(n-o))))
if S+T<<(uint(w)%32)<=k{U=int32(*_i8(a,uint32(v+l)))
h=3
z=U+(o-n)*h
V=int32(*_i8(a,uint32(c+(z+4)>>(uint(h)%32))))
W=int32(*_i8(a,uint32(c+(z+h)>>(uint(h)%32))))
X=int32(*_u8(a,uint32(W+(n+b))))
*_u8(a,uint32(x))=uint8(X)
Y=int32(*_u8(a,uint32(b+(o-V))))
*_u8(a,uint32(y))=uint8(Y)
}else{}
A=u-1
if A!=0{e=l1+e
u=A
continue
}
break
break
}
f=l0+9
B=16
for{Z=int32(*_u8(a,uint32(f-3)))
aa=int32(*_u8(a,uint32(f)))
C=Z-aa
ab=int32(*_u8(a,uint32(d+C)))
D=2
E=f-D
p=int32(*_u8(a,uint32(E)))
F=f-1
q=int32(*_u8(a,uint32(F)))
ac=int32(*_u8(a,uint32(d+(p-q))))
if ab+ac<<(uint(D)%32)<=k{ad=int32(*_i8(a,uint32(C+l)))
i=3
G=ad+(q-p)*i
ae=int32(*_i8(a,uint32(c+(G+4)>>(uint(i)%32))))
af=int32(*_i8(a,uint32(c+(G+i)>>(uint(i)%32))))
ag=int32(*_u8(a,uint32(af+(p+b))))
*_u8(a,uint32(E))=uint8(ag)
ah=int32(*_u8(a,uint32(b+(q-ae))))
*_u8(a,uint32(F))=uint8(ah)
}else{}
H=B-1
if H!=0{f=l1+f
B=H
continue
}
break
break
}
g=l0+13
I=16
for{ai=int32(*_u8(a,uint32(g-3)))
aj=int32(*_u8(a,uint32(g)))
J=ai-aj
ak=int32(*_u8(a,uint32(d+J)))
K=2
L=g-K
r=int32(*_u8(a,uint32(L)))
N=g-1
s=int32(*_u8(a,uint32(N)))
al=int32(*_u8(a,uint32(d+(r-s))))
if ak+al<<(uint(K)%32)<=k{am=int32(*_i8(a,uint32(J+l)))
j=3
O=am+(s-r)*j
an=int32(*_i8(a,uint32(c+(O+4)>>(uint(j)%32))))
ao=int32(*_i8(a,uint32(c+(O+j)>>(uint(j)%32))))
ap=int32(*_u8(a,uint32(ao+(r+b))))
*_u8(a,uint32(L))=uint8(ap)
aq=int32(*_u8(a,uint32(b+(s-an))))
*_u8(a,uint32(N))=uint8(aq)
}else{}
P=I-1
if P!=0{g=l1+g
I=P
continue
}
break
break
}
return
}
func Fn30374(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,ag,ah,b,e,f,ai,x,aj,y,z,c,ak,al,am,an int32
var ao,g,A,h,B,C,i,j,D,E,ap,k,F,G,H,I int32
var l,n,aq,ar,J,K,L,as,o,N,at,O,au,av,aw,ax int32
var ay,az,aA,P,Q,R,aB,S,p,d,q,T,r,aC,U,s int32
var V,W,X,Y,Z,t,u,aD,aE,aa,ab,ac,ad,aF,v,ae int32
var af int32
w= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(w){goto a
}
ag= *_i32(a,uint32(l0)+332)
ah= *_i32(a,uint32(ag)+20)
b= *_i32(a,uint32(l0)+340)
e=b+16
f=w
e:ai= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(ai){goto a
}
x= *_i32(a,uint32(b)+60)
aj= *_i32(a,uint32(l0)+236)
y=aj-x
z=l3-f
if uint32(y)<uint32(z){goto f
}
c=z
g:ak= *_i32(a,uint32(l0)+352)
al= *_i32(a,uint32(ak)+8)
m.T0[al].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+f<<2,e,x,c)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
an= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=an+c
ao= *_i32(a,uint32(b)+60)
g=ao+c
*_i32(a,uint32(b)+60)=g
A= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=A-c
h= *_i32(a,uint32(l0)+236)
if c!=A{goto c
}
if h<=g{goto c
}
B= *_i32(a,uint32(l0)+60)
if 0<B{goto h
}
O=h
i: *_i32(a,uint32(b)+60)=O
j:au= *_i32(a,uint32(l5))
av= *_i32(a,uint32(l0)+356)
aw= *_i32(a,uint32(av)+8)
m.T0[aw].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,0,l4,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(b)+60)=0
ay= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=ay+1
k:az= *_i32(a,uint32(b)+56)
if az!=0{goto d
}
aA= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(aA){goto d
}
P= *_i32(a,uint32(l0)+60)
if 0<P{goto l
}
m: *_i32(a,uint32(l5))=l6
return
a:return
f:c=y
goto g
b:return
c:if g!=h{goto k
}
goto j
h:C=B
i=0
n:j= *_i32(a,uint32(b)+60)
D= *_i32(a,uint32(l0)+236)
if j<D{goto o
}
o=C
p:N=i+1
if N<o{C=o
i=N
goto n
}
at= *_i32(a,uint32(l0)+236)
O=at
goto i
o:E= *_i32(a,uint32(e+i<<2))
ap= *_i32(a,uint32(l0)+28)
k=j
q:F=1
G=ap<<(uint(F)%32)
H=2
I=F
l=E+k<<(uint(H)%32)
n=E+(j-1)<<(uint(H)%32)
r:if G!=0{goto s
}
t:J=4
K=I-1
if K!=0{I=K
l=l+J
n=n+J
goto r
}
L=k+1
if D!=L{k=L
goto q
}
as= *_i32(a,uint32(l0)+60)
o=as
goto p
s:aq= *_i32(a,uint32(l))
ar= *_i32(a,uint32(n))
base.MemoryCopy(m,aq,ar,G)
goto t
d:af= *_i32(a,uint32(l2))
if uint32(af)<uint32(l3){f=af
goto e
}
goto a
l:Q=0
if ah!=0{goto u
}
R=3
v:aB= *_i32(a,uint32(l0)+68)
S=P
p=Q
d=aB
w:q= *_i32(a,uint32(d)+12)
T= *_i32(a,uint32(l5))
r=q*T
if r<l6*q{goto x
}
v=S
y:ae=p+1
if ae<v{S=v
p=ae
d=d+84
goto w
}
goto m
u:R=Q
goto v
x:aC= *_i32(a,uint32(d)+28)
U= *_i32(a,uint32(l4+p<<2))
s=r
V=q*(l6-T)
z:W=1
X=aC<<(uint(R)%32)<<(uint(W)%32)
Y=2
Z=W
t=U+s<<(uint(Y)%32)
u=U+(r-1)<<(uint(Y)%32)
A:if X!=0{goto B
}
C:aa=4
ab=Z-1
if ab!=0{Z=ab
t=t+aa
u=u+aa
goto A
}
ac=1
ad=V-ac
if ad!=0{s=s+ac
V=ad
goto z
}
aF= *_i32(a,uint32(l0)+60)
v=aF
goto y
B:aD= *_i32(a,uint32(t))
aE= *_i32(a,uint32(u))
base.MemoryCopy(m,aD,aE,X)
goto C
}
func Fn30376(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32){a:=m.M
var w,ag,ah,b,e,f,ai,x,aj,y,z,c,ak,al,am,an int32
var ao,g,A,h,B,C,i,j,D,E,ap,k,F,G,H,I int32
var l,n,aq,ar,J,K,L,as,o,N,at,O,au,av,aw,ax int32
var ay,az,aA,P,Q,R,aB,S,p,d,q,T,r,aC,U,s int32
var V,W,X,Y,Z,t,u,aD,aE,aa,ab,ac,ad,aF,v,ae int32
var af int32
w= *_i32(a,uint32(l2))
if uint32(l3)<=uint32(w){goto a
}
ag= *_i32(a,uint32(l0)+332)
ah= *_i32(a,uint32(ag)+20)
b= *_i32(a,uint32(l0)+340)
e=b+16
f=w
e:ai= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(ai){goto a
}
x= *_i32(a,uint32(b)+60)
aj= *_i32(a,uint32(l0)+236)
y=aj-x
z=l3-f
if uint32(y)<uint32(z){goto f
}
c=z
g:ak= *_i32(a,uint32(l0)+352)
al= *_i32(a,uint32(ak)+12)
m.T0[al].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,l1+f<<2,e,x,c)
a=m.M
am=m.ExcPending
if am!=0{goto b
}
an= *_i32(a,uint32(l2))
*_i32(a,uint32(l2))=an+c
ao= *_i32(a,uint32(b)+60)
g=ao+c
*_i32(a,uint32(b)+60)=g
A= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+56)=A-c
h= *_i32(a,uint32(l0)+236)
if c!=A{goto c
}
if h<=g{goto c
}
B= *_i32(a,uint32(l0)+60)
if 0<B{goto h
}
O=h
i: *_i32(a,uint32(b)+60)=O
j:au= *_i32(a,uint32(l5))
av= *_i32(a,uint32(l0)+356)
aw= *_i32(a,uint32(av)+12)
m.T0[aw].(func(*base.Module,int32,int32,int32,int32,int32))(m,l0,e,0,l4,au)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
*_i32(a,uint32(b)+60)=0
ay= *_i32(a,uint32(l5))
*_i32(a,uint32(l5))=ay+1
k:az= *_i32(a,uint32(b)+56)
if az!=0{goto d
}
aA= *_i32(a,uint32(l5))
if uint32(l6)<=uint32(aA){goto d
}
P= *_i32(a,uint32(l0)+60)
if 0<P{goto l
}
m: *_i32(a,uint32(l5))=l6
return
a:return
f:c=y
goto g
b:return
c:if g!=h{goto k
}
goto j
h:C=B
i=0
n:j= *_i32(a,uint32(b)+60)
D= *_i32(a,uint32(l0)+236)
if j<D{goto o
}
o=C
p:N=i+1
if N<o{C=o
i=N
goto n
}
at= *_i32(a,uint32(l0)+236)
O=at
goto i
o:E= *_i32(a,uint32(e+i<<2))
ap= *_i32(a,uint32(l0)+28)
k=j
q:F=1
G=ap<<(uint(F)%32)
H=2
I=F
l=E+k<<(uint(H)%32)
n=E+(j-1)<<(uint(H)%32)
r:if G!=0{goto s
}
t:J=4
K=I-1
if K!=0{I=K
l=l+J
n=n+J
goto r
}
L=k+1
if D!=L{k=L
goto q
}
as= *_i32(a,uint32(l0)+60)
o=as
goto p
s:aq= *_i32(a,uint32(l))
ar= *_i32(a,uint32(n))
base.MemoryCopy(m,aq,ar,G)
goto t
d:af= *_i32(a,uint32(l2))
if uint32(af)<uint32(l3){f=af
goto e
}
goto a
l:Q=0
if ah!=0{goto u
}
R=3
v:aB= *_i32(a,uint32(l0)+68)
S=P
p=Q
d=aB
w:q= *_i32(a,uint32(d)+12)
T= *_i32(a,uint32(l5))
r=q*T
if r<l6*q{goto x
}
v=S
y:ae=p+1
if ae<v{S=v
p=ae
d=d+84
goto w
}
goto m
u:R=Q
goto v
x:aC= *_i32(a,uint32(d)+28)
U= *_i32(a,uint32(l4+p<<2))
s=r
V=q*(l6-T)
z:W=1
X=aC<<(uint(R)%32)<<(uint(W)%32)
Y=2
Z=W
t=U+s<<(uint(Y)%32)
u=U+(r-1)<<(uint(Y)%32)
A:if X!=0{goto B
}
C:aa=4
ab=Z-1
if ab!=0{Z=ab
t=t+aa
u=u+aa
goto A
}
ac=1
ad=V-ac
if ad!=0{s=s+ac
V=ad
goto z
}
aF= *_i32(a,uint32(l0)+60)
v=aF
goto y
B:aD= *_i32(a,uint32(t))
aE= *_i32(a,uint32(u))
base.MemoryCopy(m,aD,aE,X)
goto C
}
func Fn30672(m*base.Module,l0 int32){a:=m.M
var z,c,A,j,B,C,ah,ai,aj,ak,al,am,D,E,F,k int32
var G,H,f,I,an,J,ao,ap,K,g,d,l,n,L,N,O int32
var o,P,aq,Q,R,ar,S,p,T,U,as,V,b,W,h,X int32
var at,Y,Z,i,e,q,r,aa,ab,ac,s,ad,au,ae,t,u int32
var v,w,x,av,aw,y,ax,af,ag,ay int32
z=0
c= *_i32(a,uint32(l0)+460)
A= *_i32(a,uint32(l0)+88)
j=1
B=base.B2i32(A==j)
*_i32(a,uint32(c)+32)=B
if A==j{C=766
}else{C=256
}
ah= *_i32(a,uint32(l0)+120)
ai= *_i32(a,uint32(l0)+4)
aj= *_i32(a,uint32(ai)+8)
ak=m.T0[aj].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,j,C,ah)
a=m.M
al=m.ExcPending
if al!=0{return
}
*_i32(a,uint32(c)+28)=ak
am= *_i32(a,uint32(l0)+120)
if am<=0{}else{D=c+36
E= *_i32(a,uint32(c)+24)
if B==0{F=E
k=z
for{G=2
H=k<<(uint(G)%32)
f= *_i32(a,uint32(D+H))
I=f<<1-G
an=base.I32_div_s(f+254,I)
J=base.I32_div_s(F,f)
ao= *_i32(a,uint32(c)+28)
ap= *_i32(a,uint32(ao+H))
K=0
g=K
d=K
l=an
for{if l<d{n=f+764+g*510
L=g
for{N=L+1
O=base.I32_div_s(n,I)
if O<d{n=n+510
L=N
continue
}
break
break
}
o=N
P=O
}else{o=g
P=l
}
aq=o*J
*_u8(a,uint32(d+ap))=uint8(aq)
Q=d+1
if Q!=256{g=o
d=Q
l=P
continue
}
break
break
}
R=k+1
ar= *_i32(a,uint32(l0)+120)
if R<ar{F=J
k=R
continue
}
break
break
}
}else{S=E
p=z
for{T=2
U=p<<(uint(T)%32)
as= *_i32(a,uint32(c)+28)
V=U+as
b= *_i32(a,uint32(V))
W=b+255
*_i32(a,uint32(V))=W
h= *_i32(a,uint32(U+D))
X=h<<1-T
at=base.I32_div_s(h+254,X)
Y=base.I32_div_s(S,h)
Z=0
i=Z
e=Z
q=at
for{if q<e{r=h+764+i*510
aa=i
for{ab=aa+1
ac=base.I32_div_s(r,X)
if ac<e{r=r+510
aa=ab
continue
}
break
break
}
s=ab
ad=ac
}else{s=i
ad=q
}
au=s*Y
*_u8(a,uint32(e+W))=uint8(au)
ae=e+1
if ae!=256{i=s
e=ae
q=ad
continue
}
break
break
}
t=int32(*_u8(a,uint32(b)+255))
u=0
v=255
for{w=v+b
*_u8(a,uint32(w-1))=uint8(t)
x=u+b
av=int32(*_u8(a,uint32(b)+510))
*_u8(a,uint32(x+511))=uint8(av)
*_u8(a,uint32(w-2))=uint8(t)
aw=int32(*_u8(a,uint32(b)+510))
*_u8(a,uint32(x+512))=uint8(aw)
y=3
*_u8(a,uint32(w-y))=uint8(t)
ax=int32(*_u8(a,uint32(b)+510))
*_u8(a,uint32(x+513))=uint8(ax)
af=v-y
if af!=0{u=u+y
v=af
continue
}
break
break
}
ag=p+1
ay= *_i32(a,uint32(l0)+120)
if ag<ay{S=Y
p=ag
continue
}
break
break
}
}
}
return
}
func Fn30679(m*base.Module,l0 int32){a:=m.M
var B,e,C,j,D,E,al,am,an,k,ao,l,F,G,H,n int32
var I,J,f,K,ap,L,aq,N,g,o,c,p,O,P,Q,q int32
var R,S,ar,T,U,V,r,W,X,Y,b,Z,h,aa,as,ab int32
var ac,i,s,d,t,ad,ae,af,u,ag,ah,at,ai,v,w,x int32
var y,z,au,av,A,aw,aj,ak int32
B=0
e= *_i32(a,uint32(l0)+460)
C= *_i32(a,uint32(l0)+88)
j=1
D=base.B2i32(C==j)
*_i32(a,uint32(e)+32)=D
if C==j{E=12286
}else{E=4096
}
al= *_i32(a,uint32(l0)+120)
am= *_i32(a,uint32(l0)+4)
an= *_i32(a,uint32(am)+8)
k=m.T0[an].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,j,E,al)
a=m.M
ao=m.ExcPending
if ao!=0{return
}
*_i32(a,uint32(e)+28)=k
l= *_i32(a,uint32(l0)+120)
if l<=0{}else{F=e+36
G= *_i32(a,uint32(e)+24)
if D==0{H=G
n=B
for{I=2
J=n<<(uint(I)%32)
f= *_i32(a,uint32(F+J))
K=f<<1-I
ap=base.I32_div_s(f+4094,K)
L=base.I32_div_s(H,f)
aq= *_i32(a,uint32(J+k))
N=0
g=N
o=ap
c=N
for{if o<c{p=f+12284+g*8190
O=g
for{P=O+1
Q=base.I32_div_s(p,K)
if Q<c{p=p+8190
O=P
continue
}
break
break
}
q=P
R=Q
}else{q=g
R=o
}
S=1
ar=q*L
*_u16(a,uint32(aq+c<<(uint(S)%32)))=uint16(ar)
T=c+S
if T!=4096{g=q
o=R
c=T
continue
}
break
break
}
U=n+1
if U!=l{H=L
n=U
continue
}
break
break
}
}else{V=G
r=B
for{W=2
X=r<<(uint(W)%32)
Y=k+X
b= *_i32(a,uint32(Y))
Z=b+8190
*_i32(a,uint32(Y))=Z
h= *_i32(a,uint32(X+F))
aa=h<<1-W
as=base.I32_div_s(h+4094,aa)
ab=base.I32_div_s(V,h)
ac=0
i=ac
s=as
d=ac
for{if s<d{t=h+12284+i*8190
ad=i
for{ae=ad+1
af=base.I32_div_s(t,aa)
if af<d{t=t+8190
ad=ae
continue
}
break
break
}
u=ae
ag=af
}else{u=i
ag=s
}
ah=1
at=u*ab
*_u16(a,uint32(Z+d<<(uint(ah)%32)))=uint16(at)
ai=d+ah
if ai!=4096{i=u
s=ag
d=ai
continue
}
break
break
}
v=int32(*_u16(a,uint32(b)+uint32(_consts[136])))
w=0
x=8190
for{y=x+b
*_u16(a,uint32(y-2))=uint16(v)
z=w+b
au=int32(*_u16(a,uint32(b)+uint32(_consts[137])))
*_u16(a,uint32(z)+uint32(_consts[138]))=uint16(au)
*_u16(a,uint32(y-4))=uint16(v)
av=int32(*_u16(a,uint32(b)+uint32(_consts[137])))
*_u16(a,uint32(z)+uint32(_consts[139]))=uint16(av)
A=6
*_u16(a,uint32(y-A))=uint16(v)
aw=int32(*_u16(a,uint32(b)+uint32(_consts[137])))
*_u16(a,uint32(z)+uint32(_consts[140]))=uint16(aw)
aj=x-A
if aj!=0{w=w+A
x=aj
continue
}
break
break
}
ak=r+1
if ak!=l{V=ab
r=ak
continue
}
break
break
}
}
}
return
}
func Fn30849(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,Q,c,p,q,R,r,S,i,s,T,U,t,V,W,u int32
var v,b,w,X,k,Y,Z,d,x,f,y,z,A,l,n,B int32
var C,D,E,F,G,H,I,g,h,J,K,j,L,N,O,aa int32
var P,ab,ac,e int32
var ad,ae,af int64
o=0
Q=m.G0
c=Q-16
m.G0=c
*_i32(a,uint32(c)+12)=o
if l0==o{goto e
}
p=6
if l1==0{e=p
goto a
}
if l2==0{e=p
goto a
}
if l1==l2{goto f
}
q= *_i32(a,uint32(l1)+8)
if q<0{goto g
}
r=0
if q==r{i=r
goto c
}
S= *_i32(a,uint32(l2)+8)
i=int32(uint32(S)>>31)
c:s= *_i32(a,uint32(l0))
T= *_i32(a,uint32(l2)+12)
Fn30730(m,s,T)
a=m.M
U=m.ExcPending
if U!=0{goto d
}
t=0
*_i32(a,uint32(l2)+12)=t
ad= *_i64(a,uint32(l1))
*_i64(a,uint32(l2))=ad
ae= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(l2)+16)=ae
af= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(l2)+8)=af
if i!=0{goto h
}
i:W= *_i32(a,uint32(l1)+12)
if W==0{e=t
goto a
}
u= *_i32(a,uint32(l1)+8)
v=u>>31
b=u^v-v
w=0
X= *_i32(a,uint32(l2))
k=Fn30786(m,s,b,w,X,w,c+12)
a=m.M
Y=m.ExcPending
if Y!=0{goto d
}
*_i32(a,uint32(l2)+12)=k
Z= *_i32(a,uint32(c)+12)
if Z!=0{goto b
}
if i!=0{goto j
}
aa= *_i32(a,uint32(l1))
P=aa*b
if P==0{goto b
}
ab= *_i32(a,uint32(l1)+12)
base.MemoryCopy(m,k,ab,P)
b:ac= *_i32(a,uint32(c)+12)
e=ac
a:m.G0=c+16
return e
e:e=33
goto a
f:e=0
goto a
g:R= *_i32(a,uint32(l2)+8)
i=base.B2i32(0<R)
goto c
d:return 0
h:V= *_i32(a,uint32(l2)+8)
*_i32(a,uint32(l2)+8)=0-V
goto i
j:d= *_i32(a,uint32(l2))
if d==0{goto b
}
x=0
f=x-b
y=k+(d-1)*b
z= *_i32(a,uint32(l1)+12)
A=d&3
if A==x{goto k
}
l=z
n=y
B=A
l:if b!=0{goto m
}
n:C=f+n
D=l+b
E=B-1
if E!=0{l=D
n=C
B=E
goto l
}
F=D
G=C
H=d& -4
o:if uint32(d)<4{goto b
}
I=b<<1
g=F
h=G
J=H
p:K=0
j=base.B2i32(b==K)
if j==K{goto q
}
r:L=g+b
N=f+h
if j==0{goto s
}
t:if j==0{goto u
}
v:if j==0{goto w
}
x:O=J-4
if O!=0{g=b+L+b+b
h=f+N+f+f
J=O
goto p
}
goto b
k:F=z
G=y
H=d
goto o
m:base.MemoryCopy(m,n,l,b)
goto n
q:base.MemoryCopy(m,h,g,b)
goto r
s:base.MemoryCopy(m,N,L,b)
goto t
u:base.MemoryCopy(m,h+(0-I),g+I,b)
goto v
w:base.MemoryCopy(m,h+b*-3,g+b*3,b)
goto x
}
func Fn31248(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var C,Z,D,c,f,h,E,F,G,i,j,k,e,aa,ab,ac int32
var H,l,n,o,p,I,J,K,q,L,N,r,s,t,g,ad int32
var ae,af,O,ag,u,v,P,Q,R,w,S,T,U,x,y,z int32
var d,ah,ai,aj,V,A,B,W,X,ak,Y,b int32
C= *_i32(a,uint32(l0)+24)
if C==0{goto c
}
D=C
d:c= -1
f= *_i32(a,uint32(l0)+16)
h= *_i32(a,uint32(f)+6)
E=8
F=int32(uint32((h^base.I32_rotr(h,int32(16)))&-16711936)>>(uint(E)%32))^base.I32_rotr(h,E)
if F==0{b=c
goto a
}
G= *_i32(a,uint32(D)+40)
i=0
j=F
e:k=int32(uint32(i+j)>>1)
e=f+6+k*11
aa=int32(*_u8(a,uint32(e)+5))
ab=int32(*_u8(a,uint32(e)+4))
ac=int32(*_u8(a,uint32(e)+6))
H=aa<<8|ab<<16|ac
if uint32(l2)<uint32(H){goto f
}
if uint32(l2)<=uint32(H){goto g
}
l=k+1
n=j
h:if uint32(l)<uint32(n){i=l
j=n
goto e
}
b=c
a:return b
c:Z= *_i32(a,uint32(l0)+12)
D=Z
goto d
g:o= *_i32(a,uint32(e)+11)
p= *_i32(a,uint32(e)+7)
I=8
J=int32(uint32((p^base.I32_rotr(p,int32(16)))&-16711936)>>(uint(I)%32))^base.I32_rotr(p,I)
if J==0{goto b
}
K=J+f
q= *_i32(a,uint32(K))
L=8
N=int32(uint32((q^base.I32_rotr(q,int32(16)))&-16711936)>>(uint(L)%32))^base.I32_rotr(q,L)
if N==0{goto b
}
r=0
s=N
i:t=int32(uint32(r+s)>>1)
g=K+t<<2
ad=int32(*_u8(a,uint32(g)+5))
ae=int32(*_u8(a,uint32(g)+4))
af=int32(*_u8(a,uint32(g)+6))
O=ad<<8|ae<<16|af
if uint32(l1)<uint32(O){goto j
}
ag=int32(*_u8(a,uint32(g)+7))
if uint32(l1)<=uint32(O+ag){goto k
}
u=t+1
v=s
l:if uint32(u)<uint32(v){r=u
s=v
goto i
}
b:P=8
Q=int32(uint32((o^base.I32_rotr(o,int32(16)))&-16711936)>>(uint(P)%32))^base.I32_rotr(o,P)
if Q==0{b=c
goto a
}
R=Q+f
w= *_i32(a,uint32(R))
S=8
T=int32(uint32((w^base.I32_rotr(w,int32(16)))&-16711936)>>(uint(S)%32))^base.I32_rotr(w,S)
if T==0{b=c
goto a
}
if G==15{goto m
}
U=5
n:x=0
y=T
o:z=int32(uint32(x+y)>>1)
d=R+z*U
ah=int32(*_u8(a,uint32(d)+5))
ai=int32(*_u8(a,uint32(d)+4))
aj=int32(*_u8(a,uint32(d)+6))
V=ah<<8|ai<<16|aj
if uint32(l1)<uint32(V){goto p
}
if uint32(l1)<=uint32(V){goto q
}
A=z+1
B=y
r:if uint32(A)<uint32(B){x=A
y=B
goto o
}
b=c
goto a
f:l=i
n=k
goto h
j:u=r
v=t
goto l
k:return 1
m:U=6
goto n
q:W=int32(*_u8(a,uint32(d)+8))
X=int32(*_u8(a,uint32(d)+7))
if G==15{goto s
}
Y=X<<8|W
t:if Y==0{b=c
goto a
}
b=0
goto a
p:A=x
B=z
goto r
s:ak=int32(*_u8(a,uint32(d)+9))
Y=ak|(W<<8|X<<16)
goto t
}
func Fn31401(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var c,f,S,p,q,b,r,d,e,T,U,s,g,t,u,V int32
var v,w,x,h,y,i,W,X,z,A,B,j,C,D,Y,E int32
var F,G,k,H,l,Z,aa,I,J,K,L,N,ab,n,O,o int32
var P,ac,Q,R int32
_=S
if l2!=0{goto d
}
e:return
d:c= *_i32(a,uint32(l0)+4)
f= *_i32(a,uint32(l0)+12)
S=base.B2i32(l4==12)
if l4==12{goto f
}
p=128
g:if l4==12{goto h
}
q=256
i:b=l1
r=l2
j:d= *_i32(a,uint32(b)+16)
if d&16!=0{goto a
}
e= *_i32(a,uint32(b)+32)
T= *_i32(a,uint32(b)+24)
U= *_i32(a,uint32(b)+20)
s=(T|U)&l4
if s&10!=0{goto k
}
if s!=0{goto l
}
if d&64==0{goto a
}
if d&q!=0{goto m
}
if d&p==0{goto b
}
if c==0{goto b
}
k=f
H=c
n:l= *_i32(a,uint32(k))
Z= *_i32(a,uint32(l))
aa= *_i32(a,uint32(l)+4)
I=e-(Z+aa)
J=0
if base.B2i32(I<l3)&base.B2i32(J-I<l3)==J{goto o
}
L=l
N=1040
p: *_i32(a,uint32(b)+28)=L
*_i32(a,uint32(b)+16)=N|d
b:ab= *_i32(a,uint32(b)+28)
if ab!=0{goto a
}
if c==0{goto a
}
n=f
O=c
q:o= *_i32(a,uint32(n))
P= *_i32(a,uint32(o))
if e<P{goto c
}
ac= *_i32(a,uint32(o)+4)
if ac+P<e{goto c
}
*_i32(a,uint32(b)+28)=o
a:R=r-1
if R!=0{b=b+44
r=R
goto j
}
goto e
f:p=256
goto g
h:q=128
goto i
k:if c==0{goto a
}
g=f
t=c
r:u= *_i32(a,uint32(g))
V= *_i32(a,uint32(u))
v=e-V
w=0
if base.B2i32(v<l3)&base.B2i32(w-v<l3)!=w{*_i32(a,uint32(b)+28)=u
*_i32(a,uint32(b)+16)=d|528
goto a
}
x=t-1
if x!=0{g=g+4
t=x
goto r
}
goto a
l:if c==0{goto a
}
h=f
y=c
s:i= *_i32(a,uint32(h))
W= *_i32(a,uint32(i))
X= *_i32(a,uint32(i)+4)
z=e-(W+X)
A=0
if base.B2i32(z<l3)&base.B2i32(A-z<l3)!=A{*_i32(a,uint32(b)+28)=i
*_i32(a,uint32(b)+16)=d|1040
goto a
}
B=y-1
if B!=0{h=h+4
y=B
goto s
}
goto a
m:if c==0{goto a
}
j=f
C=c
t:D= *_i32(a,uint32(j))
Y= *_i32(a,uint32(D))
E=e-Y
F=0
if base.B2i32(E<l3)&base.B2i32(F-E<l3)!=F{L=D
N=528
goto p
}
G=C-1
if G!=0{j=j+4
C=G
goto t
}
goto b
o:K=H-1
if K!=0{k=k+4
H=K
goto n
}
goto b
c:Q=O-1
if Q!=0{n=n+4
O=Q
goto q
}
goto a
goto a
}
func Fn31422(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var N,b,O,i,r,j,k,f,h,l,P,Q,s,n,t,u int32
var v,R,w,x,o,y,d,z,S,T,A,B,U,C,V,D int32
var e,p,E,F,W,X,c,Y,Z,G,H,I,J,aa,ab,ac int32
var K,ad,L,ae,af,q,g int32
_=O
N=m.G0
b=N-16
m.G0=b
O=base.B2i32(l2== -21)
if l2== -21{goto d
}
i=l1
e:r=0
if r<l2{goto f
}
j=r
g:k= *_i32(a,uint32(l0)+8)
f= *_i32(a,uint32(l0))
if f!=0{goto h
}
i:n=f+1
t= *_i32(a,uint32(l0)+4)
if uint32(t)<uint32(n){goto j
}
x=k
k: *_i32(a,uint32(l0))=n
o=x+n*12
if l2== -21{goto l
}
y=1
m: *_i32(a,uint32(o-4))=l2>>31&y
*_i32(a,uint32(o-8))=j
*_i32(a,uint32(o-12))=i
d=f
n:z= *_i32(a,uint32(l0)+12)
if z==0{goto o
}
X= *_i32(a,uint32(l0)+20)
c=X+z<<4-16
p:Y= *_i32(a,uint32(c))
if uint32(Y)<=uint32(d){goto q
}
r:ad= *_i32(a,uint32(c)+8)
L=ad+int32(uint32(d)>>3)
ae=int32(*_u8(a,uint32(L)))
af=ae|int32(base.Ui32(int32(128))>>(uint(d&7)%32))
*_u8(a,uint32(L))=uint8(af)
q=0
if l4==q{g=q
goto a
}
*_i32(a,uint32(l4))=d
g=q
a:m.G0=b+16
return g
d:i=l1-21
goto e
f:j=l2
goto g
h:h=k
l=0
s:P= *_i32(a,uint32(h))
if P!=i{goto t
}
Q= *_i32(a,uint32(h+4))
if Q==j{d=l
goto n
}
t:s=l+1
if f!=s{h=h+12
l=s
goto s
}
goto i
j:u=f&-8+8
v=Fn30786(m,l3,12,t,u,k,b+4)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l0)+8)=v
w= *_i32(a,uint32(b)+4)
if w!=0{g=w
goto a
}
*_i32(a,uint32(l0)+4)=u
x=v
goto k
b:return 0
l:y=3
goto m
o:S= *_i32(a,uint32(l0)+16)
if S!=0{goto u
}
A=0
*_i32(a,uint32(b)+8)=A
B=8
U= *_i32(a,uint32(l0)+20)
C=Fn30732(m,l3,16,A,B,U,b+B)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(l0)+20)=C
D= *_i32(a,uint32(b)+8)
if D!=0{g=D
goto a
}
*_i32(a,uint32(l0)+16)=8
e=C
v:p=0
*_i32(a,uint32(e)+12)=p
*_i32(a,uint32(e))=p
E= *_i32(a,uint32(e)+4)
if E==p{goto c
}
F=int32(uint32(E)>>3)
if F==0{goto c
}
W= *_i32(a,uint32(e)+8)
base.MemoryFill(m,W,int32(0),F)
c: *_i32(a,uint32(l0)+12)=1
c=e
goto p
u:T= *_i32(a,uint32(l0)+20)
e=T
goto v
q:Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(b)+12)=0
G=3
H=int32(uint32(d+8)>>(uint(G)%32))
I=int32(uint32(Z)>>(uint(G)%32))
if uint32(I)<uint32(H){goto w
}
x: *_i32(a,uint32(c))=d+1
goto r
w:J=(H+7)&1073741816
aa= *_i32(a,uint32(c)+8)
ab=Fn30732(m,l3,1,I,J,aa,b+12)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
*_i32(a,uint32(c)+8)=ab
K= *_i32(a,uint32(b)+12)
if K!=0{g=K
goto a
}
*_i32(a,uint32(c)+4)=J<<3
goto x
}
func Fn32679(m*base.Module,l0 int32,l1 int32){a:=m.M
var F,A,bv,al,am,bw,K,L,bx,N,an,b,ao,ap,aq,n int32
var ar,B,o,as,O,at,au,by,P,Q,bz,R,av,c,aw,ax int32
var ay,p,az,q,j,I,bA,r,G,aA,aB,aC,aD,bB,S,T int32
var bC,U,aE,d,aF,aG,aH,s,aI,aJ,bD,aK,aL,bE,aM,bF int32
var V,W,bG,X,aN,e,aO,aP,aQ,t,aR,aS,bH,aT,aU,k int32
var u,aV,Y,aW,aX,bI,Z,aa,bJ,ab,aY,f,aZ,a0,a1,v int32
var a2,w,l,J,bK,C,H,a3,a4,a5,a6,bL,ac,ad,bM,ae int32
var a7,g,a8,a9,ba,x,bb,D,E,bN,bc,bd,bO,af,ag,bP int32
var ah,be,h,bf,bg,bh,y,bi,bj,bQ,bk,bl,bR,bm,bS,ai int32
var aj,bT,ak,bn,i,bo,bp,bq,z,br,bs,bU,bt,bu int32
F= *_i32(a,uint32(l0)+396)
A= *_i32(a,uint32(l0)+392)
bv= *_i32(a,uint32(A)+8)
al=int32(*_i16(a,uint32(A)+4))
if al<0{goto i
}
am=al>>5
j:if F!=am{goto k
}
l: *_i32(a,uint32(l1))=65799
return
m:B= *_i32(a,uint32(l0)+396)
o= *_i32(a,uint32(l0)+392)
as= *_i32(a,uint32(o)+8)
O=int32(*_i16(a,uint32(o)+4))
at=O>>5
if O<0{goto n
}
au=at
o:if B!=au{goto p
}
r=B
G=o
aA=O
aB=as
aC=at
q:if aA<0{goto r
}
aD=aC
s:if aD!=r{goto t
}
aK=2
aL=r
u: *_i32(a,uint32(l0)+396)=aK+aL
return
i:am=bv
goto j
k:bw= *_i32(a,uint32(A)+8)
K=int32(*_i16(a,uint32(A)+4))
if K<0{goto v
}
L=K>>5
w:if uint32(L)<=uint32(F){n=65535
goto a
}
bx= *_i32(a,uint32(A)+16)
if K&2!=0{goto x
}
N=bx
y:an=N+F<<1
b=int32(*_u16(a,uint32(an)))
if b&63488!=55296{n=b
goto a
}
if b&1024==0{goto z
}
if F<=0{n=b
goto a
}
aq=int32(*_u16(a,uint32(an-2)))
if aq&64512!=55296{n=b
goto a
}
n=b+aq<<10-56613888
a:ar=n
A:if ar!= -1{goto m
}
goto l
v:L=bw
goto w
x:N=A+6
goto y
z:ao=F+1
if ao==L{n=b
goto a
}
ap=int32(*_u16(a,uint32(N+ao<<1)))
if ap&64512!=56320{n=b
goto a
}
ar=b<<10+ap-56613888
goto A
B:bE= *_i32(a,uint32(j)+8)
if I<0{goto C
}
aM=I>>5
D:if aM==q{goto E
}
bF= *_i32(a,uint32(j)+8)
V=int32(*_i16(a,uint32(j)+4))
if V<0{goto F
}
W=V>>5
G:if uint32(W)<=uint32(q){t=65535
goto b
}
bG= *_i32(a,uint32(j)+16)
if V&2!=0{goto H
}
X=bG
I:aN=X+q<<1
e=int32(*_u16(a,uint32(aN)))
if e&63488!=55296{t=e
goto b
}
if e&1024==0{goto J
}
if q<=0{t=e
goto b
}
aQ=int32(*_u16(a,uint32(aN-2)))
if aQ&64512!=55296{t=e
goto b
}
t=e+aQ<<10-56613888
b:aR=t
K:if uint32(aR)<65536{goto L
}
aS=2
M:bH= *_i32(a,uint32(l0)+396)
aT=bH
aU=aS
N:k=aT+aU
O: *_i32(a,uint32(l0)+396)=k
u= *_i32(a,uint32(l0)+392)
aV= *_i32(a,uint32(u)+8)
Y=int32(*_i16(a,uint32(u)+4))
aW=Y>>5
if Y<0{goto P
}
aX=aW
Q:if aX!=k{goto R
}
C=k
H=u
a3=Y
a4=aV
a5=aW
S:if a3<0{goto T
}
a6=a5
U:if a6!=C{goto V
}
W: *_i32(a,uint32(l1))=65799
return
n:au=as
goto o
p:by= *_i32(a,uint32(o)+8)
P=int32(*_i16(a,uint32(o)+4))
if P<0{goto X
}
Q=P>>5
Y:if uint32(Q)<=uint32(B){p=65535
goto c
}
bz= *_i32(a,uint32(o)+16)
if P&2!=0{goto Z
}
R=bz
aa:av=R+B<<1
c=int32(*_u16(a,uint32(av)))
if c&63488!=55296{p=c
goto c
}
if c&1024==0{goto ab
}
if B<=0{p=c
goto c
}
ay=int32(*_u16(a,uint32(av-2)))
if ay&64512!=55296{p=c
goto c
}
p=c+ay<<10-56613888
c:az=p
ac:q= *_i32(a,uint32(l0)+396)
j= *_i32(a,uint32(l0)+392)
I=int32(*_i16(a,uint32(j)+4))
if az==39{goto B
}
bA= *_i32(a,uint32(j)+8)
r=q
G=j
aA=I
aB=bA
aC=I>>5
goto q
X:Q=by
goto Y
Z:R=o+6
goto aa
ab:aw=B+1
if aw==Q{p=c
goto c
}
ax=int32(*_u16(a,uint32(R+aw<<1)))
if ax&64512!=56320{p=c
goto c
}
az=c<<10+ax-56613888
goto ac
r:aD=aB
goto s
t:bB= *_i32(a,uint32(G)+8)
S=int32(*_i16(a,uint32(G)+4))
if S<0{goto ad
}
T=S>>5
ae:if uint32(T)<=uint32(r){s=65535
goto d
}
bC= *_i32(a,uint32(G)+16)
if S&2!=0{goto af
}
U=bC
ag:aE=U+r<<1
d=int32(*_u16(a,uint32(aE)))
if d&63488!=55296{s=d
goto d
}
if d&1024==0{goto ah
}
if r<=0{s=d
goto d
}
aH=int32(*_u16(a,uint32(aE-2)))
if aH&64512!=55296{s=d
goto d
}
s=d+aH<<10-56613888
d:aI=s
ai:if uint32(aI)<65536{goto aj
}
aJ=2
ak:bD= *_i32(a,uint32(l0)+396)
aK=aJ
aL=bD
goto u
ad:T=bB
goto ae
af:U=G+6
goto ag
ah:aF=r+1
if aF==T{s=d
goto d
}
aG=int32(*_u16(a,uint32(U+aF<<1)))
if aG&64512!=56320{s=d
goto d
}
aI=d<<10+aG-56613888
goto ai
aj:aJ=1
goto ak
C:aM=bE
goto D
E:aT=q
aU=2
goto N
F:W=bF
goto G
H:X=j+6
goto I
J:aO=q+1
if aO==W{t=e
goto b
}
aP=int32(*_u16(a,uint32(X+aO<<1)))
if aP&64512!=56320{t=e
goto b
}
aR=e<<10+aP-56613888
goto K
L:aS=1
goto M
al:bR= *_i32(a,uint32(l)+8)
if J<0{goto am
}
bm=J>>5
an:if bm!=w{goto ao
}
bt=2
bu=w
ap: *_i32(a,uint32(l0)+396)=bu+bt
return
P:aX=aV
goto Q
R:bI= *_i32(a,uint32(u)+8)
Z=int32(*_i16(a,uint32(u)+4))
if Z<0{goto aq
}
aa=Z>>5
ar:if uint32(aa)<=uint32(k){v=65535
goto e
}
bJ= *_i32(a,uint32(u)+16)
if Z&2!=0{goto as
}
ab=bJ
at:aY=ab+k<<1
f=int32(*_u16(a,uint32(aY)))
if f&63488!=55296{v=f
goto e
}
if f&1024==0{goto au
}
if k<=0{v=f
goto e
}
a1=int32(*_u16(a,uint32(aY-2)))
if a1&64512!=55296{v=f
goto e
}
v=f+a1<<10-56613888
e:a2=v
av:w= *_i32(a,uint32(l0)+396)
l= *_i32(a,uint32(l0)+392)
J=int32(*_i16(a,uint32(l)+4))
if a2==39{goto al
}
bK= *_i32(a,uint32(l)+8)
C=w
H=l
a3=J
a4=bK
a5=J>>5
goto S
aq:aa=bI
goto ar
as:ab=u+6
goto at
au:aZ=k+1
if aZ==aa{v=f
goto e
}
a0=int32(*_u16(a,uint32(ab+aZ<<1)))
if a0&64512!=56320{v=f
goto e
}
a2=f<<10+a0-56613888
goto av
aw:D= *_i32(a,uint32(l0)+396)
E= *_i32(a,uint32(l0)+392)
bN= *_i32(a,uint32(E)+8)
bc=int32(*_i16(a,uint32(E)+4))
if bc<0{goto ax
}
bd=bc>>5
ay:if D!=bd{goto az
}
bk=2
bl=D
aA:k=bl+bk
goto O
T:a6=a4
goto U
V:bL= *_i32(a,uint32(H)+8)
ac=int32(*_i16(a,uint32(H)+4))
if ac<0{goto aB
}
ad=ac>>5
aC:if uint32(ad)<=uint32(C){x=65535
goto f
}
bM= *_i32(a,uint32(H)+16)
if ac&2!=0{goto aD
}
ae=bM
aE:a7=ae+C<<1
g=int32(*_u16(a,uint32(a7)))
if g&63488!=55296{x=g
goto f
}
if g&1024==0{goto aF
}
if C<=0{x=g
goto f
}
ba=int32(*_u16(a,uint32(a7-2)))
if ba&64512!=55296{x=g
goto f
}
x=g+ba<<10-56613888
f:bb=x
aG:if bb!= -1{goto aw
}
goto W
aB:ad=bL
goto aC
aD:ae=H+6
goto aE
aF:a8=C+1
if a8==ad{x=g
goto f
}
a9=int32(*_u16(a,uint32(ae+a8<<1)))
if a9&64512!=56320{x=g
goto f
}
bb=g<<10+a9-56613888
goto aG
ax:bd=bN
goto ay
az:bO= *_i32(a,uint32(E)+8)
af=int32(*_i16(a,uint32(E)+4))
if af<0{goto aH
}
ag=af>>5
aI:if uint32(ag)<=uint32(D){y=65535
goto g
}
bP= *_i32(a,uint32(E)+16)
if af&2!=0{goto aJ
}
ah=bP
aK:be=ah+D<<1
h=int32(*_u16(a,uint32(be)))
if h&63488!=55296{y=h
goto g
}
if h&1024==0{goto aL
}
if D<=0{y=h
goto g
}
bh=int32(*_u16(a,uint32(be-2)))
if bh&64512!=55296{y=h
goto g
}
y=h+bh<<10-56613888
g:bi=y
aM:if uint32(bi)<65536{goto aN
}
bj=2
aO:bQ= *_i32(a,uint32(l0)+396)
bk=bj
bl=bQ
goto aA
aH:ag=bO
goto aI
aJ:ah=E+6
goto aK
aL:bf=D+1
if bf==ag{y=h
goto g
}
bg=int32(*_u16(a,uint32(ah+bf<<1)))
if bg&64512!=56320{y=h
goto g
}
bi=h<<10+bg-56613888
goto aM
aN:bj=1
goto aO
am:bm=bR
goto an
ao:bS= *_i32(a,uint32(l)+8)
ai=int32(*_i16(a,uint32(l)+4))
if ai<0{goto aP
}
aj=ai>>5
aQ:if uint32(aj)<=uint32(w){z=65535
goto h
}
bT= *_i32(a,uint32(l)+16)
if ai&2!=0{goto aR
}
ak=bT
aS:bn=ak+w<<1
i=int32(*_u16(a,uint32(bn)))
if i&63488!=55296{z=i
goto h
}
if i&1024==0{goto aT
}
if w<=0{z=i
goto h
}
bq=int32(*_u16(a,uint32(bn-2)))
if bq&64512!=55296{z=i
goto h
}
z=i+bq<<10-56613888
h:br=z
aU:if uint32(br)<65536{goto aV
}
bs=2
aW:bU= *_i32(a,uint32(l0)+396)
bt=bs
bu=bU
goto ap
aP:aj=bS
goto aQ
aR:ak=l+6
goto aS
aT:bo=w+1
if bo==aj{z=i
goto h
}
bp=int32(*_u16(a,uint32(ak+bo<<1)))
if bp&64512!=56320{z=i
goto h
}
br=i<<10+bp-56613888
goto aU
aV:bs=1
goto aW
}
func Fn32907(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var p,aD,b,x,aE,e,aF,l,aG,aH,V,aI,aJ,aK,aL,aM int32
var aN,aO,aP,W,aQ,X,Y,y,n,aR,aS,Z,aT,aa,ab,z int32
var q,ac,A,ad,ae,aU,af,ag,aV,ah,r,B,ai,aj,aW,c int32
var aX,C,aY,aZ,a0,a1,a2,a3,D,a4,a5,a6,ak,a7,k,a8 int32
var E,al,F,am,G,an,H,ao,I,ap,aq,J,ar,K,as,at int32
var f,g,i,o,a9,L,s,t,N,au,O,av,aw,P,u,v int32
var Q,ax,ay,az,R,w,S,aA,T,aB,aC,U,h,j,ba,bb int32
var bc,bd,d,be,bf,bg,bh,bi int32
_,_,_,_=aO,aR,a5,be
p=0
aD=m.G0
b=aD-80
m.G0=b
x=Fn35679(m,p,25866192,l1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
e=Fn35666(m,x,25866192,0,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
l=Fn35666(m,e,l0,0,l1)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
aH=2
*_u16(a,uint32(b)+12)=uint16(aH)
*_i32(a,uint32(b)+8)=26254004
*_i32(a,uint32(b)+76)=0
V=Fn35668(m,l,25866164,b+76,l1)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
*_i32(a,uint32(b)+4)=V
aJ= *_i32(a,uint32(l1))
if aJ<=0{goto n
}
Fn35503(m,b+8)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
o:aO=Fn35666(m,l,25866169,e,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
W= -1
if l1==0{y=W
goto e
}
aQ= *_i32(a,uint32(l1))
if 0<aQ{y=W
goto e
}
if e==0{goto p
}
X= *_i32(a,uint32(e)+88)
if X&-268435456!=1879048192{goto q
}
Y=4
y=X<<(uint(Y)%32)>>(uint(Y)%32)
e:n=y
f:aR=Fn35666(m,l,25866175,e,l1)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
Z= -1
if l1==0{z=Z
goto g
}
aT= *_i32(a,uint32(l1))
if 0<aT{z=Z
goto g
}
if e==0{goto r
}
aa= *_i32(a,uint32(e)+88)
if aa&-268435456!=1879048192{goto s
}
ab=4
z=aa<<(uint(ab)%32)>>(uint(ab)%32)
g:q=z
h:ac= *_i32(a,uint32(l1))
if 0<ac{goto t
}
if n<=1{goto u
}
if q==1{goto i
}
A=b+8
ad=0
ae=2147483647
aU= *_i32(a,uint32(A)+16)
af=int32(*_u16(a,uint32(A)+4))
if af&2!=0{goto v
}
ag=aU
w:aV= *_i32(a,uint32(A)+8)
ah=base.I32_extend16_s(af)
if ah<0{goto x
}
r=ah>>5
y:if ad<r{goto z
}
B=r
A:ai=r-B
if ae<ai{goto B
}
aj=ai
C:aW=Fn35775(m,ag+B<<1,aj)
a=m.M
if aW==n{goto i
}
*_i32(a,uint32(l1))=1
d=p
b:be=Fn35521(m,b+8)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
if l!=0{goto D
}
E:if e!=0{goto F
}
G:if x!=0{goto H
}
j:m.G0=b+80
return d
a:return 0
n: *_i32(a,uint32(b)+72)=V
aK= *_i32(a,uint32(b)+76)
Fn35513(m,b+8,1,b+72,aK)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b))=aM
goto o
p: *_i32(a,uint32(l1))=1
n= -1
goto f
q: *_i32(a,uint32(l1))=17
n= -1
goto f
r: *_i32(a,uint32(l1))=1
q= -1
goto h
s: *_i32(a,uint32(l1))=17
q= -1
goto h
t:if ac==7{d=p
goto b
}
*_i32(a,uint32(l1))=16
d=p
goto b
k:d=0
goto b
u: *_i32(a,uint32(l1))=1
goto k
i:c=Fn34278(m,84)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
if c==0{goto I
}
Fn32904(m,c)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0= *_i32(a,uint32(l1))
if 0<a0{goto J
}
*_i32(a,uint32(c)+68)=n
a5=Fn35515(m,c+4,b+8,0)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ak=0
*_u8(a,uint32(c)+73)=uint8(ak)
*_u8(a,uint32(c)+72)=uint8(base.B2i32(q==1))
a7= *_i32(a,uint32(l1))
if a7<=ak{goto K
}
bb= *_i32(a,uint32(c))
bc= *_i32(a,uint32(bb)+4)
m.T0[bc].(func(*base.Module,int32))(m,c)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
goto k
v:ag=b+14
goto w
x:r=aV
goto y
z:B=ad
goto A
B:aj=ae
goto C
I:C=0
aY= *_i32(a,uint32(l1))
if C<aY{d=C
goto b
}
*_i32(a,uint32(l1))=7
d=C
goto b
J:a1= *_i32(a,uint32(c))
a2= *_i32(a,uint32(a1)+4)
m.T0[a2].(func(*base.Module,int32))(m,c)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
D=0
a4= *_i32(a,uint32(l1))
if D<a4{d=D
goto b
}
*_i32(a,uint32(l1))=7
d=D
goto b
K:k=c+73
if l0==0{goto L
}
E=8
if(k^l0)&3!=0{goto M
}
if l0&3==0{goto N
}
al=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(k))=uint8(al)
if al==0{goto O
}
F=c+74
am=7
G=l0+1
if G&3==0{goto P
}
an=int32(*_u8(a,uint32(G)))
*_u8(a,uint32(F))=uint8(an)
if an==0{h=am
j=F
goto c
}
H=c+75
ao=6
I=l0+2
if I&3==0{goto Q
}
ap=int32(*_u8(a,uint32(I)))
*_u8(a,uint32(H))=uint8(ap)
if ap==0{h=ao
j=H
goto c
}
aq=3
J=c+76
ar=5
K=l0+aq
if K&aq==0{goto R
}
as=int32(*_u8(a,uint32(K)))
*_u8(a,uint32(J))=uint8(as)
if as==0{h=ar
j=J
goto c
}
at=4
f=at
g=c+77
i=l0+at
o=1
d:if o==0{U=g
goto l
}
a9=int32(*_u8(a,uint32(i)))
if a9==0{goto S
}
if uint32(f)<4{u=f
v=g
Q=i
goto m
}
L=f
s=g
t=i
T:N= *_i32(a,uint32(t))
au= -2139062144
if(16843008-N|N)&au!=au{ax=L
ay=s
az=t
goto U
}
*_i32(a,uint32(s))=N
O=4
av=s+O
aw=t+O
P=L-O
if 3<uint32(P){L=P
s=av
t=aw
goto T
}
u=P
v=av
Q=aw
m:if u==0{U=v
goto l
}
ax=u
ay=v
az=Q
U:R=ax
w=ay
S=az
V:aA=int32(*_u8(a,uint32(S)))
*_u8(a,uint32(w))=uint8(aA)
if aA==0{goto W
}
T=1
aB=w+T
aC=R-T
if aC!=0{R=aC
w=aB
S=S+T
goto V
}
U=aB
l:h=0
j=U
c:if h!=0{goto X
}
Y:ba=0
*_u8(a,uint32(c)+81)=uint8(ba)
d=c
goto b
L:a8=0
*_u8(a,uint32(k))=uint8(a8)
d=c
goto b
M:u=E
v=k
Q=l0
goto m
N:f=E
g=k
i=l0
o=1
goto d
O:h=E
j=k
goto c
P:f=am
g=F
i=G
o=1
goto d
Q:f=ao
g=H
i=I
o=1
goto d
R:f=ar
g=J
i=K
o=1
goto d
S:h=f
j=g
goto c
W:h=R
j=w
goto c
X:base.MemoryFill(m,j,int32(0),h)
goto Y
D:Fn35641(m,l)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
goto E
F:Fn35641(m,e)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto G
H:Fn35641(m,x)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
goto j
goto j
}
func Fn33700(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var B,C,D,g,E,n,F,o,p,e,j,G,k,H,I,J int32
var l,c,K,L,q,f,N,d,O,r,s,t,P,Q,b,R int32
var S,u,T,U,V,W,v,X,w,Y,h,Z,aa,ab,ac,ad int32
var ae,af,ag,x,ah,ai,aj,ak,y,al,am,an,ao,ap,aq,z int32
var A,i int32
_,_,_,_=T,ae,ai,an
B=m.G0
C=m.G4
if B-C<65536{goto h
}
D=m.G0
g=D+ -64
m.G0=g
E= *_i32(a,uint32(l3))
if 0<E{i=0
goto d
}
n= *_i32(a,uint32(l2))
if n==0{goto i
}
F=int32(*_u8(a,uint32(l2)+10))
if F==0{goto j
}
o= *_i32(a,uint32(n)+4)
if o<=0{i=1
goto d
}
p=o
k:e=0
l:j= *_i32(a,uint32(l2))
G=int32(*_u8(a,uint32(l2)+10))
if G!=0{goto m
}
c=j
n:if c==0{goto b
}
K= *_i32(a,uint32(l0)+4)
L= *_i32(a,uint32(c))
if K&L==0{goto b
}
q= *_i32(a,uint32(l0)+12)
if q==0{goto o
}
d=q
p:O= *_i32(a,uint32(l3))
if 0<O{goto b
}
r= *_i32(a,uint32(c))
s= *_i32(a,uint32(c)+4)
if s!=0{goto q
}
ak= *_i32(a,uint32(c)+8)
y=Fn35508(m,g,ak,-1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn33678(m,d,r,l1,y,l3)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
an=Fn35521(m,y)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
r:ap= *_i32(a,uint32(l3))
if 0<ap{goto b
}
aq= *_i32(a,uint32(l0)+8)
if l1<=aq{goto b
}
*_i32(a,uint32(l0)+8)=l1
b:z=1
A=e+z
if p!=A{e=A
goto l
}
i=z
d:m.G0=g- -64
return i
h:base.Wasm_trap_unreachable()
for{}
i:i=1
goto d
j:p=1
goto k
m:k=0
if e<k{l=k
goto f
}
H= *_i32(a,uint32(j)+4)
if H<=e{l=k
goto f
}
I= *_i32(a,uint32(j)+12)
J= *_i32(a,uint32(I+e<<2))
l=J
f:c=l
goto n
s: *_i32(a,uint32(l3))=7
*_i32(a,uint32(l0)+12)=0
goto b
o:f=Fn34278(m,8)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if f==0{goto s
}
*_i32(a,uint32(f)+4)=0
*_i32(a,uint32(f))=25886480
*_i32(a,uint32(l0)+12)=f
d=f
goto p
a:return 0
q:t=Fn35508(m,g,s,-1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(l3))
if 0<Q{goto c
}
b=Fn34278(m,76)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if b!=0{goto t
}
X= *_i32(a,uint32(l3))
if 0<X{goto c
}
*_i32(a,uint32(l3))=7
c:ai=Fn35521(m,t)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto r
g:Fn35879(m,x,b,l3)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto c
e:ae=Fn35521(m,u)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn33742(m,b)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto c
u:w=Fn34278(m,24)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if w==0{goto v
}
h=Fn35873(m,w,21795,0,l3)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(d)+4)=h
aa= *_i32(a,uint32(l3))
if aa<=0{x=h
goto g
}
ab= *_i32(a,uint32(h))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
*_i32(a,uint32(d)+4)=0
goto e
t:S=2
*_u16(a,uint32(b)+8)=uint16(S)
*_i32(a,uint32(b)+68)=l1
*_i32(a,uint32(b))=r
*_i32(a,uint32(b)+4)=26254004
u=b+4
T=Fn35515(m,u,t,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=1
*_u8(a,uint32(b)+72)=uint8(V)
W= *_i32(a,uint32(l3))
if 0<W{goto e
}
v= *_i32(a,uint32(d)+4)
if v==0{goto u
}
x=v
goto g
v: *_i32(a,uint32(l3))=7
*_i32(a,uint32(d)+4)=0
goto e
}
func Fn33887(m*base.Module,l0 int32,l1 int32){a:=m.M
var I,o,i,p,J,K,w,L,N,O,q,P,r,d,Q,s int32
var R,x,S,y,e,c,j,f,T,z,U,V,t,W,X,u int32
var A,b,k,l,v,B,Y,Z,n,aa,ab,g,ac,h,ad,C int32
var ae,D,E,af,ag int32
var F,G,H int64
_=af
I=m.G0
o=I-288
m.G0=o
i= *_i32(a,uint32(l0)+12)
p= *_i32(a,uint32(l0)+3128)
if p==0{goto g
}
N= *_i32(a,uint32(l0)+8)
Fn33878(m,p,N,i,l1)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
q=p
h:P= *_i32(a,uint32(l1))
if P<=0{goto i
}
j:m.G0=o+288
return
g:J= *_i32(a,uint32(l0)+3112)
K= *_i32(a,uint32(l0)+8)
w=Fn33873(m,J,K,i,l1)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l0)+3128)=w
q=w
goto h
}
a:return
i:r= *_i32(a,uint32(l0)+1052)
d=l0+1056
if r==d{goto d
}
if r==0{goto d
}
Fn34280(m,r)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
d:s=Fn33870(m,o,q)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
x=0
F=Fn33876(m,s,x,x,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
if F!=9223372036854775807{goto k
}
C=0
ae= *_i32(a,uint32(l1))
if C<ae{goto b
}
*_i64(a,uint32(d))=0
D=d
E=C
l: *_i32(a,uint32(l0)+1048)=E
*_i32(a,uint32(l0)+1052)=D
b:af=Fn33872(m,s)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto j
k:y=0
e=y
c=d
j=y
f=256
G=F
m:T= *_i32(a,uint32(l1))
if 0<T{goto n
}
z=Fn33060(m,q)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l1))
if 0<V{b=c
k=f
goto e
}
if uint32(f)<=uint32(j){goto o
}
u=c
A=f
p: *_i64(a,uint32(e+u))=G
b=u
k=A
e:l=e+8
v=j+1
B=0
H=Fn33876(m,s,B,B,l1)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if H!=9223372036854775807{e=l
c=b
j=v
f=k
G=H
goto m
}
Z= *_i32(a,uint32(l1))
if 0<Z{goto q
}
if uint32(v)<uint32(k){goto r
}
n=Fn34278(m,e+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if n==0{goto s
}
if l!=0{goto t
}
u:if b==d{g=n
goto f
}
Fn34280(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g=n
f: *_i64(a,uint32(l+g))=0
ac= *_i32(a,uint32(l1))
if ac<=0{D=g
E=v
goto l
}
h=g
c:if h==d{goto b
}
Fn34280(m,h)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
goto b
n:h=c
goto c
v: *_i32(a,uint32(l1))=7
b=c
k=f
goto e
o:t=Fn34278(m,e+(i<<3+8)-z<<3)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if t==0{goto v
}
if e!=0{goto w
}
x:if c!=d{goto y
}
z:u=t
A=j+(i+1)-z
goto p
w:base.MemoryCopy(m,t,c,e)
goto x
y:Fn34280(m,c)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto z
q:h=b
goto c
s: *_i32(a,uint32(l1))=7
h=b
goto c
r:g=b
goto f
t:base.MemoryCopy(m,n,b,l)
goto u
}
func Fn34160(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var K,L,N,b,j,r,s,t,O,P,Q,R,e,d,u,v int32
var w,x,h,S,T,y,c,z,U,V,k,W,X,Y,Z,aa int32
var l,A,ab,ac,ad,ae,B,af,ag,ah,ai,aj,C,ak,D,al int32
var E,n,am,o,F,G,an,H,ao,ap,I,aq,ar,as,at,au int32
var J,p,f,g,q,i,av,aw,ax,ay,az,aA int32
_,_,_,_=S,ah,ax,az
K=m.G0
L=m.G4
if K-L<65536{goto f
}
N=m.G0
b=N-144
m.G0=b
j= *_i32(a,uint32(l2)+8)
r= *_i32(a,uint32(l2)+12)
if j<r{goto g
}
h:m.G0=b+144
return
f:base.Wasm_trap_unreachable()
for{}
g: *_i32(a,uint32(b)+140)=0
s=2
*_u16(a,uint32(b)+80)=uint16(s)
t=26254004
*_i32(a,uint32(b)+76)=t
*_u16(a,uint32(b)+16)=uint16(s)
*_i32(a,uint32(b)+12)=t
O= *_i32(a,uint32(l1))
P= *_i32(a,uint32(O)+40)
Q=m.T0[P].(func(*base.Module,int32,int32)int32)(m,l1,j)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
e=j
d=r
u=Q
i:v=int32(*_u16(a,uint32(b)+80))
if v&1!=0{goto j
}
w=v&30
k: *_u16(a,uint32(b)+80)=uint16(w)
x=e
h=u
l:S=Fn35532(m,b+76,h)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if uint32(h)<65536{goto m
}
y=2
n:c=y+x
if d<=c{l=h
goto o
}
z= *_i32(a,uint32(l0)+76)
U= *_i32(a,uint32(l1))
V= *_i32(a,uint32(U)+40)
k=m.T0[V].(func(*base.Module,int32,int32)int32)(m,l1,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(z))
Y= *_i32(a,uint32(X)+60)
Z=m.T0[Y].(func(*base.Module,int32,int32)int32)(m,z,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{x=c
h=k
goto l
}
l=k
o:if l3==0{goto c
}
if c!=d{goto c
}
A= *_i32(a,uint32(l0)+76)
ab= *_i32(a,uint32(A))
ac= *_i32(a,uint32(ab)+64)
ad=m.T0[ac].(func(*base.Module,int32,int32)int32)(m,A,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad==0{q=e
i=d
goto d
}
c:B= *_i32(a,uint32(l0)+76)
af= *_i32(a,uint32(B))
ag= *_i32(a,uint32(af)+12)
ah=m.T0[ag].(func(*base.Module,int32,int32,int32,int32)int32)(m,B,b+76,b+12,b+140)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(b)+140)
if 0<aj{goto p
}
C=int32(*_u16(a,uint32(b)+80))
if C&1!=0{goto q
}
D=int32(*_u16(a,uint32(b)+16))
if D&1!=0{goto b
}
al= *_i32(a,uint32(b)+84)
E=base.I32_extend16_s(C)
if E<0{goto r
}
n=E>>5
s:am= *_i32(a,uint32(b)+20)
o=base.I32_extend16_s(D)
if o<0{goto t
}
F=o>>5
u:if n!=F{goto b
}
G=b+76
an= *_i32(a,uint32(b)+28)
if o&2!=0{goto v
}
H=an
w:ao= *_i32(a,uint32(G)+16)
ap=int32(*_u16(a,uint32(G)+4))
if ap&2!=0{goto x
}
I=ao
y:aq=Fn37983(m,I,H,n<<1)
a=m.M
if base.B2i32(aq==0)==0{goto b
}
f=d
g=c
e:if g<f{e=g
d=f
u=l
goto i
}
q=g
i=f
d: *_i32(a,uint32(l2)+8)=q
av= *_i32(a,uint32(l2)+12)
*_i32(a,uint32(l2)+12)=i
aw= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=aw+(i-av)
ax=Fn35521(m,b+12)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
az=Fn35521(m,b+76)
a=m.M
aA=m.ExcPending
if aA==0{goto h
}
a:return
j:w=2
goto k
m:y=1
goto n
p:q=c
i=d
goto d
b:ar= *_i32(a,uint32(l1))
as= *_i32(a,uint32(ar)+16)
m.T0[as].(func(*base.Module,int32,int32,int32,int32))(m,l1,e,c,b+12)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(b)+20)
J=int32(*_i16(a,uint32(b)+16))
if J<0{goto z
}
p=J>>5
A:f=e+d-c+p
g=p+e
goto e
q:ak=int32(*_u16(a,uint32(b)+16))
if ak&1==0{goto b
}
f=d
g=c
goto e
r:n=al
goto s
t:F=am
goto u
v:H=b+18
goto w
x:I=b+82
goto y
z:p=au
goto A
}
func Fn35010(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var e,E,F,G,b,H,n,o,i,I,J,K,d,p,L,N int32
var q,O,P,j,r,s,t,u,f,Q,R,v,w,x,S,T int32
var y,z,k,l,c,g,A,B,C,D,h int32
var U,V,W int64
e=0
E=m.G0
F=m.G4
if E-F<65536{goto g
}
G=m.G0
b=G-2064
m.G0=b
*_i32(a,uint32(b)+2052)=l3
*_i32(a,uint32(b)+2056)=l1
if l5==0{goto h
}
H= *_i32(a,uint32(l5))
if 0<H{h=e
goto c
}
if l0==0{goto a
}
if l2<0{goto a
}
n=0
if base.B2i32(l1==n)&base.B2i32(l2!=n)!=0{goto a
}
if l4< -1{goto a
}
if l3!=0{goto e
}
if l4==0{goto e
}
a: *_i32(a,uint32(l5))=1
h=e
c:m.G0=b+2064
return h
g:base.Wasm_trap_unreachable()
for{}
h:h=e
goto c
e:o= *_i32(a,uint32(l0)+4)
if o!=22692{goto i
}
j:d=0
*_i32(a,uint32(l0)+48)=d
*_u8(a,uint32(l0)+65)=uint8(d)
*_u8(a,uint32(l0)+36)=uint8(d)
*_u8(a,uint32(l0)+254)=uint8(d)
*_u8(a,uint32(l0)+62)=uint8(d)
p= *_i32(a,uint32(l0)+24)
L= *_i32(a,uint32(p)+24)
*_i32(a,uint32(l0)+44)=L
N= *_i32(a,uint32(p)+20)
q= *_i32(a,uint32(N)+20)
if q!=0{goto k
}
l:if l4== -1{goto m
}
j=l4
n:if j<=0{goto o
}
r=l3+j
*_i32(a,uint32(b)+2060)=0
if l2!=0{goto p
}
f=e
q:Fn35009(m,l0,b+2056,l1+f<<1,b+2052,r,b+2060)
a=m.M
Q=m.ExcPending
if Q!=0{goto d
}
R= *_i32(a,uint32(b)+2056)
v=(R-l1)>>1
w= *_i32(a,uint32(b)+2060)
if w==15{goto r
}
k=v
l=w
s:if l<=0{c=k
g=f
goto f
}
*_i32(a,uint32(l5))=l
c=k
g=f
f:if l5==0{goto b
}
if c<0{goto b
}
A= *_i32(a,uint32(l5))
if 0<A{goto b
}
if c<g{goto t
}
if g==c{goto u
}
C=15
v:D=C
w: *_i32(a,uint32(l5))=D
b:h=c
goto c
i:U= *(*int64)(unsafe.Add(a,_consts[141]))
*_i64(a,uint32(b))=U
i=0
*_i32(a,uint32(b)+2060)=i
I= *(*int32)(unsafe.Add(a,_consts[142]))
*_i32(a,uint32(b)+24)=I
V= *(*int64)(unsafe.Add(a,_consts[143]))
*_i64(a,uint32(b)+16)=V
W= *(*int64)(unsafe.Add(a,_consts[144]))
*_i64(a,uint32(b)+8)=W
*_i32(a,uint32(b)+4)=l0
J= *_i32(a,uint32(l0)+16)
m.T0[o].(func(*base.Module,int32,int32,int32,int32,int32,int32))(m,J,b,i,i,3,b+2060)
a=m.M
K=m.ExcPending
if K==0{goto j
}
d:return 0
k:m.T0[q].(func(*base.Module,int32,int32))(m,l0,1)
a=m.M
O=m.ExcPending
if O!=0{goto d
}
goto l
m:P=Fn37997(m,l3)
a=m.M
j=P
goto n
o:c=0
g=l2
goto f
p:if 2147483648<uint32(l1){goto x
}
s=l1+2147483647
y:t=int32(uint32(s-l1)>>1)
if uint32(l2)<uint32(t){goto z
}
u=t
A:f=u
goto q
x:s= -1
goto y
z:u=l2
goto A
r:x=v
B: *_i32(a,uint32(b)+2060)=0
*_i32(a,uint32(b)+2056)=b
Fn35009(m,l0,b+2056,b+2048,b+2052,r,b+2060)
a=m.M
S=m.ExcPending
if S!=0{goto d
}
T= *_i32(a,uint32(b)+2056)
y=(T-b)>>1+x
z= *_i32(a,uint32(b)+2060)
if z==15{x=y
goto B
}
k=y
l=z
goto s
t:B=0
*_u16(a,uint32(l1+c<<1))=uint16(B)
if A== -124{D=B
goto w
}
goto b
u:C= -124
goto v
}
func Fn35016(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var w,b,c,e,d,x,y,z,A,h,B,C,D,E,l,F int32
var G,H,I,n,J,p,K,q,L,o,N,O,j,P,Q,i int32
var r,R,S,T,f,U,V,W,X,g,Y,Z,k,s,t,aa int32
var u,v,ab int32
w=m.G0
b=w-16
m.G0=b
c= *_i32(a,uint32(l0)+4)
e= *_i32(a,uint32(c)+20)
d= *_i32(a,uint32(c)+8)
x=int32(*_u8(a,uint32(d)+99))
switch x-99{case 0:goto c
default:i=b+8
case 7:goto d
case 8:goto e
}
a:r=b+8
R= *_i32(a,uint32(l2))
if R<=0{goto f
}
b:m.G0=b+16
return
g:f= *_i32(a,uint32(d)+40)
*_i32(a,uint32(l0)+4)=f
U= *_i32(a,uint32(c)+56)
*_i32(a,uint32(f)+56)=U
V=int32(*_u8(a,uint32(f)+61))
*_u8(a,uint32(f)+61)=uint8(p)
W= *_i32(a,uint32(f)+20)
*_i32(a,uint32(f)+20)=e
Fn35039(m,l0,l2)
a=m.M
X=m.ExcPending
if X!=0{goto h
}
*_i32(a,uint32(l0)+4)=c
g= *_i32(a,uint32(d)+40)
*_u8(a,uint32(g)+61)=uint8(V)
*_i32(a,uint32(g)+20)=W
Y= *_i32(a,uint32(g)+56)
*_i32(a,uint32(c)+56)=Y
Z= *_i32(a,uint32(l2))
if Z!=15{goto b
}
k=int32(*_i8(a,uint32(g)+63))
if 0<k{goto i
}
u=g
v=k
j: *_u8(a,uint32(c)+63)=uint8(v)
ab=0
*_u8(a,uint32(u)+63)=uint8(ab)
goto b
e:p=int32(*_u8(a,uint32(c)+61))
K= *_i32(a,uint32(d)+64)
if K!=0{goto g
}
q= *_i32(a,uint32(c)+52)
if p&255==1{goto k
}
if q==0{goto l
}
j=b+8
m:P=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(j))=uint8(P)
Q=int32(*_u8(a,uint32(e)+1))
*_u8(a,uint32(j)+1)=uint8(Q)
i=j+2
goto a
c:G=int32(*_u8(a,uint32(d)+58))
if G!=0{goto n
}
n=b+8
o:J=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(n))=uint8(J)
i=n+1
goto a
d:y=int32(*_u8(a,uint32(d)+58))
if y==1{goto p
}
h=b+8
q:B=int32(*_u8(a,uint32(d)+54))
switch B{case 0,3:l=h
goto r
default:}
C=0
*_u8(a,uint32(d)+54)=uint8(C)
D=27
*_u8(a,uint32(h))=uint8(D)
E=16936
*_u16(a,uint32(h)+1)=uint16(E)
l=h+3
r:F=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(l))=uint8(F)
i=l+1
goto a
p:z=0
*_u8(a,uint32(d)+58)=uint8(z)
A=15
*_u8(a,uint32(b)+8)=uint8(A)
h=b+9
goto q
n:H=0
*_u8(a,uint32(d)+58)=uint8(H)
I=15
*_u8(a,uint32(b)+8)=uint8(I)
n=b+9
goto o
k:if q!=0{goto s
}
o=b+8
t:N=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(o))=uint8(N)
i=o+1
goto a
s: *_i32(a,uint32(c)+52)=0
L=15
*_u8(a,uint32(b)+8)=uint8(L)
o=b+9
goto t
l: *_i32(a,uint32(c)+52)=1
O=14
*_u8(a,uint32(b)+8)=uint8(O)
j=b+9
goto m
f:S= *_i32(a,uint32(l0)+4)
T= *_i32(a,uint32(l0)+20)
Fn35042(m,S,r,i-r,l0+16,T,l0+24,l1,l2)
a=m.M
goto b
h:return
i:if k!=0{goto u
}
v:t= *_i32(a,uint32(d)+40)
aa=int32(*_u8(a,uint32(t)+63))
u=t
v=aa
goto j
u:s=76
base.MemoryCopy(m,c+s,g+s,k)
goto v
}
func Fn35515(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var B,g,C,D,h,i,j,E,F,G,H,k,l,n,I,J int32
var c,K,o,p,q,L,r,N,O,P,Q,R,S,T,U,V int32
var s,b,W,t,d,X,u,e,v,w,f,x,Y,Z,y,z int32
var A,aa,ab,ac int32
if l0==l1{goto a
}
B=int32(*_u16(a,uint32(l0)+4))
g=B&4
C=int32(*_u8(a,uint32(l1)+4))
if C&1!=0{goto h
}
if g==0{goto c
}
H= *_i32(a,uint32(l0)+16)
k=H-4
l= *_i32(a,uint32(k))
n=1
*_i32(a,uint32(k))=l-n
if l!=n{goto c
}
I= *_i32(a,uint32(l0)+16)
Fn34280(m,I-4)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
c:c=int32(*_u16(a,uint32(l1)+4))
if uint32(c)<=31{goto i
}
*_u16(a,uint32(l0)+4)=uint16(c)
o=int32(*_u16(a,uint32(l1)+4))
switch o&31{case 0:goto d
default:case 2:goto j
case 4:goto k
case 8:goto l
}
e:ac=1
*_u16(a,uint32(l0)+4)=uint16(ac)
*_i64(a,uint32(l0)+12)=0
a:return l0
h:if g==0{goto f
}
D= *_i32(a,uint32(l0)+16)
h=D-4
i= *_i32(a,uint32(h))
j=1
*_i32(a,uint32(h))=i-j
if i!=j{goto f
}
E= *_i32(a,uint32(l0)+16)
Fn34280(m,E-4)
a=m.M
F=m.ExcPending
if F!=0{goto b
}
f:G=1
*_u16(a,uint32(l0)+4)=uint16(G)
*_i64(a,uint32(l0)+12)=0
return l0
b:return 0
i:K=2
*_u16(a,uint32(l0)+4)=uint16(K)
return l0
d:V= *_i32(a,uint32(l1)+8)
s=base.I32_extend16_s(o)
if s<0{goto m
}
b=s>>5
n:if b<=29{goto o
}
if 2147483637<uint32(b){goto e
}
t=(b<<1+20)& -16
d=Fn34278(m,t)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
if d==0{goto e
}
u=1
*_i32(a,uint32(d))=u
e=4
v=d+e
*_i32(a,uint32(l0)+16)=v
*_i32(a,uint32(l0)+12)=int32(uint32(t-e)>>(uint(u)%32))
w=v
f=e
p: *_u16(a,uint32(l0)+4)=uint16(f)
if f&2!=0{goto q
}
x=w
r:Y= *_i32(a,uint32(l1)+16)
Z=int32(*_u16(a,uint32(l1)+4))
if Z&2!=0{goto s
}
y=Y
t:if b<=0{goto g
}
z=b<<1
if z==0{goto g
}
base.MemoryCopy(m,x,y,z)
g:A=int32(*_u16(a,uint32(l0)+4))
if b<=1023{goto u
}
*_i32(a,uint32(l0)+8)=b
ab=A|65504
*_u16(a,uint32(l0)+4)=uint16(ab)
return l0
l:if l2==0{goto d
}
S= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=S
T= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=T
if 0<=base.I32_extend16_s(c){goto a
}
U= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=U
return l0
k:L= *_i32(a,uint32(l1)+16)
r=L-4
N= *_i32(a,uint32(r))
*_i32(a,uint32(r))=N+1
O= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=O
P= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0)+12)=P
Q=int32(*_i16(a,uint32(l0)+4))
if 0<=Q{goto a
}
R= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l0)+8)=R
return l0
j:p=base.I32_extend16_s(c)>>5<<1
if p==0{goto a
}
q=6
base.MemoryCopy(m,l0+q,l1+q,p)
return l0
m:b=V
goto n
o:W= *_i32(a,uint32(l0)+16)
w=W
f=2
goto p
q:x=l0+6
goto r
s:y=l1+6
goto t
u:aa=A&31|b<<5
*_u16(a,uint32(l0)+4)=uint16(aa)
return l0
}
func Fn35741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32)int32{a:=m.M
var c,O,k,s,t,u,P,v,l,g,Q,b,d,w,x,y int32
var R,S,n,o,z,p,q,A,T,B,C,D,r,E,F,G int32
var H,h,I,i,j,U,J,V,f,W,K,X,L,N,e int32
c=l3
if c<0{goto f
}
if uint32(c)<32{goto g
}
if l2<=l1{goto d
}
if 65535<uint32(c){goto d
}
t=1
*_u16(a,uint32(l0+l1<<(uint(t)%32)))=uint16(c)
u=l1+t
if l7==0{e=u
goto a
}
Fn34293(m,l7,l5,1)
a=m.M
P=m.ExcPending
if P!=0{goto e
}
return u
a:return e
b:if l1^2147483647<b{e= -1
goto a
}
if l2<=l1{goto c
}
if 0<=d{goto h
}
n=l1+b
if l2<n{e=n
goto a
}
if b<=0{goto i
}
o=b&3
if o==0{goto j
}
z=l1+o
p=l0+l1<<1
q=l4
A=o
k:T=int32(*_u16(a,uint32(q)))
*_u16(a,uint32(p))=uint16(T)
B=2
C=q+B
D=A-1
if D!=0{p=p+B
q=C
A=D
goto k
}
r=z
E=b& -4
F=z
G=C
l:if uint32(b)<4{e=F
goto a
}
H=r
h=0
I=E+4
m:i=l0+r<<1+h
j=G+h
U=int32(*_u16(a,uint32(j)))
*_u16(a,uint32(i))=uint16(U)
J=2
V=int32(*_u16(a,uint32(j+J)))
*_u16(a,uint32(i+J))=uint16(V)
f=4
W=int32(*_u16(a,uint32(j+f)))
*_u16(a,uint32(i+f))=uint16(W)
K=6
X=int32(*_u16(a,uint32(j+K)))
*_u16(a,uint32(i+K))=uint16(X)
L=H+f
N=I-f
if f<N{H=L
h=h+8
I=N
goto m
}
e=L
goto a
f:if l7!=0{goto n
}
o:if l6&16384!=0{goto p
}
k=c^ -1
if l2<=l1{goto q
}
if uint32(c)<4294901760{goto r
}
s=1
*_u16(a,uint32(l0+l1<<(uint(s)%32)))=uint16(k)
return l1+s
n:Fn34292(m,l7,l5)
a=m.M
O=m.ExcPending
if O==0{goto o
}
e:return 0
p:return l1
q:b=l5
d=k
goto b
r:b=l5
d=k
goto b
g:l= -1
g=c
s:if l7==0{b=g
d=l
goto b
}
Fn34293(m,l7,l5,g)
a=m.M
Q=m.ExcPending
if Q!=0{goto e
}
b=g
d=l
goto b
d:if uint32(c)<65536{goto t
}
v=2
u:l=c
g=v
goto s
t:v=1
goto u
c:e=l1+b
goto a
h:if uint32(d)<=65535{goto v
}
if 1114111<uint32(d){goto c
}
x=l1+1
if l2<=x{goto c
}
y=1
R=d&1023|56320
*_u16(a,uint32(l0+x<<(uint(y)%32)))=uint16(R)
S=int32(uint32(d)>>10)-10304
*_u16(a,uint32(l0+l1<<(uint(y)%32)))=uint16(S)
return l1+2
v:w=1
*_u16(a,uint32(l0+l1<<(uint(w)%32)))=uint16(d)
return l1+w
i:return l1
j:r=l1
E=b
F=n
G=l4
goto l
}
func Fn35788(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var l,n,I,J,K,L,N,O,b,o,p,P,Q,R,S,T int32
var q,r,U,s,t,u,e,V,W,X,Y,Z,aa,ab,f,v int32
var ac,w,g,x,y,z,A,ad,ae,af,ag,ah,c,B,ai,C int32
var aj,ak,al,am,an,ao,h,i,D,j,ap,aq,ar,as,at,au int32
var av,k,E,aw,F,G,H,d int32
var ax,ay,az,aA,aB,aC int64
if 0<l1{goto e
}
if 0<=l1{d=1
goto b
}
y=l1
f:z= *_i32(a,uint32(l0)+40)
if z<=0{goto g
}
c=z
h:B= *_i32(a,uint32(l0)+48)
ai=int32(*_u16(a,uint32(B+c<<1-2)))
if ai&63488!=55296{goto i
}
if c<=0{goto j
}
h=c
i=B
k:D=1
j=h-D
*_i32(a,uint32(l0)+40)=j
ap=int32(*_u16(a,uint32(i+j<<(uint(D)%32))))
if ap&64512!=56320{goto c
}
if h<=1{goto l
}
k=j
E=i
m:aw=int32(*_u16(a,uint32(E+k<<1-2)))
if aw&64512!=55296{goto c
}
F=k
n: *_i32(a,uint32(l0)+40)=F-1
c:G=1
H=y+G
if H!=0{y=H
goto f
}
d=G
b:return d
e:l=l1+1
o:n= *_i32(a,uint32(l0)+40)
I= *_i32(a,uint32(l0)+44)
if I<=n{goto p
}
b=n
q:o= *_i32(a,uint32(l0)+48)
p=int32(*_u16(a,uint32(o+b<<1)))
if p&63488==55296{goto r
}
w=b
s: *_i32(a,uint32(l0)+40)=w+1
d:g=1
x=l-g
if g<x{l=x
goto o
}
d=g
goto b
p:ax= *_i64(a,uint32(l0)+16)
J= *_i32(a,uint32(l0)+52)
K= *_i32(a,uint32(J)+24)
L=m.T0[K].(func(*base.Module,int32,int64,int32)int32)(m,l0,ax,1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto t
}
O= *_i32(a,uint32(l0)+40)
b=O
goto q
a:return 0
t:return 0
r:P= *_i32(a,uint32(l0)+44)
if P<=b{goto u
}
s=b
t=p
u=o
v:e=s+1
*_i32(a,uint32(l0)+40)=e
if t&64512!=55296{goto d
}
V= *_i32(a,uint32(l0)+44)
if V<=e{goto w
}
f=e
v=u
x:ac=int32(*_u16(a,uint32(v+f<<1)))
if ac&64512!=56320{goto d
}
w=f
goto s
u:ay= *_i64(a,uint32(l0)+16)
Q= *_i32(a,uint32(l0)+52)
R= *_i32(a,uint32(Q)+24)
S=m.T0[R].(func(*base.Module,int32,int64,int32)int32)(m,l0,ay,1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S!=0{q= *_i32(a,uint32(l0)+48)
r= *_i32(a,uint32(l0)+40)
U=int32(*_u16(a,uint32(q+r<<1)))
s=r
t=U
u=q
goto v
}
return 0
w:az= *_i64(a,uint32(l0)+16)
W= *_i32(a,uint32(l0)+52)
X= *_i32(a,uint32(W)+24)
Y=m.T0[X].(func(*base.Module,int32,int64,int32)int32)(m,l0,az,1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y==0{goto d
}
aa= *_i32(a,uint32(l0)+48)
ab= *_i32(a,uint32(l0)+40)
f=ab
v=aa
goto x
g:A=0
aA= *_i64(a,uint32(l0)+32)
ad= *_i32(a,uint32(l0)+52)
ae= *_i32(a,uint32(ad)+24)
af=m.T0[ae].(func(*base.Module,int32,int64,int32)int32)(m,l0,aA,A)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{d=A
goto b
}
ah= *_i32(a,uint32(l0)+40)
c=ah
goto h
i:F=c
goto n
j:C=0
aB= *_i64(a,uint32(l0)+32)
aj= *_i32(a,uint32(l0)+52)
ak= *_i32(a,uint32(aj)+24)
al=m.T0[ak].(func(*base.Module,int32,int64,int32)int32)(m,l0,aB,C)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{d=C
goto b
}
an= *_i32(a,uint32(l0)+48)
ao= *_i32(a,uint32(l0)+40)
h=ao
i=an
goto k
l:aC= *_i64(a,uint32(l0)+32)
aq= *_i32(a,uint32(l0)+52)
ar= *_i32(a,uint32(aq)+24)
as=m.T0[ar].(func(*base.Module,int32,int64,int32)int32)(m,l0,aC,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto c
}
au= *_i32(a,uint32(l0)+48)
av= *_i32(a,uint32(l0)+40)
k=av
E=au
goto m
}
func Fn36575(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var h8,b,j,ev,ew,ex,ey,ez,eA,eB,eC,hB,l,bP,eD,eE int32
var r,eF,eG,s,eH,t,eI,eJ,u,v,eK,w,x,eL,y,z int32
var eM,A,B,eN,bQ,bR,eO,eP,C,e,hC,D,hD,bS,eQ,E int32
var eR,F,eS,G,eT,H,I,J,K,L,N,O,P,Q,R,S int32
var eU,eV,hE,eW,bT,eX,bU,eY,bV,eZ,bW,bX,bY,bZ,b0,b1 int32
var b2,b3,b4,b5,b6,b7,b8,e0,b9,e1,ca,e2,cb,e3,cc,cd int32
var ce,cf,cg,ch,ci,cj,ck,cl,e4,hs,hF,e5,k,e6,e7,e8 int32
var e9,fa,fb,fc,fd,hG,n,cm,fe,ff,T,fg,fh,U,fi,V int32
var fj,fk,W,X,fl,Y,Z,fm,aa,ab,fn,ac,ad,fo,cn,co int32
var fp,fq,ae,f,hH,af,hI,cp,fr,ag,fs,ah,ft,ai,fu,aj int32
var ak,al,am,an,ao,ap,aq,ar,as,at,fv,fw,hJ,fx,cq,fy int32
var cr,fz,cs,fA,ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE int32
var cF,fB,cG,fC,cH,fD,cI,fE,cJ,cK,cL,cM,cN,cO,cP,cQ int32
var cR,cS,fF,ht,hK,fG,c,hL,hM,hN,au,hO,av,hP,hQ,cT int32
var fH,fI,fJ,fK,fL,fM,fN,fO,hR,o,cU,fP,fQ,aw,fR,fS int32
var ax,fT,ay,fU,fV,az,aA,fW,aB,aC,fX,aD,aE,fY,aF,aG int32
var fZ,cV,cW,f0,f1,aH,g,hS,aI,hT,cX,f2,aJ,f3,aK,f4 int32
var aL,f5,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,f6,f7,hU int32
var f8,cY,f9,cZ,ga,c0,gb,c1,c2,c3,c4,c5,c6,c7,c8,c9 int32
var da,db,dc,dd,gc,de,gd,df,ge,dg,gf,dh,di,dj,dk,dl int32
var dm,dn,do,dp,dq,gg,hu,d,gh,gi,gj,gk,gl,gm,gn,gp int32
var hV,p,dr,gq,gr,aX,gs,gt,aY,gu,aZ,gv,gw,a0,a1,gx int32
var a2,a3,gy,a4,a5,gz,a6,a7,gA,ds,dt,gB,gC,a8,h,hW int32
var a9,hX,du,gD,ba,gE,bb,gF,bc,gG,bd,be,bf,bg,bh,bi int32
var bj,bk,bl,bm,bn,gH,gI,hY,gJ,dv,gK,dw,gL,dx,gM,dy int32
var dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK,gN,dL,gO,dM int32
var gP,dN,gQ,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,gR,hv,hZ int32
var h0,h1,hw,h2,hx,h9,hy,h3,gS,gT,gU,gV,gW,gX,gY,gZ int32
var h4,q,dY,g0,g1,bo,g2,g3,bp,g4,bq,g5,g6,br,bs,g7 int32
var bt,bu,g8,bv,bw,g9,bx,by,ha,dZ,d0,hb,hc,bz,i,h5 int32
var bA,h6,d1,hd,bB,he,bC,hf,bD,hg,bE,bF,bG,bH,bI,bJ int32
var bK,bL,bM,bN,bO,hh,hi,h7,hj,d2,hk,d3,hl,d4,hm,d5 int32
var d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,hn,ei,ho,ej int32
var hp,ek,hq,el,em,en,eo,ep,eq,er,es,et,eu,hr,hz int32
var ia,ib,ic,id,ie,ig,ih,ii,hA,ij,ik int64
h8=m.G0
b=h8-96
m.G0=b
*_i64(a,uint32(b)+8)=1167088121787636990
*_i64(a,uint32(b))= -1167088121787636991
*_i32(a,uint32(b)+20)=int32(uint32(l1)>>29)
*_i32(a,uint32(b)+16)=l1<<3
if uint32(l1)<64{fG=0
}else{ia= *_i64(a,uint32(l0)+56)
*_i64(a,uint32(b)+80)=ia
ib= *_i64(a,uint32(l0)+48)
*_i64(a,uint32(b)+72)=ib
ic= *_i64(a,uint32(l0)+40)
*_i64(a,uint32(b)+64)=ic
id= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(b)+56)=id
ie= *_i64(a,uint32(l0)+24)
*_i64(a,uint32(b)+48)=ie
ig= *_i64(a,uint32(l0)+16)
*_i64(a,uint32(b)+40)=ig
ih= *_i64(a,uint32(l0)+8)
*_i64(a,uint32(b)+32)=ih
ii= *_i64(a,uint32(l0))
*_i64(a,uint32(b)+24)=ii
j=b+24
ev= *_i32(a,uint32(j)+16)
ew= *_i32(a,uint32(j)+32)
ex= *_i32(a,uint32(j)+48)
ey= *_i32(a,uint32(j))
ez= *_i32(a,uint32(j)+36)
eA= *_i32(a,uint32(j)+52)
eB= *_i32(a,uint32(j)+4)
eC= *_i32(a,uint32(j)+20)
hB= *_i32(a,uint32(b))
l= *_i32(a,uint32(b)+4)
bP= *_i32(a,uint32(b)+8)
eD= *_i32(a,uint32(b)+12)
eE=7
r=base.I32_rotl(ey+hB+(l&(bP^eD)^eD)-680876936,eE)+l
eF= *_i32(a,uint32(j)+8)
eG=12
s=base.I32_rotl(eB+eD+((l^bP)&r^bP)-389564586,eG)+r
eH=17
t=base.I32_rotl(bP+eF+(s&(r^l)^l)+606105819,eH)+s
eI= *_i32(a,uint32(j)+12)
eJ=22
u=base.I32_rotl(l+eI+((r^s)&t^r)-1044525330,eJ)+t
v=base.I32_rotl(ev+r+((t^s)&u^s)-176418897,eE)+u
eK= *_i32(a,uint32(j)+24)
w=base.I32_rotl(s+eC+((u^t)&v^t)+1200080426,eG)+v
x=base.I32_rotl(eK+t+(w&(u^v)^u)-1473231341,eH)+w
eL= *_i32(a,uint32(j)+28)
y=base.I32_rotl(eL+u+((w^v)&x^v)-45705983,eJ)+x
z=base.I32_rotl(ew+v+((x^w)&y^w)+1770035416,eE)+y
eM= *_i32(a,uint32(j)+40)
A=base.I32_rotl(w+ez+((y^x)&z^x)-1958414417,eG)+z
B=base.I32_rotl(eM+x+(A&(y^z)^y)-42063,eH)+A
eN= *_i32(a,uint32(j)+44)
bQ=base.I32_rotl(eN+y+((A^z)&B^z)-1990404162,eJ)+B
bR=base.I32_rotl(ex+z+((B^A)&bQ^A)+1804603682,eE)+bQ
eO= *_i32(a,uint32(j)+60)
eP= *_i32(a,uint32(j)+56)
C=base.I32_rotl(A+eA+((bQ^B)&bR^B)-40341101,eG)+bR
e= -1
hC=C^e
D=base.I32_rotl(eP+B+(C&bR|bQ&hC)-1502002290,eH)+C
hD=D^e
bS=base.I32_rotl(eO+bQ+(D&C|bR&hD)+1236535329,eJ)+D
eQ=5
E=base.I32_rotl(eB+bR+(bS&C|D&hC)-165796510,eQ)+bS
eR=9
F=base.I32_rotl(C+eK+(D&E|bS&hD)-1069501632,eR)+E
eS=14
G=base.I32_rotl(D+eN+((F^E)&bS^E)+643717713,eS)+F
eT=20
H=base.I32_rotl(bS+ey+((G^F)&E^F)-373897302,eT)+G
I=base.I32_rotl(eC+E+((H^G)&F^G)-701558691,eQ)+H
J=base.I32_rotl(F+eM+((H^I)&G^H)+38016083,eR)+I
K=base.I32_rotl(G+eO+((J^I)&H^I)-660478335,eS)+J
L=base.I32_rotl(H+ev+((K^J)&I^J)-405537848,eT)+K
N=base.I32_rotl(ez+I+((L^K)&J^K)+568446438,eQ)+L
O=base.I32_rotl(J+eP+((L^N)&K^L)-1019803690,eR)+N
P=base.I32_rotl(K+eI+((O^N)&L^N)-187363961,eS)+O
Q=base.I32_rotl(L+ew+((P^O)&N^O)+1163531501,eT)+P
R=base.I32_rotl(eA+N+((Q^P)&O^P)-1444681467,eQ)+Q
S=base.I32_rotl(O+eF+((Q^R)&P^Q)-51403784,eR)+R
eU=base.I32_rotl(P+eL+((S^R)&Q^R)+1735328473,eS)+S
eV=base.I32_rotl(Q+ex+((eU^S)&R^S)-1926607734,eT)+eU
hE=eV^eU
eW=4
bT=base.I32_rotl(eC+R+(hE^S)-378558,eW)+eV
eX=11
bU=base.I32_rotl(S+ew+(bT^hE)-2022574463,eX)+bT
eY=16
bV=base.I32_rotl(eU+eN+(bU^(bT^eV))+1839030562,eY)+bU
eZ=23
bW=base.I32_rotl(eV+eP+(bU^bT^bV)-35309556,eZ)+bV
bX=base.I32_rotl(eB+bT+(bV^bU^bW)-1530992060,eW)+bW
bY=base.I32_rotl(bU+ev+(bW^bV^bX)+1272893353,eX)+bX
bZ=base.I32_rotl(bV+eL+(bY^(bW^bX))-155497632,eY)+bY
b0=base.I32_rotl(bW+eM+(bY^bX^bZ)-1094730640,eZ)+bZ
b1=base.I32_rotl(eA+bX+(bZ^bY^b0)+681279174,eW)+b0
b2=base.I32_rotl(bY+ey+(b0^bZ^b1)-358537222,eX)+b1
b3=base.I32_rotl(bZ+eI+(b2^(b0^b1))-722521979,eY)+b2
b4=base.I32_rotl(b0+eK+(b2^b1^b3)+76029189,eZ)+b3
b5=base.I32_rotl(ez+b1+(b3^b2^b4)-640364487,eW)+b4
b6=base.I32_rotl(b2+ex+(b4^b3^b5)-421815835,eX)+b5
b7=base.I32_rotl(b3+eO+(b4^b5^b6)+530742520,eY)+b6
b8=base.I32_rotl(b4+eF+(b6^b5^b7)-995338651,eZ)+b7
e0=6
b9=base.I32_rotl(ey+b5+(b8|(b6^e)^b7)-198630844,e0)+b8
e1=10
ca=base.I32_rotl(b6+eL+(b9|(b7^e)^b8)+1126891415,e1)+b9
e2=15
cb=base.I32_rotl(b7+eP+(ca|(b8^e)^b9)-1416354905,e2)+ca
e3=21
cc=base.I32_rotl(b8+eC+(cb|(b9^e)^ca)-57434055,e3)+cb
cd=base.I32_rotl(ex+b9+(cc|(ca^e)^cb)+1700485571,e0)+cc
ce=base.I32_rotl(ca+eI+(cd|(cb^e)^cc)-1894986606,e1)+cd
cf=base.I32_rotl(cb+eM+(ce|(cc^e)^cd)-1051523,e2)+ce
cg=base.I32_rotl(cc+eB+(cf|(cd^e)^ce)-2054922799,e3)+cf
ch=base.I32_rotl(ew+cd+(cg|(ce^e)^cf)+1873313359,e0)+cg
ci=base.I32_rotl(ce+eO+(ch|(cf^e)^cg)-30611744,e1)+ch
cj=base.I32_rotl(cf+eK+(ci|(cg^e)^ch)-1560198380,e2)+ci
ck=base.I32_rotl(cg+eA+(cj|(ch^e)^ci)+1309151649,e3)+cj
cl=base.I32_rotl(ev+ch+(ck|(ci^e)^cj)-145523070,e0)+ck
*_i32(a,uint32(b))=cl+hB
e4=base.I32_rotl(ci+eN+(cl|(cj^e)^ck)-1120210379,e1)+cl
*_i32(a,uint32(b)+12)=eD+e4
hs=base.I32_rotl(cj+eF+(e4|(ck^e)^cl)+718787259,e2)+e4
*_i32(a,uint32(b)+8)=bP+hs
*_i32(a,uint32(b)+4)=hs+l+base.I32_rotl(ck+ez+(hs|(cl^e)^e4)-343485551,e3)
hF=64
if uint32(l1)<128{fG=hF
}else{e5=hF
for{k=l0+e5
e6= *_i32(a,uint32(k)+16)
e7= *_i32(a,uint32(k)+32)
e8= *_i32(a,uint32(k)+48)
e9= *_i32(a,uint32(k))
fa= *_i32(a,uint32(k)+36)
fb= *_i32(a,uint32(k)+52)
fc= *_i32(a,uint32(k)+4)
fd= *_i32(a,uint32(k)+20)
hG= *_i32(a,uint32(b))
n= *_i32(a,uint32(b)+4)
cm= *_i32(a,uint32(b)+8)
fe= *_i32(a,uint32(b)+12)
ff=7
T=base.I32_rotl(e9+hG+(n&(cm^fe)^fe)-680876936,ff)+n
fg= *_i32(a,uint32(k)+8)
fh=12
U=base.I32_rotl(fc+fe+((n^cm)&T^cm)-389564586,fh)+T
fi=17
V=base.I32_rotl(cm+fg+(U&(T^n)^n)+606105819,fi)+U
fj= *_i32(a,uint32(k)+12)
fk=22
W=base.I32_rotl(n+fj+((T^U)&V^T)-1044525330,fk)+V
X=base.I32_rotl(e6+T+((V^U)&W^U)-176418897,ff)+W
fl= *_i32(a,uint32(k)+24)
Y=base.I32_rotl(U+fd+((W^V)&X^V)+1200080426,fh)+X
Z=base.I32_rotl(fl+V+(Y&(W^X)^W)-1473231341,fi)+Y
fm= *_i32(a,uint32(k)+28)
aa=base.I32_rotl(fm+W+((Y^X)&Z^X)-45705983,fk)+Z
ab=base.I32_rotl(e7+X+((Z^Y)&aa^Y)+1770035416,ff)+aa
fn= *_i32(a,uint32(k)+40)
ac=base.I32_rotl(Y+fa+((aa^Z)&ab^Z)-1958414417,fh)+ab
ad=base.I32_rotl(fn+Z+(ac&(aa^ab)^aa)-42063,fi)+ac
fo= *_i32(a,uint32(k)+44)
cn=base.I32_rotl(fo+aa+((ac^ab)&ad^ab)-1990404162,fk)+ad
co=base.I32_rotl(e8+ab+((ad^ac)&cn^ac)+1804603682,ff)+cn
fp= *_i32(a,uint32(k)+60)
fq= *_i32(a,uint32(k)+56)
ae=base.I32_rotl(ac+fb+((cn^ad)&co^ad)-40341101,fh)+co
f= -1
hH=ae^f
af=base.I32_rotl(fq+ad+(ae&co|cn&hH)-1502002290,fi)+ae
hI=af^f
cp=base.I32_rotl(fp+cn+(af&ae|co&hI)+1236535329,fk)+af
fr=5
ag=base.I32_rotl(fc+co+(cp&ae|af&hH)-165796510,fr)+cp
fs=9
ah=base.I32_rotl(ae+fl+(af&ag|cp&hI)-1069501632,fs)+ag
ft=14
ai=base.I32_rotl(af+fo+((ah^ag)&cp^ag)+643717713,ft)+ah
fu=20
aj=base.I32_rotl(cp+e9+((ai^ah)&ag^ah)-373897302,fu)+ai
ak=base.I32_rotl(fd+ag+((aj^ai)&ah^ai)-701558691,fr)+aj
al=base.I32_rotl(ah+fn+((aj^ak)&ai^aj)+38016083,fs)+ak
am=base.I32_rotl(ai+fp+((al^ak)&aj^ak)-660478335,ft)+al
an=base.I32_rotl(aj+e6+((am^al)&ak^al)-405537848,fu)+am
ao=base.I32_rotl(fa+ak+((an^am)&al^am)+568446438,fr)+an
ap=base.I32_rotl(al+fq+((an^ao)&am^an)-1019803690,fs)+ao
aq=base.I32_rotl(am+fj+((ap^ao)&an^ao)-187363961,ft)+ap
ar=base.I32_rotl(an+e7+((aq^ap)&ao^ap)+1163531501,fu)+aq
as=base.I32_rotl(fb+ao+((ar^aq)&ap^aq)-1444681467,fr)+ar
at=base.I32_rotl(ap+fg+((ar^as)&aq^ar)-51403784,fs)+as
fv=base.I32_rotl(aq+fm+((at^as)&ar^as)+1735328473,ft)+at
fw=base.I32_rotl(ar+e8+((fv^at)&as^at)-1926607734,fu)+fv
hJ=fw^fv
fx=4
cq=base.I32_rotl(fd+as+(hJ^at)-378558,fx)+fw
fy=11
cr=base.I32_rotl(at+e7+(cq^hJ)-2022574463,fy)+cq
fz=16
cs=base.I32_rotl(fv+fo+(cr^(cq^fw))+1839030562,fz)+cr
fA=23
ct=base.I32_rotl(fw+fq+(cr^cq^cs)-35309556,fA)+cs
cu=base.I32_rotl(fc+cq+(cs^cr^ct)-1530992060,fx)+ct
cv=base.I32_rotl(cr+e6+(ct^cs^cu)+1272893353,fy)+cu
cw=base.I32_rotl(cs+fm+(cv^(ct^cu))-155497632,fz)+cv
cx=base.I32_rotl(ct+fn+(cv^cu^cw)-1094730640,fA)+cw
cy=base.I32_rotl(fb+cu+(cw^cv^cx)+681279174,fx)+cx
cz=base.I32_rotl(cv+e9+(cx^cw^cy)-358537222,fy)+cy
cA=base.I32_rotl(cw+fj+(cz^(cx^cy))-722521979,fz)+cz
cB=base.I32_rotl(cx+fl+(cz^cy^cA)+76029189,fA)+cA
cC=base.I32_rotl(fa+cy+(cA^cz^cB)-640364487,fx)+cB
cD=base.I32_rotl(cz+e8+(cB^cA^cC)-421815835,fy)+cC
cE=base.I32_rotl(cA+fp+(cB^cC^cD)+530742520,fz)+cD
cF=base.I32_rotl(cB+fg+(cD^cC^cE)-995338651,fA)+cE
fB=6
cG=base.I32_rotl(e9+cC+(cF|(cD^f)^cE)-198630844,fB)+cF
fC=10
cH=base.I32_rotl(cD+fm+(cG|(cE^f)^cF)+1126891415,fC)+cG
fD=15
cI=base.I32_rotl(cE+fq+(cH|(cF^f)^cG)-1416354905,fD)+cH
fE=21
cJ=base.I32_rotl(cF+fd+(cI|(cG^f)^cH)-57434055,fE)+cI
cK=base.I32_rotl(e8+cG+(cJ|(cH^f)^cI)+1700485571,fB)+cJ
cL=base.I32_rotl(cH+fj+(cK|(cI^f)^cJ)-1894986606,fC)+cK
cM=base.I32_rotl(cI+fn+(cL|(cJ^f)^cK)-1051523,fD)+cL
cN=base.I32_rotl(cJ+fc+(cM|(cK^f)^cL)-2054922799,fE)+cM
cO=base.I32_rotl(e7+cK+(cN|(cL^f)^cM)+1873313359,fB)+cN
cP=base.I32_rotl(cL+fp+(cO|(cM^f)^cN)-30611744,fC)+cO
cQ=base.I32_rotl(cM+fl+(cP|(cN^f)^cO)-1560198380,fD)+cP
cR=base.I32_rotl(cN+fb+(cQ|(cO^f)^cP)+1309151649,fE)+cQ
cS=base.I32_rotl(e6+cO+(cR|(cP^f)^cQ)-145523070,fB)+cR
*_i32(a,uint32(b))=cS+hG
fF=base.I32_rotl(cP+fo+(cS|(cQ^f)^cR)-1120210379,fC)+cS
*_i32(a,uint32(b)+12)=fe+fF
ht=base.I32_rotl(cQ+fg+(fF|(cR^f)^cS)+718787259,fD)+fF
*_i32(a,uint32(b)+8)=cm+ht
*_i32(a,uint32(b)+4)=ht+n+base.I32_rotl(cR+fa+(ht|(cS^f)^fF)-343485551,fE)
hK=e5- -64
if uint32(e5+127)<uint32(l1){e5=hK
continue
}
break
break
}
fG=hK
}
}
c=b+24
hL=l1-fG
if hL!=0{base.MemoryCopy(m,c,l0+fG,hL)
}else{}
hA= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+88)=hA
hM=56
hN=base.I32_wrap_i64(hA)
au=int32(uint32(hN)>>3)&63
if uint32(au)<uint32(hM){hO=hM
}else{hO=120
}
av=hO-au
hP=av<<3
hQ=hP+hN
*_i32(a,uint32(b)+16)=hQ
*_i32(a,uint32(b)+20)=base.I32_wrap_i64(int64(uint64(hA)>>32))+int32(uint32(av)>>29)+base.B2i32(uint32(hQ)<uint32(hP))
cT=64-au
if uint32(cT)<=uint32(av){if cT!=0{base.MemoryCopy(m,au+c,int32(27956832),cT)
}else{}
fH= *_i32(a,uint32(c)+16)
fI= *_i32(a,uint32(c)+32)
fJ= *_i32(a,uint32(c)+48)
fK= *_i32(a,uint32(c))
fL= *_i32(a,uint32(c)+36)
fM= *_i32(a,uint32(c)+52)
fN= *_i32(a,uint32(c)+4)
fO= *_i32(a,uint32(c)+20)
hR= *_i32(a,uint32(b))
o= *_i32(a,uint32(b)+4)
cU= *_i32(a,uint32(b)+8)
fP= *_i32(a,uint32(b)+12)
fQ=7
aw=base.I32_rotl(fK+hR+(o&(cU^fP)^fP)-680876936,fQ)+o
fR= *_i32(a,uint32(c)+8)
fS=12
ax=base.I32_rotl(fN+fP+((o^cU)&aw^cU)-389564586,fS)+aw
fT=17
ay=base.I32_rotl(cU+fR+(ax&(aw^o)^o)+606105819,fT)+ax
fU= *_i32(a,uint32(c)+12)
fV=22
az=base.I32_rotl(o+fU+((aw^ax)&ay^aw)-1044525330,fV)+ay
aA=base.I32_rotl(fH+aw+((ay^ax)&az^ax)-176418897,fQ)+az
fW= *_i32(a,uint32(c)+24)
aB=base.I32_rotl(ax+fO+((az^ay)&aA^ay)+1200080426,fS)+aA
aC=base.I32_rotl(fW+ay+(aB&(az^aA)^az)-1473231341,fT)+aB
fX= *_i32(a,uint32(c)+28)
aD=base.I32_rotl(fX+az+((aB^aA)&aC^aA)-45705983,fV)+aC
aE=base.I32_rotl(fI+aA+((aC^aB)&aD^aB)+1770035416,fQ)+aD
fY= *_i32(a,uint32(c)+40)
aF=base.I32_rotl(aB+fL+((aD^aC)&aE^aC)-1958414417,fS)+aE
aG=base.I32_rotl(fY+aC+(aF&(aD^aE)^aD)-42063,fT)+aF
fZ= *_i32(a,uint32(c)+44)
cV=base.I32_rotl(fZ+aD+((aF^aE)&aG^aE)-1990404162,fV)+aG
cW=base.I32_rotl(fJ+aE+((aG^aF)&cV^aF)+1804603682,fQ)+cV
f0= *_i32(a,uint32(c)+60)
f1= *_i32(a,uint32(c)+56)
aH=base.I32_rotl(aF+fM+((cV^aG)&cW^aG)-40341101,fS)+cW
g= -1
hS=aH^g
aI=base.I32_rotl(f1+aG+(aH&cW|cV&hS)-1502002290,fT)+aH
hT=aI^g
cX=base.I32_rotl(f0+cV+(aI&aH|cW&hT)+1236535329,fV)+aI
f2=5
aJ=base.I32_rotl(fN+cW+(cX&aH|aI&hS)-165796510,f2)+cX
f3=9
aK=base.I32_rotl(aH+fW+(aI&aJ|cX&hT)-1069501632,f3)+aJ
f4=14
aL=base.I32_rotl(aI+fZ+((aK^aJ)&cX^aJ)+643717713,f4)+aK
f5=20
aM=base.I32_rotl(cX+fK+((aL^aK)&aJ^aK)-373897302,f5)+aL
aN=base.I32_rotl(fO+aJ+((aM^aL)&aK^aL)-701558691,f2)+aM
aO=base.I32_rotl(aK+fY+((aM^aN)&aL^aM)+38016083,f3)+aN
aP=base.I32_rotl(aL+f0+((aO^aN)&aM^aN)-660478335,f4)+aO
aQ=base.I32_rotl(aM+fH+((aP^aO)&aN^aO)-405537848,f5)+aP
aR=base.I32_rotl(fL+aN+((aQ^aP)&aO^aP)+568446438,f2)+aQ
aS=base.I32_rotl(aO+f1+((aQ^aR)&aP^aQ)-1019803690,f3)+aR
aT=base.I32_rotl(aP+fU+((aS^aR)&aQ^aR)-187363961,f4)+aS
aU=base.I32_rotl(aQ+fI+((aT^aS)&aR^aS)+1163531501,f5)+aT
aV=base.I32_rotl(fM+aR+((aU^aT)&aS^aT)-1444681467,f2)+aU
aW=base.I32_rotl(aS+fR+((aU^aV)&aT^aU)-51403784,f3)+aV
f6=base.I32_rotl(aT+fX+((aW^aV)&aU^aV)+1735328473,f4)+aW
f7=base.I32_rotl(aU+fJ+((f6^aW)&aV^aW)-1926607734,f5)+f6
hU=f7^f6
f8=4
cY=base.I32_rotl(fO+aV+(hU^aW)-378558,f8)+f7
f9=11
cZ=base.I32_rotl(aW+fI+(cY^hU)-2022574463,f9)+cY
ga=16
c0=base.I32_rotl(f6+fZ+(cZ^(cY^f7))+1839030562,ga)+cZ
gb=23
c1=base.I32_rotl(f7+f1+(cZ^cY^c0)-35309556,gb)+c0
c2=base.I32_rotl(fN+cY+(c0^cZ^c1)-1530992060,f8)+c1
c3=base.I32_rotl(cZ+fH+(c1^c0^c2)+1272893353,f9)+c2
c4=base.I32_rotl(c0+fX+(c3^(c1^c2))-155497632,ga)+c3
c5=base.I32_rotl(c1+fY+(c3^c2^c4)-1094730640,gb)+c4
c6=base.I32_rotl(fM+c2+(c4^c3^c5)+681279174,f8)+c5
c7=base.I32_rotl(c3+fK+(c5^c4^c6)-358537222,f9)+c6
c8=base.I32_rotl(c4+fU+(c7^(c5^c6))-722521979,ga)+c7
c9=base.I32_rotl(c5+fW+(c7^c6^c8)+76029189,gb)+c8
da=base.I32_rotl(fL+c6+(c8^c7^c9)-640364487,f8)+c9
db=base.I32_rotl(c7+fJ+(c9^c8^da)-421815835,f9)+da
dc=base.I32_rotl(c8+f0+(c9^da^db)+530742520,ga)+db
dd=base.I32_rotl(c9+fR+(db^da^dc)-995338651,gb)+dc
gc=6
de=base.I32_rotl(fK+da+(dd|(db^g)^dc)-198630844,gc)+dd
gd=10
df=base.I32_rotl(db+fX+(de|(dc^g)^dd)+1126891415,gd)+de
ge=15
dg=base.I32_rotl(dc+f1+(df|(dd^g)^de)-1416354905,ge)+df
gf=21
dh=base.I32_rotl(dd+fO+(dg|(de^g)^df)-57434055,gf)+dg
di=base.I32_rotl(fJ+de+(dh|(df^g)^dg)+1700485571,gc)+dh
dj=base.I32_rotl(df+fU+(di|(dg^g)^dh)-1894986606,gd)+di
dk=base.I32_rotl(dg+fY+(dj|(dh^g)^di)-1051523,ge)+dj
dl=base.I32_rotl(dh+fN+(dk|(di^g)^dj)-2054922799,gf)+dk
dm=base.I32_rotl(fI+di+(dl|(dj^g)^dk)+1873313359,gc)+dl
dn=base.I32_rotl(dj+f0+(dm|(dk^g)^dl)-30611744,gd)+dm
do=base.I32_rotl(dk+fW+(dn|(dl^g)^dm)-1560198380,ge)+dn
dp=base.I32_rotl(dl+fM+(do|(dm^g)^dn)+1309151649,gf)+do
dq=base.I32_rotl(fH+dm+(dp|(dn^g)^do)-145523070,gc)+dp
*_i32(a,uint32(b))=dq+hR
gg=base.I32_rotl(dn+fZ+(dq|(do^g)^dp)-1120210379,gd)+dq
*_i32(a,uint32(b)+12)=fP+gg
hu=base.I32_rotl(do+fR+(gg|(dp^g)^dq)+718787259,ge)+gg
*_i32(a,uint32(b)+8)=cU+hu
*_i32(a,uint32(b)+4)=hu+o+base.I32_rotl(dp+fL+(hu|(dq^g)^gg)-343485551,gf)
if uint32(au^127)<uint32(av){d=cT
for{gh= *_i32(a,uint32(d)+uint32(_consts[145]))
gi= *_i32(a,uint32(d)+uint32(_consts[146]))
gj= *_i32(a,uint32(d)+uint32(_consts[147]))
gk= *_i32(a,uint32(d)+uint32(_consts[148]))
gl= *_i32(a,uint32(d)+uint32(_consts[149]))
gm= *_i32(a,uint32(d)+uint32(_consts[150]))
gn= *_i32(a,uint32(d)+uint32(_consts[151]))
gp= *_i32(a,uint32(d)+uint32(_consts[152]))
hV= *_i32(a,uint32(b))
p= *_i32(a,uint32(b)+4)
dr= *_i32(a,uint32(b)+8)
gq= *_i32(a,uint32(b)+12)
gr=7
aX=base.I32_rotl(gk+hV+(p&(dr^gq)^gq)-680876936,gr)+p
gs= *_i32(a,uint32(d)+uint32(_consts[153]))
gt=12
aY=base.I32_rotl(gn+gq+((p^dr)&aX^dr)-389564586,gt)+aX
gu=17
aZ=base.I32_rotl(dr+gs+(aY&(aX^p)^p)+606105819,gu)+aY
gv= *_i32(a,uint32(d)+uint32(_consts[154]))
gw=22
a0=base.I32_rotl(p+gv+((aX^aY)&aZ^aX)-1044525330,gw)+aZ
a1=base.I32_rotl(gh+aX+((aZ^aY)&a0^aY)-176418897,gr)+a0
gx= *_i32(a,uint32(d)+uint32(_consts[155]))
a2=base.I32_rotl(aY+gp+((a0^aZ)&a1^aZ)+1200080426,gt)+a1
a3=base.I32_rotl(gx+aZ+(a2&(a0^a1)^a0)-1473231341,gu)+a2
gy= *_i32(a,uint32(d)+uint32(_consts[156]))
a4=base.I32_rotl(gy+a0+((a2^a1)&a3^a1)-45705983,gw)+a3
a5=base.I32_rotl(gi+a1+((a3^a2)&a4^a2)+1770035416,gr)+a4
gz= *_i32(a,uint32(d)+uint32(_consts[157]))
a6=base.I32_rotl(a2+gl+((a4^a3)&a5^a3)-1958414417,gt)+a5
a7=base.I32_rotl(gz+a3+(a6&(a4^a5)^a4)-42063,gu)+a6
gA= *_i32(a,uint32(d)+uint32(_consts[158]))
ds=base.I32_rotl(gA+a4+((a6^a5)&a7^a5)-1990404162,gw)+a7
dt=base.I32_rotl(gj+a5+((a7^a6)&ds^a6)+1804603682,gr)+ds
gB= *_i32(a,uint32(d)+uint32(_consts[159]))
gC= *_i32(a,uint32(d)+uint32(_consts[160]))
a8=base.I32_rotl(a6+gm+((ds^a7)&dt^a7)-40341101,gt)+dt
h= -1
hW=a8^h
a9=base.I32_rotl(gC+a7+(a8&dt|ds&hW)-1502002290,gu)+a8
hX=a9^h
du=base.I32_rotl(gB+ds+(a9&a8|dt&hX)+1236535329,gw)+a9
gD=5
ba=base.I32_rotl(gn+dt+(du&a8|a9&hW)-165796510,gD)+du
gE=9
bb=base.I32_rotl(a8+gx+(a9&ba|du&hX)-1069501632,gE)+ba
gF=14
bc=base.I32_rotl(a9+gA+((bb^ba)&du^ba)+643717713,gF)+bb
gG=20
bd=base.I32_rotl(du+gk+((bc^bb)&ba^bb)-373897302,gG)+bc
be=base.I32_rotl(gp+ba+((bd^bc)&bb^bc)-701558691,gD)+bd
bf=base.I32_rotl(bb+gz+((bd^be)&bc^bd)+38016083,gE)+be
bg=base.I32_rotl(bc+gB+((bf^be)&bd^be)-660478335,gF)+bf
bh=base.I32_rotl(bd+gh+((bg^bf)&be^bf)-405537848,gG)+bg
bi=base.I32_rotl(gl+be+((bh^bg)&bf^bg)+568446438,gD)+bh
bj=base.I32_rotl(bf+gC+((bh^bi)&bg^bh)-1019803690,gE)+bi
bk=base.I32_rotl(bg+gv+((bj^bi)&bh^bi)-187363961,gF)+bj
bl=base.I32_rotl(bh+gi+((bk^bj)&bi^bj)+1163531501,gG)+bk
bm=base.I32_rotl(gm+bi+((bl^bk)&bj^bk)-1444681467,gD)+bl
bn=base.I32_rotl(bj+gs+((bl^bm)&bk^bl)-51403784,gE)+bm
gH=base.I32_rotl(bk+gy+((bn^bm)&bl^bm)+1735328473,gF)+bn
gI=base.I32_rotl(bl+gj+((gH^bn)&bm^bn)-1926607734,gG)+gH
hY=gI^gH
gJ=4
dv=base.I32_rotl(gp+bm+(hY^bn)-378558,gJ)+gI
gK=11
dw=base.I32_rotl(bn+gi+(dv^hY)-2022574463,gK)+dv
gL=16
dx=base.I32_rotl(gH+gA+(dw^(dv^gI))+1839030562,gL)+dw
gM=23
dy=base.I32_rotl(gI+gC+(dw^dv^dx)-35309556,gM)+dx
dz=base.I32_rotl(gn+dv+(dx^dw^dy)-1530992060,gJ)+dy
dA=base.I32_rotl(dw+gh+(dy^dx^dz)+1272893353,gK)+dz
dB=base.I32_rotl(dx+gy+(dA^(dy^dz))-155497632,gL)+dA
dC=base.I32_rotl(dy+gz+(dA^dz^dB)-1094730640,gM)+dB
dD=base.I32_rotl(gm+dz+(dB^dA^dC)+681279174,gJ)+dC
dE=base.I32_rotl(dA+gk+(dC^dB^dD)-358537222,gK)+dD
dF=base.I32_rotl(dB+gv+(dE^(dC^dD))-722521979,gL)+dE
dG=base.I32_rotl(dC+gx+(dE^dD^dF)+76029189,gM)+dF
dH=base.I32_rotl(gl+dD+(dF^dE^dG)-640364487,gJ)+dG
dI=base.I32_rotl(dE+gj+(dG^dF^dH)-421815835,gK)+dH
dJ=base.I32_rotl(dF+gB+(dG^dH^dI)+530742520,gL)+dI
dK=base.I32_rotl(dG+gs+(dI^dH^dJ)-995338651,gM)+dJ
gN=6
dL=base.I32_rotl(gk+dH+(dK|(dI^h)^dJ)-198630844,gN)+dK
gO=10
dM=base.I32_rotl(dI+gy+(dL|(dJ^h)^dK)+1126891415,gO)+dL
gP=15
dN=base.I32_rotl(dJ+gC+(dM|(dK^h)^dL)-1416354905,gP)+dM
gQ=21
dO=base.I32_rotl(dK+gp+(dN|(dL^h)^dM)-57434055,gQ)+dN
dP=base.I32_rotl(gj+dL+(dO|(dM^h)^dN)+1700485571,gN)+dO
dQ=base.I32_rotl(dM+gv+(dP|(dN^h)^dO)-1894986606,gO)+dP
dR=base.I32_rotl(dN+gz+(dQ|(dO^h)^dP)-1051523,gP)+dQ
dS=base.I32_rotl(dO+gn+(dR|(dP^h)^dQ)-2054922799,gQ)+dR
dT=base.I32_rotl(gi+dP+(dS|(dQ^h)^dR)+1873313359,gN)+dS
dU=base.I32_rotl(dQ+gB+(dT|(dR^h)^dS)-30611744,gO)+dT
dV=base.I32_rotl(dR+gx+(dU|(dS^h)^dT)-1560198380,gP)+dU
dW=base.I32_rotl(dS+gm+(dV|(dT^h)^dU)+1309151649,gQ)+dV
dX=base.I32_rotl(gh+dT+(dW|(dU^h)^dV)-145523070,gN)+dW
*_i32(a,uint32(b))=dX+hV
gR=base.I32_rotl(dU+gA+(dX|(dV^h)^dW)-1120210379,gO)+dX
*_i32(a,uint32(b)+12)=gq+gR
hv=base.I32_rotl(dV+gs+(gR|(dW^h)^dX)+718787259,gP)+gR
*_i32(a,uint32(b)+8)=dr+hv
*_i32(a,uint32(b)+4)=hv+p+base.I32_rotl(dW+gl+(hv|(dX^h)^gR)-343485551,gQ)
hZ=d- -64
if uint32(d+127)<uint32(av){d=hZ
continue
}
break
break
}
h0=hZ
}else{h0=cT
}
h1=0
hw=h0
}else{h1=au
hw=0
}
h2=av-hw
if h2!=0{base.MemoryCopy(m,h1+c,27956832+hw,h2)
}else{}
hx= *_i32(a,uint32(b)+16)
*_i32(a,uint32(b)+16)=hx- -64
h9= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=h9+base.B2i32(4294967231<uint32(hx))
hy=int32(uint32(hx)>>3)&63
if 56<=uint32(hy){h3=64-hy
if h3!=0{base.MemoryCopy(m,hy+c,b+88,h3)
}else{}
gS= *_i32(a,uint32(c)+16)
gT= *_i32(a,uint32(c)+32)
gU= *_i32(a,uint32(c)+48)
gV= *_i32(a,uint32(c))
gW= *_i32(a,uint32(c)+36)
gX= *_i32(a,uint32(c)+52)
gY= *_i32(a,uint32(c)+4)
gZ= *_i32(a,uint32(c)+20)
h4= *_i32(a,uint32(b))
q= *_i32(a,uint32(b)+4)
dY= *_i32(a,uint32(b)+8)
g0= *_i32(a,uint32(b)+12)
g1=7
bo=base.I32_rotl(gV+h4+(q&(dY^g0)^g0)-680876936,g1)+q
g2= *_i32(a,uint32(c)+8)
g3=12
bp=base.I32_rotl(gY+g0+((q^dY)&bo^dY)-389564586,g3)+bo
g4=17
bq=base.I32_rotl(dY+g2+(bp&(bo^q)^q)+606105819,g4)+bp
g5= *_i32(a,uint32(c)+12)
g6=22
br=base.I32_rotl(q+g5+((bo^bp)&bq^bo)-1044525330,g6)+bq
bs=base.I32_rotl(gS+bo+((bq^bp)&br^bp)-176418897,g1)+br
g7= *_i32(a,uint32(c)+24)
bt=base.I32_rotl(bp+gZ+((br^bq)&bs^bq)+1200080426,g3)+bs
bu=base.I32_rotl(g7+bq+(bt&(br^bs)^br)-1473231341,g4)+bt
g8= *_i32(a,uint32(c)+28)
bv=base.I32_rotl(g8+br+((bt^bs)&bu^bs)-45705983,g6)+bu
bw=base.I32_rotl(gT+bs+((bu^bt)&bv^bt)+1770035416,g1)+bv
g9= *_i32(a,uint32(c)+40)
bx=base.I32_rotl(bt+gW+((bv^bu)&bw^bu)-1958414417,g3)+bw
by=base.I32_rotl(g9+bu+(bx&(bv^bw)^bv)-42063,g4)+bx
ha= *_i32(a,uint32(c)+44)
dZ=base.I32_rotl(ha+bv+((bx^bw)&by^bw)-1990404162,g6)+by
d0=base.I32_rotl(gU+bw+((by^bx)&dZ^bx)+1804603682,g1)+dZ
hb= *_i32(a,uint32(c)+60)
hc= *_i32(a,uint32(c)+56)
bz=base.I32_rotl(bx+gX+((dZ^by)&d0^by)-40341101,g3)+d0
i= -1
h5=bz^i
bA=base.I32_rotl(hc+by+(bz&d0|dZ&h5)-1502002290,g4)+bz
h6=bA^i
d1=base.I32_rotl(hb+dZ+(bA&bz|d0&h6)+1236535329,g6)+bA
hd=5
bB=base.I32_rotl(gY+d0+(d1&bz|bA&h5)-165796510,hd)+d1
he=9
bC=base.I32_rotl(bz+g7+(bA&bB|d1&h6)-1069501632,he)+bB
hf=14
bD=base.I32_rotl(bA+ha+((bC^bB)&d1^bB)+643717713,hf)+bC
hg=20
bE=base.I32_rotl(d1+gV+((bD^bC)&bB^bC)-373897302,hg)+bD
bF=base.I32_rotl(gZ+bB+((bE^bD)&bC^bD)-701558691,hd)+bE
bG=base.I32_rotl(bC+g9+((bE^bF)&bD^bE)+38016083,he)+bF
bH=base.I32_rotl(bD+hb+((bG^bF)&bE^bF)-660478335,hf)+bG
bI=base.I32_rotl(bE+gS+((bH^bG)&bF^bG)-405537848,hg)+bH
bJ=base.I32_rotl(gW+bF+((bI^bH)&bG^bH)+568446438,hd)+bI
bK=base.I32_rotl(bG+hc+((bI^bJ)&bH^bI)-1019803690,he)+bJ
bL=base.I32_rotl(bH+g5+((bK^bJ)&bI^bJ)-187363961,hf)+bK
bM=base.I32_rotl(bI+gT+((bL^bK)&bJ^bK)+1163531501,hg)+bL
bN=base.I32_rotl(gX+bJ+((bM^bL)&bK^bL)-1444681467,hd)+bM
bO=base.I32_rotl(bK+g2+((bM^bN)&bL^bM)-51403784,he)+bN
hh=base.I32_rotl(bL+g8+((bO^bN)&bM^bN)+1735328473,hf)+bO
hi=base.I32_rotl(bM+gU+((hh^bO)&bN^bO)-1926607734,hg)+hh
h7=hi^hh
hj=4
d2=base.I32_rotl(gZ+bN+(h7^bO)-378558,hj)+hi
hk=11
d3=base.I32_rotl(bO+gT+(d2^h7)-2022574463,hk)+d2
hl=16
d4=base.I32_rotl(hh+ha+(d3^(d2^hi))+1839030562,hl)+d3
hm=23
d5=base.I32_rotl(hi+hc+(d3^d2^d4)-35309556,hm)+d4
d6=base.I32_rotl(gY+d2+(d4^d3^d5)-1530992060,hj)+d5
d7=base.I32_rotl(d3+gS+(d5^d4^d6)+1272893353,hk)+d6
d8=base.I32_rotl(d4+g8+(d7^(d5^d6))-155497632,hl)+d7
d9=base.I32_rotl(d5+g9+(d7^d6^d8)-1094730640,hm)+d8
ea=base.I32_rotl(gX+d6+(d8^d7^d9)+681279174,hj)+d9
eb=base.I32_rotl(d7+gV+(d9^d8^ea)-358537222,hk)+ea
ec=base.I32_rotl(d8+g5+(eb^(d9^ea))-722521979,hl)+eb
ed=base.I32_rotl(d9+g7+(eb^ea^ec)+76029189,hm)+ec
ee=base.I32_rotl(gW+ea+(ec^eb^ed)-640364487,hj)+ed
ef=base.I32_rotl(eb+gU+(ed^ec^ee)-421815835,hk)+ee
eg=base.I32_rotl(ec+hb+(ed^ee^ef)+530742520,hl)+ef
eh=base.I32_rotl(ed+g2+(ef^ee^eg)-995338651,hm)+eg
hn=6
ei=base.I32_rotl(gV+ee+(eh|(ef^i)^eg)-198630844,hn)+eh
ho=10
ej=base.I32_rotl(ef+g8+(ei|(eg^i)^eh)+1126891415,ho)+ei
hp=15
ek=base.I32_rotl(eg+hc+(ej|(eh^i)^ei)-1416354905,hp)+ej
hq=21
el=base.I32_rotl(eh+gZ+(ek|(ei^i)^ej)-57434055,hq)+ek
em=base.I32_rotl(gU+ei+(el|(ej^i)^ek)+1700485571,hn)+el
en=base.I32_rotl(ej+g5+(em|(ek^i)^el)-1894986606,ho)+em
eo=base.I32_rotl(ek+g9+(en|(el^i)^em)-1051523,hp)+en
ep=base.I32_rotl(el+gY+(eo|(em^i)^en)-2054922799,hq)+eo
eq=base.I32_rotl(gT+em+(ep|(en^i)^eo)+1873313359,hn)+ep
er=base.I32_rotl(en+hb+(eq|(eo^i)^ep)-30611744,ho)+eq
es=base.I32_rotl(eo+g7+(er|(ep^i)^eq)-1560198380,hp)+er
et=base.I32_rotl(ep+gX+(es|(eq^i)^er)+1309151649,hq)+es
eu=base.I32_rotl(gS+eq+(et|(er^i)^es)-145523070,hn)+et
*_i32(a,uint32(b))=eu+h4
hr=base.I32_rotl(er+ha+(eu|(es^i)^et)-1120210379,ho)+eu
*_i32(a,uint32(b)+12)=g0+hr
hz=base.I32_rotl(es+g2+(hr|(et^i)^eu)+718787259,hp)+hr
*_i32(a,uint32(b)+8)=dY+hz
*_i32(a,uint32(b)+4)=hz+q+base.I32_rotl(et+gW+(hz|(eu^i)^hr)-343485551,hq)
}else{}
ij= *_i64(a,uint32(b))
*_i64(a,uint32(l2))=ij
ik= *_i64(a,uint32(b)+8)
*_i64(a,uint32(l2)+8)=ik
m.G0=b+96
return
}
func Fn36932(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aP,b,g,h,N,aQ,z,A,O,aR,P,k,aS,B,l,Q int32
var C,R,S,n,aT,T,U,c,V,aU,o,aV,W,X,aW,Y int32
var Z,aa,ab,p,aX,D,q,ac,E,ad,ae,r,aY,af,ag,F int32
var ah,G,s,H,aZ,a0,ai,aj,ak,d,al,am,an,i,ao,ap int32
var t,e,aq,a1,u,a2,ar,as,a3,at,au,av,aw,v,a4,I int32
var w,ax,J,ay,az,x,a5,aA,aB,aC,aD,aE,y,K,L,a6 int32
var a7,aF,aG,aH,f,aI,aJ,aK,j,aL,aM,aN,aO int32
var a8,a9,ba,bb int64
aP=m.G0
b=aP-816
m.G0=b
a8= *_i64(a,uint32(l1)+24)
*_i64(a,uint32(b)+24)=a8
a9= *_i64(a,uint32(l1)+16)
*_i64(a,uint32(b)+16)=a9
ba= *_i64(a,uint32(l1)+8)
*_i64(a,uint32(b)+8)=ba
bb= *_i64(a,uint32(l1))
*_i64(a,uint32(b))=bb
g=0
d:h=0
e:if l2!=0{goto f
}
*_u8(a,uint32(b)+32)=uint8(h)
N=g
g: *_u8(a,uint32(b)+33)=uint8(N)
Fn2843(m,b+560)
a=m.M
aQ=7936
*_u16(a,uint32(b+788))=uint16(aQ)
*_i32(a,uint32(b+784))=0
z=b+560
A=base.I32_wrap_i64(int64(34))
O=b+788
aR=int32(*_u8(a,uint32(O)))
if aR!=0{goto h
}
i:if A!=0{goto j
}
k:c=b+560
V=504
aU=m.G0
o=aU-16
m.G0=o
aV=int32(*_u8(a,uint32(b+788)))
if aV==0{goto l
}
m:p=b+784
aX= *_i32(a,uint32(p))
D=aX
q=0
n:if D==168{goto o
}
E=D
p:ad=168-E
ae=V-q
if uint32(ad)<uint32(ae){goto q
}
r=ae
r:Fn36924(m,c,b+48+q,E,r)
a=m.M
aY= *_i32(a,uint32(p))
af=aY+r
*_i32(a,uint32(p))=af
ag=q+r
if uint32(ag)<uint32(V){D=af
q=ag
goto n
}
m.G0=o+16
F=l0+g*1536+h<<9
ah=0
G=ah
s=ah
s:H=b+48+G
aZ=int32(*_u8(a,uint32(H+2)))
a0=int32(*_u8(a,uint32(H)))
ai=int32(*_u8(a,uint32(H+1)))
aj=a0|ai<<8&3840
if uint32(aj)<=3328{goto t
}
d=s
u:if 255<uint32(d){i=d
goto a
}
al=4
am=aZ<<(uint(al)%32)|int32(uint32(ai)>>(uint(al)%32))
if 3328<uint32(am){i=d
goto a
}
an=1
*_u16(a,uint32(F+d<<(uint(an)%32)))=uint16(am)
i=d+an
a:ao=base.B2i32(255<uint32(i))
if ao==0{goto v
}
w:if ao==0{goto x
}
y:aN=h+1
if aN!=3{h=aN
goto e
}
aO=g+1
if aO!=3{g=aO
goto d
}
m.G0=b+816
return
f: *_u8(a,uint32(b)+32)=uint8(g)
N=h
goto g
h:Fn36922(m,z)
a=m.M
P=0
*_i32(a,uint32(b+784))=P
*_u8(a,uint32(O))=uint8(P)
goto i
j:k=b+784
aS= *_i32(a,uint32(k))
B=aS
l=0
z:if B==168{goto A
}
C=B
B:R=168-C
S=A-l
if uint32(R)<uint32(S){goto C
}
n=S
D:Fn36923(m,z,b+l,C,n)
a=m.M
aT= *_i32(a,uint32(k))
T=aT+n
*_i32(a,uint32(k))=T
U=n+l
if uint32(U)<uint32(A){B=T
l=U
goto z
}
goto k
A:Fn36922(m,z)
a=m.M
Q=0
*_i32(a,uint32(k))=Q
C=Q
goto B
C:n=R
goto D
l:W=b+784
X= *_i32(a,uint32(W))
switch X-167{case 0:goto E
case 1:goto F
default:Z=X
}
G:Fn36923(m,c,b+789,Z,1)
a=m.M
aa=128
H: *_u8(a,uint32(o)+15)=uint8(aa)
ab=1
Fn36923(m,c,o+15,167,ab)
a=m.M
Fn36922(m,c)
a=m.M
*_u8(a,uint32(b+788))=uint8(ab)
*_i32(a,uint32(b+784))=0
goto m
F:Fn36922(m,c)
a=m.M
Y=0
*_i32(a,uint32(W))=Y
Z=Y
goto G
E:aW=int32(*_u8(a,uint32(b+789)))
aa=aW^ -128
goto H
o:Fn36922(m,c)
a=m.M
ac=0
*_i32(a,uint32(p))=ac
E=ac
goto p
q:r=ad
goto r
t:ak=1
*_u16(a,uint32(F+s<<(uint(ak)%32)))=uint16(aj)
d=s+ak
goto u
v:ap=G+3
if uint32(ap)<502{G=ap
s=i
goto s
}
goto w
x:t=i
I:e=b+560
aq=168
a1=m.G0
u=a1-16
m.G0=u
a2=int32(*_u8(a,uint32(b+788)))
if a2==0{goto J
}
K:v=b+784
a4= *_i32(a,uint32(v))
I=a4
w=0
L:if I==168{goto M
}
J=I
N:ay=168-J
az=aq-w
if uint32(ay)<uint32(az){goto O
}
x=az
P:Fn36924(m,e,b+48+w,J,x)
a=m.M
a5= *_i32(a,uint32(v))
aA=a5+x
*_i32(a,uint32(v))=aA
aB=w+x
if uint32(aB)<uint32(aq){I=aA
w=aB
goto L
}
m.G0=u+16
aC=256-t
aD=F+t<<1
aE=0
y=aE
K=aE
Q:L=b+48+K
a6=int32(*_u8(a,uint32(L+2)))
a7=int32(*_u8(a,uint32(L)))
aF=int32(*_u8(a,uint32(L+1)))
aG=a7|aF<<8&3840
if uint32(aG)<=3328{goto R
}
f=y
S:if uint32(aC)<=uint32(f){j=f
goto b
}
aI=4
aJ=a6<<(uint(aI)%32)|int32(uint32(aF)>>(uint(aI)%32))
if 3328<uint32(aJ){j=f
goto b
}
aK=1
*_u16(a,uint32(aD+f<<(uint(aK)%32)))=uint16(aJ)
j=f+aK
b:if uint32(j)<uint32(aC){goto T
}
c:aM=j+t
if uint32(aM)<256{t=aM
goto I
}
goto y
J:ar=b+784
as= *_i32(a,uint32(ar))
switch as-167{case 0:goto U
case 1:goto V
default:au=as
}
W:Fn36923(m,e,b+789,au,1)
a=m.M
av=128
X: *_u8(a,uint32(u)+15)=uint8(av)
aw=1
Fn36923(m,e,u+15,167,aw)
a=m.M
Fn36922(m,e)
a=m.M
*_u8(a,uint32(b+788))=uint8(aw)
*_i32(a,uint32(b+784))=0
goto K
V:Fn36922(m,e)
a=m.M
at=0
*_i32(a,uint32(ar))=at
au=at
goto W
U:a3=int32(*_u8(a,uint32(b+789)))
av=a3^ -128
goto X
M:Fn36922(m,e)
a=m.M
ax=0
*_i32(a,uint32(v))=ax
J=ax
goto N
O:x=ay
goto P
R:aH=1
*_u16(a,uint32(aD+y<<(uint(aH)%32)))=uint16(aG)
f=y+aH
goto S
T:aL=K+3
if uint32(aL)<166{y=j
K=aL
goto Q
}
goto c
goto c
}
func Fn37091(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var aw,l,ax,J,n,ay,K,e,o,az,L,i,N,aA,b,aB int32
var O,r,s,P,aC,Q,p,R,S,aD,aE,aF,c,t,T,u int32
var v,w,x,U,aG,V,j,aH,f,aI,q,aJ,aK,aL,aM,aN int32
var aO,aP,k,g,W,X,Y,Z,aa,ab,y,ac,ad,z,ae,af int32
var A,ag,ah,ai,aj,B,C,D,E,ak,al,F,am,an,ao,d int32
var ap,G,aq,aQ,aR,aS,aT,aU,aV,ar,H,I,as,aW,h,aX int32
var aY,aZ,a0,at,au,a1,a2 int32
var av int64
_=aX
aw=m.G0
l=aw-16
m.G0=l
ax= *_i32(a,uint32(l1)+4)
if ax!=1{goto e
}
if l2!=0{goto l
}
J=8772801
m:n=Fn15440(m,l1,8578887,J)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
if n==0{goto e
}
K=int32(*_u8(a,uint32(n)))
if K==0{goto f
}
e=n
o=K
j:switch o&255{case 0:goto f
default:case 9,10,13,32:goto n
}
L=o
i=0
o:switch L&255{case 0,9,10,13,32:goto p
default:}
N=1
aA=int32(*_u8(a,uint32(e+i+N)))
L=aA
i=i+N
goto o
e:m.G0=l+16
return
l:J=0
goto m
a:return
f:a1= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[a1].(func(*base.Module,int32))(m,n)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
goto e
n:az=int32(*_u8(a,uint32(e)+1))
e=e+1
o=az
goto j
p:b=Fn15577(m,e,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if b!=0{goto q
}
r:at=e+i
au=int32(*_u8(a,uint32(at)))
if au!=0{e=at
o=au
goto j
}
goto f
q:O=8497076
if b==O{goto s
}
if b==0{goto t
}
r=b
s=O
u:P=int32(*_u8(a,uint32(r)))
aC=int32(*_u8(a,uint32(s)))
if P!=aC{goto v
}
Q=1
if P!=0{r=r+Q
s=s+Q
goto u
}
p=1
g:if p!=0{goto w
}
R=b
x:S=Fn15433(m,l1,R)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if S==0{goto y
}
c= *_i32(a,uint32(S)+8)
if l0==0{goto b
}
if c==0{goto b
}
t=l0+88
T=t
z:u= *_i32(a,uint32(T))
if u!=0{goto A
}
aH= *(*int32)(unsafe.Add(a,_consts[100]))
f=m.T0[aH].(func(*base.Module,int32)int32)(m,16)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if f==0{goto B
}
av=0
*_i64(a,uint32(f)+8)=av
*_i64(a,uint32(f))=av
if b!=0{goto C
}
D:aM=Fn15578(m,c)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
*_i32(a,uint32(f)+8)=aM
aO= *_i32(a,uint32(t))
*_i32(a,uint32(t))=f
*_i32(a,uint32(f))=aO
aP= *(*int32)(unsafe.Add(a,_consts[161]))
if aP==0{goto b
}
k= *(*int32)(unsafe.Add(a,_consts[161]))
g=0
if k==g{h=g
goto c
}
if c==0{h=g
goto c
}
W= *_i32(a,uint32(k)+4)
if W==0{h=g
goto c
}
X= *_i32(a,uint32(k)+16)
Y=base.I32_rotl(X,int32(15))
Z=X^15104
aa=int32(*_u8(a,uint32(c)))
if aa!=0{goto E
}
A=Z
ag=Y
F:ah= *_i32(a,uint32(k))
ai=A*81
aj=7
B=5
C=base.I32_rotl(ai+base.I32_rotl(ag+A*9,aj)*B,aj)*B
D=C^ai+base.I32_rotl(C,int32(14))
E=D^C+base.I32_rotl(D,int32(26))
ak=E^D+base.I32_rotl(E,B)
al=ak^E+base.I32_rotl(ak,int32(24))
F=W-1
am=al&F
an=ah+am*20
ao= *_i32(a,uint32(an))
if ao==0{h=g
goto c
}
d=an
ap=ao
G=0
G:if ap!=al|-2147483648{goto h
}
aq= *_i32(a,uint32(d)+4)
aQ= *_i32(a,uint32(k)+12)
if aQ==0{goto i
}
if c!=aq{goto i
}
aR= *_i32(a,uint32(d)+8)
if aR!=0{goto i
}
aS= *_i32(a,uint32(d)+12)
if aS==0{goto k
}
i:aT=Fn37990(m,aq,c)
a=m.M
if aT!=0{goto h
}
aU= *_i32(a,uint32(d)+8)
if aU!=0{goto h
}
aV= *_i32(a,uint32(d)+12)
if aV==0{goto k
}
h:ar=G+(am+1)
if ar&F!=0{goto H
}
H=ah
I:I= *_i32(a,uint32(H))
if I==0{h=g
goto c
}
as=G+1
if uint32(as)<=uint32((ar-I)&F){d=H
ap=I
G=as
goto G
}
h=g
c:if h==0{goto b
}
aX=Fn37163(m,l0,c)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
b:aZ= *(*int32)(unsafe.Add(a,_consts[4]))
m.T0[aZ].(func(*base.Module,int32))(m,b)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
goto r
s:p=1
goto g
t:p=0
goto g
v:p=0
goto g
w:R=0
goto x
y: *_i32(a,uint32(l))=b
Fn37099(m,0,l0,l1,9738769,l)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
aF= *_i32(a,uint32(l0)+144)
*_i32(a,uint32(l0)+144)=aF+1
goto b
A:v= *_i32(a,uint32(u)+4)
if b==v{goto J
}
if b==0{goto K
}
if v==0{goto L
}
w=b
x=v
M:U=int32(*_u8(a,uint32(w)))
aG=int32(*_u8(a,uint32(x)))
if U!=aG{goto N
}
V=1
if U!=0{w=w+V
x=x+V
goto M
}
j=1
d:if j==0{T=u
goto z
}
goto b
J:j=1
goto d
K:j=0
goto d
L:j=0
goto d
N:j=0
goto d
B:q=0
Fn37099(m,q,q,q,9768603,q)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
goto b
C:aK=Fn15578(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
*_i32(a,uint32(f)+4)=aK
goto D
E:ab=aa
y=c+1
ac=Z
ad=Y
O:z=(ac+ab&255)*9
ae=base.I32_rotl(z+ad,int32(7))*5
af=int32(*_u8(a,uint32(y)))
if af!=0{ab=af
y=y+1
ac=z
ad=ae
goto O
}
A=z
ag=ae
goto F
P:aW= *_i32(a,uint32(d)+16)
h=aW
goto c
k:goto P
H:H=d+20
goto I
}
func Fn37858(m*base.Module,l0 float64)float64{var f int64
var d int32
var b,h,a,i,c,j,k,e,l,g,n,o float64
f=base.I64_reinterpret_f64(l0)
d=base.I32_wrap_i64(int64(uint64(f)>>32))&2147483647
if 1072693248<=uint32(d){goto a
}
if uint32(d)<=1071644671{goto b
}
h=float64(1)
a=base.F64_mul(base.F64_sub(h,base.F64_abs(l0)),float64(0.5))
i=base.F64_div(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,base.F64_add(base.F64_mul(a,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),h))
c=base.F64_sqrt(a)
if 1072640819<=uint32(d){goto c
}
k=float64(0.7853981633974483)
e=base.F64_reinterpret_i64(base.I64_reinterpret_f64(c)& -4294967296)
l=base.F64_div(base.F64_sub(a,base.F64_mul(e,e)),base.F64_add(c,e))
g=base.F64_add(base.F64_sub(base.F64_sub(k,base.F64_add(e,e)),base.F64_sub(base.F64_mul(base.F64_add(c,c),i),base.F64_sub(float64(6.123233995736766e-17),base.F64_add(l,l)))),k)
d:if f<0{goto e
}
n=g
f:o=n
g:return o
a:if base.I32_wrap_i64(f)|(d-1072693248)!=0{return base.F64_div(float64(0),base.F64_sub(l0,l0))
}
return base.F64_add(base.F64_mul(l0,float64(1.5707963267948966)),float64(7.52316384526264e-37))
b:if uint32(d+-1048576)<1044381696{o=l0
goto g
}
b=base.F64_mul(l0,l0)
return base.F64_add(base.F64_mul(l0,base.F64_div(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(3.479331075960212e-05)),float64(0.0007915349942898145))),float64(-0.04005553450067941))),float64(0.20121253213486293))),float64(-0.3255658186224009))),float64(0.16666666666666666))),base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,base.F64_add(base.F64_mul(b,float64(0.07703815055590194)),float64(-0.6882839716054533))),float64(2.0209457602335057))),float64(-2.403394911734414))),float64(1)))),l0)
c:j=base.F64_add(base.F64_mul(c,i),c)
g=base.F64_sub(float64(1.5707963267948966),base.F64_add(base.F64_add(j,j),float64(-6.123233995736766e-17)))
goto d
e:n=base.F64_neg(g)
goto f
}
func Fn38030(m*base.Module,l0 int64,l1 int64)float64{e:=m.M
var D,a,f,E,F,r,b,u,g,v,G int32
var h,i,o,w,j,x,y,c,z,s,t,H,I,A,k,p int64
var q,B,d,C,l,n int64
_=F
D=m.G0
a=D-32
m.G0=a
h=l1&281474976710655
i=int64(uint64(l1)>>48)&32767
f=base.I32_wrap_i64(i)
if uint32(f-15361)<=2045{goto g
}
if l0|h==0{goto b
}
if i!=32767{goto b
}
l=h<<4|int64(uint64(l0)>>60)|2251799813685248
n=2047
a:m.G0=a+32
return base.F64_reinterpret_i64(l1&int64(-9223372036854775807-1)|n<<52|l)
g:o=h<<4|int64(uint64(l0)>>60)
w=l0&1152921504606846975
if 576460752303423489<=uint64(w){goto h
}
if w!=576460752303423488{j=o
goto c
}
j=o&1+o
c:E=base.B2i32(4503599627370495<uint64(j))
if 4503599627370495<uint64(j){goto i
}
x=j
j:l=x
n=base.I64_extend_i32_u(E)+base.I64_extend_i32_u(f-15360)
goto a
h:j=o+1
goto c
i:x=0
goto j
b:if 17406<uint32(f){goto k
}
F=base.B2i32(i==0)
if i==0{goto l
}
r=15361
m:b=r-f
if 112<b{goto n
}
if i==0{goto o
}
c=h|281474976710656
p:if f!=r{goto q
}
v=0
r:if b&64!=0{goto s
}
if b==0{k=l0
p=c
goto d
}
A=base.I64_extend_i32_u(b)
k=c<<(uint(base.I64_extend_i32_u(64-b))%64)|int64(uint64(l0)>>(uint(A)%64))
p=int64(uint64(c)>>(uint(A)%64))
d: *(*int64)(unsafe.Add(e,uint32(a)))=k
*(*int64)(unsafe.Add(e,uint32(a)+8))=p
q=p<<4|int64(uint64(k)>>60)
B=base.I64_extend_i32_u(v)|k&1152921504606846975
if 576460752303423489<=uint64(B){goto t
}
if B!=576460752303423488{d=q
goto e
}
d=q&1+q
e:G=base.B2i32(4503599627370495<uint64(d))
if 4503599627370495<uint64(d){goto u
}
C=d
v:l=C
n=base.I64_extend_i32_u(G)
goto a
k:l=0
n=2047
goto a
l:r=15360
goto m
n:y=0
l=y
n=y
goto a
o:c=h
goto p
q:u=a+16
g=128-b
if g&64!=0{goto w
}
if g==0{s=l0
t=c
goto f
}
z=base.I64_extend_i32_u(g)
s=l0<<(uint(z)%64)
t=c<<(uint(z)%64)|int64(uint64(l0)>>(uint(base.I64_extend_i32_u(64-g))%64))
f: *(*int64)(unsafe.Add(e,uint32(u)))=s
*(*int64)(unsafe.Add(e,uint32(u)+8))=t
H= *(*int64)(unsafe.Add(e,uint32(a)+16))
I= *(*int64)(unsafe.Add(e,uint32(a)+24))
v=base.B2i32(H|I!=0)
goto r
w:s=0
t=l0<<(uint(base.I64_extend_i32_u(g+-64))%64)
goto f
s:k=int64(uint64(c)>>(uint(base.I64_extend_i32_u(b+-64))%64))
p=0
goto d
t:d=q+1
goto e
u:C=d^4503599627370496
goto v
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
