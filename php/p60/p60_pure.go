//go:build !arm64 && !amd64

package p60

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p59"
	"unsafe"
)

func Fn468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c3, b, S, c4, T, c5, B, bd, aq, w, U, c6, be, c7, ar int32
	var as, bf, bg, bh, V, bi, W, bj, c8, c9, bk, da, bl, db, bm, dc int32
	var dd, de, bn, X, O, C, at, bo, bp, x, Y, df, bq, dg, au, av int32
	var br, bs, bt, Z, bu, aa, bv, dh, di, bw, bx, by, dj, bz, dk, dl int32
	var dm, dn, D, y, aw, bA, do, dp, dq, dr, bB, bC, ds, E, ax, ay int32
	var dt, du, bD, dv, dw, bE, bF, bG, dx, az, bH, bI, dy, dz, dA, r int32
	var F, j, dB, bJ, dC, bK, bL, P, dD, aA, dE, bM, ab, dF, dG, dH int32
	var bN, dI, bO, bP, dJ, G, bQ, dK, ac, dL, dM, bR, dN, aB, dO, ad int32
	var bS, dP, aC, dQ, bT, aD, dR, d, k, dS, bU, dT, dU, dV, bV, s int32
	var dW, dX, aE, dY, dZ, d0, d1, d2, bW, d3, d4, d5, bX, d6, d7, aF int32
	var d8, aG, d9, aH, ea, c, eb, ec, aI, ed, ee, ef, bY, ae, eg, aJ int32
	var e, bZ, eh, af, t, ag, ah, b0, b1, aK, b2, b3, ei, aL, aM, aN int32
	var b4, b5, ej, aO, b6, b7, b8, b9, ai, ca, ek, cb, cc, z, el, em int32
	var aP, en, cd, ce, aQ, aR, aS, eo, ep, cf, eq, er, aT, aU, cg, ch int32
	var es, et, H, ci, I, aj, cj, eu, ck, ev, aV, ew, ex, ey, cl, ez int32
	var aW, eA, eB, cm, cn, co, eC, eD, eE, cp, eF, J, eG, eH, cq, eI int32
	var eJ, ak, eK, eL, cr, eM, cs, ct, eN, cu, eO, Q, cv, aX, cw, aY int32
	var aZ, cx, cy, eP, eQ, eR, cz, eS, eT, a0, eU, eV, cA, a1, cB, eW int32
	var cC, cD, eX, K, cE, eY, al, eZ, e0, cF, e1, h, e2, a2, e3, e4 int32
	var cG, a3, cH, e5, cI, cJ, e6, L, cK, e7, am, e8, e9, cL, fa, fb int32
	var fc, fd, fe, ff, fg, fh, cM, fi, cN, cO, fj, N, cP, fk, an, fl int32
	var fm, cQ, fn, a4, fo, fp, cR, a5, fq, fr, u, cS, a6, fs, ft, fu int32
	var fv, fw, fx, fy, a7, fz, fA, cT, fB, v, fC, cU, fD, a8, R, ao int32
	var fE, fF, fG, ap, fH, fI, cV, fJ, fK, fL, fM, fN, fO, cW, a9, fP int32
	var cX, fQ, f, fR, fS, fT, fU, fV, cY, cZ, c0, l, i, g, n, o int32
	var fW, fX, fY, fZ, f0, p int32
	var A, ba, bb, c1, bc, c2 int64
	_, _, _ = en, eK, fT
	q = 0
	c3 = m.G0
	b = c3 - 352
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = q
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S&-4 != 4 {
		goto E
	}
	B = l0 + 48
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bd == 8 {
		goto F
	}
	bk = bd
G:
	if bk&255 == 6 {
		goto H
	}
	bl = Fn9547(m, B, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if bl != 0 {
		bn = bl
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	if bm == 0 {
		goto I
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	Fn9530(m, 5, 1, dd+16, 0, B)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	p = b
c:
	m.G0 = p + 352
	return
E:
	Fn9529(m, 4, 7)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	T = 0
	Fn9530(m, 1, T, T, T, T)
	a = m.M
	c5 = m.ExcPending
	if c5 == 0 {
		p = b
		goto c
	}
a:
	return
g:
	C = l0 - -64
	at = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bo == 8 {
		goto J
	}
	bw = bo
K:
	bx = bw & 255
	if bx != 6 {
		goto L
	}
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	D = at
	y = dn
h:
	aw = l0 + 96
	bA = 4
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if do == bA {
		goto M
	}
	dq = Fn9553(m, aw, b+348, 4)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	if dq != 0 {
		goto p
	}
	bE = aw
	bF = bA
N:
	bG = 0
	Fn9530(m, 9, bF, bG, bG, bE)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	p = b
	goto c
o:
	X = 0
	O = bn
	goto g
F:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if w == 0 {
		X = aq
		O = q
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if U == w {
		X = aq
		O = q
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if c6&1 != 0 {
		goto O
	}
	bh = U
P:
	V = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = base.B2i32(V == w)
	if V == w {
		W = bi
		goto i
	}
	if V != 0 {
		bh = V
		goto P
	}
	W = bi
i:
	bj = W
Q:
	if bj != 0 {
		goto R
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	bk = c9
	goto G
O:
	be = *(*int32)(unsafe.Add(a, uint32(U)+272))
	if be == 0 {
		goto S
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+288))
	ar = c7
	as = be - 1
T:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	bg = base.B2i32(bf == w)
	if bf == w {
		W = bg
		goto i
	}
	if as != 0 {
		ar = ar + 4
		as = as - 1
		goto T
	}
	W = bg
	goto i
S:
	bj = 0
	goto Q
R:
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	X = c8
	O = q
	goto g
H:
	da = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = da
	goto o
I:
	Fn9530(m, 9, 1, 0, 34, B)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	p = b
	goto c
q:
	D = bp
	y = 0
	goto h
J:
	bp = *(*int32)(unsafe.Add(a, uint32(C)))
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if x == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if Y == x {
		goto q
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if df&1 != 0 {
		goto U
	}
	bt = Y
V:
	Z = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	bu = base.B2i32(Z == x)
	if Z == x {
		aa = bu
		goto j
	}
	if Z != 0 {
		bt = Z
		goto V
	}
	aa = bu
j:
	bv = aa
W:
	if bv != 0 {
		goto X
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	bw = di
	goto K
U:
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+272))
	if bq == 0 {
		goto Y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(Y)+288))
	au = dg
	av = bq - 1
Z:
	br = *(*int32)(unsafe.Add(a, uint32(au)))
	bs = base.B2i32(br == x)
	if br == x {
		aa = bs
		goto j
	}
	if av != 0 {
		au = au + 4
		av = av - 1
		goto Z
	}
	aa = bs
	goto j
Y:
	bv = 0
	goto W
X:
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	D = dh
	y = 0
	goto h
L:
	if bx == 1 {
		goto aa
	}
	by = Fn9547(m, C, 2)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if by != 0 {
		D = at
		y = by
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, _consts[1]))
	if bz == 0 {
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Fn9530(m, 6, 2, dl+16, 0, C)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	p = b
	goto c
aa:
	D = at
	y = 0
	goto h
ab:
	Fn9530(m, 9, 2, 0, 35, C)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = b
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	j = Fn530(m, X, O)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if j == 0 {
		goto ac
	}
	bK = l0 + 80
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	bL = D | y
	if bL != 0 {
		goto ad
	}
	ad = 0
	bS = Fn531(m, bK, ad, 9357320, ad, 3)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if bS != 0 {
		d = ad
		k = bS
		goto r
	}
	aC = ad
ae:
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if dQ == 0 {
		goto af
	}
	bT = aC
ag:
	cY = 0
	cZ = bT
ah:
	c0 = 0
	l = cY
	i = b
	g = cZ
	n = c0
	o = c0
d:
	Fn15665(m, n)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	Fn15665(m, o)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if O != 0 {
		goto ai
	}
s:
	if y == 0 {
		goto k
	}
	if g == 0 {
		goto k
	}
	if l == g {
		goto k
	}
	Fn17095(m, g)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
k:
	Fn519(m, i+280)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	p = i
	goto c
t:
	if S != 7 {
		r = ax
		F = E
		goto e
	}
	az = l0 + 144
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+152)))
	if bH != 6 {
		goto aj
	}
	dA = *(*int32)(unsafe.Add(a, uint32(az)))
	r = dA
	F = E
	goto e
p:
	if S == 4 {
		goto ak
	}
	bB = l0 + 112
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if bC == 7 {
		goto al
	}
	if bC != 1 {
		goto am
	}
	E = 0
an:
	ax = 0
	if uint32(S) < 6 {
		r = ax
		F = E
		goto e
	}
	ay = l0 + 128
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if dt == 4 {
		goto ao
	}
	bD = 6
	dv = Fn9553(m, ay, b+344, bD)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if dv != 0 {
		goto t
	}
	bE = ay
	bF = bD
	goto N
M:
	dp = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dp
	goto p
ak:
	r = 0
	F = q
	goto e
al:
	E = bB
	goto an
am:
	Fn9530(m, 9, 5, 0, 7, bB)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	p = b
	goto c
ao:
	du = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = du
	goto t
aj:
	if bH == 1 {
		r = ax
		F = E
		goto e
	}
	bI = Fn9547(m, az, 7)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if bI != 0 {
		r = bI
		F = E
		goto e
	}
	Fn9530(m, 9, 7, 0, 5, az)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	p = b
	goto c
ac:
	bJ = 0
	Fn8929(m, bJ, 2, 8898715, bJ)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	p = b
	goto c
r:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if 24856 <= uint32(dS) {
		goto ap
	}
	dU = Fn518(m, b+280, F)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == -1 {
		goto aq
	}
	s = Fn16938(m, j)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if s == 0 {
		goto ar
	}
	dZ = Fn16942(m, j)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ != 0 {
		goto as
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+36))
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	bX = 0
	d6 = Fn14651(m, 23567192, j+28, d4, j, d5, s, bX, bX)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	aF = d6
at:
	if aF < 0 {
		goto au
	}
	if aF == 0 {
		goto av
	}
	c = Fn14198(m, 23567732)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if c == 0 {
		goto aw
	}
	ee = Fn16943(m, c)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if ee == 0 {
		f = d
		goto b
	}
	if r != 0 {
		goto ax
	}
	cu = c + 4
	ba = int64(*(*int32)(unsafe.Add(a, uint32(b)+344)))
	eO = m.G0
	Q = eO - 16
	m.G0 = Q
	if 0 <= ba {
		goto ay
	}
	cw = 8
	bc = 0 - ba
az:
	aY = cw - 1
	*(*uint8)(unsafe.Add(a, uint32(aY+(Q+8)))) = uint8(bc)
	c2 = int64(uint64(bc) >> 8)
	if c2 != 0 {
		cw = aY
		bc = c2
		goto az
	}
	aZ = aY
	cx = 258
aA:
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = cx
	cy = 8
	eP = Fn14148(m, cu, Q+cy+aZ, cy-aZ)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	m.G0 = Q + 16
	if eP != 0 {
		goto u
	}
	Fn446(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cz = 0
	Fn8929(m, cz, 2, 8618077, cz)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	f = d
b:
	Fn17095(m, c)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	l = c
	i = b
	g = f
	n = k
	o = s
	goto d
af:
	aD = 0
	Fn8929(m, aD, 2, 9189609, aD)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cY = aD
	cZ = aC
	goto ah
ad:
	P = Fn521(m, D, y, 2)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if P == 0 {
		goto aB
	}
	bM = 0
	ab = Fn531(m, bK, bM, 9357320, bM, 3)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if ab == 0 {
		aC = P
		goto ae
	}
	dG = Fn16903(m, P, ab)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if dG != 0 {
		d = P
		k = ab
		goto r
	}
	bN = Fn15016(m)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if bN != 0 {
		goto aC
	}
aD:
	aB = 0
	Fn8929(m, aB, 2, 8449761, aB)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	l = aB
	i = b
	g = P
	n = ab
	o = 0
	goto d
aB:
	aA = 0
	Fn8929(m, aA, 2, 8898850, aA)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bT = aA
	goto ag
aC:
	bO = *(*int32)(unsafe.Add(a, _consts[3]))
	if bO == 0 {
		goto aE
	}
	G = bO
aF:
	bQ = bN
aG:
	dK = *(*int32)(unsafe.Add(a, uint32(G)+64))
	ac = base.I32_rem_s(dK+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = ac
	dL = *(*int32)(unsafe.Add(a, uint32(G)+68))
	if dL == ac {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(G+ac<<2))) = bQ
	bR = Fn15016(m)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if bR != 0 {
		bQ = bR
		goto aG
	}
	goto aD
aE:
	bP = Fn9519(m, 1, 72)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = bP
	G = bP
	goto aF
aH:
	dM = base.I32_rem_s(base.I32_extend8_s(ac+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(G)+68)) = dM
	goto aI
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = 24855
	bU = 0
	Fn8929(m, bU, 2, 8890457, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	l = bU
	i = b
	g = d
	n = k
	o = 0
	goto d
aq:
	bV = 0
	l = bV
	i = b
	g = d
	n = k
	o = bV
	goto d
ar:
	Fn446(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aE = 0
	Fn8929(m, aE, 2, 8409905, aE)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	l = aE
	i = b
	g = d
	n = k
	o = 0
	goto d
as:
	Fn15026(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn15027(m, 8982816, 49, 8419060)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bW = 0
	Fn15028(m, 11, 145, bW, bW)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aF = -1
	goto at
au:
	Fn446(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aG = 0
	Fn8929(m, aG, 2, 8528821, aG)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	l = aG
	i = b
	g = d
	n = k
	o = s
	goto d
av:
	aH = 0
	Fn8929(m, aH, 2, 8444666, aH)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	l = aH
	i = b
	g = d
	n = k
	o = s
	goto d
aw:
	Fn446(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aI = 0
	Fn8929(m, aI, 2, 8397147, aI)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	l = aI
	i = b
	g = d
	n = k
	o = s
	goto d
aJ:
	fS = *(*int32)(unsafe.Add(a, _consts[1]))
	fT = Fn9574(m, l1, fS)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(fV-8))) = c
	l = c
	i = b
	g = h
	n = k
	o = s
	goto d
u:
	eT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a0 = 0
	if c == a0 {
		a1 = a0
		goto v
	}
	eU = Fn17056(m, c+40, eT)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		a1 = a0
		goto v
	}
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cA
	a1 = cA
v:
	if a1 == 0 {
		goto aK
	}
	if bL != 0 {
		goto aL
	}
	h = c
aM:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	a2 = 0
	if c == a2 {
		a3 = a2
		goto w
	}
	e3 = Fn17056(m, c+28, e2)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	if e3 == 0 {
		a3 = a2
		goto w
	}
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cG
	a3 = cG
w:
	if a3 == 0 {
		goto aN
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fc = Fn16985(m, fb, 0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		goto aO
	}
aP:
	cM = Fn15016(m)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	if cM == 0 {
		f = h
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, _consts[3]))
	if cN == 0 {
		goto aQ
	}
	N = cN
aR:
	cP = cM
aS:
	fk = *(*int32)(unsafe.Add(a, uint32(N)+64))
	an = base.I32_rem_s(fk+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(N)+64)) = an
	fl = *(*int32)(unsafe.Add(a, uint32(N)+68))
	if fl == an {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(N+an<<2))) = cP
	cQ = Fn15016(m)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	if cQ != 0 {
		cP = cQ
		goto aS
	}
	f = h
	goto b
ax:
	bY = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if 200 < uint32(bY) {
		goto aV
	}
	ae = Fn14356(m, r+16, bY)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ae != 0 {
		goto aW
	}
	cr = 8926067
aX:
	Fn446(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cs = cr
aY:
	ct = 0
	Fn8929(m, ct, 2, cs, ct)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	f = d
	goto b
aV:
	cs = 8750943
	goto aY
aW:
	aJ = c + 4
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 2
	e = b + 16
	bZ = Fn14313(m, ae, e, 256)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if bZ <= 0 {
		J = 0
		goto f
	}
	af = bZ
	t = q
	ag = q
	ah = q
	b0 = q
aZ:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(af+e-1))))
	if b1 == 10 {
		goto a0
	}
	aL = af
	aM = b1
a1:
	if aM&255 == 13 {
		goto a2
	}
	aO = aL
	b6 = aM
a3:
	b7 = 0
	b8 = b6 & 255
	if b8 == 92 {
		goto a4
	}
	b9 = b7
a5:
	ai = b7
a6:
	ca = int32(*(*int8)(unsafe.Add(a, uint32(ai+e))))
	if uint32(ca) <= 127 {
		goto a7
	}
	cb = 0
a8:
	if cb == 0 {
		z = ai
		goto a9
	}
	cc = ai + 1
	if aO != cc {
		ai = cc
		goto a6
	}
	z = aO
a9:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(el)
	if z < 2 {
		goto ba
	}
	if b0 != 0 {
		aQ = z
		aR = e
		goto x
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if em != 48 {
		aQ = z
		aR = e
		goto x
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	en = base.B2i32(aP == 48)
	if aP == 48 {
		goto bb
	}
	cd = z
bc:
	if aP == 48 {
		goto bd
	}
	ce = 0
be:
	aQ = cd
	aR = e + ce
x:
	aS = aQ + b9
	if aS&1 != 0 {
		goto bf
	}
	aT = aS >> 1
	aU = aT + ag
	if aU <= ah {
		goto bg
	}
	cg = aS + ag
	ch = Fn15909(m, t, ah, cg, 8977012, 108)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	if ch != 0 {
		H = ch
		ci = cg
		goto y
	}
	Fn15908(m, t, 8977012, 110)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ak = 0
l:
	eK = Fn14297(m, ae)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if ak != 0 {
		goto u
	}
	cr = 8618105
	goto aX
f:
	Fn15026(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn15027(m, 8977012, 137, 9061434)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cq = 0
	Fn15028(m, 13, 150, cq, cq)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15908(m, J, 8977012, 138)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ak = 0
	goto l
z:
	Fn15026(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn15027(m, 8977012, 120, 9061434)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cp = 0
	Fn15028(m, 13, 141, cp, cp)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	J = H
	goto f
bh:
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aU
	ak = 1
	goto l
a0:
	aK = af - 1
	b2 = e + aK
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if aK != b3 {
		ei = int32(*(*uint8)(unsafe.Add(a, uint32(b2-1))))
		aL = aK
		aM = ei
		goto a1
	}
	J = t
	goto f
a2:
	aN = aL - 1
	b4 = e + aN
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b4))) = uint8(b5)
	if aN != b5 {
		ej = int32(*(*uint8)(unsafe.Add(a, uint32(b4-1))))
		aO = aN
		b6 = ej
		goto a3
	}
	J = t
	goto f
a4:
	b9 = -1
	goto a5
a7:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[4]))))
	cb = base.B2i32(16&ek != 0)
	goto a8
ba:
	J = t
	goto f
bb:
	cd = z - 2
	goto bc
bd:
	ce = 2
	goto be
bf:
	Fn15026(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn15027(m, 8977012, 102, 9061434)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cf = 0
	Fn15028(m, 13, 145, cf, cf)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn15908(m, t, 8977012, 103)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ak = 0
	goto l
y:
	if 0 < aT {
		goto bi
	}
bj:
	if b8 == 92 {
		goto bk
	}
	goto bh
bg:
	H = t
	ci = ah
	goto y
bi:
	I = H + ag
	aj = aR
	cj = aT
bl:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ck = (eu - 48) & 255
	if uint32(ck) <= 54 {
		goto bm
	}
	aV = -1
bn:
	if aV < 0 {
		goto z
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ex = ew<<4 | aV
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aj+1))))
	cl = (ey - 48) & 255
	if uint32(cl) <= 54 {
		goto bo
	}
	aW = -1
bp:
	if aW < 0 {
		goto z
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	eB = eA<<4 | aW
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(eB)
	cm = 1
	cn = cj - cm
	if cn != 0 {
		I = I + cm
		aj = aj + 2
		cj = cn
		goto bl
	}
	goto bj
bm:
	ev = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[5])))
	aV = ev
	goto bn
bo:
	ez = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[5])))
	aW = ez
	goto bp
bk:
	co = Fn14313(m, ae, e, 256)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if 0 < co {
		af = co
		t = H
		ag = aU
		ah = ci
		b0 = 1
		goto aZ
	}
	J = H
	goto f
ay:
	cv = 8
	bb = ba
bq:
	aX = cv - 1
	*(*uint8)(unsafe.Add(a, uint32(aX+(Q+8)))) = uint8(bb)
	c1 = int64(uint64(bb) >> 8)
	if c1 != 0 {
		cv = aX
		bb = c1
		goto bq
	}
	aZ = aX
	cx = 2
	goto aA
aK:
	cB = Fn15016(m)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if cB == 0 {
		f = d
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	if cC == 0 {
		goto br
	}
	K = cC
bs:
	cE = cB
bt:
	eY = *(*int32)(unsafe.Add(a, uint32(K)+64))
	al = base.I32_rem_s(eY+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = al
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+68))
	if eZ == al {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(K+al<<2))) = cE
	cF = Fn15016(m)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if cF != 0 {
		cE = cF
		goto bt
	}
	f = d
	goto b
br:
	cD = Fn9519(m, 1, 72)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cD
	K = cD
	goto bs
bu:
	e0 = base.I32_rem_s(base.I32_extend8_s(al+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(K)+68)) = e0
	goto bv
aL:
	h = d
	goto aM
aN:
	cH = Fn15016(m)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if cH == 0 {
		f = h
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, _consts[3]))
	if cI == 0 {
		goto bw
	}
	L = cI
bx:
	cK = cH
by:
	e7 = *(*int32)(unsafe.Add(a, uint32(L)+64))
	am = base.I32_rem_s(e7+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(L)+64)) = am
	e8 = *(*int32)(unsafe.Add(a, uint32(L)+68))
	if e8 == am {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(L+am<<2))) = cK
	cL = Fn15016(m)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	if cL != 0 {
		cK = cL
		goto by
	}
	f = h
	goto b
bw:
	cJ = Fn9519(m, 1, 72)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cJ
	L = cJ
	goto bx
bz:
	e9 = base.I32_rem_s(base.I32_extend8_s(am+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(L)+68)) = e9
	goto bA
bB:
	a4 = 0
	if c == a4 {
		a5 = a4
		goto A
	}
	fo = Fn17071(m, c+44, s)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	if fo == 0 {
		a5 = a4
		goto A
	}
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cR
	a5 = cR
A:
	if a5 == 0 {
		goto bC
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if fr == 0 {
		goto B
	}
	u = b + 16
	if u != 0 {
		goto bD
	}
bE:
	a6 = b + 16
	fs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if a6 != 0 {
		goto bF
	}
bG:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+308))
	fv = Fn16603(m, ft, b+16, fu, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto B
	}
	Fn446(m)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	f = h
	goto b
aO:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+348))
	fg = Fn16985(m, fe, ff*86400)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg != 0 {
		goto bB
	}
	goto aP
aQ:
	cO = Fn9519(m, 1, 72)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = cO
	N = cO
	goto aR
aT:
	fm = base.I32_rem_s(base.I32_extend8_s(an+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(N)+68)) = fm
	goto aU
bC:
	Fn446(m)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	f = h
	goto b
B:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+292))
	a7 = 0
	if c == a7 {
		goto bH
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if v == 0 {
		goto m
	}
	if v == 0 {
		goto bI
	}
	fC = *(*int32)(unsafe.Add(a, uint32(v)))
	cU = fC
bJ:
	if cU <= 0 {
		goto m
	}
	if v == 0 {
		goto bK
	}
	fD = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = fD
bL:
	if 0 < a8 {
		goto bM
	}
bN:
	fJ = Fn16943(m, c)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	if fJ != 0 {
		goto m
	}
	a9 = 0
C:
	if a9 != 0 {
		goto aJ
	}
	Fn446(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cX = 0
	Fn8929(m, cX, 2, 8478357, cX)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	f = h
	goto b
bD:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = cS
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cS
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(a6)+24)) = fs
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 25510864
	goto bG
bH:
	Fn15026(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn15027(m, 8982816, 99, 8677458)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cT = 0
	Fn15028(m, 11, 786690, cT, cT)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	a9 = 0
	goto C
D:
	a9 = cW
	goto C
m:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1
	fL = *(*int32)(unsafe.Add(a, uint32(c)+216))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	fN = Fn14648(m, 23567464, c+20, c+72, c+80, c, k, fy, fL, fM)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	cW = fN
	goto D
bI:
	cU = -1
	goto bJ
bK:
	a8 = -1
	goto bL
bM:
	R = a7
bO:
	ao = 0
	if v == ao {
		ap = ao
		goto n
	}
	if R < 0 {
		ap = ao
		goto n
	}
	fE = *(*int32)(unsafe.Add(a, uint32(v)))
	if fE <= R {
		ap = ao
		goto n
	}
	fF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF+R<<2)))
	ap = fG
n:
	fH = Fn16754(m, ap, 0)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	if fH != 0 {
		cW = a7
		goto D
	}
	cV = R + 1
	if a8 != cV {
		R = cV
		goto bO
	}
	goto bN
ai:
	Fn17088(m, j)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn1740(m *base.Module, l0 int32) {
	return
}
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, a3, b, C, a4, a5, a6, D, a7, a8, a9, E, g, F, G, H int32
	var ba, I, J, K, bb, L, N, n, O, bc, e, P, bd, Q, be, bf int32
	var bg, bh, o, p, q, bi, bj, bk, R, S, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, r, T, bw, k, bx, s, U, by, bz, bA, bB int32
	var V, bC, bD, bE, bF, bG, bH, bI, W, bJ, bK, X, Y, Z, bL, bM int32
	var bN, bO, bP, bQ, t, bR, bS, u, bT, bU, bV, bW, bX, h, bY, bZ int32
	var aa, ab, ac, ad, f, b0, b1, v, ae, b2, b3, af, ag, b4, b5, b6 int32
	var b7, b8, ah, b9, ca, cb, cc, cd, ce, ai, cf, cg, ch, ci, aj, cj int32
	var ck, cl, cm, cn, co, cp, ak, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, al, cD, cE, am, an, ao, ap, cF, cG, cH, cI, cJ int32
	var cK, cL, aq, cM, cN, cO, cP, cQ, cR, cS, cT, ar, cU, cV, cW, cX int32
	var w, cY, as, cZ, c0, c1, c2, c3, l, at, i, x, c4, c5, au, c6 int32
	var av, c7, aw, c8, ax, c9, da, db, dc, dd, de, df, dg, dh, di, ay int32
	var dj, dk, dl, dm, dn, do, dp, dq, dr, az, ds, dt, du, dv, aA, y int32
	var aB, dw, dx, dy, dz, dA, aC, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var aD, dK, dL, aE, aF, dM, dN, dO, dP, dQ, dR, dS, aG, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, aH, d2, d3, d4, d5, d6, d7, aI, d8, d9 int32
	var aJ, aK, ea, eb, ec, ed, ee, ef, eg, aL, eh, ei, ej, ek, el, em int32
	var en, eo, ep, aM, eq, er, es, et, eu, ev, ew, ex, ey, aN, ez, eA int32
	var aO, aP, aQ, eB, eC, eD, eE, eF, eG, eH, eI, aR, eJ, eK, aS, eL int32
	var eM, eN, aT, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, aU int32
	var e0, e1, e2, e3, e4, e5, z, aV, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, aW, aX, fj, fk, fl, fm, fn, fo, fp, aY, fq int32
	var fr, j, aZ, A, fs, a0, ft, fu, fv, fw, fx, fy, a1, fz, fA, d int32
	var c, fB, a2, fC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bA, bJ, bR, bV, b5, b7, cf, ch, cq, cD, cM, cO, cR, cV, cZ, dj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ds, dB, dK, dT, d2, d8, eh, eq, ez, eJ, eO, e0, e3, e9, fq, fz
	B = 0
	a3 = m.G0
	b = a3 - 496
	m.G0 = b
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	if C&16 != 0 {
		d = B
		goto c
	}
	if C&4 != 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Fn4892(m, a6, D+16, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+420)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+412)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+348)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+356)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = c
	a9 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+388)) = uint16(a9)
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = 67324752
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 33639248
	E = 18
	*(*uint16)(unsafe.Add(a, uint32(b)+436)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+390)) = 947566
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(E)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+398)) = uint8(g)
	F = -1
	G = 255
	H = 2
	ba = *(*int32)(unsafe.Add(a, uint32((g^F)&G<<(uint(H)%32))+uint32(_consts[6])))
	I = 8
	J = int32(uint32(g)>>(uint(I)%32)) & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+399)) = uint8(J)
	K = ba ^ 16777215
	bb = *(*int32)(unsafe.Add(a, uint32((J^K)&G<<(uint(H)%32))+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+394)) = bb ^ int32(uint32(K)>>(uint(I)%32)) ^ F
	if g&4096 != 0 {
		goto n
	}
o:
	if g&8192 != 0 {
		goto p
	}
q:
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fB
	n = b + 440
	a2 = *(*int64)(unsafe.Add(a, uint32(b+488)))
	if 18310926899920143615 <= uint64(a2-67908586878892801) {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, _consts[7])) = 61
	e = 0
t:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if P < 80 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = 5
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = bd<<(uint(Q)%32) + be<<11 + int32(uint32(bf)>>1)
	p = bg + (P<<9 + bh<<(uint(Q)%32)) + 24608
v:
	*(*uint8)(unsafe.Add(a, uint32(b)+420)) = uint8(p)
	q = 8
	bi = int32(uint32(p) >> (uint(q) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+421)) = uint8(bi)
	*(*uint16)(unsafe.Add(a, uint32(b)+418)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(b)+356)) = uint16(o)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+420)))
	*(*uint16)(unsafe.Add(a, uint32(b)+358)) = uint16(bj)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	R = int32(uint32(bk)>>3) & 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(S)+12)))
	bm = R + bl
	*(*uint16)(unsafe.Add(a, uint32(b)+372)) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	bo = bn | q
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(bo)
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(S)+12)))
	bq = R + bp
	*(*uint16)(unsafe.Add(a, uint32(b)+434)) = uint16(bq)
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+414)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+415)))
	bt = bs | q
	*(*uint8)(unsafe.Add(a, uint32(b)+415)) = uint8(bt)
	*(*uint8)(unsafe.Add(a, uint32(b)+414)) = uint8(br)
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+386)) = bv
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	T = r & 2
	if T == 0 {
		goto h
	}
	if r&8 != 0 {
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bD = Fn4887(m, l0, bC, 0)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD == -1 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X&61440 != 0 {
		goto y
	}
z:
	Z = 0
	bL = Fn4878(m, l0, Z, Z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == -1 {
		goto A
	}
	u = Fn4876(m, l0, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = Fn7364(m, b+440, u, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bX ^ -1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+430)) = h
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if bY&240 == 0 {
		goto B
	}
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	aa = bZ & 61440
	if aa == 8192 {
		goto C
	}
	ab = 0
D:
	if aa == 4096 {
		goto E
	}
	ac = ab
F:
	ad = 0
	f = Fn9154(m, ac, ad, ad)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto G
	}
	ah = Fn9188(m, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	if ah == 0 {
		goto H
	}
	ch = Fn9251(m, u)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aj = 0
	cj = Fn4878(m, l0, aj, aj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == -1 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9160(m, cs+24, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = Fn9258(m, u, cu, cv, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto J
	}
	Fn9162(m, f)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	al = 16
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cC + al
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cB + al
	cD = Fn11852(m, cz, 0, 9276309, b+320)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
b:
	d = 2
c:
	m.G0 = b + 496
	return d
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if a4 != 0 {
		d = B
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	d = base.B2i32(a5 == 0)
	goto c
a:
	return 0
n:
	L = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+416)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+354)) = uint8(L)
	goto o
p:
	N = 12
	*(*uint16)(unsafe.Add(a, uint32(b)+354)) = uint16(N)
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(N)
	goto q
r:
	O = 0
	Fn27852(m, b+472, b+476, O, b+480)
	a = m.M
	fC = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	bc = Fn27849(m, a2+fC, n)
	a = m.M
	if O <= bc {
		e = n
		goto t
	}
	goto s
u:
	o = 0
	p = 33
	goto v
d:
	x = l0 + 24
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if c4 != 0 {
		goto K
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	au = base.B2i32(c5 != 0)
L:
	if au != 0 {
		goto M
	}
N:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(c8)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	da = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	db = *(*int32)(unsafe.Add(a, uint32(da)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = Fn9245(m, dc, b+408, 30)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 30 {
		goto O
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = Fn9245(m, dl, b+344, 46)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm != 46 {
		goto P
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = Fn9245(m, dv, aA+16, y)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if du&8 != 0 {
		goto Q
	}
	if y != aB {
		goto R
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eb = Fn9245(m, ea, aJ+16, aK)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == aK {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aL = 16
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eg + aL
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef + aL
	eh = Fn11852(m, ed, 0, 9279099, b+128)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto b
e:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+422)) = at
	i = l
	goto d
J:
	cO = Fn9161(m, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cR = Fn9251(m, cQ)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9162(m, f)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cV = Fn9253(m, cU, ar, 2)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = *(*int32)(unsafe.Add(a, uint32(cX)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+426)) = w
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	as = 0
	cZ = Fn9253(m, cY, as, as)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c1
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	c3 = c2 | 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(c3)
	l = ar
	goto e
h:
	am = int32(uint32(T) >> 1)
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+430)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+426)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == 0 {
		l = am
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cG = Fn9253(m, ap, cF, 0)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != -1 {
		l = am
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = 16
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cL + aq
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cK + aq
	cM = Fn11852(m, cI, 0, 9279559, b+336)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto b
w:
	bw = r & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(bw)
	k = 0
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bx != 2 {
		i = k
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	by = *(*int32)(unsafe.Add(a, uint32(U)+180))
	if s == by {
		i = k
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(U)+184))
	if s == bz {
		i = k
		goto d
	}
	bA = Fn9235(m, s, 3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V
	i = k
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = bI + W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH + W
	bJ = Fn11852(m, bF, 0, 9278752, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
y:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Y == X {
		goto h
	}
	if Y == 0 {
		goto h
	}
	goto z
A:
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bQ + t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP + t
	bR = Fn11852(m, bN, 0, 9279559, b+t)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+426)) = h
	l = 0
	goto e
C:
	ab = 8510280
	goto D
E:
	ac = 8791753
	goto F
G:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = 16
	ae = b1 + v
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	af = b3 + v
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if b4&v != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ae
	b7 = Fn11852(m, ag, 0, 9277667, b+256)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ae
	b5 = Fn11852(m, ag, 0, 9277610, b+272)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
H:
	Fn9157(m, f)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ce + ai
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cd + ai
	cf = Fn11852(m, cb, 0, 9279478, b+288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
I:
	Fn9157(m, f)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ak = 16
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cp + ak
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = co + ak
	cq = Fn11852(m, cm, 0, 9279559, b+304)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto b
K:
	au = 1
	goto L
M:
	Fn4824(m, x)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if av != 0 {
		goto T
	}
	aw = 0
U:
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(aw)
	goto N
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = c7
	goto U
O:
	df = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = 16
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = di + ay
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dh + ay
	dj = Fn11852(m, df, 0, 9277903, b+240)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
P:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	az = 16
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dr + az
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dq + az
	ds = Fn11852(m, do, 0, 9279200, b+224)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
j:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = Fn9245(m, ej, b+390, 18)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 18 {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = Fn9245(m, es, b+390, 18)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	if et != 18 {
		goto W
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	aP = 0
	if i|base.B2i32(aO&2 == aP) == aP {
		goto X
	}
	fd = aO & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(fd)
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if fe == 0 {
		goto i
	}
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	switch ff {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
i:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+106)))
	if fi&8 != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aW == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX != 0 {
		goto aa
	}
k:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fp + aY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo + aY
	fq = Fn11852(m, fm, 0, 9279631, b+48)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
Q:
	if y != aB {
		goto ab
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = Fn9245(m, dD, 9216739, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if dE != 1 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = Fn9245(m, dM, aE+16, aF)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != aF {
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = Fn9245(m, dV, 9216739, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW == 1 {
		goto j
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aH = 16
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d1 + aH
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d0 + aH
	d2 = Fn11852(m, dY, 0, 9278889, b+160)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
ab:
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aC = 16
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dA + aC
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dz + aC
	dB = Fn11852(m, dx, 0, 9278995, b+208)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto b
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aD = 16
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dJ + aD
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dI + aD
	dK = Fn11852(m, dG, 0, 9278995, b+192)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
ad:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aG = 16
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS + aG
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dR + aG
	dT = Fn11852(m, dP, 0, 9278889, b+176)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto b
R:
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aI = 16
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d7 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d6 + aI
	d8 = Fn11852(m, d4, 0, 9279289, b+144)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
V:
	em = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	en = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aM = 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ep + aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eo + aM
	eq = Fn11852(m, em, 0, 9277815, b+112)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto b
W:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ey + aN
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ex + aN
	ez = Fn11852(m, ev, 0, 9277725, b+96)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto b
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = j
	aZ = ax + db + int32(uint32(c9)>>3)&1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A == j {
		d = j
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ft = Fn9245(m, fs, A+16, a0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == a0 {
		d = j
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	a1 = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fy + a1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fx + a1
	fz = Fn11852(m, fv, 0, 9279388, b+32)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	goto b
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aQ != 0 {
		goto ae
	}
	aS = 2
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eM = Fn4887(m, l0, eL, 0)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM == -1 {
		d = aS
		goto c
	}
	aT = 0
	eO = Fn4878(m, l0, aT, aT)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn4876(m, l0, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	eU = Fn9258(m, eQ, eS, eT, 0)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	if eU == 0 {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aU = 16
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eZ + aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eY + aU
	e0 = Fn11852(m, eW, 0, 9278691, b - -64)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	d = aS
	goto c
l:
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e5 != 2 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)+180))
	if z == e6 {
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aV)+184))
	if z == e7 {
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e8 != 0 {
		goto g
	}
	e9 = Fn9235(m, z, 3)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
g:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+106)))
	fc = fb & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+106)) = uint16(fc)
	goto f
af:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	e3 = Fn9235(m, e2, 3)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	goto l
ae:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = Fn9258(m, aQ, eB, eC, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto af
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aR = 16
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eI + aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eH + aR
	eJ = Fn11852(m, eF, 0, 9278817, b+80)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
Z:
	fh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+17)) = uint8(fh)
	goto i
Y:
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+16)) = uint8(fg)
	goto i
aa:
	fj = *(*int32)(unsafe.Add(a, uint32(l1)))
	fk = Fn9258(m, aX, fj, aW, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	if fk == 0 {
		goto f
	}
	goto k
	goto k
}
func Fn11221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var dm, b, k, c, d, a5, dn, x, as, bY, do, bZ, dp, R, a6, b0 int32
	var S, b1, dq, a7, b2, dr, ds, a8, a9, at, au, b3, E, F, dt, du int32
	var G, dv, ba, av, b4, dw, dx, aw, bb, b5, T, ax, b6, U, dy, bc int32
	var b7, dz, dA, bd, be, ay, az, b8, H, y, z, bf, dB, dC, I, aA int32
	var aB, J, aC, bg, aD, dD, aE, b9, V, ca, aF, W, dE, bh, cb, dF int32
	var dG, bi, bj, aG, aH, cc, cd, ce, cf, dH, X, cg, bk, dI, ch, Y int32
	var bl, aI, dJ, dK, bm, dL, aJ, ci, Z, aa, cj, ab, dM, dN, bn, dO int32
	var bo, ck, dP, dQ, bp, bq, aK, aL, cl, cm, cn, co, br, cp, cq, dR int32
	var dS, dT, bs, cr, A, e, f, dU, l, aM, cs, dV, ct, dW, aN, cu int32
	var n, o, bt, bu, aO, cv, bv, dX, cw, dY, bw, dZ, d0, bx, d1, K int32
	var d2, d3, cx, cy, d4, d5, ac, d6, cz, d7, d8, by, bz, r, s, cA int32
	var t, u, d9, cB, cC, ea, cD, eb, ad, cE, ec, ed, cF, ee, ef, eg int32
	var bA, eh, bB, ei, ej, ek, cG, el, em, cH, cI, cJ, en, cK, eo, aP int32
	var cL, p, q, bC, bD, aQ, cM, bE, ep, cN, eq, bF, er, es, bG, et int32
	var L, eu, ev, cO, cP, ew, ex, ae, ey, cQ, ez, eA, bH, bI, v, w int32
	var cR, B, eB, bJ, aR, eC, cS, aS, cT, af, ag, eD, ah, eE, cU, eF int32
	var eG, bK, bL, aT, aU, cV, ai, C, D, bM, bN, eH, aV, aW, N, O int32
	var aX, bO, aY, eI, P, eJ, cW, cX, aZ, aj, ak, eK, al, eL, cY, eM int32
	var eN, bP, bQ, a0, a1, cZ, c0, c1, c2, eO, am, eP, c3, c4, an, bR int32
	var a2, eQ, eR, bS, eS, Q, eT, c5, ao, ap, c6, aq, eU, eV, bT, eW int32
	var ar, eX, c7, eY, eZ, bU, bV, a3, a4, c8, c9, da, db, i, g, bW int32
	var dc, dd, de, df, dg, e0, h, j, bX, dh, di, dj, dk, dl int32
	_, _, _ = dR, d4, ew
	dm = m.G0
	b = dm - 16
	m.G0 = b
	k = l0
	c = l1
	d = 0
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a5&-1073741824 != 1073741824 {
		h = c
		j = d
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if dn != 0 {
		br = k
		cp = a5
		goto A
	}
	x = k
	as = a5
B:
	bY = as & 15
	if bY != 10 {
		goto C
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if dH&2 == 0 {
		h = c
		j = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if -1073741825 < cg {
		h = c
		j = d
		goto b
	}
	bk = cg&1073741823 | 1073741824
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bk
	dI = *(*int32)(unsafe.Add(a, uint32(X)))
	if dI == 0 {
		x = X
		as = bk
		goto B
	}
	br = X
	cp = bk
A:
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = cp & 1073741823
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cq == 0 {
		goto D
	}
	bs = cq
E:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = cr
	A = br
	e = cr
	f = bs
g:
	dU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	l = A
	aM = dU
F:
	cs = aM & 15
	if cs != 10 {
		goto G
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if eO&2 == 0 {
		i = e
		g = f
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = eP + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if uint32(c3) < 1073741824 {
		i = e
		g = f
		goto c
	}
	c4 = c3 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = c4
	l = am
	aM = c4
	goto F
H:
	m.G0 = b + 16
	return
b:
	if j == 0 {
		goto I
	}
	dh = j - 1
	di = h
	dj = dh
	dk = h + dh<<2 + 8
J:
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if dl != 0 {
		k = dl
		c = di
		d = dj
		goto f
	}
K:
	goto H
L:
	if bf == 0 {
		h = y
		j = z
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(H)+16))
	Y = ch
	bl = ch + 24
	aI = 1 - bf
M:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+8))))
	if dJ == 12 {
		goto N
	}
	bm = Y
O:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+9)))
	if dL&2 == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	ci = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if -1073741825 < ci {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ci&1073741823 | 1073741824
	if aI == 0 {
		k = aJ
		c = y
		d = z
		goto f
	}
	Z = y
	aa = bl
	cj = 0
	ab = z
P:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(aa+8))))
	if dM == 12 {
		goto Q
	}
	bn = aa
R:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+9)))
	if dO&2 == 0 {
		aK = Z
		aL = ab
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ck = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if -1073741825 < ck {
		aK = Z
		aL = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = ck&1073741823 | 1073741824
	if ab == 1022 {
		goto S
	}
	bp = Z
	bq = ab
T:
	*(*int32)(unsafe.Add(a, uint32(bp+bq<<2)+8)) = bo
	aK = bp
	aL = bq + 1
m:
	cl = cj - 1
	if cl != aI {
		Z = aK
		aa = aa + 24
		cj = cl
		ab = aL
		goto P
	}
	k = aJ
	c = aK
	d = aL
	goto f
C:
	switch bY - 7 {
	case 0:
		H = x
		y = c
		z = d
		goto h
	case 1:
		goto U
	default:
		h = c
		j = d
		goto b
	}
i:
	if aB == 0 {
		h = I
		j = J
		goto b
	}
	aC = aA
	bg = aA + 16
	aD = 1 - aB
V:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+9))))
	if dD&2 == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aC)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if -1073741825 < b9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = b9&1073741823 | 1073741824
	if aD == 0 {
		k = aE
		c = I
		d = J
		goto f
	}
	V = I
	ca = 0
	aF = bg
	W = J
W:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aF+9))))
	if dE&2 == 0 {
		aG = V
		aH = W
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(aF)))
	cb = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if -1073741825 < cb {
		aG = V
		aH = W
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cb&1073741823 | 1073741824
	if W == 1022 {
		goto X
	}
	bi = V
	bj = W
Y:
	*(*int32)(unsafe.Add(a, uint32(bi+bj<<2)+8)) = bh
	aG = bi
	aH = bj + 1
o:
	cc = ca - 1
	if cc != aD {
		V = aG
		ca = cc
		aF = aF + 16
		W = aH
		goto W
	}
	k = aE
	c = aG
	d = aH
	goto f
h:
	bf = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if dB&4 == 0 {
		goto L
	}
	dC = *(*int32)(unsafe.Add(a, uint32(H)+16))
	I = y
	aA = dC
	aB = bf
	J = z
	goto i
U:
	if as&512 != 0 {
		h = c
		j = d
		goto b
	}
	if as&128 == 0 {
		E = c
		F = d
		goto p
	}
	Fn11826(m, x, b+4, b)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if bZ == 0 {
		E = c
		F = d
		goto p
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = c
	a6 = dp
	b0 = bZ
	S = d
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+9)))
	if dq&2 == 0 {
		at = R
		au = S
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if -1073741825 < b2 {
		at = R
		au = S
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = b2&1073741823 | 1073741824
	if S == 1022 {
		goto aa
	}
	a8 = R
	a9 = S
ab:
	*(*int32)(unsafe.Add(a, uint32(a8+a9<<2)+8)) = a7
	at = a8
	au = a9 + 1
q:
	b3 = b0 - 1
	if b3 != 0 {
		R = at
		a6 = a6 + 16
		b0 = b3
		S = au
		goto Z
	}
	E = at
	F = au
p:
	dt = *(*int32)(unsafe.Add(a, uint32(x)+20))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+88))
	G = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, x, b+4, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if G == 0 {
		I = E
		aA = ba
		aB = av
		J = F
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if -1073741825 < b4 {
		I = E
		aA = ba
		aB = av
		J = F
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b4&1073741823 | 1073741824
	if F == 1022 {
		goto ac
	}
	aw = E
	bb = F
ad:
	*(*int32)(unsafe.Add(a, uint32(aw+bb<<2)+8)) = G
	b5 = bb + 1
	if av == 0 {
		H = G
		y = aw
		z = b5
		goto h
	}
	T = aw
	ax = ba
	b6 = av
	U = b5
ae:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ax+9))))
	if dy&2 == 0 {
		ay = T
		az = U
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ax)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if -1073741825 < b7 {
		ay = T
		az = U
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = b7&1073741823 | 1073741824
	if U == 1022 {
		goto af
	}
	bd = T
	be = U
ag:
	*(*int32)(unsafe.Add(a, uint32(bd+be<<2)+8)) = bc
	ay = bd
	az = be + 1
r:
	b8 = b6 - 1
	if b8 != 0 {
		T = ay
		ax = ax + 16
		b6 = b8
		U = az
		goto ae
	}
	H = G
	y = ay
	z = az
	goto h
a:
	return
aa:
	dr = Fn11220(m, R)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a8 = dr
	a9 = 0
	goto ab
ac:
	dw = Fn11220(m, E)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aw = dw
	bb = 0
	goto ad
af:
	dz = Fn11220(m, T)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bd = dz
	be = 0
	goto ag
ah:
	h = I
	j = J
	goto b
n:
	cd = 16
	ce = 1
	cf = aD + ce
	if cf != ce {
		aC = aC + cd
		bg = bg + cd
		aD = cf
		goto V
	}
	goto ah
X:
	dF = Fn11220(m, V)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bi = dF
	bj = 0
	goto Y
ai:
	h = y
	j = z
	goto b
N:
	dK = *(*int32)(unsafe.Add(a, uint32(Y)))
	bm = dK
	goto O
l:
	cm = 24
	cn = 1
	co = aI + cn
	if co != cn {
		Y = Y + cm
		bl = bl + cm
		aI = co
		goto M
	}
	goto ai
Q:
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	bn = dN
	goto R
S:
	dP = Fn11220(m, Z)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bp = dP
	bq = 0
	goto T
D:
	dR = Fn11220(m, c)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = dT
	goto E
aj:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e0))) = c
	h = c
	j = d
	goto b
c:
	if i == 0 {
		goto ak
	}
	dc = i - 1
	dd = dc
	de = g
	df = g + dc<<2 + 8
al:
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	if dg != 0 {
		A = dg
		e = dd
		f = de
		goto g
	}
am:
	goto aj
an:
	if bN == 0 {
		i = C
		g = D
		goto c
	}
	an = bM
	bR = bM + 24
	a2 = 1 - bN
ao:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(an+8))))
	if eQ == 12 {
		goto ap
	}
	bS = an
aq:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+9)))
	if eS&2 == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bS)))
	eT = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = eT + 1
	c5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(c5) < 1073741824 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c5 & 1073741823
	if a2 == 0 {
		A = Q
		e = C
		f = D
		goto g
	}
	ao = bR
	ap = C
	c6 = 0
	aq = D
ar:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ao+8))))
	if eU == 12 {
		goto as
	}
	bT = ao
at:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+9)))
	if eW&2 == 0 {
		a3 = ap
		a4 = aq
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	eX = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = eX + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if uint32(c7) < 1073741824 {
		a3 = ap
		a4 = aq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = c7 & 1073741823
	if ap == 1022 {
		goto au
	}
	bU = ap
	bV = aq
av:
	*(*int32)(unsafe.Add(a, uint32(bV+bU<<2)+8)) = ar
	a3 = bU + 1
	a4 = bV
t:
	c8 = c6 - 1
	if c8 != a2 {
		ao = ao + 24
		ap = a3
		c6 = c8
		aq = a4
		goto ar
	}
	A = Q
	e = a3
	f = a4
	goto g
G:
	switch cs - 7 {
	case 0:
		ai = l
		C = e
		D = f
		goto j
	case 1:
		goto aw
	default:
		i = e
		g = f
		goto c
	}
k:
	if aW == 0 {
		i = N
		g = O
		goto c
	}
	aX = aV
	bO = aV + 25
	aY = 1 - aW
ax:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aX+9))))
	if eI&2 == 0 {
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(aX)))
	eJ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = eJ + 1
	cW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(cW) < 1073741824 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = cW & 1073741823
	if aY == 0 {
		A = P
		e = N
		f = O
		goto g
	}
	cX = 0
	aZ = bO
	aj = N
	ak = O
ay:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eK&2 == 0 {
		a0 = aj
		a1 = ak
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(aZ-9)))
	eL = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eL + 1
	cY = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if uint32(cY) < 1073741824 {
		a0 = aj
		a1 = ak
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = cY & 1073741823
	if aj == 1022 {
		goto az
	}
	bP = aj
	bQ = ak
aA:
	*(*int32)(unsafe.Add(a, uint32(bQ+bP<<2)+8)) = al
	a0 = bP + 1
	a1 = bQ
v:
	cZ = cX - 1
	if cZ != aY {
		cX = cZ
		aZ = aZ + 16
		aj = a0
		ak = a1
		goto ay
	}
	A = P
	e = a0
	f = a1
	goto g
j:
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	if eH&4 == 0 {
		goto an
	}
	aV = bM
	aW = bN
	N = C
	O = D
	goto k
aw:
	if aM&512 != 0 {
		i = e
		g = f
		goto c
	}
	if aM&128 == 0 {
		t = e
		u = f
		goto w
	}
	Fn11825(m, l, b+12, b+8)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ct == 0 {
		t = e
		u = f
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aN = dW
	cu = ct
	n = e
	o = f
aB:
	bt = *(*int32)(unsafe.Add(a, uint32(aN)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if bu&512 == 0 {
		r = n
		s = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = bu & -65537
	aO = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if cv <= -1073741825 {
		goto aC
	}
	if bu&131072 != 0 {
		r = n
		s = o
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d6 + 1
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(cz) < 1073741824 {
		r = n
		s = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = cz & 1073741823
	if n == 1022 {
		goto aD
	}
	by = n
	bz = o
aE:
	*(*int32)(unsafe.Add(a, uint32(bz+by<<2)+8)) = ac
	r = by + 1
	s = bz
d:
	cA = cu - 2
	if cA != 0 {
		aN = aN + 32
		cu = cA
		n = r
		o = s
		goto aB
	}
	t = r
	u = s
w:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(d9)+88))
	if cB == 8465 {
		goto aF
	}
	B = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, l, b+12, b+8)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		aV = bJ
		aW = aR
		N = t
		O = u
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = eC + 1
	cS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(cS) < 1073741824 {
		aV = bJ
		aW = aR
		N = t
		O = u
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cS & 1073741823
	if aR == 0 {
		ai = B
		C = t
		D = u
		goto j
	}
	aS = bJ
	cT = aR
	af = t
	ag = u
aG:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aS+9))))
	if eD&2 == 0 {
		aT = af
		aU = ag
		goto x
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aS)))
	eE = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = eE + 1
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if uint32(cU) < 1073741824 {
		aT = af
		aU = ag
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = cU & 1073741823
	if af == 1022 {
		goto aH
	}
	bK = af
	bL = ag
aI:
	*(*int32)(unsafe.Add(a, uint32(bL+bK<<2)+8)) = ah
	aT = bK + 1
	aU = bL
x:
	cV = cT - 1
	if cV != 0 {
		aS = aS + 16
		cT = cV
		af = aT
		ag = aU
		goto aG
	}
	ai = B
	C = aT
	D = aU
	goto j
aC:
	if cv&1073740800 != 0 {
		r = n
		s = o
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[8]))
	if bv != 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, _consts[9]))
	dZ = *(*int32)(unsafe.Add(a, _consts[10]))
	if bw != dZ {
		goto aK
	}
	Fn11216(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	d1 = *(*int32)(unsafe.Add(a, _consts[10]))
	if bx == d1 {
		r = n
		s = o
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = bx + 1
	K = bx
y:
	d2 = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(d2+K<<2))) = aO
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cx = 524288
	if uint32(cx) <= uint32(K) {
		goto aL
	}
	cy = K
aM:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = d3&-1073740801 + cy<<10
	d4 = 25641992
	d5 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = d5 + 1
	r = n
	s = o
	goto d
aJ:
	dX = *(*int32)(unsafe.Add(a, _consts[11]))
	cw = 2
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bv<<(uint(cw)%32))))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(uint32(dY) >> (uint(cw) % 32))
	K = bv
	goto y
aK:
	*(*int32)(unsafe.Add(a, _consts[9])) = bw + 1
	K = bw
	goto y
aL:
	cy = K&524287 | cx
	goto aM
aD:
	d7 = Fn11220(m, o)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	by = 0
	bz = d7
	goto aE
aF:
	cC = 25639280
	ea = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[14])) = ea
	cD = *(*int32)(unsafe.Add(a, uint32(l-28)))
	if cD != 0 {
		goto aN
	}
aO:
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cJ
	en = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = (en - cJ) >> 4
	cK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cK == 0 {
		i = t
		g = u
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = eo
	cL = cK
	p = t
	q = u
aP:
	bC = *(*int32)(unsafe.Add(a, uint32(aP+16)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if bD&512 == 0 {
		v = p
		w = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bD & -131073
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if cM <= -1073741825 {
		goto aQ
	}
	if bD&65536 != 0 {
		v = p
		w = q
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	ey = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ey + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(cQ) < 1073741824 {
		v = p
		w = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = cQ & 1073741823
	if p == 1022 {
		goto aR
	}
	bH = p
	bI = q
aS:
	*(*int32)(unsafe.Add(a, uint32(bI+bH<<2)+8)) = ae
	v = bH + 1
	w = bI
e:
	cR = cL - 2
	if cR != 0 {
		aP = aP + 32
		cL = cR
		p = v
		q = w
		goto aP
	}
	i = v
	g = w
	goto c
aN:
	eb = *(*int32)(unsafe.Add(a, uint32(l-32)))
	ad = eb
	cE = cD * 24
aT:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	if ec != 0 {
		goto aU
	}
aV:
	cH = 24
	cI = cE - cH
	if cI != 0 {
		ad = ad + cH
		cE = cI
		goto aT
	}
	goto aO
aU:
	ed = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	cF = *(*int32)(unsafe.Add(a, _consts[14]))
	ee = *(*int32)(unsafe.Add(a, _consts[15]))
	if cF == ee {
		goto aW
	}
	bA = cF
aX:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(bA))) = ed << 3
	eh = *(*int32)(unsafe.Add(a, _consts[14]))
	bB = eh + 16
	*(*int32)(unsafe.Add(a, _consts[14])) = bB
	ei = *(*int32)(unsafe.Add(a, _consts[15]))
	if ei == bB {
		goto aY
	}
	cG = bB
aZ:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ad
	el = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = 13
	em = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = em + 16
	goto aV
aW:
	Fn11225(m, cC)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[14]))
	bA = eg
	goto aX
aY:
	Fn11225(m, cC)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, _consts[14]))
	cG = ek
	goto aZ
aQ:
	if cM&1073740800 != 0 {
		v = p
		w = q
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, _consts[8]))
	if bE != 0 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, _consts[9]))
	er = *(*int32)(unsafe.Add(a, _consts[10]))
	if bF != er {
		goto a1
	}
	Fn11216(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[9]))
	et = *(*int32)(unsafe.Add(a, _consts[10]))
	if bG == et {
		v = p
		w = q
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = bG + 1
	L = bG
z:
	eu = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(eu+L<<2))) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cO = 524288
	if uint32(cO) <= uint32(L) {
		goto a2
	}
	cP = L
a3:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ev&-1073740801 + cP<<10
	ew = 25641992
	ex = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, _consts[12])) = ex + 1
	v = p
	w = q
	goto e
a0:
	ep = *(*int32)(unsafe.Add(a, _consts[11]))
	cN = 2
	eq = *(*int32)(unsafe.Add(a, uint32(ep+bE<<(uint(cN)%32))))
	*(*int32)(unsafe.Add(a, _consts[8])) = int32(uint32(eq) >> (uint(cN) % 32))
	L = bE
	goto z
a1:
	*(*int32)(unsafe.Add(a, _consts[9])) = bF + 1
	L = bF
	goto z
a2:
	cP = L&524287 | cO
	goto a3
aR:
	ez = Fn11220(m, q)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bH = 0
	bI = ez
	goto aS
aH:
	eF = Fn11220(m, ag)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bK = 0
	bL = eF
	goto aI
a4:
	i = N
	g = O
	goto c
u:
	c0 = 16
	c1 = 1
	c2 = aY + c1
	if c2 != c1 {
		aX = aX + c0
		bO = bO + c0
		aY = c2
		goto ax
	}
	goto a4
az:
	eM = Fn11220(m, ak)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	bP = 0
	bQ = eM
	goto aA
a5:
	i = C
	g = D
	goto c
ap:
	eR = *(*int32)(unsafe.Add(a, uint32(an)))
	bS = eR
	goto aq
s:
	c9 = 24
	da = 1
	db = a2 + da
	if db != da {
		an = an + c9
		bR = bR + c9
		a2 = db
		goto ao
	}
	goto a5
as:
	eV = *(*int32)(unsafe.Add(a, uint32(ao)))
	bT = eV
	goto at
au:
	eY = Fn11220(m, aq)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	bU = 0
	bV = eY
	goto av
ak:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if bW == 0 {
		goto am
	}
	dd = 1021
	de = bW
	df = bW + 4092
	goto al
I:
	bX = *(*int32)(unsafe.Add(a, uint32(h)))
	if bX == 0 {
		goto K
	}
	di = bX
	dj = 1021
	dk = bX + 4092
	goto J
}
func Fn11234(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, f, j, K, k, t, L, l, N, c, b, O, d, P, Q, u int32
	var v, R, S, g, w, T, U, x, V, W, X, n, Y, Z, h, o int32
	var aa, ab, ac, p, ad, ae, af, ag, y, ah, z, ai, aj, ak, al, A int32
	var B, e, C, D, i, am, an, q, ao, E, ap, aq, r, ar, as, at int32
	var s, F, au, G, av, H, aw, ax, ay, I int32
	_, _, _ = P, ac, ae
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	f = J
g:
	j = f
h:
	K = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if K != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+136))
	N = *(*int32)(unsafe.Add(a, uint32(l)+48))
	if N == 0 {
		j = l
		goto h
	}
	c = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+140)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)+128))
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if O == 1 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	P = Fn11319(m, d, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u != 2 {
		n = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if v == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	g = S
	w = v
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if T != 0 {
		goto m
	}
	x = w - 1
	if x != 0 {
		g = g + (R<<1&8 ^ 24)
		w = x
		goto l
	}
e:
	Fn11320(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	n = X
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = n - 1
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	if Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if Z&1 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+48))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+24)))
	if aa != 166 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if ab == 0 {
		goto n
	}
	Fn11805(m, c+56)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+60))
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	if E&65280 != 0 {
		goto o
	}
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if aq == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+92))
	as = *(*int32)(unsafe.Add(a, uint32(c)+48))
	at = *(*int32)(unsafe.Add(a, uint32(o)+12))
	s = as + at
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if F&65280 == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
b:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = G
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	H = av - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H == G {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ax&-1008 != 0 {
		goto c
	}
	Fn11215(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
c:
	I = c
r:
	return I
i:
	k = l0
s:
	t = *(*int32)(unsafe.Add(a, uint32(k)+128))
	L = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if L != 0 {
		k = t
		goto s
	}
	c = k
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	n = 1
	goto d
a:
	return 0
m:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto e
n:
	ac = 25638376
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, _consts[16])) = h
	if l0 == c {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = p
u:
	ad = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = Fn9987(m, ad, 8840070, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = p
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if ag&1 != 0 {
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = y
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	z = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z == y {
		goto v
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aj&-1008 != 0 {
		goto f
	}
	Fn11215(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
f:
	Fn11235(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if A == 0 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if B == 0 {
		goto x
	}
	i = B
y:
	am = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if am == 0 {
		f = i
		goto g
	}
	I = i
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = p
	goto u
v:
	Fn11600(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto f
w:
	return l0
x:
	e = A
z:
	C = *(*int32)(unsafe.Add(a, uint32(e)+128))
	if C != 0 {
		e = C
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if D != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = e
	i = e
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(D)+140)) = 0
	goto B
o:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	goto p
q:
	Fn11600(m, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11235(m *base.Module, l0 int32) {
	a := m.M
	var a8, a9, Z, aa, j, ab, ac, ad, F, ba, bb, bc, k, bd, be, b int32
	var d, G, ae, bf, bg, bh, bi, af, bj, bk, bl, bm, v, H, bn, ag int32
	var ah, bo, bp, bq, br, bs, bt, c, bu, f, w, I, bv, bw, bx, x int32
	var l, by, ai, bz, aj, bA, J, ak, bB, bC, K, g, bD, al, bE, bF int32
	var L, am, bG, N, O, bH, s, bI, bJ, bK, y, z, an, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, A, bV, bW, bX, P, bY, ao, bZ, ap int32
	var b0, b1, aq, b2, ar, b3, b4, as, b5, Q, b6, b7, b8, b9, ca, cb int32
	var t, cc, cd, ce, cf, at, R, cg, B, ch, ci, au, cj, ck, av, aw int32
	var cl, cm, cn, co, cp, C, cq, cr, cs, ct, cu, cv, ax, cw, cx, ay int32
	var u, cy, az, cz, S, aA, cA, T, aB, cB, cC, cD, aC, n, U, aD int32
	var aE, aF, V, aG, aH, aI, cE, cF, e, aJ, cG, aK, aL, cH, cI, cJ int32
	var aM, cK, cL, cM, cN, aN, cO, cP, D, cQ, aO, cR, aP, cS, aQ, cT int32
	var cU, aR, aS, aT, o, aU, aV, W, cV, cW, cX, h, cY, cZ, aW, c0 int32
	var c1, aX, E, aY, c2, c3, c4, aZ, p, a0, a1, X, c5, c6, c7, c8 int32
	var a2, a3, q, a4, a5, Y, c9, da, db, dc, dd, a6, i, r, de, a7 int32
	var df, dg int32
	var dh int64
	_, _, _, _, _, _ = bm, bn, cF, cH, cL, c1
	a8 = m.G0
	m.G0 = a8 - 32
	a9 = m.G0
	if a9 < 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if Z == 0 {
		k = l0
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aa == 0 {
		goto s
	}
	F = aa
t:
	ba = *(*int32)(unsafe.Add(a, uint32(F)+48))
	if ba != 0 {
		k = F
		goto i
	}
	bb = Fn11234(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	k = bb
i:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if bd == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+196)))
	if be&1 == 0 {
		goto u
	}
v:
	a7 = 0
	Fn11878(m, a7, 8587302, a7)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
e:
	dg = m.G0
	m.G0 = dg + 32
	return
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j = Z
w:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if ab != 0 {
		j = ab
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+140))
	if ac != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j
	F = j
	goto t
x:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(ac)+140)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+140)) = ad
	goto y
a:
	return
u:
	b = k
	d = k + 196
	G = l0
z:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(G)+196)))
	if ae&8 != 0 {
		goto A
	}
B:
	bh = *(*int32)(unsafe.Add(a, _consts[18]))
	if bh != 0 {
		goto C
	}
D:
	bm = 25638376
	v = *(*int32)(unsafe.Add(a, _consts[16]))
	H = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[16])) = H
	bn = 25638384
	ag = *(*int32)(unsafe.Add(a, _consts[19]))
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[19])) = ah
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	bp = bo & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bp)
	bq = base.B2i32(l0 != b)
	if bq == ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l0 + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = v
F:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bs = br | 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bs)
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bt == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if bu == 7 {
		goto G
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = an + 1
	if an != 0 {
		goto H
	}
I:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if bR == -1 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	A = m.T0[bU].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, _consts[2]))
	if bW != 0 {
		goto b
	}
	if A == 0 {
		goto b
	}
	Fn11805(m, b+56)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	bY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	if ao&65280 != 0 {
		goto J
	}
K:
	ap = b + 72
	Fn11805(m, ap)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aq = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if aq == 0 {
		goto L
	}
	m.T0[aq].(func(*base.Module, int32, int32))(m, c, ap)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	ar = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[2]))
	if b3 == ar {
		as = ar
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
b:
	Fn11805(m, b+112)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	as = -1
M:
	Q = as
k:
	if Q != 0 {
		goto j
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	b7 = b6 & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(b7)
	*(*int32)(unsafe.Add(a, _consts[19])) = ag
	*(*int32)(unsafe.Add(a, _consts[16])) = v
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b9 = b8 & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b9)
	goto e
A:
	bf = ae & 247
	*(*uint8)(unsafe.Add(a, uint32(G)+196)) = uint8(bf)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bg != 0 {
		goto e
	}
	goto B
C:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	af = 16
	bj = bi | af
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bl = bk | af
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bl)
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = v
	goto F
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca != 0 {
		goto N
	}
O:
	t = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 28
	cd = *(*int32)(unsafe.Add(a, _consts[20]))
	if cd == -1 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, _consts[20]))
	if at == -1 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(R)+6)))
	if cg&4 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(R)+36))
	if B == 0 {
		goto f
	}
	if B&1 != 0 {
		goto Q
	}
	au = B
R:
	cj = *(*int32)(unsafe.Add(a, _consts[21]))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ck == 1 {
		goto S
	}
	av = at
T:
	aw = au + av<<2
	cl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if cl == 3 {
		goto f
	}
	Fn11611(m, t, aw)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	co = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[co].(func(*base.Module, int32))(m, cn)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if C == 0 {
		goto U
	}
	cs = *(*int32)(unsafe.Add(a, _consts[23]))
	if cs != C {
		goto V
	}
	Fn11613(m, C, b+56)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
W:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cx = cw & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cx)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ay == ax {
		goto l
	}
	u = ay
X:
	cy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cy == 0 {
		goto l
	}
	az = 0
	cz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = cz
	aA = az
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	T = aA + cA + 3
	aB = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if aB != 0 {
		S = aB
		aA = T
		goto Y
	}
	cB = Fn9490(m, T<<4)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aC = az
	n = cD
	U = T
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aE = 4
	aF = cB + (U-aD)<<(uint(aE)%32)
	V = aF - 48
	aG = aD + 3
	aH = aG << (uint(aE) % 32)
	if aH != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(aF-16))) = aC
	aI = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(n)+26)))
	if cE&4 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = n
g:
	if aI != 0 {
		aC = V
		n = aI
		U = U - aG
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	aN = V
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
l:
	*(*int32)(unsafe.Add(a, _consts[19])) = ag
	*(*int32)(unsafe.Add(a, _consts[16])) = v
	cO = *(*int32)(unsafe.Add(a, _consts[2]))
	if cO == 0 {
		goto c
	}
	if l0 != b {
		goto ae
	}
	Fn11228(m, b, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	if D == 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if aO == 0 {
		goto c
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cR == 1 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+24)))
	if cS == 149 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = aP
	*(*int32)(unsafe.Add(a, uint32(D))) = 25638744
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aQ == 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+24)))
	if cU != 166 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aR != 0 {
		goto ag
	}
	i = l0
	r = b
d:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+196)))
	if de&1 == 0 {
		b = i
		d = i + 196
		G = r
		goto z
	}
	goto v
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b5
	Q = 0
	goto k
G:
	f = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(w) < uint32(f) {
		goto ah
	}
	I = w
ai:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bv&4 != 0 {
		goto aj
	}
	if uint32(w) <= uint32(f) {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = f
	g = bx + f*24
ak:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if bD == 0 {
		goto al
	}
	Fn11805(m, b+56)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	if am&65280 != 0 {
		goto am
	}
an:
	N = K + 1
	O = b + 72
	Fn11805(m, O)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if s != 0 {
		goto ao
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	y = 4
	z = N
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	Q = 0
	goto k
ah:
	I = f
	goto ai
ap:
	x = f
	l = bw + f<<4
aq:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if by == 0 {
		goto ar
	}
	Fn11805(m, b+56)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aj = 4
	bA = *(*int32)(unsafe.Add(a, uint32(l+aj)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	if ak&65280 != 0 {
		goto as
	}
at:
	Fn11805(m, b+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = aj
	z = x + 1
	goto h
aj:
	if uint32(w) <= uint32(f) {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	goto ap
ar:
	ai = x + 1
	if ai != I {
		x = ai
		l = l + 16
		goto aq
	}
	goto b
as:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB + 1
	goto at
al:
	al = K + 1
	if al != I {
		K = al
		g = g + 24
		goto ak
	}
	goto b
am:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if bI&64 != 0 {
		y = 6
		z = N
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ + 1
	y = 262
	z = N
	goto h
H:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.T0[bM].(func(*base.Module, int32))(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, _consts[2]))
	if bO != 0 {
		goto b
	}
	goto I
J:
	bZ = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = bZ + 1
	goto K
N:
	Fn11227(m, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto O
P:
	ce = *(*int32)(unsafe.Add(a, _consts[22]))
	m.T0[ce].(func(*base.Module, int32))(m, t)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto W
Q:
	ch = *(*int32)(unsafe.Add(a, _consts[26]))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+B)))
	au = ci
	goto R
S:
	av = cj
	goto T
U:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cr = cq & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cr)
	aN = 0
	goto ad
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	cu = ct & 238
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cu)
	u = C
	goto X
aa:
	base.MemoryCopy(m, V, n, aH)
	goto ab
ac:
	cF = 25638368
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, _consts[27])) = aJ
	dh = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, _consts[24])) = dh
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = cG - e
	if aK == 16384 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, _consts[28]))
	if 31 < uint32(aM) {
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, _consts[29]))
	if aK != cK {
		goto n
	}
	cL = 25639492
	cM = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cM
	*(*int32)(unsafe.Add(a, _consts[28])) = aM + 1
	*(*int32)(unsafe.Add(a, _consts[30])) = e
	goto g
au:
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	if uint32(aL) <= 31 {
		goto av
	}
	Fn9443(m, e)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto g
av:
	cH = 25639500
	cI = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cI
	*(*int32)(unsafe.Add(a, _consts[31])) = aL + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = e
	goto g
n:
	Fn9443(m, e)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto g
o:
	i = a6
	r = l0
	goto d
m:
	if l0 == b {
		goto p
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if c8 == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if a2 == 0 {
		i = l0
		r = l0
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if a3 == 0 {
		goto aw
	}
	Y = a3
ax:
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if c9 != 0 {
		i = Y
		r = l0
		goto d
	}
	da = Fn11234(m, l0)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a6 = da
	goto o
ag:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aZ == 0 {
		goto ay
	}
	X = aZ
az:
	c5 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if c5 != 0 {
		goto aA
	}
	c6 = Fn11234(m, l0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	i = c6
	r = b
	goto d
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if aS == 0 {
		h = l0
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aT == 0 {
		goto aB
	}
	W = aT
aC:
	cV = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if cV != 0 {
		h = W
		goto q
	}
	cW = Fn11234(m, l0)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	h = cW
q:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+196)))
	if cY&1 != 0 {
		goto aD
	}
	c1 = 25638376
	aX = *(*int32)(unsafe.Add(a, _consts[16]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, _consts[16])) = E
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+24)))
	if c2 != 149 {
		goto aE
	}
aF:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+120)))
	if c3 != 0 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, _consts[16])) = aX
aI:
	a6 = h
	goto o
af:
	Fn9982(m, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto c
aB:
	o = aS
aJ:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if aU != 0 {
		o = aU
		goto aJ
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+140))
	if aV != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o
	W = o
	goto aC
aK:
	*(*int32)(unsafe.Add(a, uint32(aV)+140)) = 0
	goto aL
aD:
	Fn11805(m, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aW = 0
	Fn11878(m, aW, 8587302, aW)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aI
aE:
	*(*int32)(unsafe.Add(a, _consts[25])) = aY
	*(*int32)(unsafe.Add(a, uint32(E))) = 25638744
	goto aF
aG:
	Fn11805(m, h+112)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+120)) = 0
	goto aH
ay:
	p = aR
aM:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if a0 != 0 {
		p = a0
		goto aM
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+140))
	if a1 != 0 {
		goto aN
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(p)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = p
	X = p
	goto az
aN:
	*(*int32)(unsafe.Add(a, uint32(a1)+140)) = 0
	goto aO
aA:
	i = X
	r = b
	goto d
p:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	dd = dc & 239
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(dd)
	goto e
aw:
	q = a2
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if a4 != 0 {
		q = a4
		goto aP
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if a5 != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = q
	Y = q
	goto ax
aQ:
	*(*int32)(unsafe.Add(a, uint32(a5)+140)) = 0
	goto aR
}
func Fn11392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var dx, a0, b, dy, dz, dA, dB, dC, g, G, a1, o, dD, a2, H, I int32
	var dE, J, a3, a4, a5, K, dF, a6, a7, a8, L, N, dG, O, a9, ba int32
	var dH, dI, bb, dJ, P, bc, bd, be, Q, dK, R, bf, bg, dL, dM, bh int32
	var dN, S, bi, bj, bk, T, h, bl, v, dO, dP, dQ, bm, dR, bn, bo int32
	var dS, bp, bq, U, br, bs, V, W, dT, X, bt, bu, dU, dV, bv, dW int32
	var Y, bw, bx, by, Z, bz, w, dX, dY, dZ, d0, bA, d1, aa, bB, d2 int32
	var d3, ab, d4, f, x, d5, bC, ac, d6, ad, d7, ae, d8, d9, ea, af int32
	var bD, eb, ec, ed, bE, i, bF, ag, ee, ah, ef, eg, bG, eh, bH, ai int32
	var bI, bJ, ei, ej, bK, ek, bL, bM, aj, el, ak, em, en, eo, bN, p int32
	var ep, bO, bP, al, e, eq, er, es, bQ, et, bR, bS, bT, bU, eu, d int32
	var ev, ew, ex, bV, ey, bW, bX, bY, ez, eA, c, eB, am, an, ao, eC int32
	var eD, eE, bZ, eF, b0, b1, b2, eG, ap, eH, eI, eJ, b3, eK, aq, b4 int32
	var b5, eL, b6, b7, q, ar, eM, eN, b8, j, b9, eO, eP, k, eQ, as int32
	var eR, at, eS, eT, ca, eU, cb, cc, cd, ce, eV, eW, eX, au, eY, av int32
	var eZ, e0, cf, e1, cg, ch, ci, e2, aw, e3, ax, e4, e5, cj, e6, ck int32
	var cl, cm, e7, ay, e8, az, e9, fa, fb, r, cn, fc, co, cp, cq, cr int32
	var y, l, fd, fe, ff, cs, fg, ct, cu, cv, aA, fh, fi, z, fj, fk int32
	var fl, cw, fm, cx, cy, cz, fn, fo, cA, cB, cC, A, fp, fq, fr, fs int32
	var cD, ft, fu, fv, fw, aB, fx, aC, fy, fz, cE, fA, cF, cG, cH, fB int32
	var fC, aD, fD, aE, fE, fF, cI, fG, cJ, cK, cL, cM, fH, fI, fJ, s int32
	var cN, cO, B, aF, fK, aG, fL, fM, cP, fN, cQ, cR, cS, cT, fO, cU int32
	var fP, fQ, fR, cV, C, aH, fS, aI, fT, fU, cW, fV, D, cX, cY, cZ int32
	var c0, t, fW, fX, fY, c1, fZ, c2, c3, f0, c4, f1, c5, aJ, aK, f2 int32
	var f3, f4, c6, f5, c7, c8, c9, f6, aL, f7, aM, f8, f9, da, ga, db int32
	var aN, dc, dd, gb, n, gc, E, aO, de, aP, gd, aQ, ge, gf, df, gg int32
	var dg, dh, di, dj, gh, gi, gj, dk, gk, aR, aS, dl, aT, gl, aU, gm int32
	var gn, dm, gp, dn, do, dp, gq, gr, dq, F, gs, aV, gt, aW, gu, gv int32
	var gw, dr, u, gx, aX, gy, aY, gz, gA, gB, ds, gC, dt, du, gD, gE int32
	var gF, gG, dv, aZ, gH, gI, gJ, dw int32
	var gK, gL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dz, dH, dL, dP, dU, dY, d8, ef, em, er, ew, eD, eI, eS, eZ, e4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e9, fe, fk, fq, fy, fE, fL, fT, fX, f3, f8, ge, gm, gu, gA
	dx = m.G0
	a0 = 16
	b = dx - a0
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dy&a0 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if J == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = a5 + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if dF&4 != 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	O = a7
	a9 = K
	ba = a7
l:
	dH = Fn11745(m, b+8, O, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	P = O
	bc = bb
	bd = dJ
	be = a9
	Q = ba
m:
	if Q == 0 {
		h = P
		goto c
	}
	base.MemoryCopy(m, bc+bd+16, be, Q)
	h = P
c:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = h
	v = h + 2
	dO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dO) <= uint32(v) {
		goto n
	}
	bn = h
	bo = bl
o:
	dS = 14906
	*(*uint16)(unsafe.Add(a, uint32(bn+bo)+16)) = uint16(dS)
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = v
	bq = bp
	U = v
p:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bs = br + 16
	V = *(*int32)(unsafe.Add(a, uint32(br)+12))
	W = U + V
	dT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(W) < uint32(dT) {
		Y = W
		bw = bq
		bx = bs
		by = U
		Z = V
		goto q
	}
	X = W
	bt = bs
	bu = V
r:
	dU = Fn11745(m, b+8, X, 0)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	Y = X
	bw = bv
	bx = bt
	by = dW
	Z = bu
q:
	if Z != 0 {
		goto s
	}
t:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = Y
	w = Y + 1
	dX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(dX) <= uint32(w) {
		goto u
	}
	bA = bz
v:
	d1 = 40
	*(*uint8)(unsafe.Add(a, uint32(bA+w+15))) = uint8(d1)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = w
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bB == 0 {
		F = aa
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = d2 + int32(uint32(d3)>>14)&1
	if ab == 0 {
		F = aa
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = bB
	x = 0
w:
	Fn11394(m, b+8, l1, f, 0)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bC&100663296 != 0 {
		goto x
	}
	bE = bC
y:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bE&134217728 != 0 {
		goto z
	}
	if i == 0 {
		goto A
	}
	ek = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bL = i
	bM = ek
B:
	aj = bM + 1
	el = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aj) < uint32(el) {
		bN = bL
		p = aj
		goto C
	}
	ak = aj
D:
	em = Fn11745(m, b+8, ak, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bN = eo
	p = ak
C:
	ep = 36
	*(*uint8)(unsafe.Add(a, uint32(bN+p+15))) = uint8(ep)
	bO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = p
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	e = al + p
	eq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eq) <= uint32(e) {
		goto E
	}
	bR = p
	bS = bO
F:
	if al != 0 {
		goto G
	}
H:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = e
	if uint32(x) < uint32(d4) {
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	if eu&8 != 0 {
		goto b
	}
	d = e + 3
	ev = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ev) <= uint32(d) {
		goto I
	}
	bW = bU
	bX = e
J:
	bY = bX + bW
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(bY)+18)) = uint8(ez)
	eA = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(bY)+16)) = uint16(eA)
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eB == 1 {
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b6 == 0 {
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	q = b7
	ar = 0
L:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(q+24))))
	if uint32((eM-63)&255) <= 1 {
		goto M
	}
	j = ar
N:
	b9 = q + 28
	if uint32(b9) < uint32(b7+b6*28) {
		q = b9
		ar = j
		goto L
	}
	if j == 0 {
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if eO != 64 {
		goto b
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+26)))
	if eP == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch eQ - 1 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	default:
	case 5:
		goto R
	case 6:
		goto S
	case 10:
		goto T
	}
	n = Fn11655(m, k)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aO != 0 {
		goto U
	}
	aQ = E
V:
	ge = Fn11745(m, b+8, aQ, 0)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	dg = aQ
	dh = df
	di = gg
W:
	if E != 0 {
		goto X
	}
Y:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gh)+12)) = dg
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if gi&64 != 0 {
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(n)))
	dk = gj - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto b
	}
	Fn9443(m, n)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
b:
	aR = x + 1
	if uint32(aR) < uint32(ab) {
		goto Z
	}
aa:
	if aR != ab {
		f = f + 20
		x = aR
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dq != 0 {
		F = dq
		goto d
	}
	aW = 1
ab:
	gu = Fn11745(m, b+8, aW, 0)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = gw
	u = aW
ac:
	gx = 41
	*(*uint8)(unsafe.Add(a, uint32(dr+u+15))) = uint8(gx)
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = u
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if gy&32 == 0 {
		aZ = aX
		goto f
	}
	aY = u + 2
	gz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(gz) <= uint32(aY) {
		goto ad
	}
	dt = aX
	du = u
ae:
	gD = 8250
	*(*uint16)(unsafe.Add(a, uint32(dt+du)+16)) = uint16(gD)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = aY
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn11394(m, b+8, l1, gF-20, 1)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dv != 0 {
		aZ = dv
		goto f
	}
	dw = 0
af:
	m.G0 = b + 16
	return dw
g:
	if T == 0 {
		h = S
		goto c
	}
	base.MemoryCopy(m, bi+bj+16, bk, T)
	h = S
	goto c
h:
	dL = Fn11745(m, b+8, R, 0)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	S = R
	bi = bh
	bj = dN
	bk = bf
	T = bg
	goto g
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bq = g
	U = dK
	goto p
ah:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	N = a8 + L
	dG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(N) < uint32(dG) {
		P = N
		bc = g
		bd = a8
		be = o
		Q = L
		goto m
	}
	O = N
	a9 = o
	ba = L
	goto l
i:
	dz = Fn11745(m, b+8, 1, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dC = 38
	*(*uint8)(unsafe.Add(a, uint32(dB+16))) = uint8(dC)
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G == 0 {
		goto ag
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o = a1 + 16
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if dD&4 == 0 {
		goto ah
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = Fn28022(m, o)
	a = m.M
	I = a2 + H
	dE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(I) < uint32(dE) {
		S = I
		bi = g
		bj = a2
		bk = o
		T = H
		goto g
	}
	R = I
	bf = o
	bg = H
	goto h
a:
	return 0
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = a4
	bt = a3 + 16
	bu = a4
	goto r
k:
	a6 = Fn28022(m, K)
	a = m.M
	R = a6
	bf = K
	bg = a6
	goto h
n:
	dP = Fn11745(m, b+8, v, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	bn = dR
	bo = bm
	goto o
s:
	base.MemoryCopy(m, bw+by+16, bx, Z)
	goto t
u:
	dY = Fn11745(m, b+8, w, 0)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bA = d0
	goto v
d:
	gs = *(*int32)(unsafe.Add(a, uint32(F)+12))
	aV = gs + 1
	gt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aV) < uint32(gt) {
		dr = F
		u = aV
		goto ac
	}
	aW = aV
	goto ab
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac == 0 {
		goto ai
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = d6 + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ad) < uint32(d7) {
		af = ad
		bD = ac
		goto aj
	}
	ae = ad
ak:
	d8 = Fn11745(m, b+8, ae, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+8))
	af = ae
	bD = ea
aj:
	eb = 38
	*(*uint8)(unsafe.Add(a, uint32(af+bD+15))) = uint8(eb)
	ec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ec)+12)) = af
	ed = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bE = ed
	goto y
ai:
	ae = 1
	goto ak
z:
	if i == 0 {
		goto al
	}
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ag = bF + 3
	ee = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ag) < uint32(ee) {
		bH = i
		ai = ag
		bI = bF
		goto am
	}
	ah = ag
an:
	ef = Fn11745(m, b+8, ah, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	bH = bG
	ai = ah
	bI = eh
am:
	bJ = bH + bI
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(bJ)+18)) = uint8(ei)
	ej = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(bJ)+16)) = uint16(ej)
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = ai
	bL = bK
	bM = ai
	goto B
al:
	ah = 3
	goto an
A:
	ak = 1
	goto D
E:
	er = Fn11745(m, b+8, e, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	et = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	bR = et
	bS = bQ
	goto F
G:
	bT = 16
	base.MemoryCopy(m, bR+bS+bT, bP+bT, al)
	goto H
I:
	ew = Fn11745(m, b+8, d, 0)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	bW = bV
	bX = ey
	goto J
K:
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if am != 0 {
		goto ao
	}
	ap = e + 12
	eH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eH) <= uint32(ap) {
		goto ap
	}
	aq = c
	b4 = d
aq:
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ap
	b5 = aq + b4
	eL = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(b5)+24)) = uint8(eL)
	gK = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b5)+16)) = gK
	goto b
ao:
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = an + d
	eC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(eC) <= uint32(ao) {
		goto ar
	}
	b0 = c
	b1 = d
as:
	if an != 0 {
		goto at
	}
au:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = ao
	goto b
ar:
	eD = Fn11745(m, b+8, ao, 0)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = bZ
	b1 = eF
	goto as
at:
	b2 = 16
	base.MemoryCopy(m, b0+b1+b2, am+b2, an)
	goto au
ap:
	eI = Fn11745(m, b+8, ap, 0)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	aq = b3
	b4 = eK
	goto aq
M:
	eN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if eN == x+1 {
		goto av
	}
	b8 = ar
aw:
	j = b8
	goto N
av:
	b8 = q
	goto aw
T:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(s)+8)))
	if cN != 517 {
		goto ax
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	if fP != 64 {
		goto e
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+16)))
	if fQ != 6 {
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	C = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	if c != 0 {
		goto ay
	}
	aI = C
az:
	fT = Fn11745(m, b+8, aI, 0)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(cW)+12))
	D = aI
	cX = cW
	cY = fV
aA:
	if C != 0 {
		goto aB
	}
aC:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c0)+12)) = D
	t = D + 2
	fW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fW) <= uint32(t) {
		goto aD
	}
	c2 = c0
	c3 = D
aE:
	f0 = 14906
	*(*uint16)(unsafe.Add(a, uint32(c3+c2)+16)) = uint16(f0)
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c4)+12)) = t
	f1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aK = aJ + t
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f2) <= uint32(aK) {
		goto aF
	}
	c7 = t
	c8 = c4
aG:
	if aJ != 0 {
		goto aH
	}
aI:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f6)+12)) = aK
	goto b
S:
	fv = *(*int32)(unsafe.Add(a, uint32(k)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+24))
	if fw == 0 {
		goto aJ
	}
	if c == 0 {
		goto aK
	}
	aD = e + 8
	fD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aD) < uint32(fD) {
		cJ = aD
		cK = c
		cL = d
		goto aL
	}
	aE = aD
aM:
	fE = Fn11745(m, b+8, aE, 0)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cJ = aE
	cK = cI
	cL = fG
aL:
	cM = cK + cL
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(cM)+20)) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fJ)+12)) = cJ
	goto b
R:
	if c == 0 {
		goto aN
	}
	ay = e + 4
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) < uint32(e8) {
		r = ay
		cn = c
		goto aO
	}
	az = ay
aP:
	e9 = Fn11745(m, b+8, az, 0)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = az
	cn = fb
aO:
	fc = 39
	*(*uint8)(unsafe.Add(a, uint32(r+cn+15))) = uint8(fc)
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = r
	cp = 10
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	if uint32(cp) <= uint32(cr) {
		goto aQ
	}
	y = cr
aR:
	l = y + r
	fd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fd) <= uint32(l) {
		goto aS
	}
	ct = r
	cu = co
aT:
	if y != 0 {
		goto aU
	}
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = l
	fh = *(*int32)(unsafe.Add(a, uint32(k)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	if uint32(fi) < 11 {
		goto aW
	}
	z = l + 3
	fj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fj) <= uint32(z) {
		goto aX
	}
	cx = aA
	cy = l
aY:
	cz = cx + cy
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(cz)+18)) = uint8(fn)
	fo = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(cz)+16)) = uint16(fo)
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = z
	cB = z
	cC = cA
aZ:
	A = cB + 1
	fp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(fp) <= uint32(A) {
		goto a0
	}
	cD = cC
a1:
	ft = 39
	*(*uint8)(unsafe.Add(a, uint32(cD+A+15))) = uint8(ft)
	fu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fu)+12)) = A
	goto b
O:
	if c == 0 {
		goto a2
	}
	aw = e + 7
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aw) < uint32(e3) {
		ck = aw
		cl = c
		cm = d
		goto a3
	}
	ax = aw
a4:
	e4 = Fn11745(m, b+8, ax, 0)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ck = ax
	cl = cj
	cm = e6
a3:
	*(*int32)(unsafe.Add(a, uint32(cl+cm)+16)) = 1819047278
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e7)+12)) = ck
	goto b
Q:
	if c == 0 {
		goto a5
	}
	au = e + 7
	eY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(au) < uint32(eY) {
		cg = au
		ch = c
		ci = d
		goto a6
	}
	av = au
a7:
	eZ = Fn11745(m, b+8, av, 0)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	cg = av
	ch = cf
	ci = e1
a6:
	*(*int32)(unsafe.Add(a, uint32(ch+ci)+16)) = 1702195828
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = cg
	goto b
P:
	if c == 0 {
		goto a8
	}
	as = e + 8
	eR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(as) < uint32(eR) {
		cb = as
		cc = c
		cd = d
		goto a9
	}
	at = as
ba:
	eS = Fn11745(m, b+8, at, 0)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	cb = at
	cc = ca
	cd = eU
a9:
	ce = cc + cd
	eV = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(ce)+20)) = uint8(eV)
	eW = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(ce)+16)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(eX)+12)) = cb
	goto b
a8:
	at = 5
	goto ba
a5:
	av = 4
	goto a7
a2:
	ax = 4
	goto a4
aN:
	az = 1
	goto aP
aQ:
	y = cp
	goto aR
aS:
	fe = Fn11745(m, b+8, l, 0)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	ct = fg
	cu = cs
	goto aT
aU:
	cv = 16
	base.MemoryCopy(m, ct+cu+cv, cq+cv, y)
	goto aV
aW:
	cB = l
	cC = aA
	goto aZ
aX:
	fk = Fn11745(m, b+8, z, 0)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	cx = cw
	cy = fm
	goto aY
a0:
	fq = Fn11745(m, b+8, A, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cD = fs
	goto a1
aJ:
	if c == 0 {
		goto bb
	}
	aB = e + 5
	fx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aB) < uint32(fx) {
		cF = aB
		cG = c
		cH = d
		goto bc
	}
	aC = aB
bd:
	fy = Fn11745(m, b+8, aC, 0)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	cF = aC
	cG = cE
	cH = fA
bc:
	fB = 23899
	*(*uint16)(unsafe.Add(a, uint32(cG+cH)+16)) = uint16(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = cF
	goto b
bb:
	aC = 2
	goto bd
aK:
	aE = 5
	goto aM
e:
	if c == 0 {
		goto be
	}
	aL = e + 15
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aL) < uint32(f7) {
		db = aL
		aN = c
		dc = d
		goto bf
	}
	aM = aL
bg:
	f8 = Fn11745(m, b+8, aM, 0)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(da)+12))
	db = aM
	aN = da
	dc = ga
bf:
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = db
	dd = aN + dc
	gb = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(dd)+24)) = gb
	gL = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(dd)+16)) = gL
	goto b
ax:
	if cN != 65 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	B = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	if c != 0 {
		goto bh
	}
	aG = B
bi:
	fL = Fn11745(m, b+8, aG, 0)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	cQ = aG
	cR = cP
	cS = fN
bj:
	if B != 0 {
		goto bk
	}
bl:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(fO)+12)) = cQ
	goto b
bh:
	aF = B + d
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) < uint32(fK) {
		cQ = aF
		cR = c
		cS = d
		goto bj
	}
	aG = aF
	goto bi
bk:
	cT = 16
	base.MemoryCopy(m, cR+cS+cT, cO+cT, B)
	goto bl
ay:
	aH = C + d
	fS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aH) < uint32(fS) {
		D = aH
		cX = c
		cY = d
		goto aA
	}
	aI = aH
	goto az
aB:
	cZ = 16
	base.MemoryCopy(m, cX+cY+cZ, cV+cZ, C)
	goto aC
aD:
	fX = Fn11745(m, b+8, t, 0)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = c1
	c3 = fZ
	goto aE
aF:
	f3 = Fn11745(m, b+8, aK, 0)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	c7 = f5
	c8 = c6
	goto aG
aH:
	c9 = 16
	base.MemoryCopy(m, c7+c8+c9, c5+c9, aJ)
	goto aI
be:
	aM = 12
	goto bg
U:
	de = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = de + E
	gd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aP) < uint32(gd) {
		dg = aP
		dh = aO
		di = de
		goto W
	}
	aQ = aP
	goto V
X:
	dj = 16
	base.MemoryCopy(m, dh+di+dj, n+dj, E)
	goto Y
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aS == 0 {
		goto bm
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = dl + 2
	gl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aT) < uint32(gl) {
		dn = aS
		do = aT
		dp = dl
		goto bn
	}
	aU = aT
bo:
	gm = Fn11745(m, b+8, aU, 0)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	dn = dm
	do = aU
	dp = gp
bn:
	gq = 8236
	*(*uint16)(unsafe.Add(a, uint32(dn+dp)+16)) = uint16(gq)
	gr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(gr)+12)) = do
	goto aa
bm:
	aU = 2
	goto bo
f:
	gH = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	gI = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+gH)+16)) = uint8(gI)
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dw = gJ
	goto af
ad:
	gA = Fn11745(m, b+8, aY, 0)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	dt = ds
	du = gC
	goto ae
}
func Fn12442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var ci, e9, f, fa, cj, a5, a6, ck, fb, cl, al, Q, fc, l, fd, fe int32
	var cm, ff, am, cn, fg, fh, fi, fj, fk, co, e, fl, g, R, cp, fm int32
	var j, an, cq, fn, fo, fp, fq, fr, ao, cr, fs, ft, fu, fv, fw, ap int32
	var cs, fx, fy, fz, fA, fB, aq, fC, x, fD, fE, C, D, a7, a8, ct int32
	var cu, ar, fF, a9, as, fG, cv, fH, E, S, fI, cw, cx, ba, bb, cy int32
	var at, cz, cA, bc, cB, fJ, au, fK, cC, fL, h, T, fM, fN, F, bd int32
	var fO, cD, U, V, fP, av, fQ, fR, cE, fS, fT, fU, fV, W, aw, cF int32
	var fW, fX, fY, fZ, f0, cG, cH, be, f1, cI, f2, b, f3, f4, f5, f6 int32
	var f7, f8, f9, ga, gb, gc, bf, gd, ge, gf, gg, gh, bg, cJ, gi, cK int32
	var cL, cM, cN, gj, cO, bh, gk, G, cP, y, gl, ax, ay, gm, az, gn int32
	var cQ, cR, cS, cT, bi, cU, cV, cW, bj, cX, cY, cZ, c0, aA, bk, c1 int32
	var bl, c2, c3, c4, bm, c5, c6, bn, bo, bp, c7, c8, bq, br, bs, c9 int32
	var gp, gq, gr, H, gs, k, gt, gu, da, gv, db, dc, gw, gx, X, dd int32
	var gy, gz, bt, gA, gB, gC, de, gD, gE, bu, gF, gG, bv, df, bw, bx int32
	var dg, gH, dh, aB, aC, di, by, bz, dj, gI, dk, aD, gJ, gK, I, bA int32
	var dl, bB, bC, dm, gL, dn, aE, aF, do, bD, bE, dp, gM, dq, aG, dr int32
	var gN, gO, bF, n, gP, gQ, gR, ds, gS, gT, gU, aH, gV, dt, gW, gX int32
	var gY, gZ, g0, g1, g2, du, g3, g4, dv, g5, g6, dw, g7, g8, g9, q int32
	var r, ha, hb, hc, dx, hd, he, hf, aI, hg, aJ, dy, hh, hi, hj, hk int32
	var hl, Y, hm, c, hn, ho, hp, u, hq, J, hr, d, hs, ht, dz, o int32
	var hu, hv, K, L, bG, bH, dA, dB, aK, hw, bI, aL, hx, dC, hy, N int32
	var Z, hz, dD, dE, bJ, bK, dF, aM, dG, dH, bL, dI, hA, aN, hB, dJ int32
	var hC, i, aa, dK, dL, aO, hD, hE, aP, hF, hG, dM, dN, ab, hH, hI int32
	var hJ, bM, hK, v, hL, hM, hN, hO, dO, hP, hQ, hR, aQ, hS, dP, aR int32
	var aS, aT, hT, aU, hU, dQ, dR, dS, dT, bN, dU, dV, dW, bO, dX, dY int32
	var dZ, d0, aV, bP, d1, bQ, d2, d3, d4, bR, d5, d6, bS, bT, bU, d7 int32
	var d8, bV, bW, bX, d9, hV, hW, hX, O, ea, eb, bY, ec, hY, bZ, ed int32
	var ee, ef, ac, eg, eh, hZ, ad, ei, ae, ej, h0, ek, el, aW, h1, em int32
	var p, en, h2, eo, aX, aY, h3, ep, eq, h4, h5, aZ, h6, h7, h8, er int32
	var h9, es, et, ia, ib, af, eu, ev, ew, ic, id, ex, z, a0, a1, ie int32
	var a2, ig, ey, ez, eA, eB, b0, eC, eD, eE, b1, eF, eG, eH, eI, a3 int32
	var b2, eJ, b3, eK, eL, eM, b4, eN, eO, b5, b6, b7, eP, eQ, b8, b9 int32
	var ca, eR, ih, ii, ij, P, eS, eT, cb, ik, ag, eU, eV, eW, eX, il int32
	var im, cc, in, eY, eZ, a4, io, ip, ah, iq, ir, is, ai, it, e0, cd int32
	var ce, cf, cg, ch, e1, iu, e2, aj, e3, e4, e5, e6, e7, iv, iw, s int32
	var t, ix, A, e8, iy, iz, ak int32
	var w, B int64
	_, _, _, _, _, _, _, _ = fM, gF, hD, hH, ic, il, io, iv
	ci = 0
	e9 = m.G0
	f = e9 - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ci
	if l0 == ci {
		ak = f
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if fa == 0 {
		ak = f
		goto k
	}
	cj = 8894202
	if l2 == cj {
		goto U
	}
	if l2 == 0 {
		goto V
	}
	a5 = l2
	a6 = cj
W:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ck != fb {
		goto X
	}
	cl = 1
	if ck != 0 {
		a5 = a5 + cl
		a6 = a6 + cl
		goto W
	}
	al = 1
w:
	if l3 == 2 {
		goto E
	}
	if al == 0 {
		goto E
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	Fn12393(m, l0, 1, 540, 2, Q, Q, Q, Q, 9329665, f+16)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
E:
	l = Fn12467(m, l2, f+28)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if l == 0 {
		goto Y
	}
Z:
	cm = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = cm
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch ff - cm {
	case 0:
		co = 44
		goto F
	case 1:
		goto aa
	default:
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	cn = 1
	Fn12393(m, l0, cn, cn, 3, l, am, am, am, 9306266, f)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fi = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fi].(func(*base.Module, int32))(m, fh)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	Fn12608(m, l6)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	ak = f
k:
	m.G0 = ak + 32
	return
U:
	al = 1
	goto w
V:
	al = 0
	goto w
X:
	al = 0
	goto w
a:
	return
Y:
	Fn12391(m, l0)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto Z
F:
	e = l0 + 108
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(fl+co)))
	R = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cp = 0
	fm = m.G0
	j = fm - 32
	m.G0 = j
	if g == cp {
		goto ab
	}
	if l == 0 {
		goto ac
	}
	if l1 == 0 {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if aq != 0 {
		goto ae
	}
	x = 0
af:
	if e == 0 {
		goto ag
	}
	if l5 == 0 {
		goto ah
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if fD&4 == 0 {
		goto ai
	}
	if aq != 0 {
		goto aj
	}
	C = 0
ak:
	switch l3 - 2 {
	case 0, 1, 3, 8:
		goto al
	case 2, 4:
		goto am
	case 5:
		goto an
	case 6, 7:
		goto ao
	default:
		h = 1
	}
b:
	T = h
l:
	if T != 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = l5
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1
	fM = Fn12600(m, e, g, 500, 2, l1, l, l5, 0, 9320176, j+16)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = 0
	F = cp
m:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bd == 0 {
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	if fO != g {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+44))
	if cD == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(cD)+44))
	if U == 0 {
		goto h
	}
	V = 0
	fP = m.G0
	av = fP - 16
	m.G0 = av
	if U == V {
		W = V
		goto n
	}
	if l == 0 {
		W = V
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fQ == 0 {
		W = V
		goto n
	}
	fR = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cE = 0
	fS = Fn12291(m, fR, l, R, l1, cE)
	a = m.M
	fT = Fn12292(m, U, l, R, l1, fS, av+12)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if fU == cE {
		W = V
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	W = fV
n:
	m.G0 = av + 16
	if W == 0 {
		goto h
	}
	if l6 == 0 {
		goto i
	}
	aw = l6
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	fW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fX = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fX].(func(*base.Module, int32))(m, fW)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fZ].(func(*base.Module, int32))(m, aw)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if cF != 0 {
		aw = cF
		goto aq
	}
	c = 0
f:
	m.G0 = j + 32
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if hn == 0 {
		goto ar
	}
as:
	if c == 0 {
		A = f
		goto o
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ho == 0 {
		A = f
		goto o
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if hp == 0 {
		A = f
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if hq == 0 {
		A = f
		goto o
	}
	J = 0
	hr = m.G0
	d = hr - 112
	m.G0 = d
	if u == J {
		s = J
		t = f
		goto d
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if hs == 0 {
		goto at
	}
au:
	if c == 0 {
		goto av
	}
	dz = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if o == 0 {
		aP = dz
		goto G
	}
	hu = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if u != 0 {
		goto aw
	}
	K = 0
ax:
	switch hu - 2 {
	case 0, 1, 3, 8:
		goto ay
	case 2, 4:
		goto az
	case 5:
		goto aA
	case 6, 7:
		goto aB
	default:
		i = 1
	}
c:
	aa = i
p:
	if aa != 0 {
		aP = dz
		goto G
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = dK
	hD = Fn12600(m, e, c, 500, 2, dK, dL, aO, aO, 9324104, d+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	aP = aO
G:
	hF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hF != 2 {
		ai = aP
		goto H
	}
	hG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if hG&-2 != 2 {
		goto aC
	}
	bM = aP
aD:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	v = Fn12467(m, hK, d+108)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	if v == 0 {
		goto aE
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if dP == 0 {
		goto aF
	}
	aR = *(*int32)(unsafe.Add(a, uint32(dP)+40))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+108))
	aT = 0
	hT = m.G0
	aU = hT - 16
	m.G0 = aU
	if aR == aT {
		O = aT
		goto q
	}
	if v == 0 {
		O = aT
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if hU == 0 {
		O = aT
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	dR = base.I32_rotl(dQ, int32(15))
	dS = dQ ^ 15104
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if dT != 0 {
		goto aG
	}
	dZ = dR
	d0 = dS
aH:
	aV = d0 * 9
	bP = base.I32_rotl(dZ+aV, int32(7)) * 5
	if aS == 0 {
		bS = bP
		bT = aV
		goto I
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if d1 == 0 {
		bS = bP
		bT = aV
		goto I
	}
	bQ = aS + 1
	d2 = d1
	d3 = bP
	d4 = aV
aI:
	bR = (d4 + d2&255) * 9
	d5 = base.I32_rotl(bR+d3, int32(7)) * 5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if d6 != 0 {
		bQ = bQ + 1
		d2 = d6
		d3 = d5
		d4 = bR
		goto aI
	}
	bS = d5
	bT = bR
I:
	bU = 0
	d7 = bT * 9
	d8 = 5
	bV = base.I32_rotl(bS+d7, int32(7)) * d8
	bW = bV ^ d7 + base.I32_rotl(bV, int32(14))
	bX = bW ^ bV + base.I32_rotl(bW, int32(26))
	d9 = bX ^ bW + base.I32_rotl(bX, d8)
	hV = Fn12292(m, aR, v, aS, bU, d9^bX+base.I32_rotl(d9, int32(24)), aU+12)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if hW == bU {
		O = bU
		goto q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	O = hX
q:
	m.G0 = aU + 16
	if O != 0 {
		goto aJ
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if ef == ee {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ef)+44))
	eg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eh = 0
	hZ = m.G0
	ad = hZ - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 8850
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = d + 104
	if ac == eh {
		goto J
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ei == 0 {
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ac)))
	ej = ae + ei*20
	h0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if h0 == 0 {
		goto aK
	}
	ek = ae
aL:
	el = ek + 20
	if uint32(el) < uint32(ej) {
		goto aM
	}
	aW = ae
aN:
	h1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if h1 != 0 {
		ek = aW
		goto aL
	}
	em = aW
aO:
	p = em
	en = eh
aP:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h2 == 0 {
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if eo == 0 {
		goto g
	}
	aX = eo
y:
	aY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if eg != 0 {
		goto aQ
	}
aR:
	ep = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Fn12302(m, aX, ad+8, ep, eq, aY)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h5 == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aZ == 0 {
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if h6 != ep {
		aX = aZ
		goto y
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h7 != eq {
		aX = aZ
		goto y
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if h8 != aY {
		aX = aZ
		goto y
	}
g:
	er = p + 20
	if uint32(ej) <= uint32(er) {
		goto aS
	}
	es = er
aT:
	et = en + 1
	ia = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if uint32(et) < uint32(ia) {
		p = es
		en = et
		goto aP
	}
J:
	m.G0 = ad + 16
	ib = *(*int32)(unsafe.Add(a, uint32(d)+104))
	af = ib
K:
	if af < 2 {
		goto x
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ev
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eu
	ew = 0
	ic = Fn12600(m, e, c, 514, 2, eu, ev, ew, af, 9314812, d+48)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ah = ew
r:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ir = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ir].(func(*base.Module, int32))(m, iq)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	ai = ah
H:
	it = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if it == 0 {
		goto aU
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e0 == 0 {
		goto aV
	}
	cd = e0
aW:
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if ce == cf {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if cf == 0 {
		goto aZ
	}
	cg = ce
	ch = cf
a0:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if e1 != iu {
		goto a1
	}
	e2 = 1
	if e1 != 0 {
		cg = cg + e2
		ch = ch + e2
		goto a0
	}
	aj = 1
s:
	if aj != 0 {
		goto a2
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if e3 != 0 {
		cd = e3
		goto aW
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(d))) = e4
	e7 = 0
	iv = Fn12600(m, e, c, 502, 2, e4, e5, e6, e7, 9306752, d)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	s = e7
	t = f
d:
	m.G0 = d + 112
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ix & s
	A = t
o:
	e8 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	if e8 == 0 {
		ak = A
		goto k
	}
	iy = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[iy].(func(*base.Module, int32))(m, e8)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	ak = A
	goto k
aa:
	co = 48
	goto F
i:
	c = 0
	goto f
ab:
	if l6 == 0 {
		goto i
	}
	an = l6
a3:
	cq = *(*int32)(unsafe.Add(a, uint32(an)))
	fn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fo = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fo].(func(*base.Module, int32))(m, fn)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fq].(func(*base.Module, int32))(m, an)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if cq != 0 {
		an = cq
		goto a3
	}
	c = 0
	goto f
ac:
	if l6 == 0 {
		goto i
	}
	ao = l6
a4:
	cr = *(*int32)(unsafe.Add(a, uint32(ao)))
	fs = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ft = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ft].(func(*base.Module, int32))(m, fs)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fv].(func(*base.Module, int32))(m, ao)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if cr != 0 {
		ao = cr
		goto a4
	}
	c = 0
	goto f
ad:
	if l6 == 0 {
		goto i
	}
	ap = l6
a5:
	cs = *(*int32)(unsafe.Add(a, uint32(ap)))
	fx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	fy = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fy].(func(*base.Module, int32))(m, fx)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[fA].(func(*base.Module, int32))(m, ap)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if cs != 0 {
		ap = cs
		goto a5
	}
	c = 0
	goto f
ae:
	fC = *(*int32)(unsafe.Add(a, uint32(aq)+80))
	x = fC
	goto af
ag:
	F = l5
	goto m
ah:
	F = l5
	goto m
ai:
	F = l5
	goto m
aj:
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+92))
	C = fE & 4
	goto ak
a6:
	T = base.B2i32(cy == 0)
	goto l
an:
	au = 0
	if l5 == au {
		h = au
		goto b
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fK == 0 {
		h = au
		goto b
	}
	cC = Fn12324(m, l5, -1, C|2)
	a = m.M
	if cC == 0 {
		h = au
		goto b
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	T = base.B2i32(fL == 0)
	goto l
ao:
	E = 0
	if l5 == E {
		h = E
		goto b
	}
	S = l5
a7:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cw = fI - 9
	if 23 < uint32(cw) {
		goto L
	}
	if int32(1)<<(uint(cw)%32)&8388627 == 0 {
		goto L
	}
	S = S + 1
	goto a7
al:
	as = 0
	if l5 == as {
		h = as
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	if fG == 0 {
		h = as
		goto b
	}
	cv = Fn12324(m, l5, -1, C)
	a = m.M
	if cv == 0 {
		h = as
		goto b
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	T = base.B2i32(fH == 0)
	goto l
am:
	D = 0
	if l5 == D {
		h = D
		goto b
	}
	a7 = Fn12324(m, l5, -1, C)
	a = m.M
	if a7 == 0 {
		h = D
		goto b
	}
	if a7 == l5 {
		h = D
		goto b
	}
	a8 = a7
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ct != 32 {
		T = base.B2i32(ct == 0)
		goto l
	}
	cu = a8
a9:
	ar = cu + 1
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if fF == 32 {
		cu = ar
		goto a9
	}
	a9 = Fn12324(m, ar, -1, C)
	a = m.M
	if a9 == 0 {
		h = D
		goto b
	}
	if a9 != ar {
		a8 = a9
		goto a8
	}
	h = D
	goto b
ba:
	cx = C | 2
	ba = Fn12324(m, S, -1, cx)
	a = m.M
	if ba == 0 {
		h = E
		goto b
	}
	if S == ba {
		h = E
		goto b
	}
	bb = ba
bb:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if cy != 32 {
		goto a6
	}
	at = bb
	cz = 32
bc:
	cA = cz & 255
	if cA != 32 {
		goto bd
	}
	cB = at + 1
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	at = cB
	cz = fJ
	goto bc
L:
	goto ba
bd:
	if cA == 0 {
		h = 1
		goto b
	}
	bc = Fn12324(m, at, -1, cx)
	a = m.M
	if bc == 0 {
		h = E
		goto b
	}
	if at != bc {
		bb = bc
		goto bb
	}
	h = E
	goto b
ap:
	F = l5
	goto m
h:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if cG == 0 {
		goto be
	}
	cI = cG
bf:
	f2 = *(*int32)(unsafe.Add(a, _consts[46]))
	b = m.T0[f2].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if b == 0 {
		goto bg
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f4
	if x != 0 {
		goto bh
	}
	f9 = Fn12689(m, l)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f9
	gb = Fn12689(m, l1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	bf = gb
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	gd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gd == 0 {
		q = b
		r = l6
		goto e
	}
	if bf == 0 {
		q = b
		r = l6
		goto e
	}
	if R != 0 {
		goto bj
	}
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	if F == 0 {
		goto M
	}
	cJ = Fn12689(m, F)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cJ
	if cJ != 0 {
		goto M
	}
	q = b
	r = 0
e:
	if e != 0 {
		goto bl
	}
	aI = 0
	Fn12269(m, aI, aI, aI, 23, aI)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
N:
	if r == 0 {
		Y = q
		goto t
	}
	aJ = r
bm:
	dy = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hh = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hi = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[hi].(func(*base.Module, int32))(m, hh)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	hk = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[hk].(func(*base.Module, int32))(m, aJ)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	if dy != 0 {
		aJ = dy
		goto bm
	}
	Y = q
t:
	Fn12610(m, Y)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	goto i
be:
	cH = 0
	be = Fn12286(m, cH, x)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = be
	if be == 0 {
		q = cH
		r = l6
		goto e
	}
	cI = be
	goto bf
bg:
	q = 0
	r = l6
	goto e
bh:
	f5 = Fn12225(m, x, l, -1)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f5
	f7 = Fn12225(m, x, l1, -1)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	bf = f7
	goto bi
bj:
	if x != 0 {
		goto bn
	}
	gg = Fn12689(m, R)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bg = gg
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	if bg == 0 {
		q = b
		r = l6
		goto e
	}
	goto bk
bn:
	ge = Fn12225(m, x, R, -1)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	bg = ge
	goto bo
M:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if cL == cK {
		goto bp
	}
	G = cL
bq:
	cP = 0
	y = Fn12467(m, l1, j+28)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	if y == 0 {
		n = cP
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ay = 0
	gm = m.G0
	az = gm - 16
	m.G0 = az
	if G == ay {
		H = ay
		goto u
	}
	if y == 0 {
		H = ay
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if gn == 0 {
		H = ay
		goto u
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	cR = base.I32_rotl(cQ, int32(15))
	cS = cQ ^ 15104
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if cT != 0 {
		goto br
	}
	cZ = cR
	c0 = cS
bs:
	aA = c0 * 9
	bk = base.I32_rotl(cZ+aA, int32(7)) * 5
	if ax == 0 {
		bn = bk
		bo = aA
		goto O
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if c1 == 0 {
		bn = bk
		bo = aA
		goto O
	}
	bl = ax + 1
	c2 = c1
	c3 = bk
	c4 = aA
bt:
	bm = (c4 + c2&255) * 9
	c5 = base.I32_rotl(bm+c3, int32(7)) * 5
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if c6 != 0 {
		bl = bl + 1
		c2 = c6
		c3 = c5
		c4 = bm
		goto bt
	}
	bn = c5
	bo = bm
O:
	bp = 0
	c7 = bo * 9
	c8 = 5
	bq = base.I32_rotl(bn+c7, int32(7)) * c8
	br = bq ^ c7 + base.I32_rotl(bq, int32(14))
	bs = br ^ bq + base.I32_rotl(br, int32(26))
	c9 = bs ^ br + base.I32_rotl(bs, c8)
	gp = Fn12292(m, G, y, ax, bp, c9^bs+base.I32_rotl(c9, int32(24)), az+12)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if gq == bp {
		H = bp
		goto u
	}
	gr = *(*int32)(unsafe.Add(a, uint32(gp)+16))
	H = gr
u:
	m.G0 = az + 16
	if H == 0 {
		goto bu
	}
	X = H
bv:
	dd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if dd != 0 {
		goto bw
	}
bx:
	bt = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	de = Fn12290(m, cI, gA, gB, gC, b, bt, bt)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	if de <= 0 {
		goto by
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = 8527647
	if bv == df {
		goto bz
	}
	if bv == 0 {
		goto bA
	}
	bw = bv
	bx = df
bB:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if dg != gH {
		goto bC
	}
	dh = 1
	if dg != 0 {
		bw = bw + dh
		bx = bx + dh
		goto bB
	}
	aB = 1
z:
	if aB == 0 {
		goto bD
	}
bE:
	gJ = *(*int32)(unsafe.Add(a, uint32(X)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gJ
bF:
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = b
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	bF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bF == 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	c = b
	goto f
j:
	if e != 0 {
		goto bI
	}
	aH = 0
	Fn12269(m, aH, aH, aH, 23, aH)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
P:
	dt = 0
	gW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gX = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[gX].(func(*base.Module, int32))(m, gW)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if n == 0 {
		q = b
		r = dt
		goto e
	}
	Fn12516(m, n)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+40))
	Fn12602(m, g0, g1)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if du != 0 {
		goto bJ
	}
bK:
	dv = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if dv != 0 {
		goto bL
	}
bM:
	dw = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if dw != 0 {
		goto bN
	}
bO:
	g8 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[g8].(func(*base.Module, int32))(m, n)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	q = b
	r = dt
	goto e
bp:
	cM = 0
	cN = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cN != 0 {
		goto bP
	}
	cO = 0
bQ:
	bh = Fn12286(m, cM, cO)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = bh
	if bh == 0 {
		n = cM
		goto j
	}
	G = bh
	goto bq
bP:
	gj = *(*int32)(unsafe.Add(a, uint32(cN)+80))
	cO = gj
	goto bQ
br:
	bi = y + 1
	cU = cT
	cV = cR
	cW = cS
bR:
	bj = (cW + cU&255) * 9
	cX = base.I32_rotl(bj+cV, int32(7)) * 5
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if cY != 0 {
		bi = bi + 1
		cU = cY
		cV = cX
		cW = bj
		goto bR
	}
	cZ = cX
	c0 = bj
	goto bs
bu:
	gs = *(*int32)(unsafe.Add(a, _consts[46]))
	k = m.T0[gs].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	if k == 0 {
		n = cP
		goto j
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 15
	gu = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = gu
	da = Fn12689(m, y)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = da
	if da == 0 {
		goto bS
	}
	db = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = db
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dc
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dc
	gw = Fn12293(m, G, y, db, k)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	if gw <= 0 {
		n = k
		goto j
	}
	X = k
	goto bv
bS:
	n = k
	goto j
bw:
	gy = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[gy].(func(*base.Module, int32))(m, dd)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	goto bx
by:
	if de < 0 {
		q = b
		r = bt
		goto e
	}
	if e == 0 {
		Y = b
		goto t
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if gE&4 == 0 {
		Y = b
		goto t
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	gF = Fn12600(m, e, g, 501, 1, l, l1, bu, bu, 9325434, j)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	Y = b
	goto t
Q:
	gK = *(*int32)(unsafe.Add(a, uint32(X)+44))
	I = gK
bT:
	if I == 0 {
		goto bU
	}
	bA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dl = 8527647
	if bA == dl {
		goto bV
	}
	if bA == 0 {
		goto bW
	}
	bB = bA
	bC = dl
bX:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if dm != gL {
		goto bY
	}
	dn = 1
	if dm != 0 {
		bB = bB + dn
		bC = bC + dn
		goto bX
	}
	aE = 1
A:
	if aE == 0 {
		goto bZ
	}
b0:
	dr = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if dr != 0 {
		I = dr
		goto bT
	}
R:
	gN = *(*int32)(unsafe.Add(a, uint32(I)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gN
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = b
	goto bG
bz:
	aB = 1
	goto z
bA:
	aB = 0
	goto z
bC:
	aB = 0
	goto z
bD:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto Q
	}
	di = 8527647
	if aC == di {
		goto b1
	}
	if aC == 0 {
		goto b2
	}
	by = aC
	bz = di
b3:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	if dj != gI {
		goto b4
	}
	dk = 1
	if dj != 0 {
		by = by + dk
		bz = bz + dk
		goto b3
	}
	aD = 1
B:
	if aD == 0 {
		goto Q
	}
	goto bE
b1:
	aD = 1
	goto B
b2:
	aD = 0
	goto B
b4:
	aD = 0
	goto B
bU:
	gO = *(*int32)(unsafe.Add(a, uint32(X)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gO
	goto bF
bV:
	aE = 1
	goto A
bW:
	aE = 0
	goto A
bY:
	aE = 0
	goto A
bZ:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto R
	}
	do = 8527647
	if aF == do {
		goto b5
	}
	if aF == 0 {
		goto b6
	}
	bD = aF
	bE = do
b7:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if dp != gM {
		goto b8
	}
	dq = 1
	if dp != 0 {
		bD = bD + dq
		bE = bE + dq
		goto b7
	}
	aG = 1
C:
	if aG == 0 {
		goto R
	}
	goto b0
b5:
	aG = 1
	goto C
b6:
	aG = 0
	goto C
b8:
	aG = 0
	goto C
bH:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	c = b
	goto f
bI:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if gP&2 != 0 {
		goto b9
	}
	ds = 0
	gS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12269(m, ds, gS, gT, 23, ds)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	goto P
b9:
	gQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12391(m, gQ)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto P
bJ:
	g3 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[g3].(func(*base.Module, int32))(m, du)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	goto bK
bL:
	g5 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[g5].(func(*base.Module, int32))(m, dv)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	goto bM
bN:
	Fn12868(m, dw)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	goto bO
bl:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if ha&2 != 0 {
		goto ca
	}
	dx = 0
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	he = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12269(m, dx, hd, he, 23, dx)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	goto N
ca:
	hb = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12391(m, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto N
ar:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto as
at:
	ht = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if ht == 0 {
		s = J
		t = f
		goto d
	}
	goto au
av:
	s = 1
	t = f
	goto d
aw:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+92))
	K = hv & 4
	goto ax
cb:
	aa = base.B2i32(dF == 0)
	goto p
aA:
	aN = 0
	if o == aN {
		i = aN
		goto c
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hB == 0 {
		i = aN
		goto c
	}
	dJ = Fn12324(m, o, -1, K|2)
	a = m.M
	if dJ == 0 {
		i = aN
		goto c
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	aa = base.B2i32(hC == 0)
	goto p
aB:
	N = 0
	if o == N {
		i = N
		goto c
	}
	Z = o
cc:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	dD = hz - 9
	if 23 < uint32(dD) {
		goto S
	}
	if int32(1)<<(uint(dD)%32)&8388627 == 0 {
		goto S
	}
	Z = Z + 1
	goto cc
ay:
	aL = 0
	if o == aL {
		i = aL
		goto c
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if hx == 0 {
		i = aL
		goto c
	}
	dC = Fn12324(m, o, -1, K)
	a = m.M
	if dC == 0 {
		i = aL
		goto c
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	aa = base.B2i32(hy == 0)
	goto p
az:
	L = 0
	if o == L {
		i = L
		goto c
	}
	bG = Fn12324(m, o, -1, K)
	a = m.M
	if bG == 0 {
		i = L
		goto c
	}
	if bG == o {
		i = L
		goto c
	}
	bH = bG
cd:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if dA != 32 {
		aa = base.B2i32(dA == 0)
		goto p
	}
	dB = bH
ce:
	aK = dB + 1
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if hw == 32 {
		dB = aK
		goto ce
	}
	bI = Fn12324(m, aK, -1, K)
	a = m.M
	if bI == 0 {
		i = L
		goto c
	}
	if bI != aK {
		bH = bI
		goto cd
	}
	i = L
	goto c
cf:
	dE = K | 2
	bJ = Fn12324(m, Z, -1, dE)
	a = m.M
	if bJ == 0 {
		i = N
		goto c
	}
	if Z == bJ {
		i = N
		goto c
	}
	bK = bJ
cg:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if dF != 32 {
		goto cb
	}
	aM = bK
	dG = 32
ch:
	dH = dG & 255
	if dH != 32 {
		goto ci
	}
	dI = aM + 1
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	aM = dI
	dG = hA
	goto ch
S:
	goto cf
ci:
	if dH == 0 {
		i = 1
		goto c
	}
	bL = Fn12324(m, aM, -1, dE)
	a = m.M
	if bL == 0 {
		i = N
		goto c
	}
	if aM != bL {
		bK = bL
		goto cg
	}
	i = N
	goto c
aC:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = dM
	hH = Fn12600(m, e, c, 512, 2, dM, dN, ab, ab, 9329703, d - -64)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hJ != 2 {
		ai = ab
		goto H
	}
	bM = ab
	goto aD
aE:
	if e != 0 {
		goto cj
	}
	aQ = 0
	Fn12269(m, aQ, aQ, aQ, 23, aQ)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	s = J
	t = f
	goto d
cj:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if hM&2 != 0 {
		goto ck
	}
	dO = 0
	hP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12269(m, dO, hP, hQ, 23, dO)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	s = J
	t = f
	goto d
ck:
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn12391(m, hN)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	s = J
	t = f
	goto d
x:
	ex = *(*int32)(unsafe.Add(a, uint32(u)+48))
	if ex == 0 {
		ah = bM
		goto r
	}
	z = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(ex)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+108))
	ie = m.G0
	a2 = ie - 16
	m.G0 = a2
	if a0 == z {
		P = z
		goto v
	}
	if v == 0 {
		P = z
		goto v
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ig == 0 {
		P = z
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	ez = base.I32_rotl(ey, int32(15))
	eA = ey ^ 15104
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eB != 0 {
		goto cl
	}
	eH = ez
	eI = eA
cm:
	a3 = eI * 9
	b2 = base.I32_rotl(eH+a3, int32(7)) * 5
	if a1 == 0 {
		b5 = b2
		b6 = a3
		goto T
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if eJ == 0 {
		b5 = b2
		b6 = a3
		goto T
	}
	b3 = a1 + 1
	eK = eJ
	eL = b2
	eM = a3
cn:
	b4 = (eM + eK&255) * 9
	eN = base.I32_rotl(b4+eL, int32(7)) * 5
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if eO != 0 {
		b3 = b3 + 1
		eK = eO
		eL = eN
		eM = b4
		goto cn
	}
	b5 = eN
	b6 = b4
T:
	b7 = 0
	eP = b6 * 9
	eQ = 5
	b8 = base.I32_rotl(b5+eP, int32(7)) * eQ
	b9 = b8 ^ eP + base.I32_rotl(b8, int32(14))
	ca = b9 ^ b8 + base.I32_rotl(b9, int32(26))
	eR = ca ^ b9 + base.I32_rotl(ca, eQ)
	ih = Fn12292(m, a0, v, a1, b7, eR^ca+base.I32_rotl(eR, int32(24)), a2+12)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if ii == b7 {
		P = b7
		goto v
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	P = ij
v:
	m.G0 = a2 + 16
	if P == 0 {
		cc = z
		goto D
	}
	eS = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if eS == 0 {
		cc = z
		goto D
	}
	eT = z
	cb = eS
co:
	ik = *(*int32)(unsafe.Add(a, uint32(cb)+40))
	ag = eT + base.B2i32(ik == 2)
	eU = *(*int32)(unsafe.Add(a, uint32(cb)+36))
	if eU != 0 {
		eT = ag
		cb = eU
		goto co
	}
	if uint32(ag) < 2 {
		cc = ag
		goto D
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = eW
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = eV
	eX = 0
	il = Fn12600(m, e, c, 514, 2, eV, eW, eX, ag, 9314665, d+32)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	ah = eX
	goto r
aF:
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	goto x
aG:
	bN = v + 1
	dU = dT
	dV = dR
	dW = dS
cp:
	bO = (dW + dU&255) * 9
	dX = base.I32_rotl(bO+dV, int32(7)) * 5
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if dY != 0 {
		bN = bN + 1
		dU = dY
		dV = dX
		dW = bO
		goto cp
	}
	dZ = dX
	d0 = bO
	goto aH
aJ:
	ea = *(*int32)(unsafe.Add(a, uint32(O)+44))
	if ea == 0 {
		goto cq
	}
	bY = ea
	ec = 0
cr:
	hY = *(*int32)(unsafe.Add(a, uint32(bY)+40))
	bZ = ec + base.B2i32(hY == 2)
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+36))
	if ed != 0 {
		bY = ed
		ec = bZ
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = bZ
	af = bZ
	goto K
cq:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = eb
	af = eb
	goto K
aK:
	em = ae
	goto aO
aM:
	aW = el
	goto aN
aQ:
	if aY == 0 {
		goto g
	}
	h3 = Fn28015(m, eg, aY)
	a = m.M
	if h3 != 0 {
		goto g
	}
	goto aR
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	es = h9
	goto aT
D:
	in = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if in+cc < 2 {
		ah = bM
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eZ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eY
	io = Fn12600(m, e, c, 514, 2, eY, eZ, a4, a4, 9314733, d+16)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	ah = a4
	goto r
cl:
	b0 = v + 1
	eC = eB
	eD = ez
	eE = eA
cs:
	b1 = (eE + eC&255) * 9
	eF = base.I32_rotl(b1+eD, int32(7)) * 5
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eG != 0 {
		b0 = b0 + 1
		eC = eG
		eD = eF
		eE = b1
		goto cs
	}
	eH = eF
	eI = b1
	goto cm
aU:
	s = ai
	t = f
	goto d
aV:
	s = ai
	t = f
	goto d
aX:
	aj = 1
	goto s
aY:
	aj = 0
	goto s
aZ:
	aj = 0
	goto s
a1:
	aj = 0
	goto s
a2:
	s = ai
	t = f
	goto d
}
func Fn13009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var t, cp, b, D, a7, at, a8, cq, au, a9, E, cr, ba, cs, ct, cu int32
	var bb, cv, bc, cw, F, cx, bd, cy, cz, d, cA, e, cB, T, cC, cD int32
	var be, bf, av, bg, cE, aw, ax, ay, bh, cF, bi, G, U, cG, cH, u int32
	var az, aA, aB, bj, cI, bk, H, V, cJ, cK, bl, bm, cL, aC, bn, I int32
	var cM, cN, cO, cP, bo, h, W, aD, aE, bp, cQ, bq, J, cR, cS, aF int32
	var cT, cU, cV, br, bs, cW, aG, bt, X, cX, cY, cZ, bu, aH, c0, c1 int32
	var K, L, q, i, Y, bv, f, c2, bw, c3, bx, c4, c5, by, c6, Z int32
	var c7, aI, c8, bz, c9, aa, bA, bB, da, db, dc, bC, dd, bD, de, ab int32
	var df, bE, dg, dh, di, dj, ac, dk, ad, dl, bF, dm, dn, bG, bH, do int32
	var dp, dq, dr, ds, bI, ae, v, bJ, af, dt, bK, o, w, j, du, dv int32
	var bL, dw, bM, aJ, dx, dy, dz, bN, x, ag, bO, y, aK, bP, aL, bQ int32
	var dA, dB, dC, aM, bR, aN, aO, bS, dD, bT, ah, dE, aP, bU, aQ, aR int32
	var bV, dF, bW, ai, dG, dH, bX, dI, bY, dJ, aj, dK, bZ, dL, dM, aS int32
	var dN, dO, dP, dQ, dR, dS, r, dT, s, dU, dV, dW, dX, aT, dY, dZ int32
	var b0, N, d0, d1, d2, d3, c, d4, ak, d5, d6, al, d7, am, d8, d9 int32
	var an, ea, ao, eb, aU, b1, ec, ed, ee, ef, eg, aV, eh, ei, b2, O int32
	var ej, ek, el, aW, em, z, en, eo, ep, eq, er, b3, b4, b5, es, b6 int32
	var ap, et, b7, b8, eu, ev, aX, ew, b9, ca, ex, ey, ez, eA, eB, eC int32
	var aY, eD, eE, cb, P, eF, eG, eH, aZ, eI, eJ, cc, cd, a0, eK, k int32
	var Q, ce, eL, cf, a1, eM, eN, a2, eO, eP, cg, a3, eQ, p, R, ch int32
	var eR, ci, a4, eS, eT, a5, eU, eV, cj, a6, l, eW, aq, eX, ar, eY int32
	var eZ, ck, e0, A, e1, B, S, g, e2, e3, cl, e4, cm, e5, as, e6 int32
	var cn, e7, e8, e9, fa, n int32
	var co, C int64
	t = 0
	cp = m.G0
	b = cp - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l9))) = t
	switch l1 - 1 {
	case 0:
		goto N
	case 1:
		D = 3050
		goto l
	case 2:
		goto O
	default:
		q = l2
		i = t
		Y = t
	}
s:
	if l3 != 0 {
		goto P
	}
	if q|l4 != 0 {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ad = 0
	Fn13013(m, l0, ad, 1758, 2, ad, ad, ad, 9339750, b)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	n = -1
d:
	m.G0 = b + 16
	return n
h:
	if l3 != 0 {
		goto t
	}
	Fn12484(m, v)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if i == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
t:
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = fa
	goto d
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn13006(m, b+12, l0, l6)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = Fn12703(m, e3, 8468644)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = Fn12703(m, cl, 9344683)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	as = 0
	Fn12997(m, l0, 2, 1759, l6, as, cm, ae, as, as, as)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cn == 0 {
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[e7].(func(*base.Module, int32))(m, cn)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l9))) = g
	n = 0
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = B
	g = B
	goto b
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	at = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if at == 0 {
		K = l2
		L = t
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if a8 <= 0 {
		K = l2
		L = t
		goto f
	}
	if l2 == 0 {
		d = t
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(at)))
	au = cq
	a9 = a8
S:
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	cr = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if cr == l2 {
		goto T
	}
	ba = a9 - 1
	if ba != 0 {
		au = au + 4
		a9 = ba
		goto S
	}
	d = 0
u:
	cA = *(*int32)(unsafe.Add(a, _consts[46]))
	e = m.T0[cA].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if e == 0 {
		goto U
	}
	co = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(e))) = co
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	be = *(*int32)(unsafe.Add(a, uint32(cD)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	if bf == 0 {
		goto V
	}
	av = bf
W:
	bg = *(*int32)(unsafe.Add(a, uint32(av)))
	if bg != 0 {
		av = bg
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	if l1 == 1 {
		goto Y
	}
	if d == 0 {
		K = l2
		L = e
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cH == 0 {
		aF = l2
		goto v
	}
	if l2 != 0 {
		goto Z
	}
	u = 8609415
aa:
	az = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == az {
		goto ab
	}
	if u == 0 {
		goto ac
	}
	if az == 0 {
		goto ad
	}
	aA = u
	aB = az
ae:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bj != cI {
		goto af
	}
	bk = 1
	if bj != 0 {
		aA = aA + bk
		aB = aB + bk
		goto ae
	}
	H = 1
i:
	if H != 0 {
		aF = u
		goto v
	}
	V = 0
	Fn12996(m, l0, D, l6, V, 8903800, u, V, V, V)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	g = d
	goto b
N:
	D = 3082
	goto l
O:
	D = 3081
	goto l
f:
	q = K
	i = 0
	Y = L
	goto s
T:
	cs = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if cs != E {
		d = E
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn13006(m, b+12, l0, l6)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = Fn12703(m, cu, 8770911)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = Fn12703(m, bb, 9344683)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	F = 0
	Fn12997(m, l0, 2, D, l6, F, bc, F, F, F, F)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bd == 0 {
		g = E
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[cy].(func(*base.Module, int32))(m, bd)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		g = E
		goto b
	}
a:
	return 0
U:
	T = 0
	Fn12269(m, T, T, T, 16, T)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	n = -1
	goto d
V:
	*(*int32)(unsafe.Add(a, uint32(be)+24)) = e
	goto X
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c0 == 0 {
		q = l2
		i = h
		Y = e
		goto s
	}
	Fn12994(m, l0, 8964620, 8483937)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	n = -1
	goto d
v:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cT != 0 {
		B = d
		S = e
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cU == l7 {
		B = d
		S = e
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	br = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if 0 < bs {
		goto ah
	}
ai:
	aH = 0
aj:
	if aH == 0 {
		K = aF
		L = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	g = d
	goto b
ak:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if 0 < bm {
		goto al
	}
am:
	h = 0
an:
	if h == 0 {
		K = l2
		L = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		goto ag
	}
	if l2 == W {
		goto ao
	}
	if l2 == 0 {
		goto ap
	}
	if W == 0 {
		goto aq
	}
	aD = l2
	aE = W
ar:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if bp != cQ {
		goto as
	}
	bq = 1
	if bp != 0 {
		aD = aD + bq
		aE = aE + bq
		goto ar
	}
	J = 1
j:
	if J != 0 {
		g = h
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Fn13012(m, l0, 3083, l6, 9263392, l2, l8, cR)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g = h
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l8
	if l2 == 0 {
		g = d
		goto b
	}
	if d == 0 {
		goto ak
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cE != 0 {
		B = d
		S = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 == aw {
		goto at
	}
	if l2 == 0 {
		goto au
	}
	if aw == 0 {
		goto av
	}
	ax = l2
	ay = aw
aw:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bh != cF {
		goto ax
	}
	bi = 1
	if bh != 0 {
		ax = ax + bi
		ay = ay + bi
		goto aw
	}
	G = 1
k:
	if G != 0 {
		B = d
		S = e
		goto e
	}
	U = 0
	Fn12996(m, l0, D, l6, U, 8921938, l2, U, U, U)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	g = d
	goto b
at:
	G = 1
	goto k
au:
	G = 0
	goto k
av:
	G = 0
	goto k
ax:
	G = 0
	goto k
Z:
	u = l2
	goto aa
ab:
	H = 1
	goto i
ac:
	H = 0
	goto i
ad:
	H = 0
	goto i
af:
	H = 0
	goto i
al:
	cL = *(*int32)(unsafe.Add(a, uint32(bl)))
	aC = cL
	bn = bm
ay:
	I = *(*int32)(unsafe.Add(a, uint32(aC)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+20))
	if cM == 0 {
		goto az
	}
aA:
	cO = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if cO != l8 {
		goto w
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)+36))
	if cP != 0 {
		h = I
		goto an
	}
w:
	bo = bn - 1
	if bo != 0 {
		aC = aC + 4
		bn = bo
		goto ay
	}
	goto am
az:
	cN = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if cN != 0 {
		goto w
	}
	goto aA
ao:
	J = 1
	goto j
ap:
	J = 0
	goto j
aq:
	J = 0
	goto j
as:
	J = 0
	goto j
ah:
	cW = *(*int32)(unsafe.Add(a, uint32(br)))
	aG = cW
	bt = bs
aB:
	X = *(*int32)(unsafe.Add(a, uint32(aG)))
	cX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if cX != 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cY != aF {
		goto x
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if cZ == l7 {
		aH = X
		goto aj
	}
x:
	bu = bt - 1
	if bu != 0 {
		aG = aG + 4
		bt = bu
		goto aB
	}
	goto ai
m:
	if uint32(l1) <= 1 {
		goto aC
	}
aD:
	if Y == 0 {
		g = A
		goto b
	}
	B = A
	S = Y
	goto e
g:
	ck = -1
	if l3 != 0 {
		n = ck
		goto d
	}
	Fn12484(m, v)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	n = ck
	goto d
c:
	Fn12985(m, c)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aa
	A = i
	goto m
y:
	if v == 0 {
		goto z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bJ == 0 {
		goto z
	}
	af = bJ
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if dt == 1 {
		goto aG
	}
	bK = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if bK != 0 {
		af = bK
		goto aF
	}
z:
	o = 0
aH:
	if o == 0 {
		goto R
	}
	w = 0
	j = o
n:
	if w != 0 {
		goto aI
	}
aJ:
	bL = 0
	dw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch dw - 1 {
	case 0, 3:
		x = bL
		goto o
	default:
		y = j
	case 2:
		goto aK
	}
A:
	aK = j
aL:
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if bP != 0 {
		w = y
		j = bP
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if aL != o {
		goto aM
	}
	bQ = 0
aN:
	if bQ != 0 {
		aK = aL
		goto aL
	}
	if y != 0 {
		goto aO
	}
aP:
	dC = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if dC == 0 {
		goto B
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bR = 9003400
	if aM == bR {
		goto aQ
	}
	if aM == 0 {
		goto aR
	}
	aN = aM
	aO = bR
aS:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if bS != dD {
		goto aT
	}
	bT = 1
	if bS != 0 {
		aN = aN + bT
		aO = aO + bT
		goto aS
	}
	ah = 1
p:
	if ah == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(o)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	bU = 9003429
	if aP == bU {
		goto aU
	}
	if aP == 0 {
		goto aV
	}
	aQ = aP
	aR = bU
aW:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bV != dF {
		goto aX
	}
	bW = 1
	if bV != 0 {
		aQ = aQ + bW
		aR = aR + bW
		goto aW
	}
	ai = 1
q:
	if ai != 0 {
		goto aY
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn13006(m, b+12, l0, l6)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bX = Fn12703(m, dH, 8464904)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = Fn12703(m, bX, 9344683)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	aj = 0
	Fn12997(m, l0, 2, 1772, l6, aj, bY, ae, aj, aj, aj)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bZ == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[dL].(func(*base.Module, int32))(m, bZ)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto h
C:
	ae = bI
	v = l3
	goto y
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dr = Fn12225(m, dq, bv, -1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bI = dr
	goto C
P:
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if bv != 0 {
		goto aZ
	}
	bI = 8609415
	goto C
a0:
	Fn12422(m, f)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if i != 0 {
		goto aE
	}
	g = 0
	goto b
D:
	Fn12422(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ae = bG
	v = bH
	goto y
a1:
	bF = 8609415
	dm = Fn12689(m, bF)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+72)) = dm
	bG = bF
	bH = aI
	goto D
Q:
	f = Fn12423(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if f != 0 {
		goto a2
	}
	ac = 0
	Fn12269(m, ac, ac, ac, 16, ac)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	n = -1
	goto d
a2:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bw != 0 {
		goto a3
	}
a4:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bx != 0 {
		goto a5
	}
a6:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if c5 == 0 {
		goto r
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)+296))
	if by == 0 {
		goto r
	}
	Fn12220(m, by)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+296)) = Z
	if Z == 0 {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c7 + 1
r:
	if q == 0 {
		goto a7
	}
	bz = Fn12386(m, f, q, 2)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if bz != 0 {
		bG = q
		bH = bz
		goto D
	}
	aa = q
E:
	bA = *(*int32)(unsafe.Add(a, _consts[47]))
	if bA != 0 {
		goto a8
	}
	bB = 0
a9:
	if bA != 0 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn13006(m, b+12, l0, l6)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = Fn12703(m, dc, 9265988)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = Fn12703(m, bC, 9344683)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	ab = 0
	Fn12997(m, l0, 2, 3067, l6, ab, bD, aa, ab, ab, ab)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bE != 0 {
		goto bc
	}
bd:
	Fn12422(m, f)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = dj
	goto d
a3:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto be
	}
bf:
	goto a4
be:
	*(*int32)(unsafe.Add(a, uint32(f)+500)) = c3
	*(*int32)(unsafe.Add(a, uint32(f)+496)) = bw
	goto bf
a5:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if f != 0 {
		goto bg
	}
bh:
	goto a6
bg:
	*(*int32)(unsafe.Add(a, uint32(f)+508)) = c4
	*(*int32)(unsafe.Add(a, uint32(f)+504)) = bx
	goto bh
a7:
	if l4 == 0 {
		goto bi
	}
	aI = Fn12387(m, f, l4, l5, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aI != 0 {
		goto a1
	}
	aa = 8609415
	goto E
bi:
	aa = 0
	goto E
a8:
	bB = 25697500
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(bB)))
	if da == 8 {
		goto a0
	}
	goto bb
bc:
	dg = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[dg].(func(*base.Module, int32))(m, bE)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto bd
aG:
	o = af
	goto aH
aI:
	Fn12516(m, w)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn12477(m, w)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aJ
o:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if ag == 0 {
		goto bj
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if 17 < uint32(bO) {
		w = x
		j = ag
		goto n
	}
	if int32(1)<<(uint(bO)%32)&131168 == 0 {
		w = x
		j = ag
		goto n
	}
	y = x
	goto A
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if bM == 0 {
		goto bk
	}
	aJ = bM
bl:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	switch dx {
	case 0:
	default:
		x = bL
		goto o
	case 9, 10, 13, 32:
		goto bm
	}
bk:
	dy = Fn12537(m, j)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	if dy != 1 {
		goto bn
	}
	bN = 0
bo:
	x = bN
	goto o
bm:
	aJ = aJ + 1
	goto bl
bn:
	bN = j
	goto bo
bj:
	y = x
	goto A
aM:
	bQ = aL
	goto aN
aO:
	Fn12516(m, y)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn12477(m, y)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aP
aY:
	aS = Fn12552(m, o, 8875162)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aS == 0 {
		goto bp
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dP = Fn12225(m, dO, aS, -1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[dR].(func(*base.Module, int32))(m, aS)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	r = dP
bq:
	if i == 0 {
		goto br
	}
	l = i
bs:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	if l3 == 0 {
		A = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = 1
	A = l
	goto m
aQ:
	ah = 1
	goto p
aR:
	ah = 0
	goto p
aT:
	ah = 0
	goto p
aU:
	ai = 1
	goto q
aV:
	ai = 0
	goto q
aX:
	ai = 0
	goto q
bp:
	r = 0
	goto bq
F:
	ar = 0
	Fn12269(m, ar, ar, ar, 16, ar)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto g
G:
	aq = 0
	Fn12269(m, aq, aq, aq, 16, aq)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto c
bt:
	Fn12994(m, l0, 8792530, 8818634)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto c
br:
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = *(*int32)(unsafe.Add(a, uint32(dT)))
	if s == 0 {
		goto bu
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[46]))
	c = m.T0[d3].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	if c == 0 {
		goto bv
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	d6 = *(*int32)(unsafe.Add(a, _consts[46]))
	al = m.T0[d6].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if al == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(al))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = al
	d9 = *(*int32)(unsafe.Add(a, _consts[46]))
	an = m.T0[d9].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if an == 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = an
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if b1 != 0 {
		goto by
	}
bz:
	if uint32(l1) < 2 {
		goto bA
	}
	ed = Fn12689(m, 9299373)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = Fn12703(m, ed, 8819565)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aV = Fn12703(m, ef, 9344683)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch ei - 1 {
	case 0:
		goto bB
	case 1:
		b2 = 1818
		goto H
	default:
	}
bC:
	if aV == 0 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[ek].(func(*base.Module, int32))(m, aV)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
bu:
	dU = Fn12689(m, 9299373)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn12703(m, dU, 8584241)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aT = Fn12703(m, dW, 9344683)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch dZ - 1 {
	case 0:
		goto bD
	case 1:
		b0 = 1818
		goto I
	default:
	}
bE:
	if aT == 0 {
		goto g
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[d1].(func(*base.Module, int32))(m, aT)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto g
I:
	N = 0
	Fn12997(m, l0, 2, b0, N, N, aT, 8792530, N, N, N)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto bE
bD:
	b0 = 3069
	goto I
bv:
	ak = 0
	Fn12269(m, ak, ak, ak, 16, ak)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto g
bw:
	am = 0
	Fn12269(m, am, am, am, 16, am)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto c
bx:
	ao = 0
	Fn12269(m, ao, ao, ao, 16, ao)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	goto c
J:
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ch < R {
		goto bF
	}
	if R <= 0 {
		goto bG
	}
	if 536870911 < uint32(R) {
		goto F
	}
	ci = 1
	a4 = int32(uint32(R+ci)>>(uint(ci)%32)) + R
bH:
	eS = *(*int32)(unsafe.Add(a, uint32(p)))
	eT = *(*int32)(unsafe.Add(a, _consts[48]))
	a5 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, eS, a4<<2)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if a5 == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	eV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cj = a5
	a6 = eV
bI:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(cj+a6<<2))) = c
	l = c
	goto bs
bJ:
	aZ = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 2 <= uint32(eI) {
		goto bK
	}
	cc = aZ
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(s)+64))
	if cd == 0 {
		goto bM
	}
	k = cd
bN:
	Q = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ce < Q {
		goto bO
	}
	if Q <= 0 {
		goto bP
	}
	if 536870911 < uint32(Q) {
		goto G
	}
	cf = 1
	a1 = int32(uint32(Q+cf)>>(uint(cf)%32)) + Q
bQ:
	eM = *(*int32)(unsafe.Add(a, uint32(k)))
	eN = *(*int32)(unsafe.Add(a, _consts[48]))
	a2 = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, eM, a1<<2)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if a2 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	eP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cg = a2
	a3 = eP
bR:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a3 + 1
	*(*int32)(unsafe.Add(a, uint32(cg+a3<<2))) = c
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = r
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if b8 == 0 {
		goto bS
	}
	b9 = b8
bT:
	if r != 0 {
		goto bU
	}
	ca = 9274019
bV:
	ex = Fn12294(m, b9, ca, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		goto J
	}
	ez = Fn12689(m, 9299373)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn12703(m, ez, 8741023)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aY = Fn12703(m, eB, 9344683)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch eE - 1 {
	case 0:
		goto bW
	case 1:
		cb = 1818
		goto L
	default:
	}
bX:
	if aY == 0 {
		goto c
	}
	eG = *(*int32)(unsafe.Add(a, _consts[45]))
	m.T0[eG].(func(*base.Module, int32))(m, aY)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto c
bA:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	b7 = s
	goto K
bY:
	switch l1 {
	case 0:
		goto bt
	case 1:
		goto bZ
	default:
		goto bJ
	}
by:
	ec = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if 0 < ec {
		goto bY
	}
	goto bz
H:
	O = 0
	Fn12997(m, l0, 2, b2, O, O, aV, 8792530, O, O, O)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto bC
bB:
	b2 = 3069
	goto H
bZ:
	aW = 0
	em = *(*int32)(unsafe.Add(a, _consts[46]))
	z = m.T0[em].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if z == 0 {
		goto b0
	}
	b6 = 0
	base.MemoryFill(m, z, b6, int32(84))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = ap
	if ap == b6 {
		goto M
	}
	et = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = et + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = z
	if z != 0 {
		b7 = z
		goto K
	}
	goto c
b0:
	if l0 != 0 {
		goto b1
	}
	b3 = aW
	b4 = aW
	b5 = aW
b2:
	Fn12269(m, b4, b5, b3, 16, 0)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto M
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eo + 1
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = er
	b4 = ep
	b5 = eq
	goto b2
bS:
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	aX = Fn12286(m, 5, ev)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = aX
	if aX == 0 {
		goto c
	}
	b9 = aX
	goto bT
bU:
	ca = r
	goto bV
L:
	P = 0
	Fn12997(m, l0, 2, cb, P, P, aY, 8792530, P, P, P)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bX
bW:
	cb = 3069
	goto L
bK:
	eJ = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	cc = eJ
	goto bL
bM:
	a0 = Fn13014(m)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = a0
	if a0 == 0 {
		goto c
	}
	k = a0
	goto bN
bO:
	eL = *(*int32)(unsafe.Add(a, uint32(k)))
	cg = eL
	a3 = ce
	goto bR
bP:
	a1 = 20
	goto bQ
bF:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	cj = eR
	a6 = ch
	goto bI
bG:
	a4 = 20
	goto bH
aC:
	e1 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = e1 + 1
	goto aD
}
func Fn16996(m *base.Module, l0 int32) int32 {
	a := m.M
	var bJ, ej, ek, el, em, en, eo, ep, k, bK, bL, aZ, I, eq, h, a0 int32
	var bM, er, l, bN, bO, bP, bQ, Z, aA, es, et, eu, aa, ev, ew, ex int32
	var ey, bR, bS, J, K, bT, bU, ab, aB, ez, eA, eB, ac, bV, eC, bW int32
	var eD, eE, bX, a1, bY, a2, a3, bZ, b0, a4, a5, b1, ad, a6, z, eF int32
	var aC, eG, eH, eI, eJ, a7, eK, eL, eM, v, a8, F, a9, aD, eN, eO int32
	var eP, A, ba, eQ, bb, eR, b2, eS, eT, bc, b3, eU, b4, bd, be, b5 int32
	var b6, bf, eV, b7, bg, bh, b8, b9, ca, G, bi, cb, eW, eX, eY, cc int32
	var cd, B, e, f, C, eZ, ce, cf, e0, s, e1, L, e2, cg, e3, ch int32
	var ae, bj, aE, e4, e5, e6, N, ci, e7, cj, ck, af, cl, bk, aF, e8 int32
	var e9, fa, ag, aG, ah, fb, fc, cm, fd, cn, co, bl, fe, cp, ff, fg int32
	var fh, cq, cr, ai, bm, aH, fi, fj, fk, aj, bn, fl, cs, fm, fn, fo int32
	var ct, cu, cv, cw, fp, cx, aI, fq, fr, bo, cy, cz, fs, cA, cB, ft int32
	var fu, cC, cD, fv, cE, fw, cF, fx, cG, ak, bp, aJ, fy, fz, fA, n int32
	var fB, cH, fC, fD, cI, fE, fF, O, fG, fH, fI, fJ, fK, fL, fM, w int32
	var fN, cJ, fO, cK, al, aK, fP, fQ, fR, H, cL, cM, fS, cN, am, bq int32
	var aL, fT, fU, fV, P, fW, fX, cO, br, fY, cP, fZ, f0, f1, cQ, cR int32
	var cS, cT, f2, cU, cV, cW, f3, cX, f4, Q, f5, f6, f7, f8, f9, ga int32
	var cY, gb, cZ, c0, c1, gc, c2, c3, gd, ge, gf, gg, i, gh, bs, bt int32
	var x, aM, gi, gj, gk, R, gl, gm, c4, gn, gp, aN, gq, c5, c6, c7 int32
	var c8, c9, gr, da, db, an, j, gs, bu, bv, y, aO, gt, gu, gv, S int32
	var gw, dc, gx, gy, aP, gz, dd, de, df, dg, dh, gA, di, dj, aQ, dk int32
	var aR, gB, bw, gC, gD, gE, gF, dl, dm, dn, do, D, dp, dq, c, g int32
	var d, dr, ds, ao, bx, dt, by, gG, du, dv, gH, gI, gJ, gK, gL, E int32
	var gM, gN, T, dw, dx, dy, gO, dz, ap, bz, aS, gP, gQ, gR, U, gS int32
	var dA, bA, gT, dB, gU, gV, gW, gX, gY, gZ, g0, dC, dD, g1, dE, dF int32
	var g2, dG, dH, V, g3, bB, g4, dI, g5, g6, aT, g7, dJ, aq, aU, g8 int32
	var g9, ha, aV, hb, hc, dK, hd, dL, he, dM, ar, aW, hf, hg, hh, as int32
	var hi, W, bC, hj, aX, hk, hl, hm, at, dN, hn, ho, au, hp, hq, hr int32
	var hs, dO, ht, hu, X, dP, av, hv, bD, dQ, hw, hx, dR, hy, hz, bE int32
	var dS, hA, hB, dT, hC, dU, hD, o, hE, hF, dV, hG, bF, hH, dW, dX int32
	var dY, dZ, hI, p, q, r, hJ, d0, d1, d2, hK, b, t, u, hL, aw int32
	var bG, hM, d3, hN, d4, d5, Y, d6, bH, aY, hO, hP, hQ, ax, hR, d7 int32
	var d8, hS, hT, hU, bI, d9, ea, hV, eb, hW, hX, ec, hY, hZ, h0, h1 int32
	var h2, h3, ed, h4, h5, h6, ee, h7, h8, h9, ay, ef, eg, eh, ia, ib int32
	var ei, ic, az, id int32
	_ = ev
	bJ = 0
	ej = m.G0
	m.G0 = ej - 32
	ek = m.G0
	if ek < bJ {
		goto V
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if el != 0 {
		ay = 1
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if em == 0 {
		goto C
	}
	en = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eo = Fn16524(m, en, 0)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo != 0 {
		goto C
	}
	ef = l0
	eg = 524303
	eh = 2184
W:
	Fn15026(m)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	Fn15027(m, 8974116, eh, 8412317)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ei = 0
	Fn15028(m, 11, eg, ei, ei)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ef)+100)) = 17
	az = -1
f:
	id = m.G0
	m.G0 = id + 32
	return az
V:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = ay
	goto f
C:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	I = 0
	eq = m.G0
	h = eq - 16
	m.G0 = h
	a0 = l0 + 88
	*(*int32)(unsafe.Add(a, uint32(a0))) = I
	bM = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(bM))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = I
	if k == I {
		goto X
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)))
	l = er
Y:
	if l <= 0 {
		b = l0
		t = I
		u = h
		goto d
	}
	if l != 1 {
		goto Z
	}
	cb = bJ
aa:
	Fn16967(m, cb)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	dX = l0
	dY = h
ab:
	b = dX
	t = 1
	u = dY
d:
	m.G0 = u + 16
	hL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if hL != 0 {
		goto ac
	}
ad:
	switch t + 2 {
	case 0:
		goto ae
	case 1:
		goto af
	case 2:
		ef = b
		eg = 524299
		eh = 2193
		goto W
	case 3:
		goto ag
	default:
	}
	Fn15026(m)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2223, 8412317)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ed = 0
	Fn15028(m, 11, 786691, ed, ed)
	a = m.M
	h4 = m.ExcPending
	if h4 == 0 {
		az = 0
		goto f
	}
a:
	return 0
X:
	l = -1
	goto Y
D:
	Fn16967(m, d1)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	b = d0
	t = -2
	u = d2
	goto d
b:
	Fn16967(m, q)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	b = p
	t = 0
	u = r
	goto d
E:
	Fn16962(m, dZ)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	p = B
	q = f
	r = C
	goto b
F:
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if cd < 2 {
		goto ah
	}
	B = l0
	e = cc
	f = G
	C = h
	eZ = bL
	ce = bi
	cf = 1
	e0 = a0
ai:
	s = e + 16
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	L = Fn16965(m, e1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if cg == 0 {
		goto aj
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = e3
ak:
	if 0 < ch {
		goto al
	}
am:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if fw&2 != 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cF == 0 {
		goto an
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fx
ao:
	if 0 < cG {
		goto ap
	}
aq:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c3 == 0 {
		goto G
	}
	gd = *(*int32)(unsafe.Add(a, uint32(L)))
	ge = Fn16960(m, s, gd, c3, f, 0)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	if ge == 0 {
		p = B
		q = f
		r = C
		goto b
	}
G:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+29)))
	if gg&4 == 0 {
		goto H
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i == 0 {
		goto ar
	}
	gh = *(*int32)(unsafe.Add(a, uint32(i)))
	bs = gh
as:
	if bs <= 0 {
		goto H
	}
	bt = bs + 1
at:
	x = bt - 2
	aM = 0
	if i == aM {
		R = aM
		goto h
	}
	if x < 0 {
		R = aM
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(i)))
	if gi <= x {
		R = aM
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj+x<<2)))
	R = gk
h:
	gl = *(*int32)(unsafe.Add(a, uint32(R)))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl))))
	if gm&3 != 0 {
		goto au
	}
av:
	da = 1
	db = bt - da
	if uint32(da) < uint32(db) {
		bt = db
		goto at
	}
H:
	an = s
I:
	j = *(*int32)(unsafe.Add(a, uint32(an-12)))
	if j == 0 {
		goto aw
	}
	gs = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = gs
ax:
	if 0 < bu {
		goto ay
	}
az:
	aQ = an - 16
	dk = an - 8
	aR = *(*int32)(unsafe.Add(a, uint32(dk)))
	if aR != 0 {
		goto aA
	}
aB:
	gE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ != gE {
		an = aQ
		goto I
	}
	Fn16967(m, f)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	if ce != 0 {
		goto aC
	}
	dl = 1
aD:
	b = B
	t = dl
	u = C
	goto d
aE:
	*(*int32)(unsafe.Add(a, uint32(bM))) = 1
	if ad&2 != 0 {
		d0 = l0
		d1 = G
		d2 = h
		goto D
	}
	goto F
i:
	Fn16967(m, z)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	b = l0
	t = a6
	u = h
	goto d
aF:
	Fn16962(m, a7)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto i
Z:
	if aZ&1024 != 0 {
		goto aG
	}
	bN = l
aH:
	if aZ&512 != 0 {
		goto aI
	}
	bO = l
aJ:
	if aZ&256 != 0 {
		goto aK
	}
	bP = l
aL:
	bQ = l - 1
aM:
	Z = bQ - 1
	aA = 0
	if k == aA {
		aa = aA
		goto j
	}
	if Z < 0 {
		aa = aA
		goto j
	}
	es = *(*int32)(unsafe.Add(a, uint32(k)))
	if es <= Z {
		aa = aA
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(et+Z<<2)))
	aa = eu
j:
	ev = Fn16787(m, aa, -1, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn16965(m, aa)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		b = l0
		t = I
		u = h
		goto d
	}
	if 0 < Z {
		bQ = Z
		goto aM
	}
	bR = 1
	bS = l - bR
	J = bR
	K = bP
aN:
	bT = 0
	if J&2 != 0 {
		goto aO
	}
	bU = bT
aP:
	if bU == 0 {
		goto aQ
	}
	a5 = J
	b1 = K
aR:
	if b1 != 0 {
		goto aS
	}
	ad = a5 | 4
aT:
	if ad&1 != 0 {
		goto aU
	}
	G = 0
aV:
	bi = ad & 4
	if bi != 0 {
		goto aE
	}
	if ad&2 == 0 {
		goto F
	}
	cb = G
	goto aa
aG:
	bN = 0
	goto aH
aI:
	bO = 0
	goto aJ
aK:
	bP = 0
	goto aL
aO:
	bU = base.B2i32(K <= bT)
	goto aP
aQ:
	ab = bS - 1
	aB = 0
	if k == aB {
		ac = aB
		goto k
	}
	if ab < 0 {
		ac = aB
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if ez <= ab {
		ac = aB
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+ab<<2)))
	ac = eB
k:
	bV = Fn16797(m, ac)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bV&2048 != 0 {
		goto aW
	}
	bW = Fn16965(m, ac)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if J&1 != 0 {
		goto aX
	}
	a1 = J
aY:
	if 0 < K {
		goto aZ
	}
	a4 = K
a0:
	if 0 < ab {
		bS = ab
		J = a1
		K = a4
		goto aN
	}
	a5 = a1
	b1 = a4
	goto aR
aW:
	b = l0
	t = -1
	u = h
	goto d
aX:
	eE = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eE != 0 {
		goto a1
	}
	bX = 2
a2:
	a1 = bX
	goto aY
a1:
	bX = J
	goto a2
aZ:
	bY = 1
	a2 = K + int32(uint32(bV)>>5)&bY - bY
	a3 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if a3 < a2 {
		goto a3
	}
	bZ = a2
a4:
	if a3 < 0 {
		goto a5
	}
	b0 = bZ
a6:
	a4 = b0
	goto a0
a3:
	bZ = a3
	goto a4
a5:
	b0 = a2
	goto a6
aS:
	ad = a5
	goto aT
aU:
	a6 = 0
	z = Fn15906(m, 32, 8986819, 177)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if z == 0 {
		b = l0
		t = a6
		u = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1000
	aC = Fn15811(m, l, 16, 8986819, 190)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aC
	if aC == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	eI = Fn16134(m, 746)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a7 = Fn16963(m, 0, eI, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if a7 == 0 {
		goto i
	}
	eL = Fn16960(m, aC, a7, 0, z, 1)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL == 0 {
		goto aF
	}
	v = aC + 28
	a8 = bO
	F = l - 2
	a9 = bN
a8:
	aD = 0
	if k == aD {
		A = aD
		goto l
	}
	if F < 0 {
		A = aD
		goto l
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if eN <= F {
		A = aD
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+F<<2)))
	A = eP
l:
	ba = Fn16797(m, A)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bb = Fn16965(m, A)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+112))
	*(*int32)(unsafe.Add(a, uint32(A)+112)) = b2 + 1
	if base.B2i32(0 < b2) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v-12))) = A
	eS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if eS == 0 {
		goto a9
	}
ba:
	if a8 == 0 {
		goto bb
	}
	b4 = 1
	bd = a8 + int32(uint32(ba)>>5)&b4 - b4
	be = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if be < bd {
		goto bc
	}
	b5 = bd
bd:
	if be < 0 {
		goto be
	}
	b6 = b5
bf:
	bf = b6
J:
	if a9 == 0 {
		goto bg
	}
	b7 = 1
	bg = a9 + int32(uint32(ba)>>5)&b7 - b7
	bh = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if bh < bg {
		goto bh
	}
	b8 = bg
bi:
	if bh < 0 {
		goto bj
	}
	b9 = b8
bk:
	ca = b9
bl:
	if 0 < F {
		v = v + 16
		a8 = bf
		F = F - 1
		a9 = ca
		goto a8
	}
	G = z
	goto aV
a7:
	Fn15908(m, z, 8986819, 191)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	b = l0
	t = a6
	u = h
	goto d
a9:
	eT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = eT | 512
	goto ba
bb:
	bc = 0
	if ba&32 != 0 {
		goto bm
	}
	b3 = bc
bn:
	if b3 != 0 {
		bf = bc
		goto J
	}
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = eU | 512
	bf = bc
	goto J
bm:
	b3 = F
	goto bn
bc:
	b5 = be
	goto bd
be:
	b6 = bd
	goto bf
bg:
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = eV | 1024
	ca = 0
	goto bl
bh:
	b8 = bh
	goto bi
bj:
	b9 = bg
	goto bk
K:
	ao = c + 20
	bx = *(*int32)(unsafe.Add(a, uint32(dp+dq<<4-8)))
	if bx == 0 {
		E = ao
		goto L
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dt == 0 {
		goto bo
	}
	du = dt
bp:
	dv = g + 12
	gH = Fn16522(m, du, bx)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	if 0 <= gH {
		E = dv
		goto L
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ao)))
	gK = Fn16524(m, gJ, bx)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	if gK == 0 {
		p = D
		q = c
		r = g
		goto b
	}
	E = dv
L:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if gM < 2 {
		goto M
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = gN
	dw = 1
bq:
	dx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if dx == 0 {
		goto M
	}
	dy = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if dy == 0 {
		goto br
	}
	gO = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = gO
bs:
	if 0 < dz {
		goto bt
	}
bu:
	dF = dw + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dF < g2 {
		T = T + 16
		dw = dF
		goto bq
	}
M:
	dG = g + 12
	if E == dG {
		goto bv
	}
	dH = ao
bw:
	V = *(*int32)(unsafe.Add(a, uint32(dH)))
	Fn16531(m, V)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	bB = 0
	if d == bB {
		goto bx
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = g4
by:
	if dI <= 0 {
		o = bB
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g5+g6<<4-8)))
	if d == 0 {
		goto bz
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	dJ = g7
bA:
	if 0 < dJ {
		goto bB
	}
bC:
	if d == 0 {
		goto bD
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	dM = he
bE:
	if dM <= 0 {
		o = bB
		goto c
	}
	ar = 0
bF:
	aW = 0
	if d == aW {
		as = aW
		goto m
	}
	if ar < 0 {
		as = aW
		goto m
	}
	hf = *(*int32)(unsafe.Add(a, uint32(d)))
	if hf <= ar {
		as = aW
		goto m
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg+ar<<2)))
	as = hh
m:
	hi = m.G0
	W = hi - 32
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = W + 16
	bC = Fn16522(m, V, W+4)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	aX = 0
	if V == aX {
		at = aX
		goto n
	}
	if bC < 0 {
		at = aX
		goto n
	}
	hk = *(*int32)(unsafe.Add(a, uint32(V)))
	if hk <= bC {
		at = aX
		goto n
	}
	hl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(hl+bC<<2)))
	at = hm
n:
	m.G0 = W + 32
	if at != 0 {
		X = at
		goto N
	}
	if aT == 0 {
		goto O
	}
	dN = 1
	hn = *(*int32)(unsafe.Add(a, uint32(aT)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	au = Fn16963(m, 0, as, ho&16)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	if au == 0 {
		o = dN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = 12
	hq = *(*int32)(unsafe.Add(a, uint32(aT)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	dO = Fn16960(m, 0, au, hs, c, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if dO != 0 {
		X = dO
		goto N
	}
	Fn16962(m, au)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	o = dN
c:
	if g+12 == E {
		goto bG
	}
bH:
	if o != 0 {
		p = D
		q = c
		r = g
		goto b
	}
	if dr != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(ds))) = c
	dX = D
	dY = g
	goto ab
ah:
	D = l0
	dp = cc
	dq = cd
	c = G
	g = h
	d = bL
	dr = bi
	ds = a0
	goto K
bK:
	D = B
	dp = dm
	dq = do
	c = f
	g = C
	d = eZ
	dr = ce
	ds = e0
	goto K
aj:
	ch = -1
	goto ak
al:
	ae = 0
bL:
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aE = 0
	if bj == aE {
		N = aE
		goto o
	}
	if ae < 0 {
		N = aE
		goto o
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if e4 <= ae {
		N = aE
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+ae<<2)))
	N = e6
o:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ci == 0 {
		goto bM
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = e7
bN:
	if 0 < cj {
		goto bO
	}
bP:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cB == 0 {
		goto P
	}
	ft = Fn16960(m, s, N, cB, f, 0)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		p = B
		q = f
		r = C
		goto b
	}
P:
	cC = ae + 1
	cD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if cD == 0 {
		goto bQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fv
bR:
	if cC < cE {
		ae = cC
		goto bL
	}
	goto am
bM:
	cj = -1
	goto bN
bO:
	ck = 0
	af = ck
	cl = ck
bS:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = 0
	if bk == aF {
		ag = aF
		goto p
	}
	if af < 0 {
		ag = aF
		goto p
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if e8 <= af {
		ag = aF
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+af<<2)))
	ag = fa
p:
	aG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if fb&4 != 0 {
		goto Q
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if fc&3 == 0 {
		goto Q
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cm == 0 {
		goto bT
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fd
bU:
	if 0 < cn {
		goto bV
	}
	aI = 0
q:
	if aI != 0 {
		goto bW
	}
	bo = cl
bX:
	cy = af + 1
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if cz == 0 {
		goto bY
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = fs
bZ:
	if cy < cA {
		af = cy
		cl = bo
		goto bS
	}
	if bo != 0 {
		goto P
	}
	goto bP
bV:
	ai = 0
b0:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aH = 0
	if bm == aH {
		aj = aH
		goto r
	}
	if ai < 0 {
		aj = aH
		goto r
	}
	fi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fi <= ai {
		aj = aH
		goto r
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+ai<<2)))
	aj = fk
r:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cs = bn - fl
	if cs != 0 {
		goto b1
	}
	if bn == 0 {
		goto b2
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	fo = Fn28009(m, fm, fn, bn)
	a = m.M
	ct = fo
b3:
	cu = ct
b4:
	if cu == 0 {
		goto b5
	}
	cv = ai + 1
	cw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cw == 0 {
		goto b6
	}
	fp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = fp
b7:
	if cv < cx {
		ai = cv
		goto b0
	}
	aI = 0
	goto q
Q:
	co = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(co)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cp = bl - fe
	if cp != 0 {
		goto b8
	}
	if bl == 0 {
		goto b9
	}
	ff = *(*int32)(unsafe.Add(a, uint32(co)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	fh = Fn28009(m, ff, fg, bl)
	a = m.M
	cq = fh
ca:
	cr = cq
cb:
	aI = base.B2i32(cr == 0)
	goto q
bT:
	cn = -1
	goto bU
b8:
	cq = cp
	goto ca
b9:
	cr = 0
	goto cb
b5:
	aI = 1
	goto q
b1:
	ct = cs
	goto b3
b2:
	cu = 0
	goto b4
b6:
	cx = -1
	goto b7
bW:
	fq = Fn16960(m, s, N, ag, f, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if fq == 0 {
		p = B
		q = f
		r = C
		goto b
	}
	bo = 1
	goto bX
bY:
	cA = -1
	goto bZ
bQ:
	cE = -1
	goto bR
an:
	cG = -1
	goto ao
ap:
	ak = 0
cc:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aJ = 0
	if bp == aJ {
		n = aJ
		goto s
	}
	if ak < 0 {
		n = aJ
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fy <= ak {
		n = aJ
		goto s
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(fz+ak<<2)))
	n = fA
s:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if fB&4 == 0 {
		goto cd
	}
ce:
	fD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fD != 0 {
		goto g
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	fE = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(cI)))
	O = Fn16963(m, 0, fE, fF&16)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	if O == 0 {
		p = B
		q = f
		r = C
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(L)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = fJ | 4
	fK = Fn16960(m, s, O, n, f, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if fK == 0 {
		dZ = O
		goto E
	}
g:
	c0 = ak + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c1 == 0 {
		goto cf
	}
	gc = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = gc
cg:
	if c0 < c2 {
		ak = c0
		goto cc
	}
	goto aq
ch:
	fM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	if w == 0 {
		goto ci
	}
	fN = *(*int32)(unsafe.Add(a, uint32(w)))
	cJ = fN
cj:
	if fM == cJ {
		goto g
	}
	if w == 0 {
		goto ck
	}
	fO = *(*int32)(unsafe.Add(a, uint32(w)))
	cK = fO
cl:
	if cK <= 0 {
		goto g
	}
	al = 0
cm:
	aK = 0
	if w == aK {
		H = aK
		goto t
	}
	if al < 0 {
		H = aK
		goto t
	}
	fP = *(*int32)(unsafe.Add(a, uint32(w)))
	if fP <= al {
		H = aK
		goto t
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ+al<<2)))
	H = fR
t:
	cL = 0
	cM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cM == cL {
		goto cn
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = fS
co:
	if 0 < cN {
		goto cp
	}
cq:
	cV = 0
cr:
	if cV == 0 {
		goto cs
	}
ct:
	cY = al + 1
	if w == 0 {
		goto cu
	}
	gb = *(*int32)(unsafe.Add(a, uint32(w)))
	cZ = gb
cv:
	if cY < cZ {
		al = cY
		goto cm
	}
	goto g
cd:
	cH = *(*int32)(unsafe.Add(a, uint32(n)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if fC&1 != 0 {
		goto ch
	}
	goto ce
ci:
	cJ = -1
	goto cj
ck:
	cK = -1
	goto cl
cn:
	cN = -1
	goto co
cp:
	am = cL
cw:
	bq = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aL = 0
	if bq == aL {
		P = aL
		goto u
	}
	if am < 0 {
		P = aL
		goto u
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fT <= am {
		P = aL
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+am<<2)))
	P = fV
u:
	fW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if n == fW {
		goto cx
	}
cy:
	cS = am + 1
	cT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cT == 0 {
		goto cz
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = f2
cA:
	if cS < cU {
		am = cS
		goto cw
	}
	goto cq
cx:
	fX = *(*int32)(unsafe.Add(a, uint32(P)))
	cO = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cP = br - fY
	if cP != 0 {
		goto cB
	}
	if br == 0 {
		goto cC
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cO)+16))
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	f1 = Fn28009(m, fZ, f0, br)
	a = m.M
	cQ = f1
cD:
	cR = cQ
cE:
	if cR == 0 {
		cV = P
		goto cr
	}
	goto cy
cB:
	cQ = cP
	goto cD
cC:
	cR = 0
	goto cE
cz:
	cU = -1
	goto cA
cs:
	cW = *(*int32)(unsafe.Add(a, uint32(n)))
	if H != 0 {
		goto cF
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	cX = f3
cG:
	f4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	Q = Fn16963(m, 0, cX, f4&16)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	if Q == 0 {
		p = B
		q = f
		r = C
		goto b
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(L)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8 | 4
	f9 = Fn16960(m, s, Q, n, f, 1)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
	if f9 == 0 {
		dZ = Q
		goto E
	}
	goto ct
cF:
	cX = H
	goto cG
cu:
	cZ = -1
	goto cv
cf:
	c2 = -1
	goto cg
ar:
	bs = -1
	goto as
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	*(*int32)(unsafe.Add(a, uint32(c4)+8)) = gn - 1
	Fn15908(m, R, 8986819, 418)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	if i == 0 {
		goto v
	}
	if x < 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if aN <= x {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c5 = gq + x<<2
	if aN-1 != x {
		goto cH
	}
	c8 = aN
	c9 = x
cI:
	*(*int32)(unsafe.Add(a, uint32(i))) = c9
	gr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.B2i32(gr != 0) | base.B2i32(c8 < 3)
v:
	goto av
cH:
	c6 = (aN + (x ^ -1)) << 2
	if c6 != 0 {
		goto cJ
	}
cK:
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	c8 = c7
	c9 = c7 - 1
	goto cI
cJ:
	base.MemoryCopy(m, c5, c5+4, c6)
	goto cK
cL:
	dn = cf + 1
	do = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dn < do {
		e = s
		cf = dn
		goto ai
	}
	goto bK
aw:
	bu = -1
	goto ax
ay:
	bv = bu + 1
cM:
	y = bv - 2
	aO = 0
	if j == aO {
		S = aO
		goto w
	}
	if y < 0 {
		S = aO
		goto w
	}
	gt = *(*int32)(unsafe.Add(a, uint32(j)))
	if gt <= y {
		S = aO
		goto w
	}
	gu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(gu+y<<2)))
	S = gv
w:
	gw = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if gw == 0 {
		goto cN
	}
cO:
	di = 1
	dj = bv - di
	if uint32(di) < uint32(dj) {
		bv = dj
		goto cM
	}
	goto az
cN:
	dc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	*(*int32)(unsafe.Add(a, uint32(dc)+8)) = gx - 1
	Fn15908(m, S, 8986819, 431)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	if j == 0 {
		goto x
	}
	if y < 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP <= y {
		goto x
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dd = gz + y<<2
	if aP-1 != y {
		goto cP
	}
	dg = aP
	dh = y
cQ:
	*(*int32)(unsafe.Add(a, uint32(j))) = dh
	gA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = base.B2i32(gA != 0) | base.B2i32(dg < 3)
x:
	goto cO
cP:
	de = (aP + (y ^ -1)) << 2
	if de != 0 {
		goto cR
	}
cS:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	dg = df
	dh = df - 1
	goto cQ
cR:
	base.MemoryCopy(m, dd, dd+4, de)
	goto cS
cT:
	dm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aQ != dm {
		an = aQ
		goto I
	}
	goto cL
aA:
	gB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if gB != 0 {
		goto cT
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bw != 0 {
		goto cU
	}
cV:
	Fn15908(m, aR, 8986819, 438)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	goto aB
cU:
	gC = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = gC - 1
	goto cV
aC:
	dl = -2
	goto aD
bo:
	by = Fn16958(m)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = by
	if by == 0 {
		p = D
		q = c
		r = g
		goto b
	}
	du = by
	goto bp
br:
	dz = -1
	goto bs
bt:
	ap = 0
cW:
	bz = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aS = 0
	if bz == aS {
		U = aS
		goto y
	}
	if ap < 0 {
		U = aS
		goto y
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gP <= ap {
		U = aS
		goto y
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ+ap<<2)))
	U = gR
y:
	gS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if gS != dx {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(E)))
	if dA == 0 {
		goto cX
	}
	dB = dA
cY:
	gU = Fn16522(m, dB, U)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if 0 <= gU {
		goto z
	}
	gW = *(*int32)(unsafe.Add(a, uint32(E)))
	gX = Fn16524(m, gW, U)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	if gX != 0 {
		goto z
	}
cZ:
	if E != g+12 {
		p = D
		q = c
		r = g
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn16515(m, gZ)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	p = D
	q = c
	r = g
	goto b
z:
	dC = ap + 1
	dD = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if dD == 0 {
		goto c0
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = g1
c1:
	if dC < dE {
		ap = dC
		goto cW
	}
	goto bu
cX:
	bA = Fn16958(m)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA == 0 {
		goto cZ
	}
	dB = bA
	goto cY
c0:
	dE = -1
	goto c1
bv:
	dH = dG
	goto bw
bx:
	dI = -1
	goto by
R:
	o = 0
	goto c
c2:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hD | 2
	goto R
bz:
	dJ = -1
	goto bA
bB:
	aq = 0
c3:
	aU = 0
	if d == aU {
		aV = aU
		goto A
	}
	if aq < 0 {
		aV = aU
		goto A
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g8 <= aq {
		aV = aU
		goto A
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+aq<<2)))
	aV = ha
A:
	hb = Fn16144(m, aV)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	if hb == 746 {
		goto c2
	}
	dK = aq + 1
	if d == 0 {
		goto c4
	}
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	dL = hd
c5:
	if dK < dL {
		aq = dK
		goto c3
	}
	goto bC
c4:
	dL = -1
	goto c5
bD:
	dM = -1
	goto bE
O:
	dT = ar + 1
	if d == 0 {
		goto c6
	}
	hC = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = hC
c7:
	if dT < dU {
		ar = dT
		goto bF
	}
	goto R
N:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dP != 0 {
		dR = dP
		goto S
	}
	av = Fn16511(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if av != 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = av
	if av != 0 {
		dR = av
		goto S
	}
	bD = 1
	dQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if dQ == 0 {
		o = bD
		goto c
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	if hw&8 == 0 {
		o = bD
		goto c
	}
	Fn15908(m, X, 8986819, 625)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	o = bD
	goto c
S:
	hy = Fn16524(m, dR, X)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if hy != 0 {
		goto O
	}
	bE = 1
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	if dS == 0 {
		o = bE
		goto c
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hA&8 == 0 {
		o = bE
		goto c
	}
	Fn15908(m, X, 8986819, 625)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	o = bE
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = 10730
	goto c9
c6:
	dU = -1
	goto c7
bG:
	Fn16515(m, V)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	goto bH
bI:
	if c != 0 {
		goto da
	}
	bF = 0
db:
	if bF == 0 {
		goto dc
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bF)))
	dW = hH
dd:
	if dW <= 0 {
		d0 = D
		d1 = c
		d2 = g
		goto D
	}
	goto bJ
da:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if hF&2 != 0 {
		goto de
	}
	dV = 24
df:
	hG = *(*int32)(unsafe.Add(a, uint32(c+dV)))
	bF = hG
	goto db
de:
	dV = 20
	goto df
dc:
	dW = -1
	goto dd
ac:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aw == 0 {
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bG == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bG - 1
	hM = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = base.B2i32(hM != 0) | base.B2i32(bG < 3)
T:
	goto ad
ag:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5)+21)))
	if h6&8 != 0 {
		goto dg
	}
U:
	ay = 1
	goto e
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 43
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h0 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, 0, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	az = h0
	goto f
af:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d3 == 0 {
		goto dh
	}
	hN = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = hN
di:
	if 0 < d4 {
		goto dj
	}
dk:
	Fn15026(m)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2211, 8412317)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ec = 0
	Fn15028(m, 11, 786691, ec, ec)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	az = 0
	goto f
dh:
	d4 = -1
	goto di
dj:
	d5 = 0
	Y = d5
	d6 = d5
dl:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aY = 0
	if bH == aY {
		ax = aY
		goto B
	}
	if Y < 0 {
		ax = aY
		goto B
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bH)))
	if hO <= Y {
		ax = aY
		goto B
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP+Y<<2)))
	ax = hQ
B:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+133)))
	d7 = hR & 8
	if d7 != 0 {
		goto dm
	}
dn:
	if d7 != 0 {
		goto do
	}
	bI = d6
dp:
	d9 = Y + 1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ea == 0 {
		goto dq
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = hV
dr:
	if d9 < eb {
		Y = d9
		d6 = bI
		goto dl
	}
	if bI != 0 {
		ay = 1
		goto e
	}
	goto dk
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 42
	d8 = 0
	hS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hT = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, d8, b)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	if hT == 0 {
		ay = d8
		goto e
	}
	goto dn
do:
	bI = 1
	goto dp
dq:
	eb = -1
	goto dr
dg:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ee
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	h8 = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, 2, b)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	if h8 == 0 {
		ay = ee
		goto e
	}
	goto U
	goto U
}
func Fn19233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var cr, c, b, aS, cs, ab, ct, e, ac, cu, ad, cv, ae, cw, af, cx int32
	var ag, cy, ah, cz, ai, cA, aj, cB, ak, cC, al, cD, am, cE, an, cF int32
	var ao, cG, ap, cH, aT, t, cI, f, aU, g, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, cJ, aq, a9, cK, cL, cM, cN, ar int32
	var d, ba, cO, as, cP, cQ, u, i, v, w, bb, cR, x, cS, cT, bc int32
	var cU, cV, cW, bd, cX, cY, cZ, be, c0, c1, c2, bf, c3, c4, c5, c6 int32
	var at, c7, c8, au, av, aw, y, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, ax, o, bg, dk, z, A, B, bh, dl, C, dm, dn, bi, do int32
	var dp, dq, bj, dr, ds, dt, bk, du, dv, dw, bl, dx, dy, dz, dA, dB int32
	var bm, dC, dD, dE, dF, dG, dH, dI, dJ, bn, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, p, k, q, bo, bp, ay, j, bq, dS, dT, dU, br, dV, dW int32
	var dX, bs, dY, dZ, d0, bt, d1, d2, d3, az, bu, D, bv, bw, d4, d5 int32
	var d6, bx, by, bz, bA, E, bB, bC, bD, F, G, bE, d7, H, d8, d9 int32
	var bF, ea, eb, ec, bG, ed, ee, ef, bH, eg, eh, ei, aA, bI, r, bJ int32
	var ej, ek, el, bK, bL, l, bM, bN, I, J, bO, em, K, en, eo, bP int32
	var ep, eq, er, bQ, es, et, eu, bR, ev, ew, ex, aB, aC, L, aD, bS int32
	var ey, ez, eA, aE, bT, bU, bV, N, bW, bX, bY, O, P, bZ, eB, Q int32
	var eC, eD, b0, eE, eF, eG, b1, eH, eI, eJ, b2, eK, eL, eM, aF, aG int32
	var R, aH, b3, eN, eO, eP, aI, b4, n, b5, b6, S, T, b7, eQ, U int32
	var eR, eS, b8, eT, eU, eV, b9, eW, eX, eY, ca, eZ, e0, e1, aJ, aK int32
	var V, aL, cb, e2, e3, e4, aM, cc, cd, ce, W, cf, cg, ch, X, Y int32
	var ci, e5, Z, e6, e7, cj, e8, e9, fa, ck, fb, fc, fd, cl, fe, ff int32
	var fg, aN, aO, aa, aP, cm, fh, fi, fj, aQ, cn, aR, fk, fl, fm, fn int32
	var co, fo, fp, s int32
	var fq, fr, fs, ft, fu, fv, fw, fx, h, cp, cq, fy, fz int64
	cr = m.G0
	c = cr - 176
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aS = 16
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = aS
	fq = *(*int64)(unsafe.Add(a, uint32(b)+68))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+75)))
	ab = cs + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(ab)
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b)+74)))
	e = 8
	ac = ct + int32(uint32(ab)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(ac)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	ad = cu + int32(uint32(ac)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(ad)
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	ae = cv + int32(uint32(ad)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(ae)
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+71)))
	af = cw + int32(uint32(ae)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(af)
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+70)))
	ag = cx + int32(uint32(af)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(ag)
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	ah = cy + int32(uint32(ag)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(ah)
	fr = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = fr
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = fq
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	ai = cz + int32(uint32(ah)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(ai)
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	aj = cA + int32(uint32(ai)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(aj)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	ak = cB + int32(uint32(aj)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(ak)
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	al = cC + int32(uint32(ak)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(al)
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	am = cD + int32(uint32(al)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(am)
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	an = cE + int32(uint32(am)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(an)
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ao = cF + int32(uint32(an)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(ao)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
	ap = cG + int32(uint32(ao)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(ap)
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aT = cH + int32(uint32(ap)>>(uint(e)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aT)
	fs = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ft
	t = b + 60
	cI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cI != aS {
		goto k
	}
	aq = 32
l:
	a9 = 0
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	cL = Fn15131(m, cK, c, c+104, c+48, aq)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto b
	}
	if cL == 0 {
		s = a9
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if cN != aq {
		s = a9
		goto e
	}
	ar = b + 28
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto m
	}
n:
	ba = c + d
	fw = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(t))) = fx
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cO != 0 {
		goto o
	}
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	if uint32(l2) < uint32(d) {
		goto p
	}
	l = d
q:
	if 32 < uint32(l) {
		goto d
	}
	if l == 0 {
		goto g
	}
	bM = l & 3
	bN = 0
	if 4 <= uint32(l) {
		goto r
	}
	aC = bN
s:
	L = aC + b + 28
	aD = l1 + aC
	bS = bM
t:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	eA = ey ^ ez
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(eA)
	aE = 1
	bT = bS - aE
	if bT != 0 {
		L = L + aE
		aD = aD + aE
		bS = bT
		goto t
	}
g:
	if uint32(l2) <= uint32(d) {
		goto d
	}
	bU = 16
	bV = l2 - d
	if uint32(bU) <= uint32(bV) {
		goto u
	}
	N = bV
v:
	bW = 3
	bX = N & bW
	bY = 0
	if uint32(bW) <= uint32(N-1) {
		goto w
	}
	aG = bY
x:
	R = aG + b + 60
	aH = l1 + (aG + d)
	b3 = bX
y:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	eP = eN ^ eO
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(eP)
	aI = 1
	b4 = b3 - aI
	if b4 != 0 {
		R = R + aI
		aH = aH + aI
		b3 = b4
		goto y
	}
d:
	if l3 == 0 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	if uint32(l4) < uint32(d) {
		goto z
	}
	n = d
A:
	if 32 < uint32(n) {
		goto c
	}
	if n == 0 {
		goto h
	}
	b5 = n & 3
	b6 = 0
	if 4 <= uint32(n) {
		goto B
	}
	aK = b6
C:
	V = aK + b + 28
	aL = l3 + aK
	cb = b5
D:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	e4 = e2 ^ e3
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(e4)
	aM = 1
	cc = cb - aM
	if cc != 0 {
		V = V + aM
		aL = aL + aM
		cb = cc
		goto D
	}
h:
	if uint32(l4) <= uint32(d) {
		goto c
	}
	cd = 16
	ce = l4 - d
	if uint32(cd) <= uint32(ce) {
		goto E
	}
	W = ce
F:
	cf = 3
	cg = W & cf
	ch = 0
	if uint32(cf) <= uint32(W-1) {
		goto G
	}
	aO = ch
H:
	aa = aO + b + 60
	aP = l3 + (aO + d)
	cm = cg
I:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	fj = fh ^ fi
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(fj)
	aQ = 1
	cn = cm - aQ
	if cn != 0 {
		aa = aa + aQ
		aP = aP + aQ
		cm = cn
		goto I
	}
c:
	aR = 0
	fk = *(*int32)(unsafe.Add(a, uint32(b)))
	fl = Fn15127(m, fk, aR, ar, aR, -1)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto b
	}
	if fl == 0 {
		s = aR
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = 0
	fo = Fn15127(m, fn, co, ar, co, -1)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto b
	}
	s = base.B2i32(fo != 0)
e:
	m.G0 = c + 176
	return s
k:
	f = 255
	aU = ab&f + 1
	g = 8
	aV = ac&f + int32(uint32(aU)>>(uint(g)%32))
	aW = ad&f + int32(uint32(aV)>>(uint(g)%32))
	aX = ae&f + int32(uint32(aW)>>(uint(g)%32))
	aY = af&f + int32(uint32(aX)>>(uint(g)%32))
	aZ = ag&f + int32(uint32(aY)>>(uint(g)%32))
	a0 = ah&f + int32(uint32(aZ)>>(uint(g)%32))
	a1 = ai&f + int32(uint32(a0)>>(uint(g)%32))
	a2 = aj&f + int32(uint32(a1)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(a2)
	a3 = ak&f + int32(uint32(a2)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+66)) = uint8(a3)
	a4 = al&f + int32(uint32(a3)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+65)) = uint8(a4)
	a5 = am&f + int32(uint32(a4)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(a5)
	a6 = an&f + int32(uint32(a5)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(a6)
	a7 = ao&f + int32(uint32(a6)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+62)) = uint8(a7)
	a8 = ap&f + int32(uint32(a7)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+61)) = uint8(a8)
	cJ = aT + int32(uint32(a8)>>(uint(g)%32))
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(cJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(b)+74)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(aX)
	*(*uint8)(unsafe.Add(a, uint32(b)+71)) = uint8(aY)
	*(*uint8)(unsafe.Add(a, uint32(b)+70)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(b)+69)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(a1)
	fu = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = fv
	aq = 48
	goto l
b:
	return 0
m:
	base.MemoryCopy(m, ar, c, d)
	goto n
o:
	if l3 != 0 {
		goto i
	}
	if l1 != 0 {
		goto i
	}
	if l5 == 0 {
		goto f
	}
i:
	as = 16
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = as
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = h
	cP = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+147)) = uint8(cP)
	cQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+131)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = as
	if d == as {
		goto J
	}
	u = 48
K:
	i = b + 96
	v = 0
L:
	w = v + b
	bb = w + 96
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	x = c + 112 + v
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	cT = cR ^ cS
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(cT)
	bc = w + 97
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	cW = cU ^ cV
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(cW)
	bd = w + 98
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(x+2))))
	cZ = cX ^ cY
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(cZ)
	be = w + 99
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(x+3))))
	c2 = c0 ^ c1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(c2)
	bf = v + 4
	if u != bf {
		v = bf
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c4 = Fn15131(m, c3, i, c+172, i, u)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto b
	}
	if c4 == 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if c6 != u {
		goto a
	}
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(at)
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 8
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	c8 = c7 + 16
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(c8)
	if l5 != 0 {
		goto M
	}
	au = at
N:
	if l3 != 0 {
		goto O
	}
	av = 0
P:
	if l1 != 0 {
		goto Q
	}
	aw = 0
R:
	y = au + (av + aw)
	*(*uint8)(unsafe.Add(a, uint32(b)+79)) = uint8(y)
	c9 = int32(uint32(y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+78)) = uint8(c9)
	da = int32(uint32(y) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+77)) = uint8(da)
	db = int32(uint32(y) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(db)
	dc = Fn19234(m, b, l1, aw)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc == 0 {
		goto a
	}
	de = Fn19234(m, b, l5, au)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	if de == 0 {
		goto a
	}
	dg = Fn19234(m, b, l3, av)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if dg == 0 {
		goto a
	}
	di = Fn19234(m, b, 25511800, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto b
	}
	if di == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax != 0 {
		goto S
	}
T:
	dB = *(*int32)(unsafe.Add(a, uint32(b)))
	bm = 0
	dC = Fn15127(m, dB, bm, i, bm, -1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto b
	}
	if dC == 0 {
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dG = Fn15131(m, dE, i, c+108, i+dF, 16)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto b
	}
	if dG == 0 {
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dI != 16 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bn = b + 112
	dK = Fn15131(m, dJ, bn, c+108, i, 16)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto b
	}
	if dK == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dM != 16 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dN == 16 {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)))
	dP = Fn15131(m, dO, b+128, c+108, bn, 16)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto b
	}
	if dP == 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dR == 16 {
		goto f
	}
a:
	s = 0
	goto e
f:
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if p == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(p) < uint32(k) {
		goto U
	}
	q = k
V:
	if 32 < uint32(q) {
		goto c
	}
	if k == 0 {
		goto j
	}
	bo = q & 3
	bp = 0
	if 4 <= uint32(q) {
		goto W
	}
	bu = bp
X:
	D = b + bu + 96
	bv = bo
Y:
	bw = D - 68
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	d6 = d4 ^ d5
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(d6)
	bx = 1
	by = bv - bx
	if by != 0 {
		D = D + bx
		bv = by
		goto Y
	}
j:
	if uint32(p) <= uint32(k) {
		goto c
	}
	bz = 16
	bA = p - k
	if uint32(bz) <= uint32(bA) {
		goto Z
	}
	E = bA
aa:
	bB = 3
	bC = E & bB
	bD = 0
	if uint32(bB) <= uint32(E-1) {
		goto ab
	}
	bI = bD
ac:
	r = bI + b + 60
	bJ = bC
ad:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(r+k+36))))
	el = ej ^ ek
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(el)
	bK = 1
	bL = bJ - bK
	if bL != 0 {
		r = r + bK
		bJ = bL
		goto ad
	}
	goto c
J:
	u = 32
	goto K
M:
	au = l6
	goto N
O:
	av = l4
	goto P
Q:
	aw = l2
	goto R
S:
	o = b + 76
	bg = 16 - ax
	if bg != 0 {
		goto ae
	}
af:
	cp = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = cp
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dk != 16 {
		goto ag
	}
	z = 32
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 16
	A = 0
ai:
	B = A + b
	bh = B + 96
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	C = c + 112 + A
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dn = dl ^ dm
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(dn)
	bi = B + 97
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(C+1))))
	dq = do ^ dp
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(dq)
	bj = B + 98
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	dt = dr ^ ds
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(dt)
	bk = B + 99
	du = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	dw = du ^ dv
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dw)
	bl = A + 4
	if z != bl {
		A = bl
		goto ai
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dy = Fn15131(m, dx, i, c+172, i, z)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto b
	}
	if dy == 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if dA != z {
		goto a
	}
	goto T
ae:
	base.MemoryFill(m, o+ax, int32(0), bg)
	goto af
ag:
	fy = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = fz
	z = 48
	goto ah
U:
	q = p
	goto V
W:
	ay = bp
aj:
	j = b + ay
	bq = j + 28
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(j+96))))
	dU = dS ^ dT
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dU)
	br = j + 29
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(j+97))))
	dX = dV ^ dW
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(dX)
	bs = j + 30
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+98))))
	d0 = dY ^ dZ
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(d0)
	bt = j + 31
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(j+99))))
	d3 = d1 ^ d2
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(d3)
	az = ay + 4
	if q&60 != az {
		ay = az
		goto aj
	}
	if bo == 0 {
		goto j
	}
	bu = az
	goto X
Z:
	E = bz
	goto aa
ab:
	F = bD
ak:
	G = F + b
	bE = G + 60
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	H = b + k + F
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(H+96))))
	d9 = d7 ^ d8
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(d9)
	bF = G + 61
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(H+97))))
	ec = ea ^ eb
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(ec)
	bG = G + 62
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(H+98))))
	ef = ed ^ ee
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(ef)
	bH = G + 63
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(H+99))))
	ei = eg ^ eh
	*(*uint8)(unsafe.Add(a, uint32(bH))) = uint8(ei)
	aA = F + 4
	if E&28 != aA {
		F = aA
		goto ak
	}
	if bC == 0 {
		goto c
	}
	bI = aA
	goto ac
p:
	l = l2
	goto q
r:
	I = bN
al:
	J = I + b
	bO = J + 28
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	K = l1 + I
	en = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	eo = em ^ en
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(eo)
	bP = J + 29
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	er = ep ^ eq
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(er)
	bQ = J + 30
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(K+2))))
	eu = es ^ et
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(eu)
	bR = J + 31
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	ex = ev ^ ew
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(ex)
	aB = I + 4
	if l&60 != aB {
		I = aB
		goto al
	}
	if bM == 0 {
		goto g
	}
	aC = aB
	goto s
u:
	N = bU
	goto v
w:
	O = bY
am:
	P = O + b
	bZ = P + 60
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	Q = O + (l1 + d)
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	eD = eB ^ eC
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(eD)
	b0 = P + 61
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	eG = eE ^ eF
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(eG)
	b1 = P + 62
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+2))))
	eJ = eH ^ eI
	*(*uint8)(unsafe.Add(a, uint32(b1))) = uint8(eJ)
	b2 = P + 63
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	eM = eK ^ eL
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(eM)
	aF = O + 4
	if N&28 != aF {
		O = aF
		goto am
	}
	if bX == 0 {
		goto d
	}
	aG = aF
	goto x
z:
	n = l4
	goto A
B:
	S = b6
an:
	T = S + b
	b7 = T + 28
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	U = l3 + S
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	eS = eQ ^ eR
	*(*uint8)(unsafe.Add(a, uint32(b7))) = uint8(eS)
	b8 = T + 29
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(U+1))))
	eV = eT ^ eU
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(eV)
	b9 = T + 30
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(U+2))))
	eY = eW ^ eX
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(eY)
	ca = T + 31
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(U+3))))
	e1 = eZ ^ e0
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(e1)
	aJ = S + 4
	if n&60 != aJ {
		S = aJ
		goto an
	}
	if b5 == 0 {
		goto h
	}
	aK = aJ
	goto C
E:
	W = cd
	goto F
G:
	X = ch
ao:
	Y = X + b
	ci = Y + 60
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	Z = X + (l3 + d)
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	e7 = e5 ^ e6
	*(*uint8)(unsafe.Add(a, uint32(ci))) = uint8(e7)
	cj = Y + 61
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	fa = e8 ^ e9
	*(*uint8)(unsafe.Add(a, uint32(cj))) = uint8(fa)
	ck = Y + 62
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(Z+2))))
	fd = fb ^ fc
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(fd)
	cl = Y + 63
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	fg = fe ^ ff
	*(*uint8)(unsafe.Add(a, uint32(cl))) = uint8(fg)
	aN = X + 4
	if W&28 != aN {
		X = aN
		goto ao
	}
	if cg == 0 {
		goto c
	}
	aO = aN
	goto H
}
func Fn19855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aR, b, K, f, L, H, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, g, d int32
	var h, z, c, e, A, i, B, j, C, k, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, D, E, F, G, N, y, O, I, P, bU, Q, bV, R, bW int32
	var bX, J, S, bY, bZ, b0, b1, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, b2, ad, ae, af, ag, ah, ai, aj int64
	var ak, b3, al, b4, am, b5, an, b6, ao, b7, ap, b8, aq, b9, ar, ca int64
	var as, at, au, av, aw, ax, ay, az, aA, q, r, s, t, u, v, w int64
	var x, l, cb, n, cc, o, cd, p, ce, cf, cg, ch, ci, aB, cj, ck int64
	var cl, cm, cn, co, cp, cq, aC, cr, cs, ct, cu, cv, cw, cx, cy, cz int64
	var cA, cB, cC, cD, cE, cF, cG, aD, aE, cH, cI, cJ, cK, cL, cM, cN int64
	var cO, cP, cQ, cR, cS, cT, cU, cV, cW, aF, aG, cX, cY, cZ, c0, c1 int64
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, aH, aI, dd, de, df int64
	var dg, dh, di, dj, dk, aJ, dl, dm, dn, do, dp, dq, dr, ds, aK, dt int64
	var du, dv, dw, dx, dy, dz, dA, aL, dB, dC, dD, dE, dF, dG, dH, dI int64
	var aM, dJ, dK, dL, dM, dN, dO, dP, dQ, aN, dR, dS, dT, dU, dV, dW int64
	var dX, dY, aO, dZ, d0, d1, d2, d3, d4, d5, d6, d7, aP, d8, d9, ea int64
	var eb, ec, ed, ee, ef, aQ, eg, eh, ei, ej, ek, el, em, en, eo, ep int64
	var eq, er, es, et, eu, ev int64
	aR = m.G0
	b = aR + -64
	K = l1 & 7
	f = l1
	L = l2
	for {
		if K != 0 {
			V = *(*int64)(unsafe.Add(a, uint32(f)+56))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
			W = *(*int64)(unsafe.Add(a, uint32(f)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
			X = *(*int64)(unsafe.Add(a, uint32(f)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
			Y = *(*int64)(unsafe.Add(a, uint32(f)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
			Z = *(*int64)(unsafe.Add(a, uint32(f)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
			aa = *(*int64)(unsafe.Add(a, uint32(f)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
			ab = *(*int64)(unsafe.Add(a, uint32(f)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
			ac = *(*int64)(unsafe.Add(a, uint32(l0)))
			b2 = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(b))) = ac ^ b2
			ad = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad ^ ab
			ae = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae ^ aa
			af = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = af ^ Z
			ag = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag ^ Y
			ah = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah ^ X
			ai = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai ^ W
			aj = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			as = ac
			at = ad
			au = ae
			av = af
			aw = ag
			ax = ah
			ay = ai
			az = aj
			aA = aj ^ V
		} else {
			ak = *(*int64)(unsafe.Add(a, uint32(l0)))
			b3 = *(*int64)(unsafe.Add(a, uint32(f)))
			*(*int64)(unsafe.Add(a, uint32(b))) = ak ^ b3
			al = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			b4 = *(*int64)(unsafe.Add(a, uint32(f)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = al ^ b4
			am = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			b5 = *(*int64)(unsafe.Add(a, uint32(f)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = am ^ b5
			an = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			b6 = *(*int64)(unsafe.Add(a, uint32(f)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = an ^ b6
			ao = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			b7 = *(*int64)(unsafe.Add(a, uint32(f)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao ^ b7
			ap = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			b8 = *(*int64)(unsafe.Add(a, uint32(f)+40))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap ^ b8
			aq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			b9 = *(*int64)(unsafe.Add(a, uint32(f)+48))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq ^ b9
			ar = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			ca = *(*int64)(unsafe.Add(a, uint32(f)+56))
			as = ak
			at = al
			au = am
			av = an
			aw = ao
			ax = ap
			ay = aq
			az = ar
			aA = ar ^ ca
		}
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
		q = as
		r = at
		s = au
		t = av
		u = aw
		v = ax
		w = ay
		x = az
		H = 16384
		for {
			aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
			aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+50)))
			aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
			aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
			aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
			aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
			aY = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
			a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+61)))
			a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
			a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
			a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
			a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
			a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
			a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
			a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
			ba = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
			bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
			bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
			bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
			be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
			bf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
			bg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
			bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
			bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
			bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+34)))
			bk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
			bl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
			bq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+42)))
			br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
			bs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
			bt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
			bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
			bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
			bw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
			bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+51)))
			by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
			bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+37)))
			bA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
			bB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
			bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			bD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
			bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+59)))
			bF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
			bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+45)))
			bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+38)))
			bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
			bJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
			bK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
			bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
			l = 29
			g = 2040
			d = 3
			cb = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			n = 37
			cc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			o = 45
			cd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			p = 53
			h = 56
			ce = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			z = base.I32_wrap_i64(t)
			c = 6
			e = 16320
			cf = *(*int64)(unsafe.Add(a, uint32(z<<(uint(c)%32)&e)+uint32(_consts[52])))
			A = base.I32_wrap_i64(s)
			i = 2
			cg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(i)%32))&e)+uint32(_consts[53])))
			B = base.I32_wrap_i64(r)
			j = 10
			ch = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(j)%32))&e)+uint32(_consts[54])))
			C = base.I32_wrap_i64(q)
			k = 18
			ci = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(k)%32))&e)+uint32(_consts[55])))
			aB = cb ^ (cc ^ (cd ^ (ce ^ (cf ^ (cg ^ (ch ^ ci))))))
			bM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
			cj = *(*int64)(unsafe.Add(a, uint32(bM<<(uint(c)%32))+uint32(_consts[49])))
			bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
			ck = *(*int64)(unsafe.Add(a, uint32(bN<<(uint(c)%32))+uint32(_consts[50])))
			bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+46)))
			cl = *(*int64)(unsafe.Add(a, uint32(bO<<(uint(c)%32))+uint32(_consts[51])))
			bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
			cm = *(*int64)(unsafe.Add(a, uint32(bP<<(uint(c)%32))+uint32(_consts[56])))
			bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
			cn = *(*int64)(unsafe.Add(a, uint32(bQ<<(uint(c)%32))+uint32(_consts[52])))
			bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
			co = *(*int64)(unsafe.Add(a, uint32(bR<<(uint(c)%32))+uint32(_consts[53])))
			bS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
			cp = *(*int64)(unsafe.Add(a, uint32(bS<<(uint(c)%32))+uint32(_consts[55])))
			bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
			cq = *(*int64)(unsafe.Add(a, uint32(bT<<(uint(c)%32))+uint32(_consts[54])))
			aC = aB ^ (cj ^ (ck ^ (cl ^ (cm ^ (cn ^ (co ^ (cp ^ cq)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
			cr = *(*int64)(unsafe.Add(a, uint32(bE<<(uint(c)%32))+uint32(_consts[55])))
			cs = *(*int64)(unsafe.Add(a, uint32(bF<<(uint(c)%32))+uint32(_consts[49])))
			ct = *(*int64)(unsafe.Add(a, uint32(bG<<(uint(c)%32))+uint32(_consts[50])))
			cu = *(*int64)(unsafe.Add(a, uint32(bH<<(uint(c)%32))+uint32(_consts[51])))
			cv = *(*int64)(unsafe.Add(a, uint32(bI<<(uint(c)%32))+uint32(_consts[56])))
			cw = *(*int64)(unsafe.Add(a, uint32(bJ<<(uint(c)%32))+uint32(_consts[52])))
			cx = *(*int64)(unsafe.Add(a, uint32(bK<<(uint(c)%32))+uint32(_consts[54])))
			cy = *(*int64)(unsafe.Add(a, uint32(bL<<(uint(c)%32))+uint32(_consts[53])))
			D = base.I32_wrap_i64(x)
			cz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(k)%32))&e)+uint32(_consts[55])))
			cA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			cB = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			cC = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			cD = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			cE = *(*int64)(unsafe.Add(a, uint32(A<<(uint(c)%32)&e)+uint32(_consts[52])))
			cF = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(i)%32))&e)+uint32(_consts[53])))
			cG = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(j)%32))&e)+uint32(_consts[54])))
			aD = cz ^ (cA ^ (cB ^ (cC ^ (cD ^ (cE ^ (cF ^ cG))))))
			aE = cr ^ (cs ^ (ct ^ (cu ^ (cv ^ (cw ^ (cx ^ cy)))))) ^ aD
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
			cH = *(*int64)(unsafe.Add(a, uint32(bw<<(uint(c)%32))+uint32(_consts[54])))
			cI = *(*int64)(unsafe.Add(a, uint32(bx<<(uint(c)%32))+uint32(_consts[55])))
			cJ = *(*int64)(unsafe.Add(a, uint32(by<<(uint(c)%32))+uint32(_consts[49])))
			cK = *(*int64)(unsafe.Add(a, uint32(bz<<(uint(c)%32))+uint32(_consts[50])))
			cL = *(*int64)(unsafe.Add(a, uint32(bA<<(uint(c)%32))+uint32(_consts[51])))
			cM = *(*int64)(unsafe.Add(a, uint32(bB<<(uint(c)%32))+uint32(_consts[56])))
			cN = *(*int64)(unsafe.Add(a, uint32(bC<<(uint(c)%32))+uint32(_consts[53])))
			cO = *(*int64)(unsafe.Add(a, uint32(bD<<(uint(c)%32))+uint32(_consts[52])))
			cP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(j)%32))&e)+uint32(_consts[54])))
			E = base.I32_wrap_i64(w)
			cQ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(k)%32))&e)+uint32(_consts[55])))
			cR = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			cS = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			cT = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			cU = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			cV = *(*int64)(unsafe.Add(a, uint32(B<<(uint(c)%32)&e)+uint32(_consts[52])))
			cW = *(*int64)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(i)%32))&e)+uint32(_consts[53])))
			aF = cP ^ (cQ ^ (cR ^ (cS ^ (cT ^ (cU ^ (cV ^ cW))))))
			aG = cH ^ (cI ^ (cJ ^ (cK ^ (cL ^ (cM ^ (cN ^ cO)))))) ^ aF
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
			cX = *(*int64)(unsafe.Add(a, uint32(bo<<(uint(c)%32))+uint32(_consts[52])))
			cY = *(*int64)(unsafe.Add(a, uint32(bp<<(uint(c)%32))+uint32(_consts[53])))
			cZ = *(*int64)(unsafe.Add(a, uint32(bq<<(uint(c)%32))+uint32(_consts[54])))
			c0 = *(*int64)(unsafe.Add(a, uint32(br<<(uint(c)%32))+uint32(_consts[55])))
			c1 = *(*int64)(unsafe.Add(a, uint32(bs<<(uint(c)%32))+uint32(_consts[49])))
			c2 = *(*int64)(unsafe.Add(a, uint32(bt<<(uint(c)%32))+uint32(_consts[50])))
			c3 = *(*int64)(unsafe.Add(a, uint32(bu<<(uint(c)%32))+uint32(_consts[56])))
			c4 = *(*int64)(unsafe.Add(a, uint32(bv<<(uint(c)%32))+uint32(_consts[51])))
			c5 = *(*int64)(unsafe.Add(a, uint32(D<<(uint(c)%32)&e)+uint32(_consts[52])))
			c6 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(i)%32))&e)+uint32(_consts[53])))
			F = base.I32_wrap_i64(v)
			c7 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(j)%32))&e)+uint32(_consts[54])))
			G = base.I32_wrap_i64(u)
			c8 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(k)%32))&e)+uint32(_consts[55])))
			c9 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			da = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			db = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			dc = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			aH = c5 ^ (c6 ^ (c7 ^ (c8 ^ (c9 ^ (da ^ (db ^ dc))))))
			aI = cX ^ (cY ^ (cZ ^ (c0 ^ (c1 ^ (c2 ^ (c3 ^ c4)))))) ^ aH
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
			dd = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			de = *(*int64)(unsafe.Add(a, uint32(E<<(uint(c)%32)&e)+uint32(_consts[52])))
			df = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(i)%32))&e)+uint32(_consts[53])))
			dg = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(j)%32))&e)+uint32(_consts[54])))
			dh = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(k)%32))&e)+uint32(_consts[55])))
			di = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			dj = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			dk = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			aJ = dd ^ (de ^ (df ^ (dg ^ (dh ^ (di ^ (dj ^ dk))))))
			dl = *(*int64)(unsafe.Add(a, uint32(bg<<(uint(c)%32))+uint32(_consts[56])))
			dm = *(*int64)(unsafe.Add(a, uint32(bh<<(uint(c)%32))+uint32(_consts[52])))
			dn = *(*int64)(unsafe.Add(a, uint32(bi<<(uint(c)%32))+uint32(_consts[53])))
			do = *(*int64)(unsafe.Add(a, uint32(bj<<(uint(c)%32))+uint32(_consts[54])))
			dp = *(*int64)(unsafe.Add(a, uint32(bk<<(uint(c)%32))+uint32(_consts[55])))
			dq = *(*int64)(unsafe.Add(a, uint32(bl<<(uint(c)%32))+uint32(_consts[49])))
			dr = *(*int64)(unsafe.Add(a, uint32(bm<<(uint(c)%32))+uint32(_consts[51])))
			ds = *(*int64)(unsafe.Add(a, uint32(bn<<(uint(c)%32))+uint32(_consts[50])))
			aK = aJ ^ (dl ^ (dm ^ (dn ^ (do ^ (dp ^ (dq ^ (dr ^ ds)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = aK
			dt = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			du = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			dv = *(*int64)(unsafe.Add(a, uint32(F<<(uint(c)%32)&e)+uint32(_consts[52])))
			dw = *(*int64)(unsafe.Add(a, uint32(int32(uint32(G)>>(uint(i)%32))&e)+uint32(_consts[53])))
			dx = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(j)%32))&e)+uint32(_consts[54])))
			dy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(k)%32))&e)+uint32(_consts[55])))
			dz = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			dA = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			aL = dt ^ (du ^ (dv ^ (dw ^ (dx ^ (dy ^ (dz ^ dA))))))
			dB = *(*int64)(unsafe.Add(a, uint32(a8<<(uint(c)%32))+uint32(_consts[51])))
			dC = *(*int64)(unsafe.Add(a, uint32(a9<<(uint(c)%32))+uint32(_consts[56])))
			dD = *(*int64)(unsafe.Add(a, uint32(ba<<(uint(c)%32))+uint32(_consts[52])))
			dE = *(*int64)(unsafe.Add(a, uint32(bb<<(uint(c)%32))+uint32(_consts[53])))
			dF = *(*int64)(unsafe.Add(a, uint32(bc<<(uint(c)%32))+uint32(_consts[54])))
			dG = *(*int64)(unsafe.Add(a, uint32(bd<<(uint(c)%32))+uint32(_consts[55])))
			dH = *(*int64)(unsafe.Add(a, uint32(be<<(uint(c)%32))+uint32(_consts[50])))
			dI = *(*int64)(unsafe.Add(a, uint32(bf<<(uint(c)%32))+uint32(_consts[49])))
			aM = aL ^ (dB ^ (dC ^ (dD ^ (dE ^ (dF ^ (dG ^ (dH ^ dI)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = aM
			dJ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(x)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			dK = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			dL = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(v)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			dM = *(*int64)(unsafe.Add(a, uint32(G<<(uint(c)%32)&e)+uint32(_consts[52])))
			dN = *(*int64)(unsafe.Add(a, uint32(int32(uint32(z)>>(uint(i)%32))&e)+uint32(_consts[53])))
			dO = *(*int64)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(j)%32))&e)+uint32(_consts[54])))
			dP = *(*int64)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(k)%32))&e)+uint32(_consts[55])))
			dQ = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(q)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			aN = dJ ^ (dK ^ (dL ^ (dM ^ (dN ^ (dO ^ (dP ^ dQ))))))
			dR = *(*int64)(unsafe.Add(a, uint32(a0<<(uint(c)%32))+uint32(_consts[50])))
			dS = *(*int64)(unsafe.Add(a, uint32(a1<<(uint(c)%32))+uint32(_consts[51])))
			dT = *(*int64)(unsafe.Add(a, uint32(a2<<(uint(c)%32))+uint32(_consts[56])))
			dU = *(*int64)(unsafe.Add(a, uint32(a3<<(uint(c)%32))+uint32(_consts[52])))
			dV = *(*int64)(unsafe.Add(a, uint32(a4<<(uint(c)%32))+uint32(_consts[53])))
			dW = *(*int64)(unsafe.Add(a, uint32(a5<<(uint(c)%32))+uint32(_consts[54])))
			dX = *(*int64)(unsafe.Add(a, uint32(a6<<(uint(c)%32))+uint32(_consts[49])))
			dY = *(*int64)(unsafe.Add(a, uint32(a7<<(uint(c)%32))+uint32(_consts[55])))
			aO = aN ^ (dR ^ (dS ^ (dT ^ (dU ^ (dV ^ (dW ^ (dX ^ dY)))))))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
			dZ = *(*int64)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(i)%32))&e)+uint32(_consts[53])))
			d0 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(j)%32))&e)+uint32(_consts[54])))
			d1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(F)>>(uint(k)%32))&e)+uint32(_consts[55])))
			d2 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(u)>>(uint(l)%64)))&g<<(uint(d)%32))+uint32(_consts[49])))
			d3 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(t)>>(uint(n)%64)))&g<<(uint(d)%32))+uint32(_consts[50])))
			d4 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(s)>>(uint(o)%64)))&g<<(uint(d)%32))+uint32(_consts[51])))
			d5 = *(*int64)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(r)>>(uint(p)%64)))<<(uint(d)%32)|h)+uint32(_consts[52])))
			d6 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
			d7 = *(*int64)(unsafe.Add(a, uint32(C<<(uint(c)%32)&e)+uint32(_consts[52])))
			aP = dZ ^ (d0 ^ (d1 ^ (d2 ^ (d3 ^ (d4 ^ (d5 ^ (d6 ^ d7)))))))
			d8 = *(*int64)(unsafe.Add(a, uint32(aS<<(uint(c)%32))+uint32(_consts[53])))
			d9 = *(*int64)(unsafe.Add(a, uint32(aT<<(uint(c)%32))+uint32(_consts[54])))
			ea = *(*int64)(unsafe.Add(a, uint32(aU<<(uint(c)%32))+uint32(_consts[55])))
			eb = *(*int64)(unsafe.Add(a, uint32(aV<<(uint(c)%32))+uint32(_consts[49])))
			ec = *(*int64)(unsafe.Add(a, uint32(aW<<(uint(c)%32))+uint32(_consts[50])))
			ed = *(*int64)(unsafe.Add(a, uint32(aX<<(uint(c)%32))+uint32(_consts[51])))
			ee = *(*int64)(unsafe.Add(a, uint32(aY<<(uint(c)%32))+uint32(_consts[52])))
			ef = *(*int64)(unsafe.Add(a, uint32(aZ<<(uint(c)%32))+uint32(_consts[56])))
			aQ = aP ^ (d8 ^ (d9 ^ (ea ^ (eb ^ (ec ^ (ed ^ (ee ^ ef)))))))
			*(*int64)(unsafe.Add(a, uint32(b))) = aQ
			N = H + 8
			if N != 16464 {
				q = aP
				r = aF
				s = aD
				t = aB
				u = aN
				v = aL
				w = aJ
				x = aH
				H = N
				continue
			}
			break
			break
		}
		if K != 0 {
			y = -64
			for {
				O = l0 + y
				I = -64
				P = O - I
				bU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
				Q = f + y
				bV = int32(*(*uint8)(unsafe.Add(a, uint32(Q-I))))
				R = b + y
				bW = int32(*(*uint8)(unsafe.Add(a, uint32(R-I))))
				bX = bU ^ (bV ^ bW)
				*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bX)
				J = 65
				S = O + J
				bY = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
				bZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q+J))))
				b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+J))))
				b1 = bY ^ (bZ ^ b0)
				*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(b1)
				T = y + 2
				if T != 0 {
					y = T
					continue
				}
				break
				break
			}
		} else {
			eg = *(*int64)(unsafe.Add(a, uint32(f)))
			eh = *(*int64)(unsafe.Add(a, uint32(l0)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = eg ^ eh ^ aQ
			ei = *(*int64)(unsafe.Add(a, uint32(f)+8))
			ej = *(*int64)(unsafe.Add(a, uint32(l0)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei ^ ej ^ aG
			ek = *(*int64)(unsafe.Add(a, uint32(f)+16))
			el = *(*int64)(unsafe.Add(a, uint32(l0)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ek ^ el ^ aE
			em = *(*int64)(unsafe.Add(a, uint32(f)+24))
			en = *(*int64)(unsafe.Add(a, uint32(l0)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = em ^ en ^ aC
			eo = *(*int64)(unsafe.Add(a, uint32(f)+32))
			ep = *(*int64)(unsafe.Add(a, uint32(l0)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = eo ^ ep ^ aO
			eq = *(*int64)(unsafe.Add(a, uint32(f)+40))
			er = *(*int64)(unsafe.Add(a, uint32(l0)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = eq ^ er ^ aM
			es = *(*int64)(unsafe.Add(a, uint32(f)+48))
			et = *(*int64)(unsafe.Add(a, uint32(l0)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = es ^ et ^ aK
			eu = *(*int64)(unsafe.Add(a, uint32(f)+56))
			ev = *(*int64)(unsafe.Add(a, uint32(l0)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+56)) = eu ^ ev ^ aI
		}
		U = L - 1
		if U != 0 {
			f = f - -64
			L = U
			continue
		}
		break
		break
	}
	return
}
func Fn20510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, o, d, g, cL, a3, cM, a4, a5, ac, a6, a7, cN, a8, a9, t int32
	var cO, cP, c, cQ, P, ba, cR, cS, bb, cT, cU, cV, cW, cX, bc, bd int32
	var Q, cY, ad, ae, af, be, cZ, c0, bf, bg, c1, c2, c3, c4, c5, c6 int32
	var bh, c7, bi, c8, bj, bk, bl, bm, c9, ag, bn, bo, bp, bq, da, db int32
	var R, ah, br, bs, bt, ai, bu, bv, aj, bw, dc, dd, bx, by, bz, bA int32
	var bB, bC, bD, S, de, df, ak, al, am, bE, dg, dh, bF, bG, an, di int32
	var dj, bH, bI, bJ, T, ao, D, E, dk, dl, dm, dn, do, bK, bL, ap int32
	var bM, bN, dp, l, aq, ar, bO, dq, dr, ds, dt, du, dv, as, dw, bP int32
	var bQ, dx, U, h, at, bR, bS, bT, au, bU, av, dy, dz, aw, bV, bW int32
	var dA, dB, dC, dD, dE, bX, dF, b, dG, dH, dI, bY, p, bZ, ax, dJ int32
	var dK, dL, dM, dN, dO, V, dP, dQ, F, dR, dS, dT, dU, dV, ay, dW int32
	var dX, i, dY, dZ, d0, d1, d2, d3, b0, d4, d5, d6, b1, b2, G, d7 int32
	var d8, d9, ea, eb, b3, az, ec, ed, ee, ef, H, b4, b5, b6, b7, b8 int32
	var eg, b9, eh, ei, aA, ca, ej, ek, cb, cc, W, el, cd, I, ce, aB int32
	var aC, em, en, eo, u, q, w, aD, aE, J, aF, v, ep, x, cf, cg int32
	var eq, er, es, et, eu, ev, ch, aG, aH, ci, ew, ex, ey, cj, ck, cl int32
	var ez, K, eA, X, k, eB, eC, cm, aI, cn, eD, eE, eF, eG, Y, aJ int32
	var eH, eI, eJ, co, eK, Z, cp, eL, eM, eN, cq, eO, eP, eQ, eR, eS int32
	var eT, L, cr, eU, eV, eW, cs, eX, aK, eY, ct, eZ, e0, e1, e2, e3 int32
	var cu, e4, e5, cv, e6, cw, e7, e8, e9, fa, fb, cx, fc, fd, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, cy, fe, aa, cz, aT, aU, aV, aW, cA, ab int32
	var ff, cB, aX, fg, cC, aY, fh, fi, fj, fk, fl, fm, fn, fo, cD, fp int32
	var fq, fr, fs, ft, fu, aZ, cE, cF, cG, cH, cI, fv, fw, a0, N, fx int32
	var fy, fz, fA, fB, fC, cJ, fD, fE, fF, fG, fH, cK, O, fI, fJ, fK int32
	var fL, fM, y, z, A, B, C, r, n, e, s, f, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var f6, a1, a2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dJ, dW, d5, ea, ed, ej, es, eu, eI, eO, eQ, eS, eV, eZ, e4, e8
	_, _, _, _, _, _ = fa, fj, fn, fx, f0, f2
	j = 0
	o = m.G0
	d = o + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if cL != 0 {
		r = l1
		n = l2
		e = j
		s = d
		f = g
		goto b
	}
	a3 = l1 + 52
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	if cM&1 != 0 {
		goto G
	}
	a9 = a3
H:
	t = 0
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(a9)))
	c = Fn20112(m, l0, t, cO, cP)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if P == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)))
	cR = *(*int32)(unsafe.Add(a, uint32(ba)+528))
	if cR == 0 {
		goto I
	}
J:
	Fn19920(m, ba, P)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = c
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+21)))
	cV = cU | 1024
	*(*uint16)(unsafe.Add(a, uint32(l1)+21)) = uint16(cV)
	if c == 0 {
		r = l1
		n = l2
		e = t
		s = d
		f = g
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cW + 1
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if cX&2 == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	Fn19984(m, l0, 8569922, d)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	c3 = c2 | 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(c3)
	r = l1
	n = l2
	e = t
	s = d
	f = g
b:
	Fn20386(m, f, r)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if n != 0 {
		goto M
	}
N:
	if e == 0 {
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(f)+356))
	if uint32(fP) <= uint32(e) {
		goto o
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(f)+348))
	if uint32(fQ) <= uint32(e) {
		goto O
	}
	fS = *(*int32)(unsafe.Add(a, uint32(f)+352))
	if uint32(e) < uint32(fS) {
		goto o
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = fT
	*(*int32)(unsafe.Add(a, uint32(f)+336)) = e
c:
	m.G0 = s - -64
	return
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a5 == 0 {
		goto P
	}
	ac = a4 + 12
	a6 = -1
Q:
	a7 = a6 + 1
	cN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cN != a5 {
		ac = ac + 16
		a6 = a7
		goto Q
	}
	a8 = a7
R:
	a9 = a4 + a8<<4
	goto H
P:
	a8 = -32768
	goto R
a:
	return
I:
	cS = *(*int32)(unsafe.Add(a, uint32(P)+24))
	bb = cS - 1
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bb
	if bb != 0 {
		goto m
	}
	goto J
n:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if c4 == 0 {
		goto S
	}
T:
	bi = 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if c8&bi == 0 {
		goto U
	}
p:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	bo = bj
	bp = c + 43
	bq = base.B2i32(bj == 2)
V:
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	f6 = *(*int64)(unsafe.Add(a, uint32(da)+32))
	if f6&16384 == 0 {
		goto h
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if db != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if br == 0 {
		goto W
	}
	bs = br
	bt = 0
	ai = ah + 1
X:
	bu = (bt + bs&223) * -1640531535
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bv != 0 {
		bs = bv
		bt = bu
		ai = ai + 1
		goto X
	}
	aj = bu
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+68))
	if bw != 0 {
		goto Z
	}
	by = R + 60
	bz = R - -64
aa:
	bA = 25704900
	bB = *(*int32)(unsafe.Add(a, uint32(by)))
	if bB == 0 {
		an = bA
		goto i
	}
	bC = bz
	bD = bB
ab:
	S = *(*int32)(unsafe.Add(a, uint32(bC)))
	de = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if aj != de {
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ak = df
	al = ah
ac:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if am == bE {
		goto ad
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[57]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[57]))))
	if dg != dh {
		goto q
	}
ae:
	bF = 1
	ak = ak + bF
	al = al + bF
	goto ac
K:
	Q = bd
af:
	cY = *(*int32)(unsafe.Add(a, uint32(Q)))
	ad = cY
	ae = bc
ag:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == be {
		goto ah
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[57]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[57]))))
	if cZ != c0 {
		goto ai
	}
aj:
	bf = 1
	ad = ad + bf
	ae = ae + bf
	goto ag
ai:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bg != 0 {
		Q = bg
		goto af
	}
	goto L
ah:
	if af != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Q
	goto n
r:
	if bJ != 1 {
		goto ak
	}
al:
	dl = Fn20577(m, l0, c)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != 0 {
		r = l1
		n = l2
		e = t
		s = d
		f = g
		goto b
	}
am:
	dn = Fn20642(m, l0, c, ao)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	if dn != 0 {
		r = l1
		n = l2
		e = t
		s = d
		f = g
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bL == 0 {
		goto an
	}
	ap = bK + 12
	bM = -1
ao:
	bN = bM + 1
	dp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dp != bL {
		ap = ap + 16
		bM = bN
		goto ao
	}
	l = bN
ap:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(ar)+364))
	if bO == aq {
		U = j
		goto d
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+181)))
	if dq != 0 {
		U = j
		goto d
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if dr != 0 {
		U = j
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)+368))
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	du = *(*int32)(unsafe.Add(a, uint32(bK+l<<4)))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	as = m.T0[bO].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, ds, 9, dt, 0, du, dv)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if as == 1 {
		goto aq
	}
	if as&-3 == 0 {
		U = as
		goto d
	}
	bP = 1
	bQ = 8652067
ar:
	Fn19984(m, l0, bQ, 0)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bP
	r = l1
	n = l2
	e = t
	s = d
	f = g
	goto b
U:
	bk = c + 43
	bl = 0
	bm = Fn20640(m, l0, c, 129, bl, bl)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	bn = base.B2i32(ag == 2)
	if bm != 0 {
		bJ = ag
		T = bi
		ao = bm
		D = bk
		E = bn
		goto r
	}
	bo = ag
	bp = bk
	bq = bn
	goto V
S:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(c6)+28))
	if bh == 0 {
		goto p
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	if c7 == 0 {
		goto p
	}
	goto T
s:
	bJ = bo
	T = base.B2i32(bI != 0)
	ao = 0
	D = bp
	E = bq
	goto r
t:
	bI = bH
	goto s
h:
	bH = 0
	goto t
as:
	if dj != 0 {
		bH = 1
		goto t
	}
	goto h
W:
	aj = 0
	goto Y
Z:
	dc = *(*int32)(unsafe.Add(a, uint32(R)+56))
	dd = base.I32_rem_u_s(aj, dc)
	bx = bw + dd<<3
	by = bx
	bz = bx + 4
	goto aa
i:
	di = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if di != 0 {
		goto at
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	goto as
au:
	an = bA
	goto i
q:
	bG = bD - 1
	if bG != 0 {
		bC = S
		bD = bG
		goto ab
	}
	goto au
ad:
	if am != 0 {
		goto ae
	}
	an = S
	goto i
at:
	bI = 1
	goto s
ak:
	dk = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if 0 < dk {
		goto am
	}
	goto al
an:
	l = -32768
	goto ap
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	at = h + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bR != 0 {
		goto av
	}
	av = aq
aw:
	if E != 0 {
		goto ax
	}
	aw = 0
	bV = j
ay:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bW != 0 {
		b = bW
		goto u
	}
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if dA != 0 {
		goto v
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l0)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB)+80)))
	if dC&8 != 0 {
		goto v
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	dE = dD | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(dE)
v:
	bX = Fn20115(m, l0)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if bX != 0 {
		b = bX
		goto u
	}
	y = l1
	z = l2
	A = t
	B = d
	C = g
e:
	if aw == 0 {
		r = y
		n = z
		e = A
		s = B
		f = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+260)) = bV
	r = y
	n = z
	e = A
	s = B
	f = C
	goto b
aq:
	bP = 23
	bQ = 8894810
	goto ar
av:
	bS = aq
	bT = bR
az:
	au = bS + 1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+20))
	if bU != 0 {
		bS = au
		bT = bU
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = au + at
	av = au
	goto aw
ax:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = dz
	aw = l0
	bV = dy
	goto ay
u:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if dG == 0 {
		goto aA
	}
aB:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if bY != 0 {
		goto aC
	}
	p = l0
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+92))
	ax = int32(1) << (uint(l) % 32)
	if bZ&ax != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = int32(int64(ax) | int64(bZ))
	if l != 1 {
		goto w
	}
	dJ = Fn20002(m, p)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
w:
	dL = *(*int32)(unsafe.Add(a, uint32(p)+88))
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = int32(int64(dL) | int64(ax))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	dN = dM | T
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(dN)
	if E != 0 {
		goto aE
	}
aF:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = V
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = a1
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0
	dP = Fn20556(m, o+-44, l2)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		y = l1
		z = l2
		A = V
		B = d
		C = g
		goto e
	}
	F = 0
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if dR&1 == F {
		i = F
		goto f
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if dS != 0 {
		i = F
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if dT != 0 {
		i = F
		goto f
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if dU&8 != 0 {
		i = F
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = dV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ay
	dW = Fn20420(m, b, 73, 0, ay)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	i = ay
f:
	if (base.B2i32(l2|U != 0)|T)&1 != 0 {
		goto x
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dY == 1 {
		goto x
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn20624(m, l0, l, dZ, 1, d0)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if d2&128 == 0 {
		goto aG
	}
aH:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b1 == 0 {
		goto aI
	}
	if i != 0 {
		goto aJ
	}
	b2 = -1
aK:
	G = b1
aL:
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(G)+55)))
	if d7&3 != 2 {
		goto y
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if d8&128 == 0 {
		goto y
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	ea = Fn20421(m, b, 147, d9, l, b2)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
z:
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if b5 != 0 {
		G = b5
		goto aL
	}
	O = 0
g:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if fI != 0 {
		goto j
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if fJ != 0 {
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if fK == 0 {
		goto j
	}
	Fn20650(m, l0)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
j:
	if i != 0 {
		goto aM
	}
aN:
	y = l1
	z = l2
	A = O
	B = d
	C = g
	goto e
aA:
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	dI = dH | 16
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(dI)
	goto aB
aC:
	p = bY
	goto aD
aE:
	Fn20643(m, l0, c, l2, h)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h
	goto aF
x:
	b6 = 1
	b7 = 20
	if T&b6 != 0 {
		goto aO
	}
	b8 = 28
aP:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if int32(uint32(eg&64)>>6) != 0 {
		goto aQ
	}
	b9 = b8
aR:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if eh&128 == 0 {
		goto aS
	}
	cb = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cc == cb {
		I = cb
		goto A
	}
	W = cc
aT:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(W)+55)))
	if el&3 == 2 {
		I = W
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if cd != 0 {
		W = cd
		goto aT
	}
	I = 0
A:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(I)+50)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ce + aB
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC + 1
	em = Fn20420(m, b, 120, aC, aB)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn20644(m, l0, I)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	u = I
	q = aB
	w = aC
	aD = j
	aE = em
	J = ce + 1
aU:
	aF = 0
	v = Fn20606(m, l0, l1, l2, aF, aF, aF, b9, at)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if v == 0 {
		y = l1
		z = l2
		A = V
		B = d
		C = g
		goto e
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+20))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+46)))
	if x != 1 {
		goto aV
	}
aW:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(v)+48)))
	if er&1 != 0 {
		goto aX
	}
aY:
	if i != 0 {
		goto aZ
	}
a0:
	ch = base.I32_wrap_i64(int64(uint64(a2) >> 32))
	if u != 0 {
		goto a1
	}
	cl = 1
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	K = ez + cl
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	Fn20645(m, b, c, h, -1, K)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if x == 0 {
		goto a2
	}
	X = K
a3:
	k = Fn19943(m, g, base.I64_extend_i32_u(av+2))
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if k == 0 {
		goto a4
	}
	cm = base.I32_wrap_i64(a2)
	aI = av + 1
	if aI != 0 {
		goto a5
	}
a6:
	cn = 0
	*(*uint8)(unsafe.Add(a, uint32(aI+k))) = uint8(cn)
	if cn <= cm {
		goto a7
	}
a8:
	if 0 <= a2 {
		goto a9
	}
ba:
	if aE != 0 {
		goto bb
	}
bc:
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = eG - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = Y
	if E != 0 {
		goto k
	}
	if x != 2 {
		goto bd
	}
	aJ = Fn20552(m, b, 15)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = Fn20646(m, l0, c, 116, 8, h, k, o+-4, o+-8)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aJ != co-1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
k:
	cv = 0
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if e6 == 1 {
		goto bf
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(k+(cw-h)))))
	if e7 == 0 {
		goto bg
	}
	e8 = Fn20128(m, b, 28, cw, Y, X, q)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
bg:
	aO = k
	aP = X
	aQ = 0
	aR = cv
	aS = Y
	cy = q
bh:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if fe != 1 {
		goto bi
	}
	aa = aO
	cz = aP
	aT = aQ
	aU = aR
	aV = aS
bj:
	aW = 0
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cA == aW {
		aX = aW
		goto B
	}
	ab = cA
bk:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if g == ff {
		goto bl
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if cB != 0 {
		ab = cB
		goto bk
	}
	aX = aW
B:
	Fn20648(m, l0, c)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cC != 0 {
		goto bm
	}
	aY = l0
bn:
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+27)))
	fi = fh | 2
	*(*uint16)(unsafe.Add(a, uint32(aY)+27)) = uint16(fi)
	if x != 1 {
		goto C
	}
	fj = Fn20553(m, b, 124, h)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if fl != 0 {
		goto C
	}
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(fm)
C:
	fn = Fn20544(m, b, 7, 0, 1, cz, aX, -12)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cD <= 0 {
		aZ = aa
		cE = aT
		cF = aU
		cG = aV
		goto D
	}
	fp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fq = 2
	*(*uint16)(unsafe.Add(a, uint32(fp+cD*20-18))) = uint16(fq)
	if aT == 0 {
		cH = aa
		cI = aV
		goto E
	}
	a0 = aa
	N = aU
bo:
	if u != 0 {
		goto bp
	}
	Fn20561(m, b, N)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF)+87)))
	if fG != 0 {
		goto bq
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cK = fH + N*20
br:
	*(*int32)(unsafe.Add(a, uint32(cK)+8)) = fE
	O = a0
	goto g
aG:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto bs
	}
	b0 = -1
bt:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = Fn20544(m, b, 147, d3, l, b0, d4, -1)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aH
bs:
	b0 = i
	goto bt
aI:
	O = 0
	goto g
aJ:
	b2 = i
	goto aK
y:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+44))
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ec = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if !(ec <= az) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = az + 1
		ef = *(*int32)(unsafe.Add(a, uint32(b)+104))
		H = ef + az*20
		b4 = 0
		*(*int32)(unsafe.Add(a, uint32(H)+16)) = b4
		*(*int32)(unsafe.Add(a, uint32(H)+12)) = b4
		*(*int32)(unsafe.Add(a, uint32(H)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(H)+4)) = b3
		*(*int32)(unsafe.Add(a, uint32(H))) = 147
		goto z
	}
	ed = Fn20127(m, b, 147, b3, l, 0)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto z
aO:
	b8 = b7
	goto aP
aQ:
	b9 = b7
	goto aR
aS:
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aA = ei + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aA
	ca = 0
	ej = Fn20420(m, b, 77, ca, aA)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	u = ca
	q = b6
	w = j
	aD = aA
	aE = j
	J = 0
	goto aU
aV:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if cf != 0 {
		goto bu
	}
	cg = l0
bv:
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(cg)+20)) = uint8(eq)
	goto aW
bu:
	cg = cf
	goto bv
aX:
	es = Fn20553(m, b, 145, h)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aY
aZ:
	eu = Fn20420(m, b, 88, i, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto a0
E:
	Fn20608(m, b, cI)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	Fn20617(m, v)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	O = cH
	goto g
D:
	if cE != 0 {
		a0 = aZ
		N = cF
		goto bo
	}
	cH = aZ
	cI = cG
	goto E
bi:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+60))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	Fn20649(m, l0, c, ao, fr, fs, aP, cy, base.B2i32(ft == 0), 11, x, ch)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	aZ = aO
	cE = aQ
	cF = aR
	cG = aS
	goto D
l:
	aO = aL
	aP = L
	aQ = aM
	aR = aN
	aS = 0
	cy = cr
	goto bh
bw:
	cx = 0
	fc = Fn20421(m, b, 48, aD, cx, L)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aL = cx
	aM = 1
	aN = fc
	goto l
bx:
	fa = Fn20420(m, b, 136, w, L)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aL = 0
	aM = aK
	aN = cs
	goto l
bd:
	e4 = Fn20646(m, l0, c, 116, 8, h, k, o+-4, o+-8)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto k
be:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+87)))
	if e2 != 0 {
		goto by
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cu = e3 + aJ*20
bz:
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = co
	goto k
F:
	Fn20617(m, v)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if E == 0 {
		goto bA
	}
bB:
	if u == 0 {
		goto bw
	}
	cs = Fn20553(m, b, 36, w)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	aK = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if eY != aK {
		goto bx
	}
	ct = 0
	eZ = Fn20421(m, b, 96, w, ct, L)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	aL = ct
	aM = aK
	aN = cs
	goto l
a2:
	eS = Fn20420(m, b, 158, aD, K)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	L = K
	cr = cl
	goto F
bC:
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Z = eK + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
	cp = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if cp != 0 {
		goto bD
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	eM = Fn20647(m, eL, u)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cq = eM
bE:
	eO = Fn20544(m, b, 99, J, q, Z, cq, q)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn20128(m, b, 140, w, Z, J, q)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	L = Z
	cr = 0
	goto F
a1:
	if 0 < q {
		goto bF
	}
bG:
	if x == 0 {
		goto bC
	}
	X = J
	goto a3
bF:
	aG = 0
	aH = J
	ci = q
bH:
	ew = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ex = int32(*(*int16)(unsafe.Add(a, uint32(ew+aG))))
	Fn20645(m, b, c, h, ex, aH)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cj = 1
	ck = ci - cj
	if ck != 0 {
		aG = aG + 2
		aH = aH + cj
		ci = ck
		goto bH
	}
	goto bG
a4:
	Fn20617(m, v)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	y = l1
	z = l2
	A = V
	B = d
	C = g
	goto e
a5:
	base.MemoryFill(m, k, int32(1), aI)
	goto a6
a7:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(k+(cm-h)))) = uint8(eD)
	goto a8
a9:
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(k+(ch-h)))) = uint8(eE)
	goto ba
bb:
	Fn20607(m, b, aE)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bc
bD:
	cq = cp
	goto bE
bA:
	eV = Fn20646(m, l0, c, 116, 8, h, 0, o+-4, o+-8)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bB
by:
	cu = 25704920
	goto bz
bf:
	aa = k
	cz = X
	aT = 0
	aU = cv
	aV = Y
	goto bj
bl:
	aX = ab
	goto B
bm:
	aY = cC
	goto bn
bp:
	fx = Fn20420(m, b, 40, w, N+1)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fA = *(*int32)(unsafe.Add(a, uint32(b)))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+87)))
	if fB != 0 {
		goto bI
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cJ = fC + N*20
bJ:
	*(*int32)(unsafe.Add(a, uint32(cJ)+8)) = fz
	O = a0
	goto g
bI:
	cJ = 25704920
	goto bJ
bq:
	cK = 25704920
	goto br
aM:
	Fn20651(m, b, i, 8905996)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto aN
M:
	Fn19924(m, f, n)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto N
o:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+528))
	if fU != 0 {
		goto bK
	}
	fW = *(*int32)(unsafe.Add(a, _consts[58]))
	if fW != 0 {
		goto bL
	}
bM:
	f4 = *(*int32)(unsafe.Add(a, _consts[59]))
	m.T0[f4].(func(*base.Module, int32))(m, e)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto c
O:
	fR = *(*int32)(unsafe.Add(a, uint32(f)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = fR
	*(*int32)(unsafe.Add(a, uint32(f)+344)) = e
	goto c
bK:
	Fn19923(m, f, e)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
bL:
	fX = *(*int32)(unsafe.Add(a, _consts[60]))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = 25704416
	f1 = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, _consts[61])) = f1 - fY
	f2 = 25704452
	f3 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = f3 - 1
	goto bM
}
func Fn20778(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b6, e, b7, U, b8, h, b9, an, w, p, ao, ap, ca, cb, cc, aq int32
	var aL, cd, ce, cf, aM, cg, K, D, ch, ci, cj, ck, cl, cm, aN, x int32
	var cn, aO, ar, aP, aQ, aR, co, aS, k, aT, aU, aV, l, aW, aX, s int32
	var aY, cp, cq, aZ, a0, a1, cr, as, cs, ct, cu, cv, cw, cx, a2, E int32
	var a3, cy, L, cz, at, cA, cB, cC, a4, a5, au, q, a6, cD, cE, cF int32
	var a7, cG, a8, a9, ba, cH, cI, V, cJ, cK, N, bb, n, o, b, d int32
	var c, f, j, i, W, t, bc, cL, cM, cN, cO, cP, X, cQ, av, aw int32
	var cR, cS, Y, bd, be, y, ax, bf, r, bg, cT, bh, bi, bj, cU, bk int32
	var cV, ay, bl, bm, cW, az, bn, cX, bo, bp, bq, br, Z, cY, cZ, bs int32
	var aa, c0, bt, bu, ab, ac, c1, bv, aA, c2, c3, c4, aB, bw, c5, u int32
	var bx, by, v, F, bz, bA, c6, bB, c7, bC, c8, c9, bD, da, db, dc int32
	var bE, dd, bF, de, bG, df, ad, dg, g, bH, dh, bI, di, aC, bJ, dj int32
	var bK, dk, dl, dm, dn, bL, do, bM, O, dp, aD, dq, dr, bN, ds, dt int32
	var P, ae, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, Q, dF, dG int32
	var dH, bO, bP, dI, dJ, aE, aF, bQ, dK, aG, bR, dL, dM, dN, bS, dO int32
	var bT, bU, bV, bW, dP, bX, dQ, R, S, z, A, dR, dS, G, dT, dU int32
	var dV, dW, dX, bY, dY, bZ, b0, dZ, d0, d1, af, B, ag, C, T, ah int32
	var ai, aj, d2, b1, H, I int32
	var aH, b2, ak, aI, b3, b4, d3, d4, d5, d6, J, d7, d8, b5, d9, al int64
	var aJ, ea, eb, aK, am int64
	_, _, _ = cn, dl, dL
	b6 = m.G0
	e = b6 - 128
	m.G0 = e
	b7 = 65535
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(b7)
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	an = b8 + b9*48
	w = an + 8
	p = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(an)+21)))
	if ap&2 != 0 {
		goto A
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(p)+28)))
	if cb&128 != 0 {
		goto B
	}
	aq = e + 16
	aL = 0
	base.MemoryFill(m, aq, aL, int32(72))
	cd = 3
	*(*uint16)(unsafe.Add(a, uint32(e)+71)) = uint16(cd)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 65539
	ce = 5
	*(*uint8)(unsafe.Add(a, uint32(e)+70)) = uint8(ce)
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(aL)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(p)+38)))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(cf)
	aM = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+68)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 10
	if ap&aM != 0 {
		K = aq
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cg
	K = aq
m:
	D = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ch != 0 {
		n = D
		goto c
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(U)+40)))
	if ci&4128 != 0 {
		n = D
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck)+33)))
	if cl&128 == 0 {
		n = D
		goto c
	}
	if ap&147 != 0 {
		n = D
		goto c
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if cm&16 != 0 {
		n = D
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	x = int32(*(*int16)(unsafe.Add(a, uint32(p)+38)))
	if 11 <= x {
		goto C
	}
	aS = 0
D:
	k = base.I32_extend16_s(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aT <= 0 {
		n = D
		goto c
	}
	if k < -6 {
		goto E
	}
	aU = 44
F:
	aV = x + k
	l = aN
G:
	aW = 0
	d3 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aX = l + 32
	d4 = *(*int64)(unsafe.Add(a, uint32(aX)))
	if d3&d4 != 0 {
		N = aW
		goto t
	}
	s = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aY != cp {
		q = s
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if cq&130 == 0 {
		q = s
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if aZ&88 == 0 {
		goto u
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if a1&3 == 0 {
		q = s
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+36))
	if cr != aY {
		q = s
		goto b
	}
	if aZ&24 == 0 {
		goto u
	}
	if a1&2 != 0 {
		q = s
		goto b
	}
u:
	d5 = *(*int64)(unsafe.Add(a, uint32(l)+32))
	if d5&0 != 0 {
		q = s
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if as < 0 {
		q = s
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(cu+as*12)+5)))
	cw = Fn20820(m, cs, cv)
	a = m.M
	if cw == 0 {
		q = s
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if a2 != 0 {
		goto H
	}
I:
	au = 1
v:
	q = au
b:
	if q == 0 {
		N = aW
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a6
	*(*uint16)(unsafe.Add(a, uint32(h)+24)) = uint16(a6)
	cD = *(*int32)(unsafe.Add(a, uint32(h)+52))
	*(*int32)(unsafe.Add(a, uint32(cD))) = l
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(p)+43)))
	if cE != 2 {
		goto J
	}
K:
	a7 = aV - 25
L:
	cG = 43
	*(*uint16)(unsafe.Add(a, uint32(h)+22)) = uint16(cG)
	a8 = base.I32_extend16_s(a7)
	a9 = 0
	if a9 < a8 {
		goto M
	}
	ba = a9
N:
	*(*uint16)(unsafe.Add(a, uint32(h)+18)) = uint16(ba)
	if 43 <= k {
		goto O
	}
	if k < 12 {
		V = aU
		goto n
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(23786395-k))))
	V = cI + 43
n:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = 16384
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(V)
	d6 = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(h))) = d6 | l1
	cJ = Fn20823(m, l0, h)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	N = cJ
t:
	if N != 0 {
		n = N
		goto c
	}
	bb = l + 48
	if uint32(bb) < uint32(aN+aT*48) {
		l = bb
		goto G
	}
	n = N
c:
	if n != 0 {
		H = n
		I = e
		goto g
	}
	if K == 0 {
		H = n
		I = e
		goto g
	}
	o = l0
	J = l1
	b = h
	d = e
	c = K
	f = w
	j = p
	i = U
	W = 1
	t = ao
P:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bc == 0 {
		goto w
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	cN = Fn20824(m, cL, cM, t, bc)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto w
	}
	af = o
	am = J
	B = 0
	ag = b
	C = d
	T = f
	ah = j
	ai = i
	aj = t
o:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+13)))
	if d2&2 != 0 {
		H = B
		I = C
		goto g
	}
	if B != 0 {
		H = B
		I = C
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if b1 != 0 {
		o = af
		J = am
		b = ag
		d = C
		c = b1
		f = T
		j = ah
		i = ai
		W = W + 1
		t = aj
		goto P
	}
	H = B
	I = C
g:
	m.G0 = I + 128
	return H
A:
	ca = *(*int32)(unsafe.Add(a, uint32(w)+36))
	K = ca
	goto m
B:
	cc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	K = cc
	goto m
C:
	aH = base.I64_extend_i32_s(x)
	if 255 < uint32(x) {
		goto Q
	}
	ar = 40
	ak = aH
R:
	if 16 <= uint64(ak) {
		goto S
	}
	aR = ar
	b4 = ak
T:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(b4)&7<<1)+uint32(_consts[63]))))
	aS = aR + co - 43
	goto D
Q:
	cn = base.B2i32(4095 < uint32(x))
	if 4095 < uint32(x) {
		goto U
	}
	b2 = int64(uint64(aH) >> 4)
V:
	if 4095 < uint32(x) {
		goto W
	}
	aO = 80
X:
	ar = aO
	ak = b2
	goto R
U:
	b2 = int64(uint64(aH) >> 8)
	goto V
W:
	aO = 120
	goto X
S:
	aP = ar
	aI = ak
Y:
	b3 = int64(uint64(aI) >> 1)
	aQ = aP + 10
	if 31 < uint64(aI) {
		aP = aQ
		aI = b3
		goto Y
	}
	aR = aQ
	b4 = b3
	goto T
E:
	aU = 43
	goto F
H:
	E = a2
Z:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+50)))
	if a3 == 0 {
		goto p
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	L = 0
aa:
	cz = int32(*(*int16)(unsafe.Add(a, uint32(L+cy))))
	if cz == as {
		goto ab
	}
	a4 = L + 2
	if a3<<1 != a4 {
		L = a4
		goto aa
	}
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if a5 != 0 {
		E = a5
		goto Z
	}
	goto I
ab:
	at = 0
	if L == at {
		au = at
		goto v
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+55)))
	if cA&128 == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = int32(*(*int16)(unsafe.Add(a, uint32(cB+L+2))))
	if cC <= 20 {
		goto p
	}
	au = at
	goto v
J:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+29)))
	if cF&64 == 0 {
		a7 = aV + 28
		goto L
	}
	goto K
M:
	ba = a8
	goto N
O:
	if 74 < uint32(k) {
		V = k + base.B2i32(uint32(k) < 93)
		goto n
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))))
	V = k + cH
	goto n
a:
	return 0
w:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if cP&1 != 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(X)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(av)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(X)
	aw = 1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if cR&4 != 0 {
		v = aw
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if Y == 0 {
		v = aw
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bd <= 0 {
		v = aw
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = bd
	ax = 0
ad:
	bf = *(*int32)(unsafe.Add(a, uint32(Y+8+ax<<4)))
	if bf == 0 {
		u = y
		goto f
	}
	r = bf
ae:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bg&532480 != 0 {
		goto af
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bk = cU
ag:
	switch bk&255 - 168 {
	case 0, 2:
		goto ah
	default:
	}
ai:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bp == 0 {
		u = y
		goto f
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if bq == 0 {
		u = y
		goto f
	}
	br = bq
	Z = 0
aj:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY+Z<<1))))
	if cZ == 65534 {
		goto ak
	}
	aB = br
al:
	bw = Z + 1
	if uint32(bw) < uint32(aB&65535) {
		br = aB
		Z = bw
		goto aj
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	u = c5
f:
	bx = 1
	by = ax + bx
	if by < u {
		y = u
		ax = by
		goto ad
	}
	v = bx
e:
	F = base.I32_extend16_s(av)
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	bA = 3
	if bz&bA == bA {
		goto am
	}
	if bz&32 != 0 {
		goto an
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	d8 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	b5 = d7 & d8
	*(*int64)(unsafe.Add(a, uint32(d))) = b5
	bE = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bE != 0 {
		goto ao
	}
	al = b5
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 512
	if al != int64(-9223372036854775807-1) {
		goto aq
	}
ar:
	df = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = 0
	dg = m.G0
	g = dg - 48
	m.G0 = g
	bH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bH == ad {
		O = ad
		goto q
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if dh&8 != 0 {
		goto x
	}
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if bI == 0 {
		O = ad
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = di
	bJ = bI
as:
	dj = int32(*(*int16)(unsafe.Add(a, uint32(aC))))
	if 63 <= dj {
		goto x
	}
	bK = bJ - 1
	if bK != 0 {
		aC = aC + 2
		bJ = bK
		goto as
	}
	O = ad
q:
	m.G0 = g + 48
	if O == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	P = dp | O
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
j:
	if v == 0 {
		Q = W
		goto l
	}
	ae = 0
	du = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if du&128 != 0 {
		Q = ae
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dv != 0 {
		Q = ae
		goto l
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if dw&2 != 0 {
		Q = ae
		goto l
	}
	ea = *(*int64)(unsafe.Add(a, uint32(d)))
	if ea != 0 {
		goto d
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if dx&4 != 0 {
		goto d
	}
	dy = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	dz = int32(*(*int16)(unsafe.Add(a, uint32(j)+40)))
	if dz <= dy {
		goto d
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+40)))
	if dA&4 != 0 {
		goto d
	}
	dB = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if dB == 0 {
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD)+80)))
	if dE&32 != 0 {
		goto d
	}
	Q = ae
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(Q)
	dF = int32(*(*int16)(unsafe.Add(a, uint32(c)+48)))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(j)+40)))
	dH = base.I32_div_s(dF*15, dG)
	bO = av + dH + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bO)
	eb = *(*int64)(unsafe.Add(a, uint32(d)))
	if eb != 0 {
		goto at
	}
au:
	Fn20825(m, t, b, F)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if dU&16 == 0 {
		goto y
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if dV == 0 {
		goto y
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(F)
d:
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(bZ)
	b0 = Fn20826(m, o, f, c, bZ)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if d0 != 1 {
		af = o
		am = J
		B = b0
		ag = b
		C = d
		T = f
		ah = j
		ai = i
		aj = t
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = d1 | 256
	af = o
	am = J
	B = b0
	ag = b
	C = d
	T = f
	ah = j
	ai = i
	aj = t
	goto o
ac:
	af = o
	am = J
	B = 0
	ag = b
	C = d
	T = f
	ah = j
	ai = i
	aj = t
	goto o
af:
	if bg&524288 != 0 {
		goto av
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bh != 114 {
		bk = bh
		goto ag
	}
	bi = r + 12
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != 0 {
		r = bj
		goto ae
	}
	u = y
	goto f
av:
	cT = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bi = cT + 8
	goto aw
ah:
	cV = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if cV != be {
		goto ai
	}
	ay = 0
	bl = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if bl < ay {
		v = ay
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if bm == 0 {
		u = y
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = cW
	bn = bm
ax:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bl&65535 == cX {
		v = ay
		goto e
	}
	bo = bn - 1
	if bo != 0 {
		az = az + 2
		bn = bo
		goto ax
	}
	u = y
	goto f
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(bp+8+Z<<4)))
	aa = r
ay:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+5)))
	if c0&32 == 0 {
		bu = aa
		goto az
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if bt != 0 {
		aa = bt
		goto ay
	}
	bu = 0
az:
	ab = 0
	if bs == ab {
		aA = ab
		goto z
	}
	ac = bs
aA:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+5)))
	if c1&32 == 0 {
		aA = ac
		goto z
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bv != 0 {
		ac = bv
		goto aA
	}
	aA = 0
z:
	c2 = Fn20718(m, ab, bu, aA, be)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	if c2 == 0 {
		v = ab
		goto e
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	aB = c4
	goto al
h:
	bY = Fn20823(m, o, b)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(F)
	if bY != 0 {
		H = bY
		I = d
		goto g
	}
	goto d
r:
	dX = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+22)) = uint16(dX)
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 256
	c6 = F + 16
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(c6)
	if v != 0 {
		goto aB
	}
	bB = W
aC:
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(bB)
	Fn20825(m, t, b, F)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(f)+13)))
	if bC&4 != 0 {
		goto aD
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if dc&4 != 0 {
		goto r
	}
	goto h
aB:
	bB = 0
	goto aC
aD:
	if bC&64 != 0 {
		goto aE
	}
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bD = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+5)))
	if da&32 != 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(bD)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = db
	goto h
aE:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c8 | 33554432
	goto aF
an:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	P = 576
	goto k
ao:
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	bF = 0
	Fn20782(m, dd, c, bE, d, bF, bF)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(d)))
	al = d9
	goto ap
s:
	if al != 0 {
		goto j
	}
	aD = 576
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+28)))
	if dq&128 == 0 {
		P = aD
		goto k
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if dr != 0 {
		P = aD
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, _consts[66]))
	if bN == 0 {
		goto j
	}
	ds = m.T0[bN].(func(*base.Module, int32) int32)(m, 700)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if ds == 0 {
		goto j
	}
	P = aD
	goto k
aq:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(c)+55)))
	if bG&2048 == 0 {
		goto s
	}
	if al == 0 {
		goto s
	}
	if bG&1024 != 0 {
		goto s
	}
	goto ar
x:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aJ
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = df
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 14163
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 14113
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = g + 36
	dk = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(dk)
	dl = Fn20571(m, g+8, bH)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if dn != 0 {
		goto aG
	}
	bL = 64
aH:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+45)))
	if do != 0 {
		goto aI
	}
	bM = bL
aJ:
	O = bM
	goto q
aG:
	bL = 67108864
	goto aH
aI:
	bM = 0
	goto aJ
at:
	bP = F + 16
	dI = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if 0 < dI {
		goto aK
	}
	R = bO
	S = bP
aL:
	z = base.I32_extend16_s(R)
	A = base.I32_extend16_s(S)
	if A <= z {
		goto aM
	}
	if z+49 < A {
		goto aN
	}
	if z+31 < A {
		goto aO
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(A-z)+uint32(_consts[67]))))
	G = S + dS
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(G)
	goto au
aK:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = 12
	aF = bP
	bQ = 0
aP:
	dK = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aG = dK + aE
	bR = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = 14160
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = dJ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = d + 88
	if bR != 0 {
		goto aQ
	}
aR:
	bS = int32(*(*int16)(unsafe.Add(a, uint32(aG-4))))
	if 0 < bS {
		goto aS
	}
	bU = bS
aT:
	bV = bU + aF
	bW = bQ + 1
	dP = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if bW < dP {
		aE = aE + 48
		aF = bV
		bQ = bW
		goto aP
	}
	bX = bV
aU:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	R = dQ
	S = bX
	goto aL
aQ:
	dL = Fn20528(m, d+96, bR)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+116)))
	if dN != 0 {
		bX = aF
		goto aU
	}
	goto aR
aS:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if dO&130 != 0 {
		goto aV
	}
	bT = -1
aW:
	bU = bT
	goto aT
aV:
	bT = -20
	goto aW
aM:
	if A+49 < z {
		G = R
		goto i
	}
	if !(A+31 < z) {
		dR = int32(*(*uint8)(unsafe.Add(a, uint32(z-A)+uint32(_consts[67]))))
		G = R + dR
		goto i
	}
	G = R + 1
	goto i
aN:
	G = S
	goto i
aO:
	G = S + 1
	goto i
y:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if dW&4 == 0 {
		goto h
	}
	goto r
	goto r
}
func Fn20804(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var x, C, y, D, aZ, o, c, aa, E, a0, F, a1, ab, ac, G, a2 int64
	var g, ad, b, H, ae, af, I, a3, h, ag, p, ah, ai, J, a4, i int64
	var aj, K, L, a5, j, N int64
	var a6, a7, a8, ak, a9, al, O, am, ba, an, q, ao, bb, ap, bc, aq int32
	var P, ar, bd, as, r, at, be, au, bf, av, Q, aw, bg, ax, ay, bh int32
	var z, az, R, k, s, aA, bi, aB, bj, aC, S, aD, bk, aE, bl, d int32
	var aF, bm, bn, T, A, aG, U, l, t, aH, bo, aI, bp, aJ, V, aK int32
	var bq, aL, br, e, aM, bs, u, B, aN, W, n, v, aO, bt, aP, bu int32
	var aQ, X, aR, bv, aS, bw, f, aT, bx, Y, w, aU, by, aV, bz, aW int32
	var Z, aX, bA, aY, bB int32
	x = 0
	a6 = m.G0
	m.G0 = a6 - 32
	a7 = m.G0
	if a7 < 0 {
		goto s
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if a8 != 179 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ak == a9 {
		y = 1
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if al < 2 {
		goto g
	}
	O = l0 + 12
	C = 1
	am = al - 1
t:
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak == ba {
		y = int64(1) << (uint(C) % 64)
		goto h
	}
	an = am - 1
	if an != 0 {
		O = O + 4
		C = C + 1
		am = an
		goto t
	}
g:
	y = 0
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if q != 0 {
		goto u
	}
	c = y
v:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 0 {
		goto w
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ay&4096 != 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if z == 0 {
		b = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az <= 0 {
		b = c
		goto a
	}
	R = 0
	ab = 0
	k = az
y:
	s = *(*int32)(unsafe.Add(a, uint32(z+8+R<<4)))
	if s == 0 {
		goto z
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bi != 168 {
		goto i
	}
	if aA&32 != 0 {
		goto i
	}
	ac = 1
	aB = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aB == bj {
		g = ac
		d = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aC < 2 {
		goto A
	}
	S = l0 + 12
	G = ac
	aD = aC - 1
B:
	bk = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB == bk {
		goto C
	}
	aE = aD - 1
	if aE != 0 {
		S = S + 4
		G = G + 1
		aD = aE
		goto B
	}
	g = 0
	d = k
b:
	ad = g | ab
	aF = R + 1
	if aF < d {
		R = aF
		ab = ad
		k = d
		goto y
	}
	b = ad | c
a:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch bm - 169 {
	case 0, 3:
		goto D
	default:
		N = b
	}
j:
	bB = m.G0
	m.G0 = bB + 32
	return N
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bb != 168 {
		goto k
	}
	if ao&32 != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == bc {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq < 2 {
		o = x
		goto f
	}
	P = l0 + 12
	D = 1
	ar = aq - 1
F:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if ap == bd {
		goto G
	}
	as = ar - 1
	if as != 0 {
		P = P + 4
		D = D + 1
		ar = as
		goto F
	}
	o = x
f:
	c = o | y
	goto v
k:
	if ao&8454144 != 0 {
		goto H
	}
	aZ = Fn20804(m, l0, q)
	a = m.M
	o = aZ
	goto f
E:
	o = 1
	goto f
G:
	o = int64(1) << (uint(D) % 64)
	goto f
H:
	o = x
	goto f
w:
	at = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if be != 168 {
		goto l
	}
	if at&32 != 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if au == bf {
		goto I
	}
	aa = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if av < 2 {
		F = aa
		goto m
	}
	Q = l0 + 12
	E = 1
	aw = av - 1
J:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if au == bg {
		goto K
	}
	ax = aw - 1
	if ax != 0 {
		Q = Q + 4
		E = E + 1
		aw = ax
		goto J
	}
	F = aa
m:
	b = F | c
	goto a
l:
	if at&8454144 != 0 {
		b = c
		goto a
	}
	a0 = Fn20804(m, l0, r)
	a = m.M
	F = a0
	goto m
I:
	b = c | 1
	goto a
K:
	b = int64(1)<<(uint(E)%64) | c
	goto a
x:
	if ay&64 != 0 {
		goto L
	}
M:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a1 = Fn20818(m, l0, bh)
	a = m.M
	b = a1 | c
	goto a
L:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto M
z:
	g = 0
	d = k
	goto b
i:
	if aA&8454144 != 0 {
		g = 0
		d = k
		goto b
	}
	a2 = Fn20804(m, l0, s)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	g = a2
	d = bl
	goto b
A:
	g = 0
	d = k
	goto b
C:
	g = int64(1) << (uint(G) % 64)
	d = k
	goto b
D:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if bn&1 == 0 {
		N = b
		goto j
	}
	H = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	A = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if A == 0 {
		u = T
		p = H
		goto n
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if aG <= 0 {
		u = T
		p = H
		goto n
	}
	U = 0
	ae = H
	l = aG
N:
	t = *(*int32)(unsafe.Add(a, uint32(A+8+U<<4)))
	if t == 0 {
		goto O
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bo != 168 {
		goto o
	}
	if aH&32 != 0 {
		goto o
	}
	af = 1
	aI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aI == bp {
		h = af
		e = l
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aJ < 2 {
		goto P
	}
	V = l0 + 12
	I = af
	aK = aJ - 1
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(V)))
	if aI == bq {
		goto R
	}
	aL = aK - 1
	if aL != 0 {
		V = V + 4
		I = I + 1
		aK = aL
		goto Q
	}
	h = 0
	e = l
c:
	ag = h | ae
	aM = U + 1
	if aM < e {
		U = aM
		ae = ag
		l = e
		goto N
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	u = bs
	p = ag
n:
	B = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if B == 0 {
		Y = u
		K = p
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if aN <= 0 {
		Y = u
		K = p
		goto p
	}
	W = 0
	n = aN
	ah = x
S:
	v = *(*int32)(unsafe.Add(a, uint32(B+8+W<<4)))
	if v == 0 {
		goto T
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bt != 168 {
		goto q
	}
	if aO&32 != 0 {
		goto q
	}
	ai = 1
	aP = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aP == bu {
		i = ai
		f = n
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aQ < 2 {
		goto U
	}
	X = l0 + 12
	J = ai
	aR = aQ - 1
V:
	bv = *(*int32)(unsafe.Add(a, uint32(X)))
	if aP == bv {
		goto W
	}
	aS = aR - 1
	if aS != 0 {
		X = X + 4
		J = J + 1
		aR = aS
		goto V
	}
	i = 0
	f = n
d:
	aj = i | ah
	aT = W + 1
	if aT < f {
		W = aT
		n = f
		ah = aj
		goto S
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Y = bx
	K = p | aj
p:
	w = *(*int32)(unsafe.Add(a, uint32(Y)+40))
	if w == 0 {
		j = 0
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if by != 168 {
		goto r
	}
	if aU&32 != 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aV == bz {
		j = 1
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aW < 2 {
		j = 0
		goto e
	}
	Z = l0 + 12
	L = 1
	aX = aW - 1
X:
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aV == bA {
		j = int64(1) << (uint(L) % 64)
		goto e
	}
	aY = aX - 1
	if aY != 0 {
		Z = Z + 4
		L = L + 1
		aX = aY
		goto X
	}
	j = 0
e:
	N = j | K | b
	goto j
O:
	h = 0
	e = l
	goto c
o:
	if aH&8454144 != 0 {
		h = 0
		e = l
		goto c
	}
	a3 = Fn20804(m, l0, t)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	h = a3
	e = br
	goto c
P:
	h = 0
	e = l
	goto c
R:
	h = int64(1) << (uint(I) % 64)
	e = l
	goto c
T:
	i = 0
	f = n
	goto d
q:
	if aO&8454144 != 0 {
		i = 0
		f = n
		goto d
	}
	a4 = Fn20804(m, l0, v)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	i = a4
	f = bw
	goto d
U:
	i = 0
	f = n
	goto d
W:
	i = int64(1) << (uint(J) % 64)
	f = n
	goto d
r:
	if aU&8454144 != 0 {
		j = 0
		goto e
	}
	a5 = Fn20804(m, l0, w)
	a = m.M
	j = a5
	goto e
}
func Fn20818(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var bl, bm, h, c, H, I, an, Q, i, w, ao, bn, ap, bo, aq, R int32
	var ar, bp, as, bq, d, at, J, au, S, j, x, av, br, aw, bs, ax int32
	var T, ay, bt, az, bu, e, aA, K, aB, U, k, y, aC, bv, aD, bw int32
	var aE, V, aF, bx, aG, by, f, aH, z, aI, bz, aJ, bA, aK, W, aL int32
	var bB, aM, A, aN, bC, aO, bD, aP, X, aQ, bE, aR, bF, Y, v, aS int32
	var bG, bH, bI, b, B, aT, bJ, aU, bK, aV, Z, aW, bL, aX, bM, l int32
	var aY, L, aZ, aa, n, C, a0, bN, a1, bO, a2, ab, a3, bP, a4, bQ int32
	var g, a5, a6, bR, a7, bS int32
	var N, a8, a9, ac, bT, o, ba, D, bb, bc, ad, bU, p, bd, E, be int64
	var bf, ae, bV, q, bg, af, ag, bW, r, ah, bX, s, ai, aj, bY, ak int64
	var O, al, bZ, t, F, bh, bi, am, b0, u, bj, G, P, bk int64
	bl = m.G0
	m.G0 = bl - 32
	bm = m.G0
	if bm < 0 {
		goto t
	}
	if l1 == 0 {
		goto u
	}
	h = l0 + 12
	c = l1
	N = 0
v:
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if I == 0 {
		D = N
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if an <= 0 {
		D = N
		goto i
	}
	Q = 0
	a8 = 0
	i = an
w:
	w = *(*int32)(unsafe.Add(a, uint32(I+8+Q<<4)))
	if w == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn != 168 {
		goto j
	}
	if ao&32 != 0 {
		goto j
	}
	a9 = 1
	ap = *(*int32)(unsafe.Add(a, uint32(w)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == bo {
		o = a9
		d = i
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aq < 2 {
		goto y
	}
	R = h
	ac = a9
	ar = aq - 1
z:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if ap == bp {
		goto A
	}
	as = ar - 1
	if as != 0 {
		R = R + 4
		ac = ac + 1
		ar = as
		goto z
	}
	o = 0
	d = i
a:
	ba = o | a8
	at = Q + 1
	if at < d {
		Q = at
		a8 = ba
		i = d
		goto w
	}
	D = ba | N
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if J == 0 {
		E = D
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if au <= 0 {
		E = D
		goto k
	}
	S = 0
	bb = 0
	j = au
B:
	x = *(*int32)(unsafe.Add(a, uint32(J+8+S<<4)))
	if x == 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if br != 168 {
		goto l
	}
	if av&32 != 0 {
		goto l
	}
	bc = 1
	aw = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aw == bs {
		p = bc
		e = j
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ax < 2 {
		goto D
	}
	T = h
	ad = bc
	ay = ax - 1
E:
	bt = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw == bt {
		goto F
	}
	az = ay - 1
	if az != 0 {
		T = T + 4
		ad = ad + 1
		ay = az
		goto E
	}
	p = 0
	e = j
b:
	bd = p | bb
	aA = S + 1
	if aA < e {
		S = aA
		bb = bd
		j = e
		goto B
	}
	E = bd | D
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if K == 0 {
		af = E
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if aB <= 0 {
		af = E
		goto m
	}
	U = 0
	be = 0
	k = aB
G:
	y = *(*int32)(unsafe.Add(a, uint32(K+8+U<<4)))
	if y == 0 {
		goto H
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bv != 168 {
		goto n
	}
	if aC&32 != 0 {
		goto n
	}
	bf = 1
	aD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aD == bw {
		q = bf
		f = k
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aE < 2 {
		goto I
	}
	V = h
	ae = bf
	aF = aE - 1
J:
	bx = *(*int32)(unsafe.Add(a, uint32(V)))
	if aD == bx {
		goto K
	}
	aG = aF - 1
	if aG != 0 {
		V = V + 4
		ae = ae + 1
		aF = aG
		goto J
	}
	q = 0
	f = k
c:
	bg = q | be
	aH = U + 1
	if aH < f {
		U = aH
		be = bg
		k = f
		goto G
	}
	af = bg | E
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z == 0 {
		r = 0
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bz != 168 {
		goto o
	}
	if aI&32 != 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aJ == bA {
		r = 1
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aK < 2 {
		r = 0
		goto d
	}
	W = h
	ag = 1
	aL = aK - 1
L:
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aJ == bB {
		r = int64(1) << (uint(ag) % 64)
		goto d
	}
	aM = aL - 1
	if aM != 0 {
		W = W + 4
		ag = ag + 1
		aL = aM
		goto L
	}
	r = 0
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if A == 0 {
		s = 0
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bC != 168 {
		goto p
	}
	if aN&32 != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aO == bD {
		s = 1
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP < 2 {
		s = 0
		goto e
	}
	X = h
	aQ = aP - 1
	ah = 1
M:
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aO == bE {
		s = int64(1) << (uint(ah) % 64)
		goto e
	}
	aR = aQ - 1
	if aR != 0 {
		X = X + 4
		aQ = aR
		ah = ah + 1
		goto M
	}
	s = 0
e:
	ai = s | (r | af)
	if H == 0 {
		P = ai
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	if bF <= 0 {
		P = ai
		goto q
	}
	aj = ai
	Y = 0
N:
	v = H + 8 + Y*48
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+13)))
	if aS&4 != 0 {
		goto O
	}
	b = aS
	ak = aj
P:
	if b&2048 == 0 {
		goto Q
	}
	aY = b
	F = ak
R:
	if aY&8 == 0 {
		G = F
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if L == 0 {
		G = F
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if aZ <= 0 {
		G = F
		goto h
	}
	aa = 0
	bh = 0
	n = aZ
S:
	C = *(*int32)(unsafe.Add(a, uint32(L+8+aa<<4)))
	if C == 0 {
		goto T
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bN != 168 {
		goto r
	}
	if a0&32 != 0 {
		goto r
	}
	bi = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a1 == bO {
		u = bi
		g = n
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if a2 < 2 {
		goto U
	}
	ab = h
	am = bi
	a3 = a2 - 1
V:
	bP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if a1 == bP {
		goto W
	}
	a4 = a3 - 1
	if a4 != 0 {
		ab = ab + 4
		am = am + 1
		a3 = a4
		goto V
	}
	u = 0
	g = n
f:
	bj = u | bh
	a5 = aa + 1
	if a5 < g {
		aa = a5
		bh = bj
		n = g
		goto S
	}
	G = bj | F
h:
	a6 = Y + 1
	bR = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 < bR {
		aj = G
		Y = a6
		goto N
	}
	P = G
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if a7 != 0 {
		c = a7
		N = P
		goto v
	}
	bk = P
X:
	bS = m.G0
	m.G0 = bS + 32
	return bk
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bk = 0
	goto X
x:
	o = 0
	d = i
	goto a
j:
	if ao&8454144 != 0 {
		o = 0
		d = i
		goto a
	}
	bT = Fn20804(m, l0, w)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	o = bT
	d = bq
	goto a
y:
	o = 0
	d = i
	goto a
A:
	o = int64(1) << (uint(ac) % 64)
	d = i
	goto a
C:
	p = 0
	e = j
	goto b
l:
	if av&8454144 != 0 {
		p = 0
		e = j
		goto b
	}
	bU = Fn20804(m, l0, x)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	p = bU
	e = bu
	goto b
D:
	p = 0
	e = j
	goto b
F:
	p = int64(1) << (uint(ad) % 64)
	e = j
	goto b
H:
	q = 0
	f = k
	goto c
n:
	if aC&8454144 != 0 {
		q = 0
		f = k
		goto c
	}
	bV = Fn20804(m, l0, y)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	q = bV
	f = by
	goto c
I:
	q = 0
	f = k
	goto c
K:
	q = int64(1) << (uint(ae) % 64)
	f = k
	goto c
o:
	if aI&8454144 != 0 {
		r = 0
		goto d
	}
	bW = Fn20804(m, l0, z)
	a = m.M
	r = bW
	goto d
p:
	if aN&8454144 != 0 {
		s = 0
		goto e
	}
	bX = Fn20804(m, l0, A)
	a = m.M
	s = bX
	goto e
O:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bY = Fn20818(m, l0, bH)
	a = m.M
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(v)+13)))
	b = bI
	ak = bY | aj
	goto P
Q:
	O = 0
	B = *(*int32)(unsafe.Add(a, uint32(v)+40))
	if B == 0 {
		l = b
		t = O
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bJ != 168 {
		goto s
	}
	if aT&32 != 0 {
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aU == bK {
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aV < 2 {
		l = b
		t = O
		goto g
	}
	al = 1
	Z = h
	aW = aV - 1
Z:
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aU == bL {
		goto aa
	}
	aX = aW - 1
	if aX != 0 {
		al = al + 1
		Z = Z + 4
		aW = aX
		goto Z
	}
	l = b
	t = O
g:
	aY = l
	F = t | ak
	goto R
s:
	if aT&8454144 != 0 {
		l = b
		t = O
		goto g
	}
	bZ = Fn20804(m, l0, B)
	a = m.M
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+13)))
	l = bM
	t = bZ
	goto g
Y:
	l = b
	t = 1
	goto g
aa:
	l = b
	t = int64(1) << (uint(al) % 64)
	goto g
T:
	u = 0
	g = n
	goto f
r:
	if a0&8454144 != 0 {
		u = 0
		g = n
		goto f
	}
	b0 = Fn20804(m, l0, C)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	u = b0
	g = bQ
	goto f
U:
	u = 0
	g = n
	goto f
W:
	u = int64(1) << (uint(am) % 64)
	g = n
	goto f
}
func Fn21794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, H, b, k, I, l, e, g, n, h, o, f, J, K, L, p int32
	var N, O, q, P, Q, R, S, r, T, U, V, W, X, s, Y, Z int32
	var t, aa, ab, ac, ad, ae, u, af, v, ag, ah, ai, aj, ak, w, al int32
	var am, an, ao, ap, aq, ar, as, at, x, au, av, aw, y, ax, ay, az int32
	var aA, z, aB, A, aC, aD, aE, aF, aG, aH, aI, aJ, i, B, aK, C int32
	var D, aL, E, aM, F, aN, aO, aP, G, aQ, aR, aS, c int32
	var j, aT int64
	d = l4
	H = m.G0
	b = H - 128
	m.G0 = b
	k = (d - 13) & 255
	if uint32(k) <= 3 {
		goto i
	}
	l = 768
j:
	e = *(*int32)(unsafe.Add(a, uint32(l+l0)))
	if l3 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = 0
	if e != 0 {
		i = e
		goto f
	}
h:
	switch d - 13 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		c = 0
		goto a
	default:
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+155)))
	if J&8 != 0 {
		goto o
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = p
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+440)))
	if O&8 == p {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if q == 0 {
		goto g
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	if P != 0 {
		goto p
	}
q:
	S = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+150)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = Fn21784(m, l0, l1, 8569609, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if r != 0 {
		c = r
		goto a
	}
	Fn21812(m, l0, l1, 17)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 128
	return c
i:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[68]))))
	l = I
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = base.B2i32(aK == 42)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C + B
	D = Fn21784(m, l0, l1, 8580673, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if D != 0 {
		c = D
		goto a
	}
	if l0 == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if E == d {
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aM&8 == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if F != 0 {
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, _consts[69]))
	if aP <= 0 {
		goto c
	}
s:
	G = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(d<<(uint(G)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(E<<(uint(G)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn21526(m, l0, 9006936, b+96)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(d)
	c = 0
	goto a
k:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = g + 1
	if e == 0 {
		goto h
	}
	n = 0
	if g < n {
		i = e
		goto f
	}
	h = n
	o = e
t:
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if g <= h {
		goto u
	}
	if f != 0 {
		h = h + 1
		o = f
		goto t
	}
u:
	if f == 0 {
		goto h
	}
	i = f
	goto f
n:
	if l0 == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if z == 21 {
		goto d
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aB&8 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if A != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, _consts[69]))
	if aE <= 0 {
		goto d
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9108744
	aF = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn21526(m, l0, 9006936, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
d:
	aH = 21
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aH)
	aI = Fn21815(m, l0, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = aI
	goto a
m:
	az = Fn21814(m, l0, l1, l2, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	c = az
	goto a
l:
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae != 0 {
		goto x
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	if j != -1 {
		goto y
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ar&1 == 0 {
		goto z
	}
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	x = Fn21784(m, l0, l1, 8569414, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	Fn21812(m, l0, l1, 34)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = 0
	goto a
o:
	K = Fn21811(m, l0, l1, l2)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = K
		goto a
	}
b:
	return 0
g:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+148)))
	if V != 0 {
		goto B
	}
	ac = Fn21811(m, l0, l1, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	c = ac
	goto a
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R == 47 {
		goto g
	}
	goto q
B:
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+150)) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + Y
	t = Fn21784(m, l0, l1, 8558005, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if t != 0 {
		c = t
		goto a
	}
	Fn21812(m, l0, l1, 17)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	c = 0
	goto a
x:
	if l0 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if u == 0 {
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if af&8 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if v != 0 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, _consts[69]))
	if ai <= 0 {
		goto e
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9065370
	aj = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn21526(m, l0, 9006936, b+80)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
e:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(w)
	c = w
	goto a
C:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if ag <= 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < ah {
		goto D
	}
	goto e
y:
	if 0 <= j {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	ao = an & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(ao)
F:
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	ap = Fn21813(m, l0, l1, l2, aT)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = ap
	goto a
E:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = j
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	am = al | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(am)
	goto F
G:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	y = Fn21784(m, l0, l1, 8569593, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if y != 0 {
		c = y
		goto a
	}
	Fn21812(m, l0, l1, 26)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	c = 0
	goto a
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if as&32 == 0 {
		goto G
	}
	goto A
v:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aC <= 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < aD {
		goto w
	}
	goto d
r:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aN <= 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < aO {
		goto s
	}
	goto c
	goto c
}
func Fn21801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, n, b, d, o, f, p, g, q, r, s, h, t, u, v, w int32
	var x, i, y, j, z, k, A, B, C, l, D, E, F, e int32
	c = l4
	n = m.G0
	b = n - 48
	m.G0 = b
	if l3 != 0 {
		goto e
	}
	d = 73
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+116)))
	if d == o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	i = Fn21784(m, l0, l1, 8990743, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	if i != 0 {
		e = i
		goto d
	}
	if l0 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if j == c {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if z&8 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	if C <= 0 {
		goto a
	}
i:
	l = 2
	D = *(*int32)(unsafe.Add(a, uint32(c<<(uint(l)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j<<(uint(l)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn21526(m, l0, 9006936, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l1)+116)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(c)
	e = 0
d:
	m.G0 = b + 48
	return e
e:
	d = 65
	goto f
g:
	if l0 == 0 {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if f == c {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if p&8 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	if s <= 0 {
		goto b
	}
k:
	h = 2
	t = *(*int32)(unsafe.Add(a, uint32(c<<(uint(h)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(f<<(uint(h)%32))+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn21526(m, l0, 9006936, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(c)
	w = Fn21817(m, l0, l1, l2, 200, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	e = w
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if q <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < r {
		goto k
	}
	goto b
c:
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if A <= 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < B {
		goto i
	}
	goto a
	goto a
}
func Fn21811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, d, e, l, f, n, g, o, p, q, r, s, t int32
	var u, v, w, x, h, y, z, A, B, C, c int32
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1030)))
	if j&1 == 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	e = Fn21784(m, l0, l1, 8569536, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if e != 0 {
		c = e
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if f == 19 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if n&8 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if g != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	if q <= 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9077552
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn21526(m, l0, 9006936, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	t = 19
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(t)
	c = 0
c:
	m.G0 = b + 32
	return c
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if u&1 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if v == 0 {
		goto d
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1)+116)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if x&32 != 0 {
		goto j
	}
	h = 73
k:
	if w == h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	z = Fn21801(m, l0, l1, l2, int32(uint32(y&8192)>>13), 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = z
	goto c
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if k == 0 {
		goto e
	}
	goto g
b:
	return 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < p {
		goto i
	}
	goto a
d:
	B = Fn21816(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
	goto c
j:
	h = 65
	goto k
}
func Fn21816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, l, e, f, n, g, o, h, p, q, r, s, t, u, v int32
	var i, w, j, x, k, y, z, A, B, C, D, E, F, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch l {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	i = Fn21784(m, l0, l1, 8960201, d+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if i != 0 {
		c = i
		goto d
	}
	if l0 == 0 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if j == 28 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if x&8 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if A <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9021270
	B = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn21526(m, l0, 9006936, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
a:
	D = 28
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(D)
	c = 0
d:
	m.G0 = b - -64
	return c
e:
	E = Fn21818(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	c = E
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	f = Fn21784(m, l0, l1, 8569593, d+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if f != 0 {
		c = f
		goto d
	}
	if l0 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if g == 25 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if o&8 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if h != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if r <= 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9102811
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn21526(m, l0, 9006936, d+-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 25
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(u)
	c = 0
	goto d
c:
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if p <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < q {
		goto j
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y <= 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < z {
		goto h
	}
	goto a
	goto a
}
func Fn21817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, h, i, d, j, k, l, e, f, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
	g = m.G0
	c = g - 32
	m.G0 = c
	if 100 <= uint32(l3-200) {
		goto e
	}
	if l0 == 0 {
		goto c
	}
	if l3 == 200 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if i&8 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	Fn21517(m, l0, 9210590, c+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	switch l4 - 20 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
		b = 0
	}
b:
	m.G0 = c + 32
	return b
e:
	Fn21514(m, l0, 8854821, 0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		b = 17
		goto b
	}
a:
	return 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j <= 0 {
		goto c
	}
	goto g
j:
	x = Fn21794(m, l0, l1, l2, 1, 15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
l:
	v = Fn21794(m, l0, l1, l2, 1, 14)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto b
k:
	t = Fn21794(m, l0, l1, l2, 1, 13)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
i:
	r = Fn21815(m, l0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	f = Fn21784(m, l0, l1, 8569593, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto b
	}
	Fn21812(m, l0, l1, 25)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
d:
	p = Fn21819(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
}
func Fn21818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, p, W, q, X, Y, Z, aa, ab, r, ac, ad, s, ae int32
	var af, f, c, t, u, v, ag, w, x, y, ah, ai, g, z, A, aj int32
	var h, i, B, ak, C, j, D, E, F, G, al, H, I, J, am, an int32
	var k, K, L, ao, l, n, N, ap, O, o, P, aq, Q, R, ar, as int32
	var at, au, av, aw, ax, e, S, ay, T, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, d int32
	U = m.G0
	b = U - 80
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if s&8192 != 0 {
		goto i
	}
	if s&65536 != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = Fn21821(m, l0, l1, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = aG
d:
	m.G0 = b + 80
	return d
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if p == 13 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if W&8 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if q != 0 {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, _consts[69]))
	if Z <= 0 {
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9105376
	aa = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn21526(m, l0, 9006936, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	r = 13
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(r)
	ac = Fn21794(m, l0, l1, l2, 1, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
	goto d
k:
	X = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if X <= 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < Y {
		goto l
	}
	goto c
a:
	return 0
i:
	ae = Fn21820(m, l0, l1, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
	goto d
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if f == 0 {
		goto m
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if at&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	aw = Fn21784(m, l0, l1, 8569409, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = aw
e:
	if e != 0 {
		d = e
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if S == 31 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ay&8 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if T != 0 {
		goto o
	}
	aB = *(*int32)(unsafe.Add(a, _consts[69]))
	if aB <= 0 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9029283
	aC = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	Fn21526(m, l0, 9006936, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
b:
	aE = 31
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aE)
	d = 0
	goto d
m:
	c = l0 + 780
	t = 28
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[71]))))
	x = w & t
	y = *(*int32)(unsafe.Add(a, uint32(v+x<<2)))
	if y == u {
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = x
	z = y
	A = u
r:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g+ah))))
	if aj == t {
		j = z
		goto f
	}
	h = 0
	i = (g + 1) & w
	B = *(*int32)(unsafe.Add(a, uint32(v+i<<2)))
	if B == h {
		j = h
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+ai))))
	C = A + 1
	if uint32(C&255) <= uint32(ak) {
		g = i
		z = B
		A = C
		goto r
	}
	j = h
f:
	D = j
s:
	if D != 0 {
		goto t
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if aq&64 != 0 {
		goto u
	}
	Q = 9021096
v:
	R = Q
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	ar = Fn21784(m, l0, l1, 8569318, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = ar
	goto e
q:
	D = 0
	goto s
t:
	E = 28
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+62)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[71]))))
	I = H & E
	J = *(*int32)(unsafe.Add(a, uint32(G+I<<2)))
	if J == F {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = I
	K = J
	L = F
y:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+am))))
	if ao == E {
		o = K
		goto g
	}
	l = 0
	n = (k + 1) & H
	N = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	if N == l {
		o = l
		goto g
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n+an))))
	O = L + 1
	if uint32(O&255) <= uint32(ap) {
		k = n
		K = N
		L = O
		goto y
	}
	o = l
g:
	P = o
z:
	R = P
	goto w
x:
	P = 0
	goto z
u:
	Q = 9020917
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	au = Fn21784(m, l0, l1, 8569422, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = au
	goto e
o:
	az = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if az <= 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < aA {
		goto p
	}
	goto b
	goto b
}
func Fn21819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, e, k, f, l, n, o, p, q, r, s int32
	var t, c int32
	g = m.G0
	b = g - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = Fn21784(m, l0, l1, 8960201, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	if d != 0 {
		c = d
		goto d
	}
	if l0 == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if e == 28 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if k&8 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	if o <= 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9021270
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn21526(m, l0, 9006936, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
a:
	r = 28
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(r)
	c = 0
d:
	m.G0 = b + 32
	return c
b:
	s = Fn21818(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		c = s
		goto d
	}
c:
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l <= 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < n {
		goto f
	}
	goto a
	goto a
}
func Fn22641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, dR, dS, dT, bW, ax, b, bX, bY, bZ, dU, dV, dW, dX, b0, dY int32
	var dZ, d0, d1, ay, d2, e, t, az, aA, aB, aC, d3, K, aD, aE, d4 int32
	var aF, b1, aG, L, N, C, b2, d5, d6, d7, d8, d9, ea, eb, b3, ec int32
	var ed, ee, ef, eg, eh, b4, ei, ej, ek, el, aH, em, u, en, b5, eo int32
	var ep, b6, c, eq, er, es, et, eu, ev, ew, ex, ey, d, n, b7, b8 int32
	var b9, ca, cb, h, ez, eA, eB, eC, O, P, Q, R, cc, S, eD, eE int32
	var o, cd, ce, s, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, eF, cw, eG, aI, ao, aJ, cx, aK, T, U, eH int32
	var V, eI, ap, eJ, aL, eK, W, X, eL, Y, eM, aq, eN, eO, eP, cy int32
	var cz, ar, as, at, au, av, l, aM, p, aN, q, aO, x, aP, y, aQ int32
	var aR, aS, aT, aU, i, aV, j, aW, aX, aY, aw, aZ, a0, a1, D, a2 int32
	var a3, a4, z, a5, E, a6, r, a7, F, a8, Z, a9, aa, ba, ab, bb int32
	var ac, bc, bd, be, bf, eQ, eR, ad, eS, eT, eU, eV, eW, f, k, v int32
	var w, g, bg, ae, eX, eY, eZ, e0, e1, A, G, H, I, J, af, e2 int32
	var cA, bh, bi, cB, cC, cD, bj, cE, cF, cG, cH, bk, ag, e3, cI, bl int32
	var bm, cJ, cK, cL, bn, cM, cN, cO, cP, bo, ah, e4, cQ, bp, bq, cR int32
	var cS, cT, br, cU, cV, cW, cX, bs, ai, e5, cY, cZ, bt, bu, c0, c1 int32
	var c2, bv, c3, c4, c5, c6, bw, aj, e6, c7, bx, by, c8, c9, da, bz int32
	var db, dc, dd, de, bA, ak, e7, bB, bC, df, dg, dh, bD, di, dj, dk int32
	var dl, bE, al, e8, bF, bG, dm, dn, do, bH, dp, dq, dr, ds, bI, am int32
	var e9, bJ, bK, dt, du, dv, bL, dw, dx, dy, dz, bM, an, fa, bN, bO int32
	var dA, dB, dC, bP, dD, dE, dF, dG, bQ, bR, fb, fc, dH, fd, dI, dJ int32
	var fe, dK, dL, dM, bS, bT, bU, bV, dN, ff, fg, dO, fh, dP, dQ, fi int32
	B = 0
	dR = m.G0
	m.G0 = dR - 32
	dS = m.G0
	if dS < B {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bW = dT - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	b = *(*int32)(unsafe.Add(a, uint32(ax)+92))
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bY < bX {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if dU != 0 {
		goto c
	}
	if bX == bY {
		goto C
	}
D:
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if dZ != 0 {
		goto B
	}
	dQ = 0
E:
	fi = m.G0
	m.G0 = fi + 32
	return dQ
A:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < d1 {
		goto F
	}
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dO = fg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dO
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(dO) < uint32(fh) {
		goto H
	}
	dP = 4
I:
	dQ = dP
	goto E
C:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if dX != 0 {
		goto J
	}
	b0 = 2
K:
	if uint32(dW+b0) < uint32(dV) {
		goto c
	}
	goto D
J:
	b0 = 0
	goto K
b:
	return 0
F:
	ay = ax + 96
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = d2
	t = B
	az = B
	aA = B
	aB = B
	aC = B
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d3 == 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(K+1) < uint32(bW) {
		goto M
	}
	if uint32(K) < uint32(bW) {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = base.I32_rem_u_s(d4, aF)
	if b1 != 0 {
		goto O
	}
	aG = aF
P:
	L = aG
	N = aF
	C = aG
e:
	if 2 <= uint32(K) {
		goto Q
	}
	if K == 1 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b4 = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eh, b4, L, b4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	aH = ek
f:
	em = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	u = 0
	en = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eo = *(*int32)(unsafe.Add(a, uint32(b5)+108))
	if uint32(eo) < uint32(en) {
		goto S
	}
	b6 = t
T:
	c = em + b6*40
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != -1 {
		d = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er != -1 {
		d = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != -1 {
		d = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if et != -1 {
		d = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eu != -1 {
		d = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ev != -1 {
		d = u
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ew != -1 {
		d = u
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ex != -1 {
		d = u
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = base.B2i32(ey == -1)
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)+76))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+18)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+32)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if d != 0 {
		goto U
	}
	O = az
	P = aA
	Q = aB
	R = aC
V:
	if C <= 0 {
		bS = O
		bT = P
		bU = Q
		bV = R
		goto d
	}
	cc = 2
	S = t << (uint(cc) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	eE = *(*int32)(unsafe.Add(a, uint32(S+eD)+44))
	o = 8
	cd = h << (uint(o) % 32)
	ce = O << (uint(o) % 32)
	s = 7
	cf = O << (uint(s) % 32)
	cg = P << (uint(o) % 32)
	ch = P << (uint(s) % 32)
	ci = Q << (uint(o) % 32)
	cj = Q << (uint(s) % 32)
	ck = R << (uint(o) % 32)
	cl = R << (uint(s) % 32)
	cm = b7 << (uint(o) % 32)
	cn = b7 << (uint(s) % 32)
	co = b8 << (uint(o) % 32)
	cp = b8 << (uint(s) % 32)
	cq = b9 << (uint(o) % 32)
	cr = b9 << (uint(s) % 32)
	cs = ca << (uint(o) % 32)
	ct = ca << (uint(s) % 32)
	cu = cb << (uint(o) % 32)
	cv = cb << (uint(s) % 32)
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = eF * C
	eG = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aI = b5
	ao = 0
	aJ = eG
W:
	cx = aI + S
	aK = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	T = aK << 7
	U = aH + ao<<2
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = T + eH
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ap = eI*C + ao
	if ap <= 0 {
		W = V
		X = V
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U-4)))
	aL = eJ + T
	if ap == 1 {
		W = aL
		X = aL
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U-8)))
	W = aL
	X = eK + T
g:
	if ap < cw-1 {
		goto X
	}
	Y = V
Y:
	if ap < cw-cc {
		goto Z
	}
	aq = Y
aa:
	eN = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if uint32(eN) < uint32(aK) {
		goto ab
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = eP - 1
	cz = 0
	ar = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	at = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	au = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	av = int32(*(*int16)(unsafe.Add(a, uint32(X))))
	aM = cz
	aN = as
	aO = au
	aP = at
	aQ = ar
	aS = at
	aU = ar
	aV = as
	aW = au
	aY = av
	aZ = aK
	a1 = as
	a2 = at
	a4 = au
	a5 = av
	a6 = ar
	a7 = at
	a8 = av
	a9 = ar
	ba = as
	bb = au
	bc = av
	be = cz
	l = aM
	p = aN
	q = aO
	x = aP
	y = aQ
	aR = aS
	aT = aU
	i = aV
	j = aW
	aX = aY
	aw = aZ
	a0 = a1
	D = a2
	a3 = a4
	z = a5
	E = a6
	r = a7
	F = a8
	Z = a9
	aa = ba
	ab = bb
	ac = bc
	bd = be
ac:
	bf = l + V
	base.MemoryCopy(m, b, bf, int32(128))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+S)+24))
	if eR != aw {
		goto ad
	}
	if uint32(cy) <= uint32(aw) {
		f = a3
		k = aR
		v = aT
		w = aX
		g = a0
		goto h
	}
	ad = 128
	eS = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ad))))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(bf+ad))))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ad))))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ad))))
	eW = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ad))))
	f = eU
	k = eT
	v = eS
	w = eV
	g = eW
h:
	bg = aw + 1
	if uint32(bg) < uint32(cy) {
		goto ae
	}
	A = k
	G = v
	H = w
	I = g
	J = f
af:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto i
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e2 != 0 {
		goto i
	}
	if d != 0 {
		goto ag
	}
	cA = (A-D)*7 + (r-k)*50
ah:
	bh = cA * h
	if 0 <= bh {
		goto ai
	}
	bj = base.I32_div_u_s(cv-bh, cu)
	cE = -1
	cF = int32(int64(cE<<(uint(af)%32)) ^ int64(cE))
	if bj < cF {
		goto aj
	}
	cG = cF
ak:
	if 0 < af {
		goto al
	}
	cH = bj
am:
	bk = 0 - cH
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto k
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e3 != 0 {
		goto k
	}
	if d != 0 {
		goto an
	}
	cI = (y-z)*7 + (q-p)*50
ao:
	bl = cI * h
	if 0 <= bl {
		goto ap
	}
	bn = base.I32_div_u_s(ct-bl, cs)
	cM = -1
	cN = int32(int64(cM<<(uint(ag)%32)) ^ int64(cM))
	if bn < cN {
		goto aq
	}
	cO = cN
ar:
	if 0 < ag {
		goto as
	}
	cP = bn
at:
	bo = 0 - cP
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto m
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if e4 != 0 {
		goto m
	}
	if d != 0 {
		goto au
	}
	cQ = x*-24 + (p+q)*13 - (y + z)
av:
	bp = cQ * h
	if 0 <= bp {
		goto aw
	}
	br = base.I32_div_u_s(cr-bp, cq)
	cU = -1
	cV = int32(int64(cU<<(uint(ah)%32)) ^ int64(cU))
	if br < cV {
		goto ax
	}
	cW = cV
ay:
	if 0 < ah {
		goto az
	}
	cX = br
aA:
	bs = 0 - cX
n:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bs)
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == 0 {
		goto o
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if e5 != 0 {
		goto o
	}
	cY = j - (f + i) + g
	if d != 0 {
		goto aB
	}
	cZ = aa - (ab + F) + E + w - v + cY*10 + J - I
aC:
	bt = cZ * h
	if 0 <= bt {
		goto aD
	}
	bv = base.I32_div_u_s(cp-bt, co)
	c3 = -1
	c4 = int32(int64(c3<<(uint(ai)%32)) ^ int64(c3))
	if bv < c4 {
		goto aE
	}
	c5 = c4
aF:
	if 0 < ai {
		goto aG
	}
	c6 = bv
aH:
	bw = 0 - c6
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bw)
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == 0 {
		goto q
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e6 != 0 {
		goto q
	}
	if d != 0 {
		goto aI
	}
	c7 = x*-24 + (k+r)*13 - (A + D)
aJ:
	bx = c7 * h
	if 0 <= bx {
		goto aK
	}
	bz = base.I32_div_u_s(cn-bx, cm)
	db = -1
	dc = int32(int64(db<<(uint(aj)%32)) ^ int64(db))
	if bz < dc {
		goto aL
	}
	dd = dc
aM:
	if 0 < aj {
		goto aN
	}
	de = bz
aO:
	bA = 0 - de
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bA)
q:
	if d != 0 {
		goto aP
	}
aQ:
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, b, aJ, bd)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	fe = *(*int32)(unsafe.Add(a, uint32(dJ+S)+64))
	if uint32(bg) <= uint32(fe) {
		aM = l + 128
		aN = g
		aO = f
		aP = k
		aQ = v
		aS = A
		aU = G
		aV = p
		aW = q
		aY = H
		aZ = bg
		a1 = I
		a2 = r
		a4 = J
		a5 = w
		a6 = y
		a7 = x
		a8 = z
		a9 = E
		ba = i
		bb = j
		bc = F
		be = dI + bd
		l = aM
		p = aN
		q = aO
		x = aP
		y = aQ
		aR = aS
		aT = aU
		i = aV
		j = aW
		aX = aY
		aw = aZ
		a0 = a1
		D = a2
		a3 = a4
		z = a5
		E = a6
		r = a7
		F = a8
		Z = a9
		aa = ba
		ab = bb
		ac = bc
		bd = be
		goto ac
	}
	dK = dI
	dL = dJ
aR:
	dM = ao + 1
	if dM != C {
		aI = dL
		ao = dM
		aJ = aJ + dK<<2
		goto W
	}
	bS = O
	bT = P
	bU = Q
	bV = R
d:
	dN = t + 1
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dN < ff {
		e = e + 84
		t = dN
		az = bS
		aA = bT
		aB = bU
		aC = bV
		goto L
	}
	goto G
M:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aD * 3
	N = aD
	C = aD
	goto e
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aE << 1
	N = aE
	C = aE
	goto e
O:
	aG = b1
	goto P
Q:
	b2 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(ay+t<<(uint(b2)%32))))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+32))
	d8 = m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d5, N*(K-b2), N<<1+L, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = d8 + ea<<3
	goto f
R:
	eb = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b3 = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+32))
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eb, b3, L+N, b3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = ee + eg<<2
	goto f
S:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b6 = ep + t
	goto T
U:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+20)))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+48)))
	O = eC
	P = ez
	Q = eA
	R = eB
	goto V
X:
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Y = eL + T
	goto Y
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aq = eM + T
	goto aa
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dK = eO
	dL = aI
	goto aR
ad:
	f = a3
	k = aR
	v = aT
	w = aX
	g = a0
	goto h
ae:
	ae = 256
	eX = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ae))))
	eY = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ae))))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ae))))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ae))))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(bf+ae))))
	A = e1
	G = eX
	H = e0
	I = eY
	J = eZ
	goto af
ag:
	cA = w - (ac + F + Z + E) + v + (r-k)*38 + (j+i-(g+f))*13 + H + G + (J-(D+ab+aa)+A+I)*3
	goto ah
ai:
	bi = base.I32_div_u_s(bh+cv, cu)
	if af <= 0 {
		bk = bi
		goto j
	}
	cB = -1
	cC = int32(int64(cB<<(uint(af)%32)) ^ int64(cB))
	if bi < cC {
		goto aS
	}
	cD = cC
aT:
	bk = cD
	goto j
aS:
	cD = bi
	goto aT
aj:
	cG = bj
	goto ak
al:
	cH = cG
	goto am
an:
	cI = aa - (ab + ac) + Z + (q-p)*38 + (f+j-(g+i))*13 + (y+E-(z+F+w)+v)*3 - (H + J) + I + G
	goto ao
ap:
	bm = base.I32_div_u_s(bl+ct, cs)
	if ag <= 0 {
		bo = bm
		goto l
	}
	cJ = -1
	cK = int32(int64(cJ<<(uint(ag)%32)) ^ int64(cJ))
	if bm < cK {
		goto aU
	}
	cL = cK
aV:
	bo = cL
	goto l
aU:
	cL = bm
	goto aV
aq:
	cO = bn
	goto ar
as:
	cP = cO
	goto at
au:
	cQ = x*-14 + z + (p+q)*7 + y + (k+r)*-5 + (j+i+f+g)<<1
	goto av
aw:
	bq = base.I32_div_u_s(bp+cr, cq)
	if ah <= 0 {
		bs = bq
		goto n
	}
	cR = -1
	cS = int32(int64(cR<<(uint(ah)%32)) ^ int64(cR))
	if bq < cS {
		goto aW
	}
	cT = cS
aX:
	bs = cT
	goto n
aW:
	cT = bq
	goto aX
ax:
	cW = br
	goto ay
az:
	cX = cW
	goto aA
aB:
	cZ = Z - ac + cY*9 + H - G
	goto aC
aD:
	bu = base.I32_div_u_s(bt+cp, co)
	if ai <= 0 {
		bw = bu
		goto p
	}
	c0 = -1
	c1 = int32(int64(c0<<(uint(ai)%32)) ^ int64(c0))
	if bu < c1 {
		goto aY
	}
	c2 = c1
aZ:
	bw = c2
	goto p
aY:
	c2 = bu
	goto aZ
aE:
	c5 = bv
	goto aF
aG:
	c6 = c5
	goto aH
aI:
	c7 = x*-14 + D + (p+q)*-5 + (k+r)*7 + (j+i+f+g)<<1 + A
	goto aJ
aK:
	by = base.I32_div_u_s(bx+cn, cm)
	if aj <= 0 {
		bA = by
		goto r
	}
	c8 = -1
	c9 = int32(int64(c8<<(uint(aj)%32)) ^ int64(c8))
	if by < c9 {
		goto a0
	}
	da = c9
a1:
	bA = da
	goto r
a0:
	da = by
	goto a1
aL:
	dd = bz
	goto aM
aN:
	de = dd
	goto aO
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak == 0 {
		goto s
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if e7 != 0 {
		goto s
	}
	bB = (j + i - (g + f) + (r-k)<<1) * h
	if 0 <= bB {
		goto a2
	}
	bD = base.I32_div_u_s(cl-bB, ck)
	di = -1
	dj = int32(int64(di<<(uint(ak)%32)) ^ int64(di))
	if bD < dj {
		goto a3
	}
	dk = dj
a4:
	if 0 < ak {
		goto a5
	}
	dl = bD
a6:
	bE = 0 - dl
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bE)
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 0 {
		goto u
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if e8 != 0 {
		goto u
	}
	bF = (j - i + (p-q)*3 + f - g) * h
	if 0 <= bF {
		goto a7
	}
	bH = base.I32_div_u_s(cj-bF, ci)
	dp = -1
	dq = int32(int64(dp<<(uint(al)%32)) ^ int64(dp))
	if bH < dq {
		goto a8
	}
	dr = dq
a9:
	if 0 < al {
		goto ba
	}
	ds = bH
bb:
	bI = 0 - ds
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bI)
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am == 0 {
		goto w
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if e9 != 0 {
		goto w
	}
	bJ = (j + i - (g + f) + (k-r)*3) * h
	if 0 <= bJ {
		goto bc
	}
	bL = base.I32_div_u_s(ch-bJ, cg)
	dw = -1
	dx = int32(int64(dw<<(uint(am)%32)) ^ int64(dw))
	if bL < dx {
		goto bd
	}
	dy = dx
be:
	if 0 < am {
		goto bf
	}
	dz = bL
bg:
	bM = 0 - dz
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bM)
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if an == 0 {
		goto y
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if fa != 0 {
		goto y
	}
	bN = (j - i + (q-p)<<1 + f - g) * h
	if 0 <= bN {
		goto bh
	}
	bP = base.I32_div_u_s(cf-bN, ce)
	dD = -1
	dE = int32(int64(dD<<(uint(an)%32)) ^ int64(dD))
	if bP < dE {
		goto bi
	}
	dF = dE
bj:
	if 0 < an {
		goto bk
	}
	dG = bP
bl:
	bQ = 0 - dG
z:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bQ)
y:
	bR = x*152 + (q+r+p+k)*42 - ((D+(y+z)+A)<<3 + (Z+ac+H+G)<<1) + (j+i+f+g-(aa+ab+E+(w+F)+v+J+I))*6
	if 0 <= bR*h {
		goto bm
	}
	fc = base.I32_div_u_s((128-bR)*h, cd)
	dH = 0 - fc
bn:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dH)
	goto aQ
a2:
	bC = base.I32_div_u_s(bB+cl, ck)
	if ak <= 0 {
		bE = bC
		goto t
	}
	df = -1
	dg = int32(int64(df<<(uint(ak)%32)) ^ int64(df))
	if bC < dg {
		goto bo
	}
	dh = dg
bp:
	bE = dh
	goto t
bo:
	dh = bC
	goto bp
a3:
	dk = bD
	goto a4
a5:
	dl = dk
	goto a6
a7:
	bG = base.I32_div_u_s(bF+cj, ci)
	if al <= 0 {
		bI = bG
		goto v
	}
	dm = -1
	dn = int32(int64(dm<<(uint(al)%32)) ^ int64(dm))
	if bG < dn {
		goto bq
	}
	do = dn
br:
	bI = do
	goto v
bq:
	do = bG
	goto br
a8:
	dr = bH
	goto a9
ba:
	ds = dr
	goto bb
bc:
	bK = base.I32_div_u_s(bJ+ch, cg)
	if am <= 0 {
		bM = bK
		goto x
	}
	dt = -1
	du = int32(int64(dt<<(uint(am)%32)) ^ int64(dt))
	if bK < du {
		goto bs
	}
	dv = du
bt:
	bM = dv
	goto x
bs:
	dv = bK
	goto bt
bd:
	dy = bL
	goto be
bf:
	dz = dy
	goto bg
bh:
	bO = base.I32_div_u_s(bN+cf, ce)
	if an <= 0 {
		bQ = bO
		goto z
	}
	dA = -1
	dB = int32(int64(dA<<(uint(an)%32)) ^ int64(dA))
	if bO < dB {
		goto bu
	}
	dC = dB
bv:
	bQ = dC
	goto z
bu:
	dC = bO
	goto bv
bi:
	dF = bP
	goto bj
bk:
	dG = dF
	goto bl
bm:
	fb = base.I32_div_u_s((bR+128)*h, cd)
	dH = fb
	goto bn
H:
	dP = 3
	goto I
}
func Fn22645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, dR, dS, dT, bW, ax, b, bX, bY, bZ, dU, dV, dW, dX, b0, dY int32
	var dZ, d0, d1, ay, d2, e, t, az, aA, aB, aC, d3, K, aD, aE, d4 int32
	var aF, b1, aG, L, N, C, b2, d5, d6, d7, d8, d9, ea, eb, b3, ec int32
	var ed, ee, ef, eg, eh, b4, ei, ej, ek, el, aH, em, u, en, b5, eo int32
	var ep, b6, c, eq, er, es, et, eu, ev, ew, ex, ey, d, n, b7, b8 int32
	var b9, ca, cb, h, ez, eA, eB, eC, O, P, Q, R, cc, S, eD, eE int32
	var o, cd, ce, s, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, cv, eF, cw, eG, aI, ao, aJ, cx, aK, T, U, eH int32
	var V, eI, ap, eJ, aL, eK, W, X, eL, Y, eM, aq, eN, eO, eP, cy int32
	var cz, ar, as, at, au, av, l, aM, p, aN, q, aO, x, aP, y, aQ int32
	var aR, aS, aT, aU, i, aV, j, aW, aX, aY, aw, aZ, a0, a1, D, a2 int32
	var a3, a4, z, a5, E, a6, r, a7, F, a8, Z, a9, aa, ba, ab, bb int32
	var ac, bc, bd, be, bf, eQ, eR, ad, eS, eT, eU, eV, eW, f, k, v int32
	var w, g, bg, ae, eX, eY, eZ, e0, e1, A, G, H, I, J, af, e2 int32
	var cA, bh, bi, cB, cC, cD, bj, cE, cF, cG, cH, bk, ag, e3, cI, bl int32
	var bm, cJ, cK, cL, bn, cM, cN, cO, cP, bo, ah, e4, cQ, bp, bq, cR int32
	var cS, cT, br, cU, cV, cW, cX, bs, ai, e5, cY, cZ, bt, bu, c0, c1 int32
	var c2, bv, c3, c4, c5, c6, bw, aj, e6, c7, bx, by, c8, c9, da, bz int32
	var db, dc, dd, de, bA, ak, e7, bB, bC, df, dg, dh, bD, di, dj, dk int32
	var dl, bE, al, e8, bF, bG, dm, dn, do, bH, dp, dq, dr, ds, bI, am int32
	var e9, bJ, bK, dt, du, dv, bL, dw, dx, dy, dz, bM, an, fa, bN, bO int32
	var dA, dB, dC, bP, dD, dE, dF, dG, bQ, bR, fb, fc, dH, fd, dI, dJ int32
	var fe, dK, dL, dM, bS, bT, bU, bV, dN, ff, fg, dO, fh, dP, dQ, fi int32
	B = 0
	dR = m.G0
	m.G0 = dR - 32
	dS = m.G0
	if dS < B {
		goto A
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	bW = dT - 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	b = *(*int32)(unsafe.Add(a, uint32(ax)+92))
B:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if bY < bX {
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	dU = *(*int32)(unsafe.Add(a, uint32(bZ)+20))
	if dU != 0 {
		goto c
	}
	if bX == bY {
		goto C
	}
D:
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	dZ = m.T0[dY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto b
	}
	if dZ != 0 {
		goto B
	}
	dQ = 0
E:
	fi = m.G0
	m.G0 = fi + 32
	return dQ
A:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < d1 {
		goto F
	}
G:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dO = fg + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = dO
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if uint32(dO) < uint32(fh) {
		goto H
	}
	dP = 4
I:
	dQ = dP
	goto E
C:
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if dX != 0 {
		goto J
	}
	b0 = 2
K:
	if uint32(dW+b0) < uint32(dV) {
		goto c
	}
	goto D
J:
	b0 = 0
	goto K
b:
	return 0
F:
	ay = ax + 96
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	e = d2
	t = B
	az = B
	aA = B
	aB = B
	aC = B
L:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d3 == 0 {
		bS = az
		bT = aA
		bU = aB
		bV = aC
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if uint32(K+1) < uint32(bW) {
		goto M
	}
	if uint32(K) < uint32(bW) {
		goto N
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b1 = base.I32_rem_u_s(d4, aF)
	if b1 != 0 {
		goto O
	}
	aG = aF
P:
	L = aG
	N = aF
	C = aG
e:
	if 2 <= uint32(K) {
		goto Q
	}
	if K == 1 {
		goto R
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b4 = 0
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+32))
	ek = m.T0[ej].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eh, b4, L, b4)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto b
	}
	aH = ek
f:
	em = *(*int32)(unsafe.Add(a, uint32(ax)+136))
	u = 0
	en = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eo = *(*int32)(unsafe.Add(a, uint32(b5)+108))
	if uint32(eo) < uint32(en) {
		goto S
	}
	b6 = t
T:
	c = em + b6*40
	eq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eq != -1 {
		d = u
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if er != -1 {
		d = u
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if es != -1 {
		d = u
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if et != -1 {
		d = u
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eu != -1 {
		d = u
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ev != -1 {
		d = u
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ew != -1 {
		d = u
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ex != -1 {
		d = u
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d = base.B2i32(ey == -1)
a:
	n = *(*int32)(unsafe.Add(a, uint32(e)+76))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+18)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(n)+32)))
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if d != 0 {
		goto U
	}
	O = az
	P = aA
	Q = aB
	R = aC
V:
	if C <= 0 {
		bS = O
		bT = P
		bU = Q
		bV = R
		goto d
	}
	cc = 2
	S = t << (uint(cc) % 32)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	eE = *(*int32)(unsafe.Add(a, uint32(S+eD)+4))
	o = 8
	cd = h << (uint(o) % 32)
	ce = O << (uint(o) % 32)
	s = 7
	cf = O << (uint(s) % 32)
	cg = P << (uint(o) % 32)
	ch = P << (uint(s) % 32)
	ci = Q << (uint(o) % 32)
	cj = Q << (uint(s) % 32)
	ck = R << (uint(o) % 32)
	cl = R << (uint(s) % 32)
	cm = b7 << (uint(o) % 32)
	cn = b7 << (uint(s) % 32)
	co = b8 << (uint(o) % 32)
	cp = b8 << (uint(s) % 32)
	cq = b9 << (uint(o) % 32)
	cr = b9 << (uint(s) % 32)
	cs = ca << (uint(o) % 32)
	ct = ca << (uint(s) % 32)
	cu = cb << (uint(o) % 32)
	cv = cb << (uint(s) % 32)
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cw = eF * C
	eG = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	aI = b5
	ao = 0
	aJ = eG
W:
	cx = aI + S
	aK = *(*int32)(unsafe.Add(a, uint32(cx)+24))
	T = aK << 7
	U = aH + ao<<2
	eH = *(*int32)(unsafe.Add(a, uint32(U)))
	V = T + eH
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	ap = eI*C + ao
	if ap <= 0 {
		W = V
		X = V
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U-4)))
	aL = eJ + T
	if ap == 1 {
		W = aL
		X = aL
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(U-8)))
	W = aL
	X = eK + T
g:
	if ap < cw-1 {
		goto X
	}
	Y = V
Y:
	if ap < cw-cc {
		goto Z
	}
	aq = Y
aa:
	eN = *(*int32)(unsafe.Add(a, uint32(cx)+64))
	if uint32(eN) < uint32(aK) {
		goto ab
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = eP - 1
	cz = 0
	ar = int32(*(*int16)(unsafe.Add(a, uint32(aq))))
	as = int32(*(*int16)(unsafe.Add(a, uint32(Y))))
	at = int32(*(*int16)(unsafe.Add(a, uint32(V))))
	au = int32(*(*int16)(unsafe.Add(a, uint32(W))))
	av = int32(*(*int16)(unsafe.Add(a, uint32(X))))
	aM = cz
	aN = as
	aO = au
	aP = at
	aQ = ar
	aS = at
	aU = ar
	aV = as
	aW = au
	aY = av
	aZ = aK
	a1 = as
	a2 = at
	a4 = au
	a5 = av
	a6 = ar
	a7 = at
	a8 = av
	a9 = ar
	ba = as
	bb = au
	bc = av
	be = cz
	l = aM
	p = aN
	q = aO
	x = aP
	y = aQ
	aR = aS
	aT = aU
	i = aV
	j = aW
	aX = aY
	aw = aZ
	a0 = a1
	D = a2
	a3 = a4
	z = a5
	E = a6
	r = a7
	F = a8
	Z = a9
	aa = ba
	ab = bb
	ac = bc
	bd = be
ac:
	bf = l + V
	base.MemoryCopy(m, b, bf, int32(128))
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+S)+24))
	if eR != aw {
		goto ad
	}
	if uint32(cy) <= uint32(aw) {
		f = a3
		k = aR
		v = aT
		w = aX
		g = a0
		goto h
	}
	ad = 128
	eS = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ad))))
	eT = int32(*(*int16)(unsafe.Add(a, uint32(bf+ad))))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ad))))
	eV = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ad))))
	eW = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ad))))
	f = eU
	k = eT
	v = eS
	w = eV
	g = eW
h:
	bg = aw + 1
	if uint32(bg) < uint32(cy) {
		goto ae
	}
	A = k
	G = v
	H = w
	I = g
	J = f
af:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af == 0 {
		goto i
	}
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if e2 != 0 {
		goto i
	}
	if d != 0 {
		goto ag
	}
	cA = (A-D)*7 + (r-k)*50
ah:
	bh = cA * h
	if 0 <= bh {
		goto ai
	}
	bj = base.I32_div_u_s(cv-bh, cu)
	cE = -1
	cF = int32(int64(cE<<(uint(af)%32)) ^ int64(cE))
	if bj < cF {
		goto aj
	}
	cG = cF
ak:
	if 0 < af {
		goto al
	}
	cH = bj
am:
	bk = 0 - cH
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bk)
i:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ag == 0 {
		goto k
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e3 != 0 {
		goto k
	}
	if d != 0 {
		goto an
	}
	cI = (y-z)*7 + (q-p)*50
ao:
	bl = cI * h
	if 0 <= bl {
		goto ap
	}
	bn = base.I32_div_u_s(ct-bl, cs)
	cM = -1
	cN = int32(int64(cM<<(uint(ag)%32)) ^ int64(cM))
	if bn < cN {
		goto aq
	}
	cO = cN
ar:
	if 0 < ag {
		goto as
	}
	cP = bn
at:
	bo = 0 - cP
l:
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bo)
k:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah == 0 {
		goto m
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if e4 != 0 {
		goto m
	}
	if d != 0 {
		goto au
	}
	cQ = x*-24 + (p+q)*13 - (y + z)
av:
	bp = cQ * h
	if 0 <= bp {
		goto aw
	}
	br = base.I32_div_u_s(cr-bp, cq)
	cU = -1
	cV = int32(int64(cU<<(uint(ah)%32)) ^ int64(cU))
	if br < cV {
		goto ax
	}
	cW = cV
ay:
	if 0 < ah {
		goto az
	}
	cX = br
aA:
	bs = 0 - cX
n:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(bs)
m:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai == 0 {
		goto o
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+18)))
	if e5 != 0 {
		goto o
	}
	cY = j - (f + i) + g
	if d != 0 {
		goto aB
	}
	cZ = aa - (ab + F) + E + w - v + cY*10 + J - I
aC:
	bt = cZ * h
	if 0 <= bt {
		goto aD
	}
	bv = base.I32_div_u_s(cp-bt, co)
	c3 = -1
	c4 = int32(int64(c3<<(uint(ai)%32)) ^ int64(c3))
	if bv < c4 {
		goto aE
	}
	c5 = c4
aF:
	if 0 < ai {
		goto aG
	}
	c6 = bv
aH:
	bw = 0 - c6
p:
	*(*uint16)(unsafe.Add(a, uint32(b)+18)) = uint16(bw)
o:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == 0 {
		goto q
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if e6 != 0 {
		goto q
	}
	if d != 0 {
		goto aI
	}
	c7 = x*-24 + (k+r)*13 - (A + D)
aJ:
	bx = c7 * h
	if 0 <= bx {
		goto aK
	}
	bz = base.I32_div_u_s(cn-bx, cm)
	db = -1
	dc = int32(int64(db<<(uint(aj)%32)) ^ int64(db))
	if bz < dc {
		goto aL
	}
	dd = dc
aM:
	if 0 < aj {
		goto aN
	}
	de = bz
aO:
	bA = 0 - de
r:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(bA)
q:
	if d != 0 {
		goto aP
	}
aQ:
	m.T0[eE].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, e, b, aJ, bd)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	fe = *(*int32)(unsafe.Add(a, uint32(dJ+S)+64))
	if uint32(bg) <= uint32(fe) {
		aM = l + 128
		aN = g
		aO = f
		aP = k
		aQ = v
		aS = A
		aU = G
		aV = p
		aW = q
		aY = H
		aZ = bg
		a1 = I
		a2 = r
		a4 = J
		a5 = w
		a6 = y
		a7 = x
		a8 = z
		a9 = E
		ba = i
		bb = j
		bc = F
		be = dI + bd
		l = aM
		p = aN
		q = aO
		x = aP
		y = aQ
		aR = aS
		aT = aU
		i = aV
		j = aW
		aX = aY
		aw = aZ
		a0 = a1
		D = a2
		a3 = a4
		z = a5
		E = a6
		r = a7
		F = a8
		Z = a9
		aa = ba
		ab = bb
		ac = bc
		bd = be
		goto ac
	}
	dK = dI
	dL = dJ
aR:
	dM = ao + 1
	if dM != C {
		aI = dL
		ao = dM
		aJ = aJ + dK<<2
		goto W
	}
	bS = O
	bT = P
	bU = Q
	bV = R
d:
	dN = t + 1
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if dN < ff {
		e = e + 84
		t = dN
		az = bS
		aA = bT
		aB = bU
		aC = bV
		goto L
	}
	goto G
M:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aD * 3
	N = aD
	C = aD
	goto e
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aE << 1
	N = aE
	C = aE
	goto e
O:
	aG = b1
	goto P
Q:
	b2 = 2
	d5 = *(*int32)(unsafe.Add(a, uint32(ay+t<<(uint(b2)%32))))
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+32))
	d8 = m.T0[d7].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, d5, N*(K-b2), N<<1+L, 0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = d8 + ea<<3
	goto f
R:
	eb = *(*int32)(unsafe.Add(a, uint32(ay+t<<2)))
	b3 = 0
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+32))
	ee = m.T0[ed].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, eb, b3, L+N, b3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = ee + eg<<2
	goto f
S:
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b6 = ep + t
	goto T
U:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(n)+34)))
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(n)+20)))
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(n)+48)))
	O = eC
	P = ez
	Q = eA
	R = eB
	goto V
X:
	eL = *(*int32)(unsafe.Add(a, uint32(U)+4))
	Y = eL + T
	goto Y
Z:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aq = eM + T
	goto aa
ab:
	eO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dK = eO
	dL = aI
	goto aR
ad:
	f = a3
	k = aR
	v = aT
	w = aX
	g = a0
	goto h
ae:
	ae = 256
	eX = int32(*(*int16)(unsafe.Add(a, uint32(l+aq+ae))))
	eY = int32(*(*int16)(unsafe.Add(a, uint32(l+Y+ae))))
	eZ = int32(*(*int16)(unsafe.Add(a, uint32(l+W+ae))))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(l+X+ae))))
	e1 = int32(*(*int16)(unsafe.Add(a, uint32(bf+ae))))
	A = e1
	G = eX
	H = e0
	I = eY
	J = eZ
	goto af
ag:
	cA = w - (ac + F + Z + E) + v + (r-k)*38 + (j+i-(g+f))*13 + H + G + (J-(D+ab+aa)+A+I)*3
	goto ah
ai:
	bi = base.I32_div_u_s(bh+cv, cu)
	if af <= 0 {
		bk = bi
		goto j
	}
	cB = -1
	cC = int32(int64(cB<<(uint(af)%32)) ^ int64(cB))
	if bi < cC {
		goto aS
	}
	cD = cC
aT:
	bk = cD
	goto j
aS:
	cD = bi
	goto aT
aj:
	cG = bj
	goto ak
al:
	cH = cG
	goto am
an:
	cI = aa - (ab + ac) + Z + (q-p)*38 + (f+j-(g+i))*13 + (y+E-(z+F+w)+v)*3 - (H + J) + I + G
	goto ao
ap:
	bm = base.I32_div_u_s(bl+ct, cs)
	if ag <= 0 {
		bo = bm
		goto l
	}
	cJ = -1
	cK = int32(int64(cJ<<(uint(ag)%32)) ^ int64(cJ))
	if bm < cK {
		goto aU
	}
	cL = cK
aV:
	bo = cL
	goto l
aU:
	cL = bm
	goto aV
aq:
	cO = bn
	goto ar
as:
	cP = cO
	goto at
au:
	cQ = x*-14 + z + (p+q)*7 + y + (k+r)*-5 + (j+i+f+g)<<1
	goto av
aw:
	bq = base.I32_div_u_s(bp+cr, cq)
	if ah <= 0 {
		bs = bq
		goto n
	}
	cR = -1
	cS = int32(int64(cR<<(uint(ah)%32)) ^ int64(cR))
	if bq < cS {
		goto aW
	}
	cT = cS
aX:
	bs = cT
	goto n
aW:
	cT = bq
	goto aX
ax:
	cW = br
	goto ay
az:
	cX = cW
	goto aA
aB:
	cZ = Z - ac + cY*9 + H - G
	goto aC
aD:
	bu = base.I32_div_u_s(bt+cp, co)
	if ai <= 0 {
		bw = bu
		goto p
	}
	c0 = -1
	c1 = int32(int64(c0<<(uint(ai)%32)) ^ int64(c0))
	if bu < c1 {
		goto aY
	}
	c2 = c1
aZ:
	bw = c2
	goto p
aY:
	c2 = bu
	goto aZ
aE:
	c5 = bv
	goto aF
aG:
	c6 = c5
	goto aH
aI:
	c7 = x*-14 + D + (p+q)*-5 + (k+r)*7 + (j+i+f+g)<<1 + A
	goto aJ
aK:
	by = base.I32_div_u_s(bx+cn, cm)
	if aj <= 0 {
		bA = by
		goto r
	}
	c8 = -1
	c9 = int32(int64(c8<<(uint(aj)%32)) ^ int64(c8))
	if by < c9 {
		goto a0
	}
	da = c9
a1:
	bA = da
	goto r
a0:
	da = by
	goto a1
aL:
	dd = bz
	goto aM
aN:
	de = dd
	goto aO
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ak == 0 {
		goto s
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if e7 != 0 {
		goto s
	}
	bB = (j + i - (g + f) + (r-k)<<1) * h
	if 0 <= bB {
		goto a2
	}
	bD = base.I32_div_u_s(cl-bB, ck)
	di = -1
	dj = int32(int64(di<<(uint(ak)%32)) ^ int64(di))
	if bD < dj {
		goto a3
	}
	dk = dj
a4:
	if 0 < ak {
		goto a5
	}
	dl = bD
a6:
	bE = 0 - dl
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(bE)
s:
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if al == 0 {
		goto u
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if e8 != 0 {
		goto u
	}
	bF = (j - i + (p-q)*3 + f - g) * h
	if 0 <= bF {
		goto a7
	}
	bH = base.I32_div_u_s(cj-bF, ci)
	dp = -1
	dq = int32(int64(dp<<(uint(al)%32)) ^ int64(dp))
	if bH < dq {
		goto a8
	}
	dr = dq
a9:
	if 0 < al {
		goto ba
	}
	ds = bH
bb:
	bI = 0 - ds
v:
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(bI)
u:
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if am == 0 {
		goto w
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	if e9 != 0 {
		goto w
	}
	bJ = (j + i - (g + f) + (k-r)*3) * h
	if 0 <= bJ {
		goto bc
	}
	bL = base.I32_div_u_s(ch-bJ, cg)
	dw = -1
	dx = int32(int64(dw<<(uint(am)%32)) ^ int64(dw))
	if bL < dx {
		goto bd
	}
	dy = dx
be:
	if 0 < am {
		goto bf
	}
	dz = bL
bg:
	bM = 0 - dz
x:
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(bM)
w:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if an == 0 {
		goto y
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(b)+48)))
	if fa != 0 {
		goto y
	}
	bN = (j - i + (q-p)<<1 + f - g) * h
	if 0 <= bN {
		goto bh
	}
	bP = base.I32_div_u_s(cf-bN, ce)
	dD = -1
	dE = int32(int64(dD<<(uint(an)%32)) ^ int64(dD))
	if bP < dE {
		goto bi
	}
	dF = dE
bj:
	if 0 < an {
		goto bk
	}
	dG = bP
bl:
	bQ = 0 - dG
z:
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(bQ)
y:
	bR = x*152 + (q+r+p+k)*42 - ((D+(y+z)+A)<<3 + (Z+ac+H+G)<<1) + (j+i+f+g-(aa+ab+E+(w+F)+v+J+I))*6
	if 0 <= bR*h {
		goto bm
	}
	fc = base.I32_div_u_s((128-bR)*h, cd)
	dH = 0 - fc
bn:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dH)
	goto aQ
a2:
	bC = base.I32_div_u_s(bB+cl, ck)
	if ak <= 0 {
		bE = bC
		goto t
	}
	df = -1
	dg = int32(int64(df<<(uint(ak)%32)) ^ int64(df))
	if bC < dg {
		goto bo
	}
	dh = dg
bp:
	bE = dh
	goto t
bo:
	dh = bC
	goto bp
a3:
	dk = bD
	goto a4
a5:
	dl = dk
	goto a6
a7:
	bG = base.I32_div_u_s(bF+cj, ci)
	if al <= 0 {
		bI = bG
		goto v
	}
	dm = -1
	dn = int32(int64(dm<<(uint(al)%32)) ^ int64(dm))
	if bG < dn {
		goto bq
	}
	do = dn
br:
	bI = do
	goto v
bq:
	do = bG
	goto br
a8:
	dr = bH
	goto a9
ba:
	ds = dr
	goto bb
bc:
	bK = base.I32_div_u_s(bJ+ch, cg)
	if am <= 0 {
		bM = bK
		goto x
	}
	dt = -1
	du = int32(int64(dt<<(uint(am)%32)) ^ int64(dt))
	if bK < du {
		goto bs
	}
	dv = du
bt:
	bM = dv
	goto x
bs:
	dv = bK
	goto bt
bd:
	dy = bL
	goto be
bf:
	dz = dy
	goto bg
bh:
	bO = base.I32_div_u_s(bN+cf, ce)
	if an <= 0 {
		bQ = bO
		goto z
	}
	dA = -1
	dB = int32(int64(dA<<(uint(an)%32)) ^ int64(dA))
	if bO < dB {
		goto bu
	}
	dC = dB
bv:
	bQ = dC
	goto z
bu:
	dC = bO
	goto bv
bi:
	dF = bP
	goto bj
bk:
	dG = dF
	goto bl
bm:
	fb = base.I32_div_u_s((bR+128)*h, cd)
	dH = fb
	goto bn
H:
	dP = 3
	goto I
}
func Fn24680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ep, r, eq, er, es, et, Q, b1, eu, b2, R, b3, a5, ev, ew, av int32
	var ex, b4, a6, ey, ez, S, aw, b5, a7, b6, eA, b7, eB, eC, b8, b9 int32
	var i, b, d, e, ca, cb, eD, eE, eF, eG, eH, T, cc, eI, cd, U int32
	var ce, a8, eJ, eK, ax, eL, cf, a9, eM, eN, V, ay, cg, ba, ch, eO int32
	var ci, eP, eQ, cj, ck, s, eR, eS, eT, eU, k, y, eV, az, eW, eX int32
	var eY, eZ, e0, I, aA, cl, e1, bb, t, cm, e2, e3, J, e4, e5, e6 int32
	var e7, cn, co, bc, bd, be, cp, bf, e8, e9, fa, fb, fc, fd, fe, ff int32
	var W, bg, fg, cq, X, cr, bh, fh, fi, aB, fj, bi, fk, fl, Y, aC int32
	var cs, bj, ct, fm, cu, fn, fo, cv, bk, fp, fq, cw, bl, cx, Z, fr int32
	var cy, cz, fs, cA, aD, cB, ft, cC, cD, cE, h, u, v, w, cF, fu int32
	var fv, fw, fx, q, fy, cG, fz, c, fA, cH, fB, cI, aa, cJ, bm, fC int32
	var fD, aE, fE, cK, bn, fF, fG, ab, aF, cL, bo, cM, fH, cN, fI, fJ int32
	var cO, cP, bp, cQ, cR, cS, fK, ac, fL, fM, fN, cT, cU, bq, br, bs int32
	var cV, bt, fO, fP, fQ, fR, ad, cW, fS, cX, ae, cY, bu, fT, fU, aG int32
	var fV, cZ, bv, fW, fX, af, aH, c0, bw, c1, fY, c2, fZ, f0, c3, c4 int32
	var c5, c6, j, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, aI, gb, gc int32
	var gd, c7, ge, c8, aJ, l, gf, gg, gh, gi, ag, c9, gj, da, ah, db int32
	var bx, gk, gl, aK, gm, dc, by, gn, gp, ai, aL, dd, bz, de, gq, df int32
	var gr, gs, dg, dh, di, gt, gu, gv, gw, n, dj, gx, gy, dk, gz, gA int32
	var gB, dl, z, gC, gD, gE, gF, o, A, gG, aM, gH, gI, gJ, gK, gL int32
	var K, aN, dm, gM, gN, gO, bA, aO, dn, do, aP, dp, gP, dq, gQ, gR int32
	var dr, ds, dt, du, dv, dw, dx, gS, gT, gU, gV, gW, gX, dy, gY, gZ int32
	var g0, dz, L, g1, g2, g3, g4, dA, N, bB, g5, dB, bC, dC, dD, g6 int32
	var dE, g7, g8, dF, dG, g9, ha, hb, hc, p, B, hd, aQ, he, hf, hg int32
	var hh, hi, O, aR, dH, hj, hk, hl, bD, aS, dI, dJ, aT, dK, hm, dL int32
	var hn, ho, dM, dN, dO, dP, dQ, dR, dS, hp, hq, hr, hs, dT, aj, C int32
	var bE, ht, dU, ak, dV, bF, hu, hv, aU, hw, bG, hx, hy, al, aV, dW int32
	var bH, dX, hz, dY, hA, hB, dZ, bI, d0, d1, hC, hD, hE, bJ, x, d2 int32
	var hF, hG, hH, hI, d3, bK, am, hJ, hK, bL, bM, d4, d5, aW, an, D int32
	var hL, d6, ao, d7, bN, hM, hN, aX, hO, bO, hP, hQ, ap, aY, d8, bP int32
	var d9, hR, ea, hS, hT, eb, bQ, hU, hV, hW, f, hX, g, hY, hZ, h0 int32
	var h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int32
	var ii, ij, ik, il, E, bR, im, ec, aq, ed, bS, in, io, aZ, ip, bT int32
	var iq, ir, ar, a0, ee, bU, ef, is, eg, it, iu, eh, bV, iv, a1, F int32
	var a2, G, as, H, bW, iw, ei, at, ej, bX, ix, iy, a3, iz, bY, iA int32
	var iB, au, a4, ek, bZ, el, iC, em, iD, iE, en, b0, iF, P int32
	var eo int64
	_, _, _, _ = e2, fe, gT, hq
	ep = m.G0
	r = ep - 128
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+116)) = l1
	eq = *(*int32)(unsafe.Add(a, uint32(l2)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
	m.T0[er].(func(*base.Module, int32, int32, int32))(m, r+92, l2, l4)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < et {
		P = r
		goto f
	}
	Q = r + 92
	b1 = 0
	eu = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if eu <= b1 {
		b9 = b1
		goto X
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if b2 != 0 {
		goto Y
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b4 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(ex+b4)))
	if b4 <= a6 {
		goto Z
	}
	ez = *(*int32)(unsafe.Add(a, uint32(av)+12))
	S = av
	aw = ez + a6&2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(r+116))) = aw
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if b5 != 0 {
		goto aa
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(eB+0)))
	b8 = eC
ab:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = b8
	b9 = 1
X:
	if b9 == 0 {
		P = r
		goto f
	}
	i = l0
	b = l2
	d = l4
	e = r
	ca = 0
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(e)+116))
	eD = Fn28015(m, cb, 8549031)
	a = m.M
	if eD == 0 {
		goto ad
	}
	fp = Fn28015(m, cb, 8547345)
	a = m.M
	if fp != 0 {
		a1 = i
		F = b
		a2 = d
		G = e
		goto l
	}
	fq = *(*int32)(unsafe.Add(a, _consts[72]))
	cw = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	bl = cw + 1
	eo = base.I64_extend_i32_u(bl) * 100
	if base.I32_wrap_i64(int64(uint64(eo)>>32)) != 0 {
		goto ae
	}
	cx = base.I32_wrap_i64(eo)
af:
	Z = Fn25472(m, cx)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	if Z == 0 {
		goto ag
	}
	if bl == 0 {
		goto D
	}
	cy = 100
	cz = cw * cy
	fs = base.I32_div_u_s(cz, cy)
	cA = (fs + 1) & 7
	if cA != 0 {
		goto ah
	}
	cE = Z
ai:
	if uint32(cz) < 700 {
		goto D
	}
	h = cE
aj:
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(u)
	v = 255
	w = 96
	base.MemoryFill(m, h+4, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+100))) = uint16(u)
	base.MemoryFill(m, h+104, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+200))) = uint16(u)
	base.MemoryFill(m, h+204, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+300))) = uint16(u)
	base.MemoryFill(m, h+304, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+400))) = uint16(u)
	base.MemoryFill(m, h+404, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+500))) = uint16(u)
	base.MemoryFill(m, h+504, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+600))) = uint16(u)
	base.MemoryFill(m, h+604, v, w)
	*(*uint16)(unsafe.Add(a, uint32(h+700))) = uint16(u)
	base.MemoryFill(m, h+704, v, w)
	cF = h + 800
	if cF != Z+bl*100 {
		h = cF
		goto aj
	}
D:
	fu = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(fu)+4)) = Z
	fv = *(*int32)(unsafe.Add(a, uint32(b)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+44))
	m.T0[fw].(func(*base.Module, int32, int32, int32))(m, e+4, b, d)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	q = e + 4
	fy = *(*int32)(unsafe.Add(a, uint32(e)+116))
	cG = 0
	fz = m.G0
	c = fz - 160
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fy
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if cG < fA {
		goto c
	}
	cH = 0
	fB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if fB <= cH {
		cP = cH
		goto ak
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if cI != 0 {
		goto al
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = 0
	bn = *(*int32)(unsafe.Add(a, uint32(fE+cK)))
	if cK <= bn {
		goto am
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	ab = aE
	aF = fG + bn&2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aF
	cL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cL != 0 {
		goto an
	}
	fI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI+0)))
	cO = fJ
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	cP = 1
ak:
	if cP == 0 {
		goto c
	}
	bp = i + 4
	cQ = c + 42
	cR = c + 44
	cS = cG
ap:
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fK {
		bt = -1
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+148))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fL != 115 {
		goto g
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if fM != 101 {
		goto g
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	if fN != 116 {
		goto g
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+3)))
	if cT == 0 {
		goto g
	}
	cU = 0
	bq = cT
	br = ac + 4
aq:
	if 9 < uint32((bq-48)&255) {
		goto g
	}
	bs = cU*10 + bq&255 - 48
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if cV != 0 {
		cU = bs
		bq = cV
		br = br + 1
		goto aq
	}
	if bs != 0 {
		bt = bs
		goto E
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	bt = -1
E:
	*(*int32)(unsafe.Add(a, uint32(i)+104)) = bt
	fO = *(*int32)(unsafe.Add(a, uint32(b)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+44))
	m.T0[fP].(func(*base.Module, int32, int32, int32))(m, c+124, b, d)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < fR {
		goto c
	}
	ad = c + 124
	cW = 0
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if fS <= cW {
		c4 = cW
		goto ar
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cX != 0 {
		goto as
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cZ = 0
	bv = *(*int32)(unsafe.Add(a, uint32(fV+cZ)))
	if cZ <= bv {
		goto at
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	af = aG
	aH = fX + bv&2147483647
n:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aH
	c0 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if c0 != 0 {
		goto au
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ+0)))
	c3 = f0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	c4 = 1
ar:
	if c4 != 0 {
		goto aw
	}
ax:
	hU = *(*int32)(unsafe.Add(a, _consts[72]))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(i)+104))
	f = hV + hW*100
	hX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = -1
	hY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	h2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+48))
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ia = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ib = *(*int32)(unsafe.Add(a, uint32(f)+60))
	ic = *(*int32)(unsafe.Add(a, uint32(f)+64))
	id = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ie = *(*int32)(unsafe.Add(a, uint32(f)+72))
	ig = *(*int32)(unsafe.Add(a, uint32(f)+76))
	ih = *(*int32)(unsafe.Add(a, uint32(f)+80))
	ii = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ij = *(*int32)(unsafe.Add(a, uint32(f)+88))
	ik = *(*int32)(unsafe.Add(a, uint32(f)+92))
	il = *(*int32)(unsafe.Add(a, uint32(f)+96))
	if base.B2i32(hX != g)&base.B2i32(hY != g)&base.B2i32(hZ != g)&base.B2i32(h0 != g)&base.B2i32(h1 != g)&base.B2i32(h2 != g)&base.B2i32(h3 != g)&base.B2i32(h4 != g)&base.B2i32(h5 != g)&base.B2i32(h6 != g)&base.B2i32(h7 != g)&base.B2i32(h8 != g)&base.B2i32(h9 != g)&base.B2i32(ia != g)&base.B2i32(ib != g)&base.B2i32(ic != g)&base.B2i32(id != g)&base.B2i32(ie != g)&base.B2i32(ig != g)&base.B2i32(ih != g)&base.B2i32(ii != g)&base.B2i32(ij != g)&base.B2i32(ik != g)&base.B2i32(il != g) == 0 {
		goto ay
	}
	E = cS + 1
	bR = 0
	if E < bR {
		bV = bR
		goto F
	}
	im = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if im <= E {
		bV = bR
		goto F
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if ec != 0 {
		goto az
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(ip+E<<2)))
	if 0 <= bT {
		goto aA
	}
	ir = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ar = aZ
	a0 = ir + bT&2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = a0
	ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ee != 0 {
		goto aB
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(it+E<<2)))
	eh = iu
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eh
	bV = 1
F:
	if bV != 0 {
		cS = E
		goto ap
	}
c:
	m.G0 = c + 160
	iv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < iv {
		P = e
		goto f
	}
	a1 = i
	F = b
	a2 = d
	G = e
l:
	as = G + 92
	H = ca + 1
	bW = 0
	if H < bW {
		b0 = bW
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if iw <= H {
		b0 = bW
		goto G
	}
	ei = *(*int32)(unsafe.Add(a, uint32(as)))
	if ei != 0 {
		goto aD
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iz = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(iz+H<<2)))
	if 0 <= bY {
		goto aE
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	au = a3
	a4 = iB + bY&2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(G+116))) = a4
	ek = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if ek != 0 {
		goto aF
	}
	iD = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(iD+H<<2)))
	en = iE
aG:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = en
	b0 = 1
G:
	if b0 != 0 {
		i = a1
		b = F
		d = a2
		e = G
		ca = H
		goto ac
	}
	P = G
f:
	m.G0 = P + 128
	return
a:
	return
Y:
	R = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(b2+0))))
	if !(a5 < b3) {
		ew = *(*int32)(unsafe.Add(a, uint32(R)+12))
		S = R
		aw = ew + a5 - b3
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	aw = ev + a5
	goto k
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(av)+4))
	S = av
	aw = ey + a6
	goto k
aa:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b5+0))))
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if b6 <= a7 {
		goto aH
	}
	b7 = a7
aI:
	b8 = b7 | 1610612736
	goto ab
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	b7 = eA + (a7 - b6)
	goto aI
ag:
	*(*int32)(unsafe.Add(a, uint32(d))) = 7
	iF = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(iF)+4)) = 0
	P = e
	goto f
ad:
	eE = *(*int32)(unsafe.Add(a, uint32(b)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+44))
	m.T0[eF].(func(*base.Module, int32, int32, int32))(m, e+68, b, d)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < eH {
		P = e
		goto f
	}
	T = e + 68
	cc = 0
	eI = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if eI <= cc {
		ck = cc
		goto aJ
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if cd != 0 {
		goto aK
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cf = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(eL+cf)))
	if cf <= a9 {
		goto aL
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	V = ax
	ay = eN + a9&2147483647
q:
	*(*int32)(unsafe.Add(a, uint32(e+116))) = ay
	cg = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if cg != 0 {
		goto aM
	}
	eP = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+0)))
	cj = eQ
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cj
	ck = 1
aJ:
	if ck == 0 {
		a1 = i
		F = b
		a2 = d
		G = e
		goto l
	}
	s = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(e)+124)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+16))
	eT = m.T0[eS].(func(*base.Module, int32, int32, int32) int32)(m, b, e+124, d)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+120)) = eT
	k = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(e)+124))
	eV = 8
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eV)
	*(*int32)(unsafe.Add(a, uint32(k))) = 24309316
	az = *(*int32)(unsafe.Add(a, uint32(e+120)))
	if az == 0 {
		goto aP
	}
	if y < -1 {
		goto r
	}
	if 0&base.B2i32(y == -1) != 0 {
		goto r
	}
	if y == -1 {
		goto aQ
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(az+y<<1))))
	if eX != 0 {
		goto r
	}
	I = y
	aA = 8
H:
	if I <= 1023 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	cl = aA | -32
aS:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = az
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = I + 1
I:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+120))
	*(*int32)(unsafe.Add(a, uint32(e))) = e1
	bb = m.G0
	t = bb + -64
	m.G0 = t
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(t)+60)) = cm
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(t)+16)) = uint16(cm)
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bb + -47
	e2 = Fn25470(m, bb+-56, k, d)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < e4 {
		bf = -1
		goto J
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e5 != 115 {
		goto h
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if e6 != 101 {
		goto h
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if e7 != 116 {
		goto h
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(J)+3)))
	if cn == 0 {
		goto h
	}
	co = 0
	bc = cn
	bd = J + 4
aT:
	if 9 < uint32((bc-48)&255) {
		goto h
	}
	be = bc + co*10 - 48
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cp != 0 {
		co = be
		bc = cp
		bd = bd + 1
		goto aT
	}
	if be != 0 {
		bf = be
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	bf = -1
J:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if e8 != 0 {
		goto aU
	}
aV:
	m.G0 = t - -64
	fa = *(*int32)(unsafe.Add(a, _consts[72]))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+116))
	Fn26449(m, fb, fc, bf, d)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn26714(m, k)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	W = e + 68
	bg = 0
	if s < bg {
		bk = bg
		goto K
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if fg <= s {
		bk = bg
		goto K
	}
	cq = *(*int32)(unsafe.Add(a, uint32(W)))
	if cq != 0 {
		goto aW
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(fj+s<<2)))
	if 0 <= bi {
		goto aX
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	Y = aB
	aC = fl + bi&2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(e+116))) = aC
	cs = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if cs != 0 {
		goto aY
	}
	fn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(fn+s<<2)))
	cv = fo
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cv
	bk = 1
K:
	if bk != 0 {
		s = s + 1
		goto aO
	}
	a1 = i
	F = b
	a2 = d
	G = e
	goto l
aK:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(U)+20))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(cd+0))))
	if !(a8 < ce) {
		eK = *(*int32)(unsafe.Add(a, uint32(U)+12))
		V = U
		ay = eK + a8 - ce
		goto q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = U
	ay = eJ + a8
	goto q
aL:
	eM = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	V = ax
	ay = eM + a9
	goto q
aM:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(cg+0))))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if ch <= ba {
		goto a0
	}
	ci = ba
a1:
	cj = ci | 1610612736
	goto aN
a0:
	eO = *(*int32)(unsafe.Add(a, uint32(V)+28))
	ci = eO + (ba - ch)
	goto a1
aP:
	eW = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eW)
	goto I
aQ:
	if y != -1 {
		I = y
		aA = 8
		goto H
	}
	eZ = Fn26959(m, az)
	a = m.M
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	I = eZ
	aA = e0
	goto H
r:
	eY = 1
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(eY)
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 0
	goto I
aR:
	cl = aA&31 | I<<5
	goto aS
aU:
	Fn25474(m, J)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto aV
aW:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(cq+s<<1))))
	if !(bh < cr) {
		fi = *(*int32)(unsafe.Add(a, uint32(X)+12))
		Y = X
		aC = fi + bh - cr
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = X
	aC = fh + bh
	goto s
aX:
	fk = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Y = aB
	aC = fk + bi
	goto s
aY:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(cs+s<<1))))
	ct = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	if ct <= bj {
		goto a2
	}
	cu = bj
a3:
	cv = cu | 1610612736
	goto aZ
a2:
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	cu = fm + (bj - ct)
	goto a3
ae:
	cx = -1
	goto af
ah:
	aD = Z
	cB = cA
a4:
	ft = 0
	*(*uint16)(unsafe.Add(a, uint32(aD))) = uint16(ft)
	base.MemoryFill(m, aD+4, int32(255), int32(96))
	cC = aD + 100
	cD = cB - 1
	if cD != 0 {
		aD = cC
		cB = cD
		goto a4
	}
	cE = cC
	goto ai
al:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(cI+0))))
	if !(bm < cJ) {
		fD = *(*int32)(unsafe.Add(a, uint32(aa)+12))
		ab = aa
		aF = fD + bm - cJ
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	aF = fC + bm
	goto m
am:
	fF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ab = aE
	aF = fF + bn
	goto m
an:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(cL+0))))
	cM = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	if cM <= bo {
		goto a5
	}
	cN = bo
a6:
	cO = cN | 1610612736
	goto ao
a5:
	fH = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	cN = fH + (bo - cM)
	goto a6
as:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(cX+0))))
	if !(bu < cY) {
		fU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		af = ae
		aH = fU + bu - cY
		goto n
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ae
	aH = fT + bu
	goto n
at:
	fW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	af = aG
	aH = fW + bv
	goto n
au:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c0+0))))
	c1 = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if c1 <= bw {
		goto a7
	}
	c2 = bw
a8:
	c3 = c2 | 1610612736
	goto av
a7:
	fY = *(*int32)(unsafe.Add(a, uint32(af)+28))
	c2 = fY + (bw - c1)
	goto a8
aw:
	c5 = 0
a9:
	c6 = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)+148))
	f1 = Fn28015(m, j, 8478613)
	a = m.M
	if f1 == c6 {
		l = c6
		goto b
	}
	f2 = Fn28015(m, j, 8644801)
	a = m.M
	if f2 == 0 {
		l = 1
		goto b
	}
	f3 = Fn28015(m, j, 9201948)
	a = m.M
	if f3 == 0 {
		l = 2
		goto b
	}
	f4 = Fn28015(m, j, 9201771)
	a = m.M
	if f4 == 0 {
		l = 3
		goto b
	}
	f5 = Fn28015(m, j, 9201957)
	a = m.M
	if f5 == 0 {
		l = 4
		goto b
	}
	f6 = Fn28015(m, j, 9197579)
	a = m.M
	if f6 == 0 {
		l = 5
		goto b
	}
	f7 = Fn28015(m, j, 9190886)
	a = m.M
	if f7 == 0 {
		l = 6
		goto b
	}
	f8 = Fn28015(m, j, 9190713)
	a = m.M
	if f8 == 0 {
		l = 7
		goto b
	}
	f9 = Fn28015(m, j, 9190895)
	a = m.M
	if f9 == 0 {
		l = 8
		goto b
	}
	ga = Fn28015(m, j, 9190145)
	a = m.M
	if ga == 0 {
		l = 9
		goto b
	}
	aI = -1
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch gb - 97 {
	case 0:
		goto ba
	default:
		aJ = aI
	case 15:
		goto bb
	}
t:
	l = aJ
b:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = l
	if l == -1 {
		goto bc
	}
	gf = *(*int32)(unsafe.Add(a, uint32(b)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+44))
	m.T0[gg].(func(*base.Module, int32, int32, int32))(m, c+100, b, d)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gi {
		goto c
	}
	ag = c + 100
	c9 = 0
	gj = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if gj <= c9 {
		dh = c9
		goto bd
	}
	da = *(*int32)(unsafe.Add(a, uint32(ag)))
	if da != 0 {
		goto be
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dc = 0
	by = *(*int32)(unsafe.Add(a, uint32(gm+dc)))
	if dc <= by {
		goto bf
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	ai = aK
	aL = gp + by&2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aL
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if dd != 0 {
		goto bg
	}
	gr = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(gr+0)))
	dg = gs
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dg
	dh = 1
bd:
	if dh != 0 {
		goto bi
	}
bj:
	d0 = 4
	d1 = i + d0
	hC = *(*int32)(unsafe.Add(a, _consts[72]))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(i)+104))
	bJ = hD + hE*100
	x = 0
bk:
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+x<<2)))
	if d2&8 == 0 {
		goto v
	}
	switch x {
	case 0:
		goto bl
	default:
	case 12:
		goto bm
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
bn:
	aW = 0
	base.MemoryFill(m, bp, aW, int32(100))
	an = c + 124
	D = c5 + 1
	if D < aW {
		bQ = aW
		goto L
	}
	hL = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if hL <= D {
		bQ = aW
		goto L
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if d6 != 0 {
		goto bo
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(hO+D<<2)))
	if 0 <= bO {
		goto bp
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ap = aX
	aY = hQ + bO&2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aY
	d8 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if d8 != 0 {
		goto bq
	}
	hS = *(*int32)(unsafe.Add(a, uint32(an)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(hS+D<<2)))
	eb = hT
br:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eb
	bQ = 1
L:
	if bQ != 0 {
		c5 = D
		goto a9
	}
	goto ax
M:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ge != 0 {
		goto bs
	}
	c8 = c7
bt:
	aJ = c8
	goto t
bb:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gd != 109 {
		aJ = aI
		goto t
	}
	c7 = 11
	goto M
ba:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gc != 109 {
		aJ = aI
		goto t
	}
	c7 = 10
	goto M
bs:
	c8 = aI
	goto bt
bc:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto c
be:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(da+0))))
	if !(bx < db) {
		gl = *(*int32)(unsafe.Add(a, uint32(ah)+12))
		ai = ah
		aL = gl + bx - db
		goto u
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = ah
	aL = gk + bx
	goto u
bf:
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ai = aK
	aL = gn + by
	goto u
bg:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(dd+0))))
	de = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if de <= bz {
		goto bu
	}
	df = bz
bv:
	dg = df | 1610612736
	goto bh
bu:
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	df = gq + (bz - de)
	goto bv
bi:
	di = 0
bw:
	gt = *(*int32)(unsafe.Add(a, uint32(b)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	gv = m.T0[gu].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dj = Fn28015(m, n, 8695087)
	a = m.M
	if gv == 0 {
		goto bx
	}
	if dj == 0 {
		goto by
	}
	gW = Fn28015(m, n, 8807008)
	a = m.M
	if gW == 0 {
		goto bz
	}
	gX = Fn28015(m, n, 8600466)
	a = m.M
	if gX == 0 {
		goto bA
	}
	dy = -1
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if gY != 97 {
		L = dy
		goto i
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if gZ != 116 {
		L = dy
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if g0 != 0 {
		goto bB
	}
	dz = 3
bC:
	L = dz
i:
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = L
	g1 = *(*int32)(unsafe.Add(a, uint32(b)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+40))
	m.T0[g2].(func(*base.Module, int32, int32, int32))(m, c+20, b, d)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < g4 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if dA <= 0 {
		goto N
	}
	N = 0
bD:
	bB = c + 20
	if N < 0 {
		goto O
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if g5 <= N {
		goto O
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dB != 0 {
		goto bE
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+N<<2)))
	dF = g8
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dF
O:
	dG = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+16))
	hb = m.T0[ha].(func(*base.Module, int32, int32, int32) int32)(m, b, c+156, d)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = hb
	p = c + 36
	B = *(*int32)(unsafe.Add(a, uint32(c)+156))
	hd = 8
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hd)
	*(*int32)(unsafe.Add(a, uint32(p))) = 24309316
	aQ = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if aQ == 0 {
		goto bG
	}
	if B < -1 {
		goto y
	}
	if 0&base.B2i32(B == -1) != 0 {
		goto y
	}
	if B == -1 {
		goto bH
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+B<<1))))
	if hf != 0 {
		goto y
	}
	O = B
	aR = 8
P:
	if O <= 1023 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = O
	dH = aR | -32
bJ:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aQ
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(dH)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = O + 1
Q:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hk {
		goto z
	}
	if dG == -1 {
		goto bK
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(c)+40)))
	if bD < 0 {
		goto bL
	}
	aS = bD >> 5
bM:
	if aS&-2 != 4 {
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dJ = bD & 2
	if dJ != 0 {
		goto bN
	}
	aT = dI
bO:
	dK = aS - 3
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(aT+dK<<1))))
	if hm != 58 {
		goto d
	}
	dL = aT + aS<<1
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(dL-4))))
	if hn != 48 {
		goto d
	}
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(dL-2))))
	if ho != 48 {
		goto d
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aT))))
	if uint32((dM-58)&65535) < 65526 {
		goto d
	}
	dN = dM - 48
	if dK != 2 {
		dR = dN
		goto R
	}
	if dJ != 0 {
		goto bP
	}
	dO = dI + 2
bQ:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(dO))))
	if uint32((dP-58)&65535) < 65526 {
		goto d
	}
	dQ = dN*10 + dP - 48
	if uint32(dQ) < 25 {
		dR = dQ
		goto R
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
z:
	hq = Fn26714(m, p)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < hs {
		goto c
	}
	dT = N + 1
	if dA != dT {
		N = dT
		goto bD
	}
N:
	aj = c + 100
	C = di + 1
	bE = 0
	if C < bE {
		bI = bE
		goto S
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ht <= C {
		bI = bE
		goto S
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dU != 0 {
		goto bR
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(hw+C<<2)))
	if 0 <= bG {
		goto bS
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	al = aU
	aV = hy + bG&2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(c+148))) = aV
	dW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dW != 0 {
		goto bT
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(hA+C<<2)))
	dZ = hB
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dZ
	bI = 1
S:
	if bI != 0 {
		di = C
		goto bw
	}
	goto bj
bx:
	if dj == 0 {
		goto bV
	}
	gx = Fn28015(m, n, 8807008)
	a = m.M
	if gx == 0 {
		goto bW
	}
	gy = Fn28015(m, n, 8600466)
	a = m.M
	if gy == 0 {
		goto bX
	}
	dk = -1
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if gz != 97 {
		z = dk
		goto j
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if gA != 116 {
		z = dk
		goto j
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if gB != 0 {
		goto bY
	}
	dl = 3
bZ:
	z = dl
j:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(b)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+16))
	gE = m.T0[gD].(func(*base.Module, int32, int32, int32) int32)(m, b, c+20, d)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gE
	o = c + 36
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gG = 8
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(gG)
	*(*int32)(unsafe.Add(a, uint32(o))) = 24309316
	aM = *(*int32)(unsafe.Add(a, uint32(c+156)))
	if aM == 0 {
		goto b0
	}
	if A < -1 {
		goto B
	}
	if 0&base.B2i32(A == -1) != 0 {
		goto B
	}
	if A == -1 {
		goto b1
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(aM+A<<1))))
	if gI != 0 {
		goto B
	}
	K = A
	aN = 8
T:
	if K <= 1023 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	dm = aN | -32
b3:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = K + 1
U:
	gM = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gN {
		goto C
	}
	if z == -1 {
		goto b4
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bA = int32(*(*int16)(unsafe.Add(a, uint32(c)+40)))
	if bA < 0 {
		goto b5
	}
	aO = bA >> 5
b6:
	if aO&-2 != 4 {
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	do = bA & 2
	if do != 0 {
		goto b7
	}
	aP = dn
b8:
	dp = aO - 3
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(aP+dp<<1))))
	if gP != 58 {
		goto e
	}
	dq = aP + aO<<1
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(dq-4))))
	if gQ != 48 {
		goto e
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(dq-2))))
	if gR != 48 {
		goto e
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if uint32((dr-58)&65535) < 65526 {
		goto e
	}
	ds = dr - 48
	if dp != 2 {
		dw = ds
		goto V
	}
	if do != 0 {
		goto b9
	}
	dt = dn + 2
ca:
	du = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	if uint32((du-58)&65535) < 65526 {
		goto e
	}
	dv = ds*10 + du - 48
	if uint32(dv) < 25 {
		dw = dv
		goto V
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
C:
	gT = Fn26714(m, o)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < gV {
		goto c
	}
	goto N
bV:
	z = 2
	goto j
bW:
	z = 0
	goto j
bX:
	z = 1
	goto j
bY:
	dl = -1
	goto bZ
b0:
	gH = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(gH)
	goto U
b1:
	if A != -1 {
		K = A
		aN = 8
		goto T
	}
	gK = Fn26959(m, aM)
	a = m.M
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	K = gK
	aN = gL
	goto T
B:
	gJ = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(gJ)
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = 0
	goto U
b2:
	dm = aN&31 | K<<5
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto C
V:
	dx = bp + dw<<2
	gS = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = int32(int64(gS) | int64(int32(1)<<(uint(z)%32)))
	goto C
b5:
	aO = gO
	goto b6
b7:
	aP = cQ
	goto b8
b9:
	dt = cR
	goto ca
by:
	L = 2
	goto i
bz:
	L = 0
	goto i
bA:
	L = 1
	goto i
bB:
	dz = -1
	goto bC
bE:
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(dB+N<<1))))
	dC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+32))
	if dD <= bC {
		goto cb
	}
	dE = bC
cc:
	dF = dE | 1610612736
	goto bF
cb:
	g6 = *(*int32)(unsafe.Add(a, uint32(dC)+28))
	dE = g6 + (bC - dD)
	goto cc
bG:
	he = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(he)
	goto Q
bH:
	if B != -1 {
		O = B
		aR = 8
		goto P
	}
	hh = Fn26959(m, aQ)
	a = m.M
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	O = hh
	aR = hi
	goto P
y:
	hg = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(hg)
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto Q
bI:
	dH = aR&31 | O<<5
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto z
R:
	dS = bp + dR<<2
	hp = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = int32(int64(hp) | int64(int32(1)<<(uint(dG)%32)))
	goto z
bL:
	aS = hl
	goto bM
bN:
	aT = cQ
	goto bO
bP:
	dO = cR
	goto bQ
bR:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(dU+C<<1))))
	if !(bF < dV) {
		hv = *(*int32)(unsafe.Add(a, uint32(ak)+12))
		al = ak
		aV = hv + bF - dV
		goto A
	}
	hu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = ak
	aV = hu + bF
	goto A
bS:
	hx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	al = aU
	aV = hx + bG
	goto A
bT:
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(dW+C<<1))))
	dX = *(*int32)(unsafe.Add(a, uint32(al)+32))
	if dX <= bH {
		goto cd
	}
	dY = bH
ce:
	dZ = dY | 1610612736
	goto bU
cd:
	hz = *(*int32)(unsafe.Add(a, uint32(al)+28))
	dY = hz + (bH - dX)
	goto ce
v:
	if d2&6 == 0 {
		goto W
	}
	d3 = x
cf:
	bK = d3 + 1
	if bK == x {
		goto w
	}
	if bK != 25 {
		goto cg
	}
	am = 0
ch:
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d1+am<<2))))
	if hJ&1 == 0 {
		d3 = am
		goto cf
	}
	if x == am {
		goto W
	}
	hK = *(*int32)(unsafe.Add(a, uint32(i)+108))
	bL = x
ci:
	if bL != 24 {
		goto cj
	}
	bM = 0
ck:
	*(*int32)(unsafe.Add(a, uint32(bJ+d0+bM<<2))) = hK
	d4 = bM + 1
	if d4 != am {
		bL = d4
		goto ci
	}
W:
	d5 = x + 1
	if d5 != 25 {
		x = d5
		goto bk
	}
	goto bn
bm:
	hH = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if hH != 1 {
		goto w
	}
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ)+1)) = uint8(hI)
	goto v
bl:
	hF = *(*int32)(unsafe.Add(a, uint32(i)+108))
	if hF != 0 {
		goto w
	}
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(hG)
	goto v
cg:
	am = bK
	goto ch
cj:
	bM = bL
	goto ck
bo:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(d6+D<<1))))
	if !(bN < d7) {
		hN = *(*int32)(unsafe.Add(a, uint32(ao)+12))
		ap = ao
		aY = hN + bN - d7
		goto x
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = ao
	aY = hM + bN
	goto x
bp:
	hP = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ap = aX
	aY = hP + bO
	goto x
bq:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d8+D<<1))))
	d9 = *(*int32)(unsafe.Add(a, uint32(ap)+32))
	if d9 <= bP {
		goto cl
	}
	ea = bP
cm:
	eb = ea | 1610612736
	goto br
cl:
	hR = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	ea = hR + (bP - d9)
	goto cm
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto c
az:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ec+E<<1))))
	if !(bS < ed) {
		io = *(*int32)(unsafe.Add(a, uint32(aq)+12))
		ar = aq
		a0 = io + bS - ed
		goto o
	}
	in = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = aq
	a0 = in + bS
	goto o
aA:
	iq = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	ar = aZ
	a0 = iq + bT
	goto o
aB:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ee+E<<1))))
	ef = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	if ef <= bU {
		goto cn
	}
	eg = bU
co:
	eh = eg | 1610612736
	goto aC
cn:
	is = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	eg = is + (bU - ef)
	goto co
aD:
	at = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(at)+20))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(ei+H<<1))))
	if !(bX < ej) {
		iy = *(*int32)(unsafe.Add(a, uint32(at)+12))
		au = at
		a4 = iy + bX - ej
		goto p
	}
	ix = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = at
	a4 = ix + bX
	goto p
aE:
	iA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	au = a3
	a4 = iA + bY
	goto p
aF:
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(ek+H<<1))))
	el = *(*int32)(unsafe.Add(a, uint32(au)+32))
	if el <= bZ {
		goto cp
	}
	em = bZ
cq:
	en = em | 1610612736
	goto aG
cp:
	iC = *(*int32)(unsafe.Add(a, uint32(au)+28))
	em = iC + (bZ - el)
	goto cq
}
func Fn25615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var az, bO, c, aA, aB, bP, bQ, aC, aD, ac, d, aE, bR, bS, bT, q int32
	var ad, x, h, bU, I, aF, aG, aH, r, aI, J, bV, bW, bX, ae, af int32
	var f, g, aJ, aK, aL, bY, b, aM, aN, bZ, b0, b1, aO, aP, b2, ag int32
	var aQ, K, aR, aS, b3, b4, aT, aU, aV, b5, aW, b6, L, k, l, b7 int32
	var y, aX, b8, b9, ah, ca, cb, z, N, A, aY, i, O, cc, aZ, j int32
	var ai, P, cd, a0, s, a1, B, ce, a2, cf, aj, a3, cg, ch, a4, ak int32
	var al, ci, a5, a6, a7, a8, C, a9, am, an, D, cj, Q, R, o, E int32
	var ao, S, ck, ba, T, cl, cm, bb, bc, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, ap, aq, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var bd, F, U, ar, be, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, t, u, v, w, db, dc, dd, de, df, dg, dh, n, bf, di int32
	var dj, as, dk, dl, dm, dn, do, dp, bg, dq, bh, G, dr, ds, V, dt int32
	var du, dv, bi, bj, dw, dx, bk, dy, bl, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, bm, dM, dN, dO, dP, bn, at, dQ, bo, au int32
	var H, bp, av, bq, br, dR, bs, bt, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var bu, bv, W, bw, bx, by, X, aw, ax, Y, bz, d0, p, bA, d1, Z int32
	var d2, aa, bB, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, bC, bD, bE int32
	var bF, ed, e, bG, ee, ef, eg, eh, ei, ej, bH, ab, ek, el, em, en int32
	var ay, bI, eo, ep, eq, bJ, er, es, et, eu, ev, ew, ex, ey int32
	var bK, ez, bL, bM, eA, bN, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bR, b3, cg, co, cs, cu, cy, cB, cF, cH, cL, cN, cR, cT, cW, cZ
	_, _, _, _ = c3, c5, c9, d2
	az = 0
	bO = m.G0
	c = bO - 192
	m.G0 = c
	aA = *(*int32)(unsafe.Add(a, uint32(l3)))
	if az < aA {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aB == 0 {
		goto w
	}
	if aA == -124 {
		goto x
	}
y:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch bP {
	case 0:
		ac = 9357320
		goto h
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 192
	return
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto y
h:
	d = l0 + 4
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 145
	bR = Fn25464(m, c+136, ac, -1, l3)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aB
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bT
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = bK
	ez = *(*int64)(unsafe.Add(a, uint32(c)+128))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ez
	q = c + 136
	ad = 0
	x = m.G0
	h = x + -64
	m.G0 = h
	bU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bU <= ad {
		goto B
	}
C:
	m.G0 = h - -64
	bm = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bm {
		goto D
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dP
	eB = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eB
	bn = c + 32
	at = *(*int32)(unsafe.Add(a, uint32(bn)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = Fn28008(m, at, 64, dQ)
	a = m.M
	if bo != 0 {
		goto E
	}
	au = -1
F:
	if au != -1 {
		goto G
	}
	H = 0
H:
	if H == 0 {
		goto I
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bq = 61
	br = Fn28014(m, H+1, bq)
	a = m.M
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if dR == bq {
		goto J
	}
	bs = 0
K:
	if bs != 0 {
		goto L
	}
	if av&255 == 1 {
		goto b
	}
	bt = av
M:
	dS = Fn28022(m, l0+5)
	a = m.M
	dT = Fn28022(m, l0+17)
	a = m.M
	dU = Fn28022(m, l0+23)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if 16 < dV {
		goto f
	}
	if 3 < uint32(dS) {
		goto f
	}
	if 4 < uint32(dT) {
		goto f
	}
	if 3 < uint32(dU) {
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+12)))
	Fn25588(m, d)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dZ)
	bu = l0 + 9
	bv = l0 + 17
	W = Fn28022(m, bv)
	a = m.M
	if W == 0 {
		goto l
	}
	if W == 0 {
		goto l
	}
	base.MemoryCopy(m, bu, bv, W)
l:
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(W+bu))) = uint8(bw)
	bx = l0 + 14
	by = l0 + 23
	X = Fn28022(m, by)
	a = m.M
	if X == bw {
		goto m
	}
	if X == 0 {
		goto m
	}
	base.MemoryCopy(m, bx, by, X)
m:
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(X+bx))) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aw)
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(dX)
	ax = c + 136
	Y = l0 + 19
	bz = 17
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aw < d0 {
		goto b
	}
	if Y != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
b:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+144)))
	if ew == 0 {
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+136))
	Fn25474(m, ex)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto e
z:
	ac = l0 + 19
	goto h
A:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if aC != 0 {
		goto O
	}
	aD = 9357320
P:
	ac = aD
	goto h
O:
	aD = aC
	goto P
a:
	return
B:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+52))
	aG = Fn28008(m, I, 64, aF)
	a = m.M
	aH = 0
	if I == aH {
		ae = ad
		af = aH
		goto n
	}
	if aG != 0 {
		goto Q
	}
	r = -1
R:
	if r == -1 {
		ae = ad
		af = 0
		goto n
	}
	aI = 0
	if aI < r {
		goto S
	}
	J = aI
T:
	bV = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if J < bV {
		goto U
	}
V:
	ae = I + r
	af = aF - r
n:
	f = x + -8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = 23950596
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = ae
	bL = *(*int64)(unsafe.Add(a, uint32(c+40)))
	bM = *(*int64)(unsafe.Add(a, uint32(c+48)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bM
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bM
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bL
	eA = *(*int64)(unsafe.Add(a, uint32(h)+48))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = eA
	g = x + -40
	aJ = x + -48
	aK = x + -56
	aL = 0
	bY = m.G0
	b = bY - 240
	m.G0 = b
	aM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aL < aM {
		goto i
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+192)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + 193
	if aM == -124 {
		goto W
	}
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if bZ == 0 {
		goto Y
	}
	bN = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn26495(m, b+128, b, l3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < b1 {
		goto o
	}
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 73
	aP = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aP != 0 {
		goto Z
	}
	aW = aL
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 2 <= uint32(b6) {
		goto ab
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bg == 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	G = dq + bg + 2
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	V = m.T0[ds].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, G, G, bh, G, b+8)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	if V != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
c:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if dD == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn25474(m, dE)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
o:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if dG != 0 {
		goto ae
	}
af:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if dJ == 0 {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn25474(m, dK)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
i:
	m.G0 = b + 240
	goto C
Q:
	r = aG - I
	goto R
S:
	J = r
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = J
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(bW+J))) = uint8(bX)
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto i
Z:
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ag = b2
	aQ = aP
ag:
	K = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if uint32((K-48)&255) < 10 {
		goto g
	}
	if uint32((K&223-65)&255) < 26 {
		goto g
	}
	aR = K - 43
	aS = (aR<<7 | int32(uint32(aR&254)>>1)) & 255
	if uint32(aS) < 3 {
		goto g
	}
	if aS == 26 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
ah:
	aV = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aV < b5 {
		goto c
	}
	aW = aV
	goto aa
g:
	b3 = Fn25467(m, b - -64, K, l3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aT = 1
	aU = aQ - aT
	if aU != 0 {
		ag = ag + aT
		aQ = aU
		goto ag
	}
	goto ah
ab:
	L = aW
	k = 64
	l = az
ai:
	if L == -1 {
		goto aj
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(z) <= uint32(L) {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	A = L + 1
	aY = Fn28008(m, N+A, 61, z-A)
	a = m.M
	if aY == 0 {
		goto j
	}
	i = aY - N
	if i == -1 {
		goto j
	}
	if uint32(z) <= uint32(A) {
		j = A
		goto p
	}
	O = A
ak:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O+N))))
	if cc != 32 {
		j = O
		goto p
	}
	aZ = O + 1
	if z != aZ {
		O = aZ
		goto ak
	}
	j = z
p:
	if uint32(j) < uint32(i) {
		goto al
	}
	ai = i
am:
	if uint32(i) <= uint32(j) {
		s = ai
		goto q
	}
	P = i
an:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(P+(N-1)))))
	if cd == 32 {
		goto ao
	}
	s = P
q:
	if s == j {
		goto ap
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 17
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(a1)
	if uint32(j) < uint32(s) {
		goto aq
	}
	ak = j
ar:
	al = 0
	ci = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al < ci {
		t = ak
		u = k
		v = l
		w = al
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(i) <= uint32(a5) {
		goto as
	}
	C = -1
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	am = i + 1
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(am) < uint32(an) {
		goto au
	}
	R = i + 1
	o = am
r:
	if C == -1 {
		goto av
	}
	E = C
aw:
	if uint32(E) < uint32(R) {
		goto ax
	}
	ao = R
ay:
	if uint32(E) <= uint32(o) {
		T = ao
		goto s
	}
	S = E
az:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a9-1+S))))
	if ck == 32 {
		goto aA
	}
	T = S
s:
	if o == T {
		goto aB
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = Fn28015(m, cl, cm)
	a = m.M
	if bb == 0 {
		goto aC
	}
	if 0 <= bb {
		ap = k
		aq = l
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if l|base.B2i32(cA == 0) != 0 {
		ap = k
		aq = l
		goto t
	}
	cB = Fn25467(m, b+184, base.I32_extend8_s(k), l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cF = Fn25464(m, b+184, cD, cE, l3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn25467(m, b+184, 61, l3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cL = Fn25464(m, b+184, cJ, cK, l3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ap = 59
	aq = 1
t:
	cN = Fn25467(m, b+184, base.I32_extend8_s(ap), l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cR = Fn25464(m, b+184, cP, cQ, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn25467(m, b+184, 61, l3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = Fn25464(m, b+184, cV+o, T-o, l3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	bd = aq
aD:
	F = 59
	U = bd
aE:
	ar = 1
	if C != -1 {
		goto aF
	}
	be = -1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U|base.B2i32(cY == 0) != 0 {
		t = be
		u = F
		v = U
		w = ar
		goto d
	}
	cZ = Fn25467(m, b+184, base.I32_extend8_s(F), l3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	c3 = Fn25464(m, b+184, c1, c2, l3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn25467(m, b+184, 61, l3)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c9 = Fn25464(m, b+184, c7, c8, l3)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	t = be
	u = F
	v = 1
	w = ar
d:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if db != 0 {
		goto aG
	}
aH:
	if w != 0 {
		L = t
		k = u
		l = v
		goto ai
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
aI:
	n = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if n <= 0 {
		goto c
	}
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+12))
	as = m.T0[dj].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, n, n, bf, n, b+8)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if as == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dl < n {
		goto u
	}
	if n != 0 {
		goto aJ
	}
aK:
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	m.T0[do].(func(*base.Module, int32, int32, int32))(m, f, as, n)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto c
aL:
	de = 64
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(de)
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+8))
	m.T0[dg].(func(*base.Module, int32, int32, int32))(m, f, ah, y)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto c
aj:
	if l != 0 {
		goto aM
	}
aN:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	ah = m.T0[b9].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, f, y, y, aX, y, b+8)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if ah != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto c
aM:
	b7 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b7 <= 0 {
		goto aI
	}
	goto aN
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y <= cb {
		goto aL
	}
	goto aP
al:
	ai = j
	goto am
ao:
	a0 = P - 1
	if uint32(j) < uint32(a0) {
		P = a0
		goto an
	}
	s = ai
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto c
aq:
	B = j
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(ce+B))))
	if uint32((a2-48)&255) < 10 {
		goto v
	}
	if uint32((a2&223-65)&255) < 26 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	t = B
	u = k
	v = l
	w = 0
	goto d
aR:
	ak = s
	goto ar
v:
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(cf+B))))
	if uint32((aj-65)&255) < 26 {
		goto aS
	}
	a3 = aj
aT:
	cg = Fn25467(m, b+8, a3, l3)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	a4 = B + 1
	if s != a4 {
		B = a4
		goto aQ
	}
	goto aR
aS:
	a3 = aj | 32
	goto aT
as:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = Fn28008(m, a6+i, 59, a5-i)
	a = m.M
	if a7 != 0 {
		goto aU
	}
	a8 = -1
aV:
	C = a8
	goto at
aU:
	a8 = a7 - a6
	goto aV
au:
	D = am
aW:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D+a9))))
	if cj != 32 {
		R = D
		o = D
		goto r
	}
	Q = D + 1
	if uint32(Q) < uint32(an) {
		D = Q
		goto aW
	}
	R = Q
	o = Q
	goto r
av:
	E = an
	goto aw
ax:
	ao = E
	goto ay
aA:
	ba = S - 1
	if uint32(o) < uint32(ba) {
		S = ba
		goto az
	}
	T = ao
	goto s
aB:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	t = ak
	u = k
	v = l
	w = al
	goto d
aC:
	bc = 1
	cn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cn == 0 {
		F = k
		U = bc
		goto aE
	}
	co = Fn25467(m, b+184, base.I32_extend8_s(k), l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cs = Fn25464(m, b+184, cq, cr, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn25467(m, b+184, 61, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cy = Fn25464(m, b+184, cw, cx, l3)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bd = bc
	goto aD
aF:
	t = C
	u = F
	v = U
	w = ar
	goto d
aG:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, dc)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto aH
u:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	goto c
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	base.MemoryCopy(m, as, dm, n)
	goto aK
aX:
	dv = 64
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(dv)
	bi = V + 1
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj != 0 {
		goto aY
	}
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bk = bi + dx
	dy = 61
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(dy)
	bl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bl != 0 {
		goto a0
	}
a1:
	dA = *(*int32)(unsafe.Add(a, uint32(f)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	m.T0[dB].(func(*base.Module, int32, int32, int32))(m, f, V, G)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto c
ac:
	du = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G <= du {
		goto aX
	}
	goto ad
aY:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+128))
	base.MemoryCopy(m, bi, dw, bj)
	goto aZ
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	base.MemoryCopy(m, bk+1, dz, bl)
	goto a1
ae:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, dH)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto af
D:
	if bm != 7 {
		goto b
	}
	Fn25588(m, d)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dN)
	goto b
L:
	bC = av & 255
	if bC == 1 {
		goto a2
	}
	if bC == 2 {
		goto a3
	}
	bH = 0
a4:
	ab = bH
a5:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	eK = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eK
	Fn24834(m, em+4, c+24)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if bI == 0 {
		goto a6
	}
	eq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if eq != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if H == bJ {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H - bJ
	eL = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = eL
	Fn24834(m, ay+8, c+16)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	et = *(*int32)(unsafe.Add(a, uint32(es)+8))
	if et != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	Fn25588(m, d)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ev)
	goto b
E:
	au = bo - at
	goto F
G:
	H = au + at
	goto H
I:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bp != 1 {
		bt = bp
		goto M
	}
	goto b
J:
	bs = br
	goto K
f:
	if bt&255 == 2 {
		goto a7
	}
	aa = 0
a8:
	bB = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	Fn24939(m, d3)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	eC = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eC
	Fn24834(m, d7+4, c+8)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if ea != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	Fn25588(m, d)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ec)
	goto b
N:
	p = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	bA = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bA == Y {
		Z = p
		goto k
	}
	if p <= 0 {
		Z = p
		goto k
	}
	if bz < p {
		Z = p
		goto k
	}
	if p != 0 {
		goto a9
	}
ba:
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	Z = d1
k:
	d2 = Fn26974(m, Y, bz, Z, l3)
	a = m.M
	goto b
a9:
	base.MemoryCopy(m, Y, bA, p)
	goto ba
a7:
	aa = d
	goto a8
a2:
	eD = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = eG
	bD = c + 72
	bE = bD | 5
	bF = c + 82
	ed = m.G0
	e = ed - 48
	m.G0 = e
	bG = bD | 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = bG
	ee = Fn28022(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ee
	ef = Fn28022(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ef
	eg = Fn28022(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	eH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = eJ
	Fn25587(m, d, e+16, e+8, e, eh)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	m.G0 = e + 48
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ej != 0 {
		ab = d
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto b
a3:
	bH = d
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	Fn25588(m, d)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ep)
	goto b
}
func Fn25871(m *base.Module, l0 int32) int32 {
	a := m.M
	var a4, aj, c3, c4, a5, g, I, b, k, i, J, j, c5, c6, ak, c7 int32
	var c8, c9, K, da, db, a6, a7, dc, dd, de, al, df, dg, dh, L, di int32
	var dj, a8, a9, dk, dl, dm, am, dn, do, dp, N, dq, dr, ba, bb, ds int32
	var dt, du, an, dv, dw, dx, O, dy, dz, bc, bd, dA, dB, be, dC, bf int32
	var ao, c, ap, aq, ar, P, bg, A, bh, bi, dD, l, dE, dF, dG, dH int32
	var dI, Q, dJ, bj, dK, bk, bl, as, bm, bn, dL, at, bo, bp, dM, bq int32
	var dN, br, dO, R, dP, au, bs, B, q, av, bt, S, T, bu, bv, dQ int32
	var dR, dS, dT, bw, dU, dV, aw, dW, r, bx, by, dX, dY, dZ, d0, d1 int32
	var bz, bA, ax, d2, d3, bB, bC, d4, d5, ay, d6, d7, d8, d9, bD, ea int32
	var bE, az, d, aA, aB, aC, U, bF, C, bG, bH, eb, n, ec, ed, ee int32
	var ef, eg, V, eh, bI, ei, bJ, bK, aD, bL, bM, ej, aE, bN, bO, ek int32
	var bP, el, bQ, em, W, en, bR, bS, D, s, aF, bT, X, Y, bU, bV int32
	var eo, ep, eq, er, bW, es, et, aG, eu, t, bX, bY, ev, ew, ex, ey int32
	var ez, bZ, b0, aH, eA, eB, b1, b2, eC, eD, aI, eE, eF, eG, eH, b3 int32
	var b4, eI, b5, aJ, e, aK, aL, aM, Z, b6, E, b7, b8, eJ, o, eK int32
	var eL, eM, eN, eO, aa, eP, b9, eQ, ca, cb, aN, cc, cd, eR, aO, ce int32
	var cf, eS, cg, eT, ch, eU, ab, eV, aP, ci, F, u, aQ, cj, ac, ad int32
	var ck, cl, eW, eX, eY, eZ, cm, e0, e1, aR, e2, v, cn, co, e3, e4 int32
	var e5, e6, e7, cp, cq, aS, e8, e9, cr, cs, fa, fb, aT, fc, fd, fe int32
	var ff, ct, cu, fg, cv, aU, f, aV, aW, aX, ae, cw, G, cx, cy, fh int32
	var p, fi, fj, fk, fl, fm, af, fn, cz, fo, cA, cB, aY, cC, cD, fp int32
	var aZ, cE, cF, fq, cG, fr, cH, fs, ag, ft, cI, cJ, H, w, a0, cK int32
	var ah, ai, cL, cM, fu, fv, fw, fx, cN, fy, fz, a1, fA, x, cO, cP int32
	var fB, fC, fD, fE, fF, cQ, cR, a2, fG, fH, cS, cT, fI, fJ, a3, fK int32
	var fL, fM, fN, cU, y int32
	var h, fO, z, fP, fQ, fR, cV, fS, fT, cW, fU, fV, fW, cX, fX, fY int64
	var cY, fZ, f0, f1, cZ, f2, f3, c0, f4, f5, f6, c1, f7, f8, c2, f9 int64
	_, _, _, _ = d7, eF, fd, fL
	a4 = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(c4)+23)))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = a4
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = a4
	g = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	h = base.I64_extend_i32_s(g)
	fO = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	z = h - fO
	fP = int64(*(*int32)(unsafe.Add(a, uint32(l0)+140)))
	I = base.B2i32(0 <= z) & base.B2i32(z < fP)
	b = l0 + 112
	k = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i = k + 20
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	j = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)+16))
	if c5&4 != 0 {
		goto L
	}
	if a5 == 2 {
		goto M
	}
	if I == 0 {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	an = base.I32_wrap_i64(z)
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(du+an<<1))))
	if 56319 < uint32(dv) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = an
	O = an
N:
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if dy <= O {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(dz+O<<1))))
	if 55295 < uint32(bc) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = O + 1
	be = bc
O:
	dC = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bf = dC & 2
	ao = base.B2i32(int32(uint32(bf)>>1) == 0)
	c = be
	ap = bf
	aq = g
	ar = j
m:
	P = ao
	bg = ap
	A = aq
	bh = ar
P:
	if base.B2i32(c != -1) == 0 {
		goto Q
	}
	if P != 1 {
		goto R
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	l = *(*int32)(unsafe.Add(a, uint32(dD)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(c) <= 65535 {
		goto S
	}
	if base.B2i32(1114111 < uint32(c)) == 0 {
		goto T
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = dO - 1
c:
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	au = 1
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(dE+R<<(uint(au)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = dP + base.B2i32(uint32(J) <= uint32(bs))
	B = au
	q = bs
	av = au
n:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(i+bh+q<<1)+6)))
	S = j * bt
	T = i + S
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	switch bu {
	case 0:
		r = A
		goto d
	case 1:
		goto U
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aw = *(*int32)(unsafe.Add(a, uint32(dV+bu<<2)))
	if aw < 0 {
		r = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aw
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = dW
	return aw
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = y
	return y
o:
	fg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cv = fg & 2
	aU = base.B2i32(int32(uint32(cv)>>1) == 0)
	f = cu
	aV = cv
	aW = g
	aX = j
p:
	ae = aU
	cw = aV
	G = aW
	cx = aX
V:
	if base.B2i32(f != -1) == 0 {
		goto W
	}
	if ae != 1 {
		goto X
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	p = *(*int32)(unsafe.Add(a, uint32(fh)+24))
	fi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(f) <= 65535 {
		goto Y
	}
	if base.B2i32(1114111 < uint32(f)) == 0 {
		goto Z
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ag = fs - 1
e:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(fi+ag))))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = ft + base.B2i32(uint32(J) <= uint32(cI))
	cJ = 1
	H = cJ
	w = cI
	a0 = cJ
q:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+cx+w)+3)))
	ah = j * cK
	ai = i + ah
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	switch cL {
	case 0:
		x = G
		goto f
	case 1:
		goto aa
	default:
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	a1 = *(*int32)(unsafe.Add(a, uint32(fz+cL<<2)))
	if a1 < 0 {
		x = G
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = a1
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = fA
	return a1
r:
	eI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = eI & 2
	aJ = base.B2i32(int32(uint32(b5)>>1) == 0)
	e = b4
	aK = b5
	aL = g
	aM = j
s:
	Z = aJ
	b6 = aK
	E = aL
	b7 = aM
ab:
	if base.B2i32(e != -1) == 0 {
		goto ac
	}
	if Z != 1 {
		goto ad
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	o = *(*int32)(unsafe.Add(a, uint32(eJ)+24))
	eK = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(e) <= 65535 {
		goto ae
	}
	if base.B2i32(1114111 < uint32(e)) == 0 {
		goto af
	}
	eU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = eU - 1
g:
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	aP = 1
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(eK+ab<<(uint(aP)%32)))))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = eV + base.B2i32(uint32(J) <= uint32(ci))
	F = aP
	u = ci
	aQ = aP
t:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+b7+u)+3)))
	ac = j * cj
	ad = i + ac
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch ck {
	case 0:
		v = E
		goto h
	case 1:
		goto ag
	default:
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aR = *(*int32)(unsafe.Add(a, uint32(e1+ck<<2)))
	if aR < 0 {
		v = E
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aR
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = e2
	return aR
L:
	if a5 == 2 {
		goto ah
	}
	if I == 0 {
		goto u
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	al = base.I32_wrap_i64(z)
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de+al<<1))))
	if 56319 < uint32(df) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = al
	L = al
ai:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if di <= L {
		goto v
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(dj+L<<1))))
	if 55295 < uint32(a8) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = L + 1
	b4 = a8
	goto r
ah:
	if I == 0 {
		goto w
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ak = base.I32_wrap_i64(z)
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c6+ak<<1))))
	if 56319 < uint32(c7) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ak
	K = ak
aj:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if da <= K {
		goto x
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(db+K<<1))))
	if 55295 < uint32(a6) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = K + 1
	cu = a6
	goto o
w:
	Fn26986(m, b, h)
	a = m.M
	c8 = m.ExcPending
	if c8 == 0 {
		c9 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
		K = c9
		goto aj
	}
a:
	return 0
x:
	a7 = Fn26982(m, b)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if a7 != -1 {
		cu = a7
		goto o
	}
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(dd)
	return -1
u:
	Fn26986(m, b, h)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	L = dh
	goto ai
v:
	a9 = Fn26982(m, b)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	if a9 != -1 {
		b4 = a9
		goto r
	}
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(dl)
	return -1
y:
	ea = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bE = ea & 2
	az = base.B2i32(int32(uint32(bE)>>1) == 0)
	d = bD
	aA = bE
	aB = g
	aC = j
z:
	U = az
	bF = aA
	C = aB
	bG = aC
ak:
	if base.B2i32(d != -1) == 0 {
		goto al
	}
	if U != 1 {
		goto am
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	n = *(*int32)(unsafe.Add(a, uint32(eb)+24))
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(d) <= 65535 {
		goto an
	}
	if base.B2i32(1114111 < uint32(d)) == 0 {
		goto ao
	}
	em = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = em - 1
i:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ec+W))))
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = en + base.B2i32(uint32(J) <= uint32(bR))
	bS = 1
	D = bS
	s = bR
	aF = bS
A:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(i+bG+s<<1)+6)))
	X = j * bT
	Y = i + X
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	switch bU {
	case 0:
		t = C
		goto j
	case 1:
		goto ap
	default:
	}
	et = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	aG = *(*int32)(unsafe.Add(a, uint32(et+bU<<2)))
	if aG < 0 {
		t = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = aG
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = eu
	return aG
M:
	if I == 0 {
		goto B
	}
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	am = base.I32_wrap_i64(z)
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(dm+am<<1))))
	if 56319 < uint32(dn) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = am
	N = am
aq:
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if dq <= N {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(dr+N<<1))))
	if 55295 < uint32(ba) {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = N + 1
	bD = ba
	goto y
B:
	Fn26986(m, b, h)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	N = dp
	goto aq
C:
	bb = Fn26982(m, b)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if bb != -1 {
		bD = bb
		goto y
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(dt)
	return -1
k:
	Fn26986(m, b, h)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	O = dx
	goto N
l:
	bd = Fn26982(m, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	if bd != -1 {
		be = bd
		goto O
	}
	dB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(dB)
	return -1
ar:
	if ay != g {
		y = ay
		goto b
	}
	Fn26986(m, b, h)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn26982(m, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	fU = Fn26985(m, b)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	y = base.I32_wrap_i64(fU)
	goto b
D:
	goto ar
as:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if d2 <= ax {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(d3+ax<<1))))
	if 55295 < uint32(bB) {
		goto E
	}
	bC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ax + bC
	ao = bC
	c = bB
	ap = q
	aq = r
	ar = S
	goto m
Q:
	bi = 2
	if P == bi {
		ay = A
		goto D
	}
	B = bi
	q = 1
	av = 0
	goto n
R:
	B = P
	q = bg
	av = 0
	goto n
S:
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(dF+int32(uint32(c)>>6)<<1))))
	R = c&63 + dG
	goto c
T:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if dH <= c {
		goto at
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if dJ != 0 {
		goto au
	}
	bj = 2040
av:
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(Q+c>>14<<1+bj))))
	bk = int32(*(*int16)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>8)&62+dK<<1))))
	bl = bk & 65535
	as = int32(uint32(c) >> 4)
	bm = as & 31
	if 0 <= bk {
		goto aw
	}
	at = 1
	bo = 2
	bp = Q + bl&32767<<(uint(at)%32) + as&24<<(uint(at)%32) + int32(uint32(bm)>>(uint(bo)%32))&6
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	bq = as & 7 << (uint(at) % 32)
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bp+bq)+2)))
	br = dM<<(uint(bq+bo)%32)&196608 | dN
ax:
	R = br + c&15
	goto c
at:
	dI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = dI - 2
	goto c
au:
	bj = 128
	goto av
aw:
	bn = 1
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(Q+bm<<(uint(bn)%32)+bl<<(uint(bn)%32)))))
	br = dL
	goto ax
d:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if 2 <= uint32(bx) {
		goto ay
	}
az:
	if bt == 0 {
		ay = r
		goto D
	}
	if av == 0 {
		goto aA
	}
	goto as
U:
	if B != 0 {
		goto aB
	}
	bw = A
aC:
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = dU
	r = bw
	goto d
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bv <= dQ {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+40))
	fR = m.T0[dS].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cV = fR
aE:
	bw = base.I32_wrap_i64(cV)
	goto aC
aD:
	fQ = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cV = fQ + base.I64_extend_i32_u(bv)
	goto aE
ay:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if by <= dX {
		goto aF
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+40))
	fT = m.T0[dZ].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cW = fT
aG:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*uint32)(unsafe.Add(a, uint32(d1+bx<<2))) = uint32(cW)
	goto az
aF:
	fS = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cW = fS + base.I64_extend_i32_u(by)
	goto aG
aA:
	bz = 1
	if uint32(B) <= uint32(bz) {
		goto aH
	}
	bA = B
aI:
	P = bA
	bg = q
	A = r
	bh = S
	goto P
aH:
	bA = bz
	goto aI
E:
	d4 = Fn26982(m, b)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ao = 1
	c = d4
	ap = q
	aq = r
	ar = S
	goto m
aJ:
	if aI != g {
		y = aI
		goto b
	}
	Fn26986(m, b, h)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = Fn26982(m, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	fZ = Fn26985(m, b)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	b3 = base.I32_wrap_i64(fZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b3
	return b3
F:
	goto aJ
aK:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if eA <= aH {
		goto G
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(eB+aH<<1))))
	if 55295 < uint32(b1) {
		goto G
	}
	b2 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aH + b2
	az = b2
	d = b1
	aA = s
	aB = t
	aC = X
	goto z
al:
	bH = 2
	if U == bH {
		aI = C
		goto F
	}
	D = bH
	s = 1
	aF = 0
	goto A
am:
	D = U
	s = bF
	aF = 0
	goto A
an:
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(ed+int32(uint32(d)>>6)<<1))))
	W = d&63 + ee
	goto i
ao:
	ef = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ef <= d {
		goto aL
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(n)+22)))
	if eh != 0 {
		goto aM
	}
	bI = 2040
aN:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(V+d>>14<<1+bI))))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(V+int32(uint32(d)>>8)&62+ei<<1))))
	bK = bJ & 65535
	aD = int32(uint32(d) >> 4)
	bL = aD & 31
	if 0 <= bJ {
		goto aO
	}
	aE = 1
	bN = 2
	bO = V + bK&32767<<(uint(aE)%32) + aD&24<<(uint(aE)%32) + int32(uint32(bL)>>(uint(bN)%32))&6
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(bO))))
	bP = aD & 7 << (uint(aE) % 32)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(bO+bP)+2)))
	bQ = ek<<(uint(bP+bN)%32)&196608 | el
aP:
	W = bQ + d&15
	goto i
aL:
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	W = eg - 2
	goto i
aM:
	bI = 128
	goto aN
aO:
	bM = 1
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(V+bL<<(uint(bM)%32)+bK<<(uint(bM)%32)))))
	bQ = ej
	goto aP
j:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if 2 <= uint32(bX) {
		goto aQ
	}
aR:
	if bT == 0 {
		aI = t
		goto F
	}
	if aF == 0 {
		goto aS
	}
	goto aK
ap:
	if D != 0 {
		goto aT
	}
	bW = C
aU:
	es = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = es
	t = bW
	goto j
aT:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	eo = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bV <= eo {
		goto aV
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+40))
	fW = m.T0[eq].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cX = fW
aW:
	bW = base.I32_wrap_i64(cX)
	goto aU
aV:
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cX = fV + base.I64_extend_i32_u(bV)
	goto aW
aQ:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if bY <= ev {
		goto aX
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+40))
	fY = m.T0[ex].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	cY = fY
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*uint32)(unsafe.Add(a, uint32(ez+bX<<2))) = uint32(cY)
	goto aR
aX:
	fX = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cY = fX + base.I64_extend_i32_u(bY)
	goto aY
aS:
	bZ = 1
	if uint32(D) <= uint32(bZ) {
		goto aZ
	}
	b0 = D
a0:
	U = b0
	bF = s
	C = t
	bG = X
	goto ak
aZ:
	b0 = bZ
	goto a0
G:
	eC = Fn26982(m, b)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	az = 1
	d = eC
	aA = s
	aB = t
	aC = X
	goto z
a1:
	if aT != g {
		y = aT
		goto b
	}
	Fn26986(m, b, h)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = Fn26982(m, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	f4 = Fn26985(m, b)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	ct = base.I32_wrap_i64(f4)
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = ct
	return ct
H:
	goto a1
a2:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e8 <= aS {
		goto I
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(e9+aS<<1))))
	if 55295 < uint32(cr) {
		goto I
	}
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aS + cs
	aJ = cs
	e = cr
	aK = u
	aL = v
	aM = ac
	goto s
ac:
	b8 = 2
	if Z == b8 {
		aT = E
		goto H
	}
	F = b8
	u = 1
	aQ = 0
	goto t
ad:
	F = Z
	u = b6
	aQ = 0
	goto t
ae:
	eL = *(*int32)(unsafe.Add(a, uint32(o)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+int32(uint32(e)>>6)<<1))))
	ab = e&63 + eM
	goto g
af:
	eN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if eN <= e {
		goto a3
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+22)))
	if eP != 0 {
		goto a4
	}
	b9 = 2040
a5:
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(aa+e>>14<<1+b9))))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(aa+int32(uint32(e)>>8)&62+eQ<<1))))
	cb = ca & 65535
	aN = int32(uint32(e) >> 4)
	cc = aN & 31
	if 0 <= ca {
		goto a6
	}
	aO = 1
	ce = 2
	cf = aa + cb&32767<<(uint(aO)%32) + aN&24<<(uint(aO)%32) + int32(uint32(cc)>>(uint(ce)%32))&6
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	cg = aN & 7 << (uint(aO) % 32)
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(cf+cg)+2)))
	ch = eS<<(uint(cg+ce)%32)&196608 | eT
a7:
	ab = ch + e&15
	goto g
a3:
	eO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ab = eO - 2
	goto g
a4:
	b9 = 128
	goto a5
a6:
	cd = 1
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(aa+cc<<(uint(cd)%32)+cb<<(uint(cd)%32)))))
	ch = eR
	goto a7
h:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if 2 <= uint32(cn) {
		goto a8
	}
a9:
	if cj == 0 {
		aT = v
		goto H
	}
	if aQ == 0 {
		goto ba
	}
	goto a2
ag:
	if F != 0 {
		goto bb
	}
	cm = E
bc:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = e0
	v = cm
	goto h
bb:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if cl <= eW {
		goto bd
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+40))
	f1 = m.T0[eY].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cZ = f1
be:
	cm = base.I32_wrap_i64(cZ)
	goto bc
bd:
	f0 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	cZ = f0 + base.I64_extend_i32_u(cl)
	goto be
a8:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if co <= e3 {
		goto bf
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+40))
	f3 = m.T0[e5].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	c0 = f3
bg:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*uint32)(unsafe.Add(a, uint32(e7+cn<<2))) = uint32(c0)
	goto a9
bf:
	f2 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	c0 = f2 + base.I64_extend_i32_u(co)
	goto bg
ba:
	cp = 1
	if uint32(F) <= uint32(cp) {
		goto bh
	}
	cq = F
bi:
	Z = cq
	b6 = u
	E = v
	b7 = ac
	goto ab
bh:
	cq = cp
	goto bi
I:
	fa = Fn26982(m, b)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aJ = 1
	e = fa
	aK = u
	aL = v
	aM = ac
	goto s
bj:
	if a3 != g {
		y = a3
		goto b
	}
	Fn26986(m, b, h)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = Fn26982(m, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	f9 = Fn26985(m, b)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = 0
	cU = base.I32_wrap_i64(f9)
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = cU
	return cU
J:
	goto bj
bk:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if fG <= a2 {
		goto K
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(fH+a2<<1))))
	if 55295 < uint32(cS) {
		goto K
	}
	cT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = a2 + cT
	aU = cT
	f = cS
	aV = w
	aW = x
	aX = ah
	goto p
W:
	cy = 2
	if ae == cy {
		a3 = G
		goto J
	}
	H = cy
	w = 1
	a0 = 0
	goto q
X:
	H = ae
	w = cw
	a0 = 0
	goto q
Y:
	fj = *(*int32)(unsafe.Add(a, uint32(p)))
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(fj+int32(uint32(f)>>6)<<1))))
	ag = f&63 + fk
	goto e
Z:
	fl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if fl <= f {
		goto bl
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if fn != 0 {
		goto bm
	}
	cz = 2040
bn:
	fo = int32(*(*uint16)(unsafe.Add(a, uint32(af+f>>14<<1+cz))))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(af+int32(uint32(f)>>8)&62+fo<<1))))
	cB = cA & 65535
	aY = int32(uint32(f) >> 4)
	cC = aY & 31
	if 0 <= cA {
		goto bo
	}
	aZ = 1
	cE = 2
	cF = af + cB&32767<<(uint(aZ)%32) + aY&24<<(uint(aZ)%32) + int32(uint32(cC)>>(uint(cE)%32))&6
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	cG = aY & 7 << (uint(aZ) % 32)
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(cF+cG)+2)))
	cH = fq<<(uint(cG+cE)%32)&196608 | fr
bp:
	ag = cH + f&15
	goto e
bl:
	fm = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ag = fm - 2
	goto e
bm:
	cz = 128
	goto bn
bo:
	cD = 1
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(af+cC<<(uint(cD)%32)+cB<<(uint(cD)%32)))))
	cH = fp
	goto bp
f:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	if 2 <= uint32(cO) {
		goto bq
	}
br:
	if cK == 0 {
		a3 = x
		goto J
	}
	if a0 == 0 {
		goto bs
	}
	goto bk
aa:
	if H != 0 {
		goto bt
	}
	cN = G
bu:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = fy
	x = cN
	goto f
bt:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if cM <= fu {
		goto bv
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+40))
	f6 = m.T0[fw].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c1 = f6
bw:
	cN = base.I32_wrap_i64(c1)
	goto bu
bv:
	f5 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	c1 = f5 + base.I64_extend_i32_u(cM)
	goto bw
bq:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if cP <= fB {
		goto bx
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+40))
	f8 = m.T0[fD].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	c2 = f8
by:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*uint32)(unsafe.Add(a, uint32(fF+cO<<2))) = uint32(c2)
	goto br
bx:
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	c2 = f7 + base.I64_extend_i32_u(cP)
	goto by
bs:
	cQ = 1
	if uint32(H) <= uint32(cQ) {
		goto bz
	}
	cR = H
bA:
	ae = cR
	cw = w
	G = x
	cx = ah
	goto V
bz:
	cR = cQ
	goto bA
K:
	fI = Fn26982(m, b)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	aU = 1
	f = fI
	aV = w
	aW = x
	aX = ah
	goto p
}
func Fn27472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var c, g, hP, l, br, hQ, d, E, hR, hS, hT, hU, cV, hV, cW, hW int32
	var hX, hY, hZ, bs, cX, bt, h0, cY, cZ, bu, h, bv, h1, h2, c0, c1 int32
	var c2, c3, c4, bw, bx, b, c5, j, h3, c6, by, bz, h4, bA, bB, h5 int32
	var h6, c7, h7, h8, c8, h9, c9, ia, da, bC, db, ib, ic, id, ie, dc int32
	var ig, ih, ii, dd, bD, F, ij, de, df, as, bE, dg, G, bF, dh, ik int32
	var il, di, im, dj, in, dk, bG, H, io, dl, dm, at, bH, dn, I, bI int32
	var do, ip, iq, dp, ir, dq, is, dr, bJ, J, it, ds, dt, au, bK, du int32
	var K, bL, dv, iu, iv, dw, iw, dx, ix, dy, bM, L, iy, dz, dA, av int32
	var bN, dB, N, bO, dC, iz, iA, dD, iB, dE, dF, bP, O, iC, dG, dH int32
	var aw, bQ, dI, P, bR, dJ, iD, iE, dK, iF, dL, dM, bS, Q, iG, dN int32
	var dO, ax, bT, dP, R, bU, dQ, iH, iI, dR, iJ, dS, dT, iK, dU, bV int32
	var S, iL, dV, dW, ay, bW, dX, T, bX, dY, iM, iN, dZ, iO, d0, d1 int32
	var d2, bY, U, iP, d3, d4, az, bZ, d5, V, b0, d6, iQ, iR, d7, iS int32
	var d8, iT, iU, d9, aA, iV, n, ea, eb, o, iW, aB, iX, iY, iZ, b1 int32
	var ec, b2, ed, i0, i1, ee, ef, eg, i2, eh, b3, W, i3, ei, ej, aC int32
	var b4, ek, X, b5, el, i4, i5, em, i6, en, eo, ep, b6, Y, i7, eq int32
	var er, aD, b7, es, Z, b8, et, i8, i9, eu, ja, ev, ew, jb, ex, b9 int32
	var aa, jc, ey, ez, aE, ca, eA, ab, cb, eB, jd, je, eC, jf, eD, eE int32
	var eF, cc, ac, jg, eG, eH, aF, cd, eI, ad, ce, eJ, jh, ji, eK, jj int32
	var eL, jk, jl, eM, aG, jm, p, eN, eO, q, jn, aH, jo, jp, jq, cf int32
	var eP, cg, eQ, jr, js, eR, eS, eT, jt, eU, ch, ae, ju, eV, eW, aI int32
	var ci, eX, af, cj, eY, jv, jw, eZ, jx, e0, e1, e2, ck, ag, jy, e3 int32
	var e4, aJ, cl, e5, ah, cm, e6, jz, jA, e7, jB, e8, jC, jD, jE, ai int32
	var r, jF, aK, jG, jH, jI, e9, fa, jJ, fb, aL, cn, jK, jL, jM, jN int32
	var aM, aN, fc, aO, fd, fe, ff, fg, jO, jP, jQ, jR, aP, aQ, aR, fh int32
	var fi, jS, jT, aj, s, jU, aS, jV, jW, jX, fj, jY, ak, t, jZ, aT int32
	var j0, j1, j2, fk, aU, co, j3, cp, fl, j4, e, al, fm, j5, fn, cq int32
	var fo, fp, j6, fq, cr, fr, fs, j7, ft, cs, fu, fv, j8, fw, ct, fx int32
	var j9, fy, ka, am, kb, k, cu, kc, fz, fA, fB, fC, cv, fD, aV, fE int32
	var an, aW, fF, fG, fH, fI, fJ, fK, fL, fM, cw, kd, ke, kf, kg, ao int32
	var u, kh, aX, ki, kj, kk, fN, kl, ap, v, km, aY, kn, ko, kp, fO int32
	var kq, fP, kr, ks, fQ, kt, fR, ku, fS, cx, fT, aq, kv, w, fU, fV int32
	var x, kw, aZ, kx, ky, kz, cy, fW, cz, fX, kA, kB, fY, fZ, cA, kC int32
	var f, kD, f0, f1, kE, kF, kG, kH, f2, kI, f3, kJ, kK, kL, kM, cB int32
	var f4, cC, kN, f5, f6, cD, i, kO, kP, f7, a0, f8, f9, ga, gb, kQ int32
	var a1, gc, cE, gd, cF, cG, ge, kR, a2, gf, kS, gg, a3, gh, gi, gj int32
	var gk, kT, a4, gl, cH, gm, cI, cJ, gn, kU, a5, gp, kV, gq, a6, gr int32
	var gs, gt, gu, kW, a7, gv, cK, gw, cL, cM, gx, kX, a8, gy, kY, gz int32
	var a9, gA, gB, gC, gD, kZ, gE, cN, gF, k0, k1, k2, k3, gG, gH, gI int32
	var k4, gJ, k5, k6, k7, k8, gK, ar, k9, y, gL, gM, z, la, ba, lb int32
	var lc, ld, cO, gN, cP, gO, le, lf, gP, gQ, lg, A, gR, gS, B, lh int32
	var bb, li, lj, lk, cQ, gT, cR, gU, ll, lm, gV, gW, ln, C, gX, gY int32
	var D, lo, bc, lp, lq, lr, cS, gZ, cT, g0, ls, lt, g1, g2, cU, g3 int32
	var g4, bd, g5, g6, lu, g7, be, g8, g9, lv, ha, bf, hb, hc, lw, hd int64
	var bg, he, hf, lx, hg, bh, hh, hi, ly, hj, bi, hk, hl, lz, hm, bj int64
	var hn, ho, lA, hp, hq, bk, hr, hs, lB, ht, bl, hu, hv, lC, hw, hx int64
	var bm, hy, hz, lD, hA, bn, hB, hC, lE, hD, hE, bo, hF, hG, lF, hH int64
	var bp, hI, hJ, lG, hK, hL, bq, hM, hN, lH, hO, lI, lJ, lK, lL, lM int64
	var lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, ma, mb, mc int64
	var md, me, mf, mg, mh, mi int64
	_, _ = ig, jC
	c = m.G0
	g = c + -64
	m.G0 = g
	if l7 != 0 {
		goto K
	}
L:
	l = Fn28044(m, l8)
	a = m.M
	if l == 0 {
		goto M
	}
	g4 = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = g4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = g4
	br = 0
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = br
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l0
	hQ = m.G0
	d = hQ - 48
	m.G0 = d
	E = c + -60
	if E == br {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(E)))
	if hR == 0 {
		goto O
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	if uint32(hS) < 16 {
		goto P
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if hT != 0 {
		goto k
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if hU == 0 {
		goto k
	}
	h = -18
a:
	if h != 0 {
		aq = h
		goto h
	}
	if uint32(l11-3) < 4294967294 {
		aq = -26
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l11
	bv = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bv
	h1 = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = h2
	c0 = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	c1 = bv << 3
	if uint32(c1) < uint32(c0) {
		goto Q
	}
	c2 = c1
R:
	c3 = 2
	c4 = bv << (uint(c3) % 32)
	bw = base.I32_div_u_s(c2, c4)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bw << (uint(c3) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c4 * bw
	bx = m.G0
	b = (bx - 1152) & -64
	m.G0 = b
	c5 = -25
	j = d + 4
	if j == 0 {
		aU = c5
		goto f
	}
	if E == 0 {
		aU = c5
		goto f
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c6 = Fn28044(m, h3<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c6
	if c6 == 0 {
		aU = -22
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if by == 0 {
		goto i
	}
	bz = by << 10
	h4 = base.I32_div_u_s(bz, by)
	if h4 != 1024 {
		goto i
	}
	bA = Fn28044(m, 12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(bA))) = 0
	bB = Fn28044(m, bz|63)
	a = m.M
	if bB != 0 {
		goto S
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn28045(m, h5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
i:
	h6 = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if h6&4 == 0 {
		goto l
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if c7 != 0 {
		goto T
	}
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if c8 == 0 {
		goto l
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn27550(m, c8, h9<<3)
	a = m.M
l:
	c9 = d + 8
	ia = *(*int32)(unsafe.Add(a, uint32(c9)))
	Fn28045(m, ia)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC == da {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(bC)))
	if db == 0 {
		goto m
	}
	Fn28045(m, db)
	a = m.M
m:
	Fn28045(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.G0 = bx
	co = -22
V:
	if co != 0 {
		aq = co
		goto h
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j3 != 0 {
		goto W
	}
X:
	am = d + 4
	kb = m.G0
	k = kb - 2048
	m.G0 = k
	if E == 0 {
		goto n
	}
	if am == 0 {
		goto n
	}
	cu = 1024
	kc = *(*int32)(unsafe.Add(a, uint32(am)))
	fz = *(*int32)(unsafe.Add(a, uint32(kc+4)))
	fA = *(*int32)(unsafe.Add(a, uint32(d+28)))
	fB = fA << 10
	base.MemoryCopy(m, k+cu, fz+fB-cu, cu)
	fC = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if 2 <= uint32(fC) {
		goto Y
	}
Z:
	cw = 1024
	base.MemoryCopy(m, k, k+cw, cw)
	kd = *(*int32)(unsafe.Add(a, uint32(E)))
	ke = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	Fn27465(m, kd, ke, k, cw)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto d
	}
	kg = m.G0
	ao = kg - 16
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = k + 1024
	u = 0
aa:
	kh = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(kh+u))) = uint8(aX)
	ki = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(ki+u+1))) = uint8(aX)
	kj = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(kj+u+2))) = uint8(aX)
	kk = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*uint8)(unsafe.Add(a, uint32(kk+u+3))) = uint8(aX)
	fN = u + 4
	if 1024 != fN {
		u = fN
		goto aa
	}
	kl = m.G0
	ap = kl - 16
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = k
	v = 0
ab:
	km = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(km+v))) = uint8(aY)
	kn = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(kn+v+1))) = uint8(aY)
	ko = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(ko+v+2))) = uint8(aY)
	kp = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*uint8)(unsafe.Add(a, uint32(kp+v+3))) = uint8(aY)
	fO = v + 4
	if 1024 != fO {
		v = fO
		goto ab
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if kq&4 == 0 {
		goto o
	}
	fP = *(*int32)(unsafe.Add(a, uint32(am)))
	if fP != 0 {
		goto ac
	}
ad:
	fQ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if fQ == 0 {
		goto o
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn27550(m, fQ, kt<<3)
	a = m.M
o:
	fR = d + 8
	ku = *(*int32)(unsafe.Add(a, uint32(fR)))
	Fn28045(m, ku)
	a = m.M
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	cx = *(*int32)(unsafe.Add(a, uint32(am)))
	if cx == fS {
		goto p
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fT == 0 {
		goto p
	}
	Fn28045(m, fT)
	a = m.M
p:
	Fn28045(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
n:
	m.G0 = k + 2048
	aq = 0
h:
	m.G0 = d + 48
	if aq != 0 {
		goto ae
	}
	if l9 == 0 {
		goto j
	}
	if l10 == 0 {
		goto j
	}
	cA = c + -60
	kC = m.G0
	f = kC - 32
	m.G0 = f
	switch l11 - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
		ar = -31
	}
g:
	m.G0 = f + 32
	if ar == 0 {
		goto j
	}
	k9 = m.G0
	y = k9 - 16
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	if l8 == 0 {
		goto q
	}
	gL = l8 & 3
	gM = 0
	if 4 <= uint32(l8) {
		goto ah
	}
	gN = gM
ai:
	cP = gN
	gO = gL
aj:
	le = *(*int32)(unsafe.Add(a, uint32(y)+12))
	lf = 0
	*(*uint8)(unsafe.Add(a, uint32(le+cP))) = uint8(lf)
	gP = 1
	gQ = gO - gP
	if gQ != 0 {
		cP = cP + gP
		gO = gQ
		goto aj
	}
q:
	lg = m.G0
	A = lg - 16
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l9
	if l10 == 0 {
		goto r
	}
	gR = l10 & 3
	gS = 0
	if 4 <= uint32(l10) {
		goto ak
	}
	gT = gS
al:
	cR = gT
	gU = gR
am:
	ll = *(*int32)(unsafe.Add(a, uint32(A)+12))
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(ll+cR))) = uint8(lm)
	gV = 1
	gW = gU - gV
	if gW != 0 {
		cR = cR + gV
		gU = gW
		goto am
	}
r:
	cU = -31
s:
	Fn28045(m, l)
	a = m.M
	g3 = cU
an:
	m.G0 = g - -64
	return g3
K:
	Fn27541(m, l7, l8)
	a = m.M
	hP = m.ExcPending
	if hP == 0 {
		goto L
	}
d:
	return 0
M:
	g3 = -22
	goto an
N:
	h = -25
	goto a
O:
	h = -1
	goto a
P:
	h = -2
	goto a
k:
	cV = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	hV = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if hV == 0 {
		goto ao
	}
	if uint32(cV) < 8 {
		goto ap
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if hW != 0 {
		goto t
	}
	hX = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	if hX == 0 {
		goto t
	}
	h = -20
	goto a
ao:
	if cV != 0 {
		goto aq
	}
	cW = -6
ar:
	h = cW
	goto a
aq:
	cW = -19
	goto ar
ap:
	h = -6
	goto a
t:
	hY = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if hY != 0 {
		goto as
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c+-24)))
	if hZ != 0 {
		h = -21
		goto a
	}
as:
	bs = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	if bs == 0 {
		goto at
	}
	if 16777215 < uint32(bs) {
		goto au
	}
	cX = -14
	bt = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if uint32(bt) < 8 {
		bu = cX
		goto u
	}
	if 2097152 < uint32(bt) {
		goto av
	}
	if uint32(bt) < uint32(bs<<3) {
		bu = cX
		goto u
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	if h0 == 0 {
		goto aw
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if cY == 0 {
		goto ax
	}
	if 16777215 < uint32(cY) {
		goto ay
	}
	cZ = 0
az:
	bu = cZ
u:
	h = bu
	goto a
at:
	h = -16
	goto a
au:
	h = -17
	goto a
av:
	h = -15
	goto a
aw:
	h = -12
	goto a
ax:
	h = -28
	goto a
ay:
	cZ = -29
	goto az
Q:
	c2 = c0
	goto R
f:
	m.G0 = bx
	co = aU
	goto V
S:
	ib = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = bB
	ic = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(ic+4))) = (bB + 63) & -64
	id = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(id+8))) = bz
	ie = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dc = 0
	ig = Fn27418(m, b+128, dc, dc, 64)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ii
	dd = b + 128
	bD = b + 224
	F = b + 480
	ij = *(*int32)(unsafe.Add(a, uint32(F)))
	de = dd - -64
	df = b + 200
	as = b + 124
	bd = 4
	bE = ij
aA:
	dg = bD + bE
	G = 256 - bE
	g5 = base.I64_extend_i32_u(G)
	if uint64(bd) <= uint64(g5) {
		goto aB
	}
	if G != 0 {
		goto aC
	}
aD:
	il = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = il + G
	g6 = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(de))) = g6 + 128
	lu = *(*int64)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(df))) = lu + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(g6)))
	Fn27415(m, dd, bD)
	a = m.M
	di = 128
	base.MemoryCopy(m, bD, b+352, di)
	im = *(*int32)(unsafe.Add(a, uint32(F)))
	dj = im - di
	*(*int32)(unsafe.Add(a, uint32(F))) = dj
	g7 = bd - g5
	if g7 != 0 {
		as = as + G
		bd = g7
		bE = dj
		goto aA
	}
aE:
	in = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = in
	dk = b + 128
	bG = b + 224
	H = b + 480
	io = *(*int32)(unsafe.Add(a, uint32(H)))
	dl = dk - -64
	dm = b + 200
	at = b + 124
	be = 4
	bH = io
aF:
	dn = bG + bH
	I = 256 - bH
	g8 = base.I64_extend_i32_u(I)
	if uint64(be) <= uint64(g8) {
		goto aG
	}
	if I != 0 {
		goto aH
	}
aI:
	iq = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = iq + I
	g9 = *(*int64)(unsafe.Add(a, uint32(dl)))
	*(*int64)(unsafe.Add(a, uint32(dl))) = g9 + 128
	lv = *(*int64)(unsafe.Add(a, uint32(dm)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = lv + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(g9)))
	Fn27415(m, dk, bG)
	a = m.M
	dp = 128
	base.MemoryCopy(m, bG, b+352, dp)
	ir = *(*int32)(unsafe.Add(a, uint32(H)))
	dq = ir - dp
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	ha = be - g8
	if ha != 0 {
		at = at + I
		be = ha
		bH = dq
		goto aF
	}
aJ:
	is = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = is
	dr = b + 128
	bJ = b + 224
	J = b + 480
	it = *(*int32)(unsafe.Add(a, uint32(J)))
	ds = dr - -64
	dt = b + 200
	au = b + 124
	bf = 4
	bK = it
aK:
	du = bJ + bK
	K = 256 - bK
	hb = base.I64_extend_i32_u(K)
	if uint64(bf) <= uint64(hb) {
		goto aL
	}
	if K != 0 {
		goto aM
	}
aN:
	iv = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = iv + K
	hc = *(*int64)(unsafe.Add(a, uint32(ds)))
	*(*int64)(unsafe.Add(a, uint32(ds))) = hc + 128
	lw = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = lw + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hc)))
	Fn27415(m, dr, bJ)
	a = m.M
	dw = 128
	base.MemoryCopy(m, bJ, b+352, dw)
	iw = *(*int32)(unsafe.Add(a, uint32(J)))
	dx = iw - dw
	*(*int32)(unsafe.Add(a, uint32(J))) = dx
	hd = bf - hb
	if hd != 0 {
		au = au + K
		bf = hd
		bK = dx
		goto aK
	}
aO:
	ix = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ix
	dy = b + 128
	bM = b + 224
	L = b + 480
	iy = *(*int32)(unsafe.Add(a, uint32(L)))
	dz = dy - -64
	dA = b + 200
	av = b + 124
	bg = 4
	bN = iy
aP:
	dB = bM + bN
	N = 256 - bN
	he = base.I64_extend_i32_u(N)
	if uint64(bg) <= uint64(he) {
		goto aQ
	}
	if N != 0 {
		goto aR
	}
aS:
	iA = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = iA + N
	hf = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(dz))) = hf + 128
	lx = *(*int64)(unsafe.Add(a, uint32(dA)))
	*(*int64)(unsafe.Add(a, uint32(dA))) = lx + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hf)))
	Fn27415(m, dy, bM)
	a = m.M
	dD = 128
	base.MemoryCopy(m, bM, b+352, dD)
	iB = *(*int32)(unsafe.Add(a, uint32(L)))
	dE = iB - dD
	*(*int32)(unsafe.Add(a, uint32(L))) = dE
	hg = bg - he
	if hg != 0 {
		av = av + N
		bg = hg
		bN = dE
		goto aP
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 19
	dF = b + 128
	bP = b + 224
	O = b + 480
	iC = *(*int32)(unsafe.Add(a, uint32(O)))
	dG = dF - -64
	dH = b + 200
	aw = b + 124
	bh = 4
	bQ = iC
aU:
	dI = bP + bQ
	P = 256 - bQ
	hh = base.I64_extend_i32_u(P)
	if uint64(bh) <= uint64(hh) {
		goto aV
	}
	if P != 0 {
		goto aW
	}
aX:
	iE = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = iE + P
	hi = *(*int64)(unsafe.Add(a, uint32(dG)))
	*(*int64)(unsafe.Add(a, uint32(dG))) = hi + 128
	ly = *(*int64)(unsafe.Add(a, uint32(dH)))
	*(*int64)(unsafe.Add(a, uint32(dH))) = ly + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hi)))
	Fn27415(m, dF, bP)
	a = m.M
	dK = 128
	base.MemoryCopy(m, bP, b+352, dK)
	iF = *(*int32)(unsafe.Add(a, uint32(O)))
	dL = iF - dK
	*(*int32)(unsafe.Add(a, uint32(O))) = dL
	hj = bh - hh
	if hj != 0 {
		aw = aw + P
		bh = hj
		bQ = dL
		goto aU
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ie
	dM = b + 128
	bS = b + 224
	Q = b + 480
	iG = *(*int32)(unsafe.Add(a, uint32(Q)))
	dN = dM - -64
	dO = b + 200
	ax = b + 124
	bi = 4
	bT = iG
aZ:
	dP = bS + bT
	R = 256 - bT
	hk = base.I64_extend_i32_u(R)
	if uint64(bi) <= uint64(hk) {
		goto a0
	}
	if R != 0 {
		goto a1
	}
a2:
	iI = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = iI + R
	hl = *(*int64)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dN))) = hl + 128
	lz = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(dO))) = lz + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hl)))
	Fn27415(m, dM, bS)
	a = m.M
	dR = 128
	base.MemoryCopy(m, bS, b+352, dR)
	iJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	dS = iJ - dR
	*(*int32)(unsafe.Add(a, uint32(Q))) = dS
	hm = bi - hk
	if hm != 0 {
		ax = ax + R
		bi = hm
		bT = dS
		goto aZ
	}
a3:
	dT = c + -48
	iK = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iK
	dU = b + 128
	bV = b + 224
	S = b + 480
	iL = *(*int32)(unsafe.Add(a, uint32(S)))
	dV = dU - -64
	dW = b + 200
	ay = b + 124
	bj = 4
	bW = iL
a4:
	dX = bV + bW
	T = 256 - bW
	hn = base.I64_extend_i32_u(T)
	if uint64(bj) <= uint64(hn) {
		goto a5
	}
	if T != 0 {
		goto a6
	}
a7:
	iN = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = iN + T
	ho = *(*int64)(unsafe.Add(a, uint32(dV)))
	*(*int64)(unsafe.Add(a, uint32(dV))) = ho + 128
	lA = *(*int64)(unsafe.Add(a, uint32(dW)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = lA + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(ho)))
	Fn27415(m, dU, bV)
	a = m.M
	dZ = 128
	base.MemoryCopy(m, bV, b+352, dZ)
	iO = *(*int32)(unsafe.Add(a, uint32(S)))
	d0 = iO - dZ
	*(*int32)(unsafe.Add(a, uint32(S))) = d0
	hp = bj - hn
	if hp != 0 {
		ay = ay + T
		bj = hp
		bW = d0
		goto a4
	}
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if d1 == 0 {
		goto v
	}
	d2 = b + 128
	hq = int64(*(*uint32)(unsafe.Add(a, uint32(dT))))
	if hq != 0 {
		goto a9
	}
w:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if iT&1 == 0 {
		goto v
	}
	iU = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	d9 = c + -48
	aA = *(*int32)(unsafe.Add(a, uint32(d9)))
	iV = m.G0
	n = iV - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = iU
	if aA == 0 {
		goto x
	}
	ea = aA & 3
	eb = 0
	if 4 <= uint32(aA) {
		goto ba
	}
	ec = eb
bb:
	b2 = ec
	ed = ea
bc:
	i0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	i1 = 0
	*(*uint8)(unsafe.Add(a, uint32(i0+b2))) = uint8(i1)
	ee = 1
	ef = ed - ee
	if ef != 0 {
		b2 = b2 + ee
		ed = ef
		goto bc
	}
x:
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
v:
	eg = c + -40
	i2 = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i2
	eh = b + 128
	b3 = b + 224
	W = b + 480
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	ei = eh - -64
	ej = b + 200
	aC = b + 124
	bl = 4
	b4 = i3
bd:
	ek = b3 + b4
	X = 256 - b4
	hu = base.I64_extend_i32_u(X)
	if uint64(bl) <= uint64(hu) {
		goto be
	}
	if X != 0 {
		goto bf
	}
bg:
	i5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i5 + X
	hv = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(ei))) = hv + 128
	lC = *(*int64)(unsafe.Add(a, uint32(ej)))
	*(*int64)(unsafe.Add(a, uint32(ej))) = lC + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hv)))
	Fn27415(m, eh, b3)
	a = m.M
	em = 128
	base.MemoryCopy(m, b3, b+352, em)
	i6 = *(*int32)(unsafe.Add(a, uint32(W)))
	en = i6 - em
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	hw = bl - hu
	if hw != 0 {
		aC = aC + X
		bl = hw
		b4 = en
		goto bd
	}
bh:
	eo = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if eo != 0 {
		goto bi
	}
bj:
	ew = c + -32
	jb = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jb
	ex = b + 128
	b9 = b + 224
	aa = b + 480
	jc = *(*int32)(unsafe.Add(a, uint32(aa)))
	ey = ex - -64
	ez = b + 200
	aE = b + 124
	bn = 4
	ca = jc
bk:
	eA = b9 + ca
	ab = 256 - ca
	hB = base.I64_extend_i32_u(ab)
	if uint64(bn) <= uint64(hB) {
		goto bl
	}
	if ab != 0 {
		goto bm
	}
bn:
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = je + ab
	hC = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(ey))) = hC + 128
	lE = *(*int64)(unsafe.Add(a, uint32(ez)))
	*(*int64)(unsafe.Add(a, uint32(ez))) = lE + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hC)))
	Fn27415(m, ex, b9)
	a = m.M
	eC = 128
	base.MemoryCopy(m, b9, b+352, eC)
	jf = *(*int32)(unsafe.Add(a, uint32(aa)))
	eD = jf - eC
	*(*int32)(unsafe.Add(a, uint32(aa))) = eD
	hD = bn - hB
	if hD != 0 {
		aE = aE + ab
		bn = hD
		ca = eD
		goto bk
	}
bo:
	eE = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if eE == 0 {
		goto y
	}
	eF = b + 128
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(ew))))
	if hE != 0 {
		goto bp
	}
z:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if jk&2 == 0 {
		goto y
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	eM = c + -32
	aG = *(*int32)(unsafe.Add(a, uint32(eM)))
	jm = m.G0
	p = jm - 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = jl
	if aG == 0 {
		goto A
	}
	eN = aG & 3
	eO = 0
	if 4 <= uint32(aG) {
		goto bq
	}
	eP = eO
br:
	cg = eP
	eQ = eN
bs:
	jr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	js = 0
	*(*uint8)(unsafe.Add(a, uint32(jr+cg))) = uint8(js)
	eR = 1
	eS = eQ - eR
	if eS != 0 {
		cg = cg + eR
		eQ = eS
		goto bs
	}
A:
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
y:
	eT = c + -24
	jt = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jt
	eU = b + 128
	ch = b + 224
	ae = b + 480
	ju = *(*int32)(unsafe.Add(a, uint32(ae)))
	eV = eU - -64
	eW = b + 200
	aI = b + 124
	bp = 4
	ci = ju
bt:
	eX = ch + ci
	af = 256 - ci
	hI = base.I64_extend_i32_u(af)
	if uint64(bp) <= uint64(hI) {
		goto bu
	}
	if af != 0 {
		goto bv
	}
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = jw + af
	hJ = *(*int64)(unsafe.Add(a, uint32(eV)))
	*(*int64)(unsafe.Add(a, uint32(eV))) = hJ + 128
	lG = *(*int64)(unsafe.Add(a, uint32(eW)))
	*(*int64)(unsafe.Add(a, uint32(eW))) = lG + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hJ)))
	Fn27415(m, eU, ch)
	a = m.M
	eZ = 128
	base.MemoryCopy(m, ch, b+352, eZ)
	jx = *(*int32)(unsafe.Add(a, uint32(ae)))
	e0 = jx - eZ
	*(*int32)(unsafe.Add(a, uint32(ae))) = e0
	hK = bp - hI
	if hK != 0 {
		aI = aI + af
		bp = hK
		ci = e0
		goto bt
	}
bx:
	e1 = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if e1 != 0 {
		goto by
	}
bz:
	jC = Fn27420(m, b+128, b+48, 64)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto d
	}
	jE = m.G0
	ai = jE - 16
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b + 112
	r = 0
bA:
	jF = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(jF+r))) = uint8(aK)
	jG = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jG+r+1))) = uint8(aK)
	jH = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jH+r+2))) = uint8(aK)
	jI = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*uint8)(unsafe.Add(a, uint32(jI+r+3))) = uint8(aK)
	e9 = r + 4
	if 8 != e9 {
		r = e9
		goto bA
	}
	fa = d + 32
	jJ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if jJ != 0 {
		goto bB
	}
bC:
	jT = m.G0
	aj = jT - 16
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b + 128
	s = 0
bD:
	jU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(jU+s))) = uint8(aS)
	jV = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jV+s+1))) = uint8(aS)
	jW = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jW+s+2))) = uint8(aS)
	jX = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*uint8)(unsafe.Add(a, uint32(jX+s+3))) = uint8(aS)
	fj = s + 4
	if 1024 != fj {
		s = fj
		goto bD
	}
	jY = m.G0
	ak = jY - 16
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = b + 48
	t = 0
bE:
	jZ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(jZ+t))) = uint8(aT)
	j0 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j0+t+1))) = uint8(aT)
	j1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j1+t+2))) = uint8(aT)
	j2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*uint8)(unsafe.Add(a, uint32(j2+t+3))) = uint8(aT)
	fk = t + 4
	if 72 != fk {
		t = fk
		goto bE
	}
	aU = 0
	goto f
T:
	h7 = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	h8 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Fn27550(m, h7, h8<<10)
	a = m.M
	goto U
aB:
	bF = base.I32_wrap_i64(bd)
	if bF != 0 {
		goto bF
	}
bG:
	dh = b + 480
	ik = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik + bF
	goto aE
bF:
	base.MemoryCopy(m, dg, as, bF)
	goto bG
aC:
	base.MemoryCopy(m, dg, as, G)
	goto aD
aG:
	bI = base.I32_wrap_i64(be)
	if bI != 0 {
		goto bH
	}
bI:
	do = b + 480
	ip = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(do))) = ip + bI
	goto aJ
bH:
	base.MemoryCopy(m, dn, at, bI)
	goto bI
aH:
	base.MemoryCopy(m, dn, at, I)
	goto aI
aL:
	bL = base.I32_wrap_i64(bf)
	if bL != 0 {
		goto bJ
	}
bK:
	dv = b + 480
	iu = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = iu + bL
	goto aO
bJ:
	base.MemoryCopy(m, du, au, bL)
	goto bK
aM:
	base.MemoryCopy(m, du, au, K)
	goto aN
aQ:
	bO = base.I32_wrap_i64(bg)
	if bO != 0 {
		goto bL
	}
bM:
	dC = b + 480
	iz = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = iz + bO
	goto aT
bL:
	base.MemoryCopy(m, dB, av, bO)
	goto bM
aR:
	base.MemoryCopy(m, dB, av, N)
	goto aS
aV:
	bR = base.I32_wrap_i64(bh)
	if bR != 0 {
		goto bN
	}
bO:
	dJ = b + 480
	iD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iD + bR
	goto aY
bN:
	base.MemoryCopy(m, dI, aw, bR)
	goto bO
aW:
	base.MemoryCopy(m, dI, aw, P)
	goto aX
a0:
	bU = base.I32_wrap_i64(bi)
	if bU != 0 {
		goto bP
	}
bQ:
	dQ = b + 480
	iH = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iH + bU
	goto a3
bP:
	base.MemoryCopy(m, dP, ax, bU)
	goto bQ
a1:
	base.MemoryCopy(m, dP, ax, R)
	goto a2
a5:
	bX = base.I32_wrap_i64(bj)
	if bX != 0 {
		goto bR
	}
bS:
	dY = b + 480
	iM = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = iM + bX
	goto a8
bR:
	base.MemoryCopy(m, dX, ay, bX)
	goto bS
a6:
	base.MemoryCopy(m, dX, ay, T)
	goto a7
a9:
	bY = b + 224
	U = b + 480
	iP = *(*int32)(unsafe.Add(a, uint32(U)))
	d3 = d2 - -64
	d4 = b + 200
	az = d1
	bk = hq
	bZ = iP
bT:
	d5 = bY + bZ
	V = 256 - bZ
	hr = base.I64_extend_i32_u(V)
	if uint64(bk) <= uint64(hr) {
		goto bU
	}
	if V != 0 {
		goto bV
	}
bW:
	iR = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = iR + V
	hs = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(d3))) = hs + 128
	lB = *(*int64)(unsafe.Add(a, uint32(d4)))
	*(*int64)(unsafe.Add(a, uint32(d4))) = lB + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hs)))
	Fn27415(m, d2, bY)
	a = m.M
	d7 = 128
	base.MemoryCopy(m, bY, b+352, d7)
	iS = *(*int32)(unsafe.Add(a, uint32(U)))
	d8 = iS - d7
	*(*int32)(unsafe.Add(a, uint32(U))) = d8
	ht = bk - hr
	if ht != 0 {
		az = az + V
		bk = ht
		bZ = d8
		goto bT
	}
	goto w
bU:
	b0 = base.I32_wrap_i64(bk)
	if b0 != 0 {
		goto bX
	}
bY:
	d6 = b + 480
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = iQ + b0
	goto w
bX:
	base.MemoryCopy(m, d5, az, b0)
	goto bY
bV:
	base.MemoryCopy(m, d5, az, V)
	goto bW
ba:
	o = eb
bZ:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(iW+o))) = uint8(aB)
	iX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iX+o+1))) = uint8(aB)
	iY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iY+o+2))) = uint8(aB)
	iZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(iZ+o+3))) = uint8(aB)
	b1 = o + 4
	if aA&-4 != b1 {
		o = b1
		goto bZ
	}
	if ea == 0 {
		goto x
	}
	ec = b1
	goto bb
be:
	b5 = base.I32_wrap_i64(bl)
	if b5 != 0 {
		goto b0
	}
b1:
	el = b + 480
	i4 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = i4 + b5
	goto bh
b0:
	base.MemoryCopy(m, ek, aC, b5)
	goto b1
bf:
	base.MemoryCopy(m, ek, aC, X)
	goto bg
bi:
	ep = b + 128
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(eg))))
	if hx != 0 {
		goto b2
	}
B:
	goto bj
b2:
	b6 = b + 224
	Y = b + 480
	i7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	eq = ep - -64
	er = b + 200
	aD = eo
	bm = hx
	b7 = i7
b3:
	es = b6 + b7
	Z = 256 - b7
	hy = base.I64_extend_i32_u(Z)
	if uint64(bm) <= uint64(hy) {
		goto b4
	}
	if Z != 0 {
		goto b5
	}
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = i9 + Z
	hz = *(*int64)(unsafe.Add(a, uint32(eq)))
	*(*int64)(unsafe.Add(a, uint32(eq))) = hz + 128
	lD = *(*int64)(unsafe.Add(a, uint32(er)))
	*(*int64)(unsafe.Add(a, uint32(er))) = lD + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hz)))
	Fn27415(m, ep, b6)
	a = m.M
	eu = 128
	base.MemoryCopy(m, b6, b+352, eu)
	ja = *(*int32)(unsafe.Add(a, uint32(Y)))
	ev = ja - eu
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	hA = bm - hy
	if hA != 0 {
		aD = aD + Z
		bm = hA
		b7 = ev
		goto b3
	}
	goto B
b4:
	b8 = base.I32_wrap_i64(bm)
	if b8 != 0 {
		goto b7
	}
b8:
	et = b + 480
	i8 = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(et))) = i8 + b8
	goto B
b7:
	base.MemoryCopy(m, es, aD, b8)
	goto b8
b5:
	base.MemoryCopy(m, es, aD, Z)
	goto b6
bl:
	cb = base.I32_wrap_i64(bn)
	if cb != 0 {
		goto b9
	}
ca:
	eB = b + 480
	jd = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = jd + cb
	goto bo
b9:
	base.MemoryCopy(m, eA, aE, cb)
	goto ca
bm:
	base.MemoryCopy(m, eA, aE, ab)
	goto bn
bp:
	cc = b + 224
	ac = b + 480
	jg = *(*int32)(unsafe.Add(a, uint32(ac)))
	eG = eF - -64
	eH = b + 200
	aF = eE
	bo = hE
	cd = jg
cb:
	eI = cc + cd
	ad = 256 - cd
	hF = base.I64_extend_i32_u(ad)
	if uint64(bo) <= uint64(hF) {
		goto cc
	}
	if ad != 0 {
		goto cd
	}
ce:
	ji = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ji + ad
	hG = *(*int64)(unsafe.Add(a, uint32(eG)))
	*(*int64)(unsafe.Add(a, uint32(eG))) = hG + 128
	lF = *(*int64)(unsafe.Add(a, uint32(eH)))
	*(*int64)(unsafe.Add(a, uint32(eH))) = lF + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hG)))
	Fn27415(m, eF, cc)
	a = m.M
	eK = 128
	base.MemoryCopy(m, cc, b+352, eK)
	jj = *(*int32)(unsafe.Add(a, uint32(ac)))
	eL = jj - eK
	*(*int32)(unsafe.Add(a, uint32(ac))) = eL
	hH = bo - hF
	if hH != 0 {
		aF = aF + ad
		bo = hH
		cd = eL
		goto cb
	}
	goto z
cc:
	ce = base.I32_wrap_i64(bo)
	if ce != 0 {
		goto cf
	}
cg:
	eJ = b + 480
	jh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jh + ce
	goto z
cf:
	base.MemoryCopy(m, eI, aF, ce)
	goto cg
cd:
	base.MemoryCopy(m, eI, aF, ad)
	goto ce
bq:
	q = eO
ch:
	jn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(jn+q))) = uint8(aH)
	jo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jo+q+1))) = uint8(aH)
	jp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jp+q+2))) = uint8(aH)
	jq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*uint8)(unsafe.Add(a, uint32(jq+q+3))) = uint8(aH)
	cf = q + 4
	if aG&-4 != cf {
		q = cf
		goto ch
	}
	if eN == 0 {
		goto A
	}
	eP = cf
	goto br
bu:
	cj = base.I32_wrap_i64(bp)
	if cj != 0 {
		goto ci
	}
cj:
	eY = b + 480
	jv = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = jv + cj
	goto bx
ci:
	base.MemoryCopy(m, eX, aI, cj)
	goto cj
bv:
	base.MemoryCopy(m, eX, aI, af)
	goto bw
by:
	e2 = b + 128
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(eT))))
	if hL != 0 {
		goto ck
	}
C:
	goto bz
ck:
	ck = b + 224
	ag = b + 480
	jy = *(*int32)(unsafe.Add(a, uint32(ag)))
	e3 = e2 - -64
	e4 = b + 200
	aJ = e1
	bq = hL
	cl = jy
cl:
	e5 = ck + cl
	ah = 256 - cl
	hM = base.I64_extend_i32_u(ah)
	if uint64(bq) <= uint64(hM) {
		goto cm
	}
	if ah != 0 {
		goto cn
	}
co:
	jA = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = jA + ah
	hN = *(*int64)(unsafe.Add(a, uint32(e3)))
	*(*int64)(unsafe.Add(a, uint32(e3))) = hN + 128
	lH = *(*int64)(unsafe.Add(a, uint32(e4)))
	*(*int64)(unsafe.Add(a, uint32(e4))) = lH + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(hN)))
	Fn27415(m, e2, ck)
	a = m.M
	e7 = 128
	base.MemoryCopy(m, ck, b+352, e7)
	jB = *(*int32)(unsafe.Add(a, uint32(ag)))
	e8 = jB - e7
	*(*int32)(unsafe.Add(a, uint32(ag))) = e8
	hO = bq - hM
	if hO != 0 {
		aJ = aJ + ah
		bq = hO
		cl = e8
		goto cl
	}
	goto C
cm:
	cm = base.I32_wrap_i64(bq)
	if cm != 0 {
		goto cp
	}
cq:
	e6 = b + 480
	jz = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = jz + cm
	goto C
cp:
	base.MemoryCopy(m, e5, aJ, cm)
	goto cq
cn:
	base.MemoryCopy(m, e5, aJ, ah)
	goto co
bB:
	fb = d + 28
	aL = br
	cn = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	Fn27465(m, b+128, 1024, b+48, 72)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(j)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL+4)))
	jN = *(*int32)(unsafe.Add(a, uint32(fb)))
	aM = -1024
cs:
	aN = aM + (jM + jN*aL)
	fc = 1024
	aO = b + 128 + aM
	lI = *(*int64)(unsafe.Add(a, uint32(aO+fc)))
	*(*int64)(unsafe.Add(a, uint32(aN+fc))) = lI
	fd = 1032
	lJ = *(*int64)(unsafe.Add(a, uint32(aO+fd)))
	*(*int64)(unsafe.Add(a, uint32(aN+fd))) = lJ
	fe = 1040
	lK = *(*int64)(unsafe.Add(a, uint32(aO+fe)))
	*(*int64)(unsafe.Add(a, uint32(aN+fe))) = lK
	ff = 1048
	lL = *(*int64)(unsafe.Add(a, uint32(aO+ff)))
	*(*int64)(unsafe.Add(a, uint32(aN+ff))) = lL
	fg = aM + 32
	if fg != 0 {
		aM = fg
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 1
	Fn27465(m, b+128, 1024, b+48, 72)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(j)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP+4)))
	jR = *(*int32)(unsafe.Add(a, uint32(fb)))
	aP = -1024
ct:
	aQ = aP + (jQ + jR*aL)
	aR = b + 128 + aP
	lM = *(*int64)(unsafe.Add(a, uint32(aR+1024)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2048))) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(aR+1032)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2056))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(aR+1040)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2064))) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(aR+1048)))
	*(*int64)(unsafe.Add(a, uint32(aQ+2072))) = lP
	fh = aP + 32
	if fh != 0 {
		aP = fh
		goto ct
	}
	fi = cn + 1
	jS = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(fi) < uint32(jS) {
		aL = aL + 1024
		cn = fi
		goto cr
	}
	goto bC
W:
	cp = 0
cu:
	fl = 0
	j4 = m.G0
	e = j4 - 80
	m.G0 = e
	al = d + 4
	if al == fl {
		goto e
	}
	fm = d + 32
	j5 = *(*int32)(unsafe.Add(a, uint32(fm)))
	if j5 == 0 {
		goto e
	}
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fn
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cp
	cq = fl
cv:
	lQ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = lQ
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cq
	lR = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = lR
	Fn27466(m, al, e+48)
	a = m.M
	fo = cq + 1
	fp = *(*int32)(unsafe.Add(a, uint32(fm)))
	if uint32(fo) < uint32(fp) {
		cq = fo
		goto cv
	}
	j6 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j6)
	if fp == 0 {
		goto e
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fq
	cr = fq
cw:
	lS = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lS
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cr
	lT = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = lT
	Fn27466(m, al, e+32)
	a = m.M
	fr = cr + 1
	fs = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fr) < uint32(fs) {
		cr = fr
		goto cw
	}
	j7 = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j7)
	if fs == 0 {
		goto e
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ft
	cs = ft
cx:
	lU = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = lU
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cs
	lV = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = lV
	Fn27466(m, al, e+16)
	a = m.M
	fu = cs + 1
	fv = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fu) < uint32(fv) {
		cs = fu
		goto cx
	}
	j8 = 3
	*(*uint8)(unsafe.Add(a, uint32(e)+72)) = uint8(j8)
	if fv == 0 {
		goto e
	}
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = fw
	ct = fw
cy:
	lW = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = lW
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ct
	lX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = lX
	Fn27466(m, al, e)
	a = m.M
	fx = ct + 1
	j9 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(fx) < uint32(j9) {
		ct = fx
		goto cy
	}
e:
	m.G0 = e + 80
	fy = cp + 1
	ka = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(fy) < uint32(ka) {
		cp = fy
		goto cu
	}
	goto X
Y:
	cv = fA<<11 + fz - 1024
	fD = 1
cz:
	aV = 0
cA:
	fE = 1024
	an = k + fE + aV
	lY = *(*int64)(unsafe.Add(a, uint32(an)))
	aW = aV + cv
	lZ = *(*int64)(unsafe.Add(a, uint32(aW)))
	*(*int64)(unsafe.Add(a, uint32(an))) = lY ^ lZ
	fF = 8
	fG = an + fF
	ma = *(*int64)(unsafe.Add(a, uint32(fG)))
	mb = *(*int64)(unsafe.Add(a, uint32(aW+fF)))
	*(*int64)(unsafe.Add(a, uint32(fG))) = ma ^ mb
	fH = 16
	fI = an + fH
	mc = *(*int64)(unsafe.Add(a, uint32(fI)))
	md = *(*int64)(unsafe.Add(a, uint32(aW+fH)))
	*(*int64)(unsafe.Add(a, uint32(fI))) = mc ^ md
	fJ = 24
	fK = an + fJ
	me = *(*int64)(unsafe.Add(a, uint32(fK)))
	mf = *(*int64)(unsafe.Add(a, uint32(aW+fJ)))
	*(*int64)(unsafe.Add(a, uint32(fK))) = me ^ mf
	fL = aV + 32
	if fL != fE {
		aV = fL
		goto cA
	}
	fM = fD + 1
	if fM != fC {
		cv = cv + fB
		fD = fM
		goto cz
	}
	goto Z
ac:
	kr = *(*int32)(unsafe.Add(a, uint32(fP+4)))
	ks = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Fn27550(m, kr, ks<<10)
	a = m.M
	goto ad
ae:
	kv = m.G0
	w = kv - 16
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	if l8 == 0 {
		goto D
	}
	fU = l8 & 3
	fV = 0
	if 4 <= uint32(l8) {
		goto cB
	}
	fW = fV
cC:
	cz = fW
	fX = fU
cD:
	kA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(kA+cz))) = uint8(kB)
	fY = 1
	fZ = fX - fY
	if fZ != 0 {
		cz = cz + fY
		fX = fZ
		goto cD
	}
D:
	cU = aq
	goto s
cB:
	x = fV
cE:
	kw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(kw+x))) = uint8(aZ)
	kx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(kx+x+1))) = uint8(aZ)
	ky = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(ky+x+2))) = uint8(aZ)
	kz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*uint8)(unsafe.Add(a, uint32(kz+x+3))) = uint8(aZ)
	cy = x + 4
	if l8&-4 != cy {
		x = cy
		goto cE
	}
	if fU == 0 {
		goto D
	}
	fW = cy
	goto cC
j:
	if l7 == 0 {
		goto E
	}
	if l8 == 0 {
		goto E
	}
	base.MemoryCopy(m, l7, l, l8)
E:
	ln = m.G0
	C = ln - 16
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	if l8 == 0 {
		goto F
	}
	gX = l8 & 3
	gY = 0
	if 4 <= uint32(l8) {
		goto cF
	}
	gZ = gY
cG:
	cT = gZ
	g0 = gX
cH:
	ls = *(*int32)(unsafe.Add(a, uint32(C)+12))
	lt = 0
	*(*uint8)(unsafe.Add(a, uint32(ls+cT))) = uint8(lt)
	g1 = 1
	g2 = g0 - g1
	if g2 != 0 {
		cT = cT + g1
		g0 = g2
		goto cH
	}
F:
	cU = 0
	goto s
c:
	ar = -31
	goto g
G:
	if cA == 0 {
		goto cI
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if kE == 0 {
		goto cJ
	}
	kF = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	if uint32(kF) < 16 {
		goto cK
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c+-52)))
	if kG != 0 {
		goto H
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c+-48)))
	if kH == 0 {
		goto H
	}
	i = -18
b:
	if i != 0 {
		ar = i
		goto g
	}
	kO = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+13)) = uint8(kO)
	kP = 14641
	*(*uint16)(unsafe.Add(a, uint32(f)+11)) = uint16(kP)
	f7 = l10 + f1
	a0 = Fn28022(m, f+11)
	a = m.M
	if uint32(f7) <= uint32(a0) {
		goto c
	}
	f8 = f0 + l9
	f9 = a0 + 1
	if f9 != 0 {
		goto cL
	}
cM:
	ga = f7 - a0
	if uint32(ga) < 4 {
		goto c
	}
	gb = f8 + a0
	*(*int32)(unsafe.Add(a, uint32(gb))) = 4025636
	kQ = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	a1 = kQ
	gc = f + 32
	cE = 0
cN:
	gd = 1
	cF = gc - gd
	cG = 10
	ge = base.I32_div_u_s(a1, cG)
	kR = a1 - ge*cG | 48
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(kR)
	a2 = cE + gd
	if uint32(a1) < uint32(cG) {
		goto cO
	}
	if cE != 9 {
		a1 = ge
		gc = cF
		cE = a2
		goto cN
	}
cO:
	if a2 != 0 {
		goto cP
	}
cQ:
	gf = f + 11
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(gf+a2))) = uint8(kS)
	gg = ga - 3
	a3 = Fn28022(m, gf)
	a = m.M
	if uint32(gg) <= uint32(a3) {
		goto c
	}
	gh = gb + 3
	gi = a3 + 1
	if gi != 0 {
		goto cR
	}
cS:
	gj = gg - a3
	if uint32(gj) < 4 {
		goto c
	}
	gk = gh + a3
	*(*int32)(unsafe.Add(a, uint32(gk))) = 4027436
	kT = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	a4 = kT
	gl = f + 32
	cH = 0
cT:
	gm = 1
	cI = gl - gm
	cJ = 10
	gn = base.I32_div_u_s(a4, cJ)
	kU = a4 - gn*cJ | 48
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(kU)
	a5 = cH + gm
	if uint32(a4) < uint32(cJ) {
		goto cU
	}
	if cH != 9 {
		a4 = gn
		gl = cI
		cH = a5
		goto cT
	}
cU:
	if a5 != 0 {
		goto cV
	}
cW:
	gp = f + 11
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(gp+a5))) = uint8(kV)
	gq = gj - 3
	a6 = Fn28022(m, gp)
	a = m.M
	if uint32(gq) <= uint32(a6) {
		goto c
	}
	gr = gk + 3
	gs = a6 + 1
	if gs != 0 {
		goto cX
	}
cY:
	gt = gq - a6
	if uint32(gt) < 4 {
		goto c
	}
	gu = gr + a6
	*(*int32)(unsafe.Add(a, uint32(gu))) = 4026412
	kW = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	a7 = kW
	gv = f + 32
	cK = 0
cZ:
	gw = 1
	cL = gv - gw
	cM = 10
	gx = base.I32_div_u_s(a7, cM)
	kX = a7 - gx*cM | 48
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(kX)
	a8 = cK + gw
	if uint32(a7) < uint32(cM) {
		goto c0
	}
	if cK != 9 {
		a7 = gx
		gv = cL
		cK = a8
		goto cZ
	}
c0:
	if a8 != 0 {
		goto c1
	}
c2:
	gy = f + 11
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(gy+a8))) = uint8(kY)
	gz = gt - 3
	a9 = Fn28022(m, gy)
	a = m.M
	if uint32(gz) <= uint32(a9) {
		goto c
	}
	gA = gu + 3
	gB = a9 + 1
	if gB != 0 {
		goto c3
	}
c4:
	gC = gz - a9
	if uint32(gC) < 2 {
		goto c
	}
	gD = gA + a9
	kZ = 36
	*(*uint16)(unsafe.Add(a, uint32(gD))) = uint16(kZ)
	gE = 1
	cN = gD + gE
	gF = gC - gE
	k0 = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	k1 = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	k2 = Fn27544(m, cN, gF, k0, k1, 3)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto d
	}
	if k2 == 0 {
		goto c
	}
	gG = Fn28022(m, cN)
	a = m.M
	gH = gF - gG
	if uint32(gH) < 2 {
		ar = -31
		goto g
	}
	gI = cN + gG
	k4 = 36
	*(*uint16)(unsafe.Add(a, uint32(gI))) = uint16(k4)
	gJ = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	k6 = *(*int32)(unsafe.Add(a, uint32(c+-56)))
	k7 = Fn27544(m, gI+gJ, gH-gJ, k5, k6, 3)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto d
	}
	if k7 != 0 {
		goto c5
	}
	gK = -31
c6:
	ar = gK
	goto g
af:
	if uint32(l10) < 12 {
		goto c
	}
	kD = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(l9)+8)) = kD
	mi = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l9))) = mi
	f0 = 11
	f1 = -11
	goto G
ag:
	if uint32(l10) < 13 {
		goto c
	}
	mg = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l9)+5)) = mg
	mh = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l9))) = mh
	f0 = 12
	f1 = -12
	goto G
cI:
	i = -25
	goto b
cJ:
	i = -1
	goto b
cK:
	i = -2
	goto b
H:
	f2 = *(*int32)(unsafe.Add(a, uint32(c+-40)))
	kI = *(*int32)(unsafe.Add(a, uint32(c+-44)))
	if kI == 0 {
		goto c7
	}
	if uint32(f2) < 8 {
		goto c8
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(c+-36)))
	if kJ != 0 {
		goto I
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c+-32)))
	if kK == 0 {
		goto I
	}
	i = -20
	goto b
c7:
	if f2 != 0 {
		goto c9
	}
	f3 = -6
da:
	i = f3
	goto b
c9:
	f3 = -19
	goto da
c8:
	i = -6
	goto b
I:
	kL = *(*int32)(unsafe.Add(a, uint32(c+-28)))
	if kL != 0 {
		goto db
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c+-24)))
	if kM != 0 {
		i = -21
		goto b
	}
db:
	cB = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	if cB == 0 {
		goto dc
	}
	if 16777215 < uint32(cB) {
		goto dd
	}
	f4 = -14
	cC = *(*int32)(unsafe.Add(a, uint32(c+-16)))
	if uint32(cC) < 8 {
		cD = f4
		goto J
	}
	if 2097152 < uint32(cC) {
		goto de
	}
	if uint32(cC) < uint32(cB<<3) {
		cD = f4
		goto J
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c+-20)))
	if kN == 0 {
		goto df
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	if f5 == 0 {
		goto dg
	}
	if 16777215 < uint32(f5) {
		goto dh
	}
	f6 = 0
di:
	cD = f6
J:
	i = cD
	goto b
dc:
	i = -16
	goto b
dd:
	i = -17
	goto b
de:
	i = -15
	goto b
df:
	i = -12
	goto b
dg:
	i = -28
	goto b
dh:
	f6 = -29
	goto di
cL:
	base.MemoryCopy(m, f8, f+11, f9)
	goto cM
cP:
	base.MemoryCopy(m, f+11, cF, a2)
	goto cQ
cR:
	base.MemoryCopy(m, gh, f+11, gi)
	goto cS
cV:
	base.MemoryCopy(m, f+11, cI, a5)
	goto cW
cX:
	base.MemoryCopy(m, gr, f+11, gs)
	goto cY
c1:
	base.MemoryCopy(m, f+11, cL, a8)
	goto c2
c3:
	base.MemoryCopy(m, gA, f+11, gB)
	goto c4
c5:
	gK = 0
	goto c6
ah:
	z = gM
dj:
	la = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(la+z))) = uint8(ba)
	lb = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(lb+z+1))) = uint8(ba)
	lc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(lc+z+2))) = uint8(ba)
	ld = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*uint8)(unsafe.Add(a, uint32(ld+z+3))) = uint8(ba)
	cO = z + 4
	if l8&-4 != cO {
		z = cO
		goto dj
	}
	if gL == 0 {
		goto q
	}
	gN = cO
	goto ai
ak:
	B = gS
dk:
	lh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(lh+B))) = uint8(bb)
	li = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(li+B+1))) = uint8(bb)
	lj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(lj+B+2))) = uint8(bb)
	lk = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(lk+B+3))) = uint8(bb)
	cQ = B + 4
	if l10&-4 != cQ {
		B = cQ
		goto dk
	}
	if gR == 0 {
		goto r
	}
	gT = cQ
	goto al
cF:
	D = gY
dl:
	lo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(lo+D))) = uint8(bc)
	lp = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lp+D+1))) = uint8(bc)
	lq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lq+D+2))) = uint8(bc)
	lr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*uint8)(unsafe.Add(a, uint32(lr+D+3))) = uint8(bc)
	cS = D + 4
	if l8&-4 != cS {
		D = cS
		goto dl
	}
	if gX == 0 {
		goto F
	}
	gZ = cS
	goto cG
}
