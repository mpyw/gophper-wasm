//go:build !arm64 && !amd64

package p60

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p59"
	"math"
	"unsafe"
)

func Fn463(m *base.Module, l0 int32, l1 int32) {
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
	bl = Fn9542(m, B, 1)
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
	Fn9525(m, 5, 1, dd+16, 0, B)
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
	Fn9524(m, 4, 7)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	T = 0
	Fn9525(m, 1, T, T, T, T)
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
	dq = Fn9548(m, aw, b+348, 4)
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
	Fn9525(m, 9, bF, bG, bG, bE)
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
	Fn9525(m, 9, 1, 0, 34, B)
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
	by = Fn9542(m, C, 2)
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
	Fn9525(m, 6, 2, dl+16, 0, C)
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
	Fn9525(m, 9, 2, 0, 35, C)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	p = b
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	j = Fn525(m, X, O)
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
	bS = Fn526(m, bK, ad, 9355702, ad, 3)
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
	Fn15598(m, n)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	Fn15598(m, o)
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
	Fn17028(m, g)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
k:
	Fn514(m, i+280)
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
	dv = Fn9548(m, ay, b+344, bD)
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
	Fn9525(m, 9, 5, 0, 7, bB)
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
	bI = Fn9542(m, az, 7)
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
	Fn9525(m, 9, 7, 0, 5, az)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	p = b
	goto c
ac:
	bJ = 0
	Fn8924(m, bJ, 2, 8897481, bJ)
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
	dU = Fn513(m, b+280, F)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == -1 {
		goto aq
	}
	s = Fn16871(m, j)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if s == 0 {
		goto ar
	}
	dZ = Fn16875(m, j)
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
	d6 = Fn14584(m, 23565160, j+28, d4, j, d5, s, bX, bX)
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
	c = Fn14131(m, 23565700)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if c == 0 {
		goto aw
	}
	ee = Fn16876(m, c)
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
	eP = Fn14081(m, cu, Q+cy+aZ, cy-aZ)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	m.G0 = Q + 16
	if eP != 0 {
		goto u
	}
	Fn441(m)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cz = 0
	Fn8924(m, cz, 2, 8617490, cz)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	f = d
b:
	Fn17028(m, c)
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
	Fn8924(m, aD, 2, 9188057, aD)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cY = aD
	cZ = aC
	goto ah
ad:
	P = Fn516(m, D, y, 2)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if P == 0 {
		goto aB
	}
	bM = 0
	ab = Fn526(m, bK, bM, 9355702, bM, 3)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	if ab == 0 {
		aC = P
		goto ae
	}
	dG = Fn16836(m, P, ab)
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
	bN = Fn14949(m)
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
	Fn8924(m, aB, 2, 8449603, aB)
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
	Fn8924(m, aA, 2, 8897616, aA)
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
	bR = Fn14949(m)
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
	bP = Fn9514(m, 1, 72)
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
	Fn8924(m, bU, 2, 8889223, b)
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
	Fn441(m)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aE = 0
	Fn8924(m, aE, 2, 8409895, aE)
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
	Fn14959(m)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	Fn14960(m, 8981264, 49, 8418999)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bW = 0
	Fn14961(m, 11, 145, bW, bW)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aF = -1
	goto at
au:
	Fn441(m)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aG = 0
	Fn8924(m, aG, 2, 8528625, aG)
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
	Fn8924(m, aH, 2, 8444508, aH)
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
	Fn441(m)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aI = 0
	Fn8924(m, aI, 2, 8397137, aI)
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
	fT = Fn9569(m, l1, fS)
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
	eU = Fn16989(m, c+40, eT)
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
	e3 = Fn16989(m, c+28, e2)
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
	fc = Fn16918(m, fb, 0)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	if fc != 0 {
		goto aO
	}
aP:
	cM = Fn14949(m)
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
	cQ = Fn14949(m)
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
	ae = Fn14289(m, r+16, bY)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ae != 0 {
		goto aW
	}
	cr = 8924582
aX:
	Fn441(m)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cs = cr
aY:
	ct = 0
	Fn8924(m, ct, 2, cs, ct)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	f = d
	goto b
aV:
	cs = 8750022
	goto aY
aW:
	aJ = c + 4
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 2
	e = b + 16
	bZ = Fn14246(m, ae, e, 256)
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
	ch = Fn15842(m, t, ah, cg, 8975486, 108)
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
	Fn15841(m, t, 8975486, 110)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ak = 0
l:
	eK = Fn14230(m, ae)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if ak != 0 {
		goto u
	}
	cr = 8617518
	goto aX
f:
	Fn14959(m)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	Fn14960(m, 8975486, 137, 9059882)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cq = 0
	Fn14961(m, 13, 150, cq, cq)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15841(m, J, 8975486, 138)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ak = 0
	goto l
z:
	Fn14959(m)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	Fn14960(m, 8975486, 120, 9059882)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	cp = 0
	Fn14961(m, 13, 141, cp, cp)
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
	Fn14959(m)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	Fn14960(m, 8975486, 102, 9059882)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	cf = 0
	Fn14961(m, 13, 145, cf, cf)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn15841(m, t, 8975486, 103)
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
	co = Fn14246(m, ae, e, 256)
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
	cB = Fn14949(m)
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
	cF = Fn14949(m)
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
	cD = Fn9514(m, 1, 72)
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
	cH = Fn14949(m)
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
	cL = Fn14949(m)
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
	cJ = Fn9514(m, 1, 72)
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
	fo = Fn17004(m, c+44, s)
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
	fv = Fn16536(m, ft, b+16, fu, c)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	if fv != 0 {
		goto B
	}
	Fn441(m)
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
	fg = Fn16918(m, fe, ff*86400)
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
	cO = Fn9514(m, 1, 72)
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
	Fn441(m)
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
	fJ = Fn16876(m, c)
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
	Fn441(m)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cX = 0
	Fn8924(m, cX, 2, 8478199, cX)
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
	*(*int32)(unsafe.Add(a, uint32(a6)+20)) = 25508832
	goto bG
bH:
	Fn14959(m)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	Fn14960(m, 8981264, 99, 8676677)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	cT = 0
	Fn14961(m, 11, 786690, cT, cT)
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
	fN = Fn14581(m, 23565432, c+20, c+72, c+80, c, k, fy, fL, fM)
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
	fH = Fn16687(m, ap, 0)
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
	Fn17021(m, j)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej int64
	var ek, el, em, en, eo, ep, eq, aB, aC, aD, aE, aF, aG, aH, aI, aJ int64
	var aK, er, aL, k, l, aM, aN, K, es, aO, L, aP, aQ, et, aR, aS int64
	var aT, N, eu, aU, O, aV, aW, ev, aX, aY, aZ, P, ew, a0, Q, a1 int64
	var a2, ex, a3, a4, a5, R, ey, a6, S, T, U, V, W, X, Y, Z int64
	var aa, ez, n, o, a7, eA, a8, eB, a9, eC, ba, eD, bb, eE, bc, eF int64
	var eG, bd, be, bf, bg, bh, bi, eH, eI, bj, bk, bl, bm, bn, bo, bp int64
	var bq, br, bs, eJ, bt, p, q, bu, bv, bw, eK, bx, by, bz, bA, eL int64
	var bB, bC, bD, bE, eM, bF, bG, bH, bI, eN, bJ, bK, bL, bM, eO, bN int64
	var bO, bP, bQ, eP, bR, bS, bT, bU, eQ, bV, bW, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, bX, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, e7, b7, r, s, b8, b9, ab, e8, ca, ac, cb int64
	var cc, e9, cd, ce, cf, ad, fa, cg, ae, ch, ci, fb, cj, ck, cl, af int64
	var fc, cm, ag, cn, co, fd, cp, cq, cr, ah, fe, cs, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ff, t, u, fg, fh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, fq, fr, fs, ft, fu, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, fv, cD, v, w, cE, cF, cG, fw, cH, cI, cJ, cK, fx, cL, cM int64
	var cN, cO, fy, cP, cQ, cR, cS, fz, cT, cU, cV, cW, fA, cX, cY, cZ int64
	var c0, fB, c1, c2, c3, c4, fC, c5, c6, fD, fE, fF, fG, fH, fI, fJ int64
	var fK int64
	var F, G, fL, ar, c7, f, as, c8, c9, at, da, fM, x, db, au, B int32
	var dc, g, dd, b, de, df, dg, dh, di, dj, dk, dl, dm, dn, H, do int32
	var dp, dq, av, h, dr, c, ds, dt, du, dv, dw, dx, dy, dz, dA, fN int32
	var A, dB, dC, dD, aw, ax, dE, fO, y, dF, ay, C, dG, i, dH, d int32
	var dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, az, I, dS, D, dT, e int32
	var j, dU, dV, dW, dX, dY, dZ, d0, d1, d2, fP, J, z, E, d3, aA int32
	if l1 != 0 {
		goto b
	}
c:
	return
b:
	d4 = *(*int64)(unsafe.Add(a, uint32(l0)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+528)) = d4 + base.I64_extend_i32_u(l2)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	G = 256 - F
	if uint32(l2) <= uint32(G) {
		goto d
	}
	ar = l2 + l1
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+560))
	if c7 != 0 {
		goto e
	}
	f = l0 - -64
f:
	if F != 0 {
		goto g
	}
	A = l1
h:
	dB = ar - A
	if 257 <= dB {
		goto i
	}
	E = dB
	d3 = A
j:
	if E == 0 {
		aA = E
		goto a
	}
	base.MemoryCopy(m, l0+256, d3, E)
	aA = E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = aA
	goto c
d:
	if l2 != 0 {
		goto k
	}
l:
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+512))
	aA = fL + l2
	goto a
k:
	base.MemoryCopy(m, F+l0+256, l1, l2)
	goto l
e:
	f = c7
	goto f
g:
	as = l0 + 256
	if G != 0 {
		goto m
	}
n:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	c9 = f + c8<<3
	at = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	da = at - c8
	if 5 <= uint32(da) {
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	x = f + fM
	db = c9
	au = as
	B = da
	dc = 4
p:
	if B == 0 {
		goto q
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ek = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	el = *(*int64)(unsafe.Add(a, uint32(l0)))
	em = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	en = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	eo = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ep = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	g = db
	dd = B
	b = au
	aB = el
	aC = em
	aD = en
	aE = eo
	aF = ep
	aG = eq
	aH = ek
	aI = ej
r:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	aK = aC + aJ
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aK
	er = *(*int64)(unsafe.Add(a, uint32(g)))
	aL = aJ ^ er
	k = 4294967295
	l = 32
	aM = aL&k*int64(uint64(aL)>>(uint(l)%64)) + aB
	*(*int64)(unsafe.Add(a, uint32(l0))) = aM
	de = 8
	aN = *(*int64)(unsafe.Add(a, uint32(b+de)))
	K = aM + aN
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	df = g + de
	es = *(*int64)(unsafe.Add(a, uint32(df)))
	aO = aN ^ es
	L = aO&k*int64(uint64(aO)>>(uint(l)%64)) + aK
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	dg = 16
	aP = *(*int64)(unsafe.Add(a, uint32(b+dg)))
	aQ = aG + aP
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aQ
	et = *(*int64)(unsafe.Add(a, uint32(g+dg)))
	aR = aP ^ et
	aS = aR&k*int64(uint64(aR)>>(uint(l)%64)) + aF
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aS
	dh = 24
	aT = *(*int64)(unsafe.Add(a, uint32(b+dh)))
	N = aS + aT
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	eu = *(*int64)(unsafe.Add(a, uint32(g+dh)))
	aU = aT ^ eu
	O = aU&k*int64(uint64(aU)>>(uint(l)%64)) + aQ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	di = 32
	aV = *(*int64)(unsafe.Add(a, uint32(b+di)))
	aW = aE + aV
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = aW
	ev = *(*int64)(unsafe.Add(a, uint32(g+di)))
	aX = aV ^ ev
	aY = aX&k*int64(uint64(aX)>>(uint(l)%64)) + aD
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aY
	dj = 40
	aZ = *(*int64)(unsafe.Add(a, uint32(b+dj)))
	P = aY + aZ
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	ew = *(*int64)(unsafe.Add(a, uint32(g+dj)))
	a0 = aZ ^ ew
	Q = a0&k*int64(uint64(a0)>>(uint(l)%64)) + aW
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Q
	dk = 48
	a1 = *(*int64)(unsafe.Add(a, uint32(b+dk)))
	a2 = aH + a1
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = a2
	ex = *(*int64)(unsafe.Add(a, uint32(g+dk)))
	a3 = a1 ^ ex
	a4 = a3&k*int64(uint64(a3)>>(uint(l)%64)) + aI
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = a4
	dl = 56
	a5 = *(*int64)(unsafe.Add(a, uint32(b+dl)))
	R = a4 + a5
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = R
	ey = *(*int64)(unsafe.Add(a, uint32(g+dl)))
	a6 = a5 ^ ey
	S = a6&k*int64(uint64(a6)>>(uint(l)%64)) + a2
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = S
	dm = dd - 1
	if dm != 0 {
		g = df
		dd = dm
		b = b - -64
		aB = K
		aC = L
		aD = P
		aE = Q
		aF = N
		aG = O
		aH = S
		aI = R
		goto r
	}
	T = K
	U = L
	V = P
	W = Q
	X = N
	Y = O
	Z = S
	aa = R
s:
	ez = *(*int64)(unsafe.Add(a, uint32(x)))
	n = 47
	o = 2654435761
	a7 = (ez ^ int64(uint64(T)>>(uint(n)%64)) ^ T) * o
	*(*int64)(unsafe.Add(a, uint32(l0))) = a7
	eA = *(*int64)(unsafe.Add(a, uint32(x)+8))
	a8 = (eA ^ int64(uint64(U)>>(uint(n)%64)) ^ U) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a8
	eB = *(*int64)(unsafe.Add(a, uint32(x)+16))
	a9 = (eB ^ int64(uint64(X)>>(uint(n)%64)) ^ X) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = a9
	eC = *(*int64)(unsafe.Add(a, uint32(x)+24))
	ba = (eC ^ int64(uint64(Y)>>(uint(n)%64)) ^ Y) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ba
	eD = *(*int64)(unsafe.Add(a, uint32(x)+32))
	bb = (eD ^ int64(uint64(V)>>(uint(n)%64)) ^ V) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bb
	eE = *(*int64)(unsafe.Add(a, uint32(x)+40))
	bc = (eE ^ int64(uint64(W)>>(uint(n)%64)) ^ W) * o
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bc
	eF = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = (eF ^ int64(uint64(aa)>>(uint(n)%64)) ^ aa) * o
	eG = *(*int64)(unsafe.Add(a, uint32(x)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = (eG ^ int64(uint64(Z)>>(uint(n)%64)) ^ Z) * o
	dn = au + B<<6
	H = dc - B
	if uint32(at) <= uint32(H) {
		db = f
		au = dn
		B = at
		dc = H
		goto p
	}
	do = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = do
	if H == do {
		goto t
	}
	dp = f
	bd = a7
	be = a8
	bf = bb
	bg = bc
	bh = a9
	bi = ba
	dq = dn
	av = H
u:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	h = dp
	dr = av
	bj = bd
	bk = be
	bl = bf
	bm = bg
	bn = bh
	bo = bi
	bp = eH
	bq = eI
	c = dq
v:
	br = *(*int64)(unsafe.Add(a, uint32(c)))
	bs = bk + br
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bs
	eJ = *(*int64)(unsafe.Add(a, uint32(h)))
	bt = br ^ eJ
	p = 4294967295
	q = 32
	bu = bt&p*int64(uint64(bt)>>(uint(q)%64)) + bj
	*(*int64)(unsafe.Add(a, uint32(l0))) = bu
	ds = 8
	bv = *(*int64)(unsafe.Add(a, uint32(c+ds)))
	bw = bu + bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	dt = h + ds
	eK = *(*int64)(unsafe.Add(a, uint32(dt)))
	bx = bv ^ eK
	by = bx&p*int64(uint64(bx)>>(uint(q)%64)) + bs
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = by
	du = 16
	bz = *(*int64)(unsafe.Add(a, uint32(c+du)))
	bA = bo + bz
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bA
	eL = *(*int64)(unsafe.Add(a, uint32(h+du)))
	bB = bz ^ eL
	bC = bB&p*int64(uint64(bB)>>(uint(q)%64)) + bn
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bC
	dv = 24
	bD = *(*int64)(unsafe.Add(a, uint32(c+dv)))
	bE = bC + bD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bE
	eM = *(*int64)(unsafe.Add(a, uint32(h+dv)))
	bF = bD ^ eM
	bG = bF&p*int64(uint64(bF)>>(uint(q)%64)) + bA
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bG
	dw = 32
	bH = *(*int64)(unsafe.Add(a, uint32(c+dw)))
	bI = bm + bH
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bI
	eN = *(*int64)(unsafe.Add(a, uint32(h+dw)))
	bJ = bH ^ eN
	bK = bJ&p*int64(uint64(bJ)>>(uint(q)%64)) + bl
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	dx = 40
	bL = *(*int64)(unsafe.Add(a, uint32(c+dx)))
	bM = bK + bL
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bM
	eO = *(*int64)(unsafe.Add(a, uint32(h+dx)))
	bN = bL ^ eO
	bO = bN&p*int64(uint64(bN)>>(uint(q)%64)) + bI
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bO
	dy = 48
	bP = *(*int64)(unsafe.Add(a, uint32(c+dy)))
	bQ = bq + bP
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bQ
	eP = *(*int64)(unsafe.Add(a, uint32(h+dy)))
	bR = bP ^ eP
	bS = bR&p*int64(uint64(bR)>>(uint(q)%64)) + bp
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bS
	dz = 56
	bT = *(*int64)(unsafe.Add(a, uint32(c+dz)))
	bU = bS + bT
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = bU
	eQ = *(*int64)(unsafe.Add(a, uint32(h+dz)))
	bV = bT ^ eQ
	bW = bV&p*int64(uint64(bV)>>(uint(q)%64)) + bQ
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = bW
	dA = dr - 1
	if dA != 0 {
		h = dt
		dr = dA
		bj = bw
		bk = by
		bl = bM
		bm = bO
		bn = bE
		bo = bG
		bp = bU
		bq = bW
		c = c - -64
		goto v
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = fN + av
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = 0
	A = l1 + G
	goto h
m:
	base.MemoryCopy(m, F+as, l1, G)
	goto n
o:
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d7 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	d9 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ea = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	dp = c9
	bd = d5
	be = d6
	bf = d7
	bg = d8
	bh = d9
	bi = ea
	dq = as
	av = 4
	goto u
q:
	eb = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	ec = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ee = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	ef = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	eg = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	T = ei
	U = eh
	V = ee
	W = ed
	X = eg
	Y = ef
	Z = eb
	aa = ec
	goto s
i:
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	dD = f + dC<<3
	aw = int32(uint32(A^-1+ar) >> 6)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	dE = ax - dC
	if uint32(aw) < uint32(dE) {
		goto w
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	y = f + fO
	dF = dD
	ay = A
	C = dE
	dG = aw
x:
	if C == 0 {
		goto y
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	e0 = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	e4 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	e5 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	e6 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	i = dF
	dH = C
	d = ay
	bX = e2
	bY = e5
	bZ = e4
	b0 = eZ
	b1 = e6
	b2 = e3
	b3 = e1
	b4 = e0
z:
	b5 = *(*int64)(unsafe.Add(a, uint32(d)))
	b6 = bX + b5
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	e7 = *(*int64)(unsafe.Add(a, uint32(i)))
	b7 = b5 ^ e7
	r = 4294967295
	s = 32
	b8 = b7&r*int64(uint64(b7)>>(uint(s)%64)) + b3
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	dI = 8
	b9 = *(*int64)(unsafe.Add(a, uint32(d+dI)))
	ab = b8 + b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	dJ = i + dI
	e8 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	ca = b9 ^ e8
	ac = ca&r*int64(uint64(ca)>>(uint(s)%64)) + b6
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	dK = 16
	cb = *(*int64)(unsafe.Add(a, uint32(d+dK)))
	cc = b1 + cb
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cc
	e9 = *(*int64)(unsafe.Add(a, uint32(i+dK)))
	cd = cb ^ e9
	ce = cd&r*int64(uint64(cd)>>(uint(s)%64)) + bY
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ce
	dL = 24
	cf = *(*int64)(unsafe.Add(a, uint32(d+dL)))
	ad = ce + cf
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	fa = *(*int64)(unsafe.Add(a, uint32(i+dL)))
	cg = cf ^ fa
	ae = cg&r*int64(uint64(cg)>>(uint(s)%64)) + cc
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	dM = 32
	ch = *(*int64)(unsafe.Add(a, uint32(d+dM)))
	ci = bZ + ch
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ci
	fb = *(*int64)(unsafe.Add(a, uint32(i+dM)))
	cj = ch ^ fb
	ck = cj&r*int64(uint64(cj)>>(uint(s)%64)) + b2
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ck
	dN = 40
	cl = *(*int64)(unsafe.Add(a, uint32(d+dN)))
	af = ck + cl
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	fc = *(*int64)(unsafe.Add(a, uint32(i+dN)))
	cm = cl ^ fc
	ag = cm&r*int64(uint64(cm)>>(uint(s)%64)) + ci
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ag
	dO = 48
	cn = *(*int64)(unsafe.Add(a, uint32(d+dO)))
	co = b4 + cn
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = co
	fd = *(*int64)(unsafe.Add(a, uint32(i+dO)))
	cp = cn ^ fd
	cq = cp&r*int64(uint64(cp)>>(uint(s)%64)) + b0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cq
	dP = 56
	cr = *(*int64)(unsafe.Add(a, uint32(d+dP)))
	ah = cq + cr
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = ah
	fe = *(*int64)(unsafe.Add(a, uint32(i+dP)))
	cs = cr ^ fe
	ai = cs&r*int64(uint64(cs)>>(uint(s)%64)) + co
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ai
	dQ = dH - 1
	if dQ != 0 {
		i = dJ
		dH = dQ
		d = d - -64
		bX = ac
		bY = ad
		bZ = ag
		b0 = ah
		b1 = ae
		b2 = af
		b3 = ab
		b4 = ai
		goto z
	}
	aj = ac
	ak = ad
	al = ag
	am = ah
	an = ae
	ao = af
	ap = ab
	aq = ai
A:
	ff = *(*int64)(unsafe.Add(a, uint32(y)))
	t = 47
	u = 2654435761
	*(*int64)(unsafe.Add(a, uint32(l0))) = (ff ^ int64(uint64(ap)>>(uint(t)%64)) ^ ap) * u
	fg = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = (fg ^ int64(uint64(aj)>>(uint(t)%64)) ^ aj) * u
	fh = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = (fh ^ int64(uint64(ak)>>(uint(t)%64)) ^ ak) * u
	fi = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = (fi ^ int64(uint64(an)>>(uint(t)%64)) ^ an) * u
	fj = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = (fj ^ int64(uint64(ao)>>(uint(t)%64)) ^ ao) * u
	fk = *(*int64)(unsafe.Add(a, uint32(y)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = (fk ^ int64(uint64(al)>>(uint(t)%64)) ^ al) * u
	fl = *(*int64)(unsafe.Add(a, uint32(y)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = (fl ^ int64(uint64(am)>>(uint(t)%64)) ^ am) * u
	fm = *(*int64)(unsafe.Add(a, uint32(y)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = (fm ^ int64(uint64(aq)>>(uint(t)%64)) ^ aq) * u
	dR = ay + C<<6
	az = dG - C
	if uint32(ax) <= uint32(az) {
		dF = f
		ay = dR
		C = ax
		dG = az
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = 0
	I = dR
	dS = f
	D = az
B:
	if D != 0 {
		goto C
	}
	J = I
D:
	z = J + -64
	fD = *(*int64)(unsafe.Add(a, uint32(z)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+504)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(z)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(z)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+488)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(z)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+480)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+472)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+464)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+456)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(l0)+448)) = fK
	E = ar - J
	d3 = J
	goto j
w:
	I = A
	dS = dD
	D = aw
	goto B
y:
	eR = *(*int64)(unsafe.Add(a, uint32(l0)))
	eS = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	eV = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	eW = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	eX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aj = eY
	ak = eX
	al = eU
	am = eT
	an = eW
	ao = eV
	ap = eR
	aq = eS
	goto A
C:
	fn = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	fo = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	fp = *(*int64)(unsafe.Add(a, uint32(l0)))
	fq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fs = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	ft = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	dT = D
	e = I
	ct = fu
	cu = ft
	cv = fq
	cw = fp
	cx = fs
	cy = fr
	cz = fn
	cA = fo
	j = dS
E:
	cB = *(*int64)(unsafe.Add(a, uint32(e)))
	cC = cv + cB
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	fv = *(*int64)(unsafe.Add(a, uint32(j)))
	cD = cB ^ fv
	v = 4294967295
	w = 32
	cE = cD&v*int64(uint64(cD)>>(uint(w)%64)) + cw
	*(*int64)(unsafe.Add(a, uint32(l0))) = cE
	dU = 8
	cF = *(*int64)(unsafe.Add(a, uint32(e+dU)))
	cG = cE + cF
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	dV = j + dU
	fw = *(*int64)(unsafe.Add(a, uint32(dV)))
	cH = cF ^ fw
	cI = cH&v*int64(uint64(cH)>>(uint(w)%64)) + cC
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cI
	dW = 16
	cJ = *(*int64)(unsafe.Add(a, uint32(e+dW)))
	cK = ct + cJ
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cK
	fx = *(*int64)(unsafe.Add(a, uint32(j+dW)))
	cL = cJ ^ fx
	cM = cL&v*int64(uint64(cL)>>(uint(w)%64)) + cu
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cM
	dX = 24
	cN = *(*int64)(unsafe.Add(a, uint32(e+dX)))
	cO = cM + cN
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = cO
	fy = *(*int64)(unsafe.Add(a, uint32(j+dX)))
	cP = cN ^ fy
	cQ = cP&v*int64(uint64(cP)>>(uint(w)%64)) + cK
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = cQ
	dY = 32
	cR = *(*int64)(unsafe.Add(a, uint32(e+dY)))
	cS = cx + cR
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cS
	fz = *(*int64)(unsafe.Add(a, uint32(j+dY)))
	cT = cR ^ fz
	cU = cT&v*int64(uint64(cT)>>(uint(w)%64)) + cy
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cU
	dZ = 40
	cV = *(*int64)(unsafe.Add(a, uint32(e+dZ)))
	cW = cU + cV
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = cW
	fA = *(*int64)(unsafe.Add(a, uint32(j+dZ)))
	cX = cV ^ fA
	cY = cX&v*int64(uint64(cX)>>(uint(w)%64)) + cS
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = cY
	d0 = 48
	cZ = *(*int64)(unsafe.Add(a, uint32(e+d0)))
	c0 = cA + cZ
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c0
	fB = *(*int64)(unsafe.Add(a, uint32(j+d0)))
	c1 = cZ ^ fB
	c2 = c1&v*int64(uint64(c1)>>(uint(w)%64)) + cz
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c2
	d1 = 56
	c3 = *(*int64)(unsafe.Add(a, uint32(e+d1)))
	c4 = c2 + c3
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c4
	fC = *(*int64)(unsafe.Add(a, uint32(j+d1)))
	c5 = c3 ^ fC
	c6 = c5&v*int64(uint64(c5)>>(uint(w)%64)) + c0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = c6
	d2 = dT - 1
	if d2 != 0 {
		dT = d2
		e = e - -64
		ct = cQ
		cu = cO
		cv = cI
		cw = cG
		cx = cY
		cy = cW
		cz = c4
		cA = c6
		j = dV
		goto E
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = fP + D
	J = I + D<<6
	goto D
}
func Fn4895(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4887(m, a6, D+16, a7)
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
	bD = Fn4882(m, l0, bC, 0)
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
	bL = Fn4873(m, l0, Z, Z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if bL == -1 {
		goto A
	}
	u = Fn4871(m, l0, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = -1
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = Fn7359(m, b+440, u, bU)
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
	f = Fn9149(m, ac, ad, ad)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if f == 0 {
		goto G
	}
	ah = Fn9183(m, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	if ah == 0 {
		goto H
	}
	ch = Fn9246(m, u)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aj = 0
	cj = Fn4873(m, l0, aj, aj)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == -1 {
		goto I
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn9155(m, cs+24, f)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(l0)))
	cw = Fn9253(m, u, cu, cv, 0)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	if cw == 0 {
		goto J
	}
	Fn9157(m, f)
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
	cD = Fn11843(m, cz, 0, 9274691, b+320)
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
	Fn27785(m, b+472, b+476, O, b+480)
	a = m.M
	fC = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	bc = Fn27782(m, a2+fC, n)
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
	dd = Fn9240(m, dc, b+408, 30)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd != 30 {
		goto O
	}
	dl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = Fn9240(m, dl, b+344, 46)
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
	aB = Fn9240(m, dv, aA+16, y)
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
	eb = Fn9240(m, ea, aJ+16, aK)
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
	eh = Fn11843(m, ed, 0, 9277481, b+128)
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
	cO = Fn9156(m, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cR = Fn9246(m, cQ)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	Fn9157(m, f)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	ar = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cV = Fn9248(m, cU, ar, 2)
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
	cZ = Fn9248(m, cY, as, as)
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
	cG = Fn9248(m, ap, cF, 0)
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
	cM = Fn11843(m, cI, 0, 9277941, b+336)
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
	bA = Fn9230(m, s, 3)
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
	bJ = Fn11843(m, bF, 0, 9277134, b)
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
	bR = Fn11843(m, bN, 0, 9277941, b+t)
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
	ab = 8510122
	goto D
E:
	ac = 8790832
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
	b7 = Fn11843(m, ag, 0, 9276049, b+256)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ae
	b5 = Fn11843(m, ag, 0, 9275992, b+272)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto b
H:
	Fn9152(m, f)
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
	cf = Fn11843(m, cb, 0, 9277860, b+288)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
I:
	Fn9152(m, f)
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
	cq = Fn11843(m, cm, 0, 9277941, b+304)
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
	Fn4819(m, x)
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
	dj = Fn11843(m, df, 0, 9276285, b+240)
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
	ds = Fn11843(m, do, 0, 9277582, b+224)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto b
j:
	ej = *(*int32)(unsafe.Add(a, uint32(l1)))
	ek = Fn9240(m, ej, b+390, 18)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek != 18 {
		goto V
	}
	es = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = Fn9240(m, es, b+390, 18)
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
	fq = Fn11843(m, fm, 0, 9278013, b+48)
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
	dE = Fn9240(m, dD, 9215187, 1)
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
	dN = Fn9240(m, dM, aE+16, aF)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != aF {
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dW = Fn9240(m, dV, 9215187, 1)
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
	d2 = Fn11843(m, dY, 0, 9277271, b+160)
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
	dB = Fn11843(m, dx, 0, 9277377, b+208)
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
	dK = Fn11843(m, dG, 0, 9277377, b+192)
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
	dT = Fn11843(m, dP, 0, 9277271, b+176)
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
	d8 = Fn11843(m, d4, 0, 9277671, b+144)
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
	eq = Fn11843(m, em, 0, 9276197, b+112)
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
	ez = Fn11843(m, ev, 0, 9276107, b+96)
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
	ft = Fn9240(m, fs, A+16, a0)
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
	fz = Fn11843(m, fv, 0, 9277770, b+32)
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
	eM = Fn4882(m, l0, eL, 0)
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
	eO = Fn4873(m, l0, aT, aT)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn4871(m, l0, 0)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	eT = *(*int32)(unsafe.Add(a, uint32(l0)))
	eU = Fn9253(m, eQ, eS, eT, 0)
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
	e0 = Fn11843(m, eW, 0, 9277073, b - -64)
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
	e9 = Fn9230(m, z, 3)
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
	e3 = Fn9230(m, e2, 3)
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
	eD = Fn9253(m, aQ, eB, eC, 0)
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
	eJ = Fn11843(m, eF, 0, 9277199, b+80)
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
	fk = Fn9253(m, aX, fj, aW, 0)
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
func Fn7188(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b1, b, aG, b2, af, b3, aH, b4, b5, ag, aI, b6, b7, b8, K int32
	var b9, aJ, ca, cb, aK, L, cc, cd, ce, aL, ah, B, cf, ai, aM, aN int32
	var aO, cg, aj, c, N, ch, d, ci, cj, e, ck, aP, aQ, aR, aS, aT int32
	var cl, O, P, cm, aU, aV, aW, s, t, aX, C, cn, aY, aZ, co, cp int32
	var cq, cr, cs, j, ct, cu, r, a0, cv, a1, cw, cx, k, Q, cy, ak int32
	var a2, R, cz, a3, a4, cA, S, a5, cB, a6, cC, a7, cD, cE, l, cF int32
	var a8, al, a9, T, cG, U, ba, cH, cI, bb, cJ, cK, cL, cM, cN, am int32
	var bc, cO, cP, cQ, n, u, cR, V, bd, W, cS, D, an, cT, cU, cV int32
	var ao, be, cW, cX, cY, o, v, cZ, X, bf, Y, c0, E, ap, c1, bg int32
	var c2, c3, c4, aq, bh, c5, c6, c7, bi, bj, p, c8, ar, bk, F, f int32
	var w, bl, c9, G, as, bm, Z, bn, bo, bp, bq, aa, br, at, bs, da int32
	var bt, bu, bv, ab, db, dc, bw, H, dd, au, bx, de, df, dg, by, bz int32
	var q, dh, av, bA, bB, bC, g, x, bD, di, I, aw, bE, ac, bF, bG int32
	var bH, bI, ad, bJ, ax, bK, dj, bL, bM, bN, ae, dk, dl, bO, dm, dn int32
	var do, dp, dq, dr, bP, bQ, ay, az, aA, aB, ds int32
	var y, h, bR, aC, bS, aD, i, z, A, bT, aE, dt, bU, du, bV, dv float64
	var bW, dw, bX, aF, dx, bY, dy, bZ, dz, b0, dA, dB float64
	_, _, _ = cL, c3, do
	J = 0
	b1 = m.G0
	b = b1 - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = J
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aG&-2 != 2 {
		goto n
	}
	af = l0 + 48
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if uint32((b3-4)&255) <= 2 {
		goto o
	}
	aH = 1
	b4 = Fn9553(m, af, b+252, aH)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 == 0 {
		bP = aH
		bQ = af
		goto g
	}
p:
	ag = l0 - -64
	aI = 2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if uint32((b6-4)&255) <= uint32(aI) {
		goto q
	}
	b7 = Fn9553(m, ag, b+248, 2)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		bP = aI
		bQ = ag
		goto g
	}
r:
	if aG == 2 {
		goto h
	}
	K = l0 + 80
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b9&254 == 4 {
		goto s
	}
	aJ = 3
	ca = Fn9552(m, K, b+244, aJ)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca != 0 {
		goto h
	}
	ay = 22
	az = aJ
	aA = K
	aB = 9
i:
	Fn9525(m, aB, az, 0, ay, aA)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
b:
	m.G0 = b + 256
	return
n:
	Fn9524(m, 2, 3)
	a = m.M
	b2 = m.ExcPending
	if b2 == 0 {
		ay = 0
		az = J
		aA = J
		aB = 1
		goto i
	}
a:
	return
g:
	ay = 24
	az = bP
	aA = bQ
	aB = 9
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = af
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ag
	goto r
j:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+252))
	d = Fn7189(m, ch, 1, b+212, b+216)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	e = Fn7189(m, cj, 2, b+196, b+200)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if base.B2i32(uint32(e) < 6)&base.B2i32(uint32(d) <= 5) == 0 {
		goto t
	}
	aU = d
	aV = e
u:
	aW = 5
	if aj|(base.B2i32(aV == aW)|base.B2i32(aU == aW)) == 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+212))
	t = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if s <= t {
		goto v
	}
	aX = s - t
	if uint32(aX) < uint32(c) {
		goto c
	}
	C = base.I32_div_u_s(aX, c)
	if uint32(C) < 33554431 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b+128))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(b+120))) = base.I64_extend_i32_u(C)
	*(*int32)(unsafe.Add(a, uint32(b+112))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_u(C - 33554431)
	Fn11873(m, 9215625, b+96)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto b
k:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if cc == 5 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	if B < 0 {
		goto y
	}
	ai = B
z:
	aM = ai
	aN = int32(uint32(B) >> 31)
	aD = base.F64_convert_i32_u(ai)
	aO = 0
A:
	if base.F64_ne(aD, float64(0)) != 0 {
		aj = aO
		c = aM
		N = aN
		i = aD
		goto j
	}
	Fn9533(m, 3, 9211939, 0)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto b
h:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if aK != 0 {
		L = aK
		goto k
	}
	aj = 0
	c = 1
	N = J
	i = float64(1)
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = K
	L = K
	goto k
x:
	y = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.F64_eq(base.F64_abs(y), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto B
	}
	if base.F64_ne(y, y) != 0 {
		goto C
	}
	aL = base.F64_lt(y, float64(0))
	if aL != 0 {
		goto D
	}
	h = y
E:
	if base.F64_gt(h, float64(2.147483647e+09))|base.F64_lt(h, float64(-2.147483648e+09)) != 0 {
		goto F
	}
	ah = base.I32_trunc_sat_f64_s(h)
G:
	aM = ah
	aN = aL
	aD = h
	aO = base.F64_ne(base.F64_convert_i32_s(ah), h)
	goto A
B:
	Fn9533(m, 3, 8934438, 0)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	goto b
C:
	Fn9533(m, 3, 8934400, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto b
D:
	h = base.F64_neg(y)
	goto E
F:
	bR = float64(4.294967296e+09)
	aC = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), bR)), h)
	if base.F64_lt(aC, float64(0)) != 0 {
		goto H
	}
	bS = aC
I:
	ah = base.I32_trunc_sat_f64_u(bS)
	goto G
H:
	bS = base.F64_add(base.F64_ceil(aC), bR)
	goto I
y:
	if B != -2147483648 {
		ai = 0 - B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -2147483648
	Fn9533(m, 3, 8956343, b+192)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto b
c:
	Fn9533(m, 3, 9238482, 0)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
e:
	Fn9533(m, 3, 8551128, 0)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto b
v:
	if s < t {
		goto J
	}
	bO = Fn11253(m)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 4
	dn = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dn
	do = Fn11301(m, bO, b+224)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto b
w:
	aq = C + 1
	bh = Fn11256(m, aq)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	c6 = Fn11263(m, bh)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 == -1 {
		goto b
	}
	bi = 3
	bj = aq & bi
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bk = c8 + ar<<4
	if uint32(C) < uint32(bi) {
		goto K
	}
	F = 0
	f = bk
	w = F
	bl = F
L:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(f+8))) = G
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 + w
	as = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(f+56))) = G
	*(*int32)(unsafe.Add(a, uint32(f+40))) = G
	*(*int32)(unsafe.Add(a, uint32(f+24))) = G
	*(*int32)(unsafe.Add(a, uint32(f+48))) = as + (w + c*-3)
	*(*int32)(unsafe.Add(a, uint32(f+32))) = as + (w + (F - c<<1))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = as + (w + (F - c))
	bm = f - -64
	Z = bl - G
	if F-aq&67108860 != Z {
		f = bm
		w = w - c<<2
		bl = Z
		goto L
	}
	bn = ar - Z
	if bj == 0 {
		ab = bn
		goto M
	}
	bo = bm
	bp = bn
	bq = 0 - Z
N:
	aa = bo
	br = bp
	at = 0 - bq*c
	bs = bj
O:
	da = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(aa+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(aa))) = da + at
	bt = 1
	bu = br + bt
	bv = bs - bt
	if bv != 0 {
		aa = aa + 16
		br = bu
		at = at - c
		bs = bv
		goto O
	}
	ab = bu
M:
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ab
	dc = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dc + (ab - db)
	goto b
P:
	if base.F64_lt(z, A) != 0 {
		goto Q
	}
	bg = Fn11253(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 5
	dB = *(*float64)(unsafe.Add(a, uint32(b)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = dB
	c3 = Fn11301(m, bg, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto b
R:
	dt = Fn7673(m, aE, 0, 1)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	am = base.I32_trunc_sat_f64_u(dt)
	bc = Fn11256(m, am)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bc
	cP = Fn11263(m, bc)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if am == 0 {
		goto S
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+216))
	du = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ge(bU, du) == 0 {
		goto T
	}
	cR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	V = cR + u<<4
	bd = 0
	bV = bU
U:
	*(*float64)(unsafe.Add(a, uint32(V))) = bV
	*(*int32)(unsafe.Add(a, uint32(V+8))) = 5
	W = bd + 1
	if uint32(am) <= uint32(W) {
		goto V
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+216))
	bW = base.F64_sub(dv, base.F64_mul(i, base.F64_convert_i32_u(W)))
	dw = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_ge(bW, dw) != 0 {
		V = V + 16
		bd = W
		bV = bW
		goto U
	}
V:
	cS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	D = u + W
	an = cS
l:
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cT + (D - an)
	goto b
W:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if uint32(r) < uint32(j) {
		goto X
	}
	if uint32(j) < uint32(r) {
		goto Y
	}
	bb = Fn11253(m)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 6
	cK = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cK
	cL = Fn11301(m, bb, b+224)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
d:
	z = *(*float64)(unsafe.Add(a, uint32(b)+216))
	A = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_gt(z, A) == 0 {
		goto P
	}
	bT = base.F64_sub(z, A)
	if base.F64_lt(bT, i) != 0 {
		goto c
	}
	aE = base.F64_add(base.F64_div(bT, i), float64(1))
	if base.F64_ge(aE, float64(3.3554432e+07)) == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(b+24))) = i
	*(*float64)(unsafe.Add(a, uint32(b+16))) = z
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(aE, float64(-3.3554432e+07))
	Fn11873(m, 8771965, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto b
Z:
	if aj == 0 {
		goto W
	}
	aY = 6
	if base.B2i32(d != aY)&base.B2i32(e != aY) != 0 {
		goto d
	}
	aZ = 0
	Fn8924(m, aZ, 2, 9211203, aZ)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, _consts[2]))
	if cp != 0 {
		goto b
	}
	goto d
t:
	if base.B2i32(5 < uint32(e))&base.B2i32(6 <= uint32(d)) != 0 {
		goto Z
	}
	if uint32(d) <= 5 {
		goto aa
	}
	if 5 < uint32(e) {
		O = d
		P = e
		goto f
	}
	aQ = 4
	if d == 7 {
		O = aQ
		P = e
		goto f
	}
	aR = aQ
	aS = e
	aT = 9211305
ab:
	Fn8924(m, 0, 2, aT, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	O = aR
	P = aS
f:
	cm = *(*int32)(unsafe.Add(a, _consts[2]))
	if cm != 0 {
		goto b
	}
	aU = O
	aV = P
	goto u
aa:
	aP = 4
	if e == 7 {
		O = d
		P = aP
		goto f
	}
	aR = d
	aS = aP
	aT = 9211438
	goto ab
X:
	a0 = j - r
	if a0 < c {
		goto c
	}
	cv = base.I32_div_s(a0, c)
	a1 = Fn11256(m, cv+1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a1
	Fn11262(m, a1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(j) < uint32(r) {
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ak = j
	a2 = Q
	R = cy + Q<<4
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(ak&255<<2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(R))) = cz
	a3 = a2 + 1
	a4 = ak - c
	if r <= a4 {
		ak = a4
		a2 = a3
		R = R + 16
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	S = a3
	a5 = cA
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = cB + (S - a5)
	goto b
ac:
	S = Q
	a5 = Q
	goto ae
Y:
	if N != 0 {
		goto e
	}
	a6 = r - j
	if a6 < c {
		goto c
	}
	cC = base.I32_div_s(a6, c)
	a7 = Fn11256(m, cC+1)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = a7
	Fn11262(m, a7)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	al = j
	a9 = a8
	T = cF + a8<<4
af:
	cG = *(*int32)(unsafe.Add(a, uint32(al&255<<2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 6
	*(*int32)(unsafe.Add(a, uint32(T))) = cG
	U = a9 + 1
	ba = al + c
	if ba <= r {
		al = ba
		a9 = U
		T = T + 16
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	cI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cI - cH + U
	goto b
S:
	D = u
	an = u
	goto l
T:
	D = u
	an = u
	goto l
Q:
	if N != 0 {
		goto e
	}
	bX = base.F64_sub(A, z)
	if base.F64_lt(bX, i) != 0 {
		goto c
	}
	aF = base.F64_add(base.F64_div(bX, i), float64(1))
	if base.F64_ge(aF, float64(3.3554432e+07)) != 0 {
		goto ag
	}
	dx = Fn7673(m, aF, 0, 1)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	ao = base.I32_trunc_sat_f64_u(dx)
	be = Fn11256(m, ao)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = be
	cX = Fn11263(m, be)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if cX == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ao == 0 {
		goto ah
	}
	bY = *(*float64)(unsafe.Add(a, uint32(b)+216))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_le(bY, dy) == 0 {
		goto ai
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	X = cZ + v<<4
	bf = 0
	bZ = bY
aj:
	*(*float64)(unsafe.Add(a, uint32(X))) = bZ
	*(*int32)(unsafe.Add(a, uint32(X+8))) = 5
	Y = bf + 1
	if uint32(ao) <= uint32(Y) {
		goto ak
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+216))
	b0 = base.F64_add(base.F64_mul(i, base.F64_convert_i32_u(Y)), dz)
	dA = *(*float64)(unsafe.Add(a, uint32(b)+200))
	if base.F64_le(b0, dA) != 0 {
		X = X + 16
		bf = Y
		bZ = b0
		goto aj
	}
ak:
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	E = v + Y
	ap = c0
m:
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = c1 + (E - ap)
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(b+80))) = 4719772409484279808
	*(*float64)(unsafe.Add(a, uint32(b+72))) = i
	*(*float64)(unsafe.Add(a, uint32(b - -64))) = A
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_add(aF, float64(-3.3554432e+07))
	Fn11873(m, 8771965, b+48)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto b
ah:
	E = v
	ap = v
	goto m
ai:
	E = v
	ap = v
	goto m
K:
	bo = bk
	bp = ar
	bq = 0
	goto N
J:
	if N != 0 {
		goto e
	}
	bw = t - s
	if uint32(bw) < uint32(c) {
		goto c
	}
	H = base.I32_div_u_s(bw, c)
	if 33554431 <= uint32(H) {
		goto al
	}
	au = H + 1
	bx = Fn11256(m, au)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = bx
	df = Fn11263(m, bx)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	if df == -1 {
		goto b
	}
	by = 3
	bz = au & by
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	dh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	av = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bA = dh + av<<4
	bB = 0
	if uint32(by) <= uint32(H) {
		goto am
	}
	bG = bA
	bH = av
	bI = bB
an:
	ad = bG
	bJ = bH
	ax = bI * c
	bK = bz
ao:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj + ax
	bL = 1
	bM = bJ + bL
	bN = bK - bL
	if bN != 0 {
		ad = ad + 16
		bJ = bM
		ax = ax + c
		bK = bN
		goto ao
	}
	ae = bM
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ae
	dl = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = dl + (ae - dk)
	goto b
al:
	*(*int64)(unsafe.Add(a, uint32(b+176))) = 33554432
	*(*int64)(unsafe.Add(a, uint32(b+168))) = base.I64_extend_i32_u(H)
	*(*int32)(unsafe.Add(a, uint32(b+160))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = base.I64_extend_i32_u(H - 33554431)
	Fn11873(m, 9215625, b+144)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
am:
	bC = 0
	g = bA
	x = bB
	bD = bC
aq:
	di = *(*int32)(unsafe.Add(a, uint32(b)+212))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = di + x
	aw = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(g+56))) = I
	*(*int32)(unsafe.Add(a, uint32(g+40))) = I
	*(*int32)(unsafe.Add(a, uint32(g+24))) = I
	*(*int32)(unsafe.Add(a, uint32(g+48))) = aw + (x + c*3)
	*(*int32)(unsafe.Add(a, uint32(g+32))) = aw + (x + c<<1)
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aw + (x + c)
	bE = g - -64
	ac = bD - I
	if bC-au&67108860 != ac {
		g = bE
		x = x + c<<2
		bD = ac
		goto aq
	}
	bF = av - ac
	if bz == 0 {
		ae = bF
		goto ap
	}
	bG = bE
	bH = bF
	bI = 0 - ac
	goto an
}
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, ae, i, o, af, ag, ah, ai, aj, ak, al, am, an, y, ao, ap int32
	var g, d, aq, c, z, ar, s, A, B, h, as, t, C, at, au, D int32
	var E, av, aw, ax, ay, az, b, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, u, aM, aN, aO, F, aP, G, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, l, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, H, bI, I, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var J, bV, bW, bX, bY, v, bZ, b0, b1, b2, b3, b4, b5, K, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, L, cm int32
	var cn, co, cp, cq, cr, N, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, O, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, e, P, cY, cZ, c0, c1, w, c2, Q int32
	var x, R, c3, S, n, k, T, p, c4, c5, c6, U, q, V, W, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, r, X, Y int32
	var dl, dm, dn, Z, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aa int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, j, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, ab, d5, d6, d7, d8, d9, ea, ac, eb, ec, ed, ee, ef, ad, eg int32
	var eh, ei, ej, ek, el, em int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ag, am, ay, aA, aD, aK, aN, aQ, aT, aV, aX, aZ, a1, a3, a5, a7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9, bb, bd, bf, bh, bj, bl, bn, bp, br, bt, bv, bx, bz, bB, bD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bF, bJ, bL, bN, bP, bR, bT, bV, bX, bZ, b1, b3, b6, b9, cc, cf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ci, ck, cs, cy, cD, cK, cP, cT, c8, da, de, dj, dl, do, du, dz
	_, _, _, _, _, _, _, _ = dI, dP, dR, dY, d3, eb, eg, el
	f = 0
	ae = m.G0
	i = ae - 48
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	if l3&32 != 0 {
		goto r
	}
s:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aj = base.I32_div_s(l2-ai, int32(28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aj
	ak = Fn27900(m, o, 8430052, i+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(i))) = 5 - ak
	am = Fn27900(m, o, 8988942, i)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if l3&8 == 0 {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if y == 0 {
		g = l4
		d = f
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ap = base.I32_div_s(l2-ao, int32(28))
	g = l4
	d = y + ap*36
g:
	aq = m.G0
	c = aq - 240
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if 213 < uint32(z) {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[10])))
	s = ar
w:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if uint32(A) < 214 {
		goto x
	}
	B = 0
y:
	h = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[11])))
	if d != 0 {
		goto z
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if D&14 == 0 {
		goto h
	}
	E = D
A:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9364(m, l0, E, int32(uint32(av)>>4)-3)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
B:
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	ay = Fn27911(m, 9295227, 3, 1, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
h:
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	if s != 0 {
		goto C
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = aC
	aD = Fn27900(m, b, 8949629, c+224)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
D:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if aF&252 == 204 {
		goto E
	}
F:
	u = h & 251658240
	switch int32(uint32(u)>>24) - 1 {
	case 0:
		goto G
	default:
	case 3:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto K
	case 10:
		goto L
	}
	if h&65536 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if v&2 != 0 {
		goto M
	}
	if v&4 != 0 {
		goto N
	}
	if v&8 == 0 {
		goto f
	}
	b3 = Fn27911(m, 9235863, 14, 1, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
f:
	if h&131072 != 0 {
		goto O
	}
P:
	if h&524288 == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = int32(uint32(b8) >> 2)
	b9 = Fn27900(m, b, 8433154, c+160)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if cb&2 != 0 {
		goto j
	}
	cc = Fn27911(m, 9239746, 9, 1, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
j:
	if h&1048576 == 0 {
		goto k
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if ce&1 == 0 {
		goto k
	}
	cf = Fn27911(m, 9236630, 6, 1, b)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
k:
	if h&6291456 == 0 {
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	switch ch&3 - 1 {
	case 0:
		goto Q
	case 1:
		goto R
	default:
	}
b:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if L == 1 {
		goto S
	}
	if L&14 != 0 {
		goto T
	}
	if h&240 == 32 {
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = cR
	Fn9368(m, l2, c+156, h&255)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	e = f
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	if P == 1 {
		goto V
	}
	if P&14 != 0 {
		goto W
	}
	if h&61440 == 8192 {
		goto X
	}
	dK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dK
	Fn9368(m, l2, c+124, int32(uint32(h)>>8)&255)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	j = e
d:
	if u != 50331648 {
		goto i
	}
	if l1 == 0 {
		goto l
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW+j<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dX
	dY = Fn27900(m, b, 8949762, c+16)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if ab == 1 {
		goto Y
	}
	if d == 0 {
		goto e
	}
	if ab&14 == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac < 0 {
		goto e
	}
	eb = Fn27903(m, 32, b)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9365(m, l0, g, ac, ed, int32(uint32(ee)>>4)-3, l3)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ad < 0 {
		goto e
	}
	eg = Fn27911(m, 9295117, 4, 1, b)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9365(m, l0, g, ad, ei, int32(uint32(ej)>>4)-3, l3)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
e:
	m.G0 = c + 240
	el = Fn27903(m, 10, o)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	m.G0 = i + 48
	return
r:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = af
	ag = Fn27900(m, o, 9290484, i+32)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto s
	}
a:
	return
t:
	g = 0
	d = f
	goto g
u:
	g = 0
	d = f
	goto g
v:
	s = 0
	goto w
x:
	B = A
	goto y
z:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 <= as {
		goto h
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if t&14 == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if C < 0 {
		E = t
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9365(m, l0, g, C, t, int32(uint32(at)>>4)-3, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto B
C:
	aA = Fn27904(m, s+5, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto D
E:
	aG = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = aJ + 16
	aK = Fn27900(m, b, 9233377, c+208)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto F
L:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if J == 2 {
		goto Z
	}
	if J&1 == 0 {
		goto b
	}
	bX = Fn27911(m, 9235024, 11, 1, b)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
J:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if base.I32_popcnt(I) != 1 {
		goto aa
	}
	switch base.I32_ctz(I) {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto ad
	case 3:
		goto ae
	case 4:
		goto af
	default:
	}
aa:
	bT = Fn27911(m, 9246673, 6, 1, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
K:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l <= 127 {
		goto ag
	}
	if l == 128 {
		goto ah
	}
	if l == 256 {
		goto ai
	}
	if l != 512 {
		goto m
	}
	bl = Fn27911(m, 9238176, 11, 1, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto b
I:
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	switch aS - 1 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto ar
	default:
	case 11:
		goto as
	case 13:
		goto at
	case 16:
		goto au
	case 17:
		goto av
	}
	bj = Fn27911(m, 9246673, 6, 1, b)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
H:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if 213 < uint32(F) {
		goto aw
	}
	aP = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[10])))
	G = aP
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = G + 5
	aQ = Fn27900(m, b, 9233376, c+192)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
G:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = aM
	aN = Fn27900(m, b, 8433154, c+176)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
aw:
	G = 0
	goto ax
au:
	bh = Fn27911(m, 9234086, 8, 1, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
at:
	bf = Fn27911(m, 9238860, 7, 1, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
as:
	bd = Fn27911(m, 9237670, 11, 1, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
av:
	bb = Fn27911(m, 9235597, 7, 1, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
ar:
	a9 = Fn27911(m, 9238176, 11, 1, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto b
aq:
	a7 = Fn27911(m, 9230083, 9, 1, b)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
ap:
	a5 = Fn27911(m, 9227246, 8, 1, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
ao:
	a3 = Fn27911(m, 9236416, 9, 1, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
an:
	a1 = Fn27911(m, 9237633, 9, 1, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
am:
	aZ = Fn27911(m, 9236349, 7, 1, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
al:
	aX = Fn27911(m, 9236875, 7, 1, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
ak:
	aV = Fn27911(m, 9236954, 8, 1, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
aj:
	aT = Fn27911(m, 9235637, 7, 1, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
m:
	bF = Fn27911(m, 9107954, 5, 1, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = 0
	Fn9366(m, bH, H, H, l3)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto b
ay:
	bD = Fn27911(m, 9235597, 7, 1, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	goto b
ai:
	bB = Fn27911(m, 9230083, 9, 1, b)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto b
ah:
	bz = Fn27911(m, 9227246, 8, 1, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
az:
	bx = Fn27911(m, 9236416, 9, 1, b)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto b
aA:
	bv = Fn27911(m, 9237633, 9, 1, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
aB:
	bt = Fn27911(m, 9236349, 7, 1, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
aC:
	br = Fn27911(m, 9236875, 7, 1, b)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
aD:
	bp = Fn27911(m, 9236954, 8, 1, b)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto b
aE:
	bn = Fn27911(m, 9235637, 7, 1, b)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
ag:
	switch l - 2 {
	case 0:
		goto aE
	default:
		goto m
	case 2:
		goto aD
	case 6:
		goto aC
	case 10:
		goto ay
	case 14:
		goto aB
	case 30:
		goto aA
	case 62:
		goto az
	}
af:
	bR = Fn27911(m, 9238188, 15, 1, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
ae:
	bP = Fn27911(m, 9237278, 10, 1, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto b
ad:
	bN = Fn27911(m, 9238204, 15, 1, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto b
ac:
	bL = Fn27911(m, 9238102, 10, 1, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto b
ab:
	bJ = Fn27911(m, 9235765, 7, 1, b)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto b
Z:
	bV = Fn27911(m, 9236883, 8, 1, b)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto b
M:
	bZ = Fn27911(m, 9235853, 9, 1, b)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto f
N:
	b1 = Fn27911(m, 9235844, 8, 1, b)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto f
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if b5&1 != 0 {
		goto aF
	}
	K = 9229779
aG:
	b6 = Fn27911(m, K, 8, 1, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto P
aF:
	K = 9226341
	goto aG
R:
	ck = Fn27911(m, 9236892, 12, 1, b)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto b
Q:
	ci = Fn27911(m, 9236630, 6, 1, b)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto b
S:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cm&2 != 0 {
		goto aH
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9363(m, cp+cq<<4)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = f
	goto c
aH:
	cn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9363(m, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e = f
	goto c
aI:
	cT = Fn27903(m, 32, b)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9364(m, l0, cV, int32(uint32(cW)>>4)-3)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e = f
	goto c
T:
	if d == 0 {
		goto aI
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= N {
		goto aJ
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= cx {
		goto n
	}
	cy = Fn27903(m, 32, b)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9364(m, l0, cA, int32(uint32(cB)>>4)-3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
n:
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O < 0 {
		e = f
		goto c
	}
	cD = Fn27911(m, 9295117, 4, 1, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cG = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9365(m, l0, g, O, cF, int32(uint32(cG)>>4)-3, l3)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e = f
	goto c
aJ:
	cs = Fn27903(m, 32, b)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	cv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9365(m, l0, g, N, cu, int32(uint32(cv)>>4)-3, l3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto n
U:
	if l1 != 0 {
		goto aK
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	cO = base.I32_div_s(cM-cN, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cO
	cP = Fn27900(m, b, 8430051, c+128)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	e = f
	goto c
aK:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = cJ
	cK = Fn27900(m, b, 8949762, c+144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e = 1
	goto c
l:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d2 = base.I32_div_s(l2+d0-d1, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c))) = d2
	d3 = Fn27900(m, b, 8430051, c)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto i
V:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if cY&2 != 0 {
		goto aL
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = c0 + c1<<4
aM:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	Q = c2 - 187
	if 8 < uint32(Q) {
		goto o
	}
	if int32(1)<<(uint(Q)%32)&259 == 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R != 0 {
		goto aN
	}
	Y = e
aO:
	dl = Fn27911(m, 9156862, 9, 1, b)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	j = Y
	goto d
aL:
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = cZ
	goto aM
o:
	Fn9363(m, w)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	j = e
	goto d
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	S = R
	n = e
	k = c3
	T = f
	p = f
aP:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if c4&4 != 0 {
		goto aQ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	U = c6
	q = c5
	V = p
	W = k + 24
aR:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if c7 == 0 {
		r = n
		goto p
	}
	if q != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = U
	da = Fn27900(m, b, 9157909, c - -64)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
aT:
	if l1 != 0 {
		goto aU
	}
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	di = base.I32_div_s(l2+dg-dh, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = di
	dj = Fn27900(m, b, 9225774, c+32)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	r = n
p:
	X = S - 1
	if X != 0 {
		S = X
		n = r
		k = W
		T = q
		p = V
		goto aP
	}
	Y = r
	goto aO
aQ:
	U = p
	q = T
	V = p + 1
	W = k + 16
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = q + 16
	c8 = Fn27900(m, b, 9158221, c+80)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aT
aU:
	dc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc+n<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dd
	de = Fn27900(m, b, 9225865, c+48)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	r = n + 1
	goto p
aV:
	dR = Fn27903(m, 32, b)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9364(m, l0, dT, int32(uint32(dU)>>4)-3)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	j = e
	goto d
W:
	if d == 0 {
		goto aV
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= Z {
		goto aW
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 0 <= dt {
		goto q
	}
	du = Fn27903(m, 32, b)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dx = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9364(m, l0, dw, int32(uint32(dx)>>4)-3)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
q:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa < 0 {
		j = e
		goto d
	}
	dz = Fn27911(m, 9295117, 4, 1, b)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9365(m, l0, g, aa, dB, int32(uint32(dC)>>4)-3, l3)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	j = e
	goto d
aW:
	do = Fn27903(m, 32, b)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9365(m, l0, g, Z, dq, int32(uint32(dr)>>4)-3, l3)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto q
aX:
	dM = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dO = base.I32_div_s(dM-dN, int32(28))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dO
	dP = Fn27900(m, b, 8430051, c+96)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if u != 50331648 {
		goto i
	}
	goto l
X:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if dE == 107 {
		goto aY
	}
aZ:
	if l1 == 0 {
		goto aX
	}
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dH
	dI = Fn27900(m, b, 8949762, c+112)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	j = e + 1
	goto d
aY:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if dF&1 != 0 {
		j = e
		goto d
	}
	goto aZ
Y:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if d5&2 != 0 {
		goto a0
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9363(m, d8+d9<<4)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto e
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn9363(m, d6)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11213(m *base.Module, l0 int32, l1 int32) {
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
	Fn11817(m, x, b+4, b)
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
	dr = Fn11212(m, R)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	a8 = dr
	a9 = 0
	goto ab
ac:
	dw = Fn11212(m, E)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	aw = dw
	bb = 0
	goto ad
af:
	dz = Fn11212(m, T)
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
	dF = Fn11212(m, V)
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
	dP = Fn11212(m, Z)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bp = dP
	bq = 0
	goto T
D:
	dR = Fn11212(m, c)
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
	Fn11816(m, l, b+12, b+8)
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
	bv = *(*int32)(unsafe.Add(a, _consts[13]))
	if bv != 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, _consts[14]))
	dZ = *(*int32)(unsafe.Add(a, _consts[15]))
	if bw != dZ {
		goto aK
	}
	Fn11208(m)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, _consts[14]))
	d1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if bx == d1 {
		r = n
		s = o
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bx + 1
	K = bx
y:
	d2 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(d2+K<<2))) = aO
	d3 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cx = 524288
	if uint32(cx) <= uint32(K) {
		goto aL
	}
	cy = K
aM:
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = d3&-1073740801 + cy<<10
	d4 = 25639960
	d5 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = d5 + 1
	r = n
	s = o
	goto d
aJ:
	dX = *(*int32)(unsafe.Add(a, _consts[16]))
	cw = 2
	dY = *(*int32)(unsafe.Add(a, uint32(dX+bv<<(uint(cw)%32))))
	*(*int32)(unsafe.Add(a, _consts[13])) = int32(uint32(dY) >> (uint(cw) % 32))
	K = bv
	goto y
aK:
	*(*int32)(unsafe.Add(a, _consts[14])) = bw + 1
	K = bw
	goto y
aL:
	cy = K&524287 | cx
	goto aM
aD:
	d7 = Fn11212(m, o)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	by = 0
	bz = d7
	goto aE
aF:
	cC = 25637248
	ea = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, _consts[19])) = ea
	cD = *(*int32)(unsafe.Add(a, uint32(l-28)))
	if cD != 0 {
		goto aN
	}
aO:
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = cJ
	en = *(*int32)(unsafe.Add(a, _consts[19]))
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
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	ee = *(*int32)(unsafe.Add(a, _consts[20]))
	if cF == ee {
		goto aW
	}
	bA = cF
aX:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(bA))) = ed << 3
	eh = *(*int32)(unsafe.Add(a, _consts[19]))
	bB = eh + 16
	*(*int32)(unsafe.Add(a, _consts[19])) = bB
	ei = *(*int32)(unsafe.Add(a, _consts[20]))
	if ei == bB {
		goto aY
	}
	cG = bB
aZ:
	*(*int32)(unsafe.Add(a, uint32(cG))) = ad
	el = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(el)+8)) = 13
	em = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, _consts[19])) = em + 16
	goto aV
aW:
	Fn11217(m, cC)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	bA = eg
	goto aX
aY:
	Fn11217(m, cC)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, _consts[19]))
	cG = ek
	goto aZ
aQ:
	if cM&1073740800 != 0 {
		v = p
		w = q
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, _consts[13]))
	if bE != 0 {
		goto a0
	}
	bF = *(*int32)(unsafe.Add(a, _consts[14]))
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	if bF != er {
		goto a1
	}
	Fn11208(m)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, _consts[14]))
	et = *(*int32)(unsafe.Add(a, _consts[15]))
	if bG == et {
		v = p
		w = q
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = bG + 1
	L = bG
z:
	eu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(eu+L<<2))) = aQ
	ev = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cO = 524288
	if uint32(cO) <= uint32(L) {
		goto a2
	}
	cP = L
a3:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = ev&-1073740801 + cP<<10
	ew = 25639960
	ex = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = ex + 1
	v = p
	w = q
	goto e
a0:
	ep = *(*int32)(unsafe.Add(a, _consts[16]))
	cN = 2
	eq = *(*int32)(unsafe.Add(a, uint32(ep+bE<<(uint(cN)%32))))
	*(*int32)(unsafe.Add(a, _consts[13])) = int32(uint32(eq) >> (uint(cN) % 32))
	L = bE
	goto z
a1:
	*(*int32)(unsafe.Add(a, _consts[14])) = bF + 1
	L = bF
	goto z
a2:
	cP = L&524287 | cO
	goto a3
aR:
	ez = Fn11212(m, q)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bH = 0
	bI = ez
	goto aS
aH:
	eF = Fn11212(m, ag)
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
	eM = Fn11212(m, ak)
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
	eY = Fn11212(m, aq)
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
func Fn11764(m *base.Module) {
	a := m.M
	var c, b int32
	_ = c
	c = 25635636
	b = 0
	*(*uint8)(unsafe.Add(a, _consts[21])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[22])) = 8589
	*(*int32)(unsafe.Add(a, _consts[23])) = 40
	*(*int32)(unsafe.Add(a, _consts[24])) = b
	*(*int64)(unsafe.Add(a, _consts[25])) = 0
	return
}
func Fn12942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	Fn12946(m, l0, ad, 1758, 2, ad, ad, ad, 9338132, b)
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
	Fn12417(m, v)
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
	Fn12939(m, b+12, l0, l6)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cl = Fn12636(m, e3, 8468486)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = Fn12636(m, cl, 9343065)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cm
	as = 0
	Fn12930(m, l0, 2, 1759, l6, as, cm, ae, as, as, as)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cn == 0 {
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[26]))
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
	cA = *(*int32)(unsafe.Add(a, _consts[27]))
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
	u = 8608828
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
	Fn12929(m, l0, D, l6, V, 8902566, u, V, V, V)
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
	Fn12939(m, b+12, l0, l6)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bb = Fn12636(m, cu, 8769990)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bb
	bc = Fn12636(m, bb, 9343065)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	F = 0
	Fn12930(m, l0, 2, D, l6, F, bc, F, F, F, F)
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
	cy = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12202(m, T, T, T, 16, T)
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
	Fn12927(m, l0, 8963094, 8483779)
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
	Fn12945(m, l0, 3083, l6, 9261774, l2, l8, cR)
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
	Fn12929(m, l0, D, l6, U, 8920539, l2, U, U, U)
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
	Fn12417(m, v)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	n = ck
	goto d
c:
	Fn12918(m, c)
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
	bR = 9001848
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
	bU = 9001877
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
	Fn12939(m, b+12, l0, l6)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bX = Fn12636(m, dH, 8464746)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bX
	bY = Fn12636(m, bX, 9343065)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bY
	aj = 0
	Fn12930(m, l0, 2, 1772, l6, aj, bY, ae, aj, aj, aj)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bZ == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, _consts[26]))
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
	dr = Fn12158(m, dq, bv, -1)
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
	bI = 8608828
	goto C
a0:
	Fn12355(m, f)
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
	Fn12355(m, f)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ae = bG
	v = bH
	goto y
a1:
	bF = 8608828
	dm = Fn12622(m, bF)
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
	f = Fn12356(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if f != 0 {
		goto a2
	}
	ac = 0
	Fn12202(m, ac, ac, ac, 16, ac)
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
	Fn12153(m, by)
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
	bz = Fn12319(m, f, q, 2)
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
	bA = *(*int32)(unsafe.Add(a, _consts[28]))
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
	Fn12939(m, b+12, l0, l6)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bC = Fn12636(m, dc, 9264370)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	bD = Fn12636(m, bC, 9343065)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	ab = 0
	Fn12930(m, l0, 2, 3067, l6, ab, bD, aa, ab, ab, ab)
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
	Fn12355(m, f)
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
	aI = Fn12320(m, f, l4, l5, 2)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if aI != 0 {
		goto a1
	}
	aa = 8608828
	goto E
bi:
	aa = 0
	goto E
a8:
	bB = 25695100
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(bB)))
	if da == 8 {
		goto a0
	}
	goto bb
bc:
	dg = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12449(m, w)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn12410(m, w)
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
	dy = Fn12470(m, j)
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
	Fn12449(m, y)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	Fn12410(m, y)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aP
aY:
	aS = Fn12485(m, o, 8873996)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	if aS == 0 {
		goto bp
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	dP = Fn12158(m, dO, aS, -1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12202(m, ar, ar, ar, 16, ar)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto g
G:
	aq = 0
	Fn12202(m, aq, aq, aq, 16, aq)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto c
bt:
	Fn12927(m, l0, 8791609, 8817713)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	d6 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	d9 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	ed = Fn12622(m, 9297755)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ef = Fn12636(m, ed, 8818644)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aV = Fn12636(m, ef, 9343065)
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
	ek = *(*int32)(unsafe.Add(a, _consts[26]))
	m.T0[ek].(func(*base.Module, int32))(m, aV)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	goto c
bu:
	dU = Fn12622(m, 9297755)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = Fn12636(m, dU, 8583713)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aT = Fn12636(m, dW, 9343065)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[26]))
	m.T0[d1].(func(*base.Module, int32))(m, aT)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto g
I:
	N = 0
	Fn12930(m, l0, 2, b0, N, N, aT, 8791609, N, N, N)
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
	Fn12202(m, ak, ak, ak, 16, ak)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto g
bw:
	am = 0
	Fn12202(m, am, am, am, 16, am)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto c
bx:
	ao = 0
	Fn12202(m, ao, ao, ao, 16, ao)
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
	eT = *(*int32)(unsafe.Add(a, _consts[29]))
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
	eN = *(*int32)(unsafe.Add(a, _consts[29]))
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
	ca = 9272401
bV:
	ex = Fn12227(m, b9, ca, c)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	if ex == 0 {
		goto J
	}
	ez = Fn12622(m, 9297755)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	eB = Fn12636(m, ez, 8740102)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	aY = Fn12636(m, eB, 9343065)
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
	eG = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn12930(m, l0, 2, b2, O, O, aV, 8791609, O, O, O)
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
	em = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn12202(m, b4, b5, b3, 16, 0)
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
	aX = Fn12219(m, 5, ev)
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
	Fn12930(m, l0, 2, cb, P, P, aY, 8791609, P, P, P)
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
	a0 = Fn12947(m)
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
func Fn13459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var B, a5, c, a6, an, a7, l, H, C, I, f, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, b, bm, ao, ap, J, bn, t int32
	var bo, bp, K, bq, br, bs, bt, L, bu, bv, bw, N, bx, by, bz, O int32
	var bA, bB, bC, bD, bE, bF, bG, P, bH, bI, bJ, bK, Q, bL, bM, d int32
	var bN, bO, bP, aq, bQ, bR, bS, q, bT, bU, bV, ar, bW, as, u, at int32
	var bX, R, bY, bZ, b0, S, b1, b2, b3, T, b4, b5, au, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, r, cm, cn int32
	var U, co, av, aw, cp, cq, ax, cr, cs, V, ct, ay, cu, cv, cw, cx int32
	var az, cy, v, D, E, cz, cA, cB, cC, aA, cD, cE, W, cF, cG, cH int32
	var cI, cJ, aB, cK, cL, X, i, n, o, cM, cN, cO, cP, Y, cQ, cR int32
	var Z, cS, cT, cU, j, cV, cW, aC, cX, cY, cZ, c0, aD, c1, aa, c2 int32
	var c3, c4, c5, aE, c6, c7, c8, c9, w, da, e, db, dc, dd, ab, de int32
	var df, dg, dh, ac, di, dj, dk, ad, dl, dm, g, dn, do, ae, dp, dq int32
	var dr, ds, af, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, F, aF int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, ag, dO, k, dP, G, aG int32
	var dQ, dR, dS, aH, dT, h, dU, dV, aI, dW, dX, dY, dZ, aJ, d0, d1 int32
	var d2, d3, d4, d5, aK, d6, d7, d8, d9, ea, eb, aL, ec, ed, ee, ef int32
	var eg, aM, eh, ei, ej, ek, el, aN, em, en, eo, ep, eq, er, aO, es int32
	var et, eu, ev, ew, ex, aP, ey, ez, eA, aQ, eB, ah, eC, eD, ai, eE int32
	var eF, eG, p, eH, eI, eJ, aj, eK, x, eL, eM, eN, aR, ak, aS, aT int32
	var aU, eO, aV, aW, y, aX, al, aY, am, eP, aZ, a0, eQ, eR, a1, eS int32
	var z, A, eT, eU, a2, eV, eW, eX, a3 int32
	var a4, eY, eZ, s, e0 int64
	_, _, _, _ = bg, c2, c7, eH
	B = 0
	a5 = m.G0
	c = a5 - 1568
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 1508
	if l1 == B {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if a6 == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+1560)) = a7
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+1564)) = l
	H = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = Fn15838(m, l, 8981437, 1785)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1558)) = uint16(ba)
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	bd = Fn13451(m, bb, bc, c+48, c+44)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 1 {
		goto w
	}
	bg = Fn14963(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(an)+672))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1562)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+1558))
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	b = Fn15718(m, c, 1, bj, bi)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ap = c + 48
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = m.G0
	t = bn - 16
	m.G0 = t
	if b == 0 {
		goto i
	}
	if H == 0 {
		goto i
	}
	if C == 0 {
		goto i
	}
	if ao != 0 {
		goto x
	}
i:
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1126, 8631034)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 15, 524550, K, K)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	j = K
b:
	m.G0 = t + 16
	if j != 1 {
		goto m
	}
	if l5 == 0 {
		goto n
	}
	if b == 0 {
		goto y
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cY == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	aa = 1
o:
	if aa == 1 {
		goto n
	}
	c2 = Fn14966(m)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1836, 8744402)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aE = 0
	Fn13931(m, l0, 80, 786691, aE, aE)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
A:
	Fn15719(m, b)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
B:
	Fn15841(m, f, 8981437, 1849)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
f:
	a3 = 0
C:
	m.G0 = c + 1568
	return a3
a:
	return 0
w:
	Fn15841(m, f, 8981437, 1801)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto f
n:
	w = c + 1564
	da = m.G0
	e = da - 16
	m.G0 = e
	if b == 0 {
		goto g
	}
	if f == 0 {
		goto g
	}
	if w == 0 {
		goto g
	}
	if l == 0 {
		goto g
	}
	if I == 0 {
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(w)))
	if db != 0 {
		goto D
	}
g:
	Fn14959(m)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1217, 8684894)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 15, 524550, ab, ab)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	p = ab
c:
	m.G0 = e + 16
	eH = Fn14964(m)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	Fn15719(m, b)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	if p != 1 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+1564))
	*(*int32)(unsafe.Add(a, uint32(l6))) = aj
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if eK == 65037 {
		goto E
	}
	Fn14959(m)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	Fn14960(m, 8981437, 1913, 8744402)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	a1 = 0
	Fn13931(m, l0, 47, 110, a1, a1)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
p:
	Fn15841(m, f, 8981437, 1916)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto f
m:
	c7 = Fn14964(m)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto A
x:
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if br != 1 {
		goto F
	}
	if 1025 <= uint32(J) {
		goto G
	}
	if ap != 0 {
		goto q
	}
	if J == 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1138, 8631034)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	O = 0
	Fn14961(m, 15, 524550, O, O)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	j = O
	goto b
F:
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1130, 8631034)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	L = 0
	Fn14961(m, 15, 524550, L, L)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	j = L
	goto b
G:
	Fn14959(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1134, 8631034)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 15, 524550, N, N)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	j = N
	goto b
q:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bC
	bD = Fn15721(m, t+8)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if uint32(C) <= uint32(bD-1) {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bI != 0 {
		goto I
	}
	bM = m.G0
	d = bM - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bN != 0 {
		goto J
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn15646(m, bR, ao, bS)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if q == 0 {
		goto K
	}
	as = 0
	u = d + 32
	at = 9076997
	bX = Fn27955(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(u))) = 8659992
	R = d + 8
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(R))) = a4
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = bY
	eY = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = eZ
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bZ&-2 == 2 {
		goto L
	}
	ay = 1
	cu = Fn15444(m, q, d+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == 1 {
		v = as
		D = ay
		goto r
	}
	Fn14959(m)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	Fn14960(m, 8985173, 612, 8631023)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	az = 0
	Fn14961(m, 15, 786691, az, az)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	i = B
	n = as
	o = ay
d:
	Fn15645(m, q)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	Fn15598(m, n)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	if o == 0 {
		Y = i
		goto s
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn15841(m, cO, 8985173, 636)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Y = i
s:
	m.G0 = d + 80
	if Y == 0 {
		goto M
	}
	cT = Fn15722(m, b, ap, J)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	j = cT
	goto b
H:
	Fn14959(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1143, 8631034)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	P = 0
	Fn14961(m, 15, 524550, P, P)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	j = P
	goto b
I:
	Fn14959(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1148, 8631034)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 15, 786689, Q, Q)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	j = Q
	goto b
J:
	Fn14959(m)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn14960(m, 8985173, 569, 8631023)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aq = 0
	Fn14961(m, 15, 786689, aq, aq)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Y = B
	goto s
j:
	i = X
	n = 0
	o = 1
	goto d
K:
	Fn14959(m)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	Fn14960(m, 8985173, 574, 8631023)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ar = 0
	Fn14961(m, 15, 786691, ar, ar)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	X = B
	goto j
r:
	E = 0
	cz = Fn15445(m, q, E, d+28, H, C)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	if cz != 1 {
		goto N
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	W = Fn15838(m, cE, 8985173, 620)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	if W == 0 {
		i = E
		n = v
		o = D
		goto d
	}
	cG = Fn15445(m, q, W, d+28, H, C)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	if cG != 1 {
		goto O
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL
	i = 1
	n = v
	o = 0
	goto d
L:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	S = Fn15724(m, b0)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if S == 0 {
		goto P
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	au = Fn15724(m, b5)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if au == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if b7 == 0 {
		goto t
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = Fn15720(m, b8, b9, ca, cb, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	r = cd
Q:
	if r == 0 {
		goto R
	}
	av = 1
	aw = 0
	if r == aw {
		ax = aw
		goto S
	}
	cp = Fn15439(m, q, 8192, d+32, r)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ax = cp
S:
	if ax == 1 {
		v = r
		D = av
		goto r
	}
	Fn14959(m)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	Fn14960(m, 8985173, 607, 8631023)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 15, 786691, V, V)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	i = V
	n = r
	o = av
	goto d
P:
	Fn14959(m)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 587, 8631023)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	T = 0
	Fn14961(m, 15, 786691, T, T)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	X = T
	goto j
t:
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ck = Fn15602(m, cf, cg, ch, ci, cj)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = ck
	goto Q
R:
	Fn14959(m)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	Fn14960(m, 8985173, 603, 8631023)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	U = 0
	Fn14961(m, 15, 786691, U, U)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	X = U
	goto j
N:
	Fn14959(m)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	Fn14960(m, 8985173, 617, 8631023)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aA = 0
	Fn14961(m, 15, 786691, aA, aA)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	i = E
	n = v
	o = D
	goto d
O:
	Fn14959(m)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	Fn14960(m, 8985173, 626, 8631023)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aB = 0
	Fn14961(m, 15, 786691, aB, aB)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	i = E
	n = v
	o = D
	goto d
M:
	Fn14959(m)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1153, 8631034)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 15, 786691, Z, Z)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	j = Z
	goto b
y:
	Fn14959(m)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1053, 8623037)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aC = 0
	Fn14961(m, 15, 786690, aC, aC)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aa = 0
	goto o
z:
	Fn14959(m)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1062, 8623037)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aD = 0
	Fn14961(m, 15, 524550, aD, aD)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aa = 0
	goto o
D:
	df = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if df != 1 {
		goto T
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if s == -1 {
		goto U
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dm != 0 {
		goto V
	}
W:
	Fn14959(m)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1230, 8684894)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 15, 524550, ae, ae)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	p = ae
	goto c
T:
	Fn14959(m)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1221, 8684894)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ac = 0
	Fn14961(m, 15, 524550, ac, ac)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	p = ac
	goto c
U:
	Fn14959(m)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1225, 8684894)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 15, 786689, ad, ad)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	p = ad
	goto c
X:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dq != 12 {
		goto Y
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(du)
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(dx)
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(dw)
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(dv)
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	F = base.I32_wrap_i64(s)
	aF = 16
	dE = dD ^ int32(uint32(F)>>(uint(aF)%32))
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(dE)
	dF = dC ^ int32(uint32(F)>>24)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(dF)
	dG = dB ^ base.I32_wrap_i64(int64(uint64(s)>>32))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(dG)
	dH = dA ^ base.I32_wrap_i64(int64(uint64(s)>>40))
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(dH)
	dI = dz ^ base.I32_wrap_i64(int64(uint64(s)>>48))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(dI)
	dJ = dy ^ base.I32_wrap_i64(int64(uint64(s)>>56))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(dJ)
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	dL = dK ^ int32(uint32(F)>>8)
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(dL)
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+11)))
	dN = dM ^ F
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(dN)
	ag = 0
	dO = m.G0
	k = dO - aF
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	dP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	G = *(*int32)(unsafe.Add(a, uint32(dP)+8))
	if uint32(l) <= uint32(G) {
		goto u
	}
	if l|l3 < 0 {
		goto u
	}
	aG = l - G
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(aG) <= uint32(dQ) {
		goto Z
	}
u:
	Fn14959(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	Fn14960(m, 8985173, 154, 8970610)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	aH = 0
	Fn14961(m, 15, 524550, aH, aH)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ah = ag
v:
	m.G0 = k + 16
	if ah == 0 {
		goto aa
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e0 + 1
	Fn15844(m, e+4, 12)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	p = 1
	goto c
V:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g != 0 {
		goto X
	}
	goto W
Y:
	Fn14959(m)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1235, 8684894)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	af = 0
	Fn14961(m, 15, 786691, af, af)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	p = af
	goto c
Z:
	h = Fn15058(m)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if h == 0 {
		ah = ag
		goto v
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = 0
	dW = Fn15071(m, h, dV, aI, aI)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != 1 {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d2 = Fn15074(m, h, 9, d1, 0)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	if d2 != 1 {
		goto ac
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d8 = Fn15071(m, h, 0, d7, e+4)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if d8 != 1 {
		goto ad
	}
	if l4 == 0 {
		goto k
	}
	if l3 == 0 {
		goto k
	}
	ed = Fn15066(m, h, 0, k+12, l4, l3)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	if ed == 1 {
		goto k
	}
	Fn14959(m)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Fn14960(m, 8985173, 179, 8970610)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	aM = 0
	Fn14961(m, 15, 786691, aM, aM)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
e:
	ez = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn15844(m, f, ez)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	aQ = 0
ae:
	Fn15059(m, h)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ah = aQ
	goto v
ab:
	Fn14959(m)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	Fn14960(m, 8985173, 162, 8970610)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	aJ = 0
	Fn14961(m, 15, 786691, aJ, aJ)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	goto e
ac:
	Fn14959(m)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn14960(m, 8985173, 168, 8970610)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aK = 0
	Fn14961(m, 15, 786691, aK, aK)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto e
ad:
	Fn14959(m)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	Fn14960(m, 8985173, 173, 8970610)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 15, 786691, aL, aL)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto e
k:
	ei = Fn15066(m, h, f, k+12, I, aG)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei != 1 {
		goto af
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(w))) = en
	eo = Fn15074(m, h, 17, G, l+I-G)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto ag
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eu = Fn15069(m, h, f+et, k+12)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if 0 < eu {
		aQ = 1
		goto ae
	}
	Fn14959(m)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	Fn14960(m, 8985173, 195, 8970610)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aP = 0
	Fn14961(m, 15, 786691, aP, aP)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto e
af:
	Fn14959(m)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	Fn14960(m, 8985173, 184, 8970610)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	aN = 0
	Fn14961(m, 15, 786691, aN, aN)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto e
ag:
	Fn14959(m)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	Fn14960(m, 8985173, 190, 8970610)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 15, 786691, aO, aO)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto e
aa:
	Fn14959(m)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	Fn14960(m, 8985173, 1239, 8684894)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 15, 786691, ai, ai)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	Fn15844(m, e+4, 12)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	p = ai
	goto c
h:
	Fn14959(m)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	Fn14960(m, 8981437, A, 8744402)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	a2 = 0
	Fn13931(m, l0, z, 110, a2, a2)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto p
E:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	eL = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(eL)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = -1
	if aj < x {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2472)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	eM = Fn13458(m, l0, c+8, c+36, c+40, c+32, c+30, c+20, c+24)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM == 0 {
		goto p
	}
	aR = 50
	ak = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aS = ak + 2
	aT = *(*int32)(unsafe.Add(a, uint32(c)+1564))
	if uint32(aT) < uint32(aS) {
		goto ai
	}
	aU = f + ak
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = eO << 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aU+1))))
	y = aV | aW + aS
	if uint32(aT) < uint32(y) {
		goto aj
	}
	aX = 47
	al = *(*int32)(unsafe.Add(a, uint32(l6)))
	if uint32(al) < uint32(y) {
		goto ak
	}
	if al == y {
		goto l
	}
	aY = ak + aV + aW - al + 2
	am = f + y
al:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if eP == 0 {
		goto am
	}
	z = aX
	A = 1903
	goto h
ah:
	z = 80
	A = 1870
	goto h
ai:
	z = aR
	A = 1884
	goto h
aj:
	z = aR
	A = 1892
	goto h
ak:
	z = aX
	A = 1898
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = y
	a3 = f
	goto C
am:
	aZ = 1
	a0 = aY + aZ
	if a0 != 0 {
		aY = a0
		am = am + aZ
		goto al
	}
	goto l
	goto l
}
func Fn16929(m *base.Module, l0 int32) int32 {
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
	eo = Fn16457(m, en, 0)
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
	Fn14959(m)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	Fn14960(m, 8972590, eh, 8412256)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ei = 0
	Fn14961(m, 11, eg, ei, ei)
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
	Fn16900(m, cb)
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
	Fn14959(m)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2223, 8412256)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ed = 0
	Fn14961(m, 11, 786691, ed, ed)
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
	Fn16900(m, d1)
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
	Fn16900(m, q)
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
	Fn16895(m, dZ)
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
	L = Fn16898(m, e1)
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
	ge = Fn16893(m, s, gd, c3, f, 0)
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
	Fn16900(m, f)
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
	Fn16900(m, z)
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
	Fn16895(m, a7)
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
	ev = Fn16720(m, aa, -1, 0)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = Fn16898(m, aa)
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
	bV = Fn16730(m, ac)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	if bV&2048 != 0 {
		goto aW
	}
	bW = Fn16898(m, ac)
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
	z = Fn15839(m, 32, 8985267, 177)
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
	aC = Fn15744(m, l, 16, 8985267, 190)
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
	eI = Fn16067(m, 746)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	a7 = Fn16896(m, 0, eI, 0)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if a7 == 0 {
		goto i
	}
	eL = Fn16893(m, aC, a7, 0, z, 1)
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
	ba = Fn16730(m, A)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	bb = Fn16898(m, A)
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
	Fn15841(m, z, 8985267, 191)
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
	gH = Fn16455(m, du, bx)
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
	gK = Fn16457(m, gJ, bx)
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
	Fn16464(m, V)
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
	bC = Fn16455(m, V, W+4)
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
	au = Fn16896(m, 0, as, ho&16)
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
	dO = Fn16893(m, 0, au, hs, c, 1)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	if dO != 0 {
		X = dO
		goto N
	}
	Fn16895(m, au)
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
	ft = Fn16893(m, s, N, cB, f, 0)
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
	fo = Fn27942(m, fm, fn, bn)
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
	fh = Fn27942(m, ff, fg, bl)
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
	fq = Fn16893(m, s, N, ag, f, 0)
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
	O = Fn16896(m, 0, fE, fF&16)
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
	fK = Fn16893(m, s, O, n, f, 1)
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
	f1 = Fn27942(m, fZ, f0, br)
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
	Q = Fn16896(m, 0, cX, f4&16)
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
	f9 = Fn16893(m, s, Q, n, f, 1)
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
	Fn15841(m, R, 8985267, 418)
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
	Fn15841(m, S, 8985267, 431)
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
	Fn15841(m, aR, 8985267, 438)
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
	by = Fn16891(m)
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
	gU = Fn16455(m, dB, U)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	if 0 <= gU {
		goto z
	}
	gW = *(*int32)(unsafe.Add(a, uint32(E)))
	gX = Fn16457(m, gW, U)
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
	Fn16448(m, gZ)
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
	bA = Fn16891(m)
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
	hb = Fn16077(m, aV)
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
	av = Fn16444(m)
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
	Fn15841(m, X, 8985267, 625)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	o = bD
	goto c
S:
	hy = Fn16457(m, dR, X)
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
	Fn15841(m, X, 8985267, 625)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	o = bE
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(av)+24)) = 10707
	goto c9
c6:
	dU = -1
	goto c7
bG:
	Fn16448(m, V)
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
	Fn14959(m)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	Fn14960(m, 8972590, 2211, 8412256)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ec = 0
	Fn14961(m, 11, 786691, ec, ec)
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
func Fn19166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cL = Fn15064(m, cK, c, c+104, c+48, aq)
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
	fl = Fn15060(m, fk, aR, ar, aR, -1)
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
	fo = Fn15060(m, fn, co, ar, co, -1)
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
	c4 = Fn15064(m, c3, i, c+172, i, u)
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
	dc = Fn19167(m, b, l1, aw)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto b
	}
	if dc == 0 {
		goto a
	}
	de = Fn19167(m, b, l5, au)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto b
	}
	if de == 0 {
		goto a
	}
	dg = Fn19167(m, b, l3, av)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
	if dg == 0 {
		goto a
	}
	di = Fn19167(m, b, 25509768, 1)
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
	dC = Fn15060(m, dB, bm, i, bm, -1)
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
	dG = Fn15064(m, dE, i, c+108, i+dF, 16)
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
	dK = Fn15064(m, dJ, bn, c+108, i, 16)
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
	dP = Fn15064(m, dO, b+128, c+108, bn, 16)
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
	dy = Fn15064(m, dx, i, c+172, i, z)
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
func Fn20209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aw, cm, b, k, cn, ax, a0, aa, q, a1, co, a2, cp, cq, ab, r int32
	var F, cr, cs, ct, cu, cv, cw, a3, cx, cy, cz, cA, cB, cC, ac, cD int32
	var ay, a4, az, d, aA, ad, cE, cF, cG, ae, cH, cI, cJ, a5, a6, cK int32
	var s, a7, cL, a8, cM, c, i, cN, a9, cO, ba, cP, bb, bc, j, aB int32
	var t, G, cQ, cR, cS, cT, cU, cV, bd, cW, cX, cY, cZ, c0, c1, af int32
	var c2, be, c3, c4, bf, c5, bg, bh, c6, u, H, c7, c8, c9, da, db int32
	var dc, bi, dd, de, df, dg, dh, di, ag, dj, dk, dl, bj, v, I, dm int32
	var dn, do, dp, dq, dr, bk, ds, dt, du, dv, dw, dx, ah, dy, dz, dA int32
	var bl, ai, aC, aD, aE, aF, bm, bn, dB, bo, dC, w, x, J, dD, dE int32
	var dF, dG, dH, dI, bp, dJ, dK, dL, dM, dN, dO, aj, bq, dP, dQ, dR int32
	var dS, dT, ak, br, bs, dU, dV, dW, al, dX, bt, dY, am, bu, K, aG int32
	var aH, aI, bv, bw, aJ, aK, bx, an, by, bz, bA, bB, L, aL, bC, aM int32
	var aN, bD, ao, bE, bF, N, dZ, bG, aO, aP, y, aQ, bH, aR, O, bI int32
	var d0, z, P, d1, d2, d3, d4, d5, d6, bJ, d7, d8, d9, ea, eb, ec int32
	var ap, aq, ed, bK, aS, Q, aT, bL, bM, A, l, aU, bN, bO, ee, ef int32
	var bP, bQ, bR, bS, bT, bU, aV, bV, n, bW, eg, eh, ei, bX, ej, bY int32
	var ek, el, R, S, T, bZ, U, V, B, W, em, ar, en, eo, ep, b0 int32
	var C, X, eq, er, es, et, eu, ev, ew, b1, ex, ey, ez, eA, eB, eC int32
	var as, eD, at, b2, eE, eF, b3, b4, o, b5, b6, eG, b7, b8, eH, eI int32
	var b9, eJ, ca, cb, cc, cd, eK, ce, eL, cf, eM, eN, aW, cg, eO, eP int32
	var eQ, ch, D, eR, eS, ci, cj, ck, eT, eU, eV, cl, eW, eX, eY, aX int32
	var aY, aZ, e, g, f, Y, eZ, au, e0, e1, e2, p, E, Z, e3, av int32
	var e4, e5, e6, h int32
	_ = dZ
	aw = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(cn)+36))
	a0 = 8
	aa = int32(uint32((ax^base.I32_rotr(ax, int32(16)))&-16711936)>>(uint(a0)%32)) ^ base.I32_rotr(ax, a0)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(q) <= uint32(aa) {
		goto F
	}
	if aa != 0 {
		goto G
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)+72))
	X = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(C)+28)))
	if er&4 == 0 {
		goto l
	}
	es = *(*int32)(unsafe.Add(a, uint32(X)+28))
	et = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if uint32(es) < uint32(et) {
		goto l
	}
	eu = *(*int32)(unsafe.Add(a, uint32(X)+104))
	if eu == 0 {
		at = q
		goto H
	}
	ev = Fn19946(m, C)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	as = ev
m:
	if as != 0 {
		h = as
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	at = eD
H:
	b2 = at + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b2
	eE = *(*int32)(unsafe.Add(a, _consts[30]))
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b3 = base.I32_div_u_s(eE, eF)
	if b3 == at {
		goto I
	}
	o = b2
J:
	b5 = 0
	b6 = base.B2i32(eq == b5)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if eG == b5 {
		D = o
		goto i
	}
	if 2 <= uint32(o) {
		goto K
	}
	cc = 0
L:
	if cc != o {
		D = o
		goto i
	}
	cd = Fn20215(m, l0, o, b+92, b6)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if cd != 0 {
		h = cd
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eL = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	cf = Fn19956(m, eL)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	Fn20210(m, ce)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if cf != 0 {
		h = cf
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cg = aW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cg
	eO = *(*int32)(unsafe.Add(a, _consts[30]))
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	eQ = base.I32_div_u_s(eO, eP)
	if aW != eQ {
		D = cg
		goto i
	}
	ch = aW + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ch
	D = ch
i:
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+56))
	ci = 8
	*(*int32)(unsafe.Add(a, uint32(eS)+28)) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ci)%32)) ^ base.I32_rotr(D, ci)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cj
	ck = Fn20215(m, l0, cj, l1, b6)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	if ck != 0 {
		h = ck
		goto c
	}
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	cl = Fn19956(m, eV)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if cl == 0 {
		goto M
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn20210(m, eX)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	h = cl
c:
	m.G0 = b + 96
	return h
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 79763
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8645452
	a1 = 11
	Fn19851(m, a1, 9005116, b - -64)
	a = m.M
	co = m.ExcPending
	if co == 0 {
		h = a1
		goto c
	}
a:
	return 0
e:
	if E == 0 {
		h = p
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)+72))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+28)))
	if e3&32 != 0 {
		goto N
	}
	Fn19910(m, Z)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	h = p
	goto c
b:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+72))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+28)))
	if eZ&32 != 0 {
		goto O
	}
	Fn19910(m, Y)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	p = e
	E = f
	goto e
n:
	if aY == 0 {
		p = aX
		E = aZ
		goto e
	}
	e = aX
	g = aY
	f = aZ
	goto b
G:
	switch l4 - 1 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
		ab = aw
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(k)+72))
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(r)+28)))
	if cr&4 == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if uint32(cs) < uint32(ct) {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(F)+104))
	if cu == 0 {
		goto R
	}
	cv = Fn19946(m, r)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ac = cv
p:
	if ac != 0 {
		h = ac
		goto c
	}
R:
	cD = *(*int32)(unsafe.Add(a, uint32(k)+56))
	ay = aa - 1
	a4 = 8
	*(*int32)(unsafe.Add(a, uint32(cD)+36)) = int32(uint32((ay^base.I32_rotr(ay, int32(16)))&-16711936)>>(uint(a4)%32)) ^ base.I32_rotr(ay, a4)
	az = ab
	d = 0
	aA = aw
S:
	if d != 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+56))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+33)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+32)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+34)))
	a5 = cH<<16 | cI<<24 | cJ<<8
	a6 = ae + 35
U:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	s = cK | a5
	if base.B2i32(uint32(s) <= uint32(q))&base.B2i32(uint32(aA) <= uint32(aa)) == 0 {
		goto V
	}
	a8 = Fn20215(m, l0, s, b+92, 0)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if a8 != 0 {
		p = a8
		E = d
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+92))
	i = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	a9 = cN << 16
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ba = cO << 24
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	bb = cP << 8
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	j = a9 | ba | bb | bc
	aB = az & 255
	if aB != 0 {
		goto q
	}
	if j != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+72))
	G = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+28)))
	if cQ&4 == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if uint32(cR) < uint32(cS) {
		goto r
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if cT == 0 {
		be = i
		goto W
	}
	cU = Fn19946(m, t)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	af = cU
s:
	if af != 0 {
		e = af
		g = c
		f = d
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	be = c2
W:
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+56))
	c4 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(c3)+32)) = c4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bf = 0
	R = bf
	S = bf
	T = b + 92
f:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bZ
	U = R
	V = bZ
	B = S
g:
	if d == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+72))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(W)+28)))
	if em&32 != 0 {
		goto X
	}
	Fn19910(m, W)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
t:
	b0 = 1
	if V&255 != 0 {
		az = b0
		d = B
		aA = aA + b0
		goto S
	}
	aX = U
	aY = B
	aZ = 0
	goto n
Q:
	ab = 1
	goto j
P:
	if uint32(q) < uint32(l3) {
		ab = aw
		goto j
	}
	a2 = Fn20208(m, l0, l3, b+92, 0)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if a2 != 0 {
		h = a2
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	ab = base.B2i32(cq == 2)
	goto j
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+44))
	if a3 != 0 {
		h = a3
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(F)+156))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+168))
	if uint32(cy) < uint32(cx) {
		goto Y
	}
	cB = Fn19948(m, r)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	ac = cB
	goto p
Y:
	cz = Fn19947(m, r)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	ac = cz
	goto p
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	a5 = cE<<16 | cF<<24 | cG<<8
	a6 = ad + 3
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 79819
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	a7 = 11
	Fn19851(m, a7, 9005116, b)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	p = a7
	E = d
	goto e
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bg = 2
	if uint32(int32(uint32(c5)>>(uint(bg)%32))-bg) < uint32(j) {
		goto Z
	}
	if aB == 0 {
		goto u
	}
	if l3 != s {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+28)))
	if c7&4 == 0 {
		goto v
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(c8) < uint32(c9) {
		goto v
	}
	da = *(*int32)(unsafe.Add(a, uint32(H)+104))
	if da == 0 {
		goto ac
	}
	db = Fn19946(m, u)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	ag = db
w:
	if ag != 0 {
		e = ag
		g = c
		f = d
		goto b
	}
ac:
	if j == 0 {
		goto ad
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+9)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+8)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+10)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+11)))
	bm = aC<<16 | aD<<24 | aE<<8 | aF
	if uint32(q) < uint32(bm) {
		goto ae
	}
	bo = Fn20215(m, l0, bm, b+88, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if bo != 0 {
		e = bo
		g = c
		f = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	J = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(x)+28)))
	if dD&4 == 0 {
		goto x
	}
	dE = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if uint32(dE) < uint32(dF) {
		goto x
	}
	dG = *(*int32)(unsafe.Add(a, uint32(J)+104))
	if dG == 0 {
		goto y
	}
	dH = Fn19946(m, x)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	aj = dH
z:
	if aj == 0 {
		goto y
	}
	bq = aj
af:
	Fn20210(m, w)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	e = bq
	g = c
	f = d
	goto b
r:
	bd = *(*int32)(unsafe.Add(a, uint32(G)+44))
	if bd != 0 {
		e = bd
		g = c
		f = d
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(G)+156))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+168))
	if uint32(cX) < uint32(cW) {
		goto ag
	}
	c0 = Fn19948(m, t)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	af = c0
	goto s
ag:
	cY = Fn19947(m, t)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	af = cY
	goto s
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 79848
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	bh = 11
	Fn19851(m, bh, 9005116, b+16)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	e = bh
	g = c
	f = d
	goto b
u:
	if j == 0 {
		goto ah
	}
	K = 0
	if l3 == K {
		y = K
		goto h
	}
	if l4 == 2 {
		goto ai
	}
	if j == 1 {
		y = K
		goto h
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = 8
	an = int32(uint32((aK^base.I32_rotr(aK, int32(16)))&-16711936)>>(uint(bx)%32)) ^ base.I32_rotr(aK, bx) - l3
	by = aJ - an
	if base.B2i32(by < aJ)^base.B2i32(aJ < an) != 0 {
		goto aj
	}
	bz = by
ak:
	if an < 0 {
		goto al
	}
	bA = an
am:
	bB = K
	L = bA
	aL = i + 15
	bC = 0
an:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL-3)))
	bD = 8
	ao = int32(uint32((aN^base.I32_rotr(aN, int32(16)))&-16711936)>>(uint(bD)%32)) ^ base.I32_rotr(aN, bD) - l3
	bE = aM - ao
	if base.B2i32(bE < aM)^base.B2i32(aM < ao) != 0 {
		goto ao
	}
	bF = bE
ap:
	if ao < 0 {
		goto aq
	}
	N = ao
ar:
	dZ = base.B2i32(uint32(N) < uint32(L))
	if uint32(N) < uint32(L) {
		goto as
	}
	bG = L
at:
	aO = bC + 1
	if uint32(N) < uint32(L) {
		goto au
	}
	aP = bB
av:
	if aO != a9+ba+bb+bc-1 {
		bB = aP
		L = bG
		aL = aL + 4
		bC = aO
		goto an
	}
	y = aP
h:
	aQ = 8
	bH = i + y<<2 + aQ
	aR = *(*int32)(unsafe.Add(a, uint32(bH)))
	O = int32(uint32((aR^base.I32_rotr(aR, int32(16)))&-16711936)>>(uint(aQ)%32)) ^ base.I32_rotr(aR, aQ)
	if base.B2i32(uint32(O) <= uint32(q))&base.B2i32(1 < uint32(O)) == 0 {
		goto aw
	}
	if l3 == O {
		goto k
	}
	if base.B2i32(l4 != 2)|base.B2i32(uint32(l3) <= uint32(O)) == 0 {
		goto k
	}
	if aB == 0 {
		goto k
	}
	U = 0
	V = 1
	B = c
	goto g
aa:
	if base.B2i32(l4 == 2)&base.B2i32(uint32(s) < uint32(l3)) == 0 {
		goto u
	}
	goto ab
v:
	bi = *(*int32)(unsafe.Add(a, uint32(H)+44))
	if bi != 0 {
		e = bi
		g = c
		f = d
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+156))
	de = *(*int32)(unsafe.Add(a, uint32(H)+168))
	if uint32(de) < uint32(dd) {
		goto ax
	}
	dh = Fn19948(m, u)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ag = dh
	goto w
ax:
	df = Fn19947(m, u)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ag = df
	goto w
ad:
	if d == 0 {
		goto ay
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	I = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if dm&4 == 0 {
		goto A
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	do = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(dn) < uint32(do) {
		goto A
	}
	dp = *(*int32)(unsafe.Add(a, uint32(I)+104))
	if dp == 0 {
		goto az
	}
	dq = Fn19946(m, v)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	ah = dq
B:
	if ah != 0 {
		e = ah
		g = c
		f = d
		goto b
	}
az:
	dy = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA
	bl = 0
	R = bl
	S = bl
	T = b + 92
	goto f
ay:
	dj = *(*int32)(unsafe.Add(a, uint32(k)+56))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj)+32)) = dl
	bj = 0
	R = bj
	S = bj
	T = b + 92
	goto f
A:
	bk = *(*int32)(unsafe.Add(a, uint32(I)+44))
	if bk != 0 {
		e = bk
		g = c
		f = d
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(I)+156))
	dt = *(*int32)(unsafe.Add(a, uint32(I)+168))
	if uint32(dt) < uint32(ds) {
		goto aA
	}
	dw = Fn19948(m, v)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	ah = dw
	goto B
aA:
	du = Fn19947(m, v)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	ah = du
	goto B
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 79882
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	bn = 11
	Fn19851(m, bn, 9005116, b+48)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	e = bn
	g = c
	f = d
	goto b
y:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+56))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+56))
	ak = j - 1
	br = 8
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = int32(uint32((ak^base.I32_rotr(ak, int32(16)))&-16711936)>>(uint(br)%32)) ^ base.I32_rotr(ak, br)
	bs = ak << 2
	if bs != 0 {
		goto aB
	}
aC:
	Fn20210(m, w)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if d == 0 {
		goto aD
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bt = Fn19956(m, dX)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if bt != 0 {
		e = bt
		g = c
		f = d
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*uint8)(unsafe.Add(a, uint32(am)+3)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(am)+2)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(am)+1)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(aD)
aE:
	bu = 0
	R = bu
	S = bu
	T = b + 92
	goto f
x:
	bp = *(*int32)(unsafe.Add(a, uint32(J)+44))
	if bp != 0 {
		bq = bp
		goto af
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+156))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+168))
	if uint32(dK) < uint32(dJ) {
		goto aF
	}
	dN = Fn19948(m, x)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aj = dN
	goto z
aF:
	dL = Fn19947(m, x)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	aj = dL
	goto z
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(w)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	base.MemoryCopy(m, dU+8, dV+12, bs)
	goto aC
aD:
	al = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*uint8)(unsafe.Add(a, uint32(al)+35)) = uint8(aF)
	*(*uint8)(unsafe.Add(a, uint32(al)+34)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(al)+33)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(al)+32)) = uint8(aD)
	goto aE
ah:
	U = 0
	V = az
	B = c
	goto g
ai:
	aG = K
	aH = i + 11
aG:
	aI = *(*int32)(unsafe.Add(a, uint32(aH-3)))
	bv = 8
	if uint32(int32(uint32((aI^base.I32_rotr(aI, int32(16)))&-16711936)>>(uint(bv)%32))^base.I32_rotr(aI, bv)) <= uint32(l3) {
		y = aG
		goto h
	}
	bw = aG + 1
	if j != bw {
		aG = bw
		aH = aH + 4
		goto aG
	}
	y = 0
	goto h
aj:
	bz = 2147483647
	goto ak
al:
	bA = bz
	goto am
ao:
	bF = 2147483647
	goto ap
aq:
	N = bF
	goto ar
as:
	bG = N
	goto at
au:
	aP = aO
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 79947
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	bI = 11
	Fn19851(m, bI, 9005116, b+32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	aX = bI
	aY = c
	aZ = d
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = O
	z = *(*int32)(unsafe.Add(a, uint32(c)+72))
	P = *(*int32)(unsafe.Add(a, uint32(z)+20))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if d1&4 == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	d3 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(d2) < uint32(d3) {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+104))
	if d4 == 0 {
		goto aH
	}
	d5 = Fn19946(m, z)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ap = d5
D:
	if ap != 0 {
		e = ap
		g = c
		f = d
		goto b
	}
aH:
	aq = j - 1
	if uint32(y) < uint32(aq) {
		goto aI
	}
aJ:
	bK = 8
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = int32(uint32((aq^base.I32_rotr(aq, int32(16)))&-16711936)>>(uint(bK)%32)) ^ base.I32_rotr(aq, bK)
	aS = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aT == 0 {
		n = Q
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(bL) < uint32(aS) {
		goto E
	}
	bM = aS - 1
	if uint32(bL) <= uint32(bM) {
		n = Q
		goto d
	}
	A = aT
	l = bM
aK:
	aU = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aU != 0 {
		goto aL
	}
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(ee) <= 4000 {
		goto aM
	}
	bP = A + 12
	bQ = base.I32_rem_u_s(l, int32(125))
	bR = *(*int32)(unsafe.Add(a, uint32(bP+bQ<<2)))
	if bR == 0 {
		n = Q
		goto d
	}
	bS = bR
	bT = bQ
aN:
	if bS == l+1 {
		goto E
	}
	bU = bT + 1
	if bU != 125 {
		goto aO
	}
	aV = 0
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(bP+aV<<2)))
	if bV != 0 {
		bS = bV
		bT = aV
		goto aN
	}
	n = Q
d:
	bW = Fn20215(m, l0, aS, l1, n)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if bW != 0 {
		goto aQ
	}
	eh = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	bX = Fn19956(m, ei)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if bX == 0 {
		goto aR
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn20210(m, ek)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	R = bX
	S = c
	T = l1
	goto f
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)+44))
	if bJ != 0 {
		e = bJ
		g = c
		f = d
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(P)+156))
	d8 = *(*int32)(unsafe.Add(a, uint32(P)+168))
	if uint32(d8) < uint32(d7) {
		goto aS
	}
	eb = Fn19948(m, z)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ap = eb
	goto D
aS:
	d9 = Fn19947(m, z)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ap = d9
	goto D
aI:
	ed = *(*int32)(unsafe.Add(a, uint32(i+j<<2+4)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ed
	goto aJ
E:
	n = 0
	goto d
aL:
	bN = base.I32_div_u_s(l, aU)
	bO = *(*int32)(unsafe.Add(a, uint32(A+bN<<2)+12))
	if bO != 0 {
		A = bO
		l = l - bN*aU
		goto aK
	}
	n = Q
	goto d
aM:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(l)>>3))+12)))
	n = (int32(uint32(ef)>>(uint(l&7)%32)) ^ -1) & 1
	goto d
aO:
	aV = bU
	goto aP
aQ:
	U = bW
	V = 0
	B = c
	goto g
aR:
	bY = 0
	U = bY
	V = bY
	B = c
	goto g
X:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+20))
	en = *(*int32)(unsafe.Add(a, uint32(ar)+144))
	*(*int32)(unsafe.Add(a, uint32(ar)+144)) = W
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+128))
	*(*int32)(unsafe.Add(a, uint32(ar)+128)) = eo - 1
	goto t
l:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)+44))
	if b1 != 0 {
		h = b1
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)+156))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+168))
	if uint32(ey) < uint32(ex) {
		goto aT
	}
	eB = Fn19948(m, C)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	as = eB
	goto m
aT:
	ez = Fn19947(m, C)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	as = ez
	goto m
I:
	b4 = at + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b4
	o = b4
	goto J
K:
	b7 = 2
	b8 = o - b7
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eI = base.I32_div_u_s(eH, int32(5))
	b9 = 1
	eJ = base.I32_rem_u_s(b8, eI+b9)
	ca = b8 - eJ
	if ca+b9 == b3 {
		goto aU
	}
	cb = b7
aV:
	cc = cb + ca
	goto L
aU:
	cb = 3
	goto aV
M:
	h = 0
	goto c
O:
	au = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(au)+144))
	*(*int32)(unsafe.Add(a, uint32(au)+144)) = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(au)+128))
	*(*int32)(unsafe.Add(a, uint32(au)+128)) = e1 - 1
	p = e
	E = f
	goto e
N:
	av = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(av)+144))
	*(*int32)(unsafe.Add(a, uint32(av)+144)) = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(av)+128))
	*(*int32)(unsafe.Add(a, uint32(av)+128)) = e5 - 1
	h = p
	goto c
}
func Fn20443(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn20045(m, l0, t, cO, cP)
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
	Fn19853(m, ba, P)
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
	Fn19917(m, l0, 8569586, d)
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
	Fn20319(m, f, r)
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
	bA = 25702500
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
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[31]))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[31]))))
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
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[31]))))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[31]))))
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
	dl = Fn20510(m, l0, c)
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
	dn = Fn20575(m, l0, c, ao)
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
	bQ = 8651362
ar:
	Fn19917(m, l0, bQ, 0)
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
	bm = Fn20573(m, l0, c, 129, bl, bl)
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
	bX = Fn20048(m, l0)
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
	bQ = 8893576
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
	dJ = Fn19935(m, p)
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
	dP = Fn20489(m, o+-44, l2)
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
	dW = Fn20353(m, b, 73, 0, ay)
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
	Fn20557(m, l0, l, dZ, 1, d0)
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
	ea = Fn20354(m, b, 147, d9, l, b2)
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
	Fn20583(m, l0)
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
	Fn20576(m, l0, c, l2, h)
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
	em = Fn20353(m, b, 120, aC, aB)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	Fn20577(m, l0, I)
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
	v = Fn20539(m, l0, l1, l2, aF, aF, aF, b9, at)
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
	Fn20578(m, b, c, h, -1, K)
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
	k = Fn19876(m, g, base.I64_extend_i32_u(av+2))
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
	aJ = Fn20485(m, b, 15)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	eI = Fn20579(m, l0, c, 116, 8, h, k, o+-4, o+-8)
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
	e8 = Fn20061(m, b, 28, cw, Y, X, q)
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
	Fn20581(m, l0, c)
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
	fj = Fn20486(m, b, 124, h)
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
	fn = Fn20477(m, b, 7, 0, 1, cz, aX, -12)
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
	Fn20494(m, b, N)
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
	d5 = Fn20477(m, b, 147, d3, l, b0, d4, -1)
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
	ed = Fn20060(m, b, 147, b3, l, 0)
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
	ej = Fn20353(m, b, 77, ca, aA)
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
	es = Fn20486(m, b, 145, h)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aY
aZ:
	eu = Fn20353(m, b, 88, i, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto a0
E:
	Fn20541(m, b, cI)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	Fn20550(m, v)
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
	Fn20582(m, l0, c, ao, fr, fs, aP, cy, base.B2i32(ft == 0), 11, x, ch)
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
	fc = Fn20354(m, b, 48, aD, cx, L)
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
	fa = Fn20353(m, b, 136, w, L)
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
	e4 = Fn20579(m, l0, c, 116, 8, h, k, o+-4, o+-8)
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
	Fn20550(m, v)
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
	cs = Fn20486(m, b, 36, w)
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
	eZ = Fn20354(m, b, 96, w, ct, L)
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
	eS = Fn20353(m, b, 158, aD, K)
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
	eM = Fn20580(m, eL, u)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cq = eM
bE:
	eO = Fn20477(m, b, 99, J, q, Z, cq, q)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = Fn20061(m, b, 140, w, Z, J, q)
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
	Fn20578(m, b, c, h, ex, aH)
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
	Fn20550(m, v)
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
	Fn20540(m, b, aE)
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
	eV = Fn20579(m, l0, c, 116, 8, h, 0, o+-4, o+-8)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto bB
by:
	cu = 25702520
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
	fx = Fn20353(m, b, 40, w, N+1)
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
	cJ = 25702520
	goto bJ
bq:
	cK = 25702520
	goto br
aM:
	Fn20584(m, b, i, 8904762)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto aN
M:
	Fn19857(m, f, n)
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
	fW = *(*int32)(unsafe.Add(a, _consts[32]))
	if fW != 0 {
		goto bL
	}
bM:
	f4 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn19856(m, f, e)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	goto c
bL:
	fX = *(*int32)(unsafe.Add(a, _consts[34]))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	f0 = 25702016
	f1 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = f1 - fY
	f2 = 25702052
	f3 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = f3 - 1
	goto bM
}
func Fn20737(m *base.Module, l0 int32, l1 int32) int64 {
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
	aZ = Fn20737(m, l0, q)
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
	a0 = Fn20737(m, l0, r)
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
	a1 = Fn20751(m, l0, bh)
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
	a2 = Fn20737(m, l0, s)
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
	a3 = Fn20737(m, l0, t)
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
	a4 = Fn20737(m, l0, v)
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
	a5 = Fn20737(m, l0, w)
	a = m.M
	j = a5
	goto e
}
func Fn20751(m *base.Module, l0 int32, l1 int32) int64 {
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
	bT = Fn20737(m, l0, w)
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
	bU = Fn20737(m, l0, x)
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
	bV = Fn20737(m, l0, y)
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
	bW = Fn20737(m, l0, z)
	a = m.M
	r = bW
	goto d
p:
	if aN&8454144 != 0 {
		s = 0
		goto e
	}
	bX = Fn20737(m, l0, A)
	a = m.M
	s = bX
	goto e
O:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+44))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bY = Fn20751(m, l0, bH)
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
	bZ = Fn20737(m, l0, B)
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
	b0 = Fn20737(m, l0, C)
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
func Fn20784(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, g, c, bF, b, z, ax, ay, bG, bH, bI, bJ, A, B, az, aA int32
	var bK, bL, bM, bN, C, ab, bO, aB, bP, bQ, D, ac, bR, bS, bT, bU int32
	var bV, bW, aC, E, bX, bY, aD, aE, bZ, K, aF, b0, b1, L, aG, s int32
	var k, N, b2, O, ad, aH, b3, b4, P, ae, aI, b5, b6, aJ, t, b7 int32
	var Q, b8, b9, ca, cb, cc, cd, ce, af, F, cf, u, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, aK, cp, aL, cq, aM, aN, G, cr, aO, aP, cs int32
	var R, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, aQ, aR int32
	var aS, aT, cG, cH, aU, aV, cI, cJ, aW, cK, ag, ah, cL, cM, cN, cO int32
	var cP, cQ, aX, H, S, cR, ai, aY, cS, cT, cU, aZ, cV, cW, T, U int32
	var a0, cX, V, h, a1, cY, a2, cZ, a3, c0, aj, a4, c1, c2, a5, c3 int32
	var c4, ak, al, W, a6, a7, a8, a9, ba, am, c5, c6, c7, c8, bb, c9 int32
	var da, bc, db, X, bd, l, dc, dd, de, df, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, I, be, bf, Y, bg, an, dq, dr, ao, ds, dt, ap int32
	var bh, aq, du, dv, dw, bi, dx, dy, bj, dz, dA, bk, bl, dB, dC, Z int32
	var bm, ar, as, dD, dE, dF, bn, dG, bo, dH, q, dI, dJ, bp, bq, dK int32
	var br, dL, dM, bs, bt, dN, dO, dP, dQ, dR, bu, dS, bv, dT, bw, bx int32
	var J, dU, by, e, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, ed, bz, ee, ef, at, eg, eh, ei, ej, au int32
	var av, ek, v, w, n, bA, x, r, bB, el, em, en, f, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, o, i int32
	var p, eF, eG, bC, aw, eH, y, eI, d int32
	var eJ, eK, eL, eM, aa, eN, bD, bE int64
	_, _, _, _, _, _, _, _, _, _ = ct, cz, cB, dk, dm, d6, d8, em, ez, eB
	j = 0
	g = m.G0
	c = g + -64
	m.G0 = c
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z == j {
		A = j
		goto i
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(z)+16)))
	ay = 514
	if ax&ay != ay {
		goto s
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+18)))
	if bG != 1 {
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	A = bH
i:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == 0 {
		C = j
		goto j
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(B)+16)))
	aA = 514
	if az&aA != aA {
		goto t
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+18)))
	if bK != 1 {
		goto t
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = bL
j:
	if A != 0 {
		goto F
	}
	ab = 9355702
G:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if bO&8 != 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aG+2 <= L {
		goto I
	}
	if C != 0 {
		goto J
	}
	s = 9355702
K:
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < L {
		goto L
	}
M:
	if b+460 == k {
		goto N
	}
	aa = base.I64_extend_i32_s(L)<<4 + 16
	if k == 0 {
		goto O
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(ca) <= uint32(k) {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(cb) <= uint32(k) {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(k) < uint32(cc) {
		goto k
	}
	eN = int64(*(*uint16)(unsafe.Add(a, uint32(b)+310)))
	if uint64(aa) <= uint64(eN) {
		F = k
		goto l
	}
k:
	cd = Fn19877(m, b, k, aa)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	af = cd
Q:
	if af == 0 {
		d = c
		goto b
	}
	F = af
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	cf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = F + cf<<4
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(u))) = bD
	cg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+16))
	cj = Fn20109(m, ci, ab, g+-12, g+-20, g+-4, g+-8)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	switch cj {
	case 0:
		goto R
	default:
	case 7:
		goto S
	}
d:
	aP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ct = Fn19921(m, cs, R, -1, aP, -1)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if R == 0 {
		d = c
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, _consts[32]))
	if cv != 0 {
		goto T
	}
U:
	cD = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[cD].(func(*base.Module, int32))(m, R)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	d = c
b:
	m.G0 = d - -64
	return
s:
	if ax&1 != 0 {
		A = 0
		goto i
	}
	bI = Fn19870(m, z, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ == 0 {
		A = bI
		goto i
	}
a:
	return
t:
	if az&1 != 0 {
		C = j
		goto j
	}
	bM = Fn19870(m, B, 1)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	C = bM
	goto j
F:
	ab = A
	goto G
c:
	if i == 0 {
		d = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+16)))
	if eG&1 == 0 {
		d = p
		goto b
	}
	switch i - 100 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if i == 516 {
		y = 9086583
		goto e
	}
	bC = 8589549
	aw = i & 255
	if 28 < uint32(aw) {
		y = bC
		goto e
	}
	if int32(1)<<(uint(aw)%32)&21037060 != 0 {
		y = bC
		goto e
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[37])))
	y = eH
e:
	Fn19995(m, o, y, -1, 1, 0)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	d = p
	goto b
u:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bB
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	em = Fn19921(m, el, bA, -1, bB, -1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if f == 0 {
		o = n
		i = x
		p = r
		goto c
	}
	if b == 0 {
		goto v
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(eo) <= uint32(f) {
		goto w
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(ep) <= uint32(f) {
		goto X
	}
	er = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(f) < uint32(er) {
		goto w
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	o = n
	i = x
	p = r
	goto c
f:
	if v == 0 {
		o = l0
		i = w
		p = c
		goto c
	}
	n = l0
	bA = v
	x = w
	r = c
	goto u
m:
	ek = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v = ek
	w = av
	goto f
x:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = au
	v = au
	w = 0
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	ei = Fn20047(m, b, 8796671, c)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	au = ei
	goto x
I:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	eg = Fn20047(m, b, 8953371, g+-32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	au = eg
	goto x
n:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bd != 0 {
		goto Y
	}
Z:
	if X != 0 {
		q = X
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I <= 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bf = 0
	if I != 1 {
		goto aa
	}
	bh = bf
ab:
	aq = *(*int32)(unsafe.Add(a, uint32(be+bh<<4)+4))
	if aq == 0 {
		goto p
	}
	du = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = dv
p:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+180)) = uint8(dw)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi & -17
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if dx&8 != 0 {
		d = c
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+77)))
	*(*uint8)(unsafe.Add(a, uint32(b)+84)) = uint8(dz)
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+78)))
	if dA&1 == 0 {
		goto ac
	}
	Z = I
ad:
	if 2 <= Z {
		goto ae
	}
af:
	if bi&1 != 0 {
		d = c
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dH & -2
	d = c
	goto b
z:
	db = 3
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(db)
	X = bc
	goto n
ag:
	c9 = Fn20047(m, b, 8931903, 0)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c9
	bc = 1
	goto z
A:
	S = Fn20110(m, b, aX)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = S
	if S == 0 {
		goto ah
	}
	ai = 0
	aY = 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(S)+76)))
	if cS == ai {
		T = ai
		U = aY
		goto q
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(S)+77)))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if cT == cU {
		T = ai
		U = aY
		goto q
	}
	aZ = 0
	cV = Fn20047(m, b, 8801158, aZ)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cV
	T = 1
	U = aZ
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(a0)))
	V = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+12)))
	if a1 != 0 {
		goto B
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+89)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+232))
	if a2 != 0 {
		goto ai
	}
aj:
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(cY)
B:
	a3 = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if aj != 0 {
		goto ak
	}
	a5 = a3
al:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cX
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(V)+24)))
	c4 = c3&65523 | a5
	*(*uint16)(unsafe.Add(a, uint32(V)+24)) = uint16(c4)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+32))
	al = 0
	if a1 == al {
		goto am
	}
	a7 = al
	a8 = a3
	a9 = 1
	ba = al
an:
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(a7)
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(a9)
	c5 = 3
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(c5)
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	c7 = base.B2i32(ak&32 == am) | c6&254
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(c7)
	if U == am {
		X = T
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if c8 != 0 {
		goto ao
	}
	bb = 7
ap:
	X = bb
	goto n
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Fn19977(m, cO)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = K
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(cQ)
	aX = K
	H = D
	goto A
H:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	bP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+180)))
	D = bP + bQ<<4
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ac == aB {
		goto ar
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if bR != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(c)+48))
		v = bS
		w = 5
		goto f
	}
ar:
	bT = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if bT != 0 {
		goto as
	}
	bV = Fn19861(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		d = c
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, _consts[38]))
	if aC == 0 {
		d = c
		goto b
	}
	E = aC
at:
	bX = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bY = Fn27948(m, 8992527, bX)
	a = m.M
	if bY != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = E
	aE = Fn20058(m, E, 23784940, b, g+-12, 0, 256)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	if aE != 0 {
		av = aE
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aF = Fn20110(m, b, K)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if aF != 0 {
		goto aq
	}
	Fn19977(m, K)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	av = 7
	goto m
as:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v = bU
	w = 5
	goto f
au:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if aD != 0 {
		E = aD
		goto at
	}
	d = c
	goto b
J:
	s = C
	goto K
L:
	N = j
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(k+N<<4)))
	O = 0
aw:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(O+b2))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(O+s))))
	if ad == aH {
		goto ax
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[31]))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[31]))))
	if b3 != b4 {
		goto ay
	}
az:
	O = O + 1
	goto aw
ay:
	if N != 0 {
		goto C
	}
	P = 0
aA:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[39]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(P+s))))
	if ae == aI {
		goto aB
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[31]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[31]))))
	if b5 != b6 {
		goto C
	}
aC:
	P = P + 1
	goto aA
ax:
	if ad != 0 {
		goto az
	}
	goto y
C:
	aJ = N + 1
	if aJ != L {
		N = aJ
		goto av
	}
	goto M
aB:
	if ae != 0 {
		goto aC
	}
	goto y
N:
	t = Fn19876(m, b, 48)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eJ = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(t))) = eM
	F = t
	goto l
O:
	b8 = Fn19876(m, b, aa)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	af = b8
	goto Q
P:
	if 129 <= uint64(aa) {
		goto k
	}
	F = k
	goto l
R:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bE&137438953472 == 0 {
		goto aD
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bE&68719476736 == 0 {
		goto aE
	}
	aR = aQ
aF:
	aS = aR
aG:
	aT = aS | 256
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aT
	cG = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aU = u + 4
	aV = Fn20058(m, cG, cH, b, aU, 0, aT)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cJ + aW
	cK = Fn27955(m, s)
	a = m.M
	ag = cK + aW
	ah = Fn19876(m, b, base.I64_extend_i32_u(ag))
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	if ah == 0 {
		goto D
	}
	if ag == 0 {
		goto D
	}
	base.MemoryCopy(m, ah, s, ag)
D:
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(cM)
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	switch aV {
	case 0:
		goto aH
	default:
		bc = aV
		goto z
	case 19:
		goto ag
	}
S:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if cl != 0 {
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if cm != 0 {
		goto d
	}
	cn = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < co {
		goto aI
	}
aJ:
	aK = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(aK)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cp + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if aL == aK {
		goto d
	}
	Fn19917(m, aL, 8397341, 0)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = 7
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+168))
	if aN == 0 {
		goto d
	}
	G = aN
aK:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	cr = *(*int32)(unsafe.Add(a, uint32(G)+40))
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = cr + 1
	aO = *(*int32)(unsafe.Add(a, uint32(G)+168))
	if aO != 0 {
		G = aO
		goto aK
	}
	goto d
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto aJ
T:
	cw = *(*int32)(unsafe.Add(a, _consts[34]))
	cx = m.T0[cw].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = 25702016
	cA = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cA - cx
	cB = 25702052
	cC = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = cC - 1
	goto U
aD:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aS = cF&-8 | 1
	goto aG
aE:
	aR = aQ & -5
	goto aF
aH:
	cN = *(*int32)(unsafe.Add(a, uint32(aU)))
	aX = cN
	H = u
	goto A
ah:
	T = 7
	U = j
	goto q
ai:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+43)))
	if cZ == 2 {
		goto B
	}
	goto aj
ak:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = c1
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(a4)+24)))
	a5 = c2 & 12
	goto al
am:
	if ak&8 != 0 {
		goto aL
	}
	W = 2
aM:
	if ak&16 != 0 {
		goto aN
	}
	a6 = W << 2
aO:
	a7 = W
	a8 = 1
	a9 = 0
	ba = a6 | W
	goto an
aL:
	W = 3
	goto aM
aN:
	a6 = 12
	goto aO
ao:
	bb = 0
	goto ap
Y:
	l = bd - 4
aP:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	if dc != 0 {
		goto r
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if dd != 0 {
		goto r
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if de != 0 {
		goto r
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if df == 0 {
		goto aQ
	}
r:
	l = l - 1
	goto aP
aQ:
	dg = *(*int32)(unsafe.Add(a, _consts[32]))
	if dg != 0 {
		goto aR
	}
aS:
	do = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[do].(func(*base.Module, int32))(m, l)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto Z
aR:
	dh = *(*int32)(unsafe.Add(a, _consts[34]))
	di = m.T0[dh].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	dk = 25702016
	dl = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = dl - di
	dm = 25702052
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = dn - 1
	goto aS
o:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+182)))
	if dI&8 != 0 {
		av = q
		goto m
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = dJ - 1
	bq = bp << 4
	dK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq+dK)+4))
	if br != 0 {
		goto aT
	}
aU:
	Fn19944(m, b)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bp
	if base.B2i32(q != 3082)&base.B2i32(q != 7) == 0 {
		goto aV
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bz != 0 {
		n = l0
		bA = bz
		x = q
		r = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	ee = Fn20047(m, b, 8573737, g+-48)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	at = ee
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	v = at
	w = q
	goto f
aa:
	Y = be + 20
	bg = bf
aX:
	an = *(*int32)(unsafe.Add(a, uint32(Y-16)))
	if an != 0 {
		goto aY
	}
aZ:
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ao != 0 {
		goto a0
	}
a1:
	ap = bg + 2
	if I&2147483646 != ap {
		Y = Y + 32
		bg = ap
		goto aX
	}
	if I&1 == 0 {
		goto p
	}
	bh = ap
	goto ab
aY:
	dq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = dr
	goto aZ
a0:
	ds = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ds)+4)) = dt
	goto a1
ac:
	bk = 0
	bl = Fn20054(m, b, bk, g+-16, bk)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if bl != 0 {
		q = bl
		goto o
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = dC
	goto ad
ae:
	bm = 4
	ar = Z<<(uint(bm)%32) - bm
	as = Z + 1
a2:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(dD+ar)))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+78)))
	if dF&1 == 0 {
		goto a3
	}
a4:
	bo = as - 1
	if 2 < uint32(bo) {
		ar = ar - 16
		as = bo
		goto a2
	}
	goto af
a3:
	bn = Fn20054(m, b, as-2, g+-16, 0)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	if bn != 0 {
		q = bn
		goto o
	}
	goto a4
aT:
	Fn19977(m, br)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = dM + bq
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bt
	goto aU
aV:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if dO != 0 {
		goto g
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if dP != 0 {
		goto g
	}
	dQ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < dR {
		goto a5
	}
a6:
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(bu)
	dS = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dS + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if bv == bu {
		goto g
	}
	Fn19917(m, bv, 8397341, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 7
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+168))
	if bx == 0 {
		goto g
	}
	J = bx
a7:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 7
	dU = *(*int32)(unsafe.Add(a, uint32(J)+40))
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = dU + 1
	by = *(*int32)(unsafe.Add(a, uint32(J)+168))
	if by != 0 {
		J = by
		goto a7
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if e == 0 {
		goto h
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(dV) <= uint32(e) {
		goto E
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(dW) <= uint32(e) {
		goto a8
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(e) < uint32(dY) {
		goto E
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
h:
	ec = Fn20047(m, b, 8397341, 0)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	at = ec
	goto aW
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto a6
E:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if d0 != 0 {
		goto a9
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[32]))
	if d2 != 0 {
		goto ba
	}
bb:
	ea = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[ea].(func(*base.Module, int32))(m, e)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto h
a8:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e
	goto h
a9:
	Fn19856(m, b, e)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto h
ba:
	d3 = *(*int32)(unsafe.Add(a, _consts[34]))
	d4 = m.T0[d3].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	d6 = 25702016
	d7 = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = d7 - d4
	d8 = 25702052
	d9 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = d9 - 1
	goto bb
v:
	ev = *(*int32)(unsafe.Add(a, _consts[32]))
	if ev != 0 {
		goto bc
	}
bd:
	eD = *(*int32)(unsafe.Add(a, _consts[33]))
	m.T0[eD].(func(*base.Module, int32))(m, f)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	o = n
	i = x
	p = r
	goto c
w:
	et = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if et == 0 {
		goto v
	}
	Fn19856(m, b, f)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	o = n
	i = x
	p = r
	goto c
X:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = f
	o = n
	i = x
	p = r
	goto c
bc:
	ew = *(*int32)(unsafe.Add(a, _consts[34]))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	ez = 25702016
	eA = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = eA - ex
	eB = 25702052
	eC = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = eC - 1
	goto bd
W:
	y = 8838729
	goto e
V:
	y = 8838418
	goto e
}
func Fn21727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	r = Fn21717(m, l0, l1, 8569273, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if r != 0 {
		c = r
		goto a
	}
	Fn21745(m, l0, l1, 17)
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
	I = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[40]))))
	l = I
	goto j
f:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = base.B2i32(aK == 42)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C + B
	D = Fn21717(m, l0, l1, 8580213, b+112)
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
	aP = *(*int32)(unsafe.Add(a, _consts[41]))
	if aP <= 0 {
		goto c
	}
s:
	G = 2
	aQ = *(*int32)(unsafe.Add(a, uint32(d<<(uint(G)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(E<<(uint(G)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	Fn21459(m, l0, 9005384, b+96)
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
	aE = *(*int32)(unsafe.Add(a, _consts[41]))
	if aE <= 0 {
		goto d
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9107192
	aF = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	Fn21459(m, l0, 9005384, b+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
d:
	aH = 21
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(aH)
	aI = Fn21748(m, l0, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	c = aI
	goto a
m:
	az = Fn21747(m, l0, l1, l2, 0)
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
	x = Fn21717(m, l0, l1, 8569078, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if x != 0 {
		c = x
		goto a
	}
	Fn21745(m, l0, l1, 34)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	c = 0
	goto a
o:
	K = Fn21744(m, l0, l1, l2)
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
	ac = Fn21744(m, l0, l1, l2)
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
	t = Fn21717(m, l0, l1, 8557809, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if t != 0 {
		c = t
		goto a
	}
	Fn21745(m, l0, l1, 17)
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
	ai = *(*int32)(unsafe.Add(a, _consts[41]))
	if ai <= 0 {
		goto e
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9063818
	aj = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	Fn21459(m, l0, 9005384, b+80)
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
	ah = *(*int32)(unsafe.Add(a, _consts[41]))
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
	ap = Fn21746(m, l0, l1, l2, aT)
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
	y = Fn21717(m, l0, l1, 8569257, b+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if y != 0 {
		c = y
		goto a
	}
	Fn21745(m, l0, l1, 26)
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
	aD = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < aD {
		goto w
	}
	goto d
r:
	aN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aN <= 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < aO {
		goto s
	}
	goto c
	goto c
}
func Fn21734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn21717(m, l0, l1, 8989191, b+32)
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
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	if C <= 0 {
		goto a
	}
i:
	l = 2
	D = *(*int32)(unsafe.Add(a, uint32(c<<(uint(l)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(j<<(uint(l)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn21459(m, l0, 9005384, b+16)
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
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	if s <= 0 {
		goto b
	}
k:
	h = 2
	t = *(*int32)(unsafe.Add(a, uint32(c<<(uint(h)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(f<<(uint(h)%32))+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn21459(m, l0, 9005384, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(c)
	w = Fn21750(m, l0, l1, l2, 200, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[41]))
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
	B = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < B {
		goto i
	}
	goto a
	goto a
}
func Fn21744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn21717(m, l0, l1, 8569200, b+16)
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
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if q <= 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9076000
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn21459(m, l0, 9005384, b)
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
	z = Fn21734(m, l0, l1, l2, int32(uint32(y&8192)>>13), 20)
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
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < p {
		goto i
	}
	goto a
d:
	B = Fn21749(m, l0, l1, l2)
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
func Fn21749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn21717(m, l0, l1, 8958675, d+-48)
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
	A = *(*int32)(unsafe.Add(a, _consts[41]))
	if A <= 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9019718
	B = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn21459(m, l0, 9005384, b)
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
	E = Fn21751(m, l0, l1, l2)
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
	f = Fn21717(m, l0, l1, 8569257, d+-16)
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
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	if r <= 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9101259
	s = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	Fn21459(m, l0, 9005384, d+-32)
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
	q = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < q {
		goto j
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y <= 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < z {
		goto h
	}
	goto a
	goto a
}
func Fn21750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn21450(m, l0, 9209038, c+16)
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
	Fn21447(m, l0, 8853655, 0)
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
	x = Fn21727(m, l0, l1, l2, 1, 15)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
	goto b
l:
	v = Fn21727(m, l0, l1, l2, 1, 14)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = v
	goto b
k:
	t = Fn21727(m, l0, l1, l2, 1, 13)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
i:
	r = Fn21748(m, l0, l1, l2)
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
	f = Fn21717(m, l0, l1, 8569257, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto b
	}
	Fn21745(m, l0, l1, 25)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
d:
	p = Fn21752(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = p
	goto b
}
func Fn21751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aG = Fn21754(m, l0, l1, aF)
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
	Z = *(*int32)(unsafe.Add(a, _consts[41]))
	if Z <= 0 {
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9103824
	aa = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn21459(m, l0, 9005384, b - -64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	r = 13
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(r)
	ac = Fn21727(m, l0, l1, l2, 1, r)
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
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < Y {
		goto l
	}
	goto c
a:
	return 0
i:
	ae = Fn21753(m, l0, l1, 0)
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
	aw = Fn21717(m, l0, l1, 8569073, b+32)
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
	aB = *(*int32)(unsafe.Add(a, _consts[41]))
	if aB <= 0 {
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9027731
	aC = *(*int32)(unsafe.Add(a, uint32(S<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	Fn21459(m, l0, 9005384, b)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[43]))))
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
	Q = 9019544
v:
	R = Q
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	ar = Fn21717(m, l0, l1, 8568982, b+16)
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[43]))))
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
	Q = 9019365
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	au = Fn21717(m, l0, l1, 8569086, b+48)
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
	aA = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < aA {
		goto p
	}
	goto b
	goto b
}
func Fn21752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn21717(m, l0, l1, 8958675, b+16)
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
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	if o <= 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9019718
	p = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	Fn21459(m, l0, 9005384, b)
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
	s = Fn21751(m, l0, l1, l2)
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
	n = *(*int32)(unsafe.Add(a, _consts[41]))
	if 0 < n {
		goto f
	}
	goto a
	goto a
}
func Fn24613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	eD = Fn27948(m, cb, 8548835)
	a = m.M
	if eD == 0 {
		goto ad
	}
	fp = Fn27948(m, cb, 8547149)
	a = m.M
	if fp != 0 {
		a1 = i
		F = b
		a2 = d
		G = e
		goto l
	}
	fq = *(*int32)(unsafe.Add(a, _consts[44]))
	cw = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	bl = cw + 1
	eo = base.I64_extend_i32_u(bl) * 100
	if base.I32_wrap_i64(int64(uint64(eo)>>32)) != 0 {
		goto ae
	}
	cx = base.I32_wrap_i64(eo)
af:
	Z = Fn25405(m, cx)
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
	fu = *(*int32)(unsafe.Add(a, _consts[44]))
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
	hU = *(*int32)(unsafe.Add(a, _consts[44]))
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
	iF = *(*int32)(unsafe.Add(a, _consts[44]))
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
	*(*int32)(unsafe.Add(a, uint32(k))) = 24307284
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
	e2 = Fn25403(m, bb+-56, k, d)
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
	fa = *(*int32)(unsafe.Add(a, _consts[44]))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(e)+116))
	Fn26382(m, fb, fc, bf, d)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	fe = Fn26647(m, k)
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
	eZ = Fn26892(m, az)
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
	Fn25407(m, J)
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
	f1 = Fn27948(m, j, 8478455)
	a = m.M
	if f1 == c6 {
		l = c6
		goto b
	}
	f2 = Fn27948(m, j, 8644096)
	a = m.M
	if f2 == 0 {
		l = 1
		goto b
	}
	f3 = Fn27948(m, j, 9200396)
	a = m.M
	if f3 == 0 {
		l = 2
		goto b
	}
	f4 = Fn27948(m, j, 9200219)
	a = m.M
	if f4 == 0 {
		l = 3
		goto b
	}
	f5 = Fn27948(m, j, 9200405)
	a = m.M
	if f5 == 0 {
		l = 4
		goto b
	}
	f6 = Fn27948(m, j, 9196027)
	a = m.M
	if f6 == 0 {
		l = 5
		goto b
	}
	f7 = Fn27948(m, j, 9189334)
	a = m.M
	if f7 == 0 {
		l = 6
		goto b
	}
	f8 = Fn27948(m, j, 9189161)
	a = m.M
	if f8 == 0 {
		l = 7
		goto b
	}
	f9 = Fn27948(m, j, 9189343)
	a = m.M
	if f9 == 0 {
		l = 8
		goto b
	}
	ga = Fn27948(m, j, 9188593)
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
	hC = *(*int32)(unsafe.Add(a, _consts[44]))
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
	dj = Fn27948(m, n, 8694229)
	a = m.M
	if gv == 0 {
		goto bx
	}
	if dj == 0 {
		goto by
	}
	gW = Fn27948(m, n, 8806087)
	a = m.M
	if gW == 0 {
		goto bz
	}
	gX = Fn27948(m, n, 8599879)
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
	*(*int32)(unsafe.Add(a, uint32(p))) = 24307284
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
	hq = Fn26647(m, p)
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
	gx = Fn27948(m, n, 8806087)
	a = m.M
	if gx == 0 {
		goto bW
	}
	gy = Fn27948(m, n, 8599879)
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
	*(*int32)(unsafe.Add(a, uint32(o))) = 24307284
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
	gT = Fn26647(m, o)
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
	gK = Fn26892(m, aM)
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
	hh = Fn26892(m, aQ)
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
func Fn25548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		ac = 9355702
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
	bR = Fn25397(m, c+136, ac, -1, l3)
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
	bo = Fn27941(m, at, 64, dQ)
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
	br = Fn27947(m, H+1, bq)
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
	dS = Fn27955(m, l0+5)
	a = m.M
	dT = Fn27955(m, l0+17)
	a = m.M
	dU = Fn27955(m, l0+23)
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
	Fn25521(m, d)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dZ)
	bu = l0 + 9
	bv = l0 + 17
	W = Fn27955(m, bv)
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
	X = Fn27955(m, by)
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
	Fn25407(m, ex)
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
	aD = 9355702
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
	aG = Fn27941(m, I, 64, aF)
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 23948564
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
	Fn26428(m, b+128, b, l3)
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
	Fn25407(m, dE)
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
	Fn25407(m, dK)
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
	b3 = Fn25400(m, b - -64, K, l3)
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
	aY = Fn27941(m, N+A, 61, z-A)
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
	bb = Fn27948(m, cl, cm)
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
	cB = Fn25400(m, b+184, base.I32_extend8_s(k), l3)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cF = Fn25397(m, b+184, cD, cE, l3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = Fn25400(m, b+184, 61, l3)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cL = Fn25397(m, b+184, cJ, cK, l3)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	ap = 59
	aq = 1
t:
	cN = Fn25400(m, b+184, base.I32_extend8_s(ap), l3)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cR = Fn25397(m, b+184, cP, cQ, l3)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	cT = Fn25400(m, b+184, 61, l3)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)))
	cW = Fn25397(m, b+184, cV+o, T-o, l3)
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
	cZ = Fn25400(m, b+184, base.I32_extend8_s(F), l3)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	c3 = Fn25397(m, b+184, c1, c2, l3)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	c5 = Fn25400(m, b+184, 61, l3)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c9 = Fn25397(m, b+184, c7, c8, l3)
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
	cg = Fn25400(m, b+8, a3, l3)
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
	a7 = Fn27941(m, a6+i, 59, a5-i)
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
	co = Fn25400(m, b+184, base.I32_extend8_s(k), l3)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cs = Fn25397(m, b+184, cq, cr, l3)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn25400(m, b+184, 61, l3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cy = Fn25397(m, b+184, cw, cx, l3)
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
	Fn25407(m, dc)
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
	Fn25407(m, dH)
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
	Fn25521(m, d)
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
	Fn24767(m, em+4, c+24)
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
	Fn24767(m, ay+8, c+16)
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
	Fn25521(m, d)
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
	Fn24872(m, d3)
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
	Fn24767(m, d7+4, c+8)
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
	Fn25521(m, d)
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
	d2 = Fn26907(m, Y, bz, Z, l3)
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
	ee = Fn27955(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bE
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ee
	ef = Fn27955(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bF
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ef
	eg = Fn27955(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eg
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c+86))))
	eH = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e))) = eJ
	Fn25520(m, d, e+16, e+8, e, eh)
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
	Fn25521(m, d)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ep)
	goto b
}
func Fn25804(m *base.Module, l0 int32) int32 {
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
	Fn26919(m, b, h)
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
	a7 = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	L = dh
	goto ai
v:
	a9 = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	N = dp
	goto aq
C:
	bb = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	O = dx
	goto N
l:
	bd = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = Fn26915(m, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	fU = Fn26918(m, b)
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
	d4 = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	eF = Fn26915(m, b)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	fZ = Fn26918(m, b)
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
	eC = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	fd = Fn26915(m, b)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	f4 = Fn26918(m, b)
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
	fa = Fn26915(m, b)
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
	Fn26919(m, b, h)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	fL = Fn26915(m, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	f9 = Fn26918(m, b)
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
	fI = Fn26915(m, b)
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
func Fn26808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var c, by, b, i, bz, D, bA, bB, bC, bD, bE, bF, bG, o, aB, bH int32
	var p, bI, aC, bJ, E, F, G, aD, aE, aF, H, aG, I, aH, bK, bL int32
	var J, bM, bN, aI, aJ, bO, bP, aK, K, bQ, j, bR, L, bS, bT, bU int32
	var bV, bW, bX, bY, aL, bZ, b0, b1, b2, b3, b4, b5, b6, b7, N, b8 int32
	var q, b9, ca, cb, r, cc, cd, ce, cf, cg, s, ch, aM, ci, O, P int32
	var Q, aN, aO, aP, R, aQ, S, cj, ck, cl, cm, cn, T, aR, co, U int32
	var cp, cq, V, W, X, aS, aT, aU, Y, aV, Z, cr, cs, ct, aW, cu int32
	var k, cv, aa, cw, cx, cy, cz, cA, cB, cC, cD, aX, cE, ab, aY, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aZ, cR, cS, cT, cU int32
	var a0, cV, cW, d, cX, cY, cZ, c0, c1, c2, c3, c4, t, c5, c6, c7 int32
	var ac, ad, ae, a1, a2, a3, af, a4, ag, ah, c8, u, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int32
	var dt, a5, du, dv, v, dw, dx, ai, a6, dy, aj, ak, al, a7, a8, a9 int32
	var am, ba, an, bb, bc, dz, dA, dB, dC, dD, dE, bd, dF, ao, dG, ap int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, be, dP, aq, bf, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, bg, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, ar, ea, eb, g, ec, ed, w, ee, bh, ef, as, at, au, bi, bj int32
	var bk, av, bl, aw, bm, eg, eh, x, bn, ei, ej, ek, el, em, l, en int32
	var eo, ep, eq, er, y, bo, es, et, eu, ev, ew, ex, ey, ez, eA, z int32
	var bp, eB, eC, eD, eE, eF, n, eG, eH, eI, eJ, eK, A, bq, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, br, eW, B, h, ax, ay, eX int32
	var e, bs, eY, C, eZ, e0, f, e1, bt, e2, bu, bv, az, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, aA, fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, fn int32
	var fo, fp, bw, bx, fq, fr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bS, b6, cf, cw, cA, cI, dc, dB, dH, dL, dT, ez, eS, eZ
	c = 0
	by = m.G0
	b = by - 896
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = c
	i = 40
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+848)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = b + 849
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+788)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = b + 793
	*(*uint16)(unsafe.Add(a, uint32(b)+792)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b + 737
	*(*uint16)(unsafe.Add(a, uint32(b)+736)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = b + 681
	*(*uint16)(unsafe.Add(a, uint32(b)+680)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = b + 625
	*(*uint16)(unsafe.Add(a, uint32(b)+624)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(l7)))
	if c < bz {
		aA = c
		goto n
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+340)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = b + 341
	if l4 == D {
		goto h
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bA == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l4
	bB = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bB
	fo = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fo
	Fn26427(m, b+276, l5, b+24, b+388)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn25392(m, b+332, b+276)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if bE != 0 {
		goto A
	}
B:
	o = b + 260
	aB = 8472682
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	bH = Fn27955(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bH
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if p != bI {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if p != 0 {
		goto C
	}
D:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = aH
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aH)
h:
	if l5 == 0 {
		goto E
	}
	J = l5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = J
	bM = Fn27955(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bM
	fp = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fp
	Fn26443(m, b+276, b+16, b+388)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aI = 0
	aJ = 112
	base.MemoryFill(m, b+504, aI, aJ)
	base.MemoryFill(m, b+392, aI, aJ)
	Fn25395(m, b+672, b+276, b+388)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	Fn25395(m, b+728, b+276, b+388)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if aK <= 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = aK
	az = 0
G:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if e3 != 0 {
		goto H
	}
I:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+340)))
	if e6 != 0 {
		goto J
	}
K:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+624)))
	if e9 == 0 {
		aA = az
		goto n
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+616))
	Fn25407(m, fa)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aA = az
n:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+680)))
	if fc != 0 {
		goto L
	}
M:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+736)))
	if ff != 0 {
		goto N
	}
O:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+792)))
	if fi != 0 {
		goto P
	}
Q:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+848)))
	if fl != 0 {
		goto R
	}
p:
	m.G0 = b + 896
	return aA
a:
	return 0
A:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25407(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto B
C:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	E = 0
	if p == E {
		I = E
		goto q
	}
	F = aC
	G = bJ
	aD = p
S:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aE == aF {
		goto T
	}
	I = aE - aF
q:
	if I != 0 {
		goto h
	}
	goto D
T:
	H = 1
	aG = aD - H
	if aG != 0 {
		F = F + H
		G = G + H
		aD = aG
		goto S
	}
	I = E
	goto q
E:
	bK = Fn25518(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	J = bK
	goto F
o:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = K
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j = Fn26783(m, K, l2, bQ, K, b+388)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < L {
		goto U
	}
	if L != 0 {
		goto d
	}
	bS = Fn26792(m, j, l3, b+504, b+388)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if bU != 0 {
		goto d
	}
	bV = Fn26794(m, b+504, 8472682, b+168, b+388)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < bX {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bY == 0 {
		goto d
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = aL
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(aL)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25404(m, b+840, bV, b0, b+388)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Fn25395(m, b+784, b+672, b+388)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if b3 != 0 {
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+892))
	b6 = Fn25397(m, b+332, b4, b5, b+388)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	if j != 0 {
		goto V
	}
W:
	s = *(*int32)(unsafe.Add(a, uint32(b)+780))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if s == ch {
		goto X
	}
Y:
	Fn25395(m, b+672, b+728, b+388)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
Z:
	Fn26767(m, j)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if cm != 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if cn == 0 {
		goto i
	}
	T = b + 232
	aR = 8454269
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	co = Fn27955(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = co
	bw = *(*int64)(unsafe.Add(a, uint32(T)))
	bx = int64(uint64(bw) >> 32)
	U = base.I32_wrap_i64(bx)
	cp = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if U == cp {
		goto aa
	}
ab:
	cr = *(*int32)(unsafe.Add(a, uint32(l7)))
	if cr <= 0 {
		goto o
	}
i:
	Fn25395(m, b+672, b+276, b+388)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn25395(m, b+728, b+276, b+388)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
ac:
	aW = 0
	cu = *(*int32)(unsafe.Add(a, uint32(b)+672))
	k = Fn26783(m, aW, l2, cu, aW, b+388)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < aa {
		goto ad
	}
	if aa != 0 {
		goto b
	}
	cw = Fn26792(m, k, l3, b+504, b+388)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if cy != 0 {
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	cA = Fn26792(m, b+504, cz, b+392, b+388)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if cC != 0 {
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if cD == 0 {
		goto ae
	}
	Fn25395(m, b+616, b+672, b+388)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
af:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+836))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if cL <= cM {
		goto b
	}
	cN = Fn26794(m, b+504, 8472682, b+168, b+388)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < cP {
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cQ == 0 {
		goto b
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = aZ
	cR = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(aZ)
	cS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25404(m, b+840, cN, cS, b+388)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	Fn25395(m, b+784, b+616, b+388)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
b:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = a0
	if k == a0 {
		goto e
	}
	cV = Fn27948(m, l3, 8526080)
	a = m.M
	if cV != 0 {
		goto e
	}
	cW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	d = *(*int32)(unsafe.Add(a, uint32(cW)))
	if d == 0 {
		goto e
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cX == 0 {
		goto e
	}
	cY = Fn27948(m, d, 8454269)
	a = m.M
	if cY == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	cZ = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	fq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fq
	Fn26429(m, b+168, b+8, b+388)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c2
	fr = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = fr
	Fn26429(m, b+104, b, b+388)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < c4 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if t == c5 {
		goto ag
	}
ah:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = ah
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(ah)
	u = b + 88
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	if d == ah {
		goto ai
	}
	c9 = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c9
aj:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dc = Fn25397(m, b+728, da, db, b+388)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if de != 0 {
		goto ak
	}
al:
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dh != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
ao:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn26809(m, dr, k, b+504, b+672)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	Fn26767(m, k)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if a5 != 0 {
		g = a5
		goto f
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if du != 0 {
		goto ap
	}
aq:
	v = *(*int32)(unsafe.Add(a, uint32(b)+384))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if v != dw {
		goto ar
	}
	ai = 0
	if v == ai {
		g = ai
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+840))
	aj = 0
	if v == aj {
		an = aj
		goto r
	}
	ak = a6
	al = dy
	a7 = v
as:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if a8 == a9 {
		goto at
	}
	an = a8 - a9
r:
	if an == 0 {
		g = ai
		goto f
	}
	bb = a6
au:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bc
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(bc)
	dz = *(*int32)(unsafe.Add(a, uint32(b)+840))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+892))
	dB = Fn25397(m, b+332, dz, dA, b+388)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	Fn25395(m, b+672, b+276, b+388)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	Fn25395(m, b+728, b+276, b+388)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
av:
	bd = 0
	dF = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ao = Fn26783(m, bd, l2, dF, bd, b+388)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < ap {
		goto aw
	}
	if ap != 0 {
		goto c
	}
	dH = Fn26792(m, ao, l3, b+504, b+388)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if dJ != 0 {
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+332))
	dL = Fn26792(m, b+504, dK, b+392, b+388)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if dN != 0 {
		goto c
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+724))
	if dO == 0 {
		goto ax
	}
	Fn25395(m, b+616, b+672, b+388)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
ay:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+836))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if dW <= dX {
		goto c
	}
	dY = Fn26794(m, b+504, 8472682, b+168, b+388)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if 0 < d0 {
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d1 == 0 {
		goto c
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = bg
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+840))
	*(*uint8)(unsafe.Add(a, uint32(d2))) = uint8(bg)
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25404(m, b+840, dY, d3, b+388)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	Fn25395(m, b+784, b+616, b+388)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	Fn25395(m, b+728, b+672, b+388)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn26809(m, d7, ao, b+504, b+672)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	Fn26767(m, ao)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+668))
	if ar != 0 {
		g = ar
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if ea == 0 {
		g = ar
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eb <= 0 {
		goto av
	}
j:
	Fn26767(m, b+504)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	Fn26767(m, b+392)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	br = 0
	eW = *(*int32)(unsafe.Add(a, uint32(l7)))
	if eW <= br {
		goto az
	}
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e0)
	f = br
s:
	if l7 == 0 {
		goto k
	}
	if f < 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < e1 {
		goto k
	}
	if f < l1 {
		goto aA
	}
	if l1 == f {
		goto aB
	}
	bu = 15
aC:
	bv = bu
aD:
	*(*int32)(unsafe.Add(a, uint32(l7))) = bv
k:
	az = f
	goto G
U:
	*(*int32)(unsafe.Add(a, uint32(l7))) = L
	goto d
V:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+780)) = N
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+728))
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(N)
	q = b + 244
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+388))
	if b9 <= N {
		goto aE
	}
	r = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r == 0 {
		goto aG
	}
	cc = Fn27955(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cc
aH:
	cd = *(*int32)(unsafe.Add(a, uint32(q)))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cf = Fn25397(m, b+728, cd, ce, b+388)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto W
aE:
	ca = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	r = cb
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	goto aH
t:
	Fn26809(m, aM, j, b+504, b+672)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	goto Z
X:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+728))
	if s == 0 {
		goto t
	}
	ci = *(*int32)(unsafe.Add(a, uint32(b)+672))
	O = 0
	if s == O {
		S = O
		goto u
	}
	P = aM
	Q = ci
	aN = s
aI:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aO == aP {
		goto aJ
	}
	S = aO - aP
u:
	if S == 0 {
		goto t
	}
	goto Y
aJ:
	R = 1
	aQ = aN - R
	if aQ != 0 {
		P = P + R
		Q = Q + R
		aN = aQ
		goto aI
	}
	S = O
	goto u
aa:
	if bx == 0 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+728))
	V = 0
	if U == V {
		Z = V
		goto v
	}
	W = cq
	X = base.I32_wrap_i64(bw)
	aS = U
aK:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aT == aU {
		goto aL
	}
	Z = aT - aU
v:
	if Z == 0 {
		goto i
	}
	goto ab
aL:
	Y = 1
	aV = aS - Y
	if aV != 0 {
		W = W + Y
		X = X + Y
		aS = aV
		goto aK
	}
	Z = V
	goto v
f:
	ec = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 0 < ec {
		goto j
	}
	if g == 0 {
		goto aM
	}
	if l6 == 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+836))
	if g < ed {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+892))
	if w != ee {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if w != 0 {
		goto aN
	}
aO:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bm
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bm)
g:
	Fn25395(m, b+728, b+616, b+388)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if eh != 0 {
		goto aP
	}
	if l6 != 0 {
		goto j
	}
	z = b + 48
	bp = 9136402
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	eB = Fn27955(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	eD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eE = Fn25397(m, b+728, eC, eD, b+388)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	n = b + 40
	*(*int32)(unsafe.Add(a, uint32(n))) = l4
	if l4 == 0 {
		goto aQ
	}
	eG = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = eG
aR:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = Fn25397(m, eE, eH, eI, b+388)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	A = b + 32
	bq = 9155399
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	eL = Fn27955(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	eN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eO = Fn25397(m, eJ, eM, eN, b+388)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+840))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+892))
	eS = Fn25397(m, eO, eQ, eR, b+388)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto j
ad:
	*(*int32)(unsafe.Add(a, uint32(l7))) = aa
	goto b
ae:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = aX
	cE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(cE))) = uint8(aX)
	ab = b + 224
	aY = 8454269
	*(*int32)(unsafe.Add(a, uint32(ab))) = aY
	cF = Fn27955(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(ab)))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cI = Fn25397(m, b+616, cG, cH, b+388)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto af
e:
	Fn25395(m, b+728, b+672, b+388)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto ao
l:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if dk != 0 {
		goto aS
	}
aT:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+176)))
	if dn != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = 0
	goto e
ag:
	if t == 0 {
		goto l
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = 0
	if t == ac {
		ag = ac
		goto w
	}
	ad = c6
	ae = c7
	a1 = t
aW:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a2 == a3 {
		goto aX
	}
	ag = a2 - a3
w:
	if ag == 0 {
		goto l
	}
	goto ah
aX:
	af = 1
	a4 = a1 - af
	if a4 != 0 {
		ad = ad + af
		ae = ae + af
		a1 = a4
		goto aW
	}
	ag = ac
	goto w
ai:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	goto aj
ak:
	df = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25407(m, df)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto al
am:
	di = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25407(m, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto an
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn25407(m, dl)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto aT
aU:
	do = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn25407(m, do)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aV
ap:
	dv = *(*int32)(unsafe.Add(a, uint32(l7)))
	if dv <= 0 {
		goto ac
	}
	goto aq
ar:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+332))
	bb = dx
	goto au
at:
	am = 1
	ba = a7 - am
	if ba != 0 {
		ak = ak + am
		al = al + am
		a7 = ba
		goto as
	}
	an = aj
	goto r
aw:
	*(*int32)(unsafe.Add(a, uint32(l7))) = ap
	goto c
ax:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = be
	dP = *(*int32)(unsafe.Add(a, uint32(b)+616))
	*(*uint8)(unsafe.Add(a, uint32(dP))) = uint8(be)
	aq = b + 80
	bf = 8454269
	*(*int32)(unsafe.Add(a, uint32(aq))) = bf
	dQ = Fn27955(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(aq)))
	dS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dT = Fn25397(m, b+616, dR, dS, b+388)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto ay
aM:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	goto g
aN:
	ef = *(*int32)(unsafe.Add(a, uint32(b)+840))
	as = 0
	if w == as {
		aw = as
		goto x
	}
	at = bh
	au = ef
	bi = w
aY:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if bj == bk {
		goto aZ
	}
	aw = bj - bk
x:
	if aw != 0 {
		goto g
	}
	goto aO
aZ:
	av = 1
	bl = bi - av
	if bl != 0 {
		at = at + av
		au = au + av
		bi = bl
		goto aY
	}
	aw = as
	goto x
aP:
	x = b + 72
	bn = 9136402
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	ei = Fn27955(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(x)))
	ek = *(*int32)(unsafe.Add(a, uint32(x)+4))
	el = Fn25397(m, b+728, ej, ek, b+388)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	l = b - -64
	*(*int32)(unsafe.Add(a, uint32(l))) = l4
	if l4 == 0 {
		goto a0
	}
	en = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = en
a1:
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	ep = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eq = Fn25397(m, el, eo, ep, b+388)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	y = b + 56
	bo = 9155399
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	es = Fn27955(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = es
	et = *(*int32)(unsafe.Add(a, uint32(y)))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ev = Fn25397(m, eq, et, eu, b+388)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+332))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+384))
	ez = Fn25397(m, ev, ex, ey, b+388)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto j
a0:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 0
	goto a1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	goto aR
az:
	B = *(*int32)(unsafe.Add(a, uint32(b)+780))
	if B < l1 {
		goto a2
	}
	h = l1
a3:
	if 0 < h {
		goto a4
	}
a5:
	if B != 0 {
		f = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 2
	f = 0
	goto s
a2:
	h = B
	goto a3
a4:
	ax = b + 728
	ay = b + 388
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 0 < eX {
		goto y
	}
	if 0 <= h {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 1
y:
	goto a5
z:
	e = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bs == l0 {
		C = e
		goto m
	}
	if e <= 0 {
		C = e
		goto m
	}
	if h < e {
		C = e
		goto m
	}
	if e != 0 {
		goto a8
	}
a9:
	eY = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	C = eY
m:
	eZ = Fn26907(m, l0, h, C, ay)
	a = m.M
	goto y
a6:
	if l0 != 0 {
		goto z
	}
	if h == 0 {
		goto z
	}
	goto a7
a8:
	base.MemoryCopy(m, l0, bs, e)
	goto a9
aA:
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+f))) = uint8(bt)
	e2 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if e2 == -124 {
		bv = bt
		goto aD
	}
	goto k
aB:
	bu = -124
	goto aC
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25407(m, e4)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto I
J:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn25407(m, e7)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto K
L:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+672))
	Fn25407(m, fd)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto M
N:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn25407(m, fg)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto O
P:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+784))
	Fn25407(m, fj)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto Q
R:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+840))
	Fn25407(m, fm)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto p
	goto p
}
func Fn27356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, aV, Y, Z, aa, ab, ac, ad, ae, c, b, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, aL, aM, aN, aO, aP, aQ, aR, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var R, bj, bk, bl, bm, bn, bo, bp, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR, bS, S, d, e, f, ar, aS, bq, bT, C, D, g, h, i int64
	var aT, af, q, bU, bV, br, E, r, bW, bX, bs, F, s, bY, bZ, bt int64
	var G, t, b0, b1, bu, u, H, b2, b3, bv, v, I, b4, b5, bw, w int64
	var J, b6, b7, bx, x, K, b8, b9, by, y, L, ca, cb, bz, z, N int64
	var cc, cd, bA, A, O, ce, cf, bB, B, P, cg, ch, bC, Q, T, ci int64
	var cj, bD, V, X, ck, cl, bE, ag, ah, cm, cn, bF, bG, co, bH, as int64
	var j, k, l, at, n, o, p, U, au, W, av, ai, aw, ax, aj, ay int64
	var az, ak, aA, aB, al, aC, aD, am, aE, aF, an, ao, aG, aU, ap, cp int64
	var aH, cq, aI, cr, aJ, cs, aK, ct, cu, cv, cw, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, cH, cI int64
	aq = 0
	for {
		R = *(*int64)(unsafe.Add(a, uint32(l1+aq)))
		bj = 56
		bk = 65280
		bl = 40
		bm = 16711680
		bn = 24
		bo = 4278190080
		bp = 8
		*(*int64)(unsafe.Add(a, uint32(l2+aq))) = R<<(uint(bj)%64) | R&bk<<(uint(bl)%64) | (R&bm<<(uint(bn)%64) | R&bo<<(uint(bp)%64)) | (int64(uint64(R)>>(uint(bp)%64))&bo | int64(uint64(R)>>(uint(bn)%64))&bm | (int64(uint64(R)>>(uint(bl)%64))&bk | int64(uint64(R)>>(uint(bj)%64))))
		aV = aq + 8
		if aV != 128 {
			aq = aV
			continue
		}
		break
		break
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l3)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l3)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l3)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = bP
	Y = l3 + 40
	Z = l3 + 48
	aa = l3 + 32
	ab = l3 + 56
	ac = l3 + 24
	ad = l3 + 8
	ae = l3 + 16
	c = -512
	for {
		bQ = *(*int64)(unsafe.Add(a, uint32(ab)))
		bR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
		b = l2 + c
		aW = b + 512
		bS = *(*int64)(unsafe.Add(a, uint32(aW)))
		S = *(*int64)(unsafe.Add(a, uint32(aa)))
		d = 50
		e = 46
		f = 23
		ar = *(*int64)(unsafe.Add(a, uint32(Y)))
		aS = *(*int64)(unsafe.Add(a, uint32(Z)))
		bq = bQ + (bR + (bS + (base.I64_rotl(S, d) ^ base.I64_rotl(S, e) ^ base.I64_rotl(S, f))) + (S&(ar^aS) ^ aS))
		bT = *(*int64)(unsafe.Add(a, uint32(ac)))
		C = bq + bT
		*(*int64)(unsafe.Add(a, uint32(ac))) = C
		D = *(*int64)(unsafe.Add(a, uint32(l3)))
		g = 36
		h = 30
		i = 25
		aT = *(*int64)(unsafe.Add(a, uint32(ae)))
		af = *(*int64)(unsafe.Add(a, uint32(ad)))
		q = base.I64_rotl(D, g) ^ base.I64_rotl(D, h) ^ base.I64_rotl(D, i) + bq + ((aT|af)&D | aT&af)
		*(*int64)(unsafe.Add(a, uint32(ab))) = q
		bU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
		aX = b + 520
		bV = *(*int64)(unsafe.Add(a, uint32(aX)))
		br = bU + (bV + (aS + (ar ^ C&(ar^S)) + (base.I64_rotl(C, d) ^ base.I64_rotl(C, e) ^ base.I64_rotl(C, f))))
		E = aT + br
		*(*int64)(unsafe.Add(a, uint32(ae))) = E
		r = q&(D|af) | D&af + br + (base.I64_rotl(q, g) ^ base.I64_rotl(q, h) ^ base.I64_rotl(q, i))
		*(*int64)(unsafe.Add(a, uint32(Z))) = r
		bW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
		aY = b + 528
		bX = *(*int64)(unsafe.Add(a, uint32(aY)))
		bs = bW + (ar + bX) + (S ^ E&(C^S)) + (base.I64_rotl(E, d) ^ base.I64_rotl(E, e) ^ base.I64_rotl(E, f))
		F = af + bs
		*(*int64)(unsafe.Add(a, uint32(ad))) = F
		s = r&(D|q) | D&q + (base.I64_rotl(r, g) ^ base.I64_rotl(r, h) ^ base.I64_rotl(r, i)) + bs
		*(*int64)(unsafe.Add(a, uint32(Y))) = s
		bY = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
		aZ = b + 536
		bZ = *(*int64)(unsafe.Add(a, uint32(aZ)))
		bt = bY + (S + bZ) + (F&(C^E) ^ C) + (base.I64_rotl(F, d) ^ base.I64_rotl(F, e) ^ base.I64_rotl(F, f))
		G = D + bt
		*(*int64)(unsafe.Add(a, uint32(l3))) = G
		t = s&(q|r) | q&r + (base.I64_rotl(s, g) ^ base.I64_rotl(s, h) ^ base.I64_rotl(s, i)) + bt
		*(*int64)(unsafe.Add(a, uint32(aa))) = t
		b0 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
		a0 = b + 544
		b1 = *(*int64)(unsafe.Add(a, uint32(a0)))
		bu = b0 + (b1 + C) + (G&(E^F) ^ E) + (base.I64_rotl(G, d) ^ base.I64_rotl(G, e) ^ base.I64_rotl(G, f))
		u = bu + (t&(s|r) | s&r + (base.I64_rotl(t, g) ^ base.I64_rotl(t, h) ^ base.I64_rotl(t, i)))
		*(*int64)(unsafe.Add(a, uint32(ac))) = u
		H = q + bu
		*(*int64)(unsafe.Add(a, uint32(ab))) = H
		b2 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
		a1 = b + 552
		b3 = *(*int64)(unsafe.Add(a, uint32(a1)))
		bv = b2 + (b3 + E) + (H&(F^G) ^ F) + (base.I64_rotl(H, d) ^ base.I64_rotl(H, e) ^ base.I64_rotl(H, f))
		v = bv + (u&(t|s) | t&s + (base.I64_rotl(u, g) ^ base.I64_rotl(u, h) ^ base.I64_rotl(u, i)))
		*(*int64)(unsafe.Add(a, uint32(ae))) = v
		I = bv + r
		*(*int64)(unsafe.Add(a, uint32(Z))) = I
		b4 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
		a2 = b + 560
		b5 = *(*int64)(unsafe.Add(a, uint32(a2)))
		bw = b4 + (b5 + F) + (I&(G^H) ^ G) + (base.I64_rotl(I, d) ^ base.I64_rotl(I, e) ^ base.I64_rotl(I, f))
		w = bw + (v&(t|u) | t&u + (base.I64_rotl(v, g) ^ base.I64_rotl(v, h) ^ base.I64_rotl(v, i)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = w
		J = s + bw
		*(*int64)(unsafe.Add(a, uint32(Y))) = J
		b6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
		a3 = b + 568
		b7 = *(*int64)(unsafe.Add(a, uint32(a3)))
		bx = b6 + (b7 + G) + (J&(I^H) ^ H) + (base.I64_rotl(J, d) ^ base.I64_rotl(J, e) ^ base.I64_rotl(J, f))
		x = bx + (w&(v|u) | v&u + (base.I64_rotl(w, g) ^ base.I64_rotl(w, h) ^ base.I64_rotl(w, i)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = x
		K = t + bx
		*(*int64)(unsafe.Add(a, uint32(aa))) = K
		b8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
		a4 = b + 576
		b9 = *(*int64)(unsafe.Add(a, uint32(a4)))
		by = b8 + (b9 + H) + (K&(I^J) ^ I) + (base.I64_rotl(K, d) ^ base.I64_rotl(K, e) ^ base.I64_rotl(K, f))
		y = by + (x&(v|w) | v&w + (base.I64_rotl(x, g) ^ base.I64_rotl(x, h) ^ base.I64_rotl(x, i)))
		*(*int64)(unsafe.Add(a, uint32(ab))) = y
		L = u + by
		*(*int64)(unsafe.Add(a, uint32(ac))) = L
		ca = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
		aL = b + 584
		cb = *(*int64)(unsafe.Add(a, uint32(aL)))
		bz = ca + (cb + I) + (L&(J^K) ^ J) + (base.I64_rotl(L, d) ^ base.I64_rotl(L, e) ^ base.I64_rotl(L, f))
		z = bz + (y&(x|w) | x&w + (base.I64_rotl(y, g) ^ base.I64_rotl(y, h) ^ base.I64_rotl(y, i)))
		*(*int64)(unsafe.Add(a, uint32(Z))) = z
		N = v + bz
		*(*int64)(unsafe.Add(a, uint32(ae))) = N
		cc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
		aM = b + 592
		cd = *(*int64)(unsafe.Add(a, uint32(aM)))
		bA = cc + (J + cd) + (N&(K^L) ^ K) + (base.I64_rotl(N, d) ^ base.I64_rotl(N, e) ^ base.I64_rotl(N, f))
		A = bA + (z&(y|x) | y&x + (base.I64_rotl(z, g) ^ base.I64_rotl(z, h) ^ base.I64_rotl(z, i)))
		*(*int64)(unsafe.Add(a, uint32(Y))) = A
		O = bA + w
		*(*int64)(unsafe.Add(a, uint32(ad))) = O
		ce = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
		aN = b + 600
		cf = *(*int64)(unsafe.Add(a, uint32(aN)))
		bB = ce + cf + K + (O&(N^L) ^ L) + (base.I64_rotl(O, d) ^ base.I64_rotl(O, e) ^ base.I64_rotl(O, f))
		B = bB + (A&(y|z) | y&z + (base.I64_rotl(A, g) ^ base.I64_rotl(A, h) ^ base.I64_rotl(A, i)))
		*(*int64)(unsafe.Add(a, uint32(aa))) = B
		P = x + bB
		*(*int64)(unsafe.Add(a, uint32(l3))) = P
		cg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
		aO = b + 608
		ch = *(*int64)(unsafe.Add(a, uint32(aO)))
		bC = cg + ch + L + (P&(N^O) ^ N) + (base.I64_rotl(P, d) ^ base.I64_rotl(P, e) ^ base.I64_rotl(P, f))
		Q = bC + (B&(A|z) | A&z + (base.I64_rotl(B, g) ^ base.I64_rotl(B, h) ^ base.I64_rotl(B, i)))
		*(*int64)(unsafe.Add(a, uint32(ac))) = Q
		T = y + bC
		*(*int64)(unsafe.Add(a, uint32(ab))) = T
		ci = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
		aP = b + 616
		cj = *(*int64)(unsafe.Add(a, uint32(aP)))
		bD = ci + cj + N + (T&(P^O) ^ O) + (base.I64_rotl(T, d) ^ base.I64_rotl(T, e) ^ base.I64_rotl(T, f))
		V = bD + (Q&(A|B) | A&B + (base.I64_rotl(Q, g) ^ base.I64_rotl(Q, h) ^ base.I64_rotl(Q, i)))
		*(*int64)(unsafe.Add(a, uint32(ae))) = V
		X = z + bD
		*(*int64)(unsafe.Add(a, uint32(Z))) = X
		ck = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
		aQ = b + 624
		cl = *(*int64)(unsafe.Add(a, uint32(aQ)))
		bE = ck + cl + O + (X&(T^P) ^ P) + (base.I64_rotl(X, d) ^ base.I64_rotl(X, e) ^ base.I64_rotl(X, f))
		ag = bE + (V&(B|Q) | B&Q + (base.I64_rotl(V, g) ^ base.I64_rotl(V, h) ^ base.I64_rotl(V, i)))
		*(*int64)(unsafe.Add(a, uint32(ad))) = ag
		ah = A + bE
		*(*int64)(unsafe.Add(a, uint32(Y))) = ah
		cm = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
		aR = b + 632
		cn = *(*int64)(unsafe.Add(a, uint32(aR)))
		bF = cm + cn + P + (ah&(T^X) ^ T) + (base.I64_rotl(ah, d) ^ base.I64_rotl(ah, e) ^ base.I64_rotl(ah, f))
		bG = bF + (ag&(V|Q) | V&Q + (base.I64_rotl(ag, g) ^ base.I64_rotl(ag, h) ^ base.I64_rotl(ag, i)))
		*(*int64)(unsafe.Add(a, uint32(l3))) = bG
		*(*int64)(unsafe.Add(a, uint32(aa))) = bF + B
		if c != 0 {
			co = *(*int64)(unsafe.Add(a, uint32(aW)))
			bH = *(*int64)(unsafe.Add(a, uint32(aL)))
			as = *(*int64)(unsafe.Add(a, uint32(aQ)))
			j = 45
			k = 3
			l = 6
			at = *(*int64)(unsafe.Add(a, uint32(aX)))
			n = 63
			o = 56
			p = 7
			U = co + (bH + (base.I64_rotl(as, j) ^ base.I64_rotl(as, k) ^ int64(uint64(as)>>(uint(l)%64)))) + (base.I64_rotl(at, n) ^ base.I64_rotl(at, o) ^ int64(uint64(at)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+640))) = U
			au = *(*int64)(unsafe.Add(a, uint32(aM)))
			W = *(*int64)(unsafe.Add(a, uint32(aR)))
			av = *(*int64)(unsafe.Add(a, uint32(aY)))
			ai = at + au + (base.I64_rotl(W, j) ^ base.I64_rotl(W, k) ^ int64(uint64(W)>>(uint(l)%64))) + (base.I64_rotl(av, n) ^ base.I64_rotl(av, o) ^ int64(uint64(av)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+648))) = ai
			aw = *(*int64)(unsafe.Add(a, uint32(aN)))
			ax = *(*int64)(unsafe.Add(a, uint32(aZ)))
			aj = av + (aw + (base.I64_rotl(U, j) ^ base.I64_rotl(U, k) ^ int64(uint64(U)>>(uint(l)%64)))) + (base.I64_rotl(ax, n) ^ base.I64_rotl(ax, o) ^ int64(uint64(ax)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+656))) = aj
			ay = *(*int64)(unsafe.Add(a, uint32(aO)))
			az = *(*int64)(unsafe.Add(a, uint32(a0)))
			ak = ax + (ay + (base.I64_rotl(ai, j) ^ base.I64_rotl(ai, k) ^ int64(uint64(ai)>>(uint(l)%64)))) + (base.I64_rotl(az, n) ^ base.I64_rotl(az, o) ^ int64(uint64(az)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+664))) = ak
			aA = *(*int64)(unsafe.Add(a, uint32(aP)))
			aB = *(*int64)(unsafe.Add(a, uint32(a1)))
			al = az + (aA + (base.I64_rotl(aj, j) ^ base.I64_rotl(aj, k) ^ int64(uint64(aj)>>(uint(l)%64)))) + (base.I64_rotl(aB, n) ^ base.I64_rotl(aB, o) ^ int64(uint64(aB)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+672))) = al
			aC = *(*int64)(unsafe.Add(a, uint32(aQ)))
			aD = *(*int64)(unsafe.Add(a, uint32(a2)))
			am = aB + (aC + (base.I64_rotl(ak, j) ^ base.I64_rotl(ak, k) ^ int64(uint64(ak)>>(uint(l)%64)))) + (base.I64_rotl(aD, n) ^ base.I64_rotl(aD, o) ^ int64(uint64(aD)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+680))) = am
			aE = *(*int64)(unsafe.Add(a, uint32(a3)))
			aF = *(*int64)(unsafe.Add(a, uint32(a4)))
			an = aE + U + (base.I64_rotl(am, j) ^ base.I64_rotl(am, k) ^ int64(uint64(am)>>(uint(l)%64))) + (base.I64_rotl(aF, n) ^ base.I64_rotl(aF, o) ^ int64(uint64(aF)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+696))) = an
			ao = aD + (W + (base.I64_rotl(al, j) ^ base.I64_rotl(al, k) ^ int64(uint64(al)>>(uint(l)%64)))) + (base.I64_rotl(aE, n) ^ base.I64_rotl(aE, o) ^ int64(uint64(aE)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+688))) = ao
			aG = bH + (base.I64_rotl(au, n) ^ base.I64_rotl(au, o) ^ int64(uint64(au)>>(uint(p)%64))) + aj + (base.I64_rotl(an, j) ^ base.I64_rotl(an, k) ^ int64(uint64(an)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+712))) = aG
			aU = *(*int64)(unsafe.Add(a, uint32(aL)))
			ap = ai + aF + (base.I64_rotl(ao, j) ^ base.I64_rotl(ao, k) ^ int64(uint64(ao)>>(uint(l)%64))) + (base.I64_rotl(aU, n) ^ base.I64_rotl(aU, o) ^ int64(uint64(aU)>>(uint(p)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+704))) = ap
			cp = *(*int64)(unsafe.Add(a, uint32(aN)))
			aH = cp + (al + (base.I64_rotl(ay, n) ^ base.I64_rotl(ay, o) ^ int64(uint64(ay)>>(uint(p)%64)))) + (base.I64_rotl(aG, j) ^ base.I64_rotl(aG, k) ^ int64(uint64(aG)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+728))) = aH
			cq = *(*int64)(unsafe.Add(a, uint32(aM)))
			aI = cq + (ak + (base.I64_rotl(aw, n) ^ base.I64_rotl(aw, o) ^ int64(uint64(aw)>>(uint(p)%64)))) + (base.I64_rotl(ap, j) ^ base.I64_rotl(ap, k) ^ int64(uint64(ap)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+720))) = aI
			cr = *(*int64)(unsafe.Add(a, uint32(aO)))
			aJ = cr + (am + (base.I64_rotl(aA, n) ^ base.I64_rotl(aA, o) ^ int64(uint64(aA)>>(uint(p)%64)))) + (base.I64_rotl(aI, j) ^ base.I64_rotl(aI, k) ^ int64(uint64(aI)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+736))) = aJ
			cs = *(*int64)(unsafe.Add(a, uint32(aP)))
			aK = cs + (ao + (base.I64_rotl(aC, n) ^ base.I64_rotl(aC, o) ^ int64(uint64(aC)>>(uint(p)%64)))) + (base.I64_rotl(aH, j) ^ base.I64_rotl(aH, k) ^ int64(uint64(aH)>>(uint(l)%64)))
			*(*int64)(unsafe.Add(a, uint32(b+744))) = aK
			*(*int64)(unsafe.Add(a, uint32(b+752))) = as + (base.I64_rotl(W, n) ^ base.I64_rotl(W, o) ^ int64(uint64(W)>>(uint(p)%64))) + an + (base.I64_rotl(aJ, j) ^ base.I64_rotl(aJ, k) ^ int64(uint64(aJ)>>(uint(l)%64)))
			ct = *(*int64)(unsafe.Add(a, uint32(aR)))
			*(*int64)(unsafe.Add(a, uint32(b+760))) = ct + (ap + (base.I64_rotl(U, n) ^ base.I64_rotl(U, o) ^ int64(uint64(U)>>(uint(p)%64)))) + (base.I64_rotl(aK, j) ^ base.I64_rotl(aK, k) ^ int64(uint64(aK)>>(uint(l)%64)))
			c = c + 128
			continue
		}
		break
		break
	}
	cu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu + bG
	a5 = 8
	a6 = l0 + a5
	cv = *(*int64)(unsafe.Add(a, uint32(a6)))
	cw = *(*int64)(unsafe.Add(a, uint32(l3+a5)))
	*(*int64)(unsafe.Add(a, uint32(a6))) = cv + cw
	a7 = 16
	a8 = l0 + a7
	cx = *(*int64)(unsafe.Add(a, uint32(a8)))
	cy = *(*int64)(unsafe.Add(a, uint32(l3+a7)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = cx + cy
	a9 = 24
	ba = l0 + a9
	cz = *(*int64)(unsafe.Add(a, uint32(ba)))
	cA = *(*int64)(unsafe.Add(a, uint32(l3+a9)))
	*(*int64)(unsafe.Add(a, uint32(ba))) = cz + cA
	bb = 32
	bc = l0 + bb
	cB = *(*int64)(unsafe.Add(a, uint32(bc)))
	cC = *(*int64)(unsafe.Add(a, uint32(l3+bb)))
	*(*int64)(unsafe.Add(a, uint32(bc))) = cB + cC
	bd = 40
	be = l0 + bd
	cD = *(*int64)(unsafe.Add(a, uint32(be)))
	cE = *(*int64)(unsafe.Add(a, uint32(l3+bd)))
	*(*int64)(unsafe.Add(a, uint32(be))) = cD + cE
	bf = 48
	bg = l0 + bf
	cF = *(*int64)(unsafe.Add(a, uint32(bg)))
	cG = *(*int64)(unsafe.Add(a, uint32(l3+bf)))
	*(*int64)(unsafe.Add(a, uint32(bg))) = cF + cG
	bh = 56
	bi = l0 + bh
	cH = *(*int64)(unsafe.Add(a, uint32(bi)))
	cI = *(*int64)(unsafe.Add(a, uint32(l3+bh)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = cH + cI
	return
}
