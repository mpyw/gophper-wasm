//go:build !arm64 && !amd64

package p9
import(base"github.com/mpyw/gophper-wasm/php/base"
_"github.com/mpyw/gophper-wasm/php/p8"
"unsafe"
)
func Fn13572(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var s,t,u,b,f,v,h,w,x,y,e,z,A,B,i,j int32
var k,C,l,D,E,F,n,G,H,o,p,c,I,d,J,q int32
var K,L,N,g,r int32
s= *(*int32)(unsafe.Add(a,_consts[0]))
if s!=0{goto b
}
b=28090144
c:f=2
*_i32(a,uint32(b))=f
v= *_i32(a,uint32(l0)+4)
h=0
*_i32(a,uint32(b)+48)=h
*_i32(a,uint32(b)+4)=v&536877136|278529
w= *_i32(a,uint32(l0)+32)
*_i32(a,uint32(b)+68)=28090300
*_i32(a,uint32(b)+32)=w
*_i32(a,uint32(b)+36)=f
x= *_i32(a,uint32(l0)+12)
*_i32(a,uint32(b)+60)=h
*_i32(a,uint32(b)+12)=x
y= *(*int32)(unsafe.Add(a,_consts[1]))
if y== -1{goto d
}
e=3
e:z=int32(*_u8(a,uint32(l0)))
if z==2{goto f
}
k=e
g: *_i32(a,uint32(b)+44)=k
C=int32(*_u8(a,uint32(l0)))
if C!=2{goto h
}
l=l0+104
i:D= *_i32(a,uint32(l))
*_i32(a,uint32(b)+104)=D
E=int32(*_u8(a,uint32(l0)))
if E==2{goto j
}
n=0
k: *_i32(a,uint32(b)+108)=n
G=int32(*_u8(a,uint32(l0)))
if G==2{goto l
}
o=0
m: *_i32(a,uint32(b)+112)=o
p=l1+20
c=Fn37997(m,p)
a=m.M
I= *_i32(a,uint32(l1)+16)
if c!=I{goto n
}
L=int32(*_u8(a,uint32(l1)+4))
if L&64!=0{g=l1
goto a
}
N= *_i32(a,uint32(l1))
*_i32(a,uint32(l1))=N+1
g=l1
a:r=0
*_i32(a,uint32(b)+52)=r
*_i32(a,uint32(b)+16)=r
*_i32(a,uint32(b)+8)=g
*_i32(a,uint32(b)+28)=28094256
*_i64(a,uint32(b)+20)=0
return b
b:t=Fn11470(m,1,156)
a=m.M
u=m.ExcPending
if u==0{b=t
goto c
}
o:return 0
d:e=f
goto e
f:A= *_i32(a,uint32(l0)+44)
B= *_i32(a,uint32(l0)+60)
i=A+B
if uint32(e)<uint32(i){goto p
}
j=e
q:k=j
goto g
p:j=i
goto q
h:l=28094516
goto i
j:F= *_i32(a,uint32(l0)+108)
n=F
goto k
l:H= *_i32(a,uint32(l0)+112)
o=H
goto m
n:d=Fn11462(m,(c+28)&-8)
a=m.M
J=m.ExcPending
if J!=0{goto o
}
*_i32(a,uint32(d)+16)=c
*_i64(a,uint32(d)+8)=0
*_i64(a,uint32(d))=94489280513
q=d+20
if c!=0{goto r
}
s:K=0
*_u8(a,uint32(c+q))=uint8(K)
g=d
goto a
r:base.MemoryCopy(m,q,p,c)
goto s
}
func Fn30283(m*base.Module,l0 int32,l1 int32)int32{a:=m.M
var qN,abb,abc,abd,f,b2,xv,eV,eW,abe,abf,qO,abg,xw,qP,qQ int32
var ho,abh,xx,xy,qR,qS,eX,mZ,abi,qT,xz,xA,m0,xB,m1,qU int32
var xC,qV,c5,abj,xD,xE,xF,xG,qW,abk,abl,abm,xH,xI,xJ,qX int32
var xK,m2,xL,abn,hp,abo,xM,qY,abp,abq,abr,abs,xN,xO,xP,abt int32
var xQ,qZ,xR,q0,abu,abv,abw,xS,xT,m3,m4,xU,xV,hq,hr,xW int32
var abx,m5,q1,xX,d,aby,q2,xY,xZ,abz,x0,abA,x1,abB,b,abC int32
var x2,hs,c,q3,x3,x4,abD,b3,x5,x6,abE,q4,q5,eY,x7,abF int32
var abG,x8,abH,q6,abI,x9,m6,g,ht,abJ,abK,ya,abL,yb,abM,yc int32
var yd,ye,eZ,abN,abO,c6,abP,yf,yg,abQ,yh,yi,yj,abR,abS,yk int32
var bM,m7,m8,e,m9,q7,e0,yl,ym,abT,abU,yn,abV,q8,abW,yo int32
var na,h,hu,abX,abY,yp,abZ,yq,ab0,yr,ys,yt,e1,ab1,ab2,c7 int32
var ab3,yu,yv,ab4,yw,yx,yy,ab5,ab6,yz,bi,hv,hw,nb,nc,q9 int32
var hx,yA,yB,ab7,ab8,yC,yD,ab9,ra,aca,yE,nd,i,hy,acb,acc int32
var yF,acd,yG,ace,yH,yI,yJ,e2,acf,acg,c8,ach,yK,yL,aci,yM int32
var yN,yO,acj,ack,yP,bj,hz,hA,ne,nf,rb,hB,yQ,yR,acl,acm int32
var yS,yT,acn,rc,aco,yU,ng,j,hC,acp,acq,yV,acr,yW,acs,yX int32
var yY,yZ,e3,act,acu,c9,acv,y0,y1,acw,y2,y3,y4,acx,acy,y5 int32
var bk,hD,hE,nh,ni,rd,hF,y6,y7,acz,acA,y8,y9,acB,re,acC int32
var za,nj,k,hG,acD,acE,zb,acF,zc,acG,zd,ze,zf,e4,acH,acI int32
var da,acJ,zg,zh,acK,zi,zj,zk,acL,acM,zl,bl,hH,hI,nk,nl int32
var rf,hJ,zm,zn,acN,acO,zo,zp,acP,rg,acQ,zq,nm,l,hK,acR int32
var acS,zr,acT,zs,acU,zt,zu,zv,e5,acV,acW,db,acX,zw,zx,acY int32
var zy,zz,zA,acZ,ac0,zB,bm,hL,hM,nn,no,rh,hN,zC,zD,ac1 int32
var ac2,zE,zF,ac3,ri,ac4,zG,np,n,hO,ac5,ac6,zH,ac7,zI,ac8 int32
var zJ,zK,zL,e6,ac9,ada,dc,adb,zM,zN,adc,zO,zP,zQ,add,ade int32
var zR,bn,hP,hQ,nq,nr,rj,hR,zS,zT,adf,adg,zU,zV,adh,rk int32
var adi,zW,ns,o,hS,adj,adk,zX,adl,zY,adm,zZ,z0,z1,e7,adn int32
var ado,dd,adp,z2,z3,adq,z4,z5,z6,adr,ads,z7,bo,hT,hU,nt int32
var nu,rl,hV,z8,z9,adt,adu,Aa,Ab,adv,rm,adw,Ac,nv,p,hW int32
var adx,ady,Ad,adz,Ae,adA,Af,Ag,Ah,e8,adB,adC,de,adD,Ai,Aj int32
var adE,Ak,Al,Am,adF,adG,An,bp,hX,hY,nw,nx,rn,hZ,Ao,Ap int32
var adH,adI,Aq,Ar,adJ,ro,adK,As,ny,q,h0,adL,adM,At,adN,Au int32
var adO,Av,Aw,Ax,e9,adP,adQ,df,adR,Ay,Az,adS,AA,AB,AC,adT int32
var adU,AD,bq,h1,h2,nz,nA,rp,h3,AE,AF,adV,adW,AG,AH,adX int32
var rq,adY,AI,nB,r,h4,adZ,ad0,AJ,ad1,AK,ad2,AL,AM,AN,fa int32
var ad3,ad4,dg,ad5,AO,AP,ad6,AQ,AR,AS,ad7,ad8,AT,br,h5,h6 int32
var nC,nD,rr,h7,AU,AV,ad9,aea,AW,AX,aeb,rs,aec,AY,nE,s int32
var h8,aed,aee,AZ,aef,A0,aeg,A1,A2,A3,fb,aeh,aei,dh,aej,A4 int32
var A5,aek,A6,A7,A8,ael,aem,A9,bs,h9,ia,nF,nG,rt,ib,Ba int32
var Bb,aen,aeo,Bc,Bd,aep,ru,aeq,Be,nH,t,ic,aer,aes,Bf,aet int32
var Bg,aeu,Bh,Bi,Bj,fc,aev,aew,di,aex,Bk,Bl,aey,Bm,Bn,Bo int32
var aez,aeA,Bp,bt,id,ie,nI,nJ,rv,ig,Bq,Br,aeB,aeC,Bs,Bt int32
var aeD,rw,aeE,Bu,nK,u,ih,aeF,aeG,Bv,aeH,Bw,aeI,Bx,By,Bz int32
var fd,aeJ,aeK,dj,aeL,BA,BB,aeM,BC,BD,BE,aeN,aeO,BF,bu,ii int32
var ij,nL,nM,rx,ik,BG,BH,aeP,aeQ,BI,BJ,aeR,ry,aeS,BK,nN int32
var v,il,aeT,aeU,BL,aeV,BM,aeW,BN,BO,BP,fe,aeX,aeY,dk,aeZ int32
var BQ,BR,ae0,BS,BT,BU,ae1,ae2,BV,bv,im,in,nO,nP,rz,io int32
var BW,BX,ae3,ae4,BY,BZ,ae5,rA,ae6,B0,nQ,w,ip,ae7,ae8,B1 int32
var ae9,B2,afa,B3,B4,B5,ff,afb,afc,dl,afd,B6,B7,afe,B8,B9 int32
var Ca,aff,afg,Cb,bw,iq,ir,nR,nS,rB,is,Cc,Cd,afh,afi,Ce int32
var Cf,afj,rC,afk,Cg,nT,x,it,afl,afm,Ch,afn,Ci,afo,Cj,Ck int32
var Cl,fg,afp,afq,dm,afr,Cm,Cn,afs,Co,Cp,Cq,aft,afu,Cr,y int32
var fh,fi,iu,nU,rD,iv,Cs,Ct,afv,afw,Cu,Cv,nV,z,iw,afx int32
var afy,Cw,afz,Cx,afA,Cy,Cz,CA,fj,afB,afC,dn,afD,CB,CC,afE int32
var CD,CE,CF,afF,afG,CG,afH,CH,CI,CJ,b4,rE,CK,rF,CL,CM int32
var afI,rG,afJ,CN,nW,A,ix,afK,afL,CO,afM,CP,afN,CQ,CR,CS int32
var fk,afO,afP,do,afQ,CT,CU,afR,CV,CW,CX,afS,afT,CY,CZ,C0 int32
var C1,bx,iy,iz,iA,nX,rH,iB,C2,C3,afU,afV,C4,C5,C6,nY int32
var B,iC,afW,afX,C7,afY,C8,afZ,C9,Da,Db,fl,af0,af1,dp,af2 int32
var Dc,Dd,af3,De,Df,Dg,af4,af5,Dh,af6,bN,rI,nZ,n0,Di,Dj int32
var af7,rJ,af8,Dk,n1,C,iD,af9,aga,Dl,agb,Dm,agc,Dn,Do,Dp int32
var fm,agd,age,dq,agf,Dq,Dr,agg,Ds,Dt,Du,agh,agi,Dv,Dw,Dx int32
var Dy,by,iE,iF,iG,n2,rK,iH,Dz,DA,agj,agk,DB,DC,DD,n3 int32
var D,iI,agl,agm,DE,agn,DF,ago,DG,DH,DI,fn,agp,agq,dr,agr int32
var DJ,DK,ags,DL,DM,DN,agt,agu,DO,agv,bO,rL,n4,n5,DP,DQ int32
var agw,rM,agx,DR,n6,E,iJ,agy,agz,DS,agA,DT,agB,DU,DV,DW int32
var fo,agC,agD,ds,agE,DX,DY,agF,DZ,D0,D1,agG,agH,D2,D3,D4 int32
var D5,bz,iK,iL,iM,n7,rN,iN,D6,D7,agI,agJ,D8,D9,Ea,n8 int32
var F,iO,agK,agL,Eb,agM,Ec,agN,Ed,Ee,Ef,fp,agO,agP,dt,agQ int32
var Eg,Eh,agR,Ei,Ej,Ek,agS,agT,El,agU,bP,rO,n9,oa,Em,En int32
var agV,rP,agW,Eo,ob,G,iP,agX,agY,Ep,agZ,Eq,ag0,Er,Es,Et int32
var fq,ag1,ag2,du,ag3,Eu,Ev,ag4,Ew,Ex,Ey,ag5,ag6,Ez,EA,EB int32
var EC,bA,iQ,iR,iS,oc,rQ,iT,ED,EE,ag7,ag8,EF,EG,EH,od int32
var H,iU,ag9,aha,EI,ahb,EJ,ahc,EK,EL,EM,fr,ahd,ahe,dv,ahf int32
var EN,EO,ahg,EP,EQ,ER,ahh,ahi,ES,ahj,bQ,rR,oe,of,ET,EU int32
var ahk,rS,ahl,EV,og,I,iV,ahm,ahn,EW,aho,EX,ahp,EY,EZ,E0 int32
var fs,ahq,ahr,dw,ahs,E1,E2,aht,E3,E4,E5,ahu,ahv,E6,E7,E8 int32
var E9,bB,iW,iX,iY,oh,rT,iZ,Fa,Fb,ahw,ahx,Fc,Fd,Fe,oi int32
var J,i0,ahy,ahz,Ff,ahA,Fg,ahB,Fh,Fi,Fj,ft,ahC,ahD,dx,ahE int32
var Fk,Fl,ahF,Fm,Fn,Fo,ahG,ahH,Fp,ahI,bR,rU,oj,ok,Fq,Fr int32
var ahJ,rV,ahK,Fs,ol,K,i1,ahL,ahM,Ft,ahN,Fu,ahO,Fv,Fw,Fx int32
var fu,ahP,ahQ,dy,ahR,Fy,Fz,ahS,FA,FB,FC,ahT,ahU,FD,FE,FF int32
var FG,bC,i2,i3,i4,om,rW,i5,FH,FI,ahV,ahW,FJ,FK,FL,on int32
var L,i6,ahX,ahY,FM,ahZ,FN,ah0,FO,FP,FQ,fv,ah1,ah2,dz,ah3 int32
var FR,FS,ah4,FT,FU,FV,ah5,ah6,FW,ah7,bS,rX,oo,op,FX,FY int32
var ah8,rY,ah9,FZ,oq,N,i7,aia,aib,F0,aic,F1,aid,F2,F3,F4 int32
var fw,aie,aif,dA,aig,F5,F6,aih,F7,F8,F9,aii,aij,Ga,Gb,Gc int32
var Gd,bD,i8,i9,ja,or,rZ,jb,Ge,Gf,aik,ail,Gg,Gh,Gi,os int32
var O,jc,aim,ain,Gj,aio,Gk,aip,Gl,Gm,Gn,fx,aiq,air,dB,ais int32
var Go,Gp,ait,Gq,Gr,Gs,aiu,aiv,Gt,aiw,bT,r0,ot,ou,Gu,Gv int32
var aix,r1,aiy,Gw,ov,P,jd,aiz,aiA,Gx,aiB,Gy,aiC,Gz,GA,GB int32
var fy,aiD,aiE,dC,aiF,GC,GD,aiG,GE,GF,GG,aiH,aiI,GH,GI,GJ int32
var GK,bE,je,jf,jg,ow,r2,jh,GL,GM,aiJ,aiK,GN,GO,GP,ox int32
var Q,ji,aiL,aiM,GQ,aiN,GR,aiO,GS,GT,GU,fz,aiP,aiQ,dD,aiR int32
var GV,GW,aiS,GX,GY,GZ,aiT,aiU,G1,aiV,bU,r3,oy,oz,G2,G3 int32
var aiW,r4,aiX,G5,oA,R,jj,aiY,aiZ,G6,ai0,G7,ai1,G8,G9,Ha int32
var fA,ai2,ai3,dE,ai4,Hb,Hc,ai5,Hd,He,Hf,ai6,ai7,Hg,Hh,Hi int32
var Hj,bF,jk,jl,jm,oB,r5,jn,Hk,Hl,ai8,ai9,Hm,Hn,Ho,oC int32
var S,jo,aja,ajb,Hp,ajc,Hq,ajd,Hr,Hs,Ht,fB,aje,ajf,dF,ajg int32
var Hu,Hv,ajh,Hw,Hx,Hy,aji,ajj,Hz,ajk,bV,r6,oD,oE,HA,HB int32
var ajl,r7,ajm,HC,oF,T,jp,ajn,ajo,HD,ajp,HE,ajq,HF,HG,HH int32
var fC,ajr,ajs,dG,ajt,HI,HJ,aju,HK,HL,HM,ajv,ajw,HN,HO,HP int32
var HQ,bG,jq,jr,js,oG,r8,jt,HR,HS,ajx,ajy,HT,HU,HV,oH int32
var U,ju,ajz,ajA,HW,ajB,HX,ajC,HY,HZ,H0,fD,ajD,ajE,dH,ajF int32
var H1,H2,ajG,H3,H4,H5,ajH,ajI,H6,ajJ,bW,r9,oI,oJ,H7,H8 int32
var ajK,sa,ajL,H9,oK,V,jv,ajM,ajN,Ia,ajO,Ib,ajP,Ic,Id,Ie int32
var fE,ajQ,ajR,dI,ajS,If,Ig,ajT,Ih,Ii,Ij,ajU,ajV,Ik,Il,Im int32
var In,bH,jw,jx,jy,oL,sb,jz,Io,Ip,ajW,ajX,Iq,Ir,Is,oM int32
var W,jA,ajY,ajZ,It,aj0,Iu,aj1,Iv,Iw,Ix,fF,aj2,aj3,dJ,aj4 int32
var Iy,Iz,aj5,IA,IB,IC,aj6,aj7,ID,aj8,bX,sc,oN,oO,IE,IF int32
var aj9,sd,aka,IG,oP,X,jB,akb,akc,IH,akd,II,ake,IJ,IK,IL int32
var fG,akf,akg,dK,akh,IM,IN,aki,IO,IP,IQ,akj,akk,IR,IS,IT int32
var IU,bI,jC,jD,jE,oQ,se,jF,IV,IW,akl,akm,IX,IY,IZ,oR int32
var Y,jG,akn,ako,I0,akp,I1,akq,I2,I3,I4,fH,akr,aks,dL,akt int32
var I5,I6,aku,I7,I8,I9,akv,akw,Ja,akx,bY,sf,oS,oT,Jb,Jc int32
var aky,sg,akz,Jd,oU,Z,jH,akA,akB,Je,akC,Jf,akD,Jg,Jh,Ji int32
var fI,akE,akF,dM,akG,Jj,Jk,akH,Jl,Jm,Jn,akI,akJ,Jo,Jp,Jq int32
var Jr,bJ,jI,jJ,jK,oV,sh,jL,Js,Jt,akK,akL,Ju,Jv,Jw,oW int32
var aa,jM,akM,akN,Jx,akO,Jy,akP,Jz,JA,JB,fJ,akQ,akR,dN,akS int32
var JC,JD,akT,JE,JF,JG,akU,akV,JH,akW,bZ,si,oX,oY,JI,JJ int32
var akX,sj,akY,JK,oZ,ab,jN,akZ,ak0,JL,ak1,JM,ak2,JN,JO,JP int32
var fK,ak3,ak4,dO,ak5,JQ,JR,ak6,JS,JT,JU,ak7,ak8,JV,JW,JX int32
var JY,bK,jO,jP,jQ,o0,sk,jR,JZ,J0,ak9,ala,J1,J2,J3,o1 int32
var ac,jS,alb,alc,J4,ald,J5,ale,J6,J7,J8,fL,alf,alg,dP,alh int32
var J9,Ka,ali,Kb,Kc,Kd,alj,alk,Ke,all,b0,sl,o2,o3,Kf,Kg int32
var alm,sm,aln,Kh,o4,ad,jT,alo,alp,Ki,alq,Kj,alr,Kk,Kl,Km int32
var fM,als,alt,dQ,alu,Kn,Ko,alv,Kp,Kq,Kr,alw,alx,Ks,Kt,Ku int32
var Kv,bL,jU,jV,jW,o5,sn,jX,Kw,Kx,aly,alz,Ky,Kz,KA,o6 int32
var ae,jY,alA,alB,KB,alC,KC,alD,KD,KE,KF,fN,alE,alF,dR,alG int32
var KG,KH,alH,KI,KJ,KK,alI,alJ,KL,alK,b1,so,o7,o8,KM,KN int32
var alL,sp,alM,KO,o9,af,jZ,alN,alO,KP,alP,KQ,alQ,KR,KS,KT int32
var fO,alR,alS,dS,alT,KU,KV,alU,KW,KX,KY,alV,alW,KZ,K0,K1 int32
var K2,pa,pb,pc,j0,pd,sq,j1,K3,K4,alX,alY,b5,sr,ss,st int32
var K5,K6,pe,ag,j2,alZ,al0,K7,al1,K8,al2,K9,La,Lb,fP,al3 int32
var al4,dT,al5,Lc,Ld,al6,Le,Lf,Lg,al7,al8,Lh,al9,su,sv,sw int32
var Li,b6,sx,sy,Lj,Lk,Ll,ama,sz,amb,Lm,pf,ah,j3,amc,amd int32
var Ln,ame,Lo,amf,Lp,Lq,Lr,fQ,amg,amh,dU,ami,Ls,Lt,amj,Lu int32
var Lv,Lw,amk,aml,Lx,j4,j5,j6,fR,pg,sA,j7,Ly,Lz,amm,amn int32
var b7,sB,sC,sD,LA,LB,ph,ai,j8,amo,amp,LC,amq,LD,amr,LE int32
var LF,LG,fS,ams,amt,dV,amu,LH,LI,amv,LJ,LK,LL,amw,amx,LM int32
var amy,sE,sF,sG,LN,b8,sH,sI,LO,LP,LQ,amz,sJ,amA,LR,pi int32
var aj,j9,amB,amC,LS,amD,LT,amE,LU,LV,LW,fT,amF,amG,dW,amH int32
var LX,LY,amI,LZ,L0,L2,amJ,amK,L3,ka,kb,kc,fU,pj,sK,kd int32
var L6,L7,amL,amM,b9,sL,sM,sN,L9,Ma,pk,ak,ke,amN,amO,Mb int32
var amP,Mc,amQ,Md,Me,Mf,fV,amR,amS,dX,amT,Mg,Mh,amU,Mi,Mj int32
var Mk,amV,amW,Ml,amX,sO,sP,sQ,Mm,ca,sR,sS,Mn,Mo,Mp,amY int32
var sT,amZ,Mq,pl,al,kf,am0,am1,Mr,am2,Ms,am3,Mt,Mu,Mv,fW int32
var am4,am5,dY,am6,Mw,Mx,am7,My,Mz,MA,am8,am9,MB,kg,kh,ki int32
var fX,pm,sU,kj,MC,MD,ana,anb,cb,sV,sW,sX,ME,MF,pn,am int32
var kk,anc,and,MG,ane,MH,anf,MI,MJ,MK,fY,ang,anh,dZ,ani,ML int32
var MM,anj,MN,MO,MP,ank,anl,MQ,anm,sY,sZ,s0,MR,cc,s1,s2 int32
var MS,MT,MU,ann,s3,ano,MV,po,an,kl,anp,anq,MW,anr,MX,ans int32
var MY,MZ,M0,fZ,ant,anu,d0,anv,M1,M2,anw,M3,M4,M5,anx,anz int32
var M6,km,kn,ko,f0,pp,s4,kp,M7,M8,anA,anB,cd,s5,s6,s7 int32
var M9,Na,pq,ao,kq,anC,anD,Nb,anE,Nc,anF,Nd,Ne,Nf,f1,anG int32
var anH,d1,anI,Ng,Nh,anJ,Ni,Nj,Nk,anK,anL,Nl,anM,s8,s9,ta int32
var Nm,ce,tb,tc,Nn,No,Np,anN,td,anO,Nq,pr,ap,kr,anP,anQ int32
var Nr,anR,Ns,anS,Nt,Nu,Nv,f2,anT,anU,d2,anV,Nw,Nx,anW,Ny int32
var Nz,NA,anX,anY,NB,ks,kt,ku,f3,ps,te,kv,NC,ND,anZ,an0 int32
var cf,tf,tg,th,NE,NF,pt,aq,kw,an1,an2,NG,an3,NH,an4,NI int32
var NJ,NK,f4,an5,an6,d3,an7,NL,NM,an8,NN,NO,NP,an9,aoa,NQ int32
var aob,ti,tj,tk,NR,cg,tl,tm,NS,NT,NU,aoc,tn,aod,NV,pu int32
var ar,kx,aoe,aof,NW,aog,NX,aoh,NY,NZ,N0,f5,aoi,aoj,d4,aok int32
var N1,N2,aol,N3,N4,N5,aom,aon,N6,ky,kz,kA,f6,pv,to,kB int32
var N7,N8,aoo,aop,ch,tp,tq,tr,N9,Oa,pw,as,kC,aoq,aor,Ob int32
var aos,Oc,aot,Od,Oe,Of,f7,aou,aov,d5,aow,Og,Oh,aox,Oi,Oj int32
var Ok,aoy,aoz,Ol,aoA,ts,tt,tu,Om,ci,tv,tw,On,Oo,Op,aoB int32
var tx,aoC,Oq,px,at,kD,aoD,aoE,Or,aoF,Os,aoG,Ot,Ou,Ov,f8 int32
var aoH,aoI,d6,aoJ,Ow,Ox,aoK,Oy,Oz,OA,aoL,aoM,OB,kE,kF,kG int32
var f9,py,ty,kH,OC,OD,aoN,aoO,cj,tz,tA,tB,OE,OF,pz,au int32
var kI,aoP,aoQ,OG,aoR,OH,aoS,OI,OJ,OK,ga,aoT,aoU,d7,aoV,OL int32
var OM,aoW,ON,OO,OP,aoX,aoY,OQ,aoZ,tC,tD,tE,OR,ck,tF,tG int32
var OS,OT,OU,ao0,tH,ao1,OV,pA,av,kJ,ao2,ao3,OW,ao4,OX,ao5 int32
var OY,OZ,O0,gb,ao6,ao7,d8,ao8,O1,O2,ao9,O3,O4,O5,apa,apb int32
var O6,kK,kL,kM,gc,pB,tI,kN,O7,O8,apc,apd,cl,tJ,tK,tL int32
var O9,Pa,pC,aw,kO,ape,apf,Pb,apg,Pc,aph,Pd,Pe,Pf,gd,api int32
var apj,d9,apk,Pg,Ph,apl,Pi,Pj,Pk,apm,apn,Pl,apo,tM,tN,tO int32
var Pm,cm,tP,tQ,Pn,Po,Pp,app,tR,apq,Pq,pD,ax,kP,apr,aps int32
var Pr,apt,Ps,apu,Pt,Pu,Pv,ge,apv,apw,ea,apx,Pw,Px,apy,Py int32
var Pz,PA,apz,apA,PB,kQ,kR,kS,gf,pE,tS,kT,PC,PD,apB,apC int32
var cn,tT,tU,tV,PE,PF,pF,ay,kU,apD,apE,PG,apF,PH,apG,PI int32
var PJ,PK,gg,apH,apI,eb,apJ,PL,PM,apK,PN,PO,PP,apL,apM,PQ int32
var apN,tW,tX,tY,PR,co,tZ,t0,PS,PT,PU,apO,t1,apP,PV,pG int32
var az,kV,apQ,apR,PW,apS,PX,apT,PY,PZ,P0,gh,apU,apV,ec,apW int32
var P1,P2,apX,P3,P4,P5,apY,apZ,P6,kW,kX,kY,gi,pH,t2,kZ int32
var P7,P8,ap0,ap1,cp,t3,t4,t5,P9,Qa,pI,aA,k0,ap2,ap3,Qb int32
var ap4,Qc,ap5,Qd,Qe,Qf,gj,ap6,ap7,ed,ap8,Qg,Qh,ap9,Qi,Qj int32
var Qk,aqa,aqb,Ql,aqc,t6,t7,t8,Qm,cq,t9,ua,Qn,Qo,Qp,aqd int32
var ub,aqe,Qq,pJ,aB,k1,aqf,aqg,Qr,aqh,Qs,aqi,Qt,Qu,Qv,gk int32
var aqj,aqk,ee,aql,Qw,Qx,aqm,Qy,Qz,QA,aqn,aqo,QB,k2,k3,k4 int32
var gl,pK,uc,k5,QC,QD,aqp,aqq,cr,ud,ue,uf,QE,QF,pL,aC int32
var k6,aqr,aqs,QG,aqt,QH,aqu,QI,QJ,QK,gm,aqv,aqw,ef,aqx,QL int32
var QM,aqy,QN,QO,QP,aqz,aqA,QQ,aqB,ug,uh,ui,QR,cs,uj,uk int32
var QS,QT,QU,aqC,ul,aqD,QV,pM,aD,k7,aqE,aqF,QW,aqG,QX,aqH int32
var QY,QZ,Q0,gn,aqI,aqJ,eg,aqK,Q1,Q2,aqL,Q3,Q4,Q5,aqM,aqN int32
var Q6,k8,k9,la,gp,pN,um,lb,Q7,Q8,aqO,aqP,ct,un,uo,up int32
var Q9,Ra,pO,aE,lc,aqQ,aqR,Rb,aqS,Rc,aqT,Rd,Re,Rf,gq,aqU int32
var aqV,eh,aqW,Rg,Rh,aqX,Ri,Rj,Rk,aqY,aqZ,Rl,aq0,uq,ur,us int32
var Rm,cu,ut,uu,Rn,Ro,Rp,aq1,uv,aq2,Rq,pP,aF,ld,aq3,aq4 int32
var Rr,aq5,Rs,aq6,Rt,Ru,Rv,gr,aq7,aq8,ei,aq9,Rw,Rx,ara,Ry int32
var Rz,RA,arb,arc,RB,le,lf,lg,gs,pQ,uw,lh,RC,RD,ard,are int32
var cv,ux,uy,uz,RE,RF,pR,aG,li,arf,arg,RG,arh,RH,ari,RI int32
var RJ,RK,gt,arj,ark,ej,arl,RL,RM,arm,RN,RO,RP,arn,aro,RQ int32
var arp,uA,uB,uC,RR,cw,uD,uE,RS,RT,RU,arq,uF,arr,RV,pS int32
var aH,lj,ars,art,RW,aru,RX,arv,RY,RZ,R0,gu,arw,arx,ek,ary int32
var R1,R2,arz,R3,R4,R5,arA,arB,R6,lk,ll,lm,gv,pT,uG,ln int32
var R7,R8,arC,arD,cx,uH,uI,uJ,R9,Sa,pU,aI,lo,arE,arF,Sb int32
var arG,Sc,arH,Sd,Se,Sf,gw,arI,arJ,el,arK,Sg,Sh,arL,Si,Sj int32
var Sk,arM,arN,Sl,arO,uK,uL,uM,Sm,cy,uN,uO,Sn,So,Sp,arP int32
var uP,arQ,Sq,pV,aJ,lp,arR,arS,Sr,arT,Ss,arU,St,Su,Sv,gx int32
var arV,arW,em,arX,Sw,Sx,arY,Sy,Sz,SA,arZ,ar0,SB,lq,lr,ls int32
var gy,pW,uQ,lt,SC,SD,ar1,ar2,cz,uR,uS,uT,SE,SF,pX,aK int32
var lu,ar3,ar4,SG,ar5,SH,ar6,SI,SJ,SK,gz,ar7,ar8,en,ar9,SL int32
var SM,asa,SN,SO,SP,asb,asc,SQ,asd,uU,uV,uW,SR,cA,uX,uY int32
var SS,ST,SU,ase,uZ,asf,SV,pY,aL,lv,asg,ash,SW,asi,SX,asj int32
var SY,SZ,S0,gA,ask,asl,eo,asm,S1,S2,asn,S3,S4,S5,aso,asp int32
var S6,lw,lx,ly,gB,pZ,u0,lz,S7,S8,asq,asr,cB,u1,u2,u3 int32
var S9,Ta,p0,aM,lA,ass,ast,Tb,asu,Tc,asv,Td,Te,Tf,gC,asw int32
var asx,ep,asy,Tg,Th,asz,Ti,Tj,Tk,asA,asB,Tl,asC,u4,u5,u6 int32
var Tm,cC,u7,u8,Tn,To,Tp,asD,u9,asE,Tq,p1,aN,lB,asF,asG int32
var Tr,asH,Ts,asI,Tt,Tu,Tv,gD,asJ,asK,eq,asL,Tw,Tx,asM,Ty int32
var Tz,TA,asN,asO,TB,lC,lD,lE,gE,p2,va,lF,TC,TD,asP,asQ int32
var cD,vb,vc,vd,TE,TF,p3,aO,lG,asR,asS,TG,asT,TH,asU,TI int32
var TJ,TK,gF,asV,asW,er,asX,TL,TM,asY,TN,TO,TP,asZ,as0,TQ int32
var as1,ve,vf,vg,TR,cE,vh,vi,TS,TT,TU,as2,vj,as3,TV,p4 int32
var aP,lH,as4,as5,TW,as6,TX,as7,TY,TZ,T1,gG,as8,as9,es,ata int32
var T2,T3,atb,T4,T5,T6,atc,atd,T7,lI,lJ,lK,gH,p5,vk,lL int32
var T8,T9,ate,atf,cF,vl,vm,vn,Ua,Ub,p6,aQ,lM,atg,ath,Uc int32
var ati,Ud,atj,Ue,Uf,Ug,gI,atk,atl,et,atm,Uh,Ui,atn,Uj,Uk int32
var Ul,ato,atp,Um,atq,vo,vp,vq,Un,cG,vr,vs,Uo,Up,Uq,atr int32
var vt,ats,Ur,p7,aR,lN,att,atu,Us,atv,Ut,atw,Uu,Uv,Uw,gJ int32
var atx,aty,eu,atz,Ux,Uy,atA,Uz,UA,UB,atB,atC,UC,lO,lP,lQ int32
var gK,p8,vu,lR,UD,UE,atD,atE,cH,vv,vw,vx,UF,UG,p9,aS int32
var lS,atF,atG,UH,atH,UI,atI,UJ,UK,UL,gL,atJ,atK,ev,atL,UM int32
var UN,atM,UO,UP,UQ,atN,atO,UR,atP,vy,vz,vA,US,cI,vB,vC int32
var UT,UU,UV,atQ,vD,atR,UW,qa,aT,lT,atS,atT,UX,atU,UY,atV int32
var UZ,U0,U1,gM,atW,atX,ew,atY,U2,U3,atZ,U4,U5,U6,at0,at1 int32
var U7,lU,lV,lW,gN,qb,vE,lX,U8,U9,at2,at3,cJ,vF,vG,vH int32
var Va,Vb,qc,aU,lY,at4,at5,Vc,at6,Vd,at7,Ve,Vf,Vg,gO,at8 int32
var at9,ex,aua,Vh,Vi,aub,Vj,Vk,Vl,auc,aud,Vm,aue,vI,vJ,vK int32
var Vn,cK,vL,vM,Vo,Vp,Vq,auf,vN,aug,Vr,qd,aV,lZ,auh,aui int32
var Vs,auj,Vt,auk,Vu,Vv,Vw,gP,aul,aum,ey,aun,Vx,Vy,auo,Vz int32
var VA,VB,aup,auq,VC,l2,l3,l4,gQ,qe,vO,l5,VD,VE,aur,aus int32
var cL,vP,vQ,vR,VF,VG,qf,aW,l6,aut,auu,VH,auv,VI,auw,VJ int32
var VK,VL,gR,aux,auy,ez,auz,VM,VN,auA,VO,VP,VQ,auB,auC,VR int32
var auD,vS,vT,vU,VS,cM,vV,vW,VT,VU,VV,auE,vX,auF,VW,qg int32
var aX,l7,auG,auH,VX,auI,VY,auJ,VZ,V0,V1,gS,auK,auL,eA,auM int32
var V2,V3,auN,V4,V5,V6,auO,auP,V7,l8,l9,ma,gT,qh,vY,mb int32
var V8,V9,auQ,auR,cN,vZ,v0,v1,Wa,Wb,qi,aY,mc,auS,auT,Wc int32
var auU,Wd,auV,We,Wf,Wg,gU,auW,auX,eB,auY,Wh,Wi,auZ,Wj,Wk int32
var Wl,au0,au1,Wm,au2,v2,v3,v4,Wn,cO,v5,v6,Wo,Wp,Wq,au3 int32
var v7,au4,Wr,qj,aZ,md,au5,au6,Ws,au7,Wt,au8,Wu,Wv,Ww,gV int32
var au9,ava,eC,avb,Wx,Wy,avc,Wz,WA,WB,avd,ave,WC,me,mf,mg int32
var gW,qk,v8,mh,WD,WE,avf,avg,cP,v9,wa,wb,WF,WG,ql,a0 int32
var mi,avh,avi,WH,avj,WI,avk,WJ,WK,WL,gX,avl,avm,eD,avn,WM int32
var WN,avo,WO,WP,WQ,avp,avq,WR,avr,wc,wd,we,WS,cQ,wf,wg int32
var WT,WU,WV,avs,wh,avt,WW,qm,a1,mj,avu,avv,WX,avw,WY,avx int32
var WZ,W0,W1,gY,avy,avz,eE,avA,W2,W3,avB,W4,W5,W6,avC,avD int32
var W7,mk,ml,mm,gZ,qn,wi,mn,W8,W9,avE,avF,cR,wj,wk,wl int32
var Xa,Xb,qo,a2,mo,avG,avH,Xc,avI,Xd,avJ,Xe,Xf,Xg,g0,avK int32
var avL,eF,avM,Xh,Xi,avN,Xj,Xk,Xl,avO,avP,Xm,avQ,wm,wn,wo int32
var Xn,cS,wp,wq,Xo,Xp,Xq,avR,wr,avS,Xr,qp,a3,mp,avT,avU int32
var Xs,avV,Xt,avW,Xu,Xv,Xw,g1,avX,avY,eG,avZ,Xx,Xy,av0,Xz int32
var XA,XB,av1,av2,XC,mq,mr,ms,g2,qq,ws,mt,XD,XE,av3,av4 int32
var cT,wt,wu,wv,XF,XG,qr,a4,mu,av5,av6,XH,av7,XI,av8,XJ int32
var XK,XL,g3,av9,awa,eH,awb,XM,XN,awc,XO,XP,XQ,awd,awe,XR int32
var awf,ww,wx,wy,XS,cU,wz,wA,XT,XU,XV,awg,wB,awh,XW,qs int32
var a5,mv,awi,awj,XX,awk,XY,awl,XZ,X0,X1,g4,awm,awn,eI,awo int32
var X2,X3,awp,X4,X5,X6,awq,awr,X7,mw,mx,my,g5,qt,wC,mz int32
var X8,X9,aws,awt,cV,wD,wE,wF,Ya,Yb,qu,a6,mA,awu,awv,Yc int32
var aww,Yd,awx,Ye,Yf,Yg,g6,awy,awz,eJ,awA,Yh,Yi,awB,Yj,Yk int32
var Yl,awC,awD,Ym,awE,wG,wH,wI,Yn,cW,wJ,wK,Yo,Yp,Yq,awF int32
var wL,awG,Yr,qv,a7,mB,awH,awI,Ys,awJ,Yt,awK,Yu,Yv,Yw,g7 int32
var awL,awM,eK,awN,Yx,Yy,awO,Yz,YA,YB,awP,awQ,YC,mC,mD,mE int32
var g8,qw,wM,mF,YD,YE,awR,awS,cX,wN,wO,wP,YF,YG,qx,a8 int32
var mG,awT,awU,YH,awV,YI,awW,YJ,YK,YL,g9,awX,awY,eL,awZ,YM int32
var YN,aw0,YO,YP,YQ,aw1,aw2,YR,aw3,wQ,wR,wS,YS,cY,wT,wU int32
var YT,YU,YV,aw4,wV,aw5,YW,qy,a9,mH,aw6,aw7,YX,aw8,YY,aw9 int32
var YZ,Y0,Y1,ha,axa,axb,eM,axc,Y2,Y3,axd,Y4,Y5,Y6,axe,axf int32
var Y7,mI,mJ,mK,hb,qz,wW,mL,Y8,Y9,axg,axh,cZ,wX,wY,wZ int32
var Za,Zb,qA,ba,mM,axi,axj,Zc,axk,Zd,axl,Ze,Zf,Zg,hc,axm int32
var axn,eN,axo,Zh,Zi,axp,Zj,Zk,Zl,axq,axr,Zm,axs,w0,w1,w2 int32
var Zn,c0,w3,w4,Zo,Zp,Zq,axt,w5,axu,Zr,qB,bb,mN,axv,axw int32
var Zs,axx,Zt,axy,Zu,Zv,Zw,hd,axz,axA,eO,axB,Zx,Zy,axC,Zz int32
var ZA,ZB,axD,axE,ZC,mO,mP,mQ,he,qC,w6,mR,ZD,ZE,axF,axG int32
var c1,w7,w8,w9,ZF,ZG,qD,bc,mS,axH,axI,ZH,axJ,ZI,axK,ZJ int32
var ZK,ZL,hf,axL,axM,eP,axN,ZM,ZN,axO,ZO,ZP,ZQ,axP,axQ,ZR int32
var axR,xa,xb,xc,ZS,c2,xd,xe,ZT,ZU,ZV,axS,xf,axT,ZW,qE int32
var bd,mT,axU,axV,ZX,axW,ZY,axX,ZZ,Z0,Z1,hg,axY,axZ,eQ,ax0 int32
var Z2,Z3,ax1,Z4,Z5,Z6,ax2,ax3,Z7,be,hh,hi,mU,qF,xg,mV int32
var Z8,Z9,ax4,ax5,c3,xh,xi,xj,aaa,aab,qG,bf,mW,ax6,ax7,aac int32
var ax8,aad,ax9,aae,aaf,aag,hj,aya,ayb,eR,ayc,aah,aai,ayd,aaj,aak int32
var aal,aye,ayf,aam,ayg,xk,xl,xm,aan,c4,xn,xo,aao,aap,aaq,ayh int32
var xp,ayi,aar,qH,bg,mX,ayj,ayk,aas,ayl,aat,aym,aau,aav,aaw,hk int32
var ayn,ayo,eS,ayp,aax,aay,ayq,aaz,aaA,aaB,ayr,ays,aaC,aaD,aaE,qI int32
var bh,mY,ayt,ayu,aaF,ayv,aaG,ayw,aaH,aaI,aaJ,hl,ayx,ayy,eT,ayz int32
var aaK,aaL,ayA,aaM,aaN,aaO,ayB,ayC,aaP,ayD,hm,qJ,qK,aaQ,aaR,ayE int32
var ayF,qL,xq,xr,aaS,eU,ayG,aaT,aaU,aaV,aaW,xs,ayH,ayI,ayJ,aaX int32
var aaY,aaZ,aa0,aa1,ayK,ayL,qM,ayM,ayN,aa2,aa3,ayO,ayP,ayQ,aa4,aa5 int32
var aa6,aa7,xt,xu,aa8,aa9,ayR,aba,hn int32
var ayS,ayT,ayU,ayV,ayW,ayX int64
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=abK,abP,abY,ab3,acc,ach,acq,acv,acE,acJ,acS,acX,ac6,adb,adk,adp
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ady,adD,adM,adR,ad0,ad5,aee,aej,aes,aex,aeG,aeL,aeU,aeZ,ae8,afd
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=afm,afr,afy,afD,afL,afQ,afX,af2,aga,agf,agm,agr,agz,agE,agL,agQ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=agY,ag3,aha,ahf,ahn,ahs,ahz,ahE,ahM,ahR,ahY,ah3,aib,aig,ain,ais
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aiA,aiF,aiM,aiR,aiZ,ai4,ajb,ajg,ajo,ajt,ajA,ajF,ajN,ajS,ajZ,aj4
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=akc,akh,ako,akt,akB,akG,akN,akS,ak0,ak5,alc,alh,alp,alu,alB,alG
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=alO,alT,al0,al5,amd,ami,amp,amu,amC,amH,amO,amT,am1,am6,and,ani
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=anq,anv,anD,anI,anQ,anV,an2,an7,aof,aok,aor,aow,aoE,aoJ,aoQ,aoV
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ao3,ao8,apf,apk,aps,apx,apE,apJ,apR,apW,ap3,ap8,aqg,aql,aqs,aqx
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aqF,aqK,aqR,aqW,aq4,aq9,arg,arl,art,ary,arF,arK,arS,arX,ar4,ar9
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=ash,asm,ast,asy,asG,asL,asS,asX,as5,ata,ath,atm,atu,atz,atG,atL
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=atT,atY,at5,aua,aui,aun,auu,auz,auH,auM,auT,auY,au6,avb,avi,avn
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=avv,avA,avH,avM,avU,avZ,av6,awb,awj,awo,awv,awA,awI,awN,awU,awZ
_,_,_,_,_,_,_,_,_,_,_,_,_,_,_,_=aw7,axc,axj,axo,axw,axB,axI,axN,axV,ax0,ax7,ayc,ayk,ayp,ayu,ayz
qN=0
abb=m.G0
abc=m.G4
if abb-abc<65536{goto ap
}
abd=m.G0
f=abd-560
m.G0=f
b2= *_i32(a,uint32(l0)+364)
*_i32(a,uint32(f)+44)=l0
ayS= *_i64(a,uint32(b2)+20)
*_i64(a,uint32(f)+20)=ayS
ayT= *_i64(a,uint32(b2)+28)
*_i64(a,uint32(f)+28)=ayT
ayU= *_i64(a,uint32(b2)+36)
*_i64(a,uint32(f)+36)=ayU
xv= *_i32(a,uint32(l0)+24)
eV= *_i32(a,uint32(xv))
*_i32(a,uint32(f)+12)=eV
eW= *_i32(a,uint32(xv)+4)
*_i32(a,uint32(f)+16)=eW
abe= *_i32(a,uint32(l0)+200)
if abe==0{hq=eW
hr=eV
goto c
}
abf= *_i32(a,uint32(b2)+44)
if abf!=0{hq=eW
hr=eV
goto c
}
if 511<uint32(eW){goto aq
}
qO=f+48
ar:abg= *_i32(a,uint32(b2)+48)
xw= *_i32(a,uint32(f)+20)
qP= *_i32(a,uint32(f)+24)
if 24<qP{goto as
}
qQ=40-qP
ho=qO
at:abh=0
*_u8(a,uint32(ho)+1)=uint8(abh)
xx=int32(uint32(xw)>>(uint(qQ-16)%32))
*_u8(a,uint32(ho))=uint8(xx)
xy=255
if xx&xy==xy{goto au
}
qR=ho+1
av:qS=qQ-8
if 15<qS{qQ=qS
ho=qR
goto at
}
eX=qR
mZ=qS-8
aw:if mZ!=0{goto ax
}
m0=eX
ay: *_i64(a,uint32(f)+20)=137438953472
if uint32(eW)<=511{goto az
}
*_i32(a,uint32(f)+16)=eV-m0+eW
m2=m0
f:xL=1
*_i32(a,uint32(f)+12)=m2+xL
abn=255
*_u8(a,uint32(m2))=uint8(abn)
hp= *_i32(a,uint32(f)+44)
abo= *_i32(a,uint32(f)+16)
xM=abo-xL
if xM==0{goto aA
}
xN=f+12
xO=xM
aB:xP= *_i32(a,uint32(xN))
abt=abg-48
*_u8(a,uint32(xP))=uint8(abt)
xQ=1
qZ=xO-xQ
*_i32(a,uint32(f)+16)=qZ
xR=xP+xQ
*_i32(a,uint32(f)+12)=xR
if qZ==0{goto aC
}
m3=qZ
m4=xR
aD:xU= *_i32(a,uint32(hp)+244)
if xU<=0{hq=m3
hr=m4
goto c
}
xV=xU<<2
if xV==0{hq=m3
hr=m4
goto c
}
base.MemoryFill(m,f+28,int32(0),xV)
hq=m3
hr=m4
c:xW=1
abx= *_i32(a,uint32(l0)+272)
if 0<abx{goto aE
}
aa4=hq
aa5=hr
aF:aa6= *_i32(a,uint32(l0)+24)
*_i32(a,uint32(aa6)+4)=aa4
*_i32(a,uint32(aa6))=aa5
aa7=20
xt=b2+aa7
xu=f+aa7
ayV= *_i64(a,uint32(xu)+16)
*_i64(a,uint32(xt)+16)=ayV
ayW= *_i64(a,uint32(xu)+8)
*_i64(a,uint32(xt)+8)=ayW
ayX= *_i64(a,uint32(xu))
*_i64(a,uint32(xt))=ayX
aa8= *_i32(a,uint32(l0)+200)
if aa8==0{hn=xW
goto b
}
aa9= *_i32(a,uint32(b2)+44)
if aa9!=0{goto aG
}
ayR= *_i32(a,uint32(b2)+48)
*_i32(a,uint32(b2)+48)=(ayR+1)&7
aba=aa8
aH: *_i32(a,uint32(b2)+44)=aba-1
hn=xW
b:m.G0=f+560
return hn
ap:base.Wasm_trap_unreachable()
for{}
aq:qO=eV
goto ar
as:eX=qO
mZ=32-qP
goto aw
au:qR=ho+2
goto av
ax:abi=0
*_u8(a,uint32(eX)+1)=uint8(abi)
qT=255
xz=int32(int64(xw<<(uint(8-mZ)%32))|int64(int32(uint32(qT)>>(uint(mZ)%32))))
*_u8(a,uint32(eX))=uint8(xz)
if xz&qT==qT{goto aI
}
xA=eX+1
aJ:m0=xA
goto ay
aI:xA=eX+2
goto aJ
az:xB=m0-(f+48)
if xB==0{m2=eV
goto f
}
m1=xB
qU=eW
xC=eV
qV=f+48
aK:if uint32(m1)<uint32(qU){goto aL
}
c5=qU
aM:if c5!=0{goto aN
}
aO:abj= *_i32(a,uint32(f)+12)
xD=abj+c5
*_i32(a,uint32(f)+12)=xD
xE= *_i32(a,uint32(f)+16)
xF=xE-c5
*_i32(a,uint32(f)+16)=xF
if c5==xE{goto aP
}
xJ=xF
qX=xD
aQ:xK=m1-c5
if xK!=0{m1=xK
qU=xJ
xC=qX
qV=c5+qV
goto aK
}
m2=qX
goto f
aR:hn=qN
goto b
aL:c5=m1
goto aM
aN:base.MemoryCopy(m,xC,qV,c5)
goto aO
aP:xG= *_i32(a,uint32(f)+44)
qW= *_i32(a,uint32(xG)+24)
abk= *_i32(a,uint32(qW)+12)
abl=m.T0[abk].(func(*base.Module,int32)int32)(m,xG)
a=m.M
abm=m.ExcPending
if abm!=0{goto a
}
if abl==0{goto aR
}
xH= *_i32(a,uint32(qW))
*_i32(a,uint32(f)+12)=xH
xI= *_i32(a,uint32(qW)+4)
*_i32(a,uint32(f)+16)=xI
xJ=xI
qX=xH
goto aQ
a:return 0
aA:qY= *_i32(a,uint32(hp)+24)
abp= *_i32(a,uint32(qY)+12)
abq=m.T0[abp].(func(*base.Module,int32)int32)(m,hp)
a=m.M
abr=m.ExcPending
if abr!=0{goto a
}
if abq==0{hn=qN
goto b
}
abs= *_i32(a,uint32(qY)+4)
xN=qY
xO=abs
goto aB
aC:q0= *_i32(a,uint32(hp)+24)
abu= *_i32(a,uint32(q0)+12)
abv=m.T0[abu].(func(*base.Module,int32)int32)(m,hp)
a=m.M
abw=m.ExcPending
if abw!=0{goto a
}
if abv==0{hn=qN
goto b
}
xS= *_i32(a,uint32(q0))
*_i32(a,uint32(f)+12)=xS
xT= *_i32(a,uint32(q0)+4)
*_i32(a,uint32(f)+16)=xT
m3=xT
m4=xS
goto aD
aE:m5=l1
q1=l0+276
xX=0
aS:d= *_i32(a,uint32(m5))
aby= *_i32(a,uint32(q1))
q2=2
xY=aby<<(uint(q2)%32)
xZ=f+28+xY
abz= *_i32(a,uint32(xZ))
x0= *_i32(a,uint32(xY+(l0+248)))
abA= *_i32(a,uint32(x0)+20)
x1= *_i32(a,uint32(b2+52+abA<<(uint(q2)%32)))
abB= *_i32(a,uint32(x0)+24)
b= *_i32(a,uint32(b2+68+abB<<(uint(q2)%32)))
abC=m.G0
x2=512
hs=abC-x2
m.G0=hs
c=f+12
q3= *_i32(a,uint32(c)+32)
x3= *_i32(a,uint32(q3)+56)
x4= *_i32(a,uint32(c)+4)
if uint32(x2)<=uint32(x4){goto aT
}
b3=hs
aU:x5= *_i32(a,uint32(c)+8)
x6= *_i32(a,uint32(c)+12)
abE=int32(*_i16(a,uint32(d)))
q4=abE-abz
q5=q4>>31
eY=int32(*_u8(a,uint32(q4^q5-q5)+uint32(_consts[2])))
if x3+3<eY{goto aV
}
aW:x8= -1
abH= *_i32(a,uint32(x1+eY<<2))
q6=int32(int64((q5+q4)&int32(int64(x8<<(uint(eY)%32))^int64(x8)))|int64(abH<<(uint(eY)%32)))
abI=int32(*_i8(a,uint32(eY+x1)+1024))
x9=abI+eY
m6=x6-x9
if m6<0{goto aX
}
bM=b3
m7=m6
m8=int32(int64(x5<<(uint(x9)%32))|int64(q6))
aY:e=x3+2
m9=int32(*_i16(a,uint32(d)+2))
if m9==0{goto aZ
}
q7=m9>>31
e0=int32(*_u8(a,uint32(q7^m9-q7)+uint32(_consts[2])))
if e<e0{goto a0
}
a1:yn= -1
abV= *_i32(a,uint32(b+e0<<2))
q8=int32(int64((q7+m9)&int32(int64(yn<<(uint(e0)%32))^int64(yn)))|int64(abV<<(uint(e0)%32)))
abW=int32(*_i8(a,uint32(e0+b)+1024))
yo=abW+e0
na=m7-yo
if na<0{goto a2
}
bi=bM
hv=na
hw=int32(int64(m8<<(uint(yo)%32))|int64(q8))
nb=0
g:nc=int32(*_i16(a,uint32(d)+16))
if nc==0{goto a3
}
q9=nc>>31
hx=int32(*_u8(a,uint32(q9^nc-q9)+uint32(_consts[2])))
if e<hx{goto a4
}
a5:yC= -1
yD=hx+nb
ab9= *_i32(a,uint32(b+yD<<2))
ra=int32(int64((q9+nc)&int32(int64(yC<<(uint(hx)%32))^int64(yC)))|int64(ab9<<(uint(hx)%32)))
aca=int32(*_i8(a,uint32(yD+b)+1024))
yE=aca+hx
nd=hv-yE
if nd<0{goto a6
}
bj=bi
hz=nd
hA=int32(int64(hw<<(uint(yE)%32))|int64(ra))
ne=0
h:nf=int32(*_i16(a,uint32(d)+32))
if nf==0{goto a7
}
rb=nf>>31
hB=int32(*_u8(a,uint32(rb^nf-rb)+uint32(_consts[2])))
if e<hB{goto a8
}
a9:yS= -1
yT=hB+ne
acn= *_i32(a,uint32(b+yT<<2))
rc=int32(int64((rb+nf)&int32(int64(yS<<(uint(hB)%32))^int64(yS)))|int64(acn<<(uint(hB)%32)))
aco=int32(*_i8(a,uint32(yT+b)+1024))
yU=aco+hB
ng=hz-yU
if ng<0{goto ba
}
bk=bj
hD=ng
hE=int32(int64(hA<<(uint(yU)%32))|int64(rc))
nh=0
i:ni=int32(*_i16(a,uint32(d)+18))
if ni==0{goto bb
}
rd=ni>>31
hF=int32(*_u8(a,uint32(rd^ni-rd)+uint32(_consts[2])))
if e<hF{goto bc
}
bd:y8= -1
y9=hF+nh
acB= *_i32(a,uint32(b+y9<<2))
re=int32(int64((rd+ni)&int32(int64(y8<<(uint(hF)%32))^int64(y8)))|int64(acB<<(uint(hF)%32)))
acC=int32(*_i8(a,uint32(y9+b)+1024))
za=acC+hF
nj=hD-za
if nj<0{goto be
}
bl=bk
hH=nj
hI=int32(int64(hE<<(uint(za)%32))|int64(re))
nk=0
j:nl=int32(*_i16(a,uint32(d)+4))
if nl==0{goto bf
}
rf=nl>>31
hJ=int32(*_u8(a,uint32(rf^nl-rf)+uint32(_consts[2])))
if e<hJ{goto bg
}
bh:zo= -1
zp=hJ+nk
acP= *_i32(a,uint32(b+zp<<2))
rg=int32(int64((rf+nl)&int32(int64(zo<<(uint(hJ)%32))^int64(zo)))|int64(acP<<(uint(hJ)%32)))
acQ=int32(*_i8(a,uint32(zp+b)+1024))
zq=acQ+hJ
nm=hH-zq
if nm<0{goto bi
}
bm=bl
hL=nm
hM=int32(int64(hI<<(uint(zq)%32))|int64(rg))
nn=0
k:no=int32(*_i16(a,uint32(d)+6))
if no==0{goto bj
}
rh=no>>31
hN=int32(*_u8(a,uint32(rh^no-rh)+uint32(_consts[2])))
if e<hN{goto bk
}
bl:zE= -1
zF=hN+nn
ac3= *_i32(a,uint32(b+zF<<2))
ri=int32(int64((rh+no)&int32(int64(zE<<(uint(hN)%32))^int64(zE)))|int64(ac3<<(uint(hN)%32)))
ac4=int32(*_i8(a,uint32(zF+b)+1024))
zG=ac4+hN
np=hL-zG
if np<0{goto bm
}
bn=bm
hP=np
hQ=int32(int64(hM<<(uint(zG)%32))|int64(ri))
nq=0
l:nr=int32(*_i16(a,uint32(d)+20))
if nr==0{goto bn
}
rj=nr>>31
hR=int32(*_u8(a,uint32(rj^nr-rj)+uint32(_consts[2])))
if e<hR{goto bo
}
bp:zU= -1
zV=hR+nq
adh= *_i32(a,uint32(b+zV<<2))
rk=int32(int64((rj+nr)&int32(int64(zU<<(uint(hR)%32))^int64(zU)))|int64(adh<<(uint(hR)%32)))
adi=int32(*_i8(a,uint32(zV+b)+1024))
zW=adi+hR
ns=hP-zW
if ns<0{goto bq
}
bo=bn
hT=ns
hU=int32(int64(hQ<<(uint(zW)%32))|int64(rk))
nt=0
m:nu=int32(*_i16(a,uint32(d)+34))
if nu==0{goto br
}
rl=nu>>31
hV=int32(*_u8(a,uint32(rl^nu-rl)+uint32(_consts[2])))
if e<hV{goto bs
}
bt:Aa= -1
Ab=hV+nt
adv= *_i32(a,uint32(b+Ab<<2))
rm=int32(int64((rl+nu)&int32(int64(Aa<<(uint(hV)%32))^int64(Aa)))|int64(adv<<(uint(hV)%32)))
adw=int32(*_i8(a,uint32(Ab+b)+1024))
Ac=adw+hV
nv=hT-Ac
if nv<0{goto bu
}
bp=bo
hX=nv
hY=int32(int64(hU<<(uint(Ac)%32))|int64(rm))
nw=0
n:nx=int32(*_i16(a,uint32(d)+48))
if nx==0{goto bv
}
rn=nx>>31
hZ=int32(*_u8(a,uint32(rn^nx-rn)+uint32(_consts[2])))
if e<hZ{goto bw
}
bx:Aq= -1
Ar=hZ+nw
adJ= *_i32(a,uint32(b+Ar<<2))
ro=int32(int64((rn+nx)&int32(int64(Aq<<(uint(hZ)%32))^int64(Aq)))|int64(adJ<<(uint(hZ)%32)))
adK=int32(*_i8(a,uint32(Ar+b)+1024))
As=adK+hZ
ny=hX-As
if ny<0{goto by
}
bq=bp
h1=ny
h2=int32(int64(hY<<(uint(As)%32))|int64(ro))
nz=0
o:nA=int32(*_i16(a,uint32(d)+64))
if nA==0{goto bz
}
rp=nA>>31
h3=int32(*_u8(a,uint32(rp^nA-rp)+uint32(_consts[2])))
if e<h3{goto bA
}
bB:AG= -1
AH=h3+nz
adX= *_i32(a,uint32(b+AH<<2))
rq=int32(int64((rp+nA)&int32(int64(AG<<(uint(h3)%32))^int64(AG)))|int64(adX<<(uint(h3)%32)))
adY=int32(*_i8(a,uint32(AH+b)+1024))
AI=adY+h3
nB=h1-AI
if nB<0{goto bC
}
br=bq
h5=nB
h6=int32(int64(h2<<(uint(AI)%32))|int64(rq))
nC=0
p:nD=int32(*_i16(a,uint32(d)+50))
if nD==0{goto bD
}
rr=nD>>31
h7=int32(*_u8(a,uint32(rr^nD-rr)+uint32(_consts[2])))
if e<h7{goto bE
}
bF:AW= -1
AX=h7+nC
aeb= *_i32(a,uint32(b+AX<<2))
rs=int32(int64((rr+nD)&int32(int64(AW<<(uint(h7)%32))^int64(AW)))|int64(aeb<<(uint(h7)%32)))
aec=int32(*_i8(a,uint32(AX+b)+1024))
AY=aec+h7
nE=h5-AY
if nE<0{goto bG
}
bs=br
h9=nE
ia=int32(int64(h6<<(uint(AY)%32))|int64(rs))
nF=0
q:nG=int32(*_i16(a,uint32(d)+36))
if nG==0{goto bH
}
rt=nG>>31
ib=int32(*_u8(a,uint32(rt^nG-rt)+uint32(_consts[2])))
if e<ib{goto bI
}
bJ:Bc= -1
Bd=ib+nF
aep= *_i32(a,uint32(b+Bd<<2))
ru=int32(int64((rt+nG)&int32(int64(Bc<<(uint(ib)%32))^int64(Bc)))|int64(aep<<(uint(ib)%32)))
aeq=int32(*_i8(a,uint32(Bd+b)+1024))
Be=aeq+ib
nH=h9-Be
if nH<0{goto bK
}
bt=bs
id=nH
ie=int32(int64(ia<<(uint(Be)%32))|int64(ru))
nI=0
r:nJ=int32(*_i16(a,uint32(d)+22))
if nJ==0{goto bL
}
rv=nJ>>31
ig=int32(*_u8(a,uint32(rv^nJ-rv)+uint32(_consts[2])))
if e<ig{goto bM
}
bN:Bs= -1
Bt=ig+nI
aeD= *_i32(a,uint32(b+Bt<<2))
rw=int32(int64((rv+nJ)&int32(int64(Bs<<(uint(ig)%32))^int64(Bs)))|int64(aeD<<(uint(ig)%32)))
aeE=int32(*_i8(a,uint32(Bt+b)+1024))
Bu=aeE+ig
nK=id-Bu
if nK<0{goto bO
}
bu=bt
ii=nK
ij=int32(int64(ie<<(uint(Bu)%32))|int64(rw))
nL=0
s:nM=int32(*_i16(a,uint32(d)+8))
if nM==0{goto bP
}
rx=nM>>31
ik=int32(*_u8(a,uint32(rx^nM-rx)+uint32(_consts[2])))
if e<ik{goto bQ
}
bR:BI= -1
BJ=ik+nL
aeR= *_i32(a,uint32(b+BJ<<2))
ry=int32(int64((rx+nM)&int32(int64(BI<<(uint(ik)%32))^int64(BI)))|int64(aeR<<(uint(ik)%32)))
aeS=int32(*_i8(a,uint32(BJ+b)+1024))
BK=aeS+ik
nN=ii-BK
if nN<0{goto bS
}
bv=bu
im=nN
in=int32(int64(ij<<(uint(BK)%32))|int64(ry))
nO=0
t:nP=int32(*_i16(a,uint32(d)+10))
if nP==0{goto bT
}
rz=nP>>31
io=int32(*_u8(a,uint32(rz^nP-rz)+uint32(_consts[2])))
if e<io{goto bU
}
bV:BY= -1
BZ=io+nO
ae5= *_i32(a,uint32(b+BZ<<2))
rA=int32(int64((rz+nP)&int32(int64(BY<<(uint(io)%32))^int64(BY)))|int64(ae5<<(uint(io)%32)))
ae6=int32(*_i8(a,uint32(BZ+b)+1024))
B0=ae6+io
nQ=im-B0
if nQ<0{goto bW
}
bw=bv
iq=nQ
ir=int32(int64(in<<(uint(B0)%32))|int64(rA))
nR=0
u:nS=int32(*_i16(a,uint32(d)+24))
if nS==0{goto bX
}
rB=nS>>31
is=int32(*_u8(a,uint32(rB^nS-rB)+uint32(_consts[2])))
if e<is{goto bY
}
bZ:Ce= -1
Cf=is+nR
afj= *_i32(a,uint32(b+Cf<<2))
rC=int32(int64((rB+nS)&int32(int64(Ce<<(uint(is)%32))^int64(Ce)))|int64(afj<<(uint(is)%32)))
afk=int32(*_i8(a,uint32(Cf+b)+1024))
Cg=afk+is
nT=iq-Cg
if nT<0{goto b0
}
y=bw
fh=nT
fi=int32(int64(ir<<(uint(Cg)%32))|int64(rC))
iu=0
v:nU=int32(*_i16(a,uint32(d)+38))
if nU!=0{goto b1
}
bx=y
iy=fh
iz=fi
iA=iu+16
b2:nX=int32(*_i16(a,uint32(d)+52))
if nX!=0{goto b3
}
by=bx
iE=iy
iF=iz
iG=iA+16
b4:n2=int32(*_i16(a,uint32(d)+66))
if n2!=0{goto b5
}
bz=by
iK=iE
iL=iF
iM=iG+16
b6:n7=int32(*_i16(a,uint32(d)+80))
if n7!=0{goto b7
}
bA=bz
iQ=iK
iR=iL
iS=iM+16
b8:oc=int32(*_i16(a,uint32(d)+96))
if oc!=0{goto b9
}
bB=bA
iW=iQ
iX=iR
iY=iS+16
ca:oh=int32(*_i16(a,uint32(d)+82))
if oh!=0{goto cb
}
bC=bB
i2=iW
i3=iX
i4=iY+16
cc:om=int32(*_i16(a,uint32(d)+68))
if om!=0{goto cd
}
bD=bC
i8=i2
i9=i3
ja=i4+16
ce:or=int32(*_i16(a,uint32(d)+54))
if or!=0{goto cf
}
bE=bD
je=i8
jf=i9
jg=ja+16
cg:ow=int32(*_i16(a,uint32(d)+40))
if ow!=0{goto ch
}
bF=bE
jk=je
jl=jf
jm=jg+16
ci:oB=int32(*_i16(a,uint32(d)+26))
if oB!=0{goto cj
}
bG=bF
jq=jk
jr=jl
js=jm+16
ck:oG=int32(*_i16(a,uint32(d)+12))
if oG!=0{goto cl
}
bH=bG
jw=jq
jx=jr
jy=js+16
cm:oL=int32(*_i16(a,uint32(d)+14))
if oL!=0{goto cn
}
bI=bH
jC=jw
jD=jx
jE=jy+16
co:oQ=int32(*_i16(a,uint32(d)+28))
if oQ!=0{goto cp
}
bJ=bI
jI=jC
jJ=jD
jK=jE+16
cq:oV=int32(*_i16(a,uint32(d)+42))
if oV!=0{goto cr
}
bK=bJ
jO=jI
jP=jJ
jQ=jK+16
cs:o0=int32(*_i16(a,uint32(d)+56))
if o0!=0{goto ct
}
bL=bK
jU=jO
jV=jP
jW=jQ+16
cu:o5=int32(*_i16(a,uint32(d)+70))
if o5!=0{goto cv
}
pa=bL
pb=jU
pc=jV
j0=jW+16
cw:pd=int32(*_i16(a,uint32(d)+84))
if pd==0{j4=pa
j5=pb
j6=pc
fR=j0+16
goto w
}
sq=pd>>31
j1=int32(*_u8(a,uint32(pd^sq-sq)+uint32(_consts[2])))
if e<j1{goto cx
}
cy:if uint32(j0)<256{goto cz
}
b5=pa
sr=pb
ss=j0
st=pc
cA:K5= *_i32(a,uint32(b)+960)
K6=int32(*_i8(a,uint32(b)+1264))
pe=sr-K6
if pe<0{goto cB
}
su=b5
sv=int32(int64(K5)|int64(st<<(uint(K6)%32)))
sw=pe
cC:Li=ss-256
if 511<uint32(ss){b5=su
sr=sw
ss=Li
st=sv
goto cA
}
b6=su
sx=sw
sy=sv
Lj=Li
cD:Lk= -1
Ll=Lj+j1
ama= *_i32(a,uint32(b+Ll<<2))
sz=int32(int64((pd+sq)&int32(int64(Lk<<(uint(j1)%32))^int64(Lk)))|int64(ama<<(uint(j1)%32)))
amb=int32(*_i8(a,uint32(Ll+b)+1024))
Lm=amb+j1
pf=sx-Lm
if pf<0{goto cE
}
j4=b6
j5=pf
j6=int32(int64(sy<<(uint(Lm)%32))|int64(sz))
fR=0
w:pg=int32(*_i16(a,uint32(d)+98))
if pg==0{ka=j4
kb=j5
kc=j6
fU=fR+16
goto x
}
sA=pg>>31
j7=int32(*_u8(a,uint32(pg^sA-sA)+uint32(_consts[2])))
if e<j7{goto cF
}
cG:if uint32(fR)<256{goto cH
}
b7=j4
sB=j5
sC=fR
sD=j6
cI:LA= *_i32(a,uint32(b)+960)
LB=int32(*_i8(a,uint32(b)+1264))
ph=sB-LB
if ph<0{goto cJ
}
sE=b7
sF=int32(int64(LA)|int64(sD<<(uint(LB)%32)))
sG=ph
cK:LN=sC-256
if 511<uint32(sC){b7=sE
sB=sG
sC=LN
sD=sF
goto cI
}
b8=sE
sH=sG
sI=sF
LO=LN
cL:LP= -1
LQ=LO+j7
amz= *_i32(a,uint32(b+LQ<<2))
sJ=int32(int64((pg+sA)&int32(int64(LP<<(uint(j7)%32))^int64(LP)))|int64(amz<<(uint(j7)%32)))
amA=int32(*_i8(a,uint32(LQ+b)+1024))
LR=amA+j7
pi=sH-LR
if pi<0{goto cM
}
ka=b8
kb=pi
kc=int32(int64(sI<<(uint(LR)%32))|int64(sJ))
fU=0
x:pj=int32(*_i16(a,uint32(d)+112))
if pj==0{kg=ka
kh=kb
ki=kc
fX=fU+16
goto y
}
sK=pj>>31
kd=int32(*_u8(a,uint32(pj^sK-sK)+uint32(_consts[2])))
if e<kd{goto cN
}
cO:if uint32(fU)<256{goto cP
}
b9=ka
sL=kb
sM=fU
sN=kc
cQ:L9= *_i32(a,uint32(b)+960)
Ma=int32(*_i8(a,uint32(b)+1264))
pk=sL-Ma
if pk<0{goto cR
}
sO=b9
sP=int32(int64(L9)|int64(sN<<(uint(Ma)%32)))
sQ=pk
cS:Mm=sM-256
if 511<uint32(sM){b9=sO
sL=sQ
sM=Mm
sN=sP
goto cQ
}
ca=sO
sR=sQ
sS=sP
Mn=Mm
cT:Mo= -1
Mp=Mn+kd
amY= *_i32(a,uint32(b+Mp<<2))
sT=int32(int64((pj+sK)&int32(int64(Mo<<(uint(kd)%32))^int64(Mo)))|int64(amY<<(uint(kd)%32)))
amZ=int32(*_i8(a,uint32(Mp+b)+1024))
Mq=amZ+kd
pl=sR-Mq
if pl<0{goto cU
}
kg=ca
kh=pl
ki=int32(int64(sS<<(uint(Mq)%32))|int64(sT))
fX=0
y:pm=int32(*_i16(a,uint32(d)+114))
if pm==0{km=kg
kn=kh
ko=ki
f0=fX+16
goto z
}
sU=pm>>31
kj=int32(*_u8(a,uint32(pm^sU-sU)+uint32(_consts[2])))
if e<kj{goto cV
}
cW:if uint32(fX)<256{goto cX
}
cb=kg
sV=kh
sW=fX
sX=ki
cY:ME= *_i32(a,uint32(b)+960)
MF=int32(*_i8(a,uint32(b)+1264))
pn=sV-MF
if pn<0{goto cZ
}
sY=cb
sZ=int32(int64(ME)|int64(sX<<(uint(MF)%32)))
s0=pn
c0:MR=sW-256
if 511<uint32(sW){cb=sY
sV=s0
sW=MR
sX=sZ
goto cY
}
cc=sY
s1=s0
s2=sZ
MS=MR
c1:MT= -1
MU=MS+kj
ann= *_i32(a,uint32(b+MU<<2))
s3=int32(int64((pm+sU)&int32(int64(MT<<(uint(kj)%32))^int64(MT)))|int64(ann<<(uint(kj)%32)))
ano=int32(*_i8(a,uint32(MU+b)+1024))
MV=ano+kj
po=s1-MV
if po<0{goto c2
}
km=cc
kn=po
ko=int32(int64(s2<<(uint(MV)%32))|int64(s3))
f0=0
z:pp=int32(*_i16(a,uint32(d)+100))
if pp==0{ks=km
kt=kn
ku=ko
f3=f0+16
goto A
}
s4=pp>>31
kp=int32(*_u8(a,uint32(pp^s4-s4)+uint32(_consts[2])))
if e<kp{goto c3
}
c4:if uint32(f0)<256{goto c5
}
cd=km
s5=kn
s6=f0
s7=ko
c6:M9= *_i32(a,uint32(b)+960)
Na=int32(*_i8(a,uint32(b)+1264))
pq=s5-Na
if pq<0{goto c7
}
s8=cd
s9=int32(int64(M9)|int64(s7<<(uint(Na)%32)))
ta=pq
c8:Nm=s6-256
if 511<uint32(s6){cd=s8
s5=ta
s6=Nm
s7=s9
goto c6
}
ce=s8
tb=ta
tc=s9
Nn=Nm
c9:No= -1
Np=Nn+kp
anN= *_i32(a,uint32(b+Np<<2))
td=int32(int64((pp+s4)&int32(int64(No<<(uint(kp)%32))^int64(No)))|int64(anN<<(uint(kp)%32)))
anO=int32(*_i8(a,uint32(Np+b)+1024))
Nq=anO+kp
pr=tb-Nq
if pr<0{goto da
}
ks=ce
kt=pr
ku=int32(int64(tc<<(uint(Nq)%32))|int64(td))
f3=0
A:ps=int32(*_i16(a,uint32(d)+86))
if ps==0{ky=ks
kz=kt
kA=ku
f6=f3+16
goto B
}
te=ps>>31
kv=int32(*_u8(a,uint32(ps^te-te)+uint32(_consts[2])))
if e<kv{goto db
}
dc:if uint32(f3)<256{goto dd
}
cf=ks
tf=kt
tg=f3
th=ku
de:NE= *_i32(a,uint32(b)+960)
NF=int32(*_i8(a,uint32(b)+1264))
pt=tf-NF
if pt<0{goto df
}
ti=cf
tj=int32(int64(NE)|int64(th<<(uint(NF)%32)))
tk=pt
dg:NR=tg-256
if 511<uint32(tg){cf=ti
tf=tk
tg=NR
th=tj
goto de
}
cg=ti
tl=tk
tm=tj
NS=NR
dh:NT= -1
NU=NS+kv
aoc= *_i32(a,uint32(b+NU<<2))
tn=int32(int64((ps+te)&int32(int64(NT<<(uint(kv)%32))^int64(NT)))|int64(aoc<<(uint(kv)%32)))
aod=int32(*_i8(a,uint32(NU+b)+1024))
NV=aod+kv
pu=tl-NV
if pu<0{goto di
}
ky=cg
kz=pu
kA=int32(int64(tm<<(uint(NV)%32))|int64(tn))
f6=0
B:pv=int32(*_i16(a,uint32(d)+72))
if pv==0{kE=ky
kF=kz
kG=kA
f9=f6+16
goto C
}
to=pv>>31
kB=int32(*_u8(a,uint32(pv^to-to)+uint32(_consts[2])))
if e<kB{goto dj
}
dk:if uint32(f6)<256{goto dl
}
ch=ky
tp=kz
tq=f6
tr=kA
dm:N9= *_i32(a,uint32(b)+960)
Oa=int32(*_i8(a,uint32(b)+1264))
pw=tp-Oa
if pw<0{goto dn
}
ts=ch
tt=int32(int64(N9)|int64(tr<<(uint(Oa)%32)))
tu=pw
do:Om=tq-256
if 511<uint32(tq){ch=ts
tp=tu
tq=Om
tr=tt
goto dm
}
ci=ts
tv=tu
tw=tt
On=Om
dp:Oo= -1
Op=On+kB
aoB= *_i32(a,uint32(b+Op<<2))
tx=int32(int64((pv+to)&int32(int64(Oo<<(uint(kB)%32))^int64(Oo)))|int64(aoB<<(uint(kB)%32)))
aoC=int32(*_i8(a,uint32(Op+b)+1024))
Oq=aoC+kB
px=tv-Oq
if px<0{goto dq
}
kE=ci
kF=px
kG=int32(int64(tw<<(uint(Oq)%32))|int64(tx))
f9=0
C:py=int32(*_i16(a,uint32(d)+58))
if py==0{kK=kE
kL=kF
kM=kG
gc=f9+16
goto D
}
ty=py>>31
kH=int32(*_u8(a,uint32(py^ty-ty)+uint32(_consts[2])))
if e<kH{goto dr
}
ds:if uint32(f9)<256{goto dt
}
cj=kE
tz=kF
tA=f9
tB=kG
du:OE= *_i32(a,uint32(b)+960)
OF=int32(*_i8(a,uint32(b)+1264))
pz=tz-OF
if pz<0{goto dv
}
tC=cj
tD=int32(int64(OE)|int64(tB<<(uint(OF)%32)))
tE=pz
dw:OR=tA-256
if 511<uint32(tA){cj=tC
tz=tE
tA=OR
tB=tD
goto du
}
ck=tC
tF=tE
tG=tD
OS=OR
dx:OT= -1
OU=OS+kH
ao0= *_i32(a,uint32(b+OU<<2))
tH=int32(int64((py+ty)&int32(int64(OT<<(uint(kH)%32))^int64(OT)))|int64(ao0<<(uint(kH)%32)))
ao1=int32(*_i8(a,uint32(OU+b)+1024))
OV=ao1+kH
pA=tF-OV
if pA<0{goto dy
}
kK=ck
kL=pA
kM=int32(int64(tG<<(uint(OV)%32))|int64(tH))
gc=0
D:pB=int32(*_i16(a,uint32(d)+44))
if pB==0{kQ=kK
kR=kL
kS=kM
gf=gc+16
goto E
}
tI=pB>>31
kN=int32(*_u8(a,uint32(pB^tI-tI)+uint32(_consts[2])))
if e<kN{goto dz
}
dA:if uint32(gc)<256{goto dB
}
cl=kK
tJ=kL
tK=gc
tL=kM
dC:O9= *_i32(a,uint32(b)+960)
Pa=int32(*_i8(a,uint32(b)+1264))
pC=tJ-Pa
if pC<0{goto dD
}
tM=cl
tN=int32(int64(O9)|int64(tL<<(uint(Pa)%32)))
tO=pC
dE:Pm=tK-256
if 511<uint32(tK){cl=tM
tJ=tO
tK=Pm
tL=tN
goto dC
}
cm=tM
tP=tO
tQ=tN
Pn=Pm
dF:Po= -1
Pp=Pn+kN
app= *_i32(a,uint32(b+Pp<<2))
tR=int32(int64((pB+tI)&int32(int64(Po<<(uint(kN)%32))^int64(Po)))|int64(app<<(uint(kN)%32)))
apq=int32(*_i8(a,uint32(Pp+b)+1024))
Pq=apq+kN
pD=tP-Pq
if pD<0{goto dG
}
kQ=cm
kR=pD
kS=int32(int64(tQ<<(uint(Pq)%32))|int64(tR))
gf=0
E:pE=int32(*_i16(a,uint32(d)+30))
if pE==0{kW=kQ
kX=kR
kY=kS
gi=gf+16
goto F
}
tS=pE>>31
kT=int32(*_u8(a,uint32(pE^tS-tS)+uint32(_consts[2])))
if e<kT{goto dH
}
dI:if uint32(gf)<256{goto dJ
}
cn=kQ
tT=kR
tU=gf
tV=kS
dK:PE= *_i32(a,uint32(b)+960)
PF=int32(*_i8(a,uint32(b)+1264))
pF=tT-PF
if pF<0{goto dL
}
tW=cn
tX=int32(int64(PE)|int64(tV<<(uint(PF)%32)))
tY=pF
dM:PR=tU-256
if 511<uint32(tU){cn=tW
tT=tY
tU=PR
tV=tX
goto dK
}
co=tW
tZ=tY
t0=tX
PS=PR
dN:PT= -1
PU=PS+kT
apO= *_i32(a,uint32(b+PU<<2))
t1=int32(int64((pE+tS)&int32(int64(PT<<(uint(kT)%32))^int64(PT)))|int64(apO<<(uint(kT)%32)))
apP=int32(*_i8(a,uint32(PU+b)+1024))
PV=apP+kT
pG=tZ-PV
if pG<0{goto dO
}
kW=co
kX=pG
kY=int32(int64(t0<<(uint(PV)%32))|int64(t1))
gi=0
F:pH=int32(*_i16(a,uint32(d)+46))
if pH==0{k2=kW
k3=kX
k4=kY
gl=gi+16
goto G
}
t2=pH>>31
kZ=int32(*_u8(a,uint32(pH^t2-t2)+uint32(_consts[2])))
if e<kZ{goto dP
}
dQ:if uint32(gi)<256{goto dR
}
cp=kW
t3=kX
t4=gi
t5=kY
dS:P9= *_i32(a,uint32(b)+960)
Qa=int32(*_i8(a,uint32(b)+1264))
pI=t3-Qa
if pI<0{goto dT
}
t6=cp
t7=int32(int64(P9)|int64(t5<<(uint(Qa)%32)))
t8=pI
dU:Qm=t4-256
if 511<uint32(t4){cp=t6
t3=t8
t4=Qm
t5=t7
goto dS
}
cq=t6
t9=t8
ua=t7
Qn=Qm
dV:Qo= -1
Qp=Qn+kZ
aqd= *_i32(a,uint32(b+Qp<<2))
ub=int32(int64((pH+t2)&int32(int64(Qo<<(uint(kZ)%32))^int64(Qo)))|int64(aqd<<(uint(kZ)%32)))
aqe=int32(*_i8(a,uint32(Qp+b)+1024))
Qq=aqe+kZ
pJ=t9-Qq
if pJ<0{goto dW
}
k2=cq
k3=pJ
k4=int32(int64(ua<<(uint(Qq)%32))|int64(ub))
gl=0
G:pK=int32(*_i16(a,uint32(d)+60))
if pK==0{k8=k2
k9=k3
la=k4
gp=gl+16
goto H
}
uc=pK>>31
k5=int32(*_u8(a,uint32(pK^uc-uc)+uint32(_consts[2])))
if e<k5{goto dX
}
dY:if uint32(gl)<256{goto dZ
}
cr=k2
ud=k3
ue=gl
uf=k4
d0:QE= *_i32(a,uint32(b)+960)
QF=int32(*_i8(a,uint32(b)+1264))
pL=ud-QF
if pL<0{goto d1
}
ug=cr
uh=int32(int64(QE)|int64(uf<<(uint(QF)%32)))
ui=pL
d2:QR=ue-256
if 511<uint32(ue){cr=ug
ud=ui
ue=QR
uf=uh
goto d0
}
cs=ug
uj=ui
uk=uh
QS=QR
d3:QT= -1
QU=QS+k5
aqC= *_i32(a,uint32(b+QU<<2))
ul=int32(int64((pK+uc)&int32(int64(QT<<(uint(k5)%32))^int64(QT)))|int64(aqC<<(uint(k5)%32)))
aqD=int32(*_i8(a,uint32(QU+b)+1024))
QV=aqD+k5
pM=uj-QV
if pM<0{goto d4
}
k8=cs
k9=pM
la=int32(int64(uk<<(uint(QV)%32))|int64(ul))
gp=0
H:pN=int32(*_i16(a,uint32(d)+74))
if pN==0{le=k8
lf=k9
lg=la
gs=gp+16
goto I
}
um=pN>>31
lb=int32(*_u8(a,uint32(pN^um-um)+uint32(_consts[2])))
if e<lb{goto d5
}
d6:if uint32(gp)<256{goto d7
}
ct=k8
un=k9
uo=gp
up=la
d8:Q9= *_i32(a,uint32(b)+960)
Ra=int32(*_i8(a,uint32(b)+1264))
pO=un-Ra
if pO<0{goto d9
}
uq=ct
ur=int32(int64(Q9)|int64(up<<(uint(Ra)%32)))
us=pO
ea:Rm=uo-256
if 511<uint32(uo){ct=uq
un=us
uo=Rm
up=ur
goto d8
}
cu=uq
ut=us
uu=ur
Rn=Rm
eb:Ro= -1
Rp=Rn+lb
aq1= *_i32(a,uint32(b+Rp<<2))
uv=int32(int64((pN+um)&int32(int64(Ro<<(uint(lb)%32))^int64(Ro)))|int64(aq1<<(uint(lb)%32)))
aq2=int32(*_i8(a,uint32(Rp+b)+1024))
Rq=aq2+lb
pP=ut-Rq
if pP<0{goto ec
}
le=cu
lf=pP
lg=int32(int64(uu<<(uint(Rq)%32))|int64(uv))
gs=0
I:pQ=int32(*_i16(a,uint32(d)+88))
if pQ==0{lk=le
ll=lf
lm=lg
gv=gs+16
goto J
}
uw=pQ>>31
lh=int32(*_u8(a,uint32(pQ^uw-uw)+uint32(_consts[2])))
if e<lh{goto ed
}
ee:if uint32(gs)<256{goto ef
}
cv=le
ux=lf
uy=gs
uz=lg
eg:RE= *_i32(a,uint32(b)+960)
RF=int32(*_i8(a,uint32(b)+1264))
pR=ux-RF
if pR<0{goto eh
}
uA=cv
uB=int32(int64(RE)|int64(uz<<(uint(RF)%32)))
uC=pR
ei:RR=uy-256
if 511<uint32(uy){cv=uA
ux=uC
uy=RR
uz=uB
goto eg
}
cw=uA
uD=uC
uE=uB
RS=RR
ej:RT= -1
RU=RS+lh
arq= *_i32(a,uint32(b+RU<<2))
uF=int32(int64((pQ+uw)&int32(int64(RT<<(uint(lh)%32))^int64(RT)))|int64(arq<<(uint(lh)%32)))
arr=int32(*_i8(a,uint32(RU+b)+1024))
RV=arr+lh
pS=uD-RV
if pS<0{goto ek
}
lk=cw
ll=pS
lm=int32(int64(uE<<(uint(RV)%32))|int64(uF))
gv=0
J:pT=int32(*_i16(a,uint32(d)+102))
if pT==0{lq=lk
lr=ll
ls=lm
gy=gv+16
goto K
}
uG=pT>>31
ln=int32(*_u8(a,uint32(pT^uG-uG)+uint32(_consts[2])))
if e<ln{goto el
}
em:if uint32(gv)<256{goto en
}
cx=lk
uH=ll
uI=gv
uJ=lm
eo:R9= *_i32(a,uint32(b)+960)
Sa=int32(*_i8(a,uint32(b)+1264))
pU=uH-Sa
if pU<0{goto ep
}
uK=cx
uL=int32(int64(R9)|int64(uJ<<(uint(Sa)%32)))
uM=pU
eq:Sm=uI-256
if 511<uint32(uI){cx=uK
uH=uM
uI=Sm
uJ=uL
goto eo
}
cy=uK
uN=uM
uO=uL
Sn=Sm
er:So= -1
Sp=Sn+ln
arP= *_i32(a,uint32(b+Sp<<2))
uP=int32(int64((pT+uG)&int32(int64(So<<(uint(ln)%32))^int64(So)))|int64(arP<<(uint(ln)%32)))
arQ=int32(*_i8(a,uint32(Sp+b)+1024))
Sq=arQ+ln
pV=uN-Sq
if pV<0{goto es
}
lq=cy
lr=pV
ls=int32(int64(uO<<(uint(Sq)%32))|int64(uP))
gy=0
K:pW=int32(*_i16(a,uint32(d)+116))
if pW==0{lw=lq
lx=lr
ly=ls
gB=gy+16
goto L
}
uQ=pW>>31
lt=int32(*_u8(a,uint32(pW^uQ-uQ)+uint32(_consts[2])))
if e<lt{goto et
}
eu:if uint32(gy)<256{goto ev
}
cz=lq
uR=lr
uS=gy
uT=ls
ew:SE= *_i32(a,uint32(b)+960)
SF=int32(*_i8(a,uint32(b)+1264))
pX=uR-SF
if pX<0{goto ex
}
uU=cz
uV=int32(int64(SE)|int64(uT<<(uint(SF)%32)))
uW=pX
ey:SR=uS-256
if 511<uint32(uS){cz=uU
uR=uW
uS=SR
uT=uV
goto ew
}
cA=uU
uX=uW
uY=uV
SS=SR
ez:ST= -1
SU=SS+lt
ase= *_i32(a,uint32(b+SU<<2))
uZ=int32(int64((pW+uQ)&int32(int64(ST<<(uint(lt)%32))^int64(ST)))|int64(ase<<(uint(lt)%32)))
asf=int32(*_i8(a,uint32(SU+b)+1024))
SV=asf+lt
pY=uX-SV
if pY<0{goto eA
}
lw=cA
lx=pY
ly=int32(int64(uY<<(uint(SV)%32))|int64(uZ))
gB=0
L:pZ=int32(*_i16(a,uint32(d)+118))
if pZ==0{lC=lw
lD=lx
lE=ly
gE=gB+16
goto M
}
u0=pZ>>31
lz=int32(*_u8(a,uint32(pZ^u0-u0)+uint32(_consts[2])))
if e<lz{goto eB
}
eC:if uint32(gB)<256{goto eD
}
cB=lw
u1=lx
u2=gB
u3=ly
eE:S9= *_i32(a,uint32(b)+960)
Ta=int32(*_i8(a,uint32(b)+1264))
p0=u1-Ta
if p0<0{goto eF
}
u4=cB
u5=int32(int64(S9)|int64(u3<<(uint(Ta)%32)))
u6=p0
eG:Tm=u2-256
if 511<uint32(u2){cB=u4
u1=u6
u2=Tm
u3=u5
goto eE
}
cC=u4
u7=u6
u8=u5
Tn=Tm
eH:To= -1
Tp=Tn+lz
asD= *_i32(a,uint32(b+Tp<<2))
u9=int32(int64((pZ+u0)&int32(int64(To<<(uint(lz)%32))^int64(To)))|int64(asD<<(uint(lz)%32)))
asE=int32(*_i8(a,uint32(Tp+b)+1024))
Tq=asE+lz
p1=u7-Tq
if p1<0{goto eI
}
lC=cC
lD=p1
lE=int32(int64(u8<<(uint(Tq)%32))|int64(u9))
gE=0
M:p2=int32(*_i16(a,uint32(d)+104))
if p2==0{lI=lC
lJ=lD
lK=lE
gH=gE+16
goto N
}
va=p2>>31
lF=int32(*_u8(a,uint32(p2^va-va)+uint32(_consts[2])))
if e<lF{goto eJ
}
eK:if uint32(gE)<256{goto eL
}
cD=lC
vb=lD
vc=gE
vd=lE
eM:TE= *_i32(a,uint32(b)+960)
TF=int32(*_i8(a,uint32(b)+1264))
p3=vb-TF
if p3<0{goto eN
}
ve=cD
vf=int32(int64(TE)|int64(vd<<(uint(TF)%32)))
vg=p3
eO:TR=vc-256
if 511<uint32(vc){cD=ve
vb=vg
vc=TR
vd=vf
goto eM
}
cE=ve
vh=vg
vi=vf
TS=TR
eP:TT= -1
TU=TS+lF
as2= *_i32(a,uint32(b+TU<<2))
vj=int32(int64((p2+va)&int32(int64(TT<<(uint(lF)%32))^int64(TT)))|int64(as2<<(uint(lF)%32)))
as3=int32(*_i8(a,uint32(TU+b)+1024))
TV=as3+lF
p4=vh-TV
if p4<0{goto eQ
}
lI=cE
lJ=p4
lK=int32(int64(vi<<(uint(TV)%32))|int64(vj))
gH=0
N:p5=int32(*_i16(a,uint32(d)+90))
if p5==0{lO=lI
lP=lJ
lQ=lK
gK=gH+16
goto O
}
vk=p5>>31
lL=int32(*_u8(a,uint32(p5^vk-vk)+uint32(_consts[2])))
if e<lL{goto eR
}
eS:if uint32(gH)<256{goto eT
}
cF=lI
vl=lJ
vm=gH
vn=lK
eU:Ua= *_i32(a,uint32(b)+960)
Ub=int32(*_i8(a,uint32(b)+1264))
p6=vl-Ub
if p6<0{goto eV
}
vo=cF
vp=int32(int64(Ua)|int64(vn<<(uint(Ub)%32)))
vq=p6
eW:Un=vm-256
if 511<uint32(vm){cF=vo
vl=vq
vm=Un
vn=vp
goto eU
}
cG=vo
vr=vq
vs=vp
Uo=Un
eX:Up= -1
Uq=Uo+lL
atr= *_i32(a,uint32(b+Uq<<2))
vt=int32(int64((p5+vk)&int32(int64(Up<<(uint(lL)%32))^int64(Up)))|int64(atr<<(uint(lL)%32)))
ats=int32(*_i8(a,uint32(Uq+b)+1024))
Ur=ats+lL
p7=vr-Ur
if p7<0{goto eY
}
lO=cG
lP=p7
lQ=int32(int64(vs<<(uint(Ur)%32))|int64(vt))
gK=0
O:p8=int32(*_i16(a,uint32(d)+76))
if p8==0{lU=lO
lV=lP
lW=lQ
gN=gK+16
goto P
}
vu=p8>>31
lR=int32(*_u8(a,uint32(p8^vu-vu)+uint32(_consts[2])))
if e<lR{goto eZ
}
e0:if uint32(gK)<256{goto e1
}
cH=lO
vv=lP
vw=gK
vx=lQ
e2:UF= *_i32(a,uint32(b)+960)
UG=int32(*_i8(a,uint32(b)+1264))
p9=vv-UG
if p9<0{goto e3
}
vy=cH
vz=int32(int64(UF)|int64(vx<<(uint(UG)%32)))
vA=p9
e4:US=vw-256
if 511<uint32(vw){cH=vy
vv=vA
vw=US
vx=vz
goto e2
}
cI=vy
vB=vA
vC=vz
UT=US
e5:UU= -1
UV=UT+lR
atQ= *_i32(a,uint32(b+UV<<2))
vD=int32(int64((p8+vu)&int32(int64(UU<<(uint(lR)%32))^int64(UU)))|int64(atQ<<(uint(lR)%32)))
atR=int32(*_i8(a,uint32(UV+b)+1024))
UW=atR+lR
qa=vB-UW
if qa<0{goto e6
}
lU=cI
lV=qa
lW=int32(int64(vC<<(uint(UW)%32))|int64(vD))
gN=0
P:qb=int32(*_i16(a,uint32(d)+62))
if qb==0{l2=lU
l3=lV
l4=lW
gQ=gN+16
goto Q
}
vE=qb>>31
lX=int32(*_u8(a,uint32(qb^vE-vE)+uint32(_consts[2])))
if e<lX{goto e7
}
e8:if uint32(gN)<256{goto e9
}
cJ=lU
vF=lV
vG=gN
vH=lW
fa:Va= *_i32(a,uint32(b)+960)
Vb=int32(*_i8(a,uint32(b)+1264))
qc=vF-Vb
if qc<0{goto fb
}
vI=cJ
vJ=int32(int64(Va)|int64(vH<<(uint(Vb)%32)))
vK=qc
fc:Vn=vG-256
if 511<uint32(vG){cJ=vI
vF=vK
vG=Vn
vH=vJ
goto fa
}
cK=vI
vL=vK
vM=vJ
Vo=Vn
fd:Vp= -1
Vq=Vo+lX
auf= *_i32(a,uint32(b+Vq<<2))
vN=int32(int64((qb+vE)&int32(int64(Vp<<(uint(lX)%32))^int64(Vp)))|int64(auf<<(uint(lX)%32)))
aug=int32(*_i8(a,uint32(Vq+b)+1024))
Vr=aug+lX
qd=vL-Vr
if qd<0{goto fe
}
l2=cK
l3=qd
l4=int32(int64(vM<<(uint(Vr)%32))|int64(vN))
gQ=0
Q:qe=int32(*_i16(a,uint32(d)+78))
if qe==0{l8=l2
l9=l3
ma=l4
gT=gQ+16
goto R
}
vO=qe>>31
l5=int32(*_u8(a,uint32(qe^vO-vO)+uint32(_consts[2])))
if e<l5{goto ff
}
fg:if uint32(gQ)<256{goto fh
}
cL=l2
vP=l3
vQ=gQ
vR=l4
fi:VF= *_i32(a,uint32(b)+960)
VG=int32(*_i8(a,uint32(b)+1264))
qf=vP-VG
if qf<0{goto fj
}
vS=cL
vT=int32(int64(VF)|int64(vR<<(uint(VG)%32)))
vU=qf
fk:VS=vQ-256
if 511<uint32(vQ){cL=vS
vP=vU
vQ=VS
vR=vT
goto fi
}
cM=vS
vV=vU
vW=vT
VT=VS
fl:VU= -1
VV=VT+l5
auE= *_i32(a,uint32(b+VV<<2))
vX=int32(int64((qe+vO)&int32(int64(VU<<(uint(l5)%32))^int64(VU)))|int64(auE<<(uint(l5)%32)))
auF=int32(*_i8(a,uint32(VV+b)+1024))
VW=auF+l5
qg=vV-VW
if qg<0{goto fm
}
l8=cM
l9=qg
ma=int32(int64(vW<<(uint(VW)%32))|int64(vX))
gT=0
R:qh=int32(*_i16(a,uint32(d)+92))
if qh==0{me=l8
mf=l9
mg=ma
gW=gT+16
goto S
}
vY=qh>>31
mb=int32(*_u8(a,uint32(qh^vY-vY)+uint32(_consts[2])))
if e<mb{goto fn
}
fo:if uint32(gT)<256{goto fp
}
cN=l8
vZ=l9
v0=gT
v1=ma
fq:Wa= *_i32(a,uint32(b)+960)
Wb=int32(*_i8(a,uint32(b)+1264))
qi=vZ-Wb
if qi<0{goto fr
}
v2=cN
v3=int32(int64(Wa)|int64(v1<<(uint(Wb)%32)))
v4=qi
fs:Wn=v0-256
if 511<uint32(v0){cN=v2
vZ=v4
v0=Wn
v1=v3
goto fq
}
cO=v2
v5=v4
v6=v3
Wo=Wn
ft:Wp= -1
Wq=Wo+mb
au3= *_i32(a,uint32(b+Wq<<2))
v7=int32(int64((qh+vY)&int32(int64(Wp<<(uint(mb)%32))^int64(Wp)))|int64(au3<<(uint(mb)%32)))
au4=int32(*_i8(a,uint32(Wq+b)+1024))
Wr=au4+mb
qj=v5-Wr
if qj<0{goto fu
}
me=cO
mf=qj
mg=int32(int64(v6<<(uint(Wr)%32))|int64(v7))
gW=0
S:qk=int32(*_i16(a,uint32(d)+106))
if qk==0{mk=me
ml=mf
mm=mg
gZ=gW+16
goto T
}
v8=qk>>31
mh=int32(*_u8(a,uint32(qk^v8-v8)+uint32(_consts[2])))
if e<mh{goto fv
}
fw:if uint32(gW)<256{goto fx
}
cP=me
v9=mf
wa=gW
wb=mg
fy:WF= *_i32(a,uint32(b)+960)
WG=int32(*_i8(a,uint32(b)+1264))
ql=v9-WG
if ql<0{goto fz
}
wc=cP
wd=int32(int64(WF)|int64(wb<<(uint(WG)%32)))
we=ql
fA:WS=wa-256
if 511<uint32(wa){cP=wc
v9=we
wa=WS
wb=wd
goto fy
}
cQ=wc
wf=we
wg=wd
WT=WS
fB:WU= -1
WV=WT+mh
avs= *_i32(a,uint32(b+WV<<2))
wh=int32(int64((qk+v8)&int32(int64(WU<<(uint(mh)%32))^int64(WU)))|int64(avs<<(uint(mh)%32)))
avt=int32(*_i8(a,uint32(WV+b)+1024))
WW=avt+mh
qm=wf-WW
if qm<0{goto fC
}
mk=cQ
ml=qm
mm=int32(int64(wg<<(uint(WW)%32))|int64(wh))
gZ=0
T:qn=int32(*_i16(a,uint32(d)+120))
if qn==0{mq=mk
mr=ml
ms=mm
g2=gZ+16
goto U
}
wi=qn>>31
mn=int32(*_u8(a,uint32(qn^wi-wi)+uint32(_consts[2])))
if e<mn{goto fD
}
fE:if uint32(gZ)<256{goto fF
}
cR=mk
wj=ml
wk=gZ
wl=mm
fG:Xa= *_i32(a,uint32(b)+960)
Xb=int32(*_i8(a,uint32(b)+1264))
qo=wj-Xb
if qo<0{goto fH
}
wm=cR
wn=int32(int64(Xa)|int64(wl<<(uint(Xb)%32)))
wo=qo
fI:Xn=wk-256
if 511<uint32(wk){cR=wm
wj=wo
wk=Xn
wl=wn
goto fG
}
cS=wm
wp=wo
wq=wn
Xo=Xn
fJ:Xp= -1
Xq=Xo+mn
avR= *_i32(a,uint32(b+Xq<<2))
wr=int32(int64((qn+wi)&int32(int64(Xp<<(uint(mn)%32))^int64(Xp)))|int64(avR<<(uint(mn)%32)))
avS=int32(*_i8(a,uint32(Xq+b)+1024))
Xr=avS+mn
qp=wp-Xr
if qp<0{goto fK
}
mq=cS
mr=qp
ms=int32(int64(wq<<(uint(Xr)%32))|int64(wr))
g2=0
U:qq=int32(*_i16(a,uint32(d)+122))
if qq==0{mw=mq
mx=mr
my=ms
g5=g2+16
goto V
}
ws=qq>>31
mt=int32(*_u8(a,uint32(qq^ws-ws)+uint32(_consts[2])))
if e<mt{goto fL
}
fM:if uint32(g2)<256{goto fN
}
cT=mq
wt=mr
wu=g2
wv=ms
fO:XF= *_i32(a,uint32(b)+960)
XG=int32(*_i8(a,uint32(b)+1264))
qr=wt-XG
if qr<0{goto fP
}
ww=cT
wx=int32(int64(XF)|int64(wv<<(uint(XG)%32)))
wy=qr
fQ:XS=wu-256
if 511<uint32(wu){cT=ww
wt=wy
wu=XS
wv=wx
goto fO
}
cU=ww
wz=wy
wA=wx
XT=XS
fR:XU= -1
XV=XT+mt
awg= *_i32(a,uint32(b+XV<<2))
wB=int32(int64((qq+ws)&int32(int64(XU<<(uint(mt)%32))^int64(XU)))|int64(awg<<(uint(mt)%32)))
awh=int32(*_i8(a,uint32(XV+b)+1024))
XW=awh+mt
qs=wz-XW
if qs<0{goto fS
}
mw=cU
mx=qs
my=int32(int64(wA<<(uint(XW)%32))|int64(wB))
g5=0
V:qt=int32(*_i16(a,uint32(d)+108))
if qt==0{mC=mw
mD=mx
mE=my
g8=g5+16
goto W
}
wC=qt>>31
mz=int32(*_u8(a,uint32(qt^wC-wC)+uint32(_consts[2])))
if e<mz{goto fT
}
fU:if uint32(g5)<256{goto fV
}
cV=mw
wD=mx
wE=g5
wF=my
fW:Ya= *_i32(a,uint32(b)+960)
Yb=int32(*_i8(a,uint32(b)+1264))
qu=wD-Yb
if qu<0{goto fX
}
wG=cV
wH=int32(int64(Ya)|int64(wF<<(uint(Yb)%32)))
wI=qu
fY:Yn=wE-256
if 511<uint32(wE){cV=wG
wD=wI
wE=Yn
wF=wH
goto fW
}
cW=wG
wJ=wI
wK=wH
Yo=Yn
fZ:Yp= -1
Yq=Yo+mz
awF= *_i32(a,uint32(b+Yq<<2))
wL=int32(int64((qt+wC)&int32(int64(Yp<<(uint(mz)%32))^int64(Yp)))|int64(awF<<(uint(mz)%32)))
awG=int32(*_i8(a,uint32(Yq+b)+1024))
Yr=awG+mz
qv=wJ-Yr
if qv<0{goto f0
}
mC=cW
mD=qv
mE=int32(int64(wK<<(uint(Yr)%32))|int64(wL))
g8=0
W:qw=int32(*_i16(a,uint32(d)+94))
if qw==0{mI=mC
mJ=mD
mK=mE
hb=g8+16
goto X
}
wM=qw>>31
mF=int32(*_u8(a,uint32(qw^wM-wM)+uint32(_consts[2])))
if e<mF{goto f1
}
f2:if uint32(g8)<256{goto f3
}
cX=mC
wN=mD
wO=g8
wP=mE
f4:YF= *_i32(a,uint32(b)+960)
YG=int32(*_i8(a,uint32(b)+1264))
qx=wN-YG
if qx<0{goto f5
}
wQ=cX
wR=int32(int64(YF)|int64(wP<<(uint(YG)%32)))
wS=qx
f6:YS=wO-256
if 511<uint32(wO){cX=wQ
wN=wS
wO=YS
wP=wR
goto f4
}
cY=wQ
wT=wS
wU=wR
YT=YS
f7:YU= -1
YV=YT+mF
aw4= *_i32(a,uint32(b+YV<<2))
wV=int32(int64((qw+wM)&int32(int64(YU<<(uint(mF)%32))^int64(YU)))|int64(aw4<<(uint(mF)%32)))
aw5=int32(*_i8(a,uint32(YV+b)+1024))
YW=aw5+mF
qy=wT-YW
if qy<0{goto f8
}
mI=cY
mJ=qy
mK=int32(int64(wU<<(uint(YW)%32))|int64(wV))
hb=0
X:qz=int32(*_i16(a,uint32(d)+110))
if qz==0{mO=mI
mP=mJ
mQ=mK
he=hb+16
goto Y
}
wW=qz>>31
mL=int32(*_u8(a,uint32(qz^wW-wW)+uint32(_consts[2])))
if e<mL{goto f9
}
ga:if uint32(hb)<256{goto gb
}
cZ=mI
wX=mJ
wY=hb
wZ=mK
gc:Za= *_i32(a,uint32(b)+960)
Zb=int32(*_i8(a,uint32(b)+1264))
qA=wX-Zb
if qA<0{goto gd
}
w0=cZ
w1=int32(int64(Za)|int64(wZ<<(uint(Zb)%32)))
w2=qA
ge:Zn=wY-256
if 511<uint32(wY){cZ=w0
wX=w2
wY=Zn
wZ=w1
goto gc
}
c0=w0
w3=w2
w4=w1
Zo=Zn
gf:Zp= -1
Zq=Zo+mL
axt= *_i32(a,uint32(b+Zq<<2))
w5=int32(int64((qz+wW)&int32(int64(Zp<<(uint(mL)%32))^int64(Zp)))|int64(axt<<(uint(mL)%32)))
axu=int32(*_i8(a,uint32(Zq+b)+1024))
Zr=axu+mL
qB=w3-Zr
if qB<0{goto gg
}
mO=c0
mP=qB
mQ=int32(int64(w4<<(uint(Zr)%32))|int64(w5))
he=0
Y:qC=int32(*_i16(a,uint32(d)+124))
if qC==0{be=mO
hh=mP
hi=mQ
mU=he+16
goto Z
}
w6=qC>>31
mR=int32(*_u8(a,uint32(qC^w6-w6)+uint32(_consts[2])))
if e<mR{goto gh
}
gi:if uint32(he)<256{goto gj
}
c1=mO
w7=mP
w8=he
w9=mQ
gk:ZF= *_i32(a,uint32(b)+960)
ZG=int32(*_i8(a,uint32(b)+1264))
qD=w7-ZG
if qD<0{goto gl
}
xa=c1
xb=int32(int64(ZF)|int64(w9<<(uint(ZG)%32)))
xc=qD
gm:ZS=w8-256
if 511<uint32(w8){c1=xa
w7=xc
w8=ZS
w9=xb
goto gk
}
c2=xa
xd=xc
xe=xb
ZT=ZS
gn:ZU= -1
ZV=ZT+mR
axS= *_i32(a,uint32(b+ZV<<2))
xf=int32(int64((qC+w6)&int32(int64(ZU<<(uint(mR)%32))^int64(ZU)))|int64(axS<<(uint(mR)%32)))
axT=int32(*_i8(a,uint32(ZV+b)+1024))
ZW=axT+mR
qE=xd-ZW
if qE<0{goto gp
}
be=c2
hh=qE
hi=int32(int64(xe<<(uint(ZW)%32))|int64(xf))
mU=0
Z:qF=int32(*_i16(a,uint32(d)+126))
if qF!=0{goto gq
}
aaD= *_i32(a,uint32(b))
aaE=int32(*_i8(a,uint32(b)+1024))
qI=hh-aaE
if qI<0{goto gr
}
hm=be
qJ=qI
qK=int32(int64(aaD)|int64(hi<<(uint(aaE)%32)))
d: *_i32(a,uint32(c)+12)=qJ
*_i32(a,uint32(c)+8)=qK
if uint32(x4)<=511{goto gs
}
ayK= *_i32(a,uint32(c))
*_i32(a,uint32(c))=hm
ayL= *_i32(a,uint32(c)+4)
*_i32(a,uint32(c)+4)=ayL+(ayK-hm)
qM=1
e:m.G0=hs+512
if qM==0{goto gt
}
ayM= *_i32(a,uint32(m5))
ayN=int32(*_i16(a,uint32(ayM)))
*_i32(a,uint32(xZ))=ayN
aa2=4
aa3=xX+1
ayO= *_i32(a,uint32(l0)+272)
if aa3<ayO{m5=m5+aa2
q1=q1+aa2
xX=aa3
goto aS
}
ayP= *_i32(a,uint32(f)+16)
ayQ= *_i32(a,uint32(f)+12)
aa4=ayP
aa5=ayQ
goto aF
aT:abD= *_i32(a,uint32(c))
b3=abD
goto aU
aV:x7= *_i32(a,uint32(q3))
*_i32(a,uint32(x7)+20)=6
abF= *_i32(a,uint32(x7))
m.T0[abF].(func(*base.Module,int32))(m,q3)
a=m.M
abG=m.ExcPending
if abG!=0{goto a
}
goto aW
aX:g=int32(int64(x5<<(uint(x6)%32))|int64(q6>>(uint(0-m6)%32)))
ht=int32(uint32(g)>>24)
*_u8(a,uint32(b3))=uint8(ht)
if g&(-16843010-g)&-2139062144!=0{goto gu
}
*_u8(a,uint32(b3)+3)=uint8(g)
abR=int32(uint32(g)>>8)
*_u8(a,uint32(b3)+2)=uint8(abR)
abS=int32(uint32(g)>>16)
*_u8(a,uint32(b3)+1)=uint8(abS)
yk=b3+4
gv:bM=yk
m7=m6+32
m8=q6
goto aY
gu:abJ=0
*_u8(a,uint32(b3)+1)=uint8(abJ)
abK=base.B2i32(ht==255)
if ht==255{goto gw
}
ya=2
gx:abL=0
*_u8(a,uint32(b3+ya))=uint8(abL)
if ht==255{goto gy
}
yb=1
gz:abM=int32(uint32(g)>>16)
*_u8(a,uint32(b3+yb))=uint8(abM)
if ht==255{goto gA
}
yc=b3+1
gB:yd=16711680
if g&yd==yd{goto gC
}
ye=1
gD:eZ=yc+ye
abN=0
*_u8(a,uint32(eZ)+1)=uint8(abN)
abO=int32(uint32(g)>>8)
*_u8(a,uint32(eZ))=uint8(abO)
c6=65280
abP=base.B2i32(g&c6==c6)
if g&c6==c6{goto gE
}
yf=1
gF: *_u8(a,uint32(eZ+yf))=uint8(g)
if g&c6==c6{goto gG
}
yg=2
gH:abQ=0
*_u8(a,uint32(eZ+yg))=uint8(abQ)
if g&c6==c6{goto gI
}
yh=eZ+1
gJ:yi=255
if g&yi==yi{goto gK
}
yj=1
gL:yk=yh+yj
goto gv
gw:ya=3
goto gx
gy:yb=2
goto gz
gA:yc=b3+2
goto gB
gC:ye=2
goto gD
gE:yf=2
goto gF
gG:yg=3
goto gH
gI:yh=eZ+2
goto gJ
gK:yj=2
goto gL
aZ:bi=bM
hv=m7
hw=m8
nb=16
goto g
a0:yl= *_i32(a,uint32(c)+32)
ym= *_i32(a,uint32(yl))
*_i32(a,uint32(ym)+20)=6
abT= *_i32(a,uint32(ym))
m.T0[abT].(func(*base.Module,int32))(m,yl)
a=m.M
abU=m.ExcPending
if abU!=0{goto a
}
goto a1
a2:h=int32(int64(m8<<(uint(m7)%32))|int64(q8>>(uint(0-na)%32)))
hu=int32(uint32(h)>>24)
*_u8(a,uint32(bM))=uint8(hu)
if h&(-16843010-h)&-2139062144!=0{goto gM
}
*_u8(a,uint32(bM)+3)=uint8(h)
ab5=int32(uint32(h)>>8)
*_u8(a,uint32(bM)+2)=uint8(ab5)
ab6=int32(uint32(h)>>16)
*_u8(a,uint32(bM)+1)=uint8(ab6)
yz=bM+4
gN:bi=yz
hv=na+32
hw=q8
nb=0
goto g
gM:abX=0
*_u8(a,uint32(bM)+1)=uint8(abX)
abY=base.B2i32(hu==255)
if hu==255{goto gO
}
yp=2
gP:abZ=0
*_u8(a,uint32(bM+yp))=uint8(abZ)
if hu==255{goto gQ
}
yq=1
gR:ab0=int32(uint32(h)>>16)
*_u8(a,uint32(bM+yq))=uint8(ab0)
if hu==255{goto gS
}
yr=bM+1
gT:ys=16711680
if h&ys==ys{goto gU
}
yt=1
gV:e1=yr+yt
ab1=0
*_u8(a,uint32(e1)+1)=uint8(ab1)
ab2=int32(uint32(h)>>8)
*_u8(a,uint32(e1))=uint8(ab2)
c7=65280
ab3=base.B2i32(h&c7==c7)
if h&c7==c7{goto gW
}
yu=1
gX: *_u8(a,uint32(e1+yu))=uint8(h)
if h&c7==c7{goto gY
}
yv=2
gZ:ab4=0
*_u8(a,uint32(e1+yv))=uint8(ab4)
if h&c7==c7{goto g0
}
yw=e1+1
g1:yx=255
if h&yx==yx{goto g2
}
yy=1
g3:yz=yw+yy
goto gN
gO:yp=3
goto gP
gQ:yq=2
goto gR
gS:yr=bM+2
goto gT
gU:yt=2
goto gV
gW:yu=2
goto gX
gY:yv=3
goto gZ
g0:yw=e1+2
goto g1
g2:yy=2
goto g3
a3:bj=bi
hz=hv
hA=hw
ne=nb+16
goto h
a4:yA= *_i32(a,uint32(c)+32)
yB= *_i32(a,uint32(yA))
*_i32(a,uint32(yB)+20)=6
ab7= *_i32(a,uint32(yB))
m.T0[ab7].(func(*base.Module,int32))(m,yA)
a=m.M
ab8=m.ExcPending
if ab8!=0{goto a
}
goto a5
a6:i=int32(int64(hw<<(uint(hv)%32))|int64(ra>>(uint(0-nd)%32)))
hy=int32(uint32(i)>>24)
*_u8(a,uint32(bi))=uint8(hy)
if i&(-16843010-i)&-2139062144!=0{goto g4
}
*_u8(a,uint32(bi)+3)=uint8(i)
acj=int32(uint32(i)>>8)
*_u8(a,uint32(bi)+2)=uint8(acj)
ack=int32(uint32(i)>>16)
*_u8(a,uint32(bi)+1)=uint8(ack)
yP=bi+4
g5:bj=yP
hz=nd+32
hA=ra
ne=0
goto h
g4:acb=0
*_u8(a,uint32(bi)+1)=uint8(acb)
acc=base.B2i32(hy==255)
if hy==255{goto g6
}
yF=2
g7:acd=0
*_u8(a,uint32(bi+yF))=uint8(acd)
if hy==255{goto g8
}
yG=1
g9:ace=int32(uint32(i)>>16)
*_u8(a,uint32(bi+yG))=uint8(ace)
if hy==255{goto ha
}
yH=bi+1
hb:yI=16711680
if i&yI==yI{goto hc
}
yJ=1
hd:e2=yH+yJ
acf=0
*_u8(a,uint32(e2)+1)=uint8(acf)
acg=int32(uint32(i)>>8)
*_u8(a,uint32(e2))=uint8(acg)
c8=65280
ach=base.B2i32(i&c8==c8)
if i&c8==c8{goto he
}
yK=1
hf: *_u8(a,uint32(e2+yK))=uint8(i)
if i&c8==c8{goto hg
}
yL=2
hh:aci=0
*_u8(a,uint32(e2+yL))=uint8(aci)
if i&c8==c8{goto hi
}
yM=e2+1
hj:yN=255
if i&yN==yN{goto hk
}
yO=1
hl:yP=yM+yO
goto g5
g6:yF=3
goto g7
g8:yG=2
goto g9
ha:yH=bi+2
goto hb
hc:yJ=2
goto hd
he:yK=2
goto hf
hg:yL=3
goto hh
hi:yM=e2+2
goto hj
hk:yO=2
goto hl
a7:bk=bj
hD=hz
hE=hA
nh=ne+16
goto i
a8:yQ= *_i32(a,uint32(c)+32)
yR= *_i32(a,uint32(yQ))
*_i32(a,uint32(yR)+20)=6
acl= *_i32(a,uint32(yR))
m.T0[acl].(func(*base.Module,int32))(m,yQ)
a=m.M
acm=m.ExcPending
if acm!=0{goto a
}
goto a9
ba:j=int32(int64(hA<<(uint(hz)%32))|int64(rc>>(uint(0-ng)%32)))
hC=int32(uint32(j)>>24)
*_u8(a,uint32(bj))=uint8(hC)
if j&(-16843010-j)&-2139062144!=0{goto hm
}
*_u8(a,uint32(bj)+3)=uint8(j)
acx=int32(uint32(j)>>8)
*_u8(a,uint32(bj)+2)=uint8(acx)
acy=int32(uint32(j)>>16)
*_u8(a,uint32(bj)+1)=uint8(acy)
y5=bj+4
hn:bk=y5
hD=ng+32
hE=rc
nh=0
goto i
hm:acp=0
*_u8(a,uint32(bj)+1)=uint8(acp)
acq=base.B2i32(hC==255)
if hC==255{goto ho
}
yV=2
hp:acr=0
*_u8(a,uint32(bj+yV))=uint8(acr)
if hC==255{goto hq
}
yW=1
hr:acs=int32(uint32(j)>>16)
*_u8(a,uint32(bj+yW))=uint8(acs)
if hC==255{goto hs
}
yX=bj+1
ht:yY=16711680
if j&yY==yY{goto hu
}
yZ=1
hv:e3=yX+yZ
act=0
*_u8(a,uint32(e3)+1)=uint8(act)
acu=int32(uint32(j)>>8)
*_u8(a,uint32(e3))=uint8(acu)
c9=65280
acv=base.B2i32(j&c9==c9)
if j&c9==c9{goto hw
}
y0=1
hx: *_u8(a,uint32(e3+y0))=uint8(j)
if j&c9==c9{goto hy
}
y1=2
hz:acw=0
*_u8(a,uint32(e3+y1))=uint8(acw)
if j&c9==c9{goto hA
}
y2=e3+1
hB:y3=255
if j&y3==y3{goto hC
}
y4=1
hD:y5=y2+y4
goto hn
ho:yV=3
goto hp
hq:yW=2
goto hr
hs:yX=bj+2
goto ht
hu:yZ=2
goto hv
hw:y0=2
goto hx
hy:y1=3
goto hz
hA:y2=e3+2
goto hB
hC:y4=2
goto hD
bb:bl=bk
hH=hD
hI=hE
nk=nh+16
goto j
bc:y6= *_i32(a,uint32(c)+32)
y7= *_i32(a,uint32(y6))
*_i32(a,uint32(y7)+20)=6
acz= *_i32(a,uint32(y7))
m.T0[acz].(func(*base.Module,int32))(m,y6)
a=m.M
acA=m.ExcPending
if acA!=0{goto a
}
goto bd
be:k=int32(int64(hE<<(uint(hD)%32))|int64(re>>(uint(0-nj)%32)))
hG=int32(uint32(k)>>24)
*_u8(a,uint32(bk))=uint8(hG)
if k&(-16843010-k)&-2139062144!=0{goto hE
}
*_u8(a,uint32(bk)+3)=uint8(k)
acL=int32(uint32(k)>>8)
*_u8(a,uint32(bk)+2)=uint8(acL)
acM=int32(uint32(k)>>16)
*_u8(a,uint32(bk)+1)=uint8(acM)
zl=bk+4
hF:bl=zl
hH=nj+32
hI=re
nk=0
goto j
hE:acD=0
*_u8(a,uint32(bk)+1)=uint8(acD)
acE=base.B2i32(hG==255)
if hG==255{goto hG
}
zb=2
hH:acF=0
*_u8(a,uint32(bk+zb))=uint8(acF)
if hG==255{goto hI
}
zc=1
hJ:acG=int32(uint32(k)>>16)
*_u8(a,uint32(bk+zc))=uint8(acG)
if hG==255{goto hK
}
zd=bk+1
hL:ze=16711680
if k&ze==ze{goto hM
}
zf=1
hN:e4=zd+zf
acH=0
*_u8(a,uint32(e4)+1)=uint8(acH)
acI=int32(uint32(k)>>8)
*_u8(a,uint32(e4))=uint8(acI)
da=65280
acJ=base.B2i32(k&da==da)
if k&da==da{goto hO
}
zg=1
hP: *_u8(a,uint32(e4+zg))=uint8(k)
if k&da==da{goto hQ
}
zh=2
hR:acK=0
*_u8(a,uint32(e4+zh))=uint8(acK)
if k&da==da{goto hS
}
zi=e4+1
hT:zj=255
if k&zj==zj{goto hU
}
zk=1
hV:zl=zi+zk
goto hF
hG:zb=3
goto hH
hI:zc=2
goto hJ
hK:zd=bk+2
goto hL
hM:zf=2
goto hN
hO:zg=2
goto hP
hQ:zh=3
goto hR
hS:zi=e4+2
goto hT
hU:zk=2
goto hV
bf:bm=bl
hL=hH
hM=hI
nn=nk+16
goto k
bg:zm= *_i32(a,uint32(c)+32)
zn= *_i32(a,uint32(zm))
*_i32(a,uint32(zn)+20)=6
acN= *_i32(a,uint32(zn))
m.T0[acN].(func(*base.Module,int32))(m,zm)
a=m.M
acO=m.ExcPending
if acO!=0{goto a
}
goto bh
bi:l=int32(int64(hI<<(uint(hH)%32))|int64(rg>>(uint(0-nm)%32)))
hK=int32(uint32(l)>>24)
*_u8(a,uint32(bl))=uint8(hK)
if l&(-16843010-l)&-2139062144!=0{goto hW
}
*_u8(a,uint32(bl)+3)=uint8(l)
acZ=int32(uint32(l)>>8)
*_u8(a,uint32(bl)+2)=uint8(acZ)
ac0=int32(uint32(l)>>16)
*_u8(a,uint32(bl)+1)=uint8(ac0)
zB=bl+4
hX:bm=zB
hL=nm+32
hM=rg
nn=0
goto k
hW:acR=0
*_u8(a,uint32(bl)+1)=uint8(acR)
acS=base.B2i32(hK==255)
if hK==255{goto hY
}
zr=2
hZ:acT=0
*_u8(a,uint32(bl+zr))=uint8(acT)
if hK==255{goto h0
}
zs=1
h1:acU=int32(uint32(l)>>16)
*_u8(a,uint32(bl+zs))=uint8(acU)
if hK==255{goto h2
}
zt=bl+1
h3:zu=16711680
if l&zu==zu{goto h4
}
zv=1
h5:e5=zt+zv
acV=0
*_u8(a,uint32(e5)+1)=uint8(acV)
acW=int32(uint32(l)>>8)
*_u8(a,uint32(e5))=uint8(acW)
db=65280
acX=base.B2i32(l&db==db)
if l&db==db{goto h6
}
zw=1
h7: *_u8(a,uint32(e5+zw))=uint8(l)
if l&db==db{goto h8
}
zx=2
h9:acY=0
*_u8(a,uint32(e5+zx))=uint8(acY)
if l&db==db{goto ia
}
zy=e5+1
ib:zz=255
if l&zz==zz{goto ic
}
zA=1
id:zB=zy+zA
goto hX
hY:zr=3
goto hZ
h0:zs=2
goto h1
h2:zt=bl+2
goto h3
h4:zv=2
goto h5
h6:zw=2
goto h7
h8:zx=3
goto h9
ia:zy=e5+2
goto ib
ic:zA=2
goto id
bj:bn=bm
hP=hL
hQ=hM
nq=nn+16
goto l
bk:zC= *_i32(a,uint32(c)+32)
zD= *_i32(a,uint32(zC))
*_i32(a,uint32(zD)+20)=6
ac1= *_i32(a,uint32(zD))
m.T0[ac1].(func(*base.Module,int32))(m,zC)
a=m.M
ac2=m.ExcPending
if ac2!=0{goto a
}
goto bl
bm:n=int32(int64(hM<<(uint(hL)%32))|int64(ri>>(uint(0-np)%32)))
hO=int32(uint32(n)>>24)
*_u8(a,uint32(bm))=uint8(hO)
if n&(-16843010-n)&-2139062144!=0{goto ie
}
*_u8(a,uint32(bm)+3)=uint8(n)
add=int32(uint32(n)>>8)
*_u8(a,uint32(bm)+2)=uint8(add)
ade=int32(uint32(n)>>16)
*_u8(a,uint32(bm)+1)=uint8(ade)
zR=bm+4
ig:bn=zR
hP=np+32
hQ=ri
nq=0
goto l
ie:ac5=0
*_u8(a,uint32(bm)+1)=uint8(ac5)
ac6=base.B2i32(hO==255)
if hO==255{goto ih
}
zH=2
ii:ac7=0
*_u8(a,uint32(bm+zH))=uint8(ac7)
if hO==255{goto ij
}
zI=1
ik:ac8=int32(uint32(n)>>16)
*_u8(a,uint32(bm+zI))=uint8(ac8)
if hO==255{goto il
}
zJ=bm+1
im:zK=16711680
if n&zK==zK{goto in
}
zL=1
io:e6=zJ+zL
ac9=0
*_u8(a,uint32(e6)+1)=uint8(ac9)
ada=int32(uint32(n)>>8)
*_u8(a,uint32(e6))=uint8(ada)
dc=65280
adb=base.B2i32(n&dc==dc)
if n&dc==dc{goto ip
}
zM=1
iq: *_u8(a,uint32(e6+zM))=uint8(n)
if n&dc==dc{goto ir
}
zN=2
is:adc=0
*_u8(a,uint32(e6+zN))=uint8(adc)
if n&dc==dc{goto it
}
zO=e6+1
iu:zP=255
if n&zP==zP{goto iv
}
zQ=1
iw:zR=zO+zQ
goto ig
ih:zH=3
goto ii
ij:zI=2
goto ik
il:zJ=bm+2
goto im
in:zL=2
goto io
ip:zM=2
goto iq
ir:zN=3
goto is
it:zO=e6+2
goto iu
iv:zQ=2
goto iw
bn:bo=bn
hT=hP
hU=hQ
nt=nq+16
goto m
bo:zS= *_i32(a,uint32(c)+32)
zT= *_i32(a,uint32(zS))
*_i32(a,uint32(zT)+20)=6
adf= *_i32(a,uint32(zT))
m.T0[adf].(func(*base.Module,int32))(m,zS)
a=m.M
adg=m.ExcPending
if adg!=0{goto a
}
goto bp
bq:o=int32(int64(hQ<<(uint(hP)%32))|int64(rk>>(uint(0-ns)%32)))
hS=int32(uint32(o)>>24)
*_u8(a,uint32(bn))=uint8(hS)
if o&(-16843010-o)&-2139062144!=0{goto ix
}
*_u8(a,uint32(bn)+3)=uint8(o)
adr=int32(uint32(o)>>8)
*_u8(a,uint32(bn)+2)=uint8(adr)
ads=int32(uint32(o)>>16)
*_u8(a,uint32(bn)+1)=uint8(ads)
z7=bn+4
iy:bo=z7
hT=ns+32
hU=rk
nt=0
goto m
ix:adj=0
*_u8(a,uint32(bn)+1)=uint8(adj)
adk=base.B2i32(hS==255)
if hS==255{goto iz
}
zX=2
iA:adl=0
*_u8(a,uint32(bn+zX))=uint8(adl)
if hS==255{goto iB
}
zY=1
iC:adm=int32(uint32(o)>>16)
*_u8(a,uint32(bn+zY))=uint8(adm)
if hS==255{goto iD
}
zZ=bn+1
iE:z0=16711680
if o&z0==z0{goto iF
}
z1=1
iG:e7=zZ+z1
adn=0
*_u8(a,uint32(e7)+1)=uint8(adn)
ado=int32(uint32(o)>>8)
*_u8(a,uint32(e7))=uint8(ado)
dd=65280
adp=base.B2i32(o&dd==dd)
if o&dd==dd{goto iH
}
z2=1
iI: *_u8(a,uint32(e7+z2))=uint8(o)
if o&dd==dd{goto iJ
}
z3=2
iK:adq=0
*_u8(a,uint32(e7+z3))=uint8(adq)
if o&dd==dd{goto iL
}
z4=e7+1
iM:z5=255
if o&z5==z5{goto iN
}
z6=1
iO:z7=z4+z6
goto iy
iz:zX=3
goto iA
iB:zY=2
goto iC
iD:zZ=bn+2
goto iE
iF:z1=2
goto iG
iH:z2=2
goto iI
iJ:z3=3
goto iK
iL:z4=e7+2
goto iM
iN:z6=2
goto iO
br:bp=bo
hX=hT
hY=hU
nw=nt+16
goto n
bs:z8= *_i32(a,uint32(c)+32)
z9= *_i32(a,uint32(z8))
*_i32(a,uint32(z9)+20)=6
adt= *_i32(a,uint32(z9))
m.T0[adt].(func(*base.Module,int32))(m,z8)
a=m.M
adu=m.ExcPending
if adu!=0{goto a
}
goto bt
bu:p=int32(int64(hU<<(uint(hT)%32))|int64(rm>>(uint(0-nv)%32)))
hW=int32(uint32(p)>>24)
*_u8(a,uint32(bo))=uint8(hW)
if p&(-16843010-p)&-2139062144!=0{goto iP
}
*_u8(a,uint32(bo)+3)=uint8(p)
adF=int32(uint32(p)>>8)
*_u8(a,uint32(bo)+2)=uint8(adF)
adG=int32(uint32(p)>>16)
*_u8(a,uint32(bo)+1)=uint8(adG)
An=bo+4
iQ:bp=An
hX=nv+32
hY=rm
nw=0
goto n
iP:adx=0
*_u8(a,uint32(bo)+1)=uint8(adx)
ady=base.B2i32(hW==255)
if hW==255{goto iR
}
Ad=2
iS:adz=0
*_u8(a,uint32(bo+Ad))=uint8(adz)
if hW==255{goto iT
}
Ae=1
iU:adA=int32(uint32(p)>>16)
*_u8(a,uint32(bo+Ae))=uint8(adA)
if hW==255{goto iV
}
Af=bo+1
iW:Ag=16711680
if p&Ag==Ag{goto iX
}
Ah=1
iY:e8=Af+Ah
adB=0
*_u8(a,uint32(e8)+1)=uint8(adB)
adC=int32(uint32(p)>>8)
*_u8(a,uint32(e8))=uint8(adC)
de=65280
adD=base.B2i32(p&de==de)
if p&de==de{goto iZ
}
Ai=1
i0: *_u8(a,uint32(e8+Ai))=uint8(p)
if p&de==de{goto i1
}
Aj=2
i2:adE=0
*_u8(a,uint32(e8+Aj))=uint8(adE)
if p&de==de{goto i3
}
Ak=e8+1
i4:Al=255
if p&Al==Al{goto i5
}
Am=1
i6:An=Ak+Am
goto iQ
iR:Ad=3
goto iS
iT:Ae=2
goto iU
iV:Af=bo+2
goto iW
iX:Ah=2
goto iY
iZ:Ai=2
goto i0
i1:Aj=3
goto i2
i3:Ak=e8+2
goto i4
i5:Am=2
goto i6
bv:bq=bp
h1=hX
h2=hY
nz=nw+16
goto o
bw:Ao= *_i32(a,uint32(c)+32)
Ap= *_i32(a,uint32(Ao))
*_i32(a,uint32(Ap)+20)=6
adH= *_i32(a,uint32(Ap))
m.T0[adH].(func(*base.Module,int32))(m,Ao)
a=m.M
adI=m.ExcPending
if adI!=0{goto a
}
goto bx
by:q=int32(int64(hY<<(uint(hX)%32))|int64(ro>>(uint(0-ny)%32)))
h0=int32(uint32(q)>>24)
*_u8(a,uint32(bp))=uint8(h0)
if q&(-16843010-q)&-2139062144!=0{goto i7
}
*_u8(a,uint32(bp)+3)=uint8(q)
adT=int32(uint32(q)>>8)
*_u8(a,uint32(bp)+2)=uint8(adT)
adU=int32(uint32(q)>>16)
*_u8(a,uint32(bp)+1)=uint8(adU)
AD=bp+4
i8:bq=AD
h1=ny+32
h2=ro
nz=0
goto o
i7:adL=0
*_u8(a,uint32(bp)+1)=uint8(adL)
adM=base.B2i32(h0==255)
if h0==255{goto i9
}
At=2
ja:adN=0
*_u8(a,uint32(bp+At))=uint8(adN)
if h0==255{goto jb
}
Au=1
jc:adO=int32(uint32(q)>>16)
*_u8(a,uint32(bp+Au))=uint8(adO)
if h0==255{goto jd
}
Av=bp+1
je:Aw=16711680
if q&Aw==Aw{goto jf
}
Ax=1
jg:e9=Av+Ax
adP=0
*_u8(a,uint32(e9)+1)=uint8(adP)
adQ=int32(uint32(q)>>8)
*_u8(a,uint32(e9))=uint8(adQ)
df=65280
adR=base.B2i32(q&df==df)
if q&df==df{goto jh
}
Ay=1
ji: *_u8(a,uint32(e9+Ay))=uint8(q)
if q&df==df{goto jj
}
Az=2
jk:adS=0
*_u8(a,uint32(e9+Az))=uint8(adS)
if q&df==df{goto jl
}
AA=e9+1
jm:AB=255
if q&AB==AB{goto jn
}
AC=1
jo:AD=AA+AC
goto i8
i9:At=3
goto ja
jb:Au=2
goto jc
jd:Av=bp+2
goto je
jf:Ax=2
goto jg
jh:Ay=2
goto ji
jj:Az=3
goto jk
jl:AA=e9+2
goto jm
jn:AC=2
goto jo
bz:br=bq
h5=h1
h6=h2
nC=nz+16
goto p
bA:AE= *_i32(a,uint32(c)+32)
AF= *_i32(a,uint32(AE))
*_i32(a,uint32(AF)+20)=6
adV= *_i32(a,uint32(AF))
m.T0[adV].(func(*base.Module,int32))(m,AE)
a=m.M
adW=m.ExcPending
if adW!=0{goto a
}
goto bB
bC:r=int32(int64(h2<<(uint(h1)%32))|int64(rq>>(uint(0-nB)%32)))
h4=int32(uint32(r)>>24)
*_u8(a,uint32(bq))=uint8(h4)
if r&(-16843010-r)&-2139062144!=0{goto jp
}
*_u8(a,uint32(bq)+3)=uint8(r)
ad7=int32(uint32(r)>>8)
*_u8(a,uint32(bq)+2)=uint8(ad7)
ad8=int32(uint32(r)>>16)
*_u8(a,uint32(bq)+1)=uint8(ad8)
AT=bq+4
jq:br=AT
h5=nB+32
h6=rq
nC=0
goto p
jp:adZ=0
*_u8(a,uint32(bq)+1)=uint8(adZ)
ad0=base.B2i32(h4==255)
if h4==255{goto jr
}
AJ=2
js:ad1=0
*_u8(a,uint32(bq+AJ))=uint8(ad1)
if h4==255{goto jt
}
AK=1
ju:ad2=int32(uint32(r)>>16)
*_u8(a,uint32(bq+AK))=uint8(ad2)
if h4==255{goto jv
}
AL=bq+1
jw:AM=16711680
if r&AM==AM{goto jx
}
AN=1
jy:fa=AL+AN
ad3=0
*_u8(a,uint32(fa)+1)=uint8(ad3)
ad4=int32(uint32(r)>>8)
*_u8(a,uint32(fa))=uint8(ad4)
dg=65280
ad5=base.B2i32(r&dg==dg)
if r&dg==dg{goto jz
}
AO=1
jA: *_u8(a,uint32(fa+AO))=uint8(r)
if r&dg==dg{goto jB
}
AP=2
jC:ad6=0
*_u8(a,uint32(fa+AP))=uint8(ad6)
if r&dg==dg{goto jD
}
AQ=fa+1
jE:AR=255
if r&AR==AR{goto jF
}
AS=1
jG:AT=AQ+AS
goto jq
jr:AJ=3
goto js
jt:AK=2
goto ju
jv:AL=bq+2
goto jw
jx:AN=2
goto jy
jz:AO=2
goto jA
jB:AP=3
goto jC
jD:AQ=fa+2
goto jE
jF:AS=2
goto jG
bD:bs=br
h9=h5
ia=h6
nF=nC+16
goto q
bE:AU= *_i32(a,uint32(c)+32)
AV= *_i32(a,uint32(AU))
*_i32(a,uint32(AV)+20)=6
ad9= *_i32(a,uint32(AV))
m.T0[ad9].(func(*base.Module,int32))(m,AU)
a=m.M
aea=m.ExcPending
if aea!=0{goto a
}
goto bF
bG:s=int32(int64(h6<<(uint(h5)%32))|int64(rs>>(uint(0-nE)%32)))
h8=int32(uint32(s)>>24)
*_u8(a,uint32(br))=uint8(h8)
if s&(-16843010-s)&-2139062144!=0{goto jH
}
*_u8(a,uint32(br)+3)=uint8(s)
ael=int32(uint32(s)>>8)
*_u8(a,uint32(br)+2)=uint8(ael)
aem=int32(uint32(s)>>16)
*_u8(a,uint32(br)+1)=uint8(aem)
A9=br+4
jI:bs=A9
h9=nE+32
ia=rs
nF=0
goto q
jH:aed=0
*_u8(a,uint32(br)+1)=uint8(aed)
aee=base.B2i32(h8==255)
if h8==255{goto jJ
}
AZ=2
jK:aef=0
*_u8(a,uint32(br+AZ))=uint8(aef)
if h8==255{goto jL
}
A0=1
jM:aeg=int32(uint32(s)>>16)
*_u8(a,uint32(br+A0))=uint8(aeg)
if h8==255{goto jN
}
A1=br+1
jO:A2=16711680
if s&A2==A2{goto jP
}
A3=1
jQ:fb=A1+A3
aeh=0
*_u8(a,uint32(fb)+1)=uint8(aeh)
aei=int32(uint32(s)>>8)
*_u8(a,uint32(fb))=uint8(aei)
dh=65280
aej=base.B2i32(s&dh==dh)
if s&dh==dh{goto jR
}
A4=1
jS: *_u8(a,uint32(fb+A4))=uint8(s)
if s&dh==dh{goto jT
}
A5=2
jU:aek=0
*_u8(a,uint32(fb+A5))=uint8(aek)
if s&dh==dh{goto jV
}
A6=fb+1
jW:A7=255
if s&A7==A7{goto jX
}
A8=1
jY:A9=A6+A8
goto jI
jJ:AZ=3
goto jK
jL:A0=2
goto jM
jN:A1=br+2
goto jO
jP:A3=2
goto jQ
jR:A4=2
goto jS
jT:A5=3
goto jU
jV:A6=fb+2
goto jW
jX:A8=2
goto jY
bH:bt=bs
id=h9
ie=ia
nI=nF+16
goto r
bI:Ba= *_i32(a,uint32(c)+32)
Bb= *_i32(a,uint32(Ba))
*_i32(a,uint32(Bb)+20)=6
aen= *_i32(a,uint32(Bb))
m.T0[aen].(func(*base.Module,int32))(m,Ba)
a=m.M
aeo=m.ExcPending
if aeo!=0{goto a
}
goto bJ
bK:t=int32(int64(ia<<(uint(h9)%32))|int64(ru>>(uint(0-nH)%32)))
ic=int32(uint32(t)>>24)
*_u8(a,uint32(bs))=uint8(ic)
if t&(-16843010-t)&-2139062144!=0{goto jZ
}
*_u8(a,uint32(bs)+3)=uint8(t)
aez=int32(uint32(t)>>8)
*_u8(a,uint32(bs)+2)=uint8(aez)
aeA=int32(uint32(t)>>16)
*_u8(a,uint32(bs)+1)=uint8(aeA)
Bp=bs+4
j0:bt=Bp
id=nH+32
ie=ru
nI=0
goto r
jZ:aer=0
*_u8(a,uint32(bs)+1)=uint8(aer)
aes=base.B2i32(ic==255)
if ic==255{goto j1
}
Bf=2
j2:aet=0
*_u8(a,uint32(bs+Bf))=uint8(aet)
if ic==255{goto j3
}
Bg=1
j4:aeu=int32(uint32(t)>>16)
*_u8(a,uint32(bs+Bg))=uint8(aeu)
if ic==255{goto j5
}
Bh=bs+1
j6:Bi=16711680
if t&Bi==Bi{goto j7
}
Bj=1
j8:fc=Bh+Bj
aev=0
*_u8(a,uint32(fc)+1)=uint8(aev)
aew=int32(uint32(t)>>8)
*_u8(a,uint32(fc))=uint8(aew)
di=65280
aex=base.B2i32(t&di==di)
if t&di==di{goto j9
}
Bk=1
ka: *_u8(a,uint32(fc+Bk))=uint8(t)
if t&di==di{goto kb
}
Bl=2
kc:aey=0
*_u8(a,uint32(fc+Bl))=uint8(aey)
if t&di==di{goto kd
}
Bm=fc+1
ke:Bn=255
if t&Bn==Bn{goto kf
}
Bo=1
kg:Bp=Bm+Bo
goto j0
j1:Bf=3
goto j2
j3:Bg=2
goto j4
j5:Bh=bs+2
goto j6
j7:Bj=2
goto j8
j9:Bk=2
goto ka
kb:Bl=3
goto kc
kd:Bm=fc+2
goto ke
kf:Bo=2
goto kg
bL:bu=bt
ii=id
ij=ie
nL=nI+16
goto s
bM:Bq= *_i32(a,uint32(c)+32)
Br= *_i32(a,uint32(Bq))
*_i32(a,uint32(Br)+20)=6
aeB= *_i32(a,uint32(Br))
m.T0[aeB].(func(*base.Module,int32))(m,Bq)
a=m.M
aeC=m.ExcPending
if aeC!=0{goto a
}
goto bN
bO:u=int32(int64(ie<<(uint(id)%32))|int64(rw>>(uint(0-nK)%32)))
ih=int32(uint32(u)>>24)
*_u8(a,uint32(bt))=uint8(ih)
if u&(-16843010-u)&-2139062144!=0{goto kh
}
*_u8(a,uint32(bt)+3)=uint8(u)
aeN=int32(uint32(u)>>8)
*_u8(a,uint32(bt)+2)=uint8(aeN)
aeO=int32(uint32(u)>>16)
*_u8(a,uint32(bt)+1)=uint8(aeO)
BF=bt+4
ki:bu=BF
ii=nK+32
ij=rw
nL=0
goto s
kh:aeF=0
*_u8(a,uint32(bt)+1)=uint8(aeF)
aeG=base.B2i32(ih==255)
if ih==255{goto kj
}
Bv=2
kk:aeH=0
*_u8(a,uint32(bt+Bv))=uint8(aeH)
if ih==255{goto kl
}
Bw=1
km:aeI=int32(uint32(u)>>16)
*_u8(a,uint32(bt+Bw))=uint8(aeI)
if ih==255{goto kn
}
Bx=bt+1
ko:By=16711680
if u&By==By{goto kp
}
Bz=1
kq:fd=Bx+Bz
aeJ=0
*_u8(a,uint32(fd)+1)=uint8(aeJ)
aeK=int32(uint32(u)>>8)
*_u8(a,uint32(fd))=uint8(aeK)
dj=65280
aeL=base.B2i32(u&dj==dj)
if u&dj==dj{goto kr
}
BA=1
ks: *_u8(a,uint32(fd+BA))=uint8(u)
if u&dj==dj{goto kt
}
BB=2
ku:aeM=0
*_u8(a,uint32(fd+BB))=uint8(aeM)
if u&dj==dj{goto kv
}
BC=fd+1
kw:BD=255
if u&BD==BD{goto kx
}
BE=1
ky:BF=BC+BE
goto ki
kj:Bv=3
goto kk
kl:Bw=2
goto km
kn:Bx=bt+2
goto ko
kp:Bz=2
goto kq
kr:BA=2
goto ks
kt:BB=3
goto ku
kv:BC=fd+2
goto kw
kx:BE=2
goto ky
bP:bv=bu
im=ii
in=ij
nO=nL+16
goto t
bQ:BG= *_i32(a,uint32(c)+32)
BH= *_i32(a,uint32(BG))
*_i32(a,uint32(BH)+20)=6
aeP= *_i32(a,uint32(BH))
m.T0[aeP].(func(*base.Module,int32))(m,BG)
a=m.M
aeQ=m.ExcPending
if aeQ!=0{goto a
}
goto bR
bS:v=int32(int64(ij<<(uint(ii)%32))|int64(ry>>(uint(0-nN)%32)))
il=int32(uint32(v)>>24)
*_u8(a,uint32(bu))=uint8(il)
if v&(-16843010-v)&-2139062144!=0{goto kz
}
*_u8(a,uint32(bu)+3)=uint8(v)
ae1=int32(uint32(v)>>8)
*_u8(a,uint32(bu)+2)=uint8(ae1)
ae2=int32(uint32(v)>>16)
*_u8(a,uint32(bu)+1)=uint8(ae2)
BV=bu+4
kA:bv=BV
im=nN+32
in=ry
nO=0
goto t
kz:aeT=0
*_u8(a,uint32(bu)+1)=uint8(aeT)
aeU=base.B2i32(il==255)
if il==255{goto kB
}
BL=2
kC:aeV=0
*_u8(a,uint32(bu+BL))=uint8(aeV)
if il==255{goto kD
}
BM=1
kE:aeW=int32(uint32(v)>>16)
*_u8(a,uint32(bu+BM))=uint8(aeW)
if il==255{goto kF
}
BN=bu+1
kG:BO=16711680
if v&BO==BO{goto kH
}
BP=1
kI:fe=BN+BP
aeX=0
*_u8(a,uint32(fe)+1)=uint8(aeX)
aeY=int32(uint32(v)>>8)
*_u8(a,uint32(fe))=uint8(aeY)
dk=65280
aeZ=base.B2i32(v&dk==dk)
if v&dk==dk{goto kJ
}
BQ=1
kK: *_u8(a,uint32(fe+BQ))=uint8(v)
if v&dk==dk{goto kL
}
BR=2
kM:ae0=0
*_u8(a,uint32(fe+BR))=uint8(ae0)
if v&dk==dk{goto kN
}
BS=fe+1
kO:BT=255
if v&BT==BT{goto kP
}
BU=1
kQ:BV=BS+BU
goto kA
kB:BL=3
goto kC
kD:BM=2
goto kE
kF:BN=bu+2
goto kG
kH:BP=2
goto kI
kJ:BQ=2
goto kK
kL:BR=3
goto kM
kN:BS=fe+2
goto kO
kP:BU=2
goto kQ
bT:bw=bv
iq=im
ir=in
nR=nO+16
goto u
bU:BW= *_i32(a,uint32(c)+32)
BX= *_i32(a,uint32(BW))
*_i32(a,uint32(BX)+20)=6
ae3= *_i32(a,uint32(BX))
m.T0[ae3].(func(*base.Module,int32))(m,BW)
a=m.M
ae4=m.ExcPending
if ae4!=0{goto a
}
goto bV
bW:w=int32(int64(in<<(uint(im)%32))|int64(rA>>(uint(0-nQ)%32)))
ip=int32(uint32(w)>>24)
*_u8(a,uint32(bv))=uint8(ip)
if w&(-16843010-w)&-2139062144!=0{goto kR
}
*_u8(a,uint32(bv)+3)=uint8(w)
aff=int32(uint32(w)>>8)
*_u8(a,uint32(bv)+2)=uint8(aff)
afg=int32(uint32(w)>>16)
*_u8(a,uint32(bv)+1)=uint8(afg)
Cb=bv+4
kS:bw=Cb
iq=nQ+32
ir=rA
nR=0
goto u
kR:ae7=0
*_u8(a,uint32(bv)+1)=uint8(ae7)
ae8=base.B2i32(ip==255)
if ip==255{goto kT
}
B1=2
kU:ae9=0
*_u8(a,uint32(bv+B1))=uint8(ae9)
if ip==255{goto kV
}
B2=1
kW:afa=int32(uint32(w)>>16)
*_u8(a,uint32(bv+B2))=uint8(afa)
if ip==255{goto kX
}
B3=bv+1
kY:B4=16711680
if w&B4==B4{goto kZ
}
B5=1
k0:ff=B3+B5
afb=0
*_u8(a,uint32(ff)+1)=uint8(afb)
afc=int32(uint32(w)>>8)
*_u8(a,uint32(ff))=uint8(afc)
dl=65280
afd=base.B2i32(w&dl==dl)
if w&dl==dl{goto k1
}
B6=1
k2: *_u8(a,uint32(ff+B6))=uint8(w)
if w&dl==dl{goto k3
}
B7=2
k4:afe=0
*_u8(a,uint32(ff+B7))=uint8(afe)
if w&dl==dl{goto k5
}
B8=ff+1
k6:B9=255
if w&B9==B9{goto k7
}
Ca=1
k8:Cb=B8+Ca
goto kS
kT:B1=3
goto kU
kV:B2=2
goto kW
kX:B3=bv+2
goto kY
kZ:B5=2
goto k0
k1:B6=2
goto k2
k3:B7=3
goto k4
k5:B8=ff+2
goto k6
k7:Ca=2
goto k8
bX:y=bw
fh=iq
fi=ir
iu=nR+16
goto v
bY:Cc= *_i32(a,uint32(c)+32)
Cd= *_i32(a,uint32(Cc))
*_i32(a,uint32(Cd)+20)=6
afh= *_i32(a,uint32(Cd))
m.T0[afh].(func(*base.Module,int32))(m,Cc)
a=m.M
afi=m.ExcPending
if afi!=0{goto a
}
goto bZ
b0:x=int32(int64(ir<<(uint(iq)%32))|int64(rC>>(uint(0-nT)%32)))
it=int32(uint32(x)>>24)
*_u8(a,uint32(bw))=uint8(it)
if x&(-16843010-x)&-2139062144!=0{goto k9
}
*_u8(a,uint32(bw)+3)=uint8(x)
aft=int32(uint32(x)>>8)
*_u8(a,uint32(bw)+2)=uint8(aft)
afu=int32(uint32(x)>>16)
*_u8(a,uint32(bw)+1)=uint8(afu)
Cr=bw+4
la:y=Cr
fh=nT+32
fi=rC
iu=0
goto v
k9:afl=0
*_u8(a,uint32(bw)+1)=uint8(afl)
afm=base.B2i32(it==255)
if it==255{goto lb
}
Ch=2
lc:afn=0
*_u8(a,uint32(bw+Ch))=uint8(afn)
if it==255{goto ld
}
Ci=1
le:afo=int32(uint32(x)>>16)
*_u8(a,uint32(bw+Ci))=uint8(afo)
if it==255{goto lf
}
Cj=bw+1
lg:Ck=16711680
if x&Ck==Ck{goto lh
}
Cl=1
li:fg=Cj+Cl
afp=0
*_u8(a,uint32(fg)+1)=uint8(afp)
afq=int32(uint32(x)>>8)
*_u8(a,uint32(fg))=uint8(afq)
dm=65280
afr=base.B2i32(x&dm==dm)
if x&dm==dm{goto lj
}
Cm=1
lk: *_u8(a,uint32(fg+Cm))=uint8(x)
if x&dm==dm{goto ll
}
Cn=2
lm:afs=0
*_u8(a,uint32(fg+Cn))=uint8(afs)
if x&dm==dm{goto ln
}
Co=fg+1
lo:Cp=255
if x&Cp==Cp{goto lp
}
Cq=1
lq:Cr=Co+Cq
goto la
lb:Ch=3
goto lc
ld:Ci=2
goto le
lf:Cj=bw+2
goto lg
lh:Cl=2
goto li
lj:Cm=2
goto lk
ll:Cn=3
goto lm
ln:Co=fg+2
goto lo
lp:Cq=2
goto lq
b1:rD=nU>>31
iv=int32(*_u8(a,uint32(nU^rD-rD)+uint32(_consts[2])))
if e<iv{goto lr
}
ls:if uint32(iu)<256{goto lt
}
Cu= *_i32(a,uint32(b)+960)
Cv=int32(*_i8(a,uint32(b)+1264))
nV=fh-Cv
if nV<0{goto lu
}
CH=y
CI=nV
CJ=int32(int64(Cu)|int64(fi<<(uint(Cv)%32)))
lv:b4=CH
rE=CI
CK=0
rF=CJ
lw:CL= -1
CM=iv+CK
afI= *_i32(a,uint32(b+CM<<2))
rG=int32(int64((nU+rD)&int32(int64(CL<<(uint(iv)%32))^int64(CL)))|int64(afI<<(uint(iv)%32)))
afJ=int32(*_i8(a,uint32(CM+b)+1024))
CN=afJ+iv
nW=rE-CN
if nW<0{goto lx
}
CZ=b4
C0=nW
C1=int32(int64(rF<<(uint(CN)%32))|int64(rG))
ly:bx=CZ
iy=C0
iz=C1
iA=0
goto b2
lr:Cs= *_i32(a,uint32(c)+32)
Ct= *_i32(a,uint32(Cs))
*_i32(a,uint32(Ct)+20)=6
afv= *_i32(a,uint32(Ct))
m.T0[afv].(func(*base.Module,int32))(m,Cs)
a=m.M
afw=m.ExcPending
if afw!=0{goto a
}
goto ls
lt:b4=y
rE=fh
CK=iu
rF=fi
goto lw
lu:z=int32(int64(fi<<(uint(fh)%32))|int64(int32(uint32(Cu)>>(uint(0-nV)%32))))
iw=int32(uint32(z)>>24)
*_u8(a,uint32(y))=uint8(iw)
if z&(-16843010-z)&-2139062144!=0{goto lz
}
*_u8(a,uint32(y)+3)=uint8(z)
afF=int32(uint32(z)>>8)
*_u8(a,uint32(y)+2)=uint8(afF)
afG=int32(uint32(z)>>16)
*_u8(a,uint32(y)+1)=uint8(afG)
CG=y+4
lA:afH= *_i32(a,uint32(b)+960)
CH=CG
CI=nV+32
CJ=afH
goto lv
lz:afx=0
*_u8(a,uint32(y)+1)=uint8(afx)
afy=base.B2i32(iw==255)
if iw==255{goto lB
}
Cw=2
lC:afz=0
*_u8(a,uint32(y+Cw))=uint8(afz)
if iw==255{goto lD
}
Cx=1
lE:afA=int32(uint32(z)>>16)
*_u8(a,uint32(y+Cx))=uint8(afA)
if iw==255{goto lF
}
Cy=y+1
lG:Cz=16711680
if z&Cz==Cz{goto lH
}
CA=1
lI:fj=Cy+CA
afB=0
*_u8(a,uint32(fj)+1)=uint8(afB)
afC=int32(uint32(z)>>8)
*_u8(a,uint32(fj))=uint8(afC)
dn=65280
afD=base.B2i32(z&dn==dn)
if z&dn==dn{goto lJ
}
CB=1
lK: *_u8(a,uint32(fj+CB))=uint8(z)
if z&dn==dn{goto lL
}
CC=2
lM:afE=0
*_u8(a,uint32(fj+CC))=uint8(afE)
if z&dn==dn{goto lN
}
CD=fj+1
lO:CE=255
if z&CE==CE{goto lP
}
CF=1
lQ:CG=CD+CF
goto lA
lB:Cw=3
goto lC
lD:Cx=2
goto lE
lF:Cy=y+2
goto lG
lH:CA=2
goto lI
lJ:CB=2
goto lK
lL:CC=3
goto lM
lN:CD=fj+2
goto lO
lP:CF=2
goto lQ
lx:A=int32(int64(rF<<(uint(rE)%32))|int64(rG>>(uint(0-nW)%32)))
ix=int32(uint32(A)>>24)
*_u8(a,uint32(b4))=uint8(ix)
if A&(-16843010-A)&-2139062144!=0{goto lR
}
*_u8(a,uint32(b4)+3)=uint8(A)
afS=int32(uint32(A)>>8)
*_u8(a,uint32(b4)+2)=uint8(afS)
afT=int32(uint32(A)>>16)
*_u8(a,uint32(b4)+1)=uint8(afT)
CY=b4+4
lS:CZ=CY
C0=nW+32
C1=rG
goto ly
lR:afK=0
*_u8(a,uint32(b4)+1)=uint8(afK)
afL=base.B2i32(ix==255)
if ix==255{goto lT
}
CO=2
lU:afM=0
*_u8(a,uint32(b4+CO))=uint8(afM)
if ix==255{goto lV
}
CP=1
lW:afN=int32(uint32(A)>>16)
*_u8(a,uint32(b4+CP))=uint8(afN)
if ix==255{goto lX
}
CQ=b4+1
lY:CR=16711680
if A&CR==CR{goto lZ
}
CS=1
l0:fk=CQ+CS
afO=0
*_u8(a,uint32(fk)+1)=uint8(afO)
afP=int32(uint32(A)>>8)
*_u8(a,uint32(fk))=uint8(afP)
do=65280
afQ=base.B2i32(A&do==do)
if A&do==do{goto l1
}
CT=1
l2: *_u8(a,uint32(fk+CT))=uint8(A)
if A&do==do{goto l3
}
CU=2
l4:afR=0
*_u8(a,uint32(fk+CU))=uint8(afR)
if A&do==do{goto l5
}
CV=fk+1
l6:CW=255
if A&CW==CW{goto l7
}
CX=1
l8:CY=CV+CX
goto lS
lT:CO=3
goto lU
lV:CP=2
goto lW
lX:CQ=b4+2
goto lY
lZ:CS=2
goto l0
l1:CT=2
goto l2
l3:CU=3
goto l4
l5:CV=fk+2
goto l6
l7:CX=2
goto l8
b3:rH=nX>>31
iB=int32(*_u8(a,uint32(nX^rH-rH)+uint32(_consts[2])))
if e<iB{goto l9
}
ma:if uint32(iA)<256{goto mb
}
C4=iA-256
C5= *_i32(a,uint32(b)+960)
C6=int32(*_i8(a,uint32(b)+1264))
nY=iy-C6
if nY<0{goto mc
}
bN=bx
rI=C4
nZ=nY
n0=int32(int64(C5)|int64(iz<<(uint(C6)%32)))
aa:Di= -1
Dj=rI+iB
af7= *_i32(a,uint32(b+Dj<<2))
rJ=int32(int64((nX+rH)&int32(int64(Di<<(uint(iB)%32))^int64(Di)))|int64(af7<<(uint(iB)%32)))
af8=int32(*_i8(a,uint32(Dj+b)+1024))
Dk=af8+iB
n1=nZ-Dk
if n1<0{goto md
}
Dw=bN
Dx=n1
Dy=int32(int64(n0<<(uint(Dk)%32))|int64(rJ))
me:by=Dw
iE=Dx
iF=Dy
iG=0
goto b4
l9:C2= *_i32(a,uint32(c)+32)
C3= *_i32(a,uint32(C2))
*_i32(a,uint32(C3)+20)=6
afU= *_i32(a,uint32(C3))
m.T0[afU].(func(*base.Module,int32))(m,C2)
a=m.M
afV=m.ExcPending
if afV!=0{goto a
}
goto ma
mb:bN=bx
rI=iA
nZ=iy
n0=iz
goto aa
mc:B=int32(int64(iz<<(uint(iy)%32))|int64(int32(uint32(C5)>>(uint(0-nY)%32))))
iC=int32(uint32(B)>>24)
*_u8(a,uint32(bx))=uint8(iC)
if B&(-16843010-B)&-2139062144!=0{goto mf
}
*_u8(a,uint32(bx)+3)=uint8(B)
af4=int32(uint32(B)>>8)
*_u8(a,uint32(bx)+2)=uint8(af4)
af5=int32(uint32(B)>>16)
*_u8(a,uint32(bx)+1)=uint8(af5)
Dh=bx+4
mg:af6= *_i32(a,uint32(b)+960)
bN=Dh
rI=C4
nZ=nY+32
n0=af6
goto aa
mf:afW=0
*_u8(a,uint32(bx)+1)=uint8(afW)
afX=base.B2i32(iC==255)
if iC==255{goto mh
}
C7=2
mi:afY=0
*_u8(a,uint32(bx+C7))=uint8(afY)
if iC==255{goto mj
}
C8=1
mk:afZ=int32(uint32(B)>>16)
*_u8(a,uint32(bx+C8))=uint8(afZ)
if iC==255{goto ml
}
C9=bx+1
mm:Da=16711680
if B&Da==Da{goto mn
}
Db=1
mo:fl=C9+Db
af0=0
*_u8(a,uint32(fl)+1)=uint8(af0)
af1=int32(uint32(B)>>8)
*_u8(a,uint32(fl))=uint8(af1)
dp=65280
af2=base.B2i32(B&dp==dp)
if B&dp==dp{goto mp
}
Dc=1
mq: *_u8(a,uint32(fl+Dc))=uint8(B)
if B&dp==dp{goto mr
}
Dd=2
ms:af3=0
*_u8(a,uint32(fl+Dd))=uint8(af3)
if B&dp==dp{goto mt
}
De=fl+1
mu:Df=255
if B&Df==Df{goto mv
}
Dg=1
mw:Dh=De+Dg
goto mg
mh:C7=3
goto mi
mj:C8=2
goto mk
ml:C9=bx+2
goto mm
mn:Db=2
goto mo
mp:Dc=2
goto mq
mr:Dd=3
goto ms
mt:De=fl+2
goto mu
mv:Dg=2
goto mw
md:C=int32(int64(n0<<(uint(nZ)%32))|int64(rJ>>(uint(0-n1)%32)))
iD=int32(uint32(C)>>24)
*_u8(a,uint32(bN))=uint8(iD)
if C&(-16843010-C)&-2139062144!=0{goto mx
}
*_u8(a,uint32(bN)+3)=uint8(C)
agh=int32(uint32(C)>>8)
*_u8(a,uint32(bN)+2)=uint8(agh)
agi=int32(uint32(C)>>16)
*_u8(a,uint32(bN)+1)=uint8(agi)
Dv=bN+4
my:Dw=Dv
Dx=n1+32
Dy=rJ
goto me
mx:af9=0
*_u8(a,uint32(bN)+1)=uint8(af9)
aga=base.B2i32(iD==255)
if iD==255{goto mz
}
Dl=2
mA:agb=0
*_u8(a,uint32(bN+Dl))=uint8(agb)
if iD==255{goto mB
}
Dm=1
mC:agc=int32(uint32(C)>>16)
*_u8(a,uint32(bN+Dm))=uint8(agc)
if iD==255{goto mD
}
Dn=bN+1
mE:Do=16711680
if C&Do==Do{goto mF
}
Dp=1
mG:fm=Dn+Dp
agd=0
*_u8(a,uint32(fm)+1)=uint8(agd)
age=int32(uint32(C)>>8)
*_u8(a,uint32(fm))=uint8(age)
dq=65280
agf=base.B2i32(C&dq==dq)
if C&dq==dq{goto mH
}
Dq=1
mI: *_u8(a,uint32(fm+Dq))=uint8(C)
if C&dq==dq{goto mJ
}
Dr=2
mK:agg=0
*_u8(a,uint32(fm+Dr))=uint8(agg)
if C&dq==dq{goto mL
}
Ds=fm+1
mM:Dt=255
if C&Dt==Dt{goto mN
}
Du=1
mO:Dv=Ds+Du
goto my
mz:Dl=3
goto mA
mB:Dm=2
goto mC
mD:Dn=bN+2
goto mE
mF:Dp=2
goto mG
mH:Dq=2
goto mI
mJ:Dr=3
goto mK
mL:Ds=fm+2
goto mM
mN:Du=2
goto mO
b5:rK=n2>>31
iH=int32(*_u8(a,uint32(n2^rK-rK)+uint32(_consts[2])))
if e<iH{goto mP
}
mQ:if uint32(iG)<256{goto mR
}
DB=iG-256
DC= *_i32(a,uint32(b)+960)
DD=int32(*_i8(a,uint32(b)+1264))
n3=iE-DD
if n3<0{goto mS
}
bO=by
rL=DB
n4=n3
n5=int32(int64(DC)|int64(iF<<(uint(DD)%32)))
ab:DP= -1
DQ=rL+iH
agw= *_i32(a,uint32(b+DQ<<2))
rM=int32(int64((n2+rK)&int32(int64(DP<<(uint(iH)%32))^int64(DP)))|int64(agw<<(uint(iH)%32)))
agx=int32(*_i8(a,uint32(DQ+b)+1024))
DR=agx+iH
n6=n4-DR
if n6<0{goto mT
}
D3=bO
D4=n6
D5=int32(int64(n5<<(uint(DR)%32))|int64(rM))
mU:bz=D3
iK=D4
iL=D5
iM=0
goto b6
mP:Dz= *_i32(a,uint32(c)+32)
DA= *_i32(a,uint32(Dz))
*_i32(a,uint32(DA)+20)=6
agj= *_i32(a,uint32(DA))
m.T0[agj].(func(*base.Module,int32))(m,Dz)
a=m.M
agk=m.ExcPending
if agk!=0{goto a
}
goto mQ
mR:bO=by
rL=iG
n4=iE
n5=iF
goto ab
mS:D=int32(int64(iF<<(uint(iE)%32))|int64(int32(uint32(DC)>>(uint(0-n3)%32))))
iI=int32(uint32(D)>>24)
*_u8(a,uint32(by))=uint8(iI)
if D&(-16843010-D)&-2139062144!=0{goto mV
}
*_u8(a,uint32(by)+3)=uint8(D)
agt=int32(uint32(D)>>8)
*_u8(a,uint32(by)+2)=uint8(agt)
agu=int32(uint32(D)>>16)
*_u8(a,uint32(by)+1)=uint8(agu)
DO=by+4
mW:agv= *_i32(a,uint32(b)+960)
bO=DO
rL=DB
n4=n3+32
n5=agv
goto ab
mV:agl=0
*_u8(a,uint32(by)+1)=uint8(agl)
agm=base.B2i32(iI==255)
if iI==255{goto mX
}
DE=2
mY:agn=0
*_u8(a,uint32(by+DE))=uint8(agn)
if iI==255{goto mZ
}
DF=1
m0:ago=int32(uint32(D)>>16)
*_u8(a,uint32(by+DF))=uint8(ago)
if iI==255{goto m1
}
DG=by+1
m2:DH=16711680
if D&DH==DH{goto m3
}
DI=1
m4:fn=DG+DI
agp=0
*_u8(a,uint32(fn)+1)=uint8(agp)
agq=int32(uint32(D)>>8)
*_u8(a,uint32(fn))=uint8(agq)
dr=65280
agr=base.B2i32(D&dr==dr)
if D&dr==dr{goto m5
}
DJ=1
m6: *_u8(a,uint32(fn+DJ))=uint8(D)
if D&dr==dr{goto m7
}
DK=2
m8:ags=0
*_u8(a,uint32(fn+DK))=uint8(ags)
if D&dr==dr{goto m9
}
DL=fn+1
na:DM=255
if D&DM==DM{goto nb
}
DN=1
nc:DO=DL+DN
goto mW
mX:DE=3
goto mY
mZ:DF=2
goto m0
m1:DG=by+2
goto m2
m3:DI=2
goto m4
m5:DJ=2
goto m6
m7:DK=3
goto m8
m9:DL=fn+2
goto na
nb:DN=2
goto nc
mT:E=int32(int64(n5<<(uint(n4)%32))|int64(rM>>(uint(0-n6)%32)))
iJ=int32(uint32(E)>>24)
*_u8(a,uint32(bO))=uint8(iJ)
if E&(-16843010-E)&-2139062144!=0{goto nd
}
*_u8(a,uint32(bO)+3)=uint8(E)
agG=int32(uint32(E)>>8)
*_u8(a,uint32(bO)+2)=uint8(agG)
agH=int32(uint32(E)>>16)
*_u8(a,uint32(bO)+1)=uint8(agH)
D2=bO+4
ne:D3=D2
D4=n6+32
D5=rM
goto mU
nd:agy=0
*_u8(a,uint32(bO)+1)=uint8(agy)
agz=base.B2i32(iJ==255)
if iJ==255{goto nf
}
DS=2
ng:agA=0
*_u8(a,uint32(bO+DS))=uint8(agA)
if iJ==255{goto nh
}
DT=1
ni:agB=int32(uint32(E)>>16)
*_u8(a,uint32(bO+DT))=uint8(agB)
if iJ==255{goto nj
}
DU=bO+1
nk:DV=16711680
if E&DV==DV{goto nl
}
DW=1
nm:fo=DU+DW
agC=0
*_u8(a,uint32(fo)+1)=uint8(agC)
agD=int32(uint32(E)>>8)
*_u8(a,uint32(fo))=uint8(agD)
ds=65280
agE=base.B2i32(E&ds==ds)
if E&ds==ds{goto nn
}
DX=1
no: *_u8(a,uint32(fo+DX))=uint8(E)
if E&ds==ds{goto np
}
DY=2
nq:agF=0
*_u8(a,uint32(fo+DY))=uint8(agF)
if E&ds==ds{goto nr
}
DZ=fo+1
ns:D0=255
if E&D0==D0{goto nt
}
D1=1
nu:D2=DZ+D1
goto ne
nf:DS=3
goto ng
nh:DT=2
goto ni
nj:DU=bO+2
goto nk
nl:DW=2
goto nm
nn:DX=2
goto no
np:DY=3
goto nq
nr:DZ=fo+2
goto ns
nt:D1=2
goto nu
b7:rN=n7>>31
iN=int32(*_u8(a,uint32(n7^rN-rN)+uint32(_consts[2])))
if e<iN{goto nv
}
nw:if uint32(iM)<256{goto nx
}
D8=iM-256
D9= *_i32(a,uint32(b)+960)
Ea=int32(*_i8(a,uint32(b)+1264))
n8=iK-Ea
if n8<0{goto ny
}
bP=bz
rO=D8
n9=n8
oa=int32(int64(D9)|int64(iL<<(uint(Ea)%32)))
ac:Em= -1
En=rO+iN
agV= *_i32(a,uint32(b+En<<2))
rP=int32(int64((n7+rN)&int32(int64(Em<<(uint(iN)%32))^int64(Em)))|int64(agV<<(uint(iN)%32)))
agW=int32(*_i8(a,uint32(En+b)+1024))
Eo=agW+iN
ob=n9-Eo
if ob<0{goto nz
}
EA=bP
EB=ob
EC=int32(int64(oa<<(uint(Eo)%32))|int64(rP))
nA:bA=EA
iQ=EB
iR=EC
iS=0
goto b8
nv:D6= *_i32(a,uint32(c)+32)
D7= *_i32(a,uint32(D6))
*_i32(a,uint32(D7)+20)=6
agI= *_i32(a,uint32(D7))
m.T0[agI].(func(*base.Module,int32))(m,D6)
a=m.M
agJ=m.ExcPending
if agJ!=0{goto a
}
goto nw
nx:bP=bz
rO=iM
n9=iK
oa=iL
goto ac
ny:F=int32(int64(iL<<(uint(iK)%32))|int64(int32(uint32(D9)>>(uint(0-n8)%32))))
iO=int32(uint32(F)>>24)
*_u8(a,uint32(bz))=uint8(iO)
if F&(-16843010-F)&-2139062144!=0{goto nB
}
*_u8(a,uint32(bz)+3)=uint8(F)
agS=int32(uint32(F)>>8)
*_u8(a,uint32(bz)+2)=uint8(agS)
agT=int32(uint32(F)>>16)
*_u8(a,uint32(bz)+1)=uint8(agT)
El=bz+4
nC:agU= *_i32(a,uint32(b)+960)
bP=El
rO=D8
n9=n8+32
oa=agU
goto ac
nB:agK=0
*_u8(a,uint32(bz)+1)=uint8(agK)
agL=base.B2i32(iO==255)
if iO==255{goto nD
}
Eb=2
nE:agM=0
*_u8(a,uint32(bz+Eb))=uint8(agM)
if iO==255{goto nF
}
Ec=1
nG:agN=int32(uint32(F)>>16)
*_u8(a,uint32(bz+Ec))=uint8(agN)
if iO==255{goto nH
}
Ed=bz+1
nI:Ee=16711680
if F&Ee==Ee{goto nJ
}
Ef=1
nK:fp=Ed+Ef
agO=0
*_u8(a,uint32(fp)+1)=uint8(agO)
agP=int32(uint32(F)>>8)
*_u8(a,uint32(fp))=uint8(agP)
dt=65280
agQ=base.B2i32(F&dt==dt)
if F&dt==dt{goto nL
}
Eg=1
nM: *_u8(a,uint32(fp+Eg))=uint8(F)
if F&dt==dt{goto nN
}
Eh=2
nO:agR=0
*_u8(a,uint32(fp+Eh))=uint8(agR)
if F&dt==dt{goto nP
}
Ei=fp+1
nQ:Ej=255
if F&Ej==Ej{goto nR
}
Ek=1
nS:El=Ei+Ek
goto nC
nD:Eb=3
goto nE
nF:Ec=2
goto nG
nH:Ed=bz+2
goto nI
nJ:Ef=2
goto nK
nL:Eg=2
goto nM
nN:Eh=3
goto nO
nP:Ei=fp+2
goto nQ
nR:Ek=2
goto nS
nz:G=int32(int64(oa<<(uint(n9)%32))|int64(rP>>(uint(0-ob)%32)))
iP=int32(uint32(G)>>24)
*_u8(a,uint32(bP))=uint8(iP)
if G&(-16843010-G)&-2139062144!=0{goto nT
}
*_u8(a,uint32(bP)+3)=uint8(G)
ag5=int32(uint32(G)>>8)
*_u8(a,uint32(bP)+2)=uint8(ag5)
ag6=int32(uint32(G)>>16)
*_u8(a,uint32(bP)+1)=uint8(ag6)
Ez=bP+4
nU:EA=Ez
EB=ob+32
EC=rP
goto nA
nT:agX=0
*_u8(a,uint32(bP)+1)=uint8(agX)
agY=base.B2i32(iP==255)
if iP==255{goto nV
}
Ep=2
nW:agZ=0
*_u8(a,uint32(bP+Ep))=uint8(agZ)
if iP==255{goto nX
}
Eq=1
nY:ag0=int32(uint32(G)>>16)
*_u8(a,uint32(bP+Eq))=uint8(ag0)
if iP==255{goto nZ
}
Er=bP+1
n0:Es=16711680
if G&Es==Es{goto n1
}
Et=1
n2:fq=Er+Et
ag1=0
*_u8(a,uint32(fq)+1)=uint8(ag1)
ag2=int32(uint32(G)>>8)
*_u8(a,uint32(fq))=uint8(ag2)
du=65280
ag3=base.B2i32(G&du==du)
if G&du==du{goto n3
}
Eu=1
n4: *_u8(a,uint32(fq+Eu))=uint8(G)
if G&du==du{goto n5
}
Ev=2
n6:ag4=0
*_u8(a,uint32(fq+Ev))=uint8(ag4)
if G&du==du{goto n7
}
Ew=fq+1
n8:Ex=255
if G&Ex==Ex{goto n9
}
Ey=1
oa:Ez=Ew+Ey
goto nU
nV:Ep=3
goto nW
nX:Eq=2
goto nY
nZ:Er=bP+2
goto n0
n1:Et=2
goto n2
n3:Eu=2
goto n4
n5:Ev=3
goto n6
n7:Ew=fq+2
goto n8
n9:Ey=2
goto oa
b9:rQ=oc>>31
iT=int32(*_u8(a,uint32(oc^rQ-rQ)+uint32(_consts[2])))
if e<iT{goto ob
}
oc:if uint32(iS)<256{goto od
}
EF=iS-256
EG= *_i32(a,uint32(b)+960)
EH=int32(*_i8(a,uint32(b)+1264))
od=iQ-EH
if od<0{goto oe
}
bQ=bA
rR=EF
oe=od
of=int32(int64(EG)|int64(iR<<(uint(EH)%32)))
ad:ET= -1
EU=rR+iT
ahk= *_i32(a,uint32(b+EU<<2))
rS=int32(int64((oc+rQ)&int32(int64(ET<<(uint(iT)%32))^int64(ET)))|int64(ahk<<(uint(iT)%32)))
ahl=int32(*_i8(a,uint32(EU+b)+1024))
EV=ahl+iT
og=oe-EV
if og<0{goto of
}
E7=bQ
E8=og
E9=int32(int64(of<<(uint(EV)%32))|int64(rS))
og:bB=E7
iW=E8
iX=E9
iY=0
goto ca
ob:ED= *_i32(a,uint32(c)+32)
EE= *_i32(a,uint32(ED))
*_i32(a,uint32(EE)+20)=6
ag7= *_i32(a,uint32(EE))
m.T0[ag7].(func(*base.Module,int32))(m,ED)
a=m.M
ag8=m.ExcPending
if ag8!=0{goto a
}
goto oc
od:bQ=bA
rR=iS
oe=iQ
of=iR
goto ad
oe:H=int32(int64(iR<<(uint(iQ)%32))|int64(int32(uint32(EG)>>(uint(0-od)%32))))
iU=int32(uint32(H)>>24)
*_u8(a,uint32(bA))=uint8(iU)
if H&(-16843010-H)&-2139062144!=0{goto oh
}
*_u8(a,uint32(bA)+3)=uint8(H)
ahh=int32(uint32(H)>>8)
*_u8(a,uint32(bA)+2)=uint8(ahh)
ahi=int32(uint32(H)>>16)
*_u8(a,uint32(bA)+1)=uint8(ahi)
ES=bA+4
oi:ahj= *_i32(a,uint32(b)+960)
bQ=ES
rR=EF
oe=od+32
of=ahj
goto ad
oh:ag9=0
*_u8(a,uint32(bA)+1)=uint8(ag9)
aha=base.B2i32(iU==255)
if iU==255{goto oj
}
EI=2
ok:ahb=0
*_u8(a,uint32(bA+EI))=uint8(ahb)
if iU==255{goto ol
}
EJ=1
om:ahc=int32(uint32(H)>>16)
*_u8(a,uint32(bA+EJ))=uint8(ahc)
if iU==255{goto on
}
EK=bA+1
oo:EL=16711680
if H&EL==EL{goto op
}
EM=1
oq:fr=EK+EM
ahd=0
*_u8(a,uint32(fr)+1)=uint8(ahd)
ahe=int32(uint32(H)>>8)
*_u8(a,uint32(fr))=uint8(ahe)
dv=65280
ahf=base.B2i32(H&dv==dv)
if H&dv==dv{goto or
}
EN=1
os: *_u8(a,uint32(fr+EN))=uint8(H)
if H&dv==dv{goto ot
}
EO=2
ou:ahg=0
*_u8(a,uint32(fr+EO))=uint8(ahg)
if H&dv==dv{goto ov
}
EP=fr+1
ow:EQ=255
if H&EQ==EQ{goto ox
}
ER=1
oy:ES=EP+ER
goto oi
oj:EI=3
goto ok
ol:EJ=2
goto om
on:EK=bA+2
goto oo
op:EM=2
goto oq
or:EN=2
goto os
ot:EO=3
goto ou
ov:EP=fr+2
goto ow
ox:ER=2
goto oy
of:I=int32(int64(of<<(uint(oe)%32))|int64(rS>>(uint(0-og)%32)))
iV=int32(uint32(I)>>24)
*_u8(a,uint32(bQ))=uint8(iV)
if I&(-16843010-I)&-2139062144!=0{goto oz
}
*_u8(a,uint32(bQ)+3)=uint8(I)
ahu=int32(uint32(I)>>8)
*_u8(a,uint32(bQ)+2)=uint8(ahu)
ahv=int32(uint32(I)>>16)
*_u8(a,uint32(bQ)+1)=uint8(ahv)
E6=bQ+4
oA:E7=E6
E8=og+32
E9=rS
goto og
oz:ahm=0
*_u8(a,uint32(bQ)+1)=uint8(ahm)
ahn=base.B2i32(iV==255)
if iV==255{goto oB
}
EW=2
oC:aho=0
*_u8(a,uint32(bQ+EW))=uint8(aho)
if iV==255{goto oD
}
EX=1
oE:ahp=int32(uint32(I)>>16)
*_u8(a,uint32(bQ+EX))=uint8(ahp)
if iV==255{goto oF
}
EY=bQ+1
oG:EZ=16711680
if I&EZ==EZ{goto oH
}
E0=1
oI:fs=EY+E0
ahq=0
*_u8(a,uint32(fs)+1)=uint8(ahq)
ahr=int32(uint32(I)>>8)
*_u8(a,uint32(fs))=uint8(ahr)
dw=65280
ahs=base.B2i32(I&dw==dw)
if I&dw==dw{goto oJ
}
E1=1
oK: *_u8(a,uint32(fs+E1))=uint8(I)
if I&dw==dw{goto oL
}
E2=2
oM:aht=0
*_u8(a,uint32(fs+E2))=uint8(aht)
if I&dw==dw{goto oN
}
E3=fs+1
oO:E4=255
if I&E4==E4{goto oP
}
E5=1
oQ:E6=E3+E5
goto oA
oB:EW=3
goto oC
oD:EX=2
goto oE
oF:EY=bQ+2
goto oG
oH:E0=2
goto oI
oJ:E1=2
goto oK
oL:E2=3
goto oM
oN:E3=fs+2
goto oO
oP:E5=2
goto oQ
cb:rT=oh>>31
iZ=int32(*_u8(a,uint32(oh^rT-rT)+uint32(_consts[2])))
if e<iZ{goto oR
}
oS:if uint32(iY)<256{goto oT
}
Fc=iY-256
Fd= *_i32(a,uint32(b)+960)
Fe=int32(*_i8(a,uint32(b)+1264))
oi=iW-Fe
if oi<0{goto oU
}
bR=bB
rU=Fc
oj=oi
ok=int32(int64(Fd)|int64(iX<<(uint(Fe)%32)))
ae:Fq= -1
Fr=rU+iZ
ahJ= *_i32(a,uint32(b+Fr<<2))
rV=int32(int64((oh+rT)&int32(int64(Fq<<(uint(iZ)%32))^int64(Fq)))|int64(ahJ<<(uint(iZ)%32)))
ahK=int32(*_i8(a,uint32(Fr+b)+1024))
Fs=ahK+iZ
ol=oj-Fs
if ol<0{goto oV
}
FE=bR
FF=ol
FG=int32(int64(ok<<(uint(Fs)%32))|int64(rV))
oW:bC=FE
i2=FF
i3=FG
i4=0
goto cc
oR:Fa= *_i32(a,uint32(c)+32)
Fb= *_i32(a,uint32(Fa))
*_i32(a,uint32(Fb)+20)=6
ahw= *_i32(a,uint32(Fb))
m.T0[ahw].(func(*base.Module,int32))(m,Fa)
a=m.M
ahx=m.ExcPending
if ahx!=0{goto a
}
goto oS
oT:bR=bB
rU=iY
oj=iW
ok=iX
goto ae
oU:J=int32(int64(iX<<(uint(iW)%32))|int64(int32(uint32(Fd)>>(uint(0-oi)%32))))
i0=int32(uint32(J)>>24)
*_u8(a,uint32(bB))=uint8(i0)
if J&(-16843010-J)&-2139062144!=0{goto oX
}
*_u8(a,uint32(bB)+3)=uint8(J)
ahG=int32(uint32(J)>>8)
*_u8(a,uint32(bB)+2)=uint8(ahG)
ahH=int32(uint32(J)>>16)
*_u8(a,uint32(bB)+1)=uint8(ahH)
Fp=bB+4
oY:ahI= *_i32(a,uint32(b)+960)
bR=Fp
rU=Fc
oj=oi+32
ok=ahI
goto ae
oX:ahy=0
*_u8(a,uint32(bB)+1)=uint8(ahy)
ahz=base.B2i32(i0==255)
if i0==255{goto oZ
}
Ff=2
o0:ahA=0
*_u8(a,uint32(bB+Ff))=uint8(ahA)
if i0==255{goto o1
}
Fg=1
o2:ahB=int32(uint32(J)>>16)
*_u8(a,uint32(bB+Fg))=uint8(ahB)
if i0==255{goto o3
}
Fh=bB+1
o4:Fi=16711680
if J&Fi==Fi{goto o5
}
Fj=1
o6:ft=Fh+Fj
ahC=0
*_u8(a,uint32(ft)+1)=uint8(ahC)
ahD=int32(uint32(J)>>8)
*_u8(a,uint32(ft))=uint8(ahD)
dx=65280
ahE=base.B2i32(J&dx==dx)
if J&dx==dx{goto o7
}
Fk=1
o8: *_u8(a,uint32(ft+Fk))=uint8(J)
if J&dx==dx{goto o9
}
Fl=2
pa:ahF=0
*_u8(a,uint32(ft+Fl))=uint8(ahF)
if J&dx==dx{goto pb
}
Fm=ft+1
pc:Fn=255
if J&Fn==Fn{goto pd
}
Fo=1
pe:Fp=Fm+Fo
goto oY
oZ:Ff=3
goto o0
o1:Fg=2
goto o2
o3:Fh=bB+2
goto o4
o5:Fj=2
goto o6
o7:Fk=2
goto o8
o9:Fl=3
goto pa
pb:Fm=ft+2
goto pc
pd:Fo=2
goto pe
oV:K=int32(int64(ok<<(uint(oj)%32))|int64(rV>>(uint(0-ol)%32)))
i1=int32(uint32(K)>>24)
*_u8(a,uint32(bR))=uint8(i1)
if K&(-16843010-K)&-2139062144!=0{goto pf
}
*_u8(a,uint32(bR)+3)=uint8(K)
ahT=int32(uint32(K)>>8)
*_u8(a,uint32(bR)+2)=uint8(ahT)
ahU=int32(uint32(K)>>16)
*_u8(a,uint32(bR)+1)=uint8(ahU)
FD=bR+4
pg:FE=FD
FF=ol+32
FG=rV
goto oW
pf:ahL=0
*_u8(a,uint32(bR)+1)=uint8(ahL)
ahM=base.B2i32(i1==255)
if i1==255{goto ph
}
Ft=2
pi:ahN=0
*_u8(a,uint32(bR+Ft))=uint8(ahN)
if i1==255{goto pj
}
Fu=1
pk:ahO=int32(uint32(K)>>16)
*_u8(a,uint32(bR+Fu))=uint8(ahO)
if i1==255{goto pl
}
Fv=bR+1
pm:Fw=16711680
if K&Fw==Fw{goto pn
}
Fx=1
po:fu=Fv+Fx
ahP=0
*_u8(a,uint32(fu)+1)=uint8(ahP)
ahQ=int32(uint32(K)>>8)
*_u8(a,uint32(fu))=uint8(ahQ)
dy=65280
ahR=base.B2i32(K&dy==dy)
if K&dy==dy{goto pp
}
Fy=1
pq: *_u8(a,uint32(fu+Fy))=uint8(K)
if K&dy==dy{goto pr
}
Fz=2
ps:ahS=0
*_u8(a,uint32(fu+Fz))=uint8(ahS)
if K&dy==dy{goto pt
}
FA=fu+1
pu:FB=255
if K&FB==FB{goto pv
}
FC=1
pw:FD=FA+FC
goto pg
ph:Ft=3
goto pi
pj:Fu=2
goto pk
pl:Fv=bR+2
goto pm
pn:Fx=2
goto po
pp:Fy=2
goto pq
pr:Fz=3
goto ps
pt:FA=fu+2
goto pu
pv:FC=2
goto pw
cd:rW=om>>31
i5=int32(*_u8(a,uint32(om^rW-rW)+uint32(_consts[2])))
if e<i5{goto px
}
py:if uint32(i4)<256{goto pz
}
FJ=i4-256
FK= *_i32(a,uint32(b)+960)
FL=int32(*_i8(a,uint32(b)+1264))
on=i2-FL
if on<0{goto pA
}
bS=bC
rX=FJ
oo=on
op=int32(int64(FK)|int64(i3<<(uint(FL)%32)))
af:FX= -1
FY=rX+i5
ah8= *_i32(a,uint32(b+FY<<2))
rY=int32(int64((om+rW)&int32(int64(FX<<(uint(i5)%32))^int64(FX)))|int64(ah8<<(uint(i5)%32)))
ah9=int32(*_i8(a,uint32(FY+b)+1024))
FZ=ah9+i5
oq=oo-FZ
if oq<0{goto pB
}
Gb=bS
Gc=oq
Gd=int32(int64(op<<(uint(FZ)%32))|int64(rY))
pC:bD=Gb
i8=Gc
i9=Gd
ja=0
goto ce
px:FH= *_i32(a,uint32(c)+32)
FI= *_i32(a,uint32(FH))
*_i32(a,uint32(FI)+20)=6
ahV= *_i32(a,uint32(FI))
m.T0[ahV].(func(*base.Module,int32))(m,FH)
a=m.M
ahW=m.ExcPending
if ahW!=0{goto a
}
goto py
pz:bS=bC
rX=i4
oo=i2
op=i3
goto af
pA:L=int32(int64(i3<<(uint(i2)%32))|int64(int32(uint32(FK)>>(uint(0-on)%32))))
i6=int32(uint32(L)>>24)
*_u8(a,uint32(bC))=uint8(i6)
if L&(-16843010-L)&-2139062144!=0{goto pD
}
*_u8(a,uint32(bC)+3)=uint8(L)
ah5=int32(uint32(L)>>8)
*_u8(a,uint32(bC)+2)=uint8(ah5)
ah6=int32(uint32(L)>>16)
*_u8(a,uint32(bC)+1)=uint8(ah6)
FW=bC+4
pE:ah7= *_i32(a,uint32(b)+960)
bS=FW
rX=FJ
oo=on+32
op=ah7
goto af
pD:ahX=0
*_u8(a,uint32(bC)+1)=uint8(ahX)
ahY=base.B2i32(i6==255)
if i6==255{goto pF
}
FM=2
pG:ahZ=0
*_u8(a,uint32(bC+FM))=uint8(ahZ)
if i6==255{goto pH
}
FN=1
pI:ah0=int32(uint32(L)>>16)
*_u8(a,uint32(bC+FN))=uint8(ah0)
if i6==255{goto pJ
}
FO=bC+1
pK:FP=16711680
if L&FP==FP{goto pL
}
FQ=1
pM:fv=FO+FQ
ah1=0
*_u8(a,uint32(fv)+1)=uint8(ah1)
ah2=int32(uint32(L)>>8)
*_u8(a,uint32(fv))=uint8(ah2)
dz=65280
ah3=base.B2i32(L&dz==dz)
if L&dz==dz{goto pN
}
FR=1
pO: *_u8(a,uint32(fv+FR))=uint8(L)
if L&dz==dz{goto pP
}
FS=2
pQ:ah4=0
*_u8(a,uint32(fv+FS))=uint8(ah4)
if L&dz==dz{goto pR
}
FT=fv+1
pS:FU=255
if L&FU==FU{goto pT
}
FV=1
pU:FW=FT+FV
goto pE
pF:FM=3
goto pG
pH:FN=2
goto pI
pJ:FO=bC+2
goto pK
pL:FQ=2
goto pM
pN:FR=2
goto pO
pP:FS=3
goto pQ
pR:FT=fv+2
goto pS
pT:FV=2
goto pU
pB:N=int32(int64(op<<(uint(oo)%32))|int64(rY>>(uint(0-oq)%32)))
i7=int32(uint32(N)>>24)
*_u8(a,uint32(bS))=uint8(i7)
if N&(-16843010-N)&-2139062144!=0{goto pV
}
*_u8(a,uint32(bS)+3)=uint8(N)
aii=int32(uint32(N)>>8)
*_u8(a,uint32(bS)+2)=uint8(aii)
aij=int32(uint32(N)>>16)
*_u8(a,uint32(bS)+1)=uint8(aij)
Ga=bS+4
pW:Gb=Ga
Gc=oq+32
Gd=rY
goto pC
pV:aia=0
*_u8(a,uint32(bS)+1)=uint8(aia)
aib=base.B2i32(i7==255)
if i7==255{goto pX
}
F0=2
pY:aic=0
*_u8(a,uint32(bS+F0))=uint8(aic)
if i7==255{goto pZ
}
F1=1
p0:aid=int32(uint32(N)>>16)
*_u8(a,uint32(bS+F1))=uint8(aid)
if i7==255{goto p1
}
F2=bS+1
p2:F3=16711680
if N&F3==F3{goto p3
}
F4=1
p4:fw=F2+F4
aie=0
*_u8(a,uint32(fw)+1)=uint8(aie)
aif=int32(uint32(N)>>8)
*_u8(a,uint32(fw))=uint8(aif)
dA=65280
aig=base.B2i32(N&dA==dA)
if N&dA==dA{goto p5
}
F5=1
p6: *_u8(a,uint32(fw+F5))=uint8(N)
if N&dA==dA{goto p7
}
F6=2
p8:aih=0
*_u8(a,uint32(fw+F6))=uint8(aih)
if N&dA==dA{goto p9
}
F7=fw+1
qa:F8=255
if N&F8==F8{goto qb
}
F9=1
qc:Ga=F7+F9
goto pW
pX:F0=3
goto pY
pZ:F1=2
goto p0
p1:F2=bS+2
goto p2
p3:F4=2
goto p4
p5:F5=2
goto p6
p7:F6=3
goto p8
p9:F7=fw+2
goto qa
qb:F9=2
goto qc
cf:rZ=or>>31
jb=int32(*_u8(a,uint32(or^rZ-rZ)+uint32(_consts[2])))
if e<jb{goto qd
}
qe:if uint32(ja)<256{goto qf
}
Gg=ja-256
Gh= *_i32(a,uint32(b)+960)
Gi=int32(*_i8(a,uint32(b)+1264))
os=i8-Gi
if os<0{goto qg
}
bT=bD
r0=Gg
ot=os
ou=int32(int64(Gh)|int64(i9<<(uint(Gi)%32)))
ag:Gu= -1
Gv=r0+jb
aix= *_i32(a,uint32(b+Gv<<2))
r1=int32(int64((or+rZ)&int32(int64(Gu<<(uint(jb)%32))^int64(Gu)))|int64(aix<<(uint(jb)%32)))
aiy=int32(*_i8(a,uint32(Gv+b)+1024))
Gw=aiy+jb
ov=ot-Gw
if ov<0{goto qh
}
GI=bT
GJ=ov
GK=int32(int64(ou<<(uint(Gw)%32))|int64(r1))
qi:bE=GI
je=GJ
jf=GK
jg=0
goto cg
qd:Ge= *_i32(a,uint32(c)+32)
Gf= *_i32(a,uint32(Ge))
*_i32(a,uint32(Gf)+20)=6
aik= *_i32(a,uint32(Gf))
m.T0[aik].(func(*base.Module,int32))(m,Ge)
a=m.M
ail=m.ExcPending
if ail!=0{goto a
}
goto qe
qf:bT=bD
r0=ja
ot=i8
ou=i9
goto ag
qg:O=int32(int64(i9<<(uint(i8)%32))|int64(int32(uint32(Gh)>>(uint(0-os)%32))))
jc=int32(uint32(O)>>24)
*_u8(a,uint32(bD))=uint8(jc)
if O&(-16843010-O)&-2139062144!=0{goto qj
}
*_u8(a,uint32(bD)+3)=uint8(O)
aiu=int32(uint32(O)>>8)
*_u8(a,uint32(bD)+2)=uint8(aiu)
aiv=int32(uint32(O)>>16)
*_u8(a,uint32(bD)+1)=uint8(aiv)
Gt=bD+4
qk:aiw= *_i32(a,uint32(b)+960)
bT=Gt
r0=Gg
ot=os+32
ou=aiw
goto ag
qj:aim=0
*_u8(a,uint32(bD)+1)=uint8(aim)
ain=base.B2i32(jc==255)
if jc==255{goto ql
}
Gj=2
qm:aio=0
*_u8(a,uint32(bD+Gj))=uint8(aio)
if jc==255{goto qn
}
Gk=1
qo:aip=int32(uint32(O)>>16)
*_u8(a,uint32(bD+Gk))=uint8(aip)
if jc==255{goto qp
}
Gl=bD+1
qq:Gm=16711680
if O&Gm==Gm{goto qr
}
Gn=1
qs:fx=Gl+Gn
aiq=0
*_u8(a,uint32(fx)+1)=uint8(aiq)
air=int32(uint32(O)>>8)
*_u8(a,uint32(fx))=uint8(air)
dB=65280
ais=base.B2i32(O&dB==dB)
if O&dB==dB{goto qt
}
Go=1
qu: *_u8(a,uint32(fx+Go))=uint8(O)
if O&dB==dB{goto qv
}
Gp=2
qw:ait=0
*_u8(a,uint32(fx+Gp))=uint8(ait)
if O&dB==dB{goto qx
}
Gq=fx+1
qy:Gr=255
if O&Gr==Gr{goto qz
}
Gs=1
qA:Gt=Gq+Gs
goto qk
ql:Gj=3
goto qm
qn:Gk=2
goto qo
qp:Gl=bD+2
goto qq
qr:Gn=2
goto qs
qt:Go=2
goto qu
qv:Gp=3
goto qw
qx:Gq=fx+2
goto qy
qz:Gs=2
goto qA
qh:P=int32(int64(ou<<(uint(ot)%32))|int64(r1>>(uint(0-ov)%32)))
jd=int32(uint32(P)>>24)
*_u8(a,uint32(bT))=uint8(jd)
if P&(-16843010-P)&-2139062144!=0{goto qB
}
*_u8(a,uint32(bT)+3)=uint8(P)
aiH=int32(uint32(P)>>8)
*_u8(a,uint32(bT)+2)=uint8(aiH)
aiI=int32(uint32(P)>>16)
*_u8(a,uint32(bT)+1)=uint8(aiI)
GH=bT+4
qC:GI=GH
GJ=ov+32
GK=r1
goto qi
qB:aiz=0
*_u8(a,uint32(bT)+1)=uint8(aiz)
aiA=base.B2i32(jd==255)
if jd==255{goto qD
}
Gx=2
qE:aiB=0
*_u8(a,uint32(bT+Gx))=uint8(aiB)
if jd==255{goto qF
}
Gy=1
qG:aiC=int32(uint32(P)>>16)
*_u8(a,uint32(bT+Gy))=uint8(aiC)
if jd==255{goto qH
}
Gz=bT+1
qI:GA=16711680
if P&GA==GA{goto qJ
}
GB=1
qK:fy=Gz+GB
aiD=0
*_u8(a,uint32(fy)+1)=uint8(aiD)
aiE=int32(uint32(P)>>8)
*_u8(a,uint32(fy))=uint8(aiE)
dC=65280
aiF=base.B2i32(P&dC==dC)
if P&dC==dC{goto qL
}
GC=1
qM: *_u8(a,uint32(fy+GC))=uint8(P)
if P&dC==dC{goto qN
}
GD=2
qO:aiG=0
*_u8(a,uint32(fy+GD))=uint8(aiG)
if P&dC==dC{goto qP
}
GE=fy+1
qQ:GF=255
if P&GF==GF{goto qR
}
GG=1
qS:GH=GE+GG
goto qC
qD:Gx=3
goto qE
qF:Gy=2
goto qG
qH:Gz=bT+2
goto qI
qJ:GB=2
goto qK
qL:GC=2
goto qM
qN:GD=3
goto qO
qP:GE=fy+2
goto qQ
qR:GG=2
goto qS
ch:r2=ow>>31
jh=int32(*_u8(a,uint32(ow^r2-r2)+uint32(_consts[2])))
if e<jh{goto qT
}
qU:if uint32(jg)<256{goto qV
}
GN=jg-256
GO= *_i32(a,uint32(b)+960)
GP=int32(*_i8(a,uint32(b)+1264))
ox=je-GP
if ox<0{goto qW
}
bU=bE
r3=GN
oy=ox
oz=int32(int64(GO)|int64(jf<<(uint(GP)%32)))
ah:G2= -1
G3=r3+jh
aiW= *_i32(a,uint32(b+G3<<2))
r4=int32(int64((ow+r2)&int32(int64(G2<<(uint(jh)%32))^int64(G2)))|int64(aiW<<(uint(jh)%32)))
aiX=int32(*_i8(a,uint32(G3+b)+1024))
G5=aiX+jh
oA=oy-G5
if oA<0{goto qX
}
Hh=bU
Hi=oA
Hj=int32(int64(oz<<(uint(G5)%32))|int64(r4))
qY:bF=Hh
jk=Hi
jl=Hj
jm=0
goto ci
qT:GL= *_i32(a,uint32(c)+32)
GM= *_i32(a,uint32(GL))
*_i32(a,uint32(GM)+20)=6
aiJ= *_i32(a,uint32(GM))
m.T0[aiJ].(func(*base.Module,int32))(m,GL)
a=m.M
aiK=m.ExcPending
if aiK!=0{goto a
}
goto qU
qV:bU=bE
r3=jg
oy=je
oz=jf
goto ah
qW:Q=int32(int64(jf<<(uint(je)%32))|int64(int32(uint32(GO)>>(uint(0-ox)%32))))
ji=int32(uint32(Q)>>24)
*_u8(a,uint32(bE))=uint8(ji)
if Q&(-16843010-Q)&-2139062144!=0{goto qZ
}
*_u8(a,uint32(bE)+3)=uint8(Q)
aiT=int32(uint32(Q)>>8)
*_u8(a,uint32(bE)+2)=uint8(aiT)
aiU=int32(uint32(Q)>>16)
*_u8(a,uint32(bE)+1)=uint8(aiU)
G1=bE+4
q0:aiV= *_i32(a,uint32(b)+960)
bU=G1
r3=GN
oy=ox+32
oz=aiV
goto ah
qZ:aiL=0
*_u8(a,uint32(bE)+1)=uint8(aiL)
aiM=base.B2i32(ji==255)
if ji==255{goto q1
}
GQ=2
q2:aiN=0
*_u8(a,uint32(bE+GQ))=uint8(aiN)
if ji==255{goto q3
}
GR=1
q4:aiO=int32(uint32(Q)>>16)
*_u8(a,uint32(bE+GR))=uint8(aiO)
if ji==255{goto q5
}
GS=bE+1
q6:GT=16711680
if Q&GT==GT{goto q7
}
GU=1
q8:fz=GS+GU
aiP=0
*_u8(a,uint32(fz)+1)=uint8(aiP)
aiQ=int32(uint32(Q)>>8)
*_u8(a,uint32(fz))=uint8(aiQ)
dD=65280
aiR=base.B2i32(Q&dD==dD)
if Q&dD==dD{goto q9
}
GV=1
ra: *_u8(a,uint32(fz+GV))=uint8(Q)
if Q&dD==dD{goto rb
}
GW=2
rc:aiS=0
*_u8(a,uint32(fz+GW))=uint8(aiS)
if Q&dD==dD{goto rd
}
GX=fz+1
re:GY=255
if Q&GY==GY{goto rf
}
GZ=1
rg:G1=GX+GZ
goto q0
q1:GQ=3
goto q2
q3:GR=2
goto q4
q5:GS=bE+2
goto q6
q7:GU=2
goto q8
q9:GV=2
goto ra
rb:GW=3
goto rc
rd:GX=fz+2
goto re
rf:GZ=2
goto rg
qX:R=int32(int64(oz<<(uint(oy)%32))|int64(r4>>(uint(0-oA)%32)))
jj=int32(uint32(R)>>24)
*_u8(a,uint32(bU))=uint8(jj)
if R&(-16843010-R)&-2139062144!=0{goto rh
}
*_u8(a,uint32(bU)+3)=uint8(R)
ai6=int32(uint32(R)>>8)
*_u8(a,uint32(bU)+2)=uint8(ai6)
ai7=int32(uint32(R)>>16)
*_u8(a,uint32(bU)+1)=uint8(ai7)
Hg=bU+4
ri:Hh=Hg
Hi=oA+32
Hj=r4
goto qY
rh:aiY=0
*_u8(a,uint32(bU)+1)=uint8(aiY)
aiZ=base.B2i32(jj==255)
if jj==255{goto rj
}
G6=2
rk:ai0=0
*_u8(a,uint32(bU+G6))=uint8(ai0)
if jj==255{goto rl
}
G7=1
rm:ai1=int32(uint32(R)>>16)
*_u8(a,uint32(bU+G7))=uint8(ai1)
if jj==255{goto rn
}
G8=bU+1
ro:G9=16711680
if R&G9==G9{goto rp
}
Ha=1
rq:fA=G8+Ha
ai2=0
*_u8(a,uint32(fA)+1)=uint8(ai2)
ai3=int32(uint32(R)>>8)
*_u8(a,uint32(fA))=uint8(ai3)
dE=65280
ai4=base.B2i32(R&dE==dE)
if R&dE==dE{goto rr
}
Hb=1
rs: *_u8(a,uint32(fA+Hb))=uint8(R)
if R&dE==dE{goto rt
}
Hc=2
ru:ai5=0
*_u8(a,uint32(fA+Hc))=uint8(ai5)
if R&dE==dE{goto rv
}
Hd=fA+1
rw:He=255
if R&He==He{goto rx
}
Hf=1
ry:Hg=Hd+Hf
goto ri
rj:G6=3
goto rk
rl:G7=2
goto rm
rn:G8=bU+2
goto ro
rp:Ha=2
goto rq
rr:Hb=2
goto rs
rt:Hc=3
goto ru
rv:Hd=fA+2
goto rw
rx:Hf=2
goto ry
cj:r5=oB>>31
jn=int32(*_u8(a,uint32(oB^r5-r5)+uint32(_consts[2])))
if e<jn{goto rz
}
rA:if uint32(jm)<256{goto rB
}
Hm=jm-256
Hn= *_i32(a,uint32(b)+960)
Ho=int32(*_i8(a,uint32(b)+1264))
oC=jk-Ho
if oC<0{goto rC
}
bV=bF
r6=Hm
oD=oC
oE=int32(int64(Hn)|int64(jl<<(uint(Ho)%32)))
ai:HA= -1
HB=r6+jn
ajl= *_i32(a,uint32(b+HB<<2))
r7=int32(int64((oB+r5)&int32(int64(HA<<(uint(jn)%32))^int64(HA)))|int64(ajl<<(uint(jn)%32)))
ajm=int32(*_i8(a,uint32(HB+b)+1024))
HC=ajm+jn
oF=oD-HC
if oF<0{goto rD
}
HO=bV
HP=oF
HQ=int32(int64(oE<<(uint(HC)%32))|int64(r7))
rE:bG=HO
jq=HP
jr=HQ
js=0
goto ck
rz:Hk= *_i32(a,uint32(c)+32)
Hl= *_i32(a,uint32(Hk))
*_i32(a,uint32(Hl)+20)=6
ai8= *_i32(a,uint32(Hl))
m.T0[ai8].(func(*base.Module,int32))(m,Hk)
a=m.M
ai9=m.ExcPending
if ai9!=0{goto a
}
goto rA
rB:bV=bF
r6=jm
oD=jk
oE=jl
goto ai
rC:S=int32(int64(jl<<(uint(jk)%32))|int64(int32(uint32(Hn)>>(uint(0-oC)%32))))
jo=int32(uint32(S)>>24)
*_u8(a,uint32(bF))=uint8(jo)
if S&(-16843010-S)&-2139062144!=0{goto rF
}
*_u8(a,uint32(bF)+3)=uint8(S)
aji=int32(uint32(S)>>8)
*_u8(a,uint32(bF)+2)=uint8(aji)
ajj=int32(uint32(S)>>16)
*_u8(a,uint32(bF)+1)=uint8(ajj)
Hz=bF+4
rG:ajk= *_i32(a,uint32(b)+960)
bV=Hz
r6=Hm
oD=oC+32
oE=ajk
goto ai
rF:aja=0
*_u8(a,uint32(bF)+1)=uint8(aja)
ajb=base.B2i32(jo==255)
if jo==255{goto rH
}
Hp=2
rI:ajc=0
*_u8(a,uint32(bF+Hp))=uint8(ajc)
if jo==255{goto rJ
}
Hq=1
rK:ajd=int32(uint32(S)>>16)
*_u8(a,uint32(bF+Hq))=uint8(ajd)
if jo==255{goto rL
}
Hr=bF+1
rM:Hs=16711680
if S&Hs==Hs{goto rN
}
Ht=1
rO:fB=Hr+Ht
aje=0
*_u8(a,uint32(fB)+1)=uint8(aje)
ajf=int32(uint32(S)>>8)
*_u8(a,uint32(fB))=uint8(ajf)
dF=65280
ajg=base.B2i32(S&dF==dF)
if S&dF==dF{goto rP
}
Hu=1
rQ: *_u8(a,uint32(fB+Hu))=uint8(S)
if S&dF==dF{goto rR
}
Hv=2
rS:ajh=0
*_u8(a,uint32(fB+Hv))=uint8(ajh)
if S&dF==dF{goto rT
}
Hw=fB+1
rU:Hx=255
if S&Hx==Hx{goto rV
}
Hy=1
rW:Hz=Hw+Hy
goto rG
rH:Hp=3
goto rI
rJ:Hq=2
goto rK
rL:Hr=bF+2
goto rM
rN:Ht=2
goto rO
rP:Hu=2
goto rQ
rR:Hv=3
goto rS
rT:Hw=fB+2
goto rU
rV:Hy=2
goto rW
rD:T=int32(int64(oE<<(uint(oD)%32))|int64(r7>>(uint(0-oF)%32)))
jp=int32(uint32(T)>>24)
*_u8(a,uint32(bV))=uint8(jp)
if T&(-16843010-T)&-2139062144!=0{goto rX
}
*_u8(a,uint32(bV)+3)=uint8(T)
ajv=int32(uint32(T)>>8)
*_u8(a,uint32(bV)+2)=uint8(ajv)
ajw=int32(uint32(T)>>16)
*_u8(a,uint32(bV)+1)=uint8(ajw)
HN=bV+4
rY:HO=HN
HP=oF+32
HQ=r7
goto rE
rX:ajn=0
*_u8(a,uint32(bV)+1)=uint8(ajn)
ajo=base.B2i32(jp==255)
if jp==255{goto rZ
}
HD=2
r0:ajp=0
*_u8(a,uint32(bV+HD))=uint8(ajp)
if jp==255{goto r1
}
HE=1
r2:ajq=int32(uint32(T)>>16)
*_u8(a,uint32(bV+HE))=uint8(ajq)
if jp==255{goto r3
}
HF=bV+1
r4:HG=16711680
if T&HG==HG{goto r5
}
HH=1
r6:fC=HF+HH
ajr=0
*_u8(a,uint32(fC)+1)=uint8(ajr)
ajs=int32(uint32(T)>>8)
*_u8(a,uint32(fC))=uint8(ajs)
dG=65280
ajt=base.B2i32(T&dG==dG)
if T&dG==dG{goto r7
}
HI=1
r8: *_u8(a,uint32(fC+HI))=uint8(T)
if T&dG==dG{goto r9
}
HJ=2
sa:aju=0
*_u8(a,uint32(fC+HJ))=uint8(aju)
if T&dG==dG{goto sb
}
HK=fC+1
sc:HL=255
if T&HL==HL{goto sd
}
HM=1
se:HN=HK+HM
goto rY
rZ:HD=3
goto r0
r1:HE=2
goto r2
r3:HF=bV+2
goto r4
r5:HH=2
goto r6
r7:HI=2
goto r8
r9:HJ=3
goto sa
sb:HK=fC+2
goto sc
sd:HM=2
goto se
cl:r8=oG>>31
jt=int32(*_u8(a,uint32(oG^r8-r8)+uint32(_consts[2])))
if e<jt{goto sf
}
sg:if uint32(js)<256{goto sh
}
HT=js-256
HU= *_i32(a,uint32(b)+960)
HV=int32(*_i8(a,uint32(b)+1264))
oH=jq-HV
if oH<0{goto si
}
bW=bG
r9=HT
oI=oH
oJ=int32(int64(HU)|int64(jr<<(uint(HV)%32)))
aj:H7= -1
H8=r9+jt
ajK= *_i32(a,uint32(b+H8<<2))
sa=int32(int64((oG+r8)&int32(int64(H7<<(uint(jt)%32))^int64(H7)))|int64(ajK<<(uint(jt)%32)))
ajL=int32(*_i8(a,uint32(H8+b)+1024))
H9=ajL+jt
oK=oI-H9
if oK<0{goto sj
}
Il=bW
Im=oK
In=int32(int64(oJ<<(uint(H9)%32))|int64(sa))
sk:bH=Il
jw=Im
jx=In
jy=0
goto cm
sf:HR= *_i32(a,uint32(c)+32)
HS= *_i32(a,uint32(HR))
*_i32(a,uint32(HS)+20)=6
ajx= *_i32(a,uint32(HS))
m.T0[ajx].(func(*base.Module,int32))(m,HR)
a=m.M
ajy=m.ExcPending
if ajy!=0{goto a
}
goto sg
sh:bW=bG
r9=js
oI=jq
oJ=jr
goto aj
si:U=int32(int64(jr<<(uint(jq)%32))|int64(int32(uint32(HU)>>(uint(0-oH)%32))))
ju=int32(uint32(U)>>24)
*_u8(a,uint32(bG))=uint8(ju)
if U&(-16843010-U)&-2139062144!=0{goto sl
}
*_u8(a,uint32(bG)+3)=uint8(U)
ajH=int32(uint32(U)>>8)
*_u8(a,uint32(bG)+2)=uint8(ajH)
ajI=int32(uint32(U)>>16)
*_u8(a,uint32(bG)+1)=uint8(ajI)
H6=bG+4
sm:ajJ= *_i32(a,uint32(b)+960)
bW=H6
r9=HT
oI=oH+32
oJ=ajJ
goto aj
sl:ajz=0
*_u8(a,uint32(bG)+1)=uint8(ajz)
ajA=base.B2i32(ju==255)
if ju==255{goto sn
}
HW=2
so:ajB=0
*_u8(a,uint32(bG+HW))=uint8(ajB)
if ju==255{goto sp
}
HX=1
sq:ajC=int32(uint32(U)>>16)
*_u8(a,uint32(bG+HX))=uint8(ajC)
if ju==255{goto sr
}
HY=bG+1
ss:HZ=16711680
if U&HZ==HZ{goto st
}
H0=1
su:fD=HY+H0
ajD=0
*_u8(a,uint32(fD)+1)=uint8(ajD)
ajE=int32(uint32(U)>>8)
*_u8(a,uint32(fD))=uint8(ajE)
dH=65280
ajF=base.B2i32(U&dH==dH)
if U&dH==dH{goto sv
}
H1=1
sw: *_u8(a,uint32(fD+H1))=uint8(U)
if U&dH==dH{goto sx
}
H2=2
sy:ajG=0
*_u8(a,uint32(fD+H2))=uint8(ajG)
if U&dH==dH{goto sz
}
H3=fD+1
sA:H4=255
if U&H4==H4{goto sB
}
H5=1
sC:H6=H3+H5
goto sm
sn:HW=3
goto so
sp:HX=2
goto sq
sr:HY=bG+2
goto ss
st:H0=2
goto su
sv:H1=2
goto sw
sx:H2=3
goto sy
sz:H3=fD+2
goto sA
sB:H5=2
goto sC
sj:V=int32(int64(oJ<<(uint(oI)%32))|int64(sa>>(uint(0-oK)%32)))
jv=int32(uint32(V)>>24)
*_u8(a,uint32(bW))=uint8(jv)
if V&(-16843010-V)&-2139062144!=0{goto sD
}
*_u8(a,uint32(bW)+3)=uint8(V)
ajU=int32(uint32(V)>>8)
*_u8(a,uint32(bW)+2)=uint8(ajU)
ajV=int32(uint32(V)>>16)
*_u8(a,uint32(bW)+1)=uint8(ajV)
Ik=bW+4
sE:Il=Ik
Im=oK+32
In=sa
goto sk
sD:ajM=0
*_u8(a,uint32(bW)+1)=uint8(ajM)
ajN=base.B2i32(jv==255)
if jv==255{goto sF
}
Ia=2
sG:ajO=0
*_u8(a,uint32(bW+Ia))=uint8(ajO)
if jv==255{goto sH
}
Ib=1
sI:ajP=int32(uint32(V)>>16)
*_u8(a,uint32(bW+Ib))=uint8(ajP)
if jv==255{goto sJ
}
Ic=bW+1
sK:Id=16711680
if V&Id==Id{goto sL
}
Ie=1
sM:fE=Ic+Ie
ajQ=0
*_u8(a,uint32(fE)+1)=uint8(ajQ)
ajR=int32(uint32(V)>>8)
*_u8(a,uint32(fE))=uint8(ajR)
dI=65280
ajS=base.B2i32(V&dI==dI)
if V&dI==dI{goto sN
}
If=1
sO: *_u8(a,uint32(fE+If))=uint8(V)
if V&dI==dI{goto sP
}
Ig=2
sQ:ajT=0
*_u8(a,uint32(fE+Ig))=uint8(ajT)
if V&dI==dI{goto sR
}
Ih=fE+1
sS:Ii=255
if V&Ii==Ii{goto sT
}
Ij=1
sU:Ik=Ih+Ij
goto sE
sF:Ia=3
goto sG
sH:Ib=2
goto sI
sJ:Ic=bW+2
goto sK
sL:Ie=2
goto sM
sN:If=2
goto sO
sP:Ig=3
goto sQ
sR:Ih=fE+2
goto sS
sT:Ij=2
goto sU
cn:sb=oL>>31
jz=int32(*_u8(a,uint32(oL^sb-sb)+uint32(_consts[2])))
if e<jz{goto sV
}
sW:if uint32(jy)<256{goto sX
}
Iq=jy-256
Ir= *_i32(a,uint32(b)+960)
Is=int32(*_i8(a,uint32(b)+1264))
oM=jw-Is
if oM<0{goto sY
}
bX=bH
sc=Iq
oN=oM
oO=int32(int64(Ir)|int64(jx<<(uint(Is)%32)))
ak:IE= -1
IF=sc+jz
aj9= *_i32(a,uint32(b+IF<<2))
sd=int32(int64((oL+sb)&int32(int64(IE<<(uint(jz)%32))^int64(IE)))|int64(aj9<<(uint(jz)%32)))
aka=int32(*_i8(a,uint32(IF+b)+1024))
IG=aka+jz
oP=oN-IG
if oP<0{goto sZ
}
IS=bX
IT=oP
IU=int32(int64(oO<<(uint(IG)%32))|int64(sd))
s0:bI=IS
jC=IT
jD=IU
jE=0
goto co
sV:Io= *_i32(a,uint32(c)+32)
Ip= *_i32(a,uint32(Io))
*_i32(a,uint32(Ip)+20)=6
ajW= *_i32(a,uint32(Ip))
m.T0[ajW].(func(*base.Module,int32))(m,Io)
a=m.M
ajX=m.ExcPending
if ajX!=0{goto a
}
goto sW
sX:bX=bH
sc=jy
oN=jw
oO=jx
goto ak
sY:W=int32(int64(jx<<(uint(jw)%32))|int64(int32(uint32(Ir)>>(uint(0-oM)%32))))
jA=int32(uint32(W)>>24)
*_u8(a,uint32(bH))=uint8(jA)
if W&(-16843010-W)&-2139062144!=0{goto s1
}
*_u8(a,uint32(bH)+3)=uint8(W)
aj6=int32(uint32(W)>>8)
*_u8(a,uint32(bH)+2)=uint8(aj6)
aj7=int32(uint32(W)>>16)
*_u8(a,uint32(bH)+1)=uint8(aj7)
ID=bH+4
s2:aj8= *_i32(a,uint32(b)+960)
bX=ID
sc=Iq
oN=oM+32
oO=aj8
goto ak
s1:ajY=0
*_u8(a,uint32(bH)+1)=uint8(ajY)
ajZ=base.B2i32(jA==255)
if jA==255{goto s3
}
It=2
s4:aj0=0
*_u8(a,uint32(bH+It))=uint8(aj0)
if jA==255{goto s5
}
Iu=1
s6:aj1=int32(uint32(W)>>16)
*_u8(a,uint32(bH+Iu))=uint8(aj1)
if jA==255{goto s7
}
Iv=bH+1
s8:Iw=16711680
if W&Iw==Iw{goto s9
}
Ix=1
ta:fF=Iv+Ix
aj2=0
*_u8(a,uint32(fF)+1)=uint8(aj2)
aj3=int32(uint32(W)>>8)
*_u8(a,uint32(fF))=uint8(aj3)
dJ=65280
aj4=base.B2i32(W&dJ==dJ)
if W&dJ==dJ{goto tb
}
Iy=1
tc: *_u8(a,uint32(fF+Iy))=uint8(W)
if W&dJ==dJ{goto td
}
Iz=2
te:aj5=0
*_u8(a,uint32(fF+Iz))=uint8(aj5)
if W&dJ==dJ{goto tf
}
IA=fF+1
tg:IB=255
if W&IB==IB{goto th
}
IC=1
ti:ID=IA+IC
goto s2
s3:It=3
goto s4
s5:Iu=2
goto s6
s7:Iv=bH+2
goto s8
s9:Ix=2
goto ta
tb:Iy=2
goto tc
td:Iz=3
goto te
tf:IA=fF+2
goto tg
th:IC=2
goto ti
sZ:X=int32(int64(oO<<(uint(oN)%32))|int64(sd>>(uint(0-oP)%32)))
jB=int32(uint32(X)>>24)
*_u8(a,uint32(bX))=uint8(jB)
if X&(-16843010-X)&-2139062144!=0{goto tj
}
*_u8(a,uint32(bX)+3)=uint8(X)
akj=int32(uint32(X)>>8)
*_u8(a,uint32(bX)+2)=uint8(akj)
akk=int32(uint32(X)>>16)
*_u8(a,uint32(bX)+1)=uint8(akk)
IR=bX+4
tk:IS=IR
IT=oP+32
IU=sd
goto s0
tj:akb=0
*_u8(a,uint32(bX)+1)=uint8(akb)
akc=base.B2i32(jB==255)
if jB==255{goto tl
}
IH=2
tm:akd=0
*_u8(a,uint32(bX+IH))=uint8(akd)
if jB==255{goto tn
}
II=1
to:ake=int32(uint32(X)>>16)
*_u8(a,uint32(bX+II))=uint8(ake)
if jB==255{goto tp
}
IJ=bX+1
tq:IK=16711680
if X&IK==IK{goto tr
}
IL=1
ts:fG=IJ+IL
akf=0
*_u8(a,uint32(fG)+1)=uint8(akf)
akg=int32(uint32(X)>>8)
*_u8(a,uint32(fG))=uint8(akg)
dK=65280
akh=base.B2i32(X&dK==dK)
if X&dK==dK{goto tt
}
IM=1
tu: *_u8(a,uint32(fG+IM))=uint8(X)
if X&dK==dK{goto tv
}
IN=2
tw:aki=0
*_u8(a,uint32(fG+IN))=uint8(aki)
if X&dK==dK{goto tx
}
IO=fG+1
ty:IP=255
if X&IP==IP{goto tz
}
IQ=1
tA:IR=IO+IQ
goto tk
tl:IH=3
goto tm
tn:II=2
goto to
tp:IJ=bX+2
goto tq
tr:IL=2
goto ts
tt:IM=2
goto tu
tv:IN=3
goto tw
tx:IO=fG+2
goto ty
tz:IQ=2
goto tA
cp:se=oQ>>31
jF=int32(*_u8(a,uint32(oQ^se-se)+uint32(_consts[2])))
if e<jF{goto tB
}
tC:if uint32(jE)<256{goto tD
}
IX=jE-256
IY= *_i32(a,uint32(b)+960)
IZ=int32(*_i8(a,uint32(b)+1264))
oR=jC-IZ
if oR<0{goto tE
}
bY=bI
sf=IX
oS=oR
oT=int32(int64(IY)|int64(jD<<(uint(IZ)%32)))
al:Jb= -1
Jc=sf+jF
aky= *_i32(a,uint32(b+Jc<<2))
sg=int32(int64((oQ+se)&int32(int64(Jb<<(uint(jF)%32))^int64(Jb)))|int64(aky<<(uint(jF)%32)))
akz=int32(*_i8(a,uint32(Jc+b)+1024))
Jd=akz+jF
oU=oS-Jd
if oU<0{goto tF
}
Jp=bY
Jq=oU
Jr=int32(int64(oT<<(uint(Jd)%32))|int64(sg))
tG:bJ=Jp
jI=Jq
jJ=Jr
jK=0
goto cq
tB:IV= *_i32(a,uint32(c)+32)
IW= *_i32(a,uint32(IV))
*_i32(a,uint32(IW)+20)=6
akl= *_i32(a,uint32(IW))
m.T0[akl].(func(*base.Module,int32))(m,IV)
a=m.M
akm=m.ExcPending
if akm!=0{goto a
}
goto tC
tD:bY=bI
sf=jE
oS=jC
oT=jD
goto al
tE:Y=int32(int64(jD<<(uint(jC)%32))|int64(int32(uint32(IY)>>(uint(0-oR)%32))))
jG=int32(uint32(Y)>>24)
*_u8(a,uint32(bI))=uint8(jG)
if Y&(-16843010-Y)&-2139062144!=0{goto tH
}
*_u8(a,uint32(bI)+3)=uint8(Y)
akv=int32(uint32(Y)>>8)
*_u8(a,uint32(bI)+2)=uint8(akv)
akw=int32(uint32(Y)>>16)
*_u8(a,uint32(bI)+1)=uint8(akw)
Ja=bI+4
tI:akx= *_i32(a,uint32(b)+960)
bY=Ja
sf=IX
oS=oR+32
oT=akx
goto al
tH:akn=0
*_u8(a,uint32(bI)+1)=uint8(akn)
ako=base.B2i32(jG==255)
if jG==255{goto tJ
}
I0=2
tK:akp=0
*_u8(a,uint32(bI+I0))=uint8(akp)
if jG==255{goto tL
}
I1=1
tM:akq=int32(uint32(Y)>>16)
*_u8(a,uint32(bI+I1))=uint8(akq)
if jG==255{goto tN
}
I2=bI+1
tO:I3=16711680
if Y&I3==I3{goto tP
}
I4=1
tQ:fH=I2+I4
akr=0
*_u8(a,uint32(fH)+1)=uint8(akr)
aks=int32(uint32(Y)>>8)
*_u8(a,uint32(fH))=uint8(aks)
dL=65280
akt=base.B2i32(Y&dL==dL)
if Y&dL==dL{goto tR
}
I5=1
tS: *_u8(a,uint32(fH+I5))=uint8(Y)
if Y&dL==dL{goto tT
}
I6=2
tU:aku=0
*_u8(a,uint32(fH+I6))=uint8(aku)
if Y&dL==dL{goto tV
}
I7=fH+1
tW:I8=255
if Y&I8==I8{goto tX
}
I9=1
tY:Ja=I7+I9
goto tI
tJ:I0=3
goto tK
tL:I1=2
goto tM
tN:I2=bI+2
goto tO
tP:I4=2
goto tQ
tR:I5=2
goto tS
tT:I6=3
goto tU
tV:I7=fH+2
goto tW
tX:I9=2
goto tY
tF:Z=int32(int64(oT<<(uint(oS)%32))|int64(sg>>(uint(0-oU)%32)))
jH=int32(uint32(Z)>>24)
*_u8(a,uint32(bY))=uint8(jH)
if Z&(-16843010-Z)&-2139062144!=0{goto tZ
}
*_u8(a,uint32(bY)+3)=uint8(Z)
akI=int32(uint32(Z)>>8)
*_u8(a,uint32(bY)+2)=uint8(akI)
akJ=int32(uint32(Z)>>16)
*_u8(a,uint32(bY)+1)=uint8(akJ)
Jo=bY+4
t0:Jp=Jo
Jq=oU+32
Jr=sg
goto tG
tZ:akA=0
*_u8(a,uint32(bY)+1)=uint8(akA)
akB=base.B2i32(jH==255)
if jH==255{goto t1
}
Je=2
t2:akC=0
*_u8(a,uint32(bY+Je))=uint8(akC)
if jH==255{goto t3
}
Jf=1
t4:akD=int32(uint32(Z)>>16)
*_u8(a,uint32(bY+Jf))=uint8(akD)
if jH==255{goto t5
}
Jg=bY+1
t6:Jh=16711680
if Z&Jh==Jh{goto t7
}
Ji=1
t8:fI=Jg+Ji
akE=0
*_u8(a,uint32(fI)+1)=uint8(akE)
akF=int32(uint32(Z)>>8)
*_u8(a,uint32(fI))=uint8(akF)
dM=65280
akG=base.B2i32(Z&dM==dM)
if Z&dM==dM{goto t9
}
Jj=1
ua: *_u8(a,uint32(fI+Jj))=uint8(Z)
if Z&dM==dM{goto ub
}
Jk=2
uc:akH=0
*_u8(a,uint32(fI+Jk))=uint8(akH)
if Z&dM==dM{goto ud
}
Jl=fI+1
ue:Jm=255
if Z&Jm==Jm{goto uf
}
Jn=1
ug:Jo=Jl+Jn
goto t0
t1:Je=3
goto t2
t3:Jf=2
goto t4
t5:Jg=bY+2
goto t6
t7:Ji=2
goto t8
t9:Jj=2
goto ua
ub:Jk=3
goto uc
ud:Jl=fI+2
goto ue
uf:Jn=2
goto ug
cr:sh=oV>>31
jL=int32(*_u8(a,uint32(oV^sh-sh)+uint32(_consts[2])))
if e<jL{goto uh
}
ui:if uint32(jK)<256{goto uj
}
Ju=jK-256
Jv= *_i32(a,uint32(b)+960)
Jw=int32(*_i8(a,uint32(b)+1264))
oW=jI-Jw
if oW<0{goto uk
}
bZ=bJ
si=Ju
oX=oW
oY=int32(int64(Jv)|int64(jJ<<(uint(Jw)%32)))
am:JI= -1
JJ=si+jL
akX= *_i32(a,uint32(b+JJ<<2))
sj=int32(int64((oV+sh)&int32(int64(JI<<(uint(jL)%32))^int64(JI)))|int64(akX<<(uint(jL)%32)))
akY=int32(*_i8(a,uint32(JJ+b)+1024))
JK=akY+jL
oZ=oX-JK
if oZ<0{goto ul
}
JW=bZ
JX=oZ
JY=int32(int64(oY<<(uint(JK)%32))|int64(sj))
um:bK=JW
jO=JX
jP=JY
jQ=0
goto cs
uh:Js= *_i32(a,uint32(c)+32)
Jt= *_i32(a,uint32(Js))
*_i32(a,uint32(Jt)+20)=6
akK= *_i32(a,uint32(Jt))
m.T0[akK].(func(*base.Module,int32))(m,Js)
a=m.M
akL=m.ExcPending
if akL!=0{goto a
}
goto ui
uj:bZ=bJ
si=jK
oX=jI
oY=jJ
goto am
uk:aa=int32(int64(jJ<<(uint(jI)%32))|int64(int32(uint32(Jv)>>(uint(0-oW)%32))))
jM=int32(uint32(aa)>>24)
*_u8(a,uint32(bJ))=uint8(jM)
if aa&(-16843010-aa)&-2139062144!=0{goto un
}
*_u8(a,uint32(bJ)+3)=uint8(aa)
akU=int32(uint32(aa)>>8)
*_u8(a,uint32(bJ)+2)=uint8(akU)
akV=int32(uint32(aa)>>16)
*_u8(a,uint32(bJ)+1)=uint8(akV)
JH=bJ+4
uo:akW= *_i32(a,uint32(b)+960)
bZ=JH
si=Ju
oX=oW+32
oY=akW
goto am
un:akM=0
*_u8(a,uint32(bJ)+1)=uint8(akM)
akN=base.B2i32(jM==255)
if jM==255{goto up
}
Jx=2
uq:akO=0
*_u8(a,uint32(bJ+Jx))=uint8(akO)
if jM==255{goto ur
}
Jy=1
us:akP=int32(uint32(aa)>>16)
*_u8(a,uint32(bJ+Jy))=uint8(akP)
if jM==255{goto ut
}
Jz=bJ+1
uu:JA=16711680
if aa&JA==JA{goto uv
}
JB=1
uw:fJ=Jz+JB
akQ=0
*_u8(a,uint32(fJ)+1)=uint8(akQ)
akR=int32(uint32(aa)>>8)
*_u8(a,uint32(fJ))=uint8(akR)
dN=65280
akS=base.B2i32(aa&dN==dN)
if aa&dN==dN{goto ux
}
JC=1
uy: *_u8(a,uint32(fJ+JC))=uint8(aa)
if aa&dN==dN{goto uz
}
JD=2
uA:akT=0
*_u8(a,uint32(fJ+JD))=uint8(akT)
if aa&dN==dN{goto uB
}
JE=fJ+1
uC:JF=255
if aa&JF==JF{goto uD
}
JG=1
uE:JH=JE+JG
goto uo
up:Jx=3
goto uq
ur:Jy=2
goto us
ut:Jz=bJ+2
goto uu
uv:JB=2
goto uw
ux:JC=2
goto uy
uz:JD=3
goto uA
uB:JE=fJ+2
goto uC
uD:JG=2
goto uE
ul:ab=int32(int64(oY<<(uint(oX)%32))|int64(sj>>(uint(0-oZ)%32)))
jN=int32(uint32(ab)>>24)
*_u8(a,uint32(bZ))=uint8(jN)
if ab&(-16843010-ab)&-2139062144!=0{goto uF
}
*_u8(a,uint32(bZ)+3)=uint8(ab)
ak7=int32(uint32(ab)>>8)
*_u8(a,uint32(bZ)+2)=uint8(ak7)
ak8=int32(uint32(ab)>>16)
*_u8(a,uint32(bZ)+1)=uint8(ak8)
JV=bZ+4
uG:JW=JV
JX=oZ+32
JY=sj
goto um
uF:akZ=0
*_u8(a,uint32(bZ)+1)=uint8(akZ)
ak0=base.B2i32(jN==255)
if jN==255{goto uH
}
JL=2
uI:ak1=0
*_u8(a,uint32(bZ+JL))=uint8(ak1)
if jN==255{goto uJ
}
JM=1
uK:ak2=int32(uint32(ab)>>16)
*_u8(a,uint32(bZ+JM))=uint8(ak2)
if jN==255{goto uL
}
JN=bZ+1
uM:JO=16711680
if ab&JO==JO{goto uN
}
JP=1
uO:fK=JN+JP
ak3=0
*_u8(a,uint32(fK)+1)=uint8(ak3)
ak4=int32(uint32(ab)>>8)
*_u8(a,uint32(fK))=uint8(ak4)
dO=65280
ak5=base.B2i32(ab&dO==dO)
if ab&dO==dO{goto uP
}
JQ=1
uQ: *_u8(a,uint32(fK+JQ))=uint8(ab)
if ab&dO==dO{goto uR
}
JR=2
uS:ak6=0
*_u8(a,uint32(fK+JR))=uint8(ak6)
if ab&dO==dO{goto uT
}
JS=fK+1
uU:JT=255
if ab&JT==JT{goto uV
}
JU=1
uW:JV=JS+JU
goto uG
uH:JL=3
goto uI
uJ:JM=2
goto uK
uL:JN=bZ+2
goto uM
uN:JP=2
goto uO
uP:JQ=2
goto uQ
uR:JR=3
goto uS
uT:JS=fK+2
goto uU
uV:JU=2
goto uW
ct:sk=o0>>31
jR=int32(*_u8(a,uint32(o0^sk-sk)+uint32(_consts[2])))
if e<jR{goto uX
}
uY:if uint32(jQ)<256{goto uZ
}
J1=jQ-256
J2= *_i32(a,uint32(b)+960)
J3=int32(*_i8(a,uint32(b)+1264))
o1=jO-J3
if o1<0{goto u0
}
b0=bK
sl=J1
o2=o1
o3=int32(int64(J2)|int64(jP<<(uint(J3)%32)))
an:Kf= -1
Kg=sl+jR
alm= *_i32(a,uint32(b+Kg<<2))
sm=int32(int64((o0+sk)&int32(int64(Kf<<(uint(jR)%32))^int64(Kf)))|int64(alm<<(uint(jR)%32)))
aln=int32(*_i8(a,uint32(Kg+b)+1024))
Kh=aln+jR
o4=o2-Kh
if o4<0{goto u1
}
Kt=b0
Ku=o4
Kv=int32(int64(o3<<(uint(Kh)%32))|int64(sm))
u2:bL=Kt
jU=Ku
jV=Kv
jW=0
goto cu
uX:JZ= *_i32(a,uint32(c)+32)
J0= *_i32(a,uint32(JZ))
*_i32(a,uint32(J0)+20)=6
ak9= *_i32(a,uint32(J0))
m.T0[ak9].(func(*base.Module,int32))(m,JZ)
a=m.M
ala=m.ExcPending
if ala!=0{goto a
}
goto uY
uZ:b0=bK
sl=jQ
o2=jO
o3=jP
goto an
u0:ac=int32(int64(jP<<(uint(jO)%32))|int64(int32(uint32(J2)>>(uint(0-o1)%32))))
jS=int32(uint32(ac)>>24)
*_u8(a,uint32(bK))=uint8(jS)
if ac&(-16843010-ac)&-2139062144!=0{goto u3
}
*_u8(a,uint32(bK)+3)=uint8(ac)
alj=int32(uint32(ac)>>8)
*_u8(a,uint32(bK)+2)=uint8(alj)
alk=int32(uint32(ac)>>16)
*_u8(a,uint32(bK)+1)=uint8(alk)
Ke=bK+4
u4:all= *_i32(a,uint32(b)+960)
b0=Ke
sl=J1
o2=o1+32
o3=all
goto an
u3:alb=0
*_u8(a,uint32(bK)+1)=uint8(alb)
alc=base.B2i32(jS==255)
if jS==255{goto u5
}
J4=2
u6:ald=0
*_u8(a,uint32(bK+J4))=uint8(ald)
if jS==255{goto u7
}
J5=1
u8:ale=int32(uint32(ac)>>16)
*_u8(a,uint32(bK+J5))=uint8(ale)
if jS==255{goto u9
}
J6=bK+1
va:J7=16711680
if ac&J7==J7{goto vb
}
J8=1
vc:fL=J6+J8
alf=0
*_u8(a,uint32(fL)+1)=uint8(alf)
alg=int32(uint32(ac)>>8)
*_u8(a,uint32(fL))=uint8(alg)
dP=65280
alh=base.B2i32(ac&dP==dP)
if ac&dP==dP{goto vd
}
J9=1
ve: *_u8(a,uint32(fL+J9))=uint8(ac)
if ac&dP==dP{goto vf
}
Ka=2
vg:ali=0
*_u8(a,uint32(fL+Ka))=uint8(ali)
if ac&dP==dP{goto vh
}
Kb=fL+1
vi:Kc=255
if ac&Kc==Kc{goto vj
}
Kd=1
vk:Ke=Kb+Kd
goto u4
u5:J4=3
goto u6
u7:J5=2
goto u8
u9:J6=bK+2
goto va
vb:J8=2
goto vc
vd:J9=2
goto ve
vf:Ka=3
goto vg
vh:Kb=fL+2
goto vi
vj:Kd=2
goto vk
u1:ad=int32(int64(o3<<(uint(o2)%32))|int64(sm>>(uint(0-o4)%32)))
jT=int32(uint32(ad)>>24)
*_u8(a,uint32(b0))=uint8(jT)
if ad&(-16843010-ad)&-2139062144!=0{goto vl
}
*_u8(a,uint32(b0)+3)=uint8(ad)
alw=int32(uint32(ad)>>8)
*_u8(a,uint32(b0)+2)=uint8(alw)
alx=int32(uint32(ad)>>16)
*_u8(a,uint32(b0)+1)=uint8(alx)
Ks=b0+4
vm:Kt=Ks
Ku=o4+32
Kv=sm
goto u2
vl:alo=0
*_u8(a,uint32(b0)+1)=uint8(alo)
alp=base.B2i32(jT==255)
if jT==255{goto vn
}
Ki=2
vo:alq=0
*_u8(a,uint32(b0+Ki))=uint8(alq)
if jT==255{goto vp
}
Kj=1
vq:alr=int32(uint32(ad)>>16)
*_u8(a,uint32(b0+Kj))=uint8(alr)
if jT==255{goto vr
}
Kk=b0+1
vs:Kl=16711680
if ad&Kl==Kl{goto vt
}
Km=1
vu:fM=Kk+Km
als=0
*_u8(a,uint32(fM)+1)=uint8(als)
alt=int32(uint32(ad)>>8)
*_u8(a,uint32(fM))=uint8(alt)
dQ=65280
alu=base.B2i32(ad&dQ==dQ)
if ad&dQ==dQ{goto vv
}
Kn=1
vw: *_u8(a,uint32(fM+Kn))=uint8(ad)
if ad&dQ==dQ{goto vx
}
Ko=2
vy:alv=0
*_u8(a,uint32(fM+Ko))=uint8(alv)
if ad&dQ==dQ{goto vz
}
Kp=fM+1
vA:Kq=255
if ad&Kq==Kq{goto vB
}
Kr=1
vC:Ks=Kp+Kr
goto vm
vn:Ki=3
goto vo
vp:Kj=2
goto vq
vr:Kk=b0+2
goto vs
vt:Km=2
goto vu
vv:Kn=2
goto vw
vx:Ko=3
goto vy
vz:Kp=fM+2
goto vA
vB:Kr=2
goto vC
cv:sn=o5>>31
jX=int32(*_u8(a,uint32(o5^sn-sn)+uint32(_consts[2])))
if e<jX{goto vD
}
vE:if uint32(jW)<256{goto vF
}
Ky=jW-256
Kz= *_i32(a,uint32(b)+960)
KA=int32(*_i8(a,uint32(b)+1264))
o6=jU-KA
if o6<0{goto vG
}
b1=bL
so=Ky
o7=o6
o8=int32(int64(Kz)|int64(jV<<(uint(KA)%32)))
ao:KM= -1
KN=so+jX
alL= *_i32(a,uint32(b+KN<<2))
sp=int32(int64((o5+sn)&int32(int64(KM<<(uint(jX)%32))^int64(KM)))|int64(alL<<(uint(jX)%32)))
alM=int32(*_i8(a,uint32(KN+b)+1024))
KO=alM+jX
o9=o7-KO
if o9<0{goto vH
}
K0=b1
K1=o9
K2=int32(int64(o8<<(uint(KO)%32))|int64(sp))
vI:pa=K0
pb=K1
pc=K2
j0=0
goto cw
vD:Kw= *_i32(a,uint32(c)+32)
Kx= *_i32(a,uint32(Kw))
*_i32(a,uint32(Kx)+20)=6
aly= *_i32(a,uint32(Kx))
m.T0[aly].(func(*base.Module,int32))(m,Kw)
a=m.M
alz=m.ExcPending
if alz!=0{goto a
}
goto vE
vF:b1=bL
so=jW
o7=jU
o8=jV
goto ao
vG:ae=int32(int64(jV<<(uint(jU)%32))|int64(int32(uint32(Kz)>>(uint(0-o6)%32))))
jY=int32(uint32(ae)>>24)
*_u8(a,uint32(bL))=uint8(jY)
if ae&(-16843010-ae)&-2139062144!=0{goto vJ
}
*_u8(a,uint32(bL)+3)=uint8(ae)
alI=int32(uint32(ae)>>8)
*_u8(a,uint32(bL)+2)=uint8(alI)
alJ=int32(uint32(ae)>>16)
*_u8(a,uint32(bL)+1)=uint8(alJ)
KL=bL+4
vK:alK= *_i32(a,uint32(b)+960)
b1=KL
so=Ky
o7=o6+32
o8=alK
goto ao
vJ:alA=0
*_u8(a,uint32(bL)+1)=uint8(alA)
alB=base.B2i32(jY==255)
if jY==255{goto vL
}
KB=2
vM:alC=0
*_u8(a,uint32(bL+KB))=uint8(alC)
if jY==255{goto vN
}
KC=1
vO:alD=int32(uint32(ae)>>16)
*_u8(a,uint32(bL+KC))=uint8(alD)
if jY==255{goto vP
}
KD=bL+1
vQ:KE=16711680
if ae&KE==KE{goto vR
}
KF=1
vS:fN=KD+KF
alE=0
*_u8(a,uint32(fN)+1)=uint8(alE)
alF=int32(uint32(ae)>>8)
*_u8(a,uint32(fN))=uint8(alF)
dR=65280
alG=base.B2i32(ae&dR==dR)
if ae&dR==dR{goto vT
}
KG=1
vU: *_u8(a,uint32(fN+KG))=uint8(ae)
if ae&dR==dR{goto vV
}
KH=2
vW:alH=0
*_u8(a,uint32(fN+KH))=uint8(alH)
if ae&dR==dR{goto vX
}
KI=fN+1
vY:KJ=255
if ae&KJ==KJ{goto vZ
}
KK=1
v0:KL=KI+KK
goto vK
vL:KB=3
goto vM
vN:KC=2
goto vO
vP:KD=bL+2
goto vQ
vR:KF=2
goto vS
vT:KG=2
goto vU
vV:KH=3
goto vW
vX:KI=fN+2
goto vY
vZ:KK=2
goto v0
vH:af=int32(int64(o8<<(uint(o7)%32))|int64(sp>>(uint(0-o9)%32)))
jZ=int32(uint32(af)>>24)
*_u8(a,uint32(b1))=uint8(jZ)
if af&(-16843010-af)&-2139062144!=0{goto v1
}
*_u8(a,uint32(b1)+3)=uint8(af)
alV=int32(uint32(af)>>8)
*_u8(a,uint32(b1)+2)=uint8(alV)
alW=int32(uint32(af)>>16)
*_u8(a,uint32(b1)+1)=uint8(alW)
KZ=b1+4
v2:K0=KZ
K1=o9+32
K2=sp
goto vI
v1:alN=0
*_u8(a,uint32(b1)+1)=uint8(alN)
alO=base.B2i32(jZ==255)
if jZ==255{goto v3
}
KP=2
v4:alP=0
*_u8(a,uint32(b1+KP))=uint8(alP)
if jZ==255{goto v5
}
KQ=1
v6:alQ=int32(uint32(af)>>16)
*_u8(a,uint32(b1+KQ))=uint8(alQ)
if jZ==255{goto v7
}
KR=b1+1
v8:KS=16711680
if af&KS==KS{goto v9
}
KT=1
wa:fO=KR+KT
alR=0
*_u8(a,uint32(fO)+1)=uint8(alR)
alS=int32(uint32(af)>>8)
*_u8(a,uint32(fO))=uint8(alS)
dS=65280
alT=base.B2i32(af&dS==dS)
if af&dS==dS{goto wb
}
KU=1
wc: *_u8(a,uint32(fO+KU))=uint8(af)
if af&dS==dS{goto wd
}
KV=2
we:alU=0
*_u8(a,uint32(fO+KV))=uint8(alU)
if af&dS==dS{goto wf
}
KW=fO+1
wg:KX=255
if af&KX==KX{goto wh
}
KY=1
wi:KZ=KW+KY
goto v2
v3:KP=3
goto v4
v5:KQ=2
goto v6
v7:KR=b1+2
goto v8
v9:KT=2
goto wa
wb:KU=2
goto wc
wd:KV=3
goto we
wf:KW=fO+2
goto wg
wh:KY=2
goto wi
cx:K3= *_i32(a,uint32(c)+32)
K4= *_i32(a,uint32(K3))
*_i32(a,uint32(K4)+20)=6
alX= *_i32(a,uint32(K4))
m.T0[alX].(func(*base.Module,int32))(m,K3)
a=m.M
alY=m.ExcPending
if alY!=0{goto a
}
goto cy
cz:b6=pa
sx=pb
sy=pc
Lj=j0
goto cD
cB:ag=int32(int64(st<<(uint(sr)%32))|int64(int32(uint32(K5)>>(uint(0-pe)%32))))
j2=int32(uint32(ag)>>24)
*_u8(a,uint32(b5))=uint8(j2)
if ag&(-16843010-ag)&-2139062144!=0{goto wj
}
*_u8(a,uint32(b5)+3)=uint8(ag)
al7=int32(uint32(ag)>>8)
*_u8(a,uint32(b5)+2)=uint8(al7)
al8=int32(uint32(ag)>>16)
*_u8(a,uint32(b5)+1)=uint8(al8)
Lh=b5+4
wk:al9= *_i32(a,uint32(b)+960)
su=Lh
sv=al9
sw=pe+32
goto cC
wj:alZ=0
*_u8(a,uint32(b5)+1)=uint8(alZ)
al0=base.B2i32(j2==255)
if j2==255{goto wl
}
K7=2
wm:al1=0
*_u8(a,uint32(b5+K7))=uint8(al1)
if j2==255{goto wn
}
K8=1
wo:al2=int32(uint32(ag)>>16)
*_u8(a,uint32(b5+K8))=uint8(al2)
if j2==255{goto wp
}
K9=b5+1
wq:La=16711680
if ag&La==La{goto wr
}
Lb=1
ws:fP=K9+Lb
al3=0
*_u8(a,uint32(fP)+1)=uint8(al3)
al4=int32(uint32(ag)>>8)
*_u8(a,uint32(fP))=uint8(al4)
dT=65280
al5=base.B2i32(ag&dT==dT)
if ag&dT==dT{goto wt
}
Lc=1
wu: *_u8(a,uint32(fP+Lc))=uint8(ag)
if ag&dT==dT{goto wv
}
Ld=2
ww:al6=0
*_u8(a,uint32(fP+Ld))=uint8(al6)
if ag&dT==dT{goto wx
}
Le=fP+1
wy:Lf=255
if ag&Lf==Lf{goto wz
}
Lg=1
wA:Lh=Le+Lg
goto wk
wl:K7=3
goto wm
wn:K8=2
goto wo
wp:K9=b5+2
goto wq
wr:Lb=2
goto ws
wt:Lc=2
goto wu
wv:Ld=3
goto ww
wx:Le=fP+2
goto wy
wz:Lg=2
goto wA
cE:ah=int32(int64(sy<<(uint(sx)%32))|int64(sz>>(uint(0-pf)%32)))
j3=int32(uint32(ah)>>24)
*_u8(a,uint32(b6))=uint8(j3)
if ah&(-16843010-ah)&-2139062144!=0{goto wB
}
*_u8(a,uint32(b6)+3)=uint8(ah)
amk=int32(uint32(ah)>>8)
*_u8(a,uint32(b6)+2)=uint8(amk)
aml=int32(uint32(ah)>>16)
*_u8(a,uint32(b6)+1)=uint8(aml)
Lx=b6+4
wC:j4=Lx
j5=pf+32
j6=sz
fR=0
goto w
wB:amc=0
*_u8(a,uint32(b6)+1)=uint8(amc)
amd=base.B2i32(j3==255)
if j3==255{goto wD
}
Ln=2
wE:ame=0
*_u8(a,uint32(b6+Ln))=uint8(ame)
if j3==255{goto wF
}
Lo=1
wG:amf=int32(uint32(ah)>>16)
*_u8(a,uint32(b6+Lo))=uint8(amf)
if j3==255{goto wH
}
Lp=b6+1
wI:Lq=16711680
if ah&Lq==Lq{goto wJ
}
Lr=1
wK:fQ=Lp+Lr
amg=0
*_u8(a,uint32(fQ)+1)=uint8(amg)
amh=int32(uint32(ah)>>8)
*_u8(a,uint32(fQ))=uint8(amh)
dU=65280
ami=base.B2i32(ah&dU==dU)
if ah&dU==dU{goto wL
}
Ls=1
wM: *_u8(a,uint32(fQ+Ls))=uint8(ah)
if ah&dU==dU{goto wN
}
Lt=2
wO:amj=0
*_u8(a,uint32(fQ+Lt))=uint8(amj)
if ah&dU==dU{goto wP
}
Lu=fQ+1
wQ:Lv=255
if ah&Lv==Lv{goto wR
}
Lw=1
wS:Lx=Lu+Lw
goto wC
wD:Ln=3
goto wE
wF:Lo=2
goto wG
wH:Lp=b6+2
goto wI
wJ:Lr=2
goto wK
wL:Ls=2
goto wM
wN:Lt=3
goto wO
wP:Lu=fQ+2
goto wQ
wR:Lw=2
goto wS
cF:Ly= *_i32(a,uint32(c)+32)
Lz= *_i32(a,uint32(Ly))
*_i32(a,uint32(Lz)+20)=6
amm= *_i32(a,uint32(Lz))
m.T0[amm].(func(*base.Module,int32))(m,Ly)
a=m.M
amn=m.ExcPending
if amn!=0{goto a
}
goto cG
cH:b8=j4
sH=j5
sI=j6
LO=fR
goto cL
cJ:ai=int32(int64(sD<<(uint(sB)%32))|int64(int32(uint32(LA)>>(uint(0-ph)%32))))
j8=int32(uint32(ai)>>24)
*_u8(a,uint32(b7))=uint8(j8)
if ai&(-16843010-ai)&-2139062144!=0{goto wT
}
*_u8(a,uint32(b7)+3)=uint8(ai)
amw=int32(uint32(ai)>>8)
*_u8(a,uint32(b7)+2)=uint8(amw)
amx=int32(uint32(ai)>>16)
*_u8(a,uint32(b7)+1)=uint8(amx)
LM=b7+4
wU:amy= *_i32(a,uint32(b)+960)
sE=LM
sF=amy
sG=ph+32
goto cK
wT:amo=0
*_u8(a,uint32(b7)+1)=uint8(amo)
amp=base.B2i32(j8==255)
if j8==255{goto wV
}
LC=2
wW:amq=0
*_u8(a,uint32(b7+LC))=uint8(amq)
if j8==255{goto wX
}
LD=1
wY:amr=int32(uint32(ai)>>16)
*_u8(a,uint32(b7+LD))=uint8(amr)
if j8==255{goto wZ
}
LE=b7+1
w0:LF=16711680
if ai&LF==LF{goto w1
}
LG=1
w2:fS=LE+LG
ams=0
*_u8(a,uint32(fS)+1)=uint8(ams)
amt=int32(uint32(ai)>>8)
*_u8(a,uint32(fS))=uint8(amt)
dV=65280
amu=base.B2i32(ai&dV==dV)
if ai&dV==dV{goto w3
}
LH=1
w4: *_u8(a,uint32(fS+LH))=uint8(ai)
if ai&dV==dV{goto w5
}
LI=2
w6:amv=0
*_u8(a,uint32(fS+LI))=uint8(amv)
if ai&dV==dV{goto w7
}
LJ=fS+1
w8:LK=255
if ai&LK==LK{goto w9
}
LL=1
xa:LM=LJ+LL
goto wU
wV:LC=3
goto wW
wX:LD=2
goto wY
wZ:LE=b7+2
goto w0
w1:LG=2
goto w2
w3:LH=2
goto w4
w5:LI=3
goto w6
w7:LJ=fS+2
goto w8
w9:LL=2
goto xa
cM:aj=int32(int64(sI<<(uint(sH)%32))|int64(sJ>>(uint(0-pi)%32)))
j9=int32(uint32(aj)>>24)
*_u8(a,uint32(b8))=uint8(j9)
if aj&(-16843010-aj)&-2139062144!=0{goto xb
}
*_u8(a,uint32(b8)+3)=uint8(aj)
amJ=int32(uint32(aj)>>8)
*_u8(a,uint32(b8)+2)=uint8(amJ)
amK=int32(uint32(aj)>>16)
*_u8(a,uint32(b8)+1)=uint8(amK)
L3=b8+4
xc:ka=L3
kb=pi+32
kc=sJ
fU=0
goto x
xb:amB=0
*_u8(a,uint32(b8)+1)=uint8(amB)
amC=base.B2i32(j9==255)
if j9==255{goto xd
}
LS=2
xe:amD=0
*_u8(a,uint32(b8+LS))=uint8(amD)
if j9==255{goto xf
}
LT=1
xg:amE=int32(uint32(aj)>>16)
*_u8(a,uint32(b8+LT))=uint8(amE)
if j9==255{goto xh
}
LU=b8+1
xi:LV=16711680
if aj&LV==LV{goto xj
}
LW=1
xk:fT=LU+LW
amF=0
*_u8(a,uint32(fT)+1)=uint8(amF)
amG=int32(uint32(aj)>>8)
*_u8(a,uint32(fT))=uint8(amG)
dW=65280
amH=base.B2i32(aj&dW==dW)
if aj&dW==dW{goto xl
}
LX=1
xm: *_u8(a,uint32(fT+LX))=uint8(aj)
if aj&dW==dW{goto xn
}
LY=2
xo:amI=0
*_u8(a,uint32(fT+LY))=uint8(amI)
if aj&dW==dW{goto xp
}
LZ=fT+1
xq:L0=255
if aj&L0==L0{goto xr
}
L2=1
xs:L3=LZ+L2
goto xc
xd:LS=3
goto xe
xf:LT=2
goto xg
xh:LU=b8+2
goto xi
xj:LW=2
goto xk
xl:LX=2
goto xm
xn:LY=3
goto xo
xp:LZ=fT+2
goto xq
xr:L2=2
goto xs
cN:L6= *_i32(a,uint32(c)+32)
L7= *_i32(a,uint32(L6))
*_i32(a,uint32(L7)+20)=6
amL= *_i32(a,uint32(L7))
m.T0[amL].(func(*base.Module,int32))(m,L6)
a=m.M
amM=m.ExcPending
if amM!=0{goto a
}
goto cO
cP:ca=ka
sR=kb
sS=kc
Mn=fU
goto cT
cR:ak=int32(int64(sN<<(uint(sL)%32))|int64(int32(uint32(L9)>>(uint(0-pk)%32))))
ke=int32(uint32(ak)>>24)
*_u8(a,uint32(b9))=uint8(ke)
if ak&(-16843010-ak)&-2139062144!=0{goto xt
}
*_u8(a,uint32(b9)+3)=uint8(ak)
amV=int32(uint32(ak)>>8)
*_u8(a,uint32(b9)+2)=uint8(amV)
amW=int32(uint32(ak)>>16)
*_u8(a,uint32(b9)+1)=uint8(amW)
Ml=b9+4
xu:amX= *_i32(a,uint32(b)+960)
sO=Ml
sP=amX
sQ=pk+32
goto cS
xt:amN=0
*_u8(a,uint32(b9)+1)=uint8(amN)
amO=base.B2i32(ke==255)
if ke==255{goto xv
}
Mb=2
xw:amP=0
*_u8(a,uint32(b9+Mb))=uint8(amP)
if ke==255{goto xx
}
Mc=1
xy:amQ=int32(uint32(ak)>>16)
*_u8(a,uint32(b9+Mc))=uint8(amQ)
if ke==255{goto xz
}
Md=b9+1
xA:Me=16711680
if ak&Me==Me{goto xB
}
Mf=1
xC:fV=Md+Mf
amR=0
*_u8(a,uint32(fV)+1)=uint8(amR)
amS=int32(uint32(ak)>>8)
*_u8(a,uint32(fV))=uint8(amS)
dX=65280
amT=base.B2i32(ak&dX==dX)
if ak&dX==dX{goto xD
}
Mg=1
xE: *_u8(a,uint32(fV+Mg))=uint8(ak)
if ak&dX==dX{goto xF
}
Mh=2
xG:amU=0
*_u8(a,uint32(fV+Mh))=uint8(amU)
if ak&dX==dX{goto xH
}
Mi=fV+1
xI:Mj=255
if ak&Mj==Mj{goto xJ
}
Mk=1
xK:Ml=Mi+Mk
goto xu
xv:Mb=3
goto xw
xx:Mc=2
goto xy
xz:Md=b9+2
goto xA
xB:Mf=2
goto xC
xD:Mg=2
goto xE
xF:Mh=3
goto xG
xH:Mi=fV+2
goto xI
xJ:Mk=2
goto xK
cU:al=int32(int64(sS<<(uint(sR)%32))|int64(sT>>(uint(0-pl)%32)))
kf=int32(uint32(al)>>24)
*_u8(a,uint32(ca))=uint8(kf)
if al&(-16843010-al)&-2139062144!=0{goto xL
}
*_u8(a,uint32(ca)+3)=uint8(al)
am8=int32(uint32(al)>>8)
*_u8(a,uint32(ca)+2)=uint8(am8)
am9=int32(uint32(al)>>16)
*_u8(a,uint32(ca)+1)=uint8(am9)
MB=ca+4
xM:kg=MB
kh=pl+32
ki=sT
fX=0
goto y
xL:am0=0
*_u8(a,uint32(ca)+1)=uint8(am0)
am1=base.B2i32(kf==255)
if kf==255{goto xN
}
Mr=2
xO:am2=0
*_u8(a,uint32(ca+Mr))=uint8(am2)
if kf==255{goto xP
}
Ms=1
xQ:am3=int32(uint32(al)>>16)
*_u8(a,uint32(ca+Ms))=uint8(am3)
if kf==255{goto xR
}
Mt=ca+1
xS:Mu=16711680
if al&Mu==Mu{goto xT
}
Mv=1
xU:fW=Mt+Mv
am4=0
*_u8(a,uint32(fW)+1)=uint8(am4)
am5=int32(uint32(al)>>8)
*_u8(a,uint32(fW))=uint8(am5)
dY=65280
am6=base.B2i32(al&dY==dY)
if al&dY==dY{goto xV
}
Mw=1
xW: *_u8(a,uint32(fW+Mw))=uint8(al)
if al&dY==dY{goto xX
}
Mx=2
xY:am7=0
*_u8(a,uint32(fW+Mx))=uint8(am7)
if al&dY==dY{goto xZ
}
My=fW+1
x0:Mz=255
if al&Mz==Mz{goto x1
}
MA=1
x2:MB=My+MA
goto xM
xN:Mr=3
goto xO
xP:Ms=2
goto xQ
xR:Mt=ca+2
goto xS
xT:Mv=2
goto xU
xV:Mw=2
goto xW
xX:Mx=3
goto xY
xZ:My=fW+2
goto x0
x1:MA=2
goto x2
cV:MC= *_i32(a,uint32(c)+32)
MD= *_i32(a,uint32(MC))
*_i32(a,uint32(MD)+20)=6
ana= *_i32(a,uint32(MD))
m.T0[ana].(func(*base.Module,int32))(m,MC)
a=m.M
anb=m.ExcPending
if anb!=0{goto a
}
goto cW
cX:cc=kg
s1=kh
s2=ki
MS=fX
goto c1
cZ:am=int32(int64(sX<<(uint(sV)%32))|int64(int32(uint32(ME)>>(uint(0-pn)%32))))
kk=int32(uint32(am)>>24)
*_u8(a,uint32(cb))=uint8(kk)
if am&(-16843010-am)&-2139062144!=0{goto x3
}
*_u8(a,uint32(cb)+3)=uint8(am)
ank=int32(uint32(am)>>8)
*_u8(a,uint32(cb)+2)=uint8(ank)
anl=int32(uint32(am)>>16)
*_u8(a,uint32(cb)+1)=uint8(anl)
MQ=cb+4
x4:anm= *_i32(a,uint32(b)+960)
sY=MQ
sZ=anm
s0=pn+32
goto c0
x3:anc=0
*_u8(a,uint32(cb)+1)=uint8(anc)
and=base.B2i32(kk==255)
if kk==255{goto x5
}
MG=2
x6:ane=0
*_u8(a,uint32(cb+MG))=uint8(ane)
if kk==255{goto x7
}
MH=1
x8:anf=int32(uint32(am)>>16)
*_u8(a,uint32(cb+MH))=uint8(anf)
if kk==255{goto x9
}
MI=cb+1
ya:MJ=16711680
if am&MJ==MJ{goto yb
}
MK=1
yc:fY=MI+MK
ang=0
*_u8(a,uint32(fY)+1)=uint8(ang)
anh=int32(uint32(am)>>8)
*_u8(a,uint32(fY))=uint8(anh)
dZ=65280
ani=base.B2i32(am&dZ==dZ)
if am&dZ==dZ{goto yd
}
ML=1
ye: *_u8(a,uint32(fY+ML))=uint8(am)
if am&dZ==dZ{goto yf
}
MM=2
yg:anj=0
*_u8(a,uint32(fY+MM))=uint8(anj)
if am&dZ==dZ{goto yh
}
MN=fY+1
yi:MO=255
if am&MO==MO{goto yj
}
MP=1
yk:MQ=MN+MP
goto x4
x5:MG=3
goto x6
x7:MH=2
goto x8
x9:MI=cb+2
goto ya
yb:MK=2
goto yc
yd:ML=2
goto ye
yf:MM=3
goto yg
yh:MN=fY+2
goto yi
yj:MP=2
goto yk
c2:an=int32(int64(s2<<(uint(s1)%32))|int64(s3>>(uint(0-po)%32)))
kl=int32(uint32(an)>>24)
*_u8(a,uint32(cc))=uint8(kl)
if an&(-16843010-an)&-2139062144!=0{goto yl
}
*_u8(a,uint32(cc)+3)=uint8(an)
anx=int32(uint32(an)>>8)
*_u8(a,uint32(cc)+2)=uint8(anx)
anz=int32(uint32(an)>>16)
*_u8(a,uint32(cc)+1)=uint8(anz)
M6=cc+4
ym:km=M6
kn=po+32
ko=s3
f0=0
goto z
yl:anp=0
*_u8(a,uint32(cc)+1)=uint8(anp)
anq=base.B2i32(kl==255)
if kl==255{goto yn
}
MW=2
yo:anr=0
*_u8(a,uint32(cc+MW))=uint8(anr)
if kl==255{goto yp
}
MX=1
yq:ans=int32(uint32(an)>>16)
*_u8(a,uint32(cc+MX))=uint8(ans)
if kl==255{goto yr
}
MY=cc+1
ys:MZ=16711680
if an&MZ==MZ{goto yt
}
M0=1
yu:fZ=MY+M0
ant=0
*_u8(a,uint32(fZ)+1)=uint8(ant)
anu=int32(uint32(an)>>8)
*_u8(a,uint32(fZ))=uint8(anu)
d0=65280
anv=base.B2i32(an&d0==d0)
if an&d0==d0{goto yv
}
M1=1
yw: *_u8(a,uint32(fZ+M1))=uint8(an)
if an&d0==d0{goto yx
}
M2=2
yy:anw=0
*_u8(a,uint32(fZ+M2))=uint8(anw)
if an&d0==d0{goto yz
}
M3=fZ+1
yA:M4=255
if an&M4==M4{goto yB
}
M5=1
yC:M6=M3+M5
goto ym
yn:MW=3
goto yo
yp:MX=2
goto yq
yr:MY=cc+2
goto ys
yt:M0=2
goto yu
yv:M1=2
goto yw
yx:M2=3
goto yy
yz:M3=fZ+2
goto yA
yB:M5=2
goto yC
c3:M7= *_i32(a,uint32(c)+32)
M8= *_i32(a,uint32(M7))
*_i32(a,uint32(M8)+20)=6
anA= *_i32(a,uint32(M8))
m.T0[anA].(func(*base.Module,int32))(m,M7)
a=m.M
anB=m.ExcPending
if anB!=0{goto a
}
goto c4
c5:ce=km
tb=kn
tc=ko
Nn=f0
goto c9
c7:ao=int32(int64(s7<<(uint(s5)%32))|int64(int32(uint32(M9)>>(uint(0-pq)%32))))
kq=int32(uint32(ao)>>24)
*_u8(a,uint32(cd))=uint8(kq)
if ao&(-16843010-ao)&-2139062144!=0{goto yD
}
*_u8(a,uint32(cd)+3)=uint8(ao)
anK=int32(uint32(ao)>>8)
*_u8(a,uint32(cd)+2)=uint8(anK)
anL=int32(uint32(ao)>>16)
*_u8(a,uint32(cd)+1)=uint8(anL)
Nl=cd+4
yE:anM= *_i32(a,uint32(b)+960)
s8=Nl
s9=anM
ta=pq+32
goto c8
yD:anC=0
*_u8(a,uint32(cd)+1)=uint8(anC)
anD=base.B2i32(kq==255)
if kq==255{goto yF
}
Nb=2
yG:anE=0
*_u8(a,uint32(cd+Nb))=uint8(anE)
if kq==255{goto yH
}
Nc=1
yI:anF=int32(uint32(ao)>>16)
*_u8(a,uint32(cd+Nc))=uint8(anF)
if kq==255{goto yJ
}
Nd=cd+1
yK:Ne=16711680
if ao&Ne==Ne{goto yL
}
Nf=1
yM:f1=Nd+Nf
anG=0
*_u8(a,uint32(f1)+1)=uint8(anG)
anH=int32(uint32(ao)>>8)
*_u8(a,uint32(f1))=uint8(anH)
d1=65280
anI=base.B2i32(ao&d1==d1)
if ao&d1==d1{goto yN
}
Ng=1
yO: *_u8(a,uint32(f1+Ng))=uint8(ao)
if ao&d1==d1{goto yP
}
Nh=2
yQ:anJ=0
*_u8(a,uint32(f1+Nh))=uint8(anJ)
if ao&d1==d1{goto yR
}
Ni=f1+1
yS:Nj=255
if ao&Nj==Nj{goto yT
}
Nk=1
yU:Nl=Ni+Nk
goto yE
yF:Nb=3
goto yG
yH:Nc=2
goto yI
yJ:Nd=cd+2
goto yK
yL:Nf=2
goto yM
yN:Ng=2
goto yO
yP:Nh=3
goto yQ
yR:Ni=f1+2
goto yS
yT:Nk=2
goto yU
da:ap=int32(int64(tc<<(uint(tb)%32))|int64(td>>(uint(0-pr)%32)))
kr=int32(uint32(ap)>>24)
*_u8(a,uint32(ce))=uint8(kr)
if ap&(-16843010-ap)&-2139062144!=0{goto yV
}
*_u8(a,uint32(ce)+3)=uint8(ap)
anX=int32(uint32(ap)>>8)
*_u8(a,uint32(ce)+2)=uint8(anX)
anY=int32(uint32(ap)>>16)
*_u8(a,uint32(ce)+1)=uint8(anY)
NB=ce+4
yW:ks=NB
kt=pr+32
ku=td
f3=0
goto A
yV:anP=0
*_u8(a,uint32(ce)+1)=uint8(anP)
anQ=base.B2i32(kr==255)
if kr==255{goto yX
}
Nr=2
yY:anR=0
*_u8(a,uint32(ce+Nr))=uint8(anR)
if kr==255{goto yZ
}
Ns=1
y0:anS=int32(uint32(ap)>>16)
*_u8(a,uint32(ce+Ns))=uint8(anS)
if kr==255{goto y1
}
Nt=ce+1
y2:Nu=16711680
if ap&Nu==Nu{goto y3
}
Nv=1
y4:f2=Nt+Nv
anT=0
*_u8(a,uint32(f2)+1)=uint8(anT)
anU=int32(uint32(ap)>>8)
*_u8(a,uint32(f2))=uint8(anU)
d2=65280
anV=base.B2i32(ap&d2==d2)
if ap&d2==d2{goto y5
}
Nw=1
y6: *_u8(a,uint32(f2+Nw))=uint8(ap)
if ap&d2==d2{goto y7
}
Nx=2
y8:anW=0
*_u8(a,uint32(f2+Nx))=uint8(anW)
if ap&d2==d2{goto y9
}
Ny=f2+1
za:Nz=255
if ap&Nz==Nz{goto zb
}
NA=1
zc:NB=Ny+NA
goto yW
yX:Nr=3
goto yY
yZ:Ns=2
goto y0
y1:Nt=ce+2
goto y2
y3:Nv=2
goto y4
y5:Nw=2
goto y6
y7:Nx=3
goto y8
y9:Ny=f2+2
goto za
zb:NA=2
goto zc
db:NC= *_i32(a,uint32(c)+32)
ND= *_i32(a,uint32(NC))
*_i32(a,uint32(ND)+20)=6
anZ= *_i32(a,uint32(ND))
m.T0[anZ].(func(*base.Module,int32))(m,NC)
a=m.M
an0=m.ExcPending
if an0!=0{goto a
}
goto dc
dd:cg=ks
tl=kt
tm=ku
NS=f3
goto dh
df:aq=int32(int64(th<<(uint(tf)%32))|int64(int32(uint32(NE)>>(uint(0-pt)%32))))
kw=int32(uint32(aq)>>24)
*_u8(a,uint32(cf))=uint8(kw)
if aq&(-16843010-aq)&-2139062144!=0{goto zd
}
*_u8(a,uint32(cf)+3)=uint8(aq)
an9=int32(uint32(aq)>>8)
*_u8(a,uint32(cf)+2)=uint8(an9)
aoa=int32(uint32(aq)>>16)
*_u8(a,uint32(cf)+1)=uint8(aoa)
NQ=cf+4
ze:aob= *_i32(a,uint32(b)+960)
ti=NQ
tj=aob
tk=pt+32
goto dg
zd:an1=0
*_u8(a,uint32(cf)+1)=uint8(an1)
an2=base.B2i32(kw==255)
if kw==255{goto zf
}
NG=2
zg:an3=0
*_u8(a,uint32(cf+NG))=uint8(an3)
if kw==255{goto zh
}
NH=1
zi:an4=int32(uint32(aq)>>16)
*_u8(a,uint32(cf+NH))=uint8(an4)
if kw==255{goto zj
}
NI=cf+1
zk:NJ=16711680
if aq&NJ==NJ{goto zl
}
NK=1
zm:f4=NI+NK
an5=0
*_u8(a,uint32(f4)+1)=uint8(an5)
an6=int32(uint32(aq)>>8)
*_u8(a,uint32(f4))=uint8(an6)
d3=65280
an7=base.B2i32(aq&d3==d3)
if aq&d3==d3{goto zn
}
NL=1
zo: *_u8(a,uint32(f4+NL))=uint8(aq)
if aq&d3==d3{goto zp
}
NM=2
zq:an8=0
*_u8(a,uint32(f4+NM))=uint8(an8)
if aq&d3==d3{goto zr
}
NN=f4+1
zs:NO=255
if aq&NO==NO{goto zt
}
NP=1
zu:NQ=NN+NP
goto ze
zf:NG=3
goto zg
zh:NH=2
goto zi
zj:NI=cf+2
goto zk
zl:NK=2
goto zm
zn:NL=2
goto zo
zp:NM=3
goto zq
zr:NN=f4+2
goto zs
zt:NP=2
goto zu
di:ar=int32(int64(tm<<(uint(tl)%32))|int64(tn>>(uint(0-pu)%32)))
kx=int32(uint32(ar)>>24)
*_u8(a,uint32(cg))=uint8(kx)
if ar&(-16843010-ar)&-2139062144!=0{goto zv
}
*_u8(a,uint32(cg)+3)=uint8(ar)
aom=int32(uint32(ar)>>8)
*_u8(a,uint32(cg)+2)=uint8(aom)
aon=int32(uint32(ar)>>16)
*_u8(a,uint32(cg)+1)=uint8(aon)
N6=cg+4
zw:ky=N6
kz=pu+32
kA=tn
f6=0
goto B
zv:aoe=0
*_u8(a,uint32(cg)+1)=uint8(aoe)
aof=base.B2i32(kx==255)
if kx==255{goto zx
}
NW=2
zy:aog=0
*_u8(a,uint32(cg+NW))=uint8(aog)
if kx==255{goto zz
}
NX=1
zA:aoh=int32(uint32(ar)>>16)
*_u8(a,uint32(cg+NX))=uint8(aoh)
if kx==255{goto zB
}
NY=cg+1
zC:NZ=16711680
if ar&NZ==NZ{goto zD
}
N0=1
zE:f5=NY+N0
aoi=0
*_u8(a,uint32(f5)+1)=uint8(aoi)
aoj=int32(uint32(ar)>>8)
*_u8(a,uint32(f5))=uint8(aoj)
d4=65280
aok=base.B2i32(ar&d4==d4)
if ar&d4==d4{goto zF
}
N1=1
zG: *_u8(a,uint32(f5+N1))=uint8(ar)
if ar&d4==d4{goto zH
}
N2=2
zI:aol=0
*_u8(a,uint32(f5+N2))=uint8(aol)
if ar&d4==d4{goto zJ
}
N3=f5+1
zK:N4=255
if ar&N4==N4{goto zL
}
N5=1
zM:N6=N3+N5
goto zw
zx:NW=3
goto zy
zz:NX=2
goto zA
zB:NY=cg+2
goto zC
zD:N0=2
goto zE
zF:N1=2
goto zG
zH:N2=3
goto zI
zJ:N3=f5+2
goto zK
zL:N5=2
goto zM
dj:N7= *_i32(a,uint32(c)+32)
N8= *_i32(a,uint32(N7))
*_i32(a,uint32(N8)+20)=6
aoo= *_i32(a,uint32(N8))
m.T0[aoo].(func(*base.Module,int32))(m,N7)
a=m.M
aop=m.ExcPending
if aop!=0{goto a
}
goto dk
dl:ci=ky
tv=kz
tw=kA
On=f6
goto dp
dn:as=int32(int64(tr<<(uint(tp)%32))|int64(int32(uint32(N9)>>(uint(0-pw)%32))))
kC=int32(uint32(as)>>24)
*_u8(a,uint32(ch))=uint8(kC)
if as&(-16843010-as)&-2139062144!=0{goto zN
}
*_u8(a,uint32(ch)+3)=uint8(as)
aoy=int32(uint32(as)>>8)
*_u8(a,uint32(ch)+2)=uint8(aoy)
aoz=int32(uint32(as)>>16)
*_u8(a,uint32(ch)+1)=uint8(aoz)
Ol=ch+4
zO:aoA= *_i32(a,uint32(b)+960)
ts=Ol
tt=aoA
tu=pw+32
goto do
zN:aoq=0
*_u8(a,uint32(ch)+1)=uint8(aoq)
aor=base.B2i32(kC==255)
if kC==255{goto zP
}
Ob=2
zQ:aos=0
*_u8(a,uint32(ch+Ob))=uint8(aos)
if kC==255{goto zR
}
Oc=1
zS:aot=int32(uint32(as)>>16)
*_u8(a,uint32(ch+Oc))=uint8(aot)
if kC==255{goto zT
}
Od=ch+1
zU:Oe=16711680
if as&Oe==Oe{goto zV
}
Of=1
zW:f7=Od+Of
aou=0
*_u8(a,uint32(f7)+1)=uint8(aou)
aov=int32(uint32(as)>>8)
*_u8(a,uint32(f7))=uint8(aov)
d5=65280
aow=base.B2i32(as&d5==d5)
if as&d5==d5{goto zX
}
Og=1
zY: *_u8(a,uint32(f7+Og))=uint8(as)
if as&d5==d5{goto zZ
}
Oh=2
z0:aox=0
*_u8(a,uint32(f7+Oh))=uint8(aox)
if as&d5==d5{goto z1
}
Oi=f7+1
z2:Oj=255
if as&Oj==Oj{goto z3
}
Ok=1
z4:Ol=Oi+Ok
goto zO
zP:Ob=3
goto zQ
zR:Oc=2
goto zS
zT:Od=ch+2
goto zU
zV:Of=2
goto zW
zX:Og=2
goto zY
zZ:Oh=3
goto z0
z1:Oi=f7+2
goto z2
z3:Ok=2
goto z4
dq:at=int32(int64(tw<<(uint(tv)%32))|int64(tx>>(uint(0-px)%32)))
kD=int32(uint32(at)>>24)
*_u8(a,uint32(ci))=uint8(kD)
if at&(-16843010-at)&-2139062144!=0{goto z5
}
*_u8(a,uint32(ci)+3)=uint8(at)
aoL=int32(uint32(at)>>8)
*_u8(a,uint32(ci)+2)=uint8(aoL)
aoM=int32(uint32(at)>>16)
*_u8(a,uint32(ci)+1)=uint8(aoM)
OB=ci+4
z6:kE=OB
kF=px+32
kG=tx
f9=0
goto C
z5:aoD=0
*_u8(a,uint32(ci)+1)=uint8(aoD)
aoE=base.B2i32(kD==255)
if kD==255{goto z7
}
Or=2
z8:aoF=0
*_u8(a,uint32(ci+Or))=uint8(aoF)
if kD==255{goto z9
}
Os=1
Aa:aoG=int32(uint32(at)>>16)
*_u8(a,uint32(ci+Os))=uint8(aoG)
if kD==255{goto Ab
}
Ot=ci+1
Ac:Ou=16711680
if at&Ou==Ou{goto Ad
}
Ov=1
Ae:f8=Ot+Ov
aoH=0
*_u8(a,uint32(f8)+1)=uint8(aoH)
aoI=int32(uint32(at)>>8)
*_u8(a,uint32(f8))=uint8(aoI)
d6=65280
aoJ=base.B2i32(at&d6==d6)
if at&d6==d6{goto Af
}
Ow=1
Ag: *_u8(a,uint32(f8+Ow))=uint8(at)
if at&d6==d6{goto Ah
}
Ox=2
Ai:aoK=0
*_u8(a,uint32(f8+Ox))=uint8(aoK)
if at&d6==d6{goto Aj
}
Oy=f8+1
Ak:Oz=255
if at&Oz==Oz{goto Al
}
OA=1
Am:OB=Oy+OA
goto z6
z7:Or=3
goto z8
z9:Os=2
goto Aa
Ab:Ot=ci+2
goto Ac
Ad:Ov=2
goto Ae
Af:Ow=2
goto Ag
Ah:Ox=3
goto Ai
Aj:Oy=f8+2
goto Ak
Al:OA=2
goto Am
dr:OC= *_i32(a,uint32(c)+32)
OD= *_i32(a,uint32(OC))
*_i32(a,uint32(OD)+20)=6
aoN= *_i32(a,uint32(OD))
m.T0[aoN].(func(*base.Module,int32))(m,OC)
a=m.M
aoO=m.ExcPending
if aoO!=0{goto a
}
goto ds
dt:ck=kE
tF=kF
tG=kG
OS=f9
goto dx
dv:au=int32(int64(tB<<(uint(tz)%32))|int64(int32(uint32(OE)>>(uint(0-pz)%32))))
kI=int32(uint32(au)>>24)
*_u8(a,uint32(cj))=uint8(kI)
if au&(-16843010-au)&-2139062144!=0{goto An
}
*_u8(a,uint32(cj)+3)=uint8(au)
aoX=int32(uint32(au)>>8)
*_u8(a,uint32(cj)+2)=uint8(aoX)
aoY=int32(uint32(au)>>16)
*_u8(a,uint32(cj)+1)=uint8(aoY)
OQ=cj+4
Ao:aoZ= *_i32(a,uint32(b)+960)
tC=OQ
tD=aoZ
tE=pz+32
goto dw
An:aoP=0
*_u8(a,uint32(cj)+1)=uint8(aoP)
aoQ=base.B2i32(kI==255)
if kI==255{goto Ap
}
OG=2
Aq:aoR=0
*_u8(a,uint32(cj+OG))=uint8(aoR)
if kI==255{goto Ar
}
OH=1
As:aoS=int32(uint32(au)>>16)
*_u8(a,uint32(cj+OH))=uint8(aoS)
if kI==255{goto At
}
OI=cj+1
Au:OJ=16711680
if au&OJ==OJ{goto Av
}
OK=1
Aw:ga=OI+OK
aoT=0
*_u8(a,uint32(ga)+1)=uint8(aoT)
aoU=int32(uint32(au)>>8)
*_u8(a,uint32(ga))=uint8(aoU)
d7=65280
aoV=base.B2i32(au&d7==d7)
if au&d7==d7{goto Ax
}
OL=1
Ay: *_u8(a,uint32(ga+OL))=uint8(au)
if au&d7==d7{goto Az
}
OM=2
AA:aoW=0
*_u8(a,uint32(ga+OM))=uint8(aoW)
if au&d7==d7{goto AB
}
ON=ga+1
AC:OO=255
if au&OO==OO{goto AD
}
OP=1
AE:OQ=ON+OP
goto Ao
Ap:OG=3
goto Aq
Ar:OH=2
goto As
At:OI=cj+2
goto Au
Av:OK=2
goto Aw
Ax:OL=2
goto Ay
Az:OM=3
goto AA
AB:ON=ga+2
goto AC
AD:OP=2
goto AE
dy:av=int32(int64(tG<<(uint(tF)%32))|int64(tH>>(uint(0-pA)%32)))
kJ=int32(uint32(av)>>24)
*_u8(a,uint32(ck))=uint8(kJ)
if av&(-16843010-av)&-2139062144!=0{goto AF
}
*_u8(a,uint32(ck)+3)=uint8(av)
apa=int32(uint32(av)>>8)
*_u8(a,uint32(ck)+2)=uint8(apa)
apb=int32(uint32(av)>>16)
*_u8(a,uint32(ck)+1)=uint8(apb)
O6=ck+4
AG:kK=O6
kL=pA+32
kM=tH
gc=0
goto D
AF:ao2=0
*_u8(a,uint32(ck)+1)=uint8(ao2)
ao3=base.B2i32(kJ==255)
if kJ==255{goto AH
}
OW=2
AI:ao4=0
*_u8(a,uint32(ck+OW))=uint8(ao4)
if kJ==255{goto AJ
}
OX=1
AK:ao5=int32(uint32(av)>>16)
*_u8(a,uint32(ck+OX))=uint8(ao5)
if kJ==255{goto AL
}
OY=ck+1
AM:OZ=16711680
if av&OZ==OZ{goto AN
}
O0=1
AO:gb=OY+O0
ao6=0
*_u8(a,uint32(gb)+1)=uint8(ao6)
ao7=int32(uint32(av)>>8)
*_u8(a,uint32(gb))=uint8(ao7)
d8=65280
ao8=base.B2i32(av&d8==d8)
if av&d8==d8{goto AP
}
O1=1
AQ: *_u8(a,uint32(gb+O1))=uint8(av)
if av&d8==d8{goto AR
}
O2=2
AS:ao9=0
*_u8(a,uint32(gb+O2))=uint8(ao9)
if av&d8==d8{goto AT
}
O3=gb+1
AU:O4=255
if av&O4==O4{goto AV
}
O5=1
AW:O6=O3+O5
goto AG
AH:OW=3
goto AI
AJ:OX=2
goto AK
AL:OY=ck+2
goto AM
AN:O0=2
goto AO
AP:O1=2
goto AQ
AR:O2=3
goto AS
AT:O3=gb+2
goto AU
AV:O5=2
goto AW
dz:O7= *_i32(a,uint32(c)+32)
O8= *_i32(a,uint32(O7))
*_i32(a,uint32(O8)+20)=6
apc= *_i32(a,uint32(O8))
m.T0[apc].(func(*base.Module,int32))(m,O7)
a=m.M
apd=m.ExcPending
if apd!=0{goto a
}
goto dA
dB:cm=kK
tP=kL
tQ=kM
Pn=gc
goto dF
dD:aw=int32(int64(tL<<(uint(tJ)%32))|int64(int32(uint32(O9)>>(uint(0-pC)%32))))
kO=int32(uint32(aw)>>24)
*_u8(a,uint32(cl))=uint8(kO)
if aw&(-16843010-aw)&-2139062144!=0{goto AX
}
*_u8(a,uint32(cl)+3)=uint8(aw)
apm=int32(uint32(aw)>>8)
*_u8(a,uint32(cl)+2)=uint8(apm)
apn=int32(uint32(aw)>>16)
*_u8(a,uint32(cl)+1)=uint8(apn)
Pl=cl+4
AY:apo= *_i32(a,uint32(b)+960)
tM=Pl
tN=apo
tO=pC+32
goto dE
AX:ape=0
*_u8(a,uint32(cl)+1)=uint8(ape)
apf=base.B2i32(kO==255)
if kO==255{goto AZ
}
Pb=2
A0:apg=0
*_u8(a,uint32(cl+Pb))=uint8(apg)
if kO==255{goto A1
}
Pc=1
A2:aph=int32(uint32(aw)>>16)
*_u8(a,uint32(cl+Pc))=uint8(aph)
if kO==255{goto A3
}
Pd=cl+1
A4:Pe=16711680
if aw&Pe==Pe{goto A5
}
Pf=1
A6:gd=Pd+Pf
api=0
*_u8(a,uint32(gd)+1)=uint8(api)
apj=int32(uint32(aw)>>8)
*_u8(a,uint32(gd))=uint8(apj)
d9=65280
apk=base.B2i32(aw&d9==d9)
if aw&d9==d9{goto A7
}
Pg=1
A8: *_u8(a,uint32(gd+Pg))=uint8(aw)
if aw&d9==d9{goto A9
}
Ph=2
Ba:apl=0
*_u8(a,uint32(gd+Ph))=uint8(apl)
if aw&d9==d9{goto Bb
}
Pi=gd+1
Bc:Pj=255
if aw&Pj==Pj{goto Bd
}
Pk=1
Be:Pl=Pi+Pk
goto AY
AZ:Pb=3
goto A0
A1:Pc=2
goto A2
A3:Pd=cl+2
goto A4
A5:Pf=2
goto A6
A7:Pg=2
goto A8
A9:Ph=3
goto Ba
Bb:Pi=gd+2
goto Bc
Bd:Pk=2
goto Be
dG:ax=int32(int64(tQ<<(uint(tP)%32))|int64(tR>>(uint(0-pD)%32)))
kP=int32(uint32(ax)>>24)
*_u8(a,uint32(cm))=uint8(kP)
if ax&(-16843010-ax)&-2139062144!=0{goto Bf
}
*_u8(a,uint32(cm)+3)=uint8(ax)
apz=int32(uint32(ax)>>8)
*_u8(a,uint32(cm)+2)=uint8(apz)
apA=int32(uint32(ax)>>16)
*_u8(a,uint32(cm)+1)=uint8(apA)
PB=cm+4
Bg:kQ=PB
kR=pD+32
kS=tR
gf=0
goto E
Bf:apr=0
*_u8(a,uint32(cm)+1)=uint8(apr)
aps=base.B2i32(kP==255)
if kP==255{goto Bh
}
Pr=2
Bi:apt=0
*_u8(a,uint32(cm+Pr))=uint8(apt)
if kP==255{goto Bj
}
Ps=1
Bk:apu=int32(uint32(ax)>>16)
*_u8(a,uint32(cm+Ps))=uint8(apu)
if kP==255{goto Bl
}
Pt=cm+1
Bm:Pu=16711680
if ax&Pu==Pu{goto Bn
}
Pv=1
Bo:ge=Pt+Pv
apv=0
*_u8(a,uint32(ge)+1)=uint8(apv)
apw=int32(uint32(ax)>>8)
*_u8(a,uint32(ge))=uint8(apw)
ea=65280
apx=base.B2i32(ax&ea==ea)
if ax&ea==ea{goto Bp
}
Pw=1
Bq: *_u8(a,uint32(ge+Pw))=uint8(ax)
if ax&ea==ea{goto Br
}
Px=2
Bs:apy=0
*_u8(a,uint32(ge+Px))=uint8(apy)
if ax&ea==ea{goto Bt
}
Py=ge+1
Bu:Pz=255
if ax&Pz==Pz{goto Bv
}
PA=1
Bw:PB=Py+PA
goto Bg
Bh:Pr=3
goto Bi
Bj:Ps=2
goto Bk
Bl:Pt=cm+2
goto Bm
Bn:Pv=2
goto Bo
Bp:Pw=2
goto Bq
Br:Px=3
goto Bs
Bt:Py=ge+2
goto Bu
Bv:PA=2
goto Bw
dH:PC= *_i32(a,uint32(c)+32)
PD= *_i32(a,uint32(PC))
*_i32(a,uint32(PD)+20)=6
apB= *_i32(a,uint32(PD))
m.T0[apB].(func(*base.Module,int32))(m,PC)
a=m.M
apC=m.ExcPending
if apC!=0{goto a
}
goto dI
dJ:co=kQ
tZ=kR
t0=kS
PS=gf
goto dN
dL:ay=int32(int64(tV<<(uint(tT)%32))|int64(int32(uint32(PE)>>(uint(0-pF)%32))))
kU=int32(uint32(ay)>>24)
*_u8(a,uint32(cn))=uint8(kU)
if ay&(-16843010-ay)&-2139062144!=0{goto Bx
}
*_u8(a,uint32(cn)+3)=uint8(ay)
apL=int32(uint32(ay)>>8)
*_u8(a,uint32(cn)+2)=uint8(apL)
apM=int32(uint32(ay)>>16)
*_u8(a,uint32(cn)+1)=uint8(apM)
PQ=cn+4
By:apN= *_i32(a,uint32(b)+960)
tW=PQ
tX=apN
tY=pF+32
goto dM
Bx:apD=0
*_u8(a,uint32(cn)+1)=uint8(apD)
apE=base.B2i32(kU==255)
if kU==255{goto Bz
}
PG=2
BA:apF=0
*_u8(a,uint32(cn+PG))=uint8(apF)
if kU==255{goto BB
}
PH=1
BC:apG=int32(uint32(ay)>>16)
*_u8(a,uint32(cn+PH))=uint8(apG)
if kU==255{goto BD
}
PI=cn+1
BE:PJ=16711680
if ay&PJ==PJ{goto BF
}
PK=1
BG:gg=PI+PK
apH=0
*_u8(a,uint32(gg)+1)=uint8(apH)
apI=int32(uint32(ay)>>8)
*_u8(a,uint32(gg))=uint8(apI)
eb=65280
apJ=base.B2i32(ay&eb==eb)
if ay&eb==eb{goto BH
}
PL=1
BI: *_u8(a,uint32(gg+PL))=uint8(ay)
if ay&eb==eb{goto BJ
}
PM=2
BK:apK=0
*_u8(a,uint32(gg+PM))=uint8(apK)
if ay&eb==eb{goto BL
}
PN=gg+1
BM:PO=255
if ay&PO==PO{goto BN
}
PP=1
BO:PQ=PN+PP
goto By
Bz:PG=3
goto BA
BB:PH=2
goto BC
BD:PI=cn+2
goto BE
BF:PK=2
goto BG
BH:PL=2
goto BI
BJ:PM=3
goto BK
BL:PN=gg+2
goto BM
BN:PP=2
goto BO
dO:az=int32(int64(t0<<(uint(tZ)%32))|int64(t1>>(uint(0-pG)%32)))
kV=int32(uint32(az)>>24)
*_u8(a,uint32(co))=uint8(kV)
if az&(-16843010-az)&-2139062144!=0{goto BP
}
*_u8(a,uint32(co)+3)=uint8(az)
apY=int32(uint32(az)>>8)
*_u8(a,uint32(co)+2)=uint8(apY)
apZ=int32(uint32(az)>>16)
*_u8(a,uint32(co)+1)=uint8(apZ)
P6=co+4
BQ:kW=P6
kX=pG+32
kY=t1
gi=0
goto F
BP:apQ=0
*_u8(a,uint32(co)+1)=uint8(apQ)
apR=base.B2i32(kV==255)
if kV==255{goto BR
}
PW=2
BS:apS=0
*_u8(a,uint32(co+PW))=uint8(apS)
if kV==255{goto BT
}
PX=1
BU:apT=int32(uint32(az)>>16)
*_u8(a,uint32(co+PX))=uint8(apT)
if kV==255{goto BV
}
PY=co+1
BW:PZ=16711680
if az&PZ==PZ{goto BX
}
P0=1
BY:gh=PY+P0
apU=0
*_u8(a,uint32(gh)+1)=uint8(apU)
apV=int32(uint32(az)>>8)
*_u8(a,uint32(gh))=uint8(apV)
ec=65280
apW=base.B2i32(az&ec==ec)
if az&ec==ec{goto BZ
}
P1=1
B0: *_u8(a,uint32(gh+P1))=uint8(az)
if az&ec==ec{goto B1
}
P2=2
B2:apX=0
*_u8(a,uint32(gh+P2))=uint8(apX)
if az&ec==ec{goto B3
}
P3=gh+1
B4:P4=255
if az&P4==P4{goto B5
}
P5=1
B6:P6=P3+P5
goto BQ
BR:PW=3
goto BS
BT:PX=2
goto BU
BV:PY=co+2
goto BW
BX:P0=2
goto BY
BZ:P1=2
goto B0
B1:P2=3
goto B2
B3:P3=gh+2
goto B4
B5:P5=2
goto B6
dP:P7= *_i32(a,uint32(c)+32)
P8= *_i32(a,uint32(P7))
*_i32(a,uint32(P8)+20)=6
ap0= *_i32(a,uint32(P8))
m.T0[ap0].(func(*base.Module,int32))(m,P7)
a=m.M
ap1=m.ExcPending
if ap1!=0{goto a
}
goto dQ
dR:cq=kW
t9=kX
ua=kY
Qn=gi
goto dV
dT:aA=int32(int64(t5<<(uint(t3)%32))|int64(int32(uint32(P9)>>(uint(0-pI)%32))))
k0=int32(uint32(aA)>>24)
*_u8(a,uint32(cp))=uint8(k0)
if aA&(-16843010-aA)&-2139062144!=0{goto B7
}
*_u8(a,uint32(cp)+3)=uint8(aA)
aqa=int32(uint32(aA)>>8)
*_u8(a,uint32(cp)+2)=uint8(aqa)
aqb=int32(uint32(aA)>>16)
*_u8(a,uint32(cp)+1)=uint8(aqb)
Ql=cp+4
B8:aqc= *_i32(a,uint32(b)+960)
t6=Ql
t7=aqc
t8=pI+32
goto dU
B7:ap2=0
*_u8(a,uint32(cp)+1)=uint8(ap2)
ap3=base.B2i32(k0==255)
if k0==255{goto B9
}
Qb=2
Ca:ap4=0
*_u8(a,uint32(cp+Qb))=uint8(ap4)
if k0==255{goto Cb
}
Qc=1
Cc:ap5=int32(uint32(aA)>>16)
*_u8(a,uint32(cp+Qc))=uint8(ap5)
if k0==255{goto Cd
}
Qd=cp+1
Ce:Qe=16711680
if aA&Qe==Qe{goto Cf
}
Qf=1
Cg:gj=Qd+Qf
ap6=0
*_u8(a,uint32(gj)+1)=uint8(ap6)
ap7=int32(uint32(aA)>>8)
*_u8(a,uint32(gj))=uint8(ap7)
ed=65280
ap8=base.B2i32(aA&ed==ed)
if aA&ed==ed{goto Ch
}
Qg=1
Ci: *_u8(a,uint32(gj+Qg))=uint8(aA)
if aA&ed==ed{goto Cj
}
Qh=2
Ck:ap9=0
*_u8(a,uint32(gj+Qh))=uint8(ap9)
if aA&ed==ed{goto Cl
}
Qi=gj+1
Cm:Qj=255
if aA&Qj==Qj{goto Cn
}
Qk=1
Co:Ql=Qi+Qk
goto B8
B9:Qb=3
goto Ca
Cb:Qc=2
goto Cc
Cd:Qd=cp+2
goto Ce
Cf:Qf=2
goto Cg
Ch:Qg=2
goto Ci
Cj:Qh=3
goto Ck
Cl:Qi=gj+2
goto Cm
Cn:Qk=2
goto Co
dW:aB=int32(int64(ua<<(uint(t9)%32))|int64(ub>>(uint(0-pJ)%32)))
k1=int32(uint32(aB)>>24)
*_u8(a,uint32(cq))=uint8(k1)
if aB&(-16843010-aB)&-2139062144!=0{goto Cp
}
*_u8(a,uint32(cq)+3)=uint8(aB)
aqn=int32(uint32(aB)>>8)
*_u8(a,uint32(cq)+2)=uint8(aqn)
aqo=int32(uint32(aB)>>16)
*_u8(a,uint32(cq)+1)=uint8(aqo)
QB=cq+4
Cq:k2=QB
k3=pJ+32
k4=ub
gl=0
goto G
Cp:aqf=0
*_u8(a,uint32(cq)+1)=uint8(aqf)
aqg=base.B2i32(k1==255)
if k1==255{goto Cr
}
Qr=2
Cs:aqh=0
*_u8(a,uint32(cq+Qr))=uint8(aqh)
if k1==255{goto Ct
}
Qs=1
Cu:aqi=int32(uint32(aB)>>16)
*_u8(a,uint32(cq+Qs))=uint8(aqi)
if k1==255{goto Cv
}
Qt=cq+1
Cw:Qu=16711680
if aB&Qu==Qu{goto Cx
}
Qv=1
Cy:gk=Qt+Qv
aqj=0
*_u8(a,uint32(gk)+1)=uint8(aqj)
aqk=int32(uint32(aB)>>8)
*_u8(a,uint32(gk))=uint8(aqk)
ee=65280
aql=base.B2i32(aB&ee==ee)
if aB&ee==ee{goto Cz
}
Qw=1
CA: *_u8(a,uint32(gk+Qw))=uint8(aB)
if aB&ee==ee{goto CB
}
Qx=2
CC:aqm=0
*_u8(a,uint32(gk+Qx))=uint8(aqm)
if aB&ee==ee{goto CD
}
Qy=gk+1
CE:Qz=255
if aB&Qz==Qz{goto CF
}
QA=1
CG:QB=Qy+QA
goto Cq
Cr:Qr=3
goto Cs
Ct:Qs=2
goto Cu
Cv:Qt=cq+2
goto Cw
Cx:Qv=2
goto Cy
Cz:Qw=2
goto CA
CB:Qx=3
goto CC
CD:Qy=gk+2
goto CE
CF:QA=2
goto CG
dX:QC= *_i32(a,uint32(c)+32)
QD= *_i32(a,uint32(QC))
*_i32(a,uint32(QD)+20)=6
aqp= *_i32(a,uint32(QD))
m.T0[aqp].(func(*base.Module,int32))(m,QC)
a=m.M
aqq=m.ExcPending
if aqq!=0{goto a
}
goto dY
dZ:cs=k2
uj=k3
uk=k4
QS=gl
goto d3
d1:aC=int32(int64(uf<<(uint(ud)%32))|int64(int32(uint32(QE)>>(uint(0-pL)%32))))
k6=int32(uint32(aC)>>24)
*_u8(a,uint32(cr))=uint8(k6)
if aC&(-16843010-aC)&-2139062144!=0{goto CH
}
*_u8(a,uint32(cr)+3)=uint8(aC)
aqz=int32(uint32(aC)>>8)
*_u8(a,uint32(cr)+2)=uint8(aqz)
aqA=int32(uint32(aC)>>16)
*_u8(a,uint32(cr)+1)=uint8(aqA)
QQ=cr+4
CI:aqB= *_i32(a,uint32(b)+960)
ug=QQ
uh=aqB
ui=pL+32
goto d2
CH:aqr=0
*_u8(a,uint32(cr)+1)=uint8(aqr)
aqs=base.B2i32(k6==255)
if k6==255{goto CJ
}
QG=2
CK:aqt=0
*_u8(a,uint32(cr+QG))=uint8(aqt)
if k6==255{goto CL
}
QH=1
CM:aqu=int32(uint32(aC)>>16)
*_u8(a,uint32(cr+QH))=uint8(aqu)
if k6==255{goto CN
}
QI=cr+1
CO:QJ=16711680
if aC&QJ==QJ{goto CP
}
QK=1
CQ:gm=QI+QK
aqv=0
*_u8(a,uint32(gm)+1)=uint8(aqv)
aqw=int32(uint32(aC)>>8)
*_u8(a,uint32(gm))=uint8(aqw)
ef=65280
aqx=base.B2i32(aC&ef==ef)
if aC&ef==ef{goto CR
}
QL=1
CS: *_u8(a,uint32(gm+QL))=uint8(aC)
if aC&ef==ef{goto CT
}
QM=2
CU:aqy=0
*_u8(a,uint32(gm+QM))=uint8(aqy)
if aC&ef==ef{goto CV
}
QN=gm+1
CW:QO=255
if aC&QO==QO{goto CX
}
QP=1
CY:QQ=QN+QP
goto CI
CJ:QG=3
goto CK
CL:QH=2
goto CM
CN:QI=cr+2
goto CO
CP:QK=2
goto CQ
CR:QL=2
goto CS
CT:QM=3
goto CU
CV:QN=gm+2
goto CW
CX:QP=2
goto CY
d4:aD=int32(int64(uk<<(uint(uj)%32))|int64(ul>>(uint(0-pM)%32)))
k7=int32(uint32(aD)>>24)
*_u8(a,uint32(cs))=uint8(k7)
if aD&(-16843010-aD)&-2139062144!=0{goto CZ
}
*_u8(a,uint32(cs)+3)=uint8(aD)
aqM=int32(uint32(aD)>>8)
*_u8(a,uint32(cs)+2)=uint8(aqM)
aqN=int32(uint32(aD)>>16)
*_u8(a,uint32(cs)+1)=uint8(aqN)
Q6=cs+4
C0:k8=Q6
k9=pM+32
la=ul
gp=0
goto H
CZ:aqE=0
*_u8(a,uint32(cs)+1)=uint8(aqE)
aqF=base.B2i32(k7==255)
if k7==255{goto C1
}
QW=2
C2:aqG=0
*_u8(a,uint32(cs+QW))=uint8(aqG)
if k7==255{goto C3
}
QX=1
C4:aqH=int32(uint32(aD)>>16)
*_u8(a,uint32(cs+QX))=uint8(aqH)
if k7==255{goto C5
}
QY=cs+1
C6:QZ=16711680
if aD&QZ==QZ{goto C7
}
Q0=1
C8:gn=QY+Q0
aqI=0
*_u8(a,uint32(gn)+1)=uint8(aqI)
aqJ=int32(uint32(aD)>>8)
*_u8(a,uint32(gn))=uint8(aqJ)
eg=65280
aqK=base.B2i32(aD&eg==eg)
if aD&eg==eg{goto C9
}
Q1=1
Da: *_u8(a,uint32(gn+Q1))=uint8(aD)
if aD&eg==eg{goto Db
}
Q2=2
Dc:aqL=0
*_u8(a,uint32(gn+Q2))=uint8(aqL)
if aD&eg==eg{goto Dd
}
Q3=gn+1
De:Q4=255
if aD&Q4==Q4{goto Df
}
Q5=1
Dg:Q6=Q3+Q5
goto C0
C1:QW=3
goto C2
C3:QX=2
goto C4
C5:QY=cs+2
goto C6
C7:Q0=2
goto C8
C9:Q1=2
goto Da
Db:Q2=3
goto Dc
Dd:Q3=gn+2
goto De
Df:Q5=2
goto Dg
d5:Q7= *_i32(a,uint32(c)+32)
Q8= *_i32(a,uint32(Q7))
*_i32(a,uint32(Q8)+20)=6
aqO= *_i32(a,uint32(Q8))
m.T0[aqO].(func(*base.Module,int32))(m,Q7)
a=m.M
aqP=m.ExcPending
if aqP!=0{goto a
}
goto d6
d7:cu=k8
ut=k9
uu=la
Rn=gp
goto eb
d9:aE=int32(int64(up<<(uint(un)%32))|int64(int32(uint32(Q9)>>(uint(0-pO)%32))))
lc=int32(uint32(aE)>>24)
*_u8(a,uint32(ct))=uint8(lc)
if aE&(-16843010-aE)&-2139062144!=0{goto Dh
}
*_u8(a,uint32(ct)+3)=uint8(aE)
aqY=int32(uint32(aE)>>8)
*_u8(a,uint32(ct)+2)=uint8(aqY)
aqZ=int32(uint32(aE)>>16)
*_u8(a,uint32(ct)+1)=uint8(aqZ)
Rl=ct+4
Di:aq0= *_i32(a,uint32(b)+960)
uq=Rl
ur=aq0
us=pO+32
goto ea
Dh:aqQ=0
*_u8(a,uint32(ct)+1)=uint8(aqQ)
aqR=base.B2i32(lc==255)
if lc==255{goto Dj
}
Rb=2
Dk:aqS=0
*_u8(a,uint32(ct+Rb))=uint8(aqS)
if lc==255{goto Dl
}
Rc=1
Dm:aqT=int32(uint32(aE)>>16)
*_u8(a,uint32(ct+Rc))=uint8(aqT)
if lc==255{goto Dn
}
Rd=ct+1
Do:Re=16711680
if aE&Re==Re{goto Dp
}
Rf=1
Dq:gq=Rd+Rf
aqU=0
*_u8(a,uint32(gq)+1)=uint8(aqU)
aqV=int32(uint32(aE)>>8)
*_u8(a,uint32(gq))=uint8(aqV)
eh=65280
aqW=base.B2i32(aE&eh==eh)
if aE&eh==eh{goto Dr
}
Rg=1
Ds: *_u8(a,uint32(gq+Rg))=uint8(aE)
if aE&eh==eh{goto Dt
}
Rh=2
Du:aqX=0
*_u8(a,uint32(gq+Rh))=uint8(aqX)
if aE&eh==eh{goto Dv
}
Ri=gq+1
Dw:Rj=255
if aE&Rj==Rj{goto Dx
}
Rk=1
Dy:Rl=Ri+Rk
goto Di
Dj:Rb=3
goto Dk
Dl:Rc=2
goto Dm
Dn:Rd=ct+2
goto Do
Dp:Rf=2
goto Dq
Dr:Rg=2
goto Ds
Dt:Rh=3
goto Du
Dv:Ri=gq+2
goto Dw
Dx:Rk=2
goto Dy
ec:aF=int32(int64(uu<<(uint(ut)%32))|int64(uv>>(uint(0-pP)%32)))
ld=int32(uint32(aF)>>24)
*_u8(a,uint32(cu))=uint8(ld)
if aF&(-16843010-aF)&-2139062144!=0{goto Dz
}
*_u8(a,uint32(cu)+3)=uint8(aF)
arb=int32(uint32(aF)>>8)
*_u8(a,uint32(cu)+2)=uint8(arb)
arc=int32(uint32(aF)>>16)
*_u8(a,uint32(cu)+1)=uint8(arc)
RB=cu+4
DA:le=RB
lf=pP+32
lg=uv
gs=0
goto I
Dz:aq3=0
*_u8(a,uint32(cu)+1)=uint8(aq3)
aq4=base.B2i32(ld==255)
if ld==255{goto DB
}
Rr=2
DC:aq5=0
*_u8(a,uint32(cu+Rr))=uint8(aq5)
if ld==255{goto DD
}
Rs=1
DE:aq6=int32(uint32(aF)>>16)
*_u8(a,uint32(cu+Rs))=uint8(aq6)
if ld==255{goto DF
}
Rt=cu+1
DG:Ru=16711680
if aF&Ru==Ru{goto DH
}
Rv=1
DI:gr=Rt+Rv
aq7=0
*_u8(a,uint32(gr)+1)=uint8(aq7)
aq8=int32(uint32(aF)>>8)
*_u8(a,uint32(gr))=uint8(aq8)
ei=65280
aq9=base.B2i32(aF&ei==ei)
if aF&ei==ei{goto DJ
}
Rw=1
DK: *_u8(a,uint32(gr+Rw))=uint8(aF)
if aF&ei==ei{goto DL
}
Rx=2
DM:ara=0
*_u8(a,uint32(gr+Rx))=uint8(ara)
if aF&ei==ei{goto DN
}
Ry=gr+1
DO:Rz=255
if aF&Rz==Rz{goto DP
}
RA=1
DQ:RB=Ry+RA
goto DA
DB:Rr=3
goto DC
DD:Rs=2
goto DE
DF:Rt=cu+2
goto DG
DH:Rv=2
goto DI
DJ:Rw=2
goto DK
DL:Rx=3
goto DM
DN:Ry=gr+2
goto DO
DP:RA=2
goto DQ
ed:RC= *_i32(a,uint32(c)+32)
RD= *_i32(a,uint32(RC))
*_i32(a,uint32(RD)+20)=6
ard= *_i32(a,uint32(RD))
m.T0[ard].(func(*base.Module,int32))(m,RC)
a=m.M
are=m.ExcPending
if are!=0{goto a
}
goto ee
ef:cw=le
uD=lf
uE=lg
RS=gs
goto ej
eh:aG=int32(int64(uz<<(uint(ux)%32))|int64(int32(uint32(RE)>>(uint(0-pR)%32))))
li=int32(uint32(aG)>>24)
*_u8(a,uint32(cv))=uint8(li)
if aG&(-16843010-aG)&-2139062144!=0{goto DR
}
*_u8(a,uint32(cv)+3)=uint8(aG)
arn=int32(uint32(aG)>>8)
*_u8(a,uint32(cv)+2)=uint8(arn)
aro=int32(uint32(aG)>>16)
*_u8(a,uint32(cv)+1)=uint8(aro)
RQ=cv+4
DS:arp= *_i32(a,uint32(b)+960)
uA=RQ
uB=arp
uC=pR+32
goto ei
DR:arf=0
*_u8(a,uint32(cv)+1)=uint8(arf)
arg=base.B2i32(li==255)
if li==255{goto DT
}
RG=2
DU:arh=0
*_u8(a,uint32(cv+RG))=uint8(arh)
if li==255{goto DV
}
RH=1
DW:ari=int32(uint32(aG)>>16)
*_u8(a,uint32(cv+RH))=uint8(ari)
if li==255{goto DX
}
RI=cv+1
DY:RJ=16711680
if aG&RJ==RJ{goto DZ
}
RK=1
D0:gt=RI+RK
arj=0
*_u8(a,uint32(gt)+1)=uint8(arj)
ark=int32(uint32(aG)>>8)
*_u8(a,uint32(gt))=uint8(ark)
ej=65280
arl=base.B2i32(aG&ej==ej)
if aG&ej==ej{goto D1
}
RL=1
D2: *_u8(a,uint32(gt+RL))=uint8(aG)
if aG&ej==ej{goto D3
}
RM=2
D4:arm=0
*_u8(a,uint32(gt+RM))=uint8(arm)
if aG&ej==ej{goto D5
}
RN=gt+1
D6:RO=255
if aG&RO==RO{goto D7
}
RP=1
D8:RQ=RN+RP
goto DS
DT:RG=3
goto DU
DV:RH=2
goto DW
DX:RI=cv+2
goto DY
DZ:RK=2
goto D0
D1:RL=2
goto D2
D3:RM=3
goto D4
D5:RN=gt+2
goto D6
D7:RP=2
goto D8
ek:aH=int32(int64(uE<<(uint(uD)%32))|int64(uF>>(uint(0-pS)%32)))
lj=int32(uint32(aH)>>24)
*_u8(a,uint32(cw))=uint8(lj)
if aH&(-16843010-aH)&-2139062144!=0{goto D9
}
*_u8(a,uint32(cw)+3)=uint8(aH)
arA=int32(uint32(aH)>>8)
*_u8(a,uint32(cw)+2)=uint8(arA)
arB=int32(uint32(aH)>>16)
*_u8(a,uint32(cw)+1)=uint8(arB)
R6=cw+4
Ea:lk=R6
ll=pS+32
lm=uF
gv=0
goto J
D9:ars=0
*_u8(a,uint32(cw)+1)=uint8(ars)
art=base.B2i32(lj==255)
if lj==255{goto Eb
}
RW=2
Ec:aru=0
*_u8(a,uint32(cw+RW))=uint8(aru)
if lj==255{goto Ed
}
RX=1
Ee:arv=int32(uint32(aH)>>16)
*_u8(a,uint32(cw+RX))=uint8(arv)
if lj==255{goto Ef
}
RY=cw+1
Eg:RZ=16711680
if aH&RZ==RZ{goto Eh
}
R0=1
Ei:gu=RY+R0
arw=0
*_u8(a,uint32(gu)+1)=uint8(arw)
arx=int32(uint32(aH)>>8)
*_u8(a,uint32(gu))=uint8(arx)
ek=65280
ary=base.B2i32(aH&ek==ek)
if aH&ek==ek{goto Ej
}
R1=1
Ek: *_u8(a,uint32(gu+R1))=uint8(aH)
if aH&ek==ek{goto El
}
R2=2
Em:arz=0
*_u8(a,uint32(gu+R2))=uint8(arz)
if aH&ek==ek{goto En
}
R3=gu+1
Eo:R4=255
if aH&R4==R4{goto Ep
}
R5=1
Eq:R6=R3+R5
goto Ea
Eb:RW=3
goto Ec
Ed:RX=2
goto Ee
Ef:RY=cw+2
goto Eg
Eh:R0=2
goto Ei
Ej:R1=2
goto Ek
El:R2=3
goto Em
En:R3=gu+2
goto Eo
Ep:R5=2
goto Eq
el:R7= *_i32(a,uint32(c)+32)
R8= *_i32(a,uint32(R7))
*_i32(a,uint32(R8)+20)=6
arC= *_i32(a,uint32(R8))
m.T0[arC].(func(*base.Module,int32))(m,R7)
a=m.M
arD=m.ExcPending
if arD!=0{goto a
}
goto em
en:cy=lk
uN=ll
uO=lm
Sn=gv
goto er
ep:aI=int32(int64(uJ<<(uint(uH)%32))|int64(int32(uint32(R9)>>(uint(0-pU)%32))))
lo=int32(uint32(aI)>>24)
*_u8(a,uint32(cx))=uint8(lo)
if aI&(-16843010-aI)&-2139062144!=0{goto Er
}
*_u8(a,uint32(cx)+3)=uint8(aI)
arM=int32(uint32(aI)>>8)
*_u8(a,uint32(cx)+2)=uint8(arM)
arN=int32(uint32(aI)>>16)
*_u8(a,uint32(cx)+1)=uint8(arN)
Sl=cx+4
Es:arO= *_i32(a,uint32(b)+960)
uK=Sl
uL=arO
uM=pU+32
goto eq
Er:arE=0
*_u8(a,uint32(cx)+1)=uint8(arE)
arF=base.B2i32(lo==255)
if lo==255{goto Et
}
Sb=2
Eu:arG=0
*_u8(a,uint32(cx+Sb))=uint8(arG)
if lo==255{goto Ev
}
Sc=1
Ew:arH=int32(uint32(aI)>>16)
*_u8(a,uint32(cx+Sc))=uint8(arH)
if lo==255{goto Ex
}
Sd=cx+1
Ey:Se=16711680
if aI&Se==Se{goto Ez
}
Sf=1
EA:gw=Sd+Sf
arI=0
*_u8(a,uint32(gw)+1)=uint8(arI)
arJ=int32(uint32(aI)>>8)
*_u8(a,uint32(gw))=uint8(arJ)
el=65280
arK=base.B2i32(aI&el==el)
if aI&el==el{goto EB
}
Sg=1
EC: *_u8(a,uint32(gw+Sg))=uint8(aI)
if aI&el==el{goto ED
}
Sh=2
EE:arL=0
*_u8(a,uint32(gw+Sh))=uint8(arL)
if aI&el==el{goto EF
}
Si=gw+1
EG:Sj=255
if aI&Sj==Sj{goto EH
}
Sk=1
EI:Sl=Si+Sk
goto Es
Et:Sb=3
goto Eu
Ev:Sc=2
goto Ew
Ex:Sd=cx+2
goto Ey
Ez:Sf=2
goto EA
EB:Sg=2
goto EC
ED:Sh=3
goto EE
EF:Si=gw+2
goto EG
EH:Sk=2
goto EI
es:aJ=int32(int64(uO<<(uint(uN)%32))|int64(uP>>(uint(0-pV)%32)))
lp=int32(uint32(aJ)>>24)
*_u8(a,uint32(cy))=uint8(lp)
if aJ&(-16843010-aJ)&-2139062144!=0{goto EJ
}
*_u8(a,uint32(cy)+3)=uint8(aJ)
arZ=int32(uint32(aJ)>>8)
*_u8(a,uint32(cy)+2)=uint8(arZ)
ar0=int32(uint32(aJ)>>16)
*_u8(a,uint32(cy)+1)=uint8(ar0)
SB=cy+4
EK:lq=SB
lr=pV+32
ls=uP
gy=0
goto K
EJ:arR=0
*_u8(a,uint32(cy)+1)=uint8(arR)
arS=base.B2i32(lp==255)
if lp==255{goto EL
}
Sr=2
EM:arT=0
*_u8(a,uint32(cy+Sr))=uint8(arT)
if lp==255{goto EN
}
Ss=1
EO:arU=int32(uint32(aJ)>>16)
*_u8(a,uint32(cy+Ss))=uint8(arU)
if lp==255{goto EP
}
St=cy+1
EQ:Su=16711680
if aJ&Su==Su{goto ER
}
Sv=1
ES:gx=St+Sv
arV=0
*_u8(a,uint32(gx)+1)=uint8(arV)
arW=int32(uint32(aJ)>>8)
*_u8(a,uint32(gx))=uint8(arW)
em=65280
arX=base.B2i32(aJ&em==em)
if aJ&em==em{goto ET
}
Sw=1
EU: *_u8(a,uint32(gx+Sw))=uint8(aJ)
if aJ&em==em{goto EV
}
Sx=2
EW:arY=0
*_u8(a,uint32(gx+Sx))=uint8(arY)
if aJ&em==em{goto EX
}
Sy=gx+1
EY:Sz=255
if aJ&Sz==Sz{goto EZ
}
SA=1
E0:SB=Sy+SA
goto EK
EL:Sr=3
goto EM
EN:Ss=2
goto EO
EP:St=cy+2
goto EQ
ER:Sv=2
goto ES
ET:Sw=2
goto EU
EV:Sx=3
goto EW
EX:Sy=gx+2
goto EY
EZ:SA=2
goto E0
et:SC= *_i32(a,uint32(c)+32)
SD= *_i32(a,uint32(SC))
*_i32(a,uint32(SD)+20)=6
ar1= *_i32(a,uint32(SD))
m.T0[ar1].(func(*base.Module,int32))(m,SC)
a=m.M
ar2=m.ExcPending
if ar2!=0{goto a
}
goto eu
ev:cA=lq
uX=lr
uY=ls
SS=gy
goto ez
ex:aK=int32(int64(uT<<(uint(uR)%32))|int64(int32(uint32(SE)>>(uint(0-pX)%32))))
lu=int32(uint32(aK)>>24)
*_u8(a,uint32(cz))=uint8(lu)
if aK&(-16843010-aK)&-2139062144!=0{goto E1
}
*_u8(a,uint32(cz)+3)=uint8(aK)
asb=int32(uint32(aK)>>8)
*_u8(a,uint32(cz)+2)=uint8(asb)
asc=int32(uint32(aK)>>16)
*_u8(a,uint32(cz)+1)=uint8(asc)
SQ=cz+4
E2:asd= *_i32(a,uint32(b)+960)
uU=SQ
uV=asd
uW=pX+32
goto ey
E1:ar3=0
*_u8(a,uint32(cz)+1)=uint8(ar3)
ar4=base.B2i32(lu==255)
if lu==255{goto E3
}
SG=2
E4:ar5=0
*_u8(a,uint32(cz+SG))=uint8(ar5)
if lu==255{goto E5
}
SH=1
E6:ar6=int32(uint32(aK)>>16)
*_u8(a,uint32(cz+SH))=uint8(ar6)
if lu==255{goto E7
}
SI=cz+1
E8:SJ=16711680
if aK&SJ==SJ{goto E9
}
SK=1
Fa:gz=SI+SK
ar7=0
*_u8(a,uint32(gz)+1)=uint8(ar7)
ar8=int32(uint32(aK)>>8)
*_u8(a,uint32(gz))=uint8(ar8)
en=65280
ar9=base.B2i32(aK&en==en)
if aK&en==en{goto Fb
}
SL=1
Fc: *_u8(a,uint32(gz+SL))=uint8(aK)
if aK&en==en{goto Fd
}
SM=2
Fe:asa=0
*_u8(a,uint32(gz+SM))=uint8(asa)
if aK&en==en{goto Ff
}
SN=gz+1
Fg:SO=255
if aK&SO==SO{goto Fh
}
SP=1
Fi:SQ=SN+SP
goto E2
E3:SG=3
goto E4
E5:SH=2
goto E6
E7:SI=cz+2
goto E8
E9:SK=2
goto Fa
Fb:SL=2
goto Fc
Fd:SM=3
goto Fe
Ff:SN=gz+2
goto Fg
Fh:SP=2
goto Fi
eA:aL=int32(int64(uY<<(uint(uX)%32))|int64(uZ>>(uint(0-pY)%32)))
lv=int32(uint32(aL)>>24)
*_u8(a,uint32(cA))=uint8(lv)
if aL&(-16843010-aL)&-2139062144!=0{goto Fj
}
*_u8(a,uint32(cA)+3)=uint8(aL)
aso=int32(uint32(aL)>>8)
*_u8(a,uint32(cA)+2)=uint8(aso)
asp=int32(uint32(aL)>>16)
*_u8(a,uint32(cA)+1)=uint8(asp)
S6=cA+4
Fk:lw=S6
lx=pY+32
ly=uZ
gB=0
goto L
Fj:asg=0
*_u8(a,uint32(cA)+1)=uint8(asg)
ash=base.B2i32(lv==255)
if lv==255{goto Fl
}
SW=2
Fm:asi=0
*_u8(a,uint32(cA+SW))=uint8(asi)
if lv==255{goto Fn
}
SX=1
Fo:asj=int32(uint32(aL)>>16)
*_u8(a,uint32(cA+SX))=uint8(asj)
if lv==255{goto Fp
}
SY=cA+1
Fq:SZ=16711680
if aL&SZ==SZ{goto Fr
}
S0=1
Fs:gA=SY+S0
ask=0
*_u8(a,uint32(gA)+1)=uint8(ask)
asl=int32(uint32(aL)>>8)
*_u8(a,uint32(gA))=uint8(asl)
eo=65280
asm=base.B2i32(aL&eo==eo)
if aL&eo==eo{goto Ft
}
S1=1
Fu: *_u8(a,uint32(gA+S1))=uint8(aL)
if aL&eo==eo{goto Fv
}
S2=2
Fw:asn=0
*_u8(a,uint32(gA+S2))=uint8(asn)
if aL&eo==eo{goto Fx
}
S3=gA+1
Fy:S4=255
if aL&S4==S4{goto Fz
}
S5=1
FA:S6=S3+S5
goto Fk
Fl:SW=3
goto Fm
Fn:SX=2
goto Fo
Fp:SY=cA+2
goto Fq
Fr:S0=2
goto Fs
Ft:S1=2
goto Fu
Fv:S2=3
goto Fw
Fx:S3=gA+2
goto Fy
Fz:S5=2
goto FA
eB:S7= *_i32(a,uint32(c)+32)
S8= *_i32(a,uint32(S7))
*_i32(a,uint32(S8)+20)=6
asq= *_i32(a,uint32(S8))
m.T0[asq].(func(*base.Module,int32))(m,S7)
a=m.M
asr=m.ExcPending
if asr!=0{goto a
}
goto eC
eD:cC=lw
u7=lx
u8=ly
Tn=gB
goto eH
eF:aM=int32(int64(u3<<(uint(u1)%32))|int64(int32(uint32(S9)>>(uint(0-p0)%32))))
lA=int32(uint32(aM)>>24)
*_u8(a,uint32(cB))=uint8(lA)
if aM&(-16843010-aM)&-2139062144!=0{goto FB
}
*_u8(a,uint32(cB)+3)=uint8(aM)
asA=int32(uint32(aM)>>8)
*_u8(a,uint32(cB)+2)=uint8(asA)
asB=int32(uint32(aM)>>16)
*_u8(a,uint32(cB)+1)=uint8(asB)
Tl=cB+4
FC:asC= *_i32(a,uint32(b)+960)
u4=Tl
u5=asC
u6=p0+32
goto eG
FB:ass=0
*_u8(a,uint32(cB)+1)=uint8(ass)
ast=base.B2i32(lA==255)
if lA==255{goto FD
}
Tb=2
FE:asu=0
*_u8(a,uint32(cB+Tb))=uint8(asu)
if lA==255{goto FF
}
Tc=1
FG:asv=int32(uint32(aM)>>16)
*_u8(a,uint32(cB+Tc))=uint8(asv)
if lA==255{goto FH
}
Td=cB+1
FI:Te=16711680
if aM&Te==Te{goto FJ
}
Tf=1
FK:gC=Td+Tf
asw=0
*_u8(a,uint32(gC)+1)=uint8(asw)
asx=int32(uint32(aM)>>8)
*_u8(a,uint32(gC))=uint8(asx)
ep=65280
asy=base.B2i32(aM&ep==ep)
if aM&ep==ep{goto FL
}
Tg=1
FM: *_u8(a,uint32(gC+Tg))=uint8(aM)
if aM&ep==ep{goto FN
}
Th=2
FO:asz=0
*_u8(a,uint32(gC+Th))=uint8(asz)
if aM&ep==ep{goto FP
}
Ti=gC+1
FQ:Tj=255
if aM&Tj==Tj{goto FR
}
Tk=1
FS:Tl=Ti+Tk
goto FC
FD:Tb=3
goto FE
FF:Tc=2
goto FG
FH:Td=cB+2
goto FI
FJ:Tf=2
goto FK
FL:Tg=2
goto FM
FN:Th=3
goto FO
FP:Ti=gC+2
goto FQ
FR:Tk=2
goto FS
eI:aN=int32(int64(u8<<(uint(u7)%32))|int64(u9>>(uint(0-p1)%32)))
lB=int32(uint32(aN)>>24)
*_u8(a,uint32(cC))=uint8(lB)
if aN&(-16843010-aN)&-2139062144!=0{goto FT
}
*_u8(a,uint32(cC)+3)=uint8(aN)
asN=int32(uint32(aN)>>8)
*_u8(a,uint32(cC)+2)=uint8(asN)
asO=int32(uint32(aN)>>16)
*_u8(a,uint32(cC)+1)=uint8(asO)
TB=cC+4
FU:lC=TB
lD=p1+32
lE=u9
gE=0
goto M
FT:asF=0
*_u8(a,uint32(cC)+1)=uint8(asF)
asG=base.B2i32(lB==255)
if lB==255{goto FV
}
Tr=2
FW:asH=0
*_u8(a,uint32(cC+Tr))=uint8(asH)
if lB==255{goto FX
}
Ts=1
FY:asI=int32(uint32(aN)>>16)
*_u8(a,uint32(cC+Ts))=uint8(asI)
if lB==255{goto FZ
}
Tt=cC+1
F0:Tu=16711680
if aN&Tu==Tu{goto F1
}
Tv=1
F2:gD=Tt+Tv
asJ=0
*_u8(a,uint32(gD)+1)=uint8(asJ)
asK=int32(uint32(aN)>>8)
*_u8(a,uint32(gD))=uint8(asK)
eq=65280
asL=base.B2i32(aN&eq==eq)
if aN&eq==eq{goto F3
}
Tw=1
F4: *_u8(a,uint32(gD+Tw))=uint8(aN)
if aN&eq==eq{goto F5
}
Tx=2
F6:asM=0
*_u8(a,uint32(gD+Tx))=uint8(asM)
if aN&eq==eq{goto F7
}
Ty=gD+1
F8:Tz=255
if aN&Tz==Tz{goto F9
}
TA=1
Ga:TB=Ty+TA
goto FU
FV:Tr=3
goto FW
FX:Ts=2
goto FY
FZ:Tt=cC+2
goto F0
F1:Tv=2
goto F2
F3:Tw=2
goto F4
F5:Tx=3
goto F6
F7:Ty=gD+2
goto F8
F9:TA=2
goto Ga
eJ:TC= *_i32(a,uint32(c)+32)
TD= *_i32(a,uint32(TC))
*_i32(a,uint32(TD)+20)=6
asP= *_i32(a,uint32(TD))
m.T0[asP].(func(*base.Module,int32))(m,TC)
a=m.M
asQ=m.ExcPending
if asQ!=0{goto a
}
goto eK
eL:cE=lC
vh=lD
vi=lE
TS=gE
goto eP
eN:aO=int32(int64(vd<<(uint(vb)%32))|int64(int32(uint32(TE)>>(uint(0-p3)%32))))
lG=int32(uint32(aO)>>24)
*_u8(a,uint32(cD))=uint8(lG)
if aO&(-16843010-aO)&-2139062144!=0{goto Gb
}
*_u8(a,uint32(cD)+3)=uint8(aO)
asZ=int32(uint32(aO)>>8)
*_u8(a,uint32(cD)+2)=uint8(asZ)
as0=int32(uint32(aO)>>16)
*_u8(a,uint32(cD)+1)=uint8(as0)
TQ=cD+4
Gc:as1= *_i32(a,uint32(b)+960)
ve=TQ
vf=as1
vg=p3+32
goto eO
Gb:asR=0
*_u8(a,uint32(cD)+1)=uint8(asR)
asS=base.B2i32(lG==255)
if lG==255{goto Gd
}
TG=2
Ge:asT=0
*_u8(a,uint32(cD+TG))=uint8(asT)
if lG==255{goto Gf
}
TH=1
Gg:asU=int32(uint32(aO)>>16)
*_u8(a,uint32(cD+TH))=uint8(asU)
if lG==255{goto Gh
}
TI=cD+1
Gi:TJ=16711680
if aO&TJ==TJ{goto Gj
}
TK=1
Gk:gF=TI+TK
asV=0
*_u8(a,uint32(gF)+1)=uint8(asV)
asW=int32(uint32(aO)>>8)
*_u8(a,uint32(gF))=uint8(asW)
er=65280
asX=base.B2i32(aO&er==er)
if aO&er==er{goto Gl
}
TL=1
Gm: *_u8(a,uint32(gF+TL))=uint8(aO)
if aO&er==er{goto Gn
}
TM=2
Go:asY=0
*_u8(a,uint32(gF+TM))=uint8(asY)
if aO&er==er{goto Gp
}
TN=gF+1
Gq:TO=255
if aO&TO==TO{goto Gr
}
TP=1
Gs:TQ=TN+TP
goto Gc
Gd:TG=3
goto Ge
Gf:TH=2
goto Gg
Gh:TI=cD+2
goto Gi
Gj:TK=2
goto Gk
Gl:TL=2
goto Gm
Gn:TM=3
goto Go
Gp:TN=gF+2
goto Gq
Gr:TP=2
goto Gs
eQ:aP=int32(int64(vi<<(uint(vh)%32))|int64(vj>>(uint(0-p4)%32)))
lH=int32(uint32(aP)>>24)
*_u8(a,uint32(cE))=uint8(lH)
if aP&(-16843010-aP)&-2139062144!=0{goto Gt
}
*_u8(a,uint32(cE)+3)=uint8(aP)
atc=int32(uint32(aP)>>8)
*_u8(a,uint32(cE)+2)=uint8(atc)
atd=int32(uint32(aP)>>16)
*_u8(a,uint32(cE)+1)=uint8(atd)
T7=cE+4
Gu:lI=T7
lJ=p4+32
lK=vj
gH=0
goto N
Gt:as4=0
*_u8(a,uint32(cE)+1)=uint8(as4)
as5=base.B2i32(lH==255)
if lH==255{goto Gv
}
TW=2
Gw:as6=0
*_u8(a,uint32(cE+TW))=uint8(as6)
if lH==255{goto Gx
}
TX=1
Gy:as7=int32(uint32(aP)>>16)
*_u8(a,uint32(cE+TX))=uint8(as7)
if lH==255{goto Gz
}
TY=cE+1
GA:TZ=16711680
if aP&TZ==TZ{goto GB
}
T1=1
GC:gG=TY+T1
as8=0
*_u8(a,uint32(gG)+1)=uint8(as8)
as9=int32(uint32(aP)>>8)
*_u8(a,uint32(gG))=uint8(as9)
es=65280
ata=base.B2i32(aP&es==es)
if aP&es==es{goto GD
}
T2=1
GE: *_u8(a,uint32(gG+T2))=uint8(aP)
if aP&es==es{goto GF
}
T3=2
GG:atb=0
*_u8(a,uint32(gG+T3))=uint8(atb)
if aP&es==es{goto GH
}
T4=gG+1
GI:T5=255
if aP&T5==T5{goto GJ
}
T6=1
GK:T7=T4+T6
goto Gu
Gv:TW=3
goto Gw
Gx:TX=2
goto Gy
Gz:TY=cE+2
goto GA
GB:T1=2
goto GC
GD:T2=2
goto GE
GF:T3=3
goto GG
GH:T4=gG+2
goto GI
GJ:T6=2
goto GK
eR:T8= *_i32(a,uint32(c)+32)
T9= *_i32(a,uint32(T8))
*_i32(a,uint32(T9)+20)=6
ate= *_i32(a,uint32(T9))
m.T0[ate].(func(*base.Module,int32))(m,T8)
a=m.M
atf=m.ExcPending
if atf!=0{goto a
}
goto eS
eT:cG=lI
vr=lJ
vs=lK
Uo=gH
goto eX
eV:aQ=int32(int64(vn<<(uint(vl)%32))|int64(int32(uint32(Ua)>>(uint(0-p6)%32))))
lM=int32(uint32(aQ)>>24)
*_u8(a,uint32(cF))=uint8(lM)
if aQ&(-16843010-aQ)&-2139062144!=0{goto GL
}
*_u8(a,uint32(cF)+3)=uint8(aQ)
ato=int32(uint32(aQ)>>8)
*_u8(a,uint32(cF)+2)=uint8(ato)
atp=int32(uint32(aQ)>>16)
*_u8(a,uint32(cF)+1)=uint8(atp)
Um=cF+4
GM:atq= *_i32(a,uint32(b)+960)
vo=Um
vp=atq
vq=p6+32
goto eW
GL:atg=0
*_u8(a,uint32(cF)+1)=uint8(atg)
ath=base.B2i32(lM==255)
if lM==255{goto GN
}
Uc=2
GO:ati=0
*_u8(a,uint32(cF+Uc))=uint8(ati)
if lM==255{goto GP
}
Ud=1
GQ:atj=int32(uint32(aQ)>>16)
*_u8(a,uint32(cF+Ud))=uint8(atj)
if lM==255{goto GR
}
Ue=cF+1
GS:Uf=16711680
if aQ&Uf==Uf{goto GT
}
Ug=1
GU:gI=Ue+Ug
atk=0
*_u8(a,uint32(gI)+1)=uint8(atk)
atl=int32(uint32(aQ)>>8)
*_u8(a,uint32(gI))=uint8(atl)
et=65280
atm=base.B2i32(aQ&et==et)
if aQ&et==et{goto GV
}
Uh=1
GW: *_u8(a,uint32(gI+Uh))=uint8(aQ)
if aQ&et==et{goto GX
}
Ui=2
GY:atn=0
*_u8(a,uint32(gI+Ui))=uint8(atn)
if aQ&et==et{goto GZ
}
Uj=gI+1
G0:Uk=255
if aQ&Uk==Uk{goto G1
}
Ul=1
G2:Um=Uj+Ul
goto GM
GN:Uc=3
goto GO
GP:Ud=2
goto GQ
GR:Ue=cF+2
goto GS
GT:Ug=2
goto GU
GV:Uh=2
goto GW
GX:Ui=3
goto GY
GZ:Uj=gI+2
goto G0
G1:Ul=2
goto G2
eY:aR=int32(int64(vs<<(uint(vr)%32))|int64(vt>>(uint(0-p7)%32)))
lN=int32(uint32(aR)>>24)
*_u8(a,uint32(cG))=uint8(lN)
if aR&(-16843010-aR)&-2139062144!=0{goto G3
}
*_u8(a,uint32(cG)+3)=uint8(aR)
atB=int32(uint32(aR)>>8)
*_u8(a,uint32(cG)+2)=uint8(atB)
atC=int32(uint32(aR)>>16)
*_u8(a,uint32(cG)+1)=uint8(atC)
UC=cG+4
G4:lO=UC
lP=p7+32
lQ=vt
gK=0
goto O
G3:att=0
*_u8(a,uint32(cG)+1)=uint8(att)
atu=base.B2i32(lN==255)
if lN==255{goto G5
}
Us=2
G6:atv=0
*_u8(a,uint32(cG+Us))=uint8(atv)
if lN==255{goto G7
}
Ut=1
G8:atw=int32(uint32(aR)>>16)
*_u8(a,uint32(cG+Ut))=uint8(atw)
if lN==255{goto G9
}
Uu=cG+1
Ha:Uv=16711680
if aR&Uv==Uv{goto Hb
}
Uw=1
Hc:gJ=Uu+Uw
atx=0
*_u8(a,uint32(gJ)+1)=uint8(atx)
aty=int32(uint32(aR)>>8)
*_u8(a,uint32(gJ))=uint8(aty)
eu=65280
atz=base.B2i32(aR&eu==eu)
if aR&eu==eu{goto Hd
}
Ux=1
He: *_u8(a,uint32(gJ+Ux))=uint8(aR)
if aR&eu==eu{goto Hf
}
Uy=2
Hg:atA=0
*_u8(a,uint32(gJ+Uy))=uint8(atA)
if aR&eu==eu{goto Hh
}
Uz=gJ+1
Hi:UA=255
if aR&UA==UA{goto Hj
}
UB=1
Hk:UC=Uz+UB
goto G4
G5:Us=3
goto G6
G7:Ut=2
goto G8
G9:Uu=cG+2
goto Ha
Hb:Uw=2
goto Hc
Hd:Ux=2
goto He
Hf:Uy=3
goto Hg
Hh:Uz=gJ+2
goto Hi
Hj:UB=2
goto Hk
eZ:UD= *_i32(a,uint32(c)+32)
UE= *_i32(a,uint32(UD))
*_i32(a,uint32(UE)+20)=6
atD= *_i32(a,uint32(UE))
m.T0[atD].(func(*base.Module,int32))(m,UD)
a=m.M
atE=m.ExcPending
if atE!=0{goto a
}
goto e0
e1:cI=lO
vB=lP
vC=lQ
UT=gK
goto e5
e3:aS=int32(int64(vx<<(uint(vv)%32))|int64(int32(uint32(UF)>>(uint(0-p9)%32))))
lS=int32(uint32(aS)>>24)
*_u8(a,uint32(cH))=uint8(lS)
if aS&(-16843010-aS)&-2139062144!=0{goto Hl
}
*_u8(a,uint32(cH)+3)=uint8(aS)
atN=int32(uint32(aS)>>8)
*_u8(a,uint32(cH)+2)=uint8(atN)
atO=int32(uint32(aS)>>16)
*_u8(a,uint32(cH)+1)=uint8(atO)
UR=cH+4
Hm:atP= *_i32(a,uint32(b)+960)
vy=UR
vz=atP
vA=p9+32
goto e4
Hl:atF=0
*_u8(a,uint32(cH)+1)=uint8(atF)
atG=base.B2i32(lS==255)
if lS==255{goto Hn
}
UH=2
Ho:atH=0
*_u8(a,uint32(cH+UH))=uint8(atH)
if lS==255{goto Hp
}
UI=1
Hq:atI=int32(uint32(aS)>>16)
*_u8(a,uint32(cH+UI))=uint8(atI)
if lS==255{goto Hr
}
UJ=cH+1
Hs:UK=16711680
if aS&UK==UK{goto Ht
}
UL=1
Hu:gL=UJ+UL
atJ=0
*_u8(a,uint32(gL)+1)=uint8(atJ)
atK=int32(uint32(aS)>>8)
*_u8(a,uint32(gL))=uint8(atK)
ev=65280
atL=base.B2i32(aS&ev==ev)
if aS&ev==ev{goto Hv
}
UM=1
Hw: *_u8(a,uint32(gL+UM))=uint8(aS)
if aS&ev==ev{goto Hx
}
UN=2
Hy:atM=0
*_u8(a,uint32(gL+UN))=uint8(atM)
if aS&ev==ev{goto Hz
}
UO=gL+1
HA:UP=255
if aS&UP==UP{goto HB
}
UQ=1
HC:UR=UO+UQ
goto Hm
Hn:UH=3
goto Ho
Hp:UI=2
goto Hq
Hr:UJ=cH+2
goto Hs
Ht:UL=2
goto Hu
Hv:UM=2
goto Hw
Hx:UN=3
goto Hy
Hz:UO=gL+2
goto HA
HB:UQ=2
goto HC
e6:aT=int32(int64(vC<<(uint(vB)%32))|int64(vD>>(uint(0-qa)%32)))
lT=int32(uint32(aT)>>24)
*_u8(a,uint32(cI))=uint8(lT)
if aT&(-16843010-aT)&-2139062144!=0{goto HD
}
*_u8(a,uint32(cI)+3)=uint8(aT)
at0=int32(uint32(aT)>>8)
*_u8(a,uint32(cI)+2)=uint8(at0)
at1=int32(uint32(aT)>>16)
*_u8(a,uint32(cI)+1)=uint8(at1)
U7=cI+4
HE:lU=U7
lV=qa+32
lW=vD
gN=0
goto P
HD:atS=0
*_u8(a,uint32(cI)+1)=uint8(atS)
atT=base.B2i32(lT==255)
if lT==255{goto HF
}
UX=2
HG:atU=0
*_u8(a,uint32(cI+UX))=uint8(atU)
if lT==255{goto HH
}
UY=1
HI:atV=int32(uint32(aT)>>16)
*_u8(a,uint32(cI+UY))=uint8(atV)
if lT==255{goto HJ
}
UZ=cI+1
HK:U0=16711680
if aT&U0==U0{goto HL
}
U1=1
HM:gM=UZ+U1
atW=0
*_u8(a,uint32(gM)+1)=uint8(atW)
atX=int32(uint32(aT)>>8)
*_u8(a,uint32(gM))=uint8(atX)
ew=65280
atY=base.B2i32(aT&ew==ew)
if aT&ew==ew{goto HN
}
U2=1
HO: *_u8(a,uint32(gM+U2))=uint8(aT)
if aT&ew==ew{goto HP
}
U3=2
HQ:atZ=0
*_u8(a,uint32(gM+U3))=uint8(atZ)
if aT&ew==ew{goto HR
}
U4=gM+1
HS:U5=255
if aT&U5==U5{goto HT
}
U6=1
HU:U7=U4+U6
goto HE
HF:UX=3
goto HG
HH:UY=2
goto HI
HJ:UZ=cI+2
goto HK
HL:U1=2
goto HM
HN:U2=2
goto HO
HP:U3=3
goto HQ
HR:U4=gM+2
goto HS
HT:U6=2
goto HU
e7:U8= *_i32(a,uint32(c)+32)
U9= *_i32(a,uint32(U8))
*_i32(a,uint32(U9)+20)=6
at2= *_i32(a,uint32(U9))
m.T0[at2].(func(*base.Module,int32))(m,U8)
a=m.M
at3=m.ExcPending
if at3!=0{goto a
}
goto e8
e9:cK=lU
vL=lV
vM=lW
Vo=gN
goto fd
fb:aU=int32(int64(vH<<(uint(vF)%32))|int64(int32(uint32(Va)>>(uint(0-qc)%32))))
lY=int32(uint32(aU)>>24)
*_u8(a,uint32(cJ))=uint8(lY)
if aU&(-16843010-aU)&-2139062144!=0{goto HV
}
*_u8(a,uint32(cJ)+3)=uint8(aU)
auc=int32(uint32(aU)>>8)
*_u8(a,uint32(cJ)+2)=uint8(auc)
aud=int32(uint32(aU)>>16)
*_u8(a,uint32(cJ)+1)=uint8(aud)
Vm=cJ+4
HW:aue= *_i32(a,uint32(b)+960)
vI=Vm
vJ=aue
vK=qc+32
goto fc
HV:at4=0
*_u8(a,uint32(cJ)+1)=uint8(at4)
at5=base.B2i32(lY==255)
if lY==255{goto HX
}
Vc=2
HY:at6=0
*_u8(a,uint32(cJ+Vc))=uint8(at6)
if lY==255{goto HZ
}
Vd=1
H0:at7=int32(uint32(aU)>>16)
*_u8(a,uint32(cJ+Vd))=uint8(at7)
if lY==255{goto H1
}
Ve=cJ+1
H2:Vf=16711680
if aU&Vf==Vf{goto H3
}
Vg=1
H4:gO=Ve+Vg
at8=0
*_u8(a,uint32(gO)+1)=uint8(at8)
at9=int32(uint32(aU)>>8)
*_u8(a,uint32(gO))=uint8(at9)
ex=65280
aua=base.B2i32(aU&ex==ex)
if aU&ex==ex{goto H5
}
Vh=1
H6: *_u8(a,uint32(gO+Vh))=uint8(aU)
if aU&ex==ex{goto H7
}
Vi=2
H8:aub=0
*_u8(a,uint32(gO+Vi))=uint8(aub)
if aU&ex==ex{goto H9
}
Vj=gO+1
Ia:Vk=255
if aU&Vk==Vk{goto Ib
}
Vl=1
Ic:Vm=Vj+Vl
goto HW
HX:Vc=3
goto HY
HZ:Vd=2
goto H0
H1:Ve=cJ+2
goto H2
H3:Vg=2
goto H4
H5:Vh=2
goto H6
H7:Vi=3
goto H8
H9:Vj=gO+2
goto Ia
Ib:Vl=2
goto Ic
fe:aV=int32(int64(vM<<(uint(vL)%32))|int64(vN>>(uint(0-qd)%32)))
lZ=int32(uint32(aV)>>24)
*_u8(a,uint32(cK))=uint8(lZ)
if aV&(-16843010-aV)&-2139062144!=0{goto Id
}
*_u8(a,uint32(cK)+3)=uint8(aV)
aup=int32(uint32(aV)>>8)
*_u8(a,uint32(cK)+2)=uint8(aup)
auq=int32(uint32(aV)>>16)
*_u8(a,uint32(cK)+1)=uint8(auq)
VC=cK+4
Ie:l2=VC
l3=qd+32
l4=vN
gQ=0
goto Q
Id:auh=0
*_u8(a,uint32(cK)+1)=uint8(auh)
aui=base.B2i32(lZ==255)
if lZ==255{goto If
}
Vs=2
Ig:auj=0
*_u8(a,uint32(cK+Vs))=uint8(auj)
if lZ==255{goto Ih
}
Vt=1
Ii:auk=int32(uint32(aV)>>16)
*_u8(a,uint32(cK+Vt))=uint8(auk)
if lZ==255{goto Ij
}
Vu=cK+1
Ik:Vv=16711680
if aV&Vv==Vv{goto Il
}
Vw=1
Im:gP=Vu+Vw
aul=0
*_u8(a,uint32(gP)+1)=uint8(aul)
aum=int32(uint32(aV)>>8)
*_u8(a,uint32(gP))=uint8(aum)
ey=65280
aun=base.B2i32(aV&ey==ey)
if aV&ey==ey{goto In
}
Vx=1
Io: *_u8(a,uint32(gP+Vx))=uint8(aV)
if aV&ey==ey{goto Ip
}
Vy=2
Iq:auo=0
*_u8(a,uint32(gP+Vy))=uint8(auo)
if aV&ey==ey{goto Ir
}
Vz=gP+1
Is:VA=255
if aV&VA==VA{goto It
}
VB=1
Iu:VC=Vz+VB
goto Ie
If:Vs=3
goto Ig
Ih:Vt=2
goto Ii
Ij:Vu=cK+2
goto Ik
Il:Vw=2
goto Im
In:Vx=2
goto Io
Ip:Vy=3
goto Iq
Ir:Vz=gP+2
goto Is
It:VB=2
goto Iu
ff:VD= *_i32(a,uint32(c)+32)
VE= *_i32(a,uint32(VD))
*_i32(a,uint32(VE)+20)=6
aur= *_i32(a,uint32(VE))
m.T0[aur].(func(*base.Module,int32))(m,VD)
a=m.M
aus=m.ExcPending
if aus!=0{goto a
}
goto fg
fh:cM=l2
vV=l3
vW=l4
VT=gQ
goto fl
fj:aW=int32(int64(vR<<(uint(vP)%32))|int64(int32(uint32(VF)>>(uint(0-qf)%32))))
l6=int32(uint32(aW)>>24)
*_u8(a,uint32(cL))=uint8(l6)
if aW&(-16843010-aW)&-2139062144!=0{goto Iv
}
*_u8(a,uint32(cL)+3)=uint8(aW)
auB=int32(uint32(aW)>>8)
*_u8(a,uint32(cL)+2)=uint8(auB)
auC=int32(uint32(aW)>>16)
*_u8(a,uint32(cL)+1)=uint8(auC)
VR=cL+4
Iw:auD= *_i32(a,uint32(b)+960)
vS=VR
vT=auD
vU=qf+32
goto fk
Iv:aut=0
*_u8(a,uint32(cL)+1)=uint8(aut)
auu=base.B2i32(l6==255)
if l6==255{goto Ix
}
VH=2
Iy:auv=0
*_u8(a,uint32(cL+VH))=uint8(auv)
if l6==255{goto Iz
}
VI=1
IA:auw=int32(uint32(aW)>>16)
*_u8(a,uint32(cL+VI))=uint8(auw)
if l6==255{goto IB
}
VJ=cL+1
IC:VK=16711680
if aW&VK==VK{goto ID
}
VL=1
IE:gR=VJ+VL
aux=0
*_u8(a,uint32(gR)+1)=uint8(aux)
auy=int32(uint32(aW)>>8)
*_u8(a,uint32(gR))=uint8(auy)
ez=65280
auz=base.B2i32(aW&ez==ez)
if aW&ez==ez{goto IF
}
VM=1
IG: *_u8(a,uint32(gR+VM))=uint8(aW)
if aW&ez==ez{goto IH
}
VN=2
II:auA=0
*_u8(a,uint32(gR+VN))=uint8(auA)
if aW&ez==ez{goto IJ
}
VO=gR+1
IK:VP=255
if aW&VP==VP{goto IL
}
VQ=1
IM:VR=VO+VQ
goto Iw
Ix:VH=3
goto Iy
Iz:VI=2
goto IA
IB:VJ=cL+2
goto IC
ID:VL=2
goto IE
IF:VM=2
goto IG
IH:VN=3
goto II
IJ:VO=gR+2
goto IK
IL:VQ=2
goto IM
fm:aX=int32(int64(vW<<(uint(vV)%32))|int64(vX>>(uint(0-qg)%32)))
l7=int32(uint32(aX)>>24)
*_u8(a,uint32(cM))=uint8(l7)
if aX&(-16843010-aX)&-2139062144!=0{goto IN
}
*_u8(a,uint32(cM)+3)=uint8(aX)
auO=int32(uint32(aX)>>8)
*_u8(a,uint32(cM)+2)=uint8(auO)
auP=int32(uint32(aX)>>16)
*_u8(a,uint32(cM)+1)=uint8(auP)
V7=cM+4
IO:l8=V7
l9=qg+32
ma=vX
gT=0
goto R
IN:auG=0
*_u8(a,uint32(cM)+1)=uint8(auG)
auH=base.B2i32(l7==255)
if l7==255{goto IP
}
VX=2
IQ:auI=0
*_u8(a,uint32(cM+VX))=uint8(auI)
if l7==255{goto IR
}
VY=1
IS:auJ=int32(uint32(aX)>>16)
*_u8(a,uint32(cM+VY))=uint8(auJ)
if l7==255{goto IT
}
VZ=cM+1
IU:V0=16711680
if aX&V0==V0{goto IV
}
V1=1
IW:gS=VZ+V1
auK=0
*_u8(a,uint32(gS)+1)=uint8(auK)
auL=int32(uint32(aX)>>8)
*_u8(a,uint32(gS))=uint8(auL)
eA=65280
auM=base.B2i32(aX&eA==eA)
if aX&eA==eA{goto IX
}
V2=1
IY: *_u8(a,uint32(gS+V2))=uint8(aX)
if aX&eA==eA{goto IZ
}
V3=2
I0:auN=0
*_u8(a,uint32(gS+V3))=uint8(auN)
if aX&eA==eA{goto I1
}
V4=gS+1
I2:V5=255
if aX&V5==V5{goto I3
}
V6=1
I4:V7=V4+V6
goto IO
IP:VX=3
goto IQ
IR:VY=2
goto IS
IT:VZ=cM+2
goto IU
IV:V1=2
goto IW
IX:V2=2
goto IY
IZ:V3=3
goto I0
I1:V4=gS+2
goto I2
I3:V6=2
goto I4
fn:V8= *_i32(a,uint32(c)+32)
V9= *_i32(a,uint32(V8))
*_i32(a,uint32(V9)+20)=6
auQ= *_i32(a,uint32(V9))
m.T0[auQ].(func(*base.Module,int32))(m,V8)
a=m.M
auR=m.ExcPending
if auR!=0{goto a
}
goto fo
fp:cO=l8
v5=l9
v6=ma
Wo=gT
goto ft
fr:aY=int32(int64(v1<<(uint(vZ)%32))|int64(int32(uint32(Wa)>>(uint(0-qi)%32))))
mc=int32(uint32(aY)>>24)
*_u8(a,uint32(cN))=uint8(mc)
if aY&(-16843010-aY)&-2139062144!=0{goto I5
}
*_u8(a,uint32(cN)+3)=uint8(aY)
au0=int32(uint32(aY)>>8)
*_u8(a,uint32(cN)+2)=uint8(au0)
au1=int32(uint32(aY)>>16)
*_u8(a,uint32(cN)+1)=uint8(au1)
Wm=cN+4
I6:au2= *_i32(a,uint32(b)+960)
v2=Wm
v3=au2
v4=qi+32
goto fs
I5:auS=0
*_u8(a,uint32(cN)+1)=uint8(auS)
auT=base.B2i32(mc==255)
if mc==255{goto I7
}
Wc=2
I8:auU=0
*_u8(a,uint32(cN+Wc))=uint8(auU)
if mc==255{goto I9
}
Wd=1
Ja:auV=int32(uint32(aY)>>16)
*_u8(a,uint32(cN+Wd))=uint8(auV)
if mc==255{goto Jb
}
We=cN+1
Jc:Wf=16711680
if aY&Wf==Wf{goto Jd
}
Wg=1
Je:gU=We+Wg
auW=0
*_u8(a,uint32(gU)+1)=uint8(auW)
auX=int32(uint32(aY)>>8)
*_u8(a,uint32(gU))=uint8(auX)
eB=65280
auY=base.B2i32(aY&eB==eB)
if aY&eB==eB{goto Jf
}
Wh=1
Jg: *_u8(a,uint32(gU+Wh))=uint8(aY)
if aY&eB==eB{goto Jh
}
Wi=2
Ji:auZ=0
*_u8(a,uint32(gU+Wi))=uint8(auZ)
if aY&eB==eB{goto Jj
}
Wj=gU+1
Jk:Wk=255
if aY&Wk==Wk{goto Jl
}
Wl=1
Jm:Wm=Wj+Wl
goto I6
I7:Wc=3
goto I8
I9:Wd=2
goto Ja
Jb:We=cN+2
goto Jc
Jd:Wg=2
goto Je
Jf:Wh=2
goto Jg
Jh:Wi=3
goto Ji
Jj:Wj=gU+2
goto Jk
Jl:Wl=2
goto Jm
fu:aZ=int32(int64(v6<<(uint(v5)%32))|int64(v7>>(uint(0-qj)%32)))
md=int32(uint32(aZ)>>24)
*_u8(a,uint32(cO))=uint8(md)
if aZ&(-16843010-aZ)&-2139062144!=0{goto Jn
}
*_u8(a,uint32(cO)+3)=uint8(aZ)
avd=int32(uint32(aZ)>>8)
*_u8(a,uint32(cO)+2)=uint8(avd)
ave=int32(uint32(aZ)>>16)
*_u8(a,uint32(cO)+1)=uint8(ave)
WC=cO+4
Jo:me=WC
mf=qj+32
mg=v7
gW=0
goto S
Jn:au5=0
*_u8(a,uint32(cO)+1)=uint8(au5)
au6=base.B2i32(md==255)
if md==255{goto Jp
}
Ws=2
Jq:au7=0
*_u8(a,uint32(cO+Ws))=uint8(au7)
if md==255{goto Jr
}
Wt=1
Js:au8=int32(uint32(aZ)>>16)
*_u8(a,uint32(cO+Wt))=uint8(au8)
if md==255{goto Jt
}
Wu=cO+1
Ju:Wv=16711680
if aZ&Wv==Wv{goto Jv
}
Ww=1
Jw:gV=Wu+Ww
au9=0
*_u8(a,uint32(gV)+1)=uint8(au9)
ava=int32(uint32(aZ)>>8)
*_u8(a,uint32(gV))=uint8(ava)
eC=65280
avb=base.B2i32(aZ&eC==eC)
if aZ&eC==eC{goto Jx
}
Wx=1
Jy: *_u8(a,uint32(gV+Wx))=uint8(aZ)
if aZ&eC==eC{goto Jz
}
Wy=2
JA:avc=0
*_u8(a,uint32(gV+Wy))=uint8(avc)
if aZ&eC==eC{goto JB
}
Wz=gV+1
JC:WA=255
if aZ&WA==WA{goto JD
}
WB=1
JE:WC=Wz+WB
goto Jo
Jp:Ws=3
goto Jq
Jr:Wt=2
goto Js
Jt:Wu=cO+2
goto Ju
Jv:Ww=2
goto Jw
Jx:Wx=2
goto Jy
Jz:Wy=3
goto JA
JB:Wz=gV+2
goto JC
JD:WB=2
goto JE
fv:WD= *_i32(a,uint32(c)+32)
WE= *_i32(a,uint32(WD))
*_i32(a,uint32(WE)+20)=6
avf= *_i32(a,uint32(WE))
m.T0[avf].(func(*base.Module,int32))(m,WD)
a=m.M
avg=m.ExcPending
if avg!=0{goto a
}
goto fw
fx:cQ=me
wf=mf
wg=mg
WT=gW
goto fB
fz:a0=int32(int64(wb<<(uint(v9)%32))|int64(int32(uint32(WF)>>(uint(0-ql)%32))))
mi=int32(uint32(a0)>>24)
*_u8(a,uint32(cP))=uint8(mi)
if a0&(-16843010-a0)&-2139062144!=0{goto JF
}
*_u8(a,uint32(cP)+3)=uint8(a0)
avp=int32(uint32(a0)>>8)
*_u8(a,uint32(cP)+2)=uint8(avp)
avq=int32(uint32(a0)>>16)
*_u8(a,uint32(cP)+1)=uint8(avq)
WR=cP+4
JG:avr= *_i32(a,uint32(b)+960)
wc=WR
wd=avr
we=ql+32
goto fA
JF:avh=0
*_u8(a,uint32(cP)+1)=uint8(avh)
avi=base.B2i32(mi==255)
if mi==255{goto JH
}
WH=2
JI:avj=0
*_u8(a,uint32(cP+WH))=uint8(avj)
if mi==255{goto JJ
}
WI=1
JK:avk=int32(uint32(a0)>>16)
*_u8(a,uint32(cP+WI))=uint8(avk)
if mi==255{goto JL
}
WJ=cP+1
JM:WK=16711680
if a0&WK==WK{goto JN
}
WL=1
JO:gX=WJ+WL
avl=0
*_u8(a,uint32(gX)+1)=uint8(avl)
avm=int32(uint32(a0)>>8)
*_u8(a,uint32(gX))=uint8(avm)
eD=65280
avn=base.B2i32(a0&eD==eD)
if a0&eD==eD{goto JP
}
WM=1
JQ: *_u8(a,uint32(gX+WM))=uint8(a0)
if a0&eD==eD{goto JR
}
WN=2
JS:avo=0
*_u8(a,uint32(gX+WN))=uint8(avo)
if a0&eD==eD{goto JT
}
WO=gX+1
JU:WP=255
if a0&WP==WP{goto JV
}
WQ=1
JW:WR=WO+WQ
goto JG
JH:WH=3
goto JI
JJ:WI=2
goto JK
JL:WJ=cP+2
goto JM
JN:WL=2
goto JO
JP:WM=2
goto JQ
JR:WN=3
goto JS
JT:WO=gX+2
goto JU
JV:WQ=2
goto JW
fC:a1=int32(int64(wg<<(uint(wf)%32))|int64(wh>>(uint(0-qm)%32)))
mj=int32(uint32(a1)>>24)
*_u8(a,uint32(cQ))=uint8(mj)
if a1&(-16843010-a1)&-2139062144!=0{goto JX
}
*_u8(a,uint32(cQ)+3)=uint8(a1)
avC=int32(uint32(a1)>>8)
*_u8(a,uint32(cQ)+2)=uint8(avC)
avD=int32(uint32(a1)>>16)
*_u8(a,uint32(cQ)+1)=uint8(avD)
W7=cQ+4
JY:mk=W7
ml=qm+32
mm=wh
gZ=0
goto T
JX:avu=0
*_u8(a,uint32(cQ)+1)=uint8(avu)
avv=base.B2i32(mj==255)
if mj==255{goto JZ
}
WX=2
J0:avw=0
*_u8(a,uint32(cQ+WX))=uint8(avw)
if mj==255{goto J1
}
WY=1
J2:avx=int32(uint32(a1)>>16)
*_u8(a,uint32(cQ+WY))=uint8(avx)
if mj==255{goto J3
}
WZ=cQ+1
J4:W0=16711680
if a1&W0==W0{goto J5
}
W1=1
J6:gY=WZ+W1
avy=0
*_u8(a,uint32(gY)+1)=uint8(avy)
avz=int32(uint32(a1)>>8)
*_u8(a,uint32(gY))=uint8(avz)
eE=65280
avA=base.B2i32(a1&eE==eE)
if a1&eE==eE{goto J7
}
W2=1
J8: *_u8(a,uint32(gY+W2))=uint8(a1)
if a1&eE==eE{goto J9
}
W3=2
Ka:avB=0
*_u8(a,uint32(gY+W3))=uint8(avB)
if a1&eE==eE{goto Kb
}
W4=gY+1
Kc:W5=255
if a1&W5==W5{goto Kd
}
W6=1
Ke:W7=W4+W6
goto JY
JZ:WX=3
goto J0
J1:WY=2
goto J2
J3:WZ=cQ+2
goto J4
J5:W1=2
goto J6
J7:W2=2
goto J8
J9:W3=3
goto Ka
Kb:W4=gY+2
goto Kc
Kd:W6=2
goto Ke
fD:W8= *_i32(a,uint32(c)+32)
W9= *_i32(a,uint32(W8))
*_i32(a,uint32(W9)+20)=6
avE= *_i32(a,uint32(W9))
m.T0[avE].(func(*base.Module,int32))(m,W8)
a=m.M
avF=m.ExcPending
if avF!=0{goto a
}
goto fE
fF:cS=mk
wp=ml
wq=mm
Xo=gZ
goto fJ
fH:a2=int32(int64(wl<<(uint(wj)%32))|int64(int32(uint32(Xa)>>(uint(0-qo)%32))))
mo=int32(uint32(a2)>>24)
*_u8(a,uint32(cR))=uint8(mo)
if a2&(-16843010-a2)&-2139062144!=0{goto Kf
}
*_u8(a,uint32(cR)+3)=uint8(a2)
avO=int32(uint32(a2)>>8)
*_u8(a,uint32(cR)+2)=uint8(avO)
avP=int32(uint32(a2)>>16)
*_u8(a,uint32(cR)+1)=uint8(avP)
Xm=cR+4
Kg:avQ= *_i32(a,uint32(b)+960)
wm=Xm
wn=avQ
wo=qo+32
goto fI
Kf:avG=0
*_u8(a,uint32(cR)+1)=uint8(avG)
avH=base.B2i32(mo==255)
if mo==255{goto Kh
}
Xc=2
Ki:avI=0
*_u8(a,uint32(cR+Xc))=uint8(avI)
if mo==255{goto Kj
}
Xd=1
Kk:avJ=int32(uint32(a2)>>16)
*_u8(a,uint32(cR+Xd))=uint8(avJ)
if mo==255{goto Kl
}
Xe=cR+1
Km:Xf=16711680
if a2&Xf==Xf{goto Kn
}
Xg=1
Ko:g0=Xe+Xg
avK=0
*_u8(a,uint32(g0)+1)=uint8(avK)
avL=int32(uint32(a2)>>8)
*_u8(a,uint32(g0))=uint8(avL)
eF=65280
avM=base.B2i32(a2&eF==eF)
if a2&eF==eF{goto Kp
}
Xh=1
Kq: *_u8(a,uint32(g0+Xh))=uint8(a2)
if a2&eF==eF{goto Kr
}
Xi=2
Ks:avN=0
*_u8(a,uint32(g0+Xi))=uint8(avN)
if a2&eF==eF{goto Kt
}
Xj=g0+1
Ku:Xk=255
if a2&Xk==Xk{goto Kv
}
Xl=1
Kw:Xm=Xj+Xl
goto Kg
Kh:Xc=3
goto Ki
Kj:Xd=2
goto Kk
Kl:Xe=cR+2
goto Km
Kn:Xg=2
goto Ko
Kp:Xh=2
goto Kq
Kr:Xi=3
goto Ks
Kt:Xj=g0+2
goto Ku
Kv:Xl=2
goto Kw
fK:a3=int32(int64(wq<<(uint(wp)%32))|int64(wr>>(uint(0-qp)%32)))
mp=int32(uint32(a3)>>24)
*_u8(a,uint32(cS))=uint8(mp)
if a3&(-16843010-a3)&-2139062144!=0{goto Kx
}
*_u8(a,uint32(cS)+3)=uint8(a3)
av1=int32(uint32(a3)>>8)
*_u8(a,uint32(cS)+2)=uint8(av1)
av2=int32(uint32(a3)>>16)
*_u8(a,uint32(cS)+1)=uint8(av2)
XC=cS+4
Ky:mq=XC
mr=qp+32
ms=wr
g2=0
goto U
Kx:avT=0
*_u8(a,uint32(cS)+1)=uint8(avT)
avU=base.B2i32(mp==255)
if mp==255{goto Kz
}
Xs=2
KA:avV=0
*_u8(a,uint32(cS+Xs))=uint8(avV)
if mp==255{goto KB
}
Xt=1
KC:avW=int32(uint32(a3)>>16)
*_u8(a,uint32(cS+Xt))=uint8(avW)
if mp==255{goto KD
}
Xu=cS+1
KE:Xv=16711680
if a3&Xv==Xv{goto KF
}
Xw=1
KG:g1=Xu+Xw
avX=0
*_u8(a,uint32(g1)+1)=uint8(avX)
avY=int32(uint32(a3)>>8)
*_u8(a,uint32(g1))=uint8(avY)
eG=65280
avZ=base.B2i32(a3&eG==eG)
if a3&eG==eG{goto KH
}
Xx=1
KI: *_u8(a,uint32(g1+Xx))=uint8(a3)
if a3&eG==eG{goto KJ
}
Xy=2
KK:av0=0
*_u8(a,uint32(g1+Xy))=uint8(av0)
if a3&eG==eG{goto KL
}
Xz=g1+1
KM:XA=255
if a3&XA==XA{goto KN
}
XB=1
KO:XC=Xz+XB
goto Ky
Kz:Xs=3
goto KA
KB:Xt=2
goto KC
KD:Xu=cS+2
goto KE
KF:Xw=2
goto KG
KH:Xx=2
goto KI
KJ:Xy=3
goto KK
KL:Xz=g1+2
goto KM
KN:XB=2
goto KO
fL:XD= *_i32(a,uint32(c)+32)
XE= *_i32(a,uint32(XD))
*_i32(a,uint32(XE)+20)=6
av3= *_i32(a,uint32(XE))
m.T0[av3].(func(*base.Module,int32))(m,XD)
a=m.M
av4=m.ExcPending
if av4!=0{goto a
}
goto fM
fN:cU=mq
wz=mr
wA=ms
XT=g2
goto fR
fP:a4=int32(int64(wv<<(uint(wt)%32))|int64(int32(uint32(XF)>>(uint(0-qr)%32))))
mu=int32(uint32(a4)>>24)
*_u8(a,uint32(cT))=uint8(mu)
if a4&(-16843010-a4)&-2139062144!=0{goto KP
}
*_u8(a,uint32(cT)+3)=uint8(a4)
awd=int32(uint32(a4)>>8)
*_u8(a,uint32(cT)+2)=uint8(awd)
awe=int32(uint32(a4)>>16)
*_u8(a,uint32(cT)+1)=uint8(awe)
XR=cT+4
KQ:awf= *_i32(a,uint32(b)+960)
ww=XR
wx=awf
wy=qr+32
goto fQ
KP:av5=0
*_u8(a,uint32(cT)+1)=uint8(av5)
av6=base.B2i32(mu==255)
if mu==255{goto KR
}
XH=2
KS:av7=0
*_u8(a,uint32(cT+XH))=uint8(av7)
if mu==255{goto KT
}
XI=1
KU:av8=int32(uint32(a4)>>16)
*_u8(a,uint32(cT+XI))=uint8(av8)
if mu==255{goto KV
}
XJ=cT+1
KW:XK=16711680
if a4&XK==XK{goto KX
}
XL=1
KY:g3=XJ+XL
av9=0
*_u8(a,uint32(g3)+1)=uint8(av9)
awa=int32(uint32(a4)>>8)
*_u8(a,uint32(g3))=uint8(awa)
eH=65280
awb=base.B2i32(a4&eH==eH)
if a4&eH==eH{goto KZ
}
XM=1
K0: *_u8(a,uint32(g3+XM))=uint8(a4)
if a4&eH==eH{goto K1
}
XN=2
K2:awc=0
*_u8(a,uint32(g3+XN))=uint8(awc)
if a4&eH==eH{goto K3
}
XO=g3+1
K4:XP=255
if a4&XP==XP{goto K5
}
XQ=1
K6:XR=XO+XQ
goto KQ
KR:XH=3
goto KS
KT:XI=2
goto KU
KV:XJ=cT+2
goto KW
KX:XL=2
goto KY
KZ:XM=2
goto K0
K1:XN=3
goto K2
K3:XO=g3+2
goto K4
K5:XQ=2
goto K6
fS:a5=int32(int64(wA<<(uint(wz)%32))|int64(wB>>(uint(0-qs)%32)))
mv=int32(uint32(a5)>>24)
*_u8(a,uint32(cU))=uint8(mv)
if a5&(-16843010-a5)&-2139062144!=0{goto K7
}
*_u8(a,uint32(cU)+3)=uint8(a5)
awq=int32(uint32(a5)>>8)
*_u8(a,uint32(cU)+2)=uint8(awq)
awr=int32(uint32(a5)>>16)
*_u8(a,uint32(cU)+1)=uint8(awr)
X7=cU+4
K8:mw=X7
mx=qs+32
my=wB
g5=0
goto V
K7:awi=0
*_u8(a,uint32(cU)+1)=uint8(awi)
awj=base.B2i32(mv==255)
if mv==255{goto K9
}
XX=2
La:awk=0
*_u8(a,uint32(cU+XX))=uint8(awk)
if mv==255{goto Lb
}
XY=1
Lc:awl=int32(uint32(a5)>>16)
*_u8(a,uint32(cU+XY))=uint8(awl)
if mv==255{goto Ld
}
XZ=cU+1
Le:X0=16711680
if a5&X0==X0{goto Lf
}
X1=1
Lg:g4=XZ+X1
awm=0
*_u8(a,uint32(g4)+1)=uint8(awm)
awn=int32(uint32(a5)>>8)
*_u8(a,uint32(g4))=uint8(awn)
eI=65280
awo=base.B2i32(a5&eI==eI)
if a5&eI==eI{goto Lh
}
X2=1
Li: *_u8(a,uint32(g4+X2))=uint8(a5)
if a5&eI==eI{goto Lj
}
X3=2
Lk:awp=0
*_u8(a,uint32(g4+X3))=uint8(awp)
if a5&eI==eI{goto Ll
}
X4=g4+1
Lm:X5=255
if a5&X5==X5{goto Ln
}
X6=1
Lo:X7=X4+X6
goto K8
K9:XX=3
goto La
Lb:XY=2
goto Lc
Ld:XZ=cU+2
goto Le
Lf:X1=2
goto Lg
Lh:X2=2
goto Li
Lj:X3=3
goto Lk
Ll:X4=g4+2
goto Lm
Ln:X6=2
goto Lo
fT:X8= *_i32(a,uint32(c)+32)
X9= *_i32(a,uint32(X8))
*_i32(a,uint32(X9)+20)=6
aws= *_i32(a,uint32(X9))
m.T0[aws].(func(*base.Module,int32))(m,X8)
a=m.M
awt=m.ExcPending
if awt!=0{goto a
}
goto fU
fV:cW=mw
wJ=mx
wK=my
Yo=g5
goto fZ
fX:a6=int32(int64(wF<<(uint(wD)%32))|int64(int32(uint32(Ya)>>(uint(0-qu)%32))))
mA=int32(uint32(a6)>>24)
*_u8(a,uint32(cV))=uint8(mA)
if a6&(-16843010-a6)&-2139062144!=0{goto Lp
}
*_u8(a,uint32(cV)+3)=uint8(a6)
awC=int32(uint32(a6)>>8)
*_u8(a,uint32(cV)+2)=uint8(awC)
awD=int32(uint32(a6)>>16)
*_u8(a,uint32(cV)+1)=uint8(awD)
Ym=cV+4
Lq:awE= *_i32(a,uint32(b)+960)
wG=Ym
wH=awE
wI=qu+32
goto fY
Lp:awu=0
*_u8(a,uint32(cV)+1)=uint8(awu)
awv=base.B2i32(mA==255)
if mA==255{goto Lr
}
Yc=2
Ls:aww=0
*_u8(a,uint32(cV+Yc))=uint8(aww)
if mA==255{goto Lt
}
Yd=1
Lu:awx=int32(uint32(a6)>>16)
*_u8(a,uint32(cV+Yd))=uint8(awx)
if mA==255{goto Lv
}
Ye=cV+1
Lw:Yf=16711680
if a6&Yf==Yf{goto Lx
}
Yg=1
Ly:g6=Ye+Yg
awy=0
*_u8(a,uint32(g6)+1)=uint8(awy)
awz=int32(uint32(a6)>>8)
*_u8(a,uint32(g6))=uint8(awz)
eJ=65280
awA=base.B2i32(a6&eJ==eJ)
if a6&eJ==eJ{goto Lz
}
Yh=1
LA: *_u8(a,uint32(g6+Yh))=uint8(a6)
if a6&eJ==eJ{goto LB
}
Yi=2
LC:awB=0
*_u8(a,uint32(g6+Yi))=uint8(awB)
if a6&eJ==eJ{goto LD
}
Yj=g6+1
LE:Yk=255
if a6&Yk==Yk{goto LF
}
Yl=1
LG:Ym=Yj+Yl
goto Lq
Lr:Yc=3
goto Ls
Lt:Yd=2
goto Lu
Lv:Ye=cV+2
goto Lw
Lx:Yg=2
goto Ly
Lz:Yh=2
goto LA
LB:Yi=3
goto LC
LD:Yj=g6+2
goto LE
LF:Yl=2
goto LG
f0:a7=int32(int64(wK<<(uint(wJ)%32))|int64(wL>>(uint(0-qv)%32)))
mB=int32(uint32(a7)>>24)
*_u8(a,uint32(cW))=uint8(mB)
if a7&(-16843010-a7)&-2139062144!=0{goto LH
}
*_u8(a,uint32(cW)+3)=uint8(a7)
awP=int32(uint32(a7)>>8)
*_u8(a,uint32(cW)+2)=uint8(awP)
awQ=int32(uint32(a7)>>16)
*_u8(a,uint32(cW)+1)=uint8(awQ)
YC=cW+4
LI:mC=YC
mD=qv+32
mE=wL
g8=0
goto W
LH:awH=0
*_u8(a,uint32(cW)+1)=uint8(awH)
awI=base.B2i32(mB==255)
if mB==255{goto LJ
}
Ys=2
LK:awJ=0
*_u8(a,uint32(cW+Ys))=uint8(awJ)
if mB==255{goto LL
}
Yt=1
LM:awK=int32(uint32(a7)>>16)
*_u8(a,uint32(cW+Yt))=uint8(awK)
if mB==255{goto LN
}
Yu=cW+1
LO:Yv=16711680
if a7&Yv==Yv{goto LP
}
Yw=1
LQ:g7=Yu+Yw
awL=0
*_u8(a,uint32(g7)+1)=uint8(awL)
awM=int32(uint32(a7)>>8)
*_u8(a,uint32(g7))=uint8(awM)
eK=65280
awN=base.B2i32(a7&eK==eK)
if a7&eK==eK{goto LR
}
Yx=1
LS: *_u8(a,uint32(g7+Yx))=uint8(a7)
if a7&eK==eK{goto LT
}
Yy=2
LU:awO=0
*_u8(a,uint32(g7+Yy))=uint8(awO)
if a7&eK==eK{goto LV
}
Yz=g7+1
LW:YA=255
if a7&YA==YA{goto LX
}
YB=1
LY:YC=Yz+YB
goto LI
LJ:Ys=3
goto LK
LL:Yt=2
goto LM
LN:Yu=cW+2
goto LO
LP:Yw=2
goto LQ
LR:Yx=2
goto LS
LT:Yy=3
goto LU
LV:Yz=g7+2
goto LW
LX:YB=2
goto LY
f1:YD= *_i32(a,uint32(c)+32)
YE= *_i32(a,uint32(YD))
*_i32(a,uint32(YE)+20)=6
awR= *_i32(a,uint32(YE))
m.T0[awR].(func(*base.Module,int32))(m,YD)
a=m.M
awS=m.ExcPending
if awS!=0{goto a
}
goto f2
f3:cY=mC
wT=mD
wU=mE
YT=g8
goto f7
f5:a8=int32(int64(wP<<(uint(wN)%32))|int64(int32(uint32(YF)>>(uint(0-qx)%32))))
mG=int32(uint32(a8)>>24)
*_u8(a,uint32(cX))=uint8(mG)
if a8&(-16843010-a8)&-2139062144!=0{goto LZ
}
*_u8(a,uint32(cX)+3)=uint8(a8)
aw1=int32(uint32(a8)>>8)
*_u8(a,uint32(cX)+2)=uint8(aw1)
aw2=int32(uint32(a8)>>16)
*_u8(a,uint32(cX)+1)=uint8(aw2)
YR=cX+4
L0:aw3= *_i32(a,uint32(b)+960)
wQ=YR
wR=aw3
wS=qx+32
goto f6
LZ:awT=0
*_u8(a,uint32(cX)+1)=uint8(awT)
awU=base.B2i32(mG==255)
if mG==255{goto L1
}
YH=2
L2:awV=0
*_u8(a,uint32(cX+YH))=uint8(awV)
if mG==255{goto L3
}
YI=1
L4:awW=int32(uint32(a8)>>16)
*_u8(a,uint32(cX+YI))=uint8(awW)
if mG==255{goto L5
}
YJ=cX+1
L6:YK=16711680
if a8&YK==YK{goto L7
}
YL=1
L8:g9=YJ+YL
awX=0
*_u8(a,uint32(g9)+1)=uint8(awX)
awY=int32(uint32(a8)>>8)
*_u8(a,uint32(g9))=uint8(awY)
eL=65280
awZ=base.B2i32(a8&eL==eL)
if a8&eL==eL{goto L9
}
YM=1
Ma: *_u8(a,uint32(g9+YM))=uint8(a8)
if a8&eL==eL{goto Mb
}
YN=2
Mc:aw0=0
*_u8(a,uint32(g9+YN))=uint8(aw0)
if a8&eL==eL{goto Md
}
YO=g9+1
Me:YP=255
if a8&YP==YP{goto Mf
}
YQ=1
Mg:YR=YO+YQ
goto L0
L1:YH=3
goto L2
L3:YI=2
goto L4
L5:YJ=cX+2
goto L6
L7:YL=2
goto L8
L9:YM=2
goto Ma
Mb:YN=3
goto Mc
Md:YO=g9+2
goto Me
Mf:YQ=2
goto Mg
f8:a9=int32(int64(wU<<(uint(wT)%32))|int64(wV>>(uint(0-qy)%32)))
mH=int32(uint32(a9)>>24)
*_u8(a,uint32(cY))=uint8(mH)
if a9&(-16843010-a9)&-2139062144!=0{goto Mh
}
*_u8(a,uint32(cY)+3)=uint8(a9)
axe=int32(uint32(a9)>>8)
*_u8(a,uint32(cY)+2)=uint8(axe)
axf=int32(uint32(a9)>>16)
*_u8(a,uint32(cY)+1)=uint8(axf)
Y7=cY+4
Mi:mI=Y7
mJ=qy+32
mK=wV
hb=0
goto X
Mh:aw6=0
*_u8(a,uint32(cY)+1)=uint8(aw6)
aw7=base.B2i32(mH==255)
if mH==255{goto Mj
}
YX=2
Mk:aw8=0
*_u8(a,uint32(cY+YX))=uint8(aw8)
if mH==255{goto Ml
}
YY=1
Mm:aw9=int32(uint32(a9)>>16)
*_u8(a,uint32(cY+YY))=uint8(aw9)
if mH==255{goto Mn
}
YZ=cY+1
Mo:Y0=16711680
if a9&Y0==Y0{goto Mp
}
Y1=1
Mq:ha=YZ+Y1
axa=0
*_u8(a,uint32(ha)+1)=uint8(axa)
axb=int32(uint32(a9)>>8)
*_u8(a,uint32(ha))=uint8(axb)
eM=65280
axc=base.B2i32(a9&eM==eM)
if a9&eM==eM{goto Mr
}
Y2=1
Ms: *_u8(a,uint32(ha+Y2))=uint8(a9)
if a9&eM==eM{goto Mt
}
Y3=2
Mu:axd=0
*_u8(a,uint32(ha+Y3))=uint8(axd)
if a9&eM==eM{goto Mv
}
Y4=ha+1
Mw:Y5=255
if a9&Y5==Y5{goto Mx
}
Y6=1
My:Y7=Y4+Y6
goto Mi
Mj:YX=3
goto Mk
Ml:YY=2
goto Mm
Mn:YZ=cY+2
goto Mo
Mp:Y1=2
goto Mq
Mr:Y2=2
goto Ms
Mt:Y3=3
goto Mu
Mv:Y4=ha+2
goto Mw
Mx:Y6=2
goto My
f9:Y8= *_i32(a,uint32(c)+32)
Y9= *_i32(a,uint32(Y8))
*_i32(a,uint32(Y9)+20)=6
axg= *_i32(a,uint32(Y9))
m.T0[axg].(func(*base.Module,int32))(m,Y8)
a=m.M
axh=m.ExcPending
if axh!=0{goto a
}
goto ga
gb:c0=mI
w3=mJ
w4=mK
Zo=hb
goto gf
gd:ba=int32(int64(wZ<<(uint(wX)%32))|int64(int32(uint32(Za)>>(uint(0-qA)%32))))
mM=int32(uint32(ba)>>24)
*_u8(a,uint32(cZ))=uint8(mM)
if ba&(-16843010-ba)&-2139062144!=0{goto Mz
}
*_u8(a,uint32(cZ)+3)=uint8(ba)
axq=int32(uint32(ba)>>8)
*_u8(a,uint32(cZ)+2)=uint8(axq)
axr=int32(uint32(ba)>>16)
*_u8(a,uint32(cZ)+1)=uint8(axr)
Zm=cZ+4
MA:axs= *_i32(a,uint32(b)+960)
w0=Zm
w1=axs
w2=qA+32
goto ge
Mz:axi=0
*_u8(a,uint32(cZ)+1)=uint8(axi)
axj=base.B2i32(mM==255)
if mM==255{goto MB
}
Zc=2
MC:axk=0
*_u8(a,uint32(cZ+Zc))=uint8(axk)
if mM==255{goto MD
}
Zd=1
ME:axl=int32(uint32(ba)>>16)
*_u8(a,uint32(cZ+Zd))=uint8(axl)
if mM==255{goto MF
}
Ze=cZ+1
MG:Zf=16711680
if ba&Zf==Zf{goto MH
}
Zg=1
MI:hc=Ze+Zg
axm=0
*_u8(a,uint32(hc)+1)=uint8(axm)
axn=int32(uint32(ba)>>8)
*_u8(a,uint32(hc))=uint8(axn)
eN=65280
axo=base.B2i32(ba&eN==eN)
if ba&eN==eN{goto MJ
}
Zh=1
MK: *_u8(a,uint32(hc+Zh))=uint8(ba)
if ba&eN==eN{goto ML
}
Zi=2
MM:axp=0
*_u8(a,uint32(hc+Zi))=uint8(axp)
if ba&eN==eN{goto MN
}
Zj=hc+1
MO:Zk=255
if ba&Zk==Zk{goto MP
}
Zl=1
MQ:Zm=Zj+Zl
goto MA
MB:Zc=3
goto MC
MD:Zd=2
goto ME
MF:Ze=cZ+2
goto MG
MH:Zg=2
goto MI
MJ:Zh=2
goto MK
ML:Zi=3
goto MM
MN:Zj=hc+2
goto MO
MP:Zl=2
goto MQ
gg:bb=int32(int64(w4<<(uint(w3)%32))|int64(w5>>(uint(0-qB)%32)))
mN=int32(uint32(bb)>>24)
*_u8(a,uint32(c0))=uint8(mN)
if bb&(-16843010-bb)&-2139062144!=0{goto MR
}
*_u8(a,uint32(c0)+3)=uint8(bb)
axD=int32(uint32(bb)>>8)
*_u8(a,uint32(c0)+2)=uint8(axD)
axE=int32(uint32(bb)>>16)
*_u8(a,uint32(c0)+1)=uint8(axE)
ZC=c0+4
MS:mO=ZC
mP=qB+32
mQ=w5
he=0
goto Y
MR:axv=0
*_u8(a,uint32(c0)+1)=uint8(axv)
axw=base.B2i32(mN==255)
if mN==255{goto MT
}
Zs=2
MU:axx=0
*_u8(a,uint32(c0+Zs))=uint8(axx)
if mN==255{goto MV
}
Zt=1
MW:axy=int32(uint32(bb)>>16)
*_u8(a,uint32(c0+Zt))=uint8(axy)
if mN==255{goto MX
}
Zu=c0+1
MY:Zv=16711680
if bb&Zv==Zv{goto MZ
}
Zw=1
M0:hd=Zu+Zw
axz=0
*_u8(a,uint32(hd)+1)=uint8(axz)
axA=int32(uint32(bb)>>8)
*_u8(a,uint32(hd))=uint8(axA)
eO=65280
axB=base.B2i32(bb&eO==eO)
if bb&eO==eO{goto M1
}
Zx=1
M2: *_u8(a,uint32(hd+Zx))=uint8(bb)
if bb&eO==eO{goto M3
}
Zy=2
M4:axC=0
*_u8(a,uint32(hd+Zy))=uint8(axC)
if bb&eO==eO{goto M5
}
Zz=hd+1
M6:ZA=255
if bb&ZA==ZA{goto M7
}
ZB=1
M8:ZC=Zz+ZB
goto MS
MT:Zs=3
goto MU
MV:Zt=2
goto MW
MX:Zu=c0+2
goto MY
MZ:Zw=2
goto M0
M1:Zx=2
goto M2
M3:Zy=3
goto M4
M5:Zz=hd+2
goto M6
M7:ZB=2
goto M8
gh:ZD= *_i32(a,uint32(c)+32)
ZE= *_i32(a,uint32(ZD))
*_i32(a,uint32(ZE)+20)=6
axF= *_i32(a,uint32(ZE))
m.T0[axF].(func(*base.Module,int32))(m,ZD)
a=m.M
axG=m.ExcPending
if axG!=0{goto a
}
goto gi
gj:c2=mO
xd=mP
xe=mQ
ZT=he
goto gn
gl:bc=int32(int64(w9<<(uint(w7)%32))|int64(int32(uint32(ZF)>>(uint(0-qD)%32))))
mS=int32(uint32(bc)>>24)
*_u8(a,uint32(c1))=uint8(mS)
if bc&(-16843010-bc)&-2139062144!=0{goto M9
}
*_u8(a,uint32(c1)+3)=uint8(bc)
axP=int32(uint32(bc)>>8)
*_u8(a,uint32(c1)+2)=uint8(axP)
axQ=int32(uint32(bc)>>16)
*_u8(a,uint32(c1)+1)=uint8(axQ)
ZR=c1+4
Na:axR= *_i32(a,uint32(b)+960)
xa=ZR
xb=axR
xc=qD+32
goto gm
M9:axH=0
*_u8(a,uint32(c1)+1)=uint8(axH)
axI=base.B2i32(mS==255)
if mS==255{goto Nb
}
ZH=2
Nc:axJ=0
*_u8(a,uint32(c1+ZH))=uint8(axJ)
if mS==255{goto Nd
}
ZI=1
Ne:axK=int32(uint32(bc)>>16)
*_u8(a,uint32(c1+ZI))=uint8(axK)
if mS==255{goto Nf
}
ZJ=c1+1
Ng:ZK=16711680
if bc&ZK==ZK{goto Nh
}
ZL=1
Ni:hf=ZJ+ZL
axL=0
*_u8(a,uint32(hf)+1)=uint8(axL)
axM=int32(uint32(bc)>>8)
*_u8(a,uint32(hf))=uint8(axM)
eP=65280
axN=base.B2i32(bc&eP==eP)
if bc&eP==eP{goto Nj
}
ZM=1
Nk: *_u8(a,uint32(hf+ZM))=uint8(bc)
if bc&eP==eP{goto Nl
}
ZN=2
Nm:axO=0
*_u8(a,uint32(hf+ZN))=uint8(axO)
if bc&eP==eP{goto Nn
}
ZO=hf+1
No:ZP=255
if bc&ZP==ZP{goto Np
}
ZQ=1
Nq:ZR=ZO+ZQ
goto Na
Nb:ZH=3
goto Nc
Nd:ZI=2
goto Ne
Nf:ZJ=c1+2
goto Ng
Nh:ZL=2
goto Ni
Nj:ZM=2
goto Nk
Nl:ZN=3
goto Nm
Nn:ZO=hf+2
goto No
Np:ZQ=2
goto Nq
gp:bd=int32(int64(xe<<(uint(xd)%32))|int64(xf>>(uint(0-qE)%32)))
mT=int32(uint32(bd)>>24)
*_u8(a,uint32(c2))=uint8(mT)
if bd&(-16843010-bd)&-2139062144!=0{goto Nr
}
*_u8(a,uint32(c2)+3)=uint8(bd)
ax2=int32(uint32(bd)>>8)
*_u8(a,uint32(c2)+2)=uint8(ax2)
ax3=int32(uint32(bd)>>16)
*_u8(a,uint32(c2)+1)=uint8(ax3)
Z7=c2+4
Ns:be=Z7
hh=qE+32
hi=xf
mU=0
goto Z
Nr:axU=0
*_u8(a,uint32(c2)+1)=uint8(axU)
axV=base.B2i32(mT==255)
if mT==255{goto Nt
}
ZX=2
Nu:axW=0
*_u8(a,uint32(c2+ZX))=uint8(axW)
if mT==255{goto Nv
}
ZY=1
Nw:axX=int32(uint32(bd)>>16)
*_u8(a,uint32(c2+ZY))=uint8(axX)
if mT==255{goto Nx
}
ZZ=c2+1
Ny:Z0=16711680
if bd&Z0==Z0{goto Nz
}
Z1=1
NA:hg=ZZ+Z1
axY=0
*_u8(a,uint32(hg)+1)=uint8(axY)
axZ=int32(uint32(bd)>>8)
*_u8(a,uint32(hg))=uint8(axZ)
eQ=65280
ax0=base.B2i32(bd&eQ==eQ)
if bd&eQ==eQ{goto NB
}
Z2=1
NC: *_u8(a,uint32(hg+Z2))=uint8(bd)
if bd&eQ==eQ{goto ND
}
Z3=2
NE:ax1=0
*_u8(a,uint32(hg+Z3))=uint8(ax1)
if bd&eQ==eQ{goto NF
}
Z4=hg+1
NG:Z5=255
if bd&Z5==Z5{goto NH
}
Z6=1
NI:Z7=Z4+Z6
goto Ns
Nt:ZX=3
goto Nu
Nv:ZY=2
goto Nw
Nx:ZZ=c2+2
goto Ny
Nz:Z1=2
goto NA
NB:Z2=2
goto NC
ND:Z3=3
goto NE
NF:Z4=hg+2
goto NG
NH:Z6=2
goto NI
gq:xg=qF>>31
mV=int32(*_u8(a,uint32(qF^xg-xg)+uint32(_consts[2])))
if e<mV{goto NJ
}
NK:if uint32(mU)<256{goto NL
}
c3=be
xh=hh
xi=mU
xj=hi
NM:aaa= *_i32(a,uint32(b)+960)
aab=int32(*_i8(a,uint32(b)+1264))
qG=xh-aab
if qG<0{goto NN
}
xk=c3
xl=int32(int64(aaa)|int64(xj<<(uint(aab)%32)))
xm=qG
NO:aan=xi-256
if 511<uint32(xi){c3=xk
xh=xm
xi=aan
xj=xl
goto NM
}
c4=xk
xn=xm
xo=xl
aao=aan
NP:aap= -1
aaq=mV+aao
ayh= *_i32(a,uint32(b+aaq<<2))
xp=int32(int64((xg+qF)&int32(int64(aap<<(uint(mV)%32))^int64(aap)))|int64(ayh<<(uint(mV)%32)))
ayi=int32(*_i8(a,uint32(b+aaq)+1024))
aar=ayi+mV
qH=xn-aar
if qH<0{goto NQ
}
hm=c4
qJ=qH
qK=int32(int64(xo<<(uint(aar)%32))|int64(xp))
goto d
NJ:Z8= *_i32(a,uint32(c)+32)
Z9= *_i32(a,uint32(Z8))
*_i32(a,uint32(Z9)+20)=6
ax4= *_i32(a,uint32(Z9))
m.T0[ax4].(func(*base.Module,int32))(m,Z8)
a=m.M
ax5=m.ExcPending
if ax5!=0{goto a
}
goto NK
NL:c4=be
xn=hh
xo=hi
aao=mU
goto NP
NN:bf=int32(int64(xj<<(uint(xh)%32))|int64(int32(uint32(aaa)>>(uint(0-qG)%32))))
mW=int32(uint32(bf)>>24)
*_u8(a,uint32(c3))=uint8(mW)
if bf&(-16843010-bf)&-2139062144!=0{goto NR
}
*_u8(a,uint32(c3)+3)=uint8(bf)
aye=int32(uint32(bf)>>8)
*_u8(a,uint32(c3)+2)=uint8(aye)
ayf=int32(uint32(bf)>>16)
*_u8(a,uint32(c3)+1)=uint8(ayf)
aam=c3+4
NS:ayg= *_i32(a,uint32(b)+960)
xk=aam
xl=ayg
xm=qG+32
goto NO
NR:ax6=0
*_u8(a,uint32(c3)+1)=uint8(ax6)
ax7=base.B2i32(mW==255)
if mW==255{goto NT
}
aac=2
NU:ax8=0
*_u8(a,uint32(c3+aac))=uint8(ax8)
if mW==255{goto NV
}
aad=1
NW:ax9=int32(uint32(bf)>>16)
*_u8(a,uint32(c3+aad))=uint8(ax9)
if mW==255{goto NX
}
aae=c3+1
NY:aaf=16711680
if bf&aaf==aaf{goto NZ
}
aag=1
N0:hj=aae+aag
aya=0
*_u8(a,uint32(hj)+1)=uint8(aya)
ayb=int32(uint32(bf)>>8)
*_u8(a,uint32(hj))=uint8(ayb)
eR=65280
ayc=base.B2i32(bf&eR==eR)
if bf&eR==eR{goto N1
}
aah=1
N2: *_u8(a,uint32(hj+aah))=uint8(bf)
if bf&eR==eR{goto N3
}
aai=2
N4:ayd=0
*_u8(a,uint32(hj+aai))=uint8(ayd)
if bf&eR==eR{goto N5
}
aaj=hj+1
N6:aak=255
if bf&aak==aak{goto N7
}
aal=1
N8:aam=aaj+aal
goto NS
NT:aac=3
goto NU
NV:aad=2
goto NW
NX:aae=c3+2
goto NY
NZ:aag=2
goto N0
N1:aah=2
goto N2
N3:aai=3
goto N4
N5:aaj=hj+2
goto N6
N7:aal=2
goto N8
NQ:bg=int32(int64(xo<<(uint(xn)%32))|int64(xp>>(uint(0-qH)%32)))
mX=int32(uint32(bg)>>24)
*_u8(a,uint32(c4))=uint8(mX)
if bg&(-16843010-bg)&-2139062144!=0{goto N9
}
*_u8(a,uint32(c4)+3)=uint8(bg)
ayr=int32(uint32(bg)>>8)
*_u8(a,uint32(c4)+2)=uint8(ayr)
ays=int32(uint32(bg)>>16)
*_u8(a,uint32(c4)+1)=uint8(ays)
aaC=c4+4
Oa:hm=aaC
qJ=qH+32
qK=xp
goto d
N9:ayj=0
*_u8(a,uint32(c4)+1)=uint8(ayj)
ayk=base.B2i32(mX==255)
if mX==255{goto Ob
}
aas=2
Oc:ayl=0
*_u8(a,uint32(c4+aas))=uint8(ayl)
if mX==255{goto Od
}
aat=1
Oe:aym=int32(uint32(bg)>>16)
*_u8(a,uint32(c4+aat))=uint8(aym)
if mX==255{goto Of
}
aau=c4+1
Og:aav=16711680
if bg&aav==aav{goto Oh
}
aaw=1
Oi:hk=aau+aaw
ayn=0
*_u8(a,uint32(hk)+1)=uint8(ayn)
ayo=int32(uint32(bg)>>8)
*_u8(a,uint32(hk))=uint8(ayo)
eS=65280
ayp=base.B2i32(bg&eS==eS)
if bg&eS==eS{goto Oj
}
aax=1
Ok: *_u8(a,uint32(hk+aax))=uint8(bg)
if bg&eS==eS{goto Ol
}
aay=2
Om:ayq=0
*_u8(a,uint32(hk+aay))=uint8(ayq)
if bg&eS==eS{goto On
}
aaz=hk+1
Oo:aaA=255
if bg&aaA==aaA{goto Op
}
aaB=1
Oq:aaC=aaz+aaB
goto Oa
Ob:aas=3
goto Oc
Od:aat=2
goto Oe
Of:aau=c4+2
goto Og
Oh:aaw=2
goto Oi
Oj:aax=2
goto Ok
Ol:aay=3
goto Om
On:aaz=hk+2
goto Oo
Op:aaB=2
goto Oq
gr:bh=int32(int64(hi<<(uint(hh)%32))|int64(int32(uint32(aaD)>>(uint(0-qI)%32))))
mY=int32(uint32(bh)>>24)
*_u8(a,uint32(be))=uint8(mY)
if bh&(-16843010-bh)&-2139062144!=0{goto Or
}
*_u8(a,uint32(be)+3)=uint8(bh)
ayB=int32(uint32(bh)>>8)
*_u8(a,uint32(be)+2)=uint8(ayB)
ayC=int32(uint32(bh)>>16)
*_u8(a,uint32(be)+1)=uint8(ayC)
aaP=be+4
Os:ayD= *_i32(a,uint32(b))
hm=aaP
qJ=qI+32
qK=ayD
goto d
Or:ayt=0
*_u8(a,uint32(be)+1)=uint8(ayt)
ayu=base.B2i32(mY==255)
if mY==255{goto Ot
}
aaF=2
Ou:ayv=0
*_u8(a,uint32(be+aaF))=uint8(ayv)
if mY==255{goto Ov
}
aaG=1
Ow:ayw=int32(uint32(bh)>>16)
*_u8(a,uint32(be+aaG))=uint8(ayw)
if mY==255{goto Ox
}
aaH=be+1
Oy:aaI=16711680
if bh&aaI==aaI{goto Oz
}
aaJ=1
OA:hl=aaH+aaJ
ayx=0
*_u8(a,uint32(hl)+1)=uint8(ayx)
ayy=int32(uint32(bh)>>8)
*_u8(a,uint32(hl))=uint8(ayy)
eT=65280
ayz=base.B2i32(bh&eT==eT)
if bh&eT==eT{goto OB
}
aaK=1
OC: *_u8(a,uint32(hl+aaK))=uint8(bh)
if bh&eT==eT{goto OD
}
aaL=2
OE:ayA=0
*_u8(a,uint32(hl+aaL))=uint8(ayA)
if bh&eT==eT{goto OF
}
aaM=hl+1
OG:aaN=255
if bh&aaN==aaN{goto OH
}
aaO=1
OI:aaP=aaM+aaO
goto Os
Ot:aaF=3
goto Ou
Ov:aaG=2
goto Ow
Ox:aaH=be+2
goto Oy
Oz:aaJ=2
goto OA
OB:aaK=2
goto OC
OD:aaL=3
goto OE
OF:aaM=hl+2
goto OG
OH:aaO=2
goto OI
gs:aaQ=1
aaR=hm-hs
if aaR==0{qM=aaQ
goto e
}
ayE= *_i32(a,uint32(c))
ayF= *_i32(a,uint32(c)+4)
qL=aaR
xq=hs
xr=ayF
aaS=ayE
OJ:if uint32(qL)<uint32(xr){goto OK
}
eU=xr
OL:if eU!=0{goto OM
}
ON:ayG= *_i32(a,uint32(c))
aaT=ayG+eU
*_i32(a,uint32(c))=aaT
aaU= *_i32(a,uint32(c)+4)
aaV=aaU-eU
*_i32(a,uint32(c)+4)=aaV
if eU==aaU{goto OO
}
aaZ=aaV
aa0=aaT
OP:aa1=qL-eU
if aa1!=0{qL=aa1
xq=eU+xq
xr=aaZ
aaS=aa0
goto OJ
}
qM=aaQ
goto e
OK:eU=qL
goto OL
OM:base.MemoryCopy(m,aaS,xq,eU)
goto ON
OO:aaW= *_i32(a,uint32(c)+32)
xs= *_i32(a,uint32(aaW)+24)
ayH= *_i32(a,uint32(xs)+12)
ayI=m.T0[ayH].(func(*base.Module,int32)int32)(m,aaW)
a=m.M
ayJ=m.ExcPending
if ayJ!=0{goto a
}
if ayI!=0{aaX= *_i32(a,uint32(xs))
*_i32(a,uint32(c))=aaX
aaY= *_i32(a,uint32(xs)+4)
*_i32(a,uint32(c)+4)=aaY
aaZ=aaY
aa0=aaX
goto OP
}
qM=0
goto e
gt:hn=0
goto b
aG:aba=aa9
goto aH
}
func Fn30889(m*base.Module,l0 int32)int32{a:=m.M
var Au,Av,Aw,c,i,fM,f,g,r,fN,kI,j,Ax,d,Ay,fO int32
var kJ,fP,Az,kK,AA,kL,k,l,cN,v,b,kM,cO,fQ,cP,kN int32
var a8,fR,cQ,kO,kP,kQ,AB,AC,kR,fS,fT,AD,AE,AF,kS,AG int32
var AH,AI,AJ,AK,az,kT,AL,kU,AM,AN,AO,kV,kW,kX,AP,kY int32
var kZ,k0,k1,k2,k3,fU,k4,w,K,k5,a9,k6,k7,ba,k8,k9 int32
var cR,la,lb,bb,cS,cT,lc,ld,fV,cU,cV,le,bc,fW,bd,be int32
var AQ,lf,lg,lh,li,lj,AR,AS,lk,AT,AU,AV,AW,cW,ll,bf int32
var fX,cX,lm,ln,lo,AX,AY,lp,fY,fZ,AZ,A0,A1,lq,A2,A3 int32
var A4,A5,A6,aA,lr,A7,ls,A8,A9,Ba,lt,lu,lv,Bb,lw,lx int32
var ly,lz,lA,lB,f0,lC,x,L,lD,bg,lE,lF,bh,lG,lH,cY int32
var lI,lJ,bi,cZ,c0,lK,lL,f1,c1,c2,lM,bj,f2,bk,bl,Bc int32
var lN,lO,lP,lQ,lR,Bd,Be,lS,Bf,Bg,Bh,c3,lT,bm,f3,c4 int32
var lU,lV,lW,Bi,Bj,lX,f4,f5,Bk,Bl,Bm,lY,Bn,Bo,Bp,Bq int32
var Br,aB,ae,N,lZ,bn,l1,l2,bo,l3,l4,c5,l5,l6,bp,c6 int32
var c7,l7,l8,f6,c8,c9,l9,bq,f7,br,bs,Bs,ma,mb,mc,md int32
var me,Bt,Bu,mf,Bv,Bw,Bx,By,da,mg,bt,f8,db,mh,mi,mj int32
var Bz,BA,mk,f9,ga,BB,BC,BD,ml,BE,BF,BG,BH,BI,aC,af int32
var O,mm,bu,mn,mo,bv,mp,mq,dc,mr,ms,bw,dd,de,mt,mu int32
var gb,df,dg,mv,bx,gc,by,bz,BJ,mw,mx,my,mz,mA,BK,BL int32
var mB,BM,BN,BO,dh,mC,bA,gd,di,mD,mE,mF,BP,BQ,mG,ge int32
var gf,BR,BS,BT,mH,BU,BV,BW,BX,BY,aD,BZ,B0,B1,B2,B3 int32
var dj,mI,bB,gg,dk,mJ,mK,mL,B4,B5,mM,gh,gi,B6,B7,B8 int32
var mN,B9,Ca,Cb,Cc,Cd,aE,mO,mP,mQ,mR,mS,mT,bC,Ce,Cf int32
var mU,dl,mV,mW,mX,mY,mZ,Cg,m0,gj,m1,m2,m3,m4,Ch,Ci int32
var m5,y,m6,Cj,m7,dm,aF,gk,m8,m9,na,nb,z,A,gl,nc int32
var nd,ne,nf,s,ng,gm,nh,ni,nj,nk,gn,nl,nm,nn,no,np int32
var nq,gp,gq,nr,ns,nt,nu,gr,gs,nv,nw,nx,ny,aG,dn,Ck int32
var gt,gu,nz,gv,nA,nB,do,Cl,gw,gx,nC,gy,nD,nE,nF,Cm int32
var nG,Cn,Co,nH,nI,nJ,Cp,nK,nL,Cq,nM,Cr,nN,Cs,nO,Ct int32
var Cu,Cv,Cw,Cx,Cy,nP,nQ,Cz,nR,CA,CB,CC,CD,CE,CF,CG int32
var nS,dp,CH,CI,CJ,CK,nT,dq,CL,CM,CN,CO,nU,dr,CP,CQ int32
var CR,CS,nV,P,nW,CT,gz,bD,CU,nX,nY,nZ,n0,CV,CW,n1 int32
var n2,gA,gB,bE,aH,ds,gC,n3,CX,n4,gD,n5,gE,gF,n6,CY int32
var gG,n7,CZ,n8,C0,C1,n9,C2,C3,oa,C4,bF,C5,C6,C7,C8 int32
var gH,ob,oc,C9,Da,od,gI,oe,Db,of,gJ,Dc,og,gK,Dd,gL int32
var De,Df,Dg,oh,oi,Dh,Di,oj,Dj,Dk,Dl,Dm,Dn,Do,ok,Dp int32
var Dq,Dr,Ds,gM,ol,ag,Dt,bG,Du,gN,Dv,gO,Dw,om,dt,Dx int32
var Dy,gP,on,oo,op,oq,or,aI,aJ,os,Dz,DA,DB,ot,DC,DD int32
var gQ,DE,ou,DF,gR,du,DG,ov,aK,ow,ox,DH,dv,dw,DI,gS int32
var dx,bH,DJ,gT,DK,oy,DL,DM,oz,dy,DN,oA,DO,dz,gU,gV int32
var oB,oC,oD,oE,DP,dA,dB,dC,DQ,oF,DR,bI,dD,Q,dE,DS int32
var gW,aL,gX,oG,DT,oH,dF,dG,DU,gY,dH,gZ,bJ,DV,g0,DW int32
var g1,DX,oI,dI,DY,DZ,g2,oJ,oK,oL,oM,B,C,D0,dJ,D1 int32
var oN,g3,g4,dK,D2,g5,dL,oO,oP,oQ,D3,aM,bK,g6,D4,oR int32
var D5,oS,oT,oU,aN,bL,g7,oV,D6,oW,oX,dM,g8,oY,oZ,D7 int32
var bM,o0,D8,D9,g9,o1,o2,o3,o4,o5,o6,o7,o8,bN,bO,bP int32
var Ea,Eb,ha,Ec,o9,Ed,Ee,Ef,pa,Eg,Eh,Ei,Ej,Ek,hb,El int32
var Em,pb,pc,En,pd,Eo,Ep,hc,Eq,Er,hd,he,dN,pe,Es,pf int32
var h,hf,Et,pg,Eu,Ev,ph,pi,o,Ew,pj,pk,pl,pm,t,bQ int32
var hg,dO,dP,hh,Ex,n,dQ,Ey,D,ah,Ez,EA,pn,bR,hi,po int32
var hj,pp,dR,dS,pq,pr,ps,hk,dT,pt,pu,hl,hm,hn,pv,pw int32
var bS,ho,px,py,hp,pz,hq,dU,pA,pB,pC,pD,pE,pF,bT,dV int32
var dW,dX,dY,EB,dZ,EC,ED,EE,hr,pG,hs,EF,ht,hu,hv,d0 int32
var hw,pH,p,bU,bV,pI,pJ,u,pK,d1,EG,pL,pM,pN,ai,pO int32
var EH,pP,EI,pQ,EJ,pR,EK,pS,pT,hx,pU,pV,EL,pW,pX,pY int32
var hy,pZ,d2,p0,EM,p1,EN,p2,EO,p3,p4,EP,p5,bW,p6,hz int32
var p7,d3,d4,p8,p9,qa,hA,d5,qb,qc,hB,hC,hD,qd,qe,bX int32
var hE,qf,qg,hF,qh,hG,d6,qi,qj,qk,ql,qm,qn,bY,d7,d8 int32
var d9,ea,EQ,eb,ER,ES,ET,hH,qo,hI,EU,hJ,hK,hL,ec,hM int32
var qp,hN,qq,hO,qr,ed,ee,qs,qt,qu,hP,ef,qv,qw,hQ,hR int32
var hS,qx,qy,bZ,hT,qz,qA,hU,qB,hV,eg,qC,qD,qE,qF,qG int32
var qH,b0,eh,ei,ej,ek,EV,el,EW,EX,EY,hW,qI,hX,EZ,hY int32
var hZ,h0,em,h1,qJ,h2,qK,qL,qM,R,qN,E0,en,E1,qO,qP int32
var qQ,qR,h3,E2,E3,qS,E4,qT,E5,E6,qU,E7,E8,E9,Fa,Fb int32
var Fc,h4,qV,b1,Fd,Fe,Ff,Fg,Fh,qW,Fi,Fj,qX,Fk,Fl,Fm int32
var Fn,Fo,qY,Fp,Fq,qZ,Fr,Fs,q0,eo,Ft,Fu,q1,Fv,q2,q3 int32
var h5,q4,h6,Fw,Fx,Fy,q5,q6,q7,Fz,FA,q8,FB,FC,FD,FE int32
var FF,FG,FH,q9,FI,FJ,ep,FK,FL,FM,ra,FN,FO,h7,rb,b2 int32
var eq,FP,FQ,FR,rc,FS,FT,rd,FU,FV,FW,FX,FY,re,FZ,F0 int32
var rf,F1,F2,rg,F3,rh,ri,rj,F4,E,rk,rl,rm,h8,rn,h9 int32
var F5,F6,b3,ro,rp,rq,F7,F8,rr,F9,Ga,Gb,Gc,Gd,Ge,er int32
var aj,es,Gf,b4,b5,Gg,rs,Gh,rt,ia,ru,Gi,Gj,b6,b7,rv int32
var Gk,Gl,rw,ib,rx,Gm,Gn,ic,Go,Gp,Gq,id,et,Gr,ie,ry int32
var ak,Gs,Gt,rz,Gu,Gv,Gw,Gx,Gy,Gz,rA,GA,GB,GC,GD,GE int32
var GF,rB,GG,GH,rC,GI,GJ,GK,GL,GM,rD,GN,GO,rE,GP,GQ int32
var rF,eu,GR,ig,GS,GT,GU,GV,GW,rG,GX,rH,GY,ev,rI,GZ int32
var rJ,rK,G1,ih,G2,al,ii,ij,G3,rL,G5,rM,G6,G7,G8,G9 int32
var Ha,Hb,Hc,rN,rO,Hd,rP,He,Hf,Hg,Hh,Hi,Hj,Hk,Hl,rQ int32
var Hm,Hn,Ho,Hp,Hq,Hr,Hs,b8,ik,il,im,Ht,Hu,rR,Hv,Hw int32
var Hx,Hy,Hz,HA,HB,ew,S,am,in,b9,io,rS,aO,HC,HD,HE int32
var rT,HF,HG,HH,HI,HJ,HK,HL,rU,rV,HM,rW,HN,HO,HP,HQ int32
var HR,HS,HT,HU,rX,HV,HW,HX,HY,HZ,H0,H1,T,H2,rY,H3 int32
var H4,H5,H6,H7,H8,H9,ex,Ia,ip,iq,rZ,ir,r0,r1,is,Ib int32
var Ic,r2,an,Id,it,Ie,If,Ig,r3,iu,Ih,Ii,Ij,Ik,Il,Im int32
var In,Io,r4,Ip,r5,r6,Iq,Ir,r7,Is,It,Iu,Iv,Iw,Ix,Iy int32
var Iz,IA,IB,IC,ey,ID,IE,IF,iv,r8,iw,IG,IH,II,r9,sa int32
var IJ,IK,IL,sb,IM,IN,IO,IP,IQ,IR,IS,IT,sc,aP,IU,sd int32
var IV,IW,IX,ez,IY,IZ,se,I0,ix,I1,I2,sf,I3,I4,I5,iy int32
var I6,I7,sg,sh,si,sj,sk,iz,I8,I9,Ja,iA,Jb,Jc,iB,ca int32
var sl,ao,Jd,sm,sn,aQ,iC,eA,Je,iD,Jf,Jg,Jh,eB,so,sp int32
var sq,sr,iE,iF,ss,Ji,st,su,sv,sw,Jj,sx,sy,sz,cb,sA int32
var ap,Jk,sB,eC,sC,eD,eE,sD,Jl,iG,Jm,iH,Jn,Jo,iI,sE int32
var iJ,sF,sG,Jp,sH,Jq,sI,Jr,sJ,sK,sL,sM,Js,iK,Jt,sN int32
var Ju,Jv,sO,Jw,iL,sP,sQ,Jx,sR,iM,Jy,sS,Jz,JA,JB,JC int32
var sT,sU,JD,JE,JF,JG,JH,sV,JI,JJ,JK,JL,JM,sW,iN,JN int32
var sX,JO,JP,sY,JQ,JR,JS,JT,JU,JV,sZ,JW,JX,JY,JZ,J0 int32
var s0,iO,J1,J2,iP,J3,s1,J4,J5,J6,J7,J8,J9,Ka,Kb,Kc int32
var Kd,Ke,eF,Kf,eG,Kg,s2,Kh,Ki,s3,s4,Kj,Kk,s5,Kl,Km int32
var Kn,Ko,Kp,Kq,Kr,Ks,Kt,s6,s7,Ku,Kv,s8,Kw,Kx,Ky,Kz int32
var KA,KB,KC,s9,eH,KD,eI,ta,tb,KE,KF,KG,KH,KI,KJ,KK int32
var KL,KM,KN,KO,KP,KQ,KR,tc,KS,KT,KU,KV,KW,KX,KY,KZ int32
var K0,K1,K2,K3,td,K4,K5,K6,K7,K8,K9,La,Lb,Lc,Ld,Le int32
var Lf,Lg,Lh,Li,Lj,Lk,Ll,Lm,Ln,Lo,te,Lp,iQ,eJ,aR,iR int32
var tf,cc,iS,tg,Lq,th,iT,iU,ti,iV,iW,tj,aS,Lr,tk,tl int32
var tm,Ls,tn,Lt,Lu,Lv,Lw,Lx,Ly,eK,iX,to,iY,tp,Lz,tq int32
var tr,aT,LA,ts,tt,LB,iZ,LC,tu,LD,LE,LF,LG,tv,tw,tx int32
var LH,ty,LI,LJ,tz,LK,LL,LM,LN,eL,LO,LP,tA,LQ,LR,LS int32
var tB,LT,LU,LV,LW,LX,LY,tC,tD,LZ,aq,aU,cd,L0,L2,L3 int32
var tE,tF,tG,tH,tI,tJ,ce,tK,tL,tM,tN,tO,Ma,Mb,Mc,Md int32
var tP,tQ,tR,tS,cf,F,Me,Mf,tT,i0,tU,tV,tW,i1,Mg,Mh int32
var Mi,Mj,ar,Mk,i2,Ml,Mm,Mn,Mo,Mp,tX,tY,Mq,Mr,tZ,Ms int32
var Mt,Mu,Mv,Mw,Mx,My,t0,eM,Mz,eN,t1,t2,MA,MB,MC,MD int32
var ME,MF,MG,MH,MI,MJ,MK,ML,MM,MN,U,i3,eO,t3,t4,q int32
var aV,cg,MO,t5,t6,t7,t8,MP,MQ,MR,MS,t9,ua,ub,uc,ch int32
var G,MT,MU,ud,i4,ue,uf,ug,i5,MV,uh,ui,MW,MX,MY,uj int32
var MZ,M0,M1,M2,M3,M4,M5,M6,M7,M8,uk,M9,eP,i6,eQ,Na int32
var Nb,i7,eR,ul,i8,eS,Nc,i9,um,Nd,ja,Ne,Nf,jb,jc,un int32
var jd,uo,up,Ng,Nh,je,uq,Ni,jf,eT,ci,Nj,Nk,ur,us,ut int32
var aW,jg,eU,Nl,jh,Nm,Nn,No,eV,uu,uv,uw,ji,jj,ux,Np int32
var uy,uz,uA,jk,jl,uB,jm,uC,Nq,as,Nr,Ns,eW,jn,Nt,jo int32
var Nu,uD,eX,Nv,Nw,jp,uE,uF,uG,uH,uI,V,W,Nx,Ny,jq int32
var uJ,jr,uK,Nz,at,NA,NB,eY,js,NC,jt,ND,uL,eZ,NE,NF int32
var ju,uM,uN,uO,uP,uQ,X,Y,NG,jv,Z,NH,jw,uR,uS,e0 int32
var uT,e1,e2,NI,e3,jx,NJ,uU,NK,uV,NL,jy,uW,uX,uY,jz int32
var jA,uZ,NM,u0,u1,u2,NN,jB,u3,jC,u4,NO,au,NP,NQ,e4 int32
var jD,NR,jE,NS,u5,e5,NT,NU,jF,u6,u7,u8,u9,va,aa,ab int32
var jG,vb,av,NV,cj,NW,jH,NX,jI,NY,vc,e6,NZ,N0,jJ,vd int32
var ve,vf,vg,vh,aX,aY,jK,N1,vi,vj,e7,N2,vk,N3,N4,vl int32
var N5,N6,vm,vn,ck,N7,N8,N9,Oa,cl,Ob,vo,vp,Oc,vq,Od int32
var Oe,Of,e8,vr,jL,Og,e9,Oh,jM,fa,vs,vt,Oi,aZ,vu,jN int32
var vv,Oj,vw,Ok,vx,vy,vz,a0,cm,jO,vA,Ol,vB,vC,vD,H int32
var Om,On,Oo,fb,Op,vE,fc,Oq,vF,fd,Or,Os,vG,fe,Ot,vH int32
var ff,cn,Ou,Ov,jP,vI,jQ,vJ,vK,jR,Ow,vL,vM,jS,Ox,vN int32
var Oy,fg,vO,Oz,vP,OA,fh,vQ,fi,vR,fj,vS,OB,vT,OC,OD int32
var vU,vV,OE,vW,vX,vY,OF,vZ,v0,v1,v2,v3,v4,jT,jU,I int32
var ac,v5,co,v6,v7,cp,v8,v9,fk,wa,wb,cq,fl,fm,wc,wd int32
var jV,fn,fo,we,cr,jW,cs,ct,OG,wf,wg,wh,wi,wj,OH,OI int32
var wk,OJ,OK,OL,OM,wl,wm,ON,wn,wo,wp,wq,wr,ws,jX,wt int32
var J,ad,wu,cu,wv,ww,cv,wx,wy,fp,wz,wA,cw,fq,fr,wB int32
var wC,jY,fs,ft,wD,cx,jZ,cy,cz,OO,wE,wF,wG,wH,wI,OP int32
var OQ,wJ,OR,OS,OT,fu,wK,cA,j0,fv,wL,wM,wN,OU,OV,wO int32
var j1,j2,OW,OX,OY,wP,OZ,O0,O1,O2,O3,a1,aw,wQ,fw,O4 int32
var O5,O6,O7,O8,O9,Pa,Pb,Pc,Pd,Pe,Pf,Pg,j3,wR,ax,Ph int32
var cB,Pi,j4,Pj,j5,Pk,wS,fx,Pl,Pm,j6,wT,wU,wV,wW,wX int32
var a2,a3,Pn,j7,j8,wY,fy,cC,wZ,w0,w1,w2,Po,w3,Pp,Pq int32
var w4,j9,w5,w6,w7,w8,cD,w9,Pr,xa,Ps,fz,Pt,Pu,cE,xb int32
var Pv,Pw,Px,xc,Py,Pz,PA,xd,PB,PC,xe,xf,PD,PE,ka,kb int32
var xg,fA,cF,xh,xi,xj,xk,PF,xl,PG,kc,PH,kd,xm,xn,xo int32
var xp,cG,xq,PI,xr,PJ,cH,PK,PL,cI,xs,PM,PN,PO,xt,PP int32
var PQ,PR,xu,PS,PT,xv,xw,PU,fB,PV,PW,ke,xx,xy,PX,PY int32
var PZ,xz,P0,P1,xA,kf,xB,ay,P2,cJ,P3,kg,P4,kh,P5,xC int32
var fC,P6,P7,ki,xD,xE,xF,xG,xH,a4,a5,P8,kj,xI,P9,kk int32
var xJ,Qa,xK,Qb,Qc,xL,Qd,Qe,xM,Qf,cK,Qg,kl,xN,Qh,km int32
var xO,Qi,xP,Qj,Qk,xQ,Ql,Qm,xR,Qn,cL,kn,a6,xS,fD,xT int32
var Qo,xU,ko,kp,a7,xV,fE,xW,xX,xY,kq,xZ,x0,Qp,fF,Qq int32
var Qr,Qs,Qt,kr,Qu,fG,Qv,fH,x1,x2,Qw,Qx,x3,x4,x5,Qy int32
var Qz,x6,QA,x7,x8,QB,QC,x9,QD,QE,QF,ya,QG,ks,yb,yc int32
var QH,QI,yd,QJ,ye,kt,yf,yg,yh,yi,QK,yj,ku,yk,yl,ym int32
var yn,QL,QM,QN,QO,QP,QQ,QR,QS,yo,kv,kw,kx,yp,yq,yr int32
var ys,cM,yt,ky,fI,QT,kz,yu,yv,yw,QU,QV,QW,QX,yx,yy int32
var QY,QZ,Q0,Q1,Q2,yz,Q3,Q4,Q5,yA,Q6,Q7,Q8,yB,Q9,Ra int32
var yC,Rb,yD,yE,yF,yG,yH,yI,e int32
var kA,yJ,yK,yL,yM,Rc,kB,yN,yO,yP,yQ,Rd,kC,yR,yS,yT int64
var yU,Re,kD,yV,yW,yX,yY,Rf,kE,yZ,y0,y1,y2,Rg,kF,y3 int64
var y4,y5,y6,Rh,y7,fJ,y8,y9,za,zb,Ri,zc,fK,zd,ze,zf int64
var zg,Rj,Rk,Rl,Rm,Rn,Ro,Rp,Rq,Rr,Rs,zh,zi,zj,Rt,Ru int64
var Rv,Rw,Rx,zk,Ry,Rz,zl,zm,zn,zo,RA,zp,zq,zr,zs,RB int64
var zt,RC,RD,zu,zv,zw,zx,zy,zz,zA,RE,zB,RF,zC,zD,RG int64
var zE,zF,zG,zH,RH,zI,zJ,zK,zL,zM,zN,zO,zP,zQ,zR,zS int64
var zT,fL,zU,zV,zW,zX,RI,RJ,RK,zY,RL,zZ,z0,z1,z2,RM int64
var RN,z3,RO,RP,RQ,RR,z4,RS,z5,z6,z7,z8,z9,Aa,RT,Ab int64
var Ac,Ad,Ae,RU,Af,RV,RW,Ag,Ah,Ai,Aj,Ak,Al,RX,RY,RZ int64
var Am,R0,kG,An,Ao,Ap,Aq,R1,Ar,kH,As,At,R2 int64
_,_,_,_,_,_,_,_,_,_,_=AR,Bd,Bt,BK,Ck,Cl,CU,Ia,OH,OP,QT
Au=m.G0
Av=m.G4
if Au-Av<65536{goto bR
}
Aw=m.G0
c=Aw-16
m.G0=c
i=l0+40
fM=l0+264
f=l0+96
g=l0+68
r=l0+400
fN=1
bS:kI=0
*_i32(a,uint32(l0)+16)=kI
j= *_i32(a,uint32(l0)+316)
Ax= *_i32(a,uint32(l0)+320)
d=int32(*_u8(a,uint32(j+Ax)))
*_i32(a,uint32(l0)+332)=1
*_u8(a,uint32(l0)+328)=uint8(d)
Ay= *_i32(a,uint32(l0)+20)
fO=int32(*_u8(a,uint32(d)+uint32(_consts[3])))
kJ=int32(uint32(fO)>>4)
fP=Ay-kJ
*_i32(a,uint32(l0)+32)=fP
if fP<kI{goto bT
}
k=fP
bU:l=k+fO&15
*_i32(a,uint32(l0)+36)=l
cN= *_i32(a,uint32(l0)+24)
if cN<l{goto A
}
v= *_i32(a,uint32(l0)+28)
b=v+k<<2
switch d{case 0,1,2,3,4,5:goto bV
case 6,7:goto bW
case 8,9:goto bX
case 10:goto bY
case 11:goto bZ
case 12:goto b0
case 13:goto b1
case 14:goto b2
case 15:goto b3
case 16:goto b4
case 17:goto b5
case 18:goto b6
case 19:goto b7
case 20:goto b8
case 21:goto b9
case 22:goto ca
case 23:goto cb
case 24:goto cc
case 25:goto cd
case 26:goto ce
case 27:goto cf
case 28:goto cg
case 29:goto ch
case 30:goto ci
case 31:goto cj
case 32:goto ck
case 33,89,126,127:goto a
case 34:goto cl
case 35:goto cm
case 36:goto cn
case 37:goto co
case 38:goto cp
case 39:goto cq
case 40:goto cr
case 41:goto cs
case 42:goto ct
case 43:goto cu
case 44:goto cv
case 45:goto cw
case 46,47:goto cx
case 48,49:goto cy
case 50,51:goto cz
case 52,53:goto cA
case 54,55:goto cB
case 56:goto cC
case 57:goto cD
case 58,59:goto cE
case 60:goto cF
case 61:goto cG
case 62,63:goto cH
case 64:goto cI
case 65:goto cJ
case 66:goto cK
case 67:goto cL
case 68:goto cM
case 69:goto cN
case 70,71:goto cO
case 72:goto cP
case 73,74:goto cQ
case 75:goto cR
case 76:goto cS
case 77:goto cT
case 78:goto cU
case 79:goto cV
case 80:goto cW
case 81:goto cX
case 82:goto cY
case 83:goto cZ
case 84:goto c0
case 85:goto c1
case 86:goto c2
case 87:goto c3
case 88:goto c4
case 90:goto c5
case 91:goto c6
case 92:goto c7
case 93:goto c8
case 94:goto c9
case 95:goto da
case 96:goto db
case 97:goto dc
case 98:goto dd
case 99:goto de
case 100:goto df
case 101:goto dg
case 102:goto dh
case 103:goto di
case 104,105,106,107:goto dj
case 108,109,110,111:goto dk
case 112:goto dl
case 113,114:goto dm
case 115,116,117:goto dn
case 118:goto do
case 119:goto dp
case 120:goto dq
case 121:goto dr
case 122:goto ds
case 123:goto dt
case 124:goto du
case 125:goto dv
case 128:goto dw
case 129:goto dx
case 130:goto dy
case 131,132:goto dz
case 133:goto dA
case 134,135:goto dB
case 136:goto dC
case 137:goto dD
case 138:goto dE
case 139:goto dF
case 140:goto dG
case 141:goto dH
case 142:goto dI
case 143,144:goto dJ
case 145:goto dK
case 146:goto dL
default:}
if 224<=uint32(d){goto dM
}
if 192<=uint32(d){goto dN
}
if 184<=uint32(d){goto dO
}
if 176<=uint32(d){goto dP
}
jl=128
uB=16
jm= *_i32(a,uint32(l0)+380)
if jm==0{V=jl
W=uB
goto g
}
uC= *_i32(a,uint32(l0)+372)
if uC==0{V=jl
W=uB
goto g
}
Nq=int32(*_u8(a,uint32(l0)+328))
as=jm
dQ:Nr=int32(*_u8(a,uint32(as+12)))
if Nq!=Nr{goto ai
}
Ns=int32(*_u8(a,uint32(as+16)))
if Ns==0{goto ai
}
eW=16
jn= *_i32(a,uint32(l0)+392)
Nt= *_i32(a,uint32(l0)+396)
if Nt<=jn{goto dR
}
jo=1
*_i32(a,uint32(l0)+392)=jn+jo
Nu= *_i32(a,uint32(l0)+400)
uD=4
eX=Nu+jn<<(uint(uD)%32)
Nv= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(eX))=Nv
*_i32(a,uint32(eX)+12)=as
*_i32(a,uint32(eX)+8)=jo
Nw= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(eX)+4)=Nw+jo
jp= *_i32(a,uint32(as))
if uint32(jp-uD)<4294967293{goto dS
}
uE=l0+400+jp<<3
uF= *_i32(a,uint32(uE))
if uF==0{goto dT
}
uG= *_i32(a,uint32(as+4))
uH= *_i32(a,uint32(uE)+4)
if uH<uG{goto dU
}
*_i32(a,uint32(l0)+324)=uH
*_i32(a,uint32(l0)+316)=uF
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=uG
V=jp
W=312
g: *_i32(a,uint32(l0+W))=V
a:yA= *_i32(a,uint32(l0)+16)
if yA!=0{e=yA
goto d
}
Q6= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+20)=Q6
Q7= *_i32(a,uint32(l0)+320)
Q8= *_i32(a,uint32(l0)+332)
yB=Q7+Q8
*_i32(a,uint32(l0)+320)=yB
Q9= *_i32(a,uint32(l0)+324)
if yB<Q9{goto dV
}
Ra= *_i32(a,uint32(l0)+392)
if Ra<=0{goto aj
}
e:yC=131
*_i32(a,uint32(l0)+16)=yC
e=yC
d:m.G0=c+16
return e
bR:base.Wasm_trap_unreachable()
for{}
A:yI=130
*_i32(a,uint32(l0)+16)=yI
e=yI
goto d
dW:yH=139
*_i32(a,uint32(l0)+16)=yH
e=yH
goto d
dX:if fN!=1000000{fN=fN+1
goto bS
}
goto dW
c:yG=134
*_i32(a,uint32(l0)+16)=yG
e=yG
goto d
ak:yF=156
*_i32(a,uint32(l0)+16)=yF
e=yF
goto d
al:yE=140
*_i32(a,uint32(l0)+16)=yE
e=yE
goto d
B:yD=137
*_i32(a,uint32(l0)+16)=yD
e=yD
goto d
aj:e=0
goto d
dV:Rb=int32(*_u8(a,uint32(l0)+460))
if Rb==0{goto dX
}
goto aj
k: *_i32(a,uint32(l0)+256)=1
goto a
dY:Q5=int32(*_u8(a,uint32(l0)+462))
if Q5==0{goto k
}
*_i32(a,uint32(l0)+16)=134
goto k
c5:Q3= *_i32(a,uint32(b))
if Q3==0{goto dZ
}
Q4= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(Q4!=0)
goto a
c6:Q1= *_i32(a,uint32(b))
if Q1!=0{goto d0
}
Q2= *_i32(a,uint32(b)+4)
yz=base.B2i32(Q2!=0)
d1: *_i32(a,uint32(b))=yz
goto a
c7:Q0= *_i32(a,uint32(b))
*_i32(a,uint32(b))=base.B2i32(Q0==0)
goto a
c8:Fn30907(m,l0,b)
a=m.M
QZ=m.ExcPending
if QZ!=0{goto b
}
goto a
c9:QY= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+296)=uint16(QY)
goto a
da:yx= *_i32(a,uint32(b))
if 7<=uint32(yx){goto d2
}
*_u16(a,uint32(l0)+298)=uint16(yx)
goto a
db:QW= *_i32(a,uint32(b)+4)
QX= *_i32(a,uint32(b))
*_i32(a,uint32(b))=QW+QX
goto a
dc:QU= *_i32(a,uint32(b))
QV= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=QU-QV
goto a
dd:cM= *_i32(a,uint32(b)+4)
if cM==0{goto d3
}
ky= *_i32(a,uint32(b))
fI=0
Ar=base.I64_extend_i32_s(cM)
QT=base.B2i32(cM<fI)
if cM<fI{goto d4
}
kH=Ar
d5:if kH==0{goto d6
}
As=base.I64_extend_i32_s(ky)
if ky<0{goto d7
}
At=As
d8:R2=base.I64_div_u_s(At<<6,kH)
kz=base.I32_wrap_i64(R2)
d9:yu=ky>>31|1
if cM<fI{goto ea
}
yv=yu
eb:if yv<0{goto ec
}
yw=kz
ed: *_i32(a,uint32(b))=yw
goto a
de:kv= *_i32(a,uint32(b))
kw= *_i32(a,uint32(b)+4)
kG=base.I64_extend_i32_s(int32(64))
if kG==0{goto ee
}
An=base.I64_extend_i32_s(kw)
if kw<0{goto ef
}
Ao=An
eg:Ap=base.I64_extend_i32_s(kv)
if kv<0{goto eh
}
Aq=Ap
ei:R1=base.I64_div_u_s(Ao*Aq+int64(uint64(kG)>>1),kG)
kx=base.I32_wrap_i64(R1)
ej:yp=0
yq=kv>>31|1
if kw<yp{goto ek
}
yr=yq
el:if yr<0{goto em
}
ys=kx
en: *_i32(a,uint32(b))=ys
goto a
df:yo= *_i32(a,uint32(b))
if 0<=yo{goto a
}
*_i32(a,uint32(b))=0-yo
goto a
dg:QS= *_i32(a,uint32(b))
*_i32(a,uint32(b))=0-QS
goto a
dh:QR= *_i32(a,uint32(b))
*_i32(a,uint32(b))=QR& -64
goto a
di:QQ= *_i32(a,uint32(b))
*_i32(a,uint32(b))=(QQ+63)& -64
goto a
dj:QK=int32(*_u8(a,uint32(l0)+513))
if QK!=0{goto eo
}
QL= *_i32(a,uint32(b))
QM= *_i32(a,uint32(fM+d&3<<2))
QN= *_i32(a,uint32(l0)+464)
QO=m.T0[QN].(func(*base.Module,int32,int32,int32)int32)(m,l0,QL,QM)
a=m.M
QP=m.ExcPending
if QP!=0{goto b
}
*_i32(a,uint32(b))=QO
goto a
dk:ye= *_i32(a,uint32(fM+d&3<<2))
kt= *_i32(a,uint32(b))
if 0<=kt{goto ep
}
yi=kt-ye
*_i32(a,uint32(b))=yi&(yi>>31)
goto a
dl:x7= *_i32(a,uint32(b))
x8= *_i32(a,uint32(l0)+336)
if uint32(x8)<=uint32(x7){goto eq
}
QC= *_i32(a,uint32(l0)+308)
if QC!=3{goto am
}
x9= *_i32(a,uint32(l0)+348)
QD= *_i32(a,uint32(l0)+340)
if x9==QD{goto am
}
QE= *_i32(a,uint32(l0)+8)
QF= *_i32(a,uint32(l0)+344)
ya=Fn30786(m,QE,4,QF,x8,x9,c)
a=m.M
QG=m.ExcPending
if QG!=0{goto b
}
*_i32(a,uint32(l0)+348)=ya
ks= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+16)=ks
if ks!=0{e=ks
goto d
}
yb= *_i32(a,uint32(l0)+336)
*_i32(a,uint32(l0)+344)=yb
yc=yb<<2
if yc!=0{goto er
}
es:QI= *_i32(a,uint32(l0)+348)
*_i32(a,uint32(l0)+340)=QI
yd= *_i32(a,uint32(l0)+16)
if yd!=0{e=yd
goto d
}
am:QJ= *_i32(a,uint32(l0)+340)
RY=int64(*_i32(a,uint32(l0)+224))
RZ=int64(*_i32(a,uint32(b)+4))
Am=RY*RZ
R0=int64(uint64(Am+Am>>63+32768)>>16)
*_u32(a,uint32(QJ+x7<<2))=uint32(R0)
goto a
dm:Fn30907(m,l0,b)
a=m.M
QA=m.ExcPending
if QA!=0{goto b
}
goto a
dn:kq= *_i32(a,uint32(b))
xZ=0
x0=int32(uint32(l)>>1)
if base.B2i32(xZ<=kq)&base.B2i32(uint32(kq)<=uint32(x0))==xZ{goto et
}
fF=kq
eu: *_i32(a,uint32(l0)+36)=l-fF<<1
Qq= *_i32(a,uint32(l0)+496)
Qr=m.T0[Qq].(func(*base.Module,int32)int32)(m,l0)
a=m.M
Qs=m.ExcPending
if Qs!=0{goto b
}
Qt=int32(*_u16(a,uint32(l0)+296))
kr=Qr-Qt
Qu=int32(*_u8(a,uint32(l0)+328))
switch Qu-116{case 0:goto ev
case 1:goto ew
default:fG=kr
}
an:if 15<uint32(fG){goto a
}
if fF==0{goto a
}
Qv=int32(*_u16(a,uint32(l0)+298))
fH=v+k<<2-8
x1=fF
ex:x2= *_i32(a,uint32(fH+4))
Qw= *_i32(a,uint32(l0)+336)
if uint32(Qw)<=uint32(x2){goto ey
}
x3= *_i32(a,uint32(fH))
if x3&240!=fG<<4{goto ao
}
x4=x3&15
if 7<uint32(x4){goto ez
}
x5= -8
eA:Qy= *_i32(a,uint32(l0)+508)
m.T0[Qy].(func(*base.Module,int32,int32,int32))(m,l0,x2,(x5+x4)<<(uint(6-Qv)%32))
a=m.M
Qz=m.ExcPending
if Qz!=0{goto b
}
ao:x6=x1-1
if x6!=0{fH=fH-8
x1=x6
goto ex
}
goto a
do:kp= *_i32(a,uint32(b))
a7=int32(*_u16(a,uint32(int32(uint32(kp)>>5)&6)+uint32(_consts[4])))
xV=int32(uint32(kp)>>4)&3
switch xV-1{case 0:goto eB
case 1:goto eC
case 2:goto eD
default:fE=xV
}
L: *_i32(a,uint32(l0)+464)=19673
*_i32(a,uint32(l0)+260)=6
xW=8
*_i32(a,uint32(l0)+452)=int32(uint32(fE)>>(uint(xW)%32))
*_i32(a,uint32(l0)+448)=int32(uint32(a7)>>(uint(xW)%32))
xX=kp&15
if xX!=0{goto eE
}
xY=a7-256
eF: *_i32(a,uint32(l0)+456)=xY>>8
goto a
dp:kn= *_i32(a,uint32(b))
a6=int32(*_u16(a,uint32(int32(uint32(kn)>>5)&6)+uint32(_consts[5])))
xS=int32(uint32(kn)>>4)&3
switch xS-1{case 0:goto eG
case 1:goto eH
case 2:goto eI
default:fD=xS
}
M: *_i32(a,uint32(l0)+464)=19672
*_i32(a,uint32(l0)+260)=7
xT=kn&15
if xT!=0{goto eJ
}
xU=a6-1
eK:ko=8
*_i32(a,uint32(l0)+456)=xU>>(uint(ko)%32)
*_i32(a,uint32(l0)+452)=int32(uint32(fD)>>(uint(ko)%32))
*_i32(a,uint32(l0)+448)=int32(uint32(a6)>>(uint(ko)%32))
goto a
dq:Qg= *_i32(a,uint32(b)+4)
if Qg==0{goto a
}
kl=132
xN= *_i32(a,uint32(b))
if xN|k==0{cL=kl
goto N
}
Qh= *_i32(a,uint32(l0)+320)
km=Qh+xN
*_i32(a,uint32(l0)+320)=km
if km<0{cL=kl
goto N
}
xO= *_i32(a,uint32(l0)+392)
if 0<xO{goto eL
}
eM:xQ=0
*_i32(a,uint32(l0)+332)=xQ
Ql= *_i32(a,uint32(b))
if xQ<=Ql{goto a
}
Qm= *_i32(a,uint32(l0)+532)
xR=Qm+1
*_i32(a,uint32(l0)+532)=xR
Qn= *_i32(a,uint32(l0)+536)
if uint32(xR)<=uint32(Qn){goto a
}
cL=139
N: *_i32(a,uint32(l0)+16)=cL
e=cL
goto d
dr:P8= *_i32(a,uint32(b)+4)
if P8!=0{goto a
}
kj=132
xI= *_i32(a,uint32(b))
if xI|k==0{cK=kj
goto O
}
P9= *_i32(a,uint32(l0)+320)
kk=P9+xI
*_i32(a,uint32(l0)+320)=kk
if kk<0{cK=kj
goto O
}
xJ= *_i32(a,uint32(l0)+392)
if 0<xJ{goto eN
}
eO:xL=0
*_i32(a,uint32(l0)+332)=xL
Qd= *_i32(a,uint32(b))
if xL<=Qd{goto a
}
Qe= *_i32(a,uint32(l0)+532)
xM=Qe+1
*_i32(a,uint32(l0)+532)=xM
Qf= *_i32(a,uint32(l0)+536)
if uint32(xM)<=uint32(Qf){goto a
}
cK=139
O: *_i32(a,uint32(l0)+16)=cK
e=cK
goto d
ds: *_i32(a,uint32(l0)+464)=19671
*_i32(a,uint32(l0)+260)=5
goto a
dt:kf= *_i32(a,uint32(l0)+380)
if kf==0{goto P
}
xB= *_i32(a,uint32(l0)+372)
if xB==0{goto P
}
ay=kf
eP:P2=int32(*_u8(a,uint32(ay+12)))
if P2!=123{goto ap
}
cJ=16
P3=int32(*_u8(a,uint32(ay+cJ)))
if P3==0{goto ap
}
kg= *_i32(a,uint32(l0)+392)
P4= *_i32(a,uint32(l0)+396)
if P4<=kg{goto eQ
}
kh=1
*_i32(a,uint32(l0)+392)=kg+kh
P5= *_i32(a,uint32(l0)+400)
xC=4
fC=P5+kg<<(uint(xC)%32)
P6= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(fC))=P6
*_i32(a,uint32(fC)+12)=ay
*_i32(a,uint32(fC)+8)=kh
P7= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(fC)+4)=P7+kh
ki= *_i32(a,uint32(ay))
if uint32(ki-xC)<4294967293{goto eR
}
xD=r+ki<<3
xE= *_i32(a,uint32(xD))
if xE==0{goto eS
}
xF= *_i32(a,uint32(ay+4))
xG= *_i32(a,uint32(xD)+4)
if xG<xF{goto eT
}
*_i32(a,uint32(l0)+324)=xG
*_i32(a,uint32(l0)+316)=xE
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=xF
a4=312
a5=ki
l: *_i32(a,uint32(l0+a4))=a5
goto a
du: *_i32(a,uint32(l0)+464)=19670
*_i32(a,uint32(l0)+260)=4
goto a
dv: *_i32(a,uint32(l0)+464)=19669
*_i32(a,uint32(l0)+260)=3
goto a
dw:fB= *_i32(a,uint32(l0)+256)
if l<fB{goto eU
}
*_i32(a,uint32(l0)+36)=l-fB
if fB==0{goto C
}
PW= *_i32(a,uint32(l0)+516)
if PW==7{goto C
}
ke=v+k<<2-4
xx=fB
eV:xy=int32(*_u16(a,uint32(ke)))
PX=int32(*_u16(a,uint32(l0)+124))
if uint32(PX)<=uint32(xy){goto eW
}
PZ= *_i32(a,uint32(l0)+140)
xz=PZ+xy
P0=int32(*_u8(a,uint32(xz)))
P1=P0^1
*_u8(a,uint32(xz))=uint8(P1)
eX:xA=xx-1
if xA!=0{ke=ke-4
xx=xA
goto eV
}
C: *_i32(a,uint32(l0)+256)=1
goto a
dx:PE= *_i32(a,uint32(l0)+516)
if PE==7{goto a
}
ka= *_i32(a,uint32(b)+4)
kb=ka&65535
xg=int32(*_u16(a,uint32(l0)+124))
if uint32(xg)<=uint32(kb){goto aq
}
fA= *_i32(a,uint32(b))
cF=fA&65535
if uint32(xg)<=uint32(cF){goto aq
}
if uint32(kb)<uint32(cF){goto a
}
xh=(ka-fA+1)&3
if xh!=0{goto eY
}
xo=fA
xp=cF
eZ:if uint32(kb-cF)<3{goto a
}
cG=xo
xq=xp
e0:PI= *_i32(a,uint32(l0)+140)
xr=PI+xq
PJ=int32(*_u8(a,uint32(xr)))
cH=1
PK=PJ|cH
*_u8(a,uint32(xr))=uint8(PK)
PL= *_i32(a,uint32(l0)+140)
cI=65535
xs=PL+(cG+cH)&cI
PM=int32(*_u8(a,uint32(xs)))
PN=PM|cH
*_u8(a,uint32(xs))=uint8(PN)
PO= *_i32(a,uint32(l0)+140)
xt=PO+(cG+2)&cI
PP=int32(*_u8(a,uint32(xt)))
PQ=PP|cH
*_u8(a,uint32(xt))=uint8(PQ)
PR= *_i32(a,uint32(l0)+140)
xu=PR+(cG+3)&cI
PS=int32(*_u8(a,uint32(xu)))
PT=PS|cH
*_u8(a,uint32(xu))=uint8(PT)
xv=cG+4
xw=xv&cI
if uint32(xw)<=uint32(ka&cI){cG=xv
xq=xw
goto e0
}
goto a
dy:Pn= *_i32(a,uint32(l0)+516)
if Pn==7{goto a
}
j7= *_i32(a,uint32(b)+4)
j8=j7&65535
wY=int32(*_u16(a,uint32(l0)+124))
if uint32(wY)<=uint32(j8){goto ar
}
fy= *_i32(a,uint32(b))
cC=fy&65535
if uint32(wY)<=uint32(cC){goto ar
}
if uint32(j8)<uint32(cC){goto a
}
wZ=(j7-fy+1)&3
if wZ!=0{goto e1
}
w7=fy
w8=cC
e2:if uint32(j8-cC)<3{goto a
}
cD=w7
w9=w8
e3:Pr= *_i32(a,uint32(l0)+140)
xa=Pr+w9
Ps=int32(*_u8(a,uint32(xa)))
fz=254
Pt=Ps&fz
*_u8(a,uint32(xa))=uint8(Pt)
Pu= *_i32(a,uint32(l0)+140)
cE=65535
xb=Pu+(cD+1)&cE
Pv=int32(*_u8(a,uint32(xb)))
Pw=Pv&fz
*_u8(a,uint32(xb))=uint8(Pw)
Px= *_i32(a,uint32(l0)+140)
xc=Px+(cD+2)&cE
Py=int32(*_u8(a,uint32(xc)))
Pz=Py&fz
*_u8(a,uint32(xc))=uint8(Pz)
PA= *_i32(a,uint32(l0)+140)
xd=PA+(cD+3)&cE
PB=int32(*_u8(a,uint32(xd)))
PC=PB&fz
*_u8(a,uint32(xd))=uint8(PC)
xe=cD+4
xf=xe&cE
if uint32(xf)<=uint32(j7&cE){cD=xe
w9=xf
goto e3
}
goto a
dz:j3= *_i32(a,uint32(l0)+380)
if j3==0{goto Q
}
wR= *_i32(a,uint32(l0)+372)
if wR==0{goto Q
}
ax=j3
e4:Ph=int32(*_u8(a,uint32(ax+12)))
if d!=Ph{goto as
}
cB=16
Pi=int32(*_u8(a,uint32(ax+cB)))
if Pi==0{goto as
}
j4= *_i32(a,uint32(l0)+392)
Pj= *_i32(a,uint32(l0)+396)
if Pj<=j4{goto e5
}
j5=1
*_i32(a,uint32(l0)+392)=j4+j5
Pk= *_i32(a,uint32(l0)+400)
wS=4
fx=Pk+j4<<(uint(wS)%32)
Pl= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(fx))=Pl
*_i32(a,uint32(fx)+12)=ax
*_i32(a,uint32(fx)+8)=j5
Pm= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(fx)+4)=Pm+j5
j6= *_i32(a,uint32(ax))
if uint32(j6-wS)<4294967293{goto e6
}
wT=r+j6<<3
wU= *_i32(a,uint32(wT))
if wU==0{goto e7
}
wV= *_i32(a,uint32(ax+4))
wW= *_i32(a,uint32(wT)+4)
if wW<wV{goto e8
}
*_i32(a,uint32(l0)+324)=wW
*_i32(a,uint32(l0)+316)=wU
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=wV
a2=312
a3=j6
m: *_i32(a,uint32(l0+a2))=a3
goto a
dA:aw= *_i32(a,uint32(b))
wQ=255
fw=aw&wQ
if fw==wQ{goto e9
}
if fw!=0{goto fa
}
fb:Pg=0
*_u8(a,uint32(l0)+302)=uint8(Pg)
goto a
dB:vS=int32(*_u16(a,uint32(b)))
OB=int32(*_u16(a,uint32(g)))
if uint32(vS)<uint32(OB){goto fc
}
fd:OD=int32(*_u8(a,uint32(l0)+462))
if OD==0{goto a
}
goto c
dC:H= *_i32(a,uint32(b))
if H&1!=0{goto fe
}
fb=0
ff:if H&2!=0{goto fg
}
fc=fb
fh:if H&4!=0{goto fi
}
fd=fc
fj:if H&8!=0{goto fk
}
fe=fd
fl:if H&32!=0{goto fm
}
ff=fe
fn:cn= *_i32(a,uint32(l0))
Ou= *_i32(a,uint32(cn)+96)
Ov= *_i32(a,uint32(Ou)+56)
if Ov!=40{fj=ff
goto R
}
jP= *_i32(a,uint32(l0)+520)
if jP==2{fj=ff
goto R
}
vI=H<<7
jQ=ff|vI&8192
if jP!=4{goto fo
}
vJ=jQ|32768
fp:if H&256!=0{goto fq
}
vK=jQ
fr:jR=vK|vI&131072
if H&2048!=0{goto fs
}
fi=jR
ft:if H&4096==0{fj=fi
goto R
}
if uint32(jP-2)<3{goto fu
}
vR=fi|524288
fv:fj=vR
R: *_i32(a,uint32(b))=fj
goto a
dD:Of= *_i32(a,uint32(l0)+308)
if Of==3{goto ak
}
e8= *_i32(a,uint32(l0)+380)
if e8==0{goto fw
}
vr= *_i32(a,uint32(l0)+372)
jL=e8+vr*20
if vr==0{fa=e8
goto at
}
Og= *_i32(a,uint32(b))
e9=e8
fx:Oh= *_i32(a,uint32(e9+12))
if Oh==Og{fa=e9
goto at
}
jM=e9+20
if uint32(jM)<uint32(jL){e9=jM
goto fx
}
fa=jM
at:if fa!=jL{aZ=fa
goto fy
}
vs=jL
fz:vt= *_i32(a,uint32(l0)+372)
Oi= *_i32(a,uint32(l0)+376)
if uint32(Oi)<=uint32(vt){goto au
}
*_i32(a,uint32(l0)+372)=vt+1
aZ=vs
fy:vu= *_i32(a,uint32(b))
if 256<=uint32(vu){goto au
}
jN=1
vv= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(aZ)+4)=vv+jN
*_i32(a,uint32(aZ)+12)=vu
*_u8(a,uint32(aZ)+16)=uint8(jN)
Oj= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(aZ))=Oj
vw= *_i32(a,uint32(b))
Ok= *_i32(a,uint32(l0)+388)
if uint32(Ok)<uint32(vw){goto fA
}
fB:vx= *_i32(a,uint32(l0)+324)
vy=vv
vz=jN
fC:a0=vy+vz
*_i32(a,uint32(l0)+320)=a0
if vx<=a0{goto e
}
cm=int32(*_u8(a,uint32(a0+j)))
*_u8(a,uint32(l0)+328)=uint8(cm)
jO=int32(*_i8(a,uint32(cm)+uint32(_consts[6])))
*_i32(a,uint32(l0)+332)=jO
if cm&254==64{goto fD
}
vC=jO
fE:switch cm-44{case 0:goto B
case 1:goto fF
default:}
if cm==137{goto B
}
vy=a0
vz=vC
goto fC
dE:RX= *_i64(a,uint32(b)+4)
Oe= *_i32(a,uint32(b))
*_i32(a,uint32(b)+8)=Oe
*_i64(a,uint32(b))=RX
goto a
dF:vq= *_i32(a,uint32(b)+4)
Od= *_i32(a,uint32(b))
if vq<=Od{goto a
}
*_i32(a,uint32(b))=vq
goto a
dG:vp= *_i32(a,uint32(b)+4)
Oc= *_i32(a,uint32(b))
if Oc<=vp{goto a
}
*_i32(a,uint32(b))=vp
goto a
dH:vo= *_i32(a,uint32(b))
if vo<0{goto a
}
*_i32(a,uint32(l0)+304)=vo&65535
goto a
dI:jK= *_i32(a,uint32(b)+4)
if uint32(jK-4)<=4294967292{goto fG
}
vi=1
vj=vi<<(uint(jK-vi)%32)
e7= *_i32(a,uint32(b))
if e7==0{goto av
}
if e7==vj{goto av
}
N2=int32(*_u8(a,uint32(l0)+462))
if N2==0{goto a
}
goto c
dJ:jG= *_i32(a,uint32(l0)+380)
if jG==0{goto S
}
vb= *_i32(a,uint32(l0)+372)
if vb==0{goto S
}
av=jG
fH:NV=int32(*_u8(a,uint32(av+12)))
if d!=NV{goto aw
}
cj=16
NW=int32(*_u8(a,uint32(av+cj)))
if NW==0{goto aw
}
jH= *_i32(a,uint32(l0)+392)
NX= *_i32(a,uint32(l0)+396)
if NX<=jH{goto fI
}
jI=1
*_i32(a,uint32(l0)+392)=jH+jI
NY= *_i32(a,uint32(l0)+400)
vc=4
e6=NY+jH<<(uint(vc)%32)
NZ= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(e6))=NZ
*_i32(a,uint32(e6)+12)=av
*_i32(a,uint32(e6)+8)=jI
N0= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(e6)+4)=N0+jI
jJ= *_i32(a,uint32(av))
if uint32(jJ-vc)<4294967293{goto fJ
}
vd=r+jJ<<3
ve= *_i32(a,uint32(vd))
if ve==0{goto fK
}
vf= *_i32(a,uint32(av+4))
vg= *_i32(a,uint32(vd)+4)
if vg<vf{goto fL
}
*_i32(a,uint32(l0)+324)=vg
*_i32(a,uint32(l0)+316)=ve
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=vf
aX=312
aY=jJ
n: *_i32(a,uint32(l0+aX))=aY
goto a
dK:NG= *_i32(a,uint32(l0))
jv= *_i32(a,uint32(NG)+784)
if jv!=0{goto fM
}
jB=128
u3=16
jC= *_i32(a,uint32(l0)+380)
if jC==0{aa=jB
ab=u3
goto h
}
u4= *_i32(a,uint32(l0)+372)
if u4==0{aa=jB
ab=u3
goto h
}
NO=int32(*_u8(a,uint32(l0)+328))
au=jC
fN:NP=int32(*_u8(a,uint32(au+12)))
if NO!=NP{goto ax
}
NQ=int32(*_u8(a,uint32(au+16)))
if NQ==0{goto ax
}
e4=16
jD= *_i32(a,uint32(l0)+392)
NR= *_i32(a,uint32(l0)+396)
if NR<=jD{goto fO
}
jE=1
*_i32(a,uint32(l0)+392)=jD+jE
NS= *_i32(a,uint32(l0)+400)
u5=4
e5=NS+jD<<(uint(u5)%32)
NT= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(e5))=NT
*_i32(a,uint32(e5)+12)=au
*_i32(a,uint32(e5)+8)=jE
NU= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(e5)+4)=NU+jE
jF= *_i32(a,uint32(au))
if uint32(jF-u5)<4294967293{goto fP
}
u6=l0+400+jF<<3
u7= *_i32(a,uint32(u6))
if u7==0{goto fQ
}
u8= *_i32(a,uint32(au+4))
u9= *_i32(a,uint32(u6)+4)
if u9<u8{goto fR
}
*_i32(a,uint32(l0)+324)=u9
*_i32(a,uint32(l0)+316)=u7
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=u8
aa=jF
ab=312
h: *_i32(a,uint32(l0+ab))=aa
goto a
dL:Nx= *_i32(a,uint32(l0))
Ny= *_i32(a,uint32(Nx)+784)
if Ny!=0{goto fS
}
jq=128
uJ=16
jr= *_i32(a,uint32(l0)+380)
if jr==0{X=jq
Y=uJ
goto i
}
uK= *_i32(a,uint32(l0)+372)
if uK==0{X=jq
Y=uJ
goto i
}
Nz=int32(*_u8(a,uint32(l0)+328))
at=jr
fT:NA=int32(*_u8(a,uint32(at+12)))
if Nz!=NA{goto ay
}
NB=int32(*_u8(a,uint32(at+16)))
if NB==0{goto ay
}
eY=16
js= *_i32(a,uint32(l0)+392)
NC= *_i32(a,uint32(l0)+396)
if NC<=js{goto fU
}
jt=1
*_i32(a,uint32(l0)+392)=js+jt
ND= *_i32(a,uint32(l0)+400)
uL=4
eZ=ND+js<<(uint(uL)%32)
NE= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(eZ))=NE
*_i32(a,uint32(eZ)+12)=at
*_i32(a,uint32(eZ)+8)=jt
NF= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(eZ)+4)=NF+jt
ju= *_i32(a,uint32(at))
if uint32(ju-uL)<4294967293{goto fV
}
uM=l0+400+ju<<3
uN= *_i32(a,uint32(uM))
if uN==0{goto fW
}
uO= *_i32(a,uint32(at+4))
uP= *_i32(a,uint32(uM)+4)
if uP<uO{goto fX
}
*_i32(a,uint32(l0)+324)=uP
*_i32(a,uint32(l0)+316)=uN
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=uO
X=ju
Y=312
i: *_i32(a,uint32(l0+Y))=X
goto a
fY:tj=129
*_i32(a,uint32(l0)+16)=tj
e=tj
goto d
bT:Az=int32(*_u8(a,uint32(l0)+462))
if Az!=0{goto fY
}
if kJ==0{goto az
}
kK=int32(uint32(fO)>>2)&60
if kK==0{goto az
}
AA= *_i32(a,uint32(l0)+28)
base.MemoryFill(m,AA,int32(0),kK)
az:kL=0
*_i32(a,uint32(l0)+32)=kL
k=kL
goto bU
c4:Lo= *_i32(a,uint32(b))
if Lo!=0{goto a
}
te=1
Lp= *_i32(a,uint32(l0)+320)
iQ=Lp+te
*_i32(a,uint32(l0)+320)=iQ
eJ= *_i32(a,uint32(l0)+324)
if eJ<=iQ{goto e
}
aR=iQ
iR=te
tf=1
aA:cc=int32(*_u8(a,uint32(aR+j)))
*_u8(a,uint32(l0)+328)=uint8(cc)
iS=int32(*_i8(a,uint32(cc)+uint32(_consts[6])))
*_i32(a,uint32(l0)+332)=iS
if cc&254==64{goto fZ
}
iT=iS
f0:if cc!=27{goto f1
}
if tf&1!=0{goto a
}
f2:iU=aR+iT
*_i32(a,uint32(l0)+320)=iU
if iU<eJ{aR=iU
goto aA
}
goto e
c3:Lk= *_i32(a,uint32(b))
Ll= *_i32(a,uint32(l0)+464)
Lm=m.T0[Ll].(func(*base.Module,int32,int32,int32)int32)(m,l0,Lk,0)
a=m.M
Ln=m.ExcPending
if Ln!=0{goto b
}
*_i32(a,uint32(b))=int32(uint32(Lm^-1)>>6)&1
goto a
c2:Lg= *_i32(a,uint32(b))
Lh= *_i32(a,uint32(l0)+464)
Li=m.T0[Lh].(func(*base.Module,int32,int32,int32)int32)(m,l0,Lg,0)
a=m.M
Lj=m.ExcPending
if Lj!=0{goto b
}
*_i32(a,uint32(b))=int32(uint32(Li)>>6)&1
goto a
c1:Le= *_i32(a,uint32(b))
Lf= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(Le!=Lf)
goto a
c0:Lc= *_i32(a,uint32(b))
Ld= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(Lc==Ld)
goto a
cZ:La= *_i32(a,uint32(b))
Lb= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(Lb<=La)
goto a
cY:K8= *_i32(a,uint32(b))
K9= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(K9<K8)
goto a
cX:K6= *_i32(a,uint32(b))
K7= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(K6<=K7)
goto a
cW:K4= *_i32(a,uint32(b))
K5= *_i32(a,uint32(b)+4)
*_i32(a,uint32(b))=base.B2i32(K4<K5)
goto a
cV:td=135
*_i32(a,uint32(l0)+16)=td
e=td
goto d
cU:K3=0
*_u8(a,uint32(l0)+300)=uint8(K3)
goto a
cT:K2=1
*_u8(a,uint32(l0)+300)=uint8(K2)
goto a
cS:KV= *_i32(a,uint32(l0))
KW= *_i32(a,uint32(KV)+96)
KX= *_i32(a,uint32(KW)+56)
if KX==35{goto f3
}
K1= *_i32(a,uint32(l0)+180)
*_i32(a,uint32(b))=K1
goto a
cR:KS= *_i32(a,uint32(l0)+496)
KT=m.T0[KS].(func(*base.Module,int32)int32)(m,l0)
a=m.M
KU=m.ExcPending
if KU!=0{goto b
}
*_i32(a,uint32(b))=KT
goto a
cQ:eF=int32(*_u16(a,uint32(b)))
Kf=int32(*_u16(a,uint32(i)))
if uint32(eF)<uint32(Kf){goto f4
}
f5:s2=0
Kh=int32(*_u8(a,uint32(l0)+462))
if Kh==s2{tc=s2
goto aB
}
*_i32(a,uint32(l0)+16)=134
*_i32(a,uint32(b))=0
goto a
cP:iO=int32(*_u16(a,uint32(b)))
J1=int32(*_u16(a,uint32(f)))
if uint32(J1)<=uint32(iO){goto f6
}
iP=iO<<3
J3= *_i32(a,uint32(l0)+104)
s1=iP+J3
J4= *_i32(a,uint32(s1))
J5= *_i32(a,uint32(s1)+4)
J6= *_i32(a,uint32(l0)+476)
J7=m.T0[J6].(func(*base.Module,int32,int32,int32)int32)(m,l0,J4,J5)
a=m.M
J8=m.ExcPending
if J8!=0{goto b
}
J9= *_i32(a,uint32(b)+4)
Ka= *_i32(a,uint32(l0)+488)
m.T0[Ka].(func(*base.Module,int32,int32,int32,int32))(m,l0,f,iO,J9-J7)
a=m.M
Kb=m.ExcPending
if Kb!=0{goto b
}
Kc=int32(*_u16(a,uint32(l0)+242))
if Kc!=0{goto a
}
Kd= *_i32(a,uint32(l0)+100)
Ke= *_i32(a,uint32(l0)+104)
RQ= *_i64(a,uint32(Ke+iP))
*_i64(a,uint32(Kd+iP))=RQ
goto a
cO:iN= *_i32(a,uint32(b))
JN=int32(*_u16(a,uint32(f)))
if uint32(JN)<=uint32(iN){goto f7
}
if d&1!=0{goto f8
}
JV= *_i32(a,uint32(l0)+104)
sZ=JV+iN<<3
JW= *_i32(a,uint32(sZ))
JX= *_i32(a,uint32(sZ)+4)
JY= *_i32(a,uint32(l0)+476)
JZ=m.T0[JY].(func(*base.Module,int32,int32,int32)int32)(m,l0,JW,JX)
a=m.M
J0=m.ExcPending
if J0!=0{goto b
}
s0=JZ
f9: *_i32(a,uint32(b))=s0
goto a
cN:sV= *_i32(a,uint32(b))
JI= *_i32(a,uint32(l0)+336)
if uint32(JI)<=uint32(sV){goto ga
}
JK= *_i32(a,uint32(l0)+500)
JL=m.T0[JK].(func(*base.Module,int32,int32)int32)(m,l0,sV)
a=m.M
JM=m.ExcPending
if JM!=0{goto b
}
sW=JL
gb: *_i32(a,uint32(b))=sW
goto a
cM:sU= *_i32(a,uint32(b))
JD= *_i32(a,uint32(l0)+336)
if uint32(JD)<=uint32(sU){goto gc
}
JF= *_i32(a,uint32(b)+4)
JG= *_i32(a,uint32(l0)+504)
m.T0[JG].(func(*base.Module,int32,int32,int32))(m,l0,sU,JF)
a=m.M
JH=m.ExcPending
if JH!=0{goto b
}
goto a
cL:sS= *_i32(a,uint32(b))
Jz=int32(*_u16(a,uint32(l0)+432))
if uint32(Jz)<=uint32(sS){goto gd
}
JB= *_i32(a,uint32(l0)+436)
JC= *_i32(a,uint32(JB+sS<<2))
sT=JC
ge: *_i32(a,uint32(b))=sT
goto a
cK:sL= *_i32(a,uint32(b))
sM=int32(*_u16(a,uint32(l0)+432))
if uint32(sM)<=uint32(sL){goto gf
}
iK= *_i32(a,uint32(l0)+436)
Jt= *_i32(a,uint32(l0)+308)
if Jt!=3{iM=iK
goto aC
}
sN= *_i32(a,uint32(l0)+444)
if iK==sN{iM=iK
goto aC
}
Ju= *_i32(a,uint32(l0)+8)
Jv=int32(*_u16(a,uint32(l0)+440))
sO=Fn30786(m,Ju,4,Jv,sM,sN,c)
a=m.M
Jw=m.ExcPending
if Jw!=0{goto b
}
*_i32(a,uint32(l0)+444)=sO
iL= *_i32(a,uint32(c))
*_i32(a,uint32(l0)+16)=iL
if iL!=0{e=iL
goto d
}
sP=int32(*_u16(a,uint32(l0)+432))
*_u16(a,uint32(l0)+440)=uint16(sP)
sQ=sP<<2
if sQ!=0{goto gg
}
gh:sR= *_i32(a,uint32(l0)+444)
*_i32(a,uint32(l0)+436)=sR
iM=sR
aC:Jy= *_i32(a,uint32(b)+4)
*_i32(a,uint32(iM+sL<<2))=Jy
goto a
cJ:sz= *_i32(a,uint32(l0)+320)
cb=sz+1
sA= *_i32(a,uint32(l0)+324)
if sA<=cb{goto e
}
ap=int32(*_u8(a,uint32(cb+j)))
if sA<=ap<<1+cb{goto e
}
Jk= *_i32(a,uint32(l0)+20)
if uint32(cN-Jk+1)<=uint32(ap){goto A
}
if ap!=0{goto gi
}
sJ=cb
sK=l
gj: *_i32(a,uint32(l0)+320)=sJ
*_i32(a,uint32(l0)+36)=sK+ap
goto a
cI:iB= *_i32(a,uint32(l0)+320)
ca=iB+1
sl= *_i32(a,uint32(l0)+324)
if sl<=ca{goto e
}
ao=int32(*_u8(a,uint32(ca+j)))
if sl<=ca+ao{goto e
}
Jd= *_i32(a,uint32(l0)+20)
if uint32(cN-Jd+1)<=uint32(ao){goto A
}
if ao!=0{goto gk
}
sx=ca
sy=l
gl: *_i32(a,uint32(l0)+320)=sx
*_i32(a,uint32(l0)+36)=sy+ao
goto a
cH:aP=int32(*_u16(a,uint32(b)))
IU=int32(*_u16(a,uint32(i)))
if uint32(aP)<uint32(IU){goto gm
}
gn:IW=int32(*_u8(a,uint32(l0)+462))
if IW==0{goto aD
}
*_i32(a,uint32(l0)+16)=134
aD: *_u16(a,uint32(l0)+234)=uint16(aP)
*_u16(a,uint32(l0)+232)=uint16(aP)
goto a
cG: *_i32(a,uint32(l0)+464)=19668
*_i32(a,uint32(l0)+260)=2
goto a
cF:ey= *_i32(a,uint32(l0)+256)
if l<ey{goto gp
}
*_i32(a,uint32(l0)+36)=l-ey
IE=int32(*_u16(a,uint32(l0)+232))
IF=int32(*_u16(a,uint32(l0)+40))
if uint32(IF)<=uint32(IE){goto dY
}
if ey==0{goto k
}
iv=v+k<<2-4
r8=ey
gq:iw=int32(*_u16(a,uint32(iv)))
IG=int32(*_u16(a,uint32(g)))
if uint32(IG)<=uint32(iw){goto gr
}
II= *_i32(a,uint32(l0)+76)
r9=3
sa=II+iw<<(uint(r9)%32)
IJ= *_i32(a,uint32(sa))
IK= *_i32(a,uint32(l0)+48)
IL=int32(*_u16(a,uint32(l0)+232))
sb=IK+IL<<(uint(r9)%32)
IM= *_i32(a,uint32(sb))
IN= *_i32(a,uint32(sa)+4)
IO= *_i32(a,uint32(sb)+4)
IP= *_i32(a,uint32(l0)+476)
IQ=m.T0[IP].(func(*base.Module,int32,int32,int32)int32)(m,l0,IJ-IM,IN-IO)
a=m.M
IR=m.ExcPending
if IR!=0{goto b
}
IS= *_i32(a,uint32(l0)+488)
m.T0[IS].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,iw,0-IQ)
a=m.M
IT=m.ExcPending
if IT!=0{goto b
}
gs:sc=r8-1
if sc!=0{iv=iv-4
r8=sc
goto gq
}
goto k
cE:an=int32(*_u16(a,uint32(b)))
Id=int32(*_u16(a,uint32(g)))
if uint32(an)<uint32(Id){goto gt
}
gu:If=int32(*_u8(a,uint32(l0)+462))
if If==0{goto a
}
goto c
cD:eu= *_i32(a,uint32(l0)+256)
if l<eu{goto gv
}
*_i32(a,uint32(l0)+36)=l-eu
ig=int32(*_u16(a,uint32(l0)+234))
GS=int32(*_u16(a,uint32(l0)+40))
if uint32(GS)<=uint32(ig){goto gw
}
GU=int32(*_u16(a,uint32(l0)+238))
if GU==0{goto aE
}
GV=int32(*_u16(a,uint32(l0)+240))
if GV==0{goto aE
}
GW=int32(*_u16(a,uint32(l0)+242))
if GW!=0{goto gx
}
aE:rG=ig<<3
GX= *_i32(a,uint32(l0)+48)
rH=rG+GX
GY= *_i32(a,uint32(l0)+44)
ev=GY+rG
rI=int32(*_u16(a,uint32(l0)+236))
GZ=int32(*_u16(a,uint32(l0)+68))
if uint32(rI)<uint32(GZ){goto gy
}
rJ=0
ew=rH
S=ev
am=rJ
in=1
b9=rJ
aF:if eu==0{goto o
}
io=v+k<<2-4
rS=eu
gz:aO= *_i32(a,uint32(io))
HC=int32(*_u16(a,uint32(f)))
if uint32(HC)<=uint32(aO){goto gA
}
if in!=0{goto gB
}
rU= *_i32(a,uint32(l0)+188)
rV= *_i32(a,uint32(l0)+192)
if rU==rV{goto gC
}
HU= *_i32(a,uint32(l0)+108)
rX=HU+aO<<3
HV= *_i32(a,uint32(rX))
HW= *_i32(a,uint32(S))
zO=base.I64_extend_i32_s(HV-HW)*base.I64_extend_i32_s(rU)
zP=63
zQ=32768
zR=16
HX= *_i32(a,uint32(rX)+4)
HY= *_i32(a,uint32(S)+4)
zS=base.I64_extend_i32_s(HX-HY)*base.I64_extend_i32_s(rV)
HZ= *_i32(a,uint32(l0)+480)
H0=m.T0[HZ].(func(*base.Module,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(int64(uint64(zO+zO>>(uint(zP)%64)+zQ)>>(uint(zR)%64))),base.I32_wrap_i64(int64(uint64(zS+zS>>(uint(zP)%64)+zQ)>>(uint(zR)%64))))
a=m.M
H1=m.ExcPending
if H1!=0{goto b
}
T=H0
aG:H2= *_i32(a,uint32(l0)+104)
rY=H2+aO<<3
H3= *_i32(a,uint32(rY))
H4= *_i32(a,uint32(ew))
H5= *_i32(a,uint32(rY)+4)
H6= *_i32(a,uint32(ew)+4)
H7= *_i32(a,uint32(l0)+476)
H8=m.T0[H7].(func(*base.Module,int32,int32,int32)int32)(m,l0,H3-H4,H5-H6)
a=m.M
H9=m.ExcPending
if H9!=0{goto b
}
if T==0{is=T
goto aH
}
if am==0{is=T
goto aH
}
ex=0
zT=base.I64_extend_i32_s(am)
Ia=base.B2i32(am<ex)
if am<ex{goto gD
}
fL=zT
gE:if fL==0{goto gF
}
zU=base.I64_extend_i32_s(b9)
if b9<0{goto gG
}
zV=zU
gH:zW=base.I64_extend_i32_s(T)
if T<0{goto gI
}
zX=zW
gJ:RI=base.I64_div_u_s(zV*zX+int64(uint64(fL)>>1),fL)
ip=base.I32_wrap_i64(RI)
gK:iq=0
rZ=T>>31|1
if b9<iq{goto gL
}
ir=rZ
gM:if am<ex{goto gN
}
r0=ir
gO:if r0<0{goto gP
}
r1=ip
gQ:is=r1
aH:Ib= *_i32(a,uint32(l0)+488)
m.T0[Ib].(func(*base.Module,int32,int32,int32,int32))(m,l0,f,aO,is-H8)
a=m.M
Ic=m.ExcPending
if Ic!=0{goto b
}
gR:r2=rS-1
if r2!=0{io=io-4
rS=r2
goto gz
}
o: *_i32(a,uint32(l0)+256)=1
goto a
cC:ic=0
Go=int32(*_u16(a,uint32(l0)+238))
if Go==ic{id=ic
goto aI
}
Gp=int32(*_u16(a,uint32(l0)+240))
if Gp==0{id=ic
goto aI
}
Gq=int32(*_u16(a,uint32(l0)+242))
id=base.B2i32(Gq!=0)
aI:et= *_i32(a,uint32(l0)+256)
if l<et{goto gS
}
*_i32(a,uint32(l0)+36)=l-et
if et==0{goto T
}
zD=int64(*_i32(a,uint32(b)))
RG=int64(*_i16(a,uint32(l0)+254))
zE=zD*RG
zF=63
zG= -8192
zH=14
RH=int64(*_i16(a,uint32(l0)+252))
zI=RH*zD
ie=v+k<<2-4
ry=et
gT:ak= *_i32(a,uint32(ie))
Gs=int32(*_u16(a,uint32(f)))
if uint32(Gs)<=uint32(ak){goto gU
}
rz= *_i32(a,uint32(l0)+516)
if rz!=0{goto gV
}
GE=int32(*_u16(a,uint32(l0)+252))
if GE!=0{goto gW
}
gX:GK=int32(*_u16(a,uint32(l0)+254))
if GK==0{goto p
}
GL= *_i32(a,uint32(l0)+516)
if GL==7{goto aJ
}
gY:GM= *_i32(a,uint32(l0)+104)
rD=GM+ak<<3
GN= *_i32(a,uint32(rD)+4)
*_i32(a,uint32(rD)+4)=GN+base.I32_wrap_i64(int64(uint64(zE+zE>>(uint(zF)%64)-zG)>>(uint(zH)%64)))
aJ:GO= *_i32(a,uint32(l0)+112)
rE=GO+ak
GP=int32(*_u8(a,uint32(rE)))
GQ=GP|16
*_u8(a,uint32(rE))=uint8(GQ)
p:rF=ry-1
if rF!=0{ie=ie-4
ry=rF
goto gT
}
T: *_i32(a,uint32(l0)+256)=1
goto a
cB:F3= *_i32(a,uint32(b))
switch F3{case 0:goto gZ
case 1:goto g0
default:}
Gn=int32(*_u8(a,uint32(l0)+462))
if Gn==0{goto a
}
goto c
cA:eo=int32(*_u16(a,uint32(b)))
Ft=int32(*_u16(a,uint32(l0)+242))
if Ft!=0{goto g1
}
q1=1
g2:if uint32(q1)<=uint32(eo){goto g3
}
q2=d&1
if q2!=0{goto g4
}
q3=236
g5:h5=int32(*_u16(a,uint32(l0+q3)))
if q2!=0{goto g6
}
q4=68
g7:h6=l0+q4
Fw=int32(*_u16(a,uint32(h6)))
if uint32(Fw)<=uint32(h5){goto g8
}
Fy= *_i32(a,uint32(l0)+104)
q5= *_i32(a,uint32(h6)+8)
q6=h5<<3
q7=q5+q6
Fz= *_i32(a,uint32(q7))
FA= *_i32(a,uint32(h6)+4)
q8=FA+q6
FB= *_i32(a,uint32(q8))
FC= *_i32(a,uint32(q7)+4)
FD= *_i32(a,uint32(q8)+4)
FE= *_i32(a,uint32(l0)+476)
FF=m.T0[FE].(func(*base.Module,int32,int32,int32)int32)(m,l0,Fz-FB,FC-FD)
a=m.M
FG=m.ExcPending
if FG!=0{goto b
}
RC=int64(*_i32(a,uint32(l0)+472))
RD=int64(*_i32(a,uint32(l0)+468))
if eo!=0{goto g9
}
ep=0
ha:FK=int32(*_u16(a,uint32(l0)+242))
if FK==0{goto hb
}
FM= *_i32(a,uint32(l0)+116)
ra=1
FN=int32(*_u16(a,uint32(FM+eo<<(uint(ra)%32))))
FO=int32(*_u16(a,uint32(l0)+120))
h7=FN-FO+ra
hc:if uint32(h7)<=uint32(ep){goto a
}
zu=base.I64_extend_i32_s(FF)
zv=RC*zu
zw=63
zx=32768
zy=16
zz=RD*zu
if Fy!=q5{goto hd
}
rb=h5
he:b2=ep
eq=ep<<3
hf:if b2==rb{goto aK
}
FP=int32(*_u16(a,uint32(l0)+252))
if FP!=0{goto hg
}
hh:FW=int32(*_u16(a,uint32(l0)+254))
if FW==0{goto aK
}
FX= *_i32(a,uint32(l0)+516)
if FX!=7{goto hi
}
hj:F0= *_i32(a,uint32(l0)+112)
rf=F0+b2
F1=int32(*_u8(a,uint32(rf)))
F2=F1|16
*_u8(a,uint32(rf))=uint8(F2)
aK:rg=b2+1
if h7!=rg{b2=rg
eq=eq+8
goto hf
}
goto a
cz:en= *_i32(a,uint32(l0)+256)
if l<en{goto hk
}
*_i32(a,uint32(l0)+36)=l-en
qO=d&1
if qO!=0{goto hl
}
qP=236
hm:qQ=int32(*_u16(a,uint32(l0+qP)))
if qO!=0{goto hn
}
qR=68
ho:h3=l0+qR
E2=int32(*_u16(a,uint32(h3)))
if uint32(E2)<=uint32(qQ){goto hp
}
qS=qQ<<3
E4= *_i32(a,uint32(h3)+8)
qT=qS+E4
E5= *_i32(a,uint32(qT))
E6= *_i32(a,uint32(h3)+4)
qU=E6+qS
E7= *_i32(a,uint32(qU))
E8= *_i32(a,uint32(qT)+4)
E9= *_i32(a,uint32(qU)+4)
Fa= *_i32(a,uint32(l0)+476)
Fb=m.T0[Fa].(func(*base.Module,int32,int32,int32)int32)(m,l0,E5-E7,E8-E9)
a=m.M
Fc=m.ExcPending
if Fc!=0{goto b
}
if en==0{goto U
}
zo=base.I64_extend_i32_s(Fb)
RA=int64(*_i32(a,uint32(l0)+472))
zp=zo*RA
zq=63
zr=32768
zs=16
RB=int64(*_i32(a,uint32(l0)+468))
zt=RB*zo
h4=v+k<<2-4
qV=en
hq:b1= *_i32(a,uint32(h4))
Fd=int32(*_u16(a,uint32(f)))
if uint32(Fd)<=uint32(b1){goto hr
}
Ff=int32(*_u16(a,uint32(l0)+252))
if Ff!=0{goto hs
}
ht:Fm=int32(*_u16(a,uint32(l0)+254))
if Fm==0{goto aL
}
Fn= *_i32(a,uint32(l0)+516)
if Fn!=7{goto hu
}
hv:Fq= *_i32(a,uint32(l0)+112)
qZ=Fq+b1
Fr=int32(*_u8(a,uint32(qZ)))
Fs=Fr|16
*_u8(a,uint32(qZ))=uint8(Fs)
aL:q0=qV-1
if q0!=0{h4=h4-4
qV=q0
goto hq
}
U: *_i32(a,uint32(l0)+256)=1
goto a
cy:pb= *_i32(a,uint32(l0)+516)
switch pb{case 0:goto hw
default:case 7:goto a
}
pc=1
*_i32(a,uint32(l0)+516)=int32(int64(pb)|int64(pc<<(uint(d&pc)%32)))
hw:En=int32(*_u16(a,uint32(l0)+126))
if En==0{goto a
}
pd= *_i32(a,uint32(l0)+128)
if d&1!=0{goto hx
}
hc=4
Eq= *_i32(a,uint32(l0)+132)
Er= *_i32(a,uint32(l0)+136)
hd=16
he=pd+hc
dN=Eq+hc
pe=Er+hc
hy: *_i32(a,uint32(c)+8)=pe
*_i32(a,uint32(c)+4)=dN
*_i32(a,uint32(c))=he
Es=int32(*_u16(a,uint32(l0)+124))
*_i32(a,uint32(c)+12)=Es
pf=0
h=pf
hf=pf
hz:Et= *_i32(a,uint32(l0)+144)
pg=1
Eu=int32(*_u16(a,uint32(Et+hf<<(uint(pg)%32))))
Ev=int32(*_u16(a,uint32(l0)+148))
ph=Eu-Ev
pi=int32(*_u16(a,uint32(l0)+124))
if uint32(ph)<uint32(pi){goto hA
}
o=pi-pg
hB:if uint32(o)<uint32(h){R=h
goto j
}
Ew= *_i32(a,uint32(l0)+140)
pj=h<<3
pk=0
pl=o-h
pm=pj+dN
t=pk
bQ=pm
hg=he+pj
dO=pl
dP=pk
hh=pl
hC:Ex=int32(*_u8(a,uint32(t+(Ew+h))))
if hd&Ex!=0{goto hD
}
h2=1
qK=8
qL=t+h2
qM=h+qL
if uint32(qM)<=uint32(o){t=qL
bQ=bQ+qK
hg=hg+qK
dO=dO+3
dP=dP+h2
hh=hh-h2
goto hC
}
R=qM
j:qN=hf+1
E0=int32(*_u16(a,uint32(l0)+126))
if uint32(qN)<uint32(E0){h=R
hf=qN
goto hz
}
goto a
cx:bP=int32(*_u16(a,uint32(b)))
Ea=int32(*_u16(a,uint32(i)))
if uint32(Ea)<=uint32(bP){goto hE
}
ha=0
if d&1==ha{hb=ha
goto aM
}
Ec= *_i32(a,uint32(l0)+48)
o9=Ec+bP<<3
Ed= *_i32(a,uint32(o9))
Ee= *_i32(a,uint32(o9)+4)
Ef= *_i32(a,uint32(l0)+476)
pa=m.T0[Ef].(func(*base.Module,int32,int32,int32)int32)(m,l0,Ed,Ee)
a=m.M
Eg=m.ExcPending
if Eg!=0{goto b
}
Eh=int32(*_u8(a,uint32(l0)+513))
if Eh!=0{hb=ha
goto aM
}
Ei= *_i32(a,uint32(l0)+464)
Ej=m.T0[Ei].(func(*base.Module,int32,int32,int32)int32)(m,l0,pa,0)
a=m.M
Ek=m.ExcPending
if Ek!=0{goto b
}
hb=Ej-pa
aM:El= *_i32(a,uint32(l0)+488)
m.T0[El].(func(*base.Module,int32,int32,int32,int32))(m,l0,i,bP,hb)
a=m.M
Em=m.ExcPending
if Em!=0{goto b
}
*_u16(a,uint32(l0)+234)=uint16(bP)
*_u16(a,uint32(l0)+232)=uint16(bP)
goto a
cw:dM=16
g8= *_i32(a,uint32(l0)+392)
if g8<=0{goto hF
}
oY=1
oZ=g8-oY
*_i32(a,uint32(l0)+392)=oZ
D7= *_i32(a,uint32(l0)+400)
bM=D7+oZ<<4
o0= *_i32(a,uint32(bM)+8)
*_i32(a,uint32(bM)+8)=o0-oY
if 2<=o0{goto hG
}
g9= *_i32(a,uint32(bM))
if uint32(g9-4)<4294967293{goto hH
}
o1=r+g9<<3
o2= *_i32(a,uint32(o1))
if o2==0{goto hI
}
o3= *_i32(a,uint32(bM)+4)
o4= *_i32(a,uint32(o1)+4)
if o4<o3{goto hJ
}
*_i32(a,uint32(l0)+324)=o4
*_i32(a,uint32(l0)+316)=o2
*_i32(a,uint32(l0)+320)=o3
o5=g9
o6=0
o7=332
o8=312
hK: *_i32(a,uint32(l0+o7))=o6
bN=o5
bO=o8
D: *_i32(a,uint32(l0+bO))=bN
goto a
cv:D0= *_i32(a,uint32(l0)+308)
if D0==3{goto ak
}
dJ= *_i32(a,uint32(l0)+368)
if dJ==0{goto hL
}
oN= *_i32(a,uint32(l0)+360)
g3=dJ+oN*20
g4= *_i32(a,uint32(b))
if oN==0{dL=dJ
goto aN
}
dK=dJ
hM:D2= *_i32(a,uint32(dK+12))
if D2==g4{dL=dK
goto aN
}
g5=dK+20
if uint32(g5)<uint32(g3){dK=g5
goto hM
}
dL=g5
aN:if dL!=g3{aM=dL
bK=g4
goto hN
}
oO=g4
oP=g3
hO:oQ= *_i32(a,uint32(l0)+360)
D3= *_i32(a,uint32(l0)+364)
if uint32(D3)<=uint32(oQ){goto al
}
*_i32(a,uint32(l0)+360)=oQ+1
aM=oP
bK=oO
hN:if 65536<=uint32(bK){goto al
}
*_i32(a,uint32(aM)+12)=bK
g6=1
*_u8(a,uint32(aM)+16)=uint8(g6)
D4= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(aM))=D4
oR= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(aM)+4)=oR+g6
D5= *_i32(a,uint32(l0)+384)
if uint32(D5)<uint32(bK){goto hP
}
hQ:oS= *_i32(a,uint32(l0)+324)
oT=oR
oU=g6
hR:aN=oT+oU
*_i32(a,uint32(l0)+320)=aN
if oS<=aN{goto e
}
bL=int32(*_u8(a,uint32(aN+j)))
*_u8(a,uint32(l0)+328)=uint8(bL)
g7=int32(*_i8(a,uint32(bL)+uint32(_consts[6])))
*_i32(a,uint32(l0)+332)=g7
if bL&254==64{goto hS
}
oX=g7
hT:switch bL-44{case 0:goto B
case 1:goto hU
default:}
if bL!=137{oT=aN
oU=oX
goto hR
}
goto B
cu:dD=134
Q=16
dE= *_i32(a,uint32(b))
DS= *_i32(a,uint32(l0)+384)
gW=DS+1
if uint32(gW)<=uint32(dE){B=dD
C=Q
goto f
}
aL= *_i32(a,uint32(l0)+368)
if aL==0{B=dD
C=Q
goto f
}
gX= *_i32(a,uint32(l0)+360)
if gX==gW{goto hV
}
oH=aL+gX*20
if gX==0{dH=aL
gZ=oH
goto aO
}
dF=oH
hW:dG=aL
hX:DU= *_i32(a,uint32(dG+12))
if DU==dE{dH=dG
gZ=dF
goto aO
}
gY=dG+20
if uint32(gY)<uint32(dF){dG=gY
goto hX
}
dH=gY
gZ=dF
aO:if dH==gZ{B=dD
C=Q
goto f
}
bJ=dH
hY:DV=int32(*_u8(a,uint32(bJ)+16))
if DV==0{B=dD
C=Q
goto f
}
g0= *_i32(a,uint32(l0)+392)
DW= *_i32(a,uint32(l0)+396)
if DW<=g0{goto hZ
}
g1=1
*_i32(a,uint32(l0)+392)=g0+g1
DX= *_i32(a,uint32(l0)+400)
oI=4
dI=DX+g0<<(uint(oI)%32)
DY= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(dI))=DY
*_i32(a,uint32(dI)+12)=bJ
*_i32(a,uint32(dI)+8)=g1
DZ= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(dI)+4)=DZ+g1
g2= *_i32(a,uint32(bJ))
if uint32(g2-oI)<4294967293{goto h0
}
oJ=r+g2<<3
oK= *_i32(a,uint32(oJ))
if oK==0{goto h1
}
oL= *_i32(a,uint32(bJ)+4)
oM= *_i32(a,uint32(oJ)+4)
if oM<oL{goto h2
}
*_i32(a,uint32(l0)+324)=oM
*_i32(a,uint32(l0)+316)=oK
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=oL
B=g2
C=312
f: *_i32(a,uint32(l0+C))=B
goto a
ct:gR=134
du= *_i32(a,uint32(b)+4)
DG= *_i32(a,uint32(l0)+384)
ov=DG+1
if uint32(ov)<=uint32(du){bI=gR
goto V
}
aK= *_i32(a,uint32(l0)+368)
ow= *_i32(a,uint32(l0)+360)
if ow==ov{goto h3
}
h4:if aK!=0{goto h5
}
dv=0
h6:if uint32(dv)<=uint32(aK){goto h7
}
dw=aK
h8:DI= *_i32(a,uint32(dw+12))
if DI==du{dx=dw
goto aP
}
gS=dw+20
if uint32(gS)<uint32(dv){dw=gS
goto h8
}
dx=gS
aP:if dx==dv{bI=gR
goto V
}
bH=dx
h9:DJ=int32(*_u8(a,uint32(bH)+16))
if DJ==0{bI=gR
goto V
}
gT= *_i32(a,uint32(l0)+392)
DK= *_i32(a,uint32(l0)+396)
if DK<=gT{goto ia
}
DL= *_i32(a,uint32(b))
if DL<=0{goto a
}
DM= *_i32(a,uint32(l0)+400)
oz=4
dy=DM+gT<<(uint(oz)%32)
DN= *_i32(a,uint32(l0)+320)
oA=1
*_i32(a,uint32(dy)+4)=DN+oA
*_i32(a,uint32(l0)+392)=gT+oA
DO= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(dy))=DO
*_i32(a,uint32(dy)+12)=bH
dz= *_i32(a,uint32(b))
*_i32(a,uint32(dy)+8)=dz
gU=16
gV= *_i32(a,uint32(bH))
if uint32(gV-oz)<4294967293{goto ib
}
oB=r+gV<<3
oC= *_i32(a,uint32(oB))
if oC==0{goto ic
}
oD= *_i32(a,uint32(bH)+4)
oE= *_i32(a,uint32(oB)+4)
if oE<oD{goto id
}
*_i32(a,uint32(l0)+324)=oE
*_i32(a,uint32(l0)+320)=oD
*_i32(a,uint32(l0)+316)=oC
*_i32(a,uint32(l0)+332)=0
DP= *_i32(a,uint32(b))
dA=gV
dB=DP
dC=312
W: *_i32(a,uint32(l0+dC))=dA
DQ= *_i32(a,uint32(l0)+524)
oF=DQ+dB
*_i32(a,uint32(l0)+524)=oF
DR= *_i32(a,uint32(l0)+528)
if uint32(oF)<=uint32(DR){goto a
}
bI=139
V: *_i32(a,uint32(l0)+16)=bI
e=bI
goto d
cs:os=int32(*_u16(a,uint32(b)))
Dz=int32(*_u16(a,uint32(i)))
if uint32(Dz)<=uint32(os){goto ie
}
DB= *_i32(a,uint32(l0)+56)
ot=DB+os
DC=int32(*_u8(a,uint32(ot)))
DD=int32(*_u16(a,uint32(l0)+252))
if DD!=0{goto ig
}
gQ= -1
ih:DE=int32(*_u16(a,uint32(l0)+254))
if DE!=0{goto ii
}
ou=gQ
ij:DF=DC&ou
*_u8(a,uint32(ot))=uint8(DF)
goto a
cr:gM= *_i32(a,uint32(l0)+380)
if gM==0{goto X
}
ol= *_i32(a,uint32(l0)+372)
if ol==0{goto X
}
ag=gM
ik:Dt=int32(*_u8(a,uint32(ag+12)))
if Dt!=40{goto aQ
}
bG=16
Du=int32(*_u8(a,uint32(ag+bG)))
if Du==0{goto aQ
}
gN= *_i32(a,uint32(l0)+392)
Dv= *_i32(a,uint32(l0)+396)
if Dv<=gN{goto il
}
gO=1
*_i32(a,uint32(l0)+392)=gN+gO
Dw= *_i32(a,uint32(l0)+400)
om=4
dt=Dw+gN<<(uint(om)%32)
Dx= *_i32(a,uint32(l0)+312)
*_i32(a,uint32(dt))=Dx
*_i32(a,uint32(dt)+12)=ag
*_i32(a,uint32(dt)+8)=gO
Dy= *_i32(a,uint32(l0)+320)
*_i32(a,uint32(dt)+4)=Dy+gO
gP= *_i32(a,uint32(ag))
if uint32(gP-om)<4294967293{goto im
}
on=r+gP<<3
oo= *_i32(a,uint32(on))
if oo==0{goto in
}
op= *_i32(a,uint32(ag+4))
oq= *_i32(a,uint32(on)+4)
if oq<op{goto io
}
*_i32(a,uint32(l0)+324)=oq
*_i32(a,uint32(l0)+316)=oo
*_i32(a,uint32(l0)+332)=0
*_i32(a,uint32(l0)+320)=op
aI=312
aJ=gP
q: *_i32(a,uint32(l0+aI))=aJ
goto a
cq:gK=int32(*_u16(a,uint32(b)))
Dd=int32(*_u16(a,uint32(g)))
if uint32(gK)<uint32(Dd){goto ip
}
iq:Df=int32(*_u8(a,uint32(l0)+462))
if Df==0{goto a
}
goto c
cp:gI= *_i32(a,uint32(b))
oe=0
if base.B2i32(oe<gI)&base.B2i32(uint32(gI)<=uint32(k))==oe{goto ir
}
of=gI<<2
gJ=b-of
Dc= *_i32(a,uint32(gJ))
og=of-4
if og!=0{goto is
}
it: *_i32(a,uint32(b-4))=Dc
goto a
co:gH= *_i32(a,uint32(b))
ob=0
if base.B2i32(ob<gH)&base.B2i32(uint32(gH)<=uint32(k))==ob{goto iu
}
Da= *_i32(a,uint32(b-gH<<2))
od=Da
iv: *_i32(a,uint32(b))=od
goto a
cn:C8= *_i32(a,uint32(l0)+20)
*_i32(a,uint32(b))=C8
goto a
cm:Rz= *_i64(a,uint32(b))
*_i64(a,uint32(b))=base.I64_rotl(Rz,int64(32))
goto a
cl: *_i32(a,uint32(l0)+36)=0
goto a
ck:C7= *_i32(a,uint32(b))
*_i32(a,uint32(b)+4)=C7
goto a
cj:Rw=int64(*_i32(a,uint32(l0)+224))
Rx=int64(*_i32(a,uint32(b)))
zk=Rw*Rx
Ry=int64(uint64(zk+zk>>63+32768)>>16)
*_u32(a,uint32(l0)+292)=uint32(Ry)
goto a
ci:C6= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+288)=C6
goto a
ch:C5= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+284)=C5
goto a
cg:gF=132
n6= *_i32(a,uint32(b))
if n6|k==0{bF=gF
goto Y
}
CY= *_i32(a,uint32(l0)+320)
gG=CY+n6
*_i32(a,uint32(l0)+320)=gG
if gG<0{bF=gF
goto Y
}
n7= *_i32(a,uint32(l0)+392)
if 0<n7{goto iw
}
ix:n9=0
*_i32(a,uint32(l0)+332)=n9
C2= *_i32(a,uint32(b))
if n9<=C2{goto a
}
C3= *_i32(a,uint32(l0)+532)
oa=C3+1
*_i32(a,uint32(l0)+532)=oa
C4= *_i32(a,uint32(l0)+536)
if uint32(oa)<=uint32(C4){goto a
}
bF=139
Y: *_i32(a,uint32(l0)+16)=bF
e=bF
goto d
cf:CW= *_i32(a,uint32(l0)+320)
n1= *_i32(a,uint32(l0)+324)
n2=1
gA=CW
gB=n2
bE=n2
aR:aH=gA+gB
*_i32(a,uint32(l0)+320)=aH
if n1<=aH{goto e
}
ds=int32(*_u8(a,uint32(aH+j)))
*_u8(a,uint32(l0)+328)=uint8(ds)
gC=int32(*_i8(a,uint32(ds)+uint32(_consts[6])))
*_i32(a,uint32(l0)+332)=gC
if ds&254==64{goto iy
}
gD=gC
iz:switch ds-88{case 0:goto iA
case 1:goto iB
default:gE=bE
}
iC:if gE!=0{gA=aH
gB=gD
bE=gE
goto aR
}
goto a
ce:CV= *_i32(a,uint32(b))
*_i32(a,uint32(l0)+280)=CV
goto a
cd: *_i32(a,uint32(l0)+464)=19667
*_i32(a,uint32(l0)+260)=0
goto a
cc: *_i32(a,uint32(l0)+464)=19666
*_i32(a,uint32(l0)+260)=1
goto a
cb:bD= *_i32(a,uint32(b))
CU=base.B2i32(bD<0)
if bD<0{goto iD
}
nX=256
iE:nY=65535
if uint32(nY)<=uint32(bD){goto iF
}
nZ=bD
iG:if bD<0{goto iH
}
n0=nZ
iI: *_i32(a,uint32(l0+nX))=n0
goto a
ca:CR= *_i32(a,uint32(b))
switch CR{case 0:nV=152
goto aS
case 1:goto iJ
default:}
CS=int32(*_u8(a,uint32(l0)+462))
if CS==0{goto a
}
goto c
b9:CN= *_i32(a,uint32(b))
switch CN{case 0:nU=152
goto aT
case 1:goto iK
default:}
CO=int32(*_u8(a,uint32(l0)+462))
if CO!=0{goto c
}
goto a
b8:CJ= *_i32(a,uint32(b))
switch CJ{case 0:nT=152
goto aU
case 1:goto iL
default:}
CK=int32(*_u8(a,uint32(l0)+462))
if CK!=0{goto c
}
goto a
b7:CF= *_i32(a,uint32(b))
switch CF{case 0:nS=152
goto aV
case 1:goto iM
default:}
CG=int32(*_u8(a,uint32(l0)+462))
if CG!=0{goto c
}
goto a
b6:CE= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+236)=uint16(CE)
goto a
b5:CD= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+234)=uint16(CD)
goto a
b4:CC= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+232)=uint16(CC)
goto a
b3:mO=int32(*_u16(a,uint32(b)+12))
mP=int32(*_u16(a,uint32(i)))
if uint32(mP)<=uint32(mO){goto E
}
mQ=int32(*_u16(a,uint32(b)+16))
if uint32(mP)<=uint32(mQ){goto E
}
mR=int32(*_u16(a,uint32(b)+4))
mS=int32(*_u16(a,uint32(g)))
if uint32(mS)<=uint32(mR){goto E
}
mT=int32(*_u16(a,uint32(b)+8))
if uint32(mS)<=uint32(mT){goto E
}
bC=int32(*_u16(a,uint32(b)))
Ce=int32(*_u16(a,uint32(f)))
if uint32(bC)<uint32(Ce){goto iN
}
E:Cf=int32(*_u8(a,uint32(l0)+462))
if Cf!=0{goto c
}
goto a
b2:B3= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+252)=B3
dj=int32(*_i16(a,uint32(l0)+252))
mI=int32(*_i16(a,uint32(l0)+248))
bB=int32(*_i16(a,uint32(l0)+254))
gg=int32(*_i16(a,uint32(l0)+250))
dk=(dj*mI+bB*gg- -8192)>>14
if dk<=16381{goto iO
}
mK=2
*_i32(a,uint32(l0)+472)=bB<<(uint(mK)%32)
*_i32(a,uint32(l0)+468)=dj<<(uint(mK)%32)
if dj==16384{goto iP
}
if bB!=16384{goto aW
}
gh=19685
gi=19684
aX: *_i32(a,uint32(l0)+492)=gi
*_i32(a,uint32(l0)+488)=gh
if mI==16384{goto iQ
}
if gg==16384{goto iR
}
*_i32(a,uint32(l0)+476)=19690
aY:B6=int32(*_u16(a,uint32(l0)+244))
if B6==16384{goto iS
}
B7=int32(*_u16(a,uint32(l0)+246))
if B7==16384{goto iT
}
*_i32(a,uint32(l0)+480)=19691
aZ:if bB|gg!=0{aE=0
goto r
}
B8= *_i32(a,uint32(l0)+516)
if B8!=0{aE=0
goto r
}
mN= *_i32(a,uint32(l0))
B9= *_i32(a,uint32(mN)+96)
Ca= *_i32(a,uint32(B9)+56)
if Ca!=40{aE=0
goto r
}
Cb= *_i32(a,uint32(l0)+308)
if Cb!=3{aE=0
goto r
}
Cc= *_i32(a,uint32(l0)+520)
if Cc==2{aE=0
goto r
}
Cd=int32(*_u8(a,uint32(mN)+9))
aE=base.B2i32(Cd&32==0)
r: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(aE)
goto a
b1:B1=int32(*_i16(a,uint32(l0)+252))
*_i32(a,uint32(b))=B1
B2=int32(*_i16(a,uint32(l0)+254))
*_i32(a,uint32(b)+4)=B2
goto a
b0:BZ=int32(*_i16(a,uint32(l0)+248))
*_i32(a,uint32(b))=BZ
B0=int32(*_i16(a,uint32(l0)+250))
*_i32(a,uint32(b)+4)=B0
goto a
bZ:af=int32(*_i16(a,uint32(b)))
O=int32(*_i16(a,uint32(b)+4))
if af|O!=0{goto iU
}
iV:dh=int32(*_i16(a,uint32(l0)+252))
mC=int32(*_i16(a,uint32(l0)+248))
bA=int32(*_i16(a,uint32(l0)+254))
gd=int32(*_i16(a,uint32(l0)+250))
di=(dh*mC+bA*gd- -8192)>>14
if di<=16381{goto iW
}
mE=2
*_i32(a,uint32(l0)+472)=bA<<(uint(mE)%32)
*_i32(a,uint32(l0)+468)=dh<<(uint(mE)%32)
if dh==16384{goto iX
}
if bA!=16384{goto a0
}
ge=19685
gf=19684
a1: *_i32(a,uint32(l0)+492)=gf
*_i32(a,uint32(l0)+488)=ge
if mC==16384{goto iY
}
if gd==16384{goto iZ
}
*_i32(a,uint32(l0)+476)=19690
a2:BR=int32(*_u16(a,uint32(l0)+244))
if BR==16384{goto i0
}
BS=int32(*_u16(a,uint32(l0)+246))
if BS==16384{goto i1
}
*_i32(a,uint32(l0)+480)=19691
a3:if bA|gd!=0{aD=0
goto s
}
BT= *_i32(a,uint32(l0)+516)
if BT!=0{aD=0
goto s
}
mH= *_i32(a,uint32(l0))
BU= *_i32(a,uint32(mH)+96)
BV= *_i32(a,uint32(BU)+56)
if BV!=40{aD=0
goto s
}
BW= *_i32(a,uint32(l0)+308)
if BW!=3{aD=0
goto s
}
BX= *_i32(a,uint32(l0)+520)
if BX==2{aD=0
goto s
}
BY=int32(*_u8(a,uint32(mH)+9))
aD=base.B2i32(BY&32==0)
s: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(aD)
goto a
bY:ae=int32(*_i16(a,uint32(b)))
N=int32(*_i16(a,uint32(b)+4))
if ae|N!=0{goto i2
}
i3:By= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+244)=By
da=int32(*_i16(a,uint32(l0)+252))
mg=int32(*_i16(a,uint32(l0)+248))
bt=int32(*_i16(a,uint32(l0)+254))
f8=int32(*_i16(a,uint32(l0)+250))
db=(da*mg+bt*f8- -8192)>>14
if db<=16381{goto i4
}
mi=2
*_i32(a,uint32(l0)+472)=bt<<(uint(mi)%32)
*_i32(a,uint32(l0)+468)=da<<(uint(mi)%32)
if da==16384{goto i5
}
if bt!=16384{goto a4
}
f9=19685
ga=19684
a5: *_i32(a,uint32(l0)+492)=ga
*_i32(a,uint32(l0)+488)=f9
if mg==16384{goto i6
}
if f8==16384{goto i7
}
*_i32(a,uint32(l0)+476)=19690
a6:BB=int32(*_u16(a,uint32(l0)+244))
if BB==16384{goto i8
}
BC=int32(*_u16(a,uint32(l0)+246))
if BC==16384{goto i9
}
*_i32(a,uint32(l0)+480)=19691
a7:if bt|f8!=0{aC=0
goto t
}
BD= *_i32(a,uint32(l0)+516)
if BD!=0{aC=0
goto t
}
ml= *_i32(a,uint32(l0))
BE= *_i32(a,uint32(ml)+96)
BF= *_i32(a,uint32(BE)+56)
if BF!=40{aC=0
goto t
}
BG= *_i32(a,uint32(l0)+308)
if BG!=3{aC=0
goto t
}
BH= *_i32(a,uint32(l0)+520)
if BH==2{aC=0
goto t
}
BI=int32(*_u8(a,uint32(ml)+9))
aC=base.B2i32(BI&32==0)
t: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(aC)
goto a
bX:lr=int32(*_u16(a,uint32(b)+4))
A7=int32(*_u16(a,uint32(f)))
if uint32(lr)<uint32(A7){goto ja
}
jb:A9=int32(*_u8(a,uint32(l0)+462))
if A9!=0{goto c
}
goto a
bW:kT=int32(*_u16(a,uint32(b)+4))
AL=int32(*_u16(a,uint32(f)))
if uint32(kT)<uint32(AL){goto jc
}
jd:AN=int32(*_u8(a,uint32(l0)+462))
if AN==0{goto a
}
goto c
bV:kM=16384
cO=d<<14&kM
fQ=cO^kM
if uint32(d)<=3{goto je
}
jf:if d&2==0{goto jg
}
jh:cP=int32(*_i16(a,uint32(l0)+252))
kN=int32(*_i16(a,uint32(l0)+248))
a8=int32(*_i16(a,uint32(l0)+254))
fR=int32(*_i16(a,uint32(l0)+250))
cQ=(cP*kN+a8*fR- -8192)>>14
if cQ<=16381{goto ji
}
kP=2
*_i32(a,uint32(l0)+472)=a8<<(uint(kP)%32)
*_i32(a,uint32(l0)+468)=cP<<(uint(kP)%32)
if cP==16384{goto jj
}
if a8!=16384{goto a8
}
fS=19685
fT=19684
a9: *_i32(a,uint32(l0)+492)=fT
*_i32(a,uint32(l0)+488)=fS
if kN==16384{goto jk
}
if fR==16384{goto jl
}
*_i32(a,uint32(l0)+476)=19690
ba:AD=int32(*_u16(a,uint32(l0)+244))
if AD==16384{goto jm
}
AE=int32(*_u16(a,uint32(l0)+246))
if AE==16384{goto jn
}
*_i32(a,uint32(l0)+480)=19691
bb:if a8|fR!=0{az=0
goto u
}
AF= *_i32(a,uint32(l0)+516)
if AF!=0{az=0
goto u
}
kS= *_i32(a,uint32(l0))
AG= *_i32(a,uint32(kS)+96)
AH= *_i32(a,uint32(AG)+56)
if AH!=40{az=0
goto u
}
AI= *_i32(a,uint32(l0)+308)
if AI!=3{az=0
goto u
}
AJ= *_i32(a,uint32(l0)+520)
if AJ==2{az=0
goto u
}
AK=int32(*_u8(a,uint32(kS)+9))
az=base.B2i32(AK&32==0)
u: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(az)
goto a
je: *_u16(a,uint32(l0)+250)=uint16(fQ)
*_u16(a,uint32(l0)+248)=uint16(cO)
*_u16(a,uint32(l0)+246)=uint16(fQ)
*_u16(a,uint32(l0)+244)=uint16(cO)
goto jf
jg: *_u16(a,uint32(l0)+254)=uint16(fQ)
*_u16(a,uint32(l0)+252)=uint16(cO)
goto jh
a8:fS=19687
fT=19686
goto a9
bc: *_i32(a,uint32(l0)+472)=kR
goto a8
jo:kQ=16
AB=base.I32_div_s(cP<<(uint(kQ)%32),cQ)
*_i32(a,uint32(l0)+468)=AB
AC=base.I32_div_s(a8<<(uint(kQ)%32),cQ)
kR=AC
goto bc
ji:if 10920<uint32(cQ+5460){goto jo
}
kO=0
*_i32(a,uint32(l0)+468)=kO
kR=kO
goto bc
jj:fS=19683
fT=19682
goto a9
jk: *_i32(a,uint32(l0)+476)=19688
goto ba
jl: *_i32(a,uint32(l0)+476)=19689
goto ba
jm: *_i32(a,uint32(l0)+480)=19688
goto bb
jn: *_i32(a,uint32(l0)+480)=19689
goto bb
jp:AO= *_i32(a,uint32(l0)+76)
kV=3
kW=AO+kU<<(uint(kV)%32)
kX= *_i32(a,uint32(kW)+4)
AP= *_i32(a,uint32(l0)+104)
kY=AP+kT<<(uint(kV)%32)
kZ= *_i32(a,uint32(kY)+4)
k0=kX-kZ
k1= *_i32(a,uint32(kW))
k2= *_i32(a,uint32(kY))
k3=base.B2i32(k2==k1)&base.B2i32(kX==kZ)
if k3!=0{goto jq
}
fU=k1-k2
jr:k4=base.B2i32(d&1==0)|k3
if k4!=0{goto js
}
w=fU
jt:if k4!=0{goto ju
}
K=0-k0
jv:if w|K!=0{goto jw
}
jx:AW= *_i32(a,uint32(l0)+248)
*_i32(a,uint32(l0)+244)=AW
cW=int32(*_i16(a,uint32(l0)+252))
ll=int32(*_i16(a,uint32(l0)+248))
bf=int32(*_i16(a,uint32(l0)+254))
fX=int32(*_i16(a,uint32(l0)+250))
cX=(cW*ll+bf*fX- -8192)>>14
if cX<=16381{goto jy
}
ln=2
*_i32(a,uint32(l0)+472)=bf<<(uint(ln)%32)
*_i32(a,uint32(l0)+468)=cW<<(uint(ln)%32)
if cW==16384{goto jz
}
if bf!=16384{goto bd
}
fY=19685
fZ=19684
be: *_i32(a,uint32(l0)+492)=fZ
*_i32(a,uint32(l0)+488)=fY
if ll==16384{goto jA
}
if fX==16384{goto jB
}
*_i32(a,uint32(l0)+476)=19690
bf:AZ=int32(*_u16(a,uint32(l0)+244))
if AZ==16384{goto jC
}
A0=int32(*_u16(a,uint32(l0)+246))
if A0==16384{goto jD
}
*_i32(a,uint32(l0)+480)=19691
bg:if bf|fX!=0{aA=0
goto v
}
A1= *_i32(a,uint32(l0)+516)
if A1!=0{aA=0
goto v
}
lq= *_i32(a,uint32(l0))
A2= *_i32(a,uint32(lq)+96)
A3= *_i32(a,uint32(A2)+56)
if A3!=40{aA=0
goto v
}
A4= *_i32(a,uint32(l0)+308)
if A4!=3{aA=0
goto v
}
A5= *_i32(a,uint32(l0)+520)
if A5==2{aA=0
goto v
}
A6=int32(*_u8(a,uint32(lq)+9))
aA=base.B2i32(A6&32==0)
v: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(aA)
goto a
jc:kU=int32(*_u16(a,uint32(b)))
AM=int32(*_u16(a,uint32(g)))
if uint32(kU)<uint32(AM){goto jp
}
goto jd
jq:fU=16384
goto jr
js:w=k0
goto jt
ju:K=fU
goto jv
jw: *_i32(a,uint32(c)+4)=w
*_i32(a,uint32(c))=K
k5=w>>31
a9=w^k5-k5
if K==0{goto jE
}
k7=K>>31
ba=K^k7-k7
if w==0{goto jF
}
k9=1
if uint32(a9)<uint32(ba){goto jG
}
cR=a9+int32(uint32(ba)>>(uint(k9)%32))
jH:la=base.I32_clz(cR)
if uint32(cR)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(la)%32))){goto jI
}
lb= -16
jJ:bb=lb+la
if 0<bb{goto jK
}
fV=0-bb
cU=int32(uint32(ba)>>(uint(fV)%32))
cV=int32(uint32(a9)>>(uint(fV)%32))
le=int32(uint32(cR)>>(uint(fV)%32))
jL:bc=65536-le
jM:fW=16
bd=bc*cU>>(uint(fW)%32)+cU
be=bc*cV>>(uint(fW)%32)+cV
AQ=base.I32_div_s(bd*bd+be*be,int32(-512))
lf=(bc>>8+256)*AQ
if 65535<lf{bc=int32(uint32(lf)>>(uint(fW)%32))+bc
goto jM
}
lg=0
if w<lg{goto jN
}
lh=be
jO: *_i32(a,uint32(c)+4)=lh
li=0
if K<li{goto jP
}
lj=bd
jQ: *_i32(a,uint32(c))=lj
AR=base.I32_div_s(cU*bd+cV*be,int32(65536))
if!(0<bb){}
Z:AS= *_i32(a,uint32(c))
lk=4
AT=base.I32_div_s(AS,lk)
*_u16(a,uint32(l0)+248)=uint16(AT)
AU= *_i32(a,uint32(c)+4)
AV=base.I32_div_s(AU,lk)
*_u16(a,uint32(l0)+250)=uint16(AV)
goto jx
jE:if w==0{goto Z
}
if w<0{goto jR
}
k6=65536
jS: *_i32(a,uint32(c)+4)=k6
goto Z
jR:k6= -65536
goto jS
jF:if K<0{goto jT
}
k8=65536
jU: *_i32(a,uint32(c))=k8
goto Z
jT:k8= -65536
goto jU
jG:cR=int32(uint32(a9)>>(uint(k9)%32))+ba
goto jH
jI:lb= -15
goto jJ
jK:cS=ba<<(uint(bb)%32)
cT=a9<<(uint(bb)%32)
lc=1
if uint32(cT)<uint32(cS){goto jV
}
ld=int32(int64(int32(uint32(cS)>>(uint(lc)%32)))+int64(cT))
jW:cU=cS
cV=cT
le=ld
goto jL
jV:ld=int32(int64(cS)+int64(int32(uint32(cT)>>(uint(lc)%32))))
goto jW
jN:lh=lg-be
goto jO
jP:lj=li-bd
goto jQ
bd:fY=19687
fZ=19686
goto be
bh: *_i32(a,uint32(l0)+472)=lp
goto bd
jX:lo=16
AX=base.I32_div_s(cW<<(uint(lo)%32),cX)
*_i32(a,uint32(l0)+468)=AX
AY=base.I32_div_s(bf<<(uint(lo)%32),cX)
lp=AY
goto bh
jy:if 10920<uint32(cX+5460){goto jX
}
lm=0
*_i32(a,uint32(l0)+468)=lm
lp=lm
goto bh
jz:fY=19683
fZ=19682
goto be
jA: *_i32(a,uint32(l0)+476)=19688
goto bf
jB: *_i32(a,uint32(l0)+476)=19689
goto bf
jC: *_i32(a,uint32(l0)+480)=19688
goto bg
jD: *_i32(a,uint32(l0)+480)=19689
goto bg
jY:Ba= *_i32(a,uint32(l0)+76)
lt=3
lu=Ba+ls<<(uint(lt)%32)
lv= *_i32(a,uint32(lu)+4)
Bb= *_i32(a,uint32(l0)+104)
lw=Bb+lr<<(uint(lt)%32)
lx= *_i32(a,uint32(lw)+4)
ly=lv-lx
lz= *_i32(a,uint32(lu))
lA= *_i32(a,uint32(lw))
lB=base.B2i32(lA==lz)&base.B2i32(lv==lx)
if lB!=0{goto jZ
}
f0=lz-lA
j0:lC=base.B2i32(d&1==0)|lB
if lC!=0{goto j1
}
x=f0
j2:if lC!=0{goto j3
}
L=0-ly
j4:if x|L!=0{goto j5
}
j6:c3=int32(*_i16(a,uint32(l0)+252))
lT=int32(*_i16(a,uint32(l0)+248))
bm=int32(*_i16(a,uint32(l0)+254))
f3=int32(*_i16(a,uint32(l0)+250))
c4=(c3*lT+bm*f3- -8192)>>14
if c4<=16381{goto j7
}
lV=2
*_i32(a,uint32(l0)+472)=bm<<(uint(lV)%32)
*_i32(a,uint32(l0)+468)=c3<<(uint(lV)%32)
if c3==16384{goto j8
}
if bm!=16384{goto bi
}
f4=19685
f5=19684
bj: *_i32(a,uint32(l0)+492)=f5
*_i32(a,uint32(l0)+488)=f4
if lT==16384{goto j9
}
if f3==16384{goto ka
}
*_i32(a,uint32(l0)+476)=19690
bk:Bk=int32(*_u16(a,uint32(l0)+244))
if Bk==16384{goto kb
}
Bl=int32(*_u16(a,uint32(l0)+246))
if Bl==16384{goto kc
}
*_i32(a,uint32(l0)+480)=19691
bl:if bm|f3!=0{aB=0
goto w
}
Bm= *_i32(a,uint32(l0)+516)
if Bm!=0{aB=0
goto w
}
lY= *_i32(a,uint32(l0))
Bn= *_i32(a,uint32(lY)+96)
Bo= *_i32(a,uint32(Bn)+56)
if Bo!=40{aB=0
goto w
}
Bp= *_i32(a,uint32(l0)+308)
if Bp!=3{aB=0
goto w
}
Bq= *_i32(a,uint32(l0)+520)
if Bq==2{aB=0
goto w
}
Br=int32(*_u8(a,uint32(lY)+9))
aB=base.B2i32(Br&32==0)
w: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(aB)
goto a
ja:ls=int32(*_u16(a,uint32(b)))
A8=int32(*_u16(a,uint32(g)))
if uint32(ls)<uint32(A8){goto jY
}
goto jb
jZ:f0=16384
goto j0
j1:x=ly
goto j2
j3:L=f0
goto j4
j5: *_i32(a,uint32(c)+4)=x
*_i32(a,uint32(c))=L
lD=x>>31
bg=x^lD-lD
if L==0{goto kd
}
lF=L>>31
bh=L^lF-lF
if x==0{goto ke
}
lH=1
if uint32(bg)<uint32(bh){goto kf
}
cY=bg+int32(uint32(bh)>>(uint(lH)%32))
kg:lI=base.I32_clz(cY)
if uint32(cY)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(lI)%32))){goto kh
}
lJ= -16
ki:bi=lJ+lI
if 0<bi{goto kj
}
f1=0-bi
c1=int32(uint32(bh)>>(uint(f1)%32))
c2=int32(uint32(bg)>>(uint(f1)%32))
lM=int32(uint32(cY)>>(uint(f1)%32))
kk:bj=65536-lM
kl:f2=16
bk=bj*c1>>(uint(f2)%32)+c1
bl=bj*c2>>(uint(f2)%32)+c2
Bc=base.I32_div_s(bk*bk+bl*bl,int32(-512))
lN=(bj>>8+256)*Bc
if 65535<lN{bj=int32(uint32(lN)>>(uint(f2)%32))+bj
goto kl
}
lO=0
if x<lO{goto km
}
lP=bl
kn: *_i32(a,uint32(c)+4)=lP
lQ=0
if L<lQ{goto ko
}
lR=bk
kp: *_i32(a,uint32(c))=lR
Bd=base.I32_div_s(c1*bk+c2*bl,int32(65536))
if!(0<bi){}
aa:Be= *_i32(a,uint32(c))
lS=4
Bf=base.I32_div_s(Be,lS)
*_u16(a,uint32(l0)+252)=uint16(Bf)
Bg= *_i32(a,uint32(c)+4)
Bh=base.I32_div_s(Bg,lS)
*_u16(a,uint32(l0)+254)=uint16(Bh)
goto j6
kd:if x==0{goto aa
}
if x<0{goto kq
}
lE=65536
kr: *_i32(a,uint32(c)+4)=lE
goto aa
kq:lE= -65536
goto kr
ke:if L<0{goto ks
}
lG=65536
kt: *_i32(a,uint32(c))=lG
goto aa
ks:lG= -65536
goto kt
kf:cY=int32(uint32(bg)>>(uint(lH)%32))+bh
goto kg
kh:lJ= -15
goto ki
kj:cZ=bh<<(uint(bi)%32)
c0=bg<<(uint(bi)%32)
lK=1
if uint32(c0)<uint32(cZ){goto ku
}
lL=int32(int64(int32(uint32(cZ)>>(uint(lK)%32)))+int64(c0))
kv:c1=cZ
c2=c0
lM=lL
goto kk
ku:lL=int32(int64(cZ)+int64(int32(uint32(c0)>>(uint(lK)%32))))
goto kv
km:lP=lO-bl
goto kn
ko:lR=lQ-bk
goto kp
bi:f4=19687
f5=19686
goto bj
bm: *_i32(a,uint32(l0)+472)=lX
goto bi
kw:lW=16
Bi=base.I32_div_s(c3<<(uint(lW)%32),c4)
*_i32(a,uint32(l0)+468)=Bi
Bj=base.I32_div_s(bm<<(uint(lW)%32),c4)
lX=Bj
goto bm
j7:if 10920<uint32(c4+5460){goto kw
}
lU=0
*_i32(a,uint32(l0)+468)=lU
lX=lU
goto bm
j8:f4=19683
f5=19682
goto bj
j9: *_i32(a,uint32(l0)+476)=19688
goto bk
ka: *_i32(a,uint32(l0)+476)=19689
goto bk
kb: *_i32(a,uint32(l0)+480)=19688
goto bl
kc: *_i32(a,uint32(l0)+480)=19689
goto bl
i2: *_i32(a,uint32(c)+4)=N
*_i32(a,uint32(c))=ae
lZ=N>>31
bn=N^lZ-lZ
if ae==0{goto kx
}
l2=ae>>31
bo=ae^l2-l2
if N==0{goto ky
}
l4=1
if uint32(bn)<uint32(bo){goto kz
}
c5=bn+int32(uint32(bo)>>(uint(l4)%32))
kA:l5=base.I32_clz(c5)
if uint32(c5)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(l5)%32))){goto kB
}
l6= -16
kC:bp=l6+l5
if 0<bp{goto kD
}
f6=0-bp
c8=int32(uint32(bo)>>(uint(f6)%32))
c9=int32(uint32(bn)>>(uint(f6)%32))
l9=int32(uint32(c5)>>(uint(f6)%32))
kE:bq=65536-l9
kF:f7=16
br=bq*c8>>(uint(f7)%32)+c8
bs=bq*c9>>(uint(f7)%32)+c9
Bs=base.I32_div_s(br*br+bs*bs,int32(-512))
ma=(bq>>8+256)*Bs
if 65535<ma{bq=int32(uint32(ma)>>(uint(f7)%32))+bq
goto kF
}
mb=0
if N<mb{goto kG
}
mc=bs
kH: *_i32(a,uint32(c)+4)=mc
md=0
if ae<md{goto kI
}
me=br
kJ: *_i32(a,uint32(c))=me
Bt=base.I32_div_s(c8*br+c9*bs,int32(65536))
if!(0<bp){}
ab:Bu= *_i32(a,uint32(c))
mf=4
Bv=base.I32_div_s(Bu,mf)
*_u16(a,uint32(l0)+248)=uint16(Bv)
Bw= *_i32(a,uint32(c)+4)
Bx=base.I32_div_s(Bw,mf)
*_u16(a,uint32(l0)+250)=uint16(Bx)
goto i3
kx:if N==0{goto ab
}
if N<0{goto kK
}
l1=65536
kL: *_i32(a,uint32(c)+4)=l1
goto ab
kK:l1= -65536
goto kL
ky:if ae<0{goto kM
}
l3=65536
kN: *_i32(a,uint32(c))=l3
goto ab
kM:l3= -65536
goto kN
kz:c5=int32(uint32(bn)>>(uint(l4)%32))+bo
goto kA
kB:l6= -15
goto kC
kD:c6=bo<<(uint(bp)%32)
c7=bn<<(uint(bp)%32)
l7=1
if uint32(c7)<uint32(c6){goto kO
}
l8=int32(int64(int32(uint32(c6)>>(uint(l7)%32)))+int64(c7))
kP:c8=c6
c9=c7
l9=l8
goto kE
kO:l8=int32(int64(c6)+int64(int32(uint32(c7)>>(uint(l7)%32))))
goto kP
kG:mc=mb-bs
goto kH
kI:me=md-br
goto kJ
a4:f9=19687
ga=19686
goto a5
bn: *_i32(a,uint32(l0)+472)=mk
goto a4
kQ:mj=16
Bz=base.I32_div_s(da<<(uint(mj)%32),db)
*_i32(a,uint32(l0)+468)=Bz
BA=base.I32_div_s(bt<<(uint(mj)%32),db)
mk=BA
goto bn
i4:if 10920<uint32(db+5460){goto kQ
}
mh=0
*_i32(a,uint32(l0)+468)=mh
mk=mh
goto bn
i5:f9=19683
ga=19682
goto a5
i6: *_i32(a,uint32(l0)+476)=19688
goto a6
i7: *_i32(a,uint32(l0)+476)=19689
goto a6
i8: *_i32(a,uint32(l0)+480)=19688
goto a7
i9: *_i32(a,uint32(l0)+480)=19689
goto a7
iU: *_i32(a,uint32(c)+4)=O
*_i32(a,uint32(c))=af
mm=O>>31
bu=O^mm-mm
if af==0{goto kR
}
mo=af>>31
bv=af^mo-mo
if O==0{goto kS
}
mq=1
if uint32(bu)<uint32(bv){goto kT
}
dc=bu+int32(uint32(bv)>>(uint(mq)%32))
kU:mr=base.I32_clz(dc)
if uint32(dc)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(mr)%32))){goto kV
}
ms= -16
kW:bw=ms+mr
if 0<bw{goto kX
}
gb=0-bw
df=int32(uint32(bv)>>(uint(gb)%32))
dg=int32(uint32(bu)>>(uint(gb)%32))
mv=int32(uint32(dc)>>(uint(gb)%32))
kY:bx=65536-mv
kZ:gc=16
by=bx*df>>(uint(gc)%32)+df
bz=bx*dg>>(uint(gc)%32)+dg
BJ=base.I32_div_s(by*by+bz*bz,int32(-512))
mw=(bx>>8+256)*BJ
if 65535<mw{bx=int32(uint32(mw)>>(uint(gc)%32))+bx
goto kZ
}
mx=0
if O<mx{goto k0
}
my=bz
k1: *_i32(a,uint32(c)+4)=my
mz=0
if af<mz{goto k2
}
mA=by
k3: *_i32(a,uint32(c))=mA
BK=base.I32_div_s(df*by+dg*bz,int32(65536))
if!(0<bw){}
ac:BL= *_i32(a,uint32(c))
mB=4
BM=base.I32_div_s(BL,mB)
*_u16(a,uint32(l0)+252)=uint16(BM)
BN= *_i32(a,uint32(c)+4)
BO=base.I32_div_s(BN,mB)
*_u16(a,uint32(l0)+254)=uint16(BO)
goto iV
kR:if O==0{goto ac
}
if O<0{goto k4
}
mn=65536
k5: *_i32(a,uint32(c)+4)=mn
goto ac
k4:mn= -65536
goto k5
kS:if af<0{goto k6
}
mp=65536
k7: *_i32(a,uint32(c))=mp
goto ac
k6:mp= -65536
goto k7
kT:dc=int32(uint32(bu)>>(uint(mq)%32))+bv
goto kU
kV:ms= -15
goto kW
kX:dd=bv<<(uint(bw)%32)
de=bu<<(uint(bw)%32)
mt=1
if uint32(de)<uint32(dd){goto k8
}
mu=int32(int64(int32(uint32(dd)>>(uint(mt)%32)))+int64(de))
k9:df=dd
dg=de
mv=mu
goto kY
k8:mu=int32(int64(dd)+int64(int32(uint32(de)>>(uint(mt)%32))))
goto k9
k0:my=mx-bz
goto k1
k2:mA=mz-by
goto k3
a0:ge=19687
gf=19686
goto a1
bo: *_i32(a,uint32(l0)+472)=mG
goto a0
la:mF=16
BP=base.I32_div_s(dh<<(uint(mF)%32),di)
*_i32(a,uint32(l0)+468)=BP
BQ=base.I32_div_s(bA<<(uint(mF)%32),di)
mG=BQ
goto bo
iW:if 10920<uint32(di+5460){goto la
}
mD=0
*_i32(a,uint32(l0)+468)=mD
mG=mD
goto bo
iX:ge=19683
gf=19682
goto a1
iY: *_i32(a,uint32(l0)+476)=19688
goto a2
iZ: *_i32(a,uint32(l0)+476)=19689
goto a2
i0: *_i32(a,uint32(l0)+480)=19688
goto a3
i1: *_i32(a,uint32(l0)+480)=19689
goto a3
aW:gh=19687
gi=19686
goto aX
bp: *_i32(a,uint32(l0)+472)=mM
goto aW
lb:mL=16
B4=base.I32_div_s(dj<<(uint(mL)%32),dk)
*_i32(a,uint32(l0)+468)=B4
B5=base.I32_div_s(bB<<(uint(mL)%32),dk)
mM=B5
goto bp
iO:if 10920<uint32(dk+5460){goto lb
}
mJ=0
*_i32(a,uint32(l0)+468)=mJ
mM=mJ
goto bp
iP:gh=19683
gi=19682
goto aX
iQ: *_i32(a,uint32(l0)+476)=19688
goto aY
iR: *_i32(a,uint32(l0)+476)=19689
goto aY
iS: *_i32(a,uint32(l0)+480)=19688
goto aZ
iT: *_i32(a,uint32(l0)+480)=19689
goto aZ
iN:mU= *_i32(a,uint32(l0)+48)
dl=3
mV=mO<<(uint(dl)%32)
mW=mU+mV
mX= *_i32(a,uint32(mW))
mY=mQ<<(uint(dl)%32)
mZ=mU+mY
Cg= *_i32(a,uint32(mZ))
m0= *_i32(a,uint32(l0)+76)
gj=mR<<(uint(dl)%32)
m1=m0+gj
m2= *_i32(a,uint32(m1)+4)
m3=mT<<(uint(dl)%32)
m4=m0+m3
Ch= *_i32(a,uint32(m4)+4)
Ci= *_i32(a,uint32(m4))
m5= *_i32(a,uint32(m1))
y=Ci-m5
m6=0
Cj= *_i32(a,uint32(mZ)+4)
m7= *_i32(a,uint32(mW)+4)
dm=Cj-m7
aF=m6-dm
kA=base.I64_extend_i32_s(int32(64))
if kA==0{goto lc
}
yJ=base.I64_extend_i32_s(aF)
if aF<0{goto ld
}
yK=yJ
le:yL=base.I64_extend_i32_s(y)
if y<0{goto lf
}
yM=yL
lg:Rc=base.I64_div_u_s(yK*yM+int64(uint64(kA)>>1),kA)
gk=base.I32_wrap_i64(Rc)
lh:m8=0
m9=y>>31|1
if aF<m8{goto li
}
na=m9
lj:if na<0{goto lk
}
nb=gk
ll:z=Ch-m2
A=Cg-mX
kB=base.I64_extend_i32_s(int32(64))
if kB==0{goto lm
}
yN=base.I64_extend_i32_s(A)
if A<0{goto ln
}
yO=yN
lo:yP=base.I64_extend_i32_s(z)
if z<0{goto lp
}
yQ=yP
lq:Rd=base.I64_div_u_s(yO*yQ+int64(uint64(kB)>>1),kB)
gl=base.I32_wrap_i64(Rd)
lr:nc=0
nd=z>>31|1
if A<nc{goto ls
}
ne=nd
lt:if ne<0{goto lu
}
nf=gl
lv:s=nb+nf
ng=s>>31
kC=base.I64_extend_i32_s(int32(64))
if kC==0{goto lw
}
yR=base.I64_extend_i32_s(A)
if A<0{goto lx
}
yS=yR
ly:yT=base.I64_extend_i32_s(y)
if y<0{goto lz
}
yU=yT
lA:Re=base.I64_div_u_s(yS*yU+int64(uint64(kC)>>1),kC)
gm=base.I32_wrap_i64(Re)
lB:nh=0
ni=y>>31|1
if A<nh{goto lC
}
nj=ni
lD:if nj<0{goto lE
}
nk=gm
lF:kD=base.I64_extend_i32_s(int32(64))
if kD==0{goto lG
}
yV=base.I64_extend_i32_s(dm)
if dm<0{goto lH
}
yW=yV
lI:yX=base.I64_extend_i32_s(z)
if z<0{goto lJ
}
yY=yX
lK:Rf=base.I64_div_u_s(yW*yY+int64(uint64(kD)>>1),kD)
gn=base.I32_wrap_i64(Rf)
lL:nl=0
nm=z>>31|1
if dm<nl{goto lM
}
nn=nm
lN:if nn<0{goto lO
}
no=gn
lP:np=nk+no
nq=np>>31
if np^nq-nq<(s^ng-ng)*19{goto lQ
}
nH= *_i32(a,uint32(l0)+104)
nI= *_i32(a,uint32(l0)+48)
nJ=nI+mV
Cp= *_i32(a,uint32(nJ))
nK= *_i32(a,uint32(l0)+76)
nL=nK+m3
Cq= *_i32(a,uint32(nL))
nM=nK+gj
Cr= *_i32(a,uint32(nM))
nN=nI+mY
Cs= *_i32(a,uint32(nN))
nO=4
Ct=base.I32_div_s(Cp+(Cq+Cr)+Cs,nO)
*_i32(a,uint32(nH+bC<<3))=Ct
Cu= *_i32(a,uint32(nN)+4)
Cv= *_i32(a,uint32(nJ)+4)
Cw= *_i32(a,uint32(nL)+4)
Cx= *_i32(a,uint32(nM)+4)
Cy=base.I32_div_s(Cu+(Cv+(Cw+Cx)),nO)
nP=nH
nQ=Cy
lR: *_i32(a,uint32(nP+bC<<3)+4)=nQ
Cz= *_i32(a,uint32(l0)+112)
nR=Cz+bC
CA=int32(*_u8(a,uint32(nR)))
CB=CA|24
*_u8(a,uint32(nR))=uint8(CB)
goto a
lc:gk=2147483647
goto lh
ld:yK=0-yJ
goto le
lf:yM=0-yL
goto lg
li:na=m8-m9
goto lj
lk:nb=m6-gk
goto ll
lm:gl=2147483647
goto lr
ln:yO=0-yN
goto lo
lp:yQ=0-yP
goto lq
ls:ne=nc-nd
goto lt
lu:nf=0-gl
goto lv
lw:gm=2147483647
goto lB
lx:yS=0-yR
goto ly
lz:yU=0-yT
goto lA
lC:nj=nh-ni
goto lD
lE:nk=0-gm
goto lF
lG:gn=2147483647
goto lL
lH:yW=0-yV
goto lI
lJ:yY=0-yX
goto lK
lM:nn=nl-nm
goto lN
lO:no=0-gn
goto lP
lQ:gp=mX-m5
kE=base.I64_extend_i32_s(int32(64))
if kE==0{goto lS
}
yZ=base.I64_extend_i32_s(aF)
if aF<0{goto lT
}
y0=yZ
lU:y1=base.I64_extend_i32_s(gp)
if gp<0{goto lV
}
y2=y1
lW:Rg=base.I64_div_u_s(y0*y2+int64(uint64(kE)>>1),kE)
gq=base.I32_wrap_i64(Rg)
lX:nr=0
ns=gp>>31|1
if aF<nr{goto lY
}
nt=ns
lZ:if nt<0{goto l0
}
nu=gq
l1:gr=m7-m2
kF=base.I64_extend_i32_s(int32(64))
if kF==0{goto l2
}
y3=base.I64_extend_i32_s(A)
if A<0{goto l3
}
y4=y3
l4:y5=base.I64_extend_i32_s(gr)
if gr<0{goto l5
}
y6=y5
l6:Rh=base.I64_div_u_s(y4*y6+int64(uint64(kF)>>1),kF)
gs=base.I32_wrap_i64(Rh)
l7:nv=0
nw=gr>>31|1
if A<nv{goto l8
}
nx=nw
l9:if nx<0{goto ma
}
ny=gs
mb:aG=nu+ny
dn=0
y7=base.I64_extend_i32_s(s)
Ck=base.B2i32(s<dn)
if s<dn{goto mc
}
fJ=y7
md:if fJ==0{goto me
}
y8=base.I64_extend_i32_s(y)
if y<0{goto mf
}
y9=y8
mg:za=base.I64_extend_i32_s(aG)
if aG<0{goto mh
}
zb=za
mi:Ri=base.I64_div_u_s(y9*zb+int64(uint64(fJ)>>1),fJ)
gt=base.I32_wrap_i64(Ri)
mj:gu=0
nz=aG>>31|1
if y<gu{goto mk
}
gv=nz
ml:if s<dn{goto mm
}
nA=gv
mn:if nA<0{goto mo
}
nB=gt
mp:do=0
zc=base.I64_extend_i32_s(s)
Cl=base.B2i32(s<do)
if s<do{goto mq
}
fK=zc
mr:if fK==0{goto ms
}
zd=base.I64_extend_i32_s(z)
if z<0{goto mt
}
ze=zd
mu:zf=base.I64_extend_i32_s(aG)
if aG<0{goto mv
}
zg=zf
mw:Rj=base.I64_div_u_s(ze*zg+int64(uint64(fK)>>1),fK)
gw=base.I32_wrap_i64(Rj)
mx:gx=0
nC=aG>>31|1
if z<gx{goto my
}
gy=nC
mz:if s<do{goto mA
}
nD=gy
mB:if nD<0{goto mC
}
nE=gw
mD:nF= *_i32(a,uint32(l0)+104)
Cm= *_i32(a,uint32(l0)+76)
nG=Cm+gj
Cn= *_i32(a,uint32(nG))
*_i32(a,uint32(nF+bC<<3))=nB+Cn
Co= *_i32(a,uint32(nG)+4)
nP=nF
nQ=nE+Co
goto lR
lS:gq=2147483647
goto lX
lT:y0=0-yZ
goto lU
lV:y2=0-y1
goto lW
lY:nt=nr-ns
goto lZ
l0:nu=0-gq
goto l1
l2:gs=2147483647
goto l7
l3:y4=0-y3
goto l4
l5:y6=0-y5
goto l6
l8:nx=nv-nw
goto l9
ma:ny=0-gs
goto mb
mc:fJ=0-y7
goto md
me:gt=2147483647
goto mj
mf:y9=0-y8
goto mg
mh:zb=0-za
goto mi
mk:gv=gu-nz
goto ml
mm:nA=gu-gv
goto mn
mo:nB=dn-gt
goto mp
mq:fK=0-zc
goto mr
ms:gw=2147483647
goto mx
mt:ze=0-zd
goto mu
mv:zg=0-zf
goto mw
my:gy=gx-nC
goto mz
mA:nD=gx-gy
goto mB
mC:nE=do-gw
goto mD
aV:dp=l0+nS
CH= *_i32(a,uint32(dp)+24)
*_i32(a,uint32(i)+24)=CH
Rk= *_i64(a,uint32(dp)+16)
*_i64(a,uint32(i)+16)=Rk
Rl= *_i64(a,uint32(dp)+8)
*_i64(a,uint32(i)+8)=Rl
Rm= *_i64(a,uint32(dp))
*_i64(a,uint32(i))=Rm
CI= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+238)=uint16(CI)
goto a
iM:nS=124
goto aV
aU:dq=l0+nT
CL= *_i32(a,uint32(dq)+24)
*_i32(a,uint32(g)+24)=CL
Rn= *_i64(a,uint32(dq)+16)
*_i64(a,uint32(g)+16)=Rn
Ro= *_i64(a,uint32(dq)+8)
*_i64(a,uint32(g)+8)=Ro
Rp= *_i64(a,uint32(dq))
*_i64(a,uint32(g))=Rp
CM= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+240)=uint16(CM)
goto a
iL:nT=124
goto aU
aT:dr=l0+nU
CP= *_i32(a,uint32(dr)+24)
*_i32(a,uint32(f)+24)=CP
Rq= *_i64(a,uint32(dr)+16)
*_i64(a,uint32(f)+16)=Rq
Rr= *_i64(a,uint32(dr)+8)
*_i64(a,uint32(f)+8)=Rr
Rs= *_i64(a,uint32(dr))
*_i64(a,uint32(f))=Rs
CQ= *_i32(a,uint32(b))
*_u16(a,uint32(l0)+242)=uint16(CQ)
goto a
iK:nU=124
goto aT
aS:P=l0+nV
nW= *_i32(a,uint32(P)+24)
*_i32(a,uint32(i)+24)=nW
zh= *_i64(a,uint32(P)+16)
*_i64(a,uint32(i)+16)=zh
zi= *_i64(a,uint32(P)+8)
*_i64(a,uint32(i)+8)=zi
zj= *_i64(a,uint32(P))
*_i64(a,uint32(i))=zj
Rt= *_i64(a,uint32(P))
Ru= *_i64(a,uint32(P)+8)
Rv= *_i64(a,uint32(P)+16)
CT= *_i32(a,uint32(P)+24)
*_i64(a,uint32(f))=zj
*_i32(a,uint32(g)+24)=CT
*_i64(a,uint32(g)+16)=Rv
*_i64(a,uint32(g)+8)=Ru
*_i64(a,uint32(g))=Rt
*_i64(a,uint32(f)+8)=zi
*_i64(a,uint32(f)+16)=zh
*_i32(a,uint32(f)+24)=nW
gz=int32(*_u16(a,uint32(b)))
*_u16(a,uint32(l0)+242)=uint16(gz)
*_u16(a,uint32(l0)+240)=uint16(gz)
*_u16(a,uint32(l0)+238)=uint16(gz)
goto a
iJ:nV=124
goto aS
iD:nX=16
goto iE
iF:nZ=nY
goto iG
iH:n0=132
goto iI
iy:n3=aH+1
if n1<=n3{goto e
}
CX=int32(*_u8(a,uint32(j+n3)))
n4=2-CX*gC
*_i32(a,uint32(l0)+332)=n4
gD=n4
goto iz
iB:gE=bE-1
goto iC
iA:n5=bE+1
if n5!=0{gA=aH
gB=gD
bE=n5
goto aR
}
goto a
iw:CZ= *_i32(a,uint32(r))
n8=4
C0= *_i32(a,uint32(CZ+n7<<(uint(n8)%32)-n8))
C1= *_i32(a,uint32(C0)+8)
if C1<gG{bF=gF
goto Y
}
goto ix
iu:oc=0
C9=int32(*_u8(a,uint32(l0)+462))
if C9==oc{od=oc
goto iv
}
*_i32(a,uint32(l0)+16)=134
*_i32(a,uint32(b))=0
goto a
ir:Db=int32(*_u8(a,uint32(l0)+462))
if Db==0{goto a
}
goto c
is:base.MemoryCopy(m,gJ,gJ+4,og)
goto it
mE:Dg= *_i32(a,uint32(l0)+48)
oh=3
oi=Dg+gL<<(uint(oh)%32)
Dh= *_i32(a,uint32(oi))
Di= *_i32(a,uint32(l0)+76)
oj=Di+gK<<(uint(oh)%32)
Dj= *_i32(a,uint32(oj))
Dk= *_i32(a,uint32(oi)+4)
Dl= *_i32(a,uint32(oj)+4)
Dm= *_i32(a,uint32(l0)+476)
Dn=m.T0[Dm].(func(*base.Module,int32,int32,int32)int32)(m,l0,Dh-Dj,Dk-Dl)
a=m.M
Do=m.ExcPending
if Do!=0{goto b
}
ok=base.I32_div_s(Dn,int32(2))
Dp= *_i32(a,uint32(l0)+488)
m.T0[Dp].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,gK,ok)
a=m.M
Dq=m.ExcPending
if Dq!=0{goto b
}
Dr= *_i32(a,uint32(l0)+488)
m.T0[Dr].(func(*base.Module,int32,int32,int32,int32))(m,l0,i,gL,0-ok)
a=m.M
Ds=m.ExcPending
if Ds!=0{goto b
}
goto a
ip:gL=int32(*_u16(a,uint32(b)+4))
De=int32(*_u16(a,uint32(i)))
if uint32(gL)<uint32(De){goto mE
}
goto iq
b:return 0
X:aI=16
aJ=128
goto q
aQ:or=ag+20
if uint32(or)<uint32(gM+ol*20){ag=or
goto ik
}
goto X
il:aI=bG
aJ=130
goto q
im:aI=bG
aJ=132
goto q
in:aI=bG
aJ=138
goto q
io:aI=bG
aJ=131
goto q
ie:DA=int32(*_u8(a,uint32(l0)+462))
if DA==0{goto a
}
goto c
ig:gQ= -9
goto ih
ii:ou=gQ&239
goto ij
h3:ox=aK+du*20
DH= *_i32(a,uint32(ox)+12)
if DH==du{bH=ox
goto h9
}
goto h4
h5:dv=aK+ow*20
goto h6
h7:dx=aK
goto aP
ia:oy=130
*_i32(a,uint32(l0)+16)=oy
e=oy
goto d
ib:dA=132
dB=dz
dC=gU
goto W
ic:dA=138
dB=dz
dC=gU
goto W
id:dA=131
dB=dz
dC=gU
goto W
hV:oG=aL+dE*20
DT= *_i32(a,uint32(oG)+12)
if DT==dE{bJ=oG
goto hY
}
dF=aL+gW*20
goto hW
hZ:B=130
C=Q
goto f
h0:B=132
C=Q
goto f
h1:B=138
C=Q
goto f
h2:B=131
C=Q
goto f
hL:D1= *_i32(a,uint32(b))
oO=D1
oP=0
goto hO
hP: *_i32(a,uint32(l0)+384)=bK
goto hQ
hU: *_i32(a,uint32(aM)+8)=aN
goto a
hS:oV=aN+1
if oS<=oV{goto e
}
D6=int32(*_u8(a,uint32(j+oV)))
oW=2-D6*g7
*_i32(a,uint32(l0)+332)=oW
oX=oW
goto hT
hF:bN=136
bO=dM
goto D
hG: *_i32(a,uint32(l0)+392)=g8
D8= *_i32(a,uint32(bM)+12)
D9= *_i32(a,uint32(D8)+4)
o5=0
o6=D9
o7=320
o8=332
goto hK
hH:bN=132
bO=dM
goto D
hI:bN=138
bO=dM
goto D
hJ:bN=131
bO=dM
goto D
hE:Eb=int32(*_u8(a,uint32(l0)+462))
if Eb==0{goto a
}
goto c
hx:Eo= *_i32(a,uint32(l0)+132)
Ep= *_i32(a,uint32(l0)+136)
hd=8
he=pd
dN=Eo
pe=Ep
goto hy
hA:o=ph
goto hB
hD:n=t+h
dQ=n+1
Ey=base.B2i32(uint32(o)<uint32(dQ))
if Ey==0{goto mF
}
bV=dQ
mG:pI= *_i32(a,uint32(bQ))
pJ= *_i32(a,uint32(hg))
if pI==pJ{goto mH
}
u=pI-pJ
if uint32(n)<=uint32(h){goto bq
}
if t&3!=0{goto mI
}
mJ:if uint32(t-1)<3{goto bq
}
pM=3
pN=dP&pM
ai=dN+(h+pN)<<(uint(pM)%32)
pO=pN
mK:EH= *_i32(a,uint32(ai))
*_i32(a,uint32(ai))=EH+u
pP=ai+8
EI= *_i32(a,uint32(pP))
*_i32(a,uint32(pP))=EI+u
pQ=ai+16
EJ= *_i32(a,uint32(pQ))
*_i32(a,uint32(pQ))=EJ+u
pR=ai+24
EK= *_i32(a,uint32(pR))
*_i32(a,uint32(pR))=EK+u
pS=pO+4
if t!=pS{ai=ai+32
pO=pS
goto mK
}
bq:if uint32(o)<uint32(dQ){goto mL
}
if(o-h-t)&3!=0{goto mM
}
mN:if 4294967292<uint32(h-o+t){goto mO
}
pX=3
pY=dO&pX
hy=pY<<(uint(pX)%32)
pZ=hh-pY
mP:d2=bQ+hy
p0=d2+8
EM= *_i32(a,uint32(p0))
*_i32(a,uint32(p0))=EM+u
p1=d2+16
EN= *_i32(a,uint32(p1))
*_i32(a,uint32(p1))=EN+u
p2=d2+24
EO= *_i32(a,uint32(p2))
*_i32(a,uint32(p2))=EO+u
p3=32
p4=d2+p3
EP= *_i32(a,uint32(p4))
*_i32(a,uint32(p4))=EP+u
p5=pZ-4
if p5!=0{hy=hy+p3
pZ=p5
goto mP
}
R=bV
goto j
mQ:bW=(p+1)&65535
if uint32(o)<uint32(bW){goto F
}
p6= *_i32(a,uint32(c)+12)
if uint32(p6)<=uint32(p){goto F
}
if uint32(p6)<=uint32(n){goto F
}
hz= *_i32(a,uint32(c)+8)
p7=3
d3= *_i32(a,uint32(hz+p<<(uint(p7)%32)))
d4= *_i32(a,uint32(hz+n<<(uint(p7)%32)))
if d3<=d4{goto mR
}
p8=n
p9=p
qa=d3
hA=d4
mS:d5= *_i32(a,uint32(c)+4)
qb=3
qc=p9<<(uint(qb)%32)
hB= *_i32(a,uint32(d5+qc))
hC= *_i32(a,uint32(c))
hD= *_i32(a,uint32(hC+qc))
qd=hB-hD
qe=p8<<(uint(qb)%32)
bX= *_i32(a,uint32(d5+qe))
hE= *_i32(a,uint32(hC+qe))
qf=bX-hE
if base.B2i32(d3!=d4)&base.B2i32(hB!=bX)==0{goto mT
}
qm=0
qn=bW
bY=bW<<3
d7=qm
d8=qm
d9=d5
ea=hz
mU:EQ= *_i32(a,uint32(c))
eb= *_i32(a,uint32(EQ+bY))
if eb<=hE{goto mV
}
if hD<=eb{goto mW
}
if d7&255==0{goto mX
}
hH=d8
qo=d9
hI=ea
mY:EU= *_i32(a,uint32(bY+hI))
zm=base.I64_extend_i32_s(EU-hA)*base.I64_extend_i32_s(hH)
hJ=bX+base.I32_wrap_i64(int64(uint64(zm+zm>>63+32768)>>16))
hK=1
hL=hH
ec=qo
hM=hI
br: *_i32(a,uint32(bY+ec))=hJ
qp=qn+1
if uint32(qp)<=uint32(o){qn=qp
bY=bY+8
d7=hK
d8=hL
d9=ec
ea=hM
goto mU
}
F:if n==0{goto mZ
}
hN=n-1
if uint32(hN)<uint32(h){goto G
}
qq= *_i32(a,uint32(c)+12)
if uint32(qq)<=uint32(p){goto G
}
if uint32(qq)<=uint32(n){goto G
}
hO= *_i32(a,uint32(c)+8)
qr=3
ed= *_i32(a,uint32(hO+p<<(uint(qr)%32)))
ee= *_i32(a,uint32(hO+n<<(uint(qr)%32)))
if ed<=ee{goto m0
}
qs=n
qt=p
qu=ed
hP=ee
m1:ef= *_i32(a,uint32(c)+4)
qv=3
qw=qt<<(uint(qv)%32)
hQ= *_i32(a,uint32(ef+qw))
hR= *_i32(a,uint32(c))
hS= *_i32(a,uint32(hR+qw))
qx=hQ-hS
qy=qs<<(uint(qv)%32)
bZ= *_i32(a,uint32(ef+qy))
hT= *_i32(a,uint32(hR+qy))
qz=bZ-hT
if base.B2i32(ed!=ee)&base.B2i32(hQ!=bZ)==0{goto m2
}
qG=0
qH=h
b0=h<<3
eh=qG
ei=qG
ej=ef
ek=hO
m3:EV= *_i32(a,uint32(c))
el= *_i32(a,uint32(EV+b0))
if el<=hT{goto m4
}
if hS<=el{goto m5
}
if eh&255==0{goto m6
}
hW=ei
qI=ej
hX=ek
m7:EZ= *_i32(a,uint32(b0+hX))
zn=base.I64_extend_i32_s(EZ-hP)*base.I64_extend_i32_s(hW)
hY=bZ+base.I32_wrap_i64(int64(uint64(zn+zn>>63+32768)>>16))
hZ=1
h0=hW
em=qI
h1=hX
bs: *_i32(a,uint32(b0+em))=hY
qJ=qH+1
if uint32(qJ)<=uint32(hN){qH=qJ
b0=b0+8
eh=hZ
ei=h0
ej=em
ek=h1
goto m3
}
G:R=bU
goto j
mF:D=dQ
ah=n
m8:Ez= *_i32(a,uint32(l0)+140)
EA=int32(*_u8(a,uint32(Ez+D)))
if hd&EA!=0{goto m9
}
p=ah
na:bU=D+1
if uint32(bU)<=uint32(o){D=bU
ah=p
goto m8
}
if h-p+t!=0{goto mQ
}
bV=bU
goto mG
m9:pn=1
bR=ah+pn
hi=D-pn
if uint32(hi)<uint32(bR){goto H
}
po= *_i32(a,uint32(c)+12)
if uint32(po)<=uint32(ah){goto H
}
if uint32(po)<=uint32(D){goto H
}
hj= *_i32(a,uint32(c)+8)
pp=3
dR= *_i32(a,uint32(hj+ah<<(uint(pp)%32)))
dS= *_i32(a,uint32(hj+D<<(uint(pp)%32)))
if dR<=dS{goto nb
}
pq=D
pr=ah
ps=dR
hk=dS
nc:dT= *_i32(a,uint32(c)+4)
pt=3
pu=pr<<(uint(pt)%32)
hl= *_i32(a,uint32(dT+pu))
hm= *_i32(a,uint32(c))
hn= *_i32(a,uint32(hm+pu))
pv=hl-hn
pw=pq<<(uint(pt)%32)
bS= *_i32(a,uint32(dT+pw))
ho= *_i32(a,uint32(hm+pw))
px=bS-ho
if base.B2i32(dR!=dS)&base.B2i32(hl!=bS)==0{goto nd
}
pE=0
pF=bR
bT=bR<<3
dV=pE
dW=pE
dX=dT
dY=hj
ne:EB= *_i32(a,uint32(c))
dZ= *_i32(a,uint32(EB+bT))
if dZ<=ho{goto nf
}
if hn<=dZ{goto ng
}
if dV&255==0{goto nh
}
hr=dW
pG=dX
hs=dY
ni:EF= *_i32(a,uint32(bT+hs))
zl=base.I64_extend_i32_s(EF-hk)*base.I64_extend_i32_s(hr)
ht=bS+base.I32_wrap_i64(int64(uint64(zl+zl>>63+32768)>>16))
hu=1
hv=hr
d0=pG
hw=hs
bt: *_i32(a,uint32(bT+d0))=ht
pH=pF+1
if uint32(pH)<=uint32(hi){pF=pH
bT=bT+8
dV=hu
dW=hv
dX=d0
dY=hw
goto ne
}
H:p=D
goto na
nb:pq=ah
pr=D
ps=dS
hk=dR
goto nc
nd:py=bR<<3
hp=py+dT
pz=bR
hq=hm+py
nj:dU= *_i32(a,uint32(hq))
if dU<hn{goto nk
}
pA=dU+pv
nl:if ho<dU{goto nm
}
pB=dU+px
nn: *_i32(a,uint32(hp))=pB
pC=8
pD=pz+1
if uint32(pD)<=uint32(hi){hp=hp+pC
pz=pD
hq=hq+pC
goto nj
}
goto H
nk:pA=bS
goto nl
nm:pB=pA
goto nn
nf:ht=dZ+px
hu=dV
hv=dW
d0=dX
hw=dY
goto bt
ng:ht=dZ+pv
hu=dV
hv=dW
d0=dX
hw=dY
goto bt
nh:EC=Fn30780(m,hl-bS,ps-hk)
a=m.M
ED= *_i32(a,uint32(c)+4)
EE= *_i32(a,uint32(c)+8)
hr=EC
pG=ED
hs=EE
goto ni
mH:R=bV
goto j
mI:pK=dP&3
d1=pm
no:EG= *_i32(a,uint32(d1))
*_i32(a,uint32(d1))=EG+u
pL=pK-1
if pL!=0{pK=pL
d1=d1+8
goto no
}
goto mJ
mL:R=bV
goto j
mM:pT=3
hx=0
np:pU=8
pV=bQ+hx+pU
EL= *_i32(a,uint32(pV))
*_i32(a,uint32(pV))=EL+u
pW=hx+pU
if dO&pT<<(uint(pT)%32)!=pW{hx=pW
goto np
}
goto mN
mO:R=bV
goto j
mR:p8=p
p9=n
qa=d4
hA=d3
goto mS
mT:qg=bW<<3
hF=qg+d5
qh=bW
hG=hC+qg
nq:d6= *_i32(a,uint32(hG))
if d6<hD{goto nr
}
qi=d6+qd
ns:if hE<d6{goto nt
}
qj=d6+qf
nu: *_i32(a,uint32(hF))=qj
qk=8
ql=qh+1
if uint32(ql)<=uint32(o){hF=hF+qk
qh=ql
hG=hG+qk
goto nq
}
goto F
nr:qi=bX
goto ns
nt:qj=qi
goto nu
mV:hJ=eb+qf
hK=d7
hL=d8
ec=d9
hM=ea
goto br
mW:hJ=eb+qd
hK=d7
hL=d8
ec=d9
hM=ea
goto br
mX:ER=Fn30780(m,hB-bX,qa-hA)
a=m.M
ES= *_i32(a,uint32(c)+4)
ET= *_i32(a,uint32(c)+8)
hH=ER
qo=ES
hI=ET
goto mY
mZ:R=bU
goto j
m0:qs=p
qt=n
qu=ee
hP=ed
goto m1
m2:qA=h<<3
hU=qA+ef
qB=h
hV=hR+qA
nv:eg= *_i32(a,uint32(hV))
if eg<hS{goto nw
}
qC=eg+qx
nx:if hT<eg{goto ny
}
qD=eg+qz
nz: *_i32(a,uint32(hU))=qD
qE=8
qF=qB+1
if uint32(qF)<=uint32(hN){hU=hU+qE
qB=qF
hV=hV+qE
goto nv
}
goto G
nw:qC=bZ
goto nx
ny:qD=qC
goto nz
m4:hY=el+qz
hZ=eh
h0=ei
em=ej
h1=ek
goto bs
m5:hY=el+qx
hZ=eh
h0=ei
em=ej
h1=ek
goto bs
m6:EW=Fn30780(m,hQ-bZ,qu-hP)
a=m.M
EX= *_i32(a,uint32(c)+4)
EY= *_i32(a,uint32(c)+8)
hW=EW
qI=EX
hX=EY
goto m7
hk:E1=int32(*_u8(a,uint32(l0)+462))
if E1==0{goto U
}
*_i32(a,uint32(l0)+16)=129
goto U
hl:qP=234
goto hm
hn:qR=40
goto ho
hp:E3=int32(*_u8(a,uint32(l0)+462))
if E3==0{goto a
}
goto c
hr:Fe=int32(*_u8(a,uint32(l0)+462))
if Fe!=0{goto c
}
goto aL
hs:Fg= *_i32(a,uint32(l0)+516)
if Fg==0{goto nA
}
nB:Fj= *_i32(a,uint32(l0)+112)
qX=Fj+b1
Fk=int32(*_u8(a,uint32(qX)))
Fl=Fk|8
*_u8(a,uint32(qX))=uint8(Fl)
goto ht
nA:Fh= *_i32(a,uint32(l0)+104)
qW=Fh+b1<<3
Fi= *_i32(a,uint32(qW))
*_i32(a,uint32(qW))=Fi+base.I32_wrap_i64(int64(uint64(zt+zt>>(uint(zq)%64)+zr)>>(uint(zs)%64)))
goto nB
hu:Fo= *_i32(a,uint32(l0)+104)
qY=Fo+b1<<3
Fp= *_i32(a,uint32(qY)+4)
*_i32(a,uint32(qY)+4)=Fp+base.I32_wrap_i64(int64(uint64(zp+zp>>(uint(zq)%64)+zr)>>(uint(zs)%64)))
goto hv
g1:Fu=int32(*_u16(a,uint32(l0)+98))
q1=Fu
goto g2
g3:Fv=int32(*_u8(a,uint32(l0)+462))
if Fv!=0{goto c
}
goto a
g4:q3=234
goto g5
g6:q4=40
goto g7
g8:Fx=int32(*_u8(a,uint32(l0)+462))
if Fx!=0{goto c
}
goto a
g9:FH= *_i32(a,uint32(l0)+116)
q9=1
FI=int32(*_u16(a,uint32(FH+eo<<(uint(q9)%32)-2)))
FJ=int32(*_u16(a,uint32(l0)+120))
ep=FI-FJ+q9
goto ha
hb:FL=int32(*_u16(a,uint32(f)))
h7=FL
goto hc
hd:rb= -1
goto he
hg:FQ= *_i32(a,uint32(l0)+516)
if FQ==0{goto nC
}
nD:FT= *_i32(a,uint32(l0)+112)
rd=FT+b2
FU=int32(*_u8(a,uint32(rd)))
FV=FU|8
*_u8(a,uint32(rd))=uint8(FV)
goto hh
nC:FR= *_i32(a,uint32(l0)+104)
rc=FR+eq
FS= *_i32(a,uint32(rc))
*_i32(a,uint32(rc))=FS+base.I32_wrap_i64(int64(uint64(zz+zz>>(uint(zw)%64)+zx)>>(uint(zy)%64)))
goto nD
hi:FY= *_i32(a,uint32(l0)+104)
re=FY+eq+4
FZ= *_i32(a,uint32(re))
*_i32(a,uint32(re))=FZ+base.I32_wrap_i64(int64(uint64(zv+zv>>(uint(zw)%64)+zx)>>(uint(zy)%64)))
goto hj
bu:rl=d&1
if rl!=0{goto nE
}
rm=236
nF:h8=int32(*_u16(a,uint32(l0+rm)))
if rl!=0{goto nG
}
rn=68
nH:h9=l0+rn
F5=int32(*_u16(a,uint32(h9)))
if uint32(F5)<=uint32(h8){goto nI
}
b3= *_i32(a,uint32(rk))
ro= *_i32(a,uint32(h9)+8)
rp=h8<<3
rq=ro+rp
F7= *_i32(a,uint32(rq))
F8= *_i32(a,uint32(h9)+4)
rr=F8+rp
F9= *_i32(a,uint32(rr))
Ga= *_i32(a,uint32(rq)+4)
Gb= *_i32(a,uint32(rr)+4)
Gc= *_i32(a,uint32(l0)+476)
Gd=m.T0[Gc].(func(*base.Module,int32,int32,int32)int32)(m,l0,F7-F9,Ga-Gb)
a=m.M
Ge=m.ExcPending
if Ge!=0{goto b
}
zA=base.I64_extend_i32_s(Gd)
RE=int64(*_i32(a,uint32(l0)+472))
zB=zA*RE
er=base.I32_wrap_i64(int64(uint64(zB+zB>>63+32768)>>16))
if ro!=b3{goto nJ
}
aj=h8
nK:RF=int64(*_i32(a,uint32(l0)+468))
zC=RF*zA
es=base.I32_wrap_i64(int64(uint64(zC+zC>>63+32768)>>16))
if es==0{goto x
}
Gf= *_i32(a,uint32(l0)+516)
if Gf!=0{goto x
}
if E==0{goto x
}
if E!=1{goto nL
}
ia=0
nM:if aj==ia{goto x
}
ru=b3+ia<<3
Gi= *_i32(a,uint32(ru))
*_i32(a,uint32(ru))=Gi+es
x:if er==0{goto a
}
Gj= *_i32(a,uint32(l0)+516)
if Gj==7{goto a
}
if E==0{goto a
}
if E!=1{goto nN
}
ib=0
nO:if aj==ib{goto a
}
rx=b3+ib<<3
Gm= *_i32(a,uint32(rx)+4)
*_i32(a,uint32(rx)+4)=Gm+er
goto a
gZ:F4=int32(*_u16(a,uint32(l0)+152))
E=F4
rk=l0+160
goto bu
g0:rh=int32(*_u16(a,uint32(l0)+124))
ri=4
if uint32(ri)<uint32(rh){goto nP
}
rj=0
nQ:E=rj
rk=l0+132
goto bu
nP:rj=rh-ri
goto nQ
nE:rm=234
goto nF
nG:rn=40
goto nH
nI:F6=int32(*_u8(a,uint32(l0)+462))
if F6!=0{goto c
}
goto a
nJ:aj= -1
goto nK
nL:b4=b3
b5=0
nR:if b5!=aj{goto nS
}
nT:if b5+1!=aj{goto nU
}
nV:rt=b5+2
if rt!=E&-2{b4=b4+16
b5=rt
goto nR
}
if E&1==0{goto x
}
ia=b5+2
goto nM
nS:Gg= *_i32(a,uint32(b4))
*_i32(a,uint32(b4))=Gg+es
goto nT
nU:rs=b4+8
Gh= *_i32(a,uint32(rs))
*_i32(a,uint32(rs))=Gh+es
goto nV
nN:b6=b3+12
b7=0
nW:if b7!=aj{goto nX
}
nY:if b7+1!=aj{goto nZ
}
n0:rw=b7+2
if rw!=E&-2{b6=b6+16
b7=rw
goto nW
}
if E&1==0{goto a
}
ib=b7+2
goto nO
nX:rv=b6-8
Gk= *_i32(a,uint32(rv))
*_i32(a,uint32(rv))=Gk+er
goto nY
nZ:Gl= *_i32(a,uint32(b6))
*_i32(a,uint32(b6))=Gl+er
goto n0
gS:Gr=int32(*_u8(a,uint32(l0)+462))
if Gr==0{goto T
}
*_i32(a,uint32(l0)+16)=129
goto T
gU:Gt=int32(*_u8(a,uint32(l0)+462))
if Gt!=0{goto c
}
goto p
gV:if id==0{goto bv
}
if rz==7{goto p
}
Gu=int32(*_u8(a,uint32(l0)+461))
if Gu!=0{goto n1
}
n2:Gw= *_i32(a,uint32(l0)+112)
Gx=int32(*_u8(a,uint32(Gw+ak)))
if Gx&16==0{goto p
}
bv:Gy=int32(*_u16(a,uint32(l0)+252))
if Gy!=0{goto n3
}
n4:GC=int32(*_u16(a,uint32(l0)+254))
if GC==0{goto p
}
GD= *_i32(a,uint32(l0)+516)
if GD!=7{goto gY
}
goto aJ
n1:Gv=int32(*_u16(a,uint32(l0)+254))
if Gv!=0{goto bv
}
goto n2
n3:Gz= *_i32(a,uint32(l0)+112)
rA=Gz+ak
GA=int32(*_u8(a,uint32(rA)))
GB=GA|8
*_u8(a,uint32(rA))=uint8(GB)
goto n4
gW:GF= *_i32(a,uint32(l0)+104)
rB=GF+ak<<3
GG= *_i32(a,uint32(rB))
*_i32(a,uint32(rB))=GG+base.I32_wrap_i64(int64(uint64(zI+zI>>(uint(zF)%64)-zG)>>(uint(zH)%64)))
GH= *_i32(a,uint32(l0)+112)
rC=GH+ak
GI=int32(*_u8(a,uint32(rC)))
GJ=GI|8
*_u8(a,uint32(rC))=uint8(GJ)
goto gX
gv:GR=int32(*_u8(a,uint32(l0)+462))
if GR==0{goto o
}
*_i32(a,uint32(l0)+16)=129
goto o
gw:GT=int32(*_u8(a,uint32(l0)+462))
if GT==0{goto o
}
*_i32(a,uint32(l0)+16)=134
goto o
ad:Ht= *_i32(a,uint32(l0)+76)
Hu=int32(*_u16(a,uint32(l0)+236))
rR=Ht+Hu<<3
Hv= *_i32(a,uint32(rR))
Hw= *_i32(a,uint32(b8))
Hx= *_i32(a,uint32(rR)+4)
Hy= *_i32(a,uint32(b8)+4)
Hz= *_i32(a,uint32(l0)+476)
HA=m.T0[Hz].(func(*base.Module,int32,int32,int32)int32)(m,l0,Hv-Hw,Hx-Hy)
a=m.M
HB=m.ExcPending
if HB!=0{goto b
}
ew=b8
S=ik
am=im
in=il
b9=HA
goto aF
n5:rN= *_i32(a,uint32(l0)+188)
rO= *_i32(a,uint32(l0)+192)
if rN==rO{goto n6
}
Hl= *_i32(a,uint32(l0)+80)
rQ=Hl+ij<<3
Hm= *_i32(a,uint32(rQ))
Hn= *_i32(a,uint32(al))
zJ=base.I64_extend_i32_s(Hm-Hn)*base.I64_extend_i32_s(rN)
zK=63
zL=32768
zM=16
Ho= *_i32(a,uint32(rQ)+4)
Hp= *_i32(a,uint32(al)+4)
zN=base.I64_extend_i32_s(Ho-Hp)*base.I64_extend_i32_s(rO)
Hq= *_i32(a,uint32(l0)+480)
Hr=m.T0[Hq].(func(*base.Module,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(int64(uint64(zJ+zJ>>(uint(zK)%64)+zL)>>(uint(zM)%64))),base.I32_wrap_i64(int64(uint64(zN+zN>>(uint(zK)%64)+zL)>>(uint(zM)%64))))
a=m.M
Hs=m.ExcPending
if Hs!=0{goto b
}
b8=ih
ik=al
il=ii
im=Hr
goto ad
gy:G5= *_i32(a,uint32(l0)+72)
rM=G5+rI<<3
G6= *_i32(a,uint32(rM))
G7= *_i32(a,uint32(ev))
G8= *_i32(a,uint32(rM)+4)
G9= *_i32(a,uint32(ev)+4)
Ha= *_i32(a,uint32(l0)+480)
Hb=m.T0[Ha].(func(*base.Module,int32,int32,int32)int32)(m,l0,G6-G7,G8-G9)
a=m.M
Hc=m.ExcPending
if Hc!=0{goto b
}
b8=rH
ik=ev
il=1
im=Hb
goto ad
gx:rK=ig<<3
G1= *_i32(a,uint32(l0)+48)
ih=rK+G1
G2= *_i32(a,uint32(l0)+52)
al=G2+rK
ii=0
ij=int32(*_u16(a,uint32(l0)+236))
G3=int32(*_u16(a,uint32(l0)+68))
if uint32(ij)<uint32(G3){goto n5
}
rL=0
ew=ih
S=al
am=rL
in=ii
b9=rL
goto aF
n6:Hd= *_i32(a,uint32(l0)+80)
rP=Hd+ij<<3
He= *_i32(a,uint32(rP))
Hf= *_i32(a,uint32(al))
Hg= *_i32(a,uint32(rP)+4)
Hh= *_i32(a,uint32(al)+4)
Hi= *_i32(a,uint32(l0)+480)
Hj=m.T0[Hi].(func(*base.Module,int32,int32,int32)int32)(m,l0,He-Hf,Hg-Hh)
a=m.M
Hk=m.ExcPending
if Hk!=0{goto b
}
b8=ih
ik=al
il=ii
im=Hj
goto ad
gA:HD=int32(*_u8(a,uint32(l0)+462))
if HD!=0{goto c
}
goto gR
gB:HE= *_i32(a,uint32(l0)+100)
rT=HE+aO<<3
HF= *_i32(a,uint32(rT))
HG= *_i32(a,uint32(S))
HH= *_i32(a,uint32(rT)+4)
HI= *_i32(a,uint32(S)+4)
HJ= *_i32(a,uint32(l0)+480)
HK=m.T0[HJ].(func(*base.Module,int32,int32,int32)int32)(m,l0,HF-HG,HH-HI)
a=m.M
HL=m.ExcPending
if HL!=0{goto b
}
T=HK
goto aG
gC:HM= *_i32(a,uint32(l0)+108)
rW=HM+aO<<3
HN= *_i32(a,uint32(rW))
HO= *_i32(a,uint32(S))
HP= *_i32(a,uint32(rW)+4)
HQ= *_i32(a,uint32(S)+4)
HR= *_i32(a,uint32(l0)+480)
HS=m.T0[HR].(func(*base.Module,int32,int32,int32)int32)(m,l0,HN-HO,HP-HQ)
a=m.M
HT=m.ExcPending
if HT!=0{goto b
}
T=HS
goto aG
gD:fL=0-zT
goto gE
gF:ip=2147483647
goto gK
gG:zV=0-zU
goto gH
gI:zX=0-zW
goto gJ
gL:ir=iq-rZ
goto gM
gN:r0=iq-ir
goto gO
gP:r1=ex-ip
goto gQ
n7:Ig=int32(*_u16(a,uint32(l0)+240))
if Ig==0{goto n8
}
r4=it
n9:Ip= *_i32(a,uint32(l0)+76)
r5=3
r6=Ip+an<<(uint(r5)%32)
Iq= *_i32(a,uint32(r6))
Ir= *_i32(a,uint32(l0)+48)
r7=Ir+r4<<(uint(r5)%32)
Is= *_i32(a,uint32(r7))
It= *_i32(a,uint32(r6)+4)
Iu= *_i32(a,uint32(r7)+4)
Iv= *_i32(a,uint32(l0)+476)
Iw=m.T0[Iv].(func(*base.Module,int32,int32,int32)int32)(m,l0,Iq-Is,It-Iu)
a=m.M
Ix=m.ExcPending
if Ix!=0{goto b
}
Iy= *_i32(a,uint32(b)+4)
Iz= *_i32(a,uint32(l0)+488)
m.T0[Iz].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,an,Iy-Iw)
a=m.M
IA=m.ExcPending
if IA!=0{goto b
}
*_u16(a,uint32(l0)+236)=uint16(an)
IB=int32(*_u16(a,uint32(l0)+232))
*_u16(a,uint32(l0)+234)=uint16(IB)
IC=int32(*_u8(a,uint32(l0)+328))
if IC&1==0{goto a
}
*_u16(a,uint32(l0)+232)=uint16(an)
goto a
gt:it=int32(*_u16(a,uint32(l0)+232))
Ie=int32(*_u16(a,uint32(l0)+40))
if uint32(it)<uint32(Ie){goto n7
}
goto gu
n8:r3=3
iu=an<<(uint(r3)%32)
Ih= *_i32(a,uint32(l0)+72)
Ii= *_i32(a,uint32(l0)+44)
RJ= *_i64(a,uint32(Ii+it<<(uint(r3)%32)))
*_i64(a,uint32(iu+Ih))=RJ
Ij= *_i32(a,uint32(b)+4)
Ik= *_i32(a,uint32(l0)+492)
m.T0[Ik].(func(*base.Module,int32,int32,int32,int32))(m,l0,g,an,Ij)
a=m.M
Il=m.ExcPending
if Il!=0{goto b
}
Im= *_i32(a,uint32(l0)+76)
In= *_i32(a,uint32(l0)+72)
RK= *_i64(a,uint32(In+iu))
*_i64(a,uint32(Im+iu))=RK
Io=int32(*_u16(a,uint32(l0)+232))
r4=Io
goto n9
gp:ID=int32(*_u8(a,uint32(l0)+462))
if ID==0{goto k
}
*_i32(a,uint32(l0)+16)=129
goto k
gr:IH=int32(*_u8(a,uint32(l0)+462))
if IH!=0{goto c
}
goto gs
oa:IX= *_i32(a,uint32(l0)+500)
ez=m.T0[IX].(func(*base.Module,int32,int32)int32)(m,l0,sd)
a=m.M
IY=m.ExcPending
if IY!=0{goto b
}
IZ=int32(*_u16(a,uint32(l0)+238))
if IZ==0{goto ob
}
oc:I2= *_i32(a,uint32(l0)+48)
sf=I2+aP<<3
I3= *_i32(a,uint32(sf))
I4= *_i32(a,uint32(sf)+4)
I5= *_i32(a,uint32(l0)+476)
iy=m.T0[I5].(func(*base.Module,int32,int32,int32)int32)(m,l0,I3,I4)
a=m.M
I6=m.ExcPending
if I6!=0{goto b
}
I7=int32(*_u8(a,uint32(l0)+328))
if I7&1==0{iA=ez
goto bw
}
sg=ez-iy
sh=sg>>31
si= *_i32(a,uint32(l0)+284)
sj=int32(*_u8(a,uint32(l0)+513))
if sj!=0{goto od
}
sk=si
oe:if sk<sg^sh-sh{goto of
}
iz=ez
og:if sj!=0{iA=iz
goto bw
}
I8= *_i32(a,uint32(l0)+464)
I9=m.T0[I8].(func(*base.Module,int32,int32,int32)int32)(m,l0,iz,0)
a=m.M
Ja=m.ExcPending
if Ja!=0{goto b
}
iA=I9
bw:Jb= *_i32(a,uint32(l0)+488)
m.T0[Jb].(func(*base.Module,int32,int32,int32,int32))(m,l0,i,aP,iA-iy)
a=m.M
Jc=m.ExcPending
if Jc!=0{goto b
}
goto aD
gm:sd= *_i32(a,uint32(b)+4)
IV= *_i32(a,uint32(l0)+336)
if uint32(sd)<uint32(IV){goto oa
}
goto gn
ob:se=aP<<3
I0= *_i32(a,uint32(l0)+44)
ix=se+I0
zY=base.I64_extend_i32_s(ez)
RL=int64(*_i16(a,uint32(l0)+252))
zZ=zY*RL
z0=63
z1= -8192
z2=14
RM=int64(uint64(zZ+zZ>>(uint(z0)%64)-z1)>>(uint(z2)%64))
*_u32(a,uint32(ix))=uint32(RM)
RN=int64(*_i16(a,uint32(l0)+254))
z3=RN*zY
RO=int64(uint64(z3+z3>>(uint(z0)%64)-z1)>>(uint(z2)%64))
*_u32(a,uint32(ix)+4)=uint32(RO)
I1= *_i32(a,uint32(l0)+48)
RP= *_i64(a,uint32(ix))
*_i64(a,uint32(I1+se))=RP
goto oc
od:sk=si>>4
goto oe
of:iz=iy
goto og
gk:sm=ao&3
sn=0
if 4<=uint32(ao){goto oh
}
sp=ca
sq=sn
oi:sr=2
iE=sp
iF=v+(sq<<(uint(sr)%32)+k<<(uint(sr)%32))
ss=sm
oj:Ji=int32(*_u8(a,uint32(iE+(j+1))))
*_i32(a,uint32(iF))=Ji
st=1
su=iE+st
sv=ss-st
if sv!=0{iE=su
iF=iF+4
ss=sv
goto oj
}
sw=su
ok:Jj= *_i32(a,uint32(l0)+36)
sx=sw
sy=Jj
goto gl
oh:aQ=b
iC=sn
ol:eA=iC+(j+iB)
Je=int32(*_u8(a,uint32(eA+2)))
*_i32(a,uint32(aQ))=Je
iD=4
Jf=int32(*_u8(a,uint32(eA+3)))
*_i32(a,uint32(aQ+iD))=Jf
Jg=int32(*_u8(a,uint32(eA+iD)))
*_i32(a,uint32(aQ+8))=Jg
Jh=int32(*_u8(a,uint32(eA+5)))
*_i32(a,uint32(aQ+12))=Jh
eB=iC+iD
if ao&252!=eB{aQ=aQ+16
iC=eB
goto ol
}
so=eB+iB+1
if sm==0{sw=so
goto ok
}
sp=so
sq=eB
goto oi
gi:sB=0
if ap!=1{goto om
}
iJ=cb
sF=sB
on:sG=2
Jp=int32(*_u8(a,uint32(iJ+j+1)))
sH=iJ+sG
Jq=int32(*_u8(a,uint32(j+sH)))
*_i32(a,uint32(b+sF<<(uint(sG)%32)))=base.I32_extend16_s(Jp<<8)|Jq
sI=sH
oo:Jr= *_i32(a,uint32(l0)+36)
sJ=sI
sK=Jr
goto gj
om:eC=b
sC=sB
eD=sz
op:eE=j+eD
sD=2
Jl=int32(*_u8(a,uint32(eE+sD)))
iG=8
Jm=int32(*_u8(a,uint32(eE+3)))
*_i32(a,uint32(eC))=base.I32_extend16_s(Jl<<(uint(iG)%32))|Jm
iH=4
Jn=int32(*_u8(a,uint32(eE+5)))
Jo=int32(*_u8(a,uint32(eE+iH)))
*_i32(a,uint32(eC+iH))=Jn|base.I32_extend16_s(Jo<<(uint(iG)%32))
iI=sC+sD
if ap&254!=iI{eC=eC+iG
sC=iI
eD=eD+iH
goto op
}
sE=eD+5
if ap&1==0{sI=sE
goto oo
}
iJ=sE
sF=iI
goto on
gf:Js=int32(*_u8(a,uint32(l0)+462))
if Js==0{goto a
}
goto c
gg:Jx= *_i32(a,uint32(l0)+436)
base.MemoryCopy(m,sO,Jx,sQ)
goto gh
gd:JA=int32(*_u8(a,uint32(l0)+462))
if JA!=0{goto c
}
sT=0
goto ge
gc:JE=int32(*_u8(a,uint32(l0)+462))
if JE==0{goto a
}
goto c
ga:JJ=int32(*_u8(a,uint32(l0)+462))
if JJ!=0{goto c
}
sW=0
goto gb
f7:sX=0
JO=int32(*_u8(a,uint32(l0)+462))
if JO==sX{s0=sX
goto f9
}
*_i32(a,uint32(l0)+16)=134
*_i32(a,uint32(b))=0
goto a
f8:JP= *_i32(a,uint32(l0)+100)
sY=JP+iN<<3
JQ= *_i32(a,uint32(sY))
JR= *_i32(a,uint32(sY)+4)
JS= *_i32(a,uint32(l0)+480)
JT=m.T0[JS].(func(*base.Module,int32,int32,int32)int32)(m,l0,JQ,JR)
a=m.M
JU=m.ExcPending
if JU!=0{goto b
}
*_i32(a,uint32(b))=JT
goto a
f6:J2=int32(*_u8(a,uint32(l0)+462))
if J2==0{goto a
}
goto c
aB: *_i32(a,uint32(b))=tc
goto a
oq:if d&1!=0{goto or
}
Kr=int32(*_u16(a,uint32(l0)+238))
if Kr!=0{goto os
}
ot:Kt= *_i32(a,uint32(l0)+44)
s6=3
s7=Kt+eF<<(uint(s6)%32)
Ku= *_i32(a,uint32(s7))
Kv= *_i32(a,uint32(l0)+72)
s8=Kv+eG<<(uint(s6)%32)
Kw= *_i32(a,uint32(s8))
Kx= *_i32(a,uint32(s7)+4)
Ky= *_i32(a,uint32(s8)+4)
Kz= *_i32(a,uint32(l0)+480)
KA=m.T0[Kz].(func(*base.Module,int32,int32,int32)int32)(m,l0,Ku-Kw,Kx-Ky)
a=m.M
KB=m.ExcPending
if KB!=0{goto b
}
*_i32(a,uint32(b))=KA
goto a
f4:eG=int32(*_u16(a,uint32(b)+4))
Kg=int32(*_u16(a,uint32(g)))
if uint32(eG)<uint32(Kg){goto oq
}
goto f5
or:Ki= *_i32(a,uint32(l0)+48)
s3=3
s4=Ki+eF<<(uint(s3)%32)
Kj= *_i32(a,uint32(s4))
Kk= *_i32(a,uint32(l0)+76)
s5=Kk+eG<<(uint(s3)%32)
Kl= *_i32(a,uint32(s5))
Km= *_i32(a,uint32(s4)+4)
Kn= *_i32(a,uint32(s5)+4)
Ko= *_i32(a,uint32(l0)+476)
Kp=m.T0[Ko].(func(*base.Module,int32,int32,int32)int32)(m,l0,Kj-Kl,Km-Kn)
a=m.M
Kq=m.ExcPending
if Kq!=0{goto b
}
*_i32(a,uint32(b))=Kp
goto a
ou:KC= *_i32(a,uint32(l0)+80)
s9=3
eH=KC+eG<<(uint(s9)%32)
KD= *_i32(a,uint32(l0)+52)
eI=KD+eF<<(uint(s9)%32)
ta= *_i32(a,uint32(l0)+188)
tb= *_i32(a,uint32(l0)+192)
if ta==tb{goto ov
}
KL= *_i32(a,uint32(eI))
KM= *_i32(a,uint32(eH))
z5=base.I64_extend_i32_s(KL-KM)*base.I64_extend_i32_s(ta)
z6=63
z7=32768
z8=16
KN= *_i32(a,uint32(eI)+4)
KO= *_i32(a,uint32(eH)+4)
z9=base.I64_extend_i32_s(KN-KO)*base.I64_extend_i32_s(tb)
KP= *_i32(a,uint32(l0)+480)
KQ=m.T0[KP].(func(*base.Module,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(int64(uint64(z5+z5>>(uint(z6)%64)+z7)>>(uint(z8)%64))),base.I32_wrap_i64(int64(uint64(z9+z9>>(uint(z6)%64)+z7)>>(uint(z8)%64))))
a=m.M
KR=m.ExcPending
if KR!=0{goto b
}
tc=KQ
goto aB
os:Ks=int32(*_u16(a,uint32(l0)+240))
if Ks!=0{goto ou
}
goto ot
ov:KE= *_i32(a,uint32(eI))
KF= *_i32(a,uint32(eH))
KG= *_i32(a,uint32(eI)+4)
KH= *_i32(a,uint32(eH)+4)
KI= *_i32(a,uint32(l0)+480)
KJ=m.T0[KI].(func(*base.Module,int32,int32,int32)int32)(m,l0,KE-KF,KG-KH)
a=m.M
KK=m.ExcPending
if KK!=0{goto b
}
RR=int64(*_i32(a,uint32(l0)+188))
z4=RR*base.I64_extend_i32_s(KJ)
RS=int64(uint64(z4+z4>>63+32768)>>16)
*_u32(a,uint32(b))=uint32(RS)
goto a
f3:KY= *_i32(a,uint32(l0)+496)
KZ=m.T0[KY].(func(*base.Module,int32)int32)(m,l0)
a=m.M
K0=m.ExcPending
if K0!=0{goto b
}
*_i32(a,uint32(b))=KZ
goto a
fZ:tg=aR+1
if eJ<=tg{goto e
}
Lq=int32(*_u8(a,uint32(j+tg)))
th=2-Lq*iS
*_i32(a,uint32(l0)+332)=th
iT=th
goto f0
bx:iW=aR+iT
*_i32(a,uint32(l0)+320)=iW
if iW<eJ{aR=iW
iR=iV
tf=base.B2i32(iV==1)
goto aA
}
goto e
ow:ti=iR-1
if ti==0{goto a
}
iV=ti
goto bx
f1:switch cc-88{case 0:case 1:goto ow
default:goto f2
}
iV=iR+1
goto bx
dM:aS=int32(*_u16(a,uint32(b)))
Lr=int32(*_u16(a,uint32(l0)+68))
if uint32(Lr)<=uint32(aS){goto by
}
tk= *_i32(a,uint32(b)+4)
tl=1
tm=tk+tl
Ls= *_i32(a,uint32(l0)+336)
if uint32(Ls+tl)<=uint32(tm){goto by
}
tn=int32(*_u16(a,uint32(l0)+232))
Lt=int32(*_u16(a,uint32(l0)+40))
if uint32(tn)<uint32(Lt){goto ox
}
by:Lu=int32(*_u8(a,uint32(l0)+462))
if Lu==0{goto bz
}
*_i32(a,uint32(l0)+16)=134
bz: *_u16(a,uint32(l0)+236)=uint16(aS)
Mi=int32(*_u16(a,uint32(l0)+232))
*_u16(a,uint32(l0)+234)=uint16(Mi)
Mj=int32(*_u8(a,uint32(l0)+328))
if Mj&16!=0{goto oy
}
oz:goto a
ox:if tm!=0{goto oA
}
eK=0
iX=tn
oB:to=0
iY= *_i32(a,uint32(l0)+292)
if eK<to{goto oC
}
tp=iY
oD:Lz= *_i32(a,uint32(l0)+288)
tq=eK-iY
tr=tq>>31
if tq^tr-tr<Lz{goto oE
}
aT=eK
oF:LA=int32(*_u16(a,uint32(l0)+240))
if LA==0{goto oG
}
tv=iX
oH:tw=3
tx=aS<<(uint(tw)%32)
LH= *_i32(a,uint32(l0)+72)
ty=tx+LH
LI= *_i32(a,uint32(ty))
LJ= *_i32(a,uint32(l0)+44)
tz=LJ+tv&65535<<(uint(tw)%32)
LK= *_i32(a,uint32(tz))
LL= *_i32(a,uint32(ty)+4)
LM= *_i32(a,uint32(tz)+4)
LN= *_i32(a,uint32(l0)+480)
eL=m.T0[LN].(func(*base.Module,int32,int32,int32)int32)(m,l0,LI-LK,LL-LM)
a=m.M
LO=m.ExcPending
if LO!=0{goto b
}
LP= *_i32(a,uint32(l0)+76)
tA=LP+tx
LQ= *_i32(a,uint32(tA))
LR= *_i32(a,uint32(l0)+48)
LS=int32(*_u16(a,uint32(l0)+232))
tB=LR+LS<<3
LT= *_i32(a,uint32(tB))
LU= *_i32(a,uint32(tA)+4)
LV= *_i32(a,uint32(tB)+4)
LW= *_i32(a,uint32(l0)+476)
LX=m.T0[LW].(func(*base.Module,int32,int32,int32)int32)(m,l0,LQ-LT,LU-LV)
a=m.M
LY=m.ExcPending
if LY!=0{goto b
}
tC=0
if eL^aT<tC{goto oI
}
tD=aT
oJ:LZ=int32(*_u8(a,uint32(l0)+300))
if LZ!=0{goto oK
}
aq=aT
oL:aU=int32(*_u8(a,uint32(l0)+328))
cd= *_i32(a,uint32(l0+aU&3<<2)+264)
if aU&4!=0{goto oM
}
if 0<=aq{goto oN
}
tS=aq-cd
cf=aU
F=tS&(tS>>31)
I:if cf&8==0{i1=F
goto bA
}
Me= *_i32(a,uint32(l0)+280)
Mf=int32(*_u8(a,uint32(l0)+513))
tT=0
i0=Me>>(uint(base.B2i32(Mf!=tT))%32)
if tT<=eL{goto oO
}
tV=0-i0
if F<tV{goto oP
}
tW=tV
oQ:i1=tW
bA:Mg= *_i32(a,uint32(l0)+488)
m.T0[Mg].(func(*base.Module,int32,int32,int32,int32))(m,l0,l0+68,aS,i1-LX)
a=m.M
Mh=m.ExcPending
if Mh!=0{goto b
}
goto bz
oA:Lv= *_i32(a,uint32(l0)+500)
Lw=m.T0[Lv].(func(*base.Module,int32,int32)int32)(m,l0,tk)
a=m.M
Lx=m.ExcPending
if Lx!=0{goto b
}
Ly=int32(*_u16(a,uint32(l0)+232))
eK=Lw
iX=Ly
goto oB
oC:tp=to-iY
goto oD
oE:aT=tp
goto oF
oG:ts=3
tt=aS<<(uint(ts)%32)
LB= *_i32(a,uint32(l0)+72)
iZ=tt+LB
LC= *_i32(a,uint32(l0)+44)
tu=LC+iX&65535<<(uint(ts)%32)
LD= *_i32(a,uint32(tu))
Aa=base.I64_extend_i32_s(aT)
RT=int64(*_i16(a,uint32(l0)+252))
Ab=Aa*RT
Ac=63
Ad= -8192
Ae=14
*_i32(a,uint32(iZ))=LD+base.I32_wrap_i64(int64(uint64(Ab+Ab>>(uint(Ac)%64)-Ad)>>(uint(Ae)%64)))
LE= *_i32(a,uint32(tu)+4)
RU=int64(*_i16(a,uint32(l0)+254))
Af=RU*Aa
*_i32(a,uint32(iZ)+4)=LE+base.I32_wrap_i64(int64(uint64(Af+Af>>(uint(Ac)%64)-Ad)>>(uint(Ae)%64)))
LF= *_i32(a,uint32(l0)+76)
RV= *_i64(a,uint32(iZ))
*_i64(a,uint32(LF+tt))=RV
LG=int32(*_u16(a,uint32(l0)+232))
tv=LG
goto oH
oI:tD=tC-aT
goto oJ
oK:aq=tD
goto oL
oM:L0=int32(*_u16(a,uint32(l0)+238))
L2=int32(*_u16(a,uint32(l0)+240))
if L0!=L2{goto oR
}
tE=aq-eL
tF=tE>>31
tG= *_i32(a,uint32(l0)+284)
tH=int32(*_u8(a,uint32(l0)+513))
if tH!=0{goto oS
}
tI=tG
oT:if tI<tE^tF-tF{goto oU
}
tJ=aq
oV:ce=tJ
tK=tH
oW:if tK&255!=0{goto oX
}
Ma= *_i32(a,uint32(l0)+464)
Mb=m.T0[Ma].(func(*base.Module,int32,int32,int32)int32)(m,l0,ce,cd)
a=m.M
Mc=m.ExcPending
if Mc!=0{goto b
}
Md=int32(*_u8(a,uint32(l0)+328))
cf=Md
F=Mb
goto I
oR:L3=int32(*_u8(a,uint32(l0)+513))
ce=aq
tK=L3
goto oW
oS:tI=tG>>4
goto oT
oU:tJ=eL
goto oV
oX:if!(0<=ce){tO=ce-cd
cf=aU
F=tO&(tO>>31)
goto I
}
tL=ce+cd
tM=0
if tM<tL{goto oY
}
tN=tM
oZ:cf=aU
F=tN
goto I
oY:tN=tL
goto oZ
oN:tP=aq+cd
tQ=0
if tQ<tP{goto o0
}
tR=tQ
o1:cf=aU
F=tR
goto I
o0:tR=tP
goto o1
oO:if i0<F{goto o2
}
tU=i0
o3:i1=tU
goto bA
o2:tU=F
goto o3
oP:tW=F
goto oQ
oy: *_u16(a,uint32(l0)+232)=uint16(aS)
goto oz
dN:ar=int32(*_u16(a,uint32(b)))
Mk=int32(*_u16(a,uint32(l0)+68))
if uint32(ar)<uint32(Mk){goto o4
}
o5:Mm=int32(*_u8(a,uint32(l0)+462))
if Mm==0{goto bB
}
*_i32(a,uint32(l0)+16)=134
bB: *_u16(a,uint32(l0)+236)=uint16(ar)
M7=int32(*_u16(a,uint32(l0)+232))
*_u16(a,uint32(l0)+234)=uint16(M7)
M8=int32(*_u8(a,uint32(l0)+328))
if M8&16!=0{goto o6
}
o7:goto a
o8:Mn=int32(*_u16(a,uint32(l0)+238))
if Mn!=0{goto o9
}
pa:Mp= *_i32(a,uint32(l0)+72)
tX=3
tY=Mp+ar<<(uint(tX)%32)
Mq= *_i32(a,uint32(tY))
Mr= *_i32(a,uint32(l0)+44)
tZ=Mr+i2<<(uint(tX)%32)
Ms= *_i32(a,uint32(tZ))
Mt= *_i32(a,uint32(tY)+4)
Mu= *_i32(a,uint32(tZ)+4)
Mv= *_i32(a,uint32(l0)+480)
Mw=m.T0[Mv].(func(*base.Module,int32,int32,int32)int32)(m,l0,Mq-Ms,Mt-Mu)
a=m.M
Mx=m.ExcPending
if Mx!=0{goto b
}
U=Mw
bC:i3= *_i32(a,uint32(l0)+288)
if i3<=0{q=U
goto ae
}
eO= *_i32(a,uint32(l0)+292)
if eO+i3<=U{q=U
goto ae
}
if U<=eO-i3{q=U
goto ae
}
t3=0
if U<t3{goto pb
}
t4=eO
pc:q=t4
ae:aV=int32(*_u8(a,uint32(l0)+328))
cg= *_i32(a,uint32(l0+aV&3<<2)+264)
if aV&4!=0{goto pd
}
if 0<=q{goto pe
}
uc=q-cg
ch=aV
G=uc&(uc>>31)
J:if ch&8==0{i5=G
goto bD
}
MT= *_i32(a,uint32(l0)+280)
MU=int32(*_u8(a,uint32(l0)+513))
ud=0
i4=MT>>(uint(base.B2i32(MU!=ud))%32)
if ud<=q{goto pf
}
uf=0-i4
if G<uf{goto pg
}
ug=uf
ph:i5=ug
bD:MV= *_i32(a,uint32(l0)+76)
uh=3
ui=MV+ar<<(uint(uh)%32)
MW= *_i32(a,uint32(ui))
MX= *_i32(a,uint32(l0)+48)
MY=int32(*_u16(a,uint32(l0)+232))
uj=MX+MY<<(uint(uh)%32)
MZ= *_i32(a,uint32(uj))
M0= *_i32(a,uint32(ui)+4)
M1= *_i32(a,uint32(uj)+4)
M2= *_i32(a,uint32(l0)+476)
M3=m.T0[M2].(func(*base.Module,int32,int32,int32)int32)(m,l0,MW-MZ,M0-M1)
a=m.M
M4=m.ExcPending
if M4!=0{goto b
}
M5= *_i32(a,uint32(l0)+488)
m.T0[M5].(func(*base.Module,int32,int32,int32,int32))(m,l0,l0+68,ar,i5-M3)
a=m.M
M6=m.ExcPending
if M6!=0{goto b
}
goto bB
o4:i2=int32(*_u16(a,uint32(l0)+232))
Ml=int32(*_u16(a,uint32(l0)+40))
if uint32(i2)<uint32(Ml){goto o8
}
goto o5
pi:My= *_i32(a,uint32(l0)+52)
t0=3
eM=My+i2<<(uint(t0)%32)
Mz= *_i32(a,uint32(l0)+80)
eN=Mz+ar<<(uint(t0)%32)
t1= *_i32(a,uint32(l0)+188)
t2= *_i32(a,uint32(l0)+192)
if t1==t2{goto pj
}
MH= *_i32(a,uint32(eN))
MI= *_i32(a,uint32(eM))
Ah=base.I64_extend_i32_s(MH-MI)*base.I64_extend_i32_s(t1)
Ai=63
Aj=32768
Ak=16
MJ= *_i32(a,uint32(eN)+4)
MK= *_i32(a,uint32(eM)+4)
Al=base.I64_extend_i32_s(MJ-MK)*base.I64_extend_i32_s(t2)
ML= *_i32(a,uint32(l0)+480)
MM=m.T0[ML].(func(*base.Module,int32,int32,int32)int32)(m,l0,base.I32_wrap_i64(int64(uint64(Ah+Ah>>(uint(Ai)%64)+Aj)>>(uint(Ak)%64))),base.I32_wrap_i64(int64(uint64(Al+Al>>(uint(Ai)%64)+Aj)>>(uint(Ak)%64))))
a=m.M
MN=m.ExcPending
if MN!=0{goto b
}
U=MM
goto bC
o9:Mo=int32(*_u16(a,uint32(l0)+240))
if Mo!=0{goto pi
}
goto pa
pj:MA= *_i32(a,uint32(eN))
MB= *_i32(a,uint32(eM))
MC= *_i32(a,uint32(eN)+4)
MD= *_i32(a,uint32(eM)+4)
ME= *_i32(a,uint32(l0)+480)
MF=m.T0[ME].(func(*base.Module,int32,int32,int32)int32)(m,l0,MA-MB,MC-MD)
a=m.M
MG=m.ExcPending
if MG!=0{goto b
}
RW=int64(*_i32(a,uint32(l0)+188))
Ag=RW*base.I64_extend_i32_s(MF)
U=base.I32_wrap_i64(int64(uint64(Ag+Ag>>63+32768)>>16))
goto bC
pb:t4=t3-eO
goto pc
pd:MO=int32(*_u8(a,uint32(l0)+513))
if MO!=0{goto pk
}
MP= *_i32(a,uint32(l0)+464)
MQ=m.T0[MP].(func(*base.Module,int32,int32,int32)int32)(m,l0,q,cg)
a=m.M
MR=m.ExcPending
if MR!=0{goto b
}
MS=int32(*_u8(a,uint32(l0)+328))
ch=MS
G=MQ
goto J
pk:if!(0<=q){t8=q-cg
ch=aV
G=t8&(t8>>31)
goto J
}
t5=cg+q
t6=0
if t6<t5{goto pl
}
t7=t6
pm:ch=aV
G=t7
goto J
pl:t7=t5
goto pm
pe:t9=cg+q
ua=0
if ua<t9{goto pn
}
ub=ua
po:ch=aV
G=ub
goto J
pn:ub=t9
goto po
pf:if i4<G{goto pp
}
ue=i4
pq:i5=ue
goto bD
pp:ue=G
goto pq
pg:ug=G
goto ph
o6: *_u16(a,uint32(l0)+232)=uint16(ar)
goto o7
dO:uk=0
M9= *_i32(a,uint32(l0)+324)
eP= *_i32(a,uint32(l0)+320)
i6=int32(*_u8(a,uint32(l0)+328))
eQ=i6-183
if M9<=eP+eQ<<1{goto pr
}
Na= *_i32(a,uint32(l0)+24)
Nb= *_i32(a,uint32(l0)+20)
if uint32(eQ)<uint32(Na-Nb+1){goto ps
}
*_i32(a,uint32(l0)+16)=130
goto a
pr: *_i32(a,uint32(l0)+16)=131
goto a
ps:if uint32(i6)<184{je=eP
goto bE
}
i7= *_i32(a,uint32(l0)+316)
if i6!=184{goto pt
}
un=uk
jd=eP
pu:uo=2
up=jd+uo
Ng=int32(*_u8(a,uint32(i7+up)))
Nh=int32(*_u8(a,uint32(i7+jd+1)))
*_i32(a,uint32(b+un<<(uint(uo)%32)))=Ng|base.I32_extend16_s(Nh<<8)
je=up
bE: *_i32(a,uint32(l0)+320)=je
goto a
pt:eR=b
ul=uk
i8=eP
pv:eS=i7+i8
Nc=int32(*_u8(a,uint32(eS+1)))
i9=8
um=2
Nd=int32(*_u8(a,uint32(eS+um)))
*_i32(a,uint32(eR))=base.I32_extend16_s(Nc<<(uint(i9)%32))|Nd
ja=4
Ne=int32(*_u8(a,uint32(eS+ja)))
Nf=int32(*_u8(a,uint32(eS+3)))
*_i32(a,uint32(eR+ja))=Ne|base.I32_extend16_s(Nf<<(uint(i9)%32))
jb=i8+ja
jc=ul+um
if eQ&-2!=jc{eR=eR+i9
ul=jc
i8=jb
goto pv
}
if eQ&1==0{je=jb
goto bE
}
un=jc
jd=jb
goto pu
dP:uq=0
Ni= *_i32(a,uint32(l0)+324)
jf=int32(*_u8(a,uint32(l0)+328))
eT=jf-175
ci= *_i32(a,uint32(l0)+320)
if Ni<=eT+ci{goto pw
}
Nj= *_i32(a,uint32(l0)+24)
Nk= *_i32(a,uint32(l0)+20)
if uint32(eT)<uint32(Nj-Nk+1){goto px
}
*_i32(a,uint32(l0)+16)=130
goto a
pw: *_i32(a,uint32(l0)+16)=131
goto a
px:if uint32(jf)<176{jk=ci
goto bF
}
ur=3
us=eT&ur
ut= *_i32(a,uint32(l0)+316)
if uint32(ur)<=uint32((jf+80)&255){goto py
}
uv=ci
uw=uq
pz:ji=uv
jj=b+uw<<2
ux=us
pA:Np=int32(*_u8(a,uint32(ji+(ut+1))))
*_i32(a,uint32(jj))=Np
uy=1
uz=ji+uy
uA=ux-uy
if uA!=0{ji=uz
jj=jj+4
ux=uA
goto pA
}
jk=uz
bF: *_i32(a,uint32(l0)+320)=jk
goto a
py:aW=b
jg=uq
pB:eU=jg+(ci+ut)
Nl=int32(*_u8(a,uint32(eU+1)))
*_i32(a,uint32(aW))=Nl
jh=4
Nm=int32(*_u8(a,uint32(eU+2)))
*_i32(a,uint32(aW+jh))=Nm
Nn=int32(*_u8(a,uint32(eU+3)))
*_i32(a,uint32(aW+8))=Nn
No=int32(*_u8(a,uint32(eU+jh)))
*_i32(a,uint32(aW+12))=No
eV=jg+jh
if eT&-4!=eV{aW=aW+16
jg=eV
goto pB
}
uu=ci+eV
if us==0{jk=uu
goto bF
}
uv=uu
uw=eV
goto pz
pC:V=jl
W=16
goto g
ai:uI=as+20
if uint32(uI)<uint32(jm+uC*20){as=uI
goto dQ
}
goto pC
dR:V=130
W=eW
goto g
dS:V=132
W=eW
goto g
dT:V=138
W=eW
goto g
dU:V=131
W=eW
goto g
fS: *_i32(a,uint32(b))=17
goto a
pD:X=jq
Y=16
goto i
ay:uQ=at+20
if uint32(uQ)<uint32(jr+uK*20){at=uQ
goto fT
}
goto pD
fU:X=130
Y=eY
goto i
fV:X=132
Y=eY
goto i
fW:X=138
Y=eY
goto i
fX:X=131
Y=eY
goto i
fM:Z= *_i32(a,uint32(jv))
NH= *_i32(a,uint32(l0)+20)
if uint32(cN-NH+1)<=uint32(Z){goto A
}
jw= *_i32(a,uint32(jv)+8)
if jw!=0{goto pE
}
if Z==0{goto y
}
u2=Z<<2
if u2==0{goto y
}
base.MemoryFill(m,b,int32(0),u2)
y:NN= *_i32(a,uint32(l0)+36)
*_i32(a,uint32(l0)+36)=NN+Z
goto a
pE:if Z==0{goto y
}
uR=Z&3
uS=0
if 4<=uint32(Z){goto pF
}
uW=uS
pG:uX=2
uY=uW<<(uint(uX)%32)
jz=v+(uY+k<<(uint(uX)%32))
jA=uY+jw
uZ=uR
pH:NM= *_i32(a,uint32(jA))
*_i32(a,uint32(jz))=NM>>2
u0=4
u1=uZ-1
if u1!=0{jz=jz+u0
jA=jA+u0
uZ=u1
goto pH
}
goto y
pF:e0=0
uT=uS
pI:e1=e0+b
e2=e0+jw
NI= *_i32(a,uint32(e2))
e3=2
*_i32(a,uint32(e1))=NI>>(uint(e3)%32)
jx=4
NJ= *_i32(a,uint32(e2+jx))
*_i32(a,uint32(e1+jx))=NJ>>(uint(e3)%32)
uU=8
NK= *_i32(a,uint32(e2+uU))
*_i32(a,uint32(e1+uU))=NK>>(uint(e3)%32)
uV=12
NL= *_i32(a,uint32(e2+uV))
*_i32(a,uint32(e1+uV))=NL>>(uint(e3)%32)
jy=uT+jx
if Z&-4!=jy{e0=e0+16
uT=jy
goto pI
}
if uR==0{goto y
}
uW=jy
goto pG
pJ:aa=jB
ab=16
goto h
ax:va=au+20
if uint32(va)<uint32(jC+u4*20){au=va
goto fN
}
goto pJ
fO:aa=130
ab=e4
goto h
fP:aa=132
ab=e4
goto h
fQ:aa=138
ab=e4
goto h
fR:aa=131
ab=e4
goto h
S:aX=16
aY=128
goto n
aw:vh=av+20
if uint32(vh)<uint32(jG+vb*20){av=vh
goto fH
}
goto S
fI:aX=cj
aY=130
goto n
fJ:aX=cj
aY=132
goto n
fK:aX=cj
aY=138
goto n
fL:aX=cj
aY=131
goto n
fG:N1=int32(*_u8(a,uint32(l0)+462))
if N1==0{goto a
}
goto c
av:vk= *_i32(a,uint32(l0)+308)
if vk==2{goto pK
}
if jK!=3{goto bG
}
if vk!=3{goto bG
}
vl= *_i32(a,uint32(l0))
N5= *_i32(a,uint32(vl)+96)
N6= *_i32(a,uint32(N5)+56)
if N6!=40{goto a
}
vm=4
vn=e7&vm
*_i32(a,uint32(l0)+516)=vn^vm
ck=0
if vn==ck{cl=ck
goto K
}
N7=int32(*_u16(a,uint32(l0)+250))
if N7!=0{cl=ck
goto K
}
N8=int32(*_u16(a,uint32(l0)+254))
if N8!=0{cl=ck
goto K
}
N9= *_i32(a,uint32(l0)+520)
if N9==2{cl=ck
goto K
}
Oa=int32(*_u8(a,uint32(vl)+9))
cl=base.B2i32(Oa&32==0)
K: *_u8(a,uint32(l0)+513)=uint8(cl)
goto a
pK:N3=int32(*_u8(a,uint32(l0)+301))
N4=N3&int32(int64(vj)^int64(int32(-1)))|e7
*_u8(a,uint32(l0)+301)=uint8(N4)
goto a
bG:Ob=int32(*_u8(a,uint32(l0)+462))
if Ob==0{goto a
}
goto c
au:vD=141
*_i32(a,uint32(l0)+16)=vD
e=vD
goto d
fw:vs=0
goto fz
fA: *_i32(a,uint32(l0)+388)=vw&255
goto fB
fF: *_i32(a,uint32(aZ)+8)=a0
goto a
fD:vA=a0+1
if vx<=vA{goto e
}
Ol=int32(*_u8(a,uint32(j+vA)))
vB=2-Ol*jO
*_i32(a,uint32(l0)+332)=vB
vC=vB
goto fE
fe:Om= *_i32(a,uint32(l0))
On= *_i32(a,uint32(Om)+96)
Oo= *_i32(a,uint32(On)+56)
fb=Oo
goto ff
fg:Op=int32(*_u8(a,uint32(l0)+230))
if Op!=0{goto pL
}
vE=fb
pM:fc=vE
goto fh
pL:vE=fb|256
goto pM
fi:Oq=int32(*_u8(a,uint32(l0)+231))
if Oq!=0{goto pN
}
vF=fc
pO:fd=vF
goto fj
pN:vF=fc|512
goto pO
fk:Or= *_i32(a,uint32(l0))
Os= *_i32(a,uint32(Or)+784)
if Os!=0{goto pP
}
vG=fd
pQ:fe=vG
goto fl
pP:vG=fd|1024
goto pQ
fm:Ot=int32(*_u8(a,uint32(l0)+512))
if Ot!=0{goto pR
}
vH=fe
pS:ff=vH
goto fn
pR:vH=fe|4096
goto pS
fo:vJ=jQ
goto fp
fq:vK=vJ
goto fr
fs:Ow=int32(*_u16(a,uint32(cn)+294))
vL=0
vM=int32(*_u16(a,uint32(l0)+186))
jS=base.B2i32(Ow!=vL)&base.B2i32(uint32(vM)<21)
Ox=int32(*_u16(a,uint32(cn)+612))
if Ox==vL{fh=jS
goto af
}
vN=int32(*_u16(a,uint32(cn)+614))
if vN==0{fh=jS
goto af
}
Oy= *_i32(a,uint32(cn)+616)
fg=Oy
vO=vN
pT:Oz=int32(*_u16(a,uint32(fg)))
if uint32(Oz)<uint32(vM&65535){goto pU
}
OA=int32(*_u8(a,uint32(fg+2)))
fh=base.B2i32(OA&8==0)
af:if fh!=0{goto pV
}
vQ=jR|262144
pW:fi=vQ
goto ft
pU:vP=vO-1
if vP!=0{fg=fg+4
vO=vP
goto pT
}
fh=jS
goto af
pV:vQ=jR
goto pW
fu:vR=fi
goto fv
pX:vU=3
vV=vS<<(uint(vU)%32)
OE= *_i32(a,uint32(l0)+72)
vW=vV+OE
vX= *_i32(a,uint32(vW)+4)
vY=vT<<(uint(vU)%32)
OF= *_i32(a,uint32(l0)+100)
vZ=vY+OF
v0= *_i32(a,uint32(vZ)+4)
v1=vX-v0
v2= *_i32(a,uint32(vW))
v3= *_i32(a,uint32(vZ))
v4=base.B2i32(v2==v3)&base.B2i32(vX==v0)
if v4!=0{goto pY
}
jT=v2-v3
pZ:jU=base.B2i32(d&1==0)|v4
if jU!=0{goto p0
}
I=jT
p1:if jU!=0{goto p2
}
ac=0-v1
p3:if I|ac!=0{goto p4
}
p5:OM= *_i32(a,uint32(l0)+76)
wl=OM+vV
wm= *_i32(a,uint32(wl)+4)
ON= *_i32(a,uint32(l0)+104)
wn=ON+vY
wo= *_i32(a,uint32(wn)+4)
wp=wm-wo
wq= *_i32(a,uint32(wl))
wr= *_i32(a,uint32(wn))
ws=base.B2i32(wq==wr)&base.B2i32(wm==wo)
if ws!=0{goto p6
}
jX=wq-wr
p7:wt=jU|ws
if wt!=0{goto p8
}
J=jX
p9:if wt!=0{goto qa
}
ad=0-wp
qb:if J|ad!=0{goto qc
}
qd:fu=int32(*_i16(a,uint32(l0)+252))
wK=int32(*_i16(a,uint32(l0)+248))
cA=int32(*_i16(a,uint32(l0)+254))
j0=int32(*_i16(a,uint32(l0)+250))
fv=(fu*wK+cA*j0- -8192)>>14
if fv<=16381{goto qe
}
wM=2
*_i32(a,uint32(l0)+472)=cA<<(uint(wM)%32)
*_i32(a,uint32(l0)+468)=fu<<(uint(wM)%32)
if fu==16384{goto qf
}
if cA!=16384{goto bH
}
j1=19685
j2=19684
bI: *_i32(a,uint32(l0)+492)=j2
*_i32(a,uint32(l0)+488)=j1
if wK==16384{goto qg
}
if j0==16384{goto qh
}
*_i32(a,uint32(l0)+476)=19690
bJ:OW=int32(*_u16(a,uint32(l0)+244))
if OW==16384{goto qi
}
OX=int32(*_u16(a,uint32(l0)+246))
if OX==16384{goto qj
}
*_i32(a,uint32(l0)+480)=19691
bK:if cA|j0!=0{a1=0
goto z
}
OY= *_i32(a,uint32(l0)+516)
if OY!=0{a1=0
goto z
}
wP= *_i32(a,uint32(l0))
OZ= *_i32(a,uint32(wP)+96)
O0= *_i32(a,uint32(OZ)+56)
if O0!=40{a1=0
goto z
}
O1= *_i32(a,uint32(l0)+308)
if O1!=3{a1=0
goto z
}
O2= *_i32(a,uint32(l0)+520)
if O2==2{a1=0
goto z
}
O3=int32(*_u8(a,uint32(wP)+9))
a1=base.B2i32(O3&32==0)
z: *_i32(a,uint32(l0)+220)=0
*_u8(a,uint32(l0)+513)=uint8(a1)
goto a
fc:vT=int32(*_u16(a,uint32(b)+4))
OC=int32(*_u16(a,uint32(f)))
if uint32(vT)<uint32(OC){goto pX
}
goto fd
pY:jT=16384
goto pZ
p0:I=v1
goto p1
p2:ac=jT
goto p3
p4: *_i32(a,uint32(c)+4)=I
*_i32(a,uint32(c))=ac
v5=I>>31
co=I^v5-v5
if ac==0{goto qk
}
v7=ac>>31
cp=ac^v7-v7
if I==0{goto ql
}
v9=1
if uint32(co)<uint32(cp){goto qm
}
fk=co+int32(uint32(cp)>>(uint(v9)%32))
qn:wa=base.I32_clz(fk)
if uint32(fk)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(wa)%32))){goto qo
}
wb= -16
qp:cq=wb+wa
if 0<cq{goto qq
}
jV=0-cq
fn=int32(uint32(cp)>>(uint(jV)%32))
fo=int32(uint32(co)>>(uint(jV)%32))
we=int32(uint32(fk)>>(uint(jV)%32))
qr:cr=65536-we
qs:jW=16
cs=cr*fn>>(uint(jW)%32)+fn
ct=cr*fo>>(uint(jW)%32)+fo
OG=base.I32_div_s(cs*cs+ct*ct,int32(-512))
wf=(cr>>8+256)*OG
if 65535<wf{cr=int32(uint32(wf)>>(uint(jW)%32))+cr
goto qs
}
wg=0
if I<wg{goto qt
}
wh=ct
qu: *_i32(a,uint32(c)+4)=wh
wi=0
if ac<wi{goto qv
}
wj=cs
qw: *_i32(a,uint32(c))=wj
OH=base.I32_div_s(fn*cs+fo*ct,int32(65536))
if!(0<cq){}
ag:OI= *_i32(a,uint32(c))
wk=4
OJ=base.I32_div_s(OI,wk)
*_u16(a,uint32(l0)+244)=uint16(OJ)
OK= *_i32(a,uint32(c)+4)
OL=base.I32_div_s(OK,wk)
*_u16(a,uint32(l0)+246)=uint16(OL)
goto p5
qk:if I==0{goto ag
}
if I<0{goto qx
}
v6=65536
qy: *_i32(a,uint32(c)+4)=v6
goto ag
qx:v6= -65536
goto qy
ql:if ac<0{goto qz
}
v8=65536
qA: *_i32(a,uint32(c))=v8
goto ag
qz:v8= -65536
goto qA
qm:fk=int32(uint32(co)>>(uint(v9)%32))+cp
goto qn
qo:wb= -15
goto qp
qq:fl=cp<<(uint(cq)%32)
fm=co<<(uint(cq)%32)
wc=1
if uint32(fm)<uint32(fl){goto qB
}
wd=int32(int64(int32(uint32(fl)>>(uint(wc)%32)))+int64(fm))
qC:fn=fl
fo=fm
we=wd
goto qr
qB:wd=int32(int64(fl)+int64(int32(uint32(fm)>>(uint(wc)%32))))
goto qC
qt:wh=wg-ct
goto qu
qv:wj=wi-cs
goto qw
p6:jX=16384
goto p7
p8:J=wp
goto p9
qa:ad=jX
goto qb
qc: *_i32(a,uint32(c)+4)=J
*_i32(a,uint32(c))=ad
wu=J>>31
cu=J^wu-wu
if ad==0{goto qD
}
ww=ad>>31
cv=ad^ww-ww
if J==0{goto qE
}
wy=1
if uint32(cu)<uint32(cv){goto qF
}
fp=cu+int32(uint32(cv)>>(uint(wy)%32))
qG:wz=base.I32_clz(fp)
if uint32(fp)<uint32(int32(base.Ui32(int32(-1431655766))>>(uint(wz)%32))){goto qH
}
wA= -16
qI:cw=wA+wz
if 0<cw{goto qJ
}
jY=0-cw
fs=int32(uint32(cv)>>(uint(jY)%32))
ft=int32(uint32(cu)>>(uint(jY)%32))
wD=int32(uint32(fp)>>(uint(jY)%32))
qK:cx=65536-wD
qL:jZ=16
cy=cx*fs>>(uint(jZ)%32)+fs
cz=cx*ft>>(uint(jZ)%32)+ft
OO=base.I32_div_s(cy*cy+cz*cz,int32(-512))
wE=(cx>>8+256)*OO
if 65535<wE{cx=int32(uint32(wE)>>(uint(jZ)%32))+cx
goto qL
}
wF=0
if J<wF{goto qM
}
wG=cz
qN: *_i32(a,uint32(c)+4)=wG
wH=0
if ad<wH{goto qO
}
wI=cy
qP: *_i32(a,uint32(c))=wI
OP=base.I32_div_s(fs*cy+ft*cz,int32(65536))
if!(0<cw){}
ah:OQ= *_i32(a,uint32(c))
wJ=4
OR=base.I32_div_s(OQ,wJ)
*_u16(a,uint32(l0)+248)=uint16(OR)
OS= *_i32(a,uint32(c)+4)
OT=base.I32_div_s(OS,wJ)
*_u16(a,uint32(l0)+250)=uint16(OT)
goto qd
qD:if J==0{goto ah
}
if J<0{goto qQ
}
wv=65536
qR: *_i32(a,uint32(c)+4)=wv
goto ah
qQ:wv= -65536
goto qR
qE:if ad<0{goto qS
}
wx=65536
qT: *_i32(a,uint32(c))=wx
goto ah
qS:wx= -65536
goto qT
qF:fp=int32(uint32(cu)>>(uint(wy)%32))+cv
goto qG
qH:wA= -15
goto qI
qJ:fq=cv<<(uint(cw)%32)
fr=cu<<(uint(cw)%32)
wB=1
if uint32(fr)<uint32(fq){goto qU
}
wC=int32(int64(int32(uint32(fq)>>(uint(wB)%32)))+int64(fr))
qV:fs=fq
ft=fr
wD=wC
goto qK
qU:wC=int32(int64(fq)+int64(int32(uint32(fr)>>(uint(wB)%32))))
goto qV
qM:wG=wF-cz
goto qN
qO:wI=wH-cy
goto qP
bH:j1=19687
j2=19686
goto bI
bL: *_i32(a,uint32(l0)+472)=wO
goto bH
qW:wN=16
OU=base.I32_div_s(fu<<(uint(wN)%32),fv)
*_i32(a,uint32(l0)+468)=OU
OV=base.I32_div_s(cA<<(uint(wN)%32),fv)
wO=OV
goto bL
qe:if 10920<uint32(fv+5460){goto qW
}
wL=0
*_i32(a,uint32(l0)+468)=wL
wO=wL
goto bL
qf:j1=19683
j2=19682
goto bI
qg: *_i32(a,uint32(l0)+476)=19688
goto bJ
qh: *_i32(a,uint32(l0)+476)=19689
goto bJ
qi: *_i32(a,uint32(l0)+480)=19688
goto bK
qj: *_i32(a,uint32(l0)+480)=19689
goto bK
e9:O4=1
*_u8(a,uint32(l0)+302)=uint8(O4)
goto a
fa:if aw&256==0{goto bM
}
O5=int32(*_u16(a,uint32(l0)+228))
if uint32(fw)<uint32(O5){goto bM
}
O6=1
*_u8(a,uint32(l0)+302)=uint8(O6)
bM:if aw&512==0{goto bN
}
O7=int32(*_u8(a,uint32(l0)+230))
if O7==0{goto bN
}
O8=1
*_u8(a,uint32(l0)+302)=uint8(O8)
bN:if aw&1024==0{goto bO
}
O9=int32(*_u8(a,uint32(l0)+231))
if O9==0{goto bO
}
Pa=1
*_u8(a,uint32(l0)+302)=uint8(Pa)
bO:if aw&2048==0{goto bP
}
Pb=int32(*_u16(a,uint32(l0)+228))
if uint32(Pb)<=uint32(fw){goto bP
}
Pc=0
*_u8(a,uint32(l0)+302)=uint8(Pc)
bP:if aw&4096==0{goto bQ
}
Pd=int32(*_u8(a,uint32(l0)+230))
if Pd==0{goto bQ
}
Pe=0
*_u8(a,uint32(l0)+302)=uint8(Pe)
bQ:if aw&8192==0{goto a
}
Pf=int32(*_u8(a,uint32(l0)+231))
if Pf==0{goto a
}
goto fb
Q:a2=16
a3=128
goto m
as:wX=ax+20
if uint32(wX)<uint32(j3+wR*20){ax=wX
goto e4
}
goto Q
e5:a2=cB
a3=130
goto m
e6:a2=cB
a3=132
goto m
e7:a2=cB
a3=138
goto m
e8:a2=cB
a3=131
goto m
ar:PD=int32(*_u8(a,uint32(l0)+462))
if PD==0{goto a
}
goto c
e1:w0=fy
w1=cC
w2=wZ
qX:Po= *_i32(a,uint32(l0)+140)
w3=Po+w1
Pp=int32(*_u8(a,uint32(w3)))
Pq=Pp&254
*_u8(a,uint32(w3))=uint8(Pq)
w4=1
j9=w0+w4
w5=j9&65535
w6=w2-w4
if w6!=0{w0=j9
w1=w5
w2=w6
goto qX
}
w7=j9
w8=w5
goto e2
aq:PU=int32(*_u8(a,uint32(l0)+462))
if PU==0{goto a
}
goto c
eY:xi=fA
xj=cF
xk=xh
qY:PF= *_i32(a,uint32(l0)+140)
xl=PF+xj
PG=int32(*_u8(a,uint32(xl)))
kc=1
PH=PG|kc
*_u8(a,uint32(xl))=uint8(PH)
kd=xi+kc
xm=kd&65535
xn=xk-kc
if xn!=0{xi=kd
xj=xm
xk=xn
goto qY
}
xo=kd
xp=xm
goto eZ
eU:PV=int32(*_u8(a,uint32(l0)+462))
if PV==0{goto C
}
*_i32(a,uint32(l0)+16)=129
goto C
eW:PY=int32(*_u8(a,uint32(l0)+462))
if PY!=0{goto c
}
goto eX
P:a4=16
a5=128
goto l
ap:xH=ay+20
if uint32(xH)<uint32(kf+xB*20){ay=xH
goto eP
}
goto P
eQ:a4=cJ
a5=130
goto l
eR:a4=cJ
a5=132
goto l
eS:a4=cJ
a5=138
goto l
eT:a4=cJ
a5=131
goto l
eN:Qa= *_i32(a,uint32(r))
xK=4
Qb= *_i32(a,uint32(Qa+xJ<<(uint(xK)%32)-xK))
Qc= *_i32(a,uint32(Qb)+8)
if Qc<kk{cK=kj
goto O
}
goto eO
eL:Qi= *_i32(a,uint32(r))
xP=4
Qj= *_i32(a,uint32(Qi+xO<<(uint(xP)%32)-xP))
Qk= *_i32(a,uint32(Qj)+8)
if Qk<km{cL=kl
goto N
}
goto eM
eI:fD=int32(uint32(a6*3)>>2)
goto M
eH:fD=int32(uint32(a6)>>1)
goto M
eG:fD=int32(uint32(a6)>>2)
goto M
eJ:Qo=base.I32_div_s((xT-4)*a6,int32(8))
xU=Qo
goto eK
eD:fE=int32(uint32(a7*3)>>2)
goto L
eC:fE=int32(uint32(a7)>>1)
goto L
eB:fE=int32(uint32(a7)>>2)
goto L
eE:xY=(xX-4)*a7>>3
goto eF
et:Qp=int32(*_u8(a,uint32(l0)+462))
if Qp!=0{goto qZ
}
q0:fF=x0
goto eu
qZ: *_i32(a,uint32(l0)+16)=129
goto q0
ew:fG=kr-32
goto an
ev:fG=kr-16
goto an
ey:Qx=int32(*_u8(a,uint32(l0)+462))
if Qx!=0{goto c
}
goto ao
ez:x5= -7
goto eA
eq:QB=int32(*_u8(a,uint32(l0)+462))
if QB==0{goto a
}
goto c
er:QH= *_i32(a,uint32(l0)+340)
base.MemoryCopy(m,ya,QH,yc)
goto es
ep:yf=ye+kt
yg=0
if yg<yf{goto q1
}
yh=yg
q2: *_i32(a,uint32(b))=yh
goto a
q1:yh=yf
goto q2
eo:yj= *_i32(a,uint32(fM+d&3<<2))
ku= *_i32(a,uint32(b))
if!(0<=ku){yn=ku-yj
*_i32(a,uint32(b))=yn&(yn>>31)
goto a
}
yk=yj+ku
yl=0
if yl<yk{goto q3
}
ym=yl
q4: *_i32(a,uint32(b))=ym
goto a
q3:ym=yk
goto q4
ee:kx=2147483647
goto ej
ef:Ao=0-An
goto eg
eh:Aq=0-Ap
goto ei
ek:yr=yp-yq
goto el
em:ys=0-kx
goto en
d3:yt=133
*_i32(a,uint32(l0)+16)=yt
e=yt
goto d
d4:kH=0-Ar
goto d5
d6:kz=2147483647
goto d9
d7:At=0-As
goto d8
ea:yv=0-yu
goto eb
ec:yw=fI-kz
goto ed
d2:yy=132
*_i32(a,uint32(l0)+16)=yy
e=yy
goto d
d0:yz=1
goto d1
dZ: *_i32(a,uint32(b))=0
goto a
}
func _i16(a unsafe.Pointer,x uint32)*int16{return(*int16)(unsafe.Add(a,x))}
func _i32(a unsafe.Pointer,x uint32)*int32{return(*int32)(unsafe.Add(a,x))}
func _i64(a unsafe.Pointer,x uint32)*int64{return(*int64)(unsafe.Add(a,x))}
func _i8(a unsafe.Pointer,x uint32)*int8{return(*int8)(unsafe.Add(a,x))}
func _u16(a unsafe.Pointer,x uint32)*uint16{return(*uint16)(unsafe.Add(a,x))}
func _u32(a unsafe.Pointer,x uint32)*uint32{return(*uint32)(unsafe.Add(a,x))}
func _u8(a unsafe.Pointer,x uint32)*uint8{return(*uint8)(unsafe.Add(a,x))}
