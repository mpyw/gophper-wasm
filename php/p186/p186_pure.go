//go:build !arm64 && !amd64

package p186
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p185"
"unsafe"
)
func Fn158(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var d,l,n,o,p,q,r,s,b,c,t,u,v,e,w,x int32
var y,z,A,B,C,D,f,E,F,G,H,I,J,K,L,g int32
var N,O,P,Q,R,S,h,T,U,V,i,W,X,Y,Z,j int32
var aa,k,ab,ac,ad int32
var ae,af,ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at int64
var au int64
_,_,_,_=x,F,O,U
d=0
l= *_i32(a,uint32(l1)+16)
switch l-3{case 0:goto e
default:b=d
case 2:goto f
case 4:goto g
case 5:goto h
case 8:goto i
case 13:goto j
case 15:goto k
}
c:c=b
d:if c==0{goto a
}
switch l2{case 0,3:goto l
default:}
Fn12053(m,9000617,l1+20)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
return 28089048
a:ac=Fn13554(m,l0,l1,l2,l3,l4)
a=m.M
ad=m.ExcPending
if ad!=0{goto b
}
return ac
j:ak= *_i64(a,uint32(l1)+20)
al= *_i64(a,uint32(l1+28))
b=base.B2i32(ak^6874010861743337065|(al^7310575178854198885)==0)
goto c
k:ah= *_i64(a,uint32(l1)+20)
ai= *_i64(a,uint32(l1+28))
aj=int64(*_u16(a,uint32(l1+36)))
c=base.B2i32(ah^6874010861743337065|(ai^7017839073089909875)|(aj^25972)==0)
goto d
i:af= *_i64(a,uint32(l1)+20)
ag= *_i64(a,uint32(l1+23))
if af^7954890152741135730|(ag^8315161612809040501)!=0{b=d
goto c
}
c=1
goto d
h:ae= *_i64(a,uint32(l1)+20)
if ae!=7809653462537629289{b=d
goto c
}
c=1
goto d
e:r=int32(*_u16(a,uint32(l1)+20))
s=int32(*_u8(a,uint32(l1+22)))
if r^28261|(s^100)!=0{b=d
goto c
}
c=1
goto d
g:p= *_i32(a,uint32(l1)+20)
q= *_i32(a,uint32(l1+23))
if p^1920103779|(q^1953391986)!=0{b=d
goto c
}
c=1
goto d
f:n= *_i32(a,uint32(l1)+20)
o=int32(*_u8(a,uint32(l1+24)))
if n^1918989427|(o^116)!=0{b=d
goto c
}
c=1
goto d
l:t= *_i32(a,uint32(l1)+16)
switch t-3{case 0:goto m
default:goto a
case 2:goto n
case 4:goto o
case 5:goto p
case 8:goto q
case 13:case 15:goto r
}
at= *_i64(a,uint32(l1)+20)
au= *_i64(a,uint32(l1+28))
if at^6874010861743337065|(au^7310575178854198885)!=0{goto a
}
aa=int32(*_u8(a,uint32(l0-6)))
if aa!=0{goto s
}
k=2
t: *_i32(a,uint32(l4)+8)=k
return l4
r:aq= *_i64(a,uint32(l1)+20)
ar= *_i64(a,uint32(l1+28))
as=int64(*_u16(a,uint32(l1+36)))
if aq^6874010861743337065|(ar^7017839073089909875)|(as^25972)!=0{goto a
}
Z=int32(*_u8(a,uint32(l0-7)))
if Z!=0{goto u
}
j=2
v: *_i32(a,uint32(l4)+8)=j
return l4
q:an= *_i64(a,uint32(l1)+20)
ao= *_i64(a,uint32(l1+23))
if an^7954890152741135730|(ao^8315161612809040501)!=0{goto a
}
ap=int64(*_i32(a,uint32(l0-12)))
*_i32(a,uint32(l4)+8)=4
*_i64(a,uint32(l4))=ap
return l4
p:am= *_i64(a,uint32(l1)+20)
if am!=7809653462537629289{goto a
}
h= *_i32(a,uint32(l0-16))
if h!=0{goto w
}
*_i32(a,uint32(l4)+8)=1
return l4
m:K=int32(*_u16(a,uint32(l1)+20))
L=int32(*_u8(a,uint32(l1+22)))
if K^28261|(L^100)!=0{goto a
}
g= *_i32(a,uint32(l0-20))
if g!=0{goto x
}
*_i32(a,uint32(l4)+8)=1
return l4
o:C= *_i32(a,uint32(l1)+20)
D= *_i32(a,uint32(l1+23))
if C^1920103779|(D^1953391986)!=0{goto a
}
f= *_i32(a,uint32(l0-24))
if f!=0{goto y
}
*_i32(a,uint32(l4)+8)=1
return l4
n:u= *_i32(a,uint32(l1)+20)
v=int32(*_u8(a,uint32(l1+24)))
if u^1918989427|(v^116)!=0{goto a
}
e= *_i32(a,uint32(l0-32))
if e==0{*_i32(a,uint32(l4)+8)=1
return l4
}
w= *_i32(a,uint32(l0-28))
x=Fn11547(m,l4,w)
a=m.M
y=m.ExcPending
if y!=0{goto b
}
z= *_i32(a,uint32(l4))
A=Fn371(m,e)
a=m.M
B=m.ExcPending
if B==0{*_i32(a,uint32(z-8))=A
return l4
}
b:return 0
y:E= *_i32(a,uint32(l0-28))
F=Fn11547(m,l4,E)
a=m.M
G=m.ExcPending
if G!=0{goto b
}
H= *_i32(a,uint32(l4))
I=Fn371(m,f)
a=m.M
J=m.ExcPending
if J!=0{goto b
}
*_i32(a,uint32(H-8))=I
return l4
x:N= *_i32(a,uint32(l0-28))
O=Fn11547(m,l4,N)
a=m.M
P=m.ExcPending
if P!=0{goto b
}
Q= *_i32(a,uint32(l4))
R=Fn371(m,g)
a=m.M
S=m.ExcPending
if S!=0{goto b
}
*_i32(a,uint32(Q-8))=R
return l4
w:T= *(*int32)(unsafe.Add(a,_consts[0]))
U=Fn11547(m,l4,T)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
i= *_i32(a,uint32(l4))
W=Fn374(m,h)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
Y=1
*_u8(a,uint32(i-8))=uint8(Y)
*_i32(a,uint32(i-16))=W
return l4
u:j=3
goto v
s:k=3
goto t
}
func Fn185(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,ad,c,g,ae,h,A,B,af,ag,i,C,D,E,F,ah int32
var G,H,I,j,J,ai,d,K,L,k,aj,e,ak,al,N,O int32
var am,b,an,ao,P,ap,aq,ar,as,at,au,av,Q,l,aw,ax int32
var R,n,ay,az,aA,aB,aC,aD,aE,aF,aG,S,o,aH,aI,T int32
var p,aJ,aK,aL int32
var aM,U,V,W,aN,aO,aP,aQ,aR,aS,aT,aU,q,aV,aW,r int64
var s,aX,t,X,Y,Z,u,aY,aZ,a0,a1,a2,a3,a4,a5,a6 int64
var a7,a8,a9,v,ba,bb,w,x,bc,y,aa,ab,ac,z,bd,be int64
var bf,bg,bh,bi int64
_=ak
f=0
ad=m.G0
c=ad-32
m.G0=c
g= *_i32(a,uint32(l0)+28)
if 3<=uint32(g){goto l
}
if g==0{K=f
goto c
}
h=l0+48
A=int32(*_u8(a,uint32(l0)+56))
if A!=4{goto m
}
aM= *_i64(a,uint32(h))
*_i64(a,uint32(c)+8)=aM
i=0
d:if g!=2{d=0
goto b
}
C=int32(*_u8(a,uint32(l0)+72))
if C==3{d=1
goto b
}
D=2
if C==D{goto n
}
E=l0- -64
F=Fn11523(m,E,2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if F!=2{goto o
}
G=E
H=D
p:I=G
j=H
J=9
q:Fn11503(m,J,j,0,j,I)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
e:m.G0=c+32
return
f:O=Fn166(m)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if O==0{goto e
}
b=Fn368(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+216)=3
*_i32(a,uint32(b)+64)=O
aO= *_i64(a,uint32(c)+8)
Fn391(m,b,aO)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
P=Fn13257(m,9)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(l1)+8)=775
*_i32(a,uint32(l1))=P
if N!=0{goto r
}
Fn13263(m,P)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
a4= *_i64(a,uint32(b)+40)
Fn11565(m,l1,a4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
a5= *_i64(a,uint32(b)+32)
Fn11565(m,l1,a5)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
a6= *_i64(a,uint32(b)+24)
Fn11565(m,l1,a6)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
a7= *_i64(a,uint32(b)+16)
Fn11565(m,l1,a7)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
a8= *_i64(a,uint32(b)+8)
Fn11565(m,l1,a8-1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
a9= *_i64(a,uint32(b))
Fn11565(m,l1,a9-1900)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
v= *_i64(a,uint32(b))
ba= *_i64(a,uint32(b)+8)
bb= *_i64(a,uint32(b)+16)
w=base.I64_rem_s(v,int64(100))
x=base.I64_rem_s(v,int64(400))
if v&3==0{goto s
}
t:o=9854432
g:bc=int64(*_i32(a,uint32(o+base.I32_wrap_i64(ba)<<2)))
y=63
aa=w>>(uint(y)%64)&100+w
aH=base.I32_div_u_s(base.I32_wrap_i64(x>>(uint(y)%64)&400+x)&65535,int32(100))
ab=7
ac=base.I64_rem_s(bc+(bb+aa+int64(uint64(aa)>>2)-base.I64_extend_i32_u(aH<<1))+6,ab)
Fn11565(m,l1,ac>>(uint(y)%64)&ab+ac)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
z= *_i64(a,uint32(b))
bd= *_i64(a,uint32(b)+8)
be= *_i64(a,uint32(b)+16)
if z&3==0{goto u
}
h:p=9854176
i:bh=int64(*_i32(a,uint32(p+base.I32_wrap_i64(bd)<<2)))
Fn11565(m,l1,be+bh-1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
bi=int64(*_i32(a,uint32(b)+68))
Fn11565(m,l1,bi)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
v:Fn369(m,b)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto e
c:L=16
k=c+L
aj=m.G0
e=aj-L
m.G0=e
if k!=0{goto w
}
x:m.G0=e+16
aN= *_i64(a,uint32(c)+16)
*_i64(a,uint32(c)+8)=aN
N=K
goto f
b:if i==0{N=d
goto f
}
K=d
goto c
o:d=base.B2i32(F!=0)
goto b
n:d=0
goto b
l:Fn11502(m,0,2)
a=m.M
ae=m.ExcPending
if ae==0{I=f
j=f
J=1
goto q
}
a:return
y:af=Fn11526(m,h,c+8,1)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{G=h
H=B
goto p
}
i=0
goto d
m:B=1
if A!=B{goto y
}
*_i64(a,uint32(c)+8)=0
i=1
goto d
w: *_i64(a,uint32(e)+8)=0
ak=Fn37745(m,0,1000,e+8)
a=m.M
U= *_i64(a,uint32(e)+8)
V=1000000000
W=base.I64_div_u_s(U,V)
*_i64(a,uint32(k))=W
al=base.I32_div_u_s(base.I32_wrap_i64(U-W*V),int32(1000))
*_i64(a,uint32(k)+8)=base.I64_extend_i32_u(al)
goto x
r:aP= *_i64(a,uint32(b)+40)
Fn11550(m,l1,9116005,6,aP)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
aQ= *_i64(a,uint32(b)+32)
Fn11550(m,l1,8747107,6,aQ)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
aR= *_i64(a,uint32(b)+24)
Fn11550(m,l1,8635301,7,aR)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
aS= *_i64(a,uint32(b)+16)
Fn11550(m,l1,8424457,7,aS)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
aT= *_i64(a,uint32(b)+8)
Fn11550(m,l1,8711991,6,aT-1)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
aU= *_i64(a,uint32(b))
Fn11550(m,l1,8683834,7,aU-1900)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
q= *_i64(a,uint32(b))
aV= *_i64(a,uint32(b)+8)
aW= *_i64(a,uint32(b)+16)
r=base.I64_rem_s(q,int64(100))
s=base.I64_rem_s(q,int64(400))
if q&3==0{goto z
}
A:l=9854432
j:aX=int64(*_i32(a,uint32(l+base.I32_wrap_i64(aV)<<2)))
t=63
X=r>>(uint(t)%64)&100+r
aw=base.I32_div_u_s(base.I32_wrap_i64(s>>(uint(t)%64)&400+s)&65535,int32(100))
Y=7
Z=base.I64_rem_s(aX+(aW+X+int64(uint64(X)>>2)-base.I64_extend_i32_u(aw<<1))+6,Y)
Fn11550(m,l1,8424339,7,Z>>(uint(t)%64)&Y+Z)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
u= *_i64(a,uint32(b))
aY= *_i64(a,uint32(b)+8)
aZ= *_i64(a,uint32(b)+16)
if u&3==0{goto B
}
C:n=9854176
k:a2=int64(*_i32(a,uint32(n+base.I32_wrap_i64(aY)<<2)))
Fn11550(m,l1,8424331,7,aZ+a2-1)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
a3=int64(*_i32(a,uint32(b)+68))
Fn11550(m,l1,8465209,8,a3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
goto v
z:Q=9854368
if r!=0{l=Q
goto j
}
if s==0{l=Q
goto j
}
goto A
B:R=9854112
a0=base.I64_rem_s(u,int64(100))
if a0!=0{n=R
goto k
}
a1=base.I64_rem_s(u,int64(400))
if a1==0{n=R
goto k
}
goto C
s:S=9854368
if w!=0{o=S
goto g
}
if x==0{o=S
goto g
}
goto t
u:T=9854112
bf=base.I64_rem_s(z,int64(100))
if bf!=0{p=T
goto i
}
bg=base.I64_rem_s(z,int64(400))
if bg==0{p=T
goto i
}
goto h
goto h
}
func Fn572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,F,b,h,G,H,I,o,s,J,K,j,t,e,f,u int32
var v,L,N,k,O,P,c,Q,p,R,S,q,w,T,x,U int32
var V,y,W,X,Y,Z,aa,z,ab,A,ac,ad,ae,af,B,ag int32
var ah,ai,aj,ak,g,d,C,l,D,al,am,an,ao,r,E,ap int32
var aq,ar,as,n int32
i=0
F=m.G0
b=F-4288
m.G0=b
base.MemoryFill(m,b+4144,i,int32(144))
h=Fn19847(m)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if h==0{goto i
}
if l0==0{l=i
goto d
}
I=int32(*_u8(a,uint32(l0)+8))
if I!=7{l=i
goto d
}
o= *_i32(a,uint32(l0))
s= *_i32(a,uint32(o)+20)
if s==0{l=i
goto d
}
J= *_i32(a,uint32(o)+8)
K= *_i32(a,uint32(o)+16)
j=K
t=s
e=i
f=i
j:u=int32(*_u8(a,uint32(j+8)))
if u!=6{goto k
}
k= *_i32(a,uint32(j))
O=int32(*_u8(a,uint32(k)+4))
if O&64!=0{c=k
goto f
}
P= *_i32(a,uint32(k))
*_i32(a,uint32(k))=P+1
c=k
f:Q= *_i32(a,uint32(c)+16)
p=0
R=Fn493(m,c+20,Q,b+48,l1,p,1,p,p)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
q= *_i32(a,uint32(c)+4)
w=q&64
if R==0{goto l
}
if w!=0{goto e
}
V= *_i32(a,uint32(c))
y=V-1
*_i32(a,uint32(c))=y
if y!=0{goto e
}
if q&128!=0{goto m
}
Fn11415(m,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
e:X=Fn14104(m,b+48,b+4144)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X== -1{goto n
}
aa=int32(*_u8(a,uint32(b)+uint32(_consts[1])))
if aa&128!=0{goto o
}
B=Fn19854(m,h,27911104)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if B!=0{goto p
}
q:Fn492(m)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+16)=b+48
Fn10898(m,0,2,8611270,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
g=e
d=f
b:C=t-1
if C!=0{j=j+(32-J<<2&16)
t=C
e=g
f=d
goto j
}
if g!=0{r=d
goto g
}
l=d
d:D=Fn19854(m,h,27911152)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if D!=0{goto r
}
s:Fn492(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
r=l
g:if r!=0{n=h
goto c
}
E=Fn19854(m,h,27911104)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if E!=0{goto t
}
h:Fn492(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
n=h
c:m.G0=b+4288
return n
a:return 0
i:Fn492(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
n=0
goto c
k:if u==0{g=e
d=f
goto b
}
v=Fn13649(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if v!=0{c=v
goto f
}
Fn19852(m,h)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n=0
goto c
l:if w!=0{g=e
d=f
goto b
}
T= *_i32(a,uint32(c))
x=T-1
*_i32(a,uint32(c))=x
if x!=0{g=e
d=f
goto b
}
if q&128!=0{goto u
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
g=e
d=f
goto b
u:Fn38023(m,c)
a=m.M
g=e
d=f
goto b
m:Fn38023(m,c)
a=m.M
goto e
n: *_i32(a,uint32(b))=b+48
Fn10898(m,0,2,8611574,b)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
g=e
d=f
goto b
o:z=Fn19854(m,h,27911152)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if z!=0{goto v
}
w:Fn492(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(b)+32)=b+48
Fn10898(m,0,2,8618143,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
g=e
d=f
goto b
x:g=e+1
d=f
goto b
v:A=1
ac=Fn19846(m,z,A,b+48,A)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac!=0{goto x
}
goto w
y:g=e
d=f+1
goto b
p:ah=Fn19846(m,B,2,b+48,1)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto y
}
goto q
r:am=Fn19846(m,D,1,0,3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am!=0{r=l
goto g
}
goto s
t:aq=Fn19846(m,E,2,0,3)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
if aq!=0{n=h
goto c
}
goto h
goto h
}
func Fn950(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var e,v,b,f,w,g,x,h,y,z,j,A,B,C,D,E int32
var k,F,G,H,I,J,l,n,K,L,N,O,P,Q,R,S int32
var T,c,U,V,W,X,Y,i,o,Z,aa,ab,ac,ad,ae,af int32
var ag,d,p,ah int32
var q,r,s,t,u,ai,aj int64
e=0
q=0
v=m.G0
b=v-144
m.G0=b
*_i64(a,uint32(b)+12)=q
*_u16(a,uint32(b)+8)=uint16(e)
*_i32(a,uint32(b)+4)=e
*_i32(a,uint32(b))=l1
*_i64(a,uint32(b)+20)=q
f=int32(*_u8(a,uint32(l3)+8))
if l1==e{goto g
}
if 1<uint32((f-7)&255){goto d
}
h:A=1
*_u8(a,uint32(b)+9)=uint8(A)
d:B= *_i32(a,uint32(b)+4)
C= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+4)=B+(C+116)&-8
D=Fn951(m,b,l3)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D!=0{goto e
}
k=int32(*_u8(a,uint32(b)+8))
F=int32(*_u8(a,uint32(b)+9))
if F==0{goto i
}
if k&1!=0{goto j
}
k:l=b+12
n= *_i32(a,uint32(b)+12)
if n!=0{goto l
}
m:r=0
*_i64(a,uint32(l))=r
*_i64(a,uint32(l)+8)=r
*_i32(a,uint32(b))=l1
L=256
*_u16(a,uint32(b)+8)=uint16(L)
N= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(b)+4)=(N+116)& -8
O=Fn951(m,b,l3)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O!=0{goto e
}
Q=int32(*_u8(a,uint32(b)+8))
if Q!=1{goto b
}
Fn13313(m,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
Fn13313(m,b+88)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=0
c:p= *_i32(a,uint32(b)+12)
if p!=0{goto n
}
f:m.G0=b+144
return d
g:if f&255==7{goto o
}
j=f
p:if j&255==8{goto h
}
goto d
o:w=1
*_u8(a,uint32(b)+8)=uint8(w)
g=0
Fn13253(m,b+32,g,g,g)
a=m.M
x=m.ExcPending
if x!=0{goto a
}
h=0
Fn13253(m,b+88,h,h,h)
a=m.M
y=m.ExcPending
if y==0{z=int32(*_u8(a,uint32(l3)+8))
j=z
goto p
}
a:return 0
b:d=0
goto c
e:T= *_i32(a,uint32(b)+4)
c=Fn923(m,l0,T,546)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+24)=c
if c==0{goto q
}
Y= *_i32(a,uint32(l2)+16)
*_i64(a,uint32(c)+88)=575525617665
i= *_i32(a,uint32(l2)+16)
*_i32(a,uint32(c)+104)=i
*_i32(a,uint32(b)+24)=c+(Y+116)&-8
o=c+108
if i!=0{goto r
}
s:Z= *_i32(a,uint32(l2)+16)
aa=0
*_u8(a,uint32(o+Z))=uint8(aa)
s= *_i64(a,uint32(l2)+8)
if s==0{goto t
}
u=s
u: *_i64(a,uint32(c)+96)=u
ai= *_i64(a,uint32(l3))
ac= *_i32(a,uint32(l3)+8)
*_i32(a,uint32(c)+80)=ac
*_i64(a,uint32(c)+72)=ai
Fn953(m,b,c+72)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
aj=int64(*_u32(a,uint32(b)+4))
*_i64(a,uint32(c)+64)=aj
ae=int32(*_u8(a,uint32(b)+8))
if ae!=1{d=c
goto c
}
Fn13313(m,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn13313(m,b+88)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=c
goto c
i:if k&1==0{goto b
}
Fn13313(m,b+32)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn13313(m,b+88)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
goto b
j:Fn13313(m,b+32)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn13313(m,b+88)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto k
l:Fn11415(m,n)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto m
q:V=int32(*_u8(a,uint32(b)+8))
if V!=1{goto b
}
Fn13313(m,b+32)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
Fn13313(m,b+88)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
d=0
goto c
r:base.MemoryCopy(m,o,l2+20,i)
goto s
t:ab= *_i32(a,uint32(l2)+16)
t=Fn13773(m,l2+20,ab)
a=m.M
*_i64(a,uint32(l2)+8)=t
u=t
goto u
n:Fn11415(m,p)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
goto f
goto f
}
func Fn960(m*base.Module)int32{a:=m.M
var r,X,b,s,Y,Z,d,aa,l,ab,t,ac,ad,ae,u,af int32
var v,w,x,ag,ah,y,ai,aj,ak,z,al,A,e,c,am,f int32
var g,B,n,an,ao,ap,C,aq,D,E,ar,F,o,G,H,I int32
var J,p,as,h,K,q,at,au,av,L,aw,N,O,i,P,Q int32
var j,ax,ay,az,R,aA,S,T,aB,U,aC,aD int32
var aE,aF,aG,aH,aI,aJ,aK,aL,k,V,W int64
_,_,_,_,_,_=Y,ad,aj,ao,au,ay
r=0
X=m.G0
b=X-48
m.G0=b
*_i64(a,uint32(b)+8)=0
s=19
Y=Fn13743(m,b+8,s,r)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
d= *_i32(a,uint32(b)+8)
aa= *_i32(a,uint32(d)+16)
l=d+aa
aE= *(*int64)(unsafe.Add(a,_consts[2]))
*_i64(a,uint32(l)+20)=aE
*_i32(a,uint32(d)+16)=19
aF= *(*int64)(unsafe.Add(a,_consts[3]))
*_i64(a,uint32(l)+28)=aF
ab= *(*int32)(unsafe.Add(a,_consts[4]))
*_i32(a,uint32(l)+35)=ab
t=22
ac= *_i32(a,uint32(b)+12)
if uint32(ac)<=uint32(t){goto b
}
v=d
w=s
c:x=w+v
ag=48
*_u8(a,uint32(x)+22)=uint8(ag)
ah=12849
*_u16(a,uint32(x)+20)=uint16(ah)
y= *_i32(a,uint32(b)+8)
*_i32(a,uint32(y)+16)=22
ai= *_i32(a,uint32(b)+12)
if uint32(ai)<=64{goto d
}
A=t
e=y
e: *_i32(a,uint32(e)+16)=64
c=A+e
am=int32(*(*uint16)(unsafe.Add(a,_consts[5])))
*_u16(a,uint32(c)+60)=uint16(am)
aG= *(*int64)(unsafe.Add(a,_consts[6]))
*_i64(a,uint32(c)+52)=aG
aH= *(*int64)(unsafe.Add(a,_consts[7]))
*_i64(a,uint32(c)+44)=aH
aI= *(*int64)(unsafe.Add(a,_consts[8]))
*_i64(a,uint32(c)+36)=aI
aJ= *(*int64)(unsafe.Add(a,_consts[9]))
*_i64(a,uint32(c)+28)=aJ
aK= *(*int64)(unsafe.Add(a,_consts[10]))
*_i64(a,uint32(c)+20)=aK
f=e
g=r
f:if g!=0{goto g
}
o=f
h:G=0
*_u8(a,uint32(b)+47)=uint8(G)
aL= *_i64(a,uint32(g<<3)+uint32(_consts[11]))
H=G
I=b+47
k=aL
i:J=1
p=I-J
V=10
W=base.I64_div_u_s(k,V)
as=base.I32_wrap_i64(k-W*V)|48
*_u8(a,uint32(p))=uint8(as)
h=H+J
if 9<uint64(k){H=h
I=p
k=W
goto i
}
K= *_i32(a,uint32(o)+16)
q=K+h
at= *_i32(a,uint32(b)+12)
if uint32(at)<=uint32(q){goto j
}
N=o
O=K
k:if h!=0{goto l
}
m:i= *_i32(a,uint32(b)+8)
*_i32(a,uint32(i)+16)=q
P=g+1
if P!=9{f=i
g=P
goto f
}
Q= *_i32(a,uint32(i)+16)
j=Q+1
ax= *_i32(a,uint32(b)+12)
if uint32(ax)<=uint32(j){goto n
}
S=i
T=Q
o:aB=125
*_u8(a,uint32(T+S)+20)=uint8(aB)
U= *_i32(a,uint32(b)+8)
*_i32(a,uint32(U)+16)=j
aC=0
*_u8(a,uint32(j+U)+20)=uint8(aC)
aD= *_i32(a,uint32(b)+8)
m.G0=b+48
return aD
a:return 0
b:ad=Fn13743(m,b+8,22,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
u= *_i32(a,uint32(b)+8)
af= *_i32(a,uint32(u)+16)
v=u
w=af
goto c
d:aj=Fn13743(m,b+8,64,0)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
z= *_i32(a,uint32(b)+8)
al= *_i32(a,uint32(z)+16)
A=al
e=z
goto e
g:B= *_i32(a,uint32(f)+16)
n=B+2
an= *_i32(a,uint32(b)+12)
if uint32(an)<=uint32(n){goto p
}
D=f
E=B
q:ar=8236
*_u16(a,uint32(E+D)+20)=uint16(ar)
F= *_i32(a,uint32(b)+8)
*_i32(a,uint32(F)+16)=n
o=F
goto h
p:ao=Fn13743(m,b+8,n,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
C= *_i32(a,uint32(b)+8)
aq= *_i32(a,uint32(C)+16)
D=C
E=aq
goto q
j:au=Fn13743(m,b+8,q,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
L= *_i32(a,uint32(b)+8)
aw= *_i32(a,uint32(L)+16)
N=L
O=aw
goto k
l:base.MemoryCopy(m,N+O+20,p,h)
goto m
n:ay=Fn13743(m,b+8,j,0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
R= *_i32(a,uint32(b)+8)
aA= *_i32(a,uint32(R)+16)
S=R
T=aA
goto o
}
func Fn1001(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,Z,b,s,aa,g,ab,ac,t,u,ad,h,i,ae,af,v int32
var w,ag,j,k,x,y,ah,z,ai,aj,ak,l,n,al,A,am int32
var B,an,ao,ap,C,aq,D,ar,as,at,d,au,av,E,aw,o int32
var F,G,H,ax,I,ay,az,aA,aB,aC,J,aD,aE,aF,aG,aH int32
var aI,aJ,aK,K,L,N,O,P,Q,R,S,T,aL int32
var U,aM,p,e,q,V,W,X,r,Y,f int64
c=0
Z=m.G0
b=Z-304
m.G0=b
*_i32(a,uint32(b)+292)=c
*_i32(a,uint32(b)+288)=c
s= *_i32(a,uint32(l0)+28)
if s&-2!=2{goto j
}
g=l0+48
ab=int32(*_u8(a,uint32(l0)+56))
if ab==6{goto k
}
t=1
u=Fn11520(m,g,t)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if u==0{K=g
L=t
goto c
}
h=u
l:i=l0- -64
ae=int32(*_u8(a,uint32(l0)+72))
if ae==6{goto m
}
v=2
w=Fn11520(m,i,v)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if w==0{K=i
L=v
goto c
}
j=w
n:if s!=2{goto o
}
p:ah= *(*int32)(unsafe.Add(a,_consts[12]))
l=ah
q: *(*int32)(unsafe.Add(a,_consts[13]))=b+16
n= *(*int32)(unsafe.Add(a,_consts[14]))
*_i32(a,uint32(b+284))=n
al= *_i32(a,uint32(n)+12)
*_i32(a,uint32(n)+12)=al+1
A=h+20
am= *_i32(a,uint32(h)+16)
B=0
an=Fn1060(m,b+292,A,A+am,B,B,1)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an==0{goto r
}
C=j+20
aq= *_i32(a,uint32(j)+16)
D=0
ar=Fn1060(m,b+288,C,C+aq,D,D,1)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{goto s
}
d= *_i32(a,uint32(b)+288)
au= *_i32(a,uint32(d)+4)
if au!=0{goto t
}
e=0
E= *_i32(a,uint32(d))
if E!=0{goto u
}
r=e
v:ax= *_i32(a,uint32(d)+16)
if ax!=0{goto w
}
Y=r
x:f=Y
d:if f!=0{goto e
}
I= *_i32(a,uint32(b)+288)
ay= *_i32(a,uint32(I))
if uint32(ay)<=1{goto y
}
z:Fn11511(m,2,8959646,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:Fn1045(m,b+292)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
Fn1045(m,b+288)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
Fn1045(m,b+284)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*(*int64)(unsafe.Add(a,_consts[13]))=0
f:m.G0=b+304
return
g:Fn11503(m,T,S,0,R,Q)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
goto f
j:Fn11502(m,2,3)
a=m.M
aa=m.ExcPending
if aa==0{Q=c
R=0
S=c
T=1
goto g
}
a:return
h:Q=N
R=O
S=P
T=9
goto g
c:N=K
O=4
P=L
goto h
k:ac= *_i32(a,uint32(g))
h=ac
goto l
m:af= *_i32(a,uint32(i))
j=af
goto n
i:if 2147483648<=uint64(p){goto A
}
l=base.I32_wrap_i64(p)
goto q
B:aM= *_i64(a,uint32(b)+296)
p=aM
goto i
C:U= *_i64(a,uint32(k))
*_i64(a,uint32(b)+296)=U
p=U
goto i
D:z=3
ai=Fn11526(m,k,b+296,z)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto B
}
N=k
O=y
P=z
goto h
o:k=l0+80
x=int32(*_u8(a,uint32(l0)+88))
if x==4{goto C
}
y=1
if x!=y{goto D
}
*_i64(a,uint32(b)+296)=0
goto p
A: *_i32(a,uint32(b))=2147483647
Fn11511(m,3,9102204,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto f
r:Fn11511(m,1,9057686,0)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
s:Fn11511(m,2,9057686,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
t:Fn11511(m,2,8471996,0)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
goto b
e:aC= *_i32(a,uint32(b)+292)
J=Fn1052(m,aC,f,b+284,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if J!=0{goto E
}
aF= *_i32(a,uint32(b)+284)
aG=Fn1051(m,aF,l)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=aG
goto b
u:aw= *_i32(a,uint32(d)+8)
q=e
o=aw
F=E
F:if 922337203685477580<q{f=e
goto d
}
V=q*10
W=int64(*_i8(a,uint32(o)))
if W^9223372036854775807<V{f=e
goto d
}
G=1
X=V+W
H=F-G
if H!=0{q=X
o=o+G
F=H
goto F
}
r=X
goto v
w:Y=0-r
goto x
y:az= *_i32(a,uint32(I)+8)
aA=int32(*_u8(a,uint32(az)))
if aA==0{goto e
}
goto z
E:Fn1002(m,J,2)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto b
goto b
}
func Fn1493(m*base.Module,l0 int32,l1 int32){a:=m.M
var ai,n,aj,K,ak,o,al,p,c,am,w,q,an,L,ao,x int32
var y,N,O,P,r,Q,s,R,ap,z,A,S,aq,ar,as,B int32
var at,au,av,T,aw,ax,C,D,t,U,ay,az,aA,b,aB,E int32
var V,aC,f,W,g,X,aD,i,F,G,Y,aE,aF,Z,aG,d int32
var aa,H,ab,I,J,ac,aH,ad,u,ae,aI,aJ,aK,aL,aM,af int32
var aN,v,aO,aP,ag,aQ,j,k,l,e,aR,ah,aS,aT,aU,aV int32
var aW,aX,aY,aZ,a0,a1,a2,h,a3 int32
_,_,_=aT,aX,a0
ai=m.G0
n=ai-16
m.G0=n
aj= *_i32(a,uint32(l0)+28)
if aj!=2{goto l
}
p=l0+48
c= *(*int32)(unsafe.Add(a,_consts[15]))
am=int32(*_u8(a,uint32(l0)+56))
if am==8{goto m
}
B=c
n:if B==0{goto o
}
au= *_i32(a,uint32(B)+4)
Fn11503(m,3,1,au+20,0,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
b:m.G0=n+16
return
l:K=2
Fn11502(m,K,K)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
o=0
Fn11503(m,1,o,o,o,o)
a=m.M
al=m.ExcPending
if al==0{goto b
}
a:return
g:D= *_i32(a,uint32(l0)+16)
t=D-16
U= *_i32(a,uint32(t))
if U==0{goto p
}
b= *_i32(a,uint32(U))
if S&-2==2{goto q
}
E= *_i32(a,uint32(b)+20)
if E==0{goto h
}
V= *_i32(a,uint32(E)+4)
switch V-9{case 0,4:goto h
default:f=E
W=V
}
r:if W!=1{goto i
}
g=0
X= *_i32(a,uint32(f)+32)
if X==g{d=g
goto c
}
aD= *_i32(a,uint32(X)+4)
if aD!=13{d=g
goto c
}
i= *_i32(a,uint32(f)+36)
if i==0{d=g
goto c
}
F= *_i32(a,uint32(i)+16)
G= *(*int32)(unsafe.Add(a,_consts[16]))
if F==G{goto s
}
if F&1!=0{goto t
}
Y=F
u:if Y!=0{d=g
goto c
}
aE= *_i32(a,uint32(i)+8)
aF=Fn15581(m,aE,G)
a=m.M
if aF==0{d=g
goto c
}
Z=1
aG= *_i32(a,uint32(i)+16)
if aG!=0{d=Z
goto c
}
*_i32(a,uint32(i)+16)=G
d=Z
c:aa=d
v:if aa!=0{goto w
}
x:ae=Fn1559(m,t,f,C)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if ae==0{goto b
}
j=f
k=ae
l=0
y:e= *_i32(a,uint32(D-12))
if e==0{goto j
}
aR= *_i32(a,uint32(e)+8)
ah=aR+1
if ah==0{goto j
}
*_i32(a,uint32(e)+8)=ah
j:switch S-2{case 0:goto z
case 1:goto A
case 2:goto B
default:}
aS= *_i32(a,uint32(b)+20)
aT=Fn1717(m,e,k,aS,b)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
if l!=0{h=j
goto d
}
goto b
C:T=Fn11520(m,A,2)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
if T!=0{C=T
goto g
}
Fn11503(m,9,2,0,4,A)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto b
m:w= *_i32(a,uint32(p))
if c==0{z=w
goto k
}
q= *_i32(a,uint32(w)+16)
if q==c{z=w
goto k
}
an=int32(*_u8(a,uint32(c)+16))
if an&1!=0{goto D
}
P=q
E:r= *_i32(a,uint32(P)+8)
Q=base.B2i32(r==c)
if r==c{s=Q
goto e
}
if r!=0{P=r
goto E
}
s=Q
e:R=s
F:if R==0{goto G
}
ap= *_i32(a,uint32(p))
z=ap
k:A=l0- -64
S= *_i32(a,uint32(z-8))
aq=int32(*_u8(a,uint32(l0)+72))
if aq!=6{goto C
}
ar= *_i32(a,uint32(A))
C=ar
goto g
G:as= *(*int32)(unsafe.Add(a,_consts[15]))
B=as
goto n
D:L= *_i32(a,uint32(q)+312)
if L==0{goto H
}
ao= *_i32(a,uint32(q)+328)
x=ao
y=L-1
I:N= *_i32(a,uint32(x))
O=base.B2i32(N==c)
if N==c{s=O
goto e
}
if y!=0{x=x+4
y=y-1
goto I
}
s=O
goto e
H:R=0
goto F
o:Fn11503(m,9,1,0,18,p)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
goto b
p:ay= *_i32(a,uint32(D)+16)
az= *_i32(a,uint32(ay)+4)
*_i32(a,uint32(n))=az
Fn13876(m,0,9202913,n)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto b
q:aB= *_i32(a,uint32(b)+4)
f=b
W=aB
goto r
h:Fn1428(m,7,1)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto b
d:Fn15359(m,h)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
goto b
i:aJ= *_i32(a,uint32(t)+4)
aK= *_i32(a,uint32(aJ)+12)
aL=Fn1570(m,aK+8)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
af=0
aN= *_i32(a,uint32(b)+32)
v=Fn15378(m,aN,aL,8419902,af)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
if v==0{goto J
}
ag=Fn1559(m,t,v,C)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
if ag==0{goto K
}
j=v
k=ag
l=1
goto y
s:aa=1
goto v
t:Y=0
goto u
w:H= *_i32(a,uint32(f)+8)
ab=8792282
if H==ab{goto L
}
if H==0{goto M
}
I=H
J=ab
N:ac=int32(*_u8(a,uint32(I)))
aH=int32(*_u8(a,uint32(J)))
if ac!=aH{goto O
}
ad=1
if ac!=0{I=I+ad
J=J+ad
goto N
}
u=1
f:if u!=0{goto i
}
goto x
L:u=1
goto f
M:u=0
goto f
O:u=0
goto f
J:Fn1428(m,11,1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
h=af
goto d
K:h=v
goto d
A:Fn1719(m,e,k,b)
a=m.M
a2=m.ExcPending
if a2!=0{goto a
}
if l==0{goto b
}
h=j
goto d
z:aZ= *_i32(a,uint32(b)+12)
a0=Fn1717(m,e,k,b,aZ)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
if l!=0{h=j
goto d
}
goto b
B:aV= *_i32(a,uint32(b)+20)
aW= *_i32(a,uint32(b)+24)
aX=Fn1717(m,e,k,aV,aW)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
if l!=0{h=j
goto d
}
goto b
goto b
}
func Fn2134(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,t,u,v,w,x,y,g,z,A,B,C,D,E int64
var h,F,G,H,I,J,K,i int64
var L,b,N,O,P,j,Q,R,S,T,U,V,W,X,Y,k int32
var l,n,o,Z,p,aa,q,ab,r,ac,s,ad,ae,d int32
_,_,_,_,_,_,_=O,P,Q,R,S,U,V
c=0
L=m.G0
b=L+ -64
m.G0=b
N=27975224
e= *(*int64)(unsafe.Add(a,_consts[17]))
*(*int64)(unsafe.Add(a,_consts[17]))=c
O=27975232
f= *(*int64)(unsafe.Add(a,_consts[18]))
*(*int64)(unsafe.Add(a,_consts[18]))=c
P=27975240
j= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=0
Q=27975200
t= *(*int64)(unsafe.Add(a,_consts[20]))
*(*int64)(unsafe.Add(a,_consts[20]))=c
R=27975208
u= *(*int64)(unsafe.Add(a,_consts[21]))
*(*int64)(unsafe.Add(a,_consts[21]))=c
S=27975216
v= *(*int64)(unsafe.Add(a,_consts[22]))
*(*int64)(unsafe.Add(a,_consts[22]))=c
T=27975176
w= *(*int64)(unsafe.Add(a,_consts[23]))
*(*int64)(unsafe.Add(a,_consts[23]))=c
U=27975184
x= *(*int64)(unsafe.Add(a,_consts[24]))
*(*int64)(unsafe.Add(a,_consts[24]))=c
V=27975192
y= *(*int64)(unsafe.Add(a,_consts[25]))
*(*int64)(unsafe.Add(a,_consts[25]))=c
*_i64(a,uint32(b)+56)=v
*_i64(a,uint32(b)+48)=u
*_i64(a,uint32(b)+40)=t
*_i64(a,uint32(b)+32)=y
*_i64(a,uint32(b)+24)=x
*_i64(a,uint32(b)+16)=w
W= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=T
*_i32(a,uint32(b)+4)=N
X=Fn11538(m,W,9600970,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!= -1{goto d
}
e:m.G0=b- -64
return
a:return
d:g=32
k=base.I32_wrap_i64(int64(uint64(f)>>(uint(g)%64)))
l=base.I32_wrap_i64(int64(uint64(e)>>(uint(g)%64)))
n=base.I32_wrap_i64(f)
o=base.I32_wrap_i64(e)
Z= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(Z-8))
aa= *(*int32)(unsafe.Add(a,_consts[23]))
if aa!=0{goto f
}
r=Fn1960(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
F= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[22]))=F
G= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[21]))=G
H= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[20]))=H
I= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[25]))=I
J= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[24]))=J
K= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[23]))=K
*(*int32)(unsafe.Add(a,_consts[19]))=j
i=32
*(*int64)(unsafe.Add(a,_consts[17]))=base.I64_extend_i32_u(o)|base.I64_extend_i32_u(l)<<(uint(i)%64)
*(*int64)(unsafe.Add(a,_consts[18]))=base.I64_extend_i32_u(n)|base.I64_extend_i32_u(k)<<(uint(i)%64)
if r!=0{s=r
goto b
}
d=1
c: *_i32(a,uint32(l1)+8)=d
goto e
b:ad=Fn2014(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1))=ad
d=776
goto c
f:q=Fn1959(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[22]))=z
A= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[21]))=A
B= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[20]))=B
C= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[25]))=C
D= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[24]))=D
E= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[23]))=E
*(*int32)(unsafe.Add(a,_consts[19]))=j
h=32
*(*int64)(unsafe.Add(a,_consts[17]))=base.I64_extend_i32_u(o)|base.I64_extend_i32_u(l)<<(uint(h)%64)
*(*int64)(unsafe.Add(a,_consts[18]))=base.I64_extend_i32_u(n)|base.I64_extend_i32_u(k)<<(uint(h)%64)
if q!=0{s=q
goto b
}
d=1
goto c
}
func Fn2138(m*base.Module,l0 int32,l1 int32){a:=m.M
var x,b,o,y,z,A,p,B,C,i,D,d,j,E,e,F int32
var k,G,q,r,f,H,I,J,K,L,N,O,P,Q,R,s int32
var g,S,T,U,V,t,W,l,X,n,Y,u,v,h,Z,aa int32
var ab,ac,w,ad,ae int32
var c,af,ag,ah,ai,aj,ak,al,am int64
x=m.G0
b=x-160
m.G0=b
o= *_i32(a,uint32(l0)+28)
if o!=0{goto h
}
U= *_i32(a,uint32(l0)+16)
V= *_i32(a,uint32(U-8))
t=Fn1938(m)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
l=Fn11470(m,1,4)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
*_i32(a,uint32(l))=t
n= *_i32(a,uint32(V))
Y= *_i32(a,uint32(n)+12)
if Y==0{goto d
}
u= *_i32(a,uint32(n)+8)
if u==0{goto d
}
v= *_i32(a,uint32(n))
h=v
i:Z=int32(*_u8(a,uint32(h+8)))
if Z==0{goto e
}
aa=Fn13668(m,h)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if aa==0{goto e
}
Fn1955(m,t,h,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
e:w=h+32
if uint32(w)<uint32(v+u<<5){h=w
goto i
}
d:if l!=0{goto j
}
*_i32(a,uint32(l1)+8)=1
b:m.G0=b+160
return
h:c=0
*_i64(a,uint32(b)+152)=c
*_i64(a,uint32(b)+144)=c
*_i64(a,uint32(b)+136)=c
*_i64(a,uint32(b)+128)=c
*_i64(a,uint32(b)+120)=c
*_i64(a,uint32(b)+112)=c
*_i32(a,uint32(b)+104)=0
*_i64(a,uint32(b)+96)=c
*_i64(a,uint32(b)+88)=c
*_i32(a,uint32(b)+80)=b+112
*_i32(a,uint32(b)+84)=b+88
y=Fn11538(m,o,8869253,b+80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
A= *_i32(a,uint32(l0)+16)
p=8
B= *_i32(a,uint32(A-p))
af= *_i64(a,uint32(b)+152)
*_i64(a,uint32(b)+72)=af
ag= *_i64(a,uint32(b)+144)
*_i64(a,uint32(b)+64)=ag
ah= *_i64(a,uint32(b)+136)
*_i64(a,uint32(b)+56)=ah
ai= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+48)=ai
aj= *_i64(a,uint32(b)+120)
*_i64(a,uint32(b)+40)=aj
ak= *_i64(a,uint32(b)+112)
*_i64(a,uint32(b)+32)=ak
al= *_i64(a,uint32(b)+88)
*_i64(a,uint32(b)+8)=al
am= *_i64(a,uint32(b)+96)
*_i64(a,uint32(b)+16)=am
C= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+24)=C
i=b+32
D=m.G0
d=D-16
m.G0=d
j=Fn1938(m)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
e=Fn11470(m,1,4)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
*_i32(a,uint32(e))=j
k= *_i32(a,uint32(B))
G= *_i32(a,uint32(k)+12)
if G==0{g=e
goto c
}
q= *_i32(a,uint32(k)+8)
if q==0{g=e
goto c
}
r= *_i32(a,uint32(k))
f=r
k:H=int32(*_u8(a,uint32(f+8)))
if H!=0{goto l
}
m:s=f+32
if uint32(s)<uint32(r+q<<5){f=s
goto k
}
g=e
c:m.G0=d+16
if g==0{goto n
}
S=Fn2014(m,g)
a=m.M
T=m.ExcPending
if T==0{*_i32(a,uint32(l1))=S
*_i32(a,uint32(l1)+8)=776
goto b
}
a:return
l: *_i32(a,uint32(i)+28)=f
*_i32(a,uint32(i)+36)=1
*_i32(a,uint32(i)+24)=d
I=Fn12021(m,i,b+p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I== -1{goto f
}
K=int32(*_u8(a,uint32(d)+8))
switch K{case 0:goto f
default:case 2:goto g
}
O=Fn13668(m,d)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{goto g
}
Fn1955(m,j,f,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
g:Fn13803(m,d)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
goto m
f:Fn1941(m,j)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
Fn11415(m,e)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
g=0
goto c
n: *_i32(a,uint32(l1)+8)=1
goto b
j:ad=Fn2014(m,l)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=ad
goto b
}
func Fn2156(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,e,f,t,u,v,w,x,y,g,z,A,B,C,D,E int64
var h,F,G,H,I,J,K,i int64
var L,b,N,O,P,j,Q,R,S,T,U,V,W,X,Y,k int32
var l,n,o,Z,p,aa,q,ab,r,ac,s,ad,ae,d int32
_,_,_,_,_,_,_=O,P,Q,R,S,U,V
c=0
L=m.G0
b=L+ -64
m.G0=b
N=27975224
e= *(*int64)(unsafe.Add(a,_consts[17]))
*(*int64)(unsafe.Add(a,_consts[17]))=c
O=27975232
f= *(*int64)(unsafe.Add(a,_consts[18]))
*(*int64)(unsafe.Add(a,_consts[18]))=c
P=27975240
j= *(*int32)(unsafe.Add(a,_consts[19]))
*(*int32)(unsafe.Add(a,_consts[19]))=0
Q=27975200
t= *(*int64)(unsafe.Add(a,_consts[20]))
*(*int64)(unsafe.Add(a,_consts[20]))=c
R=27975208
u= *(*int64)(unsafe.Add(a,_consts[21]))
*(*int64)(unsafe.Add(a,_consts[21]))=c
S=27975216
v= *(*int64)(unsafe.Add(a,_consts[22]))
*(*int64)(unsafe.Add(a,_consts[22]))=c
T=27975176
w= *(*int64)(unsafe.Add(a,_consts[23]))
*(*int64)(unsafe.Add(a,_consts[23]))=c
U=27975184
x= *(*int64)(unsafe.Add(a,_consts[24]))
*(*int64)(unsafe.Add(a,_consts[24]))=c
V=27975192
y= *(*int64)(unsafe.Add(a,_consts[25]))
*(*int64)(unsafe.Add(a,_consts[25]))=c
*_i64(a,uint32(b)+56)=v
*_i64(a,uint32(b)+48)=u
*_i64(a,uint32(b)+40)=t
*_i64(a,uint32(b)+32)=y
*_i64(a,uint32(b)+24)=x
*_i64(a,uint32(b)+16)=w
W= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b))=T
*_i32(a,uint32(b)+4)=N
X=Fn11538(m,W,9600970,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!= -1{goto d
}
e:m.G0=b- -64
return
a:return
d:g=32
k=base.I32_wrap_i64(int64(uint64(f)>>(uint(g)%64)))
l=base.I32_wrap_i64(int64(uint64(e)>>(uint(g)%64)))
n=base.I32_wrap_i64(f)
o=base.I32_wrap_i64(e)
Z= *_i32(a,uint32(l0)+16)
p= *_i32(a,uint32(Z-8))
aa= *(*int32)(unsafe.Add(a,_consts[23]))
if aa!=0{goto f
}
r=Fn1960(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
F= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[22]))=F
G= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[21]))=G
H= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[20]))=H
I= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[25]))=I
J= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[24]))=J
K= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[23]))=K
*(*int32)(unsafe.Add(a,_consts[19]))=j
i=32
*(*int64)(unsafe.Add(a,_consts[17]))=base.I64_extend_i32_u(o)|base.I64_extend_i32_u(l)<<(uint(i)%64)
*(*int64)(unsafe.Add(a,_consts[18]))=base.I64_extend_i32_u(n)|base.I64_extend_i32_u(k)<<(uint(i)%64)
if r!=0{s=r
goto b
}
d=1
c: *_i32(a,uint32(l1)+8)=d
goto e
b:ad=Fn1997(m,s)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
*_i32(a,uint32(l1))=ad
d=776
goto c
f:q=Fn1959(m,p)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
z= *_i64(a,uint32(b)+56)
*(*int64)(unsafe.Add(a,_consts[22]))=z
A= *_i64(a,uint32(b)+48)
*(*int64)(unsafe.Add(a,_consts[21]))=A
B= *_i64(a,uint32(b)+40)
*(*int64)(unsafe.Add(a,_consts[20]))=B
C= *_i64(a,uint32(b)+32)
*(*int64)(unsafe.Add(a,_consts[25]))=C
D= *_i64(a,uint32(b)+24)
*(*int64)(unsafe.Add(a,_consts[24]))=D
E= *_i64(a,uint32(b)+16)
*(*int64)(unsafe.Add(a,_consts[23]))=E
*(*int32)(unsafe.Add(a,_consts[19]))=j
h=32
*(*int64)(unsafe.Add(a,_consts[17]))=base.I64_extend_i32_u(o)|base.I64_extend_i32_u(l)<<(uint(h)%64)
*(*int64)(unsafe.Add(a,_consts[18]))=base.I64_extend_i32_u(n)|base.I64_extend_i32_u(k)<<(uint(h)%64)
if q!=0{s=q
goto b
}
d=1
goto c
}
func Fn2401(m*base.Module,l0 int32,l1 int32){a:=m.M
var f,d,c,t,u,v,w,x,y,b,z,A,B,C,D,E int32
var F,G,H,I,J,g,h,i,j,K,L,N,k,l,n,O int32
var P,Q,R,o,p,q,S,T,U,r,s,e,V,W int32
_=A
f=0
d=m.G0
c=d+ -64
m.G0=c
t= *_i32(a,uint32(l0)+28)
u= *(*int32)(unsafe.Add(a,_consts[26]))
*_i32(a,uint32(c)+20)=u
*_i32(a,uint32(d+-32))=d+ -12
*_i32(a,uint32(d+-28))=d+ -20
*_i32(a,uint32(c)+16)=d+ -4
*_i32(a,uint32(c)+24)=d+ -8
*_i32(a,uint32(c)+28)=d+ -16
v=Fn11538(m,t,8549569,d+-48)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
if v== -1{goto c
}
x= *_i32(a,uint32(c)+60)
y= *_i32(a,uint32(x))
b= *_i32(a,uint32(y-8))
if b==0{goto g
}
C= *_i32(a,uint32(c)+56)
D= *_i32(a,uint32(c)+48)
E= *_i32(a,uint32(c)+52)
F= *_i32(a,uint32(c)+44)
if b==0{e=f
goto b
}
G=Fn2415(m,b,9229758,4,C,D)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if G==0{e=f
goto b
}
*_i32(a,uint32(b)+144)=0
I=Fn2408(m,b)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if I==0{e=f
goto b
}
g=b+148
h:h=int32(*_u8(a,uint32(g)))
if 9<uint32((h-48)&255){goto d
}
i=int32(*_u8(a,uint32(b)+149))
if 9<uint32((i-48)&255){goto d
}
j=int32(*_u8(a,uint32(b)+150))
if 9<uint32((j-48)&255){goto d
}
K=int32(*_u8(a,uint32(b)+151))
if K==32{goto i
}
d:L=Fn2408(m,b)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L!=0{goto h
}
e=f
b:if e==0{goto j
}
*_i32(a,uint32(l1)+8)=3
c:m.G0=c- -64
return
a:return
g:z= *(*int32)(unsafe.Add(a,_consts[27]))
A=Fn11970(m,z,9048492,0)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
goto c
i:k=h*100+i*10+j-5328
*_i32(a,uint32(b)+144)=k
l=b+152
base.MemoryCopy(m,g,l,int32(4092))
n= *_i32(a,uint32(b)+uint32(_consts[28]))
if n!=0{goto k
}
l:if k!=350{e=f
goto b
}
O=Fn2415(m,b,9240808,4,E,F)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
if O==0{e=f
goto b
}
*_i32(a,uint32(b)+144)=0
Q=Fn2408(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{e=f
goto b
}
m:o=int32(*_u8(a,uint32(g)))
if 9<uint32((o-48)&255){goto e
}
p=int32(*_u8(a,uint32(b)+149))
if 9<uint32((p-48)&255){goto e
}
q=int32(*_u8(a,uint32(b)+150))
if 9<uint32((q-48)&255){goto e
}
S=int32(*_u8(a,uint32(b)+151))
if S==32{goto n
}
e:T=Fn2408(m,b)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T!=0{goto m
}
e=f
goto b
k: *_i32(a,uint32(b)+uint32(_consts[28]))=n-4
goto l
n:r=o*100+p*10+q-5328
*_i32(a,uint32(b)+144)=r
base.MemoryCopy(m,g,l,int32(4092))
s= *_i32(a,uint32(b)+uint32(_consts[28]))
if s!=0{goto o
}
p:e=base.B2i32(r==250)
goto b
o: *_i32(a,uint32(b)+uint32(_consts[28]))=s-4
goto p
j:V=int32(*_u8(a,uint32(b)+148))
if V!=0{goto q
}
f: *_i32(a,uint32(l1)+8)=2
goto c
q: *_i32(a,uint32(c))=b+148
Fn10898(m,0,2,8635152,c)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto f
goto f
}
func Fn3023(m*base.Module,l0 int32,l1 int32){a:=m.M
var aC,aD,aE,b,n,aF,aG,aH,J,aI,aJ,aK,d,K,aL,aM int32
var L,aN,N,aO,O,P,o,aP,Q,B,e,f,R,aQ,aR,S int32
var aS,T,aT,U,V,p,aU,W,C,g,h,X,aV,aW,Y,aX int32
var Z,aY,aa,ab,q,aZ,ac,D,r,i,ad,a0,a1,ae,a2,af int32
var a3,ag,ah,s,a4,ai,E,j,k,aj,a5,a6,ak,a7,al,a8 int32
var am,an,t,a9,ao,F,l,ba,bb,bc,bd,be,bf,bg,bh,bi int32
var c,bj,bk,bl,bm,bn,bo,bp,ap,aq,u,ar,bq,as,at,au int32
var br,bs,G,bt,bu,bv,av,bw,bx,by,bz,H,aw,ax,v,bA int32
var bB,bC,ay,bD,I,az,bE,aA,bF,bG,bH,bI int32
var w,bJ,bK,x,bL,bM,y,bN,bO,z,bP,bQ,A,bR,bS,aB int64
var bT int64
_,_,_,_,_,_=aJ,be,bg,bk,bo,by
aC=m.G0
aD=m.G4
if aC-aD<65536{goto s
}
aE=m.G0
b=aE-48
m.G0=b
n= *_i32(a,uint32(l0)+16)
aF= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+44
aG=Fn11538(m,aF,8835491,b+32)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if aG== -1{goto b
}
J=n-20
aI= *_i32(a,uint32(J))
if aI!=0{goto t
}
d= *_i32(a,uint32(b)+44)
w=0
K=0
aL=int32(*_u8(a,uint32(d)+8))
if aL&4!=0{goto u
}
N= *_i32(a,uint32(d)+16)
aO= *_i32(a,uint32(d)+12)
O= *_i32(a,uint32(N+(aO|base.I32_wrap_i64(w))<<2))
if O== -1{B=K
goto d
}
P=O
v:o=P+N
bK= *_i64(a,uint32(o)+16)
if bK!=w{goto i
}
aP= *_i32(a,uint32(o)+24)
if aP!=0{goto i
}
e=o
j:f= *_i32(a,uint32(b)+44)
x=1
R=0
aQ=int32(*_u8(a,uint32(f)+8))
if aQ&4!=0{goto w
}
T= *_i32(a,uint32(f)+16)
aT= *_i32(a,uint32(f)+12)
U= *_i32(a,uint32(T+(aT|base.I32_wrap_i64(x))<<2))
if U== -1{C=R
goto e
}
V=U
x:p=V+T
bM= *_i64(a,uint32(p)+16)
if bM!=x{goto k
}
aU= *_i32(a,uint32(p)+24)
if aU!=0{goto k
}
g=p
l:h= *_i32(a,uint32(b)+44)
y=2
X=0
aV=int32(*_u8(a,uint32(h)+8))
if aV&4!=0{goto y
}
Z= *_i32(a,uint32(h)+16)
aY= *_i32(a,uint32(h)+12)
aa= *_i32(a,uint32(Z+(aY|base.I32_wrap_i64(y))<<2))
if aa== -1{D=X
goto f
}
ab=aa
z:q=ab+Z
bO= *_i64(a,uint32(q)+16)
if bO!=y{goto m
}
aZ= *_i32(a,uint32(q)+24)
if aZ!=0{goto m
}
r=q
n:i= *_i32(a,uint32(b)+44)
z=3
ad=0
a0=int32(*_u8(a,uint32(i)+8))
if a0&4!=0{goto A
}
af= *_i32(a,uint32(i)+16)
a3= *_i32(a,uint32(i)+12)
ag= *_i32(a,uint32(af+(a3|base.I32_wrap_i64(z))<<2))
if ag== -1{E=ad
goto g
}
ah=ag
B:s=ah+af
bQ= *_i64(a,uint32(s)+16)
if bQ!=z{goto o
}
a4= *_i32(a,uint32(s)+24)
if a4!=0{goto o
}
j=s
p:k= *_i32(a,uint32(b)+44)
A=4
aj=0
a5=int32(*_u8(a,uint32(k)+8))
if a5&4!=0{goto C
}
al= *_i32(a,uint32(k)+16)
a8= *_i32(a,uint32(k)+12)
am= *_i32(a,uint32(al+(a8|base.I32_wrap_i64(A))<<2))
if am== -1{F=aj
goto h
}
an=am
D:t=an+al
bS= *_i64(a,uint32(t)+16)
if bS!=A{goto q
}
a9= *_i32(a,uint32(t)+24)
if a9!=0{goto q
}
l=t
r:if e==0{goto c
}
ba=int32(*_u8(a,uint32(e)+8))
if ba!=6{goto c
}
if j==0{goto c
}
bb=int32(*_u8(a,uint32(j)+8))
if bb!=4{goto c
}
if g==0{goto c
}
bc=int32(*_u8(a,uint32(g)+8))
if bc!=4{goto c
}
if r==0{goto c
}
if l==0{goto c
}
bd=int32(*_u8(a,uint32(l)+8))
if bd==7{goto E
}
c:be=Fn11970(m,0,9145619,0)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
b:m.G0=b+48
return
s:base.Wasm_trap_unreachable()
for{}
a:return
t:aJ=Fn11970(m,0,8522456,0)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
goto b
d:e=B
goto j
u:bJ=int64(*_u32(a,uint32(d)+20))
if uint64(w)<uint64(bJ){goto F
}
G:e=0
goto j
F:aM= *_i32(a,uint32(d)+16)
L=aM+base.I32_wrap_i64(w)<<4
aN=int32(*_u8(a,uint32(L)+8))
if aN!=0{B=L
goto d
}
goto G
H:B=K
goto d
i:Q= *_i32(a,uint32(o)+12)
if Q!= -1{P=Q
goto v
}
goto H
e:g=C
goto l
w:bL=int64(*_u32(a,uint32(f)+20))
if uint64(x)<uint64(bL){goto I
}
J:g=0
goto l
I:aR= *_i32(a,uint32(f)+16)
S=aR+base.I32_wrap_i64(x)<<4
aS=int32(*_u8(a,uint32(S)+8))
if aS!=0{C=S
goto e
}
goto J
K:C=R
goto e
k:W= *_i32(a,uint32(p)+12)
if W!= -1{V=W
goto x
}
goto K
f:r=D
goto n
y:bN=int64(*_u32(a,uint32(h)+20))
if uint64(y)<uint64(bN){goto L
}
M:r=0
goto n
L:aW= *_i32(a,uint32(h)+16)
Y=aW+base.I32_wrap_i64(y)<<4
aX=int32(*_u8(a,uint32(Y)+8))
if aX!=0{D=Y
goto f
}
goto M
N:D=X
goto f
m:ac= *_i32(a,uint32(q)+12)
if ac!= -1{ab=ac
goto z
}
goto N
g:j=E
goto p
A:bP=int64(*_u32(a,uint32(i)+20))
if uint64(z)<uint64(bP){goto O
}
P:j=0
goto p
O:a1= *_i32(a,uint32(i)+16)
ae=a1+base.I32_wrap_i64(z)<<4
a2=int32(*_u8(a,uint32(ae)+8))
if a2!=0{E=ae
goto g
}
goto P
Q:E=ad
goto g
o:ai= *_i32(a,uint32(s)+12)
if ai!= -1{ah=ai
goto B
}
goto Q
h:l=F
goto r
C:bR=int64(*_u32(a,uint32(k)+20))
if uint64(A)<uint64(bR){goto R
}
S:l=0
goto r
R:a6= *_i32(a,uint32(k)+16)
ak=a6+base.I32_wrap_i64(A)<<4
a7=int32(*_u8(a,uint32(ak)+8))
if a7!=0{F=ak
goto h
}
goto S
T:F=aj
goto h
q:ao= *_i32(a,uint32(t)+12)
if ao!= -1{an=ao
goto D
}
goto T
E:aB= *_i64(a,uint32(g))
if base.I32_wrap_i64(aB&1)!=0{goto U
}
bT= *_i64(a,uint32(j))
bi= *_i32(a,uint32(e))
c=Fn13252(m,27981064,bi)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
if c==0{goto V
}
bm= *_i32(a,uint32(c)+24)
if bm==0{goto W
}
ap=n-24
*_i32(a,uint32(ap))=c
aq= *_i32(a,uint32(c)+40)
u= *_i32(a,uint32(c)+48)
if u!=0{goto X
}
br=Fn11470(m,1,aq)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
G=br
Y: *_i32(a,uint32(J))=G
*_i64(a,uint32(n-16))=aB
bt= *_i32(a,uint32(c)+4)
m.T0[bt].(func(*base.Module,int32,int32))(m,G,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
bv= *_i32(a,uint32(c)+24)
av=m.T0[bv].(func(*base.Module,int32,int64,int32)int32)(m,ap,bT,r)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
if av!=0{goto Z
}
bH= *_i32(a,uint32(l))
Fn11546(m,n,bH)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
goto b
U:bg=Fn11970(m,0,9023029,0)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto b
V:bk=Fn11970(m,0,8776399,0)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
goto b
W:bn= *_i32(a,uint32(c))
*_i32(a,uint32(b))=bn
bo=Fn11991(m,0,0,9022986,b)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
goto b
X:ar=Fn11470(m,1,u+aq)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
as=1
at=u-ar&(u-as)
au=ar+at
*_u8(a,uint32(au-as))=uint8(at)
G=au
goto Y
Z:bx= *_i32(a,uint32(c))
*_i32(a,uint32(b)+20)=av
*_i32(a,uint32(b)+16)=bx
by=Fn11991(m,0,0,9538227,b+16)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
H= *_i32(a,uint32(l0)+16)
aw=H-24
ax=H-20
v= *_i32(a,uint32(ax))
if v!=0{goto aa
}
ab:I=H-8
az= *_i32(a,uint32(I))
if az==0{goto b
}
bE= *_i32(a,uint32(aw))
aA= *_i32(a,uint32(bE)+36)
if aA!=0{goto ac
}
ad:bF= *_i32(a,uint32(I))
Fn11415(m,bF)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
*_i32(a,uint32(I))=0
goto b
aa:bA= *_i32(a,uint32(aw))
bB= *_i32(a,uint32(bA)+48)
if bB!=0{goto ae
}
ay=v
af:Fn11415(m,ay)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
*_i32(a,uint32(ax))=0
goto ab
ae:bC=int32(*_u8(a,uint32(v-1)))
ay=v-bC
goto af
ac:base.MemoryFill(m,az,int32(0),aA)
goto ad
}
func Fn3414(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var d,J,b,K,L,o,N,i,O,P,p,q,Q,j,k,r int32
var R,S,s,t,T,u,v,w,x,y,z,U,l,V,W,X int32
var Y,Z,aa,A,g,e,f,ab,n,ac,ad,ae,af,B,ag,ah int32
var C,D,ai,aj,ak,al,am,an,h,ao,ap,E,aq,F,ar,c int32
var G,as,at,au,av,H,aw,ax,ay,az,aA,aB,aC,aD,I int32
_,_=V,as
d=0
J=m.G0
b=J-112
m.G0=b
*_i32(a,uint32(b)+108)=d
*_i32(a,uint32(b)+104)=d
Fn3096(m,d)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L= *_i32(a,uint32(l0)+28)
if L!=2{goto e
}
i=l0+48
O=int32(*_u8(a,uint32(l0)+56))
if O==6{goto f
}
p=1
q=Fn11520(m,i,p)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if q==0{u=i
v=p
goto g
}
j=q
h:k=l0- -64
r= *_i32(a,uint32(j)+16)
R=int32(*_u8(a,uint32(l0)+72))
if R==6{goto i
}
s=2
t=Fn11520(m,k,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if t!=0{l=t
goto d
}
u=k
v=s
g:w=u
x=4
y=v
z=9
j:Fn11503(m,z,y,0,x,w)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
b:I= -1
k:m.G0=b+112
return I
a:return 0
d:if 157<=uint32(r){goto l
}
A=l+20
g= *_i32(a,uint32(l)+16)
e= *_i32(a,uint32(l1))
f=e-32
Fn3096(m,f)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if g!=0{goto m
}
B=0
*_i32(a,uint32(b)+108)=B
*_i32(a,uint32(b)+104)=B
n:if r!=0{goto o
}
ag=Fn3107(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
C=ag
p:D=e-20
ai= *_i32(a,uint32(D))
if ai!=0{goto q
}
r:ak=Fn11472(m,A,g)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
*_i64(a,uint32(e-16))=base.I64_extend_i32_u(g)
*_i32(a,uint32(D))=ak
am= *_i32(a,uint32(b)+108)
an= *_i32(a,uint32(b)+104)
h=e-28
ao=Fn33842(m,am,an,C,b+32,h)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
*_i32(a,uint32(e-24))=ao
E= *_i32(a,uint32(b)+108)
if E!=0{goto s
}
t:F= *_i32(a,uint32(h))
if F==65799{goto u
}
*(*int32)(unsafe.Add(a,_consts[29]))=F
aC= *_i32(a,uint32(h))
if aC<=0{I=0
goto k
}
Fn3104(m,f,9060811)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto b
e:o=2
Fn11502(m,o,o)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
w=d
x=d
y=d
z=1
goto j
f:P= *_i32(a,uint32(i))
j=P
goto h
i:S= *_i32(a,uint32(k))
l=S
goto d
l: *_i32(a,uint32(b))=156
V=Fn13850(m,b+32,0,8553833,b)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(b)+32)
Fn3101(m,1,X)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
Z= *_i32(a,uint32(b)+32)
Fn11415(m,Z)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:n=e-28
Fn3088(m,b+108,b+104,A,g,n)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad= *_i32(a,uint32(n))
*(*int32)(unsafe.Add(a,_consts[29]))=ad
ae= *_i32(a,uint32(n))
if ae<=0{goto n
}
Fn3104(m,f,9382704)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
goto b
o:C=j+20
goto p
q:Fn3406(m,f)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
goto r
s:Fn11415(m,E)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
goto t
u: *_i32(a,uint32(b)+28)=0
Fn3106(m,b+20,b+32)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c= *_i32(a,uint32(b)+20)
if c!=0{goto v
}
G=8645665
w: *_i32(a,uint32(b)+16)=G
as=Fn13850(m,b+28,0,9520676,b+16)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if c==0{goto c
}
au=int32(*_u8(a,uint32(c)+4))
if au&64!=0{goto c
}
av= *_i32(a,uint32(c))
H=av-1
*_i32(a,uint32(c))=H
if H!=0{goto c
}
Fn11415(m,c)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
c:ax= *_i32(a,uint32(h))
*(*int32)(unsafe.Add(a,_consts[29]))=ax
ay= *_i32(a,uint32(b)+28)
Fn3104(m,f,ay)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(b)+28)
Fn11415(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto b
v:G=c+20
goto w
}
func Fn3418(m*base.Module,l0 int32,l1 int32){a:=m.M
var u,b,v,c,w,x,j,y,z,A,B,C,D,k,E,l int32
var F,G,H,g,d,I,J,K,L,N,n,o,O,p,q,r int32
var P,Q,R,S,e,T,f,U,V,W,X,Y,Z,aa,ab,ac int32
var ad,ae,af,ag,ah,ai,h,s,aj,ak,t,al,am,an,ao int32
var ap,i,aq,ar int64
u=m.G0
b=u-48
m.G0=b
Fn3096(m,0)
a=m.M
v=m.ExcPending
if v!=0{goto a
}
c=0
*_i32(a,uint32(b)+44)=c
*_i64(a,uint32(b)+32)=16
*_i32(a,uint32(b)+28)=c
*_i32(a,uint32(b)+24)=c
*_i32(a,uint32(b)+20)=c
*_i32(a,uint32(b)+16)=c
w=int32(*_u8(a,uint32(l0)+24))
x= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+32
*_i32(a,uint32(b)+4)=b+28
*_i32(a,uint32(b))=b+44
if w==8{goto e
}
j=c
f:y=Fn11539(m,x,j,8784306,b)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y== -1{goto b
}
ap= *_i64(a,uint32(b)+32)
i=ap-4
if uint64(i)<=44{goto g
}
h:Fn11511(m,2,8772877,0)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
b:m.G0=b+48
return
a:return
e:j=l0+16
goto f
i:B= *_i32(a,uint32(b)+44)
C= *_i32(a,uint32(b)+28)
Fn3088(m,b+24,b+20,B,C,b+16)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
k= *_i32(a,uint32(b)+16)
if 0<k{goto j
}
G= *_i32(a,uint32(b)+20)
H=int32(*_u8(a,uint32(base.I32_wrap_i64(i))+uint32(_consts[30])))
g=G*H
d=Fn11476(m,g+1,2,0)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
if d==0{goto b
}
J= *_i32(a,uint32(b)+20)
K= *_i32(a,uint32(b)+24)
aq= *_i64(a,uint32(b)+32)
L=Fn3419(m,aq,b+16)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
n= *_i32(a,uint32(b)+16)
if 0<n{goto k
}
o=Fn34500(m,L,K,J,d,g,b+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
p= *_i32(a,uint32(b)+16)
if p<=0{e=o
goto c
}
q=o
r=p
l:if r==15{e=q
goto c
}
Fn3097(m,0,8849036)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn11415(m,d)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+24)
Fn11415(m,R)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
g:if base.I32_wrap_i64(int64(base.Ui64(int64(17592454483985))>>(uint(i)%64)))&1!=0{goto i
}
goto h
j: *(*int32)(unsafe.Add(a,_consts[29]))=k
Fn3097(m,0,9382815)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
l= *_i32(a,uint32(b)+24)
if l!=0{goto m
}
n: *_i32(a,uint32(l1)+8)=2
goto b
m:Fn11415(m,l)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
goto n
c:if e<=g{h=d
s=e
goto d
}
Fn11415(m,d)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
f=Fn11476(m,e+1,2,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if f==0{goto o
}
*_i32(a,uint32(b)+16)=0
X= *_i32(a,uint32(b)+24)
Y= *_i32(a,uint32(b)+20)
ar= *_i64(a,uint32(b)+32)
Z=Fn3419(m,ar,b+16)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b)+16)
if ab<=0{goto p
}
q:Fn3097(m,0,8849036)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
Fn11415(m,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b)+24)
Fn11415(m,ah)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
k:q= -1
r=n
goto l
d:aj= *_i32(a,uint32(b)+24)
Fn11415(m,aj)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
t=Fn3090(m,h,s,b+16)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn11415(m,h)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if t==0{goto r
}
*_i32(a,uint32(l1)+8)=262
*_i32(a,uint32(l1))=t
goto b
o:V= *_i32(a,uint32(b)+24)
Fn11415(m,V)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto b
p:ac=Fn34500(m,Z,X,Y,f,e,b+16)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(b)+16)
if ae<=0{h=f
s=ac
goto d
}
goto q
r:an= *_i32(a,uint32(b)+16)
Fn3101(m,an,9370355)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn3526(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var d,aD,b,aE,U,h,V,W,X,v,Y,Z,aa,ab,w,ac int32
var D,aF,j,k,aG,ad,aH,f,aI,i,ae,af,ag,x,ah,ai int32
var aj,g,aJ,aK,c,aL,aM,ak,aN,al,E,am,an,y,ao,F int32
var aO,l,aP,ap,aQ,G,aR,aS,z,aT,H,e,aU,aV,aW,aX int32
var aY,aq,A,I,aZ,n,a0,ar,a1,J,a2,a3,o,K,L,a4 int32
var a5,a6,a7,a8,as,B,N,a9,p,ba,at,bb,O,bc,bd,q int32
var r,C,be,bf,au,bg,s,bh,bi,bj,bk,bl,av,bm int32
var aw,ax,P,ay,t,Q,R,az,aA,aB,S,aC,u,T int64
_,_=aV,a5
d=0
aD=m.G0
b=aD-32
m.G0=b
*_i32(a,uint32(b)+28)=d
*_i32(a,uint32(b)+24)=d
aE=Fn37990(m,l2,8891405)
a=m.M
if aE==d{goto t
}
aJ=Fn3508(m,l0,l2,b+24,1)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
c=aJ
u:aL=Fn37990(m,l2,8891405)
a=m.M
if aL==0{goto v
}
ak= *_i32(a,uint32(b)+24)
aN=Fn37990(m,l2,8495110)
a=m.M
if aN!=0{goto w
}
al=ak
x:E=0
if c==E{r=E
goto h
}
if al<=0{r=E
goto h
}
am=c+20
an=9155647
y=b+28
if am!=0{F=am
goto o
}
ao= *_i32(a,uint32(y))
if ao!=0{F=ao
goto o
}
z=0
i:aT=Fn37997(m,l2)
a=m.M
H=aT+12
e=Fn11462(m,H)
a=m.M
aU=m.ExcPending
if aU!=0{goto a
}
*_i32(a,uint32(b)+20)=0
*_i32(a,uint32(b)+16)=l2
aV=Fn11088(m,e,H,9091731,b+16)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
aX=Fn37997(m,e)
a=m.M
Fn11555(m,l1,e,aX,z)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
aq=9155647
A=b+28
I= *_i32(a,uint32(A))
if I!=0{goto y
}
o=0
j:if o==0{C=e
goto z
}
K=o
L=1
A:a4=Fn37997(m,K)
a=m.M
if uint32(a4)<2{r=e
goto h
}
*_i32(a,uint32(b))=l2
*_i32(a,uint32(b)+4)=L
a5=Fn11088(m,e,H,9091731,b)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7=Fn37997(m,e)
a=m.M
Fn11555(m,l1,e,a7,K)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
as=9155647
B=b+28
N= *_i32(a,uint32(B))
if N!=0{goto B
}
q=0
k:if q!=0{K=q
L=L+1
goto A
}
r=e
h:if c==0{s=r
goto l
}
C=r
z:be=int32(*_u8(a,uint32(c)+4))
if be&64!=0{s=C
goto l
}
bf= *_i32(a,uint32(c))
au=bf-1
*_i32(a,uint32(c))=au
if au!=0{s=C
goto l
}
Fn11415(m,c)
a=m.M
bg=m.ExcPending
if bg!=0{goto a
}
s=C
l:if s==0{goto b
}
Fn11415(m,s)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
b:m.G0=b+32
return
t:if l0==0{g=d
goto c
}
U=Fn37997(m,l0)
a=m.M
if U==0{g=d
goto c
}
if l0==0{goto d
}
h=Fn37997(m,l0)
a=m.M
if h==0{goto d
}
V=int32(*_u8(a,uint32(l0)))
if base.B2i32(V!=95)&base.B2i32(V!=45)!=0{goto p
}
if uint32(h)<3{goto p
}
aw=1
W=int32(*_u8(a,uint32(l0)+2))
if W==45{t=aw
goto f
}
if W!=95{goto q
}
t=aw
f:Q=t
C:if Q<0{g=d
goto c
}
ab=l0
w=U
R=Q
D:ac=base.I32_wrap_i64(R)
D=ab+ac
aF=int32(*_u8(a,uint32(D)))
if aF|32==120{goto E
}
if uint32(w)<=uint32(ac+1){g=d
goto c
}
f=D+1
aI=Fn37997(m,f)
a=m.M
if f==0{goto e
}
i=Fn37997(m,f)
a=m.M
if i==0{goto e
}
ae=int32(*_u8(a,uint32(f)))
if base.B2i32(ae!=95)&base.B2i32(ae!=45)!=0{goto r
}
if uint32(i)<3{goto r
}
aA=1
af=int32(*_u8(a,uint32(f)+2))
if af==45{u=aA
goto g
}
if af!=95{goto s
}
u=aA
g:T=u
F:if 0<=T{ab=f
w=aI
R=T
goto D
}
g=d
c: *_i32(a,uint32(b)+24)=1
c=g
goto u
d:t= -1
goto f
q:ax=0
X=int32(*_u8(a,uint32(l0)+1))
if X==45{t=ax
goto f
}
if X==95{t=ax
goto f
}
if h==2{goto d
}
v=4
P=2
G:Y=l0+v
Z=int32(*_u8(a,uint32(Y-2)))
if base.B2i32(Z!=95)&base.B2i32(Z!=45)!=0{goto m
}
if uint32(h)<=uint32(v){goto m
}
aa=int32(*_u8(a,uint32(Y)))
if base.B2i32(aa!=95)&base.B2i32(aa!=45)!=0{goto m
}
Q=P+1
goto C
p:if h==1{goto d
}
goto q
m:ay=P+1
if base.I64_extend_i32_u(h)!=ay{v=v+1
P=ay
goto G
}
goto d
E:az=R+2
if az==base.I64_extend_i32_u(w){g=d
goto c
}
j=w-base.I32_wrap_i64(az)
k=Fn11462(m,(j+28)&-8)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
*_i32(a,uint32(k)+16)=j
*_i64(a,uint32(k)+8)=0
*_i64(a,uint32(k))=94489280513
ad=k+20
if j!=0{goto H
}
I:aH=0
*_u8(a,uint32(j+ad))=uint8(aH)
g=k
goto c
a:return
H:base.MemoryCopy(m,ad,D+2,j)
goto I
e:u= -1
goto g
s:aB=0
ag=int32(*_u8(a,uint32(f)+1))
if ag==45{u=aB
goto g
}
if ag==95{u=aB
goto g
}
if i==2{goto e
}
x=4
S=2
J:ah=f+x
ai=int32(*_u8(a,uint32(ah-2)))
if base.B2i32(ai!=95)&base.B2i32(ai!=45)!=0{goto n
}
if uint32(i)<=uint32(x){goto n
}
aj=int32(*_u8(a,uint32(ah)))
if base.B2i32(aj!=95)&base.B2i32(aj!=45)!=0{goto n
}
T=S+1
goto F
r:if i==1{goto e
}
goto s
n:aC=S+1
if base.I64_extend_i32_u(i)!=aC{x=x+1
S=aC
goto J
}
goto e
w:if ak==1{goto K
}
if c==0{goto b
}
bk=int32(*_u8(a,uint32(c)+4))
if bk&64!=0{goto b
}
bl= *_i32(a,uint32(c))
av=bl-1
*_i32(a,uint32(c))=av
if av!=0{goto b
}
Fn11415(m,c)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
goto b
v:aM= *_i32(a,uint32(b)+24)
al=aM
goto x
o:aO=Fn38005(m,F,an)
a=m.M
l=aO+F
aP=int32(*_u8(a,uint32(l)))
if aP==0{goto L
}
aQ=Fn37992(m,l,an)
a=m.M
G=aQ+l
aR=int32(*_u8(a,uint32(G)))
if aR!=0{goto M
}
*_i32(a,uint32(y))=0
z=l
goto i
L:ap=0
*_i32(a,uint32(y))=ap
z=ap
goto i
M:aS=0
*_u8(a,uint32(G))=uint8(aS)
*_i32(a,uint32(y))=G+1
z=l
goto i
y:aZ=Fn38005(m,I,aq)
a=m.M
n=aZ+I
a0=int32(*_u8(a,uint32(n)))
if a0==0{goto N
}
a1=Fn37992(m,n,aq)
a=m.M
J=a1+n
a2=int32(*_u8(a,uint32(J)))
if a2!=0{goto O
}
*_i32(a,uint32(A))=0
o=n
goto j
N:ar=0
*_i32(a,uint32(A))=ar
o=ar
goto j
O:a3=0
*_u8(a,uint32(J))=uint8(a3)
*_i32(a,uint32(A))=J+1
o=n
goto j
B:a9=Fn38005(m,N,as)
a=m.M
p=a9+N
ba=int32(*_u8(a,uint32(p)))
if ba==0{goto P
}
bb=Fn37992(m,p,as)
a=m.M
O=bb+p
bc=int32(*_u8(a,uint32(O)))
if bc!=0{goto Q
}
*_i32(a,uint32(B))=0
q=p
goto k
P:at=0
*_i32(a,uint32(B))=at
q=at
goto k
Q:bd=0
*_u8(a,uint32(O))=uint8(bd)
*_i32(a,uint32(B))=O+1
q=p
goto k
K:bi=Fn37997(m,l2)
a=m.M
Fn11554(m,l1,l2,bi,c)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
goto b
goto b
}
func Fn4033(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var o,p,c,f,z,A,g,B,C,D,h,E,F,G,H,i int32
var q,I,J,r,K,L,b,d,e,j,s,N,k,t,O,P int32
var Q,R,l,u,S,v,w,x,T,y,U,V,W,n int32
o= *_i32(a,uint32(l1))
if uint32(o)<uint32(l2){goto d
}
e:return 0
d:p=o
f:c= *_i32(a,uint32(p))
if uint32(c)<=127{goto g
}
if c!=8254{goto h
}
h= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l0)+8)
if h==E{goto i
}
*_i32(a,uint32(l0)+12)=h+1
F= *_i32(a,uint32(l0)+4)
G=126
*_u8(a,uint32(F+h))=uint8(G)
a:W= *_i32(a,uint32(l1))
n=W+4
*_i32(a,uint32(l1))=n
if uint32(n)<uint32(l2){p=n
goto f
}
goto e
g:f= *_i32(a,uint32(l0)+12)
z= *_i32(a,uint32(l0)+8)
if f!=z{*_i32(a,uint32(l0)+12)=f+1
A= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(A+f))=uint8(c)
goto a
}
return 15
j:if uint32(c-65377)<=62{goto k
}
if c==8722{goto l
}
b=c
m:if 65510<uint32(b){goto b
}
if uint32(b)<=13261{goto n
}
if uint32(b)<19968{goto b
}
if uint32(b)<40865{goto o
}
if uint32(b)<63785{goto b
}
if b==65510{goto b
}
d=27807296
e= -127570
c:j=int32(*_u16(a,uint32(e+(d+b<<1))))
if j!=65535{goto p
}
b:s= *_i32(a,uint32(l0)+16)
if s==0{goto q
}
N= *_i32(a,uint32(l0)+8)
k= *_i32(a,uint32(l0)+20)
t= *_i32(a,uint32(l0)+12)
if uint32(N)<uint32(k+t){goto r
}
if k!=0{goto s
}
t:P= *_i32(a,uint32(l0)+12)
Q= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=P+Q
goto a
h:if c!=165{goto j
}
g= *_i32(a,uint32(l0)+12)
B= *_i32(a,uint32(l0)+8)
if g!=B{*_i32(a,uint32(l0)+12)=g+1
C= *_i32(a,uint32(l0)+4)
D=92
*_u8(a,uint32(C+g))=uint8(D)
goto a
}
return 15
i:return 15
k:H= *_i32(a,uint32(l0)+8)
i= *_i32(a,uint32(l0)+12)
if!(uint32(H)<uint32(i+2)){q=1
*_i32(a,uint32(l0)+12)=i+q
I= *_i32(a,uint32(l0)+4)
J=142
*_u8(a,uint32(I+i))=uint8(J)
r= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=r+q
K= *_i32(a,uint32(l0)+4)
L=c- -64
*_u8(a,uint32(r+K))=uint8(L)
goto a
}
return 15
p:R= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+12)
if uint32(R)<uint32(l+2){goto u
}
u=1
*_i32(a,uint32(l0)+12)=l+u
S= *_i32(a,uint32(l0)+4)
v=94
w=base.I32_div_u_s(j&65535,v)
x=95
T=w-x
*_u8(a,uint32(S+l))=uint8(T)
y= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=y+u
U= *_i32(a,uint32(l0)+4)
V=j-w*v-x
*_u8(a,uint32(y+U))=uint8(V)
goto a
l:b=65293
goto m
n:if uint32(b-167)<939{goto v
}
if uint32(b)<=8207{goto b
}
d=27755376
e= -16416
goto c
v:d=27753488
e= -334
goto c
o:d=27765488
e= -39936
goto c
q:return 1
r:return 15
s:O= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,O+t,s,k)
goto t
u:return 15
}
func Fn4053(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var p,q,b,g,A,B,h,C,D,E,i,F,G,H,j,I int32
var J,K,c,d,e,f,k,r,L,l,s,N,O,P,Q,n int32
var R,t,u,v,w,S,x,T,y,z,U,V,o int32
p= *_i32(a,uint32(l1))
if uint32(p)<uint32(l2){goto e
}
f:return 0
e:q=p
g:b= *_i32(a,uint32(q))
if uint32(b)<=128{goto h
}
if uint32(b-65377)<=62{goto i
}
if b==8722{goto j
}
if b!=8254{goto k
}
j= *_i32(a,uint32(l0)+12)
I= *_i32(a,uint32(l0)+8)
if j==I{goto l
}
*_i32(a,uint32(l0)+12)=j+1
J= *_i32(a,uint32(l0)+4)
K=126
*_u8(a,uint32(J+j))=uint8(K)
b:V= *_i32(a,uint32(l1))
o=V+4
*_i32(a,uint32(l1))=o
if uint32(o)<uint32(l2){q=o
goto g
}
goto f
h:g= *_i32(a,uint32(l0)+12)
A= *_i32(a,uint32(l0)+8)
if g!=A{*_i32(a,uint32(l0)+12)=g+1
B= *_i32(a,uint32(l0)+4)
*_u8(a,uint32(B+g))=uint8(b)
goto b
}
return 15
i:h= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(l0)+8)
if h!=C{*_i32(a,uint32(l0)+12)=h+1
D= *_i32(a,uint32(l0)+4)
E=b- -64
*_u8(a,uint32(D+h))=uint8(E)
goto b
}
return 15
m:Q= *_i32(a,uint32(l0)+8)
n= *_i32(a,uint32(l0)+12)
if uint32(Q)<uint32(n+2){goto n
}
*_i32(a,uint32(l0)+12)=n+1
R= *_i32(a,uint32(l0)+4)
t=k&65535
if uint32(t)<5828{goto o
}
u=193
p:v=188
w=base.I32_div_u_s(t,v)
S=u+w
*_u8(a,uint32(R+n))=uint8(S)
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(l0)+12)=x+1
T= *_i32(a,uint32(l0)+4)
y=k-w*v
if uint32(y&65535)<63{goto q
}
z=65
r:U=z+y
*_u8(a,uint32(x+T))=uint8(U)
goto b
a:r= *_i32(a,uint32(l0)+16)
if r==0{goto s
}
L= *_i32(a,uint32(l0)+8)
l= *_i32(a,uint32(l0)+20)
s= *_i32(a,uint32(l0)+12)
if uint32(L)<uint32(l+s){goto t
}
if l!=0{goto u
}
v:O= *_i32(a,uint32(l0)+12)
P= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+12)=O+P
goto b
c:k=int32(*_u16(a,uint32(f+(e+d<<1))))
if uint32(k)<8836{goto m
}
goto a
d:if uint32(c)<63785{goto a
}
if c==65510{goto a
}
d=c
e=27807296
f= -127570
goto c
j:c=65293
goto d
w:if 65510<uint32(b){goto a
}
if uint32(b)<=13261{goto x
}
if uint32(b)<19968{goto a
}
if 40865<=uint32(b){c=b
goto d
}
d=b
e=27765488
f= -39936
goto c
k:if b!=165{goto w
}
i= *_i32(a,uint32(l0)+12)
F= *_i32(a,uint32(l0)+8)
if i!=F{*_i32(a,uint32(l0)+12)=i+1
G= *_i32(a,uint32(l0)+4)
H=92
*_u8(a,uint32(G+i))=uint8(H)
goto b
}
return 15
l:return 15
x:if uint32(b-167)<939{goto y
}
if uint32(b)<=8207{goto a
}
d=b
e=27755376
f= -16416
goto c
y:d=b
e=27753488
f= -334
goto c
s:return 1
t:return 15
u:N= *_i32(a,uint32(l0)+4)
base.MemoryCopy(m,N+s,r,l)
goto v
n:return 15
o:u=129
goto p
q:z=64
goto r
}
func Fn4307(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var b,aI,N,O,P,f,aJ,g,Q,h,R,S,aK,T,U,i int32
var V,W,X,j,aL,Y,k,aM,aN,Z,aa,ab,aO,aP,ac,aQ int32
var ad,aR,aS,aT,ae,c,l,aU,n,o,af,aV,aW,ag,d,p int32
var aX,q,r,aY,s,ah,t,aZ,u,ai,v,aj,ak,a0,al,am int32
var an,ao,ap,aq,w,a1,x,ar,y,z,a2,as,a3,at,au,av int32
var a4,A,aw,ax,ay,B,a5,az,C,a6,a7,aA,aB,aC,a8,a9 int32
var D,ba,bb,bc,bd,E,F,be,G,H,aD,bf,bg,aE,aF,e int32
var I,bh,J,K,bi,L,aG,aH,bj,bk,bl int32
_,_=aN,a7
b= *_i32(a,uint32(l1)+40)
aI=int32(*_u8(a,uint32(l1)+44))
if aI&1!=0{goto s
}
an=b-179
if int32(1)<<(uint(an)%32)&1251!=0{goto t
}
ao=0
u:if ao==0{goto v
}
w:aq= *_i32(a,uint32(l0)+16)
w= *_i32(a,uint32(aq)+8)
if w==0{goto f
}
a1= *_i32(a,uint32(aq))
x=a1+w<<2-4
ar=w
x:y= *_i32(a,uint32(x))
z= *_i32(a,uint32(y)+4)
switch z-180{case 0,5:goto y
default:}
z:as=64
if 197<uint32(z){at=as
goto A
}
a3= *_i32(a,uint32(z<<5)+uint32(_consts[31]))
at=base.B2i32(a3&as!=0)
A:if at&1!=0{goto f
}
au=ar-1
if au!=0{x=x-4
ar=au
goto x
}
f:av=0
B:if av!=0{goto g
}
Fn4265(m,l0,l1,25)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
return 1
b:Fn4265(m,l0,l1,1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
return 1
e:bj=Fn4303(m,l0,l1)
a=m.M
bk=m.ExcPending
if bk!=0{goto a
}
return bj
h:aG=b-31
if int32(1)<<(uint(aG)%32)&1553!=0{goto C
}
aH=0
D:if aH!=0{goto b
}
if b==101{goto b
}
goto e
g:A=0
aw= *_i32(a,uint32(l0)+16)
ax= *_i32(a,uint32(aw)+8)
if ax==A{goto c
}
ay=ax
B=aw
E:a5= *_i32(a,uint32(B))
az= *_i32(a,uint32(a5+ay<<2-4))
C= *_i32(a,uint32(az)+4)
switch C-113{case 0,29,30,32,41,42,43,44:goto i
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto c
default:}
switch C-44{case 0,9:goto i
default:}
c:aC= *_i32(a,uint32(l0)+16)
a8= *_i32(a,uint32(aC))
a9= *_i32(a,uint32(aC)+8)
D= *_i32(a,uint32(a8+a9<<2-4))
ba= *_i32(a,uint32(D)+4)
switch ba-180{case 0:goto F
default:case 5:goto G
}
j:Fn4265(m,l0,l1,23)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
k:E= *_i32(a,uint32(l0)+16)
F= *_i32(a,uint32(E)+8)
if F!=0{goto H
}
I:e= *_i32(a,uint32(l0)+20)
I= *_i32(a,uint32(e)+8)
if I!=0{goto J
}
l: *_i32(a,uint32(l0)+48)=3186
return 0
s:N=b-178
if 11<uint32(N){goto h
}
O=int32(1)<<(uint(N)%32)
if O&2371==0{goto K
}
ah= *_i32(a,uint32(l0)+16)
t= *_i32(a,uint32(ah)+8)
if t==0{goto m
}
aZ= *_i32(a,uint32(ah))
u=aZ+t<<2-4
ai=t
L:v= *_i32(a,uint32(u))
aj= *_i32(a,uint32(v)+12)
ak= *_i32(a,uint32(v)+4)
if base.B2i32(b==ak)&base.B2i32(aj==2)!=0{am=v
goto M
}
a0=Fn4148(m,ak,aj,64)
a=m.M
if a0!=0{goto m
}
al=ai-1
if al!=0{u=u-4
ai=al
goto L
}
m:am=0
M:if am==0{goto b
}
goto g
K:if O&132==0{goto h
}
P= *_i32(a,uint32(l0)+16)
f= *_i32(a,uint32(P)+8)
if f==0{goto n
}
aJ= *_i32(a,uint32(P))
g=aJ+f<<2-4
Q=f
N:h= *_i32(a,uint32(g))
R= *_i32(a,uint32(h)+12)
S= *_i32(a,uint32(h)+4)
if base.B2i32(b==S)&base.B2i32(R==2)!=0{U=h
goto O
}
aK=Fn4148(m,S,R,64)
a=m.M
if aK!=0{goto n
}
T=Q-1
if T!=0{g=g-4
Q=T
goto N
}
n:U=0
O:if U==0{goto b
}
i=0
V= *_i32(a,uint32(l0)+16)
W= *_i32(a,uint32(V)+8)
if W==i{goto d
}
X=W
j=V
P:aL= *_i32(a,uint32(j))
Y= *_i32(a,uint32(aL+X<<2-4))
k= *_i32(a,uint32(Y)+4)
switch k-113{case 0,29,30,32,41,42,43,44:goto o
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,31,33,34,35,36,37,38,39,40:goto d
default:}
switch k-44{case 0,9:goto o
default:}
d:ab= *_i32(a,uint32(l0)+16)
aO= *_i32(a,uint32(ab))
aP= *_i32(a,uint32(ab)+8)
ac= *_i32(a,uint32(aO+aP<<2-4))
aQ= *_i32(a,uint32(ac)+4)
ad= *_i32(a,uint32(l1)+40)
if aQ==ad{goto Q
}
R:Fn4265(m,l0,l1,23)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
aT= *_i32(a,uint32(l1)+40)
ae=aT
S:c= *_i32(a,uint32(l0)+16)
l= *_i32(a,uint32(c)+8)
if l==0{goto p
}
aU= *_i32(a,uint32(c))
n=aU+l<<2-4
o=l
T:af= *_i32(a,uint32(n))
aV= *_i32(a,uint32(af)+4)
if aV!=ae{goto q
}
aW= *_i32(a,uint32(af)+12)
if aW!=2{goto q
}
*_i32(a,uint32(c)+8)=o-1
p:d= *_i32(a,uint32(l0)+20)
p= *_i32(a,uint32(d)+8)
if p!=0{goto U
}
r: *_i32(a,uint32(l0)+48)=3186
return 1
o:if i==k{goto V
}
W:aN=Fn3750(m,j)
a=m.M
Z= *_i32(a,uint32(l0)+16)
aa= *_i32(a,uint32(Z)+8)
if aa!=0{X=aa
j=Z
goto P
}
goto d
V:aM= *_i32(a,uint32(Y)+12)
if aM==i{goto d
}
goto W
Q:aR= *_i32(a,uint32(ac)+12)
if aR==2{ae=ad
goto S
}
goto R
a:return 0
X: *_i32(a,uint32(c)+8)=0
goto p
q:ag=o-1
if ag!=0{n=n-4
o=ag
goto T
}
goto X
U:aX= *_i32(a,uint32(d))
q=aX+p<<2-4
r=p
Y:aY= *_i32(a,uint32(q))
if aY!=27983344{goto Z
}
*_i32(a,uint32(d)+8)=r-1
goto r
aa: *_i32(a,uint32(d)+8)=s
goto r
Z:s=r-1
if s!=0{q=q-4
r=s
goto Y
}
goto aa
t:ao=base.B2i32(uint32(an)<=10)
goto u
v:ap=b-35
if 6<uint32(ap){goto e
}
if int32(1)<<(uint(ap)%32)&97==0{goto e
}
goto w
y:a2= *_i32(a,uint32(y)+12)
if a2==2{av=y
goto B
}
goto z
i:if A==C{goto ab
}
ac:a7=Fn3750(m,B)
a=m.M
aA= *_i32(a,uint32(l0)+16)
aB= *_i32(a,uint32(aA)+8)
if aB!=0{ay=aB
B=aA
goto E
}
goto c
ab:a6= *_i32(a,uint32(az)+12)
if a6==A{goto c
}
goto ac
G:bc= *_i32(a,uint32(D)+12)
if bc==2{goto k
}
goto j
F:bb= *_i32(a,uint32(D)+12)
if bb!=2{goto j
}
goto k
H:be= *_i32(a,uint32(E))
G=be+F<<2-4
H=F-1
ad:aD= *_i32(a,uint32(G))
bf= *_i32(a,uint32(aD)+4)
switch bf-180{case 0,5:goto ae
default:}
af:aE=H-1
if aE!= -1{G=G-4
H=aE
goto ad
}
aF=0
ag: *_i32(a,uint32(E)+8)=aF
goto I
ae:bg= *_i32(a,uint32(aD)+12)
if bg==2{aF=H
goto ag
}
goto af
J:bh= *_i32(a,uint32(e))
J=bh+I<<2-4
K=I
ah:bi= *_i32(a,uint32(J))
if bi!=27983344{goto ai
}
*_i32(a,uint32(e)+8)=K-1
goto l
aj: *_i32(a,uint32(e)+8)=L
goto l
ai:L=K-1
if L!=0{J=J-4
K=L
goto ah
}
goto aj
C:aH=base.B2i32(uint32(aG)<=10)
goto D
}
func Fn4473(m*base.Module,l0 int32,l1 int32){a:=m.M
var l,aq,d,h,P,ar,r,as,at,Q,R,au,S,s,t,av int32
var aw,T,U,ax,n,V,W,u,ay,az,X,Y,aA,i,v,aB int32
var aC,Z,aa,aD,w,x,y,z,aE,ab,aF,aG,ac,ad,ae,e int32
var f,g,o,aH,af,aI,aJ,p,q,ag,ah,ai,aj,aK,A,B int32
var C,c,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,ak int32
var b,aY,al,D,E,aZ,am,F,a0,an,G,H,a1,ao,I,a2 int32
var a3,J,K,j,k,L,a4,a5,N,a6,O,a7,a8,ap int32
var a9,ba int64
l=0
aq=m.G0
d=aq-16
m.G0=d
*_i64(a,uint32(d)+8)=0
h= *_i32(a,uint32(l0)+28)
if uint32(h-6)<=4294967290{goto l
}
r=l0+48
as=int32(*_u8(a,uint32(l0)+56))
if as==6{goto m
}
Q=1
R=Fn11520(m,r,Q)
a=m.M
au=m.ExcPending
if au!=0{goto b
}
if R==0{p=r
q=Q
goto d
}
S=R
n:s=1
if h==s{goto o
}
t=l0- -64
av=int32(*_u8(a,uint32(l0)+72))
if av==6{goto p
}
T=2
U=Fn11520(m,t,T)
a=m.M
ax=m.ExcPending
if ax!=0{goto b
}
if U==0{p=t
q=T
goto d
}
n=U
q:V=2
W=9836296
if uint32(h)<3{goto r
}
u=l0+80
ay=int32(*_u8(a,uint32(l0)+88))
if ay==6{goto s
}
X=3
Y=Fn11520(m,u,X)
a=m.M
aA=m.ExcPending
if aA!=0{goto b
}
if Y==0{p=u
q=X
goto d
}
i=Y
t:if h==3{e=V
f=i
g=W
goto c
}
v=l0+96
aB=int32(*_u8(a,uint32(l0)+104))
if aB==6{goto u
}
Z=4
aa=Fn11520(m,v,Z)
a=m.M
aD=m.ExcPending
if aD!=0{goto b
}
if aa==0{p=v
q=Z
goto d
}
w=aa
v:x=w+20
y= *_i32(a,uint32(w)+16)
if h!=5{e=y
f=i
g=x
goto c
}
z=l0+112
aE=int32(*_u8(a,uint32(l0)+120))
if aE==4{goto w
}
ab=5
aF=Fn11526(m,z,d+8,ab)
a=m.M
aG=m.ExcPending
if aG!=0{goto b
}
if aF!=0{e=y
f=i
g=x
goto c
}
ac=9
ad=z
ae=ab
x:ag=ac
ah=ad
ai=ae
aj=0
y:Fn11503(m,ag,ai,0,aj,ah)
a=m.M
aK=m.ExcPending
if aK!=0{goto b
}
e:m.G0=d+16
return
f:if j==0{N=k
goto h
}
a4= *_i32(a,uint32(j)+16)
if a4==0{N=k
goto h
}
a5=int32(*_u8(a,uint32(j)+20))
N=base.B2i32(a5&223!=81)&k
h:a6= *(*int32)(unsafe.Add(a,_consts[32]))
ba= *_i64(a,uint32(d)+8)
O=Fn4462(m,S,a6,J,N,L,K,ba)
a=m.M
a7=m.ExcPending
if a7!=0{goto b
}
if O==0{goto e
}
*_i32(a,uint32(l1))=O
a8= *_i32(a,uint32(O)+4)
if a8&64!=0{goto z
}
ap=262
A: *_i32(a,uint32(l1)+8)=ap
goto e
i:c= *(*int32)(unsafe.Add(a,_consts[33]))
aL= *(*int32)(unsafe.Add(a,_consts[34]))
if c==aL{goto B
}
aM= *(*int32)(unsafe.Add(a,_consts[35]))
if c==aM{goto C
}
aN= *(*int32)(unsafe.Add(a,_consts[36]))
if c==aN{goto D
}
aO= *(*int32)(unsafe.Add(a,_consts[37]))
if c==aO{goto E
}
aP= *(*int32)(unsafe.Add(a,_consts[38]))
if c==aP{goto F
}
aQ= *(*int32)(unsafe.Add(a,_consts[39]))
if c==aQ{goto G
}
aR= *(*int32)(unsafe.Add(a,_consts[40]))
if c==aR{goto H
}
aS= *(*int32)(unsafe.Add(a,_consts[41]))
if c==aS{goto I
}
aT= *(*int32)(unsafe.Add(a,_consts[42]))
if c==aT{goto J
}
aU= *(*int32)(unsafe.Add(a,_consts[43]))
if c==aU{goto K
}
aV= *(*int32)(unsafe.Add(a,_consts[44]))
if c==aV{goto L
}
aW=23255220
aX= *(*int32)(unsafe.Add(a,_consts[45]))
if aX==c{goto M
}
ak=0
N:b=ak
a:if b==0{goto O
}
aY= *_i32(a,uint32(b)+16)
al= *(*int32)(unsafe.Add(a,_consts[46]))
if al==0{goto P
}
D=al
E=27819700
Q:aZ= *_i32(a,uint32(D))
if aZ==aY{goto R
}
am= *_i32(a,uint32(E))
if am!=0{D=am
E=E+4
goto Q
}
F=0
j:a0= *_i32(a,uint32(b)+20)
an= *(*int32)(unsafe.Add(a,_consts[46]))
if an==0{goto S
}
G=an
H=27819700
T:a1= *_i32(a,uint32(G))
if a1==a0{goto U
}
ao= *_i32(a,uint32(H))
if ao!=0{G=ao
H=H+4
goto T
}
I=0
k:a2= *_i32(a,uint32(I)+4)
a3=int32(*_u8(a,uint32(a2)))
J=F
K=A
j=B
k=base.B2i32(a3&223!=81)
L=C
goto f
d:ag=9
ah=p
ai=q
aj=4
goto y
c:if n==0{A=e
B=f
C=g
goto i
}
o=Fn4414(m,n,2)
a=m.M
aH=m.ExcPending
if aH!=0{goto b
}
if o==0{goto e
}
af= *_i32(a,uint32(o)+8)
if af==0{goto g
}
if o==23240528{goto g
}
aI=int32(*_u8(a,uint32(af)))
if aI==0{goto g
}
J=o
K=e
j=f
k=s
L=g
goto f
l:P=1
Fn11502(m,P,5)
a=m.M
ar=m.ExcPending
if ar==0{ac=P
ad=l
ae=l
goto x
}
b:return
m:at= *_i32(a,uint32(r))
S=at
goto n
o:A=2
B=l
C=9836296
goto i
p:aw= *_i32(a,uint32(t))
n=aw
goto q
r:e=V
f=l
g=W
goto c
s:az= *_i32(a,uint32(u))
i=az
goto t
u:aC= *_i32(a,uint32(v))
w=aC
goto v
w:a9= *_i64(a,uint32(z))
*_i64(a,uint32(d)+8)=a9
e=y
f=i
g=x
goto c
g: *_i32(a,uint32(d))=n+20
Fn11511(m,2,8856742,d)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto b
}
goto e
B:b=23255276
goto a
C:b=23255164
goto a
D:b=23255192
goto a
E:b=23255304
goto a
F:b=23255332
goto a
G:b=23255136
goto a
H:b=23255108
goto a
I:b=23255248
goto a
J:b=23255416
goto a
K:b=23255360
goto a
L:b=23255388
goto a
M:ak=aW
goto N
O:J=23254548
K=A
j=B
k=s
L=C
goto f
P:F=0
goto j
R:F=D
goto j
S:I=0
goto k
U:I=G
goto k
z:ap=6
goto A
}
func Fn4583(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var g,h,w,x,y,z,A,B,q,ab,ac,C,D,E,F,r int32
var d,c,f,b,e,n,ad,s,o,p,G,H,I,J,K,L int32
var t,ae,af,N,O,P,Q,R,S,T,U,u,ag,ah,V,W int32
var X,v,Y,ai,i,j,Z,aa,k,l int32
g= *_i32(a,uint32(l2)+4)
h= *_i32(a,uint32(l2))
if uint32(g-h)<uint32(l1){goto f
}
if l1==0{k=g
l=h
goto b
}
E=g
F=h
g:r=l0
d=E
c=F
f=l1+1
h:b= *_i32(a,uint32(r))
if uint32(b)<=1105{goto i
}
if uint32(b+-8192)<=1645{e=b<<1+22828496
goto a
}
if uint32(b-12032)<=1245{e=b<<1+22824112
goto a
}
if uint32(b-19712)<=21148{e=b<<1+22811248
goto a
}
if uint32(b-43776)<=11427{e=b<<1+22805424
goto a
}
if uint32(b-63488)<=523{e=b<<1+22788864
goto a
}
if 230<uint32(b-65280){goto e
}
e=b<<1+22786336
a:n=int32(*_u16(a,uint32(e)))
if uint32(n)<41216{goto e
}
if 160<uint32(n&255){goto j
}
e:if uint32(b)<=127{goto k
}
*_i32(a,uint32(l2)+4)=d
*_i32(a,uint32(l2))=c
Fn4757(m,b,3355,l2)
a=m.M
ad=m.ExcPending
if ad!=0{goto c
}
s=f-2
o= *_i32(a,uint32(l2)+4)
p= *_i32(a,uint32(l2))
if uint32(s)<=uint32(o-p){i=o
j=p
goto d
}
G= *_i32(a,uint32(l2)+24)
H=1
I=o-G-20
J=int32(uint32(I)>>(uint(H)%32))
if uint32(s)<uint32(J){goto l
}
K=s
m:L=K+I
t=Fn11479(m,G,H,L,21)
a=m.M
ae=m.ExcPending
if ae!=0{goto c
}
if t==0{k=o
l=p
goto b
}
af= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=t
N=20
O=t+N
i=O+L
j=O+(p-af)-N
d:Z=1
aa=f-Z
if aa!=Z{r=r+4
d=i
c=j
f=aa
goto h
}
k=i
l=j
b: *_i32(a,uint32(l2)+4)=k
*_i32(a,uint32(l2))=l
return
f:w= *_i32(a,uint32(l2)+24)
x=1
y=g-w-20
z=int32(uint32(y)>>(uint(x)%32))
if uint32(l1)<uint32(z){goto n
}
A=l1
o:B=A+y
q=Fn11479(m,w,x,B,21)
a=m.M
ab=m.ExcPending
if ab!=0{goto c
}
if q==0{k=g
l=h
goto b
}
ac= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=q
C=20
D=q+C
E=B+D
F=D+(h-ac)-C
goto g
n:A=z
goto o
c:return
j:if uint32(d-c)<uint32(f){goto p
}
X=d
v=c
q:Y=8
ai=n<<(uint(Y)%32)|int32(uint32(n)>>(uint(Y)%32))
*_u16(a,uint32(v))=uint16(ai)
i=X
j=v+2
goto d
i:e=b<<1+22842656
goto a
k: *_u8(a,uint32(c))=uint8(b)
i=d
j=c+1
goto d
l:K=J
goto m
p:P= *_i32(a,uint32(l2)+24)
Q=1
R=d-P-20
S=int32(uint32(R)>>(uint(Q)%32))
if uint32(f)<uint32(S){goto r
}
T=f
s:U=T+R
u=Fn11479(m,P,Q,U,21)
a=m.M
ag=m.ExcPending
if ag!=0{goto c
}
if u==0{k=d
l=c
goto b
}
ah= *_i32(a,uint32(l2)+24)
*_i32(a,uint32(l2)+24)=u
V=20
W=u+V
X=W+U
v=W+(c-ah)-V
goto q
r:T=S
goto s
}
func Fn5046(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,z,d,c,A,B,C,h,D,E,F,e,f,G,H,I int32
var J,K,L,N,b,i,O,P,Q,j,R,S,T,U,V,W int32
var k,X,Y,Z,aa,ab,l,ac,ad,ae,af,ag,n,ah,ai,aj int32
var ak,al,o,am,an,ao,ap,aq,ar,p,as,at,au,av,aw,q int32
var ax,r,ay,az,s,aA,aB,aC,t,aD,aE,aF,aG,aH,u,aI int32
var aJ,aK,aL,aM,v,aN,aO,aP,aQ,aR,w,aS,aT,aU,aV,aW int32
var g,aX,aY,x,aZ int32
y=m.G0
z=m.G4
if y-z<65536{goto f
}
d=m.G0
c=d+ -64
m.G0=c
A= *_i32(a,uint32(l0)+28)
B=int32(*_u8(a,uint32(l0)+24))
C= *(*int32)(unsafe.Add(a,_consts[47]))
*_i32(a,uint32(c)+52)=C
*_i32(a,uint32(c)+48)=d+ -4
if B==8{goto g
}
h=0
h:D=Fn11539(m,A,h,9242667,d+-16)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D== -1{goto b
}
F= *_i32(a,uint32(c)+60)
e= *_i32(a,uint32(F))
f= *_i32(a,uint32(e-8))
if f==0{goto i
}
J= *_i32(a,uint32(f)+8)
if uint32(J)<=1{goto j
}
b= *_i32(a,uint32(f))
i= *_i32(a,uint32(b))
if i==0{goto k
}
j= *_i32(a,uint32(i))
R= *_i32(a,uint32(j)+864)
S= *_i32(a,uint32(R)+20)
T=m.T0[S].(func(*base.Module,int32)int32)(m,j)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==1{goto l
}
ar= *_i32(a,uint32(b))
p= *_i32(a,uint32(ar))
as= *_i32(a,uint32(p)+864)
at= *_i32(a,uint32(as)+132)
au=m.T0[at].(func(*base.Module,int32)int32)(m,p)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au==0{goto m
}
aw= *_i32(a,uint32(b)+16)
switch aw{case 0:q=28
goto c
case 1:goto n
default:}
o:aB=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if aB&1==0{goto d
}
aC= *_i32(a,uint32(b))
t= *_i32(a,uint32(aC))
aD= *_i32(a,uint32(t)+864)
aE= *_i32(a,uint32(aD)+68)
aF=m.T0[aE].(func(*base.Module,int32)int32)(m,t)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto d
}
aH= *_i32(a,uint32(b))
u= *_i32(a,uint32(aH))
aI= *_i32(a,uint32(u)+864)
aJ= *_i32(a,uint32(aI)+76)
aK=m.T0[aJ].(func(*base.Module,int32)int32)(m,u)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(b))
v= *_i32(a,uint32(aM))
aN= *_i32(a,uint32(v)+864)
aO= *_i32(a,uint32(aN)+68)
aP=m.T0[aO].(func(*base.Module,int32)int32)(m,v)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(b))
w= *_i32(a,uint32(aR))
aS= *_i32(a,uint32(w)+864)
aT= *_i32(a,uint32(aS)+72)
aU=m.T0[aT].(func(*base.Module,int32)int32)(m,w)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
Fn5089(m,aK,aP,aU)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
d: *_i32(a,uint32(l1)+8)=2
b:m.G0=c- -64
return
f:base.Wasm_trap_unreachable()
for{}
g:h=l0+16
goto h
a:return
i:G= *_i32(a,uint32(e)+16)
H= *_i32(a,uint32(G)+4)
*_i32(a,uint32(c))=H
Fn13876(m,0,9048228,c)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
j:K= *_i32(a,uint32(e)+16)
L= *_i32(a,uint32(K)+4)
*_i32(a,uint32(c)+16)=L
Fn13876(m,0,9022407,d+-48)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
goto b
k:O= *_i32(a,uint32(e)+16)
P= *_i32(a,uint32(O)+4)
*_i32(a,uint32(c)+32)=P
Fn13876(m,0,9022407,d+-32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
goto b
l:V=int32(*(*uint8)(unsafe.Add(a,_consts[48])))
if V&1==0{goto e
}
W= *_i32(a,uint32(b))
k= *_i32(a,uint32(W))
X= *_i32(a,uint32(k)+864)
Y= *_i32(a,uint32(X)+68)
Z=m.T0[Y].(func(*base.Module,int32)int32)(m,k)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z==0{goto e
}
ab= *_i32(a,uint32(b))
l= *_i32(a,uint32(ab))
ac= *_i32(a,uint32(l)+864)
ad= *_i32(a,uint32(ac)+76)
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,l)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b))
n= *_i32(a,uint32(ag))
ah= *_i32(a,uint32(n)+864)
ai= *_i32(a,uint32(ah)+68)
aj=m.T0[ai].(func(*base.Module,int32)int32)(m,n)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
al= *_i32(a,uint32(b))
o= *_i32(a,uint32(al))
am= *_i32(a,uint32(o)+864)
an= *_i32(a,uint32(am)+72)
ao=m.T0[an].(func(*base.Module,int32)int32)(m,o)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn5089(m,ae,aj,ao)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
e: *_i32(a,uint32(l1)+8)=2
goto b
m: *_i32(a,uint32(l1)+8)=3
goto b
p:g=Fn11470(m,1,12)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
*_i32(a,uint32(g)+8)=2
*_i32(a,uint32(g))=s
aY= *(*int32)(unsafe.Add(a,_consts[49]))
x=Fn5112(m,aY)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
*_i32(a,uint32(l1)+8)=776
*_i32(a,uint32(l1))=x
*_i32(a,uint32(x-8))=g
goto b
c:ax= *_i32(a,uint32(b))
r= *_i32(a,uint32(ax))
ay= *_i32(a,uint32(r)+864)
az= *_i32(a,uint32(ay+q))
s=m.T0[az].(func(*base.Module,int32)int32)(m,r)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
if s!=0{goto p
}
goto o
n:q=24
goto c
}
func Fn5215(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var o,U,i,y,b,V,W,z,X,p,q,c,Y,Z,A,aa int32
var ab,j,ac,d,ad,r,k,ae,af,B,ag,ah,s,ai,aj,ak int32
var g,al,C,am,D,an,E,ao,ap,F,G,aq,H,ar,I,as int32
var t,u,e,at,au,J,av,aw,l,ax,f,ay,v,n,az,aA int32
var K,aB,aC,w,aD,aE,aF,h,aG,L,aH,N,aI,O,aJ,aK int32
var P,Q,aL,R,S,aM,x,T int32
var aN,aO,aP,aQ int64
_,_=U,aM
if l1==0{goto i
}
o=l0<<2
U=27990356
i= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=i+(o+7)&-8
if o!=0{goto j
}
k:if l0!=0{goto l
}
m:return i
i:return 0
j:base.MemoryCopy(m,i,l1,o)
goto k
l:y=l0
b=i
n:V= *_i32(a,uint32(b))
W= *_i32(a,uint32(V)+8)
z=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(W),int64(61)))
a=m.M
if z==0{goto o
}
X= *_i32(a,uint32(z))
p=X
p:q= *_i32(a,uint32(b))
c= *_i32(a,uint32(q)+8)
if p!=0{goto q
}
ac= *_i32(a,uint32(c)+16)
d=Fn5221(m,c,ac+21)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
r= *_i32(a,uint32(b))
k= *_i32(a,uint32(r)+8)
ae=int32(*_u8(a,uint32(k)+4))
if ae&64!=0{s=r
goto b
}
af= *_i32(a,uint32(k))
B=af-1
*_i32(a,uint32(k))=B
if B!=0{s=r
goto b
}
Fn11415(m,k)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(b))
s=ah
b: *_i32(a,uint32(s)+8)=d
aN= *_i64(a,uint32(d)+8)
if aN==0{goto r
}
g=d
s: *_i32(a,uint32(g))=2
al= *_i32(a,uint32(g)+4)
C=al&512
am=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if am==0{goto t
}
u:E=86
*_i32(a,uint32(g)+4)=E
ao= *_i32(a,uint32(b))
ap= *_i32(a,uint32(ao)+8)
F=ap
G=C|E
v: *_i32(a,uint32(F)+4)=G
aq= *_i32(a,uint32(b))
H=aq
w:ar= *_i32(a,uint32(H)+12)
I=Fn13327(m,27990280,base.I64_rotl(base.I64_extend_i32_u(ar),int64(61)))
a=m.M
if I==0{goto x
}
as= *_i32(a,uint32(I))
t=as
y:u= *_i32(a,uint32(b))
e= *_i32(a,uint32(u)+12)
if t!=0{goto z
}
ax= *_i32(a,uint32(e)+16)
f=Fn5221(m,e,ax+21)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
v= *_i32(a,uint32(b))
n= *_i32(a,uint32(v)+12)
az=int32(*_u8(a,uint32(n)+4))
if az&64!=0{w=v
goto c
}
aA= *_i32(a,uint32(n))
K=aA-1
*_i32(a,uint32(n))=K
if K!=0{w=v
goto c
}
Fn11415(m,n)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(b))
w=aC
c: *_i32(a,uint32(w)+12)=f
aP= *_i64(a,uint32(f)+8)
if aP==0{goto A
}
h=f
B: *_i32(a,uint32(h))=2
aG= *_i32(a,uint32(h)+4)
L=aG&512
aH=int32(*(*uint8)(unsafe.Add(a,_consts[51])))
if aH==0{goto C
}
d:O=86
*_i32(a,uint32(h)+4)=O
aJ= *_i32(a,uint32(b))
aK= *_i32(a,uint32(aJ)+12)
P=aK
Q=L|O
D: *_i32(a,uint32(P)+4)=Q
aL= *_i32(a,uint32(b))
R=aL
E:S=16
aM=27990356
x= *(*int32)(unsafe.Add(a,_consts[50]))
*(*int32)(unsafe.Add(a,_consts[50]))=x+S
base.MemoryCopy(m,x,R,S)
*_i32(a,uint32(b))=x
T=y-1
if T!=0{y=T
b=b+4
goto n
}
goto m
o:p=0
goto p
q:Y=int32(*_u8(a,uint32(c)+4))
if Y&64!=0{j=q
goto e
}
Z= *_i32(a,uint32(c))
A=Z-1
*_i32(a,uint32(c))=A
if A!=0{j=q
goto e
}
Fn11415(m,c)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *_i32(a,uint32(b))
j=ab
e: *_i32(a,uint32(j)+8)=p
H=j
goto w
a:return 0
r:ai= *_i32(a,uint32(d)+16)
aO=Fn13773(m,d+20,ai)
a=m.M
*_i64(a,uint32(d)+8)=aO
aj= *_i32(a,uint32(b))
ak= *_i32(a,uint32(aj)+8)
g=ak
goto s
f:F=g
G=C|342
goto v
t:D= *(*int32)(unsafe.Add(a,_consts[52]))
if D==0{goto f
}
an=int32(*_u8(a,uint32(D)+296))
if an!=1{goto f
}
goto u
x:t=0
goto y
z:at=int32(*_u8(a,uint32(e)+4))
if at&64!=0{l=u
goto g
}
au= *_i32(a,uint32(e))
J=au-1
*_i32(a,uint32(e))=J
if J!=0{l=u
goto g
}
Fn11415(m,e)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(b))
l=aw
g: *_i32(a,uint32(l)+12)=t
R=l
goto E
A:aD= *_i32(a,uint32(f)+16)
aQ=Fn13773(m,f+20,aD)
a=m.M
*_i64(a,uint32(f)+8)=aQ
aE= *_i32(a,uint32(b))
aF= *_i32(a,uint32(aE)+12)
h=aF
goto B
h:P=h
Q=L|342
goto D
C:N= *(*int32)(unsafe.Add(a,_consts[52]))
if N==0{goto h
}
aI=int32(*_u8(a,uint32(N)+296))
if aI!=1{goto h
}
goto d
goto d
}
func Fn5405(m*base.Module,l0 int32,l1 int32){a:=m.M
var E,b,F,G,j,c,H,I,J,e,K,L,N,O,k,P int32
var Q,R,p,S,T,U,V,W,q,l,X,Y,Z,r,aa,ab int32
var ac,ad,ae,s,t,af,u,ag,g,v,ah,d,w,h,x,ai int32
var aj,f,y,z,ak,n,A,al,am,i,an,o,B,ao,C,ap int32
var aq int32
var ar,D,as,at int64
_,_,_,_,_=T,V,ab,ad,ap
E=m.G0
b=E-128
m.G0=b
F= *_i32(a,uint32(l0)+28)
if F!=0{goto e
}
j=0
c=Fn11241(m,8451994,8437053,j,j,j)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(l0)+28)
if I!=0{goto f
}
e= *_i32(a,uint32(l0)+16)
K= *_i32(a,uint32(e-32))
if K==0{goto g
}
if c==0{goto h
}
k=e-16
P= *_i32(a,uint32(k))
Q= *_i32(a,uint32(P)+16)
*_i32(a,uint32(b)+112)=Q
Fn11224(m,c,9607354,b+112)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p= *_i32(a,uint32(k))
S= *_i32(a,uint32(p)+16)
T=Fn11217(m,c,p+20,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=Fn11217(m,c,9843598,1)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
q=e-12
l= *_i32(a,uint32(q))
if l==0{goto c
}
X= *_i32(a,uint32(k))
if l==X{goto c
}
Y= *_i32(a,uint32(l)+16)
*_i32(a,uint32(b)+96)=Y
Fn11224(m,c,9607349,b+96)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r= *_i32(a,uint32(q))
aa= *_i32(a,uint32(r)+16)
ab=Fn11217(m,c,r+20,aa)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn11217(m,c,9843598,1)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
c:s=e-80
t= *_i32(a,uint32(s))
if t!=0{goto i
}
u=0
j: *_i32(a,uint32(b)+80)=u
Fn11224(m,c,9773430,b+80)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
g= *_i32(a,uint32(s))
if g==0{goto d
}
v= *_i32(a,uint32(g)+20)
if v==0{goto d
}
ah= *_i32(a,uint32(g)+16)
d=ah
w=0
h=0
x=v
k:ai=int32(*_u8(a,uint32(g)+8))
if ai&4!=0{goto l
}
aj= *_i32(a,uint32(d)+24)
ar= *_i64(a,uint32(d)+16)
f=aj
D=ar
y=h
z=d+32
m:ak=int32(*_u8(a,uint32(d)+8))
if ak!=0{goto n
}
o:C=x-1
if C!=0{d=z
w=f
h=y
x=C
goto k
}
d:ap=Fn11207(m,c,3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
b:m.G0=b+128
return
e:Fn11501(m)
a=m.M
G=m.ExcPending
if G==0{goto b
}
a:return
f:Fn11501(m)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
goto b
g:L= *_i32(a,uint32(e)+16)
N= *_i32(a,uint32(L)+4)
*_i32(a,uint32(b))=N+20
Fn13876(m,0,9022203,b)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
h: *_i32(a,uint32(l1)+8)=2
goto b
i:af= *_i32(a,uint32(t)+24)
u=af
goto j
l:f=w
D=base.I64_extend_i32_u(h)
y=h+1
z=d+16
goto m
n:n= *_i32(a,uint32(d))
if f!=0{goto p
}
*_i64(a,uint32(b)+48)=D
Fn11224(m,c,9791401,b+48)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
q:as= *_i64(a,uint32(n)+32)
i= *_i32(a,uint32(n)+40)
if i!=0{goto r
}
o=0
s:at= *_i64(a,uint32(n)+64)
if i!=0{goto t
}
B=9844351
u: *_i32(a,uint32(b+32))=B
*_i64(a,uint32(b+36))=base.I64_rotl(at,int64(32))
*_i32(a,uint32(b)+24)=o
*_i32(a,uint32(b)+28)=o
*_i64(a,uint32(b)+16)=as
Fn11224(m,c,9769917,b+16)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto o
p:A= *_i32(a,uint32(f)+16)
*_i32(a,uint32(b)+72)=f+20
*_i32(a,uint32(b)+68)=A
*_i32(a,uint32(b)+64)=A
Fn11224(m,c,9732341,b- -64)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto q
r:an= *_i32(a,uint32(i)+16)
o=an
goto s
t:B=i+20
goto u
}
func Fn5511(m*base.Module,l0 int32,l1 int32,l2 int64)int32{a:=m.M
var I,c,b,J,r,K,L,N,O,s,P,Q,R,S,T,U int32
var V,W,X,Y,Z,aa,ab,ac,t,ad,k,e,ae,u,v,f int32
var af,l,ag,w,ah,x,y,ai,z,aj,A,ak,al,B,am,g int32
var an,n,ao,h,C,i,ap,D,E,j,aq,o,ar,F,as,p int32
var at,q,au,G,H,d int32
var av,aw,ax int64
_,_,_=K,N,S
I=m.G0
c=I-48
m.G0=c
b= *_i32(a,uint32(l0)+4)
J= *_i32(a,uint32(b)+12)
if J!=0{goto g
}
ai=int32(*_u8(a,uint32(b)+59))
if ai!=1{goto d
}
z= *_i32(a,uint32(b))
aj= *_i32(a,uint32(z)+64)
if aj!=b{goto d
}
av= *_i64(a,uint32(l0)+72)
aw=int64(*_i32(a,uint32(b)+40))
if aw<av{goto d
}
A= *_i32(a,uint32(b)+4)
if A!=0{goto h
}
B=z
i:am= *_i32(a,uint32(B))
g=Fn36648(m,am)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
*_i32(a,uint32(b)+4)=g
if g==0{goto j
}
if g==0{goto k
}
ao= *_i32(a,uint32(g)+28)
h=ao
l:if int32(1)<<(uint(h)%32)&4614!=0{goto m
}
C=0
n:if C==0{goto o
}
F= *_i32(a,uint32(b)+4)
if F==0{goto p
}
as= *_i32(a,uint32(F))
p=as
q: *_i32(a,uint32(b)+40)=0
*_i64(a,uint32(l0)+72)=base.I64_extend_i32_s(p)
if p!=0{goto d
}
Fn5509(m,b,0)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
d:q=0
au= *_i32(a,uint32(b)+4)
if au==q{d=q
goto b
}
ax= *_i64(a,uint32(l0)+72)
G= *_i32(a,uint32(b)+40)
if ax<=base.I64_extend_i32_s(G){d=q
goto b
}
H=1
*_i32(a,uint32(b)+40)=G+H
d=H
b:m.G0=c+48
return d
g:r=0
*_i32(a,uint32(c)+44)=r
*_i32(a,uint32(c)+40)=r
switch l1{case 0:goto r
case 1:goto s
case 2:goto t
case 3:goto u
case 4:goto v
case 5:goto w
default:d=0
goto b
}
c:s= *_i32(a,uint32(b)+4)
if s!=0{goto x
}
y:Q= *_i32(a,uint32(b)+12)
R= *_i32(a,uint32(c)+44)
*_i32(a,uint32(c))=R
*_i32(a,uint32(c)+4)=Q
S=Fn13850(m,c+40,0,8620325,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if l1&-2==4{goto z
}
A:W= *_i32(a,uint32(b))
X= *_i32(a,uint32(W))
Y= *_i32(a,uint32(c)+40)
Z=Fn36649(m,X,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(b)+4)=Z
ab= *_i32(a,uint32(c)+40)
Fn11415(m,ab)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
t= *_i32(a,uint32(b)+4)
if t==0{goto B
}
ad= *_i32(a,uint32(t)+28)
k=ad
C:if uint32(k-3)<=4294967293{goto D
}
w= *_i32(a,uint32(b)+4)
if w==0{goto E
}
ah= *_i32(a,uint32(w))
x=ah
F:if x==0{goto G
}
y=1
*_i32(a,uint32(b)+40)=y
d=y
goto b
w: *_i64(a,uint32(c)+32)=l2
N=Fn13850(m,c+44,0,9012584,c+32)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto c
v: *_i64(a,uint32(c)+16)=l2
K=Fn13850(m,c+44,0,9012598,c+16)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
goto c
u: *_i32(a,uint32(c)+44)=9184124
goto c
t: *_i32(a,uint32(c)+44)=9181954
goto c
s: *_i32(a,uint32(c)+44)=9310757
goto c
r: *_i32(a,uint32(c)+44)=9180675
goto c
a:return 0
x:Fn36628(m,s)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+4)=0
goto y
z:U= *_i32(a,uint32(c)+44)
Fn11415(m,U)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
goto A
B:k=7
goto C
D:e=0
ae= *_i32(a,uint32(l0)+64)
u= *_i32(a,uint32(b)+4)
if u==e{l=e
goto e
}
v=u+132
H:f= *_i32(a,uint32(v))
if f==0{l=e
goto e
}
af=int32(*_i8(a,uint32(f)+4))
if 67!=af{v=f
goto H
}
l=f+5
e:Fn5482(m,ae,l0,k,l,0,9121528,664)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=e
goto b
E:x=0
goto F
G:d=0
goto b
h:Fn36628(m,A)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(b)+4)=0
al= *_i32(a,uint32(b))
B=al
goto i
j: *_i64(a,uint32(l0)+72)=0
n=0
*_u8(a,uint32(b)+59)=uint8(n)
*_i32(a,uint32(b)+40)=n
d=n
goto b
k:h=7
goto l
m:C=base.B2i32(uint32(h)<=12)
goto n
o:i=0
ap= *_i32(a,uint32(l0)+64)
D= *_i32(a,uint32(b)+4)
if D==i{o=i
goto f
}
E=D+132
I:j= *_i32(a,uint32(E))
if j==0{o=i
goto f
}
aq=int32(*_i8(a,uint32(j)+4))
if 67!=aq{E=j
goto I
}
o=j+5
f:Fn5482(m,ap,l0,h,o,0,9121528,696)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=i
goto b
p:p=0
goto q
}
func Fn5635(m*base.Module,l0 int32,l1 int32){a:=m.M
var v,b,w,x,y,z,e,f,A,B,C,D,E,F,G,g int32
var H,h,I,J,K,L,N,O,P,Q,i,R,j,S,T,U int32
var V,k,l,W,X,Y,Z,aa,n,o,ab,p,ac,ad,ae,af int32
var ag,q,r,ah,s,ai,aj,ak,c,d,al,am,an,ao int32
var t,u int64
v=m.G0
b=v-112
m.G0=b
*_i32(a,uint32(b)+104)=0
w= *_i32(a,uint32(l0)+28)
x= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+84)=x
*_i32(a,uint32(b)+80)=b+104
*_i32(a,uint32(b)+88)=b+92
y=Fn11534(m,w,9211129,b+80)
a=m.M
z=m.ExcPending
if z!=0{goto a
}
if y==0{goto d
}
J= *_i32(a,uint32(l0)+28)
K= *(*int32)(unsafe.Add(a,_consts[53]))
*_i32(a,uint32(b)+68)=K
*_i32(a,uint32(b)+64)=b+104
*_i32(a,uint32(b)+72)=b+96
L=Fn11534(m,J,8805101,b- -64)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if L==0{goto e
}
T= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+48)=b+92
U=Fn11534(m,T,9223099,b+48)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U==0{goto f
}
ad= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+32)=b+96
ae=Fn11534(m,ad,8805266,b+32)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
if ae==0{goto g
}
aj= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+16)=aj
Fn13879(m,8758811,b+16)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
b:m.G0=b+112
return
c:al= *_i32(a,uint32(d))
am=Fn36695(m,al,c)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am== -1{goto h
}
*_i32(a,uint32(l1)+8)=3
goto b
a:return
d:e= *_i32(a,uint32(b)+92)
f=e+20
A=Fn37980(m,f,b+96,10)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
C= *_i32(a,uint32(b)+96)
D= *_i32(a,uint32(e)+16)
if C!=f+D{goto i
}
F= *_i32(a,uint32(b)+104)
G= *_i32(a,uint32(F))
g=G-16
H= *_i32(a,uint32(g))
if H!=0{c=A
d=g
goto c
}
h=0
Fn13876(m,h,9048978,h)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
goto b
i:Fn13880(m,9047217,0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
goto b
e:t= *_i64(a,uint32(b)+96)
if t<=0{goto j
}
P= *_i32(a,uint32(b)+104)
Q= *_i32(a,uint32(P))
i=Q-16
R= *_i32(a,uint32(i))
if R!=0{goto k
}
j=0
Fn13876(m,j,9048978,j)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
goto b
j:Fn13880(m,9047217,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
k:c=base.I32_wrap_i64(t)
d=i
goto c
f:k= *_i32(a,uint32(b)+92)
l=k+20
W=Fn37980(m,l,b+108,10)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(b)+108)
Z= *_i32(a,uint32(k)+16)
if Y!=l+Z{goto l
}
n= *(*int32)(unsafe.Add(a,_consts[54]))
o=0
Fn10898(m,o,8192,9042920,o)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if n!=0{goto m
}
p=0
Fn13876(m,p,8505735,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
goto b
l:Fn13880(m,9047217,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto b
m:c=W
d=n-16
goto c
g:u= *_i64(a,uint32(b)+96)
if u<=0{goto n
}
q= *(*int32)(unsafe.Add(a,_consts[54]))
r=0
Fn10898(m,r,8192,9042920,r)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if q!=0{goto o
}
s=0
Fn13876(m,s,8505735,s)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto b
n:Fn13880(m,9047217,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto b
o:c=base.I32_wrap_i64(u)
d=q-16
goto c
h: *_i32(a,uint32(b))=c
Fn10898(m,0,2,8444956,b)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
}
func Fn5881(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var G,e,i,f,g,j,H,I,J,K,L,N,x,c,O,k int32
var P,Q,y,R,q,S,T,U,r,V,z,s,A,l,n,B int32
var W,X,C,t,D,u,o,Y,Z,aa,ab,v,E,ac,ad,ae int32
var af,ag,ah,ai,aj,ak,al,b,p,am,an,ao,ap,h int32
var aq,ar,as,at,au,F,av,aw,w,ax,d int64
_,_,_=S,ai,av
G=m.G0
e=G-48
m.G0=e
i= *_i32(a,uint32(l1)+12)
f= *_i32(a,uint32(l0))
g= *_i32(a,uint32(f)+48)
j= *_i32(a,uint32(g)+16)
if uint32(j)<15{goto e
}
aq= *_i64(a,uint32(g)+20)
ar= *_i64(a,uint32(g+27))
if aq^7867277767369846830|(ar^7022344802737087853)!=0{goto e
}
if j==19{goto i
}
if uint32(j)<31{goto c
}
K= *_i32(a,uint32(f)+104)
L=Fn13251(m,K+40,g+36,j-30)
a=m.M
if L!=0{goto c
}
h=1
b:m.G0=e+48
return h
e:N=int32(*_u8(a,uint32(f)+122))
if N&2==0{goto j
}
*_i32(a,uint32(e)+16)=g
x=0
c=Fn13852(m,x,8748747,e+16)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
k=f+24
P=int32(*_u8(a,uint32(k)+8))
if P!=0{goto k
}
Q= *_i32(a,uint32(k)+16)
y=base.B2i32(Q!=0)
l:R= *_i32(a,uint32(f)+104)
q=R+40
if y==0{goto m
}
F= *_i64(a,uint32(c)+8)
if F==0{goto n
}
w=F
o:r= *_i32(a,uint32(q)+16)
V= *_i32(a,uint32(q)+12)
z= *_i32(a,uint32(r+(V|base.I32_wrap_i64(w))<<2))
if z== -1{goto p
}
s=z+r
A= *_i32(a,uint32(s)+24)
if A==c{u=s
goto f
}
l=s
n=A
q:ax= *_i64(a,uint32(l)+16)
if ax!=w{goto d
}
if n==0{goto d
}
B= *_i32(a,uint32(n)+16)
W= *_i32(a,uint32(c)+16)
if B!=W{goto d
}
X=Fn37983(m,n+20,c+20,B)
a=m.M
if X==0{u=l
goto f
}
d:C= *_i32(a,uint32(l)+12)
if C== -1{goto r
}
t=C+r
D= *_i32(a,uint32(t)+24)
if D!=c{l=t
n=D
goto q
}
u=t
f:o=u
g:if o!=0{goto s
}
v= *_i32(a,uint32(f)+104)
*_i32(a,uint32(e)+40)=13
*_i32(a,uint32(e)+32)=0
E=Fn13284(m,v+40,c,e+32)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if E!=0{goto t
}
Fn11415(m,c)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah= *_i32(a,uint32(f)+48)
*_i32(a,uint32(e))=ah+20
ai=Fn13850(m,i,0,9592179,e)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
h=2
goto b
c:h=0
goto b
i:as= *_i64(a,uint32(g)+20)
at= *_i64(a,uint32(g+28))
au= *_i64(a,uint32(g+31))
if as^7867277767369846830|(at^3342080360130376805)|(au^7955998168069726564)!=0{goto c
}
H= *_i32(a,uint32(f)+104)
I=Fn5880(m,H+240,f,i)
a=m.M
J=m.ExcPending
if J==0{h=I
goto b
}
a:return 0
j:h=0
goto b
k:y=1
goto l
m:S=Fn13309(m,q,c)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
Fn11415(m,c)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
h=x
goto b
n:av=Fn13772(m,c)
a=m.M
aw= *_i64(a,uint32(c)+8)
w=aw
goto o
p:o=0
goto g
r:o=0
goto g
s:Y= *_i32(a,uint32(o))
Z=Fn5880(m,k,Y,i)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn11415(m,c)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
h=Z
goto b
h: *_i32(a,uint32(E))=b
d=0
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+24)=d
*_i64(a,uint32(b)+16)=d
*_i64(a,uint32(b)+8)=d
*_i64(a,uint32(b))=d
*_i64(a,uint32(b)+52)=d
*_i32(a,uint32(b)+48)=c
*_i64(a,uint32(b)+60)=d
*_i64(a,uint32(b)+68)=d
*_i64(a,uint32(b)+76)=d
*_i64(a,uint32(b)+84)=d
*_i64(a,uint32(b)+92)=d
p=0
*_i32(a,uint32(b)+100)=p
*_i64(a,uint32(b)+113)=d
am=48
*_u8(a,uint32(b)+112)=uint8(am)
*_i32(a,uint32(b)+108)=p
*_i32(a,uint32(b)+104)=v
*_u8(a,uint32(b)+121)=uint8(p)
*_i32(a,uint32(b)+124)=p
an=64
*_u16(a,uint32(b)+122)=uint16(an)
ao=Fn5880(m,k,b,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
h=ao
goto b
u:ak=Fn11445(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
b=ak
goto h
t:ad=int32(*_u8(a,uint32(v)+44))
if ad&128==0{goto u
}
ae=Fn11413(m,128)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
b=ae
goto h
}
func Fn6291(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,c,I,J,b,K,t,L,g,N,O,P,Q,R,S,T int32
var d,i,U,u,V,v,W,X,Y,n,w,Z,aa,ab,ac,x int32
var ad,ae,af,j,ag,y,z,o,e,p,h,A,q,B,C,k int32
var l,D,E,ah,ai,aj,r,ak,al,f,am,an,F,ao,s,ap int32
var G,aq int32
_=ae
H=m.G0
c=H-16
m.G0=c
I=int32(*_u8(a,uint32(l0)+24))
if I==8{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=c+16
return
h:K=int32(*_u16(a,uint32(b)+148))
if K!=0{goto i
}
g= *_i32(a,uint32(b)+140)
if g!=0{goto j
}
*_i32(a,uint32(c)+8)=0
P=Fn6590(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P<0{goto k
}
S=Fn6349(m,l0,l1,b,9241317,c,c+4,0,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S== -1{goto l
}
d= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
U=int32(*_u8(a,uint32(b)+148))
if U&2!=0{goto m
}
Z=Fn6489(m,b,i,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if 0<=Z{goto d
}
Fn11415(m,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
f:J= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(J-8))
if b!=0{goto h
}
goto g
i:t=0
Fn10898(m,t,1,9601586,t)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l1)+8)=2
goto a
}
b:return
j: *_i32(a,uint32(l1))=g
N=int32(*_u8(a,uint32(g)+4))
if N&64==0{O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
k:Fn6055(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
l: *_i32(a,uint32(l1)+8)=2
goto a
d:Fn11415(m,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
x=int32(*_u16(a,uint32(b)+148))
if x==0{goto n
}
if x&2!=0{goto e
}
j=Fn6501(m,b,c+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if j!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto a
m:u= *_i32(a,uint32(b)+164)
if u!=0{goto q
}
r:Fn13748(m,b+164,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(b)+164)
Y= *_i32(a,uint32(b)+168)
n=Y
w=X
s:if d!=0{goto t
}
u: *_i32(a,uint32(b)+168)=d+n
goto d
q:V= *_i32(a,uint32(b)+172)
v= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(V-v){n=v
w=u
goto s
}
goto r
t:base.MemoryCopy(m,n+w,i,d)
goto u
n:ad= *_i32(a,uint32(c)+8)
ae=Fn6559(m,l0,l1,b,0,ad)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
e:aj= *_i32(a,uint32(c)+8)
r=Fn6595(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(r)+8)=aj
*_i32(a,uint32(r))=4616
al=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(r)+4)=uint8(al)
f= *_i32(a,uint32(l0)+16)
am=int32(*_u8(a,uint32(l0)+24))
if am!=10{goto v
}
s= *_i32(a,uint32(f)+8)
ap= *_i32(a,uint32(f)+12)
G= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=G
*_i32(a,uint32(l1)+4)=ap
*_i32(a,uint32(l1))=s
if G&65280==0{goto a
}
aq= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aq+1
goto a
o:y=9314852
z=int32(*_u8(a,uint32(j)))
if z==0{goto w
}
o=j+1
e=y
p=6
h=z
x:A=int32(*_u8(a,uint32(e)))
if h!=A{k=e
l=h
goto c
}
if A==0{k=e
l=h
goto c
}
if p==0{k=e
l=h
goto c
}
q=1
B=e+q
C=int32(*_u8(a,uint32(o)))
if C!=0{o=o+q
e=B
p=p-q
h=C
goto x
}
k=B
l=0
c:D=k
E=l
y:ah=int32(*_u8(a,uint32(D)))
Fn11415(m,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if E-ah==0{goto e
}
goto p
w:D=y
E=0
goto y
v:an= *_i32(a,uint32(l0)+20)
F= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=F
*_i32(a,uint32(l1)+4)=an
*_i32(a,uint32(l1))=f
if F&65280==0{goto a
}
ao= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ao+1
goto a
}
func Fn6292(m*base.Module,l0 int32,l1 int32){a:=m.M
var H,c,I,J,b,K,t,L,g,N,O,P,Q,R,S,T int32
var d,i,U,u,V,v,W,X,Y,n,w,Z,aa,ab,ac,x int32
var ad,ae,af,j,ag,y,z,o,e,p,h,A,q,B,C,k int32
var l,D,E,ah,ai,aj,r,ak,al,f,am,an,F,ao,s,ap int32
var G,aq int32
_=ae
H=m.G0
c=H-16
m.G0=c
I=int32(*_u8(a,uint32(l0)+24))
if I==8{goto f
}
g: *_i32(a,uint32(l1)+8)=2
a:m.G0=c+16
return
h:K=int32(*_u16(a,uint32(b)+148))
if K!=0{goto i
}
g= *_i32(a,uint32(b)+144)
if g!=0{goto j
}
*_i32(a,uint32(c)+8)=0
P=Fn6590(m,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto b
}
if P<0{goto k
}
S=Fn6349(m,l0,l1,b,9241317,c,c+4,0,c+8)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
if S== -1{goto l
}
d= *_i32(a,uint32(c)+4)
i= *_i32(a,uint32(c))
U=int32(*_u8(a,uint32(b)+148))
if U&2!=0{goto m
}
Z=Fn6489(m,b,i,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
if 0<=Z{goto d
}
Fn11415(m,i)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
f:J= *_i32(a,uint32(l0)+16)
b= *_i32(a,uint32(J-8))
if b!=0{goto h
}
goto g
i:t=0
Fn10898(m,t,1,9601534,t)
a=m.M
L=m.ExcPending
if L==0{*_i32(a,uint32(l1)+8)=2
goto a
}
b:return
j: *_i32(a,uint32(l1))=g
N=int32(*_u8(a,uint32(g)+4))
if N&64==0{O= *_i32(a,uint32(g))
*_i32(a,uint32(g))=O+1
*_i32(a,uint32(l1)+8)=262
goto a
}
*_i32(a,uint32(l1)+8)=6
goto a
k:Fn6055(m,b)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
*_i32(a,uint32(l1)+8)=2
goto a
l: *_i32(a,uint32(l1)+8)=2
goto a
d:Fn11415(m,i)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
x=int32(*_u16(a,uint32(b)+148))
if x==0{goto n
}
if x&2!=0{goto e
}
j=Fn6501(m,b,c+12)
a=m.M
ag=m.ExcPending
if ag!=0{goto b
}
if j!=0{goto o
}
p: *_i32(a,uint32(l1)+8)=2
goto a
m:u= *_i32(a,uint32(b)+164)
if u!=0{goto q
}
r:Fn13748(m,b+164,d)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
X= *_i32(a,uint32(b)+164)
Y= *_i32(a,uint32(b)+168)
n=Y
w=X
s:if d!=0{goto t
}
u: *_i32(a,uint32(b)+168)=d+n
goto d
q:V= *_i32(a,uint32(b)+172)
v= *_i32(a,uint32(b)+168)
if uint32(d)<uint32(V-v){n=v
w=u
goto s
}
goto r
t:base.MemoryCopy(m,n+w,i,d)
goto u
n:ad= *_i32(a,uint32(c)+8)
ae=Fn6562(m,l0,l1,b,0,ad)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
goto a
e:aj= *_i32(a,uint32(c)+8)
r=Fn6595(m,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto b
}
*_i32(a,uint32(r)+8)=aj
*_i32(a,uint32(r))=4617
al=int32(*_u8(a,uint32(b)+200))
*_u8(a,uint32(r)+4)=uint8(al)
f= *_i32(a,uint32(l0)+16)
am=int32(*_u8(a,uint32(l0)+24))
if am!=10{goto v
}
s= *_i32(a,uint32(f)+8)
ap= *_i32(a,uint32(f)+12)
G= *_i32(a,uint32(f)+16)
*_i32(a,uint32(l1)+8)=G
*_i32(a,uint32(l1)+4)=ap
*_i32(a,uint32(l1))=s
if G&65280==0{goto a
}
aq= *_i32(a,uint32(s))
*_i32(a,uint32(s))=aq+1
goto a
o:y=9314852
z=int32(*_u8(a,uint32(j)))
if z==0{goto w
}
o=j+1
e=y
p=6
h=z
x:A=int32(*_u8(a,uint32(e)))
if h!=A{k=e
l=h
goto c
}
if A==0{k=e
l=h
goto c
}
if p==0{k=e
l=h
goto c
}
q=1
B=e+q
C=int32(*_u8(a,uint32(o)))
if C!=0{o=o+q
e=B
p=p-q
h=C
goto x
}
k=B
l=0
c:D=k
E=l
y:ah=int32(*_u8(a,uint32(D)))
Fn11415(m,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto b
}
if E-ah==0{goto e
}
goto p
w:D=y
E=0
goto y
v:an= *_i32(a,uint32(l0)+20)
F= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l1)+8)=F
*_i32(a,uint32(l1)+4)=an
*_i32(a,uint32(l1))=f
if F&65280==0{goto a
}
ao= *_i32(a,uint32(f))
*_i32(a,uint32(f))=ao+1
goto a
}
func Fn6351(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,aM,g,L,N,O,h,i,P,aN,Q,aO,R,j,S,k int32
var T,aP,l,n,U,V,o,p,W,aQ,X,aR,Y,q,Z,r int32
var aa,aS,s,t,ab,ac,u,v,ad,aT,ae,aU,af,w,ag,x int32
var ah,aV,ai,aj,ak,al,y,z,am,aW,an,aX,ao,A,ap,B int32
var aY,aZ,aq,e,a0,f,a1,a2,a3,a4,d,a5,a6,ar,a7,as int32
var a8,at,a9,ba,bb,bc,bd,be,bf,au,bg,bh,bi,C,av,aw int32
var ax,D,E,ay,bj,az,bk,aA,F,aB,G,aC,bl,aD,aE,aF int32
var aG,H,I,aH,bm,aI,bn,aJ,J,aK,K,bo,bp,aL,bq,br int32
var bs,bt,b int32
c=0
aM=int32(*_u8(a,uint32(l2)+8))
if aM!=6{b=c
goto b
}
g= *_i32(a,uint32(l2))
L= *_i32(a,uint32(g)+16)
if L==4{goto m
}
l=L
n=g
n:if l==5{goto o
}
s=l
t=n
p:if s==4{goto q
}
ai=t
aj=s
r:if aj!=6{b=c
goto b
}
ak=ai+20
al=8533544
if ak==al{goto s
}
y=ak
z=al
am=6
t:aW=int32(*_u8(a,uint32(y)))
an=int32(*_u8(a,uint32(aW)+uint32(_consts[55])))
aX=int32(*_u8(a,uint32(z)))
ao=int32(*_u8(a,uint32(aX)+uint32(_consts[55])))
if an==ao{goto u
}
B=an-ao
e:if l1<2{b=c
goto b
}
if B!=0{b=c
goto b
}
Fn6483(m,l0,l1,9186677,6)
a=m.M
aY=m.ExcPending
if aY!=0{goto a
}
Fn6484(m,l0,9206186,6)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
aq=l1-1
e=l2+16
v:a0=int32(*_u8(a,uint32(e+8)))
if a0==6{goto w
}
a3=Fn13655(m,e)
a=m.M
a4=m.ExcPending
if a4!=0{goto a
}
d=a3
f:a5= *_i32(a,uint32(d)+16)
Fn6484(m,l0,d+20,a5)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
ar= *_i32(a,uint32(d)+4)
if ar&64!=0{goto d
}
a7= *_i32(a,uint32(d))
as=a7-1
*_i32(a,uint32(d))=as
if as!=0{goto d
}
if ar&128!=0{goto x
}
Fn11415(m,d)
a=m.M
a8=m.ExcPending
if a8!=0{goto a
}
d:at=aq-1
if at!=0{aq=at
e=e+16
goto v
}
c:b=l0
b:return b
y:if 2<=l1{goto z
}
Fn6483(m,l0,l1,9186677,6)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn6484(m,l0,9274479,5)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
goto c
A:if l1<2{b=c
goto b
}
bb=int32(*_u8(a,uint32(l2)+24))
if bb!=6{b=c
goto b
}
bc= *_i32(a,uint32(l2)+16)
bd= *_i32(a,uint32(bc)+16)
if bd==0{b=c
goto b
}
Fn6483(m,l0,l1,9186677,6)
a=m.M
be=m.ExcPending
if be!=0{goto a
}
Fn6484(m,l0,9319497,4)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
au= *_i32(a,uint32(l2)+16)
bg= *_i32(a,uint32(au)+16)
Fn6484(m,l0,au+20,bg)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
goto c
B:Fn6483(m,l0,l1,9186677,6)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
Fn6484(m,l0,9261199,4)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
goto c
m:N=g+20
O=8794616
if N==O{goto C
}
h=N
i=O
P=4
D:aN=int32(*_u8(a,uint32(h)))
Q=int32(*_u8(a,uint32(aN)+uint32(_consts[55])))
aO=int32(*_u8(a,uint32(i)))
R=int32(*_u8(a,uint32(aO)+uint32(_consts[55])))
if Q==R{goto E
}
k=Q-R
g:if k==0{goto B
}
T= *_i32(a,uint32(l2))
aP= *_i32(a,uint32(T)+16)
l=aP
n=T
goto n
C:k=0
goto g
F:k=0
goto g
E:j=1
S=P-j
if S!=0{h=h+j
i=i+j
P=S
goto D
}
goto F
o:U=n+20
V=8828786
if U==V{goto G
}
o=U
p=V
W=5
H:aQ=int32(*_u8(a,uint32(o)))
X=int32(*_u8(a,uint32(aQ)+uint32(_consts[55])))
aR=int32(*_u8(a,uint32(p)))
Y=int32(*_u8(a,uint32(aR)+uint32(_consts[55])))
if X==Y{goto I
}
r=X-Y
h:if r==0{goto y
}
aa= *_i32(a,uint32(l2))
aS= *_i32(a,uint32(aa)+16)
s=aS
t=aa
goto p
G:r=0
goto h
J:r=0
goto h
I:q=1
Z=W-q
if Z!=0{o=o+q
p=p+q
W=Z
goto H
}
goto J
q:ab=t+20
ac=9077855
if ab==ac{goto K
}
u=ab
v=ac
ad=4
L:aT=int32(*_u8(a,uint32(u)))
ae=int32(*_u8(a,uint32(aT)+uint32(_consts[55])))
aU=int32(*_u8(a,uint32(v)))
af=int32(*_u8(a,uint32(aU)+uint32(_consts[55])))
if ae==af{goto M
}
x=ae-af
i:if x==0{goto A
}
ah= *_i32(a,uint32(l2))
aV= *_i32(a,uint32(ah)+16)
ai=ah
aj=aV
goto r
K:x=0
goto i
N:x=0
goto i
M:w=1
ag=ad-w
if ag!=0{u=u+w
v=v+w
ad=ag
goto L
}
goto N
s:B=0
goto e
O:B=0
goto e
u:A=1
ap=am-A
if ap!=0{y=y+A
z=z+A
am=ap
goto t
}
goto O
a:return 0
w:f= *_i32(a,uint32(e))
a1=int32(*_u8(a,uint32(f)+4))
if a1&64!=0{d=f
goto f
}
a2= *_i32(a,uint32(f))
*_i32(a,uint32(f))=a2+1
d=f
goto f
x:Fn38023(m,d)
a=m.M
goto d
z:bi=int32(*_u8(a,uint32(l2)+24))
if bi!=6{b=c
goto b
}
C= *_i32(a,uint32(l2)+16)
av= *_i32(a,uint32(C)+16)
if av==4{goto P
}
aD=C
aE=av
Q:if aE!=5{b=c
goto b
}
aF=aD+20
aG=9108513
if aF==aG{goto R
}
H=aF
I=aG
aH=5
S:bm=int32(*_u8(a,uint32(H)))
aI=int32(*_u8(a,uint32(bm)+uint32(_consts[55])))
bn=int32(*_u8(a,uint32(I)))
aJ=int32(*_u8(a,uint32(bn)+uint32(_consts[55])))
if aI==aJ{goto T
}
K=aI-aJ
j:if K!=0{b=c
goto b
}
U:Fn6483(m,l0,l1,9186677,6)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
Fn6484(m,l0,9274479,5)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
aL= *_i32(a,uint32(l2)+16)
bq= *_i32(a,uint32(aL)+16)
Fn6484(m,l0,aL+20,bq)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
goto c
P:aw=C+20
ax=9108538
if aw==ax{goto V
}
D=aw
E=ax
ay=4
W:bj=int32(*_u8(a,uint32(D)))
az=int32(*_u8(a,uint32(bj)+uint32(_consts[55])))
bk=int32(*_u8(a,uint32(E)))
aA=int32(*_u8(a,uint32(bk)+uint32(_consts[55])))
if az==aA{goto X
}
G=az-aA
k:if G==0{goto U
}
aC= *_i32(a,uint32(l2)+16)
bl= *_i32(a,uint32(aC)+16)
aD=aC
aE=bl
goto Q
V:G=0
goto k
Y:G=0
goto k
X:F=1
aB=ay-F
if aB!=0{D=D+F
E=E+F
ay=aB
goto W
}
goto Y
R:K=0
goto j
l:K=0
goto j
T:J=1
aK=aH-J
if aK!=0{H=H+J
I=I+J
aH=aK
goto S
}
goto l
goto l
}
func Fn6392(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var g,bb,b,bc,bd,be,ap,aq,N,ar,bf,as,at,i,j,k int32
var bg,bh,f,au,O,bi,w,bj,av,aw,ax,P,l,Q,n,R int32
var bk,bl,S,ay,az,aA,y,z,bm,bn,bo,aB,aC,T,o,U int32
var p,V,bp,bq,W,aD,aE,aF,A,B,br,bs,bt,aG,aH,aI int32
var X,q,Y,r,Z,bu,bv,aa,aJ,aK,aL,C,D,bw,bx,by int32
var aM,aN,ab,s,ac,t,ad,bz,bA,ae,aO,aP,aQ,E,F,bB int32
var bC,bD,aR,bE,aS,bF,aT,aU,af,u,ag,v,ah,bG,bH,ai int32
var aV,aW,aX,G,H,bI,bJ,bK,aY,bL,aZ,a0,aj,ak,a1,bM int32
var a2,bN,a3,al,a4,am,a5,bO,bP,c,d,a6,a7,bQ,a8,a9 int32
var ba,I,J,x,K,bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,an int32
var ao,h,b1,b2,e,L int64
g=0
bb=m.G0
b=bb-48
m.G0=b
*_i32(a,uint32(b)+40)=g
*_i64(a,uint32(b)+32)=0
*_i32(a,uint32(b)+24)=g
bc= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+8)=b+24
*_i32(a,uint32(b)+4)=b+20
*_i32(a,uint32(b))=b+28
bd=Fn11538(m,bc,9140591,b)
a=m.M
be=m.ExcPending
if be!=0{goto b
}
if bd== -1{an= -1
goto k
}
ap=1
ao= -1
aq= *_i32(a,uint32(b)+24)
if aq==0{I=ap
J=g
x=g
L=ao
K=g
goto c
}
N= *_i32(a,uint32(aq))
ar= *_i32(a,uint32(N)+20)
if ar==0{I=ap
J=g
x=g
L=ao
K=g
goto c
}
bf= *_i32(a,uint32(N)+16)
as=g
at=ar
i=g
h=ao
j=g
k=bf
n:bg=int32(*_u8(a,uint32(N)+8))
if bg&4!=0{goto o
}
bh= *_i32(a,uint32(k)+24)
f=bh
au=k+32
p:O=int32(*_u8(a,uint32(k)+8))
if O==0{c=i
e=h
d=j
goto a
}
if f!=0{goto q
}
if O!=6{c=i
e=h
d=j
goto a
}
aY= *_i32(a,uint32(k))
bL= *_i32(a,uint32(aY)+16)
if bL!=7{c=i
e=h
d=j
goto a
}
aZ=aY+20
a0=9182724
if aZ==a0{goto r
}
aj=aZ
ak=a0
a1=7
s:bM=int32(*_u8(a,uint32(aj)))
a2=int32(*_u8(a,uint32(bM)+uint32(_consts[55])))
bN=int32(*_u8(a,uint32(ak)))
a3=int32(*_u8(a,uint32(bN)+uint32(_consts[55])))
if a2==a3{goto t
}
am=a2-a3
l:if am!=0{c=i
e=h
d=j
goto a
}
a5=k
u:bO=Fn13668(m,a5)
a=m.M
bP=m.ExcPending
if bP!=0{goto b
}
c=0
e=h
d=bO
a:a6=at-1
if a6!=0{as=f
at=a6
i=c
h=e
j=d
k=au
goto n
}
if c==0{goto m
}
if 0<e{goto m
}
a7=0
Fn10898(m,a7,2,9426695,a7)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto b
}
an= -1
k:m.G0=b+48
return an
b:return 0
c:Fn6483(m,b+32,I,9174659,5)
a=m.M
bR=m.ExcPending
if bR!=0{goto b
}
bS= *_i32(a,uint32(b)+28)
bT= *_i32(a,uint32(b)+20)
Fn6525(m,b+32,bS,bT,l1,l4)
a=m.M
bU=m.ExcPending
if bU!=0{goto b
}
if J!=0{goto v
}
if K&1==0{goto e
}
Fn6484(m,b+32,9182724,7)
a=m.M
bY=m.ExcPending
if bY!=0{goto b
}
e:bZ= *_i32(a,uint32(b)+32)
*_i32(a,uint32(l2))=bZ
b0= *_i32(a,uint32(b)+36)
*_i32(a,uint32(l3))=b0
an=0
goto k
o:f=as
au=k+16
goto p
q:if O==10{goto w
}
w=k
x:bj= *_i32(a,uint32(f)+16)
switch bj-2{case 0:goto y
default:c=i
e=h
d=j
goto a
case 2:goto z
case 5:goto A
}
w:bi= *_i32(a,uint32(k))
w=bi+8
goto x
A:aT=9182724
aU=int32(*_u8(a,uint32(f+20)))
if aU!=0{goto B
}
aX=aT
C:G=aX
H=0
f:bI=Fn37838(m,H)
a=m.M
bJ=int32(*_u8(a,uint32(G)))
bK=Fn37838(m,bJ)
a=m.M
if bI-bK==0{a5=w
goto u
}
c=i
e=h
d=j
goto a
d:aR=f+20
bE=int32(*_u8(a,uint32(w)+8))
if bE==4{goto D
}
aS=0
b2=Fn13641(m,w,aS)
a=m.M
bF=m.ExcPending
if bF!=0{goto b
}
c=aR
e=b2
d=aS
goto a
z:aG=f+20
aH=9197455
aI=int32(*_u8(a,uint32(aG)))
if aI!=0{goto E
}
aL=aH
F:C=aL
D=0
g:bw=Fn37838(m,D)
a=m.M
bx=int32(*_u8(a,uint32(C)))
by=Fn37838(m,bx)
a=m.M
if bw-by==0{goto d
}
aM=9197450
aN=int32(*_u8(a,uint32(aG)))
if aN!=0{goto G
}
aQ=aM
H:E=aQ
F=0
h:bB=Fn37838(m,F)
a=m.M
bC=int32(*_u8(a,uint32(E)))
bD=Fn37838(m,bC)
a=m.M
if bB-bD!=0{c=i
e=h
d=j
goto a
}
goto d
y:av=f+20
aw=9175169
ax=int32(*_u8(a,uint32(av)))
if ax!=0{goto I
}
aA=aw
J:y=aA
z=0
i:bm=Fn37838(m,z)
a=m.M
bn=int32(*_u8(a,uint32(y)))
bo=Fn37838(m,bn)
a=m.M
if bm-bo==0{goto d
}
aB=9174012
aC=int32(*_u8(a,uint32(av)))
if aC!=0{goto K
}
aF=aB
L:A=aF
B=0
j:br=Fn37838(m,B)
a=m.M
bs=int32(*_u8(a,uint32(A)))
bt=Fn37838(m,bs)
a=m.M
if br-bt==0{goto d
}
c=i
e=h
d=j
goto a
I:P=f+21
l=aw
Q=1
n=ax
M:R=int32(*_u8(a,uint32(l)))
if R==0{y=l
z=n
goto i
}
if Q==0{y=l
z=n
goto i
}
if n!=R{goto N
}
O:S=1
ay=l+S
az=int32(*_u8(a,uint32(P)))
if az!=0{P=P+S
l=ay
Q=Q-S
n=az
goto M
}
aA=ay
goto J
N:bk=Fn37838(m,n)
a=m.M
bl=Fn37838(m,R)
a=m.M
if bk!=bl{y=l
z=n
goto i
}
goto O
K:T=f+21
o=aB
U=1
p=aC
P:V=int32(*_u8(a,uint32(o)))
if V==0{A=o
B=p
goto j
}
if U==0{A=o
B=p
goto j
}
if p!=V{goto Q
}
R:W=1
aD=o+W
aE=int32(*_u8(a,uint32(T)))
if aE!=0{T=T+W
o=aD
U=U-W
p=aE
goto P
}
aF=aD
goto L
Q:bp=Fn37838(m,p)
a=m.M
bq=Fn37838(m,V)
a=m.M
if bp!=bq{A=o
B=p
goto j
}
goto R
E:X=f+21
q=aH
Y=3
r=aI
S:Z=int32(*_u8(a,uint32(q)))
if Z==0{C=q
D=r
goto g
}
if Y==0{C=q
D=r
goto g
}
if r!=Z{goto T
}
U:aa=1
aJ=q+aa
aK=int32(*_u8(a,uint32(X)))
if aK!=0{X=X+aa
q=aJ
Y=Y-aa
r=aK
goto S
}
aL=aJ
goto F
T:bu=Fn37838(m,r)
a=m.M
bv=Fn37838(m,Z)
a=m.M
if bu!=bv{C=q
D=r
goto g
}
goto U
G:ab=f+21
s=aM
ac=3
t=aN
V:ad=int32(*_u8(a,uint32(s)))
if ad==0{E=s
F=t
goto h
}
if ac==0{E=s
F=t
goto h
}
if t!=ad{goto W
}
X:ae=1
aO=s+ae
aP=int32(*_u8(a,uint32(ab)))
if aP!=0{ab=ab+ae
s=aO
ac=ac-ae
t=aP
goto V
}
aQ=aO
goto H
W:bz=Fn37838(m,t)
a=m.M
bA=Fn37838(m,ad)
a=m.M
if bz!=bA{E=s
F=t
goto h
}
goto X
D:b1= *_i64(a,uint32(w))
c=aR
e=b1
d=0
goto a
B:af=f+21
u=aT
ag=6
v=aU
Y:ah=int32(*_u8(a,uint32(u)))
if ah==0{G=u
H=v
goto f
}
if ag==0{G=u
H=v
goto f
}
if v!=ah{goto Z
}
aa:ai=1
aV=u+ai
aW=int32(*_u8(a,uint32(af)))
if aW!=0{af=af+ai
u=aV
ag=ag-ai
v=aW
goto Y
}
aX=aV
goto C
Z:bG=Fn37838(m,v)
a=m.M
bH=Fn37838(m,ah)
a=m.M
if bG!=bH{G=u
H=v
goto f
}
goto aa
r:am=0
goto l
ab:am=0
goto l
t:al=1
a4=a1-al
if a4!=0{aj=aj+al
ak=ak+al
a1=a4
goto s
}
goto ab
m:if c!=0{I=3
J=1
x=c
L=e
K=d
goto c
}
a8=1
if d&a8!=0{goto ac
}
a9=a8
ad:ba=0
I=a9
J=ba
x=ba
L=e
K=d
goto c
ac:a9=2
goto ad
v:bV=Fn37997(m,x)
a=m.M
Fn6484(m,b+32,x,bV)
a=m.M
bW=m.ExcPending
if bW!=0{goto b
}
Fn6521(m,b+32,L)
a=m.M
bX=m.ExcPending
if bX!=0{goto b
}
goto e
goto e
}
func Fn6621(m*base.Module,l0 int32)int32{a:=m.M
var L,N,O,c,t,l,b,P,Q,n,u,v,w,j,o,e int32
var R,S,T,U,V,k,W,x,p,y,X,z,Y,A,Z,aa int32
var ab,ac,ad,ae,d,B,af,C,ag,q,r,ah,D,f,E,g int32
var ai,F,G,aj,ak,al,h,H,am,I,an,J,ao,K,ap,s int32
var aq,ar,as,i int32
L=m.G0
N=m.G4
if L-N<65536{goto h
}
O=m.G0
c=O-16
m.G0=c
t= *_i32(a,uint32(l0))
*_i32(a,uint32(c)+12)=t
if t!=0{goto i
}
ar=Fn7353(m)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
i=ar
b:m.G0=c+16
return i
h:base.Wasm_trap_unreachable()
for{}
i:l=2
j:b=Fn7353(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q= *_i32(a,uint32(b)+20)
n= *_i32(a,uint32(c)+12)
u= *_i32(a,uint32(n))
v=base.I32_rem_u_s(Q,u)
w=n
j=0
o=u
k:e= *_i32(a,uint32(w)+8)
if uint32(v)<uint32(j){k=o
goto f
}
R= *_i32(a,uint32(e)+4)
if uint32(R+j)<=uint32(v){k=o
goto f
}
S= *_i32(a,uint32(e))
T=Fn6590(m,S)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto l
}
V= *_i32(a,uint32(n))
k=V
f:W= *_i32(a,uint32(e)+4)
x=W+j
if uint32(x)<uint32(k){w=e
j=x
o=k
goto k
}
m:y=0
Fn10898(m,y,8,8953885,y)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
z= *_i32(a,uint32(b)+4)
if z&64!=0{goto g
}
Y= *_i32(a,uint32(b))
A=Y-1
*_i32(a,uint32(b))=A
if A!=0{goto g
}
if z&128!=0{goto n
}
Fn11415(m,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
g:ac=Fn7353(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
i=ac
goto b
o:s=0
Fn10898(m,s,2,9020255,s)
a=m.M
aq=m.ExcPending
if aq==0{i=s
goto b
}
a:return 0
p:ae= *_i32(a,uint32(c)+12)
d= *_i32(a,uint32(ae)+16)
if d==0{goto c
}
B= *_i32(a,uint32(d)+4)
if B&64!=0{goto c
}
af= *_i32(a,uint32(d))
C=af-1
*_i32(a,uint32(d))=C
if C!=0{goto c
}
if B&128!=0{goto q
}
Fn11415(m,d)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c:q= *_i32(a,uint32(b)+16)
r= *_i32(a,uint32(p)+136)
if r==0{goto r
}
ah= *_i32(a,uint32(r)+16)
D=r+20
f=ah
s:E=q+f
g=Fn11462(m,(E+28)&-8)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
*_i32(a,uint32(g)+16)=E
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=94489280513
F=g+20
if f!=0{goto t
}
u:if q!=0{goto v
}
w:G= *_i32(a,uint32(c)+12)
*_i32(a,uint32(G)+16)=g
aj=Fn6618(m,p,G+12)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{i=b
goto b
}
al= *_i32(a,uint32(c)+12)
h= *_i32(a,uint32(al)+16)
H= *_i32(a,uint32(h)+4)
if H&64!=0{goto d
}
am= *_i32(a,uint32(h))
I=am-1
*_i32(a,uint32(h))=I
if I!=0{goto d
}
if H&128!=0{goto x
}
Fn11415(m,h)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
d:J= *_i32(a,uint32(b)+4)
if J&64!=0{goto e
}
ao= *_i32(a,uint32(b))
K=ao-1
*_i32(a,uint32(b))=K
if K!=0{goto e
}
if J&128!=0{goto y
}
Fn11415(m,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
e:if l!=0{l=l-1
goto j
}
goto o
l:p= *_i32(a,uint32(e))
if p!=0{goto p
}
goto m
n:Fn38023(m,b)
a=m.M
Z=Fn7353(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
i=Z
goto b
q:Fn38023(m,d)
a=m.M
goto c
r:D=23338592
f=17
goto s
t:base.MemoryCopy(m,F,D,f)
goto u
v:base.MemoryCopy(m,f+F,b+20,q)
goto w
x:Fn38023(m,h)
a=m.M
goto d
y:Fn38023(m,b)
a=m.M
goto e
}
func Fn7711(m*base.Module,l0 int32,l1 int32){a:=m.M
var y,b,z,A,B,C,j,D,E,F,k,G,H,I,J,K int32
var l,L,N,O,P,Q,n,R,p,S,i,T,U,V,f,W int32
var X,Y,Z,c,aa,g,ab,ac,ad,ae,d,af,h,ag,ah,ai int32
var aj,e,ak,al,am,an,q,ao,r,o,s,ap,aq,ar,t,as int32
var at,au,u,av,aw,ax,v,ay,az,aA,w int32
var aB,aC,x int64
_=T
y=m.G0
b=y-112
m.G0=b
z= *_i32(a,uint32(l0)+28)
if z!=0{goto h
}
B= *(*int32)(unsafe.Add(a,_consts[56]))
C= *_i32(a,uint32(l0)+16)
j=Fn11640(m,B,C,8972908,9,1,b+80)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
E= *(*int32)(unsafe.Add(a,_consts[56]))
F= *_i32(a,uint32(l0)+16)
k=Fn11640(m,E,F,8846557,11,1,b- -64)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H= *(*int32)(unsafe.Add(a,_consts[56]))
I= *_i32(a,uint32(l0)+16)
J= *(*int32)(unsafe.Add(a,_consts[57]))
K= *_i32(a,uint32(J))
l=Fn11639(m,H,I,K,1,b+48)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
N= *(*int32)(unsafe.Add(a,_consts[56]))
O= *_i32(a,uint32(l0)+16)
P= *(*int32)(unsafe.Add(a,_consts[57]))
Q= *_i32(a,uint32(P)+4)
n=Fn11639(m,N,O,Q,1,b+32)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
p= *_i32(a,uint32(l0)+16)
S= *_i32(a,uint32(p)+16)
i=0
T=Fn13433(m,p,S,i,8846625,16,b+96,i,i,i)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V=int32(*_u8(a,uint32(j)+8))
if V==6{goto i
}
Y=Fn13655(m,j)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
c=Y
b:aa=int32(*_u8(a,uint32(k)+8))
if aa==6{goto j
}
ad=Fn13655(m,k)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
d=ad
c:af=int32(*_u8(a,uint32(l)+8))
if af==6{goto k
}
ai=Fn13655(m,l)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e=ai
d:ak=int32(*_u8(a,uint32(n)+8))
if ak==4{goto l
}
aC=Fn13641(m,n,0)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
x=aC
m:am=int32(*_u8(a,uint32(b)+104))
if am!=6{goto n
}
o:q= *_i32(a,uint32(b)+96)
ao= *_i32(a,uint32(q)+16)
*_i64(a,uint32(b+16))=x
if ao!=0{goto p
}
r=9718264
q: *_i32(a,uint32(b+24))=r
o=20
*_i32(a,uint32(b))=c+o
*_i32(a,uint32(b)+4)=d+o
*_i32(a,uint32(b)+8)=e+o
s=Fn13852(m,0,8635072,b)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=int32(*_u8(a,uint32(e)+4))
if aq&64!=0{goto e
}
ar= *_i32(a,uint32(e))
t=ar-1
*_i32(a,uint32(e))=t
if t!=0{goto e
}
Fn11415(m,e)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
e:at=int32(*_u8(a,uint32(d)+4))
if at&64!=0{goto f
}
au= *_i32(a,uint32(d))
u=au-1
*_i32(a,uint32(d))=u
if u!=0{goto f
}
Fn11415(m,d)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
f:aw=int32(*_u8(a,uint32(c)+4))
if aw&64!=0{goto g
}
ax= *_i32(a,uint32(c))
v=ax-1
*_i32(a,uint32(c))=v
if v!=0{goto g
}
Fn11415(m,c)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
g:Fn13803(m,b+96)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
*_i32(a,uint32(l1))=s
aA= *_i32(a,uint32(s)+4)
if aA&64!=0{goto r
}
w=262
s: *_i32(a,uint32(l1)+8)=w
t:m.G0=b+112
return
h:Fn11501(m)
a=m.M
A=m.ExcPending
if A==0{goto t
}
a:return
i:f= *_i32(a,uint32(j))
W=int32(*_u8(a,uint32(f)+4))
if W&64!=0{c=f
goto b
}
X= *_i32(a,uint32(f))
*_i32(a,uint32(f))=X+1
c=f
goto b
j:g= *_i32(a,uint32(k))
ab=int32(*_u8(a,uint32(g)+4))
if ab&64!=0{d=g
goto c
}
ac= *_i32(a,uint32(g))
*_i32(a,uint32(g))=ac+1
d=g
goto c
k:h= *_i32(a,uint32(l))
ag=int32(*_u8(a,uint32(h)+4))
if ag&64!=0{e=h
goto d
}
ah= *_i32(a,uint32(h))
*_i32(a,uint32(h))=ah+1
e=h
goto d
l:aB= *_i64(a,uint32(n))
x=aB
goto m
n:Fn13646(m,b+96)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto o
p:r=q+20
goto q
r:w=6
goto s
}
func Fn8242(m*base.Module,l0 int32,l1 int32){a:=m.M
var c,b,p,B,C,D,E,i,q,r,f,s,d,j,t,F int32
var u,G,H,I,v,J,K,w,x,k,L,N,l,O,P,Q int32
var R,S,y,z,T,U,g,V,W,X,Y,Z,h,e,aa,n int32
var o,ab,A,ac,ad,ae,af,ag,ah,ai,aj,ak,al int32
var am int64
_=ak
c=m.G0
b=c+ -64
m.G0=b
p= *_i32(a,uint32(l0)+16)
B= *_i32(a,uint32(l0)+28)
*_i32(a,uint32(b)+20)=c+ -8
*_i32(a,uint32(b)+16)=c+ -4
C=Fn11538(m,B,8635180,c+-48)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
if C== -1{goto b
}
E= *_i32(a,uint32(b)+56)
if E==0{goto b
}
i=p-24
q= *_i32(a,uint32(i))
r= *_i32(a,uint32(q)+8)
if 0<r{goto e
}
f:k= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b)+32)=k
L=Fn9432(m)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(b)+52)=L
l=Fn9439(m,c+-12)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
P= *_i32(a,uint32(b)+56)
Q=Fn9440(m,l,c+-32,k+P,c+-12)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto c
}
S=int32(*_u8(a,uint32(l)+8))
if S!=4{goto c
}
am= *_i64(a,uint32(l))
*_u32(a,uint32(p-12))=uint32(am)
g:y= *_i32(a,uint32(b)+32)
z=int32(*_u8(a,uint32(y)))
if z!=58{goto h
}
*_i32(a,uint32(b)+32)=y+1
g=Fn9439(m,c+-12)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W= *_i32(a,uint32(b)+56)
X=Fn9440(m,g,c+-32,k+W,c+-12)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X==0{goto c
}
Fn9438(m,c+-12,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
h= *_i32(a,uint32(i))
e=Fn11436(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
*_i32(a,uint32(e)+4)=0
n= *_i32(a,uint32(h)+4)
*_i32(a,uint32(e))=n
o= *_i32(a,uint32(g))
ab= *_i32(a,uint32(g)+4)
A= *_i32(a,uint32(g)+8)
*_i32(a,uint32(e)+16)=A
*_i32(a,uint32(e)+12)=ab
*_i32(a,uint32(e)+8)=o
if A&65280!=0{goto i
}
j: *_i32(a,uint32(e)+20)=1
if n!=0{goto k
}
*_i32(a,uint32(h))=e
l: *_i32(a,uint32(h)+4)=e
ad= *_i32(a,uint32(h)+8)
*_i32(a,uint32(h)+8)=ad+1
goto g
b:m.G0=b- -64
return
a:return
e:f=q
s=r
m:d= *_i32(a,uint32(f)+4)
if d==0{goto n
}
j= *_i32(a,uint32(d))
if j!=0{goto o
}
*_i32(a,uint32(f))=0
p: *_i32(a,uint32(f)+4)=j
t=1
*_i32(a,uint32(f)+8)=s-t
F= *_i32(a,uint32(d)+16)
u=0
*_i32(a,uint32(d)+16)=u
G= *_i32(a,uint32(d)+8)
*_i32(a,uint32(b)+40)=F
H= *_i32(a,uint32(d)+12)
*_i32(a,uint32(b)+36)=H
*_i32(a,uint32(b)+32)=G
*_i32(a,uint32(d))=u
I= *_i32(a,uint32(d)+20)
v=I-t
*_i32(a,uint32(d)+20)=v
if v!=0{goto d
}
Fn11415(m,d)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
d:Fn13803(m,c+-32)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
w= *_i32(a,uint32(i))
x= *_i32(a,uint32(w)+8)
if 0<x{f=w
s=x
goto m
}
goto f
n: *_i32(a,uint32(b)+40)=0
goto d
o: *_i32(a,uint32(j)+4)=0
goto p
c:ae= *_i32(a,uint32(b)+52)
Fn9433(m,ae)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag= *_i32(a,uint32(b)+56)
*_i32(a,uint32(b)+4)=ag
ah= *_i32(a,uint32(b)+32)
ai= *_i32(a,uint32(b)+60)
*_i32(a,uint32(b))=ah-ai
aj= *(*int32)(unsafe.Add(a,_consts[58]))
ak=Fn11991(m,aj,0,8582863,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
goto b
h:if z!=0{goto c
}
T= *_i32(a,uint32(b)+52)
Fn9433(m,T)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
goto b
i:ac= *_i32(a,uint32(o))
*_i32(a,uint32(o))=ac+1
goto j
k: *_i32(a,uint32(n)+4)=e
goto l
}
func Fn8955(m*base.Module,l0 int32,l1 int32,l2 int32)int32{d:=m.M
var b,n,f,o,G,g,z,p,q,A,r,h,s,H,i,B int32
var t,u,C,e,j,D,v,k,w,I,l,E,x,y,F,c int32
var a int32
b= -1
switch l1-1{case 0:goto d
case 1:goto e
case 2:goto f
case 3:e=23544992
j=127
goto c
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8,9,10:goto k
case 11,12:goto l
default:a=b
}
a:return a
b: *(*int32)(unsafe.Add(d,uint32(l2)))=c
a=0
goto a
k:if 93<uint32(l0-32){a=b
goto a
}
c=l0
goto b
l:if l0==92{a=b
goto a
}
if 4294967202<=uint32(l0-126){c=l0
goto b
}
a=b
goto a
c:if uint32(l0)<128{c=l0
goto b
}
if 65535<uint32(l0){a=b
goto a
}
D=e+j<<2-4
if uint32(D)<uint32(e){a=b
goto a
}
v=D
k=e
m:w=2
I=base.I32_div_s((v-k)>>(uint(w)%32),w)
l=k+I<<(uint(w)%32)
E=int32(*(*uint16)(unsafe.Add(d,uint32(l))))
if l0<E{goto n
}
if uint32(l0)<=uint32(E){goto o
}
x=v
y=l+4
p:if uint32(y)<=uint32(x){v=x
k=y
goto m
}
a=b
goto a
h:e=23546016
j=128
goto c
j:e=23545504
j=128
goto c
i:if l0==127{a=b
goto a
}
e=23544480
j=128
goto c
e:if uint32(l0)<128{c=l0
goto b
}
if uint32(l0-160)<96{c=l0
goto b
}
if 65535<uint32(l0){a=b
goto a
}
r=23544472
h=23544368
q:s=2
H=base.I32_div_s((r-h)>>(uint(s)%32),s)
i=h+H<<(uint(s)%32)
B=int32(*(*uint16)(unsafe.Add(d,uint32(i))))
if l0<B{goto r
}
if uint32(l0)<=uint32(B){goto s
}
t=r
u=i+4
t:if uint32(u)<=uint32(t){r=t
h=u
goto q
}
a=b
goto a
f:if uint32(l0)<164{c=l0
goto b
}
if uint32(l0-191)<65{c=l0
goto b
}
if 65535<uint32(l0){a=b
goto a
}
n=23544360
f=23544256
u:o=2
G=base.I32_div_s((n-f)>>(uint(o)%32),o)
g=f+G<<(uint(o)%32)
z=int32(*(*uint16)(unsafe.Add(d,uint32(g))))
if l0<z{goto v
}
if uint32(l0)<=uint32(z){goto w
}
p=n
q=g+4
x:if uint32(q)<=uint32(p){n=p
f=q
goto u
}
a=b
goto a
g:if uint32(l0)<161{c=l0
goto b
}
if l0==173{c=l0
goto b
}
if l0==8470{goto y
}
if l0==167{goto z
}
if 94<uint32(l0-1025){a=b
goto a
}
switch l0-1104{case 0,13:a=b
goto a
case 1,2,3,4,5,6,7,8,9,10,11,12:goto A
default:}
if l0==1037{a=b
goto a
}
A:c=l0-864
goto b
d:if uint32(l0)<=255{c=l0
goto b
}
a=b
goto a
y:c=240
goto b
z:c=253
goto b
w:A=int32(*(*uint8)(unsafe.Add(d,uint32(g)+2)))
if A!=0{c=A
goto b
}
a=b
goto a
v:p=g-4
q=f
goto x
s:C=int32(*(*uint8)(unsafe.Add(d,uint32(i)+2)))
if C!=0{c=C
goto b
}
a=b
goto a
r:t=i-4
u=h
goto t
o:F=int32(*(*uint8)(unsafe.Add(d,uint32(l)+2)))
if F!=0{c=F
goto b
}
a=b
goto a
n:x=l-4
y=k
goto p
}
func Fn9075(m*base.Module,l0 int32,l1 int32){a:=m.M
var t,ag,b,ah,u,ai,e,aj,v,w,ak,x,f,al,am,y int32
var g,an,z,A,ao,ap,j,aq,B,ar,as,at,C,au,c,k int32
var l,D,h,n,E,F,av,o,G,aw,H,ax,i,ay,I,az int32
var J,K,aA,aB,d,aC,aD,L,aE,aF,aG,aH,aI,N,aJ,aK int32
var aL,aM,aN,aO,p,O,P,Q,R,aP,aQ,aR,S,T,U,V int32
var W,X,Y,Z,aS,aT,aU,aV,aa,ab,q,r,s,ac,ad,ae int32
var af,aW int32
t=0
ag=m.G0
b=ag-12304
m.G0=b
ah= *_i32(a,uint32(l0)+28)
if ah!=2{goto h
}
e=l0+48
aj=int32(*_u8(a,uint32(l0)+56))
if aj!=6{goto i
}
x= *_i32(a,uint32(e))
if x!=0{f=x
goto e
}
y=0
j:g=l0- -64
an=int32(*_u8(a,uint32(l0)+72))
if an!=6{goto k
}
ap= *_i32(a,uint32(g))
j=ap
l:aq= *_i32(a,uint32(j)+16)
B=j+20
ar=Fn37997(m,B)
a=m.M
if aq!=ar{goto m
}
as=Fn10879(m,B,b+8208)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if as==0{goto n
}
c=b+16
base.MemoryCopy(m,c,b+8208,int32(4096))
k=y+20
l=Fn37997(m,c)
a=m.M
D=0
if l==D{goto o
}
h=c+l
n=D
p:E=n+(h-1)
if uint32(E)<uint32(c){goto q
}
F=n-1
av=int32(*_u8(a,uint32(E)))
if av==47{n=F
goto p
}
o=F
r:G=o+(h-1)
if uint32(G)<uint32(c){goto s
}
H=o-1
ax=int32(*_u8(a,uint32(G)))
if ax!=47{o=H
goto r
}
i=H
t:ay=int32(*_u8(a,uint32(i+h)))
if ay!=47{goto u
}
I=i-1
if uint32(c)<=uint32(h+I){i=I
goto t
}
az=47
*_u16(a,uint32(c))=uint16(az)
d=1
c:aC=Fn10887(m,k,b+4112,c,d)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
if aC==0{goto v
}
aF=Fn11236(m,b+8208,0,64)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
if aF==0{goto w
}
x:N=0
Fn10898(m,N,2,9256958,N)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
b:m.G0=b+12304
return
f:Fn11503(m,ac,ae,0,af,ad)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
goto b
h:u=2
Fn11502(m,u,u)
a=m.M
ai=m.ExcPending
if ai==0{ac=1
ad=t
ae=t
af=0
goto f
}
a:return
d:ac=s
ad=q
ae=r
af=16
goto f
g:q=aa
r=ab
s=9
goto d
e:al= *_i32(a,uint32(f)+16)
am=Fn37997(m,f+20)
a=m.M
if al==am{y=f
goto j
}
q=e
r=1
s=9
goto d
i:v=1
w=Fn11520(m,e,v)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if w!=0{f=w
goto e
}
aa=e
ab=v
goto g
k:z=2
A=Fn11520(m,g,z)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if A==0{aa=g
ab=z
goto g
}
j=A
goto l
m:q=g
r=2
s=9
goto d
n:C=0
Fn10898(m,C,2,8400506,C)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
o:d=0
goto c
q:aB=47
*_u16(a,uint32(c))=uint16(aB)
d=1
goto c
s:aw=46
*_u16(a,uint32(c))=uint16(aw)
d=1
goto c
u:J=l+i
K=1
aA=0
*_u8(a,uint32(J+c+K))=uint8(aA)
d=J+K
goto c
v:L=0
Fn10898(m,L,2,8400506,L)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
y:aK=Fn10881(m,b+4112)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
if aK!=0{goto z
}
aM=Fn10881(m,b+8208)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
if aM!=0{goto A
}
aO=m.G0
p=aO-16
m.G0=p
O=Fn14097(m,b+8208,p+12,28254700,28254704,1)
a=m.M
P= -1
if O==P{goto B
}
Q= *(*int32)(unsafe.Add(a,_consts[59]))
R=0
aP=Fn37997(m,k)
a=m.M
aQ=Fn37997(m,Q)
a=m.M
aR=m.Wasi_snapshot_preview1.Path_symlink(m,k,aP,O,Q,aQ)
a=m.M
S=aR&65535
if S==R{T=R
goto C
}
*(*int32)(unsafe.Add(a,_consts[60]))=S
T= -1
C:U=T
D:m.G0=p+16
if U== -1{goto E
}
*_i32(a,uint32(l1)+8)=3
goto b
w:aH=Fn11236(m,b+4112,0,64)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
if aH==0{goto y
}
goto x
z: *_i32(a,uint32(l1)+8)=2
goto b
A: *_i32(a,uint32(l1)+8)=2
goto b
B: *(*int32)(unsafe.Add(a,_consts[60]))=44
U=P
goto D
E:V= *(*int32)(unsafe.Add(a,_consts[60]))
W= *(*int32)(unsafe.Add(a,_consts[61]))
if W==0{goto F
}
Y=W
G:if uint32(V)<=76{goto H
}
Z=0
I:aS=int32(*_u16(a,uint32(Z<<1)+uint32(_consts[62])))
aT= *_i32(a,uint32(Y)+20)
aU=Fn37851(m,aS+26781896,aT)
a=m.M
*_i32(a,uint32(b))=aU
Fn10898(m,0,2,8635152,b)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto b
F:X=28255024
*(*int32)(unsafe.Add(a,_consts[61]))=X
Y=X
goto G
H:Z=V
goto I
}
func Fn9299(m*base.Module,l0 int32,l1 int32){a:=m.M
var w,aa,b,x,ab,o,ac,ad,y,z,ae,c,p,af,A,ag int32
var ah,q,B,C,D,ai,aj,r,s,t,E,F,G,H,ak,i int32
var I,J,al,j,am,an,K,e,f,ao,L,ap,aq,ar,as,k int32
var at,N,l int32
var u,au,O,av,d,g,P,Q,R,h,S,T,U,V,W,X int64
var Y,Z,v,n int64
w=0
u=0
aa=m.G0
b=aa-16
m.G0=b
*_i64(a,uint32(b)+8)=u
x= *_i32(a,uint32(l0)+28)
if x&-2!=2{goto j
}
o=l0+48
ac=int32(*_u8(a,uint32(l0)+56))
if ac==6{goto k
}
y=1
z=Fn11520(m,o,y)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if z!=0{c=z
goto d
}
r=o
s=4
t=y
e:E=r
F=s
G=t
H=9
l:Fn11503(m,H,G,0,F,E)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
m:m.G0=b+16
return
b:g= *_i64(a,uint32(b))
if g<0{goto n
}
J= *_i32(a,uint32(c)+16)
if uint64(g)<=uint64(base.I64_extend_i32_u(J)){j=J
h=g
goto f
}
al= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(l1))=al
l=6
c: *_i32(a,uint32(l1)+8)=l
goto m
o:av= *_i64(a,uint32(b)+8)
d=av
i=0
goto b
j:Fn11502(m,2,3)
a=m.M
ab=m.ExcPending
if ab==0{E=w
F=0
G=w
H=1
goto l
}
a:return
d:p=l0- -64
af=int32(*_u8(a,uint32(l0)+72))
if af==4{goto p
}
A=2
ag=Fn11526(m,p,b,A)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if ag!=0{goto g
}
r=p
s=0
t=A
goto e
k:ad= *_i32(a,uint32(o))
c=ad
goto d
g:if x==2{goto q
}
q=l0+80
B=int32(*_u8(a,uint32(l0)+88))
if B!=4{goto r
}
O= *_i64(a,uint32(q))
*_i64(a,uint32(b)+8)=O
d=O
i=0
goto b
p:au= *_i64(a,uint32(p))
*_i64(a,uint32(b))=au
goto g
q:d=u
i=1
goto b
s:D=3
ai=Fn11526(m,q,b+8,D)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if ai!=0{goto o
}
r=q
s=C
t=D
goto e
r:C=1
if B!=C{goto s
}
*_i64(a,uint32(b)+8)=0
d=u
i=1
goto b
f:if i==0{goto t
}
Z=base.I64_extend_i32_u(j)
v=Z
n=Z-h
h:if n==v{goto u
}
K=c+base.I32_wrap_i64(h)+20
e=base.I32_wrap_i64(n)
if 2<=uint32(e){goto v
}
if e==0{goto w
}
ar=int32(*_u8(a,uint32(K)))
as= *_i32(a,uint32(ar<<2)+uint32(_consts[64]))
k=as
i: *_i32(a,uint32(l1))=k
at=int32(*_u8(a,uint32(k)+4))
if at&64!=0{goto x
}
N=262
y:l=N
goto c
n:I= *_i32(a,uint32(c)+16)
P=base.I64_extend_i32_u(I)
Q=0
if uint64(Q-g)<=uint64(P){goto z
}
R=Q
A:j=I
h=R
goto f
z:R=g+P
goto A
t:if d<0{goto B
}
W=base.I64_extend_i32_u(j)
X=W-h
if uint64(d)<uint64(X){goto C
}
Y=X
D:v=W
n=Y
goto h
B:S=base.I64_extend_i32_u(j)
T=S-h
U=0
if uint64(U-d)<=uint64(T){goto E
}
V=U
F:v=S
n=V
goto h
E:V=T+d
goto F
C:Y=d
goto D
u: *_i32(a,uint32(l1))=c
am=int32(*_u8(a,uint32(c)+4))
if am&64!=0{l=6
goto c
}
an= *_i32(a,uint32(c))
*_i32(a,uint32(c))=an+1
l=262
goto c
v:f=Fn11465(m,e,1,24)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
*_i32(a,uint32(f)+16)=e
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=94489280513
L=f+20
if e!=0{goto G
}
H:ap=0
*_u8(a,uint32(e+L))=uint8(ap)
k=f
goto i
G:base.MemoryCopy(m,L,K,e)
goto H
w:aq= *(*int32)(unsafe.Add(a,_consts[63]))
k=aq
goto i
x:N=6
goto y
}
func Fn9552(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,aa,p,q,w,ab,r,ac,x,y,ad,z,s,ae,af,A int32
var t,B,ag,C,D,ah,ai,c,d,E,u,F,G,H,I,aj int32
var J,K,g,L,N,O,P,Q,R,ak,h,i,j,k,al,e int32
var l,n,o,S,T,U,v,am,V,an,ao,ap,aq,f,W,ar int32
var as,at,au,av,aw,ax,X,Y,ay,az,Z,aA int32
_=ap
b=0
aa=m.G0
p=aa-16
m.G0=p
q= *_i32(a,uint32(l0)+28)
if uint32(q-5)<=4294967291{goto h
}
r=l0+48
ac=int32(*_u8(a,uint32(l0)+56))
if ac!=6{goto i
}
z= *_i32(a,uint32(r))
if z!=0{s=z
goto f
}
A=0
j:if q==1{goto k
}
t=l0- -64
B=int32(*_u8(a,uint32(l0)+72))
if B!=6{goto l
}
ai= *_i32(a,uint32(t))
c=ai
d=b
e:if uint32(q)<3{goto m
}
u=l0+80
F=0
G=int32(*_u8(a,uint32(l0)+88))
if G!=6{goto n
}
J= *_i32(a,uint32(u))
if J==0{g=F
goto g
}
K=J
o:g=K+20
g:L=0
if q!=4{e=L
l=g
n=c
o=d
goto b
}
N=int32(*_u8(a,uint32(l0)+104))
if N==3{goto p
}
O=2
if N==O{e=L
l=g
n=c
o=d
goto b
}
P=4
Q=l0+96
R=Fn11523(m,Q,P)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if R!=2{goto q
}
h=9
i=Q
j=O
k=P
c:Fn11503(m,h,k,0,j,i)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d:m.G0=p+16
return
b:S= *_i32(a,uint32(l0)+16)
T=A+20
U=0
v=Fn11241(m,T,9137603,e,U,U)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if v!=0{goto r
}
s: *_i32(a,uint32(p))=T
if e!=0{goto t
}
W=9844351
u: *_i32(a,uint32(p)+4)=W
Fn10898(m,0,2,8605347,p)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
*_i32(a,uint32(l1)+8)=2
goto d
q:e=base.B2i32(R!=0)
l=g
n=c
o=d
goto b
h:w=1
Fn11502(m,w,4)
a=m.M
ab=m.ExcPending
if ab==0{h=w
i=b
j=b
k=b
goto c
}
a:return
f:ae= *_i32(a,uint32(s)+16)
af=Fn37997(m,s+20)
a=m.M
if ae==af{A=s
goto j
}
h=9
i=r
j=16
k=1
goto c
i:x=1
y=Fn11520(m,r,x)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if y!=0{s=y
goto f
}
h=9
i=r
j=16
k=x
goto c
k:e=0
l=b
n=b
o=b
goto b
l:switch B-1{case 0:c=b
d=b
goto e
default:case 6:goto v
}
C=2
D=Fn11520(m,t,C)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if D!=0{c=D
d=b
goto e
}
h=9
i=t
j=27
k=C
goto c
v:ag= *_i32(a,uint32(t))
c=b
d=ag
goto e
m:E=0
e=E
l=E
n=c
o=d
goto b
n:if G==1{g=F
goto g
}
H=3
I=Fn11520(m,u,H)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if I!=0{K=I
goto o
}
h=9
i=u
j=5
k=H
goto c
p:e=1
l=g
n=c
o=d
goto b
w:as= *_i32(a,uint32(S-4))
at= *_i32(a,uint32(as))
au=Fn9527(m,at,n,o)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
if au!=0{goto x
}
aw=Fn9528(m,S-16,f,l)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto y
}
X=3
z:Y=X
A: *_i32(a,uint32(l1)+8)=Y
ay=int32(*_u8(a,uint32(f)+4))
if ay&64!=0{goto d
}
az= *_i32(a,uint32(f))
Z=az-1
*_i32(a,uint32(f))=Z
if Z!=0{goto d
}
Fn11415(m,f)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
goto d
r:V=Fn11229(m,v,-1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *(*int32)(unsafe.Add(a,_consts[63]))
ap=Fn11207(m,v,3)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if V!=0{goto B
}
f=ao
C:if f!=0{goto w
}
goto s
B:f=V
goto C
t:W=9527026
goto u
x:Y=2
goto A
y:X=2
goto z
}
func Fn9891(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var f,ak,al,am,d,j,z,k,l,A,an,B,C,D,E,F int32
var n,ao,G,H,I,J,K,g,o,p,L,ap,N,O,P,Q int32
var R,b,c,aq,S,h,q,ar,T,r,s,U,as,V,W,X int32
var Y,at,Z,aa,ab,e,au,av,aw,ax,ay,az,aA,aB,t,ac int32
var u,ad,aC,aD,ae,af,v,aE,i,w,ag,aF,aG,ah,x,aH int32
var aI,ai,aJ,y,aj,aK int32
f=0
ak=m.G0
al=m.G4
if ak-al<65536{goto f
}
am=m.G0
m.G0=am-32
d= *_i32(a,uint32(l0)+12)
j= *_i32(a,uint32(l0)+8)
if j==0{goto d
}
if 0<d{goto g
}
af=0
v=Fn38022(m,af)
a=m.M
if v==af{goto b
}
Fn37972(m,v,0,4,j)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
i=v
c:Fn38023(m,i)
a=m.M
h:aK=m.G0
m.G0=aK+32
return
f:base.Wasm_trap_unreachable()
for{}
b:goto h
d:if d<=0{goto b
}
w=0
ag=d
i:aF= *_i32(a,uint32(l0))
aG= *_i32(a,uint32(aF+w<<2))
ah= *_i32(a,uint32(aG))
if ah!=0{goto j
}
y=ag
k:aj=w+1
if aj<y{w=aj
ag=y
goto i
}
goto b
g:z= *_i32(a,uint32(l0))
if d!=1{goto l
}
p=f
L=f
m:ap= *_i32(a,uint32(z+L<<2))
N= *_i32(a,uint32(ap))
if N==0{b=p
goto e
}
O=p
P=N
n:Q=O+1
R= *_i32(a,uint32(P)+8)
if R!=0{O=Q
P=R
goto n
}
b=Q
e:c=Fn38022(m,b<<2)
a=m.M
if c==0{goto d
}
aq= *_i32(a,uint32(l0))
S=0
h=S
q=S
o:ar= *_i32(a,uint32(aq+q<<2))
T= *_i32(a,uint32(ar))
if T!=0{goto p
}
X=h
q:Y=q+1
if Y!=d{h=X
q=Y
goto o
}
Fn37972(m,c,b,4,j)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
if b<=0{i=c
goto c
}
Z=b&3
aa=0
if 4<=uint32(b){goto r
}
ac=aa
s:u=c+ac<<2
ad=Z
t:aC= *_i32(a,uint32(u))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,aC,l3)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
ae=ad-1
if ae!=0{u=u+4
ad=ae
goto t
}
i=c
goto c
l:k=f
l=f
u:A=z+l<<2
an= *_i32(a,uint32(A))
B= *_i32(a,uint32(an))
if B!=0{goto v
}
n=k
w:ao= *_i32(a,uint32(A)+4)
G= *_i32(a,uint32(ao))
if G!=0{goto x
}
g=n
y:o=l+2
if o!=d&2147483646{k=g
l=o
goto u
}
if d&1==0{b=g
goto e
}
p=g
L=o
goto m
v:C=k
D=B
z:E=C+1
F= *_i32(a,uint32(D)+8)
if F!=0{C=E
D=F
goto z
}
n=E
goto w
x:H=n
I=G
A:J=H+1
K= *_i32(a,uint32(I)+8)
if K!=0{H=J
I=K
goto A
}
g=J
goto y
p:r=c+h<<2
s=T
U=h
B:as= *_i32(a,uint32(s))
*_i32(a,uint32(r))=as
V=U+1
W= *_i32(a,uint32(s)+8)
if W!=0{r=r+4
s=W
U=V
goto B
}
X=V
goto q
a:return
r:ab=aa
e=c
C:au= *_i32(a,uint32(e))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,au,l3)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw= *_i32(a,uint32(e+4))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,aw,l3)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay= *_i32(a,uint32(e+8))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,ay,l3)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA= *_i32(a,uint32(e+12))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,aA,l3)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
t=ab+4
if b&2147483644!=t{ab=t
e=e+16
goto C
}
if Z==0{i=c
goto c
}
ac=t
goto s
j:x=ah
D:aH= *_i32(a,uint32(x))
m.T0[l2].(func(*base.Module,int32,int32,int32))(m,l1,aH,l3)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
ai= *_i32(a,uint32(x)+8)
if ai!=0{x=ai
goto D
}
aJ= *_i32(a,uint32(l0)+12)
y=aJ
goto k
}
func Fn9958(m*base.Module,l0 int32,l1 int32){a:=m.M
var T,d,q,k,e,b,l,D,c,U,V,W,X,Y,Z,aa int32
var ab,ac,v,w,x,y,ad,ae,E,F,af,ag,G,H,z,r int32
var j,I,n,A,s,J,B,K,L,f,h,i,t,o,N,O int32
var ah,ai,aj,g,u,p,P,Q,R,S,C,ak int32
T=m.G0
d=T-16
m.G0=d
q= *_i32(a,uint32(l1))
if q<=0{goto i
}
k=l0+q
e=l0
b=l0
l=q
j:D=int32(*_u8(a,uint32(e)))
if D!=92{goto e
}
c=e+1
if uint32(k)<=uint32(c){goto e
}
U=int32(*_u8(a,uint32(c)))
switch U-92{case 0:goto k
default:case 5:goto l
case 6:goto m
case 10:goto n
case 18:goto o
case 22:goto p
case 24:goto q
case 26:goto r
case 28:goto s
}
f:G=0
H=1
z=int32(*_i8(a,uint32(e)+1))
if z<48{f=c
h=G
i=H
goto b
}
if 55<uint32(z){f=c
h=G
i=H
goto b
}
*_u8(a,uint32(d)+12)=uint8(z)
r=e+2
j=k+(e^ -1)
if j==1{t=r
o=j
goto c
}
I=1
n=0
A=int32(*_i8(a,uint32(r)))
if A<48{f=r
h=I
i=n
goto b
}
if 55<uint32(A){f=r
h=I
i=n
goto b
}
*_u8(a,uint32(d)+13)=uint8(A)
s=e+3
if j==2{t=s
o=j
goto c
}
J=2
B=int32(*_i8(a,uint32(s)))
if B<48{f=s
h=J
i=n
goto b
}
if 55<uint32(B){f=s
h=J
i=n
goto b
}
*_u8(a,uint32(d)+14)=uint8(B)
K=e+4
L=3
if j==L{t=K
o=j
goto c
}
f=K
h=L
i=n
b:if i!=0{goto t
}
t=f
o=h
c:N=d+12
O=0
*_u8(a,uint32(N+o))=uint8(O)
ah=Fn37981(m,N,O,8)
a=m.M
ai=m.ExcPending
if ai!=0{goto g
}
*_u8(a,uint32(b))=uint8(ah)
u=t-1
p=l-o
d:P=1
Q=b+P
R=u+P
if uint32(R)<uint32(k){e=R
b=Q
l=p
goto j
}
S=Q
C=p
u:if C!=0{goto v
}
w: *_i32(a,uint32(l1))=C
m.G0=d+16
return
i:S=l0
C=q
goto u
a:u=g
p=l-1
goto d
e: *_u8(a,uint32(b))=uint8(D)
u=e
p=l
goto d
s:v=e+2
if uint32(k)<=uint32(v){goto f
}
w=int32(*_i8(a,uint32(v)))
if base.B2i32(uint32(w-48)<10)|base.B2i32(uint32(w|32-97)<6)==0{goto f
}
*_u8(a,uint32(d)+12)=uint8(w)
x=e+3
if uint32(k)<=uint32(x){goto h
}
y=int32(*_i8(a,uint32(x)))
if base.B2i32(uint32(y-48)<10)|base.B2i32(uint32(y|32-97)<6)==0{goto h
}
ad=0
*_u8(a,uint32(d)+14)=uint8(ad)
*_u8(a,uint32(d)+13)=uint8(y)
E=x
F= -3
x:af=Fn37981(m,d+12,0,16)
a=m.M
ag=m.ExcPending
if ag!=0{goto g
}
*_u8(a,uint32(b))=uint8(af)
u=E
p=F+l
goto d
k:ac=92
*_u8(a,uint32(b))=uint8(ac)
g=c
goto a
n:ab=12
*_u8(a,uint32(b))=uint8(ab)
g=c
goto a
m:aa=8
*_u8(a,uint32(b))=uint8(aa)
g=c
goto a
r:Z=11
*_u8(a,uint32(b))=uint8(Z)
g=c
goto a
q:Y=9
*_u8(a,uint32(b))=uint8(Y)
g=c
goto a
l:X=7
*_u8(a,uint32(b))=uint8(X)
g=c
goto a
p:W=13
*_u8(a,uint32(b))=uint8(W)
g=c
goto a
o:V=10
*_u8(a,uint32(b))=uint8(V)
g=c
goto a
h:ae=0
*_u8(a,uint32(d)+13)=uint8(ae)
E=v
F= -2
goto x
g:return
t:aj=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(b))=uint8(aj)
g=f
goto a
v:ak=0
*_u8(a,uint32(S))=uint8(ak)
goto w
}
func Fn10431(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,x,j,y,c,z,A,B,C,D,E,F,d,k,G,l int32
var n,H,I,J,o,K,L,f,p,q,N,g,r,O,s,t int32
var P,h,e,u,v,Q,i,R,S,T,U,V,W,b int32
if l2==0{goto e
}
w= *_i32(a,uint32(l2)+28)
if 1<uint32(w){goto c
}
x= *_i32(a,uint32(l2)+20)
if x!=0{goto e
}
j= *_i32(a,uint32(l2)+8)
if j==0{goto c
}
y=Fn37990(m,8787314,j)
a=m.M
if y!=0{goto c
}
e:c=1
if l1==c{goto j
}
if l0==0{goto b
}
k:A=Fn37990(m,9215873,l0)
a=m.M
if A==0{b=c
goto a
}
B=Fn37990(m,8598662,l0)
a=m.M
if B==0{b=c
goto a
}
C=Fn37990(m,8578816,l0)
a=m.M
if C==0{b=c
goto a
}
D=Fn37990(m,9289887,l0)
a=m.M
if D==0{b=c
goto a
}
E=Fn37990(m,8879626,l0)
a=m.M
if E==0{b=c
goto a
}
F=Fn37990(m,8879606,l0)
a=m.M
if F==0{b=c
goto a
}
d=int32(*_u8(a,uint32(l0)))
if d!=79{goto l
}
k=int32(*_u8(a,uint32(l0)+1))
if k!=78{goto m
}
G=int32(*_u8(a,uint32(l0)+2))
l=0-G
n:if l==0{b=c
goto a
}
n=int32(*_u8(a,uint32(l0)+1))
if n!=110{goto o
}
H=int32(*_u8(a,uint32(l0)+2))
f=0-H
f:if f==0{b=c
goto a
}
p=111
if d!=p{g=p-d
goto g
}
q=int32(*_u8(a,uint32(l0)+1))
if q!=110{goto p
}
N=int32(*_u8(a,uint32(l0)+2))
g=0-N
g:if g==0{b=c
goto a
}
if l1==1{goto q
}
if d!=78{goto h
}
r=int32(*_u8(a,uint32(l0)+1))
if r!=79{goto r
}
O=int32(*_u8(a,uint32(l0)+2))
s=O
s:if s!=0{goto t
}
return 0
a:return b
b:return-1
l:f=79-d
goto f
c:I= *_i32(a,uint32(l2)+24)
if I!=0{goto b
}
J= *_i32(a,uint32(l2)+20)
if J!=0{goto b
}
o= *_i32(a,uint32(l2)+8)
if o==0{goto b
}
K=Fn37990(m,8787314,o)
a=m.M
if K!=0{goto b
}
switch l1{case 0:b=l1
goto a
case 1:goto u
default:}
v:b=1
goto a
j:z=int32(*_u8(a,uint32(l0)))
if z|32!=121{goto k
}
b=c
goto a
m:l=78-k
goto n
o:f=110-n
goto f
u:L=int32(*_u8(a,uint32(l0)))
if L!=48{goto v
}
return 0
p:g=110-q
goto g
d:e=0
if h==e{b=e
goto a
}
u=110
if d!=u{i=u-d
goto i
}
v=int32(*_u8(a,uint32(l0)+1))
if v!=111{goto w
}
Q=int32(*_u8(a,uint32(l0)+2))
i=0-Q
i:if i==0{b=e
goto a
}
R=Fn37990(m,9294062,l0)
a=m.M
if R==0{b=e
goto a
}
S=Fn37990(m,8905623,l0)
a=m.M
if S==0{b=e
goto a
}
T=Fn37990(m,8905609,l0)
a=m.M
if T==0{b=e
goto a
}
U=Fn37990(m,9285691,l0)
a=m.M
if U==0{b=e
goto a
}
V=Fn37990(m,8867569,l0)
a=m.M
if V==0{b=e
goto a
}
W=Fn37990(m,8866974,l0)
a=m.M
if W==0{b=e
goto a
}
goto b
t:t=int32(*_u8(a,uint32(l0)+1))
if t!=111{goto x
}
P=int32(*_u8(a,uint32(l0)+2))
h=0-P
goto d
h:h=78-d
goto d
q:if d|32!=110{goto h
}
return 0
r:s=79-r
goto s
x:h=111-t
goto d
w:i=111-v
goto i
}
func Fn10741(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int64)int32{a:=m.M
var h,B,C,D,g,e,b,f,l,E,F,G,n,H,I,J int32
var K,o,L,N,O,p,q,P,Q,R,S,T,r,U,V,W int32
var X,s,Y,Z,aa,ab,ac,ad,ae,i,t,af,c,ag,ah,u int32
var ai,aj,ak,al,v,am,j,w,k,x,an,ao,ap,aq,ar,as int32
var y,z,at,au,av,A,aw,ax,ay,d int32
var az,aA,aB,aC,aD,aE,aF,aG int64
h=l1
B=m.G0
C=m.G4
if B-C<65536{goto d
}
D=m.G0
g=D-16
m.G0=g
e=1
if l0==0{d=e
goto b
}
b= *_i32(a,uint32(l0))
if b==0{d=e
goto b
}
f= *_i32(a,uint32(b))
if f==0{d=e
goto b
}
l= *_i32(a,uint32(b)+88)
E= *_i32(a,uint32(l)+556)
F= *_i32(a,uint32(E))
m.T0[F].(func(*base.Module,int32))(m,l)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
n= *_i32(a,uint32(f)+136)
H= *_i32(a,uint32(n)+556)
I= *_i32(a,uint32(H))
m.T0[I].(func(*base.Module,int32))(m,n)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
K= *_i32(a,uint32(b)+24)
if K==0{goto e
}
p= *_i32(a,uint32(b)+44)
if p==0{goto f
}
T= *_i32(a,uint32(b)+36)
if uint32(T)<=uint32(h){goto g
}
X=int32(*_u8(a,uint32(p+h*24)+16))
if X!=251{goto h
}
ab= *_i32(a,uint32(f)+704)
ac= *_i32(a,uint32(ab))
ad=m.T0[ac].(func(*base.Module,int32)int32)(m,f+700)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if ad!=1{d=e
goto b
}
i=base.I32_wrap_i64(l3)
t=i+6
af= *(*int32)(unsafe.Add(a,_consts[65]))
c=m.T0[af].(func(*base.Module,int32)int32)(m,t)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if c!=0{goto i
}
y= *_i32(a,uint32(b)+88)
z= *(*int32)(unsafe.Add(a,_consts[66]))
at= *_i32(a,uint32(y)+556)
au= *_i32(a,uint32(at)+4)
m.T0[au].(func(*base.Module,int32,int32,int32,int32))(m,y,2008,9431854,z)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
A= *_i32(a,uint32(f)+136)
aw= *_i32(a,uint32(A)+556)
ax= *_i32(a,uint32(aw)+4)
m.T0[ax].(func(*base.Module,int32,int32,int32,int32))(m,A,2008,9431854,z)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
d=e
b:m.G0=g+16
return d
d:base.Wasm_trap_unreachable()
for{}
a:return 0
e:o= *_i32(a,uint32(b)+88)
L= *_i32(a,uint32(o)+556)
N= *_i32(a,uint32(L)+4)
m.T0[N].(func(*base.Module,int32,int32,int32,int32))(m,o,2030,9431854,9052991)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
d=e
goto b
f:q= *_i32(a,uint32(b)+88)
P= *(*int32)(unsafe.Add(a,_consts[67]))
Q= *_i32(a,uint32(q)+556)
R= *_i32(a,uint32(Q)+4)
m.T0[R].(func(*base.Module,int32,int32,int32,int32))(m,q,2014,9431854,P)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
d=e
goto b
g:r= *_i32(a,uint32(b)+88)
U= *_i32(a,uint32(r)+556)
V= *_i32(a,uint32(U)+4)
m.T0[V].(func(*base.Module,int32,int32,int32,int32))(m,r,2034,9431854,8679360)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
d=e
goto b
h:s= *_i32(a,uint32(b)+88)
Y= *_i32(a,uint32(s)+556)
Z= *_i32(a,uint32(Y)+4)
m.T0[Z].(func(*base.Module,int32,int32,int32,int32))(m,s,2035,9431854,8588464)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=e
goto b
i:ah= *_i32(a,uint32(b)+44)
u=ah+h*24
ai= *_i32(a,uint32(u)+20)
*_i32(a,uint32(u)+20)=ai|1
az= *_i64(a,uint32(b)+8)
*_u8(a,uint32(c))=uint8(az)
aA= *_i64(a,uint32(b)+8)
aB=int64(uint64(aA)>>8)
*_u8(a,uint32(c)+1)=uint8(aB)
aC= *_i64(a,uint32(b)+8)
aD=int64(uint64(aC)>>16)
*_u8(a,uint32(c)+2)=uint8(aD)
aE= *_i64(a,uint32(b)+8)
aj=int32(uint32(h)>>8)
*_u8(a,uint32(c)+5)=uint8(aj)
*_u8(a,uint32(c)+4)=uint8(h)
aF=int64(uint64(aE)>>24)
*_u8(a,uint32(c)+3)=uint8(aF)
if i!=0{goto j
}
k: *_i32(a,uint32(g)+12)=t
*_i32(a,uint32(g)+8)=c
ak= *_i32(a,uint32(f)+860)
al= *_i32(a,uint32(ak)+60)
aG= *_i64(a,uint32(g)+8)
*_i64(a,uint32(g))=aG
v=m.T0[al].(func(*base.Module,int32,int32)int32)(m,f,g)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if v!=1{goto c
}
j= *_i32(a,uint32(b)+88)
w= *_i32(a,uint32(j)+556)
k= *_i32(a,uint32(f)+136)
x= *_i32(a,uint32(k)+520)
if x!=0{goto l
}
ap= *_i32(a,uint32(w))
m.T0[ap].(func(*base.Module,int32))(m,j)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
c:ar= *(*int32)(unsafe.Add(a,_consts[68]))
m.T0[ar].(func(*base.Module,int32))(m,c)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
d=v
goto b
j:base.MemoryCopy(m,c+6,l2,i)
goto k
l:an= *_i32(a,uint32(w)+4)
m.T0[an].(func(*base.Module,int32,int32,int32,int32))(m,j,x,k+513,k)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto c
goto c
}
func Fn10880(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var a4,b,a5,a6,ae,L,af,a7,a8,ag,N,u,O,ah,ai,aj int32
var v,ak,al,am,w,an,ao,ap,aq,x,ar,d,c,e,o,a9 int32
var y,z,P,Q,as,R,at,au,S,p,q,r,h,i,j,A int32
var B,av,aw,T,ax,ay,az,C,D,ba,bb,U,bc,aA,bd,be int32
var aB,aC,bf,bg,E,bh,bi,V,aD,aE,bj,bk,bl,bm,W,aF int32
var aG,bn,bo,bp,F,aH,aI,bq,br,bs,aJ,X,aK,bt,bu,bv int32
var aL,bw,f,G,bx,aM,by,bz,aN,bA,k,aO,aP,Y,l,Z int32
var s,aQ,aa,aR,aS,H,I,aT,aU,bB,aV,bC,bD,aW,aX,ab int32
var n,ac,t,aY,ad,aZ,a0,J,K,a1,a2,bE,a3,g int32
_=bb
a4=m.G0
b=a4-16432
m.G0=b
a5=int32(*_u8(a,uint32(l0)))
if a5!=46{goto k
}
a6=int32(*_u8(a,uint32(l0)+1))
if a6!=0{goto k
}
ae=b+4112
L= *(*int32)(unsafe.Add(a,_consts[69]))
if ae==0{goto n
}
a7=Fn37997(m,L)
a=m.M
if 4096<uint32(a7+1){goto o
}
a8=Fn37991(m,ae,L)
a=m.M
ag=a8
p:N=ag
l:if N!=0{goto q
}
k:u=b+4112
O=4095
if(u^l0)&3!=0{goto r
}
if l0&3==0{goto s
}
ah=int32(*_u8(a,uint32(l0)))
*_u8(a,uint32(b)+uint32(_consts[70]))=uint8(ah)
if ah==0{goto t
}
ai=b+4113
aj=4094
v=l0+1
if v&3==0{d=ai
c=v
e=aj
o=1
goto e
}
ak=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(b)+uint32(_consts[71]))=uint8(ak)
if ak==0{h=ai
i=v
j=aj
goto b
}
al=b+4114
am=4093
w=l0+2
if w&3==0{d=al
c=w
e=am
o=1
goto e
}
an=int32(*_u8(a,uint32(w)))
*_u8(a,uint32(b)+uint32(_consts[72]))=uint8(an)
if an==0{h=al
i=w
j=am
goto b
}
ao=3
ap=b+4115
aq=4092
x=l0+ao
if x&ao==0{d=ap
c=x
e=aq
o=1
goto e
}
ar=int32(*_u8(a,uint32(x)))
*_u8(a,uint32(b)+uint32(_consts[73]))=uint8(ar)
if ar==0{h=ap
i=x
j=aq
goto b
}
d=b+4116
c=l0+4
e=4091
o=1
e:if o==0{C=d
D=c
goto f
}
a9=int32(*_u8(a,uint32(c)))
if a9==0{p=d
q=c
r=e
goto g
}
if uint32(e)<4{p=d
q=c
r=e
goto g
}
y=d
z=c
P=e
u:Q= *_i32(a,uint32(z))
as= -2139062144
if(16843008-Q|Q)&as!=as{h=y
i=z
j=P
goto b
}
*_i32(a,uint32(y))=Q
R=4
at=y+R
au=z+R
S=P-R
if 3<uint32(S){y=at
z=au
P=S
goto u
}
p=at
q=au
r=S
g:if r==0{C=p
D=q
goto f
}
h=p
i=q
j=r
b:A=h
B=i
av=j
v:aw=int32(*_u8(a,uint32(B)))
*_u8(a,uint32(A))=uint8(aw)
if aw==0{C=A
D=B
goto f
}
T=1
ax=A+T
ay=B+T
az=av-T
if az!=0{A=ax
B=ay
av=az
goto v
}
C=ax
D=ay
f:ba=0
*_u8(a,uint32(C))=uint8(ba)
bb=Fn37997(m,D)
a=m.M
q:U= -1
bc=Fn37997(m,l1)
a=m.M
if 4095<uint32(bc){g=U
goto a
}
aA=0
bd=Fn10877(m,l1,b+12320,aA,aA,1)
a=m.M
be=m.ExcPending
if be!=0{goto c
}
if bd==0{g=U
goto a
}
aB=Fn37997(m,b+12320)
a=m.M
aC=aB+1
if aC!=0{goto w
}
x:bf=Fn13814(m,b,b+12320)
a=m.M
bg=m.ExcPending
if bg!=0{goto c
}
if bf==0{goto y
}
aH=aB
z:aI=0
bq=Fn10877(m,b+4112,b+8208,aI,aI,1)
a=m.M
br=m.ExcPending
if br!=0{goto c
}
if bq==0{g=U
goto a
}
bs=Fn37997(m,l0)
a=m.M
aJ=b+8208
X=Fn37997(m,aJ)
a=m.M
aK=X+aJ
bt=int32(*_u8(a,uint32(l0+bs-1)))
if bt==47{goto A
}
B:bv=47
*_u8(a,uint32(aK))=uint8(bv)
aL=X+1
bw=0
*_u8(a,uint32(aL+(b+8208)))=uint8(bw)
f=aL
C:G=Fn37997(m,b+12320)
a=m.M
bx=int32(*_u8(a,uint32(b+aH-1)))
if bx!=47{k=G
goto m
}
aM=b+12320+G
by=int32(*_u8(a,uint32(aM-1)))
if by==47{k=G
goto m
}
bz=47
*_u8(a,uint32(aM))=uint8(bz)
aN=G+1
bA=0
*_u8(a,uint32(aN+(b+12320)))=uint8(bA)
k=aN
m:aO=b+12320
if f==0{goto D
}
aP=int32(*_u8(a,uint32(b)+uint32(_consts[74])))
if aP==0{goto E
}
Y=b+8209
l=aO
Z=f-1
s=aP
F:aQ=int32(*_u8(a,uint32(l)))
if s!=aQ{H=l
I=s
goto h
}
if aQ==0{H=l
I=s
goto h
}
if Z==0{H=l
I=s
goto h
}
aa=1
aR=l+aa
aS=int32(*_u8(a,uint32(Y)))
if aS!=0{Y=Y+aa
l=aR
Z=Z-aa
s=aS
goto F
}
H=aR
I=0
h:aT=H
aU=I
G:bB=int32(*_u8(a,uint32(aT)))
aV=aU-bB
H:if aV==0{goto I
}
if f!=k+1{goto d
}
bD=int32(*_u8(a,uint32(f+b)+uint32(_consts[75])))
if bD!=47{goto d
}
aW=b+12320
if k==0{goto J
}
aX=int32(*_u8(a,uint32(b)+uint32(_consts[74])))
if aX==0{goto K
}
ab=b+8209
n=aW
ac=k-1
t=aX
L:aY=int32(*_u8(a,uint32(n)))
if t!=aY{J=n
K=t
goto i
}
if aY==0{J=n
K=t
goto i
}
if ac==0{J=n
K=t
goto i
}
ad=1
aZ=n+ad
a0=int32(*_u8(a,uint32(ab)))
if a0!=0{ab=ab+ad
n=aZ
ac=ac-ad
t=a0
goto L
}
J=aZ
K=0
i:a1=J
a2=K
M:bE=int32(*_u8(a,uint32(a1)))
a3=a2-bE
N:if a3!=0{goto d
}
g=0
a:m.G0=b+16432
return g
n:af=Fn37993(m,L)
a=m.M
if af!=0{ag=af
goto p
}
*(*int32)(unsafe.Add(a,_consts[60]))=48
N=0
goto l
o: *(*int32)(unsafe.Add(a,_consts[60]))=68
N=0
goto l
r:p=u
q=l0
r=O
goto g
s:d=u
c=l0
e=O
o=1
goto e
t:h=u
i=l0
j=O
goto b
c:return 0
w:base.MemoryCopy(m,b,b+12320,aC)
goto x
d:g= -1
goto a
y:E=Fn37772(m,b,b+8208,4095)
a=m.M
if E!= -1{goto O
}
P:bi=Fn37997(m,b)
a=m.M
V=Fn37984(m,b,47,bi+1)
a=m.M
if V==0{goto d
}
aD=0
*_u8(a,uint32(V))=uint8(aD)
aE=V-b
bj=int32(*_u8(a,uint32(b)))
if bj==aD{F=aE
goto j
}
bk=Fn13814(m,b,b+12320)
a=m.M
bl=m.ExcPending
if bl!=0{goto c
}
if bk!=0{F=aE
goto j
}
Q:bm=Fn37997(m,b)
a=m.M
W=Fn37984(m,b,47,bm+1)
a=m.M
if W==0{goto d
}
aF=0
*_u8(a,uint32(W))=uint8(aF)
aG=W-b
bn=int32(*_u8(a,uint32(b)))
if bn==aF{F=aG
goto j
}
bo=Fn13814(m,b,b+12320)
a=m.M
bp=m.ExcPending
if bp!=0{goto c
}
if bo==0{goto Q
}
F=aG
j:aH=F+1
goto z
O:if E!=0{goto R
}
S:bh=0
*_u8(a,uint32(E+b))=uint8(bh)
goto P
R:base.MemoryCopy(m,b,b+8208,E)
goto S
A:bu=int32(*_u8(a,uint32(aK-1)))
if bu==47{f=X
goto C
}
goto B
D:aV=0
goto H
E:aT=aO
aU=0
goto G
I:if uint32(f)<uint32(k){goto T
}
U:g=0
goto a
T:bC=int32(*_u8(a,uint32(f+b)+uint32(_consts[76])))
if bC!=47{g= -1
goto a
}
goto U
J:a3=0
goto N
K:a1=aW
a2=0
goto M
}
func Fn11211(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,A,B,h,g,l,q,d,C,D,E,r,s,i,e,c int32
var F,G,H,I,J,j,K,L,N,t,f,O,k,P,Q,u int32
var n,R,v,b,S,T,w,o,U int32
var x,p,V,W,y,X,Y int64
z=m.G0
A=m.G4
if z-A<65536{goto f
}
B=m.G0
m.G0=B-32
if l2==0{goto g
}
h=l1
g=l2
l=0
h:x= *_i64(a,uint32(l0)+144)
p= *_i64(a,uint32(l0)+136)
if p<x{goto i
}
i=h
e=g
c=l
j:F= *_i32(a,uint32(l0)+8)
if F!=0{goto b
}
G=int32(*_u8(a,uint32(l0)+100))
if G&2==0{goto k
}
l:I= *_i32(a,uint32(l0))
J= *_i32(a,uint32(I)+4)
j=m.T0[J].(func(*base.Module,int32,int32,int32)int32)(m,l0,i,e)
a=m.M
K=m.ExcPending
if K!=0{goto c
}
if 0<=j{goto m
}
if c!=0{b=c
goto a
}
w=j
n:o=w
d:U=m.G0
m.G0=U+32
return o
f:base.Wasm_trap_unreachable()
for{}
g:o=0
goto d
o:if 0<b{goto p
}
q:w=b
goto n
a:goto o
i:q=base.I32_wrap_i64(x-p)
if uint32(g)<uint32(q){goto r
}
d=q
s:if d!=0{goto t
}
u:V= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=V+base.I64_extend_i32_s(d)
D=int32(*_u16(a,uint32(l0)+80))
E=D|128
*_u16(a,uint32(l0)+80)=uint16(E)
r=d+l
s=g-d
if s==0{b=r
goto a
}
i=h+d
e=s
c=r
goto j
r:d=g
goto s
t:C= *_i32(a,uint32(l0)+128)
base.MemoryCopy(m,h,C+base.I32_wrap_i64(p),d)
goto u
e:P=int32(*_u16(a,uint32(l0)+80))
Q=P|128
*_u16(a,uint32(l0)+80)=uint16(Q)
u=e-k
n=k+c
R= *_i32(a,uint32(l0)+56)
if R!=27830676{goto v
}
w:if u!=0{h=i+k
g=u
l=n
goto h
}
b=n
goto a
m:if j==0{b=c
goto a
}
k=j
goto e
b:L=Fn11209(m,l0,e)
a=m.M
N=m.ExcPending
if N!=0{goto c
}
if L!=0{goto x
}
W= *_i64(a,uint32(l0)+144)
y= *_i64(a,uint32(l0)+136)
t=base.I32_wrap_i64(W-y)
if uint32(e)<uint32(t){goto y
}
f=t
z:if f<=0{b=c
goto a
}
if f!=0{goto A
}
B:X= *_i64(a,uint32(l0)+136)
*_i64(a,uint32(l0)+136)=X+base.I64_extend_i32_u(f)
k=f
goto e
k:H= *_i32(a,uint32(l0)+152)
if H!=1{goto b
}
goto l
c:return 0
x:if c!=0{b=c
goto a
}
o= -1
goto d
y:f=e
goto z
A:O= *_i32(a,uint32(l0)+128)
base.MemoryCopy(m,i,O+base.I32_wrap_i64(y),f)
goto B
v:v= *_i32(a,uint32(l0))
if base.B2i32(v!=23672860)&base.B2i32(v!=23672896)!=0{b=n
goto a
}
goto w
p:Y= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=Y+base.I64_extend_i32_u(b)
S=int32(*_u16(a,uint32(l0)+80))
T=S&65407
*_u16(a,uint32(l0)+80)=uint16(T)
goto q
}
func Fn11230(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var k,L,N,O,b,P,Q,R,S,T,U,s,t,V,u,v int32
var W,X,Y,Z,aa,ab,ac,w,l,ad,g,n,x,y,ae,o int32
var af,z,A,ag,ah,B,ai,C,aj,p,d,D,E,F,G,h int32
var ak,H,i,e,j,al,am,q,an,ao,ap,aq,ar,as,f,at int32
var I,J,r,c int32
var au,av,aw,ax,K,ay,az int64
_=aj
k=0
L=m.G0
N=m.G4
if L-N<65536{goto k
}
O=m.G0
b=O-8240
m.G0=b
if l2==0{goto l
}
P= *_i32(a,uint32(l0))
if P==23673548{goto a
}
Q= *_i32(a,uint32(l1))
if Q==23673548{goto a
}
au= *_i64(a,uint32(l0)+144)
av= *_i64(a,uint32(l0)+136)
if au!=av{goto a
}
aw= *_i64(a,uint32(l1)+144)
ax= *_i64(a,uint32(l1)+136)
if aw!=ax{goto a
}
R= *_i32(a,uint32(l0)+8)
if R!=0{goto a
}
S= *_i32(a,uint32(l0)+32)
if S!=0{goto a
}
T= *_i32(a,uint32(l1)+8)
if T!=0{goto a
}
U= *_i32(a,uint32(l1)+32)
if U!=0{goto a
}
s= *_i32(a,uint32(l0)+116)
if s==0{goto f
}
t= *_i32(a,uint32(s)+20)
if t==0{goto f
}
V= *_i32(a,uint32(t))
if V!=0{goto a
}
f:u= *_i32(a,uint32(l1)+116)
if u==0{goto g
}
v= *_i32(a,uint32(u)+20)
if v==0{goto g
}
W= *_i32(a,uint32(v))
if W!=0{goto a
}
g:X=Fn11115(m,l0,4,b+48,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
if X!=0{goto a
}
Z=Fn11115(m,l1,4,b+16,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if Z!=0{goto a
}
ab= *_i32(a,uint32(b)+52)
if ab!=1{goto e
}
ac= *_i32(a,uint32(b)+20)
if ac!=1{goto e
}
w=0
*_i32(a,uint32(b)+12)=w
l=l1+82
ad=int32(*_u8(a,uint32(l)))
switch ad-97{case 0:goto m
default:A= -1
case 2:goto n
case 17:n=w
x=1
goto h
case 22:goto o
case 23:goto p
}
q:if A!=0{goto e
}
ag=int32(*_u8(a,uint32(b)+12))
if ag&1!=0{goto a
}
e: *_i32(a,uint32(b)+12)=0
ah= *(*int32)(unsafe.Add(a,_consts[77]))
B=m.T0[ah].(func(*base.Module,int32,int32,int32,int32)int32)(m,b+48,b+16,l2,b+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto c
}
C= *_i32(a,uint32(b)+12)
K=base.I64_extend_i32_u(C)
ay= *_i64(a,uint32(l0)+120)
*_i64(a,uint32(l0)+120)=K+ay
az= *_i64(a,uint32(l1)+120)
*_i64(a,uint32(l1)+120)=az+K
if l3==0{c=B
goto b
}
*_i32(a,uint32(l3))=C
c=B
b:m.G0=b+8240
return c
k:base.Wasm_trap_unreachable()
for{}
l:if l3==0{c=k
goto b
}
*_i32(a,uint32(l3))=0
c=k
goto b
a:aj=base.B2i32(l2!= -1)
if l2!= -1{goto r
}
p=0
s:d=k
i:D=8192
E=p-d
if uint32(D)<=uint32(E){goto t
}
F=E
u:if l2!= -1{goto v
}
G=8192
w:h=Fn11211(m,l0,b+48,G)
a=m.M
ak=m.ExcPending
if ak!=0{goto c
}
if h<=0{goto x
}
i=h+d
e=h
j=b+48
y:al= *_i32(a,uint32(l1))
am= *_i32(a,uint32(al))
if am==0{goto z
}
ao= *_i32(a,uint32(l1)+32)
if ao!=0{goto A
}
ar=Fn11216(m,l1,j,e)
a=m.M
as=m.ExcPending
if as!=0{goto c
}
f=ar
B:if f==0{goto j
}
at= *_i32(a,uint32(l1)+100)
*_i32(a,uint32(l1)+100)=at| -2147483648
if 0<f{goto C
}
j:I= -1
if l3==0{c=I
goto b
}
*_i32(a,uint32(l3))=i-e
c=I
goto b
c:return 0
h:if x!=0{goto D
}
y=n|268435456
E:ae=Fn37988(m,l,43)
a=m.M
if ae!=0{goto F
}
o=y
G:af=Fn37988(m,l,110)
a=m.M
if af!=0{goto H
}
z=o
I: *_i32(a,uint32(b+12))=z
A=0
goto q
d:n=g
x=0
goto h
n:g=4096
goto d
p:g=20480
goto d
m:g=4097
goto d
o:g=36864
goto d
D:y=67108864
goto E
F:o=n|335544320
goto G
H:z=o|4
goto I
r:p=l2
goto s
J:r=0
if l3==r{c=r
goto b
}
*_i32(a,uint32(l3))=l2
c=r
goto b
t:F=D
goto u
v:G=F
goto w
x:if l3!=0{goto K
}
L:if h!=0{goto M
}
H=0
N:c=H
goto b
K: *_i32(a,uint32(l3))=d
goto L
M:H= -1
goto N
O:if l2== -1{d=i
goto i
}
if i!=p{d=i
goto i
}
goto J
C:J=e-f
if J!=0{e=J
j=f+j
goto y
}
goto O
z:q=0
Fn11193(m,l1,q,8,q,13,8950865,q)
a=m.M
an=m.ExcPending
if an!=0{goto c
}
goto j
A:ap=Fn11208(m,l1,j,e,0)
a=m.M
aq=m.ExcPending
if aq!=0{goto c
}
f=ap
goto B
}
func Fn11268(m*base.Module,l0 int32,l1 int32){a:=m.M
var b,C,D,c,E,F,d,G,H,e,I,J,f,K,L,g int32
var N,O,h,P,Q,i,R,S,j,T,U,k,V,W,l,X int32
var Y,n,Z,aa,o,ab,ac int32
var ad,ae,p,af,ag,q,ah,ai,r,aj,ak,s,al,am,t,an int64
var ao,u,ap,aq,v,ar,as,w,at,au,x,av,aw,y,ax,ay int64
var z,az,aA,A,aB,aC,B int64
base.MemoryFill(m,l1,int32(0),int32(144))
b=Fn13251(m,l0,8438497,3)
a=m.M
if b!=0{goto b
}
c:c=Fn13251(m,l0,8699406,3)
a=m.M
if c!=0{goto d
}
e:d=Fn13251(m,l0,8972887,4)
a=m.M
if d!=0{goto f
}
g:e=Fn13251(m,l0,8807834,5)
a=m.M
if e!=0{goto h
}
i:f=Fn13251(m,l0,9016816,3)
a=m.M
if f!=0{goto j
}
k:g=Fn13251(m,l0,9019853,3)
a=m.M
if g!=0{goto l
}
m:h=Fn13251(m,l0,8438469,4)
a=m.M
if h!=0{goto n
}
o:i=Fn13251(m,l0,8872313,4)
a=m.M
if i!=0{goto p
}
q:j=Fn13251(m,l0,8929893,5)
a=m.M
if j!=0{goto r
}
s:k=Fn13251(m,l0,8929620,5)
a=m.M
if k!=0{goto t
}
u:l=Fn13251(m,l0,8929883,5)
a=m.M
if l!=0{goto v
}
w:n=Fn13251(m,l0,8869383,7)
a=m.M
if n!=0{goto x
}
y:o=Fn13251(m,l0,8572928,6)
a=m.M
if o!=0{goto z
}
A:return
b:C=int32(*_u8(a,uint32(b)+8))
if C==4{goto B
}
ae=Fn13641(m,b,0)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
p=ae
C: *_i64(a,uint32(l1))=p
goto c
B:ad= *_i64(a,uint32(b))
p=ad
goto C
a:return
d:E=int32(*_u8(a,uint32(c)+8))
if E==4{goto D
}
ag=Fn13641(m,c,0)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
q=ag
E: *_i64(a,uint32(l1)+8)=q
goto e
D:af= *_i64(a,uint32(c))
q=af
goto E
f:G=int32(*_u8(a,uint32(d)+8))
if G==4{goto F
}
ai=Fn13641(m,d,0)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
r=ai
G: *_u32(a,uint32(l1)+24)=uint32(r)
goto g
F:ah= *_i64(a,uint32(d))
r=ah
goto G
h:I=int32(*_u8(a,uint32(e)+8))
if I==4{goto H
}
ak=Fn13641(m,e,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
s=ak
I: *_i64(a,uint32(l1)+16)=s
goto i
H:aj= *_i64(a,uint32(e))
s=aj
goto I
j:K=int32(*_u8(a,uint32(f)+8))
if K==4{goto J
}
am=Fn13641(m,f,0)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
t=am
K: *_u32(a,uint32(l1)+28)=uint32(t)
goto k
J:al= *_i64(a,uint32(f))
t=al
goto K
l:N=int32(*_u8(a,uint32(g)+8))
if N==4{goto L
}
ao=Fn13641(m,g,0)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
u=ao
M: *_u32(a,uint32(l1)+32)=uint32(u)
goto m
L:an= *_i64(a,uint32(g))
u=an
goto M
n:P=int32(*_u8(a,uint32(h)+8))
if P==4{goto N
}
aq=Fn13641(m,h,0)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v=aq
O: *_i64(a,uint32(l1)+40)=v
goto o
N:ap= *_i64(a,uint32(h))
v=ap
goto O
p:R=int32(*_u8(a,uint32(i)+8))
if R==4{goto P
}
as=Fn13641(m,i,0)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
w=as
Q: *_i64(a,uint32(l1)+48)=w
goto q
P:ar= *_i64(a,uint32(i))
w=ar
goto Q
r:T=int32(*_u8(a,uint32(j)+8))
if T==4{goto R
}
au=Fn13641(m,j,0)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
x=au
S: *_i64(a,uint32(l1)+72)=x
goto s
R:at= *_i64(a,uint32(j))
x=at
goto S
t:V=int32(*_u8(a,uint32(k)+8))
if V==4{goto T
}
aw=Fn13641(m,k,0)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
y=aw
U: *_i64(a,uint32(l1)+88)=y
goto u
T:av= *_i64(a,uint32(k))
y=av
goto U
v:X=int32(*_u8(a,uint32(l)+8))
if X==4{goto V
}
ay=Fn13641(m,l,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
z=ay
W: *_i64(a,uint32(l1)+104)=z
goto w
V:ax= *_i64(a,uint32(l))
z=ax
goto W
x:Z=int32(*_u8(a,uint32(n)+8))
if Z==4{goto X
}
aA=Fn13641(m,n,0)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
A=aA
Y: *_u32(a,uint32(l1)+56)=uint32(A)
goto y
X:az= *_i64(a,uint32(n))
A=az
goto Y
z:ab=int32(*_u8(a,uint32(o)+8))
if ab==4{goto Z
}
aC=Fn13641(m,o,0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
B=aC
aa: *_i64(a,uint32(l1)+64)=B
goto A
Z:aB= *_i64(a,uint32(o))
B=aB
goto aa
}
func Fn11911(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var O,d,P,Q,g,R,h,i,S,v,j,k,l,w,x,y int32
var n,z,o,e,p,q,T,U,A,V,B,c,W,C,D,E int32
var X,F,G,Y,Z,r,aa,ab,ac,f,s,t,ad,ae,H,af int32
var I,b,ag,J,K,L,ah,N,ai,aj,ak,al,u int32
O=int32(*_u16(a,uint32(l1)))
if O!=256{goto a
}
d= *_i32(a,uint32(l1)+8)
P=int32(*_u16(a,uint32(d)))
if P!=64{goto a
}
Q=int32(*_u8(a,uint32(d)+16))
if Q!=6{goto c
}
g= *_i32(a,uint32(d)+8)
R= *(*int32)(unsafe.Add(a,_consts[57]))
h= *_i32(a,uint32(R)+88)
if g!=h{goto f
}
g:e= *(*int32)(unsafe.Add(a,_consts[78]))
p= *_i32(a,uint32(e)+64)
*_i32(a,uint32(e)+64)=p+1
q= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(p)<uint32(q){goto h
}
*(*int32)(unsafe.Add(a,_consts[79]))=q<<2
U= *_i32(a,uint32(e)+68)
A=Fn11463(m,U,q*112)
a=m.M
V=m.ExcPending
if V!=0{goto b
}
*_i32(a,uint32(e)+68)=A
B=A
i:c=B+p*28
*_i32(a,uint32(c)+24)=184
*_i64(a,uint32(c)+4)= -1
*_i64(a,uint32(c)+12)=4294967295
W= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(c)+20)=W
if l0!=0{goto j
}
k:switch l2{case 0,3:goto l
default:}
m:G= *(*int32)(unsafe.Add(a,_consts[78]))
Y= *_i32(a,uint32(G)+4)
*_i32(a,uint32(G)+4)=Y|131072
return c
d:return u
a:ai=Fn11893(m,l0,l1,l2)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
if ai!= -1{u=0
goto d
}
ak=Fn11895(m,l0,l1,l2,l3)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
u=ak
goto d
c:Z=int32(*_u8(a,uint32(d)+16))
if Z!=6{goto a
}
r= *_i32(a,uint32(d)+8)
aa= *_i32(a,uint32(r)+16)
if aa!=7{goto a
}
ab= *_i32(a,uint32(r)+20)
ac= *_i32(a,uint32(r+23))
if ab^1112493127|(ac^1397506370)!=0{goto a
}
f= *(*int32)(unsafe.Add(a,_consts[78]))
s= *_i32(a,uint32(f)+64)
*_i32(a,uint32(f)+64)=s+1
t= *(*int32)(unsafe.Add(a,_consts[79]))
if uint32(s)<uint32(t){goto n
}
*(*int32)(unsafe.Add(a,_consts[79]))=t<<2
ae= *_i32(a,uint32(f)+68)
H=Fn11463(m,ae,t*112)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
*_i32(a,uint32(f)+68)=H
I=H
o:b=I+s*28
*_i32(a,uint32(b)+24)=200
*_i64(a,uint32(b)+4)= -1
*_i64(a,uint32(b)+12)=4294967295
ag= *(*int32)(unsafe.Add(a,_consts[80]))
*_i32(a,uint32(b)+20)=ag
if l0!=0{goto p
}
q:switch l2{case 0,3:goto r
default:u=b
goto d
}
f:i= *_i32(a,uint32(g)+16)
S= *_i32(a,uint32(h)+16)
if i!=S{goto c
}
v=20
j=0
if i==j{o=j
goto e
}
k=g+v
l=h+v
w=i
s:x=int32(*_u8(a,uint32(k)))
y=int32(*_u8(a,uint32(l)))
if x==y{goto t
}
o=x-y
e:if o!=0{goto c
}
goto g
t:n=1
z=w-n
if z!=0{k=k+n
l=l+n
w=z
goto s
}
o=j
goto e
h:T= *_i32(a,uint32(e)+68)
B=T
goto i
b:return 0
j:C= *(*int32)(unsafe.Add(a,_consts[78]))
D= *_i32(a,uint32(C)+44)
*_i32(a,uint32(C)+44)=D+1
*_i32(a,uint32(c)+12)=D
E=4
*_u8(a,uint32(l0))=uint8(E)
*_u8(a,uint32(c)+27)=uint8(E)
X= *_i32(a,uint32(c)+12)
*_i32(a,uint32(l0)+8)=X
goto k
l:F=2
*_u8(a,uint32(l0))=uint8(F)
*_u8(a,uint32(c)+27)=uint8(F)
goto m
n:ad= *_i32(a,uint32(f)+68)
I=ad
goto o
p:J= *(*int32)(unsafe.Add(a,_consts[78]))
K= *_i32(a,uint32(J)+44)
*_i32(a,uint32(J)+44)=K+1
*_i32(a,uint32(b)+12)=K
L=4
*_u8(a,uint32(l0))=uint8(L)
*_u8(a,uint32(b)+27)=uint8(L)
ah= *_i32(a,uint32(b)+12)
*_i32(a,uint32(l0)+8)=ah
goto q
r:N=2
*_u8(a,uint32(l0))=uint8(N)
*_u8(a,uint32(b)+27)=uint8(N)
return b
}
func Fn12060(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var c,N,w,aB,d,x,y,j,z,aC,aD,aE,aF,O,P,h int32
var aG,aH,aI,aJ,aK,aL,k,aM,aN,Q,aO,R,S,aP,T,aQ int32
var e,aR,l,aS,U,aT,A,B,V,W,X,n,Y,o,Z,aa int32
var p,aU,aV,ab,aW,ac,ad,aX,ae,aY,f,aZ,q,a0,af,a1 int32
var C,D,ag,ah,ai,r,aj,s,ak,E,al,am,F,a2,a3,a4 int32
var an,i,G,a5,a6,H,a7,a8,ao,ap,g,a9,t,ba,aq,bb int32
var I,J,ar,as,at,u,au,v,av,aw,bc,ax,bd,K,ay,az int32
var aA,be,L,bf,bg,b int32
c=1
N=int32(*_u8(a,uint32(l1)+8))
if N==10{goto n
}
d=l1
x=N
y=0
o:j= *_i32(a,uint32(l0)+4)
if int32(uint32(j)>>(uint(x)%32))&1!=0{b=c
goto a
}
if j&29360128==0{goto c
}
if x&255!=8{goto c
}
if j&4194304!=0{goto p
}
p= *_i32(a,uint32(l0))
aU=int32(*_u8(a,uint32(p)+4))
if aU&32!=0{goto q
}
ae=Fn12035(m,p,388)
a=m.M
aY=m.ExcPending
if aY!=0{goto b
}
if ae==0{goto c
}
f=ae
j:aZ= *_i32(a,uint32(d))
q= *_i32(a,uint32(aZ)+16)
if q==f{b=c
goto a
}
a0=int32(*_u8(a,uint32(f)+16))
if a0&1!=0{goto r
}
ai=q
s:r= *_i32(a,uint32(ai)+8)
aj=base.B2i32(r==f)
if r==f{s=aj
goto d
}
if r!=0{ai=r
goto s
}
s=aj
d:ak=s
t:if ak!=0{b=c
goto a
}
c:E= *_i32(a,uint32(l0)+4)
if E&4096!=0{goto u
}
v:if E&32768==0{goto e
}
a4=int32(*_u8(a,uint32(d)+8))
if a4!=8{goto e
}
an= *(*int32)(unsafe.Add(a,_consts[81]))
if an==0{goto f
}
i=an
w:G= *_i32(a,uint32(i)+16)
a5=int32(*_u8(a,uint32(i)+24))
if a5==8{goto x
}
if G!=0{ap=G
goto y
}
H= *_i32(a,uint32(i)+12)
if H!=0{goto z
}
A:ao= *_i32(a,uint32(i)+32)
if ao!=0{i=ao
goto w
}
f:ap=0
y:g=ap
B:if g==0{goto e
}
a9= *_i32(a,uint32(d))
t= *_i32(a,uint32(a9)+16)
if t==g{b=c
goto a
}
ba=int32(*_u8(a,uint32(g)+16))
if ba&1!=0{goto C
}
at=t
D:u= *_i32(a,uint32(at)+8)
au=base.B2i32(u==g)
if u==g{v=au
goto g
}
if u!=0{at=u
goto D
}
v=au
g:av=v
E:if av!=0{b=c
goto a
}
e:if y!=0{goto F
}
if l2==0{goto k
}
if l3!=0{b=0
goto a
}
k:ax= *(*int32)(unsafe.Add(a,_consts[81]))
if l2!=0{goto G
}
K=0
ay= *_i32(a,uint32(ax)+32)
if ay==K{L=K
goto l
}
az= *_i32(a,uint32(ay)+12)
if az==0{L=K
goto l
}
aA=az
H:be= *_i32(a,uint32(aA)+4)
L=int32(uint32(be)>>31)
l:bf=Fn12049(m,E,d,L,l3)
a=m.M
bg=m.ExcPending
if bg!=0{goto b
}
b=bf
a:return b
n:w= *_i32(a,uint32(l1))
aB=int32(*_u8(a,uint32(w)+16))
d=w+8
x=aB
y=w
goto o
p:z= *_i32(a,uint32(l0))
if j&524288!=0{goto I
}
O= *_i32(a,uint32(z))
if O==0{goto c
}
P=z+4
h=P
J:aG=int32(*_u8(a,uint32(h+6)))
if aG&8!=0{goto K
}
k= *_i32(a,uint32(h))
aM=int32(*_u8(a,uint32(k)+4))
if aM&32!=0{goto L
}
T=Fn12035(m,k,388)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto b
}
if T==0{goto h
}
e=T
m:aR= *_i32(a,uint32(d))
l= *_i32(a,uint32(aR)+16)
if l==e{b=c
goto a
}
aS=int32(*_u8(a,uint32(e)+16))
if aS&1!=0{goto M
}
X=l
N:n= *_i32(a,uint32(X)+8)
Y=base.B2i32(n==e)
if n==e{o=Y
goto i
}
if n!=0{X=n
goto N
}
o=Y
i:Z=o
O:if Z!=0{b=c
goto a
}
h:aa=h+8
if uint32(aa)<uint32(P+O<<3){h=aa
goto J
}
goto c
I:aC= *_i32(a,uint32(d))
aD= *_i32(a,uint32(aC)+16)
aE=Fn12061(m,z,aD)
a=m.M
aF=m.ExcPending
if aF==0{return aE
}
b:return 0
K:aH= *_i32(a,uint32(h))
aI= *_i32(a,uint32(d))
aJ= *_i32(a,uint32(aI)+16)
aK=Fn12061(m,aH,aJ)
a=m.M
aL=m.ExcPending
if aL!=0{goto b
}
if aK==0{goto h
}
b=c
goto a
L:aN= *(*int32)(unsafe.Add(a,_consts[82]))
Q= *_i32(a,uint32(k))
if uint32(int32(uint32(Q-1)>>2))<uint32(aN){goto P
}
Q:S=Fn12027(m,k,0,128)
a=m.M
aP=m.ExcPending
if aP!=0{goto b
}
if S!=0{e=S
goto m
}
goto h
P:aO= *(*int32)(unsafe.Add(a,_consts[83]))
R= *_i32(a,uint32(aO+Q))
if R!=0{e=R
goto m
}
goto Q
M:U= *_i32(a,uint32(l)+312)
if U==0{goto R
}
aT= *_i32(a,uint32(l)+328)
A=aT
B=U-1
S:V= *_i32(a,uint32(A))
W=base.B2i32(V==e)
if V==e{o=W
goto i
}
if B!=0{A=A+4
B=B-1
goto S
}
o=W
goto i
R:Z=0
goto O
q:aV= *(*int32)(unsafe.Add(a,_consts[82]))
ab= *_i32(a,uint32(p))
if uint32(int32(uint32(ab-1)>>2))<uint32(aV){goto T
}
U:ad=Fn12027(m,p,0,128)
a=m.M
aX=m.ExcPending
if aX!=0{goto b
}
if ad!=0{f=ad
goto j
}
goto c
T:aW= *(*int32)(unsafe.Add(a,_consts[83]))
ac= *_i32(a,uint32(aW+ab))
if ac!=0{f=ac
goto j
}
goto U
r:af= *_i32(a,uint32(q)+312)
if af==0{goto V
}
a1= *_i32(a,uint32(q)+328)
C=a1
D=af-1
W:ag= *_i32(a,uint32(C))
ah=base.B2i32(ag==f)
if ag==f{s=ah
goto d
}
if D!=0{C=C+4
D=D-1
goto W
}
s=ah
goto d
V:ak=0
goto t
u:al=0
if l3!=0{goto X
}
am=al
Y:F=0
a2=Fn11607(m,d,al,am,F,F,F)
a=m.M
a3=m.ExcPending
if a3!=0{goto b
}
if a2!=0{b=c
goto a
}
goto v
X:am=2
goto Y
x:a6= *_i32(a,uint32(G)+16)
g=a6
goto B
z:a7=int32(*_u8(a,uint32(H)))
if a7!=1{goto f
}
a8= *_i32(a,uint32(H)+12)
if a8!=0{goto f
}
goto A
C:aq= *_i32(a,uint32(t)+312)
if aq==0{goto Z
}
bb= *_i32(a,uint32(t)+328)
I=bb
J=aq-1
aa:ar= *_i32(a,uint32(I))
as=base.B2i32(ar==g)
if ar==g{v=as
goto g
}
if J!=0{I=I+4
J=J-1
goto aa
}
v=as
goto g
Z:av=0
goto E
F:aw=0
if l2&l3!=0{b=aw
goto a
}
bc= *_i32(a,uint32(y)+24)
if bc==0{goto k
}
b=aw
goto a
G:bd= *_i32(a,uint32(ax)+12)
aA=bd
goto H
}
func Fn12315(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var Q,R,S,T,U,f,n,o,V,d,p,q,r,W,s,t int32
var u,v,w,X,Y,g,x,Z,y,z,aa,ab,A,ac,ad,h int32
var ae,af,i,ag,B,ah,C,ai,aj,ak,al,b,D,am,an,E int32
var ao,ap,aq,F,ar,as,c,G,H,I,at,j,J,au,e,av int32
var K,aw,ax,k,ay,L,az,N,aA,aB,aC,l,aD,O,aE,P int32
var aF,aG,aH,aI int32
var aJ int64
Q=m.G0
R=m.G4
if Q-R<65536{goto i
}
S=m.G0
m.G0=S-32
*_i32(a,uint32(l0))=l1
T= *_i32(a,uint32(l1)+32)
U= *_i32(a,uint32(l1)+4)
f=l0+U
n=int32(*_u8(a,uint32(f)+8))
if n==12{goto j
}
d=f
p=n
k:q=p&255
if q!=8{goto l
}
s=d
m:t= *_i32(a,uint32(s))
u= *_i32(a,uint32(l1)+8)
v=l0+u
w=int32(*_u8(a,uint32(v)+8))
if w==0{goto n
}
g=v
x=w
o:if x&255!=6{goto p
}
Z= *_i32(a,uint32(g))
b=0
D=Z
q:am= *_i32(a,uint32(t)+20)
an= *_i32(a,uint32(am)+24)
E=m.T0[an].(func(*base.Module,int32,int32,int32,int32)int32)(m,t,D,l0+T,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if b==0{goto c
}
ap=int32(*_u8(a,uint32(b)+4))
if ap&64!=0{goto c
}
aq= *_i32(a,uint32(b))
F=aq-1
*_i32(a,uint32(b))=F
if F!=0{goto c
}
Fn11415(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
c:as=int32(*_u8(a,uint32(l1)+27))
if as==0{goto d
}
if E==0{goto d
}
c=E
r:G= *_i32(a,uint32(c)+8)
if G&65280==0{e=c
goto e
}
if G&255==10{goto s
}
j=c
t:J= *_i32(a,uint32(j))
au= *_i32(a,uint32(J))
*_i32(a,uint32(J))=au+1
e=j
e:aJ= *_i64(a,uint32(e))
av= *_i32(a,uint32(l1)+12)
K=l0+av
aw= *_i32(a,uint32(e)+8)
*_i32(a,uint32(K)+8)=aw
*_i64(a,uint32(K))=aJ
d:ax= *_i32(a,uint32(l1)+32)
k=l0+ax
ay=int32(*_u8(a,uint32(k)+9))
if ay==0{goto b
}
L= *_i32(a,uint32(k))
az= *_i32(a,uint32(L))
N=az-1
*_i32(a,uint32(L))=N
if N!=0{goto b
}
aA= *_i32(a,uint32(k))
Fn13802(m,aA)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
b:aC= *_i32(a,uint32(l1)+4)
l=l0+aC
aD=int32(*_u8(a,uint32(l)+9))
if aD==0{goto f
}
O= *_i32(a,uint32(l))
aE= *_i32(a,uint32(O))
P=aE-1
*_i32(a,uint32(O))=P
if P!=0{goto f
}
aF= *_i32(a,uint32(l))
Fn13802(m,aF)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
f:aH= *_i32(a,uint32(l0))
aI=m.G0
m.G0=aI+32
return aH+56
i:base.Wasm_trap_unreachable()
for{}
p:h=Fn13649(m,g)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if h!=0{b=h
D=h
goto q
}
af= *_i32(a,uint32(l1)+32)
i=l0+af
ag=int32(*_u8(a,uint32(i)+9))
if ag==0{goto g
}
B= *_i32(a,uint32(i))
ah= *_i32(a,uint32(B))
C=ah-1
*_i32(a,uint32(B))=C
if C!=0{goto g
}
ai= *_i32(a,uint32(i))
Fn13802(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
g:ak=int32(*_u8(a,uint32(l1)+27))
if ak&6==0{goto b
}
al= *_i32(a,uint32(l1)+12)
*_i32(a,uint32(l0+al)+8)=0
goto b
h:y= *_i32(a,uint32(l1)+8)
z=l0+y
aa=int32(*_u8(a,uint32(z)+8))
if aa!=0{goto u
}
Fn12090(m,y,l0)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
A=28089048
v:Fn12307(m,d,A,l1,l0)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=int32(*_u8(a,uint32(l1)+27))
if ad==0{goto d
}
c=28089048
goto r
j:o= *_i32(a,uint32(f))
V=int32(*_u8(a,uint32(o)+8))
d=o
p=V
goto k
l:if q!=10{goto h
}
r= *_i32(a,uint32(d))
W=int32(*_u8(a,uint32(r)+16))
if W!=8{goto h
}
s=r+8
goto m
n:Fn12090(m,u,l0)
a=m.M
X=m.ExcPending
if X==0{Y=int32(*(*uint8)(unsafe.Add(a,_consts[84])))
g=28089048
x=Y
goto o
}
a:return 0
u:A=z
goto v
s:H= *_i32(a,uint32(c))
I=H+8
at=int32(*_u8(a,uint32(H)+17))
if at==0{e=I
goto e
}
j=I
goto t
}
func Fn12451(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,H,g,I,c,i,o,J,k,K,L,N,O,P,p,e int32
var Q,q,l,R,r,S,s,t,u,v,d,w,T,U,V,h int32
var W,X,b,x,Y,Z,aa,y,ab,z,ac,ad,A,ae,B,f int32
var af,C,n,ag,D,ah,ai,aj,E,ak,al,F,am,an,G int32
j= *_i32(a,uint32(l1)+4)
H= *_i32(a,uint32(l1)+8)
g=l0+H
I=int32(*_u8(a,uint32(g)+8))
if I==6{goto d
}
*_i32(a,uint32(l0))=l1
d= *_i32(a,uint32(j))
w=int32(*_u8(a,uint32(g)+8))
if w!=6{goto e
}
h= *_i32(a,uint32(g))
W=int32(*_u8(a,uint32(h)+4))
if W&64!=0{b=h
goto c
}
X= *_i32(a,uint32(h))
*_i32(a,uint32(h))=X+1
b=h
c:x= *_i32(a,uint32(b)+16)
if x==0{goto f
}
ae= *_i32(a,uint32(d)+16)
B=ae+x
f=Fn11462(m,(B+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(f)+16)=B
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
C=f+20
n= *_i32(a,uint32(d)+16)
if n!=0{goto g
}
h:ag= *_i32(a,uint32(b)+16)
D=ag+1
if D!=0{goto i
}
j:ah= *_i32(a,uint32(b)+4)
ai= *_i32(a,uint32(d)+4)
aj= *_i32(a,uint32(l1)+12)
E=l0+aj
*_i32(a,uint32(E))=f
*_i32(a,uint32(E)+8)=262
*_i32(a,uint32(f)+4)=ai&ah&512|22
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{goto b
}
al= *_i32(a,uint32(b))
F=al-1
*_i32(a,uint32(b))=F
if F!=0{goto b
}
k:Fn11415(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:an= *_i32(a,uint32(l0))
G=an
l:return G+28
d:c= *_i32(a,uint32(j))
i= *_i32(a,uint32(g))
o= *_i32(a,uint32(i)+16)
if o==0{goto m
}
N= *_i32(a,uint32(i)+4)
O= *_i32(a,uint32(c)+4)
P= *_i32(a,uint32(c)+16)
p=P+o
e=Fn11462(m,(p+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(e)+16)=p
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
q=e+20
l= *_i32(a,uint32(c)+16)
if l!=0{goto n
}
o:R= *_i32(a,uint32(i)+16)
r=R+1
if r!=0{goto p
}
q: *_i32(a,uint32(e)+4)=N&O&512|22
S= *_i32(a,uint32(l1)+12)
s=l0+S
*_i32(a,uint32(s))=e
t=s
r:u=t
v=262
s: *_i32(a,uint32(u)+8)=v
G=l1
goto l
m:J= *_i32(a,uint32(l1)+12)
k=l0+J
*_i32(a,uint32(k))=c
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{u=k
v=6
goto s
}
L= *_i32(a,uint32(c))
*_i32(a,uint32(c))=L+1
t=k
goto r
a:return 0
n:base.MemoryCopy(m,q,c+20,l)
goto o
p:base.MemoryCopy(m,q+l,i+20,r)
goto q
e:if w==0{goto t
}
u:U=Fn13655(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=U
goto c
t:Fn12086(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto u
f:Y=int32(*_u8(a,uint32(j)+9))
if Y!=0{goto v
}
w:aa= *_i32(a,uint32(l1)+12)
y=l0+aa
*_i32(a,uint32(y))=d
ab= *_i32(a,uint32(d)+4)
if ab&64!=0{goto x
}
z=262
y: *_i32(a,uint32(y)+8)=z
ac=int32(*_u8(a,uint32(b)+4))
if ac&64!=0{goto b
}
ad= *_i32(a,uint32(b))
A=ad-1
*_i32(a,uint32(b))=A
if A==0{goto k
}
goto b
v:Z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Z+1
goto w
x:z=6
goto y
g:base.MemoryCopy(m,C,d+20,n)
goto h
i:base.MemoryCopy(m,C+n,b+20,D)
goto j
}
func Fn12455(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,H,g,I,c,i,o,J,k,K,L,N,O,P,p,e int32
var Q,q,l,R,r,S,s,t,u,v,w,T,U,V,h,W int32
var X,b,d,x,Y,Z,aa,y,ab,z,ac,ad,A,ae,B,f int32
var af,C,n,ag,D,ah,ai,aj,E,ak,al,F,am,an,G int32
j= *_i32(a,uint32(l1)+8)
H= *_i32(a,uint32(l1)+4)
g=l0+H
I=int32(*_u8(a,uint32(g)+8))
if I==6{goto d
}
*_i32(a,uint32(l0))=l1
w=int32(*_u8(a,uint32(g)+8))
if w!=6{goto e
}
h= *_i32(a,uint32(g))
W=int32(*_u8(a,uint32(h)+4))
if W&64!=0{b=h
goto c
}
X= *_i32(a,uint32(h))
*_i32(a,uint32(h))=X+1
b=h
c:d= *_i32(a,uint32(j))
x= *_i32(a,uint32(b)+16)
if x==0{goto f
}
ae= *_i32(a,uint32(d)+16)
B=ae+x
f=Fn11462(m,(B+28)&-8)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
*_i32(a,uint32(f)+16)=B
*_i64(a,uint32(f)+8)=0
*_i32(a,uint32(f))=1
C=f+20
n= *_i32(a,uint32(b)+16)
if n!=0{goto g
}
h:ag= *_i32(a,uint32(d)+16)
D=ag+1
if D!=0{goto i
}
j:ah= *_i32(a,uint32(d)+4)
ai= *_i32(a,uint32(b)+4)
aj= *_i32(a,uint32(l1)+12)
E=l0+aj
*_i32(a,uint32(E))=f
*_i32(a,uint32(E)+8)=262
*_i32(a,uint32(f)+4)=ah&ai&512|22
ak=int32(*_u8(a,uint32(b)+4))
if ak&64!=0{goto b
}
al= *_i32(a,uint32(b))
F=al-1
*_i32(a,uint32(b))=F
if F!=0{goto b
}
k:Fn11415(m,b)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
b:an= *_i32(a,uint32(l0))
G=an
l:return G+28
d:c= *_i32(a,uint32(j))
i= *_i32(a,uint32(g))
o= *_i32(a,uint32(i)+16)
if o==0{goto m
}
N= *_i32(a,uint32(c)+4)
O= *_i32(a,uint32(i)+4)
P= *_i32(a,uint32(c)+16)
p=P+o
e=Fn11462(m,(p+28)&-8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
*_i32(a,uint32(e)+16)=p
*_i64(a,uint32(e)+8)=0
*_i32(a,uint32(e))=1
q=e+20
l= *_i32(a,uint32(i)+16)
if l!=0{goto n
}
o:R= *_i32(a,uint32(c)+16)
r=R+1
if r!=0{goto p
}
q: *_i32(a,uint32(e)+4)=N&O&512|22
S= *_i32(a,uint32(l1)+12)
s=l0+S
*_i32(a,uint32(s))=e
t=s
r:u=t
v=262
s: *_i32(a,uint32(u)+8)=v
G=l1
goto l
m:J= *_i32(a,uint32(l1)+12)
k=l0+J
*_i32(a,uint32(k))=c
K=int32(*_u8(a,uint32(c)+4))
if K&64!=0{u=k
v=6
goto s
}
L= *_i32(a,uint32(c))
*_i32(a,uint32(c))=L+1
t=k
goto r
a:return 0
n:base.MemoryCopy(m,q,i+20,l)
goto o
p:base.MemoryCopy(m,q+l,c+20,r)
goto q
e:if w==0{goto t
}
u:U=Fn13655(m,g)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
b=U
goto c
t:Fn12084(m,l0)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
goto u
f:Y=int32(*_u8(a,uint32(j)+9))
if Y!=0{goto v
}
w:aa= *_i32(a,uint32(l1)+12)
y=l0+aa
*_i32(a,uint32(y))=d
ab= *_i32(a,uint32(d)+4)
if ab&64!=0{goto x
}
z=262
y: *_i32(a,uint32(y)+8)=z
ac=int32(*_u8(a,uint32(b)+4))
if ac&64!=0{goto b
}
ad= *_i32(a,uint32(b))
A=ad-1
*_i32(a,uint32(b))=A
if A==0{goto k
}
goto b
v:Z= *_i32(a,uint32(d))
*_i32(a,uint32(d))=Z+1
goto w
x:z=6
goto y
g:base.MemoryCopy(m,C,b+20,n)
goto h
i:base.MemoryCopy(m,C+n,d+20,D)
goto j
}
func Fn13235(m*base.Module,l0 int32,l1 int32){a:=m.M
var V,v,W,h,X,d,c,Y,Z,i,aa,w,ab,o,p,x int32
var y,z,j,A,k,B,ac,q,ad,ae,af,ag,C,ah,b,ai int32
var aj,ak,al,am,an,ao,D,E,e,F,G,H,r,ap,aq,ar int32
var f,as,at,I,au,av,J,K,aw,ax,ay,az,L,N,g,O int32
var P,Q,s,aA,aB,aC,l,aD,t,R,S,T,aE,u,U,aF int32
var n,aG,aH int32
var aI int64
_=av
V= *_i32(a,uint32(l0)+28)
if V!=1{goto h
}
d=l0+48
c= *(*int32)(unsafe.Add(a,_consts[85]))
Y=int32(*_u8(a,uint32(l0)+56))
if Y==8{goto i
}
q=c
j:if q==0{goto k
}
ae= *_i32(a,uint32(q)+4)
Fn11503(m,3,1,ae+20,0,d)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
return
h:v=1
Fn11502(m,v,v)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
h=0
Fn11503(m,1,h,h,h,h)
a=m.M
X=m.ExcPending
if X==0{return
}
a:return
b:ag=int32(*_u8(a,uint32(l0)+57))
if ag!=0{goto l
}
m:b= *_i32(a,uint32(l0)+16)
ai=int32(*_u8(a,uint32(b)+64))
if ai!=0{goto c
}
aj= *_i32(a,uint32(b)+48)
if aj==0{goto c
}
ak= *_i32(a,uint32(b)+136)
if ak!=0{goto c
}
Fn13228(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=int32(*_u8(a,uint32(b)+204))
an=am|4
*_u8(a,uint32(b)+204)=uint8(an)
c:ao= *_i32(a,uint32(b)+48)
if ao!=0{goto n
}
Fn11994(m,d)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
o:return
i:if c==0{goto b
}
Z= *_i32(a,uint32(d))
i= *_i32(a,uint32(Z)+16)
if i==c{goto b
}
aa=int32(*_u8(a,uint32(c)+16))
if aa&1!=0{goto p
}
z=i
q:j= *_i32(a,uint32(z)+8)
A=base.B2i32(j==c)
if j==c{k=A
goto d
}
if j!=0{z=j
goto q
}
k=A
d:B=k
r:if B!=0{goto b
}
ac= *(*int32)(unsafe.Add(a,_consts[85]))
q=ac
goto j
p:w= *_i32(a,uint32(i)+312)
if w==0{goto s
}
ab= *_i32(a,uint32(i)+328)
o=ab
p=w-1
t:x= *_i32(a,uint32(o))
y=base.B2i32(x==c)
if x==c{k=y
goto d
}
if p!=0{o=o+4
p=p-1
goto t
}
k=y
goto d
s:B=0
goto r
k:Fn11503(m,9,1,0,18,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
return
l:C= *_i32(a,uint32(d))
ah= *_i32(a,uint32(C))
*_i32(a,uint32(C))=ah+1
goto m
n:D= *_i32(a,uint32(b)+136)
if D==0{f=b
goto e
}
E= *_i32(a,uint32(b)+148)
if E==0{goto u
}
r=E
v:ap= *_i32(a,uint32(r)+48)
if ap!=0{f=r
goto e
}
aq=Fn13227(m,b)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
f=aq
e:as=int32(*_u8(a,uint32(f)+204))
if as&1!=0{goto w
}
av=28089392
J= *(*int32)(unsafe.Add(a,_consts[81]))
K= *_i32(a,uint32(f)+48)
*(*int32)(unsafe.Add(a,_consts[81]))=K
*_i32(a,uint32(K)+32)=J
Fn11994(m,d)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax=int32(*_u8(a,uint32(f)+128))
if ax!=0{goto x
}
y: *(*int32)(unsafe.Add(a,_consts[81]))=J
Fn13228(m,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
L= *_i32(a,uint32(b)+136)
if L==0{l=b
goto f
}
N= *_i32(a,uint32(b)+148)
if N==0{goto z
}
s=N
A:aA= *_i32(a,uint32(s)+48)
if aA!=0{l=s
goto f
}
aB=Fn13227(m,b)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
l=aB
f:aD= *_i32(a,uint32(b)+48)
if aD==0{goto o
}
t=l+56
R= *_i32(a,uint32(l)+64)
if R&65280==0{n=t
goto g
}
if R&255==10{goto B
}
u=t
C:U= *_i32(a,uint32(u))
aF= *_i32(a,uint32(U))
*_i32(a,uint32(U))=aF+1
n=u
g:aI= *_i64(a,uint32(n))
aG= *_i32(a,uint32(n)+8)
*_i32(a,uint32(l1)+8)=aG
*_i64(a,uint32(l1))=aI
return
u:e=D
D:F= *_i32(a,uint32(e)+136)
if F!=0{e=F
goto D
}
G= *_i32(a,uint32(e)+148)
if G!=0{goto E
}
F: *_i32(a,uint32(e)+148)=b
*_i32(a,uint32(b)+148)=e
r=e
goto v
E:H=0
*_i32(a,uint32(G)+148)=H
*_i32(a,uint32(e)+148)=H
goto F
w:Fn13803(m,d)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
I=0
Fn13876(m,I,8642445,I)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
return
x:Fn13803(m,f+120)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
*_i32(a,uint32(f)+128)=0
goto y
z:g=L
G:O= *_i32(a,uint32(g)+136)
if O!=0{g=O
goto G
}
P= *_i32(a,uint32(g)+148)
if P!=0{goto H
}
I: *_i32(a,uint32(g)+148)=b
*_i32(a,uint32(b)+148)=g
s=g
goto A
H:Q=0
*_i32(a,uint32(P)+148)=Q
*_i32(a,uint32(g)+148)=Q
goto I
B:S= *_i32(a,uint32(t))
T=S+8
aE=int32(*_u8(a,uint32(S)+17))
if aE==0{n=T
goto g
}
u=T
goto C
}
func Fn13365(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var F,f,h,q,b,r,s,G,H,t,u,c,d,v,w,I int32
var x,y,z,J,A,k,K,L,B,N,g,C,l,D,E,n int32
var e,O,o,P,Q,R,p,S,i,T,U,j,V,W,X,Y int32
var Z,aa,ab,ac int32
F=m.G0
f=F-16
m.G0=f
h= *_i32(a,uint32(l1)+36)
if h!=0{goto g
}
t= *_i32(a,uint32(l2)+36)
if t==0{goto a
}
u= *_i32(a,uint32(t+l3<<2))
if u==0{goto a
}
c=0
d=u
h:v= *_i32(a,uint32(d)+4)
if v&268435456==0{goto c
}
w= *_i32(a,uint32(l1)+4)
if w&512==0{goto i
}
j:if h==0{goto c
}
I= *_i32(a,uint32(h+l3<<2))
if I==0{goto c
}
e: *_i32(a,uint32(d)+4)=v& -268435457
c:if c==0{goto a
}
x= *_i32(a,uint32(c)+16)
if x!=0{goto k
}
y=c
l: *_i32(a,uint32(d)+16)=y
z= *_i32(a,uint32(c)+4)
if z&4==0{goto m
}
J= *_i32(a,uint32(d)+4)
*_i32(a,uint32(d)+4)=J|8
a:m.G0=f+16
return
n:Z= *_i32(a,uint32(c)+12)
aa= *_i32(a,uint32(Z)+4)
ab= *_i32(a,uint32(c)+8)
*_i32(a,uint32(f)+4)=ab
*_i32(a,uint32(f))=aa
Fn13872(m,64,9557289,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto b
}
base.Wasm_trap_unreachable()
for{}
m:if z&32!=0{goto n
}
W= *_i32(a,uint32(d)+12)
X= *_i32(a,uint32(c)+12)
Fn13367(m,d,W,c,X,l0,0,124)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
goto a
f:if B==0{goto o
}
p:P=int32(*_u8(a,uint32(b)))
if P==1{goto q
}
p= *_i32(a,uint32(b)+84)
if p!=0{goto r
}
s:i= *_i32(a,uint32(b)+8)
if i==0{j=b
goto d
}
T=int32(*_u8(a,uint32(i)+4))
if T&64!=0{j=b
goto d
}
U= *_i32(a,uint32(i))
*_i32(a,uint32(i))=U+1
j=b
d:V= *_i32(a,uint32(l2)+36)
*_i32(a,uint32(V+l3<<2))=j
goto a
t:A= *_i32(a,uint32(l2)+4)
if A&512==0{goto u
}
v:k= *_i32(a,uint32(l2)+36)
if k!=0{goto w
}
x:L= *_i32(a,uint32(l0)+16)
*_i32(a,uint32(l0)+16)=L|16
B=k
goto f
g:q=l3<<2
b= *_i32(a,uint32(h+q))
r= *_i32(a,uint32(l2)+36)
if r!=0{goto y
}
z:if b==0{goto a
}
G=int32(*_u8(a,uint32(b)+4))
if G&64!=0{goto t
}
H= *_i32(a,uint32(l2)+36)
B=H
goto f
y:s= *_i32(a,uint32(q+r))
if s!=0{c=b
d=s
goto h
}
goto z
i:if l3==0{goto e
}
if w&128==0{goto e
}
goto j
k:y=x
goto l
u:if l3==0{goto a
}
if A&128==0{goto a
}
goto v
w:K= *_i32(a,uint32(k+l3<<2))
if K!=0{goto a
}
goto x
o:N= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(l0)+320)=N+1
g= *(*int32)(unsafe.Add(a,_consts[86]))
C= *_i32(a,uint32(g)+4)
l= *_i32(a,uint32(g))
if 8<=uint32(C-l){goto A
}
D=24
E=C-g
if uint32(E)<=uint32(D){goto B
}
n=E
C:e=Fn11462(m,n)
a=m.M
O=m.ExcPending
if O!=0{goto b
}
*_i32(a,uint32(e)+8)=g
*(*int32)(unsafe.Add(a,_consts[86]))=e
*_i32(a,uint32(e)+4)=e+n
*_i32(a,uint32(e))=e+24
o=e+16
D: *_i32(a,uint32(l2)+36)=o
*_i64(a,uint32(o))=0
goto p
A: *_i32(a,uint32(g))=l+8
o=l
goto D
B:n=D
goto C
b:return
q:Q=Fn13368(m,b,l0)
a=m.M
R=m.ExcPending
if R!=0{goto b
}
j=Q
goto d
r:S= *_i32(a,uint32(p))
*_i32(a,uint32(p))=S+1
goto s
}
func Fn13465(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var z,R,e,A,B,S,T,h,C,D,E,q,F,G,j,l int32
var f,U,V,d,H,g,b,c,W,I,J,r,s,K,X,Y int32
var Z,aa,t,L,n,ab,N,O,ac,i,o,p,u,P,ad,v int32
var ae,af,ag,ah,Q,w,x,y,k int32
z=0
R=m.G0
e=R-32
m.G0=e
A=8644740
B= *_i32(a,uint32(l2)+4)
if B== -2{goto j
}
*_i32(a,uint32(e))=B
S= *_i32(a,uint32(l2))
T=int32(*_i16(a,uint32(S)))
h=int32(*_i16(a,uint32(T<<1)+uint32(_consts[87])))
if h== -953{goto c
}
C=(0-h)&(h>>31)
D=185
E=11086-h
if D<=E{goto k
}
q=E
l:if q<=C{goto c
}
F=0
if F<h{goto m
}
G=F
n:j=C
l=G<<1
f=z
o:if j==1{d=f
goto d
}
U=int32(*_i16(a,uint32(l)+uint32(_consts[88])))
if j!=U{d=f
goto d
}
V=int32(*_u16(a,uint32(l)+uint32(_consts[89])))
if V==64929{d=f
goto d
}
if f==4{goto e
}
*_i32(a,uint32(e|4+f<<2))=j
d=f+1
d:H=j+1
if H<q{j=H
l=l+2
f=d
goto o
}
switch d+2{case 0:k=d
goto b
default:case 2:goto c
}
g=d+1
switch d+3{case 0:k=g
goto b
default:b=g
c=A
case 3:goto p
case 4:goto q
case 5:goto r
case 6:goto s
case 7:goto t
}
a:W=Fn37997(m,c)
a=m.M
I=1
J=W-b<<(uint(I)%32)+I
if b<=0{goto u
}
r=J
s=e
K=b
v:X= *_i32(a,uint32(s))
Y= *_i32(a,uint32(X<<2)+uint32(_consts[90]))
Z=Fn13467(m,0,Y)
a=m.M
aa=m.ExcPending
if aa!=0{goto f
}
t=Z+r
if r<=t{goto w
}
k= -2
b:m.G0=e+32
return k
j:b=z
c=A
goto a
e:b=1
c=8619023
goto a
c: *_i32(a,uint32(e)+4)= -2
goto e
k:q=D
goto l
m:G=h
goto n
t:b=g
c=8613552
goto a
s:b=g
c=8613612
goto a
r:b=g
c=8613666
goto a
q:b=g
c=8616789
goto a
p:b=g
c=8619023
goto a
g:ab= *_i32(a,uint32(l0))
if ab<n{goto x
}
ac= *_i32(a,uint32(l1))
i=0
o=ac
p=c
y:u=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(o))=uint8(u)
if u!=37{goto z
}
ad=int32(*_u8(a,uint32(p)+1))
if ad!=115{goto h
}
if b<=i{goto h
}
v=2
ae= *_i32(a,uint32(e+i<<(uint(v)%32)))
af= *_i32(a,uint32(ae<<(uint(v)%32))+uint32(_consts[90]))
ag=Fn13467(m,o,af)
a=m.M
ah=m.ExcPending
if ah!=0{goto f
}
w=i+1
x=ag
y=v
i:i=w
o=o+x
p=p+y
goto y
u:n=J
goto g
f:return 0
w:L=K-1
if L!=0{r=t
s=s+4
K=L
goto v
}
n=t
goto g
x:N=n<<1
if N<n{goto A
}
O=N
B: *_i32(a,uint32(l0))=O
k= -1
goto b
A:O=2147483647
goto B
z:P=1
if u!=0{w=i
x=P
y=P
goto i
}
k=0
goto b
h:Q=1
w=i
x=Q
y=Q
goto i
}
func Fn14030(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var z,b,j,A,o,p,q,B,k,g,C,D,r,E,F,s int32
var t,l,G,H,u,I,J,K,v,L,w,N,O,P,Q,R int32
var S,n,d,e,f,c,x,y,i,T,U,h int32
var V,W,X,Y,Z,aa int64
_,_=Q,T
z=m.G0
b=z-48
m.G0=b
j= -1
if l0<0{goto h
}
A= *(*int32)(unsafe.Add(a,_consts[91]))
if A<=l0{goto i
}
o= *(*int32)(unsafe.Add(a,_consts[92]))
if o==0{goto j
}
p=o+l0*20
q= *_i32(a,uint32(p))
if 0<=q{k=q
goto e
}
B=int32(*_u8(a,uint32(p)+8))
if B!=1{k=l0
goto e
}
*(*int32)(unsafe.Add(a,_consts[60]))=8
k= -1
e:g=k
d:if g<0{h=j
goto c
}
C= *(*int32)(unsafe.Add(a,_consts[93]))
if C<=g{goto f
}
D= *(*int32)(unsafe.Add(a,_consts[94]))
r=D+g*12
E=int32(*_u8(a,uint32(r)))
if E!=1{goto f
}
F=int32(*_u8(a,uint32(r)+2))
if F!=1{goto k
}
f: *(*int32)(unsafe.Add(a,_consts[60]))=57
h=j
c:m.G0=b+48
return h
h:g=l0
goto d
i:g=l0
goto d
j:g=l0
goto d
k:if l3!=0{goto l
}
if l4!=0{*(*int32)(unsafe.Add(a,_consts[60]))=21
h=j
goto c
}
l:if l1!=0{goto m
}
s=0
n:if s==0{goto o
}
Q=base.B2i32(l1!=2147483647)
if l1!=2147483647{goto g
}
if l2!=51{goto g
}
if l4==8{goto p
}
*(*int32)(unsafe.Add(a,_consts[60]))=28
b:h= -1
goto c
q: *(*int32)(unsafe.Add(a,_consts[60]))=28
goto b
a:x=2147483647
if uint32(x)<=uint32(c){goto r
}
y=c
s:i=m.Gophper.Sock_setopt(m,g,d,e,f,y)
a=m.M
if i==0{h=i
goto c
}
if i==27{goto t
}
u: *(*int32)(unsafe.Add(a,_consts[60]))=i
goto b
m:s=base.B2i32(l1!=41)
goto n
o:t=l2-42
if 5<uint32(t){d=l1
e=l2
f=l3
c=l4
goto a
}
if l1!=0{goto v
}
l=1
w:if int32(1)<<(uint(t)%32)&54==0{goto x
}
if 272<=uint32(l4){goto y
}
*(*int32)(unsafe.Add(a,_consts[60]))=28
goto b
v:l=2
goto w
x:if!(144<=uint32(l4)){*(*int32)(unsafe.Add(a,_consts[60]))=28
goto b
}
G= *_i32(a,uint32(l3))
*_i32(a,uint32(b))=G
H=int32(*_u16(a,uint32(l3)+16))
if H!=l{goto z
}
if l1!=0{goto A
}
I= *_i32(a,uint32(l3)+20)
*_i32(a,uint32(b)+4)=I
d=0
e=l2
f=b
c=8
goto a
z: *(*int32)(unsafe.Add(a,_consts[60]))=28
goto b
A:u=b|4
V= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(u)+8)=V
W= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(u))=W
d=l1
e=l2
f=b
c=20
goto a
y:J= *_i32(a,uint32(l3))
*_i32(a,uint32(b))=J
K=int32(*_u16(a,uint32(l3)+16))
if l!=K{goto q
}
if l1!=0{goto B
}
N= *_i32(a,uint32(l3)+20)
*_i32(a,uint32(b)+4)=N
O=int32(*_u16(a,uint32(l3)+144))
if O==1{goto C
}
D: *(*int32)(unsafe.Add(a,_consts[60]))=28
goto b
C:P= *_i32(a,uint32(l3)+148)
*_i32(a,uint32(b)+8)=P
d=0
e=l2
f=b
c=12
goto a
B:v=b|4
X= *_i64(a,uint32(l3)+32)
*_i64(a,uint32(v)+8)=X
Y= *_i64(a,uint32(l3)+24)
*_i64(a,uint32(v))=Y
L=int32(*_u16(a,uint32(l3)+144))
if L!=2{goto D
}
w=b+20
Z= *_i64(a,uint32(l3)+160)
*_i64(a,uint32(w)+8)=Z
aa= *_i64(a,uint32(l3)+152)
*_i64(a,uint32(w))=aa
d=l1
e=l2
f=b
c=36
goto a
g:if l1!=2147483647{d=l1
e=l2
f=l3
c=l4
goto a
}
n=1
switch l2-66{case 0:goto E
case 1:goto F
default:d=n
e=l2
f=l3
c=l4
goto a
}
p:R=int32(*_u16(a,uint32(l3)))
S= *_i32(a,uint32(l3)+4)
d=1
e=51
f=S
c=R<<3
goto a
E:d=n
e=20
f=l3
c=l4
goto a
F:d=n
e=21
f=l3
c=l4
goto a
r:y=x
goto s
t:T=Fn14117(m)
a=m.M
U=m.ExcPending
if U==0{goto u
}
return 0
}
func Fn15260(m*base.Module,l0 int32){a:=m.M
var h,i,d,j,k,l,I,n,o,p,q,J,r,e,s,c int32
var t,u,K,v,w,L,N,x,O,P,y,Q,R,z,S,T int32
var A,U,V,B,W,b,C,X,f,D,Y,E,Z,F,aa,G int32
var ab,ac int32
var H,g int64
h=0
if l0==h{goto c
}
i= *_i32(a,uint32(l0)+40)
if i<=0{goto d
}
d=i
f:j=1
k=d-j
*_i32(a,uint32(l0)+40)=k
l= *_i32(a,uint32(l0)+48)
if d!=j{goto g
}
n=h
h: *_i32(a,uint32(l0)+36)=n
o=l+k<<2
p= *_i32(a,uint32(o))
q=0
*_i32(a,uint32(o))=q
if p==q{goto d
}
Fn15292(m,p)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
r= *_i32(a,uint32(l0)+40)
if 0<r{d=r
goto f
}
d: *_i32(a,uint32(l0)+236)=0
*_i64(a,uint32(l0)+36)=0
e= *_i32(a,uint32(l0)+244)
if e!=0{goto i
}
j: *_i32(a,uint32(l0)+232)=e
H=0
*_i64(a,uint32(l0)+52)=H
s=0
*_i32(a,uint32(l0)+328)=s
*_i64(a,uint32(l0)+184)=H
c= *_i32(a,uint32(l0)+484)
if c==s{goto b
}
*_i64(a,uint32(c)+16)=9223372032559808512
t=0
*_i32(a,uint32(c)+8)=t
u= *_i32(a,uint32(c)+12)
if u==t{goto b
}
K= *_i32(a,uint32(c)+4)
v=K<<3
if v==0{goto b
}
base.MemoryFill(m,u,int32(0),v)
b:w= *_i32(a,uint32(l0)+20)
if w!=0{goto k
}
l:x= *_i32(a,uint32(l0)+24)
if x!=0{goto m
}
n:y= *_i32(a,uint32(l0)+224)
if y!=0{goto o
}
p:z= *_i32(a,uint32(l0)+228)
if z!=0{goto q
}
r:A= *_i32(a,uint32(l0)+180)
if A!=0{goto s
}
t:B= *_i32(a,uint32(l0)+8)
if B!=0{goto u
}
v:b=0
*_i32(a,uint32(l0)+92)=b
*_i32(a,uint32(l0)+28)= -1
*_i64(a,uint32(l0)+8)=4294967296
*_i32(a,uint32(l0)+172)=b
C=1
*_i32(a,uint32(l0)+356)=C
*_i32(a,uint32(l0)+100)=C
*_i32(a,uint32(l0)+204)=b
*_i32(a,uint32(l0)+68)=b
g=0
*_i64(a,uint32(l0)+212)=g
*_i64(a,uint32(l0)+468)=g
*_i32(a,uint32(l0)+444)=b
*_i32(a,uint32(l0)+284)=b
*_i32(a,uint32(l0)+248)=b
*_i64(a,uint32(l0)+84)=g
X= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(l0)+32)=base.B2i32(X!=b)
f=l0+72
if f!=0{goto w
}
x:D= *_i32(a,uint32(l0)+348)
if D!=0{goto y
}
z:E= *_i32(a,uint32(l0)+352)
if E!=0{goto A
}
B:F= *_i32(a,uint32(l0)+284)
if F!=0{goto C
}
e:G=0
*_i32(a,uint32(l0)+476)=G
ab= *_i32(a,uint32(l0)+388)
if ab==G{goto c
}
Fn15149(m,l0+384)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c:return
g:I= *_i32(a,uint32(l+d<<2-8))
n=I
goto h
a:return
i: *_i32(a,uint32(e))= -1
goto j
k:L= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[L].(func(*base.Module,int32))(m,w)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
*_i32(a,uint32(l0)+20)=0
goto l
m:O= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[O].(func(*base.Module,int32))(m,x)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(l0)+24)=0
goto n
o:Q= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[Q].(func(*base.Module,int32))(m,y)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
*_i32(a,uint32(l0)+224)=0
goto p
q:S= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[S].(func(*base.Module,int32))(m,z)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
*_i32(a,uint32(l0)+228)=0
goto r
s:U= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[U].(func(*base.Module,int32))(m,A)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
*_i32(a,uint32(l0)+180)=0
goto t
u:Fn15366(m,B)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
goto v
w: *_i32(a,uint32(f)+8)=0
*_i64(a,uint32(f))=0
goto x
y:Fn15165(m,D,10348)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
*_i32(a,uint32(l0)+348)=0
goto z
A:Fn15165(m,E,0)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(l0)+352)=0
goto B
C:Fn15628(m,F)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
goto e
goto e
}
func Fn15345(m*base.Module,l0 int32){a:=m.M
var H,I,J,K,L,e,N,b,f,q,r,O,P,Q,g,s int32
var R,S,T,h,t,U,u,v,V,W,i,w,x,j,k,l int32
var y,X,Y,Z,aa,ab,ac,n,o,z,ad,ae,A,af,ag,B int32
var ah,C,ai,c,D,d,E,aj,F,ak,al,am,p,an,ao,ap int32
var aq,ar,as,at,G,au int32
H=m.G0
I=m.G4
if H-I<65536{goto b
}
J=m.G0
m.G0=J-32
K= *(*int32)(unsafe.Add(a,_consts[95]))
if K==3209{goto c
}
d:au=m.G0
m.G0=au+32
return
b:base.Wasm_trap_unreachable()
for{}
c:L=int32(*(*uint8)(unsafe.Add(a,_consts[96])))
if L!=0{goto e
}
f:goto d
e:e= *(*int32)(unsafe.Add(a,_consts[97]))
if e!=0{goto g
}
h:i= *(*int32)(unsafe.Add(a,_consts[98]))
if i!=0{goto i
}
j:af= *(*int32)(unsafe.Add(a,_consts[99]))
if af!=0{goto k
}
l:B= *(*int32)(unsafe.Add(a,_consts[100]))
if B!=0{goto m
}
n:C= *(*int32)(unsafe.Add(a,_consts[101]))
if C!=0{goto o
}
p: *(*int32)(unsafe.Add(a,_consts[101]))=0
c= *(*int32)(unsafe.Add(a,_consts[102]))
if c!=0{goto q
}
r:p=0
*(*int32)(unsafe.Add(a,_consts[99]))=p
*(*int32)(unsafe.Add(a,_consts[102]))=p
*(*uint8)(unsafe.Add(a,_consts[103]))=uint8(p)
Fn16053(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn16053(m)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
ap=int32(*(*uint8)(unsafe.Add(a,_consts[104])))
if ap!=0{goto s
}
t:Fn15149(m,28159940)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
G=0
*(*uint8)(unsafe.Add(a,_consts[105]))=uint8(G)
*(*uint8)(unsafe.Add(a,_consts[96]))=uint8(G)
goto f
g:N= *(*int32)(unsafe.Add(a,_consts[106]))
if 0<N{goto u
}
u=e
v:v=0
*(*int32)(unsafe.Add(a,_consts[107]))=v
*(*int32)(unsafe.Add(a,_consts[106]))=v
V= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[V].(func(*base.Module,int32))(m,u)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[97]))=0
goto h
u:b=4
f=e
q=0
w:r= *_i32(a,uint32(b+f-4))
if r!=0{goto x
}
g=f
y:s= *_i32(a,uint32(b+g))
if s!=0{goto z
}
h=g
A:t=q+1
U= *(*int32)(unsafe.Add(a,_consts[106]))
if t<U{b=b+8
f=h
q=t
goto w
}
u=h
goto v
x:O= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[O].(func(*base.Module,int32))(m,r)
a=m.M
P=m.ExcPending
if P==0{Q= *(*int32)(unsafe.Add(a,_consts[97]))
g=Q
goto y
}
a:return
z:R= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[R].(func(*base.Module,int32))(m,s)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
T= *(*int32)(unsafe.Add(a,_consts[97]))
h=T
goto A
i:w= *(*int32)(unsafe.Add(a,_consts[108]))
if 0<w{goto B
}
z=i
C:ad= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ad].(func(*base.Module,int32))(m,z)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
A=0
*(*int32)(unsafe.Add(a,_consts[108]))=A
*(*int32)(unsafe.Add(a,_consts[98]))=A
goto j
B:x=w
j=i
D:k=x-1
*(*int32)(unsafe.Add(a,_consts[108]))=k
l= *_i32(a,uint32(j+k<<2))
if l!=0{goto E
}
n=k
o=j
F:if 0<n{x=n
j=o
goto D
}
z=o
goto C
E:y= *_i32(a,uint32(l))
if y!=0{goto G
}
H:Z= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[Z].(func(*base.Module,int32))(m,l)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
ab= *(*int32)(unsafe.Add(a,_consts[98]))
ac= *(*int32)(unsafe.Add(a,_consts[108]))
n=ac
o=ab
goto F
G:X= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[X].(func(*base.Module,int32))(m,y)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
goto H
k:Fn15618(m,9743723,0)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto l
m:Fn15165(m,B,0)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[100]))=0
goto n
o:Fn15165(m,C,10390)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
goto p
q:D= *_i32(a,uint32(c)+60)
if D!=0{goto I
}
J:F= *_i32(a,uint32(c)+52)
if F!=0{goto K
}
L:al= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[al].(func(*base.Module,int32))(m,c)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
goto r
I:d=D
M:E= *_i32(a,uint32(d))
Fn15617(m,d,d)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
if E!=0{d=E
goto M
}
goto J
K:Fn15165(m,F,10391)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto L
s:aq= *(*int32)(unsafe.Add(a,_consts[109]))
Fn15165(m,aq,10412)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=0
*(*uint8)(unsafe.Add(a,_consts[104]))=uint8(as)
goto t
}
func Fn16232(m*base.Module,l0 int32,l1 int32){a:=m.M
var s,J,K,L,c,N,g,O,t,P,Q,u,v,w,R,x int32
var y,l,z,n,S,o,A,B,T,C,p,U,h,V,W,X int32
var Y,Z,D,E,aa,F,e,d,ab,ac,G,ad,b,ae,i,af int32
var ag,ah,j,ai,aj,ak int32
var q,H,al,am,an,r,I,k float64
var f int64
s=0
q=float64(0)
J=m.G0
K=m.G4
if J-K<65536{goto g
}
L=m.G0
c=L-48
m.G0=c
if l0==0{goto b
}
if l1!=1{goto h
}
g= *_i32(a,uint32(l0)+20)
if g<=0{goto i
}
t= *_i32(a,uint32(l0)+16)
if t==0{goto j
}
P= *_i32(a,uint32(t))
switch P-1{case 0,8:goto k
default:}
j: *_i32(a,uint32(c)+16)=8922361
Fn16140(m,l0,11,9742251,c+16)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
b:m.G0=c+48
return
g:base.Wasm_trap_unreachable()
for{}
h: *_i32(a,uint32(c)+32)=8536904
Fn16140(m,l0,12,9742251,c+32)
a=m.M
N=m.ExcPending
if N==0{goto b
}
a:return
i: *_i32(a,uint32(c))=8648501
Fn16140(m,l0,23,9742251,c)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
goto b
k:u=1
v=g-u
*_i32(a,uint32(l0)+20)=v
w= *_i32(a,uint32(l0)+28)
if g!=u{goto l
}
x=s
m: *_i32(a,uint32(l0)+16)=x
y=w+v<<2
l= *_i32(a,uint32(y))
z=0
*_i32(a,uint32(y))=z
n= *_i32(a,uint32(l)+4)
if n==z{k=q
goto e
}
S= *_i32(a,uint32(n))
if S<=0{k=q
goto e
}
o=0
A=n
H=q
B=s
n:T= *_i32(a,uint32(A)+8)
C= *_i32(a,uint32(T+o))
if C==0{goto o
}
p=Fn15408(m,C)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if p==0{goto p
}
an=Fn16149(m,p)
a=m.M
Y= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[Y].(func(*base.Module,int32))(m,p)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
r=an
f:I=base.F64_add(H,r)
D=B+1
E= *_i32(a,uint32(l)+4)
aa= *_i32(a,uint32(E))
if D<aa{o=o+4
A=E
H=I
B=D
goto n
}
k=I
e:F= *_i32(a,uint32(l0)+12)
if F==0{goto c
}
e= *_i32(a,uint32(F)+200)
if e==0{goto c
}
d= *_i32(a,uint32(e)+4)
if d==0{goto c
}
*_f64(a,uint32(d)+16)=k
*_i32(a,uint32(d))=3
ab= *_i32(a,uint32(d)+24)
*_i32(a,uint32(e)+4)=ab
*_i32(a,uint32(d)+24)=0
ac= *_i32(a,uint32(e)+16)
*_i32(a,uint32(e)+16)=ac-1
j=d
d:Fn16145(m,l0,j)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
aj= *_i32(a,uint32(l0)+12)
Fn16146(m,aj,l)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
goto b
l:R= *_i32(a,uint32(w+g<<2-8))
x=R
goto m
o:al= *(*float64)(unsafe.Add(a,_consts[110]))
r=al
goto f
p: *_i32(a,uint32(l0)+8)=15
h= *_i32(a,uint32(l0)+12)
if h!=0{goto q
}
r:am= *(*float64)(unsafe.Add(a,_consts[110]))
r=am
goto f
q:V= *_i32(a,uint32(h)+132)
W= *_i32(a,uint32(h)+128)
Fn15147(m,V,0,W,12,h+136)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
goto r
c:G=0
ad= *(*int32)(unsafe.Add(a,_consts[111]))
b=m.T0[ad].(func(*base.Module,int32)int32)(m,48)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
if b!=0{goto s
}
*_i32(a,uint32(l0)+8)=15
i= *_i32(a,uint32(l0)+12)
if i==0{j=G
goto d
}
af= *_i32(a,uint32(i)+132)
ag= *_i32(a,uint32(i)+128)
Fn15147(m,af,0,ag,12,i+136)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
j=G
goto d
s:f=0
*_i64(a,uint32(b))=f
*_i64(a,uint32(b)+40)=f
*_i64(a,uint32(b)+32)=f
*_i64(a,uint32(b)+24)=f
*_i64(a,uint32(b)+8)=f
*_f64(a,uint32(b)+16)=k
*_i32(a,uint32(b))=3
j=b
goto d
}
func Fn16269(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var t,W,X,Y,Z,aa,ab,ac,b,k,i,l,u,ad,ae,v int32
var w,x,y,j,af,ag,n,ah,ai,aj,z,o,p,A,B,C int32
var D,ak,E,F,G,q,H,g,al,c,am,I,an,J,ao,ap int32
var K,aq,ar,as,at,au,d,L,av,N,aw,ax,O,ay,az,P int32
var Q,r,h,aA,e,aB,R,aC,S,aD,aE,T,aF,aG,aH,aI int32
var aJ,f,U,s,V,aK int32
t=0
W=m.G0
X=m.G4
if W-X<65536{goto g
}
Y=m.G0
m.G0=Y-32
Z= *_i32(a,uint32(l1))
if Z<=0{s=l0
goto d
}
aa= *_i32(a,uint32(l0)+4)
ab= *_i32(a,uint32(l0))
ac= *_i32(a,uint32(l1)+8)
b=aa
k=ab
i=t
l=ac
u=t
h:ad= *_i32(a,uint32(i+l))
if k<b{goto i
}
if b<=0{goto j
}
if 9999999<uint32(b){goto e
}
v=10000000
w=1
x=int32(uint32(b+w)>>(uint(w)%32))
if uint32(v-x)<uint32(b){goto k
}
y=x+b
l:j=y
m:af= *_i32(a,uint32(l0)+8)
ag= *(*int32)(unsafe.Add(a,_consts[112]))
n=m.T0[ag].(func(*base.Module,int32,int32)int32)(m,af,j<<2)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if n==0{goto e
}
*_i32(a,uint32(l0)+8)=n
*_i32(a,uint32(l0)+4)=j
ai= *_i32(a,uint32(l0))
aj= *_i32(a,uint32(l1)+8)
z=j
o=ai
p=aj
A=n
n: *_i32(a,uint32(A+o<<2))=ad
B=1
C=o+B
*_i32(a,uint32(l0))=C
*_i32(a,uint32(i+p))=0
D=u+B
ak= *_i32(a,uint32(l1))
if D<ak{b=z
k=C
i=i+4
l=p
u=D
goto h
}
s=l0
d: *_i32(a,uint32(l1))=0
V=s
o:aK=m.G0
m.G0=aK+32
return V
g:base.Wasm_trap_unreachable()
for{}
e:E= *_i32(a,uint32(l0)+8)
if E!=0{goto p
}
q:O=0
ay= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ay].(func(*base.Module,int32))(m,l0)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
P= *_i32(a,uint32(l1))
if P<=0{V=O
goto o
}
Q=0
r=O
h=P
r:aA= *_i32(a,uint32(l1)+8)
e= *_i32(a,uint32(aA+r))
if e==0{f=h
goto b
}
aB= *_i32(a,uint32(e)+4)
if aB!=18{f=h
goto b
}
R= *_i32(a,uint32(e))
if R==0{f=h
goto b
}
aC= *_i32(a,uint32(R)+4)
if aC==18{f=h
goto b
}
S= *_i32(a,uint32(e)+8)
if S!=0{goto s
}
t:T= *_i32(a,uint32(e)+12)
if T!=0{goto u
}
f:aH= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aH].(func(*base.Module,int32))(m,e)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
aJ= *_i32(a,uint32(l1))
f=aJ
b:U=Q+1
if U<f{Q=U
r=r+4
h=f
goto r
}
s=0
goto d
i:ae= *_i32(a,uint32(l0)+8)
z=b
o=k
p=l
A=ae
goto n
j:j=10
goto m
k:y=v
goto l
a:return 0
p:F= *_i32(a,uint32(l0))
if 0<F{goto v
}
N=E
w:aw= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aw].(func(*base.Module,int32))(m,N)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
goto q
v:G=0
q=G
H=G
g=F
x:al= *_i32(a,uint32(l0)+8)
c= *_i32(a,uint32(al+q))
if c==0{d=g
goto c
}
am= *_i32(a,uint32(c)+4)
if am!=18{d=g
goto c
}
I= *_i32(a,uint32(c))
if I==0{d=g
goto c
}
an= *_i32(a,uint32(I)+4)
if an==18{d=g
goto c
}
J= *_i32(a,uint32(c)+8)
if J!=0{goto y
}
z:K= *_i32(a,uint32(c)+12)
if K!=0{goto A
}
B:as= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[as].(func(*base.Module,int32))(m,c)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au= *_i32(a,uint32(l0))
d=au
c:L=H+1
if L<d{q=q+4
H=L
g=d
goto x
}
av= *_i32(a,uint32(l0)+8)
N=av
goto w
y:ao= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[ao].(func(*base.Module,int32))(m,J)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto z
A:aq= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aq].(func(*base.Module,int32))(m,K)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
goto B
s:aD= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aD].(func(*base.Module,int32))(m,S)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
goto t
u:aF= *(*int32)(unsafe.Add(a,_consts[95]))
m.T0[aF].(func(*base.Module,int32))(m,T)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
goto f
goto f
}
func Fn16417(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,an,n,w,O,x,ao,y,z,P,Q,R,q,ap,S,A int32
var g,B,r,e,s,o,h,T,C,t,aq,ar,as,b,at,D int32
var U,au,V,u,W,av,aw,ax,ay,X,E,az,Y,F,Z,f int32
var aA,aa,v,G,aB,ab,aC,aD,ac,H,aE,aF,aG,aH,aI,aJ int32
var aK,aL,aM,I,J,K,aN,ad,aO,aP,ae,af,aQ,i,j,k int32
var l,ag,ah,p,ai,aj,L,ak,aR,al,aS,aT,am,N,aU,aV int32
var d int32
_=ap
c=0
an=m.G0
n=an-16
m.G0=n
if l0==c{d=c
goto a
}
if l2==0{d=c
goto a
}
if l1==0{d=c
goto a
}
w= *_i32(a,uint32(l0)+2284)
if w==0{d=c
goto a
}
O=0
*_i32(a,uint32(l1))=O
x= *_i32(a,uint32(w))
if x==O{d=c
goto a
}
if x==0{goto k
}
ao= *_i32(a,uint32(x))
y=ao
l:z= *_i32(a,uint32(l0)+2292)
if z!=0{goto m
}
Q=0
R=c
n:if y<=0{d=c
goto a
}
q= *_i32(a,uint32(l0)+2288)
ap=base.B2i32(q==1)
if q==1{goto o
}
S=z
p:if q==1{goto q
}
A=R
r:if q==1{goto s
}
g=Q
t:B=0
r=B
e=c
s=c
o=B
h=c
u:if r==0{goto f
}
if s==0{goto f
}
T=1
ah=T
p=e
ai=T
aj=h
v:L=0
ak=base.B2i32(ai==L)|base.B2i32(ah==L)
if A==L{goto g
}
if p==0{goto g
}
if ak==0{goto h
}
aR= *_i32(a,uint32(p)+20)
al=aR+aj*6
aS=int32(*_u16(a,uint32(al)+4))
*_u16(a,uint32(l2)+4)=uint16(aS)
aT= *_i32(a,uint32(al))
*_i32(a,uint32(l2))=aT
*_i32(a,uint32(l1))=p
N=p
w:aU= *_i32(a,uint32(N)+8)
if aU==0{goto x
}
aV= *_i32(a,uint32(N)+12)
d=base.B2i32(aV!=0)
a:m.G0=n+16
return d
k:y= -1
goto l
m:P=Fn37997(m,z)
a=m.M
Q=P
R=base.B2i32(P!=0)
goto n
o:S=0
goto p
q:A=1
goto r
s:g=0
goto t
f:C= *_i32(a,uint32(w))
t=0
if C==t{b=t
goto d
}
if o<0{b=t
goto d
}
aq= *_i32(a,uint32(C))
if aq<=o{b=t
goto d
}
ar= *_i32(a,uint32(C)+4)
as= *_i32(a,uint32(ar+o<<2))
b=as
d:if b==0{i=r
j=e
k=s
l=h
goto b
}
at=int32(*_u16(a,uint32(b)))
if at!=65037{i=r
j=e
k=s
l=h
goto b
}
if A&base.B2i32(g==B)!=0{f=1
goto c
}
if g!=0{goto y
}
z:f=1
c:aA= *_i32(a,uint32(b)+16)
if aA!=0{goto A
}
B:i=0
j=e
k=f
l=h
b:ag=o+1
if ag!=y{r=i
e=j
s=k
o=ag
h=l
goto u
}
ah=i
p=j
ai=k
aj=l
goto v
y:D= *_i32(a,uint32(b)+4)
if D==0{goto C
}
U=0
au=Fn37997(m,D)
a=m.M
if au!=g{f=U
goto c
}
V=0
if g==V{goto D
}
u=V
E:W=S+u
av=int32(*_i8(a,uint32(W)))
aw=Fn18778(m,av)
a=m.M
ax=int32(*_i8(a,uint32(D+u)))
ay=Fn18778(m,ax)
a=m.M
X=aw-ay
if X!=0{F=X
goto i
}
E=0
az=int32(*_u8(a,uint32(W)))
if az==E{F=E
goto i
}
Y=u+1
if uint32(Y)<uint32(g){u=Y
goto E
}
F=E
i:Z=F
F:if Z!=0{f=U
goto c
}
goto z
C:f=0
goto c
D:Z=0
goto F
A:aa=0
v=aa
G=aa
G:aB= *_i32(a,uint32(b)+20)
ab=aB+v
aC=int32(*_u16(a,uint32(ab)+4))
*_u16(a,uint32(n)+12)=uint16(aC)
aD= *_i32(a,uint32(ab))
*_i32(a,uint32(n)+8)=aD
ac=0
H=n+8
aE=int32(*_u16(a,uint32(H)+4))
aF=int32(*_u16(a,uint32(H)+2))
aG=int32(*_u16(a,uint32(H)))
aH=Fn18702(m,aG)
a=m.M
aI=m.ExcPending
if aI!=0{goto e
}
if aH==0{I=ac
goto j
}
aJ=Fn18703(m,aF)
a=m.M
aK=m.ExcPending
if aK!=0{goto e
}
if aJ==0{I=ac
goto j
}
aL=Fn18704(m,aE)
a=m.M
aM=m.ExcPending
if aM!=0{goto e
}
I=base.B2i32(aL!=0)
j:if I!=0{goto H
}
af=G+1
aQ= *_i32(a,uint32(b)+16)
if af!=aQ{v=v+6
G=af
goto G
}
goto B
e:return 0
H:if e!=0{goto I
}
J=G
J:if e!=0{goto K
}
K=b
L:if f==0{goto M
}
aN= *_i32(a,uint32(b)+20)
ad=aN+v
aO=int32(*_u16(a,uint32(ad)+4))
*_u16(a,uint32(l2)+4)=uint16(aO)
aP= *_i32(a,uint32(ad))
*_i32(a,uint32(l2))=aP
*_i32(a,uint32(l1))=b
ae=1
i=ae
j=K
k=ae
l=J
goto b
I:J=h
goto J
K:K=e
goto L
M:i=1
j=K
k=f
l=J
goto b
h:am= *_i32(a,uint32(l1))
if am!=0{N=am
goto w
}
d=0
goto a
g:if ak==0{goto h
}
d=0
goto a
x:d=0
goto a
}
func Fn16642(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var D,b,s,E,q,F,d,G,H,e,I,J,t,K,L,u int32
var N,O,P,Q,v,R,n,f,w,S,x,T,g,U,h,V int32
var i,W,o,j,X,c,k,y,Y,z,Z,p,r,aa,A,ab int32
var ac,ad,ae,B,af,l int32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,C,as,at int64
D=m.G0
b=D-192
m.G0=b
s=Fn18405(m,l0,9286641,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
*_i32(a,uint32(b)+28)=2
q=Fn18080(m,l2)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
d=Fn18401(m,s)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
Fn18407(m,s)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
e=0
if d==e{l=e
goto b
}
if 250<=uint32(l5){goto d
}
u=Fn18082(m,l2)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if u<=0{goto e
}
n=b+32
*_i64(a,uint32(n)+12)= -4294967292
*_i32(a,uint32(n)+8)=b+28
*_i32(a,uint32(n)+4)=1
*_i32(a,uint32(n))=8972887
f=b+8
w=0
if q==w{x=w
goto f
}
S=Fn37997(m,q)
a=m.M
x=S
f: *_i32(a,uint32(f)+16)= -1
*_i32(a,uint32(f)+12)=x
*_i32(a,uint32(f)+8)=q
*_i32(a,uint32(f)+4)=4
*_i32(a,uint32(f))=8464842
T= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+68)=T
ag= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+60)=ag
ah= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+52)=ah
g=b+8
*_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=u
*_i32(a,uint32(g)+8)=l3
*_i32(a,uint32(g)+4)=5
*_i32(a,uint32(g))=24122142
U= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+88)=U
ai= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+80)=ai
aj= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+72)=aj
h=b+8
*_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=6
*_i32(a,uint32(h)+8)=24122146
*_i32(a,uint32(h)+4)=5
*_i32(a,uint32(h))=8427316
V= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+108)=V
ak= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+100)=ak
al= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+92)=al
i=b+8
*_i32(a,uint32(i)+16)= -1
*_i32(a,uint32(i)+12)=l5
*_i32(a,uint32(i)+8)=l4
*_i32(a,uint32(i)+4)=5
*_i32(a,uint32(i))=8799992
W= *_i32(a,uint32(b)+24)
*_i32(a,uint32(b)+128)=W
am= *_i64(a,uint32(b)+16)
*_i64(a,uint32(b)+120)=am
an= *_i64(a,uint32(b)+8)
*_i64(a,uint32(b)+112)=an
o=b+132
if l6!=0{goto g
}
c=o
h:if l1!=0{goto i
}
p=c
j:r=b+8
*_i32(a,uint32(r)+16)=0
C=0
*_i64(a,uint32(r)+8)=C
*_i64(a,uint32(r))=C
aa= *_i32(a,uint32(b)+24)
*_i32(a,uint32(p)+16)=aa
as= *_i64(a,uint32(b)+16)
*_i64(a,uint32(p)+8)=as
at= *_i64(a,uint32(b)+8)
*_i64(a,uint32(p))=at
A=Fn18403(m,d,l8,l9,b+32)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
Fn18402(m,d)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if l10==0{goto c
}
if 0<A{goto c
}
Fn17928(m)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
Fn17929(m,9133211,98,8430532)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
B=0
Fn17930(m,20,786691,B,B)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
c:l=base.B2i32(0<A)
b:m.G0=b+192
return l
a:return 0
d:if l10!=0{goto k
}
l:Fn18402(m,d)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
l=e
goto b
k:Fn17928(m)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
Fn17929(m,9133211,59,8430532)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
t=0
Fn17930(m,20,367,t,t)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
goto l
e:Fn18402(m,d)
a=m.M
O=m.ExcPending
if O!=0{goto a
}
if l10==0{l=e
goto b
}
Fn17928(m)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn17929(m,9133211,68,8430532)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
v=0
Fn17930(m,20,786691,v,v)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
l=e
goto b
g:j=b+8
*_i32(a,uint32(j)+16)= -1
*_i32(a,uint32(j)+12)=l7
*_i32(a,uint32(j)+8)=l6
*_i32(a,uint32(j)+4)=5
*_i32(a,uint32(j))=9147760
X= *_i32(a,uint32(b)+24)
*_i32(a,uint32(o)+16)=X
ao= *_i64(a,uint32(b)+16)
*_i64(a,uint32(o)+8)=ao
ap= *_i64(a,uint32(b)+8)
*_i64(a,uint32(o))=ap
c=b+152
goto h
i:k=b+8
y=0
if l1==y{z=y
goto m
}
Y=Fn37997(m,l1)
a=m.M
z=Y
m: *_i32(a,uint32(k)+16)= -1
*_i32(a,uint32(k)+12)=z
*_i32(a,uint32(k)+8)=l1
*_i32(a,uint32(k)+4)=4
*_i32(a,uint32(k))=8594220
Z= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+16)=Z
aq= *_i64(a,uint32(b)+16)
*_i64(a,uint32(c)+8)=aq
ar= *_i64(a,uint32(b)+8)
*_i64(a,uint32(c))=ar
p=c+20
goto j
}
func Fn17465(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var i,j,A,B,C,q,D,f,E,F,b,k,G,H,I,r int32
var J,c,K,d,L,l,N,O,g,P,Q,R,h,S,T,s int32
var U,V,W,X,Y,Z,t,aa,n,o,ab,ac,ad,ae,af,e int32
var ag,ah,u,ai,aj,ak,v,al,am,p,w,an,ao,ap,aq,ar int32
var x,y,z,as,at,au,av,aw,ax int32
_,_,_,_,_,_,_=ab,ad,al,ao,as,au,aw
i=0
j=Fn17197(m,24169900)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
if j==0{goto f
}
f=Fn17220(m,j,l0)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if l3&4096!=0{goto g
}
aq=Fn17450(m,l4,f,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
x=aq
h:y=x
i:z=0
as=Fn17205(m,f,11,z,z)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn17221(m,f)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn17198(m,j)
a=m.M
ax=m.ExcPending
if ax==0{return y
}
a:return 0
f:Fn17928(m)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
Fn17929(m,9131723,112,9419579)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
q=0
Fn17930(m,13,524320,q,q)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
g:F=m.G0
b=F-16
m.G0=b
*_i32(a,uint32(b)+12)=l1
k= *_i32(a,uint32(l4)+16)
if k!=0{goto j
}
k:Fn17928(m)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
Fn17929(m,9130604,67,9286465)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
r=0
Fn17930(m,13,202,r,r)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
e=i
e:m.G0=b+16
if e==0{goto l
}
aj=Fn17464(m,l2,e,l3)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
v=0
al=Fn17205(m,e,11,v,v)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
p=e
m:w=Fn17221(m,p)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn17198(m,p)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
if w!=f{p=w
goto m
}
x=aj
goto h
n:c=Fn18827(m,24,9130604,70)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
d=Fn17197(m,24146604)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
if c==0{goto b
}
if d==0{goto b
}
l=Fn17220(m,d,f)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if l==0{goto b
}
O=m.G0
g=O-16
m.G0=g
*_i32(a,uint32(g)+12)=11067
*_i32(a,uint32(g)+8)=11066
P=Fn17205(m,d,149,0,g+8)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
m.G0=g+16
if P<=0{goto c
}
R=m.G0
h=R-16
m.G0=h
*_i32(a,uint32(h)+12)=11069
*_i32(a,uint32(h)+8)=11068
S=Fn17205(m,d,151,0,h+8)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
m.G0=h+16
if S<=0{goto c
}
s=0
U=Fn17205(m,d,153,s,c)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
if U<=0{goto c
}
*_i64(a,uint32(b)+4)=0
*_i32(a,uint32(b))=l
W= *_i32(a,uint32(k)+16)
X=m.T0[W].(func(*base.Module,int32,int32,int32,int32)int32)(m,10,b+12,l4,b)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X<=0{n=d
o=s
goto d
}
*_i32(a,uint32(c)+4)=l4
Z= *_i32(a,uint32(b)+12)
*_i32(a,uint32(c))=Z
t= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+8)=t
aa= *_i32(a,uint32(b)+8)
*_i32(a,uint32(c)+16)=aa
*_i32(a,uint32(c)+12)=l
e=t
goto e
j:G= *_i32(a,uint32(k)+16)
if G!=0{goto n
}
goto k
d:ab=Fn17221(m,n)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
ad=Fn17198(m,d)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn18829(m,o,9130604,125)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
e=i
goto e
b:n=i
o=c
goto d
c:n=d
o=c
goto d
l:Fn17928(m)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
Fn17929(m,9131723,79,8781491)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
u=0
Fn17930(m,13,524295,u,u)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
y=0
goto i
}
func Fn17699(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var k,F,G,H,g,I,c,J,q,r,K,b,l,L,N,O int32
var h,P,Q,R,n,s,S,T,U,o,V,W,t,u,v,X int32
var Y,w,Z,x,aa,ab,y,j,z,ac,ad,ae,af,ag,ah,ai int32
var A,aj,B,C,ak,al,am,an,ao,ap,aq,D,ar,as,at,au int32
var av,aw,d,e,f,ax,ay,E,az,i,aA,aB,aC,p int32
k=0
F=m.G0
G=m.G4
if F-G<65536{goto j
}
H=m.G0
g=H-16
m.G0=g
I= *_i32(a,uint32(l1))
*_i32(a,uint32(g)+12)=I
c=Fn17080(m,0,g+12,l2,24167980)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
if c==0{p=k
goto e
}
if l0!=0{goto k
}
l:r=Fn17725(m)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
if r!=0{b=r
goto f
}
d=0
e=524304
f=940
b:Fn17928(m)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
Fn17929(m,9135555,f,8418796)
a=m.M
ay=m.ExcPending
if ay!=0{goto a
}
E=0
Fn17930(m,16,e,E,E)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
i=d
c:if l0!=0{goto m
}
g:Fn17726(m,i)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
n:Fn17094(m,c,24167980)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
p=0
e:m.G0=g+16
return p
j:base.Wasm_trap_unreachable()
for{}
a:return 0
f:l= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(c)+8)
if L!=0{goto o
}
if l==0{goto h
}
n=l
i:s=0
S=Fn17632(m,n,s,s)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
if S==0{goto p
}
U= *_i32(a,uint32(c))
*_i32(a,uint32(b)+4)=U
o= *_i32(a,uint32(c)+4)
if o==0{goto q
}
V= *_i32(a,uint32(o)+8)
W= *_i32(a,uint32(o))
t= *_i32(a,uint32(b)+8)
if t==0{j=k
goto d
}
u= *_i32(a,uint32(t))
if u==0{j=k
goto d
}
v= *_i32(a,uint32(u)+160)
if v==0{goto r
}
x=m.T0[v].(func(*base.Module,int32,int32,int32)int32)(m,b,V,W)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if x!=1{j=x
goto d
}
ab= *_i32(a,uint32(b)+52)
y=1
*_i32(a,uint32(b)+52)=ab+y
j=y
d:z=j
s:if z==0{i=b
goto c
}
ac= *_i32(a,uint32(b)+8)
ad= *_i32(a,uint32(ac)+16)
if ad==1172{goto t
}
u:ag= *_i32(a,uint32(b)+12)
Fn17757(m,ag)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(b)+8)
A=Fn17759(m,ai)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
*_i32(a,uint32(b)+12)=A
B=524304
if A==0{d=b
e=B
f=985
goto b
}
C= *_i32(a,uint32(c)+12)
if C!=0{goto v
}
ap= *_i32(a,uint32(b)+8)
aq= *_i32(a,uint32(ap))
D= *_i32(a,uint32(aq)+176)
if D==0{i=b
goto c
}
ar=m.T0[D].(func(*base.Module,int32)int32)(m,b)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
if ar==0{i=b
goto c
}
at= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=at|2
w:if l0!=0{goto x
}
y:Fn17094(m,c,24167980)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
av= *_i32(a,uint32(g)+12)
*_i32(a,uint32(l1))=av
aw= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=aw+1
p=b
goto e
k:q= *_i32(a,uint32(l0))
if q!=0{b=q
goto f
}
goto l
h:d=b
e=524304
f=955
goto b
o:Fn17755(m,l)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O= *_i32(a,uint32(c)+8)
h=Fn17697(m,O)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
*_i32(a,uint32(b)+8)=h
if h==0{goto h
}
Q= *_i32(a,uint32(c)+8)
R= *_i32(a,uint32(Q))
if R!=1{n=h
goto i
}
*_i32(a,uint32(h)+24)=1
n=h
goto i
p:d=b
e=129
f=961
goto b
q:d=b
e=125
f=975
goto b
r:Fn17928(m)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Fn17929(m,9118823,959,8438136)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
w=0
Fn17930(m,16,786689,w,w)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
z=0
goto s
t:ae= *_i32(a,uint32(b)+32)
*_i32(a,uint32(b)+32)=ae|4
af= *_i32(a,uint32(b)+52)
*_i32(a,uint32(b)+52)=af+1
goto u
v:ak= *_i32(a,uint32(C)+8)
al= *_i32(a,uint32(c)+12)
am= *_i32(a,uint32(al))
an=Fn17747(m,b,ak,am,0)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
if an!=0{goto w
}
d=b
e=B
f=996
goto b
x: *_i32(a,uint32(l0))=b
goto y
m:aA= *_i32(a,uint32(l0))
if aA==i{goto n
}
goto g
goto g
}
func Fn18130(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var c,bB,bC,bD,at,bE,i,bF,g,bG,j,bH,h,bI,z,bJ int32
var b,bK,k,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,p,au int32
var A,B,av,bW,bX,bY,C,aw,bZ,b0,d,b1,b2,b3,D,E int32
var F,b4,ax,b5,G,q,ay,az,aA,H,aB,aC,I,J,aD,aE int32
var K,L,aF,N,O,aG,P,Q,aH,aI,aJ,aK,aL,aM,aN,aO int32
var b6,R,aP,aQ,S,aR,T,U,aS,V,W,aT,X,Y,aU,aV int32
var Z,aW,aX,aa,b7,b8,b9,ca,cb,cc,aY,cd,ce,cf,cg,ab int32
var ch,ci,aZ,cj,ck,cl,cm,ac,a0,a1,ad,r,cn,l,a2,a3 int32
var a4,co,cp,ae,af,a5,a6,a7,a8,a9,s,t,ba,cq,cr,cs int32
var ct,bb,bc,ag,u,cu,n,bd,be,bf,cv,cw,ah,ai,bg,bh int32
var bi,bj,bk,v,w,bl,cx,cy,cz,cA,aj,bm,cB,cC,cD,cE int32
var cF,cG,bn,cH,cI,cJ,cK,ak,cL,cM,bo,cN,cO,cP,cQ,bp int32
var bq,cR,cS,cT,cU,al,br,bs,o,e,f,cV,cW,cX,cY,cZ int32
var c0,c1,bt,c2,bu,am,c3,x,bv,y,an,ao,bw,bx,c4,c5 int32
var ap,aq,ar,by,c6,c7,as,c8,c9,bz,bA,da int32
c=0
bB= *_i32(a,uint32(l0)+4)
if bB<=c{goto y
}
bC= *_i32(a,uint32(l0))
bD= *_i32(a,uint32(bC))
at=bD&1
z:if at==0{goto A
}
Fn17286(m,l2)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
i=Fn17288(m,l2)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
g=Fn17288(m,l2)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
j=Fn17288(m,l2)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
h=Fn17288(m,l2)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
z=Fn17288(m,l2)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
b=Fn17288(m,l2)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
k=Fn17288(m,l2)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
if k==0{goto c
}
bM=Fn17312(m,g,l0)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
if bM==0{goto c
}
bO=Fn17398(m,g,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
if bO==0{goto c
}
bQ=Fn17312(m,j,l0)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
if bQ==0{goto c
}
bS=Fn17398(m,j,3)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
if bS==0{goto c
}
bU= *_i32(a,uint32(j)+4)
if bU==0{e=c
f=c
goto b
}
bV= *_i32(a,uint32(j)+12)
if bV!=0{e=c
f=c
goto b
}
p= -1
B:au=p+1
A=p+2
B=0
if A<B{C=B
goto j
}
av=int32(uint32(A)>>5)
bW= *_i32(a,uint32(g)+4)
if bW<=av{C=B
goto j
}
bX= *_i32(a,uint32(g))
bY= *_i32(a,uint32(bX+av<<2))
C=int32(uint32(bY)>>(uint(A)%32))&1
j:if C==0{p=au
goto B
}
aw=p+2
bZ=Fn17389(m,z,g,aw)
a=m.M
b0=m.ExcPending
if b0!=0{goto a
}
if bZ==0{goto c
}
d=Fn17372(m)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
if d==0{goto c
}
b2=Fn17374(m,d,l0,l2)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
if b2==0{goto C
}
if l1==0{goto D
}
if 0<l1{aX=l1
goto k
}
o=3
d: *_i32(a,uint32(l5))=o
e=d
f=1
b:Fn17314(m,i)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
Fn17314(m,g)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
Fn17314(m,j)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
Fn17314(m,h)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
Fn17314(m,z)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
Fn17314(m,b)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
Fn17314(m,k)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
if l2!=0{goto E
}
l:Fn17373(m,e)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
return f
y:at=0
goto z
A:return 0
a:return 0
c:e=0
f=c
goto b
C:e=d
f=c
goto b
k:aa=c
F:b7=Fn17649(m,k,j,l2)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
if b7==0{e=d
f=c
goto b
}
b9=Fn17397(m,k,2)
a=m.M
ca=m.ExcPending
if ca!=0{goto a
}
if b9==0{e=d
f=c
goto b
}
if l4==0{goto m
}
cb=Fn17365(m,i,k,l0,l2)
a=m.M
cc=m.ExcPending
if cc!=0{goto a
}
if cb==0{e=d
f=c
goto b
}
aY=0
cd= *_i32(a,uint32(i)+4)
if cd!=1{ab=aY
goto n
}
ce= *_i32(a,uint32(i))
cf= *_i32(a,uint32(ce))
if cf!=1{ab=aY
goto n
}
cg= *_i32(a,uint32(i)+12)
ab=base.B2i32(cg==0)
n:if ab!=0{goto m
}
o=1
goto d
D:D=0
E= *_i32(a,uint32(l0)+4)
F=E-1
b4=int32(*_u8(a,uint32(l0)+16))
if b4&4!=0{goto G
}
if E==0{goto H
}
b6= *_i32(a,uint32(l0))
R= *_i32(a,uint32(b6+F<<2))
aP=0
aQ=16
S=int32(uint32(R)>>(uint(aQ)%32))
if S!=0{goto I
}
aR=aP
J:if S!=0{goto K
}
T=R
L:U=int32(uint32(T)>>8)
if U!=0{goto M
}
aS=0
N:if U!=0{goto O
}
V=T
P:W=int32(uint32(V)>>4)
if W!=0{goto Q
}
aT=0
R:if W!=0{goto S
}
X=V
T:Y=int32(uint32(X)>>2)
if Y!=0{goto U
}
aU=0
V:if Y!=0{goto W
}
aV=X
X:Z=F<<5|base.B2i32(R!=aP)|aR|aS|aT|aU+base.B2i32(1<uint32(aV))
o:if 2048<Z{goto Y
}
aW=64
Z:aX=aW
goto k
G:ax= *_i32(a,uint32(l0)+8)
if 0<ax{goto aa
}
aN=D
ab:if E!=0{goto ac
}
aO=0
ad:Z=aO
goto o
aa:b5= *_i32(a,uint32(l0))
G=b5
q=F
ay=D
az=ax
aA=D
ae:if q!=0{goto af
}
H= -1
ag:aB=0
aC=16
I= *_i32(a,uint32(G))
J=int32(uint32(I)>>(uint(aC)%32))
if J!=0{goto ah
}
aD=aB
ai:aE=0
if J!=0{goto aj
}
K=I
ak:L=int32(uint32(K)>>8)
if L!=0{goto al
}
aF=aE
am:if L!=0{goto an
}
N=K
ao:O=int32(uint32(N)>>4)
if O!=0{goto ap
}
aG=0
aq:if O!=0{goto ar
}
P=N
as:Q=int32(uint32(P)>>2)
if Q!=0{goto at
}
aH=0
au:if Q!=0{goto av
}
aI=P
aw:if q!=0{goto ax
}
aJ=aD|base.B2i32(I!=aE)|aF|aG|aH+base.B2i32(1<uint32(aI))
ay:aK=(H^-1)&32+ay+aJ
aL=1
aM=az-aL
if aM!=0{G=G+4
q=q-aL
ay=aK
az=aM
aA=H
goto ae
}
aN=aK
goto ab
af:H=aA
goto ag
ah:aD=aC
goto ai
aj:K=J
goto ak
al:aF=8
goto am
an:N=L
goto ao
ap:aG=4
goto aq
ar:P=O
goto as
at:aH=2
goto au
av:aI=Q
goto aw
ax:aJ=aB
goto ay
ac:aO=aN
goto ad
H:Z=0
goto o
I:aR=aQ
goto J
K:T=S
goto L
M:aS=8
goto N
O:V=U
goto P
Q:aT=4
goto R
S:X=W
goto T
U:aU=2
goto V
W:aV=Y
goto X
Y:aW=128
goto Z
az:o=3
goto d
m:ch=Fn17299(m,b,k,z,l0,l2,d)
a=m.M
ci=m.ExcPending
if ci!=0{goto a
}
if ch==0{e=d
f=c
goto b
}
aZ=0
cj= *_i32(a,uint32(b)+4)
if cj!=1{ac=aZ
goto p
}
ck= *_i32(a,uint32(b))
cl= *_i32(a,uint32(ck))
if cl!=1{ac=aZ
goto p
}
cm= *_i32(a,uint32(b)+12)
ac=base.B2i32(cm==0)
p:if ac!=0{goto g
}
if g!=0{goto aA
}
a0=0
aB:if a0==0{goto aC
}
ad= *_i32(a,uint32(b)+12)
if ad!=0{goto aD
}
r=1
aE:cn= *_i32(a,uint32(g)+12)
if ad!=cn{s=r
goto e
}
l= *_i32(a,uint32(b)+4)
a2= *_i32(a,uint32(g)+4)
if a2<l{s=r
goto e
}
if ad!=0{goto aF
}
a3= -1
aG:if l<a2{goto q
}
if l<=0{goto aH
}
a4=l<<2-4
co= *_i32(a,uint32(b))
cp= *_i32(a,uint32(g))
ae=a4+co
af=cp+a4
a5=l+1
aI:a6= *_i32(a,uint32(ae))
a7= *_i32(a,uint32(af))
if uint32(a7)<uint32(a6){s=r
goto e
}
if uint32(a6)<uint32(a7){goto q
}
a8=4
a9=a5-1
if 2<=a9{ae=ae-a8
af=af-a8
a5=a9
goto aI
}
t=0
h:if t==0{goto g
}
if uint32(aw)<2{goto aJ
}
ba=au
aK:cq=Fn17312(m,h,b)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
if cq==0{e=d
f=c
goto b
}
cs=Fn17359(m,b,h,h,l0,l2)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
if cs==0{e=d
f=c
goto b
}
if g!=0{goto aL
}
bb=0
aM:if bb==0{goto aN
}
ag= *_i32(a,uint32(b)+12)
if ag!=0{goto aO
}
u=1
aP:cu= *_i32(a,uint32(g)+12)
if ag!=cu{v=u
goto f
}
n= *_i32(a,uint32(b)+4)
bd= *_i32(a,uint32(g)+4)
if bd<n{v=u
goto f
}
if ag!=0{goto aQ
}
be= -1
aR:if n<bd{goto r
}
if n<=0{goto aS
}
bf=n<<2-4
cv= *_i32(a,uint32(b))
cw= *_i32(a,uint32(g))
ah=bf+cv
ai=cw+bf
bg=n+1
aT:bh= *_i32(a,uint32(ah))
bi= *_i32(a,uint32(ai))
if uint32(bi)<uint32(bh){v=u
goto f
}
if uint32(bh)<uint32(bi){goto r
}
bj=4
bk=bg-1
if 2<=bk{ah=ah-bj
ai=ai-bj
bg=bk
goto aT
}
w=0
i:if w==0{goto g
}
bl=0
cx= *_i32(a,uint32(b)+4)
if cx!=1{aj=bl
goto s
}
cy= *_i32(a,uint32(b))
cz= *_i32(a,uint32(cy))
if cz!=1{aj=bl
goto s
}
cA= *_i32(a,uint32(b)+12)
aj=base.B2i32(cA==0)
s:if aj!=0{goto t
}
bm=ba-1
if bm!=0{ba=bm
goto aK
}
aJ:cD=Fn17312(m,h,b)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
if cD==0{e=d
f=c
goto b
}
cF=Fn17359(m,b,h,h,l0,l2)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
if cF==0{e=d
f=c
goto b
}
bn=0
cH= *_i32(a,uint32(b)+4)
if cH!=1{ak=bn
goto u
}
cI= *_i32(a,uint32(b))
cJ= *_i32(a,uint32(cI))
if cJ!=1{ak=bn
goto u
}
cK= *_i32(a,uint32(b)+12)
ak=base.B2i32(cK==0)
u:if ak!=0{goto t
}
cL=Fn17312(m,h,b)
a=m.M
cM=m.ExcPending
if cM!=0{goto a
}
if cL==0{e=d
f=c
goto b
}
t:bo=0
if l4==bo{o=bo
goto d
}
cN=Fn17398(m,h,1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
if cN==0{e=d
f=c
goto b
}
cP=Fn17365(m,i,h,l0,l2)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
if cP==0{e=d
f=c
goto b
}
bp=1
bq=0
cR= *_i32(a,uint32(i)+4)
if cR!=bp{al=bq
goto v
}
cS= *_i32(a,uint32(i))
cT= *_i32(a,uint32(cS))
if cT!=1{al=bq
goto v
}
cU= *_i32(a,uint32(i)+12)
al=base.B2i32(cU==0)
v:if al!=0{goto aU
}
br=bp
aV:o=br
goto d
aW:bs=aa+1
if bs!=aX{aa=bs
goto F
}
goto az
g:cB=Fn18127(m,l3,1,aa)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
if cB!=0{goto aW
}
e=d
f=c
goto b
aA:a0=b
goto aB
aC:if b!=0{goto aX
}
a1=base.B2i32(g!=0)
aY:t=a1
goto h
aX:a1= -1
goto aY
aD:r= -1
goto aE
e:t=s
goto h
aF:a3=1
goto aG
q:s=a3
goto e
aH:t=0
goto h
aL:bb=b
goto aM
aN:if b!=0{goto aZ
}
bc=base.B2i32(g!=0)
a0:w=bc
goto i
aZ:bc= -1
goto a0
aO:u= -1
goto aP
f:w=v
goto i
aQ:be=1
goto aR
r:v=be
goto f
aS:w=0
goto i
aU:br=2
goto aV
E:bt= *_i32(a,uint32(l2)+36)
if bt!=0{goto a1
}
c2= *_i32(a,uint32(l2)+24)
bu=c2-1
*_i32(a,uint32(l2)+24)=bu
am= *_i32(a,uint32(l2)+32)
c3= *_i32(a,uint32(l2)+20)
x= *_i32(a,uint32(c3+bu<<2))
if uint32(am)<=uint32(x){goto w
}
bv= *_i32(a,uint32(l2)+12)
y=am-x
*_i32(a,uint32(l2)+12)=bv-y
an=1
ao=(bv-an)&15
if y&an==0{ap=y
aq=ao
goto x
}
bw=1
bx=y-bw
if ao!=0{ap=bx
aq=ao-bw
goto x
}
c4= *_i32(a,uint32(l2)+4)
c5= *_i32(a,uint32(c4)+320)
*_i32(a,uint32(l2)+4)=c5
ap=bx
aq=15
x:if am==x+an{goto w
}
ar=aq
by=ap
a2:if ar==0{goto a3
}
as=ar-1
a4:if as!=0{goto a5
}
c8= *_i32(a,uint32(l2)+4)
c9= *_i32(a,uint32(c8)+320)
*_i32(a,uint32(l2)+4)=c9
bz=15
a6:bA=by-2
if bA!=0{ar=bz
by=bA
goto a2
}
w: *_i32(a,uint32(l2)+40)=0
*_i32(a,uint32(l2)+32)=x
goto l
a1: *_i32(a,uint32(l2)+36)=bt-1
goto l
a3:c6= *_i32(a,uint32(l2)+4)
c7= *_i32(a,uint32(c6)+320)
*_i32(a,uint32(l2)+4)=c7
as=15
goto a4
a5:bz=as-1
goto a6
}
func Fn18467(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32,l9 int32,l10 int32)int32{a:=m.M
var W,X,Y,b,j,Z,e,aa,u,n,v,ab,w,x,y,z int32
var A,o,B,ac,C,D,E,F,g,G,ad,H,f,h,I,ae int32
var J,af,k,p,ag,c,ah,K,L,N,ai,aj,ak,O,P,al int32
var am,an,ao,q,Q,ap,aq,r,ar,i,as,R,at,au,av,aw int32
var ax,ay,az,aA,aB,S,l,aC,aD,aE,aF,T,aG,d,aH,aI int32
var aJ,aK,aL,aM,aN,aO,aP,s,aQ,t,aR,U int32
var aS,aT,V,aU,aV int64
W=m.G0
X=m.G4
if W-X<65536{goto h
}
Y=m.G0
b=Y-96
m.G0=b
j=Fn18468(m,l0,9324027,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
*_i32(a,uint32(b)+28)=0
if l10!=0{goto i
}
j:if j!=0{goto k
}
U=0
l:m.G0=b+96
return U
h:base.Wasm_trap_unreachable()
for{}
a:return 0
i: *_i32(a,uint32(l10))=0
goto j
k:if l2!=0{goto m
}
f=b+32
n:if l1!=0{goto o
}
k=f
p:p=b+8
*_i32(a,uint32(p)+16)=0
V=0
*_i64(a,uint32(p)+8)=V
*_i64(a,uint32(p))=V
ag= *_i32(a,uint32(b)+24)
*_i32(a,uint32(k)+16)=ag
aU= *_i64(a,uint32(b)+16)
*_i64(a,uint32(k)+8)=aU
aV= *_i64(a,uint32(b)+8)
*_i64(a,uint32(k))=aV
c=Fn18458(m,j)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if c==0{goto q
}
K= *_i32(a,uint32(c))
L= *_i32(a,uint32(K)+64)
if L==0{q=K
goto c
}
N=0
ai= *_i32(a,uint32(c)+4)
aj=m.T0[L].(func(*base.Module,int32,int32)int32)(m,ai,b+32)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if aj==0{d=N
goto b
}
O= *_i32(a,uint32(c))
P= *_i32(a,uint32(O)+64)
if P==0{q=O
goto c
}
al= *_i32(a,uint32(c)+4)
am=m.T0[P].(func(*base.Module,int32,int32)int32)(m,al,l3)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{d=N
goto b
}
ao= *_i32(a,uint32(c))
q=ao
c:Q= *_i32(a,uint32(q)+32)
if Q==0{goto r
}
i=0
as= *_i32(a,uint32(c)+4)
if l4|l5!=0{goto s
}
R=l6
t:at=m.T0[Q].(func(*base.Module,int32,int32,int32,int32)int32)(m,as,R,l5,l3)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
if at==0{d=i
goto b
}
av= *_i32(a,uint32(c)+4)
aw= *_i32(a,uint32(c))
ax= *_i32(a,uint32(aw)+36)
ay=m.T0[ax].(func(*base.Module,int32,int32,int32)int32)(m,av,l6,l7)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{d=i
goto b
}
aA=Fn18464(m,c,l8,b+28,l9)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
if aA==0{d=i
goto b
}
if l8!=0{T=l8
goto d
}
S= *_i32(a,uint32(b)+28)
l=Fn18826(m,S,9134155,318)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
if l==0{d=i
goto b
}
aD=Fn18464(m,c,l,0,S)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if aD!=0{T=l
goto d
}
Fn18829(m,l,9134155,320)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
d=i
b:aH= *_i32(a,uint32(c)+4)
aI= *_i32(a,uint32(c))
aJ= *_i32(a,uint32(aI)+28)
m.T0[aJ].(func(*base.Module,int32))(m,aH)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
*_i32(a,uint32(c)+4)=0
aL= *_i32(a,uint32(c))
Fn18470(m,aL)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
Fn18829(m,c,9134155,47)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
t=d
e:Fn18470(m,j)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
U=t
goto l
u:Fn17928(m)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
Fn17929(m,9134155,284,9117968)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
s=0
Fn17930(m,6,524550,s,s)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
t=s
goto e
m:e=Fn18471(m,j)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if e==0{goto f
}
u= *_i32(a,uint32(e))
if u==0{goto f
}
n=e
v=u
v:ab=Fn37990(m,8464842,v)
a=m.M
if ab==0{goto w
}
w=n+20
x= *_i32(a,uint32(w))
if x!=0{n=w
v=x
goto v
}
f:y=0
x:if y==0{goto y
}
F=8464842
z:g=b+32
G=0
if l2==G{H=G
goto A
}
ad=Fn37997(m,l2)
a=m.M
H=ad
A: *_i32(a,uint32(g)+16)= -1
*_i32(a,uint32(g)+12)=H
*_i32(a,uint32(g)+8)=l2
*_i32(a,uint32(g)+4)=4
*_i32(a,uint32(g))=F
f=b+52
goto n
w:y=n
goto x
y:z=8667458
if e==0{goto g
}
A= *_i32(a,uint32(e))
if A==0{goto g
}
o=e
B=A
B:ac=Fn37990(m,z,B)
a=m.M
if ac==0{goto C
}
C=o+20
D= *_i32(a,uint32(C))
if D!=0{o=C
B=D
goto B
}
g:E=0
D:if E==0{goto u
}
F=z
goto z
C:E=o
goto D
o:h=b+8
I=0
if l1==I{J=I
goto E
}
ae=Fn37997(m,l1)
a=m.M
J=ae
E: *_i32(a,uint32(h)+16)= -1
*_i32(a,uint32(h)+12)=J
*_i32(a,uint32(h)+8)=l1
*_i32(a,uint32(h)+4)=4
*_i32(a,uint32(h))=8594220
af= *_i32(a,uint32(b)+24)
*_i32(a,uint32(f)+16)=af
aS= *_i64(a,uint32(b)+16)
*_i64(a,uint32(f)+8)=aS
aT= *_i64(a,uint32(b)+8)
*_i64(a,uint32(f))=aT
k=f+20
goto p
q:t=0
goto e
r:Fn17928(m)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
Fn17929(m,9134155,119,8499885)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
r=0
Fn17930(m,524294,524556,r,r)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
d=r
goto b
s:R=l4
goto t
d:if l10!=0{goto F
}
G:d=T
goto b
F:aG= *_i32(a,uint32(b)+28)
*_i32(a,uint32(l10))=aG
goto G
}
func Fn18767(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var T,b,B,k,l,n,o,p,C,D,U,q,E,V,F,W int32
var G,r,s,f,X,Y,Z,e,g,aa,h,i,ab,ac,ad,H int32
var ae,af,ag,I,ah,t,j,J,u,v,w,x,K,y,L,ai int32
var z,N,aj,O,ak,al,am,P,Q,an,R,ao,S,ap,A int32
var c,d int64
T=m.G0
b=T-96
m.G0=b
*_i32(a,uint32(b)+16)=0
c=0
*_i64(a,uint32(b)+8)=c
*_i64(a,uint32(b))=c
*_i64(a,uint32(b)+88)=c
*_i64(a,uint32(b)+80)=c
*_i64(a,uint32(b)+72)=c
*_i64(a,uint32(b)+64)=c
*_i64(a,uint32(b)+56)=c
*_i64(a,uint32(b)+48)=c
*_i64(a,uint32(b)+40)=c
*_i64(a,uint32(b)+32)=c
B=b+32
*_i32(a,uint32(b)+28)=B
k=64
*_i32(a,uint32(b)+24)=k
l=Fn37997(m,l2)
a=m.M
if uint32(k)<=uint32(l){goto j
}
n=l
k:if l==0{goto d
}
o=l2
p=B
C=n
l:D=int32(*_u8(a,uint32(o)))
if D==0{goto d
}
U=D&223
*_u8(a,uint32(p))=uint8(U)
q=1
E=C-q
if E!=0{o=o+q
p=p+q
C=E
goto l
}
d: *_i32(a,uint32(b)+20)=n
V= *_i32(a,uint32(l0)+4)
F=Fn18760(m,V,b+20)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if F!=0{goto m
}
n:if 0<l1{goto o
}
g=Fn19435(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if g!=0{goto p
}
q:if g==0{goto b
}
h=g
r:i=Fn18840(m,l2,9125129,239)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
if i==0{goto e
}
ac=Fn19448(m,h,i)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto e
}
H=0
if l1<=H{goto s
}
j=l1
t: *_i32(a,uint32(l0)+16)=j
d=0
*_i64(a,uint32(b)+32)=d
*_i64(a,uint32(b)+40)=d
*_i64(a,uint32(b)+48)=d
*_i64(a,uint32(b)+56)=d
*_i64(a,uint32(b)+64)=d
*_i64(a,uint32(b)+72)=d
*_i64(a,uint32(b)+80)=d
*_i64(a,uint32(b)+88)=d
J=b+32
*_i32(a,uint32(b)+28)=J
u=64
*_i32(a,uint32(b)+24)=u
v=Fn37997(m,l2)
a=m.M
if uint32(u)<=uint32(v){goto u
}
w=v
v:if v==0{goto f
}
x=l2
K=w
y=J
w:L=int32(*_u8(a,uint32(x)))
if L==0{goto f
}
ai=L&223
*_u8(a,uint32(y))=uint8(ai)
z=1
N=K-z
if N!=0{x=x+z
K=N
y=y+z
goto w
}
f: *_i32(a,uint32(b))=j
*_i32(a,uint32(b)+20)=w
aj= *_i32(a,uint32(l0)+4)
O=Fn18756(m,aj,b+20,b)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
if 0<O{A=j
goto g
}
Fn17928(m)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
Fn17929(m,9125129,288,8936215)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if O!=0{goto x
}
P=786691
y:Q=0
Fn17930(m,15,P,Q,Q)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
b:A=0
g:m.G0=b+96
return A
j:n=k
goto k
a:return 0
m:G= *_i32(a,uint32(F))
if G!=0{A=G
goto g
}
goto n
o:r= *_i32(a,uint32(l0)+12)
s=l1-1
f=0
if r==f{e=f
goto c
}
if s<0{e=f
goto c
}
X= *_i32(a,uint32(r))
if X<=s{e=f
goto c
}
Y= *_i32(a,uint32(r)+4)
Z= *_i32(a,uint32(Y+s<<2))
e=Z
c:if e!=0{h=e
goto r
}
goto b
p: *_i32(a,uint32(g)+24)=11620
goto q
h:Fn18829(m,S,9125129,256)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
goto b
i:Fn19451(m,h,11617)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
S=R
goto h
e:if 0<l1{S=i
goto h
}
R=i
goto i
s:ae= *_i32(a,uint32(l0)+12)
af=Fn19448(m,ae,h)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if af==0{R=H
goto i
}
I= *_i32(a,uint32(l0)+12)
if I==0{goto z
}
ah= *_i32(a,uint32(I))
t=ah
A:if t==0{goto b
}
j=t
goto t
z:t= -1
goto A
u:w=u
goto v
x:P=132
goto y
}
func Fn19243(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,Y,c,d,Z,v,f,w,aa,x,ab,y,ac,i,b,ad int32
var z,n,A,ae,B,af,ag,ah,ai,C,o,D,aj,E,F,ak int32
var al,am,an,j,ao,G,p,H,ap,I,k,J,aq,ar,as,at int32
var K,q,au,L,r,N,O,s,P,av,Q,R,S,aw,ax,ay int32
var az,t,T,aA,aB,aC,U,l,V,aD,W,X,aE,aF,aG,g int32
var h,aH,aI,u int32
e=0
Y=m.G0
c=Y-16
m.G0=c
if l1==e{u=e
goto d
}
d=Fn19438(m,11841)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if d!=0{goto h
}
i:if d!=0{goto j
}
k:if d==0{u=e
goto d
}
v=l1-1
l:f=v+1
w=int32(*_i8(a,uint32(f)))
if uint32(w)<=127{goto m
}
x=0
n:if x!=0{v=f
goto l
}
*_i32(a,uint32(c)+12)=f
ab=int32(*_u8(a,uint32(f)))
if ab==0{goto e
}
y=Fn18826(m,24,9131281,418)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
if y==0{goto f
}
i=f
b=y
o: *_i64(a,uint32(b)+16)=0
ad=int32(*_u8(a,uint32(i)))
switch ad-45{case 0:goto p
default:F=0
case 18:goto q
}
r:ak=int32(*_u8(a,uint32(b)+12))
al=ak&254|F
*_u8(a,uint32(b)+12)=uint8(al)
am=Fn19238(m,l0,c+12,b)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
if am==0{g=b
h=e
goto b
}
j= *_i32(a,uint32(c)+12)
ao=int32(*_u8(a,uint32(j)))
if ao==61{goto s
}
k=0
t:J=j+k
aq=int32(*_i8(a,uint32(J)))
ar=Fn18778(m,aq)
a=m.M
as=int32(*_i8(a,uint32(k)+uint32(_consts[113])))
at=Fn18778(m,as)
a=m.M
K=ar-at
if K!=0{r=K
goto g
}
q=0
au=int32(*_u8(a,uint32(J)))
if au==q{r=q
goto g
}
L=k+1
if uint32(L)<2{k=L
goto t
}
r=q
g:if r!=0{goto u
}
N=j+1
v:O=1
s=N+O
P=int32(*_i8(a,uint32(s)))
if uint32(P)<=127{goto w
}
Q=0
x:if Q!=0{N=s
goto v
}
R=s
S=O
y: *_i32(a,uint32(b)+8)=S
*_i32(a,uint32(c)+12)=R
aw=Fn19239(m,l0,c+12,b,l2)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
if aw!=0{goto c
}
*_i32(a,uint32(b)+4)=2
c:ay=Fn19448(m,d,b)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
if ay==0{g=b
h=e
goto b
}
t= *_i32(a,uint32(c)+12)
T=int32(*_u8(a,uint32(t)))
if T!=44{goto z
}
U=t
A:l=U+1
V=int32(*_i8(a,uint32(l)))
if uint32(V)<=127{goto B
}
W=0
C:if W!=0{U=l
goto A
}
*_i32(a,uint32(c)+12)=l
X=Fn18826(m,24,9131281,418)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if X!=0{i=l
b=X
goto o
}
f:g=0
h=e
b:Fn18829(m,g,9131281,462)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
if d!=0{goto D
}
E:Fn19451(m,d,11844)
a=m.M
aI=m.ExcPending
if aI!=0{goto a
}
u=h
d:m.G0=c+16
return u
a:return 0
h: *_i32(a,uint32(d)+20)=11842
goto i
j: *_i32(a,uint32(d)+24)=11843
goto k
m:aa=int32(*_u16(a,uint32(w<<1)+uint32(_consts[114])))
x=base.B2i32(8&aa!=0)
goto n
e:aF=Fn19240(m,l0,d)
a=m.M
aG=m.ExcPending
if aG!=0{goto a
}
g=0
h=aF
goto b
q:C=i
F:o=C+1
D=int32(*_i8(a,uint32(o)))
if uint32(D)<=127{goto G
}
E=0
H:if E!=0{C=o
goto F
}
*_i32(a,uint32(c)+12)=o
F=1
goto r
p:z=i
I:n=z+1
A=int32(*_i8(a,uint32(n)))
if uint32(A)<=127{goto J
}
B=0
K:if B!=0{z=n
goto I
}
*_i32(a,uint32(b)+8)=2
af=int32(*_u8(a,uint32(b)+12))
ag=af&254
*_u8(a,uint32(b)+12)=uint8(ag)
*_i32(a,uint32(c)+12)=n
ah=Fn19238(m,l0,c+12,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if ah!=0{goto c
}
g=b
h=e
goto b
J:ae=int32(*_u16(a,uint32(A<<1)+uint32(_consts[114])))
B=base.B2i32(8&ae!=0)
goto K
G:aj=int32(*_u16(a,uint32(D<<1)+uint32(_consts[114])))
E=base.B2i32(8&aj!=0)
goto H
u: *_i32(a,uint32(b)+16)=1
*_i64(a,uint32(b)+4)=0
goto c
s:G=j
L:p=G+1
H=int32(*_i8(a,uint32(p)))
if uint32(H)<=127{goto M
}
I=0
N:if I!=0{G=p
goto L
}
R=p
S=0
goto y
M:ap=int32(*_u16(a,uint32(H<<1)+uint32(_consts[114])))
I=base.B2i32(8&ap!=0)
goto N
w:av=int32(*_u16(a,uint32(P<<1)+uint32(_consts[114])))
Q=base.B2i32(8&av!=0)
goto x
z:if T==0{goto e
}
Fn17928(m)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
Fn17929(m,9131281,455,8404357)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
*_i32(a,uint32(c))=t
Fn17930(m,55,110,8607280,c)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
goto f
B:aD=int32(*_u16(a,uint32(V<<1)+uint32(_consts[114])))
W=base.B2i32(8&aD!=0)
goto C
D: *_i32(a,uint32(d)+24)=11843
goto E
}
func Fn19495(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,d,p,L,N,q,r,j,s,O,P,Q,g,R int32
var t,S,k,l,T,U,V,b,W,e,X,f,n,Y,Z,aa int32
var ab,ac,ad,ae,af,ag,u,ah,ai,v,aj,ak,al,am,w,an int32
var ao,x,ap,y,z,A,B,o,h,C,aq,D,ar,as,E,F int32
var at,G,H,au,av,c,i int32
var aw,ax int64
I=m.G0
J=m.G4
if I-J<65536{goto e
}
K=m.G0
d=K-1040
m.G0=d
p=1
L= *_i32(a,uint32(l1))
if L!=p{i=p
goto c
}
N= *_i32(a,uint32(l0))
q=N+36
r= *(*int32)(unsafe.Add(a,_consts[115]))
j=0
s= *_i32(a,uint32(q)+4)
if s==j{g=j
goto d
}
O=Fn19452(m,s)
a=m.M
if O<=r{g=j
goto d
}
P= *_i32(a,uint32(q)+4)
Q=Fn19453(m,P,r)
a=m.M
g=Q
d:R= *_i32(a,uint32(l1))
t=1
if uint32(R-t)<=uint32(t){goto f
}
k= -1
g:if 1024<=k{goto h
}
l=k
i:T= *_i32(a,uint32(g)+4)
U= *_i32(a,uint32(l0)+8)
V= *_i32(a,uint32(g))
b=m.T0[V].(func(*base.Module,int32,int32,int32,int32)int32)(m,d,l,T,U)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
if l<b{i= -1
goto c
}
if b<0{goto j
}
e=0
*_u8(a,uint32(b+d))=uint8(e)
X=m.G0
f=X-32
m.G0=f
n= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(l0)+20)=n& -2
Y= *_i32(a,uint32(l1))
switch Y-1{case 0,1:goto k
case 2:goto l
default:c=e
}
b:m.G0=f+32
i=int32(uint32(c^-1)>>31)
c:m.G0=d+1040
return i
e:base.Wasm_trap_unreachable()
for{}
f:S= *_i32(a,uint32(l1)+24)
k=S
goto g
h:l=1024
goto i
a:return 0
j:i=b
goto c
l:w= *_i32(a,uint32(l1)+12)
if w==0{goto m
}
y=0
*_u8(a,uint32(w))=uint8(y)
z=int32(*_u8(a,uint32(d)))
if z==y{c=e
goto b
}
A= *_i32(a,uint32(l1)+24)
B=z
o=d+1
n:h=base.I32_extend8_s(B)
C=Fn37989(m,A,h)
a=m.M
aq=int32(*_u8(a,uint32(C)))
if aq==h&255{goto o
}
D=0
p:if D!=0{goto q
}
E= *_i32(a,uint32(l1)+28)
F=Fn37989(m,E,h)
a=m.M
at=int32(*_u8(a,uint32(F)))
if at==h&255{goto r
}
G=0
s:if G==0{goto t
}
au= *_i32(a,uint32(l1)+12)
av=int32(*_u8(a,uint32(E)))
*_u8(a,uint32(au))=uint8(av)
c=e
goto b
k:Z= *_i32(a,uint32(l1)+20)
if b<Z{goto u
}
ad= *_i32(a,uint32(l1)+24)
if ad<b{goto v
}
u= *_i32(a,uint32(l1)+12)
if u==0{goto w
}
if b!=0{goto x
}
y:ak= *_i32(a,uint32(l1)+24)
if b<=ak{goto z
}
A: *_i32(a,uint32(l1)+16)=b
c=e
goto b
u: *_i32(a,uint32(l0)+20)=n|1
Fn17928(m)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
Fn17929(m,9133983,898,8429536)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
aw= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(f))=aw
Fn17930(m,40,101,8553759,f)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
c= -1
goto b
v: *_i32(a,uint32(l0)+20)=n|1
Fn17928(m)
a=m.M
ae=m.ExcPending
if ae!=0{goto a
}
Fn17929(m,9133983,906,8429536)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ax= *_i64(a,uint32(l1)+20)
*_i64(a,uint32(f)+16)=ax
Fn17930(m,40,100,8553759,f+16)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
c= -1
goto b
w:Fn17928(m)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
Fn17929(m,9133983,914,8429536)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
v=0
Fn17930(m,40,105,v,v)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
c= -1
goto b
x:base.MemoryCopy(m,u,d,b)
goto y
z:al= *_i32(a,uint32(l1)+12)
am=0
*_u8(a,uint32(al+b))=uint8(am)
goto A
m:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9133983,927,8429536)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
x=0
Fn17930(m,40,105,x,x)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
c= -1
goto b
o:D=C
goto p
q:ar= *_i32(a,uint32(l1)+12)
as=int32(*_u8(a,uint32(A)))
*_u8(a,uint32(ar))=uint8(as)
c=e
goto b
r:G=F
goto s
t:H=int32(*_u8(a,uint32(o)))
if H==0{c=e
goto b
}
B=H
o=o+1
goto n
}
func Fn19589(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var e,B,C,D,f,E,F,b,G,d,H,I,w,h,o,J int32
var K,L,c,x,N,i,O,P,Q,R,S,T,U,V,W,X int32
var Y,Z,aa,ab,ac,ad,y,ae,z,af,p,ag,g,ah,ai,aj int32
var q,ak,al,am,an,ao,r,ap,j,aq,ar,as,s,at,t,au int32
var av,aw,u,ax,ay,az,aA,v,A,k,l,n,aB,aC,aD int32
e=0
if l2==e{f=e
goto g
}
B= *_i32(a,uint32(l2))
if B<=e{f=e
goto g
}
C= *_i32(a,uint32(l2)+4)
D= *_i32(a,uint32(C+0))
f=D
g:if f!=0{goto h
}
i:return 0
h:E= *_i32(a,uint32(f)+8)
if E==0{goto j
}
p=Fn19746(m,l1,f)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
if p==0{goto k
}
g=Fn17099(m,24349252)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
if g==0{goto l
}
al=Fn19448(m,g,p)
a=m.M
am=m.ExcPending
if am!=0{goto a
}
if al==0{goto m
}
j=Fn17099(m,24351216)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if j==0{goto n
}
t=Fn17099(m,24350660)
a=m.M
au=m.ExcPending
if au!=0{goto a
}
*_i32(a,uint32(j))=t
if t==0{goto o
}
*_i32(a,uint32(t)+4)=g
ay= *_i32(a,uint32(j))
*_i32(a,uint32(ay))=0
return j
d:Fn17094(m,k,24351216)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
Fn19549(m,n)
a=m.M
aC=m.ExcPending
if aC!=0{goto a
}
Fn19551(m,l)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
goto i
e:A=0
k=A
l=A
n=v
goto d
b:Fn17094(m,d,24351216)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
Fn19532(m,l1,b)
a=m.M
aA=m.ExcPending
if aA!=0{goto a
}
v=e
goto e
j:F= *_i32(a,uint32(f)+4)
b=Fn19531(m,l1,F)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
if b==0{v=e
goto e
}
d=Fn17099(m,24351216)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
if d==0{goto b
}
if b==0{goto p
}
I= *_i32(a,uint32(b))
w=I
q:if 0<w{goto r
}
s:Fn19532(m,l1,b)
a=m.M
af=m.ExcPending
if af==0{return d
}
a:return 0
p:w= -1
goto q
r:h=0
t:o=0
if b==o{c=o
goto f
}
if h<0{c=o
goto f
}
J= *_i32(a,uint32(b))
if J<=h{c=o
goto f
}
K= *_i32(a,uint32(b)+4)
L= *_i32(a,uint32(K+h<<2))
c=L
f:x=Fn19571(m,d,l1,c)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
if 0<x{goto c
}
if x<0{goto b
}
i= *_i32(a,uint32(c)+4)
O=Fn37990(m,i,8560987)
a=m.M
if O==0{goto u
}
S=Fn37990(m,i,9257114)
a=m.M
if S==0{goto v
}
V=Fn37990(m,i,8534009)
a=m.M
if V==0{goto w
}
Y=Fn37990(m,i,8534050)
a=m.M
if Y==0{goto x
}
ab=Fn37990(m,i,8533953)
a=m.M
if ab!=0{goto c
}
ac=Fn19788(m,c,d+24)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
if ac==0{goto b
}
c:y=h+1
if b==0{goto y
}
ae= *_i32(a,uint32(b))
z=ae
z:if y<z{h=y
goto t
}
goto s
u:P= *_i32(a,uint32(c)+8)
Q=Fn19572(m,d+4,P)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
if Q==0{goto b
}
goto c
v:T=Fn19788(m,c,d+12)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if T==0{goto b
}
goto c
w:W=Fn19788(m,c,d+16)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if W==0{goto b
}
goto c
x:Z=Fn19788(m,c,d+20)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
if Z!=0{goto c
}
goto b
y:z= -1
goto z
k:v=0
goto e
l:Fn17928(m)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
Fn17929(m,9132534,645,8694051)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
q=0
Fn17930(m,34,524301,q,q)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
k=0
l=q
n=p
goto d
m:Fn17928(m)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
Fn17929(m,9132534,649,8694051)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
r=0
Fn17930(m,34,524303,r,r)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
k=r
l=g
n=p
goto d
n:Fn17928(m)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
Fn17929(m,9132534,654,8694051)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
s=0
Fn17930(m,34,524301,s,s)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
k=0
l=g
n=s
goto d
o:Fn17928(m)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
Fn17929(m,9132534,658,8694051)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
u=0
Fn17930(m,34,524301,u,u)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
k=j
l=g
n=u
goto d
}
func Fn20522(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32)int32{a:=m.M
var y,bf,bg,bh,b,bi,bj,O,bk,bl,j,z,bm,bn,bo,P int32
var bp,bq,br,bs,bt,bu,bv,A,Q,R,e,k,S,T,U,bw int32
var bx,V,W,by,X,bz,Y,Z,bA,aa,bB,B,q,bC,ab,bD int32
var ac,ad,ae,af,r,s,ag,bE,bF,C,ah,bG,bH,bI,bJ,bK int32
var bL,bM,bN,ai,aj,D,c,bO,bP,bQ,bR,ak,bS,bT,bU,bV int32
var f,l,al,am,an,bW,bX,ao,ap,bY,aq,bZ,ar,as,b0,at int32
var b1,E,F,b2,au,b3,av,G,aw,ax,g,n,ay,az,aA,b4 int32
var b5,aB,aC,b6,aD,b7,aE,aF,b8,aG,b9,H,t,ca,aH,cb int32
var aI,aJ,aK,aL,u,v,aM,cc,cd,I,aN,aO,o,i,aP,aQ int32
var ce,aR,cf,aS,cg,J,aT,ch,aU,h,p,aV,aW,aX,ci,cj int32
var aY,aZ,ck,a0,cl,a1,a2,cm,a3,cn,K,L,co,a4,cp,a5 int32
var cq,cr,cs,ct,a6,cu,cv,cw,cx,cy,cz,a7,w,a8,a9,cA int32
var ba,cB,bb,cC,cD,bc,bd,be,N,cE,cF,cG,cH,cI,d,x int32
var cJ,cK int64
_,_,_,_,_,_,_=bu,bI,bM,bQ,bU,cs,cw
y=0
bf=m.G0
bg=m.G4
if bf-bg<65536{goto f
}
bh=m.G0
b=bh-48
m.G0=b
*_i32(a,uint32(l2))=0
if uint32(l3)<uint32(l5){goto g
}
if l5&-1073741817!=0{x=y
goto c
}
bl=int32(*_u8(a,uint32(l0)+80))
if bl&2!=0{goto h
}
if uint32(l5)<24{d= -1
goto b
}
if l1==0{goto i
}
*_i64(a,uint32(l0)+32)=369832251558649162
bK= *_i32(a,uint32(l0)+112)
bL= *_i32(a,uint32(bK)+4)
bM=m.T0[bL].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+40,l4,8)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
ai=l0+32
if l1==l4{goto j
}
D=l4
k:c=l5-16
bO= *_i32(a,uint32(l0)+112)
bP= *_i32(a,uint32(bO)+4)
bQ=m.T0[bP].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,D+8,c)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
ak=8
bS= *_i32(a,uint32(l0)+112)
bT= *_i32(a,uint32(bS)+4)
bU=m.T0[bT].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,b+32,D+l5-ak,ak)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
f=b+40
l=b+48
al=4
l:am=1
an=l-am
bW=int32(*_u8(a,uint32(an)))
bX=int32(*_u8(a,uint32(f)))
*_u8(a,uint32(an))=uint8(bX)
*_u8(a,uint32(f))=uint8(bW)
ao=2
ap=l-ao
bY=int32(*_u8(a,uint32(ap)))
aq=f+am
bZ=int32(*_u8(a,uint32(aq)))
*_u8(a,uint32(ap))=uint8(bZ)
*_u8(a,uint32(aq))=uint8(bY)
ar=3
as=l-ar
b0=int32(*_u8(a,uint32(as)))
at=f+ao
b1=int32(*_u8(a,uint32(at)))
*_u8(a,uint32(as))=uint8(b1)
*_u8(a,uint32(at))=uint8(b0)
E=4
F=l-E
b2=int32(*_u8(a,uint32(F)))
au=f+ar
b3=int32(*_u8(a,uint32(au)))
*_u8(a,uint32(F))=uint8(b3)
*_u8(a,uint32(au))=uint8(b2)
av=al-E
if av!=0{f=f+E
l=F
al=av
goto l
}
G=int32(uint32(c)>>1)
if G==0{goto d
}
aw=G&3
ax=l1+c
if 8<=uint32(c){goto m
}
aK=l1
aL=ax
n:u=aK
v=aL-1
aM=aw
o:cc=int32(*_u8(a,uint32(v)))
cd=int32(*_u8(a,uint32(u)))
*_u8(a,uint32(v))=uint8(cd)
*_u8(a,uint32(u))=uint8(cc)
I=1
aN=aM-I
if aN!=0{u=u+I
v=v-I
aM=aN
goto o
}
d:aO=b+32
if aO!=0{goto p
}
h=ai
p=l0+40
aV=4
q:aW=1
aX=p-aW
ci=int32(*_u8(a,uint32(aX)))
cj=int32(*_u8(a,uint32(h)))
*_u8(a,uint32(aX))=uint8(cj)
*_u8(a,uint32(h))=uint8(ci)
aY=2
aZ=p-aY
ck=int32(*_u8(a,uint32(aZ)))
a0=h+aW
cl=int32(*_u8(a,uint32(a0)))
*_u8(a,uint32(aZ))=uint8(cl)
*_u8(a,uint32(a0))=uint8(ck)
a1=3
a2=p-a1
cm=int32(*_u8(a,uint32(a2)))
a3=h+aY
cn=int32(*_u8(a,uint32(a3)))
*_u8(a,uint32(a2))=uint8(cn)
*_u8(a,uint32(a3))=uint8(cm)
K=4
L=p-K
co=int32(*_u8(a,uint32(L)))
a4=h+a1
cp=int32(*_u8(a,uint32(a4)))
*_u8(a,uint32(L))=uint8(cp)
*_u8(a,uint32(a4))=uint8(co)
a5=aV-K
if a5!=0{h=h+K
p=L
aV=a5
goto q
}
r:cq= *_i32(a,uint32(l0)+112)
cr= *_i32(a,uint32(cq)+4)
cs=m.T0[cr].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l1,c)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
a6=b+40
cu= *_i32(a,uint32(l0)+112)
cv= *_i32(a,uint32(cu)+4)
cw=m.T0[cv].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,a6,a6,8)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=Fn20521(m,l1,c,b)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
if cy!=0{goto s
}
N= -1
t:Fn18832(m,b+40,8)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn18832(m,b,20)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
Fn18832(m,b+32,8)
a=m.M
cG=m.ExcPending
if cG!=0{goto a
}
Fn18832(m,ai,16)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
if N!= -1{d=N
goto b
}
Fn18832(m,l1,c)
a=m.M
cI=m.ExcPending
if cI!=0{goto a
}
d= -1
b:if d<=0{x=y
goto c
}
*_i32(a,uint32(l2))=d
x=1
c:m.G0=b+48
return x
f:base.Wasm_trap_unreachable()
for{}
g:Fn17928(m)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
Fn17929(m,9125017,140,8667036)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
O=0
Fn17930(m,57,106,O,O)
a=m.M
bk=m.ExcPending
if bk==0{x=y
goto c
}
a:return 0
h:j=l5+16
if l1!=0{goto u
}
v:d=j
goto b
u:z=l1+8
if l5!=0{goto w
}
x:bm=Fn20521(m,l4,l5,b)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
if bm==0{goto y
}
cJ= *_i64(a,uint32(b))
*_i64(a,uint32(l1+l5)+8)=cJ
Fn18832(m,b,20)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
P=0
bp= *_i32(a,uint32(l0)+120)
bq=Fn19282(m,bp,l0+32,8,P)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
if bq<=0{d=P
goto b
}
cK= *_i64(a,uint32(l0)+32)
*_i64(a,uint32(l1))=cK
bs= *_i32(a,uint32(l0)+112)
bt= *_i32(a,uint32(bs)+4)
bu=m.T0[bt].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,z,z,l5+8)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
A=int32(uint32(j)>>1)
if A==0{goto e
}
Q=A&3
R=l1+j
if 8<=uint32(j){goto z
}
ae=l1
af=R
A:r=ae
s=af-1
ag=Q
B:bE=int32(*_u8(a,uint32(s)))
bF=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(s))=uint8(bF)
*_u8(a,uint32(r))=uint8(bE)
C=1
ah=ag-C
if ah!=0{r=r+C
s=s-C
ag=ah
goto B
}
e: *_i64(a,uint32(l0)+32)=369832251558649162
bG= *_i32(a,uint32(l0)+112)
bH= *_i32(a,uint32(bG)+4)
bI=m.T0[bH].(func(*base.Module,int32,int32,int32,int32)int32)(m,l0,l1,l1,j)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
goto v
w:base.MemoryCopy(m,z,l4,l5)
goto x
y:d=0
goto b
z:e=l1
k=R
S=A&2147483644
C:T=1
U=k-T
bw=int32(*_u8(a,uint32(U)))
bx=int32(*_u8(a,uint32(e)))
*_u8(a,uint32(U))=uint8(bx)
*_u8(a,uint32(e))=uint8(bw)
V=2
W=k-V
by=int32(*_u8(a,uint32(W)))
X=e+T
bz=int32(*_u8(a,uint32(X)))
*_u8(a,uint32(W))=uint8(bz)
*_u8(a,uint32(X))=uint8(by)
Y=3
Z=k-Y
bA=int32(*_u8(a,uint32(Z)))
aa=e+V
bB=int32(*_u8(a,uint32(aa)))
*_u8(a,uint32(Z))=uint8(bB)
*_u8(a,uint32(aa))=uint8(bA)
B=4
q=k-B
bC=int32(*_u8(a,uint32(q)))
ab=e+Y
bD=int32(*_u8(a,uint32(ab)))
*_u8(a,uint32(q))=uint8(bD)
*_u8(a,uint32(ab))=uint8(bC)
ac=e+B
ad=S-B
if ad!=0{e=ac
k=q
S=ad
goto C
}
if Q==0{goto e
}
ae=ac
af=q
goto A
i:d=l5-16
goto b
j:aj=l5-8
if aj!=0{goto D
}
E:D=l4-8
goto k
D:base.MemoryCopy(m,l1,l1+8,aj)
goto E
m:g=l1
n=ax
ay=G&2147483644
F:az=1
aA=n-az
b4=int32(*_u8(a,uint32(aA)))
b5=int32(*_u8(a,uint32(g)))
*_u8(a,uint32(aA))=uint8(b5)
*_u8(a,uint32(g))=uint8(b4)
aB=2
aC=n-aB
b6=int32(*_u8(a,uint32(aC)))
aD=g+az
b7=int32(*_u8(a,uint32(aD)))
*_u8(a,uint32(aC))=uint8(b7)
*_u8(a,uint32(aD))=uint8(b6)
aE=3
aF=n-aE
b8=int32(*_u8(a,uint32(aF)))
aG=g+aB
b9=int32(*_u8(a,uint32(aG)))
*_u8(a,uint32(aF))=uint8(b9)
*_u8(a,uint32(aG))=uint8(b8)
H=4
t=n-H
ca=int32(*_u8(a,uint32(t)))
aH=g+aE
cb=int32(*_u8(a,uint32(aH)))
*_u8(a,uint32(t))=uint8(cb)
*_u8(a,uint32(aH))=uint8(ca)
aI=g+H
aJ=ay-H
if aJ!=0{g=aI
n=t
ay=aJ
goto F
}
if aw==0{goto d
}
aK=aI
aL=t
goto n
p:o=l0+40
i=aO
aP=8
G:aQ=1
ce=int32(*_u8(a,uint32(i)))
*_u8(a,uint32(o-aQ))=uint8(ce)
aR=2
cf=int32(*_u8(a,uint32(i+aQ)))
*_u8(a,uint32(o-aR))=uint8(cf)
aS=3
cg=int32(*_u8(a,uint32(i+aR)))
*_u8(a,uint32(o-aS))=uint8(cg)
J=4
aT=o-J
ch=int32(*_u8(a,uint32(i+aS)))
*_u8(a,uint32(aT))=uint8(ch)
aU=aP-J
if aU!=0{o=aT
i=i+J
aP=aU
goto G
}
goto r
s:a7=0
w=a7
a8=a7
H:a9=b+w
cA=int32(*_u8(a,uint32(a9)))
ba=b+40+w
cB=int32(*_u8(a,uint32(ba)))
bb=1
cC=int32(*_u8(a,uint32(a9+bb)))
cD=int32(*_u8(a,uint32(ba+bb)))
bc=a8|(cA^cB)|(cC^cD)
bd=w+2
if 8!=bd{w=bd
a8=bc
goto H
}
if bc!=0{goto I
}
be=c
J:N=be
goto t
I:be= -1
goto J
}
func Fn22296(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,C,b,u,v,j,k,c,l,n,o,p,D,E,F,G int32
var H,I,w,J,K,L,N,t,O,P,Q,q,e,f,g,h int32
var x,y,R,S,s,z,T,U,V,W,X,Y,A,Z,aa,B int32
var ab,ac,d int32
var r int64
i=0
C=m.G0
b=C-352
m.G0=b
*_i32(a,uint32(b)+348)=i
if l0==i{d=i
goto a
}
u=1
if l1==0{d=u
goto a
}
v= *_i32(a,uint32(l1))
if v==0{d=u
goto a
}
j=l1
k=0
c=v
l=i
n=i
o=i
p=i
h:D=int32(*_u8(a,uint32(c)))
switch D-100{case 0:goto i
default:q=k
e=l
f=n
g=o
h=p
case 10:goto j
case 12:goto k
}
d:x=j+20
y= *_i32(a,uint32(x))
if y!=0{j=x
k=q
c=y
l=e
n=f
o=g
p=h
goto h
}
if e==0{goto f
}
R=Fn18900(m,e,l0+360)
a=m.M
S=m.ExcPending
if S!=0{goto c
}
if R!=0{goto f
}
d=0
a:m.G0=b+352
return d
b:q=k
e=l
f=n
g=o
h=p
goto d
e:Fn17928(m)
a=m.M
O=m.ExcPending
if O!=0{goto c
}
Fn17929(m,9111418,t,8673883)
a=m.M
P=m.ExcPending
if P!=0{goto c
}
*_i32(a,uint32(b))=c
Fn17930(m,57,252,9040380,b)
a=m.M
Q=m.ExcPending
if Q!=0{goto c
}
d=0
goto a
k:N=Fn37990(m,8594314,c+1)
a=m.M
if N!=0{goto b
}
if n==0{q=k
e=l
f=j
g=o
h=p
goto d
}
t=323
goto e
j:L=Fn37990(m,8916750,c+1)
a=m.M
if L!=0{goto b
}
if l==0{q=k
e=j
f=n
g=o
h=p
goto d
}
t=312
goto e
i:E=int32(*_u8(a,uint32(c)+1))
if E!=105{goto b
}
F=int32(*_u8(a,uint32(c)+2))
if F!=103{goto b
}
G=int32(*_u8(a,uint32(c)+3))
if G!=101{goto b
}
H=int32(*_u8(a,uint32(c)+4))
if H!=115{goto b
}
I=int32(*_u8(a,uint32(c)+5))
if I!=116{goto b
}
w=int32(*_u8(a,uint32(c)+6))
if w!=0{goto l
}
if o==0{q=k
e=l
f=n
g=j
h=p
goto d
}
t=264
goto e
l:if w!=45{goto b
}
J=int32(*_u8(a,uint32(c)+7))
if J!=115{goto b
}
K=Fn37990(m,8873217,c+8)
a=m.M
if K!=0{goto b
}
if k==0{q=j
e=l
f=n
g=o
h=j
goto d
}
t=254
goto e
c:return 0
f:if g==0{goto m
}
s=0
*_u16(a,uint32(b)+336)=uint16(s)
r=0
*_i64(a,uint32(b)+328)=r
*_i64(a,uint32(b)+320)=r
*_i64(a,uint32(b)+312)=r
*_i64(a,uint32(b)+304)=r
*_i64(a,uint32(b)+296)=r
*_i64(a,uint32(b)+288)=r
*_i32(a,uint32(b)+284)=b+288
z=b+16
base.MemoryFill(m,z,s,int32(256))
*_i32(a,uint32(b)+12)=z
T=Fn18912(m,g,b+284,50)
a=m.M
U=m.ExcPending
if U!=0{goto c
}
if T==0{d=s
goto a
}
if f!=0{goto n
}
o:X=Fn22314(m,l0,b+288,b+16)
a=m.M
Y=m.ExcPending
if Y!=0{goto c
}
if X==0{d=s
goto a
}
m:if h==0{d=1
goto a
}
A=0
Z=Fn18900(m,h,b+348)
a=m.M
aa=m.ExcPending
if aa!=0{goto c
}
if Z==0{d=A
goto a
}
B= *_i32(a,uint32(b)+348)
ab=int32(*_u8(a,uint32(l0)+16))
if ab&2==0{goto p
}
g: *_i32(a,uint32(l0)+340)=B
d=1
goto a
n:V=Fn18912(m,f,b+12,256)
a=m.M
W=m.ExcPending
if W!=0{goto c
}
if V==0{d=s
goto a
}
goto o
p:ac= *_i32(a,uint32(l0)+340)
if B!=ac{d=A
goto a
}
goto g
goto g
}
func Fn22631(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a7,u,aH,f,aI,aJ,s,ae,ar,af,as,aK,at,t,au,a8 int32
var aL,a9,r,aM,ba,ag,ah,av,aw,aN,ax,aO,aP,v,ay,ai int32
var b,bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp int32
var bq,w,g,d,br,h,bs,i,bt,j,k,bu,bv,bw,x,bx int32
var by,bz,bA,y,bB,bC,bD,bE,z,bF,bG,bH,bI,A,bJ,bK int32
var bL,bM,B,bN,bO,bP,bQ,C,bR,bS,bT,bU,D,bV,bW,bX int32
var bY,E,bZ,b0,b1,b2,F,b3,b4,b5,b6,G,b7,b8,b9,ca int32
var H,cb,cc,cd,ce,I,cf,cg,ch,ci,J,cj,ck,cl,cm,K int32
var cn,co,cp,cq,L,cr,cs,ct,cu,cv,cw,az,aQ,aR,aj,aA int32
var aS,cx,cy,aT,ak,aU,aV,al,aB,aC,aW,aD,aX,aY,N,aE int32
var am,c,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI,cJ,cK,cL,cM int32
var cN,cO,O,l,e,cP,n,cQ,o,cR,p,q,cS,cT,cU,P int32
var cV,cW,cX,cY,Q,cZ,c0,c1,c2,R,c3,c4,c5,c6,S,c7 int32
var c8,c9,da,T,db,dc,dd,de,U,df,dg,dh,di,V,dj,dk int32
var dl,dm,W,dn,do,dp,dq,X,dr,ds,dt,du,Y,dv,dw,dx int32
var dy,Z,dz,dA,dB,dC,aa,dD,dE,dF,dG,ab,dH,dI,dJ,dK int32
var ac,dL,dM,dN,dO,ad,dP,dQ,dR,dS,dT,dU,aF,aZ,a0,an int32
var aG,a1,dV,a2,dW,ao,a3,a4,ap,aq,a5,dX,a6 int32
a7=m.G0
u=a7-16
m.G0=u
aH= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(u)+12)=aH
if l3!=0{f=l0+128
aI=1073741824
if uint32(aI)<=uint32(l3){aJ=aI
}else{aJ=l3
}
s=l0+32
ar=l1
as=l2
at=l3
au=aJ
ae=ar
af=as
aK=at
t=au
for{a8=int32(*_u8(a,uint32(l0)+80))
aL=1
a9=m.G0
r=a9-16
m.G0=r
aM=u+12
ba= *_i32(a,uint32(aM))
ag=ba&7
if int32(uint32(a8)>>(uint(aL)%32))&aL!=0{if t==0{ap=ag
}else{ah=ag
av=af
aw=ae
aN=t
for{if ah==0{ax= *_i32(a,uint32(s))
aO=16
aP= -16711936
v=8
*_i32(a,uint32(r)+8)=int32(uint32((ax^base.I32_rotr(ax,aO))&aP)>>(uint(v)%32))^base.I32_rotr(ax,v)
ay= *_i32(a,uint32(s)+4)
*_i32(a,uint32(r)+12)=int32(uint32((ay^base.I32_rotr(ay,aO))&aP)>>(uint(v)%32))^base.I32_rotr(ay,v)
ai=r+v
b=l0+200
bb= *_i32(a,uint32(f)+60)
bc= *_i32(a,uint32(f)+56)
bd= *_i32(a,uint32(f)+52)
be= *_i32(a,uint32(f)+48)
bf= *_i32(a,uint32(f)+44)
bg= *_i32(a,uint32(f)+40)
bh= *_i32(a,uint32(f)+36)
bi= *_i32(a,uint32(f)+32)
bj= *_i32(a,uint32(f)+28)
bk= *_i32(a,uint32(f)+24)
bl= *_i32(a,uint32(f)+20)
bm= *_i32(a,uint32(f)+16)
bn= *_i32(a,uint32(f)+12)
bo= *_i32(a,uint32(f)+8)
bp= *_i32(a,uint32(f))
bq= *_i32(a,uint32(ai))
w=bp^bq
g=14
d=1020
br= *_i32(a,uint32(b+int32(uint32(w)>>(uint(g)%32))&d)+1024)
h=22
bs= *_i32(a,uint32(b+int32(uint32(w)>>(uint(h)%32))&d))
i=6
bt= *_i32(a,uint32(b+int32(uint32(w)>>(uint(i)%32))&d)+2048)
j=255
k=2
bu= *_i32(a,uint32(b+w&j<<(uint(k)%32))+3072)
bv= *_i32(a,uint32(f)+4)
bw= *_i32(a,uint32(ai)+4)
x=br+bs^bt+bu^(bv^bw)
bx= *_i32(a,uint32(b+int32(uint32(x)>>(uint(g)%32))&d)+1024)
by= *_i32(a,uint32(b+int32(uint32(x)>>(uint(h)%32))&d))
bz= *_i32(a,uint32(b+int32(uint32(x)>>(uint(i)%32))&d)+2048)
bA= *_i32(a,uint32(b+x&j<<(uint(k)%32))+3072)
y=bo^(bx+by^bz+bA)^w
bB= *_i32(a,uint32(b+int32(uint32(y)>>(uint(g)%32))&d)+1024)
bC= *_i32(a,uint32(b+int32(uint32(y)>>(uint(h)%32))&d))
bD= *_i32(a,uint32(b+int32(uint32(y)>>(uint(i)%32))&d)+2048)
bE= *_i32(a,uint32(b+y&j<<(uint(k)%32))+3072)
z=bn^(bB+bC^bD+bE)^x
bF= *_i32(a,uint32(b+int32(uint32(z)>>(uint(g)%32))&d)+1024)
bG= *_i32(a,uint32(b+int32(uint32(z)>>(uint(h)%32))&d))
bH= *_i32(a,uint32(b+int32(uint32(z)>>(uint(i)%32))&d)+2048)
bI= *_i32(a,uint32(b+z&j<<(uint(k)%32))+3072)
A=bm^(bF+bG^bH+bI)^y
bJ= *_i32(a,uint32(b+int32(uint32(A)>>(uint(g)%32))&d)+1024)
bK= *_i32(a,uint32(b+int32(uint32(A)>>(uint(h)%32))&d))
bL= *_i32(a,uint32(b+int32(uint32(A)>>(uint(i)%32))&d)+2048)
bM= *_i32(a,uint32(b+A&j<<(uint(k)%32))+3072)
B=bl^(bJ+bK^bL+bM)^z
bN= *_i32(a,uint32(b+int32(uint32(B)>>(uint(g)%32))&d)+1024)
bO= *_i32(a,uint32(b+int32(uint32(B)>>(uint(h)%32))&d))
bP= *_i32(a,uint32(b+int32(uint32(B)>>(uint(i)%32))&d)+2048)
bQ= *_i32(a,uint32(b+B&j<<(uint(k)%32))+3072)
C=bk^(bN+bO^bP+bQ)^A
bR= *_i32(a,uint32(b+int32(uint32(C)>>(uint(g)%32))&d)+1024)
bS= *_i32(a,uint32(b+int32(uint32(C)>>(uint(h)%32))&d))
bT= *_i32(a,uint32(b+int32(uint32(C)>>(uint(i)%32))&d)+2048)
bU= *_i32(a,uint32(b+C&j<<(uint(k)%32))+3072)
D=bj^(bR+bS^bT+bU)^B
bV= *_i32(a,uint32(b+int32(uint32(D)>>(uint(g)%32))&d)+1024)
bW= *_i32(a,uint32(b+int32(uint32(D)>>(uint(h)%32))&d))
bX= *_i32(a,uint32(b+int32(uint32(D)>>(uint(i)%32))&d)+2048)
bY= *_i32(a,uint32(b+D&j<<(uint(k)%32))+3072)
E=bi^(bV+bW^bX+bY)^C
bZ= *_i32(a,uint32(b+int32(uint32(E)>>(uint(g)%32))&d)+1024)
b0= *_i32(a,uint32(b+int32(uint32(E)>>(uint(h)%32))&d))
b1= *_i32(a,uint32(b+int32(uint32(E)>>(uint(i)%32))&d)+2048)
b2= *_i32(a,uint32(b+E&j<<(uint(k)%32))+3072)
F=bh^(bZ+b0^b1+b2)^D
b3= *_i32(a,uint32(b+int32(uint32(F)>>(uint(g)%32))&d)+1024)
b4= *_i32(a,uint32(b+int32(uint32(F)>>(uint(h)%32))&d))
b5= *_i32(a,uint32(b+int32(uint32(F)>>(uint(i)%32))&d)+2048)
b6= *_i32(a,uint32(b+F&j<<(uint(k)%32))+3072)
G=bg^(b3+b4^b5+b6)^E
b7= *_i32(a,uint32(b+int32(uint32(G)>>(uint(g)%32))&d)+1024)
b8= *_i32(a,uint32(b+int32(uint32(G)>>(uint(h)%32))&d))
b9= *_i32(a,uint32(b+int32(uint32(G)>>(uint(i)%32))&d)+2048)
ca= *_i32(a,uint32(b+G&j<<(uint(k)%32))+3072)
H=bf^(b7+b8^b9+ca)^F
cb= *_i32(a,uint32(b+int32(uint32(H)>>(uint(g)%32))&d)+1024)
cc= *_i32(a,uint32(b+int32(uint32(H)>>(uint(h)%32))&d))
cd= *_i32(a,uint32(b+int32(uint32(H)>>(uint(i)%32))&d)+2048)
ce= *_i32(a,uint32(b+H&j<<(uint(k)%32))+3072)
I=be^(cb+cc^cd+ce)^G
cf= *_i32(a,uint32(b+int32(uint32(I)>>(uint(g)%32))&d)+1024)
cg= *_i32(a,uint32(b+int32(uint32(I)>>(uint(h)%32))&d))
ch= *_i32(a,uint32(b+int32(uint32(I)>>(uint(i)%32))&d)+2048)
ci= *_i32(a,uint32(b+I&j<<(uint(k)%32))+3072)
J=bd^(cf+cg^ch+ci)^H
cj= *_i32(a,uint32(b+int32(uint32(J)>>(uint(g)%32))&d)+1024)
ck= *_i32(a,uint32(b+int32(uint32(J)>>(uint(h)%32))&d))
cl= *_i32(a,uint32(b+int32(uint32(J)>>(uint(i)%32))&d)+2048)
cm= *_i32(a,uint32(b+J&j<<(uint(k)%32))+3072)
K=bc^(cj+ck^cl+cm)^I
cn= *_i32(a,uint32(b+int32(uint32(K)>>(uint(g)%32))&d)+1024)
co= *_i32(a,uint32(b+int32(uint32(K)>>(uint(h)%32))&d))
cp= *_i32(a,uint32(b+int32(uint32(K)>>(uint(i)%32))&d)+2048)
cq= *_i32(a,uint32(b+K&j<<(uint(k)%32))+3072)
L=bb^(cn+co^cp+cq)^J
cr= *_i32(a,uint32(b+L&j<<(uint(k)%32))+3072)
cs= *_i32(a,uint32(b+int32(uint32(L)>>(uint(i)%32))&d)+2048)
ct= *_i32(a,uint32(b+int32(uint32(L)>>(uint(g)%32))&d)+1024)
cu= *_i32(a,uint32(b+int32(uint32(L)>>(uint(h)%32))&d))
cv= *_i32(a,uint32(f)+64)
cw= *_i32(a,uint32(f)+68)
*_i32(a,uint32(ai))=cw^L
*_i32(a,uint32(ai)+4)=cv^(cr+(cs^(cu+ct)))^K
az= *_i32(a,uint32(r)+8)
aQ=16
aR= -16711936
aj=8
*_i32(a,uint32(s))=int32(uint32((az^base.I32_rotr(az,aQ))&aR)>>(uint(aj)%32))^base.I32_rotr(az,aj)
aA= *_i32(a,uint32(r)+12)
*_i32(a,uint32(s)+4)=int32(uint32((aA^base.I32_rotr(aA,aQ))&aR)>>(uint(aj)%32))^base.I32_rotr(aA,aj)
}else{}
aS=s+ah
cx=int32(*_u8(a,uint32(aS)))
cy=int32(*_u8(a,uint32(av)))
aT=cx^cy
*_u8(a,uint32(aw))=uint8(aT)
*_u8(a,uint32(aS))=uint8(aT)
ak=1
aU=(ah+ak)&7
aV=aN-ak
if aV!=0{ah=aU
av=av+ak
aw=aw+ak
aN=aV
continue
}
break
break
}
ap=aU
}
}else{if t==0{ap=ag
}else{al=ag
aB=af
aC=ae
aW=t
for{if al==0{aD= *_i32(a,uint32(s))
aX=16
aY= -16711936
N=8
*_i32(a,uint32(r)+8)=int32(uint32((aD^base.I32_rotr(aD,aX))&aY)>>(uint(N)%32))^base.I32_rotr(aD,N)
aE= *_i32(a,uint32(s)+4)
*_i32(a,uint32(r)+12)=int32(uint32((aE^base.I32_rotr(aE,aX))&aY)>>(uint(N)%32))^base.I32_rotr(aE,N)
am=r+N
c=l0+200
cz= *_i32(a,uint32(f)+60)
cA= *_i32(a,uint32(f)+56)
cB= *_i32(a,uint32(f)+52)
cC= *_i32(a,uint32(f)+48)
cD= *_i32(a,uint32(f)+44)
cE= *_i32(a,uint32(f)+40)
cF= *_i32(a,uint32(f)+36)
cG= *_i32(a,uint32(f)+32)
cH= *_i32(a,uint32(f)+28)
cI= *_i32(a,uint32(f)+24)
cJ= *_i32(a,uint32(f)+20)
cK= *_i32(a,uint32(f)+16)
cL= *_i32(a,uint32(f)+12)
cM= *_i32(a,uint32(f)+8)
cN= *_i32(a,uint32(f))
cO= *_i32(a,uint32(am))
O=cN^cO
l=14
e=1020
cP= *_i32(a,uint32(c+int32(uint32(O)>>(uint(l)%32))&e)+1024)
n=22
cQ= *_i32(a,uint32(c+int32(uint32(O)>>(uint(n)%32))&e))
o=6
cR= *_i32(a,uint32(c+int32(uint32(O)>>(uint(o)%32))&e)+2048)
p=255
q=2
cS= *_i32(a,uint32(c+O&p<<(uint(q)%32))+3072)
cT= *_i32(a,uint32(f)+4)
cU= *_i32(a,uint32(am)+4)
P=cP+cQ^cR+cS^(cT^cU)
cV= *_i32(a,uint32(c+int32(uint32(P)>>(uint(l)%32))&e)+1024)
cW= *_i32(a,uint32(c+int32(uint32(P)>>(uint(n)%32))&e))
cX= *_i32(a,uint32(c+int32(uint32(P)>>(uint(o)%32))&e)+2048)
cY= *_i32(a,uint32(c+P&p<<(uint(q)%32))+3072)
Q=cM^(cV+cW^cX+cY)^O
cZ= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(l)%32))&e)+1024)
c0= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(n)%32))&e))
c1= *_i32(a,uint32(c+int32(uint32(Q)>>(uint(o)%32))&e)+2048)
c2= *_i32(a,uint32(c+Q&p<<(uint(q)%32))+3072)
R=cL^(cZ+c0^c1+c2)^P
c3= *_i32(a,uint32(c+int32(uint32(R)>>(uint(l)%32))&e)+1024)
c4= *_i32(a,uint32(c+int32(uint32(R)>>(uint(n)%32))&e))
c5= *_i32(a,uint32(c+int32(uint32(R)>>(uint(o)%32))&e)+2048)
c6= *_i32(a,uint32(c+R&p<<(uint(q)%32))+3072)
S=cK^(c3+c4^c5+c6)^Q
c7= *_i32(a,uint32(c+int32(uint32(S)>>(uint(l)%32))&e)+1024)
c8= *_i32(a,uint32(c+int32(uint32(S)>>(uint(n)%32))&e))
c9= *_i32(a,uint32(c+int32(uint32(S)>>(uint(o)%32))&e)+2048)
da= *_i32(a,uint32(c+S&p<<(uint(q)%32))+3072)
T=cJ^(c7+c8^c9+da)^R
db= *_i32(a,uint32(c+int32(uint32(T)>>(uint(l)%32))&e)+1024)
dc= *_i32(a,uint32(c+int32(uint32(T)>>(uint(n)%32))&e))
dd= *_i32(a,uint32(c+int32(uint32(T)>>(uint(o)%32))&e)+2048)
de= *_i32(a,uint32(c+T&p<<(uint(q)%32))+3072)
U=cI^(db+dc^dd+de)^S
df= *_i32(a,uint32(c+int32(uint32(U)>>(uint(l)%32))&e)+1024)
dg= *_i32(a,uint32(c+int32(uint32(U)>>(uint(n)%32))&e))
dh= *_i32(a,uint32(c+int32(uint32(U)>>(uint(o)%32))&e)+2048)
di= *_i32(a,uint32(c+U&p<<(uint(q)%32))+3072)
V=cH^(df+dg^dh+di)^T
dj= *_i32(a,uint32(c+int32(uint32(V)>>(uint(l)%32))&e)+1024)
dk= *_i32(a,uint32(c+int32(uint32(V)>>(uint(n)%32))&e))
dl= *_i32(a,uint32(c+int32(uint32(V)>>(uint(o)%32))&e)+2048)
dm= *_i32(a,uint32(c+V&p<<(uint(q)%32))+3072)
W=cG^(dj+dk^dl+dm)^U
dn= *_i32(a,uint32(c+int32(uint32(W)>>(uint(l)%32))&e)+1024)
do= *_i32(a,uint32(c+int32(uint32(W)>>(uint(n)%32))&e))
dp= *_i32(a,uint32(c+int32(uint32(W)>>(uint(o)%32))&e)+2048)
dq= *_i32(a,uint32(c+W&p<<(uint(q)%32))+3072)
X=cF^(dn+do^dp+dq)^V
dr= *_i32(a,uint32(c+int32(uint32(X)>>(uint(l)%32))&e)+1024)
ds= *_i32(a,uint32(c+int32(uint32(X)>>(uint(n)%32))&e))
dt= *_i32(a,uint32(c+int32(uint32(X)>>(uint(o)%32))&e)+2048)
du= *_i32(a,uint32(c+X&p<<(uint(q)%32))+3072)
Y=cE^(dr+ds^dt+du)^W
dv= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(l)%32))&e)+1024)
dw= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(n)%32))&e))
dx= *_i32(a,uint32(c+int32(uint32(Y)>>(uint(o)%32))&e)+2048)
dy= *_i32(a,uint32(c+Y&p<<(uint(q)%32))+3072)
Z=cD^(dv+dw^dx+dy)^X
dz= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(l)%32))&e)+1024)
dA= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(n)%32))&e))
dB= *_i32(a,uint32(c+int32(uint32(Z)>>(uint(o)%32))&e)+2048)
dC= *_i32(a,uint32(c+Z&p<<(uint(q)%32))+3072)
aa=cC^(dz+dA^dB+dC)^Y
dD= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(l)%32))&e)+1024)
dE= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(n)%32))&e))
dF= *_i32(a,uint32(c+int32(uint32(aa)>>(uint(o)%32))&e)+2048)
dG= *_i32(a,uint32(c+aa&p<<(uint(q)%32))+3072)
ab=cB^(dD+dE^dF+dG)^Z
dH= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(l)%32))&e)+1024)
dI= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(n)%32))&e))
dJ= *_i32(a,uint32(c+int32(uint32(ab)>>(uint(o)%32))&e)+2048)
dK= *_i32(a,uint32(c+ab&p<<(uint(q)%32))+3072)
ac=cA^(dH+dI^dJ+dK)^aa
dL= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(l)%32))&e)+1024)
dM= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(n)%32))&e))
dN= *_i32(a,uint32(c+int32(uint32(ac)>>(uint(o)%32))&e)+2048)
dO= *_i32(a,uint32(c+ac&p<<(uint(q)%32))+3072)
ad=cz^(dL+dM^dN+dO)^ab
dP= *_i32(a,uint32(c+ad&p<<(uint(q)%32))+3072)
dQ= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(o)%32))&e)+2048)
dR= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(l)%32))&e)+1024)
dS= *_i32(a,uint32(c+int32(uint32(ad)>>(uint(n)%32))&e))
dT= *_i32(a,uint32(f)+64)
dU= *_i32(a,uint32(f)+68)
*_i32(a,uint32(am))=dU^ad
*_i32(a,uint32(am)+4)=dT^(dP+(dQ^(dS+dR)))^ac
aF= *_i32(a,uint32(r)+8)
aZ=16
a0= -16711936
an=8
*_i32(a,uint32(s))=int32(uint32((aF^base.I32_rotr(aF,aZ))&a0)>>(uint(an)%32))^base.I32_rotr(aF,an)
aG= *_i32(a,uint32(r)+12)
*_i32(a,uint32(s)+4)=int32(uint32((aG^base.I32_rotr(aG,aZ))&a0)>>(uint(an)%32))^base.I32_rotr(aG,an)
}else{}
a1=s+al
dV=int32(*_u8(a,uint32(a1)))
a2=int32(*_u8(a,uint32(aB)))
*_u8(a,uint32(a1))=uint8(a2)
dW=a2^dV
*_u8(a,uint32(aC))=uint8(dW)
ao=1
a3=(al+ao)&7
a4=aW-ao
if a4!=0{al=a3
aB=aB+ao
aC=aC+ao
aW=a4
continue
}
break
break
}
ap=a3
}
}
*_i32(a,uint32(aM))=ap
m.G0=r+16
aq=aK-t
if uint32(aq)<uint32(t){a5=aq
}else{a5=t
}
if aq!=0{ar=ae+t
as=af+t
at=aq
au=a5
ae=ar
af=as
aK=at
t=au
continue
}
break
break
}
dX= *_i32(a,uint32(u)+12)
a6=dX
}else{a6=aH
}
*_i32(a,uint32(l0)+108)=a6
m.G0=u+16
return 1
}
func Fn22646(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var bR,u,aV,b,aW,aX,s,x,aB,y,aC,aY,aD,t,aE,bS int32
var aZ,bT,e,a0,bU,z,A,aF,aG,a1,aH,a2,a3,v,aI,B int32
var bV,bW,bX,bY,bZ,a4,b0,b1,C,f,g,b2,h,c,b3,i int32
var b4,j,b5,a5,b6,b7,D,b8,b9,ca,cb,a6,cc,E,cd,ce int32
var cf,cg,a7,ch,ci,F,cj,ck,cl,cm,a8,cn,co,G,cp,cq int32
var cr,cs,a9,ct,H,cu,cv,cw,cx,ba,cy,cz,I,cA,cB,cC int32
var cD,bb,cE,cF,J,cG,cH,cI,cJ,bc,cK,K,cL,cM,cN,cO int32
var bd,cP,cQ,L,cR,cS,cT,cU,be,cV,cW,N,cX,cY,cZ,c0 int32
var aJ,c1,O,c2,c3,c4,c5,aK,c6,c7,c8,c9,P,Q,R,da int32
var S,k,db,T,dc,U,dd,bf,de,df,V,dg,dh,di,dj,bg int32
var dk,W,dl,dm,dn,do,bh,dp,dq,X,dr,ds,dt,du,bi,bj int32
var aL,bk,bl,Y,aM,bm,dv,dw,bn,Z,bo,bp,aa,aN,aO,bq int32
var aP,br,bs,w,aQ,ab,dx,dy,dz,dA,dB,bt,dC,dD,ac,l int32
var n,dE,o,d,dF,p,dG,q,dH,bu,dI,dJ,ad,dK,dL,dM int32
var dN,bv,dO,ae,dP,dQ,dR,dS,bw,dT,dU,af,dV,dW,dX,dY int32
var bx,dZ,d0,ag,d1,d2,d3,d4,by,d5,ah,d6,d7,d8,d9,bz int32
var ea,eb,ai,ec,ed,ee,ef,bA,eg,eh,aj,ei,ej,ek,el,bB int32
var em,ak,en,eo,ep,eq,bC,er,es,al,et,eu,ev,ew,bD,ex int32
var ey,am,ez,eA,eB,eC,aR,eD,an,eE,eF,eG,eH,aS,eI,eJ int32
var eK,eL,ao,ap,aq,eM,ar,r,eN,as,eO,at,eP,bE,eQ,eR int32
var au,eS,eT,eU,eV,bF,eW,av,eX,eY,eZ,e0,bG,e1,e2,aw int32
var e3,e4,e5,e6,bH,bI,aT,bJ,bK,ax,aU,bL,e7,bM,e8,ay int32
var bN,bO,az,aA,bP,e9,bQ int32
bR=m.G0
u=bR-16
m.G0=u
aV= *_i32(a,uint32(l0)+108)
*_i32(a,uint32(u)+12)=aV
if l3!=0{b=l0+128
aW=1073741824
if uint32(aW)<=uint32(l3){aX=aW
}else{aX=l3
}
s=l0+32
aB=l1
aC=l2
aD=l3
aE=aX
x=aB
y=aC
aY=aD
t=aE
for{bS=int32(*_u8(a,uint32(l0)+80))
aZ=1
bT=m.G0
e=bT-16
m.G0=e
a0=u+12
bU= *_i32(a,uint32(a0))
z=bU&7
if int32(uint32(bS)>>(uint(aZ)%32))&aZ!=0{if t==0{az=z
}else{A=z
aF=y
aG=x
a1=t
for{if A==0{aH= *_i32(a,uint32(s))
a2=16
a3= -16711936
v=8
*_i32(a,uint32(e)+8)=int32(uint32((aH^base.I32_rotr(aH,a2))&a3)>>(uint(v)%32))^base.I32_rotr(aH,v)
aI= *_i32(a,uint32(s)+4)
*_i32(a,uint32(e)+12)=int32(uint32((aI^base.I32_rotr(aI,a2))&a3)>>(uint(v)%32))^base.I32_rotr(aI,v)
B=e+v
bV= *_i32(a,uint32(b)+88)
bW= *_i32(a,uint32(b)+64)
bX= *_i32(a,uint32(b)+40)
bY= *_i32(a,uint32(b)+16)
bZ= *_i32(a,uint32(B))
a4= *_i32(a,uint32(B)+4)
b0= *_i32(a,uint32(b))
b1= *_i32(a,uint32(b)+4)
C=base.I32_rotl(a4+b0,b1)
f=255
g=2
b2= *_i32(a,uint32(C&f<<(uint(g)%32))+uint32(_consts[116]))
h=6
c=1020
b3= *_i32(a,uint32(int32(uint32(C)>>(uint(h)%32))&c)+uint32(_consts[117]))
i=22
b4= *_i32(a,uint32(int32(uint32(C)>>(uint(i)%32))&c)+uint32(_consts[118]))
j=14
b5= *_i32(a,uint32(int32(uint32(C)>>(uint(j)%32))&c)+uint32(_consts[119]))
a5=bZ^(b2^b3-b4+b5)
b6= *_i32(a,uint32(b)+8)
b7= *_i32(a,uint32(b)+12)
D=base.I32_rotl(a5^b6,b7)
b8= *_i32(a,uint32(int32(uint32(D)>>(uint(j)%32))&c)+uint32(_consts[119]))
b9= *_i32(a,uint32(int32(uint32(D)>>(uint(i)%32))&c)+uint32(_consts[118]))
ca= *_i32(a,uint32(int32(uint32(D)>>(uint(h)%32))&c)+uint32(_consts[117]))
cb= *_i32(a,uint32(D&f<<(uint(g)%32))+uint32(_consts[116]))
a6=b8^(b9+(ca-cb))^a4
cc= *_i32(a,uint32(b)+20)
E=base.I32_rotl(bY-a6,cc)
cd= *_i32(a,uint32(E&f<<(uint(g)%32))+uint32(_consts[116]))
ce= *_i32(a,uint32(int32(uint32(E)>>(uint(h)%32))&c)+uint32(_consts[117]))
cf= *_i32(a,uint32(int32(uint32(E)>>(uint(i)%32))&c)+uint32(_consts[118]))
cg= *_i32(a,uint32(int32(uint32(E)>>(uint(j)%32))&c)+uint32(_consts[119]))
a7=cd+ce^cf-cg^a5
ch= *_i32(a,uint32(b)+24)
ci= *_i32(a,uint32(b)+28)
F=base.I32_rotl(a7+ch,ci)
cj= *_i32(a,uint32(F&f<<(uint(g)%32))+uint32(_consts[116]))
ck= *_i32(a,uint32(int32(uint32(F)>>(uint(h)%32))&c)+uint32(_consts[117]))
cl= *_i32(a,uint32(int32(uint32(F)>>(uint(i)%32))&c)+uint32(_consts[118]))
cm= *_i32(a,uint32(int32(uint32(F)>>(uint(j)%32))&c)+uint32(_consts[119]))
a8=cj^ck-cl+cm^a6
cn= *_i32(a,uint32(b)+32)
co= *_i32(a,uint32(b)+36)
G=base.I32_rotl(a8^cn,co)
cp= *_i32(a,uint32(int32(uint32(G)>>(uint(j)%32))&c)+uint32(_consts[119]))
cq= *_i32(a,uint32(int32(uint32(G)>>(uint(i)%32))&c)+uint32(_consts[118]))
cr= *_i32(a,uint32(int32(uint32(G)>>(uint(h)%32))&c)+uint32(_consts[117]))
cs= *_i32(a,uint32(G&f<<(uint(g)%32))+uint32(_consts[116]))
a9=cp^(cq+(cr-cs))^a7
ct= *_i32(a,uint32(b)+44)
H=base.I32_rotl(bX-a9,ct)
cu= *_i32(a,uint32(H&f<<(uint(g)%32))+uint32(_consts[116]))
cv= *_i32(a,uint32(int32(uint32(H)>>(uint(h)%32))&c)+uint32(_consts[117]))
cw= *_i32(a,uint32(int32(uint32(H)>>(uint(i)%32))&c)+uint32(_consts[118]))
cx= *_i32(a,uint32(int32(uint32(H)>>(uint(j)%32))&c)+uint32(_consts[119]))
ba=cu+cv^cw-cx^a8
cy= *_i32(a,uint32(b)+48)
cz= *_i32(a,uint32(b)+52)
I=base.I32_rotl(ba+cy,cz)
cA= *_i32(a,uint32(I&f<<(uint(g)%32))+uint32(_consts[116]))
cB= *_i32(a,uint32(int32(uint32(I)>>(uint(h)%32))&c)+uint32(_consts[117]))
cC= *_i32(a,uint32(int32(uint32(I)>>(uint(i)%32))&c)+uint32(_consts[118]))
cD= *_i32(a,uint32(int32(uint32(I)>>(uint(j)%32))&c)+uint32(_consts[119]))
bb=cA^cB-cC+cD^a9
cE= *_i32(a,uint32(b)+56)
cF= *_i32(a,uint32(b)+60)
J=base.I32_rotl(bb^cE,cF)
cG= *_i32(a,uint32(int32(uint32(J)>>(uint(j)%32))&c)+uint32(_consts[119]))
cH= *_i32(a,uint32(int32(uint32(J)>>(uint(i)%32))&c)+uint32(_consts[118]))
cI= *_i32(a,uint32(int32(uint32(J)>>(uint(h)%32))&c)+uint32(_consts[117]))
cJ= *_i32(a,uint32(J&f<<(uint(g)%32))+uint32(_consts[116]))
bc=cG^(cH+(cI-cJ))^ba
cK= *_i32(a,uint32(b)+68)
K=base.I32_rotl(bW-bc,cK)
cL= *_i32(a,uint32(K&f<<(uint(g)%32))+uint32(_consts[116]))
cM= *_i32(a,uint32(int32(uint32(K)>>(uint(h)%32))&c)+uint32(_consts[117]))
cN= *_i32(a,uint32(int32(uint32(K)>>(uint(i)%32))&c)+uint32(_consts[118]))
cO= *_i32(a,uint32(int32(uint32(K)>>(uint(j)%32))&c)+uint32(_consts[119]))
bd=cL+cM^cN-cO^bb
cP= *_i32(a,uint32(b)+72)
cQ= *_i32(a,uint32(b)+76)
L=base.I32_rotl(bd+cP,cQ)
cR= *_i32(a,uint32(L&f<<(uint(g)%32))+uint32(_consts[116]))
cS= *_i32(a,uint32(int32(uint32(L)>>(uint(h)%32))&c)+uint32(_consts[117]))
cT= *_i32(a,uint32(int32(uint32(L)>>(uint(i)%32))&c)+uint32(_consts[118]))
cU= *_i32(a,uint32(int32(uint32(L)>>(uint(j)%32))&c)+uint32(_consts[119]))
be=cR^cS-cT+cU^bc
cV= *_i32(a,uint32(b)+80)
cW= *_i32(a,uint32(b)+84)
N=base.I32_rotl(be^cV,cW)
cX= *_i32(a,uint32(int32(uint32(N)>>(uint(j)%32))&c)+uint32(_consts[119]))
cY= *_i32(a,uint32(int32(uint32(N)>>(uint(i)%32))&c)+uint32(_consts[118]))
cZ= *_i32(a,uint32(int32(uint32(N)>>(uint(h)%32))&c)+uint32(_consts[117]))
c0= *_i32(a,uint32(N&f<<(uint(g)%32))+uint32(_consts[116]))
aJ=cX^(cY+(cZ-c0))^bd
c1= *_i32(a,uint32(b)+92)
O=base.I32_rotl(bV-aJ,c1)
c2= *_i32(a,uint32(O&f<<(uint(g)%32))+uint32(_consts[116]))
c3= *_i32(a,uint32(int32(uint32(O)>>(uint(h)%32))&c)+uint32(_consts[117]))
c4= *_i32(a,uint32(int32(uint32(O)>>(uint(i)%32))&c)+uint32(_consts[118]))
c5= *_i32(a,uint32(int32(uint32(O)>>(uint(j)%32))&c)+uint32(_consts[119]))
aK=c2+c3^c4-c5^be
c6= *_i32(a,uint32(b)+128)
if c6!=0{bi=aJ
bj=aK
}else{c7= *_i32(a,uint32(b)+112)
c8= *_i32(a,uint32(b)+96)
c9= *_i32(a,uint32(b)+100)
P=base.I32_rotl(c8+aK,c9)
Q=255
R=2
da= *_i32(a,uint32(P&Q<<(uint(R)%32))+uint32(_consts[116]))
S=6
k=1020
db= *_i32(a,uint32(int32(uint32(P)>>(uint(S)%32))&k)+uint32(_consts[117]))
T=22
dc= *_i32(a,uint32(int32(uint32(P)>>(uint(T)%32))&k)+uint32(_consts[118]))
U=14
dd= *_i32(a,uint32(int32(uint32(P)>>(uint(U)%32))&k)+uint32(_consts[119]))
bf=da^db-dc+dd^aJ
de= *_i32(a,uint32(b)+104)
df= *_i32(a,uint32(b)+108)
V=base.I32_rotl(bf^de,df)
dg= *_i32(a,uint32(int32(uint32(V)>>(uint(U)%32))&k)+uint32(_consts[119]))
dh= *_i32(a,uint32(int32(uint32(V)>>(uint(T)%32))&k)+uint32(_consts[118]))
di= *_i32(a,uint32(int32(uint32(V)>>(uint(S)%32))&k)+uint32(_consts[117]))
dj= *_i32(a,uint32(V&Q<<(uint(R)%32))+uint32(_consts[116]))
bg=dg^(dh+(di-dj))^aK
dk= *_i32(a,uint32(b)+116)
W=base.I32_rotl(c7-bg,dk)
dl= *_i32(a,uint32(W&Q<<(uint(R)%32))+uint32(_consts[116]))
dm= *_i32(a,uint32(int32(uint32(W)>>(uint(S)%32))&k)+uint32(_consts[117]))
dn= *_i32(a,uint32(int32(uint32(W)>>(uint(T)%32))&k)+uint32(_consts[118]))
do= *_i32(a,uint32(int32(uint32(W)>>(uint(U)%32))&k)+uint32(_consts[119]))
bh=dl+dm^dn-do^bf
dp= *_i32(a,uint32(b)+120)
dq= *_i32(a,uint32(b)+124)
X=base.I32_rotl(bh+dp,dq)
dr= *_i32(a,uint32(X&Q<<(uint(R)%32))+uint32(_consts[116]))
ds= *_i32(a,uint32(int32(uint32(X)>>(uint(S)%32))&k)+uint32(_consts[117]))
dt= *_i32(a,uint32(int32(uint32(X)>>(uint(T)%32))&k)+uint32(_consts[118]))
du= *_i32(a,uint32(int32(uint32(X)>>(uint(U)%32))&k)+uint32(_consts[119]))
bi=bh
bj=dr^ds-dt+du^bg
}
*_i32(a,uint32(B))=bj
*_i32(a,uint32(B)+4)=bi
aL= *_i32(a,uint32(e)+8)
bk=16
bl= -16711936
Y=8
*_i32(a,uint32(s))=int32(uint32((aL^base.I32_rotr(aL,bk))&bl)>>(uint(Y)%32))^base.I32_rotr(aL,Y)
aM= *_i32(a,uint32(e)+12)
*_i32(a,uint32(s)+4)=int32(uint32((aM^base.I32_rotr(aM,bk))&bl)>>(uint(Y)%32))^base.I32_rotr(aM,Y)
}else{}
bm=s+A
dv=int32(*_u8(a,uint32(bm)))
dw=int32(*_u8(a,uint32(aF)))
bn=dv^dw
*_u8(a,uint32(aG))=uint8(bn)
*_u8(a,uint32(bm))=uint8(bn)
Z=1
bo=(A+Z)&7
bp=a1-Z
if bp!=0{A=bo
aF=aF+Z
aG=aG+Z
a1=bp
continue
}
break
break
}
az=bo
}
}else{if t==0{az=z
}else{aa=z
aN=y
aO=x
bq=t
for{if aa==0{aP= *_i32(a,uint32(s))
br=16
bs= -16711936
w=8
*_i32(a,uint32(e)+8)=int32(uint32((aP^base.I32_rotr(aP,br))&bs)>>(uint(w)%32))^base.I32_rotr(aP,w)
aQ= *_i32(a,uint32(s)+4)
*_i32(a,uint32(e)+12)=int32(uint32((aQ^base.I32_rotr(aQ,br))&bs)>>(uint(w)%32))^base.I32_rotr(aQ,w)
ab=e+w
dx= *_i32(a,uint32(b)+88)
dy= *_i32(a,uint32(b)+64)
dz= *_i32(a,uint32(b)+40)
dA= *_i32(a,uint32(b)+16)
dB= *_i32(a,uint32(ab))
bt= *_i32(a,uint32(ab)+4)
dC= *_i32(a,uint32(b))
dD= *_i32(a,uint32(b)+4)
ac=base.I32_rotl(bt+dC,dD)
l=255
n=2
dE= *_i32(a,uint32(ac&l<<(uint(n)%32))+uint32(_consts[116]))
o=6
d=1020
dF= *_i32(a,uint32(int32(uint32(ac)>>(uint(o)%32))&d)+uint32(_consts[117]))
p=22
dG= *_i32(a,uint32(int32(uint32(ac)>>(uint(p)%32))&d)+uint32(_consts[118]))
q=14
dH= *_i32(a,uint32(int32(uint32(ac)>>(uint(q)%32))&d)+uint32(_consts[119]))
bu=dB^(dE^dF-dG+dH)
dI= *_i32(a,uint32(b)+8)
dJ= *_i32(a,uint32(b)+12)
ad=base.I32_rotl(bu^dI,dJ)
dK= *_i32(a,uint32(int32(uint32(ad)>>(uint(q)%32))&d)+uint32(_consts[119]))
dL= *_i32(a,uint32(int32(uint32(ad)>>(uint(p)%32))&d)+uint32(_consts[118]))
dM= *_i32(a,uint32(int32(uint32(ad)>>(uint(o)%32))&d)+uint32(_consts[117]))
dN= *_i32(a,uint32(ad&l<<(uint(n)%32))+uint32(_consts[116]))
bv=dK^(dL+(dM-dN))^bt
dO= *_i32(a,uint32(b)+20)
ae=base.I32_rotl(dA-bv,dO)
dP= *_i32(a,uint32(ae&l<<(uint(n)%32))+uint32(_consts[116]))
dQ= *_i32(a,uint32(int32(uint32(ae)>>(uint(o)%32))&d)+uint32(_consts[117]))
dR= *_i32(a,uint32(int32(uint32(ae)>>(uint(p)%32))&d)+uint32(_consts[118]))
dS= *_i32(a,uint32(int32(uint32(ae)>>(uint(q)%32))&d)+uint32(_consts[119]))
bw=dP+dQ^dR-dS^bu
dT= *_i32(a,uint32(b)+24)
dU= *_i32(a,uint32(b)+28)
af=base.I32_rotl(bw+dT,dU)
dV= *_i32(a,uint32(af&l<<(uint(n)%32))+uint32(_consts[116]))
dW= *_i32(a,uint32(int32(uint32(af)>>(uint(o)%32))&d)+uint32(_consts[117]))
dX= *_i32(a,uint32(int32(uint32(af)>>(uint(p)%32))&d)+uint32(_consts[118]))
dY= *_i32(a,uint32(int32(uint32(af)>>(uint(q)%32))&d)+uint32(_consts[119]))
bx=dV^dW-dX+dY^bv
dZ= *_i32(a,uint32(b)+32)
d0= *_i32(a,uint32(b)+36)
ag=base.I32_rotl(bx^dZ,d0)
d1= *_i32(a,uint32(int32(uint32(ag)>>(uint(q)%32))&d)+uint32(_consts[119]))
d2= *_i32(a,uint32(int32(uint32(ag)>>(uint(p)%32))&d)+uint32(_consts[118]))
d3= *_i32(a,uint32(int32(uint32(ag)>>(uint(o)%32))&d)+uint32(_consts[117]))
d4= *_i32(a,uint32(ag&l<<(uint(n)%32))+uint32(_consts[116]))
by=d1^(d2+(d3-d4))^bw
d5= *_i32(a,uint32(b)+44)
ah=base.I32_rotl(dz-by,d5)
d6= *_i32(a,uint32(ah&l<<(uint(n)%32))+uint32(_consts[116]))
d7= *_i32(a,uint32(int32(uint32(ah)>>(uint(o)%32))&d)+uint32(_consts[117]))
d8= *_i32(a,uint32(int32(uint32(ah)>>(uint(p)%32))&d)+uint32(_consts[118]))
d9= *_i32(a,uint32(int32(uint32(ah)>>(uint(q)%32))&d)+uint32(_consts[119]))
bz=d6+d7^d8-d9^bx
ea= *_i32(a,uint32(b)+48)
eb= *_i32(a,uint32(b)+52)
ai=base.I32_rotl(bz+ea,eb)
ec= *_i32(a,uint32(ai&l<<(uint(n)%32))+uint32(_consts[116]))
ed= *_i32(a,uint32(int32(uint32(ai)>>(uint(o)%32))&d)+uint32(_consts[117]))
ee= *_i32(a,uint32(int32(uint32(ai)>>(uint(p)%32))&d)+uint32(_consts[118]))
ef= *_i32(a,uint32(int32(uint32(ai)>>(uint(q)%32))&d)+uint32(_consts[119]))
bA=ec^ed-ee+ef^by
eg= *_i32(a,uint32(b)+56)
eh= *_i32(a,uint32(b)+60)
aj=base.I32_rotl(bA^eg,eh)
ei= *_i32(a,uint32(int32(uint32(aj)>>(uint(q)%32))&d)+uint32(_consts[119]))
ej= *_i32(a,uint32(int32(uint32(aj)>>(uint(p)%32))&d)+uint32(_consts[118]))
ek= *_i32(a,uint32(int32(uint32(aj)>>(uint(o)%32))&d)+uint32(_consts[117]))
el= *_i32(a,uint32(aj&l<<(uint(n)%32))+uint32(_consts[116]))
bB=ei^(ej+(ek-el))^bz
em= *_i32(a,uint32(b)+68)
ak=base.I32_rotl(dy-bB,em)
en= *_i32(a,uint32(ak&l<<(uint(n)%32))+uint32(_consts[116]))
eo= *_i32(a,uint32(int32(uint32(ak)>>(uint(o)%32))&d)+uint32(_consts[117]))
ep= *_i32(a,uint32(int32(uint32(ak)>>(uint(p)%32))&d)+uint32(_consts[118]))
eq= *_i32(a,uint32(int32(uint32(ak)>>(uint(q)%32))&d)+uint32(_consts[119]))
bC=en+eo^ep-eq^bA
er= *_i32(a,uint32(b)+72)
es= *_i32(a,uint32(b)+76)
al=base.I32_rotl(bC+er,es)
et= *_i32(a,uint32(al&l<<(uint(n)%32))+uint32(_consts[116]))
eu= *_i32(a,uint32(int32(uint32(al)>>(uint(o)%32))&d)+uint32(_consts[117]))
ev= *_i32(a,uint32(int32(uint32(al)>>(uint(p)%32))&d)+uint32(_consts[118]))
ew= *_i32(a,uint32(int32(uint32(al)>>(uint(q)%32))&d)+uint32(_consts[119]))
bD=et^eu-ev+ew^bB
ex= *_i32(a,uint32(b)+80)
ey= *_i32(a,uint32(b)+84)
am=base.I32_rotl(bD^ex,ey)
ez= *_i32(a,uint32(int32(uint32(am)>>(uint(q)%32))&d)+uint32(_consts[119]))
eA= *_i32(a,uint32(int32(uint32(am)>>(uint(p)%32))&d)+uint32(_consts[118]))
eB= *_i32(a,uint32(int32(uint32(am)>>(uint(o)%32))&d)+uint32(_consts[117]))
eC= *_i32(a,uint32(am&l<<(uint(n)%32))+uint32(_consts[116]))
aR=ez^(eA+(eB-eC))^bC
eD= *_i32(a,uint32(b)+92)
an=base.I32_rotl(dx-aR,eD)
eE= *_i32(a,uint32(an&l<<(uint(n)%32))+uint32(_consts[116]))
eF= *_i32(a,uint32(int32(uint32(an)>>(uint(o)%32))&d)+uint32(_consts[117]))
eG= *_i32(a,uint32(int32(uint32(an)>>(uint(p)%32))&d)+uint32(_consts[118]))
eH= *_i32(a,uint32(int32(uint32(an)>>(uint(q)%32))&d)+uint32(_consts[119]))
aS=eE+eF^eG-eH^bD
eI= *_i32(a,uint32(b)+128)
if eI!=0{bH=aR
bI=aS
}else{eJ= *_i32(a,uint32(b)+112)
eK= *_i32(a,uint32(b)+96)
eL= *_i32(a,uint32(b)+100)
ao=base.I32_rotl(eK+aS,eL)
ap=255
aq=2
eM= *_i32(a,uint32(ao&ap<<(uint(aq)%32))+uint32(_consts[116]))
ar=6
r=1020
eN= *_i32(a,uint32(int32(uint32(ao)>>(uint(ar)%32))&r)+uint32(_consts[117]))
as=22
eO= *_i32(a,uint32(int32(uint32(ao)>>(uint(as)%32))&r)+uint32(_consts[118]))
at=14
eP= *_i32(a,uint32(int32(uint32(ao)>>(uint(at)%32))&r)+uint32(_consts[119]))
bE=eM^eN-eO+eP^aR
eQ= *_i32(a,uint32(b)+104)
eR= *_i32(a,uint32(b)+108)
au=base.I32_rotl(bE^eQ,eR)
eS= *_i32(a,uint32(int32(uint32(au)>>(uint(at)%32))&r)+uint32(_consts[119]))
eT= *_i32(a,uint32(int32(uint32(au)>>(uint(as)%32))&r)+uint32(_consts[118]))
eU= *_i32(a,uint32(int32(uint32(au)>>(uint(ar)%32))&r)+uint32(_consts[117]))
eV= *_i32(a,uint32(au&ap<<(uint(aq)%32))+uint32(_consts[116]))
bF=eS^(eT+(eU-eV))^aS
eW= *_i32(a,uint32(b)+116)
av=base.I32_rotl(eJ-bF,eW)
eX= *_i32(a,uint32(av&ap<<(uint(aq)%32))+uint32(_consts[116]))
eY= *_i32(a,uint32(int32(uint32(av)>>(uint(ar)%32))&r)+uint32(_consts[117]))
eZ= *_i32(a,uint32(int32(uint32(av)>>(uint(as)%32))&r)+uint32(_consts[118]))
e0= *_i32(a,uint32(int32(uint32(av)>>(uint(at)%32))&r)+uint32(_consts[119]))
bG=eX+eY^eZ-e0^bE
e1= *_i32(a,uint32(b)+120)
e2= *_i32(a,uint32(b)+124)
aw=base.I32_rotl(bG+e1,e2)
e3= *_i32(a,uint32(aw&ap<<(uint(aq)%32))+uint32(_consts[116]))
e4= *_i32(a,uint32(int32(uint32(aw)>>(uint(ar)%32))&r)+uint32(_consts[117]))
e5= *_i32(a,uint32(int32(uint32(aw)>>(uint(as)%32))&r)+uint32(_consts[118]))
e6= *_i32(a,uint32(int32(uint32(aw)>>(uint(at)%32))&r)+uint32(_consts[119]))
bH=bG
bI=e3^e4-e5+e6^bF
}
*_i32(a,uint32(ab))=bI
*_i32(a,uint32(ab)+4)=bH
aT= *_i32(a,uint32(e)+8)
bJ=16
bK= -16711936
ax=8
*_i32(a,uint32(s))=int32(uint32((aT^base.I32_rotr(aT,bJ))&bK)>>(uint(ax)%32))^base.I32_rotr(aT,ax)
aU= *_i32(a,uint32(e)+12)
*_i32(a,uint32(s)+4)=int32(uint32((aU^base.I32_rotr(aU,bJ))&bK)>>(uint(ax)%32))^base.I32_rotr(aU,ax)
}else{}
bL=s+aa
e7=int32(*_u8(a,uint32(bL)))
bM=int32(*_u8(a,uint32(aN)))
*_u8(a,uint32(bL))=uint8(bM)
e8=bM^e7
*_u8(a,uint32(aO))=uint8(e8)
ay=1
bN=(aa+ay)&7
bO=bq-ay
if bO!=0{aa=bN
aN=aN+ay
aO=aO+ay
bq=bO
continue
}
break
break
}
az=bN
}
}
*_i32(a,uint32(a0))=az
m.G0=e+16
aA=aY-t
if uint32(aA)<uint32(t){bP=aA
}else{bP=t
}
if aA!=0{aB=x+t
aC=y+t
aD=aA
aE=bP
x=aB
y=aC
aY=aD
t=aE
continue
}
break
break
}
e9= *_i32(a,uint32(u)+12)
bQ=e9
}else{bQ=aV
}
*_i32(a,uint32(l0)+108)=bQ
m.G0=u+16
return 1
}
func Fn22920(m*base.Module,l0 int32)int32{a:=m.M
var l,z,g,c,A,n,B,o,C,h,D,E,F,G,p,H int32
var q,I,r,s,i,J,t,u,b,k,K,L,N,O,P,Q int32
var R,S,T,U,V,j,v,W,e,X,d,Y,Z,aa,w,x int32
var ab,y,ac,ad,ae,af,f int32
var ag,ah,ai,aj,ak,al,am,an,ao int64
_=ad
l=0
z=m.G0
g=z-240
m.G0=g
c= *_i32(a,uint32(l0))
if l0!=0{goto d
}
n=l
e:B=int32(*_u8(a,uint32(l0)+150))
o=Fn22900(m,c,n,-1,B,l0,g+4,0)
a=m.M
C=m.ExcPending
if C!=0{goto b
}
switch o{case 0:goto f
default:f=o
case 7:goto g
}
a:m.G0=g+240
return f
f:u=g+8
b= *_i32(a,uint32(g)+4)
k=232
base.MemoryCopy(m,u,b,k)
base.MemoryCopy(m,b,l0,k)
base.MemoryCopy(m,l0,u,k)
K= *_i32(a,uint32(b)+8)
L= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(b)+8)=L
N= *_i32(a,uint32(b)+4)
O= *_i32(a,uint32(l0)+4)
*_i32(a,uint32(b)+4)=O
P= *_i32(a,uint32(b)+200)
Q= *_i32(a,uint32(l0)+200)
*_i32(a,uint32(b)+200)=Q
R= *_i32(a,uint32(b)+220)
*_i32(a,uint32(l0)+220)=R
S=int32(*_u8(a,uint32(b)+150))
*_u8(a,uint32(l0)+150)=uint8(S)
*_i32(a,uint32(l0)+8)=K
*_i32(a,uint32(l0)+4)=N
*_i32(a,uint32(l0)+200)=P
ag= *_i64(a,uint32(b)+164)
*_i64(a,uint32(l0)+164)=ag
ah= *_i64(a,uint32(b)+172)
*_i64(a,uint32(l0)+172)=ah
ai= *_i64(a,uint32(b)+180)
*_i64(a,uint32(l0)+180)=ai
aj= *_i64(a,uint32(b)+188)
*_i64(a,uint32(l0)+188)=aj
T= *_i32(a,uint32(b)+196)
*_i32(a,uint32(l0)+196)=T
U= *_i32(a,uint32(l0)+184)
*_i32(a,uint32(l0)+184)=U+1
V=int32(*_i16(a,uint32(b)+16))
if 0<V{goto h
}
i:y=0
*_i32(a,uint32(b)+36)=y
ac=int32(*_u8(a,uint32(b)+151))
if ac!=0{goto j
}
c:Fn22850(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
f=y
goto a
g:h=7
D=int32(*_u8(a,uint32(c)+87))
if D!=0{f=h
goto a
}
E=int32(*_u8(a,uint32(c)+88))
if E!=0{f=h
goto a
}
F=1
*_u8(a,uint32(c)+87)=uint8(F)
G= *_i32(a,uint32(c)+200)
if 0<G{goto k
}
l:p=0
*_u16(a,uint32(c)+308)=uint16(p)
H= *_i32(a,uint32(c)+304)
*_i32(a,uint32(c)+304)=H+1
q= *_i32(a,uint32(c)+268)
if q==p{f=h
goto a
}
Fn22913(m,q,8402340,0)
a=m.M
I=m.ExcPending
if I!=0{goto b
}
r= *_i32(a,uint32(c)+268)
*_i32(a,uint32(r)+12)=7
s= *_i32(a,uint32(r)+168)
if s==0{f=h
goto a
}
i=s
m: *_i32(a,uint32(i)+12)=7
J= *_i32(a,uint32(i)+40)
*_i32(a,uint32(i)+40)=J+1
t= *_i32(a,uint32(i)+168)
if t!=0{i=t
goto m
}
f=h
goto a
d:A= *_i32(a,uint32(l0)+200)
n=A
goto e
b:return 0
k: *_i32(a,uint32(c)+296)=1
goto l
h:j=0
v=l
n:W= *_i32(a,uint32(b)+100)
e=W+j
X= *_i32(a,uint32(l0)+100)
d=X+j
Y=int32(*_u8(a,uint32(d+17)))
if Y&144==0{goto o
}
p:Fn22978(m,d)
a=m.M
aa=m.ExcPending
if aa!=0{goto b
}
q:ak= *_i64(a,uint32(e)+32)
*_i64(a,uint32(d)+32)=ak
al= *_i64(a,uint32(e)+24)
*_i64(a,uint32(d)+24)=al
am= *_i64(a,uint32(e)+16)
*_i64(a,uint32(d)+16)=am
an= *_i64(a,uint32(e)+8)
*_i64(a,uint32(d)+8)=an
ao= *_i64(a,uint32(e))
*_i64(a,uint32(d))=ao
*_i32(a,uint32(e+24))=0
w=1
*_u16(a,uint32(e+16))=uint16(w)
x=v+w
ab=int32(*_i16(a,uint32(b)+16))
if x<ab{j=j+40
v=x
goto n
}
goto i
o:Z= *_i32(a,uint32(d+24))
if Z==0{goto q
}
goto p
j:ad=Fn22911(m,b)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
goto c
goto c
}
func Fn23302(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var j,b,K,x,L,y,N,f,O,u,P,Q,z,v,A,R int32
var d,B,C,S,D,T,w,E,U,F,G,V,W,X,g,Y int32
var k,p,Z,aa,c,ab,ac,h,ad,q,e,ae,af,ag,r,ah int32
var ai,H,aj,ak,al,s,i,am,t,an,ao,ap,aq,ar,l,as int32
var n int32
var at,I,au,o,av,J,aw int64
j=m.G0
b=j+ -64
m.G0=b
K=int32(*_u16(a,uint32(l2)+18))
x=l1+K
L= *_i32(a,uint32(l0)+60)
if uint32(L)<uint32(x){goto e
}
f= *_i32(a,uint32(l0)+52)
O= *_i32(a,uint32(f)+40)
u=O-4
P= *_i32(a,uint32(l2)+12)
Q=int32(*_u16(a,uint32(l2)+16))
z=u+P+(Q^ -1)
if uint32(u)<=uint32(z){goto f
}
g:n=0
b:m.G0=b- -64
return n
e: *_i32(a,uint32(b)+8)=9116851
*_i32(a,uint32(b)+4)=80221
*_i32(a,uint32(b))=8713303
y=11
Fn22847(m,y,9158234,b)
a=m.M
N=m.ExcPending
if N==0{n=y
goto b
}
a:return 0
f:v= *_i32(a,uint32(x-4))
A=8
R=base.I32_div_u_s(z,u)
d=int32(uint32((v^base.I32_rotr(v,int32(16)))&-16711936)>>(uint(A)%32))^base.I32_rotr(v,A)
B=R
h:C=0
*_i32(a,uint32(b)+60)=C
*_i32(a,uint32(b)+56)=C
if 2<=uint32(d){goto i
}
j: *_i32(a,uint32(b)+24)=9116851
*_i32(a,uint32(b)+20)=80238
*_i32(a,uint32(b)+16)=8713303
D=11
Fn22847(m,D,9158234,j+-48)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
n=D
goto b
k:w=B-1
if w!=0{goto l
}
m:G= *_i32(a,uint32(f))
V= *_i32(a,uint32(G)+228)
W= *_i32(a,uint32(V)+52)
X= *(*int32)(unsafe.Add(a,_consts[120]))
g=m.T0[X].(func(*base.Module,int32,int32,int32)int32)(m,W,d,0)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g==0{goto d
}
k= *_i32(a,uint32(G)+228)
p= *_i32(a,uint32(g)+4)
Z= *_i32(a,uint32(p))
if Z!=0{goto n
}
aa= *_i32(a,uint32(g)+4)
c=aa
o:o=0
*_i64(a,uint32(c)+40)=o
*_i64(a,uint32(c)+32)=o
*_i64(a,uint32(c)+24)=o
*_i64(a,uint32(c)+16)=o
ab= *_i32(a,uint32(g))
*_i64(a,uint32(c)+48)=o
*_i32(a,uint32(c))=g
*_i32(a,uint32(c)+12)=k
*_i32(a,uint32(c)+8)=c+48
ac=1
*_u16(a,uint32(c)+28)=uint16(ac)
*_i32(a,uint32(c)+24)=d
*_i32(a,uint32(c)+4)=ab
h= *_i32(a,uint32(g)+4)
ad= *_i32(a,uint32(h))
if ad==0{c=h
goto o
}
av= *_i64(a,uint32(k)+16)
J=1
*_i64(a,uint32(k)+16)=av+J
aw= *_i64(a,uint32(h)+32)
*_i64(a,uint32(h)+32)=aw+J
if h==0{goto d
}
q=h
p:e= *_i32(a,uint32(q)+8)
ae= *_i32(a,uint32(e)+4)
if ae!=d{goto q
}
r: *_i32(a,uint32(b)+56)=e
r=e
s:ah= *_i32(a,uint32(r)+72)
ai= *_i32(a,uint32(ah)+32)
if ai!=1{goto t
}
ak=Fn23266(m,f,r,d)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
s=ak
u:i= *_i32(a,uint32(r)+72)
if i==0{l=s
goto c
}
am=int32(*_u8(a,uint32(i)+28))
if am&32!=0{goto v
}
Fn22906(m,i)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
l=s
c:if l!=0{n=l
goto b
}
as= *_i32(a,uint32(b)+60)
if w!=0{d=as
B=w
goto h
}
goto g
i:S= *_i32(a,uint32(f)+48)
if uint32(d)<=uint32(S){goto k
}
goto j
d:aq=Fn23266(m,f,0,d)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
l=aq
goto c
l:E=Fn23216(m,f,d,j+-8,j+-4)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if E!=0{n=E
goto b
}
F= *_i32(a,uint32(b)+56)
if F!=0{r=F
goto s
}
goto m
n:at= *_i64(a,uint32(k)+16)
I=1
*_i64(a,uint32(k)+16)=at+I
au= *_i64(a,uint32(p)+32)
*_i64(a,uint32(p)+32)=au+I
q=p
goto p
q: *_i32(a,uint32(e)+72)=q
*_i32(a,uint32(e)+52)=f
af=0
*_u8(a,uint32(e)+9)=uint8(af)
*_i32(a,uint32(e)+4)=d
ag= *_i32(a,uint32(q)+4)
*_i32(a,uint32(e)+56)=ag
goto r
t: *_i32(a,uint32(b)+40)=9116851
*_i32(a,uint32(b)+36)=80258
*_i32(a,uint32(b)+32)=8713303
H=11
Fn22847(m,H,9158234,j+-32)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
s=H
goto u
v:t= *_i32(a,uint32(i)+20)
an= *_i32(a,uint32(t)+144)
*_i32(a,uint32(t)+144)=i
*_i32(a,uint32(i)+16)=an
ao= *_i32(a,uint32(t)+128)
*_i32(a,uint32(t)+128)=ao-1
l=s
goto c
}
func Fn23481(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var I,J,K,n,v,e,b,L,w,o,N,f,g,h,x,y int32
var O,z,A,B,P,C,p,Q,c,q,D,r,s,t,E,R int32
var S,F,i,u,G,T,U,j,d,V,W,X,Y,Z,aa,ab int32
var H,ac,ad,ae,af,ag,ah,ai,aj,ak,al,k,l,am int32
_,_=ag,ai
I=m.G0
J=m.G4
if I-J<65536{goto j
}
K=m.G0
m.G0=K-32
n= -1
if l1==0{k=n
goto a
}
v= *_i32(a,uint32(l1))
if v==0{k=n
goto a
}
e= *_i32(a,uint32(l1)+4)
b=Fn22872(m,l0,base.I64_extend_i32_u(e)+1)
a=m.M
L=m.ExcPending
if L!=0{goto b
}
if b==0{k=n
goto a
}
if e!=0{goto k
}
l:w=0
*_u8(a,uint32(e+b))=uint8(w)
o=int32(*_u8(a,uint32(b)))
N=int32(*_i8(a,uint32(o)+uint32(_consts[121])))
if N<w{goto m
}
n:C= *_i32(a,uint32(l0)+20)
p=C-1
if C<=0{goto o
}
Q= *_i32(a,uint32(l0)+16)
c=p
q=Q+p<<4
p:D= *_i32(a,uint32(q))
if D==0{goto e
}
r=D
s=b
q:t=int32(*_u8(a,uint32(r)))
E=int32(*_u8(a,uint32(s)))
if t==E{goto r
}
R=int32(*_u8(a,uint32(t)+uint32(_consts[122])))
S=int32(*_u8(a,uint32(E)+uint32(_consts[122])))
if R!=S{goto e
}
s:F=1
r=r+F
s=s+F
goto q
j:base.Wasm_trap_unreachable()
for{}
c:am=m.G0
m.G0=am+32
return l
a:l=k
goto c
b:return 0
k:base.MemoryCopy(m,b,v,e)
goto l
m:if o==91{goto t
}
f=o
u:g=1
h=b
v:x=int32(*_u8(a,uint32(g+b)))
if f==x{goto w
}
z=g
A=x
x: *_u8(a,uint32(h))=uint8(A)
B=1
g=z+B
h=h+B
goto v
t:f=93
goto u
y:P=0
*_u8(a,uint32(h))=uint8(P)
goto n
w:y=g+1
O=int32(*_u8(a,uint32(b+y)))
if f!=O{goto y
}
z=y
A=f
goto x
f:ac= *(*int32)(unsafe.Add(a,_consts[123]))
if ac!=0{goto z
}
A:ak= *(*int32)(unsafe.Add(a,_consts[124]))
m.T0[ak].(func(*base.Module,int32))(m,b)
a=m.M
al=m.ExcPending
if al!=0{goto b
}
k=H
goto a
g:V= *_i32(a,uint32(l0)+356)
if uint32(V)<=uint32(b){goto h
}
W= *_i32(a,uint32(l0)+348)
if uint32(W)<=uint32(b){goto B
}
Y= *_i32(a,uint32(l0)+352)
if uint32(b)<uint32(Y){goto h
}
Z= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(b))=Z
*_i32(a,uint32(l0)+336)=b
l=d
goto c
o:d=p
goto g
C:if l0==0{H=j
goto f
}
d=j
goto g
d:goto C
e:if c!=0{goto i
}
i=0
D:u=int32(*_u8(a,uint32(i)+uint32(_consts[125])))
G=int32(*_u8(a,uint32(i+b)))
if u==G{goto E
}
T=int32(*_u8(a,uint32(u)+uint32(_consts[122])))
U=int32(*_u8(a,uint32(G)+uint32(_consts[122])))
if T!=U{goto i
}
F:i=i+1
goto D
r:if t!=0{goto s
}
j=c
goto d
i:if 0<c{c=c-1
q=q-16
goto p
}
j= -1
goto d
E:if u!=0{goto F
}
j=0
goto d
h:aa= *_i32(a,uint32(l0)+528)
if aa==0{H=d
goto f
}
Fn22852(m,l0,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto b
}
l=d
goto c
B:X= *_i32(a,uint32(l0)+344)
*_i32(a,uint32(b))=X
*_i32(a,uint32(l0)+344)=b
l=d
goto c
z:ad= *(*int32)(unsafe.Add(a,_consts[126]))
ae=m.T0[ad].(func(*base.Module,int32)int32)(m,b)
a=m.M
af=m.ExcPending
if af!=0{goto b
}
ag=28166848
ah= *(*int32)(unsafe.Add(a,_consts[127]))
*(*int32)(unsafe.Add(a,_consts[127]))=ah-ae
ai=28166884
aj= *(*int32)(unsafe.Add(a,_consts[128]))
*(*int32)(unsafe.Add(a,_consts[128]))=aj-1
goto A
}
func Fn23736(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var v,w,f,x,e,y,z,A,k,b,B,C,D,o,E,c int32
var F,G,p,H,I,J,q,K,L,N,O,P,d,Q,R,r int32
var S,T,U,s,t,u,V,l,W,X,Y,n,Z,aa,ab int32
var g,h,i,j int64
v=l4
w=m.G0
f=w-16
m.G0=f
x= *_i32(a,uint32(l0))
e= *_i32(a,uint32(x))
y= *_i32(a,uint32(e))
*_i32(a,uint32(f)+12)=0
z=Fn23570(m,l2,f+12,e)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
k= *_i32(a,uint32(f)+12)
b=Fn22872(m,y,52)
a=m.M
B=m.ExcPending
if B!=0{goto a
}
if z==0{goto d
}
if k<0{goto d
}
if b==0{goto b
}
g=0
*_i64(a,uint32(b)+8)=g
*_i64(a,uint32(b)+32)=g
*_i64(a,uint32(b))=g
*_i64(a,uint32(b)+24)=g
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=g
*_i64(a,uint32(b)+16)=g
*_i32(a,uint32(b)+8)=k
C=65535
*_u16(a,uint32(b)+34)=uint16(C)
D=156
*_u8(a,uint32(b))=uint8(D)
if k!=0{goto f
}
o=545261568
g: *_i32(a,uint32(b)+4)=o
*_i32(a,uint32(b)+24)=1
E= *_i32(a,uint32(e))
c=Fn22872(m,E,52)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
if c!=0{goto h
}
K= *_i32(a,uint32(e))
Fn22853(m,K,b)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
b:m.G0=f+16
return
a:return
i:aa= *_i32(a,uint32(e))
Fn22853(m,aa,b)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
goto b
c:W=Fn23706(m,l0,l,3)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y= *_i32(a,uint32(l0)+24)
n=Y+W*48
*_i32(a,uint32(n)+20)=l3
*_u8(a,uint32(n)+15)=uint8(v)
Z=64
*_u16(a,uint32(n)+12)=uint16(Z)
goto b
e: *_i32(a,uint32(f))=t
Fn22913(m,e,9538071,f)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
l=u
goto c
d:if b==0{goto b
}
i=0
*_i64(a,uint32(b)+32)=i
*_i64(a,uint32(b))=i
*_i64(a,uint32(b)+24)=i
*_i32(a,uint32(b)+48)=0
*_i64(a,uint32(b)+40)=i
*_i64(a,uint32(b)+16)=i
*_i64(a,uint32(b)+8)=i
N=65535
*_u16(a,uint32(b)+34)=uint16(N)
O=176
*_u8(a,uint32(b))=uint8(O)
*_i32(a,uint32(b)+28)=l1
*_i32(a,uint32(b)+24)=1
P= *_i32(a,uint32(e))
d=Fn22872(m,P,52)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
if d==0{goto i
}
*_i32(a,uint32(d)+48)=0
j=0
*_i64(a,uint32(d)+40)=j
*_i64(a,uint32(d)+32)=j
*_i64(a,uint32(d)+24)=j
*_i64(a,uint32(d)+16)=j
*_i64(a,uint32(d)+8)=j
*_i64(a,uint32(d))=j
R= *_i32(a,uint32(b)+4)
*_i32(a,uint32(d)+4)=R&4194824
r= *_i32(a,uint32(b)+24)
*_i32(a,uint32(d)+24)=r+1
S=65535
*_u16(a,uint32(d)+34)=uint16(S)
T=47
*_u8(a,uint32(d))=uint8(T)
*_i32(a,uint32(d)+16)=b
U= *_i32(a,uint32(e))
s= *_i32(a,uint32(U)+132)
if r<s{l=d
goto c
}
t=s
u=d
goto e
f:o=276826112
goto g
h: *_i32(a,uint32(c)+48)=0
h=0
*_i64(a,uint32(c)+40)=h
*_i64(a,uint32(c)+32)=h
*_i64(a,uint32(c)+24)=h
*_i64(a,uint32(c)+16)=h
*_i64(a,uint32(c)+8)=h
*_i64(a,uint32(c))=h
G= *_i32(a,uint32(b)+4)
*_i32(a,uint32(c)+4)=G&4194824
p= *_i32(a,uint32(b)+24)
*_i32(a,uint32(c)+24)=p+1
H=65535
*_u16(a,uint32(c)+34)=uint16(H)
I=47
*_u8(a,uint32(c))=uint8(I)
*_i32(a,uint32(c)+16)=b
J= *_i32(a,uint32(e))
q= *_i32(a,uint32(J)+132)
if q<=p{t=q
u=c
goto e
}
l=c
goto c
}
func Fn24092(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var a4,k,C,b,U,D,V,W,X,e,E,Y,Z,aa,F,ab int32
var n,ac,r,ad,G,ae,af,H,s,ag,ah,ai,aj,ak,al,a5 int32
var am,f,a6,l,t,u,c,an,I,ao,ap,aq,g,J,ar,as int32
var at,K,au,o,av,v,aw,L,ax,ay,N,w,az,aA,aB,aC int32
var aD,aE,a7,aF,h,a8,x,y,aG,d,aH,O,aI,aJ,aK,i int32
var P,aL,aM,aN,Q,aO,p,aP,z,aQ,R,aR,aS,S,A,aT int32
var aU,aV,aW,aX,aY,a9,aZ,j,ba,q,B,a0,a1,T int32
var a2,a3 int64
a4=m.G0
k=a4-16
m.G0=k
C= *_i32(a,uint32(l2))
if l1<=C{goto h
}
b=l0+C
U=int32(*_i8(a,uint32(b)))
D=U&255
a2= *_i64(a,uint32(l3))
if 0<=U{goto i
}
V=int32(*_i8(a,uint32(b)+1))
W=V&255
if 0<=V{goto j
}
X=int32(*_i8(a,uint32(b)+2))
if 0<=X{goto k
}
e=k+8
E=int32(*_i8(a,uint32(b)))
if 0<=E{goto l
}
Y=255
Z=E&Y
aa=int32(*_i8(a,uint32(b)+1))
F=aa&Y
if 0<=aa{goto m
}
ab=int32(*_i8(a,uint32(b)+2))
n=(ab&127|Z<<14)&2080895
if 0<=ab{goto n
}
ac=int32(*_i8(a,uint32(b)+3))
r=(F<<14|ac&127)&2080895
if 0<=ac{goto o
}
ad=int32(*_u8(a,uint32(b)+4))
G=ad|n<<14
ae=base.I32_extend8_s(ad)
if 0<=ae{goto p
}
af=int32(*_i8(a,uint32(b)+5))
H=af&255|r<<14
s=r|n<<7
if 0<=af{goto q
}
ag=int32(*_i8(a,uint32(b)+6))
ah=ag&255|G<<14
if 0<=ag{goto r
}
aj=int32(*_i8(a,uint32(b)+7))
ak=aj&255|H<<14
al=ah&2080895
if 0<=aj{goto s
}
a5=int32(*_u8(a,uint32(b)+8))
am=15
*_i64(a,uint32(e))=base.I64_extend_i32_u(ak<<8&532709120|(a5|al<<(uint(am)%32)))|base.I64_extend_i32_u(int32(uint32(ae)>>3)&am|s<<4)<<32
f=9
a:a6= *_i32(a,uint32(k)+8)
l=a6&2147483647
t=f
d:u=t+C
if uint32(l)<=1{goto t
}
a1=u
a3=(a2+base.I64_extend_i32_u(l+2147483646))&2147483647|a2&9223372032559808512
u: *_i32(a,uint32(l2))=a1
*_i64(a,uint32(l3))=a3
v:T=0
g:m.G0=k+16
return T
h: *_i64(a,uint32(l3))= -1
T=1
goto g
i:l=D
t=1
goto d
j:l=D<<7&16256|W
t=2
goto d
k:l=W<<7&16256|D<<14&2080768|X
t=3
goto d
l: *_i64(a,uint32(e))=base.I64_extend_i32_u(E)&255
f=1
goto a
m: *_i64(a,uint32(e))=base.I64_extend_i32_u(Z<<7&16256|F)
f=2
goto a
n: *_i64(a,uint32(e))=base.I64_extend_i32_u(n|F<<7&16256)
f=3
goto a
o: *_i64(a,uint32(e))=base.I64_extend_i32_u(r|n<<7)
f=4
goto a
p: *_i64(a,uint32(e))=base.I64_extend_i32_u(G|r<<7)|base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
f=5
goto a
q: *_i64(a,uint32(e))=base.I64_extend_i32_u(H|G<<7&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>18))<<32
f=6
goto a
r:ai=7
*_i64(a,uint32(e))=base.I64_extend_i32_u(ah&-266354561|H<<(uint(ai)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(s)>>11))<<32
f=ai
goto a
s: *_i64(a,uint32(e))=base.I64_extend_i32_u(ak&-266354561|al<<7)|base.I64_extend_i32_u(int32(uint32(s)>>4))<<32
f=8
goto a
t:if l==0{goto w
}
c=l0+u
an=int32(*_i8(a,uint32(c)))
I=an&255
if 0<=an{goto x
}
ao=int32(*_i8(a,uint32(c)+1))
ap=ao&255
if 0<=ao{goto y
}
aq=int32(*_i8(a,uint32(c)+2))
if 0<=aq{goto z
}
g=k+8
J=int32(*_i8(a,uint32(c)))
if 0<=J{goto A
}
ar=255
as=J&ar
at=int32(*_i8(a,uint32(c)+1))
K=at&ar
if 0<=at{goto B
}
au=int32(*_i8(a,uint32(c)+2))
o=(au&127|as<<14)&2080895
if 0<=au{goto C
}
av=int32(*_i8(a,uint32(c)+3))
v=(K<<14|av&127)&2080895
if 0<=av{goto D
}
aw=int32(*_u8(a,uint32(c)+4))
L=aw|o<<14
ax=base.I32_extend8_s(aw)
if 0<=ax{goto E
}
ay=int32(*_i8(a,uint32(c)+5))
N=ay&255|v<<14
w=v|o<<7
if 0<=ay{goto F
}
az=int32(*_i8(a,uint32(c)+6))
aA=az&255|L<<14
if 0<=az{goto G
}
aC=int32(*_i8(a,uint32(c)+7))
aD=aC&255|N<<14
aE=aA&2080895
if 0<=aC{goto H
}
a7=int32(*_u8(a,uint32(c)+8))
aF=15
*_i64(a,uint32(g))=base.I64_extend_i32_u(aD<<8&532709120|(a7|aE<<(uint(aF)%32)))|base.I64_extend_i32_u(int32(uint32(ax)>>3)&aF|w<<4)<<32
h=9
b:a8= *_i32(a,uint32(k)+8)
x=h
y=a8&2147483647
e:aG=x+u
d=l0+aG
aH=int32(*_i8(a,uint32(d)))
O=aH&255
if 0<=aH{q=O
B=1
goto f
}
aI=int32(*_i8(a,uint32(d)+1))
aJ=aI&255
if 0<=aI{goto I
}
aK=int32(*_i8(a,uint32(d)+2))
if 0<=aK{goto J
}
i=k+8
P=int32(*_i8(a,uint32(d)))
if 0<=P{goto K
}
aL=255
aM=P&aL
aN=int32(*_i8(a,uint32(d)+1))
Q=aN&aL
if 0<=aN{goto L
}
aO=int32(*_i8(a,uint32(d)+2))
p=(aO&127|aM<<14)&2080895
if 0<=aO{goto M
}
aP=int32(*_i8(a,uint32(d)+3))
z=(Q<<14|aP&127)&2080895
if 0<=aP{goto N
}
aQ=int32(*_u8(a,uint32(d)+4))
R=aQ|p<<14
aR=base.I32_extend8_s(aQ)
if 0<=aR{goto O
}
aS=int32(*_i8(a,uint32(d)+5))
S=aS&255|z<<14
A=z|p<<7
if 0<=aS{goto P
}
aT=int32(*_i8(a,uint32(d)+6))
aU=aT&255|R<<14
if 0<=aT{goto Q
}
aW=int32(*_i8(a,uint32(d)+7))
aX=aW&255|S<<14
aY=aU&2080895
if 0<=aW{goto R
}
a9=int32(*_u8(a,uint32(d)+8))
aZ=15
*_i64(a,uint32(i))=base.I64_extend_i32_u(aX<<8&532709120|(a9|aY<<(uint(aZ)%32)))|base.I64_extend_i32_u(int32(uint32(aR)>>3)&aZ|A<<4)<<32
j=9
c:ba= *_i32(a,uint32(k)+8)
q=ba&2147483647
B=j
f:a0=1
if uint32(q)<=uint32(a0){goto S
}
a1=B+aG
a3=base.I64_extend_i32_u((q+2147483646)&2147483647)|base.I64_extend_i32_u(y)<<32
goto u
w: *_i32(a,uint32(l2))=u
goto v
x:x=1
y=I
goto e
y:x=2
y=I<<7&16256|ap
goto e
z:x=3
y=ap<<7&16256|I<<14&2080768|aq
goto e
A: *_i64(a,uint32(g))=base.I64_extend_i32_u(J)&255
h=1
goto b
B: *_i64(a,uint32(g))=base.I64_extend_i32_u(as<<7&16256|K)
h=2
goto b
C: *_i64(a,uint32(g))=base.I64_extend_i32_u(o|K<<7&16256)
h=3
goto b
D: *_i64(a,uint32(g))=base.I64_extend_i32_u(v|o<<7)
h=4
goto b
E: *_i64(a,uint32(g))=base.I64_extend_i32_u(L|v<<7)|base.I64_extend_i32_u(int32(uint32(o)>>18))<<32
h=5
goto b
F: *_i64(a,uint32(g))=base.I64_extend_i32_u(N|L<<7&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>18))<<32
h=6
goto b
G:aB=7
*_i64(a,uint32(g))=base.I64_extend_i32_u(aA&-266354561|N<<(uint(aB)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(w)>>11))<<32
h=aB
goto b
H: *_i64(a,uint32(g))=base.I64_extend_i32_u(aD&-266354561|aE<<7)|base.I64_extend_i32_u(int32(uint32(w)>>4))<<32
h=8
goto b
I:q=O<<7&16256|aJ
B=2
goto f
J:q=aJ<<7&16256|O<<14&2080768|aK
B=3
goto f
K: *_i64(a,uint32(i))=base.I64_extend_i32_u(P)&255
j=1
goto c
L: *_i64(a,uint32(i))=base.I64_extend_i32_u(aM<<7&16256|Q)
j=2
goto c
M: *_i64(a,uint32(i))=base.I64_extend_i32_u(p|Q<<7&16256)
j=3
goto c
N: *_i64(a,uint32(i))=base.I64_extend_i32_u(z|p<<7)
j=4
goto c
O: *_i64(a,uint32(i))=base.I64_extend_i32_u(R|z<<7)|base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
j=5
goto c
P: *_i64(a,uint32(i))=base.I64_extend_i32_u(S|R<<7&266354560)|base.I64_extend_i32_u(int32(uint32(A)>>18))<<32
j=6
goto c
Q:aV=7
*_i64(a,uint32(i))=base.I64_extend_i32_u(aU&-266354561|S<<(uint(aV)%32)&266354560)|base.I64_extend_i32_u(int32(uint32(A)>>11))<<32
j=aV
goto c
R: *_i64(a,uint32(i))=base.I64_extend_i32_u(aX&-266354561|aY<<7)|base.I64_extend_i32_u(int32(uint32(A)>>4))<<32
j=8
goto c
S: *_i64(a,uint32(l3))= -1
T=a0
goto g
}
func Fn24270(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var w,j,x,y,z,k,A,b,B,l,C,D,E,F,G,H int32
var I,J,c,K,L,N,d,O,P,Q,e,R,S,T,f,U int32
var V,W,X,g,Y,Z,aa,h,ab,ac,ad,ae,af,ag,ah,ai int32
var aj,i,ak,al,am int32
var n,o,p,q,r,s,t,u,v int64
switch l2{case 0:goto c
case 1:goto d
case 2:goto e
case 3:goto f
case 4:goto g
case 5:goto h
case 6:goto i
case 7:goto j
case 8:goto k
case 9:goto l
case 10:goto m
default:}
v=int64(*_u8(a,uint32(l0)+9))
i= *_i32(a,uint32(l1))
ak=int32(*_u8(a,uint32(i)+17))
if ak&144!=0{goto n
}
am=4
*_u16(a,uint32(i)+16)=uint16(am)
*_i64(a,uint32(i))=v
b:return 0
m:ae= *_i32(a,uint32(l1))
af= *_i32(a,uint32(ae)+20)
ag= *_i32(a,uint32(af)+16)
ah= *_i32(a,uint32(l0)+12)
ai= *_i32(a,uint32(ag+ah<<4))
Fn22991(m,l1,ai,-1,1,0)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
return 0
l:u= *_i64(a,uint32(l0)+1352)
h= *_i32(a,uint32(l1))
ab=int32(*_u8(a,uint32(h)+17))
if ab&144!=0{goto o
}
ad=4
*_u16(a,uint32(h)+16)=uint16(ad)
*_i64(a,uint32(h))=u
return 0
k:X=int32(*_u8(a,uint32(l0)+9))
if X!=0{goto b
}
t= *_i64(a,uint32(l0)+1344)
g= *_i32(a,uint32(l1))
Y=int32(*_u8(a,uint32(g)+17))
if Y&144!=0{goto p
}
aa=4
*_u16(a,uint32(g)+16)=uint16(aa)
*_i64(a,uint32(g))=t
return 0
j:s=int64(*_i32(a,uint32(l0)+1324))
f= *_i32(a,uint32(l1))
U=int32(*_u8(a,uint32(f)+17))
if U&144!=0{goto q
}
W=4
*_u16(a,uint32(f)+16)=uint16(W)
*_i64(a,uint32(f))=s
return 0
i:r= *_i64(a,uint32(l0)+1328)
e= *_i32(a,uint32(l1))
R=int32(*_u8(a,uint32(e)+17))
if R&144!=0{goto r
}
T=4
*_u16(a,uint32(e)+16)=uint16(T)
*_i64(a,uint32(e))=r
return 0
h:q= *_i64(a,uint32(l0)+1336)
d= *_i32(a,uint32(l1))
O=int32(*_u8(a,uint32(d)+17))
if O&144!=0{goto s
}
Q=4
*_u16(a,uint32(d)+16)=uint16(Q)
*_i64(a,uint32(d))=q
return 0
g:p=int64(*_i32(a,uint32(l0)+1320))
c= *_i32(a,uint32(l1))
K=int32(*_u8(a,uint32(c)+17))
if K&144!=0{goto t
}
N=4
*_u16(a,uint32(c)+16)=uint16(N)
*_i64(a,uint32(c))=p
return 0
f:H=int32(*_u8(a,uint32(l0)+9))
if H!=0{goto b
}
I= *_i32(a,uint32(l0)+1312)
Fn22991(m,l1,I,-1,1,0)
a=m.M
J=m.ExcPending
if J!=0{goto a
}
return 0
e:b= *_i32(a,uint32(l1))
B=int32(*_u16(a,uint32(b)+16))
l=B& -28672
C=int32(*_u8(a,uint32(l0)+9))
if C!=0{goto u
}
o=int64(*_u32(a,uint32(l0)+1300))
if l&65535!=0{goto v
}
G=4
*_u16(a,uint32(b)+16)=uint16(G)
*_i64(a,uint32(b))=o
return 0
d:y=int32(*_u8(a,uint32(l0)+9))
if y!=0{goto b
}
z= *_i32(a,uint32(l0)+1308)
k= -1
Fn22991(m,l1,z,k,1,k)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
return 0
c:w= *_i32(a,uint32(l0)+1304)
j= -1
Fn22991(m,l1,w,j,1,j)
a=m.M
x=m.ExcPending
if x==0{return 0
}
a:return 0
u:n=int64(*_i32(a,uint32(l0)+1316))
if l&65535==0{E=4
*_u16(a,uint32(b)+16)=uint16(E)
*_i64(a,uint32(b))=n
return 0
}
Fn22916(m,b,n)
a=m.M
D=m.ExcPending
if D!=0{goto a
}
return 0
v:Fn22916(m,b,o)
a=m.M
F=m.ExcPending
if F!=0{goto a
}
return 0
t:Fn22916(m,c,p)
a=m.M
L=m.ExcPending
if L!=0{goto a
}
return 0
s:Fn22916(m,d,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
return 0
r:Fn22916(m,e,r)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
return 0
q:Fn22916(m,f,s)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
return 0
p:Fn22916(m,g,t)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
return 0
o:Fn22916(m,h,u)
a=m.M
ac=m.ExcPending
if ac!=0{goto a
}
return 0
n:Fn22916(m,i,v)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
return 0
}
func Fn24476(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var aB,b,f,y,aC,aD,d,S,aE,t,aF,aG,aH,aI,aJ,aK int32
var aL,aM,aN,aO,aP,aQ,T,aR,aS,aT,k,z,aU,aV,U,A int32
var aW,aX,V,B,i,aY,W,aZ,a0,a1,X,a2,a3,a4,u,Y int32
var Z,aa,a5,C,D,a6,a7,ab,a8,E,a9,ba,bb,ac,ad,c int32
var bc,bd,ae,o,af,ag,ah,be,ai,F,bf,aj,ak,al,G,H int32
var bg,am,bh,I,bi,e,bj,v,bk,bl,bm,bn,bo,bp,bq,br int32
var bs,bt,bu,bv,an,bw,bx,by,l,J,bz,bA,ao,K,bB,bC int32
var ap,p,bD,q,bE,bF,aq,bG,bH,bI,L,bJ,bK,ar,r,as int32
var bL,w,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW,bX,at,bY int32
var bZ,b0,n,N,b1,b2,au,O,b3,b4,av,P,j,b5,aw,b6 int32
var b7,b8,ax,b9,ca,cb,x,ay,cc,s,cd,ce,az,cf,cg,ch int32
var Q,aA,ci,cj,ck,g,h,cl,R int32
aB=m.G0
b=aB-16
m.G0=b
f= *_i32(a,uint32(l0)+8)
y=Fn24334(m,l0,l1)
a=m.M
aC=m.ExcPending
if aC!=0{goto h
}
aD=int32(*_u8(a,uint32(l0)+17))
if aD&1!=0{goto l
}
d= *_i32(a,uint32(f))
if d==0{goto l
}
S=1
aE=int32(*_u8(a,uint32(d)+1624))
if aE&2!=0{k=0
goto e
}
t=1
aF= *_i32(a,uint32(d)+328)
if aF!=0{k=t
goto e
}
aG= *_i32(a,uint32(d)+32)
if aG!=0{k=t
goto e
}
aH= *_i32(a,uint32(d)+44)
if aH!=0{k=t
goto e
}
aI=Fn25468(m,d+72)
a=m.M
if aI==0{goto b
}
aJ=Fn25468(m,d+104)
a=m.M
if aJ==0{goto b
}
aK=Fn25468(m,d+136)
a=m.M
if aK==0{goto b
}
aL=Fn25468(m,d+168)
a=m.M
if aL==0{goto b
}
aM=Fn25468(m,d+200)
a=m.M
if aM==0{goto b
}
aN=Fn25468(m,d+232)
a=m.M
if aN==0{goto b
}
aO=Fn25468(m,d+264)
a=m.M
if aO==0{goto b
}
aP=Fn25468(m,d+296)
a=m.M
if aP!=0{goto v
}
b:aQ= *_i32(a,uint32(d)+1516)
if 0<aQ{k=t
goto e
}
v:T=0
aR= *_i32(a,uint32(d)+56)
if aR==T{k=T
goto e
}
aS= *_i32(a,uint32(d)+1548)
aT= *_i32(a,uint32(d)+1432)
k=base.B2i32(uint32(aT)<uint32(aS))
e:if k!=0{B=S
goto m
}
z= *_i32(a,uint32(f+40))
if z==0{goto w
}
aU= *_i32(a,uint32(z)+8)
aV= *_i32(a,uint32(z)+12)
U=base.B2i32(uint32(aV)<=uint32(aU))
x:if U==0{B=S
goto m
}
A= *_i32(a,uint32(f+112))
if A==0{goto y
}
aW= *_i32(a,uint32(A)+8)
aX= *_i32(a,uint32(A)+12)
V=base.B2i32(uint32(aX)<=uint32(aW))
z:B=V^1
m: *_u8(a,uint32(b)+14)=uint8(B)
i= *_i32(a,uint32(f))
aY=int32(*_u8(a,uint32(i)+1624))
if aY&2!=0{u=0
goto i
}
W=1
aZ= *_i32(a,uint32(i)+24)
a0= *_i32(a,uint32(i)+1452)
if aZ!=a0{u=W
goto i
}
a1=int32(*_u8(a,uint32(i)+1623))
X=int32(*_u8(a,uint32(i)+1624))
if a1|X&8!=0{goto n
}
a2= *_i32(a,uint32(i)+56)
if a2==0{goto n
}
a3= *_i32(a,uint32(i)+1548)
a4= *_i32(a,uint32(i)+1432)
if uint32(a4)<uint32(a3){u=W
goto i
}
n:u=base.B2i32(X&12==0)
i: *_u8(a,uint32(b)+15)=uint8(base.B2i32(u!=0))
A:c= *_i32(a,uint32(f))
if c==0{goto o
}
bc=int32(*_u8(a,uint32(b)+15))
if bc==0{goto B
}
C:ae= *_i32(a,uint32(l0)+8)
o= *_i32(a,uint32(ae)+4)
*_i32(a,uint32(ae)+4)=l1
af= *_i32(a,uint32(c)+1516)
ag=0
ah= *_i32(a,uint32(f)+148)
if ag<=ah{goto D
}
H=ag
E:bg=int32(*_u8(a,uint32(b)+15))
am=0
bh=H|(bg|base.B2i32(af==am))
*_u8(a,uint32(b)+15)=uint8(bh)
I=1
if H==am{goto F
}
G:if af!=0{goto H
}
I:J= *_i32(a,uint32(f+40))
if J==0{goto J
}
bz= *_i32(a,uint32(J)+8)
bA= *_i32(a,uint32(J)+12)
ao=base.B2i32(uint32(bA)<=uint32(bz))
K:if ao==0{p=I
goto j
}
K= *_i32(a,uint32(f+112))
if K==0{goto L
}
bB= *_i32(a,uint32(K)+8)
bC= *_i32(a,uint32(K)+12)
ap=base.B2i32(uint32(bC)<=uint32(bB))
M:p=ap^1
j: *_u8(a,uint32(b)+14)=uint8(p)
bD=int32(*_u8(a,uint32(b)+15))
q=Fn24997(m,l1,l2,y,bD,p)
a=m.M
bE=m.ExcPending
if bE!=0{goto h
}
if l1==0{g=q
h=o
goto a
}
bF=int32(*_u8(a,uint32(l1)+1075))
if bF&64==0{g=q
h=o
goto a
}
aq= *_i32(a,uint32(l1)+2064)
if aq!=0{goto N
}
O:bH= *_i32(a,uint32(l0))
bI= *_i32(a,uint32(bH)+8)
if 0<bI{Q=q
aA=o
goto p
}
g=q
h=o
a:cl= *_i32(a,uint32(l0)+8)
*_i32(a,uint32(cl)+4)=h
R=g
q:m.G0=b+16
return R
h:return 0
l:Y=b+15
Z=b+14
aa= *_i32(a,uint32(l2)+8)
if aa!=0{goto P
}
Q:ad=0
*_u8(a,uint32(Z))=uint8(ad)
*_u8(a,uint32(Y))=uint8(ad)
R:goto A
w:U=1
goto x
y:V=1
goto z
P:a5= *_i32(a,uint32(l2))
C=a5
D=0
S:a6= *_i32(a,uint32(C))
if y==a6{goto T
}
ac=D+1
if aa!=ac{C=C+4
D=ac
goto S
}
goto Q
T:a7= *_i32(a,uint32(l2)+4)
ab=a7+D
a8=int32(*_u8(a,uint32(ab)))
E=1
a9=a8&E
*_u8(a,uint32(Y))=uint8(a9)
ba=int32(*_u8(a,uint32(ab)))
bb=int32(uint32(ba)>>(uint(E)%32))&E
*_u8(a,uint32(Z))=uint8(bb)
goto R
p:ci=int32(*_u8(a,uint32(b)+15))
*_i32(a,uint32(b))=ci
cj=int32(*_u8(a,uint32(b)+14))
*_i32(a,uint32(b)+4)=cj
*_i32(a,uint32(b)+8)=Q
Fn24491(m,l1,l0,9103670,b)
a=m.M
ck=m.ExcPending
if ck!=0{goto h
}
g=Q
h=aA
goto a
o:L=0
bJ=int32(*_u8(a,uint32(f)+172))
if bJ&4==L{R=L
goto q
}
bK=int32(*_u8(a,uint32(l0)+17))
if bK&2!=0{R=L
goto q
}
ar= *_i32(a,uint32(l0)+8)
r= *_i32(a,uint32(ar)+4)
*_i32(a,uint32(ar)+4)=l1
as=1
bL=int32(*_u8(a,uint32(c)+1624))
if bL&2!=0{n=0
goto f
}
w=1
bM= *_i32(a,uint32(c)+328)
if bM!=0{n=w
goto f
}
bN= *_i32(a,uint32(c)+32)
if bN!=0{n=w
goto f
}
bO= *_i32(a,uint32(c)+44)
if bO!=0{n=w
goto f
}
bP=Fn25468(m,c+72)
a=m.M
if bP==0{goto c
}
bQ=Fn25468(m,c+104)
a=m.M
if bQ==0{goto c
}
bR=Fn25468(m,c+136)
a=m.M
if bR==0{goto c
}
bS=Fn25468(m,c+168)
a=m.M
if bS==0{goto c
}
bT=Fn25468(m,c+200)
a=m.M
if bT==0{goto c
}
bU=Fn25468(m,c+232)
a=m.M
if bU==0{goto c
}
bV=Fn25468(m,c+264)
a=m.M
if bV==0{goto c
}
bW=Fn25468(m,c+296)
a=m.M
if bW!=0{goto U
}
c:bX= *_i32(a,uint32(c)+1516)
if 0<bX{n=w
goto f
}
U:at=0
bY= *_i32(a,uint32(c)+56)
if bY==at{n=at
goto f
}
bZ= *_i32(a,uint32(c)+1548)
b0= *_i32(a,uint32(c)+1432)
n=base.B2i32(uint32(b0)<uint32(bZ))
f:if n!=0{P=as
goto r
}
N= *_i32(a,uint32(f+40))
if N==0{goto V
}
b1= *_i32(a,uint32(N)+8)
b2= *_i32(a,uint32(N)+12)
au=base.B2i32(uint32(b2)<=uint32(b1))
W:if au==0{P=as
goto r
}
O= *_i32(a,uint32(f+112))
if O==0{goto X
}
b3= *_i32(a,uint32(O)+8)
b4= *_i32(a,uint32(O)+12)
av=base.B2i32(uint32(b4)<=uint32(b3))
Y:P=av^1
r: *_u8(a,uint32(b)+14)=uint8(P)
j= *_i32(a,uint32(f))
b5=int32(*_u8(a,uint32(j)+1624))
if b5&2!=0{x=0
goto k
}
aw=1
b6= *_i32(a,uint32(j)+24)
b7= *_i32(a,uint32(j)+1452)
if b6!=b7{x=aw
goto k
}
b8=int32(*_u8(a,uint32(j)+1623))
ax=int32(*_u8(a,uint32(j)+1624))
if b8|ax&8!=0{goto s
}
b9= *_i32(a,uint32(j)+56)
if b9==0{goto s
}
ca= *_i32(a,uint32(j)+1548)
cb= *_i32(a,uint32(j)+1432)
if uint32(cb)<uint32(ca){x=aw
goto k
}
s:x=base.B2i32(ax&12==0)
k:ay=base.B2i32(x!=0)
*_u8(a,uint32(b)+15)=uint8(ay)
cc=int32(*_u8(a,uint32(b)+14))
s=Fn24997(m,l1,l2,y,ay,cc)
a=m.M
cd=m.ExcPending
if cd!=0{goto h
}
if l1==0{g=s
h=r
goto a
}
ce=int32(*_u8(a,uint32(l1)+1075))
if ce&64==0{g=s
h=r
goto a
}
az= *_i32(a,uint32(l1)+2064)
if az!=0{goto Z
}
t:cg= *_i32(a,uint32(l0))
ch= *_i32(a,uint32(cg)+8)
if ch<=0{g=s
h=r
goto a
}
Q=s
aA=r
goto p
B:bd=int32(*_u8(a,uint32(b)+14))
if bd&1==0{goto o
}
goto C
D:be= *_i32(a,uint32(f))
ai= -1
F=Fn25435(m,be,base.I64_extend_i32_s(ah))
a=m.M
if F==0{G=ai
goto u
}
bf=int32(*_u8(a,uint32(F)+92))
if bf&2!=0{G=ai
goto u
}
aj= *_i32(a,uint32(F)+60)
ak=0
if ak<aj{goto aa
}
al=ak
ab:G=al
u:H=base.B2i32(G==0)
goto E
aa:al=aj
goto ab
F:bi=int32(*_u8(a,uint32(b)+14))
if bi&1!=0{p=I
goto j
}
goto G
H:e= *_i32(a,uint32(f))
bj=int32(*_u8(a,uint32(e)+1624))
if bj&2!=0{l=0
goto g
}
v=1
bk= *_i32(a,uint32(e)+328)
if bk!=0{l=v
goto g
}
bl= *_i32(a,uint32(e)+32)
if bl!=0{l=v
goto g
}
bm= *_i32(a,uint32(e)+44)
if bm!=0{l=v
goto g
}
bn=Fn25468(m,e+72)
a=m.M
if bn==0{goto d
}
bo=Fn25468(m,e+104)
a=m.M
if bo==0{goto d
}
bp=Fn25468(m,e+136)
a=m.M
if bp==0{goto d
}
bq=Fn25468(m,e+168)
a=m.M
if bq==0{goto d
}
br=Fn25468(m,e+200)
a=m.M
if br==0{goto d
}
bs=Fn25468(m,e+232)
a=m.M
if bs==0{goto d
}
bt=Fn25468(m,e+264)
a=m.M
if bt==0{goto d
}
bu=Fn25468(m,e+296)
a=m.M
if bu!=0{goto ac
}
d:bv= *_i32(a,uint32(e)+1516)
if 0<bv{l=v
goto g
}
ac:an=0
bw= *_i32(a,uint32(e)+56)
if bw==an{l=an
goto g
}
bx= *_i32(a,uint32(e)+1548)
by= *_i32(a,uint32(e)+1432)
l=base.B2i32(uint32(by)<uint32(bx))
g:if l!=0{p=I
goto j
}
goto I
J:ao=1
goto K
L:ap=1
goto M
N:bG= *_i32(a,uint32(aq)+4)
if bG<=0{g=q
h=o
goto a
}
goto O
V:au=1
goto W
X:av=1
goto Y
Z:cf= *_i32(a,uint32(az)+4)
if cf<=0{g=s
h=r
goto a
}
goto t
goto t
}
func Fn25863(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var L,b,p,N,q,O,P,Q,r,s,t,u,R,S,T,U int32
var v,w,V,x,W,X,c,Y,Z,y,z,j,A,k,B,aa int32
var ab,l,ac,ad,ae,C,n,D,af,E,ag,F,ah,ai,aj,G int32
var ak,al,H,I,J,am,o,an,ao,ap,aq,K,ar,e,f,g int32
var h,i,as,at,d int32
var au int64
_,_=O,R
L=m.G0
b=L-16
m.G0=b
p=int32(*_u8(a,uint32(l0)+439))
if p==3{goto j
}
r=2
if p&r!=0{goto k
}
s=r
l:t=s
m:if t!=l2{goto n
}
Fn25836(m,l0,b+10,l2)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if l2==0{goto e
}
v= *_i32(a,uint32(l0)+220)
w=768
V=int32(*_u8(a,uint32(l0)+391))
if V&32!=0{goto o
}
x=base.B2i32(v&2048==0)
p:if x==0{goto e
}
W= *_i32(a,uint32(l0)+416)
X=Fn14991(m,W,b+10,l2)
a=m.M
*_i32(a,uint32(l0)+416)=X
e:c=0
Y=Fn25846(m,l0,c,c)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if Y!=0{d=c
goto b
}
y=b+6
z=b+2
j=b+8
A=int32(*_u8(a,uint32(l0)+439))
if A==3{goto q
}
n=int32(*_u8(a,uint32(l0)+440))
if A&2==0{goto r
}
F=int32(*_u8(a,uint32(b)+10))
if 9<=uint32(n){goto s
}
if F&255!=0{goto f
}
aj=int32(*_u8(a,uint32(b)+12))
if aj!=0{goto f
}
G=0
ak=int32(*_u8(a,uint32(b)+14))
if ak==G{H=c
I=G
goto g
}
f:Fn25816(m,l0,8650821)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
d=c
b:m.G0=b+16
return d
j:N=int32(*_u8(a,uint32(l0)+216))
if N&2!=0{t=1
goto m
}
q=0
O=Fn25846(m,l0,l2,q)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Fn25816(m,l0,8995446)
a=m.M
Q=m.ExcPending
if Q==0{d=q
goto b
}
a:return 0
k:s=6
goto l
n:u=0
R=Fn25846(m,l0,l2,u)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
Fn25816(m,l0,9018971)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
d=u
goto b
o:x=base.B2i32(v&w!=w)
goto p
c: *_u16(a,uint32(h))=uint16(i)
*_u16(a,uint32(f))=uint16(g)
if l0==0{goto d
}
if l1==0{goto d
}
if b==0{goto d
}
as=int32(*_u16(a,uint32(b)+8))
*_u16(a,uint32(l1)+138)=uint16(as)
au= *_i64(a,uint32(b))
*_i64(a,uint32(l1)+130)=au
at= *_i32(a,uint32(l1)+8)
*_i32(a,uint32(l1)+8)=at|32
d:d=3
goto b
q:k=int32(*_u8(a,uint32(b)+10))
*_u8(a,uint32(b))=uint8(k)
if l1==0{goto h
}
B=int32(*_u16(a,uint32(l1)+20))
if B==0{goto h
}
if uint32(B)<=uint32(k){goto t
}
ab= *_i32(a,uint32(l0)+420)
l=ab+k*3
ac=int32(*_u8(a,uint32(l)))
*_u16(a,uint32(b)+2)=uint16(ac)
ad=int32(*_u8(a,uint32(l)+1))
*_u16(a,uint32(b)+4)=uint16(ad)
ae=int32(*_u8(a,uint32(l)+2))
f=y
g=ae
h=j
i=0
goto c
h:C=0
*_i32(a,uint32(b)+4)=C
f=z
g=c
h=j
i=C
goto c
t:Fn25816(m,l0,8428780)
a=m.M
aa=m.ExcPending
if aa!=0{goto a
}
d=c
goto b
i:ar=0
*_u8(a,uint32(b))=uint8(ar)
e=K&255|D<<8
*_u16(a,uint32(b)+8)=uint16(e)
*_u16(a,uint32(b)+6)=uint16(e)
f=b+4
g=e
h=z
i=e
goto c
r:D=int32(*_u8(a,uint32(b)+10))
if 9<=uint32(n){goto u
}
if D&255==0{goto v
}
w:Fn25816(m,l0,8798192)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
d=c
goto b
u:af=int32(*_u8(a,uint32(b)+11))
K=af
goto i
v:E=int32(*_u8(a,uint32(b)+11))
if int32(uint32(E)>>(uint(n)%32))==0{K=E
goto i
}
goto w
g:J=0
*_u8(a,uint32(b))=uint8(J)
am=int32(*_u8(a,uint32(b)+11))
o=8
an=am|F<<(uint(o)%32)
*_u16(a,uint32(b)+2)=uint16(an)
ao=int32(*_u8(a,uint32(b)+13))
ap=ao|I<<(uint(o)%32)
*_u16(a,uint32(b)+4)=uint16(ap)
aq=int32(*_u8(a,uint32(b)+15))
f=y
g=aq|H<<(uint(o)%32)
h=j
i=J
goto c
s:ah=int32(*_u8(a,uint32(b)+14))
ai=int32(*_u8(a,uint32(b)+12))
H=ah
I=ai
goto g
}
func Fn26222(m*base.Module,l0 int32)int32{a:=m.M
var t,c,u,e,d,f,v,g,w,x,y,z,h,A,i,j int32
var B,k,ah,C,l,D,E,F,n,G,H,o,p,I,J,K int32
var L,N,O,P,Q,R,S,T,U,V,W,X,Y,q int32
var Z,b,aa,ab,ac,r,ad,ae,af,s,ag int64
t=0
c= *_i32(a,uint32(l0)+8)
if c<=t{q=t
goto a
}
u=32768
if uint32(c)<=uint32(u){goto c
}
e=c
d:d= *_i32(a,uint32(l0)+12)
f=base.I32_clz(c)
v=int32(-2147483648)>>(uint(f)%32)+c
g=f^31
if 9<=uint32(g){goto e
}
y=v<<(uint(8-g)%32)
f:Z=1
b=base.I64_extend_i32_u(g+14)
aa=int64(uint64(Z<<(uint(b)%64))>>(uint(Z)%64))
z= -32768
if d<=z{goto g
}
h=d
h:A=98303
if uint32(A)<=uint32(e){goto i
}
i=e
j:ab=int64(*_i32(a,uint32(l0)+16))
ac=int64(*_i16(a,uint32(y<<1)+uint32(_consts[129])))
r=ab*ac<<16
if r<0{goto k
}
ad=int64(uint64(aa+r)>>(uint(b)%64))
l:j=base.I32_wrap_i64(ad)
B= -32768
ae=1
af=int64(uint64(ae<<(uint(b)%64))>>(uint(ae)%64))
if B<j{goto m
}
k=B
n:ah= *_i32(a,uint32(l0)+20)
s=ac*base.I64_extend_i32_s(d)*ab
if s<0{goto o
}
ag=int64(uint64(af+s)>>(uint(b)%64))
p:C=ah-base.I32_wrap_i64(ag)
if C<=32768{goto q
}
l=C
r:D=base.I32_extend16_s(i)
if i&32768!=0{goto s
}
E=int32(uint32(D+32)>>6)
t:F=32767
if h<32767{goto u
}
n=F
v:G=E<<6
*_u16(a,uint32(l0)+24)=uint16(G)
if d<0{goto w
}
H=int32(uint32(n+32)>>6)
x:if k<F{goto y
}
o=32767
z:if l<98303{goto A
}
p=98303
B:I=H<<6
*_u16(a,uint32(l0)+26)=uint16(I)
if j<0{goto C
}
J=int32(uint32(o+32)>>6)
D:K=J<<6
*_u16(a,uint32(l0)+28)=uint16(K)
L=base.I32_extend16_s(p)
if p&32768!=0{goto E
}
N=int32(uint32(L+32)>>6)
F:O=N<<6
*_u16(a,uint32(l0)+30)=uint16(O)
P=base.I32_extend16_s(I)
Q=31
R=P>>(uint(Q)%32)
S=base.I32_extend16_s(G)
T=S>>(uint(Q)%32)
if uint32((P^R-R)*7+(S^T-T)<<2)<=65535{goto G
}
b:q=0
a:return q
c:e=u
goto d
e:w=1
x=23-f
y=(int32(uint32(w<<(uint(x)%32))>>(uint(w)%32))+v)>>(uint(x)%32)
goto f
g:h=z
goto h
i:i=A
goto j
k:ad=0-int64(uint64(aa-r)>>(uint(b)%64))
goto l
m:k=j
goto n
o:ag=0-int64(uint64(af-s)>>(uint(b)%64))
goto p
q:l=32768
goto r
s:E=0-int32(uint32(32-D)>>6)
goto t
u:n=h
goto v
w:H=0-int32(uint32(32-n)>>6)
goto x
y:o=k
goto z
A:p=l
goto B
C:J=0-int32(uint32(32-o)>>6)
goto D
E:N=0-int32(uint32(32-L)>>6)
goto F
G:U=base.I32_extend16_s(O)
V=31
W=U>>(uint(V)%32)
X=base.I32_extend16_s(K)
Y=X>>(uint(V)%32)
if uint32(U^W-W+(X^Y-Y))<16384{q=1
goto a
}
goto b
goto b
}
func Fn26803(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32){a:=m.M
var ae,af,J,ag,K,j,L,N,e,k,b,ah,ai,aj,l,O int32
var P,Q,ak,f,n,g,al,c,R,S,am,h,an,ao,o,T int32
var U,V,i,W,X,p,q,r,s,t,u,v,w,x,Y,ap int32
var aq,ar,Z,y,z,aa,ab,ac,A,B,C,D,E,F,G,H int32
var I,ad,as,at,au,d int32
ae= *_i32(a,uint32(l0)+4048)
af= *_i32(a,uint32(ae))
J=int32(*_u8(a,uint32(af)))
if int32(1)<<(uint(J)%32)&2033663!=0{ag=int32(*_u8(a,uint32(J)+uint32(_consts[130])))
K=int32(uint32(ag)>>1)
}else{K=32
}
j=0
if j<l7{L=l7
}else{L=j
}
N=2
e=j
k=L
b=l0+44
for{if k!=0{ah= *_i32(a,uint32(l6))
ai= *_i32(a,uint32(ah+e))
aj= *_i32(a,uint32(l6)+4)
l= *_i32(a,uint32(aj+e))
O= *_i32(a,uint32(b-20))
P=l1<<(uint(N)%32)>>(uint(O)%32)
Q=ai+l*P
ak= *_i32(a,uint32(b-16))
f= *_i32(a,uint32(b))
n=ak+P*f
g=int32(uint32(l3<<(uint(N)%32))>>(uint(O)%32))
al= *_i32(a,uint32(b-24))
c=int32(uint32(K)>>(uint(al)%32))
R=0
if base.I32_popcnt(c)!=1{h=R
}else{S=base.I32_ctz(c)
if 6<uint32(S){h=R
}else{am= *_i32(a,uint32(S<<2)+uint32(_consts[131]))
h=am
}
}
an= *_i32(a,uint32(l0)+uint32(_consts[132]))
ao=int32(*_u8(a,uint32(an)+140))
if ao&8!=0{o=0
if o<g{T=g
}else{T=o
}
U=0
if U<c{V=c
}else{V=U
}
i=1
W=f<<(uint(i)%32)
X=n<<(uint(i)%32)
p=X
q=X
r=Q<<(uint(i)%32)
s=o
for{if T!=s{t=h
u=r
v=V
w=p
x=q
for{if v!=0{Y=int32(*_u8(a,uint32(t)))
ap=int32(*_u16(a,uint32(x)))
aq=int32(*_u16(a,uint32(u)))
ar=int32(uint32(Y*ap+aq*(64-Y)+32)>>6)
*_u16(a,uint32(w))=uint16(ar)
Z=1
y=2
t=t+Z
u=u+y
v=v-Z
w=w+y
x=x+y
continue
}
break
break
}
p=p+W
q=q+W
r=r+l<<(uint(i)%32)
s=s+1
continue
}
break
break
}
}else{z=0
if z<g{aa=g
}else{aa=z
}
ab=0
if ab<c{ac=c
}else{ac=ab
}
A=Q
B=n
C=z
D=n
for{if C!=aa{E=ac
F=D
G=B
H=h
I=A
for{if E!=0{ad=int32(*_u8(a,uint32(H)))
as=int32(*_u8(a,uint32(G)))
at=int32(*_u8(a,uint32(I)))
au=int32(uint32(ad*as+at*(64-ad)+32)>>6)
*_u8(a,uint32(F))=uint8(au)
d=1
E=E-d
F=F+d
G=G+d
H=H+d
I=I+d
continue
}
break
break
}
A=A+l
B=B+f
C=C+1
D=D+f
continue
}
break
break
}
}
e=e+4
k=k-1
b=b+1336
continue
}
break
break
}
return
}
func Fn27189(m*base.Module,l0 int32)int32{a:=m.M
var aq,b,F,G,H,o,I,g,J,ar,p,as,at,K,L,N int32
var O,P,au,av,Q,q,R,r,aw,ax,ay,az,aA,aB,S,s int32
var T,t,aC,aD,aE,aF,aG,aH,aI,aJ,u,U,aK,aL,aM,aN int32
var aO,aP,h,V,W,aQ,aR,aS,aT,aU,aV,aW,v,aX,i,j int32
var k,X,aY,aZ,w,x,Y,d,y,Z,aa,f,l,z,ab,A int32
var ac,c,e,n,ad,a0,ae,af,ag,ah,ai,a1,a2,aj,B,a3 int32
var a4,a5,a6,a7,a8,a9,ak,al,am,C,an,ao,ba,D,bb,E int32
var ap,bc int64
aq=m.G0
b=aq-16
m.G0=b
F=0
G= -1
h:if G!=1{goto i
}
N=F
j:O= *_i32(a,uint32(b)+12)
if N!=0{goto k
}
*_i32(a,uint32(O)+uint32(_consts[133]))=1
Q=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(21244))){r=Q
goto c
}
q=Fn38022(m,21279)
a=m.M
if q==0{r=Q
goto c
}
R=(q+35)& -32
*_i32(a,uint32(R-4))=q
r=R
c:aw= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aw)+uint32(_consts[134]))=r
ax= *_i32(a,uint32(b)+8)
ay= *_i32(a,uint32(ax)+uint32(_consts[134]))
if ay==0{goto l
}
m:S=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(21244))){t=S
goto d
}
s=Fn38022(m,21279)
a=m.M
if s==0{t=S
goto d
}
T=(s+35)& -32
*_i32(a,uint32(T-4))=s
t=T
d:aC= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aC)+uint32(_consts[135]))=t
aD= *_i32(a,uint32(b)+8)
aE= *_i32(a,uint32(aD)+uint32(_consts[135]))
if aE==0{goto n
}
o:aI= *_i32(a,uint32(b)+8)
aJ= *_i32(a,uint32(aI)+uint32(_consts[134]))
u=0
U=21244
base.MemoryFill(m,aJ,u,U)
aK= *_i32(a,uint32(b)+8)
aL= *_i32(a,uint32(aK)+uint32(_consts[135]))
base.MemoryFill(m,aL,u,U)
aM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(aM)+uint32(_consts[136]))=1
aN= *(*int32)(unsafe.Add(a,_consts[137]))
if aN==u{goto p
}
q:aO= *(*int32)(unsafe.Add(a,_consts[138]))
if aO==0{goto r
}
s:aP= *(*int32)(unsafe.Add(a,_consts[139]))
if aP==0{goto t
}
u:Fn26780(m)
a=m.M
h=396
v:V= *_i32(a,uint32(b)+8)
if h==428{goto w
}
*_i32(a,uint32(h+V))=0
h=h+4
goto v
x:m.G0=b+16
return E
b:goto x
a:a9=int32(m.ExcTag)
bc=int64(m.ExcVals[0])
m.ExcPending=0
if a9==0{goto y
}
m.ExcPending=1
z:return 0
i:H=0
if uint64(2147418112-base.I64_extend_i32_u(int32(35)))<uint64(base.I64_extend_i32_u(int32(335040))){g=H
goto e
}
o=Fn38022(m,335075)
a=m.M
if o==0{g=H
goto e
}
I=(o+35)& -32
*_i32(a,uint32(I-4))=o
g=I
e: *_i32(a,uint32(b)+12)=g
if g==0{goto A
}
J=0
ar= *_i32(a,uint32(b)+12)
base.MemoryFill(m,ar,J,int32(335040))
p= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=p+11232
*_i32(a,uint32(p)+uint32(_consts[140]))=p+332696
as= *_i32(a,uint32(b)+8)
at= *_i32(a,uint32(b)+12)
*_i32(a,uint32(as)+44)=at+334644
K= *_i32(a,uint32(b)+12)
L=b+4
if L==0{goto B
}
*_i32(a,uint32(K)+uint32(_consts[141]))=1
*_i32(a,uint32(K)+uint32(_consts[142]))=L
N=J
goto j
A:E=0
goto b
B:base.Wasm_trap_unreachable()
for{}
k:P=0
*_i32(a,uint32(O)+uint32(_consts[133]))=P
au= *_i32(a,uint32(b)+12)
Fn27190(m,au)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
E=P
goto b
l:az= *_i32(a,uint32(b)+8)
aA= *_i32(a,uint32(az)+44)
Fn26098(m,aA,2,9115664,0)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
goto m
n:aF= *_i32(a,uint32(b)+8)
aG= *_i32(a,uint32(aF)+44)
Fn26098(m,aG,2,8448123,0)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto o
p: *(*int32)(unsafe.Add(a,_consts[137]))=1
goto q
r: *(*int32)(unsafe.Add(a,_consts[138]))=1
goto s
t: *(*int32)(unsafe.Add(a,_consts[139]))=1
goto u
w:W=0
*_i32(a,uint32(V)+16)=W
aQ= *_i32(a,uint32(b)+12)
*_i32(a,uint32(aQ)+uint32(_consts[143]))=1
aR= *_i32(a,uint32(b)+12)
*_i32(a,uint32(aR)+uint32(_consts[144]))=l0
aS= *_i32(a,uint32(b)+8)
aT= *_i32(a,uint32(aS)+uint32(_consts[145]))
*_i32(a,uint32(aT)+72)=8
aU= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aU)+520)=17330
aV= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aV)+524)=17331
aW= *_i32(a,uint32(b)+8)
*_i32(a,uint32(aW)+528)=17332
v= *_i32(a,uint32(b)+8)
aX= *_i32(a,uint32(v)+uint32(_consts[146]))
Fn26861(m,v+9968,aX)
a=m.M
i=W
j=v+10000
C:if base.B2i32(i==64)==0{goto D
}
k= *_i32(a,uint32(b)+8)
X=k+532
aY= *_i32(a,uint32(k)+uint32(_consts[145]))
aZ=int32(*_u8(a,uint32(aY)+77))
if aZ!=0{goto E
}
w=3
F:x=0
if x<w{goto G
}
Y=x
H:d=x
y=X
I:if d!=16{goto J
}
a3= *_i32(a,uint32(b)+12)
*_i32(a,uint32(a3)+uint32(_consts[133]))=0
a4= *_i32(a,uint32(b)+12)
a5= *(*int32)(unsafe.Add(a,_consts[147]))
m.T0[a5].(func(*base.Module,int32))(m,a4+27264)
a=m.M
a6=m.ExcPending
if a6!=0{goto a
}
a7= *_i32(a,uint32(b)+12)
*_i32(a,uint32(a7)+uint32(_consts[148]))=8664337
a8= *_i32(a,uint32(b)+12)
E=a8
goto b
D:ap=base.I64_extend_i32_u(int32(uint32(i)>>4))*72340172838076673
*_i64(a,uint32(j)+8)=ap
*_i64(a,uint32(j))=ap
i=i+1
j=j+48
goto C
E:w=1
goto F
G:Y=w
goto H
K:d=d+1
y=y+228
goto I
J:Z=d*6688
aa=d*228
f=0
l=y
z=X
L:if f==Y{goto K
}
ab=f*76
A=0
ac=base.B2i32(f!=A)*3344
c= -76
e=A
n=A
M:if c==0{goto N
}
a0= *_i32(a,uint32(c)+uint32(_consts[149]))
ae=Fn27033(m,n)
a=m.M
if base.B2i32(d!=15)==0{goto O
}
if ae!=n{goto P
}
aj=c+l
*_i32(a,uint32(aj+200))=e+(Z+25176896+ac)
*_i32(a,uint32(aj+3848))=e+(ac+(Z+25076576))
B=e+a0
f:c=c+4
e=B
n=n+1
goto M
N:ad=76
f=f+1
l=l+ad
z=z+ad
goto L
O:af=c+z
ag=0
*_i32(a,uint32(af+3620))=ag
*_i32(a,uint32(af)+uint32(_consts[150]))=ag
B=e
goto f
P:ah=c+l
ai=ae<<2
a1= *_i32(a,uint32(ab+(aa+(k+4304))+ai))
*_i32(a,uint32(ah+3848))=a1
a2= *_i32(a,uint32(ai+(k+656+aa+ab)))
*_i32(a,uint32(ah+200))=a2
B=e
goto f
y:ak=int32(bc)
m.G0=b
al=4
am= *_i32(a,uint32(ak+al))
C= *_i32(a,uint32(ak))
an=b+al
ao= *_i32(a,uint32(C)+4)
if ao==0{goto g
}
if an==0{goto g
}
ba= *_i32(a,uint32(C))
if ba==an{goto Q
}
D=0
R:if D!=0{F=am
G=D
goto h
}
Fn14365(m,C,am)
a=m.M
bb=m.ExcPending
if bb!=0{goto z
}
base.Wasm_trap_unreachable()
for{}
g:base.Wasm_trap_unreachable()
for{}
Q:D=ao
goto R
}
func Fn29297(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int32,l6 int32,l7 int32,l8 int32){a:=m.M
var v,at,b,au,c,o,p,E,F,G,H,w,q,av,aw,ax int32
var ay,r,az,aA,x,y,I,z,g,s,d,e,f,aB,J,aC int32
var aD,aE,aF,aG,aH,K,aI,aJ,L,aK,aL,N,aM,O,A,P int32
var aN,aO,Q,aP,aQ,t,R,S,aR,T,U,V,W,X,Y,B int32
var C,Z,aa,ab,h,i,u,j,ac,aS,aT,aU,ad,ae,af,aV int32
var aW,aX,ag,ah,ai,aj,ak,al,am,an,D,aY,aZ,ao,ap,aq int32
var a0,ar,a1,a2,k,l,n,as int32
var a3,a4 int64
v=0
at=m.G0
b=at-192
m.G0=b
au= *_i32(a,uint32(l0)+4048)
c= *_i32(a,uint32(au))
o=c+28
base.MemoryCopy(m,b+156,o,int32(36))
p=l7*44
E= *_i32(a,uint32(p)+uint32(_consts[151]))
if v<E{goto e
}
F=v
f:G=0
if G<l8{goto g
}
H=G
h:w=l6<<3
q=l2+16
av=int32(*_u8(a,uint32(c)+25))
aw= *_i32(a,uint32(l2))
ax=Fn29298(m,l0,l1,l2,l3,c+8)
a=m.M
ay=m.ExcPending
if ay!=0{goto c
}
r=base.B2i32(aw==0)
az= *_i32(a,uint32(l0)+4)
aA= *_i32(a,uint32(l0))
x=255
y=av
I=ax
z=v
i:if z==H{as=y
goto d
}
g=0
s=p+25386246
d= -1
e=y
f=I
j:if g==F{goto k
}
if int32(uint32(x)>>(uint(g)%32))&1==0{k=d
l=e
n=f
goto a
}
aI=int32(*_u16(a,uint32(c)+10))
aJ=int32(*_u16(a,uint32(s)))
L=int32(int64(aI)+int64(aJ<<(uint(r)%32)))
*_u16(a,uint32(b)+14)=uint16(L)
aK=int32(*_u16(a,uint32(c)+8))
aL=int32(*_u16(a,uint32(s-2)))
N=int32(int64(aK)+int64(aL<<(uint(r)%32)))
*_u16(a,uint32(b)+12)=uint16(N)
aM= *_i32(a,uint32(b)+12)
*_i32(a,uint32(b)+8)=aM
O=b+8
A=0
P=int32(*_i16(a,uint32(O)+2))
aN= *_i32(a,uint32(q))
if P<aN{t=A
goto b
}
aO= *_i32(a,uint32(q)+4)
if aO<P{t=A
goto b
}
Q=int32(*_i16(a,uint32(O)))
aP= *_i32(a,uint32(q)+8)
if Q<aP{t=A
goto b
}
aQ= *_i32(a,uint32(q)+12)
t=base.B2i32(Q<=aQ)
b:if t==0{k=d
l=e
n=f
goto a
}
R=0
S=base.B2i32(w==R)
if S==R{goto l
}
m:if S==0{goto n
}
o:if l6<=1{goto p
}
T=b+12
U=b+80
V=16
W=b+V
X=int32(*_u8(a,uint32(l3)+uint32(_consts[152])))
Y=int32(*_u8(a,uint32(l3)+uint32(_consts[153])))
if uint32(Y)<uint32(X){goto q
}
B=Y
r:if uint32(B)<=16{goto s
}
C=B
t:if 112<=uint32(C){goto u
}
Z=C
v:aa=0
if aa<l6{goto w
}
ab=aa
x:h=W
i=U
u=0
j=0
y:if base.B2i32(u==ab)==0{goto z
}
am=1
an=j&255
if uint32(an)<=uint32(am){goto A
}
D=an
B: *_u8(a,uint32(c)+25)=uint8(D)
aY=int32(*_u16(a,uint32(b)+14))
aZ=int32(*_i16(a,uint32(b)+12))
ao=aY
ap=D
aq=aZ
C:a0=Fn26225(m,ap&255,b+80,b+16,l3,base.I32_extend16_s(aq),base.I32_extend16_s(ao),o,aA,az)
a=m.M
if a0!=0{k=d
l=e
n=f
goto a
}
ar=Fn29298(m,l0,l1,l2,l3,b+12)
a=m.M
a1=m.ExcPending
if a1!=0{goto c
}
if uint32(f)<=uint32(ar){k=d
l=e
n=f
goto a
}
base.MemoryCopy(m,b+156,o,int32(36))
a2=int32(*_u8(a,uint32(c)+25))
k=g
l=a2
n=ar
a:g=g+1
s=s+4
d=k
e=l
f=n
goto j
e:F=E
goto f
g:H=l8
goto h
c:return
D:base.MemoryCopy(m,o,b+156,int32(36))
*_u8(a,uint32(c)+25)=uint8(as)
m.G0=b+192
return
d:goto D
k:if d== -1{as=e
goto d
}
if 0<=d{goto E
}
K=x
F:x=K
y=e
I=f
z=z+1
goto i
E:aB=int32(*_u16(a,uint32(c)+8))
J=p+25386244+d<<2
aC=int32(*_u16(a,uint32(J)))
aD=int32(int64(aB)+int64(aC<<(uint(r)%32)))
*_u16(a,uint32(c)+8)=uint16(aD)
aE=int32(*_u16(a,uint32(c)+10))
aF=int32(*_u16(a,uint32(J)+2))
aG=int32(int64(aE)+int64(aF<<(uint(r)%32)))
*_u16(a,uint32(c)+10)=uint16(aG)
aH=int32(*_u8(a,uint32(d+(p+25386276))))
K=aH
goto F
l:base.MemoryCopy(m,b+80,l4,w)
goto m
n:base.MemoryCopy(m,b+16,l5,w)
goto o
p:aR=int32(*_u8(a,uint32(c)+25))
ao=L
ap=aR
aq=N
goto C
q:B=X
goto r
s:C=V
goto t
u:Z=112
goto v
w:ab=l6
goto x
z:ac=4
aS= *_i32(a,uint32(h+ac))
aT= *_i32(a,uint32(i+ac))
aU=int32(*_i16(a,uint32(T)))
ad=aS-(aT+aU)
ae=31
af=ad>>(uint(ae)%32)
aV= *_i32(a,uint32(h))
aW= *_i32(a,uint32(i))
aX=int32(*_i16(a,uint32(T)+2))
ag=aV-(aW+aX)
ah=ag>>(uint(ae)%32)
if uint32(ad^af-af+(ag^ah-ah))<=uint32(Z){goto G
}
ak=j
H:al=8
h=h+al
i=i+al
u=u+1
j=ak
goto y
G:ai=j&255
if ai!=u{goto I
}
J:ak=j+1
goto H
I:aj=ai<<3
a3= *_i64(a,uint32(i))
*_i64(a,uint32(U+aj))=a3
a4= *_i64(a,uint32(h))
*_i64(a,uint32(W+aj))=a4
goto J
A:D=am
goto B
}
func Fn29427(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32,l5 int64){a:=m.M
var f,l,b,n,ay,az,J,e,K,L,aA,aB,N,O,P,Q int32
var R,o,S,T,aC,aD,U,g,V,d,h,p,aE,W,X,aF int32
var Y,aG,aH,q,Z,aa,aI,i,j,ab,c,r,s,aJ,aK,t int32
var u,v,aL,aM,ac,aN,ad,ae,af,ag,w,x,y,z,A,B int32
var ah,ai,aj,ak,al,am,an,ao,ap,C,aq,k,D,E,aO,aP int32
var ar,F,as,G,at int32
var au,av,aQ,H,I,aR int64
var aS,aT,aU,aw,ax float64
f=0
l=m.G0
b=l+ -64
m.G0=b
n= *_i32(a,uint32(l0))
ay= *_i32(a,uint32(n)+uint32(_consts[154]))
az= *_i32(a,uint32(l1)+48)
J=ay-base.B2i32(az==f)
e= *_i32(a,uint32(n)+uint32(_consts[155]))
if e==f{o=f
goto b
}
if l5<=0{o=f
goto b
}
if J<=0{goto d
}
K=J*100+e
if 1024<=e{goto e
}
N=K
O=e
f:aQ=base.I64_div_s(l5*base.I64_extend_i32_s(O),base.I64_extend_i32_s(N))
P=base.I32_wrap_i64(aQ)
Q=0
if Q<P{goto g
}
R=Q
h:o=R
b:S=o
i:T=1
aC= *_i32(a,uint32(l0)+uint32(_consts[156]))
aD= *_i32(a,uint32(l0)+uint32(_consts[157]))
U=int32(int64(T<<(uint(aC+8)%32))|int64(T<<(uint(aD)%32)))
g= *_i32(a,uint32(l0)+uint32(_consts[158]))
V= *_i32(a,uint32(l0))
d=S
h=24036
p=g+116
j:aE= *_i32(a,uint32(g)+112)
if h-24036<=aE{goto k
}
j= *_i32(a,uint32(l2)+uint32(_consts[159]))
H=0
*_i64(a,uint32(b)+48)=H
*_i64(a,uint32(b)+40)=H
*_i64(a,uint32(b)+32)=H
ab=0
*_i32(a,uint32(b)+56)=ab
c=base.B2i32(l3!=ab)
if c<j{goto l
}
r=c
m:s= *_i32(a,uint32(l2)+2752)
aJ= *_i32(a,uint32(l1)+48)
aK= *_i32(a,uint32(n)+uint32(_consts[154]))
t=r-c
u=l2+c
v=c<<2+l2+752
n:if t!=0{goto o
}
*_i32(a,uint32(b)+24)=0
I=0
*_i64(a,uint32(b)+16)=I
*_i64(a,uint32(b)+8)=I
*_i64(a,uint32(b))=I
ae=1
if s<=ae{goto p
}
af=s
q:ag=4
w=af-1
x=l+ -32|ag
y=s-2
z=b|ag
A=d
B=25557432
r:if w!=0{goto s
}
if l4!=0{goto t
}
am=0
u:an=1
ao=aK-base.B2i32(aJ==0)
if ao<=an{goto v
}
ap=ao
w:aR=base.I64_div_s(l5-base.I64_extend_i32_s(am),base.I64_extend_i32_u(ap))
C=base.I32_wrap_i64(aR)
aq=l2+4760
k=aq+c<<2
D=r-c
E=l2+c
x:if D!=0{goto y
}
if j<250{goto z
}
A:m.G0=b- -64
return
d:au=2147483647
if uint64(au)<=uint64(l5){goto B
}
av=l5
C:S=base.I32_wrap_i64(av)
goto i
B:av=au
goto C
e:L=int32(uint32(e)>>10)
aA=base.I32_div_u_s(K,L)
aB=base.I32_div_u_s(e,L)
N=aA
O=aB
goto f
g:R=P
goto h
k:W= *_i32(a,uint32(p))
if W&U!=U{goto D
}
X=0
E:if X!=0{i=d
goto a
}
aF= *_i32(a,uint32(l0))
Y=int32(*_u8(a,uint32(aF+h)))
if 27<uint32(Y){i=d
goto a
}
aG=int32(*_u8(a,uint32(g)+321))
aH=int32(*_i8(a,uint32(g)+69))
aS=Fn29240(m,Y,aG,aH)
a=m.M
aT= *_f64(a,uint32(l0)+uint32(_consts[160]))
q=base.I32_trunc_sat_f64_s(base.F64_div(aS,aT))<<2
if d<=q{i=d
goto a
}
Z= *_i32(a,uint32(V)+uint32(_consts[154]))
aa=base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(base.F64_mul(base.F64_convert_i32_s(Z),float64(100)),base.F64_convert_i32_s(q)),base.F64_convert_i64_s(l5-base.I64_extend_i32_s(q))))
*_i32(a,uint32(V)+uint32(_consts[155]))=aa
aI=Fn29428(m,Z,aa,l5)
a=m.M
i=aI
a:d=i
h=h+1
p=p+4
goto j
D:X=W
goto E
l:r=j
goto m
o:aL=int32(*_u8(a,uint32(u)))
switch aL-3{case 0,3:goto F
default:}
G:ad=1
t=t-ad
u=u+ad
v=v+4
goto n
F:aM= *_i32(a,uint32(v))
ac=l+ -32+aM<<2
aN= *_i32(a,uint32(ac))
*_i32(a,uint32(ac))=aN+1
goto G
p:af=ae
goto q
s:if y!=0{goto H
}
aw=float64(1)
I:ax=base.F64_mul(aw,base.F64_convert_i32_s(A))
ah=1
ai= *_i32(a,uint32(x))
if ai<=ah{goto J
}
aj=ai
K: *_i32(a,uint32(z))=base.I32_trunc_sat_f64_s(base.F64_div(ax,base.F64_convert_i32_u(aj)))
ak=1
al=4
w=w-ak
x=x+al
y=y-ak
z=z+al
A=A-base.I32_trunc_sat_f64_s(ax)
B=B+8
goto r
H:aU= *_f64(a,uint32(B))
aw=aU
goto I
J:aj=ah
goto K
t:am=d
goto u
v:ap=an
goto w
y:aO=int32(*_u8(a,uint32(E)))
switch aO-3{case 0,3:goto L
case 1,2:G=0
goto c
default:}
G=C
c: *_i32(a,uint32(k))=G
at=1
k=k+4
D=D-at
E=E+at
goto x
L:aP= *_i32(a,uint32(k-4008))
ar= *_i32(a,uint32(b+aP<<2))
F=ar+C
if base.B2i32(C<0)^base.B2i32(F<ar)!=0{goto M
}
as=F
N:G=as
goto c
M:as=F>>31^ -2147483648
goto N
z: *_i32(a,uint32(aq+j<<2))=0
goto A
}
func Fn30349(m*base.Module,l0 int32){a:=m.M
var h,n,Q,w,e,f,x,g,i,y,j,k,z,R,l,S int32
var T,A,U,o,B,C,p,D,q,V,E,F,W,X,r,G int32
var Y,Z,aa,ab,ac,b,H,I,c,d,J,K,s,t,u,v int32
var L,N,ad,ae,O,P int32
var af int64
h=0
n= *_i32(a,uint32(l0)+172)
if n!=0{goto c
}
r= *_i32(a,uint32(l0)+60)
if 5<=r{goto d
}
b=r
e: *_i32(a,uint32(l0)+244)=b
if b<=0{goto a
}
H=b&3
I= *_i32(a,uint32(l0)+68)
if 4<=uint32(b){goto f
}
t=h
g:u=t<<2+l0+248
v=I+t*84
L=H
h: *_i32(a,uint32(u))=v
N=L-1
if N!=0{u=u+4
v=v+84
L=N
goto h
}
a:ad= *_i32(a,uint32(l0)+332)
ae= *_i32(a,uint32(ad)+20)
if ae!=0{goto i
}
O=0
*_i32(a,uint32(l0)+324)=O
*_i64(a,uint32(l0)+316)=270582939648
P=O
j: *_i32(a,uint32(l0)+328)=P
i:return
c:Q= *_i32(a,uint32(l0)+332)
w= *_i32(a,uint32(Q)+44)
e=n+w*36
f= *_i32(a,uint32(e))
*_i32(a,uint32(l0)+244)=f
if f<=0{goto b
}
x=f&3
g= *_i32(a,uint32(l0)+68)
if 4<=uint32(f){goto k
}
B=h
l:C=B<<2
p=C+w*36+n+4
D=x
q=l0+C+248
m:V= *_i32(a,uint32(p))
*_i32(a,uint32(q))=g+V*84
E=4
F=D-1
if F!=0{p=p+E
D=F
q=q+E
goto m
}
b:W= *_i32(a,uint32(e)+20)
*_i32(a,uint32(l0)+316)=W
af= *_i64(a,uint32(e)+24)
*_i64(a,uint32(l0)+320)=af
X= *_i32(a,uint32(e)+32)
P=X
goto j
k:i=0
y=h
n:j=l0+i
k=i+e
z=4
R= *_i32(a,uint32(k+z))
l=84
*_i32(a,uint32(j+248))=g+R*l
S= *_i32(a,uint32(k+8))
*_i32(a,uint32(j+252))=g+S*l
T= *_i32(a,uint32(k+12))
*_i32(a,uint32(j+256))=g+T*l
A=16
U= *_i32(a,uint32(k+A))
*_i32(a,uint32(j+260))=g+U*l
o=y+z
if f&2147483644!=o{i=i+A
y=o
goto n
}
if x==0{goto b
}
B=o
goto l
d:G= *_i32(a,uint32(l0))
*_i32(a,uint32(G)+24)=r
*_i32(a,uint32(G)+20)=26
Y= *_i32(a,uint32(l0))
*_i32(a,uint32(Y)+28)=4
Z= *_i32(a,uint32(l0))
aa= *_i32(a,uint32(Z))
m.T0[aa].(func(*base.Module,int32))(m,l0)
a=m.M
ab=m.ExcPending
if ab==0{ac= *_i32(a,uint32(l0)+60)
b=ac
goto e
}
return
f:c=I+252
d=l0+260
J=h
o: *_i32(a,uint32(d))=c
K=4
*_i32(a,uint32(d-K))=c-84
*_i32(a,uint32(d-8))=c-168
*_i32(a,uint32(d-12))=c-252
s=J+K
if b&2147483644!=s{c=c+336
d=d+16
J=s
goto o
}
if H==0{goto a
}
t=s
goto g
}
func Fn30616(m*base.Module,l0 int32){a:=m.M
var d,b,j,k,l,n,o,p,q,r,e,c,s,t,u,v int32
var w,x,y,z,A int32
var B,C,D,E,F,G,H,I,J,K,L,N,O,P,f,Q float32
var R,g,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,af float32
var ag,ah,ai,aj,ak,al,am,an,ao,ap,h,aq,ar,i,as,at float32
var au,av,aw,ax,ay,az,aA,aB float32
d=0
for{b=l0+d
j=b+16
B= *_f32(a,uint32(b))
k=b+28
C= *_f32(a,uint32(k))
D=base.F32_add(B,C)
l=b+12
E= *_f32(a,uint32(l))
F= *_f32(a,uint32(j))
G=base.F32_add(E,F)
H=base.F32_add(D,G)
n=b+4
I= *_f32(a,uint32(n))
o=b+24
J= *_f32(a,uint32(o))
K=base.F32_add(I,J)
p=b+8
L= *_f32(a,uint32(p))
q=b+20
N= *_f32(a,uint32(q))
O=base.F32_add(L,N)
P=base.F32_add(K,O)
*_f32(a,uint32(j))=base.F32_sub(H,P)
*_f32(a,uint32(b))=base.F32_add(P,H)
f=base.F32_sub(D,G)
Q=float32(0.70710677)
R=base.F32_mul(base.F32_add(f,base.F32_sub(K,O)),Q)
*_f32(a,uint32(o))=base.F32_sub(f,R)
*_f32(a,uint32(p))=base.F32_add(f,R)
g=base.F32_sub(B,C)
S=base.F32_sub(I,J)
T=base.F32_sub(L,N)
U=base.F32_mul(base.F32_add(S,T),Q)
V=base.F32_sub(g,U)
W=base.F32_add(T,base.F32_sub(E,F))
X=base.F32_add(g,S)
Y=base.F32_mul(base.F32_sub(W,X),float32(0.38268343))
Z=base.F32_add(base.F32_mul(W,float32(0.5411961)),Y)
*_f32(a,uint32(q))=base.F32_add(V,Z)
*_f32(a,uint32(l))=base.F32_sub(V,Z)
aa=base.F32_add(g,U)
ab=base.F32_add(base.F32_mul(X,float32(1.306563)),Y)
*_f32(a,uint32(k))=base.F32_sub(aa,ab)
*_f32(a,uint32(n))=base.F32_add(aa,ab)
r=d+32
if r!=256{d=r
continue
}
break
break
}
e=0
for{c=l0+e
s=c+128
ac= *_f32(a,uint32(c))
t=c+224
ad= *_f32(a,uint32(t))
ae=base.F32_add(ac,ad)
u=c+96
af= *_f32(a,uint32(u))
ag= *_f32(a,uint32(s))
ah=base.F32_add(af,ag)
ai=base.F32_add(ae,ah)
v=32
w=c+v
aj= *_f32(a,uint32(w))
x=c+192
ak= *_f32(a,uint32(x))
al=base.F32_add(aj,ak)
y=c- -64
am= *_f32(a,uint32(y))
z=c+160
an= *_f32(a,uint32(z))
ao=base.F32_add(am,an)
ap=base.F32_add(al,ao)
*_f32(a,uint32(s))=base.F32_sub(ai,ap)
*_f32(a,uint32(c))=base.F32_add(ap,ai)
h=base.F32_sub(ae,ah)
aq=float32(0.70710677)
ar=base.F32_mul(base.F32_add(h,base.F32_sub(al,ao)),aq)
*_f32(a,uint32(x))=base.F32_sub(h,ar)
*_f32(a,uint32(y))=base.F32_add(h,ar)
i=base.F32_sub(ac,ad)
as=base.F32_sub(aj,ak)
at=base.F32_sub(am,an)
au=base.F32_mul(base.F32_add(as,at),aq)
av=base.F32_sub(i,au)
aw=base.F32_add(at,base.F32_sub(af,ag))
ax=base.F32_add(i,as)
ay=base.F32_mul(base.F32_sub(aw,ax),float32(0.38268343))
az=base.F32_add(base.F32_mul(aw,float32(0.5411961)),ay)
*_f32(a,uint32(z))=base.F32_add(av,az)
*_f32(a,uint32(u))=base.F32_sub(av,az)
aA=base.F32_add(i,au)
aB=base.F32_add(base.F32_mul(ax,float32(1.306563)),ay)
*_f32(a,uint32(t))=base.F32_sub(aA,aB)
*_f32(a,uint32(w))=base.F32_add(aA,aB)
A=e+4
if A!=v{e=A
continue
}
break
break
}
return
}
func Fn31782(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var A,B,C,b,D,i,E,c,F,G,H,I,J,K,L,N int32
var j,k,l,n,o,p,q,O,P,Q,e,f,r,R,s,S int32
var g,t,T,U,V,u,W,X,Y,Z,v,aa,ab,ac,ad,w int32
var ae,af,ag,ah,ai,x,aj,y,ak,z,d,al,h,am,an int32
A=m.G0
B=m.G4
if A-B<65536{goto e
}
C=m.G0
b=C-48
m.G0=b
D= *_i32(a,uint32(l2))
if 0<D{goto a
}
i=l1+ -2440588
*_i32(a,uint32(b+44))=i
if 1^base.B2i32(i<l1)!=0{goto f
}
E=int32(*_i8(a,uint32(l0)+156))
c= *_i32(a,uint32(l0)+152)
F= *_i32(a,uint32(l0))
G= *_i32(a,uint32(F)+232)
m.T0[G].(func(*base.Module,int32,int32,int32))(m,b+32,l0,l2)
a=m.M
H=m.ExcPending
if H!=0{goto b
}
I= *_i32(a,uint32(l2))
if 0<I{goto a
}
J= *_i32(a,uint32(b)+44)
Fn31773(m,b+16,b+32,c,J,l2)
a=m.M
K=m.ExcPending
if K!=0{goto b
}
L= *_i32(a,uint32(l2))
if 0<L{goto a
}
N=int32(*_u8(a,uint32(b)+29))
*_u8(a,uint32(l0)+232)=uint8(N)
j=c+ -1
*_i32(a,uint32(b+12))=j
if 1^base.B2i32(j<c)==0{goto g
}
h: *_i32(a,uint32(l2))=1
a:m.G0=b+48
return
e:base.Wasm_trap_unreachable()
for{}
f: *_i32(a,uint32(l2))=1
goto a
b:return
i:l= *_i32(a,uint32(b)+16)
if base.B2i32(E<=5)&base.B2i32(10<l)!=0{goto c
}
n= *_i32(a,uint32(b)+12)
o=n+1
*_i32(a,uint32(b+12))=o
if 0^base.B2i32(o<n)==0{goto j
}
k: *_i32(a,uint32(l2))=1
goto a
g:k=c+2636
*_i32(a,uint32(b+8))=k
if 0^base.B2i32(k<c)==0{goto i
}
goto h
c:O= *_i32(a,uint32(b)+24)
P= *_i32(a,uint32(b)+44)
Q= *_i32(a,uint32(b)+8)
e=Q-1
f=60
r=b+4
if 0<=e{goto l
}
s=1
S=base.I32_div_s(e+s,f)
g=S-s
m:if r!=0{goto n
}
o:t=Fn31772(m,b+32,c,l2)
a=m.M
T=m.ExcPending
if T!=0{goto b
}
U= *_i32(a,uint32(l2))
if 0<U{goto a
}
V= *_i32(a,uint32(b)+44)
if V<t{goto p
}
v=t
q:aa= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b)+4)=aa+1
ab= *_i32(a,uint32(b)+44)
ac= *_i32(a,uint32(l0))
ad= *_i32(a,uint32(ac)+152)
w=m.T0[ad].(func(*base.Module,int32,int32,int32)int32)(m,l0,19,0)
a=m.M
ae=m.ExcPending
if ae!=0{goto b
}
af= *_i32(a,uint32(b)+12)
if af<w{goto r
}
s:ah= *_i32(a,uint32(l0))
ai= *_i32(a,uint32(ah)+152)
x=m.T0[ai].(func(*base.Module,int32,int32,int32)int32)(m,l0,19,3)
a=m.M
aj=m.ExcPending
if aj!=0{goto b
}
y= *_i32(a,uint32(b)+12)
if y<=x{z=y
goto d
}
ak=int32(*_u8(a,uint32(l0)+140))
if int32(uint32(ak)>>4)&1!=0{z=x
goto d
}
*_i32(a,uint32(l2))=1
goto a
j:p= *_i32(a,uint32(b)+8)
q=p+1
*_i32(a,uint32(b+8))=q
if 0^base.B2i32(q<p)==0{goto c
}
goto k
l:R=base.I32_div_s(e,f)
g=R
goto m
n: *_i32(a,uint32(r))=e-f*g
goto o
p:u=c+ -1
*_i32(a,uint32(b))=u
if 1^base.B2i32(u<c)!=0{goto t
}
W= *_i32(a,uint32(b))
X=Fn31772(m,b+32,W,l2)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
Z= *_i32(a,uint32(l2))
if 0<Z{goto a
}
v=X
goto q
t: *_i32(a,uint32(l2))=1
goto a
r:ag=int32(*_u8(a,uint32(l0)+140))
if int32(uint32(ag)>>4)&1!=0{*_i32(a,uint32(b)+12)=w
goto s
}
*_i32(a,uint32(l2))=1
goto a
d:d=1
*_u8(a,uint32(l0)+102)=uint8(d)
al= *_i32(a,uint32(b)+20)
*_i32(a,uint32(l0)+96)=al
h=257
*_u16(a,uint32(l0)+122)=uint16(h)
am=int32(*_u8(a,uint32(b)+28))
*_i32(a,uint32(l0)+92)=am
*_u8(a,uint32(l0)+119)=uint8(d)
*_i32(a,uint32(l0)+80)=z
*_i32(a,uint32(l0)+4)=g+d
*_u16(a,uint32(l0)+100)=uint16(h)
an= *_i32(a,uint32(b)+4)
*_i32(a,uint32(l0)+8)=an
*_i32(a,uint32(l0)+24)=P-O+d
*_u16(a,uint32(l0)+105)=uint16(h)
*_i32(a,uint32(l0)+28)=ab-v+d
*_i32(a,uint32(l0)+12)=l-d
goto a
}
func Fn31889(m*base.Module,l0 int32,l1 int32,l2 int32)int32{a:=m.M
var c,b,f,g,h,i,j,k,d,e,l int32
_,_=h,j
c=2
*_u16(a,uint32(l0)+1864)=uint16(c)
*_u16(a,uint32(l0)+1800)=uint16(c)
*_u16(a,uint32(l0)+1736)=uint16(c)
*_u16(a,uint32(l0)+1672)=uint16(c)
*_u16(a,uint32(l0)+1608)=uint16(c)
*_u16(a,uint32(l0)+1544)=uint16(c)
*_u16(a,uint32(l0)+1480)=uint16(c)
*_u16(a,uint32(l0)+1416)=uint16(c)
*_u16(a,uint32(l0)+1352)=uint16(c)
*_u16(a,uint32(l0)+1288)=uint16(c)
*_u16(a,uint32(l0)+1224)=uint16(c)
*_u16(a,uint32(l0)+1160)=uint16(c)
*_u16(a,uint32(l0)+1096)=uint16(c)
*_u16(a,uint32(l0)+1032)=uint16(c)
*_u16(a,uint32(l0)+968)=uint16(c)
*_u16(a,uint32(l0)+904)=uint16(c)
*_u16(a,uint32(l0)+840)=uint16(c)
*_u16(a,uint32(l0)+776)=uint16(c)
*_u16(a,uint32(l0)+712)=uint16(c)
*_u16(a,uint32(l0)+648)=uint16(c)
*_u16(a,uint32(l0)+584)=uint16(c)
*_u16(a,uint32(l0)+520)=uint16(c)
*_u16(a,uint32(l0)+456)=uint16(c)
*_u16(a,uint32(l0)+392)=uint16(c)
*_u16(a,uint32(l0)+328)=uint16(c)
*_u16(a,uint32(l0)+264)=uint16(c)
*_u16(a,uint32(l0)+200)=uint16(c)
*_u16(a,uint32(l0)+136)=uint16(c)
*_u16(a,uint32(l0)+72)=uint16(c)
*_u16(a,uint32(l0)+8)=uint16(c)
b=26254004
*_i32(a,uint32(l0)+1860)=b
*_i32(a,uint32(l0)+1796)=b
*_i32(a,uint32(l0)+1732)=b
*_i32(a,uint32(l0)+1668)=b
*_i32(a,uint32(l0)+1604)=b
*_i32(a,uint32(l0)+1540)=b
*_i32(a,uint32(l0)+1476)=b
*_i32(a,uint32(l0)+1412)=b
*_i32(a,uint32(l0)+1348)=b
*_i32(a,uint32(l0)+1284)=b
*_i32(a,uint32(l0)+1220)=b
*_i32(a,uint32(l0)+1156)=b
*_i32(a,uint32(l0)+1092)=b
*_i32(a,uint32(l0)+1028)=b
*_i32(a,uint32(l0)+964)=b
*_i32(a,uint32(l0)+900)=b
*_i32(a,uint32(l0)+836)=b
*_i32(a,uint32(l0)+772)=b
*_i32(a,uint32(l0)+708)=b
*_i32(a,uint32(l0)+644)=b
*_i32(a,uint32(l0)+580)=b
*_i32(a,uint32(l0)+516)=b
*_i32(a,uint32(l0)+452)=b
*_i32(a,uint32(l0)+388)=b
*_i32(a,uint32(l0)+324)=b
*_i32(a,uint32(l0)+260)=b
*_i32(a,uint32(l0)+196)=b
*_i32(a,uint32(l0)+132)=b
*_i32(a,uint32(l0)+68)=b
*_i32(a,uint32(l0)+4)=b
*_i32(a,uint32(l0))=25837984
f=Fn34402(m,l0+1928,l1)
a=m.M
g=m.ExcPending
if g!=0{goto a
}
h=Fn34399(m,l0+1964)
a=m.M
i=m.ExcPending
if i!=0{goto a
}
j=Fn34399(m,l0+2000)
a=m.M
k=m.ExcPending
if k!=0{goto a
}
*_i64(a,uint32(l0)+2426)=0
d=2
*_u16(a,uint32(l0)+2364)=uint16(d)
*_i32(a,uint32(l0)+2360)=b
*_u16(a,uint32(l0)+2300)=uint16(d)
*_i32(a,uint32(l0)+2296)=b
*_u16(a,uint32(l0)+2236)=uint16(d)
*_i32(a,uint32(l0)+2232)=b
*_u16(a,uint32(l0)+2172)=uint16(d)
*_i32(a,uint32(l0)+2168)=b
*_u16(a,uint32(l0)+2108)=uint16(d)
*_i32(a,uint32(l0)+2104)=b
*_u16(a,uint32(l0)+2044)=uint16(d)
*_i32(a,uint32(l0)+2040)=b
e=0
*_i32(a,uint32(l0)+2036)=e
*_u8(a,uint32(l0)+2434)=uint8(e)
Fn31886(m,l0,f,l2,e,e)
a=m.M
l=m.ExcPending
if l==0{return l0
}
a:return 0
}
func Fn32430(m*base.Module,l0 int32){a:=m.M
var f,i,s,g,t,u,K,v,L,j,k,w,l,N,x int64
var O,c,P,Q,R,S,T,n,y,z,U,b,A,h,V,B int32
var W,d,C,o,X,D,E,Y,p,F,q,e,Z,aa,G,ab int32
var ac,ad,ae,H,I,r,af,ag,ah,J,ai int32
var aj float64
f=0
O=m.G0
c=O-48
m.G0=c
P= *_i32(a,uint32(l0)+32)
aj= *_f64(a,uint32(l0)+24)
Fn32391(m,aj,c+16,18,c+15,c+8,c+4)
a=m.M
Q=int32(*_u8(a,uint32(l0)+56))
if Q==1{goto d
}
e:n=0
*_i32(a,uint32(l0)+44)=n
*_i32(a,uint32(l0)+32)=n
i=0
*_i64(a,uint32(l0)+24)=i
*_u8(a,uint32(l0)+17)=uint8(n)
*_i64(a,uint32(l0)+8)=i
*_i64(a,uint32(l0)+48)=i
y=16
z=c+y
U= *_i32(a,uint32(c)+4)
b= *_i32(a,uint32(c)+8)
if b<=y{goto f
}
V=int32(*_u8(a,uint32(l0)+56))
if V==0{goto g
}
d= *_i32(a,uint32(l0)+52)
if b<=d{goto a
}
C=b<<1
o=Fn34278(m,C)
a=m.M
X=m.ExcPending
if X!=0{goto b
}
D= *_i32(a,uint32(l0)+48)
if d!=0{goto h
}
i:E=b-d
if E!=0{goto j
}
k:Fn34280(m,D)
a=m.M
Y=m.ExcPending
if Y!=0{goto b
}
*_i32(a,uint32(l0)+52)=C
*_i32(a,uint32(l0)+48)=o
a:p=1
*_u8(a,uint32(l0)+56)=uint8(p)
F=b+z
q=F-p
e=0
l:Z= *_i32(a,uint32(l0)+48)
aa=int32(*_u8(a,uint32(q)))
G=48
ab=aa-G
*_u8(a,uint32(Z+e))=uint8(ab)
ac= *_i32(a,uint32(l0)+48)
ad=int32(*_u8(a,uint32(F+(e^-2))))
ae=ad-G
*_u8(a,uint32(ac+e+1))=uint8(ae)
H=2
I=q-H
r=e+H
if b&2147483646!=r{q=I
e=r
goto l
}
if b&p==0{goto c
}
af= *_i32(a,uint32(l0)+48)
ag=int32(*_u8(a,uint32(I)))
ah=ag-48
*_u8(a,uint32(af+r))=uint8(ah)
c: *_i32(a,uint32(l0)+12)=b
J=U-b
*_i32(a,uint32(l0)+8)=J
ai=1
*_u8(a,uint32(l0)+57)=uint8(ai)
*_i32(a,uint32(l0)+8)=J+P
m.G0=c+48
return
d:R= *_i32(a,uint32(l0)+48)
Fn34280(m,R)
a=m.M
S=m.ExcPending
if S==0{T=0
*_u8(a,uint32(l0)+56)=uint8(T)
goto e
}
b:return
f:if b<=0{goto m
}
A=b+z
if b!=1{goto n
}
w=f
l=f
o:N=int64(*_i8(a,uint32(A+(base.I32_wrap_i64(l)^-1))))
x=(N-48)<<(uint(l<<2)%64)|w
p: *_i64(a,uint32(l0)+48)=x
goto c
m: *_i64(a,uint32(l0)+48)=0
goto c
n:s=base.I64_extend_i32_u(b)
h=A-2
g=4
t=f
u=f
q:K=int64(*_i8(a,uint32(h+1)))
v=48
L=int64(*_i8(a,uint32(h)))
j=(K-v)<<(uint(g-4)%64)|t|(L-v)<<(uint(g)%64)
k=u+2
if s&2147483646!=k{h=h-2
g=g+8
t=j
u=k
goto q
}
if s&1==0{x=j
goto p
}
w=j
l=k
goto o
g:B=Fn34278(m,b)
a=m.M
W=m.ExcPending
if W!=0{goto b
}
*_i32(a,uint32(l0)+52)=b
*_i32(a,uint32(l0)+48)=B
if b==0{goto a
}
base.MemoryFill(m,B,int32(0),b)
goto a
h:base.MemoryCopy(m,o,D,d)
goto i
j:base.MemoryFill(m,d+o,int32(0),E)
goto k
}
func Fn32962(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32){a:=m.M
var aw,ax,ay,b,az,aA,aB,aC,o,i,aD,N,aE,aF,aG,aH int32
var aI,aJ,v,O,aK,P,w,Q,R,aL,S,aM,aN,T,U,j int32
var aO,aP,aQ,aR,aS,x,aT,V,y,W,X,aU,Y,aV,aW,Z int32
var aX,aY,aZ,a0,c,f,a1,p,a2,a3,a4,a5,a6,k,q,aa int32
var a7,a8,ab,z,a9,ba,bb,A,bc,ac,B,ad,ae,bd,af,be int32
var bf,ag,bg,bh,bi,bj,d,g,bk,r,bl,bm,bn,bo,bp,l int32
var s,ah,bq,br,ai,C,bs,bt,bu,D,bv,aj,E,ak,al,bw int32
var am,bx,by,an,bz,bA,bB,bC,e,h,bD,t,bE,bF,bG,bH int32
var bI,n,u,ao,bJ,bK,ap,F,bL,bM,bN,G,aq,bO,H,I int32
var J,bP,ar,K,as,at,bQ,au,bR,bS,av,L int32
_,_,_=a9,bs,bL
aw=m.G0
ax=m.G4
if aw-ax<65536{goto q
}
ay=m.G0
b=ay-128
m.G0=b
az= *_i32(a,uint32(l2))
aA= *_i32(a,uint32(az)+40)
m.T0[aA].(func(*base.Module,int32,int32,int32))(m,b+104,l2,l4)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC= *_i32(a,uint32(l4))
if 0<aC{goto b
}
o= *_i32(a,uint32(b)+112)
i= *_i32(a,uint32(l0)+4)
aD= *_i32(a,uint32(i)+4)
if aD<o{goto r
}
s:v=b+104
O=0
aK= *_i32(a,uint32(v)+8)
if aK<=O{U=O
goto t
}
P= *_i32(a,uint32(v))
if P!=0{goto u
}
aM= *_i32(a,uint32(v)+4)
aN= *_i32(a,uint32(aM+0))
T=aN
v: *_i32(a,uint32(l2)+12)=T
U=1
t:if U==0{goto b
}
j=1
w:aO= *_i32(a,uint32(l2))
aP= *_i32(a,uint32(aO)+40)
m.T0[aP].(func(*base.Module,int32,int32,int32))(m,b+88,l2,l4)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR= *_i32(a,uint32(l4))
if 0<aR{goto b
}
aS= *_i32(a,uint32(b)+96)
if aS!=3{goto x
}
x=b+88
aT= *_i32(a,uint32(x)+8)
if aT<=0{goto y
}
V= *_i32(a,uint32(x))
if V!=0{goto z
}
aV= *_i32(a,uint32(x)+4)
aW= *_i32(a,uint32(aV+0))
Z=aW
A: *_i32(a,uint32(l2)+12)=Z
y: *_i32(a,uint32(b)+124)=0
aX= *_i32(a,uint32(l2))
aY= *_i32(a,uint32(aX)+16)
aZ=m.T0[aY].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+124,l4)
a=m.M
a0=m.ExcPending
if a0!=0{goto a
}
*_i32(a,uint32(b)+120)=aZ
c=b+24
f= *_i32(a,uint32(b)+124)
a1=8
*_u16(a,uint32(c)+4)=uint16(a1)
*_i32(a,uint32(c))=26254004
p= *_i32(a,uint32(b+120))
if p==0{goto B
}
if f< -1{goto c
}
if 0&base.B2i32(f== -1)!=0{goto c
}
if f== -1{goto C
}
a3=int32(*_u16(a,uint32(p+f<<1)))
if a3!=0{goto c
}
k=f
q=8
f:if k<=1023{goto D
}
*_i32(a,uint32(c)+8)=k
aa=q| -32
E: *_i32(a,uint32(c)+16)=p
*_u16(a,uint32(c)+4)=uint16(aa)
*_i32(a,uint32(c)+12)=k+1
g:a7= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+20)=a7
a8= *_i32(a,uint32(l4))
if 0<a8{z=5
goto h
}
ab=Fn33534(m,c)
a=m.M
if 0<=ab{z=ab
goto h
}
*_i32(a,uint32(l4))=1
z=5
h:a9=Fn35521(m,c)
a=m.M
ba=m.ExcPending
if ba!=0{goto a
}
bb= *_i32(a,uint32(l4))
if 0<bb{goto b
}
A=b+88
bc= *_i32(a,uint32(A)+8)
if bc<=1{goto F
}
ac= *_i32(a,uint32(A))
if ac!=0{goto G
}
be= *_i32(a,uint32(A)+4)
bf= *_i32(a,uint32(be+4))
ag=bf
H: *_i32(a,uint32(l2)+12)=ag
F: *_i32(a,uint32(b)+124)=0
bg= *_i32(a,uint32(l2))
bh= *_i32(a,uint32(bg)+16)
bi=m.T0[bh].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+124,l4)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
*_i32(a,uint32(b)+120)=bi
d=b+24
g= *_i32(a,uint32(b)+124)
bk=8
*_u16(a,uint32(d)+4)=uint16(bk)
*_i32(a,uint32(d))=26254004
r= *_i32(a,uint32(b+120))
if r==0{goto I
}
if g< -1{goto d
}
if 0&base.B2i32(g== -1)!=0{goto d
}
if g== -1{goto J
}
bm=int32(*_u16(a,uint32(r+g<<1)))
if bm!=0{goto d
}
l=g
s=8
i:if l<=1023{goto K
}
*_i32(a,uint32(d)+8)=l
ah=s| -32
L: *_i32(a,uint32(d)+16)=r
*_u16(a,uint32(d)+4)=uint16(ah)
*_i32(a,uint32(d)+12)=l+1
j:bq= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+16)=bq
br= *_i32(a,uint32(l4))
if 0<br{C=5
goto k
}
ai=Fn33534(m,d)
a=m.M
if 0<=ai{C=ai
goto k
}
*_i32(a,uint32(l4))=1
C=5
k:bs=Fn35521(m,d)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu= *_i32(a,uint32(l4))
if 0<bu{goto b
}
D=b+88
bv= *_i32(a,uint32(D)+8)
if bv<=2{goto M
}
aj= *_i32(a,uint32(D))
if aj!=0{goto N
}
bx= *_i32(a,uint32(D)+4)
by= *_i32(a,uint32(bx+8))
an=by
O: *_i32(a,uint32(l2)+12)=an
M: *_i32(a,uint32(b)+124)=0
bz= *_i32(a,uint32(l2))
bA= *_i32(a,uint32(bz)+16)
bB=m.T0[bA].(func(*base.Module,int32,int32,int32)int32)(m,l2,b+124,l4)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+120)=bB
e=b+24
h= *_i32(a,uint32(b)+124)
bD=8
*_u16(a,uint32(e)+4)=uint16(bD)
*_i32(a,uint32(e))=26254004
t= *_i32(a,uint32(b+120))
if t==0{goto P
}
if h< -1{goto e
}
if 0&base.B2i32(h== -1)!=0{goto e
}
if h== -1{goto Q
}
bF=int32(*_u16(a,uint32(t+h<<1)))
if bF!=0{goto e
}
n=h
u=8
l:if n<=1023{goto R
}
*_i32(a,uint32(e)+8)=n
ao=u| -32
S: *_i32(a,uint32(e)+16)=t
*_u16(a,uint32(e)+4)=uint16(ao)
*_i32(a,uint32(e)+12)=n+1
m:bJ= *_i32(a,uint32(b)+120)
*_i32(a,uint32(b)+12)=bJ
bK= *_i32(a,uint32(l4))
if 0<bK{F=5
goto n
}
ap=Fn33534(m,e)
a=m.M
if 0<=ap{F=ap
goto n
}
*_i32(a,uint32(l4))=1
F=5
n:bL=Fn35521(m,e)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
bN= *_i32(a,uint32(l4))
if 0<bN{goto b
}
G= *_i32(a,uint32(l0)+4)
aq= *_i32(a,uint32(G)+48)
*_i32(a,uint32(G)+48)=aq+1
bO= *_i32(a,uint32(G))
H=bO+aq*12
*_i32(a,uint32(H)+8)=F
*_i32(a,uint32(H)+4)=C
*_i32(a,uint32(H))=z
I=b+104
J=0
if j<J{L=J
goto o
}
bP= *_i32(a,uint32(I)+8)
if bP<=j{L=J
goto o
}
ar= *_i32(a,uint32(I))
if ar!=0{goto T
}
bR= *_i32(a,uint32(I)+4)
bS= *_i32(a,uint32(bR+j<<2))
av=bS
U: *_i32(a,uint32(l2)+12)=av
L=1
o:if L!=0{j=j+1
goto w
}
b:m.G0=b+128
return
q:base.Wasm_trap_unreachable()
for{}
a:return
p: *_i32(a,uint32(l4))=7
goto b
r:if o<=0{goto p
}
N=Fn34278(m,o*12)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
if N==0{goto p
}
aF=int32(*_u8(a,uint32(i)+8))
if aF!=0{goto V
}
W:aI=1
*_u8(a,uint32(i)+8)=uint8(aI)
*_i32(a,uint32(i)+4)=o
*_i32(a,uint32(i))=N
aJ= *_i32(a,uint32(l4))
if 0<aJ{goto b
}
goto s
V:aG= *_i32(a,uint32(i))
Fn34280(m,aG)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
goto W
u:w=int32(*_u16(a,uint32(P+0)))
Q= *_i32(a,uint32(l2)+4)
R= *_i32(a,uint32(Q)+32)
if R<=w{goto X
}
S=w
Y:T=S|1610612736
goto v
X:aL= *_i32(a,uint32(Q)+28)
S=aL+(w-R)
goto Y
x: *_i32(a,uint32(l4))=17
goto b
z:y=int32(*_u16(a,uint32(V+0)))
W= *_i32(a,uint32(l2)+4)
X= *_i32(a,uint32(W)+32)
if X<=y{goto Z
}
Y=y
aa:Z=Y|1610612736
goto A
Z:aU= *_i32(a,uint32(W)+28)
Y=aU+(y-X)
goto aa
B:a2=2
*_u16(a,uint32(c)+4)=uint16(a2)
goto g
C:if f!= -1{k=f
q=8
goto f
}
a5=Fn35766(m,p)
a=m.M
a6=int32(*_u16(a,uint32(c)+4))
k=a5
q=a6
goto f
c:a4=1
*_u16(a,uint32(c)+4)=uint16(a4)
*_i64(a,uint32(c)+12)=0
goto g
D:aa=q&31|k<<5
goto E
G:B=int32(*_u16(a,uint32(ac+2)))
ad= *_i32(a,uint32(l2)+4)
ae= *_i32(a,uint32(ad)+32)
if ae<=B{goto ab
}
af=B
ac:ag=af|1610612736
goto H
ab:bd= *_i32(a,uint32(ad)+28)
af=bd+(B-ae)
goto ac
I:bl=2
*_u16(a,uint32(d)+4)=uint16(bl)
goto j
J:if g!= -1{l=g
s=8
goto i
}
bo=Fn35766(m,r)
a=m.M
bp=int32(*_u16(a,uint32(d)+4))
l=bo
s=bp
goto i
d:bn=1
*_u16(a,uint32(d)+4)=uint16(bn)
*_i64(a,uint32(d)+12)=0
goto j
K:ah=s&31|l<<5
goto L
N:E=int32(*_u16(a,uint32(aj+4)))
ak= *_i32(a,uint32(l2)+4)
al= *_i32(a,uint32(ak)+32)
if al<=E{goto ad
}
am=E
ae:an=am|1610612736
goto O
ad:bw= *_i32(a,uint32(ak)+28)
am=bw+(E-al)
goto ae
P:bE=2
*_u16(a,uint32(e)+4)=uint16(bE)
goto m
Q:if h!= -1{n=h
u=8
goto l
}
bH=Fn35766(m,t)
a=m.M
bI=int32(*_u16(a,uint32(e)+4))
n=bH
u=bI
goto l
e:bG=1
*_u16(a,uint32(e)+4)=uint16(bG)
*_i64(a,uint32(e)+12)=0
goto m
R:ao=u&31|n<<5
goto S
T:K=int32(*_u16(a,uint32(ar+j<<1)))
as= *_i32(a,uint32(l2)+4)
at= *_i32(a,uint32(as)+32)
if at<=K{goto af
}
au=K
ag:av=au|1610612736
goto U
af:bQ= *_i32(a,uint32(as)+28)
au=bQ+(K-at)
goto ag
}
func Fn32996(m*base.Module,l0 int32,l1 int32,l2 int32,l3 float64,l4 float64,l5 int32,l6 int32,l7 int32,l8 int32)int32{a:=m.M
var o,O,b,P,Q,R,d,S,c,t,T,A,B,h,u,i int32
var U,V,W,j,X,Y,k,Z,aa,ab,ac,ad,p,ae,af,ag int32
var ah,ai,l,f,aj,C,q,ak,D,al,r,am,an,v,ao,w int32
var E,F,ap,G,aq,s,ar,as,at,au,x,H,e,g,av,aw int32
var ax,I,J,ay,az,aA,aB,y,K,L,aC,z,aD,aE,aF,aG int32
var aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,N int32
var n int64
var aT,aU float64
_,_,_,_,_,_=am,ar,av,aK,aP,aR
o=0
O=m.G0
b=O-256
m.G0=b
P=int32(*_u8(a,uint32(l0)+16))
if P==o{goto g
}
d=Fn35514(m,b+192,l1)
a=m.M
S=m.ExcPending
if S!=0{goto a
}
*_i64(a,uint32(b)+184)= -4294967295
*_i32(a,uint32(b)+180)=25935596
c=b+112
n=0
*_i64(a,uint32(c)+8)=n
t=0
*_u8(a,uint32(c)+4)=uint8(t)
*_u16(a,uint32(c)+16)=uint16(t)
*_i64(a,uint32(c)+24)=n
*_i64(a,uint32(c)+32)=n
*_i64(a,uint32(c)+40)=n
*_i64(a,uint32(c)+48)=n
*_u16(a,uint32(c)+56)=uint16(t)
*_i32(a,uint32(c))=25855028
T= *_i32(a,uint32(d)+8)
A=int32(*_i16(a,uint32(d)+4))
if A<0{goto h
}
B=A>>5
i:if B<=0{y=o
goto e
}
h=o
u=o
j: *_i32(a,uint32(b)+184)=0
i=Fn32037(m,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
V= *_i32(a,uint32(l0)+8)
Fn32972(m,V,d,b+180,float64(10),l6,l7,i)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
*_i32(a,uint32(b)+12)=0
j=Fn32047(m,i,b+12)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
if l5==0{l=j
f=h
goto b
}
Y= *_i32(a,uint32(b)+184)
if Y!=0{C=j
q=h
goto k
}
if h!=0{p=h
goto f
}
*_i32(a,uint32(b)+12)=0
k=Fn32777(m,b+12)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa= *_i32(a,uint32(b)+12)
if 0<aa{goto l
}
if k!=0{p=k
goto f
}
l=j
f=0
b:aj= *_i32(a,uint32(b)+184)
if aj==0{e=f
g=u
goto c
}
C=l
q=f
k:Fn32435(m,c,base.I32_extend8_s(C),0,1)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
D= *_i32(a,uint32(b)+184)
al= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=D+al
r=0
am=Fn35518(m,d,r,D,r,r,r)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
v=u+1
ao= *_i32(a,uint32(d)+8)
w=int32(*_i16(a,uint32(d)+4))
if w<0{goto m
}
E=w>>5
n:if E<=0{e=q
g=v
goto c
}
F=w
o:ap= *_i32(a,uint32(d)+16)
if F&2!=0{goto p
}
G=ap
q:aq=int32(*_u16(a,uint32(G)))
if aq!=32{e=q
g=v
goto c
}
s=0
ar=Fn35518(m,d,s,1,s,s,s)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
at= *_i32(a,uint32(l2)+4)
*_i32(a,uint32(l2)+4)=at+1
au= *_i32(a,uint32(d)+8)
x=int32(*_i16(a,uint32(d)+4))
if x<0{goto r
}
H=x>>5
s:if 0<H{F=x
goto o
}
e=q
g=v
c:av=Fn32044(m,i)
a=m.M
aw=m.ExcPending
if aw!=0{goto a
}
ax= *_i32(a,uint32(d)+8)
I=int32(*_i16(a,uint32(d)+4))
if I<0{goto t
}
J=I>>5
u:if 0<J{goto v
}
w:if e==0{y=g
goto e
}
az= *_i32(a,uint32(e))
aA= *_i32(a,uint32(az)+4)
m.T0[aA].(func(*base.Module,int32))(m,e)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
y=g
e:K=0
L=K-y
aC=m.G0
z=aC-16
m.G0=z
aD= *_i32(a,uint32(c)+12)
if aD==K{goto d
}
aE= *_i32(a,uint32(c)+8)
aF=Fn34595(m,aE,L,b+120)
a=m.M
aG= *_i32(a,uint32(c)+32)
aH=Fn34595(m,aG,L,b+144)
a=m.M
if(aF|aH)&255!=0{goto d
}
aI= *_i32(a,uint32(c)+8)
aJ= *_i32(a,uint32(c)+12)
aK=Fn34595(m,aI,aJ,z+12)
a=m.M
d:m.G0=z+16
aT=Fn32416(m,c)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM= *_i32(a,uint32(l0))
aN= *_i32(a,uint32(aM)+44)
aU=m.T0[aN].(func(*base.Module,int32,float64,float64)float64)(m,l0,aT,l3)
a=m.M
Fn32050(m,l8,aU)
a=m.M
aO=m.ExcPending
if aO!=0{goto a
}
aP=Fn32393(m,c)
a=m.M
aQ=m.ExcPending
if aQ!=0{goto a
}
aR=Fn35521(m,d)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
N=1
x:m.G0=b+256
return N
g:Q=Fn32984(m,l0,l1,l2,l3,float64(0),l5,l6,l7,l8)
a=m.M
R=m.ExcPending
if R==0{N=Q
goto x
}
a:return 0
h:B=T
goto i
f:ae= *_i32(a,uint32(p))
af= *_i32(a,uint32(ae)+80)
m.T0[af].(func(*base.Module,int32,int32,int32,int32))(m,p,d,i,b+180)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
ah=Fn32047(m,i,b+12)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
l=ah
f=p
goto b
l:if k==0{goto y
}
ab= *_i32(a,uint32(k))
ac= *_i32(a,uint32(ab)+4)
m.T0[ac].(func(*base.Module,int32))(m,k)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
l=j
f=0
goto b
y:l=j
f=0
goto b
m:E=ao
goto n
p:G=d+6
goto q
r:H=au
goto s
t:J=ax
goto u
v:ay= *_i32(a,uint32(b)+184)
if ay!=0{h=e
u=g
goto j
}
goto w
goto d
}
func Fn33408(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var f,B,g,j,C,v,D,E,l,F,b,i,G,w,p,H int32
var I,x,J,d,e,K,q,L,y,h,N,O,P,Q,r,R int32
var S,T,U,z,V,W,X,s,Y,Z,aa,ab,ac,ad,ae,af int32
var A,t,ag,ah,ai,aj,ak,c,al,am,n,an,ao,ap,aq,ar int32
var k int32
var o,u int64
_,_,_,_=S,Y,aa,ac
f=0
B=m.G0
g=B-16
m.G0=g
*_i32(a,uint32(g)+12)=f
j= *_i32(a,uint32(l0)+12)
C= *_i32(a,uint32(j)+156)
if C==2{goto c
}
v=j+156
D=Fn35370(m,v)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
if D==0{goto c
}
l= *_i32(a,uint32(j)+16)
F=m.G0
b=F-672
m.G0=b
i=g+12
G= *_i32(a,uint32(i))
if 0<G{t=f
goto d
}
w=20424
p=Fn35240(m,20423,w,w,i)
a=m.M
H=m.ExcPending
if H!=0{goto a
}
I= *_i32(a,uint32(i))
if 0<I{t=f
goto d
}
*_i32(a,uint32(b)+668)=i
*_i32(a,uint32(b)+664)=p
*_i32(a,uint32(b)+660)=25873764
x=0
*_i32(a,uint32(b)+16)=x
o=0
*_i64(a,uint32(b)+8)=o
*_i32(a,uint32(b)+20)=b+660
J=1
*_u16(a,uint32(b)+24)=uint16(J)
d=b+28
*_i64(a,uint32(d)+24)=o
*_u8(a,uint32(d)+20)=uint8(x)
*_i64(a,uint32(d)+12)=4294967321
*_i64(a,uint32(d)+32)=o
*_i64(a,uint32(d)+40)=o
*_i64(a,uint32(d)+48)=4785074604081152
*_i32(a,uint32(d)+8)=b+80
*_i32(a,uint32(d)+4)=26253776
*_i32(a,uint32(d))=26253720
e=b+180
u=0
*_i64(a,uint32(e)+24)=u
K=0
*_u8(a,uint32(e)+20)=uint8(K)
*_i64(a,uint32(e)+12)=4294967321
*_i64(a,uint32(e)+32)=u
*_i64(a,uint32(e)+40)=u
*_i64(a,uint32(e)+48)=4785074604081152
*_i32(a,uint32(e)+8)=b+232
*_i32(a,uint32(e)+4)=26253776
*_i32(a,uint32(e))=26253720
q=0
*_i32(a,uint32(b)+648)=q
*_i32(a,uint32(b)+396)=q
L=2
*_u16(a,uint32(b)+336)=uint16(L)
*_i32(a,uint32(b)+332)=26254004
y= *_i32(a,uint32(i))
if y<=q{goto g
}
h:Y=Fn35521(m,b+332)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn35414(m,e)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn35414(m,d)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae= *_i32(a,uint32(i))
if ae<=0{goto i
}
Fn35245(m,p)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
A=f
j:t=A
d:m.G0=b+672
*_i32(a,uint32(j)+152)=t
ag= *_i32(a,uint32(g)+12)
*_i32(a,uint32(j)+160)=ag
Fn35371(m,v)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai= *_i32(a,uint32(g)+12)
if ai<=0{goto e
}
k=f
b:m.G0=g+16
return k
e:c=Fn34278(m,88)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
if c==0{k=f
goto b
}
am=2
*_u16(a,uint32(c)+28)=uint16(am)
n=0
*_i32(a,uint32(c)+20)=n
*_u8(a,uint32(c)+16)=uint8(n)
*_i32(a,uint32(c)+12)=n
*_i32(a,uint32(c)+8)=l0
*_i32(a,uint32(c)+4)=n
*_i32(a,uint32(c)+24)=26254004
*_i32(a,uint32(c))=25873696
Fn33063(m,c,l1,g+12)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao= *_i32(a,uint32(g)+12)
if ao<=0{goto k
}
ap=Fn33058(m,c)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
Fn33742(m,ap)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
k=f
goto b
c:aj= *_i32(a,uint32(j)+160)
if 0<aj{k=f
goto b
}
ak= *_i32(a,uint32(g)+12)
if 0<ak{k=f
goto b
}
goto e
a:return 0
g:h=b+8
*_i32(a,uint32(h)+640)=y
N= *_i32(a,uint32(l)+16)
if N!=0{goto l
}
m: *_i32(a,uint32(h))=l
P= *_i32(a,uint32(l))
Fn35848(m,P,0,21406,h)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
r= *_i32(a,uint32(h)+640)
R= *_i32(a,uint32(l)+16)
if R==0{s=r
goto f
}
if 0<r{s=r
goto f
}
S=Fn35455(m,b+28)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=1
*_u8(a,uint32(h)+17)=uint8(U)
z= *_i32(a,uint32(l)+16)
*_i32(a,uint32(h))=z
V= *_i32(a,uint32(z))
Fn35848(m,V,0,21406,h)
a=m.M
W=m.ExcPending
if W!=0{goto a
}
X= *_i32(a,uint32(h)+640)
s=X
f: *_i32(a,uint32(i))=s
goto h
l:O=255
*_u8(a,uint32(h)+17)=uint8(O)
goto m
i:A=p
goto j
k:k=c
goto b
}
func Fn33935(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var O,aw,ax,ay,j,V,W,f,g,c,az,aA,X,Y,n,d int32
var o,aB,aC,aD,aE,aF,aG,aH,F,x,aI,P,aJ,p,aK,aL int32
var Z,q,aM,aN,r,aO,aP,aQ,aR,aS,aT,G,aU,k,aa,ab int32
var aV,aW,aX,aY,ac,ad,ae,af,ag,aZ,y,s,ah,H,I,a0 int32
var h,b,ai,i,a1,a2,aj,z,ak,J,e,t,a3,a4,a5,a6 int32
var a7,a8,a9,K,A,ba,Q,bb,u,bc,bd,al,v,be,bf,w int32
var bg,bh,bi,bj,bk,bl,L,bm,l,am,an,bn,bo,bp,bq,ao int32
var ap,aq,ar,as,br,B,R,bs,C,S,bt,at,bu,N,bv,D int32
var bw,au,E,T,av,bx,U int32
O=0
aw= *_i32(a,uint32(l1))
if O<aw{U=O
goto m
}
ax= *_i32(a,uint32(l0)+400)
ay= *_i32(a,uint32(l0)+380)
j=ay
V=ax
W=O
u:f=j+2
g=int32(*_u16(a,uint32(j)))
c= *_i32(a,uint32(l0)+404)
az=int32(*_u16(a,uint32(c)+4))
if uint32(g)<uint32(az){goto v
}
aA= *_i32(a,uint32(c)+40)
X=int32(*_u8(a,uint32(aA+int32(uint32(g)>>8))))
if X==0{goto w
}
if int32(1)<<(uint(int32(uint32(g)>>5)&7)%32)&X==0{goto x
}
if g&64512!=55296{n=f
d=g
goto f
}
if f==V{n=f
d=g
goto f
}
Y=int32(*_u16(a,uint32(f)))
if Y&64512!=56320{n=f
d=g
goto f
}
n=j+4
d=g<<10+Y-56613888
f:if d&-1024!=55296{goto y
}
P=1
aJ=int32(*_u16(a,uint32(c)+22))
if uint32(P)<uint32(aJ){k=P
goto c
}
p=P
z:aK=int32(*_u16(a,uint32(c)+30))
if uint32(aK)<=uint32(p){y=0
goto a
}
aL=int32(*_u16(a,uint32(c)+26))
if uint32(aL)<=uint32(p){k=p
goto c
}
Z=p&6
if 3<=uint32(Z){goto A
}
s=int32(uint32(Z)>>1)
n:ah=int32(uint32(s)>>8)
if ah!=0{goto B
}
H=n
I=s
g:a0= *_i32(a,uint32(l0)+380)
if j==a0{E=H
T=I
goto o
}
*_i32(a,uint32(l0)+384)=j
*_i32(a,uint32(l0)+396)=j
p:bx=0
*_u8(a,uint32(l0)+472)=uint8(bx)
U=1
m:return U
C: *_i32(a,uint32(l0)+384)=E
*_i32(a,uint32(l0)+396)=E
goto p
o:if T&255!=0{goto D
}
q:goto C
B:if uint32(ah)<uint32(W&255){goto r
}
switch s-33154{case 0,2:goto r
default:E=n
T=s
goto o
}
v:H=f
I=0
goto g
w:H=f
I=0
goto g
x:H=f
I=0
goto g
a:s=y
goto n
c:aa=0
ab=k&65535
aV=int32(*_u16(a,uint32(c)+10))
if uint32(ab)<=uint32(aV){y=aa
goto a
}
aW=int32(*_u16(a,uint32(c)+12))
if ab==aW|1{y=aa
goto a
}
aX= *_i32(a,uint32(c)+36)
aY=int32(*_u16(a,uint32(c)+22))
ac=int32(*_u16(a,uint32(c)+26))
if uint32(k&65535)<uint32(ac){goto E
}
ad=aY+(k-ac)
F:ae=aX+ad&65534
af=int32(*_u16(a,uint32(ae)))
ag=int32(uint32(af)>>8)
if af&128==0{y=ag
goto a
}
aZ=int32(*_u8(a,uint32(ae-1)))
y=aZ<<8|ag
goto a
y:o= *_i32(a,uint32(c)+32)
aB= *_i32(a,uint32(o)+4)
if uint32(d)<=65535{goto G
}
if uint32(d)<=1114111{goto H
}
aH= *_i32(a,uint32(o)+12)
F=aH-1
h:x=int32(*_u16(a,uint32(aB+F<<1)))
aI=int32(*_u16(a,uint32(c)+22))
if uint32(x)<uint32(aI){k=x
goto c
}
if uint32(x)<64512{p=x
goto z
}
s=int32(uint32(x)>>1)&255*257
goto n
G:aC= *_i32(a,uint32(o))
aD=int32(*_u16(a,uint32(aC+int32(uint32(d)>>5)&134217726)))
F=aD+d&63
goto h
H:aE= *_i32(a,uint32(o)+16)
if!(aE<=d){aG=Fn35190(m,o,d)
a=m.M
F=aG
goto h
}
aF= *_i32(a,uint32(o)+12)
F=aF-2
goto h
A:q= *_i32(a,uint32(c)+32)
aM= *_i32(a,uint32(q)+4)
aN=int32(*_u16(a,uint32(c)+24))
r=d+int32(uint32(p)>>3)-aN
if uint32(r)<=65535{goto I
}
if uint32(r)<=1114111{goto J
}
aT= *_i32(a,uint32(q)+12)
G=aT-1
i:aU=int32(*_u16(a,uint32(aM+G<<1)))
k=aU
goto c
I:aO= *_i32(a,uint32(q))
aP=int32(*_u16(a,uint32(aO+int32(uint32(r)>>5)&134217726)))
G=aP+r&63
goto i
J:aQ= *_i32(a,uint32(q)+16)
if!(aQ<=r){aS=Fn35190(m,q,r)
a=m.M
G=aS
goto i
}
aR= *_i32(a,uint32(q)+12)
G=aR-2
goto i
E:ad=k
goto F
r:h=n
K:b= *_i32(a,uint32(l0)+404)
ai= *_i32(a,uint32(l0)+400)
if h==ai{C=b
goto d
}
i=int32(*_u16(a,uint32(h)))
a1=int32(*_u16(a,uint32(b)+4))
if uint32(i)<uint32(a1){C=b
goto d
}
a2= *_i32(a,uint32(b)+40)
aj=int32(*_u8(a,uint32(a2+int32(uint32(i)>>8))))
if aj==0{C=b
goto d
}
if int32(1)<<(uint(int32(uint32(i)>>5)&7)%32)&aj==0{C=b
goto d
}
z=h+2
if i&64512!=55296{J=z
e=i
goto j
}
if z==ai{J=z
e=i
goto j
}
ak=int32(*_u16(a,uint32(z)))
if ak&64512!=56320{J=z
e=i
goto j
}
J=h+4
e=i<<10+ak-56613888
j:if e&-1024!=55296{goto L
}
Q=1
bb=int32(*_u16(a,uint32(b)+22))
if uint32(Q)<uint32(bb){l=Q
goto e
}
u=Q
M:bc=int32(*_u16(a,uint32(b)+30))
if uint32(bc)<=uint32(u){B=0
goto b
}
bd=int32(*_u16(a,uint32(b)+26))
if uint32(bd)<=uint32(u){l=u
goto e
}
al=u&6
if 3<=uint32(al){goto N
}
R=int32(uint32(al)>>1)
s:if 255<uint32(R){h=J
goto K
}
bs= *_i32(a,uint32(l0)+404)
C=bs
d:S= *_i32(a,uint32(l0)+380)
Fn34561(m,C,S,h,l0+408,(h-S)>>1,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto O
}
at=0
bu= *_i32(a,uint32(l1))
if at<bu{U=at
goto m
}
*_i32(a,uint32(l0)+396)=h
*_i32(a,uint32(l0)+392)=S
N=int32(*_i16(a,uint32(l0)+412))
if N&17!=0{D=0
goto t
}
if N&2!=0{D=l0+414
goto t
}
bv= *_i32(a,uint32(l0)+424)
D=bv
t: *_i32(a,uint32(l0)+376)=D
*_i32(a,uint32(l0)+380)=D
bw= *_i32(a,uint32(l0)+416)
if N<0{goto P
}
au=N>>5
Q: *_i32(a,uint32(l0)+384)=D+au<<1
goto p
b:R=B
goto s
e:am=0
an=l&65535
bn=int32(*_u16(a,uint32(b)+10))
if uint32(an)<=uint32(bn){B=am
goto b
}
bo=int32(*_u16(a,uint32(b)+12))
if an==bo|1{B=am
goto b
}
bp= *_i32(a,uint32(b)+36)
bq=int32(*_u16(a,uint32(b)+22))
ao=int32(*_u16(a,uint32(b)+26))
if uint32(l&65535)<uint32(ao){goto R
}
ap=bq+(l-ao)
S:aq=bp+ap&65534
ar=int32(*_u16(a,uint32(aq)))
as=int32(uint32(ar)>>8)
if ar&128==0{B=as
goto b
}
br=int32(*_u8(a,uint32(aq-1)))
B=br<<8|as
goto b
L:t= *_i32(a,uint32(b)+32)
a3= *_i32(a,uint32(t)+4)
if uint32(e)<=65535{goto T
}
if uint32(e)<=1114111{goto U
}
a9= *_i32(a,uint32(t)+12)
K=a9-1
k:A=int32(*_u16(a,uint32(a3+K<<1)))
ba=int32(*_u16(a,uint32(b)+22))
if uint32(A)<uint32(ba){l=A
goto e
}
if uint32(A)<64512{u=A
goto M
}
R=int32(uint32(A)>>1)&255*257
goto s
T:a4= *_i32(a,uint32(t))
a5=int32(*_u16(a,uint32(a4+int32(uint32(e)>>5)&134217726)))
K=a5+e&63
goto k
U:a6= *_i32(a,uint32(t)+16)
if!(a6<=e){a8=Fn35190(m,t,e)
a=m.M
K=a8
goto k
}
a7= *_i32(a,uint32(t)+12)
K=a7-2
goto k
N:v= *_i32(a,uint32(b)+32)
be= *_i32(a,uint32(v)+4)
bf=int32(*_u16(a,uint32(b)+24))
w=e+int32(uint32(u)>>3)-bf
if uint32(w)<=65535{goto V
}
if uint32(w)<=1114111{goto W
}
bl= *_i32(a,uint32(v)+12)
L=bl-1
l:bm=int32(*_u16(a,uint32(be+L<<1)))
l=bm
goto e
V:bg= *_i32(a,uint32(v))
bh=int32(*_u16(a,uint32(bg+int32(uint32(w)>>5)&134217726)))
L=bh+w&63
goto l
W:bi= *_i32(a,uint32(v)+16)
if!(bi<=w){bk=Fn35190(m,v,w)
a=m.M
L=bk
goto l
}
bj= *_i32(a,uint32(v)+12)
L=bj-2
goto l
R:ap=l
goto S
O:return 0
P:au=bw
goto Q
D:av= *_i32(a,uint32(l0)+400)
if E!=av{j=E
V=av
W=T
goto u
}
goto q
goto q
}
func Fn35157(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var u,ar,as,v,g,w,at,h,x,d,y,i,j,b,c,z int32
var A,B,C,D,E,F,G,H,I,J,K,L,N,O,P,Q int32
var R,S,T,U,V,W,X,Y,Z,aa,ab,ac,ad,ae,o,af int32
var ag,ah,ai,p,q,r,k,l,aj,ak,n,al,am,an,e,f int32
var au,ao,ap,aq,s,t int32
u=0
ar= *_i32(a,uint32(l1)+4)
as=int32(*_i8(a,uint32(ar)+36))
if u<as{goto b
}
v= *_i32(a,uint32(l1)+12)
g= *_i32(a,uint32(l1)+8)
w=v-g
at= *_i32(a,uint32(l0)+20)
h= *_i32(a,uint32(l0)+16)
x=at-h
if w<x{goto c
}
d=x
d:if d<16{goto e
}
y=int32(uint32(d)>>4)
i=u
j=y
f:b=i+h
c=i+g
z=int32(*_u8(a,uint32(c)))
*_u8(a,uint32(b))=uint8(z)
A=1
B=int32(*_u8(a,uint32(c+A)))
*_u8(a,uint32(b+A))=uint8(B)
C=2
D=int32(*_u8(a,uint32(c+C)))
*_u8(a,uint32(b+C))=uint8(D)
E=3
F=int32(*_u8(a,uint32(c+E)))
*_u8(a,uint32(b+E))=uint8(F)
G=4
H=int32(*_u8(a,uint32(c+G)))
*_u8(a,uint32(b+G))=uint8(H)
I=5
J=int32(*_u8(a,uint32(c+I)))
*_u8(a,uint32(b+I))=uint8(J)
K=6
L=int32(*_u8(a,uint32(c+K)))
*_u8(a,uint32(b+K))=uint8(L)
N=7
O=int32(*_u8(a,uint32(c+N)))
*_u8(a,uint32(b+N))=uint8(O)
P=8
Q=int32(*_u8(a,uint32(c+P)))
*_u8(a,uint32(b+P))=uint8(Q)
R=9
S=int32(*_u8(a,uint32(c+R)))
*_u8(a,uint32(b+R))=uint8(S)
T=10
U=int32(*_u8(a,uint32(c+T)))
*_u8(a,uint32(b+T))=uint8(U)
V=11
W=int32(*_u8(a,uint32(c+V)))
*_u8(a,uint32(b+V))=uint8(W)
X=12
Y=int32(*_u8(a,uint32(c+X)))
*_u8(a,uint32(b+X))=uint8(Y)
Z=13
aa=int32(*_u8(a,uint32(c+Z)))
*_u8(a,uint32(b+Z))=uint8(aa)
ab=14
ac=int32(*_u8(a,uint32(c+ab)))
*_u8(a,uint32(b+ab))=uint8(ac)
ad=15
ae=int32(*_u8(a,uint32(c+ad)))
*_u8(a,uint32(b+ad))=uint8(ae)
if base.I32_extend8_s(ae|(ac|(aa|(Y|(W|(U|(S|(Q|(O|(L|(J|(H|(F|(D|(z|B)))))))))))))))<0{ag=c
ah=b
ai=j
goto g
}
o=i+16
af=1
if af<j{i=o
j=j-af
goto f
}
ag=o+g
ah=o+h
ai=0
g:p=ag
q=ah
r=(ai-y)<<4+d
h:if 0<r{goto i
}
e=p
f=q
j:if uint32(v)<=uint32(e){s=e
t=f
goto a
}
au= *_i32(a,uint32(l0)+20)
if uint32(f)<uint32(au){s=e
t=f
goto a
}
ao=e
ap=f
aq=15
k: *_i32(a,uint32(l2))=aq
s=ao
t=ap
a: *_i32(a,uint32(l0)+16)=t
*_i32(a,uint32(l1)+8)=s
return
b: *_i32(a,uint32(l2))= -127
return
c:d=w
goto d
e:p=g
q=h
r=d
goto h
i:k=p
l=q
aj=r+1
l:ak=int32(*_i8(a,uint32(k)))
if ak<0{ao=k
ap=l
aq= -127
goto k
}
*_u8(a,uint32(l))=uint8(ak)
n=1
al=l+n
am=k+n
an=aj-n
if n<an{k=am
l=al
aj=an
goto l
}
e=am
f=al
goto j
}
func Fn35249(m*base.Module,l0 int32,l1 int32){a:=m.M
var N,b,g,o,p,A,O,P,q,Q,B,h,R,r,i,C int32
var D,S,s,E,c,j,F,G,H,t,u,k,v,d,w,l int32
var T,I,U,V,W,x,e,f,J,X,y,K,z,n,Y,Z int32
var aa,ab,ac int32
var ad,L,ae float32
N=m.G0
b=N-16
m.G0=b
g=int32(*_i8(a,uint32(l0)+48))
o= *_i32(a,uint32(l0)+28)
p= *_i32(a,uint32(l0))
A= *_i32(a,uint32(l0)+24)
O= *_i32(a,uint32(l0)+32)
if O<A{goto f
}
P= *_i32(a,uint32(l0)+36)
if P<=A{goto a
}
if g<=0{goto a
}
q=g-1
g:Q= *_i32(a,uint32(l1))
if 0<Q{goto b
}
*_u8(a,uint32(l0)+48)=uint8(q)
B= *_i32(a,uint32(q<<2)+uint32(_consts[161]))
*_i32(a,uint32(l0)+28)=B
h=Fn34278(m,B*12)
a=m.M
R=m.ExcPending
if R!=0{goto c
}
*_i32(a,uint32(l0))=h
if h==0{goto h
}
r= *_i32(a,uint32(l0)+28)
if 0<r{goto i
}
j:D=0
*_i32(a,uint32(l0)+24)=D
ad= *_f32(a,uint32(l0)+44)
L=base.F32_convert_i32_s(r)
*_i32(a,uint32(l0)+36)=base.I32_trunc_sat_f32_s(base.F32_mul(ad,L))
ae= *_f32(a,uint32(l0)+40)
*_i32(a,uint32(l0)+32)=base.I32_trunc_sat_f32_s(base.F32_mul(ae,L))
S= *_i32(a,uint32(l1))
if D<S{goto b
}
if 0<o{goto k
}
l:Fn34280(m,p)
a=m.M
ac=m.ExcPending
if ac!=0{goto c
}
a:m.G0=b+16
return
f:if 27<g{goto a
}
q=g+1
goto g
b: *_i32(a,uint32(l0)+28)=o
*_i32(a,uint32(l0))=p
goto a
c:return
h: *_i32(a,uint32(l1))=7
goto b
i:i=h
m: *_i64(a,uint32(i))=2147483649
*_i32(a,uint32(i+8))=0
C=i+12
if uint32(C)<uint32(h+r*12){i=C
goto m
}
goto j
n:base.Wasm_trap_unreachable()
for{}
k:s=o
o:E=s-1
c=p+E*12
j= *_i32(a,uint32(c))
if 0<=j{goto p
}
q:if 1<s{s=E
goto o
}
goto l
p:F= *_i32(a,uint32(c)+8)
G= *_i32(a,uint32(l0))
H= *_i32(a,uint32(l0)+28)
t=base.I32_rem_s(j^67108864,H)
u=H
k=t
v=0
d= -1
r:w=G+k*12
l= *_i32(a,uint32(w))
if j==l{goto s
}
if 0<=l{e=u
f=d
goto d
}
if d<0{goto t
}
x=d
u:if l== -2147483647{z=x
goto e
}
e=u
f=x
d:if v==0{goto v
}
y=v
w:K=base.I32_rem_s(k+y,e)
if K!=t{u=e
k=K
v=y
d=f
goto r
}
if 0<=f{z=f
goto e
}
if l!= -2147483647{goto n
}
z=t
e:n=G+z*12
x:Y= *_i32(a,uint32(c)+8)
*_i32(a,uint32(n)+8)=Y
Z= *_i32(a,uint32(c)+4)
*_i32(a,uint32(n)+4)=Z
aa= *_i32(a,uint32(c))
*_i32(a,uint32(n))=aa
ab= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(l0)+24)=ab+1
goto q
s: *_i32(a,uint32(b)+12)=F
T= *_i32(a,uint32(l0)+8)
I= *_i32(a,uint32(w)+8)
*_i32(a,uint32(b))=I
*_i32(a,uint32(b)+4)=F
*_i32(a,uint32(b)+8)=I
U=m.T0[T].(func(*base.Module,int32,int32)int32)(m,b+4,b)
a=m.M
V=m.ExcPending
if V!=0{goto c
}
if U!=0{n=w
goto x
}
W= *_i32(a,uint32(l0)+28)
e=W
f=d
goto d
t:x=k
goto u
v:J=1
X=base.I32_rem_s(j,e-J)
y=X+J
goto w
}
func Fn36585(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var i,d,e,b,x,j,y,k,z,l,A,n,o,p,q,B int32
var C,f,D,h,E,F,r,c,K,s,L,N,O,P,t,u int32
var v,g,Q,R,w,S,T,U,G,V,H,W,I,J int32
i= *_i32(a,uint32(l1))
d=16
e= -16711936
b=8
x=int32(uint32((i^base.I32_rotr(i,d))&e)>>(uint(b)%32))^base.I32_rotr(i,b)
*_i32(a,uint32(l0))=x
j= *_i32(a,uint32(l1)+4)
y=int32(uint32((j^base.I32_rotr(j,d))&e)>>(uint(b)%32))^base.I32_rotr(j,b)
*_i32(a,uint32(l0)+4)=y
k= *_i32(a,uint32(l1)+8)
z=int32(uint32((k^base.I32_rotr(k,d))&e)>>(uint(b)%32))^base.I32_rotr(k,b)
*_i32(a,uint32(l0)+8)=z
l= *_i32(a,uint32(l1)+12)
A=int32(uint32((l^base.I32_rotr(l,d))&e)>>(uint(b)%32))^base.I32_rotr(l,b)
*_i32(a,uint32(l0)+12)=A
n= *_i32(a,uint32(l1)+16)
*_i32(a,uint32(l0)+16)=int32(uint32((n^base.I32_rotr(n,d))&e)>>(uint(b)%32))^base.I32_rotr(n,b)
o= *_i32(a,uint32(l1)+20)
*_i32(a,uint32(l0)+20)=int32(uint32((o^base.I32_rotr(o,d))&e)>>(uint(b)%32))^base.I32_rotr(o,b)
p= *_i32(a,uint32(l1)+24)
*_i32(a,uint32(l0)+24)=int32(uint32((p^base.I32_rotr(p,d))&e)>>(uint(b)%32))^base.I32_rotr(p,b)
q= *_i32(a,uint32(l1)+28)
B=int32(uint32((q^base.I32_rotr(q,d))&e)>>(uint(b)%32))^base.I32_rotr(q,b)
*_i32(a,uint32(l0)+28)=B
C=A
f=B
D=x
h= -192
E=y
F=z
r=26616800
for{c=l0+h
K= *_i32(a,uint32(r))
s=1020
L=int32(*_u8(a,uint32(int32(uint32(f)>>22)&s)+uint32(_consts[162])))
N=int32(*_u8(a,uint32(int32(uint32(f)>>14)&s)+uint32(_consts[163])))
O=int32(*_u8(a,uint32(int32(uint32(f)>>6)&s)+uint32(_consts[164])))
P=int32(*_u8(a,uint32(f&255<<2)+uint32(_consts[165])))
t=K^(L^(N<<24^D^O<<16^P<<8))
*_i32(a,uint32(c+224))=t
u=t^E
*_i32(a,uint32(c+228))=u
v=u^F
*_i32(a,uint32(c+232))=v
g=C^v
*_i32(a,uint32(c+236))=g
if h==0{break
}
Q=int32(*_u8(a,uint32(g&255<<2)+uint32(_consts[162])))
R= *_i32(a,uint32(c+208))
w=1020
S=int32(*_u8(a,uint32(int32(uint32(g)>>22)&w)+uint32(_consts[163])))
T=int32(*_u8(a,uint32(int32(uint32(g)>>14)&w)+uint32(_consts[164])))
U=int32(*_u8(a,uint32(int32(uint32(g)>>6)&w)+uint32(_consts[165])))
G=Q^(R^S<<24^T<<16^U<<8)
*_i32(a,uint32(c+240))=G
V= *_i32(a,uint32(c+212))
H=V^G
*_i32(a,uint32(c+244))=H
W= *_i32(a,uint32(c+216))
I=W^H
*_i32(a,uint32(c+248))=I
J=f^I
*_i32(a,uint32(c+252))=J
C=g
f=J
D=t
h=h+32
E=u
F=v
r=r+4
continue
break
}
return 14
}
func Fn36610(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var q,X,b,g,Y,y,Z,h,z,e,r,s,A,B,aa,C int32
var D,c,i,ab,t,E,u,d,v,f,F,w,G,H,j,k int32
var I,J,ac,K,L,ad,N,ae,O,P,af,l,ag,ah,ai,Q int32
var R,aj,S,n,ak,T,U,al,am,x,o,an,ao,ap,V,aq int32
var p,ar,as,at,W int32
_=ar
q=0
X=m.G0
b=X-1104
m.G0=b
*_u8(a,uint32(l4))=uint8(q)
g=Fn37934(m,l0,8685424)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if g!=0{goto l
}
*_i32(a,uint32(b))=l0
Fn36718(m,l3,9002999,b)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
W=1
m:m.G0=b+1104
return W
a:return 0
l:y=Fn37931(m,b+80,1024,g)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
if y==0{p=q
goto c
}
h=y
z=q
n:e=z+1
r=Fn37997(m,h)
a=m.M
if uint32(r)<=1022{goto o
}
*_i32(a,uint32(b)+20)=l0
*_i32(a,uint32(b)+16)=e
Fn36718(m,l3,9592664,b+16)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
p=2
c:ar=Fn37923(m,g)
a=m.M
as=m.ExcPending
if as!=0{goto a
}
W=p
goto m
p:p=0
goto c
g:goto p
b:V=Fn37931(m,b+80,1024,g)
a=m.M
aq=m.ExcPending
if aq!=0{goto a
}
if V!=0{h=V
z=e
goto n
}
goto g
o:if r==0{goto h
}
s=r+1
q:A=s+h-2
B=int32(*_u8(a,uint32(A)))
if base.B2i32(5<=uint32(B-9))&base.B2i32(B!=32)!=0{goto h
}
aa=0
*_u8(a,uint32(A))=uint8(aa)
C=1
D=s-C
if C<D{s=D
goto q
}
h:c=h
r:i=int32(*_u8(a,uint32(c)))
if uint32(i-9)<5{goto i
}
switch i-32{case 0:goto i
case 1,2:goto j
case 3:goto b
default:}
if i==0{goto b
}
if i!=91{goto j
}
ab=int32(*_u8(a,uint32(l4)))
if ab!=0{goto g
}
t=Fn37997(m,l1)
a=m.M
if t==0{goto s
}
E=int32(*_u8(a,uint32(c+1)))
if E==0{goto t
}
u=c+2
d=l1
v=t-1
f=E
u:F=int32(*_u8(a,uint32(d)))
if f!=F{j=d
k=f
goto d
}
if F==0{j=d
k=f
goto d
}
if v==0{j=d
k=f
goto d
}
w=1
G=d+w
H=int32(*_u8(a,uint32(u)))
if H!=0{u=u+w
d=G
v=v-w
f=H
goto u
}
j=G
k=0
d:I=j
J=k
v:ac=int32(*_u8(a,uint32(I)))
K=J-ac
w:if K==0{goto x
}
y:N=0
z: *_u8(a,uint32(l4))=uint8(N)
goto b
i:c=c+1
goto r
j:ae=int32(*_u8(a,uint32(l4)))
if ae!=1{goto b
}
O=61
P=Fn37989(m,c,O)
a=m.M
af=int32(*_u8(a,uint32(P)))
if af==O{goto A
}
l=0
B:if l==0{goto C
}
ah=0
*_u8(a,uint32(l))=uint8(ah)
ai=Fn37990(m,c,8992388)
a=m.M
if ai!=0{goto D
}
*_i32(a,uint32(b)+52)=e
*_i32(a,uint32(b)+48)=l0
Fn36718(m,l3,9100873,b+48)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
e:p=3
goto c
s:K=0
goto w
t:I=l1
J=0
goto v
x:L=1
ad=int32(*_u8(a,uint32(c+t+L)))
if ad==93{N=L
goto z
}
goto y
A:l=P
goto B
C: *_i32(a,uint32(b)+36)=e
*_i32(a,uint32(b)+32)=l0
Fn36718(m,l3,9100830,b+32)
a=m.M
ag=m.ExcPending
if ag!=0{goto a
}
goto e
f: *_i32(a,uint32(b)+68)=e
*_i32(a,uint32(b)+64)=l0
Fn36718(m,l3,9100830,b- -64)
a=m.M
ao=m.ExcPending
if ao!=0{goto a
}
goto e
E:S=Q
n=l2+28
F:ak=Fn37990(m,S,c)
a=m.M
if ak!=0{goto G
}
U=n-16
al= *_i32(a,uint32(U))
if al!=0{goto b
}
am=Fn37997(m,R)
a=m.M
x=am+1
o=Fn38022(m,x)
a=m.M
if o==0{goto k
}
if x==0{goto k
}
base.MemoryCopy(m,o,R,x)
k: *_i32(a,uint32(U))=o
if o!=0{goto b
}
Fn36718(m,l3,8402340,0)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
goto e
D:Q= *_i32(a,uint32(l2))
if Q==0{goto f
}
R=l+1
goto E
G:T= *_i32(a,uint32(n))
if T!=0{S=T
n=n+28
goto F
}
goto f
goto f
}
func Fn37527(m*base.Module,l0 int32)int64{a:=m.M
var N,b,O,P,Q,R,t,S,u,d,T,U,f,v,V,e int32
var W,h,X,Y,Z,aa,ab,g,ac,ad,ae,c,w,x,k,y int32
var af,l,z,ag,n,A,ah,o,B,p,C,D,i,E,j,ai int32
var aj,F,ak,al,am,an,ao,q,r,G,ap,s,aq,ar,as,H int32
var at,I int32
var J,au,av,aw,K,L int64
_,_,_,_,_,_=T,ac,ae,aj,am,aq
N=m.G0
b=N-176
m.G0=b
O= *_i32(a,uint32(l0)+24)
P=Fn14104(m,O,b+32)
a=m.M
Q=m.ExcPending
if Q!=0{goto a
}
R= *_i32(a,uint32(b)+56)
t= *_i32(a,uint32(l0)+24)
S=Fn37997(m,t)
a=m.M
u=S+13
d=Fn38022(m,u)
a=m.M
if d==0{goto e
}
*_i32(a,uint32(b)+16)=t
T=Fn37958(m,d,u,8471835,b+16)
a=m.M
U=m.ExcPending
if U!=0{goto a
}
if P!=0{goto f
}
f=R
g:if f== -1{goto h
}
v=f
i:V=Fn37997(m,d)
a=m.M
e=V+d
j:W=m.G0
h=W-16
m.G0=h
X=Fn37717(m,h+12,4)
a=m.M
Y=m.ExcPending
if Y!=0{goto a
}
if X!=0{goto k
}
aa=int32(*(*uint8)(unsafe.Add(a,_consts[166])))
if aa==0{goto l
}
m:ae=28255512
aw= *(*int64)(unsafe.Add(a,_consts[167]))
K=aw*6364136223846793005+1
*(*int64)(unsafe.Add(a,_consts[167]))=K
c=base.I32_wrap_i64(int64(uint64(K)>>33))
n:m.G0=h+16
w=36
x=base.I32_div_u_s(c,w)
k=base.I32_rem_u_s(x,w)
if uint32(k)<10{goto o
}
y=k+87
p: *_u8(a,uint32(e-10))=uint8(y)
af=base.I32_div_u_s(c,int32(1296))
l=base.I32_rem_u_s(af,int32(36))
if uint32(l)<10{goto q
}
z=l+87
r: *_u8(a,uint32(e-9))=uint8(z)
ag=base.I32_div_u_s(c,int32(46656))
n=base.I32_rem_u_s(ag,int32(36))
if uint32(n)<10{goto s
}
A=n+87
t: *_u8(a,uint32(e-8))=uint8(A)
ah=base.I32_div_u_s(c,int32(1679616))
o=base.I32_rem_u_s(ah,int32(36))
if uint32(o)<10{goto u
}
B=o+87
v: *_u8(a,uint32(e-7))=uint8(B)
p=c-x*36
if uint32(p)<10{goto w
}
C=p+87
x: *_u8(a,uint32(e-11))=uint8(C)
D=base.I32_div_u_s(c,int32(60466176))
if uint32(c)<2176782336{goto y
}
i=D-36
z:if uint32(i)<10{goto A
}
E=i+87
B: *_u8(a,uint32(e-6))=uint8(E)
*_i32(a,uint32(b))=v
j=Fn14064(m,d,335564800,b)
a=m.M
ai=m.ExcPending
if ai!=0{goto a
}
if 0<=j{goto C
}
I= *(*int32)(unsafe.Add(a,_consts[60]))
if I==20{goto j
}
if l0!=0{goto D
}
E:Fn38023(m,d)
a=m.M
c:L= -1
F:m.G0=b+176
return L
a:return 0
e:if l0!=0{goto G
}
H:goto c
G: *_i32(a,uint32(l0)+4)=0
*_i32(a,uint32(l0))=14
goto H
f:f= -1
goto g
h:v=438
goto i
k:Z= *_i32(a,uint32(h)+12)
c=Z
goto n
l:ab=m.G0
g=ab-16
m.G0=g
*_i64(a,uint32(g)+8)=0
J=1000000000
ac=Fn37745(m,0,J,g+8)
a=m.M
au= *_i64(a,uint32(g)+8)
av=base.I64_div_u_s(au,J)
m.G0=g+16
*(*int64)(unsafe.Add(a,_consts[167]))=base.I64_extend_i32_u(base.I32_wrap_i64(av)-1)
ad=1
*(*uint8)(unsafe.Add(a,_consts[166]))=uint8(ad)
goto m
o:y=k|48
goto p
q:z=l|48
goto r
s:A=n|48
goto t
u:B=o|48
goto v
w:C=p|48
goto x
y:i=D
goto z
A:E=i|48
goto B
C:if f!= -1{goto I
}
J: *_i32(a,uint32(l0)+160)=d
F=Fn37915(m,j,9140525)
a=m.M
ak=m.ExcPending
if ak!=0{goto a
}
*_i32(a,uint32(l0)+164)=F
if F!=0{L=0
goto F
}
al= *(*int32)(unsafe.Add(a,_consts[60]))
if l0!=0{goto K
}
L:am=Fn14042(m,j)
a=m.M
an= *_i32(a,uint32(l0)+160)
ao=m.G0
q=ao-16
m.G0=q
r=Fn14097(m,an,q+12,28254700,28254704,1)
a=m.M
if r== -1{goto M
}
G= *(*int32)(unsafe.Add(a,_consts[59]))
ap=Fn37760(m,r,G)
a=m.M
if ap==0{goto b
}
s= *(*int32)(unsafe.Add(a,_consts[60]))
switch s-44{case 0,19:goto d
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18:goto b
default:}
if s==31{goto d
}
if s!=2{goto b
}
d:aq=Fn37761(m,r,G)
a=m.M
ar=28254668
as= *(*int32)(unsafe.Add(a,_consts[60]))
if as!=54{goto b
}
H=ar
N: *_i32(a,uint32(H))=44
b:m.G0=q+16
at= *_i32(a,uint32(l0)+160)
Fn38023(m,at)
a=m.M
*_i32(a,uint32(l0)+160)=0
goto c
I:aj=Fn14108(m,j,f)
a=m.M
goto J
K: *_i32(a,uint32(l0)+4)=al
*_i32(a,uint32(l0))=12
goto L
M:H=28254668
goto N
D: *_i32(a,uint32(l0)+4)=I
*_i32(a,uint32(l0))=12
goto E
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
