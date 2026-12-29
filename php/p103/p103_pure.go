//go:build !arm64 && !amd64

package p103

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p102"
	"unsafe"
)

func Fn1323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, aU, bV, j, bW, aV, G, bX, aW, v, w, ab, H, x, ac, aX int32
	var bY, bZ, aY, b0, y, aZ, ad, a0, ae, af, a1, b1, a2, I, a3, k int32
	var b2, ag, J, z, ah, a4, b3, b4, a5, b5, A, a6, ai, a7, aj, ak int32
	var a8, b6, a9, K, ba, bb, e, b7, al, L, B, am, bc, b8, b9, bd int32
	var ca, C, be, an, bf, ao, ap, bg, cb, bh, N, cc, bi, aq, bj, bk int32
	var bl, bm, cd, f, bn, O, l, ce, ar, P, bo, as, cf, at, cg, ch int32
	var bp, ci, bq, br, bs, bt, n, bu, au, cj, c, i, ck, cl, cm, D int32
	var cn, co, o, cp, bv, bw, bx, by, cq, cr, cs, p, b, ct, d, Q int32
	var cu, q, av, cv, aw, ax, bz, cw, bA, bB, bC, ay, az, cx, aA, bD int32
	var aB, aC, bE, cy, R, bF, g, S, E, cz, h, aD, cA, cB, aE, aF int32
	var bG, cC, bH, bI, bJ, aG, aH, cD, aI, bK, T, U, cE, V, r, aJ int32
	var cF, s, aK, cG, aL, aM, bL, cH, bM, bN, bO, aN, aO, cI, aP, bP int32
	var aQ, aR, bQ, cJ, aS, bR, cK, cL, aT, cM, t, cN, cO, cP, F, cQ int32
	var cR, u, cS, bS, cT, cU, cV, bT, W, cW, bU int32
	var X, Y, Z int64
	_ = cg
	aa = 0
	if l0 == aa {
		j = aa
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aU == 0 {
		j = aa
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	j = bV
k:
	if j == 0 {
		goto B
	}
	if j == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aV == 0 {
		goto l
	}
	G = aV
C:
	bX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if bX == 1 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aW != 0 {
		G = aW
		goto C
	}
l:
	v = 0
E:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == 0 {
		goto F
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	H = 0
	x = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if x == H {
		y = H
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ab == ac {
		goto G
	}
	if ac&1 != 0 {
		goto H
	}
	aX = ac
I:
	if aX != 0 {
		y = H
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bZ = Fn12692(m, bY, ab)
	a = m.M
	if bZ == 0 {
		y = H
		goto c
	}
	aY = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if b0 != 0 {
		y = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ab
	y = aY
c:
	aZ = y
J:
	if aZ == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a0 = 8745688
	if ad == a0 {
		goto K
	}
	if ad == 0 {
		goto L
	}
	ae = ad
	af = a0
M:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a1 != b1 {
		goto N
	}
	a2 = 1
	if a1 != 0 {
		ae = ae + a2
		af = af + a2
		goto M
	}
	I = 1
g:
	if I == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if a3 == 0 {
		b = w
		goto d
	}
	k = a3
O:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if b2 != 1 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	J = 0
	z = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if z == J {
		A = J
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if ag == ah {
		goto P
	}
	if ah&1 != 0 {
		goto Q
	}
	a4 = ah
R:
	if a4 != 0 {
		A = J
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b4 = Fn12692(m, b3, ag)
	a = m.M
	if b4 == 0 {
		A = J
		goto e
	}
	a5 = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if b5 != 0 {
		A = a5
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ag
	A = a5
e:
	a6 = A
S:
	if a6 == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = 8830037
	if ai == a7 {
		goto T
	}
	if ai == 0 {
		goto U
	}
	aj = ai
	ak = a7
V:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a8 != b6 {
		goto W
	}
	a9 = 1
	if a8 != 0 {
		aj = aj + a9
		ak = ak + a9
		goto V
	}
	K = 1
h:
	if K != 0 {
		bl = k
		goto o
	}
n:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if ba != 0 {
		k = ba
		goto O
	}
	b = w
d:
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != ct {
		goto X
	}
Y:
	bT = b
Z:
	W = bT
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	cW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cW&64 != 0 {
		goto aa
	}
	bU = 262
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bU
	return 0
B:
	Fn1206(m, 11, 1)
	a = m.M
	bW = m.ExcPending
	if bW == 0 {
		return -1
	}
a:
	return 0
D:
	v = G
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return 0
o:
	bm = 0
	cd = m.G0
	f = cd - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bn == bm {
		goto q
	}
	O = bn
	l = bm
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if 1 < uint32(ce-3) {
		n = l
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if ar == 0 {
		n = l
		goto r
	}
	P = Fn28022(m, ar)
	a = m.M
	if l != 0 {
		goto ad
	}
	at = P
ae:
	cg = Fn11745(m, f+8, at, 0)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = bp
	br = at
	bs = ci
af:
	if P != 0 {
		goto ag
	}
ah:
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = br
	n = bt
r:
	bu = *(*int32)(unsafe.Add(a, uint32(O)+24))
	if bu != 0 {
		O = bu
		l = n
		goto ac
	}
	if n == 0 {
		goto q
	}
	au = 0
	cj = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(n+cj)+16)) = uint8(au)
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c == au {
		p = au
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ck) <= uint32(i) {
		goto ai
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cl&64 != 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if cm != 1 {
		goto s
	}
	D = Fn9495(m, c, 1, i, 24)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	co = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = co & -513
	p = D
b:
	m.G0 = f + 16
	b = p
	goto d
m:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bb == 0 {
		b = w
		goto d
	}
	e = bb
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b7 != 1 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	L = 0
	B = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if B == L {
		C = L
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if al == am {
		goto aj
	}
	if am&1 != 0 {
		goto ak
	}
	bc = am
al:
	if bc != 0 {
		C = L
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b9 = Fn12692(m, b8, al)
	a = m.M
	if b9 == 0 {
		C = L
		goto f
	}
	bd = 1
	ca = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if ca != 0 {
		C = bd
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = al
	C = bd
f:
	be = C
am:
	if be != 0 {
		goto an
	}
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cc != 1 {
		goto u
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bi != 0 {
		e = bi
		goto t
	}
u:
	aq = e
ap:
	bj = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bj != 0 {
		e = bj
		goto t
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if bk != 0 {
		aq = bk
		goto ap
	}
	b = w
	goto d
G:
	aZ = 1
	goto J
H:
	aX = 0
	goto I
K:
	I = 1
	goto g
L:
	I = 0
	goto g
N:
	I = 0
	goto g
P:
	a6 = 1
	goto S
Q:
	a4 = 0
	goto R
T:
	K = 1
	goto h
U:
	K = 0
	goto h
W:
	K = 0
	goto h
aj:
	be = 1
	goto am
ak:
	bc = 0
	goto al
an:
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = 8830037
	if an == bf {
		goto aq
	}
	if an == 0 {
		goto ar
	}
	ao = an
	ap = bf
as:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bg != cb {
		goto at
	}
	bh = 1
	if bg != 0 {
		ao = ao + bh
		ap = ap + bh
		goto as
	}
	N = 1
i:
	if N != 0 {
		bl = e
		goto o
	}
	goto ao
aq:
	N = 1
	goto i
ar:
	N = 0
	goto i
at:
	N = 0
	goto i
q:
	cs = *(*int32)(unsafe.Add(a, _consts[0]))
	p = cs
	goto b
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = bo + P
	cf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(as) < uint32(cf) {
		bq = l
		br = as
		bs = bo
		goto af
	}
	at = as
	goto ae
ag:
	base.MemoryCopy(m, bq+bs+16, ar, P)
	goto ah
ai:
	p = c
	goto b
s:
	o = Fn9490(m, i&-8+24)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(i) < uint32(bv) {
		goto au
	}
	bw = bv
av:
	bx = bw + 1
	if bx != 0 {
		goto aw
	}
ax:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cq&64 != 0 {
		p = o
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cr - 1
	p = o
	goto b
au:
	bw = i
	goto av
aw:
	by = 16
	base.MemoryCopy(m, o+by, c+by, bx)
	goto ax
X:
	d = b + 16
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	cu = m.G0
	q = cu - 32
	X = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(q))) = X
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if av == 0 {
		goto ay
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cv != 0 {
		goto az
	}
	aC = 0
aA:
	bE = aC + 1
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d+aC))))
	if cy == av {
		aC = bE
		goto aA
	}
	R = bE - 1
v:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bF) <= uint32(R) {
		aT = d
		goto w
	}
	g = R + d
	S = d
	E = Q
aB:
	cz = m.G0
	h = cz - 32
	m.G0 = h
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aD != 0 {
		goto aC
	}
aD:
	cB = Fn28014(m, g, base.I32_extend8_s(aD))
	a = m.M
	T = cB
j:
	m.G0 = h + 32
	U = T - g
	if g != S {
		goto aE
	}
	V = E
aF:
	r = g + U
	aJ = U + S
	cF = m.G0
	s = cF - 32
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = Z
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(s))) = Z
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == 0 {
		goto aG
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if cG != 0 {
		goto aH
	}
	aR = 0
aI:
	bQ = aR + 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+aR))))
	if cJ == aK {
		aR = bQ
		goto aI
	}
	aS = bQ - 1
x:
	bR = aS + r
	if uint32(d+bF) <= uint32(bR) {
		aT = aJ
		goto w
	}
	cK = 32
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	g = bR
	S = aJ + 1
	E = cL
	goto aB
w:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(cM)
	t = aT - d
	cN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != cN {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cV & -513
	goto Y
ay:
	R = 0
	goto v
az:
	aw = Q + 1
	ax = av
aK:
	bz = q + int32(uint32(ax)>>3)&28
	cw = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(bz))) = int32(int64(cw) | int64(bA<<(uint(ax)%32)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bB != 0 {
		aw = aw + bA
		ax = bB
		goto aK
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bC == 0 {
		aB = d
		goto y
	}
	ay = d
	az = bC
aL:
	cx = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(az)>>3)&28)))
	if int32(uint32(cx)>>(uint(az)%32))&1 == 0 {
		aB = ay
		goto y
	}
	aA = ay + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bD != 0 {
		ay = aA
		az = bD
		goto aL
	}
	aB = aA
y:
	R = aB - d
	goto v
aM:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	aE = E + 1
	aF = aD
aN:
	bG = h + int32(uint32(aF)>>3)&28
	cC = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = int32(int64(cC) | int64(bH<<(uint(aF)%32)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bI != 0 {
		aE = aE + bH
		aF = bI
		goto aN
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bJ == 0 {
		T = g
		goto j
	}
	aG = g
	aH = bJ
aO:
	cD = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(aH)>>3)&28)))
	if int32(uint32(cD)>>(uint(aH)%32))&1 != 0 {
		T = aG
		goto j
	}
	aI = aG + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if bK != 0 {
		aG = aI
		aH = bK
		goto aO
	}
	T = aI
	goto j
aC:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if cA != 0 {
		goto aM
	}
	goto aD
aE:
	if U != 0 {
		goto aP
	}
aQ:
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	V = cE
	goto aF
aP:
	base.MemoryCopy(m, S, g, U)
	goto aQ
aG:
	aS = 0
	goto x
aH:
	aL = V + 1
	aM = aK
aR:
	bL = s + int32(uint32(aM)>>3)&28
	cH = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = int32(int64(cH) | int64(bM<<(uint(aM)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if bN != 0 {
		aL = aL + bM
		aM = bN
		goto aR
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bO == 0 {
		aQ = r
		goto z
	}
	aN = r
	aO = bO
aS:
	cI = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(aO)>>3)&28)))
	if int32(uint32(cI)>>(uint(aO)%32))&1 == 0 {
		aQ = aN
		goto z
	}
	aP = aN + 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bP != 0 {
		aN = aP
		aO = bP
		goto aS
	}
	aQ = aP
z:
	aS = aQ - r
	goto x
aJ:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cO&64 != 0 {
		goto A
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	if cP != 1 {
		goto A
	}
	F = Fn9495(m, b, 1, t, 24)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cR & -513
	W = F
	goto p
A:
	u = Fn9490(m, t&-8+24)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	bS = t + 1
	if bS != 0 {
		goto aT
	}
aU:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if cT&64 != 0 {
		bT = u
		goto Z
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cU - 1
	W = u
	goto p
aT:
	base.MemoryCopy(m, u+16, d, bS)
	goto aU
aa:
	bU = 6
	goto ab
}
func Fn1913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aF, b, aG, Q, aH, o, aI, p, g, aJ, aK, q, aL, R, aM, w int32
	var x, S, T, U, r, V, s, W, aN, y, aO, aP, aQ, z, aR, aS int32
	var aT, aU, X, aV, A, aW, aX, aY, aZ, Y, a0, B, a1, a2, a3, a4 int32
	var Z, a5, C, a6, D, a7, E, a8, a9, F, ba, aa, ab, ac, ad, G int32
	var H, k, I, bb, bc, bd, be, ae, af, ag, ah, J, ai, K int32
	var aj, ak float64
	var h, c, al, i, am, l, an, ao, ap, aq, ar, as, t, at, u, e float32
	var d, au, f, av, v, aw, ax, j, ay, az, L, N, O, P, n, aA float32
	var aB, aC, aD, aE float32
	aF = m.G0
	b = aF - 48
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG != 4 {
		goto k
	}
	p = l0 + 48
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 8 {
		goto l
	}
	y = g
m:
	if y == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9530(m, 3, 1, aP+16, 0, p)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
k:
	Q = 4
	Fn9529(m, Q, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	o = 0
	Fn9530(m, 1, o, o, o, o)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto b
	}
a:
	return
d:
	z = l0 - -64
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aR == 4 {
		goto o
	}
	aT = Fn9553(m, z, b+44, 2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto f
	}
	X = 0
	Fn9530(m, 9, 2, X, X, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
l:
	if g == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	if q == g {
		goto d
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aL&1 != 0 {
		goto p
	}
	U = q
q:
	r = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(r == g)
	if r == g {
		s = V
		goto e
	}
	if r != 0 {
		U = r
		goto q
	}
	s = V
e:
	W = s
r:
	if W != 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	y = aN
	goto m
p:
	R = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if R == 0 {
		goto s
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)+288))
	w = aM
	x = R - 1
t:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == g)
	if S == g {
		s = T
		goto e
	}
	if x != 0 {
		w = w + 4
		x = x - 1
		goto t
	}
	s = T
	goto e
s:
	W = 0
	goto r
n:
	Fn9530(m, 9, 1, 0, 18, p)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
f:
	A = l0 + 80
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aW == 4 {
		goto u
	}
	aY = Fn9553(m, A, b+40, 3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		goto g
	}
	Y = 0
	Fn9530(m, 9, 3, Y, Y, A)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
o:
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	goto f
g:
	B = l0 + 96
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if a1 == 4 {
		goto v
	}
	a3 = Fn9553(m, B, b+36, 4)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto h
	}
	Z = 0
	Fn9530(m, 9, 4, Z, Z, B)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
u:
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 256 <= uint32(C) {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 256 <= uint32(D) {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if 256 <= uint32(E) {
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	F = *(*int32)(unsafe.Add(a, uint32(a9-8)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	if ba == 0 {
		goto z
	}
	K = D<<8 + C<<16 + E
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto b
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 2, 9238263, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
A:
	aj = float64(255)
	h = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(C), aj))
	c = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(E), aj))
	if base.F32_gt(c, h) != 0 {
		goto B
	}
	al = c
C:
	i = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(D), float64(255)))
	if base.F32_gt(c, i) != 0 {
		goto D
	}
	am = c
E:
	ab = base.F32_lt(h, i)
	if ab != 0 {
		goto F
	}
	l = am
G:
	ac = base.F32_eq(l, i)
	if ac != 0 {
		goto H
	}
	an = float32(1)
I:
	ad = base.F32_eq(h, l)
	if ad != 0 {
		goto J
	}
	ao = an
K:
	if ac != 0 {
		goto L
	}
	ap = base.F32_sub(h, i)
M:
	if ad != 0 {
		goto N
	}
	aq = ap
O:
	if base.F32_lt(c, i) != 0 {
		goto P
	}
	ar = c
Q:
	if base.F32_lt(c, h) != 0 {
		goto R
	}
	as = c
S:
	if ab != 0 {
		goto T
	}
	t = as
U:
	at = base.F32_sub(ao, base.F32_div(aq, base.F32_sub(t, l)))
	G = 1
	H = -1
	k = F + 3088
	I = 0
	u = float32(0)
V:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if bb == 0 {
		goto W
	}
	ah = G
	J = H
	aE = u
X:
	ai = I + 1
	if aa != ai {
		G = ah
		H = J
		k = k + 4
		I = ai
		u = aE
		goto V
	}
	K = J
	goto i
z:
	aa = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if 0 < aa {
		goto A
	}
	K = -1
	goto i
B:
	al = h
	goto C
D:
	am = i
	goto E
F:
	l = al
	goto G
H:
	an = float32(5)
	goto I
J:
	ao = float32(3)
	goto K
L:
	ap = base.F32_sub(c, h)
	goto M
N:
	aq = base.F32_sub(i, c)
	goto O
P:
	ar = i
	goto Q
R:
	as = h
	goto S
T:
	t = ar
	goto U
W:
	bc = *(*int32)(unsafe.Add(a, uint32(k-2048)))
	ak = float64(255)
	e = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bc), ak))
	bd = *(*int32)(unsafe.Add(a, uint32(k-1024)))
	d = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(bd), ak))
	if base.F32_lt(d, e) != 0 {
		goto Y
	}
	au = d
Z:
	be = *(*int32)(unsafe.Add(a, uint32(k-3072)))
	f = base.F32_demote_f64(base.F64_div(base.F64_convert_i32_s(be), float64(255)))
	if base.F32_lt(d, f) != 0 {
		goto aa
	}
	av = d
ab:
	ae = base.F32_lt(f, e)
	if ae != 0 {
		goto ac
	}
	v = av
ad:
	if base.F32_gt(d, f) != 0 {
		goto ae
	}
	aw = d
af:
	if base.F32_gt(d, e) != 0 {
		goto ag
	}
	ax = d
ah:
	if ae != 0 {
		goto ai
	}
	j = ax
aj:
	if base.F32_ne(v, j) != 0 {
		goto ak
	}
	N = float32(-1)
al:
	O = float32(0)
	if base.F32_eq(l, t) != 0 {
		n = O
		goto c
	}
	if base.F32_eq(N, float32(-1)) != 0 {
		n = O
		goto c
	}
	if base.F32_eq(at, float32(-1)) != 0 {
		n = O
		goto c
	}
	P = base.F32_abs(base.F32_sub(N, at))
	if base.F32_gt(P, float32(3)) == 0 {
		n = P
		goto c
	}
	n = base.F32_sub(float32(6), P)
c:
	aA = base.F32_add(base.F32_add(t, float32(-1)), base.F32_sub(float32(1), v))
	aB = base.F32_sub(j, l)
	aC = base.F32_add(base.F32_mul(aA, aA), base.F32_add(base.F32_mul(aB, aB), base.F32_mul(n, n)))
	af = base.B2i32(G != 0) | base.F32_lt(aC, u)
	if af != 0 {
		goto am
	}
	aD = u
an:
	if af != 0 {
		goto ao
	}
	ag = H
ap:
	ah = 0
	J = ag
	aE = aD
	goto X
Y:
	au = e
	goto Z
aa:
	av = f
	goto ab
ac:
	v = au
	goto ad
ae:
	aw = f
	goto af
ag:
	ax = e
	goto ah
ai:
	j = aw
	goto aj
ak:
	if base.F32_eq(e, j) != 0 {
		goto aq
	}
	ay = float32(1)
ar:
	if base.F32_eq(f, j) != 0 {
		goto as
	}
	az = ay
at:
	if base.F32_eq(f, j) != 0 {
		L = base.F32_sub(e, d)
		goto j
	}
	if base.F32_eq(e, j) != 0 {
		L = base.F32_sub(d, f)
		goto j
	}
	L = base.F32_sub(f, e)
j:
	N = base.F32_sub(az, base.F32_div(L, base.F32_sub(v, j)))
	goto al
aq:
	ay = float32(5)
	goto ar
as:
	az = float32(3)
	goto at
am:
	aD = aC
	goto an
ao:
	ag = I
	goto ap
}
func Fn2414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aU, o, aa, p, y, b, ab, aV, ac, aW, aX, aY, q, aZ, z int32
	var ad, ae, a0, af, ag, ah, ai, a1, h, i, A, B, aj, ak, C, a2 int32
	var al, am, D, a3, an, ao, ap, aq, a4, ar, r, d, as, a5, at, a6 int32
	var a7, a8, s, a9, E, au, av, aw, ba, l, F, G, c, ax, bb, ay int32
	var bc, bd, be, t, bf, H, I, J, bg, K, L, az, N, aA, u, O int32
	var P, aB, aC, aD, Q, aE, f, R, v, aF, bh, aG, aH, aI, S, bi int32
	var k, T, U, aJ, bj, bk, aK, j, V, W, X, bl, aL, aM, aN, aO int32
	var bm, bn, aP, aQ, Y, e, aR, bo, aS, bp, bq, br, w, bs, Z, aT int32
	var g int32
	var bt, x float64
	n = 0
	aU = m.G0
	o = aU - 16
	m.G0 = o
	if l1 == n {
		g = n
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = aa
	if l0 == aa {
		goto g
	}
	p = l0
v:
	y = p + 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ab = 1
	if uint32(b) <= 55295 {
		goto w
	}
	if uint32(b) <= 65535 {
		goto x
	}
	if 1114111 < uint32(b) {
		q = 4756
		goto c
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[7]))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aX<<1)+uint32(_consts[8]))))
	q = b&31 + aY<<2
c:
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[8]))))
	if ab<<(uint(aZ)%32)&28672 != 0 {
		z = ab
		goto h
	}
	if 159 < b {
		z = 0
		goto h
	}
	z = base.B2i32(b&-4 == 28) | base.B2i32(b == 133) | base.B2i32(uint32(b-9) < 5)
h:
	if z != 0 {
		p = y
		goto v
	}
	if b == 45 {
		ae = -2147483648
		goto i
	}
	ad = 2147483647
	if b == 43 {
		ae = ad
		goto i
	}
	af = y
	ag = ad
	ah = b
y:
	ai = ah - 48
	if uint32(ai&65535) <= 9 {
		goto z
	}
	ap = l0
	aq = n
A:
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	if a4 == 68 {
		goto b
	}
	ar = ap - 2
B:
	r = ar + 2
	d = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	as = 1
	if uint32(d) <= 55295 {
		goto C
	}
	if uint32(d) <= 65535 {
		goto D
	}
	if 1114111 < uint32(d) {
		s = 4756
		goto d
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[7]))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+a7<<1)+uint32(_consts[8]))))
	s = d&31 + a8<<2
d:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	if as<<(uint(a9)%32)&28672 != 0 {
		E = as
		goto j
	}
	if 159 < d {
		E = 0
		goto j
	}
	E = base.B2i32(d&-4 == 28) | base.B2i32(d == 133) | base.B2i32(uint32(d-9) < 5)
j:
	if E != 0 {
		ar = r
		goto B
	}
	if l0+l1<<1 == r {
		goto E
	}
	if l0 != r {
		goto b
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(av-45) < 2 {
		goto b
	}
	if av == 0 {
		goto b
	}
	g = 0
a:
	m.G0 = o + 16
	return g
b:
	aw = o + 12
	ba = m.G0
	l = ba + -64
	m.G0 = l
	F = 0
F:
	G = F + 2
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0+F))))
	ax = 1
	if uint32(c) <= 55295 {
		goto G
	}
	if uint32(c) <= 65535 {
		goto H
	}
	if 1114111 < uint32(c) {
		t = 4756
		goto e
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[7]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bd<<1)+uint32(_consts[8]))))
	t = c&31 + be<<2
e:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	if ax<<(uint(bf)%32)&28672 != 0 {
		H = ax
		goto k
	}
	if 159 < c {
		H = 0
		goto k
	}
	H = base.B2i32(c&-4 == 28) | base.B2i32(c == 133) | base.B2i32(uint32(c-9) < 5)
k:
	if H != 0 {
		F = G
		goto F
	}
	I = l0 + G
	J = I - 2
	switch c - 43 {
	case 0, 2:
		goto I
	default:
	}
	K = J
	L = c
J:
	if 9 < uint32((L-48)&65535) {
		goto K
	}
	az = K
L:
	N = az + 2
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if uint32((aA-48)&65535) < 10 {
		az = N
		goto L
	}
	u = N
	O = aA
	P = 1
M:
	if O&65535 != 46 {
		goto N
	}
	aB = u + 2
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	if 9 < uint32((aC-48)&65535) {
		f = aB
		R = aC
		v = P
		goto l
	}
	aD = aB
O:
	Q = aD + 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if uint32((aE-48)&65535) < 10 {
		aD = Q
		goto O
	}
	f = Q
	R = aE
	v = 1
l:
	if R&65503 != 69 {
		goto m
	}
	if v == 0 {
		goto m
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	switch aF - 43 {
	case 0, 2:
		goto P
	default:
		aG = f + 2
		aH = aF
	}
Q:
	if 9 < uint32((aH-48)&65535) {
		k = f
		goto n
	}
	aI = aG
R:
	S = aI + 2
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if uint32((bi-48)&65535) < 10 {
		aI = S
		goto R
	}
	k = S
n:
	T = 1
	U = (k - l0 - G + 2) >> (uint(T) % 32)
	if uint32(U) < 64 {
		j = l
		V = T
		goto o
	}
	aJ = U + 1
	if 32769 <= uint32(aJ) {
		goto S
	}
	aK = l - (U+16)&-16
	m.G0 = aK
	j = aK
	V = T
o:
	if uint32(J) < uint32(k) {
		goto T
	}
	aN = j
U:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	bt = Fn11789(m, j, aO)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto p
	}
	if base.B2i32(j == l)|V == 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	x = bt
X:
	m.G0 = l - -64
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(aP == l0)&base.F64_eq(x, float64(0)) != 0 {
		goto q
	}
	aQ = aP - 2
Y:
	Y = aQ + 2
	e = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aR = 1
	if uint32(e) <= 55295 {
		goto Z
	}
	if uint32(e) <= 65535 {
		goto aa
	}
	if 1114111 < uint32(e) {
		w = 4756
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>10)&4194302)+uint32(_consts[7]))))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&126+bq<<1)+uint32(_consts[8]))))
	w = e&31 + br<<2
f:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	if aR<<(uint(bs)%32)&28672 != 0 {
		Z = aR
		goto r
	}
	if 159 < e {
		Z = 0
		goto r
	}
	Z = base.B2i32(e&-4 == 28) | base.B2i32(e == 133) | base.B2i32(uint32(e-9) < 5)
r:
	if Z != 0 {
		aQ = Y
		goto Y
	}
	if Y != l0+l1<<1 {
		goto q
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(x)<<1) {
		goto ab
	}
	aT = 5
	if l3 == 0 {
		g = aT
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l3))) = x
	g = aT
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[6])) = 68
	goto b
w:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[8]))))
	q = b&31 + aV<<2
	goto c
x:
	if uint32(b) < 56320 {
		goto ac
	}
	ac = 0
ad:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ac)+uint32(_consts[8]))))
	q = b&31 + aW<<2
	goto c
ac:
	ac = 640
	goto ad
i:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	af = p + 4
	ag = ae
	ah = a0
	goto y
z:
	a1 = base.I32_rem_u_s(ag, int32(10))
	h = 0
	i = af
	A = n
	B = ai
s:
	if A&1 != 0 {
		goto ae
	}
	if 214748364 < uint32(h) {
		goto af
	}
	aj = B & 65535
	ak = 214748364
	if h != ak {
		goto t
	}
	if uint32(aj) <= uint32(a1) {
		goto t
	}
	C = ak
u:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	al = a2 - 48
	if 9 < uint32(al&65535) {
		goto g
	}
	h = C
	i = i + 2
	A = 1
	B = al
	goto s
ag:
	if b == 45 {
		goto ah
	}
	ao = D
ai:
	ap = i
	aq = ao
	goto A
t:
	am = 10
	D = h*am + aj
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	an = a3 - 48
	if uint32(an&65535) < uint32(am) {
		goto aj
	}
	goto ag
ae:
	C = h
	goto u
af:
	C = h
	goto u
aj:
	h = D
	i = i + 2
	A = 0
	B = an
	goto s
ah:
	ao = 0 - D
	goto ai
C:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[8]))))
	s = d&31 + a5<<2
	goto d
D:
	if uint32(d) < 56320 {
		goto ak
	}
	at = 0
al:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+at)+uint32(_consts[8]))))
	s = d&31 + a6<<2
	goto d
ak:
	at = 640
	goto al
E:
	au = 4
	if l2 == 0 {
		g = au
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	g = au
	goto a
G:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[8]))))
	t = c&31 + bb<<2
	goto e
H:
	if uint32(c) < 56320 {
		goto am
	}
	ay = 0
an:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ay)+uint32(_consts[8]))))
	t = c&31 + bc<<2
	goto e
am:
	ay = 640
	goto an
I:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	K = I
	L = bg
	goto J
K:
	u = K
	O = L
	P = 0
	goto M
N:
	f = u
	R = O
	v = P
	goto l
ao:
	*(*int32)(unsafe.Add(a, uint32(aw))) = l0
	x = float64(0)
	goto X
m:
	if v == 0 {
		goto ao
	}
	k = f
	goto n
P:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	aG = f + 4
	aH = bh
	goto Q
S:
	bj = Fn9490(m, aJ)
	a = m.M
	bk = m.ExcPending
	if bk == 0 {
		j = bj
		V = 0
		goto o
	}
p:
	return 0
T:
	W = j
	X = J
ap:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bl)
	aL = W + 1
	aM = X + 2
	if uint32(aM) < uint32(k) {
		W = aL
		X = aM
		goto ap
	}
	aN = aL
	goto U
V:
	Fn9443(m, j)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto p
	}
	goto W
q:
	g = 0
	goto a
Z:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454)+uint32(_consts[8]))))
	w = e&31 + bo<<2
	goto f
aa:
	if uint32(e) < 56320 {
		goto aq
	}
	aS = 0
ar:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(e)>>4)&268435454+aS)+uint32(_consts[8]))))
	w = e&31 + bp<<2
	goto f
aq:
	aS = 640
	goto ar
ab:
	g = 0
	goto a
}
func Fn2422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, aA, b, aB, aC, aD, aE, I, aF, aG, aH, q, v, aI, w, aJ int32
	var aK, aL, J, aM, aN, j, r, K, L, N, O, x, P, aO, d, aP int32
	var aQ, aR, Q, aS, R, aT, e, k, s, l, i, f, S, T, U, V int32
	var aU, aV, W, aW, aX, aY, X, aZ, a0, a1, Y, y, Z, z, aa, a2 int32
	var A, t, a3, ab, B, C, ac, ad, a4, a5, a6, a7, a8, a9, ae, af int32
	var ag, ah, ai, aj, g, ak, c, al, am, an, ao, h, ap, ba, aq, bb int32
	var ar, bc, as, bd, D, at, u, au, be, av, n, E, F, bf, o, bg int32
	var bh, bi, bj, bk, bl, bm, bn, G, aw, H, bo, ax, bp, bq, br, bs int32
	var bt, ay, az, bu, bv, bw, bx int32
	_ = bs
	p = 0
	aA = m.G0
	b = aA - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	Fn2376(m, p)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	if aD == 8 {
		goto e
	}
	I = 0
f:
	aF = Fn9566(m, aC, I, 9005873, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == -1 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(aH)))
	v = q - 16
	Fn2376(m, v)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = q - 8
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aJ == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(aN)))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 48
	return
a:
	return
e:
	I = l0 + 16
	goto f
g:
	aK = *(*int32)(unsafe.Add(a, uint32(q-12)))
	*(*int32)(unsafe.Add(a, _consts[10])) = aK
	Fn2384(m, v, 8895340)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	J = 0
	Fn11878(m, J, 8895340, J)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
j:
	K = 0
	L = 4096
	N = r << 5
	if uint32(N) <= uint32(L) {
		goto k
	}
	O = N
l:
	if 32768 < uint32(r) {
		goto m
	}
	x = O
n:
	P = Fn9498(m, x, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	d = Fn9498(m, r, 8)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9493(m, 1024, 2, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	Q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if Q == 0 {
		n = K
		E = P
		F = 1
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = q - 12
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = 0
	k = aT
	s = K
	l = 1024
	i = P
	f = x
	S = Q
o:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if T != 0 {
		goto p
	}
	aj = e
	g = s
	ak = l
	c = i
	al = f
q:
	am = S - 1
	if am != 0 {
		e = aj
		k = k + (aS<<1&8 ^ 24)
		s = g
		l = ak
		i = c
		f = al
		S = am
		goto o
	}
	if g == 0 {
		goto r
	}
	an = g & 3
	ao = 0
	if 4 <= uint32(g) {
		goto s
	}
	at = ao
t:
	u = d + at<<3
	au = an
u:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c + be
	av = au - 1
	if av != 0 {
		u = u + 8
		au = av
		goto u
	}
v:
	n = g
	E = c
	F = 0
c:
	Fn11753(m, d, n, 8, 1809, 1810)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bg
	bj = Fn11264(m, n)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bj
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 775
	bl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	Fn11270(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if F == 0 {
		goto w
	}
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az != 0 {
		goto y
	}
d:
	Fn11805(m, b+24)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn9443(m, E)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if r != 0 {
		goto j
	}
	goto i
k:
	O = L
	goto l
m:
	x = 1048576
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	if T == 6 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 0
	*(*uint16)(unsafe.Add(a, uint32(Y))) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Z = Y
	z = y
A:
	aa = z + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	A = f - e
	t = Fn24992(m, a2, Z, z, e+i, A)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if uint32(A) < uint32(t) {
		goto B
	}
	ae = t
	af = i
	ag = f
C:
	if aa < l {
		goto D
	}
	ah = aa
E:
	ai = d + s<<3
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	aj = e + ae
	g = s + 1
	ak = ah
	c = af
	al = ag
	goto q
z:
	U = 16
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+12))
	Fn2368(m, b+20, b+U, V+U, aU, R)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(R)))
	if W <= 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = W
	Fn2384(m, v, 8924454)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if X != 0 {
		goto G
	}
H:
	Fn9443(m, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn9443(m, i)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Z = aW
	z = aX
	goto A
G:
	Fn9443(m, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto H
B:
	ab = 1048576
	if uint32(ab) <= uint32(f) {
		goto I
	}
	B = f
J:
	if uint32(t) < uint32(B) {
		goto K
	}
	C = t
L:
	ac = C + f
	ad = Fn9491(m, i, ac)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = Fn24992(m, a5, a6, a7, e+ad, C+A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ae = a8
	af = ad
	ag = ac
	goto C
I:
	B = ab
	goto J
K:
	C = B
	goto L
D:
	ah = l
	goto E
r:
	n = 0
	E = c
	F = 1
	goto c
s:
	h = d
	ap = ao
M:
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c + ba
	aq = h + 8
	bb = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = c + bb
	ar = h + 16
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = c + bc
	as = h + 24
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c + bd
	D = ap + 4
	if g&-4 != D {
		h = h + 32
		ap = D
		goto M
	}
	if an == 0 {
		goto v
	}
	at = D
	goto t
w:
	G = d + 4
	aw = n
N:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H)+9)))
	if bo != 0 {
		goto O
	}
P:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = Fn11308(m, br, H)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ay = aw - 1
	if ay != 0 {
		G = G + 8
		aw = ay
		goto N
	}
	goto x
O:
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	bp = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bp + 1
	goto P
y:
	Fn9443(m, az)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2584(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, aF, c, aG, P, aH, Q, aI, v, aJ, aK, R, S, aL, T, U int32
	var V, W, aM, w, aN, aO, aP, aQ, aR, aS, X, e, aT, x, f, Y int32
	var Z, j, aU, y, aV, aa, k, l, ab, aW, z, n, A, ac, ad, ae int32
	var g, aX, af, aY, B, C, ag, ah, D, ai, E, aj, ak, al, am, an int32
	var h, aZ, a0, b, i, a1, a2, a3, F, a4, a5, G, ao, ap, a6, aq int32
	var a7, o, a8, p, a9, ba, ar, as, bb, at, au, bc, av, aw, bd, be int32
	var bf, bg, bh, H, I, bi, ax, q, J, ay, bj, r, bk, K, s, L int32
	var az, aA, aB, t, bl, aC, bm, d, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, aD, N, bF, O, bG, aE int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ int64
	_, _, _, _, _, _, _, _ = be, bg, bm, bo, bq, bA, bM, bO
	u = 0
	aF = m.G0
	c = aF - 144
	m.G0 = c
	Fn2376(m, u)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	P = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aH != P {
		goto g
	}
	v = l0 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 6 {
		goto h
	}
	R = 1
	S = Fn9547(m, v, R)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if S != 0 {
		w = S
		goto c
	}
	T = v
	U = R
	V = 9
	W = 4
i:
	Fn9530(m, V, U, 0, W, T)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
j:
	m.G0 = c + 144
	return
a:
	return
c:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 24309316
	aP = Fn2395(m, c+76, w+16, aN, c+140)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto k
	}
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24309316
	e = c + 76
	aT = m.G0
	x = aT - 16
	m.G0 = x
	f = c + 12
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if Y&1 != 0 {
		goto l
	}
	Z = Y & 30
m:
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(Z)
	j = c + 140
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 < aU {
		goto d
	}
	y = 0
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if aa < y {
		goto n
	}
	k = aa >> 5
o:
	l = 11
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ab&1 != 0 {
		h = 255
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = base.I32_extend16_s(ab)
	if z < 0 {
		goto p
	}
	n = z >> 5
q:
	if y < n {
		goto r
	}
	A = n
s:
	ac = n - A
	if k < ac {
		goto t
	}
	ad = ac
u:
	ae = 0
	if ae <= k {
		goto v
	}
	g = ae
w:
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = 23940576
	aY = base.B2i32(g < l)
	B = base.B2i32(l < g) - aY
	if g < l {
		goto x
	}
	C = l
y:
	if C <= 0 {
		h = B
		goto b
	}
	if z&2 != 0 {
		goto z
	}
	ag = aX
A:
	ah = A<<1 + ag
	if ah == af {
		h = B
		goto b
	}
	D = ah
	ai = C + 1
	E = af
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aj == ak {
		goto C
	}
	h = int32(uint32(aj-ak)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 23940576
	if base.I32_extend8_s(h) == 0 {
		goto D
	}
	a0 = m.G0
	b = a0 - 352
	m.G0 = b
	i = Fn25388(m, e, j)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if i != 0 {
		goto E
	}
F:
	Fn26696(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
G:
	m.G0 = b + 352
d:
	m.G0 = x + 16
	bC = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, _consts[10])) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < bD {
		goto H
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = base.I32_extend16_s(aD)
	if aD&17 != 0 {
		O = 0
		goto e
	}
	if N&2 != 0 {
		O = c + 18
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	O = bF
e:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if N < 0 {
		goto I
	}
	aE = N >> 5
J:
	bH = Fn2370(m, O, aE, c+140)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, _consts[10])) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if 0 < bK {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
f:
	bM = Fn26714(m, c+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
L:
	bO = Fn26714(m, c+76)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto j
g:
	Q = 1
	Fn9529(m, Q, Q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	T = u
	U = u
	V = P
	W = 0
	goto i
h:
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	w = aK
	goto c
k:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn2381(m, aR, 9174817)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto L
l:
	Z = X
	goto m
n:
	k = aV
	goto o
p:
	n = aW
	goto q
r:
	A = y
	goto s
t:
	ad = k
	goto u
v:
	g = ad
	goto w
x:
	C = g
	goto y
z:
	ag = c + 82
	goto A
C:
	al = 2
	am = 1
	an = ai - am
	if am < an {
		D = D + al
		ai = an
		E = E + al
		goto B
	}
	h = B
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	Fn26696(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
M:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = F
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+288)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 24309316
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if a5 != 0 {
		goto N
	}
	aq = F
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	Fn26754(m, b+284, b+8)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	o = Fn26773(m, b+144, 9216739)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	p = Fn26773(m, b+32, 9159778)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ar = int32(*(*int16)(unsafe.Add(a, uint32(b)+288)))
	if ar < 0 {
		goto P
	}
	as = ar >> 5
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if at < 0 {
		goto R
	}
	au = at >> 5
S:
	bc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	av = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if av < 0 {
		goto T
	}
	aw = av >> 5
U:
	Fn26745(m, b+284, as, o, au, p, aw)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn26714(m, p)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = Fn26714(m, o)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	H = b + 284
	I = 0
	bi = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(b)+288)))
	if ax < I {
		goto V
	}
	q = ax >> 5
W:
	J = b + 144
	ay = 129
	bj = m.G0
	r = bj - 16
	m.G0 = r
	if J == 0 {
		goto X
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if K < 0 {
		goto Y
	}
	s = K >> 5
Z:
	if I < s {
		goto aa
	}
	L = s
ab:
	az = s - L
	if q < az {
		goto ac
	}
	aA = az
ad:
	aB = 0
	if aB <= q {
		goto ae
	}
	t = aB
af:
	if t <= ay {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bm = Fn26974(m, J, ay, t, r+12)
	a = m.M
X:
	m.G0 = r + 16
	d = b + 32
	base.MemoryFill(m, d, int32(0), int32(112))
	Fn26873(m, d, 23949968, b+348)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = Fn26859(m, d, 23950007, d, b+348)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn26859(m, d, 23949988, d, b+348)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bs = Fn26861(m, d, b+144, b+28, b+348)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if bu <= 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	Fn26706(m, f, 1, b+20, -1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
aj:
	Fn26834(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn26714(m, b+284)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto G
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a2 <= 0 {
		goto M
	}
	goto F
N:
	G = i + 2
	ao = F
ak:
	ap = ao + 1
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if a6 != 0 {
		G = G + 2
		ao = ap
		goto ak
	}
	aq = ap
	goto O
P:
	as = ba
	goto Q
R:
	au = bb
	goto S
T:
	aw = bc
	goto U
V:
	q = bi
	goto W
Y:
	s = bk
	goto Z
aa:
	L = I
	goto ab
ac:
	aA = q
	goto ad
ae:
	t = aA
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if K&2 != 0 {
		goto al
	}
	aC = bl
am:
	Fn26466(m, L<<1+aC, J, t)
	a = m.M
	goto ah
al:
	aC = b + 290
	goto am
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bs
	Fn26706(m, f, 1, b+24, -1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bw
	goto aj
H:
	Fn2377(m, 0, 9122841)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
I:
	aE = bG
	goto J
K:
	Fn2377(m, 0, 9174817)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, aA, b, aB, n, aC, O, aD, o, aE, P, Q, aF, R, p, S int32
	var aG, aH, aI, q, aJ, T, U, aK, V, aL, r, W, X, aM, B, Y int32
	var s, Z, aN, aa, ab, aO, ac, t, aP, aQ, ad, C, u, ae, af, ag int32
	var aR, ah, D, aS, ai, aT, e, f, g, h, aU, k, aV, aW, aX, E int32
	var aj, ak, v, F, G, al, am, an, aY, ao, H, aZ, ap, a0, aq, I int32
	var J, K, ar, as, at, au, a1, w, x, a2, a3, a4, a5, j, L, y int32
	var l, i, av, d, a6, a7, aw, z, a8, a9, ba, ax, N, bb, bc, A int32
	var ay, bd, az, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv int32
	_, _ = bg, bn
	c = 0
	aA = m.G0
	b = aA - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	Fn2376(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = Fn28015(m, l0, 8877801)
	a = m.M
	if aC == 0 {
		goto p
	}
	if n&-2 != 2 {
		goto q
	}
	q = l1 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aJ != 6 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V != 0 {
		r = V
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, 12))
	B = aL
	Y = 0
s:
	s = l1 - -64
	Z = 16
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if aN != 6 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac != 0 {
		t = ac
		goto i
	}
	ad = 0
u:
	C = 0
	if n == 2 {
		k = C
		goto d
	}
	u = l1 + 80
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if ae != 6 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		k = C
		goto d
	}
	D = ah
w:
	aS = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ai = D + 16
	aT = Fn28022(m, ai)
	a = m.M
	if aS == aT {
		k = ai
		goto d
	}
	e = u
	f = 17
	g = 3
	h = 9
b:
	Fn9530(m, h, g, 0, f, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
f:
	i = 512
	av = 0
x:
	d = Fn9491(m, av, i<<1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn28015(m, l0, 8877801)
	a = m.M
	if a7 == 0 {
		goto y
	}
	bb = Fn25558(m, L, l, j, d, i, b+28)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	A = bb
z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 0 < ay {
		goto A
	}
B:
	if i < A {
		i = A
		av = d
		goto x
	}
	if y != 0 {
		goto C
	}
D:
	az = Fn2370(m, d, A, b+28)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if az != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	bg = Fn11852(m, b+24, 0, 9165447, b)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2381(m, bi, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
e:
	a2 = Fn2387(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn9499(m, a2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	j = a4
	L = w
	y = 1
	l = x
	goto f
j:
	Fn9530(m, ar, au, 0, at, as)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto c
g:
	ar = 9
	as = I
	at = J
	au = K
	goto j
k:
	v = ak + 16
	F = 0
	if n == 1 {
		w = F
		x = v
		goto e
	}
	G = l1 - -64
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if al != 6 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	if ao == 0 {
		w = F
		x = v
		goto e
	}
	H = ao
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = H + 16
	a0 = Fn28022(m, ap)
	a = m.M
	if aZ == a0 {
		j = ap
		L = 0
		y = c
		l = v
		goto f
	}
	aq = 2
H:
	I = G
	J = 17
	K = aq
	goto g
p:
	if uint32(n-3) <= 4294967293 {
		goto I
	}
	o = l1 + 48
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if aE != 6 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R != 0 {
		p = R
		goto l
	}
	ak = 0
	goto k
I:
	O = 1
	Fn9529(m, O, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ar = O
	as = c
	at = c
	au = c
	goto j
l:
	S = 16
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = Fn28022(m, p+S)
	a = m.M
	if aG == aH {
		ak = p
		goto k
	}
	I = o
	J = S
	K = 1
	goto g
J:
	P = 1
	Q = Fn9547(m, o, P)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if Q != 0 {
		p = Q
		goto l
	}
	I = o
	J = 16
	K = P
	goto g
d:
	if 158 <= uint32(B) {
		goto K
	}
	if B != 0 {
		goto L
	}
	aW = Fn2387(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = aW
M:
	aj = ad + 16
	if k != 0 {
		j = k
		L = E
		y = 0
		l = aj
		goto f
	}
	w = E
	x = aj
	goto e
q:
	Fn9529(m, 2, 3)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	e = c
	f = c
	g = c
	h = 1
	goto b
h:
	W = 16
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = Fn28022(m, r+W)
	a = m.M
	if X == aM {
		B = X
		Y = r
		goto s
	}
	e = q
	f = W
	g = 1
	h = 9
	goto b
r:
	T = 1
	U = Fn9547(m, q, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if U != 0 {
		r = U
		goto h
	}
	e = q
	f = 16
	g = T
	h = 9
	goto b
i:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aQ = Fn28022(m, t+16)
	a = m.M
	if aP == aQ {
		ad = t
		goto u
	}
	e = s
	f = Z
	g = 2
	h = 9
	goto b
t:
	aa = 2
	ab = Fn9547(m, s, aa)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		t = ab
		goto i
	}
	e = s
	f = Z
	g = aa
	h = 9
	goto b
v:
	if ae == 1 {
		k = C
		goto d
	}
	af = 3
	ag = Fn9547(m, u, af)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if ag != 0 {
		D = ag
		goto w
	}
	e = u
	f = 17
	g = af
	h = 9
	goto b
K:
	Fn2381(m, 1, 8751779)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
L:
	E = Y + 16
	goto M
F:
	if al == 1 {
		w = F
		x = v
		goto e
	}
	am = 2
	an = Fn9547(m, G, am)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if an != 0 {
		H = an
		goto G
	}
	aq = am
	goto H
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = az
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bn = Fn11852(m, b+24, 0, 8568560, b+16)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2381(m, bp, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if d != 0 {
		goto O
	}
P:
	if y != 0 {
		goto Q
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto c
y:
	aw = 0
	z = b + 28
	if z == aw {
		N = aw
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a8 <= 0 {
		goto R
	}
	ax = 0
S:
	N = ax
n:
	A = N
	goto z
R:
	if 0 <= i {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	N = 0
	goto n
o:
	a9 = Fn25554(m, 8765516, j, 23952023, 0, l, l, d, i, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ax = a9
	goto S
T:
	if d != 0 {
		goto o
	}
	if i == 0 {
		goto o
	}
	goto U
A:
	if ay != 15 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto B
C:
	Fn9443(m, j)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto D
O:
	Fn9443(m, d)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto P
Q:
	Fn9443(m, j)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto m
	goto m
}
func Fn3547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, al, a3, a4, a5, a6, c, a7, am, d, an, l, z, a8, ao, A int32
	var e, O, P, n, ap, o, aq, B, a9, ar, ba, as, bb, p, at, C int32
	var D, E, au, av, aw, ax, Q, R, S, ay, az, aA, b, F, q, G int32
	var T, H, U, r, s, V, W, X, I, aB, aC, t, Y, bc, u, aD int32
	var Z, aE, aF, aG, aa, aH, bd, ab, be, ac, ad, aI, aJ, aK, ae, aL int32
	var bf, af, v, aM, J, bg, aN, bh, bi, bj, w, aO, ag, aP, K, aQ int32
	var aR, aS, ah, aT, ai, aU, aV, aW, aX, L, aY, bk, bl, g, h, bm int32
	var bn, N, j, k, aZ, x, bo, y, bp, bq, br, bs, bt, bu, bv, bw int32
	var a0, aj, ak, a1, bx, a2, f, by, bz, bA, bB int32
	_ = bm
	i = 0
	al = l1 - l0
	if al < 13 {
		j = i
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a3|32 != 120 {
		j = i
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a4|32 != 110 {
		j = i
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a5 != 45 {
		j = i
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a6 != 45 {
		j = i
		goto c
	}
	c = l0 + 16
	a7 = m.G0
	am = 16384
	d = a7 - am
	m.G0 = d
	an = d + am
	l = (l1 - c) >> 2
	if l == 0 {
		goto k
	}
	z = l << 2
r:
	a8 = *(*int32)(unsafe.Add(a, uint32(c-4+z)))
	if a8 != 45 {
		goto s
	}
	A = z + c - 4
	if uint32(A) <= uint32(c) {
		ax = A
		goto l
	}
	e = d
	O = c
	P = d
	n = an
t:
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 127 < uint32(ap) {
		goto u
	}
	if uint32(P) < uint32(n) {
		goto v
	}
	o = n - e
	aq = o << 1
	if e == d {
		goto w
	}
	ar = Fn3535(m, e, aq)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if ar != 0 {
		p = ar
		goto g
	}
	as = Fn3537(m, e)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if as != 0 {
		C = e
		D = as
		E = n
		goto h
	}
f:
	N = 2
m:
	m.G0 = d + 16384
	if N != 0 {
		j = N
		goto c
	}
	return 0
c:
	k = al >> 2
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = 0
	bo = m.G0
	y = bo - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l0
	if aZ&4 != 0 {
		goto x
	}
	if uint32(k) < 4 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bt|32 != 120 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if bu|32 != 110 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bv != 45 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bw != 45 {
		goto d
	}
	f = x
b:
	m.G0 = y + 16
	if f == 0 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bA = m.T0[bz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, k, by, j)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	return bA
e:
	if g == d {
		N = h
		goto m
	}
	bm = Fn3537(m, g)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	N = h
	goto m
n:
	g = b
	h = 12
	goto e
o:
	if S == c {
		goto z
	}
	az = S + 4
A:
	aA = (az - c) >> 2
	if uint32(aA) < uint32(l) {
		goto B
	}
	L = Q
	aY = R
C:
	bk = Fn3551(m, L, (aY-L)>>2, l2)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	g = L
	h = bk
	goto e
l:
	Q = d
	R = d
	S = ax
	ay = an
	goto o
k:
	ax = c
	goto l
s:
	ao = z - 4
	if ao != 0 {
		z = ao
		goto r
	}
	goto k
D:
	Q = C
	R = av
	S = A
	ay = E
	goto o
u:
	g = e
	h = 12
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	au = 4
	av = D + au
	aw = O + au
	if uint32(aw) < uint32(A) {
		e = C
		O = aw
		P = av
		n = E
		goto t
	}
	goto D
v:
	C = e
	D = P
	E = n
	goto h
g:
	at = p + o
	if at == 0 {
		goto f
	}
	C = p
	D = at
	E = p + o>>1<<2
	goto h
w:
	B = Fn3534(m, aq)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	if o == 0 {
		p = B
		goto g
	}
	base.MemoryCopy(m, B, e, o)
	p = B
	goto g
a:
	return 0
z:
	az = c
	goto A
B:
	b = Q
	F = R
	q = ay
	G = 72
	T = aA
	H = i
	U = 128
E:
	r = 36
	s = 1
	V = H
	W = c + T<<2
	X = T
F:
	I = *(*int32)(unsafe.Add(a, uint32(W)))
	if uint32(I-48) <= 9 {
		goto G
	}
	aB = I - 65
	if uint32(aB) < 26 {
		t = aB
		goto p
	}
	aC = I - 97
	if 25 < uint32(aC) {
		goto n
	}
	t = aC
p:
	Y = 13
	bc = base.I32_div_u_s(V^-1, s)
	if uint32(bc) < uint32(t) {
		goto H
	}
	u = s*t + V
	if uint32(G+26) <= uint32(r) {
		goto I
	}
	aD = r + (0 - G)
J:
	if uint32(r) <= uint32(G) {
		goto K
	}
	Z = aD
L:
	if uint32(Z) <= uint32(t) {
		goto M
	}
	aG = (F - b) >> 2
	aa = aG + 1
	aH = 0
	if H != 0 {
		goto N
	}
	bd = base.I32_div_u_s(u, int32(700))
	ab = bd
O:
	be = base.I32_div_u_s(ab, aa)
	ac = ab + be
	if 456 <= uint32(ac) {
		goto P
	}
	ae = ac
	aL = aH
Q:
	bf = base.I32_div_u_s(ae*36&65532, (ae+38)&65535)
	af = base.I32_div_u_s(u, aa)
	if uint32(U^-1) < uint32(af) {
		goto R
	}
	if uint32(F) < uint32(q) {
		goto S
	}
	v = q - b
	aM = v << 1
	if b == d {
		goto T
	}
	aN = Fn3535(m, b, aM)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if aN != 0 {
		w = aN
		goto i
	}
	bi = Fn3537(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aO = b
	ag = bi
	aP = q
U:
	if ag == 0 {
		goto f
	}
	K = aO
	aQ = ag
	aR = aP
V:
	aS = af + U
	ah = u - af*aa
	aT = 2
	ai = K + ah<<(uint(aT)%32)
	aU = (aG - ah) << (uint(aT) % 32)
	if aU != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS
	aV = aQ + 4
	aW = 1
	aX = X + aW
	if uint32(aX) < uint32(l) {
		b = K
		F = aV
		q = aR
		G = aL + bf
		T = aX
		H = ah + aW
		U = aS
		goto E
	}
	L = K
	aY = aV
	goto C
G:
	t = I - 22
	goto p
H:
	g = b
	h = Y
	goto e
I:
	aD = 26
	goto J
K:
	Z = 1
	goto L
M:
	aE = 36 - Z
	if int64(uint64(base.I64_extend_i32_u(aE)*base.I64_extend_i32_u(s))>>32) != 0 {
		goto Y
	}
	aF = X + 1
	if uint32(aF) < uint32(l) {
		r = r + 36
		s = s * aE
		V = u
		W = W + 4
		X = aF
		goto F
	}
	goto n
Y:
	g = b
	h = Y
	goto e
N:
	ab = int32(uint32(u-H) >> 1)
	goto O
P:
	ad = ac
	aI = aH
Z:
	aJ = aI + 36
	aK = base.I32_div_u_s(ad, int32(35))
	if 15959 < uint32(ad) {
		ad = aK
		aI = aJ
		goto Z
	}
	ae = aK
	aL = aJ
	goto Q
R:
	g = b
	h = Y
	goto e
S:
	K = b
	aQ = F
	aR = q
	goto V
i:
	aO = w
	ag = w + v
	aP = w + v>>1<<2
	goto U
T:
	J = Fn3534(m, aM)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if J == 0 {
		goto f
	}
	if v == 0 {
		w = J
		goto i
	}
	base.MemoryCopy(m, J, b, v)
	w = J
	goto i
W:
	base.MemoryCopy(m, ai+4, ai, aU)
	goto X
j:
	f = 1
	goto b
d:
	a0 = k << 2
	if a0 == 0 {
		goto j
	}
	aj = l0
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aj + 4
	ak = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a1 == 46 {
		f = ak
		goto b
	}
	bx = Fn3558(m, a1)
	a = m.M
	switch bx - 1 {
	case 0:
		goto ab
	default:
		f = ak
		goto b
	case 4:
		goto q
	}
x:
	if 5 <= uint32(k) {
		goto ac
	}
	if k == 0 {
		goto j
	}
ad:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	if br == 45 {
		f = x
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0+k<<2-4)))
	if bs != 45 {
		goto d
	}
	f = x
	goto b
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bp == 45 {
		f = x
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bq != 45 {
		goto ad
	}
	f = x
	goto b
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(a2) < uint32(l0+a0) {
		aj = a2
		goto aa
	}
	goto j
ab:
	if aZ&32 != 0 {
		f = ak
		goto b
	}
	goto q
y:
	return 11
}
func Fn4052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, O, b, P, Q, R, j, S, T, U, V, k, W, f, X, l int32
	var Y, Z, d, g, aa, ab, ac, ad, ae, af, ag, c, n, ah, ai, aj int32
	var ak, o, al, am, an, ao, ap, p, aq, h, q, r, s, t, ar, as int32
	var at, au, av, u, aw, ax, ay, az, aA, v, aB, aC, aD, aE, aF, w int32
	var aG, aH, aI, aJ, aK, x, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, y, aW, aX, aY, aZ, a0, z, a1, a2, a3, a4, a5, A, a6, a7 int32
	var a8, a9, ba, B, bb, bc, bd, be, bf, bg, C, bh, bi, bj, bk, bl int32
	var bm, bn, D, bo, bp, bq, br, bs, bt, E, bu, F, bv, bw, G, bx int32
	var by, bz, H, bA, bB, bC, bD, bE, I, bF, bG, bH, bI, bJ, J, bK int32
	var bL, bM, bN, bO, K, bP, bQ, bR, bS, bT, bU, bV, bW, L, bX, bY int32
	var bZ, b0, b1, i, b2, b3, N, b4 int32
	_ = an
	e = 0
	O = m.G0
	b = O - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 84
	if Q == 8 {
		goto i
	}
	j = e
j:
	S = Fn9566(m, P, j, 8702514, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f&-9 == 1 {
		goto c
	}
	if f&-25 == 0 {
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if X == 8 {
		goto l
	}
	l = 3
m:
	Fn9538(m, l, 8767957, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
i:
	j = l0 + 16
	goto j
a:
	return
k:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if V == 8 {
		goto n
	}
	k = 2
o:
	Fn9543(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
n:
	k = 1
	goto o
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	g = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if g == 0 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(ad) <= 1 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ak != 0 {
		goto s
	}
	p = f
t:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+856))
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p&8 != 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, h, s, r)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(C)+856))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+132))
	bj = m.T0[bi].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch bt & -25 {
	case 0:
		E = 28
		goto d
	case 1:
		goto x
	default:
	}
y:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if by&1 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+856))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+68))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(I)+856))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	bH = m.T0[bG].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+856))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+68))
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(K)+856))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	Fn4099(m, bH, bM, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	l = 2
	goto m
p:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	Fn11878(m, 0, 8916315, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = af
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
s:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	al = *(*int32)(unsafe.Add(a, uint32(o)+856))
	am = *(*int32)(unsafe.Add(a, uint32(al)+140))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, o, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = ap
	goto t
u:
	t = 0
	ar = *(*int32)(unsafe.Add(a, uint32(q)+16))
	as = m.T0[ar].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, s, r, t, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = aQ & -9
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if au&1 == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(u)+856))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+68))
	ay = m.T0[ax].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+856))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+76))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(w)+856))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	aI = m.T0[aH].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+856))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn4099(m, aD, aI, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if aU&1 == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+856))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+68))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(z)+856))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+856))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+68))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+856))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	Fn4099(m, a3, a8, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	bl = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bl&4 != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
z:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(D)+856))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+136))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn4100(m, bm, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto A
B:
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if bU&4 != 0 {
		goto C
	}
h:
	i = Fn9498(m, 1, 12)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	N = Fn4122(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	*(*int32)(unsafe.Add(a, uint32(N-8))) = i
	goto b
d:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(F)+856))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+E)))
	G = m.T0[bw].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if G != 0 {
		goto B
	}
	goto y
x:
	E = 24
	goto d
C:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)+856))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+136))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn4100(m, bV, bZ)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, Z, b, s, aa, ab, l, g, ac, A, ad, t, u, B, C, D int32
	var n, E, o, F, ae, af, ag, ah, ai, aj, i, e, ak, al, G, am int32
	var an, H, ao, f, ap, aq, ar, as, at, au, v, av, aw, ax, I, ay int32
	var p, j, az, aA, J, aB, K, L, aC, aD, aE, aF, N, aG, aH, h int32
	var d, aI, O, k, P, aJ, Q, aK, aL, q, aM, aN, R, aO, w, aP int32
	var S, T, U, x, aQ, y, aR, r, aS, aT, V, aU, aV, aW, c, aX int32
	var aY, W, aZ, a0, a1, a2, a3, a4, X, a5, a6, a7, Y, a8, a9, ba int32
	var bb, bc, bd, be int32
	_, _, _, _, _ = am, aC, aG, aK, bc
	z = 0
	Z = m.G0
	b = Z - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 12288
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	l = *(*int32)(unsafe.Add(a, uint32(s)+16))
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	if l != g {
		goto k
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 108
	af = Fn9565(m, ae, 8720086, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	i = 1
m:
	e = s - ab
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ao = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f = Fn4841(m, H+16, ao, b+52, i^1, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	au = *(*int32)(unsafe.Add(a, uint32(b)+104))
	v = Fn4830(m, f, au, i, 8, b+88, b+100)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aw&64 != 0 {
		p = v
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	I = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		p = v
		goto c
	}
	Fn9443(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = v
c:
	if p == -1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(h)+228)))
	if i != 0 {
		goto q
	}
	if d&128 == 0 {
		w = d
		goto h
	}
	P = 8538524
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[15]))
	Q = 0
	aK = Fn10008(m, aJ, Q, P, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aM&64 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	R = aN - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto b
	}
	Fn9443(m, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 108
	ai = Fn9565(m, ah, 9291185, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == -1 {
		goto b
	}
	i = 0
	goto m
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ac&1 != 0 {
		goto t
	}
	D = l
u:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(n == g)
	if n == g {
		o = E
		goto d
	}
	if n != 0 {
		D = n
		goto u
	}
	o = E
d:
	F = o
v:
	if F == 0 {
		goto s
	}
	goto l
t:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+288))
	t = ad
	u = A - 1
x:
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	C = base.B2i32(B == g)
	if B == g {
		o = C
		goto d
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto x
	}
	o = C
	goto d
w:
	F = 0
	goto v
a:
	return
n:
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	G = 0
	am = Fn10008(m, al, G, 8873261, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+104))
	as = Fn4830(m, aq, ar, i, 8, b+88, b+100)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
	goto c
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if j == 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if az&64 != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	J = aA - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto e
	}
	Fn9443(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L != 0 {
		goto y
	}
	N = 0
	aG = Fn10008(m, K, N, 8927051, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	aC = Fn10008(m, K, 0, 8580673, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9443(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
h:
	if w&256 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 22772768
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	T = S + 16
	U = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x != 0 {
		goto B
	}
	aV = Fn11787(m, 9215587, 7, T, U)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = aV
f:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	if aY&64 != 0 {
		goto C
	}
	W = 262
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	aZ = *(*int32)(unsafe.Add(a, _consts[17]))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+188))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn10040(m, a0, a1, b+72, b+56)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a3&64 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	X = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+229)))
	if a7&1 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	if ba != 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	bc = Fn11298(m, 25547320, bb, 4, b+112)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
j:
	be = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = be
	goto b
q:
	if d&64 == 0 {
		k = d
		goto g
	}
	if d&8 == 0 {
		k = d
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI != 3 {
		k = d
		goto g
	}
	O = d&-97 | 32
	*(*uint16)(unsafe.Add(a, uint32(h)+228)) = uint16(O)
	k = O
g:
	if k&128 != 0 {
		w = k
		goto h
	}
	P = 8538452
	goto r
z:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = aP + 1
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	y = Fn11788(m, 9215587, 7, T, U, x+16, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aS&64 != 0 {
		c = y
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	V = aT - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		c = y
		goto f
	}
	Fn9443(m, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = y
	goto f
C:
	W = 6
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+228)))
	a9 = a8&65407 | w&128
	*(*uint16)(unsafe.Add(a, uint32(Y)+228)) = uint16(a9)
	goto j
}
func Fn5207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ac, c, ad, ae, af, u, ag, ah, v, ai, aj, b, ak, al, am, an int32
	var ao, ap, i, w, aq, x, ar, as, at, j, y, z, k, au, A, av int32
	var aw, ax, d, ay, az, B, aA, l, aB, C, aC, aD, aE, aF, aG, aH int32
	var f, e, n, D, E, F, aI, G, H, I, J, K, o, L, N, O int32
	var P, aJ, Q, p, R, aK, aL, aM, aN, S, aO, aP, aQ, aR, aS, T int32
	var aT, q, aU, aV, aW, U, r, aX, V, aY, W, aZ, a0, a1, s, g int32
	var X, a2, a3, a4, a5, a6, a7, a8, a9, Y, ba, Z, bb, bc, aa, bd int32
	var be, bf, bg, h, bh, t, bi, ab, bj, bk int32
	var bl, bm, bn int64
	_ = al
	ac = m.G0
	c = ac - 4128
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	af = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	if ae == 8 {
		goto k
	}
	u = 0
l:
	ag = Fn9566(m, ad, u, 9069318, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == -1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if ai == 8 {
		goto m
	}
n:
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	al = Fn9987(m, ak, 8413250, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 4128
	return
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if i&1 == 0 {
		g = i
		goto c
	}
	if i&2 != 0 {
		goto p
	}
	aD = Fn5451(m, b, 9352158, 14)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD < 0 {
		goto q
	}
	aF = Fn5449(m, b, c+32, 4095, c+28)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF < 0 {
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if aH != 42 {
		goto d
	}
	f = c + 32 | 1
g:
	e = f + 1
	n = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	D = n & 255
	if D == 32 {
		f = e
		goto g
	}
	if 4294967290 < uint32(n-14) {
		f = e
		goto g
	}
	E = 1
	switch D - 43 {
	case 0:
		F = E
		goto h
	default:
	case 2:
		goto r
	}
	G = e - 1
	H = n
	I = E
s:
	J = 0
	K = H - 48
	if uint32(K) <= 9 {
		goto t
	}
	p = J
u:
	if I != 0 {
		goto v
	}
	R = p
w:
	if R < 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aK == 0 {
		goto x
	}
	aO = Fn11261(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	aQ = Fn5206(m, l0, l1, b, c+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn5551(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(T)
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	q = aT & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(q)
	if aQ < T {
		r = q
		goto i
	}
	g = q
c:
	if g&2 != 0 {
		goto y
	}
z:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bh != 10 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if ab&65280 != 0 {
		goto B
	}
C:
	Fn11805(m, c+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
k:
	u = l0 + 16
	goto l
a:
	return
D:
	an = Fn5550(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 0 <= an {
		goto o
	}
	Fn5017(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto f
m:
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	b = *(*int32)(unsafe.Add(a, uint32(aj-8)))
	if b != 0 {
		goto D
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if w != 0 {
		goto E
	}
F:
	Fn11750(m, b+136, 14)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	at = *(*int32)(unsafe.Add(a, uint32(b)+140))
	j = at
	y = as
G:
	z = j + y
	bl = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(z)+6)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[23]))
	*(*int64)(unsafe.Add(a, uint32(z))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j + 14
	k = Fn5554(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	ax = aw & 65534
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(ax)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ay != 10 {
		goto H
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if C&65280 == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aC + 1
	goto b
E:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+144))
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 14 < uint32(aq-x) {
		j = x
		y = w
		goto G
	}
	goto F
H:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if B&65280 == 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 1
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aX == 0 {
		s = r
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aY - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		s = r
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11804(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	s = a1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	g = s
	goto c
d:
	Fn5551(m, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aV)
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	U = aW & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(U)
	r = U
	goto i
h:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	G = e
	H = aI
	I = F
	goto s
r:
	F = 0
	goto h
t:
	o = G + 1
	L = K
	N = J
I:
	O = 10
	P = N*O - L
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	Q = aJ - 48
	if uint32(Q) < uint32(O) {
		o = o + 1
		L = Q
		N = P
		goto I
	}
	p = P
	goto u
v:
	R = 0 - p
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23161624
	Fn5551(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(aM)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	S = aN & -2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(S)
	g = S
	goto c
y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if X == 0 {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	a3 = Fn5451(m, b, a2, X)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 < 0 {
		goto e
	}
	a5 = Fn11261(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	a7 = Fn5206(m, l0, l1, b, c+8)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto K
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if a9 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = ba - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn11804(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
K:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aa != 0 {
		goto L
	}
M:
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
N:
	Fn5551(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	bg = bf & 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(bg)
	goto z
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23161624
	goto N
L:
	Fn9443(m, aa)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	goto M
A:
	bn = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	goto b
B:
	bj = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj + 1
	goto C
}
func Fn5365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, aV, b, P, aW, o, aX, aY, Q, R, aZ, p, q, a0, a1, S int32
	var a2, a3, r, a4, a5, T, U, a6, V, d, W, X, Y, a7, g, Z int32
	var a8, h, aa, a9, f, ab, ac, ba, bb, e, ad, bc, bd, c, ae, af int32
	var ag, s, t, ah, be, ai, bf, aj, u, ak, v, bg, bh, bi, bj, w int32
	var al, bk, bl, am, an, ao, x, y, ap, bm, aq, bn, ar, z, as, A int32
	var bo, bp, bq, br, B, at, bs, au, bt, bu, C, av, aw, ax, D, E int32
	var ay, bv, az, bw, aA, F, aB, G, aC, bx, H, aD, aE, aF, I, J int32
	var aG, by, aH, bz, aI, K, aJ, L, bA, aK, bB, bC, bD, aL, aM, aN int32
	var aO, N, aP, O, aQ, bE, aR, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, aS, aT, j, k, l, n, bS, aU int32
	i = 0
	aV = m.G0
	b = aV - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(P-5) <= 4294967293 {
		goto n
	}
	o = l0 + 48
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aX == 6 {
		goto o
	}
	Q = 1
	R = Fn9547(m, o, Q)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if R == 0 {
		aS = o
		aT = Q
		goto d
	}
	p = R
p:
	q = l0 - -64
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a0 == 4 {
		goto q
	}
	S = 2
	a2 = Fn9553(m, q, b, S)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto e
	}
	j = q
	k = 0
	l = S
	n = 9
c:
	Fn9530(m, n, l, 0, k, j)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aU = -1
r:
	m.G0 = b + 32
	return aU
n:
	Fn9529(m, 3, 4)
	a = m.M
	aW = m.ExcPending
	if aW == 0 {
		j = i
		k = 0
		l = i
		n = 1
		goto c
	}
a:
	return 0
d:
	j = aS
	k = 4
	l = aT
	n = 9
	goto c
o:
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	p = aY
	goto p
e:
	r = l0 + 80
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if a4 == 6 {
		goto s
	}
	T = 3
	U = Fn9547(m, r, T)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if U == 0 {
		aS = r
		aT = T
		goto d
	}
	V = U
t:
	d = b + 4
	if P == 3 {
		g = 0
		goto f
	}
	W = l0 + 96
	X = 7
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if Y != X {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	g = a7
f:
	Z = 0
	a8 = m.G0
	h = a8 - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = -4294967296
	if g == Z {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aa == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	f = a9
	ab = Z
	ac = aa
v:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ba&4 != 0 {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)+20))
	e = bb
	ad = f + 24
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch bc {
	case 0:
		goto b
	default:
		c = f
	case 10:
		goto y
	}
z:
	if e != 0 {
		goto A
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bu != 6 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if av == 7 {
		goto B
	}
	H = C
	aD = av
C:
	if aD == 6 {
		goto D
	}
	aK = H
E:
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 16
	Fn8929(m, 0, 2, 9264259, h)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
b:
	aL = ac - 1
	if aL != 0 {
		f = ad
		ab = e
		ac = aL
		goto v
	}
g:
	m.G0 = h + 32
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aO = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aO <= N {
		goto F
	}
	aP = aO
G:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O < 0 {
		goto H
	}
	aQ = 5
I:
	Fn5445(m, b+16, aM+(aN+(aP+aQ)), 9108251, 7)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	aR = 16
	bF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	Fn5485(m, b+aR, p+aR, bF, l1, l4)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn5481(m, b+16, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn5484(m, b+16, V)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if aM == 1 {
		goto J
	}
K:
	if aN != 0 {
		goto L
	}
M:
	if 0 <= O {
		goto N
	}
O:
	if 0 <= N {
		goto P
	}
h:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bR
	aU = 0
	goto r
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	goto e
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	V = a5
	goto t
u:
	if Y == 1 {
		g = 0
		goto f
	}
	j = W
	k = X
	l = 4
	n = 9
	goto c
w:
	e = ab
	ad = f + 16
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	c = bd + 8
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ae == 8 {
		goto Q
	}
	am = ae
R:
	if am != 4 {
		goto i
	}
	an = e + 16
	ao = 9064079
	if an == ao {
		goto S
	}
	x = an
	y = ao
	ap = 4
T:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[24]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[24]))))
	if aq == ar {
		goto U
	}
	A = aq - ar
j:
	if A != 0 {
		goto i
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bo == 4 {
		goto V
	}
	bq = Fn11642(m, c, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	B = bq
W:
	if 256 <= uint32(B) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	goto b
i:
	au = 16
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e + au
	Fn8929(m, 0, 2, 9264259, h+au)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
Q:
	af = e + 16
	ag = 9111063
	if af == ag {
		goto Y
	}
	s = af
	t = ag
	ah = 8
Z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[24]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[24]))))
	if ai == aj {
		goto aa
	}
	v = ai - aj
k:
	if v == 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = bl
	goto R
Y:
	v = 0
	goto k
ac:
	v = 0
	goto k
aa:
	u = 1
	ak = ah - u
	if ak != 0 {
		s = s + u
		t = t + u
		ah = ak
		goto Z
	}
	goto ac
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bg == 4 {
		goto ad
	}
	bi = Fn11642(m, c, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	w = bi
ae:
	if w < 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	goto b
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bh
	goto ae
af:
	al = 0
	Fn8929(m, al, 2, 9213714, al)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
S:
	A = 0
	goto j
ag:
	A = 0
	goto j
U:
	z = 1
	as = ap - z
	if as != 0 {
		x = x + z
		y = y + z
		ap = as
		goto T
	}
	goto ag
V:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	B = bp
	goto W
X:
	at = 0
	Fn8929(m, at, 2, 9177021, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
ah:
	bD = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bD)
	goto b
ai:
	bC = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bC)
	goto b
B:
	aw = C + 16
	ax = 9118497
	if aw == ax {
		goto aj
	}
	D = aw
	E = ax
	ay = 7
ak:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[24]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[24]))))
	if az == aA {
		goto al
	}
	G = az - aA
l:
	if G == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	H = aC
	aD = bx
	goto C
aj:
	G = 0
	goto l
am:
	G = 0
	goto l
al:
	F = 1
	aB = ay - F
	if aB != 0 {
		D = D + F
		E = E + F
		ay = aB
		goto ak
	}
	goto am
D:
	aE = H + 16
	aF = 9079719
	if aE == aF {
		goto an
	}
	I = aE
	J = aF
	aG = 6
ao:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[24]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[24]))))
	if aH == aI {
		goto ap
	}
	L = aH - aI
m:
	if L == 0 {
		goto ah
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = bA
	goto E
an:
	L = 0
	goto m
aq:
	L = 0
	goto m
ap:
	K = 1
	aJ = aG - K
	if aJ != 0 {
		I = I + K
		J = J + K
		aG = aJ
		goto ao
	}
	goto aq
F:
	aP = 2
	goto G
H:
	aQ = 3
	goto I
J:
	Fn5446(m, b+16, 9118497, 7)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto K
L:
	Fn5446(m, b+16, 9079719, 6)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto M
N:
	Fn5446(m, b+16, 9111063, 8)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	Fn5481(m, b+16, O)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto O
P:
	Fn5446(m, b+16, 9064079, 4)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn5481(m, b+16, N)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn5521(m *base.Module, l0 int32) int32 {
	a := m.M
	var bQ, b, bR, bS, F, T, G, bT, bU, U, V, bV, aK, bW, W, X int32
	var bX, aL, Y, r, k, l, bY, aM, bZ, Z, aa, b0, aN, aO, b1, ab int32
	var ac, b2, aP, s, b3, ad, b4, b5, aQ, H, aR, t, I, J, u, b6 int32
	var aS, b7, ae, af, b8, aT, b9, ag, ah, ca, aU, Q, aV, v, g, cb int32
	var aW, aX, cc, aY, cd, ce, aZ, c, cf, cg, n, a0, e, w, ch, a1 int32
	var ci, ai, aj, cj, a2, ck, ak, al, cl, a3, h, a4, cm, cn, am, an int32
	var co, a5, ao, ap, cp, a6, x, y, K, L, z, cq, a7, cr, aq, ar int32
	var cs, a8, ct, as, at, cu, a9, R, ba, A, i, bb, cv, bc, cw, cx int32
	var bd, be, cy, bf, cz, cA, bg, cB, cC, bh, cD, bi, cE, cF, bj, bk int32
	var cG, bl, cH, cI, cJ, bm, N, cK, bn, bo, bp, cL, au, cM, bq, cN int32
	var cO, br, cP, bs, cQ, cR, cS, cT, bt, bu, cU, bv, cV, cW, cX, bw int32
	var O, cY, bx, by, bz, cZ, av, c0, c1, c2, c3, o, bA, f, B, c4 int32
	var bB, c5, aw, ax, c6, bC, c7, ay, az, c8, bD, j, bE, c9, da, aA int32
	var aB, db, bF, aC, aD, dc, bG, C, D, p, q, dd, bH, de, aE, aF int32
	var df, bI, bJ, dg, aG, aH, dh, bK, E, di, aI, dj, dk, bL, P, bM int32
	var dl, bN, dm, bO, dn, do, S, dp, aJ, dq, bP, dr, ds, d int32
	var dt int64
	_, _, _ = b3, c2, di
	bQ = m.G0
	b = bQ - 32
	m.G0 = b
	bR = Fn11261(m)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bR
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = F + 32
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if bT&4 != 0 {
		goto A
	}
	if G != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
q:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+20))
	l = *(*int32)(unsafe.Add(a, uint32(r+32)))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = bY & 4
	if aM == 0 {
		goto C
	}
	aO = 3
	if uint32(k) <= uint32(l) {
		H = aO
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ab = l
	ac = b1 + l<<4 + 8
D:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if b2 != 0 {
		s = ab
		goto l
	}
	aP = ab + 1
	if k != aP {
		ab = aP
		ac = ac + 16
		goto D
	}
	H = aO
i:
	aR = H
E:
	if aR != 3 {
		goto r
	}
F:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dl == 0 {
		goto s
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = dm - 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO
	if bO != 0 {
		goto s
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, dn)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if dp != 10 {
		goto G
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(l0))) = aJ
	if bP&65280 != 0 {
		goto H
	}
I:
	Fn11805(m, b+16)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
J:
	d = 0
b:
	m.G0 = b + 32
	return d
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(T))) = Y
	goto q
t:
	Y = G
	goto m
B:
	bW = *(*int32)(unsafe.Add(a, uint32(F)+16))
	W = 0
	X = bW + 8
K:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bX != 0 {
		Y = W
		goto m
	}
	aL = W + 1
	if G != aL {
		W = aL
		X = X + 24
		goto K
	}
	goto t
L:
	bU = *(*int32)(unsafe.Add(a, uint32(F)+16))
	U = 0
	V = bU + 8
M:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bV != 0 {
		Y = U
		goto m
	}
	aK = U + 1
	if G != aK {
		U = aK
		V = V + 16
		goto M
	}
	goto t
A:
	if G != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	goto q
l:
	b3 = base.B2i32(uint32(k) <= uint32(s))
	if uint32(k) <= uint32(s) {
		goto N
	}
	ad = 2
O:
	if aM != 0 {
		H = ad
		goto i
	}
	if uint32(k) <= uint32(s) {
		H = ad
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+s*24)+20))
	if b5 != 0 {
		goto P
	}
	aQ = 2
Q:
	H = aQ
	goto i
C:
	if uint32(k) <= uint32(l) {
		s = l
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Z = l
	aa = bZ + l*24 + 8
R:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if b0 != 0 {
		s = Z
		goto l
	}
	aN = Z + 1
	if k != aN {
		Z = aN
		aa = aa + 24
		goto R
	}
	aR = 3
	goto E
N:
	ad = 3
	goto O
P:
	aQ = 1
	goto Q
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aS = b6 & 4
	if aS != 0 {
		goto S
	}
	if uint32(J) <= uint32(u) {
		v = I
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ag = u
	ah = b9 + u*24 + 8
T:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ca != 0 {
		Q = ag
		goto u
	}
	aU = ag + 1
	if J != aU {
		ag = aU
		ah = ah + 24
		goto T
	}
	v = I
c:
	g = v
U:
	if g == 0 {
		goto V
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch aZ - 6 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		bw = aZ
	}
Y:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if bw&255 != 10 {
		goto Z
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	cZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	if bz&65280 == 0 {
		goto v
	}
	av = by
aa:
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c0 + 1
v:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c2 = Fn11308(m, c1, b)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = o + 32
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	B = *(*int32)(unsafe.Add(a, uint32(bA)))
	c4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bB = c4 & 4
	if bB != 0 {
		goto ab
	}
	if uint32(f) <= uint32(B) {
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ay = B
	az = c7 + B*24 + 8
ac:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if c8 != 0 {
		j = ay
		goto w
	}
	bD = ay + 1
	if f != bD {
		ay = bD
		az = az + 24
		goto ac
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(D)+20))
	q = *(*int32)(unsafe.Add(a, uint32(D+32)))
	dd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bH = dd & 4
	if bH == 0 {
		goto ad
	}
	bJ = 3
	if uint32(p) <= uint32(q) {
		P = bJ
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aG = q
	aH = dg + q<<4 + 8
ae:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if dh != 0 {
		E = aG
		goto n
	}
	bK = aG + 1
	if p != bK {
		aG = bK
		aH = aH + 16
		goto ae
	}
	P = bJ
k:
	bM = P
af:
	if bM != 3 {
		goto r
	}
	goto F
u:
	if uint32(J) <= uint32(Q) {
		v = I
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aS != 0 {
		goto ag
	}
	v = aV + Q*24
	goto c
S:
	if uint32(J) <= uint32(u) {
		v = I
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ae = u
	af = b7 + u<<4 + 8
ah:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if b8 != 0 {
		Q = ae
		goto u
	}
	aT = ae + 1
	if J != aT {
		ae = aT
		af = af + 16
		goto ah
	}
	v = I
	goto c
ag:
	g = aV + Q<<4
	goto U
V:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cb == 0 {
		goto ai
	}
	aW = -1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cc - 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	if aY != 0 {
		d = aW
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cd)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d = aW
	goto b
ai:
	d = -1
	goto b
X:
	cR = Fn5521(m, g)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto aj
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	bw = cX
	goto Y
W:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cf&64 == 0 {
		goto ak
	}
al:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = n + 32
	e = *(*int32)(unsafe.Add(a, uint32(n)+20))
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = ch & 4
	if a1 != 0 {
		goto am
	}
	if uint32(e) <= uint32(w) {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ak = w
	al = ck + w*24 + 8
an:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cl != 0 {
		h = ak
		goto x
	}
	a3 = ak + 1
	if e != a3 {
		ak = a3
		al = al + 24
		goto an
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(y)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y+32)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a7 = cq & 4
	if a7 != 0 {
		goto ao
	}
	if uint32(L) <= uint32(z) {
		A = K
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)+16))
	as = z
	at = ct + z*24 + 8
ap:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cu != 0 {
		R = as
		goto y
	}
	a9 = as + 1
	if L != a9 {
		as = a9
		at = at + 24
		goto ap
	}
	A = K
f:
	i = A
aq:
	if i == 0 {
		goto ar
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bg == 7 {
		goto as
	}
	bm = bg
at:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if bm&255 != 10 {
		goto au
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bp
	cL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	if bp&65280 == 0 {
		goto z
	}
	au = bo
av:
	cM = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cM + 1
z:
	bq = 16
	cN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9584(m, b+bq, c+bq, cN, b)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br&64 != 0 {
		goto j
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	bs = cP - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto j
	}
	if br&128 != 0 {
		goto aw
	}
	Fn9443(m, c)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto j
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
	goto al
x:
	if uint32(e) <= uint32(h) {
		goto e
	}
	a4 = e - 1
	if a1 != 0 {
		goto ax
	}
	if h == a4 {
		x = e
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ao = cn + h*24 + 32
	ap = h + 1
ay:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if cp == 0 {
		goto az
	}
	x = ap
g:
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	goto e
am:
	if uint32(e) <= uint32(w) {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = w
	aj = ci + w<<4 + 8
aA:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if cj != 0 {
		h = ai
		goto x
	}
	a2 = ai + 1
	if e != a2 {
		ai = a2
		aj = aj + 16
		goto aA
	}
	goto e
aB:
	am = cm + h<<4 + 24
	an = h + 1
aC:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if co == 0 {
		goto aD
	}
	x = an
	goto g
ax:
	if h == a4 {
		x = e
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	goto aB
aD:
	a5 = an + 1
	if a5 != e {
		am = am + 16
		an = a5
		goto aC
	}
	x = e
	goto g
az:
	a6 = ap + 1
	if a6 != e {
		ao = ao + 24
		ap = a6
		goto ay
	}
	x = e
	goto g
y:
	if uint32(L) <= uint32(R) {
		A = K
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if a7 != 0 {
		goto aE
	}
	A = ba + R*24
	goto f
ao:
	if uint32(L) <= uint32(z) {
		A = K
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aq = z
	ar = cr + z<<4 + 8
aF:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cs != 0 {
		R = aq
		goto y
	}
	a8 = aq + 1
	if L != a8 {
		aq = a8
		ar = ar + 16
		goto aF
	}
	A = K
	goto f
aE:
	i = ba + R<<4
	goto aq
ar:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bb&64 != 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = cv - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto o
	}
	if bb&128 != 0 {
		goto aG
	}
	Fn9443(m, c)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
o:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cx == 0 {
		goto aH
	}
	bd = -1
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cy - 1
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	if bf != 0 {
		d = bd
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cz)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	d = bd
	goto b
aG:
	Fn28045(m, c)
	a = m.M
	goto o
aH:
	d = -1
	goto b
as:
	cB = Fn5521(m, i)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB == 0 {
		cJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
		bm = cJ
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bh&64 != 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = cD - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	if bh&128 != 0 {
		goto aI
	}
	Fn9443(m, c)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
p:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cF == 0 {
		goto aJ
	}
	bj = -1
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cG = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = cG - 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	if bl != 0 {
		d = bj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	d = bj
	goto b
aI:
	Fn28045(m, c)
	a = m.M
	goto p
aJ:
	d = -1
	goto b
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	cK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	if bn&65280 != 0 {
		au = N
		goto av
	}
	goto z
aw:
	Fn28045(m, c)
	a = m.M
	goto j
aj:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if cT == 0 {
		goto aK
	}
	bt = -1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = cU - 1
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	if bv != 0 {
		d = bt
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, cV)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	d = bt
	goto b
aK:
	d = -1
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cY
	if bx&65280 != 0 {
		av = O
		goto aa
	}
	goto v
w:
	if uint32(f) <= uint32(j) {
		goto d
	}
	bE = f - 1
	if bB != 0 {
		goto aL
	}
	if j == bE {
		C = f
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aC = da + j*24 + 32
	aD = j + 1
aM:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if dc == 0 {
		goto aN
	}
	C = aD
h:
	*(*int32)(unsafe.Add(a, uint32(bA))) = C
	goto d
ab:
	if uint32(f) <= uint32(B) {
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aw = B
	ax = c5 + B<<4 + 8
aO:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c6 != 0 {
		j = aw
		goto w
	}
	bC = aw + 1
	if f != bC {
		aw = bC
		ax = ax + 16
		goto aO
	}
	goto d
aP:
	aA = c9 + j<<4 + 24
	aB = j + 1
aQ:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if db == 0 {
		goto aR
	}
	C = aB
	goto h
aL:
	if j == bE {
		C = f
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	goto aP
aR:
	bF = aB + 1
	if bF != f {
		aA = aA + 16
		aB = bF
		goto aQ
	}
	C = f
	goto h
aN:
	bG = aD + 1
	if bG != f {
		aC = aC + 24
		aD = bG
		goto aM
	}
	C = f
	goto h
n:
	di = base.B2i32(uint32(p) <= uint32(E))
	if uint32(p) <= uint32(E) {
		goto aS
	}
	aI = 2
aT:
	if bH != 0 {
		P = aI
		goto k
	}
	if uint32(p) <= uint32(E) {
		P = aI
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+E*24)+20))
	if dk != 0 {
		goto aU
	}
	bL = 2
aV:
	P = bL
	goto k
ad:
	if uint32(p) <= uint32(q) {
		E = q
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(D)+16))
	aE = q
	aF = de + q*24 + 8
aW:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if df != 0 {
		E = aE
		goto n
	}
	bI = aE + 1
	if p != bI {
		aE = bI
		aF = aF + 24
		goto aW
	}
	bM = 3
	goto af
aS:
	aI = 3
	goto aT
aU:
	bL = 1
	goto aV
G:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	goto J
H:
	dr = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dr + 1
	goto I
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, ag, b, h, c, x, ah, ai, y, aj, z, ak, al, am, an, ao int32
	var ap, q, A, aq, B, C, D, E, F, ar, as, G, H, at, au, av int32
	var I, J, K, i, r, d, aw, ax, ay, az, aA, L, aB, N, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, f, e, aL, O, aM, s, t, P, Q int32
	var R, j, S, k, T, aN, aO, aP, aQ, aR, aS, U, aT, aU, l, aV int32
	var aW, n, aX, V, W, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, u, ba, o, bb, bc, X, Y, bd, Z, be, bf, bg, bh, g, aa int32
	var bi, bj, v, w, ab, bk, bl, bm, ac, ad, ae, af, bn int32
	var bo, bp int64
	_, _, _, _ = ao, aI, aP, a7
	p = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if c == p {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&64 != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	at = Fn9565(m, q, 8745614, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == -1 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = 0
	J = av
	K = I
	i = I
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J&16 != 0 {
		goto n
	}
	if r == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	f = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == e {
		goto h
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aL&1 != 0 {
		goto p
	}
	R = f
q:
	j = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = base.B2i32(j == e)
	if j == e {
		k = S
		goto e
	}
	if j != 0 {
		R = j
		goto q
	}
	k = S
e:
	T = k
r:
	if T != 0 {
		goto h
	}
	if l2 == 0 {
		goto s
	}
t:
	aO = *(*int32)(unsafe.Add(a, _consts[25]))
	aP = Fn9987(m, aO, 8676905, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
j:
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	if x != 0 {
		goto u
	}
v:
	y = 0
	Fn11878(m, y, 8491231, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	if ah == ai {
		goto b
	}
	goto v
a:
	return
k:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	an = *(*int32)(unsafe.Add(a, _consts[25]))
	ao = Fn10008(m, an, 0, 9257783, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
i:
	Fn9530(m, ac, ad, 0, ae, af)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto b
l:
	if q == 0 {
		goto w
	}
	C = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D != 8 {
		goto x
	}
	E = C
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	F = q - 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ar&8 != 0 {
		goto z
	}
	G = 0
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		goto B
	}
	H = 0
C:
	J = z
	K = F
	i = H
	goto m
w:
	A = 1
	Fn9529(m, A, -1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = 0
	ac = A
	ad = B
	ae = B
	af = p
	goto i
x:
	if D == 1 {
		E = 0
		goto y
	}
	ac = 9
	ad = 1
	ae = 19
	af = C
	goto i
z:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	G = as
	goto A
B:
	H = l0 - -64
	goto C
c:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if a9&4 == 0 {
		goto D
	}
	u = Fn9474(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	base.MemoryCopy(m, u, c, int32(156))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if bb&64 == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	X = u
G:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y != 0 {
		goto H
	}
	Z = 0
I:
	be = *(*int32)(unsafe.Add(a, uint32(h-12)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10039(m, X, Z, be, b+56, K, i, bf, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bh != 10 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 1 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa - 1
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	bk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	if ab&65280 == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bl + 1
d:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bm
	bp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bp
	goto b
n:
	if r == 0 {
		goto c
	}
	d = Fn10026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	Fn11872(m, 8192, 8601098, b+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L&64 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	N = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto f
	}
	if L&128 != 0 {
		goto K
	}
	Fn9443(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	aD = *(*int32)(unsafe.Add(a, _consts[18]))
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto c
K:
	Fn28045(m, d)
	a = m.M
	goto f
o:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	aH = *(*int32)(unsafe.Add(a, _consts[25]))
	aI = Fn10008(m, aH, 0, 8491288, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
h:
	aR = *(*int32)(unsafe.Add(a, _consts[26]))
	if f != aR {
		goto c
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h-24))))
	if aS == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h-32)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if U == aU {
		goto c
	}
	l = U + 48
	aV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW + 48
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	V = 8388608
	W = aX & V
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if W != aY&V {
		goto g
	}
	if W != 0 {
		goto L
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+68))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if a3 == a4 {
		goto c
	}
g:
	if l2 == 0 {
		goto M
	}
N:
	a6 = *(*int32)(unsafe.Add(a, _consts[25]))
	a7 = Fn9987(m, a6, 8804598, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if O == 0 {
		goto O
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)+288))
	s = aM
	t = O - 1
P:
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = base.B2i32(P == e)
	if P == e {
		k = Q
		goto e
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto P
	}
	k = Q
	goto e
O:
	T = 0
	goto r
s:
	Fn9443(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto t
L:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aZ != a0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a1 == a2 {
		goto c
	}
	goto g
M:
	Fn9443(m, i)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto N
D:
	X = c
	goto G
E:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bc + 1
	goto F
H:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = bd
	goto I
J:
	bo = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bo
	Fn9486(m, g)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, s, k, z, ac, ad, A, ae, B, af, ag, ah, ai, aj, ak int32
	var al, am, an, f, ao, ap, C, aq, D, ar, as, g, at, au, E, av int32
	var F, aw, ax, n, ay, c, az, d, aA, aB, aC, aD, aE, e, aF, aG int32
	var G, aH, H, aI, aJ, I, aK, aL, aM, J, aN, h, aO, aP, t, aQ int32
	var aR, K, aS, o, aT, l, aU, L, aV, aW, aX, u, aY, aZ, N, a0 int32
	var v, a1, w, p, O, i, a2, P, a3, x, y, Q, R, S, q, T int32
	var r, U, j, a4, a5, V, a6, W, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, X, Y, Z, aa, bh int32
	var bi, bj, bk int64
	_, _, _ = aD, a9, bf
	ab = m.G0
	b = ab - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if k == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if B == 0 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if af&16 == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	ah = Fn9561(m, ag, 8389974, b - -64)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto q
	}
	g = Fn10026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn11872(m, 8192, 8910652, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	F = av - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto d
	}
	if E&128 != 0 {
		goto r
	}
	Fn9443(m, g)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, _consts[18]))
	if ax != 0 {
		goto b
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(s-12)))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	az = m.G0
	d = az - 32
	m.G0 = d
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	if aA&16 != 0 {
		goto j
	}
	aB = Fn9570(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto j
	}
c:
	m.G0 = d + 32
b:
	m.G0 = b + 80
	return
p:
	z = *(*int32)(unsafe.Add(a, _consts[18]))
	if z != 0 {
		goto s
	}
t:
	A = 0
	Fn11878(m, A, 8491231, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ad = *(*int32)(unsafe.Add(a, _consts[25]))
	if ac == ad {
		goto b
	}
	goto t
a:
	return
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ != 2 {
		goto u
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a1 != 8 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = s - 12
	i = *(*int32)(unsafe.Add(a, uint32(O)))
	if p == i {
		goto k
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if a2&1 != 0 {
		goto w
	}
	S = p
x:
	q = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = base.B2i32(q == i)
	if q == i {
		r = T
		goto e
	}
	if q != 0 {
		S = q
		goto x
	}
	r = T
e:
	U = r
y:
	if U != 0 {
		goto k
	}
	j = Fn10026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11872(m, 8192, 8911809, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if V&64 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	W = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto f
	}
	if V&128 != 0 {
		goto z
	}
	Fn9443(m, j)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a8 != 0 {
		goto b
	}
k:
	a9 = 25638380
	ba = *(*int32)(unsafe.Add(a, _consts[27]))
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, _consts[27])) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+20))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	bf = m.T0[be].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, bc, l0 - -64, k+8)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = ba
	goto b
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 72
	ak = Fn9565(m, aj, 8389329, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	switch an - 1 {
	case 0, 7:
		goto i
	default:
	}
	f = Fn10026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11872(m, 8192, 8910703, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&64 != 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	D = aq - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto g
	}
	if C&128 != 0 {
		goto A
	}
	Fn9443(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
g:
	as = *(*int32)(unsafe.Add(a, _consts[18]))
	if as == 0 {
		goto i
	}
	goto b
A:
	Fn28045(m, f)
	a = m.M
	goto g
r:
	Fn28045(m, g)
	a = m.M
	goto d
j:
	aD = 25638380
	aE = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = n
	e = Fn11586(m, n, ay, 1, d+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = aE
	if e == 0 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aG != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if aI&33554431 == 0 {
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ
	bi = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	I = d + 16
	aK = Fn10072(m, H, I, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		h = I
		goto l
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aM == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aN - 1
	goto c
B:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
	goto C
l:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aO == 0 {
		u = e
		goto m
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aP == 10 {
		goto E
	}
	o = e
F:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int64)(unsafe.Add(a, uint32(h)+4))
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = bj
	l = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	L = aU - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L == 0 {
		goto G
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aW&-1008 != 0 {
		goto c
	}
	Fn11215(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto c
D:
	h = c
	goto l
n:
	goto c
m:
	bk = *(*int64)(unsafe.Add(a, uint32(h)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aY
	*(*int64)(unsafe.Add(a, uint32(u))) = bk
	goto n
E:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if aQ != 0 {
		goto H
	}
	K = t + 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if aS == 0 {
		u = K
		goto m
	}
	o = K
	goto F
H:
	Fn10108(m, e, h, 2, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto c
G:
	Fn11804(m, l)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto n
o:
	Fn9530(m, X, Y, 0, aa, Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto b
u:
	N = 2
	Fn9529(m, N, N)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = 0
	X = 1
	Y = v
	Z = v
	aa = v
	goto o
v:
	X = 9
	Y = 1
	Z = l0 + 48
	aa = 18
	goto o
w:
	P = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if P == 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+288))
	x = a3
	y = P - 1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	R = base.B2i32(Q == i)
	if Q == i {
		r = R
		goto e
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto J
	}
	r = R
	goto e
I:
	U = 0
	goto y
z:
	Fn28045(m, j)
	a = m.M
	goto f
}
func Fn8847(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, b, c, aa, ab, ac, d, ad, H, r, e, f, ae, I, af, ag int32
	var ah, ai, t, u, g, h, aj, J, ak, al, am, an, ao, ap, aq, v int32
	var K, w, i, j, ar, L, as, at, au, av, x, N, y, k, l, aw int32
	var O, ax, ay, az, aA, z, P, A, n, o, aB, Q, aC, aD, aE, aF int32
	var B, R, C, p, q, aG, S, aH, aI, aJ, aK, D, T, U, E, V int32
	var F, W, aL, aM, aN, aO, aP, aQ, X, aR, aS, aT, aU, aV, aW, aX int32
	var G, aY, aZ, Y, a0, a1, s int32
	_ = a0
	Z = m.G0
	b = Z - 16
	m.G0 = b
	c = Fn9271(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	d = m.T0[ac].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if r != 0 {
		goto d
	}
	t = H
e:
	u = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if u == 0 {
		goto f
	}
	g = Fn28022(m, u)
	a = m.M
	h = Fn9490(m, g&-8+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	J = h + 16
	if g != 0 {
		goto g
	}
h:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(g+J))) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn9273(m, c, 8703260, 8449478, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an == 0 {
		goto i
	}
j:
	Fn11805(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = aq
	K = 1
k:
	w = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if w != 0 {
		goto l
	}
	x = v
	N = K
m:
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if y != 0 {
		goto n
	}
	z = x
	P = N
o:
	A = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if A != 0 {
		goto p
	}
	B = z
	R = P
q:
	C = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if C != 0 {
		goto r
	}
	D = B
	T = R
s:
	U = *(*int32)(unsafe.Add(a, uint32(D)+48))
	if U == 0 {
		goto t
	}
	V = U
u:
	F = 1
	if V == F {
		goto v
	}
	W = 2
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	Fn9273(m, c, 8703260, 8610319, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn9273(m, c, 8703260, 8825003, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+48))
	if aO == 2 {
		goto x
	}
c:
	Fn9270(m, d, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aR - 1
	aS = Fn9282(m, d, 121, 0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		s = F
		goto b
	}
	aU = Fn9283(m, d, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU < 0 {
		s = F
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW)+4)) = uint8(aX)
	G = 0
	Fn9270(m, d, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	if Y == 0 {
		s = G
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(Y)
	a0 = Fn9243(m, d, 4, 0, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	s = G
b:
	m.G0 = b + 16
	return s
a:
	return 0
d:
	e = Fn28022(m, r)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	I = f + 16
	if e != 0 {
		goto y
	}
z:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(e+I))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn9273(m, c, 8703260, 8721127, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = ai
	goto e
y:
	base.MemoryCopy(m, I, r, e)
	goto z
f:
	v = t
	K = base.B2i32(r != 0)
	goto k
g:
	base.MemoryCopy(m, J, u, g)
	goto h
i:
	Fn9273(m, c, 8703260, 8721127, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
l:
	i = Fn28022(m, w)
	a = m.M
	j = Fn9490(m, i&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	L = j + 16
	if i != 0 {
		goto A
	}
B:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(i+L))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn9273(m, c, 8703260, 8831175, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = av
	N = 1
	goto m
A:
	base.MemoryCopy(m, L, w, i)
	goto B
n:
	k = Fn28022(m, y)
	a = m.M
	l = Fn9490(m, k&-8+24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	O = l + 16
	if k != 0 {
		goto C
	}
D:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn9273(m, c, 8703260, 8738684, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aA
	P = 1
	goto o
C:
	base.MemoryCopy(m, O, y, k)
	goto D
p:
	n = Fn28022(m, A)
	a = m.M
	o = Fn9490(m, n&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 94489280513
	Q = o + 16
	if n != 0 {
		goto E
	}
F:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(n+Q))) = uint8(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn9273(m, c, 8703260, 8801014, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = aF
	R = 1
	goto q
E:
	base.MemoryCopy(m, Q, A, n)
	goto F
r:
	p = Fn28022(m, C)
	a = m.M
	q = Fn9490(m, p&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	S = q + 16
	if p != 0 {
		goto G
	}
H:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(p+S))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn9273(m, c, 8703260, 8520015, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = aK
	T = 1
	goto s
G:
	base.MemoryCopy(m, S, C, p)
	goto H
t:
	if T != 0 {
		goto I
	}
	E = 2
J:
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = E
	V = E
	goto u
I:
	E = 1
	goto J
v:
	W = 3
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Fn9273(m, c, 8703260, 8922823, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10079(m *base.Module, l0 int32) {
	a := m.M
	var c, ad, u, j, ae, af, e, ag, v, ah, ai, aj, w, x, y, o int32
	var ak, p, al, am, b, z, an, ao, ap, f, aq, A, B, C, ar, q int32
	var D, as, k, at, E, au, av, aw, g, ax, F, G, H, ay, r, I int32
	var az, l, aA, J, aB, aC, aD, h, aE, K, L, N, aF, s, O, aG int32
	var n, aH, P, Q, t, aI, aJ, R, aK, S, aL, aM, aN, aO, aP, aQ int32
	var aR, T, aS, U, V, i, aT, W, aU, X, aV, aW, Y, aX, aY, d int32
	var Z, aZ, aa, ab, a0, a1, a2, ac, a3, a4, a5, a6 int32
	var a7, a8, a9, ba int64
	_, _, _ = aY, a0, a4
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	u = ad + 52
	j = u & 255
	ae = *(*int32)(unsafe.Add(a, _consts[28]))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+44))
	v = j + ag + 3
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ai != 1 {
		goto j
	}
	y = v
k:
	o = y << 4
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(ak-p) < uint32(o) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = p + o
	b = p
	z = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	switch u&255 - 1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto n
	default:
	}
o:
	Q = l0 + ah
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	t = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if t&1 != 0 {
		goto p
	}
	R = t
q:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aK == 1 {
		goto r
	}
	S = 25643192
s:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn11611(m, b, R+aL<<2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+56))
	m.T0[aN].(func(*base.Module, int32, int32))(m, b, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	if aP == b {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[31])) = l0
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	if aR == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(T)+24)))
	if aS == 149 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25638744
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if U != 0 {
		goto v
	}
w:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if aX&4 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = b
	return
j:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+60))
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(w) < uint32(j) {
		goto y
	}
	x = j
z:
	y = aj + v - x
	goto k
y:
	x = w
	goto z
l:
	al = Fn10060(m, o)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		b = al
		z = 262144
		goto m
	}
a:
	return
b:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if aB&1 != 0 {
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = l0 + aD
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if aE == 0 {
		goto C
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if K&65280 == 0 {
		n = h
		goto e
	}
	if K&255 == 10 {
		goto D
	}
	s = h
E:
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aG + 1
	n = s
e:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
	P = aH
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto o
c:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if au&1 != 0 {
		goto G
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = l0 + aw
H:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ax == 0 {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if F&65280 == 0 {
		l = g
		goto f
	}
	if F&255 == 10 {
		goto J
	}
	r = g
K:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = az + 1
	l = r
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a8 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	J = aA
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto b
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	if an&1 != 0 {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = l0 + ap
N:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aq == 0 {
		goto O
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if A&65280 == 0 {
		k = f
		goto g
	}
	if A&255 == 10 {
		goto P
	}
	q = f
Q:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	as = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = as + 1
	k = q
g:
	at = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a7 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a7
	E = at
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto c
M:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = ao
	goto N
O:
	E = 1
	goto R
P:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = B + 8
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(B)+17)))
	if ar == 0 {
		k = C
		goto g
	}
	q = C
	goto Q
G:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = av
	goto H
I:
	J = 1
	goto L
J:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = G + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if ay == 0 {
		l = H
		goto f
	}
	r = H
	goto K
A:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aC
	goto B
C:
	P = 1
	goto F
D:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	N = L + 8
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+17)))
	if aF == 0 {
		n = N
		goto e
	}
	s = N
	goto E
p:
	aI = *(*int32)(unsafe.Add(a, _consts[34]))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+t)))
	R = aJ
	goto q
r:
	S = 25643196
	goto s
t:
	Fn11613(m, b, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
v:
	V = U
	i = b + 48
S:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if aT == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aU - 1
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	if X != 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
h:
	Y = V - 1
	if Y != 0 {
		V = Y
		i = i + 16
		goto S
	}
	goto w
x:
	aY = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[35]))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[35])) = Z
	ba = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, _consts[30])) = ba
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = aZ - d
	if aa == 16384 {
		goto T
	}
	ac = *(*int32)(unsafe.Add(a, _consts[36]))
	if 31 < uint32(ac) {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if aa != a3 {
		goto i
	}
	a4 = 25639492
	a5 = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a5
	*(*int32)(unsafe.Add(a, _consts[36])) = ac + 1
	*(*int32)(unsafe.Add(a, _consts[38])) = d
	return
T:
	ab = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(ab) <= 31 {
		goto U
	}
	Fn9443(m, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	return
U:
	a0 = 25639500
	a1 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a1
	*(*int32)(unsafe.Add(a, _consts[39])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[40])) = d
	return
i:
	Fn9443(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return
}
func Fn10292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, o, p, N, O, h, f, P, x, Q, s, R, S, T, b, U int32
	var V, W, y, X, Y, Z, z, aa, ab, ac, ad, ae, af, i, A, ag int32
	var ah, ai, aj, ak, al, am, an, c, ao, ap, B, aq, ar, as, C, at int32
	var au, av, aw, ax, t, u, ay, az, D, aA, E, aB, aC, j, k, F int32
	var aD, aE, aF, aG, aH, aI, G, aJ, aK, aL, aM, aN, aO, q, v, l int32
	var aP, aQ, n, aR, aS, g, aT, aU, H, I, aV, aW, r, J, aX, aY int32
	var w, aZ, a0, a1, a2, K, a3, d, e int32
	L = m.G0
	o = L - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if N == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if O != 1 {
		goto f
	}
	b = p
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if U == 4 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + y
	X = Fn11181(m, l1, y, l4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	if ad == 0 {
		i = X
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ae == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + af
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
b:
	m.G0 = o + 16
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	f = Fn9490(m, h&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	x = f + 16
	if h != 0 {
		goto n
	}
o:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(x+h))) = uint8(Q)
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if S != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	b = f
	goto k
a:
	return
n:
	base.MemoryCopy(m, x, p+16, h)
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T - 1
	goto q
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i < 0-A {
		goto r
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 6 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = aC
	k = aB
d:
	if j == 1 {
		goto h
	}
	if j == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 1
	Fn11872(m, 2, 8480649, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aI - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, _consts[18]))
	if aM == 0 {
		goto h
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aN == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + aO
	e = 0
	goto c
l:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = V
	goto g
m:
	Fn9443(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ab == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + ac
	e = 1
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	Fn11872(m, 2, 8955531, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ah == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + ai
	e = 1
	goto c
s:
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if al == 0 {
		goto v
	}
w:
	c = Fn11650(m, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ap - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&64 != 0 {
		j = u
		k = t
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	D = az - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		j = u
		k = t
		goto d
	}
	Fn9443(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	j = u
	k = t
	goto d
v:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	Fn10105(m, am, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
x:
	Fn9443(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	C = as - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
e:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if au == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + av
	e = 1
	goto c
y:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + ax
	e = 0
	goto c
h:
	q = i>>31&A + i
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(v) <= uint32(q) {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aZ & -513
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint8)(unsafe.Add(a, uint32(a0+q+16))) = uint8(k)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if a1 == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	K = l4 + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(k&255<<2)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(K))) = a3
	d = K
	e = 6
	goto c
t:
	F = 0
	Fn11878(m, F, 8480707, F)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aE == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + aF
	e = 1
	goto c
u:
	Fn9443(m, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if aK == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	d = l4 + aL
	e = 1
	goto c
z:
	l = q + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aP&64 != 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ != 1 {
		goto i
	}
	n = Fn9495(m, b, 1, l, 24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aS & -513
	r = n
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	J = q - v
	if J != 0 {
		goto B
	}
C:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+l+16))) = uint8(aY)
	goto A
i:
	g = Fn9490(m, l&-8+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aU + 1
	if H != 0 {
		goto D
	}
E:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aV&64 != 0 {
		r = g
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aW - 1
	r = g
	goto j
D:
	I = 16
	base.MemoryCopy(m, g+I, b+I, H)
	goto E
B:
	base.MemoryFill(m, r+v+16, int32(32), J)
	goto C
}
func Fn10300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, e, ae, o, C, D, af, j, l, E, F, G, H, b, p, I int32
	var ag, ah, ai, aj, q, ak, J, al, K, am, an, f, ao, ap, aq, ar int32
	var as, r, at, L, au, N, av, aw, ax, O, ay, P, az, aA, aB, aC int32
	var s, aD, Q, aE, R, aF, aG, aH, aI, g, aJ, aK, aL, aM, aN, S int32
	var aO, aP, c, h, aQ, T, aR, aS, aT, aU, t, aV, d, aW, aX, u int32
	var aY, aZ, v, a0, a1, a2, a3, a4, U, a5, w, a6, k, a7, n, a8 int32
	var x, a9, ba, y, V, bb, i, bc, W, bd, be, bf, bg, z, bh, X int32
	var bi, Y, bj, bk, bl, bm, bn, A, bo, Z, bp, aa, bq, br, bs, B int32
	var bt, ab, bu, ac, bv, bw, bx int32
	var by int64
	ad = m.G0
	e = ad - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ae
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if C == 12 {
		goto n
	}
	j = o
	l = C
o:
	E = l & 255
	if E == 7 {
		goto p
	}
	if E == 10 {
		goto q
	}
	b = j
	p = l
r:
	I = p & 255
	if I != 8 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, f, l0+ap, l0+aq, l1, l0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if at == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	N = au - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	O = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	Fn11600(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bo == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bp - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bt == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bu - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn11804(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
h:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bx + 56
n:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	j = D
	l = af
	goto o
d:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bh == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bi - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = 1
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(aQ) < 2 {
		goto t
	}
	T = Fn11286(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aS&64 != 0 {
		t = T
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT - 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aU
j:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, t, l0+aV, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	u = l0 + aX
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aY == 0 {
		k = d
		goto k
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ == 10 {
		goto u
	}
	w = d
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	k = w
k:
	by = *(*int64)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(k))) = by
	n = k
w:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ba
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if V&65280 == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
l:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	W = bc - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W == 0 {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
p:
	c = j
	goto c
q:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		c = G
		goto c
	}
	b = G
	p = H
	goto r
y:
	if uint32(p&255) <= 2 {
		goto z
	}
	Fn10294(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
s:
	if I != 6 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+ag, l0+ah, l1, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ak == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	K = al - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, am)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto b
	}
a:
	return 0
z:
	if l&255 != 10 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if az == 0 {
		goto e
	}
	aA = Fn10102(m, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aD == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aE - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	if R != 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
m:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aH&6 == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aI)+8)) = 0
	goto b
e:
	g = Fn11261(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aK != 2 {
		c = b
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	S = aN - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		c = b
		goto c
	}
	Fn11322(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto d
t:
	t = h
	goto j
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a0 != 0 {
		goto A
	}
	U = v + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a5 == 0 {
		k = U
		goto k
	}
	w = U
	goto v
A:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a3 = Fn10107(m, d, u, 2, int32(uint32(a2)>>31), e+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
	goto w
x:
	Fn11804(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ai, b, aj, ak, G, H, al, I, f, am, g, an, c, t, j, ao int32
	var J, K, ap, u, aq, ar, as, at, au, v, av, w, aw, L, ax, ay int32
	var az, aA, k, N, aB, O, aC, x, o, y, P, aD, Q, z, R, p int32
	var q, aE, S, aF, aG, T, A, U, B, r, V, aH, aI, C, aJ, aK int32
	var aL, l, aM, aN, s, aO, aP, aQ, aR, aS, W, aT, aU, d, X, Y int32
	var Z, aV, aW, e, aX, aY, aZ, a0, a1, a2, a3, a4, n, a5, a6, aa int32
	var a7, D, ab, a8, a9, h, ba, E, bb, bc, F, ac, bd, i, be, ad int32
	var bf, ae, bg, af, bh, ag, ah, bi int32
	var bj, bk int64
	ai = m.G0
	b = ai - 32
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if G != 8 {
		goto p
	}
	I = l0
q:
	f = *(*int32)(unsafe.Add(a, uint32(I)))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aj + ak&-2
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
e:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+36))
	C = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, V, 1, g)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if C == 0 {
		goto s
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if aS != 15 {
		W = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
c:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = aT
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if X != 12 {
		goto t
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if aX&1 == 0 {
		goto i
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aY == 10 {
		goto i
	}
	aZ = Fn10385(m, e, l2, b+12, l4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = aZ
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ba == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = l4 + bc
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ac&65280 == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bd + 1
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = be - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ae == 26 {
		goto v
	}
	ag = i
	ah = ae
w:
	if ah&-1008 != 0 {
		goto f
	}
	Fn11215(m, ag)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
f:
	m.G0 = b + 32
	return
k:
	Fn10322(m, l0, l1, l3, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = 0
	goto b
p:
	if G != 10 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if al != 8 {
		goto k
	}
	I = H + 8
	goto q
r:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 16 <= t {
		goto x
	}
	if 0 < t {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if k == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 2 <= uint32(N) {
		goto y
	}
	x = k
z:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+16))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(y+(P|aD)<<2)))
	if Q == -1 {
		goto A
	}
	z = Q + y
	R = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if R == o {
		B = z
		goto l
	}
	p = z
	q = R
B:
	aE = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aE != P {
		goto g
	}
	if q == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if S != aF {
		goto g
	}
	aG = Fn28009(m, q+16, o+16, S)
	a = m.M
	if aG == 0 {
		B = p
		goto l
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if T == -1 {
		goto C
	}
	A = T + y
	U = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if U != o {
		p = A
		q = U
		goto B
	}
	B = A
l:
	r = B
m:
	if r == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	d = c
	goto b
x:
	j = t + f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ao == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	if c == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J&7296 == 0 {
		d = c
		goto b
	}
	if J&128 == 0 {
		goto E
	}
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if av == 8 {
		goto G
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ay&128 != 0 {
		goto H
	}
	Fn10071(m, c, 8405036)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	d = c
	goto b
D:
	d = 0
	goto b
E:
	K = *(*int32)(unsafe.Add(a, _consts[27]))
	if K == 0 {
		goto J
	}
	u = K
K:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == aq {
		goto L
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if ar&8 == 0 {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = Fn11551(m, at, u)
	a = m.M
	v = au
n:
	if v != 0 {
		d = c
		goto b
	}
	goto F
J:
	ap = Fn10033(m)
	a = m.M
	u = ap
	goto K
L:
	v = 1
	goto n
M:
	v = 0
	goto n
G:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	if L&65280 == 0 {
		d = c
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
	d = c
	goto b
H:
	Fn10069(m, c)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto I
	}
a:
	return
y:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aB&64 == 0 {
		goto N
	}
O:
	O = Fn11286(m, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	x = O
	goto z
N:
	*(*int32)(unsafe.Add(a, uint32(k))) = N - 1
	goto O
A:
	r = 0
	goto m
C:
	r = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	goto c
s:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	l = m.T0[aL].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, V, 1, g, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l == b+16 {
		goto P
	}
	aR = *(*int32)(unsafe.Add(a, _consts[18]))
	if aR == 0 {
		W = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto c
P:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aN != 10 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if aO != 1 {
		goto c
	}
	bj = *(*int64)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(l))) = bj
	Fn9486(m, s)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto c
t:
	Y = 25638056
	if X == 15 {
		h = Y
		goto d
	}
	Z = 0
	Fn11878(m, Z, 8492228, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	h = Y
	goto d
i:
	if d == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if a1&33554431 == 0 {
		goto o
	}
	a2 = Fn10416(m, d, e, l2, b+12, l4)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = a2
	goto d
o:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if a4 != 10 {
		goto Q
	}
	if l2 == e {
		h = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	D = aa
	ab = a7 + 1
R:
	*(*int32)(unsafe.Add(a, uint32(D))) = ab
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if a8 != 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	h = e
	goto d
Q:
	n = Fn9465(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	bk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a6
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bk
	D = n
	ab = 2
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	goto T
u:
	Fn11804(m, i)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
v:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if bg&2 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ag = af
	ah = bh
	goto w
}
func Fn10469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, j, ae, k, af, ag, e, b, o, ah, u, ai, aj, v, ak, al int32
	var w, am, p, an, x, ao, y, z, ap, A, aq, B, g, ar, as, C int32
	var at, D, E, au, F, G, h, av, H, q, aw, I, ax, J, ay, az int32
	var K, aA, aB, l, aC, aD, aE, aF, c, L, aG, aH, aI, n, aJ, aK int32
	var d, N, aL, O, aM, P, aN, aO, Q, R, aP, S, aQ, T, aR, aS int32
	var U, V, i, aT, W, r, aU, X, aV, aW, aX, Y, aY, aZ, Z, a0 int32
	var a1, a2, aa, s, a3, a4, t, a5, ab, a6, ac, a7, a8, a9, f int32
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if af != 6 {
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if ag != 6 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = z & ap & 512
	if z&64 != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if aq != 1 {
		goto e
	}
	B = o + p
	g = Fn9495(m, b, 1, B, 24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = as & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = at + 1
	if D != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C | A
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	f = l1
b:
	return f + 28
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aB == 6 {
		goto o
	}
	aE = Fn11655(m, k)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = aE
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if L != 6 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aJ&64 != 0 {
		d = n
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aK + 1
	d = n
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if N == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto r
	}
	V = N + R
	i = Fn9490(m, V&-8+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	W = i + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto s
	}
t:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = aU + 1
	if X != 0 {
		goto u
	}
v:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = l0 + aX
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aV&aW&512 | 22
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aY&64 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
h:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a1&64 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto c
	}
	s = d
i:
	Fn9443(m, s)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = l0 + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a5 == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(t)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a9
	goto b
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = l0 + ah
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ai&64 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
	v = 262
x:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = v
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		f = l1
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	w = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		f = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	f = l1
	goto b
w:
	v = 6
	goto x
a:
	return 0
l:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + an
	*(*int32)(unsafe.Add(a, uint32(x))) = b
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao&64 != 0 {
		goto y
	}
	y = 262
z:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	f = l1
	goto b
y:
	y = 6
	goto z
e:
	G = o + p
	h = Fn9490(m, G&-8+24)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	H = h + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = aw + 1
	if I != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A | 22
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = l0 + ax
	*(*int32)(unsafe.Add(a, uint32(J))) = h
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 262
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ay&64 != 0 {
		f = l1
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	K = az - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		f = l1
		goto b
	}
	Fn9443(m, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	f = l1
	goto b
m:
	E = 16
	base.MemoryCopy(m, g+o+E, e+E, D)
	goto n
A:
	base.MemoryCopy(m, H, b+16, q)
	goto B
C:
	base.MemoryCopy(m, H+q, e+16, I)
	goto D
o:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aC&64 != 0 {
		c = l
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aD + 1
	c = l
	goto f
p:
	if L == 0 {
		goto E
	}
F:
	aH = Fn11655(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = aH
	goto g
E:
	Fn10101(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto F
q:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + aL
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	aM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aM&64 != 0 {
		goto G
	}
	P = 262
H:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = P
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aO - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q == 0 {
		s = c
		goto i
	}
	goto c
G:
	P = 6
	goto H
r:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aP
	*(*int32)(unsafe.Add(a, uint32(S))) = c
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ&64 != 0 {
		goto I
	}
	T = 262
J:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = T
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aR&64 != 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		s = d
		goto i
	}
	goto c
I:
	T = 6
	goto J
s:
	base.MemoryCopy(m, W, c+16, r)
	goto t
u:
	base.MemoryCopy(m, W+r, d+16, X)
	goto v
}
func Fn10497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aO, i, d, aP, b, A, aQ, h, B, aR, aS, j, aT, aU, C, aV int32
	var V, aW, aX, aY, aZ, a0, a1, W, X, a2, Y, a3, a4, a5, a6, D int32
	var a7, a8, E, a9, ba, F, Z, k, aa, G, bb, c, H, ab, ac, ad int32
	var I, ae, af, l, bc, bd, be, bf, bg, bh, p, bi, bj, ag, bk, ah int32
	var ai, bl, aj, bm, e, bn, q, bo, ak, bp, J, K, al, am, an, r int32
	var ao, s, ap, aq, t, bq, br, ar, bs, as, at, bt, au, bu, f, bv int32
	var u, bw, av, bx, L, N, aw, ax, ay, v, az, w, aA, O, n, by int32
	var bz, bA, aB, o, P, bB, bC, Q, bD, bE, aC, aD, g, bF, x, bG int32
	var aE, bH, R, S, aF, aG, aH, y, aI, z, aJ, bI, T, bJ, aK, aL int32
	var bK, U, bL, bM, bN, bO, bP, bQ, bR, bS, aM, bT, aN int32
	var bU, bV int64
	aO = m.G0
	i = aO - 16
	m.G0 = i
	d = l1
r:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = l0 + aP
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(A) <= uint32(aQ) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if B&255 == 11 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if B&65280 == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = a8 + 1
a:
	aM = d + 28
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if bT == 64 {
		d = aM
		goto r
	}
	aN = aM
t:
	m.G0 = i + 16
	return aN
k:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = bS
	goto t
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	if a9&1 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ba = *(*int32)(unsafe.Add(a, uint32(E)+28))
	F = ba + A*20
	Z = F - 12
	k = *(*int32)(unsafe.Add(a, uint32(Z)))
	if k&33554431 == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aa == 10 {
		goto u
	}
	c = b
	H = 0
	ab = aa
v:
	ac = ab & 255
	if int32(uint32(k)>>(uint(ac)%32))&1 != 0 {
		goto a
	}
	if k&29360128 == 0 {
		goto c
	}
	if ac != 8 {
		goto c
	}
	ad = F - 16
	if k&4194304 != 0 {
		goto w
	}
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if bq&32 != 0 {
		goto x
	}
	au = Fn10051(m, t, 388)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if au == 0 {
		goto c
	}
	f = au
l:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if u == f {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bw&1 != 0 {
		goto y
	}
	ay = u
z:
	v = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	az = base.B2i32(v == f)
	if v == f {
		w = az
		goto e
	}
	if v != 0 {
		ay = v
		goto z
	}
	w = az
e:
	aA = w
A:
	if aA != 0 {
		goto a
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(Z)))
	if O&4096 != 0 {
		goto B
	}
C:
	if O&32768 == 0 {
		goto f
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bA != 8 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	if aB == 0 {
		goto g
	}
	o = aB
D:
	P = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if bB == 8 {
		goto E
	}
	if P != 0 {
		aD = P
		goto F
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q != 0 {
		goto G
	}
H:
	aC = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aC != 0 {
		o = aC
		goto D
	}
g:
	aD = 0
F:
	g = aD
I:
	if g == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if x == g {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bG&1 != 0 {
		goto J
	}
	aH = x
K:
	y = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	aI = base.B2i32(y == g)
	if y == g {
		z = aI
		goto h
	}
	if y != 0 {
		aH = y
		goto K
	}
	z = aI
h:
	aJ = z
L:
	if aJ != 0 {
		goto a
	}
f:
	if H != 0 {
		goto M
	}
m:
	T = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[31]))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	if aK == T {
		U = T
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if aL == 0 {
		U = T
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	U = int32(uint32(bK) >> 31)
n:
	bL = Fn10064(m, O, c, U, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	if bL != 0 {
		goto a
	}
o:
	Fn10062(m, E, F-20, A, b)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto b
	}
	goto k
s:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = aR + aS
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aT != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if V&65280 != 0 {
		goto O
	}
P:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	a0 = Fn10034(m, b, aZ, i+15)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if a0 != 0 {
		goto Q
	}
	if W&255 != 0 {
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	if a5&1 != 0 {
		goto d
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = a6
	*(*int64)(unsafe.Add(a, uint32(j))) = bV
	goto d
N:
	bU = *(*int64)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	goto d
O:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aW + 1
	goto P
b:
	return 0
Q:
	if W&255 == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto k
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	c = G + 8
	H = G
	ab = bb
	goto v
R:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = Fn10076(m, I, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	if bP != 0 {
		goto a
	}
	goto o
w:
	I = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k&524288 != 0 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if ae == 0 {
		goto c
	}
	af = I + 4
	l = af
S:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l+6))))
	if bc&8 != 0 {
		goto T
	}
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if bi&32 != 0 {
		goto U
	}
	aj = Fn10051(m, p, 388)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if aj == 0 {
		goto i
	}
	e = aj
q:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	if q == e {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bo&1 != 0 {
		goto V
	}
	an = q
W:
	r = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = base.B2i32(r == e)
	if r == e {
		s = ao
		goto j
	}
	if r != 0 {
		an = r
		goto W
	}
	s = ao
j:
	ap = s
X:
	if ap != 0 {
		goto a
	}
i:
	aq = l + 8
	if uint32(aq) < uint32(af+ae<<3) {
		l = aq
		goto S
	}
	goto c
T:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = Fn10076(m, bd, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto a
	}
	goto i
U:
	bj = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(int32(uint32(ag-1)>>2)) < uint32(bj) {
		goto Y
	}
Z:
	ai = Fn10043(m, p, 0, 128)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if ai != 0 {
		e = ai
		goto q
	}
	goto i
Y:
	bk = *(*int32)(unsafe.Add(a, _consts[34]))
	ah = *(*int32)(unsafe.Add(a, uint32(bk+ag)))
	if ah != 0 {
		e = ah
		goto q
	}
	goto Z
V:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+272))
	if ak == 0 {
		goto aa
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)+288))
	J = bp
	K = ak - 1
ab:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	am = base.B2i32(al == e)
	if al == e {
		s = am
		goto j
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto ab
	}
	s = am
	goto j
aa:
	ap = 0
	goto X
x:
	br = *(*int32)(unsafe.Add(a, _consts[42]))
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(ar-1)>>2)) < uint32(br) {
		goto ac
	}
ad:
	at = Fn10043(m, t, 0, 128)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	if at != 0 {
		f = at
		goto l
	}
	goto c
ac:
	bs = *(*int32)(unsafe.Add(a, _consts[34]))
	as = *(*int32)(unsafe.Add(a, uint32(bs+ar)))
	if as != 0 {
		f = as
		goto l
	}
	goto ad
y:
	av = *(*int32)(unsafe.Add(a, uint32(u)+272))
	if av == 0 {
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+288))
	L = bx
	N = av - 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = base.B2i32(aw == f)
	if aw == f {
		w = ax
		goto e
	}
	if N != 0 {
		L = L + 4
		N = N - 1
		goto af
	}
	w = ax
	goto e
ae:
	aA = 0
	goto A
B:
	n = 0
	by = Fn9632(m, c, n, n, n, n, n)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	if by != 0 {
		goto a
	}
	goto C
E:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+16))
	g = bC
	goto I
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bD != 1 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if bE != 0 {
		goto g
	}
	goto H
J:
	aE = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if aE == 0 {
		goto ag
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)+288))
	R = bH
	S = aE - 1
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	aG = base.B2i32(aF == g)
	if aF == g {
		z = aG
		goto h
	}
	if S != 0 {
		R = R + 4
		S = S - 1
		goto ah
	}
	z = aG
	goto h
ag:
	aJ = 0
	goto L
M:
	bI = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if bI != 0 {
		goto o
	}
	goto m
	goto m
}
func Fn10600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, aE, aF, v, aG, aH, aI, aJ, f, aK, aL, aM, j, aN, i, Q int32
	var aO, k, aP, aQ, w, aR, x, aS, aT, b, R, S, aU, y, aV, aW int32
	var T, l, U, V, z, W, X, Y, Z, aa, c, ab, g, ac, ad, ae int32
	var aX, p, aY, e, af, aZ, a0, q, r, a1, a2, A, a3, ag, B, C int32
	var D, ah, ai, aj, E, ak, F, a4, G, H, al, a5, am, I, an, s int32
	var t, a6, ao, a7, a8, ap, J, aq, K, n, a9, ba, ar, as, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj, o, at, bk, bl, h, au, av, aw int32
	var bm, L, ax, bn, u, bo, ay, bp, N, O, bq, az, br, bs, P, bt int32
	var aA, bu, aB, bv, bw, bx, aC, by int32
	var bz, bA int64
	aD = m.G0
	m.G0 = aD - 32
	aE = m.G0
	if aE < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = l0 + aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aG != 8 {
		goto o
	}
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aL + aM&-2
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if aK != aN {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= i {
		ar = i
		goto g
	}
	if 0 < i {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	if i != -1 {
		goto q
	}
	G = p
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	am = *(*int32)(unsafe.Add(a, uint32(H+(al|a5)<<2)))
	if am == -1 {
		goto s
	}
	I = am + H
	an = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if an == e {
		K = I
		goto h
	}
	s = I
	t = an
t:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a6 != al {
		goto f
	}
	if t == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ao != a7 {
		goto f
	}
	a8 = Fn28009(m, t+16, e+16, ao)
	a = m.M
	if a8 == 0 {
		K = s
		goto h
	}
f:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ap == -1 {
		goto u
	}
	J = ap + H
	aq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if aq != e {
		s = J
		t = aq
		goto t
	}
	K = J
h:
	n = K
i:
	if n == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ba - n - 2
	h = n
c:
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if au&65280 == 0 {
		u = h
		goto j
	}
	if au&255 == 10 {
		goto v
	}
	L = h
w:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bn + 1
	u = L
j:
	bA = *(*int64)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bp
	*(*int64)(unsafe.Add(a, uint32(ay))) = bA
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = l0 + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if bt == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bu - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	Fn11804(m, bv)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto d
	}
k:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = bx + 28
x:
	by = m.G0
	m.G0 = by + 32
	return aC
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, v, aH)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+aJ)+8)) = 1
		goto b
	}
d:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(o))) = at - 1
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	az = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if az&65280 == 0 {
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = br + 1
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	d = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, bd, 0, j, l0+be)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != l0+bi {
		h = d
		goto c
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bj != 10 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at != 1 {
		goto y
	}
	bz = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(d))) = bz
	Fn9486(m, o)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto d
	}
	goto b
g:
	as = ar + f
	bb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bb != 0 {
		h = as
		goto c
	}
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i&2 != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(Q)))
		ar = aX
		goto g
	}
	if i&8 == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = (aP+aQ)<<4 + 48
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aR-x) < uint32(w) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = w + x
	b = x
	R = 2097928
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + aU
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if y&1 != 0 {
		goto B
	}
	T = y
C:
	*(*int32)(unsafe.Add(a, _consts[31])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if l == 0 {
		goto l
	}
	U = b + 48
	V = l & 7
	if V == 0 {
		goto D
	}
	z = U
	W = V
E:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	X = z + 16
	Y = W - 1
	if Y != 0 {
		z = X
		W = Y
		goto E
	}
	Z = X
	aa = l & -8
F:
	if uint32(l) < 8 {
		goto l
	}
	c = Z
	ab = aa
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c+120))) = g
	*(*int32)(unsafe.Add(a, uint32(c+104))) = g
	*(*int32)(unsafe.Add(a, uint32(c+88))) = g
	*(*int32)(unsafe.Add(a, uint32(c+72))) = g
	*(*int32)(unsafe.Add(a, uint32(c+56))) = g
	*(*int32)(unsafe.Add(a, uint32(c+40))) = g
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(c+ac))) = g
	ad = ab - ac
	if ad != 0 {
		c = c + 128
		ab = ad
		goto G
	}
l:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aC = ae | 1
	goto x
z:
	aS = Fn10060(m, w)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	b = aS
	R = 2360072
	goto A
B:
	aV = *(*int32)(unsafe.Add(a, _consts[34]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+y)))
	T = aW
	goto C
D:
	Z = U
	aa = l
	goto F
q:
	af = -2 - i
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aZ*24) <= uint32(af) {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = a0 + af
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r == e {
		h = q
		goto c
	}
	if r == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 != a2 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != a3 {
		goto e
	}
	ag = 16
	B = 0
	if A == B {
		F = B
		goto m
	}
	C = r + ag
	D = e + ag
	ah = A
H:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ai == aj {
		goto I
	}
	F = ai - aj
m:
	if F == 0 {
		h = q
		goto c
	}
e:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = a4
	goto r
I:
	E = 1
	ak = ah - E
	if ak != 0 {
		C = C + E
		D = D + E
		ah = ak
		goto H
	}
	F = B
	goto m
s:
	n = 0
	goto i
u:
	n = 0
	goto i
v:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	aw = av + 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if bm == 0 {
		u = aw
		goto j
	}
	L = aw
	goto w
}
func Fn10603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, aH, f, aI, aJ, aK, j, aL, h, R, aM, k, aN, aO, w, aP int32
	var x, aQ, aR, c, S, T, aS, y, aT, aU, U, l, V, W, z, X int32
	var Y, Z, aa, ab, d, ac, g, ad, ae, af, aV, p, aW, e, ag, aX int32
	var aY, q, r, aZ, a0, A, a1, ah, B, C, D, ai, aj, ak, E, al int32
	var F, a2, G, H, am, a3, an, I, ao, s, t, a4, ap, a5, a6, aq int32
	var J, ar, K, n, a7, a8, as, at, a9, i, au, av, aw, ba, L, ax int32
	var bb, u, bc, ay, bd, be, bf, bg, bh, bi, b, bj, bk, az, aA, aB int32
	var bl, N, aC, bm, v, bn, aD, bo, bp, o, aE, bq, br, O, P, bs int32
	var aF, bt, bu, Q, bv int32
	var bw, bx, by int64
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = aJ + aK&-2
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if aI != aL {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 16 <= h {
		as = h
		goto f
	}
	if 0 < h {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if h != -1 {
		goto q
	}
	G = p
r:
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	an = *(*int32)(unsafe.Add(a, uint32(H+(am|a3)<<2)))
	if an == -1 {
		goto s
	}
	I = an + H
	ao = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if ao == e {
		K = I
		goto g
	}
	s = I
	t = ao
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a4 != am {
		goto d
	}
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ap != a5 {
		goto d
	}
	a6 = Fn28009(m, t+16, e+16, ap)
	a = m.M
	if a6 == 0 {
		K = s
		goto g
	}
d:
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aq == -1 {
		goto u
	}
	J = aq + H
	ar = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ar != e {
		s = J
		t = ar
		goto t
	}
	K = J
g:
	n = K
h:
	if n == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = a8 - n - 2
	i = n
e:
	au = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if au&65280 == 0 {
		u = i
		goto i
	}
	if au&255 == 10 {
		goto v
	}
	L = i
w:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bb + 1
	u = L
i:
	bw = *(*int64)(unsafe.Add(a, uint32(u)))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = l0 + bc
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(ay))) = bw
	Q = l1 + 28
j:
	bv = m.G0
	m.G0 = bv + 32
	return Q
o:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	b = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, bf, 0, j, l0+bg)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+bk {
		goto x
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bp != 10 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if aE == 1 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aE - 1
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if aF&65280 == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bt + 1
b:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = bu + 28
	goto j
f:
	at = as + f
	a9 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if a9 == 0 {
		goto a
	}
	i = at
	goto e
p:
	R = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if h&2 != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(R)))
		as = aV
		goto f
	}
	if h&8 == 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)+36))
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+60))
	w = (aN+aO)<<4 + 48
	aP = *(*int32)(unsafe.Add(a, _consts[29]))
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aP-x) < uint32(w) {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = w + x
	c = x
	S = 776
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + aS
	y = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if y&1 != 0 {
		goto B
	}
	U = y
C:
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if l == 0 {
		goto l
	}
	V = c + 48
	W = l & 7
	if W == 0 {
		goto D
	}
	z = V
	X = W
E:
	*(*int32)(unsafe.Add(a, uint32(z+8))) = 0
	Y = z + 16
	Z = X - 1
	if Z != 0 {
		z = Y
		X = Z
		goto E
	}
	aa = Y
	ab = l & -8
F:
	if uint32(l) < 8 {
		goto l
	}
	d = aa
	ac = ab
G:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d+120))) = g
	*(*int32)(unsafe.Add(a, uint32(d+104))) = g
	*(*int32)(unsafe.Add(a, uint32(d+88))) = g
	*(*int32)(unsafe.Add(a, uint32(d+72))) = g
	*(*int32)(unsafe.Add(a, uint32(d+56))) = g
	*(*int32)(unsafe.Add(a, uint32(d+40))) = g
	*(*int32)(unsafe.Add(a, uint32(d+24))) = g
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = g
	ae = ac - ad
	if ae != 0 {
		d = d + 128
		ac = ae
		goto G
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	Q = af | 1
	goto j
z:
	aQ = Fn10060(m, w)
	a = m.M
	aR = m.ExcPending
	if aR == 0 {
		c = aQ
		S = 262920
		goto A
	}
k:
	return 0
B:
	aT = *(*int32)(unsafe.Add(a, _consts[34]))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+y)))
	U = aU
	goto C
D:
	aa = V
	ab = l
	goto F
q:
	ag = -2 - h
	aX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(aX*24) <= uint32(ag) {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = aY + ag
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if r == e {
		i = q
		goto e
	}
	if r == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aZ != a0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != a1 {
		goto c
	}
	ah = 16
	B = 0
	if A == B {
		F = B
		goto m
	}
	C = r + ah
	D = e + ah
	ai = A
H:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aj == ak {
		goto I
	}
	F = aj - ak
m:
	if F == 0 {
		i = q
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	G = a2
	goto r
I:
	E = 1
	al = ai - E
	if al != 0 {
		C = C + E
		D = D + E
		ai = al
		goto H
	}
	F = B
	goto m
s:
	n = 0
	goto h
u:
	n = 0
	goto h
v:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = av + 8
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(av)+17)))
	if ba == 0 {
		u = aw
		goto i
	}
	L = aw
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az&65280 == 0 {
		v = b
		goto n
	}
	if az&255 == 10 {
		goto J
	}
	N = b
K:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	bm = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bm + 1
	v = N
n:
	bx = *(*int64)(unsafe.Add(a, uint32(v)))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = l0 + bn
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(aD))) = bx
	goto b
J:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = aA + 8
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+17)))
	if bl == 0 {
		v = aB
		goto n
	}
	N = aB
	goto K
y:
	by = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(b))) = by
	Fn9486(m, o)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto k
	}
	goto b
	goto b
}
func Fn10807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aU, n, aV, y, aW, p, W, X, Y, aX, Z, b, i, aa, d, z int32
	var q, aY, A, B, j, ab, C, ac, D, ad, E, ae, af, ag, F, aZ int32
	var ah, G, ai, aj, r, a0, h, s, ak, a1, a2, a3, al, a4, am, a5 int32
	var an, ao, t, a6, a7, ap, H, I, aq, a8, a9, J, K, ba, ar, L int32
	var as, u, v, bb, at, bc, bd, au, N, av, O, P, o, aw, be, bf int32
	var bg, ax, bh, ay, bi, az, aA, w, bj, bk, aB, Q, R, bl, bm, bn int32
	var bo, g, aC, bp, S, aD, bq, br, k, aE, bs, aF, bt, bu, aG, aH int32
	var bv, bw, bx, aI, aJ, by, e, aK, bz, bA, aL, aM, T, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, f, bL, U, bM, bN, bO, bP, bQ, l int32
	var bR, bS, aN, bT, aO, bU, bV, aP, aQ, bW, bX, bY, aR, aS, bZ, x int32
	var b0, b1, c int32
	var V, b2, aT float64
	_, _, _, _, _ = a8, bt, bw, bU, bX
	aU = m.G0
	n = aU - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aV
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aW
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if W != 7 {
		goto v
	}
	Z = p
w:
	b = *(*int32)(unsafe.Add(a, uint32(Z)))
	i = y
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aa != 6 {
		goto y
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto z
	}
A:
	A = d + 16
	B = n + 12
	j = 0
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.B2i32(ab == 45)
	ac = A + C
	D = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		h = j
		goto c
	}
	ad = q - C
	if 10 < ad {
		h = j
		goto c
	}
	if base.B2i32(ad == 10)&base.B2i32(51 <= D) != 0 {
		h = j
		goto c
	}
	E = D - 48
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if ab == 45 {
		goto B
	}
	ae = 1
C:
	if q != ae {
		goto D
	}
	r = E
E:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if a0 == 45 {
		goto F
	}
	if r < 0 {
		h = j
		goto c
	}
G:
	h = 1
c:
	if h == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ak = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a1&4 != 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+(a5|s)<<2)))
	if an == -1 {
		H = ak
		goto i
	}
	ao = an
I:
	t = ao + am
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a6 != s {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a7 != 0 {
		goto n
	}
	I = t
o:
	g = I
j:
	aC = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bp&aC == 0 {
		goto J
	}
	if g == 0 {
		l = aC
		goto f
	}
	e = g
K:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aK != 10 {
		goto L
	}
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bL + 8
	goto K
a:
	m.G0 = n + 16
	return c
g:
	b0 = Fn10127(m, l0, x)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto d
	}
	c = b0
	goto a
M:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aN != 18 {
		goto N
	}
	if l != 0 {
		goto O
	}
	bU = 25493620
	bV = *(*int32)(unsafe.Add(a, _consts[43]))
	aP = bV - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aP == 0 {
		goto P
	}
Q:
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bW == 1 {
		x = aQ
		goto g
	}
	c = aQ
	goto a
p:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bS
	goto a
f:
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	if bR == 0 {
		goto M
	}
	goto p
q:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bM&1 == 0 {
		goto R
	}
	bP = Fn10799(m, U, y, l0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto d
	}
	l = bP
	goto f
v:
	if W != 10 {
		U = p
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	Y = X + 8
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if aX != 7 {
		U = Y
		goto q
	}
	Z = Y
	goto w
S:
	bm = Fn10797(m, b, i, l0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	if bo != 0 {
		goto p
	}
	g = bm
	goto j
T:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	i = bl + 8
	goto x
U:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	aw = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if be&4 != 0 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay+(bi|o)<<2)))
	if az == -1 {
		Q = aw
		goto k
	}
	aA = az
W:
	w = aA + ay
	bj = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bj != o {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if bk != 0 {
		goto r
	}
	R = w
s:
	g = R
	goto j
y:
	switch aa - 4 {
	case 0:
		goto U
	default:
		goto S
	case 6:
		goto T
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aq == 0 {
		goto X
	}
	J = aq
Y:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(K+(ba|J)<<2)))
	if ar == -1 {
		goto Z
	}
	L = ar + K
	as = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if as == d {
		O = L
		goto t
	}
	u = L
	v = as
aa:
	bb = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bb != J {
		goto l
	}
	if v == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if at != bc {
		goto l
	}
	bd = Fn28009(m, v+16, d+16, at)
	a = m.M
	if bd == 0 {
		O = u
		goto t
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if au == -1 {
		goto ab
	}
	N = au + K
	av = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if av != d {
		u = N
		v = av
		goto aa
	}
	O = N
t:
	P = O
u:
	g = P
	goto j
z:
	if z != 45 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aY-58)&255) < 246 {
		goto e
	}
	goto A
B:
	ae = 2
	goto C
D:
	af = C ^ -1 + q
	ag = E
	F = ac + 1
ac:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ah = (aZ - 48) & 255
	if 9 < uint32(ah) {
		h = j
		goto c
	}
	G = ag*10 + ah
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	ai = 1
	aj = af - ai
	if aj != 0 {
		af = aj
		ag = G
		F = F + ai
		goto ac
	}
	r = G
	goto E
F:
	if r-1 < 0 {
		h = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - r
	goto G
i:
	I = H
	goto o
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(a2) {
		goto ad
	}
ae:
	I = 0
	goto o
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = a3 + s<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if a4 != 0 {
		H = al
		goto i
	}
	goto ae
af:
	H = ak
	goto i
n:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ap != -1 {
		ao = ap
		goto I
	}
	goto af
X:
	a8 = Fn11774(m, d)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a9
	goto Y
Z:
	P = 0
	goto u
ab:
	P = 0
	goto u
k:
	R = Q
	goto s
V:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o) < uint32(bf) {
		goto ag
	}
ah:
	R = 0
	goto s
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = bg + o<<4
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+8)))
	if bh != 0 {
		Q = ax
		goto k
	}
	goto ah
ai:
	Q = aw
	goto k
r:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aB != -1 {
		aA = aB
		goto W
	}
	goto ai
d:
	return 0
J:
	S = 0
	if g == S {
		k = S
		goto m
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(aD) < 2 {
		k = S
		goto m
	}
	if aD != 10 {
		k = 1
		goto m
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+16)))
	k = base.B2i32(br != 1)
m:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aE != 18 {
		goto aj
	}
	if k != 0 {
		goto ak
	}
	bt = 25493620
	bu = *(*int32)(unsafe.Add(a, _consts[43]))
	aG = bu - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aG == 0 {
		goto al
	}
am:
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bv == 1 {
		x = aH
		goto g
	}
	c = aH
	goto a
an:
	if k == 0 {
		goto ao
	}
	bw = 25493620
	bx = *(*int32)(unsafe.Add(a, _consts[43]))
	aI = bx - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aI == 0 {
		goto ap
	}
aq:
	by = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if by == 1 {
		x = aJ
		goto g
	}
	c = aJ
	goto a
aj:
	if aE == 34 {
		goto an
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto ar
	}
	aF = 2
as:
	*(*int32)(unsafe.Add(a, uint32(l0+bs)+8)) = aF
	c = l1 + 28
	goto a
ar:
	aF = 3
	goto as
ak:
	c = l1 + 56
	goto a
al:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto am
ao:
	c = l1 + 56
	goto a
ap:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aq
L:
	switch aK - 3 {
	case 0:
		goto h
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto av
	case 4:
		goto aw
	case 5:
		goto ax
	case 6:
		goto ay
	default:
	}
az:
	f = 0
b:
	l = f ^ 1
	goto f
ay:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	f = base.B2i32(bK != 0)
	goto b
ax:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if bG == 3283 {
		goto aA
	}
	bH = Fn11669(m, e)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	f = bH
	goto b
aw:
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	f = base.B2i32(bD != 0)
	goto b
h:
	f = 1
	goto b
av:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if 1 < uint32(aM) {
		goto h
	}
	T = 0
	if aM == T {
		f = T
		goto b
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+16)))
	if bB == 48 {
		f = T
		goto b
	}
	goto h
au:
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(V, V) != 0 {
		goto aB
	}
	aT = V
aC:
	if base.F64_ne(aT, float64(0)) != 0 {
		goto h
	}
	goto az
at:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(bz != 0)
	goto b
aB:
	Fn11645(m, 18)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto d
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(e)))
	aT = b2
	goto aC
aA:
	f = 1
	goto b
R:
	bN = Fn10798(m, U, y, l0)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto d
	}
	l = bN
	goto f
aD:
	if l == 0 {
		goto aE
	}
	bX = 25493620
	bY = *(*int32)(unsafe.Add(a, _consts[43]))
	aR = bY - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aR == 0 {
		goto aF
	}
aG:
	bZ = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bZ != 1 {
		c = aS
		goto a
	}
	x = aS
	goto g
N:
	if aN == 34 {
		goto aD
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aH
	}
	aO = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(l0+bT)+8)) = aO
	c = l1 + 28
	goto a
aH:
	aO = 3
	goto aI
O:
	c = l1 + 56
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Q
aE:
	c = l1 + 56
	goto a
aF:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aG
}
func Fn10841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, l, t, u, v, Y, Z, b, o, w, aa, e, x, y, p, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, z, ak, f, al, am, A, i, B int32
	var an, C, ao, h, ap, D, aq, ar, as, at, q, au, av, aw, E, ax int32
	var g, ay, az, F, j, G, aA, H, aB, r, k, I, aC, aD, aE, J int32
	var aF, aG, aH, aI, n, aJ, aK, K, aL, aM, aN, aO, aP, aQ, aR, L int32
	var N, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, O, P, a3, Q int32
	var R, a4, S, T, a5, a6, a7, U, c, a8, a9, ba, bb, bc, bd, be int32
	var V, W, bf, s, bg, bh, d int32
	var bi, bj, bk, bl int64
	_, _, _, _ = ae, aQ, a1, bd
	X = m.G0
	l = X - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + t
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if v == 0 {
		goto h
	}
	b = u
	o = v
i:
	if o&255 == 10 {
		goto j
	}
	e = b
	x = o
k:
	y = x & 255
	if y != 7 {
		goto l
	}
	if b != e {
		goto m
	}
	f = Fn9465(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	bi = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bi
	A = f
	i = f + 8
	B = 2
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(C))) = bj
	h = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(ap) < 2 {
		goto o
	}
	D = Fn11286(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		q = D
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = as - 1
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	q = at
e:
	au = Fn11282(m, q, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+12)) = au
	d = l1 + 28
c:
	m.G0 = l + 16
	return d
h:
	Fn10105(m, t, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		Z = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
		b = 25638056
		o = Z
		goto i
	}
b:
	return 0
d:
	bg = Fn10127(m, l0, s)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	d = bg
	goto c
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Q == 10 {
		goto q
	}
	S = e
	T = Q
r:
	switch T&255 - 2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	case 7:
		goto z
	case 8, 9, 13, 15:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 14:
		goto E
	case 16:
		goto F
	case 17:
		goto G
	default:
		U = 8710982
	}
H:
	c = U
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	Fn11872(m, 2, 8679651, l)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a9)+8)) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ba)+12)) = -1
	bb = *(*int32)(unsafe.Add(a, _consts[18]))
	if bb != 0 {
		goto I
	}
	bd = 25493620
	be = *(*int32)(unsafe.Add(a, _consts[43]))
	V = be - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V == 0 {
		goto J
	}
K:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if bf != 1 {
		d = W
		goto c
	}
	s = W
	goto d
L:
	aX = Fn10577(m, e, 1, l1, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[18]))
	if aZ != 0 {
		goto M
	}
	if aX != 0 {
		goto N
	}
	d = l1 + 28
	goto c
f:
	if b != e {
		goto O
	}
	g = Fn9465(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bk
	F = g
	j = g + 8
	G = 2
P:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	bl = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = l0 + aA
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(H))) = bl
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if k == 0 {
		n = r
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(I) < 2 {
		n = r
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aC&64 != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I - 1
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	J = aE
R:
	aF = Fn11286(m, J)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(aH)+24)) = aF
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	n = aI
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	K = m.T0[aK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if aM == 0 {
		goto S
	}
	aT = Fn11282(m, K, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+12)) = aT
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aW + 28
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	e = w + 8
	x = aa
	goto k
l:
	if y != 8 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+256))
	if ac != 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if uint32(ad) < 1073741824 {
		goto f
	}
	ae = Fn11500(m, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[18]))
	if ag == 0 {
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 != 0 {
		goto T
	}
U:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aj
	goto c
T:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto U
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = *(*int32)(unsafe.Add(a, uint32(z)))
	A = z
	i = e
	B = ak + 1
	goto n
o:
	q = h
	goto e
O:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	F = E
	j = e
	G = ax + 1
	goto P
Q:
	J = k
	goto R
S:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aN)+12)) = -1
	aO = *(*int32)(unsafe.Add(a, _consts[18]))
	if aO != 0 {
		goto V
	}
	aQ = 25493620
	aR = *(*int32)(unsafe.Add(a, _consts[43]))
	L = aR - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto W
	}
X:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if aS == 1 {
		s = N
		goto d
	}
	d = N
	goto c
V:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = aP
	goto c
W:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto X
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = a0
	goto c
N:
	a1 = 25493620
	a2 = *(*int32)(unsafe.Add(a, _consts[43]))
	O = a2 - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto Y
	}
Z:
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if a3 == 1 {
		s = P
		goto d
	}
	d = P
	goto c
Y:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto Z
F:
	U = 8705109
	goto H
t:
	c = 8780740
	goto a
s:
	c = 8800673
	goto a
A:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c = 8493992
	goto a
E:
	c = 8896023
	goto a
D:
	c = 8891287
	goto a
x:
	c = 8414685
	goto a
C:
	c = 8839066
	goto a
B:
	c = 8839331
	goto a
z:
	c = 8869551
	goto a
w:
	c = 8758555
	goto a
v:
	c = 8494133
	goto a
u:
	c = 8459864
	goto a
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(S)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = a7 + 16
	goto a
q:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	S = R + 8
	T = a4
	goto r
I:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = bc
	goto c
J:
	*(*int32)(unsafe.Add(a, _consts[43])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto K
}
func Fn11248(m *base.Module, l0 int32) {
	a := m.M
	var as, at, G, H, d, I, J, K, u, au, av, aw, v, c, ax, ay int32
	var az, aA, i, j, L, N, aB, w, O, aC, aD, k, P, aE, aF, aG int32
	var Q, l, x, aH, aI, aJ, aK, aL, b, R, aM, e, aN, aO, S, T int32
	var aP, aQ, n, U, aR, aS, V, aT, aU, aV, y, W, X, Y, aW, Z int32
	var aX, aY, aZ, aa, ab, o, a0, a1, a2, a3, a4, g, ac, a5, h, z int32
	var A, a6, a7, a8, B, ad, p, C, ae, D, a9, q, af, ba, bb, bc int32
	var bd, ag, r, s, E, ah, be, ai, t, F, bf, bg, bh, bi, bj, aj int32
	var bk, bl, ak, bm, al, am, bn, an, ao, ap, bo, bp, bq, f, br, aq int32
	var bs, bt, bu, ar, bv, bw int32
	_ = aN
	as = m.G0
	m.G0 = as - 32
	at = m.G0
	if at < 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		v = l0
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if H == 0 {
		goto q
	}
	u = H
r:
	au = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if au != 0 {
		v = u
		goto g
	}
	av = Fn11234(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = av
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(v)+196)))
	if ax&16 == 0 {
		goto h
	}
	ay = m.G0
	m.G0 = ay - 32
	az = m.G0
	if az < 0 {
		goto s
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if aA&16 != 0 {
		goto t
	}
	i = l0
u:
	j = 0
	L = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if L == j {
		l = j
		goto d
	}
	if L == 1 {
		goto v
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+136))
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O == 0 {
		l = j
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	k = aD
	P = O
w:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(k+8))))
	if aE == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = Fn11251(m, aF)
	a = m.M
	if aG == 0 {
		goto i
	}
	x = 1
j:
	aH = m.G0
	m.G0 = aH + 32
	if x == 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	aJ = aI | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(aJ)
k:
	bw = m.G0
	m.G0 = bw + 32
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	d = G
x:
	I = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if I != 0 {
		d = I
		goto x
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if J != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	u = d
	goto r
y:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(J)+140)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = K
	goto z
a:
	return
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aK != 0 {
		goto A
	}
B:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if b != 0 {
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aa == 0 {
		goto e
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = ab
e:
	if c == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+5)))
	if a0&128 == 0 {
		goto l
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if a1 != 1 {
		goto D
	}
l:
	Fn11228(m, l0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto k
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	x = 1
	goto j
d:
	x = l
	goto j
v:
	N = *(*int32)(unsafe.Add(a, uint32(i)+136))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+196)))
	if aB&16 == 0 {
		i = N
		goto u
	}
	l = 1
	goto d
E:
	l = j
	goto d
i:
	Q = P - 1
	if Q != 0 {
		k = k + (aC<<1&8 ^ 24)
		P = Q
		goto w
	}
	goto E
A:
	Fn11805(m, l0+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	goto B
C:
	R = 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aM == R {
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aN = Fn11319(m, e, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if S != 2 {
		y = S
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if T == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n = aQ
	U = T
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if aR != 0 {
		goto H
	}
	V = U - 1
	if V != 0 {
		n = n + (aP<<1&8 ^ 24)
		U = V
		goto G
	}
n:
	Fn11320(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	y = aV
m:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y - 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if W != 0 {
		goto I
	}
J:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = Y
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = aW - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z == Y {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aY&-1008 != 0 {
		goto e
	}
	Fn11215(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	y = R
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	goto n
I:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(W)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = X
	goto J
K:
	Fn11600(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto e
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+68))
	g = base.I32_div_s(a3-a4, int32(28))
	ac = *(*int32)(unsafe.Add(a, uint32(o)+92))
	if ac == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+100))
	h = a5
	z = 0
	A = -1
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(a6) <= uint32(g) {
		goto M
	}
	p = A
N:
	if p == -1 {
		goto b
	}
	C = p<<4 | 8
	ae = p + 1
O:
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+100))
	q = a9 + C
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(g) < uint32(af) {
		goto P
	}
	al = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(al) <= uint32(g) {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)+68))
	bn = *(*int32)(unsafe.Add(a, uint32(am+al*28)+4))
	an = c + bn
	ao = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if ao == -1 {
		goto o
	}
	ap = am + ao*28
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+26)))
	if bo&6 == 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Fn11805(m, c+bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	if f == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	aq = br - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq == 0 {
		goto Q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bt&-1008 != 0 {
		goto c
	}
	Fn11215(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
c:
	ar = ae - 1
	if ar != 0 {
		C = C - 16
		ae = ar
		goto O
	}
b:
	Fn11228(m, l0, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(a7) <= uint32(g) {
		goto R
	}
S:
	B = z
T:
	ad = z + 1
	if ac != ad {
		h = h + 16
		z = ad
		A = B
		goto L
	}
	p = B
	goto N
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if uint32(a8) <= uint32(g) {
		B = A
		goto T
	}
	goto S
P:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+68))
	bb = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bc = *(*int32)(unsafe.Add(a, uint32(ba+bb*28)+4))
	Fn11229(m, l0, c, af)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = bc + c
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	if s != 0 {
		goto U
	}
	F = r
V:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+68))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bi = bh | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = 28
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + bj*aj - aj
	Fn11235(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	if F != 0 {
		goto W
	}
X:
	ak = *(*int32)(unsafe.Add(a, _consts[18]))
	if ak != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = s
	goto b
U:
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if E == 0 {
		t = r
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if ah == 0 {
		t = r
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+24)))
	if be != 149 {
		t = r
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai
	t = ai
f:
	*(*int32)(unsafe.Add(a, _consts[18])) = 0
	F = t
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[33])) = F
	bl = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 25638744
	goto X
Y:
	Fn9979(m, ak, s)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
Q:
	Fn11600(m, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aR, b, V, W, v, aS, l, aT, X, Y, Z, aa, ab, ac, ad, ae int32
	var j, af, n, w, k, d, x, q, ag, y, ah, ai, aU, z, aV, e int32
	var o, r, s, aW, aX, aY, aj, aZ, A, a0, ak, a1, a2, al, a3, am int32
	var a4, B, g, a5, a6, an, ao, a7, c, C, ap, D, E, aq, ar, f int32
	var F, as, a8, at, au, G, av, aw, H, ax, ay, I, az, aA, J, aB int32
	var aC, K, aD, aE, L, aF, N, aG, h, i, a9, aH, aI, aJ, p, aK int32
	var t, aL, O, aM, ba, aN, bb, P, bc, bd, be, u, Q, aO, aP, R int32
	var aQ, S, T, bf, U int32
	_ = a7
	aR = m.G0
	b = aR - 16
	m.G0 = b
	if l1&1 != 0 {
		goto o
	}
	V = 23250048
p:
	if l1&4 != 0 {
		v = V
		goto h
	}
	if l1&8 != 0 {
		v = 23250176
		goto h
	}
	if l1&1 != 0 {
		goto q
	}
	W = 23250432
r:
	v = W
h:
	aS = *(*int32)(unsafe.Add(a, _consts[47]))
	l = m.T0[aS].(func(*base.Module, int32) int32)(m, 51)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	if l == 0 {
		U = 0
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if X == 0 {
		goto s
	}
	Y = b + 14
	Z = b + 13
	aa = b + 12
	ab = b + 11
	ac = b + 10
	ad = b + 9
	ae = b + 8
	j = l0
	af = X
	n = l
	w = l
	k = 50
t:
	d = 0
	x = af
	q = -1
u:
	if 0 <= base.I32_extend8_s(x) {
		goto v
	}
	if l1&2 != 0 {
		goto w
	}
	ah = q
x:
	ai = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(j+d+ai))))
	d = d + ai
	x = aU
	q = ah
	goto u
o:
	V = 23249920
	goto p
q:
	W = 23250304
	goto r
d:
	m.G0 = b + 16
	return U
c:
	return 0
e:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bf)
	U = S
	goto d
s:
	S = l
	T = l
	goto e
y:
	S = u
	T = R
	goto e
i:
	O = d + p
	aM = w - n
	if uint32(k-aM) < uint32(O) {
		goto z
	}
	u = n
	Q = w
	aO = k
A:
	if d != 0 {
		goto B
	}
C:
	aP = d + Q
	if p != 0 {
		goto D
	}
E:
	R = aP + p
	if aL != 0 {
		S = u
		T = R
		goto e
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aQ != 0 {
		j = t
		af = aQ
		n = u
		w = R
		k = aO
		goto t
	}
	goto y
j:
	p = aH
	aK = aJ
	t = aI
	aL = 0
	goto i
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	e = j + d
	if e == 0 {
		goto k
	}
	if b == 0 {
		goto k
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	r = o & 255
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 <= o {
		goto G
	}
	if s < 2 {
		goto a
	}
	aW = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	if -65 < aW {
		goto a
	}
	if uint32(o) <= 4294967263 {
		goto H
	}
	if s == 2 {
		goto a
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	if -65 < aY {
		goto a
	}
	if uint32(o) <= 4294967279 {
		goto I
	}
	if uint32(s) < 4 {
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	if -65 < a1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	al = r<<18&1835008 | a2&63<<12
	if uint32(al-1114112) < 4293918720 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	am = 63
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	g = a3&am | a4&am<<6 | al
f:
	a5 = 120
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(a5)
	a6 = 8998
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(a6)
	an = 65533
	if g&2147483646 == 65534 {
		goto J
	}
	ao = g
K:
	a7 = base.B2i32(g < 0)
	if g < 0 {
		goto L
	}
	c = ao
M:
	C = c & 65280
	if C != 0 {
		goto N
	}
	ap = 0
O:
	D = c & 16711680
	if D != 0 {
		goto P
	}
	E = ap
Q:
	if C != 0 {
		goto R
	}
	aq = c
S:
	if D != 0 {
		goto T
	}
	ar = aq
U:
	if ar&15790320 != 0 {
		goto V
	}
	f = E
W:
	F = int32(uint32(c)>>(uint(f)%32)) & 15
	if uint32(F) < 10 {
		goto X
	}
	as = F + 55
Y:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(as)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto Z
	}
	at = a8
aa:
	if f == 0 {
		h = b + 7
		i = ae
		goto b
	}
	au = f - 4
	G = int32(uint32(c)>>(uint(au)%32)) & 15
	if uint32(G) < 10 {
		goto ab
	}
	av = G + 55
ac:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(av)
	if au == 0 {
		h = ae
		i = ad
		goto b
	}
	aw = f - 8
	H = int32(uint32(c)>>(uint(aw)%32)) & 15
	if uint32(H) < 10 {
		goto ad
	}
	ax = H + 55
ae:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ax)
	if aw == 0 {
		h = ad
		i = ac
		goto b
	}
	ay = f - 12
	I = int32(uint32(c)>>(uint(ay)%32)) & 15
	if uint32(I) < 10 {
		goto af
	}
	az = I + 55
ag:
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(az)
	if ay == 0 {
		h = ac
		i = ab
		goto b
	}
	aA = f - 16
	J = int32(uint32(c)>>(uint(aA)%32)) & 15
	if uint32(J) < 10 {
		goto ah
	}
	aB = J + 55
ai:
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aB)
	if aA == 0 {
		h = ab
		i = aa
		goto b
	}
	aC = f - 20
	K = int32(uint32(c)>>(uint(aC)%32)) & 15
	if uint32(K) < 10 {
		goto aj
	}
	aD = K + 55
ak:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(aD)
	if aC == 0 {
		h = aa
		i = Z
		goto b
	}
	aE = f - 24
	L = int32(uint32(c)>>(uint(aE)%32)) & 15
	if uint32(L) < 10 {
		goto al
	}
	aF = L + 55
am:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(aF)
	if aE == 0 {
		h = Z
		i = Y
		goto b
	}
	N = int32(uint32(c)>>(uint(f-28)%32)) & 15
	if uint32(N) < 10 {
		goto an
	}
	aG = N + 55
ao:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(aG)
	h = Y
	i = b + 15
b:
	a9 = 59
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a9)
	aH = h - b - 2
	aI = d + (j + at)
	aJ = b + 4
	goto j
l:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(z)+uint32(_consts[48]))))
	aH = aV
	aI = j + d + 1
	aJ = z + 23250561
	goto j
w:
	if q < 0 {
		goto F
	}
	z = q
	goto l
v:
	ag = x & 255
	y = int32(*(*int8)(unsafe.Add(a, uint32(v+ag))))
	if y < 0 {
		ah = y
		goto x
	}
	if ag != 0 {
		z = y
		goto l
	}
	p = 0
	aK = 9357320
	t = j + d
	aL = 1
	goto i
g:
	g = B
	goto f
m:
	B = -1
	goto g
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto m
k:
	if b == 0 {
		goto m
	}
	goto a
G:
	if s <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	g = r
	goto f
H:
	if uint32(o) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	g = r<<6&1984 | aX&63
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	aj = r << 12 & 61440
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	A = aj | aZ&63<<6
	if uint32(A) < 2048 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ak = A | a0&63
	if uint32(A) < 55296 {
		B = ak
		goto g
	}
	if uint32(aj) < 57344 {
		goto a
	}
	B = ak
	goto g
J:
	ao = an
	goto K
L:
	c = an
	goto M
N:
	ap = 8
	goto O
P:
	E = 16
	goto Q
R:
	aq = C
	goto S
T:
	ar = D
	goto U
V:
	f = E | 4
	goto W
X:
	as = F | 48
	goto Y
Z:
	at = 1
	goto aa
ab:
	av = G | 48
	goto ac
ad:
	ax = H | 48
	goto ae
af:
	az = I | 48
	goto ag
ah:
	aB = J | 48
	goto ai
aj:
	aD = K | 48
	goto ak
al:
	aF = L | 48
	goto am
an:
	aG = N | 48
	goto ao
z:
	if k < 0 {
		goto n
	}
	if uint32(k^2147483647) < uint32(O) {
		goto n
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aN = (O + k) << (uint(base.B2i32(ba != 0)) % 32)
	bb = *(*int32)(unsafe.Add(a, _consts[49]))
	P = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, n, int32(int64(aN)+int64(int32(1))))
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if P != 0 {
		goto ap
	}
n:
	bd = *(*int32)(unsafe.Add(a, _consts[50]))
	m.T0[bd].(func(*base.Module, int32))(m, n)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	U = 0
	goto d
ap:
	u = P
	Q = P + aM
	aO = aN
	goto A
B:
	base.MemoryCopy(m, Q, j, d)
	goto C
D:
	base.MemoryCopy(m, aP, aK, p)
	goto E
}
func Fn14108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, bx, l, r, by, bz, aA, bA, J, bB, bC, aB, bD, aC, aD, bE int32
	var n, aE, c, K, aF, aG, s, aH, o, t, u, i, L, N, O, aI int32
	var bF, v, bG, bH, p, bI, bJ, bK, bL, P, Q, R, aJ, aK, w, S int32
	var b, T, bM, bN, aL, U, V, bO, aM, aN, W, X, Y, bP, aO, bQ int32
	var Z, x, aP, aQ, aR, aa, aS, aT, ab, ac, aU, aV, ad, ae, aW, af int32
	var ag, aX, ah, ai, aY, aZ, a0, a1, a2, a3, a4, a5, bR, aj, a6, a7 int32
	var ak, a8, al, am, a9, an, ao, ba, ap, aq, bb, bc, y, z, bS, bd int32
	var be, bT, q, ar, as, bf, bU, bg, f, e, at, bh, bi, bj, au, av int32
	var bV, bW, aw, bk, bl, bm, bn, ax, ay, az, A, B, bo, bX, C, bY int32
	var bZ, b0, b1, b2, b3, b4, bp, bq, br, D, b5, E, b6, b7, b8, bs int32
	var b9, F, G, H, I, ca, cb, bt, cc, g, h, bu, bv, cd, bw, j int32
	var k, ce int32
	d = 0
	bx = m.G0
	l = bx - 32
	m.G0 = l
	r = Fn28022(m, l2)
	a = m.M
	if 2147483647 <= uint32(r) {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if uint32((J-48)&255) <= 2 {
		goto r
	}
	Fn15026(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	Fn15027(m, 8978111, 79, 9030650)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	bs = 0
	Fn15028(m, 13, 122, bs, bs)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	j = d
	k = d
c:
	Fn14406(m, k)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	m.G0 = l + 32
	return j
q:
	Fn15026(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn15027(m, 8978111, 67, 9030650)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 13, 231, aA, aA)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		j = d
		k = d
		goto c
	}
a:
	return 0
e:
	j = 0
	k = bw
	goto c
f:
	Fn15908(m, bu, 8978111, 179)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	bw = bv
	goto e
b:
	if g == l {
		bw = h
		goto e
	}
	bu = g
	bv = h
	goto f
d:
	Fn15026(m)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	Fn15027(m, 8978111, F, 9030650)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	bt = 0
	Fn15028(m, 13, G, bt, bt)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	g = H
	h = I
	goto b
r:
	if r < 2 {
		goto s
	}
	if r == 2 {
		j = d
		k = d
		goto c
	}
	aC = 2
	aD = J*40 - 1920
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	n = d
	aE = l2 + aC
	c = l
	K = d
	aF = r - aC
	aG = bE
	s = 24
t:
	switch aG - 32 {
	case 0, 14:
		goto u
	default:
		F = 93
		G = 131
		H = c
		I = K
		goto d
	}
s:
	Fn15026(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15027(m, 8978111, 84, 9030650)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	aB = 0
	Fn15028(m, 13, 138, aB, aB)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	j = d
	k = d
	goto c
v:
	if e == l {
		j = E
		k = b
		goto c
	}
	Fn15908(m, e, 8978111, 174)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	j = E
	k = b
	goto c
u:
	aH = 0
	o = aH
	t = aH
	u = aE
	i = K
	L = aF + 1
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch N - 32 {
	case 0, 14:
		goto x
	default:
	}
	O = base.I32_extend8_s(N)
	if base.B2i32(uint32(O-48) < 10) == 0 {
		goto y
	}
	if t != 0 {
		goto g
	}
	if uint32(o) < 429496721 {
		goto g
	}
	if i != 0 {
		v = i
		goto h
	}
	aI = Fn14407(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aI != 0 {
		v = aI
		goto h
	}
	g = c
	h = 0
	goto b
i:
	if n == 0 {
		goto z
	}
	if S != 0 {
		goto j
	}
	aL = w
A:
	U = aL
	V = 0
B:
	bO = U & 127
	*(*uint8)(unsafe.Add(a, uint32(V+c))) = uint8(bO)
	aM = V + 1
	aN = int32(uint32(U) >> 7)
	if aN != 0 {
		U = aN
		V = aM
		goto B
	}
	f = aM
	e = c
	at = s
k:
	bh = f + n
	if l0 != 0 {
		goto C
	}
	E = bh
D:
	if 0 < T {
		n = E
		aE = u + 1
		c = e
		K = b
		aF = T
		aG = N
		s = at
		goto t
	}
	goto v
x:
	w = o
	S = t
	b = i
	T = L - 2
	goto i
E:
	w = P
	S = Q
	b = R
	T = 0
	goto i
y:
	F = 106
	G = 130
	H = c
	I = i
	goto d
l:
	aJ = 1
	aK = L - aJ
	if 2 <= uint32(aK) {
		o = P
		t = Q
		u = u + aJ
		i = R
		L = aK
		goto w
	}
	goto E
F:
	P = o*10 + O - 48
	Q = 0
	R = i
	goto l
m:
	bI = Fn14498(m, p, 10)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI == 0 {
		g = c
		h = p
		goto b
	}
	bK = Fn14496(m, p, O-48)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		g = c
		h = p
		goto b
	}
	P = o
	Q = 1
	R = p
	goto l
g:
	if t == 0 {
		goto F
	}
	p = i
	goto m
h:
	bG = Fn14415(m, v, o)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if bG == 0 {
		g = c
		h = v
		goto b
	}
	p = v
	goto m
j:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = X - 1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bP&4 != 0 {
		goto G
	}
	if X == 0 {
		goto H
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(bR+Y<<2)))
	a6 = 0
	a7 = 16
	ak = int32(uint32(aj) >> (uint(a7) % 32))
	if ak != 0 {
		goto I
	}
	a8 = a6
J:
	if ak != 0 {
		goto K
	}
	al = aj
L:
	am = int32(uint32(al) >> 8)
	if am != 0 {
		goto M
	}
	a9 = 0
N:
	if am != 0 {
		goto O
	}
	an = al
P:
	ao = int32(uint32(an) >> 4)
	if ao != 0 {
		goto Q
	}
	ba = 0
R:
	if ao != 0 {
		goto S
	}
	ap = an
T:
	aq = int32(uint32(ap) >> 2)
	if aq != 0 {
		goto U
	}
	bb = 0
V:
	if aq != 0 {
		goto W
	}
	bc = ap
X:
	y = Y<<5 | base.B2i32(aj != a6) | a8 | a9 | ba | bb + base.B2i32(1 < uint32(bc))
n:
	z = base.I32_div_s(y+6, int32(7))
	if z <= s {
		q = c
		ar = s
		goto o
	}
	if c != l {
		goto Y
	}
Z:
	bd = z + 32
	be = Fn15905(m, bd, 8978111, 143)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if be != 0 {
		q = be
		ar = bd
		goto o
	}
	bu = 0
	bv = b
	goto f
z:
	if 49 < uint32(J) {
		goto aa
	}
	if !(uint32(w) <= 39) {
		F = 125
		G = 147
		H = c
		I = b
		goto d
	}
aa:
	if S == 0 {
		aL = w + aD
		goto A
	}
	bM = Fn14496(m, b, aD)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		g = c
		h = b
		goto b
	}
	goto j
o:
	if uint32(y+12) < 13 {
		goto ab
	}
	as = 0
ac:
	bf = Fn14495(m, b, 128)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bf == -1 {
		g = q
		h = b
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(as+q))) = uint8(bf)
	bg = as + 1
	if z != bg {
		as = bg
		goto ac
	}
	f = z
	e = q
	at = ar
	goto k
G:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aO {
		goto ad
	}
	a4 = W
ae:
	if X != 0 {
		goto af
	}
	a5 = 0
ag:
	y = a5
	goto n
ad:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = bQ
	x = Y
	aP = W
	aQ = aO
	aR = W
ah:
	if x != 0 {
		goto ai
	}
	aa = -1
aj:
	aS = 0
	aT = 16
	ab = *(*int32)(unsafe.Add(a, uint32(Z)))
	ac = int32(uint32(ab) >> (uint(aT) % 32))
	if ac != 0 {
		goto ak
	}
	aU = aS
al:
	aV = 0
	if ac != 0 {
		goto am
	}
	ad = ab
an:
	ae = int32(uint32(ad) >> 8)
	if ae != 0 {
		goto ao
	}
	aW = aV
ap:
	if ae != 0 {
		goto aq
	}
	af = ad
ar:
	ag = int32(uint32(af) >> 4)
	if ag != 0 {
		goto as
	}
	aX = 0
at:
	if ag != 0 {
		goto au
	}
	ah = af
av:
	ai = int32(uint32(ah) >> 2)
	if ai != 0 {
		goto aw
	}
	aY = 0
ax:
	if ai != 0 {
		goto ay
	}
	aZ = ah
az:
	if x != 0 {
		goto aA
	}
	a0 = aU | base.B2i32(ab != aV) | aW | aX | aY + base.B2i32(1 < uint32(aZ))
aB:
	a1 = (aa^-1)&32 + aP + a0
	a2 = 1
	a3 = aQ - a2
	if a3 != 0 {
		Z = Z + 4
		x = x - a2
		aP = a1
		aQ = a3
		aR = aa
		goto ah
	}
	a4 = a1
	goto ae
ai:
	aa = aR
	goto aj
ak:
	aU = aT
	goto al
am:
	ad = ac
	goto an
ao:
	aW = 8
	goto ap
aq:
	af = ae
	goto ar
as:
	aX = 4
	goto at
au:
	ah = ag
	goto av
aw:
	aY = 2
	goto ax
ay:
	aZ = ai
	goto az
aA:
	a0 = aS
	goto aB
af:
	a5 = a4
	goto ag
H:
	y = 0
	goto n
I:
	a8 = a7
	goto J
K:
	al = ak
	goto L
M:
	a9 = 8
	goto N
O:
	an = am
	goto P
Q:
	ba = 4
	goto R
S:
	ap = ao
	goto T
U:
	bb = 2
	goto V
W:
	bc = aq
	goto X
Y:
	Fn15908(m, c, 8978111, 141)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto Z
ab:
	f = 0
	e = q
	at = ar
	goto k
C:
	if l1 < bh {
		goto aC
	}
	if f < 2 {
		D = n
		goto p
	}
	bi = (f - 1) & 3
	if bi != 0 {
		goto aD
	}
	bn = f
	ax = n
aE:
	if uint32(f-2) < 3 {
		D = ax
		goto p
	}
	ay = ax
	az = bn + 4
aF:
	A = l0 + ay
	B = az + e
	bo = 5
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(B-bo))))
	C = 128
	bY = bX | C
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bY)
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(B-6))))
	b0 = bZ | C
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(b0)
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(B-7))))
	b2 = b1 | C
	*(*uint8)(unsafe.Add(a, uint32(A+2))) = uint8(b2)
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B-8))))
	b4 = b3 | C
	*(*uint8)(unsafe.Add(a, uint32(A+3))) = uint8(b4)
	bp = 4
	bq = ay + bp
	br = az - bp
	if bo < br {
		ay = bq
		az = br
		goto aF
	}
	D = bq
p:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l0+D))) = uint8(b5)
	E = D + 1
	goto D
aC:
	F = 164
	G = 107
	H = e
	I = b
	goto d
aD:
	bj = bi
	au = f
	av = n
aG:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(au+(e-1)))))
	bW = bV | 128
	*(*uint8)(unsafe.Add(a, uint32(l0+av))) = uint8(bW)
	aw = 1
	bk = av + aw
	bl = au - aw
	bm = bj - aw
	if bm != 0 {
		bj = bm
		au = bl
		av = bk
		goto aG
	}
	bn = bl
	ax = bk
	goto aE
}
func Fn14124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, z, j, av, aw, A, f, c, O, ax, P, ay, az, Q, aA, aB int32
	var R, aC, aD, aE, S, aF, aG, aH, B, aI, k, l, aJ, T, aK, n int32
	var U, aL, aM, V, C, W, o, X, p, Y, Z, aa, ab, g, q, D int32
	var r, E, aN, ac, ad, ae, s, af, F, ag, ah, t, u, G, v, w int32
	var H, aO, aP, aQ, aR, I, d, aS, aT, aU, aV, aW, ai, aX, aY, aj int32
	var e, aZ, a0, J, a1, ak, x, a2, al, a3, a4, a5, a6, a7, a8, h int32
	var i, K, y, a9, ba, am, an, bb, bc, ao, L, bd, be, ap, aq, ar int32
	var as, bf, at, au, b int32
	_ = a3
	N = 0
	if l3 == N {
		goto n
	}
	aK = m.G0
	n = aK - 80
	m.G0 = n
	if 0 < l2 {
		goto o
	}
p:
	C = 9299658
	W = 0
	if W < l2 {
		goto q
	}
	o = W
r:
	X = 3
	p = int32(uint32(l3)>>16) & 15
	switch p - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		g = o
		q = 1
		D = 9356698
		r = X
		E = C
		goto c
	default:
		b = -1
	}
b:
	m.G0 = n + 80
	return b
n:
	z = 0
	j = Fn16937(m, l1, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if j != 0 {
		goto v
	}
	T = z
w:
	return T
a:
	return 0
v:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
		goto x
	}
	A = j + 1
y:
	f = 0
z:
	c = f + A
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if O == 47 {
		goto A
	}
	Q = O
B:
	if Q&255 != 0 {
		goto C
	}
g:
	aA = Fn14309(m, l0, A, f)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if f-aA != 0 {
		goto h
	}
	R = 533
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC == 0 {
		goto D
	}
	aD = Fn14309(m, l0, 9299655, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 2 {
		goto h
	}
	S = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aF != 0 {
		A = c + S
		goto y
	}
	k = S
	l = R
d:
	Fn15908(m, j, 8986585, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	T = k
	goto w
x:
	k = 1
	l = 511
	goto d
E:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8986585, 536, 8457195)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 11, 524295, B, B)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	k = B
	l = 537
	goto d
h:
	goto E
C:
	f = f + 1
	goto z
A:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	if base.B2i32(uint32(ax-65) < 26) == 0 {
		goto i
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if P == 61 {
		goto g
	}
	if base.B2i32(uint32(P-65) < 26) == 0 {
		goto i
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if ay == 61 {
		goto g
	}
i:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = az
	goto B
D:
	k = 1
	l = R
	goto d
o:
	U = l2
F:
	aL = Fn14125(m, l0, 9300121, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		b = -1
		goto b
	}
	V = U - 1
	if V != 0 {
		U = V
		goto F
	}
	goto p
q:
	o = l2
	goto r
c:
	if l1 == 0 {
		goto G
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn16528(m, aN)
	a = m.M
	ad = 0
	if ad < ac {
		goto H
	}
	ae = ad
I:
	s = ae
J:
	if s <= 0 {
		goto K
	}
	af = l3 & 8388608
	if af != 0 {
		goto L
	}
	F = 1
M:
	if af != 0 {
		goto N
	}
	ag = 9156951
O:
	ah = 6291456
	t = l3 & ah
	u = o
	G = -1
	v = N
P:
	if l3&1048576 != 0 {
		goto Q
	}
	w = v
R:
	H = 0
	if l1 == H {
		goto S
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = Fn16528(m, aO)
	a = m.M
	if w < 0 {
		I = H
		goto j
	}
	if aP <= w {
		I = H
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = Fn16529(m, aQ, w)
	a = m.M
	I = aR
j:
	d = I
T:
	if G == -1 {
		e = u
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == aS {
		goto U
	}
	aV = Fn14125(m, l0, D, q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto V
	}
	if g == 0 {
		goto k
	}
	ai = g
W:
	aX = Fn14125(m, l0, 9300121, 1)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto X
	}
	b = -1
	goto b
l:
	g = Y
	q = ab
	D = Z
	r = p
	E = aa
	goto c
u:
	Y = 0
	Z = 9296934
	aa = C
	ab = 2
	goto l
t:
	g = 0
	q = p
	D = 9299655
	r = X
	E = C
	goto c
s:
	Y = 0
	Z = 9227519
	aa = 9227550
	ab = p
	goto l
G:
	s = 0
	goto J
H:
	ae = ac
	goto I
K:
	b = o
	goto b
L:
	F = 3
	goto M
N:
	ag = 9296845
	goto O
Y:
	b = at
	goto b
Q:
	w = s + (v ^ -1)
	goto R
S:
	d = 0
	goto T
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d == 0 {
		goto Z
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = a0
aa:
	if d == 0 {
		goto ab
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = a1
ac:
	x = Fn16144(m, J)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if base.B2i32(t == ah) == 0 {
		goto ad
	}
	ap = e
ae:
	if x != 0 {
		goto af
	}
	aq = l3 | 128
ag:
	if l3&16777216 != 0 {
		goto ah
	}
	ar = l3
ai:
	as = Fn14126(m, l0, ar, ak)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if as < 0 {
		goto aj
	}
	at = as + ap
	au = v + 1
	if au != s {
		u = at
		G = aZ
		v = au
		goto P
	}
	goto Y
U:
	aT = Fn14125(m, l0, E, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		e = u + r
		goto e
	}
	b = -1
	goto b
V:
	b = -1
	goto b
k:
	e = u + (g + q)
	goto e
X:
	aj = ai - 1
	if aj != 0 {
		ai = aj
		goto W
	}
	goto k
Z:
	J = 0
	goto aa
ab:
	ak = 0
	goto ac
ad:
	if x != 0 {
		goto ak
	}
	al = 1
al:
	if al != 0 {
		goto am
	}
	if base.B2i32(t == 2097152) == 0 {
		goto an
	}
	a7 = Fn16137(m, x)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = 25
	i = a7
f:
	K = -1
	y = Fn28022(m, i)
	a = m.M
	a9 = Fn14125(m, l0, i, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 == 0 {
		b = K
		goto b
	}
	if l3&33554432 == 0 {
		L = e
		goto m
	}
	if h <= y {
		L = e
		goto m
	}
	am = h - y
	an = am
ao:
	bb = Fn14125(m, l0, 9300121, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		b = K
		goto b
	}
	ao = an - 1
	if ao != 0 {
		an = ao
		goto ao
	}
	L = am + e
m:
	bd = Fn14125(m, l0, ag, F)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd == 0 {
		b = K
		goto b
	}
	ap = y + F + L
	goto ae
ak:
	al = base.B2i32(t == 4194304)
	goto al
am:
	a3 = Fn16143(m, n, 80, J, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	h = 0
	i = n
	goto f
an:
	if t != 0 {
		goto ap
	}
	a5 = Fn16136(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	h = 10
	i = a5
	goto f
ap:
	h = 0
	i = 9357320
	goto f
af:
	aq = l3
	goto ag
ah:
	ar = aq
	goto ai
aj:
	b = -1
	goto b
}
func Fn14740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eb, c, f, B, ec, ed, bG, ee, d, Q, R, ef, eg, t, u, j int32
	var aF, bH, aG, bI, C, D, bJ, bK, aH, bL, bM, aI, bN, bO, bP, bQ int32
	var bR, S, eh, bS, aJ, bT, aK, bU, aL, bV, bW, bX, bY, bZ, T, b0 int32
	var ei, U, b1, b2, aM, aN, V, b3, b4, ej, W, b5, b6, ek, X, b7 int32
	var b8, b9, ca, E, cb, el, Y, cc, aO, aP, Z, cd, ce, em, aa, cf int32
	var cg, en, ab, ch, ci, cj, l, ck, eo, ep, eq, aQ, er, e, cl, ac int32
	var ad, es, et, v, w, k, aR, cm, aS, cn, F, G, co, cp, aT, cq int32
	var cr, aU, cs, ct, cu, cv, cw, ae, eu, cx, aV, cy, aW, cz, aX, cA int32
	var cB, cC, cD, cE, af, cF, ev, ag, cG, cH, aY, aZ, ah, cI, cJ, ew int32
	var ai, cK, cL, ex, aj, cM, cN, cO, cP, H, cQ, ey, ak, cR, a0, a1 int32
	var al, cS, cT, ez, am, cU, cV, eA, an, cW, cX, cY, n, a2, cZ, eB int32
	var eC, eD, eE, g, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var b, c0, c1, c2, c3, c4, c5, a3, o, p, q, c6, a4, c7, c8, c9 int32
	var da, ao, db, a5, dc, a6, dd, a7, de, a8, df, a9, dg, I, ba, bb int32
	var bc, bd, r, dh, di, dj, dk, dl, dm, be, dn, ap, aq, ar, bf, do int32
	var dp, dq, dr, bg, ds, dt, du, dv, dw, bh, dx, bi, x, y, z, dy int32
	var J, bj, bk, bl, bm, bn, bo, K, L, dz, as, bp, dA, dB, N, at int32
	var au, av, aw, bq, br, dC, dD, dE, bs, bt, dF, eR, eS, h, eT, eU int32
	var eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, dG, e5, ax, bu, e6, dH int32
	var bv, O, bw int32
	var ay, e7, bx, P, dI, e8, A, dJ, e9, by, i, s, dK, fa, bz, dL int64
	var dM, dN, fb, az, dO, fc, bA, dP, aA, dQ, aB, fd, dR, fe, aC, dS int64
	var ff, bB, dT, dU, fg, dV, fh, dW, fi, dX, fj, bC, dY, fk, fl, dZ int64
	var fm, fn, aD, d0, fo, fp, d1, fq, fr, d2, bD, d3, fs, ft, d4, bE int64
	var d5, fu, fv, d6, fw, fx, aE, d7, fy, fz, d8, fA, fB, d9, ea, bF int64
	_ = ed
	eb = m.G0
	c = eb - 96
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(ec != 0) == 0 {
		goto l
	}
m:
	eo = Fn14451(m, l0, l1, 23369708, l3)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto c
	}
	O = eo
d:
	m.G0 = c + 96
	return O
n:
	eq = 23369708
	aQ = 0
	er = m.G0
	e = er - 16
	if l1 != 0 {
		goto o
	}
	cl = aQ
p:
	if cl == 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, _consts[51]))
	es = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if es&4 == 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v < w {
		goto t
	}
	k = w
u:
	if k <= 0 {
		af = aQ
		goto v
	}
	aR = ad
	cm = aQ
	aS = ac
	cn = k
w:
	F = *(*int32)(unsafe.Add(a, uint32(aR)))
	G = *(*int32)(unsafe.Add(a, uint32(aS)))
	co = F ^ G
	cp = 31
	aT = (F - G ^ G | co ^ F) >> (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aT
	cq = -1
	cr = aT ^ cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cr
	aU = (G ^ (F ^ (G - F) | co)) >> (uint(cp) % 32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aU
	cs = aU ^ cq
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cs
	ct = 1
	cu = cs&(aT|cm&cr) | aU&ct
	cv = 4
	cw = cn - ct
	if cw != 0 {
		aR = aR + cv
		cm = cu
		aS = aS + cv
		cn = cw
		goto w
	}
	af = cu
v:
	if v <= w {
		H = af
		goto e
	}
	cF = v - k
	if cF&1 != 0 {
		goto x
	}
	aY = af
	aZ = k
y:
	if cF == 1 {
		H = aY
		goto e
	}
	ah = ad + aZ<<2
	cI = v - aZ
	cJ = aY
z:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ew != 0 {
		goto A
	}
	ai = -1
B:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ai
	cK = -1
	cL = ai ^ cK
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cL
	ex = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if ex != 0 {
		goto C
	}
	aj = cK
D:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aj
	cM = aj ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cM
	cN = 1
	cO = cM&cN | aj&(cL&cN|cJ&ai)
	cP = cI - 2
	if cP != 0 {
		ah = ah + 8
		cI = cP
		cJ = cO
		goto z
	}
	H = cO
e:
	if w <= v {
		n = H
		goto a
	}
	cQ = w - k
	if cQ&1 != 0 {
		goto E
	}
	a0 = H
	a1 = k
F:
	if cQ == 1 {
		n = a0
		goto a
	}
	al = ac + a1<<2
	cS = w - a1
	cT = a0
G:
	ez = *(*int32)(unsafe.Add(a, uint32(al)))
	if ez != 0 {
		goto H
	}
	am = -1
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = am
	cU = -1
	cV = am ^ cU
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cV
	eA = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if eA != 0 {
		goto J
	}
	an = cU
K:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = an
	cW = an ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cW
	cX = cW | an&(cV|cT&am)
	cY = cS - 2
	if cY != 0 {
		al = al + 8
		cS = cY
		cT = cX
		goto G
	}
	n = cX
a:
	a2 = n
L:
	if a2 == 0 {
		goto M
	}
	if 0 < a2 {
		goto N
	}
	if l0 != l1 {
		goto O
	}
	b = f
P:
	if 13 <= B {
		goto Q
	}
R:
	c2 = 12
	if B <= c2 {
		goto S
	}
	c3 = B
T:
	c4 = c3 << 2
	c5 = 96 - c4
	if c5 == 0 {
		goto f
	}
	base.MemoryFill(m, c4+c, int32(0), c5)
f:
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(c)+80)))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	bx = ay + e7
	P = int64(*(*uint32)(unsafe.Add(a, uint32(c)+84)))
	dI = bx + P
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	dJ = dI + e8 - A
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dJ)
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	i = 32
	s = int64(*(*uint32)(unsafe.Add(a, uint32(c)+88)))
	dK = e9 + (A + by - bx) + dJ>>(uint(i)%64) + s
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dK)
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	dL = A + bz
	dM = P + by
	dN = fa + (dL - dM) + dK>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dN)
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	az = int64(*(*uint32)(unsafe.Add(a, uint32(c)+60)))
	dO = fb + (dI - (bz + (s + A))) + az + dN>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dO)
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	bA = 1
	dP = A << (uint(bA) % 64)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+64)))
	dQ = fc + (s + (by + (bx + P<<(uint(bA)%64) - dP)) - az) + aA + dO>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dQ)
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+68)))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dR = aB + (fd + (dL + dM + s<<(uint(bA)%64) - aA)) + dQ>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dR)
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+72)))
	dS = fe + (az + (s + bz + dP) - aB) + aC + dR>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(dS)
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+76)))
	dT = A + bB
	dU = ff + (aA + (az + dT) - aC) + dS>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+28)) = uint32(dU)
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	dV = fg + (aB + (aA + ay) - bB) + dU>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(dV)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	dW = fh + (aC + (P + aB - ay)) + dV>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(dW)
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	dX = fi + (bB + (s + aC - P)) + dW>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+40)) = uint32(dX)
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	bC = fj + (dT + ay - s) + dX>>(uint(i)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(bC)
	a3 = base.I32_wrap_i64(int64(uint64(bC) >> (uint(i) % 64)))
	if 0 < a3 {
		goto U
	}
	if 0 <= bC {
		bs = 1
		bt = 9623
		goto g
	}
	x = b
	y = b
	z = (a3^-1)*48 + 23370416
	dy = 12
	dY = 0
V:
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	dZ = fk + (dY + fl)
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(dZ)
	J = 4
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(z+J))))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(y+J))))
	aD = 32
	d0 = fm + fn + int64(uint64(dZ)>>(uint(aD)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+J))) = uint32(d0)
	bj = 8
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(z+bj))))
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(y+bj))))
	d1 = fo + fp + int64(uint64(d0)>>(uint(aD)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+bj))) = uint32(d1)
	bk = 12
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(z+bk))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(y+bk))))
	d2 = fq + fr + int64(uint64(d1)>>(uint(aD)%64))
	*(*uint32)(unsafe.Add(a, uint32(x+bk))) = uint32(d2)
	bD = int64(uint64(d2) >> (uint(aD) % 64))
	bl = 16
	bm = x + bl
	bn = z + bl
	bo = y + bl
	K = dy - J
	if uint32(J) <= uint32(K) {
		x = bm
		y = bo
		z = bn
		dy = K
		dY = bD
		goto V
	}
	if K == 0 {
		bF = bD
		goto h
	}
	d3 = bD
	L = 0
	dz = K
W:
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(bn+L))))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(bo+L))))
	d4 = fs + (d3 + ft)
	*(*uint32)(unsafe.Add(a, uint32(bm+L))) = uint32(d4)
	bE = int64(uint64(d4) >> 32)
	as = L + 4
	bp = dz - 1
	if bp != 0 {
		d3 = bE
		L = as
		dz = bp
		goto W
	}
	if uint32(K) < 4 {
		bF = bE
		goto h
	}
	dA = 0
	dB = dA
	d5 = bE
	N = dA
X:
	at = N + (bm + as)
	au = N + (bn + as)
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(au))))
	av = N + (bo + as)
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	d6 = fu + (d5 + fv)
	*(*uint32)(unsafe.Add(a, uint32(at))) = uint32(d6)
	aw = 4
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(au+aw))))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(av+aw))))
	aE = 32
	d7 = fw + (fx + int64(uint64(d6)>>(uint(aE)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+aw))) = uint32(d7)
	bq = 8
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(au+bq))))
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(av+bq))))
	d8 = fy + (fz + int64(uint64(d7)>>(uint(aE)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+bq))) = uint32(d8)
	br = 12
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(au+br))))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(av+br))))
	d9 = fA + (fB + int64(uint64(d8)>>(uint(aE)%64)))
	*(*uint32)(unsafe.Add(a, uint32(at+br))) = uint32(d9)
	ea = int64(uint64(d9) >> (uint(aE) % 64))
	dC = dB + aw
	if bp != dC {
		dB = dC
		d5 = ea
		N = N + 16
		goto X
	}
	bF = ea
h:
	dD = base.I32_wrap_i64(bF)
	if dD != 0 {
		goto Y
	}
	dE = 9624
Z:
	bs = dD
	bt = dE
g:
	if bs != 0 {
		goto aa
	}
	dF = c
ab:
	eR = m.T0[bt].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, b, 23370416, 12)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto c
	}
	if eR != 0 {
		goto ac
	}
	h = c
ad:
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e4
	dG = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = dG
	bu = e5 + 48 - 4
ae:
	e6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if e6 != 0 {
		bv = ax
		goto af
	}
	dH = 1
	if dH < ax {
		ax = ax - dH
		bu = bu - 4
		goto ae
	}
	bv = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bv
	if bv == 0 {
		goto ag
	}
i:
	O = 1
	goto d
l:
	ed = 23370288
	bG = 0
	ee = m.G0
	d = ee - 16
	if l1 == 0 {
		goto ah
	}
	Q = *(*int32)(unsafe.Add(a, _consts[54]))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ef&4 == 0 {
		goto ai
	}
aj:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	if t < u {
		goto ak
	}
	j = u
al:
	if j <= 0 {
		T = bG
		goto am
	}
	aF = R
	bH = bG
	aG = Q
	bI = j
an:
	C = *(*int32)(unsafe.Add(a, uint32(aF)))
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	bJ = C ^ D
	bK = 31
	aH = (C - D ^ D | bJ ^ C) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	bL = -1
	bM = aH ^ bL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bM
	aI = (D ^ (C ^ (D - C) | bJ)) >> (uint(bK) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	bN = aI ^ bL
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bN
	bO = 1
	bP = bN&(aH|bH&bM) | aI&bO
	bQ = 4
	bR = bI - bO
	if bR != 0 {
		aF = aF + bQ
		bH = bP
		aG = aG + bQ
		bI = bR
		goto an
	}
	T = bP
am:
	if t <= u {
		E = T
		goto j
	}
	b0 = t - j
	if b0&1 != 0 {
		goto ao
	}
	aM = T
	aN = j
ap:
	if b0 == 1 {
		E = aM
		goto j
	}
	V = R + aN<<2
	b3 = t - aN
	b4 = aM
aq:
	ej = *(*int32)(unsafe.Add(a, uint32(V)))
	if ej != 0 {
		goto ar
	}
	W = -1
as:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = W
	b5 = -1
	b6 = W ^ b5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b6
	ek = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if ek != 0 {
		goto at
	}
	X = b5
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = X
	b7 = X ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b7
	b8 = 1
	b9 = b7&b8 | X&(b6&b8|b4&W)
	ca = b3 - 2
	if ca != 0 {
		V = V + 8
		b3 = ca
		b4 = b9
		goto aq
	}
	E = b9
j:
	if u <= t {
		l = E
		goto b
	}
	cb = u - j
	if cb&1 != 0 {
		goto av
	}
	aO = E
	aP = j
aw:
	if cb == 1 {
		l = aO
		goto b
	}
	Z = Q + aP<<2
	cd = u - aP
	ce = aO
ax:
	em = *(*int32)(unsafe.Add(a, uint32(Z)))
	if em != 0 {
		goto ay
	}
	aa = -1
az:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	cf = -1
	cg = aa ^ cf
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cg
	en = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if en != 0 {
		goto aA
	}
	ab = cf
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ch = ab ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ch
	ci = ch | ab&(cg|ce&aa)
	cj = cd - 2
	if cj != 0 {
		Z = Z + 8
		cd = cj
		ce = ci
		goto ax
	}
	l = ci
b:
	ck = l
aC:
	if ck < 0 {
		goto n
	}
	goto m
ah:
	ck = 0 - base.B2i32(l1 == 0)
	goto aC
aD:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, _consts[55]))
	bS = S - eh
	if bS != 0 {
		l = bS
		goto b
	}
	aJ = 0
	if S <= aJ {
		l = aJ
		goto b
	}
	bT = S<<2 - 4
	aK = bT + Q
	bU = S + 1
	aL = R + bT
aE:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bV == bW {
		goto aF
	}
	if uint32(bW) < uint32(bV) {
		goto aG
	}
	bZ = -1
aH:
	l = bZ
	goto b
ai:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if eg&4 == 0 {
		goto aD
	}
	goto aj
ak:
	j = t
	goto al
aF:
	bX = 4
	bY = bU - 1
	if 2 <= bY {
		aK = aK - bX
		bU = bY
		aL = aL - bX
		goto aE
	}
	l = aJ
	goto b
aG:
	bZ = 1
	goto aH
ao:
	ei = *(*int32)(unsafe.Add(a, uint32(R+j<<2)))
	if ei != 0 {
		goto aI
	}
	U = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	b1 = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b1
	b2 = 1
	aM = b1&b2 | U&T
	aN = j + b2
	goto ap
aI:
	U = 0
	goto aJ
ar:
	W = 0
	goto as
at:
	X = 0
	goto au
av:
	el = *(*int32)(unsafe.Add(a, uint32(Q+j<<2)))
	if el != 0 {
		goto aK
	}
	Y = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Y
	cc = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cc
	aO = cc | Y&E
	aP = j + 1
	goto aw
aK:
	Y = 0
	goto aL
ay:
	aa = 0
	goto az
aA:
	ab = 0
	goto aB
c:
	return 0
o:
	cl = eq
	goto p
q:
	a2 = base.B2i32(l1 == 0) - 0
	goto L
aM:
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = ae - eu
	if cx != 0 {
		n = cx
		goto a
	}
	aV = 0
	if ae <= aV {
		n = aV
		goto a
	}
	cy = ae<<2 - 4
	aW = cy + ac
	cz = ae + 1
	aX = ad + cy
aN:
	cA = *(*int32)(unsafe.Add(a, uint32(aX)))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cA == cB {
		goto aO
	}
	if uint32(cB) < uint32(cA) {
		goto aP
	}
	cE = -1
aQ:
	n = cE
	goto a
r:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if et&4 == 0 {
		goto aM
	}
	goto s
t:
	k = v
	goto u
aO:
	cC = 4
	cD = cz - 1
	if 2 <= cD {
		aW = aW - cC
		cz = cD
		aX = aX - cC
		goto aN
	}
	n = aV
	goto a
aP:
	cE = 1
	goto aQ
x:
	ev = *(*int32)(unsafe.Add(a, uint32(ad+k<<2)))
	if ev != 0 {
		goto aR
	}
	ag = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	cG = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cG
	cH = 1
	aY = cG&cH | ag&af
	aZ = k + cH
	goto y
aR:
	ag = 0
	goto aS
A:
	ai = 0
	goto B
C:
	aj = 0
	goto D
E:
	ey = *(*int32)(unsafe.Add(a, uint32(ac+k<<2)))
	if ey != 0 {
		goto aT
	}
	ak = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	cR = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cR
	a0 = cR | ak&H
	a1 = k + 1
	goto F
aT:
	ak = 0
	goto aU
H:
	am = 0
	goto I
J:
	an = 0
	goto K
M:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cZ
	goto i
N:
	if l0 == l1 {
		O = 1
		goto d
	}
	eB = Fn14411(m, l0, l1)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto c
	}
	O = base.B2i32(eB != 0)
	goto d
O:
	eD = Fn14412(m, l0, 12)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto c
	}
	if eD != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)))
		eF = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(g))) = eF
		eG = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = eG
		eH = *(*int32)(unsafe.Add(a, uint32(f)+8))
		*(*int32)(unsafe.Add(a, uint32(g)+8)) = eH
		eI = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = eI
		eJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = eJ
		eK = *(*int32)(unsafe.Add(a, uint32(f)+20))
		*(*int32)(unsafe.Add(a, uint32(g)+20)) = eK
		eL = *(*int32)(unsafe.Add(a, uint32(f)+24))
		*(*int32)(unsafe.Add(a, uint32(g)+24)) = eL
		eM = *(*int32)(unsafe.Add(a, uint32(f)+28))
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = eM
		eN = *(*int32)(unsafe.Add(a, uint32(f)+32))
		*(*int32)(unsafe.Add(a, uint32(g)+32)) = eN
		eO = *(*int32)(unsafe.Add(a, uint32(f)+36))
		*(*int32)(unsafe.Add(a, uint32(g)+36)) = eO
		eP = *(*int32)(unsafe.Add(a, uint32(f)+40))
		*(*int32)(unsafe.Add(a, uint32(g)+40)) = eP
		eQ = *(*int32)(unsafe.Add(a, uint32(f)+44))
		*(*int32)(unsafe.Add(a, uint32(g)+44)) = eQ
		b = g
		goto P
	}
	O = 0
	goto d
Q:
	c0 = B<<2 - 48
	if c0 != 0 {
		goto aV
	}
aW:
	if 23 < uint32(B) {
		goto f
	}
	goto R
aV:
	c1 = 48
	base.MemoryCopy(m, c+c1, f+c1, c0)
	goto aW
S:
	c3 = c2
	goto T
U:
	o = b
	p = b
	q = a3*48 + 23370368
	c6 = 12
	a4 = 0
aX:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	c8 = c7 - a4
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c8 - c9
	if uint32(c7) < uint32(a4) {
		goto aY
	}
	da = 0
aZ:
	ao = 4
	db = *(*int32)(unsafe.Add(a, uint32(p+ao)))
	a5 = da - base.B2i32(uint32(c8) < uint32(c9)) + db
	dc = *(*int32)(unsafe.Add(a, uint32(q+ao)))
	*(*int32)(unsafe.Add(a, uint32(o+4))) = a5 - dc
	a6 = 8
	dd = *(*int32)(unsafe.Add(a, uint32(p+a6)))
	a7 = dd - base.B2i32(uint32(a5) < uint32(dc)) - base.B2i32(uint32(db) < uint32(a5))
	de = *(*int32)(unsafe.Add(a, uint32(q+a6)))
	*(*int32)(unsafe.Add(a, uint32(o+a6))) = a7 - de
	a8 = 12
	df = *(*int32)(unsafe.Add(a, uint32(p+a8)))
	a9 = df - base.B2i32(uint32(a7) < uint32(de)) - base.B2i32(uint32(dd) < uint32(a7))
	dg = *(*int32)(unsafe.Add(a, uint32(q+a8)))
	*(*int32)(unsafe.Add(a, uint32(o+a8))) = a9 - dg
	I = base.B2i32(uint32(a9) < uint32(dg)) + base.B2i32(uint32(df) < uint32(a9))
	ba = 16
	bb = o + ba
	bc = q + ba
	bd = p + ba
	r = c6 - ao
	if uint32(ao) <= uint32(r) {
		o = bb
		p = bd
		q = bc
		c6 = r
		a4 = I
		goto aX
	}
	if r == 0 {
		bi = I
		goto k
	}
	if r&1 != 0 {
		goto a0
	}
	dk = bb
	dl = bd
	dm = bc
	be = I
	dn = r
a1:
	if r == 1 {
		bi = be
		goto k
	}
	ap = dk
	aq = dl
	ar = dm
	bf = be
	do = dn
a2:
	dp = *(*int32)(unsafe.Add(a, uint32(aq)))
	dq = dp - bf
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = dq - dr
	bg = 4
	ds = *(*int32)(unsafe.Add(a, uint32(aq+bg)))
	dt = base.B2i32(uint32(dq) < uint32(dr)) + base.B2i32(uint32(dp) < uint32(bf))
	du = ds - dt
	dv = *(*int32)(unsafe.Add(a, uint32(ar+bg)))
	*(*int32)(unsafe.Add(a, uint32(ap+bg))) = du - dv
	dw = base.B2i32(uint32(du) < uint32(dv)) + base.B2i32(uint32(ds) < uint32(dt))
	bh = 8
	dx = do - 2
	if dx != 0 {
		ap = ap + bh
		aq = aq + bh
		ar = ar + bh
		bf = dw
		do = dx
		goto a2
	}
	bi = dw
k:
	bs = bi
	bt = 9623
	goto g
aY:
	da = -1
	goto aZ
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	di = dh - I
	dj = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = di - dj
	bw = 20
	dk = o + bw
	dl = p + bw
	dm = q + bw
	be = base.B2i32(uint32(di) < uint32(dj)) + base.B2i32(uint32(dh) < uint32(I))
	dn = r - 1
	goto a1
Y:
	dE = 9623
	goto Z
aa:
	dF = b
	goto ab
ac:
	h = dF
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn15393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, ac, b, k, q, l, F, G, r, ad, H, ae, I, af, J, ag int32
	var K, L, N, s, n, ah, O, t, P, u, ai, Q, aj, v, R, S int32
	var ak, T, al, U, V, am, W, X, Y, w, an, ao, x, h, i, d int32
	var f, e, o, y, Z, ap, z, g, j, A, B, aa, p, C, ab, aq int32
	var D, ar int32
	var c, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	E = 0
	ac = m.G0
	b = ac - 480
	m.G0 = b
	k = l1
	q = E
	for {
		l = b + 288 + q
		F = 1
		G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
		r = 4
		ad = int32(uint32(G) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+F))) = uint8(ad)
		H = 15
		ae = G & H
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ae)
		I = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
		af = int32(uint32(I) >> (uint(r) % 32))
		*(*uint8)(unsafe.Add(a, uint32(l+3))) = uint8(af)
		J = 2
		ag = I & H
		*(*uint8)(unsafe.Add(a, uint32(l+J))) = uint8(ag)
		K = q + r
		if K != 64 {
			k = k + J
			q = K
			continue
		}
		break
		break
	}
	L = 0
	N = L
	s = L
	for {
		n = b + 288 + s
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		O = ah + N
		t = 8
		P = O + t
		u = 240
		ai = O - P&u
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ai)
		Q = n + 1
		aj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		v = 4
		R = aj + base.I32_extend8_s(P)>>(uint(v)%32)
		S = R + t
		ak = R - S&u
		*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(ak)
		T = n + 2
		al = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
		U = al + base.I32_extend8_s(S)>>(uint(v)%32)
		V = U + t
		am = U - V&u
		*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(am)
		W = base.I32_extend8_s(V) >> (uint(v) % 32)
		X = s + 3
		if X != 63 {
			N = W
			s = X
			continue
		}
		break
		break
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = c
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = c
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = Y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+351)))
	ao = an + W
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(ao)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = c
	x = l0 + 120
	h = l0 + 80
	i = l0 + 40
	d = b + 208
	f = b + 168
	e = b + 248
	o = w
	y = E
	for {
		Z = b + 8
		ap = int32(*(*int8)(unsafe.Add(a, uint32(b+288+o))))
		Fn15396(m, Z, y, ap)
		a = m.M
		z = b + 128
		Fn15397(m, z, l0, Z)
		a = m.M
		Fn15398(m, l0, z, e)
		a = m.M
		Fn15398(m, i, f, d)
		a = m.M
		Fn15398(m, h, d, e)
		a = m.M
		Fn15398(m, x, z, f)
		a = m.M
		if uint32(o) < 62 {
			o = o + 2
			y = y + 1
			continue
		}
		break
		break
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aG
	g = b + 128
	j = b + 360
	Fn15399(m, g, j)
	a = m.M
	Fn15398(m, j, g, e)
	a = m.M
	A = b + 400
	Fn15398(m, A, f, d)
	a = m.M
	B = b + 440
	Fn15398(m, B, d, e)
	a = m.M
	Fn15399(m, g, j)
	a = m.M
	Fn15398(m, j, g, e)
	a = m.M
	Fn15398(m, A, f, d)
	a = m.M
	Fn15398(m, B, d, e)
	a = m.M
	Fn15399(m, g, j)
	a = m.M
	Fn15398(m, j, g, e)
	a = m.M
	Fn15398(m, A, f, d)
	a = m.M
	Fn15398(m, B, d, e)
	a = m.M
	Fn15399(m, g, j)
	a = m.M
	Fn15398(m, l0, g, e)
	a = m.M
	Fn15398(m, i, f, d)
	a = m.M
	Fn15398(m, h, d, e)
	a = m.M
	Fn15398(m, x, g, f)
	a = m.M
	aa = 0
	p = aa
	C = aa
	for {
		ab = b + 8
		aq = int32(*(*int8)(unsafe.Add(a, uint32(b+288+p))))
		Fn15396(m, ab, C, aq)
		a = m.M
		D = b + 128
		Fn15397(m, D, l0, ab)
		a = m.M
		Fn15398(m, l0, D, e)
		a = m.M
		Fn15398(m, i, f, d)
		a = m.M
		Fn15398(m, h, d, e)
		a = m.M
		Fn15398(m, x, D, f)
		a = m.M
		if uint32(p) < 62 {
			p = p + 2
			C = C + 1
			continue
		}
		break
		break
	}
	Fn15911(m, b+288, 64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		return
	}
	m.G0 = b + 480
	return
}
func Fn15397(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, c, d, e, f, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, b, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y + Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aa + ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ac + ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ae + af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ag + ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ak + al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ao + ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aq - ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = as - at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = au - av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aw - ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ay - az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = aA - aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aC - aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aE - aF
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aG - aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = aI - aJ
	c = 80
	Fn15398(m, l0+c, l0, l2)
	a = m.M
	d = 40
	e = l0 + d
	Fn15398(m, e, e, l2+d)
	a = m.M
	f = 120
	Fn15398(m, l0+f, l2+c, l1+f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g - h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i - j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k - l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p - q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r - s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t - u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v - w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = x - y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = x + y
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v + w
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = t + u
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r + s
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p + q
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n + o
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = k + l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + j
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g + h
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = z + A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A - z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	b = 1
	C = aT << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B + C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	E = aS << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = D + E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	G = aR << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = F + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	I = aQ << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = H + I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	K = aP << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = J + K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	N = aO << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = L + N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	P = aN << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	R = aM << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Q + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	T = aL << (uint(b) % 32)
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = S + T
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = C - B
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = E - D
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = G - F
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = I - H
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = K - J
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = N - L
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = P - O
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = R - Q
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = T - S
	U = aK << (uint(b) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = U - V
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = U + V
	return
}
func Fn15431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dN, c, bn, dO, g, e, dP, d, dQ, b, dR, dS, dT, bo, G, E int32
	var dU, H, I, f, J, K, F, Z, bp, dV, dW, dX, dY, dZ int32
	var d0, d1, d2, d3, d4, d5, d6, d7, d8, L, d9, N, ea, O, aa, eb int64
	var ec, ed, ee, bq, ef, eg, eh, ei, br, ej, ek, el, em, bs, en, eo int64
	var ep, eq, bt, er, es, et, eu, bu, ev, ew, ex, ey, bv, ez, eA, eB int64
	var eC, bw, P, Q, ab, ac, ad, Y, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, bx, eD, eE, R, ap, eF, eG, aq, eH, eI, ar, eJ, eK int64
	var as, eL, eM, by, eN, eO, at, eP, eQ, au, eR, eS, i, j, bz, bA int64
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, eT, eU, S, av, eV, eW int64
	var aw, eX, eY, ax, eZ, e0, ay, e1, e2, bL, e3, e4, az, e5, e6, aA int64
	var e7, e8, k, l, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int64
	var e9, fa, T, aB, fb, fc, aC, fd, fe, aD, ff, fg, aE, fh, fi, bY int64
	var fj, fk, aF, fl, fm, aG, fn, fo, n, o, bZ, b0, b1, b2, b3, b4 int64
	var b5, b6, b7, b8, b9, ca, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, U, aH, fB, fC, aI, fD, fE, aJ, fF, fG, aK, fH, fI, cb int64
	var fJ, fK, aL, fL, fM, aM, fN, fO, p, q, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, cn, fP, fQ, h, r, fR, fS, fT, fU, fV, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, aN, gf, gg, aO, gh, gi, aP, gj, gk, aQ, gl, gm, co, gn int64
	var gp, aR, gq, gr, aS, gs, gt, s, t, cp, cq, cr, cs, ct, cu, cv int64
	var cw, cx, cy, cz, cA, gu, gv, aT, gw, gx, aU, gy, gz, aV, gA, gB int64
	var aW, gC, gD, cB, gE, gF, aX, gG, gH, aY, gI, gJ, u, v, cC, cD int64
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, gK, gL, V, aZ, gM, gN int64
	var a0, gO, gP, a1, gQ, gR, a2, gS, gT, cO, gU, gV, a3, gW, gX, a4 int64
	var gY, gZ, w, x, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int64
	var g0, g1, W, a5, g2, g3, a6, g4, g5, a7, g6, g7, a8, g8, g9, c1 int64
	var ha, hb, a9, hc, hd, ba, he, hf, y, z, c2, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, de, bb, df, bc, dg, bd, dh, be, di, dj int64
	var dk, bf, dl, bg, dm, A, B, dn, do, dp, dq, dr, ds, dt, du, dv int64
	var dw, dx, dy, hg, hh, X, bh, hi, hj, bi, hk, hl, bj, hm, hn, bk int64
	var ho, hp, dz, hq, hr, bl, hs, ht, bm, hu, hv, C, D, dA, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int64
	_, _, _, _ = dQ, dR, dS, dU
	dN = m.G0
	c = dN - 320
	m.G0 = c
	d0 = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = d6
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	dO = bn & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+248)) = uint8(dO)
	g = l0 - -64
	e = c + 192
	d7 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	L = 32
	d9 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	N = 40
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	O = 48
	aa = d7 | d8<<(uint(L)%64) | d9<<(uint(N)%64) | ea<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g))) = aa
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+7)))
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	ee = int64(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	bq = eb | ec<<(uint(L)%64) | ed<<(uint(N)%64) | ee<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bq
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(e)+14)))
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	eh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	ei = int64(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	br = ef | eg<<(uint(L)%64) | eh<<(uint(N)%64) | ei<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = br
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(e)+21)))
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(e)+25)))
	el = int64(*(*uint8)(unsafe.Add(a, uint32(e)+26)))
	em = int64(*(*uint8)(unsafe.Add(a, uint32(e)+27)))
	bs = ej | ek<<(uint(L)%64) | el<<(uint(N)%64) | em<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bs
	en = int64(*(*uint32)(unsafe.Add(a, uint32(e)+28)))
	eo = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(e)+33)))
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(e)+34)))
	bt = en | eo<<(uint(L)%64) | ep<<(uint(N)%64) | eq<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bt
	er = int64(*(*uint32)(unsafe.Add(a, uint32(e)+35)))
	es = int64(*(*uint8)(unsafe.Add(a, uint32(e)+39)))
	et = int64(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	eu = int64(*(*uint8)(unsafe.Add(a, uint32(e)+41)))
	bu = er | es<<(uint(L)%64) | et<<(uint(N)%64) | eu<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bu
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(e)+42)))
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(e)+46)))
	ex = int64(*(*uint8)(unsafe.Add(a, uint32(e)+47)))
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	bv = ev | ew<<(uint(L)%64) | ex<<(uint(N)%64) | ey<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bv
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(e)+49)))
	eA = int64(*(*uint8)(unsafe.Add(a, uint32(e)+53)))
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(e)+55)))
	bw = ez | (eA<<(uint(L)%64) | eB<<(uint(N)%64)) | eC&255<<(uint(O)%64)
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = bw
	P = 72057594037927935
	Q = 1
	ab = base.I64_extend_i32_u(base.B2i32(uint64(aa-P) < uint64(aa))) - Q
	ac = ab + bq
	ad = ab + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(ab))) + base.I64_extend_i32_u(base.B2i32(uint64(ac-P) < uint64(ac))) - Q
	Y = 63
	ae = ad + br
	af = ad>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(ae-P) < uint64(ae))) - Q
	ag = af + bs
	ah = af>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(ag-P) < uint64(ag))) - Q
	ai = ah + bt
	aj = ah>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah))) + base.I64_extend_i32_u(base.B2i32(uint64(ai-72057594037927934) < uint64(ai))) - Q
	ak = aj + bu
	al = aj>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(ak-P) < uint64(ak))) - Q
	am = al + bv&P
	an = al>>(uint(Y)%64) + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))) + base.I64_extend_i32_u(base.B2i32(uint64(am-P) < uint64(am))) - Q
	ao = an + bw
	if an>>(uint(Y)%64)+base.I64_extend_i32_u(base.B2i32(uint64(ao) < uint64(an)))+base.I64_extend_i32_u(base.B2i32(uint64(ao-P) < uint64(ao))) != Q {
		goto b
	}
	bx = 0
c:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+248)))
	Fn15411(m, l0, g)
	a = m.M
	d = l0 + 128
	dQ = 23439376
	eD = *(*int64)(unsafe.Add(a, _consts[57]))
	eE = *(*int64)(unsafe.Add(a, uint32(l0)))
	R = 144115188075855870
	ap = eD - eE + R
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	eF = *(*int64)(unsafe.Add(a, _consts[58]))
	eG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aq = eF - eG + R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aq
	eH = *(*int64)(unsafe.Add(a, _consts[59]))
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ar = eH - eI + R
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ar
	eJ = *(*int64)(unsafe.Add(a, _consts[60]))
	eK = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	as = eJ - eK + R
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = as
	eL = *(*int64)(unsafe.Add(a, _consts[61]))
	eM = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	by = eL - eM + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = by
	eN = *(*int64)(unsafe.Add(a, _consts[62]))
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	at = eN - eO + R
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = at
	eP = *(*int64)(unsafe.Add(a, _consts[63]))
	eQ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	au = eP - eQ + R
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = au
	eR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	eS = *(*int64)(unsafe.Add(a, _consts[64]))
	i = 72057594037927935
	j = 56
	bz = ar&i + int64(uint64(aq)>>(uint(j)%64))
	bA = as&i + int64(uint64(ar)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(bz)>>(uint(j)%64)) + bA&i
	bB = aq&i + int64(uint64(ap)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bz&i + int64(uint64(bB)>>(uint(j)%64))
	bC = au&i + int64(uint64(at)>>(uint(j)%64))
	bD = eS - eR + R
	bE = int64(uint64(au)>>(uint(j)%64)) + bD&i
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(bC)>>(uint(j)%64)) + bE&i
	bF = int64(uint64(bD) >> (uint(j) % 64))
	bG = ap&i + bF
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bB&i + int64(uint64(bG)>>(uint(j)%64))
	bH = int64(uint64(bE) >> (uint(j) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = bH + bG&i
	bI = bF + by
	bJ = at&i + int64(uint64(bI)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bC&i + int64(uint64(bJ)>>(uint(j)%64))
	bK = bI&i + int64(uint64(as)>>(uint(j)%64)) + bH
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bJ&i + int64(uint64(bK)>>(uint(j)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bK&i + int64(uint64(bA)>>(uint(j)%64))
	b = l0 + 192
	Fn15410(m, b, l0, 39081)
	a = m.M
	dR = 23439248
	eT = *(*int64)(unsafe.Add(a, _consts[65]))
	eU = *(*int64)(unsafe.Add(a, uint32(b)))
	S = 144115188075855870
	av = eT - eU + S
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	eV = *(*int64)(unsafe.Add(a, _consts[66]))
	eW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aw = eV - eW + S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	eX = *(*int64)(unsafe.Add(a, _consts[67]))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ax = eX - eY + S
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	eZ = *(*int64)(unsafe.Add(a, _consts[68]))
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ay = eZ - e0 + S
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	e1 = *(*int64)(unsafe.Add(a, _consts[69]))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bL = e1 - e2 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bL
	e3 = *(*int64)(unsafe.Add(a, _consts[70]))
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	az = e3 - e4 + S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	e5 = *(*int64)(unsafe.Add(a, _consts[71]))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aA = e5 - e6 + S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e8 = *(*int64)(unsafe.Add(a, _consts[72]))
	k = 72057594037927935
	l = 56
	bM = ax&k + int64(uint64(aw)>>(uint(l)%64))
	bN = ay&k + int64(uint64(ax)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(bM)>>(uint(l)%64)) + bN&k
	bO = aw&k + int64(uint64(av)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bM&k + int64(uint64(bO)>>(uint(l)%64))
	bP = aA&k + int64(uint64(az)>>(uint(l)%64))
	bQ = e8 - e7 + S
	bR = int64(uint64(aA)>>(uint(l)%64)) + bQ&k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(bP)>>(uint(l)%64)) + bR&k
	bS = int64(uint64(bQ) >> (uint(l) % 64))
	bT = av&k + bS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO&k + int64(uint64(bT)>>(uint(l)%64))
	bU = int64(uint64(bR) >> (uint(l) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU + bT&k
	bV = bS + bL
	bW = az&k + int64(uint64(bV)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP&k + int64(uint64(bW)>>(uint(l)%64))
	bX = bV&k + int64(uint64(ay)>>(uint(l)%64)) + bU
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW&k + int64(uint64(bX)>>(uint(l)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX&k + int64(uint64(bN)>>(uint(l)%64))
	dS = 23439376
	e9 = *(*int64)(unsafe.Add(a, _consts[57]))
	fa = *(*int64)(unsafe.Add(a, uint32(b)))
	T = 144115188075855870
	aB = e9 - fa + T
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	fb = *(*int64)(unsafe.Add(a, _consts[58]))
	fc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aC = fb - fc + T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	fd = *(*int64)(unsafe.Add(a, _consts[59]))
	fe = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aD = fd - fe + T
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	ff = *(*int64)(unsafe.Add(a, _consts[60]))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aE = ff - fg + T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	fh = *(*int64)(unsafe.Add(a, _consts[61]))
	fi = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bY = fh - fi + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bY
	fj = *(*int64)(unsafe.Add(a, _consts[62]))
	fk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	aF = fj - fk + T
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	fl = *(*int64)(unsafe.Add(a, _consts[63]))
	fm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aG = fl - fm + T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	fn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fo = *(*int64)(unsafe.Add(a, _consts[64]))
	n = 72057594037927935
	o = 56
	bZ = aD&n + int64(uint64(aC)>>(uint(o)%64))
	b0 = aE&n + int64(uint64(aD)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(bZ)>>(uint(o)%64)) + b0&n
	b1 = aC&n + int64(uint64(aB)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ&n + int64(uint64(b1)>>(uint(o)%64))
	b2 = aG&n + int64(uint64(aF)>>(uint(o)%64))
	b3 = fo - fn + T
	b4 = int64(uint64(aG)>>(uint(o)%64)) + b3&n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(b2)>>(uint(o)%64)) + b4&n
	b5 = int64(uint64(b3) >> (uint(o) % 64))
	b6 = aB&n + b5
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1&n + int64(uint64(b6)>>(uint(o)%64))
	b7 = int64(uint64(b4) >> (uint(o) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7 + b6&n
	b8 = b5 + bY
	b9 = aF&n + int64(uint64(b8)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b2&n + int64(uint64(b9)>>(uint(o)%64))
	ca = b8&n + int64(uint64(aE)>>(uint(o)%64)) + b7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9&n + int64(uint64(ca)>>(uint(o)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ca&n + int64(uint64(b0)>>(uint(o)%64))
	Fn15409(m, l0, d, b)
	a = m.M
	fp = Fn15419(m, b, l0)
	a = m.M
	Fn15409(m, l0, b, d)
	a = m.M
	dT = m.G0
	bo = -64
	G = dT + bo
	m.G0 = G
	fq = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(G)+56)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(G)+48)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(G))) = fx
	Fn15413(m, G)
	a = m.M
	fy = *(*int64)(unsafe.Add(a, uint32(G)))
	m.G0 = G - bo
	E = c + 256
	dU = 23439248
	fz = *(*int64)(unsafe.Add(a, _consts[65]))
	fA = *(*int64)(unsafe.Add(a, uint32(l0)))
	U = 144115188075855870
	aH = fz - fA + U
	*(*int64)(unsafe.Add(a, uint32(E))) = aH
	fB = *(*int64)(unsafe.Add(a, _consts[66]))
	fC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aI = fB - fC + U
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = aI
	fD = *(*int64)(unsafe.Add(a, _consts[67]))
	fE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	aJ = fD - fE + U
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = aJ
	fF = *(*int64)(unsafe.Add(a, _consts[68]))
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	aK = fF - fG + U
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = aK
	fH = *(*int64)(unsafe.Add(a, _consts[69]))
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	cb = fH - fI + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = cb
	fJ = *(*int64)(unsafe.Add(a, _consts[70]))
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	aL = fJ - fK + U
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = aL
	fL = *(*int64)(unsafe.Add(a, _consts[71]))
	fM = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aM = fL - fM + U
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = aM
	fN = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fO = *(*int64)(unsafe.Add(a, _consts[72]))
	p = 72057594037927935
	q = 56
	cc = aJ&p + int64(uint64(aI)>>(uint(q)%64))
	cd = aK&p + int64(uint64(aJ)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = int64(uint64(cc)>>(uint(q)%64)) + cd&p
	ce = aI&p + int64(uint64(aH)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = cc&p + int64(uint64(ce)>>(uint(q)%64))
	cf = aM&p + int64(uint64(aL)>>(uint(q)%64))
	cg = fO - fN + U
	ch = int64(uint64(aM)>>(uint(q)%64)) + cg&p
	*(*int64)(unsafe.Add(a, uint32(E)+56)) = int64(uint64(cf)>>(uint(q)%64)) + ch&p
	ci = int64(uint64(cg) >> (uint(q) % 64))
	cj = aH&p + ci
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = ce&p + int64(uint64(cj)>>(uint(q)%64))
	ck = int64(uint64(ch) >> (uint(q) % 64))
	*(*int64)(unsafe.Add(a, uint32(E))) = ck + cj&p
	cl = ci + cb
	cm = aL&p + int64(uint64(cl)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+48)) = cf&p + int64(uint64(cm)>>(uint(q)%64))
	cn = cl&p + int64(uint64(aK)>>(uint(q)%64)) + ck
	*(*int64)(unsafe.Add(a, uint32(E)+40)) = cm&p + int64(uint64(cn)>>(uint(q)%64))
	*(*int64)(unsafe.Add(a, uint32(E)+32)) = cn&p + int64(uint64(cd)>>(uint(q)%64))
	fP = *(*int64)(unsafe.Add(a, uint32(l0)))
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+256))
	h = 0 - fy&1 ^ (base.I64_extend_i32_u(bn)-128)>>63
	r = h ^ -1
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = fP&h | fQ&r
	fR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fS = *(*int64)(unsafe.Add(a, uint32(c)+264))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR&h | fS&r
	fT = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fU = *(*int64)(unsafe.Add(a, uint32(c)+272))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fT&h | fU&r
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fW = *(*int64)(unsafe.Add(a, uint32(c)+280))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fV&h | fW&r
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fY = *(*int64)(unsafe.Add(a, uint32(c)+288))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fX&h | fY&r
	fZ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	f0 = *(*int64)(unsafe.Add(a, uint32(c)+296))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fZ&h | f0&r
	f1 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	f2 = *(*int64)(unsafe.Add(a, uint32(c)+304))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = f1&h | f2&r
	f3 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	f4 = *(*int64)(unsafe.Add(a, uint32(c)+312))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = f3&h | f4&r
	f5 = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = f5
	f6 = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = f6
	f7 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = f7
	f8 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = f8
	f9 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = f9
	ga = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ga
	gb = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = gb
	gc = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = gc
	H = c - -64
	Fn15411(m, H, l0)
	a = m.M
	I = c + 256
	Fn15411(m, I, g)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(I)))
	ge = *(*int64)(unsafe.Add(a, uint32(H)))
	aN = gd + ge
	*(*int64)(unsafe.Add(a, uint32(c))) = aN
	gf = *(*int64)(unsafe.Add(a, uint32(I)+8))
	gg = *(*int64)(unsafe.Add(a, uint32(H)+8))
	aO = gf + gg
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aO
	gh = *(*int64)(unsafe.Add(a, uint32(I)+16))
	gi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	aP = gh + gi
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aP
	gj = *(*int64)(unsafe.Add(a, uint32(I)+24))
	gk = *(*int64)(unsafe.Add(a, uint32(H)+24))
	aQ = gj + gk
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aQ
	gl = *(*int64)(unsafe.Add(a, uint32(I)+32))
	gm = *(*int64)(unsafe.Add(a, uint32(H)+32))
	co = gl + gm
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = co
	gn = *(*int64)(unsafe.Add(a, uint32(I)+40))
	gp = *(*int64)(unsafe.Add(a, uint32(H)+40))
	aR = gn + gp
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	gq = *(*int64)(unsafe.Add(a, uint32(I)+48))
	gr = *(*int64)(unsafe.Add(a, uint32(H)+48))
	aS = gq + gr
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aS
	gs = *(*int64)(unsafe.Add(a, uint32(I)+56))
	gt = *(*int64)(unsafe.Add(a, uint32(H)+56))
	s = 72057594037927935
	t = 56
	cp = aP&s + int64(uint64(aO)>>(uint(t)%64))
	cq = aQ&s + int64(uint64(aP)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(cp)>>(uint(t)%64)) + cq&s
	cr = aO&s + int64(uint64(aN)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cp&s + int64(uint64(cr)>>(uint(t)%64))
	cs = aS&s + int64(uint64(aR)>>(uint(t)%64))
	ct = gs + gt
	cu = int64(uint64(aS)>>(uint(t)%64)) + ct&s
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = int64(uint64(cs)>>(uint(t)%64)) + cu&s
	cv = int64(uint64(ct) >> (uint(t) % 64))
	cw = aN&s + cv
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cr&s + int64(uint64(cw)>>(uint(t)%64))
	cx = int64(uint64(cu) >> (uint(t) % 64))
	*(*int64)(unsafe.Add(a, uint32(c))) = cx + cw&s
	cy = cv + co
	cz = aR&s + int64(uint64(cy)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cs&s + int64(uint64(cz)>>(uint(t)%64))
	cA = cy&s + int64(uint64(aQ)>>(uint(t)%64)) + cx
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cz&s + int64(uint64(cA)>>(uint(t)%64))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cA&s + int64(uint64(cq)>>(uint(t)%64))
	gu = *(*int64)(unsafe.Add(a, uint32(l0)))
	gv = *(*int64)(unsafe.Add(a, uint32(g)))
	aT = gu + gv
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(g)+8))
	aU = gw + gx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aU
	gy = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gz = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aV = gy + gz
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aV
	gA = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	gB = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aW = gA + gB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	gC = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gD = *(*int64)(unsafe.Add(a, uint32(g)+32))
	cB = gC + gD
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cB
	gE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	gF = *(*int64)(unsafe.Add(a, uint32(g)+40))
	aX = gE + gF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	gG = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	gH = *(*int64)(unsafe.Add(a, uint32(g)+48))
	aY = gG + gH
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	gI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	gJ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	u = 72057594037927935
	v = 56
	cC = aV&u + int64(uint64(aU)>>(uint(v)%64))
	cD = aW&u + int64(uint64(aV)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(cC)>>(uint(v)%64)) + cD&u
	cE = aU&u + int64(uint64(aT)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cC&u + int64(uint64(cE)>>(uint(v)%64))
	cF = aY&u + int64(uint64(aX)>>(uint(v)%64))
	cG = gI + gJ
	cH = int64(uint64(aY)>>(uint(v)%64)) + cG&u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(cF)>>(uint(v)%64)) + cH&u
	cI = int64(uint64(cG) >> (uint(v) % 64))
	cJ = aT&u + cI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cE&u + int64(uint64(cJ)>>(uint(v)%64))
	cK = int64(uint64(cH) >> (uint(v) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = cK + cJ&u
	cL = cI + cB
	cM = aX&u + int64(uint64(cL)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cF&u + int64(uint64(cM)>>(uint(v)%64))
	cN = cL&u + int64(uint64(aW)>>(uint(v)%64)) + cK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cM&u + int64(uint64(cN)>>(uint(v)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cN&u + int64(uint64(cD)>>(uint(v)%64))
	f = c + 128
	Fn15411(m, f, b)
	a = m.M
	gK = *(*int64)(unsafe.Add(a, uint32(f)))
	gL = *(*int64)(unsafe.Add(a, uint32(c)))
	V = 144115188075855870
	aZ = gK - gL + V
	*(*int64)(unsafe.Add(a, uint32(f))) = aZ
	gM = *(*int64)(unsafe.Add(a, uint32(f)+8))
	gN = *(*int64)(unsafe.Add(a, uint32(c)+8))
	a0 = gM - gN + V
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = a0
	gO = *(*int64)(unsafe.Add(a, uint32(f)+16))
	gP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	a1 = gO - gP + V
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a1
	gQ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	gR = *(*int64)(unsafe.Add(a, uint32(c)+24))
	a2 = gQ - gR + V
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a2
	gS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	gT = *(*int64)(unsafe.Add(a, uint32(c)+32))
	cO = gS - gT + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cO
	gU = *(*int64)(unsafe.Add(a, uint32(f)+40))
	gV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	a3 = gU - gV + V
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = a3
	gW = *(*int64)(unsafe.Add(a, uint32(f)+48))
	gX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	a4 = gW - gX + V
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = a4
	gY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	gZ = *(*int64)(unsafe.Add(a, uint32(f)+56))
	w = 72057594037927935
	x = 56
	cP = a1&w + int64(uint64(a0)>>(uint(x)%64))
	cQ = a2&w + int64(uint64(a1)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = int64(uint64(cP)>>(uint(x)%64)) + cQ&w
	cR = a0&w + int64(uint64(aZ)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cP&w + int64(uint64(cR)>>(uint(x)%64))
	cS = a4&w + int64(uint64(a3)>>(uint(x)%64))
	cT = gZ - gY + V
	cU = int64(uint64(a4)>>(uint(x)%64)) + cT&w
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = int64(uint64(cS)>>(uint(x)%64)) + cU&w
	cV = int64(uint64(cT) >> (uint(x) % 64))
	cW = aZ&w + cV
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cR&w + int64(uint64(cW)>>(uint(x)%64))
	cX = int64(uint64(cU) >> (uint(x) % 64))
	*(*int64)(unsafe.Add(a, uint32(f))) = cX + cW&w
	cY = cV + cO
	cZ = a3&w + int64(uint64(cY)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = cS&w + int64(uint64(cZ)>>(uint(x)%64))
	c0 = cY&w + int64(uint64(a2)>>(uint(x)%64)) + cX
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = cZ&w + int64(uint64(c0)>>(uint(x)%64))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c0&w + int64(uint64(cQ)>>(uint(x)%64))
	J = c + 256
	K = c - -64
	g0 = *(*int64)(unsafe.Add(a, uint32(J)))
	g1 = *(*int64)(unsafe.Add(a, uint32(K)))
	W = 144115188075855870
	a5 = g0 - g1 + W
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	g2 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	g3 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	a6 = g2 - g3 + W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a6
	g4 = *(*int64)(unsafe.Add(a, uint32(J)+16))
	g5 = *(*int64)(unsafe.Add(a, uint32(K)+16))
	a7 = g4 - g5 + W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	g6 = *(*int64)(unsafe.Add(a, uint32(J)+24))
	g7 = *(*int64)(unsafe.Add(a, uint32(K)+24))
	a8 = g6 - g7 + W
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	g8 = *(*int64)(unsafe.Add(a, uint32(J)+32))
	g9 = *(*int64)(unsafe.Add(a, uint32(K)+32))
	c1 = g8 - g9 + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c1
	ha = *(*int64)(unsafe.Add(a, uint32(J)+40))
	hb = *(*int64)(unsafe.Add(a, uint32(K)+40))
	a9 = ha - hb + W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a9
	hc = *(*int64)(unsafe.Add(a, uint32(J)+48))
	hd = *(*int64)(unsafe.Add(a, uint32(K)+48))
	ba = hc - hd + W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ba
	he = *(*int64)(unsafe.Add(a, uint32(K)+56))
	hf = *(*int64)(unsafe.Add(a, uint32(J)+56))
	y = 72057594037927935
	z = 56
	c2 = a7&y + int64(uint64(a6)>>(uint(z)%64))
	c3 = a8&y + int64(uint64(a7)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c2)>>(uint(z)%64)) + c3&y
	c4 = a6&y + int64(uint64(a5)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c2&y + int64(uint64(c4)>>(uint(z)%64))
	c5 = ba&y + int64(uint64(a9)>>(uint(z)%64))
	c6 = hf - he + W
	c7 = int64(uint64(ba)>>(uint(z)%64)) + c6&y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c5)>>(uint(z)%64)) + c7&y
	c8 = int64(uint64(c6) >> (uint(z) % 64))
	c9 = a5&y + c8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4&y + int64(uint64(c9)>>(uint(z)%64))
	da = int64(uint64(c7) >> (uint(z) % 64))
	*(*int64)(unsafe.Add(a, uint32(b))) = da + c9&y
	db = c8 + c1
	dc = a9&y + int64(uint64(db)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5&y + int64(uint64(dc)>>(uint(z)%64))
	dd = db&y + int64(uint64(a8)>>(uint(z)%64)) + da
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dc&y + int64(uint64(dd)>>(uint(z)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dd&y + int64(uint64(c3)>>(uint(z)%64))
	Fn15411(m, l0, d)
	a = m.M
	de = *(*int64)(unsafe.Add(a, uint32(l0)))
	bb = de + de
	*(*int64)(unsafe.Add(a, uint32(d))) = bb
	df = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	bc = df + df
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bc
	dg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bd = dg + dg
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bd
	dh = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	be = dh + dh
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = be
	di = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	dj = di + di
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	bf = dk + dk
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bf
	dl = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	bg = dl + dl
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = bg
	dm = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	A = 72057594037927935
	B = 56
	dn = bd&A + int64(uint64(bc)>>(uint(B)%64))
	do = be&A + int64(uint64(bd)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = int64(uint64(dn)>>(uint(B)%64)) + do&A
	dp = bc&A + int64(uint64(bb)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn&A + int64(uint64(dp)>>(uint(B)%64))
	dq = bg&A + int64(uint64(bf)>>(uint(B)%64))
	dr = dm + dm
	ds = int64(uint64(bg)>>(uint(B)%64)) + dr&A
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = int64(uint64(dq)>>(uint(B)%64)) + ds&A
	dt = int64(uint64(dr) >> (uint(B) % 64))
	du = bb&A + dt
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dp&A + int64(uint64(du)>>(uint(B)%64))
	dv = int64(uint64(ds) >> (uint(B) % 64))
	*(*int64)(unsafe.Add(a, uint32(d))) = dv + du&A
	dw = dt + dj
	dx = bf&A + int64(uint64(dw)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = dq&A + int64(uint64(dx)>>(uint(B)%64))
	dy = dw&A + int64(uint64(be)>>(uint(B)%64)) + dv
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dx&A + int64(uint64(dy)>>(uint(B)%64))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dy&A + int64(uint64(do)>>(uint(B)%64))
	F = c + 256
	hg = *(*int64)(unsafe.Add(a, uint32(d)))
	hh = *(*int64)(unsafe.Add(a, uint32(c)))
	X = 144115188075855870
	bh = hg - hh + X
	*(*int64)(unsafe.Add(a, uint32(F))) = bh
	hi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bi = hi - hj + X
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bi
	hk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	hl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bj = hk - hl + X
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bj
	hm = *(*int64)(unsafe.Add(a, uint32(d)+24))
	hn = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bk = hm - hn + X
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bk
	ho = *(*int64)(unsafe.Add(a, uint32(d)+32))
	hp = *(*int64)(unsafe.Add(a, uint32(c)+32))
	dz = ho - hp + 144115188075855868
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dz
	hq = *(*int64)(unsafe.Add(a, uint32(d)+40))
	hr = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bl = hq - hr + X
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bl
	hs = *(*int64)(unsafe.Add(a, uint32(d)+48))
	ht = *(*int64)(unsafe.Add(a, uint32(c)+48))
	bm = hs - ht + X
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = bm
	hu = *(*int64)(unsafe.Add(a, uint32(c)+56))
	hv = *(*int64)(unsafe.Add(a, uint32(d)+56))
	C = 72057594037927935
	D = 56
	dA = bj&C + int64(uint64(bi)>>(uint(D)%64))
	dB = bk&C + int64(uint64(bj)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = int64(uint64(dA)>>(uint(D)%64)) + dB&C
	dC = bi&C + int64(uint64(bh)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = dA&C + int64(uint64(dC)>>(uint(D)%64))
	dD = bm&C + int64(uint64(bl)>>(uint(D)%64))
	dE = hv - hu + X
	dF = int64(uint64(bm)>>(uint(D)%64)) + dE&C
	*(*int64)(unsafe.Add(a, uint32(F)+56)) = int64(uint64(dD)>>(uint(D)%64)) + dF&C
	dG = int64(uint64(dE) >> (uint(D) % 64))
	dH = bh&C + dG
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = dC&C + int64(uint64(dH)>>(uint(D)%64))
	dI = int64(uint64(dF) >> (uint(D) % 64))
	*(*int64)(unsafe.Add(a, uint32(F))) = dI + dH&C
	dJ = dG + dz
	dK = bl&C + int64(uint64(dJ)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = dD&C + int64(uint64(dK)>>(uint(D)%64))
	dL = dJ&C + int64(uint64(bk)>>(uint(D)%64)) + dI
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = dK&C + int64(uint64(dL)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = dL&C + int64(uint64(dB)>>(uint(D)%64))
	Z = c + 256
	bp = c + 128
	Fn15409(m, l0, Z, bp)
	a = m.M
	Fn15409(m, d, b, Z)
	a = m.M
	Fn15409(m, g, b, c)
	a = m.M
	Fn15409(m, b, bp, c)
	a = m.M
	Fn15911(m, Z, 64)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	Fn15911(m, c+128, 64)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	Fn15911(m, c - -64, 64)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn15911(m, c, 64)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn15911(m, c+192, 57)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	m.G0 = c + 320
	if dP != 0 {
		goto d
	}
	dM = bx
e:
	return base.I32_wrap_i64(fp & dM)
b:
	bx = -1
	goto c
a:
	return 0
d:
	dM = 0
	goto e
}
func Fn16500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, e1, f, e2, d, e3, n, e4, o, e5, p, q, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, H, I, J, fe, cb, ff, K, r, cc, cd, ce, L int32
	var cf, cg, N, O, ch, ci, P, Q, cj, R, S, ck, T, U, cl, cm int32
	var cn, co, cp, cq, cr, cs, fg, V, ct, cu, W, cv, X, Y, cw, Z int32
	var aa, cx, ab, ac, cy, cz, ad, ae, af, ag, fh, cA, fi, ah, s, cB int32
	var cC, cD, ai, cE, cF, aj, ak, cG, cH, al, am, cI, an, ao, cJ, ap int32
	var aq, cK, cL, cM, cN, cO, cP, cQ, cR, fj, ar, cS, cT, as, cU, at int32
	var au, cV, av, aw, cW, ax, ay, cX, cY, az, cZ, c0, c1, fk, aA, fl int32
	var t, fm, g, fn, u, fo, h, fp, c2, fq, i, fr, j, fs, c3, l int32
	var ft, aB, aC, aD, fu, c4, fv, aE, v, c5, c6, c7, aF, c8, c9, aG int32
	var aH, da, db, aI, aJ, dc, aK, aL, dd, aM, aN, de, df, dg, dh, di int32
	var dj, dk, dl, fw, aO, dm, dn, aP, do, aQ, aR, dp, aS, aT, dq, aU int32
	var aV, dr, ds, aW, fx, aX, aY, aZ, fy, dt, fz, a0, w, du, dv, dw int32
	var a1, dx, dy, a2, a3, dz, dA, a4, a5, dB, a6, a7, dC, a8, a9, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, fA, ba, dL, dM, bb, dN, bc, bd, dO int32
	var be, bf, dP, bg, bh, dQ, dR, bi, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, dS, dT, dU, dV, dW, dX, bj, dY, f0, f1, f2, f3, f4, f5, f6 int32
	var f7, dZ, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, bk, x int32
	var d0, bl, bm, bn, gk, d1, gl, bo, y, d2, d3, d4, bp, d5, d6, bq int32
	var br, d7, d8, bs, bt, d9, bu, bv, ea, bw, bx, eb, ec, ed, ee, ef int32
	var eg, eh, ei, gm, by, ej, ek, bz, el, bA, bB, em, bC, bD, en, bE int32
	var bF, eo, ep, bG, k, gn, gp, gq, gr, gs, gt, gu, eq, gv, er, gw int32
	var es, bH, gx, z, et, A, bI, bJ, eu, ev, gy, gz, bK, bL, bM, ew int32
	var gA, gB, bN, gC, gD, ex, ey, gE, gF, gG, gH, gI, gJ, gK, ez, gL int32
	var eA, bO, gM, B, eB, C, bP, bQ, eC, eD, gN, gO, bR, bS, bT, eE int32
	var gP, gQ, bU, gR, gS, eF, eG, eH, eI, gT, bV, eJ, gU, gV, eK, gW int32
	var gX, gY, gZ, g0, c, g1, eL, g2, eM, bW, g3, D, eN, E, bX, bY int32
	var eO, eP, g4, g5, bZ, b0, b1, eQ, g6, g7, b2, g8, g9, eR, eS, e int32
	var ha, hb, hc, hd, eT, he, eU, b3, hf, F, eV, G, b4, b5, eW, eX int32
	var hg, hh, b6, b7, b8, eY, hi, hj, b9, hk, hl, eZ, e0, ca int32
	_, _, _, _, _ = ft, gn, gE, gJ, gZ
	b = 0
	if l0 == b {
		ca = b
		goto f
	}
	if l1 == 0 {
		ca = b
		goto f
	}
	Fn14384(m, l4)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	f = Fn14386(m, l4)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	d = Fn14386(m, l4)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	n = Fn14386(m, l4)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	o = Fn14386(m, l4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if f == 0 {
		e = b
		goto c
	}
	if d == 0 {
		e = b
		goto c
	}
	if n == 0 {
		e = b
		goto c
	}
	if o == 0 {
		e = b
		goto c
	}
	if 4095 < l2 {
		goto B
	}
	if 3071 < l2 {
		goto C
	}
	if l2 < 2048 {
		e = b
		goto c
	}
	p = 141
	q = 38
g:
	e6 = Fn14747(m, n, p, 0, 1, l4)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	if e6 == 0 {
		e = b
		goto c
	}
	e8 = Fn14747(m, o, p, 0, 1, l4)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		e = b
		goto c
	}
	fa = Fn16501(m, n, f, l4, q, l5)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		e = b
		goto c
	}
	fc = Fn16501(m, o, d, l4, q, l5)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc == 0 {
		e = b
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I - 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fe&4 != 0 {
		goto D
	}
	if I == 0 {
		goto E
	}
	fg = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(fg+J<<2)))
	ct = 0
	cu = 16
	W = int32(uint32(V) >> (uint(cu) % 32))
	if W != 0 {
		goto F
	}
	cv = ct
G:
	if W != 0 {
		goto H
	}
	X = V
I:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto J
	}
	cw = 0
K:
	if Y != 0 {
		goto L
	}
	Z = X
M:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto N
	}
	cx = 0
O:
	if aa != 0 {
		goto P
	}
	ab = Z
Q:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto R
	}
	cy = 0
S:
	if ac != 0 {
		goto T
	}
	cz = ab
U:
	ad = J<<5 | base.B2i32(V != ct) | cv | cw | cx | cy + base.B2i32(1 < uint32(cz))
h:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ag = af - 1
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if fh&4 != 0 {
		goto V
	}
	if af == 0 {
		goto W
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(fj+ag<<2)))
	cS = 0
	cT = 16
	as = int32(uint32(ar) >> (uint(cT) % 32))
	if as != 0 {
		goto X
	}
	cU = cS
Y:
	if as != 0 {
		goto Z
	}
	at = ar
aa:
	au = int32(uint32(at) >> 8)
	if au != 0 {
		goto ab
	}
	cV = 0
ac:
	if au != 0 {
		goto ad
	}
	av = at
ae:
	aw = int32(uint32(av) >> 4)
	if aw != 0 {
		goto af
	}
	cW = 0
ag:
	if aw != 0 {
		goto ah
	}
	ax = av
ai:
	ay = int32(uint32(ax) >> 2)
	if ay != 0 {
		goto aj
	}
	cX = 0
ak:
	if ay != 0 {
		goto al
	}
	cY = ax
am:
	az = ag<<5 | base.B2i32(ar != cS) | cU | cV | cW | cX + base.B2i32(1 < uint32(cY))
i:
	if l6 != 0 {
		goto an
	}
	cZ = 0
ao:
	if 3071 < uint32(l2) {
		goto ap
	}
	c0 = 1007
aq:
	if 4095 < l2 {
		goto ar
	}
	c1 = c0
as:
	if cZ+c1 <= ad+az {
		e = b
		goto c
	}
	Fn14384(m, l4)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	aA = Fn14386(m, l4)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	t = Fn14386(m, l4)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	g = Fn14386(m, l4)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	u = Fn14386(m, l4)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	h = Fn14386(m, l4)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	c2 = Fn14386(m, l4)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	i = Fn14386(m, l4)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j = Fn14386(m, l4)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if j == 0 {
		c = b
		goto b
	}
	c3 = 1
	l = l2 >> (uint(c3) % 32)
	ft = 23547760
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[73]))
	aD = aC - c3
	fu = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if fu&4 != 0 {
		goto at
	}
	if aC == 0 {
		goto au
	}
	fw = *(*int32)(unsafe.Add(a, _consts[75]))
	aO = *(*int32)(unsafe.Add(a, uint32(fw+aD<<2)))
	dm = 0
	dn = 16
	aP = int32(uint32(aO) >> (uint(dn) % 32))
	if aP != 0 {
		goto av
	}
	do = dm
aw:
	if aP != 0 {
		goto ax
	}
	aQ = aO
ay:
	aR = int32(uint32(aQ) >> 8)
	if aR != 0 {
		goto az
	}
	dp = 0
aA:
	if aR != 0 {
		goto aB
	}
	aS = aQ
aC:
	aT = int32(uint32(aS) >> 4)
	if aT != 0 {
		goto aD
	}
	dq = 0
aE:
	if aT != 0 {
		goto aF
	}
	aU = aS
aG:
	aV = int32(uint32(aU) >> 2)
	if aV != 0 {
		goto aH
	}
	dr = 0
aI:
	if aV != 0 {
		goto aJ
	}
	ds = aU
aK:
	aW = aD<<5 | base.B2i32(aO != dm) | do | dp | dq | dr + base.B2i32(1 < uint32(ds))
j:
	if l < aW {
		c = b
		goto b
	}
	fx = 23547760
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[73]))
	aZ = aY - 1
	fy = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if fy&4 != 0 {
		goto aL
	}
	if aY == 0 {
		goto aM
	}
	fA = *(*int32)(unsafe.Add(a, _consts[75]))
	ba = *(*int32)(unsafe.Add(a, uint32(fA+aZ<<2)))
	dL = 0
	dM = 16
	bb = int32(uint32(ba) >> (uint(dM) % 32))
	if bb != 0 {
		goto aN
	}
	dN = dL
aO:
	if bb != 0 {
		goto aP
	}
	bc = ba
aQ:
	bd = int32(uint32(bc) >> 8)
	if bd != 0 {
		goto aR
	}
	dO = 0
aS:
	if bd != 0 {
		goto aT
	}
	be = bc
aU:
	bf = int32(uint32(be) >> 4)
	if bf != 0 {
		goto aV
	}
	dP = 0
aW:
	if bf != 0 {
		goto aX
	}
	bg = be
aY:
	bh = int32(uint32(bg) >> 2)
	if bh != 0 {
		goto aZ
	}
	dQ = 0
a0:
	if bh != 0 {
		goto a1
	}
	dR = bg
a2:
	bi = aZ<<5 | base.B2i32(ba != dL) | dN | dO | dP | dQ + base.B2i32(1 < uint32(dR))
k:
	fB = Fn14486(m, aA, fx, l-bi)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		c = b
		goto b
	}
	fD = Fn14486(m, t, 23346280, l)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	if fD == 0 {
		c = b
		goto b
	}
	fF = Fn14450(m, t, t, aA)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if fF == 0 {
		c = b
		goto b
	}
	fH = Fn14484(m, j, f)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH == 0 {
		c = b
		goto b
	}
	fJ = Fn14463(m, u, j, d, l4)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ == 0 {
		c = b
		goto b
	}
	fL = Fn14463(m, g, d, j, l4)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		c = b
		goto b
	}
	fN = Fn14480(m, g, g, d, l4)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	if fN == 0 {
		c = b
		goto b
	}
	fP = Fn14480(m, u, u, j, l4)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if fP == 0 {
		c = b
		goto b
	}
	fR = Fn14450(m, g, g, u)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 0 {
		c = b
		goto b
	}
	fT = Fn14480(m, h, j, d, l4)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	if fT == 0 {
		c = b
		goto b
	}
	fV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if fV != 0 {
		goto a3
	}
a4:
	if l6 != 0 {
		goto a5
	}
	dS = h
a6:
	dT = 1
	dU = l * 20
	if dU <= dT {
		goto a7
	}
	dV = dU
a8:
	if 2047 < l2 {
		goto a9
	}
	dW = 0
ba:
	if 3071 < l2 {
		goto bb
	}
	dX = dW
bc:
	bj = 0
l:
	if bj == 0 {
		goto bd
	}
	f4 = Fn14455(m, l0, g, l1, h, l4)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if f4 == 0 {
		goto be
	}
	f6 = Fn14447(m, l0, l0, l1)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	if f6 == 0 {
		goto bf
	}
	if l6 == 0 {
		goto m
	}
	dZ = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if l6 == f9&7 {
		x = 1
		goto d
	}
	ga = Fn14447(m, l0, l0, h)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	if ga == 0 {
		bk = dZ
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if l6 == gd&7 {
		x = 1
		goto d
	}
	ge = Fn14447(m, l0, l0, h)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		bk = dZ
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l0)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	if gh&7 == l6 {
		bk = 1
		goto e
	}
	gi = Fn14447(m, l0, l0, h)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	x = base.B2i32(gi != 0)
d:
	if x != 0 {
		goto m
	}
	c = 0
b:
	Fn14413(m, i)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	if l4 != 0 {
		goto bg
	}
n:
	e = c
c:
	Fn14413(m, f)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	Fn14413(m, d)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	Fn14413(m, n)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	Fn14413(m, o)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	if l4 != 0 {
		goto bh
	}
o:
	ca = e
f:
	return ca
a:
	return 0
B:
	p = 201
	q = 44
	goto g
C:
	p = 171
	q = 41
	goto g
D:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < cb {
		goto bi
	}
	cr = H
bj:
	if I != 0 {
		goto bk
	}
	cs = 0
bl:
	ad = cs
	goto h
bi:
	ff = *(*int32)(unsafe.Add(a, uint32(f)))
	K = ff
	r = J
	cc = H
	cd = cb
	ce = H
bm:
	if r != 0 {
		goto bn
	}
	L = -1
bo:
	cf = 0
	cg = 16
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = int32(uint32(N) >> (uint(cg) % 32))
	if O != 0 {
		goto bp
	}
	ch = cf
bq:
	ci = 0
	if O != 0 {
		goto br
	}
	P = N
bs:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto bt
	}
	cj = ci
bu:
	if Q != 0 {
		goto bv
	}
	R = P
bw:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto bx
	}
	ck = 0
by:
	if S != 0 {
		goto bz
	}
	T = R
bA:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto bB
	}
	cl = 0
bC:
	if U != 0 {
		goto bD
	}
	cm = T
bE:
	if r != 0 {
		goto bF
	}
	cn = ch | base.B2i32(N != ci) | cj | ck | cl + base.B2i32(1 < uint32(cm))
bG:
	co = (L^-1)&32 + cc + cn
	cp = 1
	cq = cd - cp
	if cq != 0 {
		K = K + 4
		r = r - cp
		cc = co
		cd = cq
		ce = L
		goto bm
	}
	cr = co
	goto bj
bn:
	L = ce
	goto bo
bp:
	ch = cg
	goto bq
br:
	P = O
	goto bs
bt:
	cj = 8
	goto bu
bv:
	R = Q
	goto bw
bx:
	ck = 4
	goto by
bz:
	T = S
	goto bA
bB:
	cl = 2
	goto bC
bD:
	cm = U
	goto bE
bF:
	cn = cf
	goto bG
bk:
	cs = cr
	goto bl
E:
	ad = 0
	goto h
F:
	cv = cu
	goto G
H:
	X = W
	goto I
J:
	cw = 8
	goto K
L:
	Z = Y
	goto M
N:
	cx = 4
	goto O
P:
	ab = aa
	goto Q
R:
	cy = 2
	goto S
T:
	cz = ac
	goto U
V:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < cA {
		goto bH
	}
	cQ = ae
bI:
	if af != 0 {
		goto bJ
	}
	cR = 0
bK:
	az = cR
	goto i
bH:
	fi = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = fi
	s = ag
	cB = ae
	cC = cA
	cD = ae
bL:
	if s != 0 {
		goto bM
	}
	ai = -1
bN:
	cE = 0
	cF = 16
	aj = *(*int32)(unsafe.Add(a, uint32(ah)))
	ak = int32(uint32(aj) >> (uint(cF) % 32))
	if ak != 0 {
		goto bO
	}
	cG = cE
bP:
	cH = 0
	if ak != 0 {
		goto bQ
	}
	al = aj
bR:
	am = int32(uint32(al) >> 8)
	if am != 0 {
		goto bS
	}
	cI = cH
bT:
	if am != 0 {
		goto bU
	}
	an = al
bV:
	ao = int32(uint32(an) >> 4)
	if ao != 0 {
		goto bW
	}
	cJ = 0
bX:
	if ao != 0 {
		goto bY
	}
	ap = an
bZ:
	aq = int32(uint32(ap) >> 2)
	if aq != 0 {
		goto b0
	}
	cK = 0
b1:
	if aq != 0 {
		goto b2
	}
	cL = ap
b3:
	if s != 0 {
		goto b4
	}
	cM = cG | base.B2i32(aj != cH) | cI | cJ | cK + base.B2i32(1 < uint32(cL))
b5:
	cN = (ai^-1)&32 + cB + cM
	cO = 1
	cP = cC - cO
	if cP != 0 {
		ah = ah + 4
		s = s - cO
		cB = cN
		cC = cP
		cD = ai
		goto bL
	}
	cQ = cN
	goto bI
bM:
	ai = cD
	goto bN
bO:
	cG = cF
	goto bP
bQ:
	al = ak
	goto bR
bS:
	cI = 8
	goto bT
bU:
	an = am
	goto bV
bW:
	cJ = 4
	goto bX
bY:
	ap = ao
	goto bZ
b0:
	cK = 2
	goto b1
b2:
	cL = aq
	goto b3
b4:
	cM = cE
	goto b5
bJ:
	cR = cQ
	goto bK
W:
	az = 0
	goto i
X:
	cU = cT
	goto Y
Z:
	at = as
	goto aa
ab:
	cV = 8
	goto ac
ad:
	av = au
	goto ae
af:
	cW = 4
	goto ag
ah:
	ax = aw
	goto ai
aj:
	cX = 2
	goto ak
al:
	cY = ay
	goto am
an:
	cZ = -3
	goto ao
ap:
	c0 = 1518
	goto aq
ar:
	c1 = 2030
	goto as
at:
	c4 = *(*int32)(unsafe.Add(a, _consts[76]))
	if 0 < c4 {
		goto b6
	}
	dk = aB
b7:
	if aC != 0 {
		goto b8
	}
	dl = 0
b9:
	aW = dl
	goto j
b6:
	fv = *(*int32)(unsafe.Add(a, _consts[75]))
	aE = fv
	v = aD
	c5 = aB
	c6 = c4
	c7 = aB
ca:
	if v != 0 {
		goto cb
	}
	aF = -1
cc:
	c8 = 0
	c9 = 16
	aG = *(*int32)(unsafe.Add(a, uint32(aE)))
	aH = int32(uint32(aG) >> (uint(c9) % 32))
	if aH != 0 {
		goto cd
	}
	da = c8
ce:
	db = 0
	if aH != 0 {
		goto cf
	}
	aI = aG
cg:
	aJ = int32(uint32(aI) >> 8)
	if aJ != 0 {
		goto ch
	}
	dc = db
ci:
	if aJ != 0 {
		goto cj
	}
	aK = aI
ck:
	aL = int32(uint32(aK) >> 4)
	if aL != 0 {
		goto cl
	}
	dd = 0
cm:
	if aL != 0 {
		goto cn
	}
	aM = aK
co:
	aN = int32(uint32(aM) >> 2)
	if aN != 0 {
		goto cp
	}
	de = 0
cq:
	if aN != 0 {
		goto cr
	}
	df = aM
cs:
	if v != 0 {
		goto ct
	}
	dg = da | base.B2i32(aG != db) | dc | dd | de + base.B2i32(1 < uint32(df))
cu:
	dh = (aF^-1)&32 + c5 + dg
	di = 1
	dj = c6 - di
	if dj != 0 {
		aE = aE + 4
		v = v - di
		c5 = dh
		c6 = dj
		c7 = aF
		goto ca
	}
	dk = dh
	goto b7
cb:
	aF = c7
	goto cc
cd:
	da = c9
	goto ce
cf:
	aI = aH
	goto cg
ch:
	dc = 8
	goto ci
cj:
	aK = aJ
	goto ck
cl:
	dd = 4
	goto cm
cn:
	aM = aL
	goto co
cp:
	de = 2
	goto cq
cr:
	df = aN
	goto cs
ct:
	dg = c8
	goto cu
b8:
	dl = dk
	goto b9
au:
	aW = 0
	goto j
av:
	do = dn
	goto aw
ax:
	aQ = aP
	goto ay
az:
	dp = 8
	goto aA
aB:
	aS = aR
	goto aC
aD:
	dq = 4
	goto aE
aF:
	aU = aT
	goto aG
aH:
	dr = 2
	goto aI
aJ:
	ds = aV
	goto aK
aL:
	dt = *(*int32)(unsafe.Add(a, _consts[76]))
	if 0 < dt {
		goto cv
	}
	dJ = aX
cw:
	if aY != 0 {
		goto cx
	}
	dK = 0
cy:
	bi = dK
	goto k
cv:
	fz = *(*int32)(unsafe.Add(a, _consts[75]))
	a0 = fz
	w = aZ
	du = aX
	dv = dt
	dw = aX
cz:
	if w != 0 {
		goto cA
	}
	a1 = -1
cB:
	dx = 0
	dy = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a3 = int32(uint32(a2) >> (uint(dy) % 32))
	if a3 != 0 {
		goto cC
	}
	dz = dx
cD:
	dA = 0
	if a3 != 0 {
		goto cE
	}
	a4 = a2
cF:
	a5 = int32(uint32(a4) >> 8)
	if a5 != 0 {
		goto cG
	}
	dB = dA
cH:
	if a5 != 0 {
		goto cI
	}
	a6 = a4
cJ:
	a7 = int32(uint32(a6) >> 4)
	if a7 != 0 {
		goto cK
	}
	dC = 0
cL:
	if a7 != 0 {
		goto cM
	}
	a8 = a6
cN:
	a9 = int32(uint32(a8) >> 2)
	if a9 != 0 {
		goto cO
	}
	dD = 0
cP:
	if a9 != 0 {
		goto cQ
	}
	dE = a8
cR:
	if w != 0 {
		goto cS
	}
	dF = dz | base.B2i32(a2 != dA) | dB | dC | dD + base.B2i32(1 < uint32(dE))
cT:
	dG = (a1^-1)&32 + du + dF
	dH = 1
	dI = dv - dH
	if dI != 0 {
		a0 = a0 + 4
		w = w - dH
		du = dG
		dv = dI
		dw = a1
		goto cz
	}
	dJ = dG
	goto cw
cA:
	a1 = dw
	goto cB
cC:
	dz = dy
	goto cD
cE:
	a4 = a3
	goto cF
cG:
	dB = 8
	goto cH
cI:
	a6 = a5
	goto cJ
cK:
	dC = 4
	goto cL
cM:
	a8 = a7
	goto cN
cO:
	dD = 2
	goto cP
cQ:
	dE = a9
	goto cR
cS:
	dF = dx
	goto cT
cx:
	dK = dJ
	goto cy
aM:
	bi = 0
	goto k
aN:
	dN = dM
	goto aO
aP:
	bc = bb
	goto aQ
aR:
	dO = 8
	goto aS
aT:
	be = bd
	goto aU
aV:
	dP = 4
	goto aW
aX:
	bg = bf
	goto aY
aZ:
	dQ = 2
	goto a0
a1:
	dR = bh
	goto a2
a3:
	fW = Fn14447(m, g, g, h)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		c = b
		goto b
	}
	goto a4
a5:
	fY = Fn14486(m, c2, h, 2)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	if fY == 0 {
		c = b
		goto b
	}
	dS = c2
	goto a6
a7:
	dV = dT
	goto a8
a9:
	dW = 5
	goto ba
bb:
	dX = 4
	goto bc
bd:
	dY = 0
	f0 = Fn14748(m, l1, t, l4)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 == 0 {
		c = dY
		goto b
	}
	f2 = Fn14447(m, l1, l1, aA)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 == 0 {
		c = dY
		goto b
	}
	bj = 1
	goto l
be:
	c = 0
	goto b
bf:
	c = 0
	goto b
m:
	d0 = dV
cU:
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bn = bm - 1
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gk&4 != 0 {
		goto cV
	}
	if bm == 0 {
		goto cW
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(gm+bn<<2)))
	ej = 0
	ek = 16
	bz = int32(uint32(by) >> (uint(ek) % 32))
	if bz != 0 {
		goto cX
	}
	el = ej
cY:
	if bz != 0 {
		goto cZ
	}
	bA = by
c0:
	bB = int32(uint32(bA) >> 8)
	if bB != 0 {
		goto c1
	}
	em = 0
c2:
	if bB != 0 {
		goto c3
	}
	bC = bA
c4:
	bD = int32(uint32(bC) >> 4)
	if bD != 0 {
		goto c5
	}
	en = 0
c6:
	if bD != 0 {
		goto c7
	}
	bE = bC
c8:
	bF = int32(uint32(bE) >> 2)
	if bF != 0 {
		goto c9
	}
	eo = 0
da:
	if bF != 0 {
		goto db
	}
	ep = bE
dc:
	bG = bn<<5 | base.B2i32(by != ej) | el | em | en | eo + base.B2i32(1 < uint32(ep))
p:
	if l < bG {
		goto dd
	}
	k = 0
	gn = Fn15223(m, l5, k, 2)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = Fn14411(m, i, l0)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	if gq == 0 {
		c = k
		goto b
	}
	gs = Fn14497(m, i, 1)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if gs == 0 {
		c = k
		goto b
	}
	Fn14384(m, l4)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	eq = Fn14386(m, l4)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if eq == 0 {
		goto de
	}
	gE = Fn15030(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gG | 4
	gH = Fn14463(m, eq, i, l3, l4)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	gJ = Fn15031(m)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	if l4 != 0 {
		goto df
	}
q:
	eH = base.B2i32(gH != 0)
dg:
	if eH == 0 {
		goto r
	}
	eI = Fn15227(m, l0, dX, l4, l5)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	if 0 < eI {
		goto dh
	}
	bV = int32(uint32(eI)>>30) & 2
di:
	if bV == 0 {
		goto r
	}
	switch bV - 3 {
	case 0, 1, 2, 3:
		goto dj
	case 4:
		goto dk
	default:
		c = k
		goto b
	}
e:
	x = bk
	goto d
dd:
	bj = 0
	goto l
dj:
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	gZ = Fn15223(m, l5, 3, 0)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	c = 1
	goto b
cV:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < d1 {
		goto dl
	}
	eh = bl
dm:
	if bm != 0 {
		goto dn
	}
	ei = 0
do:
	bG = ei
	goto p
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(l0)))
	bo = gl
	y = bn
	d2 = bl
	d3 = d1
	d4 = bl
dp:
	if y != 0 {
		goto dq
	}
	bp = -1
dr:
	d5 = 0
	d6 = 16
	bq = *(*int32)(unsafe.Add(a, uint32(bo)))
	br = int32(uint32(bq) >> (uint(d6) % 32))
	if br != 0 {
		goto ds
	}
	d7 = d5
dt:
	d8 = 0
	if br != 0 {
		goto du
	}
	bs = bq
dv:
	bt = int32(uint32(bs) >> 8)
	if bt != 0 {
		goto dw
	}
	d9 = d8
dx:
	if bt != 0 {
		goto dy
	}
	bu = bs
dz:
	bv = int32(uint32(bu) >> 4)
	if bv != 0 {
		goto dA
	}
	ea = 0
dB:
	if bv != 0 {
		goto dC
	}
	bw = bu
dD:
	bx = int32(uint32(bw) >> 2)
	if bx != 0 {
		goto dE
	}
	eb = 0
dF:
	if bx != 0 {
		goto dG
	}
	ec = bw
dH:
	if y != 0 {
		goto dI
	}
	ed = d7 | base.B2i32(bq != d8) | d9 | ea | eb + base.B2i32(1 < uint32(ec))
dJ:
	ee = (bp^-1)&32 + d2 + ed
	ef = 1
	eg = d3 - ef
	if eg != 0 {
		bo = bo + 4
		y = y - ef
		d2 = ee
		d3 = eg
		d4 = bp
		goto dp
	}
	eh = ee
	goto dm
dq:
	bp = d4
	goto dr
ds:
	d7 = d6
	goto dt
du:
	bs = br
	goto dv
dw:
	d9 = 8
	goto dx
dy:
	bu = bt
	goto dz
dA:
	ea = 4
	goto dB
dC:
	bw = bv
	goto dD
dE:
	eb = 2
	goto dF
dG:
	ec = bx
	goto dH
dI:
	ed = d5
	goto dJ
dn:
	ei = eh
	goto do
cW:
	bG = 0
	goto p
cX:
	el = ek
	goto cY
cZ:
	bA = bz
	goto c0
c1:
	em = 8
	goto c2
c3:
	bC = bB
	goto c4
c5:
	en = 4
	goto c6
c7:
	bE = bD
	goto c8
c9:
	eo = 2
	goto da
db:
	ep = bF
	goto dc
r:
	eJ = d0 - 1
	if eJ == 0 {
		goto dK
	}
	gX = Fn14447(m, l0, l0, dS)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		d0 = eJ
		goto cU
	}
	c = k
	goto b
de:
	if l4 != 0 {
		goto dL
	}
s:
	eH = 0
	goto dg
dL:
	er = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if er != 0 {
		goto dM
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	es = gw - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = es
	bH = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	gx = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	z = *(*int32)(unsafe.Add(a, uint32(gx+es<<2)))
	if uint32(bH) <= uint32(z) {
		goto t
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	A = bH - z
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = et - A
	bI = 1
	bJ = (et - bI) & 15
	if A&bI == 0 {
		bK = A
		bL = bJ
		goto u
	}
	eu = 1
	ev = A - eu
	if bJ != 0 {
		bK = ev
		bL = bJ - eu
		goto u
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gz
	bK = ev
	bL = 15
u:
	if bH == z+bI {
		goto t
	}
	bM = bL
	ew = bK
dN:
	if bM == 0 {
		goto dO
	}
	bN = bM - 1
dP:
	if bN != 0 {
		goto dQ
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gD
	ex = 15
dR:
	ey = ew - 2
	if ey != 0 {
		bM = ex
		ew = ey
		goto dN
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = z
	goto s
dM:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = er - 1
	goto s
dO:
	gA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gB
	bN = 15
	goto dP
dQ:
	ex = bN - 1
	goto dR
df:
	ez = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if ez != 0 {
		goto dS
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eA = gL - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eA
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	gM = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	B = *(*int32)(unsafe.Add(a, uint32(gM+eA<<2)))
	if uint32(bO) <= uint32(B) {
		goto v
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	C = bO - B
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eB - C
	bP = 1
	bQ = (eB - bP) & 15
	if C&bP == 0 {
		bR = C
		bS = bQ
		goto w
	}
	eC = 1
	eD = C - eC
	if bQ != 0 {
		bR = eD
		bS = bQ - eC
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gO
	bR = eD
	bS = 15
w:
	if bO == B+bP {
		goto v
	}
	bT = bS
	eE = bR
dT:
	if bT == 0 {
		goto dU
	}
	bU = bT - 1
dV:
	if bU != 0 {
		goto dW
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gS
	eF = 15
dX:
	eG = eE - 2
	if eG != 0 {
		bT = eF
		eE = eG
		goto dT
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = B
	goto q
dS:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = ez - 1
	goto q
dU:
	gP = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gQ
	bU = 15
	goto dV
dW:
	eF = bU - 1
	goto dX
dh:
	bV = 7
	goto di
dK:
	Fn15026(m)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	Fn15027(m, 8989599, 437, 8821499)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	eK = 0
	Fn15028(m, 3, 121, eK, eK)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	c = k
	goto b
bg:
	eL = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if eL != 0 {
		goto dY
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eM = g2 - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eM
	bW = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	D = *(*int32)(unsafe.Add(a, uint32(g3+eM<<2)))
	if uint32(bW) <= uint32(D) {
		goto x
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	E = bW - D
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eN - E
	bX = 1
	bY = (eN - bX) & 15
	if E&bX == 0 {
		bZ = E
		b0 = bY
		goto y
	}
	eO = 1
	eP = E - eO
	if bY != 0 {
		bZ = eP
		b0 = bY - eO
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g5
	bZ = eP
	b0 = 15
y:
	if bW == D+bX {
		goto x
	}
	b1 = b0
	eQ = bZ
dZ:
	if b1 == 0 {
		goto d0
	}
	b2 = b1 - 1
d1:
	if b2 != 0 {
		goto d2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g9
	eR = 15
d3:
	eS = eQ - 2
	if eS != 0 {
		b1 = eR
		eQ = eS
		goto dZ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = D
	goto n
dY:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = eL - 1
	goto n
d0:
	g6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = g7
	b2 = 15
	goto d1
d2:
	eR = b2 - 1
	goto d3
bh:
	eT = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if eT != 0 {
		goto d4
	}
	he = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	eU = he - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = eU
	b3 = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	F = *(*int32)(unsafe.Add(a, uint32(hf+eU<<2)))
	if uint32(b3) <= uint32(F) {
		goto z
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	G = b3 - F
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = eV - G
	b4 = 1
	b5 = (eV - b4) & 15
	if G&b4 == 0 {
		b6 = G
		b7 = b5
		goto A
	}
	eW = 1
	eX = G - eW
	if b5 != 0 {
		b6 = eX
		b7 = b5 - eW
		goto A
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hh
	b6 = eX
	b7 = 15
A:
	if b3 == F+b4 {
		goto z
	}
	b8 = b7
	eY = b6
d5:
	if b8 == 0 {
		goto d6
	}
	b9 = b8 - 1
d7:
	if b9 != 0 {
		goto d8
	}
	hk = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hl
	eZ = 15
d9:
	e0 = eY - 2
	if e0 != 0 {
		b8 = eZ
		eY = e0
		goto d5
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = F
	goto o
d4:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = eT - 1
	goto o
d6:
	hi = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hj
	b9 = 15
	goto d7
d8:
	eZ = b9 - 1
	goto d9
}
func Fn16868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var V, aM, b, e, q, g, h, r, W, aN, B, s, X, aO, aP, aQ int32
	var aR, Y, C, aS, Z, D, aa, E, ab, i, c, j, ac, ad, k, t int32
	var ae, af, ag, F, l, aT, ah, ai, aj, ak, al, u, f, G, H, am int32
	var n, v, an, ao, ap, I, aq, ar, J, K, o, w, as, at, au, av int32
	var aw, aU, ax, x, ay, aV, aW, aX, aY, az, L, aZ, aA, N, O, aB int32
	var P, aC, a0, aD, Q, y, aE, R, aF, aG, S, T, aH, U, p, z int32
	var aI, aJ, aK, A, aL, d int32
	_ = aT
	V = 0
	if 2 <= uint32(l3) {
		goto n
	}
	if l1 == 0 {
		goto a
	}
o:
	b = 1
	e = l0
	q = l1
	g = V
	h = V
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r == 42 {
		goto q
	}
	if 10 <= uint32((r-48)&255) {
		goto r
	}
s:
	if uint32(q) < 4 {
		E = b
		goto g
	}
	if b&1 == 0 {
		E = b
		goto g
	}
	s = 0
t:
	X = e + s
	aO = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	aP = Fn15868(m, aO)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))))
	aR = Fn15868(m, aQ)
	a = m.M
	Y = aP - aR
	if Y != 0 {
		D = Y
		goto h
	}
	C = 0
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aS == C {
		D = C
		goto h
	}
	Z = s + 1
	if uint32(Z) < 4 {
		s = Z
		goto t
	}
	D = C
h:
	if D != 0 {
		goto u
	}
	aa = 8
v:
	E = aa
g:
	i = g
	c = h
	j = E & -6
d:
	ac = 1
	ad = q - ac
	if ad != 0 {
		b = j
		e = e + ac
		q = ad
		g = i
		h = c
		goto p
	}
	if j&5 != 0 {
		goto a
	}
	if i < 2 {
		goto a
	}
	if c != 0 {
		goto w
	}
a:
	if l4&32768 != 0 {
		goto x
	}
	aj = l0
	ak = l1
y:
	if ak == l3 {
		aG = aj
		goto i
	}
	return 0
b:
	return d
i:
	if l3 == 0 {
		goto z
	}
	S = aG
	T = l2
	aH = l3
A:
	U = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p == U {
		d = U
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if z != p {
		goto B
	}
C:
	A = 1
	aL = aH - A
	if aL != 0 {
		S = S + A
		T = T + A
		aH = aL
		goto A
	}
	d = A
	goto b
w:
	al = l0 + l1
	u = al + (c ^ -1)
	f = c - l0
	if uint32(l3) < uint32(u+f) {
		goto D
	}
	if f != 0 {
		goto E
	}
F:
	ar = c + 1
	if u != 0 {
		goto G
	}
H:
	if f != 0 {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if aU != 46 {
		goto j
	}
	if l3 != u {
		goto I
	}
	return 0
n:
	if l1 == 0 {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aM != 46 {
		goto o
	}
	goto a
q:
	W = 1
	if q != W {
		goto J
	}
	B = W
K:
	if h != 0 {
		goto a
	}
	if b&8|g != 0 {
		goto a
	}
	if (base.B2i32(l4&4 == 0)|b&B)&1 == 0 {
		goto a
	}
	if (b|B)&1 == 0 {
		goto a
	}
	i = 0
	c = e
	j = b & -10
	goto d
J:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	B = base.B2i32(aN == 46)
	goto K
L:
	switch r - 45 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto a
	}
r:
	if 25 < uint32((r&223-65)&255) {
		goto L
	}
	goto s
u:
	aa = b
	goto v
M:
	if b&1 != 0 {
		goto a
	}
	i = g
	c = h
	j = b | 4
	goto d
N:
	if b&5 != 0 {
		goto a
	}
	ab = 1
	i = g + ab
	c = h
	j = ab
	goto d
x:
	if uint32(l1) <= uint32(l3) {
		F = l0
		l = l1
		goto e
	}
	k = l0
	t = l1
O:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ae == 0 {
		F = k
		l = t
		goto e
	}
	if base.B2i32(l4&16 != 0)&base.B2i32(ae == 46) != 0 {
		F = k
		l = t
		goto e
	}
	af = 1
	ag = t - af
	if uint32(l3) < uint32(ag) {
		k = k + af
		t = ag
		goto O
	}
	aG = l0 + (l1 - l3)
	goto i
e:
	aT = base.B2i32(l3 == l)
	if l3 == l {
		goto P
	}
	ah = l1
Q:
	if l3 == l {
		goto R
	}
	ai = l0
S:
	aj = ai
	ak = ah
	goto y
P:
	ah = l3
	goto Q
R:
	ai = F
	goto S
D:
	return 0
E:
	G = l0
	H = l2
	am = l0 - c
T:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if n == 0 {
		goto U
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if n == v {
		goto k
	}
	if uint32((v-65)&255) < 26 {
		goto V
	}
	an = v
W:
	ao = 255
	if uint32((n-65)&ao) < 26 {
		goto X
	}
	ap = n
Y:
	if an&ao == ap {
		goto k
	}
	return 0
U:
	return 0
k:
	I = 1
	aq = am + I
	if aq != 0 {
		G = G + I
		H = H + I
		am = aq
		goto T
	}
	goto F
V:
	an = v | 32
	goto W
X:
	ap = n | 32
	goto Y
G:
	J = c - al + 1
	K = ar
Z:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(J+(l2+l3)))))
	if o == 0 {
		goto aa
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if o == w {
		goto l
	}
	if uint32((w-65)&255) < 26 {
		goto ab
	}
	as = w
ac:
	at = 255
	if uint32((o-65)&at) < 26 {
		goto ad
	}
	au = o
ae:
	if as&at == au {
		goto l
	}
	return 0
aa:
	return 0
l:
	av = 1
	aw = J + av
	if aw != 0 {
		J = aw
		K = K + av
		goto Z
	}
	goto H
ab:
	as = w | 32
	goto ac
ad:
	au = o | 32
	goto ae
f:
	aB = l2 + f
	P = 1
	aC = l3 - u
	if aC == f+P {
		goto af
	}
	if aC == f {
		d = P
		goto b
	}
ag:
	aD = l3 - l1 + 1
	Q = aB
ah:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((y-48)&255) < 10 {
		goto c
	}
	if uint32((y-65)&255) < 26 {
		goto c
	}
	aE = y & 255
	if O&base.B2i32(aE == 46) != 0 {
		goto c
	}
	if aE == 45 {
		goto c
	}
	if uint32((y-97)&255) <= 25 {
		goto c
	}
	return 0
I:
	O = int32(uint32(l4&8) >> 3)
	goto f
j:
	if uint32(l3) < 4 {
		O = 0
		goto f
	}
	ax = 0
	x = ax
ai:
	ay = l2 + x
	aV = int32(*(*int8)(unsafe.Add(a, uint32(ay))))
	aW = Fn15868(m, aV)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(x)+uint32(_consts[77]))))
	aY = Fn15868(m, aX)
	a = m.M
	az = aW - aY
	if az != 0 {
		N = az
		goto m
	}
	L = 0
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if aZ == L {
		N = L
		goto m
	}
	aA = x + 1
	if uint32(aA) < 4 {
		x = aA
		goto ai
	}
	N = L
m:
	if N == 0 {
		d = ax
		goto b
	}
	O = 0
	goto f
af:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if a0 != 42 {
		goto ag
	}
	d = P
	goto b
aj:
	d = R
	goto b
c:
	R = 1
	aF = aD - R
	if aF != 0 {
		aD = aF
		Q = Q + R
		goto ah
	}
	goto aj
z:
	return 1
B:
	if uint32((z-65)&255) < 26 {
		goto ak
	}
	aI = z
al:
	aJ = 255
	if uint32((p-65)&aJ) < 26 {
		goto am
	}
	aK = p
an:
	if aI&aJ != aK {
		d = U
		goto b
	}
	goto C
ak:
	aI = z | 32
	goto al
am:
	aK = p | 32
	goto an
}
func Fn16973(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, ai, b, aj, s, G, H, I, ak, al, am, e, t, an, ao, ap int32
	var u, aq, ar, as, J, K, at, L, v, au, av, aw, f, w, N, ax int32
	var x, j, ay, O, P, g, k, h, y, l, az, aA, aB, c, aC, aD int32
	var n, Q, aE, aF, R, S, aG, aH, i, o, z, aI, aJ, A, B, C int32
	var T, U, V, D, W, E, X, p, q, Y, Z, aa, aK, ab, ac, ad int32
	var aL, ae, af, aM, aN, aO, aP, aQ, aR, aS, ag, aT, aU, aV, aW, aX int32
	var aY, d, aZ, ah, r int32
	F = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = *(*int32)(unsafe.Add(a, uint32(aj)+36))
	if s <= F {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if G != 0 {
		goto k
	}
l:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == e {
		u = e
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an <= e {
		u = e
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+0)))
	u = ap
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 66
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		r = e
		goto d
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 95
	J = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if J == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	L = at
n:
	if L <= 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	au = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn17095(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == w {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	x = ax
p:
	j = Fn17076(m, aw, b+92)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if 0 < j {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	ah = -1
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 1
	r = ah
d:
	m.G0 = b + 96
	return r
k:
	H = 5
	if uint32(H) <= uint32(s) {
		goto t
	}
	I = s
u:
	ak = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[78])))
	al = Fn15653(m, G)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if ak <= al {
		goto f
	}
	goto l
t:
	I = H
	goto u
a:
	return 0
b:
	if 0 < d {
		r = d
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if aZ != 0 {
		r = d
		goto d
	}
	ah = d
	goto s
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != 0 {
		goto v
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, base.B2i32(aV == 0), l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	d = base.B2i32(aX != 0)
	goto b
m:
	L = -1
	goto n
o:
	x = -1
	goto p
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, ab, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = base.B2i32(aR != 0)
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	O = 65
	P = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if 0 < x {
		goto x
	}
	ab = w
	ac = O
	ad = P
y:
	Fn15908(m, ad, 8974116, 3596)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ac
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af == ae {
		goto w
	}
	aM = m.T0[af].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	d = aM
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, aO, 8974116, 3596)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto r
x:
	g = 0
	k = P
	h = F
A:
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = 0
	if y == l {
		c = l
		goto e
	}
	if g < 0 {
		c = l
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if az <= g {
		c = l
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+g<<2)))
	c = aB
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aC != 3 {
		p = k
		q = h
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aD != 1 {
		p = k
		q = h
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if h == n {
		i = k
		o = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	R = *(*int32)(unsafe.Add(a, uint32(aF+n<<2)))
	if R == 0 {
		goto B
	}
	S = b + 16
	aG = Fn15099(m, Q, j, S, b+12, R)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto z
	}
	i = S
	o = n
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != aI {
		p = i
		q = o
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 0
	if z == A {
		E = A
		goto j
	}
	B = i
	C = aJ
	T = z
C:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U == V {
		goto D
	}
	E = U - V
j:
	if E != 0 {
		p = i
		q = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	X = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	Z = X
	aa = 1
E:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ab = aa
	ac = Z
	ad = aK
	goto y
F:
	Z = O
	aa = 0
	goto E
c:
	Y = g + 1
	if x != Y {
		g = Y
		k = p
		h = q
		goto A
	}
	goto F
B:
	i = Q
	o = n
	goto i
D:
	D = 1
	W = T - D
	if W != 0 {
		B = B + D
		C = C + D
		T = W
		goto C
	}
	E = A
	goto j
v:
	aT = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto b
}
func Fn17284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, h, w, a2, P, q, x, y, Q, a3, R, a4, z, S, a5, b int32
	var a6, d, e, T, a7, U, i, a8, V, a9, W, ba, X, bb, Y, bc int32
	var Z, bd, aa, be, ab, bf, ac, bg, ad, bh, ae, bi, af, bj, ag, bk int32
	var ah, bl, bm, bn, ai, bo, bp, aj, ak, bq, br, bs, bt, al, r, A int32
	var s, B, am, C, an, D, l, E, F, ao, bu, ap, bv, G, aq, bw int32
	var c, bx, f, g, ar, by, as, j, bz, at, bA, au, bB, av, bC, aw int32
	var bD, ax, bE, ay, bF, az, bG, aA, bH, aB, bI, aC, bJ, aD, bK, aE int32
	var bL, aF, bM, bN, bO, aG, bP, bQ, aH, H, aI, aJ, bR, bS, bT, aK int32
	var aL, aM, n, t, k, bU, bV, bW, aN, o, aO, aP, bX, aQ, bY, bZ int32
	var I, b0, b1, b2, J, u, b3, b4, b5, aR, aS, b6, aT int32
	var K, p, aU, aV, L, v, N, O, b7, b8, aW, b9, ca, aX, aY, aZ int64
	var cb, cc, cd, ce, cf, cg, a0, ch, ci, cj, ck, cl, cm, cn, co int64
	a1 = m.G0
	h = a1 - 16
	m.G0 = h
	K = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	w = int32(uint32(l3) >> 4)
	p = K + base.I64_extend_i32_u(w)
	if w == 0 {
		goto c
	}
	if 4294967295 < uint64(p) {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a2 == 0 {
		goto c
	}
	P = base.I32_clz(int32(uint32(base.I32_wrap_i64(p)) >> 1))
	q = 32 - P
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(x) < uint32(q) {
		goto f
	}
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if ak == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[bs].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, l2, w, bq, br+1, l0+120, ak, l0+136)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	al = l3 & -16
	n = l1 + al
	t = l2 + al
d:
	k = l3 & 15
	if k != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p
	aT = 1
j:
	m.G0 = h + 16
	return aT
b:
	aT = 0
	goto j
c:
	aU = K + 1
	if uint64(p) < uint64(aU) {
		n = l1
		t = l2
		goto d
	}
	A = l1
	B = l2
	L = K
	N = aU
	r = A
	s = B
	aV = L
	v = N
k:
	if aV&1 == 0 {
		H = 0
		goto e
	}
	am = 0
	C = -1
	O = v
l:
	an = 1
	D = am - an
	if O&2 == 0 {
		am = D
		C = C - an
		O = int64(uint64(O) >> 1)
		goto l
	}
	l = 0 - D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l) <= uint32(E) {
		H = l
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(F) <= uint32(l) {
		goto m
	}
n:
	G = E << 4
	aq = C + E
o:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = bw + G
	bx = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = 1
	g = c + 16
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	by = ar << (uint(f) % 32)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(by)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	j = 7
	bz = as<<(uint(f)%32) | int32(uint32(ar)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+14)) = uint8(bz)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bA = at<<(uint(f)%32) | int32(uint32(as)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+13)) = uint8(bA)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bB = au<<(uint(f)%32) | int32(uint32(at)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(bB)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	bC = av<<(uint(f)%32) | int32(uint32(au)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(bC)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bD = aw<<(uint(f)%32) | int32(uint32(av)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+10)) = uint8(bD)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bE = ax<<(uint(f)%32) | int32(uint32(aw)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+9)) = uint8(bE)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bF = ay<<(uint(f)%32) | int32(uint32(ax)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bF)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bG = az<<(uint(f)%32) | int32(uint32(ay)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(bG)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bH = aA<<(uint(f)%32) | int32(uint32(az)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(bH)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bI = aB<<(uint(f)%32) | int32(uint32(aA)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(bI)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bJ = aC<<(uint(f)%32) | int32(uint32(aB)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bJ)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bK = aD<<(uint(f)%32) | int32(uint32(aC)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(bK)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bL = aE<<(uint(f)%32) | int32(uint32(aD)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bL)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bM = aF<<(uint(f)%32) | int32(uint32(aE)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(bM)
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bO = bN<<(uint(f)%32) | int32(uint32(aF)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bO)
	aG = c + 31
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	bQ = bP ^ int32(uint32(bx)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bQ)
	aH = aq + 1
	if aH != 0 {
		G = G + 16
		aq = aH
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	H = l
e:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aI == 0 {
		goto b
	}
	aJ = aI + H<<4
	b7 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	b8 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aW = b7 ^ b8
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aW
	b9 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	ca = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	aX = b9 ^ ca
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int64)(unsafe.Add(a, uint32(r)))
	cb = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = aZ ^ cb
	cc = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = aY ^ cc
	*(*int64)(unsafe.Add(a, uint32(h))) = aW ^ aZ
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aY ^ aX
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bS].(func(*base.Module, int32, int32, int32))(m, h, h, bR)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	ce = *(*int64)(unsafe.Add(a, uint32(h)+8))
	cf = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ce ^ cf
	cg = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(s))) = cd ^ cg
	aK = 16
	aL = s + aK
	aM = r + aK
	a0 = v + 1
	if uint64(a0) <= uint64(p) {
		A = aM
		B = aL
		L = v
		N = a0
		r = A
		s = B
		aV = L
		v = N
		goto k
	}
	n = aM
	t = aL
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(y) <= uint32(q) {
		goto p
	}
q:
	z = x << 4
	S = x + P - 32
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = a5 + z
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	d = 1
	e = b + 16
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	a7 = T << (uint(d) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(a7)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	i = 7
	a8 = U<<(uint(d)%32) | int32(uint32(T)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(a8)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	a9 = V<<(uint(d)%32) | int32(uint32(U)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(a9)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	ba = W<<(uint(d)%32) | int32(uint32(V)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(ba)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	bb = X<<(uint(d)%32) | int32(uint32(W)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(bb)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bc = Y<<(uint(d)%32) | int32(uint32(X)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(bc)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	bd = Z<<(uint(d)%32) | int32(uint32(Y)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(bd)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	be = aa<<(uint(d)%32) | int32(uint32(Z)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(be)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	bf = ab<<(uint(d)%32) | int32(uint32(aa)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bf)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	bg = ac<<(uint(d)%32) | int32(uint32(ab)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bg)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bh = ad<<(uint(d)%32) | int32(uint32(ac)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bh)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	bi = ae<<(uint(d)%32) | int32(uint32(ad)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bi)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	bj = af<<(uint(d)%32) | int32(uint32(ae)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bj)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	bk = ag<<(uint(d)%32) | int32(uint32(af)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(bk)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	bl = ah<<(uint(d)%32) | int32(uint32(ag)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	bn = bm<<(uint(d)%32) | int32(uint32(ah)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bn)
	ai = b + 31
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bp = bo ^ int32(uint32(a6)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(bp)
	aj = S + 1
	if aj != 0 {
		z = z + 16
		S = aj
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	goto g
p:
	Q = y + (q-y)&60 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Q
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	R = Fn15813(m, a3, Q, 16, 8989451, 113)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = R
	goto q
a:
	return 0
m:
	ao = F + (0-(D+F))&-4 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ap = Fn15813(m, bu, ao, 16, 8989451, 113)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ap
	goto n
h:
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ch ^ ci
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = cj ^ ck
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bV].(func(*base.Module, int32, int32, int32))(m, l0+120, h, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aN = 0
	if k != 1 {
		goto s
	}
	u = aN
t:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+h))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+u))))
	b5 = b3 ^ b4
	*(*uint8)(unsafe.Add(a, uint32(t+u))) = uint8(b5)
u:
	aR = h + k
	aS = 16 - k
	if aS != 0 {
		goto v
	}
w:
	if k != 0 {
		goto x
	}
y:
	b6 = 128
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(b6)
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	cm = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cl ^ cm
	cn = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	co = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = cn ^ co
	goto i
s:
	o = aN
z:
	aO = t + o
	aP = o + h
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	aQ = n + o
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bZ = bX ^ bY
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(bZ)
	I = 1
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+I))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+I))))
	b2 = b0 ^ b1
	*(*uint8)(unsafe.Add(a, uint32(aO+I))) = uint8(b2)
	J = o + 2
	if l3&14 != J {
		o = J
		goto z
	}
	if l3&1 == 0 {
		goto u
	}
	u = J
	goto t
v:
	base.MemoryFill(m, aR, int32(0), aS)
	goto w
x:
	base.MemoryCopy(m, h, n, k)
	goto y
}
func Fn17285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, x, a1, S, q, y, z, T, a2, U, a3, A, V, a4, c int32
	var a5, e, f, W, a6, X, i, a7, Y, a8, Z, a9, aa, ba, ab, bb int32
	var ac, bc, ad, bd, ae, be, af, bf, ag, bg, ah, bh, ai, bi, aj, bj int32
	var ak, bk, bl, bm, al, bn, bo, am, an, r, B, s, C, ao, D, ap int32
	var E, k, F, G, aq, bp, ar, bq, H, as, br, d, bs, g, h, at int32
	var bt, au, j, bu, av, bv, aw, bw, ax, bx, ay, by, az, bz, aA, bA int32
	var aB, bB, aC, bC, aD, bD, aE, bE, aF, bF, aG, bG, aH, bH, bI, bJ int32
	var aI, bK, bL, aJ, I, aK, aL, bM, bN, bO, aM, aN, aO, bP, bQ, bR int32
	var bS, aP, t, l, n, bT, bU, bV, aQ, o, aR, aS, bW, aT, bX, bY int32
	var J, bZ, b0, b1, K, u, b2, b3, b4, b5, v int32
	var L, p, aU, aV, N, w, O, P, b6, b7, aW, b8, b9, aX, ca, cb int64
	var cc, cd, Q, ce, cf, cg, R, ch, aY, ci, cj, ck, cl, aZ, cm, cn int64
	var co, cp int64
	a0 = m.G0
	b = a0 - 16
	m.G0 = b
	L = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	x = int32(uint32(l3) >> 4)
	p = L + base.I64_extend_i32_u(x)
	if x == 0 {
		goto b
	}
	if 4294967295 < uint64(p) {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if a1 == 0 {
		goto b
	}
	S = base.I32_clz(int32(uint32(base.I32_wrap_i64(p)) >> 1))
	q = 32 - S
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(y) < uint32(q) {
		goto g
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if an != 0 {
		goto i
	}
	v = 0
c:
	m.G0 = b + 16
	return v
d:
	n = l3 & 15
	if n != 0 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = p
	v = 1
	goto c
i:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[bR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, l1, l2, x, bP, bQ+1, l0+120, an, l0+136)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aP = l3 & -16
	t = l1 + aP
	l = l2 + aP
	goto d
b:
	aU = L + 1
	if uint64(p) < uint64(aU) {
		t = l1
		l = l2
		goto d
	}
	B = l1
	C = l2
	N = L
	O = aU
	r = B
	s = C
	aV = N
	w = O
l:
	if aV&1 == 0 {
		I = 0
		goto e
	}
	ao = 0
	D = -1
	P = w
m:
	ap = 1
	E = ao - ap
	if P&2 == 0 {
		ao = E
		D = D - ap
		P = int64(uint64(P) >> 1)
		goto m
	}
	k = 0 - E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) <= uint32(F) {
		I = k
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(G) <= uint32(k) {
		goto n
	}
o:
	H = F << 4
	as = D + F
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	d = br + H
	bs = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	g = 1
	h = d + 16
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	bt = at << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(bt)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	j = 7
	bu = au<<(uint(g)%32) | int32(uint32(at)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+14)) = uint8(bu)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	bv = av<<(uint(g)%32) | int32(uint32(au)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(bv)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	bw = aw<<(uint(g)%32) | int32(uint32(av)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(bw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	bx = ax<<(uint(g)%32) | int32(uint32(aw)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(bx)
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	by = ay<<(uint(g)%32) | int32(uint32(ax)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(by)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	bz = az<<(uint(g)%32) | int32(uint32(ay)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(bz)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	bA = aA<<(uint(g)%32) | int32(uint32(az)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	bB = aB<<(uint(g)%32) | int32(uint32(aA)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(bB)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	bC = aC<<(uint(g)%32) | int32(uint32(aB)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(bC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	bD = aD<<(uint(g)%32) | int32(uint32(aC)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(bD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	bE = aE<<(uint(g)%32) | int32(uint32(aD)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(bE)
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	bF = aF<<(uint(g)%32) | int32(uint32(aE)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(bF)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	bG = aG<<(uint(g)%32) | int32(uint32(aF)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bG)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bH = aH<<(uint(g)%32) | int32(uint32(aG)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bH)
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = bI<<(uint(g)%32) | int32(uint32(aH)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bJ)
	aI = d + 31
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	bL = bK ^ int32(uint32(bs)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(bL)
	aJ = as + 1
	if aJ != 0 {
		H = H + 16
		as = aJ
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	I = k
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aK == 0 {
		goto f
	}
	aL = aK + I<<4
	b6 = *(*int64)(unsafe.Add(a, uint32(aL)))
	b7 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	aW = b6 ^ b7
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aW
	b8 = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	b9 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	aX = b8 ^ b9
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aX
	ca = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ca ^ aW
	cb = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cb ^ aX
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, b, b, bM)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)))
	cd = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Q = cc ^ cd
	ce = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = Q ^ ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cg = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	R = cf ^ cg
	ch = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = R ^ ch
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(s))) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	aM = 16
	aN = s + aM
	aO = r + aM
	aY = w + 1
	if uint64(aY) <= uint64(p) {
		B = aO
		C = aN
		N = w
		O = aY
		r = B
		s = C
		aV = N
		w = O
		goto l
	}
	t = aO
	l = aN
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(z) <= uint32(q) {
		goto q
	}
r:
	A = y << 4
	V = y + S - 32
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = a4 + A
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	e = 1
	f = c + 16
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	a6 = W << (uint(e) % 32)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(a6)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	i = 7
	a7 = X<<(uint(e)%32) | int32(uint32(W)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(a7)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	a8 = Y<<(uint(e)%32) | int32(uint32(X)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(a8)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	a9 = Z<<(uint(e)%32) | int32(uint32(Y)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(a9)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	ba = aa<<(uint(e)%32) | int32(uint32(Z)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(ba)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bb = ab<<(uint(e)%32) | int32(uint32(aa)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(bb)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bc = ac<<(uint(e)%32) | int32(uint32(ab)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(bc)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bd = ad<<(uint(e)%32) | int32(uint32(ac)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bd)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	be = ae<<(uint(e)%32) | int32(uint32(ad)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(be)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bf = af<<(uint(e)%32) | int32(uint32(ae)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bf)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bg = ag<<(uint(e)%32) | int32(uint32(af)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(bg)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bh = ah<<(uint(e)%32) | int32(uint32(ag)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bh)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bi = ai<<(uint(e)%32) | int32(uint32(ah)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bi)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bj = aj<<(uint(e)%32) | int32(uint32(ai)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bk = ak<<(uint(e)%32) | int32(uint32(aj)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bm = bl<<(uint(e)%32) | int32(uint32(ak)>>(uint(i)%32))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bm)
	al = c + 31
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	bo = bn ^ int32(uint32(a5)>>7)&135
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bo)
	am = V + 1
	if am != 0 {
		A = A + 16
		V = am
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	goto h
q:
	T = z + (q-z)&60 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	U = Fn15813(m, a2, T, 16, 8989451, 113)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if U == 0 {
		v = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = U
	goto r
a:
	return 0
t:
	v = 0
	goto c
f:
	goto t
n:
	aq = G + (0-(E+G))&-4 + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ar = Fn15813(m, bp, aq, 16, 8989451, 113)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ar == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ar
	goto o
j:
	ci = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ci ^ cj
	ck = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	cl = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ck ^ cl
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.T0[bU].(func(*base.Module, int32, int32, int32))(m, l0+120, b, bT)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	aQ = 0
	if n != 1 {
		goto u
	}
	u = aQ
v:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+b))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(t+u))))
	b4 = b2 ^ b3
	*(*uint8)(unsafe.Add(a, uint32(l+u))) = uint8(b4)
w:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	if n != 0 {
		goto x
	}
y:
	b5 = 128
	*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(b5)
	cm = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	cn = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = cm ^ cn
	co = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = co ^ cp
	goto k
u:
	o = aQ
z:
	aR = l + o
	aS = o + b
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	aT = t + o
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	bY = bW ^ bX
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(bY)
	J = 1
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+J))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aT+J))))
	b1 = bZ ^ b0
	*(*uint8)(unsafe.Add(a, uint32(aR+J))) = uint8(b1)
	K = o + 2
	if l3&14 != K {
		o = K
		goto z
	}
	if l3&1 == 0 {
		goto w
	}
	u = K
	goto v
x:
	base.MemoryCopy(m, b, l, n)
	goto y
}
func Fn17965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, u, J, K, v, i, aB, L, aC, N, aD, aE, aF, aG, aH, b int32
	var w, aI, d, aJ, k, aK, aL, aM, f, O, P, h, c, Q, R, S int32
	var l, aN, g, aO, T, U, aP, V, aQ, W, aR, aS, X, aT, aU, Y int32
	var Z, aa, ab, ac, x, n, ad, y, ae, aV, aW, af, o, z, ag, A int32
	var p, aX, aY, aZ, a0, B, C, ah, ai, D, aj, a1, ak, al, q, E int32
	var F, G, a2, a3, a4, r, a5, am, an, ao, a6, a7, ap, a8, a9, ba int32
	var bb, bc, bd, aq, ar, be, as, bf, bg, bh, bi, s, bj, bk, bl, bm int32
	var at, au, bn, bo, t, av, aw, H, I, bp, ax, bq, br, bs, ay, az int32
	var bt, bu, bv, aA, j int32
	e = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(u)+144))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	v = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i = *(*int32)(unsafe.Add(a, uint32(u)+148))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	L = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(u)+152))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[aD].(func(*base.Module, int32, int32))(m, l5, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[aF].(func(*base.Module, int32, int32))(m, l5, l1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = m.G0
	b = aH - 2288
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+144))
	d = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+152))
	k = *(*int32)(unsafe.Add(a, uint32(w)+148))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aL = Fn15941(m, b+36, b - -64, 2144)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto e
	}
	au = e
f:
	m.G0 = b + 2288
	if au == 0 {
		j = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[bn].(func(*base.Module, int32, int32))(m, l5, 2)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if K != 0 {
		goto g
	}
h:
	j = 1
b:
	return j
a:
	return 0
e:
	f = d << 1
	O = 0
	if d == O {
		q = O
		goto c
	}
	P = d & 3
	if 4 <= uint32(d) {
		goto i
	}
	ab = l3
	ac = b + 2208
j:
	x = ab
	n = ac
	ad = P
k:
	y = 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aV = ae & 15
	*(*uint8)(unsafe.Add(a, uint32(n+y))) = uint8(aV)
	aW = int32(uint32(ae) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aW)
	af = ad - y
	if af != 0 {
		x = x + y
		n = n + 2
		ad = af
		goto k
	}
l:
	o = 0
	if f == o {
		q = o
		goto c
	}
	z = 0
	if 4 <= uint32(f) {
		goto m
	}
	ah = o
	ai = z
n:
	D = z
	aj = ah
o:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+(b+2208+ai)))))
	ak = aj + a1
	al = D + 1
	if al != 2 {
		D = al
		aj = ak
		goto o
	}
	q = ak
c:
	E = b + 2208 + f
	F = 15
	G = f*F - q
	a2 = G & F
	*(*uint8)(unsafe.Add(a, uint32(E)+2)) = uint8(a2)
	a3 = int32(uint32(G&240) >> 4)
	*(*uint8)(unsafe.Add(a, uint32(E)+1)) = uint8(a3)
	a4 = int32(uint32(G)>>8) & F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(a4)
	r = e
p:
	m.T0[aK].(func(*base.Module, int32, int32))(m, l5, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(am) < uint32(d) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = am - d
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = an + d
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+2208+r))))
	a6 = Fn17963(m, l0, an, ao, (15-ao)&255, l4, l5, b+36)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto r
	}
	s = 0
d:
	bj = Fn15947(m, b+36)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn15911(m, b - -64, 2144)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15911(m, b+2208, 67)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bj != 0 {
		goto s
	}
	at = 0
t:
	au = at
	goto f
i:
	h = l3
	c = b + 2208
	Q = d & -4
u:
	R = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = 15
	aN = S & l
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(aN)
	g = 4
	aO = int32(uint32(S) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aO)
	T = 3
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h+R))))
	aP = U & l
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(aP)
	V = 2
	aQ = int32(uint32(U) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+V))) = uint8(aQ)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+V))))
	aR = W & l
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(aR)
	aS = int32(uint32(W) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(aS)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h+T))))
	aT = X & l
	*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(aT)
	aU = int32(uint32(X) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(c+6))) = uint8(aU)
	Y = h + g
	Z = c + 8
	aa = Q - g
	if aa != 0 {
		h = Y
		c = Z
		Q = aa
		goto u
	}
	if P == 0 {
		goto l
	}
	ab = Y
	ac = Z
	goto j
m:
	ag = o
	A = z
v:
	p = b + 2208 + A
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	B = ag + aX + aY + aZ + a0
	C = A + 4
	if f&-4 != C {
		ag = B
		A = C
		goto v
	}
	if f&2 == 0 {
		q = B
		goto c
	}
	ah = B
	ai = C
	goto n
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	m.T0[a8].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[ba].(func(*base.Module, int32, int32))(m, b, 1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	m.T0[bc].(func(*base.Module, int32, int32))(m, b, l5)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aq = 0
	ar = b + 32
	if ar == aq {
		goto x
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+36)+12))
	*(*int32)(unsafe.Add(a, uint32(ar))) = be
	as = 1
y:
	if as == 0 {
		s = aq
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bg = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, b, b - -64, bf, l6, 32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	s = bh
	goto d
q:
	s = 0
	goto d
r:
	ap = r + 1
	if f+3 == ap {
		goto w
	}
	r = ap
	goto p
x:
	as = 0
	goto y
s:
	at = s
	goto t
g:
	t = l1
	av = 0
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(aw) < uint32(v) {
		j = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aw - v
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = H + v
	I = av + 1
	m.T0[aB].(func(*base.Module, int32, int32))(m, l5, I)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if t&1 == 0 {
		goto A
	}
	ay = 1
	az = int32(uint32(t-ay) >> (uint(ay) % 32))
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, az)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, H, l6, l6, 32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		j = e
		goto b
	}
	aA = az
B:
	if I != K {
		t = aA
		av = I
		goto z
	}
	goto h
A:
	ax = int32(uint32(t) >> 1)
	m.T0[L].(func(*base.Module, int32, int32))(m, l5, ax)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l4, l5, l6, H, l6, 32)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		aA = ax
		goto B
	}
	j = e
	goto b
}
func Fn18712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, X, b, Y, Z, aa, ab, ac, B, ad, p, C, D, E, ae, af int32
	var ag, t, ah, ai, aj, ak, F, al, am, u, an, G, ao, q, H, I int32
	var J, K, v, ap, L, N, O, c, P, Q, aq, ar, l, n, w, as int32
	var at, au, av, aw, x, ax, ay, az, aA, aB, aC, aD, r, aE, aF, aG int32
	var R, S, aH, h, aI, aJ, i, aK, T, aL, y, d, s, j, o, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, U, V, aX, f, g, aY int32
	var aZ, z, A, a0, a1, e int32
	var W, a2, a3, a4, a5 int64
	k = 0
	X = m.G0
	b = X - 96
	m.G0 = b
	Y = Fn18713(m, l0, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if C != 0 {
		goto l
	}
	if p == 0 {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = Fn18714(m, p, ay, az, aA, aB, 0, l1, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	e = aC
b:
	m.G0 = b + 96
	return e
a:
	return 0
k:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8985518, 467, 8778762)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 132, B, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = k
	goto b
e:
	Fn15911(m, b, 64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15554(m, z)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	e = A
	goto b
f:
	aI = Fn15557(m, l, N, O, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto n
	}
	i = Fn15556(m, l)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if i == 0 {
		goto h
	}
	if h == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 16777216
	T = Fn15555(m, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if T == 0 {
		goto h
	}
	if h != 0 {
		goto q
	}
	y = b
r:
	d = T
	s = l1
	j = l2
	o = 2
s:
	aM = Fn15558(m, d, b+72, 4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto t
	}
	aO = Fn15558(m, d, ar, P)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto u
	}
	aQ = Fn15558(m, d, aq, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto v
	}
	if uint32(i) <= uint32(j) {
		goto w
	}
	aU = Fn15559(m, d, y, 0, i)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto x
	}
	if j == 0 {
		goto i
	}
	base.MemoryCopy(m, s, y, j)
i:
	f = d
	g = 1
c:
	if h == 0 {
		z = f
		A = g
		goto e
	}
	Fn15910(m, h, n, 8985518, 318)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15554(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	e = g
	goto b
d:
	z = 0
	A = c
	goto e
g:
	r = b + 72
	*(*int64)(unsafe.Add(a, uint32(r)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(r))) = 8774738
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	aF = Fn15560(m, l, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF <= 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if uint32(R) < 65 {
		h = k
		goto f
	}
	S = Fn15906(m, R, 8985518, 239)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if S != 0 {
		h = S
		goto f
	}
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = Fn15561(m, D, 9130039)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if E != 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ai != 0 {
		goto z
	}
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8985518, 499, 8778762)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 57, 137, u, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = u
	goto b
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if J != 0 {
		goto A
	}
B:
	v = Fn15906(m, q, 8985518, 504)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	L = 0
	if v == L {
		e = L
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	N = v
	O = q
C:
	c = 0
	if uint32(l2-1073741825) < 3221225472 {
		e = c
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 1073741824 < uint32(P) {
		e = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1073741824 < uint32(Q) {
		e = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	if E != 0 {
		h = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8694883
	w = b + 72
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(w))) = W
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = a3
	at = Fn15560(m, l, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto d
	}
	if n == 0 {
		goto D
	}
	if l2 == n {
		goto g
	}
	switch n - 20 {
	case 0, 8, 12, 28, 44:
		goto g
	default:
		goto d
	}
E:
	G = Fn15178(m, p)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if G <= 0 {
		e = 0
		goto b
	}
	q = G
	H = k
	I = k
	goto j
y:
	if p != 0 {
		goto E
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8985518, 484, 8778762)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 57, 129, t, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	e = t
	goto b
z:
	aj = Fn15561(m, D, 9164412)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto F
	}
	F = 132
G:
	q = F
	H = 3
	I = 23685456
	goto j
F:
	F = 164
	goto G
A:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if K != 0 {
		N = J
		O = K
		goto C
	}
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	goto g
m:
	Fn15026(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn15027(m, 8985518, 518, 8778762)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 129, x, x)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = x
	goto b
n:
	f = 0
	g = c
	goto c
h:
	f = 0
	g = c
	goto c
o:
	if 64 < uint32(i) {
		z = 0
		A = c
		goto e
	}
	goto p
q:
	y = h
	goto r
t:
	f = d
	g = c
	goto c
u:
	f = d
	g = c
	goto c
v:
	f = d
	g = c
	goto c
H:
	Fn15554(m, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 8
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(U)%32)) ^ base.I32_rotr(o, U)
	V = Fn15555(m, l)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if V != 0 {
		d = V
		s = s + i
		j = j - i
		o = o + 1
		goto s
	}
	f = 0
	g = c
	goto c
w:
	aS = Fn15559(m, d, s, 0, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto I
	}
	if j != i {
		goto H
	}
	goto i
I:
	f = d
	g = c
	goto c
x:
	f = d
	g = c
	goto c
}
func Fn18827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, ec, g, ed, x, ee, ef, o, eg, eh, bN, ei, ej, ek, bO, el int32
	var em, en, bP, eo, ep, eq, bQ, er, bR, es, et, y, eu, bS, bT, bU int32
	var ev, bV, ew, ex, bW, bX, ey, ez, eA, eB, S, z, T, bY, eC, c int32
	var bZ, A, h, eD, B, eE, b0, eF, eG, eH, eI, U, l, b1, V, W int32
	var X, eJ, b2, eK, Y, C, b3, b4, b5, Z, b6, b7, aa, ab, b8, b9 int32
	var ac, ad, ca, ae, af, cb, ag, ah, cc, cd, ce, cf, cg, ch, ci, cj int32
	var eL, ai, ck, cl, aj, cm, ak, al, cn, am, an, co, ao, ap, cp, cq int32
	var aq, ar, as, at, eM, cr, eN, au, D, cs, ct, cu, av, cv, cw, aw int32
	var ax, cx, cy, ay, az, cz, aA, aB, cA, aC, aD, cB, cC, cD, cE, cF int32
	var cG, cH, cI, eO, aE, cJ, cK, aF, cL, aG, aH, cM, aI, aJ, cN, aK int32
	var aL, cO, cP, aM, aN, aO, aP, eP, cQ, eQ, aQ, E, cR, cS, cT, aR int32
	var cU, cV, aS, aT, cW, cX, aU, aV, cY, aW, aX, cZ, aY, aZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, eR, a0, c8, c9, a1, da, a2, a3, db, a4 int32
	var a5, dc, a6, a7, dd, de, a8, a9, ba, bb, eS, df, eT, bc, F, dg int32
	var dh, di, bd, dj, dk, be, bf, dl, dm, bg, bh, dn, bi, bj, do, bk int32
	var bl, dp, dq, dr, ds, dt, du, dv, dw, eU, bm, dx, dy, bn, dz, bo int32
	var bp, dA, bq, br, dB, bs, bt, dC, dD, bu, p, dE, dF, bv, G, eV int32
	var q, dG, dH, dI, eW, eX, bw, bx, dJ, dK, dL, dM, dN, H, I, dO int32
	var J, dP, dQ, eY, eZ, dR, e0, by, dS, n, e1, dT, K, dU, L, e2 int32
	var j, e3, e4, e5, e6, e7, e8, dV, e9, b, fa, bz, fb, d, bA, fc int32
	var bB, fd, fe, ff, fg, fh, dW, bC, fi, fj, fk, e, fl, bD, fm, bE int32
	var fn, fo, fp, fq, fr, dX, bF, fs, ft, fu, fv, fw, fx, r, fy, i int32
	var fz, dY, fA, fB, fC, s, dZ, d0, bG, N, fD, t, d1, d2, d3, fE int32
	var fF, bH, bI, d4, d5, d6, d7, d8, O, P, d9, Q, R, u, fG, fH int32
	var fI, ea, fJ, f, fK, bJ, fL, bK, fM, fN, fO, fP, fQ, eb, bL, fR int32
	var fS, fT, fU, fV, bM, fW, v, w int32
	var fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk int64
	_, _ = fv, fU
	k = 0
	ec = m.G0
	g = ec - 16
	m.G0 = g
	if l1&7 == k {
		goto y
	}
	if l1&4 == 0 {
		y = 1
		goto k
	}
	if l2 == 1 {
		goto z
	}
	es = Fn15230(m, l0)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	y = base.B2i32(es != 0)
k:
	eu = base.B2i32(l1&2 == 0)
	bS = y & eu
	if l1&2 == 0 {
		z = bS
		goto l
	}
	if y == 0 {
		z = bS
		goto l
	}
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bT
	bU = g + 12
	if bU != 0 {
		goto A
	}
B:
	bV = 0
	ew = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ew == bV {
		S = bV
		goto m
	}
	if l0 == 0 {
		goto C
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bW = base.B2i32(3 < ex)
D:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bW != 0 {
		goto E
	}
	eA = Fn15231(m, l0, bX)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	S = eA
m:
	z = base.B2i32(S != 0)
l:
	if l1&1 == 0 {
		K = z
		goto n
	}
	if z == 0 {
		w = k
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	bY = g + 8
	if bY != 0 {
		goto F
	}
G:
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c == 0 {
		K = T
		goto n
	}
	bZ = 0
	A = g + 12
	*(*int32)(unsafe.Add(a, uint32(A))) = bZ
	h = Fn14407(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if h != 0 {
		goto H
	}
	dT = bZ
I:
	K = base.B2i32(dT != 0)
n:
	dU = 3
	if l1&dU != dU {
		goto J
	}
	if K == 0 {
		w = k
		goto c
	}
	L = 0
	e2 = m.G0
	j = e2 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e3 == L {
		v = k
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e4 == 0 {
		v = k
		goto d
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e5 == 0 {
		v = k
		goto d
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if e6 == 0 {
		v = k
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn16090(m, e7, j+12, j+8)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = Fn15906(m, 100, 8986298, 92)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
L:
	if b == 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fj == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9093927
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9029959
	*(*int32)(unsafe.Add(a, uint32(b))) = 8450569
	fk = m.G0
	e = fk - 32
	m.G0 = e
	fl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fl != 0 {
		goto M
	}
	dX = 0
N:
	Fn120(m, e+12)
	a = m.M
	bF = b + dX*20
	fs = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(bF)+32)) = fs
	gb = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = gc
	m.G0 = e + 32
	ft = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, b+16, ft)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
p:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	r = Fn14379(m, fx)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	if r == 0 {
		goto o
	}
	i = Fn14407(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	if i == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	fB = Fn15235(m, r, l0, fA, i)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	if fB == 0 {
		Q = r
		R = i
		u = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s != 0 {
		goto P
	}
	dZ = 0
Q:
	if dZ == 0 {
		goto R
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if bG != 0 {
		goto S
	}
	N = 1
T:
	fD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bG != fD {
		O = N
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if d1 < t {
		O = N
		goto e
	}
	if bG != 0 {
		goto U
	}
	d2 = -1
V:
	if t < d1 {
		goto q
	}
	if t <= 0 {
		goto W
	}
	d3 = t<<2 - 4
	fE = *(*int32)(unsafe.Add(a, uint32(i)))
	fF = *(*int32)(unsafe.Add(a, uint32(s)))
	bH = d3 + fE
	bI = fF + d3
	d4 = t + 1
X:
	d5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(d6) < uint32(d5) {
		O = N
		goto e
	}
	if uint32(d5) < uint32(d6) {
		goto q
	}
	d7 = 4
	d8 = d4 - 1
	if 2 <= d8 {
		bH = bH - d7
		bI = bI - d7
		d4 = d8
		goto X
	}
	P = 0
h:
	Q = r
	R = i
	u = base.B2i32(P == 0)
g:
	Fn14406(m, R)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	Fn14383(m, Q)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if b == 0 {
		goto r
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fI == 0 {
		goto r
	}
	if u == 1 {
		goto Y
	}
	ea = 8713990
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = ea
	fJ = m.G0
	f = fJ - 32
	m.G0 = f
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fK != 0 {
		goto aa
	}
	eb = 0
ab:
	Fn120(m, f+12)
	a = m.M
	bL = b + eb*20
	fR = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(bL)+32)) = fR
	gj = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = gk
	m.G0 = f + 32
	fS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fU = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, b+16, fS)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	bM = 8818615
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
r:
	Fn15908(m, b, 8986298, 108)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	v = u
d:
	m.G0 = j + 16
	w = base.B2i32(v != 0)
c:
	m.G0 = g + 16
	return w
y:
	w = 1
	goto c
z:
	ed = m.G0
	x = ed - 16
	m.G0 = x
	ee = Fn15229(m, l0, x+12)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee != 0 {
		goto ac
	}
	bR = 0
ad:
	m.G0 = x + 16
	y = base.B2i32(bR != 0)
	goto k
a:
	return 0
ac:
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if o&1 != 0 {
		goto ae
	}
af:
	if o&8 != 0 {
		goto ag
	}
ah:
	if o&128 != 0 {
		goto ai
	}
aj:
	if o&256 != 0 {
		goto ak
	}
al:
	bR = base.B2i32(o == 0)
	goto ad
ae:
	Fn15026(m)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	Fn15027(m, 8983188, 37, 8419618)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bN = 0
	Fn15028(m, 5, 117, bN, bN)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto af
ag:
	Fn15026(m)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Fn15027(m, 8983188, 39, 8419618)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bO = 0
	Fn15028(m, 5, 120, bO, bO)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto ah
ai:
	Fn15026(m)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	Fn15027(m, 8983188, 41, 8419618)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bP = 0
	Fn15028(m, 5, 126, bP, bP)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aj
ak:
	Fn15026(m)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	Fn15027(m, 8983188, 43, 8419618)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bQ = 0
	Fn15028(m, 5, 103, bQ, bQ)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto al
A:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ev
	goto B
C:
	bW = 0
	goto D
E:
	ey = Fn15232(m, l0, bX, g+8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	S = ey
	goto m
F:
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(bY))) = eC
	goto G
H:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != 0 {
		goto am
	}
	U = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == U {
		n = U
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b1 == 0 {
		goto an
	}
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = ba - 1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eS&4 != 0 {
		goto ao
	}
	if ba == 0 {
		goto ap
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = *(*int32)(unsafe.Add(a, uint32(eU+bb<<2)))
	dx = 0
	dy = 16
	bn = int32(uint32(bm) >> (uint(dy) % 32))
	if bn != 0 {
		goto aq
	}
	dz = dx
ar:
	if bn != 0 {
		goto as
	}
	bo = bm
at:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto au
	}
	dA = 0
av:
	if bp != 0 {
		goto aw
	}
	bq = bo
ax:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto ay
	}
	dB = 0
az:
	if br != 0 {
		goto aA
	}
	bs = bq
aB:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto aC
	}
	dC = 0
aD:
	if bt != 0 {
		goto aE
	}
	dD = bs
aF:
	bu = bb<<5 | base.B2i32(bm != dx) | dz | dA | dB | dC + base.B2i32(1 < uint32(dD))
s:
	n = base.B2i32(bu == b1)
b:
	Fn14406(m, h)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	dT = n
	goto I
i:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	dQ = 64
	if J == dP {
		by = dQ
		goto t
	}
	if c == 0 {
		by = dQ
		goto t
	}
	eY = Fn14425(m, c, 23346280)
	a = m.M
	if eY < 0 {
		goto aG
	}
	eZ = Fn14425(m, c, J)
	a = m.M
	if eZ < 0 {
		goto aH
	}
	dR = 32
aI:
	e0 = *(*int32)(unsafe.Add(a, uint32(A)))
	by = dR | e0
t:
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	dS = 0
aJ:
	n = base.B2i32(dS != 0)
	goto b
aK:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto aL
	}
	dE = 0
aM:
	if dE == 0 {
		goto aN
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bv != 0 {
		goto aO
	}
	G = 1
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bv != eV {
		H = G
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if dG < q {
		H = G
		goto f
	}
	if bv != 0 {
		goto aQ
	}
	dH = -1
aR:
	if q < dG {
		goto u
	}
	if q <= 0 {
		goto aS
	}
	dI = q<<2 - 4
	eW = *(*int32)(unsafe.Add(a, uint32(h)))
	eX = *(*int32)(unsafe.Add(a, uint32(p)))
	bw = dI + eW
	bx = eX + dI
	dJ = q + 1
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(bw)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(dL) < uint32(dK) {
		H = G
		goto f
	}
	if uint32(dK) < uint32(dL) {
		goto u
	}
	dM = 4
	dN = dJ - 1
	if 2 <= dN {
		bw = bw - dM
		bx = bx - dM
		dJ = dN
		goto aT
	}
	I = 0
j:
	if I < 0 {
		goto aU
	}
	dO = B
aV:
	J = dO
	goto i
am:
	if l0 == 0 {
		goto aW
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b0 = eE
aX:
	if b0 == 0 {
		J = B
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if eF == 0 {
		J = B
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eH = Fn14486(m, h, 23346280, eG)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	if eH != 0 {
		goto aK
	}
	n = 0
	goto b
aW:
	b0 = 0
	goto aX
an:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	X = W - 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if eJ&4 != 0 {
		goto aY
	}
	if W == 0 {
		goto aZ
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(eL+X<<2)))
	ck = 0
	cl = 16
	aj = int32(uint32(ai) >> (uint(cl) % 32))
	if aj != 0 {
		goto a0
	}
	cm = ck
a1:
	if aj != 0 {
		goto a2
	}
	ak = ai
a3:
	al = int32(uint32(ak) >> 8)
	if al != 0 {
		goto a4
	}
	cn = 0
a5:
	if al != 0 {
		goto a6
	}
	am = ak
a7:
	an = int32(uint32(am) >> 4)
	if an != 0 {
		goto a8
	}
	co = 0
a9:
	if an != 0 {
		goto ba
	}
	ao = am
bb:
	ap = int32(uint32(ao) >> 2)
	if ap != 0 {
		goto bc
	}
	cp = 0
bd:
	if ap != 0 {
		goto be
	}
	cq = ao
bf:
	aq = X<<5 | base.B2i32(ai != ck) | cm | cn | co | cp + base.B2i32(1 < uint32(cq))
v:
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = as - 1
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eM&4 != 0 {
		goto bg
	}
	if as == 0 {
		goto bh
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(eO+at<<2)))
	cJ = 0
	cK = 16
	aF = int32(uint32(aE) >> (uint(cK) % 32))
	if aF != 0 {
		goto bi
	}
	cL = cJ
bj:
	if aF != 0 {
		goto bk
	}
	aG = aE
bl:
	aH = int32(uint32(aG) >> 8)
	if aH != 0 {
		goto bm
	}
	cM = 0
bn:
	if aH != 0 {
		goto bo
	}
	aI = aG
bp:
	aJ = int32(uint32(aI) >> 4)
	if aJ != 0 {
		goto bq
	}
	cN = 0
br:
	if aJ != 0 {
		goto bs
	}
	aK = aI
bt:
	aL = int32(uint32(aK) >> 2)
	if aL != 0 {
		goto bu
	}
	cO = 0
bv:
	if aL != 0 {
		goto bw
	}
	cP = aK
bx:
	aM = at<<5 | base.B2i32(aE != cJ) | cL | cM | cN | cO + base.B2i32(1 < uint32(cP))
w:
	if aq <= aM {
		n = U
		goto b
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = aO - 1
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if eP&4 != 0 {
		goto by
	}
	if aO == 0 {
		goto bz
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(eR+aP<<2)))
	c8 = 0
	c9 = 16
	a1 = int32(uint32(a0) >> (uint(c9) % 32))
	if a1 != 0 {
		goto bA
	}
	da = c8
bB:
	if a1 != 0 {
		goto bC
	}
	a2 = a0
bD:
	a3 = int32(uint32(a2) >> 8)
	if a3 != 0 {
		goto bE
	}
	db = 0
bF:
	if a3 != 0 {
		goto bG
	}
	a4 = a2
bH:
	a5 = int32(uint32(a4) >> 4)
	if a5 != 0 {
		goto bI
	}
	dc = 0
bJ:
	if a5 != 0 {
		goto bK
	}
	a6 = a4
bL:
	a7 = int32(uint32(a6) >> 2)
	if a7 != 0 {
		goto bM
	}
	dd = 0
bN:
	if a7 != 0 {
		goto bO
	}
	de = a6
bP:
	a8 = aP<<5 | base.B2i32(a0 != c8) | da | db | dc | dd + base.B2i32(1 < uint32(de))
x:
	n = base.B2i32(1 < a8)
	goto b
aY:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < b2 {
		goto bQ
	}
	ci = V
bR:
	if W != 0 {
		goto bS
	}
	cj = 0
bT:
	aq = cj
	goto v
bQ:
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = eK
	C = X
	b3 = V
	b4 = b2
	b5 = V
bU:
	if C != 0 {
		goto bV
	}
	Z = -1
bW:
	b6 = 0
	b7 = 16
	aa = *(*int32)(unsafe.Add(a, uint32(Y)))
	ab = int32(uint32(aa) >> (uint(b7) % 32))
	if ab != 0 {
		goto bX
	}
	b8 = b6
bY:
	b9 = 0
	if ab != 0 {
		goto bZ
	}
	ac = aa
b0:
	ad = int32(uint32(ac) >> 8)
	if ad != 0 {
		goto b1
	}
	ca = b9
b2:
	if ad != 0 {
		goto b3
	}
	ae = ac
b4:
	af = int32(uint32(ae) >> 4)
	if af != 0 {
		goto b5
	}
	cb = 0
b6:
	if af != 0 {
		goto b7
	}
	ag = ae
b8:
	ah = int32(uint32(ag) >> 2)
	if ah != 0 {
		goto b9
	}
	cc = 0
ca:
	if ah != 0 {
		goto cb
	}
	cd = ag
cc:
	if C != 0 {
		goto cd
	}
	ce = b8 | base.B2i32(aa != b9) | ca | cb | cc + base.B2i32(1 < uint32(cd))
ce:
	cf = (Z^-1)&32 + b3 + ce
	cg = 1
	ch = b4 - cg
	if ch != 0 {
		Y = Y + 4
		C = C - cg
		b3 = cf
		b4 = ch
		b5 = Z
		goto bU
	}
	ci = cf
	goto bR
bV:
	Z = b5
	goto bW
bX:
	b8 = b7
	goto bY
bZ:
	ac = ab
	goto b0
b1:
	ca = 8
	goto b2
b3:
	ae = ad
	goto b4
b5:
	cb = 4
	goto b6
b7:
	ag = af
	goto b8
b9:
	cc = 2
	goto ca
cb:
	cd = ah
	goto cc
cd:
	ce = b6
	goto ce
bS:
	cj = ci
	goto bT
aZ:
	aq = 0
	goto v
a0:
	cm = cl
	goto a1
a2:
	ak = aj
	goto a3
a4:
	cn = 8
	goto a5
a6:
	am = al
	goto a7
a8:
	co = 4
	goto a9
ba:
	ao = an
	goto bb
bc:
	cp = 2
	goto bd
be:
	cq = ap
	goto bf
bg:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cr {
		goto cf
	}
	cH = ar
cg:
	if as != 0 {
		goto ch
	}
	cI = 0
ci:
	aM = cI
	goto w
cf:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	au = eN
	D = at
	cs = ar
	ct = cr
	cu = ar
cj:
	if D != 0 {
		goto ck
	}
	av = -1
cl:
	cv = 0
	cw = 16
	aw = *(*int32)(unsafe.Add(a, uint32(au)))
	ax = int32(uint32(aw) >> (uint(cw) % 32))
	if ax != 0 {
		goto cm
	}
	cx = cv
cn:
	cy = 0
	if ax != 0 {
		goto co
	}
	ay = aw
cp:
	az = int32(uint32(ay) >> 8)
	if az != 0 {
		goto cq
	}
	cz = cy
cr:
	if az != 0 {
		goto cs
	}
	aA = ay
ct:
	aB = int32(uint32(aA) >> 4)
	if aB != 0 {
		goto cu
	}
	cA = 0
cv:
	if aB != 0 {
		goto cw
	}
	aC = aA
cx:
	aD = int32(uint32(aC) >> 2)
	if aD != 0 {
		goto cy
	}
	cB = 0
cz:
	if aD != 0 {
		goto cA
	}
	cC = aC
cB:
	if D != 0 {
		goto cC
	}
	cD = cx | base.B2i32(aw != cy) | cz | cA | cB + base.B2i32(1 < uint32(cC))
cD:
	cE = (av^-1)&32 + cs + cD
	cF = 1
	cG = ct - cF
	if cG != 0 {
		au = au + 4
		D = D - cF
		cs = cE
		ct = cG
		cu = av
		goto cj
	}
	cH = cE
	goto cg
ck:
	av = cu
	goto cl
cm:
	cx = cw
	goto cn
co:
	ay = ax
	goto cp
cq:
	cz = 8
	goto cr
cs:
	aA = az
	goto ct
cu:
	cA = 4
	goto cv
cw:
	aC = aB
	goto cx
cy:
	cB = 2
	goto cz
cA:
	cC = aD
	goto cB
cC:
	cD = cv
	goto cD
ch:
	cI = cH
	goto ci
bh:
	aM = 0
	goto w
bi:
	cL = cK
	goto bj
bk:
	aG = aF
	goto bl
bm:
	cM = 8
	goto bn
bo:
	aI = aH
	goto bp
bq:
	cN = 4
	goto br
bs:
	aK = aJ
	goto bt
bu:
	cO = 2
	goto bv
bw:
	cP = aL
	goto bx
by:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < cQ {
		goto cE
	}
	c6 = aN
cF:
	if aO != 0 {
		goto cG
	}
	c7 = 0
cH:
	a8 = c7
	goto x
cE:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = eQ
	E = aP
	cR = aN
	cS = cQ
	cT = aN
cI:
	if E != 0 {
		goto cJ
	}
	aR = -1
cK:
	cU = 0
	cV = 16
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aT = int32(uint32(aS) >> (uint(cV) % 32))
	if aT != 0 {
		goto cL
	}
	cW = cU
cM:
	cX = 0
	if aT != 0 {
		goto cN
	}
	aU = aS
cO:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto cP
	}
	cY = cX
cQ:
	if aV != 0 {
		goto cR
	}
	aW = aU
cS:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto cT
	}
	cZ = 0
cU:
	if aX != 0 {
		goto cV
	}
	aY = aW
cW:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto cX
	}
	c0 = 0
cY:
	if aZ != 0 {
		goto cZ
	}
	c1 = aY
c0:
	if E != 0 {
		goto c1
	}
	c2 = cW | base.B2i32(aS != cX) | cY | cZ | c0 + base.B2i32(1 < uint32(c1))
c2:
	c3 = (aR^-1)&32 + cR + c2
	c4 = 1
	c5 = cS - c4
	if c5 != 0 {
		aQ = aQ + 4
		E = E - c4
		cR = c3
		cS = c5
		cT = aR
		goto cI
	}
	c6 = c3
	goto cF
cJ:
	aR = cT
	goto cK
cL:
	cW = cV
	goto cM
cN:
	aU = aT
	goto cO
cP:
	cY = 8
	goto cQ
cR:
	aW = aV
	goto cS
cT:
	cZ = 4
	goto cU
cV:
	aY = aX
	goto cW
cX:
	c0 = 2
	goto cY
cZ:
	c1 = aZ
	goto c0
c1:
	c2 = cU
	goto c2
cG:
	c7 = c6
	goto cH
bz:
	a8 = 0
	goto x
bA:
	da = c9
	goto bB
bC:
	a2 = a1
	goto bD
bE:
	db = 8
	goto bF
bG:
	a4 = a3
	goto bH
bI:
	dc = 4
	goto bJ
bK:
	a6 = a5
	goto bL
bM:
	dd = 2
	goto bN
bO:
	de = a7
	goto bP
ao:
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < df {
		goto c3
	}
	dv = a9
c4:
	if ba != 0 {
		goto c5
	}
	dw = 0
c6:
	bu = dw
	goto s
c3:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = eT
	F = bb
	dg = a9
	dh = df
	di = a9
c7:
	if F != 0 {
		goto c8
	}
	bd = -1
c9:
	dj = 0
	dk = 16
	be = *(*int32)(unsafe.Add(a, uint32(bc)))
	bf = int32(uint32(be) >> (uint(dk) % 32))
	if bf != 0 {
		goto da
	}
	dl = dj
db:
	dm = 0
	if bf != 0 {
		goto dc
	}
	bg = be
dd:
	bh = int32(uint32(bg) >> 8)
	if bh != 0 {
		goto de
	}
	dn = dm
df:
	if bh != 0 {
		goto dg
	}
	bi = bg
dh:
	bj = int32(uint32(bi) >> 4)
	if bj != 0 {
		goto di
	}
	do = 0
dj:
	if bj != 0 {
		goto dk
	}
	bk = bi
dl:
	bl = int32(uint32(bk) >> 2)
	if bl != 0 {
		goto dm
	}
	dp = 0
dn:
	if bl != 0 {
		goto do
	}
	dq = bk
dp:
	if F != 0 {
		goto dq
	}
	dr = dl | base.B2i32(be != dm) | dn | do | dp + base.B2i32(1 < uint32(dq))
dr:
	ds = (bd^-1)&32 + dg + dr
	dt = 1
	du = dh - dt
	if du != 0 {
		bc = bc + 4
		F = F - dt
		dg = ds
		dh = du
		di = bd
		goto c7
	}
	dv = ds
	goto c4
c8:
	bd = di
	goto c9
da:
	dl = dk
	goto db
dc:
	bg = bf
	goto dd
de:
	dn = 8
	goto df
dg:
	bi = bh
	goto dh
di:
	do = 4
	goto dj
dk:
	bk = bj
	goto dl
dm:
	dp = 2
	goto dn
do:
	dq = bl
	goto dp
dq:
	dr = dj
	goto dr
c5:
	dw = dv
	goto c6
ap:
	bu = 0
	goto s
aq:
	dz = dy
	goto ar
as:
	bo = bn
	goto at
au:
	dA = 8
	goto av
aw:
	bq = bp
	goto ax
ay:
	dB = 4
	goto az
aA:
	bs = br
	goto aB
aC:
	dC = 2
	goto aD
aE:
	dD = bt
	goto aF
aL:
	dE = h
	goto aM
aN:
	if h != 0 {
		goto ds
	}
	dF = base.B2i32(p != 0)
dt:
	I = dF
	goto j
ds:
	dF = -1
	goto dt
aO:
	G = -1
	goto aP
f:
	I = H
	goto j
aQ:
	dH = 1
	goto aR
u:
	H = dH
	goto f
aS:
	I = 0
	goto j
aU:
	dO = h
	goto aV
aG:
	dR = 16
	goto aI
aH:
	dS = 1
	goto aJ
J:
	w = K
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dV
	bz = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	fb = m.G0
	d = fb - 32
	m.G0 = d
	if dV != 0 {
		goto du
	}
	dW = 0
dv:
	Fn120(m, d+12)
	a = m.M
	bC = b + dW*20
	fi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(bC)+32)) = fi
	f3 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(bC)+24)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = f4
	m.G0 = d + 32
	goto L
du:
	bA = d + 12
	fc = *(*int32)(unsafe.Add(a, uint32(b)))
	bB = 0
	Fn15997(m, bA, 8801092, fc, bB)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fX = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fY
	fe = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15997(m, bA, 8809565, fe, bB)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fZ = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f0
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15997(m, bA, 8963685, fg, bB)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fh
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f2
	dW = 3
	goto dv
o:
	d9 = 0
	Q = d9
	R = L
	u = d9
	goto g
M:
	bD = e + 12
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	bE = 0
	Fn15997(m, bD, 8801092, fm, bE)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fn
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f6
	fo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15997(m, bD, 8809565, fo, bE)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fp
	f7 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f8
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15997(m, bD, 8963685, fq, bE)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	f9 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	dX = 3
	goto N
O:
	dY = 0
	Q = r
	R = dY
	u = dY
	goto g
P:
	dZ = i
	goto Q
R:
	if i != 0 {
		goto dw
	}
	d0 = base.B2i32(s != 0)
dx:
	P = d0
	goto h
dw:
	d0 = -1
	goto dx
S:
	N = -1
	goto T
e:
	P = O
	goto h
U:
	d2 = 1
	goto V
q:
	O = d2
	goto e
W:
	P = 0
	goto h
Y:
	ea = 8514527
	goto Z
aa:
	bJ = f + 12
	fL = *(*int32)(unsafe.Add(a, uint32(b)))
	bK = 0
	Fn15997(m, bJ, 8801092, fL, bK)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fM
	gd = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ge
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15997(m, bJ, 8809565, fN, bK)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fO
	gf = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = gg
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15997(m, bJ, 8963685, fP, bK)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fQ
	gh = *(*int64)(unsafe.Add(a, uint32(f)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gi
	eb = 3
	goto ab
}
func Fn20539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, F, g, b, k, l, w, n, G, h, o, x, H, I, J, K int32
	var i, y, L, p, q, N, O, P, Q, R, S, T, U, V, W, z int32
	var X, Y, Z, r, aa, ab, ac, ad, ae, s, af, ag, ah, t, ai, aj int32
	var ak, al, u, d, c, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, A, v, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, e int32
	var B, C, D, E, j, aW, aX, aY int64
	_, _, _, _, _ = ag, az, aB, aQ, aS
	f = 0
	F = m.G0
	g = F - 16
	m.G0 = g
	if l2 == f {
		e = l1
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l <= 0 {
		p = l
		goto d
	}
	w = l
	n = f
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1+12+n*24)))
	h = 0
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h+k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h+G))))
	if o == x {
		goto n
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[79]))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))))
	if J != K {
		i = w
		goto i
	}
o:
	h = h + 1
	goto m
c:
	m.G0 = g + 16
	return e
b:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if am != 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	v = c + A*24
	aW = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(v+28))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(v+20))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(v+12))) = aY
	aF = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(aF) <= uint32(l2) {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(aG) <= uint32(l2) {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l2) < uint32(aI) {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
e:
	e = c
	goto c
r:
	if b != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, _consts[80]))
	if V != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, _consts[81]))
	ak = m.T0[aj].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	u = ak
u:
	if u != 0 {
		d = u
		goto k
	}
	c = 0
	goto b
d:
	q = p*24 + 36
	N = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(N) <= uint32(l1) {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(O) <= uint32(l1) {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l1) < uint32(P) {
		goto f
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint32(q) <= uint32(Q) {
		c = l1
		goto b
	}
f:
	R = Fn19944(m, b, l1, base.I64_extend_i32_u(q))
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = R
	goto b
h:
	if l1 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = L
	goto d
w:
	p = i
	goto d
x:
	y = n + 1
	if y < i {
		w = i
		n = y
		goto l
	}
	goto w
i:
	goto x
n:
	if o != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	Fn19984(m, l0, 8574539, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = I
		goto i
	}
a:
	return 0
v:
	if 129 <= uint32(q) {
		goto f
	}
	c = l1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	c = d
	goto b
s:
	T = Fn19943(m, b, 36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	u = T
	goto u
t:
	W = *(*int32)(unsafe.Add(a, _consts[82]))
	z = m.T0[W].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	if uint32(Y) <= 35 {
		goto y
	}
z:
	B = *(*int64)(unsafe.Add(a, _consts[84]))
	if B <= 0 {
		goto g
	}
	C = base.I64_extend_i32_s(z)
	D = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if B-C <= D {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
g:
	Z = *(*int32)(unsafe.Add(a, _consts[81]))
	r = m.T0[Z].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r == 0 {
		c = f
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[87]))
	ac = m.T0[ab].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	s = ac + ae
	*(*int32)(unsafe.Add(a, _consts[85])) = s
	af = *(*int32)(unsafe.Add(a, _consts[88]))
	if uint32(af) < uint32(s) {
		goto B
	}
C:
	ag = 25704452
	ah = *(*int32)(unsafe.Add(a, _consts[89]))
	t = ah + 1
	*(*int32)(unsafe.Add(a, _consts[89])) = t
	ai = *(*int32)(unsafe.Add(a, _consts[90]))
	if uint32(ai) < uint32(t) {
		goto D
	}
E:
	d = r
	goto k
y:
	*(*int32)(unsafe.Add(a, _consts[83])) = 36
	goto z
A:
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
	E = *(*int64)(unsafe.Add(a, _consts[91]))
	if E == 0 {
		goto g
	}
	if D < E-C {
		goto g
	}
	c = f
	goto b
B:
	*(*int32)(unsafe.Add(a, _consts[88])) = s
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[90])) = t
	goto E
p:
	Fn20389(m, b, l2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ao) <= uint32(l2) {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ap) <= uint32(l2) {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if !(uint32(l2) < uint32(ar)) {
		as = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(l2))) = as
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = l2
		e = l1
		goto c
	}
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if at != 0 {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	if av != 0 {
		goto I
	}
J:
	aD = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aD].(func(*base.Module, int32))(m, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	e = l1
	goto c
G:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	e = l1
	goto c
H:
	Fn19923(m, b, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	e = l1
	goto c
I:
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25704416
	aA = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aA - ax
	aB = 25704452
	aC = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aC - 1
	goto J
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aK != 0 {
		goto K
	}
	aM = *(*int32)(unsafe.Add(a, _consts[80]))
	if aM != 0 {
		goto L
	}
M:
	aU = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aU].(func(*base.Module, int32))(m, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto e
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l2
	goto e
K:
	Fn19923(m, b, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
L:
	aN = *(*int32)(unsafe.Add(a, _consts[87]))
	aO = m.T0[aN].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = 25704416
	aR = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aR - aO
	aS = 25704452
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aT - 1
	goto M
}
func Fn20569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, ah, e, f, ai, b, r, N, s, aj, h, t, O, u, v, w int32
	var P, ak, al, Q, n, x, R, am, an, i, o, ao, S, d, y, ap int32
	var z, A, c, T, B, aq, j, C, U, D, E, F, V, ar, as, W int32
	var p, G, X, at, au, q, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, Y, aP, Z, H, I, aQ int32
	var aR, aS, aa, aT, ab, aU, aV, ac, aW, J, aX, K, ad, ae, aY, aZ int32
	var a0, af, ag, a1, L, k, l int32
	var a2 int64
	_, _ = aI, aK
	g = 0
	ah = m.G0
	e = ah - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if r == g {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = N - 1
	if N <= 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = s
	t = aj + s<<4
r:
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O == 0 {
		goto i
	}
	u = O
	v = r
s:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == P {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[79]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[79]))))
	if ak != al {
		goto i
	}
u:
	Q = 1
	u = u + Q
	v = v + Q
	goto s
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if o == 0 {
		k = e
		l = g
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < ao {
		goto v
	}
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if J == 0 {
		k = e
		l = g
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if aX <= 0 {
		k = e
		l = g
		goto c
	}
	K = 20
	ad = J
	ae = 0
x:
	aY = *(*int32)(unsafe.Add(a, uint32(K+ad)))
	aZ = Fn20571(m, l0, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	if aZ != 0 {
		L = e
		goto e
	}
	af = ae + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if af < a1 {
		K = K + 24
		ad = ag
		ae = af
		goto x
	}
	k = e
	l = g
c:
	m.G0 = k + 16
	return l
p:
	i = -1
	goto a
q:
	i = s
	goto a
y:
	i = -1
	goto a
i:
	if h != 0 {
		goto j
	}
	n = 0
z:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[93]))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+r))))
	if x == R {
		goto A
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[79]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[79]))))
	if am != an {
		goto j
	}
B:
	n = n + 1
	goto z
t:
	if w != 0 {
		goto u
	}
	i = h
	goto a
j:
	if 0 < h {
		h = h - 1
		t = t - 16
		goto r
	}
	goto y
A:
	if x != 0 {
		goto B
	}
	i = 0
	goto a
e:
	k = L
	l = 2
	goto c
v:
	S = o + 8
	d = S
	y = 0
C:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if ap != 0 {
		goto f
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	if z&4 != 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if A&1 != 0 {
		H = z
		I = A
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if c == 0 {
		H = z
		I = A
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = T - 1
	if T <= 0 {
		goto D
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = B
	C = aq + B<<4
E:
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U == 0 {
		goto k
	}
	D = U
	E = c
F:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if F == V {
		goto G
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[79]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[79]))))
	if ar != as {
		goto k
	}
H:
	W = 1
	D = D + W
	E = E + W
	goto F
f:
	aa = S + y*48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+14)))
	if aT&8 != 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if ab == 0 {
		goto l
	}
	aU = Fn20528(m, f+4, ab)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		L = e
		goto e
	}
l:
	ac = y + 1
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac < aW {
		d = d + 48
		y = ac
		goto C
	}
	goto w
g:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aR = I | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aR)
	aS = H | 256
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(aS)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aQ
	goto f
d:
	if q != i {
		goto I
	}
	if b == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ax) <= uint32(c) {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ay) <= uint32(c) {
		goto J
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(aA) {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
h:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+13)))
	Y = aO | 1024
	*(*uint16)(unsafe.Add(a, uint32(d)+13)) = uint16(Y)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	Z = aP | 2
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(Z)
	H = Y
	I = Z
	goto g
D:
	q = B
	goto d
K:
	q = -1
	goto d
k:
	if j != 0 {
		goto o
	}
	p = 0
L:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[93]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p+c))))
	if G == X {
		goto M
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[79]))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[79]))))
	if at != au {
		goto o
	}
N:
	p = p + 1
	goto L
G:
	if F != 0 {
		goto H
	}
	q = j
	goto d
o:
	if 0 < j {
		j = j - 1
		C = C - 16
		goto E
	}
	goto K
M:
	if G != 0 {
		goto N
	}
	q = 0
	goto d
I:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int64)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	Fn19984(m, av, 8567665, e)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		L = e
		goto e
	}
b:
	return 0
m:
	aE = *(*int32)(unsafe.Add(a, _consts[80]))
	if aE != 0 {
		goto O
	}
P:
	aM = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aM].(func(*base.Module, int32))(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto h
n:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if aC == 0 {
		goto m
	}
	Fn19923(m, b, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	goto h
J:
	az = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto h
O:
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = 25704416
	aJ = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aJ - aG
	aK = 25704452
	aL = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aL - 1
	goto P
}
func Fn20641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aX, aY, j, p, T, U, V, q, W, X, r, Y, aZ, a0, Z int32
	var aa, ab, ac, ad, ae, af, k, a1, a2, s, t, u, ag, a3, a4, ah int32
	var ai, v, a5, a6, aj, f, w, d, ak, x, al, am, a7, a8, an, y int32
	var ao, ap, z, A, B, C, aq, a9, ba, ar, as, b, c, at, D, E int32
	var l, F, au, av, G, aw, ax, ay, H, az, bb, bc, aA, aB, aC, aD int32
	var aE, aF, aG, n, bd, be, I, J, K, aH, bf, bg, aI, aJ, L, aK int32
	var g, o, aL, aM, N, aN, h, bh, bi, bj, aO, bk, O, P, Q, aP int32
	var bl, bm, aQ, bn, aR, aS, aT, bo, e, aU, R, S, aV int32
	var aW int64
	i = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int64)(unsafe.Add(a, uint32(aX)+32))
	if aW&16384 == 0 {
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if aY != 0 {
		goto c
	}
	if l2 == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aj == 0 {
		goto o
	}
	f = aj
	w = i
	d = 1
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak <= 0 {
		b = w
		c = d
		goto a
	}
	x = f + 36
	al = ak
q:
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2+am<<2)))
	if 0 <= a7 {
		goto i
	}
	if l3 != 0 {
		goto r
	}
s:
	an = al - 1
	if an != 0 {
		x = x + 8
		al = an
		goto q
	}
	b = w
	c = d
a:
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if at != 0 {
		f = at
		w = b
		d = c
		goto p
	}
	D = b
	E = c
t:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if au != 0 {
		goto u
	}
	H = i
v:
	az = *(*int32)(unsafe.Add(a, uint32(l)+68))
	if az != 0 {
		goto w
	}
	aB = l + 60
	aC = l - -64
x:
	aD = 25704900
	aE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aE == 0 {
		L = aD
		goto d
	}
	aF = aC
	aG = aE
y:
	n = *(*int32)(unsafe.Add(a, uint32(aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if H != bd {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	I = be
	J = F
z:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if K == aH {
		goto A
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[79]))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[79]))))
	if bf != bg {
		goto j
	}
B:
	aI = 1
	I = I + aI
	J = J + aI
	goto z
k:
	return aV
c:
	aV = 0
	goto k
e:
	if R != 0 {
		aV = S
		goto k
	}
	goto c
n:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if T == 0 {
		goto C
	}
	U = T
	V = 0
	q = p + 1
D:
	W = (V + U&223) * -1640531535
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if X != 0 {
		U = X
		V = W
		q = q + 1
		goto D
	}
	r = W
E:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if Y != 0 {
		goto F
	}
	aa = j + 60
	ab = j - -64
G:
	ac = 25704900
	ad = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ad == 0 {
		v = ac
		goto f
	}
	ae = ab
	af = ad
H:
	k = *(*int32)(unsafe.Add(a, uint32(ae)))
	a1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if r != a1 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = a2
	t = p
I:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u == ag {
		goto J
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[79]))))
	if a3 != a4 {
		goto l
	}
K:
	ah = 1
	s = s + ah
	t = t + ah
	goto I
C:
	r = 0
	goto E
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+56))
	a0 = base.I32_rem_u_s(r, aZ)
	Z = Y + a0<<3
	aa = Z
	ab = Z + 4
	goto G
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a5 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	R = base.B2i32(a6 != 0)
	S = 1
	goto e
M:
	v = ac
	goto f
l:
	ai = af - 1
	if ai != 0 {
		ae = k
		af = ai
		goto H
	}
	goto M
J:
	if u != 0 {
		goto K
	}
	v = k
	goto f
L:
	return 1
o:
	D = i
	E = 1
	goto t
N:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao == 0 {
		goto O
	}
	z = 1
	if y == 0 {
		b = z
		c = d
		goto a
	}
	A = y
	B = ao
P:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if C == aq {
		goto Q
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[79]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[79]))))
	if a9 != ba {
		b = z
		c = d
		goto a
	}
R:
	ar = 1
	A = A + ar
	B = B + ar
	goto P
i:
	goto N
r:
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if am == a8 {
		goto i
	}
	goto s
m:
	b = as
	c = 2
	goto a
O:
	ap = 1
	if y == 0 {
		as = ap
		goto m
	}
	b = ap
	c = d
	goto a
Q:
	if C != 0 {
		goto R
	}
	as = z
	goto m
u:
	av = au
	G = F + 1
	aw = i
S:
	ax = (aw + av&223) * -1640531535
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ay != 0 {
		av = ay
		G = G + 1
		aw = ax
		goto S
	}
	H = ax
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(l)+56))
	bc = base.I32_rem_u_s(H, bb)
	aA = az + bc<<3
	aB = aA
	aC = aA + 4
	goto x
d:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aK == 0 {
		R = D
		S = E
		goto e
	}
	g = aK
	o = D
T:
	aL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aL <= 0 {
		e = o
		goto b
	}
	aM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if aM <= 0 {
		e = o
		goto b
	}
	N = 0
U:
	aN = *(*int32)(unsafe.Add(a, uint32(g+N<<3)+40))
	h = 0
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l2+h<<2)))
	if bh < 0 {
		goto W
	}
X:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = bj + h*12
	if aN != 0 {
		goto Y
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+10)))
	if bn&1 != 0 {
		goto g
	}
h:
	aR = h + 1
	if aR != aM {
		h = aR
		goto V
	}
	aS = N + 1
	if aS != aL {
		N = aS
		goto U
	}
	e = o
b:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aU != 0 {
		g = aU
		o = e
		goto T
	}
	R = e
	S = E
	goto e
Z:
	L = aD
	goto d
j:
	aJ = aG - 1
	if aJ != 0 {
		aF = n
		aG = aJ
		goto y
	}
	goto Z
A:
	if K != 0 {
		goto B
	}
	L = n
	goto d
aa:
	aT = 1
	if aW&34359738368 != 0 {
		e = aT
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+26)))
	if bo == 0 {
		e = aT
		goto b
	}
	return 2
g:
	goto aa
W:
	if l3 == 0 {
		goto h
	}
	bi = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if h != bi {
		goto h
	}
	goto X
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = bk
	P = aN
ab:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if Q == aP {
		goto ac
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[79]))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[79]))))
	if bl != bm {
		goto h
	}
ad:
	aQ = 1
	O = O + aQ
	P = P + aQ
	goto ab
ac:
	if Q != 0 {
		goto ad
	}
	goto g
	goto g
}
func Fn20895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, aC, aD, h, E, aE, aF, V, o, aG, aH, aI, aJ, b, x, aK int32
	var aL, W, aM, aN, aO, aP, p, q, X, aQ, Y, Z, aR, aS, aT, aU int32
	var i, aa, F, ab, ac, ad, aV, ae, G, af, ag, H, ah, f, r, j int32
	var s, aW, aX, ai, t, aY, aZ, a0, a1, a2, a3, I, a4, a5, a6, y int32
	var aj, J, ak, a7, al, K, am, u, z, a8, a9, ba, bb, an, bc, v int32
	var g, ao, L, ap, bd, aq, N, ar, O, A, B, be int32
	var as, bf, bg, c, at, bh, bi, C, bj, d, bk, au, P, Q, k, l int64
	var av, R, e, n, aw, ax, D, ay, az, S, aA, aB int64
	var T, U float64
	_, _, _, _ = aJ, a1, a8, ba
	w = 0
	as = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if E&36 != 0 {
		goto o
	}
	if E&8 != 0 {
		goto p
	}
	if E&18 == 0 {
		c = as
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aE == 0 {
		c = as
		goto a
	}
	aF = m.G0
	V = 16
	o = aF - V
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	aJ = Fn20109(m, aG, o+8, aH, aI)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + V
	c = bg
a:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = int64(1) << (uint(base.I64_extend_i32_u(aD&63)) % 64) & 281474976776193
	if at != 0 {
		goto q
	}
	if b == 0 {
		goto b
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	Z = 514
	if Y&Z != Z {
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aR != 1 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = aS
r:
	if i == 0 {
		goto b
	}
	if 0 <= c {
		f = i
		r = w
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aa == 0 {
		f = i
		r = w
		goto g
	}
	F = i
	ab = aa
	ac = w
s:
	if uint32(ab&255) < 192 {
		goto t
	}
	ae = F
u:
	G = ae + 1
	af = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if af < -64 {
		ae = G
		goto u
	}
	ag = G
	H = af
v:
	ah = ac + 1
	if H&255 != 0 {
		F = ag
		ab = H
		ac = ah
		goto s
	}
	f = i
	r = ah
g:
	if l1 == 3 {
		goto w
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+20))
	bj = int64(*(*int32)(unsafe.Add(a, uint32(a5)+120)))
	d = bj
d:
	if c == 0 {
		goto x
	}
	if c < 0 {
		goto y
	}
	k = c - 1
	l = d
h:
	if 0 <= l {
		e = k
		n = l
		goto k
	}
	av = 0
	if l < av-k {
		goto z
	}
	R = av - l
A:
	e = k - R
	n = R
k:
	if at == 0 {
		goto B
	}
	D = base.I64_extend_i32_s(r)
	ay = D - e
	if n < ay {
		goto C
	}
	az = ay
D:
	a8 = base.B2i32(e < D)
	if e < D {
		goto E
	}
	S = 0
F:
	if 2147483648 <= uint64(S) {
		goto G
	}
	if e < D {
		goto H
	}
	an = 0
I:
	Fn20062(m, l0, f+an, base.I32_wrap_i64(S), 0, -1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
b:
	return
o:
	bf = *(*int64)(unsafe.Add(a, uint32(h)))
	c = bf
	goto a
p:
	T = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(T, float64(-9.223372036854775e+18)) != 0 {
		goto J
	}
	if base.F64_gt(T, float64(9.223372036854775e+18)) != 0 {
		goto K
	}
	c = base.I64_trunc_sat_f64_s(T)
	goto a
J:
	c = int64(-9223372036854775807 - 1)
	goto a
K:
	c = 9223372036854775807
	goto a
e:
	if v&255 == 0 {
		B = g
		goto i
	}
	if n == 0 {
		B = g
		goto i
	}
	ao = v
	aA = n
	L = g
L:
	if uint32(ao&255) < 192 {
		goto M
	}
	aq = L
N:
	N = aq + 1
	ar = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if ar < -64 {
		aq = N
		goto N
	}
	O = ar
	A = N
O:
	if O&255 == 0 {
		B = A
		goto i
	}
	aB = aA - 1
	if aB != 0 {
		ao = O
		aA = aB
		L = A
		goto L
	}
	B = A
i:
	Fn20071(m, l0, g, base.I64_extend_i32_s(B-g), -1, 1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	return
q:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if x&2 == 0 {
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aK != 1 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = b
	q = aL
f:
	X = Fn20050(m, p)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if X != 0 {
		f = X
		r = q
		goto g
	}
	goto b
l:
	if x&16 != 0 {
		goto P
	}
	if x&1 != 0 {
		p = b
		q = w
		goto f
	}
	aN = Fn20054(m, b, 1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = aP
	q = aN
	goto f
P:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x&1024 == 0 {
		p = b
		q = W
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	p = b
	q = aM + W
	goto f
c:
	return
j:
	if Y&1 != 0 {
		goto b
	}
	aT = Fn19937(m, b, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	i = aT
	goto r
t:
	ad = F + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ag = ad
	H = aV
	goto v
w:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+16)))
	if s&36 != 0 {
		goto Q
	}
	if s&8 != 0 {
		goto R
	}
	if s&18 == 0 {
		I = s
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aW == 0 {
		I = s
		goto m
	}
	aX = m.G0
	ai = 16
	t = aX - ai
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+18)))
	a1 = Fn20109(m, aY, t+8, aZ, a0)
	a = m.M
	bi = *(*int64)(unsafe.Add(a, uint32(t)+8))
	m.G0 = t + ai
	C = bi
n:
	if C != 0 {
		d = C
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(a2)+16)))
	I = a3
m:
	if int64(1)<<(uint(base.I64_extend_i32_u(I))%64)&-6148914691236517206 != 0 {
		goto b
	}
	d = 0
	goto d
Q:
	bh = *(*int64)(unsafe.Add(a, uint32(j)))
	C = bh
	goto n
R:
	U = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(U, float64(-9.223372036854775e+18)) != 0 {
		goto S
	}
	if base.F64_gt(U, float64(9.223372036854775e+18)) != 0 {
		goto T
	}
	C = base.I64_trunc_sat_f64_s(U)
	goto n
S:
	d = int64(-9223372036854775807 - 1)
	goto d
T:
	d = 9223372036854775807
	goto d
x:
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bk = int64(*(*uint16)(unsafe.Add(a, uint32(a6)+16)))
	if int64(1)<<(uint(bk)%64)&-6148914691236517206 != 0 {
		goto b
	}
	au = 0
	k = au
	l = d - base.I64_extend_i32_u(base.B2i32(au < d))
	goto h
y:
	P = c + base.I64_extend_i32_s(r)
	if 0 <= P {
		goto U
	}
	Q = 0
	if d < Q {
		goto V
	}
	k = Q
	l = d + P
	goto h
U:
	k = P
	l = d
	goto h
V:
	e = Q
	n = 0
	goto k
z:
	R = k
	goto A
B:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		v = y
		g = f
		goto e
	}
	if e == 0 {
		v = y
		g = f
		goto e
	}
	aj = y
	aw = e
	J = f
W:
	if uint32(aj&255) < 192 {
		goto X
	}
	al = J
Y:
	K = al + 1
	am = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if am < -64 {
		al = K
		goto Y
	}
	u = am
	z = K
Z:
	if u&255 == 0 {
		v = u
		g = z
		goto e
	}
	ax = aw - 1
	if ax != 0 {
		aj = u
		aw = ax
		J = z
		goto W
	}
	v = u
	g = z
	goto e
X:
	ak = J + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	u = a7
	z = ak
	goto Z
C:
	az = n
	goto D
E:
	S = az
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = Fn19988(m, a9, 8766842, -1, 1, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto c
	}
	return
H:
	an = base.I32_wrap_i64(e)
	goto I
M:
	ap = L + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	O = bd
	A = ap
	goto O
}
func Fn20940(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, mk, o, ar, gk, gl, ml, mm, mn, mo, v, as, gm, gn, mp, mq int32
	var mr, ms, a5, C, ci, mt, mu, gp, at, mv, mw, mx, my, cj, ck, h int32
	var b, au, mz, gq, cl, mA, gr, mB, mC, cm, mD, mE, mF, gs, a6, gt int32
	var mG, gu, mH, mI, mJ, mK, mL, gv, mM, gw, mN, gx, gy, mO, mP, mQ int32
	var cn, co, mR, cp, gz, cq, mS, gA, gB, cr, mT, cs, a7, gC, mU, mV int32
	var gD, mW, mX, ct, gE, mY, mZ, m0, gF, gG, gH, a8, cu, m1, m2, m3 int32
	var cv, cw, m4, m5, gI, gJ, m6, m7, gK, cx, gL, m8, cy, cz, m9, na int32
	var cA, nb, nc, a9, ba, av, gM, gN, gO, nd, gP, cB, aw, cC, cD, gQ int32
	var cE, cF, gR, cG, gS, ax, gT, gU, gV, ne, cH, cI, ay, nf, cJ, ng int32
	var nh, gW, gX, ni, nj, nk, nl, bb, bc, gY, gZ, cK, i, c, az, nm int32
	var g0, cL, nn, g1, no, np, cM, nq, nr, ns, g2, bd, g3, nt, g4, nu int32
	var nv, nw, nx, ny, g5, nz, g6, nA, g7, g8, nB, nC, nD, cN, cO, nE int32
	var cP, g9, cQ, nF, ha, hb, cR, nG, cS, be, hc, nH, nI, hd, nJ, nK int32
	var cT, he, nL, nM, nN, hf, hg, hh, bf, cU, nO, nP, nQ, cV, cW, nR int32
	var nS, hi, hj, nT, nU, hk, cX, hl, nV, cY, cZ, nW, nX, c0, nY, nZ int32
	var bg, bh, aA, hm, hn, ho, n0, hp, c1, aB, c2, c3, hq, c4, c5, hr int32
	var c6, hs, aC, ht, hu, hv, n1, c7, c8, aD, n2, c9, n3, n4, da, hw int32
	var db, bi, j, d, aE, n5, hx, dc, n6, hy, n7, n8, dd, n9, oa, ob int32
	var hz, bj, hA, oc, hB, od, oe, of, og, oh, hC, oi, hD, oj, hE, hF int32
	var ok, ol, om, de, df, on, dg, hG, dh, oo, hH, hI, di, op, dj, bk int32
	var hJ, oq, or, hK, os, ot, dk, hL, ou, ov, ow, hM, hN, hO, bl, dl int32
	var ox, oy, oz, dm, dn, oA, oB, hP, hQ, oC, oD, hR, do, hS, oE, dp int32
	var dq, oF, oG, dr, oH, oI, bm, bn, aF, hT, hU, hV, oJ, hW, ds, aG int32
	var dt, du, hX, dv, dw, hY, dx, hZ, aH, h0, h1, h2, oK, dy, dz, aI int32
	var oL, dA, oM, oN, dB, h3, bo, dC, Y, h4, dD, dE, k, e, aJ, oO int32
	var h5, dF, oP, h6, oQ, oR, dG, oS, oT, oU, h7, bp, h8, oV, h9, oW int32
	var oX, oY, oZ, o0, ia, o1, ib, o2, ic, id, o3, o4, o5, dH, dI, o6 int32
	var dJ, ie, dK, o7, ig, ih, dL, o8, dM, bq, ii, o9, pa, ij, pb, pc int32
	var dN, ik, pd, pe, pf, il, im, in, br, dO, pg, ph, pi, dP, dQ, pj int32
	var pk, io, ip, pl, pm, iq, dR, ir, pn, dS, dT, po, pp, dU, pq, pr int32
	var bs, bt, aK, is, it, iu, ps, iv, dV, aL, dW, dX, iw, dY, dZ, ix int32
	var d0, iy, aM, iz, iA, iB, pt, d1, d2, aN, pu, d3, pv, pw, d4, d5 int32
	var bu, d6, l, f, aO, px, iC, d7, py, iD, pz, pA, d8, pB, pC, pD int32
	var iE, bv, iF, pE, iG, pF, pG, pH, pI, pJ, iH, pK, iI, pL, iJ, iK int32
	var pM, pN, pO, d9, ea, pP, eb, iL, ec, pQ, iM, iN, ed, pR, ee, bw int32
	var iO, pS, pT, iP, pU, pV, ef, iQ, pW, pX, pY, iR, iS, iT, bx, eg int32
	var pZ, p0, p1, eh, ei, p2, p3, iU, iV, p4, p5, iW, ej, iX, p6, ek int32
	var el, p7, p8, em, p9, qa, by, bz, aP, iY, iZ, i0, qb, i1, en, aQ int32
	var eo, ep, i2, eq, er, i3, es, i4, aR, i5, i6, i7, qc, et, eu, aS int32
	var qd, ev, qe, qf, ew, i8, bA, ex, i9, ja, bB, qg, qh, qi, qj, jb int32
	var qk, aT, bC, n, g, aU, ql, jc, ey, qm, jd, qn, qo, ez, qp, qq int32
	var qr, je, bD, jf, qs, jg, qt, qu, qv, qw, qx, jh, qy, ji, qz, jj int32
	var jk, qA, qB, qC, eA, eB, qD, eC, jl, eD, qE, jm, jn, eE, qF, eF int32
	var bE, jo, qG, qH, jp, qI, qJ, eG, jq, qK, qL, qM, jr, js, jt, bF int32
	var eH, qN, qO, qP, eI, eJ, qQ, qR, ju, jv, qS, qT, jw, eK, jx, qU int32
	var eL, eM, qV, qW, eN, qX, qY, bG, bH, aV, jy, jz, jA, qZ, jB, eO int32
	var aW, eP, eQ, jC, eR, eS, jD, eT, jE, aX, jF, jG, jH, q0, eU, eV int32
	var aY, q1, eW, q2, q3, q4, q5, q6, jI, jJ, q7, q8, q9 int32
	var jK, ra, rb, D, bI, aZ, jL, jM, eX, jN, bJ, jO, jP, eY, bK, jQ int64
	var eZ, jR, e0, e1, jS, jT, jU, E, Z, e2, jV, jW, jX, e3, e4, bL int64
	var e5, jY, jZ, w, rc, rd, re, rf, j0, j1, j2, bM, j3, e6, j4, j5 int64
	var F, j6, j7, bN, e7, e8, j8, e9, aa, fa, G, j9, ka, ab, p, bO int64
	var a0, kb, kc, fb, kd, bP, ke, kf, fc, bQ, kg, fd, kh, fe, ff, ki int64
	var kj, kk, H, ac, fg, kl, km, kn, fh, fi, bR, fj, ko, kp, x, rg int64
	var rh, ri, rj, kq, kr, ks, bS, kt, fk, ku, kv, I, kw, kx, bT, fl int64
	var fm, ky, fn, ad, fo, J, kz, kA, ae, q, bU, a1, kB, kC, fp, kD int64
	var bV, kE, kF, fq, bW, kG, fr, kH, fs, ft, kI, kJ, kK, K, af, fu int64
	var kL, kM, kN, fv, fw, bX, fx, kO, kP, y, rk, rl, rm, rn, kQ, kR int64
	var kS, bY, kT, fy, kU, kV, L, kW, kX, bZ, fz, fA, kY, fB, ag, fC int64
	var N, kZ, k0, ah, r, b0, a2, k1, k2, fD, k3, b1, k4, k5, fE, b2 int64
	var k6, fF, k7, fG, fH, k8, k9, la, O, ai, fI, lb, lc, ld, fJ, fK int64
	var b3, fL, le, lf, z, ro, rp, rq, rr, lg, lh, li, b4, lj, fM, lk int64
	var ll, P, lm, ln, b5, fN, fO, lo, fP, aj, fQ, Q, lp, lq, ak, s int64
	var b6, a3, lr, ls, fR, lt, b7, lu, lv, fS, b8, lw, fT, lx, fU, fV int64
	var ly, lz, lA, R, al, fW, lB, lC, lD, fX, fY, b9, fZ, lE, lF, A int64
	var rs, rt, ru, rv, lG, lH, lI, ca, lJ, f0, lK, lL, S, lM, lN, cb int64
	var f1, f2, lO, f3, am, f4, T, lP, lQ, an, t, cc, a4, lR, lS, f5 int64
	var lT, cd, lU, lV, f6, ce, lW, f7, lX, f8, f9, lY, lZ, l3, U, ao int64
	var ga, l4, l5, l6, gb, gc, cf, gd, l7, l8, B, rw, rx, ry, rz, l9 int64
	var ma, mb, cg, mc, ge, md, me, V, mf, mg, ch, gf, gg, mh, gh, ap int64
	var gi, W, mi, mj, aq, u int64
	var gj float64
	_ = my
	X = 0
	jK = 0
	mk = m.G0
	o = mk - 48
	m.G0 = o
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == X {
		v = X
		goto N
	}
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(ar)+16)))
	gl = 514
	if gk&gl != gl {
		goto ad
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+18)))
	if ml != 1 {
		goto ad
	}
	mm = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	v = mm
N:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if as == 0 {
		a5 = X
		goto O
	}
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(as)+16)))
	gn = 514
	if gm&gn != gn {
		goto ae
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(as)+18)))
	if mp != 1 {
		goto ae
	}
	mq = *(*int32)(unsafe.Add(a, uint32(as)+8))
	a5 = mq
O:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(C)+16)))
	if ci&36 != 0 {
		goto bE
	}
	if ci&8 != 0 {
		goto bF
	}
	if ci&18 == 0 {
		D = jK
		goto n
	}
	mt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mt == 0 {
		D = jK
		goto n
	}
	mu = m.G0
	gp = 16
	at = mu - gp
	m.G0 = at
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = 0
	mv = *(*int32)(unsafe.Add(a, uint32(C)+8))
	mw = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(C)+18)))
	my = Fn20109(m, mv, at+8, mw, mx)
	a = m.M
	rb = *(*int64)(unsafe.Add(a, uint32(at)+8))
	m.G0 = at + gp
	D = rb
n:
	if v == 0 {
		goto u
	}
	cj = base.I32_wrap_i64(D)
	ck = X
bG:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 0
	h = ck + v
	b = o + 44
	bI = 0
	aZ = 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[94]))))
	switch mz {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2, 27:
		F = aZ
		goto o
	case 3:
		goto af
	case 4, 5:
		goto bJ
	case 6:
		goto bK
	case 7:
		goto bL
	case 8:
		goto bM
	case 9:
		goto bN
	case 10:
		goto bO
	case 11:
		goto bP
	case 12:
		goto bQ
	case 13:
		goto bR
	case 14:
		goto bS
	case 15:
		goto bT
	case 16:
		goto bU
	case 17:
		goto bV
	case 18:
		goto bW
	case 19:
		goto bX
	case 20:
		goto bY
	case 21:
		goto bZ
	case 22:
		goto b0
	case 23:
		goto b1
	case 24:
		goto b2
	case 25:
		goto b3
	case 26:
		goto b4
	default:
	case 29:
		goto b5
	case 30:
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
g:
	ab = 1
v:
	p = ab
a:
	gW = ck + base.I32_wrap_i64(p)
	gX = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if gX == 22 {
		goto b7
	}
	if gX != 186 {
		ck = gW
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = 123056
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 8646157
	Fn19918(m, 11, 9006668, o+32)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	nj = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(nj)+16)))
	if nk&1 == 0 {
		goto u
	}
	Fn20062(m, l0, 8923353, -1, 1, 0)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto m
	}
u:
	m.G0 = o + 48
	return
ad:
	if gk&1 != 0 {
		v = 0
		goto N
	}
	mn = Fn19937(m, ar, 1)
	a = m.M
	mo = m.ExcPending
	if mo == 0 {
		v = mn
		goto N
	}
m:
	return
ae:
	if gm&1 != 0 {
		a5 = X
		goto O
	}
	mr = Fn19937(m, as, 1)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto m
	}
	a5 = mr
	goto O
bE:
	ra = *(*int64)(unsafe.Add(a, uint32(C)))
	D = ra
	goto n
bF:
	gj = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(gj, float64(-9.223372036854775e+18)) != 0 {
		goto b8
	}
	if base.F64_gt(gj, float64(9.223372036854775e+18)) != 0 {
		goto b9
	}
	D = base.I64_trunc_sat_f64_s(gj)
	goto n
b8:
	D = int64(-9223372036854775807 - 1)
	goto n
b9:
	D = 9223372036854775807
	goto n
b7:
	bb = gW
	bc = X
ag:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = gY
	gZ = bb + v
	cK = gY
ca:
	i = cK + gZ
	c = o + 44
	bO = 0
	a0 = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[94]))))
	switch nm {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2, 27:
		I = a0
		goto p
	case 3:
		goto ah
	case 4, 5:
		goto cd
	case 6:
		goto ce
	case 7:
		goto cf
	case 8:
		goto cg
	case 9:
		goto ch
	case 10:
		goto ci
	case 11:
		goto cj
	case 12:
		goto ck
	case 13:
		goto cl
	case 14:
		goto cm
	case 15:
		goto cn
	case 16:
		goto co
	case 17:
		goto cp
	case 18:
		goto cq
	case 19:
		goto cr
	case 20:
		goto cs
	case 21:
		goto ct
	case 22:
		goto cu
	case 23:
		goto cv
	case 24:
		goto cw
	case 25:
		goto cx
	case 26:
		goto cy
	default:
	case 29:
		goto cz
	case 30:
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
h:
	ae = 1
w:
	q = ae
b:
	da = cK + base.I32_wrap_i64(q)
	hw = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if hw&-2 == 184 {
		cK = da
		goto ca
	}
	if hw != 22 {
		dC = da
		goto ai
	}
	db = da
	bi = 1
cB:
	j = db + gZ
	d = o + 44
	bU = 0
	a1 = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[94]))))
	switch n5 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2, 27:
		L = a1
		goto q
	case 3:
		goto aj
	case 4, 5:
		goto cE
	case 6:
		goto cF
	case 7:
		goto cG
	case 8:
		goto cH
	case 9:
		goto cI
	case 10:
		goto cJ
	case 11:
		goto cK
	case 12:
		goto cL
	case 13:
		goto cM
	case 14:
		goto cN
	case 15:
		goto cO
	case 16:
		goto cP
	case 17:
		goto cQ
	case 18:
		goto cR
	case 19:
		goto cS
	case 20:
		goto cT
	case 21:
		goto cU
	case 22:
		goto cV
	case 23:
		goto cW
	case 24:
		goto cX
	case 25:
		goto cY
	case 26:
		goto cZ
	default:
	case 29:
		goto c0
	case 30:
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
i:
	ah = 1
x:
	r = ah
c:
	dB = db + base.I32_wrap_i64(r)
	h3 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	switch h3 - 22 {
	case 0:
		goto c2
	case 1:
		goto c3
	default:
	}
	if h3 != 186 {
		bo = bi
		goto P
	}
	dC = dB
ai:
	Y = dC + bb
c4:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = h4
	dD = Y + v
	dE = h4
c5:
	k = dE + dD
	e = o + 44
	b0 = 0
	a2 = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[94]))))
	switch oO {
	case 0:
		goto c6
	case 1:
		goto c7
	case 2, 27:
		P = a2
		goto r
	case 3:
		goto ak
	case 4, 5:
		goto c8
	case 6:
		goto c9
	case 7:
		goto da
	case 8:
		goto db
	case 9:
		goto dc
	case 10:
		goto dd
	case 11:
		goto de
	case 12:
		goto df
	case 13:
		goto dg
	case 14:
		goto dh
	case 15:
		goto di
	case 16:
		goto dj
	case 17:
		goto dk
	case 18:
		goto dl
	case 19:
		goto dm
	case 20:
		goto dn
	case 21:
		goto do
	case 22:
		goto dp
	case 23:
		goto dq
	case 24:
		goto dr
	case 25:
		goto ds
	case 26:
		goto dt
	default:
	case 29:
		goto du
	case 30:
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
j:
	ak = 1
y:
	s = ak
d:
	d4 = dE + base.I32_wrap_i64(s)
	d5 = *(*int32)(unsafe.Add(a, uint32(o)+44))
	if d5&-2 == 184 {
		dE = d4
		goto c5
	}
	if d5 == 22 {
		goto dw
	}
	ja = d4
	bB = d5
dx:
	switch bB - 23 {
	case 0, 2:
		goto dy
	case 1:
		goto al
	default:
	}
	if bB != 186 {
		goto al
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = 123234
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8646157
	Fn19918(m, 11, 9006668, o+16)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 11
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(qh)+16)))
	if qi&1 == 0 {
		goto u
	}
	Fn20062(m, l0, 8923353, -1, 1, 0)
	a = m.M
	qj = m.ExcPending
	if qj != 0 {
		goto m
	}
	goto u
z:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(ay&255)+uint32(_consts[95]))))
	if nf&70 == 0 {
		ab = G
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cJ = base.I32_wrap_i64(G) + h + 1
	j9 = G
dA:
	ka = j9 + 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ng)+uint32(_consts[95]))))
	if nh&70 != 0 {
		cJ = cJ + 1
		j9 = ka
		goto dA
	}
	ab = ka
	goto v
Q:
	a9 = 0
	bN = bI
	ba = gy
	av = gx
dB:
	if uint32((ba-58)&255) <= 245 {
		goto dC
	}
	gO = av
dD:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(a9+(h+1)))))
	a9 = a9 + 1
	bN = bN + 1
	ba = nd
	av = gO
	goto dB
o:
	cA = h + base.I32_wrap_i64(F)
	j6 = F - 1
dE:
	j7 = j6 + 1
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb)+uint32(_consts[95]))))
	if nc&70 != 0 {
		cA = cA + 1
		j6 = j7
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = j7
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto g
b5:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = 0
	goto a
b6:
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m9 != 187 {
		F = aZ
		goto o
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if na != 191 {
		F = aZ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	p = 3
	goto a
bH:
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m7 != 39 {
		F = aZ
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	gK = h + 1
	j2 = 1
dF:
	bM = j2 + 1
	cx = gK + 1
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+uint32(_consts[95]))))
	if m8&8 != 0 {
		gK = cx
		j2 = bM
		goto dF
	}
	if gL == 39 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	cy = cx
	e6 = bM
dI:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if cz == 0 {
		goto an
	}
	if cz == 39 {
		goto an
	}
	cy = cy + 1
	e6 = e6 + 1
	goto dI
bI:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[94]))))
	if 2 < uint32(mX) {
		F = aZ
		goto o
	}
	ct = h + 2
	jZ = 1
dJ:
	w = jZ + 1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[94]))))
	if uint32(mY) < 3 {
		ct = ct + 1
		jZ = w
		goto dJ
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[95]))))
	if mZ&70 != 0 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(w)-1))))
	rc = int64(*(*uint8)(unsafe.Add(a, uint32(m0)+uint32(_consts[79]))))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	rd = int64(*(*uint8)(unsafe.Add(a, uint32(gF)+uint32(_consts[79]))))
	re = base.I64_rem_s(w^(rc*3^rd<<2), int64(127))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(re))+uint32(_consts[96]))))
	if gG != 0 {
		goto dL
	}
ao:
	p = w
	goto a
bJ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gA == 0 {
		goto dM
	}
	gB = gA
	E = 1
	Z = bI
dN:
	cr = gB & 255
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[95]))))
	if mT&70 != 0 {
		goto dO
	}
	if cr != 40 {
		goto ap
	}
	if Z <= 0 {
		goto ap
	}
	cs = h + base.I32_wrap_i64(E) + 1
	e2 = E + 1
dP:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if a7 == 0 {
		goto dQ
	}
	jV = e2 + 1
	if a7 != 41 {
		goto dR
	}
dS:
	if a7 == 41 {
		ab = jV
		goto v
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = e2
	goto a
bK:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	cq = h + 1
	jT = bI
dT:
	jU = jT + 1
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if 246 <= uint32((mS-58)&255) {
		cq = cq + 1
		jT = jU
		goto dT
	}
	ab = jU
	goto v
dU:
	cp = h + 1
	e1 = 1
dV:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if gz == 0 {
		goto dW
	}
	jS = e1 + 1
	if gz != 93 {
		cp = cp + 1
		e1 = jS
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = jS
	goto a
af:
	gx = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = gx
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if gy != 48 {
		goto Q
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mO|32 != 120 {
		goto Q
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(mP)+uint32(_consts[95]))))
	if mQ&8 == 0 {
		goto Q
	}
	cn = h + 3
	e0 = 3
dX:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[95]))))
	if mR&8 == 0 {
		goto dY
	}
dZ:
	cn = cn + 1
	e0 = e0 + 1
	goto dX
b4:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if 245 < uint32((mN-58)&255) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto g
d0:
	if au == 39 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = bK
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = jR
	goto a
d2:
	eY = 1
	gv = gq
d3:
	if au == gv&255 {
		goto d4
	}
	jQ = eY
d5:
	eZ = jQ + 1
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(eZ)))))
	if gw != 0 {
		eY = eZ
		gv = gw
		goto d3
	}
	jR = eZ
	goto aq
b3:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto g
b2:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto g
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto g
bO:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mL != 124 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	p = 2
	goto a
bT:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mK != 61 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	p = 2
	goto a
bR:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mJ - 61 {
	case 0:
		goto d8
	case 1:
		goto d9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto g
bQ:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mI - 60 {
	case 0:
		goto ea
	case 1:
		goto eb
	case 2:
		goto ec
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto g
bS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mH == 61 {
		goto ed
	}
	jP = 1
ee:
	p = jP
	goto a
b0:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto g
bU:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if mF != 42 {
		goto am
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if gs == 0 {
		goto am
	}
	a6 = h + 3
	bJ = 3
	gt = gs
ef:
	if gt&255 == 42 {
		goto eg
	}
eh:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if gu == 0 {
		jO = bJ
		goto ar
	}
	a6 = a6 + 1
	bJ = bJ + 1
	gt = gu
	goto ef
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto g
bY:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto g
bX:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto g
bW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto g
bV:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto g
bP:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	switch mC - 45 {
	case 0:
		goto ei
	default:
	case 17:
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto g
bL:
	cl = h + 1
	jL = bI
ek:
	jM = jL + 1
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	gr = 1
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(mA)+uint32(_consts[95]))))
	if mB&gr != 0 {
		cl = cl + gr
		jL = jM
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	p = jM
	goto a
bM:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gq != 0 {
		goto d2
	}
	jR = 1
	goto aq
bN:
	if au != 93 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	p = 1
	goto a
ej:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if mE == 62 {
		goto el
	}
	jN = 2
em:
	p = jN
	goto a
ei:
	cm = h + 2
	eX = 2
en:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	switch mD {
	case 0, 10:
		goto eo
	default:
	}
	cm = cm + 1
	eX = eX + 1
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	p = eX
	goto a
el:
	jN = 3
	goto em
ar:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	p = jO
	goto a
ep:
	jO = bJ + 1
	goto ar
eg:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if mG == 47 {
		goto ep
	}
	goto eh
ed:
	jP = 2
	goto ee
ea:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	p = 2
	goto a
ec:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	p = 2
	goto a
eb:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	p = 2
	goto a
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	p = 2
	goto a
d8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	p = 2
	goto a
d7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto g
d6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto g
d4:
	bK = eY + 1
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(bK)))))
	if mM != au {
		goto d0
	}
	jQ = bK
	goto d5
d1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	p = bK
	goto a
dY:
	if co != 95 {
		G = e0
		ay = co
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto dZ
dW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = e1
	goto a
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	p = jY
	goto a
dM:
	jY = 1
	goto as
eq:
	if e5 != 0 {
		ab = bL
		goto v
	}
	jY = bL
	goto as
R:
	goto eq
at:
	e4 = jX + 1
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(e4)))))
	if gD != 0 {
		gB = gD
		E = e4
		Z = e3
		goto dN
	}
	bL = e4
	e5 = e3
	goto R
dO:
	jX = E
	e3 = Z + 1
	goto at
ap:
	if cr != 58 {
		bL = E
		e5 = Z
		goto R
	}
	jW = E + 1
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(jW)))))
	if mV != 58 {
		bL = E
		e5 = Z
		goto R
	}
	jX = jW
	e3 = Z
	goto at
dR:
	gC = 1
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[95]))))
	if mU&gC == 0 {
		cs = cs + gC
		e2 = jV
		goto dP
	}
	goto dS
dK:
	F = w + 1
	goto o
au:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = m6
	goto ao
dL:
	gH = gG
er:
	a8 = gH & 255
	rf = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[98]))))
	if w != rf {
		goto H
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<1)+uint32(_consts[99]))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[100]))))
	if gF&223 != m1 {
		goto H
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+uint32(_consts[101]))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if m2 != m3&223 {
		goto H
	}
	if w < 3 {
		goto au
	}
	j0 = w - 2
	cv = h + 2
	cw = cu + 23764818
es:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if m4 != m5&223 {
		goto H
	}
	gI = 1
	j1 = j0 - 1
	if j1 != 0 {
		j0 = j1
		cv = cv + gI
		cw = cw + gI
		goto es
	}
	goto au
H:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[102]))))
	if gJ != 0 {
		gH = gJ
		goto er
	}
	goto ao
av:
	p = j5 + j4
	goto a
dG:
	j3 = 1
	if bM&j3 == 0 {
		j4 = bM
		j5 = j3
		goto av
	}
	goto dH
et:
	j4 = e6
	j5 = base.I64_extend_i32_u(base.B2i32(cz != 0))
	goto av
an:
	goto et
aw:
	if (ax|32)&255 != 101 {
		G = aa
		ay = ax
		goto z
	}
	gU = h + gS
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU+1))))
	if uint32((gV-58)&255) <= 245 {
		goto eu
	}
ev:
	if gT == 156 {
		goto ew
	}
ex:
	cH = base.I32_wrap_i64(aa) + h + 2
	fa = aa + 2
ey:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if uint32((cI-58)&255) <= 245 {
		goto ez
	}
eA:
	cH = cH + 1
	fa = fa + 1
	goto ey
ax:
	aw = gP
	e8 = bN
	cD = 154
	cE = av
	cB = aw
	e7 = e8
	cC = cD
	gQ = cE
ay:
	if cB == 0 {
		goto eB
	}
	cF = base.I32_wrap_i64(e7)
	j8 = e7
eC:
	gR = cF + 1
	e9 = j8 + 1
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(cF+(h+1)))))
	if 245 < uint32((cG-58)&255) {
		cF = gR
		j8 = e9
		goto eC
	}
	if cG&255 != 95 {
		gS = gR
		aa = e9
		ax = cG
		gT = gQ
		goto aw
	}
	aw = 0
	e8 = e9
	cD = 183
	cB = aw
	e7 = e8
	cC = cD
	goto ay
eD:
	gP = 1
	goto ax
dC:
	gM = ba & 255
	if gM == 95 {
		gN = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = gN
		gO = gN
		goto dD
	}
	if gM != 46 {
		gS = a9
		aa = bN
		ax = ba
		gT = av
		goto aw
	}
	if av != 156 {
		goto eD
	}
	gP = 0
	goto ax
eB:
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	aw = 1
	cE = cC
	cB = aw
	gQ = cE
	goto ay
eu:
	switch gV - 43 {
	case 0, 2:
	default:
		G = aa
		ay = ax
		goto z
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(gU+2))))
	if uint32((ne-58)&255) < 246 {
		G = aa
		ay = ax
		goto z
	}
	goto ev
ew:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto ex
ez:
	if cI&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto eA
	}
	G = fa
	ay = cI
	goto z
eE:
	qk = m.G0
	aT = qk - 16
	m.G0 = aT
	bC = 0
eF:
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = 0
	n = bC + dD
	g = aT + 12
	cc = 0
	a4 = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[94]))))
	switch ql {
	case 0:
		goto eG
	case 1:
		goto eH
	case 2, 27:
		V = a4
		goto s
	case 3:
		goto az
	case 4, 5:
		goto eI
	case 6:
		goto eJ
	case 7:
		goto eK
	case 8:
		goto eL
	case 9:
		goto eM
	case 10:
		goto eN
	case 11:
		goto eO
	case 12:
		goto eP
	case 13:
		goto eQ
	case 14:
		goto eR
	case 15:
		goto eS
	case 16:
		goto eT
	case 17:
		goto eU
	case 18:
		goto eV
	case 19:
		goto eW
	case 20:
		goto eX
	case 21:
		goto eY
	case 22:
		goto eZ
	case 23:
		goto e0
	case 24:
		goto e1
	case 25:
		goto e2
	case 26:
		goto e3
	default:
	case 29:
		goto e4
	case 30:
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
k:
	aq = 1
A:
	u = aq
e:
	q4 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	if 4294967293 < uint32(q4-186) {
		bC = bC + base.I32_wrap_i64(u)
		goto eF
	}
	m.G0 = aT + 16
	q5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+20))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = v
	jI = bC + Y
	*(*int32)(unsafe.Add(a, uint32(o))) = jI
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = jI + v
	if cj < 0 {
		goto e6
	}
	jJ = 8559442
e7:
	q7 = Fn20114(m, q6, jJ, o)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto m
	}
	Fn20062(m, l0, q7, -1, 1, 14054)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto m
	}
	goto u
B:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(aD&255)+uint32(_consts[95]))))
	if n2&70 == 0 {
		ae = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	c9 = base.I32_wrap_i64(J) + i + 1
	kz = J
e8:
	kA = kz + 1
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(n3)+uint32(_consts[95]))))
	if n4&70 != 0 {
		c9 = c9 + 1
		kz = kA
		goto e8
	}
	ae = kA
	goto w
S:
	bg = 0
	bT = bO
	bh = g8
	aA = g7
e9:
	if uint32((bh-58)&255) <= 245 {
		goto fa
	}
	ho = aA
fb:
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+(i+1)))))
	bg = bg + 1
	bT = bT + 1
	bh = n0
	aA = ho
	goto e9
p:
	c0 = i + base.I32_wrap_i64(I)
	kw = I - 1
fc:
	kx = kw + 1
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+uint32(_consts[95]))))
	if nZ&70 != 0 {
		c0 = c0 + 1
		kw = kx
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = kx
	goto b
aA:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto h
cz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = 0
	goto b
cA:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nW != 187 {
		I = a0
		goto p
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nX != 191 {
		I = a0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = 3
	goto b
cb:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nU != 39 {
		I = a0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	hk = i + 1
	ks = 1
fd:
	bS = ks + 1
	cX = hk + 1
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[95]))))
	if nV&8 != 0 {
		hk = cX
		ks = bS
		goto fd
	}
	if hl == 39 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	cY = cX
	fk = bS
fg:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	if cZ == 0 {
		goto aB
	}
	if cZ == 39 {
		goto aB
	}
	cY = cY + 1
	fk = fk + 1
	goto fg
cc:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(nJ)+uint32(_consts[94]))))
	if 2 < uint32(nK) {
		I = a0
		goto p
	}
	cT = i + 2
	kp = 1
fh:
	x = kp + 1
	he = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[94]))))
	if uint32(nL) < 3 {
		cT = cT + 1
		kp = x
		goto fh
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(he)+uint32(_consts[95]))))
	if nM&70 != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(x)-1))))
	rg = int64(*(*uint8)(unsafe.Add(a, uint32(nN)+uint32(_consts[79]))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	rh = int64(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[79]))))
	ri = base.I64_rem_s(x^(rg*3^rh<<2), int64(127))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ri))+uint32(_consts[96]))))
	if hg != 0 {
		goto fj
	}
aC:
	q = x
	goto b
cd:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ha == 0 {
		goto fk
	}
	hb = ha
	H = 1
	ac = bO
fl:
	cR = hb & 255
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[95]))))
	if nG&70 != 0 {
		goto fm
	}
	if cR != 40 {
		goto aD
	}
	if ac <= 0 {
		goto aD
	}
	cS = i + base.I32_wrap_i64(H) + 1
	fg = H + 1
fn:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if be == 0 {
		goto fo
	}
	kl = fg + 1
	if be != 41 {
		goto fp
	}
fq:
	if be == 41 {
		ae = kl
		goto w
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = fg
	goto b
ce:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	cQ = i + 1
	kj = bO
fr:
	kk = kj + 1
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if 246 <= uint32((nF-58)&255) {
		cQ = cQ + 1
		kj = kk
		goto fr
	}
	ae = kk
	goto w
fs:
	cP = i + 1
	ff = 1
ft:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if g9 == 0 {
		goto fu
	}
	ki = ff + 1
	if g9 != 93 {
		cP = cP + 1
		ff = ki
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = ki
	goto b
ah:
	g7 = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if g8 != 48 {
		goto S
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nB|32 != 120 {
		goto S
	}
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(nC)+uint32(_consts[95]))))
	if nD&8 == 0 {
		goto S
	}
	cN = i + 3
	fe = 3
fv:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+uint32(_consts[95]))))
	if nE&8 == 0 {
		goto fw
	}
fx:
	cN = cN + 1
	fe = fe + 1
	goto fv
cy:
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if 245 < uint32((nA-58)&255) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto h
fy:
	if az == 39 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = bQ
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = kh
	goto b
fA:
	fc = 1
	g5 = g0
fB:
	if az == g5&255 {
		goto fC
	}
	kg = fc
fD:
	fd = kg + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fd)))))
	if g6 != 0 {
		fc = fd
		g5 = g6
		goto fB
	}
	kh = fd
	goto aE
cx:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto h
cw:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto h
cv:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto h
ci:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ny != 124 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	q = 2
	goto b
cn:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nx != 61 {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	q = 2
	goto b
cl:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nw - 61 {
	case 0:
		goto fG
	case 1:
		goto fH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto h
ck:
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch nv - 60 {
	case 0:
		goto fI
	case 1:
		goto fJ
	case 2:
		goto fK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto h
cm:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nu == 61 {
		goto fL
	}
	kf = 1
fM:
	q = kf
	goto b
cu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto h
co:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ns != 42 {
		goto aA
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if g2 == 0 {
		goto aA
	}
	bd = i + 3
	bP = 3
	g3 = g2
fN:
	if g3&255 == 42 {
		goto fO
	}
fP:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if g4 == 0 {
		ke = bP
		goto aF
	}
	bd = bd + 1
	bP = bP + 1
	g3 = g4
	goto fN
ct:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto h
cs:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto h
cr:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto h
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto h
cp:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto h
cj:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	switch np - 45 {
	case 0:
		goto fQ
	default:
	case 17:
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto h
cf:
	cL = i + 1
	kb = bO
fS:
	kc = kb + 1
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	g1 = 1
	no = int32(*(*uint8)(unsafe.Add(a, uint32(nn)+uint32(_consts[95]))))
	if no&g1 != 0 {
		cL = cL + g1
		kb = kc
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	q = kc
	goto b
cg:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if g0 != 0 {
		goto fA
	}
	kh = 1
	goto aE
ch:
	if az != 93 {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	q = 1
	goto b
fR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if nr == 62 {
		goto fT
	}
	kd = 2
fU:
	q = kd
	goto b
fQ:
	cM = i + 2
	fb = 2
fV:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	switch nq {
	case 0, 10:
		goto fW
	default:
	}
	cM = cM + 1
	fb = fb + 1
	goto fV
fW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	q = fb
	goto b
fT:
	kd = 3
	goto fU
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	q = ke
	goto b
fX:
	ke = bP + 1
	goto aF
fO:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if nt == 47 {
		goto fX
	}
	goto fP
fL:
	kf = 2
	goto fM
fI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	q = 2
	goto b
fK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	q = 2
	goto b
fJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	q = 2
	goto b
fH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	q = 2
	goto b
fG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	q = 2
	goto b
fF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto h
fE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto h
fC:
	bQ = fc + 1
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(bQ)))))
	if nz != az {
		goto fy
	}
	kg = bQ
	goto fD
fz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	q = bQ
	goto b
fw:
	if cO != 95 {
		J = fe
		aD = cO
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto fx
fu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ff
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	q = ko
	goto b
fk:
	ko = 1
	goto aG
fY:
	if fj != 0 {
		ae = bR
		goto w
	}
	ko = bR
	goto aG
T:
	goto fY
aH:
	fi = kn + 1
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(fi)))))
	if hd != 0 {
		hb = hd
		H = fi
		ac = fh
		goto fl
	}
	bR = fi
	fj = fh
	goto T
fm:
	kn = H
	fh = ac + 1
	goto aH
aD:
	if cR != 58 {
		bR = H
		fj = ac
		goto T
	}
	km = H + 1
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(km)))))
	if nI != 58 {
		bR = H
		fj = ac
		goto T
	}
	kn = km
	fh = ac
	goto aH
fp:
	hc = 1
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[95]))))
	if nH&hc == 0 {
		cS = cS + hc
		fg = kl
		goto fn
	}
	goto fq
fi:
	I = x + 1
	goto p
aI:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = nT
	goto aC
fj:
	hh = hg
fZ:
	bf = hh & 255
	rj = int64(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[98]))))
	if x != rj {
		goto I
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<1)+uint32(_consts[99]))))
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[100]))))
	if hf&223 != nO {
		goto I
	}
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+uint32(_consts[101]))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nP != nQ&223 {
		goto I
	}
	if x < 3 {
		goto aI
	}
	kq = x - 2
	cV = i + 2
	cW = cU + 23764818
f0:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if nR != nS&223 {
		goto I
	}
	hi = 1
	kr = kq - 1
	if kr != 0 {
		kq = kr
		cV = cV + hi
		cW = cW + hi
		goto f0
	}
	goto aI
I:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[102]))))
	if hj != 0 {
		hh = hj
		goto fZ
	}
	goto aC
aJ:
	q = kv + ku
	goto b
fe:
	kt = 1
	if bS&kt == 0 {
		ku = bS
		kv = kt
		goto aJ
	}
	goto ff
f1:
	ku = fk
	kv = base.I64_extend_i32_u(base.B2i32(cZ != 0))
	goto aJ
aB:
	goto f1
aK:
	if (aC|32)&255 != 101 {
		J = ad
		aD = aC
		goto B
	}
	hu = i + hs
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+1))))
	if uint32((hv-58)&255) <= 245 {
		goto f2
	}
f3:
	if ht == 156 {
		goto f4
	}
f5:
	c7 = base.I32_wrap_i64(ad) + i + 2
	fo = ad + 2
f6:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if uint32((c8-58)&255) <= 245 {
		goto f7
	}
f8:
	c7 = c7 + 1
	fo = fo + 1
	goto f6
aL:
	aB = hp
	fm = bT
	c3 = 154
	c4 = aA
	c1 = aB
	fl = fm
	c2 = c3
	hq = c4
aM:
	if c1 == 0 {
		goto f9
	}
	c5 = base.I32_wrap_i64(fl)
	ky = fl
ga:
	hr = c5 + 1
	fn = ky + 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5+(i+1)))))
	if 245 < uint32((c6-58)&255) {
		c5 = hr
		ky = fn
		goto ga
	}
	if c6&255 != 95 {
		hs = hr
		ad = fn
		aC = c6
		ht = hq
		goto aK
	}
	aB = 0
	fm = fn
	c3 = 183
	c1 = aB
	fl = fm
	c2 = c3
	goto aM
gb:
	hp = 1
	goto aL
fa:
	hm = bh & 255
	if hm == 95 {
		hn = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = hn
		ho = hn
		goto fb
	}
	if hm != 46 {
		hs = bg
		ad = bT
		aC = bh
		ht = aA
		goto aK
	}
	if aA != 156 {
		goto gb
	}
	hp = 0
	goto aL
f9:
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	aB = 1
	c4 = c2
	c1 = aB
	hq = c4
	goto aM
f2:
	switch hv - 43 {
	case 0, 2:
	default:
		J = ad
		aD = aC
		goto B
	}
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(hu+2))))
	if uint32((n1-58)&255) < 246 {
		J = ad
		aD = aC
		goto B
	}
	goto f3
f4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto f5
f7:
	if c8&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto f8
	}
	J = fo
	aD = c8
	goto B
gc:
	dC = dB
	goto ai
C:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(aI&255)+uint32(_consts[95]))))
	if oL&70 == 0 {
		ah = N
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dA = base.I32_wrap_i64(N) + j + 1
	kZ = N
gd:
	k0 = kZ + 1
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(oM)+uint32(_consts[95]))))
	if oN&70 != 0 {
		dA = dA + 1
		kZ = k0
		goto gd
	}
	ah = k0
	goto x
U:
	bm = 0
	bZ = bU
	bn = hF
	aF = hE
ge:
	if uint32((bn-58)&255) <= 245 {
		goto gf
	}
	hV = aF
gg:
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(bm+(j+1)))))
	bm = bm + 1
	bZ = bZ + 1
	bn = oJ
	aF = hV
	goto ge
q:
	dr = j + base.I32_wrap_i64(L)
	kW = L - 1
gh:
	kX = kW + 1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(oH)+uint32(_consts[95]))))
	if oI&70 != 0 {
		dr = dr + 1
		kW = kX
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = kX
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 110
	goto i
c0:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = 0
	goto c
c1:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oF != 187 {
		L = a1
		goto q
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oG != 191 {
		L = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = 3
	goto c
cC:
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oD != 39 {
		L = a1
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 155
	hR = j + 1
	kS = 1
gi:
	bY = kS + 1
	do = hR + 1
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(hS)+uint32(_consts[95]))))
	if oE&8 != 0 {
		hR = do
		kS = bY
		goto gi
	}
	if hS == 39 {
		goto gj
	}
gk:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	dp = do
	fy = bY
gl:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if dq == 0 {
		goto aO
	}
	if dq == 39 {
		goto aO
	}
	dp = dp + 1
	fy = fy + 1
	goto gl
cD:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(os)+uint32(_consts[94]))))
	if 2 < uint32(ot) {
		L = a1
		goto q
	}
	dk = j + 2
	kP = 1
gm:
	y = kP + 1
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[94]))))
	if uint32(ou) < 3 {
		dk = dk + 1
		kP = y
		goto gm
	}
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+uint32(_consts[95]))))
	if ov&70 != 0 {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(y)-1))))
	rk = int64(*(*uint8)(unsafe.Add(a, uint32(ow)+uint32(_consts[79]))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	rl = int64(*(*uint8)(unsafe.Add(a, uint32(hM)+uint32(_consts[79]))))
	rm = base.I64_rem_s(y^(rk*3^rl<<2), int64(127))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rm))+uint32(_consts[96]))))
	if hN != 0 {
		goto gp
	}
aP:
	r = y
	goto c
cE:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hH == 0 {
		goto gq
	}
	hI = hH
	K = 1
	af = bU
gr:
	di = hI & 255
	op = int32(*(*uint8)(unsafe.Add(a, uint32(di)+uint32(_consts[95]))))
	if op&70 != 0 {
		goto gs
	}
	if di != 40 {
		goto aQ
	}
	if af <= 0 {
		goto aQ
	}
	dj = j + base.I32_wrap_i64(K) + 1
	fu = K + 1
gt:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if bk == 0 {
		goto gu
	}
	kL = fu + 1
	if bk != 41 {
		goto gv
	}
gw:
	if bk == 41 {
		ah = kL
		goto x
	}
gu:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = fu
	goto c
cF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 157
	dh = j + 1
	kJ = bU
gx:
	kK = kJ + 1
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if 246 <= uint32((oo-58)&255) {
		dh = dh + 1
		kJ = kK
		goto gx
	}
	ah = kK
	goto x
gy:
	dg = j + 1
	ft = 1
gz:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hG == 0 {
		goto gA
	}
	kI = ft + 1
	if hG != 93 {
		dg = dg + 1
		ft = kI
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = kI
	goto c
aj:
	hE = 156
	*(*int32)(unsafe.Add(a, uint32(d))) = hE
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hF != 48 {
		goto U
	}
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ok|32 != 120 {
		goto U
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ol)+uint32(_consts[95]))))
	if om&8 == 0 {
		goto U
	}
	de = j + 3
	fs = 3
gB:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(df)+uint32(_consts[95]))))
	if on&8 == 0 {
		goto gC
	}
gD:
	de = de + 1
	fs = fs + 1
	goto gB
cZ:
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if 245 < uint32((oj-58)&255) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 142
	goto i
gE:
	if aE == 39 {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = bW
	goto c
aR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = kH
	goto c
gG:
	fq = 1
	hC = hx
gH:
	if aE == hC&255 {
		goto gI
	}
	kG = fq
gJ:
	fr = kG + 1
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fr)))))
	if hD != 0 {
		fq = fr
		hC = hD
		goto gH
	}
	kH = fr
	goto aR
cY:
	*(*int32)(unsafe.Add(a, uint32(d))) = 115
	goto i
cX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 103
	goto i
cW:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25
	goto i
cJ:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oh != 124 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 112
	r = 2
	goto c
cO:
	og = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if og != 61 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	r = 2
	goto c
cM:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch of - 61 {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 55
	goto i
cL:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch oe - 60 {
	case 0:
		goto gO
	case 1:
		goto gP
	case 2:
		goto gQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 57
	goto i
cN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 54
	od = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if od == 61 {
		goto gR
	}
	kF = 1
gS:
	r = kF
	goto c
cV:
	*(*int32)(unsafe.Add(a, uint32(d))) = 111
	goto i
cP:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ob != 42 {
		goto aN
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hz == 0 {
		goto aN
	}
	bj = j + 3
	bV = 3
	hA = hz
gT:
	if hA&255 == 42 {
		goto gU
	}
gV:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if hB == 0 {
		kE = bV
		goto aS
	}
	bj = bj + 1
	bV = bV + 1
	hA = hB
	goto gT
cU:
	*(*int32)(unsafe.Add(a, uint32(d))) = 109
	goto i
cT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 107
	goto i
cS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto i
cR:
	*(*int32)(unsafe.Add(a, uint32(d))) = 23
	goto i
cQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 22
	goto i
cK:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	switch n8 - 45 {
	case 0:
		goto gW
	default:
	case 17:
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 108
	goto i
cG:
	dc = j + 1
	kB = bU
gY:
	kC = kB + 1
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	hy = 1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(n6)+uint32(_consts[95]))))
	if n7&hy != 0 {
		dc = dc + hy
		kB = kC
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 184
	r = kC
	goto c
cH:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if hx != 0 {
		goto gG
	}
	kH = 1
	goto aR
cI:
	if aE != 93 {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 60
	r = 1
	goto c
gX:
	*(*int32)(unsafe.Add(a, uint32(d))) = 113
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if oa == 62 {
		goto gZ
	}
	kD = 2
g0:
	r = kD
	goto c
gW:
	dd = j + 2
	fp = 2
g1:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	switch n9 {
	case 0, 10:
		goto g2
	default:
	}
	dd = dd + 1
	fp = fp + 1
	goto g1
g2:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	r = fp
	goto c
gZ:
	kD = 3
	goto g0
aS:
	*(*int32)(unsafe.Add(a, uint32(d))) = 185
	r = kE
	goto c
g3:
	kE = bV + 1
	goto aS
gU:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if oc == 47 {
		goto g3
	}
	goto gV
gR:
	kF = 2
	goto gS
gO:
	*(*int32)(unsafe.Add(a, uint32(d))) = 105
	r = 2
	goto c
gQ:
	*(*int32)(unsafe.Add(a, uint32(d))) = 53
	r = 2
	goto c
gP:
	*(*int32)(unsafe.Add(a, uint32(d))) = 56
	r = 2
	goto c
gN:
	*(*int32)(unsafe.Add(a, uint32(d))) = 106
	r = 2
	goto c
gM:
	*(*int32)(unsafe.Add(a, uint32(d))) = 58
	r = 2
	goto c
gL:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	goto i
gK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	goto i
gI:
	bW = fq + 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(bW)))))
	if oi != aE {
		goto gE
	}
	kG = bW
	goto gJ
gF:
	*(*int32)(unsafe.Add(a, uint32(d))) = 118
	r = bW
	goto c
gC:
	if df != 95 {
		N = fs
		aI = df
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 183
	goto gD
gA:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = ft
	goto c
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = 186
	r = kO
	goto c
gq:
	kO = 1
	goto aT
g4:
	if fx != 0 {
		ah = bX
		goto x
	}
	kO = bX
	goto aT
V:
	goto g4
aU:
	fw = kN + 1
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(fw)))))
	if hK != 0 {
		hI = hK
		K = fw
		af = fv
		goto gr
	}
	bX = fw
	fx = fv
	goto V
gs:
	kN = K
	fv = af + 1
	goto aU
aQ:
	if di != 58 {
		bX = K
		fx = af
		goto V
	}
	kM = K + 1
	or = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(kM)))))
	if or != 58 {
		bX = K
		fx = af
		goto V
	}
	kN = kM
	fv = af
	goto aU
gv:
	hJ = 1
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[95]))))
	if oq&hJ == 0 {
		dj = dj + hJ
		fu = kL
		goto gt
	}
	goto gw
gn:
	L = y + 1
	goto q
aV:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(d))) = oC
	goto aP
gp:
	hO = hN
g5:
	bl = hO & 255
	rn = int64(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[98]))))
	if y != rn {
		goto J
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<1)+uint32(_consts[99]))))
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[100]))))
	if hM&223 != ox {
		goto J
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+uint32(_consts[101]))))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if oy != oz&223 {
		goto J
	}
	if y < 3 {
		goto aV
	}
	kQ = y - 2
	dm = j + 2
	dn = dl + 23764818
g6:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if oA != oB&223 {
		goto J
	}
	hP = 1
	kR = kQ - 1
	if kR != 0 {
		kQ = kR
		dm = dm + hP
		dn = dn + hP
		goto g6
	}
	goto aV
J:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[102]))))
	if hQ != 0 {
		hO = hQ
		goto g5
	}
	goto aP
aW:
	r = kV + kU
	goto c
gj:
	kT = 1
	if bY&kT == 0 {
		kU = bY
		kV = kT
		goto aW
	}
	goto gk
g7:
	kU = fy
	kV = base.I64_extend_i32_u(base.B2i32(dq != 0))
	goto aW
aO:
	goto g7
aX:
	if (aH|32)&255 != 101 {
		N = ag
		aI = aH
		goto C
	}
	h1 = j + hZ
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+1))))
	if uint32((h2-58)&255) <= 245 {
		goto g8
	}
g9:
	if h0 == 156 {
		goto ha
	}
hb:
	dy = base.I32_wrap_i64(ag) + j + 2
	fC = ag + 2
hc:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if uint32((dz-58)&255) <= 245 {
		goto hd
	}
he:
	dy = dy + 1
	fC = fC + 1
	goto hc
aY:
	aG = hW
	fA = bZ
	du = 154
	dv = aF
	ds = aG
	fz = fA
	dt = du
	hX = dv
aZ:
	if ds == 0 {
		goto hf
	}
	dw = base.I32_wrap_i64(fz)
	kY = fz
hg:
	hY = dw + 1
	fB = kY + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+(j+1)))))
	if 245 < uint32((dx-58)&255) {
		dw = hY
		kY = fB
		goto hg
	}
	if dx&255 != 95 {
		hZ = hY
		ag = fB
		aH = dx
		h0 = hX
		goto aX
	}
	aG = 0
	fA = fB
	du = 183
	ds = aG
	fz = fA
	dt = du
	goto aZ
hh:
	hW = 1
	goto aY
gf:
	hT = bn & 255
	if hT == 95 {
		hU = 183
		*(*int32)(unsafe.Add(a, uint32(d))) = hU
		hV = hU
		goto gg
	}
	if hT != 46 {
		hZ = bm
		ag = bZ
		aH = bn
		h0 = aF
		goto aX
	}
	if aF != 156 {
		goto hh
	}
	hW = 0
	goto aY
hf:
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	aG = 1
	dv = dt
	ds = aG
	hX = dv
	goto aZ
g8:
	switch h2 - 43 {
	case 0, 2:
	default:
		N = ag
		aI = aH
		goto C
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(h1+2))))
	if uint32((oK-58)&255) < 246 {
		N = ag
		aI = aH
		goto C
	}
	goto g9
ha:
	*(*int32)(unsafe.Add(a, uint32(d))) = 154
	goto hb
hd:
	if dz&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 183
		goto he
	}
	N = fC
	aI = dz
	goto C
P:
	if 0 < bo {
		db = dB
		bi = bo
		goto cB
	}
	goto gc
c3:
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = 22
	bo = bi - 1
	goto P
c2:
	bo = bi + 1
	goto P
dy:
	jb = bc + 1
	if bc < cj {
		bb = Y
		bc = jb
		goto ag
	}
	if base.B2i32(bB != 23)&base.B2i32(cj < 0) != 0 {
		bb = Y
		bc = jb
		goto ag
	}
	goto eE
D:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(aN&255)+uint32(_consts[95]))))
	if pu&70 == 0 {
		ak = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	d3 = base.I32_wrap_i64(Q) + k + 1
	lp = Q
hi:
	lq = lp + 1
	pv = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(pv)+uint32(_consts[95]))))
	if pw&70 != 0 {
		d3 = d3 + 1
		lp = lq
		goto hi
	}
	ak = lq
	goto y
W:
	bs = 0
	b5 = b0
	bt = id
	aK = ic
hj:
	if uint32((bt-58)&255) <= 245 {
		goto hk
	}
	iu = aK
hl:
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(bs+(k+1)))))
	bs = bs + 1
	b5 = b5 + 1
	bt = ps
	aK = iu
	goto hj
r:
	dU = k + base.I32_wrap_i64(P)
	lm = P - 1
hm:
	ln = lm + 1
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(pq)+uint32(_consts[95]))))
	if pr&70 != 0 {
		dU = dU + 1
		lm = ln
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = ln
	goto d
a0:
	*(*int32)(unsafe.Add(a, uint32(e))) = 110
	goto j
du:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = 0
	goto d
dv:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if po != 187 {
		P = a2
		goto r
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if pp != 191 {
		P = a2
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = 3
	goto d
c6:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if pm != 39 {
		P = a2
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 155
	iq = k + 1
	li = 1
hn:
	b4 = li + 1
	dR = iq + 1
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(ir)+uint32(_consts[95]))))
	if pn&8 != 0 {
		iq = dR
		li = b4
		goto hn
	}
	if ir == 39 {
		goto ho
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	dS = dR
	fM = b4
hq:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if dT == 0 {
		goto a1
	}
	if dT == 39 {
		goto a1
	}
	dS = dS + 1
	fM = fM + 1
	goto hq
c7:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(pb)+uint32(_consts[94]))))
	if 2 < uint32(pc) {
		P = a2
		goto r
	}
	dN = k + 2
	lf = 1
hr:
	z = lf + 1
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+uint32(_consts[94]))))
	if uint32(pd) < 3 {
		dN = dN + 1
		lf = z
		goto hr
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(ik)+uint32(_consts[95]))))
	if pe&70 != 0 {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(z)-1))))
	ro = int64(*(*uint8)(unsafe.Add(a, uint32(pf)+uint32(_consts[79]))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	rp = int64(*(*uint8)(unsafe.Add(a, uint32(il)+uint32(_consts[79]))))
	rq = base.I64_rem_s(z^(ro*3^rp<<2), int64(127))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(rq))+uint32(_consts[96]))))
	if im != 0 {
		goto ht
	}
a2:
	s = z
	goto d
c8:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ig == 0 {
		goto hu
	}
	ih = ig
	O = 1
	ai = b0
hv:
	dL = ih & 255
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+uint32(_consts[95]))))
	if o8&70 != 0 {
		goto hw
	}
	if dL != 40 {
		goto a3
	}
	if ai <= 0 {
		goto a3
	}
	dM = k + base.I32_wrap_i64(O) + 1
	fI = O + 1
hx:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if bq == 0 {
		goto hy
	}
	lb = fI + 1
	if bq != 41 {
		goto hz
	}
hA:
	if bq == 41 {
		ak = lb
		goto y
	}
hy:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fI
	goto d
c9:
	*(*int32)(unsafe.Add(a, uint32(e))) = 157
	dK = k + 1
	k9 = b0
hB:
	la = k9 + 1
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if 246 <= uint32((o7-58)&255) {
		dK = dK + 1
		k9 = la
		goto hB
	}
	ak = la
	goto y
hC:
	dJ = k + 1
	fH = 1
hD:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if ie == 0 {
		goto hE
	}
	k8 = fH + 1
	if ie != 93 {
		dJ = dJ + 1
		fH = k8
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = k8
	goto d
ak:
	ic = 156
	*(*int32)(unsafe.Add(a, uint32(e))) = ic
	id = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if id != 48 {
		goto W
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o3|32 != 120 {
		goto W
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(o4)+uint32(_consts[95]))))
	if o5&8 == 0 {
		goto W
	}
	dH = k + 3
	fG = 3
hF:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+uint32(_consts[95]))))
	if o6&8 == 0 {
		goto hG
	}
hH:
	dH = dH + 1
	fG = fG + 1
	goto hF
dt:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 245 < uint32((o2-58)&255) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 142
	goto j
hI:
	if aJ == 39 {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = b2
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = k7
	goto d
hK:
	fE = 1
	ia = h5
hL:
	if aJ == ia&255 {
		goto hM
	}
	k6 = fE
hN:
	fF = k6 + 1
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fF)))))
	if ib != 0 {
		fE = fF
		ia = ib
		goto hL
	}
	k7 = fF
	goto a4
ds:
	*(*int32)(unsafe.Add(a, uint32(e))) = 115
	goto j
dr:
	*(*int32)(unsafe.Add(a, uint32(e))) = 103
	goto j
dq:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25
	goto j
dd:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if o0 != 124 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 112
	s = 2
	goto d
di:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oZ != 61 {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	s = 2
	goto d
dg:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oY - 61 {
	case 0:
		goto hQ
	case 1:
		goto hR
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 55
	goto j
df:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oX - 60 {
	case 0:
		goto hS
	case 1:
		goto hT
	case 2:
		goto hU
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 57
	goto j
dh:
	*(*int32)(unsafe.Add(a, uint32(e))) = 54
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oW == 61 {
		goto hV
	}
	k5 = 1
hW:
	s = k5
	goto d
dp:
	*(*int32)(unsafe.Add(a, uint32(e))) = 111
	goto j
dj:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if oU != 42 {
		goto a0
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if h7 == 0 {
		goto a0
	}
	bp = k + 3
	b1 = 3
	h8 = h7
hX:
	if h8&255 == 42 {
		goto hY
	}
hZ:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if h9 == 0 {
		k4 = b1
		goto a5
	}
	bp = bp + 1
	b1 = b1 + 1
	h8 = h9
	goto hX
do:
	*(*int32)(unsafe.Add(a, uint32(e))) = 109
	goto j
dn:
	*(*int32)(unsafe.Add(a, uint32(e))) = 107
	goto j
dm:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto j
dl:
	*(*int32)(unsafe.Add(a, uint32(e))) = 23
	goto j
dk:
	*(*int32)(unsafe.Add(a, uint32(e))) = 22
	goto j
de:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch oR - 45 {
	case 0:
		goto h0
	default:
	case 17:
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 108
	goto j
da:
	dF = k + 1
	k1 = b0
h2:
	k2 = k1 + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	h6 = 1
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP)+uint32(_consts[95]))))
	if oQ&h6 != 0 {
		dF = dF + h6
		k1 = k2
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 184
	s = k2
	goto d
db:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if h5 != 0 {
		goto hK
	}
	k7 = 1
	goto a4
dc:
	if aJ != 93 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 60
	s = 1
	goto d
h1:
	*(*int32)(unsafe.Add(a, uint32(e))) = 113
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if oT == 62 {
		goto h3
	}
	k3 = 2
h4:
	s = k3
	goto d
h0:
	dG = k + 2
	fD = 2
h5:
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	switch oS {
	case 0, 10:
		goto h6
	default:
	}
	dG = dG + 1
	fD = fD + 1
	goto h5
h6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	s = fD
	goto d
h3:
	k3 = 3
	goto h4
a5:
	*(*int32)(unsafe.Add(a, uint32(e))) = 185
	s = k4
	goto d
h7:
	k4 = b1 + 1
	goto a5
hY:
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if oV == 47 {
		goto h7
	}
	goto hZ
hV:
	k5 = 2
	goto hW
hS:
	*(*int32)(unsafe.Add(a, uint32(e))) = 105
	s = 2
	goto d
hU:
	*(*int32)(unsafe.Add(a, uint32(e))) = 53
	s = 2
	goto d
hT:
	*(*int32)(unsafe.Add(a, uint32(e))) = 56
	s = 2
	goto d
hR:
	*(*int32)(unsafe.Add(a, uint32(e))) = 106
	s = 2
	goto d
hQ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 58
	s = 2
	goto d
hP:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	goto j
hO:
	*(*int32)(unsafe.Add(a, uint32(e))) = 104
	goto j
hM:
	b2 = fE + 1
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(b2)))))
	if o1 != aJ {
		goto hI
	}
	k6 = b2
	goto hN
hJ:
	*(*int32)(unsafe.Add(a, uint32(e))) = 118
	s = b2
	goto d
hG:
	if dI != 95 {
		Q = fG
		aN = dI
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 183
	goto hH
hE:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = fH
	goto d
a6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 186
	s = le
	goto d
hu:
	le = 1
	goto a6
h8:
	if fL != 0 {
		ak = b3
		goto y
	}
	le = b3
	goto a6
X:
	goto h8
a7:
	fK = ld + 1
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(fK)))))
	if ij != 0 {
		ih = ij
		O = fK
		ai = fJ
		goto hv
	}
	b3 = fK
	fL = fJ
	goto X
hw:
	ld = O
	fJ = ai + 1
	goto a7
a3:
	if dL != 58 {
		b3 = O
		fL = ai
		goto X
	}
	lc = O + 1
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(k+base.I32_wrap_i64(lc)))))
	if pa != 58 {
		b3 = O
		fL = ai
		goto X
	}
	ld = lc
	fJ = ai
	goto a7
hz:
	ii = 1
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[95]))))
	if o9&ii == 0 {
		dM = dM + ii
		fI = lb
		goto hx
	}
	goto hA
hs:
	P = z + 1
	goto r
a8:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(e))) = pl
	goto a2
ht:
	in = im
h9:
	br = in & 255
	rr = int64(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[98]))))
	if z != rr {
		goto K
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(br<<1)+uint32(_consts[99]))))
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[100]))))
	if il&223 != pg {
		goto K
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+uint32(_consts[101]))))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ph != pi&223 {
		goto K
	}
	if z < 3 {
		goto a8
	}
	lg = z - 2
	dP = k + 2
	dQ = dO + 23764818
ia:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if pj != pk&223 {
		goto K
	}
	io = 1
	lh = lg - 1
	if lh != 0 {
		lg = lh
		dP = dP + io
		dQ = dQ + io
		goto ia
	}
	goto a8
K:
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[102]))))
	if ip != 0 {
		in = ip
		goto h9
	}
	goto a2
a9:
	s = ll + lk
	goto d
ho:
	lj = 1
	if b4&lj == 0 {
		lk = b4
		ll = lj
		goto a9
	}
	goto hp
ib:
	lk = fM
	ll = base.I64_extend_i32_u(base.B2i32(dT != 0))
	goto a9
a1:
	goto ib
ba:
	if (aM|32)&255 != 101 {
		Q = aj
		aN = aM
		goto D
	}
	iA = k + iy
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA+1))))
	if uint32((iB-58)&255) <= 245 {
		goto ic
	}
id:
	if iz == 156 {
		goto ie
	}
ig:
	d1 = base.I32_wrap_i64(aj) + k + 2
	fQ = aj + 2
ih:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	if uint32((d2-58)&255) <= 245 {
		goto ii
	}
ij:
	d1 = d1 + 1
	fQ = fQ + 1
	goto ih
bb:
	aL = iv
	fO = b5
	dX = 154
	dY = aK
	dV = aL
	fN = fO
	dW = dX
	iw = dY
bc:
	if dV == 0 {
		goto ik
	}
	dZ = base.I32_wrap_i64(fN)
	lo = fN
il:
	ix = dZ + 1
	fP = lo + 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+(k+1)))))
	if 245 < uint32((d0-58)&255) {
		dZ = ix
		lo = fP
		goto il
	}
	if d0&255 != 95 {
		iy = ix
		aj = fP
		aM = d0
		iz = iw
		goto ba
	}
	aL = 0
	fO = fP
	dX = 183
	dV = aL
	fN = fO
	dW = dX
	goto bc
im:
	iv = 1
	goto bb
hk:
	is = bt & 255
	if is == 95 {
		it = 183
		*(*int32)(unsafe.Add(a, uint32(e))) = it
		iu = it
		goto hl
	}
	if is != 46 {
		iy = bs
		aj = b5
		aM = bt
		iz = aK
		goto ba
	}
	if aK != 156 {
		goto im
	}
	iv = 0
	goto bb
ik:
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	aL = 1
	dY = dW
	dV = aL
	iw = dY
	goto bc
ic:
	switch iB - 43 {
	case 0, 2:
	default:
		Q = aj
		aN = aM
		goto D
	}
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(iA+2))))
	if uint32((pt-58)&255) < 246 {
		Q = aj
		aN = aM
		goto D
	}
	goto id
ie:
	*(*int32)(unsafe.Add(a, uint32(e))) = 154
	goto ig
ii:
	if d2&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(e))) = 183
		goto ij
	}
	Q = fQ
	aN = d2
	goto D
al:
	Y = ja + Y
	goto c4
dw:
	bu = 1
	d6 = d4
in:
	l = d6 + dD
	f = o + 44
	b6 = 0
	a3 = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	px = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[94]))))
	switch px {
	case 0:
		goto io
	case 1:
		goto ip
	case 2, 27:
		S = a3
		goto t
	case 3:
		goto bd
	case 4, 5:
		goto iq
	case 6:
		goto ir
	case 7:
		goto is
	case 8:
		goto it
	case 9:
		goto iu
	case 10:
		goto iv
	case 11:
		goto iw
	case 12:
		goto ix
	case 13:
		goto iy
	case 14:
		goto iz
	case 15:
		goto iA
	case 16:
		goto iB
	case 17:
		goto iC
	case 18:
		goto iD
	case 19:
		goto iE
	case 20:
		goto iF
	case 21:
		goto iG
	case 22:
		goto iH
	case 23:
		goto iI
	case 24:
		goto iJ
	case 25:
		goto iK
	case 26:
		goto iL
	default:
	case 29:
		goto iM
	case 30:
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
l:
	an = 1
E:
	t = an
f:
	ew = *(*int32)(unsafe.Add(a, uint32(o)+44))
	switch ew - 22 {
	case 0:
		goto iO
	case 1:
		goto iP
	default:
	}
	if ew != 186 {
		bA = bu
		ex = ew
		goto Y
	}
	goto dz
iQ:
	ja = i9
	bB = ex
	goto dx
F:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(aS&255)+uint32(_consts[95]))))
	if qd&70 == 0 {
		an = T
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ev = base.I32_wrap_i64(T) + l + 1
	lP = T
iR:
	lQ = lP + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(qe)+uint32(_consts[95]))))
	if qf&70 != 0 {
		ev = ev + 1
		lP = lQ
		goto iR
	}
	an = lQ
	goto E
Z:
	by = 0
	cb = b6
	bz = iK
	aP = iJ
iS:
	if uint32((bz-58)&255) <= 245 {
		goto iT
	}
	i0 = aP
iU:
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(by+(l+1)))))
	by = by + 1
	cb = cb + 1
	bz = qb
	aP = i0
	goto iS
t:
	em = l + base.I32_wrap_i64(S)
	lM = S - 1
iV:
	lN = lM + 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(p9)+uint32(_consts[95]))))
	if qa&70 != 0 {
		em = em + 1
		lM = lN
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = lN
	goto f
be:
	*(*int32)(unsafe.Add(a, uint32(f))) = 110
	goto l
iM:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = 0
	goto f
iN:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p7 != 187 {
		S = a3
		goto t
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if p8 != 191 {
		S = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = 3
	goto f
io:
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p5 != 39 {
		S = a3
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 155
	iW = l + 1
	lI = 1
iW:
	ca = lI + 1
	ej = iW + 1
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint32(iX)+uint32(_consts[95]))))
	if p6&8 != 0 {
		iW = ej
		lI = ca
		goto iW
	}
	if iX == 39 {
		goto iX
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	ek = ej
	f0 = ca
iZ:
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if el == 0 {
		goto bf
	}
	if el == 39 {
		goto bf
	}
	ek = ek + 1
	f0 = f0 + 1
	goto iZ
ip:
	pU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[94]))))
	if 2 < uint32(pV) {
		S = a3
		goto t
	}
	ef = l + 2
	lF = 1
i0:
	A = lF + 1
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[94]))))
	if uint32(pW) < 3 {
		ef = ef + 1
		lF = A
		goto i0
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(iQ)+uint32(_consts[95]))))
	if pX&70 != 0 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(A)-1))))
	rs = int64(*(*uint8)(unsafe.Add(a, uint32(pY)+uint32(_consts[79]))))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	rt = int64(*(*uint8)(unsafe.Add(a, uint32(iR)+uint32(_consts[79]))))
	ru = base.I64_rem_s(A^(rs*3^rt<<2), int64(127))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ru))+uint32(_consts[96]))))
	if iS != 0 {
		goto i2
	}
bg:
	t = A
	goto f
iq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iM == 0 {
		goto i3
	}
	iN = iM
	R = 1
	al = b6
i4:
	ed = iN & 255
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[95]))))
	if pR&70 != 0 {
		goto i5
	}
	if ed != 40 {
		goto bh
	}
	if al <= 0 {
		goto bh
	}
	ee = l + base.I32_wrap_i64(R) + 1
	fW = R + 1
i6:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if bw == 0 {
		goto i7
	}
	lB = fW + 1
	if bw != 41 {
		goto i8
	}
i9:
	if bw == 41 {
		an = lB
		goto E
	}
i7:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fW
	goto f
ir:
	*(*int32)(unsafe.Add(a, uint32(f))) = 157
	ec = l + 1
	lz = b6
ja:
	lA = lz + 1
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if 246 <= uint32((pQ-58)&255) {
		ec = ec + 1
		lz = lA
		goto ja
	}
	an = lA
	goto E
jb:
	eb = l + 1
	fV = 1
jc:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	if iL == 0 {
		goto jd
	}
	ly = fV + 1
	if iL != 93 {
		eb = eb + 1
		fV = ly
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = ly
	goto f
bd:
	iJ = 156
	*(*int32)(unsafe.Add(a, uint32(f))) = iJ
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if iK != 48 {
		goto Z
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pM|32 != 120 {
		goto Z
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(pN)+uint32(_consts[95]))))
	if pO&8 == 0 {
		goto Z
	}
	d9 = l + 3
	fU = 3
je:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+uint32(_consts[95]))))
	if pP&8 == 0 {
		goto jf
	}
jg:
	d9 = d9 + 1
	fU = fU + 1
	goto je
iL:
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if 245 < uint32((pL-58)&255) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 142
	goto l
jh:
	if aO == 39 {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = b8
	goto f
bi:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = lx
	goto f
jj:
	fS = 1
	iH = iC
jk:
	if aO == iH&255 {
		goto jl
	}
	lw = fS
jm:
	fT = lw + 1
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fT)))))
	if iI != 0 {
		fS = fT
		iH = iI
		goto jk
	}
	lx = fT
	goto bi
iK:
	*(*int32)(unsafe.Add(a, uint32(f))) = 115
	goto l
iJ:
	*(*int32)(unsafe.Add(a, uint32(f))) = 103
	goto l
iI:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25
	goto l
iv:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pJ != 124 {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 112
	t = 2
	goto f
iA:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pI != 61 {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	t = 2
	goto f
iy:
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pH - 61 {
	case 0:
		goto jp
	case 1:
		goto jq
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 55
	goto l
ix:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pG - 60 {
	case 0:
		goto jr
	case 1:
		goto js
	case 2:
		goto jt
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 57
	goto l
iz:
	*(*int32)(unsafe.Add(a, uint32(f))) = 54
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pF == 61 {
		goto ju
	}
	lv = 1
jv:
	t = lv
	goto f
iH:
	*(*int32)(unsafe.Add(a, uint32(f))) = 111
	goto l
iB:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if pD != 42 {
		goto be
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if iE == 0 {
		goto be
	}
	bv = l + 3
	b7 = 3
	iF = iE
jw:
	if iF&255 == 42 {
		goto jx
	}
jy:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if iG == 0 {
		lu = b7
		goto bj
	}
	bv = bv + 1
	b7 = b7 + 1
	iF = iG
	goto jw
iG:
	*(*int32)(unsafe.Add(a, uint32(f))) = 109
	goto l
iF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 107
	goto l
iE:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto l
iD:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23
	goto l
iC:
	*(*int32)(unsafe.Add(a, uint32(f))) = 22
	goto l
iw:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	switch pA - 45 {
	case 0:
		goto jz
	default:
	case 17:
		goto jA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 108
	goto l
is:
	d7 = l + 1
	lr = b6
jB:
	ls = lr + 1
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	iD = 1
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(py)+uint32(_consts[95]))))
	if pz&iD != 0 {
		d7 = d7 + iD
		lr = ls
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 184
	t = ls
	goto f
it:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if iC != 0 {
		goto jj
	}
	lx = 1
	goto bi
iu:
	if aO != 93 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 60
	t = 1
	goto f
jA:
	*(*int32)(unsafe.Add(a, uint32(f))) = 113
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if pC == 62 {
		goto jC
	}
	lt = 2
jD:
	t = lt
	goto f
jz:
	d8 = l + 2
	fR = 2
jE:
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	switch pB {
	case 0, 10:
		goto jF
	default:
	}
	d8 = d8 + 1
	fR = fR + 1
	goto jE
jF:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	t = fR
	goto f
jC:
	lt = 3
	goto jD
bj:
	*(*int32)(unsafe.Add(a, uint32(f))) = 185
	t = lu
	goto f
jG:
	lu = b7 + 1
	goto bj
jx:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if pE == 47 {
		goto jG
	}
	goto jy
ju:
	lv = 2
	goto jv
jr:
	*(*int32)(unsafe.Add(a, uint32(f))) = 105
	t = 2
	goto f
jt:
	*(*int32)(unsafe.Add(a, uint32(f))) = 53
	t = 2
	goto f
js:
	*(*int32)(unsafe.Add(a, uint32(f))) = 56
	t = 2
	goto f
jq:
	*(*int32)(unsafe.Add(a, uint32(f))) = 106
	t = 2
	goto f
jp:
	*(*int32)(unsafe.Add(a, uint32(f))) = 58
	t = 2
	goto f
jo:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	goto l
jn:
	*(*int32)(unsafe.Add(a, uint32(f))) = 104
	goto l
jl:
	b8 = fS + 1
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(b8)))))
	if pK != aO {
		goto jh
	}
	lw = b8
	goto jm
ji:
	*(*int32)(unsafe.Add(a, uint32(f))) = 118
	t = b8
	goto f
jf:
	if ea != 95 {
		T = fU
		aS = ea
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 183
	goto jg
jd:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = fV
	goto f
bk:
	*(*int32)(unsafe.Add(a, uint32(f))) = 186
	t = lE
	goto f
i3:
	lE = 1
	goto bk
jH:
	if fZ != 0 {
		an = b9
		goto E
	}
	lE = b9
	goto bk
aa:
	goto jH
bl:
	fY = lD + 1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(fY)))))
	if iP != 0 {
		iN = iP
		R = fY
		al = fX
		goto i4
	}
	b9 = fY
	fZ = fX
	goto aa
i5:
	lD = R
	fX = al + 1
	goto bl
bh:
	if ed != 58 {
		b9 = R
		fZ = al
		goto aa
	}
	lC = R + 1
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l+base.I32_wrap_i64(lC)))))
	if pT != 58 {
		b9 = R
		fZ = al
		goto aa
	}
	lD = lC
	fX = al
	goto bl
i8:
	iO = 1
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[95]))))
	if pS&iO == 0 {
		ee = ee + iO
		fW = lB
		goto i6
	}
	goto i9
i1:
	S = A + 1
	goto t
bm:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(f))) = p4
	goto bg
i2:
	iT = iS
jI:
	bx = iT & 255
	rv = int64(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[98]))))
	if A != rv {
		goto L
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[99]))))
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[100]))))
	if iR&223 != pZ {
		goto L
	}
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[101]))))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if p0 != p1&223 {
		goto L
	}
	if A < 3 {
		goto bm
	}
	lG = A - 2
	eh = l + 2
	ei = eg + 23764818
jJ:
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if p2 != p3&223 {
		goto L
	}
	iU = 1
	lH = lG - 1
	if lH != 0 {
		lG = lH
		eh = eh + iU
		ei = ei + iU
		goto jJ
	}
	goto bm
L:
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[102]))))
	if iV != 0 {
		iT = iV
		goto jI
	}
	goto bg
bn:
	t = lL + lK
	goto f
iX:
	lJ = 1
	if ca&lJ == 0 {
		lK = ca
		lL = lJ
		goto bn
	}
	goto iY
jK:
	lK = f0
	lL = base.I64_extend_i32_u(base.B2i32(el != 0))
	goto bn
bf:
	goto jK
bo:
	if (aR|32)&255 != 101 {
		T = am
		aS = aR
		goto F
	}
	i6 = l + i4
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6+1))))
	if uint32((i7-58)&255) <= 245 {
		goto jL
	}
jM:
	if i5 == 156 {
		goto jN
	}
jO:
	et = base.I32_wrap_i64(am) + l + 2
	f4 = am + 2
jP:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if uint32((eu-58)&255) <= 245 {
		goto jQ
	}
jR:
	et = et + 1
	f4 = f4 + 1
	goto jP
bp:
	aQ = i1
	f2 = cb
	ep = 154
	eq = aP
	en = aQ
	f1 = f2
	eo = ep
	i2 = eq
bq:
	if en == 0 {
		goto jS
	}
	er = base.I32_wrap_i64(f1)
	lO = f1
jT:
	i3 = er + 1
	f3 = lO + 1
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er+(l+1)))))
	if 245 < uint32((es-58)&255) {
		er = i3
		lO = f3
		goto jT
	}
	if es&255 != 95 {
		i4 = i3
		am = f3
		aR = es
		i5 = i2
		goto bo
	}
	aQ = 0
	f2 = f3
	ep = 183
	en = aQ
	f1 = f2
	eo = ep
	goto bq
jU:
	i1 = 1
	goto bp
iT:
	iY = bz & 255
	if iY == 95 {
		iZ = 183
		*(*int32)(unsafe.Add(a, uint32(f))) = iZ
		i0 = iZ
		goto iU
	}
	if iY != 46 {
		i4 = by
		am = cb
		aR = bz
		i5 = aP
		goto bo
	}
	if aP != 156 {
		goto jU
	}
	i1 = 0
	goto bp
jS:
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	aQ = 1
	eq = eo
	en = aQ
	i2 = eq
	goto bq
jL:
	switch i7 - 43 {
	case 0, 2:
	default:
		T = am
		aS = aR
		goto F
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(i6+2))))
	if uint32((qc-58)&255) < 246 {
		T = am
		aS = aR
		goto F
	}
	goto jM
jN:
	*(*int32)(unsafe.Add(a, uint32(f))) = 154
	goto jO
jQ:
	if eu&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(f))) = 183
		goto jR
	}
	T = f4
	aS = eu
	goto F
Y:
	i9 = d6 + base.I32_wrap_i64(t)
	if 0 < bA {
		bu = bA
		d6 = i9
		goto in
	}
	goto iQ
iP:
	i8 = 22
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = i8
	bA = bu - 1
	ex = i8
	goto Y
iO:
	bA = bu + 1
	ex = 22
	goto Y
G:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[95]))))
	if q1&70 == 0 {
		aq = W
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eW = base.I32_wrap_i64(W) + n + 1
	mi = W
jV:
	mj = mi + 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(q2)+uint32(_consts[95]))))
	if q3&70 != 0 {
		eW = eW + 1
		mi = mj
		goto jV
	}
	aq = mj
	goto A
ab:
	bG = 0
	ch = cc
	bH = jk
	aV = jj
jW:
	if uint32((bH-58)&255) <= 245 {
		goto jX
	}
	jA = aV
jY:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(bG+(n+1)))))
	bG = bG + 1
	ch = ch + 1
	bH = qZ
	aV = jA
	goto jW
s:
	eN = n + base.I32_wrap_i64(V)
	mf = V - 1
jZ:
	mg = mf + 1
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(qX)+uint32(_consts[95]))))
	if qY&70 != 0 {
		eN = eN + 1
		mf = mg
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = mg
	goto e
br:
	*(*int32)(unsafe.Add(a, uint32(g))) = 110
	goto k
e4:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = 0
	goto e
e5:
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qV != 187 {
		V = a4
		goto s
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qW != 191 {
		V = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = 3
	goto e
eG:
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qT != 39 {
		V = a4
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 155
	jw = n + 1
	mb = 1
j0:
	cg = mb + 1
	eK = jw + 1
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(jx)+uint32(_consts[95]))))
	if qU&8 != 0 {
		jw = eK
		mb = cg
		goto j0
	}
	if jx == 39 {
		goto j1
	}
j2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	eL = eK
	ge = cg
j3:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM == 0 {
		goto bs
	}
	if eM == 39 {
		goto bs
	}
	eL = eL + 1
	ge = ge + 1
	goto j3
eH:
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI)+uint32(_consts[94]))))
	if 2 < uint32(qJ) {
		V = a4
		goto s
	}
	eG = n + 2
	l8 = 1
j4:
	B = l8 + 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+uint32(_consts[94]))))
	if uint32(qK) < 3 {
		eG = eG + 1
		l8 = B
		goto j4
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(jq)+uint32(_consts[95]))))
	if qL&70 != 0 {
		goto j5
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(B)-1))))
	rw = int64(*(*uint8)(unsafe.Add(a, uint32(qM)+uint32(_consts[79]))))
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	rx = int64(*(*uint8)(unsafe.Add(a, uint32(jr)+uint32(_consts[79]))))
	ry = base.I64_rem_s(B^(rw*3^rx<<2), int64(127))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ry))+uint32(_consts[96]))))
	if js != 0 {
		goto j6
	}
bt:
	u = B
	goto e
eI:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jm == 0 {
		goto j7
	}
	jn = jm
	U = 1
	ao = cc
j8:
	eE = jn & 255
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+uint32(_consts[95]))))
	if qF&70 != 0 {
		goto j9
	}
	if eE != 40 {
		goto bu
	}
	if ao <= 0 {
		goto bu
	}
	eF = n + base.I32_wrap_i64(U) + 1
	ga = U + 1
ka:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	if bE == 0 {
		goto kb
	}
	l4 = ga + 1
	if bE != 41 {
		goto kc
	}
kd:
	if bE == 41 {
		aq = l4
		goto A
	}
kb:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = ga
	goto e
eJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 157
	eD = n + 1
	lZ = cc
ke:
	l3 = lZ + 1
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	if 246 <= uint32((qE-58)&255) {
		eD = eD + 1
		lZ = l3
		goto ke
	}
	aq = l3
	goto A
kf:
	eC = n + 1
	f9 = 1
kg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(eC))))
	if jl == 0 {
		goto kh
	}
	lY = f9 + 1
	if jl != 93 {
		eC = eC + 1
		f9 = lY
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = lY
	goto e
az:
	jj = 156
	*(*int32)(unsafe.Add(a, uint32(g))) = jj
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if jk != 48 {
		goto ab
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qA|32 != 120 {
		goto ab
	}
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(qB)+uint32(_consts[95]))))
	if qC&8 == 0 {
		goto ab
	}
	eA = n + 3
	f8 = 3
ki:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	qD = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+uint32(_consts[95]))))
	if qD&8 == 0 {
		goto kj
	}
kk:
	eA = eA + 1
	f8 = f8 + 1
	goto ki
e3:
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if 245 < uint32((qz-58)&255) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
	goto k
kl:
	if aU == 39 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = ce
	goto e
bv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = lX
	goto e
kn:
	f6 = 1
	jh = jc
ko:
	if aU == jh&255 {
		goto kp
	}
	lW = f6
kq:
	f7 = lW + 1
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(f7)))))
	if ji != 0 {
		f6 = f7
		jh = ji
		goto ko
	}
	lX = f7
	goto bv
e2:
	*(*int32)(unsafe.Add(a, uint32(g))) = 115
	goto k
e1:
	*(*int32)(unsafe.Add(a, uint32(g))) = 103
	goto k
e0:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25
	goto k
eN:
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qx != 124 {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 112
	u = 2
	goto e
eS:
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qw != 61 {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	u = 2
	goto e
eQ:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qv - 61 {
	case 0:
		goto kt
	case 1:
		goto ku
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 55
	goto k
eP:
	qu = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qu - 60 {
	case 0:
		goto kv
	case 1:
		goto kw
	case 2:
		goto kx
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 57
	goto k
eR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 54
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qt == 61 {
		goto ky
	}
	lV = 1
kz:
	u = lV
	goto e
eZ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 111
	goto k
eT:
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qr != 42 {
		goto br
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if je == 0 {
		goto br
	}
	bD = n + 3
	cd = 3
	jf = je
kA:
	if jf&255 == 42 {
		goto kB
	}
kC:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if jg == 0 {
		lU = cd
		goto bw
	}
	bD = bD + 1
	cd = cd + 1
	jf = jg
	goto kA
eY:
	*(*int32)(unsafe.Add(a, uint32(g))) = 109
	goto k
eX:
	*(*int32)(unsafe.Add(a, uint32(g))) = 107
	goto k
eW:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	goto k
eV:
	*(*int32)(unsafe.Add(a, uint32(g))) = 23
	goto k
eU:
	*(*int32)(unsafe.Add(a, uint32(g))) = 22
	goto k
eO:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	switch qo - 45 {
	case 0:
		goto kD
	default:
	case 17:
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 108
	goto k
eK:
	ey = n + 1
	lR = cc
kF:
	lS = lR + 1
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	jd = 1
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+uint32(_consts[95]))))
	if qn&jd != 0 {
		ey = ey + jd
		lR = lS
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 184
	u = lS
	goto e
eL:
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if jc != 0 {
		goto kn
	}
	lX = 1
	goto bv
eM:
	if aU != 93 {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 60
	u = 1
	goto e
kE:
	*(*int32)(unsafe.Add(a, uint32(g))) = 113
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if qq == 62 {
		goto kG
	}
	lT = 2
kH:
	u = lT
	goto e
kD:
	ez = n + 2
	f5 = 2
kI:
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	switch qp {
	case 0, 10:
		goto kJ
	default:
	}
	ez = ez + 1
	f5 = f5 + 1
	goto kI
kJ:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	u = f5
	goto e
kG:
	lT = 3
	goto kH
bw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 185
	u = lU
	goto e
kK:
	lU = cd + 1
	goto bw
kB:
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if qs == 47 {
		goto kK
	}
	goto kC
ky:
	lV = 2
	goto kz
kv:
	*(*int32)(unsafe.Add(a, uint32(g))) = 105
	u = 2
	goto e
kx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 53
	u = 2
	goto e
kw:
	*(*int32)(unsafe.Add(a, uint32(g))) = 56
	u = 2
	goto e
ku:
	*(*int32)(unsafe.Add(a, uint32(g))) = 106
	u = 2
	goto e
kt:
	*(*int32)(unsafe.Add(a, uint32(g))) = 58
	u = 2
	goto e
ks:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	goto k
kr:
	*(*int32)(unsafe.Add(a, uint32(g))) = 104
	goto k
kp:
	ce = f6 + 1
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(ce)))))
	if qy != aU {
		goto kl
	}
	lW = ce
	goto kq
km:
	*(*int32)(unsafe.Add(a, uint32(g))) = 118
	u = ce
	goto e
kj:
	if eB != 95 {
		W = f8
		aY = eB
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 183
	goto kk
kh:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = f9
	goto e
bx:
	*(*int32)(unsafe.Add(a, uint32(g))) = 186
	u = l7
	goto e
j7:
	l7 = 1
	goto bx
kL:
	if gd != 0 {
		aq = cf
		goto A
	}
	l7 = cf
	goto bx
ac:
	goto kL
by:
	gc = l6 + 1
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(gc)))))
	if jp != 0 {
		jn = jp
		U = gc
		ao = gb
		goto j8
	}
	cf = gc
	gd = gb
	goto ac
j9:
	l6 = U
	gb = ao + 1
	goto by
bu:
	if eE != 58 {
		cf = U
		gd = ao
		goto ac
	}
	l5 = U + 1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_wrap_i64(l5)))))
	if qH != 58 {
		cf = U
		gd = ao
		goto ac
	}
	l6 = l5
	gb = ao
	goto by
kc:
	jo = 1
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[95]))))
	if qG&jo == 0 {
		eF = eF + jo
		ga = l4
		goto ka
	}
	goto kd
j5:
	V = B + 1
	goto s
bz:
	qS = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[97]))))
	*(*int32)(unsafe.Add(a, uint32(g))) = qS
	goto bt
j6:
	jt = js
kM:
	bF = jt & 255
	rz = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[98]))))
	if B != rz {
		goto M
	}
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bF<<1)+uint32(_consts[99]))))
	qN = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[100]))))
	if jr&223 != qN {
		goto M
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+uint32(_consts[101]))))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if qO != qP&223 {
		goto M
	}
	if B < 3 {
		goto bz
	}
	l9 = B - 2
	eI = n + 2
	eJ = eH + 23764818
kN:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if qQ != qR&223 {
		goto M
	}
	ju = 1
	ma = l9 - 1
	if ma != 0 {
		l9 = ma
		eI = eI + ju
		eJ = eJ + ju
		goto kN
	}
	goto bz
M:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+uint32(_consts[102]))))
	if jv != 0 {
		jt = jv
		goto kM
	}
	goto bt
bA:
	u = me + md
	goto e
j1:
	mc = 1
	if cg&mc == 0 {
		md = cg
		me = mc
		goto bA
	}
	goto j2
kO:
	md = ge
	me = base.I64_extend_i32_u(base.B2i32(eM != 0))
	goto bA
bs:
	goto kO
bB:
	if (aX|32)&255 != 101 {
		W = ap
		aY = aX
		goto G
	}
	jG = n + jE
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(jG+1))))
	if uint32((jH-58)&255) <= 245 {
		goto kP
	}
kQ:
	if jF == 156 {
		goto kR
	}
kS:
	eU = base.I32_wrap_i64(ap) + n + 2
	gi = ap + 2
kT:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if uint32((eV-58)&255) <= 245 {
		goto kU
	}
kV:
	eU = eU + 1
	gi = gi + 1
	goto kT
bC:
	aW = jB
	gg = ch
	eQ = 154
	eR = aV
	eO = aW
	gf = gg
	eP = eQ
	jC = eR
bD:
	if eO == 0 {
		goto kW
	}
	eS = base.I32_wrap_i64(gf)
	mh = gf
kX:
	jD = eS + 1
	gh = mh + 1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+(n+1)))))
	if 245 < uint32((eT-58)&255) {
		eS = jD
		mh = gh
		goto kX
	}
	if eT&255 != 95 {
		jE = jD
		ap = gh
		aX = eT
		jF = jC
		goto bB
	}
	aW = 0
	gg = gh
	eQ = 183
	eO = aW
	gf = gg
	eP = eQ
	goto bD
kY:
	jB = 1
	goto bC
jX:
	jy = bH & 255
	if jy == 95 {
		jz = 183
		*(*int32)(unsafe.Add(a, uint32(g))) = jz
		jA = jz
		goto jY
	}
	if jy != 46 {
		jE = bG
		ap = ch
		aX = bH
		jF = aV
		goto bB
	}
	if aV != 156 {
		goto kY
	}
	jB = 0
	goto bC
kW:
	*(*int32)(unsafe.Add(a, uint32(g))) = eP
	aW = 1
	eR = eP
	eO = aW
	jC = eR
	goto bD
kP:
	switch jH - 43 {
	case 0, 2:
	default:
		W = ap
		aY = aX
		goto G
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(jG+2))))
	if uint32((q0-58)&255) < 246 {
		W = ap
		aY = aX
		goto G
	}
	goto kQ
kR:
	*(*int32)(unsafe.Add(a, uint32(g))) = 154
	goto kS
kU:
	if eV&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 183
		goto kV
	}
	W = gi
	aY = eV
	goto G
e6:
	jJ = 8559697
	goto e7
}
func Fn21039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, d, f, r, ac, ad, A, i, ae, af, ag, ah, s, ai, e, aj int32
	var g, n, ak, al, B, am, an, ao, j, C, D, ap, aq, b, ar, as int32
	var at, E, F, o, c, p, q, G, H, t, I, J, h, u, K, L int32
	var N, au, av, aw, ax, ay, O, v, az, P, Q, R, aA, aB, aC, aD int32
	var S, aE, aF, T, w, U, k, V, aG, aH, W, aI, l, aJ, x, X int32
	var aK, Y, aL, aM, aN, aO, aP, Z, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, y, a0 int32
	var a1, a2, z, a3, a4, a5, a6, a7, a8, a9, ba int64
	var aa float64
	var bb float32
	_, _, _ = ah, aU, aW
	ab = m.G0
	d = ab - 80
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if r&36 != 0 {
		goto k
	}
	if r&8 != 0 {
		goto l
	}
	if r&18 == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ac == 0 {
		goto b
	}
	ad = m.G0
	A = 16
	i = ad - A
	m.G0 = i
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	ah = Fn20109(m, ae, i+8, af, ag)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	m.G0 = i + A
	z = a2
f:
	s = base.I32_wrap_i64(z)
	if uint32(s&255-6) < 4294967291 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = Fn20050(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if n&2 == 0 {
		goto g
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if ak != 1 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = al
d:
	if j < 4 {
		goto b
	}
	C = 8
	D = (s<<3 + C) & 255
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(j) < uint32(D*(ap|aq<<(uint(C)%32))|4) {
		goto b
	}
	b = Fn19947(m, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if as|at<<8 != 0 {
		goto m
	}
	if b != 0 {
		goto h
	}
	T = 7
	k = T
	V = T
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if aH&1 != 0 {
		goto o
	}
p:
	x = 0
	if b == x {
		y = x
		goto i
	}
	if b == 25512496 {
		y = x
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aK))) = uint8(Y)
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aL == Y {
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if aM&4 != 0 {
		goto e
	}
	aN = Fn19946(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Z = aN
q:
	aQ = *(*int32)(unsafe.Add(a, _consts[80]))
	if aQ != 0 {
		goto r
	}
s:
	aY = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aY].(func(*base.Module, int32))(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	y = Z
i:
	Fn20062(m, l0, y, -1, 1, 14052)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
b:
	m.G0 = d + 80
	return
k:
	a1 = *(*int64)(unsafe.Add(a, uint32(f)))
	z = a1
	goto f
l:
	aa = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_gt(base.F64_abs(aa), float64(9.223372036854775e+18)) != 0 {
		goto b
	}
	z = base.I64_trunc_sat_f64_s(aa)
	goto f
a:
	return
g:
	if n&16 != 0 {
		goto t
	}
	if n&1 != 0 {
		goto b
	}
	an = Fn20054(m, g, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto d
t:
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n&1024 == 0 {
		j = B
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	j = am + B
	goto d
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if w != 0 {
		goto u
	}
	U = -1
v:
	k = w
	V = U
	goto n
m:
	E = s << 1
	F = E & 255
	o = 0
w:
	c = e + o*D
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	p = d + 44
	q = c + 12
	G = 0
x:
	H = 4
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	I = 16
	J = -16711936
	h = 8
	*(*int32)(unsafe.Add(a, uint32(p-H))) = int32(uint32((t^base.I32_rotr(t, I))&J)>>(uint(h)%32)) ^ base.I32_rotr(t, h)
	u = *(*int32)(unsafe.Add(a, uint32(q+H)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(uint32((u^base.I32_rotr(u, I))&J)>>(uint(h)%32)) ^ base.I32_rotr(u, h)
	K = G + 2
	if uint32(K) < uint32(F) {
		p = p + h
		q = q + h
		G = K
		goto x
	}
	if o == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = L + 1
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(au) <= uint32(N) {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = 32
	*(*uint8)(unsafe.Add(a, uint32(aw+L))) = uint8(ax)
j:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a3<<48 | a4<<56 | a5<<40 | a6<<32 | a7<<24 | a8<<16 | a9<<8 + ba
	Fn19939(m, b, 8886710, d+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if E&255 != 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = Q + 1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(aA) <= uint32(R) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = 125
	*(*uint8)(unsafe.Add(a, uint32(aC+Q))) = uint8(aD)
C:
	S = o + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32(S) < uint32(aE|aF<<8) {
		o = S
		goto w
	}
	goto h
y:
	Fn19934(m, b, 9300121, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto j
z:
	O = F
	v = d + 40
D:
	bb = *(*float32)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_promote_f32(bb)
	Fn19939(m, b, 8768507, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = O - 1
	if P != 0 {
		O = P
		v = v + 4
		goto D
	}
	goto A
B:
	Fn19934(m, b, 8389020, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto C
u:
	U = w
	goto v
o:
	switch k - 100 {
	case 0:
		l = 8839561
		goto c
	case 1:
		goto E
	default:
	}
	W = 8590136
	if 28 < uint32(k) {
		l = W
		goto c
	}
	if int32(1)<<(uint(k)%32)&21037060 != 0 {
		l = W
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[103])))
	l = aI
c:
	Fn20062(m, l0, l, -1, 1, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto p
E:
	l = 8839872
	goto c
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = aP
	goto q
r:
	aR = *(*int32)(unsafe.Add(a, _consts[87]))
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = 25704416
	aV = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = aV - aS
	aW = 25704452
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aX - 1
	goto s
}
func Fn21533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, cu, b, cv, cw, cx, cy, ao, cz, g, cA, cB, cC, cD, ap, w int32
	var aq, cE, cF, cG, ar, G, as, cH, at, H, au, av, aw, cI, ax, cJ int32
	var I, J, cK, n, ay, cL, az, aA, aB, cM, aC, aD, aE, aF, cN, aG int32
	var K, L, cO, o, aH, cP, aI, aJ, aK, cQ, aL, aM, aN, aO, cR, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, x, aX, aY, N, aZ, a0, a1, cS, a2 int32
	var O, P, cT, p, a3, cU, a4, a5, a6, cV, a7, a8, a9, ba, cW, bb int32
	var Q, R, cX, q, bc, cY, bd, be, bf, cZ, bg, bh, bi, bj, c0, bk int32
	var bl, bm, bn, bo, bp, bq, br, y, bs, bt, S, bu, bv, bw, c1, bx int32
	var T, U, by, bz, c2, i, r, bA, V, c3, bB, bC, W, X, bD, bE int32
	var c4, Y, Z, bF, bG, c5, bH, bI, bJ, bK, bL, bM, bN, bO, z, bP int32
	var bQ, aa, bR, bS, bT, c6, bU, bV, bW, bX, bY, bZ, b0, b1, A, b2 int32
	var b3, ab, b4, b5, b6, c7, b7, c8, s, c9, ac, da, b8, db, dc, dd int32
	var b9, ca, cb, de, df, cc, B, dg, dh, di, dj, j, t, C, dk, dl int32
	var dm, dn, k, D, u, v, do, dp, ad, h, E, dq, l, ae, dr, f int32
	var ds, af, cd, e, dt, du, c, dv, ce, dw, dx, dy, dz, dA, d, cf int32
	var F, ag, cg, dB, ch, dC, dD, dE, ci, dF, dG, ah int32
	var cj, ai, ck, dH, cl, cm, aj, cn, dI, co, cp, cq, ak, al, cr, am int64
	var cs, ct, dJ, dK, dL, dM, dN, dO, dP int64
	_, _, _ = c9, dc, dF
	an = 0
	cu = m.G0
	b = cu - 288
	m.G0 = b
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[cw].(func(*base.Module, int32))(m, cv)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[105]))
	ao = m.T0[cy].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ao
	if ao == 0 {
		goto w
	}
	g = Fn27962(m, l1, 8623239)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto b
	}
	if g == 0 {
		ah = an
		goto f
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if cB < 0 {
		goto x
	}
	cD = Fn27949(m, g)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if cD == 0 {
		w = ap
		goto g
	}
	Fn27950(m, g)
	a = m.M
	w = ap
g:
	if w < 0 {
		goto y
	}
	aq = w
z:
	cE = Fn12044(m, aq, b+24)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto b
	}
	if cE != -1 {
		goto A
	}
B:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ar)
	G = b + 4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 4095
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(G))) = 0
C:
	as = Fn21481(m, b+4, g, b+23)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto b
	}
	if as == 0 {
		goto D
	}
E:
	Fn21972(m, b+4)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto b
	}
	ci = as
F:
	dF = Fn27952(m, g)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto b
	}
	ah = ci
f:
	m.G0 = b + 288
	return ah
b:
	return 0
w:
	ah = 27
	goto f
x:
	cC = *(*int32)(unsafe.Add(a, uint32(g)+56))
	w = cC
	goto g
y:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	aq = -1
	goto z
A:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cG&61440 == 16384 {
		ci = an
		goto F
	}
	goto B
D:
	at = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	H = at
G:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(au != 32)&base.B2i32(au != 9) == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if cI == 35 {
		goto I
	}
	ax = 5
J:
	if ax == 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cJ
	I = b + 284
	J = b + 260
	cK = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(J))) = 0
	n = 0
K:
	ay = n + cK
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = 32
	if cL|az != az {
		goto L
	}
	if n == 0 {
		goto M
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(J))) = cM
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(I))) = ay
	aC = 0
N:
	aD = aC
O:
	if aD != 0 {
		goto a
	}
	aE = b + 284
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if cN == 32 {
		goto P
	}
	aG = 5
Q:
	if aG != 0 {
		goto a
	}
	K = b + 284
	L = b + 276
	cO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	o = 0
R:
	aH = o + cO
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = 32
	if cP|aI != aI {
		goto S
	}
	if o == 0 {
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cQ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(K))) = aH
	aL = 0
U:
	aM = aL
V:
	if aM != 0 {
		goto a
	}
	aN = b + 284
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cR == 32 {
		goto W
	}
	aP = 5
X:
	if aP != 0 {
		goto a
	}
	aQ = b + 284
	aR = b + 232
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(aR))) = cj
	aS = 8
	aT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if uint32((aU-58)&255) < 246 {
		N = aS
		goto h
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[106]))))
	if aV == 0 {
		N = aS
		goto h
	}
	aW = aV
	x = aT + 1
	ai = cj
Y:
	ck = base.I64_extend_i32_u(aW) & 15
	dH = base.I64_div_s(65535-ck, int64(10))
	if dH < ai {
		goto Z
	}
	cl = ai*10 + ck
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((aX-58)&255) < 246 {
		goto aa
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[106]))))
	if aY != 0 {
		aW = aY
		x = x + 1
		ai = cl
		goto Y
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = x
	*(*int64)(unsafe.Add(a, uint32(aR))) = cl
	N = 0
h:
	aZ = N
ab:
	if aZ != 0 {
		goto a
	}
	a0 = b + 284
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if cS == 32 {
		goto ac
	}
	a2 = 5
ad:
	if a2 != 0 {
		goto a
	}
	O = b + 284
	P = b + 252
	cT = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	p = 0
ae:
	a3 = p + cT
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	a4 = 32
	if cU|a4 != a4 {
		goto af
	}
	if p == 0 {
		goto ag
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(O))) = a3
	a7 = 0
ah:
	a8 = a7
ai:
	if a8 != 0 {
		goto a
	}
	a9 = b + 284
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if cW == 32 {
		goto aj
	}
	bb = 5
ak:
	if bb != 0 {
		goto a
	}
	Q = b + 284
	R = b + 268
	cX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	q = 0
al:
	bc = q + cX
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	bd = 32
	if cY|bd != bd {
		goto am
	}
	if q == 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = cZ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Q))) = bc
	bg = 0
ao:
	bh = bg
ap:
	if bh != 0 {
		goto a
	}
	bi = b + 284
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if c0 == 32 {
		goto aq
	}
	bk = 5
ar:
	if bk != 0 {
		goto a
	}
	bl = b + 284
	bm = b + 224
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(bm))) = cm
	bn = 8
	bo = *(*int32)(unsafe.Add(a, uint32(bl)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if uint32((bp-58)&255) < 246 {
		S = bn
		goto i
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[106]))))
	if bq == 0 {
		S = bn
		goto i
	}
	br = bq
	y = bo + 1
	aj = cm
as:
	cn = base.I64_extend_i32_u(br) & 15
	dI = base.I64_div_s(65535-cn, int64(10))
	if dI < aj {
		goto at
	}
	co = aj*10 + cn
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32((bs-58)&255) < 246 {
		goto au
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[106]))))
	if bt != 0 {
		br = bt
		y = y + 1
		aj = co
		goto as
	}
au:
	*(*int32)(unsafe.Add(a, uint32(bl))) = y
	*(*int64)(unsafe.Add(a, uint32(bm))) = co
	S = 0
i:
	bu = S
av:
	if bu != 0 {
		goto a
	}
	bv = b + 284
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if c1 == 32 {
		goto aw
	}
	bx = 5
ax:
	if bx != 0 {
		goto a
	}
	T = b + 284
	U = b + 244
	by = 17
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if c2 != 34 {
		goto ay
	}
	i = bz
	r = 0
az:
	bA = i + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if V != 92 {
		goto aA
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if c3 == 0 {
		W = r
		X = bA
		goto j
	}
	bB = 1
	bC = r + bB
	if uint32(by) < uint32(bC) {
		Y = bB
		goto k
	}
	W = bC
	X = i + 2
j:
	bD = 1
	bE = W + bD
	if uint32(bE) <= uint32(by) {
		i = X
		r = bE
		goto az
	}
	Y = bD
k:
	Z = Y
l:
	if Z != 0 {
		goto a
	}
	bF = b + 284
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if c5 == 32 {
		goto aB
	}
	bH = 5
aC:
	if bH != 0 {
		goto a
	}
	bI = b + 284
	bJ = b + 216
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(bJ))) = cp
	bK = 8
	bL = *(*int32)(unsafe.Add(a, uint32(bI)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if uint32((bM-58)&255) < 246 {
		aa = bK
		goto m
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[106]))))
	if bN == 0 {
		aa = bK
		goto m
	}
	bO = bN
	z = bL + 1
	cq = cp
aD:
	ak = cq*10 + base.I64_extend_i32_u(bO)&15
	if 1 < ak {
		goto aE
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((bP-58)&255) < 246 {
		goto aF
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[106]))))
	if bQ != 0 {
		bO = bQ
		z = z + 1
		cq = ak
		goto aD
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(bI))) = z
	*(*int64)(unsafe.Add(a, uint32(bJ))) = ak
	aa = 0
m:
	bR = aa
aG:
	if bR != 0 {
		goto a
	}
	bS = b + 284
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if c6 == 32 {
		goto aH
	}
	bU = 5
aI:
	if bU != 0 {
		goto a
	}
	bV = b + 284
	bW = b + 208
	al = 0
	*(*int64)(unsafe.Add(a, uint32(bW))) = al
	bX = 8
	bY = *(*int32)(unsafe.Add(a, uint32(bV)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if uint32((bZ-58)&255) < 246 {
		ab = bX
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[106]))))
	if b0 == 0 {
		ab = bX
		goto n
	}
	b1 = b0
	A = bY + 1
	cr = al
aJ:
	am = cr*10 + base.I64_extend_i32_u(b1)&15
	if al < am {
		goto aK
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((b2-58)&255) < 246 {
		goto aL
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+uint32(_consts[106]))))
	if b3 != 0 {
		b1 = b3
		A = A + 1
		cr = am
		goto aJ
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(bV))) = A
	*(*int64)(unsafe.Add(a, uint32(bW))) = am
	ab = 0
n:
	b4 = ab
aM:
	if b4 != 0 {
		goto a
	}
	b5 = b + 284
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	switch c7 - 10 {
	case 0, 3:
		goto aN
	default:
		b7 = 6
	}
aO:
	if b7 != 0 {
		goto a
	}
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cs
	c8 = m.G0
	s = c8 - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = cs
	ct = 1000000000
	c9 = Fn27780(m, 0, ct, s+8)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(s)+8))
	dK = base.I64_div_u_s(dJ, ct)
	m.G0 = s + 16
	ac = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ac != 0 {
		goto aP
	}
aQ:
	b8 = b + 176
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(b8+ac))) = uint8(db)
	dc = Fn21750(m, b8, b+168)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if dL <= dK {
		goto a
	}
	b9 = b + 276
	ca = b + 268
	cb = b + 260
	de = *(*int32)(unsafe.Add(a, uint32(b)+232))
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	cc = b + 252
	B = *(*int32)(unsafe.Add(a, uint32(cc)))
	dg = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	switch dg - 2 {
	case 0:
		goto aR
	default:
	case 6:
		goto aS
	}
o:
	j = 0
d:
	t = 0
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	dk = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	switch dk - 2 {
	case 0:
		goto aT
	default:
	case 6:
		goto aU
	}
p:
	k = 0
e:
	if k == 0 {
		e = t
		goto c
	}
	if j == 0 {
		e = t
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	u = *(*int32)(unsafe.Add(a, uint32(b9)))
	v = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if 3 <= uint32(v) {
		goto aV
	}
	if v != 0 {
		goto q
	}
	ad = u
	h = 0
r:
	E = *(*int32)(unsafe.Add(a, uint32(ca)))
	if uint32(D) < 3 {
		l = D
		ae = E
		goto s
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if dq != 91 {
		l = D
		ae = E
		goto s
	}
	l = D - 2
	ae = E + 1
s:
	if h == 0 {
		e = t
		goto c
	}
	if l == 0 {
		e = t
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, _consts[107]))
	f = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, 1, h+l+58)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto b
	}
	if f == 0 {
		e = t
		goto c
	}
	af = f + 56
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if h != 0 {
		goto aW
	}
aX:
	cd = af + h + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cd
	if l != 0 {
		goto aY
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(df)
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(de)
	e = f
c:
	if e == 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = dO
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	dP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	du = dt&254 | base.B2i32(dP != 0)
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(du)
	c = l0 + 4
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 5000 <= uint32(dv) {
		goto t
	}
a0:
	d = e + 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	cf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cf == 0 {
		goto a1
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = F + 12
	if F != 0 {
		goto a2
	}
	cg = c
a3:
	dB = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dB
	if F != 0 {
		goto a4
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(dC)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cf + 1
a:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if dD != 1 {
		goto C
	}
	goto E
H:
	av = H + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	H = av
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw + 1
	ax = 0
	goto J
L:
	aA = 1
	aB = n + aA
	if uint32(aB) <= 10 {
		n = aB
		goto K
	}
	aC = aA
	goto N
M:
	aD = 2
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF + 1
	aG = 0
	goto Q
S:
	aJ = 1
	aK = o + aJ
	if uint32(aK) <= 2048 {
		o = aK
		goto R
	}
	aL = aJ
	goto U
T:
	aM = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO + 1
	aP = 0
	goto X
Z:
	aZ = 7
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1 + 1
	a2 = 0
	goto ad
af:
	a5 = 1
	a6 = p + a5
	if uint32(a6) <= 10 {
		p = a6
		goto ae
	}
	a7 = a5
	goto ah
ag:
	a8 = 2
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba + 1
	bb = 0
	goto ak
am:
	be = 1
	bf = q + be
	if uint32(bf) <= 2048 {
		q = bf
		goto al
	}
	bg = be
	goto ao
an:
	bh = 2
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj + 1
	bk = 0
	goto ar
at:
	bu = 7
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw + 1
	bx = 0
	goto ax
ay:
	Z = 3
	goto l
a5:
	c4 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(T))) = i + 2
	Y = 0
	goto k
aA:
	if V == 0 {
		goto a6
	}
	if V == 34 {
		goto a5
	}
	W = r
	X = bA
	goto j
a6:
	Z = 4
	goto l
aB:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG + 1
	bH = 0
	goto aC
aE:
	bR = 7
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT + 1
	bU = 0
	goto aI
aK:
	b4 = 7
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 + 1
	b7 = 0
	goto aO
aP:
	da = *(*int32)(unsafe.Add(a, uint32(b)+244))
	base.MemoryCopy(m, b+176, da, ac)
	goto aQ
aS:
	dM = *(*int64)(unsafe.Add(a, uint32(B)))
	if dM != 3543824036607063144 {
		goto o
	}
	j = 8
	goto d
aR:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dh == 12648 {
		goto a7
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if di == 12904 {
		goto a8
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if dj != 13160 {
		goto o
	}
	j = 32
	goto d
a7:
	j = 8
	goto d
a8:
	j = 16
	goto d
aU:
	dN = *(*int64)(unsafe.Add(a, uint32(C)))
	if dN != 3543824036607063144 {
		goto p
	}
	k = 8
	goto e
aT:
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dl == 12648 {
		goto a9
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dm == 12904 {
		goto ba
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if dn != 13160 {
		goto p
	}
	k = 32
	goto e
a9:
	k = 8
	goto e
ba:
	k = 16
	goto e
q:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(v+u-1))))
	ad = u
	h = v - base.B2i32(dp == 46)
	goto r
aV:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if do != 91 {
		goto q
	}
	ad = u + 1
	h = v - 2
	goto r
aW:
	base.MemoryCopy(m, af, ad, h)
	goto aX
aY:
	base.MemoryCopy(m, cd, ae, l)
	goto aZ
t:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	dw = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	Fn21636(m, ce)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, _consts[104]))
	m.T0[dy].(func(*base.Module, int32))(m, dw)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 4999 < uint32(dA) {
		goto t
	}
	goto a0
a1:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto u
a2:
	cg = ag
	goto a3
v:
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	goto u
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	goto v
a4:
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ch == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = d
	goto v
}
func Fn22752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aK, n, aL, aM, b, o, c, j, A, aN, q, aO, B, r, aP, p int32
	var aQ, C, D, E, aR, aS, F, s, G, aT, aU, t, H, I, J, aV int32
	var aW, K, aX, aY, L, N, O, aZ, a0, k, u, P, a1, a2, Q, R int32
	var S, T, i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, d, e, v, a3, f, ai, aj, ak, al, am, l, an, w, ao, x int32
	var ap, aq, ar, as, at, au, a4, y, z, av, aw, g, h, a5, a6, ax int32
	var ay, az, aA, aB, aC, a7, a8, aD, aE, a9, ba, aF, aG, bb, bc, aH int32
	var aI, bd, be, aJ int32
	aK = m.G0
	n = aK - 320
	m.G0 = n
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	o = 0
	for {
		c = o + n
		j = o + aM
		A = 192
		aN = *(*int32)(unsafe.Add(a, uint32(j+A)))
		q = 96
		aO = int32(*(*int16)(unsafe.Add(a, uint32(b+q))))
		B = aN * aO
		r = -64
		aP = *(*int32)(unsafe.Add(a, uint32(j-r)))
		p = 32
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(b+p))))
		C = aP * aQ
		D = (B + C) * 6810
		E = D + C*4209
		aR = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		aS = *(*int32)(unsafe.Add(a, uint32(j)))
		F = 13
		s = aR*aS<<(uint(F)%32) | 1024
		G = 128
		aT = *(*int32)(unsafe.Add(a, uint32(j+G)))
		aU = int32(*(*int16)(unsafe.Add(a, uint32(b-r))))
		t = aT * aU
		H = s + t*9373
		I = E + H
		J = 224
		aV = *(*int32)(unsafe.Add(a, uint32(j+J)))
		aW = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
		K = aV * aW
		aX = *(*int32)(unsafe.Add(a, uint32(j+q)))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		L = aX * aY
		N = K + L
		O = N * 7791
		aZ = *(*int32)(unsafe.Add(a, uint32(j+p)))
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		k = aZ * a0
		u = L - K
		P = 160
		a1 = *(*int32)(unsafe.Add(a, uint32(j+P)))
		a2 = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		Q = a1 * a2
		R = Q << (uint(F) % 32)
		S = u*2531 + R
		T = O + k*11443 + S
		i = 11
		*(*int32)(unsafe.Add(a, uint32(c+288))) = (I - T) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(c))) = (I + T) >> (uint(i) % 32)
		U = D + B*-17828
		V = t*-3580 + s
		W = U + V
		X = N * 4815
		Y = u*-6627 + R
		Z = k*10323 - (X + Y)
		*(*int32)(unsafe.Add(a, uint32(c+256))) = (W - Z) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(c+p))) = (W + Z) >> (uint(i) % 32)
		aa = 2
		ab = (k - (Q + u)) << (uint(aa) % 32)
		ac = (t*-11586 + s) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(c-r))) = ab + ac
		*(*int32)(unsafe.Add(a, uint32(c+J))) = ac - ab
		ad = k*5260 - X + Y
		ae = V - U
		*(*int32)(unsafe.Add(a, uint32(c+q))) = (ad + ae) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(c+A))) = (ae - ad) >> (uint(i) % 32)
		af = k*1812 - O + S
		ag = H - E
		*(*int32)(unsafe.Add(a, uint32(c+G))) = (af + ag) >> (uint(i) % 32)
		*(*int32)(unsafe.Add(a, uint32(c+P))) = (ag - af) >> (uint(i) % 32)
		ah = o + 4
		if ah != p {
			b = b + aa
			o = ah
			continue
		}
		break
		break
	}
	d = aL + 128
	e = n
	v = 0
	for {
		a3 = *(*int32)(unsafe.Add(a, uint32(l3+v)))
		f = a3 + l4
		ai = *(*int32)(unsafe.Add(a, uint32(e+28)))
		aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
		ak = ai + aj
		al = ak * 7791
		am = 4
		l = *(*int32)(unsafe.Add(a, uint32(e+am)))
		an = *(*int32)(unsafe.Add(a, uint32(e+20)))
		w = 13
		ao = an << (uint(w) % 32)
		x = aj - ai
		ap = ao + x*2531
		aq = al + l*11443 + ap
		ar = *(*int32)(unsafe.Add(a, uint32(e+24)))
		as = *(*int32)(unsafe.Add(a, uint32(e+8)))
		at = (ar + as) * 6810
		au = at + as*4209
		a4 = *(*int32)(unsafe.Add(a, uint32(e)))
		y = a4<<(uint(w)%32) + 131072
		z = *(*int32)(unsafe.Add(a, uint32(e+16)))
		av = y + z*9373
		aw = au + av
		g = 18
		h = 1023
		a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aq+aw)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(a5)
		a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aw-aq)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(a6)
		ax = ak * 4815
		ay = x*-6627 + ao
		az = l*10323 - (ax + ay)
		aA = at + ar*-17828
		aB = z*-3580 + y
		aC = aA + aB
		a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(az+aC)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(a7)
		a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aC-az)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(a8)
		aD = (l - (x + an)) << (uint(w) % 32)
		aE = z*-11586 + y
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aD+aE)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(a9)
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aE-aD)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(ba)
		aF = l*5260 - ax + ay
		aG = aB - aA
		bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aF+aG)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(bb)
		bc = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aG-aF)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(bc)
		aH = l*1812 - al + ap
		aI = av - au
		bd = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aH+aI)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(bd)
		be = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(aI-aH)>>(uint(g)%32))&h))))
		*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(be)
		aJ = v + am
		if aJ != 40 {
			e = e + 32
			v = aJ
			continue
		}
		break
		break
	}
	m.G0 = n + 320
	return
}
func Fn22764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aC, l, aD, aE, aF, aG, G, e, f, aH, b, n, g, k, H, aI int32
	var p, aJ, q, aK, o, aL, r, I, J, aM, aN, K, L, aO, s, aP int32
	var N, O, t, P, Q, aQ, aR, u, aS, aT, v, R, aU, aV, w, S int32
	var aW, aX, x, T, U, h, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, c, y, aY, i, z, ah, A, ai, aZ, B, C, aj, ak, a0 int32
	var al, am, an, D, d, E, F, ao, ap, aq, j, a1, a2, ar, as, at int32
	var au, a3, a4, av, aw, ax, ay, a5, a6, az, aA, a7, a8, a9, aB int32
	aC = m.G0
	l = aC - 288
	m.G0 = l
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+124))
	if aF == 8 {
		aG = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if aG == 12 {
			G = 16
		} else {
			G = 1
		}
		e = G
	} else {
		e = 1
	}
	f = aD + 4096
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	for {
		g = n + l
		k = n + aH
		H = 128
		aI = *(*int32)(unsafe.Add(a, uint32(k+H)))
		p = -64
		aJ = int32(*(*int16)(unsafe.Add(a, uint32(b-p))))
		q = aI * (e * aJ)
		aK = *(*int32)(unsafe.Add(a, uint32(k-p)))
		o = 32
		aL = int32(*(*int16)(unsafe.Add(a, uint32(b+o))))
		r = aK * (e * aL)
		I = (q + r) * 10887
		J = q * 2012
		aM = *(*int32)(unsafe.Add(a, uint32(k)))
		aN = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		K = aM*(e<<13*aN) | 2048
		L = 192
		aO = *(*int32)(unsafe.Add(a, uint32(k+L)))
		s = 96
		aP = int32(*(*int16)(unsafe.Add(a, uint32(b+s))))
		N = aO * (e * aP)
		O = 5793
		t = K + N*O
		P = I - J + t
		Q = 160
		aQ = *(*int32)(unsafe.Add(a, uint32(k+Q)))
		aR = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		u = aQ * (e * aR)
		aS = *(*int32)(unsafe.Add(a, uint32(k+o)))
		aT = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		v = aS * (e * aT)
		R = (u + v) * 7447
		aU = *(*int32)(unsafe.Add(a, uint32(k+s)))
		aV = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
		w = aU * (e * -10033 * aV)
		S = 224
		aW = *(*int32)(unsafe.Add(a, uint32(k+S)))
		aX = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
		x = aW * (e * aX)
		T = (x + v) * 3962
		U = R - w + T
		h = 12
		*(*int32)(unsafe.Add(a, uint32(g+256))) = (P - U) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g))) = (P + U) >> (uint(h) % 32)
		V = -11586
		W = N*V + K
		X = r - q
		Y = W + X*O
		Z = (v - (x + u)) * 10033
		*(*int32)(unsafe.Add(a, uint32(g+S))) = (Y - Z) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+o))) = (Z + Y) >> (uint(h) % 32)
		aa = (u - x) * 11409
		ab = w - aa + R
		ac = r * 8875
		ad = ac + (t - I)
		*(*int32)(unsafe.Add(a, uint32(g-p))) = (ab + ad) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+L))) = (ad - ab) >> (uint(h) % 32)
		ae = aa + w + T
		af = t - ac + J
		*(*int32)(unsafe.Add(a, uint32(g+s))) = (ae + af) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+Q))) = (af - ae) >> (uint(h) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+H))) = (W + X*V) >> (uint(h) % 32)
		ag = n + 4
		if ag != o {
			b = b + 2
			n = ag
			continue
		}
		break
		break
	}
	c = l
	y = 0
	for {
		aY = *(*int32)(unsafe.Add(a, uint32(l3+y)))
		i = aY + l4<<1
		z = *(*int32)(unsafe.Add(a, uint32(c+20)))
		ah = 4
		A = *(*int32)(unsafe.Add(a, uint32(c+ah)))
		ai = (z + A) * 7447
		aZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
		B = aZ * -10033
		C = *(*int32)(unsafe.Add(a, uint32(c+28)))
		aj = (C + A) * 3962
		ak = ai - B + aj
		a0 = *(*int32)(unsafe.Add(a, uint32(c)))
		al = a0<<13 + 65536
		am = *(*int32)(unsafe.Add(a, uint32(c+24)))
		an = 5793
		D = al + am*an
		d = 16
		E = *(*int32)(unsafe.Add(a, uint32(c+d)))
		F = *(*int32)(unsafe.Add(a, uint32(c+8)))
		ao = (E + F) * 10887
		ap = E * 2012
		aq = D + (ao - ap)
		j = 32766
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ak+aq)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aq-ak)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+16)) = uint16(a2)
		ar = (A - (z + C)) * 10033
		as = am*-11586 + al
		at = F - E
		au = as + at*an
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ar+au)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(a3)
		a4 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(au-ar)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(a4)
		av = (z - C) * 11409
		aw = B - av + ai
		ax = F * 8875
		ay = ax + (D - ao)
		a5 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aw+ay)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(a5)
		a6 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ay-aw)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(a6)
		az = av + B + aj
		aA = D - ax + ap
		a7 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(az+aA)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(a7)
		a8 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aA-az)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(a8)
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(as+at*2147472062)>>(uint(d)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(a9)
		aB = y + ah
		if aB != 36 {
			c = c + 32
			y = aB
			continue
		}
		break
		break
	}
	m.G0 = l + 288
	return
}
func Fn24447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, c, ay, R, az, aA, A, S, aB, h, B, G, T, U, d int32
	var aC, o, p, aD, aE, V, aF, H, W, C, X, Y, q, r, j, aG int32
	var Z, aa, I, aH, J, K, aI, L, ab, g, ac, ad, ae, i, b, af int32
	var aJ, aK, e, aL, s, aM, ag, aN, aO, aP, aQ, aR, aS, t, aT, ah int32
	var aU, aV, aW, ai, aX, aY, aZ, aj, a0, a1, u, a2, a3, k, a4, a5 int32
	var a6, a7, a8, a9, ak, N, ba, bb, l, bc, al, n, bd, be, bf, bg int32
	var am, bh, bi, bj, an, bk, bl, v, bm, ao, ap, bn, D, aq, ar, E int32
	var as, w, x, F, O, at, y, z, bo, au int32
	var f, av, aw, ax int64
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	if Q == P {
		goto i
	}
	d = Q
j:
	aC = m.G0
	o = aC - 16
	m.G0 = o
	p = *(*int32)(unsafe.Add(a, uint32(d)+376))
	aD = *(*int32)(unsafe.Add(a, uint32(p)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = aE
	V = int32(*(*uint16)(unsafe.Add(a, uint32(p)+240)))
	if V&17 != 0 {
		H = 0
		goto g
	}
	if V&2 != 0 {
		H = p + 242
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)+252))
	H = aF
g:
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = H
	W = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	C = *(*int32)(unsafe.Add(a, uint32(d)+364))
	if C != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+732)) = l1
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	q = l4
m:
	r = *(*int32)(unsafe.Add(a, uint32(d)+736))
	j = *(*int32)(unsafe.Add(a, uint32(d)+732))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if Z < 0 {
		goto n
	}
	aa = Z >> 5
o:
	if r < aa {
		goto p
	}
	au = q
q:
	m.G0 = o + 16
	return au
i:
	c = Fn25472(m, 744)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto h
	}
	if c == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+380))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+380)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+388)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+396)) = f
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+452)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+444)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+436)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+428)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+420)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+412)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+372)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(A)
	S = 40
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23934500
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 380
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = az
	*(*int64)(unsafe.Add(a, uint32(c)+732)) = f
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aB
	h = P
	B = c + 468
s:
	if uint32(h) < 40 {
		goto t
	}
	G = 4480
u:
	if uint32(h) < 19 {
		goto v
	}
	T = G
w:
	*(*int32)(unsafe.Add(a, uint32(B-4))) = (T+h)<<13 | 455
	if h != 66 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = c + 464
	d = c
	goto j
h:
	return 0
r:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = R
	return R
t:
	G = 4430
	goto u
v:
	T = 4352
	goto w
x:
	if uint32(h+1) < 19 {
		goto y
	}
	U = G
z:
	*(*int32)(unsafe.Add(a, uint32(B))) = (U+h)<<13 + 8647
	h = h + 2
	B = B + 8
	goto s
y:
	U = 4352
	goto z
k:
	*(*int32)(unsafe.Add(a, uint32(C)+132)) = 0
	X = int32(*(*uint16)(unsafe.Add(a, uint32(C)+8)))
	if X&1 != 0 {
		goto A
	}
	Y = X & 30
B:
	*(*uint16)(unsafe.Add(a, uint32(C)+8)) = uint16(Y)
	goto l
A:
	Y = 2
	goto B
n:
	aa = aG
	goto o
p:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	aH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if J < I {
		goto C
	}
	K = J >> 5
D:
	if uint32(K) <= uint32(r) {
		i = 65535
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if J&2 != 0 {
		goto E
	}
	L = aI
F:
	ab = L + r<<1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if g&63488 != 55296 {
		i = g
		goto a
	}
	if g&1024 == 0 {
		goto G
	}
	if r <= 0 {
		i = g
		goto a
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if ae&64512 != 55296 {
		i = g
		goto a
	}
	i = g + ae<<10 - 56613888
a:
	b = i
H:
	if uint32(b) < 65536 {
		goto I
	}
	af = 2
J:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+736))
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = af + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+376))
	e = *(*int32)(unsafe.Add(a, uint32(aK)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aL != 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ah != 0 {
		goto L
	}
	if 1114112 <= uint32(b) {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	if a4 <= b {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	if b&2096128 == 55296 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)&8388604)))
	ak = a9 + int32(uint32(b)>>5)&63
P:
	N = 2
	ba = *(*int32)(unsafe.Add(a, uint32(k+ak<<(uint(N)%32)+2176)))
	bb = *(*int32)(unsafe.Add(a, uint32(a8+ba<<(uint(N)%32)+b&31<<(uint(N)%32))))
	l = bb
b:
	if l == 192 {
		goto Q
	}
	ao = d + 380
	ap = l
R:
	Fn24242(m, d, ao, b, ap, 1, o+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if D <= 0 {
		z = q
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = 0
	if D != 1 {
		goto S
	}
	at = ar
	y = q
T:
	ax = *(*int64)(unsafe.Add(a, uint32(aq+at<<3)))
	if ax == 0 {
		z = y
		goto f
	}
	if y <= 30 {
		goto U
	}
V:
	z = y + 1
f:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bo <= 0 {
		q = z
		goto m
	}
	au = z
	goto q
C:
	K = aH
	goto D
E:
	L = j + 6
	goto F
G:
	ac = r + 1
	if ac == K {
		i = g
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(L+ac<<1))))
	if ad&64512 != 56320 {
		i = g
		goto a
	}
	b = g<<10 + ad - 56613888
	goto H
I:
	af = 1
	goto J
K:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) <= 55295 {
		goto W
	}
	if uint32(b) <= 65535 {
		goto X
	}
	if 1114112 <= uint32(b) {
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aP <= b {
		goto Z
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>10)&4194302)+uint32(_consts[110]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>4)&126+aR<<1))))
	t = b&31 + aS<<2
c:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(s+t<<1))))
	l = aT
	goto b
W:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s+int32(uint32(b)>>4)&268435454))))
	t = b&31 + aM<<2
	goto c
X:
	if uint32(b) < 56320 {
		goto aa
	}
	ag = 0
ab:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s+ag+int32(uint32(b)>>4)&268435454))))
	t = b&31 + aN<<2
	goto c
aa:
	ag = 640
	goto ab
Y:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = aO + 128
	goto c
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	t = aQ
	goto c
L:
	if uint32(b) <= 55295 {
		goto ac
	}
	if uint32(b) <= 65535 {
		goto ad
	}
	if 1114111 < uint32(b) {
		u = 128
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aY <= b {
		goto ae
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>10)&4194302)+uint32(_consts[110]))))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(b)>>4)&126+a0<<1))))
	u = b&31 + a1<<2
d:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah+u<<2)))
	l = a2
	goto b
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(aU+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aV<<2
	goto d
ad:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(b) < 56320 {
		goto af
	}
	ai = 0
ag:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW+ai+int32(uint32(b)>>4)&268435454))))
	u = b&31 + aX<<2
	goto d
af:
	ai = 640
	goto ag
ae:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+36))
	u = aZ
	goto d
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	l = a3
	goto b
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+a6<<2-16)))
	l = a7
	goto b
O:
	ak = int32(uint32(b)>>5) + 320
	goto P
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+376))
	al = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	n = *(*int32)(unsafe.Add(a, uint32(al)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(b) <= 55295 {
		goto ah
	}
	if uint32(b) <= 65535 {
		goto ai
	}
	if 1114111 < uint32(b) {
		v = 128
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if bi <= b {
		goto aj
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>10)&4194302)+uint32(_consts[110]))))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)&126+bk<<1))))
	v = b&31 + bl<<2
e:
	bm = *(*int32)(unsafe.Add(a, uint32(bd+v<<2)))
	ao = al
	ap = bm
	goto R
ah:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(be+int32(uint32(b)>>4)&268435454))))
	v = b&31 + bf<<2
	goto e
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(b) < 56320 {
		goto ak
	}
	am = 0
al:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(bg+am+int32(uint32(b)>>4)&268435454))))
	v = b&31 + bh<<2
	goto e
ak:
	am = 640
	goto al
aj:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+36))
	v = bj
	goto e
S:
	E = aq
	as = ar
	w = q
am:
	av = *(*int64)(unsafe.Add(a, uint32(E)))
	if av != 0 {
		goto an
	}
	x = w
ao:
	aw = *(*int64)(unsafe.Add(a, uint32(E+8)))
	if aw != 0 {
		goto ap
	}
	F = x
aq:
	O = as + 2
	if D&2147483646 != O {
		E = E + 16
		as = O
		w = F
		goto am
	}
	if D&1 == 0 {
		z = F
		goto f
	}
	at = O
	y = F
	goto T
an:
	if w <= 30 {
		goto ar
	}
as:
	x = w + 1
	goto ao
ar:
	*(*int64)(unsafe.Add(a, uint32(l3+w<<3))) = av
	goto as
ap:
	if x <= 30 {
		goto at
	}
au:
	F = x + 1
	goto aq
at:
	*(*int64)(unsafe.Add(a, uint32(l3+x<<3))) = aw
	goto au
U:
	*(*int64)(unsafe.Add(a, uint32(l3+y<<3))) = ax
	goto V
}
func Fn25042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, aC, b, v, aD, e, w, aE, aF, c, aG, aH, f, aI, aJ, aK int32
	var W, aL, aM, aN, aO, x, y, z, X, k, A, aP, Y, aQ, Z, aR int32
	var aa, ab, ac, l, B, C, aS, D, E, ad, ae, aT, g, aU, af, ag int32
	var n, ah, o, aV, aW, aX, aY, aZ, F, a0, a1, a2, G, ai, a3, a4 int32
	var a5, a6, a7, a8, aj, a9, ak, ba, bb, bc, H, I, J, p, K, bd int32
	var al, be, am, bf, an, h, q, bg, L, N, ao, ap, bh, bi, O, bj int32
	var bk, bl, r, aq, bm, bn, bo, bp, bq, P, ar, as, at, br, s, au int32
	var bs, bt, bu, bv, Q, R, t, S, bw, av, bx, by, aw, bz, bA, ax int32
	var bB, i, bC, T, U, ay, bD, j, d, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, V int32
	var az, aA, aB int64
	_, _, _, _, _, _, _, _ = aE, aG, aI, aS, a6, bg, bp, bC
	u = 0
	aC = m.G0
	b = aC - 208
	m.G0 = b
	v = -1
	aD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if u < aD {
		V = v
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	w = 40
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 37
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 93
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 149
	*(*uint16)(unsafe.Add(a, uint32(b)+92)) = uint16(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(e)
	az = *(*int64)(unsafe.Add(a, uint32(l3)))
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l1)))
	aE = Fn25464(m, b+28, base.I32_wrap_i64(aB), base.I32_wrap_i64(int64(uint64(aB)>>32)), l4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = b + 84
	aG = Fn25464(m, c, base.I32_wrap_i64(aA), base.I32_wrap_i64(int64(uint64(aA)>>32)), l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = b + 140
	aI = Fn25464(m, f, base.I32_wrap_i64(az), base.I32_wrap_i64(int64(uint64(az)>>32)), l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = -1
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		d = v
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W <= 0 {
		j = 1
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = 0
	y = W
	z = u
	X = u
j:
	k = int32(uint32(x+y) >> 1)
	A = *(*int32)(unsafe.Add(a, uint32(aL+k<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Y = Fn28015(m, aP, aO)
	a = m.M
	if Y == 0 {
		goto k
	}
	l = Y
	B = z
	C = X
l:
	aS = base.B2i32(l < 0)
	if l < 0 {
		goto m
	}
	D = x
n:
	if l < 0 {
		goto o
	}
	E = k
p:
	if D < E {
		x = D
		y = E
		z = B
		X = C
		goto j
	}
	ad = 1
	if C&ad == 0 {
		j = ad
		goto c
	}
	if B&1 == 0 {
		goto d
	}
q:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+205)) = uint8(ao)
	ap = 2
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bi = Fn28015(m, bh, 9205710)
	a = m.M
	if bi == ao {
		j = ap
		goto c
	}
	O = 0
	bj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if O < bj {
		goto r
	}
s:
	r = b + 8
	aq = 9205710
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	bm = Fn28022(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bp = Fn25464(m, f, bn, bo, l4)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	P = b + 24
	ar = b + 207
	as = b + 206
	at = b + 205
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < br {
		goto e
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(s)
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	if au <= s {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(P)+116))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+60))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = au
	R = 0
t:
	t = int32(uint32(Q+R) >> 1)
	S = *(*int32)(unsafe.Add(a, uint32(bv+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	av = Fn28015(m, bw, bu)
	a = m.M
	if av != 0 {
		i = av
		goto f
	}
	bx = 1
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bx)
	by = *(*int32)(unsafe.Add(a, uint32(S)+60))
	aw = Fn28015(m, by, bt)
	a = m.M
	if aw != 0 {
		i = aw
		goto f
	}
	bz = 1
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(S)+116))
	ax = Fn28015(m, bA, bs)
	a = m.M
	if ax != 0 {
		i = ax
		goto f
	}
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bB)
	ay = t
u:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+205)))
	if bD != 0 {
		d = ay
		goto b
	}
	j = ap
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	d = -1
b:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if bE != 0 {
		goto v
	}
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if bH != 0 {
		goto x
	}
i:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bK == 0 {
		V = d
		goto h
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25474(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	V = d
h:
	m.G0 = b + 208
	return V
a:
	return 0
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+60))
	Z = Fn28015(m, aQ, aN)
	a = m.M
	if Z == 0 {
		goto y
	}
	ab = Z
	ac = z
z:
	l = ab
	B = ac
	C = 1
	goto l
y:
	aR = *(*int32)(unsafe.Add(a, uint32(A)+116))
	aa = Fn28015(m, aR, aM)
	a = m.M
	if aa != 0 {
		ab = aa
		ac = 1
		goto z
	}
	d = k
	goto b
m:
	D = k + 1
	goto n
o:
	E = y
	goto p
d:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ae <= 0 {
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	g = ae - 1
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g+aT))))
	if 45 != aU {
		goto C
	}
	ag = g
D:
	n = ag
E:
	if 0 < n {
		goto F
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aZ = Fn28015(m, aY, 8472840)
	a = m.M
	if aZ == 0 {
		goto G
	}
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if F < a0 {
		goto H
	}
I:
	G = b + 16
	ai = 8472840
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a3 = Fn28022(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a6 = Fn25464(m, c, a4, a5, l4)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < a8 {
		d = v
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aj <= 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = 0
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = ak
	I = aj
	J = ak
K:
	p = int32(uint32(H+I) >> 1)
	K = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	al = Fn28015(m, bd, bc)
	a = m.M
	if al != 0 {
		h = al
		q = J
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)+60))
	am = Fn28015(m, be, bb)
	a = m.M
	if am != 0 {
		h = am
		q = J
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)+116))
	an = Fn28015(m, bf, ba)
	a = m.M
	if an != 0 {
		h = an
		q = 1
		goto g
	}
	d = p
	goto b
A:
	n = -1
	goto E
C:
	af = 1
	if 2 <= g+af {
		g = g - af
		goto B
	}
	ag = -1
	goto D
F:
	ah = 0
	if ah < n {
		goto L
	}
	o = ah
M:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if o < aV {
		goto N
	}
O:
	goto J
L:
	o = n
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = o
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(aW+o))) = uint8(aX)
	goto O
G:
	j = 2
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(a1+F))) = uint8(a2)
	goto I
P:
	if q&1 == 0 {
		goto d
	}
	goto q
g:
	bg = base.B2i32(h < 0)
	if h < 0 {
		goto Q
	}
	L = H
R:
	if h < 0 {
		goto S
	}
	N = p
T:
	if L < N {
		H = L
		I = N
		J = q
		goto K
	}
	goto P
Q:
	L = p + 1
	goto R
S:
	N = I
	goto T
r:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bk+O))) = uint8(bl)
	goto s
e:
	ay = -1
	goto u
f:
	bC = base.B2i32(i < 0)
	if i < 0 {
		goto U
	}
	T = R
V:
	if i < 0 {
		goto W
	}
	U = t
X:
	if T < U {
		Q = U
		R = T
		goto t
	}
	goto e
U:
	T = t + 1
	goto V
W:
	U = Q
	goto X
v:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn25474(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto w
x:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25474(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, E, c, F, G, H, I, J, K, L, N, O, P, Q, R, l int32
	var S, n, T, U, V, W, X, Y, Z, aa, o, ab, p, ac, ad, ae int32
	var af, ag, ah, ai, aj, q, ak, r, al, am, an, ao, ap, aq, ar, as int32
	var s, at, t, f, au, av, u, aw, v, ax, ay, az, aA, d, aB, w int32
	var aC, aD, aE, x, g, aF, aG, aH, y, z, aI, aJ, aK, aL, A, B int32
	var aM, aN, aO, aP, i, j, aQ, aR, aS, C, aT, aU, aV, aW, e, k int32
	var aX, b int32
	var D int64
	h = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < F {
		b = h
		goto b
	}
	if l0 != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	b = h
b:
	m.G0 = c + 16
	return b
o:
	H = Fn28015(m, l0, 8971634)
	a = m.M
	if H == 0 {
		goto p
	}
	T = Fn28015(m, l0, 8969432)
	a = m.M
	if T == 0 {
		goto q
	}
	ac = Fn28015(m, l0, 8772328)
	a = m.M
	if ac == 0 {
		goto r
	}
	al = Fn28015(m, l0, 8772296)
	a = m.M
	if al != 0 {
		goto s
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am <= 0 {
		goto t
	}
	t = 0
u:
	f = t
d:
	if f != 0 {
		e = f
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < au {
		b = h
		goto b
	}
s:
	Fn26561(m, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[115]))
	if u == 0 {
		goto v
	}
	v = Fn26443(m, u, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn27846(m, ay)
	a = m.M
	if v != 0 {
		e = v
		goto c
	}
w:
	Fn26192(m, 14, 17503)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aA <= 0 {
		goto x
	}
	g = 0
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aF {
		goto z
	}
	Fn26561(m, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[115]))
	if y != 0 {
		goto A
	}
	z = Fn26433(m, 15831, 15832, 0, l2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[115])) = z
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aJ {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = 16973
	aK = *(*int32)(unsafe.Add(a, _consts[115]))
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = 17504
	aL = *(*int32)(unsafe.Add(a, _consts[115]))
	A = aL
C:
	B = Fn26443(m, A, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if B != 0 {
		goto D
	}
	aP = Fn28022(m, l0)
	a = m.M
	i = aP + 1
	j = Fn25472(m, i)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if j != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
B:
	aR = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn27846(m, aR)
	a = m.M
	Fn25531(m, c+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	b = 0
	goto b
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 0 {
		goto o
	}
	goto n
c:
	k = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k < aX {
		b = k
		goto b
	}
	switch l1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
		b = k
		goto b
	}
p:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if I <= 0 {
		goto J
	}
	n = 0
K:
	f = n
	goto d
J:
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	if J == 2 {
		goto e
	}
	K = Fn26563(m, 25708484)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto e
	}
	N = Fn25688(m, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = N
	Fn26192(m, 15, 17567)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[113])) = Q
	Fn26564(m, 25708484)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	S = *(*int32)(unsafe.Add(a, _consts[114]))
	n = S
	goto K
e:
	l = *(*int32)(unsafe.Add(a, _consts[113]))
	if l <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	goto f
a:
	return 0
q:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U <= 0 {
		goto L
	}
	p = 0
M:
	f = p
	goto d
L:
	V = *(*int32)(unsafe.Add(a, _consts[117]))
	if V == 2 {
		goto g
	}
	W = Fn26563(m, 25708156)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto g
	}
	Fn25527(m, 8969432, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[118])) = Z
	Fn26564(m, 25708156)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	ab = *(*int32)(unsafe.Add(a, _consts[119]))
	p = ab
	goto M
g:
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if o <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	goto h
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ad <= 0 {
		goto N
	}
	r = 0
O:
	f = r
	goto d
N:
	ae = *(*int32)(unsafe.Add(a, _consts[120]))
	if ae == 2 {
		goto i
	}
	af = Fn26563(m, 25708164)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto i
	}
	Fn25527(m, 8772328, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[121])) = ai
	Fn26564(m, 25708164)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
j:
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	r = ak
	goto O
i:
	q = *(*int32)(unsafe.Add(a, _consts[121]))
	if q <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto j
t:
	an = *(*int32)(unsafe.Add(a, _consts[123]))
	if an == 2 {
		goto k
	}
	ao = Fn26563(m, 25708172)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto k
	}
	Fn25527(m, 8772296, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[124])) = ar
	Fn26564(m, 25708172)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
l:
	at = *(*int32)(unsafe.Add(a, _consts[125]))
	t = at
	goto u
k:
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	if s <= 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	goto l
v:
	aw = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn27846(m, aw)
	a = m.M
	goto w
x:
	d = Fn25472(m, 64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if d == 0 {
		goto P
	}
	D = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = D
	w = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(d))) = 23951572
	Fn25526(m, d, l0, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn25687(m, d, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	x = aD
Q:
	g = x
	goto y
P:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	x = 0
	goto Q
z:
	Fn25531(m, c+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	b = 0
	goto b
E:
	if i != 0 {
		goto R
	}
S:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	aT = *(*int32)(unsafe.Add(a, _consts[115]))
	Fn26445(m, aT, j, g, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn27846(m, aV)
	a = m.M
	Fn25531(m, c+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if g == 0 {
		b = C
		goto b
	}
	e = g
	goto c
A:
	A = y
	goto C
D:
	aN = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn27846(m, aN)
	a = m.M
	Fn25531(m, c+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = B
	goto c
R:
	base.MemoryCopy(m, j, l0, i)
	goto S
I:
	b = e + 32
	goto b
H:
	b = e + 24
	goto b
G:
	b = e + 16
	goto b
F:
	b = e + 4
	goto b
}
func Fn25724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, u, aO, v, aP, aQ, f, w, g, T, aR, aS, U, aT, n, V int32
	var W, h, aU, aV, x, aW, X, aX, Y, Z, F, aa, ab, aY, G, ac int32
	var ad, aZ, ae, a0, af, a1, H, a2, y, c, z, A, a3, a4, o, a5 int32
	var a6, a7, a8, a9, p, q, ag, ba, d, B, i, ah, bb, bc, ai, bd int32
	var r, aj, ak, s, be, bf, C, bg, al, bh, am, an, I, ao, ap, bi int32
	var J, aq, ar, bj, as, bk, at, bl, au, av, K, bm, L, j, N, O int32
	var bn, aw, e, bo, bp, bq, br, bs, bt, bu, bv, t, D, bw, ax, P int32
	var k, bx, ay, Q, az, by, aA, bz, bA, aB, aC, bB, bC, bD, bE, bF int32
	var aD, R, bG, E, bH, aE, aF, bI, bJ, bK, bL, bM, l, bN, bO, aG int32
	var aH, aI, aJ, S, aK, aL, aM, aN, bP, bQ int32
	_, _, _, _, _, _ = bC, bE, bI, bL, bN, bP
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
	aO = m.G0
	v = aO - 80
	m.G0 = v
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	if aP == aQ {
		goto q
	}
	if l2 == l1 {
		p = l1
		goto b
	}
	f = l1
g:
	w = f + 2
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if g&63488 != 55296 {
		goto r
	}
	U = 0
	if base.B2i32(g&1024 == U)&base.B2i32(l2 != w) == U {
		goto s
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if V&64512 != 56320 {
		H = n
		goto h
	}
	W = f + 4
	h = g<<10 + V - 56613888
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aU <= h {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if aW != 0 {
		goto u
	}
	X = 2040
v:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(x+h>>14<<1+X))))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(x+int32(uint32(h)>>8)&62+aX<<1))))
	Z = Y & 65535
	F = int32(uint32(h) >> 4)
	aa = F & 31
	if 0 <= Y {
		goto w
	}
	G = 1
	ac = 2
	ad = x + Z&32767<<(uint(G)%32) + F&24<<(uint(G)%32) + int32(uint32(aa)>>(uint(ac)%32))&6
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	ae = F & 7 << (uint(G) % 32)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(ad+ae)+2)))
	af = aZ<<(uint(ae+ac)%32)&196608 | a0
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = af + h&15
	c = W
	z = h
	A = a1
d:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(z) < uint32(a3) {
		p = f
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(a4+y<<1))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(o) < uint32(a5) {
		p = f
		goto b
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(a6) <= uint32(o) {
		goto y
	}
z:
	if o&1 != 0 {
		goto A
	}
	if l2 != c {
		f = c
		goto g
	}
	p = c
b:
	q = p
e:
	if q == l1 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	d = ba
i:
	if d == ag {
		t = d
		goto c
	}
	B = d - 2
	i = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if i&63488 != 55296 {
		goto C
	}
	if i&1024 != 0 {
		goto D
	}
	ai = 0
E:
	if ai == 0 {
		goto F
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aj = d - 4
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if ak&64512 != 55296 {
		K = r
		goto j
	}
	s = i + ak<<10 - 56613888
	be = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if be <= s {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+22)))
	if bg != 0 {
		goto H
	}
	al = 2040
I:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(C+s>>14<<1+al))))
	am = int32(*(*int16)(unsafe.Add(a, uint32(C+int32(uint32(s)>>8)&62+bh<<1))))
	an = am & 65535
	I = int32(uint32(s) >> 4)
	ao = I & 31
	if 0 <= am {
		goto J
	}
	J = 1
	aq = 2
	ar = C + an&32767<<(uint(J)%32) + I&24<<(uint(J)%32) + int32(uint32(ao)>>(uint(aq)%32))&6
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	as = I & 7 << (uint(J) % 32)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(ar+as)+2)))
	at = bj<<(uint(as+aq)%32)&196608 | bk
K:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = bl
	av = at + s&15
L:
	L = au
	j = aj
	N = s
	O = av
k:
	bn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aw = 1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(bn+O<<(uint(aw)%32)))))
	if e&aw == 0 {
		goto f
	}
	if u == 0 {
		t = d
		goto c
	}
	if e == 1 {
		t = d
		goto c
	}
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(e) < uint32(bo) {
		goto l
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bp) <= uint32(e) {
		goto l
	}
	if 3 <= uint32(e&6) {
		goto f
	}
	t = d
c:
	D = t
m:
	bw = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	ax = bw - D
	P = ax >> 1
	k = Fn26701(m, v+16, D, P)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ax < ay-Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = Q
	aA = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aA)+4)))
	if bA&2 != 0 {
		goto N
	}
	aB = bz
O:
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = aB
	aC = Q
P:
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = aC
	bB = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+24)) = uint8(bB)
	bC = Fn26720(m, l4, k)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn26695(m, k, l1, 0, (q-l1)>>1)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	R = base.I32_extend16_s(aD)
	if aD&17 != 0 {
		E = 0
		goto n
	}
	if R&2 != 0 {
		E = k + 6
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E = bG
n:
	bH = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if R < 0 {
		goto Q
	}
	aE = R >> 5
R:
	aF = 1
	bI = Fn25762(m, b, E, E+aE<<(uint(aF)%32), u, aF, l5, l6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l6)))
	bL = Fn26714(m, k)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if 0 < bK {
		goto o
	}
	l = q
p:
	if l3 != 0 {
		goto S
	}
	if l2 != 0 {
		goto T
	}
	aG = 0
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if aH == aG {
		aL = l
		goto U
	}
	aI = l
	aJ = aH
V:
	if aJ == 0 {
		goto W
	}
	S = aI + 2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if aK != aG {
		aI = S
		aJ = aK
		goto V
	}
	aL = S
U:
	aM = aL
X:
	aN = aM
Y:
	bP = Fn25743(m, l5, l, aN, l6)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
o:
	m.G0 = v + 80
	return
q:
	l = l1
	goto p
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR+int32(uint32(g)>>5)&2046))))
	y = aS + g&63
	c = w
	z = g
	A = T
	goto d
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	y = a2 - 1
	c = w
	z = g
	A = H
	goto d
s:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = aT
	goto h
t:
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y = aV - 2
	c = W
	z = h
	A = n
	goto d
u:
	X = 128
	goto v
w:
	ab = 1
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(x+aa<<(uint(ab)%32)+Z<<(uint(ab)%32)))))
	af = aY
	goto x
y:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(o) < uint32(a7) {
		p = f
		goto b
	}
	goto z
A:
	if u == 0 {
		q = c
		goto e
	}
	if o == 1 {
		q = c
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+o&65534))))
	if uint32(a9) < 512 {
		q = c
		goto e
	}
	if l2 != c {
		f = c
		goto g
	}
	p = c
	goto b
B:
	l = l1
	goto p
C:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb+int32(uint32(i)>>5)&2046))))
	L = ah
	j = B
	N = i
	O = bc + i&63
	goto k
j:
	bm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = K
	j = B
	N = i
	O = bm - 1
	goto k
D:
	ai = base.B2i32(B != ag)
	goto E
F:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	K = bd
	goto j
G:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	au = r
	av = bf - 2
	goto L
H:
	al = 128
	goto I
J:
	ap = 1
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(C+ao<<(uint(ap)%32)+an<<(uint(ap)%32)))))
	at = bi
	goto K
f:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(N) < uint32(bs) {
		D = j
		goto m
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if uint32(e) < uint32(bt) {
		D = j
		goto m
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+22)))
	if uint32(e) < uint32(bu) {
		d = j
		goto i
	}
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	if uint32(bv) <= uint32(e) {
		d = j
		goto i
	}
	t = j
	goto c
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+e&65534))))
	if uint32(br) < 512 {
		t = d
		goto c
	}
	goto f
a:
	return
M:
	az = ay - P<<1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = az
	by = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = by + P
	aC = az
	goto P
N:
	aB = 29
	goto O
Q:
	aE = bH
	goto R
S:
	bN = Fn25762(m, b, l, l2, u, 1, l5, l6)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto o
T:
	aN = l2
	goto Y
W:
	aM = 0
	goto X
}
func Fn26027(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, h, E, F, G, H int32
	var I, J, K, i, L, N, O, P, Q, R, S, d, T, U, V, W int32
	var j, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var k, al, am, an, ao, ap, aq, ar, l, as, at, au, av, aw, ax, ay int32
	var az, n, aA, o, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, f, p int32
	var aL, aM, q, aN, aO, aP, aQ, aR, aS, aT, r, aU, aV, s, t, c int32
	var g, aW, aX, aY, aZ, a0 int64
	_, _, _, _, _, _, _, _, _ = z, B, J, R, ac, aq, ax, aE, aL
	u = m.G0
	b = u - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	v = *(*int32)(unsafe.Add(a, _consts[126]))
	if v == 2 {
		goto d
	}
	w = Fn26563(m, 25709072)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto d
	}
	Fn26192(m, 0, 17804)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25708920
	g = 0
	*(*int64)(unsafe.Add(a, _consts[127])) = g
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(A)
	*(*int64)(unsafe.Add(a, _consts[129])) = 4294967321
	*(*int64)(unsafe.Add(a, _consts[130])) = g
	*(*int64)(unsafe.Add(a, _consts[131])) = g
	*(*int64)(unsafe.Add(a, _consts[132])) = 4785074604081152
	*(*int32)(unsafe.Add(a, _consts[133])) = 25708972
	*(*int32)(unsafe.Add(a, _consts[134])) = 24309088
	*(*int32)(unsafe.Add(a, _consts[135])) = 24309032
	B = Fn26648(m, 25708920)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 1
	*(*uint8)(unsafe.Add(a, _consts[136])) = uint8(D)
	h = Fn25472(m, 152)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = 0
g:
	i = Fn25472(m, 152)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = 0
i:
	d = Fn26851(m, 0, 8454427, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if U <= 0 {
		goto j
	}
k:
	if d != 0 {
		goto l
	}
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[139])) = aR
	Fn26564(m, 25709072)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aT <= 0 {
		goto e
	}
	c = 25708920
c:
	m.G0 = b + 128
	return c
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[140])))
	if s != 0 {
		goto n
	}
	t = 25708920
o:
	c = t
	goto c
d:
	r = 25708920
	aU = *(*int32)(unsafe.Add(a, _consts[139]))
	if 0 < aU {
		c = r
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aV {
		c = r
		goto c
	}
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 54
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24043952
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	aW = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn26754(m, b+56, b+40)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn26674(m, h, b+56, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = H
	J = Fn26714(m, b+56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 18
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24044062
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	aX = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn26754(m, b+56, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26674(m, i, b+56, b+48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = P
	R = Fn26714(m, b+56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24044248
	Fn26857(m, d, 8798256, b+52, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < W {
		goto b
	}
	j = Fn25472(m, 152)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 47
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24044100
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	aY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aY
	Fn26754(m, b+56, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Fn26674(m, j, b+56, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26714(m, b+56)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ae <= 0 {
		goto q
	}
	aN = Fn26607(m, e)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn24939(m, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	goto k
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < Y {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 7
	goto b
q:
	af = *(*int32)(unsafe.Add(a, _consts[141]))
	Fn26627(m, e, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[142])) = e
	ah = Fn26029(m, 3, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = ah
	aj = Fn26029(m, 5, 6)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = aj
	k = Fn25472(m, 152)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if k != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = 0
s:
	l = Fn25472(m, 152)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if l != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = 0
u:
	az = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < az {
		goto b
	}
	n = Fn25472(m, 152)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if n == 0 {
		goto v
	}
	o = Fn23722(m, b+56, 24044220)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26674(m, n, o, b+48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = aC
	aE = Fn26714(m, o)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
w:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 < aG {
		goto b
	}
	aH = Fn26030(m, 9)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = aH
	aJ = Fn26030(m, 10)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = aJ
	f = -100
x:
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	if p != 0 {
		goto y
	}
z:
	q = f + 4
	if q != 0 {
		f = q
		goto x
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24044196
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	Fn26754(m, b+56, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn26674(m, k, b+56, b+48)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = ao
	aq = Fn26714(m, b+56)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 24044204
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+60)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 24309316
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	Fn26754(m, b+56, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26674(m, l, b+56, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = av
	ax = Fn26714(m, b+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[147])) = 0
	goto w
y:
	aL = Fn26648(m, p)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto z
l:
	Fn26834(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto m
n:
	t = s
	goto o
}
func Fn26316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, aq, ar, as, v, e, at, Q, j, R, S, T, U, H, b int32
	var c, d, w, h, l, n, f, V, au, W, av, aw, ax, I, X, g int32
	var x, k, B, C, ay, i, az, Y, aA, J, Z, y, aa, ab, ac, aB int32
	var aC, K, aD, ad, aE, aF, ae, af, ag, L, N, ah, ai, z, D, o int32
	var aG, aH, aj, aI, A, E, ak, aJ, al, aK, am, aL, O, P, an, ao int32
	var ap, p, q, r, s, t, u int32
	_ = ay
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = m.G0
	v = as - 16
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+56))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(R) < uint32(j) {
		goto i
	}
	S = F
j:
	if S != 0 {
		goto k
	}
	T = F
	U = 0
l:
	H = U
	b = R
	c = aq
	d = T
	w = Q
	h = ar
	l = F
d:
	if H == 0 {
		goto m
	}
	if uint32(G) <= uint32(h) {
		goto e
	}
	if w&1024 != 0 {
		goto f
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if X&64512 != 56320 {
		goto f
	}
	g = w<<10 + X - 56613888
	x = h + 2
	k = l + 1
g:
	B = 3
	C = j - b
	ay = base.B2i32(B < C)
	if B < C {
		goto n
	}
	i = v + 12
o:
	if 65535 < g {
		goto p
	}
	J = 2
	Z = int32(uint32(g)>>12) | -32
	y = v + 14
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(Z)
	aa = J + i
	ab = 63
	ac = 128
	aB = g&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(aB)
	aC = int32(uint32(g)>>6)&ab | ac
	*(*uint8)(unsafe.Add(a, uint32(aa-1))) = uint8(aC)
	if b != i {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	ai = J + 1
	if 65536 <= g {
		goto s
	}
t:
	p = b + ai
	q = c + ai<<2
	r = k
	s = g
	t = x
	u = k
a:
	H = 0
	b = p
	c = q
	d = r
	w = s
	h = t
	l = u
	goto d
i:
	S = Q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	T = -1
	U = 1
	goto l
p:
	if B < C {
		goto u
	}
	Y = v + 12
v:
	aA = int32(uint32(g)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(aA)
	J = B
	Z = int32(uint32(g)>>18) | -16
	y = v + 15
	goto q
b:
	if uint32(G) <= uint32(h) {
		goto c
	}
	if uint32(b) < uint32(j) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < az {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	return
e:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = w
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	goto e
m:
	if uint32(G) <= uint32(h) {
		goto b
	}
	if uint32(j) <= uint32(b) {
		goto b
	}
	n = h + 2
	f = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(f) <= 127 {
		goto w
	}
	if uint32(f) <= 2047 {
		goto x
	}
	I = d + 1
	if at == 24294588 {
		g = f
		x = n
		k = I
		goto g
	}
	if f&63488 != 55296 {
		g = f
		x = n
		k = I
		goto g
	}
	H = 1
	w = f
	h = n
	l = I
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	V = 1
	p = b + V
	q = c + 4
	r = d + V
	s = f
	t = n
	u = l
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	au = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(au)
	W = b + 1
	if !(uint32(W) < uint32(j)) {
		aw = f&63 | 128
		*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(aw)
		ax = 1
		*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(ax)
		*(*int32)(unsafe.Add(a, uint32(l1))) = 15
		p = W
		q = c + 4
		r = d
		s = f
		t = n
		u = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	av = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(av)
	p = b + 2
	q = c + 8
	r = d + 1
	s = f
	t = n
	u = l
	goto a
n:
	i = b
	goto o
u:
	Y = b
	goto v
h:
	p = ao
	q = ap
	r = k
	s = g
	t = x
	u = k
	goto a
y:
	z = L
	D = N
	o = ah
z:
	if uint32(z) < uint32(j) {
		goto A
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aI = aj + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aI)
	*(*uint8)(unsafe.Add(a, uint32(aj+K))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	A = z
	E = D
B:
	if uint32(j) <= uint32(A) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	am = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(o+am))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aL)
	O = A + am
	P = E + 4
D:
	an = o + 2
	if uint32(an) <= uint32(y) {
		z = O
		D = P
		o = an
		goto z
	}
	ao = O
	ap = P
	goto h
r:
	if uint32(y) < uint32(i) {
		goto E
	}
	K = e + 76
	if (i+y)&1 != 0 {
		goto F
	}
	if uint32(j) <= uint32(b) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aF)
	ae = c + 4
	af = b + 1
H:
	if 3 < C {
		goto I
	}
	ag = v + 12
J:
	L = af
	N = ae
	ah = ag + 1
K:
	if i != y {
		goto y
	}
	ao = L
	ap = N
	goto h
E:
	p = b
	q = c
	r = k
	s = g
	t = x
	u = k
	goto a
F:
	L = b
	N = c
	ah = i
	goto K
G:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aE = ad + 1
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(ad+K))) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ae = c
	af = b
	goto H
I:
	ag = b
	goto J
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aG)
	A = z + 1
	E = D + 4
	goto B
C:
	ak = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(o+ak))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(e)+63)))
	aK = al + ak
	*(*uint8)(unsafe.Add(a, uint32(e)+63)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(al+K))) = uint8(aJ)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	O = A
	P = E
	goto D
}
func Fn26391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aZ, b, a0, a1, X, a2, a3, g, h, Y, Z, aa, ab, ac, ad int32
	var o, ae, y, a4, z, af, ag, p, A, B, a5, C, D, ah, a6, ai int32
	var aj, E, ak, al, am, an, a7, a8, a9, ba, ao, bb, q, bc, ap, bd int32
	var aq, ar, as, be, F, G, at, au, r, bf, bg, bh, bi, av, bj, H int32
	var I, aw, bk, s, ax, J, ay, bl, i, az, aA, aB, aC, K, bm, bn int32
	var bo, bp, n, bq, aD, br, L, N, O, d, bs, bt, bu, bv, bw, bx int32
	var by, P, Q, aE, R, aF, aG, aH, aI, bz, S, bA, T, bB, aJ, j int32
	var U, aK, t, e, bC, bD, k, aL, aM, bE, aN, aO, bF, aP, bG, bH int32
	var aQ, bI, bJ, bK, bL, aR, u, V, aS, aT, W, v, aU, bM, f, aV int32
	var aW, aX, aY, l, bN, bO, bP, w, bQ, bR, bS, x int32
	var bT int64
	c = 0
	aZ = m.G0
	b = aZ - 192
	m.G0 = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if c < a0 {
		x = c
		goto e
	}
	if 0 <= l2 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	x = c
e:
	m.G0 = b + 192
	return x
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8412208
	bT = *(*int64)(unsafe.Add(a, uint32(b)+124))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Fn26494(m, b+132, l0, b, b+188)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < a2 {
		goto f
	}
	if X != 3 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = a3
	h = 3
l:
	if h < 0 {
		goto t
	}
	if h == 0 {
		af = 1
		goto u
	}
	Z = 1
	aa = h - Z
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ac = g + Z
	if ab == 0 {
		g = ac
		h = aa
		goto l
	}
	ad = ac
	o = ab
	ae = aa
v:
	y = 0
	if base.I32_extend8_s(o) < y {
		z = y
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>3)&28)+uint32(_consts[151])))
	if int32(uint32(a4)>>(uint(o)%32))&1 != 0 {
		g = ad
		h = ae
		goto l
	}
	z = y
m:
	af = z
u:
	if af == 0 {
		goto f
	}
	if 4 <= uint32(l2) {
		goto w
	}
x:
	E = 3
	if l3 == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		goto g
	}
	if E < l2 {
		goto y
	}
	if l2 == E {
		goto z
	}
	am = 15
A:
	an = am
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = an
g:
	w = E
n:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if bQ == 0 {
		x = w
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn25474(m, bR)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	x = w
	goto e
r:
	if l1 != 0 {
		goto k
	}
	if l2 == 0 {
		goto k
	}
	goto s
a:
	return 0
f:
	Fn25639(m, b - -64, l0, 0, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a8 {
		l = c
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn26561(m, 25709572)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[152]))
	Fn26192(m, 13, 18032)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ao != 0 {
		goto C
	}
D:
	bd = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn27846(m, bd)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ar = 95
	as = Fn28014(m, aq, ar)
	a = m.M
	be = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if be == ar {
		goto E
	}
	F = 0
F:
	if F != 0 {
		goto G
	}
H:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bi != 0 {
		goto I
	}
	av = 2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	aL = av
	aM = c
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = 95
	aO = Fn28014(m, bE, aN)
	a = m.M
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bF == aN {
		goto K
	}
	aP = 0
L:
	if aP == 0 {
		u = aL
		V = aM
		goto h
	}
	Fn26505(m, b+8, l0, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = -128
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = Fn26391(m, bH, l1, l2, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bJ == 0 {
		l = aQ
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, bK)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	l = aQ
b:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if bN == 0 {
		w = l
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25474(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	w = l
	goto n
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if Y == 0 {
		z = 1
		goto m
	}
	ad = g + 1
	o = Y
	ae = h
	goto v
w:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ag != 0 {
		goto M
	}
N:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	C = a5
	D = l1
	ah = 3
O:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a6)
	ai = 1
	aj = ah - ai
	if aj != 0 {
		C = C + ai
		D = D + 2
		ah = aj
		goto O
	}
	goto x
M:
	p = ag
P:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((A-97)&255) < 26 {
		goto Q
	}
	B = A
R:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(B)
	if B&255 != 0 {
		p = p + 1
		goto P
	}
	goto N
Q:
	B = A - 32
	goto R
y:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+6))) = uint16(al)
	if ak == -124 {
		an = al
		goto B
	}
	goto g
z:
	am = -124
	goto A
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if 0 < aS {
		f = W
		goto p
	}
	if l2 <= W {
		f = W
		goto p
	}
	v = 0
S:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+v))))
	*(*uint16)(unsafe.Add(a, uint32(l1+v))) = uint16(aU)
	if aU != 0 {
		v = v + 2
		goto S
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	f = bM
p:
	if l3 == 0 {
		goto c
	}
	if f < 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aV {
		goto c
	}
	if f < l2 {
		goto T
	}
	if l2 == f {
		goto U
	}
	aX = 15
V:
	aY = aX
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aY
c:
	l = f
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = u
	aS = u
	aT = V
	goto o
X:
	if k != 0 {
		u = k
		V = e
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aR != 0 {
		aS = aR
		aT = e
		goto o
	}
	u = k
	V = e
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	K = Fn26872(m, 8582081, 24299584, b+188)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26859(m, K, 24299601, K, b+188)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n = Fn26859(m, K, bp, bn, b+188)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < aD {
		t = aD
		e = c
		goto i
	}
	if n == 0 {
		goto Y
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)+108))
	L = br
Z:
	if L <= 0 {
		j = c
		goto j
	}
	N = 0
	O = c
aa:
	d = Fn26846(m, n, N, 0, b+188)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	bu = Fn26861(m, d, 8615612, 0, b+8)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < bw {
		goto ab
	}
	P = bu
	Q = 24299404
ac:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if R == 0 {
		goto ad
	}
	aF = 2
	if aE == R {
		P = P + aF
		Q = Q + aF
		goto ac
	}
ad:
	aG = R - aE
	if O != 0 {
		goto ae
	}
	aH = 1
af:
	if aH == 0 {
		T = O
		goto q
	}
	aI = Fn26861(m, d, 8894451, b+120, b+188)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if aG == 0 {
		T = aI
		goto q
	}
	S = aI
ag:
	if d == 0 {
		j = S
		goto j
	}
	Fn26834(m, d)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = S
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < U {
		t = U
		e = j
		goto i
	}
	if j != 0 {
		t = U
		e = j
		goto i
	}
	aK = 2
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aK
	t = aK
	e = 0
i:
	if n != 0 {
		goto ah
	}
	k = t
ai:
	if k <= 0 {
		goto X
	}
	aL = k
	aM = e
	goto J
aj:
	bj = *(*int32)(unsafe.Add(a, _consts[153]))
	Fn27846(m, bj)
	a = m.M
	H = q + 4
	I = 0
ak:
	aw = I + 2
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(H+I))))
	if bk != 0 {
		I = aw
		goto ak
	}
	if (aw-2)>>1 < l2 {
		goto al
	}
am:
	J = 0
an:
	ay = J + 2
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(H+J))))
	if bl != 0 {
		J = ay
		goto an
	}
	i = (ay - 2) >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if l3 == 0 {
		goto d
	}
	if i < 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < az {
		goto d
	}
	if i < l2 {
		goto ao
	}
	if l2 == i {
		goto ap
	}
	aB = 15
aq:
	aC = aB
ar:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aC
d:
	l = i
	goto b
C:
	q = ao
as:
	bc = Fn28015(m, a9, q+12)
	a = m.M
	if bc == 0 {
		goto aj
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap != 0 {
		q = ap
		goto as
	}
	goto D
E:
	F = as
	goto F
G:
	G = b - -64
	at = F - aq
	au = 0
	if au < at {
		goto at
	}
	r = au
au:
	bf = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if r < bf {
		goto av
	}
aw:
	goto H
at:
	r = at
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = r
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(bg+r))) = uint8(bh)
	goto aw
al:
	s = 0
ax:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(H+s))))
	*(*uint16)(unsafe.Add(a, uint32(l1+s))) = uint16(ax)
	if ax != 0 {
		s = s + 2
		goto ax
	}
	goto am
ao:
	aA = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+i<<1))) = uint16(aA)
	if az == -124 {
		aC = aA
		goto ar
	}
	goto d
ap:
	aB = -124
	goto aq
Y:
	L = 0
	goto Z
ay:
	j = T
	goto j
q:
	if d != 0 {
		goto az
	}
aA:
	aJ = N + 1
	if L != aJ {
		N = aJ
		O = T
		goto aa
	}
	goto ay
ab:
	bx = Fn26861(m, d, 8894451, b+120, b+188)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	S = bx
	goto ag
ae:
	aH = aG
	goto af
az:
	Fn26834(m, d)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto aA
ah:
	Fn26834(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	k = bD
	goto ai
K:
	aP = aO
	goto L
T:
	aW = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+f<<1))) = uint16(aW)
	if aV == -124 {
		aY = aW
		goto W
	}
	goto c
U:
	aX = -124
	goto V
}
func Fn26711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, at, c, D, t, f, u, b, au, E, F, r, av, v, aw, ax int32
	var i, ay, j, az, aA, G, w, x, H, aB, I, aC, l, d, k, y int32
	var z, s, J, K, g, L, N, O, n, P, aD, Q, R, S, aE, aF int32
	var aG, T, U, o, aH, V, aI, aJ, W, aK, aL, X, Y, Z, aM, aN int32
	var aO, aP, aa, aQ, aR, ab, aS, aT, h, aU, ac, p, ad, ae, af, ag int32
	var aV, aW, aX, aY, q, ah, ai, aj, ak, al, am, an, ao, A, ap, aq int32
	var ar, as, aZ, B, a0, e int32
	_, _ = aI, aS
	C = 0
	at = m.G0
	c = at - 80
	m.G0 = c
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if D&17 != 0 {
		e = l0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_extend16_s(D)
	u = f >> 5
	if f < 0 {
		goto n
	}
	b = u
o:
	if l5 != 0 {
		goto p
	}
	if f&8 == 0 {
		goto q
	}
	if l1 == 0 {
		goto r
	}
	if 0 <= l1 {
		goto s
	}
	if b <= l2 {
		B = C
		goto f
	}
	j = C
e:
	if j == b {
		goto t
	}
	if l3 == 0 {
		goto u
	}
	w = l3 + l4<<1
	if 0 <= l5 {
		l = w
		d = l5
		k = f
		y = t
		z = u
		goto g
	}
	x = 0
v:
	H = x + 2
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(w+x))))
	if aB != 0 {
		x = H
		goto v
	}
	I = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = w
	d = (H - 2) >> 1
	k = I
	y = aC
	z = I >> 5
g:
	if k < 0 {
		goto w
	}
	s = z
x:
	if j < s {
		goto y
	}
	J = s
z:
	K = 0
	if K <= j {
		goto A
	}
	g = K
B:
	L = s - g
	if l2 < L {
		goto C
	}
	N = L
D:
	O = 0
	if O <= l2 {
		goto E
	}
	n = O
F:
	P = b - n
	if P^2147483647 < d {
		goto G
	}
	T = l0 + 6
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto H
	}
	o = U
I:
	if k&25 != 0 {
		goto c
	}
	if k&4 != 0 {
		goto J
	}
	V = 1
K:
	if V == 0 {
		goto c
	}
	if uint32(l+d<<1) <= uint32(o) {
		goto c
	}
	if uint32(o+b<<1) <= uint32(l) {
		goto c
	}
	aI = Fn26701(m, c+16, l, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if W&1 != 0 {
		goto L
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W&2 != 0 {
		goto M
	}
	aa = aP
N:
	aQ = Fn26711(m, l0, g, n, aa, 0, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	ab = aQ
O:
	aS = Fn26714(m, c+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	e = ab
a:
	m.G0 = c + 80
	return e
n:
	b = t
	goto o
f:
	a0 = f&14 | B<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	e = l0
	goto a
p:
	j = l1
	goto e
q:
	j = l1
	goto e
r:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 < b {
		goto P
	}
	E = b
Q:
	F = 0
	if F <= l2 {
		goto R
	}
	r = F
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au - r
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = av + r<<1
	v = b - r
	if v <= 1023 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	ax = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ax)
	e = l0
	goto a
P:
	E = l2
	goto Q
R:
	r = E
	goto S
T:
	aw = f&14 | v<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aw)
	e = l0
	goto a
s:
	if l1 < b {
		goto U
	}
	i = b
V:
	if l2 < b-i {
		j = i
		goto e
	}
	if i <= 1023 {
		B = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	ay = f | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	e = l0
	goto a
U:
	i = l1
	goto V
t:
	az = Fn26695(m, l0, l3, l4, l5)
	a = m.M
	aA = m.ExcPending
	if aA == 0 {
		e = az
		goto a
	}
b:
	return 0
u:
	G = 0
	l = G
	d = G
	k = f
	y = t
	z = u
	goto g
w:
	s = y
	goto x
y:
	J = j
	goto z
A:
	g = J
	goto B
C:
	N = l2
	goto D
E:
	n = N
	goto F
G:
	if k&4 == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aD - 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R - S
	if R != S {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, aE-4)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
h:
	aG = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	e = l0
	goto a
H:
	o = T
	goto I
c:
	h = P + d
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aU&2 == 0 {
		p = o
		goto i
	}
	if h < 30 {
		p = o
		goto i
	}
	if b <= 0 {
		goto j
	}
	ac = b << 1
	if ac == 0 {
		goto j
	}
	base.MemoryCopy(m, c+16, o, ac)
j:
	p = c + 16
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ad = 2147483637
	ae = h>>2 + 128
	if ad-h < ae {
		goto W
	}
	af = ae + h
X:
	ag = 0
	aV = Fn26702(m, l0, h, af, ag, c+12, ag)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV == 0 {
		e = l0
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aY&2 != 0 {
		goto Y
	}
	q = aX
Z:
	if p != q {
		goto aa
	}
	if d == n {
		goto d
	}
	ak = g + n
	al = b - ak
	if al <= 0 {
		goto d
	}
	am = ak
	an = al
ab:
	ao = an << 1
	if ao == 0 {
		goto d
	}
	A = 1
	base.MemoryCopy(m, q+g<<(uint(A)%32)+d<<(uint(A)%32), p+am<<(uint(A)%32), ao)
d:
	if d <= 0 {
		goto k
	}
	ap = d << 1
	if ap == 0 {
		goto k
	}
	base.MemoryCopy(m, q+g<<1, l, ap)
k:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if h <= 1023 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	ar = aq | -32
ad:
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == 0 {
		e = l0
		goto a
	}
	Fn25474(m, as)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	e = l0
	goto a
J:
	aH = *(*int32)(unsafe.Add(a, uint32(U-4)))
	V = base.B2i32(aH == 1)
	goto K
L:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aK&4 == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = aL - 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y - Z
	if Y != Z {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25474(m, aM-4)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
l:
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aO)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	ab = l0
	goto O
M:
	aa = c + 22
	goto N
W:
	af = ad
	goto X
Y:
	q = T
	goto Z
aa:
	if g <= 0 {
		goto m
	}
	ah = g << 1
	if ah == 0 {
		goto m
	}
	base.MemoryCopy(m, q, p, ah)
m:
	ai = g + n
	aj = b - ai
	if 0 < aj {
		am = ai
		an = aj
		goto ab
	}
	goto d
ac:
	ar = aq&31 | h<<5
	goto ad
}
func Fn27761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int64 {
	a := m.M
	var f, G, n, H, I, ap, aq, J, o, ar, as, at, e, au, K, L int64
	var N, av, O, P, p, Q, R, aw, c int64
	var ax, d, S, ay, g, T, az, aA, U, q, V, aB, aC, j, r, aD int32
	var aE, W, X, Y, aF, aG, Z, aH, h, aa, aI, aJ, ab, aK, aL, aM int32
	var s, aN, aO, aP, aQ, t, aR, i, ac, aS, aT, ad, b, aU, aV, aW int32
	var aX, ae, u, k, af, aY, v, aZ, w, a0, x, a1, y, a2, z, a3 int32
	var A, a4, B, a5, a6, ag, a7, a8, a9, C, D, ba, bb, bc, l, E int32
	var bd, ah, ai, be, aj, F, ak, al, bf, bg, am, an, bh, ao, bi, bj int32
	var bk, bl int32
	f = 0
	ax = m.G0
	d = ax - 80
	m.G0 = d
	switch l4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		c = f
		goto a
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	case 14:
		goto m
	}
	aw = Fn27710(m, l0, l2, l3, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	c = aw
a:
	m.G0 = d + 80
	return c
l:
	if l1 == 0 {
		c = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = Fn28022(m, am)
	a = m.M
	if an != 0 {
		goto n
	}
o:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn28045(m, bh)
	a = m.M
	ao = l1 + 28
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Fn28045(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn27759(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	Fn28045(m, l1)
	a = m.M
	c = f
	goto a
k:
	al = l1 + 28
	if 8 <= uint64(l3) {
		goto p
	}
	R = -1
q:
	c = R
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = -1
	ai = 16
	*(*int64)(unsafe.Add(a, uint32(d+ai))) = 85899345925
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869187
	*(*int64)(unsafe.Add(a, uint32(d))) = 8589934593
	be = m.G0
	aj = be - ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = d
	F = d
	p = int64(1) << (uint(base.I64_extend_i32_u(int32(0))) % 64)
r:
	ak = F + 4
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	Q = int64(*(*int32)(unsafe.Add(a, uint32(F))))
	if 0 <= Q {
		F = ak
		p = p | int64(1)<<(uint(Q)%64)
		goto r
	}
	c = p
	goto a
j:
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(l2)+54)) = uint16(bd)
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = N | 128
	if N&8 == 0 {
		c = f
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ah == 258 {
		goto s
	}
	O = -28
t:
	if ah == 257 {
		goto u
	}
	P = O
v:
	*(*int64)(unsafe.Add(a, uint32(l2)+32)) = av + P
	c = f
	goto a
i:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	J = ap - aq
	if uint64(l3) < uint64(J) {
		goto w
	}
	o = J
x:
	if o == 0 {
		goto y
	}
	e = Fn27718(m, l0, l2, o)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if e < 0 {
		goto z
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = au + e
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	aW = Fn15558(m, aV, l2, base.I32_wrap_i64(e))
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 1 {
		l = 0
		goto d
	}
	if e == 0 {
		l = 1
		goto d
	}
	ae = b + 24
	u = b + 8
	k = l2
	K = e
A:
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if af == 16 {
		goto B
	}
	C = af
C:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C + D
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(C+ae))))
	bc = ba ^ bb
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bc)
	L = K - 1
	if L != 0 {
		k = k + D
		K = L
		goto A
	}
	l = D
d:
	if l != 0 {
		c = e
		goto a
	}
	E = l1 + 28
	if E != 0 {
		goto D
	}
E:
	c = -1
	goto a
h:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if S == 258 {
		goto F
	}
	G = 18
G:
	if S == 257 {
		goto H
	}
	n = G
I:
	H = Fn27718(m, l0, d+48, n)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	if H < 0 {
		goto J
	}
	if H != n {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = Fn28022(m, V)
	a = m.M
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	j = l1 + 28
	r = Fn27757(m, V, base.I64_extend_i32_u(aB), d+48, aC, d+38, j)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = r
	if r != 0 {
		goto L
	}
M:
	c = -1
	goto a
F:
	G = 14
	goto G
H:
	n = 10
	goto I
b:
	return 0
J:
	g = l1 + 28
	if l0 == 0 {
		goto N
	}
	T = Fn27692(m, l0)
	a = m.M
	if g == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = aA
O:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
e:
	c = -1
	goto a
N:
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 18
	U = 0
	goto O
K:
	q = l1 + 28
	if q != 0 {
		goto P
	}
Q:
	c = -1
	goto a
P:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 17
	goto Q
R:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = I
	c = I
	goto a
L:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+38)))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if W == 258 {
		goto S
	}
	X = 16
T:
	if W == 257 {
		goto U
	}
	Y = X
V:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(d+48+Y))))
	if aE == aF {
		goto R
	}
	Fn27759(m, r)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = Z
	if j != 0 {
		goto W
	}
X:
	goto M
S:
	X = 12
	goto T
U:
	Y = 8
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(j))) = 27
	goto X
w:
	o = l3
	goto x
y:
	ar = Fn27718(m, l0, d+38, 10)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if ar <= 9 {
		goto Y
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aL = Fn27758(m, aK, d+48)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aL == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn27759(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d+46))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+56)))
	as = *(*int64)(unsafe.Add(a, uint32(d)+38))
	at = *(*int64)(unsafe.Add(a, uint32(d)+48))
	if base.I64_extend_i32_u(aP^aQ)&65535|(as^at) != 0 {
		goto aa
	}
	c = 0
	goto a
Y:
	h = l1 + 28
	if l0 == 0 {
		goto ab
	}
	aa = Fn27692(m, l0)
	a = m.M
	if h == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aJ
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ab
f:
	c = -1
	goto a
ab:
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	ab = 0
	goto ac
Z:
	s = l1 + 28
	if s != 0 {
		goto ad
	}
ae:
	c = -1
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 20
	goto ae
aa:
	t = l1 + 28
	if t != 0 {
		goto af
	}
ag:
	c = -1
	goto a
af:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = 7
	goto ag
z:
	i = l1 + 28
	if l0 == 0 {
		goto ah
	}
	ac = Fn27692(m, l0)
	a = m.M
	if i == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = aT
ai:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
g:
	c = -1
	goto a
ah:
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 18
	ad = 0
	goto ai
B:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = aY + 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(v)
	if v&255 == v {
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	w = aZ + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(w)
	if w&255 == w {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	x = a0 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(x)
	if x&255 == x {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	y = a1 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(y)
	if y&255 == y {
		goto c
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	z = a2 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	if z&255 == z {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	A = a3 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(A)
	if A&255 == A {
		goto c
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	B = a4 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(B)
	if B&255 == B {
		goto c
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	a6 = a5 + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(a6)
c:
	ag = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = Fn27755(m, a7, u, ae)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 == 0 {
		l = ag
		goto d
	}
	C = ag
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = 20
	goto E
s:
	O = -24
	goto t
u:
	P = -20
	goto v
p:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bg
	R = 8
	goto q
n:
	base.MemoryFill(m, am, int32(0), an)
	goto o
}
