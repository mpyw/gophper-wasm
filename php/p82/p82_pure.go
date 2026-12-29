//go:build !arm64 && !amd64

package p82
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p81"
"unsafe"
)
func Fn2991(m*base.Module,l0 int32,l1 int32){a:=m.M
var ih,b,bR,c,C,bb,bS,bT,bc,bd,bU,ii,q,bV,be,bW int32
var aa,n,k,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,bf,b8 int32
var b9,bg,o,l,ca,cb,cc,cd,ce,cf,cg,ch,ci,cj,bh,p int32
var ij,r,ck,cl,cm,e,h,ik,cn,bi,co,cp,cq,cr,cs,ct int32
var cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,il,im,in,io,ip,cE int32
var cF,cG,cH,cI,cJ,cK,cL,cM,cN,cO,cP int32
var d,bj,bk,bl,bm,bn,bo,bp,bq,iq,ir,is,it,iu,iv,iw int64
var ix,br,bs,bt,bu,bv,bw,bx,by,cQ,cR,cS,cT,cU,cV,cW int64
var cX,cY,cZ,iy,c0,s,t,c1,iz,c2,c3,c4,c5,iA,c6,c7 int64
var iB,c8,c9,da,db,iC,dc,dd,iD,de,df,dg,dh,iE,di,dj int64
var iF,dk,dl,bz,bA,bB,bC,bD,bE,bF,bG,u,v,dm,dn,do int64
var dp,dq,dr,ds,dt,bH,bI,bJ,bK,bL,bM,bN,bO,du,dv,dw int64
var dx,dy,dz,dA,dB,dC,dD,iG,dE,w,x,dF,iH,dG,dH,dI int64
var dJ,iI,dK,dL,iJ,dM,dN,dO,dP,iK,dQ,dR,iL,dS,dT,dU int64
var dV,iM,dW,dX,iN,dY,dZ,d0,d1,d2,d3,d4,d5,d6,d7,d8 int64
var d9,ea,eb,ec,ed,ee,ef,iO,iP,iQ,iR,iS,iT,eg,eh,ei int64
var ej,ek,el,iU,em,en,iV,eo,D,y,ad,ep,iW,iX,eq,ae int64
var er,es,et,eu,ev,ew,ex,iY,ey,E,z,af,ez,iZ,eA,ag int64
var eB,eC,eD,eE,eF,eG,eH,i0,eI,F,A,ah,eJ,i1,eK,ai int64
var eL,eM,eN,eO,eP,eQ,eR,i2,eS,G,B,aj,eT,i3,eU,ak int64
var eV,eW,eX,eY,eZ,e0,e1,i4,i5,i6,i7,e2,e3,f,i8,ab int64
var e4,i9,i,H,e5,e6,al,e7,e8,e9,fa,fb,fc,fd,fe,ff int64
var fg,fh,fi,ja,fj,fk,jb,jc,fl,bP,fm,fn,fo,jd,je,jf int64
var fp,fq,fr,fs,ft,fu,am,jg,an,fv,jh,ao,I,fw,fx,ap int64
var fy,fz,fA,fB,fC,ji,aq,fD,jj,ar,J,fE,fF,as,fG,fH int64
var fI,fJ,fK,jk,jl,fL,jm,at,fM,jn,au,K,fN,fO,av,fP int64
var fQ,fR,fS,fT,jo,aw,fU,jp,ax,L,fV,fW,ay,fX,fY,fZ int64
var f0,f1,jq,jr,f2,js,az,f3,jt,aA,N,f4,f5,aB,f6,f7 int64
var f8,f9,ga,ju,aC,gb,jv,aD,O,gc,gd,aE,ge,gf,gg,gh int64
var gi,jw,jx,gj,jy,aF,gk,jz,aG,P,gl,gm,aH,gn,gp,gq int64
var gr,gs,jA,aI,gt,jB,aJ,Q,gu,gv,aK,gw,gx,gy,gz,gA int64
var jC,jD,gB,gC,jE,jF,jG,jH,ac,gD,jI,jJ,jK,j,R,gE int64
var gF,aL,gG,gH,gI,gJ,gK,gL,gM,gN,gO,gP,gQ,gR,jL,gS int64
var gT,jM,jN,jO,jP,bQ,gU,gV,gW,gX,gY,jQ,jR,gZ,g0,g1 int64
var aM,jS,jT,aN,g2,jU,jV,aO,S,g3,g4,aP,g5,g6,g7,g8 int64
var g9,jW,jX,aQ,ha,jY,jZ,aR,T,hb,hc,aS,hd,he,hf,hg int64
var hh,j0,j1,hi,j2,j3,aT,hj,j4,j5,aU,U,hk,hl,aV,hm int64
var hn,ho,hp,hq,j6,j7,aW,hr,j8,j9,aX,V,hs,ht,aY,hu int64
var hv,hw,hx,hy,ka,kb,hz,kc,kd,aZ,hA,ke,kf,a0,W,hB int64
var hC,a1,hD,hE,hF,hG,hH,kg,kh,a2,hI,ki,kj,a3,X,hJ int64
var hK,a4,hL,hM,hN,hO,hP,kk,kl,hQ,km,kn,a5,hR,ko,kp int64
var a6,Y,hS,hT,a7,hU,hV,hW,hX,hY,kq,kr,a8,hZ,ks,kt int64
var a9,Z,h0,h1,ba,h2,h3,h4,h5,h6,ku,kv,h7,h8,kw,g int64
var h9,ia,ib,ic,id,ie,ig int64
ih=m.G0
b=ih-416
m.G0=b
bR= *_i32(a,uint32(l1)+560)
if bR!=0{c=bR
}else{c=l1- -64
}
d= *_i64(a,uint32(l1)+528)
if 241<=uint64(d){bj= *_i64(a,uint32(l1)+56)
bk= *_i64(a,uint32(l1)+48)
bl= *_i64(a,uint32(l1)+40)
bm= *_i64(a,uint32(l1)+32)
bn= *_i64(a,uint32(l1)+24)
bo= *_i64(a,uint32(l1)+16)
bp= *_i64(a,uint32(l1)+8)
bq= *_i64(a,uint32(l1))
C= *_i32(a,uint32(l1)+512)
if 64<=uint32(C){bb=l1+256
bS= *_i32(a,uint32(l1)+520)
bT=c+bS<<3
bc=int32(uint32(C-1)>>6)
bd= *_i32(a,uint32(l1)+536)
bU=bd-bS
if uint32(bc)<uint32(bU){b8=bT
bH=bj
bI=bk
bJ=bl
bK=bm
bL=bn
bM=bo
bN=bp
b9=bb
bO=bq
bg=bc
}else{ii= *_i32(a,uint32(l1)+540)
q=c+ii
iq= *_i64(a,uint32(q)+56)
ir= *_i64(a,uint32(q)+48)
is= *_i64(a,uint32(q)+40)
it= *_i64(a,uint32(q)+32)
iu= *_i64(a,uint32(q)+24)
iv= *_i64(a,uint32(q)+16)
iw= *_i64(a,uint32(q)+8)
ix= *_i64(a,uint32(q))
bV=bT
br=bj
bs=bk
bt=bl
bu=bm
bv=bn
bw=bo
bx=bp
be=bb
by=bq
bW=bc
aa=bU
for{if aa!=0{n=bV
cQ=br
k=be
cR=bs
cS=bt
cT=bu
cU=bv
cV=bw
cW=bx
bX=aa
cX=by
for{bY=48
cY= *_i64(a,uint32(k+bY))
bZ=56
cZ= *_i64(a,uint32(k+bZ))
iy= *_i64(a,uint32(n+bZ))
c0=cZ^iy
s=4294967295
t=32
c1=cY+cQ+c0&s*int64(uint64(c0)>>(uint(t)%64))
iz= *_i64(a,uint32(n+bY))
c2=iz^cY
c3=cR+cZ+c2&s*int64(uint64(c2)>>(uint(t)%64))
b0=32
c4= *_i64(a,uint32(k+b0))
b1=40
c5= *_i64(a,uint32(k+b1))
iA= *_i64(a,uint32(n+b1))
c6=c5^iA
c7=c4+cS+c6&s*int64(uint64(c6)>>(uint(t)%64))
iB= *_i64(a,uint32(n+b0))
c8=iB^c4
c9=cT+c5+c8&s*int64(uint64(c8)>>(uint(t)%64))
b2=16
da= *_i64(a,uint32(k+b2))
b3=24
db= *_i64(a,uint32(k+b3))
iC= *_i64(a,uint32(n+b3))
dc=db^iC
dd=da+cU+dc&s*int64(uint64(dc)>>(uint(t)%64))
iD= *_i64(a,uint32(n+b2))
de=iD^da
df=cV+db+de&s*int64(uint64(de)>>(uint(t)%64))
dg= *_i64(a,uint32(k))
b4=8
dh= *_i64(a,uint32(k+b4))
b5=n+b4
iE= *_i64(a,uint32(b5))
di=dh^iE
dj=dg+cW+di&s*int64(uint64(di)>>(uint(t)%64))
iF= *_i64(a,uint32(n))
dk=iF^dg
dl=dh+cX+dk&s*int64(uint64(dk)>>(uint(t)%64))
b6=bX-1
if b6!=0{n=b5
cQ=c1
k=k- -64
cR=c3
cS=c7
cT=c9
cU=dd
cV=df
cW=dj
bX=b6
cX=dl
continue
}
break
break
}
bz=c1
bA=c3
bB=c7
bC=c9
bD=dd
bE=df
bF=dj
bG=dl
}else{bz=br
bA=bs
bB=bt
bC=bu
bD=bv
bE=bw
bF=bx
bG=by
}
b7=be+aa<<6
u=47
v=2654435761
dm=(iq^int64(uint64(bz)>>(uint(u)%64))^bz)*v
dn=(ir^int64(uint64(bA)>>(uint(u)%64))^bA)*v
do=(is^int64(uint64(bB)>>(uint(u)%64))^bB)*v
dp=(it^int64(uint64(bC)>>(uint(u)%64))^bC)*v
dq=(iu^int64(uint64(bD)>>(uint(u)%64))^bD)*v
dr=(iv^int64(uint64(bE)>>(uint(u)%64))^bE)*v
ds=(iw^int64(uint64(bF)>>(uint(u)%64))^bF)*v
dt=(ix^int64(uint64(bG)>>(uint(u)%64))^bG)*v
bf=bW-aa
if uint32(bd)<=uint32(bf){bV=c
br=dm
bs=dn
bt=do
bu=dp
bv=dq
bw=dr
bx=ds
be=b7
by=dt
bW=bf
aa=bd
continue
}
break
break
}
b8=c
bH=dm
bI=dn
bJ=do
bK=dp
bL=dq
bM=dr
bN=ds
b9=b7
bO=dt
bg=bf
}
if bg!=0{o=b8
du=bH
dv=bI
dw=bJ
dx=bK
dy=bL
dz=bM
dA=bN
l=b9
dB=bO
ca=bg
for{cb=48
dC= *_i64(a,uint32(l+cb))
cc=56
dD= *_i64(a,uint32(l+cc))
iG= *_i64(a,uint32(o+cc))
dE=dD^iG
w=4294967295
x=32
dF=dC+du+dE&w*int64(uint64(dE)>>(uint(x)%64))
iH= *_i64(a,uint32(o+cb))
dG=iH^dC
dH=dv+dD+dG&w*int64(uint64(dG)>>(uint(x)%64))
cd=32
dI= *_i64(a,uint32(l+cd))
ce=40
dJ= *_i64(a,uint32(l+ce))
iI= *_i64(a,uint32(o+ce))
dK=dJ^iI
dL=dI+dw+dK&w*int64(uint64(dK)>>(uint(x)%64))
iJ= *_i64(a,uint32(o+cd))
dM=iJ^dI
dN=dx+dJ+dM&w*int64(uint64(dM)>>(uint(x)%64))
cf=16
dO= *_i64(a,uint32(l+cf))
cg=24
dP= *_i64(a,uint32(l+cg))
iK= *_i64(a,uint32(o+cg))
dQ=dP^iK
dR=dO+dy+dQ&w*int64(uint64(dQ)>>(uint(x)%64))
iL= *_i64(a,uint32(o+cf))
dS=iL^dO
dT=dz+dP+dS&w*int64(uint64(dS)>>(uint(x)%64))
dU= *_i64(a,uint32(l))
ch=8
dV= *_i64(a,uint32(l+ch))
ci=o+ch
iM= *_i64(a,uint32(ci))
dW=dV^iM
dX=dU+dA+dW&w*int64(uint64(dW)>>(uint(x)%64))
iN= *_i64(a,uint32(o))
dY=iN^dU
dZ=dV+dB+dY&w*int64(uint64(dY)>>(uint(x)%64))
cj=ca-1
if cj!=0{o=ci
du=dF
dv=dH
dw=dL
dx=dN
dy=dR
dz=dT
dA=dX
l=l- -64
dB=dZ
ca=cj
continue
}
break
break
}
d0=dF
d1=dH
d2=dL
d3=dN
d4=dR
d5=dT
d6=dX
d7=dZ
}else{d0=bH
d1=bI
d2=bJ
d3=bK
d4=bL
d5=bM
d6=bN
d7=bO
}
d8=d0
d9=d1
ea=d2
eb=d3
ec=d4
ed=d5
ee=d6
ef=d7
p=C+bb+ -64
}else{bh=64-C
if bh!=0{base.MemoryCopy(m,b+352,l1+C+448,bh)
}else{}
if C!=0{base.MemoryCopy(m,b+352+bh,l1+256,C)
}else{}
d8=bj
d9=bk
ea=bl
eb=bm
ec=bn
ed=bo
ee=bp
ef=bq
p=b+352
}
ij= *_i32(a,uint32(l1)+540)
r=c+ij
iO= *_i64(a,uint32(r)+49)
iP= *_i64(a,uint32(r)+41)
iQ= *_i64(a,uint32(r)+33)
iR= *_i64(a,uint32(r)+25)
iS= *_i64(a,uint32(r)+17)
iT= *_i64(a,uint32(r)+9)
eg= *_i64(a,uint32(p)+56)
eh= *_i64(a,uint32(p)+48)
ei= *_i64(a,uint32(p)+40)
ej= *_i64(a,uint32(p)+32)
ek= *_i64(a,uint32(p)+24)
el= *_i64(a,uint32(p)+16)
ck=b+48
iU= *_i64(a,uint32(c)+19)
em= *_i64(a,uint32(p))
en= *_i64(a,uint32(p)+8)
iV= *_i64(a,uint32(r)+1)
eo=en^iV
D=4294967295
y=32
ad=iU^(em+ee+eo&D*int64(uint64(eo)>>(uint(y)%64)))
ep=0
iW= *_i64(a,uint32(c)+11)
iX= *_i64(a,uint32(r-7))
eq=iX^em
ae=iW^(en+ef+eq&D*int64(uint64(eq)>>(uint(y)%64)))
er=int64(uint64(ae)>>(uint(y)%64))
es=int64(uint64(ad)>>(uint(y)%64))
et=ae&D
eu=ad&D
ev=et*eu
ew=int64(uint64(ev)>>(uint(y)%64))+et*es
ex=eu*er+ew&D
*_i64(a,uint32(ck)+8)=ad*ep+ep*ae+er*es+int64(uint64(ew)>>(uint(y)%64))+int64(uint64(ex)>>(uint(y)%64))
*_i64(a,uint32(ck))=ev&D|ex<<(uint(y)%64)
cl=b+32
iY= *_i64(a,uint32(c)+35)
ey=ek^iS
E=4294967295
z=32
af=iY^(ec+el+ey&E*int64(uint64(ey)>>(uint(z)%64)))
ez=0
iZ= *_i64(a,uint32(c)+27)
eA=el^iT
ag=iZ^(ed+ek+eA&E*int64(uint64(eA)>>(uint(z)%64)))
eB=int64(uint64(ag)>>(uint(z)%64))
eC=int64(uint64(af)>>(uint(z)%64))
eD=ag&E
eE=af&E
eF=eD*eE
eG=int64(uint64(eF)>>(uint(z)%64))+eD*eC
eH=eE*eB+eG&E
*_i64(a,uint32(cl)+8)=af*ez+ez*ag+eB*eC+int64(uint64(eG)>>(uint(z)%64))+int64(uint64(eH)>>(uint(z)%64))
*_i64(a,uint32(cl))=eF&E|eH<<(uint(z)%64)
cm=b+16
i0= *_i64(a,uint32(c)+51)
eI=ei^iQ
F=4294967295
A=32
ah=i0^(ea+ej+eI&F*int64(uint64(eI)>>(uint(A)%64)))
eJ=0
i1= *_i64(a,uint32(c)+43)
eK=ej^iR
ai=i1^(eb+ei+eK&F*int64(uint64(eK)>>(uint(A)%64)))
eL=int64(uint64(ai)>>(uint(A)%64))
eM=int64(uint64(ah)>>(uint(A)%64))
eN=ai&F
eO=ah&F
eP=eN*eO
eQ=int64(uint64(eP)>>(uint(A)%64))+eN*eM
eR=eO*eL+eQ&F
*_i64(a,uint32(cm)+8)=ah*eJ+eJ*ai+eL*eM+int64(uint64(eQ)>>(uint(A)%64))+int64(uint64(eR)>>(uint(A)%64))
*_i64(a,uint32(cm))=eP&F|eR<<(uint(A)%64)
i2= *_i64(a,uint32(c)+67)
eS=eg^iO
G=4294967295
B=32
aj=i2^(d8+eh+eS&G*int64(uint64(eS)>>(uint(B)%64)))
eT=0
i3= *_i64(a,uint32(c)+59)
eU=eh^iP
ak=i3^(d9+eg+eU&G*int64(uint64(eU)>>(uint(B)%64)))
eV=int64(uint64(ak)>>(uint(B)%64))
eW=int64(uint64(aj)>>(uint(B)%64))
eX=ak&G
eY=aj&G
eZ=eX*eY
e0=int64(uint64(eZ)>>(uint(B)%64))+eX*eW
e1=eY*eV+e0&G
*_i64(a,uint32(b)+8)=aj*eT+eT*ak+eV*eW+int64(uint64(e0)>>(uint(B)%64))+int64(uint64(e1)>>(uint(B)%64))
*_i64(a,uint32(b))=eZ&G|e1<<(uint(B)%64)
i4= *_i64(a,uint32(b)+56)
i5= *_i64(a,uint32(b)+40)
i6= *_i64(a,uint32(b)+24)
i7= *_i64(a,uint32(b)+8)
e2=d*-7046029288634856825+(i4^ae*ad)+(i5^af*ag)+(i6^ah*ai)+(i7^aj*ak)
e3=(int64(uint64(e2)>>37)^e2)*1609587791953885689
g=int64(uint64(e3)>>32)^e3
}else{e=l1+256
h=base.I32_wrap_i64(d)
ik= *_i32(a,uint32(l1)+516)
if ik!=0{f= *_i64(a,uint32(l1)+544)
if uint64(d)<=16{if 9<=uint64(d){cn=b+208
i8= *_i64(a,uint32(h+e-8))
ab=i8^(-5812251307325107654-f)
e4=0
i9= *_i64(a,uint32(e))
i=i9^(f+7458650908927343033)
H=32
e5=int64(uint64(i)>>(uint(H)%64))
e6=int64(uint64(ab)>>(uint(H)%64))
al=4294967295
e7=i&al
e8=ab&al
e9=e7*e8
fa=int64(uint64(e9)>>(uint(H)%64))+e7*e6
fb=e8*e5+fa&al
*_i64(a,uint32(cn)+8)=ab*e4+e4*i+e5*e6+int64(uint64(fa)>>(uint(H)%64))+int64(uint64(fb)>>(uint(H)%64))
*_i64(a,uint32(cn))=e9&al|fb<<(uint(H)%64)
fc=56
fd=65280
fe=40
ff=16711680
fg=24
fh=4278190080
fi=8
ja= *_i64(a,uint32(b)+216)
fj=i<<(uint(fc)%64)|i&fd<<(uint(fe)%64)|(i&ff<<(uint(fg)%64)|i&fh<<(uint(fi)%64))|(int64(uint64(i)>>(uint(fi)%64))&fh|int64(uint64(i)>>(uint(fg)%64))&ff|(int64(uint64(i)>>(uint(fe)%64))&fd|int64(uint64(i)>>(uint(fc)%64))))+d+ab+(ja^i*ab)
fk=(int64(uint64(fj)>>37)^fj)*1609587791953885689
g=int64(uint64(fk)>>32)^fk
}else{if 4<=uint64(d){jb=int64(*_u32(a,uint32(h+e-4)))
jc=int64(*_u32(a,uint32(e)))
fl=32
bi=base.I32_wrap_i64(f)
co=8
bP=jb|jc<<(uint(fl)%64)^(-4090762196417718878-(base.I64_extend_i32_u(int32(uint32((bi^base.I32_rotr(bi,int32(16)))&-16711936)>>(uint(co)%32))^base.I32_rotr(bi,co))<<(uint(fl)%64)^f))
fm= -6939452855193903323
fn=(base.I64_rotl(bP,int64(49))^base.I64_rotl(bP,int64(24))^bP)*fm
fo=(int64(uint64(fn)>>35)+d^fn)*fm
g=int64(uint64(fo)>>28)^fo
}else{if d!=0{cp=1
jd=int64(*_u8(a,uint32(h+e-cp)))
je=int64(*_u8(a,uint32(e)))
jf=int64(*_u8(a,uint32(e+int32(uint32(h)>>(uint(cp)%32)))))
fp=f+2267503259
fq=(jd|(je<<16|d<<8|jf<<24)^int64(uint64(fp)>>33)^fp)* -4417276706812531889
fr=(int64(uint64(fq)>>29)^fq)*1609587929392839161
g=int64(uint64(fr)>>32)^fr
}else{fs=f^ -8707998980786479652
ft=(int64(uint64(fs)>>33)^fs)* -4417276706812531889
fu=(int64(uint64(ft)>>29)^ft)*1609587929392839161
g=int64(uint64(fu)>>32)^fu
}
}
}
}else{if uint64(d)<=128{am=d* -7046029288634856825
if 33<=uint64(d){if 65<=uint64(d){if 97<=uint64(d){cq=b+336
jg= *_i64(a,uint32(l1)+312)
an=jg^(2111919702937427193-f)
fv=0
jh= *_i64(a,uint32(l1)+304)
ao=jh^(f+4554437623014685352)
I=32
fw=int64(uint64(ao)>>(uint(I)%64))
fx=int64(uint64(an)>>(uint(I)%64))
ap=4294967295
fy=ao&ap
fz=an&ap
fA=fy*fz
fB=int64(uint64(fA)>>(uint(I)%64))+fy*fx
fC=fz*fw+fB&ap
*_i64(a,uint32(cq)+8)=an*fv+fv*ao+fw*fx+int64(uint64(fB)>>(uint(I)%64))+int64(uint64(fC)>>(uint(I)%64))
*_i64(a,uint32(cq))=fA&ap|fC<<(uint(I)%64)
cr=b+320
cs=h+e
ji= *_i64(a,uint32(cs-56))
aq=ji^(7238261902898274248-f)
fD=0
jj= *_i64(a,uint32(cs+-64))
ar=jj^(f+3556072174620004746)
J=32
fE=int64(uint64(ar)>>(uint(J)%64))
fF=int64(uint64(aq)>>(uint(J)%64))
as=4294967295
fG=ar&as
fH=aq&as
fI=fG*fH
fJ=int64(uint64(fI)>>(uint(J)%64))+fG*fF
fK=fH*fE+fJ&as
*_i64(a,uint32(cr)+8)=aq*fD+fD*ar+fE*fF+int64(uint64(fJ)>>(uint(J)%64))+int64(uint64(fK)>>(uint(J)%64))
*_i64(a,uint32(cr))=fI&as|fK<<(uint(J)%64)
jk= *_i64(a,uint32(b)+344)
jl= *_i64(a,uint32(b)+328)
fL=jk^an*ao+am+(jl^aq*ar)
}else{fL=am
}
ct=b+304
jm= *_i64(a,uint32(l1)+296)
at=jm^(-6688317018830679928-f)
fM=0
jn= *_i64(a,uint32(l1)+288)
au=jn^(f-3818837453329782724)
K=32
fN=int64(uint64(au)>>(uint(K)%64))
fO=int64(uint64(at)>>(uint(K)%64))
av=4294967295
fP=au&av
fQ=at&av
fR=fP*fQ
fS=int64(uint64(fR)>>(uint(K)%64))+fP*fO
fT=fQ*fN+fS&av
*_i64(a,uint32(ct)+8)=at*fM+fM*au+fN*fO+int64(uint64(fS)>>(uint(K)%64))+int64(uint64(fT)>>(uint(K)%64))
*_i64(a,uint32(ct))=fR&av|fT<<(uint(K)%64)
cu=b+288
cv=h+e
jo= *_i64(a,uint32(cv-40))
aw=jo^(-2833645246901970632-f)
fU=0
jp= *_i64(a,uint32(cv-48))
ax=jp^(f+5690594596133299313)
L=32
fV=int64(uint64(ax)>>(uint(L)%64))
fW=int64(uint64(aw)>>(uint(L)%64))
ay=4294967295
fX=ax&ay
fY=aw&ay
fZ=fX*fY
f0=int64(uint64(fZ)>>(uint(L)%64))+fX*fW
f1=fY*fV+f0&ay
*_i64(a,uint32(cu)+8)=aw*fU+fU*ax+fV*fW+int64(uint64(f0)>>(uint(L)%64))+int64(uint64(f1)>>(uint(L)%64))
*_i64(a,uint32(cu))=fZ&ay|f1<<(uint(L)%64)
jq= *_i64(a,uint32(b)+312)
jr= *_i64(a,uint32(b)+296)
f2=jq^at*au+fL+(jr^aw*ax)
}else{f2=am
}
cw=b+272
js= *_i64(a,uint32(l1)+280)
az=js^(2410270004345854594-f)
f3=0
jt= *_i64(a,uint32(l1)+272)
aA=jt^(f+8711581037947681227)
N=32
f4=int64(uint64(aA)>>(uint(N)%64))
f5=int64(uint64(az)>>(uint(N)%64))
aB=4294967295
f6=aA&aB
f7=az&aB
f8=f6*f7
f9=int64(uint64(f8)>>(uint(N)%64))+f6*f5
ga=f7*f4+f9&aB
*_i64(a,uint32(cw)+8)=az*f3+f3*aA+f4*f5+int64(uint64(f9)>>(uint(N)%64))+int64(uint64(ga)>>(uint(N)%64))
*_i64(a,uint32(cw))=f8&aB|ga<<(uint(N)%64)
cx=b+256
cy=h+e
ju= *_i64(a,uint32(cy-24))
aC=ju^(5487137525590930912-f)
gb=0
jv= *_i64(a,uint32(cy-32))
aD=jv^(f-8204357891075471176)
O=32
gc=int64(uint64(aD)>>(uint(O)%64))
gd=int64(uint64(aC)>>(uint(O)%64))
aE=4294967295
ge=aD&aE
gf=aC&aE
gg=ge*gf
gh=int64(uint64(gg)>>(uint(O)%64))+ge*gd
gi=gf*gc+gh&aE
*_i64(a,uint32(cx)+8)=aC*gb+gb*aD+gc*gd+int64(uint64(gh)>>(uint(O)%64))+int64(uint64(gi)>>(uint(O)%64))
*_i64(a,uint32(cx))=gg&aE|gi<<(uint(O)%64)
jw= *_i64(a,uint32(b)+280)
jx= *_i64(a,uint32(b)+264)
gj=jw^az*aA+f2+(jx^aC*aD)
}else{gj=am
}
cz=b+240
jy= *_i64(a,uint32(l1)+264)
aF=jy^(2066345149520216444-f)
gk=0
jz= *_i64(a,uint32(l1)+256)
aG=jz^(f-4734510112055689544)
P=32
gl=int64(uint64(aG)>>(uint(P)%64))
gm=int64(uint64(aF)>>(uint(P)%64))
aH=4294967295
gn=aG&aH
gp=aF&aH
gq=gn*gp
gr=int64(uint64(gq)>>(uint(P)%64))+gn*gm
gs=gp*gl+gr&aH
*_i64(a,uint32(cz)+8)=aF*gk+gk*aG+gl*gm+int64(uint64(gr)>>(uint(P)%64))+int64(uint64(gs)>>(uint(P)%64))
*_i64(a,uint32(cz))=gq&aH|gs<<(uint(P)%64)
cA=b+224
cB=h+e
jA= *_i64(a,uint32(cB-8))
aI=jA^(2262974939099578482-f)
gt=0
jB= *_i64(a,uint32(cB-16))
aJ=jB^(f-2623469361688619810)
Q=32
gu=int64(uint64(aJ)>>(uint(Q)%64))
gv=int64(uint64(aI)>>(uint(Q)%64))
aK=4294967295
gw=aJ&aK
gx=aI&aK
gy=gw*gx
gz=int64(uint64(gy)>>(uint(Q)%64))+gw*gv
gA=gx*gu+gz&aK
*_i64(a,uint32(cA)+8)=aI*gt+gt*aJ+gu*gv+int64(uint64(gz)>>(uint(Q)%64))+int64(uint64(gA)>>(uint(Q)%64))
*_i64(a,uint32(cA))=gy&aK|gA<<(uint(Q)%64)
jC= *_i64(a,uint32(b)+248)
jD= *_i64(a,uint32(b)+232)
gB=jC^aF*aG+gj+(jD^aJ*aI)
gC=(int64(uint64(gB)>>37)^gB)*1609587791953885689
g=int64(uint64(gC)>>32)^gC
}else{jE=Fn2992(m,e,h,21320640,f)
a=m.M
g=jE
}
}
}else{if uint64(d)<=16{if 9<=uint64(d){cC=b- -64
jF= *_i64(a,uint32(h+e-8))
jG= *_i64(a,uint32(c)+48)
jH= *_i64(a,uint32(c)+40)
ac=jF^(jG^jH)
gD=0
jI= *_i64(a,uint32(e))
jJ= *_i64(a,uint32(c)+32)
jK= *_i64(a,uint32(c)+24)
j=jI^(jJ^jK)
R=32
gE=int64(uint64(j)>>(uint(R)%64))
gF=int64(uint64(ac)>>(uint(R)%64))
aL=4294967295
gG=j&aL
gH=ac&aL
gI=gG*gH
gJ=int64(uint64(gI)>>(uint(R)%64))+gG*gF
gK=gH*gE+gJ&aL
*_i64(a,uint32(cC)+8)=ac*gD+gD*j+gE*gF+int64(uint64(gJ)>>(uint(R)%64))+int64(uint64(gK)>>(uint(R)%64))
*_i64(a,uint32(cC))=gI&aL|gK<<(uint(R)%64)
gL=56
gM=65280
gN=40
gO=16711680
gP=24
gQ=4278190080
gR=8
jL= *_i64(a,uint32(b)+72)
gS=j<<(uint(gL)%64)|j&gM<<(uint(gN)%64)|(j&gO<<(uint(gP)%64)|j&gQ<<(uint(gR)%64))|(int64(uint64(j)>>(uint(gR)%64))&gQ|int64(uint64(j)>>(uint(gP)%64))&gO|(int64(uint64(j)>>(uint(gN)%64))&gM|int64(uint64(j)>>(uint(gL)%64))))+d+ac+(jL^j*ac)
gT=(int64(uint64(gS)>>37)^gS)*1609587791953885689
g=int64(uint64(gT)>>32)^gT
}else{if 4<=uint64(d){jM=int64(*_u32(a,uint32(h+e-4)))
jN=int64(*_u32(a,uint32(e)))
jO= *_i64(a,uint32(c)+16)
jP= *_i64(a,uint32(c)+8)
bQ=jM|jN<<32^(jO^jP)
gU= -6939452855193903323
gV=(base.I64_rotl(bQ,int64(49))^base.I64_rotl(bQ,int64(24))^bQ)*gU
gW=(int64(uint64(gV)>>35)+d^gV)*gU
g=int64(uint64(gW)>>28)^gW
}else{if d!=0{cD=1
il=int32(*_u8(a,uint32(h+e-cD)))
im=int32(*_u8(a,uint32(e+int32(uint32(h)>>(uint(cD)%32)))))
in=int32(*_u8(a,uint32(e)))
io= *_i32(a,uint32(c)+4)
ip= *_i32(a,uint32(c))
gX=base.I64_extend_i32_u(il|(im<<24|in<<16)|h<<8^(io^ip))* -4417276706812531889
gY=(int64(uint64(gX)>>29)^gX)*1609587929392839161
g=int64(uint64(gY)>>32)^gY
}else{jQ= *_i64(a,uint32(c)+64)
jR= *_i64(a,uint32(c)+56)
gZ=jQ^jR
g0=(int64(uint64(gZ)>>33)^gZ)* -4417276706812531889
g1=(int64(uint64(g0)>>29)^g0)*1609587929392839161
g=int64(uint64(g1)>>32)^g1
}
}
}
}else{if uint64(d)<=128{aM=d* -7046029288634856825
if 33<=uint64(d){if 65<=uint64(d){if 97<=uint64(d){cE=b+192
jS= *_i64(a,uint32(c)+104)
jT= *_i64(a,uint32(l1)+312)
aN=jS^jT
g2=0
jU= *_i64(a,uint32(c)+96)
jV= *_i64(a,uint32(l1)+304)
aO=jU^jV
S=32
g3=int64(uint64(aO)>>(uint(S)%64))
g4=int64(uint64(aN)>>(uint(S)%64))
aP=4294967295
g5=aO&aP
g6=aN&aP
g7=g5*g6
g8=int64(uint64(g7)>>(uint(S)%64))+g5*g4
g9=g6*g3+g8&aP
*_i64(a,uint32(cE)+8)=aN*g2+g2*aO+g3*g4+int64(uint64(g8)>>(uint(S)%64))+int64(uint64(g9)>>(uint(S)%64))
*_i64(a,uint32(cE))=g7&aP|g9<<(uint(S)%64)
cF=b+176
jW= *_i64(a,uint32(c)+120)
cG=h+e
jX= *_i64(a,uint32(cG-56))
aQ=jW^jX
ha=0
jY= *_i64(a,uint32(c)+112)
jZ= *_i64(a,uint32(cG+-64))
aR=jY^jZ
T=32
hb=int64(uint64(aR)>>(uint(T)%64))
hc=int64(uint64(aQ)>>(uint(T)%64))
aS=4294967295
hd=aR&aS
he=aQ&aS
hf=hd*he
hg=int64(uint64(hf)>>(uint(T)%64))+hd*hc
hh=he*hb+hg&aS
*_i64(a,uint32(cF)+8)=aQ*ha+ha*aR+hb*hc+int64(uint64(hg)>>(uint(T)%64))+int64(uint64(hh)>>(uint(T)%64))
*_i64(a,uint32(cF))=hf&aS|hh<<(uint(T)%64)
j0= *_i64(a,uint32(b)+200)
j1= *_i64(a,uint32(b)+184)
hi=j0^aN*aO+aM+(j1^aQ*aR)
}else{hi=aM
}
cH=b+160
j2= *_i64(a,uint32(c)+72)
j3= *_i64(a,uint32(l1)+296)
aT=j2^j3
hj=0
j4= *_i64(a,uint32(c)+64)
j5= *_i64(a,uint32(l1)+288)
aU=j4^j5
U=32
hk=int64(uint64(aU)>>(uint(U)%64))
hl=int64(uint64(aT)>>(uint(U)%64))
aV=4294967295
hm=aU&aV
hn=aT&aV
ho=hm*hn
hp=int64(uint64(ho)>>(uint(U)%64))+hm*hl
hq=hn*hk+hp&aV
*_i64(a,uint32(cH)+8)=aT*hj+hj*aU+hk*hl+int64(uint64(hp)>>(uint(U)%64))+int64(uint64(hq)>>(uint(U)%64))
*_i64(a,uint32(cH))=ho&aV|hq<<(uint(U)%64)
cI=b+144
j6= *_i64(a,uint32(c)+88)
cJ=h+e
j7= *_i64(a,uint32(cJ-40))
aW=j6^j7
hr=0
j8= *_i64(a,uint32(c)+80)
j9= *_i64(a,uint32(cJ-48))
aX=j8^j9
V=32
hs=int64(uint64(aX)>>(uint(V)%64))
ht=int64(uint64(aW)>>(uint(V)%64))
aY=4294967295
hu=aX&aY
hv=aW&aY
hw=hu*hv
hx=int64(uint64(hw)>>(uint(V)%64))+hu*ht
hy=hv*hs+hx&aY
*_i64(a,uint32(cI)+8)=aW*hr+hr*aX+hs*ht+int64(uint64(hx)>>(uint(V)%64))+int64(uint64(hy)>>(uint(V)%64))
*_i64(a,uint32(cI))=hw&aY|hy<<(uint(V)%64)
ka= *_i64(a,uint32(b)+168)
kb= *_i64(a,uint32(b)+152)
hz=ka^aT*aU+hi+(kb^aW*aX)
}else{hz=aM
}
cK=b+128
kc= *_i64(a,uint32(c)+40)
kd= *_i64(a,uint32(l1)+280)
aZ=kc^kd
hA=0
ke= *_i64(a,uint32(c)+32)
kf= *_i64(a,uint32(l1)+272)
a0=ke^kf
W=32
hB=int64(uint64(a0)>>(uint(W)%64))
hC=int64(uint64(aZ)>>(uint(W)%64))
a1=4294967295
hD=a0&a1
hE=aZ&a1
hF=hD*hE
hG=int64(uint64(hF)>>(uint(W)%64))+hD*hC
hH=hE*hB+hG&a1
*_i64(a,uint32(cK)+8)=aZ*hA+hA*a0+hB*hC+int64(uint64(hG)>>(uint(W)%64))+int64(uint64(hH)>>(uint(W)%64))
*_i64(a,uint32(cK))=hF&a1|hH<<(uint(W)%64)
cL=b+112
kg= *_i64(a,uint32(c)+56)
cM=h+e
kh= *_i64(a,uint32(cM-24))
a2=kg^kh
hI=0
ki= *_i64(a,uint32(c)+48)
kj= *_i64(a,uint32(cM-32))
a3=ki^kj
X=32
hJ=int64(uint64(a3)>>(uint(X)%64))
hK=int64(uint64(a2)>>(uint(X)%64))
a4=4294967295
hL=a3&a4
hM=a2&a4
hN=hL*hM
hO=int64(uint64(hN)>>(uint(X)%64))+hL*hK
hP=hM*hJ+hO&a4
*_i64(a,uint32(cL)+8)=a2*hI+hI*a3+hJ*hK+int64(uint64(hO)>>(uint(X)%64))+int64(uint64(hP)>>(uint(X)%64))
*_i64(a,uint32(cL))=hN&a4|hP<<(uint(X)%64)
kk= *_i64(a,uint32(b)+136)
kl= *_i64(a,uint32(b)+120)
hQ=kk^aZ*a0+hz+(kl^a2*a3)
}else{hQ=aM
}
cN=b+96
km= *_i64(a,uint32(c)+8)
kn= *_i64(a,uint32(l1)+264)
a5=km^kn
hR=0
ko= *_i64(a,uint32(c))
kp= *_i64(a,uint32(l1)+256)
a6=ko^kp
Y=32
hS=int64(uint64(a6)>>(uint(Y)%64))
hT=int64(uint64(a5)>>(uint(Y)%64))
a7=4294967295
hU=a6&a7
hV=a5&a7
hW=hU*hV
hX=int64(uint64(hW)>>(uint(Y)%64))+hU*hT
hY=hV*hS+hX&a7
*_i64(a,uint32(cN)+8)=a5*hR+hR*a6+hS*hT+int64(uint64(hX)>>(uint(Y)%64))+int64(uint64(hY)>>(uint(Y)%64))
*_i64(a,uint32(cN))=hW&a7|hY<<(uint(Y)%64)
cO=b+80
kq= *_i64(a,uint32(c)+24)
cP=h+e
kr= *_i64(a,uint32(cP-8))
a8=kq^kr
hZ=0
ks= *_i64(a,uint32(c)+16)
kt= *_i64(a,uint32(cP-16))
a9=ks^kt
Z=32
h0=int64(uint64(a9)>>(uint(Z)%64))
h1=int64(uint64(a8)>>(uint(Z)%64))
ba=4294967295
h2=a9&ba
h3=a8&ba
h4=h2*h3
h5=int64(uint64(h4)>>(uint(Z)%64))+h2*h1
h6=h3*h0+h5&ba
*_i64(a,uint32(cO)+8)=a8*hZ+hZ*a9+h0*h1+int64(uint64(h5)>>(uint(Z)%64))+int64(uint64(h6)>>(uint(Z)%64))
*_i64(a,uint32(cO))=h4&ba|h6<<(uint(Z)%64)
ku= *_i64(a,uint32(b)+104)
kv= *_i64(a,uint32(b)+88)
h7=ku^a5*a6+hQ+(kv^a8*a9)
h8=(int64(uint64(h7)>>37)^h7)*1609587791953885689
g=int64(uint64(h8)>>32)^h8
}else{kw=Fn2992(m,e,h,c,0)
a=m.M
g=kw
}
}
}
}
h9=56
ia=65280
ib=40
ic=16711680
id=24
ie=4278190080
ig=8
*_i64(a,uint32(l0))=g<<(uint(h9)%64)|g&ia<<(uint(ib)%64)|(g&ic<<(uint(id)%64)|g&ie<<(uint(ig)%64))|(int64(uint64(g)>>(uint(ig)%64))&ie|int64(uint64(g)>>(uint(id)%64))&ic|(int64(uint64(g)>>(uint(ib)%64))&ia|int64(uint64(g)>>(uint(h9)%64))))
m.G0=b+416
return
}
func Fn5518(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var bg,bh,bi,b,E,bj,F,bk,bl,bm,bn,bo,bp,bq,G,br int32
var H,d,bs,bt,bu,bv,I,bw,J,bx,by,bz,bA,K,L,bB int32
var N,bC,bD,bE,bF,bG,bH,bI,O,bJ,P,e,bK,bL,bM,bN int32
var Q,bO,R,bP,bQ,bR,bS,S,T,bT,U,bU,bV,bW,bX,bY int32
var bZ,b0,V,b1,W,f,b2,b3,b4,b5,X,b6,Y,b7,b8,b9 int32
var ca,Z,aa,cb,ab,cc,cd,ce,cf,cg,ch,ci,ac,cj,ad,g int32
var ck,cl,cm,cn,ae,co,af,cp,cq,cr,cs,ag,ah,ct,ai,cu int32
var cv,cw,cx,cy,cz,cA,aj,cB,ak,h,cC,cD,cE,cF,al,cG int32
var am,cH,cI,cJ,cK,an,ao,cL,ap,cM,cN,cO,cP,cQ,cR,cS int32
var aq,cT,ar,i,cU,cV,cW,cX,as,cY,at,cZ,c0,c1,c2,au int32
var av,c3,aw,c4,c5,c6,c7,c8,c9,da,ax,db,ay,j,dc,dd int32
var de,df,az,dg,aA,dh,di,dj,dk,aB,dl,dm,dn,do,c,dp int32
var dq,k,dr,ds,dt,du,dv,aC,dw,l,dx,dy,dz,dA,dB,aD int32
var dC,n,dD,dE,dF,dG,dH,aE,dI,o,dJ,dK,dL,dM,dN,aF int32
var dO,p,dP,dQ,dR,dS,dT,aG,dU,q,dV,dW,dX,dY,dZ,aH int32
var d0,r,d1,d2,d3,d4,d5,aI,d6,s,d7,d8,d9,ea,eb,aJ int32
var ec,t,ed,ee,ef,eg,eh,aK,ei,u,ej,ek,el,em,en,aL int32
var eo,v,ep,eq,er,es,et,aM,eu,w,ev,ew,ex,ey,ez,aN int32
var eA,x,eB,eC,eD,eE,eF,aO,eG,y,eH,eI,eJ,eK,eL,aP int32
var eM,z,eN,eO,eP,eQ,eR,aQ,eS,A,eT,eU,eV,eW,eX,aR int32
var eY,B,eZ,e0,e1,e2,e3,aS,aT,e4,C,e5,e6,e7,e8,e9 int32
var aU,fa,D,fb,fc,fd,fe,ff,aV,fg,fh,fi,fj,fk,aW int32
var aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc int64
var bd,be,bf int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ds,dy,dE,dK,dQ,dW,d2,d8,ee,ek,eq,ew,eC,eI,eO,eU
_,_,_=e0,e6,fc
bg=m.G0
bh=m.G4
if bg-bh<65536{goto u
}
bi=m.G0
b=bi-992
m.G0=b
E= *(*int32)(unsafe.Add(a,_consts[0]))
bj= *(*int32)(unsafe.Add(a,_consts[1]))
F= *_i32(a,uint32(bj)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=2048
bk= *(*int32)(unsafe.Add(a,_consts[2]))
bl=m.T0[bk].(func(*base.Module,int32,int32,int32)int32)(m,9321685,20,1)
a=m.M
bm=m.ExcPending
if bm!=0{goto a
}
bn=Fn11626(m,E,bl,b+616,2049,0)
a=m.M
bo=m.ExcPending
if bo!=0{goto a
}
bp= *(*int32)(unsafe.Add(a,_consts[1]))
bq= *_i32(a,uint32(bp)+336)
G=2
br=int32(*_u8(a,uint32(E)))
H=0
d=Fn11708(m,bn+20,bq,G,base.B2i32(br!=G),H,H)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
bt= *(*int32)(unsafe.Add(a,_consts[1]))
bu= *_i32(a,uint32(bt)+340)
*_i32(a,uint32(d)+40)=F
*_i32(a,uint32(d)+32)=bu
bv= *_i32(a,uint32(F)+4)
if bv&64!=0{goto v
}
I=262
w: *_i32(a,uint32(d)+48)=I
bw= *(*int32)(unsafe.Add(a,_consts[2]))
J=m.T0[bw].(func(*base.Module,int32,int32,int32)int32)(m,9083615,37,1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by= *(*int32)(unsafe.Add(a,_consts[1]))
bz= *_i32(a,uint32(by)+112)
*_i32(a,uint32(d)+64)=J
*_i32(a,uint32(d)+56)=bz
bA= *_i32(a,uint32(J)+4)
if bA&64!=0{goto x
}
K=262
y: *_i32(a,uint32(d)+72)=K
L= *(*int32)(unsafe.Add(a,_consts[0]))
bB= *(*int32)(unsafe.Add(a,_consts[1]))
N= *_i32(a,uint32(bB)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=1000
bC= *(*int32)(unsafe.Add(a,_consts[2]))
bD=m.T0[bC].(func(*base.Module,int32,int32,int32)int32)(m,9215581,22,1)
a=m.M
bE=m.ExcPending
if bE!=0{goto a
}
bF=Fn11626(m,L,bD,b+616,2049,0)
a=m.M
bG=m.ExcPending
if bG!=0{goto a
}
bH= *(*int32)(unsafe.Add(a,_consts[1]))
bI= *_i32(a,uint32(bH)+336)
O=2
bJ=int32(*_u8(a,uint32(L)))
P=0
e=Fn11708(m,bF+20,bI,O,base.B2i32(bJ!=O),P,P)
a=m.M
bK=m.ExcPending
if bK!=0{goto a
}
bL= *(*int32)(unsafe.Add(a,_consts[1]))
bM= *_i32(a,uint32(bL)+340)
*_i32(a,uint32(e)+40)=N
*_i32(a,uint32(e)+32)=bM
bN= *_i32(a,uint32(N)+4)
if bN&64!=0{goto z
}
Q=262
A: *_i32(a,uint32(e)+48)=Q
bO= *(*int32)(unsafe.Add(a,_consts[2]))
R=m.T0[bO].(func(*base.Module,int32,int32,int32)int32)(m,9083203,39,1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ= *(*int32)(unsafe.Add(a,_consts[1]))
bR= *_i32(a,uint32(bQ)+112)
*_i32(a,uint32(e)+64)=R
*_i32(a,uint32(e)+56)=bR
bS= *_i32(a,uint32(R)+4)
if bS&64!=0{goto B
}
S=262
C: *_i32(a,uint32(e)+72)=S
T= *(*int32)(unsafe.Add(a,_consts[0]))
bT= *(*int32)(unsafe.Add(a,_consts[1]))
U= *_i32(a,uint32(bT)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=1
bU= *(*int32)(unsafe.Add(a,_consts[2]))
bV=m.T0[bU].(func(*base.Module,int32,int32,int32)int32)(m,9169672,20,1)
a=m.M
bW=m.ExcPending
if bW!=0{goto a
}
bX=Fn11626(m,T,bV,b+616,2049,0)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
bZ= *(*int32)(unsafe.Add(a,_consts[1]))
b0= *_i32(a,uint32(bZ)+336)
V=2
b1=int32(*_u8(a,uint32(T)))
W=0
f=Fn11708(m,bX+20,b0,V,base.B2i32(b1!=V),W,W)
a=m.M
b2=m.ExcPending
if b2!=0{goto a
}
b3= *(*int32)(unsafe.Add(a,_consts[1]))
b4= *_i32(a,uint32(b3)+340)
*_i32(a,uint32(f)+40)=U
*_i32(a,uint32(f)+32)=b4
b5= *_i32(a,uint32(U)+4)
if b5&64!=0{goto D
}
X=262
E: *_i32(a,uint32(f)+48)=X
b6= *(*int32)(unsafe.Add(a,_consts[2]))
Y=m.T0[b6].(func(*base.Module,int32,int32,int32)int32)(m,9082784,37,1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8= *(*int32)(unsafe.Add(a,_consts[1]))
b9= *_i32(a,uint32(b8)+112)
*_i32(a,uint32(f)+64)=Y
*_i32(a,uint32(f)+56)=b9
ca= *_i32(a,uint32(Y)+4)
if ca&64!=0{goto F
}
Z=262
G: *_i32(a,uint32(f)+72)=Z
aa= *(*int32)(unsafe.Add(a,_consts[0]))
cb= *(*int32)(unsafe.Add(a,_consts[1]))
ab= *_i32(a,uint32(cb)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=2
cc= *(*int32)(unsafe.Add(a,_consts[2]))
cd=m.T0[cc].(func(*base.Module,int32,int32,int32)int32)(m,9291635,21,1)
a=m.M
ce=m.ExcPending
if ce!=0{goto a
}
cf=Fn11626(m,aa,cd,b+616,2049,0)
a=m.M
cg=m.ExcPending
if cg!=0{goto a
}
ch= *(*int32)(unsafe.Add(a,_consts[1]))
ci= *_i32(a,uint32(ch)+336)
ac=2
cj=int32(*_u8(a,uint32(aa)))
ad=0
g=Fn11708(m,cf+20,ci,ac,base.B2i32(cj!=ac),ad,ad)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
cl= *(*int32)(unsafe.Add(a,_consts[1]))
cm= *_i32(a,uint32(cl)+340)
*_i32(a,uint32(g)+40)=ab
*_i32(a,uint32(g)+32)=cm
cn= *_i32(a,uint32(ab)+4)
if cn&64!=0{goto H
}
ae=262
I: *_i32(a,uint32(g)+48)=ae
co= *(*int32)(unsafe.Add(a,_consts[2]))
af=m.T0[co].(func(*base.Module,int32,int32,int32)int32)(m,9083417,38,1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq= *(*int32)(unsafe.Add(a,_consts[1]))
cr= *_i32(a,uint32(cq)+112)
*_i32(a,uint32(g)+64)=af
*_i32(a,uint32(g)+56)=cr
cs= *_i32(a,uint32(af)+4)
if cs&64!=0{goto J
}
ag=262
K: *_i32(a,uint32(g)+72)=ag
ah= *(*int32)(unsafe.Add(a,_consts[0]))
ct= *(*int32)(unsafe.Add(a,_consts[1]))
ai= *_i32(a,uint32(ct)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=4
cu= *(*int32)(unsafe.Add(a,_consts[2]))
cv=m.T0[cu].(func(*base.Module,int32,int32,int32)int32)(m,9292718,18,1)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
cx=Fn11626(m,ah,cv,b+616,2049,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
cz= *(*int32)(unsafe.Add(a,_consts[1]))
cA= *_i32(a,uint32(cz)+336)
aj=2
cB=int32(*_u8(a,uint32(ah)))
ak=0
h=Fn11708(m,cx+20,cA,aj,base.B2i32(cB!=aj),ak,ak)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
cD= *(*int32)(unsafe.Add(a,_consts[1]))
cE= *_i32(a,uint32(cD)+340)
*_i32(a,uint32(h)+40)=ai
*_i32(a,uint32(h)+32)=cE
cF= *_i32(a,uint32(ai)+4)
if cF&64!=0{goto L
}
al=262
M: *_i32(a,uint32(h)+48)=al
cG= *(*int32)(unsafe.Add(a,_consts[2]))
am=m.T0[cG].(func(*base.Module,int32,int32,int32)int32)(m,9083456,35,1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI= *(*int32)(unsafe.Add(a,_consts[1]))
cJ= *_i32(a,uint32(cI)+112)
*_i32(a,uint32(h)+64)=am
*_i32(a,uint32(h)+56)=cJ
cK= *_i32(a,uint32(am)+4)
if cK&64!=0{goto N
}
an=262
O: *_i32(a,uint32(h)+72)=an
ao= *(*int32)(unsafe.Add(a,_consts[0]))
cL= *(*int32)(unsafe.Add(a,_consts[1]))
ap= *_i32(a,uint32(cL)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=1001
cM= *(*int32)(unsafe.Add(a,_consts[2]))
cN=m.T0[cM].(func(*base.Module,int32,int32,int32)int32)(m,9188769,30,1)
a=m.M
cO=m.ExcPending
if cO!=0{goto a
}
cP=Fn11626(m,ao,cN,b+616,2049,0)
a=m.M
cQ=m.ExcPending
if cQ!=0{goto a
}
cR= *(*int32)(unsafe.Add(a,_consts[1]))
cS= *_i32(a,uint32(cR)+336)
aq=2
cT=int32(*_u8(a,uint32(ao)))
ar=0
i=Fn11708(m,cP+20,cS,aq,base.B2i32(cT!=aq),ar,ar)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
cV= *(*int32)(unsafe.Add(a,_consts[1]))
cW= *_i32(a,uint32(cV)+340)
*_i32(a,uint32(i)+40)=ap
*_i32(a,uint32(i)+32)=cW
cX= *_i32(a,uint32(ap)+4)
if cX&64!=0{goto P
}
as=262
Q: *_i32(a,uint32(i)+48)=as
cY= *(*int32)(unsafe.Add(a,_consts[2]))
at=m.T0[cY].(func(*base.Module,int32,int32,int32)int32)(m,9082992,47,1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0= *(*int32)(unsafe.Add(a,_consts[1]))
c1= *_i32(a,uint32(c0)+112)
*_i32(a,uint32(i)+64)=at
*_i32(a,uint32(i)+56)=c1
c2= *_i32(a,uint32(at)+4)
if c2&64!=0{goto R
}
au=262
S: *_i32(a,uint32(i)+72)=au
av= *(*int32)(unsafe.Add(a,_consts[0]))
c3= *(*int32)(unsafe.Add(a,_consts[1]))
aw= *_i32(a,uint32(c3)+376)
*_i32(a,uint32(b)+624)=4
*_i64(a,uint32(b)+616)=1002
c4= *(*int32)(unsafe.Add(a,_consts[2]))
c5=m.T0[c4].(func(*base.Module,int32,int32,int32)int32)(m,9221118,33,1)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=Fn11626(m,av,c5,b+616,2049,0)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
c9= *(*int32)(unsafe.Add(a,_consts[1]))
da= *_i32(a,uint32(c9)+336)
ax=2
db=int32(*_u8(a,uint32(av)))
ay=0
j=Fn11708(m,c7+20,da,ax,base.B2i32(db!=ax),ay,ay)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
dd= *(*int32)(unsafe.Add(a,_consts[1]))
de= *_i32(a,uint32(dd)+340)
*_i32(a,uint32(j)+40)=aw
*_i32(a,uint32(j)+32)=de
df= *_i32(a,uint32(aw)+4)
if df&64!=0{goto T
}
az=262
U: *_i32(a,uint32(j)+48)=az
dg= *(*int32)(unsafe.Add(a,_consts[2]))
aA=m.T0[dg].(func(*base.Module,int32,int32,int32)int32)(m,9083288,50,1)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di= *(*int32)(unsafe.Add(a,_consts[1]))
dj= *_i32(a,uint32(di)+112)
*_i32(a,uint32(j)+64)=aA
*_i32(a,uint32(j)+56)=dj
dk= *_i32(a,uint32(aA)+4)
if dk&64!=0{goto V
}
aB=262
W: *_i32(a,uint32(j)+72)=aB
dl= *(*int32)(unsafe.Add(a,_consts[0]))
base.MemoryFill(m,b+616,int32(0),int32(376))
dm= *(*int32)(unsafe.Add(a,_consts[2]))
dn=m.T0[dm].(func(*base.Module,int32,int32,int32)int32)(m,8890050,10,1)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(b)+976)=23286544
*_i32(a,uint32(b)+896)=23768808
*_i32(a,uint32(b)+620)=dn
c=Fn11597(m,b+616,dl,536879104)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i32(a,uint32(b)+608)=4
*_i64(a,uint32(b)+600)=2048
dq= *(*int32)(unsafe.Add(a,_consts[2]))
k=m.T0[dq].(func(*base.Module,int32,int32,int32)int32)(m,9321714,13,1)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
aX=68719476736
*_i64(a,uint32(b)+152)=aX
*_i64(a,uint32(b)+592)=aX
ds=Fn11625(m,c,k,b+600,1,0,b+152)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=int32(*_u8(a,uint32(k)+4))
if du&64!=0{goto b
}
dv= *_i32(a,uint32(k))
aC=dv-1
*_i32(a,uint32(k))=aC
if aC!=0{goto b
}
Fn38023(m,k)
a=m.M
b: *_i32(a,uint32(b)+584)=4
*_i64(a,uint32(b)+576)=1
dw= *(*int32)(unsafe.Add(a,_consts[2]))
l=m.T0[dw].(func(*base.Module,int32,int32,int32)int32)(m,9169727,13,1)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
aY=68719476736
*_i64(a,uint32(b)+144)=aY
*_i64(a,uint32(b)+568)=aY
dy=Fn11625(m,c,l,b+576,1,0,b+144)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=int32(*_u8(a,uint32(l)+4))
if dA&64!=0{goto c
}
dB= *_i32(a,uint32(l))
aD=dB-1
*_i32(a,uint32(l))=aD
if aD!=0{goto c
}
Fn38023(m,l)
a=m.M
c: *_i32(a,uint32(b)+560)=4
*_i64(a,uint32(b)+552)=2
dC= *(*int32)(unsafe.Add(a,_consts[2]))
n=m.T0[dC].(func(*base.Module,int32,int32,int32)int32)(m,9291665,14,1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
aZ=68719476736
*_i64(a,uint32(b)+136)=aZ
*_i64(a,uint32(b)+544)=aZ
dE=Fn11625(m,c,n,b+552,1,0,b+136)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=int32(*_u8(a,uint32(n)+4))
if dG&64!=0{goto d
}
dH= *_i32(a,uint32(n))
aE=dH-1
*_i32(a,uint32(n))=aE
if aE!=0{goto d
}
Fn38023(m,n)
a=m.M
d: *_i32(a,uint32(b)+536)=4
*_i64(a,uint32(b)+528)=4
dI= *(*int32)(unsafe.Add(a,_consts[2]))
o=m.T0[dI].(func(*base.Module,int32,int32,int32)int32)(m,9292770,11,1)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
a0=68719476736
*_i64(a,uint32(b)+128)=a0
*_i64(a,uint32(b)+520)=a0
dK=Fn11625(m,c,o,b+528,1,0,b+128)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=int32(*_u8(a,uint32(o)+4))
if dM&64!=0{goto e
}
dN= *_i32(a,uint32(o))
aF=dN-1
*_i32(a,uint32(o))=aF
if aF!=0{goto e
}
Fn38023(m,o)
a=m.M
e: *_i32(a,uint32(b)+512)=4
*_i64(a,uint32(b)+504)=1000
dO= *(*int32)(unsafe.Add(a,_consts[2]))
p=m.T0[dO].(func(*base.Module,int32,int32,int32)int32)(m,9215588,15,1)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
a1=68719476736
*_i64(a,uint32(b)+120)=a1
*_i64(a,uint32(b)+496)=a1
dQ=Fn11625(m,c,p,b+504,1,0,b+120)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=int32(*_u8(a,uint32(p)+4))
if dS&64!=0{goto f
}
dT= *_i32(a,uint32(p))
aG=dT-1
*_i32(a,uint32(p))=aG
if aG!=0{goto f
}
Fn38023(m,p)
a=m.M
f: *_i32(a,uint32(b)+488)=4
*_i64(a,uint32(b)+480)=1001
dU= *(*int32)(unsafe.Add(a,_consts[2]))
q=m.T0[dU].(func(*base.Module,int32,int32,int32)int32)(m,9188776,23,1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
a2=68719476736
*_i64(a,uint32(b)+112)=a2
*_i64(a,uint32(b)+472)=a2
dW=Fn11625(m,c,q,b+480,1,0,b+112)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=int32(*_u8(a,uint32(q)+4))
if dY&64!=0{goto g
}
dZ= *_i32(a,uint32(q))
aH=dZ-1
*_i32(a,uint32(q))=aH
if aH!=0{goto g
}
Fn38023(m,q)
a=m.M
g: *_i32(a,uint32(b)+464)=4
*_i64(a,uint32(b)+456)=1002
d0= *(*int32)(unsafe.Add(a,_consts[2]))
r=m.T0[d0].(func(*base.Module,int32,int32,int32)int32)(m,9221125,26,1)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
a3=68719476736
*_i64(a,uint32(b)+104)=a3
*_i64(a,uint32(b)+448)=a3
d2=Fn11625(m,c,r,b+456,1,0,b+104)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=int32(*_u8(a,uint32(r)+4))
if d4&64!=0{goto h
}
d5= *_i32(a,uint32(r))
aI=d5-1
*_i32(a,uint32(r))=aI
if aI!=0{goto h
}
Fn38023(m,r)
a=m.M
h: *_i32(a,uint32(b)+440)=4
*_i64(a,uint32(b)+432)=1003
d6= *(*int32)(unsafe.Add(a,_consts[2]))
s=m.T0[d6].(func(*base.Module,int32,int32,int32)int32)(m,9188749,19,1)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
a4=68719476736
*_i64(a,uint32(b)+96)=a4
*_i64(a,uint32(b)+424)=a4
d8=Fn11625(m,c,s,b+432,1,0,b+96)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=int32(*_u8(a,uint32(s)+4))
if ea&64!=0{goto i
}
eb= *_i32(a,uint32(s))
aJ=eb-1
*_i32(a,uint32(s))=aJ
if aJ!=0{goto i
}
Fn38023(m,s)
a=m.M
i: *_i32(a,uint32(b)+416)=4
*_i64(a,uint32(b)+408)=1004
ec= *(*int32)(unsafe.Add(a,_consts[2]))
t=m.T0[ec].(func(*base.Module,int32,int32,int32)int32)(m,9188800,22,1)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
a5=68719476736
*_i64(a,uint32(b)+88)=a5
*_i64(a,uint32(b)+400)=a5
ee=Fn11625(m,c,t,b+408,1,0,b+88)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=int32(*_u8(a,uint32(t)+4))
if eg&64!=0{goto j
}
eh= *_i32(a,uint32(t))
aK=eh-1
*_i32(a,uint32(t))=aK
if aK!=0{goto j
}
Fn38023(m,t)
a=m.M
j: *_i32(a,uint32(b)+392)=4
*_i64(a,uint32(b)+384)=1005
ei= *(*int32)(unsafe.Add(a,_consts[2]))
u=m.T0[ei].(func(*base.Module,int32,int32,int32)int32)(m,9306878,21,1)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
a6=68719476736
*_i64(a,uint32(b)+80)=a6
*_i64(a,uint32(b)+376)=a6
ek=Fn11625(m,c,u,b+384,1,0,b+80)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em=int32(*_u8(a,uint32(u)+4))
if em&64!=0{goto k
}
en= *_i32(a,uint32(u))
aL=en-1
*_i32(a,uint32(u))=aL
if aL!=0{goto k
}
Fn38023(m,u)
a=m.M
k: *_i32(a,uint32(b)+368)=4
*_i64(a,uint32(b)+360)=0
eo= *(*int32)(unsafe.Add(a,_consts[2]))
v=m.T0[eo].(func(*base.Module,int32,int32,int32)int32)(m,9316598,25,1)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
a7=68719476736
*_i64(a,uint32(b)+72)=a7
*_i64(a,uint32(b)+352)=a7
eq=Fn11625(m,c,v,b+360,1,0,b+72)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=int32(*_u8(a,uint32(v)+4))
if es&64!=0{goto l
}
et= *_i32(a,uint32(v))
aM=et-1
*_i32(a,uint32(v))=aM
if aM!=0{goto l
}
Fn38023(m,v)
a=m.M
l: *_i32(a,uint32(b)+344)=4
*_i64(a,uint32(b)+336)=1
eu= *(*int32)(unsafe.Add(a,_consts[2]))
w=m.T0[eu].(func(*base.Module,int32,int32,int32)int32)(m,9292604,26,1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
a8=68719476736
*_i64(a,uint32(b)+64)=a8
*_i64(a,uint32(b)+328)=a8
ew=Fn11625(m,c,w,b+336,1,0,b- -64)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=int32(*_u8(a,uint32(w)+4))
if ey&64!=0{goto m
}
ez= *_i32(a,uint32(w))
aN=ez-1
*_i32(a,uint32(w))=aN
if aN!=0{goto m
}
Fn38023(m,w)
a=m.M
m: *_i32(a,uint32(b)+320)=4
*_i64(a,uint32(b)+312)=2
eA= *(*int32)(unsafe.Add(a,_consts[2]))
x=m.T0[eA].(func(*base.Module,int32,int32,int32)int32)(m,9289356,26,1)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
a9=68719476736
*_i64(a,uint32(b)+56)=a9
*_i64(a,uint32(b)+304)=a9
eC=Fn11625(m,c,x,b+312,1,0,b+56)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=int32(*_u8(a,uint32(x)+4))
if eE&64!=0{goto n
}
eF= *_i32(a,uint32(x))
aO=eF-1
*_i32(a,uint32(x))=aO
if aO!=0{goto n
}
Fn38023(m,x)
a=m.M
n: *_i32(a,uint32(b)+296)=4
*_i64(a,uint32(b)+288)=0
eG= *(*int32)(unsafe.Add(a,_consts[2]))
y=m.T0[eG].(func(*base.Module,int32,int32,int32)int32)(m,9317028,21,1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
ba=68719476736
*_i64(a,uint32(b)+48)=ba
*_i64(a,uint32(b)+280)=ba
eI=Fn11625(m,c,y,b+288,1,0,b+48)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK=int32(*_u8(a,uint32(y)+4))
if eK&64!=0{goto o
}
eL= *_i32(a,uint32(y))
aP=eL-1
*_i32(a,uint32(y))=aP
if aP!=0{goto o
}
Fn38023(m,y)
a=m.M
o: *_i32(a,uint32(b)+272)=4
*_i64(a,uint32(b)+264)=1
eM= *(*int32)(unsafe.Add(a,_consts[2]))
z=m.T0[eM].(func(*base.Module,int32,int32,int32)int32)(m,9249577,20,1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
bb=68719476736
*_i64(a,uint32(b)+40)=bb
*_i64(a,uint32(b)+256)=bb
eO=Fn11625(m,c,z,b+264,1,0,b+40)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=int32(*_u8(a,uint32(z)+4))
if eQ&64!=0{goto p
}
eR= *_i32(a,uint32(z))
aQ=eR-1
*_i32(a,uint32(z))=aQ
if aQ!=0{goto p
}
Fn38023(m,z)
a=m.M
p: *_i32(a,uint32(b)+248)=4
*_i64(a,uint32(b)+240)=2
eS= *(*int32)(unsafe.Add(a,_consts[2]))
A=m.T0[eS].(func(*base.Module,int32,int32,int32)int32)(m,9251937,31,1)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
bc=68719476736
*_i64(a,uint32(b)+32)=bc
*_i64(a,uint32(b)+232)=bc
eU=Fn11625(m,c,A,b+240,1,0,b+32)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=int32(*_u8(a,uint32(A)+4))
if eW&64!=0{goto q
}
eX= *_i32(a,uint32(A))
aR=eX-1
*_i32(a,uint32(A))=aR
if aR!=0{goto q
}
Fn38023(m,A)
a=m.M
q: *_i32(a,uint32(b)+224)=4
*_i64(a,uint32(b)+216)=0
eY= *(*int32)(unsafe.Add(a,_consts[2]))
B=m.T0[eY].(func(*base.Module,int32,int32,int32)int32)(m,9267225,2,1)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
bd=68719476736
*_i64(a,uint32(b)+24)=bd
*_i64(a,uint32(b)+208)=bd
e0=Fn11625(m,c,B,b+216,1,0,b+24)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2=int32(*_u8(a,uint32(B)+4))
if e2&64!=0{goto r
}
e3= *_i32(a,uint32(B))
aS=e3-1
*_i32(a,uint32(B))=aS
if aS!=0{goto r
}
Fn38023(m,B)
a=m.M
r:aT=4
*_i32(a,uint32(b)+200)=aT
*_i64(a,uint32(b)+192)=1
e4= *(*int32)(unsafe.Add(a,_consts[2]))
C=m.T0[e4].(func(*base.Module,int32,int32,int32)int32)(m,9168753,aT,1)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
be=68719476736
*_i64(a,uint32(b)+16)=be
*_i64(a,uint32(b)+184)=be
e6=Fn11625(m,c,C,b+192,1,0,b+16)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8=int32(*_u8(a,uint32(C)+4))
if e8&64!=0{goto s
}
e9= *_i32(a,uint32(C))
aU=e9-1
*_i32(a,uint32(C))=aU
if aU!=0{goto s
}
Fn38023(m,C)
a=m.M
s: *_i32(a,uint32(b)+176)=4
*_i64(a,uint32(b)+168)=2
fa= *(*int32)(unsafe.Add(a,_consts[2]))
D=m.T0[fa].(func(*base.Module,int32,int32,int32)int32)(m,9295554,6,1)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
bf=68719476736
*_i64(a,uint32(b)+8)=bf
*_i64(a,uint32(b)+160)=bf
fc=Fn11625(m,c,D,b+168,1,0,b+8)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=int32(*_u8(a,uint32(D)+4))
if fe&64!=0{goto t
}
ff= *_i32(a,uint32(D))
aV=ff-1
*_i32(a,uint32(D))=aV
if aV!=0{goto t
}
Fn38023(m,D)
a=m.M
t: *_i32(a,uint32(c)+292)=3975
*(*int32)(unsafe.Add(a,_consts[3]))=c
fg=Fn5337(m,23287072)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
if fg!= -1{goto X
}
aW= -1
Y:m.G0=b+992
return aW
u:base.Wasm_trap_unreachable()
for{}
a:return 0
v:I=6
goto w
x:K=6
goto y
z:Q=6
goto A
B:S=6
goto C
D:X=6
goto E
F:Z=6
goto G
H:ae=6
goto I
J:ag=6
goto K
L:al=6
goto M
N:an=6
goto O
P:as=6
goto Q
R:au=6
goto S
T:az=6
goto U
V:aB=6
goto W
X:fi= *(*int32)(unsafe.Add(a,_consts[3]))
fj=Fn5339(m,23287072,fi)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
aW=fj
goto Y
}
func Fn7759(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var j,k,l,b,n,o,p,e,c,q,f,g,r,s,t,h int32
var d,u,i,v,w,x,y,z,A,B,C,D,E,F,G,H int32
var I,J,K,L,N,O,P,Q,R,S,T,U,V,W,X,Y int32
var Z,aa,ab,ac,ad,ae,af,ag,ah,ai,aj,ak,al,am,an,ao int32
var ap,aq,ar,as,at,au,av,aw,ax,ay,az,aA,aB,aC,aD,aE int32
var aF,aG,aH,aI,aJ,aK,aL,aM,aN,aO,aP,aQ,aR,aS,aT,aU int32
var aV,aW,aX,aY,aZ,a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba int32
var bb,bc,bd,be,bf,bg,bh,bi,bj,bk,bl,bm,bn,bo,bp,bq int32
var br,bs,bt,bu,bv,bw,bx,by,bz,bA,bB,bC,bD,bE,bF,bG int32
var bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,bR,bS,bT,bU,bV,bW int32
var bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc int32
var cd,ce,cf,cg,ch,ci,cj,ck,cl,cm,cn,co,cp,cq,cr,cs int32
var ct,cu,cv,cw,cx,cy,cz,cA,cB,cC,cD,cE,cF,cG,cH,cI int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY int32
var cZ,c0,c1,c2,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt,du int32
var dv,dw,dx,dy,dz,dA,dB,dC,dD,dE,dF,dG,dH,dI,dJ,dK int32
var dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY,dZ,d0 int32
var d1,d2,d3,d4,d5,d6,d7,d8,d9,ea,eb,ec,ed,ee,ef,eg int32
var eh,ei,ej,ek,el,em,en,eo,ep,eq,er,es,et,eu,ev,ew int32
var ex,ey,ez,eA,eB,eC,eD,eE,eF,eG,eH,eI,eJ,eK,eL,eM int32
var eN,eO,eP,eQ,eR,eS,eT,eU,eV,eW,eX,eY,eZ,e0,e1,e2 int32
var e3,e4,e5,e6,e7,e8,e9,fa,fb,fc,fd,fe,ff,fg,fh,fi int32
var fj,fk,fl,fm,fn,fo,fp,fq,fr,fs,ft,fu,fv,fw,fx,fy int32
var fz,fA,fB,fC,fD,fE,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO int32
var fP,fQ,fR,fS,fT,fU,fV,fW,fX,fY,fZ,f0,f1,f2,f3,f4 int32
var f5,f6,f7,f8,f9,ga,gb,gc,gd,ge,gf,gg,gh,gi,gj,gk int32
var gl,gm,gn,gp,gq,gr,gs,gt,gu,gv,gw,gx,gy,gz,gA,gB int32
var gC,gD,gE,gF,gG,gH,gI,gJ,gK int32
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=v,x,z,B,D,F,H,J,L,O,Q,S,U,W,Y,aa
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ac,ae,ag,ai,ak,am,ao,aq,as,au,aw,ay,aA,aC,aE,aG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aI,aK,aM,aO,aQ,aS,aU,aW,aY,a0,a2,a4,a6,a8,ba,bc
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=be,bg,bi,bk,bm,bo,bq,bs,bu,bw,by,bA,bC,bE,bG,bI
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=bK,bM,bO,bQ,bS,bU,bW,bY,b0,b2,b4,b6,b8,ca,cc,ce
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cg,ci,ck,cm,co,cq,cs,cu,cw,cy,cA,cC,cE,cG,cI,cK
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cM,cO,cQ,cS,cU,cW,cY,c0,c2,c4,c6,c8,da,dc,de,dg
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=di,dk,dm,do,dq,ds,du,dw,dy,dA,dC,dE,dG,dI,dK,dM
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=dO,dQ,dS,dU,dW,dY,d0,d2,d4,d6,d8,ea,ec,ee,eg,ei
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ek,em,eo,eq,es,eu,ew,ey,eA,eC,eE,eG,eI,eK,eM,eO
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=eQ,eS,eU,eW,eY,e0,e2,e4,e6,e8,fa,fc,fe,fg,fi,fk
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fm,fo,fq,fs,fu,fw,fy,fA,fC,fE,fG,fI,fK,fM,fO,fQ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=fS,fU,fW,fY,f0,f2,f4,f6,f8,ga,gc,ge,gg,gi,gk,gm
_,_,_,_,_,_,_,_,_,_,_=gp,gr,gt,gv,gx,gz,gB,gD,gF,gH,gJ
j=m.G0
k=m.G4
if j-k<65536{goto b
}
l=m.G0
b=l-384
m.G0=b
base.MemoryFill(m,b+8,int32(0),int32(376))
n= *(*int32)(unsafe.Add(a,_consts[2]))
o=m.T0[n].(func(*base.Module,int32,int32,int32)int32)(m,8512686,6,1)
a=m.M
p=m.ExcPending
if p!=0{goto a
}
e=0
*_i32(a,uint32(b)+368)=e
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=o
c=Fn11597(m,b+8,e,536879136)
a=m.M
q=m.ExcPending
if q!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[4]))=c
*_i32(a,uint32(c)+292)=5857
f=27998316
*_i32(a,uint32(c)+280)=f
base.MemoryCopy(m,f,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[5]))=5858
*(*int32)(unsafe.Add(a,_consts[6]))=5859
*(*int32)(unsafe.Add(a,_consts[7]))=32
*(*int32)(unsafe.Add(a,_consts[8]))=207
*(*int32)(unsafe.Add(a,_consts[9]))=5860
g=0
*(*int32)(unsafe.Add(a,_consts[10]))=g
base.MemoryFill(m,b+8,g,int32(376))
r= *(*int32)(unsafe.Add(a,_consts[2]))
s=m.T0[r].(func(*base.Module,int32,int32,int32)int32)(m,8705464,11,1)
a=m.M
t=m.ExcPending
if t!=0{goto a
}
h=0
*_i32(a,uint32(b)+368)=h
*_i32(a,uint32(b)+288)=23768808
*_i32(a,uint32(b)+12)=s
d=Fn11597(m,b+8,h,536879136)
a=m.M
u=m.ExcPending
if u!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[11]))=d
*_i32(a,uint32(d)+292)=5861
i=27998420
*_i32(a,uint32(d)+280)=i
base.MemoryCopy(m,i,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[12]))=5862
*(*int32)(unsafe.Add(a,_consts[13]))=5863
*(*int32)(unsafe.Add(a,_consts[14]))=32
*(*int32)(unsafe.Add(a,_consts[15]))=207
*(*int32)(unsafe.Add(a,_consts[16]))=0
v=Fn11936(m,9174216,7,3,1,l1)
a=m.M
w=m.ExcPending
if w!=0{goto a
}
x=Fn11936(m,9195305,7,1,1,l1)
a=m.M
y=m.ExcPending
if y!=0{goto a
}
z=Fn11936(m,9374816,8,2,1,l1)
a=m.M
A=m.ExcPending
if A!=0{goto a
}
B=Fn11936(m,9323034,9,0,1,l1)
a=m.M
C=m.ExcPending
if C!=0{goto a
}
D=Fn11936(m,9255802,11,6,1,l1)
a=m.M
E=m.ExcPending
if E!=0{goto a
}
F=Fn11936(m,9255546,10,5,1,l1)
a=m.M
G=m.ExcPending
if G!=0{goto a
}
H=Fn11936(m,9178164,8,3,1,l1)
a=m.M
I=m.ExcPending
if I!=0{goto a
}
J=Fn11936(m,9195833,14,7,1,l1)
a=m.M
K=m.ExcPending
if K!=0{goto a
}
L=Fn11936(m,9254764,8,4,1,l1)
a=m.M
N=m.ExcPending
if N!=0{goto a
}
O=Fn11936(m,9322963,12,8192,1,l1)
a=m.M
P=m.ExcPending
if P!=0{goto a
}
Q=Fn11936(m,9268535,13,16384,1,l1)
a=m.M
R=m.ExcPending
if R!=0{goto a
}
S=Fn11936(m,9325264,7,16,1,l1)
a=m.M
T=m.ExcPending
if T!=0{goto a
}
U=Fn11936(m,9262201,11,2,1,l1)
a=m.M
V=m.ExcPending
if V!=0{goto a
}
W=Fn11936(m,9321478,10,8,1,l1)
a=m.M
X=m.ExcPending
if X!=0{goto a
}
Y=Fn11936(m,9321468,9,32,1,l1)
a=m.M
Z=m.ExcPending
if Z!=0{goto a
}
aa=Fn11936(m,9268184,8,1,1,l1)
a=m.M
ab=m.ExcPending
if ab!=0{goto a
}
ac=Fn11936(m,9290818,13,4,1,l1)
a=m.M
ad=m.ExcPending
if ad!=0{goto a
}
ae=Fn11936(m,9228846,7,128,1,l1)
a=m.M
af=m.ExcPending
if af!=0{goto a
}
ag=Fn11936(m,9284857,7,512,1,l1)
a=m.M
ah=m.ExcPending
if ah!=0{goto a
}
ai=Fn11936(m,9253481,11,2048,1,l1)
a=m.M
aj=m.ExcPending
if aj!=0{goto a
}
ak=Fn11936(m,9290556,12,8192,1,l1)
a=m.M
al=m.ExcPending
if al!=0{goto a
}
am=Fn11936(m,9265139,12,16384,1,l1)
a=m.M
an=m.ExcPending
if an!=0{goto a
}
ao=Fn11936(m,9193543,12,64,1,l1)
a=m.M
ap=m.ExcPending
if ap!=0{goto a
}
aq=Fn11936(m,9295561,8,32768,1,l1)
a=m.M
ar=m.ExcPending
if ar!=0{goto a
}
as=Fn11936(m,9297389,14,65536,1,l1)
a=m.M
at=m.ExcPending
if at!=0{goto a
}
au=Fn11936(m,9322976,16,1073741824,1,l1)
a=m.M
av=m.ExcPending
if av!=0{goto a
}
aw=Fn11936(m,9168618,12,67108864,1,l1)
a=m.M
ax=m.ExcPending
if ax!=0{goto a
}
ay=Fn11936(m,9277506,8,1,1,l1)
a=m.M
az=m.ExcPending
if az!=0{goto a
}
aA=Fn11936(m,9234960,12,2,1,l1)
a=m.M
aB=m.ExcPending
if aB!=0{goto a
}
aC=Fn11936(m,9184624,12,15,1,l1)
a=m.M
aD=m.ExcPending
if aD!=0{goto a
}
aE=Fn11936(m,9289570,12,9,1,l1)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
aG=Fn11936(m,9290805,12,5,1,l1)
a=m.M
aH=m.ExcPending
if aH!=0{goto a
}
aI=Fn11936(m,9232518,9,13,1,l1)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
aK=Fn11936(m,9184286,12,6,1,l1)
a=m.M
aL=m.ExcPending
if aL!=0{goto a
}
aM=Fn11936(m,9298574,12,10,1,l1)
a=m.M
aN=m.ExcPending
if aN!=0{goto a
}
aO=Fn11936(m,9284520,9,7,1,l1)
a=m.M
aP=m.ExcPending
if aP!=0{goto a
}
aQ=Fn11936(m,9284502,9,8,1,l1)
a=m.M
aR=m.ExcPending
if aR!=0{goto a
}
aS=Fn11936(m,9197490,11,19,1,l1)
a=m.M
aT=m.ExcPending
if aT!=0{goto a
}
aU=Fn11936(m,9197478,11,18,1,l1)
a=m.M
aV=m.ExcPending
if aV!=0{goto a
}
aW=Fn11936(m,9242362,11,67,1,l1)
a=m.M
aX=m.ExcPending
if aX!=0{goto a
}
aY=Fn11936(m,9242350,11,66,1,l1)
a=m.M
aZ=m.ExcPending
if aZ!=0{goto a
}
a0=Fn11936(m,9296345,7,3,1,l1)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
a2=Fn11936(m,9226856,8,4,1,l1)
a=m.M
a3=m.ExcPending
if a3!=0{goto a
}
a4=Fn11936(m,9308292,15,25,1,l1)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
a6=Fn11936(m,9174958,16,62,1,l1)
a=m.M
a7=m.ExcPending
if a7!=0{goto a
}
a8=Fn11936(m,9195711,10,2147483647,1,l1)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn11936(m,9248675,9,128,1,l1)
a=m.M
bb=m.ExcPending
if bb!=0{goto a
}
bc=Fn11936(m,9266467,7,36,1,l1)
a=m.M
bd=m.ExcPending
if bd!=0{goto a
}
be=Fn11936(m,9179414,15,49,1,l1)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
bg=Fn11936(m,9242076,10,55,1,l1)
a=m.M
bh=m.ExcPending
if bh!=0{goto a
}
bi=Fn11936(m,9211856,17,48,1,l1)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn11936(m,9261148,12,46,1,l1)
a=m.M
bl=m.ExcPending
if bl!=0{goto a
}
bm=Fn11936(m,9285684,10,-4096,1,l1)
a=m.M
bn=m.ExcPending
if bn!=0{goto a
}
bo=Fn11936(m,9257915,15,0,1,l1)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
bq=Fn11936(m,9296792,14,4,1,l1)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
bs=Fn11936(m,9174943,14,8,1,l1)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
bu=Fn11936(m,9223701,13,12,1,l1)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
bw=Fn11936(m,9183514,18,16,1,l1)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
by=Fn11936(m,9266715,11,20,1,l1)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
bA=Fn11936(m,9290528,12,24,1,l1)
a=m.M
bB=m.ExcPending
if bB!=0{goto a
}
bC=Fn11936(m,9297017,13,28,1,l1)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
bE=Fn11936(m,9274970,13,32,1,l1)
a=m.M
bF=m.ExcPending
if bF!=0{goto a
}
bG=Fn11936(m,9179430,10,36,1,l1)
a=m.M
bH=m.ExcPending
if bH!=0{goto a
}
bI=Fn11936(m,9173809,16,40,1,l1)
a=m.M
bJ=m.ExcPending
if bJ!=0{goto a
}
bK=Fn11936(m,9283725,15,44,1,l1)
a=m.M
bL=m.ExcPending
if bL!=0{goto a
}
bM=Fn11936(m,9188322,23,48,1,l1)
a=m.M
bN=m.ExcPending
if bN!=0{goto a
}
bO=Fn11936(m,9194622,17,52,1,l1)
a=m.M
bP=m.ExcPending
if bP!=0{goto a
}
bQ=Fn11936(m,9253871,13,56,1,l1)
a=m.M
bR=m.ExcPending
if bR!=0{goto a
}
bS=Fn11936(m,9313297,16,60,1,l1)
a=m.M
bT=m.ExcPending
if bT!=0{goto a
}
bU=Fn11936(m,9176094,10,64,1,l1)
a=m.M
bV=m.ExcPending
if bV!=0{goto a
}
bW=Fn11936(m,9244176,14,13,1,l1)
a=m.M
bX=m.ExcPending
if bX!=0{goto a
}
bY=Fn11936(m,9190255,10,7,1,l1)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto a
}
b0=Fn11936(m,9181274,16,18,1,l1)
a=m.M
b1=m.ExcPending
if b1!=0{goto a
}
b2=Fn11936(m,9168606,11,60,1,l1)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
b4=Fn11936(m,9173249,11,1,1,l1)
a=m.M
b5=m.ExcPending
if b5!=0{goto a
}
b6=Fn11936(m,9197460,17,25,1,l1)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
b8=Fn11936(m,9186722,16,9,1,l1)
a=m.M
b9=m.ExcPending
if b9!=0{goto a
}
ca=Fn11936(m,9303271,12,4,1,l1)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn11936(m,9255955,13,5,1,l1)
a=m.M
cd=m.ExcPending
if cd!=0{goto a
}
ce=Fn11936(m,9190243,11,6,1,l1)
a=m.M
cf=m.ExcPending
if cf!=0{goto a
}
cg=Fn11936(m,9319640,15,1,1,l1)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
ci=Fn11936(m,9319510,15,2,1,l1)
a=m.M
cj=m.ExcPending
if cj!=0{goto a
}
ck=Fn11936(m,9236938,16,42,1,l1)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=Fn11936(m,9237010,17,45,1,l1)
a=m.M
cn=m.ExcPending
if cn!=0{goto a
}
co=Fn11936(m,9307698,18,43,1,l1)
a=m.M
cp=m.ExcPending
if cp!=0{goto a
}
cq=Fn11936(m,9307717,20,44,1,l1)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
cs=Fn11936(m,9237052,23,46,1,l1)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
cu=Fn11936(m,9237076,24,47,1,l1)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
cw=Fn11936(m,9285460,15,32,1,l1)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
cy=Fn11936(m,9256092,16,33,1,l1)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
cA=Fn11936(m,9238237,17,34,1,l1)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
cC=Fn11936(m,9184397,23,24,1,l1)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
cE=Fn11936(m,9285476,17,17,1,l1)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
cG=Fn11936(m,9210749,19,18,1,l1)
a=m.M
cH=m.ExcPending
if cH!=0{goto a
}
cI=Fn11936(m,9238255,19,19,1,l1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
cK=Fn11936(m,9169755,11,26,1,l1)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
cM=Fn11936(m,9253556,12,63,1,l1)
a=m.M
cN=m.ExcPending
if cN!=0{goto a
}
cO=Fn11936(m,9188474,13,44,1,l1)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
cQ=Fn11936(m,9223937,12,27,1,l1)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
cS=Fn11936(m,9241440,10,29,1,l1)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
cU=Fn11936(m,9241382,12,60,1,l1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW=Fn11936(m,9283257,12,1,1,l1)
a=m.M
cX=m.ExcPending
if cX!=0{goto a
}
cY=Fn11936(m,9286659,12,8,1,l1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
c0=Fn11936(m,9249750,13,6,1,l1)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
c2=Fn11936(m,9254584,13,48,1,l1)
a=m.M
c3=m.ExcPending
if c3!=0{goto a
}
c4=Fn11936(m,9221429,13,2,1,l1)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=Fn11936(m,9191101,13,21,1,l1)
a=m.M
c7=m.ExcPending
if c7!=0{goto a
}
c8=Fn11936(m,9167243,12,10,1,l1)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
da=Fn11936(m,9182678,13,20,1,l1)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
dc=Fn11936(m,9179109,12,75,1,l1)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=Fn11936(m,9179122,13,43,1,l1)
a=m.M
df=m.ExcPending
if df!=0{goto a
}
dg=Fn11936(m,9229303,14,54,1,l1)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
di=Fn11936(m,9229332,13,31,1,l1)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
dk=Fn11936(m,9263751,13,28,1,l1)
a=m.M
dl=m.ExcPending
if dl!=0{goto a
}
dm=Fn11936(m,9302800,13,41,1,l1)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
do=Fn11936(m,9302827,13,33,1,l1)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
dq=Fn11936(m,9166774,13,59,1,l1)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
ds=Fn11936(m,9321029,13,51,1,l1)
a=m.M
dt=m.ExcPending
if dt!=0{goto a
}
du=Fn11936(m,9297215,13,70,1,l1)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw=Fn11936(m,9215780,12,69,1,l1)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
dy=Fn11936(m,9267544,13,34,1,l1)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=Fn11936(m,9297237,12,64,1,l1)
a=m.M
dB=m.ExcPending
if dB!=0{goto a
}
dC=Fn11936(m,9278780,19,37,1,l1)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
dE=Fn11936(m,9268568,13,46,1,l1)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG=Fn11936(m,9205070,13,52,1,l1)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
dI=Fn11936(m,9166890,16,55,1,l1)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
dK=Fn11936(m,9238282,12,32,1,l1)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
dM=Fn11936(m,9268549,18,6,1,l1)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
dO=Fn11936(m,9277627,13,49,1,l1)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
dQ=Fn11936(m,9253581,12,24,1,l1)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
dS=Fn11936(m,9267467,14,47,1,l1)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
dU=Fn11936(m,9240781,13,65,1,l1)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
dW=Fn11936(m,9238333,16,36,1,l1)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
dY=Fn11936(m,9277652,14,9,1,l1)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
d0=Fn11936(m,9268247,15,57,1,l1)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
d2=Fn11936(m,9236046,19,17,1,l1)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4=Fn11936(m,9287899,15,35,1,l1)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6=Fn11936(m,9296845,17,67,1,l1)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
d8=Fn11936(m,9186376,18,50,1,l1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
ea=Fn11936(m,9184540,22,66,1,l1)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=Fn11936(m,9237690,17,58,1,l1)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
ee=Fn11936(m,9184563,19,5,1,l1)
a=m.M
ef=m.ExcPending
if ef!=0{goto a
}
eg=Fn11936(m,9293108,17,3,1,l1)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=Fn11936(m,9262701,20,4,1,l1)
a=m.M
ej=m.ExcPending
if ej!=0{goto a
}
ek=Fn11936(m,9243026,15,38,1,l1)
a=m.M
el=m.ExcPending
if el!=0{goto a
}
em=Fn11936(m,9277269,18,40,1,l1)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
eo=Fn11936(m,9194781,16,39,1,l1)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=Fn11936(m,9315157,19,13,1,l1)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
es=Fn11936(m,9194798,17,15,1,l1)
a=m.M
et=m.ExcPending
if et!=0{goto a
}
eu=Fn11936(m,9215746,14,42,1,l1)
a=m.M
ev=m.ExcPending
if ev!=0{goto a
}
ew=Fn11936(m,9248701,14,30,1,l1)
a=m.M
ex=m.ExcPending
if ex!=0{goto a
}
ey=Fn11936(m,9248685,15,53,1,l1)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
eA=Fn11936(m,9181711,16,73,1,l1)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
eC=Fn11936(m,9316312,19,14,1,l1)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
eE=Fn11936(m,9243009,16,65536,1,l1)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
eG=Fn11936(m,9277249,19,23,1,l1)
a=m.M
eH=m.ExcPending
if eH!=0{goto a
}
eI=Fn11936(m,9172709,15,7,1,l1)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
eK=Fn11936(m,9207901,18,26,1,l1)
a=m.M
eL=m.ExcPending
if eL!=0{goto a
}
eM=Fn11936(m,9186824,13,19,1,l1)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
eO=Fn11936(m,9238827,10,0,1,l1)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
eQ=Fn11936(m,9374464,12,41,1,l1)
a=m.M
eR=m.ExcPending
if eR!=0{goto a
}
eS=Fn11936(m,9240244,7,6,1,l1)
a=m.M
eT=m.ExcPending
if eT!=0{goto a
}
eU=Fn11936(m,9240144,7,17,1,l1)
a=m.M
eV=m.ExcPending
if eV!=0{goto a
}
eW=Fn11936(m,9291703,11,136,1,l1)
a=m.M
eX=m.ExcPending
if eX!=0{goto a
}
eY=Fn11936(m,9238517,12,1,1,l1)
a=m.M
eZ=m.ExcPending
if eZ!=0{goto a
}
e0=Fn11936(m,9374449,14,58,1,l1)
a=m.M
e1=m.ExcPending
if e1!=0{goto a
}
e2=Fn11936(m,9210769,17,16,1,l1)
a=m.M
e3=m.ExcPending
if e3!=0{goto a
}
e4=Fn11936(m,9289383,10,1,1,l1)
a=m.M
e5=m.ExcPending
if e5!=0{goto a
}
e6=Fn11936(m,9301220,12,2,1,l1)
a=m.M
e7=m.ExcPending
if e7!=0{goto a
}
e8=Fn11936(m,9182346,14,4,1,l1)
a=m.M
e9=m.ExcPending
if e9!=0{goto a
}
fa=Fn11936(m,9317159,11,8,1,l1)
a=m.M
fb=m.ExcPending
if fb!=0{goto a
}
fc=Fn11936(m,9261578,6,16,1,l1)
a=m.M
fd=m.ExcPending
if fd!=0{goto a
}
fe=Fn11936(m,9283112,13,32,1,l1)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
fg=Fn11936(m,9178480,14,1024,1,l1)
a=m.M
fh=m.ExcPending
if fh!=0{goto a
}
fi=Fn11936(m,9242029,16,49,1,l1)
a=m.M
fj=m.ExcPending
if fj!=0{goto a
}
fk=Fn11936(m,9242016,12,50,1,l1)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
fm=Fn11936(m,9193323,17,51,1,l1)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
fo=Fn11936(m,9193309,13,52,1,l1)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=Fn11936(m,9208762,15,66,1,l1)
a=m.M
fr=m.ExcPending
if fr!=0{goto a
}
fs=Fn11936(m,9208750,11,67,1,l1)
a=m.M
ft=m.ExcPending
if ft!=0{goto a
}
fu=Fn11936(m,9207121,10,1,1,l1)
a=m.M
fv=m.ExcPending
if fv!=0{goto a
}
fw=Fn11936(m,9214183,15,2,1,l1)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
fy=Fn11936(m,9317016,11,16,1,l1)
a=m.M
fz=m.ExcPending
if fz!=0{goto a
}
fA=Fn11936(m,9284625,24,51,1,l1)
a=m.M
fB=m.ExcPending
if fB!=0{goto a
}
fC=Fn11936(m,9284587,23,68,1,l1)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
fE=Fn11936(m,9231241,16,27,1,l1)
a=m.M
fF=m.ExcPending
if fF!=0{goto a
}
fG=Fn11936(m,9284611,13,27,1,l1)
a=m.M
fH=m.ExcPending
if fH!=0{goto a
}
fI=Fn11936(m,9269077,12,12,1,l1)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
fK=Fn11936(m,9229672,10,19,1,l1)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
fM=Fn11936(m,9230418,15,10,1,l1)
a=m.M
fN=m.ExcPending
if fN!=0{goto a
}
fO=Fn11936(m,9242408,14,2,1,l1)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ=Fn11936(m,9187689,16,0,1,l1)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
fS=Fn11936(m,9190266,16,1,1,l1)
a=m.M
fT=m.ExcPending
if fT!=0{goto a
}
fU=Fn11936(m,9309488,17,3,1,l1)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
fW=Fn11936(m,9309045,21,4,1,l1)
a=m.M
fX=m.ExcPending
if fX!=0{goto a
}
fY=Fn11936(m,9192561,16,5,1,l1)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
f0=Fn11936(m,9178527,18,10,1,l1)
a=m.M
f1=m.ExcPending
if f1!=0{goto a
}
f2=Fn11936(m,9178508,18,11,1,l1)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
f4=Fn11936(m,9188662,11,103,1,l1)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
f6=Fn11936(m,9310476,7,0,1,l1)
a=m.M
f7=m.ExcPending
if f7!=0{goto a
}
f8=Fn11936(m,9223284,7,1,1,l1)
a=m.M
f9=m.ExcPending
if f9!=0{goto a
}
ga=Fn11936(m,9223405,9,2,1,l1)
a=m.M
gb=m.ExcPending
if gb!=0{goto a
}
gc=Fn11936(m,9215682,12,-1,1,l1)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
ge=Fn11936(m,9301209,10,-2,1,l1)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
gg=Fn11936(m,9249740,9,-3,1,l1)
a=m.M
gh=m.ExcPending
if gh!=0{goto a
}
gi=Fn11936(m,9262867,8,-4,1,l1)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
gk=Fn11936(m,9328352,10,-5,1,l1)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
gm=Fn11936(m,9169834,10,-6,1,l1)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp=Fn11936(m,9296863,12,-7,1,l1)
a=m.M
gq=m.ExcPending
if gq!=0{goto a
}
gr=Fn11936(m,9308270,11,-8,1,l1)
a=m.M
gs=m.ExcPending
if gs!=0{goto a
}
gt=Fn11936(m,9169845,14,-9,1,l1)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
gv=Fn11936(m,9254346,10,-11,1,l1)
a=m.M
gw=m.ExcPending
if gw!=0{goto a
}
gx=Fn11936(m,9177353,12,-12,1,l1)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
gz=Fn11936(m,9207886,14,-100,1,l1)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
gB=Fn11936(m,9317659,12,-101,1,l1)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
gD=Fn11936(m,9317672,15,-102,1,l1)
a=m.M
gE=m.ExcPending
if gE!=0{goto a
}
gF=Fn11936(m,9298308,11,-103,1,l1)
a=m.M
gG=m.ExcPending
if gG!=0{goto a
}
gH=Fn11936(m,9223928,8,-104,1,l1)
a=m.M
gI=m.ExcPending
if gI!=0{goto a
}
gJ=Fn11936(m,9307307,14,-105,1,l1)
a=m.M
gK=m.ExcPending
if gK!=0{goto a
}
m.G0=b+384
return 0
b:base.Wasm_trap_unreachable()
for{}
a:return 0
}
func Fn9667(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var az,aA,aB,b,aC,aD,aE,k,aF,aG,aH,aI,aJ,h,aK,x int32
var aL,aM,aN,aO,y,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ int32
var a0,a1,a2,a3,a4,a5,a6,a7,a8,a9,ba,z,bb,bc,A,bd int32
var be,bf,bg,bh,bi,s,bj,bk,B,bl,bm,C,bn,bo,bp,D int32
var E,n,bq,br,bs,bt,bu,F,o,bv,bw,bx,by,bz,bA,bB int32
var bC,i,bD,bE,bF,bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ int32
var bR,bS,bT,bU,bV,bW,bX,bY,bZ,b0,b1,b2,b3,b4,b5,b6 int32
var b7,b8,b9,ca,cb,cc,G,cd,ce,H,cf,cg,ch,ci,cj,ck int32
var t,cl,cm,I,cn,co,J,cp,cq,cr,K,L,d,cs,ct,cu int32
var cv,cw,cx,cy,cz,cA,cB,cC,N,v,cD,cE,cF,cG,cH,cI int32
var cJ,cK,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,O,cW,cX int32
var cY,cZ,P,c0,e,c1,Q,c2,c3,c4,c5,c6,c7,R,S,l int32
var c8,c9,da,db,dc,dd,de,df,dg,u,dh,f,di,T,dj,dk int32
var dl,dm,dn,do,U,j,dp,V,dq,dr,ds,dt,du,g,dv,W int32
var dw,dx,dy,dz,dA,dB,X,Y,c,dC,dD,dE,dF,dG,dH,dI int32
var dJ,dK,dL,dM,dN,dO,dP,dQ,dR,dS,dT,dU,dV,dW,dX,dY int32
var dZ,d0,d1,d2,d3,d4,d5,d6,Z,d7,d8,p,d9,ea,eb,ec int32
var ed,aa,ab,ac,ee,ef,q,eg,eh,ei,ej,ek,ad,ae,el,em int32
var r,en,eo,ep,eq,er,af,ag,w int32
var ah,ai,aj,ak,al,am,an,ao,ap,aq,ar,as,at,au,av,aw int64
var ax,es,et,eu,ev,ew,ay int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aI,aL,aR,aV,a0,a4,a8,be,bo,bH,bL,bP,bT,bX,b2,b6
_,_,_,_,_,_,_=ca,cg,cq,c4,dl,dt,dy
az=m.G0
aA=m.G4
if az-aA<65536{goto j
}
aB=m.G0
b=aB-720
m.G0=b
base.MemoryFill(m,b+344,int32(0),int32(376))
aC= *(*int32)(unsafe.Add(a,_consts[2]))
aD=m.T0[aC].(func(*base.Module,int32,int32,int32)int32)(m,8676827,22,1)
a=m.M
aE=m.ExcPending
if aE!=0{goto a
}
*_i32(a,uint32(b)+704)=23629136
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=aD
k=Fn11597(m,b+344,0,8224)
a=m.M
aF=m.ExcPending
if aF!=0{goto a
}
ah=283467841536
*_i64(a,uint32(b)+160)=ah
*_i32(a,uint32(b)+336)=1
aG= *(*int32)(unsafe.Add(a,_consts[1]))
aH= *_i32(a,uint32(aG)+128)
*_i64(a,uint32(b)+144)=ah
aI=Fn11611(m,k,aH,b+328,4,0,b+144)
a=m.M
aJ=m.ExcPending
if aJ!=0{goto a
}
*_i32(a,uint32(b)+320)=1
h=Fn11413(m,32)
a=m.M
aK=m.ExcPending
if aK!=0{goto a
}
x=0
*_u8(a,uint32(h)+28)=uint8(x)
*_i64(a,uint32(h)+20)=8027224785004360565
*_i32(a,uint32(h)+16)=8
*_i64(a,uint32(h)+8)=0
*_i64(a,uint32(h))=644245094401
ai=283467841536
*_i64(a,uint32(b)+288)=ai
*_i64(a,uint32(b)+136)=ai
aL=Fn11611(m,k,h,b+312,4,x,b+136)
a=m.M
aM=m.ExcPending
if aM!=0{goto a
}
aN=int32(*_u8(a,uint32(h)+4))
if aN&64!=0{goto b
}
aO= *_i32(a,uint32(h))
y=aO-1
*_i32(a,uint32(h))=y
if y!=0{goto b
}
Fn38023(m,h)
a=m.M
b: *_i32(a,uint32(b)+304)=1
aj=283467841536
*_i64(a,uint32(b)+280)=aj
aP= *(*int32)(unsafe.Add(a,_consts[1]))
aQ= *_i32(a,uint32(aP)+132)
*_i64(a,uint32(b)+128)=aj
aR=Fn11611(m,k,aQ,b+296,4,0,b+128)
a=m.M
aS=m.ExcPending
if aS!=0{goto a
}
ak=77309411328
*_i64(a,uint32(b)+272)=ak
*_i32(a,uint32(b)+264)=1
aT= *(*int32)(unsafe.Add(a,_consts[1]))
aU= *_i32(a,uint32(aT)+136)
*_i64(a,uint32(b)+120)=ak
aV=Fn11611(m,k,aU,b+256,4,0,b+120)
a=m.M
aW=m.ExcPending
if aW!=0{goto a
}
al=274877906944
*_i64(a,uint32(b)+248)=al
*_i32(a,uint32(b)+240)=6
aX= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+232)=aX
aY= *(*int32)(unsafe.Add(a,_consts[1]))
aZ= *_i32(a,uint32(aY)+156)
*_i64(a,uint32(b)+112)=al
a0=Fn11611(m,k,aZ,b+232,4,0,b+112)
a=m.M
a1=m.ExcPending
if a1!=0{goto a
}
am=283467841536
*_i64(a,uint32(b)+224)=am
*_i32(a,uint32(b)+216)=1
a2= *(*int32)(unsafe.Add(a,_consts[1]))
a3= *_i32(a,uint32(a2)+160)
*_i64(a,uint32(b)+104)=am
a4=Fn11611(m,k,a3,b+208,4,0,b+104)
a=m.M
a5=m.ExcPending
if a5!=0{goto a
}
an=283467841536
*_i64(a,uint32(b)+200)=an
*_i32(a,uint32(b)+192)=1
a6= *(*int32)(unsafe.Add(a,_consts[1]))
a7= *_i32(a,uint32(a6)+164)
*_i64(a,uint32(b)+96)=an
a8=Fn11611(m,k,a7,b+184,4,0,b+96)
a=m.M
a9=m.ExcPending
if a9!=0{goto a
}
ba=Fn13251(m,k+48,8701516,11)
a=m.M
z= *_i32(a,uint32(ba))
bb= *(*int32)(unsafe.Add(a,_consts[1]))
bc= *_i32(a,uint32(bb)+328)
A=0
bd=int32(*_u8(a,uint32(z)))
be=Fn11708(m,z+32,bc,A,base.B2i32(bd!=2),1,A)
a=m.M
bf=m.ExcPending
if bf!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[18]))=k
base.MemoryFill(m,b+344,int32(0),int32(376))
bg= *(*int32)(unsafe.Add(a,_consts[2]))
bh=m.T0[bg].(func(*base.Module,int32,int32,int32)int32)(m,8814779,15,1)
a=m.M
bi=m.ExcPending
if bi!=0{goto a
}
*_i32(a,uint32(b)+704)=23629728
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=bh
s=Fn11597(m,b+344,0,73760)
a=m.M
bj=m.ExcPending
if bj!=0{goto a
}
bk=Fn13251(m,s+48,8701528,12)
a=m.M
B= *_i32(a,uint32(bk))
bl= *(*int32)(unsafe.Add(a,_consts[1]))
bm= *_i32(a,uint32(bl)+328)
C=0
bn=int32(*_u8(a,uint32(B)))
bo=Fn11708(m,B+32,bm,C,base.B2i32(bn!=2),1,C)
a=m.M
bp=m.ExcPending
if bp!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[19]))=s
*_i32(a,uint32(s)+292)=7445
D=28081204
*_i32(a,uint32(s)+280)=D
base.MemoryCopy(m,D,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[20]))=7446
*(*int32)(unsafe.Add(a,_consts[21]))=7447
*(*int32)(unsafe.Add(a,_consts[22]))=8
E=0
n=Fn11955(m,8923759,E,E)
a=m.M
bq=m.ExcPending
if bq!=0{goto a
}
Fn11957(m,n,8991009,0)
a=m.M
br=m.ExcPending
if br!=0{goto a
}
Fn11957(m,n,8990987,0)
a=m.M
bs=m.ExcPending
if bs!=0{goto a
}
Fn11957(m,n,8990966,0)
a=m.M
bt=m.ExcPending
if bt!=0{goto a
}
Fn11957(m,n,8814791,0)
a=m.M
bu=m.ExcPending
if bu!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[23]))=n
F=0
o=Fn11955(m,8923022,F,F)
a=m.M
bv=m.ExcPending
if bv!=0{goto a
}
Fn11957(m,o,9389509,0)
a=m.M
bw=m.ExcPending
if bw!=0{goto a
}
Fn11957(m,o,9374426,0)
a=m.M
bx=m.ExcPending
if bx!=0{goto a
}
Fn11957(m,o,8908326,0)
a=m.M
by=m.ExcPending
if by!=0{goto a
}
Fn11957(m,o,8940654,0)
a=m.M
bz=m.ExcPending
if bz!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[24]))=o
base.MemoryFill(m,b+344,int32(0),int32(376))
bA= *(*int32)(unsafe.Add(a,_consts[2]))
bB=m.T0[bA].(func(*base.Module,int32,int32,int32)int32)(m,8676805,21,1)
a=m.M
bC=m.ExcPending
if bC!=0{goto a
}
*_i32(a,uint32(b)+704)=23631216
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=bB
i=Fn11597(m,b+344,0,32)
a=m.M
bD=m.ExcPending
if bD!=0{goto a
}
ao=274877906944
*_i64(a,uint32(b)+288)=ao
*_i32(a,uint32(b)+336)=6
bE= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+328)=bE
bF= *(*int32)(unsafe.Add(a,_consts[1]))
bG= *_i32(a,uint32(bF)+128)
*_i64(a,uint32(b)+88)=ao
bH=Fn11611(m,i,bG,b+328,4,0,b+88)
a=m.M
bI=m.ExcPending
if bI!=0{goto a
}
ap=283467841536
*_i64(a,uint32(b)+280)=ap
*_i32(a,uint32(b)+320)=1
bJ= *(*int32)(unsafe.Add(a,_consts[1]))
bK= *_i32(a,uint32(bJ)+144)
*_i64(a,uint32(b)+80)=ap
bL=Fn11611(m,i,bK,b+312,4,0,b+80)
a=m.M
bM=m.ExcPending
if bM!=0{goto a
}
aq=283467841536
*_i64(a,uint32(b)+272)=aq
*_i32(a,uint32(b)+304)=1
bN= *(*int32)(unsafe.Add(a,_consts[1]))
bO= *_i32(a,uint32(bN)+152)
*_i64(a,uint32(b)+72)=aq
bP=Fn11611(m,i,bO,b+296,4,0,b+72)
a=m.M
bQ=m.ExcPending
if bQ!=0{goto a
}
ar=283467841536
*_i64(a,uint32(b)+248)=ar
*_i32(a,uint32(b)+264)=1
bR= *(*int32)(unsafe.Add(a,_consts[1]))
bS= *_i32(a,uint32(bR)+132)
*_i64(a,uint32(b)+64)=ar
bT=Fn11611(m,i,bS,b+256,4,0,b- -64)
a=m.M
bU=m.ExcPending
if bU!=0{goto a
}
as=77309411328
*_i64(a,uint32(b)+224)=as
*_i32(a,uint32(b)+240)=1
bV= *(*int32)(unsafe.Add(a,_consts[1]))
bW= *_i32(a,uint32(bV)+136)
*_i64(a,uint32(b)+56)=as
bX=Fn11611(m,i,bW,b+232,4,0,b+56)
a=m.M
bY=m.ExcPending
if bY!=0{goto a
}
at=274877906944
*_i64(a,uint32(b)+200)=at
*_i32(a,uint32(b)+216)=6
bZ= *(*int32)(unsafe.Add(a,_consts[17]))
*_i32(a,uint32(b)+208)=bZ
b0= *(*int32)(unsafe.Add(a,_consts[1]))
b1= *_i32(a,uint32(b0)+156)
*_i64(a,uint32(b)+48)=at
b2=Fn11611(m,i,b1,b+208,4,0,b+48)
a=m.M
b3=m.ExcPending
if b3!=0{goto a
}
au=283467841536
*_i64(a,uint32(b)+176)=au
*_i32(a,uint32(b)+192)=1
b4= *(*int32)(unsafe.Add(a,_consts[1]))
b5= *_i32(a,uint32(b4)+160)
*_i64(a,uint32(b)+40)=au
b6=Fn11611(m,i,b5,b+184,4,0,b+40)
a=m.M
b7=m.ExcPending
if b7!=0{goto a
}
av=283467841536
*_i64(a,uint32(b)+152)=av
*_i32(a,uint32(b)+168)=1
b8= *(*int32)(unsafe.Add(a,_consts[1]))
b9= *_i32(a,uint32(b8)+164)
*_i64(a,uint32(b)+32)=av
ca=Fn11611(m,i,b9,b+160,4,0,b+32)
a=m.M
cb=m.ExcPending
if cb!=0{goto a
}
cc=Fn13251(m,i+48,8998307,11)
a=m.M
G= *_i32(a,uint32(cc))
cd= *(*int32)(unsafe.Add(a,_consts[1]))
ce= *_i32(a,uint32(cd)+328)
H=0
cf=int32(*_u8(a,uint32(G)))
cg=Fn11708(m,G+32,ce,H,base.B2i32(cf!=2),1,H)
a=m.M
ch=m.ExcPending
if ch!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[25]))=i
base.MemoryFill(m,b+344,int32(0),int32(376))
ci= *(*int32)(unsafe.Add(a,_consts[2]))
cj=m.T0[ci].(func(*base.Module,int32,int32,int32)int32)(m,8786180,14,1)
a=m.M
ck=m.ExcPending
if ck!=0{goto a
}
*_i32(a,uint32(b)+704)=23631712
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=cj
t=Fn11597(m,b+344,0,73760)
a=m.M
cl=m.ExcPending
if cl!=0{goto a
}
cm=Fn13251(m,t+48,8998331,12)
a=m.M
I= *_i32(a,uint32(cm))
cn= *(*int32)(unsafe.Add(a,_consts[1]))
co= *_i32(a,uint32(cn)+328)
J=0
cp=int32(*_u8(a,uint32(I)))
cq=Fn11708(m,I+32,co,J,base.B2i32(cp!=2),1,J)
a=m.M
cr=m.ExcPending
if cr!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[26]))=t
*_i32(a,uint32(t)+292)=7448
K=28081308
*_i32(a,uint32(t)+280)=K
base.MemoryCopy(m,K,int32(23768808),int32(104))
*(*int32)(unsafe.Add(a,_consts[27]))=7446
*(*int32)(unsafe.Add(a,_consts[28]))=7447
*(*int32)(unsafe.Add(a,_consts[29]))=8
L=0
d=Fn11955(m,8985636,L,L)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
Fn11957(m,d,8934059,0)
a=m.M
ct=m.ExcPending
if ct!=0{goto a
}
Fn11957(m,d,8999075,0)
a=m.M
cu=m.ExcPending
if cu!=0{goto a
}
Fn11957(m,d,8455855,0)
a=m.M
cv=m.ExcPending
if cv!=0{goto a
}
Fn11957(m,d,8828281,0)
a=m.M
cw=m.ExcPending
if cw!=0{goto a
}
Fn11957(m,d,8828120,0)
a=m.M
cx=m.ExcPending
if cx!=0{goto a
}
Fn11957(m,d,8489874,0)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
Fn11957(m,d,8404642,0)
a=m.M
cz=m.ExcPending
if cz!=0{goto a
}
Fn11957(m,d,8404613,0)
a=m.M
cA=m.ExcPending
if cA!=0{goto a
}
Fn11957(m,d,8404603,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
Fn11957(m,d,8490246,0)
a=m.M
cC=m.ExcPending
if cC!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[30]))=d
N=0
v=Fn11955(m,8985437,N,N)
a=m.M
cD=m.ExcPending
if cD!=0{goto a
}
Fn11957(m,v,8490239,0)
a=m.M
cE=m.ExcPending
if cE!=0{goto a
}
Fn11957(m,v,8490223,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[31]))=v
cG= *(*int32)(unsafe.Add(a,_consts[32]))
base.MemoryFill(m,b+344,int32(0),int32(376))
cH= *(*int32)(unsafe.Add(a,_consts[2]))
cI=m.T0[cH].(func(*base.Module,int32,int32,int32)int32)(m,8716448,16,1)
a=m.M
cJ=m.ExcPending
if cJ!=0{goto a
}
*_i32(a,uint32(b)+704)=0
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=cI
cK=Fn11597(m,b+344,cG,8192)
a=m.M
cL=m.ExcPending
if cL!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[33]))=cK
cM= *(*int32)(unsafe.Add(a,_consts[34]))
base.MemoryFill(m,b+344,int32(0),int32(376))
cN= *(*int32)(unsafe.Add(a,_consts[2]))
cO=m.T0[cN].(func(*base.Module,int32,int32,int32)int32)(m,8649747,12,1)
a=m.M
cP=m.ExcPending
if cP!=0{goto a
}
*_i32(a,uint32(b)+704)=0
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=cO
cQ=Fn11597(m,b+344,cM,8192)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[35]))=cQ
cS= *(*int32)(unsafe.Add(a,_consts[33]))
base.MemoryFill(m,b+344,int32(0),int32(376))
cT= *(*int32)(unsafe.Add(a,_consts[2]))
cU=m.T0[cT].(func(*base.Module,int32,int32,int32)int32)(m,8716424,23,1)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(b)+704)=0
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=cU
O=Fn11597(m,b+344,cS,8192)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[36]))=O
base.MemoryFill(m,b+344,int32(0),int32(376))
cX= *(*int32)(unsafe.Add(a,_consts[2]))
cY=m.T0[cX].(func(*base.Module,int32,int32,int32)int32)(m,8716323,30,1)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(b)+704)=23632896
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=cY
P=Fn11597(m,b+344,O,8192)
a=m.M
c0=m.ExcPending
if c0!=0{goto a
}
*_i32(a,uint32(b)+336)=0
e=Fn11413(m,32)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
*_i32(a,uint32(e)+16)=6
*_i64(a,uint32(e)+8)=0
*_i64(a,uint32(e))=644245094401
Q=0
*_u8(a,uint32(e)+26)=uint8(Q)
c2=int32(*(*uint16)(unsafe.Add(a,_consts[37])))
*_u16(a,uint32(e)+24)=uint16(c2)
c3= *(*int32)(unsafe.Add(a,_consts[38]))
*_i32(a,uint32(e)+20)=c3
aw=549755813888
*_i64(a,uint32(b)+312)=aw
*_i64(a,uint32(b)+24)=aw
c4=Fn11611(m,P,e,b+328,129,Q,b+24)
a=m.M
c5=m.ExcPending
if c5!=0{goto a
}
c6=int32(*_u8(a,uint32(e)+4))
if c6&64!=0{goto c
}
c7= *_i32(a,uint32(e))
R=c7-1
*_i32(a,uint32(e))=R
if R!=0{goto c
}
Fn38023(m,e)
a=m.M
c: *(*int32)(unsafe.Add(a,_consts[39]))=P
S=0
l=Fn11955(m,8922999,S,S)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
Fn11957(m,l,9389509,0)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
Fn11957(m,l,9374426,0)
a=m.M
da=m.ExcPending
if da!=0{goto a
}
Fn11957(m,l,8749116,0)
a=m.M
db=m.ExcPending
if db!=0{goto a
}
Fn11957(m,l,8879729,0)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
Fn11957(m,l,8395819,0)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[40]))=l
base.MemoryFill(m,b+344,int32(0),int32(376))
de= *(*int32)(unsafe.Add(a,_consts[2]))
df=m.T0[de].(func(*base.Module,int32,int32,int32)int32)(m,8649672,29,1)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
*_i32(a,uint32(b)+704)=23633040
*_i32(a,uint32(b)+624)=23768808
*_i32(a,uint32(b)+348)=df
u=Fn11597(m,b+344,0,73760)
a=m.M
dh=m.ExcPending
if dh!=0{goto a
}
*_i32(a,uint32(b)+336)=0
f=Fn11413(m,32)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
*_i32(a,uint32(f)+16)=7
*_i64(a,uint32(f)+8)=0
*_i64(a,uint32(f))=644245094401
T=0
*_u8(a,uint32(f)+27)=uint8(T)
dj= *(*int32)(unsafe.Add(a,_consts[41]))
*_i32(a,uint32(f)+23)=dj
dk= *(*int32)(unsafe.Add(a,_consts[42]))
*_i32(a,uint32(f)+20)=dk
ax=274877906944
*_i64(a,uint32(b)+256)=ax
*_i64(a,uint32(b)+16)=ax
dl=Fn11611(m,u,f,b+328,129,T,b+16)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn=int32(*_u8(a,uint32(f)+4))
if dn&64!=0{goto d
}
do= *_i32(a,uint32(f))
U=do-1
*_i32(a,uint32(f))=U
if U!=0{goto d
}
Fn38023(m,f)
a=m.M
d: *_i32(a,uint32(b)+320)=0
j=Fn11413(m,56)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
*_i64(a,uint32(j))=644245094401
V=0
*_u8(a,uint32(j)+53)=uint8(V)
es= *(*int64)(unsafe.Add(a,_consts[43]))
*_i64(a,uint32(j)+20)=es
et= *(*int64)(unsafe.Add(a,_consts[44]))
*_i64(a,uint32(j)+28)=et
eu= *(*int64)(unsafe.Add(a,_consts[45]))
*_i64(a,uint32(j)+36)=eu
ev= *(*int64)(unsafe.Add(a,_consts[46]))
*_i64(a,uint32(j)+44)=ev
dq=int32(*(*uint8)(unsafe.Add(a,_consts[47])))
*_u8(a,uint32(j)+52)=uint8(dq)
*_i32(a,uint32(j)+16)=33
*_i64(a,uint32(j)+8)=0
*_i32(a,uint32(b)+236)=16777216
*_i32(a,uint32(b)+232)=j
dr= *(*int32)(unsafe.Add(a,_consts[1]))
ds= *_i32(a,uint32(dr)+20)
ew= *_i64(a,uint32(b)+232)
*_i64(a,uint32(b)+8)=ew
dt=Fn11611(m,u,ds,b+312,129,V,b+8)
a=m.M
du=m.ExcPending
if du!=0{goto a
}
*_i32(a,uint32(b)+304)=0
g=Fn11413(m,32)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
*_i32(a,uint32(g)+16)=7
*_i64(a,uint32(g)+8)=0
*_i64(a,uint32(g))=644245094401
W=0
*_u8(a,uint32(g)+27)=uint8(W)
dw= *(*int32)(unsafe.Add(a,_consts[48]))
*_i32(a,uint32(g)+23)=dw
dx= *(*int32)(unsafe.Add(a,_consts[49]))
*_i32(a,uint32(g)+20)=dx
ay=51539607552
*_i64(a,uint32(b)+208)=ay
*_i64(a,uint32(b))=ay
dy=Fn11611(m,u,g,b+296,129,W,b)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
dA=int32(*_u8(a,uint32(g)+4))
if dA&64!=0{goto e
}
dB= *_i32(a,uint32(g))
X=dB-1
*_i32(a,uint32(g))=X
if X!=0{goto e
}
Fn38023(m,g)
a=m.M
e: *(*int32)(unsafe.Add(a,_consts[50]))=u
Y=0
c=Fn11955(m,8923322,Y,Y)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
Fn11957(m,c,8817613,0)
a=m.M
dD=m.ExcPending
if dD!=0{goto a
}
Fn11957(m,c,8983155,0)
a=m.M
dE=m.ExcPending
if dE!=0{goto a
}
Fn11957(m,c,8480163,0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
Fn11957(m,c,8480142,0)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
Fn11957(m,c,8472377,0)
a=m.M
dH=m.ExcPending
if dH!=0{goto a
}
Fn11957(m,c,8534210,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
Fn11957(m,c,8472484,0)
a=m.M
dJ=m.ExcPending
if dJ!=0{goto a
}
Fn11957(m,c,8472405,0)
a=m.M
dK=m.ExcPending
if dK!=0{goto a
}
Fn11957(m,c,8472465,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
Fn11957(m,c,9048122,0)
a=m.M
dM=m.ExcPending
if dM!=0{goto a
}
Fn11957(m,c,8739603,0)
a=m.M
dN=m.ExcPending
if dN!=0{goto a
}
Fn11957(m,c,8598412,0)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
Fn11957(m,c,8739579,0)
a=m.M
dP=m.ExcPending
if dP!=0{goto a
}
Fn11957(m,c,8480192,0)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
Fn11957(m,c,8598430,0)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
Fn11957(m,c,8598406,0)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
Fn11957(m,c,8480186,0)
a=m.M
dT=m.ExcPending
if dT!=0{goto a
}
Fn11957(m,c,8472440,0)
a=m.M
dU=m.ExcPending
if dU!=0{goto a
}
Fn11957(m,c,8534227,0)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
Fn11957(m,c,8500173,0)
a=m.M
dW=m.ExcPending
if dW!=0{goto a
}
Fn11957(m,c,8531299,0)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
Fn11957(m,c,8786088,0)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
Fn11957(m,c,8531102,0)
a=m.M
dZ=m.ExcPending
if dZ!=0{goto a
}
Fn11957(m,c,8571918,0)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
Fn11957(m,c,8845741,0)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
Fn11957(m,c,8963150,0)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
Fn11957(m,c,9018979,0)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
Fn11957(m,c,8656050,0)
a=m.M
d4=m.ExcPending
if d4!=0{goto a
}
Fn11957(m,c,8455799,0)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[51]))=c
Fn13253(m,28081088,4,0,1)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
Z= *(*int32)(unsafe.Add(a,_consts[52]))
d7=Fn37997(m,Z)
a=m.M
d8= *(*int32)(unsafe.Add(a,_consts[2]))
p=m.T0[d8].(func(*base.Module,int32,int32,int32)int32)(m,Z,d7,1)
a=m.M
d9=m.ExcPending
if d9!=0{goto a
}
*_i32(a,uint32(b)+352)=13
*_i32(a,uint32(b)+344)=23633200
ea=Fn13284(m,28081088,p,b+344)
a=m.M
eb=m.ExcPending
if eb!=0{goto a
}
ec=int32(*_u8(a,uint32(p)+4))
if ec&64!=0{goto f
}
ed= *_i32(a,uint32(p))
aa=ed-1
*_i32(a,uint32(p))=aa
if aa!=0{goto f
}
Fn38023(m,p)
a=m.M
f:ab= -1
if ea==0{w=ab
goto g
}
ac= *(*int32)(unsafe.Add(a,_consts[53]))
ee=Fn37997(m,ac)
a=m.M
ef= *(*int32)(unsafe.Add(a,_consts[2]))
q=m.T0[ef].(func(*base.Module,int32,int32,int32)int32)(m,ac,ee,1)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(b)+352)=13
*_i32(a,uint32(b)+344)=23633284
eh=Fn13284(m,28081088,q,b+344)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
ej=int32(*_u8(a,uint32(q)+4))
if ej&64!=0{goto h
}
ek= *_i32(a,uint32(q))
ad=ek-1
*_i32(a,uint32(q))=ad
if ad!=0{goto h
}
Fn38023(m,q)
a=m.M
h:if eh==0{w=ab
goto g
}
ae= *(*int32)(unsafe.Add(a,_consts[54]))
el=Fn37997(m,ae)
a=m.M
em= *(*int32)(unsafe.Add(a,_consts[2]))
r=m.T0[em].(func(*base.Module,int32,int32,int32)int32)(m,ae,el,1)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
*_i32(a,uint32(b)+352)=13
*_i32(a,uint32(b)+344)=23633368
eo=Fn13284(m,28081088,r,b+344)
a=m.M
ep=m.ExcPending
if ep!=0{goto a
}
eq=int32(*_u8(a,uint32(r)+4))
if eq&64!=0{goto i
}
er= *_i32(a,uint32(r))
af=er-1
*_i32(a,uint32(r))=af
if af!=0{goto i
}
Fn38023(m,r)
a=m.M
i:if eo!=0{goto k
}
ag= -1
l:w=ag
g:m.G0=b+720
return w
j:base.Wasm_trap_unreachable()
for{}
a:return 0
k:ag=0
goto l
}
func Fn11289(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32)int32{a:=m.M
var ac,dA,b,h,dB,ad,ae,aZ,K,dC,dD,a0,dE,dF,a1,dG int32
var af,ag,dH,L,a2,dI,dJ,dK,dL,v,ah,ai,dM,dN,a3,dO int32
var dP,dQ,dR,dS,dT,dU,N,w,dV,dW,dX,dY,a4,a5,a6,a7 int32
var dZ,d0,a8,d1,d2,d3,O,d4,d5,a9,d6,d7,d8,ba,d9,ea int32
var eb,ec,s,P,ed,bb,bc,bd,be,ee,ef,bf,eg,eh,ei,aj int32
var ej,ek,bg,i,ak,bh,bi,bj,bk,el,em,bl,en,eo,ep,al int32
var eq,er,bm,e,am,bn,bo,bp,bq,es,et,br,eu,ev,ew,x int32
var ex,ey,ez,an,bs,bt,bu,bv,eA,eB,bw,eC,eD,eE,ao,eF int32
var eG,bx,n,ap,by,bz,bA,bB,eH,eI,bC,eJ,eK,eL,y,eM int32
var eN,eO,bD,bE,bF,bG,eP,eQ,bH,eR,eS,eT,z,eU,eV,eW int32
var bI,bJ,bK,bL,eX,eY,bM,eZ,e0,e1,A,e2,bN,e3,e4,e5 int32
var e6,bO,e7,e8,e9,fa,fb,bP,bQ,fc,fd,fe,bR,aq,ff,t int32
var fg,fh,k,ar,bS,Q,fi,as,fj,fk,fl,fm,fn,bT,fo,fp int32
var bU,fq,at,au,fr,R,bV,fs,ft,fu,fv,B,av,aw,bW,fw int32
var fx,fy,fz,fA,fB,fC,fD,fE,fF,bX,S,fG,fH,fI,fJ,bY int32
var ax,bZ,b0,b1,fK,fL,b2,fM,fN,fO,T,fP,fQ,fR,b3,l int32
var b4,b5,b6,b7,fS,fT,b8,fU,fV,fW,ay,fX,fY,b9,o,ca int32
var cb,cc,cd,fZ,f0,ce,f1,f2,f3,az,f4,f5,u,p,f6,cf int32
var cg,ch,ci,f7,f8,cj,f9,ga,gb,aA,gc,gd,ck,j,aB,cl int32
var cm,cn,co,ge,gf,cp,gg,gh,gi,C,gj,gk,gl,aC,cq,cr int32
var cs,ct,gm,gn,cu,gp,gq,gr,aD,gs,gt,cv,g,aE,cw,cx int32
var cy,cz,gu,gv,cA,gw,gx,gy,D,gz,gA,gB,cB,cC,cD,cE int32
var gC,gD,cF,gE,gF,gG,E,gH,gI,gJ,cG,cH,cI,cJ,gK,gL int32
var cK,gM,gN,gO,F,gP,cL,gQ,gR,gS,gT,aF,gU,f,gV,aG int32
var cM,gW,c,gX,gY,G,cN,aH,cO,U,aI,aJ,cP,cQ,cR,gZ int32
var d,g0,g1,g2,g3,g4,g5,g6,g7,g8,g9,ha,hb,hc,cS,V int32
var hd,cT,cU,cV,he,hf,hg,aK,cW,hh,hi,hj,aL,hk,hl,hm int32
var aM,cX,hn,ho,hp,aN,hq,hr,hs,cY,ht,hu,hv,hw,hx,hy int32
var W,cZ,aO,c0,aP,aQ,c1,hz,c2,c3,aR,H,I,hA,c4,hB int32
var aS,c5,c6,aT,hC,c7,hD,c8,hE,c9,hF,da,q,db,dc,dd int32
var de,df,dg,hG,hH,dh,hI,hJ,hK,aU,hL,hM,aV,di,hN,dj int32
var dk,dl,hO,hP,dm,hQ,hR,hS,J,hT,hU,hV,aW,dn,do,hW int32
var dp,hX,hY,dq,r,hZ,h0,h1,aX,h2,X,h3,aY,h4,h5,Y int32
var Z,h6,h7,dr,h8,h9,ds,ia,ib,dt,ic,id,du,aa,ie,ig int64
var dv,ih,ii,dw,ij,ik,dx,il,im,dy,ab,in,io,dz,ip,iq int64
var ir,is int64
_,_,_,_,_,_,_,_,_,_,_,_,_=g1,g3,g5,g7,g9,hb,he,hh,hk,hn,hq,ht,hy
ac=0
dA=m.G0
b=dA-464
m.G0=b
if l1!=7{goto F
}
h= *_i32(a,uint32(l0)+4)
dB= *_i32(a,uint32(l3))
switch dB{case 0:goto G
case 1,4:goto H
default:case 3:goto I
}
F:h4=Fn11288(m,l0,l1,l2,l3)
a=m.M
h5=m.ExcPending
if h5!=0{goto a
}
Y=h4
n:m.G0=b+464
return Y
I:db=0
*_i32(a,uint32(l3)+44)=db
ab=0
*_i64(a,uint32(b)+88)=ab
*_i64(a,uint32(b)+80)=ab
*_i64(a,uint32(b)+72)=ab
*_i64(a,uint32(b)+64)=ab
dc= *_i32(a,uint32(l0)+116)
if dc==db{goto o
}
dd= *_i32(a,uint32(dc)+20)
if dd==0{goto o
}
de=2
df=8512599
dg=8424214
hG= *_i32(a,uint32(dd)+8)
hH=Fn37997(m,df)
a=m.M
dh=Fn13251(m,hG,df,hH)
a=m.M
if dh==0{goto J
}
hI= *_i32(a,uint32(dh))
hJ=Fn37997(m,dg)
a=m.M
hK=Fn13251(m,hI,dg,hJ)
a=m.M
aU=hK
K:if aU==0{aV=de
goto r
}
hL=Fn13668(m,aU)
a=m.M
hM=m.ExcPending
if hM!=0{goto a
}
if hL==0{aV=de
goto r
}
*_i64(a,uint32(b)+64)=4294967297
aV=3
r:di= *_i32(a,uint32(l0)+116)
if di!=0{goto L
}
dj=0
M:dk=8512599
dl=8949159
hO= *_i32(a,uint32(dj)+8)
hP=Fn37997(m,dk)
a=m.M
dm=Fn13251(m,hO,dk,hP)
a=m.M
if dm==0{goto N
}
hQ= *_i32(a,uint32(dm))
hR=Fn37997(m,dl)
a=m.M
hS=Fn13251(m,hQ,dl,hR)
a=m.M
J=hS
O:if J==0{goto o
}
*_i32(a,uint32(b)+64)=aV
hT=int32(*_u8(a,uint32(J)+8))
if hT==4{goto P
}
io=Fn13641(m,J,0)
a=m.M
hU=m.ExcPending
if hU!=0{goto a
}
dz=io
Q: *_u32(a,uint32(b)+84)=uint32(dz)
o:hV= *_i32(a,uint32(h))
aW=int32(*_u8(a,uint32(l3)+4))
dn=31
do=0-aW&1
hW= *_i32(a,uint32(l3)+16)
dp=Fn10946(m,hV,(l3+56)&(aW<<30>>(uint(dn)%32)),do&(l3+48),do&(l3+52),hW,(l3+60)&(aW<<29>>(uint(dn)%32)),l3+68,b- -64)
a=m.M
hX=m.ExcPending
if hX!=0{goto a
}
if dp== -1{goto R
}
r=Fn11437(m)
a=m.M
hZ=m.ExcPending
if hZ!=0{goto a
}
ip= *_i64(a,uint32(h))
*_i64(a,uint32(r))=ip
iq= *_i64(a,uint32(h)+24)
*_i64(a,uint32(r)+24)=iq
ir= *_i64(a,uint32(h)+16)
*_i64(a,uint32(r)+16)=ir
is= *_i64(a,uint32(h)+8)
*_i64(a,uint32(r)+8)=is
h0=1
*_u8(a,uint32(r)+4)=uint8(h0)
*_i32(a,uint32(r))=dp
h1= *_i32(a,uint32(l0))
aX=Fn11205(m,h1,r,0,9510924)
a=m.M
h2=m.ExcPending
if h2!=0{goto a
}
*_i32(a,uint32(l3)+44)=aX
if aX==0{aY= -1
goto s
}
X= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(aX)+116)=X
if X!=0{goto S
}
T:aY=0
s: *_i32(a,uint32(l3)+64)=aY
Y=0
goto n
G:aa=0
*_i64(a,uint32(b)+456)=aa
*_i64(a,uint32(b)+448)=aa
*_i64(a,uint32(b)+440)=aa
*_i64(a,uint32(b)+432)=aa
ar= *_i32(a,uint32(l0))
if base.B2i32(ar!=23673764)&base.B2i32(ar!=23673728)==0{goto U
}
fD= *_i32(a,uint32(l3)+8)
fE= *_i32(a,uint32(l3)+12)
fF=int32(*_u8(a,uint32(l3)+4))
bX=l3+60
S=Fn11290(m,fD,fE,b- -64,int32(uint32(fF)>>2)&1,bX)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
if S==0{goto V
}
fH=Fn11291(m,l0,l3,b+432)
a=m.M
fI=m.ExcPending
if fI!=0{goto a
}
if fH== -1{goto W
}
bY= *_i32(a,uint32(l0)+116)
if bY==0{goto X
}
ax=1
bZ= *_i32(a,uint32(bY)+20)
if bZ==0{l=ax
goto p
}
b0=8512599
b1=8407699
fK= *_i32(a,uint32(bZ)+8)
fL=Fn37997(m,b0)
a=m.M
b2=Fn13251(m,fK,b0,fL)
a=m.M
if b2==0{goto Y
}
fM= *_i32(a,uint32(b2))
fN=Fn37997(m,b1)
a=m.M
fO=Fn13251(m,fM,b1,fN)
a=m.M
T=fO
Z:if T==0{l=ax
goto p
}
fP=int32(*_u8(a,uint32(T)+8))
if fP==1{l=ax
goto p
}
fQ=Fn13668(m,T)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
if fQ!=0{goto aa
}
b3=9
ab:l=b3
p:b4= *_i32(a,uint32(l0)+116)
if b4==0{u=l
goto k
}
b5= *_i32(a,uint32(b4)+20)
if b5==0{o=l
goto t
}
b6=8512599
b7=8468105
fS= *_i32(a,uint32(b5)+8)
fT=Fn37997(m,b6)
a=m.M
b8=Fn13251(m,fS,b6,fT)
a=m.M
if b8==0{goto ac
}
fU= *_i32(a,uint32(b8))
fV=Fn37997(m,b7)
a=m.M
fW=Fn13251(m,fU,b7,fV)
a=m.M
ay=fW
ad:if ay==0{o=l
goto t
}
fX=Fn13668(m,ay)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
if fX!=0{goto ae
}
b9=l
af:o=b9
t:ca= *_i32(a,uint32(l0)+116)
if ca==0{u=o
goto k
}
cb= *_i32(a,uint32(ca)+20)
if cb==0{u=o
goto k
}
cc=8512599
cd=8681558
fZ= *_i32(a,uint32(cb)+8)
f0=Fn37997(m,cc)
a=m.M
ce=Fn13251(m,fZ,cc,f0)
a=m.M
if ce==0{goto ag
}
f1= *_i32(a,uint32(ce))
f2=Fn37997(m,cd)
a=m.M
f3=Fn13251(m,f1,cd,f2)
a=m.M
az=f3
ah:if az==0{u=o
goto k
}
f4=Fn13668(m,az)
a=m.M
f5=m.ExcPending
if f5!=0{goto a
}
if f4==0{p=o
goto ai
}
u=o
k:p=u|64
ai:f6= *_i32(a,uint32(l0))
if f6!=23673692{j=p
goto l
}
cf= *_i32(a,uint32(l0)+116)
if cf==0{j=p
goto l
}
cg= *_i32(a,uint32(cf)+20)
if cg==0{j=p
goto l
}
ch=8512599
ci=8465673
f7= *_i32(a,uint32(cg)+8)
f8=Fn37997(m,ch)
a=m.M
cj=Fn13251(m,f7,ch,f8)
a=m.M
if cj==0{goto aj
}
f9= *_i32(a,uint32(cj))
ga=Fn37997(m,ci)
a=m.M
gb=Fn13251(m,f9,ci,ga)
a=m.M
aA=gb
ak:if aA==0{j=p
goto l
}
gc=Fn13668(m,aA)
a=m.M
gd=m.ExcPending
if gd!=0{goto a
}
if gc!=0{goto al
}
ck=p
am:j=ck
l:aB= *_i32(a,uint32(l0))
if aB==23673692{goto e
}
if aB==23673764{goto e
}
if aB==23673728{goto e
}
cl= *_i32(a,uint32(l0)+116)
if cl==0{goto e
}
cm= *_i32(a,uint32(cl)+20)
if cm==0{goto e
}
cn=8512599
co=8667860
ge= *_i32(a,uint32(cm)+8)
gf=Fn37997(m,cn)
a=m.M
cp=Fn13251(m,ge,cn,gf)
a=m.M
if cp==0{goto an
}
gg= *_i32(a,uint32(cp))
gh=Fn37997(m,co)
a=m.M
gi=Fn13251(m,gg,co,gh)
a=m.M
C=gi
ao:if C==0{goto e
}
gj= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gj|16
gk=int32(*_u8(a,uint32(C)+8))
if gk==4{goto ap
}
ig=Fn13641(m,C,0)
a=m.M
gl=m.ExcPending
if gl!=0{goto a
}
dv=ig
aq: *_u32(a,uint32(b)+440)=uint32(dv)
e:aC= *_i32(a,uint32(l0))
if aC==23673692{g=j
goto f
}
if aC==23673764{g=j
goto f
}
if aC==23673728{g=j
goto f
}
cq= *_i32(a,uint32(l0)+116)
if cq==0{g=j
goto f
}
cr= *_i32(a,uint32(cq)+20)
if cr==0{g=j
goto f
}
cs=8512599
ct=8877861
gm= *_i32(a,uint32(cr)+8)
gn=Fn37997(m,cs)
a=m.M
cu=Fn13251(m,gm,cs,gn)
a=m.M
if cu==0{goto ar
}
gp= *_i32(a,uint32(cu))
gq=Fn37997(m,ct)
a=m.M
gr=Fn13251(m,gp,ct,gq)
a=m.M
aD=gr
as:if aD==0{g=j
goto f
}
gs=Fn13668(m,aD)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
if gs!=0{goto at
}
cv=j
au:g=cv
f:aE= *_i32(a,uint32(l0))
if aE==23673692{goto b
}
if aE==23673764{goto b
}
if aE==23673728{goto b
}
cw= *_i32(a,uint32(l0)+116)
if cw==0{goto b
}
cx= *_i32(a,uint32(cw)+20)
if cx==0{goto u
}
cy=8512599
cz=8949159
gu= *_i32(a,uint32(cx)+8)
gv=Fn37997(m,cy)
a=m.M
cA=Fn13251(m,gu,cy,gv)
a=m.M
if cA==0{goto av
}
gw= *_i32(a,uint32(cA))
gx=Fn37997(m,cz)
a=m.M
gy=Fn13251(m,gw,cz,gx)
a=m.M
D=gy
aw:if D==0{goto u
}
gz= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gz|2
gA=int32(*_u8(a,uint32(D)+8))
if gA==4{goto ax
}
ii=Fn13641(m,D,0)
a=m.M
gB=m.ExcPending
if gB!=0{goto a
}
dw=ii
ay: *_u32(a,uint32(b)+452)=uint32(dw)
u:cB= *_i32(a,uint32(l0)+116)
if cB==0{goto b
}
cC= *_i32(a,uint32(cB)+20)
if cC==0{goto v
}
cD=8512599
cE=8784475
gC= *_i32(a,uint32(cC)+8)
gD=Fn37997(m,cD)
a=m.M
cF=Fn13251(m,gC,cD,gD)
a=m.M
if cF==0{goto az
}
gE= *_i32(a,uint32(cF))
gF=Fn37997(m,cE)
a=m.M
gG=Fn13251(m,gE,cE,gF)
a=m.M
E=gG
aA:if E==0{goto v
}
gH= *_i32(a,uint32(b)+432)
*_i32(a,uint32(b)+432)=gH|8
gI=int32(*_u8(a,uint32(E)+8))
if gI==4{goto aB
}
ik=Fn13641(m,E,0)
a=m.M
gJ=m.ExcPending
if gJ!=0{goto a
}
dx=ik
aC: *_u32(a,uint32(b)+460)=uint32(dx)
v:cG= *_i32(a,uint32(l0)+116)
if cG==0{goto b
}
cH= *_i32(a,uint32(cG)+20)
if cH==0{goto b
}
cI=8512599
cJ=8494241
gK= *_i32(a,uint32(cH)+8)
gL=Fn37997(m,cI)
a=m.M
cK=Fn13251(m,gK,cI,gL)
a=m.M
if cK==0{goto aD
}
gM= *_i32(a,uint32(cK))
gN=Fn37997(m,cJ)
a=m.M
gO=Fn13251(m,gM,cJ,gN)
a=m.M
F=gO
aE:if F==0{goto b
}
gP= *_i32(a,uint32(b)+432)
cL=4
*_i32(a,uint32(b)+432)=gP|cL
gQ=int32(*_u8(a,uint32(F)+8))
if gQ==cL{goto aF
}
im=Fn13641(m,F,0)
a=m.M
gR=m.ExcPending
if gR!=0{goto a
}
dy=im
aG: *_u32(a,uint32(b)+456)=uint32(dy)
b:gS= *_i32(a,uint32(b)+64)
gT= *_i32(a,uint32(l0))
if gT==23673692{goto aH
}
aF=6
aI:gU= *_i32(a,uint32(b)+432)
if gU!=0{goto aJ
}
f=0
aK:gV=int32(*_u8(a,uint32(l3)+4))
aG=gV<<29>>31&bX
cM=b+320
gW=m.G0
c=gW-1040
m.G0=c
*_i32(a,uint32(c)+8)=1
gX=Fn10942(m,S,aF,c+12,aG)
a=m.M
gY=m.ExcPending
if gY!=0{goto a
}
if gX==0{goto aL
}
G= *_i32(a,uint32(c)+12)
cN= *_i32(a,uint32(G))
if cN==0{goto aM
}
aH=4
cO=gS&65535
U=cN
aI=0
aJ=G+aH
aN:cP=int32(*_u16(a,uint32(U)))
switch cP-1{case 0:goto aO
case 1:cQ=32
goto w
default:W=aI
}
x:cZ= *_i32(a,uint32(aJ))
if cZ!=0{U=cZ
aI=W
aJ=aJ+4
goto aN
}
aO=W
aP:if cM!=0{goto aQ
}
aR:c0= -1
if aG==0{aS=c0
goto y
}
aP=c+16
aQ=Fn37789(m,aO)
a=m.M
c1=Fn37997(m,aQ)
a=m.M
if 1024<=uint32(c1){goto aS
}
c2=c1+1
if c2!=0{goto aT
}
aU:c3=0
aV:if c3!=0{goto aW
}
aR=aP
aX:H=Fn37997(m,aR)
a=m.M
I=Fn11462(m,(H+28)&-8)
a=m.M
hA=m.ExcPending
if hA!=0{goto a
}
*_i32(a,uint32(I)+16)=H
*_i64(a,uint32(I)+8)=0
*_i64(a,uint32(I))=94489280513
c4=I+20
if H!=0{goto aY
}
aZ:hB=0
*_u8(a,uint32(c4+H))=uint8(hB)
*_i32(a,uint32(aG))=I
aS=c0
y:c5= *_i32(a,uint32(G))
if c5!=0{goto a0
}
a1:Fn11415(m,G)
a=m.M
hD=m.ExcPending
if hD!=0{goto a
}
c8=aS
a2:m.G0=c+1040
*_i32(a,uint32(h))=c8
Fn11415(m,S)
a=m.M
hE=m.ExcPending
if hE!=0{goto a
}
c9= -1
hF= *_i32(a,uint32(h))
if hF==c9{goto a3
}
da=0
a4:q=da
g: *_i32(a,uint32(l3)+64)=q
Y=0
goto n
H:ad=0
*_i32(a,uint32(b)+432)=ad
*_i32(a,uint32(b)+60)=ad
Z=0
*_i64(a,uint32(b)+344)=Z
*_i64(a,uint32(b)+336)=Z
*_i64(a,uint32(b)+328)=Z
*_i64(a,uint32(b)+320)=Z
ae= *_i32(a,uint32(l0))
if base.B2i32(ae!=23673764)&base.B2i32(ae!=23673728)==ad{goto a5
}
dS= *_i32(a,uint32(l3)+8)
dT= *_i32(a,uint32(l3)+12)
dU=int32(*_u8(a,uint32(l3)+4))
N=l3+60
w=Fn11290(m,dS,dT,b- -64,int32(uint32(dU)>>2)&1,N)
a=m.M
dV=m.ExcPending
if dV!=0{goto a
}
if w==0{goto a6
}
dW=Fn11291(m,l0,l3,b+320)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
if dW== -1{goto a7
}
a4= *_i32(a,uint32(l0)+116)
if a4==0{s=ac
goto q
}
a5= *_i32(a,uint32(a4)+20)
if a5==0{s=ac
goto q
}
a6=8512599
a7=8697487
dZ= *_i32(a,uint32(a5)+8)
d0=Fn37997(m,a6)
a=m.M
a8=Fn13251(m,dZ,a6,d0)
a=m.M
if a8==0{goto a8
}
d1= *_i32(a,uint32(a8))
d2=Fn37997(m,a7)
a=m.M
d3=Fn13251(m,d1,a7,d2)
a=m.M
O=d3
a9:if O==0{s=ac
goto q
}
d4=int32(*_u8(a,uint32(O)+8))
if d4!=6{goto ba
}
ba= *_i32(a,uint32(O))
d9= *_i32(a,uint32(ba)+16)
ea=int32(*_u8(a,uint32(l3)+4))
eb=Fn11290(m,ba+20,d9,b+432,int32(uint32(ea)>>2)&1,N)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
s=eb
q:P=1
ed= *_i32(a,uint32(l0))
if ed!=23673692{i=P
goto m
}
bb= *_i32(a,uint32(l0)+116)
if bb==0{i=P
goto m
}
bc= *_i32(a,uint32(bb)+20)
if bc==0{i=P
goto m
}
bd=8512599
be=8465673
ee= *_i32(a,uint32(bc)+8)
ef=Fn37997(m,bd)
a=m.M
bf=Fn13251(m,ee,bd,ef)
a=m.M
if bf==0{goto bb
}
eg= *_i32(a,uint32(bf))
eh=Fn37997(m,be)
a=m.M
ei=Fn13251(m,eg,be,eh)
a=m.M
aj=ei
bc:if aj==0{i=P
goto m
}
ej=Fn13668(m,aj)
a=m.M
ek=m.ExcPending
if ek!=0{goto a
}
if ej!=0{goto bd
}
bg=1
be:i=bg
m:ak= *_i32(a,uint32(l0))
if ak==23673692{e=i
goto h
}
if ak==23673764{e=i
goto h
}
if ak==23673728{e=i
goto h
}
bh= *_i32(a,uint32(l0)+116)
if bh==0{e=i
goto h
}
bi= *_i32(a,uint32(bh)+20)
if bi==0{e=i
goto h
}
bj=8512599
bk=8424214
el= *_i32(a,uint32(bi)+8)
em=Fn37997(m,bj)
a=m.M
bl=Fn13251(m,el,bj,em)
a=m.M
if bl==0{goto bf
}
en= *_i32(a,uint32(bl))
eo=Fn37997(m,bk)
a=m.M
ep=Fn13251(m,en,bk,eo)
a=m.M
al=ep
bg:if al==0{e=i
goto h
}
eq=Fn13668(m,al)
a=m.M
er=m.ExcPending
if er!=0{goto a
}
if eq!=0{goto bh
}
bm=i
bi:e=bm
h:am= *_i32(a,uint32(l0))
if am==23673692{goto i
}
if am==23673764{goto i
}
if am==23673728{goto i
}
bn= *_i32(a,uint32(l0)+116)
if bn==0{goto i
}
bo= *_i32(a,uint32(bn)+20)
if bo==0{goto i
}
bp=8512599
bq=8667860
es= *_i32(a,uint32(bo)+8)
et=Fn37997(m,bp)
a=m.M
br=Fn13251(m,es,bp,et)
a=m.M
if br==0{goto bj
}
eu= *_i32(a,uint32(br))
ev=Fn37997(m,bq)
a=m.M
ew=Fn13251(m,eu,bq,ev)
a=m.M
x=ew
bk:if x==0{goto i
}
ex= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=ex|16
ey=int32(*_u8(a,uint32(x)+8))
if ey==4{goto bl
}
h7=Fn13641(m,x,0)
a=m.M
ez=m.ExcPending
if ez!=0{goto a
}
dr=h7
bm: *_u32(a,uint32(b)+328)=uint32(dr)
i:an= *_i32(a,uint32(l0))
if an==23673692{n=e
goto j
}
if an==23673764{n=e
goto j
}
if an==23673728{n=e
goto j
}
bs= *_i32(a,uint32(l0)+116)
if bs==0{n=e
goto j
}
bt= *_i32(a,uint32(bs)+20)
if bt==0{n=e
goto j
}
bu=8512599
bv=8877861
eA= *_i32(a,uint32(bt)+8)
eB=Fn37997(m,bu)
a=m.M
bw=Fn13251(m,eA,bu,eB)
a=m.M
if bw==0{goto bn
}
eC= *_i32(a,uint32(bw))
eD=Fn37997(m,bv)
a=m.M
eE=Fn13251(m,eC,bv,eD)
a=m.M
ao=eE
bo:if ao==0{n=e
goto j
}
eF=Fn13668(m,ao)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
if eF!=0{goto bp
}
bx=e
bq:n=bx
j:ap= *_i32(a,uint32(l0))
if ap==23673692{goto c
}
if ap==23673764{goto c
}
if ap==23673728{goto c
}
by= *_i32(a,uint32(l0)+116)
if by==0{goto c
}
bz= *_i32(a,uint32(by)+20)
if bz==0{goto z
}
bA=8512599
bB=8949159
eH= *_i32(a,uint32(bz)+8)
eI=Fn37997(m,bA)
a=m.M
bC=Fn13251(m,eH,bA,eI)
a=m.M
if bC==0{goto br
}
eJ= *_i32(a,uint32(bC))
eK=Fn37997(m,bB)
a=m.M
eL=Fn13251(m,eJ,bB,eK)
a=m.M
y=eL
bs:if y==0{goto z
}
eM= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=eM|2
eN=int32(*_u8(a,uint32(y)+8))
if eN==4{goto bt
}
h9=Fn13641(m,y,0)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
ds=h9
bu: *_u32(a,uint32(b)+340)=uint32(ds)
z:bD= *_i32(a,uint32(l0)+116)
if bD==0{goto c
}
bE= *_i32(a,uint32(bD)+20)
if bE==0{goto A
}
bF=8512599
bG=8784475
eP= *_i32(a,uint32(bE)+8)
eQ=Fn37997(m,bF)
a=m.M
bH=Fn13251(m,eP,bF,eQ)
a=m.M
if bH==0{goto bv
}
eR= *_i32(a,uint32(bH))
eS=Fn37997(m,bG)
a=m.M
eT=Fn13251(m,eR,bG,eS)
a=m.M
z=eT
bw:if z==0{goto A
}
eU= *_i32(a,uint32(b)+320)
*_i32(a,uint32(b)+320)=eU|8
eV=int32(*_u8(a,uint32(z)+8))
if eV==4{goto bx
}
ib=Fn13641(m,z,0)
a=m.M
eW=m.ExcPending
if eW!=0{goto a
}
dt=ib
by: *_u32(a,uint32(b)+348)=uint32(dt)
A:bI= *_i32(a,uint32(l0)+116)
if bI==0{goto c
}
bJ= *_i32(a,uint32(bI)+20)
if bJ==0{goto c
}
bK=8512599
bL=8494241
eX= *_i32(a,uint32(bJ)+8)
eY=Fn37997(m,bK)
a=m.M
bM=Fn13251(m,eX,bK,eY)
a=m.M
if bM==0{goto bz
}
eZ= *_i32(a,uint32(bM))
e0=Fn37997(m,bL)
a=m.M
e1=Fn13251(m,eZ,bL,e0)
a=m.M
A=e1
bA:if A==0{goto c
}
e2= *_i32(a,uint32(b)+320)
bN=4
*_i32(a,uint32(b)+320)=e2|bN
e3=int32(*_u8(a,uint32(A)+8))
if e3==bN{goto bB
}
id=Fn13641(m,A,0)
a=m.M
e4=m.ExcPending
if e4!=0{goto a
}
du=id
bC: *_u32(a,uint32(b)+344)=uint32(du)
c:e5=int32(*_u16(a,uint32(b)+64))
e6= *_i32(a,uint32(l0))
if e6==23673692{goto bD
}
bO=6
bE:e7= *_i32(a,uint32(l3))
e8= *_i32(a,uint32(l3)+16)
e9=int32(*_u8(a,uint32(l3)+4))
fa=int32(*_u16(a,uint32(b)+432))
fb= *_i32(a,uint32(b)+320)
if fb!=0{goto bF
}
bP=0
bG:bQ=Fn10947(m,w,e5,bO,base.B2i32(e7==4),e8,e9<<29>>31&N,b+60,s,fa,n,bP)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
*_i32(a,uint32(h))=bQ
fd= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l3)+68)=fd
Fn11415(m,w)
a=m.M
fe=m.ExcPending
if fe!=0{goto a
}
bR= -1
if bQ==bR{goto bH
}
aq=0
bI:if s==0{t=aq
goto B
}
Fn11415(m,s)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
t=aq
B:if t<0{k=t
goto d
}
fg= *_i32(a,uint32(l3))
if fg!=4{k=t
goto d
}
fh= *_i32(a,uint32(b)+60)
if fh!=26{k=t
goto d
}
k=1
d: *_i32(a,uint32(l3)+64)=k
Y=0
goto n
a5:if ae==23673728{goto bJ
}
aZ=5
bK:K=Fn14016(m,3,aZ,0)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
*_i32(a,uint32(h))=K
if K== -1{goto bL
}
a1=0
base.MemoryFill(m,b- -64,a1,int32(112))
dG=3
*_u16(a,uint32(b)+64)=uint16(dG)
af= *_i32(a,uint32(l3)+8)
ag= *_i32(a,uint32(l3)+12)
if ag==a1{goto bM
}
dH=int32(*_u8(a,uint32(af)))
if dH!=0{goto bN
}
L=108
bO:if uint32(ag)<=uint32(L){v=ag
ah=K
ai=af
goto C
}
*_i32(a,uint32(l3)+12)=L
*_i32(a,uint32(b))=L
a2=0
Fn11193(m,l0,a2,8,a2,19,9040716,b)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
dJ= *_i32(a,uint32(h))
dK= *_i32(a,uint32(l3)+12)
dL= *_i32(a,uint32(l3)+8)
v=dK
ah=dJ
ai=dL
C:if v!=0{goto bP
}
bQ:dM= *_i32(a,uint32(l3))
dN= *_i32(a,uint32(l3)+16)
a3=60
dO=int32(*_u8(a,uint32(l3)+4))
dP=Fn10943(m,ah,b- -64,v+2,base.B2i32(dM==4),dN,(l3+a3)&(dO<<29>>31),b+a3)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
dR= *_i32(a,uint32(b)+60)
*_i32(a,uint32(l3)+68)=dR
t=dP
goto B
bJ:aZ=6
goto bK
a:return 0
bL:dD=int32(*_u8(a,uint32(l3)+4))
if dD&4!=0{goto bR
}
bS:k= -1
goto d
bR:a0=0
dE=Fn13852(m,a0,8511399,a0)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
*_i32(a,uint32(l3)+60)=dE
goto bS
bM:v=0
ah=K
ai=af
goto C
bN:L=107
goto bO
bP:base.MemoryCopy(m,b- -64|2,ai,v)
goto bQ
a6:k= -1
goto d
a7:Fn11415(m,w)
a=m.M
dY=m.ExcPending
if dY!=0{goto a
}
k= -1
goto d
a8:O=0
goto a9
ba:d5=int32(*_u8(a,uint32(l3)+4))
if d5&4!=0{goto bT
}
bU:Fn11415(m,w)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
k= -1
goto d
bT:a9=0
d6=Fn13852(m,a9,9467407,a9)
a=m.M
d7=m.ExcPending
if d7!=0{goto a
}
*_i32(a,uint32(N))=d6
goto bU
bb:aj=0
goto bc
bd:bg=5
goto be
bf:al=0
goto bg
bh:bm=i|32
goto bi
bj:x=0
goto bk
bl:h6= *_i64(a,uint32(x))
dr=h6
goto bm
bn:ao=0
goto bo
bp:bx=e|128
goto bq
br:y=0
goto bs
bt:h8= *_i64(a,uint32(y))
ds=h8
goto bu
bv:z=0
goto bw
bx:ia= *_i64(a,uint32(z))
dt=ia
goto by
bz:A=0
goto bA
bB:ic= *_i64(a,uint32(A))
du=ic
goto bC
bD:bO=5
goto bE
bF:bP=b+320
goto bG
bH:aq=bR
goto bI
U:if ar==23673728{goto bV
}
bS=5
bW:Q=Fn14016(m,3,bS,0)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
*_i32(a,uint32(h))=Q
as= -1
if Q==as{goto bX
}
bU=0
base.MemoryFill(m,b+320,bU,int32(112))
fq=3
*_u16(a,uint32(b)+320)=uint16(fq)
at= *_i32(a,uint32(l3)+8)
au= *_i32(a,uint32(l3)+12)
if au==bU{goto bY
}
fr=int32(*_u8(a,uint32(at)))
if fr!=0{goto bZ
}
R=108
b0:if uint32(au)<=uint32(R){B=au
av=Q
aw=at
goto D
}
*_i32(a,uint32(l3)+12)=R
*_i32(a,uint32(b)+48)=R
bV=0
Fn11193(m,l0,bV,8,bV,19,9040716,b+48)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft= *_i32(a,uint32(h))
fu= *_i32(a,uint32(l3)+12)
fv= *_i32(a,uint32(l3)+8)
B=fu
av=ft
aw=fv
D:if B!=0{goto b1
}
b2:bW=Fn14020(m,av,b+320,B+2)
a=m.M
fw=m.ExcPending
if fw!=0{goto a
}
if bW!= -1{q=bW
goto g
}
fx=int32(*_u8(a,uint32(l3)+4))
if fx&4!=0{goto b3
}
b4:q= -1
goto g
bV:bS=6
goto bW
bX:fj=int32(*_u8(a,uint32(l3)+4))
if fj&4==0{q=as
goto g
}
fk= *_i32(a,uint32(l0))
fl= *(*int32)(unsafe.Add(a,_consts[55]))
fm=Fn10949(m,fl,b- -64,256)
a=m.M
fn=m.ExcPending
if fn!=0{goto a
}
*_i32(a,uint32(b)+20)=fm
if fk==23673728{goto b5
}
bT=8780775
b6: *_i32(a,uint32(b)+16)=bT
fo=Fn13852(m,0,8611540,b+16)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
*_i32(a,uint32(l3)+60)=fo
q=as
goto g
b5:bT=9844351
goto b6
bY:B=0
av=Q
aw=at
goto D
bZ:R=107
goto b0
b1:base.MemoryCopy(m,b+320|2,aw,B)
goto b2
b3:fy= *(*int32)(unsafe.Add(a,_consts[55]))
fz=Fn10949(m,fy,b- -64,256)
a=m.M
fA=m.ExcPending
if fA!=0{goto a
}
*_i32(a,uint32(b)+32)=fz
fB=Fn13852(m,0,8635152,b+32)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
*_i32(a,uint32(l3)+60)=fB
goto b4
V:q= -1
goto g
W:Fn11415(m,S)
a=m.M
fJ=m.ExcPending
if fJ!=0{goto a
}
q= -1
goto g
X:u=1
goto k
Y:T=0
goto Z
aa:b3=25
goto ab
ac:ay=0
goto ad
ae:b9=l|2
goto af
ag:az=0
goto ah
aj:aA=0
goto ak
al:ck=p|4
goto am
an:C=0
goto ao
ap:ie= *_i64(a,uint32(C))
dv=ie
goto aq
ar:aD=0
goto as
at:cv=j|128
goto au
av:D=0
goto aw
ax:ih= *_i64(a,uint32(D))
dw=ih
goto ay
az:E=0
goto aA
aB:ij= *_i64(a,uint32(E))
dx=ij
goto aC
aD:F=0
goto aE
aF:il= *_i64(a,uint32(F))
dy=il
goto aG
aH:aF=5
goto aI
aJ:f=b+432
goto aK
aL:c8= -1
goto a2
aM:aO=0
goto aP
w:cR=8
gZ=(cO<<(uint(cR)%32)|int32(uint32(cO)>>(uint(cR)%32)))&65535
*_u16(a,uint32(U)+2)=uint16(gZ)
d=Fn14016(m,cP,aF,0)
a=m.M
g0=m.ExcPending
if g0!=0{goto a
}
if d== -1{W=aI
goto x
}
if g&64!=0{goto b7
}
b8:if g&8!=0{goto b9
}
ca:if g&2!=0{goto cb
}
cc:if g&aH!=0{goto cd
}
ce:if g&32!=0{goto cf
}
cg:if g&128!=0{goto ch
}
ci:if f==0{goto E
}
cS= *_i32(a,uint32(f))
if cS&16!=0{goto cj
}
aK=cS
ck:if aK&2!=0{goto cl
}
aL=aK
cm:if aL&8!=0{goto cn
}
aM=aL
co:if aM&4!=0{goto cp
}
aN=aM
cq:if aN&32!=0{goto cr
}
cY=aN
cs:if cY&64==0{goto E
}
ht=Fn14030(m,d,2147483647,7,f+16,4)
a=m.M
hu=m.ExcPending
if hu!=0{goto a
}
E:hv=Fn14020(m,d,U,cQ)
a=m.M
hw=m.ExcPending
if hw!=0{goto a
}
if hv!= -1{aS=d
goto y
}
hx= *(*int32)(unsafe.Add(a,_consts[55]))
hy=Fn14042(m,d)
a=m.M
W=hx
goto x
aO:cQ=16
goto w
b7:g1=Fn14030(m,d,2147483647,2,c+8,4)
a=m.M
g2=m.ExcPending
if g2!=0{goto a
}
goto b8
b9: *_i32(a,uint32(c)+16)=int32(uint32(g)>>(uint(aH)%32))&1
g3=Fn14030(m,d,41,26,c+16,4)
a=m.M
g4=m.ExcPending
if g4!=0{goto a
}
goto ca
cb:g5=Fn14030(m,d,2147483647,15,c+8,4)
a=m.M
g6=m.ExcPending
if g6!=0{goto a
}
goto cc
cd:g7=Fn14030(m,d,2147483647,6,c+8,4)
a=m.M
g8=m.ExcPending
if g8!=0{goto a
}
goto ce
cf:g9=Fn14030(m,d,6,1,c+8,4)
a=m.M
ha=m.ExcPending
if ha!=0{goto a
}
goto cg
ch:hb=Fn14030(m,d,2147483647,9,c+8,4)
a=m.M
hc=m.ExcPending
if hc!=0{goto a
}
goto ci
cj:V= *_i32(a,uint32(f)+8)
hd=base.B2i32(0<V)
*_i32(a,uint32(c)+16)=hd
cT=65535
if cT<=V{goto ct
}
cU=V
cu:if 0<V{goto cv
}
cV=0
cw: *_i32(a,uint32(c)+20)=cV
he=Fn14030(m,d,2147483647,13,c+16,8)
a=m.M
hf=m.ExcPending
if hf!=0{goto a
}
hg= *_i32(a,uint32(f))
aK=hg
goto ck
ct:cU=cT
goto cu
cv:cV=cU&65535
goto cw
cl:cW=4
hh=Fn14030(m,d,6,cW,f+20,cW)
a=m.M
hi=m.ExcPending
if hi!=0{goto a
}
hj= *_i32(a,uint32(f))
aL=hj
goto cm
cn:hk=Fn14030(m,d,6,5,f+28,4)
a=m.M
hl=m.ExcPending
if hl!=0{goto a
}
hm= *_i32(a,uint32(f))
aM=hm
goto co
cp:cX=6
hn=Fn14030(m,d,cX,cX,f+24,4)
a=m.M
ho=m.ExcPending
if ho!=0{goto a
}
hp= *_i32(a,uint32(f))
aN=hp
goto cq
cr:hq=Fn14030(m,d,2147483647,8,f+12,4)
a=m.M
hr=m.ExcPending
if hr!=0{goto a
}
hs= *_i32(a,uint32(f))
cY=hs
goto cs
aQ: *_i32(a,uint32(cM))=aO
goto aR
aS:base.MemoryCopy(m,aP,aQ,int32(1023))
hz=0
*_u8(a,uint32(c+1039))=uint8(hz)
c3=68
goto aV
aT:base.MemoryCopy(m,aP,aQ,c2)
goto aU
aW:aR=8646096
goto aX
aY:base.MemoryCopy(m,c4,aR,H)
goto aZ
a0:c6=c5
aT=G+4
cx:Fn11415(m,c6)
a=m.M
hC=m.ExcPending
if hC!=0{goto a
}
c7= *_i32(a,uint32(aT))
if c7!=0{c6=c7
aT=aT+4
goto cx
}
goto a1
a3:da=c9
goto a4
J:aU=0
goto K
L:hN= *_i32(a,uint32(di)+20)
dj=hN
goto M
N:J=0
goto O
P:in= *_i64(a,uint32(J))
dz=in
goto Q
R:hY= *_i32(a,uint32(l3)+44)
if hY!=0{goto cy
}
dq= -1
cz:aY=dq
goto s
cy:dq=0
goto cz
S:h3= *_i32(a,uint32(X))
*_i32(a,uint32(X))=h3+1
goto T
}
func Fn12021(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var cO,cP,cQ,b,cR,aF,cS,cT,cU,cV,ad,cW,aG,R,ae,aH int32
var aI,cX,cY,cZ,c0,aJ,c1,B,c2,c3,c4,c5,c6,c7,c8,aK int32
var aL,c9,da,o,c,aM,C,db,dc,dd,aN,af,d,aO,de,df int32
var dg,D,dh,aP,di,dj,dk,dl,dm,dn,E,do,aQ,dp,dq,dr int32
var S,ds,aR,dt,du,aS,aT,aU,ag,dv,ah,dw,dx,s,aV,dy int32
var aW,aX,F,p,dz,q,ai,aY,j,aZ,aj,a0,dA,ak,a1,dB int32
var a2,a3,dC,dD,a4,dE,dF,dG,dH,dI,dJ,h,dK,dL,a5,al int32
var dM,dN,a6,dO,a7,dP,x,dQ,dR,dS,dT,dU,dV,T,U,dW int32
var a8,dX,a9,am,g,ba,bb,dY,dZ,G,bc,d0,bd,d1,d2,be int32
var d3,d4,bf,d5,d6,d7,bg,bh,d8,bi,bj,y,an,ao,ap,bk int32
var d9,bl,bm,ea,eb,ec,bn,ed,ee,ef,eg,bo,eh,H,ei,ej int32
var ek,el,em,t,aq,en,bp,eo,bq,ep,br,eq,ar,bs,er,I int32
var es,et,eu,as,bt,J,bu,ev,bv,ew,bw,ex,ey,bx,ez,at int32
var eA,eB,k,by,eC,bz,bA,eD,eE,eF,bB,eG,eH,eI,eJ,eK int32
var K,eL,bC,eM,eN,eO,au,bD,eP,bE,eQ,eR,bF,eS,eT,eU int32
var eV,eW,f,eX,av,eY,eZ,e0,bG,bH,u,e1,V,W,z,e2 int32
var e3,bI,e4,e5,bJ,aw,bK,e6,bL,bM,bN,bO,v,bP,bQ,X int32
var bR,bS,bT,bU,ax,bV,bW,bX,bY,ay,bZ,b0,b1,L,b2,b3 int32
var b4,e7,Y,b5,b6,az,aA,b7,b8,b9,ca,cb,i,cc,r,cd int32
var ce,aB,e8,e9,cf,fa,fb,fc,fd,fe,ff,fg,aC,fh,fi,fj int32
var fk,fl,fm,cg,fn,ch,fo,Z,fp,fq,fr,fs,ft,A,fu,ci int32
var N,cj,fv,ck,fw,cl,fx,fy,cm,fz,aD,fA,aa,fB,fC,cn int32
var fD,fE,fF,fG,fH,fI,fJ,co,fK,fL,fM,fN,fO,fP,cp,fQ int32
var fR,cq,fS,O,fT,cr,fU,fV,fW,fX,cs,fY,fZ,f0,ct,f1 int32
var f2,l,cu,f3,cv,cw,f4,f5,f6,cx,f7,f8,f9,ga,w,gb int32
var ab,gc,cy,gd,cz,ge,gf,aE,cA,P,cB,gg,cC,gh,cD,gi int32
var gj,cE,gk,ac,cF,gl,gm,cG,gn,cH,cI,gp,n,cJ,gq,cK int32
var cL,gr,gs,gt,cM,gu,gv,gw,gx,gy,Q,gz,cN,gA,gB,gC int32
var e int32
var gD,gE,gF,gG,gH,gI,gJ,gK int64
_,_,_,_,_,_,_,_,_,_,_,_=eB,eD,eH,eS,fh,fI,f2,f4,f8,gp,gr,gv
cO=m.G0
cP=m.G4
if cO-cP<65536{goto I
}
cQ=m.G0
b=cQ-48
m.G0=b
cR= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(cR)+8)=0
aF= -1
cS=int32(*(*uint8)(unsafe.Add(a,_consts[56])))
if cS!=1{e=aF
goto b
}
cT= *(*int32)(unsafe.Add(a,_consts[57]))
if cT!=0{goto J
}
cV= *(*int32)(unsafe.Add(a,_consts[58]))
if cV!=0{goto K
}
if l1==0{goto L
}
aG= *_i32(a,uint32(l1))
if aG!=0{o=l1
c=aG
goto M
}
R=l1
N:ae=0
*_i32(a,uint32(b)+8)=ae
aH=8
aI=l0+aH
cX= *_i32(a,uint32(l0)+32)
cY=Fn11607(m,aI,cX,ae,ae,R,b+aH)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
if cY==0{goto O
}
da= *_i32(a,uint32(R))
o=R
c=da
M:aM= *_i32(a,uint32(c)+4)
if aM&16==0{goto P
}
Q:db= *_i32(a,uint32(o)+8)
aN=aM
af=33685504
d=0
aO=db
R:if aN&2048==0{goto q
}
Fn12067(m,c)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
df= *(*int32)(unsafe.Add(a,_consts[58]))
if df==0{goto q
}
Fn11603(m,o)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
D=0
if d==D{e=D
goto b
}
dh= *_i32(a,uint32(d))
aP=dh-1
*_i32(a,uint32(d))=aP
if aP==0{goto S
}
dj= *_i32(a,uint32(d)+4)
if dj&-1008!=0{e=D
goto b
}
Fn13207(m,d)
a=m.M
dk=m.ExcPending
if dk!=0{goto a
}
e=D
b:m.G0=b+48
return e
I:base.Wasm_trap_unreachable()
for{}
J:Fn11491(m)
a=m.M
cU=m.ExcPending
if cU==0{e=aF
goto b
}
a:return 0
K:ad=0
if l1==ad{e=ad
goto b
}
Fn11603(m,l1)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
e=ad
goto b
L:R=b+24
goto N
O:c0= *(*int32)(unsafe.Add(a,_consts[58]))
if c0!=0{goto T
}
c1= *_i32(a,uint32(l0)+32)
B=Fn11604(m,aI,c1)
a=m.M
c2=m.ExcPending
if c2!=0{goto a
}
*_i32(a,uint32(b))=B
c3= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=c3
Fn13876(m,0,8634260,b)
a=m.M
c4=m.ExcPending
if c4!=0{goto a
}
c5= *_i32(a,uint32(b)+8)
Fn11415(m,c5)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
c7=int32(*_u8(a,uint32(B)+4))
if c7&64!=0{goto k
}
c8= *_i32(a,uint32(B))
aK=c8-1
*_i32(a,uint32(B))=aK
if aK!=0{goto k
}
aL=B
U:Fn11415(m,aL)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
k:e=0
goto b
T:aJ= *_i32(a,uint32(b)+8)
if aJ!=0{aL=aJ
goto U
}
goto k
V:dc= *_i32(a,uint32(C))
*_i32(a,uint32(C))=dc+1
dd= *_i32(a,uint32(c)+4)
aN=dd
af=33686280
d=C
aO=C
goto R
P:C= *_i32(a,uint32(o)+12)
if C!=0{goto V
}
goto Q
q:dl= *(*int32)(unsafe.Add(a,_consts[59]))
if uint32(b)<=uint32(dl){goto W
}
S= *_i32(a,uint32(l0)+36)
ds= *_i32(a,uint32(c)+44)
aR=S+ds+3
dt=int32(*_u8(a,uint32(c)))
if dt!=1{goto X
}
aU=aR
Y:ag=aU<<4
dv= *(*int32)(unsafe.Add(a,_consts[60]))
ah= *(*int32)(unsafe.Add(a,_consts[61]))
if uint32(dv-ah)<uint32(ag){goto Z
}
*(*int32)(unsafe.Add(a,_consts[61]))=ah+ag
s=ah
aV=af
aa: *_i32(a,uint32(s)+28)=S
*_i32(a,uint32(s)+24)=aV
*_i32(a,uint32(s)+16)=aO
*_i32(a,uint32(s)+12)=c
*_i32(a,uint32(b)+44)=s
dy= *_i32(a,uint32(l0)+36)
if dy!=0{goto ab
}
T=s
ac:U= *_i32(a,uint32(l0)+44)
if U==0{I=T
goto r
}
dW= *_i32(a,uint32(T)+28)
*_i32(a,uint32(b)+20)=dW+1
a8= *_i32(a,uint32(U)+20)
if a8==0{I=T
goto r
}
dX= *_i32(a,uint32(U)+16)
a9=0
am=a9
g=dX
ba=a8
bb=a9
ad:dY=int32(*_u8(a,uint32(U)+8))
if dY&4!=0{goto ae
}
dZ= *_i32(a,uint32(g)+24)
G=dZ
bc=g+32
af:d0=int32(*_u8(a,uint32(g)+8))
if d0==0{ar=am
goto s
}
if G!=0{goto ag
}
if am&1!=0{goto ah
}
d4= *(*int32)(unsafe.Add(a,_consts[60]))
bf= *(*int32)(unsafe.Add(a,_consts[61]))
if 17<=uint32(d4-bf){goto ai
}
d6= *_i32(a,uint32(b)+44)
d7= *_i32(a,uint32(b)+20)
bg=1
bh=Fn12104(m,d6,d7-bg,bg)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
*_i32(a,uint32(b)+44)=bh
bi=bh
aj:bj= *_i32(a,uint32(b)+20)
y=bi+bj<<4+32
an=bj
ak:ao=an-1
ap= *_i32(a,uint32(c)+20)
bk=base.B2i32(uint32(ao)<uint32(ap))
if bk==0{goto al
}
bl=ao
am:bm= *_i32(a,uint32(c)+28)
ea=int32(*_u8(a,uint32(bm+bl*20)+11))
if ea&6==0{goto t
}
eb=int32(*_u8(a,uint32(g)+8))
if eb==10{t=g
goto c
}
if bk==0{goto an
}
bn=ao
ao:ed=int32(*_u8(a,uint32(bm+bn*20)+11))
if ed&4!=0{t=g
goto c
}
ap:Fn12078(m,c,an)
a=m.M
ee=m.ExcPending
if ee!=0{goto a
}
ef= *(*int32)(unsafe.Add(a,_consts[58]))
if ef!=0{goto f
}
eg=int32(*_u8(a,uint32(g)+9))
if eg!=0{goto aq
}
ar:H=Fn11437(m)
a=m.M
ei=m.ExcPending
if ei!=0{goto a
}
*_i64(a,uint32(H))=111669149697
gE= *_i64(a,uint32(g))
ej= *_i32(a,uint32(g)+8)
*_i32(a,uint32(H)+24)=0
*_i32(a,uint32(H)+16)=ej
*_i64(a,uint32(H)+8)=gE
*_i32(a,uint32(y)+8)=778
*_i32(a,uint32(y))=H
u:if G!=0{ar=1
goto s
}
bq= *_i32(a,uint32(b)+44)
ep= *_i32(a,uint32(bq)+28)
br=1
*_i32(a,uint32(bq)+28)=ep+br
eq= *_i32(a,uint32(b)+20)
*_i32(a,uint32(b)+20)=eq+br
ar=0
s:bs=ba-1
if bs!=0{am=ar
g=bc
ba=bs
bb=G
goto ad
}
er= *_i32(a,uint32(b)+44)
I=er
r:es=int32(*_u8(a,uint32(I)+27))
if es&4==0{goto v
}
*_i32(a,uint32(I)+32)=0
et=Fn12110(m,I)
a=m.M
eu=m.ExcPending
if eu!=0{goto a
}
if et!= -1{goto v
}
as= *_i32(a,uint32(b)+44)
bt= *_i32(a,uint32(as)+28)
if bt!=0{goto as
}
at=as
at:eA=int32(*_u8(a,uint32(at)+26))
if eA&4!=0{goto au
}
*(*int32)(unsafe.Add(a,_consts[61]))=at
g:Fn11603(m,o)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
K=0
if d==K{e=K
goto b
}
eL= *_i32(a,uint32(d))
bC=eL-1
*_i32(a,uint32(d))=bC
if bC==0{goto av
}
eN= *_i32(a,uint32(d)+4)
if eN&-1008!=0{e=K
goto b
}
Fn13207(m,d)
a=m.M
eO=m.ExcPending
if eO!=0{goto a
}
e=K
goto b
S:Fn13596(m,d)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
e=D
goto b
W:Fn12081(m)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
Fn11603(m,o)
a=m.M
dn=m.ExcPending
if dn!=0{goto a
}
E=0
if d==E{e=E
goto b
}
do= *_i32(a,uint32(d))
aQ=do-1
*_i32(a,uint32(d))=aQ
if aQ==0{goto aw
}
dq= *_i32(a,uint32(d)+4)
if dq&-1008!=0{e=E
goto b
}
Fn13207(m,d)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
e=E
goto b
aw:Fn13596(m,d)
a=m.M
dp=m.ExcPending
if dp!=0{goto a
}
e=E
goto b
X:du= *_i32(a,uint32(c)+60)
aS= *_i32(a,uint32(c)+20)
if uint32(aS)<uint32(S){goto ax
}
aT=S
ay:aU=du+aR-aT
goto Y
ax:aT=aS
goto ay
Z:dw=Fn12045(m,ag)
a=m.M
dx=m.ExcPending
if dx!=0{goto a
}
s=dw
aV=af|262144
goto aa
f:aE= *_i32(a,uint32(b)+44)
cA= *_i32(a,uint32(aE)+28)
if cA!=0{goto az
}
ac=aE
aA:cF= *_i32(a,uint32(ac)+24)
if cF&134217728!=0{goto aB
}
cH=ac
cI=cF
aC:if cI&262144!=0{goto aD
}
*(*int32)(unsafe.Add(a,_consts[61]))=cH
h:Fn11603(m,o)
a=m.M
gy=m.ExcPending
if gy!=0{goto a
}
Q=0
if d==Q{e=Q
goto b
}
gz= *_i32(a,uint32(d))
cN=gz-1
*_i32(a,uint32(d))=cN
if cN==0{goto aE
}
gB= *_i32(a,uint32(d)+4)
if gB&-1008!=0{e=Q
goto b
}
Fn13207(m,d)
a=m.M
gC=m.ExcPending
if gC!=0{goto a
}
e=Q
goto b
ab:aW= *_i32(a,uint32(l0)+40)
aX=0
F=aX
p=aX
aF:dz= *_i32(a,uint32(b)+44)
q=dz+F
ai=p+1
aY= *_i32(a,uint32(l0)+28)
j=aY+F
aZ=j+8
aj=int32(*_u8(a,uint32(aZ)))
if aj==0{goto aG
}
ak= *_i32(a,uint32(c)+20)
a1=base.B2i32(uint32(p)<uint32(ak))
if a1==0{goto aH
}
a2=p
aI:a3= *_i32(a,uint32(c)+28)
dC=int32(*_u8(a,uint32(a3+a2*20)+11))
if dC&6==0{goto w
}
if aj==10{h=j
goto d
}
if a1==0{goto aJ
}
a4=p
aK:dE=int32(*_u8(a,uint32(a3+a4*20)+11))
if dE&4!=0{h=j
goto d
}
aL:Fn12078(m,c,ai)
a=m.M
dF=m.ExcPending
if dF!=0{goto a
}
dG= *(*int32)(unsafe.Add(a,_consts[58]))
if dG==0{goto aM
}
dH= *_i32(a,uint32(b)+44)
*_i32(a,uint32(dH)+28)=p
goto f
aN:dV= *_i32(a,uint32(b)+44)
T=dV
goto ac
e:dU= *_i32(a,uint32(l0)+36)
if uint32(ai)<uint32(dU){F=F+16
p=ai
goto aF
}
goto aN
aG: *_i32(a,uint32(q+56))=0
a0= *_i32(a,uint32(b)+44)
dA= *_i32(a,uint32(a0)+24)
*_i32(a,uint32(a0)+24)=dA|67108864
goto e
aM:a6=F+aY
dO=int32(*_u8(a,uint32(a6+9)))
if dO!=0{goto aO
}
aP:x=Fn11437(m)
a=m.M
dQ=m.ExcPending
if dQ!=0{goto a
}
*_i64(a,uint32(x))=111669149697
dR= *_i32(a,uint32(a6+4))
dS= *_i32(a,uint32(aZ))
dT= *_i32(a,uint32(j))
*_i32(a,uint32(x)+24)=0
*_i32(a,uint32(x)+16)=dS
*_i32(a,uint32(x)+12)=dR
*_i32(a,uint32(x)+8)=dT
*_i32(a,uint32(q+56))=778
*_i32(a,uint32(q+48))=x
goto e
d:if aW==0{goto i
}
if 31<uint32(p){goto i
}
if int32(1)<<(uint(p)%32)&aW==0{goto i
}
dK=int32(*_u8(a,uint32(h)+8))
if dK==10{goto i
}
if h==j{goto aQ
}
i:dL= *_i32(a,uint32(h)+4)
a5= *_i32(a,uint32(h)+8)
al= *_i32(a,uint32(h))
*_i32(a,uint32(q+48))=al
*_i32(a,uint32(q+56))=a5
*_i32(a,uint32(q+52))=dL
if a5&65280==0{goto e
}
dM= *_i32(a,uint32(al))
*_i32(a,uint32(al))=dM+1
goto e
w:if aj!=10{h=j
goto d
}
dI=int32(*_u8(a,uint32(c)+6))
if dI&4!=0{h=j
goto d
}
dJ= *_i32(a,uint32(j))
h=dJ+8
goto d
aH:dB=int32(*_u8(a,uint32(c)+5))
if dB&64==0{goto w
}
a2=ak
goto aI
aJ:dD=int32(*_u8(a,uint32(c)+5))
if dD&64==0{goto aL
}
a4=ak
goto aK
aQ:gD= *_i64(a,uint32(h)+4)
dN= *_i32(a,uint32(h))
*_i32(a,uint32(q+48))=dN
*_i64(a,uint32(q+52))=gD
*_i32(a,uint32(h)+8)=0
goto e
aO:a7= *_i32(a,uint32(j))
dP= *_i32(a,uint32(a7))
*_i32(a,uint32(a7))=dP+1
goto aP
ae:G=bb
bc=g+16
goto af
ag: *_i64(a,uint32(b)+8)=0
bd=Fn12109(m,b+44,G,b+20,b+8)
a=m.M
d1=m.ExcPending
if d1!=0{goto a
}
if bd==0{goto f
}
d2= *_i32(a,uint32(b)+20)
y=bd
an=d2
goto ak
ah:be=0
Fn13876(m,be,8487536,be)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
goto f
ai: *(*int32)(unsafe.Add(a,_consts[61]))=bf+16
d5= *_i32(a,uint32(b)+44)
bi=d5
goto aj
c:aq= *_i32(a,uint32(t))
en= *_i32(a,uint32(t)+4)
bp= *_i32(a,uint32(t)+8)
*_i32(a,uint32(y)+8)=bp
*_i32(a,uint32(y)+4)=en
*_i32(a,uint32(y))=aq
if bp&65280==0{goto u
}
eo= *_i32(a,uint32(aq))
*_i32(a,uint32(aq))=eo+1
goto u
t:ek=int32(*_u8(a,uint32(g)+8))
if ek!=10{t=g
goto c
}
el=int32(*_u8(a,uint32(c)+6))
if el&4!=0{t=g
goto c
}
em= *_i32(a,uint32(g))
t=em+8
goto c
al:d9=int32(*_u8(a,uint32(c)+5))
if d9&64==0{goto t
}
bl=ap
goto am
an:ec=int32(*_u8(a,uint32(c)+5))
if ec&64==0{goto ap
}
bn=ap
goto ao
aq:bo= *_i32(a,uint32(g))
eh= *_i32(a,uint32(bo))
*_i32(a,uint32(bo))=eh+1
goto ar
v:au= *_i32(a,uint32(c)+4)
if au&4194304!=0{goto aR
}
bF=au
aS:if bF&262144!=0{goto aT
}
aU:eS=28089396
eT= *(*int32)(unsafe.Add(a,_consts[62]))
*(*int32)(unsafe.Add(a,_consts[62]))=0
eU=int32(*_u8(a,uint32(c)))
if eU==2{goto aV
}
fg= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(fg)+8)=1
aC= *_i32(a,uint32(b)+44)
fh=28089392
fi= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(aC)+32)=fi
*(*int32)(unsafe.Add(a,_consts[63]))=aC
fj= *(*int32)(unsafe.Add(a,_consts[64]))
if fj!= -1{goto aW
}
aX:fl= *_i32(a,uint32(b)+44)
fm= *_i32(a,uint32(l0)+24)
cg= *(*int32)(unsafe.Add(a,_consts[65]))
if cg!=0{goto aY
}
fn= *_i32(a,uint32(c)+56)
ch=fn
aZ:m.T0[ch].(func(*base.Module,int32,int32))(m,fl,fm)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
Z= *_i32(a,uint32(b)+44)
fp= *(*int32)(unsafe.Add(a,_consts[64]))
if fp== -1{A=Z
goto x
}
fq= *(*int32)(unsafe.Add(a,_consts[66]))
if Z!=fq{A=Z
goto x
}
fr= *_i32(a,uint32(l0)+24)
Fn13609(m,Z,fr)
a=m.M
fs=m.ExcPending
if fs!=0{goto a
}
ft= *_i32(a,uint32(b)+44)
A=ft
x:fu= *_i32(a,uint32(A)+32)
*(*int32)(unsafe.Add(a,_consts[63]))=fu
ci= *_i32(a,uint32(A)+28)
if ci!=0{goto a0
}
aD=A
a1:fA=int32(*_u8(a,uint32(aD)+27))
if fA&8==0{goto l
}
aa= *_i32(a,uint32(aD)+44)
fB=int32(*_u8(a,uint32(aa)+4))
if fB&64!=0{goto l
}
fC= *_i32(a,uint32(aa))
cn=fC-1
*_i32(a,uint32(aa))=cn
if cn!=0{goto l
}
Fn13315(m,aa)
a=m.M
fD=m.ExcPending
if fD!=0{goto a
}
l:fE= *(*int32)(unsafe.Add(a,_consts[58]))
if fE==0{goto y
}
fF= *_i32(a,uint32(l0)+24)
Fn13803(m,fF)
a=m.M
fG=m.ExcPending
if fG!=0{goto a
}
fH= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(fH)+8)=0
y:fI=28089438
fJ=int32(*(*uint8)(unsafe.Add(a,_consts[67])))
co=0
*(*uint8)(unsafe.Add(a,_consts[67]))=uint8(co)
if fJ&1==co{goto m
}
fK=int32(*(*uint8)(unsafe.Add(a,_consts[68])))
if fK==1{goto a2
}
fL= *(*int32)(unsafe.Add(a,_consts[57]))
if fL!=0{goto a3
}
cp= *(*int32)(unsafe.Add(a,_consts[69]))
if cp==0{goto m
}
fQ= *(*int32)(unsafe.Add(a,_consts[63]))
m.T0[cp].(func(*base.Module,int32))(m,fQ)
a=m.M
fR=m.ExcPending
if fR!=0{goto a
}
m:cq= *_i32(a,uint32(b)+44)
fS=int32(*_u8(a,uint32(cq)+26))
if fS&32==0{goto n
}
O= *_i32(a,uint32(cq)+16)
fT= *_i32(a,uint32(O))
cr=fT-1
*_i32(a,uint32(O))=cr
if cr==0{goto a4
}
fV= *_i32(a,uint32(O)+4)
if fV&-1008!=0{goto n
}
Fn13207(m,O)
a=m.M
fW=m.ExcPending
if fW!=0{goto a
}
n: *(*int32)(unsafe.Add(a,_consts[62]))=eT
if d==0{goto o
}
fX= *_i32(a,uint32(d))
cs=fX-1
*_i32(a,uint32(d))=cs
if cs==0{goto a5
}
fZ= *_i32(a,uint32(d)+4)
if fZ&-1008!=0{goto o
}
Fn13207(m,d)
a=m.M
f0=m.ExcPending
if f0!=0{goto a
}
o:ct= *_i32(a,uint32(b)+44)
f1=int32(*_u8(a,uint32(ct)+26))
if f1&4!=0{goto a6
}
*(*int32)(unsafe.Add(a,_consts[61]))=ct
j:w=0
gb= *(*int32)(unsafe.Add(a,_consts[58]))
if gb==w{e=w
goto b
}
ab= *(*int32)(unsafe.Add(a,_consts[63]))
if ab==0{goto a7
}
cy= *_i32(a,uint32(ab)+12)
if cy==0{e=w
goto b
}
gd=int32(*_u8(a,uint32(cy)))
if gd==1{e=w
goto b
}
cz= *_i32(a,uint32(ab))
ge=int32(*_u8(a,uint32(cz)+24))
if ge==149{e=w
goto b
}
*(*int32)(unsafe.Add(a,_consts[70]))=cz
*_i32(a,uint32(ab))=28089832
e=w
goto b
as:J=as+48
bu=bt
a8:ev=int32(*_u8(a,uint32(J+9)))
if ev==0{goto z
}
bv= *_i32(a,uint32(J))
ew= *_i32(a,uint32(bv))
bw=ew-1
*_i32(a,uint32(bv))=bw
if bw!=0{goto z
}
ex= *_i32(a,uint32(J))
Fn13802(m,ex)
a=m.M
ey=m.ExcPending
if ey!=0{goto a
}
z:bx=bu-1
if bx!=0{J=J+16
bu=bx
goto a8
}
ez= *_i32(a,uint32(b)+44)
at=ez
goto at
au:eB=28089384
k= *(*int32)(unsafe.Add(a,_consts[71]))
by= *_i32(a,uint32(k)+8)
*(*int32)(unsafe.Add(a,_consts[71]))=by
gF= *_i64(a,uint32(by))
*(*int64)(unsafe.Add(a,_consts[61]))=gF
eC= *_i32(a,uint32(k)+4)
bz=eC-k
if bz==16384{goto a9
}
bB= *(*int32)(unsafe.Add(a,_consts[72]))
if 31<uint32(bB){goto A
}
eG= *(*int32)(unsafe.Add(a,_consts[73]))
if bz!=eG{goto A
}
eH=28090640
eI= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(k)+8)=eI
*(*int32)(unsafe.Add(a,_consts[72]))=bB+1
*(*int32)(unsafe.Add(a,_consts[74]))=k
goto g
a9:bA= *(*int32)(unsafe.Add(a,_consts[75]))
if uint32(bA)<=31{goto ba
}
Fn11415(m,k)
a=m.M
eF=m.ExcPending
if eF!=0{goto a
}
goto g
ba:eD=28090648
eE= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(k)+8)=eE
*(*int32)(unsafe.Add(a,_consts[75]))=bA+1
*(*int32)(unsafe.Add(a,_consts[76]))=k
goto g
A:Fn11415(m,k)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto a
}
goto g
av:Fn13596(m,d)
a=m.M
eM=m.ExcPending
if eM!=0{goto a
}
e=K
goto b
aR:bD=c-48
eP= *_i32(a,uint32(bD))
*_i32(a,uint32(bD))=eP+1
bE= *_i32(a,uint32(b)+44)
eQ= *_i32(a,uint32(bE)+24)
*_i32(a,uint32(bE)+24)=eQ|au&12582912
eR= *_i32(a,uint32(c)+4)
bF=eR
goto aS
aT: *_i32(a,uint32(o))=0
goto aU
aV:eV= *(*int32)(unsafe.Add(a,_consts[77]))
eW= *_i32(a,uint32(l0)+24)
f= *_i32(a,uint32(b)+44)
eX= *(*int32)(unsafe.Add(a,_consts[63]))
*_i32(a,uint32(f)+32)=eX
av= *_i32(a,uint32(c)+36)
if av&1!=0{goto bb
}
if av!=0{goto B
}
bc:Fn12102(m,c)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
B: *_i32(a,uint32(f)+8)=eW
*_i32(a,uint32(f)+4)=0
bG= *_i32(a,uint32(c)+68)
*_i32(a,uint32(f))=bG
bH= *_i32(a,uint32(c)+4)
u= *_i32(a,uint32(f)+28)
e1= *_i32(a,uint32(c)+20)
if uint32(e1)<uint32(u){goto bd
}
if bH&256!=0{goto p
}
*_i32(a,uint32(f))=bG+u*28
p:Y= *_i32(a,uint32(c)+60)
if uint32(Y)<=uint32(u){goto C
}
b5=f+u<<4+48
b6=Y-u
az=b6&7
if az!=0{goto be
}
ca=b5
cb=b6
bf:if 4294967288<uint32(u-Y){goto C
}
i=ca
cc=cb
bg:r=0
*_i32(a,uint32(i+120))=r
*_i32(a,uint32(i+104))=r
*_i32(a,uint32(i+88))=r
*_i32(a,uint32(i+72))=r
*_i32(a,uint32(i+56))=r
*_i32(a,uint32(i+40))=r
*_i32(a,uint32(i+24))=r
cd=8
*_i32(a,uint32(i+cd))=r
ce=cc-cd
if ce!=0{i=i+128
cc=ce
goto bg
}
C:aB= *_i32(a,uint32(c)+36)
if aB&1!=0{goto bh
}
cf=aB
bi: *(*int32)(unsafe.Add(a,_consts[63]))=f
*_i32(a,uint32(f)+40)=cf
fa= *(*int32)(unsafe.Add(a,_consts[64]))
if fa!= -1{goto bj
}
bk:fd= *_i32(a,uint32(b)+44)
fe= *(*int32)(unsafe.Add(a,_consts[78]))
m.T0[fe].(func(*base.Module,int32))(m,fd)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
*(*int32)(unsafe.Add(a,_consts[77]))=eV
goto y
bb:eY= *(*int32)(unsafe.Add(a,_consts[79]))
eZ= *_i32(a,uint32(eY+av))
if eZ==0{goto bc
}
goto B
bd:if bH&262144!=0{goto p
}
V= *_i32(a,uint32(f)+28)
W= *_i32(a,uint32(f)+12)
z= *_i32(a,uint32(W)+20)
e2=int32(*_u8(a,uint32(W)+5))
if e2&1==0{goto bl
}
bm:bI=V<<4
e4= *_i32(a,uint32(W)+44)
e5= *_i32(a,uint32(W)+60)
bJ=e4+e5
if z==bJ{goto bn
}
bM=f+bI
bN=(bJ-z)<<4
if z+1==V{goto bo
}
bO=V-z
v=bM
bP=0
bQ=bO& -2
bp:X=v+bN
bR=40
bS=v+bR
bT= *_i32(a,uint32(bS))
*_i32(a,uint32(X+bR))=bT
bU=0
*_i32(a,uint32(bS))=bU
ax=32
gG= *_i64(a,uint32(v+ax))
*_i64(a,uint32(X+ax))=gG
bV=24
bW=v+bV
bX= *_i32(a,uint32(bW))
*_i32(a,uint32(X+bV))=bX
bY=16
gH= *_i64(a,uint32(v+bY))
*_i64(a,uint32(X+bY))=gH
*_i32(a,uint32(bW))=bU
ay=bX|(bP|bT)
bZ=v-ax
b0=bQ-2
if b0!=0{v=bZ
bP=ay
bQ=b0
goto bp
}
if bO&1==0{b4=ay
goto bq
}
b1=ay
L=bZ+32
br:b2=bN+L
b3= *_i32(a,uint32(L)+8)
*_i32(a,uint32(b2)+8)=b3
gI= *_i64(a,uint32(L))
*_i64(a,uint32(b2))=gI
*_i32(a,uint32(L)+8)=0
b4=b1|b3
bq:if b4&65280==0{goto D
}
bs:e7= *_i32(a,uint32(f)+24)
*_i32(a,uint32(f)+24)=e7|524288
D:goto p
bl:e3= *_i32(a,uint32(f))
*_i32(a,uint32(f))=e3+z*28
goto bm
bn:aw=f+bI+41
bK=z-V
bt:e6=int32(*_u8(a,uint32(aw)))
if e6!=0{goto bs
}
bL=bK+1
if bL!=0{aw=aw-16
bK=bL
goto bt
}
goto D
bo:b1=0
L=bM+32
goto br
be:aA=b5
b7=az
bu: *_i32(a,uint32(aA+8))=0
b8=aA+16
b9=b7-1
if b9!=0{aA=b8
b7=b9
goto bu
}
ca=b8
cb=Y-u-az
goto bf
bh:e8= *(*int32)(unsafe.Add(a,_consts[79]))
e9= *_i32(a,uint32(e8+aB))
cf=e9
goto bi
bj:fb= *_i32(a,uint32(b)+44)
Fn13608(m,fb)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
goto bk
aW:Fn13608(m,aC)
a=m.M
fk=m.ExcPending
if fk!=0{goto a
}
goto aX
aY:ch=cg
goto aZ
a0:N=A+48
cj=ci
bv:fv=int32(*_u8(a,uint32(N+9)))
if fv==0{goto E
}
ck= *_i32(a,uint32(N))
fw= *_i32(a,uint32(ck))
cl=fw-1
*_i32(a,uint32(ck))=cl
if cl!=0{goto E
}
fx= *_i32(a,uint32(N))
Fn13802(m,fx)
a=m.M
fy=m.ExcPending
if fy!=0{goto a
}
E:cm=cj-1
if cm!=0{N=N+16
cj=cm
goto bv
}
fz= *_i32(a,uint32(b)+44)
aD=fz
goto a1
a2:Fn12022(m)
a=m.M
gf=m.ExcPending
if gf!=0{goto a
}
base.Wasm_trap_unreachable()
for{}
a3:Fn11491(m)
a=m.M
fM=m.ExcPending
if fM!=0{goto a
}
fN= *_i32(a,uint32(l0)+24)
Fn13803(m,fN)
a=m.M
fO=m.ExcPending
if fO!=0{goto a
}
fP= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(fP)+8)=0
goto m
a4:Fn13596(m,O)
a=m.M
fU=m.ExcPending
if fU!=0{goto a
}
goto n
a5:Fn13596(m,d)
a=m.M
fY=m.ExcPending
if fY!=0{goto a
}
goto o
a6:f2=28089384
l= *(*int32)(unsafe.Add(a,_consts[71]))
cu= *_i32(a,uint32(l)+8)
*(*int32)(unsafe.Add(a,_consts[71]))=cu
gJ= *_i64(a,uint32(cu))
*(*int64)(unsafe.Add(a,_consts[61]))=gJ
f3= *_i32(a,uint32(l)+4)
cv=f3-l
if cv==16384{goto bw
}
cx= *(*int32)(unsafe.Add(a,_consts[72]))
if 31<uint32(cx){goto F
}
f7= *(*int32)(unsafe.Add(a,_consts[73]))
if cv!=f7{goto F
}
f8=28090640
f9= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(l)+8)=f9
*(*int32)(unsafe.Add(a,_consts[72]))=cx+1
*(*int32)(unsafe.Add(a,_consts[74]))=l
goto j
bw:cw= *(*int32)(unsafe.Add(a,_consts[75]))
if uint32(cw)<=31{goto bx
}
Fn11415(m,l)
a=m.M
f6=m.ExcPending
if f6!=0{goto a
}
goto j
bx:f4=28090648
f5= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(l)+8)=f5
*(*int32)(unsafe.Add(a,_consts[75]))=cw+1
*(*int32)(unsafe.Add(a,_consts[76]))=l
goto j
F:Fn11415(m,l)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto j
a7:Fn11965(m,0)
a=m.M
gc=m.ExcPending
if gc!=0{goto a
}
e=w
goto b
az:P=aE+48
cB=cA
by:gg=int32(*_u8(a,uint32(P+9)))
if gg==0{goto G
}
cC= *_i32(a,uint32(P))
gh= *_i32(a,uint32(cC))
cD=gh-1
*_i32(a,uint32(cC))=cD
if cD!=0{goto G
}
gi= *_i32(a,uint32(P))
Fn13802(m,gi)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
G:cE=cB-1
if cE!=0{P=P+16
cB=cE
goto by
}
gk= *_i32(a,uint32(b)+44)
ac=gk
goto aA
aB:gl= *_i32(a,uint32(ac)+44)
Fn12107(m,gl)
a=m.M
gm=m.ExcPending
if gm!=0{goto a
}
cG= *_i32(a,uint32(b)+44)
gn= *_i32(a,uint32(cG)+24)
cH=cG
cI=gn
goto aC
aD:gp=28089384
n= *(*int32)(unsafe.Add(a,_consts[71]))
cJ= *_i32(a,uint32(n)+8)
*(*int32)(unsafe.Add(a,_consts[71]))=cJ
gK= *_i64(a,uint32(cJ))
*(*int64)(unsafe.Add(a,_consts[61]))=gK
gq= *_i32(a,uint32(n)+4)
cK=gq-n
if cK==16384{goto bz
}
cM= *(*int32)(unsafe.Add(a,_consts[72]))
if 31<uint32(cM){goto H
}
gu= *(*int32)(unsafe.Add(a,_consts[73]))
if cK!=gu{goto H
}
gv=28090640
gw= *(*int32)(unsafe.Add(a,_consts[74]))
*_i32(a,uint32(n)+8)=gw
*(*int32)(unsafe.Add(a,_consts[72]))=cM+1
*(*int32)(unsafe.Add(a,_consts[74]))=n
goto h
bz:cL= *(*int32)(unsafe.Add(a,_consts[75]))
if uint32(cL)<=31{goto bA
}
Fn11415(m,n)
a=m.M
gt=m.ExcPending
if gt!=0{goto a
}
goto h
bA:gr=28090648
gs= *(*int32)(unsafe.Add(a,_consts[76]))
*_i32(a,uint32(n)+8)=gs
*(*int32)(unsafe.Add(a,_consts[75]))=cL+1
*(*int32)(unsafe.Add(a,_consts[76]))=n
goto h
H:Fn11415(m,n)
a=m.M
gx=m.ExcPending
if gx!=0{goto a
}
goto h
aE:Fn13596(m,d)
a=m.M
gA=m.ExcPending
if gA!=0{goto a
}
e=Q
goto b
}
func Fn14418(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var H,ev,b,aD,bS,ew,ex,bT,ey,ez,Q,u,bU,v,bV,w int32
var eA,R,bW,eB,bX,bY,S,bZ,T,b0,eC,eD,eE,x,y,I int32
var eF,U,eG,eH,b1,b2,aE,b3,V,b4,eI,eJ,eK,W,aF,aG int32
var eL,eM,eN,X,eO,eP,b5,aH,b6,Y,eQ,eR,eS,Z,eT,eU int32
var b7,b8,aI,b9,aa,ca,eV,eW,eX,ab,cb,cc,eY,ac,eZ,e0 int32
var cd,ce,aJ,cf,ad,cg,ch,ci,J,K,e1,e2,e3,c,d,ae int32
var g,z,L,aK,e4,af,e5,e6,cj,ck,aL,cl,ag,e7,e8,f int32
var aM,ah,e9,fa,fb,fc,ai,fd,fe,cm,cn,aN,co,aj,cp,ff int32
var fg,fh,aO,fi,A,aP,aQ,cq,fj,fk,aR,fl,ak,al,fm,fn int32
var fo,cr,fp,i,cs,aS,fq,fr,fs,ft,aT,fu,fv,fw,ct,fx int32
var am,fy,fz,cu,aU,cv,N,cw,cx,cy,fA,fB,fC,fD,fE,fF int32
var cz,fG,fH,cA,fI,cB,aV,cC,fJ,fK,fL,fM,cD,an,aW,fN int32
var aX,cE,aY,fO,fP,B,fQ,cF,aZ,fR,fS,fT,cG,cH,fU,a0 int32
var fV,ao,a1,a2,cI,cJ,cK,cL,fW,ap,cM,a3,cN,a4,fX,fY int32
var j,fZ,cO,a5,f0,f1,f2,f3,cP,cQ,cR,cS,cT,a6,cU,f4 int32
var f5,f6,cV,f7,aq,f8,cW,ar,a7,a8,cX,cY,cZ,c0,f9,as int32
var c1,a9,c2,ba,ga,gb,k,gc,c3,bb,gd,ge,gf,gg,c4,c5 int32
var c6,c7,c8,bc,c9,gh,gi,gj,da,bd,gk,db,dc,be,O,bf int32
var at,gl,gm,gn,gp,gq,gr,gs,gt,au,bg,gu,bh,dd,bi,gv int32
var gw,C,gx,de,bj,gy,gz,gA,df,dg,l,bk,gB,gC,n,gD int32
var dh,di,gE,dj,dk,gF,dl,bl,gG,gH,dm,gI,gJ,bm,bn,gK int32
var gL,gM,dn,do,gN,gO,bo,dp,dq,gP,gQ,gR,gS,gT,gU,gV int32
var gW,av,bp,gX,bq,dr,br,gY,gZ,D,g0,ds,bs,g1,g2,g3 int32
var dt,du,dv,g4,E,bt,bu,dw,g5,dx,g6,bv,dy,g7,dz,g8 int32
var bw,dA,g9,dB,ha,bx,dC,hb,dD,hc,by,hd,he,dE,hf,hg int32
var dF,hh,aw,bz,bA,dG,dH,dI,dJ,hi,ax,dK,bB,dL,bC,hj int32
var hk,o,hl,dM,bD,hm,hn,ho,hp,dN,dO,dP,dQ,dR,bE,dS int32
var hq,hr,hs,dT,ht,ay,bF,bG,dU,dV,dW,dX,hu,az,dY,bH int32
var dZ,bI,hv,hw,p,hx,d0,bJ,hy,hz,hA,hB,d1,d2,d3,d4 int32
var d5,bK,d6,hC,hD,hE,d7,hF,hG,hH,d8,d9,hI,ea,eb,h int32
var ec,hJ,q,F,aA,bL,aB,G,hK,bM,ed,bN,hL,hM,r,hN int32
var hO,hP,hQ,hR,hS,hT,hU,s,aC,bO,bP,ee,hV,hW,hX,ef int32
var eg,eh,hY,ei,hZ,t,e,h0,ej,ek,el,em,en,h1,h2,eo int32
var ep,eq,er,bQ int32
var h3,h4,bR,es,et,eu,h5,h6,h7,h8,h9,ia,ib,ic,id,ie int64
var ig,ih,ii,ij,P,ik,il int64
H=0
ev=m.G0
b=ev-144
m.G0=b
aD= *_i32(a,uint32(l0)+188)
bS=aD-24
ew= *_i32(a,uint32(bS))
if ew==H{goto u
}
ex= *_i32(a,uint32(aD-20))
if ex==0{goto u
}
bT=aD-12
h3= *_i64(a,uint32(bT))
ey= *_i32(a,uint32(bT)+8)
*_i32(a,uint32(l0)+40)=ey
*_i64(a,uint32(l0)+32)=h3
*_i32(a,uint32(l0)+28)=8415992
*_i32(a,uint32(l0))=3
*_i32(a,uint32(l0)+4)=9577262
h4= *_i64(a,uint32(l0)+112)
*_i64(a,uint32(l0)+16)=h4
ez= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+24)=ez
K:bQ=0
v:m.G0=b+144
return bQ
a:eo= *_i32(a,uint32(b)+104)
if eo!=0{goto L
}
M:ep=0
*_i32(a,uint32(b)+112)=ep
*_i64(a,uint32(b)+104)=0
eq= *_i32(a,uint32(b)+88)
if eq!=0{goto N
}
O: *_i32(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)=0
er= *_i32(a,uint32(b)+72)
if er!=0{goto P
}
Q:bQ=ep
goto v
d: *_i32(a,uint32(l0)+28)=8682883
*_i32(a,uint32(l0))=3
ik= *_i64(a,uint32(b)+128)
*_i64(a,uint32(l0)+32)=ik
h1= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+40)=h1
*_i32(a,uint32(l0)+4)=8813236
il= *_i64(a,uint32(y))
*_i64(a,uint32(l0)+16)=il
h2= *_i32(a,uint32(y)+8)
*_i32(a,uint32(l0)+24)=h2
goto a
R: *_i32(a,uint32(l0))=1
goto a
S: *_i32(a,uint32(l0))=1
goto a
u: *_i32(a,uint32(l0)+176)=1
Q=0
*_i32(a,uint32(bS))=Q
bR=0
*_i64(a,uint32(b)+108)=bR
*_i32(a,uint32(b)+96)=Q
*_i64(a,uint32(b)+88)=bR
*_i32(a,uint32(b)+80)=Q
*_i64(a,uint32(b)+72)=bR
*_i32(a,uint32(b)+68)=Q
u=Fn38022(m,16)
a=m.M
*_i32(a,uint32(b)+104)=u
if u!=0{goto T
}
*_i32(a,uint32(l0))=1
goto a
c:if J!=0{goto U
}
V:fA= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+24)=fA
ia= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+16)=ia
fB=Fn14423(m,l0,b+68,b+72,b+16,b+116)
a=m.M
fC=m.ExcPending
if fC!=0{goto b
}
if fB==0{goto a
}
fD= *_i32(a,uint32(l0)+84)
if fD==0{goto W
}
X:cz=0
Y:fG= *_i32(a,uint32(l0)+120)
fH= *_i32(a,uint32(b)+68)
if fG!=fH{goto w
}
cA=1
fI= *_i32(a,uint32(l0)+76)
cB=int32(*_u8(a,uint32(fI)))
switch cB{case 0:goto w
case 1,2,3,4,5,6,7,8:goto Z
case 9:aV=cA
goto x
default:}
if cB==32{aV=cA
goto x
}
Z:aV=0
x:if l1!=0{goto y
}
cC= *_i32(a,uint32(b)+88)
fJ=int32(*_u8(a,uint32(cC)))
if(aV|(cz|base.B2i32(fJ!=10)))&1!=0{goto y
}
fK= *_i32(a,uint32(b)+72)
fL=int32(*_u8(a,uint32(fK)))
if fL!=0{aq=cC
goto aa
}
fM= *_i32(a,uint32(b)+108)
cD= *_i32(a,uint32(b)+112)
if uint32(fM)<=uint32(cD+5){goto ab
}
a0=cD
ac: *_i32(a,uint32(b)+112)=a0+1
fV=32
*_u8(a,uint32(a0))=uint8(fV)
ad:f7= *_i32(a,uint32(b)+88)
aq=f7
aa: *_i32(a,uint32(b)+96)=aq
f8= *_i32(a,uint32(b)+92)
cW=f8-aq
if cW!=0{goto ae
}
af:ar=b+104
a7=b+72
a8= *_i32(a,uint32(a7))
cX= *_i32(a,uint32(z))
if a8!=cX{goto ag
}
ah:da=1
ai:if da==0{goto aj
}
bd= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+80)=bd
gk= *_i32(a,uint32(b)+76)
db=gk-bd
if db!=0{goto ak
}
al:dc= *_i32(a,uint32(l0)+76)
be=int32(*_u8(a,uint32(dc)))
O=dc
bf=be
am:at=bf&255
if at!=194{goto an
}
gn=int32(*_u8(a,uint32(O)+1))
if gn!=133{goto e
}
z:gp= *_i32(a,uint32(l0)+84)
if uint32(gp)<=1{goto ao
}
ap:gs= *_i32(a,uint32(b)+92)
gt= *_i32(a,uint32(b)+96)
if uint32(gt+5)<uint32(gs){goto A
}
au=b+88
bg=1
gu= *_i32(a,uint32(ae))
bh= *_i32(a,uint32(au))
dd=(gu-bh)<<(uint(bg)%32)
if uint32(dd)<=uint32(bg){goto aq
}
bi=dd
ar:if bh!=0{goto as
}
gw=Fn38022(m,bi)
a=m.M
C=gw
at:if C==0{goto au
}
gx= *_i32(a,uint32(ae))
de= *_i32(a,uint32(au))
bj=gx-de
if bj!=0{goto av
}
aw:gy= *_i32(a,uint32(g))
*_i32(a,uint32(g))=C+(gy-de)
gz= *_i32(a,uint32(ae))
gA= *_i32(a,uint32(au))
df=1
*_i32(a,uint32(ae))=C+(gz-gA)<<(uint(df)%32)
*_i32(a,uint32(au))=C
dg=df
ax:if dg!=0{goto A
}
*_i32(a,uint32(l0))=1
goto a
i:fm= *_i32(a,uint32(l0)+84)
if uint32(fm)<=1{goto ay
}
i=ak
cs=al
az:aS=cs&255
switch aS-10{case 0:goto j
case 1,2:goto c
case 3:goto aA
default:}
if aS==194{goto aB
}
if aS!=226{goto c
}
fq=int32(*_u8(a,uint32(i)+1))
if fq!=128{goto c
}
fr=int32(*_u8(a,uint32(i)+2))
if fr&254==168{goto j
}
goto c
B:fl=int32(*_u8(a,uint32(aR)+2))
if fl&254!=168{goto d
}
ak=aR
al=226
goto i
C:aQ=aP&255
switch aQ{case 0:goto c
case 1,2,3,4,5,6,7,8,9,11,12:goto d
case 10,13:ak=A
al=aP
goto i
default:}
if aQ!=226{goto aC
}
fk=int32(*_u8(a,uint32(A)+1))
if fk!=128{goto d
}
aR=A
goto B
aD: *_i32(a,uint32(l0))=1
goto a
aE: *_i32(a,uint32(l0))=1
goto a
T:es=0
*_i64(a,uint32(u)+8)=es
*_i32(a,uint32(b)+112)=u
bU=16
*_i32(a,uint32(b)+108)=u+bU
*_i64(a,uint32(u))=es
v=Fn38022(m,bU)
a=m.M
*_i32(a,uint32(b)+88)=v
if v==0{goto aE
}
et=0
*_i64(a,uint32(v)+8)=et
*_i32(a,uint32(b)+96)=v
bV=16
*_i32(a,uint32(b)+92)=v+bV
*_i64(a,uint32(v))=et
w=Fn38022(m,bV)
a=m.M
*_i32(a,uint32(b)+72)=w
if w==0{goto aD
}
eu=0
*_i64(a,uint32(w)+8)=eu
*_i32(a,uint32(b)+80)=w
*_i32(a,uint32(b)+76)=w+16
*_i64(a,uint32(w))=eu
h5= *_i64(a,uint32(l0)+112)
eA= *_i32(a,uint32(l0)+112)
R=1
*_i32(a,uint32(l0)+112)=eA+R
bW= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=bW+R
eB= *_i32(a,uint32(l0)+84)
bX=eB-R
*_i32(a,uint32(l0)+84)=bX
*_i64(a,uint32(b)+128)=h5
*_i32(a,uint32(b)+136)=bW
bY= *_i32(a,uint32(l0)+76)
S=int32(*_u8(a,uint32(bY)))
if 0<=base.I32_extend8_s(S){T=R
goto l
}
if S&224==192{T=2
goto l
}
if S&240==224{T=3
goto l
}
if S&248==240{goto aF
}
bZ=0
aG:T=bZ
l:b0=T+bY
*_i32(a,uint32(l0)+76)=b0
if bX==0{goto aH
}
x=b0
aI:y=l0+112
I=int32(*_u8(a,uint32(x)))
switch I-43{case 0,2:goto aJ
default:}
if 9<uint32((I-48)&255){goto aK
}
if I==48{goto aL
}
eS= *_i32(a,uint32(l0)+112)
Z=1
*_i32(a,uint32(l0)+112)=eS+Z
eT= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=eT+Z
eU= *_i32(a,uint32(l0)+84)
b7=eU-Z
*_i32(a,uint32(l0)+84)=b7
b8=int32(*_i8(a,uint32(x)))
if 0<=b8{aa=Z
goto m
}
aI=b8&255
if aI&224==192{aa=2
goto m
}
if aI&240==224{aa=3
goto m
}
if aI&248==240{goto aM
}
b9=0
aN:aa=b9
m:ca=aa+x
*_i32(a,uint32(l0)+76)=ca
if b7==0{goto aO
}
ab=ca
aP:cb=I-48
cc=int32(*_u8(a,uint32(ab)))
switch cc-43{case 0,2:goto aQ
default:J=cb
K=H
}
n:e1= *_i32(a,uint32(l0)+84)
if e1==0{goto aR
}
aS:c=b+108
d=b+112
ae=b+88|4
g=b+96
z=b+80
D:L= *_i32(a,uint32(l0)+76)
aK=int32(*_u8(a,uint32(L)))
switch aK-9{case 0,23:goto aT
default:A=L
aP=aK
goto C
case 26:goto aU
}
aF:bZ=4
goto aG
aH:eC=Fn14412(m,l0,1)
a=m.M
eD=m.ExcPending
if eD!=0{goto b
}
if eC==0{goto a
}
eE= *_i32(a,uint32(l0)+76)
x=eE
goto aI
b:return 0
E: *_i32(a,uint32(l0)+76)=ci
J=cg
K=ch
goto n
aJ:eF= *_i32(a,uint32(l0)+112)
U=1
*_i32(a,uint32(l0)+112)=eF+U
eG= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=eG+U
eH= *_i32(a,uint32(l0)+84)
b1=eH-U
*_i32(a,uint32(l0)+84)=b1
b2=int32(*_i8(a,uint32(x)))
if 0<=b2{V=U
goto o
}
aE=b2&255
if aE&224==192{V=2
goto o
}
if aE&240==224{V=3
goto o
}
if aE&248==240{goto aV
}
b3=0
aW:V=b3
o:b4=V+x
*_i32(a,uint32(l0)+76)=b4
if b1==0{goto aX
}
W=b4
aY:if I==43{goto aZ
}
aF= -1
a0:aG=int32(*_u8(a,uint32(W)))
if 9<uint32((aG-48)&255){J=H
K=aF
goto n
}
if aG==48{goto a1
}
eN= *_i32(a,uint32(l0)+112)
X=1
*_i32(a,uint32(l0)+112)=eN+X
eO= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=eO+X
eP= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=eP-X
b5=int32(*_i8(a,uint32(W)))
if 0<=b5{Y=X
goto p
}
aH=b5&255
if aH&224==192{Y=2
goto p
}
if aH&240==224{Y=3
goto p
}
if aH&248==240{goto a2
}
b6=0
a3:Y=b6
p:cg=aG-48
ch=aF
ci=Y+W
goto E
aV:b3=4
goto aW
aX:eI=Fn14412(m,l0,1)
a=m.M
eJ=m.ExcPending
if eJ!=0{goto b
}
if eI==0{goto a
}
eK= *_i32(a,uint32(l0)+76)
W=eK
goto aY
aZ:aF=1
goto a0
a1: *_i32(a,uint32(l0)+28)=8682883
*_i32(a,uint32(l0))=3
h6= *_i64(a,uint32(b)+128)
*_i64(a,uint32(l0)+32)=h6
eL= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+40)=eL
*_i32(a,uint32(l0)+4)=9434336
h7= *_i64(a,uint32(y))
*_i64(a,uint32(l0)+16)=h7
eM= *_i32(a,uint32(y)+8)
*_i32(a,uint32(l0)+24)=eM
goto a
a2:b6=4
goto a3
aK:J=H
K=H
goto n
aL: *_i32(a,uint32(l0)+28)=8682883
*_i32(a,uint32(l0))=3
h8= *_i64(a,uint32(b)+128)
*_i64(a,uint32(l0)+32)=h8
eQ= *_i32(a,uint32(b)+136)
*_i32(a,uint32(l0)+40)=eQ
*_i32(a,uint32(l0)+4)=9434336
h9= *_i64(a,uint32(y))
*_i64(a,uint32(l0)+16)=h9
eR= *_i32(a,uint32(y)+8)
*_i32(a,uint32(l0)+24)=eR
goto a
aM:b9=4
goto aN
aO:eV=Fn14412(m,l0,1)
a=m.M
eW=m.ExcPending
if eW!=0{goto b
}
if eV==0{goto a
}
eX= *_i32(a,uint32(l0)+76)
ab=eX
goto aP
aQ:eY= *_i32(a,uint32(l0)+112)
ac=1
*_i32(a,uint32(l0)+112)=eY+ac
eZ= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=eZ+ac
e0= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=e0-ac
if cc==43{goto a4
}
cd= -1
a5:ce=int32(*_i8(a,uint32(ab)))
if 0<=ce{ad=1
goto q
}
aJ=ce&255
if aJ&224==192{ad=2
goto q
}
if aJ&240==224{ad=3
goto q
}
if aJ&248==240{goto a6
}
cf=0
a7:ad=cf
q:cg=cb
ch=cd
ci=ad+ab
goto E
a4:cd=ac
goto a5
a6:cf=4
goto a7
aR:e2=Fn14412(m,l0,1)
a=m.M
e3=m.ExcPending
if e3!=0{goto b
}
if e2==0{goto a
}
goto aS
aU:f=L
aM=aK
a8:ah=aM&255
if ah!=194{goto a9
}
e9=int32(*_u8(a,uint32(f)+1))
if e9!=133{goto f
}
ak=f
al=194
goto i
aT:e4= *_i32(a,uint32(l0)+112)
af=1
*_i32(a,uint32(l0)+112)=e4+af
e5= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=e5+af
e6= *_i32(a,uint32(l0)+84)
cj=e6-af
*_i32(a,uint32(l0)+84)=cj
ck=int32(*_i8(a,uint32(L)))
if 0<=ck{ag=af
goto r
}
aL=ck&255
if aL&224==192{ag=2
goto r
}
if aL&240==224{ag=3
goto r
}
if aL&248==240{goto ba
}
cl=0
bb:ag=cl
r: *_i32(a,uint32(l0)+76)=ag+L
if cj!=0{goto D
}
e7=Fn14412(m,l0,1)
a=m.M
e8=m.ExcPending
if e8!=0{goto b
}
if e7!=0{goto D
}
goto a
ba:cl=4
goto bb
f:fc= *_i32(a,uint32(l0)+112)
ai=1
*_i32(a,uint32(l0)+112)=fc+ai
fd= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=fd+ai
fe= *_i32(a,uint32(l0)+84)
cm=fe-ai
*_i32(a,uint32(l0)+84)=cm
cn=int32(*_i8(a,uint32(f)))
if 0<=cn{aj=ai
goto s
}
aN=cn&255
if aN&224==192{aj=2
goto s
}
if aN&240==224{aj=3
goto s
}
if aN&248==240{goto bc
}
co=0
bd:aj=co
s:cp=aj+f
*_i32(a,uint32(l0)+76)=cp
if cm==0{goto be
}
aO=cp
bf:fi=int32(*_u8(a,uint32(aO)))
f=aO
aM=fi
goto a8
bg:fa=int32(*_u8(a,uint32(f)+1))
if fa!=128{goto f
}
fb=int32(*_u8(a,uint32(f)+2))
if fb&254==168{aR=f
goto B
}
goto f
a9:if ah==226{goto bg
}
if 13<uint32(ah){goto f
}
if int32(1)<<(uint(ah)%32)&9217==0{goto f
}
A=f
aP=aM
goto C
bc:co=4
goto bd
be:ff=Fn14412(m,l0,1)
a=m.M
fg=m.ExcPending
if fg!=0{goto b
}
if ff==0{goto a
}
fh= *_i32(a,uint32(l0)+76)
aO=fh
goto bf
aC:cq=194
if aQ!=cq{goto d
}
fj=int32(*_u8(a,uint32(A)+1))
if fj==133{ak=A
al=cq
goto i
}
goto d
g: *_i32(a,uint32(l0)+76)=i+N
goto c
j:ct=0
*_i32(a,uint32(l0)+120)=ct
fx= *_i32(a,uint32(l0)+112)
am=1
*_i32(a,uint32(l0)+112)=fx+am
fy= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=fy+am
fz= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=fz-am
cu=int32(*_i8(a,uint32(i)))
if ct<=cu{N=am
goto g
}
aU=cu&255
if aU&224==192{N=2
goto g
}
if aU&240==224{N=3
goto g
}
if aU&248==240{goto bh
}
cv=0
bi:N=cv
goto g
aB:fw=int32(*_u8(a,uint32(i)+1))
if fw!=133{goto c
}
goto j
aA:fs=int32(*_u8(a,uint32(i)+1))
if fs!=10{goto j
}
*_i32(a,uint32(l0)+120)=0
ft= *_i32(a,uint32(l0)+112)
aT=2
*_i32(a,uint32(l0)+112)=ft+aT
fu= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=fu+1
fv= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=fv-aT
N=aT
goto g
ay:fn=Fn14412(m,l0,2)
a=m.M
fo=m.ExcPending
if fo!=0{goto b
}
if fn==0{goto a
}
cr= *_i32(a,uint32(l0)+76)
fp=int32(*_u8(a,uint32(cr)))
i=cr
cs=fp
goto az
bh:cv=4
goto bi
U:cw= *_i32(a,uint32(l0)+172)
cx=0
if cx<cw{goto bj
}
cy=cx
bk: *_i32(a,uint32(b)+68)=cy+J
goto V
bj:cy=cw
goto bk
W:fE=Fn14412(m,l0,1)
a=m.M
fF=m.ExcPending
if fF!=0{goto b
}
if fE==0{goto a
}
goto X
w:if K== -1{goto F
}
aw=b+104
bz=b+88
bA= *_i32(a,uint32(bz))
dG= *_i32(a,uint32(g))
if bA!=dG{goto bl
}
bm:dT=1
bn:if dT==0{goto S
}
ht= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+96)=ht
if K!=1{goto F
}
ay=b+104
bF=b+72
bG= *_i32(a,uint32(bF))
dU= *_i32(a,uint32(z))
if bG!=dU{goto bo
}
bp:d7=1
bq:if d7==0{goto R
}
hF= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+80)=hF
F: *_i32(a,uint32(b)+28)=21
ic= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b)+44)=ic
hG= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+52)=hG
id= *_i64(a,uint32(b)+116)
*_i64(a,uint32(b)+56)=id
hH= *_i32(a,uint32(b)+124)
*_i32(a,uint32(b)+64)=hH
d8= *_i32(a,uint32(b)+104)
*_i32(a,uint32(b)+32)=d8
if l1!=0{goto br
}
d9=5
bs: *_i32(a,uint32(b)+40)=d9
hI= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+36)=hI-d8
ea= *_i32(a,uint32(b)+88)
if ea!=0{goto bt
}
bu: *_i32(a,uint32(b)+96)=0
*_i64(a,uint32(b)+88)=0
eb= *_i32(a,uint32(b)+72)
if eb!=0{goto bv
}
bw:h=l0+148
ec= *_i32(a,uint32(l0)+148)
hJ= *_i32(a,uint32(l0)+140)
if ec==hJ{goto bx
}
t=ec
by: *_i32(a,uint32(h))=t+40
ie= *_i64(a,uint32(b)+60)
*_i64(a,uint32(t)+32)=ie
ig= *_i64(a,uint32(b)+52)
*_i64(a,uint32(t)+24)=ig
ih= *_i64(a,uint32(b)+44)
*_i64(a,uint32(t)+16)=ih
ii= *_i64(a,uint32(b)+36)
*_i64(a,uint32(t)+8)=ii
ij= *_i64(a,uint32(b)+28)
*_i64(a,uint32(t))=ij
bQ=1
goto v
bz: *_i32(a,uint32(l0))=1
goto a
bA: *_i32(a,uint32(l0))=1
goto a
aj: *_i32(a,uint32(l0))=1
goto a
bB: *_i32(a,uint32(l0))=1
goto a
y:ao=b+104
a1=b+88
a2= *_i32(a,uint32(a1))
cI= *_i32(a,uint32(g))
if a2!=cI{goto bC
}
bD:cV=1
bE:if cV==0{goto bA
}
goto ad
ab:an=b+104
aW=1
fN= *_i32(a,uint32(c))
aX= *_i32(a,uint32(an))
cE=(fN-aX)<<(uint(aW)%32)
if uint32(cE)<=uint32(aW){goto bF
}
aY=cE
bG:if aX!=0{goto bH
}
fP=Fn38022(m,aY)
a=m.M
B=fP
bI:if B==0{goto bJ
}
fQ= *_i32(a,uint32(c))
cF= *_i32(a,uint32(an))
aZ=fQ-cF
if aZ!=0{goto bK
}
bL:fR= *_i32(a,uint32(d))
*_i32(a,uint32(d))=B+(fR-cF)
fS= *_i32(a,uint32(c))
fT= *_i32(a,uint32(an))
cG=1
*_i32(a,uint32(c))=B+(fS-fT)<<(uint(cG)%32)
*_i32(a,uint32(an))=B
cH=cG
bM:if cH==0{goto bz
}
fU= *_i32(a,uint32(b)+112)
a0=fU
goto ac
bF:aY=aW
goto bG
bH:fO=Fn38025(m,aX,aY)
a=m.M
B=fO
goto bI
bJ:cH=0
goto bM
bK:base.MemoryFill(m,B+aZ,int32(0),aZ)
goto bL
bC:cJ=cI-a2
cK= *_i32(a,uint32(c))
cL= *_i32(a,uint32(d))
if cK-cL<=cJ{goto bN
}
cT=a2
a6=cJ
cU=cL
bO:if a6!=0{goto bP
}
bQ:f4= *_i32(a,uint32(d))
f5= *_i32(a,uint32(g))
f6= *_i32(a,uint32(a1))
*_i32(a,uint32(d))=f4+(f5-f6)
goto bD
bN:fW= *_i32(a,uint32(ao))
ap=fW
cM=cK
bR:a3=1
cN=(cM-ap)<<(uint(a3)%32)
if uint32(cN)<=uint32(a3){goto bS
}
a4=cN
bT:if ap!=0{goto bU
}
fY=Fn38022(m,a4)
a=m.M
j=fY
bV:if j==0{goto bW
}
fZ= *_i32(a,uint32(c))
cO= *_i32(a,uint32(ao))
a5=fZ-cO
if a5!=0{goto bX
}
bY:f0= *_i32(a,uint32(d))
*_i32(a,uint32(d))=j+(f0-cO)
f1= *_i32(a,uint32(c))
f2= *_i32(a,uint32(ao))
*_i32(a,uint32(c))=j+(f1-f2)<<1
*_i32(a,uint32(ao))=j
f3= *_i32(a,uint32(g))
cP= *_i32(a,uint32(a1))
cQ=f3-cP
cR= *_i32(a,uint32(c))
cS= *_i32(a,uint32(d))
if cR-cS<=cQ{ap=j
cM=cR
goto bR
}
cT=cP
a6=cQ
cU=cS
goto bO
bS:a4=a3
goto bT
bU:fX=Fn38025(m,ap,a4)
a=m.M
j=fX
goto bV
bW:cV=0
goto bE
bX:base.MemoryFill(m,j+a5,int32(0),a5)
goto bY
bP:base.MemoryCopy(m,cU,cT,a6)
goto bQ
ae:base.MemoryFill(m,aq,int32(0),cW)
goto af
ag:cY=cX-a8
cZ= *_i32(a,uint32(c))
c0= *_i32(a,uint32(d))
if cZ-c0<=cY{goto bZ
}
c8=a8
bc=cY
c9=c0
b0:if bc!=0{goto b1
}
b2:gh= *_i32(a,uint32(d))
gi= *_i32(a,uint32(z))
gj= *_i32(a,uint32(a7))
*_i32(a,uint32(d))=gh+(gi-gj)
goto ah
bZ:f9= *_i32(a,uint32(ar))
as=f9
c1=cZ
b3:a9=1
c2=(c1-as)<<(uint(a9)%32)
if uint32(c2)<=uint32(a9){goto b4
}
ba=c2
b5:if as!=0{goto b6
}
gb=Fn38022(m,ba)
a=m.M
k=gb
b7:if k==0{goto b8
}
gc= *_i32(a,uint32(c))
c3= *_i32(a,uint32(ar))
bb=gc-c3
if bb!=0{goto b9
}
ca:gd= *_i32(a,uint32(d))
*_i32(a,uint32(d))=k+(gd-c3)
ge= *_i32(a,uint32(c))
gf= *_i32(a,uint32(ar))
*_i32(a,uint32(c))=k+(ge-gf)<<1
*_i32(a,uint32(ar))=k
gg= *_i32(a,uint32(z))
c4= *_i32(a,uint32(a7))
c5=gg-c4
c6= *_i32(a,uint32(c))
c7= *_i32(a,uint32(d))
if c6-c7<=c5{as=k
c1=c6
goto b3
}
c8=c4
bc=c5
c9=c7
goto b0
b4:ba=a9
goto b5
b6:ga=Fn38025(m,as,ba)
a=m.M
k=ga
goto b7
b8:da=0
goto ai
b9:base.MemoryFill(m,k+bb,int32(0),bb)
goto ca
b1:base.MemoryCopy(m,c9,c8,bc)
goto b2
ak:base.MemoryFill(m,bd,int32(0),db)
goto al
e:gV= *_i32(a,uint32(b)+108)
gW= *_i32(a,uint32(b)+112)
if uint32(gV)<=uint32(gW+5){goto cb
}
E=O
bt=bf
cc:if base.I32_extend8_s(bt)<0{goto cd
}
bx=E
ce:dC=1
*_i32(a,uint32(l0)+76)=bx+dC
hb=int32(*_u8(a,uint32(bx)))
dD= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+112)=dD+dC
*_u8(a,uint32(dD))=uint8(hb)
cf:hc= *_i32(a,uint32(l0)+112)
by=1
*_i32(a,uint32(l0)+112)=hc+by
hd= *_i32(a,uint32(l0)+120)
*_i32(a,uint32(l0)+120)=hd+by
he= *_i32(a,uint32(l0)+84)
dE=he-by
*_i32(a,uint32(l0)+84)=dE
if dE==0{goto cg
}
ch:dF= *_i32(a,uint32(l0)+76)
hh=int32(*_u8(a,uint32(dF)))
O=dF
bf=hh
goto am
an:if at!=226{goto ci
}
gl=int32(*_u8(a,uint32(O)+1))
if gl!=128{goto e
}
gm=int32(*_u8(a,uint32(O)+2))
if gm&254==168{goto z
}
goto e
ci:if 13<uint32(at){goto e
}
if int32(1)<<(uint(at)%32)&9217==0{goto e
}
goto z
ao:gq=Fn14412(m,l0,2)
a=m.M
gr=m.ExcPending
if gr!=0{goto b
}
if gq==0{goto a
}
goto ap
A:l= *_i32(a,uint32(l0)+76)
bk=int32(*_u8(a,uint32(l)))
switch bk-10{case 0:goto cj
case 1,2:goto h
case 3:goto ck
default:}
if bk==194{goto cl
}
if bk!=226{goto h
}
gB=int32(*_u8(a,uint32(l)+1))
if gB!=128{goto h
}
gC=int32(*_u8(a,uint32(l)+2))
if gC&254!=168{goto h
}
n=1
*_i32(a,uint32(l0)+76)=l+n
gD=int32(*_u8(a,uint32(l)))
dh= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+96)=dh+n
*_u8(a,uint32(dh))=uint8(gD)
di= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=di+n
gE=int32(*_u8(a,uint32(di)))
dj= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+96)=dj+n
*_u8(a,uint32(dj))=uint8(gE)
dk= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=dk+n
gF=int32(*_u8(a,uint32(dk)))
dl= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+96)=dl+n
*_u8(a,uint32(dl))=uint8(gF)
bo=n
G:dp=bo
dq= -1
cm: *_i32(a,uint32(l0)+120)=0
gP= *_i32(a,uint32(l0)+112)
*_i32(a,uint32(l0)+112)=gP+dp
gQ= *_i32(a,uint32(l0)+116)
*_i32(a,uint32(l0)+116)=gQ+1
gR= *_i32(a,uint32(l0)+84)
*_i32(a,uint32(l0)+84)=gR+dq
h:gS= *_i32(a,uint32(b)+136)
*_i32(a,uint32(b)+8)=gS
ib= *_i64(a,uint32(b)+128)
*_i64(a,uint32(b))=ib
gT=Fn14423(m,l0,b+68,b+72,b,b+116)
a=m.M
gU=m.ExcPending
if gU!=0{goto b
}
if gT!=0{cz=base.B2i32(be==32)|base.B2i32(be==9)
goto Y
}
goto a
aq:bi=bg
goto ar
as:gv=Fn38025(m,bh,bi)
a=m.M
C=gv
goto at
au:dg=0
goto ax
av:base.MemoryFill(m,C+bj,int32(0),bj)
goto aw
cl:gM=int32(*_u8(a,uint32(l)+1))
if gM!=133{goto h
}
dn= *_i32(a,uint32(b)+96)
do=1
*_i32(a,uint32(b)+96)=dn+do
gN=10
*_u8(a,uint32(dn))=uint8(gN)
gO= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=gO+2
bo=do
goto G
H:bn=1
*_i32(a,uint32(b)+96)=bm+bn
gK=10
*_u8(a,uint32(bm))=uint8(gK)
gL= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=gL+bn
bo=bn
goto G
cj:gJ= *_i32(a,uint32(b)+96)
bm=gJ
goto H
ck:bl= *_i32(a,uint32(b)+96)
gG=int32(*_u8(a,uint32(l)+1))
if gG!=10{bm=bl
goto H
}
*_i32(a,uint32(b)+96)=bl+1
gH=10
*_u8(a,uint32(bl))=uint8(gH)
dm=2
gI= *_i32(a,uint32(l0)+76)
*_i32(a,uint32(l0)+76)=gI+dm
dp=dm
dq= -2
goto cm
cb:av=b+104
bp=1
gX= *_i32(a,uint32(c))
bq= *_i32(a,uint32(av))
dr=(gX-bq)<<(uint(bp)%32)
if uint32(dr)<=uint32(bp){goto cn
}
br=dr
co:if bq!=0{goto cp
}
gZ=Fn38022(m,br)
a=m.M
D=gZ
cq:if D==0{goto cr
}
g0= *_i32(a,uint32(c))
ds= *_i32(a,uint32(av))
bs=g0-ds
if bs!=0{goto cs
}
ct:g1= *_i32(a,uint32(d))
*_i32(a,uint32(d))=D+(g1-ds)
g2= *_i32(a,uint32(c))
g3= *_i32(a,uint32(av))
dt=1
*_i32(a,uint32(c))=D+(g2-g3)<<(uint(dt)%32)
*_i32(a,uint32(av))=D
du=dt
cu:if du==0{goto bB
}
dv= *_i32(a,uint32(l0)+76)
g4=int32(*_u8(a,uint32(dv)))
E=dv
bt=g4
goto cc
cn:br=bp
goto co
cp:gY=Fn38025(m,bq,br)
a=m.M
D=gY
goto cq
cr:du=0
goto cu
cs:base.MemoryFill(m,D+bs,int32(0),bs)
goto ct
cd:bu=bt&255
if bu&224!=192{goto cv
}
bw=E
cw:dA=1
*_i32(a,uint32(l0)+76)=bw+dA
g9=int32(*_u8(a,uint32(bw)))
dB= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+112)=dB+dA
*_u8(a,uint32(dB))=uint8(g9)
ha= *_i32(a,uint32(l0)+76)
bx=ha
goto ce
cv:if bu&240!=224{goto cx
}
bv=E
cy:dy=1
*_i32(a,uint32(l0)+76)=bv+dy
g7=int32(*_u8(a,uint32(bv)))
dz= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+112)=dz+dy
*_u8(a,uint32(dz))=uint8(g7)
g8= *_i32(a,uint32(l0)+76)
bw=g8
goto cw
cx:if bu&248!=240{goto cf
}
dw=1
*_i32(a,uint32(l0)+76)=E+dw
g5=int32(*_u8(a,uint32(E)))
dx= *_i32(a,uint32(b)+112)
*_i32(a,uint32(b)+112)=dx+dw
*_u8(a,uint32(dx))=uint8(g5)
g6= *_i32(a,uint32(l0)+76)
bv=g6
goto cy
cg:hf=Fn14412(m,l0,1)
a=m.M
hg=m.ExcPending
if hg!=0{goto b
}
if hf==0{goto a
}
goto ch
bl:dH=dG-bA
dI= *_i32(a,uint32(c))
dJ= *_i32(a,uint32(d))
if dI-dJ<=dH{goto cz
}
dR=bA
bE=dH
dS=dJ
cA:if bE!=0{goto cB
}
cC:hq= *_i32(a,uint32(d))
hr= *_i32(a,uint32(g))
hs= *_i32(a,uint32(bz))
*_i32(a,uint32(d))=hq+(hr-hs)
goto bm
cz:hi= *_i32(a,uint32(aw))
ax=hi
dK=dI
cD:bB=1
dL=(dK-ax)<<(uint(bB)%32)
if uint32(dL)<=uint32(bB){goto cE
}
bC=dL
cF:if ax!=0{goto cG
}
hk=Fn38022(m,bC)
a=m.M
o=hk
cH:if o==0{goto cI
}
hl= *_i32(a,uint32(c))
dM= *_i32(a,uint32(aw))
bD=hl-dM
if bD!=0{goto cJ
}
cK:hm= *_i32(a,uint32(d))
*_i32(a,uint32(d))=o+(hm-dM)
hn= *_i32(a,uint32(c))
ho= *_i32(a,uint32(aw))
*_i32(a,uint32(c))=o+(hn-ho)<<1
*_i32(a,uint32(aw))=o
hp= *_i32(a,uint32(g))
dN= *_i32(a,uint32(bz))
dO=hp-dN
dP= *_i32(a,uint32(c))
dQ= *_i32(a,uint32(d))
if dP-dQ<=dO{ax=o
dK=dP
goto cD
}
dR=dN
bE=dO
dS=dQ
goto cA
cE:bC=bB
goto cF
cG:hj=Fn38025(m,ax,bC)
a=m.M
o=hj
goto cH
cI:dT=0
goto bn
cJ:base.MemoryFill(m,o+bD,int32(0),bD)
goto cK
cB:base.MemoryCopy(m,dS,dR,bE)
goto cC
bo:dV=dU-bG
dW= *_i32(a,uint32(c))
dX= *_i32(a,uint32(d))
if dW-dX<=dV{goto cL
}
d5=bG
bK=dV
d6=dX
cM:if bK!=0{goto cN
}
cO:hC= *_i32(a,uint32(d))
hD= *_i32(a,uint32(z))
hE= *_i32(a,uint32(bF))
*_i32(a,uint32(d))=hC+(hD-hE)
goto bp
cL:hu= *_i32(a,uint32(ay))
az=hu
dY=dW
cP:bH=1
dZ=(dY-az)<<(uint(bH)%32)
if uint32(dZ)<=uint32(bH){goto cQ
}
bI=dZ
cR:if az!=0{goto cS
}
hw=Fn38022(m,bI)
a=m.M
p=hw
cT:if p==0{goto cU
}
hx= *_i32(a,uint32(c))
d0= *_i32(a,uint32(ay))
bJ=hx-d0
if bJ!=0{goto cV
}
cW:hy= *_i32(a,uint32(d))
*_i32(a,uint32(d))=p+(hy-d0)
hz= *_i32(a,uint32(c))
hA= *_i32(a,uint32(ay))
*_i32(a,uint32(c))=p+(hz-hA)<<1
*_i32(a,uint32(ay))=p
hB= *_i32(a,uint32(z))
d1= *_i32(a,uint32(bF))
d2=hB-d1
d3= *_i32(a,uint32(c))
d4= *_i32(a,uint32(d))
if d3-d4<=d2{az=p
dY=d3
goto cP
}
d5=d1
bK=d2
d6=d4
goto cM
cQ:bI=bH
goto cR
cS:hv=Fn38025(m,az,bI)
a=m.M
p=hv
goto cT
cU:d7=0
goto bq
cV:base.MemoryFill(m,p+bJ,int32(0),bJ)
goto cW
cN:base.MemoryCopy(m,d6,d5,bK)
goto cO
br:d9=4
goto bs
bt:Fn38023(m,ea)
a=m.M
goto bu
bv:Fn38023(m,eb)
a=m.M
goto bw
cX: *_i32(a,uint32(l0))=1
e=b+28
h0= *_i32(a,uint32(e))
switch h0-4{case 0:goto cY
default:case 14,15,17:goto cZ
case 16:goto c0
}
t:P=0
*_i64(a,uint32(e)+32)=P
*_i64(a,uint32(e)+24)=P
*_i64(a,uint32(e)+16)=P
*_i64(a,uint32(e)+8)=P
*_i64(a,uint32(e))=P
goto K
bx:q=l0+136
F=l0+144
aA=l0+140
bL= *_i32(a,uint32(aA))
aB= *_i32(a,uint32(h))
G= *_i32(a,uint32(q))
hK= *_i32(a,uint32(F))
if G!=hK{s=bL
aC=G
bO=aB
goto I
}
if bL!=aB{s=bL
aC=G
bO=aB
goto I
}
bM=1
ed=(aB-G)<<(uint(bM)%32)
if uint32(ed)<=uint32(bM){goto c1
}
bN=ed
c2:if G!=0{goto c3
}
hM=Fn38022(m,bN)
a=m.M
r=hM
c4:if r==0{goto c5
}
hN= *_i32(a,uint32(F))
hO= *_i32(a,uint32(q))
*_i32(a,uint32(F))=r+(hN-hO)
hP= *_i32(a,uint32(h))
hQ= *_i32(a,uint32(q))
*_i32(a,uint32(h))=r+(hP-hQ)
hR= *_i32(a,uint32(aA))
hS= *_i32(a,uint32(q))
*_i32(a,uint32(aA))=r+(hR-hS)<<1
*_i32(a,uint32(q))=r
hT= *_i32(a,uint32(aA))
hU= *_i32(a,uint32(h))
s=hT
aC=r
bO=hU
I:if s==bO{goto c6
}
c7:ei=1
c8:if ei==0{goto cX
}
hZ= *_i32(a,uint32(h))
t=hZ
goto by
c1:bN=bM
goto c2
c3:hL=Fn38025(m,G,bN)
a=m.M
r=hL
goto c4
c5:ei=0
goto c8
c6:bP= *_i32(a,uint32(F))
if s==bP{goto c9
}
ee=s-bP
if ee!=0{goto da
}
db:hV= *_i32(a,uint32(q))
hW= *_i32(a,uint32(F))
hX= *_i32(a,uint32(h))
ef=hW
eg=hV
eh=hX
dc: *_i32(a,uint32(h))=eh-ef+eg
hY= *_i32(a,uint32(q))
*_i32(a,uint32(F))=hY
goto c7
c9:ef=s
eg=aC
eh=s
goto dc
da:base.MemoryCopy(m,aC,bP,ee)
goto db
J:Fn38023(m,en)
a=m.M
goto t
k:em= *_i32(a,uint32(e)+8)
if em==0{goto t
}
en=em
goto J
cZ:el= *_i32(a,uint32(e)+4)
if el==0{goto t
}
en=el
goto J
c0:ek= *_i32(a,uint32(e)+4)
if ek==0{goto k
}
Fn38023(m,ek)
a=m.M
goto k
cY:ej= *_i32(a,uint32(e)+4)
if ej==0{goto k
}
Fn38023(m,ej)
a=m.M
goto k
L:Fn38023(m,eo)
a=m.M
goto M
N:Fn38023(m,eq)
a=m.M
goto O
P:Fn38023(m,er)
a=m.M
goto Q
}
func Fn14846(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var df,dg,b7,b8,dh,hu,di,dj,hv,S,b9,bx,dk,dl,hw,ca int32
var by,hx,hy,dm,dn,do,hz,n,b,bz,d,c,e,j,o,aO int32
var g,f,C,aP,aQ,aR,hA,bA,cb,cc,cd,hB,bB,dp,dq,D int32
var dr,E,T,bC,aS,hC,ds,ce,hD,hE,x,aT,cf,dt,bD,du int32
var dv,dw,U,dx,dy,dz,dA,dB,aU,V,hF,hG,dC,cg,W,hH int32
var hI,dD,F,bE,dE,dF,dG,dH,dI,X,dJ,dK,dL,dM,dN,aV int32
var Y,hJ,hK,dO,ch,Z,hL,hM,dP,ci,cj,aW,G,H,bF,aa int32
var aX,dQ,dR,dS,dT,dU,dV,ab,aY,dW,dX,dY,dZ,aZ,ck,d0 int32
var d1,cl,cm,d2,hN,cn,d3,d4,d5,d6,d7,p,q,hO,d8,hP int32
var d9,hQ,ea,hR,eb,hS,ec,hT,ed,hU,ee,ef,hV,eg,hW,co int32
var hX,hY,eh,a0,ei,y,a1,cp,ej,bG,ek,el,em,ac,en,eo int32
var ep,eq,er,a2,ad,hZ,h0,es,cq,ae,h1,h2,et,I,bH,eu int32
var ev,ew,ex,ey,af,ez,eA,eB,eC,eD,a3,ag,h3,h4,eE,cr int32
var ah,h5,h6,eF,cs,eG,ct,cu,cv,eH,bI,a4,cw,h7,h8,eI int32
var eJ,eK,ai,l,J,K,bJ,aj,a5,eL,eM,eN,eO,eP,eQ,ak int32
var a6,eR,eS,eT,eU,al,cx,eV,eW,cy,cz,h9,cA,eX,eY,eZ int32
var e0,e1,r,s,ia,e2,ib,e3,ic,e4,id,e5,ie,e6,ig,e7 int32
var ih,e8,ii,e9,fa,ij,cB,ik,il,fb,a7,im,in,fc,L,io int32
var fd,a8,cC,z,a9,cD,fe,bK,ff,fg,fh,am,fi,fj,fk,fl int32
var fm,ba,an,ip,iq,fn,cE,ao,ir,is,fo,N,bL,fp,fq,fr int32
var fs,ft,ap,fu,fv,fw,fx,fy,bb,aq,it,iu,fz,cF,ar,iv int32
var iw,fA,cG,fB,cH,bM,cI,bc,bN,cJ,ix,iy,fC,fD,fE,fF int32
var A,bd,cK,fG,bO,fH,fI,fJ,as,fK,fL,fM,fN,fO,be,at int32
var iz,iA,fP,cL,au,iB,iC,fQ,O,bP,fR,fS,fT,fU,fV,av int32
var fW,fX,fY,fZ,f0,bf,aw,iD,iE,f1,cM,ax,iF,iG,f2,cN int32
var f3,cO,bQ,cP,f4,bR,bg,cQ,iH,iI,f5,f6,f7,iJ,iK,iL int32
var iM,t,i,u,P,Q,bS,ay,bh,f8,f9,ga,gb,gc,gd,az int32
var bi,ge,gf,gg,gh,aA,cR,gi,gj,cS,cT,iN,cU,gk,gl,gm int32
var gn,gp,v,w,iO,gq,iP,gr,iQ,gs,iR,gt,iS,gu,iT,gv int32
var iU,gw,iV,gx,gy,iW,cV,iX,iY,iZ,aB,cW,aC,cX,aD,gz int32
var gA,cY,bT,cZ,c0,c1,c2,c3,i0,bj,bk,bl,bU,bV,bW,gB int32
var aE,bX,aF,gC,gD,gE,bm,i1,gF,i2,bY,h,c4,gG,c5,aG int32
var c6,bZ,c7,b0,bn,i3,gH,c8,i4,i5,gI,B,bo,c9,gJ,b1 int32
var gK,gL,gM,aH,gN,gO,gP,gQ,gR,bp,aI,i6,i7,gS,da,aJ int32
var i8,i9,gT,R,b2,gU,gV,gW,gX,gY,aK,gZ,g0,g1,g2,g3 int32
var bq,aL,ja,jb,g4,db,aM,jc,jd,g5,dc,dd,g6,je,aN,g7 int32
var jf,g8,jg,g9,jh,b3,ha,b4,br,bs,bt,bu,hb,hc,hd,he int32
var de,hf,hg,hh,hi int32
var k,bv,ji,hj,hk,hl,bw,jj,jk,jl,jm,jn,jo,jp,jq,jr int64
var js,jt,ju,jv,jw,jx,jy,jz,jA,jB,jC,jD,jE,jF,jG,jH int64
var jI,jJ,jK,jL,hm,jM,jN,jO,jP,jQ,jR,jS,jT,jU,jV,jW int64
var jX,jY,jZ,j0,b5,hn,j1,ho,j2,hp,j3,hq,j4,j5,j6,j7 int64
var hr,hs,ht,b6 int64
_,_,_,_,_=hC,hY,il,io,i3
df= *_i32(a,uint32(l0)+200)
if 3<=uint32(df-5){goto W
}
dg=df
X:b7= *_i32(a,uint32(l0)+16)
b8= *_i32(a,uint32(l0)+4)
dh=l3-b8+l4
hu= *_i32(a,uint32(l0)+184)
di=int32(1)<<(uint(hu)%32)
if uint32(di)<uint32(dh-b7){goto Y
}
dj=b7
Z:hv= *_i32(a,uint32(l0)+24)
if hv!=0{goto aa
}
S=dj
ab:b9= *_i32(a,uint32(l0)+12)
if uint32(S)<uint32(b9){goto ac
}
hw=Fn14843(m,l0,l1,l2,l3,l4)
a=m.M
hf=hw
ad:return hf
W:dg=4
goto X
s: *_i32(a,uint32(de)+4)=hd
*_i32(a,uint32(de))=hb
hf=he-hc
goto ad
ae:ca= *_i32(a,uint32(l0)+8)
if uint32(S)<uint32(b9){goto af
}
by=S
ag:hx= *_i32(a,uint32(l0)+100)
hy= *_i32(a,uint32(l0)+92)
dm=32
dn= *_i32(a,uint32(l0)+188)
do=64
hz= *_i32(a,uint32(l0)+192)
n=dl
b=l3
bz=dk
d=l3
c=l1
e=bx
j=bx-dm
k=base.I64_extend_i32_u(do-dn)
o=b8
aO=S
g=by
f=b8+by
C=hx
aP=ca
aQ=ca+by
aR=hy
bv=base.I64_extend_i32_u(do-hz)
hA=l2
bA=dm-dn
cb=S+ca
cc=bx-8
cd=dg-4
ah:switch cd-1{case 0:goto ai
case 1:goto aj
case 2:goto ak
default:}
ji= *_i64(a,uint32(d))
hB= *_i32(a,uint32(d))
bw=ji
bB=int32(uint32(hB*-1640531535)>>(uint(bA)%32))
b:dp=2
dq=aR+base.I32_wrap_i64(int64(uint64(bw*-3523014627327384477)>>(uint(bv)%64)))<<(uint(dp)%32)
D= *_i32(a,uint32(dq))
dr=C+bB<<(uint(dp)%32)
E= *_i32(a,uint32(dr))
T=d-o
*_i32(a,uint32(dq))=T
*_i32(a,uint32(dr))=T
bC=T+1
if uint32(bC-aO)<uint32(n){goto c
}
aS=bC-n
if 4294967292<uint32(aS-g){goto c
}
hC=base.B2i32(uint32(aS)<uint32(g))
if uint32(aS)<uint32(g){goto al
}
ds=o
am:ce=ds+aS
hD= *_i32(a,uint32(ce))
hE= *_i32(a,uint32(d)+1)
if hD!=hE{goto c
}
x=d+5
aT=ce+4
if uint32(aS)<uint32(g){goto an
}
cf=e
ao:dt=x+(cf-aT)
if uint32(dt)<uint32(e){goto ap
}
bD=e
aq:du=bD-3
if uint32(x)<uint32(du){goto ar
}
aU=aT
V=x
as:if uint32(bD-1)<=uint32(V){cg=aU
W=V
goto t
}
hF=int32(*_u16(a,uint32(aU)))
hG=int32(*_u16(a,uint32(V)))
if hF!=hG{cg=aU
W=V
goto t
}
dC=2
cg=aU+dC
W=V+dC
t:if uint32(W)<uint32(bD){goto at
}
dD=W
au:F=dD-x
u:if cf==F+aT{goto av
}
cj=F
aw:aW=d+1
G=aW-b
H= *_i32(a,uint32(c)+12)
if uint32(aW)<=uint32(j){goto ax
}
if uint32(b)<=uint32(j){goto ay
}
aZ=b
ck=H
az:if uint32(aW)<=uint32(aZ){goto d
}
d0=d-aZ
d1=(d0+1)&7
if d1!=0{goto aA
}
d6=aZ
d7=ck
aB:if uint32(d0)<7{goto d
}
p=d6
q=d7
aC:hO=int32(*_u8(a,uint32(p)))
*_u8(a,uint32(q))=uint8(hO)
d8=1
hP=int32(*_u8(a,uint32(p+d8)))
*_u8(a,uint32(q+d8))=uint8(hP)
d9=2
hQ=int32(*_u8(a,uint32(p+d9)))
*_u8(a,uint32(q+d9))=uint8(hQ)
ea=3
hR=int32(*_u8(a,uint32(p+ea)))
*_u8(a,uint32(q+ea))=uint8(hR)
eb=4
hS=int32(*_u8(a,uint32(p+eb)))
*_u8(a,uint32(q+eb))=uint8(hS)
ec=5
hT=int32(*_u8(a,uint32(p+ec)))
*_u8(a,uint32(q+ec))=uint8(hT)
ed=6
hU=int32(*_u8(a,uint32(p+ed)))
*_u8(a,uint32(q+ed))=uint8(hU)
ee=7
ef=p+ee
hV=int32(*_u8(a,uint32(ef)))
*_u8(a,uint32(q+ee))=uint8(hV)
eg=8
if d!=ef{p=p+eg
q=q+eg
goto aC
}
d:hW= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=hW+G
co= *_i32(a,uint32(c)+4)
if uint32(G)<65536{aD=co
goto v
}
*_i32(a,uint32(c)+36)=1
hX= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(co-hX)>>3
aD=co
v:gz=cj+4
gA=1
*_i32(a,uint32(aD))=gA
*_u16(a,uint32(aD)+4)=uint16(G)
cY=cj+gA
if uint32(cY)<=65535{bj=n
bk=aD
bl=bz
bU=cY
bV=gz
bW=aW
goto e
}
bT=aD
cZ=bz
c0=cY
c1=gz
c2=aW
c3=n
w: *_i32(a,uint32(c)+36)=2
i0= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(bT-i0)>>3
bj=c3
bk=bT
bl=cZ
bU=c0
bV=c1
bW=c2
e: *_u16(a,uint32(bk)+6)=uint16(bU)
gB=bk+8
*_i32(a,uint32(c)+4)=gB
aE=bV+bW
if uint32(cc)<uint32(aE){goto aD
}
bX=2
aF=T+bX
gC=o+aF
b5= *_i64(a,uint32(gC))
hn= -3523014627327384477
*_i32(a,uint32(aR+base.I32_wrap_i64(int64(uint64(b5*hn)>>(uint(bv)%64)))<<(uint(bX)%32)))=aF
gD=aE-bX
j1= *_i64(a,uint32(gD))
*_i32(a,uint32(aR+base.I32_wrap_i64(int64(uint64(j1*hn)>>(uint(bv)%64)))<<(uint(bX)%32)))=gD-o
gE=1
bm=aE-gE
switch cd-gE{case 0:goto aE
case 1:goto aF
case 2:goto aG
default:}
i1= *_i32(a,uint32(gC))
gF= -1640531535
*_i32(a,uint32(C+int32(uint32(i1*gF)>>(uint(bA)%32))<<2))=aF
i2= *_i32(a,uint32(bm))
bY=int32(uint32(i2*gF)>>(uint(bA)%32))
f: *_i32(a,uint32(C+bY<<2))=bm-o
c4=aE
c5=gB
c6=bl
c7=bj
h=c4
gG=c5
aG=c6
bZ=c7
aH:b0=h-o
if uint32(b0-aO)<uint32(aG){goto g
}
bn=b0-aG
if 4294967292<uint32(bn-g){goto g
}
i3=base.B2i32(uint32(bn)<uint32(g))
if uint32(bn)<uint32(g){goto aI
}
gH=o
aJ:c8=gH+bn
i4= *_i32(a,uint32(c8))
i5= *_i32(a,uint32(h))
if i4!=i5{goto g
}
gI=4
B=h+gI
bo=c8+gI
if uint32(bn)<uint32(g){goto aK
}
c9=e
aL:gJ=B+(c9-bo)
if uint32(gJ)<uint32(e){goto aM
}
b1=e
aN:gK=b1-3
if uint32(B)<uint32(gK){goto aO
}
bp=bo
aI=B
aP:if uint32(b1-1)<=uint32(aI){da=bp
aJ=aI
goto x
}
i6=int32(*_u16(a,uint32(bp)))
i7=int32(*_u16(a,uint32(aI)))
if i6!=i7{da=bp
aJ=aI
goto x
}
gS=2
da=bp+gS
aJ=aI+gS
x:if uint32(aJ)<uint32(b1){goto aQ
}
gT=aJ
aR:R=gT-B
y:if c9==R+bo{goto aS
}
dd=R
aT:if uint32(h)<=uint32(j){goto aU
}
aN=gG
aV:g7=1
*_i32(a,uint32(aN))=g7
jf=0
*_u16(a,uint32(aN)+4)=uint16(jf)
g8=dd+g7
if 65536<=uint32(g8){goto aW
}
aX: *_u16(a,uint32(aN)+6)=uint16(g8)
g9=aN+8
*_i32(a,uint32(c)+4)=g9
switch cd-1{case 0:goto aY
case 1:goto aZ
case 2:goto a0
default:}
j7= *_i64(a,uint32(h))
jh= *_i32(a,uint32(h))
b6=j7
b3=int32(uint32(jh*-1640531535)>>(uint(bA)%32))
h:ha=2
*_i32(a,uint32(C+b3<<(uint(ha)%32)))=b0
*_i32(a,uint32(aR+base.I32_wrap_i64(int64(uint64(b6*-3523014627327384477)>>(uint(bv)%64)))<<(uint(ha)%32)))=b0
b4=h+dd+4
if uint32(b4)<=uint32(cc){c4=b4
c5=g9
c6=bZ
c7=aG
h=c4
gG=c5
aG=c6
bZ=c7
goto aH
}
br=aG
bs=b4
bt=bZ
bu=b4
i:if uint32(bu)<uint32(cc){n=br
b=bs
bz=bt
d=bu
goto ah
}
hb=br
hc=bs
hd=bt
he=e
de=hA
goto s
Y:dj=dh-di
goto Z
aa:S=b7
goto ab
ac:bx=l3+l4
dk= *_i32(a,uint32(l2)+4)
dl= *_i32(a,uint32(l2))
if 9<=l4{goto ae
}
hb=dl
hc=l3
hd=dk
he=bx
de=l2
goto s
af:by=b9
goto ag
ak:hl= *_i64(a,uint32(d))
bw=hl
bB=base.I32_wrap_i64(int64(uint64(hl*-3523014627193167104)>>(uint(k)%64)))
goto b
aj:hk= *_i64(a,uint32(d))
bw=hk
bB=base.I32_wrap_i64(int64(uint64(hk*-3523014627193847808)>>(uint(k)%64)))
goto b
ai:hj= *_i64(a,uint32(d))
bw=hj
bB=base.I32_wrap_i64(int64(uint64(hj*-3523014627271114752)>>(uint(k)%64)))
goto b
j: *_i32(a,uint32(aC))=cu+3
*_u16(a,uint32(aC)+4)=uint16(J)
cX=ai-3
if 65535<uint32(cX){bT=aC
cZ=n
c0=cX
c1=ai
c2=l
c3=cu
goto w
}
bj=cu
bk=aC
bl=n
bU=cX
bV=ai
bW=l
goto e
a:P=i-b
Q= *_i32(a,uint32(c)+12)
if uint32(i)<=uint32(j){goto a1
}
if uint32(b)<=uint32(j){goto a2
}
aA=b
cR=Q
a3:if uint32(i)<=uint32(aA){goto k
}
gi=(i-aA)&7
if gi==0{goto a4
}
gj=gi
cS=aA
cT=cR
a5:iN=int32(*_u8(a,uint32(cS)))
*_u8(a,uint32(cT))=uint8(iN)
cU=1
gk=cT+cU
gl=cS+cU
gm=gj-cU
if gm!=0{gj=gm
cS=gl
cT=gk
goto a5
}
gn=gl
gp=gk
a6:if 4294967288<uint32(aA-i){goto k
}
v=gn
w=gp
a7:iO=int32(*_u8(a,uint32(v)))
*_u8(a,uint32(w))=uint8(iO)
gq=1
iP=int32(*_u8(a,uint32(v+gq)))
*_u8(a,uint32(w+gq))=uint8(iP)
gr=2
iQ=int32(*_u8(a,uint32(v+gr)))
*_u8(a,uint32(w+gr))=uint8(iQ)
gs=3
iR=int32(*_u8(a,uint32(v+gs)))
*_u8(a,uint32(w+gs))=uint8(iR)
gt=4
iS=int32(*_u8(a,uint32(v+gt)))
*_u8(a,uint32(w+gt))=uint8(iS)
gu=5
iT=int32(*_u8(a,uint32(v+gu)))
*_u8(a,uint32(w+gu))=uint8(iT)
gv=6
iU=int32(*_u8(a,uint32(v+gv)))
*_u8(a,uint32(w+gv))=uint8(iU)
gw=7
iV=int32(*_u8(a,uint32(v+gw)))
*_u8(a,uint32(w+gw))=uint8(iV)
gx=8
gy=v+gx
if gy!=i{v=gy
w=w+gx
goto a7
}
k:iW= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iW+P
cV= *_i32(a,uint32(c)+4)
if uint32(P)<65536{aB=cV
goto z
}
*_i32(a,uint32(c)+36)=1
iX= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(cV-iX)>>3
aB=cV
z: *_i32(a,uint32(aB))=u+3
*_u16(a,uint32(aB)+4)=uint16(P)
cW=t-3
if uint32(cW)<=65535{bj=u
bk=aB
bl=n
bU=cW
bV=t
bW=i
goto e
}
bT=aB
cZ=n
c0=cW
c1=t
c2=i
c3=u
goto w
A:br=n
bs=b
bt=bz
bu=d+(d-b)>>8+1
goto i
a8:t=cJ
i=bc+1
u=bM
goto a
B:iL= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iL+J
iM= *_i32(a,uint32(c)+4)
aC=iM
goto j
C:iJ= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iJ+G
iK= *_i32(a,uint32(c)+4)
aD=iK
goto v
c:if uint32(D)<=uint32(aO){goto D
}
hY=base.B2i32(uint32(D)<uint32(g))
if uint32(D)<uint32(g){goto a9
}
eh=o
ba:a0=eh+D
jx= *_i64(a,uint32(a0))
if jx!=bw{goto D
}
ei=8
y=d+ei
a1=a0+ei
if uint32(D)<uint32(g){goto bb
}
cp=e
bc:ej=y+(cp-a1)
if uint32(ej)<uint32(e){goto bd
}
bG=e
be:ek=bG-3
if uint32(y)<uint32(ek){goto bf
}
a2=a1
ad=y
bg:if uint32(bG-1)<=uint32(ad){cq=a2
ae=ad
goto E
}
hZ=int32(*_u16(a,uint32(a2)))
h0=int32(*_u16(a,uint32(ad)))
if hZ!=h0{cq=a2
ae=ad
goto E
}
es=2
cq=a2+es
ae=ad+es
E:if uint32(ae)<uint32(bG){goto bh
}
et=ae
bi:I=et-y
F:if cp==I+a1{goto bj
}
eG=I
bk:ct=eG+8
cu=T-D
if uint32(D)<uint32(g){goto bl
}
cv=f
bm:if uint32(a0)<=uint32(cv){ai=ct
l=d
goto l
}
if uint32(d)<=uint32(b){ai=ct
l=d
goto l
}
eH=1
bI=a0-eH
a4=d-eH
cw=ct
bn:h7=int32(*_u8(a,uint32(a4)))
h8=int32(*_u8(a,uint32(bI)))
if h7!=h8{goto bo
}
eI=1
eJ=a4-eI
eK=cw+eI
if uint32(cv)<uint32(bI){goto bp
}
bq:ai=eK
l=eJ+1
l:J=l-b
K= *_i32(a,uint32(c)+12)
if uint32(l)<=uint32(j){goto br
}
if uint32(b)<=uint32(j){goto bs
}
al=b
cx=K
bt:if uint32(l)<=uint32(al){goto m
}
eV=(l-al)&7
if eV==0{goto bu
}
eW=eV
cy=al
cz=cx
bv:h9=int32(*_u8(a,uint32(cy)))
*_u8(a,uint32(cz))=uint8(h9)
cA=1
eX=cz+cA
eY=cy+cA
eZ=eW-cA
if eZ!=0{eW=eZ
cy=eY
cz=eX
goto bv
}
e0=eY
e1=eX
bw:if 4294967288<uint32(al-l){goto m
}
r=e0
s=e1
bx:ia=int32(*_u8(a,uint32(r)))
*_u8(a,uint32(s))=uint8(ia)
e2=1
ib=int32(*_u8(a,uint32(r+e2)))
*_u8(a,uint32(s+e2))=uint8(ib)
e3=2
ic=int32(*_u8(a,uint32(r+e3)))
*_u8(a,uint32(s+e3))=uint8(ic)
e4=3
id=int32(*_u8(a,uint32(r+e4)))
*_u8(a,uint32(s+e4))=uint8(id)
e5=4
ie=int32(*_u8(a,uint32(r+e5)))
*_u8(a,uint32(s+e5))=uint8(ie)
e6=5
ig=int32(*_u8(a,uint32(r+e6)))
*_u8(a,uint32(s+e6))=uint8(ig)
e7=6
ih=int32(*_u8(a,uint32(r+e7)))
*_u8(a,uint32(s+e7))=uint8(ih)
e8=7
ii=int32(*_u8(a,uint32(r+e8)))
*_u8(a,uint32(s+e8))=uint8(ii)
e9=8
fa=r+e9
if fa!=l{r=fa
s=s+e9
goto bx
}
m:ij= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=ij+J
cB= *_i32(a,uint32(c)+4)
if uint32(J)<65536{aC=cB
goto j
}
*_i32(a,uint32(c)+36)=1
ik= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(cB-ik)>>3
aC=cB
goto j
al:ds=aP
goto am
an:cf=aQ
goto ao
by:F=int32(uint32(base.I32_ctz(dv^dw))>>3)
goto u
ap:bD=dt
goto aq
ar:dv= *_i32(a,uint32(aT))
dw= *_i32(a,uint32(x))
if dv!=dw{goto by
}
U=0
bz:dx=U+(d+9)
if uint32(du)<=uint32(dx){goto bA
}
dy=U+4
dz= *_i32(a,uint32(U+(ce+8)))
dA= *_i32(a,uint32(dx))
if dz==dA{U=dy
goto bz
}
F=int32(uint32(base.I32_ctz(dA^dz))>>3)+dy
goto u
bA:dB=4
aU=aT+U+dB
V=x+U+dB
goto as
at:hH=int32(*_u8(a,uint32(cg)))
hI=int32(*_u8(a,uint32(W)))
dD=W+base.B2i32(hH==hI)
goto au
av:bE=x+F
dE=e-3
if uint32(dE)<=uint32(bE){goto bB
}
dF= *_i32(a,uint32(f))
dG= *_i32(a,uint32(bE))
if dF!=dG{goto bC
}
dH=4
dI=x+F
X=0
bD:dJ=dI+dH+X
if uint32(dE)<=uint32(dJ){goto bE
}
dK=X+4
dL= *_i32(a,uint32(X+(f+dH)))
dM= *_i32(a,uint32(dJ))
if dL==dM{X=dK
goto bD
}
ci=int32(uint32(base.I32_ctz(dL^dM))>>3)+dK
G:cj=ci+F
goto aw
bC:ci=int32(uint32(base.I32_ctz(dF^dG))>>3)
goto G
n:if uint32(Z)<uint32(e){goto bF
}
dP=Z
bG:ci=dP-bE
goto G
H:if uint32(e-1)<=uint32(Y){ch=aV
Z=Y
goto n
}
hJ=int32(*_u16(a,uint32(aV)))
hK=int32(*_u16(a,uint32(Y)))
if hJ!=hK{ch=aV
Z=Y
goto n
}
dO=2
ch=aV+dO
Z=Y+dO
goto n
bB:aV=f
Y=bE
goto H
bE:dN=4
aV=f+X+dN
Y=dI+X+dN
goto H
bF:hL=int32(*_u8(a,uint32(ch)))
hM=int32(*_u8(a,uint32(Z)))
dP=Z+base.B2i32(hL==hM)
goto bG
ax:jj= *_i64(a,uint32(b))
jk= *_i64(a,uint32(b)+8)
*_i64(a,uint32(H)+8)=jk
*_i64(a,uint32(H))=jj
if uint32(G)<17{goto C
}
jl= *_i64(a,uint32(b)+16)
bF= *_i32(a,uint32(c)+12)
jm= *_i64(a,uint32(b)+24)
*_i64(a,uint32(bF)+24)=jm
*_i64(a,uint32(bF)+16)=jl
if uint32(G)<33{goto C
}
aa=bF+32
aX=b+48
bH:dQ=16
dR=aX-dQ
jn= *_i64(a,uint32(dR))
jo= *_i64(a,uint32(dR)+8)
*_i64(a,uint32(aa)+8)=jo
*_i64(a,uint32(aa))=jn
jp= *_i64(a,uint32(aX))
jq= *_i64(a,uint32(aX)+8)
*_i64(a,uint32(aa+24))=jq
*_i64(a,uint32(aa+dQ))=jp
dS=32
dT=aa+dS
if uint32(dT)<uint32(bF+G){aa=dT
aX=aX+dS
goto bH
}
goto d
ay:jr= *_i64(a,uint32(b))
js= *_i64(a,uint32(b)+8)
*_i64(a,uint32(H)+8)=js
*_i64(a,uint32(H))=jr
dU=j-b
dV=H+dU
if 17<=uint32(dU){goto bI
}
bJ:aZ=j
ck=dV
goto az
bI:ab=H+16
aY=b+32
bK:dW=16
dX=aY-dW
jt= *_i64(a,uint32(dX))
ju= *_i64(a,uint32(dX)+8)
*_i64(a,uint32(ab)+8)=ju
*_i64(a,uint32(ab))=jt
jv= *_i64(a,uint32(aY))
jw= *_i64(a,uint32(aY)+8)
*_i64(a,uint32(ab+24))=jw
*_i64(a,uint32(ab+dW))=jv
dY=32
dZ=ab+dY
if uint32(dZ)<uint32(dV){ab=dZ
aY=aY+dY
goto bK
}
goto bJ
aA:cl=aZ
cm=ck
d2=d1
bL:hN=int32(*_u8(a,uint32(cl)))
*_u8(a,uint32(cm))=uint8(hN)
cn=1
d3=cm+cn
d4=cl+cn
d5=d2-cn
if d5!=0{cl=d4
cm=d3
d2=d5
goto bL
}
d6=d4
d7=d3
goto aB
D:if uint32(E)<=uint32(aO){goto A
}
il=base.B2i32(uint32(E)<uint32(g))
if uint32(E)<uint32(g){goto bM
}
fb=o
bN:a7=fb+E
im= *_i32(a,uint32(a7))
in= *_i32(a,uint32(d))
if im!=in{goto A
}
hm= *_i64(a,uint32(d)+1)
fc=aR+base.I32_wrap_i64(int64(uint64(hm*-3523014627327384477)>>(uint(bv)%64)))<<2
L= *_i32(a,uint32(fc))
*_i32(a,uint32(fc))=bC
if uint32(L)<=uint32(aO){goto I
}
io=base.B2i32(uint32(L)<uint32(g))
if uint32(L)<uint32(g){goto bO
}
fd=o
bP:a8=fd+L
jM= *_i64(a,uint32(a8))
if jM!=hm{goto I
}
cC=d+1
z=d+9
a9=a8+8
if uint32(L)<uint32(g){goto bQ
}
cD=e
bR:fe=z+(cD-a9)
if uint32(fe)<uint32(e){goto bS
}
bK=e
bT:ff=bK-3
if uint32(z)<uint32(ff){goto bU
}
ba=a9
an=z
bV:if uint32(bK-1)<=uint32(an){cE=ba
ao=an
goto J
}
ip=int32(*_u16(a,uint32(ba)))
iq=int32(*_u16(a,uint32(an)))
if ip!=iq{cE=ba
ao=an
goto J
}
fn=2
cE=ba+fn
ao=an+fn
J:if uint32(ao)<uint32(bK){goto bW
}
fo=ao
bX:N=fo-z
K:if cD==N+a9{goto bY
}
fB=N
bZ:cH=fB+8
bM=bC-L
if uint32(L)<uint32(g){goto b0
}
cI=f
b1:if uint32(a8)<=uint32(cI){t=cH
i=cC
u=bM
goto a
}
if uint32(cC)<=uint32(b){t=cH
i=cC
u=bM
goto a
}
bc=d
bN=a8-1
cJ=cH
b2:ix=int32(*_u8(a,uint32(bc)))
iy=int32(*_u8(a,uint32(bN)))
if ix!=iy{goto a8
}
fC=1
fD=bc-fC
fE=cJ+fC
if uint32(cI)<uint32(bN){goto b3
}
b4:t=fE
i=fD+1
u=bM
goto a
a9:eh=aP
goto ba
bb:cp=aQ
goto bc
b5:I=int32(uint32(base.I32_ctz(el^em))>>3)
goto F
bd:bG=ej
goto be
bf:el= *_i32(a,uint32(a1))
em= *_i32(a,uint32(y))
if el!=em{goto b5
}
hg=12
ac=0
b6:en=ac+(d+hg)
if uint32(ek)<=uint32(en){goto b7
}
eo=ac+4
ep= *_i32(a,uint32(ac+(a0+hg)))
eq= *_i32(a,uint32(en))
if ep==eq{ac=eo
goto b6
}
I=int32(uint32(base.I32_ctz(eq^ep))>>3)+eo
goto F
b7:er=4
a2=a1+ac+er
ad=y+ac+er
goto bg
bh:h1=int32(*_u8(a,uint32(cq)))
h2=int32(*_u8(a,uint32(ae)))
et=ae+base.B2i32(h1==h2)
goto bi
bj:bH=y+I
eu=e-3
if uint32(eu)<=uint32(bH){goto b8
}
ev= *_i32(a,uint32(f))
ew= *_i32(a,uint32(bH))
if ev!=ew{goto b9
}
ex=4
ey=y+I
af=0
ca:ez=ey+ex+af
if uint32(eu)<=uint32(ez){goto cb
}
eA=af+4
eB= *_i32(a,uint32(af+(f+ex)))
eC= *_i32(a,uint32(ez))
if eB==eC{af=eA
goto ca
}
cs=int32(uint32(base.I32_ctz(eB^eC))>>3)+eA
L:eG=cs+I
goto bk
b9:cs=int32(uint32(base.I32_ctz(ev^ew))>>3)
goto L
o:if uint32(ah)<uint32(e){goto cc
}
eF=ah
cd:cs=eF-bH
goto L
M:if uint32(e-1)<=uint32(ag){cr=a3
ah=ag
goto o
}
h3=int32(*_u16(a,uint32(a3)))
h4=int32(*_u16(a,uint32(ag)))
if h3!=h4{cr=a3
ah=ag
goto o
}
eE=2
cr=a3+eE
ah=ag+eE
goto o
b8:a3=f
ag=bH
goto M
cb:eD=4
a3=f+af+eD
ag=ey+af+eD
goto M
cc:h5=int32(*_u8(a,uint32(cr)))
h6=int32(*_u8(a,uint32(ah)))
eF=ah+base.B2i32(h5==h6)
goto cd
bl:cv=cb
goto bm
bo:ai=cw
l=a4+1
goto l
bp:if uint32(b)<uint32(a4){bI=bI-1
a4=eJ
cw=eK
goto bn
}
goto bq
br:jy= *_i64(a,uint32(b))
jz= *_i64(a,uint32(b)+8)
*_i64(a,uint32(K)+8)=jz
*_i64(a,uint32(K))=jy
if uint32(J)<17{goto B
}
jA= *_i64(a,uint32(b)+16)
bJ= *_i32(a,uint32(c)+12)
jB= *_i64(a,uint32(b)+24)
*_i64(a,uint32(bJ)+24)=jB
*_i64(a,uint32(bJ)+16)=jA
if uint32(J)<33{goto B
}
aj=bJ+32
a5=b+48
ce:eL=16
eM=a5-eL
jC= *_i64(a,uint32(eM))
jD= *_i64(a,uint32(eM)+8)
*_i64(a,uint32(aj)+8)=jD
*_i64(a,uint32(aj))=jC
jE= *_i64(a,uint32(a5))
jF= *_i64(a,uint32(a5)+8)
*_i64(a,uint32(aj+24))=jF
*_i64(a,uint32(aj+eL))=jE
eN=32
eO=aj+eN
if uint32(eO)<uint32(bJ+J){aj=eO
a5=a5+eN
goto ce
}
goto m
bs:jG= *_i64(a,uint32(b))
jH= *_i64(a,uint32(b)+8)
*_i64(a,uint32(K)+8)=jH
*_i64(a,uint32(K))=jG
eP=j-b
eQ=K+eP
if 17<=uint32(eP){goto cf
}
cg:al=j
cx=eQ
goto bt
cf:ak=K+16
a6=b+32
ch:eR=16
eS=a6-eR
jI= *_i64(a,uint32(eS))
jJ= *_i64(a,uint32(eS)+8)
*_i64(a,uint32(ak)+8)=jJ
*_i64(a,uint32(ak))=jI
jK= *_i64(a,uint32(a6))
jL= *_i64(a,uint32(a6)+8)
*_i64(a,uint32(ak+24))=jL
*_i64(a,uint32(ak+eR))=jK
eT=32
eU=ak+eT
if uint32(eU)<uint32(eQ){ak=eU
a6=a6+eT
goto ch
}
goto cg
bu:e0=al
e1=cx
goto bw
bM:fb=aP
goto bN
I:fF=4
A=d+fF
bd=a7+fF
if uint32(E)<uint32(g){goto ci
}
cK=e
cj:fG=A+(cK-bd)
if uint32(fG)<uint32(e){goto ck
}
bO=e
cl:fH=bO-3
if uint32(A)<uint32(fH){goto cm
}
be=bd
at=A
cn:if uint32(bO-1)<=uint32(at){cL=be
au=at
goto N
}
iz=int32(*_u16(a,uint32(be)))
iA=int32(*_u16(a,uint32(at)))
if iz!=iA{cL=be
au=at
goto N
}
fP=2
cL=be+fP
au=at+fP
N:if uint32(au)<uint32(bO){goto co
}
fQ=au
cp:O=fQ-A
O:if cK==O+bd{goto cq
}
f3=O
cr:cO=f3+4
bQ=T-E
if uint32(E)<uint32(g){goto cs
}
cP=f
ct:if uint32(a7)<=uint32(cP){goto cu
}
if uint32(d)<=uint32(b){goto cv
}
f4=1
bR=a7-f4
bg=d-f4
cQ=cO
cw:iH=int32(*_u8(a,uint32(bg)))
iI=int32(*_u8(a,uint32(bR)))
if iH!=iI{goto cx
}
f5=1
f6=bg-f5
f7=cQ+f5
if uint32(cP)<uint32(bR){goto cy
}
cz:t=f7
i=f6+1
u=bQ
goto a
bO:fd=aP
goto bP
bQ:cD=aQ
goto bR
cA:N=int32(uint32(base.I32_ctz(fg^fh))>>3)
goto K
bS:bK=fe
goto bT
bU:fg= *_i32(a,uint32(a9))
fh= *_i32(a,uint32(z))
if fg!=fh{goto cA
}
am=0
cB:fi=am+(d+13)
if uint32(ff)<=uint32(fi){goto cC
}
fj=am+4
fk= *_i32(a,uint32(am+(a8+12)))
fl= *_i32(a,uint32(fi))
if fk==fl{am=fj
goto cB
}
N=int32(uint32(base.I32_ctz(fl^fk))>>3)+fj
goto K
cC:fm=4
ba=a9+am+fm
an=z+am+fm
goto bV
bW:ir=int32(*_u8(a,uint32(cE)))
is=int32(*_u8(a,uint32(ao)))
fo=ao+base.B2i32(ir==is)
goto bX
bY:bL=z+N
fp=e-3
if uint32(fp)<=uint32(bL){goto cD
}
fq= *_i32(a,uint32(f))
fr= *_i32(a,uint32(bL))
if fq!=fr{goto cE
}
fs=4
ft=z+N
ap=0
cF:fu=ft+fs+ap
if uint32(fp)<=uint32(fu){goto cG
}
fv=ap+4
fw= *_i32(a,uint32(ap+(f+fs)))
fx= *_i32(a,uint32(fu))
if fw==fx{ap=fv
goto cF
}
cG=int32(uint32(base.I32_ctz(fw^fx))>>3)+fv
P:fB=cG+N
goto bZ
cE:cG=int32(uint32(base.I32_ctz(fq^fr))>>3)
goto P
p:if uint32(ar)<uint32(e){goto cH
}
fA=ar
cI:cG=fA-bL
goto P
Q:if uint32(e-1)<=uint32(aq){cF=bb
ar=aq
goto p
}
it=int32(*_u16(a,uint32(bb)))
iu=int32(*_u16(a,uint32(aq)))
if it!=iu{cF=bb
ar=aq
goto p
}
fz=2
cF=bb+fz
ar=aq+fz
goto p
cD:bb=f
aq=bL
goto Q
cG:fy=4
bb=f+ap+fy
aq=ft+ap+fy
goto Q
cH:iv=int32(*_u8(a,uint32(cF)))
iw=int32(*_u8(a,uint32(ar)))
fA=ar+base.B2i32(iv==iw)
goto cI
b0:cI=cb
goto b1
b3:if uint32(b)<uint32(bc){bc=fD
bN=bN-1
cJ=fE
goto b2
}
goto b4
ci:cK=aQ
goto cj
cJ:O=int32(uint32(base.I32_ctz(fI^fJ))>>3)
goto O
ck:bO=fG
goto cl
cm:fI= *_i32(a,uint32(bd))
fJ= *_i32(a,uint32(A))
if fI!=fJ{goto cJ
}
hh=8
as=0
cK:fK=as+(d+hh)
if uint32(fH)<=uint32(fK){goto cL
}
fL=as+4
fM= *_i32(a,uint32(as+(a7+hh)))
fN= *_i32(a,uint32(fK))
if fM==fN{as=fL
goto cK
}
O=int32(uint32(base.I32_ctz(fN^fM))>>3)+fL
goto O
cL:fO=4
be=bd+as+fO
at=A+as+fO
goto cn
co:iB=int32(*_u8(a,uint32(cL)))
iC=int32(*_u8(a,uint32(au)))
fQ=au+base.B2i32(iB==iC)
goto cp
cq:bP=A+O
fR=e-3
if uint32(fR)<=uint32(bP){goto cM
}
fS= *_i32(a,uint32(f))
fT= *_i32(a,uint32(bP))
if fS!=fT{goto cN
}
fU=4
fV=A+O
av=0
cO:fW=fV+fU+av
if uint32(fR)<=uint32(fW){goto cP
}
fX=av+4
fY= *_i32(a,uint32(av+(f+fU)))
fZ= *_i32(a,uint32(fW))
if fY==fZ{av=fX
goto cO
}
cN=int32(uint32(base.I32_ctz(fY^fZ))>>3)+fX
R:f3=cN+O
goto cr
cN:cN=int32(uint32(base.I32_ctz(fS^fT))>>3)
goto R
q:if uint32(ax)<uint32(e){goto cQ
}
f2=ax
cR:cN=f2-bP
goto R
S:if uint32(e-1)<=uint32(aw){cM=bf
ax=aw
goto q
}
iD=int32(*_u16(a,uint32(bf)))
iE=int32(*_u16(a,uint32(aw)))
if iD!=iE{cM=bf
ax=aw
goto q
}
f1=2
cM=bf+f1
ax=aw+f1
goto q
cM:bf=f
aw=bP
goto S
cP:f0=4
bf=f+av+f0
aw=fV+av+f0
goto S
cQ:iF=int32(*_u8(a,uint32(cM)))
iG=int32(*_u8(a,uint32(ax)))
f2=ax+base.B2i32(iF==iG)
goto cR
cs:cP=cb
goto ct
cu:t=cO
i=d
u=bQ
goto a
cv:t=cO
i=d
u=bQ
goto a
cx:t=cQ
i=bg+1
u=bQ
goto a
cy:if uint32(b)<uint32(bg){bR=bR-1
bg=f6
cQ=f7
goto cw
}
goto cz
T:iY= *_i32(a,uint32(c)+12)
*_i32(a,uint32(c)+12)=iY+P
iZ= *_i32(a,uint32(c)+4)
aB=iZ
goto z
a1:jN= *_i64(a,uint32(b))
jO= *_i64(a,uint32(b)+8)
*_i64(a,uint32(Q)+8)=jO
*_i64(a,uint32(Q))=jN
if uint32(P)<17{goto T
}
jP= *_i64(a,uint32(b)+16)
bS= *_i32(a,uint32(c)+12)
jQ= *_i64(a,uint32(b)+24)
*_i64(a,uint32(bS)+24)=jQ
*_i64(a,uint32(bS)+16)=jP
if uint32(P)<33{goto T
}
ay=bS+32
bh=b+48
cS:f8=16
f9=bh-f8
jR= *_i64(a,uint32(f9))
jS= *_i64(a,uint32(f9)+8)
*_i64(a,uint32(ay)+8)=jS
*_i64(a,uint32(ay))=jR
jT= *_i64(a,uint32(bh))
jU= *_i64(a,uint32(bh)+8)
*_i64(a,uint32(ay+24))=jU
*_i64(a,uint32(ay+f8))=jT
ga=32
gb=ay+ga
if uint32(gb)<uint32(bS+P){ay=gb
bh=bh+ga
goto cS
}
goto k
a2:jV= *_i64(a,uint32(b))
jW= *_i64(a,uint32(b)+8)
*_i64(a,uint32(Q)+8)=jW
*_i64(a,uint32(Q))=jV
gc=j-b
gd=Q+gc
if 17<=uint32(gc){goto cT
}
cU:aA=j
cR=gd
goto a3
cT:az=Q+16
bi=b+32
cV:ge=16
gf=bi-ge
jX= *_i64(a,uint32(gf))
jY= *_i64(a,uint32(gf)+8)
*_i64(a,uint32(az)+8)=jY
*_i64(a,uint32(az))=jX
jZ= *_i64(a,uint32(bi))
j0= *_i64(a,uint32(bi)+8)
*_i64(a,uint32(az+24))=j0
*_i64(a,uint32(az+ge))=jZ
gg=32
gh=az+gg
if uint32(gh)<uint32(gd){az=gh
bi=bi+gg
goto cV
}
goto cU
a4:gn=aA
gp=cR
goto a6
aD:br=bj
bs=aE
bt=bl
bu=aE
goto i
aG:hq= -3523014627193167104
*_i32(a,uint32(C+base.I32_wrap_i64(int64(uint64(b5*hq)>>(uint(k)%64)))<<2))=aF
j4= *_i64(a,uint32(bm))
bY=base.I32_wrap_i64(int64(uint64(j4*hq)>>(uint(k)%64)))
goto f
aF:hp= -3523014627193847808
*_i32(a,uint32(C+base.I32_wrap_i64(int64(uint64(b5*hp)>>(uint(k)%64)))<<2))=aF
j3= *_i64(a,uint32(bm))
bY=base.I32_wrap_i64(int64(uint64(j3*hp)>>(uint(k)%64)))
goto f
aE:ho= -3523014627271114752
*_i32(a,uint32(C+base.I32_wrap_i64(int64(uint64(b5*ho)>>(uint(k)%64)))<<2))=aF
j2= *_i64(a,uint32(bm))
bY=base.I32_wrap_i64(int64(uint64(j2*ho)>>(uint(k)%64)))
goto f
cW:br=bZ
bs=h
bt=aG
bu=h
goto i
g:goto cW
aI:gH=aP
goto aJ
aK:c9=aQ
goto aL
cX:R=int32(uint32(base.I32_ctz(gL^gM))>>3)
goto y
aM:b1=gJ
goto aN
aO:gL= *_i32(a,uint32(bo))
gM= *_i32(a,uint32(B))
if gL!=gM{goto cX
}
hi=8
aH=0
cY:gN=aH+(h+hi)
if uint32(gK)<=uint32(gN){goto cZ
}
gO=aH+4
gP= *_i32(a,uint32(aH+(c8+hi)))
gQ= *_i32(a,uint32(gN))
if gP==gQ{aH=gO
goto cY
}
R=int32(uint32(base.I32_ctz(gQ^gP))>>3)+gO
goto y
cZ:gR=4
bp=bo+aH+gR
aI=B+aH+gR
goto aP
aQ:i8=int32(*_u8(a,uint32(da)))
i9=int32(*_u8(a,uint32(aJ)))
gT=aJ+base.B2i32(i8==i9)
goto aR
aS:b2=B+R
gU=e-3
if uint32(gU)<=uint32(b2){goto c0
}
gV= *_i32(a,uint32(f))
gW= *_i32(a,uint32(b2))
if gV!=gW{goto c1
}
gX=4
gY=B+R
aK=0
c2:gZ=gY+gX+aK
if uint32(gU)<=uint32(gZ){goto c3
}
g0=aK+4
g1= *_i32(a,uint32(aK+(f+gX)))
g2= *_i32(a,uint32(gZ))
if g1==g2{aK=g0
goto c2
}
dc=int32(uint32(base.I32_ctz(g1^g2))>>3)+g0
U:dd=dc+R
goto aT
c1:dc=int32(uint32(base.I32_ctz(gV^gW))>>3)
goto U
r:if uint32(aM)<uint32(e){goto c4
}
g5=aM
c5:dc=g5-b2
goto U
V:if uint32(e-1)<=uint32(aL){db=bq
aM=aL
goto r
}
ja=int32(*_u16(a,uint32(bq)))
jb=int32(*_u16(a,uint32(aL)))
if ja!=jb{db=bq
aM=aL
goto r
}
g4=2
db=bq+g4
aM=aL+g4
goto r
c0:bq=f
aL=b2
goto V
c3:g3=4
bq=f+aK+g3
aL=gY+aK+g3
goto V
c4:jc=int32(*_u8(a,uint32(db)))
jd=int32(*_u8(a,uint32(aM)))
g5=aM+base.B2i32(jc==jd)
goto c5
aU:j5= *_i64(a,uint32(h))
g6= *_i32(a,uint32(c)+12)
j6= *_i64(a,uint32(h)+8)
*_i64(a,uint32(g6)+8)=j6
*_i64(a,uint32(g6))=j5
je= *_i32(a,uint32(c)+4)
aN=je
goto aV
aW: *_i32(a,uint32(c)+36)=2
jg= *_i32(a,uint32(c))
*_i32(a,uint32(c)+40)=(aN-jg)>>3
goto aX
a0:ht= *_i64(a,uint32(h))
b6=ht
b3=base.I32_wrap_i64(int64(uint64(ht*-3523014627193167104)>>(uint(k)%64)))
goto h
aZ:hs= *_i64(a,uint32(h))
b6=hs
b3=base.I32_wrap_i64(int64(uint64(hs*-3523014627193847808)>>(uint(k)%64)))
goto h
aY:hr= *_i64(a,uint32(h))
b6=hr
b3=base.I32_wrap_i64(int64(uint64(hr*-3523014627271114752)>>(uint(k)%64)))
goto h
}
func Fn14973(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var gy,b,cX,U,V,W,cY,cZ,k,i,d,ap,c0,c1,gz,bx int32
var gA,c2,gB,c3,c4,aT,aU,aV,e,c5,c6,gC,by,gD,c7,gE int32
var c8,c9,aW,aX,aY,l,da,db,gF,bz,gG,dc,gH,dd,de,aZ int32
var a0,a1,g,x,df,dg,dh,gI,di,bA,gJ,dj,dk,gK,dl,X int32
var q,r,s,a2,c,Y,bB,aq,a3,a4,dm,y,gL,gM,gN,a5 int32
var F,a6,bC,bD,bE,bF,ar,a7,a8,a9,ba,bb,j,dn,gO,as int32
var gP,do,gQ,dp,gR,dq,gS,dr,gT,ds,gU,bG,gV,dt,du,gW int32
var gX,dv,dw,gY,gZ,dx,dy,g0,g1,dz,dA,g2,g3,bH,bI,g4 int32
var dB,g5,bJ,bK,bL,bM,dC,g6,bN,bO,dD,bP,bQ,dE,g7,bR int32
var bS,dF,bT,dG,dH,bU,dI,dJ,dK,dL,dM,dN,dO,dP,dQ,dR int32
var dS,dT,dU,dV,dW,dX,dY,u,v,w,at,n,o,p,z,G int32
var H,au,I,av,dZ,A,d0,Z,aw,bV,bW,bX,d1,d2,ax,bc int32
var aa,bY,d3,g8,g9,d4,d5,ha,hb,d6,bZ,d7,hc,d8,d9,b0 int32
var ea,hd,bd,be,ay,b1,eb,b2,b3,b4,ec,ed,ee,ef,eg,eh int32
var ei,ej,ab,ek,el,em,J,en,ac,az,b5,b6,b7,eo,ep,aA int32
var bf,bg,he,eq,er,es,hf,hg,et,b8,aB,aC,bh,aD,aE,eu int32
var b9,ev,ew,ex,ca,cb,ey,ez,hh,hi,eA,eB,h,cc,cd,B int32
var ad,aF,eC,ce,cf,cg,eD,eE,aG,bi,ae,ch,eF,hj,hk,eG int32
var eH,hl,hm,eI,ci,eJ,hn,eK,eL,eM,eN,eO,cj,eP,ho,bj int32
var aH,ck,bk,eQ,eR,eS,eT,eU,eV,eW,eX,af,K,aI,eY,cl int32
var cm,cn,eZ,e0,aJ,bl,bm,hp,e1,e2,e3,hq,hr,e4,co,L int32
var N,ag,O,e5,e6,e7,e8,cp,cq,e9,fa,hs,ht,fb,fc,cr int32
var cs,C,ah,aK,fd,ct,cu,cv,fe,ff,aL,bn,ai,cw,fg,hu int32
var hv,fh,fi,hw,hx,fj,cx,fk,hy,fl,fm,fn,fo,fp,cy,fq int32
var hz,bo,aM,cz,bp,fr,fs,ft,fu,fv,fw,fx,fy,aj,P,aN int32
var fz,cA,cB,cC,fA,fB,aO,bq,br,hA,fC,fD,fE,hB,hC,fF int32
var cD,Q,R,ak,S,fG,fH,fI,fJ,cE,cF,fK,fL,hD,hE,fM int32
var fN,cG,cH,t,al,D,aP,hF,fO,fP,cI,cJ,cK,fQ,fR,fS int32
var am,fT,cL,fU,hG,hH,fV,hI,fW,hJ,hK,fX,cM,fY,fZ,aQ int32
var hL,f0,f1,hM,f2,f3,f4,cN,f5,f6,hN,aR,bs,bt,bu,an int32
var T,ao,hO,f7,f8,cO,cP,cQ,f9,cR,ga,aS,gb,hP,gc,gd int32
var ge,hQ,hR,gf,cS,bv,bw,gg,gh,gi,cT,gj,cU,gk,hS,gl int32
var gm,hT,hU,gn,hV,hW,cV,cW,E,gp,hX,gq,gr,gs,gt,gu int32
var gv,gw,f int32
var gx int64
gy=m.G0
b=gy-32
m.G0=b
cX= -20
if uint32(l1)<6{f=cX
goto a
}
if uint32(l3)<10{f=cX
goto a
}
U=int32(*_u16(a,uint32(l2)+4))
V=int32(*_u16(a,uint32(l2)))
W=int32(*_u16(a,uint32(l2)+2))
cY=U+(V+W)+6
if uint32(l3)<uint32(cY){goto w
}
cZ=3
k=int32(uint32(l1+cZ)>>2)
if uint32(l1)<uint32(k*cZ){goto x
}
if V==0{goto y
}
i=l2+6
d=i+V
ap=int32(*_u16(a,uint32(l4)+2))
if 4<=uint32(V){goto z
}
bx=int32(*_u8(a,uint32(i)))
switch V-2{case 0:c2=bx
goto k
case 1:goto A
default:c3=bx
}
B:c4=int32(*_u8(a,uint32(d-1)))
if c4==0{goto C
}
aT=c3
aU=i
aV=base.I32_clz(c4)-V<<3+9
D:if W==0{goto E
}
e=W+d
if 4<=uint32(W){goto F
}
by=int32(*_u8(a,uint32(d)))
switch W-2{case 0:c7=by
goto l
case 1:goto G
default:c8=by
}
H:c9=int32(*_u8(a,uint32(e-1)))
if c9==0{goto I
}
aW=d
aX=c8
aY=base.I32_clz(c9)-W<<3+9
J:if U==0{f= -72
goto a
}
l=U+e
if 4<=uint32(U){goto K
}
bz=int32(*_u8(a,uint32(e)))
switch U-2{case 0:dc=bz
goto m
case 1:goto L
default:dd=bz
}
M:de=int32(*_u8(a,uint32(l-1)))
if de==0{goto N
}
aZ=e
a0=dd
a1=base.I32_clz(de)-U<<3+9
O:g=b+12
x=l3-cY
if x==0{goto P
}
*_i32(a,uint32(g)+12)=l
df=4
*_i32(a,uint32(g)+16)=l+df
if uint32(df)<=uint32(x){goto Q
}
*_i32(a,uint32(g)+8)=l
bA=int32(*_u8(a,uint32(l)))
*_i32(a,uint32(g))=bA
switch x-2{case 0:dk=bA
goto n
case 1:goto R
default:}
S:dl=int32(*_u8(a,uint32(l+x-1)))
if dl==0{goto T
}
*_i32(a,uint32(g)+4)=base.I32_clz(dl)-x<<3+9
X=x
d:if 4294967176<uint32(X){f=X
goto a
}
q=l0+k
r=q+k
s=r+k
a2=4
c=l4+a2
Y=l0+l1
bB=Y-3
aq=l2+10
a3=d+a2
a4=e+a2
if uint32(k*-3+l1)<uint32(a2){goto U
}
dm= *_i32(a,uint32(b)+12)
if uint32(bB)<=uint32(s){goto V
}
y=(0-ap)&31
gL= *_i32(a,uint32(b)+20)
gM= *_i32(a,uint32(b)+16)
gN= *_i32(a,uint32(b)+28)
a5=gL
F=l0+2
a6=aT
bC=aY
bD=aV
bE=a1
bF=gM
ar=aU
a7=aW
a8=aX
a9=aZ
ba=a0
bb=dm
W:j=1
dn=c+int32(uint32(a6<<(uint(bD)%32))>>(uint(y)%32))<<(uint(j)%32)
gO=int32(*_u8(a,uint32(dn)))
as=F-2
gP=int32(*_u8(a,uint32(dn)+1))
*_u8(a,uint32(as))=uint8(gP)
do=c+int32(uint32(a8<<(uint(bC)%32))>>(uint(y)%32))<<(uint(j)%32)
gQ=int32(*_u8(a,uint32(do)))
dp=as+k
gR=int32(*_u8(a,uint32(do)+1))
*_u8(a,uint32(dp))=uint8(gR)
dq=c+int32(uint32(ba<<(uint(bE)%32))>>(uint(y)%32))<<(uint(j)%32)
gS=int32(*_u8(a,uint32(dq)))
dr=as+k<<1
gT=int32(*_u8(a,uint32(dq)+1))
*_u8(a,uint32(dr))=uint8(gT)
ds=c+int32(uint32(bb<<(uint(bF)%32))>>(uint(y)%32))<<(uint(j)%32)
gU=int32(*_u8(a,uint32(ds)))
bG=as+k*3
gV=int32(*_u8(a,uint32(ds)+1))
*_u8(a,uint32(bG))=uint8(gV)
dt=bD+gO
du=c+int32(uint32(a6<<(uint(dt)%32))>>(uint(y)%32))<<(uint(j)%32)
gW=int32(*_u8(a,uint32(du)))
gX=int32(*_u8(a,uint32(du)+1))
*_u8(a,uint32(as+j))=uint8(gX)
dv=bC+gQ
dw=c+int32(uint32(a8<<(uint(dv)%32))>>(uint(y)%32))<<(uint(j)%32)
gY=int32(*_u8(a,uint32(dw)))
gZ=int32(*_u8(a,uint32(dw)+1))
*_u8(a,uint32(dp+j))=uint8(gZ)
dx=bE+gS
dy=c+int32(uint32(ba<<(uint(dx)%32))>>(uint(y)%32))<<(uint(j)%32)
g0=int32(*_u8(a,uint32(dy)))
g1=int32(*_u8(a,uint32(dy)+1))
*_u8(a,uint32(dr+j))=uint8(g1)
dz=bF+gU
dA=c+int32(uint32(bb<<(uint(dz)%32))>>(uint(y)%32))<<(uint(j)%32)
g2=int32(*_u8(a,uint32(dA)))
g3=int32(*_u8(a,uint32(dA)+1))
*_u8(a,uint32(bG+j))=uint8(g3)
bH=dz+g2
*_i32(a,uint32(b)+16)=bH
bI=dt+gW
g4=base.B2i32(uint32(ar)<uint32(aq))
if uint32(ar)<uint32(aq){goto X
}
dB=ar-int32(uint32(bI)>>3)
g5= *_i32(a,uint32(dB))
bJ=g5
bK=dB
bL=bI&7
Y:bM=dv+gY
if uint32(a7)<uint32(a3){goto Z
}
dC=a7-int32(uint32(bM)>>3)
g6= *_i32(a,uint32(dC))
bN=dC
bO=g6
dD=g4
bP=bM&7
aa:bQ=dx+g0
if uint32(a9)<uint32(a4){goto ab
}
dE=a9-int32(uint32(bQ)>>3)
g7= *_i32(a,uint32(dE))
bR=dE
bS=g7
dF=dD
bT=bQ&7
ac:if uint32(gN)<=uint32(a5){goto ad
}
dJ=a5
dK=bb
ae: *_i32(a,uint32(b)+20)=dJ
dL=F
dM=F+k<<1
dN=bJ
dO=bP
dP=bL
dQ=bT
dR=F+k*3
dS=bK
dT=bN
dU=bO
dV=bR
dW=bS
dX=dK
dY=F+k
af: *_i32(a,uint32(b)+12)=dX
u=dL
v=dY
w=dM
at=dN
n=dO
o=dP
p=dQ
z=dR
G=dS
H=dT
au=dU
I=dV
av=dW
ag:if uint32(q)<uint32(u){goto ah
}
if uint32(r)<uint32(v){goto ai
}
if uint32(s)<uint32(w){f= -20
goto a
}
if 4<=q-u{goto aj
}
if 32<uint32(o){b2=u
b3=at
b4=o
goto e
}
if uint32(aq)<=uint32(G){goto ak
}
if G==i{ec=u
ed=at
ee=o
goto o
}
d8=int32(uint32(o)>>3)
d9=G-i
if uint32(d8)<uint32(d9){goto al
}
b0=d9
am:ea=G-b0
hd= *_i32(a,uint32(ea))
bd=u
be=hd
ay=o-b0<<3
b1=ea
p:eb=(0-ap)&31
if 32<uint32(ay){goto an
}
ej=bd
ab=eb
ek=be
el=ay
em=b1
ao:J=ej
en=ek
ac=el
az=em
ap:if uint32(aq)<=uint32(az){goto aq
}
if az==i{goto ar
}
b5=int32(uint32(ac)>>3)
b6=az-i
if uint32(b5)<uint32(b6){goto as
}
b7=b6
at:eo=b7
ep=base.B2i32(uint32(b5)<=uint32(b6))
aA=ac-b7<<3
au:bf=az-eo
bg= *_i32(a,uint32(bf))
he=base.B2i32(uint32(q)<=uint32(J))
if ep!=0{goto av
}
eq=1
aw:if eq!=0{goto ax
}
er=1
es=c+int32(uint32(bg<<(uint(aA)%32))>>(uint(ab)%32))<<(uint(er)%32)
hf=int32(*_u8(a,uint32(es)))
hg=int32(*_u8(a,uint32(es)+1))
*_u8(a,uint32(J))=uint8(hg)
et=J+er
b8=aA+hf
if uint32(b8)<=32{J=et
en=bg
ac=b8
az=bf
goto ap
}
aB=et
aC=ab
bh=bg
aD=b8
aE=24037152
f:if uint32(q)<=uint32(aB){h=aC
cc=aD
cd=aE
goto q
}
eu=aB
b9=aC
ev=bh
ew=aD
ex=aE
ay:ca=eu
cb=ew
az:ey=1
ez=c+int32(uint32(ev<<(uint(cb)%32))>>(uint(b9)%32))<<(uint(ey)%32)
hh=int32(*_u8(a,uint32(ez)))
hi=int32(*_u8(a,uint32(ez)+1))
*_u8(a,uint32(ca))=uint8(hi)
eA=cb+hh
eB=ca+ey
if uint32(eB)<uint32(q){ca=eB
cb=eA
goto az
}
h=b9
cc=eA
cd=ex
q:if 4<=r-v{goto aA
}
if 32<uint32(n){L=v
N=n
ag=au
O=24037152
goto b
}
if uint32(a3)<=uint32(H){goto aB
}
if H!=d{goto aC
}
eK=v
eL=n
eM=au
aD:eQ=eK
eR=eL
eS=d
eT=eM
aE:eU=eQ
eV=eS
eW=eT
eX=eR
aF:af=eX
K=eU
aI=eV
eY=eW
aG:if uint32(a3)<=uint32(aI){goto aH
}
if aI==d{goto aI
}
cl=int32(uint32(af)>>3)
cm=aI-d
if uint32(cl)<uint32(cm){goto aJ
}
cn=cm
aK:eZ=cn
e0=base.B2i32(uint32(cl)<=uint32(cm))
aJ=af-cn<<3
aL:bl=aI-eZ
bm= *_i32(a,uint32(bl))
hp=base.B2i32(uint32(r)<=uint32(K))
if e0!=0{goto aM
}
e1=1
aN:if e1!=0{goto aO
}
e2=1
e3=c+int32(uint32(bm<<(uint(aJ)%32))>>(uint(h)%32))<<(uint(e2)%32)
hq=int32(*_u8(a,uint32(e3)))
hr=int32(*_u8(a,uint32(e3)+1))
*_u8(a,uint32(K))=uint8(hr)
e4=K+e2
co=hq+aJ
if uint32(co)<=32{af=co
K=e4
aI=bl
eY=bm
goto aG
}
L=e4
N=co
ag=bm
O=24037152
b:if uint32(r)<=uint32(L){cr=N
cs=O
goto r
}
e5=L
e6=N
e7=O
e8=ag
aP:cp=e5
cq=e6
aQ:e9=1
fa=c+int32(uint32(e8<<(uint(cq)%32))>>(uint(h)%32))<<(uint(e9)%32)
hs=int32(*_u8(a,uint32(fa)))
ht=int32(*_u8(a,uint32(fa)+1))
*_u8(a,uint32(cp))=uint8(ht)
fb=hs+cq
fc=cp+e9
if uint32(fc)<uint32(r){cp=fc
cq=fb
goto aQ
}
cr=fb
cs=e7
r:if 4<=s-w{goto aR
}
if 32<uint32(p){Q=w
R=p
ak=av
S=24037152
goto c
}
if uint32(a4)<=uint32(I){goto aS
}
if I!=e{goto aT
}
fl=w
fm=p
fn=av
aU:fr=fl
fs=fm
ft=e
fu=fn
aV:fv=fr
fw=ft
fx=fu
fy=fs
aW:aj=fy
P=fv
aN=fw
fz=fx
aX:if uint32(a4)<=uint32(aN){goto aY
}
if aN==e{goto aZ
}
cA=int32(uint32(aj)>>3)
cB=aN-e
if uint32(cA)<uint32(cB){goto a0
}
cC=cB
a1:fA=cC
fB=base.B2i32(uint32(cA)<=uint32(cB))
aO=aj-cC<<3
a2:bq=aN-fA
br= *_i32(a,uint32(bq))
hA=base.B2i32(uint32(s)<=uint32(P))
if fB!=0{goto a3
}
fC=1
a4:if fC!=0{goto a5
}
fD=1
fE=c+int32(uint32(br<<(uint(aO)%32))>>(uint(h)%32))<<(uint(fD)%32)
hB=int32(*_u8(a,uint32(fE)))
hC=int32(*_u8(a,uint32(fE)+1))
*_u8(a,uint32(P))=uint8(hC)
fF=P+fD
cD=hB+aO
if uint32(cD)<=32{aj=cD
P=fF
aN=bq
fz=br
goto aX
}
Q=fF
R=cD
ak=br
S=24037152
c:if uint32(s)<=uint32(Q){cG=R
cH=S
goto s
}
fG=Q
fH=R
fI=S
fJ=ak
a6:cE=fG
cF=fH
a7:fK=1
fL=c+int32(uint32(fJ<<(uint(cF)%32))>>(uint(h)%32))<<(uint(fK)%32)
hD=int32(*_u8(a,uint32(fL)))
hE=int32(*_u8(a,uint32(fL)+1))
*_u8(a,uint32(cE))=uint8(hE)
fM=hD+cF
fN=cE+fK
if uint32(fN)<uint32(s){cE=fN
cF=fM
goto a7
}
cG=fM
cH=fI
s:t= *_i32(a,uint32(b)+16)
if 4<=Y-z{goto a8
}
if 33<=uint32(t){goto a9
}
aQ= *_i32(a,uint32(b)+20)
hL= *_i32(a,uint32(b)+28)
if uint32(hL)<=uint32(aQ){goto ba
}
f2= *_i32(a,uint32(b)+24)
if aQ==f2{bt=t
bu=z
goto g
}
f3=int32(uint32(t)>>3)
f4=aQ-f2
if uint32(f3)<uint32(f4){goto bb
}
cN=f4
bc:f5=t-cN<<3
*_i32(a,uint32(b)+16)=f5
f6=aQ-cN
*_i32(a,uint32(b)+20)=f6
hN= *_i32(a,uint32(f6))
*_i32(a,uint32(b)+12)=hN
aR=f5
bs=z
t:if 32<uint32(aR){bv=aR
bw=bs
goto h
}
bt=aR
bu=bs
g:an=bt
T=bu
bd:ao= *_i32(a,uint32(b)+20)
hO= *_i32(a,uint32(b)+28)
if uint32(hO)<=uint32(ao){goto be
}
f8= *_i32(a,uint32(b)+24)
if ao==f8{gh=ao
gi=an
cT=T
goto bf
}
cO=int32(uint32(an)>>3)
cP=ao-f8
if uint32(cO)<uint32(cP){goto bg
}
cQ=cP
bh:f9=ao-cQ
*_i32(a,uint32(b)+20)=f9
cR=f9
ga=base.B2i32(uint32(cO)<=uint32(cP))
aS=an-cQ<<3
bi: *_i32(a,uint32(b)+16)=aS
gb= *_i32(a,uint32(cR))
*_i32(a,uint32(b)+12)=gb
hP=base.B2i32(uint32(Y)<=uint32(T))
if ga!=0{goto bj
}
gc=1
bk:if gc!=0{goto bl
}
gd=1
ge=c+int32(uint32(gb<<(uint(aS)%32))>>(uint(h)%32))<<(uint(gd)%32)
hQ=int32(*_u8(a,uint32(ge)))
*_i32(a,uint32(b)+16)=aS+hQ
hR=int32(*_u8(a,uint32(ge)+1))
*_u8(a,uint32(T))=uint8(hR)
gf=T+gd
cS= *_i32(a,uint32(b)+16)
if uint32(cS)<=32{an=cS
T=gf
goto bd
}
bv=cS
bw=gf
h:gg=24037152
*_i32(a,uint32(b)+20)=gg
gh=gg
gi=bv
cT=bw
bf:if uint32(Y)<=uint32(cT){cV=gh
cW=gi
goto u
}
gj=cT
bm:cU=gj
bn:gk= *_i32(a,uint32(b)+16)
hS= *_i32(a,uint32(b)+12)
gl=1
gm=c+int32(uint32(hS<<(uint(gk)%32))>>(uint(h)%32))<<(uint(gl)%32)
hT=int32(*_u8(a,uint32(gm)))
*_i32(a,uint32(b)+16)=gk+hT
hU=int32(*_u8(a,uint32(gm)+1))
*_u8(a,uint32(cU))=uint8(hU)
gn=cU+gl
if uint32(gn)<uint32(Y){cU=gn
goto bn
}
hV= *_i32(a,uint32(b)+16)
hW= *_i32(a,uint32(b)+20)
cV=hW
cW=hV
u:E= -20
if cW!=32{goto bo
}
gp=l1
bp:hX= *_i32(a,uint32(b)+24)
if cV!=hX{goto bq
}
gq=gp
br:if cG!=32{goto bs
}
gr=gq
bt:if cH!=e{goto bu
}
gs=gr
bv:if cr!=32{goto bw
}
gt=gs
bx:if cs!=d{goto by
}
gu=gt
bz:if cc!=32{goto bA
}
gv=gu
bB:if cd!=i{goto bC
}
gw=gv
bD:f=gw
a:m.G0=b+32
return f
w:f= -20
goto a
x:f= -20
goto a
y:f= -72
goto a
z:c0=int32(*_u8(a,uint32(d-1)))
if c0==0{f= -1
goto a
}
c1=d-4
gz= *_i32(a,uint32(c1))
aT=gz
aU=c1
aV=8-(base.I32_clz(c0)^31)
goto D
k:gB=int32(*_u8(a,uint32(l2)+7))
c3=gB<<8+c2
goto B
A:gA=int32(*_u8(a,uint32(l2)+8))
c2=gA<<16|bx
goto k
C:f= -20
goto a
E:f= -72
goto a
F:c5=int32(*_u8(a,uint32(e-1)))
if c5==0{f= -1
goto a
}
c6=e-4
gC= *_i32(a,uint32(c6))
aW=c6
aX=gC
aY=8-(base.I32_clz(c5)^31)
goto J
l:gE=int32(*_u8(a,uint32(d)+1))
c8=gE<<8+c7
goto H
G:gD=int32(*_u8(a,uint32(d)+2))
c7=gD<<16|by
goto l
I:f= -20
goto a
K:da=int32(*_u8(a,uint32(l-1)))
if da==0{f= -1
goto a
}
db=l-4
gF= *_i32(a,uint32(db))
aZ=db
a0=gF
a1=8-(base.I32_clz(da)^31)
goto O
m:gH=int32(*_u8(a,uint32(e)+1))
dd=gH<<8+dc
goto M
L:gG=int32(*_u8(a,uint32(e)+2))
dc=gG<<16|bz
goto m
N:f= -20
goto a
P: *_i32(a,uint32(g)+16)=0
gx=0
*_i64(a,uint32(g)+8)=gx
*_i64(a,uint32(g))=gx
X= -72
goto d
Q:dg=l+x
dh=dg-4
*_i32(a,uint32(g)+8)=dh
gI= *_i32(a,uint32(dh))
*_i32(a,uint32(g))=gI
di=int32(*_u8(a,uint32(dg-1)))
if di==0{*_i32(a,uint32(g)+4)=0
X= -1
goto d
}
*_i32(a,uint32(g)+4)=8-(base.I32_clz(di)^31)
X=x
goto d
n:gK=int32(*_u8(a,uint32(l)+1))
*_i32(a,uint32(g))=gK<<8+dk
goto S
R:gJ=int32(*_u8(a,uint32(l)+2))
dj=gJ<<16|bA
*_i32(a,uint32(g))=dj
dk=dj
goto n
T: *_i32(a,uint32(g)+4)=0
X= -20
goto d
U:u=l0
v=q
w=r
at=aT
n=aY
o=aV
p=a1
z=s
G=aU
H=aW
au=aX
I=aZ
av=a0
goto ag
V:dL=l0
dM=r
dN=aT
dO=aY
dP=aV
dQ=a1
dR=s
dS=aU
dT=aW
dU=aX
dV=aZ
dW=a0
dX=dm
dY=q
goto af
X:bJ=a6
bK=ar
bL=bI
goto Y
Z:bN=a7
bO=a8
dD=1
bP=bM
goto aa
ab:bR=a9
bS=ba
dF=1
bT=bQ
goto ac
ad:dG=bH&7
*_i32(a,uint32(b)+16)=dG
dH=2
bU=a5-int32(uint32(bH)>>3)
dI= *_i32(a,uint32(bU))
if(dF^1)&base.B2i32(uint32(bG+dH)<uint32(bB))!=0{a5=bU
F=F+dH
a6=bJ
bC=bP
bD=bL
bE=bT
bF=dG
ar=bK
a7=bN
a8=bO
a9=bR
ba=bS
bb=dI
goto W
}
dJ=bU
dK=dI
goto ae
ah:f= -20
goto a
ai:f= -20
goto a
v:ej=ef
ab=(0-ap)&31
ek=eg
el=ei
em=eh
goto ao
o:ef=ec
eg=ed
eh=i
ei=ee
goto v
an:aB=bd
aC=eb
bh=be
aD=ay
aE=24037152
goto f
e:aB=b2
aC=(0-ap)&31
bh=b3
aD=b4
aE=24037152
goto f
aj:if 32<uint32(o){b2=u
b3=at
b4=o
goto e
}
dZ=(0-ap)&31
A=u
d0=at
Z=o
aw=G
bE:if uint32(aq)<=uint32(aw){goto bF
}
if aw==i{ec=A
ed=d0
ee=Z
goto o
}
bV=int32(uint32(Z)>>3)
bW=aw-i
if uint32(bV)<uint32(bW){goto bG
}
bX=bW
bH:d1=bX
d2=base.B2i32(uint32(bV)<=uint32(bW))
ax=Z-bX<<3
bI:bc=aw-d1
aa= *_i32(a,uint32(bc))
if uint32(q-3)<=uint32(A){goto bJ
}
if d2==0{goto bK
}
bY=1
d3=c+int32(uint32(aa<<(uint(ax)%32))>>(uint(dZ)%32))<<(uint(bY)%32)
g8=int32(*_u8(a,uint32(d3)))
g9=int32(*_u8(a,uint32(d3)+1))
*_u8(a,uint32(A))=uint8(g9)
d4=ax+g8
d5=c+int32(uint32(aa<<(uint(d4)%32))>>(uint(dZ)%32))<<(uint(bY)%32)
ha=int32(*_u8(a,uint32(d5)))
hb=int32(*_u8(a,uint32(d5)+1))
*_u8(a,uint32(A+bY))=uint8(hb)
d6=A+2
bZ=d4+ha
if uint32(bZ)<=32{A=d6
d0=aa
Z=bZ
aw=bc
goto bE
}
b2=d6
b3=aa
b4=bZ
goto e
bF:d1=int32(uint32(Z)>>3)
d2=1
ax=Z&7
goto bI
bG:bX=bV
goto bH
bJ:bd=A
be=aa
ay=ax
b1=bc
goto p
bK:bd=A
be=aa
ay=ax
b1=bc
goto p
ak:d7=G-int32(uint32(o)>>3)
hc= *_i32(a,uint32(d7))
ef=u
eg=hc
eh=d7
ei=o&7
goto v
al:b0=d8
goto am
aq:eo=int32(uint32(ac)>>3)
ep=1
aA=ac&7
goto au
ar:aB=J
aC=ab
bh=en
aD=ac
aE=i
goto f
as:b7=b5
goto at
av:eq=he
goto aw
ax:if uint32(q)<=uint32(J){h=ab
cc=aA
cd=bf
goto q
}
eu=J
b9=ab
ev=bg
ew=aA
ex=bf
goto ay
bL:L=bj
N=aH
ag=bk
O=24037152
goto b
i:if 32<uint32(aH){goto bL
}
eQ=bj
eR=aH
eS=ck
eT=bk
goto aE
aC:eN=int32(uint32(n)>>3)
eO=H-d
if uint32(eN)<uint32(eO){goto bM
}
cj=eO
bN:eP=H-cj
ho= *_i32(a,uint32(eP))
bj=v
aH=n-cj<<3
ck=eP
bk=ho
goto i
aA:if 32<uint32(n){L=v
N=n
ag=au
O=24037152
goto b
}
B=v
ad=n
aF=H
eC=au
bO:if uint32(a3)<=uint32(aF){goto bP
}
if aF==d{eK=B
eL=ad
eM=eC
goto aD
}
ce=int32(uint32(ad)>>3)
cf=aF-d
if uint32(ce)<uint32(cf){goto bQ
}
cg=cf
bR:eD=cg
eE=base.B2i32(uint32(ce)<=uint32(cf))
aG=ad-cg<<3
bS:bi=aF-eD
ae= *_i32(a,uint32(bi))
if uint32(r-3)<=uint32(B){goto bT
}
if eE==0{goto bU
}
ch=1
eF=c+int32(uint32(ae<<(uint(aG)%32))>>(uint(h)%32))<<(uint(ch)%32)
hj=int32(*_u8(a,uint32(eF)))
hk=int32(*_u8(a,uint32(eF)+1))
*_u8(a,uint32(B))=uint8(hk)
eG=aG+hj
eH=c+int32(uint32(ae<<(uint(eG)%32))>>(uint(h)%32))<<(uint(ch)%32)
hl=int32(*_u8(a,uint32(eH)))
hm=int32(*_u8(a,uint32(eH)+1))
*_u8(a,uint32(B+ch))=uint8(hm)
eI=B+2
ci=eG+hl
if uint32(ci)<=32{B=eI
ad=ci
aF=bi
eC=ae
goto bO
}
L=eI
N=ci
ag=ae
O=24037152
goto b
bP:eD=int32(uint32(ad)>>3)
eE=1
aG=ad&7
goto bS
bQ:cg=ce
goto bR
bT:bj=B
aH=aG
ck=bi
bk=ae
goto i
bU:bj=B
aH=aG
ck=bi
bk=ae
goto i
aB:eJ=H-int32(uint32(n)>>3)
hn= *_i32(a,uint32(eJ))
eU=v
eV=eJ
eW=hn
eX=n&7
goto aF
bM:cj=eN
goto bN
aH:eZ=int32(uint32(af)>>3)
e0=1
aJ=af&7
goto aL
aI:L=K
N=af
ag=eY
O=d
goto b
aJ:cn=cl
goto aK
aM:e1=hp
goto aN
aO:if uint32(r)<=uint32(K){cr=aJ
cs=bl
goto r
}
e5=K
e6=aJ
e7=bl
e8=bm
goto aP
bV:Q=bo
R=aM
ak=bp
S=24037152
goto c
j:if 32<uint32(aM){goto bV
}
fr=bo
fs=aM
ft=cz
fu=bp
goto aV
aT:fo=int32(uint32(p)>>3)
fp=I-e
if uint32(fo)<uint32(fp){goto bW
}
cy=fp
bX:fq=I-cy
hz= *_i32(a,uint32(fq))
bo=w
aM=p-cy<<3
cz=fq
bp=hz
goto j
aR:if 32<uint32(p){Q=w
R=p
ak=av
S=24037152
goto c
}
C=w
ah=p
aK=I
fd=av
bY:if uint32(a4)<=uint32(aK){goto bZ
}
if aK==e{fl=C
fm=ah
fn=fd
goto aU
}
ct=int32(uint32(ah)>>3)
cu=aK-e
if uint32(ct)<uint32(cu){goto b0
}
cv=cu
b1:fe=cv
ff=base.B2i32(uint32(ct)<=uint32(cu))
aL=ah-cv<<3
b2:bn=aK-fe
ai= *_i32(a,uint32(bn))
if uint32(s-3)<=uint32(C){goto b3
}
if ff==0{goto b4
}
cw=1
fg=c+int32(uint32(ai<<(uint(aL)%32))>>(uint(h)%32))<<(uint(cw)%32)
hu=int32(*_u8(a,uint32(fg)))
hv=int32(*_u8(a,uint32(fg)+1))
*_u8(a,uint32(C))=uint8(hv)
fh=aL+hu
fi=c+int32(uint32(ai<<(uint(fh)%32))>>(uint(h)%32))<<(uint(cw)%32)
hw=int32(*_u8(a,uint32(fi)))
hx=int32(*_u8(a,uint32(fi)+1))
*_u8(a,uint32(C+cw))=uint8(hx)
fj=C+2
cx=fh+hw
if uint32(cx)<=32{C=fj
ah=cx
aK=bn
fd=ai
goto bY
}
Q=fj
R=cx
ak=ai
S=24037152
goto c
bZ:fe=int32(uint32(ah)>>3)
ff=1
aL=ah&7
goto b2
b0:cv=ct
goto b1
b3:bo=C
aM=aL
cz=bn
bp=ai
goto j
b4:bo=C
aM=aL
cz=bn
bp=ai
goto j
aS:fk=I-int32(uint32(p)>>3)
hy= *_i32(a,uint32(fk))
fv=w
fw=fk
fx=hy
fy=p&7
goto aW
bW:cy=fo
goto bX
aY:fA=int32(uint32(aj)>>3)
fB=1
aO=aj&7
goto a2
aZ:Q=P
R=aj
ak=fz
S=e
goto c
a0:cC=cA
goto a1
a3:fC=hA
goto a4
a5:if uint32(s)<=uint32(P){cG=aO
cH=bq
goto s
}
fG=P
fH=aO
fI=bq
fJ=br
goto a6
a8:if uint32(t)<=32{goto b5
}
fY=t
fZ=z
b6: *_i32(a,uint32(b)+20)=24037152
bv=fY
bw=fZ
goto h
b5:al=t
D=z
b7:aP= *_i32(a,uint32(b)+20)
hF= *_i32(a,uint32(b)+28)
if uint32(hF)<=uint32(aP){goto b8
}
fP= *_i32(a,uint32(b)+24)
if aP==fP{bt=al
bu=D
goto g
}
cI=int32(uint32(al)>>3)
cJ=aP-fP
if uint32(cI)<uint32(cJ){goto b9
}
cK=cJ
ca:fQ=aP-cK
*_i32(a,uint32(b)+20)=fQ
fR=fQ
fS=base.B2i32(uint32(cI)<=uint32(cJ))
am=al-cK<<3
cb: *_i32(a,uint32(b)+16)=am
fT= *_i32(a,uint32(fR))
*_i32(a,uint32(b)+12)=fT
if uint32(bB)<=uint32(D){aR=am
bs=D
goto t
}
if fS==0{aR=am
bs=D
goto t
}
cL=1
fU=c+int32(uint32(fT<<(uint(am)%32))>>(uint(h)%32))<<(uint(cL)%32)
hG=int32(*_u8(a,uint32(fU)))
*_i32(a,uint32(b)+16)=am+hG
hH=int32(*_u8(a,uint32(fU)+1))
*_u8(a,uint32(D))=uint8(hH)
fV= *_i32(a,uint32(b)+16)
hI= *_i32(a,uint32(b)+12)
fW=c+int32(uint32(hI<<(uint(fV)%32))>>(uint(h)%32))<<(uint(cL)%32)
hJ=int32(*_u8(a,uint32(fW)))
*_i32(a,uint32(b)+16)=fV+hJ
hK=int32(*_u8(a,uint32(fW)+1))
*_u8(a,uint32(D+cL))=uint8(hK)
fX=D+2
cM= *_i32(a,uint32(b)+16)
if uint32(cM)<=32{al=cM
D=fX
goto b7
}
fY=cM
fZ=fX
goto b6
b8:fO=aP-int32(uint32(al)>>3)
*_i32(a,uint32(b)+20)=fO
fR=fO
fS=1
am=al&7
goto cb
b9:cK=cI
goto ca
a9: *_i32(a,uint32(b)+20)=24037152
bv=t
bw=z
goto h
ba:f0=t&7
*_i32(a,uint32(b)+16)=f0
f1=aQ-int32(uint32(t)>>3)
*_i32(a,uint32(b)+20)=f1
hM= *_i32(a,uint32(f1))
*_i32(a,uint32(b)+12)=hM
bt=f0
bu=z
goto g
bb:cN=f3
goto bc
be:f7=ao-int32(uint32(an)>>3)
*_i32(a,uint32(b)+20)=f7
cR=f7
ga=1
aS=an&7
goto bi
bg:cQ=cO
goto bh
bj:gc=hP
goto bk
bl:if uint32(Y)<=uint32(T){cV=cR
cW=aS
goto u
}
gj=T
goto bm
bo:gp=E
goto bp
bq:gq=E
goto br
bs:gr=E
goto bt
bu:gs=E
goto bv
bw:gt=E
goto bx
by:gu=E
goto bz
bA:gv=E
goto bB
bC:gw=E
goto bD
}
func Fn23668(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32){a:=m.M
var q,x,e,b,aL,b0,b1,b2,b3,L,b4,b5,b6,b7,b8,d int32
var aj,b9,aM,ak,ca,cb,al,am,cc,aN,y,cd,w,ce,cf,cg int32
var ch,ci,cj,N,an,ck,aO,cl,cm,cn,co,cp,O,cq,ao,cr int32
var cs,ct,P,cu,aP,cv,cw,cx,cy,aQ,aR,ap,cz,cA,cB,cC int32
var z,aS,aT,aq,cD,cE,cF,cG,A,aU,cH,cI,cJ,cK,aV,i int32
var j,cL,cM,cN,cO,cP,cQ,cR,cS,cT,cU,cV,cW,cX,cY,cZ int32
var c0,c1,c2,k,c3,c4,c5,c6,c7,c8,c9,da,db,dc,dd,de int32
var df,dg,dh,di,dj,aW,dk,Q,aX,aY,dl,dm,dn,do,dp,aZ int32
var dq,dr,ds,dt,ar,a0,du,dv,dw,R,dx,as,dy,dz,dA,S int32
var dB,h,B,g,a1,dC,a2,a3,dD,a4,dE,dF,t,T,dG,dH int32
var dI,dJ,C,a5,at,dK,c,dL,u,dM,a6,dN,a7,dO,dP,dQ int32
var dR,dS,a8,U,dT,dU,V,W,dV,dW,dX,dY,X,a9,ba,dZ int32
var D,Y,au,d0,bb,d1,d2,d3,d4,av,bc,d5,d6,l,n,d7 int32
var d8,d9,ea,eb,ec,ed,ee,ef,eg,eh,ei,ej,ek,el,em,en int32
var Z,eo,ep,bd,be,aa,aw,bf,ax,eq,bg,bh,er,bi,es,et int32
var eu,ev,bj,ew,ex,E,ey,ab,ez,bk,eA,ay,eB,eC,bl,bm int32
var f,eD,ac,eE,bn,az,bo,aA,eF,eG,eH,eI,eJ,eK,eL,eM int32
var eN,eO,eP,eQ,eR,eS,eT,eU,bp,eV,aB,eW,eX,F,bq,br int32
var eY,eZ,e0,aC,e1,bs,bt,bu,bv,bw,e2,bx,by,bz,bA,bB int32
var e3,v,r,bC,aD,G,bD,aE,bE,e4,e5,e6,e7,bF,e8,bG int32
var e9,aF,fa,bH,fb,fc,fd,bI,fe,ff,ad,fg,fh,fi,fj,fk int32
var H,fl,ae,fm,fn,fo,bJ,fp,I,aG,fq,fr,fs,ft,bK,fu int32
var aH,fv,fw,fx,bL,fy,J,bM,bN,af,aI,fz,aJ,fA,s,fB int32
var bO,fC,fD,fE,bP,o,fF,fG,fH,fI,fJ,fK,fL,fM,fN,fO int32
var fP,fQ,fR,fS,fT,fU,fV,fW,fX,bQ,ag,fY,fZ,f0,aK,f1 int32
var bR,f2,f3,f4,ah,ai,f5,f6,f7,bS,bT,bU,f8,f9,ga,bV int32
var gb,K,bW,gc,bX,p,gd,ge,gf,gg,gh,gi,gj,gk,gl,gm int32
var gn,gp,gq,gr,gs,gt,gu int32
var bY,bZ int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=cA,cE,cW,cY,de,dg,ei,ek,e5,fw,fQ,fS,f2,f9,gp,gr
q=0
x=m.G0
e=x+ -64
m.G0=e
b= *_i32(a,uint32(l0)+8)
aL= *_i32(a,uint32(l1)+4)
if aL&64!=0{h=q
B=q
goto e
}
b0= *_i32(a,uint32(l0)+56)
if b0!=0{h=q
B=q
goto e
}
if aL&4096==0{d=q
goto i
}
b1= *_i32(a,uint32(l1)+20)
b2=int32(*_u8(a,uint32(b1)+4))
if b2&2!=0{d=q
goto i
}
b3= *_i32(a,uint32(l0))
L=Fn22872(m,b3,24)
a=m.M
b4=m.ExcPending
if b4!=0{goto a
}
if L==0{d=q
goto i
}
b5= *_i32(a,uint32(l1)+20)
b6= *_i32(a,uint32(b5)+16)
*_i32(a,uint32(L))=b6
b7=Fn23657(m,l0,l1)
a=m.M
b8=m.ExcPending
if b8!=0{goto a
}
*_i32(a,uint32(L)+8)=b7
d=L
i:aj= *_i32(a,uint32(l1)+4)
if aj&33554432==0{goto G
}
H:O= *_i32(a,uint32(b)+108)
cq= *_i32(a,uint32(b)+112)
if cq<=O{goto I
}
*_i32(a,uint32(b)+108)=O+1
ct= *_i32(a,uint32(b)+104)
P=ct+O*20
bY=0
*_i64(a,uint32(P)+1)=bY
cu=15
*_u8(a,uint32(P))=uint8(cu)
*_i64(a,uint32(P)+9)=bY
*_i32(a,uint32(P)+16)=0
aP=O
J:cv=int32(*_u8(a,uint32(l1)+5))
if cv&16!=0{goto K
}
L:aQ= *_i32(a,uint32(l1)+44)
aR= *_i32(a,uint32(l1)+48)
ap= *_i32(a,uint32(b)+108)
cz= *_i32(a,uint32(b)+112)
if cz<=ap{goto M
}
*_i32(a,uint32(b)+108)=ap+1
cC= *_i32(a,uint32(b)+104)
z=cC+ap*20
aS=0
*_i32(a,uint32(z)+16)=aS
*_i32(a,uint32(z)+12)=aS
*_i32(a,uint32(z)+8)=aQ
*_i32(a,uint32(z)+4)=aR
*_i32(a,uint32(z))=10
N:aT= *_i32(a,uint32(l1)+28)
aq= *_i32(a,uint32(b)+108)
cD= *_i32(a,uint32(b)+112)
if cD<=aq{goto O
}
*_i32(a,uint32(b)+108)=aq+1
cG= *_i32(a,uint32(b)+104)
A=cG+aq*20
aU=0
*_i32(a,uint32(A)+16)=aU
*_i32(a,uint32(A)+12)=aU
*_i32(a,uint32(A)+8)=aT
*_i32(a,uint32(A)+4)=l2
*_i32(a,uint32(A))=117
P:cH= *_i32(a,uint32(b)+108)
cI= *_i32(a,uint32(b))
cJ=int32(*_u8(a,uint32(cI)+87))
if cJ!=0{goto Q
}
cK= *_i32(a,uint32(b)+104)
aV=cK+aP*20
R: *_i32(a,uint32(aV)+8)=cH
if d==0{goto b
}
i= *_i32(a,uint32(l0))
j= *_i32(a,uint32(d)+8)
if j!=0{goto S
}
k=i
T:if k==0{goto q
}
c3= *_i32(a,uint32(k)+356)
if uint32(c3)<=uint32(d){goto r
}
c4= *_i32(a,uint32(k)+348)
if uint32(c4)<=uint32(d){goto U
}
c6= *_i32(a,uint32(k)+352)
if uint32(d)<uint32(c6){goto r
}
c7= *_i32(a,uint32(k)+336)
*_i32(a,uint32(d))=c7
*_i32(a,uint32(k)+336)=d
b:m.G0=e- -64
return
e:g= *_i32(a,uint32(l1)+12)
a1=int32(*_u8(a,uint32(g)))
if a1==176{goto V
}
a2=a1
W:a3=a2&255
if a3!=177{goto X
}
a4=g
Y:dE= *_i32(a,uint32(a4)+20)
dF= *_i32(a,uint32(dE))
t=dF
Z: *_i32(a,uint32(l1)+28)=l2
T= *_i32(a,uint32(b)+108)
dG= *_i32(a,uint32(b)+112)
if dG<=T{goto aa
}
*_i32(a,uint32(b)+108)=T+1
dJ= *_i32(a,uint32(b)+104)
C=dJ+T*20
a5=0
*_i32(a,uint32(C)+16)=a5
*_i32(a,uint32(C)+12)=a5
*_i32(a,uint32(C)+8)=t
*_i32(a,uint32(C)+4)=l2
*_i32(a,uint32(C))=120
at=T
ab:dK= *_i32(a,uint32(l0))
c=Fn23568(m,dK,t,1)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
u= *_i32(a,uint32(l1)+20)
dM=int32(*_u8(a,uint32(l1)+5))
if dM&16!=0{goto ac
}
if u==0{s=h
goto d
}
f=g
f:eD=int32(*_u8(a,uint32(f)))
ac=eD
ad:switch ac-139{case 0:goto ae
case 1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20,21,22,23,24,25,26,27,28,30,32,34,35,36,37:goto j
case 29:goto af
case 31:goto ag
case 33:goto ah
case 38:goto s
case 39:goto ai
default:}
if ac==36{goto aj
}
j:eT=int32(*_u16(a,uint32(f)+5))
if eT&1056!=0{goto ak
}
if ac==176{goto al
}
am:eV=int32(*_u8(a,uint32(f)+1))
aB=eV
t:F=base.I32_extend8_s(aB)
u: *_u8(a,uint32(e)+35)=uint8(F)
bq=65
if bq<=F{goto an
}
br=bq
ao: *_u8(a,uint32(e)+35)=uint8(br)
ap:if c!=0{goto aq
}
ar:aC=int32(*_u8(a,uint32(l0)+19))
if aC==0{goto as
}
bt=aC-1
*_u8(a,uint32(l0)+19)=uint8(bt)
bu=l0+136
bv=bt&255
bw= *_i32(a,uint32(bu+bv<<2))
if bv!=0{goto at
}
e2= *_i32(a,uint32(l0)+48)
bx=e2
by=bw
au:bz=bx+1
*_i32(a,uint32(l0)+48)=bz
v=bz
r=by
av:bC= *_i32(a,uint32(u))
if 0<bC{goto aw
}
af=h
ax:if r==0{goto v
}
aI=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aI){goto v
}
fz=aI+1
*_u8(a,uint32(l0)+19)=uint8(fz)
*_i32(a,uint32(l0+aI<<2)+136)=r
v:if v==0{s=af
goto d
}
aJ=int32(*_u8(a,uint32(l0)+19))
if 7<uint32(aJ){s=af
goto d
}
fA=aJ+1
*_u8(a,uint32(l0)+19)=uint8(fA)
*_i32(a,uint32(l0+aJ<<2)+136)=v
s=af
d:if B!=0{goto ay
}
az:if c==0{goto c
}
bO= *_i32(a,uint32(b))
fC=int32(*_u8(a,uint32(bO)+87))
if fC!=0{goto aA
}
fW= *_i32(a,uint32(b)+104)
if at<0{goto aB
}
bQ=at
aC:ag=fW+bQ*20
fY=int32(*_u8(a,uint32(ag)+1))
if fY!=0{goto aD
}
f0=247
*_u8(a,uint32(ag)+1)=uint8(f0)
*_i32(a,uint32(ag)+16)=c
c:if s==0{goto b
}
aK= *_i32(a,uint32(b)+108)
f1= *_i32(a,uint32(b)+112)
if f1<=aK{goto aE
}
*_i32(a,uint32(b)+108)=aK+1
f4= *_i32(a,uint32(b)+104)
ah=f4+aK*20
*_i32(a,uint32(ah)+16)=0
*_i64(a,uint32(ah)+8)=0
*_i32(a,uint32(ah)+4)=l2
*_i32(a,uint32(ah))=138
aF:ai= *_i32(a,uint32(b)+108)
f5= *_i32(a,uint32(b))
f6=int32(*_u8(a,uint32(f5)+87))
if f6!=0{goto aG
}
f7= *_i32(a,uint32(b)+104)
bS=f7+s*20
aH: *_i32(a,uint32(bS)+8)=ai
bT= *_i32(a,uint32(l1)+44)
bU= *_i32(a,uint32(l1)+48)
f8= *_i32(a,uint32(b)+112)
if f8<=ai{goto aI
}
bV=1
*_i32(a,uint32(b)+108)=ai+bV
gb= *_i32(a,uint32(b)+104)
K=gb+ai*20
*_i32(a,uint32(K)+16)=0
*_i32(a,uint32(K)+12)=bV
*_i32(a,uint32(K)+8)=bT
*_i32(a,uint32(K)+4)=bU
*_i32(a,uint32(K))=69
aJ:bW=0
*_i32(a,uint32(l0)+32)=bW
*_u8(a,uint32(l0)+19)=uint8(bW)
goto b
a:return
w: *_i32(a,uint32(l1)+44)=aY
if d==0{goto k
}
dl=0
*_u8(a,uint32(d)+4)=uint8(dl)
dm= *_i32(a,uint32(l1)+44)
*_i32(a,uint32(d)+16)=dm
dn= *_i32(a,uint32(l1)+48)
*_i32(a,uint32(d)+12)=l2
*_i32(a,uint32(d)+20)=dn
do= *_i32(a,uint32(d))
dp=int32(1)<<(uint(do&7)%32)
*_u8(a,uint32(l0)+24)=uint8(dp)
aZ= *_i32(a,uint32(b))
dq=int32(*_u8(a,uint32(aZ)+87))
if dq!=0{goto aK
}
ds= *_i32(a,uint32(b)+104)
dt= *_i32(a,uint32(b)+108)
ar=ds+dt*20
a0=ar-19
du=int32(*_u8(a,uint32(a0)))
if du!=0{goto aL
}
dw=238
*_u8(a,uint32(a0))=uint8(dw)
*_i32(a,uint32(ar-4))=d
k:R= *_i32(a,uint32(b)+108)
dx= *_i32(a,uint32(b)+112)
if dx<=R{goto aM
}
*_i32(a,uint32(b)+108)=R+1
dA= *_i32(a,uint32(b)+104)
S=dA+R*20
bZ=0
*_i64(a,uint32(S)+1)=bZ
dB=15
*_u8(a,uint32(S))=uint8(dB)
*_i64(a,uint32(S)+9)=bZ
*_i32(a,uint32(S)+16)=0
h=R
B=d
goto e
aN:aW=an+1
*_i32(a,uint32(b)+108)=aW
dk= *_i32(a,uint32(b)+104)
Q=dk+an*20
aX=0
*_i32(a,uint32(Q)+16)=aX
*_i32(a,uint32(Q)+12)=aX
*_i32(a,uint32(Q)+8)=N
*_i64(a,uint32(Q))=76
aY=aW
goto w
G:if d==0{goto g
}
b9=int32(*_u8(a,uint32(l0)+24))
aM= *_i32(a,uint32(d))
if int32(uint32(b9)>>(uint(aM&7)%32))&1==0{goto g
}
ak= *_i32(a,uint32(l0)+8)
ca= *_i32(a,uint32(ak))
cb=int32(*_u8(a,uint32(ca)+87))
if cb!=0{goto g
}
al= *_i32(a,uint32(ak)+104)
am=20
cc= *_i32(a,uint32(ak)+108)
aN=al+cc*am-am
if uint32(aN)<=uint32(al+am){goto g
}
y=al+36
aO:cd=int32(*_u8(a,uint32(y-15)))
if cd!=238{goto l
}
w= *_i32(a,uint32(y))
ce=int32(*_u8(a,uint32(w)+4))
if ce==0{goto l
}
cf= *_i32(a,uint32(w))
if aM!=cf{goto l
}
cg= *_i32(a,uint32(d)+8)
ch= *_i32(a,uint32(w)+8)
ci=Fn37990(m,cg,ch)
a=m.M
if ci==0{goto aP
}
l:if uint32(y+4)<uint32(aN){y=y+20
goto aO
}
g:cj= *_i32(a,uint32(l0)+48)
N=cj+1
*_i32(a,uint32(l0)+48)=N
*_i32(a,uint32(l1)+48)=N
*_i32(a,uint32(l1)+4)=aj|33554432
an= *_i32(a,uint32(b)+108)
ck= *_i32(a,uint32(b)+112)
if an<ck{goto aN
}
aO=0
cl=Fn23055(m,b,76,aO,N,aO)
a=m.M
cm=m.ExcPending
if cm!=0{goto a
}
aY=cl+1
goto w
aP:cn= *_i32(a,uint32(w)+16)
*_i32(a,uint32(l1)+44)=cn
co= *_i32(a,uint32(w)+20)
*_i32(a,uint32(l1)+48)=co
*_i32(a,uint32(l1)+4)=aj|33554432
cp= *_i32(a,uint32(w)+12)
*_i32(a,uint32(l1)+28)=cp
goto H
I:ao=0
cr=Fn23055(m,b,15,ao,ao,ao)
a=m.M
cs=m.ExcPending
if cs!=0{goto a
}
aP=cr
goto J
K:cw= *_i32(a,uint32(l1)+20)
cx= *_i32(a,uint32(cw)+16)
*_i32(a,uint32(e)+16)=cx
Fn23537(m,l0,0,9102553,x+-48)
a=m.M
cy=m.ExcPending
if cy!=0{goto a
}
goto L
M:cA=Fn23055(m,b,10,aR,aQ,0)
a=m.M
cB=m.ExcPending
if cB!=0{goto a
}
goto N
O:cE=Fn23055(m,b,117,l2,aT,0)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
goto P
Q:aV=28167352
goto R
S:if i==0{goto x
}
cL= *_i32(a,uint32(i)+356)
if uint32(cL)<=uint32(j){goto y
}
cM= *_i32(a,uint32(i)+348)
if uint32(cM)<=uint32(j){goto aQ
}
cO= *_i32(a,uint32(i)+352)
if uint32(j)<uint32(cO){goto y
}
cP= *_i32(a,uint32(i)+336)
*_i32(a,uint32(j))=cP
*_i32(a,uint32(i)+336)=j
m:c2= *_i32(a,uint32(l0))
k=c2
goto T
x:cS= *(*int32)(unsafe.Add(a,_consts[80]))
if cS!=0{goto aR
}
aS:c0= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[c0].(func(*base.Module,int32))(m,j)
a=m.M
c1=m.ExcPending
if c1!=0{goto a
}
goto m
y:cQ= *_i32(a,uint32(i)+528)
if cQ==0{goto x
}
Fn22852(m,i,j)
a=m.M
cR=m.ExcPending
if cR!=0{goto a
}
goto m
aQ:cN= *_i32(a,uint32(i)+344)
*_i32(a,uint32(j))=cN
*_i32(a,uint32(i)+344)=j
goto m
aR:cT= *(*int32)(unsafe.Add(a,_consts[82]))
cU=m.T0[cT].(func(*base.Module,int32)int32)(m,j)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
cW=28166848
cX= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=cX-cU
cY=28166884
cZ= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=cZ-1
goto aS
q:da= *(*int32)(unsafe.Add(a,_consts[80]))
if da!=0{goto aT
}
aU:di= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[di].(func(*base.Module,int32))(m,d)
a=m.M
dj=m.ExcPending
if dj!=0{goto a
}
goto b
r:c8= *_i32(a,uint32(k)+528)
if c8==0{goto q
}
Fn22852(m,k,d)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
goto b
U:c5= *_i32(a,uint32(k)+344)
*_i32(a,uint32(d))=c5
*_i32(a,uint32(k)+344)=d
goto b
aT:db= *(*int32)(unsafe.Add(a,_consts[82]))
dc=m.T0[db].(func(*base.Module,int32)int32)(m,d)
a=m.M
dd=m.ExcPending
if dd!=0{goto a
}
de=28166848
df= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=df-dc
dg=28166884
dh= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=dh-1
goto aU
aK:Fn23059(m,aZ,-18,d)
a=m.M
dr=m.ExcPending
if dr!=0{goto a
}
goto k
aL:Fn23046(m,b,ar-20,d,-18)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
goto k
aM:as=0
dy=Fn23055(m,b,15,as,as,as)
a=m.M
dz=m.ExcPending
if dz!=0{goto a
}
h=dy
B=d
goto e
V:dC=int32(*_u8(a,uint32(g)+2))
a2=dC
goto W
X:if a3!=139{t=1
goto Z
}
dD= *_i32(a,uint32(g)+20)
a4=dD
goto Y
aa:dH=Fn23055(m,b,120,l2,t,0)
a=m.M
dI=m.ExcPending
if dI!=0{goto a
}
at=dH
goto ab
aV:if c==0{goto b
}
gc= *_i32(a,uint32(c))
bX=gc-1
*_i32(a,uint32(c))=bX
if bX!=0{goto b
}
p= *_i32(a,uint32(c)+12)
gd= *_i32(a,uint32(p)+356)
if uint32(gd)<=uint32(c){goto z
}
ge= *_i32(a,uint32(p)+348)
if uint32(ge)<=uint32(c){goto aW
}
gg= *_i32(a,uint32(p)+352)
if uint32(c)<uint32(gg){goto z
}
gh= *_i32(a,uint32(p)+336)
*_i32(a,uint32(c))=gh
*_i32(a,uint32(p)+336)=c
goto b
ac:a6= *_i32(a,uint32(u)+20)
dN= *_i32(a,uint32(u)+16)
*_i32(a,uint32(e)+4)=dN
if h!=0{goto aX
}
a7=9609278
aY: *_i32(a,uint32(e))=a7
Fn23537(m,l0,1,9102534,e)
a=m.M
dO=m.ExcPending
if dO!=0{goto a
}
dP= *_i32(a,uint32(a6))
if dP!=t{s=h
goto d
}
*_i64(a,uint32(e)+44)=0
*_i32(a,uint32(e)+40)=l2
dQ=9
*_u8(a,uint32(e)+36)=uint8(dQ)
*_i32(a,uint32(e)+52)=0
dR=Fn23657(m,l0,l1)
a=m.M
dS=m.ExcPending
if dS!=0{goto a
}
a8=0
*_i32(a,uint32(u)+8)=a8
*_i32(a,uint32(e)+56)=dR
U= *_i32(a,uint32(l0))
if l3==a8{goto aZ
}
if h==0{goto a0
}
dT=int32(*_u8(a,uint32(U)+82))
if dT&8!=0{D=0
Y=U
goto n
}
dU= *_i32(a,uint32(l0)+48)
V=dU+1
*_i32(a,uint32(l0)+48)=V
W= *_i32(a,uint32(b)+108)
dV= *_i32(a,uint32(b)+112)
if dV<=W{goto a1
}
*_i32(a,uint32(b)+108)=W+1
dY= *_i32(a,uint32(b)+104)
X=dY+W*20
a9=0
*_i32(a,uint32(X)+16)=a9
*_i32(a,uint32(X)+12)=a9
*_i32(a,uint32(X)+8)=V
*_i64(a,uint32(X))=42949672960079
ba=W
a2: *_i32(a,uint32(e)+44)=V
dZ= *_i32(a,uint32(l0))
D=ba
Y=dZ
n:au=Fn23513(m,Y,u,0)
a=m.M
d0=m.ExcPending
if d0!=0{goto a
}
bb= *_i32(a,uint32(l0))
d1=int32(*_u8(a,uint32(bb)+87))
if d1==0{goto a3
}
av=bb
bc=q
a4:if au!=0{goto a5
}
l=av
a6:n= *_i32(a,uint32(e)+56)
if n==0{goto h
}
if l==0{goto A
}
d7= *_i32(a,uint32(l)+356)
if uint32(d7)<=uint32(n){goto B
}
d8= *_i32(a,uint32(l)+348)
if uint32(d8)<=uint32(n){goto a7
}
ea= *_i32(a,uint32(l)+352)
if uint32(n)<uint32(ea){goto B
}
eb= *_i32(a,uint32(l)+336)
*_i32(a,uint32(n))=eb
*_i32(a,uint32(l)+336)=n
h:if D==0{goto o
}
Z= *_i32(a,uint32(e)+44)
eo= *_i32(a,uint32(b))
ep=int32(*_u8(a,uint32(eo)+87))
if ep==0{goto a8
}
*(*int32)(unsafe.Add(a,_consts[85]))=Z
if Z!=0{goto o
}
be=28167352
a9: *_i32(a,uint32(be)+4)=10
o:if bc==0{goto aV
}
if t<=0{s=h
goto d
}
aa=8
aw=c+20
bf=t
ba:ax=int32(*_u8(a,uint32(g)))
if ax==176{goto bb
}
bg=ax
bc:bh=bg&255
if bh!=177{goto bd
}
bi=g
be:es= *_i32(a,uint32(bi)+20)
et= *_i32(a,uint32(es))
if et<2{E=g
goto C
}
if ax!=139{goto bf
}
bg:ev= *_i32(a,uint32(g)+20)
bj=ev
bh:ew= *_i32(a,uint32(bj)+20)
ex= *_i32(a,uint32(ew+aa))
E=ex
C:ey=int32(*_u8(a,uint32(E)+5))
if ey&2!=0{goto bi
}
ab= *_i32(a,uint32(aa+a6))
if ab!=0{goto bj
}
bk:bk=Fn23081(m,l0,E)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
if bk!=0{bl=bk
goto bl
}
ay=ab
D:eB=Fn23081(m,l0,ay)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
bl=eB
bl: *_i32(a,uint32(aw))=bl
bm=bf-1
if bm!=0{aa=aa+16
aw=aw+4
bf=bm
goto ba
}
s=h
goto d
aX:a7=9844351
goto aY
aZ:D=0
Y=U
goto n
a0:D=0
Y=U
goto n
a1:dW=Fn23055(m,b,79,10000,V,0)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
ba=dW
goto a2
a3:d2=Fn23430(m,l0,au,x+-28)
a=m.M
d3=m.ExcPending
if d3!=0{goto a
}
d4= *_i32(a,uint32(l0))
av=d4
bc=base.B2i32(d2==0)
goto a4
a5:Fn23322(m,av,au,1)
a=m.M
d5=m.ExcPending
if d5!=0{goto a
}
d6= *_i32(a,uint32(l0))
l=d6
goto a6
A:ee= *(*int32)(unsafe.Add(a,_consts[80]))
if ee!=0{goto bm
}
bn:em= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[em].(func(*base.Module,int32))(m,n)
a=m.M
en=m.ExcPending
if en!=0{goto a
}
goto h
B:ec= *_i32(a,uint32(l)+528)
if ec==0{goto A
}
Fn22852(m,l,n)
a=m.M
ed=m.ExcPending
if ed!=0{goto a
}
goto h
a7:d9= *_i32(a,uint32(l)+344)
*_i32(a,uint32(n))=d9
*_i32(a,uint32(l)+344)=n
goto h
bm:ef= *(*int32)(unsafe.Add(a,_consts[82]))
eg=m.T0[ef].(func(*base.Module,int32)int32)(m,n)
a=m.M
eh=m.ExcPending
if eh!=0{goto a
}
ei=28166848
ej= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=ej-eg
ek=28166884
el= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=el-1
goto bn
a8:bd= *_i32(a,uint32(b)+104)
*_i32(a,uint32(bd+h*20)+12)=Z
if Z!=0{goto o
}
be=bd+D*20
goto a9
bb:eq=int32(*_u8(a,uint32(g)+2))
bg=eq
goto bc
bd:if bh!=139{E=g
goto C
}
er= *_i32(a,uint32(g)+20)
bi=er
goto be
bf:eu=int32(*_u8(a,uint32(g)+2))
if eu!=139{bj=g
goto bh
}
goto bg
bi:ay=E
goto D
bj:ez=int32(*_u8(a,uint32(ab)+5))
if ez&2!=0{ay=ab
goto D
}
goto bk
aj:eW= *_i32(a,uint32(f)+8)
eX=Fn23415(m,eW,0)
a=m.M
F=base.I32_extend8_s(eX)
goto u
s:eR= *_i32(a,uint32(f)+20)
eS= *_i32(a,uint32(eR+8))
f=eS
goto f
ah:eQ=int32(*_u8(a,uint32(f)+1))
if eQ!=88{goto j
}
goto s
ai:eL= *_i32(a,uint32(f)+12)
eM= *_i32(a,uint32(eL)+20)
eN= *_i32(a,uint32(eM)+20)
eO=int32(*_i16(a,uint32(f)+32))
eP= *_i32(a,uint32(eN+eO<<4+8))
f=eP
goto f
ae:eI= *_i32(a,uint32(f)+20)
eJ= *_i32(a,uint32(eI)+20)
eK= *_i32(a,uint32(eJ+8))
f=eK
goto f
E:bo=68
aA=int32(*_i16(a,uint32(f)+32))
if aA<0{aB=bo
goto t
}
eF=int32(*_i16(a,uint32(az)+34))
if eF<=aA{aB=bo
goto t
}
eG= *_i32(a,uint32(az)+4)
eH=int32(*_u8(a,uint32(eG+aA*12)+5))
F=base.I32_extend8_s(eH)
goto u
ag:bn= *_i32(a,uint32(f)+44)
if bn==0{goto j
}
az=bn
goto E
af:eE= *_i32(a,uint32(f)+44)
az=eE
goto E
ak:eU= *_i32(a,uint32(f+12))
f=eU
goto f
al:bp=int32(*_u8(a,uint32(f)+2))
if bp!=176{ac=bp
goto ad
}
goto am
an:if F!=69{goto ap
}
br=67
goto ao
aq:eY= *_i32(a,uint32(l1)+12)
eZ=Fn23081(m,l0,eY)
a=m.M
e0=m.ExcPending
if e0!=0{goto a
}
*_i32(a,uint32(c)+20)=eZ
goto ar
at:bA=2
bB=aC-bA
*_u8(a,uint32(l0)+19)=uint8(bB)
e3= *_i32(a,uint32(bu+bB&255<<(uint(bA)%32)))
v=e3
r=bw
goto av
as:e1= *_i32(a,uint32(l0)+48)
bs=e1+1
bx=bs
by=bs
goto au
aw:aD=u+8
G=h
bD=bC+1
bo:aE= *_i32(a,uint32(aD))
bE=0
if G==bE{H=bE
goto p
}
*_i32(a,uint32(e)+44)=15580
*_i32(a,uint32(e)+40)=15581
*_i32(a,uint32(e)+36)=l0
e4=1
*_u16(a,uint32(e)+56)=uint16(e4)
if aE==0{H=G
goto p
}
e5=Fn23462(m,x+-28,aE)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
e7=int32(*_u16(a,uint32(e)+56))
if e7!=0{H=G
goto p
}
bF= *_i32(a,uint32(b))
e8=int32(*_u8(a,uint32(bF)+87))
if e8!=0{goto F
}
bG=G*20
e9= *_i32(a,uint32(b)+104)
aF=bG+e9
fa=int32(*_i8(a,uint32(aF-19)))
bH=aF-4
fb= *_i32(a,uint32(bH))
Fn23059(m,bF,fa,fb)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
*_i32(a,uint32(bH))=0
fd=189
*_u16(a,uint32(aF-20))=uint16(fd)
bI= *_i32(a,uint32(b))
fe=int32(*_u8(a,uint32(bI)+87))
if fe!=0{goto F
}
ff= *_i32(a,uint32(b)+104)
ad=ff+bG
fg=int32(*_i8(a,uint32(ad)+1))
fh= *_i32(a,uint32(ad)+16)
Fn23059(m,bI,fg,fh)
a=m.M
fi=m.ExcPending
if fi!=0{goto a
}
*_i32(a,uint32(ad)+16)=0
fj=189
*_u16(a,uint32(ad))=uint16(fj)
F:fk= *_i32(a,uint32(l1)+4)
*_i32(a,uint32(l1)+4)=fk& -33554433
H=0
p:Fn23480(m,l0,aE,r)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
ae= *_i32(a,uint32(b)+108)
fm= *_i32(a,uint32(b)+112)
if fm<=ae{goto bp
}
bJ=1
*_i32(a,uint32(b)+108)=ae+bJ
fp= *_i32(a,uint32(b)+104)
I=fp+ae*20
*_i32(a,uint32(I)+16)=0
*_i32(a,uint32(I)+12)=v
*_i32(a,uint32(I)+8)=bJ
*_i32(a,uint32(I)+4)=r
*_i32(a,uint32(I))=99
aG=ae
bq:fq= *_i32(a,uint32(b))
fr=int32(*_u8(a,uint32(fq)+87))
if fr==0{goto br
}
bs:aH= *_i32(a,uint32(b)+108)
fv= *_i32(a,uint32(b)+112)
if fv<=aH{goto bt
}
bL=1
*_i32(a,uint32(b)+108)=aH+bL
fy= *_i32(a,uint32(b)+104)
J=fy+aH*20
*_i32(a,uint32(J)+16)=bL
*_i32(a,uint32(J)+12)=r
*_i32(a,uint32(J)+8)=v
*_i32(a,uint32(J)+4)=l2
*_i32(a,uint32(J))=64908
bu:bM=1
bN=bD-bM
if bM<bN{aD=aD+16
G=H
bD=bN
goto bo
}
af=H
goto ax
bp:fn=Fn23055(m,b,99,r,1,v)
a=m.M
fo=m.ExcPending
if fo!=0{goto a
}
aG=fn
goto bq
br:fs= *_i32(a,uint32(b)+104)
if aG<0{goto bv
}
bK=aG
bw:Fn23046(m,b,fs+bK*20,x+-29,1)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
goto bs
bv:ft= *_i32(a,uint32(b)+108)
bK=ft-1
goto bw
bt:fw=Fn23044(m,b,140,l2,v,r,1)
a=m.M
fx=m.ExcPending
if fx!=0{goto a
}
goto bu
ay:fB=1
*_u8(a,uint32(B)+4)=uint8(fB)
goto az
aA:fD= *_i32(a,uint32(bO)+528)
if fD!=0{goto c
}
fE= *_i32(a,uint32(c))
bP=fE-1
*_i32(a,uint32(c))=bP
if bP!=0{goto c
}
o= *_i32(a,uint32(c)+12)
fF= *_i32(a,uint32(o)+356)
if uint32(fF)<=uint32(c){goto bx
}
fG= *_i32(a,uint32(o)+348)
if uint32(fG)<=uint32(c){goto by
}
fI= *_i32(a,uint32(o)+352)
if!(uint32(c)<uint32(fI)){fJ= *_i32(a,uint32(o)+336)
*_i32(a,uint32(c))=fJ
*_i32(a,uint32(o)+336)=c
goto c
}
bx:fK= *_i32(a,uint32(o)+528)
if fK!=0{goto bz
}
fM= *(*int32)(unsafe.Add(a,_consts[80]))
if fM!=0{goto bA
}
bB:fU= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[fU].(func(*base.Module,int32))(m,c)
a=m.M
fV=m.ExcPending
if fV!=0{goto a
}
goto c
by:fH= *_i32(a,uint32(o)+344)
*_i32(a,uint32(c))=fH
*_i32(a,uint32(o)+344)=c
goto c
bz:Fn22852(m,o,c)
a=m.M
fL=m.ExcPending
if fL!=0{goto a
}
goto c
bA:fN= *(*int32)(unsafe.Add(a,_consts[82]))
fO=m.T0[fN].(func(*base.Module,int32)int32)(m,c)
a=m.M
fP=m.ExcPending
if fP!=0{goto a
}
fQ=28166848
fR= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=fR-fO
fS=28166884
fT= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=fT-1
goto bB
aB:fX= *_i32(a,uint32(b)+108)
bQ=fX-1
goto aC
aD:Fn23046(m,b,ag,c,-9)
a=m.M
fZ=m.ExcPending
if fZ!=0{goto a
}
goto c
aE:bR=0
f2=Fn23055(m,b,138,l2,bR,bR)
a=m.M
f3=m.ExcPending
if f3!=0{goto a
}
goto aF
aG:bS=28167352
goto aH
aI:f9=Fn23055(m,b,69,bU,bT,1)
a=m.M
ga=m.ExcPending
if ga!=0{goto a
}
goto aJ
z:gi= *_i32(a,uint32(p)+528)
if gi!=0{goto bC
}
gk= *(*int32)(unsafe.Add(a,_consts[80]))
if gk!=0{goto bD
}
bE:gt= *(*int32)(unsafe.Add(a,_consts[81]))
m.T0[gt].(func(*base.Module,int32))(m,c)
a=m.M
gu=m.ExcPending
if gu!=0{goto a
}
goto b
aW:gf= *_i32(a,uint32(p)+344)
*_i32(a,uint32(c))=gf
*_i32(a,uint32(p)+344)=c
goto b
bC:Fn22852(m,p,c)
a=m.M
gj=m.ExcPending
if gj!=0{goto a
}
goto b
bD:gl= *(*int32)(unsafe.Add(a,_consts[82]))
gm=m.T0[gl].(func(*base.Module,int32)int32)(m,c)
a=m.M
gn=m.ExcPending
if gn!=0{goto a
}
gp=28166848
gq= *(*int32)(unsafe.Add(a,_consts[83]))
*(*int32)(unsafe.Add(a,_consts[83]))=gq-gm
gr=28166884
gs= *(*int32)(unsafe.Add(a,_consts[84]))
*(*int32)(unsafe.Add(a,_consts[84]))=gs-1
goto bE
}
func Fn24231(m*base.Module,l0 int32)int32{a:=m.M
var bx,by,bz,c,aw,E,n,bA,F,ax,bB,ay,d,bC,G,H int32
var az,bD,bE,aA,aB,bF,bG,aC,I,bH,bI,p,J,bJ,aD,b int32
var K,e,aE,bK,g,q,j,bL,L,N,aF,aG,r,O,P,aH int32
var aI,s,Q,R,aJ,aK,t,S,T,aL,aM,u,U,V,aN,aO int32
var v,W,X,aP,aQ,w,Y,Z,aR,aS,x,aa,ab,aT,aU,y int32
var ac,ad,aV,aW,z,ae,af,aX,aY,A,ag,bM,aZ,bN,bO,ah int32
var a0,bP,bQ,a1,bR,a2,ai,bS,a3,bT,aj,ak,a4,B,al,a5 int32
var a6,am,a7,a8,an,a9,ba,ao,bb,bc,bU,bd,bV,h,be,bW int32
var k,ap,bf,bg,bh,bX,bi,aq,bj,bY,ar,bk,bl,C,bZ,D int32
var b0,b1,l int32
var b2,b3,b4,b5,b6,b7,b8,b9,ca,cb,cc,cd,ce,cf,cg,ch int64
var ci,as,cj,ck,at int64
var f,bm,bn,au,bo,bp,o,cl,cm,cn,co,bq,br,bs,cp,bt float64
var cq,bu,cr,i,av,bv,bw float64
bx=m.G0
by=m.G4
if bx-by<65536{goto p
}
bz=m.G0
c=bz-96
m.G0=c
aw= *_i32(a,uint32(l0)+12)
E= *_i32(a,uint32(l0))
n=int32(*_u8(a,uint32(E)+22))
bA=base.B2i32(n==1)
e:F=int32(*_u8(a,uint32(l0)+5))
if F==0{goto q
}
d=l0+40
r:bC=int32(*_u8(a,uint32(d)+16))
if bC!=0{goto s
}
G=0
f: *_u8(a,uint32(l0)+4)=uint8(G)
l=0
c:m.G0=c+96
return l
p:base.Wasm_trap_unreachable()
for{}
s:H=l0- -64+(1-F)<<2
az= *_i32(a,uint32(H))
if az!=0{goto t
}
bD= *_i32(a,uint32(l0))
if F!=1{goto u
}
aA=l0+48
v:b2= *_i64(a,uint32(aA))
aB=Fn24230(m,bD,b2,0,H)
a=m.M
bF=m.ExcPending
if bF!=0{goto d
}
if aB!=0{l=aB
goto c
}
bG= *_i32(a,uint32(H))
aC=bG
w:I= *_i32(a,uint32(aC)+24)
bH=int32(*_u8(a,uint32(I)+2))
bI=int32(*_u8(a,uint32(I)+3))
p=bH<<8|bI
if 51<uint32(p){goto x
}
J=int32(*_u8(a,uint32(d)+18))
if uint32(p)<=uint32(J){goto g
}
bJ=int32(*_u8(a,uint32(E)+23))
aD=I+J*bJ+4
if aw<=0{goto y
}
b=aD
z:K=8
f=float64(-1)
e=2
aE=aw
A:bK= *_i32(a,uint32(l0)+16)
g=bK+K
q= *_i32(a,uint32(g-4))
if 70<=q{goto B
}
bS= *_i32(a,uint32(g-8))
a3=bS<<2
bT=int32(*_u8(a,uint32(d)+16))
if bT==1{goto C
}
B=b+a3&1016
switch q-63{case 0:i=f
h=e
goto b
case 1:goto a
case 2:goto D
case 3,4:goto E
default:}
cq= *_f64(a,uint32(g))
ao= *_i32(a,uint32(B)+12)
bb=8
bc=int32(uint32((ao^base.I32_rotr(ao,int32(16)))&-16711936)>>(uint(bb)%32))^base.I32_rotr(ao,bb)
if n==1{goto F
}
bu=base.F64_promote_f32(base.F32_reinterpret_i32(bc))
G:if base.F64_le(cq,bu)==0{goto a
}
i=f
h=e
b:be=aE-1
if be!=0{K=K+24
f=i
e=h
aE=be
goto A
}
bW=int32(*_u8(a,uint32(d)+18))
k=b
ap=bW
av=i
bf=h
H:bg=1
bh=ap+bg
*_u8(a,uint32(d)+18)=uint8(bh)
bX=int32(*_u8(a,uint32(d)+16))
bi=(bX-bg)&255
if bi!=0{goto I
}
ck= *_i64(a,uint32(d)+8)
C=ap
at=ck
h:if uint32(p)<=uint32(bh&255){goto J
}
K:bv=float64(0)
if base.F64_lt(av,bv)!=0{goto L
}
bw=av
M:D=Fn24229(m,l0,bw,bi)
a=m.M
b0=m.ExcPending
if b0!=0{goto d
}
if D==0{goto N
}
*_u8(a,uint32(D)+18)=uint8(C)
*_i64(a,uint32(D)+8)=at
*_u8(a,uint32(D)+17)=uint8(bf)
if uint32(C&255)<uint32(p){goto e
}
g:Fn24234(m,l0)
a=m.M
b1=m.ExcPending
if b1!=0{goto d
}
goto e
q:ax=1
bB= *_i32(a,uint32(l0)+24)
if bB==0{G=ax
goto f
}
ay= *_i32(a,uint32(l0)+32)
if ay==0{G=ax
goto f
}
d=ay
goto r
t:aC=az
goto w
u:bE= *_i32(a,uint32(l0)+32)
aA=bE+8
goto v
d:return 0
x:l=267
goto c
y:k=aD
ap=J
av=float64(-1)
bf=2
goto H
a:bU=int32(*_u8(a,uint32(d)+18))
bd=bU+1
*_u8(a,uint32(d)+18)=uint8(bd)
if uint32(p)<=uint32(bd&255){goto g
}
bV=int32(*_u8(a,uint32(E)+23))
b=b+bV
goto z
B:j= *_i32(a,uint32(g+8))
if q!=71{goto i
}
bL=int32(*_u8(a,uint32(d)+16))
if bL!=1{goto i
}
b3=int64(*_u8(a,uint32(b)+7))
b4=int64(*_u8(a,uint32(b)+1))
b5=int64(*_u8(a,uint32(b)))
b6=int64(*_u8(a,uint32(b)+2))
b7=int64(*_u8(a,uint32(b)+3))
b8=int64(*_u8(a,uint32(b)+4))
b9=int64(*_u8(a,uint32(b)+5))
ca=int64(*_u8(a,uint32(b)+6))
*_i64(a,uint32(j)+40)=b3+(b4<<48|b5<<56|b6<<40|b7<<32|b8<<24|b9<<16|ca<<8)
i:L= *_i32(a,uint32(j)+28)
if bA==0{goto O
}
switch L-4{case 0:goto j
default:case 2:goto k
case 4:goto l
case 6:goto P
}
Q:af= *_i32(a,uint32(b)+12)
aX=16
aY= -16711936
A=8
*_f64(a,uint32(c)+24)=base.F64_convert_i32_s(int32(uint32((af^base.I32_rotr(af,aX))&aY)>>(uint(A)%32))^base.I32_rotr(af,A))
ag= *_i32(a,uint32(b)+8)
bm=base.F64_convert_i32_s(int32(uint32((ag^base.I32_rotr(ag,aX))&aY)>>(uint(A)%32))^base.I32_rotr(ag,A))
R: *_f64(a,uint32(c)+16)=bm
if q==70{goto S
}
bn= *_f64(a,uint32(d))
*_f64(a,uint32(j)+64)=bn
*_f64(a,uint32(j)+48)=bn
a0=int32(*_u8(a,uint32(d)+17))
*_i32(a,uint32(j)+60)=a0
*_i32(a,uint32(j)+56)=a0
bP=int32(*_u8(a,uint32(d)+16))
*_i32(a,uint32(j)+32)=bP-1
*_i32(a,uint32(j)+20)=c+16
bQ= *_i32(a,uint32(g))
a1=m.T0[bQ].(func(*base.Module,int32)int32)(m,j)
a=m.M
bR=m.ExcPending
if bR!=0{goto d
}
if a1!=0{l=a1
goto c
}
au= *_f64(a,uint32(j)+64)
if base.F64_lt(au,f)!=0{goto T
}
bo=f
U:if base.F64_lt(f,float64(0))!=0{goto V
}
bp=bo
W:a2= *_i32(a,uint32(j)+60)
if a2<e{goto X
}
ai=e
Y:if ai!=0{i=bp
h=ai
goto b
}
goto a
O:switch L-4{case 0:goto m
default:case 2:goto n
case 4:goto o
case 6:goto Z
}
aa:V= *_i32(a,uint32(b)+12)
aN=16
aO= -16711936
v=8
*_f64(a,uint32(c)+24)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((V^base.I32_rotr(V,aN))&aO)>>(uint(v)%32))^base.I32_rotr(V,v)))
W= *_i32(a,uint32(b)+8)
bm=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((W^base.I32_rotr(W,aN))&aO)>>(uint(v)%32))^base.I32_rotr(W,v)))
goto R
m:T= *_i32(a,uint32(b)+20)
aL=16
aM= -16711936
u=8
*_f64(a,uint32(c)+40)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((T^base.I32_rotr(T,aL))&aM)>>(uint(u)%32))^base.I32_rotr(T,u)))
U= *_i32(a,uint32(b)+16)
*_f64(a,uint32(c)+32)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((U^base.I32_rotr(U,aL))&aM)>>(uint(u)%32))^base.I32_rotr(U,u)))
goto aa
n:R= *_i32(a,uint32(b)+28)
aJ=16
aK= -16711936
t=8
*_f64(a,uint32(c)+56)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((R^base.I32_rotr(R,aJ))&aK)>>(uint(t)%32))^base.I32_rotr(R,t)))
S= *_i32(a,uint32(b)+24)
*_f64(a,uint32(c)+48)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((S^base.I32_rotr(S,aJ))&aK)>>(uint(t)%32))^base.I32_rotr(S,t)))
goto m
o:P= *_i32(a,uint32(b)+36)
aH=16
aI= -16711936
s=8
*_f64(a,uint32(c)+72)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((P^base.I32_rotr(P,aH))&aI)>>(uint(s)%32))^base.I32_rotr(P,s)))
Q= *_i32(a,uint32(b)+32)
*_f64(a,uint32(c)+64)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((Q^base.I32_rotr(Q,aH))&aI)>>(uint(s)%32))^base.I32_rotr(Q,s)))
goto n
Z:N= *_i32(a,uint32(b)+44)
aF=16
aG= -16711936
r=8
*_f64(a,uint32(c)+88)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((N^base.I32_rotr(N,aF))&aG)>>(uint(r)%32))^base.I32_rotr(N,r)))
O= *_i32(a,uint32(b)+40)
*_f64(a,uint32(c)+80)=base.F64_promote_f32(base.F32_reinterpret_i32(int32(uint32((O^base.I32_rotr(O,aF))&aG)>>(uint(r)%32))^base.I32_rotr(O,r)))
goto o
j:ad= *_i32(a,uint32(b)+20)
aV=16
aW= -16711936
z=8
*_f64(a,uint32(c)+40)=base.F64_convert_i32_s(int32(uint32((ad^base.I32_rotr(ad,aV))&aW)>>(uint(z)%32))^base.I32_rotr(ad,z))
ae= *_i32(a,uint32(b)+16)
*_f64(a,uint32(c)+32)=base.F64_convert_i32_s(int32(uint32((ae^base.I32_rotr(ae,aV))&aW)>>(uint(z)%32))^base.I32_rotr(ae,z))
goto Q
k:ab= *_i32(a,uint32(b)+28)
aT=16
aU= -16711936
y=8
*_f64(a,uint32(c)+56)=base.F64_convert_i32_s(int32(uint32((ab^base.I32_rotr(ab,aT))&aU)>>(uint(y)%32))^base.I32_rotr(ab,y))
ac= *_i32(a,uint32(b)+24)
*_f64(a,uint32(c)+48)=base.F64_convert_i32_s(int32(uint32((ac^base.I32_rotr(ac,aT))&aU)>>(uint(y)%32))^base.I32_rotr(ac,y))
goto j
l:Z= *_i32(a,uint32(b)+36)
aR=16
aS= -16711936
x=8
*_f64(a,uint32(c)+72)=base.F64_convert_i32_s(int32(uint32((Z^base.I32_rotr(Z,aR))&aS)>>(uint(x)%32))^base.I32_rotr(Z,x))
aa= *_i32(a,uint32(b)+32)
*_f64(a,uint32(c)+64)=base.F64_convert_i32_s(int32(uint32((aa^base.I32_rotr(aa,aR))&aS)>>(uint(x)%32))^base.I32_rotr(aa,x))
goto k
P:X= *_i32(a,uint32(b)+44)
aP=16
aQ= -16711936
w=8
*_f64(a,uint32(c)+88)=base.F64_convert_i32_s(int32(uint32((X^base.I32_rotr(X,aP))&aQ)>>(uint(w)%32))^base.I32_rotr(X,w))
Y= *_i32(a,uint32(b)+40)
*_f64(a,uint32(c)+80)=base.F64_convert_i32_s(int32(uint32((Y^base.I32_rotr(Y,aP))&aQ)>>(uint(w)%32))^base.I32_rotr(Y,w))
goto l
S: *_i32(a,uint32(c)+12)=0
bM= *_i32(a,uint32(g))
aZ=m.T0[bM].(func(*base.Module,int32,int32,int32,int32)int32)(m,j,L,c+16,c+12)
a=m.M
bN=m.ExcPending
if bN!=0{goto d
}
if aZ!=0{l=aZ
goto c
}
bO= *_i32(a,uint32(c)+12)
if bO!=0{goto ab
}
ah=0
ac:if ah!=0{i=float64(0)
h=ah
goto b
}
goto a
ab:ah=e
goto ac
T:bo=au
goto U
V:bp=au
goto W
X:ai=a2
goto Y
ad:cr= *_f64(a,uint32(g))
if base.F64_le(o,cr)!=0{i=f
h=e
goto b
}
goto a
C:aj=8
ak= *_i32(a,uint32(b+a3+aj))
a4=int32(uint32((ak^base.I32_rotr(ak,int32(16)))&-16711936)>>(uint(aj)%32))^base.I32_rotr(ak,aj)
if n==1{goto ae
}
o=base.F64_promote_f32(base.F32_reinterpret_i32(a4))
af:switch q-63{case 0:i=f
h=e
goto b
case 1:goto a
default:case 3:goto ad
case 4:goto ag
case 5:goto ah
case 6:goto ai
}
co= *_f64(a,uint32(g))
if base.F64_eq(o,co)!=0{i=f
h=e
goto b
}
goto a
ae:o=base.F64_convert_i32_s(a4)
goto af
ai:cn= *_f64(a,uint32(g))
if base.F64_gt(o,cn)!=0{i=f
h=e
goto b
}
goto a
ah:cm= *_f64(a,uint32(g))
if base.F64_ge(o,cm)!=0{i=f
h=e
goto b
}
goto a
ag:cl= *_f64(a,uint32(g))
if base.F64_lt(o,cl)!=0{i=f
h=e
goto b
}
goto a
E:cp= *_f64(a,uint32(g))
an= *_i32(a,uint32(B)+8)
a9=8
ba=int32(uint32((an^base.I32_rotr(an,int32(16)))&-16711936)>>(uint(a9)%32))^base.I32_rotr(an,a9)
if n==1{goto aj
}
bt=base.F64_promote_f32(base.F32_reinterpret_i32(ba))
ak:if base.F64_ge(cp,bt)!=0{i=f
h=e
goto b
}
goto a
D:bq= *_f64(a,uint32(g))
al= *_i32(a,uint32(B)+8)
a5=8
a6=int32(uint32((al^base.I32_rotr(al,int32(16)))&-16711936)>>(uint(a5)%32))^base.I32_rotr(al,a5)
if n==1{goto al
}
br=base.F64_promote_f32(base.F32_reinterpret_i32(a6))
am:if base.F64_ge(bq,br)==0{goto a
}
am= *_i32(a,uint32(B)+12)
a7=8
a8=int32(uint32((am^base.I32_rotr(am,int32(16)))&-16711936)>>(uint(a7)%32))^base.I32_rotr(am,a7)
if n==1{goto an
}
bs=base.F64_promote_f32(base.F32_reinterpret_i32(a8))
ao:if base.F64_le(bq,bs)!=0{i=f
h=e
goto b
}
goto a
al:br=base.F64_convert_i32_s(a6)
goto am
an:bs=base.F64_convert_i32_s(a8)
goto ao
aj:bt=base.F64_convert_i32_s(ba)
goto ak
F:bu=base.F64_convert_i32_s(bc)
goto G
I:cb=int64(*_u8(a,uint32(k)+7))
cc=int64(*_u8(a,uint32(k)+1))
cd=int64(*_u8(a,uint32(k)))
ce=int64(*_u8(a,uint32(k)+2))
cf=int64(*_u8(a,uint32(k)+3))
cg=int64(*_u8(a,uint32(k)+4))
ch=int64(*_u8(a,uint32(k)+5))
ci=int64(*_u8(a,uint32(k)+6))
as=cb+(cc<<48|cd<<56|ce<<40|cf<<32|cg<<24|ch<<16|ci<<8)
aq=0
bj= *_i32(a,uint32(l0)+24)
if bj<=aq{C=aq
at=as
goto h
}
bY= *_i32(a,uint32(l0)+32)
ar=bY+8
bk=bj
ap:cj= *_i64(a,uint32(ar))
if as==cj{l=267
goto c
}
bl=bk-1
if bl!=0{ar=ar+24
bk=bl
goto ap
}
C=aq
at=as
goto h
J:Fn24234(m,l0)
a=m.M
bZ=m.ExcPending
if bZ!=0{goto d
}
goto K
L:bw=bv
goto M
N:l=7
goto c
}
func Fn29377(m*base.Module,l0 int32,l1 int32){a:=m.M
var eE,my,g,mz,b,C,mA,mB,O,d,c,mC,eF,eG,eH,eI int32
var eJ,mD,eK,mE,eL,cv,P,eM,eN,eO,Q,cw,R,eP,eQ,mF int32
var mG,mH,D,eR,eS,mI,eT,mJ,eU,eV,S,mK,eW,eX,eY,T int32
var cx,U,eZ,e0,mL,mM,mN,e1,E,mO,e2,e3,F,e,e4,mP int32
var mQ,e5,mR,e6,e7,mS,mT,mU,cy,cz,e8,e9,V,cA,W,fa int32
var fb,mV,mW,mX,mY,cB,mZ,m0,fc,X,fd,fe,ff,fg,Y,cC int32
var Z,fh,fi,m1,m2,m3,fj,fk,fl,aa,cD,ab,fm,fn,m4,m5 int32
var fo,fp,ac,m6,fq,fr,ad,cE,ae,fs,ft,m7,m8,m9,na,fu int32
var cF,nb,nc,nd,ne,nf,cG,fv,fw,cH,cI,cJ,fx,fy,fz,af int32
var cK,ag,fA,fB,ng,nh,fC,fD,cL,fE,fF,ah,cM,ai,fG,fH int32
var ni,nj,fI,cN,aj,fJ,fK,fL,ak,cO,al,fM,fN,nk,nl,fO int32
var am,fP,fQ,fR,an,cP,ao,fS,fT,nm,nn,fU,fV,ap,no,fW int32
var fX,aq,cQ,ar,fY,fZ,np,nq,nr,f0,ns,nt,cR,as,nu,f1 int32
var f2,nv,cS,f3,nw,f4,at,f5,f6,f7,f8,f9,au,cT,av,ga int32
var gb,nx,ny,gc,aw,gd,ge,ax,cU,ay,gf,gg,nz,nA,nB,nC int32
var cV,az,cW,gh,gi,gj,aA,cX,aB,gk,gl,nD,nE,gm,aC,gn int32
var gp,aD,cY,aE,gq,gr,nF,nG,nH,nI,nJ,nK,gs,gt,gu,gv int32
var aF,cZ,aG,gw,gx,nL,nM,gy,aH,aI,gz,p,nN,nO,c0,nP int32
var gA,gB,gC,c1,c2,nQ,gD,c3,c4,nR,gE,nS,aJ,gF,c5,c6 int32
var gG,c7,c8,nT,nU,c9,nV,nW,da,gH,gI,gJ,gK,db,nX,gL int32
var nY,gM,dc,gN,aK,gO,gP,gQ,aL,dd,aM,gR,gS,nZ,n0,f int32
var G,n1,gT,gU,gV,n2,gW,H,aN,gX,de,gY,n3,gZ,g0,g1 int32
var g2,n4,g3,n5,g4,g5,n6,df,n7,n8,aO,q,aP,n9,g6,g7 int32
var g8,g9,aQ,dg,aR,ha,hb,oa,ob,oc,aS,od,h,i,hc,dh int32
var di,oe,of,aT,og,oh,hd,he,dj,oi,oj,hf,dk,dl,hg,dm int32
var hh,hi,hj,I,ok,hk,ol,hl,hm,hn,ho,hp,hq,hr,hs,ht int32
var dn,J,om,on,oo,op,j,r,oq,aU,hu,hv,hw,hx,hy,aV int32
var do,aW,hz,hA,or,os,ot,ou,ov,ow,hB,ox,oy,oz,hC,hD int32
var hE,oA,aX,oB,hF,hG,hH,aY,dp,aZ,hI,hJ,oC,oD,oE,oF int32
var hK,hL,hM,hN,oG,a0,hO,hP,hQ,hR,a1,dq,a2,hS,hT,oH int32
var oI,hU,hV,hW,hX,oJ,oK,oL,hY,oM,oN,hZ,h0,h1,oO,a3 int32
var h2,h3,h4,h5,a4,dr,a5,h6,h7,oP,oQ,h8,h9,ia,ib,ic int32
var oR,id,ie,ig,ih,oS,ii,ds,dt,du,ij,ik,a6,dv,a7,il int32
var im,oT,oU,oV,oW,in,io,ip,iq,oX,a8,dw,oY,ir,is,it int32
var a9,dx,ba,iu,iv,oZ,o0,iw,ix,iy,iz,o1,o2,o3,o4,o5 int32
var o6,iA,o7,o8,o9,iB,iC,iD,bb,iE,iF,iG,bc,dy,bd,iH int32
var iI,pa,pb,pc,pd,pe,iJ,iK,iL,iM,be,pf,iN,iO,iP,bf int32
var dz,bg,iQ,iR,pg,ph,pi,iS,iT,iU,iV,pj,pk,pl,iW,pm int32
var pn,iX,iY,iZ,bh,i0,i1,i2,i3,bi,dA,bj,i4,i5,po,pp int32
var i6,i7,i8,i9,ja,jb,jc,jd,je,jf,K,s,dB,dC,jg,jh int32
var bk,dD,bl,ji,jj,pq,pr,ps,pt,pu,pv,pw,jk,jl,l,jm int32
var jn,jo,jp,bm,dE,bn,jq,jr,px,py,bo,pz,js,jt,bp,dF int32
var bq,ju,jv,pA,pB,pC,br,pD,jw,jx,jy,bs,dG,bt,jz,jA int32
var pE,pF,pG,bu,pH,jB,jC,bv,dH,bw,jD,jE,pI,pJ,jF,jG int32
var jH,jI,bx,dI,by,jJ,jK,pK,pL,pM,pN,pO,t,pP,dJ,jL int32
var pQ,pR,jM,jN,jO,jP,pS,pT,pU,pV,pW,pX,u,jQ,jR,jS int32
var bz,pY,jT,jU,jV,bA,dK,bB,jW,jX,pZ,p0,bC,p1,jY,jZ int32
var j0,bD,dL,bE,j1,j2,p2,p3,p4,j3,j4,j5,j6,L,j7,p5 int32
var j8,j9,p6,p7,bF,dM,bG,p8,p9,qa,ka,dN,qb,qc,qd,kb int32
var dO,kc,kd,ke,bH,qe,kf,kg,kh,bI,dP,bJ,ki,kj,qf,qg int32
var kk,qh,kl,km,kn,ko,qi,bK,kp,kq,kr,qj,bL,qk,ql,ks int32
var kt,qm,bM,qn,ku,qo,kv,kw,qp,kx,dQ,qq,ky,kz,qr,kA int32
var dR,bN,dS,bO,qs,qt,qu,dT,qv,qw,qx,dU,kB,kC,kD,kE int32
var bP,kF,kG,kH,bQ,dV,bR,kI,kJ,qy,qz,kK,qA,kL,kM,bS int32
var qB,kN,kO,kP,bT,dW,bU,kQ,kR,qC,qD,qE,kS,qF,kT,kU int32
var bV,qG,kV,kW,bW,dX,bX,kX,kY,qH,qI,qJ,qK,v,qL,qM int32
var kZ,k0,k1,k2,k3,qN,k4,qO,dY,dZ,d0,qP,qQ,qR,qS,k int32
var k5,d1,k6,qT,d2,k7,qU,qV,qW,bY,k8,qX,qY,qZ,q0,bZ int32
var d3,d4,q1,b0,k9,q2,la,lb,lc,b1,d5,b2,ld,le,q3,q4 int32
var q5,q6,q7,lf,w,b3,b4,lg,x,q8,q9,d6,N,ra,lh,li int32
var lj,lk,rb,ll,d7,lm,ln,b5,d8,b6,lo,lp,rc,rd,n,lq int32
var d9,lr,ls,lt,lu,b7,ea,b8,lv,lw,re,rf,lx,ly,lz,lA int32
var b9,eb,ca,lB,lC,rg,rh,o,lD,lE,lF,lG,lH,cb,ec,cc int32
var lI,lJ,ri,rj,lK,lL,lM,lN,cd,ed,ce,lO,lP,rk,rl,ee int32
var cf,lQ,lR,cg,ef,ch,lS,lT,rm,rn,eg,ci,cj,lU,y,ro int32
var rp,eh,lV,z,lW,rq,lX,lY,rr,lZ,rs,l2,l3,rt,ei,ej int32
var l4,l5,ck,ek,cl,l6,l7,ru,rv,rw,rx,cm,l8,cn,co,l9 int32
var A,ry,rz,el,ma,B,mb,rA,mc,md,rB,me,rC,mf,mg,rD int32
var em,en,mh,mi,cp,eo,cq,mj,mk,rE,rF,rG,rH,cr,ml,rI int32
var rJ,cs,ct,cu,rK,rL,ep,rM,rN,mm,mn,eq,er,rO,mo,es int32
var et,rP,eu,rQ,rR,mp,mq,mr,ms,ev,ew,rS,mt,ex,ey,rT int32
var ez,rU,rV,mu,mv,mw,eA,eB,rW,mx,eC,eD int32
eE=0
my=m.G0
g=my-16
m.G0=g
mz= *_i32(a,uint32(l1)+uint32(_consts[86]))
b= *_i32(a,uint32(mz))
C=int32(*_u16(a,uint32(b)+155))
mA=int32(*_u8(a,uint32(l0)+uint32(_consts[87])))
if mA!=0{goto Y
}
O=0
Z:d=int32(*_u8(a,uint32(b)))
c= *_i32(a,uint32(l1)+uint32(_consts[88]))
mC= *_i32(a,uint32(l0)+24)
if mC==0{D=C
goto q
}
if O!=0{D=C
goto q
}
eF=int32(*_u8(a,uint32(d)+uint32(_consts[89])))
eG=int32(*_u8(a,uint32(d)+uint32(_consts[90])))
if uint32(eF)<uint32(eG){goto aa
}
eH=eG
ab:if base.B2i32(7<uint32(eH))==0{D=C
goto q
}
eI= *_i32(a,uint32(l1)+uint32(_consts[91]))
eJ= *_i32(a,uint32(l1)+uint32(_consts[92]))
if eJ!=0{goto ac
}
eK=eE
ad:if eI!=0{goto ae
}
eL=0
af:cv=6
P=c+eL*cv+eK*cv
eM=4
eN=int32(*_u16(a,uint32(P)+uint32(_consts[93])))
eO=int32(uint32(eN)>>(uint(eM)%32))+eM
Q=P+11852
cw=0
ag:R=int32(*_u16(a,uint32(Q)))
if cw<int32(uint32(C)>>(uint(cv)%32))&1{goto ah
}
eP=R-int32(uint32(R)>>(uint(eO)%32))
ai: *_u16(a,uint32(Q))=uint16(eP)
eQ=cw+1
if 1!=eQ{Q=Q+2
cw=eQ
goto ag
}
mF=int32(*_u16(a,uint32(P)+uint32(_consts[93])))
mG=mF+base.B2i32(uint32(eN)<32)
*_u16(a,uint32(P)+uint32(_consts[93]))=uint16(mG)
mH=int32(*_u16(a,uint32(b)+155))
D=mH
q:if(int32(uint32(D)>>6)|O)&1==0{goto aj
}
e1=D
ak:E=l1+224
if e1&128!=0{goto c
}
mO=int32(*_i8(a,uint32(b)+16))
if 0<mO{goto c
}
e2= *_i32(a,uint32(l1)+uint32(_consts[92]))
e3= *_i32(a,uint32(l1)+uint32(_consts[91]))
F=int32(*_u8(a,uint32(b)))
e= *_i32(a,uint32(l1)+uint32(_consts[88]))
e4=int32(*_u8(a,uint32(b)+2))
mP=int32(*_u8(a,uint32(l0)))
if mP&253==0{goto al
}
mU=int32(*_u8(a,uint32(F)+uint32(_consts[94])))
cy=e+mU*28+12726
am:cz=cy+26
e8=int32(*_u16(a,uint32(cz)))
e9=int32(uint32(e8)>>4)+5
V=cy
cA=0
an:W=int32(*_u16(a,uint32(V)))
if cA<base.I32_extend8_s(e4){goto ao
}
fa=W-int32(uint32(W)>>(uint(e9)%32))
ap: *_u16(a,uint32(V))=uint16(fa)
fb=cA+1
if 12!=fb{V=V+2
cA=fb
goto an
}
mV=int32(*_u16(a,uint32(cz)))
mW=mV+base.B2i32(uint32(e8)<32)
*_u16(a,uint32(cz))=uint16(mW)
mX=int32(*_u8(a,uint32(b)+2))
if mX!=0{goto d
}
mY=int32(*_u8(a,uint32(b)+130))
if mY!=0{goto d
}
cB=int32(*_u8(a,uint32(b)))
if cB==255{goto d
}
mZ= *_i32(a,uint32(l0)+uint32(_consts[95]))
m0=int32(*_u8(a,uint32(mZ)+60))
if m0==0{goto d
}
fc=int32(1)<<(uint(cB)%32)
if fc&2033663==0{goto d
}
if fc&3083263==0{goto d
}
X=e+cB*6
fd=int32(*_i8(a,uint32(b)+79))
fe=4
ff=int32(*_u16(a,uint32(X)+uint32(_consts[96])))
fg=int32(uint32(ff)>>(uint(fe)%32))+fe
Y=X+12562
cC=0
aq:Z=int32(*_u16(a,uint32(Y)))
if cC<fd{goto ar
}
fh=Z-int32(uint32(Z)>>(uint(fg)%32))
as: *_u16(a,uint32(Y))=uint16(fh)
fi=cC+1
if 1!=fi{Y=Y+2
cC=fi
goto aq
}
m1=int32(*_u16(a,uint32(X)+uint32(_consts[96])))
m2=m1+base.B2i32(uint32(ff)<32)
*_u16(a,uint32(X)+uint32(_consts[96]))=uint16(m2)
if fd==0{goto d
}
m3=int32(*_i8(a,uint32(b)+78))
fj=int32(*_u16(a,uint32(e)+uint32(_consts[97])))
fk=4
fl=int32(uint32(fj)>>(uint(fk)%32))+5
aa=e+12694
cD=0
at:ab=int32(*_u16(a,uint32(aa)))
if cD<m3{goto au
}
fm=ab-int32(uint32(ab)>>(uint(fl)%32))
av: *_u16(a,uint32(aa))=uint16(fm)
fn=cD+1
if fk!=fn{aa=aa+2
cD=fn
goto at
}
m4=int32(*_u16(a,uint32(e)+uint32(_consts[97])))
m5=m4+base.B2i32(uint32(fj)<32)
*_u16(a,uint32(e)+uint32(_consts[97]))=uint16(m5)
d:fo=int32(*_u8(a,uint32(b)+2))
if uint32((fo-9)&255)<248{goto z
}
if uint32(F)<3{goto z
}
fp=4
ac=e+fo<<(uint(fp)%32)
m6=int32(*_u8(a,uint32(b)+76))
fq=int32(*_u16(a,uint32(ac)+uint32(_consts[98])))
fr=int32(uint32(fq)>>(uint(fp)%32))+5
ad=ac+14870
cE=0
aw:ae=int32(*_u16(a,uint32(ad)))
if cE<base.I32_extend8_s(m6+3){goto ax
}
fs=ae-int32(uint32(ae)>>(uint(fr)%32))
ay: *_u16(a,uint32(ad))=uint16(fs)
ft=cE+1
if 6!=ft{ad=ad+2
cE=ft
goto aw
}
m7=int32(*_u16(a,uint32(ac)+uint32(_consts[98])))
m8=m7+base.B2i32(uint32(fq)<32)
*_u16(a,uint32(ac)+uint32(_consts[98]))=uint16(m8)
z:m9=int32(*_u8(a,uint32(E)+12))
if m9!=1{goto c
}
na= *_i32(a,uint32(l1)+uint32(_consts[86]))
fu= *_i32(a,uint32(na))
cF=int32(*_u8(a,uint32(fu)))
nb=int32(*_u16(a,uint32(fu)+155))
nc= *_i32(a,uint32(E+nb&7<<2)+uint32(_consts[99]))
if nc!=0{goto az
}
cG=int32(base.Ui32(int32(3083263))>>(uint(cF)%32))&base.B2i32(int32(1)<<(uint(cF)%32)&2033663!=0)
aA:fv=e+cG*390+e4*30+12838
fw=int32(*_i8(a,uint32(b)+3))
cH=1
cI=14-(cG^cH)
cJ=fv+cI<<(uint(cH)%32)
fx=int32(*_u16(a,uint32(cJ)))
fy=4
fz=int32(uint32(fx)>>(uint(fy)%32))+base.B2i32(3<uint32(cI))+fy
af=fv
cK=0
aB:ag=int32(*_u16(a,uint32(af)))
if cK<fw{goto aC
}
fA=ag-int32(uint32(ag)>>(uint(fz)%32))
aD: *_u16(a,uint32(af))=uint16(fA)
fB=cK+1
if cI-cH!=fB{af=af+2
cK=fB
goto aB
}
ng=int32(*_u16(a,uint32(cJ)))
nh=ng+base.B2i32(uint32(fx)<32)
*_u16(a,uint32(cJ))=uint16(nh)
fC=fw&255
if fC!=13{goto A
}
fD=int32(*_u8(a,uint32(b)+81))
cL=int32(*_i8(a,uint32(b)+80))
fE=int32(*_u16(a,uint32(e)+uint32(_consts[100])))
fF=int32(uint32(fE)>>4)+5
ah=e+21018
cM=0
aE:ai=int32(*_u16(a,uint32(ah)))
if cM<cL{goto aF
}
fG=ai-int32(uint32(ai)>>(uint(fF)%32))
aG: *_u16(a,uint32(ah))=uint16(fG)
fH=cM+1
if 7!=fH{ah=ah+2
cM=fH
goto aE
}
ni=int32(*_u16(a,uint32(e)+uint32(_consts[100])))
nj=ni+base.B2i32(uint32(fE)<32)
*_u16(a,uint32(e)+uint32(_consts[100]))=uint16(nj)
fI=cL+1
cN=fI*11>>5
if cN!=0{goto aH
}
aI:fO=cN*-3+fI
if fO==0{goto A
}
am=e+fO*102+cN*34
fP=15
fQ=int32(*_u16(a,uint32(am)+uint32(_consts[101])))
fR=int32(uint32(fQ)>>4)+5
an=am+20934
cP=0
aJ:ao=int32(*_u16(a,uint32(an)))
if cP<fD&fP{goto aK
}
fS=ao-int32(uint32(ao)>>(uint(fR)%32))
aL: *_u16(a,uint32(an))=uint16(fS)
fT=cP+1
if fP!=fT{an=an+2
cP=fT
goto aJ
}
nm=int32(*_u16(a,uint32(am)+uint32(_consts[101])))
nn=nm+base.B2i32(uint32(fQ)<32)
*_u16(a,uint32(am)+uint32(_consts[101]))=uint16(nn)
A:fU=int32(*_u8(a,uint32(fC)+uint32(_consts[102])))
if uint32((fU-9)&255)<248{goto B
}
if uint32(F)<3{goto B
}
fV=4
ap=e+fU<<(uint(fV)%32)
no=int32(*_u8(a,uint32(b)+77))
fW=int32(*_u16(a,uint32(ap)+uint32(_consts[98])))
fX=int32(uint32(fW)>>(uint(fV)%32))+5
aq=ap+14870
cQ=0
aM:ar=int32(*_u16(a,uint32(aq)))
if cQ<base.I32_extend8_s(no+3){goto aN
}
fY=ar-int32(uint32(ar)>>(uint(fX)%32))
aO: *_u16(a,uint32(aq))=uint16(fY)
fZ=cQ+1
if 6!=fZ{aq=aq+2
cQ=fZ
goto aM
}
np=int32(*_u16(a,uint32(ap)+uint32(_consts[98])))
nq=np+base.B2i32(uint32(fW)<32)
*_u16(a,uint32(ap)+uint32(_consts[98]))=uint16(nq)
B:nr=int32(*_u8(a,uint32(l0)+443))
if nr==0{goto c
}
if int32(1)<<(uint(F)%32)&57351!=0{goto aP
}
f0=0
aQ:if f0!=0{goto c
}
ns=int32(*_u8(a,uint32(b)))
nt=int32(*_u8(a,uint32(ns)+uint32(_consts[103])))
cR=nt-6
as= *_i32(a,uint32(l1)+uint32(_consts[88]))
nu=int32(*_u8(a,uint32(b)+2))
if nu!=0{goto C
}
f1= *_i32(a,uint32(l1)+uint32(_consts[91]))
f2= *_i32(a,uint32(l1)+uint32(_consts[92]))
if f2!=0{goto aR
}
cS=0
aS:f3=int32(*_u8(a,uint32(b)+130))
if f1!=0{goto aT
}
f4=cS
aU:at=as+cR*18+f4*6
f5=f3&255
f6=0
f7=4
f8=int32(*_u16(a,uint32(at)+uint32(_consts[104])))
f9=int32(uint32(f8)>>(uint(f7)%32))+f7
au=at+11204
cT=f6
aV:av=int32(*_u16(a,uint32(au)))
if cT<base.B2i32(f5!=f6){goto aW
}
ga=av-int32(uint32(av)>>(uint(f9)%32))
aX: *_u16(a,uint32(au))=uint16(ga)
gb=cT+1
if 1!=gb{au=au+2
cT=gb
goto aV
}
nx=int32(*_u16(a,uint32(at)+uint32(_consts[104])))
ny=nx+base.B2i32(uint32(f8)<32)
*_u16(a,uint32(at)+uint32(_consts[104]))=uint16(ny)
if f5==0{goto C
}
gc=4
aw=as+cR<<(uint(gc)%32)
gd=int32(*_u16(a,uint32(aw)+uint32(_consts[105])))
ge=int32(uint32(gd)>>(uint(gc)%32))+5
ax=aw+9720
cU=0
aY:ay=int32(*_u16(a,uint32(ax)))
if cU<base.I32_extend8_s(f3-2){goto aZ
}
gf=ay-int32(uint32(ay)>>(uint(ge)%32))
a0: *_u16(a,uint32(ax))=uint16(gf)
gg=cU+1
if 6!=gg{ax=ax+2
cU=gg
goto aY
}
nz=int32(*_u16(a,uint32(aw)+uint32(_consts[105])))
nA=nz+base.B2i32(uint32(gd)<32)
*_u16(a,uint32(aw)+uint32(_consts[105]))=uint16(nA)
C:nB=int32(*_u8(a,uint32(b)+3))
if nB!=0{goto c
}
nC=int32(*_u8(a,uint32(b)+130))
cV=0
az=as+base.B2i32(nC!=cV)*6
cW=int32(*_u8(a,uint32(b)+131))
gh=4
gi=int32(*_u16(a,uint32(az)+uint32(_consts[106])))
gj=int32(uint32(gi)>>(uint(gh)%32))+gh
aA=az+11330
cX=cV
a1:aB=int32(*_u16(a,uint32(aA)))
if cX<base.B2i32(cW!=cV){goto a2
}
gk=aB-int32(uint32(aB)>>(uint(gj)%32))
a3: *_u16(a,uint32(aA))=uint16(gk)
gl=cX+1
if 1!=gl{aA=aA+2
cX=gl
goto a1
}
nD=int32(*_u16(a,uint32(az)+uint32(_consts[106])))
nE=nD+base.B2i32(uint32(gi)<32)
*_u16(a,uint32(az)+uint32(_consts[106]))=uint16(nE)
if cW==0{goto c
}
gm=4
aC=as+cR<<(uint(gm)%32)
gn=int32(*_u16(a,uint32(aC)+uint32(_consts[107])))
gp=int32(uint32(gn)>>(uint(gm)%32))+5
aD=aC+9832
cY=0
a4:aE=int32(*_u16(a,uint32(aD)))
if cY<base.I32_extend8_s(cW-2){goto a5
}
gq=aE-int32(uint32(aE)>>(uint(gp)%32))
a6: *_u16(a,uint32(aD))=uint16(gq)
gr=cY+1
if 6!=gr{aD=aD+2
cY=gr
goto a4
}
nF=int32(*_u16(a,uint32(aC)+uint32(_consts[107])))
nG=nF+base.B2i32(uint32(gn)<32)
*_u16(a,uint32(aC)+uint32(_consts[107]))=uint16(nG)
c:nH=int32(*_u8(a,uint32(l0)))
if nH&253!=0{goto h
}
nI=int32(*_u8(a,uint32(l0)+443))
if nI!=1{goto h
}
nJ=int32(*_u8(a,uint32(l0)+444))
if nJ==0{goto h
}
nK=int32(*_u16(a,uint32(b)+155))
gs=int32(uint32(nK)>>7)&1
gt=4
gu=int32(*_u16(a,uint32(c)+uint32(_consts[108])))
gv=int32(uint32(gu)>>(uint(gt)%32))+gt
aF=c+12484
cZ=0
a7:aG=int32(*_u16(a,uint32(aF)))
if cZ<gs{goto a8
}
gw=aG-int32(uint32(aG)>>(uint(gv)%32))
a9: *_u16(a,uint32(aF))=uint16(gw)
gx=cZ+1
if 1!=gx{aF=aF+2
cZ=gx
goto a7
}
nL=int32(*_u16(a,uint32(c)+uint32(_consts[108])))
nM=nL+base.B2i32(uint32(gu)<32)
*_u16(a,uint32(c)+uint32(_consts[108]))=uint16(nM)
if gs==0{goto h
}
gy=b+16
aH=int32(*_i8(a,uint32(gy)))
aI=int32(*_i8(a,uint32(gy)+1))
if aI<=0{c0=aH
goto r
}
gz=5
if base.B2i32(aH<gz)&base.B2i32(uint32(gz)<=uint32(aI))!=0{goto D
}
p=0
ba:if p==9{goto D
}
nN=int32(*_u8(a,uint32(p)+uint32(_consts[109])))
if nN==aH&255{goto bb
}
bc:p=p+1
goto ba
Y:mB=int32(*_u8(a,uint32(l0+C&7<<2)+uint32(_consts[110])))
O=int32(uint32(mB&32)>>5)
goto Z
aa:eH=eF
goto ab
ac:mD=int32(*_u16(a,uint32(eJ)+155))
eK=int32(uint32(mD)>>6)&1
goto ad
ae:mE=int32(*_u16(a,uint32(eI)+155))
eL=int32(uint32(mE)>>6)&1
goto af
ah:eP=R+(32768-R)>>(uint(eO)%32)
goto ai
aj:eR= *_i32(a,uint32(l1)+uint32(_consts[91]))
eS= *_i32(a,uint32(l1)+uint32(_consts[92]))
if eS!=0{goto bd
}
eT=eE
be:if eR!=0{goto bf
}
eU=0
bg:eV=6
S=c+eU*eV+eT*eV
mK=int32(*_i8(a,uint32(b)+132))
eW=4
eX=int32(*_u16(a,uint32(S)+uint32(_consts[111])))
eY=int32(uint32(eX)>>(uint(eW)%32))+eW
T=S+11870
cx=0
bh:U=int32(*_u16(a,uint32(T)))
if cx<mK{goto bi
}
eZ=U-int32(uint32(U)>>(uint(eY)%32))
bj: *_u16(a,uint32(T))=uint16(eZ)
e0=cx+1
if 1!=e0{T=T+2
cx=e0
goto bh
}
mL=int32(*_u16(a,uint32(S)+uint32(_consts[111])))
mM=mL+base.B2i32(uint32(eX)<32)
*_u16(a,uint32(S)+uint32(_consts[111]))=uint16(mM)
mN=int32(*_u16(a,uint32(b)+155))
e1=mN
goto ak
bd:mI=int32(*_u8(a,uint32(eS)+132))
eT=mI
goto be
bf:mJ=int32(*_u8(a,uint32(eR)+132))
eU=mJ
goto bg
bi:eZ=U+(32768-U)>>(uint(eY)%32)
goto bj
al:if e2!=0{goto bk
}
e5=0
bl:if e3!=0{goto bm
}
e6=0
bn:e7=2
mS= *_i32(a,uint32(e5&255<<(uint(e7)%32))+uint32(_consts[112]))
mT= *_i32(a,uint32(e6&255<<(uint(e7)%32))+uint32(_consts[112]))
cy=e+mS*140+mT*28+14186
goto am
bk:mQ=int32(*_u8(a,uint32(e2)+2))
e5=mQ
goto bl
bm:mR=int32(*_u8(a,uint32(e3)+2))
e6=mR
goto bn
ao:fa=W+(32768-W)>>(uint(e9)%32)
goto ap
ar:fh=Z+(32768-Z)>>(uint(fg)%32)
goto as
au:fm=ab+(32768-ab)>>(uint(fl)%32)
goto av
ax:fs=ae+(32768-ae)>>(uint(fr)%32)
goto ay
az:nd= *_i32(a,uint32(E)+1360)
ne= *_i32(a,uint32(E)+1356)
nf=int32(*_u8(a,uint32(nd+(cF<<2+24791040+ne<<1))))
cG=base.B2i32(nf==0)
goto aA
aC:fA=ag+(32768-ag)>>(uint(fz)%32)
goto aD
aF:fG=ai+(32768-ai)>>(uint(fF)%32)
goto aG
aH:aj=e+cL*34
fJ=4
fK=int32(*_u16(a,uint32(aj)+uint32(_consts[113])))
fL=int32(uint32(fK)>>(uint(fJ)%32))+5
ak=aj+20968
cO=0
bo:al=int32(*_u16(a,uint32(ak)))
if cO<int32(uint32(fD&240)>>(uint(fJ)%32)){goto bp
}
fM=al-int32(uint32(al)>>(uint(fL)%32))
bq: *_u16(a,uint32(ak))=uint16(fM)
fN=cO+1
if 15!=fN{ak=ak+2
cO=fN
goto bo
}
nk=int32(*_u16(a,uint32(aj)+uint32(_consts[113])))
nl=nk+base.B2i32(uint32(fK)<32)
*_u16(a,uint32(aj)+uint32(_consts[113]))=uint16(nl)
goto aI
bp:fM=al+(32768-al)>>(uint(fL)%32)
goto bq
aK:fS=ao+(32768-ao)>>(uint(fR)%32)
goto aL
aN:fY=ar+(32768-ar)>>(uint(fX)%32)
goto aO
aP:f0=base.B2i32(uint32(F)<=15)
goto aQ
aR:nv=int32(*_u8(a,uint32(f2)+130))
cS=base.B2i32(nv!=0)
goto aS
aT:nw=int32(*_u8(a,uint32(f1)+130))
f4=cS+base.B2i32(nw!=0)
goto aU
aW:ga=av+(32768-av)>>(uint(f9)%32)
goto aX
aZ:gf=ay+(32768-ay)>>(uint(ge)%32)
goto a0
a2:gk=aB+(32768-aB)>>(uint(gj)%32)
goto a3
a5:gq=aE+(32768-aE)>>(uint(gp)%32)
goto a6
h:nR=int32(*_u8(a,uint32(l0)))
if nR&253==0{goto a
}
gE=int32(*_u16(a,uint32(b)+155))
if gE&64!=0{goto a
}
if gE&128==0{goto br
}
aJ=1
bs:if O!=0{goto l
}
gF=0
c5= *_i32(a,uint32(l1)+uint32(_consts[91]))
c6= *_i32(a,uint32(l1)+uint32(_consts[92]))
gG=int32(*_u8(a,uint32(l1)+uint32(_consts[114])))
c7=int32(*_u8(a,uint32(l1)+uint32(_consts[115])))
if gG&c7&1!=0{goto bt
}
if(c7|gG)&255==0{dc=gF
goto E
}
if c7&1!=0{goto bu
}
db=c5
bv:nX=int32(*_u8(a,uint32(db)+155))
if nX&128!=0{dc=gF
goto E
}
gL=0
nY=int32(*_i8(a,uint32(db)+16))
if nY<=gL{goto bw
}
gM=gL
bx:dc=gM
E:gN=dc
by:aK=c+gN*6
gO=4
gP=int32(*_u16(a,uint32(aK)+uint32(_consts[116])))
gQ=int32(uint32(gP)>>(uint(gO)%32))+gO
aL=aK+11888
dd=0
bz:aM=int32(*_u16(a,uint32(aL)))
if dd<aJ{goto bA
}
gR=aM-int32(uint32(aM)>>(uint(gQ)%32))
bB: *_u16(a,uint32(aL))=uint16(gR)
gS=dd+1
if 1!=gS{aL=aL+2
dd=gS
goto bz
}
nZ=int32(*_u16(a,uint32(aK)+uint32(_consts[116])))
n0=nZ+base.B2i32(uint32(gP)<32)
*_u16(a,uint32(aK)+uint32(_consts[116]))=uint16(n0)
if aJ==0{goto a
}
f=int32(*_i8(a,uint32(b)+16))
G=int32(*_u8(a,uint32(b)+17))
n1=int32(*_u8(a,uint32(l0)+1))
if n1!=2{aS=G
goto F
}
gT=int32(*_u8(a,uint32(d)+uint32(_consts[89])))
gU=int32(*_u8(a,uint32(d)+uint32(_consts[90])))
if uint32(gT)<uint32(gU){goto bC
}
gV=gU
bD:if base.B2i32(7<uint32(gV))==0{aS=G
goto F
}
n2= *_i32(a,uint32(l1)+uint32(_consts[88]))
gW=1
H= *_i32(a,uint32(l1)+uint32(_consts[91]))
aN= *_i32(a,uint32(l1)+uint32(_consts[92]))
gX=int32(*_u8(a,uint32(l1)+uint32(_consts[114])))
de=int32(*_u8(a,uint32(l1)+uint32(_consts[115])))
if gX&de&gW!=0{goto bE
}
if(de|gX)&255==0{aO=gW
goto s
}
if de&1!=0{goto bF
}
df=H
bG:n7=int32(*_i8(a,uint32(df)+17))
if 0<n7{goto bH
}
n8=int32(*_u8(a,uint32(df)+16))
aO=base.B2i32(uint32((n8-5)&255)<3)
s:q=aO
i:aP=n2+q*6
n9=int32(*_i8(a,uint32(b)+17))
g6=0
g7=4
g8=int32(*_u16(a,uint32(aP)+uint32(_consts[117])))
g9=int32(uint32(g8)>>(uint(g7)%32))+g7
aQ=aP+11342
dg=g6
bI:aR=int32(*_u16(a,uint32(aQ)))
if dg<base.B2i32(g6<n9){goto bJ
}
ha=aR-int32(uint32(aR)>>(uint(g9)%32))
bK: *_u16(a,uint32(aQ))=uint16(ha)
hb=dg+1
if 1!=hb{aQ=aQ+2
dg=hb
goto bI
}
oa=int32(*_u16(a,uint32(aP)+uint32(_consts[117])))
ob=oa+base.B2i32(uint32(g8)<32)
*_u16(a,uint32(aP)+uint32(_consts[117]))=uint16(ob)
oc=int32(*_u8(a,uint32(b)+17))
aS=oc
F:if 0<base.I32_extend8_s(aS){goto bL
}
o2= *_i32(a,uint32(l1)+uint32(_consts[88]))
o3=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
o4=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
o5=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
o6=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
iA=o3+(o4+(o5+o6))
o7=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
o8=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
o9=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
iB=o7+(o8+o9)
if uint32(iB)<=uint32(iA){goto bM
}
iC=0
bN:if iB==iA{goto bO
}
iD=iC
bP:bb=o2+iD*36
iE=4
iF=int32(*_u16(a,uint32(bb)+uint32(_consts[125])))
iG=int32(uint32(iF)>>(uint(iE)%32))+iE
bc=bb+11372
dy=0
bQ:bd=int32(*_u16(a,uint32(bc)))
if dy<base.B2i32(4<f){goto bR
}
iH=bd-int32(uint32(bd)>>(uint(iG)%32))
bS: *_u16(a,uint32(bc))=uint16(iH)
iI=dy+1
if 1!=iI{bc=bc+2
dy=iI
goto bQ
}
pa=int32(*_u16(a,uint32(bb)+uint32(_consts[125])))
pb=pa+base.B2i32(uint32(iF)<32)
*_u16(a,uint32(bb)+uint32(_consts[125]))=uint16(pb)
if 5<=f{goto bT
}
pj= *_i32(a,uint32(l1)+uint32(_consts[88]))
pk=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
pl=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
iW=pk+pl
pm=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
pn=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
iX=pm+pn
if uint32(iX)<=uint32(iW){goto bU
}
iY=0
bV:if iX==iW{goto bW
}
iZ=iY
bX:bh=pj+iZ*36
i0=base.B2i32(uint32((f-3)&255)<254)
i1=4
i2=int32(*_u16(a,uint32(bh)+uint32(_consts[126])))
i3=int32(uint32(i2)>>(uint(i1)%32))+i1
bi=bh+11384
dA=0
bY:bj=int32(*_u16(a,uint32(bi)))
if dA<i0{goto bZ
}
i4=bj-int32(uint32(bj)>>(uint(i3)%32))
b0: *_u16(a,uint32(bi))=uint16(i4)
i5=dA+1
if 1!=i5{bi=bi+2
dA=i5
goto bY
}
po=int32(*_u16(a,uint32(bh)+uint32(_consts[126])))
pp=po+base.B2i32(uint32(i2)<32)
*_u16(a,uint32(bh)+uint32(_consts[126]))=uint16(pp)
i6= *_i32(a,uint32(l1)+uint32(_consts[88]))
if i0==0{goto b1
}
jc=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
jd=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
if uint32(jd)<=uint32(jc){goto b2
}
je=0
b3:if jd==jc{goto b4
}
jf=je
b5:K=base.B2i32(f!=3)
s=i6+jf*36+11396
m:dB=4
dC=s+dB
jg=int32(*_u16(a,uint32(dC)))
jh=int32(uint32(jg)>>(uint(dB)%32))+dB
bk=s
dD=0
b6:bl=int32(*_u16(a,uint32(bk)))
if dD<K{goto b7
}
ji=bl-int32(uint32(bl)>>(uint(jh)%32))
b8: *_u16(a,uint32(bk))=uint16(ji)
jj=dD+1
if 1!=jj{bk=bk+2
dD=jj
goto b6
}
pq=int32(*_u16(a,uint32(dC)))
pr=pq+base.B2i32(uint32(jg)<32)
*_u16(a,uint32(dC))=uint16(pr)
n:ps= *_i32(a,uint32(l0)+uint32(_consts[95]))
pt=int32(*_u8(a,uint32(ps)+62))
if pt==0{goto b
}
pu=int32(*_u8(a,uint32(b)))
if uint32((pu-10)&255)<249{goto b
}
pv=int32(*_u8(a,uint32(b)+2))
if uint32((pv-17)&255)<252{goto b
}
pw=int32(*_i8(a,uint32(b)+16))
if pw<=0{goto b
}
jk=int32(*_i8(a,uint32(b)+17))
if 0<jk{goto b
}
jl=int32(*_u8(a,uint32(d)+uint32(_consts[127])))
l=c+jl*6
jm=l+9216
if jk==0{goto b9
}
jF=0
jG=4
jH=int32(*_u16(a,uint32(l)+uint32(_consts[128])))
jI=int32(uint32(jH)>>(uint(jG)%32))+jG
bx=jm
dI=jF
ca:by=int32(*_u16(a,uint32(bx)))
if dI<jF{goto cb
}
jJ=by-int32(uint32(by)>>(uint(jI)%32))
cc: *_u16(a,uint32(bx))=uint16(jJ)
jK=dI+1
if 1!=jK{bx=bx+2
dI=jK
goto ca
}
pK=int32(*_u16(a,uint32(l)+uint32(_consts[128])))
pL=pK+base.B2i32(uint32(jH)<32)
*_u16(a,uint32(l)+uint32(_consts[128]))=uint16(pL)
b:pM=int32(*_u8(a,uint32(l0)+451))
if pM==1{goto cd
}
jR=0
ce:jS=int32(*_u8(a,uint32(b)+17))
if jS==0{goto j
}
switch jR-1{case 0:goto cf
case 1:goto cg
default:j3=jS
}
ch:if base.I32_extend8_s(j3)<=0{goto j
}
j4=int32(*_u8(a,uint32(d)+uint32(_consts[89])))
j5=int32(*_u8(a,uint32(d)+uint32(_consts[90])))
if uint32(j4)<uint32(j5){goto ci
}
j6=j5
cj:if base.B2i32(7<uint32(j6))==0{goto o
}
L=0
ck:if L==4{goto o
}
if 2<=uint32(L){goto cl
}
cm:L=L+1
goto ck
a8:gw=aG+(32768-aG)>>(uint(gv)%32)
goto a9
cn:nP= *_i32(a,uint32(l1+11376+base.I32_extend8_s(c0)<<5))
*_i32(a,uint32(g)+12)=nP
gA=b+8
gB=g+12
gC= -1
c1=int32(*_u16(a,uint32(gA)))
c2=int32(*_u16(a,uint32(gB)))
nQ=base.B2i32(c1==c2)
if c1==c2{goto co
}
gD=2
cp:c3=int32(*_u16(a,uint32(gA)+2))
c4=int32(*_u16(a,uint32(gB)+2))
Fn27578(m,c+12198,gD|base.B2i32(c3!=c4),4)
a=m.M
if nQ==0{goto cq
}
cr:if c3!=c4{goto cs
}
ct:goto h
r:goto cn
D:c0=aI<<2+aH-13
goto r
cu:c0=p+20
goto r
bb:nO=int32(*_u8(a,uint32(p)+uint32(_consts[129])))
if nO==aI&255{goto cu
}
goto bc
co:gD=0
goto cp
cq:Fn27622(m,base.I32_extend16_s(c1-c2),c+12208,gC)
a=m.M
goto cr
cs:Fn27622(m,base.I32_extend16_s(c3-c4),c+12346,gC)
a=m.M
goto ct
a:m.G0=g+16
return
br:nS=int32(*_i8(a,uint32(b)+16))
aJ=base.B2i32(0<nS)
goto bs
l:if aJ==0{goto a
}
qJ=int32(*_u8(a,uint32(l0)+453))
if qJ!=4{goto f
}
qK= *_i32(a,uint32(l1)+uint32(_consts[86]))
v= *_i32(a,uint32(qK))
qL=int32(*_u8(a,uint32(v)+155))
if qL&64!=0{goto f
}
qM=int32(*_u8(a,uint32(v)+24))
if qM==2{goto f
}
kZ=int32(*_u8(a,uint32(v)+2))
if base.B2i32(kZ!=23)&base.B2i32(kZ!=15)!=0{goto G
}
k0=int32(*_u8(a,uint32(v)))
k1=int32(*_u8(a,uint32(k0)+uint32(_consts[130])))
k2=int32(*_u8(a,uint32(k0)+uint32(_consts[131])))
if uint32(k1)<uint32(k2){goto cv
}
k3=k2
cw:if uint32(k3)<2{goto G
}
qN=int32(*_i8(a,uint32(v)+17))
if 0<qN{goto cx
}
k4=1
cy:qO= *_i32(a,uint32(l1)+uint32(_consts[132]))
dY=k4
dZ=v+16
cz:if dY==0{goto f
}
d0=1
qP=int32(*_i8(a,uint32(dZ)))
qQ=int32(*_u8(a,uint32(qO+qP*36)+32))
if qQ!=d0{dY=dY-d0
dZ=dZ+d0
goto cz
}
G:qR= *_i32(a,uint32(l0)+uint32(_consts[95]))
qS=int32(*_u8(a,uint32(qR)+64))
k=0
cA:if k==2{goto f
}
if k!=0{goto cB
}
k5=1
cC:if k5==0{goto f
}
d1= *_i32(a,uint32(l1)+uint32(_consts[86]))
k6= *_i32(a,uint32(d1))
qT=int32(*_i8(a,uint32(k6)+17))
d2=3
k7=int32(*_i8(a,uint32(k6)+16))
qU=int32(*_u8(a,uint32(l1)+uint32(_consts[114])))
if qU==1{goto cD
}
bY=d2
cE:if 0<qT{goto cF
}
k8=0
cG:qX=int32(*_u8(a,uint32(l1)+uint32(_consts[115])))
if qX==1{goto cH
}
bZ=d2
cI:d3=k8|k<<(uint(d2)%32)&8
if bY==bZ{goto H
}
if bY==3{goto cJ
}
if bZ==3{goto H
}
d4=d3|3
I:q1= *_i32(a,uint32(l1)+uint32(_consts[88]))
b0=q1+d4<<3
if k!=0{goto cK
}
k9=20
cL:q2=int32(*_i8(a,uint32(b+k9)))
la=int32(*_u16(a,uint32(b0)+uint32(_consts[133])))
lb=4
lc=int32(uint32(la)>>(uint(lb)%32))+lb
b1=b0+14058
d5=0
cM:b2=int32(*_u16(a,uint32(b1)))
if d5<q2{goto cN
}
ld=b2-int32(uint32(b2)>>(uint(lc)%32))
cO: *_u16(a,uint32(b1))=uint16(ld)
le=d5+1
if 2!=le{b1=b1+2
d5=le
goto cM
}
q3=int32(*_u16(a,uint32(b0)+uint32(_consts[133])))
q4=q3+base.B2i32(uint32(la)<32)
*_u16(a,uint32(b0)+uint32(_consts[133]))=uint16(q4)
k=k+1
goto cA
bt:c8=0
nT=int32(*_u8(a,uint32(c6)+155))
if nT&128==c8{goto cP
}
c9=c8
cQ:nV=int32(*_u8(a,uint32(c5)+155))
if nV&128==0{goto cR
}
da=c8
cS:gH=1
gI=(da|c9)&gH
if c9&gH!=0{goto cT
}
gJ=gI
cU:if da!=0{goto cV
}
gK=gI
cW:gN=gK
goto by
cP:nU=int32(*_i8(a,uint32(c6)+16))
c9=base.B2i32(nU<=0)
goto cQ
cR:nW=int32(*_i8(a,uint32(c5)+16))
da=base.B2i32(nW<=0)
goto cS
cT:gJ=3
goto cU
cV:gK=gJ
goto cW
bu:db=c6
goto bv
bw:gM=2
goto bx
bA:gR=aM+(32768-aM)>>(uint(gQ)%32)
goto bB
bC:gV=gT
goto bD
bE:gY=int32(*_i8(a,uint32(H)+17))
n3=int32(*_i8(a,uint32(aN)+17))
if n3<=0{goto cX
}
if 0<gY{goto cY
}
g4=3
g5=int32(*_i8(a,uint32(H)+16))
if uint32((g5-5)&255)<uint32(g4){aO=g4
goto s
}
n6=int32(*_u8(a,uint32(H)+155))
q=int32(uint32(n6)>>7)|base.B2i32(0<g5)^3
goto i
cX:gZ=int32(*_i8(a,uint32(aN)+16))
g0=gZ-5
if gY<=0{goto cZ
}
g3=3
if uint32(g0&255)<uint32(g3){aO=g3
goto s
}
n5=int32(*_u8(a,uint32(aN)+155))
q=int32(uint32(n5)>>7)|base.B2i32(0<gZ)^3
goto i
cZ:g1=255
g2=3
n4=int32(*_u8(a,uint32(H)+16))
q=base.B2i32(uint32(g0&g1)<uint32(g2))^base.B2i32(uint32((n4-5)&g1)<uint32(g2))
goto i
cY:q=4
goto i
bF:df=aN
goto bG
bH:q=3
goto i
bJ:ha=aR+(32768-aR)>>(uint(g9)%32)
goto bK
bL:od=int32(*_i8(a,uint32(b)+16))
h= *_i32(a,uint32(l1)+uint32(_consts[91]))
i= *_i32(a,uint32(l1)+uint32(_consts[92]))
hc=int32(*_u8(a,uint32(l1)+uint32(_consts[114])))
dh=int32(*_u8(a,uint32(l1)+uint32(_consts[115])))
if hc&dh&1!=0{goto c0
}
dn=2
if(dh|hc)&255==0{j=dn
goto e
}
if dh&1!=0{goto c1
}
J=h
c2:om=int32(*_u8(a,uint32(J)+155))
if om&128==0{goto c3
}
c4:oo=int32(*_i8(a,uint32(J)+17))
if oo<=0{j=dn
goto e
}
op=Fn27150(m,J)
a=m.M
j=op<<2
e:r=j
k:oq= *_i32(a,uint32(l1)+uint32(_consts[88]))
aU=oq+r*6
hu=base.B2i32(uint32(aS&255)<5)^base.B2i32(4<od)
hv=0
hw=4
hx=int32(*_u16(a,uint32(aU)+uint32(_consts[134])))
hy=int32(uint32(hx)>>(uint(hw)%32))+hw
aV=aU+11480
do=hv
c5:aW=int32(*_u16(a,uint32(aV)))
if do<base.B2i32(hu==hv){goto c6
}
hz=aW-int32(uint32(aW)>>(uint(hy)%32))
c7: *_u16(a,uint32(aV))=uint16(hz)
hA=do+1
if 1!=hA{aV=aV+2
do=hA
goto c5
}
or=int32(*_u16(a,uint32(aU)+uint32(_consts[134])))
os=or+base.B2i32(uint32(hx)<32)
*_u16(a,uint32(aU)+uint32(_consts[134]))=uint16(os)
if hu!=0{goto c8
}
oK=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
oL=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
hY=oK+oL
oM=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
oN=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
hZ=oM+oN
if uint32(hZ)<=uint32(hY){goto c9
}
h0=0
da:if hZ==hY{goto db
}
h1=h0
dc:oO= *_i32(a,uint32(l1)+uint32(_consts[88]))
a3=oO+h1*18
h2=base.B2i32(uint32((f-3)&255)<2)
h3=4
h4=int32(*_u16(a,uint32(a3)+uint32(_consts[135])))
h5=int32(uint32(h4)>>(uint(h3)%32))+h3
a4=a3+11564
dr=0
dd:a5=int32(*_u16(a,uint32(a4)))
if dr<h2{goto de
}
h6=a5-int32(uint32(a5)>>(uint(h5)%32))
df: *_u16(a,uint32(a4))=uint16(h6)
h7=dr+1
if 1!=h7{a4=a4+2
dr=h7
goto dd
}
oP=int32(*_u16(a,uint32(a3)+uint32(_consts[135])))
oQ=oP+base.B2i32(uint32(h4)<32)
*_u16(a,uint32(a3)+uint32(_consts[135]))=uint16(oQ)
if h2==0{goto dg
}
id=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
ie=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
if uint32(ie)<=uint32(id){goto dh
}
ig=0
di:if ie==id{goto dj
}
ih=ig
dk:oS= *_i32(a,uint32(l1)+uint32(_consts[88]))
ii=base.B2i32(f==4)
ds=oS+ih*18+11576
dl:dt=4
du=ds+dt
ij=int32(*_u16(a,uint32(du)))
ik=int32(uint32(ij)>>(uint(dt)%32))+dt
a6=ds
dv=0
dm:a7=int32(*_u16(a,uint32(a6)))
if dv<ii{goto dn
}
il=a7-int32(uint32(a7)>>(uint(ik)%32))
do: *_u16(a,uint32(a6))=uint16(il)
im=dv+1
if 1!=im{a6=a6+2
dv=im
goto dm
}
oT=int32(*_u16(a,uint32(du)))
oU=oT+base.B2i32(uint32(ij)<32)
*_u16(a,uint32(du))=uint16(oU)
oV=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
oW=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
in=oV+oW
io=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
if uint32(io)<=uint32(in){goto dp
}
ip=0
dq:if io==in{goto dr
}
iq=ip
ds:oX= *_i32(a,uint32(l1)+uint32(_consts[88]))
a8=oX+iq*12
dw=G&255
oY=base.B2i32(dw==7)
ir=4
is=int32(*_u16(a,uint32(a8)+uint32(_consts[136])))
it=int32(uint32(is)>>(uint(ir)%32))+ir
a9=a8+11618
dx=0
dt:ba=int32(*_u16(a,uint32(a9)))
if dx<oY{goto du
}
iu=ba-int32(uint32(ba)>>(uint(it)%32))
dv: *_u16(a,uint32(a9))=uint16(iu)
iv=dx+1
if 1!=iv{a9=a9+2
dx=iv
goto dt
}
oZ=int32(*_u16(a,uint32(a8)+uint32(_consts[136])))
o0=oZ+base.B2i32(uint32(is)<32)
*_u16(a,uint32(a8)+uint32(_consts[136]))=uint16(o0)
if dw==7{goto n
}
iw=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
ix=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
if uint32(ix)<=uint32(iw){goto dw
}
iy=0
dx:if ix==iw{goto dy
}
iz=iy
dz:o1= *_i32(a,uint32(l1)+uint32(_consts[88]))
K=base.B2i32(dw==6)
s=o1+iz*12+11624
goto m
J:r=2
goto k
c0:di=0
oe=int32(*_u8(a,uint32(i)+155))
if oe&128==di{goto dA
}
aT=di
dB:og=int32(*_u8(a,uint32(h)+155))
if og&128==0{goto dC
}
he=di
dD:if(aT|he)&1!=0{goto dE
}
dk=int32(*_u8(a,uint32(h)+16))
dl=int32(*_u8(a,uint32(i)+16))
hg=int32(*_i8(a,uint32(h)+17))
dm=int32(*_i8(a,uint32(i)+17))
if 0<dm{goto K
}
if 0<hg{goto K
}
hh=3
hi=255
if base.B2i32(uint32((dl-5)&hi)<uint32(hh))^base.B2i32(uint32((dk-8)&hi)<253)!=0{goto dF
}
hj=1
dG:r=hj
goto k
dA:of=int32(*_i8(a,uint32(i)+16))
aT=base.B2i32(of<=0)
goto dB
dC:oh=int32(*_i8(a,uint32(h)+16))
hd=base.B2i32(oh<=0)
if aT&hd!=0{goto J
}
he=hd
goto dD
dE:if aT!=0{goto dH
}
dj=i
dI:oi=int32(*_i8(a,uint32(dj)+17))
if oi<=0{goto J
}
oj=Fn27150(m,dj)
a=m.M
hf=1
r=oj<<(uint(hf)%32)|hf
goto k
dH:dj=h
goto dI
K:I=0
ok=base.B2i32(dm<=I)
if base.B2i32(ok==I)&base.B2i32(I<hg)==I{goto dJ
}
ho=0
hp=Fn27150(m,i)
a=m.M
hq=Fn27150(m,h)
a=m.M
if hp|hq==ho{j=ho
goto e
}
hr=2
if hp==0{j=hr
goto e
}
if hq==0{j=hr
goto e
}
hs=5
if base.B2i32(dl==hs)^base.B2i32(dk!=hs)!=0{goto dK
}
ht=3
dL:r=ht
goto k
dF:hj=hh
goto dG
dJ:if dm<=I{goto dM
}
hk=i
dN:ol=Fn27150(m,hk)
a=m.M
if ol==0{j=1
goto e
}
hl=3
hm=255
if base.B2i32(uint32((dl-5)&hm)<uint32(hl))^base.B2i32(uint32((dk-8)&hm)<253)!=0{goto dO
}
hn=hl
dP:r=hn
goto k
dM:hk=h
goto dN
dO:hn=4
goto dP
dK:ht=4
goto dL
c1:J=i
goto c2
c3:on=int32(*_i8(a,uint32(J)+16))
if on<=0{j=dn
goto e
}
goto c4
c6:hz=aW+(32768-aW)>>(uint(hy)%32)
goto c7
c8:ot=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
ou=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
ov=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
ow=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
hB=ot+(ou+(ov+ow))
ox=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
oy=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
oz=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
hC=ox+(oy+oz)
if uint32(hC)<=uint32(hB){goto dQ
}
hD=0
dR:if hC==hB{goto dS
}
hE=hD
dT:oA= *_i32(a,uint32(l1)+uint32(_consts[88]))
aX=oA+hE*18
oB=base.B2i32(f==5)
hF=4
hG=int32(*_u16(a,uint32(aX)+uint32(_consts[137])))
hH=int32(uint32(hG)>>(uint(hF)%32))+hF
aY=aX+11510
dp=0
dU:aZ=int32(*_u16(a,uint32(aY)))
if dp<oB{goto dV
}
hI=aZ-int32(uint32(aZ)>>(uint(hH)%32))
dW: *_u16(a,uint32(aY))=uint16(hI)
hJ=dp+1
if 1!=hJ{aY=aY+2
dp=hJ
goto dU
}
oC=int32(*_u16(a,uint32(aX)+uint32(_consts[137])))
oD=oC+base.B2i32(uint32(hG)<32)
*_u16(a,uint32(aX)+uint32(_consts[137]))=uint16(oD)
if f==5{goto n
}
oE=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
oF=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
hK=oE+oF
hL=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
if uint32(hK)<=uint32(hL){goto dX
}
hM=0
dY:if hL==hK{goto dZ
}
hN=hM
d0:oG= *_i32(a,uint32(l1)+uint32(_consts[88]))
a0=oG+hN*18
hO=(G-3)&255
hP=4
hQ=int32(*_u16(a,uint32(a0)+uint32(_consts[138])))
hR=int32(uint32(hQ)>>(uint(hP)%32))+hP
a1=a0+11516
dq=0
d1:a2=int32(*_u16(a,uint32(a1)))
if dq<base.B2i32(uint32(hO)<2){goto d2
}
hS=a2-int32(uint32(a2)>>(uint(hR)%32))
d3: *_u16(a,uint32(a1))=uint16(hS)
hT=dq+1
if 1!=hT{a1=a1+2
dq=hT
goto d1
}
oH=int32(*_u16(a,uint32(a0)+uint32(_consts[138])))
oI=oH+base.B2i32(uint32(hQ)<32)
*_u16(a,uint32(a0)+uint32(_consts[138]))=uint16(oI)
if 1<uint32(hO){goto n
}
hU=int32(*_u8(a,uint32(l1)+uint32(_consts[119])))
hV=int32(*_u8(a,uint32(l1)+uint32(_consts[118])))
if uint32(hV)<=uint32(hU){goto d4
}
hW=0
d5:if hV==hU{goto d6
}
hX=hW
d7:oJ= *_i32(a,uint32(l1)+uint32(_consts[88]))
K=base.B2i32(G&255==4)
s=oJ+hX*18+11522
goto m
dQ:hD=2
goto dR
dS:hE=1
goto dT
dV:hI=aZ+(32768-aZ)>>(uint(hH)%32)
goto dW
dX:hM=2
goto dY
dZ:hN=1
goto d0
d2:hS=a2+(32768-a2)>>(uint(hR)%32)
goto d3
d4:hW=2
goto d5
d6:hX=1
goto d7
c9:h0=2
goto da
db:h1=1
goto dc
de:h6=a5+(32768-a5)>>(uint(h5)%32)
goto df
dg:h8=2
h9=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
ia=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
if uint32(ia)<=uint32(h9){goto d8
}
ib=0
d9:if ia==h9{goto ea
}
ic=ib
eb:oR= *_i32(a,uint32(l1)+uint32(_consts[88]))
ii=base.B2i32(f==h8)
ds=oR+ic*18+11570
goto dl
d8:ib=h8
goto d9
ea:ic=1
goto eb
dh:ig=2
goto di
dj:ih=1
goto dk
dn:il=a7+(32768-a7)>>(uint(ik)%32)
goto do
dp:ip=2
goto dq
dr:iq=1
goto ds
du:iu=ba+(32768-ba)>>(uint(it)%32)
goto dv
dw:iy=2
goto dx
dy:iz=1
goto dz
bM:iC=2
goto bN
bO:iD=1
goto bP
bR:iH=bd+(32768-bd)>>(uint(iG)%32)
goto bS
bT:pc= *_i32(a,uint32(l1)+uint32(_consts[88]))
pd=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
pe=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
iJ=pd+pe
iK=int32(*_u8(a,uint32(l1)+uint32(_consts[122])))
if uint32(iK)<=uint32(iJ){goto ec
}
iL=0
ed:if iK==iJ{goto ee
}
iM=iL
ef:be=pc+iM*36
pf=base.B2i32(f==7)
iN=4
iO=int32(*_u16(a,uint32(be)+uint32(_consts[139])))
iP=int32(uint32(iO)>>(uint(iN)%32))+iN
bf=be+11378
dz=0
eg:bg=int32(*_u16(a,uint32(bf)))
if dz<pf{goto eh
}
iQ=bg-int32(uint32(bg)>>(uint(iP)%32))
ei: *_u16(a,uint32(bf))=uint16(iQ)
iR=dz+1
if 1!=iR{bf=bf+2
dz=iR
goto eg
}
pg=int32(*_u16(a,uint32(be)+uint32(_consts[139])))
ph=pg+base.B2i32(uint32(iO)<32)
*_u16(a,uint32(be)+uint32(_consts[139]))=uint16(ph)
if f==7{goto n
}
pi= *_i32(a,uint32(l1)+uint32(_consts[88]))
iS=int32(*_u8(a,uint32(l1)+uint32(_consts[124])))
iT=int32(*_u8(a,uint32(l1)+uint32(_consts[123])))
if uint32(iT)<=uint32(iS){goto ej
}
iU=0
ek:if iT==iS{goto el
}
iV=iU
em:K=base.B2i32(f==6)
s=pi+iV*36+11402
goto m
ec:iL=2
goto ed
ee:iM=1
goto ef
eh:iQ=bg+(32768-bg)>>(uint(iP)%32)
goto ei
ej:iU=2
goto ek
el:iV=1
goto em
bU:iY=2
goto bV
bW:iZ=1
goto bX
bZ:i4=bj+(32768-bj)>>(uint(i3)%32)
goto b0
b1:i7=1
i8=int32(*_u8(a,uint32(l1)+uint32(_consts[121])))
i9=int32(*_u8(a,uint32(l1)+uint32(_consts[120])))
if uint32(i9)<=uint32(i8){goto en
}
ja=0
eo:if i9==i8{goto ep
}
jb=ja
eq:K=base.B2i32(f!=i7)
s=i6+jb*36+11390
goto m
en:ja=2
goto eo
ep:jb=i7
goto eq
b2:je=2
goto b3
b4:jf=1
goto b5
b7:ji=bl+(32768-bl)>>(uint(jh)%32)
goto b8
b9:jn=4
jo=int32(*_u16(a,uint32(l)+uint32(_consts[128])))
jp=int32(uint32(jo)>>(uint(jn)%32))+jn
bm=jm
dE=0
er:bn=int32(*_u16(a,uint32(bm)))
if dE<1{goto es
}
jq=bn-int32(uint32(bn)>>(uint(jp)%32))
et: *_u16(a,uint32(bm))=uint16(jq)
jr=dE+1
if 1!=jr{bm=bm+2
dE=jr
goto er
}
px=int32(*_u16(a,uint32(l)+uint32(_consts[128])))
py=px+base.B2i32(uint32(jo)<32)
*_u16(a,uint32(l)+uint32(_consts[128]))=uint16(py)
bo=c+jl*10
pz=int32(*_i8(a,uint32(b)+64))
js=int32(*_u16(a,uint32(bo)+uint32(_consts[140])))
jt=int32(uint32(js)>>4)+5
bp=bo+9372
dF=0
eu:bq=int32(*_u16(a,uint32(bp)))
if dF<pz{goto ev
}
ju=bq-int32(uint32(bq)>>(uint(jt)%32))
ew: *_u16(a,uint32(bp))=uint16(ju)
jv=dF+1
if 3!=jv{bp=bp+2
dF=jv
goto eu
}
pA=int32(*_u16(a,uint32(bo)+uint32(_consts[140])))
pB=pA+base.B2i32(uint32(js)<32)
*_u16(a,uint32(bo)+uint32(_consts[140]))=uint16(pB)
pC= *_i32(a,uint32(d<<4)+uint32(_consts[141]))
if pC<=0{goto b
}
br=c+d*6
pD=int32(*_u16(a,uint32(b)+155))
jw=4
jx=int32(*_u16(a,uint32(br)+uint32(_consts[142])))
jy=int32(uint32(jx)>>(uint(jw)%32))+jw
bs=br+9240
dG=0
ex:bt=int32(*_u16(a,uint32(bs)))
if dG<int32(uint32(pD)>>10)&1{goto ey
}
jz=bt-int32(uint32(bt)>>(uint(jy)%32))
ez: *_u16(a,uint32(bs))=uint16(jz)
jA=dG+1
if 1!=jA{bs=bs+2
dG=jA
goto ex
}
pE=int32(*_u16(a,uint32(br)+uint32(_consts[142])))
pF=pE+base.B2i32(uint32(jx)<32)
*_u16(a,uint32(br)+uint32(_consts[142]))=uint16(pF)
pG=int32(*_u8(a,uint32(b)+156))
if pG&4==0{goto b
}
bu=c+d*34
pH=int32(*_i8(a,uint32(b)+65))
jB=int32(*_u16(a,uint32(bu)+uint32(_consts[143])))
jC=int32(uint32(jB)>>4)+5
bv=bu+8468
dH=0
eA:bw=int32(*_u16(a,uint32(bv)))
if dH<pH{goto eB
}
jD=bw-int32(uint32(bw)>>(uint(jC)%32))
eC: *_u16(a,uint32(bv))=uint16(jD)
jE=dH+1
if 15!=jE{bv=bv+2
dH=jE
goto eA
}
pI=int32(*_u16(a,uint32(bu)+uint32(_consts[143])))
pJ=pI+base.B2i32(uint32(jB)<32)
*_u16(a,uint32(bu)+uint32(_consts[143]))=uint16(pJ)
goto b
es:jq=bn+(32768-bn)>>(uint(jp)%32)
goto et
ev:ju=bq+(32768-bq)>>(uint(jt)%32)
goto ew
ey:jz=bt+(32768-bt)>>(uint(jy)%32)
goto ez
eB:jD=bw+(32768-bw)>>(uint(jC)%32)
goto eC
cb:jJ=by+(32768-by)>>(uint(jI)%32)
goto cc
cd:pN= *_i32(a,uint32(l1)+uint32(_consts[132]))
pO=int32(*_u8(a,uint32(l0)+445))
t=0
pP=int32(*_u8(a,uint32(b)+26))
if pP==t{u=t
goto g
}
dJ=int32(*_u8(a,uint32(b)))
jL= *_i32(a,uint32(l1)+uint32(_consts[144]))
if jL!=0{goto t
}
pQ=int32(*_i8(a,uint32(b)+16))
pR=int32(*_u8(a,uint32(pN+pQ*36)+32))
if uint32(pR)<2{goto t
}
jM=int32(*_u8(a,uint32(b)+2))
if base.B2i32(jM!=15)&base.B2i32(jM!=23)!=0{goto t
}
jN=int32(*_u8(a,uint32(dJ)+uint32(_consts[89])))
jO=int32(*_u8(a,uint32(dJ)+uint32(_consts[90])))
if uint32(jN)<uint32(jO){goto eD
}
jP=jO
eE:if 7<uint32(jP){u=t
goto g
}
t:pS=Fn29381(m,dJ)
a=m.M
if pS==0{u=t
goto g
}
pT=int32(*_u8(a,uint32(b)+2))
if uint32((pT-25)&255)<244{u=t
goto g
}
pU=int32(*_i8(a,uint32(b)+17))
if 0<=pU{u=t
goto g
}
if jL!=0{goto p
}
if pO==0{goto p
}
pV=int32(*_u8(a,uint32(b)+25))
if pV==0{goto p
}
pW= *_i32(a,uint32(l1)+uint32(_consts[145]))
pX=Fn26782(m,pW)
a=m.M
if pX!=0{goto p
}
jQ=2
eF:jR=jQ
goto ce
g:jQ=u
goto eF
eD:jP=jN
goto eE
p:u=1
goto g
j:qE=int32(*_u8(a,uint32(b)+75))
if qE!=2{goto l
}
kS=Fn29381(m,d)
a=m.M
switch int32(2){case 0,1,3:kT=kS
goto eG
case 2:goto eH
default:}
eI:kT=0
eG:kU=kT
eJ:if kU==0{goto l
}
bV=c+d*34
qG=int32(*_i8(a,uint32(b)+72))
kV=int32(*_u16(a,uint32(bV)+uint32(_consts[143])))
kW=int32(uint32(kV)>>4)+5
bW=bV+8468
dX=0
eK:bX=int32(*_u16(a,uint32(bW)))
if dX<qG{goto eL
}
kX=bX-int32(uint32(bX)>>(uint(kW)%32))
eM: *_u16(a,uint32(bW))=uint16(kX)
kY=dX+1
if 15!=kY{bW=bW+2
dX=kY
goto eK
}
qH=int32(*_u16(a,uint32(bV)+uint32(_consts[143])))
qI=qH+base.B2i32(uint32(kV)<32)
*_u16(a,uint32(bV)+uint32(_consts[143]))=uint16(qI)
goto l
L:p4=int32(*_u8(a,uint32(b)+17))
j3=p4
goto ch
cf:bC=c+d*6
p1=int32(*_u8(a,uint32(b)+24))
jY=4
jZ=int32(*_u16(a,uint32(bC)+uint32(_consts[146])))
j0=int32(uint32(jZ)>>(uint(jY)%32))+jY
bD=bC+9588
dL=0
eN:bE=int32(*_u16(a,uint32(bD)))
if dL<base.B2i32(p1==1){goto eO
}
j1=bE-int32(uint32(bE)>>(uint(j0)%32))
eP: *_u16(a,uint32(bD))=uint16(j1)
j2=dL+1
if 1!=j2{bD=bD+2
dL=j2
goto eN
}
p2=int32(*_u16(a,uint32(bC)+uint32(_consts[146])))
p3=p2+base.B2i32(uint32(jZ)<32)
*_u16(a,uint32(bC)+uint32(_consts[146]))=uint16(p3)
goto L
cg:bz=c+d<<3
pY=int32(*_i8(a,uint32(b)+24))
jT=int32(*_u16(a,uint32(bz)+uint32(_consts[147])))
jU=4
jV=int32(uint32(jT)>>(uint(jU)%32))+jU
bA=bz+9412
dK=0
eQ:bB=int32(*_u16(a,uint32(bA)))
if dK<pY{goto eR
}
jW=bB-int32(uint32(bB)>>(uint(jV)%32))
eS: *_u16(a,uint32(bA))=uint16(jW)
jX=dK+1
if 2!=jX{bA=bA+2
dK=jX
goto eQ
}
pZ=int32(*_u16(a,uint32(bz)+uint32(_consts[147])))
p0=pZ+base.B2i32(uint32(jT)<32)
*_u16(a,uint32(bz)+uint32(_consts[147]))=uint16(p0)
goto L
eR:jW=bB+(32768-bB)>>(uint(jV)%32)
goto eS
eO:j1=bE+(32768-bE)>>(uint(j0)%32)
goto eP
o:kk=int32(*_u16(a,uint32(b)+155))
if kk&256==0{goto eT
}
kK=Fn29381(m,d)
a=m.M
switch int32(2){case 0,1,3:kL=kK
goto eU
case 2:goto eV
default:}
eW:kL=0
eU:kM=kL
eX:if kM==0{goto j
}
bS=c+d*6
qB=int32(*_u8(a,uint32(b)+75))
kN=4
kO=int32(*_u16(a,uint32(bS)+uint32(_consts[148])))
kP=int32(uint32(kO)>>(uint(kN)%32))+kN
bT=bS+8336
dW=0
eY:bU=int32(*_u16(a,uint32(bT)))
if dW<base.I32_extend8_s(qB-2){goto eZ
}
kQ=bU-int32(uint32(bU)>>(uint(kP)%32))
e0: *_u16(a,uint32(bT))=uint16(kQ)
kR=dW+1
if 1!=kR{bT=bT+2
dW=kR
goto eY
}
qC=int32(*_u16(a,uint32(bS)+uint32(_consts[148])))
qD=qC+base.B2i32(uint32(kO)<32)
*_u16(a,uint32(bS)+uint32(_consts[148]))=uint16(qD)
goto j
ci:j6=j4
goto cj
e1:p6= *_i32(a,uint32(l0)+uint32(_consts[95]))
p7=int32(*_u8(a,uint32(p6)+63))
if p7==0{goto o
}
bF= *_i32(a,uint32(l1)+uint32(_consts[91]))
dM=0
bG= *_i32(a,uint32(l1)+uint32(_consts[92]))
if bG==dM{dN=dM
goto M
}
p8=int32(*_i8(a,uint32(bG)+17))
if 0<p8{goto e2
}
qa=int32(*_u8(a,uint32(bG)+16))
if qa==7{goto e3
}
ka=0
e4:dN=ka
M:if bF==0{dO=dM
goto N
}
qb=int32(*_i8(a,uint32(bF)+17))
if 0<qb{goto e5
}
qd=int32(*_u8(a,uint32(bF)+16))
if qd==7{goto e6
}
kb=0
e7:dO=kb
N:kc=5
kd=dO+dN
if uint32(kc)<=uint32(kd){goto e8
}
ke=kd
e9:bH=c+ke*6
qe=int32(*_u8(a,uint32(b)+156))
kf=4
kg=int32(*_u16(a,uint32(bH)+uint32(_consts[149])))
kh=int32(uint32(kg)>>(uint(kf)%32))+kf
bI=bH+11816
dP=0
fa:bJ=int32(*_u16(a,uint32(bI)))
if dP<qe&1{goto fb
}
ki=bJ-int32(uint32(bJ)>>(uint(kh)%32))
fc: *_u16(a,uint32(bI))=uint16(ki)
kj=dP+1
if 1!=kj{bI=bI+2
dP=kj
goto fa
}
qf=int32(*_u16(a,uint32(bH)+uint32(_consts[149])))
qg=qf+base.B2i32(uint32(kg)<32)
*_u16(a,uint32(bH)+uint32(_consts[149]))=uint16(qg)
goto o
cl:j7=Fn29381(m,d)
a=m.M
switch L{case 0,1,3:j8=j7
goto fd
case 2:goto fe
default:}
ff:j8=0
fd:j9=j8
fg:if j9!=0{goto e1
}
goto cm
fe:if j7==0{goto ff
}
p5= *_i32(a,uint32(d<<4)+uint32(_consts[141]))
j9=base.B2i32(0<p5)
goto fg
e2:p9=int32(*_u8(a,uint32(bG)+156))
dN=p9&1
goto M
e3:ka=3
goto e4
e5:qc=int32(*_u8(a,uint32(bF)+156))
dO=qc&1
goto N
e6:kb=3
goto e7
e8:ke=kc
goto e9
fb:ki=bJ+(32768-bJ)>>(uint(kh)%32)
goto fc
eT:qh= *_i32(a,uint32(l1)+uint32(_consts[86]))
kl= *_i32(a,uint32(qh))
km=int32(*_i8(a,uint32(kl)+16))
kn=0
if 7<uint32((km-1)&255){bK=kn
goto O
}
ko= *_i32(a,uint32(l0+km<<2+216))
if ko== -1{bK=kn
goto O
}
qi= *_i32(a,uint32(l0+ko<<2+396))
bK=qi
O:kp=int32(*_i8(a,uint32(kl)+17))
kq=0
if 7<uint32((kp-1)&255){bL=kq
goto P
}
kr= *_i32(a,uint32(l0+kp<<2+216))
if kr== -1{bL=kq
goto P
}
qj= *_i32(a,uint32(l0+kr<<2+396))
bL=qj
P:qk= *_i32(a,uint32(l0)+216)
if bK!=0{goto fh
}
ks=0
fi:kt= *_i32(a,uint32(qk)+4)
qm= *_i32(a,uint32(l0)+uint32(_consts[95]))
bM=qm+40
if bL!=0{goto fj
}
ku=0
fk:qo= *_i32(a,uint32(bM))
if qo==0{goto fl
}
kv=ku-kt
kw=1
qp= *_i32(a,uint32(bM)+4)
kx=kw<<(uint(qp)%32)
dQ=kv&(kx-kw)-kx&kv
fm:qq= *_i32(a,uint32(bM))
if qq==0{goto fn
}
ky=kt-ks
kz=1
qr= *_i32(a,uint32(bM)+4)
kA=kz<<(uint(qr)%32)
dR=ky&(kA-kz)-kA&ky
fo:bN= *_i32(a,uint32(l1)+uint32(_consts[91]))
dS=0
bO= *_i32(a,uint32(l1)+uint32(_consts[92]))
if bO==dS{dT=dS
goto Q
}
qs=int32(*_i8(a,uint32(bO)+17))
if 0<qs{goto fp
}
qu=int32(*_u8(a,uint32(bO)+16))
dT=base.B2i32(qu==7)
Q:if bN==0{dU=dS
goto R
}
qv=int32(*_i8(a,uint32(bN)+17))
if 0<qv{goto fq
}
qx=int32(*_u8(a,uint32(bN)+16))
dU=base.B2i32(qx==7)
R:kB=31
kC=dQ>>(uint(kB)%32)
kD=dR>>(uint(kB)%32)
if dQ^kC-kC==dR^kD-kD{goto fr
}
kE=0
fs:bP=c+dT*6+kE+dU*6
kF=4
kG=int32(*_u16(a,uint32(bP)+uint32(_consts[150])))
kH=int32(uint32(kG)>>(uint(kF)%32))+kF
bQ=bP+11780
dV=0
ft:bR=int32(*_u16(a,uint32(bQ)))
if dV<int32(uint32(kk)>>9)&1{goto fu
}
kI=bR-int32(uint32(bR)>>(uint(kH)%32))
fv: *_u16(a,uint32(bQ))=uint16(kI)
kJ=dV+1
if 1!=kJ{bQ=bQ+2
dV=kJ
goto ft
}
qy=int32(*_u16(a,uint32(bP)+uint32(_consts[150])))
qz=qy+base.B2i32(uint32(kG)<32)
*_u16(a,uint32(bP)+uint32(_consts[150]))=uint16(qz)
goto j
fh:ql= *_i32(a,uint32(bK)+4)
ks=ql
goto fi
fj:qn= *_i32(a,uint32(bL)+4)
ku=qn
goto fk
fl:dQ=0
goto fm
fn:dR=0
goto fo
fp:qt=int32(*_u16(a,uint32(bO)+155))
dT=int32(uint32(qt)>>9)&1
goto Q
fq:qw=int32(*_u16(a,uint32(bN)+155))
dU=int32(uint32(qw)>>9)&1
goto R
fr:kE=18
goto fs
fu:kI=bR+(32768-bR)>>(uint(kH)%32)
goto fv
eV:if kK==0{goto eW
}
qA= *_i32(a,uint32(d<<4)+uint32(_consts[141]))
kM=base.B2i32(0<qA)
goto eX
eZ:kQ=bU+(32768-bU)>>(uint(kP)%32)
goto e0
eH:if kS==0{goto eI
}
qF= *_i32(a,uint32(d<<4)+uint32(_consts[141]))
kU=base.B2i32(0<qF)
goto eJ
eL:kX=bX+(32768-bX)>>(uint(kW)%32)
goto eM
f:q5=int32(*_u8(a,uint32(l0)+uint32(_consts[87])))
if q5!=0{goto fw
}
fx:lf=int32(*_u8(a,uint32(b)+2))
w=b+16
b3=int32(*_i8(a,uint32(w)))
b4=int32(*_i8(a,uint32(w)+1))
if b4<=0{d6=b3
goto u
}
lg=5
if base.B2i32(b3<lg)&base.B2i32(uint32(lg)<=uint32(b4))!=0{goto S
}
x=0
fy:if x==9{goto S
}
q8=int32(*_u8(a,uint32(x)+uint32(_consts[109])))
if q8==b3&255{goto fz
}
fA:x=x+1
goto fy
cv:k3=k1
goto cw
cx:k4=2
goto cy
cB:k5=qS
goto cC
cD:qV= *_i32(a,uint32(d1-4))
qW=Fn27145(m,qV,k,k7)
a=m.M
bY=qW
goto cE
cF:k8=4
goto cG
cH:qY= *_i32(a,uint32(E)+8)
qZ= *_i32(a,uint32(d1-qY<<2))
q0=Fn27145(m,qZ,k,k7)
a=m.M
bZ=q0
goto cI
H:d4=d3+bY
goto I
cJ:d4=d3+bZ
goto I
cK:k9=22
goto cL
cN:ld=b2+(32768-b2)>>(uint(lc)%32)
goto cO
fw:q6=int32(*_u16(a,uint32(b)+155))
q7=int32(*_u8(a,uint32(l0+q6&7<<2)+uint32(_consts[110])))
if q7&64!=0{goto a
}
goto fx
fB:N=int32(*_i16(a,uint32(l1+base.I32_extend8_s(d6)<<1)+uint32(_consts[151])))
ra=int32(*_i8(a,uint32(b)+17))
if 0<ra{goto fC
}
n=c+N&7*6
lq=n+8090
d9=lf&255
if d9==16{goto fD
}
lx=1
ly=4
lz=int32(*_u16(a,uint32(n)+uint32(_consts[152])))
lA=int32(uint32(lz)>>(uint(ly)%32))+ly
b9=lq
eb=0
fE:ca=int32(*_u16(a,uint32(b9)))
if eb<lx{goto fF
}
lB=ca-int32(uint32(ca)>>(uint(lA)%32))
fG: *_u16(a,uint32(b9))=uint16(lB)
lC=eb+1
if lx!=lC{b9=b9+2
eb=lC
goto fE
}
rg=int32(*_u16(a,uint32(n)+uint32(_consts[152])))
rh=rg+base.B2i32(uint32(lz)<32)
*_u16(a,uint32(n)+uint32(_consts[152]))=uint16(rh)
o=c+int32(uint32(N)>>3)&1*6
lD=o+8126
if d9==15{goto fH
}
lK=1
lL=4
lM=int32(*_u16(a,uint32(o)+uint32(_consts[153])))
lN=int32(uint32(lM)>>(uint(lL)%32))+lL
cd=lD
ed=0
fI:ce=int32(*_u16(a,uint32(cd)))
if ed<lK{goto fJ
}
lO=ce-int32(uint32(ce)>>(uint(lN)%32))
fK: *_u16(a,uint32(cd))=uint16(lO)
lP=ed+1
if lK!=lP{cd=cd+2
ed=lP
goto fI
}
rk=int32(*_u16(a,uint32(o)+uint32(_consts[153])))
rl=rk+base.B2i32(uint32(lM)<32)
*_u16(a,uint32(o)+uint32(_consts[153]))=uint16(rl)
ee=4
cf=c+int32(uint32(N)>>(uint(ee)%32))&15*6
lQ=int32(*_u16(a,uint32(cf)+uint32(_consts[154])))
lR=int32(uint32(lQ)>>(uint(ee)%32))+ee
cg=cf+8138
ef=0
fL:ch=int32(*_u16(a,uint32(cg)))
if ef<base.B2i32(d9!=13){goto fM
}
lS=ch-int32(uint32(ch)>>(uint(lR)%32))
fN: *_u16(a,uint32(cg))=uint16(lS)
lT=ef+1
if 1!=lT{cg=cg+2
ef=lT
goto fL
}
rm=int32(*_u16(a,uint32(cf)+uint32(_consts[154])))
rn=rm+base.B2i32(uint32(lQ)<32)
*_u16(a,uint32(cf)+uint32(_consts[154]))=uint16(rn)
v:eg=int32(*_u8(a,uint32(b)+2))
if eg|8!=24{cm=eg
goto T
}
ci=int32(*_i8(a,uint32(w)))
cj=int32(*_i8(a,uint32(w)+1))
if cj<=0{eh=ci
goto w
}
lU=5
if base.B2i32(ci<lU)&base.B2i32(uint32(lU)<=uint32(cj))!=0{goto U
}
y=0
fO:if y==9{goto U
}
ro=int32(*_u8(a,uint32(y)+uint32(_consts[109])))
if ro==ci&255{goto fP
}
fQ:y=y+1
goto fO
u:goto fB
S:d6=b4<<2+b3-13
goto u
fR:d6=x+20
goto u
fz:q9=int32(*_u8(a,uint32(x)+uint32(_consts[129])))
if q9==b4&255{goto fR
}
goto fA
fC:lh=7
li=4
lj=N&lh
if uint32(li)<=uint32(lj){goto fS
}
lk=lj
fT:rb=int32(*_i16(a,uint32(int32(uint32(N)>>5)&lh*10+lk<<1)+uint32(_consts[155])))
ll=c+rb*18- -8192
d7=ll+16
lm=int32(*_u16(a,uint32(d7)))
ln=int32(uint32(lm)>>4)+5
b5=ll
d8=0
fU:b6=int32(*_u16(a,uint32(b5)))
if d8<base.I32_extend8_s(lf-17){goto fV
}
lo=b6-int32(uint32(b6)>>(uint(ln)%32))
fW: *_u16(a,uint32(b5))=uint16(lo)
lp=d8+1
if 7!=lp{b5=b5+2
d8=lp
goto fU
}
rc=int32(*_u16(a,uint32(d7)))
rd=rc+base.B2i32(uint32(lm)<32)
*_u16(a,uint32(d7))=uint16(rd)
goto v
fS:lk=li
goto fT
fV:lo=b6+(32768-b6)>>(uint(ln)%32)
goto fW
fD:lr=0
ls=4
lt=int32(*_u16(a,uint32(n)+uint32(_consts[152])))
lu=int32(uint32(lt)>>(uint(ls)%32))+ls
b7=lq
ea=lr
fX:b8=int32(*_u16(a,uint32(b7)))
if ea<lr{goto fY
}
lv=b8-int32(uint32(b8)>>(uint(lu)%32))
fZ: *_u16(a,uint32(b7))=uint16(lv)
lw=ea+1
if 1!=lw{b7=b7+2
ea=lw
goto fX
}
re=int32(*_u16(a,uint32(n)+uint32(_consts[152])))
rf=re+base.B2i32(uint32(lt)<32)
*_u16(a,uint32(n)+uint32(_consts[152]))=uint16(rf)
goto v
fY:lv=b8+(32768-b8)>>(uint(lu)%32)
goto fZ
fF:lB=ca+(32768-ca)>>(uint(lA)%32)
goto fG
fH:lE=0
lF=4
lG=int32(*_u16(a,uint32(o)+uint32(_consts[153])))
lH=int32(uint32(lG)>>(uint(lF)%32))+lF
cb=lD
ec=lE
f0:cc=int32(*_u16(a,uint32(cb)))
if ec<lE{goto f1
}
lI=cc-int32(uint32(cc)>>(uint(lH)%32))
f2: *_u16(a,uint32(cb))=uint16(lI)
lJ=ec+1
if 1!=lJ{cb=cb+2
ec=lJ
goto f0
}
ri=int32(*_u16(a,uint32(o)+uint32(_consts[153])))
rj=ri+base.B2i32(uint32(lG)<32)
*_u16(a,uint32(o)+uint32(_consts[153]))=uint16(rj)
goto v
f1:lI=cc+(32768-cc)>>(uint(lH)%32)
goto f2
fJ:lO=ce+(32768-ce)>>(uint(lN)%32)
goto fK
fM:lS=ch+(32768-ch)>>(uint(lR)%32)
goto fN
T:l8=cm&255
if 22<uint32(l8){cr=cm
goto x
}
if int32(1)<<(uint(l8)%32)&6569984==0{cr=cm
goto x
}
cn=int32(*_i8(a,uint32(w)))
co=int32(*_i8(a,uint32(w)+1))
if co<=0{el=cn
goto y
}
l9=5
if base.B2i32(cn<l9)&base.B2i32(uint32(l9)<=uint32(co))!=0{goto V
}
A=0
f3:if A==9{goto V
}
ry=int32(*_u8(a,uint32(A)+uint32(_consts[109])))
if ry==cn&255{goto f4
}
f5:A=A+1
goto f3
f6:lV=base.I32_extend8_s(eh)&255
z=0
f7:if z!=2{goto f8
}
f9:rx=int32(*_u8(a,uint32(b)+2))
cm=rx
goto T
w:goto f6
U:eh=cj<<2+ci-13
goto w
ga:eh=y+20
goto w
fP:rp=int32(*_u8(a,uint32(y)+uint32(_consts[129])))
if rp==cj&255{goto ga
}
goto fQ
W:z=lW
goto f7
f8:lW=z+1
rq=int32(*_u8(a,uint32(l1+lV)+uint32(_consts[156])))
if uint32(rq)<=uint32(lW){goto W
}
lX=l1+lV<<3+12304+z<<1
lY=int32(*_u16(a,uint32(lX)+2))
rr=base.B2i32(uint32(lY)<640)
if uint32(lY)<640{goto gb
}
lZ=0
gc:rs=int32(*_u16(a,uint32(lX)))
if 639<uint32(rs){goto gd
}
l2=lZ
ge:l3=c+8174+l2*6
rt=int32(*_u16(a,uint32(b)+155))
ei=4
ej=l3+ei
l4=int32(*_u16(a,uint32(ej)))
l5=int32(uint32(l4)>>(uint(ei)%32))+ei
ck=l3
ek=0
gf:cl=int32(*_u16(a,uint32(ck)))
if ek<base.B2i32(z!=int32(uint32(rt)>>4)&3){goto gg
}
l6=cl-int32(uint32(cl)>>(uint(l5)%32))
gh: *_u16(a,uint32(ck))=uint16(l6)
l7=ek+1
if 1!=l7{ck=ck+2
ek=l7
goto gf
}
ru=int32(*_u16(a,uint32(ej)))
rv=ru+base.B2i32(uint32(l4)<32)
*_u16(a,uint32(ej))=uint16(rv)
rw=int32(*_u16(a,uint32(b)+155))
if z!=int32(uint32(rw)>>4)&3{goto W
}
goto f9
gb:lZ=2
goto gc
gd:l2=rr
goto ge
gg:l6=cl+(32768-cl)>>(uint(l5)%32)
goto gh
x:ml=cr&255
if 24<uint32(ml){goto a
}
if int32(1)<<(uint(ml)%32)&24707072==0{goto a
}
rI=int32(*_u8(a,uint32(l0)+442))
if rI==0{goto gi
}
cs=255
gj:if eg|8==24{goto gk
}
switch cr&255-19{case 0,2:goto gl
case 1,3:goto gm
default:goto a
}
gn:ma=base.I32_extend8_s(el)&255
B=0
gp:if B!=2{goto gq
}
gr:rH=int32(*_u8(a,uint32(b)+2))
cr=rH
goto x
y:goto gn
V:el=co<<2+cn-13
goto y
gs:el=A+20
goto y
f4:rz=int32(*_u8(a,uint32(A)+uint32(_consts[129])))
if rz==co&255{goto gs
}
goto f5
X:B=mb
goto gp
gq:mb=B+1
rA=int32(*_u8(a,uint32(l1+ma)+uint32(_consts[156])))
if uint32(rA)<=uint32(B+2){goto X
}
mc=l1+ma<<3+12304+mb<<1
md=int32(*_u16(a,uint32(mc)+2))
rB=base.B2i32(uint32(md)<640)
if uint32(md)<640{goto gt
}
me=0
gu:rC=int32(*_u16(a,uint32(mc)))
if 639<uint32(rC){goto gv
}
mf=me
gw:mg=c+8174+mf*6
rD=int32(*_u16(a,uint32(b)+155))
em=4
en=mg+em
mh=int32(*_u16(a,uint32(en)))
mi=int32(uint32(mh)>>(uint(em)%32))+em
cp=mg
eo=0
gx:cq=int32(*_u16(a,uint32(cp)))
if eo<base.B2i32(B!=int32(uint32(rD)>>4)&3){goto gy
}
mj=cq-int32(uint32(cq)>>(uint(mi)%32))
gz: *_u16(a,uint32(cp))=uint16(mj)
mk=eo+1
if 1!=mk{cp=cp+2
eo=mk
goto gx
}
rE=int32(*_u16(a,uint32(en)))
rF=rE+base.B2i32(uint32(mh)<32)
*_u16(a,uint32(en))=uint16(rF)
rG=int32(*_u16(a,uint32(b)+155))
if B!=int32(uint32(rG)>>4)&3{goto X
}
goto gr
gt:me=2
goto gu
gv:mf=rB
goto gw
gy:mj=cq+(32768-cq)>>(uint(mi)%32)
goto gz
gi:rJ=int32(*_u8(a,uint32(l0)+441))
cs=rJ
goto gj
gk:ct=b+8
cu=0
gA:rK=int32(*_i8(a,uint32(b)+17))
if uint32(base.B2i32(0<rK))<uint32(cu){goto a
}
rL= *_i32(a,uint32(l1)+uint32(_consts[86]))
ep= *_i32(a,uint32(rL))
rM=int32(*_u16(a,uint32(ep)+155))
rN=int32(*_u8(a,uint32(ep)+2))
Fn27629(m,g+12,cu,ep+16,int32(uint32(rM)>>4)&3+base.B2i32(uint32((rN-21)&255)<2),l1+11376)
a=m.M
mm=g+12
mn=base.I32_extend8_s(cs)
eq=int32(*_u16(a,uint32(ct)))
er=int32(*_u16(a,uint32(mm)))
rO=base.B2i32(eq==er)
if eq==er{goto gB
}
mo=2
gC:es=int32(*_u16(a,uint32(ct)+2))
et=int32(*_u16(a,uint32(mm)+2))
Fn27578(m,c+11912,mo|base.B2i32(es!=et),4)
a=m.M
if rO==0{goto gD
}
gE:if es!=et{goto gF
}
gG:ct=ct+4
cu=cu+1
goto gA
gB:mo=0
goto gC
gD:Fn27622(m,base.I32_extend16_s(eq-er),c+11922,mn)
a=m.M
goto gE
gF:Fn27622(m,base.I32_extend16_s(es-et),c+12060,mn)
a=m.M
goto gG
gm:rT= *_i32(a,uint32(l1)+uint32(_consts[86]))
ez= *_i32(a,uint32(rT))
rU=int32(*_u16(a,uint32(ez)+155))
rV=int32(*_u8(a,uint32(ez)+2))
Fn27629(m,g+12,0,ez+16,int32(uint32(rU)>>4)&3+base.B2i32(uint32((rV-21)&255)<2),l1+11376)
a=m.M
mu=b+8
mv=g+12
mw=base.I32_extend8_s(cs)
eA=int32(*_u16(a,uint32(mu)))
eB=int32(*_u16(a,uint32(mv)))
rW=base.B2i32(eA==eB)
if eA==eB{goto gH
}
mx=2
gI:eC=int32(*_u16(a,uint32(mu)+2))
eD=int32(*_u16(a,uint32(mv)+2))
Fn27578(m,c+11912,mx|base.B2i32(eC!=eD),4)
a=m.M
if rW==0{goto gJ
}
gK:if eC!=eD{goto gL
}
gM:goto a
gl:rP= *_i32(a,uint32(l1)+uint32(_consts[86]))
eu= *_i32(a,uint32(rP))
rQ=int32(*_u16(a,uint32(eu)+155))
rR=int32(*_u8(a,uint32(eu)+2))
Fn27629(m,g+12,1,eu+16,int32(uint32(rQ)>>4)&3+base.B2i32(uint32((rR-21)&255)<2),l1+11376)
a=m.M
mp=12
mq=b+mp
mr=g+mp
ms=base.I32_extend8_s(cs)
ev=int32(*_u16(a,uint32(mq)))
ew=int32(*_u16(a,uint32(mr)))
rS=base.B2i32(ev==ew)
if ev==ew{goto gN
}
mt=2
gO:ex=int32(*_u16(a,uint32(mq)+2))
ey=int32(*_u16(a,uint32(mr)+2))
Fn27578(m,c+11912,mt|base.B2i32(ex!=ey),4)
a=m.M
if rS==0{goto gP
}
gQ:if ex!=ey{goto gR
}
gS:goto a
gN:mt=0
goto gO
gP:Fn27622(m,base.I32_extend16_s(ev-ew),c+11922,ms)
a=m.M
goto gQ
gR:Fn27622(m,base.I32_extend16_s(ex-ey),c+12060,ms)
a=m.M
goto gS
gH:mx=0
goto gI
gJ:Fn27622(m,base.I32_extend16_s(eA-eB),c+11922,mw)
a=m.M
goto gK
gL:Fn27622(m,base.I32_extend16_s(eC-eD),c+12060,mw)
a=m.M
goto gM
}
func Fn30032(m*base.Module,l0 int32,l1 int32,l2 int32){a:=m.M
var ax,ay,az,aA,aB,aC,aD,aE,aF,aG,aH,aI,aJ,aK,aL,aM int32
var at,aN,aO,aP,aQ,aR,aS,aT,aU,aV,aW,aX,aY,aZ,a0,a1 int32
var a2,au,a3,a4,a5,a6,a7,a8,a9,ba,bb,bc,bd,be,bf,bg int32
var bh,bi,aq,s,t,u,v,w,x,y,z,A,B,C,D,E int32
var F,G,H,I,ar,bj,bk,bl,bm,bn,bo,bp,bq,br,bs,bt int32
var bu,bv,bw,bx,by,bz,as,f,bA,g,bB,av,bC,bD,bE,bF int32
var bG,bH,bI,bJ,bK,bL,bM,bN,bO,bP,bQ,aw,J,K,L,N int32
var O,P,Q,R,S,T,U,V,W,X,Y,Z int32
var b,j,k,l,n,c,bR,h,i,aa,bS,ab,bT,ac,bU,ad int64
var bV,ae,bW,af,bX,ag,bY,ah,bZ,ai,b0,aj,b1,ak,b2,al int64
var b3,am,b4,an,b5,ao,b6,ap,d,o,p,q,r,e int64
if l2!=0{goto b
}
if l1==0{aq=128
goto a
}
a3=int32(*_u8(a,uint32(l1)+15))
a4=int32(*_u8(a,uint32(l1)+14))
a5=int32(*_u8(a,uint32(l1)+13))
a6=int32(*_u8(a,uint32(l1)+12))
a7=int32(*_u8(a,uint32(l1)+11))
a8=int32(*_u8(a,uint32(l1)+10))
a9=int32(*_u8(a,uint32(l1)+9))
ba=int32(*_u8(a,uint32(l1)+8))
bb=int32(*_u8(a,uint32(l1)+7))
bc=int32(*_u8(a,uint32(l1)+6))
bd=int32(*_u8(a,uint32(l1)+5))
be=int32(*_u8(a,uint32(l1)+4))
bf=int32(*_u8(a,uint32(l1)+3))
bg=int32(*_u8(a,uint32(l1)+2))
bh=int32(*_u8(a,uint32(l1)))
bi=int32(*_u8(a,uint32(l1)+1))
aq=int32(uint32((a3+(a4+(a5+(a6+(a7+(a8+(a9+(ba+(bb+(bc+(bd+(be+(bf+(bg+(bh+bi)))))))))))))))<<1+16)>>5)
a:b=base.I64_extend_i32_u(aq)*72340172838076673
*_i64(a,uint32(l0)+8)=b
*_i64(a,uint32(l0))=b
*_i64(a,uint32(l0)+32)=b
*_i64(a,uint32(l0)+40)=b
*_i64(a,uint32(l0)+64)=b
*_i64(a,uint32(l0)+72)=b
*_i64(a,uint32(l0)+96)=b
*_i64(a,uint32(l0)+104)=b
*_i64(a,uint32(l0)+128)=b
*_i64(a,uint32(l0)+136)=b
*_i64(a,uint32(l0)+160)=b
*_i64(a,uint32(l0)+168)=b
*_i64(a,uint32(l0)+192)=b
*_i64(a,uint32(l0)+200)=b
*_i64(a,uint32(l0)+232)=b
*_i64(a,uint32(l0)+224)=b
*_i64(a,uint32(l0)+264)=b
*_i64(a,uint32(l0)+256)=b
*_i64(a,uint32(l0)+296)=b
*_i64(a,uint32(l0)+288)=b
*_i64(a,uint32(l0)+320)=b
*_i64(a,uint32(l0)+328)=b
*_i64(a,uint32(l0)+352)=b
*_i64(a,uint32(l0)+360)=b
*_i64(a,uint32(l0)+384)=b
*_i64(a,uint32(l0)+392)=b
*_i64(a,uint32(l0)+416)=b
*_i64(a,uint32(l0)+424)=b
*_i64(a,uint32(l0)+448)=b
*_i64(a,uint32(l0)+456)=b
*_i64(a,uint32(l0)+480)=b
*_i64(a,uint32(l0)+488)=b
s=l0+992
t=l0+960
u=l0+928
v=l0+896
w=l0+864
x=l0+832
y=l0+800
z=l0+768
A=l0+736
B=l0+704
C=l0+672
D=l0+640
E=l0+608
F=l0+576
G=l0+544
H=l0+512
if l2!=0{goto c
}
c=9187201950435737471
*_i64(a,uint32(H)+8)=c
*_i64(a,uint32(H))=c
*_i64(a,uint32(G))=c
*_i64(a,uint32(G)+8)=c
*_i64(a,uint32(F))=c
*_i64(a,uint32(F)+8)=c
*_i64(a,uint32(E))=c
*_i64(a,uint32(E)+8)=c
*_i64(a,uint32(D))=c
*_i64(a,uint32(D)+8)=c
*_i64(a,uint32(C))=c
*_i64(a,uint32(C)+8)=c
*_i64(a,uint32(B))=c
*_i64(a,uint32(B)+8)=c
*_i64(a,uint32(A)+8)=c
*_i64(a,uint32(A))=c
*_i64(a,uint32(z)+8)=c
*_i64(a,uint32(z))=c
*_i64(a,uint32(y)+8)=c
*_i64(a,uint32(y))=c
*_i64(a,uint32(x)+8)=c
*_i64(a,uint32(x))=c
*_i64(a,uint32(w)+8)=c
*_i64(a,uint32(w))=c
*_i64(a,uint32(v)+8)=c
*_i64(a,uint32(v))=c
*_i64(a,uint32(u)+8)=c
*_i64(a,uint32(u))=c
*_i64(a,uint32(t)+8)=c
*_i64(a,uint32(t))=c
*_i64(a,uint32(s)+8)=c
*_i64(a,uint32(s))=c
d:I=l0+528
if l1!=0{goto e
}
d= -9114861777597660799
*_i64(a,uint32(I)+8)=d
*_i64(a,uint32(I))=d
*_i64(a,uint32(l0)+560)=d
*_i64(a,uint32(l0)+568)=d
*_i64(a,uint32(l0)+592)=d
*_i64(a,uint32(l0)+600)=d
*_i64(a,uint32(l0)+624)=d
*_i64(a,uint32(l0)+632)=d
*_i64(a,uint32(l0)+656)=d
*_i64(a,uint32(l0)+664)=d
*_i64(a,uint32(l0)+688)=d
*_i64(a,uint32(l0)+696)=d
*_i64(a,uint32(l0)+720)=d
*_i64(a,uint32(l0)+728)=d
*_i64(a,uint32(l0)+760)=d
*_i64(a,uint32(l0)+752)=d
*_i64(a,uint32(l0)+792)=d
*_i64(a,uint32(l0)+784)=d
*_i64(a,uint32(l0)+824)=d
*_i64(a,uint32(l0)+816)=d
*_i64(a,uint32(l0)+848)=d
*_i64(a,uint32(l0)+856)=d
*_i64(a,uint32(l0)+880)=d
*_i64(a,uint32(l0)+888)=d
*_i64(a,uint32(l0)+912)=d
*_i64(a,uint32(l0)+920)=d
*_i64(a,uint32(l0)+944)=d
*_i64(a,uint32(l0)+952)=d
*_i64(a,uint32(l0)+976)=d
*_i64(a,uint32(l0)+984)=d
*_i64(a,uint32(l0)+1008)=d
*_i64(a,uint32(l0)+1016)=d
J=l0+496
K=l0+464
L=l0+432
N=l0+400
O=l0+368
P=l0+336
Q=l0+304
R=l0+272
S=l0+240
T=l0+208
U=l0+176
V=l0+144
W=l0+112
X=l0+80
Y=l0+48
Z=l0+16
if l2!=0{goto f
}
e= -9114861777597660799
*_i64(a,uint32(Z)+8)=e
*_i64(a,uint32(Z))=e
*_i64(a,uint32(Y))=e
*_i64(a,uint32(Y)+8)=e
*_i64(a,uint32(X))=e
*_i64(a,uint32(X)+8)=e
*_i64(a,uint32(W))=e
*_i64(a,uint32(W)+8)=e
*_i64(a,uint32(V))=e
*_i64(a,uint32(V)+8)=e
*_i64(a,uint32(U))=e
*_i64(a,uint32(U)+8)=e
*_i64(a,uint32(T))=e
*_i64(a,uint32(T)+8)=e
*_i64(a,uint32(S)+8)=e
*_i64(a,uint32(S))=e
*_i64(a,uint32(R)+8)=e
*_i64(a,uint32(R))=e
*_i64(a,uint32(Q)+8)=e
*_i64(a,uint32(Q))=e
*_i64(a,uint32(P)+8)=e
*_i64(a,uint32(P))=e
*_i64(a,uint32(O)+8)=e
*_i64(a,uint32(O))=e
*_i64(a,uint32(N)+8)=e
*_i64(a,uint32(N))=e
*_i64(a,uint32(L)+8)=e
*_i64(a,uint32(L))=e
*_i64(a,uint32(K)+8)=e
*_i64(a,uint32(K))=e
*_i64(a,uint32(J)+8)=e
*_i64(a,uint32(J))=e
g:return
b:ax=int32(*_u8(a,uint32(l2)+15))
ay=int32(*_u8(a,uint32(l2)+14))
az=int32(*_u8(a,uint32(l2)+13))
aA=int32(*_u8(a,uint32(l2)+12))
aB=int32(*_u8(a,uint32(l2)+11))
aC=int32(*_u8(a,uint32(l2)+10))
aD=int32(*_u8(a,uint32(l2)+9))
aE=int32(*_u8(a,uint32(l2)+8))
aF=int32(*_u8(a,uint32(l2)+7))
aG=int32(*_u8(a,uint32(l2)+6))
aH=int32(*_u8(a,uint32(l2)+5))
aI=int32(*_u8(a,uint32(l2)+4))
aJ=int32(*_u8(a,uint32(l2)+3))
aK=int32(*_u8(a,uint32(l2)+2))
aL=int32(*_u8(a,uint32(l2)))
aM=int32(*_u8(a,uint32(l2)+1))
at=ax+(ay+(az+(aA+(aB+(aC+(aD+(aE+(aF+(aG+(aH+(aI+(aJ+(aK+(aL+aM))))))))))))))
if l1!=0{goto h
}
au=at<<1
i:aq=int32(uint32(au+16)>>5)
goto a
h:aN=int32(*_u8(a,uint32(l1)+15))
aO=int32(*_u8(a,uint32(l1)+14))
aP=int32(*_u8(a,uint32(l1)+13))
aQ=int32(*_u8(a,uint32(l1)+12))
aR=int32(*_u8(a,uint32(l1)+11))
aS=int32(*_u8(a,uint32(l1)+10))
aT=int32(*_u8(a,uint32(l1)+9))
aU=int32(*_u8(a,uint32(l1)+8))
aV=int32(*_u8(a,uint32(l1)+7))
aW=int32(*_u8(a,uint32(l1)+6))
aX=int32(*_u8(a,uint32(l1)+5))
aY=int32(*_u8(a,uint32(l1)+4))
aZ=int32(*_u8(a,uint32(l1)+3))
a0=int32(*_u8(a,uint32(l1)+2))
a1=int32(*_u8(a,uint32(l1)+1))
a2=int32(*_u8(a,uint32(l1)))
au=aN+(aO+(aP+(aQ+(aR+(aS+(aT+(aU+(aV+(aW+(aX+(aY+(aZ+(a0+(a1+(at+a2)))))))))))))))
goto i
c:j= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(H)+8)=j
k= *_i64(a,uint32(l2))
*_i64(a,uint32(H))=k
*_i64(a,uint32(G))=k
*_i64(a,uint32(G)+8)=j
*_i64(a,uint32(F))=k
*_i64(a,uint32(F)+8)=j
*_i64(a,uint32(E))=k
*_i64(a,uint32(E)+8)=j
*_i64(a,uint32(D))=k
*_i64(a,uint32(D)+8)=j
*_i64(a,uint32(C))=k
*_i64(a,uint32(C)+8)=j
*_i64(a,uint32(B))=k
*_i64(a,uint32(B)+8)=j
*_i64(a,uint32(A))=k
*_i64(a,uint32(A)+8)=j
l= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(z)+8)=l
n= *_i64(a,uint32(l2))
*_i64(a,uint32(z))=n
*_i64(a,uint32(y)+8)=l
*_i64(a,uint32(y))=n
*_i64(a,uint32(x)+8)=l
*_i64(a,uint32(x))=n
*_i64(a,uint32(w)+8)=l
*_i64(a,uint32(w))=n
*_i64(a,uint32(v))=n
*_i64(a,uint32(v)+8)=l
*_i64(a,uint32(u)+8)=l
*_i64(a,uint32(u))=n
*_i64(a,uint32(t))=n
*_i64(a,uint32(t)+8)=l
*_i64(a,uint32(s)+8)=l
*_i64(a,uint32(s))=n
goto d
e:bR=int64(*_u8(a,uint32(l1)))
h=255
i=72340172838076673
aa=bR&h*i
*_i64(a,uint32(I))=aa
*_i64(a,uint32(I)+8)=aa
bS=int64(*_u8(a,uint32(l1)+1))
ab=bS&h*i
*_i64(a,uint32(l0)+560)=ab
*_i64(a,uint32(l0)+568)=ab
bT=int64(*_u8(a,uint32(l1)+2))
ac=bT&h*i
*_i64(a,uint32(l0)+592)=ac
*_i64(a,uint32(l0)+600)=ac
bU=int64(*_u8(a,uint32(l1)+3))
ad=bU&h*i
*_i64(a,uint32(l0)+624)=ad
*_i64(a,uint32(l0)+632)=ad
bV=int64(*_u8(a,uint32(l1)+4))
ae=bV&h*i
*_i64(a,uint32(l0)+656)=ae
*_i64(a,uint32(l0)+664)=ae
bW=int64(*_u8(a,uint32(l1)+5))
af=bW&h*i
*_i64(a,uint32(l0)+688)=af
*_i64(a,uint32(l0)+696)=af
bX=int64(*_u8(a,uint32(l1)+6))
ag=bX&h*i
*_i64(a,uint32(l0)+720)=ag
*_i64(a,uint32(l0)+728)=ag
bY=int64(*_u8(a,uint32(l1)+7))
ah=bY&h*i
*_i64(a,uint32(l0)+752)=ah
*_i64(a,uint32(l0)+760)=ah
bZ=int64(*_u8(a,uint32(l1)+8))
ai=bZ&h*i
*_i64(a,uint32(l0)+784)=ai
*_i64(a,uint32(l0)+792)=ai
b0=int64(*_u8(a,uint32(l1)+9))
aj=b0&h*i
*_i64(a,uint32(l0)+816)=aj
*_i64(a,uint32(l0)+824)=aj
b1=int64(*_u8(a,uint32(l1)+10))
ak=b1&h*i
*_i64(a,uint32(l0)+848)=ak
*_i64(a,uint32(l0)+856)=ak
b2=int64(*_u8(a,uint32(l1)+11))
al=b2&h*i
*_i64(a,uint32(l0)+880)=al
*_i64(a,uint32(l0)+888)=al
b3=int64(*_u8(a,uint32(l1)+12))
am=b3&h*i
*_i64(a,uint32(l0)+920)=am
*_i64(a,uint32(l0)+912)=am
b4=int64(*_u8(a,uint32(l1)+13))
an=b4&h*i
*_i64(a,uint32(l0)+952)=an
*_i64(a,uint32(l0)+944)=an
b5=int64(*_u8(a,uint32(l1)+14))
ao=b5&h*i
*_i64(a,uint32(l0)+984)=ao
*_i64(a,uint32(l0)+976)=ao
b6=int64(*_u8(a,uint32(l1)+15))
ap=b6&h*i
*_i64(a,uint32(l0)+1016)=ap
*_i64(a,uint32(l0)+1008)=ap
ar=l0+16
if l2==0{*_i64(a,uint32(ar)+8)=aa
*_i64(a,uint32(ar))=aa
*_i64(a,uint32(l0)+48)=ab
*_i64(a,uint32(l0)+56)=ab
*_i64(a,uint32(l0)+80)=ac
*_i64(a,uint32(l0)+88)=ac
*_i64(a,uint32(l0)+112)=ad
*_i64(a,uint32(l0)+120)=ad
*_i64(a,uint32(l0)+144)=ae
*_i64(a,uint32(l0)+152)=ae
*_i64(a,uint32(l0)+176)=af
*_i64(a,uint32(l0)+184)=af
*_i64(a,uint32(l0)+208)=ag
*_i64(a,uint32(l0)+216)=ag
*_i64(a,uint32(l0)+248)=ah
*_i64(a,uint32(l0)+240)=ah
*_i64(a,uint32(l0)+280)=ai
*_i64(a,uint32(l0)+272)=ai
*_i64(a,uint32(l0)+312)=aj
*_i64(a,uint32(l0)+304)=aj
*_i64(a,uint32(l0)+344)=ak
*_i64(a,uint32(l0)+336)=ak
*_i64(a,uint32(l0)+376)=al
*_i64(a,uint32(l0)+368)=al
*_i64(a,uint32(l0)+408)=am
*_i64(a,uint32(l0)+400)=am
*_i64(a,uint32(l0)+440)=an
*_i64(a,uint32(l0)+432)=an
*_i64(a,uint32(l0)+472)=ao
*_i64(a,uint32(l0)+464)=ao
*_i64(a,uint32(l0)+504)=ap
*_i64(a,uint32(l0)+496)=ap
return
}
bj=int32(*_u8(a,uint32(l1-1)))
bk=int32(*_u8(a,uint32(l2)+15))
bl=int32(*_u8(a,uint32(l2)+14))
bm=int32(*_u8(a,uint32(l2)+13))
bn=int32(*_u8(a,uint32(l2)+12))
bo=int32(*_u8(a,uint32(l2)+11))
bp=int32(*_u8(a,uint32(l2)+10))
bq=int32(*_u8(a,uint32(l2)+9))
br=int32(*_u8(a,uint32(l2)+8))
bs=int32(*_u8(a,uint32(l2)+7))
bt=int32(*_u8(a,uint32(l2)+6))
bu=int32(*_u8(a,uint32(l2)+5))
bv=int32(*_u8(a,uint32(l2)+4))
bw=int32(*_u8(a,uint32(l2)+3))
bx=int32(*_u8(a,uint32(l2)+2))
by=int32(*_u8(a,uint32(l2)+1))
bz=int32(*_u8(a,uint32(l2)))
as=0
f=ar
j:bA=int32(*_u8(a,uint32(l1+as)))
g=28239983-bj+bA
bB=int32(*_u8(a,uint32(g+bz)))
*_u8(a,uint32(f))=uint8(bB)
av=1
bC=int32(*_u8(a,uint32(g+by)))
*_u8(a,uint32(f+av))=uint8(bC)
bD=int32(*_u8(a,uint32(g+bx)))
*_u8(a,uint32(f+2))=uint8(bD)
bE=int32(*_u8(a,uint32(g+bw)))
*_u8(a,uint32(f+3))=uint8(bE)
bF=int32(*_u8(a,uint32(g+bv)))
*_u8(a,uint32(f+4))=uint8(bF)
bG=int32(*_u8(a,uint32(g+bu)))
*_u8(a,uint32(f+5))=uint8(bG)
bH=int32(*_u8(a,uint32(g+bt)))
*_u8(a,uint32(f+6))=uint8(bH)
bI=int32(*_u8(a,uint32(g+bs)))
*_u8(a,uint32(f+7))=uint8(bI)
bJ=int32(*_u8(a,uint32(g+br)))
*_u8(a,uint32(f+8))=uint8(bJ)
bK=int32(*_u8(a,uint32(g+bq)))
*_u8(a,uint32(f+9))=uint8(bK)
bL=int32(*_u8(a,uint32(g+bp)))
*_u8(a,uint32(f+10))=uint8(bL)
bM=int32(*_u8(a,uint32(g+bo)))
*_u8(a,uint32(f+11))=uint8(bM)
bN=int32(*_u8(a,uint32(g+bn)))
*_u8(a,uint32(f+12))=uint8(bN)
bO=int32(*_u8(a,uint32(g+bm)))
*_u8(a,uint32(f+13))=uint8(bO)
bP=int32(*_u8(a,uint32(g+bl)))
*_u8(a,uint32(f+14))=uint8(bP)
bQ=int32(*_u8(a,uint32(g+bk)))
*_u8(a,uint32(f+15))=uint8(bQ)
aw=as+av
if aw!=16{as=aw
f=f+32
goto j
}
goto g
f:o= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(Z)+8)=o
p= *_i64(a,uint32(l2))
*_i64(a,uint32(Z))=p
*_i64(a,uint32(Y))=p
*_i64(a,uint32(Y)+8)=o
*_i64(a,uint32(X))=p
*_i64(a,uint32(X)+8)=o
*_i64(a,uint32(W))=p
*_i64(a,uint32(W)+8)=o
*_i64(a,uint32(V))=p
*_i64(a,uint32(V)+8)=o
*_i64(a,uint32(U))=p
*_i64(a,uint32(U)+8)=o
*_i64(a,uint32(T))=p
*_i64(a,uint32(T)+8)=o
*_i64(a,uint32(S))=p
*_i64(a,uint32(S)+8)=o
q= *_i64(a,uint32(l2)+8)
*_i64(a,uint32(R)+8)=q
r= *_i64(a,uint32(l2))
*_i64(a,uint32(R))=r
*_i64(a,uint32(Q)+8)=q
*_i64(a,uint32(Q))=r
*_i64(a,uint32(P)+8)=q
*_i64(a,uint32(P))=r
*_i64(a,uint32(O)+8)=q
*_i64(a,uint32(O))=r
*_i64(a,uint32(N))=r
*_i64(a,uint32(N)+8)=q
*_i64(a,uint32(L)+8)=q
*_i64(a,uint32(L))=r
*_i64(a,uint32(K))=r
*_i64(a,uint32(K)+8)=q
*_i64(a,uint32(J)+8)=q
*_i64(a,uint32(J))=r
return
}
func Fn30968(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var B,cB,cC,cD,b,aJ,cE,aK,cF,cG,U,C,aL,aM,V,cH int32
var aN,cI,cJ,aO,cK,s,cL,W,D,aP,aQ,X,cM,aR,cN,cO int32
var aS,cP,E,Y,aT,F,c,Z,cQ,cR,cS,G,cT,aa,cU,ab int32
var cV,aU,cW,aV,cX,cY,aW,ac,ad,cZ,c0,c1,g,c2,c3,c4 int32
var c5,ae,c6,c7,aX,c8,aY,af,c9,ag,H,e,da,db,dc,aZ int32
var a0,dd,a1,a2,a3,de,a4,w,df,a5,h,i,a6,dg,dh,ah int32
var di,dj,dk,dl,a7,I,dm,dn,a8,do,j,a9,ba,ai,bb,aj int32
var x,k,dp,dq,dr,ds,dt,du,dv,dw,dx,dy,bc,dz,dA,dB int32
var dC,l,J,bd,be,dD,bf,K,n,L,bg,ak,dE,t,dF,bh int32
var dG,bi,dH,al,bj,bk,bl,bm,bn,dI,dJ,dK,dL,bo,dM,dN int32
var dO,dP,dQ,dR,bp,dS,f,dT,N,dU,dV,dW,O,bq,br,bs int32
var dX,dY,dZ,P,d0,d1,d2,bt,o,bu,d3,d4,d5,d6,bv,am int32
var d7,d8,bw,an,d9,ea,bx,ao,by,ap,bz,eb,bA,ec,ed,bB int32
var ee,bC,bD,ef,eg,eh,aq,ei,ej,ek,el,bE,em,en,eo,ep int32
var eq,bF,ar,er,bG,es,et,eu,p,q,r,bH,bI,bJ,bK,bL int32
var as,at,au,ev,ew,bM,bN,bO,bP,u,v,bQ,bR,bS,ex,ey int32
var ez,bT,bU,eA,bV,eB,bW,eC,bX,eD,bY,eE,eF,eG,eH,eI int32
var bZ,eJ,eK,b0,eL,eM,eN,eO,eP,av,eQ,b1,b2,eR,b3,b4 int32
var b5,aw,ax,b6,y,b7,Q,b8,ay,b9,az,ca,cb,cc,cd,ce int32
var R,eS,cf,cg,aA,eT,eU,eV,aB,eW,ch,ci,cj,eX,aC,ck int32
var cl,cm,cn,co,cp,z,eY,cq,eZ,e0,e1,e2,cr,e3,e4,e5 int32
var e6,e7,e8,aD,e9,fa,fb,fc,cs,fd,aE,aF,fe,ff,fg,fh int32
var aG,fi,fj,fk,fl,ct,aH,cu,fm,S,fn,fo,fp,fq,fr,fs int32
var A,ft,cv,aI,fu,cw,fv,cx,fw,fx,fy,fz,fA,T,cy,cz int32
var fB,fC,d int32
var cA,fD,fE,fF,fG,fH int64
_=dK
B=0
cB=m.G0
cC=m.G4
if cB-cC<65536{goto F
}
cD=m.G0
b=cD-1536
m.G0=b
aJ=1
*_i32(a,uint32(l1))=aJ
cE= *_i32(a,uint32(l1)+96)
aK=Fn30793(m,cE,8559681,aJ)
a=m.M
cF=m.ExcPending
if cF!=0{goto a
}
*_i32(a,uint32(l1)+488)=aK
cG= *_i32(a,uint32(l1)+96)
U= *_i32(a,uint32(cG)+4)
C=0
if U==C{s=C
goto n
}
aL= *_i32(a,uint32(U)+16)
if aL==0{s=C
goto n
}
aM=U+20
V=aM
G:cH= *_i32(a,uint32(V))
aN= *_i32(a,uint32(cH))
cI= *_i32(a,uint32(aN)+8)
cJ=Fn37990(m,cI,8424998)
a=m.M
if cJ!=0{goto H
}
cK= *_i32(a,uint32(aN)+20)
s=cK
n: *_i32(a,uint32(l1)+492)=s
if s==0{goto I
}
cL= *_i32(a,uint32(l1)+96)
W= *_i32(a,uint32(cL)+4)
D=0
if W==D{E=D
goto o
}
aP= *_i32(a,uint32(W)+16)
if aP==0{E=D
goto o
}
aQ=W+20
X=aQ
J:cM= *_i32(a,uint32(X))
aR= *_i32(a,uint32(cM))
cN= *_i32(a,uint32(aR)+8)
cO=Fn37990(m,cN,8657792)
a=m.M
if cO!=0{goto K
}
cP= *_i32(a,uint32(aR)+20)
E=cP
o: *_i32(a,uint32(l1)+552)=E
Y= *_i32(a,uint32(l1)+492)
aT=b+12
F=0
base.MemoryFill(m,aT,F,int32(360))
*_i32(a,uint32(l1)+544)=F
*_i64(a,uint32(l1)+536)= -1
*_i32(a,uint32(l1)+284)=1
*_i32(a,uint32(l1)+348)=3932
*_i32(a,uint32(l1)+172)=4
*_i64(a,uint32(l1)+276)=30067367936
c= *_i32(a,uint32(l1)+104)
Z= *_i32(a,uint32(l1)+100)
cQ= *_i32(a,uint32(Y)+4)
cR= *_i32(a,uint32(cQ))
m.T0[cR].(func(*base.Module,int32,int32,int32,int32))(m,aT,F,F,Z)
a=m.M
cS=m.ExcPending
if cS!=0{goto a
}
cA=0
*_i64(a,uint32(b)+88)=cA
*_i32(a,uint32(b)+84)=c
*_i64(a,uint32(b)+96)=cA
*_i32(a,uint32(b)+103)=0
G=Fn30969(m,c,8478910,14)
a=m.M
cT=m.ExcPending
if cT!=0{goto a
}
*_i32(a,uint32(b)+8)=G
if G!=0{goto L
}
M:ab=Fn30803(m,c,0)
a=m.M
cV=m.ExcPending
if cV!=0{goto a
}
*_i32(a,uint32(b)+8)=ab
if ab!=0{e=ab
goto d
}
aU=Fn30802(m,c,b+1528)
a=m.M
cW=m.ExcPending
if cW!=0{goto a
}
aV= *_i32(a,uint32(b)+1528)
if aV==0{goto N
}
ac=aV
O: *_i32(a,uint32(b)+8)=ac
e=ac
d:da=int32(*_u8(a,uint32(b)+105))
if da!=0{goto P
}
db= *_i32(a,uint32(b)+88)
Fn30730(m,Z,db)
a=m.M
dc=m.ExcPending
if dc!=0{goto a
}
aZ=0
*_i32(a,uint32(b)+88)=aZ
a0= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=a0
if a0!=0{goto b
}
dd= *_i32(a,uint32(b)+92)
a1=aZ
a2=dd
Q:a3=Fn30970(m,l1,b+12,a1,a2)
a=m.M
de=m.ExcPending
if de!=0{goto a
}
*_i32(a,uint32(b)+4)=a3
if a3!=0{goto b
}
a4= *_i32(a,uint32(b)+28)
w= *_i32(a,uint32(b)+84)
*_i32(a,uint32(b)+8)=0
df=int32(*_u8(a,uint32(b)+104))
if df!=0{goto R
}
ai= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+12)=ai
bb= *_i32(a,uint32(b)+92)
aj=ai+bb
*_i32(a,uint32(b)+20)=aj
x=3
if bb==0{f=x
goto e
}
k=ai
S:dp=int32(*_u8(a,uint32(k)))
if dp!=101{goto h
}
if uint32(aj)<=uint32(k+9){goto h
}
dq=int32(*_u8(a,uint32(k)+1))
if dq!=101{goto h
}
dr=int32(*_u8(a,uint32(k)+2))
if dr!=120{goto h
}
ds=int32(*_u8(a,uint32(k)+3))
if ds!=101{goto h
}
dt=int32(*_u8(a,uint32(k)+4))
if dt==99{goto T
}
h:du= *_i32(a,uint32(b)+44)
m.T0[du].(func(*base.Module,int32))(m,b+12)
a=m.M
dv=m.ExcPending
if dv!=0{goto a
}
dw= *_i32(a,uint32(b)+24)
if dw!=0{f=x
goto e
}
dx= *_i32(a,uint32(b)+40)
m.T0[dx].(func(*base.Module,int32))(m,b+12)
a=m.M
dy=m.ExcPending
if dy!=0{goto a
}
bc= *_i32(a,uint32(b)+12)
if uint32(bc)<uint32(aj){k=bc
goto S
}
f=x
e: *_i32(a,uint32(b)+4)=f
b:bT= *_i32(a,uint32(b)+28)
bU= *_i32(a,uint32(b)+156)
if bU!=0{goto U
}
V:bV= *_i32(a,uint32(b)+256)
if bV!=0{goto W
}
X:bW= *_i32(a,uint32(b)+208)
if bW!=0{goto Y
}
Z:bX= *_i32(a,uint32(b)+304)
if bX!=0{goto aa
}
ab:bY= *_i32(a,uint32(b)+356)
if bY!=0{goto ac
}
ad:eF= *_i32(a,uint32(b)+360)
Fn30742(m,eF,bT)
a=m.M
eG=m.ExcPending
if eG!=0{goto a
}
eH= *_i32(a,uint32(b)+360)
Fn30730(m,bT,eH)
a=m.M
eI=m.ExcPending
if eI!=0{goto a
}
*_i32(a,uint32(b)+360)=0
bZ= *_i32(a,uint32(b)+28)
eJ= *_i32(a,uint32(b)+96)
Fn30730(m,bZ,eJ)
a=m.M
eK=m.ExcPending
if eK!=0{goto a
}
b0=0
*_i32(a,uint32(b)+96)=b0
eL=int32(*_u8(a,uint32(b)+105))
if eL==b0{goto ae
}
af:eO= *_i32(a,uint32(b)+36)
m.T0[eO].(func(*base.Module,int32))(m,b+12)
a=m.M
eP=m.ExcPending
if eP!=0{goto a
}
av= *_i32(a,uint32(b)+4)
if l2<0{d=av
goto c
}
if av!=0{d=av
goto c
}
if l2&65535!=0{goto ag
}
*_i32(a,uint32(l1)+4)=0
eQ= *_i32(a,uint32(l1)+420)
*_i32(a,uint32(l1)+16)=eQ
b1= *_i32(a,uint32(l1)+8)
b2=b1|2577
*_i32(a,uint32(l1)+8)=b2
eR=int32(*_u8(a,uint32(l1)+156))
if eR!=0{goto ah
}
b4=b2
ai:b5= *_i32(a,uint32(l1)+532)
if b5!=0{goto aj
}
ak: *_i32(a,uint32(l1)+24)=0
aw= *_i32(a,uint32(l1)+144)
*_i32(a,uint32(l1)+20)=aw
if aw!=0{goto al
}
cc= *_i32(a,uint32(l1)+364)
if cc==0{goto i
}
*_i32(a,uint32(l1)+20)=cc
i:cd= *_i32(a,uint32(l1)+148)
if cd!=0{goto am
}
ce=8682731
an:R=ce
p: *_i32(a,uint32(l1)+24)=R
eS= *_i32(a,uint32(l1)+152)
cf=0
cg=base.B2i32(eS!=cf)
*_i32(a,uint32(l1)+12)=cg
aA= *_i32(a,uint32(l1)+148)
if aA==cf{goto s
}
eT=Fn37990(m,aA,9010400)
a=m.M
if eT!=0{goto ao
}
ap: *_i32(a,uint32(l1)+12)=cg|2
s: *_i64(a,uint32(l1)+28)=0
eV=int32(*_i16(a,uint32(l1)+466))
*_i32(a,uint32(l1)+52)=eV
aB=int32(*_i16(a,uint32(l1)+470))
*_i32(a,uint32(l1)+56)=aB
eW= *_i32(a,uint32(l1)+472)
ch=65535
ci=16
cj=(eW+ch)>>(uint(ci)%32)
*_i32(a,uint32(l1)+60)=cj
eX= *_i32(a,uint32(l1)+476)
aC=(eX+ch)>>(uint(ci)%32)
*_i32(a,uint32(l1)+64)=aC
ck=int32(*_u16(a,uint32(l1)+68))
if ck==0{goto aq
}
cm=ck
ar: *_u16(a,uint32(l1)+76)=uint16(cj)
*_u16(a,uint32(l1)+72)=uint16(aB)
*_u16(a,uint32(l1)+70)=uint16(aC)
cn=aC-aB
co=base.I32_div_u_s(cm*12,int32(10))
if base.I32_extend16_s(co)<cn{goto as
}
cp=co
at: *_u16(a,uint32(l1)+74)=uint16(cp)
z=0
eY= *_i32(a,uint32(l1)+424)
cq= *_i32(a,uint32(l1)+492)
eZ= *_i32(a,uint32(cq)+12)
e0= *_i32(a,uint32(eZ))
e1=m.T0[e0].(func(*base.Module,int32,int32,int32,int32,int32,int32,int32,int32,int32)int32)(m,b+12,l1,z,z,eY,b5,z,z,19734)
a=m.M
e2=m.ExcPending
if e2!=0{goto a
}
if e1==0{goto au
}
av:fr=int32(*_u16(a,uint32(l1)+74))
*_u16(a,uint32(l1)+78)=uint16(fr)
fs= *_i32(a,uint32(l1)+158)
*_i32(a,uint32(l1)+80)=fs
if aK==0{goto aw
}
*_i32(a,uint32(b)+12)=l1
*_i64(a,uint32(b)+16)=281489831782755
A= *_i32(a,uint32(s)+32)
ft= *_i32(a,uint32(A)+12)
cv=0
aI=Fn30787(m,ft,cv,b+12,cv)
a=m.M
fu=m.ExcPending
if fu!=0{goto a
}
if aI==0{goto t
}
cw=aI&255
if cw==163{goto t
}
if cw!=7{d=aI
goto c
}
t:fv=7
*_u16(a,uint32(b)+20)=uint16(fv)
cx=0
fw= *_i32(a,uint32(l1)+368)
switch fw-1{case 0:goto ax
case 1:goto ay
case 2:goto az
case 3:goto aA
default:d=cx
}
c:m.G0=b+1536
return d
F:base.Wasm_trap_unreachable()
for{}
a:return 0
H:aO=V+4
if uint32(aO)<uint32(aM+aL<<2){V=aO
goto G
}
s=C
goto n
I:d=11
goto c
K:aS=X+4
if uint32(aS)<uint32(aQ+aP<<2){X=aS
goto J
}
E=D
goto o
L:if G&255!=2{e=G
goto d
}
aa=Fn30969(m,c,8923104,10)
a=m.M
cU=m.ExcPending
if cU!=0{goto a
}
*_i32(a,uint32(b)+8)=aa
if aa!=0{e=aa
goto d
}
goto M
u:c2= *_i32(a,uint32(c)+20)
if c2==0{goto aB
}
aX=Fn30775(m,Z,g,b+8)
a=m.M
c8=m.ExcPending
if c8!=0{goto a
}
*_i32(a,uint32(b)+88)=aX
aY= *_i32(a,uint32(b)+8)
if aY!=0{e=aY
goto d
}
af=Fn30801(m,c,aX,g)
a=m.M
c9=m.ExcPending
if c9!=0{goto a
}
*_i32(a,uint32(b)+8)=af
if af!=0{e=af
goto d
}
*_i32(a,uint32(b)+92)=g
ag=g
aC:H= *_i32(a,uint32(b)+88)
*_i32(a,uint32(b)+16)=H
*_i32(a,uint32(b)+12)=H
*_i32(a,uint32(b)+20)=H+ag
a1=H
a2=ag
goto Q
aD:c1=1
*_u8(a,uint32(b)+104)=uint8(c1)
g=cX
goto u
v:ad=Fn30803(m,c,0)
a=m.M
cZ=m.ExcPending
if cZ!=0{goto a
}
*_i32(a,uint32(b)+8)=ad
if ad!=0{e=ad
goto d
}
c0= *_i32(a,uint32(c)+4)
g=c0
goto u
aE: *_i32(a,uint32(b)+8)=0
if aU==32769{goto aD
}
goto v
N:if 2<=uint32((aU+32767)&65535){goto v
}
cX=Fn30830(m,c,b+1528)
a=m.M
cY=m.ExcPending
if cY!=0{goto a
}
aW= *_i32(a,uint32(b)+1528)
if aW==0{goto aE
}
ac=aW
goto O
aB:c3=1
*_u8(a,uint32(b)+105)=uint8(c3)
*_i32(a,uint32(b)+92)=g
c4= *_i32(a,uint32(c))
c5= *_i32(a,uint32(c)+8)
*_i32(a,uint32(b)+88)=c4+c5
ae=Fn30804(m,c,g)
a=m.M
c6=m.ExcPending
if c6!=0{goto a
}
*_i32(a,uint32(b)+8)=ae
if ae!=0{e=ae
goto d
}
c7= *_i32(a,uint32(b)+92)
ag=c7
goto aC
P: *_i32(a,uint32(b)+4)=e
goto b
aF:dT= *_i32(a,uint32(b)+96)
N=32
*_u8(a,uint32(dT))=uint8(N)
dU= *_i32(a,uint32(b)+96)
*_u8(a,uint32(dU)+1)=uint8(N)
dV= *_i32(a,uint32(b)+96)
*_u8(a,uint32(dV)+2)=uint8(N)
dW= *_i32(a,uint32(b)+96)
*_u8(a,uint32(dW)+3)=uint8(N)
O= *_i32(a,uint32(b)+96)
*_i32(a,uint32(b)+16)=O
*_i32(a,uint32(b)+12)=O
bq= *_i32(a,uint32(b)+100)
*_i32(a,uint32(b)+20)=O+bq
br= *_i32(a,uint32(b)+8)
*_i32(a,uint32(b)+4)=br
if br!=0{goto b
}
bs=Fn30970(m,l1,b+12,O,bq)
a=m.M
dX=m.ExcPending
if dX!=0{goto a
}
*_i32(a,uint32(b)+4)=bs
if bs!=0{goto b
}
dY=int32(*_u8(a,uint32(l1)+176))
dZ=dY&254
*_u8(a,uint32(l1)+176)=uint8(dZ)
P= *_i32(a,uint32(l1)+532)
if P==0{goto f
}
d0= *_i32(a,uint32(P))
d1= *_i32(a,uint32(P)+4)
if d0!=int32(1)<<(uint(d1)%32){goto aG
}
o=P
aH:bu= *_i32(a,uint32(o)+416)
if bu==0{goto w
}
d3= *_i32(a,uint32(o)+4)
if bu==d3{goto w
}
*_i32(a,uint32(o)+416)=0
w:d4= *_i32(a,uint32(o))
if d4!=0{goto aI
}
aJ:Fn30971(m,l1)
a=m.M
d6=m.ExcPending
if d6!=0{goto a
}
bv= *_i32(a,uint32(l1)+532)
if bv==0{goto f
}
am=bv
aK:d7= *_i32(a,uint32(am)+136)
if d7==0{goto aL
}
an=am
aM:d9= *_i32(a,uint32(an)+24)
if d9==0{goto aN
}
ao=an
aO:by= *_i32(a,uint32(ao)+4)
if by==0{goto x
}
ap=ao+88
bz=by
aP:eb=int32(*_u8(a,uint32(ap)))
if eb!=0{goto aQ
}
Fn30971(m,l1)
a=m.M
ec=m.ExcPending
if ec!=0{goto a
}
ed= *_i32(a,uint32(l1)+532)
if ed==0{goto f
}
x:bB= *_i32(a,uint32(l1)+544)
if bB==0{goto q
}
ee= *_i32(a,uint32(l1)+100)
bC=4
bD=0
ef=Fn30732(m,ee,bC,bD,bB,bD,b+bC)
a=m.M
eg=m.ExcPending
if eg!=0{goto a
}
*_i32(a,uint32(l1)+548)=ef
eh= *_i32(a,uint32(b)+4)
if eh==0{goto q
}
*_i32(a,uint32(l1)+544)=0
goto b
j:dO= *_i32(a,uint32(b)+96)
dP= *_i32(a,uint32(b)+100)
dQ= *_i32(a,uint32(Y)+16)
m.T0[dQ].(func(*base.Module,int32,int32,int32))(m,dO,dP,55665)
a=m.M
dR=m.ExcPending
if dR!=0{goto a
}
bp=3
dS= *_i32(a,uint32(b)+100)
if uint32(bp)<uint32(dS){goto aF
}
f=bp
goto e
R:a5=0
h=a5
i=a5
aR:a6=Fn30802(m,w,b+1528)
a=m.M
dg=m.ExcPending
if dg!=0{goto a
}
dh= *_i32(a,uint32(b)+1528)
if dh!=0{j=i
goto g
}
if 1<uint32((a6+32767)&65535){j=i
goto g
}
ah=Fn30830(m,w,b+1528)
a=m.M
di=m.ExcPending
if di!=0{goto a
}
dj= *_i32(a,uint32(b)+1528)
if dj!=0{j=i
goto g
}
*_i32(a,uint32(b)+8)=0
if a6!=32770{j=i
goto g
}
dk= *_i32(a,uint32(w)+4)
dl= *_i32(a,uint32(w)+8)
if uint32(dk-dl)<uint32(ah){j=i
goto g
}
a7=h+ah
I=Fn30786(m,a4,1,h,a7,i,b+8)
a=m.M
dm=m.ExcPending
if dm!=0{goto a
}
dn= *_i32(a,uint32(b)+8)
if dn!=0{j=I
goto g
}
a8=Fn30801(m,w,h+I,ah)
a=m.M
do=m.ExcPending
if do!=0{goto a
}
*_i32(a,uint32(b)+8)=a8
if a8==0{h=a7
i=I
goto aR
}
j=I
g: *_i32(a,uint32(b)+100)=h
*_i32(a,uint32(b)+96)=j
a9=3
if h!=0{goto aS
}
ba=a9
aT: *_i32(a,uint32(b)+8)=ba
if h!=0{goto j
}
f=a9
goto e
aS:ba=0
goto aT
T:dz= *_i32(a,uint32(b)+88)
dA= *_i32(a,uint32(b)+92)
*_i32(a,uint32(b)+20)=dz+dA
dB= *_i32(a,uint32(b)+44)
m.T0[dB].(func(*base.Module,int32))(m,b+12)
a=m.M
dC=m.ExcPending
if dC!=0{goto a
}
l= *_i32(a,uint32(b)+12)
J= *_i32(a,uint32(b)+20)
bd=J-l
be=Fn37982(m,l,10,bd)
a=m.M
if be!=0{goto aU
}
bf=1
aV:if uint32(J)<=uint32(l){f=x
goto e
}
K=0
aW:n=K+l
L=int32(*_u8(a,uint32(n)))
if L==9{goto r
}
if L==32{goto r
}
if L==10{goto r
}
if bf&base.B2i32(L==13)==0{goto aX
}
r:bg=K+1
if l+bg!=J{K=bg
goto aW
}
f=x
goto e
aU:dD=Fn37982(m,l,13,bd)
a=m.M
bf=base.B2i32(uint32(dD)<uint32(be))
goto aV
aX:ak= *_i32(a,uint32(b)+88)
dE= *_i32(a,uint32(b)+92)
t=ak+dE-l-K
dF=int32(*_u8(a,uint32(b)+105))
if dF!=0{goto aY
}
*_i32(a,uint32(b)+100)=t
*_i32(a,uint32(b)+96)=ak
dH=1
*_u8(a,uint32(b)+106)=uint8(dH)
*_i64(a,uint32(b)+88)=0
al=ak
aZ:bj=n+3
if uint32(J)<=uint32(bj){goto k
}
bk=int32(*_u8(a,uint32(n)))
if uint32((bk-48)&255)<10{goto y
}
switch bk&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:goto y
default:}
k:if t==0{goto j
}
base.MemoryCopy(m,al,n,t)
goto j
aY:bh=Fn30775(m,a4,t+1,b+8)
a=m.M
dG=m.ExcPending
if dG!=0{goto a
}
*_i32(a,uint32(b)+96)=bh
bi= *_i32(a,uint32(b)+8)
if bi!=0{f=bi
goto e
}
*_i32(a,uint32(b)+100)=t
al=bh
goto aZ
y:bl=int32(*_u8(a,uint32(n+1)))
if uint32((bl-48)&255)<10{goto a0
}
switch bl&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto k
}
a0:bm=int32(*_u8(a,uint32(n+2)))
if uint32((bm-48)&255)<10{goto a1
}
switch bm&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto k
}
a1:bn=int32(*_u8(a,uint32(bj)))
if uint32((bn-48)&255)<10{goto a2
}
switch bn&255-65{case 0,1,2,3,4,5,32,33,34,35,36,37:default:goto k
}
a2: *_i32(a,uint32(b)+12)=n
dI= *_i32(a,uint32(Y)+4)
dJ= *_i32(a,uint32(dI)+24)
dK=m.T0[dJ].(func(*base.Module,int32,int32,int32,int32,int32)int32)(m,b+12,al,t,b+1528,0)
a=m.M
dL=m.ExcPending
if dL!=0{goto a
}
bo= *_i32(a,uint32(b)+1528)
*_i32(a,uint32(b)+100)=bo
dM= *_i32(a,uint32(b)+96)
dN=0
*_u8(a,uint32(bo+dM))=uint8(dN)
goto j
q:aq= *_i32(a,uint32(b)+160)
*_i32(a,uint32(l1)+420)=aq
ei= *_i32(a,uint32(b)+324)
if ei!=0{goto a3
}
a4:em= *_i32(a,uint32(l1)+128)
en= *_i32(a,uint32(em)+52)
if en!=0{goto z
}
eo= *_i32(a,uint32(b)+224)
if eo!=0{goto z
}
*_i32(a,uint32(b)+4)=3
z:ep= *_i32(a,uint32(b)+212)
*_i32(a,uint32(l1)+396)=ep
fE= *_i64(a,uint32(b)+232)
*_i64(a,uint32(l1)+428)=fE
eq= *_i32(a,uint32(b)+164)
*_i32(a,uint32(l1)+400)=eq
bF= *_i32(a,uint32(b)+184)
*_i32(a,uint32(l1)+424)=bF
ar=0
*_i32(a,uint32(b)+224)=ar
*_i32(a,uint32(b)+164)=ar
*_i32(a,uint32(b)+184)=ar
er= *_i32(a,uint32(l1)+368)
if er==1{goto a5
}
a6:ey= *_i32(a,uint32(l1)+280)
if 1001<=uint32(ey){goto a7
}
a8:ez= *_i32(a,uint32(l1)+284)
if uint32(ez)<1001{goto b
}
*_i32(a,uint32(l1)+284)=1
goto b
f: *_i32(a,uint32(l1)+544)=0
goto q
aG:Fn30971(m,l1)
a=m.M
d2=m.ExcPending
if d2!=0{goto a
}
bt= *_i32(a,uint32(l1)+532)
if bt==0{goto f
}
o=bt
goto aH
aI:d5= *_i32(a,uint32(o)+4)
if d5!=0{am=o
goto aK
}
goto aJ
aL:Fn30971(m,l1)
a=m.M
d8=m.ExcPending
if d8!=0{goto a
}
bw= *_i32(a,uint32(l1)+532)
if bw==0{goto f
}
an=bw
goto aM
aN:Fn30971(m,l1)
a=m.M
ea=m.ExcPending
if ea!=0{goto a
}
bx= *_i32(a,uint32(l1)+532)
if bx==0{goto f
}
ao=bx
goto aO
aQ:bA=bz-1
if bA!=0{ap=ap+12
bz=bA
goto aP
}
goto x
a3:ej= *_i32(a,uint32(b)+308)
*_i32(a,uint32(l1)+404)=ej
ek= *_i32(a,uint32(b)+312)
*_i32(a,uint32(l1)+392)=ek
fD= *_i64(a,uint32(b)+332)
*_i64(a,uint32(l1)+408)=fD
el= *_i32(a,uint32(b)+360)
*_i32(a,uint32(l1)+416)=el
bE=0
*_i32(a,uint32(b)+360)=bE
*_i32(a,uint32(b)+324)=bE
goto a4
a5:bG= *_i32(a,uint32(b)+128)
if 0<bG{goto a9
}
bR=B
bS=B
ba: *_i32(a,uint32(l1)+380)=bS
*_i32(a,uint32(l1)+376)=bR
ex= *_i32(a,uint32(b)+108)
*_i32(a,uint32(l1)+372)=ex
goto a6
a9:es= *_i32(a,uint32(l1)+388)
et= *_i32(a,uint32(l1)+384)
eu= *_i32(a,uint32(b)+132)
p=0
q=B
r=B
bb:bH=et+p<<1
bI=0
*_u16(a,uint32(bH))=uint16(bI)
bJ=p<<2
bK= *_i32(a,uint32(eu+bJ))
bL=bJ+es
*_i32(a,uint32(bL))=8867835
if bK==bI{u=q
v=r
goto l
}
if aq<=0{u=q
v=r
goto l
}
as=bF
at=0
bc:au= *_i32(a,uint32(as))
ev=Fn37990(m,bK,au)
a=m.M
if ev==0{goto bd
}
bP=at+1
if aq!=bP{as=as+4
at=bP
goto bc
}
u=q
v=r
l:bQ=p+1
if bQ!=bG{p=bQ
q=u
r=v
goto bb
}
bR=u
bS=v
goto ba
bd: *_i32(a,uint32(bL))=au
*_u16(a,uint32(bH))=uint16(at)
ew=Fn37990(m,8867835,au)
a=m.M
if ew==0{u=q
v=r
goto l
}
bM=p+1
if bM<r{goto be
}
bN=bM
bf:if p<q{goto bg
}
bO=q
bh:u=bO
v=bN
goto l
be:bN=r
goto bf
bg:bO=p
goto bh
a7: *_i32(a,uint32(l1)+280)=7
goto a8
U:m.T0[bU].(func(*base.Module,int32))(m,b+112)
a=m.M
eA=m.ExcPending
if eA!=0{goto a
}
goto V
W:m.T0[bV].(func(*base.Module,int32))(m,b+212)
a=m.M
eB=m.ExcPending
if eB!=0{goto a
}
goto X
Y:m.T0[bW].(func(*base.Module,int32))(m,b+164)
a=m.M
eC=m.ExcPending
if eC!=0{goto a
}
goto Z
aa:m.T0[bX].(func(*base.Module,int32))(m,b+260)
a=m.M
eD=m.ExcPending
if eD!=0{goto a
}
goto ab
ac:m.T0[bY].(func(*base.Module,int32))(m,b+312)
a=m.M
eE=m.ExcPending
if eE!=0{goto a
}
goto ad
ae:eM= *_i32(a,uint32(b)+88)
Fn30730(m,bZ,eM)
a=m.M
eN=m.ExcPending
if eN!=0{goto a
}
*_i32(a,uint32(b)+88)=0
goto af
ag:d=6
goto c
ah:b3=b1|2581
*_i32(a,uint32(l1)+8)=b3
b4=b3
goto ai
aj: *_i32(a,uint32(l1)+8)=b4|256
goto ak
al:ax= *_i32(a,uint32(l1)+140)
if ax==0{goto i
}
b6=int32(*_u8(a,uint32(ax)))
if b6==0{goto bi
}
y=ax
b7=b6
Q=aw
bj:b8=b7&255
ay=int32(*_u8(a,uint32(Q)))
if b8==ay{goto bk
}
switch b8-32{case 0,13:goto bl
default:}
switch ay-32{case 0,13:b9=y
goto A
case 1,2,3,4,5,6,7,8,9,10,11,12:goto i
default:}
if ay!=0{goto i
}
R=y
goto p
bi:R=8682731
goto p
bm:R=8682731
goto p
B:cb=int32(*_u8(a,uint32(az)))
if cb!=0{y=az
b7=cb
Q=ca
goto bj
}
goto bm
A:az=b9
ca=Q+1
goto B
bk:b9=y+1
goto A
bl:az=y+1
ca=Q
goto B
am:ce=cd
goto an
ao:eU=Fn37990(m,aA,8811280)
a=m.M
if eU!=0{goto s
}
goto ap
aq:cl=1000
*_u16(a,uint32(l1)+68)=uint16(cl)
cm=cl
goto ar
as:cp=cn
goto at
au:cr=0
*_u8(a,uint32(b)+80)=uint8(cr)
fF= *_i64(a,uint32(l1)+404)
*_i64(a,uint32(b)+1376)=fF
fG= *_i64(a,uint32(l1)+412)
*_i64(a,uint32(b)+1384)=fG
fH= *_i64(a,uint32(l1)+544)
*_i64(a,uint32(b)+1508)=base.I64_rotl(fH,int64(32))
e3=1
*_u8(a,uint32(b)+82)=uint8(e3)
e4= *_i32(a,uint32(l1)+420)
if e4<=cr{S=z
goto C
}
e5=Fn30973(m,b+12,0,b+1528,b+8)
a=m.M
e6=m.ExcPending
if e6!=0{goto a
}
if e5!=0{goto D
}
e7= *_i32(a,uint32(b)+16)
e8= *_i32(a,uint32(e7)+128)
aD= *_i32(a,uint32(e8)+52)
if aD==0{goto D
}
e9= *_i32(a,uint32(aD)+4)
fa= *_i32(a,uint32(aD))
fb= *_i32(a,uint32(fa)+4)
m.T0[fb].(func(*base.Module,int32,int32))(m,e9,b+1528)
a=m.M
fc=m.ExcPending
if fc!=0{goto a
}
D:cs= *_i32(a,uint32(b)+52)
fd= *_i32(a,uint32(l1)+420)
if fd<2{S=cs
goto C
}
aE=cs
aF=1
bn:fe=Fn30973(m,b+12,aF,b+1528,b+8)
a=m.M
ff=m.ExcPending
if ff!=0{goto a
}
if fe!=0{goto E
}
fg= *_i32(a,uint32(b)+16)
fh= *_i32(a,uint32(fg)+128)
aG= *_i32(a,uint32(fh)+52)
if aG==0{goto E
}
fi= *_i32(a,uint32(aG)+4)
fj= *_i32(a,uint32(aG))
fk= *_i32(a,uint32(fj)+4)
m.T0[fk].(func(*base.Module,int32,int32))(m,fi,b+1528)
a=m.M
fl=m.ExcPending
if fl!=0{goto a
}
E:ct= *_i32(a,uint32(b)+52)
if aE<ct{goto bo
}
aH=aE
bp:cu=aF+1
fm= *_i32(a,uint32(l1)+420)
if cu<fm{aE=aH
aF=cu
goto bn
}
S=aH
C:fn= *_i32(a,uint32(cq)+12)
fo= *_i32(a,uint32(fn)+4)
m.T0[fo].(func(*base.Module,int32))(m,b+12)
a=m.M
fp=m.ExcPending
if fp!=0{goto a
}
fq=int32(uint32((S+S>>31+32768)&-65536)>>16)
*_u16(a,uint32(l1)+76)=uint16(fq)
goto av
bo:aH=ct
goto bp
aw:d=0
goto c
m:cy= *_i32(a,uint32(T))
if cy==0{d=cx
goto c
}
cz=0
fB=Fn30787(m,cy,cz,b+12,cz)
a=m.M
fC=m.ExcPending
if fC!=0{goto a
}
d=fB
goto c
az:fA=3
*_u16(a,uint32(b)+22)=uint16(fA)
*_i32(a,uint32(b)+16)=1818326065
T=A+12
goto m
ax:fz=2
*_u16(a,uint32(b)+22)=uint16(fz)
*_i32(a,uint32(b)+16)=1094992451
T=A+8
goto m
aA:fy=1
*_u16(a,uint32(b)+22)=uint16(fy)
*_i32(a,uint32(b)+16)=1094992453
T=A+4
goto m
ay:fx=0
*_u16(a,uint32(b)+22)=uint16(fx)
*_i32(a,uint32(b)+16)=1094995778
T=A
goto m
}
func Fn31387(m*base.Module,l0 int32,l1 int32,l2 int32,l3 int32,l4 int32)int32{a:=m.M
var h3,h4,h5,c,h6,c8,bE,f,ah,K,C,D,L,c9,da,db int32
var bF,aN,h7,h8,dc,dd,de,h9,bG,df,ia,dg,u,ib,dh,di int32
var ic,id,dj,dk,dl,dm,dn,ie,do,dp,dq,ig,bH,ih,E,ii int32
var dr,ds,ij,dt,ik,du,il,im,bI,dv,in,io,dw,dx,dy,e int32
var ip,iq,v,dz,ir,is,dA,dB,it,dC,iu,iv,iw,dD,ix,iy int32
var g,iz,h,iA,ai,bJ,dE,dF,dG,iB,iC,iD,iE,dH,iF,aO int32
var iG,iH,iI,iJ,w,iK,bK,dI,dJ,i,aP,bL,bM,N,aj,dK int32
var iL,dL,bN,O,bO,ak,dM,iM,iN,iO,dN,iP,iQ,iR,dO,iS int32
var iT,iU,iV,al,iW,dP,iX,iY,iZ,bP,i0,bQ,i1,i2,i3,x int32
var i4,bR,dQ,dR,j,aQ,bS,bT,P,am,dS,i5,dT,bU,Q,bV int32
var an,dU,i6,i7,i8,dV,i9,ja,jb,dW,jc,jd,je,jf,ao,jg int32
var bW,jh,ji,dX,aR,bX,bY,jj,bZ,dY,aS,aT,dZ,jk,k,r int32
var d0,d1,d2,d3,aU,R,jl,jm,b0,S,T,d4,d5,d6,d7,d8 int32
var d9,ea,eb,ec,b1,U,ed,ee,ef,eg,eh,ei,ej,ek,aV,jn int32
var jo,jp,el,b2,em,aW,ap,V,W,y,X,aq,ar,Y,as,at int32
var au,en,eo,jq,ep,jr,js,jt,Z,aa,eq,ab,av,er,es,ac int32
var et,eu,aX,ev,ew,z,aY,aZ,ex,ey,b3,a0,a1,ez,aw,b4 int32
var ax,ay,ju,eA,eB,eC,eD,eE,eF,jv,eG,eH,ad,a2,jw,jx int32
var eI,eJ,eK,eL,eM,b5,b6,eN,eO,F,eP,eQ,eR,p,A,eS int32
var b7,jy,eT,eU,a3,jz,b8,b9,eV,ca,eW,eX,cb,G,cc,jA int32
var eY,eZ,a4,jB,cd,ce,e0,cf,e1,e2,cg,ch,a5,a6,jC,jD int32
var ci,e3,e4,e5,e6,e7,e8,a7,e9,fa,fb,cj,fc,fd,fe,ck int32
var ff,jE,az,cl,fg,aA,fh,fi,cm,cn,co,cp,cq,cr,cs,s int32
var ae,b,a8,d,t,H,fj,fk,a9,ba,fl,bb,bc,fm,ct,cu int32
var bd,jF,fn,fo,jG,fp,fq,cv,jH,fr,fs,cw,jI,ft,fu,cx int32
var aB,jJ,jK,cy,aC,aD,be,fv,fw,l,fx,jL,fy,fz,jM,fA int32
var jN,fB,jO,fC,jP,fD,jQ,fE,jR,fF,jS,fG,fH,fI,aE,fJ int32
var jT,fK,jU,fL,fM,fN,cz,jV,fO,fP,jW,jX,fQ,jY,fR,jZ int32
var cA,fS,cB,fT,cC,aF,fU,fV,j0,cD,fW,cE,aG,fX,cF,fY int32
var cG,fZ,f0,f1,f2,f3,f4,cH,f5,f6,f7,f8,f9,cI,cJ,j1 int32
var j2,j3,j4,j5,ga,cK,q,cL,gb,aH,gc,gd,ge,cM,I,aI int32
var bf,gf,gg,n,gh,j6,gi,gj,j7,gk,j8,gl,j9,gm,ka,gn int32
var kb,gp,kc,gq,kd,gr,gs,gt,aJ,gu,ke,gv,kf,gw,cN,aK int32
var cO,bg,bh,bi,bj,cP,cQ,cR,cS,bk,cT,cU,bl,cV,cW,gx int32
var cX,cY,cZ,c0,kg,af,c1,kh,gy,c2,ki,kj,kk,kl,km,kn int32
var ko,gz,kp,kq,kr,ks,gA,kt,ku,kv,c3,gB,gC,o,B,kw int32
var J,kx,ky,kz,kA,kB,kC,kD,gD,gE,kE,gF,gG,gH,kF,gI int64
var gJ,bm,gK,gL,kG,bn,c4,gM,gN,gO,gP,aL,c5,gQ,c6,gR int64
var gS,gT,gU,gV,gW,gX,gY,gZ,g0,g1,g2,g3,g4,g5,bo,g6 int64
var aM,c7,g7,g8,g9,kH,bp,ha,hb,hc,kI,hd,he,hf,kJ,bq int64
var hg,hh,hi,kK,kL,kM,kN,kO,hj,hk,br,bs,bt,hl,hm,hn int64
var ho,kP,kQ,kR,kS,kT,hp,hq,hr,hs,ht,hu,hv,hw,hx,hy int64
var ag,bu,hz,kU,hA,kV,hB,kW,hC,kX,hD,kY,hE,bv,bw,bx int64
var hF,kZ,hG,k0,hH,k1,hI,k2,k3,hJ,k4,hK,hL,hM,hN,k5 int64
var k6,hO,k7,k8,k9,la,lb,hP,hQ,by,bz,bA,hR,hS,hT,hU int64
var hV,lc,hW,bB,bC,bD,hX,ld,hY,le,hZ,lf,h0,lg,lh,h1 int64
var li,lj,h2 int64
_,_=jz,jB
h3=m.G0
h4=m.G4
if h3-h4<65536{goto K
}
h5=m.G0
c=h5-6816
m.G0=c
h6= *_i32(a,uint32(l0)+8)
c8=c- -64
bE=0
base.MemoryFill(m,c8|4,bE,int32(2756))
*_i32(a,uint32(c)+56)=bE
J=0
*_i64(a,uint32(c)+48)=J
*_i64(a,uint32(c)+40)=J
*_i64(a,uint32(c)+8)=J
*_i64(a,uint32(c))=J
*_i64(a,uint32(c)+16)=J
*_i64(a,uint32(c)+24)=J
*_i64(a,uint32(c)+32)=J
*_i32(a,uint32(c)+64)=h6
f= *_i32(a,uint32(l1)+4)
ah= *_i32(a,uint32(f)+88)
K= *_i32(a,uint32(ah)+40)
*_i32(a,uint32(c)+8)=c8
C= *_i32(a,uint32(f)+84)
D= *_i32(a,uint32(C)+156)
L= *_i32(a,uint32(D))
c9= *_i32(a,uint32(K)+12)
if c9==bE{goto L
}
da= *_i32(a,uint32(K)+4)
db=int32(uint32(l4)>>16)&15
if da==db{dc=c9
dd=da
goto M
}
bF=db
N: *_i32(a,uint32(K)+4)=bF
aN=K+8
h7= *_i32(a,uint32(ah)+36)
*_i32(a,uint32(aN)+24)=h7
kx= *_i64(a,uint32(ah)+28)
*_i64(a,uint32(aN)+16)=kx
ky= *_i64(a,uint32(ah)+20)
*_i64(a,uint32(aN)+8)=ky
kz= *_i64(a,uint32(ah)+12)
*_i64(a,uint32(aN))=kz
h8= *_i32(a,uint32(K)+12)
dc=h8
dd=bF
M: *_i32(a,uint32(c)+uint32(_consts[157]))=dc
*_i32(a,uint32(c)+uint32(_consts[158]))=f
de=0
*_i32(a,uint32(c)+uint32(_consts[99]))=de
*_i32(a,uint32(c)+uint32(_consts[159]))=dd
*_i64(a,uint32(c)+uint32(_consts[160]))=0
*_i32(a,uint32(c))=f
h9= *_i32(a,uint32(K)+16)
*_i32(a,uint32(c)+uint32(_consts[161]))=h9
bG= *_i32(a,uint32(f)+116)
*_i32(a,uint32(c)+4)=bG
if bG==de{goto O
}
u=bG
P: *_i32(a,uint32(c)+uint32(_consts[162]))=0
ib= *_i32(a,uint32(u)+4)
if uint32(ib)<=uint32(l3){o=c
B=6
goto b
}
dh=u+16
di=l3<<1
ic= *_i32(a,uint32(u)+8)
id=int32(*_u16(a,uint32(di+ic)))
dj=id&8191
dk=dh+dj<<2
dl= *_i32(a,uint32(dk))
if dl!=0{e=dl
goto k
}
dm=dj
dn=dk
Q:ie= *_i32(a,uint32(u))
do= *_i32(a,uint32(ie)+100)
dp=2
dq= *_i32(a,uint32(dm<<(uint(dp)%32))+uint32(_consts[163]))
ig= *_i32(a,uint32(dq)+4)
bH= *_i32(a,uint32(ig<<(uint(dp)%32))+uint32(_consts[164]))
ih= *_i32(a,uint32(bH)+4)
E=Fn30728(m,do,ih,c+6768)
a=m.M
ii=m.ExcPending
if ii!=0{goto a
}
dr= *_i32(a,uint32(c)+uint32(_consts[162]))
if dr!=0{o=c
B=dr
goto b
}
*_i32(a,uint32(E)+36)=u
*_i32(a,uint32(E))=dq
ds= *_i32(a,uint32(bH)+8)
if ds==0{goto p
}
ij= *_i32(a,uint32(u))
dt=m.T0[ds].(func(*base.Module,int32,int32)int32)(m,E,ij)
a=m.M
ik=m.ExcPending
if ik!=0{goto a
}
*_i32(a,uint32(c)+uint32(_consts[162]))=dt
if dt==0{goto p
}
du= *_i32(a,uint32(bH)+16)
if du!=0{goto R
}
S:Fn30730(m,do,E)
a=m.M
im=m.ExcPending
if im!=0{goto a
}
bI= *_i32(a,uint32(c)+uint32(_consts[162]))
if bI== -1{goto T
}
if bI!=0{o=c
B=bI
goto b
}
e=0
k: *_i32(a,uint32(c)+12)=e
ip= *_i32(a,uint32(e))
iq= *_i32(a,uint32(ip)+4)
v= *_i32(a,uint32(iq<<2)+uint32(_consts[164]))
dz= *_i32(a,uint32(v)+12)
if dz!=0{goto U
}
is= *_i32(a,uint32(c)+uint32(_consts[99]))
*_i32(a,uint32(e)+28)=is
kA= *_i64(a,uint32(c)+uint32(_consts[165]))
*_i64(a,uint32(e)+20)=kA
kB= *_i64(a,uint32(c)+uint32(_consts[161]))
*_i64(a,uint32(e)+12)=kB
kC= *_i64(a,uint32(c)+uint32(_consts[158]))
*_i64(a,uint32(e)+4)=kC
V:dA= *_i32(a,uint32(v)+24)
if dA!=0{goto W
}
X:dC=Fn30727(m,f,l3,l4&-10246|10241)
a=m.M
iu=m.ExcPending
if iu!=0{goto a
}
if dC!=0{o=c
B=dC
goto b
}
iv= *_i32(a,uint32(c)+uint32(_consts[159]))
if iv!=1{s=e
ae=l3
b=c
a8=v
d=C
t=D
H=L
goto l
}
iw= *_i32(a,uint32(f)+128)
dD=int32(*_i8(a,uint32(iw)+56))
if dD!=0{goto Y
}
Z:iy=m.G0
g=iy-32
m.G0=g
iz= *_i32(a,uint32(f)+84)
h= *_i32(a,uint32(c)+4)
iA= *_i32(a,uint32(f)+88)
ai= *_i32(a,uint32(iA)+40)
bJ=0
*_i32(a,uint32(g)+28)=bJ
*_i32(a,uint32(g)+24)=bJ
dE=int32(*_u16(a,uint32(ai)+8))
dF=int32(*_u16(a,uint32(h)+364))
dG=int32(*_u16(a,uint32(f)+68))
iB= *(*int32)(unsafe.Add(a,_consts[166]))
*_i32(a,uint32(g)+16)=iB
kD= *(*int64)(unsafe.Add(a,_consts[167]))
*_i64(a,uint32(g)+8)=kD
if dG==bJ{cm=e
cn=l3
co=c
cp=v
cq=C
cr=D
cs=L
goto q
}
iC= *_i32(a,uint32(e))
iD= *_i32(a,uint32(iC)+4)
iE= *_i32(a,uint32(iD<<2)+uint32(_consts[164]))
dH= *_i32(a,uint32(iE)+20)
if dH==0{cm=e
cn=l3
co=c
cp=v
cq=C
cr=D
cs=L
goto q
}
m.T0[dH].(func(*base.Module,int32,int32,int32))(m,e,g+24,g+28)
a=m.M
iF=m.ExcPending
if iF!=0{goto a
}
aO= *_i32(a,uint32(g)+28)
if dE==dF{goto aa
}
ab:iH= *_i32(a,uint32(f)+88)
iI=int32(*_u16(a,uint32(iH)+12))
iJ= *_i32(a,uint32(c)+4)
w= *_i32(a,uint32(iJ)+388)
iK=int32(*_u16(a,uint32(f)+68))
bK=Fn30780(m,65536000,iK<<16)
a=m.M
if 655<=bK{goto ac
}
dP=0
ad:iX= *_i32(a,uint32(g)+28)
*_i32(a,uint32(h)+368)=iX
iY=int32(*_u16(a,uint32(ai)+8))
*_u16(a,uint32(h)+364)=uint16(iY)
kE=int64(*_i32(a,uint32(ai)+12))
gF=kE*base.I64_extend_i32_s(dP)
*_i32(a,uint32(h)+376)=(base.I32_wrap_i64(int64(uint64(gF+gF>>63+32768)>>16))+32768)>>16
if dE==dF{goto m
}
iZ= *_i32(a,uint32(g)+24)
bQ=iZ
ae:i1= *_i32(a,uint32(f)+88)
i2=int32(*_u16(a,uint32(i1)+12))
i3= *_i32(a,uint32(c)+4)
x= *_i32(a,uint32(i3)+388)
i4=int32(*_u16(a,uint32(f)+68))
bR=Fn30780(m,65536000,i4<<16)
a=m.M
if 655<=bR{goto af
}
bW=0
ag:jh= *_i32(a,uint32(g)+24)
*_i32(a,uint32(h)+372)=jh
ji=int32(*_u16(a,uint32(ai)+8))
*_u16(a,uint32(h)+364)=uint16(ji)
kF=int64(*_i32(a,uint32(ai)+16))
gI=kF*base.I64_extend_i32_s(bW)
dX=16
*_i32(a,uint32(h)+380)=(base.I32_wrap_i64(int64(uint64(gI+gI>>63+32768)>>16))+32768)>>(uint(dX)%32)
aR=dG<<(uint(dX)%32)
bX=aR-bW-524288
bY=0
gJ=base.I64_extend_i32_s(aR)
jj=base.B2i32(aR<bY)
if aR<bY{goto ah
}
bm=gJ
ai:if bm==0{goto aj
}
gK=base.I64_extend_i32_s(bX)
if bX<0{goto ak
}
gL=gK
al:kG=base.I64_div_u_s(gL<<16+int64(uint64(bm)>>1),bm)
bZ=base.I32_wrap_i64(kG)
am:if base.B2i32(bX<0)^jj!=0{goto an
}
dY=bZ
ao: *_i32(a,uint32(h)+384)=dY
r:aS= *_i32(a,uint32(h)+376)
aT= *_i32(a,uint32(h)+380)
dZ=0
jk=m.G0
k=jk-16
m.G0=k
r=iz+108
if r==dZ{goto c
}
d0=1
if base.B2i32(uint32(aT+d0)<3)&base.B2i32(uint32(aS+d0)<=2)!=0{goto c
}
d1=2
d2=base.I32_div_s(aT,d1)
d3=base.I32_div_s(aS,d1)
aU=int32(*_u16(a,uint32(r)))
R= *_i32(a,uint32(r)+4)
jl=int32(*_u16(a,uint32(r)+2))
if jl!=0{goto ap
}
if aU==0{goto c
}
aq:aV=1
ar:c5=base.I64_extend_i32_s(d2)
jn=base.B2i32(aT< -1)
if aT< -1{goto as
}
gQ=c5
at:c6=base.I64_extend_i32_s(d3)
jo=base.B2i32(aS< -1)
if aS< -1{goto au
}
gR=c6
av:jp= *_i32(a,uint32(r)+12)
el= -1
b2=0
aw:em=1
aW=el+em
ap=int32(*_u16(a,uint32(jp+b2<<(uint(em)%32))))
if aW==ap{goto s
}
V=0
W=ap
y=aW
X=V
aq=V
ar=V
Y= -1
as=V
at=V
au=V
ax:if y!=Y{goto ay
}
*_i32(a,uint32(k)+12)=au
*_i32(a,uint32(k)+8)=at
a2=as
az:if X==0{goto aA
}
if Y<0{goto aB
}
eI=Y
eJ=as
eK=at
eL=au
aC:eM=0
b5= *_i32(a,uint32(k)+12)
gS=base.I64_extend_i32_s(b5)
gT=base.I64_extend_i32_s(ar)
gU=gS*gT
gV=63
gW=32768
gX=16
b6= *_i32(a,uint32(k)+8)
gY=base.I64_extend_i32_s(b6)
gZ=base.I64_extend_i32_s(aq)
g0=gY*gZ
eN=base.I32_wrap_i64(int64(uint64(gU+gU>>(uint(gV)%64)+gW)>>(uint(gX)%64)))+base.I32_wrap_i64(int64(uint64(g0+g0>>(uint(gV)%64)+gW)>>(uint(gX)%64)))
if eN< -61439{cg=eM
ch=eM
goto t
}
eO=ar+b5
if aV!=0{goto aD
}
F=eO
aE:eP=0
eQ=aq+b6
g1=gT*gY
g2=63
g3=32768
g4=16
g5=gS*gZ
eR=base.I32_wrap_i64(int64(uint64(g1+g1>>(uint(g2)%64)+g3)>>(uint(g4)%64)))-base.I32_wrap_i64(int64(uint64(g5+g5>>(uint(g2)%64)+g3)>>(uint(g4)%64)))
if aV!=0{goto aF
}
p=eR
aG:bo=base.I64_extend_i32_s(p)
g6=bo*c6
aM=base.I64_extend_i32_u(eN+65536)
if X<a2{goto aH
}
A=a2
aI:c7=base.I64_extend_i32_s(A)
g7=aM*c7
eS=base.I32_wrap_i64(int64(uint64(g7+g7>>63+32768)>>16))
if base.I32_wrap_i64(int64(uint64(g6+g6>>63+32768)>>16))<=eS{goto aJ
}
a3=0
jz=base.B2i32(p<a3)
if p<a3{goto aK
}
bp=base.I64_extend_i32_u(p)
aL:if bp==0{goto aM
}
ha=base.I64_extend_i32_s(F)
if F<0{goto aN
}
hb=ha
aO:if A<0{goto aP
}
hc=base.I64_extend_i32_u(A)
aQ:kI=base.I64_div_u_s(hb*hc+int64(uint64(bp)>>1),bp)
b8=base.I32_wrap_i64(kI)
aR:b9=0
eV=F>>31|1
if A<b9{goto aS
}
ca=eV
aT:if p<a3{goto aU
}
eW=ca
aV:if eW<0{goto aW
}
eX=b8
aX:cb=eX
aY:if aV!=0{goto aZ
}
G=eP-eQ
a0:hd=bo*c5
if base.I32_wrap_i64(int64(uint64(hd+hd>>63+32768)>>16))<=eS{goto a1
}
a4=0
jB=base.B2i32(p<a4)
if p<a4{goto a2
}
bq=base.I64_extend_i32_u(p)
a3:if bq==0{goto a4
}
hg=base.I64_extend_i32_s(G)
if G<0{goto a5
}
hh=hg
a6:if A<0{goto a7
}
hi=base.I64_extend_i32_u(A)
a8:kK=base.I64_div_u_s(hh*hi+int64(uint64(bq)>>1),bq)
cd=base.I32_wrap_i64(kK)
a9:ce=0
e0=G>>31|1
if A<ce{goto ba
}
cf=e0
bb:if p<a4{goto bc
}
e1=cf
bd:if e1<0{goto be
}
e2=cd
bf:cg=cb
ch=e2
t:if W!=y{goto bg
}
bh:e3=b6
e4=eI
e5=eJ
e6=eK
e7=eL
e8=b5
bi:a7=y
e9=a2
fa=e3
fb=e8
cj=e4
fc=e5
fd=e6
fe=e7
bj:if y<ap{goto bk
}
ck=aW
bl:if ck==a7{goto s
}
if a7!=cj{W=a7
y=ck
X=e9
aq=fa
ar=fb
Y=cj
as=fc
at=fd
au=fe
goto ax
}
s:ff=b2+1
if ff!=aU{el=ap
b2=ff
goto aw
}
c:m.G0=k+16
jE= *_i32(a,uint32(h)+384)
*_i32(a,uint32(g)+20)=jE
az=g+8
if r==0{goto d
}
if az==0{goto d
}
cl= *_i32(a,uint32(r)+4)
if cl==0{goto d
}
fg=int32(*_u16(a,uint32(r)+2))
if fg==0{goto d
}
kL=int64(*_i32(a,uint32(az)+12))
kM=int64(*_i32(a,uint32(az)+8))
kN=int64(*_i32(a,uint32(az)+4))
kO=int64(*_i32(a,uint32(az)))
aA=cl
bm:fh=aA+4
hj=int64(*_i32(a,uint32(fh)))
hk=kL*hj
br=63
bs=32768
bt=16
hl=int64(*_i32(a,uint32(aA)))
hm=kM*hl
*_i32(a,uint32(fh))=base.I32_wrap_i64(int64(uint64(hk+hk>>(uint(br)%64)+bs)>>(uint(bt)%64)))+base.I32_wrap_i64(int64(uint64(hm+hm>>(uint(br)%64)+bs)>>(uint(bt)%64)))
hn=hj*kN
ho=hl*kO
*_i32(a,uint32(aA))=base.I32_wrap_i64(int64(uint64(hn+hn>>(uint(br)%64)+bs)>>(uint(bt)%64)))+base.I32_wrap_i64(int64(uint64(ho+ho>>(uint(br)%64)+bs)>>(uint(bt)%64)))
fi=aA+8
if uint32(fi)<uint32(cl+fg<<3){aA=fi
goto bm
}
d:cm=e
cn=l3
co=c
cp=v
cq=C
cr=D
cs=L
q:m.G0=g+32
s=cm
ae=cn
b=co
a8=cp
d=cq
t=cr
H=cs
l:fj=int32(*_u8(a,uint32(t)+8))
*_u8(a,uint32(b)+16)=uint8(fj)
if fj==0{goto e
}
kP= *_i64(a,uint32(t)+20)
*_i64(a,uint32(b)+28)=kP
kQ= *_i64(a,uint32(t)+12)
*_i64(a,uint32(b)+20)=kQ
kR= *_i64(a,uint32(t)+28)
*_i64(a,uint32(b)+36)=kR
kS= *_i64(a,uint32(t)+12)
*_i64(a,uint32(b)+uint32(_consts[162]))=kS
kT= *_i64(a,uint32(t)+20)
*_i64(a,uint32(b)+uint32(_consts[168]))=kT
fk=6
if b+6768==0{cx=fk
goto u
}
a9= *_i32(a,uint32(b)+uint32(_consts[169]))
hp=base.I64_extend_i32_s(a9)
ba= *_i32(a,uint32(b)+uint32(_consts[162]))
hq=base.I64_extend_i32_s(ba)
hr=hp*hq
hs=63
ht=32768
hu=16
fl=base.I32_wrap_i64(int64(uint64(hr+hr>>(uint(hs)%64)+ht)>>(uint(hu)%64)))
bb= *_i32(a,uint32(b)+uint32(_consts[168]))
hv=base.I64_extend_i32_s(bb)
bc= *_i32(a,uint32(b)+uint32(_consts[170]))
hw=base.I64_extend_i32_s(bc)
hx=hv*hw
fm=base.I32_wrap_i64(int64(uint64(hx+hx>>(uint(hs)%64)+ht)>>(uint(hu)%64)))
if fl==fm{cx=fk
goto u
}
ct=0
cu=fl-fm
hy=base.I64_extend_i32_s(cu)
bd=base.B2i32(cu<ct)
if cu<ct{goto bn
}
ag=hy
bo:bu=int64(uint64(ag)>>1)
jF=base.B2i32(bb<0)
if bb<0{goto bp
}
hz=base.I64_extend_i32_u(bb)
bq:kU=base.I64_div_u_s(bu+hz<<16,ag)
fn=base.I32_wrap_i64(kU)
if bd^jF!=0{goto br
}
fo=0-fn
bs: *_i32(a,uint32(b)+uint32(_consts[168]))=fo
jG=base.B2i32(bc<0)
if bc<0{goto bt
}
hA=base.I64_extend_i32_u(bc)
bu:kV=base.I64_div_u_s(bu+hA<<16,ag)
fp=base.I32_wrap_i64(kV)
if bd^jG!=0{goto bv
}
fq=0-fp
bw: *_i32(a,uint32(b)+uint32(_consts[170]))=fq
cv=0
jH=base.B2i32(ba<cv)
if ba<cv{goto bx
}
hB=base.I64_extend_i32_u(ba)
by:kW=base.I64_div_u_s(bu+hB<<16,ag)
fr=base.I32_wrap_i64(kW)
if bd^jH!=0{goto bz
}
fs=fr
bA: *_i32(a,uint32(b)+uint32(_consts[169]))=fs
cw=0
jI=base.B2i32(a9<cw)
if a9<cw{goto bB
}
hC=base.I64_extend_i32_u(a9)
bC:kX=base.I64_div_u_s(bu+hC<<16,ag)
ft=base.I32_wrap_i64(kX)
if bd^jI!=0{goto bD
}
fu=ft
bE: *_i32(a,uint32(b)+uint32(_consts[162]))=fu
cx=ct
u:if cx!=0{goto e
}
aB=b+36
if aB==0{goto e
}
if b+6768==0{goto e
}
hD=int64(*_i32(a,uint32(aB)+4))
kY=int64(*_i32(a,uint32(b)+uint32(_consts[169])))
hE=hD*kY
bv=63
bw=32768
bx=16
hF=int64(*_i32(a,uint32(aB)))
kZ=int64(*_i32(a,uint32(b)+uint32(_consts[168])))
hG=hF*kZ
*_i32(a,uint32(aB)+4)=base.I32_wrap_i64(int64(uint64(hE+hE>>(uint(bv)%64)+bw)>>(uint(bx)%64)))+base.I32_wrap_i64(int64(uint64(hG+hG>>(uint(bv)%64)+bw)>>(uint(bx)%64)))
k0=int64(*_i32(a,uint32(b)+uint32(_consts[170])))
hH=hD*k0
k1=int64(*_i32(a,uint32(b)+uint32(_consts[162])))
hI=hF*k1
*_i32(a,uint32(aB))=base.I32_wrap_i64(int64(uint64(hH+hH>>(uint(bv)%64)+bw)>>(uint(bx)%64)))+base.I32_wrap_i64(int64(uint64(hI+hI>>(uint(bv)%64)+bw)>>(uint(bx)%64)))
e:jJ= *_i32(a,uint32(d)+72)
if jJ!=1869968492{cJ=7
goto v
}
jK=int32(*_u8(a,uint32(b)+16))
if jK!=0{goto bF
}
bG:fM= *_i32(a,uint32(b)+72)
*_i32(a,uint32(b)+44)=fM
fN= *_i32(a,uint32(b)+80)
*_i32(a,uint32(b)+48)=fN
*_i32(a,uint32(b)+56)=fN
k2=int64(*_i32(a,uint32(b)+68))
k3=int64(*_i32(a,uint32(d)+40))
hJ=k2*k3
*_i32(a,uint32(b)+52)=fM+base.I32_wrap_i64(int64(uint64(hJ+hJ>>63+32768)>>16))
cz=0
jV=int32(*_u16(a,uint32(d)+110))
if jV==cz{cJ=cz
goto v
}
fO= *_i32(a,uint32(a8)+28)
if fO!=0{goto bH
}
bI:jX= *_i32(a,uint32(b)+uint32(_consts[159]))
if jX!=1{goto bJ
}
fZ= *_i32(a,uint32(b)+44)
f0=32
f1= -64
f2=(fZ+f0)&f1
*_i32(a,uint32(b)+44)=f2
*_i32(a,uint32(d)+144)=f2-fZ
f3= *_i32(a,uint32(b)+52)
f4=(f3+f0)&f1
*_i32(a,uint32(b)+52)=f4
cI=f4-f3
w: *_i32(a,uint32(d)+148)=cI
cJ=cz
v:k4=int64(*_i32(a,uint32(s)+8))
j1= *_i32(a,uint32(d)+44)
j2= *_i32(a,uint32(d)+32)
hK=k4*base.I64_extend_i32_s(j1-j2)
hL=63
hM=32768
hN=16
k5=int64(uint64(hK+hK>>(uint(hL)%64)+hM)>>(uint(hN)%64))
*_u32(a,uint32(b)+uint32(_consts[171]))=uint32(k5)
k6=int64(*_i32(a,uint32(s)+12))
j3= *_i32(a,uint32(d)+48)
j4= *_i32(a,uint32(d)+36)
hO=k6*base.I64_extend_i32_s(j3-j4)
k7=int64(uint64(hO+hO>>(uint(hL)%64)+hM)>>(uint(hN)%64))
*_u32(a,uint32(b)+uint32(_consts[172]))=uint32(k7)
j5=int32(*_u8(a,uint32(b)+16))
if j5!=0{goto bK
}
bL:ge= *_i32(a,uint32(b)+44)
if ge!=0{goto bM
}
bN:cN=H+20
aK=0
if cN==aK{goto x
}
if b+6768==0{goto x
}
cO=int32(*_u16(a,uint32(cN)+2))
if cO==0{goto bO
}
bg= *_i32(a,uint32(cN)+4)
bh= *_i32(a,uint32(bg)+4)
bi= *_i32(a,uint32(bg))
if cO==1{goto bP
}
bj=bg+8
cP=bh
cQ=bi
cR=bh
cS=bi
bQ:bk= *_i32(a,uint32(bj+4))
if cR<bk{goto bR
}
cT=cR
bS:if bk<cP{goto bT
}
cU=cP
bU:bl= *_i32(a,uint32(bj))
if cS<bl{goto bV
}
cV=cS
bW:if bl<cQ{goto bX
}
cW=cQ
bY:gx=bj+8
if uint32(gx)<uint32(bg+cO<<3){bj=gx
cP=cU
cQ=cW
cR=cT
cS=cV
goto bQ
}
cX=cU
cY=cW
cZ=cT
c0=cV
y: *_i32(a,uint32(b)+uint32(_consts[168]))=c0
*_i32(a,uint32(b)+uint32(_consts[162]))=cY
*_i32(a,uint32(b)+uint32(_consts[169]))=cZ
*_i32(a,uint32(b)+uint32(_consts[170]))=cX
x:kg= *_i32(a,uint32(b)+uint32(_consts[162]))
af= -64
c1=kg&af
*_i32(a,uint32(d)+32)=c1
kh= *_i32(a,uint32(b)+uint32(_consts[169]))
gy=63
c2=(kh+gy)&af
*_i32(a,uint32(d)+36)=c2
ki= *_i32(a,uint32(b)+uint32(_consts[170]))
*_i32(a,uint32(d)+28)=c2-ki&af
kj= *_i32(a,uint32(b)+uint32(_consts[168]))
*_i32(a,uint32(d)+24)=(kj+gy)&af-c1
kk= *_i32(a,uint32(b)+uint32(_consts[171]))
*_i32(a,uint32(d)+44)=(kk+c1)&af
kl= *_i32(a,uint32(b)+uint32(_consts[172]))
*_i32(a,uint32(d)+48)=(kl+c2)&af
km= *_i32(a,uint32(b)+uint32(_consts[159]))
if km==1{goto f
}
kn= *_i32(a,uint32(d)+4)
ko=int32(*_u8(a,uint32(kn)+8))
if ko&4==0{goto bZ
}
z: *_i64(a,uint32(d)+144)=0
lg=int64(*_i32(a,uint32(s)+8))
lh=int64(*_i32(a,uint32(d)+40))
h1=lg*lh
c3=base.I32_wrap_i64(int64(uint64(h1+h1>>63+32768)>>16))
A: *_i32(a,uint32(d)+72)=1869968492
gB=32
gC= -64
*_i32(a,uint32(d)+40)=(c3+gB)&gC
li=int64(*_i32(a,uint32(s)+12))
lj=int64(*_i32(a,uint32(d)+52))
h2=li*lj
*_i32(a,uint32(d)+52)=(base.I32_wrap_i64(int64(uint64(h2+h2>>63+32768)>>16))+gB)&gC
o=b
B=cJ
b: *_i32(a,uint32(o)+8)=0
*_i64(a,uint32(o))=0
Fn31377(m,o- -64)
a=m.M
kw=m.ExcPending
if kw!=0{goto a
}
m.G0=o+6816
return B
K:base.Wasm_trap_unreachable()
for{}
L:bF=int32(uint32(l4)>>16)&15
goto N
O:df=Fn31388(m,f,c|4,l0)
a=m.M
ia=m.ExcPending
if ia!=0{goto a
}
if df!=0{o=c
B=df
goto b
}
*_i32(a,uint32(f)+120)=20097
dg= *_i32(a,uint32(c)+4)
*_i32(a,uint32(f)+116)=dg
u=dg
goto P
a:return 0
p: *_i32(a,uint32(dn))=E
e=E
goto k
R:m.T0[du].(func(*base.Module,int32))(m,E)
a=m.M
il=m.ExcPending
if il!=0{goto a
}
goto S
T:dv=0
*_i32(a,uint32(c)+uint32(_consts[162]))=dv
in= *_i32(a,uint32(u)+8)
io=int32(*_u16(a,uint32(in+di)))
dw=io&8191
dx=dh+dw<<2
dy= *_i32(a,uint32(dx))
if dy==dv{dm=dw
dn=dx
goto Q
}
e=dy
goto k
U:m.T0[dz].(func(*base.Module,int32,int32))(m,e,c+6788)
a=m.M
ir=m.ExcPending
if ir!=0{goto a
}
goto V
W:dB=m.T0[dA].(func(*base.Module,int32,int32)int32)(m,c- -64,e)
a=m.M
it=m.ExcPending
if it!=0{goto a
}
if dB!=0{o=c
B=dB
goto b
}
goto X
Y:if 0<=dD{s=e
ae=l3
b=c
a8=v
d=C
t=D
H=L
goto l
}
ix=int32(*_u8(a,uint32(l0)+20))
if ix!=0{s=e
ae=l3
b=c
a8=v
d=C
t=D
H=L
goto l
}
goto Z
m:bP= *_i32(a,uint32(g)+24)
if bP<=0{goto r
}
i0= *_i32(a,uint32(h)+372)
if bP==i0{goto r
}
bQ=bP
goto ae
aa:if aO<=0{goto m
}
iG= *_i32(a,uint32(h)+368)
if aO==iG{goto m
}
goto ab
ac:dI=262144
dJ=iI<<16
if dJ<=dI{goto b0
}
i=dJ
b1:aP= *_i32(a,uint32(w)+48)
bL= *_i32(a,uint32(w)+24)
bM= *_i32(a,uint32(w)+28)
if aO<=0{goto b2
}
gD=base.I64_extend_i32_s(aO<<16)*base.I64_extend_i32_u(bK)
N=base.I32_wrap_i64(int64(uint64(gD>>63+gD+32768)>>16))
b3:if 15<=base.I32_clz(i)^31-base.I32_clz(N){goto b4
}
gE=base.I64_extend_i32_s(N)*base.I64_extend_i32_u(i)
aj=base.I32_wrap_i64(int64(uint64(gE>>63+gE+32768)>>16))
b5:dK=bL<<16
if aj<dK{goto b6
}
dL= *_i32(a,uint32(w)+52)
bN= *_i32(a,uint32(w)+44)
O= *_i32(a,uint32(w)+40)
bO= *_i32(a,uint32(w)+36)
ak= *_i32(a,uint32(w)+32)
dM=ak<<16
if aj<dM{goto b7
}
dN=O<<16
if dN<=aj{goto b8
}
b9:iP=Fn30780(m,dM,i)
a=m.M
if ak==O{goto ca
}
iQ=Fn30762(m,N-iP,bN-bO,O-ak)
a=m.M
iR=Fn30780(m,bO<<16,i)
a=m.M
al=iQ+iR
g:iW=Fn30780(m,al,bK)
a=m.M
dP=iW
goto ad
b0:i=dI
goto b1
b2:N=4915200
goto b3
b4:aj=aP<<16
goto b5
b6:iL=Fn30780(m,bM<<16,i)
a=m.M
al=iL
goto g
B:iV=Fn30780(m,dL<<16,i)
a=m.M
al=iV
goto g
C:iS=Fn30780(m,dO,i)
a=m.M
if O==aP{goto B
}
iT=Fn30762(m,N-iS,dL-bN,aP-O)
a=m.M
iU=Fn30780(m,bN<<16,i)
a=m.M
al=iT+iU
goto g
b8:if aP<<16<=aj{goto B
}
dO=dN
goto C
b7:iM=Fn30780(m,dK,i)
a=m.M
if ak==bL{goto b9
}
iN=Fn30762(m,N-iM,bO-bM,ak-bL)
a=m.M
iO=Fn30780(m,bM<<16,i)
a=m.M
al=iN+iO
goto g
ca:dO=O<<16
goto C
af:dQ=262144
dR=i2<<16
if dR<=dQ{goto cb
}
j=dR
cc:aQ= *_i32(a,uint32(x)+48)
bS= *_i32(a,uint32(x)+24)
bT= *_i32(a,uint32(x)+28)
if bQ<=0{goto cd
}
gG=base.I64_extend_i32_s(bQ<<16)*base.I64_extend_i32_u(bR)
P=base.I32_wrap_i64(int64(uint64(gG>>63+gG+32768)>>16))
ce:if 15<=base.I32_clz(j)^31-base.I32_clz(P){goto cf
}
gH=base.I64_extend_i32_s(P)*base.I64_extend_i32_u(j)
am=base.I32_wrap_i64(int64(uint64(gH>>63+gH+32768)>>16))
cg:dS=bS<<16
if am<dS{goto ch
}
dT= *_i32(a,uint32(x)+52)
bU= *_i32(a,uint32(x)+44)
Q= *_i32(a,uint32(x)+40)
bV= *_i32(a,uint32(x)+36)
an= *_i32(a,uint32(x)+32)
dU=an<<16
if am<dU{goto ci
}
dV=Q<<16
if dV<=am{goto cj
}
ck:i9=Fn30780(m,dU,j)
a=m.M
if an==Q{goto cl
}
ja=Fn30762(m,P-i9,bU-bV,Q-an)
a=m.M
jb=Fn30780(m,bV<<16,j)
a=m.M
ao=ja+jb
h:jg=Fn30780(m,ao,bR)
a=m.M
bW=jg
goto ag
cb:j=dQ
goto cc
cd:P=4915200
goto ce
cf:am=aQ<<16
goto cg
ch:i5=Fn30780(m,bT<<16,j)
a=m.M
ao=i5
goto h
D:jf=Fn30780(m,dT<<16,j)
a=m.M
ao=jf
goto h
E:jc=Fn30780(m,dW,j)
a=m.M
if Q==aQ{goto D
}
jd=Fn30762(m,P-jc,dT-bU,aQ-Q)
a=m.M
je=Fn30780(m,bU<<16,j)
a=m.M
ao=jd+je
goto h
cj:if aQ<<16<=am{goto D
}
dW=dV
goto E
ci:i6=Fn30780(m,dS,j)
a=m.M
if an==bS{goto ck
}
i7=Fn30762(m,P-i6,bV-bT,an-bS)
a=m.M
i8=Fn30780(m,bT<<16,j)
a=m.M
ao=i7+i8
goto h
cl:dW=Q<<16
goto E
ah:bm=0-gJ
goto ai
aj:bZ=2147483647
goto am
ak:gL=0-gK
goto al
an:dY=bY-bZ
goto ao
ap:if aU==0{goto c
}
jm= *_i32(a,uint32(r)+12)
bn=0
b0=dZ
S= -1
cm:T=int32(*_u16(a,uint32(jm+b0<<1)))
if T<=S{aL=bn
goto F
}
d4=R+T<<3
d5= *_i32(a,uint32(d4))
d6= *_i32(a,uint32(d4)+4)
if(T-S)&1==0{goto cn
}
d7=S+1
d8=R+d7<<3
d9= *_i32(a,uint32(d8)+4)
ea= *_i32(a,uint32(d8))
eb=ea
c4=(base.I64_extend_i32_s(d9)-base.I64_extend_i32_s(d6))*(base.I64_extend_i32_s(ea)+base.I64_extend_i32_s(d5))+bn
ec=d9
b1=d7
co:if S==T-1{aL=c4
goto F
}
U=R+12+b1<<3
ed=eb
gM=c4
ee=ec
ef=T-b1
cp:eg=4
gN=int64(*_i32(a,uint32(U-eg)))
eh= *_i32(a,uint32(U+eg))
ei= *_i32(a,uint32(U+8))
gO=int64(*_i32(a,uint32(U)))
gP=(gN+base.I64_extend_i32_s(eh))*(base.I64_extend_i32_s(ei)-gO)+((base.I64_extend_i32_s(ed)+gN)*(gO-base.I64_extend_i32_s(ee))+gM)
ej=ef-2
if ej!=0{U=U+16
ed=eh
gM=gP
ee=ei
ef=ej
goto cp
}
aL=gP
F:ek=b0+1
if ek!=aU{bn=aL
b0=ek
S=T
goto cm
}
if 0<aL{aV=0
goto ar
}
if aL!=0{goto aq
}
goto c
cn:eb=d5
c4=bn
ec=d6
b1=S
goto co
as:gQ=0-c5
goto at
au:gR=0-c6
goto av
ay:en=3
eo=R+y<<(uint(en)%32)
jq= *_i32(a,uint32(eo))
ep=R+W<<(uint(en)%32)
jr= *_i32(a,uint32(ep))
*_i32(a,uint32(k)+8)=jq-jr
js= *_i32(a,uint32(eo)+4)
jt= *_i32(a,uint32(ep)+4)
*_i32(a,uint32(k)+12)=js-jt
Z=k+8
aa= *_i32(a,uint32(Z)+4)
eq=aa>>31
ab=aa^eq-eq
av= *_i32(a,uint32(Z))
if av==0{goto cq
}
es=av>>31
ac=av^es-es
if aa==0{goto cr
}
eu=1
if uint32(ab)<uint32(ac){goto cs
}
aX=ab+int32(uint32(ac)>>(uint(eu)%32))
ct:ev=base.I32_clz(aX)
if uint32(aX)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(ev)%32))){goto cu
}
ew= -16
cv:z=ew+ev
if 0<z{goto cw
}
b3=0-z
a0=int32(uint32(ac)>>(uint(b3)%32))
a1=int32(uint32(ab)>>(uint(b3)%32))
ez=int32(uint32(aX)>>(uint(b3)%32))
cx:aw=65536-ez
cy:b4=16
ax=aw*a0>>(uint(b4)%32)+a0
ay=aw*a1>>(uint(b4)%32)+a1
ju=base.I32_div_s(ax*ax+ay*ay,int32(-512))
eA=(aw>>8+256)*ju
if 65535<eA{aw=int32(uint32(eA)>>(uint(b4)%32))+aw
goto cy
}
eB=0
if aa<eB{goto cz
}
eC=ay
cA: *_i32(a,uint32(Z)+4)=eC
eD=0
if av<eD{goto cB
}
eE=ax
cC: *_i32(a,uint32(Z))=eE
eF=65536
jv=base.I32_div_s(a0*ax+a1*ay,eF)
eG=jv+eF
if 0<z{goto cD
}
ad=eG<<(uint(0-z)%32)
i:if ad!=0{a2=ad
goto az
}
a7=W
e9=X
fa=aq
fb=ar
cj=Y
fc=as
fd=at
fe=au
goto bj
cq:if aa==0{goto cE
}
if aa<0{goto cF
}
er=65536
cG: *_i32(a,uint32(Z)+4)=er
ad=ab
goto i
cE:ad=0
goto i
cF:er= -65536
goto cG
cr:if av<0{goto cH
}
et=65536
cI: *_i32(a,uint32(Z))=et
ad=ac
goto i
cH:et= -65536
goto cI
cs:aX=int32(uint32(ab)>>(uint(eu)%32))+ac
goto ct
cu:ew= -15
goto cv
cw:aY=ac<<(uint(z)%32)
aZ=ab<<(uint(z)%32)
ex=1
if uint32(aZ)<uint32(aY){goto cJ
}
ey=int32(int64(int32(uint32(aY)>>(uint(ex)%32)))+int64(aZ))
cK:a0=aY
a1=aZ
ez=ey
goto cx
cJ:ey=int32(int64(aY)+int64(int32(uint32(aZ)>>(uint(ex)%32))))
goto cK
cz:eC=eB-ay
goto cA
cB:eE=eD-ax
goto cC
cD:eH=1
ad=int32(uint32(int32(int64(eG)+int64(eH<<(uint(z-eH)%32))))>>(uint(z)%32))
goto i
aA:jw= *_i32(a,uint32(k)+8)
jx= *_i32(a,uint32(k)+12)
e3=jw
e4=Y
e5=as
e6=at
e7=au
e8=jx
goto bi
aB:eI=W
eJ=X
eK=aq
eL=ar
goto aC
aD:F=0-eO
goto aE
aF:p=eP-eR
goto aG
aH:A=X
goto aI
aJ:b7=0
g8=base.I64_extend_i32_s(F)
jy=base.B2i32(F<b7)
if F<b7{goto cL
}
g9=g8
cM:kH=base.I64_div_u_s(g9*gR+int64(uint64(aM)>>1),aM)
eT=base.I32_wrap_i64(kH)
if jy^jo!=0{goto cN
}
eU=eT
cO:cb=eU
goto aY
cL:g9=0-g8
goto cM
cN:eU=b7-eT
goto cO
aK:bp=0-bo
goto aL
aM:b8=2147483647
goto aR
aN:hb=0-ha
goto aO
aP:hc=0-c7
goto aQ
aS:ca=b9-eV
goto aT
aU:eW=b9-ca
goto aV
aW:eX=a3-b8
goto aX
aZ:G=eQ
goto a0
a1:cc=0
he=base.I64_extend_i32_s(G)
jA=base.B2i32(G<cc)
if G<cc{goto cP
}
hf=he
cQ:kJ=base.I64_div_u_s(hf*gQ+int64(uint64(aM)>>1),aM)
eY=base.I32_wrap_i64(kJ)
if jA^jn!=0{goto cR
}
eZ=eY
cS:cg=cb
ch=eZ
goto t
cP:hf=0-he
goto cQ
cR:eZ=cc-eY
goto cS
a2:bq=0-bo
goto a3
a4:cd=2147483647
goto a9
a5:hh=0-hg
goto a6
a7:hi=0-c7
goto a8
ba:cf=ce-e0
goto bb
bc:e1=ce-cf
goto bd
be:e2=a4-cd
goto bf
bg:a5=W
cT:a6=R+a5<<3
jC= *_i32(a,uint32(a6))
*_i32(a,uint32(a6))=cg+d3+jC
jD= *_i32(a,uint32(a6)+4)
*_i32(a,uint32(a6)+4)=ch+d2+jD
if a5<ap{goto cU
}
ci=aW
cV:if ci!=y{a5=ci
goto cT
}
goto bh
cU:ci=a5+1
goto cV
bk:ck=y+1
goto bl
bn:ag=0-hy
goto bo
bp:hz=0-hv
goto bq
br:fo=fn
goto bs
bt:hA=0-hw
goto bu
bv:fq=fp
goto bw
bx:hB=0-hq
goto by
bz:fs=cv-fr
goto bA
bB:hC=0-hp
goto bC
bD:fu=cw-ft
goto bE
bF:cy=d+108
aC= *_i32(a,uint32(b)+36)
aD= *_i32(a,uint32(b)+40)
if cy==0{goto n
}
be=int32(*_u16(a,uint32(cy)+2))
if be==0{goto n
}
fv=be&3
fw= *_i32(a,uint32(cy)+4)
if 4<=uint32(be){goto cW
}
fI=fw
cX:aE=fI
fJ=0
cY:jT= *_i32(a,uint32(aE))
*_i32(a,uint32(aE))=jT+aC
fK=aE+4
jU= *_i32(a,uint32(fK))
*_i32(a,uint32(fK))=jU+aD
fL=fJ+1
if fL&65535!=fv{aE=aE+8
fJ=fL
goto cY
}
n:goto bG
cW:l=fw
fx=0
cZ:jL= *_i32(a,uint32(l))
*_i32(a,uint32(l))=jL+aC
fy=4
fz=l+fy
jM= *_i32(a,uint32(fz))
*_i32(a,uint32(fz))=jM+aD
fA=l+8
jN= *_i32(a,uint32(fA))
*_i32(a,uint32(fA))=jN+aC
fB=l+12
jO= *_i32(a,uint32(fB))
*_i32(a,uint32(fB))=jO+aD
fC=l+16
jP= *_i32(a,uint32(fC))
*_i32(a,uint32(fC))=jP+aC
fD=l+20
jQ= *_i32(a,uint32(fD))
*_i32(a,uint32(fD))=jQ+aD
fE=l+24
jR= *_i32(a,uint32(fE))
*_i32(a,uint32(fE))=jR+aC
fF=l+28
jS= *_i32(a,uint32(fF))
*_i32(a,uint32(fF))=jS+aD
fG=l+32
fH=fx+fy
if fH&65535!=be&65532{l=fG
fx=fH
goto cZ
}
if fv==0{goto n
}
fI=fG
goto cX
bH:fP=m.T0[fO].(func(*base.Module,int32,int32,int32,int32)int32)(m,ae,b- -64,H+20,s)
a=m.M
jW=m.ExcPending
if jW!=0{goto a
}
if fP!=0{o=b
B=fP
goto b
}
goto bI
G:f5= *_i32(a,uint32(b)+44)
f6=32
f7= -64
f8=(f5+f6)&f7
*_i32(a,uint32(b)+44)=f8
*_i32(a,uint32(d)+144)=f8-f5
f9=(cH+f6)&f7
*_i32(a,uint32(b)+52)=f9
cI=f9-cH
goto w
bJ:fQ= *_i32(a,uint32(b)+128)
if uint32(fQ)<=1{goto c0
}
fR= *_i32(a,uint32(b)+52)
jZ=int32(*_u8(a,uint32(b)+2812))
if jZ&4!=0{cH=fR
goto G
}
cA= *_i32(a,uint32(b)+136)
fS= *_i32(a,uint32(cA)+8)
cB= *_i32(a,uint32(cA)+4)
fT=fS-cB
if cB<24{goto c1
}
cC=fT
c2:aF=(cC+32)& -64
*_i32(a,uint32(b)+44)=aF
fU=cA+fQ*44
fV= *_i32(a,uint32(fU-36))
j0= *_i32(a,uint32(fU-40))
cD=fR-j0
fW=fV+cD
if cD<24{goto c3
}
cE=fW
c4:aG=(cE+32)& -64
*_i32(a,uint32(b)+52)=aG
if cB<=0{cF=aF
goto H
}
if aF<fS{cF=aF
goto H
}
fX=aF+ -64
*_i32(a,uint32(b)+44)=fX
cF=fX
H:if fV<aG{cG=aG
goto I
}
if cD<=0{cG=aG
goto I
}
fY=aG- -64
*_i32(a,uint32(b)+52)=fY
cG=fY
I: *_i32(a,uint32(d)+144)=cF-cC
cI=cG-cE
goto w
c0:jY= *_i32(a,uint32(b)+52)
cH=jY
goto G
c1:cC=fT-8
goto c2
c3:cE=fW+8
goto c4
bK:ga=20
cK=H+ga
q=b+ga
if cK==0{goto j
}
if q==0{goto j
}
cL= *_i32(a,uint32(cK)+4)
if cL==0{goto j
}
gb=int32(*_u16(a,uint32(cK)+2))
if gb==0{goto j
}
k8=int64(*_i32(a,uint32(q)+12))
k9=int64(*_i32(a,uint32(q)+8))
la=int64(*_i32(a,uint32(q)+4))
lb=int64(*_i32(a,uint32(q)))
aH=cL
c5:gc=aH+4
hP=int64(*_i32(a,uint32(gc)))
hQ=k8*hP
by=63
bz=32768
bA=16
hR=int64(*_i32(a,uint32(aH)))
hS=k9*hR
*_i32(a,uint32(gc))=base.I32_wrap_i64(int64(uint64(hQ+hQ>>(uint(by)%64)+bz)>>(uint(bA)%64)))+base.I32_wrap_i64(int64(uint64(hS+hS>>(uint(by)%64)+bz)>>(uint(bA)%64)))
hT=hP*la
hU=hR*lb
*_i32(a,uint32(aH))=base.I32_wrap_i64(int64(uint64(hT+hT>>(uint(by)%64)+bz)>>(uint(bA)%64)))+base.I32_wrap_i64(int64(uint64(hU+hU>>(uint(by)%64)+bz)>>(uint(bA)%64)))
gd=aH+8
if uint32(gd)<uint32(cL+gb<<3){aH=gd
goto c5
}
j:if b+6760==0{goto J
}
if q==0{goto J
}
hV=int64(*_i32(a,uint32(b)+uint32(_consts[172])))
lc=int64(*_i32(a,uint32(q)+12))
hW=hV*lc
bB=63
bC=32768
bD=16
hX=int64(*_i32(a,uint32(b)+uint32(_consts[171])))
ld=int64(*_i32(a,uint32(q)+8))
hY=hX*ld
*_i32(a,uint32(b)+uint32(_consts[172]))=base.I32_wrap_i64(int64(uint64(hW+hW>>(uint(bB)%64)+bC)>>(uint(bD)%64)))+base.I32_wrap_i64(int64(uint64(hY+hY>>(uint(bB)%64)+bC)>>(uint(bD)%64)))
le=int64(*_i32(a,uint32(q)+4))
hZ=hV*le
lf=int64(*_i32(a,uint32(q)))
h0=hX*lf
*_i32(a,uint32(b)+uint32(_consts[171]))=base.I32_wrap_i64(int64(uint64(hZ+hZ>>(uint(bB)%64)+bC)>>(uint(bD)%64)))+base.I32_wrap_i64(int64(uint64(h0+h0>>(uint(bB)%64)+bC)>>(uint(bD)%64)))
J:goto bL
bM:cM=H+20
I=0
aI=I-ge
if cM==I{goto o
}
bf=int32(*_u16(a,uint32(cM)+2))
if bf==0{goto o
}
gf=bf&3
gg= *_i32(a,uint32(cM)+4)
if 4<=uint32(bf){goto c6
}
gt=gg
c7:aJ=gt
gu=0
c8:ke= *_i32(a,uint32(aJ))
*_i32(a,uint32(aJ))=ke+aI
gv=aJ+4
kf= *_i32(a,uint32(gv))
*_i32(a,uint32(gv))=kf+I
gw=gu+1
if gw&65535!=gf{aJ=aJ+8
gu=gw
goto c8
}
o:goto bN
c6:n=gg
gh=0
c9:j6= *_i32(a,uint32(n))
*_i32(a,uint32(n))=j6+aI
gi=4
gj=n+gi
j7= *_i32(a,uint32(gj))
*_i32(a,uint32(gj))=j7+I
gk=n+8
j8= *_i32(a,uint32(gk))
*_i32(a,uint32(gk))=j8+aI
gl=n+12
j9= *_i32(a,uint32(gl))
*_i32(a,uint32(gl))=j9+I
gm=n+16
ka= *_i32(a,uint32(gm))
*_i32(a,uint32(gm))=ka+aI
gn=n+20
kb= *_i32(a,uint32(gn))
*_i32(a,uint32(gn))=kb+I
gp=n+24
kc= *_i32(a,uint32(gp))
*_i32(a,uint32(gp))=kc+aI
gq=n+28
kd= *_i32(a,uint32(gq))
*_i32(a,uint32(gq))=kd+I
gr=n+32
gs=gh+gi
if gs&65535!=bf&65532{n=gr
gh=gs
goto c9
}
if gf==0{goto o
}
gt=gr
goto c7
bO:cX=aK
cY=aK
cZ=aK
c0=aK
goto y
bP:cX=bh
cY=bi
cZ=bh
c0=bi
goto y
bR:cT=bk
goto bS
bT:cU=bk
goto bU
bV:cV=bl
goto bW
bX:cW=bl
goto bY
f:gA=0
kt= *_i32(a,uint32(d)+40)
if kt==gA{c3=gA
goto A
}
ku= *_i32(a,uint32(b)+52)
kv= *_i32(a,uint32(b)+44)
c3=ku-kv
goto A
bZ:gz= *_i32(a,uint32(b)+4)
kp= *_i32(a,uint32(gz)+4)
if uint32(kp)<=uint32(ae){goto f
}
kq= *_i32(a,uint32(gz)+8)
kr=int32(*_i16(a,uint32(kq+ae<<1)))
if 0<=kr{goto f
}
ks=int32(*_u8(a,uint32(s)+32))
if ks==0{goto f
}
goto z
goto z
}
func Fn37864(m*base.Module,l0 float64,l1 int32)int32{a:=m.M
var bi,ew,g,bj,l,bk,ap,bl,f,P,ex,b,bm,bn,bo,v int32
var w,j,x,bp,aq,bq,br,Q,ar,R,bs,ey,ez,S,as,bt int32
var eA,d,at,bu,y,au,bv,T,U,bw,bx,by,av,aw,bz,bA int32
var bB,bC,bD,c,bE,bF,V,W,bG,bH,X,bI,bJ,bK,bL,bM int32
var bN,z,A,ax,eB,bO,bP,bQ,bR,eC,ay,Y,az,bS,Z,B int32
var bT,bU,bV,bW,bX,bY,bZ,b0,aA,b1,aB,b2,b3,b4,b5,b6 int32
var aa,b7,b8,eD,aC,b9,ca,cb,cc,cd,C,r,D,ce,cf,cg int32
var s,ch,ci,cj,eE,aD,eF,eG,eH,aE,ck,cl,cm,cn,aF,co int32
var cp,eI,cq,cr,cs,aG,ct,cu,cv,cw,eJ,aH,cx,aI,eK,aJ int32
var aK,cy,ab,eL,cz,ac,ad,cA,cB,cC,aL,aM,cD,k,cE,cF int32
var cG,cH,E,cI,cJ,aN,cK,e,h,cL,cM,cN,cO,F,eM,ae int32
var af,ag,cP,eN,cQ,eO,cR,ah,ai,aO,aj,cS,cT,cU,aP,o int32
var cV,ak,aQ,cW,al,cX,cY,cZ,aR,c0,c1,c2,c3,c4,aS,t int32
var c5,c6,c7,c8,u,aT,c9,da,aU,db,dc,dd,i int32
var p int64
var de,df,dg,dh,di,dj,dk,dl,dm,dn,do,dp,dq,dr,ds,dt float64
var du,dv,dw,dx,dy,dz,dA,dB,q,am,dC,aV,dD,G,dE,aW float64
var dF,aX,dG,dH,aY,aZ,a0,dI,dJ,dK,dL,dM,dN,eP,dO,dP float64
var dQ,dR,dS,eQ,eR,eS,eT,a1,dT,eU,eV,a2,a3,a4,dU,dV float64
var dW,eW,dX,dY,eX,a5,a6,dZ,eY,H,d0,d1,I,d2,d3,J float64
var d4,a7,d5,d6,K,n,d7,d8,eZ,e0,e1,e2,a8,d9,e3,e4 float64
var a9,ea,eb,L,an,ba,ec,ed,N,bb,ee,bc,ef,eg,eh,e5 float64
var e6,e7,e8,e9,fa,fb,fc,bd,ei,ej,fd,fe,ek,be,el,ff float64
var em,bf,en,fg,fh,fi,fj,eo,O,ep,fk,bg,eq,fl,fm,fn float64
var fo,bh,er,es,fp,et,ao,eu,ev,fq,fr float64
bi=0
ew=m.G0
g=ew-48
m.G0=g
p=base.I64_reinterpret_f64(l0)
bj=base.I32_wrap_i64(int64(uint64(p)>>32))
l=bj&2147483647
if uint32(l)<=1074752122{goto t
}
if uint32(l)<=1075594811{goto u
}
if 1094263290<uint32(l){goto v
}
g:q=base.F64_add(base.F64_add(base.F64_mul(l0,float64(0.6366197723675814)),float64(6.755399441055744e+15)),float64(-6.755399441055744e+15))
am=base.F64_add(l0,base.F64_mul(q,float64(-1.5707963267341256)))
dC=base.F64_mul(q,float64(6.077100506506192e-11))
aV=base.F64_sub(am,dC)
*_f64(a,uint32(l1))=aV
bk=int32(uint32(l)>>20)
if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aV))>>52))&2047<17{aY=aV
aZ=am
a0=dC
goto i
}
dD=base.F64_mul(q,float64(6.077100506303966e-11))
G=base.F64_sub(am,dD)
dE=base.F64_sub(base.F64_mul(q,float64(2.0222662487959506e-21)),base.F64_sub(base.F64_sub(am,G),dD))
aW=base.F64_sub(G,dE)
*_f64(a,uint32(l1))=aW
if bk-base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(aW))>>52))&2047<50{goto w
}
dF=base.F64_mul(q,float64(2.0222662487111665e-21))
aX=base.F64_sub(G,dF)
dG=base.F64_sub(base.F64_mul(q,float64(8.4784276603689e-32)),base.F64_sub(base.F64_sub(G,aX),dF))
dH=base.F64_sub(aX,dG)
*_f64(a,uint32(l1))=dH
aY=dH
aZ=aX
a0=dG
i: *_f64(a,uint32(l1)+8)=base.F64_sub(base.F64_sub(aZ,aY),a0)
i=base.I32_trunc_sat_f64_s(q)
a:m.G0=g+48
return i
v:if 2146435072<=uint32(l){goto x
}
dJ=base.F64_reinterpret_i64(p&4503599627370495|4710765210229538816)
dK=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dJ))
*_f64(a,uint32(g)+16)=dK
dL=float64(1.6777216e+07)
dM=base.F64_mul(base.F64_sub(dJ,dK),dL)
dN=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(dM))
*_f64(a,uint32(g)+24)=dN
*_f64(a,uint32(g)+32)=base.F64_mul(base.F64_sub(dM,dN),dL)
ap=g+32
bl=4
y:f=bl-1
eP= *_f64(a,uint32(ap))
if base.F64_eq(eP,float64(0))!=0{ap=ap-8
bl=f
goto y
}
P=g+16
ex=m.G0
b=ex-560
m.G0=b
bm=int32(uint32(l)>>20)-1046
bn=base.I32_div_s(bm-3,int32(24))
bo=0
if bo<bn{goto z
}
v=bo
A:w=bm+v*-24
j= *(*int32)(unsafe.Add(a,_consts[173]))
x=f-1
bp=j+x
if bp<0{goto j
}
aq=v-x
if bp!=0{goto B
}
as=aq
bt=bi
C:if as<0{goto D
}
eA= *_i32(a,uint32(as<<2)+uint32(_consts[174]))
dQ=base.F64_convert_i32_s(eA)
E: *_f64(a,uint32(b+320+bt<<3))=dQ
j:d=w-24
at=0
if at<j{goto F
}
bu=at
G:y=at
au=f<<3+b+304
H:if f<=0{goto I
}
bv=0
dR=float64(0)
if x!=0{goto J
}
dT=dR
aw=bv
K:bz=3
eU= *_f64(a,uint32(P+aw<<(uint(bz)%32)))
eV= *_f64(a,uint32(b+320+(y+x-aw)<<(uint(bz)%32)))
a2=base.F64_add(base.F64_mul(eU,eV),dT)
k: *_f64(a,uint32(b+y<<3))=a2
if y!=bu{y=y+1
au=au+8
goto H
}
bA=1
bB=48-w
bC=b+476
bD=2
c=j
L:bE=c<<3
a3= *_f64(a,uint32(b+bE))
if c<=0{H=a3
goto l
}
bF=0
if c==1{goto M
}
a4=a3
V=bE+(b-16)
W=b+480
bG=bF
N:dU=float64(5.960464477539063e-08)
dV=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a4,dU)))
dW=float64(-1.6777216e+07)
*_i32(a,uint32(W))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dV,dW),a4))
bH=8
eW= *_f64(a,uint32(V+bH))
dX=base.F64_add(eW,dV)
dY=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dX,dU)))
*_i32(a,uint32(W+4))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dY,dW),dX))
eX= *_f64(a,uint32(V))
a5=base.F64_add(eX,dY)
X=bG+2
if c&2147483646!=X{a4=a5
V=V-16
W=W+bH
bG=X
goto N
}
if c&1==0{H=a5
goto l
}
a6=a5
bI=X
bJ=c-X
O:dZ=base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(a6,float64(5.960464477539063e-08))))
*_i32(a,uint32(b+480+bI<<2))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(dZ,float64(-1.6777216e+07)),a6))
eY= *_f64(a,uint32(b+bJ<<3-8))
H=base.F64_add(eY,dZ)
l:if 1024<=d{goto P
}
if-1023<d{I=H
z=d
goto b
}
d1=base.F64_mul(H,float64(2.004168360008973e-292))
if 4294965304<uint32(d){goto Q
}
bM= -2960
if uint32(d)<=uint32(bM){goto R
}
bN=d
S:I=base.F64_mul(d1,float64(2.004168360008973e-292))
z=bN+1938
b:d2=base.F64_mul(I,base.F64_reinterpret_i64(base.I64_extend_i32_u(z+1023)<<52))
d3=base.F64_add(base.F64_mul(base.F64_floor(base.F64_mul(d2,float64(0.125))),float64(-8)),d2)
A=base.I32_trunc_sat_f64_s(d3)
J=base.F64_sub(d3,base.F64_convert_i32_s(A))
ax=0
eB=base.B2i32(d<=ax)
if eB==ax{goto T
}
if d!=0{goto U
}
eC= *_i32(a,uint32(c<<2+b+476))
ay=A
Y=eC>>23
V:if Y<=0{n=J
r=Y
D=ay
goto c
}
az=Y
bS=ay
W:if c<=0{aa=1
goto h
}
Z=0
if c!=1{goto X
}
b2=Z
b3=Z
Y:b4=b+480+b2<<2
b5= *_i32(a,uint32(b4))
if b3!=0{goto Z
}
if b5==0{aa=1
goto h
}
b6=16777216
aa: *_i32(a,uint32(b4))=b6-b5
aa=0
h:if d<=ax{goto m
}
switch d-bA{case 0:b7=8388607
goto n
case 1:goto ab
default:}
m:aC=bS+1
if az!=2{n=J
r=az
D=aC
goto c
}
d4=base.F64_sub(float64(1),J)
b9=2
if aa!=0{n=d4
r=b9
D=aC
goto c
}
a7=float64(1)
if 1024<=d{goto ac
}
if-1023<d{K=a7
C=d
goto d
}
d6=base.F64_mul(a7,float64(2.004168360008973e-292))
if 4294965304<uint32(d){goto ad
}
cc= -2960
if uint32(d)<=uint32(cc){goto ae
}
cd=d
af:K=base.F64_mul(d6,float64(2.004168360008973e-292))
C=cd+1938
d:n=base.F64_sub(d4,base.F64_mul(K,base.F64_reinterpret_i64(base.I64_extend_i32_u(C+1023)<<52)))
r=b9
D=aC
c:if base.F64_eq(n,float64(0))!=0{goto ag
}
k=24-w
if 1024<=k{goto ah
}
if-1023<k{L=n
E=k
goto e
}
eb=base.F64_mul(n,float64(2.004168360008973e-292))
if 4294965304<uint32(k){goto ai
}
cG= -2960
if uint32(k)<=uint32(cG){goto aj
}
cH=k
ak:L=base.F64_mul(eb,float64(2.004168360008973e-292))
E=cH+1938
e:an=base.F64_mul(L,base.F64_reinterpret_i64(base.I64_extend_i32_u(E+1023)<<52))
if base.F64_ge(an,float64(1.6777216e+07))!=0{goto al
}
cJ=base.I32_trunc_sat_f64_s(an)
aN=c
cK=d
am: *_i32(a,uint32(b+480+aN<<2))=cJ
e=aN
h=cK
an:if 0<=e{goto ao
}
ap:if e<0{goto aq
}
cZ=(e+1)&3
if cZ==0{goto ar
}
el=float64(0)
aR=b+160+e<<3
c0=e
c1=cZ
as:c2=1
c3=c0-c2
ff= *_f64(a,uint32(aR))
em=base.F64_add(el,ff)
c4=c1-c2
if c4!=0{el=em
aR=aR-8
c0=c3
c1=c4
goto as
}
bf=em
aS=c3
at:if uint32(e)<3{O=bf
goto o
}
en=bf
t=aS<<3+b+136
c5=aS+1
au:fg= *_f64(a,uint32(t+24))
fh= *_f64(a,uint32(t+16))
fi= *_f64(a,uint32(t+8))
fj= *_f64(a,uint32(t))
eo=base.F64_add(base.F64_add(base.F64_add(base.F64_add(en,fg),fh),fi),fj)
c6=c5-4
if c6!=0{en=eo
t=t-32
c5=c6
goto au
}
O=eo
o:if r!=0{goto av
}
ep=O
aw: *_f64(a,uint32(g))=ep
fk= *_f64(a,uint32(b)+160)
bg=base.F64_sub(fk,O)
if e<=0{ao=bg
goto p
}
c7=3
c8=e&c7
if uint32(c7)<=uint32(e-1){goto ax
}
er=bg
da=1
ay:es=er
aU=b+160+da<<3
db=c8
az:fp= *_f64(a,uint32(aU))
et=base.F64_add(es,fp)
dc=db-1
if dc!=0{es=et
aU=aU+8
db=dc
goto az
}
ao=et
p:if r!=0{goto aA
}
eu=ao
aB: *_f64(a,uint32(g)+8)=eu
m.G0=b+560
dd=D&7
ev= *_f64(a,uint32(g))
if p<0{goto aC
}
*_f64(a,uint32(l1))=ev
fr= *_f64(a,uint32(g)+8)
*_f64(a,uint32(l1)+8)=fr
i=dd
goto a
t:if bj&1048575==598523{goto g
}
if uint32(l)<=1073928572{goto aD
}
if 0<=p{goto aE
}
dn=base.F64_add(l0,float64(3.1415926534682512))
do=float64(1.2154201013012384e-10)
dp=base.F64_add(dn,do)
*_f64(a,uint32(l1))=dp
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dn,dp),do)
i= -2
goto a
aD:if!(0<=p){dh=base.F64_add(l0,float64(1.5707963267341256))
di=float64(6.077100506506192e-11)
dj=base.F64_add(dh,di)
*_f64(a,uint32(l1))=dj
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dh,dj),di)
i= -1
goto a
}
de=base.F64_add(l0,float64(-1.5707963267341256))
df=float64(-6.077100506506192e-11)
dg=base.F64_add(de,df)
*_f64(a,uint32(l1))=dg
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(de,dg),df)
i=1
goto a
aE:dk=base.F64_add(l0,float64(-3.1415926534682512))
dl=float64(-1.2154201013012384e-10)
dm=base.F64_add(dk,dl)
*_f64(a,uint32(l1))=dm
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dk,dm),dl)
i=2
goto a
u:if uint32(l)<=1075183036{goto aF
}
if l==1075388923{goto g
}
if 0<=p{goto aG
}
dz=base.F64_add(l0,float64(6.2831853069365025))
dA=float64(2.430840202602477e-10)
dB=base.F64_add(dz,dA)
*_f64(a,uint32(l1))=dB
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dz,dB),dA)
i= -4
goto a
aF:if l==1074977148{goto g
}
if!(0<=p){dt=base.F64_add(l0,float64(4.712388980202377))
du=float64(1.8231301519518578e-10)
dv=base.F64_add(dt,du)
*_f64(a,uint32(l1))=dv
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dt,dv),du)
i= -3
goto a
}
dq=base.F64_add(l0,float64(-4.712388980202377))
dr=float64(-1.8231301519518578e-10)
ds=base.F64_add(dq,dr)
*_f64(a,uint32(l1))=ds
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dq,ds),dr)
i=3
goto a
aG:dw=base.F64_add(l0,float64(-6.2831853069365025))
dx=float64(-2.430840202602477e-10)
dy=base.F64_add(dw,dx)
*_f64(a,uint32(l1))=dy
*_f64(a,uint32(l1)+8)=base.F64_add(base.F64_sub(dw,dy),dx)
i=4
goto a
w:aY=aW
aZ=G
a0=dE
goto i
x:dI=base.F64_sub(l0,l0)
*_f64(a,uint32(l1))=dI
*_f64(a,uint32(l1)+8)=dI
i=0
goto a
z:v=bn
goto A
B:bq=f+j
br=2
Q=b+320
ar=bi
R=v<<(uint(br)%32)-f<<(uint(br)%32)+26937480
aH:bs=aq+ar
if 0<=bs{goto aI
}
dO=float64(0)
aJ: *_f64(a,uint32(Q))=dO
if-1<=bs{goto aK
}
dP=float64(0)
aL: *_f64(a,uint32(Q+8))=dP
S=ar+2
if bq&-2!=S{Q=Q+16
ar=S
R=R+8
goto aH
}
if bq&1==0{goto j
}
as=aq+S
bt=S
goto C
aI:ey= *_i32(a,uint32(R-4))
dO=base.F64_convert_i32_s(ey)
goto aJ
aK:ez= *_i32(a,uint32(R))
dP=base.F64_convert_i32_s(ez)
goto aL
D:dQ=float64(0)
goto E
F:bu=j
goto G
I:a2=float64(0)
goto k
J:dS=dR
T=au
U=P
bw=bv
aM:bx=8
eQ= *_f64(a,uint32(U+bx))
eR= *_f64(a,uint32(T))
eS= *_f64(a,uint32(U))
eT= *_f64(a,uint32(T+bx))
a1=base.F64_add(base.F64_mul(eQ,eR),base.F64_add(base.F64_mul(eS,eT),dS))
by=16
av=bw+2
if f&2147483646!=av{dS=a1
T=T-by
U=U+by
bw=av
goto aM
}
if f&1==0{a2=a1
goto k
}
dT=a1
aw=av
goto K
M:a6=a3
bI=bF
bJ=c
goto O
P:d0=base.F64_mul(H,float64(8.98846567431158e+307))
if uint32(d)<2047{goto aN
}
bK=3069
if uint32(bK)<=uint32(d){goto aO
}
bL=d
aP:I=base.F64_mul(d0,float64(8.98846567431158e+307))
z=bL-2046
goto b
aN:I=d0
z=d-1023
goto b
aO:bL=bK
goto aP
Q:I=d1
z=d+969
goto b
R:bN=bM
goto S
U:if base.F64_ge(J,float64(0.5))!=0{az=2
bS=A
goto W
}
n=J
r=0
D=A
goto c
T:bO=c<<2+b+476
bP= *_i32(a,uint32(bO))
bQ=bP>>(uint(bB)%32)
bR=bP-bQ<<(uint(bB)%32)
*_i32(a,uint32(bO))=bR
ay=bQ+A
Y=bR>>(uint(47-w)%32)
goto V
X:B=b+480
bT=Z
bU=Z
aQ:bV= *_i32(a,uint32(B))
if bU!=0{goto aR
}
if bV==0{goto aS
}
bW=16777216
aT: *_i32(a,uint32(B))=bW-bV
bX=0
aU:bY=B+4
bZ= *_i32(a,uint32(bY))
if bX!=0{goto aV
}
b0=16777215
aW: *_i32(a,uint32(bY))=b0-bZ
aA=1
b1=0
aX:aB=bT+2
if c&2147483646!=aB{B=B+8
bT=aB
bU=aA
goto aQ
}
if c&1==0{aa=b1
goto h
}
b2=aB
b3=aA
goto Y
aS:bX=1
goto aU
aR:bW=16777215
goto aT
aY:aA=0
b1=1
goto aX
aV:if bZ==0{goto aY
}
b0=16777216
goto aW
Z:b6=16777215
goto aa
n:b8=c<<2+b+476
eD= *_i32(a,uint32(b8))
*_i32(a,uint32(b8))=eD&b7
goto m
ab:b7=4194303
goto n
ac:d5=base.F64_mul(a7,float64(8.98846567431158e+307))
if uint32(d)<2047{goto aZ
}
ca=3069
if uint32(ca)<=uint32(d){goto a0
}
cb=d
a1:K=base.F64_mul(d5,float64(8.98846567431158e+307))
C=cb-2046
goto d
aZ:K=d5
C=d-1023
goto d
a0:cb=ca
goto a1
ad:K=d6
C=d+969
goto d
ae:cd=cc
goto af
ag:if c<=j{goto q
}
ce=c-j
cf=ce&3
cg=0
if uint32(j-c)<=4294967292{goto a2
}
cm=cg
cn=c
a3:aF=bC+cn<<2
co=cm
cp=cf
a4:eI= *_i32(a,uint32(aF))
cq=eI|co
cr=cp-1
if cr!=0{aF=aF-4
co=cq
cp=cr
goto a4
}
cs=cq
a5:if cs==0{goto q
}
aG=c<<2+b+476
ct=c
cu=d
a6:cv=ct-1
cw=cu-24
eJ= *_i32(a,uint32(aG))
if eJ==0{aG=aG-4
ct=cv
cu=cw
goto a6
}
e=cv
h=cw
goto an
q:aH=bC+j<<(uint(bD)%32)
cx=c
a7:aI=cx+1
eK= *_i32(a,uint32(aH))
if eK==0{aH=aH-4
cx=aI
goto a7
}
aJ=c
aK=b+312+(c+f)<<3
a8:cy=aJ+f
ab=aJ+1
eL= *_i32(a,uint32(v<<(uint(bD)%32)+26937472+ab<<2))
*_f64(a,uint32(b+320+cy<<3))=base.F64_convert_i32_s(eL)
if f<=0{goto a9
}
cz=0
d7=float64(0)
if x!=0{goto ba
}
d9=d7
aM=cz
bb:cD=3
e3= *_f64(a,uint32(P+aM<<(uint(cD)%32)))
e4= *_f64(a,uint32(b+320+(cy-aM)<<(uint(cD)%32)))
a9=base.F64_add(base.F64_mul(e3,e4),d9)
r: *_f64(a,uint32(b+ab<<3))=a9
if ab<aI{aJ=ab
aK=aK+8
goto a8
}
c=aI
goto L
a2:s=b+464+c<<2
ch=cg
ci=c
cj=ce& -4
bc:eE= *_i32(a,uint32(s))
aD=4
eF= *_i32(a,uint32(s+aD))
eG= *_i32(a,uint32(s+8))
eH= *_i32(a,uint32(s+12))
aE=eE|(eF|(eG|(eH|ch)))
ck=ci-aD
cl=cj-aD
if cl!=0{s=s-16
ch=aE
ci=ck
cj=cl
goto bc
}
if cf==0{cs=aE
goto a5
}
cm=aE
cn=ck
goto a3
a9:a9=float64(0)
goto r
ba:d8=d7
ac=aK
ad=P
cA=cz
bd:cB=8
eZ= *_f64(a,uint32(ad+cB))
e0= *_f64(a,uint32(ac))
e1= *_f64(a,uint32(ad))
e2= *_f64(a,uint32(ac+cB))
a8=base.F64_add(base.F64_mul(eZ,e0),base.F64_add(base.F64_mul(e1,e2),d8))
cC=16
aL=cA+2
if f&2147483646!=aL{d8=a8
ac=ac-cC
ad=ad+cC
cA=aL
goto bd
}
if f&bA==0{a9=a8
goto r
}
d9=a8
aM=aL
goto bb
ah:ea=base.F64_mul(n,float64(8.98846567431158e+307))
if uint32(k)<2047{goto be
}
cE=3069
if uint32(cE)<=uint32(k){goto bf
}
cF=k
bg:L=base.F64_mul(ea,float64(8.98846567431158e+307))
E=cF-2046
goto e
be:L=ea
E=k-1023
goto e
bf:cF=cE
goto bg
ai:L=eb
E=k+969
goto e
aj:cH=cG
goto ak
al:cI=base.I32_trunc_sat_f64_s(base.F64_mul(an,float64(5.960464477539063e-08)))
*_i32(a,uint32(b+480+c<<2))=base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(cI),float64(-1.6777216e+07)),an))
cJ=cI
aN=c+1
cK=w
goto am
ao:ba=float64(1)
if 1024<=h{goto bh
}
if-1023<h{N=ba
F=h
goto f
}
ed=base.F64_mul(ba,float64(2.004168360008973e-292))
if 4294965304<uint32(h){goto bi
}
cN= -2960
if uint32(h)<=uint32(cN){goto bj
}
cO=h
bk:N=base.F64_mul(ed,float64(2.004168360008973e-292))
F=cO+1938
f:bb=base.F64_mul(N,base.F64_reinterpret_i64(base.I64_extend_i32_u(F+1023)<<52))
if e&1!=0{goto bl
}
eM= *_i32(a,uint32(b+480+e<<2))
*_f64(a,uint32(b+e<<3))=base.F64_mul(bb,base.F64_convert_i32_s(eM))
ee=base.F64_mul(bb,float64(5.960464477539063e-08))
ae=e-1
bm:if e!=0{goto bn
}
bo:ah=e
ai=b+e<<3
bp:aO=e-ah
if j<aO{goto bq
}
aj=aO
br:if aj<0{goto bs
}
cS=aj+1
cT=3
cU=cS&cT
if uint32(aj)<uint32(cT){goto bt
}
aP=0
eh=float64(0)
o=aP
cV=aP
bu:e5= *_f64(a,uint32(o)+uint32(_consts[175]))
ak=o+ai
e6= *_f64(a,uint32(ak+24))
e7= *_f64(a,uint32(o)+uint32(_consts[176]))
e8= *_f64(a,uint32(ak+16))
e9= *_f64(a,uint32(o)+uint32(_consts[177]))
fa= *_f64(a,uint32(ak+8))
fb= *_f64(a,uint32(o)+uint32(_consts[178]))
fc= *_f64(a,uint32(ak))
bd=base.F64_add(base.F64_mul(e5,e6),base.F64_add(base.F64_mul(e7,e8),base.F64_add(base.F64_mul(e9,fa),base.F64_add(base.F64_mul(fb,fc),eh))))
aQ=cV-4
if aP-cS&-4!=aQ{eh=bd
o=o+32
cV=aQ
goto bu
}
if cU==0{be=bd
goto s
}
ei=bd
cW=0-aQ
bv:ej=ei
al=cW<<3
cX=cU
bw:fd= *_f64(a,uint32(al)+uint32(_consts[178]))
fe= *_f64(a,uint32(al+ai))
ek=base.F64_add(base.F64_mul(fd,fe),ej)
cY=cX-1
if cY!=0{ej=ek
al=al+8
cX=cY
goto bw
}
be=ek
s: *_f64(a,uint32(b+160+aO<<3))=be
if 0<ah{ah=ah-1
ai=ai-8
goto bp
}
goto ap
bh:ec=base.F64_mul(ba,float64(8.98846567431158e+307))
if uint32(h)<2047{goto bx
}
cL=3069
if uint32(cL)<=uint32(h){goto by
}
cM=h
bz:N=base.F64_mul(ec,float64(8.98846567431158e+307))
F=cM-2046
goto f
bx:N=ec
F=h-1023
goto f
by:cM=cL
goto bz
bi:N=ed
F=h+969
goto f
bj:cO=cN
goto bk
bl:ee=bb
ae=e
goto bm
bn:bc=ee
af=ae<<2+b+476
ag=ae<<3+b-8
cP=ae+1
bA:ef=float64(5.960464477539063e-08)
eg=base.F64_mul(bc,ef)
eN= *_i32(a,uint32(af))
*_f64(a,uint32(ag))=base.F64_mul(eg,base.F64_convert_i32_s(eN))
cQ=8
eO= *_i32(a,uint32(af+4))
*_f64(a,uint32(ag+cQ))=base.F64_mul(bc,base.F64_convert_i32_s(eO))
cR=cP-2
if cR!=0{bc=base.F64_mul(eg,ef)
af=af-cQ
ag=ag-16
cP=cR
goto bA
}
goto bo
bq:aj=j
goto br
bs:be=float64(0)
goto s
bt:ei=float64(0)
cW=0
goto bv
aq:O=float64(0)
goto o
ar:bf=float64(0)
aS=e
goto at
av:ep=base.F64_neg(O)
goto aw
ax:eq=bg
u=b+192
aT=0
bB:fl= *_f64(a,uint32(u-24))
fm= *_f64(a,uint32(u-16))
fn= *_f64(a,uint32(u-8))
fo= *_f64(a,uint32(u))
bh=base.F64_add(base.F64_add(base.F64_add(base.F64_add(eq,fl),fm),fn),fo)
c9=aT+4
if e&2147483644!=c9{eq=bh
u=u+32
aT=c9
goto bB
}
if c8==0{ao=bh
goto p
}
er=bh
da=aT+5
goto ay
aA:eu=base.F64_neg(ao)
goto aB
aC: *_f64(a,uint32(l1))=base.F64_neg(ev)
fq= *_f64(a,uint32(g)+8)
*_f64(a,uint32(l1)+8)=base.F64_neg(fq)
i=0-dd
goto a
}
func _f64(a unsafe.Pointer,x uint32)*float64{return(*float64)(unsafe.Add(a,x))}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
