//go:build !arm64 && !amd64

package p98

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p97"
	"math"
	"unsafe"
)

func Fn240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var am, c, d, E, i, aY, F, aZ, a0, an, a1, a2, G, a3, a4, ao int32
	var a5, a6, H, ap, aq, ar, a7, as, I, J, at, au, av, a8, o, aw int32
	var K, ax, ay, az, a9, y, aA, L, aB, aC, ba, j, p, q, bb, bc int32
	var z, A, aD, aE, bd, be, N, bf, bg, O, bh, bi, aF, bj, f, bk int32
	var bl, P, bm, bn, bo, b, k, aG, r, bp, bq, br, bs, Q, R, S int32
	var T, bt, U, s, aH, bu, bv, bw, bx, by, bz, bA, bB, bC, aI, g int32
	var bD, bE, bF, bG, aJ, aK, aL, aM, bH, bI, V, W, X, Y, bJ int32
	var e, Z, bK, aN, aO, aa, bL, aP, t, ab, bM, aQ, B, ac, bN, aR float64
	var u, v, l, bO, ad, bP, ae, bQ, bR, af, ag, ah, bS, bT, C, D float64
	var ai, aj, aS, bU, w, aT, n float64
	var ak, h, aU, bV, aV, aW, al, bW, aX, bX, x, bY, bZ int64
	_ = bt
	am = 0
	e = float64(0)
	ak = 0
	c = m.G0
	d = c + -64
	m.G0 = d
	E = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-7) <= 4294967289 {
		goto l
	}
	F = l0 + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aZ == 4 {
		goto m
	}
	an = 1
	a1 = Fn9553(m, F, c+-44, an)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		aD = F
		aE = an
		goto h
	}
n:
	if i == 1 {
		goto i
	}
	G = l0 - -64
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if a3 == 4 {
		goto o
	}
	ao = 2
	a5 = Fn9553(m, G, c+-48, ao)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		aD = G
		aE = ao
		goto h
	}
p:
	if uint32(i) < 3 {
		goto i
	}
	H = l0 + 80
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ap != 5 {
		goto q
	}
	bK = *(*float64)(unsafe.Add(a, uint32(H)))
	aN = bK
r:
	aO = aN
	as = 0
s:
	if i == 3 {
		goto t
	}
	J = l0 + 96
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at != 5 {
		goto u
	}
	bL = *(*float64)(unsafe.Add(a, uint32(J)))
	aP = bL
v:
	t = aP
	o = 0
w:
	if uint32(i) < 5 {
		goto x
	}
	K = l0 + 112
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax != 5 {
		goto y
	}
	bM = *(*float64)(unsafe.Add(a, uint32(K)))
	aQ = bM
z:
	B = aQ
	y = 0
A:
	aA = 1
	if i != 6 {
		j = aA
		u = t
		v = B
		l = e
		p = y
		q = o
		goto d
	}
	L = l0 + 128
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if aB != 5 {
		goto B
	}
	bN = *(*float64)(unsafe.Add(a, uint32(L)))
	aR = bN
C:
	j = 0
	u = t
	v = B
	l = aR
	p = y
	q = o
d:
	if as != 0 {
		goto D
	}
	ad = aO
E:
	if q != 0 {
		goto F
	}
	ae = u
G:
	if p == 0 {
		C = ad
		O = j
		D = ae
		ai = v
		aj = l
		goto j
	}
	af = ad
	N = j
	ag = ae
	ah = l
H:
	if l2 != 0 {
		goto I
	}
	bT = Fn11419(m, 8735488, 19)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	C = af
	O = N
	D = ag
	ai = bT
	aj = ah
j:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if 3 <= uint32(bh) {
		goto J
	}
	if uint64(base.I64_reinterpret_f64(C)<<1) <= 18437736874454810623 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d - -64
	return
g:
	Fn9530(m, X, Y, 0, V, W)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto b
l:
	Fn9529(m, 1, 6)
	a = m.M
	aY = m.ExcPending
	if aY == 0 {
		V = 0
		W = am
		X = E
		Y = am
		goto g
	}
a:
	return
i:
	bQ = Fn11419(m, 8851535, 21)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bR = Fn11419(m, 8851585, 22)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = bQ
	N = E
	ag = bR
	ah = e
	goto H
h:
	V = 0
	W = aD
	X = 9
	Y = aE
	goto g
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a0
	goto n
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a4
	goto p
e:
	V = 21
	W = z
	X = 9
	Y = A
	goto g
q:
	aq = 1
	if ap == aq {
		aO = e
		as = aq
		goto s
	}
	ar = 3
	Z = Fn9556(m, H, ar)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if base.F64_eq(Z, Z) != 0 {
		aN = Z
		goto r
	}
	z = H
	A = ar
	goto e
t:
	I = 1
	j = I
	u = e
	v = e
	l = e
	p = I
	q = I
	goto d
u:
	au = 1
	if at == au {
		t = e
		o = au
		goto w
	}
	av = 4
	aa = Fn9556(m, J, av)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if base.F64_ne(aa, aa) != 0 {
		z = J
		A = av
		goto e
	}
	aP = aa
	goto v
x:
	aw = 1
	j = aw
	u = t
	v = e
	l = e
	p = aw
	q = o
	goto d
y:
	ay = 1
	if ax == ay {
		B = e
		y = ay
		goto A
	}
	az = 5
	ab = Fn9556(m, K, az)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if base.F64_ne(ab, ab) != 0 {
		z = K
		A = az
		goto e
	}
	aQ = ab
	goto z
B:
	if aB == 1 {
		j = aA
		u = t
		v = B
		l = e
		p = y
		q = o
		goto d
	}
	aC = 6
	ac = Fn9556(m, L, aC)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if base.F64_ne(ac, ac) != 0 {
		z = L
		A = aC
		goto e
	}
	aR = ac
	goto C
D:
	bO = Fn11419(m, 8851535, 21)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ad = bO
	goto E
F:
	bP = Fn11419(m, 8851585, 22)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ae = bP
	goto G
I:
	bS = Fn11419(m, 8735469, 18)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	C = af
	O = N
	D = ag
	ai = bS
	aj = ah
	goto j
J:
	Fn9538(m, 2, 9114028, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
M:
	aF = Fn122(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
	f = Fn324(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aF
	if O != 0 {
		goto N
	}
	aS = aj
O:
	bY = int64(*(*int32)(unsafe.Add(a, uint32(d)+20)))
	Fn347(m, f, bY)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = Fn279(m, f, D, C, base.F64_sub(float64(90), ai), 1, c+-8, c+-16, c+-24, c+-32, c+-40)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Fn325(m, f)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bE != 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aJ == 0 {
		goto Q
	}
	if l2&1 != 0 {
		goto R
	}
	aL = c + -8
S:
	bU = *(*float64)(unsafe.Add(a, uint32(aL)))
	w = base.F64_add(aS, bU)
	if base.F64_gt(w, float64(24))|base.F64_lt(w, float64(0)) != 0 {
		goto T
	}
	n = w
U:
	if base.F64_le(n, float64(24))&base.F64_ge(n, float64(0)) == 0 {
		goto V
	}
	switch aJ - 1 {
	case 0:
		goto W
	case 1:
		goto X
	default:
		goto b
	}
K:
	if uint64(base.I64_reinterpret_f64(D)<<1) <= 18437736874454810623 {
		goto M
	}
	goto L
N:
	bl = m.G0
	P = bl - 16
	m.G0 = P
	bm = *(*int32)(unsafe.Add(a, uint32(f)+216))
	switch bm - 1 {
	case 0, 1:
		goto Y
	case 2:
		goto Z
	default:
		x = ak
	}
f:
	m.G0 = P + 16
	aS = base.F64_div(base.F64_convert_i64_s(x), float64(3600))
	goto O
Z:
	b = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if b == 0 {
		x = ak
		goto f
	}
	h = *(*int64)(unsafe.Add(a, uint32(f)+176))
	k = P + 8
	aG = 0
	aU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if aU != 0 {
		goto aa
	}
ab:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bp != 0 {
		goto ac
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+64))
	if bV != 1 {
		aI = 0
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = int64(-9223372036854775807 - 1)
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = br
c:
	if g == 0 {
		x = ak
		goto f
	}
	bX = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	x = bX
	goto f
Y:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+56))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+68))
	x = base.I64_extend_i32_s(bn + bo*3600)
	goto f
k:
	g = aI
	goto c
ad:
	aV = *(*int64)(unsafe.Add(a, uint32(r)))
	if h < aV {
		goto ae
	}
	Q = base.I32_wrap_i64(aU) - 1
	aW = *(*int64)(unsafe.Add(a, uint32(r+Q<<3)))
	if h < aW {
		goto af
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bx != 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	bz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bA+bB-1))))
	aI = bz + bC*20
	goto k
aa:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r != 0 {
		goto ad
	}
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(k))) = int64(-9223372036854775807 - 1)
	bq = Fn322(m, b, h, 0)
	a = m.M
	g = bq
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(k))) = int64(-9223372036854775807 - 1)
	bs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = bs
	goto c
af:
	if 2 <= uint32(Q) {
		goto ah
	}
	aH = aG
	aX = aV
ai:
	*(*int64)(unsafe.Add(a, uint32(k))) = aX
	bu = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aH))))
	g = bu + bw*20
	goto c
ah:
	R = aG
	S = Q
aj:
	T = int32(uint32(R+S) >> 1)
	al = *(*int64)(unsafe.Add(a, uint32(r+T<<3)))
	bt = base.B2i32(h < al)
	if h < al {
		goto ak
	}
	U = S
al:
	if h < al {
		goto am
	}
	s = T
an:
	if 1 < uint32(U-s) {
		R = s
		S = U
		goto aj
	}
	bW = *(*int64)(unsafe.Add(a, uint32(r+s<<3)))
	aH = s
	aX = bW
	goto ai
ak:
	U = T
	goto al
am:
	s = R
	goto an
ag:
	by = Fn322(m, b, h, k)
	a = m.M
	g = by
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if l2&1 != 0 {
		goto ao
	}
	aK = c + -24
ap:
	bZ = *(*int64)(unsafe.Add(a, uint32(aK)))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(bZ)
	goto b
ao:
	aK = c + -32
	goto ap
R:
	aL = c + -16
	goto S
T:
	aT = float64(24)
	n = base.F64_sub(w, base.F64_mul(base.F64_floor(base.F64_div(w, aT)), aT))
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = n
	goto b
W:
	aM = base.I32_trunc_sat_f64_s(n)
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_sub(n, base.F64_convert_i32_s(aM)), float64(60)))
	bH = Fn11854(m, 0, 8950837, d)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = bH
	goto b
}
func Fn1414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, cB, cC, d, cD, cE, bc, cF, bd, cG, N, O, P, Q, be, cH int32
	var bf, f, bg, cI, y, bh, cJ, z, R, S, bi, cK, bj, g, bk, cL int32
	var A, bl, cM, B, T, U, bm, cN, bn, h, C, D, bo, bp, bq, br int32
	var V, bs, bt, bu, bv, W, bw, X, Y, Z, bx, cO, by, bz, i, E int32
	var F, G, bA, bB, bC, bD, aa, bE, bF, bG, bH, ab, bI, bJ, ac, ad int32
	var bK, cP, bL, bM, j, ae, H, af, bN, bO, bP, bQ, I, bR, bS, bT int32
	var bU, bV, ag, ah, bW, bX, cQ, cR, cS, bY, ai, aj, ak, al, am, bZ int32
	var cT, b0, k, an, ao, ap, aq, b1, cU, b2, l, ar, as, at, au, b3 int32
	var cV, b4, n, av, aw, ax, ay, b5, cW, b6, o, az, aA, aB, aC, b7 int32
	var cX, b8, p, aD, aE, aF, aG, b9, cY, ca, q, cZ, c0, aH, aI, aJ int32
	var aK, cb, c1, cc, r, c2, c3, aL, aM, aN, aO, cd, c4, ce, s, aP int32
	var aQ, aR, aS, cf, c5, cg, t, aT, aU, aV, aW, ch, c6, ci, u, J int32
	var c7, K, c8, aX, aY, cj, c9, ck, v, da, db, dc, dd, aZ, a0, a1 int32
	var a2, cl, de, cm, w, a3, a4, a5, a6, cn, df, co, x, a7, cp, a8 int32
	var cq, cr, cs, ct, L, cu, cv, cw, cx, cy, cz, a9, ba, bb, dg, dh int32
	var di, cA, c, e, dj int32
	b = 0
	cB = m.G0
	m.G0 = cB - 32
	cC = m.G0
	if cC < b {
		goto w
	}
	d = m.G0
	cD = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(d) <= uint32(cD) {
		goto x
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bd != cG {
		c = b
		goto a
	}
	switch bd - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2, 3, 7:
		goto A
	case 4:
		goto B
	case 5, 11, 16:
		goto C
	case 6:
		goto D
	case 8, 10, 12:
		goto E
	default:
		c = b
	case 13:
		goto F
	case 17:
		goto G
	}
a:
	m.G0 = d
	e = c
b:
	dj = m.G0
	m.G0 = dj + 32
	return e
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	if cE != 0 {
		goto H
	}
	bc = 0
	Fn11878(m, bc, 9225073, bc)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto c
	}
	m.G0 = d
	e = 0
	goto b
H:
	m.G0 = d
	e = 0
	goto b
c:
	return 0
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cp = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if a8 != 0 {
		goto I
	}
	L = cp
J:
	if a7 != 0 {
		goto K
	}
	cy = b
L:
	if L != cy {
		goto M
	}
	if L == 0 {
		goto N
	}
	cz = L
	a9 = a7
	ba = a8
O:
	bb = Fn1414(m, ba, a9, l2)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto c
	}
	if bb == 0 {
		c = bb
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	di = *(*int32)(unsafe.Add(a, uint32(ba)+24))
	cA = cz - 1
	if cA != 0 {
		cz = cA
		a9 = dh
		ba = di
		goto O
	}
	c = bb
	goto a
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aZ == a0 {
		goto P
	}
	if aZ == 0 {
		goto Q
	}
	if a0 == 0 {
		goto R
	}
	a1 = aZ
	a2 = a0
S:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if cl != de {
		goto T
	}
	cm = 1
	if cl != 0 {
		a1 = a1 + cm
		a2 = a2 + cm
		goto S
	}
	w = 1
d:
	if w == 0 {
		c = b
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a3 == a4 {
		goto U
	}
	if a3 == 0 {
		goto V
	}
	if a4 == 0 {
		goto W
	}
	a5 = a3
	a6 = a4
X:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cn != df {
		goto Y
	}
	co = 1
	if cn != 0 {
		a5 = a5 + co
		a6 = a6 + co
		goto X
	}
	x = 1
e:
	m.G0 = d
	e = base.B2i32(x != 0)
	goto b
C:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if c2 != c3 {
		c = b
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aL == aM {
		goto Z
	}
	if aL == 0 {
		goto aa
	}
	if aM == 0 {
		goto ab
	}
	aN = aL
	aO = aM
ac:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cd != c4 {
		goto ad
	}
	ce = 1
	if cd != 0 {
		aN = aN + ce
		aO = aO + ce
		goto ac
	}
	s = 1
f:
	if s == 0 {
		c = b
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if aP == aQ {
		goto ae
	}
	if aP == 0 {
		goto af
	}
	if aQ == 0 {
		goto ag
	}
	aR = aP
	aS = aQ
ah:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if cf != c5 {
		goto ai
	}
	cg = 1
	if cf != 0 {
		aR = aR + cg
		aS = aS + cg
		goto ah
	}
	t = 1
g:
	if t == 0 {
		c = b
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if aT == aU {
		goto aj
	}
	if aT == 0 {
		goto ak
	}
	if aU == 0 {
		goto al
	}
	aV = aT
	aW = aU
am:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if ch != c6 {
		goto an
	}
	ci = 1
	if ch != 0 {
		aV = aV + ci
		aW = aW + ci
		goto am
	}
	u = 1
h:
	if u == 0 {
		c = b
		goto a
	}
	J = Fn12523(m, l0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto c
	}
	K = Fn12523(m, l1)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto c
	}
	if J == K {
		goto ao
	}
	if J == 0 {
		goto ap
	}
	if K == 0 {
		goto aq
	}
	aX = J
	aY = K
ar:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if cj != c9 {
		goto as
	}
	ck = 1
	if cj != 0 {
		aX = aX + ck
		aY = aY + ck
		goto ar
	}
	v = 1
i:
	da = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[da].(func(*base.Module, int32))(m, J)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[dc].(func(*base.Module, int32))(m, K)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto c
	}
	m.G0 = d
	e = base.B2i32(v != 0)
	goto b
B:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH == aI {
		goto at
	}
	if aH == 0 {
		goto au
	}
	if aI == 0 {
		goto av
	}
	aJ = aH
	aK = aI
aw:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if cb != c1 {
		goto ax
	}
	cc = 1
	if cb != 0 {
		aJ = aJ + cc
		aK = aK + cc
		goto aw
	}
	r = 1
j:
	m.G0 = d
	e = base.B2i32(r != 0)
	goto b
z:
	cZ = Fn1436(m, l0, l1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto c
	}
	m.G0 = d
	e = cZ
	goto b
A:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if aD == aE {
		goto ay
	}
	if aD == 0 {
		goto az
	}
	if aE == 0 {
		goto aA
	}
	aF = aD
	aG = aE
aB:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b9 != cY {
		goto aC
	}
	ca = 1
	if b9 != 0 {
		aF = aF + ca
		aG = aG + ca
		goto aB
	}
	q = 1
k:
	m.G0 = d
	e = base.B2i32(q != 0)
	goto b
D:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == aw {
		goto aD
	}
	if av == 0 {
		goto aE
	}
	if aw == 0 {
		goto aF
	}
	ax = av
	ay = aw
aG:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if b5 != cW {
		goto aH
	}
	b6 = 1
	if b5 != 0 {
		ax = ax + b6
		ay = ay + b6
		goto aG
	}
	o = 1
l:
	if o == 0 {
		c = b
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if az == aA {
		goto aI
	}
	if az == 0 {
		goto aJ
	}
	if aA == 0 {
		goto aK
	}
	aB = az
	aC = aA
aL:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if b7 != cX {
		goto aM
	}
	b8 = 1
	if b7 != 0 {
		aB = aB + b8
		aC = aC + b8
		goto aL
	}
	p = 1
m:
	m.G0 = d
	e = base.B2i32(p != 0)
	goto b
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj == ak {
		goto aN
	}
	if aj == 0 {
		goto aO
	}
	if ak == 0 {
		goto aP
	}
	al = aj
	am = ak
aQ:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bZ != cT {
		goto aR
	}
	b0 = 1
	if bZ != 0 {
		al = al + b0
		am = am + b0
		goto aQ
	}
	k = 1
n:
	if k == 0 {
		c = b
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if an == ao {
		goto aS
	}
	if an == 0 {
		goto aT
	}
	if ao == 0 {
		goto aU
	}
	ap = an
	aq = ao
aV:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if b1 != cU {
		goto aW
	}
	b2 = 1
	if b1 != 0 {
		ap = ap + b2
		aq = aq + b2
		goto aV
	}
	l = 1
o:
	if l == 0 {
		c = b
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if ar == as {
		goto aX
	}
	if ar == 0 {
		goto aY
	}
	if as == 0 {
		goto aZ
	}
	at = ar
	au = as
a0:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b3 != cV {
		goto a1
	}
	b4 = 1
	if b3 != 0 {
		at = at + b4
		au = au + b4
		goto a0
	}
	n = 1
p:
	m.G0 = d
	e = base.B2i32(n != 0)
	goto b
y:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == O {
		goto a2
	}
	if N == 0 {
		goto a3
	}
	if O == 0 {
		goto a4
	}
	P = N
	Q = O
a5:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if be != cH {
		goto a6
	}
	bf = 1
	if be != 0 {
		P = P + bf
		Q = Q + bf
		goto a5
	}
	f = 1
q:
	if f == 0 {
		c = b
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bg != 0 {
		goto a7
	}
	y = 0
a8:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bh != 0 {
		goto a9
	}
	z = 0
ba:
	if y == z {
		goto bb
	}
	if y == 0 {
		goto bc
	}
	if z == 0 {
		goto bd
	}
	R = y
	S = z
be:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bi != cK {
		goto bf
	}
	bj = 1
	if bi != 0 {
		R = R + bj
		S = S + bj
		goto be
	}
	g = 1
r:
	if g == 0 {
		c = b
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if bk != 0 {
		goto bg
	}
	A = 0
bh:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bl != 0 {
		goto bi
	}
	B = 0
bj:
	if A == B {
		goto bk
	}
	if A == 0 {
		goto bl
	}
	if B == 0 {
		goto bm
	}
	T = A
	U = B
bn:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bm != cN {
		goto bo
	}
	bn = 1
	if bm != 0 {
		T = T + bn
		U = U + bn
		goto bn
	}
	h = 1
s:
	if h == 0 {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if D != 0 {
		goto bp
	}
	V = b
bq:
	if C != 0 {
		goto br
	}
	W = b
bs:
	bw = base.B2i32(W == V)
	if W != V {
		i = bw
		goto t
	}
	if D == 0 {
		i = bw
		goto t
	}
	X = D
bt:
	Y = 0
	if C == Y {
		i = Y
		goto t
	}
	Z = C
bu:
	bx = Fn1414(m, X, Z, l2)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if by == 0 {
		goto bv
	}
	if bx == 0 {
		Z = by
		goto bu
	}
bv:
	if bx == 0 {
		i = Y
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if bz != 0 {
		X = bz
		goto bt
	}
	i = 1
t:
	if i == 0 {
		c = b
		goto a
	}
	if l2 == 0 {
		goto bw
	}
bx:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af != 0 {
		goto by
	}
	I = H
bz:
	if ae != 0 {
		goto bA
	}
	bV = H
bB:
	if bV != I {
		ai = 0
		goto v
	}
	if I == 0 {
		ai = 1
		goto v
	}
	ag = af
	ah = ae
	bW = I
bC:
	bX = Fn1414(m, ag, ah, l2)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto c
	}
	if bX != 0 {
		goto bD
	}
bE:
	ai = bX
v:
	m.G0 = d
	e = ai
	goto b
a2:
	f = 1
	goto q
a3:
	f = 0
	goto q
a4:
	f = 0
	goto q
a6:
	f = 0
	goto q
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	y = cI
	goto a8
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	z = cJ
	goto ba
bb:
	g = 1
	goto r
bc:
	g = 0
	goto r
bd:
	g = 0
	goto r
bf:
	g = 0
	goto r
bg:
	cL = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	A = cL
	goto bh
bi:
	cM = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	B = cM
	goto bj
bk:
	h = 1
	goto s
bl:
	h = 0
	goto s
bm:
	h = 0
	goto s
bo:
	h = 0
	goto s
bp:
	bo = D
	bp = b
bF:
	bq = bp + 1
	br = *(*int32)(unsafe.Add(a, uint32(bo)+24))
	if br != 0 {
		bo = br
		bp = bq
		goto bF
	}
	V = bq
	goto bq
br:
	bs = C
	bt = b
bG:
	bu = bt + 1
	bv = *(*int32)(unsafe.Add(a, uint32(bs)+24))
	if bv != 0 {
		bs = bv
		bt = bu
		goto bG
	}
	W = bu
	goto bs
bw:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if G != 0 {
		goto bH
	}
	aa = F
bI:
	if E != 0 {
		goto bJ
	}
	ab = F
bK:
	bI = base.B2i32(ab == aa)
	if ab != aa {
		j = bI
		goto u
	}
	if G == 0 {
		j = bI
		goto u
	}
	bJ = 0
	ac = G
bL:
	if E == 0 {
		j = bJ
		goto u
	}
	ad = E
bM:
	bK = Fn1414(m, ac, ad, 0)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bL == 0 {
		goto bN
	}
	if bK == 0 {
		ad = bL
		goto bM
	}
bN:
	if bK == 0 {
		j = bJ
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bM != 0 {
		ac = bM
		goto bL
	}
	j = 1
u:
	if j == 0 {
		c = b
		goto a
	}
	goto bx
bH:
	bA = G
	bB = F
bO:
	bC = bB + 1
	bD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bD != 0 {
		bA = bD
		bB = bC
		goto bO
	}
	aa = bC
	goto bI
bJ:
	bE = E
	bF = F
bP:
	bG = bF + 1
	bH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bH != 0 {
		bE = bH
		bF = bG
		goto bP
	}
	ab = bG
	goto bK
by:
	bN = af
	bO = H
bQ:
	bP = bO + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(bN)+24))
	if bQ != 0 {
		bN = bQ
		bO = bP
		goto bQ
	}
	I = bP
	goto bz
bA:
	bR = ae
	bS = H
bR:
	bT = bS + 1
	bU = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if bU != 0 {
		bR = bU
		bS = bT
		goto bR
	}
	bV = bT
	goto bB
bD:
	cR = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	cS = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	bY = bW - 1
	if bY != 0 {
		ag = cS
		ah = cR
		bW = bY
		goto bC
	}
	goto bE
aN:
	k = 1
	goto n
aO:
	k = 0
	goto n
aP:
	k = 0
	goto n
aR:
	k = 0
	goto n
aS:
	l = 1
	goto o
aT:
	l = 0
	goto o
aU:
	l = 0
	goto o
aW:
	l = 0
	goto o
aX:
	n = 1
	goto p
aY:
	n = 0
	goto p
aZ:
	n = 0
	goto p
a1:
	n = 0
	goto p
aD:
	o = 1
	goto l
aE:
	o = 0
	goto l
aF:
	o = 0
	goto l
aH:
	o = 0
	goto l
aI:
	p = 1
	goto m
aJ:
	p = 0
	goto m
aK:
	p = 0
	goto m
aM:
	p = 0
	goto m
ay:
	q = 1
	goto k
az:
	q = 0
	goto k
aA:
	q = 0
	goto k
aC:
	q = 0
	goto k
at:
	r = 1
	goto j
au:
	r = 0
	goto j
av:
	r = 0
	goto j
ax:
	r = 0
	goto j
Z:
	s = 1
	goto f
aa:
	s = 0
	goto f
ab:
	s = 0
	goto f
ad:
	s = 0
	goto f
ae:
	t = 1
	goto g
af:
	t = 0
	goto g
ag:
	t = 0
	goto g
ai:
	t = 0
	goto g
aj:
	u = 1
	goto h
ak:
	u = 0
	goto h
al:
	u = 0
	goto h
an:
	u = 0
	goto h
ao:
	v = 1
	goto i
ap:
	v = 0
	goto i
aq:
	v = 0
	goto i
as:
	v = 0
	goto i
P:
	w = 1
	goto d
Q:
	w = 0
	goto d
R:
	w = 0
	goto d
T:
	w = 0
	goto d
U:
	x = 1
	goto e
V:
	x = 0
	goto e
W:
	x = 0
	goto e
Y:
	x = 0
	goto e
I:
	cq = a8
	cr = cp
bS:
	cs = cr + 1
	ct = *(*int32)(unsafe.Add(a, uint32(cq)+24))
	if ct != 0 {
		cq = ct
		cr = cs
		goto bS
	}
	L = cs
	goto J
K:
	cu = a7
	cv = b
bT:
	cw = cv + 1
	cx = *(*int32)(unsafe.Add(a, uint32(cu)+24))
	if cx != 0 {
		cu = cx
		cv = cw
		goto bT
	}
	cy = cw
	goto L
M:
	m.G0 = d
	e = 0
	goto b
N:
	m.G0 = d
	e = 1
	goto b
}
func Fn3010(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var j, Y, k, h, Z, aa, ab, ac, ad, ae, l, af, x, y, a9, ag int64
	var ba, z, ah, A, ai, aj, B, C, ak, e, al, n, am, an, ao, ap int64
	var aq, o, D, ar, as, at, au, av, p, aw, ax, ay, az, E, aA, aB int64
	var aC, F, G, aD, q, aE, H, I, aF, J, aG, aH, aI int64
	var bb, c, aJ, i, bc, K, r, b, L, aK, s, bd, N, O, aL, P int32
	var t, aM, Q, aN, aO, be, aP, aQ, f, bf, aR, aS, aT, R, aU, bg int32
	var S, bh, bi, aV, aW, aX, aY, bj, aZ, a0, bk, T, a1, a2, U, u int32
	var a3, a4, v, a5, a6, a7, g, V, W, a8, w, X int32
	var d float64
	j = 0
	bb = m.G0
	c = bb - 32
	m.G0 = c
	aJ = l0 + l1
	if l1 == 0 {
		r = l0
		b = l0
		goto b
	}
	i = l0
h:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bc != 48 {
		r = i
		b = i
		goto b
	}
	K = i + 1
	if uint32(K) < uint32(aJ) {
		i = K
		goto h
	}
	r = K
	b = l0
b:
	L = aJ - r
	aK = b + L - 1
	if L < 2 {
		O = aK
		goto c
	}
	s = aK
i:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bd != 48 {
		O = s
		goto c
	}
	N = s - 1
	if uint32(b) < uint32(N) {
		s = N
		goto i
	}
	O = N
c:
	aL = O - b
	P = aL + 1
	if P == 0 {
		d = float64(0)
		goto a
	}
	t = l2 + L
	if 309 < t {
		d = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if t < -323 {
		d = float64(0)
		goto a
	}
	aM = 2
	Y = j
	Q = 0
	aN = (l1+l2+l0)<<(uint(aM)%32) - r<<(uint(aM)%32) - 4
j:
	aO = Q + b
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	k = Y*10 + base.I64_extend_i32_u(be-48)&255
	aP = aN - 4
	aQ = 1
	f = Q + aQ
	if uint32(b+P) <= uint32(aO+aQ) {
		goto k
	}
	if uint64(k) < 1844674407370955161 {
		Y = k
		Q = f
		aN = aP
		goto j
	}
k:
	if f != P {
		goto l
	}
	h = k
	Z = j
m:
	aR = t - f
	if h == 0 {
		goto n
	}
	if h < 0 {
		l = j
		goto d
	}
	aa = j
	ab = h
o:
	ac = 1
	ad = aa + ac
	ae = ab << (uint(ac) % 64)
	if 0 <= ae {
		aa = ad
		ab = ae
		goto o
	}
	l = ad
d:
	if aR < -348 {
		d = float64(0)
		goto a
	}
	af = l & 4294967295
	x = Z << (uint(af) % 64)
	y = h << (uint(af) % 64)
	aS = base.I32_wrap_i64(l)
	aT = 8
	R = c + aT
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aU
	bg = base.I32_div_s(aR+348, aT)
	S = bg << 4
	bh = int32(*(*int16)(unsafe.Add(a, uint32(S)+uint32(_consts[3]))))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bh
	a9 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(R))) = a9
	bi = int32(*(*int16)(unsafe.Add(a, uint32(S)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bi
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = t - aV
	if f == aW {
		goto p
	}
	aX = aW - f
	if uint32(aX) <= 7 {
		goto q
	}
	aZ = aU
	z = 0
r:
	if 18-aL < aX {
		goto s
	}
	ah = x
t:
	A = 32
	ai = z * (y & 4294967295)
	aj = 2147483648
	B = z*int64(uint64(y)>>(uint(A)%64)) + int64(uint64(ai)>>(uint(A)%64)) + int64(uint64(ai&aj+aj)>>(uint(A)%64))
	C = ah
	a0 = aZ - aS - -64
u:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C == 0 {
		goto v
	}
	ak = 9
w:
	e = 32
	al = int64(uint64(B) >> (uint(e) % 64))
	n = 4294967295
	am = ag & n
	an = al * am
	ao = int64(uint64(ag) >> (uint(e) % 64))
	ap = B & n
	aq = ap * ao
	o = int64(uint64(an)>>(uint(e)%64)) + al*ao + int64(uint64(aq)>>(uint(e)%64)) + int64(uint64(an&n+int64(uint64(ap*am)>>(uint(e)%64))+aq&n+2147483648)>>(uint(e)%64))
	if o == 0 {
		goto x
	}
	D = 0
	if o < D {
		p = D
		goto e
	}
	ar = D
	as = o
y:
	at = 1
	au = ar + at
	av = as << (uint(at) % 64)
	if 0 <= av {
		ar = au
		as = av
		goto y
	}
	p = au
e:
	aw = p & 4294967295
	ax = (ak + C) << (uint(aw) % 64)
	ay = o << (uint(aw) % 64)
	T = a0 + bk - base.I32_wrap_i64(p)
	a1 = T + 1202
	if uint32(a1) <= uint32(T+128) {
		goto z
	}
	a2 = 0
A:
	U = T - -64
	if -1086 < U {
		goto B
	}
	u = a2
C:
	if 3 < uint32(u) {
		goto D
	}
	a3 = 4 - u
	az = base.I64_extend_i32_u(a3)
	a4 = a3 + U
	E = int64(uint64(ay) >> (uint(az) % 64))
	aA = ax>>(uint(az)%64) + 9
	v = 60
E:
	a5 = v + a4
	aB = base.I64_extend_i32_u(v)
	aC = -1
	F = int64(uint64(E)>>(uint(aB)%64)) + base.I64_extend_i32_u(base.B2i32(uint64(int64(8)<<(uint(base.I64_extend_i32_u(v-1))%64)+aA) <= uint64(E&(aC<<(uint(aB)%64)^aC)<<3)))
	if 9007199254740992 <= uint64(F) {
		goto F
	}
	q = F
	g = a5
G:
	if 971 < g {
		d = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if g < -1074 {
		d = float64(0)
		goto a
	}
	aE = q & 4503599627370496
	if g == -1074 {
		goto f
	}
	if aE != 0 {
		goto f
	}
	H = q
	V = g
H:
	W = V - 1
	I = H << 1
	aF = H & 2251799813685248
	a8 = base.B2i32(aF == 0)
	if V < -1072 {
		w = W
		J = I
		X = a8
		goto g
	}
	if aF == 0 {
		H = I
		V = W
		goto H
	}
	w = W
	J = I
	X = a8
g:
	aG = base.I64_extend_i32_u(w+1075) << 52
	if X&1 != 0 {
		goto I
	}
	aH = aG
J:
	if w == -1074 {
		goto K
	}
	aI = aG
L:
	d = base.F64_reinterpret_i64(J&4503599627370495 | aI)
a:
	m.G0 = c + 32
	return d
l:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	h = k + base.I64_extend_i32_u(base.B2i32(52 < uint32(bf)))
	Z = 4
	goto m
n:
	l = 64
	goto d
p:
	B = y
	C = x
	a0 = 0 - aS
	goto u
q:
	aY = aP - aV<<2
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(aY)+uint32(_consts[6]))))
	bj = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	aZ = bj
	z = ba
	goto r
s:
	ah = x + 4
	goto t
v:
	ak = 8
	goto w
x:
	p = 64
	goto e
z:
	a2 = a1
	goto A
B:
	u = 53
	goto C
D:
	a4 = U
	E = ay
	aA = ax
	v = 64 - u
	goto E
F:
	G = F
	a6 = a5
M:
	a7 = a6 + 1
	aD = int64(uint64(G) >> 1)
	if 18014398509481983 < uint64(G) {
		G = aD
		a6 = a7
		goto M
	}
	q = aD
	g = a7
	goto G
f:
	w = g
	J = q
	X = base.B2i32(aE == 0)
	goto g
I:
	aH = 0
	goto J
K:
	aI = aH
	goto L
}
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, H, I, at, n, J, au, K, L, N, O, av, aw, ax, o, p int32
	var q, i, r, ay, az, aA, s, t, u, v, w, x, j, b, f, k int32
	var d, l, P, Q, aB, g, e, y, z, h, R, aC, S, T, U, aD int32
	var aE, aF, V, aG, W, aH, A, X, Y, aI, Z, aa, ab, ac, aJ, aK int32
	var aL, ad, ae, af, ag, ah, ai, aM, aN, aO, aj, B, ak, al, am, an int32
	var aP, aQ, aR, aS, ao, ap, aT, aq, C, aU, ar, aV, D, E, F, as int32
	var G int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if H != 0 {
		goto j
	}
k:
	s = c
	t = c
	u = c
	v = c
	w = c
	x = 0
d:
	j = x
	b = s
	f = H
	k = t
	d = u
	l = v
	P = w
b:
	switch j {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	Y = f&255 - 161
	if uint32(Y) <= 93 {
		goto n
	}
o:
	if 0 <= base.I32_extend8_s(l) {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(aa+b) {
		goto s
	}
	ac = aa << 2
	if ac != 0 {
		goto t
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aK + aL
a:
	j = 0
	goto b
c:
	return G
e:
	as = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
	G = as
	goto c
v:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(o) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(q) <= uint32(p) {
		goto w
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + i
	r = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if az != i {
		goto x
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aA)
	s = p
	t = q
	u = c
	v = r
	w = i
	x = 2
	goto d
j:
	I = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if at != I {
		goto v
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(n)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == n {
		G = I
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(au) < uint32(K+L) {
		goto y
	}
	O = K << 2
	if O != 0 {
		goto z
	}
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto k
y:
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(N)
	return 15
z:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+L<<2, J, O)
	goto A
w:
	return 15
x:
	s = p
	t = q
	u = r
	v = r
	w = i
	x = 1
	goto d
m:
	ao = d + 95
	ap = f & 255
	if ap != 142 {
		goto f
	}
	if 62 < uint32(ao&255) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT+b<<2))) = d&255 + 65216
	goto a
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(Q) {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = Q
	e = aB
C:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(e) {
		G = 15
		goto c
	}
	z = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= h {
		goto D
	}
	if 161 < uint32((h+1)&255) {
		goto g
	}
	if 253 < uint32((h+112)&255) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S == 0 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(y) < uint32(T+e) {
		goto F
	}
	U = T << 2
	if U != 0 {
		goto G
	}
H:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = aE + aF
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = aG
	X = V
I:
	if uint32(A) < uint32(l2) {
		g = A
		e = X
		goto C
	}
	return 0
B:
	return 0
D:
	R = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = R
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aC+e<<2))) = h
	A = z
	X = R
	goto I
g:
	if uint32(l2) <= uint32(z) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	j = 1
	b = e
	f = h
	k = y
	d = aH
	goto b
E:
	return 1
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
G:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aD+e<<2, S, U)
	goto H
J:
	W = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(h)
	return W
K:
	ad = Y*94 + l&255
	ae = ad - 161
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ae
	if P == 0 {
		aj = 25054576
		goto h
	}
	if uint32(ad) < 7372 {
		aj = 25025728
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto L
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(ag+b) {
		goto M
	}
	ai = ag << 2
	if ai != 0 {
		goto N
	}
O:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aN + aO
	goto a
n:
	if 161 < uint32((l+1)&255) {
		goto K
	}
	goto o
p:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aI - 1
	goto q
r:
	return 1
s:
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ab)
	return 15
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aJ+b<<2, Z, ac)
	goto u
h:
	B = *(*int32)(unsafe.Add(a, uint32(aj+ae<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = B
	if B == 2097151 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aS+b<<2))) = B
	goto a
L:
	return 1
M:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ah)
	return 15
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aM+b<<2, af, ai)
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak == 0 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(al+b) {
		goto R
	}
	an = al << 2
	if an != 0 {
		goto S
	}
T:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aQ + aR
	goto a
Q:
	return 1
R:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(am)
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(am)
	return 15
S:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, aP+b<<2, ak, an)
	goto T
f:
	aq = 0
	if ap != 143 {
		D = f
		E = aq
		F = d
		goto i
	}
	if 93 < uint32(ao&255) {
		D = f
		E = aq
		F = d
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(C) {
		goto U
	}
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + ar
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = d
	E = ar
	F = aV
i:
	j = 2
	f = D
	l = F
	P = E
	goto b
U:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(d)
	goto e
}
func Fn3664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, aH, b, z, aI, A, aJ, aK, V, W, aL, B, X, C, aM, aN int32
	var D, Y, Z, aa, aO, aP, e, ab, ac, ad, ae, af, aQ, h, i, p int32
	var aR, q, aS, ag, r, E, aT, F, aU, ah, aV, ai, s, G, H, t int32
	var f, aW, aX, aj, aY, ak, aZ, u, I, al, J, am, K, a0, an, v int32
	var ao, L, ap, aq, a1, g, w, ar, N, O, P, as, a2, at, au, av int32
	var aw, ax, Q, R, S, x, y, a3, ay, a4, a5, a6, az, aA, aB, j int32
	var aC, T, aD, aE, a7, a8, a9, ba, bb, bc, c, U, aF, bd, be, bf int32
	var aG, bg, k, l, n, o, bh int32
	var bi int64
	d = 0
	aH = m.G0
	b = aH - 1856
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(z-5) <= 4294967292 {
		goto k
	}
	A = l0 + 48
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aJ == 6 {
		goto l
	}
	V = 1
	W = Fn9547(m, A, V)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if W != 0 {
		B = W
		goto f
	}
	k = A
	l = 4
	n = V
	o = 9
b:
	Fn9530(m, o, n, 0, l, k)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
d:
	m.G0 = b + 1856
	return
k:
	Fn9529(m, 2, 4)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		k = d
		l = 0
		n = d
		o = 1
		goto b
	}
a:
	return
f:
	X = l0 - -64
	C = 9
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aM != 7 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if z == 2 {
		goto n
	}
	D = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y != 6 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	e = aP
g:
	if z != 4 {
		h = e
		i = d
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == 3 {
		goto p
	}
	ac = 2
	if ab == ac {
		h = e
		i = d
		goto c
	}
	ad = 4
	ae = l0 + 96
	af = Fn9550(m, ae, ad)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if af == 2 {
		k = ae
		l = ac
		n = ad
		o = C
		goto b
	}
	h = e
	i = base.B2i32(af != 0)
c:
	p = Fn3621(m, h, 3)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	q = Fn3665(m, aN, b+4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B + 16
	r = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bi = *(*int64)(unsafe.Add(a, _consts[8]))
	E = Fn9490(m, r+17)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(bi, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = E + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + r
	if r != 0 {
		goto h
	}
	c = E
	U = F
q:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U - c - 16
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aF)
	if p != 22731904 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bd == 4 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = be | 512
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bf&64 != 0 {
		goto r
	}
	aG = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG
	Fn9443(m, q)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
l:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aK
	goto f
m:
	k = X
	l = 6
	n = 2
	o = C
	goto b
n:
	h = d
	i = d
	goto c
o:
	if Y == 1 {
		e = d
		goto g
	}
	Z = 3
	aa = Fn9547(m, D, Z)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aa != 0 {
		e = aa
		goto g
	}
	k = D
	l = 5
	n = Z
	o = C
	goto b
p:
	h = e
	i = 1
	goto c
h:
	aU = *(*int32)(unsafe.Add(a, uint32(p)+32))
	ah = m.T0[aU].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+40, b+36, b+1728, 32, b+44)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ah == 0 {
		goto t
	}
	ai = 0
	s = ai
	G = b - -64
	H = ai
u:
	t = *(*int32)(unsafe.Add(a, uint32(b+1728+H<<2)))
	if ag != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	aC = s
x:
	T = aC + 4
	aD = H + 1
	if aD != ah {
		s = T
		G = T + (b - -64)
		H = aD
		goto u
	}
	aE = T
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	m.T0[a8].(func(*base.Module, int32, int32, int32, int32))(m, b - -64, aE>>2, b+8, base.B2i32(a7 == 0))
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ba != 0 {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = bc
	U = bb
	goto q
t:
	aE = 0
	goto y
z:
	aY = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ak = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(f+ak)))
	*(*int64)(unsafe.Add(a, uint32(G))) = 150323855398
	u = aY & (aZ + t)
	I = s + ak
	if i != 0 {
		goto A
	}
	if u == 0 {
		N = I
		goto j
	}
	v = u
	ao = 16
B:
	L = ao - 1
	ap = 10
	aq = base.I32_div_u_s(v, ap)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(v-aq*ap)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(L+(b+48)))) = uint8(a1)
	if 9 < uint32(v) {
		v = aq
		ao = L
		goto B
	}
	g = L
	w = I
C:
	if 15 < g {
		j = w
		goto e
	}
	ar = (0 - g) & 3
	if ar != 0 {
		goto D
	}
	ax = g
	Q = w
E:
	if uint32(g-13) < 3 {
		j = Q
		goto e
	}
	R = ax
	S = Q
F:
	x = b - -64 + S
	y = b + 48 + R
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	ay = 4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(y+1))))
	*(*int32)(unsafe.Add(a, uint32(x+ay))) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+2))))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(y+3))))
	*(*int32)(unsafe.Add(a, uint32(x+12))) = a6
	az = 16
	aA = S + az
	aB = R + ay
	if aB != az {
		R = aB
		S = aA
		goto F
	}
	j = aA
e:
	*(*int32)(unsafe.Add(a, uint32(b - -64 + j))) = 59
	aC = j
	goto x
v:
	f = q
G:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aW) <= uint32(t) {
		goto H
	}
I:
	aj = f + 16
	if uint32(aj) < uint32(q+ag<<2) {
		f = aj
		goto G
	}
	goto w
H:
	aX = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if uint32(t) <= uint32(aX) {
		goto z
	}
	goto I
D:
	O = g
	P = w
	as = ar
J:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+48+O))))
	*(*int32)(unsafe.Add(a, uint32(b - -64 + P))) = a2
	at = P + 4
	au = 1
	av = O + au
	aw = as - au
	if aw != 0 {
		O = av
		P = at
		as = aw
		goto J
	}
	ax = av
	Q = at
	goto E
j:
	*(*int32)(unsafe.Add(a, uint32(b - -64 + N))) = 48
	j = N + 4
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(b - -64 + I))) = 120
	al = s + 12
	if u == 0 {
		N = al
		goto j
	}
	J = u
	am = 16
K:
	K = am - 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(K+(b+48)))) = uint8(a0)
	an = int32(uint32(J) >> 4)
	if an != 0 {
		J = an
		am = K
		goto K
	}
	g = K
	w = al
	goto C
r:
	aG = 6
	goto s
}
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var u, C, o, k, h, s, f, l, g, e, v, D, d, E, F, i int32
	var G, n, w, x, y, H, z, P, Q, A, B, I, R, J, K, L int32
	var N, j, q, S, T, O, U, a, b, t, r, p int32
	u = *(*int32)(unsafe.Add(c, uint32(l0)))
	C = *(*int32)(unsafe.Add(c, uint32(l1)))
	o = u + C
	if C == 0 {
		goto h
	}
	if l3 == 0 {
		goto h
	}
	k = l2
	h = u
i:
	s = h + 1
	f = int32(*(*int8)(unsafe.Add(c, uint32(h))))
	l = f & 255
	if 0 <= f {
		a = s
		b = l
		goto a
	}
	if l == 128 {
		goto j
	}
	if l == 255 {
		goto k
	}
	if s == o {
		goto l
	}
	g = h + 2
	e = int32(*(*uint8)(unsafe.Add(c, uint32(h)+1)))
	if 4294967173 <= uint32(f) {
		goto m
	}
	if uint32(e) < 48 {
		goto c
	}
n:
	if 57 < uint32(e) {
		goto e
	}
	if uint32(o) <= uint32(g) {
		goto o
	}
	v = h + 3
	D = int32(*(*uint8)(unsafe.Add(c, uint32(h)+2)))
	if 125 < uint32((D+127)&255) {
		goto p
	}
	if uint32(o) <= uint32(v) {
		goto q
	}
	d = h + 4
	E = int32(*(*uint8)(unsafe.Add(c, uint32(h)+3)))
	if 9 < uint32((E-48)&255) {
		goto r
	}
	F = 10
	i = ((l*F+e)*126+D)*F + E
	if uint32((f+112)&255) <= 83 {
		goto s
	}
	switch i - 1726294 {
	case 0:
		a = d
		b = 59277
		goto a
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	if uint32(i-1726297) <= 6 {
		goto v
	}
	n = i - 1687218
	switch n - 19057 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if n != 7457 {
		goto y
	}
	a = d
	b = 59335
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = b
	t = k + 4
	if uint32(o) <= uint32(a) {
		r = t
		p = a
		goto d
	}
	if uint32(t) < uint32(l2+l3<<2) {
		k = t
		h = a
		goto i
	}
	r = t
	p = a
d:
	*(*int32)(unsafe.Add(c, uint32(l0))) = p
	*(*int32)(unsafe.Add(c, uint32(l1))) = o - p
	return (r - l2) >> 2
h:
	r = l2
	p = u
	goto d
j:
	a = s
	b = -1
	goto a
k:
	a = s
	b = -1
	goto a
l:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	r = k + 4
	p = o
	goto d
c:
	K = e + -64
	if 6 < uint32((f+95)&255) {
		goto f
	}
	if e == 127 {
		goto f
	}
	if 96 < uint32(K&255) {
		goto f
	}
	if base.I32_extend8_s(e) < 0 {
		goto z
	}
	L = -64
A:
	a = g
	b = l*96 + e + L + 43110
	goto a
e:
	if 6 <= uint32((f+86)&255) {
		goto B
	}
	if uint32((e+1)&255) < 162 {
		goto c
	}
C:
	if 4294967287 < uint32(f) {
		goto D
	}
	J = -170
E:
	a = g
	b = (J+l)*94 + e + 57183
	goto a
m:
	if 83 < uint32((f+112)&255) {
		goto e
	}
	if 47 < uint32(e) {
		goto n
	}
	goto e
o:
	*(*int32)(unsafe.Add(c, uint32(k))) = -1
	r = k + 4
	p = g
	goto d
p:
	a = v
	b = -1
	goto a
q:
	a = v
	b = -1
	goto a
r:
	a = d
	b = -1
	goto a
s:
	if 2924793 < uint32(i) {
		goto F
	}
	G = i - 1810682
G:
	a = d
	b = G
	goto a
F:
	G = -1
	goto G
t:
	a = d
	b = 59279
	goto a
u:
	a = d
	b = 59278
	goto a
v:
	a = d
	b = i - 1667017
	goto a
y:
	if uint32(i-1706277) <= 1 {
		goto H
	}
	switch n - 19061 {
	case 0:
		a = d
		b = 59442
		goto a
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	default:
	}
	if 39419 < uint32(n) {
		goto L
	}
	w = 0
	x = 205
M:
	y = w + x
	H = 1
	z = y >> (uint(H) % 32)
	P = int32(*(*uint16)(unsafe.Add(c, uint32(y&2147483646<<(uint(H)%32))+uint32(_consts[11]))))
	if uint32(n) < uint32(P) {
		goto N
	}
	Q = int32(*(*uint16)(unsafe.Add(c, uint32(y<<1|2)+uint32(_consts[11]))))
	if uint32(n&65535) <= uint32(Q) {
		I = z
		goto O
	}
	A = z + 1
	B = x
P:
	if A <= B {
		w = A
		x = B
		goto M
	}
	I = -1
O:
	R = int32(*(*uint16)(unsafe.Add(c, uint32(I<<1)+uint32(_consts[12]))))
	a = d
	b = n + R
	goto a
x:
	a = d
	b = 59430
	goto a
w:
	a = d
	b = 59422
	goto a
H:
	a = d
	b = i - 1646842
	goto a
K:
	a = d
	b = 59492
	goto a
J:
	a = d
	b = 59476
	goto a
I:
	a = d
	b = 59459
	goto a
L:
	a = d
	b = -1
	goto a
N:
	A = w
	B = z - 1
	goto P
B:
	if uint32(f) < 4294967288 {
		goto c
	}
	if 162 <= uint32((e+1)&255) {
		goto C
	}
	goto c
D:
	J = -242
	goto E
f:
	if e == 127 {
		goto Q
	}
	if 190 < uint32(K&255) {
		goto R
	}
	N = l*192 + e
	j = N - 24832
	if uint32(j) < 6443 {
		goto b
	}
	q = N - 24768
	if uint32(j) <= 7870 {
		goto S
	}
	if uint32(j) < 16698 {
		goto b
	}
	if uint32(j) <= 16702 {
		goto T
	}
	if 80 < uint32(q-24080) {
		goto b
	}
	O = int32(*(*uint16)(unsafe.Add(c, uint32(q<<1)+uint32(_consts[13]))))
	if O != 0 {
		a = g
		b = O
		goto a
	}
b:
	if uint32(f) < 4294967210 {
		goto g
	}
	if uint32((f+80)&255) < 72 {
		goto g
	}
	if uint32(e) <= 160 {
		goto g
	}
	a = g
	b = -1
	goto a
z:
	L = -65
	goto A
Q:
	a = g
	b = -1
	goto a
R:
	a = g
	b = -1
	goto a
S:
	if j == 6499 {
		goto b
	}
	if j == 7615 {
		goto b
	}
	if 4294967282 < uint32(q-7830) {
		goto b
	}
	if j == 7807 {
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(c, uint32(q<<1)+uint32(_consts[14]))))
	a = g
	b = S
	goto a
T:
	T = int32(*(*uint16)(unsafe.Add(c, uint32(q<<1)+uint32(_consts[15]))))
	a = g
	b = T
	goto a
g:
	U = int32(*(*uint16)(unsafe.Add(c, uint32(j<<1)+uint32(_consts[16]))))
	a = g
	b = U
	goto a
}
func Fn3799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, t, K, g, u, l, L, n, v, o, h, i, N, O, w int32
	var d, e, P, Q, R, S, x, T, U, f, y, z, A, B, C, D int32
	var E, F, p, V, q, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, c, am, r, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, s, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, G, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var j, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, H, bf, bg, bh, bi, bj, bk, bl, bm, b, k, bn int32
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto o
	}
	if uint32(l0) <= 1119 {
		g = l0<<1 + 22086816
		goto f
	}
	if uint32(l0+-8192) <= 4351 {
		g = l0<<1 + 22072672
		goto f
	}
	if uint32(l0-19968) <= 20991 {
		g = l0<<1 + 22057824
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[17]))
	if l0 < t {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	if K <= l0 {
		goto j
	}
	g = (l0-t)<<1 + 22139744
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		n = u
		goto k
	}
p:
	if l0 <= 65339 {
		goto q
	}
	switch l0 - 65504 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	if l0 != 65340 {
		goto g
	}
	c = 8512
c:
	if uint32(c-161) <= 62 {
		goto u
	}
	if uint32(c) <= 32382 {
		goto v
	}
	if 37502 < uint32(c) {
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aY<<8 != 2048 {
		goto w
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 2048
	H = -1
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bh = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8)-94, bf)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh < 0 {
		b = H
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bl = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c&127, bj)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if 0 <= bl {
		goto d
	}
	b = H
b:
	k = b
h:
	bn = m.G0
	m.G0 = bn + 32
	return k
o:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = 0
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto d
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if V != 0 {
		goto y
	}
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, p, ai)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if 0 <= ak {
		goto x
	}
	k = -1
	goto h
g:
	h = 22140208
	i = 1
A:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if N == l0 {
		goto B
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if l0 == O {
		E = i
		goto m
	}
	w = i + 2
	if w != 95 {
		h = h + 4
		i = w
		goto A
	}
	d = 22141488
	e = 3
C:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if P == l0 {
		goto D
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if l0 == Q {
		goto E
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if l0 == R {
		goto F
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(d+6))))
	if l0 == S {
		f = e
		goto e
	}
	x = e + 4
	if x != 391 {
		d = d + 8
		e = x
		goto C
	}
	if l0 == 0 {
		goto G
	}
	T = Fn3932(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if 0 <= T {
		goto d
	}
	k = -1
	goto h
k:
	v = 24159
	if uint32((n+v)&65535) <= uint32(v) {
		goto g
	}
	o = n & 65535
	if 127 < uint32(o) {
		c = o
		goto c
	}
	p = o
	goto i
j:
	l = l0 - 57344
	if 1879 < uint32(l) {
		goto p
	}
	L = base.I32_div_u_s(l&65535, int32(94))
	n = L*162 + l + 32545
	goto k
H:
	c = 8514
	goto c
q:
	if l0 == 165 {
		goto I
	}
	if l0 == 8741 {
		goto H
	}
	if l0 != 65293 {
		goto g
	}
	c = 8541
	goto c
I:
	c = 8559
	goto c
t:
	c = 8780
	goto c
s:
	c = 8562
	goto c
r:
	c = 8561
	goto c
n:
	if l0 != 0 {
		c = F
		goto c
	}
	p = 0
	goto i
m:
	F = E + 11553
	goto n
B:
	E = i - 1
	goto m
e:
	if 20 < uint32(f) {
		goto J
	}
	y = 8634
K:
	if 27 < uint32(f) {
		goto L
	}
	z = y
M:
	A = f + z
	B = 65535
	C = 94
	D = base.I32_div_u_s(A&B, C)
	F = D<<8 + (A-D*C+33)&B + 8448
	goto n
E:
	f = e - 2
	goto e
F:
	f = e - 1
	goto e
D:
	f = e - 3
	goto e
G:
	p = 0
	goto i
a:
	return 0
J:
	y = 8624
	goto K
L:
	z = 8244
	goto M
y:
	q = -1
	W = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 27, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = q
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, 40, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac < 0 {
		b = q
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, 66, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		b = q
		goto b
	}
	goto z
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if am<<8 != 256 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 256
	az = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c&127, az)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if 0 <= aB {
		goto d
	}
	k = -1
	goto h
N:
	r = -1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, 27, an)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap < 0 {
		b = r
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, 40, ar)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at < 0 {
		b = r
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, 73, av)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax < 0 {
		b = r
		goto b
	}
	goto O
v:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	if aD<<8 != 512 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 512
	G = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, int32(uint32(c)>>8), aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS < 0 {
		b = G
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c&127, aU)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if 0 <= aW {
		goto d
	}
	b = G
	goto b
P:
	s = -1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, 27, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		b = s
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, 36, aI)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		b = s
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, 66, aM)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO < 0 {
		b = s
		goto b
	}
	goto Q
w:
	j = -1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 27, aZ)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 < 0 {
		b = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a5 = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, 36, a3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 < 0 {
		b = j
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a9 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, 40, a7)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 < 0 {
		b = j
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bd = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, 63, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd < 0 {
		b = j
		goto b
	}
	goto l
	goto l
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var a4, a5, J, K, w, n, o, L, N, O, P, Q, R, x, a6, a7 int32
	var S, T, a8, h, c, U, y, d, p, V, W, a9, ba, bb, q, bc int32
	var bd, X, Y, Z, aa, ab, ac, ad, ae, af, be, ag, ah, bf, ai, z int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, A, B, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, r, s, aJ, f int32
	var e, C, b, i, bg, aK, aL, aM, bh, D, E, g, F, aN, aO, aP int32
	var t, aQ, aR, G, aS, aT, bi, H, I, u, v, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, bj, j, k, l, bk, a3 int32
	_ = bd
	a4 = base.I32_div_u_s(l1<<2+8, int32(3))
	a5 = base.I32_div_u_s(l1+44, int32(45))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J != 0 {
		goto k
	}
	K = 21
l:
	w = a4 + a5<<1 + K + 4
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(n-o) < uint32(w) {
		goto m
	}
	h = J
	c = o
	U = n
n:
	y = int32(uint32(h) >> 16)
	d = int32(uint32(h)>>8) & 255
	p = int32(uint32(h)>>1) & 127
	if h == 0 {
		goto o
	}
	if l3 == 0 {
		goto b
	}
	if l1|p|d != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bb - 1
	return
c:
	f = aG
	e = aH
	C = aJ
	b = aI
	i = p
d:
	if C != 0 {
		goto p
	}
	if e == 0 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 1 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e == 2 {
		goto s
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = f + 12
	I = e - 3
	u = t
	v = bi
e:
	aU = v & 63
	if aU != 0 {
		goto t
	}
	aV = 96
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aV)
	aW = int32(uint32(g)>>2) & 63
	if aW != 0 {
		goto v
	}
	aX = 96
w:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aX)
	aY = int32(uint32(v)>>6)&3 | u<<2&60
	if aY != 0 {
		goto x
	}
	aZ = 96
y:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aZ)
	a0 = 4
	a1 = int32(uint32(u)>>(uint(a0)%32))&15 | g<<(uint(a0)%32)&48
	if a1 != 0 {
		goto z
	}
	a2 = 96
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a2)
	f = H
	e = I
	C = 1
	b = b + 4
	goto d
f:
	aG = aB
	aH = aC
	aI = aF
	r = aD
	s = aE
	aJ = 1
	goto c
g:
	au = B & 63
	if au != 0 {
		goto B
	}
	av = 96
C:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(av)
	aw = int32(uint32(B)>>6)&3 | A<<2&60
	if aw != 0 {
		goto D
	}
	ax = 96
E:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ax)
	ay = 4
	az = int32(uint32(A)>>(uint(ay)%32))&15 | y<<(uint(ay)%32)
	if az != 0 {
		goto F
	}
	aA = 96
G:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aA)
	aB = as
	aC = at
	aD = ae
	aE = 0
	aF = c + 3
	goto f
h:
	ar = 0
	as = ap
	A = aq
	B = ar
	at = ar
	goto g
i:
	aG = l0
	aH = l1
	aI = ao
	r = d
	s = y
	aJ = 0
	goto c
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
k:
	K = 0
	goto l
m:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	N = 1
	O = n - L - 16
	P = int32(uint32(O) >> (uint(N) % 32))
	if uint32(w) < uint32(P) {
		goto I
	}
	Q = w
J:
	R = Q + O
	x = Fn9507(m, L, N, R, 17)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto K
	}
	if x == 0 {
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = x
	S = 16
	T = x + S
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = a8
	c = T + (o - a7) - S
	U = T + R
	goto n
I:
	Q = P
	goto J
K:
	return
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 174419297
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 7954883516760601652
	*(*int64)(unsafe.Add(a, uint32(c))) = 3904656535517095266
	V = 45
	if uint32(V) <= uint32(l1) {
		goto L
	}
	W = l1
M:
	a9 = W + 32
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ba | 1
	ao = c + 21
	goto i
L:
	W = V
	goto M
b:
	q = 2
	bc = base.I32_div_u_s(p<<(uint(q)%32), int32(3))
	bd = base.B2i32(d == q)
	if d == q {
		goto N
	}
	X = -2
O:
	if d != 0 {
		goto P
	}
	Y = 0
Q:
	Z = 1
	if d == q {
		goto R
	}
	aa = 2
S:
	if d != 0 {
		goto T
	}
	ab = 0
U:
	ac = l1 + p + ab
	if 45 <= uint32(ac) {
		goto V
	}
	ad = ac + 32
W:
	*(*uint8)(unsafe.Add(a, uint32(c-bc+Y-Z))) = uint8(ad)
	if d == 0 {
		ao = c
		goto i
	}
	if d == 2 {
		goto X
	}
	ag = 0
	if l1 == ag {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = l0 + 4
	z = bf
	aj = l1 - 1
Z:
	ak = z & 63
	if ak != 0 {
		goto aa
	}
	al = 96
ab:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(al)
	am = int32(uint32(z)>>6)&3 | y<<2
	if am != 0 {
		goto ac
	}
	an = 96
ad:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	aB = ai
	aC = aj
	aD = ag
	aE = 0
	aF = c + 2
	goto f
N:
	X = -1
	goto O
P:
	Y = X
	goto Q
R:
	aa = Z
	goto S
T:
	ab = aa
	goto U
V:
	ad = 77
	goto W
X:
	ae = 0
	if l1 == ae {
		goto ae
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 1 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	as = l0 + 8
	A = af
	B = be
	at = l1 - 2
	goto g
ae:
	ap = l0
	aq = 0
	goto h
af:
	ap = l0 + 4
	aq = af
	goto h
Y:
	ah = 0
	ai = l0
	z = ah
	aj = ah
	goto Z
aa:
	al = ak + 32
	goto ab
ac:
	an = am + 32
	goto ad
B:
	av = au + 32
	goto C
D:
	ax = aw + 32
	goto E
F:
	aA = az + 32
	goto G
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bk&a3 | (l<<16&16711680 | (k<<8 | i<<(uint(a3)%32)))
	return
q:
	if l3 == 0 {
		j = b
		k = r
		l = s
		goto a
	}
	if i == 0 {
		j = b
		k = r
		l = s
		goto a
	}
	bj = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bj)
	j = b + 1
	k = r
	l = s
	goto a
p:
	if uint32(i) < 42 {
		goto ag
	}
	bg = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bg)
	aK = 0
	if l3 != 0 {
		goto ah
	}
ai:
	aL = 45
	if uint32(aL) <= uint32(e) {
		goto aj
	}
	aM = e
ak:
	bh = aM + 32
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bh)
	D = b + 2
	E = aK
j:
	C = 0
	b = D
	i = E
	goto d
ag:
	D = b
	E = i + 3
	goto j
al:
	D = b + 1
	E = aK
	goto j
ah:
	if e == 0 {
		goto al
	}
	goto ai
aj:
	aM = aL
	goto ak
r:
	F = 0
	if l3 != 0 {
		H = f + 4
		I = F
		u = F
		v = F
		goto e
	}
	aN = 2
	aO = int32(uint32(g)>>(uint(aN)%32)) & 63
	if aO != 0 {
		goto am
	}
	aP = 96
an:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aP)
	j = b + 1
	k = aN
	l = g & 3
	goto a
am:
	aP = aO + 32
	goto an
s:
	if l3 != 0 {
		goto ao
	}
	aQ = int32(uint32(g)>>2) & 63
	if aQ != 0 {
		goto ap
	}
	aR = 96
aq:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aR)
	G = 4
	aS = int32(uint32(t)>>(uint(G)%32))&15 | g<<(uint(G)%32)&48
	if aS != 0 {
		goto ar
	}
	aT = 96
as:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aT)
	j = b + 2
	k = G
	l = t & 15
	goto a
ao:
	H = f + 8
	I = 0
	u = t
	v = 0
	goto e
ap:
	aR = aQ + 32
	goto aq
ar:
	aT = aS + 32
	goto as
t:
	aV = aU + 32
	goto u
v:
	aX = aW + 32
	goto w
x:
	aZ = aY + 32
	goto y
z:
	a2 = a1 + 32
	goto A
}
func Fn4158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, c, N, d, e, O, f, g, h, n, o, p, i int32
	var q, j, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, r, s, ax, t, u, ay, az, aA, v, w, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, x, y, aM, z, A, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, B, C, aY, aZ, a0, D, E int32
	var a1, F, G, a2, a3, a4, a5, a6, a7, a8, a9, ba, k, bb, l, H int32
	var bc, bd, be, I, bf, bg int32
	var bh float64
	_ = bd
	J = m.G0
	b = J - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[19]))
	if c == 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if N == 0 {
		goto b
	}
	d = Fn28022(m, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[20]))
	if e == 0 {
		goto c
	}
	O = Fn28022(m, e)
	a = m.M
	if uint32(O) < uint32(d) {
		goto c
	}
	f = 0
	if d == f {
		j = f
		goto d
	}
	g = e
	h = c
	n = d
h:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if o == p {
		goto i
	}
	j = o - p
d:
	if j == 0 {
		goto b
	}
c:
	Fn11872(m, 2, 8776255, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
e:
	m.G0 = b + 48
	return
g:
	Fn9528(m)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto e
	}
a:
	return
b:
	Q = Fn11261(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	S = Fn11261(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	U = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	Fn9579(m, b+32, 8839127, 14, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	Fn9579(m, b+32, 8729709, 18, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	Fn9579(m, b+32, 8876898, 15, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	Fn9579(m, b+32, 8522903, 27, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	Fn9579(m, b+32, 8665730, 27, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	Fn9579(m, b+32, 8454132, 21, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	Fn9579(m, b+32, 8417478, 16, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	Fn9579(m, b+32, 8738779, 23, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[29]))
	Fn9577(m, b+32, 8714181, 27, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[30]))
	Fn9577(m, b+32, 8647023, 26, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn9577(m, b+32, 8609432, 31, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn9577(m, b+32, 8547749, 29, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	bh = *(*float64)(unsafe.Add(a, _consts[33]))
	Fn9580(m, b+32, 8847988, 29, bh)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn9577(m, b+32, 8437230, 29, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn9577(m, b+32, 8623744, 23, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[36]))
	if r != 0 {
		goto j
	}
	s = 9357320
k:
	Fn9582(m, b+32, 8715041, 30, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[37]))
	if t != 0 {
		goto l
	}
	u = 9357320
m:
	Fn9582(m, b+32, 8824000, 26, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9577(m, b+32, 8773786, 21, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[39]))
	if v != 0 {
		goto n
	}
	w = 9357320
o:
	Fn9582(m, b+32, 8746650, 17, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	Fn9579(m, b+32, 8396971, 22, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	Fn9579(m, b+32, 8504505, 21, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	Fn9579(m, b+32, 8536630, 23, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	Fn9579(m, b+32, 8868745, 28, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn9577(m, b+32, 8714254, 26, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[45]))
	if x != 0 {
		goto p
	}
	y = 9357320
q:
	Fn9582(m, b+32, 8738803, 21, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[46]))
	if z != 0 {
		goto r
	}
	A = 9357320
s:
	Fn9582(m, b+32, 8843940, 18, A)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	Fn9579(m, b+32, 8402022, 28, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	Fn9579(m, b+32, 8401932, 23, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	Fn9579(m, b+32, 8534052, 37, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn9577(m, b+32, 8653621, 30, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn9577(m, b+32, 8714343, 23, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	if B != 0 {
		goto t
	}
	C = 9357320
u:
	Fn9582(m, b+32, 8727860, 20, C)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	Fn9579(m, b+32, 8551598, 23, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	if D != 0 {
		goto v
	}
	E = 9357320
w:
	Fn9582(m, b+32, 8938434, 15, E)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[54]))
	if F != 0 {
		goto x
	}
	G = 9357320
y:
	Fn9582(m, b+32, 8602657, 20, G)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn9584(m, l1, 8538120, 10, b+32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn11261(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	Fn9582(m, b+16, 8670880, 7, 9211881)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn9582(m, b+16, 8824780, 20, 8843959)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn9584(m, l1, 8670880, 7, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = Fn11261(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	k = 0
	bb = *(*int32)(unsafe.Add(a, _consts[55]))
	if k < bb {
		goto z
	}
f:
	Fn9584(m, l1, 8441441, 9, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto e
i:
	i = 1
	q = n - i
	if q != 0 {
		g = g + i
		h = h + i
		n = q
		goto h
	}
	j = f
	goto d
j:
	s = r
	goto k
l:
	u = t
	goto m
n:
	w = v
	goto o
p:
	y = x
	goto q
r:
	A = z
	goto s
t:
	C = B
	goto u
v:
	E = D
	goto w
x:
	G = F
	goto y
z:
	l = k
	H = k
A:
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	bd = Fn4159(m, bc+l, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	I = H + 1
	bf = *(*int32)(unsafe.Add(a, _consts[55]))
	if I < bf {
		l = l + 12
		H = I
		goto A
	}
	goto f
	goto f
}
func Fn5364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, bE, b, an, bF, w, bG, bH, ao, ap, bI, aq, x, bJ, bK, ar int32
	var as, bL, at, au, av, aw, ax, bM, q, d, bN, e, bO, bP, ay, bQ int32
	var bR, az, bS, aA, bT, aB, bU, s, aC, bV, aD, bW, aE, bX, y, aF int32
	var c, aG, n, j, o, k, bY, bZ, l, aH, aI, aJ, t, aK, z, A int32
	var aL, b0, aM, b1, aN, B, aO, C, b2, b3, aP, aQ, D, E, aR, b4 int32
	var aS, b5, aT, F, aU, G, b6, b7, b8, u, aV, aW, H, I, aX, b9 int32
	var aY, ca, aZ, J, a0, K, cb, cc, cd, ce, cf, a1, a2, a3, L, N int32
	var a4, cg, a5, ch, a6, O, a7, P, ci, cj, ck, Q, a8, a9, ba, R int32
	var S, bb, cl, bc, cm, bd, T, be, U, V, bf, bg, bh, W, X, bi int32
	var cn, bj, co, bk, Y, bl, Z, bm, cp, aa, ab, bn, bo, ac, ad, bp int32
	var cq, bq, cr, br, ae, bs, af, bt, f, g, h, i, bu, bv, ag, ah int32
	var ai, v, bw, bx, cs, ct, cu, cv, cw, cx, cy, cz, by, cA, bz, cB int32
	var bA, cC, bB, cD, cE, cF, bC, bD, aj, ak, al, am, cG, r int32
	p = 0
	bE = m.G0
	b = bE - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an&-2 != 2 {
		goto v
	}
	w = l0 + 48
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bG == 6 {
		goto w
	}
	ao = 1
	ap = Fn9547(m, w, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ap == 0 {
		bC = w
		bD = ao
		goto h
	}
	aq = ap
x:
	x = l0 - -64
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bJ == 6 {
		goto y
	}
	ar = 2
	as = Fn9547(m, x, ar)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if as == 0 {
		bC = x
		bD = ar
		goto h
	}
	at = as
z:
	au = 0
	if an == 2 {
		q = au
		goto i
	}
	av = l0 + 80
	aw = 7
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ax != aw {
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	q = bM
i:
	d = Fn5558(m, l1, aq)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = Fn5558(m, l1, at)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if l4 == 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = Fn5920(m, d+16, bP)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ay)
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = Fn5920(m, e+16, bQ)
	a = m.M
	if bR == base.I32_extend16_s(ay) {
		goto j
	}
	az = 0
	Fn8929(m, az, 2, 9288360, az)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA&64 != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = bT - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto d
	}
	if aA&128 != 0 {
		goto B
	}
	Fn9443(m, d)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
d:
	s = -1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC&64 != 0 {
		r = s
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = bV - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		r = s
		goto c
	}
	if aC&128 != 0 {
		goto C
	}
	Fn9443(m, e)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	r = s
c:
	m.G0 = b + 32
	return r
e:
	Fn9530(m, am, al, 0, ak, aj)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	r = -1
	goto c
v:
	Fn9529(m, 2, 3)
	a = m.M
	bF = m.ExcPending
	if bF == 0 {
		aj = p
		ak = 0
		al = p
		am = 1
		goto e
	}
a:
	return 0
h:
	aj = bC
	ak = 4
	al = bD
	am = 9
	goto e
w:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	aq = bH
	goto x
y:
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	at = bK
	goto z
A:
	if ax == 1 {
		q = au
		goto i
	}
	aj = av
	ak = aw
	al = 3
	am = 9
	goto e
j:
	if q == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if aE == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	y = 0
	aF = aE
	c = bX
	aG = y
	n = y
	j = y
	o = p
	k = p
D:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if bY&4 != 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	l = bZ
	aH = c + 24
F:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI == 0 {
		f = n
		g = j
		h = o
		i = k
		goto b
	}
	if l != 0 {
		goto G
	}
	if aI != 6 {
		f = n
		g = j
		h = o
		i = k
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if a8 != 3 {
		aa = Q
		ab = a8
		goto l
	}
	a9 = Q + 16
	ba = 9075498
	if a9 == ba {
		goto H
	}
	R = a9
	S = ba
	bb = 3
I:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[57]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+uint32(_consts[57]))))
	if bc == bd {
		goto J
	}
	U = bc - bd
m:
	if U == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bf != 3 {
		aa = V
		ab = bf
		goto l
	}
	bg = V + 16
	bh = 9015227
	if bg == bh {
		goto L
	}
	W = bg
	X = bh
	bi = 3
M:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+uint32(_consts[57]))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(co)+uint32(_consts[57]))))
	if bj == bk {
		goto N
	}
	Z = bj - bk
n:
	if Z == 0 {
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	cp = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	aa = bm
	ab = cp
l:
	if ab != 12 {
		f = n
		g = j
		h = o
		i = k
		goto b
	}
	bn = aa + 16
	bo = 9075489
	if bn == bo {
		goto P
	}
	ac = bn
	ad = bo
	bp = 12
Q:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+uint32(_consts[57]))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[57]))))
	if bq == br {
		goto R
	}
	af = bq - br
o:
	if af != 0 {
		goto S
	}
	bt = 1
T:
	f = n
	g = bt
	h = o
	i = k
b:
	bu = aF - 1
	if bu != 0 {
		aF = bu
		c = aH
		aG = l
		n = f
		j = g
		o = h
		k = i
		goto D
	}
	ag = f
	ah = g
	ai = h
	v = i
U:
	bw = 2
	if v != 0 {
		goto V
	}
	bx = 0
W:
	Fn5445(m, b+16, (ag+ai+ah+bw)&255+bx, 9052482, 3)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	Fn5484(m, b+16, d)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	Fn5484(m, b+16, e)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ai&1 != 0 {
		goto X
	}
Y:
	if ag&1 != 0 {
		goto Z
	}
aa:
	if ah&1 != 0 {
		goto ab
	}
ac:
	if v != 0 {
		goto ad
	}
ae:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if by&64 != 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = cA - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto f
	}
	if by&128 != 0 {
		goto af
	}
	Fn9443(m, d)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
f:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bA&64 != 0 {
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = cC - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto g
	}
	if bA&128 != 0 {
		goto ag
	}
	Fn9443(m, e)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
g:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = cF
	r = 0
	goto c
B:
	Fn28045(m, d)
	a = m.M
	goto d
C:
	Fn28045(m, e)
	a = m.M
	r = s
	goto c
k:
	bv = 0
	ag = bv
	ah = bv
	ai = p
	v = p
	goto U
E:
	l = aG
	aH = c + 16
	goto F
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aJ != 3 {
		u = aJ
		goto p
	}
	t = l + 16
	aK = 9075498
	if t == aK {
		goto ah
	}
	z = t
	A = aK
	aL = 3
ai:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[57]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+uint32(_consts[57]))))
	if aM == aN {
		goto aj
	}
	C = aM - aN
q:
	if C == 0 {
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aP != 3 {
		u = aP
		goto p
	}
	aQ = 9015227
	if t == aQ {
		goto al
	}
	D = t
	E = aQ
	aR = 3
am:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+uint32(_consts[57]))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+uint32(_consts[57]))))
	if aS == aT {
		goto an
	}
	G = aS - aT
r:
	if G == 0 {
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = b8
p:
	if u == 11 {
		goto ap
	}
	a1 = u
aq:
	if a1 != 12 {
		goto s
	}
	a2 = l + 16
	a3 = 9075489
	if a2 == a3 {
		goto ar
	}
	L = a2
	N = a3
	a4 = 12
as:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+uint32(_consts[57]))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[57]))))
	if a5 == a6 {
		goto at
	}
	P = a5 - a6
t:
	if P != 0 {
		goto s
	}
	ci = Fn11668(m, c)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	f = n
	g = ci
	h = o
	i = k
	goto b
ah:
	C = 0
	goto q
au:
	C = 0
	goto q
aj:
	B = 1
	aO = aL - B
	if aO != 0 {
		z = z + B
		A = A + B
		aL = aO
		goto ai
	}
	goto au
ak:
	b2 = Fn11668(m, c)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	f = b2
	g = j
	h = 0
	i = k
	goto b
al:
	G = 0
	goto r
av:
	G = 0
	goto r
an:
	F = 1
	aU = aR - F
	if aU != 0 {
		D = D + F
		E = E + F
		aR = aU
		goto am
	}
	goto av
ao:
	b6 = Fn11668(m, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	f = 0
	g = j
	h = b6
	i = k
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 16
	Fn8929(m, 0, 2, 9264235, b)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	f = n
	g = j
	h = o
	i = k
	goto b
ap:
	aV = l + 16
	aW = 9075477
	if aV == aW {
		goto aw
	}
	H = aV
	I = aW
	aX = 11
ax:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[57]))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[57]))))
	if aY == aZ {
		goto ay
	}
	K = aY - aZ
u:
	if K == 0 {
		goto az
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = cf
	goto aq
aw:
	K = 0
	goto u
aA:
	K = 0
	goto u
ay:
	J = 1
	a0 = aX - J
	if a0 != 0 {
		H = H + J
		I = I + J
		aX = a0
		goto ax
	}
	goto aA
az:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cb == 4 {
		goto aB
	}
	cd = Fn11642(m, c, 0)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	f = n
	g = j
	h = o
	i = cd
	goto b
aB:
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	f = n
	g = j
	h = o
	i = cc
	goto b
ar:
	P = 0
	goto t
aC:
	P = 0
	goto t
at:
	O = 1
	a7 = a4 - O
	if a7 != 0 {
		L = L + O
		N = N + O
		a4 = a7
		goto as
	}
	goto aC
H:
	U = 0
	goto m
aD:
	U = 0
	goto m
J:
	T = 1
	be = bb - T
	if be != 0 {
		R = R + T
		S = S + T
		bb = be
		goto I
	}
	goto aD
K:
	f = 1
	g = j
	h = 0
	i = k
	goto b
L:
	Z = 0
	goto n
aE:
	Z = 0
	goto n
N:
	Y = 1
	bl = bi - Y
	if bl != 0 {
		W = W + Y
		X = X + Y
		bi = bl
		goto M
	}
	goto aE
O:
	f = 0
	g = j
	h = 1
	i = k
	goto b
P:
	af = 0
	goto o
aF:
	af = 0
	goto o
R:
	ae = 1
	bs = bp - ae
	if bs != 0 {
		ac = ac + ae
		ad = ad + ae
		bp = bs
		goto Q
	}
	goto aF
S:
	bt = j
	goto T
V:
	bx = bw
	goto W
X:
	Fn5446(m, b+16, 9015227, 3)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	goto Y
Z:
	Fn5446(m, b+16, 9075498, 3)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	goto aa
ab:
	Fn5446(m, b+16, 9075489, 12)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto ac
ad:
	Fn5446(m, b+16, 9075477, 11)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	Fn5481(m, b+16, v)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto ae
af:
	Fn28045(m, d)
	a = m.M
	goto f
ag:
	Fn28045(m, e)
	a = m.M
	goto g
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aw, k, c, d, ax, p, q, J, K, ay, az, aA, aB, L, aC int32
	var aD, N, i, r, s, O, P, aE, aF, Q, f, R, S, aG, aH, T int32
	var aI, U, V, aJ, W, aK, aL, aM, aN, aO, aP, z, aQ, l, aR, X int32
	var aS, aT, Y, aU, aV, aW, aX, Z, aY, aZ, aa, ab, a0, a1, a2, a3 int32
	var t, u, a4, a5, ac, n, A, B, C, a6, D, a7, a8, ad, ae, a9 int32
	var ba, af, ag, E, ah, bb, bc, e, v, ai, bd, be, F, o, aj, w int32
	var g, ak, j, x, bf, bg, bh, h, al, am, an, bi, bj, bk, bl, G int32
	var ao, ap, aq, H, ar, as, bm, y, at, bn, au, av, bo, b int32
	I = 0
	aw = m.G0
	k = aw - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d == I {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 1 {
		goto h
	}
	aa = 0
	if base.B2i32(uint32(l2) <= uint32(d))&base.B2i32(aa < l2) == aa {
		goto i
	}
	a1 = Fn11264(m, l2)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l3))) = a1
	a3 = base.B2i32(uint32(int32(uint32(d)>>1)) < uint32(l2))
	t = d + 31
	u = int32(uint32(t)>>3) & 536870908
	if 262176 <= uint32(t) {
		goto j
	}
	ac = k - (u+15)&1073741808
	m.G0 = ac
	n = ac
k:
	if uint32(int32(uint32(d)>>1)) < uint32(l2) {
		goto l
	}
	A = l2
m:
	if u != 0 {
		goto n
	}
o:
	if A != 0 {
		goto p
	}
q:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn11270(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ai != 0 {
		goto r
	}
	y = v
	at = v
s:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bn + (y - at)
	au = 1
	if uint32(t) < 262176 {
		b = au
		goto a
	}
	av = au
t:
	Fn9443(m, n)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto b
	}
	b = av
a:
	m.G0 = k + 16
	return b
g:
	Fn9543(m, 1)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		b = 0
		goto a
	}
b:
	return 0
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(J-int32(uint32(J)>>1)) <= uint32(d) {
		goto c
	}
	K = 0
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, p, K, d-1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if aB != 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if L == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = 0
	i = aD
	r = N
	s = N
	O = L
	P = I
u:
	if aC&4 != 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Q = aF
	f = aE
	R = s
	S = i + 24
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aG != 0 {
		goto x
	}
	U = r
y:
	V = O - 1
	if V != 0 {
		i = S
		r = U
		s = R
		O = V
		P = f
		goto u
	}
c:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aJ&4 == 0 {
		goto d
	}
z:
	X = 0
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, p, X, aS-1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	if aV != 0 {
		b = X
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+Y<<4)+8)))
	if aX == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = Y
	b = 1
	goto a
v:
	Q = s
	f = P
	R = s + 1
	S = i + 16
	goto w
x:
	if r != az {
		U = r + 1
		goto y
	}
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l3))) = Q
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if aH&64 == 0 {
		T = 1
		aI = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = aI + T
		*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
		b = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	b = 1
	goto a
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l3))) = aZ
	b = 1
	goto a
B:
	Z = 1
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aY + Z
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 262
	b = Z
	goto a
d:
	W = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, p, W, aK-1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	if aO != 0 {
		b = W
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = aP + aM*24
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aQ == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if l == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aR&64 == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 6
	b = 1
	goto a
i:
	ab = 0
	Fn9538(m, 2, 9228807, ab)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	b = ab
	goto a
j:
	a4 = Fn9490(m, u)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	n = a4
	goto k
l:
	A = d - l2
	goto m
n:
	base.MemoryFill(m, n, int32(0), u)
	goto o
p:
	B = A
	C = 0
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	D = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, p, 0, d-1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	if a8 == 0 {
		goto D
	}
E:
	af = 0
	if 262176 <= uint32(t) {
		av = af
		goto t
	}
	b = af
	goto a
e:
	if E != 0 {
		B = E
		C = ah
		goto C
	}
	goto q
F:
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = int32(int64(ae) | int64(ag<<(uint(D)%32)))
	E = B - ag
	ah = 0
	goto e
D:
	ad = n + int32(uint32(D)>>3)&536870908
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if int32(uint32(ae)>>(uint(D)%32))&1 == 0 {
		goto F
	}
	if C < 50 {
		E = B
		ah = C + 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 50
	a9 = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn11878(m, a9, 8501934, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto E
r:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = 0
	o = F
	aj = ai
	w = v
	g = bd + v<<4
	ak = F
	j = be
	x = F
G:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bf&4 != 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	h = bg
	al = x
	am = bh
	an = j + 24
I:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if bi != 0 {
		goto J
	}
	aq = o
	H = w
	ar = g
K:
	as = aj - 1
	if as != 0 {
		o = aq
		aj = as
		w = H
		g = ar
		ak = h
		j = an
		x = al
		goto G
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = H
	at = bm
	goto s
H:
	h = ak
	al = x + 1
	am = x
	an = j + 16
	goto I
J:
	bj = *(*int32)(unsafe.Add(a, uint32(n+int32(uint32(o)>>3)&536870908)))
	if int32(uint32(bj)>>(uint(o)%32))&1 != a3 {
		goto L
	}
	ao = w
	ap = g
M:
	aq = o + 1
	H = ao
	ar = ap
	goto K
L:
	if h != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	G = 4
f:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = G
	ao = w + 1
	ap = g + 16
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if bk&64 != 0 {
		G = 6
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bl + 1
	G = 262
	goto f
}
func Fn9111(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var C, D, aT, b, Y, E, c, aU, aV, h, p, aW, Z, t, aa, ab int32
	var aX, aY, ac, ad, ae, af, q, u, F, ag, G, ah, H, ai, aZ, v int32
	var I, aj, ak, al, J, am, K, k, l, n, a0, L, N, a1, O, a2 int32
	var a3, P, an, ao, ap, r, w, x, aq, ar, a4, f, g, i, as, Q int32
	var at, R, au, av, aw, j, ax, y, ay, az, S, aA, T, a5, U, aB int32
	var o, aC, aD, V, aE, z, a6, s, W, aF, aG, d, e, aH, a7, aI int32
	var a8, aJ, a9, aK, ba, aL, bb, aM, bc, aN, bd, aO, be, X, aP, aQ int32
	var bf, A, aR int32
	var B, aS int64
	C = l0
	D = l4
	aT = m.G0
	b = aT - 16
	m.G0 = b
	Y = 318
	if Y <= l3 {
		goto g
	}
	E = l3
h:
	if C == 70 {
		goto i
	}
	p = Fn9112(m, l1, E+1, b+12, l5, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if 25 < uint32((Z|32-97)&255) {
		goto j
	}
	t = p
k:
	aa = Fn28022(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l7))) = aa
	ab = aa + 1
	if ab != 0 {
		goto l
	}
m:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(aX)
	aR = t
n:
	Fn28045(m, aR)
	a = m.M
	m.G0 = b + 16
	return l6
g:
	E = Y
	goto h
a:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if as != 0 {
		goto o
	}
	j = f
p:
	if C == 70 {
		A = j
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = ax - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if y != 0 {
		goto q
	}
	bf = 12331
	*(*uint16)(unsafe.Add(a, uint32(j)+1)) = uint16(bf)
	A = j + 3
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = A - l6
	aR = i
	goto n
j:
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(Z)
	ar = p + 1
	if l2 != 0 {
		goto d
	}
	if 0 < l3 {
		goto d
	}
	f = l6 + 1
	g = ar
	i = p
	goto a
r:
	af = h - 319
	if uint32(af) <= uint32(h) {
		goto s
	}
	q = 0
t:
	u = h - q
	F = u - 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	if u <= 0 {
		r = l6
		w = c
		goto e
	}
	ag = u & 3
	if ag != 0 {
		goto u
	}
	J = l6
	am = F
	K = c
v:
	if uint32(u) < 4 {
		r = J
		w = K
		goto e
	}
	k = J
	l = am - 4
	n = K
w:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a0)
	L = 3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + L
	N = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(n+N))))
	*(*uint8)(unsafe.Add(a, uint32(k+N))) = uint8(a1)
	O = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + O
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+O))))
	*(*uint8)(unsafe.Add(a, uint32(k+O))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + N
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n+L))))
	*(*uint8)(unsafe.Add(a, uint32(k+L))) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	P = 4
	an = k + P
	ao = n + P
	ap = l - P
	if ap != -5 {
		k = an
		l = ap
		n = ao
		goto w
	}
	r = an
	w = ao
e:
	if 320 <= uint32(h) {
		goto x
	}
	x = r
y:
	aq = 0
	if base.B2i32(l2 == aq)&base.B2i32(l3 <= aq) != 0 {
		f = x
		g = w
		i = c
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(D)
	f = x + 1
	g = w
	i = c
	goto a
f:
	aY = 48
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(aY)
	if 0 < l3 {
		goto z
	}
	if l2 == 0 {
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(l6)+1)) = uint8(D)
	f = l6 + 2
	g = c
	i = c
	goto a
i:
	c = Fn9112(m, l1, E, b+12, l5, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((aV|32-97)&255) < 26 {
		t = c
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		goto r
	}
	if base.F64_ne(l1, float64(0)) != 0 {
		goto f
	}
	if 0 < l3 {
		goto f
	}
	f = l6
	g = c
	i = c
	goto a
c:
	return 0
l:
	base.MemoryCopy(m, l6, t, ab)
	goto m
z:
	*(*uint8)(unsafe.Add(a, uint32(l6)+1)) = uint8(D)
	ac = l6 + 2
	if h < 0 {
		goto B
	}
	ae = ac
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	f = ae
	g = c
	i = c
	goto a
B:
	ad = 0 - h
	if ad != 0 {
		goto D
	}
E:
	ae = l6 - h + 2
	goto C
D:
	base.MemoryFill(m, ac, int32(48), ad)
	goto E
A:
	f = l6 + 1
	g = c
	i = c
	goto a
s:
	q = af
	goto t
u:
	G = l6
	ah = F
	H = c
	ai = ag
F:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aZ)
	v = 1
	I = ah - v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	aj = G + v
	ak = H + v
	al = ai - v
	if al != 0 {
		G = aj
		ah = I
		H = ak
		ai = al
		goto F
	}
	J = aj
	am = I
	K = ak
	goto v
x:
	if q != 0 {
		goto G
	}
H:
	x = r + q
	goto y
G:
	base.MemoryFill(m, r, int32(48), q)
	goto H
d:
	a4 = 46
	*(*uint8)(unsafe.Add(a, uint32(l6)+1)) = uint8(a4)
	f = l6 + 2
	g = ar
	i = p
	goto a
o:
	Q = f
	at = as
	R = g + 1
I:
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(at)
	au = 1
	av = Q + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aw != 0 {
		Q = av
		at = aw
		R = R + au
		goto I
	}
	j = av
	goto p
q:
	ay = y >> 31
	az = 0
	S = az
	aA = az
	T = 1
	B = base.I64_extend_i32_u(y ^ ay - ay)
J:
	aS = base.I64_div_u_s(B, int64(10))
	a5 = base.I32_wrap_i64(aS*246+B) + 48
	*(*uint8)(unsafe.Add(a, uint32(S+b+11))) = uint8(a5)
	U = 1
	aB = S - U
	o = aA + U
	if 9 < uint64(B) {
		S = aB
		aA = o
		T = T + U
		B = aS
		goto J
	}
	if ax <= 0 {
		goto K
	}
	aC = 43
L:
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(aC)
	aD = 2
	V = j + aD
	aE = b + aD - o
	if o&7 != 0 {
		goto M
	}
	W = V
	aF = o
	aG = aE + 10
N:
	if uint32(o-1) < 7 {
		A = W
		goto b
	}
	d = W
	e = aG
	aH = aF
O:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a7)
	aI = 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aI))))
	*(*uint8)(unsafe.Add(a, uint32(d+aI))) = uint8(a8)
	aJ = 2
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+aJ))))
	*(*uint8)(unsafe.Add(a, uint32(d+aJ))) = uint8(a9)
	aK = 3
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e+aK))))
	*(*uint8)(unsafe.Add(a, uint32(d+aK))) = uint8(ba)
	aL = 4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+aL))))
	*(*uint8)(unsafe.Add(a, uint32(d+aL))) = uint8(bb)
	aM = 5
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e+aM))))
	*(*uint8)(unsafe.Add(a, uint32(d+aM))) = uint8(bc)
	aN = 6
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(e+aN))))
	*(*uint8)(unsafe.Add(a, uint32(d+aN))) = uint8(bd)
	aO = 7
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+aO))))
	*(*uint8)(unsafe.Add(a, uint32(d+aO))) = uint8(be)
	X = 8
	aP = d + X
	aQ = aH - X
	if aQ != 0 {
		d = aP
		e = e + X
		aH = aQ
		goto O
	}
	A = aP
	goto b
K:
	aC = 45
	goto L
M:
	z = 0
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+2+aB+z+10))))
	*(*uint8)(unsafe.Add(a, uint32(V+z))) = uint8(a6)
	s = z + 1
	if T&7 != s {
		z = s
		goto P
	}
	W = V + s
	aF = o - s
	aG = aE + s + 10
	goto N
}
func Fn9238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var be, k, bf, bg, O, l, bh, am, j, P, bi, bj, bk, bl, bm, bn int32
	var t, bo, bp, bq, br, an, n, bs, u, ao, bt, ap, bu, aq, ar, as int32
	var v, Q, d, R, b, S, bv, bw, at, bx, au, e, T, av, U, aw int32
	var w, ax, ay, by, az, c, o, x, V, bz, y, aA, bA, bB, bC, aB int32
	var aC, aD, aE, z, A, W, X, aF, bD, bE, bF, bG, bH, Y, aG, f int32
	var Z, aH, aa, aI, B, aJ, aK, bI, aL, bJ, bK, ab, C, bL, bM, bN int32
	var bO, aM, aN, ac, aO, ad, aP, D, aQ, aR, bP, aS, aT, aU, bQ, bR int32
	var g, ae, aV, af, aW, E, aX, aY, bS, h, ag, aZ, ah, a0, F, a1 int32
	var a2, bT, bU, p, q, bV, r, ai, G, aj, bW, bX, bY, bZ, ak, H int32
	var a3, a4, a5, b0, I, a6, b1, b2, b3, b4, b5, J, a7, a8, a9, ba int32
	var b6, b7, bb, b8, b9, K, ca, s, bc, al, L, N, cb, cc, cd, ce int32
	var i int32
	var bd int64
	be = m.G0
	k = be - 16
	m.G0 = k
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bg != 0 {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	G = r - ai
	if l1 <= G {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if aj == 0 {
		goto r
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if uint32(bW) <= uint32(bX-r) {
		goto s
	}
	if ai < r {
		goto t
	}
	ak = G
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = ak
	H = ak
d:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a4 = a3 - H
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(a5) <= uint32(a4) {
		goto v
	}
	I = a3 + a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if b1&1 != 0 {
		goto w
	}
	b4 = Fn9505(m, a6, I)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	J = b4
x:
	if J == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = J
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	a8 = a7
	a9 = J
	ba = I - a7
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	bb = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, l0, a8+a9, ba)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if bb < 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = b9 + bb
	K = 0
e:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	if (ca^bf)&8 == 0 {
		i = K
		goto b
	}
	s = K
B:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bc == 0 {
		i = s
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	if al == 0 {
		i = s
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(al)))
	if L == 0 {
		i = s
		goto b
	}
	N = 0
	cb = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32))(m, al, 8, N, N, N, cb, cc, N)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	i = s
b:
	m.G0 = k + 16
	return i
p:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(k))) = bd
	l = Fn9502(m, O)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if l == 0 {
		goto C
	}
	if uint32(l1) < uint32(O) {
		goto D
	}
	am = O
E:
	j = k + 8
	P = k
F:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bi&8 != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if am <= bj-bk {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	t = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, bl)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if t < 0 {
		goto G
	}
	if t == 0 {
		goto g
	}
	an = 0
	n = Fn9149(m, l0, l, t, an, an)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if n != u {
		goto H
	}
I:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	ap = 2
	ar = int32(uint32(bt)>>(uint(ap)%32)) & ap
J:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as == 0 {
		goto K
	}
	Q = as
	R = j
	S = P
	v = Q
	d = R
	b = S
L:
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	at = m.T0[bw].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, v, d, b, 0, ar)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if at != 2 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if au != 0 {
		Q = au
		R = b
		S = d
		v = Q
		d = R
		b = S
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az == 0 {
		goto N
	}
	c = az
O:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if V == 0 {
		z = o
		A = x
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(bz) <= uint32(x-o) {
		z = o
		A = x
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if y < o {
		goto P
	}
	aB = o
	aC = x
	aD = y
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aE = aB - aD
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aE
	z = aE
	A = aC
h:
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(A-z) < uint32(W) {
		goto R
	}
	ab = z
	C = W
S:
	if C != 0 {
		goto T
	}
	aM = ab
	aN = 0
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = aM + aN
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac != 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP == 0 {
		D = ad
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ad
	D = ad
i:
	if D == 0 {
		goto W
	}
	aR = D
X:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ac
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	Fn9152(m, c)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	if aS != 0 {
		c = aS
		goto O
	}
	p = b
	q = d
c:
	if 0 < t {
		j = p
		P = q
		goto F
	}
f:
	Fn9443(m, l)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		i = 0
		goto b
	}
a:
	return 0
C:
	i = -1
	goto b
D:
	am = l1
	goto E
g:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bu&8 != 0 {
		goto Z
	}
	aq = 1
aa:
	ar = aq
	goto J
G:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if bp != bq {
		goto g
	}
	Fn9443(m, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	K = -1
	goto e
H:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	if u != 0 {
		goto ab
	}
	ao = j
ac:
	*(*int32)(unsafe.Add(a, uint32(ao))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	goto I
ab:
	ao = u
	goto ac
Z:
	aq = 2
	goto aa
j:
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	bR = bQ | 520
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(bR)
ad:
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	if g != 0 {
		goto ae
	}
af:
	h = *(*int32)(unsafe.Add(a, uint32(aT)))
	if h != 0 {
		goto ag
	}
	Fn9443(m, l)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	s = -1
	goto B
K:
	aT = P
	aU = j
	goto j
ah:
	aT = b
	aU = d
	goto j
M:
	switch at {
	case 0:
		goto ah
	case 1:
		goto k
	default:
	}
ai:
	p = d
	q = b
	goto c
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto ai
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if T != 0 {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aw == 0 {
		w = U
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = U
	w = U
l:
	if w == 0 {
		goto ak
	}
	ay = w
al:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = T
am:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	Fn9152(m, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
aj:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(T))) = av
	w = av
	goto l
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ax == 0 {
		goto am
	}
	ay = ax
	goto al
N:
	p = b
	q = d
	goto c
P:
	aA = o - y
	if aA != 0 {
		goto an
	}
ao:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aB = bC
	aC = bA
	aD = bB
	goto Q
an:
	base.MemoryCopy(m, V, V+y, aA)
	goto ao
R:
	X = W + A
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if bD&1 != 0 {
		goto ap
	}
	bG = Fn9505(m, aF, X)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	Y = bG
aq:
	if Y == 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = Y
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ab = bK
	C = bJ
	goto S
ap:
	bE = Fn9497(m, aF, X)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	Y = bE
	goto aq
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG == 0 {
		goto as
	}
	f = aG
at:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Z != 0 {
		goto au
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aI == 0 {
		B = aa
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa
	B = aa
m:
	if B == 0 {
		goto av
	}
	aK = B
aw:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = Z
ax:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	Fn9152(m, f)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	if aL != 0 {
		f = aL
		goto at
	}
	p = b
	q = d
	goto c
as:
	p = b
	q = d
	goto c
au:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	B = aH
	goto m
av:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aJ == 0 {
		goto ax
	}
	aK = aJ
	goto aw
T:
	if C != 0 {
		goto ay
	}
az:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = bN
	aN = bO
	goto U
ay:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, bL+ab, bM, C)
	goto az
V:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO
	D = aO
	goto i
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ == 0 {
		goto Y
	}
	aR = aQ
	goto X
ae:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae != 0 {
		goto aA
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aW == 0 {
		E = af
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = af
	E = af
n:
	if E == 0 {
		goto aB
	}
	aY = E
aC:
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ae
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	Fn9152(m, g)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto ad
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aV
	E = aV
	goto n
aB:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aX == 0 {
		goto aD
	}
	aY = aX
	goto aC
ag:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ag != 0 {
		goto aE
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a0 == 0 {
		F = ah
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ah
	F = ah
o:
	if F == 0 {
		goto aF
	}
	a2 = F
aG:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ag
aH:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	Fn9152(m, h)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto af
aE:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aZ
	F = aZ
	goto o
aF:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a1 == 0 {
		goto aH
	}
	a2 = a1
	goto aG
q:
	i = 0
	goto b
r:
	H = r
	goto d
s:
	H = r
	goto d
t:
	if G != 0 {
		goto aI
	}
aJ:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ak = bY - bZ
	goto u
aI:
	base.MemoryCopy(m, aj, aj+ai, G)
	goto aJ
v:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	a8 = H
	a9 = b0
	ba = a4
	goto z
w:
	b2 = Fn9497(m, a6, I)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	J = b2
	goto x
y:
	i = -1
	goto b
A:
	K = -1
	goto e
}
func Fn10468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, j, ak, k, al, am, b, c, o, an, w, ao, x, ap, aq, y int32
	var q, ar, z, as, A, at, au, B, C, av, D, aw, E, g, ax, ay int32
	var F, az, G, H, aA, I, aB, aC, J, K, h, aD, L, r, aE, N int32
	var aF, O, aG, aH, P, aI, aJ, aK, Q, p, aL, aM, l, aN, aO, aP int32
	var aQ, d, aR, n, aS, aT, aU, aV, e, R, aW, S, aX, T, aY, aZ int32
	var U, V, a0, W, a1, X, a2, a3, Y, Z, i, a4, aa, s, a5, ab int32
	var a6, a7, a8, ac, a9, ba, ad, bb, bc, bd, ae, t, be, bf, u, bg int32
	var af, bh, ag, bi, bj, bk, v, bl, ah, bm, ai, bn, bo, bp, f int32
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + aj
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if al != 6 {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if am != 6 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = C & av & 512
	if C&64 != 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw != 1 {
		goto f
	}
	E = o + q
	g = Fn9495(m, c, 1, E, 24)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = E
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = ay & -513
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = az + 1
	if G != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F | D
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = l0 + aA
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aB&64 != 0 {
		f = l1
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J == 0 {
		p = b
		goto d
	}
	f = l1
b:
	return f + 28
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aM == 6 {
		goto r
	}
	aP = Fn11655(m, k)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	d = aP
g:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aR == 6 {
		goto s
	}
	aU = Fn11655(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = aU
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if R == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if V == 0 {
		goto u
	}
	Z = R + V
	i = Fn9490(m, Z&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	aa = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto v
	}
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = a5 + 1
	if ab != 0 {
		goto x
	}
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = l0 + a8
	*(*int32)(unsafe.Add(a, uint32(ac))) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a6&a7&512 | 22
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a9&64 != 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = ba - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	Fn9443(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc&64 != 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = bd - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto c
	}
	t = e
j:
	Fn9443(m, t)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = l0 + bf
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if bg == 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bh - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	if ag != 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn11804(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
k:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if bl == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bm - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn11804(m, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
l:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bp
	goto b
d:
	Fn9443(m, p)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	f = l1
	goto b
n:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + an
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	ao = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao&64 != 0 {
		goto z
	}
	x = 262
A:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ap&64 != 0 {
		f = l1
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aq - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y == 0 {
		p = c
		goto d
	}
	f = l1
	goto b
z:
	x = 6
	goto A
o:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + ar
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as&64 != 0 {
		goto B
	}
	A = 262
C:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = A
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		f = l1
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	B = au - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		p = b
		goto d
	}
	f = l1
	goto b
B:
	A = 6
	goto C
f:
	K = o + q
	h = Fn9490(m, K&-8+24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	L = h + 16
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		goto D
	}
E:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = aE + 1
	if N != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D | 22
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + aF
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 262
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aG&64 != 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aH - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	Fn9443(m, c)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
m:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aJ&64 != 0 {
		f = l1
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = aK - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		f = l1
		goto b
	}
	p = b
	goto d
a:
	return 0
p:
	H = 16
	base.MemoryCopy(m, g+o+H, b+H, G)
	goto q
D:
	base.MemoryCopy(m, L, c+16, r)
	goto E
F:
	base.MemoryCopy(m, L+r, b+16, N)
	goto G
r:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aN&64 != 0 {
		d = l
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aO + 1
	d = l
	goto g
s:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if aS&64 != 0 {
		e = n
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto h
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + aW
	*(*int32)(unsafe.Add(a, uint32(S))) = e
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aX&64 != 0 {
		goto H
	}
	T = 262
I:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = T
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aY&64 != 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	U = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		t = d
		goto j
	}
	goto c
H:
	T = 6
	goto I
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = l0 + a0
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a1&64 != 0 {
		goto J
	}
	X = 262
K:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = X
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a2&64 != 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		t = e
		goto j
	}
	goto c
J:
	X = 6
	goto K
v:
	base.MemoryCopy(m, aa, d+16, s)
	goto w
x:
	base.MemoryCopy(m, aa+s, e+16, ab)
	goto y
}
func Fn10606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, aT, aU, p, x, T, U, V, W, X, Y, aV, aW, aX, aY, Z int32
	var d, aZ, a0, a1, k, a2, h, aa, a3, ab, a4, i, a5, ac, a6, a7 int32
	var ad, y, a8, z, a9, ba, c, ae, af, bb, A, bc, bd, ag, l, ah int32
	var ai, aj, B, ak, al, am, an, e, ao, g, ap, aq, ar, be, q, bf int32
	var f, as, bg, bh, r, s, bi, bj, C, bk, at, D, E, F, au, av int32
	var aw, G, ax, H, bl, I, J, ay, bm, az, K, aA, t, u, bn, aB int32
	var bo, bp, aC, L, aD, N, n, bq, br, aE, aF, bs, j, aG, aH, aI int32
	var bt, O, aJ, bu, v, bv, aK, bw, bx, by, bz, bA, bB, b, bC, bD int32
	var aL, aM, aN, bE, P, aO, bF, w, bG, aP, bH, bI, o, aQ, bJ, bK int32
	var Q, R, bL, aR, bM, bN, S, bO int32
	var bP, bQ, bR int64
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + aU
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if x == 8 {
		Z = p
		goto g
	}
	if x == 10 {
		goto q
	}
	X = p
	Y = x
r:
	if Y == 0 {
		goto s
	}
t:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9523(m, X, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aY)+8)) = 1
a:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = bN + 28
h:
	bO = m.G0
	m.G0 = bO + 32
	return S
p:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = a0 + a1&-2
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if aZ != a2 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 16 <= h {
		aE = h
		goto i
	}
	if 0 < h {
		goto u
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if q == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(bf)))
	if h != -1 {
		goto v
	}
	I = q
w:
	J = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(I)+12))
	az = *(*int32)(unsafe.Add(a, uint32(J+(ay|bm)<<2)))
	if az == -1 {
		goto x
	}
	K = az + J
	aA = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aA == f {
		N = K
		goto j
	}
	t = K
	u = aA
y:
	bn = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bn != ay {
		goto e
	}
	if u == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aB != bo {
		goto e
	}
	bp = Fn28009(m, u+16, f+16, aB)
	a = m.M
	if bp == 0 {
		N = t
		goto j
	}
e:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aC == -1 {
		goto z
	}
	L = aC + J
	aD = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if aD != f {
		t = L
		u = aD
		goto y
	}
	N = L
j:
	n = N
k:
	if n == 0 {
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = br - n - 2
	j = n
f:
	aG = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aG&65280 == 0 {
		v = j
		goto l
	}
	if aG&255 == 10 {
		goto A
	}
	O = j
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	bu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bu + 1
	v = O
l:
	bP = *(*int64)(unsafe.Add(a, uint32(v)))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = l0 + bv
	bw = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bw
	*(*int64)(unsafe.Add(a, uint32(aK))) = bP
	S = l1 + 28
	goto h
q:
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	U = 8
	V = T + U
	W = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if W == U {
		Z = V
		goto g
	}
	X = V
	Y = W
	goto r
s:
	Fn10099(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		goto t
	}
c:
	return 0
b:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	b = m.T0[bB].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, d, by, 0, k, l0+bz)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != l0+bD {
		goto C
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bI != 10 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if aQ == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ - 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if aR&65280 == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bM + 1
	goto a
i:
	aF = aE + d
	bs = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if bs == 0 {
		goto b
	}
	j = aF
	goto f
u:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if h&2 != 0 {
		be = *(*int32)(unsafe.Add(a, uint32(aa)))
		aE = be
		goto i
	}
	if h&8 == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + ab
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	ac = a5 + 3
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a6 != ab {
		goto E
	}
	ad = ac
F:
	y = ad << 4
	a8 = *(*int32)(unsafe.Add(a, _consts[59]))
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(a8-z) < uint32(y) {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = y + z
	c = z
	ae = 2097928
H:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + bb
	A = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if A&1 != 0 {
		goto I
	}
	ag = A
J:
	*(*int32)(unsafe.Add(a, _consts[61])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	l = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if l == 0 {
		goto m
	}
	ah = c + 48
	ai = l & 7
	if ai == 0 {
		goto K
	}
	aj = ai
	B = ah
L:
	*(*int32)(unsafe.Add(a, uint32(B+8))) = 0
	ak = B + 16
	al = aj - 1
	if al != 0 {
		aj = al
		B = ak
		goto L
	}
	am = ak
	an = l & -8
M:
	if uint32(l) < 8 {
		goto m
	}
	e = am
	ao = an
N:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e+120))) = g
	*(*int32)(unsafe.Add(a, uint32(e+104))) = g
	*(*int32)(unsafe.Add(a, uint32(e+88))) = g
	*(*int32)(unsafe.Add(a, uint32(e+72))) = g
	*(*int32)(unsafe.Add(a, uint32(e+56))) = g
	*(*int32)(unsafe.Add(a, uint32(e+40))) = g
	*(*int32)(unsafe.Add(a, uint32(e+24))) = g
	ap = 8
	*(*int32)(unsafe.Add(a, uint32(e+ap))) = g
	aq = ao - ap
	if aq != 0 {
		e = e + 128
		ao = aq
		goto N
	}
m:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	S = ar | 1
	goto h
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+60))
	ad = a7 + ac
	goto F
G:
	a9 = Fn10060(m, y)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	c = a9
	ae = 2360072
	goto H
I:
	bc = *(*int32)(unsafe.Add(a, _consts[62]))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+A)))
	ag = bd
	goto J
K:
	am = ah
	an = l
	goto M
v:
	as = -2 - h
	bg = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(bg*24) <= uint32(as) {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = bh + as
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if s == f {
		j = r
		goto f
	}
	if s == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bi != bj {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if C != bk {
		goto d
	}
	at = 16
	D = 0
	if C == D {
		H = D
		goto n
	}
	E = s + at
	F = f + at
	au = C
O:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if av == aw {
		goto P
	}
	H = av - aw
n:
	if H == 0 {
		j = r
		goto f
	}
d:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = -1
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = bl
	goto w
P:
	G = 1
	ax = au - G
	if ax != 0 {
		E = E + G
		F = F + G
		au = ax
		goto O
	}
	H = D
	goto n
x:
	n = 0
	goto k
z:
	n = 0
	goto k
A:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = aH + 8
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+17)))
	if bt == 0 {
		v = aI
		goto l
	}
	O = aI
	goto B
C:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL&65280 == 0 {
		w = b
		goto o
	}
	if aL&255 == 10 {
		goto Q
	}
	P = b
R:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	bF = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bF + 1
	w = P
o:
	bQ = *(*int64)(unsafe.Add(a, uint32(w)))
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aP = l0 + bG
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(aP))) = bQ
	goto a
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = aM + 8
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+17)))
	if bE == 0 {
		w = aN
		goto o
	}
	P = aN
	goto R
D:
	bR = *(*int64)(unsafe.Add(a, uint32(o)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	Fn9486(m, o)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn11308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, S, T, U, V, f, W, X, Y, Z, aa, c, ab int32
	var ac, ad, ae, af, ag, ah, i, ai, aj, q, ak, al, am, d, an, ao int32
	var ap, aq, r, s, t, j, u, ar, v, as, w, x, k, at, au, y int32
	var av, aw, ax, z, A, B, g, ay, C, az, aA, aB, D, E, aC, aD int32
	var aE, aF, F, G, H, I, J, l, K, L, N, O, P, aG, aH, aI int32
	var aJ, Q, R, h int32
	var e int64
	_, _, _, _ = U, X, Z, aw
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n != -2147483648 {
		goto g
	}
	b = 0
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o&4 != 0 {
		goto i
	}
	if o&8 != 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(as|b)<<2)))
	if w != -1 {
		goto k
	}
l:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(av) < uint32(ar) {
		goto b
	}
	aw = Fn11295(m, l0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = z * 24
	g = A + B
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = (ay | b) << 2
	az = *(*int32)(unsafe.Add(a, uint32(A+C)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aA+C))) = B
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aB <= b {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aC + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	Q = aD
	R = aE
	h = g
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	return h
g:
	b = n
	goto h
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = b << 4
	H = F + G
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(I) < uint32(b) {
		goto p
	}
d:
	O = 1
	P = b + O
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aG + O
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aJ
	Q = aH
	R = aI
	h = H
	goto o
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b) < uint32(p) {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(f) {
		goto c
	}
	if uint32(f) <= uint32(int32(uint32(b)>>1)) {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(W) <= uint32(int32(uint32(f)>>1)) {
		goto e
	}
	X = Fn11267(m, l0, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+b<<4)+8)))
	if T != 0 {
		goto r
	}
	U = Fn11274(m, l0, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	return 0
a:
	return 0
e:
	if uint32(f) <= uint32(p) {
		goto s
	}
t:
	Z = Fn11274(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f << 1
	goto t
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b) < uint32(c) {
		goto u
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ak&128 != 0 {
		goto v
	}
	if c == 8 {
		goto w
	}
	ap = Fn9490(m, c<<5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	r = ap
x:
	s = 0
	t = s - c<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	j = c << 3
	u = r + j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u
	if j == s {
		goto b
	}
	base.MemoryFill(m, u+t<<2, int32(255), j)
	goto b
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ab&128 != 0 {
		goto y
	}
	if c == 8 {
		goto z
	}
	ag = Fn9490(m, c<<4|8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = ag
f:
	ai = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = i - aj<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(q-8))) = -1
	goto c
y:
	ac = Fn9441(m, c<<4|8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	i = ac
	goto f
z:
	ae = Fn9474(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	i = ae
	goto f
v:
	al = Fn9441(m, c<<5)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	r = al
	goto x
w:
	d = Fn9477(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	ao = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ao)
	e = -1
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d - -64
	goto b
k:
	x = w
A:
	k = x + v
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if at != b {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if au == 0 {
		return 0
	}
B:
	y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if y != -1 {
		x = y
		goto A
	}
	goto l
m:
	D = b + 1
	if D < b {
		goto C
	}
	E = D
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = E
	goto n
C:
	E = 2147483647
	goto D
p:
	J = I << 4
	l = F + J + 8
	K = G - J
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	L = 16
	N = K - L
	if N != 0 {
		l = l + L
		K = N
		goto E
	}
	goto d
	goto d
}
func Fn11751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, a0, b, a1, j, U, k, a2, l, a3, a4, V, a5, W, X, Y int32
	var a6, n, Z, o, a7, p, a8, a9, aa, ba, ab, ac, ad, bb, q, ae int32
	var r, bc, s, bd, be, af, bf, ag, ah, ai, aj, bg, bh, bi, bj, bk int32
	var ak, t, al, e, u, am, an, bl, v, bm, bn, f, ao, w, ap, aq int32
	var bo, x, g, y, ar, z, bp, A, bq, br, as, bs, at, au, av, bt int32
	var B, bu, C, bv, D, bw, bx, by, E, aw, bz, bA, F, ax, ay, bB int32
	var c, bC, az, G, bD, H, bE, bF, aA, bG, aB, aC, I, aD, bH, bI int32
	var aE, bJ, aF, aG, J, bK, K, bL, bM, bN, aH, L, bO, bP, aI, bQ int32
	var aJ, bR, aK, h, N, aL, O, bS, P, bT, bU, aM, bV, i, aN, aO int32
	var aP, aQ, d, bW, bX, bY, aR, bZ, aS, aT, b0, aU, b1, aV, Q, R int32
	var b2, b3, b4, aW, b5, aX, aY, aZ, b6, S int32
	var b7 float64
	_, _, _, _, _, _, _, _, _, _ = a3, a8, bd, bq, bw, bE, bL, bT, bX, b3
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if uint32(T) <= 6 {
		goto d
	}
	aI = -1
	if T != 8 {
		S = aI
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bQ)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+19)))
	if bR&16 == 0 {
		S = aI
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	h = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		goto e
	}
	P = h
f:
	bT = Fn11745(m, l0, P, 0)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	bV = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	i = P
	aN = bV
	aO = aM
g:
	if h != 0 {
		goto h
	}
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = i
	d = i + 2
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bW) <= uint32(d) {
		goto j
	}
	aS = aQ
	aT = i
k:
	b0 = 14906
	*(*uint16)(unsafe.Add(a, uint32(aT+aS)+16)) = uint16(b0)
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	R = Q + d
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b2) <= uint32(R) {
		goto l
	}
	aX = d
	aY = aU
m:
	if Q != 0 {
		goto n
	}
o:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = R
p:
	S = 0
c:
	return S
d:
	a0 = m.G0
	b = a0 - 32
	m.G0 = b
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch a1 - 2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	default:
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = U + 4
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(k) < uint32(a2) {
		W = U
		X = j
		Y = k
		goto w
	}
	l = k
x:
	a3 = Fn11745(m, l0, l, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = a5
	X = V
	Y = l
w:
	*(*int32)(unsafe.Add(a, uint32(W+X)+16)) = 1280070990
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = Y
b:
	m.G0 = b + 32
	goto p
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bu + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(C) < uint32(bv) {
		E = C
		aw = B
		goto z
	}
	D = C
A:
	bw = Fn11745(m, l0, D, 0)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D
	aw = by
z:
	bz = 39
	*(*uint8)(unsafe.Add(a, uint32(E+aw+15))) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(l2) < uint32(ax) {
		goto B
	}
	ay = ax
C:
	Fn11747(m, l0, F+16, ay)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(l2) < uint32(bC) {
		goto D
	}
	if c == 0 {
		goto E
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = c
	aG = bJ
F:
	J = aG + 1
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(J) < uint32(bK) {
		aH = aF
		L = J
		goto G
	}
	K = J
H:
	bL = Fn11745(m, l0, K, 0)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = bN
	L = K
G:
	bO = 39
	*(*uint8)(unsafe.Add(a, uint32(aH+L+15))) = uint8(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = L
	goto b
s:
	ak = b + 31
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t < 0 {
		goto I
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(bn)
	f = t
	ao = ak
J:
	w = ao - 1
	ap = 10
	aq = base.I32_div_u_s(f, ap)
	bo = f - aq*ap | 48
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(bo)
	if 9 < uint32(f) {
		f = aq
		ao = w
		goto J
	}
	x = w
K:
	g = ak - x
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto L
	}
	A = g
M:
	bq = Fn11745(m, l0, A, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	bs = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = A
	au = as
	av = bs
N:
	if g != 0 {
		goto O
	}
P:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = at
	goto b
t:
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn11748(m, l0, b7, bj, 1)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto b
q:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = ae + 5
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(r) < uint32(bc) {
		ag = ae
		ah = q
		ai = r
		goto R
	}
	s = r
S:
	bd = Fn11745(m, l0, s, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = bf
	ah = af
	ai = s
R:
	aj = ag + ah
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(aj)+20)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ai
	goto b
r:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto T
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Z + 4
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(a7) {
		ab = Z
		ac = n
		ad = o
		goto U
	}
	p = o
V:
	a8 = Fn11745(m, l0, p, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = ba
	ac = aa
	ad = p
U:
	*(*int32)(unsafe.Add(a, uint32(ab+ac)+16)) = 1702195828
	bb = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = ad
	goto b
v:
	l = 4
	goto x
a:
	return 0
T:
	p = 4
	goto V
Q:
	s = 5
	goto S
I:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(al)
	e = al - t
	u = b + 30
W:
	am = 10
	an = base.I32_div_u_s(e, am)
	bl = e - an*am | 48
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(bl)
	v = u - 1
	if 9 < uint32(e) {
		e = an
		u = v
		goto W
	}
	bm = 45
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bm)
	x = v
	goto K
L:
	ar = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = ar + g
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(z) < uint32(bp) {
		at = z
		au = y
		av = ar
		goto N
	}
	A = z
	goto M
O:
	base.MemoryCopy(m, au+av+16, x, g)
	goto P
y:
	D = 1
	goto A
B:
	ay = l2
	goto C
D:
	if c == 0 {
		goto X
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = az + 3
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(G) < uint32(bD) {
		aB = az
		aC = c
		I = G
		goto Y
	}
	H = G
Z:
	bE = Fn11745(m, l0, H, 0)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aB = bG
	aC = aA
	I = H
Y:
	aD = aB + aC
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(aD)+18)) = uint8(bH)
	bI = int32(*(*uint16)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(aD)+16)) = uint16(bI)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = I
	aF = aE
	aG = I
	goto F
X:
	H = 3
	goto Z
E:
	K = 1
	goto H
e:
	aL = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = aL + h
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(O) < uint32(bS) {
		i = O
		aN = aL
		aO = N
		goto g
	}
	P = O
	goto f
h:
	aP = 16
	base.MemoryCopy(m, aN+aO+aP, aK+aP, h)
	goto i
j:
	bX = Fn11745(m, l0, d, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aS = aR
	aT = bZ
	goto k
l:
	b3 = Fn11745(m, l0, R, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = b5
	aY = aW
	goto m
n:
	aZ = 16
	base.MemoryCopy(m, aX+aY+aZ, aV+aZ, Q)
	goto o
}
func Fn12381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, aE, d, aF, aG, i, aH, R, s, aI, aJ, S, aK, aL, aM, aN int32
	var T, aO, aP, t, j, u, aQ, aR, aS, U, v, aT, aU, aV, aW, aX int32
	var V, w, e, c, W, X, F, Y, k, Z, l, aa, x, ab, aY, ac int32
	var aZ, y, z, a0, ad, A, ae, af, G, a1, ag, ah, a2, a3, a4, ai int32
	var H, a5, a6, a7, a8, aj, a9, g, I, ba, f, bb, ak, J, bc, B int32
	var K, bd, L, al, be, am, an, bf, ao, ap, N, aq, bg, ar, bh, n int32
	var as, bi, at, bj, bk, bl, C, au, av, bm, aw, ax, O, ay, bn, D int32
	var o, az, bo, h, p, P, bp, E, Q, bq, br, aA, bs, bt, aB, bu int32
	var bv, q, aC, bw, bx, aD, by, bz, b int32
	var bA int64
	_ = a0
	r = 0
	aE = m.G0
	d = aE - 32
	m.G0 = d
	if l1 == r {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aF != aG {
		goto f
	}
	b = r
a:
	m.G0 = d + 32
	return b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if i <= aH {
		goto m
	}
n:
	if l1 != 0 {
		goto o
	}
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	u = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if u == 2147483647 {
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+u*20)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aR == aS {
		goto q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if aU&32 == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aX = *(*int32)(unsafe.Add(a, uint32(aW+u<<3)+4))
	if aV != aX {
		goto c
	}
	b = 0
	goto a
g:
	Fn12391(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	b = -1
	goto a
d:
	Fn12391(m, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	goto g
m:
	if i <= 0 {
		goto r
	}
	if 89478485 < uint32(i) {
		goto d
	}
	R = 1
	s = int32(uint32(i+R)>>(uint(R)%32)) + i
s:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	aJ = *(*int32)(unsafe.Add(a, _consts[68]))
	S = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, aI, s<<3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if S == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = S
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, _consts[68]))
	T = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, aM, s*20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if T == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = s
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(aP))) = T
	goto n
r:
	s = 16
	goto s
b:
	return 0
e:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	E = bp + h<<3
	if l1 == 0 {
		goto t
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = bt + h*20
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = aB
	aC = bv
u:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = P
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bx
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = h + aD
	b = aD
	goto a
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	c = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if c == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = w & (c - 1)
	F = W + X<<3
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if Y != 0 {
		goto w
	}
	af = F
	G = r
x:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = 1
	if uint32(int32(uint32(c)>>(uint(ag)%32))) < uint32(a1+ag) {
		goto y
	}
	if G != 0 {
		goto z
	}
	ah = af
A:
	D = ah
	o = e
i:
	*(*int32)(unsafe.Add(a, uint32(D))) = w
	az = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bo + 1
	h = az
	p = o
	P = 2147483647
	goto e
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		goto v
	}
	goto p
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	h = V
	p = j
	P = u
	goto e
q:
	if l3 != 0 {
		goto B
	}
	U = 8527647
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	v = 0
	Fn12393(m, l0, 1, 42, 3, U, v, v, v, 9325287, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	b = v
	goto a
B:
	b = 0
	goto a
h:
	if c != 0 {
		goto C
	}
	g = 16
D:
	I = g << 3
	ba = *(*int32)(unsafe.Add(a, _consts[69]))
	f = m.T0[ba].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	if I != 0 {
		goto E
	}
F:
	ak = g - 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bc != 0 {
		goto G
	}
	at = J
H:
	bj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bk = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bk].(func(*base.Module, int32))(m, bj)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	au = w & ak
	av = f + au<<3
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if bm == 0 {
		D = av
		o = C
		goto i
	}
	aw = au
I:
	ax = aw + 1
	if ax != g {
		goto J
	}
	O = 0
K:
	ay = f + O<<3
	bn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bn != 0 {
		aw = O
		goto I
	}
	D = ay
	o = C
	goto i
y:
	if 0 <= c {
		goto h
	}
	Fn12391(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	b = -1
	goto a
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+x*20)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if a3 == a4 {
		goto M
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+361)))
	if a6&32 == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if a7 != a8 {
		goto j
	}
	b = 0
	goto a
w:
	k = F
	Z = X
	l = r
	aa = Y
N:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x == 2147483647 {
		goto O
	}
	if aa != w {
		y = l
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	ac = aY + x<<3
	aZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aZ == t {
		goto L
	}
	y = l
k:
	z = Z + 1
	a0 = base.B2i32(z == c)
	if z == c {
		goto P
	}
	ad = z
Q:
	if z == c {
		goto R
	}
	A = k + 8
S:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae != 0 {
		k = A
		Z = ad
		l = y
		aa = ae
		goto N
	}
	af = A
	G = y
	goto x
O:
	if l != 0 {
		goto T
	}
	ab = k
U:
	y = ab
	goto k
T:
	ab = l
	goto U
P:
	ad = 0
	goto Q
R:
	A = W
	goto S
z:
	ah = G
	goto A
M:
	if l3 != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
	ai = 8527647
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	H = 0
	Fn12393(m, l0, 1, 42, 3, ai, t, H, H, 9325230, d+16)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	b = H
	goto a
V:
	b = 0
	goto a
j:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aj
	h = aj
	p = e
	P = x
	goto e
C:
	g = c << 1
	goto D
E:
	base.MemoryFill(m, f, int32(0), I)
	goto F
G:
	B = J
	K = 0
W:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	L = bd + K<<3
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al == 0 {
		n = B
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if be == 2147483647 {
		n = B
		goto l
	}
	am = al & ak
	an = f + am<<3
	bf = *(*int32)(unsafe.Add(a, uint32(an)))
	if bf != 0 {
		goto X
	}
	ar = an
Y:
	bA = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = bA
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	n = bh
l:
	as = K + 1
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(as) < uint32(bi) {
		B = n
		K = as
		goto W
	}
	at = n
	goto H
X:
	ao = am
Z:
	ap = ao + 1
	if ap != g {
		goto aa
	}
	N = 0
ab:
	aq = f + N<<3
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bg != 0 {
		ao = N
		goto Z
	}
	ar = aq
	goto Y
aa:
	N = ap
	goto ab
J:
	O = ax
	goto K
t:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = Q
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	aA = br + h*20
	*(*int32)(unsafe.Add(a, uint32(aA))) = Q
	q = aA
	aC = Q
	goto u
}
func Fn12638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, a8, b, i, a9, f, G, ba, aj, ak, u, bb, bc, v, bd, al int32
	var am, w, be, bf, an, l, ao, n, ap, aq, bg, ar, bh, x, e, j int32
	var bi, bj, H, I, J, as, bk, at, o, y, bl, bm, K, L, N, au int32
	var bn, av, p, aw, g, bo, z, ax, O, P, Q, bp, ay, az, R, aA int32
	var S, T, U, V, aB, bq, aC, q, W, br, A, aD, X, Y, Z, bs int32
	var aE, aF, aa, aG, ab, bt, ac, ad, ae, aH, bu, aI, r, aJ, k, bv int32
	var bw, aK, aL, aM, s, aN, aO, bx, by, aP, aQ, B, bz, bA, aR, aS int32
	var bB, bC, aT, aU, C, bD, bE, c, h, bF, aV, t, bG, aW, af, bH int32
	var bI, ag, bJ, bK, bL, bM, bN, bO, bP, aX, bQ, bR, bS, aY, bT, bU int32
	var bV, bW, D, aZ, ah, bX, a0, bY, bZ, a1, a2, a3, a4, b0, b1, a5 int32
	var b2, b3, b4, a6, b5, b6, b7, b8, b9, E, a7, ca, cb, cc, F, d int32
	_, _, _, _, _, _, _ = bb, be, bv, bz, bD, bY, ca
	ai = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	if l0 == ai {
		goto w
	}
	i = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if a9 <= 0 {
		c = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		c = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == 0 {
		c = i
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)+36))
	switch ba {
	case 0:
		goto x
	case 1:
		goto y
	default:
		c = i
	case 3:
		goto z
	case 4:
		goto A
	}
b:
	h = Fn12639(m, l0, l1, l2, b+92)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if aV < t {
		goto B
	}
	if t <= 0 {
		goto C
	}
	if 178956970 < uint32(t) {
		goto D
	}
	aW = 1
	af = int32(uint32(t+aW)>>(uint(aW)%32)) + t
E:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bI = *(*int32)(unsafe.Add(a, _consts[68]))
	ag = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, bH, af*12)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if ag != 0 {
		goto F
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bK&2 == 0 {
		goto G
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = c
c:
	m.G0 = b + 96
	return d
w:
	d = ai
	goto c
g:
	c = 1
	goto b
A:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aR == 0 {
		c = i
		goto b
	}
	aS = Fn12843(m, aR, l3, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if aS == -5 {
		goto H
	}
	if 0 <= aS {
		c = i
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	bD = Fn12600(m, l0, aT, 504, 2, aU, l3, C, C, 9313343, b+32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	c = C
	goto b
z:
	v = *(*int32)(unsafe.Add(a, uint32(G)+40))
	if v != 0 {
		goto I
	}
	aK = b + 92
	aL = 0
	if l3 == aL {
		goto h
	}
	if aK == 0 {
		goto h
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aM == 58 {
		goto h
	}
	s = aL
	aN = aM
J:
	aO = aN & 255
	if aO == 0 {
		goto r
	}
	if aO != 58 {
		goto K
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l3+s+1))))
	if by == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = s
i:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	bz = Fn12600(m, l0, aP, 515, 2, l3, aQ, B, B, 9317792, b+48)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c = B
	goto b
y:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	u = 0
	bb = Fn12600(m, l0, aj, 528, 2, ak, u, u, u, 9305196, b+16)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = u
	goto b
x:
	c = 0
	goto b
a:
	return 0
I:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if bd == 1 {
		goto L
	}
	an = b + 92
	l = 0
	if l3 == l {
		x = l
		goto j
	}
	if an == 0 {
		x = l
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if ao == 58 {
		x = l
		goto j
	}
	n = l
	ap = ao
M:
	aq = ap & 255
	if aq == 0 {
		goto s
	}
	if aq != 58 {
		goto N
	}
	ar = l3 + n + 1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bh == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = n
	e = ar
O:
	if e == 0 {
		goto P
	}
	g = v
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	switch bo - 2 {
	case 0:
		goto R
	default:
	case 2:
		goto S
	}
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bv = Fn12600(m, l0, k, 519, 2, k, k, k, k, 9324543, b+80)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto i
L:
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	w = 0
	be = Fn12600(m, l0, al, 529, 2, am, w, w, w, 9309014, b - -64)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	c = w
	goto b
j:
	e = x
	goto O
s:
	x = 0
	goto j
N:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(n+(l3+1)))))
	n = n + 1
	ap = bg
	goto M
P:
	j = v
T:
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bi - 2 {
	case 0:
		goto U
	default:
		goto e
	case 2:
		goto V
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aw != 0 {
		j = aw
		goto T
	}
	goto i
V:
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if y == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	switch bl - 1 {
	case 0:
		goto f
	case 1:
		goto W
	default:
		goto e
	}
U:
	bj = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if bj != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if H == l3 {
		goto X
	}
	if H == 0 {
		goto Y
	}
	if l3 == 0 {
		goto Z
	}
	I = H
	J = l3
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if as != bk {
		goto ab
	}
	at = 1
	if as != 0 {
		I = I + at
		J = J + at
		goto aa
	}
	o = 1
k:
	if o == 0 {
		goto f
	}
	goto g
X:
	o = 1
	goto k
Y:
	o = 0
	goto k
Z:
	o = 0
	goto k
ab:
	o = 0
	goto k
W:
	bm = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bm != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if K == l3 {
		goto ac
	}
	if K == 0 {
		goto ad
	}
	if l3 == 0 {
		goto ae
	}
	L = K
	N = l3
af:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if au != bn {
		goto ag
	}
	av = 1
	if au != 0 {
		L = L + av
		N = N + av
		goto af
	}
	p = 1
l:
	if p != 0 {
		goto g
	}
	goto f
ac:
	p = 1
	goto l
ad:
	p = 0
	goto l
ae:
	p = 0
	goto l
ag:
	p = 0
	goto l
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aJ != 0 {
		g = aJ
		goto Q
	}
	goto i
S:
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(W)))
	switch br - 1 {
	case 0:
		goto d
	case 1:
		goto ah
	default:
		goto e
	}
R:
	z = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if z == l3 {
		goto p
	}
	if ax <= 0 {
		goto p
	}
	if z == 0 {
		goto ai
	}
	if l3 == 0 {
		goto aj
	}
	O = z
	P = l3
	Q = ax - 1
ak:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	az = bp - ay
	if az != 0 {
		aA = az
		goto al
	}
	if Q == 0 {
		goto p
	}
	R = 1
	if ay != 0 {
		O = O + R
		P = P + R
		Q = Q - R
		goto ak
	}
p:
	aA = 0
al:
	S = aA
t:
	if S != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if T == e {
		goto am
	}
	if T == 0 {
		goto an
	}
	if e == 0 {
		goto ao
	}
	U = T
	V = e
ap:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aB != bq {
		goto aq
	}
	aC = 1
	if aB != 0 {
		U = U + aC
		V = V + aC
		goto ap
	}
	q = 1
m:
	if q == 0 {
		goto d
	}
	goto g
ai:
	S = -1
	goto t
aj:
	S = 1
	goto t
am:
	q = 1
	goto m
an:
	q = 0
	goto m
ao:
	q = 0
	goto m
aq:
	q = 0
	goto m
ah:
	A = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if A == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == l3 {
		goto q
	}
	if aD <= 0 {
		goto q
	}
	if A == 0 {
		goto ar
	}
	if l3 == 0 {
		goto as
	}
	X = A
	Y = l3
	Z = aD - 1
at:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aF = bs - aE
	if aF != 0 {
		aG = aF
		goto au
	}
	if Z == 0 {
		goto q
	}
	aa = 1
	if aE != 0 {
		X = X + aa
		Y = Y + aa
		Z = Z - aa
		goto at
	}
q:
	aG = 0
au:
	ab = aG
u:
	if ab != 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if ac == e {
		goto av
	}
	if ac == 0 {
		goto aw
	}
	if e == 0 {
		goto ax
	}
	ad = ac
	ae = e
ay:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aH != bu {
		goto az
	}
	aI = 1
	if aH != 0 {
		ad = ad + aI
		ae = ae + aI
		goto ay
	}
	r = 1
n:
	if r != 0 {
		goto g
	}
	goto d
ar:
	ab = -1
	goto u
as:
	ab = 1
	goto u
av:
	r = 1
	goto n
aw:
	r = 0
	goto n
ax:
	r = 0
	goto n
az:
	r = 0
	goto n
h:
	goto i
r:
	goto h
K:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(s+(l3+1)))))
	s = s + 1
	aN = bx
	goto J
H:
	Fn12597(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	d = 0
	goto c
v:
	ah = aZ + D*12
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ah))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ah
	if h == 0 {
		F = D
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bX != 4 {
		F = D
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if a0 == 0 {
		goto aA
	}
	a2 = a0
aB:
	a3 = 0
	a4 = Fn12841(m, a2, a3, a3)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b1+a5*12)+8)) = a4
	if a4 != 0 {
		F = a5
		goto o
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if b2&2 != 0 {
		goto aC
	}
	a6 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, a6, b5, b6, 23, a6)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	d = c
	goto c
B:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = aV
	aZ = bG
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ag
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	D = bW
	aZ = ag
	goto v
G:
	aY = 0
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, aY, bT, bU, 23, aY)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d = c
	goto c
D:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if bN&2 != 0 {
		goto aD
	}
	aX = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, aX, bQ, bR, 23, aX)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = c
	goto c
C:
	af = 10
	goto E
aD:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, bO)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	d = c
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = F + 1
	d = c
	goto c
aE:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b8+b9*12)+8)) = E
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	ca = Fn12600(m, l0, h, 1, 2, a7, E, E, E, 9311526, b)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	F = cc
	goto o
aA:
	bY = Fn12596(m, l0, h)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if a1 == 0 {
		goto aE
	}
	a2 = a1
	goto aB
aC:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d = c
	goto c
}
func Fn13064(m *base.Module, l0 int32) {
	a := m.M
	var aw, u, ax, e, v, ay, w, i, x, az, aA, y, aB, z, j, A int32
	var aC, B, aD, aE, aF, aG, aH, C, aI, aJ, D, aK, aL, E, aM, F int32
	var k, G, aN, H, I, aO, aP, aQ, J, aR, aS, K, aT, aU, L, f int32
	var N, O, aV, aW, P, aX, aY, aZ, Q, R, l, S, a0, b, a1, T int32
	var a2, a3, U, a4, a5, a6, V, a7, a8, W, a9, X, ba, bb, bc, Y int32
	var n, Z, bd, aa, be, ab, bf, o, ac, bg, bh, bi, bj, bk, bl, ad int32
	var bm, bn, ae, p, af, c, ag, ah, ai, aj, q, ak, al, bo, am, bp int32
	var bq, br, r, an, bs, ao, bt, bu, g, bv, bw, ap, s, aq, ar, bx int32
	var as, by, bz, bA, bB, bC, at, t, bD, h, au, bE, bF, bG, bH, av int32
	var bI, bJ, bK int32
	var d int64
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if aw == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == 0 {
		goto c
	}
	Fn12983(m, u)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if v != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if w != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if y != 0 {
		goto l
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if E != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if L != 0 {
		goto p
	}
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if Q != 0 {
		goto r
	}
s:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if bb == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bc <= 0 {
		goto b
	}
	Y = 0
	n = Y
	Z = Y
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(bd+n)))
	if aa == 0 {
		goto b
	}
	Fn12991(m, l0, aa)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ab = Z + 1
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if ab < bf {
		n = n + 4
		Z = ab
		goto t
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if ac != 0 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 0
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn12220(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn12218(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = bk
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad != 0 {
		goto w
	}
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ae != 0 {
		goto y
	}
z:
	return
a:
	return
h:
	Fn13161(m, v)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto i
j:
	i = w
A:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[az].(func(*base.Module, int32))(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	goto k
l:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 0 < aB {
		goto B
	}
	D = y
C:
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aK].(func(*base.Module, int32))(m, D)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto m
B:
	z = 0
	j = z
	A = z
D:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	B = *(*int32)(unsafe.Add(a, uint32(aC+j)))
	aD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aE].(func(*base.Module, int32))(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aG].(func(*base.Module, int32))(m, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	C = A + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if C < aI {
		j = j + 4
		A = C
		goto D
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	D = aJ
	goto C
n:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 0 < aM {
		goto E
	}
	K = E
F:
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aT].(func(*base.Module, int32))(m, K)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = 0
	goto o
E:
	F = 0
	k = F
	G = F
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	H = *(*int32)(unsafe.Add(a, uint32(aN+k)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if I != 0 {
		goto H
	}
I:
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aP].(func(*base.Module, int32))(m, H)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	J = G + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if J < aR {
		k = k + 4
		G = J
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = aS
	goto F
H:
	Fn13161(m, I)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto I
p:
	f = L
J:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 0 {
		goto K
	}
L:
	P = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if P != 0 {
		goto M
	}
N:
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aY].(func(*base.Module, int32))(m, f)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if N != 0 {
		f = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto q
K:
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[aV].(func(*base.Module, int32))(m, O)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto L
M:
	Fn12789(m, P)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto N
r:
	if 0 < Q {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto s
O:
	R = 0
	l = R
	S = R
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	b = *(*int32)(unsafe.Add(a, uint32(a0+l)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a1&1 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 0 {
		goto R
	}
S:
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if U == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[a4].(func(*base.Module, int32))(m, U)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
d:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if a6&2 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[a7].(func(*base.Module, int32))(m, V)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	X = S + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if X < ba {
		l = l + 4
		S = X
		goto Q
	}
	goto P
R:
	a2 = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[a2].(func(*base.Module, int32))(m, T)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto S
T:
	Fn13161(m, W)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto U
u:
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bg].(func(*base.Module, int32))(m, ac)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto v
w:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bm].(func(*base.Module, int32))(m, ad)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto x
y:
	p = ae
V:
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = p
W:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ah != 0 {
		goto X
	}
Y:
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if g != 0 {
		goto Z
	}
aa:
	av = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if av != 0 {
		goto ab
	}
f:
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bJ].(func(*base.Module, int32))(m, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if ag != 0 {
		c = ag
		goto W
	}
	if af != 0 {
		p = af
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto z
X:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < ai {
		goto ac
	}
	ao = ah
ad:
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bt].(func(*base.Module, int32))(m, ao)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto Y
ac:
	aj = 0
	q = aj
	ak = aj
	al = ai
ae:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = *(*int32)(unsafe.Add(a, uint32(bo+q)))
	if am != 0 {
		goto af
	}
	r = al
ag:
	an = ak + 1
	if an < r {
		q = q + 4
		ak = an
		al = r
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = bs
	goto ad
af:
	bp = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bp].(func(*base.Module, int32))(m, am)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = br
	goto ag
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bv != 24 {
		h = g
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw <= 0 {
		h = g
		goto g
	}
	ap = 0
	s = ap
	aq = g
	ar = ap
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(bx+s)))
	by = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bz = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bz].(func(*base.Module, int32))(m, by)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bB].(func(*base.Module, int32))(m, as)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	at = ar + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if at < bD {
		s = s + 4
		aq = t
		ar = at
		goto ah
	}
	h = t
g:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if au != 0 {
		goto ai
	}
aj:
	bG = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bG].(func(*base.Module, int32))(m, h)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto aa
ai:
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	m.T0[bE].(func(*base.Module, int32))(m, au)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto aj
ab:
	Fn12287(m, av, 8904)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn13466(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, b, aA, H, q, aB, aC, aD, aE, r, I, aF, aG, k, J, aH int32
	var f, aI, d, s, K, aJ, L, t, N, aK, O, P, aL, aM, aN, Q int32
	var aO, R, S, aP, T, aQ, aR, U, aS, aT, aU, u, aV, V, W, aW int32
	var aX, aY, v, aZ, X, Y, a0, Z, a1, aa, a2, a3, a4, w, ab, a5 int32
	var x, ac, a6, a7, ad, c, y, ae, g, af, a8, ag, a9, z, h, i int32
	var A, ah, ba, l, bb, bc, e, ai, aj, n, B, C, bd, ak, al, am int32
	var be, bf, bg, bh, an, bi, bj, ao, bk, D, o, p, ap, aq, ar, j int32
	var as, at, bl, bm, bn, bo, bp, bq, E, au, br, av, bs, F, aw, ax int32
	var ay, bt, az, bu int32
	var bv, bw, bx int64
	G = 0
	b = Fn15906(m, 96, 8976676, 97)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	az = 0
i:
	return az
b:
	Fn13467(m, b)
	a = m.M
	bu = m.ExcPending
	if bu == 0 {
		return 0
	}
a:
	return 0
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	q = Fn15811(m, H, 20, 8976676, 107)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if q == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + (aD - aE)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		goto k
	}
l:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bv
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aG != 0 {
		goto m
	}
n:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aT != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
p:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aX != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto s
	}
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bw
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if w != 0 {
		goto u
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if x != 0 {
		goto w
	}
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bx
	ad = 68
	c = b + ad
	y = 0
	ae = 1
	g = l0 + ad
	af = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if af == y {
		F = ae
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = Fn15922(m, a8, af*36, 8976519, 376)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto y
	}
z:
	F = 0
c:
	aw = F
A:
	if aw == 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if ax != 0 {
		goto B
	}
d:
	az = b
	goto i
j:
	Fn15908(m, b, 8976676, 109)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	return 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = I + 1
	if base.B2i32(0 < I) == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	goto l
m:
	k = G
	J = G
C:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = aH + k
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = aI + k
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		goto D
	}
E:
	L = d + 4
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if t != 0 {
		goto F
	}
G:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if O == 0 {
		goto e
	}
	P = Fn16906(m, O)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+8))) = P
	if P != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15027(m, 8976676, 148, 8625368)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 20, 524299, Q, Q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	K = *(*int32)(unsafe.Add(a, uint32(s)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = K + 1
	if base.B2i32(0 < K) == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	goto E
F:
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = N + 1
	if base.B2i32(0 < N) == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aK
	goto G
e:
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if R != 0 {
		goto H
	}
I:
	U = J + 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(U) < uint32(aS) {
		k = k + 20
		J = U
		goto C
	}
	goto n
H:
	S = d + 16
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	T = Fn15922(m, R, aP, 8976676, 154)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = T
	if T == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aR
	goto I
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = Fn15810(m, aU, 2, 8976676, 173)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	if u == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = V << 1
	if W != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	goto p
J:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	base.MemoryCopy(m, u, aW, W)
	goto K
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	v = Fn15810(m, aY, 2, 8976676, 184)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	if v == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Y = X << 1
	if Y != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	goto r
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, v, a0, Y)
	goto M
s:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = Fn15922(m, Z, a1, 8976676, 194)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if aa == 0 {
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3
	goto t
u:
	ab = *(*int32)(unsafe.Add(a, uint32(w)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = ab + 1
	if base.B2i32(0 < ab) == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	goto v
w:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = ac + 1
	if base.B2i32(0 < ac) == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	goto x
y:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	if z == 0 {
		F = ae
		goto c
	}
	h = y
	i = z
	A = y
N:
	ah = h * 36
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	l = ah + ba
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if bb != 9349 {
		D = h
		o = i
		p = A
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	e = bc + ah
	if A != 0 {
		goto O
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bf = Fn15922(m, be, 12, 8976519, 358)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bf
	bh = *(*int32)(unsafe.Add(a, uint32(l)+32))
	an = Fn15922(m, bh, 8, 8976519, 360)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = an
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ao = 0
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = h
	o = bk
	p = base.B2i32(bj == ao) | base.B2i32(an == ao)
f:
	ap = D + 1
	if uint32(ap) < uint32(o) {
		h = ap
		i = o
		A = p
		goto N
	}
	if p == 0 {
		aw = 1
		goto A
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ar != 0 {
		goto P
	}
	av = aq
Q:
	Fn15908(m, av, 8976519, 453)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto z
O:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ai
	aj = h + 1
	if uint32(i) <= uint32(aj) {
		goto g
	}
	n = e + 68
	B = l + 52
	C = aj
R:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if bd != 9349 {
		goto S
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	*(*int32)(unsafe.Add(a, uint32(n-8))) = ak
	al = 36
	am = C + 1
	if uint32(am) < uint32(i) {
		n = n + al
		B = B + al
		C = am
		goto R
	}
	goto g
S:
	D = C
	o = i
	p = 1
	goto f
P:
	j = aq + 32
	as = 0
	at = ar
T:
	bl = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if bl == 9349 {
		goto U
	}
	E = at
V:
	au = as + 1
	if uint32(au) < uint32(E) {
		j = j + 36
		as = au
		at = E
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	av = br
	goto Q
U:
	bm = *(*int32)(unsafe.Add(a, uint32(j-8)))
	Fn15908(m, bm, 8976519, 450)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn15908(m, bo, 8976519, 451)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = bq
	goto V
B:
	ay = Fn15919(m, ax, 8976676, 225)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	if ay == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn13552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, ar, c, as, R, i, at, S, au, T, av, A, d, aw, ax, U int32
	var ay, V, az, aA, t, aB, aC, aD, aE, b, B, W, j, aF, aG, aH int32
	var X, aI, Y, C, aJ, Z, aK, aL, aM, aN, aO, aP, aa, aQ, aR, aS int32
	var ab, aT, D, aU, aV, ac, aW, aX, e, aY, k, aZ, a0, a1, ad, a2 int32
	var a3, ae, af, a4, a5, a6, a7, ag, a8, h, E, F, ah, a9, ba, bb int32
	var v, G, bc, bd, be, l, H, I, ai, bf, bg, bh, w, bi, bj, bk int32
	var u, aj, bl, bm, x, n, J, K, ak, bn, bo, bp, o, al, bq, y int32
	var br, bs, bt, bu, L, bv, N, bw, am, O, bx, by, P, Q, bz, bA int32
	var an, bB, bC, bD, ao, f, p, g, q, bE, bF, ap, bG, bH, bI, bJ int32
	var aq, bK, r, s int32
	_ = bx
	z = 0
	ar = m.G0
	c = ar - 16
	m.G0 = c
	if l0 == z {
		r = z
		s = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as != 0 {
		r = z
		s = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if R != 0 {
		A = R
		goto h
	}
	i = Fn15906(m, 24, 8977833, 17)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70]))) = i
	S = -1
	if i == 0 {
		r = S
		s = c
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if au == 0 {
		A = i
		goto h
	}
	if i != 0 {
		goto o
	}
	T = 0
p:
	if T == 0 {
		r = S
		s = c
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	A = av
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	d = l0 + 4092
	aw = Fn15883(m, 256)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto d
	}
	U = Fn16098(m, 4, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if U != 0 {
		b = U
		goto i
	}
	V = 0
	az = Fn15904(m, V, V, 9443)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto d
	}
	t = Fn15905(m, 12, 8987785, 40)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if t != 0 {
		goto q
	}
r:
	Fn15908(m, t, 8987785, 53)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = l0
	p = d
	g = c
	q = 0
c:
	switch q {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 1
	Fn15026(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2379, 8992842)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	aq = 0
	Fn15028(m, 20, 786691, aq, aq)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = 1
j:
	r = -1
	s = g
b:
	m.G0 = s + 16
	return r
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 9085
	T = 1
	goto p
v:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = bH
	s = g
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 6
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 5
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 1
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8988676, 2365, 8992842)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	ap = 0
	Fn15028(m, 20, 405, ap, ap)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto w
d:
	f = l0
	p = d
	g = c
	q = 0
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if W == 0 {
		goto y
	}
	j = W
z:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	switch aF - 1 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	}
	Fn15026(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn15027(m, 8987785, 247, 8992808)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = 0
	Fn15028(m, 51, 786691, aa, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14274(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	goto d
q:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 0
	aC = Fn16101(m, 4, 1, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		b = t
		goto i
	}
	goto r
f:
	Fn15026(m)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn15027(m, 8987785, P, 8992808)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 51, Q, an, an)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14274(m, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto D
y:
	ab = Fn16098(m, 5, 1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if ab == 0 {
		goto E
	}
	x = ab
F:
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	J = 0
	if n == J {
		o = J
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if K == 0 {
		o = J
		goto k
	}
	ak = K - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.B2i32(bn != 0) | base.B2i32(K < 3)
	bo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ak<<2)))
	o = bp
k:
	if o != 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if al != 0 {
		goto H
	}
I:
	y = Fn15906(m, 28, 8987785, 83)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Fn15908(m, bs, 8987785, 95)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn15908(m, y, 8987785, 97)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = l0
	p = d
	g = c
	q = 1
	goto c
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	j = B
	goto z
B:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	Z = Fn15827(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Z == 0 {
		goto J
	}
	aL = Fn15827(m, Z)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = aL
	P = 234
	Q = 102
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = 2
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	f = l0
	p = d
	g = c
	q = Y
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aG
	Fn14274(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	f = l0
	p = d
	g = c
	q = 3
	goto c
J:
	P = 227
	Q = 786691
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	if l1 != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	O = o
L:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = l2
	bx = Fn15822(m, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	P = 276
	Q = 102
	goto f
E:
	D = 0
	aU = Fn15883(m, 256)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		u = D
		goto e
	}
	ac = 0
	aW = Fn15904(m, ac, ac, 9443)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		u = D
		goto e
	}
	e = Fn15906(m, 12, 8987785, 361)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if e == 0 {
		u = D
		goto e
	}
	k = Fn16512(m, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if k != 0 {
		goto M
	}
N:
	if k != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k == 0 {
		goto Q
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ae
	af = 1
	a4 = Fn16101(m, 5, af, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		u = af
		goto e
	}
	Fn15026(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn15027(m, 8987785, 393, 8949074)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	ag = 0
	Fn15028(m, 51, 101, ag, ag)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h == 0 {
		goto l
	}
	E = 0
	if h == E {
		v = E
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if F == 0 {
		v = E
		goto m
	}
	ah = F - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = base.B2i32(a9 != 0) | base.B2i32(F < 3)
	ba = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+ah<<2)))
	v = bb
m:
	if v == 0 {
		goto l
	}
	G = v
R:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Fn15908(m, bc, 8987785, 95)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15908(m, G, 8987785, 97)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	H = 0
	if l == H {
		w = H
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if I == 0 {
		w = H
		goto n
	}
	ai = I - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = base.B2i32(bf != 0) | base.B2i32(I < 3)
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+ai<<2)))
	w = bh
n:
	if w != 0 {
		G = w
		goto R
	}
l:
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16515(m, bi)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn15908(m, e, 8987785, 401)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	u = 0
e:
	aj = u
S:
	if aj == 0 {
		goto g
	}
	bl = Fn16098(m, 5, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	x = bl
	goto F
M:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 9444
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 9445
	goto P
Q:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8987785, 367, 8949074)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 51, 524303, ad, ad)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15908(m, e, 8987785, 368)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	aj = 0
	goto S
H:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(al) <= uint32(bq) {
		goto g
	}
	goto I
K:
	L = Fn15905(m, 20, 8987785, 260)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	if L != 0 {
		base.MemoryCopy(m, L, l1, int32(20))
		O = N
		goto L
	}
	Fn14274(m, N)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	f = l0
	p = d
	g = c
	q = am
	goto c
}
func Fn14018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, f, w, X, Y, Z, x, aa, ab, ac, ad, ae, af, ag, ah, l int32
	var ai, y, aj, ak, al, am, z, n, an, ao, ap, o, h, aq, ar, as int32
	var at, A, au, B, av, aw, ax, ay, C, az, aA, aB, aC, aD, aE, aF int32
	var D, aG, p, d, aH, aI, aJ, aK, E, aL, aM, aN, aO, F, aP, aQ int32
	var q, r, aR, aS, aT, aU, aV, aW, G, aX, e, aY, b, c, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, H, a7, a8, a9, ba, I, J, bb, bc, bd int32
	var be, K, bf, bg, bh, bi, bj, L, bk, bl, N, O, P, s, bm, bn int32
	var bo, bp, bq, br, Q, bs, bt, bu, bv, bw, R, bx, by, bz, t, bA int32
	var bB, bC, bD, bE, u, g, v, i, bF, bG, bH, j, bI, bJ, S, bK int32
	var bL, T, bM, bN, bO, bP, bQ, bR, bS, U, bT, V, bU, bV, W int32
	var bW, bX int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	w = Fn14062(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if w != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if ab == 0 {
		goto p
	}
q:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2396))
	if am == 1 {
		z = 2540
		goto r
	}
s:
	z = 260
r:
	n = z + l0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+116))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+40)))
	if ap&8 != 0 {
		goto t
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if au != 0 {
		goto c
	}
u:
	B = 0
	av = Fn13450(m, l0, B, n, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 < av {
		goto c
	}
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1458, 8415710)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	C = 0
	Fn13998(m, l0, 80, 786691, C, C)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		return 0
	}
a:
	return 0
o:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1413, 8415710)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 80, w, x, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 0
g:
	return W
p:
	if f == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = Fn14059(m, l0, ac, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+664))
	if af != 0 {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+584))
	if ag != 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+744))
	l = base.B2i32(ah != 0)
i:
	if l != 0 {
		goto j
	}
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ai != 0 {
		goto j
	}
	y = 0
	aj = Fn13660(m, l0, y)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		W = y
		goto g
	}
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if al == 0 {
		goto s
	}
	goto q
v:
	l = 0
	goto i
w:
	l = 1
	goto i
c:
	bW = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2036)))
	aA = Fn15949(m, l1, bW, 2)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto x
	}
y:
	Fn15026(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1497, 8415710)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = 0
	Fn13998(m, l0, 80, 786691, D, D)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return 0
t:
	o = 0
z:
	h = o + n
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if ar != 0 {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if as != 0 {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	if at != 0 {
		goto c
	}
	A = o + 4
	if A != 32 {
		o = A
		goto z
	}
	goto u
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	d = p + 588
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if aH != 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if aN == 0 {
		goto C
	}
D:
	F = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aP != 772 {
		b = F
		c = d
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	if aQ&16 == 0 {
		b = F
		c = d
		goto b
	}
	q = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = q
	r = l0 + 1916
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if aR != 0 {
		b = q
		c = r
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = Fn16360(m, aS, r, 32, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if 0 < aT {
		b = q
		c = r
		goto b
	}
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1526, 8415710)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	G = 0
	Fn13998(m, l0, 80, 786691, G, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	return 0
x:
	aC = Fn15951(m, l1, n, 32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto A
	}
	goto y
b:
	aZ = Fn15938(m, l1, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		goto k
	}
	if b != 0 {
		goto E
	}
F:
	a3 = Fn15939(m, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto G
	}
k:
	Fn15026(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1547, 8415710)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	H = 0
	Fn13998(m, l0, 80, 786691, H, H)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	return 0
B:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aI == 772 {
		aM = *(*int32)(unsafe.Add(a, uint32(l0)+2008))
		b = int32(uint32(aM)>>15) & 32
		c = d
		goto b
	}
	Fn15026(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1507, 8415710)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 70, 259, E, E)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return 0
H:
	e = *(*int32)(unsafe.Add(a, uint32(p)+584))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aY != 772 {
		b = e
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1948)) = e
	if e == 0 {
		b = e
		c = d
		goto b
	}
	base.MemoryCopy(m, l0+1916, d, e)
	b = e
	c = d
	goto b
C:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if aO != 772 {
		goto H
	}
	goto D
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+116))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+40)))
	if ba&8 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	J = *(*int32)(unsafe.Add(a, uint32(I)+256))
	if uint32(J) <= 255 {
		goto I
	}
J:
	Fn15026(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1556, 8415710)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	K = 0
	Fn13998(m, l0, 80, 786691, K, K)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	return 0
E:
	a1 = Fn15951(m, l1, c, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		goto k
	}
	goto F
l:
	bg = Fn15938(m, l1, 2)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg == 0 {
		goto K
	}
	if l0 == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if N != 0 {
		s = N
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if P != 0 {
		s = P
		goto m
	}
e:
	s = 0
m:
	bm = Fn13511(m, l0, s, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm == 0 {
		goto L
	}
	bo = Fn15939(m, l1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto M
	}
	bt = Fn15938(m, l1, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if bt == 0 {
		goto N
	}
	by = Fn14058(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if t == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+116))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+40)))
	if bC&8 == 0 {
		goto O
	}
P:
	if t == 0 {
		goto Q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	u = bE
R:
	if u <= 0 {
		goto d
	}
	g = 0
S:
	v = *(*int32)(unsafe.Add(a, uint32(k)+172))
	i = 0
	if v == i {
		j = i
		goto f
	}
	if g < 0 {
		j = i
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	if bF <= g {
		j = i
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+g<<2)))
	j = bH
f:
	bX = int64(*(*int32)(unsafe.Add(a, uint32(j))))
	bI = Fn15949(m, l1, bX, 1)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		goto T
	}
	Fn15026(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1591, 8415710)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	T = 0
	Fn13998(m, l0, 80, 786691, T, T)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	return 0
I:
	bb = Fn15952(m, l1, I, J, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto l
	}
	goto J
K:
	Fn15026(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1563, 8415710)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 80, 786691, L, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	return 0
L:
	return 0
M:
	Fn15026(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1573, 8415710)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Q = 0
	Fn13998(m, l0, 80, 786691, Q, Q)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	return 0
N:
	Fn15026(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1579, 8415710)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	R = 0
	Fn13998(m, l0, 80, 786691, R, R)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	return 0
d:
	bN = Fn15949(m, l1, 0, 1)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto U
	}
n:
	Fn15026(m)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn15027(m, 8976964, 1599, 8415710)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	U = 0
	Fn13998(m, l0, 80, 786691, U, U)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	return 0
O:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if 771 < bD {
		goto d
	}
	goto P
Q:
	u = -1
	goto R
T:
	S = g + 1
	if S != u {
		g = S
		goto S
	}
	goto d
V:
	V = 0
	bU = Fn13852(m, l0, l1, 128, V, V)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	W = base.B2i32(bU != 0)
	goto g
U:
	bP = Fn15939(m, l1)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP != 0 {
		goto V
	}
	goto n
	goto n
}
func Fn14052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, b, N, O, ar, as, P, Q, R, S, c, at, au, p, av, q int32
	var aw, r, ax, ay, s, az, aA, k, l, T, U, aB, V, aC, W, aD int32
	var aE, t, u, v, X, aF, aG, Y, Z, aH, aI, w, aJ, aK, aL, x int32
	var aM, y, f, aN, aO, aP, aa, ab, z, g, aQ, aR, A, aS, ac, aT int32
	var aU, ad, aV, aW, B, aX, aY, aZ, a0, ae, C, af, D, a1, a2, E int32
	var a3, a4, a5, F, a6, j, G, n, ag, ah, a7, a8, d, a9, ba, bb int32
	var bc, ai, bd, be, bf, bg, bh, aj, bi, ak, bj, bk, al, H, bl, bm int32
	var I, bn, J, bo, bp, K, bq, o, am, br, bs, bt, an, bu, bv, ao int32
	var e, bw, bx, L, by, h, i, bz, bA, bB, ap int32
	aq = m.G0
	b = aq - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(O)+116))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+40)))
	if as&8 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P < 772 {
		goto d
	}
	if P == 65536 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 0 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1203, 8721039)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	p = 0
	Fn13998(m, l0, 50, 282, p, p)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	e = p
b:
	h = e
	i = 0
c:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15908(m, bz, 8988631, 1307)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15665(m, i)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	ap = h
k:
	m.G0 = b + 32
	return ap
g:
	Fn15026(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1285, 8721039)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	L = 0
	Fn13998(m, l0, 50, 159, L, L)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	h = L
	i = d
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 <= uint32(y) {
		goto l
	}
m:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1228, 8721039)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	A = 0
	Fn13998(m, l0, 50, 159, A, A)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = A
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R - c
	q = S + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aw != 0 {
		goto o
	}
	if c == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1220, 8721039)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	x = 0
	Fn13998(m, l0, 50, 282, x, x)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	e = x
	goto b
i:
	R = Q - 1
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if uint32(c) <= uint32(R) {
		goto n
	}
	goto j
a:
	return 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2624))
	if r == 0 {
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2628))
	if c == aA {
		goto q
	}
r:
	Fn15026(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1214, 8721039)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	w = 0
	Fn13998(m, l0, 50, 282, w, w)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	e = w
	goto b
p:
	if c == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1209, 8721039)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = 0
	Fn13998(m, l0, 50, 282, s, s)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	e = s
	goto b
q:
	k = 0
	if c == k {
		goto s
	}
	if c != 1 {
		goto t
	}
	v = k
	X = k
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(q+v))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(r+v))))
	Y = X | (aF ^ aG)
v:
	Z = Y
w:
	if Z == 0 {
		goto d
	}
	goto r
s:
	Z = 0
	goto w
t:
	l = k
	T = k
x:
	U = q + l
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	V = r + l
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	W = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(U+W))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
	t = T | (aB ^ aC) | (aD ^ aE)
	u = l + 2
	if c&-2 != u {
		l = u
		T = t
		goto x
	}
	if c&1 == 0 {
		Y = t
		goto v
	}
	v = u
	X = t
	goto u
y:
	if g == 0 {
		goto z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+116))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+40)))
	if aU&8 != 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad < 772 {
		goto h
	}
	if ad == 65536 {
		j = g
		G = g
		n = z
		goto e
	}
	if uint32(g) <= 2 {
		goto A
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	ae = 6
	C = y - ae
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	af = f + ae
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	D = aY | (aZ<<8 | a0<<16)
	if D == 0 {
		goto B
	}
	if uint32(D) <= uint32(C) {
		j = D
		G = C
		n = af
		goto e
	}
	Fn15026(m)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1262, 8721039)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	F = 0
	Fn13998(m, l0, 50, 159, F, F)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	e = F
	goto b
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aa = 3
	ab = y - aa
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	z = f + aa
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	g = aN | (aO<<8 | aP<<16)
	if ab == g {
		goto y
	}
	goto m
z:
	ap = 1
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G - j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	ag = j + n
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	ah = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+672))
	d = Fn17075(m, b+12, j, a7, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if d != 0 {
		goto C
	}
D:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1268, 8721039)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	ai = 0
	Fn13998(m, l0, 50, 159, ai, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	h = ah
	i = d
	goto c
h:
	j = g
	G = g
	n = z
	goto e
A:
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1249, 8721039)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	B = 0
	Fn13998(m, l0, 50, 159, B, B)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = B
	goto b
B:
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1254, 8721039)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	E = 0
	Fn13998(m, l0, 50, 349, E, E)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = E
	goto b
E:
	be = Fn15664(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+116))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+40)))
	if bk&8 != 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al < 772 {
		goto f
	}
	if al == 65536 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != g-j-3 {
		goto G
	}
	if uint32(H) < 2 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	K = bo<<8 | bp
	if K != H-2 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	am = J + 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq
	br = Fn13849(m, l0, b+16, 65536, b+28, o, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 0 {
		h = o
		i = d
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+28))
	an = 0
	bu = Fn13851(m, l0, 65536, bt, an, an, 1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		h = o
		i = d
		goto c
	}
f:
	ao = 1
	if l2 == 0 {
		h = ao
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	e = ao
	goto b
C:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ba == ag {
		goto E
	}
	goto D
F:
	Fn15026(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1273, 8721039)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	aj = 0
	Fn13998(m, l0, 80, 239, aj, aj)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	h = ah
	i = d
	goto c
G:
	Fn15026(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15027(m, 8988631, 1280, 8721039)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	I = 0
	Fn13998(m, l0, 50, 271, I, I)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	h = I
	i = d
	goto c
}
func Fn16191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, Y, b, e, Z, aa, ab, r, ac, ad, s, ae, af, ag, ah, ai int32
	var B, aj, ak, c, h, al, am, an, ao, ap, aq, C, ar, as, D, at int32
	var E, au, av, aw, ax, F, ay, t, az, aA, aB, G, aC, H, aD, aE int32
	var aF, aG, aH, u, i, aI, v, aJ, w, aK, I, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, x, aV, J, o, K, aW, aX, aY, y, j, k int32
	var aZ, a0, a1, a2, a3, a4, a5, z, L, N, a6, a7, a8, O, a9, ba int32
	var P, bb, bc, Q, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, g, R, bs, S, bt, bu, bv, bw, bx, by, bz, T, bA int32
	var U, bB, bC, bD, d, bE, f, bF, V, l, p, bG, bH, bI, q, bJ int32
	var W, bK, X, bL, A, bM, bN, bO, bP, bQ, bR int32
	_, _, _, _, _ = af, aj, bo, bt, bC
	n = 0
	Y = m.G0
	b = Y - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	e = Fn16511(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if e != 0 {
		goto o
	}
p:
	if e == 0 {
		goto q
	}
	s = Fn14250(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if s == 0 {
		d = n
		goto b
	}
	af = Fn15030(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn16202(m, l0, b+44, b+40, b+36, b+28)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto r
	}
	B = s
s:
	aj = Fn15033(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = B
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn28015(m, h, 9106755)
	a = m.M
	if al == 0 {
		goto g
	}
	am = Fn28015(m, h, 9106750)
	a = m.M
	if am == 0 {
		goto g
	}
	an = Fn28015(m, h, 9106730)
	a = m.M
	if an != 0 {
		goto t
	}
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao != 0 {
		goto u
	}
	as = Fn28015(m, h, 9106730)
	a = m.M
	D = Fn17098(m, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		d = c
		goto b
	}
	if as != 0 {
		goto v
	}
	E = 10264
w:
	y = E
	j = 0
	k = c
h:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0 = Fn16197(m, aZ, b+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		d = c
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a3 = Fn16198(m, b+8, a2, b+28, 0, l1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 == 0 {
		d = c
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a5
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 0 {
		goto x
	}
	a9 = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, k, b+32, z)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto c
	}
	P = 170
y:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8980478, P, 8419722)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 9, 524301, Q, Q)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	d = c
b:
	Fn14251(m, d)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	f = e
i:
	if f == 0 {
		goto z
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bF
A:
	if 0 < V {
		goto B
	}
C:
	if f != 0 {
		goto D
	}
j:
	A = 0
k:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15908(m, bM, 8980478, 211)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15908(m, bO, 8980478, 212)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, bQ, 8980478, 213)
	a = m.M
	bR = m.ExcPending
	if bR == 0 {
		m.G0 = b + 48
		return A
	}
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 10263
	goto p
q:
	Fn15026(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15027(m, 8980478, 70, 8419722)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 9, 524303, r, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn14251(m, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = r
	goto i
l:
	R = Fn15019(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if R < 0 {
		goto E
	}
	S = 8388607
F:
	if S&R == 108 {
		goto G
	}
	bC = Fn15033(m)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	d = g
	goto b
r:
	g = s
	goto l
H:
	g = c
	goto l
c:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn15908(m, bi, 8980478, 181)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15908(m, bk, 8980478, 183)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15908(m, bm, 8980478, 185)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bo = Fn15030(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = Fn16202(m, l0, b+44, b+40, b+36, b+28)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		B = c
		goto s
	}
	goto H
m:
	be = Fn16197(m, K, c+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		d = c
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto c
I:
	y = 10257
	j = 0
	k = c + 4
	goto h
J:
	H = 0
	if h == t {
		u = H
		goto n
	}
	aD = Fn28015(m, h, 9012159)
	a = m.M
	if aD == 0 {
		u = H
		goto n
	}
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(t-1))) = uint8(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aG = Fn15677(m, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	u = aG
n:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	i = Fn15906(m, 48, 8974184, 20)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if i != 0 {
		goto K
	}
	o = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if o == 0 {
		d = c
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aW = Fn28022(m, K)
	a = m.M
	if 10 < aW {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aY = Fn28015(m, aX, 9012159)
	a = m.M
	if aY == 0 {
		goto m
	}
	y = 10265
	j = u
	k = o + 12
	goto h
M:
	d = 0
	goto b
t:
	au = Fn28015(m, h, 9080836)
	a = m.M
	if au == 0 {
		goto N
	}
	t = Fn28030(m, h, 9012442)
	a = m.M
	if t == 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if az == 0 {
		goto J
	}
	aA = Fn16524(m, e, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = c
		goto b
	}
	G = Fn14250(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if G != 0 {
		c = G
		goto e
	}
	goto M
u:
	ap = Fn16524(m, e, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		d = c
		goto b
	}
	C = Fn14250(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if C != 0 {
		c = C
		goto e
	}
	d = 0
	goto b
v:
	E = 312
	goto w
N:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if av == 0 {
		goto I
	}
	aw = Fn16524(m, e, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		d = c
		goto b
	}
	F = Fn14250(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if F != 0 {
		c = F
		goto e
	}
	d = 0
	goto b
K:
	v = Fn14198(m, 23330696)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	w = Fn14153(m, 4)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	if w != 0 {
		goto O
	}
	I = 0
P:
	if I == 0 {
		goto Q
	}
	J = i
R:
	o = J
	goto L
O:
	I = v
	goto P
Q:
	Fn14239(m, v)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn14151(m, w)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn15665(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if aP != 0 {
		goto S
	}
T:
	Fn15908(m, i, 8974184, 45)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn15027(m, 8974184, 28, 8425289)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 13, 524301, x, x)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	J = x
	goto R
S:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Fn15908(m, aQ, 8974184, 44)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto T
x:
	L = b + 32
	N = Fn14163(m, j, k, L, z, l2, l3)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if N != 0 {
		goto U
	}
	a7 = Fn14162(m, j, k, L, z, l2, l3)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	O = a7
V:
	if O != 0 {
		goto c
	}
	P = 166
	goto y
U:
	O = N
	goto V
E:
	S = 2147483647
	goto F
G:
	bt = Fn15031(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv != 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bw != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if by != 0 {
		goto d
	}
	Fn14251(m, g)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	A = e
	goto k
d:
	T = Fn16524(m, e, g)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if T != 0 {
		goto W
	}
	U = g
X:
	Fn14251(m, U)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if T == 0 {
		f = e
		goto i
	}
	A = e
	goto k
W:
	U = 0
	goto X
z:
	V = -1
	goto A
B:
	l = 0
Y:
	p = 0
	if f == p {
		q = p
		goto f
	}
	if l < 0 {
		q = p
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if bG <= l {
		q = p
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+l<<2)))
	q = bI
f:
	Fn14251(m, q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	W = l + 1
	if f == 0 {
		goto Z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	X = bK
aa:
	if W < X {
		l = W
		goto Y
	}
	goto C
Z:
	X = -1
	goto aa
D:
	Fn16515(m, f)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn16238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var x, bf, e, y, P, z, ak, bg, f, bh, i, A, al, j, B, am int32
	var k, an, ao, ap, aq, ar, Q, R, as, at, au, av, aw, C, D, p int32
	var c, S, ax, q, bi, ay, az, aA, aB, aC, r, T, aD, g, E, aE int32
	var aF, bj, U, aG, bk, bl, bm, aH, aI, V, aJ, F, W, aK, bn, aL int32
	var bo, aM, aN, bp, aO, aP, aQ, aR, aS, X, bq, h, G, l, H, aT int32
	var n, aU, aV, aW, aX, aY, Y, Z, aZ, a0, a1, a2, a3, I, J, s int32
	var d, t, aa, br, bs, bt, bu, ab, a4, a5, a6, ac, bv, a7, ad, a8 int32
	var bw, ae, o, bx, by, a9, ba, bz, b, K, af, bA, ag, bB, bC, u int32
	var ah, bD, bb, bE, bc, v, bF, w, bG, L, bH, N, bI, ai, bJ, bK int32
	var bL, bM, O, bN, bO, bP, bQ, bR, aj, bS, bd int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, be, b1, b2 int64
	x = 0
	bf = m.G0
	e = bf - 16
	m.G0 = e
	if l0 == x {
		goto l
	}
	P = e + 12
	z = e + 8
	ak = 0
	bg = m.G0
	f = bg - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	if l1 == -1 {
		goto m
	}
	i = l1
n:
	if 0 < i {
		goto o
	}
	a6 = 2
	ac = Fn15905(m, a6, 8982299, 120)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ac != 0 {
		a7 = ac
		ad = ac
		a8 = a6
		goto j
	}
	o = 0
d:
	m.G0 = f + 16
	if o == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = bx
	ba = by
q:
	bz = m.G0
	b = bz - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l4
	K = 0
	if l6 <= K {
		O = K
		goto g
	}
	af = Fn15501(m, l9, 9101785, l10)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if af == 0 {
		O = K
		goto g
	}
	ag = Fn15497(m, af)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn15503(m, af)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if ag == 0 {
		O = K
		goto g
	}
	u = b + 32
	ah = Fn15176(m, l8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bb = 0
	if ah == bb {
		bc = bb
		goto r
	}
	bE = Fn28022(m, ah)
	a = m.M
	bc = bE
r:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(u))) = 8445663
	v = b + 12
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(v))) = 8512598
	bF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	bT = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bU
	w = b + 12
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(w))) = 8473252
	bG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	bV = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bW
	L = b + 12
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = 8894451
	bH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	bX = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = bY
	N = b + 12
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = 8600437
	bI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b0
	ai = b + 12
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = 0
	be = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(ai))) = be
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = b2
	bK = Fn15499(m, ag, l7, l6, b+32)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn15498(m, ag)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	O = base.B2i32(bK != 0)
g:
	m.G0 = b + 160
	bN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn15910(m, bN, bO, 8974556, 67)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bd = O
s:
	m.G0 = e + 16
	return bd
p:
	Fn15026(m)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	Fn15027(m, 8974556, 62, 8420551)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aj = 0
	Fn15028(m, 35, 524323, aj, aj)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bd = aj
	goto s
l:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	a9 = y
	ba = y
	goto q
m:
	bh = Fn28022(m, l0)
	a = m.M
	i = bh
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(P))) = ae
	o = ae
	goto d
j:
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(bw)
	if z != 0 {
		goto t
	}
u:
	if P == 0 {
		o = ad
		goto d
	}
	ae = ad
	goto k
o:
	A = ak
	al = x
v:
	j = A + l0
	B = i - A
	if B <= 0 {
		goto w
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = am & 255
	if 0 <= am {
		C = k
		D = 1
		goto h
	}
	if k&224 == 192 {
		goto x
	}
	if k&240 == 224 {
		goto y
	}
	if k&248 != 240 {
		goto z
	}
	if uint32(B) < 4 {
		goto A
	}
	R = -3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if as&192 != 128 {
		p = R
		goto e
	}
	at = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if -65 < at {
		p = R
		goto e
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	if -65 < au {
		p = R
		goto e
	}
	av = as<<12&258048 | k<<18&1835008
	if uint32(av-1114112) < 4293918720 {
		goto B
	}
	aw = 63
	C = au&aw | at&aw<<6 | av
	D = 4
h:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = C
	p = D
e:
	c = p
b:
	if c < 0 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 1114111 < uint32(aO) {
		o = x
		goto d
	}
	if 65535 < uint32(aO) {
		goto D
	}
	aP = 2
E:
	aQ = aP + al
	aR = A + c
	if aR < i {
		A = aR
		al = aQ
		goto v
	}
	aS = aQ + 2
	X = Fn15905(m, aS, 8982299, 120)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if X == 0 {
		o = x
		goto d
	}
	h = X
	G = 0
F:
	l = l0 + G
	H = i - G
	if H <= 0 {
		goto G
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = aT & 255
	if 0 <= aT {
		I = n
		J = 1
		goto i
	}
	if n&224 == 192 {
		goto H
	}
	if n&240 == 224 {
		goto I
	}
	if n&248 != 240 {
		goto J
	}
	if uint32(H) < 4 {
		goto K
	}
	Z = -3
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aZ&192 != 128 {
		s = Z
		goto f
	}
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if -65 < a0 {
		s = Z
		goto f
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(l)+3)))
	if -65 < a1 {
		s = Z
		goto f
	}
	a2 = aZ<<12&258048 | n<<18&1835008
	if uint32(a2-1114112) < 4293918720 {
		goto L
	}
	a3 = 63
	I = a1&a3 | a0&a3<<6 | a2
	J = 4
i:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = I
	s = J
f:
	d = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 65536 <= uint32(t) {
		goto M
	}
	bt = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bt)
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = h + 2
	a4 = bu
N:
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(a4)
	a5 = G + d
	if a5 < i {
		h = ab
		G = a5
		goto F
	}
	a7 = ab
	ad = X
	a8 = aS
	goto j
w:
	c = 0
	goto b
x:
	if B == 1 {
		goto O
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if an&192 != 128 {
		goto P
	}
	ao = k << 6 & 1984
	if uint32(ao) < 128 {
		goto Q
	}
	C = an&63 | ao
	D = 2
	goto h
O:
	c = -1
	goto b
P:
	c = -3
	goto b
Q:
	c = -4
	goto b
y:
	if uint32(B) < 3 {
		goto R
	}
	ap = -3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if aq&192 != 128 {
		p = ap
		goto e
	}
	ar = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	if -65 < ar {
		p = ap
		goto e
	}
	Q = aq<<6&4032 | k<<12&61440
	if uint32(Q) < 2048 {
		goto S
	}
	if Q&63488 != 55296 {
		goto T
	}
	c = -2
	goto b
R:
	c = -1
	goto b
S:
	c = -4
	goto b
T:
	C = Q | ar&63
	D = 3
	goto h
z:
	c = -2
	goto b
A:
	c = -1
	goto b
B:
	c = -4
	goto b
C:
	S = i << 1
	ax = S + 2
	q = Fn15905(m, ax, 8982299, 29)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if q == 0 {
		goto U
	}
	ay = S - 2
	az = 1
	aA = int32(uint32(ay)>>(uint(az)%32)) + az
	aB = aA & 3
	aC = 0
	if 6 <= uint32(ay) {
		goto V
	}
	V = aC
W:
	aJ = 1
	F = V + q
	W = l0 + int32(uint32(V)>>(uint(aJ)%32))
	aK = aB << (uint(aJ) % 32)
X:
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(bn)
	aL = 1
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(F+aL))) = uint8(bo)
	aM = 2
	aN = aK - aM
	if aN != 0 {
		F = F + aM
		W = W + aL
		aK = aN
		goto X
	}
Y:
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(q+S))) = uint16(bp)
	if z != 0 {
		goto Z
	}
aa:
	if P != 0 {
		ae = q
		goto k
	}
	o = q
	goto d
a:
	return 0
U:
	o = 0
	goto d
V:
	r = l0
	T = aC
	aD = aA & -4
ab:
	g = T + q
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(E)
	aE = 2
	*(*uint8)(unsafe.Add(a, uint32(g+aE))) = uint8(E)
	aF = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(g+aF))) = uint8(bj)
	U = 4
	*(*uint8)(unsafe.Add(a, uint32(g+U))) = uint8(E)
	aG = 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(r+aF))))
	*(*uint8)(unsafe.Add(a, uint32(g+aG))) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(E)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(r+aE))))
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r+aG))))
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(bm)
	aH = T + 8
	aI = aD - U
	if aI != 0 {
		r = r + U
		T = aH
		aD = aI
		goto ab
	}
	if aB == 0 {
		goto Y
	}
	V = aH
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	goto aa
D:
	aP = 4
	goto E
G:
	d = 0
	goto c
H:
	if H == 1 {
		goto ac
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aU&192 != 128 {
		goto ad
	}
	aV = n << 6 & 1984
	if uint32(aV) < 128 {
		goto ae
	}
	I = aU&63 | aV
	J = 2
	goto i
ac:
	d = -1
	goto c
ad:
	d = -3
	goto c
ae:
	d = -4
	goto c
I:
	if uint32(H) < 3 {
		goto af
	}
	aW = -3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if aX&192 != 128 {
		s = aW
		goto f
	}
	aY = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	if -65 < aY {
		s = aW
		goto f
	}
	Y = aX<<6&4032 | n<<12&61440
	if uint32(Y) < 2048 {
		goto ag
	}
	if Y&63488 != 55296 {
		goto ah
	}
	d = -2
	goto c
af:
	d = -1
	goto c
ag:
	d = -4
	goto c
ah:
	I = Y | aY&63
	J = 3
	goto i
J:
	d = -2
	goto c
K:
	d = -1
	goto c
L:
	d = -4
	goto c
M:
	aa = t - 65536
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(t)
	br = int32(uint32(t)>>8)&3 | 220
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(br)
	bs = int32(uint32(aa)>>18) + 216
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bs)
	ab = h + 4
	a4 = int32(uint32(aa) >> 10)
	goto N
t:
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	goto u
}
func Fn17227(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, L, r, s, g, Z, N, aa, O, ab, P, ac, V, W, f, n int32
	var o, p, q, Q, ad, t, u, ae, v, c, af, w, ag, x, ah, h int32
	var ai, aj, ak, al, am, i, an, ao, ap, aq, ar, j, as, at, au, av int32
	var aw, k, ax, y, z, ay, A, d, az, B, aA, C, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, X, aM, aN, aO, aP, aQ, D, aR, E int32
	var F, aS, G, e, aT, l, H, aU, I, J, aV, b, R, K, aW, aX int32
	var aY, aZ, a0, S, a1, a2, a3, a4, a5, T, a6, a7, a8, a9, ba, U int32
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = 16
	s = -16711936
	g = 8
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+240))
	V = 1
	W = ac >> (uint(V) % 32)
	f = l2
	n = Y ^ (int32(uint32((L^base.I32_rotr(L, r))&s)>>(uint(g)%32)) ^ base.I32_rotr(L, g))
	o = ab ^ (int32(uint32((P^base.I32_rotr(P, r))&s)>>(uint(g)%32)) ^ base.I32_rotr(P, g))
	p = Z ^ (int32(uint32((N^base.I32_rotr(N, r))&s)>>(uint(g)%32)) ^ base.I32_rotr(N, g))
	q = aa ^ (int32(uint32((O^base.I32_rotr(O, r))&s)>>(uint(g)%32)) ^ base.I32_rotr(O, g))
	Q = W - V
	for {
		ad = *(*int32)(unsafe.Add(a, uint32(f+28)))
		t = 255
		u = 2
		ae = *(*int32)(unsafe.Add(a, uint32(p&t<<(uint(u)%32))+uint32(_consts[72])))
		v = 6
		c = 1020
		af = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(v)%32))&c)+uint32(_consts[73])))
		w = 14
		ag = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(w)%32))&c)+uint32(_consts[74])))
		x = 22
		ah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(x)%32))&c)+uint32(_consts[75])))
		h = ad ^ (ae ^ (af ^ (ag ^ ah)))
		ai = *(*int32)(unsafe.Add(a, uint32(f+24)))
		aj = *(*int32)(unsafe.Add(a, uint32(q&t<<(uint(u)%32))+uint32(_consts[72])))
		ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(v)%32))&c)+uint32(_consts[73])))
		al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(w)%32))&c)+uint32(_consts[74])))
		am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(x)%32))&c)+uint32(_consts[75])))
		i = ai ^ (aj ^ (ak ^ (al ^ am)))
		an = *(*int32)(unsafe.Add(a, uint32(f+20)))
		ao = *(*int32)(unsafe.Add(a, uint32(o&t<<(uint(u)%32))+uint32(_consts[72])))
		ap = *(*int32)(unsafe.Add(a, uint32(int32(uint32(n)>>(uint(v)%32))&c)+uint32(_consts[73])))
		aq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(w)%32))&c)+uint32(_consts[74])))
		ar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(x)%32))&c)+uint32(_consts[75])))
		j = an ^ (ao ^ (ap ^ (aq ^ ar)))
		as = *(*int32)(unsafe.Add(a, uint32(f+16)))
		at = *(*int32)(unsafe.Add(a, uint32(n&t<<(uint(u)%32))+uint32(_consts[72])))
		au = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>(uint(v)%32))&c)+uint32(_consts[73])))
		av = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>(uint(w)%32))&c)+uint32(_consts[74])))
		aw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(o)>>(uint(x)%32))&c)+uint32(_consts[75])))
		k = as ^ (at ^ (au ^ (av ^ aw)))
		if Q != 0 {
			ax = *(*int32)(unsafe.Add(a, uint32(f+44)))
			y = 255
			z = 2
			ay = *(*int32)(unsafe.Add(a, uint32(i&y<<(uint(z)%32))+uint32(_consts[72])))
			A = 6
			d = 1020
			az = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(A)%32))&d)+uint32(_consts[73])))
			B = 14
			aA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(B)%32))&d)+uint32(_consts[74])))
			C = 22
			aB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(C)%32))&d)+uint32(_consts[75])))
			aC = *(*int32)(unsafe.Add(a, uint32(f+40)))
			aD = *(*int32)(unsafe.Add(a, uint32(j&y<<(uint(z)%32))+uint32(_consts[72])))
			aE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(A)%32))&d)+uint32(_consts[73])))
			aF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(B)%32))&d)+uint32(_consts[74])))
			aG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(C)%32))&d)+uint32(_consts[75])))
			aH = *(*int32)(unsafe.Add(a, uint32(f+36)))
			aI = *(*int32)(unsafe.Add(a, uint32(k&y<<(uint(z)%32))+uint32(_consts[72])))
			aJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(A)%32))&d)+uint32(_consts[73])))
			aK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(B)%32))&d)+uint32(_consts[74])))
			aL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(C)%32))&d)+uint32(_consts[75])))
			X = f + 32
			aM = *(*int32)(unsafe.Add(a, uint32(X)))
			aN = *(*int32)(unsafe.Add(a, uint32(h&y<<(uint(z)%32))+uint32(_consts[72])))
			aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(A)%32))&d)+uint32(_consts[73])))
			aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(B)%32))&d)+uint32(_consts[74])))
			aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(C)%32))&d)+uint32(_consts[75])))
			f = X
			n = ax ^ (ay ^ (az ^ (aA ^ aB)))
			o = aM ^ (aN ^ (aO ^ (aP ^ aQ)))
			p = aC ^ (aD ^ (aE ^ (aF ^ aG)))
			q = aH ^ (aI ^ (aJ ^ (aK ^ aL)))
			Q = Q - 1
			continue
		}
		break
		break
	}
	D = l2 + W<<5
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 255
	F = 2
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h&E<<(uint(F)%32))+uint32(_consts[74]))))
	G = 14
	e = 1020
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(G)%32))&e)+uint32(_consts[76]))))
	l = 16
	H = 22
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(H)%32))&e)+uint32(_consts[77]))))
	I = 24
	J = 6
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(J)%32))&e)+uint32(_consts[78]))))
	b = 8
	R = aR ^ (aS | (aT<<(uint(l)%32) | aU<<(uint(I)%32) | aV<<(uint(b)%32)))
	K = -16711936
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((R^base.I32_rotr(R, l))&K)>>(uint(b)%32)) ^ base.I32_rotr(R, b)
	aW = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(k&E<<(uint(F)%32))+uint32(_consts[74]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(G)%32))&e)+uint32(_consts[76]))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(H)%32))&e)+uint32(_consts[77]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(J)%32))&e)+uint32(_consts[78]))))
	S = aW ^ (aX | (aY<<(uint(l)%32) | aZ<<(uint(I)%32) | a0<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((S^base.I32_rotr(S, l))&K)>>(uint(b)%32)) ^ base.I32_rotr(S, b)
	a1 = *(*int32)(unsafe.Add(a, uint32(D+b)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(j&E<<(uint(F)%32))+uint32(_consts[74]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(G)%32))&e)+uint32(_consts[76]))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(H)%32))&e)+uint32(_consts[77]))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(J)%32))&e)+uint32(_consts[78]))))
	T = a1 ^ (a2 | (a3<<(uint(l)%32) | a4<<(uint(I)%32) | a5<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((T^base.I32_rotr(T, l))&K)>>(uint(b)%32)) ^ base.I32_rotr(T, b)
	a6 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i&E<<(uint(F)%32))+uint32(_consts[74]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k)>>(uint(G)%32))&e)+uint32(_consts[76]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(H)%32))&e)+uint32(_consts[77]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(J)%32))&e)+uint32(_consts[78]))))
	U = a6 ^ (a7 | (a8<<(uint(l)%32) | a9<<(uint(I)%32) | ba<<(uint(b)%32)))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((U^base.I32_rotr(U, l))&K)>>(uint(b)%32)) ^ base.I32_rotr(U, b)
	return
}
func Fn18695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, ar, J, V, b, e, l, n, o, p, q, r, s, u, v, w int32
	var x, y, z, A, as, at, au, av, W, aw, X, Y, ax, Z, ay, az int32
	var aA, I, aB, aC, aD, B, C, D, E, F, G, H, f, g, h, i int32
	var j, k, t, aa, ab, ac, aE, ad, N, ae, aF, aG, K, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, af, aP, aQ, aR, aS, ag, ah, ai, aT, aU, aj int32
	var aV, aW, aX, ak, al, aY, aZ, O, a0, a1, a2, a3, P, am, a4, a5 int32
	var a6, a7, a8, an, a9, ao, ba, bb, L, ap, aq, bc, bd, be, bf, bg int32
	var Q, bh, R, bi, S, bj, bk, T, bl, bm, bn, bo, U, bp, bq, c int32
	d = 0
	ar = m.G0
	J = ar - 16
	m.G0 = J
	if l1 == d {
		c = 1
		goto b
	}
	if l0 == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V != 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
	}
g:
	c = 1
b:
	m.G0 = J + 16
	return c
m:
	c = 0
	goto b
n:
	b = l1
	e = V
	l = d
	n = d
	o = d
	p = d
	q = d
	r = d
	s = d
	u = d
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch as - 99 {
	case 0:
		goto p
	default:
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		t = A
	case 6:
		goto q
	case 8:
		goto r
	case 9:
		goto s
	case 13:
		goto t
	case 16:
		goto u
	}
c:
	aa = b + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab != 0 {
		b = aa
		e = ab
		l = B
		n = C
		o = D
		p = E
		q = F
		r = G
		s = H
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		A = t
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = aE
w:
	if f == 0 {
		goto f
	}
	N = 0
	ae = l0 + 4
	aF = Fn17137(m, ae, f, t, ad)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = N
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(ae)))
	if K == 0 {
		c = N
		goto b
	}
	aH = Fn15168(m, K, 9054071)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto f
	}
	aJ = Fn15168(m, K, 9054163)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		goto f
	}
	aL = Fn15168(m, K, 9054113)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8985557, 243, 8529789)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 57, 260, af, af)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = N
	goto b
d:
	Fn15026(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15027(m, 8967945, I, 8611640)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	Fn15028(m, 57, 252, 8909657, J)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = 0
	goto b
x:
	if n == 0 {
		B = l
		C = b
		D = o
		E = p
		F = q
		G = r
		H = s
		f = u
		g = v
		h = w
		i = x
		j = y
		k = b
		t = A
		goto c
	}
	I = 125
	goto d
e:
	B = l
	C = n
	D = o
	E = p
	F = q
	G = r
	H = s
	f = u
	g = v
	h = w
	i = x
	j = y
	k = z
	t = A
	goto c
u:
	aA = Fn28015(m, 8473307, e+1)
	a = m.M
	if aA == 0 {
		goto x
	}
	goto e
t:
	az = Fn28015(m, 8549721, e+1)
	a = m.M
	if az != 0 {
		goto e
	}
	if o == 0 {
		B = l
		C = n
		D = b
		E = p
		F = q
		G = r
		H = s
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		t = b
		goto c
	}
	I = 114
	goto d
s:
	ay = Fn28015(m, 8715699, e+1)
	a = m.M
	if ay != 0 {
		goto e
	}
	if p == 0 {
		B = l
		C = n
		D = o
		E = b
		F = q
		G = r
		H = s
		f = u
		g = v
		h = w
		i = x
		j = b
		k = z
		t = A
		goto c
	}
	I = 103
	goto d
r:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch av - 100 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		t = A
		goto c
	}
q:
	au = Fn28015(m, 8419011, e+1)
	a = m.M
	if au != 0 {
		goto e
	}
	if s == 0 {
		B = l
		C = n
		D = o
		E = p
		F = q
		G = r
		H = b
		f = u
		g = b
		h = w
		i = x
		j = y
		k = z
		t = A
		goto c
	}
	I = 65
	goto d
p:
	at = Fn28015(m, 8608071, e+1)
	a = m.M
	if at != 0 {
		goto e
	}
	if l == 0 {
		B = b
		C = n
		D = o
		E = p
		F = q
		G = r
		H = s
		f = b
		g = v
		h = w
		i = x
		j = y
		k = z
		t = A
		goto c
	}
	I = 54
	goto d
z:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if Y != 121 {
		goto A
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	Z = ax
B:
	if Z != 0 {
		goto e
	}
	if q == 0 {
		B = l
		C = n
		D = o
		E = p
		F = b
		G = r
		H = s
		f = u
		g = v
		h = w
		i = b
		j = y
		k = z
		t = A
		goto c
	}
	I = 91
	goto d
y:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W != 114 {
		goto C
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	X = aw
D:
	if X != 0 {
		goto e
	}
	if r == 0 {
		B = l
		C = n
		D = o
		E = p
		F = q
		G = b
		H = s
		f = u
		g = v
		h = b
		i = x
		j = y
		k = z
		t = A
		goto c
	}
	I = 80
	goto d
C:
	X = 114 - W
	goto D
A:
	Z = 121 - Y
	goto B
a:
	return 0
v:
	ad = 0
	goto w
f:
	if i == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15910(m, aQ, aR, 8985557, 144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	ag = 0
	ah = l0 + 12
	ai = l0 + 16
	aT = Fn15993(m, i, ah, ag, ai)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == 0 {
		c = ag
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aj == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aV == 0 {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aW == aX {
		goto h
	}
	ak = 183
	al = 105
F:
	Fn15026(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn15027(m, 8985557, ak, 8406994)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	O = 0
	Fn15028(m, 57, al, O, O)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = O
	goto b
h:
	if k == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, a1, a2, 8985557, 144)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	P = 0
	am = l0 + 24
	a4 = Fn15993(m, k, l0+20, P, am)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		c = P
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 13 < uint32(a6) {
		goto i
	}
	Fn15026(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn15027(m, 8985557, 257, 8529789)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	an = 0
	Fn15028(m, 57, 112, an, an)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = P
	goto b
E:
	ak = 179
	al = 128
	goto F
i:
	if h == 0 {
		goto j
	}
	ao = l0 + 36
	ba = Fn15979(m, h, ao)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto G
	}
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if L == 0 {
		goto j
	}
	if L&(L-1) != 0 {
		goto k
	}
	ap = base.I32_ctz(L)
	if 24 < uint32(ap) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ap
j:
	if j == 0 {
		goto l
	}
	aq = l0 + 44
	bc = Fn15979(m, j, aq)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == 0 {
		goto H
	}
	be = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(be) < 8 {
		goto l
	}
	Fn15026(m)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	Fn15027(m, 8985557, 280, 8529789)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Q = 0
	Fn15028(m, 57, 257, Q, Q)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = Q
	goto b
k:
	Fn15026(m)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn15027(m, 8985557, 269, 8529789)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	U = 0
	Fn15028(m, 57, 256, U, U)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	c = U
	goto b
G:
	c = 0
	goto b
l:
	if g == 0 {
		goto g
	}
	R = l0 + 28
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	S = l0 + 32
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	Fn15910(m, bi, bj, 8985557, 144)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	bl = Fn15993(m, g, R, T, S)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto g
	}
	c = 0
	goto b
H:
	c = 0
	goto b
	goto g
}
func Fn18842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, aD, S, ah, b, d, p, y, q, r, s, t, u, v, w, z int32
	var A, B, x, C, D, E, F, G, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, ai, aj, aO, W, aP, R, aQ, aR, aS, H, e, I, J, K int32
	var L, N, O, P, f, g, h, Q, j, k, l, n, o, ak, al, aT int32
	var X, T, Y, aU, Z, aV, am, an, aW, ao, U, aa, aX, ab, aY, ap int32
	var aq, aZ, ar, V, ac, a0, ad, a1, as, at, a2, au, ae, av, a3, a4 int32
	var af, a5, a6, a7, a8, a9, ba, bb, aw, bc, ag, ax, bd, be, bf, ay int32
	var bg, bh, bi, bj, bk, az, bl, bm, bn, bo, aA, bp, aB, bq, br, bs int32
	var bt, aC, bu, i int32
	c = 0
	aD = m.G0
	S = aD - 16
	m.G0 = S
	if l0 == c {
		goto m
	}
	if l1 == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == 0 {
		goto f
	}
	b = l1
	d = ah
	p = c
	y = c
	q = c
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	z = c
	A = c
	B = c
	x = c
	C = c
	D = c
	E = c
	F = c
	G = c
n:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch aE - 100 {
	case 0:
		goto o
	default:
		H = p
		e = y
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
	case 3:
		goto p
	case 4:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 15:
		goto t
	case 16:
		goto u
	}
c:
	ak = b + 20
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al != 0 {
		b = ak
		d = al
		p = H
		y = e
		q = I
		r = J
		s = K
		t = L
		u = N
		v = O
		w = P
		z = f
		A = g
		B = h
		x = Q
		C = j
		D = k
		E = l
		F = n
		G = o
		goto n
	}
	if h != 0 {
		goto v
	}
w:
	if j == 0 {
		goto h
	}
	a6 = Fn15974(m, j, l0+28)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	i = 0
b:
	m.G0 = S + 16
	return i
m:
	i = 0
	goto b
f:
	i = 1
	goto b
e:
	Fn15026(m)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn15027(m, 8966173, R, 8614934)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	Fn15028(m, 57, 252, 8909657, S)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = 0
	goto b
x:
	if q == 0 {
		H = p
		e = y
		I = b
		J = r
		K = s
		L = t
		N = u
		O = v
		P = w
		f = z
		g = A
		h = b
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 453
	goto e
d:
	H = p
	e = y
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	P = w
	f = z
	g = A
	h = B
	Q = x
	j = C
	k = D
	l = E
	n = F
	o = G
	goto c
u:
	aP = Fn28015(m, 8816333, d+1)
	a = m.M
	if aP == 0 {
		goto x
	}
	goto d
t:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aN != 101 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ai != 101 {
		goto y
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aj != 100 {
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	W = aO
i:
	if W != 0 {
		goto d
	}
	if x == 0 {
		H = p
		e = b
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = b
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 427
	goto e
s:
	aM = Fn28015(m, 8507953, d+1)
	a = m.M
	if aM != 0 {
		goto d
	}
	if r == 0 {
		H = p
		e = y
		I = q
		J = b
		K = s
		L = t
		N = u
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = b
		goto c
	}
	R = 412
	goto e
r:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch aI - 98 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		H = p
		e = y
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	case 16:
		goto C
	}
q:
	aH = Fn28015(m, 8418710, d+1)
	a = m.M
	if aH != 0 {
		goto d
	}
	if v == 0 {
		H = p
		e = y
		I = q
		J = r
		K = s
		L = t
		N = u
		O = b
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = b
		l = E
		n = F
		o = G
		goto c
	}
	R = 363
	goto e
p:
	aG = Fn28015(m, 8418710, d+1)
	a = m.M
	if aG != 0 {
		goto d
	}
	if w == 0 {
		H = p
		e = y
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		P = b
		f = z
		g = A
		h = B
		Q = x
		j = b
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 352
	goto e
o:
	aF = Fn28015(m, 8445725, d+1)
	a = m.M
	if aF != 0 {
		goto d
	}
	if p == 0 {
		H = b
		e = y
		I = q
		J = r
		K = s
		L = t
		N = u
		O = v
		P = w
		f = b
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 341
	goto e
C:
	aL = Fn28015(m, 8549722, d+2)
	a = m.M
	if aL != 0 {
		goto d
	}
	if s == 0 {
		H = p
		e = y
		I = q
		J = r
		K = b
		L = t
		N = u
		O = v
		P = w
		f = z
		g = b
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = F
		o = G
		goto c
	}
	R = 400
	goto e
B:
	aK = Fn28015(m, 8599124, d+2)
	a = m.M
	if aK != 0 {
		goto d
	}
	if t == 0 {
		H = p
		e = y
		I = q
		J = r
		K = s
		L = b
		N = u
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = E
		n = b
		o = G
		goto c
	}
	R = 389
	goto e
A:
	aJ = Fn28015(m, 8508034, d+2)
	a = m.M
	if aJ != 0 {
		goto d
	}
	if u == 0 {
		H = p
		e = y
		I = q
		J = r
		K = s
		L = t
		N = b
		O = v
		P = w
		f = z
		g = A
		h = B
		Q = x
		j = C
		k = D
		l = b
		n = F
		o = G
		goto c
	}
	R = 378
	goto e
y:
	W = 101 - ai
	goto i
z:
	W = 100 - aj
	goto i
a:
	return 0
v:
	aT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aT != 4 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = 8472840
	Y = X
D:
	aU = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	Z = Fn15868(m, aU)
	a = m.M
	aV = int32(*(*int8)(unsafe.Add(a, uint32(Y))))
	am = Fn15868(m, aV)
	a = m.M
	if Z != am {
		ao = am
		goto E
	}
	an = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if aW != 0 {
		T = T + an
		Y = Y + an
		goto D
	}
	ao = Z
E:
	if Z-ao == 0 {
		ae = 23689280
		goto k
	}
	U = 9179023
	aa = X
F:
	aX = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	ab = Fn15868(m, aX)
	a = m.M
	aY = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	ap = Fn15868(m, aY)
	a = m.M
	if ab != ap {
		ar = ap
		goto G
	}
	aq = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aZ != 0 {
		U = U + aq
		aa = aa + aq
		goto F
	}
	ar = ab
G:
	if ab-ar == 0 {
		ae = 23689288
		goto k
	}
	V = 9191281
	ac = X
H:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	ad = Fn15868(m, a0)
	a = m.M
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	as = Fn15868(m, a1)
	a = m.M
	if ad != as {
		au = as
		goto I
	}
	at = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a2 != 0 {
		V = V + at
		ac = ac + at
		goto H
	}
	au = ad
I:
	if ad-au != 0 {
		goto j
	}
	ae = 23689296
k:
	av = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if av != -1 {
		goto J
	}
j:
	Fn15026(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn15027(m, 8977656, 522, 8531013)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	af = 0
	Fn15028(m, 57, 524550, af, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = af
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = av
	goto w
h:
	if n == 0 {
		goto K
	}
	a8 = Fn15974(m, n, l0+36)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		i = 0
		goto b
	}
K:
	if k == 0 {
		goto L
	}
	ba = Fn15974(m, k, l0+40)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		i = 0
		goto b
	}
L:
	if e == 0 {
		goto g
	}
	aw = 0
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bc != 5 {
		i = aw
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15910(m, bd, be, 8977656, 494)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	if ax == 0 {
		goto g
	}
	if ag == 0 {
		goto g
	}
	ay = Fn15922(m, ax, ag, 8977656, 498)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay
	if ay == 0 {
		i = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ag
g:
	if l == 0 {
		goto M
	}
	bh = Fn15979(m, l, l0+12)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		i = 0
		goto b
	}
M:
	if o == 0 {
		goto N
	}
	bj = Fn15979(m, o, l0+16)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if bj == 0 {
		i = 0
		goto b
	}
N:
	if f != 0 {
		goto O
	}
l:
	if g == 0 {
		goto f
	}
	aB = 0
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bq != 4 {
		i = aB
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15908(m, br, 8977656, 567)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = Fn15919(m, bt, 8977656, 568)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = aC
	if aC == 0 {
		i = aB
		goto b
	}
	goto f
O:
	az = 0
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if bl != 4 {
		i = az
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15908(m, bm, 8977656, 558)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = Fn15919(m, bo, 8977656, 559)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aA
	if aA == 0 {
		i = az
		goto b
	}
	goto l
	goto l
}
func Fn20292(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, D, E, F, G, H, d, s, h, I, J, K, L, N, O, P int32
	var Q, R, S, e, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, b, c, ap, j, t, u int32
	var aq, ar, k, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, f, i int32
	var aT, aU, g, v, aV, l, n, aW, aX, aY, w, x, y, aZ, a0, a1 int32
	var o, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, p, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, z, q, bp, bq, br, bs, bt int32
	var bu int32
	var A, bv, B, bw, C, bx int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = N, P, ah, aj, aw, ay, aN, aP, a6, a8, bg, bi, bs
	r = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < r {
		goto l
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if F&16 != 0 {
		goto m
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch ao {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
b:
	bu = m.G0
	m.G0 = bu + 32
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	H = G & 239
	*(*uint8)(unsafe.Add(a, uint32(l1)+5)) = uint8(H)
	d = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		goto q
	}
r:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+356))
	if uint32(T) <= uint32(d) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(U) <= uint32(d) {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(d) < uint32(X) {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = d
	Fn20292(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	goto b
q:
	h = s - 8
	A = *(*int64)(unsafe.Add(a, uint32(h)))
	if 2 <= uint64(A) {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	if I != 0 {
		goto u
	}
v:
	R = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[R].(func(*base.Module, int32))(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto r
t:
	*(*int64)(unsafe.Add(a, uint32(h))) = A - 1
	goto w
u:
	J = *(*int32)(unsafe.Add(a, _consts[81]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		N = 25704416
		O = *(*int32)(unsafe.Add(a, _consts[82]))
		*(*int32)(unsafe.Add(a, _consts[82])) = O - K
		P = 25704452
		Q = *(*int32)(unsafe.Add(a, _consts[83]))
		*(*int32)(unsafe.Add(a, _consts[83])) = Q - 1
		goto v
	}
a:
	return
f:
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	if ad != 0 {
		goto x
	}
y:
	al = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[al].(func(*base.Module, int32))(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn20292(m, l0, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if aa == 0 {
		goto f
	}
	Fn19923(m, e, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn20292(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
s:
	V = *(*int32)(unsafe.Add(a, uint32(e)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+344)) = d
	Fn20292(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
x:
	ae = *(*int32)(unsafe.Add(a, _consts[81]))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = 25704416
	ai = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ai - af
	aj = 25704452
	ak = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = ak - 1
	goto y
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	bp = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bp - 1
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto b
n:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aU
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f == v {
		goto z
	}
	l = v
A:
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if f == n {
		goto B
	}
	if n != 0 {
		l = n
		goto A
	}
h:
	Fn20280(m, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if aY != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	Fn19977(m, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+228))
	bx = *(*int64)(unsafe.Add(a, uint32(a0)+16))
	if bx != 0 {
		goto d
	}
	Fn20041(m, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o != 0 {
		goto C
	}
D:
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if p != 0 {
		goto E
	}
F:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if bm&4 == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bn != 0 {
		goto i
	}
	Fn20044(m, i)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	goto b
o:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if ap != 0 {
		goto G
	}
H:
	Fn20297(m, c, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if k != 0 {
		goto I
	}
J:
	if c == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aC) <= uint32(b) {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(aD) <= uint32(b) {
		goto K
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(aF) {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto b
G:
	bv = *(*int64)(unsafe.Add(a, uint32(c)+536))
	j = b + 152
	t = r
	B = bv
L:
	bw = *(*int64)(unsafe.Add(a, uint32(j)))
	C = bw + B
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = C
	u = t + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if uint32(u) < uint32(aq) {
		j = j + 88
		t = u
		B = C
		goto L
	}
	goto H
I:
	as = *(*int32)(unsafe.Add(a, _consts[79]))
	if as != 0 {
		goto M
	}
N:
	aA = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[aA].(func(*base.Module, int32))(m, k)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto J
M:
	at = *(*int32)(unsafe.Add(a, _consts[81]))
	au = m.T0[at].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 25704416
	ax = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = ax - au
	ay = 25704452
	az = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = az - 1
	goto N
j:
	aJ = *(*int32)(unsafe.Add(a, _consts[79]))
	if aJ != 0 {
		goto O
	}
P:
	aR = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[aR].(func(*base.Module, int32))(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
k:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aH == 0 {
		goto j
	}
	Fn19923(m, c, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto e
K:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto e
O:
	aK = *(*int32)(unsafe.Add(a, _consts[81]))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 25704416
	aO = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aO - aL
	aP = 25704452
	aQ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = aQ - 1
	goto P
z:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aV
	goto h
B:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aW
	goto h
C:
	a2 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a2 != 0 {
		goto Q
	}
R:
	ba = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[ba].(func(*base.Module, int32))(m, o)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto D
Q:
	a3 = *(*int32)(unsafe.Add(a, _consts[81]))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = 25704416
	a7 = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = a7 - a4
	a8 = 25704452
	a9 = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = a9 - 1
	goto R
E:
	bc = *(*int32)(unsafe.Add(a, _consts[79]))
	if bc != 0 {
		goto S
	}
T:
	bk = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bk].(func(*base.Module, int32))(m, p)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto F
S:
	bd = *(*int32)(unsafe.Add(a, _consts[81]))
	be = m.T0[bd].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 25704416
	bh = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bh - be
	bi = 25704452
	bj = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bj - 1
	goto T
}
func Fn20335(m *base.Module, l0 int32) int32 {
	a := m.M
	var b6, c, b7, b8, b9, ca, bc, cb, bd, be, cc, cd, ce, bf, d, cf int32
	var an, ao, e, h, u, bg, cg, bh, ch, ci, f, cj, v, w, ap, Q int32
	var ck, aq, ar, cl, cm, bi, bj, o, as, R, bk, cn, bl, bm, co, cp int32
	var cq, bn, S, bo, bp, at, au, bq, cr, av, br, aw, j, cs, ct, cu int32
	var cv, cw, cx, cy, cz, ax, T, x, ay, y, p, bs, z, bt, bu, cA int32
	var cB, cC, cD, az, aA, aB, bv, U, V, W, bw, aC, aD, aE, l, bx int32
	var n, cE, cF, g, cG, A, B, aF, X, cH, aG, aH, cI, cJ, by, bz int32
	var q, aI, Y, bA, cK, bB, bC, cL, cM, cN, bD, Z, bE, bF, aJ, aK int32
	var bG, cO, aL, bH, aM, k, cP, cQ, cR, cS, cT, cU, cV, cW, aN, aa int32
	var C, aO, D, r, bI, E, bJ, bK, cX, cY, cZ, c0, aP, aQ, aR, bL int32
	var bM, bN, bO, c1, aS, aT, aU, ab, F, aV, G, s, bP, H, bQ, bR int32
	var c2, c3, c4, c5, aW, aX, aY, bS, ac, ad, ae, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, t, af, I, bT, bU, dh, di, dj, dk, bV int32
	var bW, dl, dm, dn, do, dp, dq, dr, ds, dt, du, J int32
	var bX, bY, bZ, aZ, b, a0, b0, ag, K, a1, a2, ah, ai, b1, a3, a4 int64
	var i, a5, b2, aj, L, a6, a7, b3, b4, a8, a9, ak, N, ba, bb, al int64
	var am, O, P, dv, b5, dw, dx int64
	_, _, _, _ = db, dd, dp, dr
	b6 = m.G0
	c = b6 - 16
	m.G0 = c
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b8 == 0 {
		goto g
	}
h:
	bd = l0 + 40
	be = Fn20340(m, l0+72, bd)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if be != 0 {
		J = be
		goto b
	}
	bX = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bf = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	bY = base.I64_extend_i32_s(bf)
	d = Fn19930(m, bY)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	bZ = base.I64_rem_s(bX, bY)
	ao = 0
	aZ = bX - bZ
	e = bf
	h = cd
	u = base.I32_wrap_i64(bZ)
j:
	bg = 1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = cg + bg
	b = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(b) <= 127 {
		goto k
	}
	if uint64(b) <= 16383 {
		goto l
	}
	f = c + 6
	if uint64(b) <= 72057594037927935 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(b)
	aw = base.I32_wrap_i64(b)
	j = 128
	cs = int32(uint32(aw)>>8) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(cs)
	ct = int32(uint32(aw)>>15) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(ct)
	cu = int32(uint32(aw)>>22) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(cu)
	cv = base.I32_wrap_i64(int64(uint64(b)>>29)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cv)
	cw = base.I32_wrap_i64(int64(uint64(b)>>36)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(cw)
	cx = base.I32_wrap_i64(int64(uint64(b)>>43)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cx)
	cy = base.I32_wrap_i64(int64(uint64(b)>>50)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cy)
	cz = base.I32_wrap_i64(int64(uint64(b)>>57)) | j
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cz)
	ax = 9
n:
	if 0 < ax {
		T = ax
		goto c
	}
	U = u
	V = ao
	ah = 0
	W = u
	ai = aZ
d:
	bw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bw != 0 {
		goto o
	}
	t = U
	af = V
	O = ah
	I = W
	P = ai
p:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bT
	if af == bT {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = P + base.I64_extend_i32_s(t)
	dx = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dx + O
	if d == 0 {
		J = af
		goto b
	}
	bW = af
r:
	dl = *(*int32)(unsafe.Add(a, _consts[79]))
	if dl != 0 {
		goto s
	}
t:
	dt = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[dt].(func(*base.Module, int32))(m, d)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	J = bW
b:
	m.G0 = c + 16
	return J
g:
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+24))
	bc = Fn20401(m, ca, l0+120)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if bc != 0 {
		J = bc
		goto b
	}
	goto h
a:
	return 0
i:
	an = 0
	ao = 7
	aZ = 0
	e = an
	h = an
	u = an
	goto j
c:
	x = u
	ay = ao
	ag = 0
	y = T
	p = u
	K = aZ
u:
	if ay != 0 {
		U = x
		V = ay
		ah = ag
		W = p
		ai = K
		goto d
	}
	bs = e - x
	if y < bs {
		goto v
	}
	z = bs
w:
	if z != 0 {
		goto x
	}
y:
	bt = x + z
	if e == bt {
		goto z
	}
	az = bt
	aA = 0
	a1 = ag
	aB = p
	a2 = K
A:
	bv = y - z
	if 0 < bv {
		x = az
		ay = aA
		ag = a1
		y = bv
		p = aB
		K = a2
		goto u
	}
	U = az
	V = aA
	ah = a1
	W = aB
	ai = a2
	goto d
k:
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(b)
	T = bg
	goto c
l:
	bh = base.I32_wrap_i64(b)
	ch = bh & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(ch)
	ci = int32(uint32(bh)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(ci)
	T = 2
	goto c
m:
	cj = m.G0
	v = cj - 16
	a0 = b
	w = 1
	ap = v + 3
	Q = 0
B:
	ck = base.I32_wrap_i64(a0) | 128
	*(*uint8)(unsafe.Add(a, uint32(Q+(v+6)))) = uint8(ck)
	aq = 1
	ar = Q + aq
	b0 = int64(uint64(a0) >> 7)
	if b0 != 0 {
		a0 = b0
		w = w + aq
		ap = ap + aq
		Q = ar
		goto B
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	cm = cl & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(cm)
	bi = w & 3
	bj = 0
	if 4 <= uint32(w) {
		goto C
	}
	bo = Q
	bp = bj
D:
	at = f + bp
	au = v + 6 + bo
	bq = bi
E:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(cr)
	av = 1
	br = bq - av
	if br != 0 {
		at = at + av
		au = au - av
		bq = br
		goto E
	}
F:
	ax = ar
	goto n
C:
	o = ap
	as = bj
G:
	R = f + as
	bk = 3
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(o+bk))))
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(cn)
	bl = 1
	bm = 2
	co = int32(*(*uint8)(unsafe.Add(a, uint32(o+bm))))
	*(*uint8)(unsafe.Add(a, uint32(R+bl))) = uint8(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(o+bl))))
	*(*uint8)(unsafe.Add(a, uint32(R+bm))) = uint8(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(R+bk))) = uint8(cq)
	bn = 4
	S = as + bn
	if w&-4 != S {
		o = o - bn
		as = S
		goto G
	}
	if bi == 0 {
		goto F
	}
	bo = S ^ -1 + ar
	bp = S
	goto D
v:
	z = y
	goto w
x:
	base.MemoryCopy(m, x+d, c+6+(T-y), z)
	goto y
z:
	bu = e - p
	cA = *(*int32)(unsafe.Add(a, uint32(h)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	cC = m.T0[cB].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, p+d, bu, K+base.I64_extend_i32_s(p))
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	az = 0
	aA = cC
	a1 = ag + base.I64_extend_i32_s(bu)
	aB = 0
	a2 = K + base.I64_extend_i32_s(e)
	goto A
o:
	b1 = base.I64_extend_i32_s(e)
	aC = U
	aD = V
	a3 = ah
	aE = W
	a4 = ai
	l = bw
H:
	bx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(n) <= 127 {
		goto I
	}
	if uint32(n) <= 16383 {
		goto J
	}
	g = c + 6
	i = base.I64_extend_i32_s(n)
	if uint64(i) <= 72057594037927935 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(i)
	aM = base.I32_wrap_i64(i)
	k = 128
	cP = int32(uint32(aM)>>8) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(cP)
	cQ = int32(uint32(aM)>>15) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+6)) = uint8(cQ)
	cR = int32(uint32(aM)>>22) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(cR)
	cS = base.I32_wrap_i64(int64(uint64(i)>>29)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(cS)
	cT = base.I32_wrap_i64(int64(uint64(i)>>36)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(cT)
	cU = base.I32_wrap_i64(int64(uint64(i)>>43)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(cU)
	cV = base.I32_wrap_i64(int64(uint64(i)>>50)) | k
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(cV)
	cW = base.I32_wrap_i64(int64(uint64(i)>>57)) | k
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(cW)
	aN = 9
L:
	if aN <= 0 {
		aS = aC
		aT = aD
		a8 = a3
		aU = aE
		a9 = a4
		ab = n
		goto M
	}
	aa = aN
e:
	C = aC
	aO = aD
	aj = a3
	D = aa
	r = aE
	L = a4
N:
	if aO == 0 {
		goto O
	}
	bM = C
	bN = aO
	b3 = aj
	bO = r
	b4 = L
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	aS = bM
	aT = bN
	a8 = b3
	aU = bO
	a9 = b4
	ab = c1
M:
	if ab <= 0 {
		ac = aS
		ad = aT
		al = a8
		ae = aU
		am = a9
		goto f
	}
	F = aS
	aV = aT
	ak = a8
	G = ab
	s = aU
	N = a9
Q:
	if aV != 0 {
		ac = F
		ad = aV
		al = ak
		ae = s
		am = N
		goto f
	}
	bP = e - F
	if G < bP {
		goto R
	}
	H = bP
S:
	if H != 0 {
		goto T
	}
U:
	bQ = F + H
	if e == bQ {
		goto V
	}
	aW = bQ
	aX = 0
	ba = ak
	aY = s
	bb = N
W:
	bS = G - H
	if 0 < bS {
		F = aW
		aV = aX
		ak = ba
		G = bS
		s = aY
		N = bb
		goto Q
	}
	ac = aW
	ad = aX
	al = ba
	ae = aY
	am = bb
f:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c6 == 0 {
		goto X
	}
Y:
	if bx != 0 {
		aC = ac
		aD = ad
		a3 = al
		aE = ae
		a4 = am
		l = bx
		goto H
	}
	t = ac
	af = ad
	O = al
	I = ae
	P = am
	goto p
I:
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(n)
	aa = 1
	goto e
J:
	cE = n & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(cE)
	cF = int32(uint32(n)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(cF)
	aa = 2
	goto e
K:
	cG = m.G0
	A = cG - 16
	a5 = i
	B = 1
	aF = A + 3
	X = 0
Z:
	cH = base.I32_wrap_i64(a5) | 128
	*(*uint8)(unsafe.Add(a, uint32(X+(A+6)))) = uint8(cH)
	aG = 1
	aH = X + aG
	b2 = int64(uint64(a5) >> 7)
	if b2 != 0 {
		a5 = b2
		B = B + aG
		aF = aF + aG
		X = aH
		goto Z
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	cJ = cI & 127
	*(*uint8)(unsafe.Add(a, uint32(A)+6)) = uint8(cJ)
	by = B & 3
	bz = 0
	if 4 <= uint32(B) {
		goto aa
	}
	bE = X
	bF = bz
ab:
	aJ = g + bF
	aK = A + 6 + bE
	bG = by
ac:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cO)
	aL = 1
	bH = bG - aL
	if bH != 0 {
		aJ = aJ + aL
		aK = aK - aL
		bG = bH
		goto ac
	}
ad:
	aN = aH
	goto L
aa:
	q = aF
	aI = bz
ae:
	Y = g + aI
	bA = 3
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q+bA))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(cK)
	bB = 1
	bC = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(q+bC))))
	*(*uint8)(unsafe.Add(a, uint32(Y+bB))) = uint8(cL)
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(q+bB))))
	*(*uint8)(unsafe.Add(a, uint32(Y+bC))) = uint8(cM)
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(Y+bA))) = uint8(cN)
	bD = 4
	Z = aI + bD
	if B&-4 != Z {
		q = q - bD
		aI = Z
		goto ae
	}
	if by == 0 {
		goto ad
	}
	bE = Z ^ -1 + aH
	bF = Z
	goto ab
O:
	bI = e - C
	if D < bI {
		goto af
	}
	E = bI
ag:
	if E != 0 {
		goto ah
	}
ai:
	bJ = C + E
	if e == bJ {
		goto aj
	}
	aP = bJ
	aQ = 0
	a6 = aj
	aR = r
	a7 = L
ak:
	bL = D - E
	if 0 < bL {
		C = aP
		aO = aQ
		aj = a6
		D = bL
		r = aR
		L = a7
		goto N
	}
	bM = aP
	bN = aQ
	b3 = a6
	bO = aR
	b4 = a7
	goto P
af:
	E = D
	goto ag
ah:
	base.MemoryCopy(m, C+d, c+6+(aa-D), E)
	goto ai
aj:
	bK = e - r
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, r+d, bK, L+base.I64_extend_i32_s(r))
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aP = 0
	aQ = cZ
	a6 = aj + base.I64_extend_i32_s(bK)
	aR = 0
	a7 = L + b1
	goto ak
R:
	H = G
	goto S
T:
	base.MemoryCopy(m, F+d, l+8+(ab-G), H)
	goto U
V:
	bR = e - s
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	c4 = m.T0[c3].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, s+d, bR, N+base.I64_extend_i32_s(s))
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	aW = 0
	aX = c4
	ba = ak + base.I64_extend_i32_s(bR)
	aY = 0
	bb = N + b1
	goto W
X:
	c7 = *(*int32)(unsafe.Add(a, _consts[79]))
	if c7 != 0 {
		goto al
	}
am:
	df = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[df].(func(*base.Module, int32))(m, l)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto Y
al:
	c8 = *(*int32)(unsafe.Add(a, _consts[81]))
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = 25704416
	dc = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = dc - c9
	dd = 25704452
	de = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = de - 1
	goto am
q:
	if d == 0 {
		goto an
	}
	if I < t {
		goto ao
	}
	bV = 0
	b5 = O
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = P + base.I64_extend_i32_s(t)
	dw = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dw + b5
	bW = bV
	goto r
an:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = P + base.I64_extend_i32_s(t)
	dv = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = dv + O
	J = 0
	goto b
ao:
	bU = t - I
	dh = *(*int32)(unsafe.Add(a, uint32(h)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	dj = m.T0[di].(func(*base.Module, int32, int32, int32, int64) int32)(m, h, I+d, bU, P+base.I64_extend_i32_s(I))
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bV = dj
	b5 = O + base.I64_extend_i32_u(bU)
	goto ap
s:
	dm = *(*int32)(unsafe.Add(a, _consts[81]))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	dp = 25704416
	dq = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = dq - dn
	dr = 25704452
	ds = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = ds - 1
	goto t
}
func Fn21033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, ak, b, al, C, am, an, g, ao, ap, aq, r, c, ar, D, E int32
	var as, F, at, au, G, av, s, t, aw, H, ax, ay, I, az, aA, aB int32
	var u, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, v, e, l, aM, J int32
	var aN, w, aO, aP, x, aQ, K, aR, L, n, y, aS, aT, N, O, aU int32
	var aV, P, aW, o, aX, Q, R, p, q, S, T, z, U, V, h, aY int32
	var aZ, a0, a1, d, a2, a3, W, A, a4, f, a5 int32
	var X, a6, a7, a8, Y, a9 int64
	var Z, aa, ab, ba, bb, i, bc, bd, ac, ad, ae, be, af, ag, bf, ah float64
	var B, ai, bg, aj, j float64
	_, _ = aG, aI
	k = 0
	ak = m.G0
	b = ak - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	al = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	C = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l1, k)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	e = C
k:
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aM << 3
	if J != 0 {
		goto l
	}
m:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, l1, b+4)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if w != 0 {
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aP <= 0 {
		goto g
	}
	x = 0
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, x, b+24, b+16, b+8)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if K != 0 {
		d = K
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l3 <= L {
		i = float64(1)
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l4+L<<2)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	if y&8 != 0 {
		goto o
	}
	if y&36 != 0 {
		goto p
	}
	if y&18 == 0 {
		i = float64(0)
		goto d
	}
	bb = Fn19936(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	i = bb
d:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = l + aT<<3
	bc = *(*float64)(unsafe.Add(a, uint32(N)))
	*(*float64)(unsafe.Add(a, uint32(N))) = base.F64_add(i, bc)
	O = x + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if O < aU {
		x = O
		goto n
	}
q:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, l1, -1, b+24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if P != 0 {
		d = P
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o <= 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bd = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ac = base.F64_add(base.F64_div(base.F64_mul(base.F64_convert_i32_s(aX), float64(0.75)), bd), float64(0.25))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if o == 1 {
		goto s
	}
	ad = base.F64_mul(ac, float64(1.2))
	R = 0
	p = l
	q = Q
	ae = float64(0)
t:
	S = 8
	be = *(*float64)(unsafe.Add(a, uint32(q+S)))
	af = *(*float64)(unsafe.Add(a, uint32(p+S)))
	ag = float64(2.2)
	bf = *(*float64)(unsafe.Add(a, uint32(q)))
	ah = *(*float64)(unsafe.Add(a, uint32(p)))
	B = base.F64_add(base.F64_mul(be, base.F64_div(base.F64_mul(af, ag), base.F64_add(ad, af))), base.F64_add(base.F64_mul(bf, base.F64_div(base.F64_mul(ah, ag), base.F64_add(ad, ah))), ae))
	T = 16
	z = R + 2
	if o&2147483646 != z {
		R = z
		p = p + T
		q = q + T
		ae = B
		goto t
	}
	if o&1 == 0 {
		j = B
		goto h
	}
	U = z
	ai = B
u:
	V = U << 3
	bg = *(*float64)(unsafe.Add(a, uint32(Q+V)))
	aj = *(*float64)(unsafe.Add(a, uint32(V+l)))
	j = base.F64_add(base.F64_mul(bg, base.F64_div(base.F64_mul(aj, float64(2.2)), base.F64_add(base.F64_mul(ac, float64(1.2)), aj))), ai)
h:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aY&144 != 0 {
		goto v
	}
	a0 = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(a0)
w:
	if base.F64_ne(j, j) != 0 {
		goto e
	}
	a1 = 8
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(a1)
	*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_neg(j)
e:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+16)))
	if a3&1 == 0 {
		goto e
	}
	switch d - 100 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if d == 516 {
		f = 9088135
		goto c
	}
	W = 8590136
	A = d & 255
	if 28 < uint32(A) {
		f = W
		goto c
	}
	if int32(1)<<(uint(A)%32)&21037060 != 0 {
		f = W
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[84])))
	f = a4
c:
	Fn20062(m, l2, f, -1, 1, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto e
i:
	d = 7
	goto b
a:
	return
j:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	an = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = m.T0[an].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn19928(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto i
	}
	r = g<<4 + 24
	c = Fn19930(m, base.I64_extend_i32_u(r))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if r != 0 {
		goto z
	}
A:
	D = 24
	E = c + D
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E + g<<3
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	F = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l1, b+D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if F != 0 {
		u = F
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l1, -1, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if G != 0 {
		u = G
		goto f
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_div(base.F64_convert_i64_s(a6), base.F64_convert_i64_s(a7))
	if 0 < g {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 14052)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	v = aA
D:
	if v != 0 {
		d = v
		goto b
	}
	e = c
	goto k
z:
	base.MemoryFill(m, c, int32(0), r)
	goto A
f:
	aC = *(*int32)(unsafe.Add(a, _consts[79]))
	if aC != 0 {
		goto E
	}
F:
	aK = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[aK].(func(*base.Module, int32))(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	v = u
	goto D
B:
	s = k
	t = k
G:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	H = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, t, b+8, 14179)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if H != 0 {
		u = H
		goto f
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = float64(0.5)
	aa = Fn27910(m, base.F64_div(base.F64_add(base.F64_convert_i64_s(a8-Y), Z), base.F64_add(base.F64_convert_i64_s(Y), Z)))
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.F64_le(aa, float64(0)) != 0 {
		goto H
	}
	ab = aa
I:
	*(*float64)(unsafe.Add(a, uint32(ay+s))) = ab
	I = t + 1
	if g != I {
		s = s + 8
		t = I
		goto G
	}
	goto C
H:
	ab = float64(1e-06)
	goto I
E:
	aD = *(*int32)(unsafe.Add(a, _consts[81]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 25704416
	aH = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = aH - aE
	aI = 25704452
	aJ = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = aJ - 1
	goto F
l:
	base.MemoryFill(m, l, int32(0), J)
	goto m
g:
	if w != 0 {
		d = w
		goto b
	}
	goto q
o:
	ba = *(*float64)(unsafe.Add(a, uint32(n)))
	i = ba
	goto d
p:
	a9 = *(*int64)(unsafe.Add(a, uint32(n)))
	i = base.F64_convert_i64_s(a9)
	goto d
r:
	j = float64(0)
	goto h
s:
	U = 0
	ai = float64(0)
	goto u
v:
	Fn19989(m, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto w
y:
	f = 8839872
	goto c
x:
	f = 8839561
	goto c
}
func Fn21144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var bw, P, bx, c, d, aq, f, o, by, z, b, e, bz, Q, ar, A int32
	var bA, R, bB, as, bC, p, k, bD, bE, bF, at, bG, bH, S, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, T, au, av, aw, q, bU int32
	var ax, bV, bW, g, h, U, ay, az, aA, V, aB, r, aC, B, aD, W int32
	var aE, aF, X, C, aG, aH, aI, aJ, aK, aL, bX, aM, i, bY, D, bZ int32
	var j, b0, b1, b2, aN, aO, aP, Y, aQ, b3, aR, Z, b4, b5, b6, E int32
	var aS, aa, aT, aU, aV, b7, b8, ab, ac, ad, aW, aX, b9, s, aY, ca int32
	var cb, aZ, ae, a0, cc, cd, a1, ce, cf, cg, F, ch, ci, cj, ck, cl int32
	var cm, cn, co, l, cp, cq, cr, a2, cs, G, a3, ct, a4, t, af, a5 int32
	var a6, ag, a7, cu, a8, a9, u, cv, cw, ah, ba, cx, v, bb, bc, H int32
	var cy, bd, be, bf, bg, cz, cA, w, I, cB, bh, J, cC, K, cD, ai int32
	var aj, ak, cE, cF, bi, bj, cG, cH, bk, al, bl, bm, x, bn, cI, cJ int32
	var cK, am, cL, cM, an, bo, cN, L, cO, cP, cQ, cR, cS, cT, cU, N int32
	var n, cV, cW, cX, bp, bq, br, bs, ao, O, bt, y, ap, bu, bv, cY int64
	_, _ = bM, bO
	bw = m.G0
	P = bw - 32
	m.G0 = P
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if bx != 0 {
		N = P
		goto g
	}
	c = l0
	d = l1
	n = l3
	aq = base.B2i32(l2 == 0)
	f = P
	o = l1 + 80
v:
	by = *(*int32)(unsafe.Add(a, uint32(d)+72))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(by)+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	b = o + z*104
	if aq&1 != 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = bz & 2
	if Q == 0 {
		goto w
	}
x:
	aY = 0
	ca = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ca != 0 {
		ae = aY
		goto j
	}
	cX = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if cX <= n {
		ae = aY
		goto j
	}
	Fn21154(m, c, e, 0)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aZ == 0 {
		goto x
	}
	ae = aZ
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if cc <= a0 {
		a1 = ae
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0 + 1
	Fn21155(m, c, b)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
c:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cg == 0 {
		goto h
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		goto y
	}
	if bp < n {
		goto l
	}
	l = 0
d:
	if l != 0 {
		goto h
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if cp == 0 {
		goto z
	}
h:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ah = cq + z
A:
	if ah < 2 {
		goto m
	}
	ba = ah
B:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cx != 0 {
		goto m
	}
	v = int32(uint32(ba) >> 1)
	bb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	bc = 2
	H = bb + v<<(uint(bc)%32)
	cy = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bd = base.I32_div_s(cy, bc)
	if bd <= v {
		goto C
	}
	bg = bb + v<<3
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+4)))
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	w = cz
	I = cA
D:
	cB = 0
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(cB)
	bh = d + 80
	J = bh + I*104
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if cC != 0 {
		goto E
	}
	bm = w
F:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(bm)
	x = 0
n:
	if x != 0 {
		goto G
	}
	am = v
H:
	if 1 < am {
		ba = am
		goto B
	}
m:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL)+4)))
	an = o + cM*104
	cY = *(*int64)(unsafe.Add(a, uint32(an)+88))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cY
	bo = *(*int32)(unsafe.Add(a, uint32(an)+12))
	cN = base.B2i32(bo == 0)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cN)
	if bo == 0 {
		N = f
		goto g
	}
	L = an
o:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	if cO != 0 {
		goto I
	}
p:
	cQ = Fn21157(m, d)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != 0 {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.T0[cS].(func(*base.Module, int32, int32))(m, d, L)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	N = f
g:
	m.G0 = N + 32
	return
J:
	N = f
	goto g
z:
	br = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if br == bs {
		goto K
	}
	a2 = base.B2i32(br < bs)
	cs = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if a2 != cs {
		L = b
		goto o
	}
	G = a2
L:
	if G != 0 {
		goto M
	}
	ao = 9223372036854775807
N:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = ao
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a4 = ct + z
	t = b
	af = a4
	a5 = z ^ 1
	O = ao
O:
	a6 = 2
	ag = base.I32_div_s(af, a6)
	a7 = a3 + ag<<(uint(a6)%32)
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+2)))
	if cu == 0 {
		u = t
		ap = O
		goto r
	}
	bt = *(*int64)(unsafe.Add(a, uint32(t)+88))
	a8 = o + a5*104
	y = *(*int64)(unsafe.Add(a, uint32(a8)+88))
	if bt == y {
		ah = a4
		goto A
	}
	if base.B2i32(bt < y) != G {
		goto P
	}
	a9 = a8
Q:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = y
	u = a9
	ap = y
r:
	cv = base.I32_div_s(u-o, int32(104))
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(cv)
	if af&-2 == 2 {
		L = u
		goto o
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(a3+(ag^1)<<2))))
	t = u
	af = ag
	a5 = cw
	O = ap
	goto O
i:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[cm].(func(*base.Module, int32, int32, int32))(m, c, b, f+28)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = base.B2i32(co == 0)
	goto d
k:
	if a1 != 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[ce].(func(*base.Module, int32, int32, int32))(m, c, b, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto c
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = 0
	bA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bA != 0 {
		p = A
		k = ar
		goto e
	}
	cV = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if n <= cV {
		p = A
		k = ar
		goto e
	}
R:
	R = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Fn21150(m, c, e, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if as != 0 {
		goto S
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bC != 0 {
		p = A
		k = R
		goto e
	}
	cW = *(*int64)(unsafe.Add(a, uint32(e)+32))
	if cW < n {
		goto R
	}
	p = A
	k = R
e:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k <= bD {
		a1 = p
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if bF < k {
		goto T
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if S != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k - 1
W:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bS != 0 {
		goto c
	}
	Fn21151(m, c, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	aw = 8
	q = (av<<(uint(aw)%32) | int32(uint32(av)>>(uint(aw)%32))) & 65535
	if q == 0 {
		goto W
	}
	if 4 <= uint32(q) {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 267
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bV = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bV
	Fn21098(m, ax, 9282192, f+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto c
S:
	p = as
	k = R
	goto e
a:
	return
T:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 267
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = bG
	Fn21098(m, at, 9282192, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto c
U:
	bI = *(*int32)(unsafe.Add(a, _consts[79]))
	if bI != 0 {
		goto Z
	}
aa:
	bQ = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bQ].(func(*base.Module, int32))(m, S)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto V
Z:
	bJ = *(*int32)(unsafe.Add(a, _consts[81]))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = 25704416
	bN = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bN - bK
	bO = 25704452
	bP = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bP - 1
	goto aa
ab:
	g = q + au
	h = b + 88
	U = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if 0 <= U {
		goto ac
	}
	ay = 255
	az = U & ay
	aA = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	V = aA & ay
	if 0 <= aA {
		goto ad
	}
	aB = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	r = (aB&127 | az<<14) & 2080895
	if 0 <= aB {
		goto ae
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	B = (V<<14 | aC&127) & 2080895
	if 0 <= aC {
		goto af
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	W = aD | r<<14
	aE = base.I32_extend8_s(aD)
	if 0 <= aE {
		goto ag
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	X = aF&255 | B<<14
	C = B | r<<7
	if 0 <= aF {
		goto ah
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	aH = aG&255 | W<<14
	if 0 <= aG {
		goto ai
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	aK = aJ&255 | X<<14
	aL = aH & 2080895
	if 0 <= aJ {
		goto aj
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	aM = 15
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aK<<8&532709120|(bX|aL<<(uint(aM)%32))) | base.I64_extend_i32_u(int32(uint32(aE)>>3)&aM|C<<4)<<32
	i = 9
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(i + q)
	bY = m.G0
	D = bY - 16
	m.G0 = D
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bZ == 0 {
		goto ak
	}
al:
	m.G0 = D + 16
	goto c
X:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if q < bU {
		goto ab
	}
	goto Y
ac:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(U) & 255
	i = 1
	goto b
ad:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(az<<7&16256 | V)
	i = 2
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(r | V<<7&16256)
	i = 3
	goto b
af:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(B | r<<7)
	i = 4
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(W|B<<7) | base.I64_extend_i32_u(int32(uint32(r)>>18))<<32
	i = 5
	goto b
ah:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(X|W<<7&266354560) | base.I64_extend_i32_u(int32(uint32(C)>>18))<<32
	i = 6
	goto b
ai:
	aI = 7
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aH&-266354561|X<<(uint(aI)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(C)>>11))<<32
	i = aI
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(aK&-266354561|aL<<7) | base.I64_extend_i32_u(int32(uint32(C)>>4))<<32
	i = 8
	goto b
ak:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	if b1 == 1 {
		goto am
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	E = b6 + j
	aS = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	aa = aS & 255
	if 0 <= aS {
		goto an
	}
	aT = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	aU = aT & 255
	if 0 <= aT {
		goto ao
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 0 <= aV {
		goto ap
	}
	b7 = Fn21152(m, E, D+8)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ab = b7
	ac = b8 & 2147483647
s:
	ad = ac
	aW = ab + j
aq:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = int32(uint32(ad) >> (uint(aX) % 32))
	b9 = ad & aX
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(b9)
	s = aW
f:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(s)
	goto al
am:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if aN < aP {
		goto ar
	}
	Y = aP
as:
	if Y <= j {
		goto at
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aO)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+j))))
	if b3 != 0 {
		goto au
	}
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(aR)
	Z = j + aR
	if Y <= Z {
		goto t
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aQ))))
	if b4 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 1
	s = j + 2
	goto f
ar:
	Y = aN
	goto as
at:
	s = j
	goto f
au:
	s = j
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	s = Z
	goto f
an:
	ad = aa
	aW = j + 1
	goto aq
ao:
	ab = 2
	ac = aa<<7&16256 | aU
	goto s
ap:
	ab = 3
	ac = aU<<7&16256 | aa<<14&2080768 | aV
	goto s
l:
	F = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ch != 0 {
		l = F
		goto d
	}
av:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m.T0[ci].(func(*base.Module, int32, int32, int32))(m, c, b, 0)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ck == 0 {
		goto h
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		goto aw
	}
	if bq <= n {
		l = F
		goto d
	}
ax:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cl == 0 {
		goto av
	}
	l = F
	goto d
y:
	if n < bp {
		goto l
	}
	l = 0
	goto d
aw:
	if bq < n {
		goto ax
	}
	l = F
	goto d
K:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+56))
	G = cr
	goto L
M:
	ao = int64(-9223372036854775807 - 1)
	goto N
P:
	if G != base.B2i32(O < y) {
		u = t
		ap = O
		goto r
	}
	a9 = t
	goto Q
C:
	be = 1
	bf = (v - bd) << (uint(be) % 32)
	w = bf | be
	I = bf
	goto D
E:
	K = bh + w*104
	cD = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if cD == 0 {
		goto ay
	}
	ai = *(*int32)(unsafe.Add(a, uint32(J)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+76))
	if ai < aj {
		goto az
	}
	ak = aj
aA:
	if 0 < ak {
		goto aB
	}
aC:
	bj = ai - aj
	if bj != 0 {
		al = bj
		goto u
	}
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+2)) = uint8(cG)
	bu = *(*int64)(unsafe.Add(a, uint32(J)+88))
	bv = *(*int64)(unsafe.Add(a, uint32(K)+88))
	if bu == bv {
		goto aD
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if cH == base.B2i32(bv < bu) {
		goto aE
	}
	bk = 1
aF:
	al = bk
u:
	if al < 0 {
		goto aG
	}
	bl = w
aH:
	bm = bl
	goto F
ay:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(I)
	x = 0
	goto n
az:
	ak = ai
	goto aA
aB:
	cE = *(*int32)(unsafe.Add(a, uint32(J)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(K)+72))
	bi = Fn28009(m, cE, cF, ak)
	a = m.M
	if bi != 0 {
		al = bi
		goto u
	}
	goto aC
aD:
	x = w
	goto n
aE:
	bk = -1
	goto aF
aG:
	bl = I
	goto aH
G:
	bn = o + x*104
	cI = *(*int32)(unsafe.Add(a, uint32(bn)+36))
	m.T0[cI].(func(*base.Module, int32, int32, int32))(m, c, bn, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d)+52))
	am = cK + x
	goto H
q:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cU == 0 {
		aq = 1
		goto v
	}
	goto J
I:
	cP = *(*int32)(unsafe.Add(a, uint32(L)+96))
	if cP == 0 {
		goto q
	}
	goto p
	goto p
}
func Fn21306(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var t, i, c, H, al, u, am, l, v, an, ao, I, ap, d, w, J int32
	var aq, ar, K, as, at, au, L, n, N, av, aw, o, ax, ay, az, aA int32
	var aB, aC, b, x, aD, O, aE, y, aF, aG, aH, P, aI, z, aJ, p int32
	var e, aK, aL, Q, aM, R, aN, aO, aP, A, aQ, aR, q, aS, S, B int32
	var aT, T, aU, f, U, C, h, V, aV, aW, W, D, aX, aY, g, aZ int32
	var X, r, Y, j, Z, aa, E, ab, ac, F, ad, a0, ae, a1, af, a2 int32
	var ag, a3, a4, a5, s, ah, k, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, ai, G, bi, bj, bk, aj int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, ak, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int64
	_, _, _, _ = aq, aB, bc, be
	t = 0
	i = m.G0
	c = i + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	H = Fn21296(m, l0, 1, t, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if H != 0 {
		f = H
		goto b
	}
	u = Fn21294(m, l0, l1, i+-60, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if u != 0 {
		n = u
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 0 {
		n = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+24))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	I = an<<8 | ao
	if I != 0 {
		goto g
	}
h:
	aq = Fn21298(m, l0, l)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	f = 267
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if U != 0 {
		goto i
	}
	G = f
j:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = Fn21298(m, l0, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	m.G0 = c - -64
	if G != 0 {
		goto k
	}
	aj = bj
l:
	return aj
a:
	return 0
d:
	if n != 0 {
		f = n
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	av = Fn20092(m, N, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(N)+100))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if ax&144 != 0 {
		goto m
	}
	az = 4
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(az)
	*(*int64)(unsafe.Add(a, uint32(o))) = l1
e:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	aB = Fn19972(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < bt {
		goto n
	}
o:
	O = Fn19982(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	aF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aF)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	aG = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aG)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y
	if O == y {
		goto p
	}
q:
	P = Fn19983(m, x, O)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if P != 0 {
		f = P
		goto b
	}
f:
	z = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aJ <= z {
		f = z
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(p)+24))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if aK<<8|aL != 1 {
		f = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	bx = int64(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	by = int64(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	bA = int64(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(e+10))))
	Q = Fn21296(m, l0, bu+(bv<<48|bw<<56|bx<<40|by<<32|bz<<24|bA<<16|bB<<8), p, i+-56)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q == 0 {
		goto r
	}
	A = Q
s:
	aQ = Fn21298(m, l0, R)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if A != 0 {
		goto t
	}
	q = aQ
u:
	if q != 0 {
		f = q
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	S = 1
	B = aS - S
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	aT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	T = 8
	aU = B<<(uint(T)%32) | int32(uint32(B&65280)>>(uint(T)%32))
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(aU)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = S
	f = q
	goto b
v:
	K = Fn21317(m, l0, l, w, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn21298(m, l0, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K != 0 {
		goto w
	}
	L = at
x:
	n = L
	goto d
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	d = v
	w = t
y:
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	br = int64(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	if bl+(bm<<48|bn<<56|bo<<40|bp<<32|bq<<24|br<<16|bs<<8) == l1 {
		goto v
	}
	J = w + 1
	if I != J {
		d = d + ap
		w = J
		goto y
	}
	goto h
w:
	L = K
	goto x
m:
	Fn19987(m, o, l1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto e
n:
	Fn19981(m, x, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto o
p:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if aH == 0 {
		goto f
	}
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aO = Fn21318(m, l0, R, aN-1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	A = aO
	goto s
t:
	q = A
	goto u
i:
	C = f
	h = U
z:
	if C != 0 {
		k = C
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	W = aV<<8 | aW
	if W == 0 {
		goto A
	}
	D = 0
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	g = aX + D*aY
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	bD = int64(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bC<<48 | bD<<56 | bE<<40 | bF<<32 | bG<<24 | bH<<16 | bI<<8 + bJ
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	X = 0
	r = X
	Y = X
C:
	j = 8
	Z = i + -56 + r
	aa = r + (g + 12)
	E = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = 16
	ac = -16711936
	*(*int32)(unsafe.Add(a, uint32(Z+j))) = int32(uint32((E^base.I32_rotr(E, ab))&ac)>>(uint(j)%32)) ^ base.I32_rotr(E, j)
	F = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = int32(uint32((F^base.I32_rotr(F, ab))&ac)>>(uint(j)%32)) ^ base.I32_rotr(F, j)
	ad = Y + 2
	if uint32(ad) < uint32(aZ) {
		r = r + j
		Y = ad
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ae = Fn21307(m, l0, i+-56, a0, i+-4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ae != 0 {
		k = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = Fn21308(m, l0, af, i+-56, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn21298(m, l0, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ag != 0 {
		goto D
	}
	s = a4
E:
	if s != 0 {
		k = s
		goto c
	}
	ah = D + 1
	if uint32(ah) < uint32(W) {
		D = ah
		goto B
	}
	k = s
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = a7 - 1
	a8 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a8 != 0 {
		goto F
	}
G:
	bg = *(*int32)(unsafe.Add(a, _consts[80]))
	m.T0[bg].(func(*base.Module, int32))(m, h)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if ai != 0 {
		C = k
		h = ai
		goto z
	}
	G = k
	goto j
A:
	k = 0
	goto c
D:
	s = ag
	goto E
F:
	a9 = *(*int32)(unsafe.Add(a, _consts[81]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bc = 25704416
	bd = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = bd - ba
	be = 25704452
	bf = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = bf - 1
	goto G
k:
	aj = G
	goto l
}
func Fn22150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, p, ad, ae, af, q, ag, r, ah, s, ai, t, aj, ak, al, g int32
	var am, an, c, ao, u, k, ap, h, aq, ar, d, as, v, l, at, i int32
	var au, av, e, aw, w, n, ax, x, ay, y, az, z, aA, A, aB, B int32
	var aC, C, aD, D, aE, E, aF, F, aG, G, aH, H, aI, I, aJ, J int32
	var aK, K, aL, L, aM, N, aN, O, aO, P, aP, Q, aQ, R, aR, S int32
	var aS, T, aT, U, aU, V, aV, W, aW, X, aX, Y, aY, Z, aZ, j int32
	var a0, a1, f, a2, aa, ab, o, a3, b int32
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+78)))
	p = ac | 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(p)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+77)) = uint8(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	q = af&1 | p&-2
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(q)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	r = q&-3 | ag&2
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(r)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	s = r&-5 | ah&4
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(s)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	t = s&-9 | ai&8
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(t)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+78)))
	ak = t&239 | aj&16
	*(*uint8)(unsafe.Add(a, uint32(l1)+78)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+76)) = uint8(al)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g != 0 {
		goto c
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if D != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if F != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
t:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if J != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = 0
v:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if L != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if O != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
z:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Q != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
B:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if S != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if U != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
F:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
H:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if Y != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 0
J:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, _consts[85]))
	f = m.T0[a1].(func(*base.Module, int32) int32)(m, a0+12)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if f == 0 {
		b = 0
		goto b
	}
	aa = f + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ab
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	if o != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f
	b = ab
b:
	return b
c:
	am = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	c = m.T0[an].(func(*base.Module, int32) int32)(m, am+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if c == 0 {
		b = 0
		goto b
	}
	u = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	if k != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c
	goto d
a:
	return 0
N:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, u, ap, k)
	goto O
e:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, _consts[85]))
	d = m.T0[ar].(func(*base.Module, int32) int32)(m, aq+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if d == 0 {
		b = 0
		goto b
	}
	v = d + 12
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	l = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	if l != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d
	goto f
P:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	base.MemoryCopy(m, v, at, l)
	goto Q
g:
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, _consts[85]))
	e = m.T0[av].(func(*base.Module, int32) int32)(m, au+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if e == 0 {
		b = 0
		goto b
	}
	w = e + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if n != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e
	goto h
R:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryCopy(m, w, ax, n)
	goto S
i:
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	y = m.T0[ay].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto j
	}
	b = 0
	goto b
k:
	aA = *(*int32)(unsafe.Add(a, _consts[86]))
	A = m.T0[aA].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	if A != 0 {
		goto l
	}
	b = 0
	goto b
m:
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	C = m.T0[aC].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	if C != 0 {
		goto n
	}
	b = 0
	goto b
o:
	aE = *(*int32)(unsafe.Add(a, _consts[86]))
	E = m.T0[aE].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	if E != 0 {
		goto p
	}
	b = 0
	goto b
q:
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	G = m.T0[aG].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = G
	if G != 0 {
		goto r
	}
	b = 0
	goto b
s:
	aI = *(*int32)(unsafe.Add(a, _consts[86]))
	I = m.T0[aI].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = I
	if I != 0 {
		goto t
	}
	b = 0
	goto b
u:
	aK = *(*int32)(unsafe.Add(a, _consts[86]))
	K = m.T0[aK].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = K
	if K != 0 {
		goto v
	}
	b = 0
	goto b
w:
	aM = *(*int32)(unsafe.Add(a, _consts[86]))
	N = m.T0[aM].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = N
	if N != 0 {
		goto x
	}
	b = 0
	goto b
y:
	aO = *(*int32)(unsafe.Add(a, _consts[86]))
	P = m.T0[aO].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = P
	if P != 0 {
		goto z
	}
	b = 0
	goto b
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[86]))
	R = m.T0[aQ].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = R
	if R != 0 {
		goto B
	}
	b = 0
	goto b
C:
	aS = *(*int32)(unsafe.Add(a, _consts[86]))
	T = m.T0[aS].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = T
	if T != 0 {
		goto D
	}
	b = 0
	goto b
E:
	aU = *(*int32)(unsafe.Add(a, _consts[86]))
	V = m.T0[aU].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = V
	if V != 0 {
		goto F
	}
	b = 0
	goto b
G:
	aW = *(*int32)(unsafe.Add(a, _consts[86]))
	X = m.T0[aW].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = X
	if X != 0 {
		goto H
	}
	b = 0
	goto b
I:
	aY = *(*int32)(unsafe.Add(a, _consts[86]))
	Z = m.T0[aY].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = Z
	if Z != 0 {
		goto J
	}
	b = 0
	goto b
K:
	return 1
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryCopy(m, aa, a3, o)
	goto M
}
func Fn22217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, d, aa, ab, e, s, ac, ad, ae, t, af, ag, u, ah, v, ai int32
	var aj, ak, w, al, am, an, x, ao, f, ap, aq, ar, as, at, au, g int32
	var av, aw, ax, ay, y, z, az, A, h, B, aA, aB, aC, C, aD, aE int32
	var D, aF, aG, aH, E, aI, aJ, aK, aL, aM, i, aN, aO, b, F, aP int32
	var aQ, aR, aS, aT, aU, G, aV, aW, H, aX, aY, j, aZ, a0, a1, a2 int32
	var a3, a4, I, J, k, a5, a6, l, K, a7, a8, a9, L, ba, bb, N int32
	var bc, O, bd, be, bf, n, P, bg, bh, Q, bi, o, bj, bk, bl, bm int32
	var p, bn, bo, R, bp, bq, c, S, br, T, q, U, bs, bt, bu, V int32
	var bv, bw, W, bx, by, X, bz, Y, Z int32
	r = 0
	if l0 == r {
		goto e
	}
	if l1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if d == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&aa&16384 == 0 {
		goto b
	}
	if l3 == -1 {
		goto f
	}
	v = l3 * 28
	ai = *(*int32)(unsafe.Add(a, uint32(d+v)+4))
	Fn22247(m, l0, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(ak+v)+4)) = 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&w&8192 != 0 {
		goto g
	}
	f = w
h:
	if l2&f&256 != 0 {
		goto i
	}
	g = f
j:
	if l2&g&128 != 0 {
		goto k
	}
	E = g
l:
	if E&l2&16 != 0 {
		goto m
	}
n:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if i == 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&aN&32 == 0 {
		goto c
	}
	if l3 == -1 {
		goto o
	}
	j = l3 << 4
	aZ = *(*int32)(unsafe.Add(a, uint32(i+j)))
	Fn22247(m, l0, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+j)+8))
	Fn22247(m, l0, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	I = a4 + j
	J = 0
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = J
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	if k == 0 {
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&a5&512 == 0 {
		goto d
	}
	if l3 == -1 {
		goto p
	}
	O = l3 * 20
	bd = *(*int32)(unsafe.Add(a, uint32(k+O)+8))
	Fn22247(m, l0, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	*(*int32)(unsafe.Add(a, uint32(bf+O)+8)) = 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if l2&n&32768 != 0 {
		goto q
	}
	o = n
r:
	if l2&o&8 != 0 {
		goto s
	}
	p = o
t:
	if l2&p&4096 != 0 {
		goto u
	}
	c = p
v:
	if l2&c&64 != 0 {
		goto w
	}
	Y = c
x:
	if l3 == -1 {
		goto y
	}
	Z = l2 & -16929
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = Y & (Z ^ -1)
e:
	return
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if 0 < ab {
		goto A
	}
	u = d
B:
	Fn22247(m, l0, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = 0
	goto b
A:
	e = 4
	s = r
C:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e)))
	Fn22247(m, l0, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	t = s + 1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if t < af {
		e = e + 28
		s = t
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	u = ag
	goto B
a:
	return
g:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al & -17
	am = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	Fn22247(m, l0, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	x = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = x
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	f = ao
	goto h
i:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	Fn22247(m, l0, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	Fn22247(m, l0, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at & -16385
	au = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	g = au
	goto j
k:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	Fn22247(m, l0, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	Fn22247(m, l0, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+188)) = y
	*(*int32)(unsafe.Add(a, uint32(l1)+176)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if z != 0 {
		goto D
	}
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aG & -1025
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	E = aH
	goto l
D:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if az != 0 {
		goto F
	}
	D = z
G:
	Fn22247(m, l0, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+192)) = 0
	goto E
F:
	A = 0
	h = A
	B = A
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+h)))
	Fn22247(m, l0, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	C = B + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+197)))
	if uint32(C) < uint32(aD) {
		h = h + 4
		B = C
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	D = aE
	goto G
m:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Fn22247(m, l0, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	Fn22247(m, l0, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+44)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aM & -4097
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if 0 < aO {
		goto I
	}
	H = i
J:
	Fn22247(m, l0, H)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+212)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY & -8193
	goto c
I:
	b = 8
	F = 0
K:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+b-8)))
	Fn22247(m, l0, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+b)))
	Fn22247(m, l0, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	G = F + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if G < aV {
		b = b + 16
		F = G
		goto K
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	H = aW
	goto J
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if 0 < a6 {
		goto L
	}
	N = k
M:
	Fn22247(m, l0, N)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+204)) = 0
	goto d
L:
	l = 8
	K = 0
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+l)))
	Fn22247(m, l0, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	L = K + 1
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	if L < ba {
		l = l + 20
		K = L
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	N = bb
	goto M
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if P != 0 {
		goto O
	}
	Q = n
P:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bi & -65537
	o = Q
	goto r
O:
	Fn22247(m, l0, P)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	Q = bh
	goto P
s:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	Fn22247(m, l0, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+172)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bl & -65
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	p = bm
	goto t
u:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn22247(m, l0, bn)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = R
	*(*uint16)(unsafe.Add(a, uint32(l1)+20)) = uint16(R)
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp & -9
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	c = bq
	goto v
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	if S != 0 {
		goto Q
	}
	X = c
R:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bz & -32769
	Y = X
	goto x
Q:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if br != 0 {
		goto S
	}
	W = S
T:
	Fn22247(m, l0, W)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+232)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	X = by
	goto R
S:
	T = 0
	q = T
	U = T
U:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+q)))
	Fn22247(m, l0, bt)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	V = U + 1
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(V) < uint32(bv) {
		q = q + 4
		U = V
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	W = bw
	goto T
y:
	Z = l2
	goto z
}
func Fn22466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, c, q, r, ay, az, s, aA, aB, aC, t, aD, aE, d, u, v int32
	var aF, w, aG, aH, aI, x, aJ, aK, e, y, z, aL, A, B, aM, aN int32
	var C, aO, aP, aQ, D, aR, aS, f, E, F, aT, G, aU, aV, aW, H int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, g, I, J, a5, a6, K, a7, a8 int32
	var a9, L, ba, bb, h, N, O, P, bc, bd, Q, be, bf, bg, R, bh int32
	var bi, i, S, T, bj, U, bk, bl, bm, V, bn, bo, j, W, X, Y int32
	var bp, bq, Z, br, bs, bt, aa, bu, bv, k, ab, ac, bw, ad, bx, by int32
	var bz, ae, bA, bB, l, af, ag, bC, bD, ah, bE, bF, bG, ai, bH, bI int32
	var bJ, bK, b, aj, n, ak, al, bL, bM, am, bN, bO, bP, an, bQ, bR int32
	var o, ao, ap, bS, bT, bU, bV, aq, bW, bX, bY, ar, bZ, b0, p, as int32
	var at, b1, b2, au, b3, b4, b5, av, b6, b7, aw, b8 int32
	ax = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q + r
	ay = 255
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = az - r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	if s != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 24
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u + v
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ax)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = aF - v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	if w != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 24
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = y + z
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = 8
	B = aL*3 + A
	aM = int32(uint32(B) >> (uint(A) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = aN - z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	if C != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 24
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[aR].(func(*base.Module, int32))(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E + F
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(B)
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = aT - F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	if G != 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 24
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[aX].(func(*base.Module, int32))(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if aZ <= 65535 {
		goto p
	}
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(a1)+20)) = 281470681743401
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.T0[a3].(func(*base.Module, int32))(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
r:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = I + J
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = a6 - J
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	if K != 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = 24
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	m.T0[ba].(func(*base.Module, int32))(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N + O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bc = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = bd - O
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	if Q != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bf = m.T0[be].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 24
	bh = *(*int32)(unsafe.Add(a, uint32(R)))
	m.T0[bh].(func(*base.Module, int32))(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = S + T
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(P)
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = bj - T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	if U != 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = m.T0[bk].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if bl != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 24
	bn = *(*int32)(unsafe.Add(a, uint32(V)))
	m.T0[bn].(func(*base.Module, int32))(m, l0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W + X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bp = int32(uint32(Y) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = bq - X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	if Z != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bs = m.T0[br].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = 24
	bu = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.T0[bu].(func(*base.Module, int32))(m, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + ac
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(Y)
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ad = bw - ac
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ad
	if ad != 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = 24
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.T0[bA].(func(*base.Module, int32))(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = af + ag
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = bD - ag
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ah
	if ah != 0 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = 24
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.T0[bH].(func(*base.Module, int32))(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
k:
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if 0 < bJ {
		goto s
	}
l:
	return
a:
	return
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if a0 < 65536 {
		goto r
	}
	goto q
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = bK
	aj = 0
t:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + al
	bL = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bL)
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	am = bM - al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = am
	if am != 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bO = m.T0[bN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	if bO != 0 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = 24
	bQ = *(*int32)(unsafe.Add(a, uint32(an)))
	m.T0[bQ].(func(*base.Module, int32))(m, l0)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + ap
	bS = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bT = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bU = bS + bT<<4
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(bU)
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = bV - ap
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aq
	if aq != 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bX = m.T0[bW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX != 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = 24
	bZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.T0[bZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = as + at
	b1 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	au = b2 - at
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = au
	if au != 0 {
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b4 = m.T0[b3].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if b4 != 0 {
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = 24
	b6 = *(*int32)(unsafe.Add(a, uint32(av)))
	m.T0[b6].(func(*base.Module, int32))(m, l0)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
o:
	aw = aj + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aw < b8 {
		b = b + 84
		aj = aw
		goto t
	}
	goto l
	goto l
}
func Fn22743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aL, o, aM, aN, aO, g, aP, b, p, C, f, c, D, E, q, aQ int32
	var aR, aS, aT, aU, aV, n, aW, F, r, aX, G, s, aY, aZ, H, a0 int32
	var I, J, a1, K, L, N, t, d, a2, h, O, i, j, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, P, Q int32
	var R, e, bb, k, bc, l, S, bd, T, U, be, V, bf, W, u, X float32
	var bg, Y, bh, Z, aa, bi, ab, bj, ac, ad, v, ae, af, ag, ah, ai float32
	var aj, ak, w, al, x, am, an, ao, bk, ap, aq, ar, as, at, y, au float32
	var av, aw, ax, ay, az, aA, z, aB, aC, aD, aE, aF, aG, aH, A, aI float32
	var B, aJ, aK float32
	aL = m.G0
	o = aL - 256
	m.G0 = o
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+124))
	if aN == 8 {
		goto b
	}
	e = float32(1)
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	p = 0
	C = 9
d:
	f = p + aP
	c = p + o
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if D|E != 0 {
		n = E
		goto a
	}
	q = 0
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aQ != 0 {
		n = q
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if aR != 0 {
		n = q
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if aS != 0 {
		n = q
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if aT != 0 {
		n = q
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if aU != 0 {
		n = q
		goto a
	}
	bb = *(*float32)(unsafe.Add(a, uint32(f)))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	k = base.F32_mul(e, base.F32_mul(base.F32_mul(bb, float32(0.125)), base.F32_convert_i32_s(aV)))
	*(*float32)(unsafe.Add(a, uint32(c))) = k
	*(*float32)(unsafe.Add(a, uint32(c+192))) = k
	*(*float32)(unsafe.Add(a, uint32(c+160))) = k
	*(*float32)(unsafe.Add(a, uint32(c+128))) = k
	*(*float32)(unsafe.Add(a, uint32(c+96))) = k
	*(*float32)(unsafe.Add(a, uint32(c - -64))) = k
	*(*float32)(unsafe.Add(a, uint32(c+32))) = k
	ao = k
	K = 224
e:
	*(*float32)(unsafe.Add(a, uint32(o+(K+p)))) = ao
	L = 1
	N = C - L
	if uint32(L) < uint32(N) {
		b = b + 2
		p = p + 4
		C = N
		goto d
	}
	t = 0
	d = o
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(t+l3)))
	h = a2 + l4<<1
	bk = *(*float32)(unsafe.Add(a, uint32(d)))
	ap = base.F32_add(bk, float32(2048.5))
	aq = *(*float32)(unsafe.Add(a, uint32(d+16)))
	ar = base.F32_add(ap, aq)
	as = *(*float32)(unsafe.Add(a, uint32(d+8)))
	at = *(*float32)(unsafe.Add(a, uint32(d+24)))
	y = base.F32_add(as, at)
	au = base.F32_add(ar, y)
	av = *(*float32)(unsafe.Add(a, uint32(d+20)))
	aw = *(*float32)(unsafe.Add(a, uint32(d+12)))
	ax = base.F32_add(av, aw)
	O = 4
	ay = *(*float32)(unsafe.Add(a, uint32(d+O)))
	az = *(*float32)(unsafe.Add(a, uint32(d+28)))
	aA = base.F32_add(ay, az)
	z = base.F32_add(ax, aA)
	i = 16383
	j = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(au, z))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a3)
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(au, z))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+14)) = uint16(a4)
	aB = base.F32_sub(ap, aq)
	aC = float32(1.4142135)
	aD = base.F32_sub(base.F32_mul(base.F32_sub(as, at), aC), y)
	aE = base.F32_add(aB, aD)
	aF = base.F32_sub(av, aw)
	aG = base.F32_sub(ay, az)
	aH = base.F32_mul(base.F32_add(aF, aG), float32(1.847759))
	A = base.F32_sub(base.F32_add(aH, base.F32_mul(aF, float32(-2.613126))), z)
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aE, A))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(a5)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aE, A))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(a6)
	aI = base.F32_sub(aB, aD)
	B = base.F32_sub(base.F32_mul(base.F32_sub(aA, ax), aC), A)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aI, B))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(a7)
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aI, B))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+10)) = uint16(a8)
	aJ = base.F32_sub(ar, y)
	aK = base.F32_sub(base.F32_add(aH, base.F32_mul(aG, float32(-1.0823922))), B)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_add(aJ, aK))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a9)
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f32_s(base.F32_sub(aJ, aK))&i<<(uint(j)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(ba)
	P = 32
	Q = t + O
	if Q != P {
		t = Q
		d = d + P
		goto f
	}
	m.G0 = o + 256
	return
b:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if aO == 12 {
		goto g
	}
	R = float32(1)
h:
	e = R
	goto c
g:
	R = float32(16)
	goto h
a:
	bc = *(*float32)(unsafe.Add(a, uint32(f)))
	l = float32(0.125)
	aW = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	S = base.F32_mul(e, base.F32_mul(base.F32_mul(bc, l), base.F32_convert_i32_s(aW)))
	F = 128
	bd = *(*float32)(unsafe.Add(a, uint32(f+F)))
	r = -64
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b-r))))
	T = base.F32_mul(e, base.F32_mul(base.F32_mul(bd, l), base.F32_convert_i32_s(aX)))
	U = base.F32_add(S, T)
	be = *(*float32)(unsafe.Add(a, uint32(f-r)))
	V = base.F32_mul(e, base.F32_mul(base.F32_mul(be, l), base.F32_convert_i32_s(base.I32_extend16_s(n))))
	G = 192
	bf = *(*float32)(unsafe.Add(a, uint32(f+G)))
	s = 96
	aY = int32(*(*int16)(unsafe.Add(a, uint32(b+s))))
	W = base.F32_mul(e, base.F32_mul(base.F32_mul(bf, l), base.F32_convert_i32_s(aY)))
	u = base.F32_add(V, W)
	X = base.F32_add(U, u)
	bg = *(*float32)(unsafe.Add(a, uint32(f+s)))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	Y = base.F32_mul(e, base.F32_mul(base.F32_mul(bg, l), base.F32_convert_i32_s(aZ)))
	H = 160
	bh = *(*float32)(unsafe.Add(a, uint32(f+H)))
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	Z = base.F32_mul(e, base.F32_mul(base.F32_mul(bh, l), base.F32_convert_i32_s(a0)))
	aa = base.F32_add(Y, Z)
	I = 32
	bi = *(*float32)(unsafe.Add(a, uint32(f+I)))
	ab = base.F32_mul(e, base.F32_mul(base.F32_mul(bi, l), base.F32_convert_i32_s(base.I32_extend16_s(D))))
	J = 224
	bj = *(*float32)(unsafe.Add(a, uint32(f+J)))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	ac = base.F32_mul(e, base.F32_mul(base.F32_mul(bj, l), base.F32_convert_i32_s(a1)))
	ad = base.F32_add(ab, ac)
	v = base.F32_add(aa, ad)
	*(*float32)(unsafe.Add(a, uint32(c))) = base.F32_add(X, v)
	*(*float32)(unsafe.Add(a, uint32(c+J))) = base.F32_sub(X, v)
	ae = base.F32_sub(S, T)
	af = float32(1.4142135)
	ag = base.F32_sub(base.F32_mul(base.F32_sub(V, W), af), u)
	ah = base.F32_add(ae, ag)
	ai = base.F32_sub(Z, Y)
	aj = base.F32_sub(ab, ac)
	ak = base.F32_mul(base.F32_add(ai, aj), float32(1.847759))
	w = base.F32_sub(base.F32_add(ak, base.F32_mul(ai, float32(-2.613126))), v)
	*(*float32)(unsafe.Add(a, uint32(c+G))) = base.F32_sub(ah, w)
	*(*float32)(unsafe.Add(a, uint32(c+I))) = base.F32_add(ah, w)
	al = base.F32_sub(ae, ag)
	x = base.F32_sub(base.F32_mul(base.F32_sub(ad, aa), af), w)
	*(*float32)(unsafe.Add(a, uint32(c+H))) = base.F32_sub(al, x)
	*(*float32)(unsafe.Add(a, uint32(c-r))) = base.F32_add(al, x)
	am = base.F32_sub(U, u)
	an = base.F32_sub(base.F32_add(ak, base.F32_mul(aj, float32(-1.0823922))), x)
	*(*float32)(unsafe.Add(a, uint32(c+s))) = base.F32_add(am, an)
	ao = base.F32_sub(am, an)
	K = F
	goto e
}
func Fn22744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aO, o, aP, aQ, b, p, H, f, d, I, J, q, aR, aS, aT, aU int32
	var aV, aW, aX, h, n, K, aY, aZ, L, N, a0, O, P, Q, a1, a2 int32
	var R, u, a3, a4, S, T, v, U, a5, a6, V, w, a7, W, x, X int32
	var a8, a9, Y, ba, bb, Z, aa, ab, ac, r, ad, ae, af, ag, ah, ai int32
	var y, aj, z, ak, al, am, an, ao, ap, g, A, B, bc, c, e, C int32
	var aq, s, bd, be, bf, bg, bh, bi, i, l, ar, as, at, au, av, D int32
	var aw, E, ax, ay, az, aA, j, k, bj, bk, aB, t, aC, aD, F, aE int32
	var aF, aG, aH, bl, bm, G, aI, bn, bo, aJ, aK, bp, bq, aL, aM, aN int32
	aO = m.G0
	o = aO - 256
	m.G0 = o
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	p = 0
	H = 9
c:
	f = p + aQ
	d = p + o
	I = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (I|J)&65535 != 0 {
		n = J
		goto a
	}
	q = 0
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if aR != 0 {
		n = q
		goto a
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(b - -64))))
	if aS != 0 {
		n = q
		goto a
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if aT != 0 {
		n = q
		goto a
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if aU != 0 {
		n = q
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if aV != 0 {
		n = q
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	h = aW * aX
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d+192))) = h
	*(*int32)(unsafe.Add(a, uint32(d+160))) = h
	*(*int32)(unsafe.Add(a, uint32(d+128))) = h
	*(*int32)(unsafe.Add(a, uint32(d+96))) = h
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = h
	*(*int32)(unsafe.Add(a, uint32(d+32))) = h
	am = h
	an = 224
d:
	*(*int32)(unsafe.Add(a, uint32(o+(an+p)))) = am
	ao = 1
	ap = H - ao
	if uint32(ao) < uint32(ap) {
		b = b + 2
		p = p + 4
		H = ap
		goto c
	}
	g = aP + 128
	A = l3
	B = 0
e:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	c = bc + l4
	e = B + o
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if C|aq != 0 {
		l = aq
		goto b
	}
	s = 0
	bd = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bd != 0 {
		l = s
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if be != 0 {
		l = s
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bf != 0 {
		l = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bg != 0 {
		l = s
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if bh != 0 {
		l = s
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(bi)>>5)&1023))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	aL = i
	aM = 7
f:
	*(*uint8)(unsafe.Add(a, uint32(c+aM))) = uint8(aL)
	aN = B + 32
	if aN != 256 {
		A = A + 4
		B = aN
		goto e
	}
	m.G0 = o + 256
	return
a:
	K = 224
	aY = *(*int32)(unsafe.Add(a, uint32(f+K)))
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	L = aY * aZ
	N = 32
	a0 = *(*int32)(unsafe.Add(a, uint32(f+N)))
	O = a0 * I
	P = L + O
	Q = 160
	a1 = *(*int32)(unsafe.Add(a, uint32(f+Q)))
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	R = a1 * a2
	u = 96
	a3 = *(*int32)(unsafe.Add(a, uint32(f+u)))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	S = a3 * a4
	T = R + S
	v = P + T
	U = 192
	a5 = *(*int32)(unsafe.Add(a, uint32(f+U)))
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(b+u))))
	V = a5 * a6
	w = -64
	a7 = *(*int32)(unsafe.Add(a, uint32(f-w)))
	W = a7 * base.I32_extend16_s(n)
	x = V + W
	X = 128
	a8 = *(*int32)(unsafe.Add(a, uint32(f+X)))
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b-w))))
	Y = a8 * a9
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	Z = ba * bb
	aa = Y + Z
	ab = x + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = v + ab
	*(*int32)(unsafe.Add(a, uint32(d+K))) = ab - v
	ac = 362
	r = 8
	ad = (W-V)*ac>>(uint(r)%32) - x
	ae = Z - Y
	af = ad + ae
	ag = R - S
	ah = O - L
	ai = (ah + ag) * 473 >> (uint(r) % 32)
	y = ag*-669>>(uint(r)%32) - v + ai
	*(*int32)(unsafe.Add(a, uint32(d+U))) = af - y
	*(*int32)(unsafe.Add(a, uint32(d+N))) = y + af
	aj = ae - ad
	z = (P-T)*ac>>(uint(r)%32) - y
	*(*int32)(unsafe.Add(a, uint32(d+Q))) = aj - z
	*(*int32)(unsafe.Add(a, uint32(d-w))) = z + aj
	ak = z + (ah*277>>(uint(r)%32) - ai)
	al = aa - x
	*(*int32)(unsafe.Add(a, uint32(d+X))) = ak + al
	am = al - ak
	an = u
	goto d
b:
	ar = *(*int32)(unsafe.Add(a, uint32(e+28)))
	as = ar + C
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = *(*int32)(unsafe.Add(a, uint32(e+20)))
	av = at + au
	D = as + av
	aw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	E = aw + l
	ax = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	az = ax + ay
	aA = E + az
	j = 5
	k = 1023
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(D+aA)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aA-D)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bk)
	aB = au - at
	t = 8
	aC = C - ar
	aD = (aC + aB) * 473 >> (uint(t) % 32)
	F = aB*-669>>(uint(t)%32) - D + aD
	aE = 362
	aF = (l-aw)*aE>>(uint(t)%32) - E
	aG = ay - ax
	aH = aF + aG
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(F+aH)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bl)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aH-F)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(bm)
	G = (as-av)*aE>>(uint(t)%32) - F
	aI = aG - aF
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(G+aI)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aI-G)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(bo)
	aJ = G + (aC*277>>(uint(t)%32) - aD)
	aK = az - E
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aJ+aK)>>(uint(j)%32))&k))))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bp)
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g+int32(uint32(aK-aJ)>>(uint(j)%32))&k))))
	aL = bq
	aM = 3
	goto f
}
func Fn22835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aO, L, aP, aQ, aR, aS, N, aT, O, q, r, P, aU, s, Q int32
	var t, R, aV, d, aW, j, c, S, T, aX, k, aY, aZ, U, V, W int32
	var X, Y, a0, Z, u, v, a1, a2, aa, ab, ac, w, ad, a3, x, ae int32
	var af, ag, e, l, ah, a4, ai, a5, aj, a6, a7, ak, al, y, a8, am int32
	var z, f, g, a9, ba, bb, bc, bd, be, an, ao, n, ap, aq, h, bf int32
	var ar, A, bg, as, bh, at, B, C, au, bi, av, aw, ax, bj, ay, D int32
	var i, az, aA, bk, E, bl, F, aB, o, bm, bn, bo, bp, aC, G, aD int32
	var p, aE, aF, bq, H, aG, I, aH, br, bs, bt, aI, aJ, J, bu, aK int32
	var aL, K, bv, aM, bw, aN, bx int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if aO != 0 {
		goto h
	}
i:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < aT {
		goto j
	}
k:
	return 1
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn22836(m, l0, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = (aR + 1) & 7
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	N = aS
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N - 1
	goto i
l:
	N = L
	goto m
a:
	return 0
j:
	O = b + 148
	q = 0
n:
	r = 2
	P = q << (uint(r) % 32)
	aU = *(*int32)(unsafe.Add(a, uint32(l0+276+P)))
	s = aU << (uint(r) % 32)
	Q = *(*int32)(unsafe.Add(a, uint32(l0+248+s)))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	R = b + 84 + t<<(uint(r)%32)
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	d = s + (b + 60)
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aV + aW
	c = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	S = int32(*(*int16)(unsafe.Add(a, uint32(c))))
	T = s + (b + 44)
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	k = S - aX
	if k == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	Fn22837(m, l0, j, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	U = 0
	if U < k {
		goto p
	}
	V = 0 - k
	W = 3
	X = 1
	Y = 8
q:
	Fn22837(m, l0, j+1, X)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	Z = j + W
	u = V - 1
	if u == 0 {
		e = U
		l = Z
		goto c
	}
	v = 1
	Fn22837(m, l0, Z, v)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)))
	aa = a2 + 20
	ab = int32(uint32(u) >> 1)
	if ab == 0 {
		e = v
		l = aa
		goto c
	}
	ac = v
	w = aa
	ad = ab
r:
	Fn22837(m, l0, w, 1)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = 1
	ae = w + x
	af = ac << (uint(x) % 32)
	ag = int32(uint32(ad) >> (uint(x) % 32))
	if ag != 0 {
		ac = af
		w = ae
		ad = ag
		goto r
	}
	e = af
	l = ae
c:
	ah = 0
	Fn22837(m, l0, l, ah)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(l0+120)))))
	if ai<<(uint(a5)%32)>>(uint(ai)%32) <= e {
		goto s
	}
	ak = ah
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
u:
	al = e >> 1
	if al == 0 {
		goto d
	}
	y = al
v:
	Fn22837(m, l0, l+14, base.B2i32(y&u != 0))
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	am = y >> 1
	if am != 0 {
		y = am
		goto v
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	f = 23883924
	g = 66
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c+a9<<1))))
	if ba != 0 {
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(c+bb<<1))))
	if bc != 0 {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c+bd<<1))))
	if be != 0 {
		goto z
	}
	an = 3
	ao = g - an
	if an < ao {
		f = f - 12
		g = ao
		goto w
	}
	K = 1
e:
	bv = *(*int32)(unsafe.Add(a, uint32(O+z<<2)))
	aM = 3
	Fn22837(m, l0, bv+K*aM-aM, 1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
A:
	aN = q + 1
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if aN < bx {
		q = aN
		goto n
	}
	goto k
o:
	Fn22837(m, l0, j, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto d
p:
	V = k
	W = 2
	X = 0
	Y = 4
	goto q
s:
	aj = 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(t+(l0+136)))))
	if e <= aj<<(uint(a6)%32)>>(uint(aj)%32) {
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = a7 + 8
	goto t
b:
	ap = 1
	if n <= 0 {
		K = ap
		goto e
	}
	aq = O + z<<2
	h = ap
B:
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = 3
	A = bf + h*ar - ar
	Fn22837(m, l0, A, 0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	as = h << 2
	bh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[87])))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(c+bh<<1))))
	if at != 0 {
		goto C
	}
	B = A
	C = as + 23883684
	au = h
D:
	Fn22837(m, l0, B+1, 0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	av = 1
	aw = au + av
	ax = B + 3
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(c+bj<<(uint(av)%32)))))
	if ay == 0 {
		B = ax
		C = C + 4
		au = aw
		goto D
	}
	D = ax
	i = aw
	az = ay
E:
	aA = 1
	Fn22837(m, l0, D+aA, aA)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	E = base.I32_extend16_s(az)
	Fn22837(m, l0, b+212, base.B2i32(E <= 0))
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	F = D + 2
	aB = E >> 31
	o = aB ^ -1 + (E ^ aB)
	if o == 0 {
		goto f
	}
	Fn22837(m, l0, F, 1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	if o == 1 {
		goto f
	}
	Fn22837(m, l0, F, 1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aq)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z+(l0+152)))))
	if bp < i {
		goto F
	}
	aC = 189
G:
	G = bo + aC
	aD = o >> 2
	if aD != 0 {
		goto H
	}
	Fn22837(m, l0, G, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aI = 1
	aJ = G + 14
I:
	J = aI
J:
	Fn22837(m, l0, aJ, base.B2i32(J&o != 0))
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	aK = J >> 1
	if aK != 0 {
		J = aK
		goto J
	}
g:
	aL = i + 1
	if i < n {
		h = aL
		goto B
	}
	if 62 < i {
		goto A
	}
	K = aL
	goto e
z:
	n = g - 5
	goto b
x:
	n = g - 3
	goto b
y:
	n = g - 4
	goto b
C:
	D = A
	i = h
	az = at
	goto E
f:
	Fn22837(m, l0, F, 0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto g
F:
	aC = 217
	goto G
H:
	p = G
	aE = 2
	aF = aD
K:
	Fn22837(m, l0, p, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	H = 1
	aG = p + H
	I = aE << (uint(H) % 32)
	aH = aF >> (uint(H) % 32)
	if aH != 0 {
		p = aG
		aE = I
		aF = aH
		goto K
	}
	Fn22837(m, l0, aG, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if I == 0 {
		goto g
	}
	aI = I >> 1
	aJ = p + 15
	goto I
}
func Fn22837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var au, av, b, aw, p, l, n, c, x, y, ax, q, ay, az, aA, aB int32
	var z, A, B, r, s, t, C, o, D, aC, d, E, F, aD, aE, G int32
	var aF, aG, aH, H, aI, aJ, aK, I, aL, J, e, K, u, aM, aN, L int32
	var aO, aP, aQ, N, aR, aS, aT, f, O, P, aU, aV, Q, aW, aX, aY int32
	var R, aZ, a0, a1, a2, a3, v, a4, a5, g, S, T, a6, a7, U, a8 int32
	var a9, ba, V, bb, bc, bd, W, be, X, h, Y, Z, bf, aa, bg, bh int32
	var bi, ab, bj, bk, bl, bm, i, ac, ad, bn, bo, ae, bp, bq, br, af int32
	var bs, bt, bu, ag, j, ah, ai, bv, bw, aj, bx, by, bz, ak, bA, bB int32
	var k, al, am, bC, bD, an, bE, bF, bG, ao, bH, bI, bJ, ap, bK, aq int32
	var bL, ar, bM, as, w, at, bN int32
	au = m.G0
	m.G0 = au - 32
	av = m.G0
	if av < 0 {
		goto p
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = *(*int32)(unsafe.Add(a, uint32(p&127<<2)+uint32(_consts[88])))
	n = l >> 16
	c = aw - n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if int32(uint32(p)>>7) != l2 {
		goto q
	}
	if 32767 < c {
		goto r
	}
	x = int32(uint32(l) >> 8)
	if n <= c {
		q = x
		goto e
	}
	y = x
s:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + c
	q = y
e:
	ay = p&128 ^ q
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = az
	A = aB
	B = aA
t:
	r = 1
	s = z - r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	t = B << (uint(r) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	C = A << (uint(r) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if s == 0 {
		goto u
	}
	as = s
	w = C
	at = t
v:
	if w < 32768 {
		z = as
		A = w
		B = at
		goto t
	}
r:
	bN = m.G0
	m.G0 = bN + 32
	return
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if n <= c {
		y = l
		goto s
	}
	q = l
	goto e
u:
	o = t >> 19
	if 256 <= o {
		goto w
	}
	if o == 255 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if v == 0 {
		goto y
	}
	if v < 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if a5 != 0 {
		goto f
	}
	X = v
z:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y + Z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(X)
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = bf - Z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	if aa != 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = 24
	bj = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[bj].(func(*base.Module, int32))(m, l0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
b:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bl != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o & 255
g:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aq = bK & 524287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	bL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ar = bL + 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar
	bM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = ar
	w = bM
	at = aq
	goto v
w:
	D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if D < 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aC != 0 {
		goto h
	}
	J = D
C:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = K + u
	aM = J + u
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = aN - u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	if L != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = m.T0[aO].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = 24
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	m.T0[aR].(func(*base.Module, int32))(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aT != 254 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = O + P
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(aU)
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = aV - P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Q
	if Q != 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 24
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	m.T0[aZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o & 255
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1 + a2
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = E + F
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = aE - F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = 24
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = aK - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	if I != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = aL
	goto C
a:
	return
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a3 + 1
	goto g
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4 + 1
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = S + T
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = a7 - T
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	if U != 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 24
	bb = *(*int32)(unsafe.Add(a, uint32(V)))
	m.T0[bb].(func(*base.Module, int32))(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
k:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = bd - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	if W != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+40))
	X = be
	goto z
A:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bm != 0 {
		goto l
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + ai
	bv = 255
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(bv)
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aj = bw - ai
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aj
	if aj != 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = 24
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.T0[bA].(func(*base.Module, int32))(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	am = 1
	*(*int32)(unsafe.Add(a, uint32(k))) = al + am
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bC)
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = bD - am
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = an
	if an != 0 {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bF = m.T0[bE].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = 24
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	m.T0[bH].(func(*base.Module, int32))(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ap = bJ - 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	if ap != 0 {
		goto d
	}
	goto B
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + ad
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ae = bo - ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ae
	if ae != 0 {
		goto o
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bq = m.T0[bp].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = 24
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	m.T0[bs].(func(*base.Module, int32))(m, l0)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
o:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ag = bu - 1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	if ag != 0 {
		goto l
	}
	goto d
	goto d
}
func Fn22838(m *base.Module, l0 int32) {
	a := m.M
	var y, ai, aj, g, b, ak, n, al, z, am, A, an, B, C, ao, ap int32
	var aq, ar, as, at, au, av, aw, D, o, ax, p, q, r, ay, E, F int32
	var az, G, aA, aB, aC, aD, aE, h, s, i, H, aF, aG, I, J, K int32
	var t, L, u, j, k, aH, N, O, P, Q, aI, aJ, aK, aL, aM, aN int32
	var R, S, e, T, aO, aP, aQ, aR, U, aS, aT, aU, f, l, V, W int32
	var aV, aW, aX, v, X, aY, aZ, a0, Y, Z, a1, a2, aa, a3, c, ab int32
	var w, a4, a5, x, ac, a6, a7, a8, ad, ae, a9, ba, af, bb, ag, ah int32
	var bc, bd, be int32
	var d int64
	y = 0
	ai = m.G0
	m.G0 = ai - 32
	aj = m.G0
	if aj < y {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if ak != 0 {
		goto i
	}
	if g != 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if aP != 63 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aQ != 0 {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if aR == 0 {
		goto j
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = 122
	aS = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.T0[aS].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15493
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	f = aU
c:
	if 0 < f {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	be = m.G0
	m.G0 = be + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if g == 0 {
		goto m
	}
	if n < g {
		goto b
	}
	if 63 < n {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if al != 1 {
		goto b
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if z == 0 {
		goto o
	}
	A = z - 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if A != an {
		goto b
	}
	B = A
p:
	if B < 14 {
		goto q
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = 16
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	*(*int32)(unsafe.Add(a, uint32(aq)+32)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(as)+36)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.T0[av].(func(*base.Module, int32))(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
q:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < D {
		goto r
	}
	e = D
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aO == 0 {
		goto t
	}
	if T == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15492
	f = e
	goto c
m:
	if n == 0 {
		goto n
	}
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	B = am
	goto p
a:
	return
r:
	o = y
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+332+o<<2)))
	p = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	q = p << 8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if F == E {
		h = E
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(q+r)))
	if 0 <= az {
		h = F
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = 115
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	m.T0[aC].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	h = aE
e:
	if 0 < h {
		goto w
	}
	s = h
x:
	i = r + (q + s<<2)
	H = s - 1
y:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if 2 <= aF {
		goto z
	}
	I = 0
A:
	*(*int32)(unsafe.Add(a, uint32(i+ay<<8))) = I
	J = H + 1
	K = 9
	t = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if t <= K {
		goto B
	}
	L = t
C:
	if J < L {
		i = i + 4
		H = J
		goto y
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if u <= t {
		goto D
	}
E:
	R = o + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if R < S {
		o = R
		goto v
	}
	e = S
	goto s
w:
	s = 1
	goto x
z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	I = aG
	goto A
B:
	L = K
	goto C
D:
	j = r + (q + u<<2)
	k = u
F:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	O = 0
	if O < N {
		goto G
	}
	P = O
H:
	if aH != P {
		goto I
	}
J:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if k < aN {
		j = j + 4
		k = k + 1
		goto F
	}
	goto E
G:
	P = N
	goto H
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 115
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = k
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	m.T0[aK].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto J
t:
	if T != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15490
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15489
	f = e
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15491
	f = e
	goto c
k:
	l = 332
	V = 0
K:
	W = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if aV != 0 {
		goto L
	}
M:
	v = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if 16 <= uint32(v) {
		goto N
	}
O:
	Y = b + 68 + v<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 0 {
		goto P
	}
	c = Z
Q:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	ab = l + b
	w = 0
	*(*int32)(unsafe.Add(a, uint32(ab-284))) = w
	*(*int32)(unsafe.Add(a, uint32(ab-300))) = w
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if a4 == w {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if a5 == 0 {
		goto g
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if 16 <= uint32(x) {
		goto R
	}
S:
	ad = b + 132 + x<<2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 0 {
		goto T
	}
	ag = ae
U:
	base.MemoryFill(m, ag, int32(0), int32(256))
g:
	ah = V + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if ah < bc {
		l = l + 4
		V = ah
		goto K
	}
	goto l
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if aW != 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if aX != 0 {
		goto g
	}
	goto M
N:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(X)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 125
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	m.T0[aZ].(func(*base.Module, int32))(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto O
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	aa = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
	c = aa
	goto Q
R:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ac)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = 125
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	m.T0[a7].(func(*base.Module, int32))(m, l0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto S
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	af = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 256)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = af
	ag = af
	goto U
}
func Fn24039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, n, x, N, j, o, au, av, aw, ax, O, ay, az, P, aA, Q int32
	var p, R, S, aB, aC, aD, T, aE, U, aF, aG, aH, aI, q, aJ, aK int32
	var y, aL, aM, aN, d, aO, aP, V, aQ, z, A, aR, B, k, W, r int32
	var X, aS, aT, aU, aV, Y, aW, aX, aY, aZ, a0, C, Z, a1, aa, ab int32
	var D, a2, a3, a4, a5, a6, a7, e, a8, a9, ac, ba, E, F, bb, G int32
	var l, ad, s, ae, bc, bd, be, bf, af, bg, bh, bi, bj, bk, bl, ag int32
	var bm, bn, f, bo, bp, bq, br, bs, bt, bu, bv, ah, bw, bx, by, ai int32
	var b, bz, aj, bA, bB, bC, u, bD, bE, ak, bF, bG, bH, v, al, am int32
	var an, t, ao, ap, c, bI, h, i, g, w, aq, ar, H, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, I, b6, b7, b8, b9, ca int32
	var as, J, K, L int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = au, aw, ay, aC, aJ, aS, aU, a3, bc, be, bu, bM, bO, bQ, bS, bU
	_, _, _, _, _ = bW, bY, b0, b2, b4
	at = m.G0
	n = at - 192
	m.G0 = n
	as = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = as
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+80)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23918980
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = as
	N = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	j = l0 + 12
	o = l0 + 76
	if l3&x != 0 {
		goto l
	}
	aw = Fn26720(m, j, l1+68)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	O = l1 + 4
m:
	ay = Fn26720(m, o, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	P = Fn26707(m, n+128, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Q = 9
	p = l3 & 4
	if p != 0 {
		goto n
	}
	R = Q
o:
	S = Fn26031(m, P, Q-p, R)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn26714(m, P)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if S < 0 {
		goto p
	}
	y = S
q:
	aL = Fn26027(m, y)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aL
	C = y
g:
	Z = Fn26707(m, n, o)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if p != 0 {
		goto r
	}
	aa = 3
s:
	if p != 0 {
		goto t
	}
	ab = 4
u:
	D = Fn26031(m, Z, aa, ab)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = Fn26714(m, Z)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if 0 <= D {
		goto v
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+80)))
	if 32 <= uint32(a7) {
		goto w
	}
	bj = Fn26027(m, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = bj
h:
	if 0 <= D|C {
		goto x
	}
	f = Fn25472(m, 152)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = L
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(bp)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 52
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309032
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn26627(m, f, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn26627(m, f, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn26648(m, f)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ah != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = f
	ai = 0
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = ai
	b = *(*int32)(unsafe.Add(a, uint32(l1)+1924))
	if b == -1 {
		goto i
	}
	if uint32(b) <= 55295 {
		goto B
	}
	if uint32(b) <= 65535 {
		goto C
	}
	if 1114111 < uint32(b) {
		u = 4756
		goto e
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[89]))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bB<<1)+uint32(_consts[90]))))
	u = b&31 + bC<<2
e:
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[90]))))
	if base.B2i32(bD&31 == 9) == 0 {
		goto i
	}
	if uint32(b) <= 55295 {
		goto D
	}
	if uint32(b) <= 65535 {
		goto E
	}
	if 1114111 < uint32(b) {
		v = 4756
		goto f
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[89]))))
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+bG<<1)+uint32(_consts[90]))))
	v = b&31 + bH<<2
f:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[90]))))
	if 703 < uint32(al) {
		goto j
	}
	am = int32(uint32(al) >> 6)
	if am == 0 {
		goto j
	}
	t = am - 1
b:
	ao = base.I32_extend8_s(t)
	if 10 <= ao {
		goto F
	}
	ap = ao
G:
	if ap == 0 {
		goto H
	}
i:
	c = Fn25472(m, 644)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if c != 0 {
		goto I
	}
	g = 0
J:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if w != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = g
	bM = Fn26720(m, g, l1+260)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = Fn26720(m, g - -64, l1+1156)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bQ = Fn26720(m, g+128, l1+1220)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = Fn26720(m, g+192, l1+1284)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	bU = Fn26720(m, g+256, l1+1348)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	bW = Fn26720(m, g+320, l1+1412)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26720(m, g+384, l1+1476)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	b0 = Fn26720(m, g+448, l1+1540)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = Fn26720(m, g+512, l1+1604)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = Fn26720(m, g+576, l1+1668)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
H:
	I = 1
	b6 = int32(uint32(l3)>>4) & I
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(b6)
	b7 = int32(uint32(l3)>>5) & I
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(b7)
	b8 = int32(uint32(l3)>>3) & I
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(b8)
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b9)
	ca = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+10)) = uint16(ca)
	m.G0 = n + 192
	return l0
l:
	au = Fn26720(m, j, l1+1092)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		O = l1 + 644
		goto m
	}
a:
	return 0
n:
	R = 6
	goto o
M:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if 32 <= uint32(aN) {
		goto N
	}
	aZ = Fn26027(m, 0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = aZ
	C = q
	goto g
p:
	T = Fn26707(m, n - -64, j)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	U = 8
	aF = Fn26027(m, U)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn26619(m, aF, T)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto O
	}
	q = -1
P:
	aJ = Fn26714(m, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if q < 0 {
		goto M
	}
	y = q
	goto q
O:
	q = U
	goto P
N:
	d = Fn25472(m, 152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if d != 0 {
		goto Q
	}
R:
	V = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if z < V {
		goto S
	}
	A = z >> 5
T:
	if uint32(A) <= uint32(V) {
		r = 65535
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if z&2 != 0 {
		goto U
	}
	B = aR
V:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(B+0))))
	if k&63488 != 55296 {
		r = k
		goto c
	}
	if k&1024 == 0 {
		goto W
	}
	r = k
c:
	X = r
X:
	aS = Fn26600(m, d, X)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = Fn26648(m, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if Y != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = d
	C = q
	goto g
Q:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309032
	goto R
S:
	A = aQ
	goto T
U:
	B = l0 + 18
	goto V
W:
	if 1 == A {
		r = k
		goto c
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(B+2))))
	if W&64512 != 56320 {
		r = k
		goto c
	}
	X = k<<10 + W - 56613888
	goto X
Y:
	aW = Fn26607(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn24939(m, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto Z
r:
	aa = 5
	goto s
t:
	ab = 6
	goto u
v:
	a5 = Fn26027(m, D)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = a5
	goto h
w:
	e = Fn25472(m, 152)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if e != 0 {
		goto aa
	}
ab:
	ac = 0
	ba = *(*int32)(unsafe.Add(a, uint32(o)+8))
	E = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if E < ac {
		goto ac
	}
	F = E >> 5
ad:
	if uint32(F) <= uint32(ac) {
		s = 65535
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if E&2 != 0 {
		goto ae
	}
	G = bb
af:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(G+0))))
	if l&63488 != 55296 {
		s = l
		goto d
	}
	if l&1024 == 0 {
		goto ag
	}
	s = l
d:
	ae = s
ah:
	bc = Fn26600(m, e, ae)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = Fn26648(m, e)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	af = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if af != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(l0+156))) = e
	goto h
aa:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = K
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(a9)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 4785074604081152
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 52
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309032
	goto ab
ac:
	F = ba
	goto ad
ae:
	G = l0 + 82
	goto af
ag:
	if 1 == F {
		s = l
		goto d
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(G+2))))
	if ad&64512 != 56320 {
		s = l
		goto d
	}
	ae = l<<10 + ad - 56613888
	goto ah
ai:
	bg = Fn26607(m, af)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn24939(m, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto aj
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = bl
	if p != 0 {
		goto ak
	}
	ag = 24
al:
	bm = Fn26027(m, ag)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = bm
	goto A
ak:
	ag = 23
	goto al
y:
	bw = Fn26607(m, ah)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn24939(m, bw)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto z
B:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[90]))))
	u = b&31 + bz<<2
	goto e
C:
	if uint32(b) < 56320 {
		goto am
	}
	aj = 0
an:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+aj)+uint32(_consts[90]))))
	u = b&31 + bA<<2
	goto e
am:
	aj = 640
	goto an
j:
	if uint32(b-97) <= 25 {
		t = b - 87
		goto b
	}
	if uint32(b-65) <= 25 {
		t = b - 55
		goto b
	}
	if uint32(b-65345) <= 25 {
		t = b - 55
		goto b
	}
	if 26 <= uint32(b-65313) {
		goto ao
	}
	an = b - 23
ap:
	t = an
	goto b
D:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[90]))))
	v = b&31 + bE<<2
	goto f
E:
	if uint32(b) < 56320 {
		goto aq
	}
	ak = 0
ar:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+ak)+uint32(_consts[90]))))
	v = b&31 + bF<<2
	goto f
aq:
	ak = 640
	goto ar
ao:
	an = -1
	goto ap
F:
	ap = -1
	goto G
I:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+584)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+520)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+456)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+392)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+136)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	i = 24309316
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	g = c + 4
	goto J
K:
	aq = w - 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != 0 {
		goto as
	}
k:
	Fn24939(m, aq)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	goto L
as:
	H = ar<<6 + w + -64
at:
	bJ = Fn26714(m, H)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if w != bJ {
		H = H + -64
		goto at
	}
	goto k
	goto k
}
func Fn24285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var as, b, c, at, x, au, av, y, z, f, A, aw, ax, B, C, j int32
	var ay, D, az, aA, E, aB, F, G, t, aC, aD, n, aE, H, I, k int32
	var aF, aG, J, K, L, o, aH, aI, g, N, aJ, O, aK, aL, aM, aN int32
	var P, Q, aO, R, p, d, S, aP, aQ, T, aR, U, V, aS, aT, aU int32
	var aV, e, aW, aX, aY, W, X, aZ, a0, Y, a1, Z, aa, ab, a2, a3 int32
	var a4, ac, ad, a5, a6, ae, a7, af, ag, ah, a8, a9, ba, bb, ai, bc int32
	var q, bd, aj, be, ak, bf, u, bg, bh, bi, al, bj, r, l, bk, am int32
	var an, ao, bl, bm, bn, bo, bp, bq, br, bs int32
	var v, ap int64
	var aq, i, bt, bu, ar, w, h, s float64
	_, _, _, _, _, _, _, _, _, _ = aC, aH, aS, a2, a8, bd, bg, bn, bp, br
	as = m.G0
	b = as - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 23990908
	c = Fn26707(m, b+212, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if y < 0 {
		goto j
	}
	z = y >> 5
k:
	f = z
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A != 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if B < 0 {
		goto n
	}
	C = B >> 5
o:
	j = C
p:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 24309316
	D = b + 148
	az = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if az&1 != 0 {
		goto q
	}
r:
	E = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	F = int32(*(*int16)(unsafe.Add(a, uint32(b)+152)))
	if F < E {
		goto s
	}
	G = F >> 5
t:
	t = l0 + 16
	aC = Fn26751(m, b+148, E, G, t, 0, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	n = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+156))
	H = int32(*(*int16)(unsafe.Add(a, uint32(b)+152)))
	if H < n {
		goto u
	}
	I = H >> 5
v:
	if I == 0 {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	k = Fn24286(m, l0, c, b+148, b+84)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if k == 0 {
		g = n
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if 0 < aG {
		g = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = k
	J = 2147483647
	if k == J {
		goto w
	}
	o = 0
	aH = Fn26711(m, c, o, k, o, o, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	g = k
b:
	N = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 0 {
		goto f
	}
	if g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	Fn23255(m, l7, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	bp = Fn26714(m, b+148)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = Fn26714(m, c)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		m.G0 = b + 288
		return 1
	}
a:
	return 0
i:
	au = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f = au
	goto l
j:
	z = av
	goto k
m:
	aw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = aw
	goto p
n:
	C = ax
	goto o
q:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(aA)
	goto r
s:
	G = aB
	goto t
u:
	I = aE
	goto v
w:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if K&1 != 0 {
		goto x
	}
	L = K & 30
y:
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(L)
	g = J
	goto b
x:
	L = 2
	goto y
f:
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	ap = v + 6
	if uint64(ap) <= 1 {
		goto z
	}
	if O < 0 {
		goto A
	}
	P = O >> 5
B:
	if N < 0 {
		goto C
	}
	Q = N >> 5
D:
	aO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(aO)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 24309316
	if v <= 0 {
		goto E
	}
	aq = base.F64_convert_i64_u(v)
F:
	R = 0
	p = R
	d = R
	i = float64(0)
G:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	S = b + 84
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if aP&1 != 0 {
		goto H
	}
I:
	T = 0
	aR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = int32(*(*int16)(unsafe.Add(a, uint32(b)+88)))
	if U < T {
		goto J
	}
	V = U >> 5
K:
	aS = Fn26751(m, b+84, T, V, t, f, j-f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bt = Fn24287(m, l0, c, p, aq, b+84, b+276, aU, l5, l6, l4)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if e == 0 {
		goto L
	}
M:
	aX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aX)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	X = b + 20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if aZ&1 != 0 {
		goto N
	}
O:
	Y = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(b)+24)))
	if Z < Y {
		goto P
	}
	aa = Z >> 5
Q:
	if W < 0 {
		goto R
	}
	ab = W >> 5
S:
	a2 = Fn26751(m, b+20, Y, aa, c, e, ab-e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23990908
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ad = b + 84
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if a5&1 != 0 {
		goto T
	}
U:
	ae = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	af = int32(*(*int16)(unsafe.Add(a, uint32(b)+88)))
	if af < ae {
		goto V
	}
	ag = af >> 5
W:
	if ac < 0 {
		goto X
	}
	ah = ac >> 5
Y:
	a8 = Fn26751(m, b+84, ae, ag, t, j, ah-j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bu = Fn24287(m, l0, b+20, 0, bt, b+84, b+8, ba, l5, l6, l4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai == 0 {
		goto Z
	}
aa:
	q = ai + (P - Q) + e
	bd = base.B2i32(d < q)
	if d < q {
		goto ab
	}
	aj = d
ac:
	if d < q {
		goto ad
	}
	ar = i
ae:
	u = aj
	w = ar
g:
	bg = Fn26714(m, b+20)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	r = e
	l = u
	h = w
h:
	if f == j {
		goto d
	}
	if e <= 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if am < 0 {
		goto af
	}
	an = am >> 5
ag:
	if an <= e {
		goto d
	}
	if e != r {
		p = r
		d = l
		i = h
		goto G
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	if l <= 0 {
		s = h
		goto e
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ao
	if l3 == ao {
		s = h
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if bl != 0 {
		s = h
		goto e
	}
	s = base.F64_div(float64(1), h)
e:
	Fn23254(m, l7, s)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = Fn26714(m, b+84)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto c
z:
	if base.I32_wrap_i64(ap) == 1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	Fn23254(m, l7, math.Float64frombits(uint64(0x7ff8000000000000)))
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	Fn23254(m, l7, math.Float64frombits(uint64(0x7ff0000000000000)))
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto c
A:
	P = aK
	goto B
C:
	Q = aJ
	goto D
E:
	aq = float64(0)
	goto F
H:
	aQ = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(aQ)
	goto I
J:
	V = aR
	goto K
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	al = bi + f
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if al <= bj {
		r = p
		l = d
		h = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = al
	r = p
	l = d
	h = i
	goto h
L:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aW != 0 {
		goto ai
	}
	goto M
N:
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(a0)
	goto O
P:
	aa = a1
	goto Q
R:
	ab = aY
	goto S
T:
	a6 = 2
	*(*uint16)(unsafe.Add(a, uint32(ad)+4)) = uint16(a6)
	goto U
V:
	ag = a7
	goto W
X:
	ah = a4
	goto Y
aj:
	be = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ak = be + f + e
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak <= bf {
		u = d
		w = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = ak
	u = d
	w = i
	goto g
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if bc != 0 {
		goto aj
	}
	goto aa
ab:
	aj = q
	goto ac
ad:
	ar = bu
	goto ae
af:
	an = bk
	goto ag
}
func Fn25315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, b, R, bv, bw, r, n, bx, by, d, bz, S, bA, D, ar, as int32
	var bB, at, au, T, U, V, av, f, c, g, aw, bC, bD, e, bE, W int32
	var ax, bF, ay, az, aA, bG, X, Y, bH, Z, o, aB, v, aC, s, E int32
	var F, bI, bJ, p, bK, aa, bL, ab, aD, aE, aF, bM, aG, aH, ac, aI int32
	var aJ, bN, aK, aL, aM, t, bO, ad, ae, bP, af, aN, h, aO, aP, aQ int32
	var q, aR, ag, aS, aT, i, aU, aV, bQ, bR, aW, bS, ah, aX, bT, ai int32
	var bU, aj, aY, aZ, bV, ak, al, bW, a0, bX, bY, bZ, b0, b1, a1, a2 int32
	var a3, b2, w, x, a4, a5, a6, a7, b3, a8, y, a9, ba, bb, G, z int32
	var bc, b4, bd, H, b5, am, I, an, b6, J, be, b7, ao, K, ap, bf int32
	var bg, bh, L, b8, bi, b9, ca, cb, cc, bj, bk, cd, ce, cf, aq, bl int32
	var cg, ch, ci, cj, ck, cl, cm, bm, bn, bo, A, B, cn, co, cp, cq int32
	var cr, bp, bq, j, k, l, br, u, C, N, O, P, Q, cs, ct, bs int32
	var bt, cu, cv, cw, cx, cy, cz, cA int32
	_, _, _, _, _, _, _ = bZ, b9, ch, cp, cv, cx, cz
	bu = m.G0
	b = bu - 208
	m.G0 = b
	R = Fn26578(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if R == 0 {
		goto p
	}
	r = R + 1
	n = Fn25472(m, r)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if n == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 23947916
	d = b + 144
	bz = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bz)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	S = *(*int32)(unsafe.Add(a, uint32(b+140)))
	if S == 0 {
		goto r
	}
	D = Fn26959(m, S)
	a = m.M
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if D <= 1023 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	as = ar | -32
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D + 1
u:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	at = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(at)
	au = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(at)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if U <= T {
		goto v
	}
	V = b + 18
	av = T
	f = U
w:
	c = av
	g = -1
	aw = 0
x:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	e = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aw == 0 {
		goto y
	}
	ai = 0
	if e < ai {
		aj = ai
		goto g
	}
	if uint32(e) <= 255 {
		goto z
	}
	if 27 < uint32(e-8206) {
		aj = ai
		goto g
	}
	aj = base.B2i32(uint32(e-8232) < 4294967272)
g:
	aY = aj
A:
	if aY != 0 {
		goto B
	}
	if e == 125 {
		goto C
	}
	cn = Fn26618(m, l0+76, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	if cn != 0 {
		goto D
	}
	j = g
	k = c - 1
	l = 0
b:
	if uint32(e) < 65536 {
		goto E
	}
	br = 2
F:
	u = k + br
	C = j
	N = l
e:
	if u < f {
		c = u
		g = C
		aw = N
		goto x
	}
	O = u
	P = C
	Q = f
h:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q
	ct = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ct + (Q - cs)
	if 0 <= P {
		goto G
	}
	bs = O
H:
	if l3 != 0 {
		goto I
	}
	bt = O
J:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bt
	Fn25474(m, n)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = Fn26714(m, b+12)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cx = Fn26714(m, b+76)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	cz = Fn26714(m, d)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
i:
	m.G0 = b + 208
	return
a:
	return
p:
	bw = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bw
	goto i
q:
	by = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = by
	goto i
r:
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(bA)
	goto u
s:
	as = ar&31 | D<<5
	goto t
v:
	O = T
	P = -1
	Q = U
	goto h
y:
	W = 0
	if e != 92 {
		j = g
		k = c
		l = W
		goto b
	}
	ax = 0
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ay < ax {
		goto K
	}
	az = ay >> 5
L:
	if az == 0 {
		i = c
		goto f
	}
	aA = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if X < aA {
		goto M
	}
	Y = X >> 5
N:
	if uint32(Y) <= uint32(aA) {
		v = 65535
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if X&2 != 0 {
		goto O
	}
	Z = bH
P:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(Z+0))))
	if o&63488 != 55296 {
		v = o
		goto d
	}
	if o&1024 == 0 {
		goto Q
	}
	v = o
d:
	aC = v
R:
	if f <= c {
		goto j
	}
	s = c
	E = aC
	F = ax
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+40))
	p = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l1, s)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if E == 126 {
		goto T
	}
	if E != p {
		goto j
	}
	if uint32(E) < 65536 {
		goto U
	}
	ac = 2
V:
	aI = ac + s
	aJ = ac + F
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aK < 0 {
		goto W
	}
	aL = aK >> 5
X:
	if aJ == aL {
		i = aI
		goto f
	}
	aM = aI
	t = aJ
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if ad < 0 {
		goto Z
	}
	ae = ad >> 5
aa:
	if uint32(ae) <= uint32(t) {
		q = 65535
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ad&2 != 0 {
		goto ab
	}
	af = bP
ac:
	aN = af + t<<1
	h = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if h&63488 != 55296 {
		q = h
		goto c
	}
	if h&1024 == 0 {
		goto ad
	}
	if t <= 0 {
		q = h
		goto c
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aN-2))))
	if aQ&64512 != 55296 {
		q = h
		goto c
	}
	q = h + aQ<<10 - 56613888
c:
	aR = q
ae:
	ag = aM
	aS = t
	aT = aR
af:
	if ag < f {
		s = ag
		E = aT
		F = aS
		goto S
	}
j:
	i = -1
f:
	if i < 0 {
		goto ag
	}
	if f <= i {
		goto ah
	}
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if aU&1 != 0 {
		goto ai
	}
	aW = 1
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = base.I32_extend16_s(aU)
	if ah < 0 {
		goto aj
	}
	aX = ah >> 5
ak:
	if aX == 0 {
		goto al
	}
	bT = ah & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bT)
	u = i
	C = c
	N = aW
	goto e
K:
	az = bF
	goto L
M:
	Y = bG
	goto N
O:
	Z = b + 150
	goto P
Q:
	if 1 == Y {
		v = o
		goto d
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(Z+2))))
	if aB&64512 != 56320 {
		v = o
		goto d
	}
	aC = o<<10 + aB - 56613888
	goto R
T:
	aa = 0
	if p < aa {
		ab = aa
		goto k
	}
	if uint32(p) <= 255 {
		goto am
	}
	if 27 < uint32(p-8206) {
		ab = aa
		goto k
	}
	ab = base.B2i32(uint32(p-8232) < 4294967272)
k:
	aD = ab
an:
	if aD != 0 {
		goto ao
	}
	aF = F + 1
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if aG < 0 {
		goto ap
	}
	aH = aG >> 5
aq:
	if aF != aH {
		aM = s
		t = aF
		goto Y
	}
	i = s
	goto f
am:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[91]))))
	aD = int32(uint32(bL)>>2) & 1
	goto an
ao:
	if uint32(p) < 65536 {
		goto ar
	}
	aE = 2
as:
	ag = aE + s
	aS = F
	aT = 126
	goto af
ar:
	aE = 1
	goto as
ap:
	aH = bM
	goto aq
U:
	ac = 1
	goto V
W:
	aL = bN
	goto X
Z:
	ae = bO
	goto aa
ab:
	af = b + 150
	goto ac
ad:
	aO = t + 1
	if aO == ae {
		q = h
		goto c
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(af+aO<<1))))
	if aP&64512 != 56320 {
		q = h
		goto c
	}
	aR = h<<10 + aP - 56613888
	goto ae
ag:
	j = c
	k = c
	l = W
	goto b
ah:
	j = c
	k = c
	l = W
	goto b
ai:
	aV = b + 12
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	if bQ&1 != 0 {
		goto at
	}
au:
	u = i
	C = c
	N = 1
	goto e
at:
	bR = 2
	*(*uint16)(unsafe.Add(a, uint32(aV)+4)) = uint16(bR)
	goto au
aj:
	aX = bS
	goto ak
al:
	u = i
	C = c
	N = aW
	goto e
z:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))))
	aY = int32(uint32(bU)>>2) & 1
	goto A
B:
	aZ = 1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if ak < 0 {
		goto av
	}
	al = ak >> 5
aw:
	if al <= 0 {
		j = g
		k = c
		l = aZ
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak&2 != 0 {
		goto ax
	}
	a0 = bW
ay:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1+a0-2))))
	if bX == 32 {
		j = g
		k = c
		l = aZ
		goto b
	}
	bY = 32
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(bY)
	bZ = Fn26695(m, b+12, b+8, 0, 1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if a1 < 0 {
		goto az
	}
	a2 = a1 >> 5
aA:
	j = g
	k = c
	l = base.B2i32(a2 <= r)
	goto b
av:
	al = bV
	goto aw
ax:
	a0 = V
	goto ay
az:
	a2 = b1
	goto aA
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if w < 0 {
		goto aB
	}
	x = w >> 5
aC:
	if x <= 0 {
		goto aD
	}
	a4 = 1
	a5 = x - a4
	a6 = w & 2
	if a6 != 0 {
		goto aE
	}
	a7 = a3
aF:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(a4)%32)+a7))))
	if b3 == 32 {
		goto aG
	}
	a8 = x
aH:
	y = a8
	a9 = a6
aI:
	if a9 != 0 {
		goto aJ
	}
	ba = a3
aK:
	if w&17 != 0 {
		goto aL
	}
	bb = ba
aM:
	G = bb
	z = y
aN:
	if z < 0 {
		goto aO
	}
	if z == 0 {
		goto aP
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bd = z - 1
	H = b4
aQ:
	if uint32(H) <= 127 {
		goto aR
	}
aS:
	am = 0
l:
	if am == 0 {
		goto aT
	}
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	an = b + 12
	b6 = m.G0
	J = b6 - 16
	m.G0 = J
	if r < I {
		goto m
	}
	if r != 0 {
		goto aU
	}
	be = 1
aV:
	if be == 0 {
		goto m
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if ao < 0 {
		goto aW
	}
	K = ao >> 5
aX:
	if I < K {
		goto aY
	}
	ap = K
aZ:
	bf = K - ap
	if y < bf {
		goto a0
	}
	bg = bf
a1:
	bh = 0
	if bh <= y {
		goto a2
	}
	L = bh
a3:
	if L <= r {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 0
	b9 = Fn26974(m, n, r, L, J+12)
	a = m.M
m:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	ca = Fn26574(m, 2, n, b+8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < cc {
		goto a6
	}
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+80)))
	if bj&1 != 0 {
		goto a7
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = base.I32_extend16_s(bj)
	if aq < 0 {
		goto a8
	}
	bl = aq >> 5
a9:
	if bl == 0 {
		goto n
	}
	cg = aq & 30
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(cg)
n:
	ch = Fn26725(m, b+76, ca)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	m.T0[ck].(func(*base.Module, int32, int32, int32, int32))(m, l1, g, c+1, b+76)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bm = int32(*(*int16)(unsafe.Add(a, uint32(b)+80)))
	if bm < 0 {
		goto ba
	}
	bn = bm >> 5
bb:
	bo = bn + g
	A = bo
	B = bo + (f + (c ^ -1))
o:
	if A < B {
		av = A
		f = B
		goto w
	}
	O = A
	P = -1
	Q = B
	goto h
aB:
	x = b2
	goto aC
aD:
	y = x
	a9 = w & 2
	goto aI
aE:
	a7 = V
	goto aF
aG:
	a8 = a5
	goto aH
aJ:
	ba = V
	goto aK
aL:
	bb = 0
	goto aM
aO:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if bc != 0 {
		bd = z
		H = bc
		goto aQ
	}
	am = 1
	goto l
aP:
	am = 1
	goto l
aR:
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(H)>>3)&8188)+uint32(_consts[92])))
	if int32(uint32(b5)>>(uint(H)%32))&1 != 0 {
		G = G + 2
		z = bd
		goto aN
	}
	goto aS
aT:
	A = c
	B = f
	goto o
aU:
	be = n
	goto aV
aW:
	K = b7
	goto aX
aY:
	ap = I
	goto aZ
a0:
	bg = y
	goto a1
a2:
	L = bg
	goto a3
a4:
	b8 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if ao&2 != 0 {
		goto bc
	}
	bi = b8
bd:
	Fn26466(m, ap<<1+bi, n, L)
	a = m.M
	goto a5
bc:
	bi = b + 18
	goto bd
a6:
	A = c
	B = f
	goto o
a7:
	bk = b + 76
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	if cd&1 != 0 {
		goto be
	}
bf:
	goto n
be:
	ce = 2
	*(*uint16)(unsafe.Add(a, uint32(bk)+4)) = uint16(ce)
	goto bf
a8:
	bl = cf
	goto a9
ba:
	bn = cm
	goto bb
D:
	cp = Fn26725(m, b+12, e)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bp = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if bp < 0 {
		goto bg
	}
	bq = bp >> 5
bh:
	j = g
	k = c
	l = base.B2i32(bq <= R)
	goto b
bg:
	bq = cr
	goto bh
E:
	br = 1
	goto F
G:
	bs = P
	goto H
I:
	bt = bs
	goto J
}
func Fn25487(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aj, C, ak, e, i, b, D, al, am, f, E, an, F, ao, G, g int32
	var H, I, j, k, ap, r, J, K, aq, ar, L, N, s, O, P, h int32
	var Q, R, l, n, as, t, S, T, at, au, U, V, u, W, av, aw int32
	var o, X, ax, Y, p, v, ay, w, az, Z, aA, q, aB, d, x, aC int32
	var aD, aa, ab, ac, aE, aF, c, y, aG, ad, ae, aH, af, ag, ah, aI int32
	var ai, aJ, z, A, B, aK int32
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < aj {
		goto b
	}
	C = l1 | l2
	if C < 0 {
		goto j
	}
	if C == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak + 1
	if l1 != l2 {
		goto k
	}
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 5 < uint32(l1-1) {
		goto f
	}
	if 7 < l2 {
		goto f
	}
	D = l2<<9 | l1<<12
	if b <= 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+b<<1-2))))
	f = am
n:
	E = 511
	if f&E == E {
		goto d
	}
	if uint32(f-28671) < 4294942721 {
		goto d
	}
	if f&32256 != D {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = 1
	ao = f + F
	*(*uint16)(unsafe.Add(a, uint32(an+b<<(uint(F)%32)-2))) = uint16(ao)
	return
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
k:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = l2 - l1
	if 0 < i {
		goto o
	}
	if 0 <= e {
		goto c
	}
	if -2147483648-e <= i {
		goto c
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + e
	goto l
o:
	if e < 0 {
		goto c
	}
	if uint32(e^2147483647) < uint32(i) {
		goto p
	}
	goto c
f:
	if 60 < l1 {
		goto g
	}
	if 60 < l2 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h <= b {
		goto q
	}
	V = P
	u = b
r:
	W = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u + W
	av = l1<<6 | l2 | 28672
	*(*uint16)(unsafe.Add(a, uint32(V+u<<(uint(W)%32)))) = uint16(av)
	return
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= b {
		goto s
	}
	N = G
	s = b
t:
	O = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s + O
	*(*uint16)(unsafe.Add(a, uint32(N+s<<(uint(O)%32)))) = uint16(D)
	return
m:
	f = 65535
	goto n
s:
	H = l0 + 24
	if H == G {
		goto u
	}
	if g == 2147483647 {
		goto v
	}
	if 1073741822 < g {
		goto w
	}
	I = g << 1
x:
	j = I
y:
	if j-g <= 4 {
		goto z
	}
	k = Fn25472(m, j<<1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if k == 0 {
		goto A
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = J << 1
	if K != 0 {
		goto B
	}
C:
	if r != H {
		goto D
	}
	L = J
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	N = k
	s = L
	goto t
u:
	j = 2000
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
w:
	I = 2147483647
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
a:
	return
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	return
B:
	base.MemoryCopy(m, k, r, K)
	goto C
D:
	Fn25474(m, r)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = ar
	goto E
g:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aw-b <= 4 {
		goto F
	}
	d = b
G:
	x = d + 1
	if l1 <= 60 {
		c = x
		y = l1<<6 | 28672
		goto h
	}
	if uint32(l1) <= 32767 {
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = 1
	ac = 32768
	aE = int32(uint32(l1)>>15) | ac
	*(*uint16)(unsafe.Add(a, uint32(aa+x<<(uint(ab)%32)))) = uint16(aE)
	aF = l1 | ac
	*(*uint16)(unsafe.Add(a, uint32(aa+d<<(uint(ab)%32)+4))) = uint16(aF)
	c = d + 3
	y = int32(uint32(l1)>>24)&64 | 32640
h:
	if l2 <= 60 {
		goto I
	}
	if uint32(l2) <= 32767 {
		goto J
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = af + c<<1
	ah = 32768
	aI = int32(uint32(l2)>>15) | ah
	*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(aI)
	ai = 2
	aJ = l2 | ah
	*(*uint16)(unsafe.Add(a, uint32(ag+ai))) = uint16(aJ)
	z = int32(uint32(l2)>>30) | 62
	A = c + ai
	B = af
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	aK = y | z
	*(*uint16)(unsafe.Add(a, uint32(B+d<<1))) = uint16(aK)
	goto b
q:
	Q = l0 + 24
	if Q == P {
		goto K
	}
	if h == 2147483647 {
		goto L
	}
	if 1073741822 < h {
		goto M
	}
	R = h << 1
N:
	l = R
O:
	if l-h <= 4 {
		goto P
	}
	n = Fn25472(m, l<<1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if n == 0 {
		goto Q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = S << 1
	if T != 0 {
		goto R
	}
S:
	if t != Q {
		goto T
	}
	U = S
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	V = n
	u = U
	goto r
K:
	l = 2000
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
M:
	R = 2147483647
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	return
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	return
R:
	base.MemoryCopy(m, n, t, T)
	goto S
T:
	Fn25474(m, t)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = au
	goto U
F:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = l0 + 24
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	if X == ax {
		goto V
	}
	if o == 2147483647 {
		goto W
	}
	if 1073741822 < o {
		goto X
	}
	Y = o << 1
Y:
	p = Y
Z:
	if p-o <= 4 {
		goto aa
	}
	v = Fn25472(m, p<<1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if v == 0 {
		goto ab
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = az << 1
	if Z != 0 {
		goto ac
	}
ad:
	if w != X {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	q = 1
e:
	if q == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = aB
	goto G
V:
	p = 2000
	goto Z
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	q = 0
	goto e
X:
	Y = 2147483647
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8
	q = 0
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 7
	q = 0
	goto e
ac:
	base.MemoryCopy(m, v, w, Z)
	goto ad
ae:
	Fn25474(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto af
H:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	aD = l1 | 32768
	*(*uint16)(unsafe.Add(a, uint32(aC+x<<1))) = uint16(aD)
	c = d + 2
	y = 32576
	goto h
I:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = l2
	A = c
	B = aG
	goto i
J:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = 1
	aH = l2 | 32768
	*(*uint16)(unsafe.Add(a, uint32(ad+c<<(uint(ae)%32)))) = uint16(aH)
	z = 61
	A = c + ae
	B = ad
	goto i
}
func Fn25757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a3, d, a4, A, W, o, B, an, b, e, i, ao, a5, ap, C, a6 int32
	var aq, a7, a8, a9, ar, ba, as, D, bb, at, E, bc, X, au, p, bd int32
	var be, av, Y, bf, bg, F, bh, aw, bi, ax, ay, Z, az, aA, bj, aa int32
	var aB, aC, bk, aD, bl, aE, aF, bm, aG, bn, bo, bp, f, bq, br, q int32
	var c, bs, bt, g, bu, t, bv, ab, ac, bw, bx, j, u, by, aH, G int32
	var aI, r, aJ, bz, aK, aL, bA, bB, bC, bD, bE, aM, bF, bG, bH, bI int32
	var h, bJ, aN, bK, aO, bL, bM, bN, bO, bP, n, bQ, bR, aP, H, bS int32
	var bT, ad, ae, aQ, v, k, aR, aS, af, bU, aT, aU, I, J, K, L int32
	var bV, bW, aV, bX, bY, ag, bZ, b0, N, O, aW, b1, b2, aX, b3, b4 int32
	var b5, aY, P, ah, ai, aj, aZ, s, b6, Q, R, b7, a0, w, b8, x int32
	var S, b9, ak, al, a1, T, a2, ca, y, U, am, z, V, cb, cc, l int32
	var cd, ce int32
	_, _, _, _, _ = bv, bz, bL, cb, cd
	a3 = m.G0
	d = a3 - 112
	m.G0 = d
	a4 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 24309316
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(A) <= 127 {
		goto v
	}
	if 2047 < uint32(A) {
		W = 224
		goto l
	}
	W = int32(uint32(A)>>6) | -64
l:
	if l2 == l3 {
		goto w
	}
	o = l2
	B = l2
	an = 0
x:
	b = o
y:
	e = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32(i) < uint32(W&255) {
		t = e
		goto m
	}
	if 0 <= base.I32_extend8_s(i) {
		q = i
		c = e
		goto d
	}
	if l3 == e {
		f = e
		goto a
	}
	if 224 <= uint32(i) {
		goto z
	}
	if uint32(i) < 194 {
		f = e
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aG = (bm ^ -128) & 255
	if 63 < uint32(aG) {
		f = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo+i&31<<1))))
	q = bp + aG
	c = b + 2
d:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(bt+q<<1))))
	if g&65023 == 64512 {
		t = c
		goto m
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(bu) <= uint32(g) {
		goto A
	}
	t = c
m:
	if t != l3 {
		b = t
		goto y
	}
	z = t
	V = B
n:
	if l4 == 0 {
		l = z
		goto c
	}
	if l3 == V {
		l = z
		goto c
	}
	cb = Fn25416(m, V, l3, l4, l1, l5, l6)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto b
	}
	l = z
c:
	cd = Fn26714(m, d+48)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto b
	}
	m.G0 = d + 112
	return l
v:
	W = A
	goto l
w:
	z = l2
	V = l2
	goto n
B:
	z = y
	V = U
	goto n
A:
	bv = base.B2i32(o == b)
	if o == b {
		goto C
	}
	ab = b
D:
	if o == b {
		goto E
	}
	ac = 0
F:
	if o == b {
		j = ab
		u = ac
		goto f
	}
	if l4 == 0 {
		j = ab
		u = ac
		goto f
	}
	bw = Fn25416(m, B, b, l4, l1, l5, l6)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	if bw != 0 {
		j = b
		u = 0
		goto f
	}
	l = c
	goto c
a:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	q = br - 1
	c = f
	goto d
z:
	if uint32(i) <= 239 {
		goto G
	}
	if 244 < uint32(i) {
		f = e
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ba = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ar)>>4))+uint32(_consts[93]))))
	as = i - 240
	if int32(uint32(ba)>>(uint(as)%32))&1 == 0 {
		f = e
		goto a
	}
	D = b + 2
	if D == l3 {
		f = D
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	at = (bb ^ -128) & 255
	if 63 < uint32(at) {
		f = D
		goto a
	}
	E = b + 3
	if E == l3 {
		f = E
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	X = (bc ^ -128) & 255
	if 63 < uint32(X) {
		f = E
		goto a
	}
	au = ar&63 | as<<6
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(p)+20)))
	if uint32(bd) <= uint32(au) {
		goto H
	}
	av = au << 12
	Y = at<<6 | X | av
	bf = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bf <= Y {
		goto I
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+22)))
	if bh != 0 {
		goto J
	}
	aw = 2040
K:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(F+av>>14<<1+aw))))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(F+int32(uint32(Y)>>8)&62+bi<<1))))
	ay = ax & 65535
	Z = int32(uint32(Y) >> 4)
	az = Z & 31
	if 0 <= ax {
		goto L
	}
	aa = 1
	aB = 2
	aC = F + ay&32767<<(uint(aa)%32) + Z&24<<(uint(aa)%32) + int32(uint32(az)>>(uint(aB)%32))&6
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	aD = Z & 7 << (uint(aa) % 32)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(aC+aD)+2)))
	aE = bk<<(uint(aD+aB)%32)&196608 | bl
M:
	aF = aE + X&15
N:
	q = aF
	c = b + 4
	goto d
G:
	ao = i & 15
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[94]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(uint32(a5)>>(uint(int32(uint32(ap)>>5))%32))&1 == 0 {
		f = e
		goto a
	}
	C = b + 2
	if C == l3 {
		f = C
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aq = (a6 ^ -128) & 255
	if 63 < uint32(aq) {
		f = C
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+ao<<7+ap&63<<1))))
	q = a9 + aq
	c = b + 3
	goto d
H:
	be = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = be - 2
	c = b + 4
	goto d
I:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = bg - 2
	goto N
J:
	aw = 128
	goto K
L:
	aA = 1
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(F+az<<(uint(aA)%32)+ay<<(uint(aA)%32)))))
	aE = bj
	goto M
C:
	ab = B
	goto D
E:
	ac = an
	goto F
f:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(g) < uint32(by) {
		goto o
	}
	aH = int32(uint32(g) >> 1)
	if 64511 < uint32(g) {
		goto O
	}
	G = 0
P:
	aI = 255
	r = G & aI
	if uint32(r) < uint32(u&aI) {
		goto Q
	}
	aJ = 0
R:
	if aJ != 0 {
		goto o
	}
	bz = base.B2i32(1 < uint32(r))
	if 1 < uint32(r) {
		goto S
	}
	aK = c
T:
	if 1 < uint32(r) {
		goto U
	}
	aL = G
V:
	if 1 < uint32(r) {
		goto p
	}
	if l4 == 0 {
		goto p
	}
	bA = Fn25416(m, j, c, l4, l1, l5, l6)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	if bA != 0 {
		y = c
		U = c
		am = G
		goto g
	}
	l = c
	goto c
b:
	return 0
g:
	if y != l3 {
		o = y
		B = U
		an = am
		goto x
	}
	goto B
p:
	y = c
	U = aK
	am = aL
	goto g
o:
	if l4 == 0 {
		l = j
		goto c
	}
	if j == b {
		goto h
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	if uint32(g) < uint32(bC) {
		goto e
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(g) < uint32(bD) {
		goto W
	}
	if uint32(g) < 64513 {
		goto e
	}
	if g != 65024 {
		goto h
	}
e:
	bH = Fn25416(m, j, b, l4, l1, l5, l6)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	if bH != 0 {
		h = b
		goto q
	}
	l = c
	goto c
O:
	G = aH
	goto P
Q:
	aJ = r
	goto R
S:
	aK = j
	goto T
U:
	aL = aH
	goto V
q:
	Fn25736(m, d+12, l0, d+48, l6)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	aN = 1
	bK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bK {
		goto X
	}
	aO = 0
	bL = Fn25758(m, l0, h, c, aO, aO, d+12, l6)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto b
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if uint32(bN) < 2 {
		goto Y
	}
	bO = Fn25758(m, l0, c, l3, 1, 0, d+12, l6)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	n = bO
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < bQ {
		goto i
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(g) < uint32(bR) {
		goto r
	}
	aP = d + 12
	H = n - h
	bS = base.I32_div_s(H, int32(3))
	bT = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ae = (bT - ad) >> 1
	if H < ae {
		goto j
	}
	if ae < bS {
		goto j
	}
	aQ = 0
	v = aQ
	k = aQ
aa:
	if ae <= v {
		goto ab
	}
	if H <= k {
		goto j
	}
	aR = 1
	aS = v + aR
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ad+v<<(uint(aR)%32)))))
	if af&64512 != 55296 {
		goto ac
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(ad+aS<<1))))
	aT = bU + af<<10 - 56613888
	aU = v + 2
ad:
	I = k + 1
	J = h + k
	K = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	L = K & 255
	if 0 <= K {
		N = L
		O = I
		goto k
	}
	if uint32(K) <= 4294967263 {
		goto ae
	}
	if uint32(K) <= 4294967279 {
		goto af
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	ag = 63
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	N = bY&ag | (L<<18&1835008 | bZ&ag<<12 | b0&ag<<6)
	O = k + 4
k:
	if N == aT {
		v = aU
		k = O
		goto aa
	}
j:
	aW = 0
ag:
	if aW == 0 {
		goto r
	}
	b1 = Fn25416(m, h, n, l4, l1, l5, l6)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
	if b1 == 0 {
		goto i
	}
ah:
	aY = 0
	P = n
	ah = aY
	ai = aY
	aj = n
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aZ != 0 {
		goto ai
	}
aj:
	if ah != 0 {
		l = P
		goto c
	}
	y = P
	U = aj
	am = ai
	goto g
h:
	h = j
	goto q
W:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aM = bE + g&65534
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bF&128 == 0 {
		goto e
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aM-2))))
	if 256 <= uint32(bG) {
		goto h
	}
	goto e
X:
	P = c
	ah = aN
	ai = u
	aj = h
	goto s
Y:
	n = c
	goto Z
i:
	P = n
	ah = aN
	ai = u
	aj = h
	goto s
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	b4 = Fn25414(m, h, n, aX, (b3-aX)>>1, l4, l5, l6)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto b
	}
	if b4 == 0 {
		goto i
	}
	goto ah
ab:
	aW = base.B2i32(H <= k)
	goto ag
ac:
	aT = af
	aU = aS
	goto ad
ae:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	N = L<<6&1984 | bV&63
	O = k + 2
	goto k
af:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	aV = 63
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h+I))))
	N = bW&aV | (L<<12&61440 | bX&aV<<6)
	O = k + 3
	goto k
ai:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	Q = (b6 - aZ) >> 1
	if Q < -1 {
		goto t
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if R&16 == 0 {
		goto t
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a0 = R & 2
	if a0 != 0 {
		goto ak
	}
	w = b7
al:
	if Q == -1 {
		goto am
	}
	if Q < w {
		goto an
	}
	a1 = w
ao:
	T = a1
ap:
	if T <= 1023 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = T
	a2 = R | -32
ar:
	ca = a2 & 65519
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(ca)
t:
	goto aj
ak:
	w = 29
	goto al
am:
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if a0 != 0 {
		goto as
	}
	x = b8
at:
	if w <= 0 {
		al = x
		goto u
	}
	S = x
au:
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if b9 == 0 {
		al = S
		goto u
	}
	ak = S + 2
	if uint32(ak) < uint32(x+w<<1) {
		S = ak
		goto au
	}
	al = ak
u:
	T = (al - x) >> 1
	goto ap
as:
	x = s + 6
	goto at
an:
	a1 = Q
	goto ao
aq:
	a2 = R&31 | T<<5
	goto ar
}
func Fn25767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aU, cc, ax, ay, aV, aW, d, cd, ce, L, cf, aX, e, cg, ch, aY int32
	var r, ci, cj, ck, cl, cm, cn, co, ae, N, cp, az, cq, s, cr, cs int32
	var aZ, t, ct, cu, u, cv, cw, cx, cy, cz, cA, af, cB, l, a0, a1 int32
	var cC, cD, cE, cF, a2, a3, a4, a5, a6, cG, O, ag, a7, P, Q, a8 int32
	var a9, ba, bb, aA, bc, bd, be, bf, v, ah, bg, bh, i, bi, c, n int32
	var f, cH, cI, bj, bk, bl, b, w, cJ, cK, cL, cM, cN, cO, cP, ai int32
	var R, cQ, aB, cR, x, cS, cT, bm, y, cU, cV, z, cW, cX, cY, cZ int32
	var c0, c1, aj, c2, o, bn, bo, c3, c4, c5, c6, bp, bq, br, bs, bt int32
	var c7, S, j, bu, aC, g, c8, c9, da, db, h, dc, A, dd, de, df int32
	var dg, dh, di, dj, ak, T, dk, aD, dl, B, dm, dn, bv, C, do, dp int32
	var D, dq, dr, ds, dt, du, dv, al, dw, p, bw, bx, dx, dy, dz, dA int32
	var by, bz, bA, bB, bC, dB, U, am, bD, V, bE, bF, bG, k, E, dC int32
	var dD, dE, dF, dG, dH, dI, an, W, dJ, aE, dK, F, dL, dM, bH, G int32
	var dN, dO, H, dP, dQ, dR, dS, dT, dU, ao, dV, q, bI, bJ, dW, dX int32
	var dY, dZ, bK, bL, bM, bN, bO, d0, X, aF, ap, Y, bP, bQ, bR, aG int32
	var I, aH, bS, Z, aI, bT, aq, d1, J, d2, bU, bV, K, ar, d3, bW int32
	var aa, d4, ab, as, d5, aJ, aK, bX, at, bY, d6, aL, bZ, d7, d8, aM int32
	var aN, b0, au, d9, b1, ea, eb, b2, b3, b4, aO, ec, ed, aP, ee, b5 int32
	var aQ, b6, aR, b7, ef, b8, eg, eh, b9, ca, cb, av, aw, ei, ej, ek int32
	var aS, ac, aT, ad int32
	_, _, _ = cd, c8, ei
	aU = 0
	if l2 != 0 {
		goto G
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	ax = aU
H:
	ay = ax + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(l1+ax))))
	if aV == 0 {
		goto I
	}
	if uint32(aV) < uint32(cc) {
		ax = ay
		goto H
	}
I:
	aW = l1 + ay
	d = aW - 2
	if l3 == 0 {
		goto w
	}
	if ay == 2 {
		goto w
	}
	cd = Fn25743(m, l3, l1, d, l4)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
w:
	L = 0
	cf = *(*int32)(unsafe.Add(a, uint32(l4)))
	if L < cf {
		ad = d
		goto b
	}
	if uint32(d) <= uint32(l1) {
		P = l1
		Q = L
		goto g
	}
	aX = aW - 4
	e = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(e) < uint32(cg) {
		goto J
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ch+int32(uint32(e)>>8)))))
	if aY == 0 {
		goto K
	}
	if int32(1)<<(uint(int32(uint32(e)>>5)&7)%32)&aY == 0 {
		P = d
		Q = L
		goto g
	}
	if e&-1024 != 55296 {
		goto L
	}
	az = 1
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(az) < uint32(cq) {
		l = az
		goto h
	}
	s = az
M:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cr) <= uint32(s) {
		O = 0
		goto c
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cs) <= uint32(s) {
		l = s
		goto h
	}
	aZ = s & 6
	if 3 <= uint32(aZ) {
		goto N
	}
	ag = int32(uint32(aZ) >> 1)
x:
	if 1 < uint32(ag) {
		goto O
	}
	a7 = d
P:
	P = a7
	Q = ag
g:
	a8 = 0
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if a9 == a8 {
		bd = d
		goto Q
	}
	ba = d
	bb = a9
R:
	if bb == 0 {
		goto S
	}
	aA = ba + 2
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if bc != a8 {
		ba = aA
		bb = bc
		goto R
	}
	bd = aA
Q:
	be = bd
T:
	bf = P
	v = be
	ah = d
	bg = Q
U:
	if v == ah {
		ad = ah
		goto b
	}
	bh = bf
	i = ah
	bi = bg
V:
	c = i
	n = bi
W:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if uint32(f) < uint32(cH) {
		goto X
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(cI+int32(uint32(f)>>8)))))
	if bj != 0 {
		goto Y
	}
Z:
	aC = 0
	g = c + 2
y:
	if g != v {
		c = g
		n = aC
		goto W
	}
	if l3 == 0 {
		goto aa
	}
	if g == i {
		goto ab
	}
	c8 = Fn25743(m, l3, i, g, l4)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	return g
b:
	return ad
G:
	bf = l1
	v = l2
	ah = l1
	bg = aU
	goto U
a:
	return 0
J:
	P = d
	Q = L
	goto g
K:
	P = d
	Q = L
	goto g
c:
	ag = O
	goto x
h:
	a0 = 0
	a1 = l & 65535
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(a1) <= uint32(cC) {
		O = a0
		goto c
	}
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if a1 == cD|1 {
		O = a0
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(l&65535) < uint32(a2) {
		goto ac
	}
	a3 = cF + (l - a2)
ad:
	a4 = cE + a3&65534
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	a6 = int32(uint32(a5) >> 8)
	if a5&128 == 0 {
		O = a6
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a4-1))))
	O = cG<<8 | a6
	goto c
L:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(e) <= 65535 {
		goto ae
	}
	if uint32(e) <= 1114111 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = co - 1
l:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ci+ae<<1))))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(N) < uint32(cp) {
		l = N
		goto h
	}
	if uint32(N) < 64512 {
		s = N
		goto M
	}
	ag = int32(uint32(N)>>1) & 255 * 257
	goto x
ae:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(cj+int32(uint32(e)>>5)&134217726))))
	ae = ck + e&63
	goto l
af:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if !(cl <= e) {
		cn = Fn26383(m, r, e)
		a = m.M
		ae = cn
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ae = cm - 2
	goto l
N:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	u = e + int32(uint32(s)>>3) - cu
	if uint32(u) <= 65535 {
		goto ag
	}
	if uint32(u) <= 1114111 {
		goto ah
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	af = cA - 1
m:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ct+af<<1))))
	l = cB
	goto h
ag:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv+int32(uint32(u)>>5)&134217726))))
	af = cw + u&63
	goto m
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if !(cx <= u) {
		cz = Fn26383(m, t, u)
		a = m.M
		af = cz
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	af = cy - 2
	goto m
ac:
	a3 = l
	goto ad
O:
	a7 = aX
	goto P
S:
	be = 0
	goto T
ai:
	ad = ac
	goto b
aj:
	if c == i {
		goto ak
	}
	if l3 == 0 {
		goto z
	}
	da = Fn25743(m, l3, i, c, l4)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	if da != 0 {
		goto z
	}
	return c
X:
	aC = f ^ -1
	g = c + 2
	goto y
al:
	if f&64512 != 55296 {
		b = f
		goto n
	}
	bk = c + 2
	if bk == v {
		b = f
		goto n
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if bl&64512 != 56320 {
		b = f
		goto n
	}
	b = f<<10 + bl - 56613888
n:
	if b&-1024 != 55296 {
		goto am
	}
	aB = 1
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aB) < uint32(cR) {
		o = aB
		goto i
	}
	x = aB
an:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(cS) <= uint32(x) {
		S = 0
		goto d
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(cT) <= uint32(x) {
		o = x
		goto i
	}
	bm = x & 6
	if 3 <= uint32(bm) {
		goto ao
	}
	j = int32(uint32(bm) >> 1)
A:
	if 255 < uint32(j) {
		goto aj
	}
	if uint32(b) < 65536 {
		goto ap
	}
	bu = 4
aq:
	aC = j
	g = c + bu
	goto y
Y:
	if int32(1)<<(uint(int32(uint32(f)>>5)&7)%32)&bj != 0 {
		goto al
	}
	goto Z
d:
	j = S
	goto A
i:
	bn = 0
	bo = o & 65535
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(bo) <= uint32(c3) {
		S = bn
		goto d
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if bo == c4|1 {
		S = bn
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(o&65535) < uint32(bp) {
		goto ar
	}
	bq = c6 + (o - bp)
as:
	br = c5 + bq&65534
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	bt = int32(uint32(bs) >> 8)
	if bs&128 == 0 {
		S = bt
		goto d
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(br-1))))
	S = c7<<8 | bt
	goto d
am:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(b) <= 65535 {
		goto at
	}
	if uint32(b) <= 1114111 {
		goto au
	}
	cP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ai = cP - 1
o:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+ai<<1))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(R) < uint32(cQ) {
		o = R
		goto i
	}
	if uint32(R) < 64512 {
		x = R
		goto an
	}
	j = int32(uint32(R)>>1) & 255 * 257
	goto A
at:
	cK = *(*int32)(unsafe.Add(a, uint32(w)))
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(cK+int32(uint32(b)>>5)&134217726))))
	ai = cL + b&63
	goto o
au:
	cM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if !(cM <= b) {
		cO = Fn26383(m, w, b)
		a = m.M
		ai = cO
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ai = cN - 2
	goto o
ao:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	z = b + int32(uint32(x)>>3) - cV
	if uint32(z) <= 65535 {
		goto av
	}
	if uint32(z) <= 1114111 {
		goto aw
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aj = c1 - 1
p:
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(cU+aj<<1))))
	o = c2
	goto i
av:
	cW = *(*int32)(unsafe.Add(a, uint32(y)))
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+int32(uint32(z)>>5)&134217726))))
	aj = cX + z&63
	goto p
aw:
	cY = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if !(cY <= z) {
		c0 = Fn26383(m, y, z)
		a = m.M
		aj = c0
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aj = cZ - 2
	goto p
ar:
	bq = o
	goto as
ap:
	bu = 2
	goto aq
aa:
	return g
ab:
	return g
q:
	if uint32(b) < 65536 {
		goto ax
	}
	bS = 4
ay:
	Z = c + bS
	if uint32(aG&255) <= uint32(int32(uint32(j)>>8)) {
		goto az
	}
	if l3 == 0 {
		goto aA
	}
	aQ = aH - I
	b6 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < b6-aR {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aR
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	if eh&2 != 0 {
		goto aC
	}
	b9 = eg
aD:
	ca = aR
	cb = b9
aE:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = ca
	aw = Fn25768(m, l0, Z, v)
	a = m.M
	ei = Fn25756(m, l0, I, aw, av, av, l3, l4)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ek {
		ad = aw
		goto b
	}
	aS = aw
	ac = aw
	aT = av
B:
	if v != ac {
		bh = aS
		i = ac
		bi = aT
		goto V
	}
	goto ai
ak:
	aG = n
	I = bh
	aH = i
	goto q
z:
	if n < 0 {
		goto aF
	}
	V = c - 2
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bE&64512 != 56320 {
		ap = V
		Y = n
		goto r
	}
	if uint32(V) <= uint32(i) {
		ap = V
		Y = n
		goto r
	}
	bF = c - 4
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if bG&64512 != 55296 {
		ap = V
		Y = n
		goto r
	}
	k = bE + bG<<10 - 56613888
	if k&-1024 != 55296 {
		goto aG
	}
	aE = 1
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aE) < uint32(dK) {
		q = aE
		goto j
	}
	F = aE
aH:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(dL) <= uint32(F) {
		X = 0
		goto e
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(dM) <= uint32(F) {
		q = F
		goto j
	}
	bH = F & 6
	if 3 <= uint32(bH) {
		goto aI
	}
	aF = int32(uint32(bH) >> 1)
C:
	ap = bF
	Y = aF
r:
	if 1 < uint32(Y) {
		goto aJ
	}
	bP = c
aK:
	bQ = Y
	bR = bP
aL:
	aG = bQ
	I = bR
	aH = c
	goto q
aF:
	h = n ^ -1
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if uint32(h) < uint32(dc) {
		aG = 0
		I = c
		aH = c
		goto q
	}
	if h&-1024 != 55296 {
		goto aM
	}
	aD = 1
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(aD) < uint32(dl) {
		p = aD
		goto k
	}
	B = aD
aN:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(dm) <= uint32(B) {
		U = 0
		goto f
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(dn) <= uint32(B) {
		p = B
		goto k
	}
	bv = B & 6
	if 3 <= uint32(bv) {
		goto aO
	}
	am = int32(uint32(bv) >> 1)
D:
	if 1 < uint32(am) {
		goto aP
	}
	bD = 0
aQ:
	bQ = am
	bR = c + bD
	goto aL
f:
	am = U
	goto D
k:
	bw = 0
	bx = p & 65535
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(bx) <= uint32(dx) {
		U = bw
		goto f
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if bx == dy|1 {
		U = bw
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(p&65535) < uint32(by) {
		goto aR
	}
	bz = dA + (p - by)
aS:
	bA = dz + bz&65534
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	bC = int32(uint32(bB) >> 8)
	if bB&128 == 0 {
		U = bC
		goto f
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(bA-1))))
	U = dB<<8 | bC
	goto f
aM:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if uint32(h) <= 65535 {
		goto aT
	}
	if uint32(h) <= 1114111 {
		goto aU
	}
	dj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ak = dj - 1
s:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(dd+ak<<1))))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(T) < uint32(dk) {
		p = T
		goto k
	}
	if uint32(T) < 64512 {
		B = T
		goto aN
	}
	am = int32(uint32(T)>>1) & 255 * 257
	goto D
aT:
	de = *(*int32)(unsafe.Add(a, uint32(A)))
	df = int32(*(*uint16)(unsafe.Add(a, uint32(de+int32(uint32(h)>>5)&134217726))))
	ak = df + h&63
	goto s
aU:
	dg = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if !(dg <= h) {
		di = Fn26383(m, A, h)
		a = m.M
		ak = di
		goto s
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ak = dh - 2
	goto s
aO:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	D = h + int32(uint32(B)>>3) - dp
	if uint32(D) <= 65535 {
		goto aV
	}
	if uint32(D) <= 1114111 {
		goto aW
	}
	dv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	al = dv - 1
t:
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(do+al<<1))))
	p = dw
	goto k
aV:
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq+int32(uint32(D)>>5)&134217726))))
	al = dr + D&63
	goto t
aW:
	ds = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if !(ds <= D) {
		du = Fn26383(m, C, D)
		a = m.M
		al = du
		goto t
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)+12))
	al = dt - 2
	goto t
aR:
	bz = p
	goto aS
aP:
	bD = -2
	goto aQ
e:
	aF = X
	goto C
j:
	bI = 0
	bJ = q & 65535
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(bJ) <= uint32(dW) {
		X = bI
		goto e
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if bJ == dX|1 {
		X = bI
		goto e
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(q&65535) < uint32(bK) {
		goto aX
	}
	bL = dZ + (q - bK)
aY:
	bM = dY + bL&65534
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	bO = int32(uint32(bN) >> 8)
	if bN&128 == 0 {
		X = bO
		goto e
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(bM-1))))
	X = d0<<8 | bO
	goto e
aG:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if uint32(k) <= 65535 {
		goto aZ
	}
	if uint32(k) <= 1114111 {
		goto a0
	}
	dI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	an = dI - 1
u:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(dC+an<<1))))
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(W) < uint32(dJ) {
		q = W
		goto j
	}
	if uint32(W) < 64512 {
		F = W
		goto aH
	}
	aF = int32(uint32(W)>>1) & 255 * 257
	goto C
aZ:
	dD = *(*int32)(unsafe.Add(a, uint32(E)))
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(dD+int32(uint32(k)>>5)&134217726))))
	an = dE + k&63
	goto u
a0:
	dF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if !(dF <= k) {
		dH = Fn26383(m, E, k)
		a = m.M
		an = dH
		goto u
	}
	dG = *(*int32)(unsafe.Add(a, uint32(E)+12))
	an = dG - 2
	goto u
aI:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	H = k + int32(uint32(F)>>3) - dO
	if uint32(H) <= 65535 {
		goto a1
	}
	if uint32(H) <= 1114111 {
		goto a2
	}
	dU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ao = dU - 1
v:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(dN+ao<<1))))
	q = dV
	goto j
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(G)))
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(dP+int32(uint32(H)>>5)&134217726))))
	ao = dQ + H&63
	goto v
a2:
	dR = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if !(dR <= H) {
		dT = Fn26383(m, G, H)
		a = m.M
		ao = dT
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ao = dS - 2
	goto v
aX:
	bL = q
	goto aY
aJ:
	bP = ap
	goto aK
ax:
	bS = 2
	goto ay
az:
	if j&254 != 0 {
		goto a3
	}
	aI = Z
a4:
	if l3 == 0 {
		goto a5
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) < 65536 {
		goto a6
	}
	aq = 2
a7:
	if bT < aq {
		goto a8
	}
	b3 = bT
a9:
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = b3 - aq
	if uint32(b) <= 65535 {
		goto ba
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ec = b&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(aO)+2)) = uint16(ec)
	ed = int32(uint32(b)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(aO))) = uint16(ed)
	aP = aO + 4
bb:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aP
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(ee)
	b5 = 1
bc:
	if b5 == 0 {
		ad = Z
		goto b
	}
	aS = aI
	ac = Z
	aT = j
	goto B
a3:
	aI = I
	goto a4
a5:
	aS = aI
	ac = Z
	aT = j
	goto B
a6:
	aq = 1
	goto a7
a8:
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bV = d2 - bU
	K = bV >> 1
	if K < -1 {
		goto E
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(J)+4)))
	if ar&16 == 0 {
		goto E
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bW = ar & 2
	if bW != 0 {
		goto bd
	}
	aa = d3
be:
	if K == -1 {
		goto bf
	}
	if K < aa {
		goto bg
	}
	bX = aa
bh:
	at = bX
bi:
	if at <= 1023 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = at
	bY = ar | -32
bk:
	d6 = bY & 65519
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(d6)
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bZ = aq + K
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	if d8&2 != 0 {
		goto bl
	}
	aM = d7 << 1
bm:
	if aM < bZ {
		goto bn
	}
	aN = aM
bo:
	if aN <= 256 {
		goto bp
	}
	b0 = aN
bq:
	au = Fn26718(m, aL, b0)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = au
	if au == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = au + bV
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = au + (d1 - bU)
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+4)))
	if eb&2 != 0 {
		goto bs
	}
	b2 = ea
bt:
	b3 = b2 - K
	goto a9
bd:
	aa = 29
	goto be
bf:
	d4 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if bW != 0 {
		goto bu
	}
	ab = d4
bv:
	if aa <= 0 {
		aK = ab
		goto F
	}
	as = ab
bw:
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if d5 == 0 {
		aK = as
		goto F
	}
	aJ = as + 2
	if uint32(aJ) < uint32(ab+aa<<1) {
		as = aJ
		goto bw
	}
	aK = aJ
F:
	at = (aK - ab) >> 1
	goto bi
bu:
	ab = J + 6
	goto bv
bg:
	bX = K
	goto bh
bj:
	bY = ar&31 | at<<5
	goto bk
bl:
	aM = 58
	goto bm
bn:
	aN = bZ
	goto bo
bp:
	b0 = 256
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	b5 = 0
	goto bc
bs:
	b2 = 29
	goto bt
ba:
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(b)
	aP = b4 + 2
	goto bb
aA:
	return I
aB:
	b7 = b6 - aQ
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = b7
	ef = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	ca = b7
	cb = ef + aQ>>1
	goto aE
aC:
	b9 = 29
	goto aD
}
func Fn25950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, f, aS int32
	var X, aT, E, aU, aV, aW, Y, aX, aY, Z, aZ, a0, a1, aa, d, ab int32
	var ac, ad, a2, a3, a4, a5, a6, a7, ae, a8, k, af, F, a9, ba, bb int32
	var r, bc, bd, l, be, bf, n, bg, ag, ah, bh, G, bi, bj, bk, bl int32
	var bm, s, bn, g, ai, bo, bp, t, bq, u, br, bs, bt, bu, bv, bw int32
	var bx, by, aj, H, bz, bA, bB, bC, ak, bD, bE, c, al, bF, bG, bH int32
	var am, I, v, J, bI, bJ, bK, K, bL, bM, L, bN, bO, bP, bQ, N int32
	var bR, bS, bT, an, ao, w, j, ap, O, bU, aq, x, bV, ar, P, bW int32
	var as, y, Q, at, bX, R, au, av, aw, S, ax, z, bY, ay, az, A int32
	var aA, aB, aC, bZ, aD, aE, b0, b1, b2, b3, b4, T, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, aF, cg, ch, ci, h, i, U, B, o int32
	var C, cj, ck, cl, p, q, cm, cn, V, W, co, cp, cq, cr, cs, D int32
	_, _, _, _, _, _, _ = a4, bD, bO, b0, b2, b8, cm
	b = 0
	aG = m.G0
	e = aG + -64
	m.G0 = e
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if b < aH {
		D = b
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+48))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto p
	}
	Fn26561(m, 25708816)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if aR == 0 {
		goto q
	}
r:
	a0 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(a0)
	*(*int32)(unsafe.Add(a, uint32(e))) = 24309316
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	d = 0
	ab = b
s:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if ac&1 != 0 {
		goto t
	}
	ad = ac & 30
u:
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ad)
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+24))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ae = Fn26443(m, a7, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		al = ab
		goto g
	}
	if 0 < aa {
		goto v
	}
w:
	if d != 0 {
		g = d
		goto h
	}
	ah = Fn25472(m, 24)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if ah == 0 {
		goto x
	}
	G = Fn27064(m, ah, 15819, 0, 5, l3)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bj <= 0 {
		g = G
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	m.T0[bl].(func(*base.Module, int32))(m, G)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	s = 0
	bn = *(*int32)(unsafe.Add(a, uint32(l3)))
	if s < bn {
		p = s
		q = s
		goto c
	}
	g = s
h:
	ai = Fn25472(m, 64)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if ai != 0 {
		goto y
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bp {
		h = g
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	h = g
	i = b
b:
	U = 0
	if h == U {
		p = U
		q = i
		goto c
	}
	B = U
	o = h
	C = i
e:
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	m.T0[ck].(func(*base.Module, int32))(m, o)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	p = B
	q = C
c:
	cm = Fn26714(m, e)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	V = p
	W = q
i:
	co = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn27846(m, co)
	a = m.M
	if V == 0 {
		D = W
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+68))
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	D = cr
d:
	m.G0 = e - -64
	return D
a:
	return 0
p:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	D = aO
	goto d
z:
	p = t
	q = 0
	goto c
j:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	m.T0[ch].(func(*base.Module, int32))(m, l)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	h = d
	i = b
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = aF
	V = b
	W = aF
	goto i
q:
	f = Fn25472(m, 56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if f == 0 {
		goto A
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aT <= X {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
D:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y != 0 {
		goto E
	}
F:
	Fn24939(m, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Z = 0
	V = Z
	W = Z
	goto i
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aZ)+20)) = 17747
	goto r
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = 15819
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aW <= 0 {
		goto G
	}
	goto D
B:
	E = f + 4
	Fn26436(m, E, 15835, 15836, 0, l3)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aV <= 0 {
		goto H
	}
	goto C
E:
	Fn26438(m, Y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto F
g:
	if al == 0 {
		w = b
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn23109(m, bF, c+4, c, l3)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bH {
		h = d
		i = b
		goto b
	}
	if d == 0 {
		w = b
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am <= 0 {
		w = b
		goto f
	}
	I = am + 1
I:
	v = I - 2
	J = 0
	if v < J {
		K = J
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bI <= v {
		K = J
		goto k
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+v<<2)))
	K = bK
k:
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	L = Fn25472(m, 64)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if L != 0 {
		goto J
	}
K:
	Fn26445(m, bM, L, c, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	N = 0
	bR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if N < bR {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
	Fn27077(m, d, v)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	an = 1
	ao = I - an
	if uint32(an) < uint32(ao) {
		I = ao
		goto I
	}
	w = N
f:
	if l2 == 0 {
		goto l
	}
	j = c + 4
	ap = 47
	O = 0
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aq < O {
		goto M
	}
	x = aq >> 5
N:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(j)+4)))
	if ar&2 != 0 {
		goto O
	}
	P = bV
P:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = base.I32_extend16_s(ar)
	if as < 0 {
		goto Q
	}
	y = as >> 5
R:
	if O < y {
		goto S
	}
	Q = y
T:
	at = 0
	bX = m.G0
	R = bX - 16
	m.G0 = R
	*(*uint16)(unsafe.Add(a, uint32(R)+14)) = uint16(ap)
	au = y - Q
	if x < au {
		goto U
	}
	av = au
V:
	aw = 0
	if aw <= x {
		goto W
	}
	S = aw
X:
	if S <= 0 {
		A = at
		goto m
	}
	ax = S << 1
	z = P + Q<<1
Y:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if ap == bY {
		goto Z
	}
	ay = 2
	az = ax - ay
	if az != 0 {
		ax = az
		z = z + ay
		goto Y
	}
	A = at
m:
	m.G0 = R + 16
	if A != 0 {
		goto aa
	}
	aA = -1
ab:
	if aA == 0 {
		goto ac
	}
	b2 = Fn26720(m, l2, j)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
ad:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if b4&1 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	T = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if T != 0 {
		goto ae
	}
n:
	b8 = Fn26714(m, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	Fn24939(m, c)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	h = d
	i = w
	goto b
af:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	bD = Fn26707(m, n+4, e)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = l
	c = n
	al = ak
	goto g
t:
	ad = 2
	goto u
v:
	k = 0
ag:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	F = 0
	if k < F {
		r = F
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if a9 <= k {
		r = F
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+k<<2)))
	r = bb
o:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	l = m.T0[bd].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, l1, l0, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bf <= 0 {
		goto ah
	}
	if l != 0 {
		goto j
	}
	h = d
	i = b
	goto b
ai:
	ag = k + 1
	if aa != ag {
		k = ag
		goto ag
	}
	goto w
ah:
	if l == 0 {
		goto ai
	}
	n = Fn25472(m, 72)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if n != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto j
y:
	u = Fn26707(m, ai, e)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bs <= 0 {
		goto aj
	}
ak:
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	m.T0[bv].(func(*base.Module, int32))(m, u)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	h = g
	i = b
	goto b
x:
	t = 0
	bq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t < bq {
		p = t
		q = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto z
al:
	Fn27072(m, g, u, l3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = 0
	H = base.B2i32(by <= aj)
	if H == aj {
		goto am
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+28))
	bB = m.T0[bA].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		d = g
		ab = 1
		goto s
	}
	B = H
	o = g
	C = b
	goto e
aj:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if bt&1 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto ak
am:
	B = H
	o = g
	C = b
	goto e
J:
	bO = Fn26707(m, L, K)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	goto K
L:
	B = 0
	o = d
	C = N
	goto e
l:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+56))
	ce = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l0, cb)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	h = d
	i = ce
	goto b
M:
	x = bU
	goto N
O:
	P = c + 10
	goto P
Q:
	y = bW
	goto R
S:
	Q = O
	goto T
U:
	av = x
	goto V
W:
	S = av
	goto X
Z:
	A = z
	goto m
aa:
	aA = (A - P) >> 1
	goto ab
ac:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aB&1 != 0 {
		goto an
	}
	aC = aB & 30
ao:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(aC)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if aD < 0 {
		goto ap
	}
	aE = aD >> 5
aq:
	b0 = Fn26753(m, l2, j, 1, aE-1)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto ad
an:
	aC = 2
	goto ao
ap:
	aE = bZ
	goto aq
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	m.T0[b6].(func(*base.Module, int32))(m, T)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn26104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, V, t, W, u, X, Y, Z, g, h, v, f, d, b, aa, ab int32
	var ac, w, ad, ae, i, n, af, o, c, ag, ah, x, ai, aj, ak, j int32
	var p, al, q, y, z, A, B, C, r, l, D, E, F, G, H, I int32
	var J, K, am, L, an, ao, s, N, O, P, Q, R, ap, S, aq, ar int32
	var k, T, e, as int32
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < 0 {
		goto l
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if uint32(l0) <= 55295 {
		goto m
	}
	if uint32(l0) <= 65535 {
		goto n
	}
	if 1114111 < uint32(l0) {
		g = 3596
		goto c
	}
	if 919551 < uint32(l0) {
		g = 13540
		goto c
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[96]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+Y<<1)+uint32(_consts[97]))))
	g = l0&31 + Z<<2
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[97]))))
	if h&8 == 0 {
		goto o
	}
	v = int32(uint32(h)>>3) & 8190
	f = v + 24077218
	d = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[98]))))
	if d&16384 != 0 {
		goto p
	}
	if d&128 == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d&127)+uint32(_consts[99]))))
	C = 2
	if d&256 != 0 {
		goto q
	}
	r = f + B<<1
r:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	D = int32(uint32(l) >> 8)
	if l5 != 0 {
		goto s
	}
	E = int32(uint32(l) >> 12)
t:
	F = E & 15
	if F == 0 {
		goto a
	}
	G = 15
	if l5 != 0 {
		goto u
	}
	H = D & G
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + l&G<<1 + int32(uint32(l)>>3)&30 + H<<1 + 2
	e = F
b:
	as = m.G0
	m.G0 = as + 32
	return e
l:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = 0
	goto b
d:
	if k == l0 {
		goto w
	}
	T = t
x:
	e = T ^ k
	goto b
m:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[97]))))
	g = l0&31 + W<<2
	goto c
n:
	if uint32(l0) < 56320 {
		goto y
	}
	u = 0
z:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+u)+uint32(_consts[97]))))
	g = l0&31 + X<<2
	goto c
y:
	u = 640
	goto z
o:
	if h&3 != 1 {
		k = l0
		goto d
	}
	k = l0 + base.I32_extend16_s(h)>>7
	goto d
a:
	I = 3
	if h&I != 1 {
		goto i
	}
	if d&16 == 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[99]))))
	K = 0
	if d&256 == K {
		goto A
	}
	L = f + J<<2
	an = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(L)+2)))
	s = an<<16 | ao
B:
	if d&1024 != 0 {
		goto C
	}
	N = s
D:
	e = N + l0
	goto b
p:
	if l0 != 105 {
		goto E
	}
	if l4 == 2 {
		e = 304
		goto b
	}
E:
	if l0 != 775 {
		goto g
	}
	if l4 != 3 {
		goto g
	}
	if l1 == 0 {
		goto a
	}
	b = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, -1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto j
	}
	if b < 0 {
		goto a
	}
	if 55296 <= uint32(b) {
		goto F
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[97]))))
	i = b&31 + ae<<2
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[97]))))
	if n&8 != 0 {
		goto G
	}
	o = n & 96
H:
	if o == 32 {
		goto h
	}
	if o != 96 {
		goto a
	}
I:
	c = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l2, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto j
	}
	if c < 0 {
		goto g
	}
	if uint32(c) <= 55295 {
		goto J
	}
	if uint32(c) <= 65535 {
		goto K
	}
	if 1114111 < uint32(c) {
		j = 3596
		goto f
	}
	if 919551 < uint32(c) {
		j = 13540
		goto f
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[96]))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+aj<<1)+uint32(_consts[97]))))
	j = c&31 + ak<<2
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[97]))))
	if p&8 == 0 {
		goto L
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8190)+uint32(_consts[98]))))
	q = int32(uint32(al)>>7) & 96
M:
	if q == 96 {
		goto I
	}
	if q == 32 {
		goto h
	}
g:
	if l0 != 1415 {
		goto a
	}
	if l5 != 0 {
		goto N
	}
	y = 24108406
O:
	if l5 != 0 {
		goto P
	}
	z = 24108418
Q:
	if l4 == 6 {
		goto R
	}
	A = z
S:
	*(*int32)(unsafe.Add(a, uint32(l3))) = A
	e = 2
	goto b
j:
	return 0
F:
	if 65536 <= uint32(b) {
		goto T
	}
	if uint32(b) < 56320 {
		goto U
	}
	w = 0
V:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+w)+uint32(_consts[97]))))
	i = b&31 + ad<<2
	goto e
T:
	if 1114111 < uint32(b) {
		i = 3596
		goto e
	}
	if 919551 < uint32(b) {
		i = 13540
		goto e
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[96]))))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ab<<1)+uint32(_consts[97]))))
	i = b&31 + ac<<2
	goto e
U:
	w = 640
	goto V
G:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(n)>>3)&8190)+uint32(_consts[98]))))
	o = int32(uint32(af)>>7) & 96
	goto H
J:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[97]))))
	j = c&31 + ah<<2
	goto f
K:
	if uint32(c) < 56320 {
		goto W
	}
	x = 0
X:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+x)+uint32(_consts[97]))))
	j = c&31 + ai<<2
	goto f
W:
	x = 640
	goto X
L:
	q = p & 96
	goto M
N:
	y = 24108400
	goto O
P:
	z = 24108412
	goto Q
R:
	A = y
	goto S
q:
	r = f + B<<(uint(C)%32) + C
	goto r
s:
	E = D
	goto t
u:
	H = 0
	goto v
i:
	if d&8 != 0 {
		goto Y
	}
	O = 1
Z:
	if O == 0 {
		P = I
		goto k
	}
	if d&4 != 0 {
		P = 2
		goto k
	}
	e = l0 ^ -1
	goto b
A:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(f+J<<1))))
	s = am
	goto B
C:
	N = K - s
	goto D
k:
	Q = -1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(Q<<(uint(P)%32))^int64(Q))&d)+uint32(_consts[99]))))
	if d&256 == 0 {
		goto aa
	}
	S = f + R<<2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(S)+2)))
	k = aq<<16 | ar
	goto d
Y:
	O = l5
	goto Z
aa:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(f+R<<1))))
	k = ap
	goto d
w:
	T = -1
	goto x
}
func Fn26473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, Z, n, t, x, L, h, b, o, N, aa, aP, ab, ac, aQ, ad int32
	var y, aR, ae, O, af, ag, ah, ai, z, aj, aS, ak, i, f, al, A int32
	var B, aT, aU, am, an, j, e, ao, P, C, Q, k, c, p, R, ap int32
	var aV, aq, ar, aW, as, D, aX, at, au, av, aw, ax, E, ay, aY, az int32
	var S, l, g, aA, F, G, aZ, H, a0, T, U, u, I, V, d, q int32
	var W, aB, aC, a1, aD, X, aE, a2, aF, J, a3, aG, aH, aI, aJ, aK int32
	var K, aL, a4, aM, aN, v, w, r, aO, Y int32
	s = 0
	switch l1 {
	case 0, 3:
		H = s
		goto e
	case 1:
		goto o
	case 2, 4:
		goto p
	default:
	}
	H = -1
e:
	return H
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T < u {
		goto q
	}
	Y = U
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Y
	return Y
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = j
	U = ao + base.B2i32(a0 != 0)
	goto g
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 <= an {
		H = an
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= ao {
		goto s
	}
	P = 0
	if j <= P {
		F = P
		G = s
		goto h
	}
	C = P
	Q = s
t:
	k = 1
	c = C + k
	p = int32(*(*int8)(unsafe.Add(a, uint32(C+e))))
	if 0 <= p {
		l = k
		g = c
		goto a
	}
	if c == j {
		l = k
		g = c
		goto a
	}
	R = p & 255
	if 4294967264 <= uint32(p) {
		goto u
	}
	if uint32(p) < 4294967234 {
		l = k
		g = c
		goto a
	}
	E = c
	ay = R & 31
v:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(E+e))))
	if aY <= -65 {
		goto w
	}
	l = k
	g = E
a:
	aA = Q + l
	if g < j {
		C = g
		Q = aA
		goto t
	}
	F = g
	G = aA
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G - base.B2i32(aZ != 0)
	T = F
	U = G
	goto g
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= Z {
		H = Z
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n <= 0 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 0
	L = s
y:
	h = 1
	b = x + h
	o = int32(*(*int8)(unsafe.Add(a, uint32(x+t))))
	if 0 <= o {
		i = h
		f = b
		goto b
	}
	if b == n {
		i = h
		f = b
		goto b
	}
	N = o & 255
	if 4294967264 <= uint32(o) {
		goto z
	}
	if uint32(o) < 4294967234 {
		i = h
		f = b
		goto b
	}
	z = b
	aj = N & 31
A:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(z+t))))
	if aS <= -65 {
		goto B
	}
	i = h
	f = z
b:
	al = i + L
	if f < n {
		x = f
		L = al
		goto y
	}
	A = f
	B = al
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aT == A {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = B - base.B2i32(aU != 0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = am
	return am
x:
	A = 0
	B = s
	goto i
B:
	if uint32(aj) < 1024 {
		goto E
	}
	ak = 2
F:
	i = ak
	f = z + 1
	goto b
j:
	A = n
	B = L + 1
	goto i
z:
	if uint32(o) <= 4294967279 {
		goto G
	}
	if 4294967284 < uint32(o) {
		i = h
		f = b
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ac)>>4))+uint32(_consts[100]))))
	ad = N - 240
	if int32(uint32(aQ)>>(uint(ad)%32))&1 == 0 {
		O = b
		goto k
	}
	y = x + 2
	if y == n {
		goto j
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y+t))))
	ae = aR ^ -128
	if uint32(ae&255) <= 63 {
		goto H
	}
	O = y
k:
	i = h
	f = O
	goto b
l:
	ai = af + 1
	if ai == n {
		goto j
	}
	z = ai
	aj = ah&255 | ag<<6
	goto A
H:
	af = y
	ag = ac&63 | ad<<6
	ah = ae
	goto l
G:
	aa = N & 15
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[94]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
	if int32(uint32(aP)>>(uint(int32(uint32(ab)>>5))%32))&1 == 0 {
		O = b
		goto k
	}
	af = b
	ag = aa
	ah = ab & 63
	goto l
E:
	ak = 1
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	goto D
f:
	l = k
	g = S
	goto a
w:
	if uint32(ay) < 1024 {
		goto I
	}
	az = 2
J:
	l = az
	g = E + 1
	goto a
m:
	F = j
	G = Q + 1
	goto h
u:
	if uint32(p) <= 4294967279 {
		goto K
	}
	if 4294967284 < uint32(p) {
		l = k
		g = c
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	aW = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(ar)>>4))+uint32(_consts[100]))))
	as = R - 240
	if int32(uint32(aW)>>(uint(as)%32))&1 == 0 {
		S = c
		goto f
	}
	D = C + 2
	if D == j {
		goto m
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	at = aX ^ -128
	if 63 < uint32(at&255) {
		S = D
		goto f
	}
	au = D
	av = ar&63 | as<<6
	aw = at
L:
	ax = au + 1
	if ax == j {
		goto m
	}
	E = ax
	ay = aw&255 | av<<6
	goto v
K:
	ap = R & 15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[94]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	if int32(uint32(aV)>>(uint(int32(uint32(aq)>>5))%32))&1 == 0 {
		S = c
		goto f
	}
	au = c
	av = ap
	aw = aq & 63
	goto L
I:
	az = 1
	goto J
q:
	I = T
	V = U
M:
	d = I + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(I+e))))
	if 0 <= q {
		v = d
		goto c
	}
	if d == u {
		v = d
		goto c
	}
	W = q & 255
	if 4294967264 <= uint32(q) {
		goto N
	}
	if uint32(q) < 4294967234 {
		v = d
		goto c
	}
	K = d
	aL = W & 31
O:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(K+e))))
	if -65 < a4 {
		v = K
		goto c
	}
	if uint32(aL) < 1024 {
		goto P
	}
	aM = 2
Q:
	w = aM
	r = K + 1
d:
	aO = w + V
	if r < u {
		I = r
		V = aO
		goto M
	}
	Y = aO
	goto r
c:
	w = 1
	r = v
	goto d
n:
	aN = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	return aN
N:
	if uint32(q) <= 4294967279 {
		goto R
	}
	if 4294967284 < uint32(q) {
		v = d
		goto c
	}
	X = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(aE)>>4))+uint32(_consts[100]))))
	aF = W - 240
	if int32(uint32(a2)>>(uint(aF)%32))&X == 0 {
		w = X
		r = d
		goto d
	}
	J = I + 2
	if J == u {
		goto n
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+e))))
	aG = a3 ^ -128
	if 63 < uint32(aG&255) {
		w = X
		r = J
		goto d
	}
	aH = J
	aI = aE&63 | aF<<6
	aJ = aG
S:
	aK = aH + 1
	if aK == u {
		goto n
	}
	K = aK
	aL = aJ&255 | aI<<6
	goto O
R:
	aB = 1
	aC = W & 15
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[94]))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	if int32(uint32(a1)>>(uint(int32(uint32(aD)>>5))%32))&aB == 0 {
		w = aB
		r = d
		goto d
	}
	aH = d
	aI = aC
	aJ = aD & 63
	goto S
P:
	aM = 1
	goto Q
}
func Fn26624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, aL, aM, f, U, r, y, V, z, aN, aO, aP, aQ, A, aR, B int32
	var i, aS, W, s, X, Y, C, aT, t, u, Z, j, aa, ab, ac, aU int32
	var aV, aW, ad, aX, ae, aY, D, k, d, E, aZ, a0, a1, b, g, af int32
	var a2, ag, ah, ai, aj, ak, F, al, a3, am, a4, G, a5, an, e, l int32
	var ao, n, v, H, a6, a7, a8, a9, ba, I, ap, bb, aq, bc, ar, as int32
	var at, o, J, K, L, N, au, bd, be, bf, bg, bh, O, av, bi, aw int32
	var bj, ax, P, ay, c, az, aA, bk, aB, aC, w, h, aD, aE, bl, p int32
	var bm, aF, Q, bn, bo, aG, bp, bq, br, bs, bt, aH, aI, R, bu, bv int32
	var bw, bx, by, bz, bA, bB, aJ, aK, bC, bD, bE, bF, bG, bH, S, T int32
	var q, bI int32
	_ = aT
	x = 0
	aL = m.G0
	m.G0 = aL - 32
	aM = m.G0
	if aM < x {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 == f {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ac == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if aU == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+36))
	ad = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if aY <= 0 {
		goto c
	}
	D = ae
	k = 0
	d = x
r:
	E = 0
	if k < E {
		b = E
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aZ <= k {
		b = E
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+k<<2)))
	b = a1
i:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(g) < 32 {
		h = d
		goto b
	}
	af = base.B2i32(l3 <= f)
	if af == 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = g >> 5
	if g < 0 {
		goto t
	}
	ai = ah
u:
	aj = ah
	ak = ag
	F = ai - 1
v:
	if g < 0 {
		goto w
	}
	al = aj
x:
	if uint32(F) < uint32(al) {
		goto y
	}
	G = 65535
z:
	if base.B2i32(af == 0)&base.B2i32(uint32(ad) < uint32(G&65535)) != 0 {
		p = d
		goto g
	}
	if G&65535 != ad {
		h = d
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if an < 0 {
		goto A
	}
	e = an >> 5
B:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < l3 {
		goto C
	}
	at = l - l3
	if at < e {
		goto D
	}
	o = e
E:
	if o < 2 {
		c = o
		goto d
	}
	J = 1
	K = e - 2
	L = e<<(uint(J)%32) - 4
	N = l - J
	au = o - J
F:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	bf = m.T0[be].(func(*base.Module, int32, int32) int32)(m, l1, N)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if O < 0 {
		goto G
	}
	av = O >> 5
H:
	if uint32(K) < uint32(av) {
		goto I
	}
	ax = 65535
J:
	if bf != ax&65535 {
		goto j
	}
	P = 1
	ay = au - P
	if ay != 0 {
		K = K - P
		L = L - 2
		N = N - P
		au = ay
		goto F
	}
	c = o
d:
	if l4 == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l3 {
		goto K
	}
	aA = az - l3
L:
	if c != aA {
		goto k
	}
	q = 1
e:
	bI = m.G0
	m.G0 = bI + 32
	return q
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if U == 0 {
		goto M
	}
	z = U
N:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aP = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, z, 65535)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aa = aP
O:
	if aa == 0 {
		goto P
	}
	if l4 != 0 {
		goto Q
	}
	ab = 2
R:
	q = ab
	goto e
S:
	A = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 65535 < aR {
		j = x
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(r)+16))
	i = B - 1
	if B < 2 {
		j = i
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(A+B<<2-8)))
	if aS < 65536 {
		j = i
		goto f
	}
	W = int32(uint32(i) >> 1)
	if W == 0 {
		j = i
		goto f
	}
	s = W
	X = i
	Y = 0
T:
	C = *(*int32)(unsafe.Add(a, uint32(A+s<<2)))
	aT = base.B2i32(65535 < C)
	if 65535 < C {
		goto U
	}
	t = s
V:
	if 65535 < C {
		goto W
	}
	u = X
X:
	Z = int32(uint32(t+u) >> 1)
	if t != Z {
		s = Z
		X = u
		Y = t
		goto T
	}
	j = u
f:
	aa = j & 1
	goto O
M:
	r = l0
Y:
	y = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if y == 0 {
		goto S
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if V == 0 {
		r = y + 4
		goto Y
	}
	z = V
	goto N
a:
	return 0
U:
	t = Y
	goto V
W:
	u = s
	goto X
P:
	q = 0
	goto e
Q:
	ab = 1
	goto R
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l3 <= Q {
		R = Q
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+40))
	aG = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, l1, Q)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+28))
	bs = m.T0[br].(func(*base.Module, int32, int32) int32)(m, l0, aG)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bs == 0 {
		R = aH
		goto l
	}
	if uint32(aG) < 65536 {
		goto Z
	}
	aI = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(l2))) = aH + aI
	T = 2
m:
	q = T
	goto e
ab:
	if p == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l3 {
		goto ac
	}
	aF = 0 - p
ad:
	*(*int32)(unsafe.Add(a, uint32(l2))) = bm + aF
	q = 2
	goto e
g:
	goto ab
b:
	aD = k + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bl = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aD < bl {
		D = aE
		k = aD
		d = h
		goto r
	}
	p = h
	goto g
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = g >> 5
	ak = a2
	F = 0
	goto v
t:
	ai = ag
	goto u
w:
	al = ak
	goto x
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g&2 != 0 {
		goto ae
	}
	am = a3
af:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+am))))
	G = a4
	goto z
ae:
	am = b + 6
	goto af
A:
	e = a5
	goto B
j:
	c = 0
	goto d
C:
	ao = l3 - l
	if ao < e {
		goto ag
	}
	n = e
ah:
	if n < 2 {
		c = n
		goto d
	}
	v = 1
	H = 2
ai:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	a8 = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l1, v+l)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if I < 0 {
		goto aj
	}
	ap = I >> 5
ak:
	if uint32(v) < uint32(ap) {
		goto al
	}
	ar = 65535
am:
	if a8 != ar&65535 {
		goto j
	}
	as = v + 1
	if as != n {
		v = as
		H = H + 2
		goto ai
	}
	c = n
	goto d
ag:
	n = ao
	goto ah
aj:
	ap = ba
	goto ak
al:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if I&2 != 0 {
		goto an
	}
	aq = bb
ao:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(aq+H))))
	ar = bc
	goto am
an:
	aq = b + 6
	goto ao
D:
	o = at
	goto E
G:
	av = bh
	goto H
I:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if O&2 != 0 {
		goto ap
	}
	aw = bi
aq:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(aw+L))))
	ax = bj
	goto J
ap:
	aw = b + 6
	goto aq
k:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aB < 0 {
		goto ar
	}
	aC = aB >> 5
as:
	if c != aC {
		h = d
		goto b
	}
	if d < c {
		goto at
	}
	w = d
au:
	if l3 <= f {
		goto av
	}
	if c < d {
		p = w
		goto g
	}
	h = w
	goto b
K:
	aA = l3 - az
	goto L
ar:
	aC = bk
	goto as
at:
	w = c
	goto au
av:
	h = w
	goto b
ac:
	aF = p
	goto ad
l:
	if R <= l3 {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+40))
	bw = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, l1, R)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+28))
	bA = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, l0, bw)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA == 0 {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	aK = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK
	if aJ <= 0 {
		S = 2
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+40))
	bE = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, l1, aK)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bG - base.B2i32(65535 < uint32(bE))
	T = 2
	goto m
Z:
	aI = 1
	goto aa
h:
	T = S
	goto m
n:
	if l4 != 0 {
		goto aw
	}
o:
	S = 0
	goto h
aw:
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH == l3 {
		S = 1
		goto h
	}
	goto o
	goto o
}
func Fn26681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, ap, h, aq, ar, as, w, at, au, av, aw, ax, D, x, j, ay int32
	var E, az, aA, F, b, e, aB, G, aC, aD, aE, k, aF, H, aG, aH int32
	var l, I, n, J, aI, aJ, aK, aL, aM, aN, K, aO, L, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, y, a0, a1, a2, a3, a4, N, z int32
	var o, a5, O, a6, a7, P, c, f, a8, Q, a9, ba, bb, p, bc, R int32
	var S, T, U, V, W, bd, be, q, X, r, Y, bf, bg, bh, bi, A int32
	var bj, bk, bl, bm, bn, Z, B, s, bo, aa, bp, bq, ab, d, g, br int32
	var ac, bs, bt, bu, t, bv, ad, ae, af, ag, ah, bw, ai, C, aj, ak int32
	var al, am, bx, by, u, an, v, ao, bz, bA, bB, bC int32
	_, _, _, _, _, _, _, _, _, _, _ = av, aG, aI, aQ, aV, a2, bd, bf, bl, bx, bz
	i = 0
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < aq {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ar|as != 0 {
		goto a
	}
	switch l1 - 28672 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	if l1 == 8192 {
		goto n
	}
	if uint32(l1) <= 75 {
		goto o
	}
	if uint32(l1-4096) <= 26 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = h + 16
	return l0
l:
	A = Fn26661(m, 28672, l3)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bk {
		goto a
	}
	bl = Fn26631(m, l0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Z = base.I32_div_s(bn, int32(2))
	if Z <= 0 {
		goto f
	}
	B = -1
	s = i
q:
	bo = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(bo+s<<3)))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+s<<3+4)))
	ab = bq - 1
	if aa <= ab {
		goto r
	}
	v = B
s:
	ao = s + 1
	if ao != Z {
		B = v
		s = ao
		goto q
	}
	if v < 0 {
		goto f
	}
	bz = Fn26597(m, l0, v, 1114111)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto b
	}
f:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bB&1 == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bC {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
m:
	y = Fn26661(m, 28673, l3)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < a1 {
		goto a
	}
	a2 = Fn26631(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	N = base.I32_div_s(a4, int32(2))
	if N <= 0 {
		goto g
	}
	z = -1
	o = i
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	O = *(*int32)(unsafe.Add(a, uint32(a5+o<<3)))
	a6 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+o<<3+4)))
	P = a7 - 1
	if O <= P {
		goto u
	}
	r = z
v:
	Y = o + 1
	if Y != N {
		z = r
		o = Y
		goto t
	}
	if r < 0 {
		goto g
	}
	bf = Fn26597(m, l0, r, 1114111)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
g:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if bh&1 == 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bi {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
n:
	w = Fn26661(m, 8192, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		goto a
	}
	av = Fn26631(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)+16))
	D = base.I32_div_s(ax, int32(2))
	if D <= 0 {
		goto h
	}
	x = -1
	j = i
w:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+8))
	E = *(*int32)(unsafe.Add(a, uint32(ay+j<<3)))
	az = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az+j<<3+4)))
	F = aA - 1
	if E <= F {
		goto x
	}
	n = x
y:
	J = j + 1
	if J != D {
		x = n
		j = J
		goto w
	}
	if n < 0 {
		goto h
	}
	aI = Fn26597(m, l0, n, 1114111)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
h:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aK&1 == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aL {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto a
b:
	return 0
x:
	b = E
	e = x
z:
	if uint32(b) <= 55295 {
		goto A
	}
	if uint32(b) <= 65535 {
		goto B
	}
	if 1114111 < uint32(b) {
		k = 4756
		goto c
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[89]))))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+aD<<1)+uint32(_consts[90]))))
	k = b&31 + aE<<2
c:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[90]))))
	if int32(uint32(l2)>>(uint(aF&31)%32))&1 != 0 {
		goto C
	}
	if e < 0 {
		l = e
		goto i
	}
	aG = Fn26597(m, l0, e, b-1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	l = -1
i:
	I = b + 1
	if F+1 != I {
		b = I
		e = l
		goto z
	}
	n = l
	goto y
A:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[90]))))
	k = b&31 + aB<<2
	goto c
B:
	if uint32(b) < 56320 {
		goto D
	}
	G = 0
E:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+G)+uint32(_consts[90]))))
	k = b&31 + aC<<2
	goto c
D:
	G = 640
	goto E
C:
	if e < 0 {
		goto F
	}
	H = e
G:
	l = H
	goto i
F:
	H = b
	goto G
o:
	if uint32(l2) <= 1 {
		goto H
	}
	aV = Fn26631(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto a
H:
	aM = Fn26667(m, l1, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	K = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO <= K {
		goto I
	}
	L = K
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aP {
		goto a
	}
	aQ = Fn26602(m, l0, L, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if l2 != 0 {
		goto a
	}
	aS = Fn26641(m, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	Fn26638(m, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
I:
	L = aM
	goto J
p:
	aX = Fn26661(m, l1, l3)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	Fn26680(m, l0, 18108, h+8, aX, l3)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	goto a
u:
	c = O
	f = z
K:
	if uint32(l2) <= 11 {
		goto L
	}
	V = 0
M:
	if V != 0 {
		goto N
	}
	if f < 0 {
		q = f
		goto j
	}
	bd = Fn26597(m, l0, f, c-1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	q = -1
j:
	X = c + 1
	if P+1 != X {
		c = X
		f = q
		goto K
	}
	r = q
	goto v
L:
	if uint32(c) <= 55295 {
		goto O
	}
	if uint32(c) <= 65535 {
		goto P
	}
	if 1114111 < uint32(c) {
		p = 6052
		goto d
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[101]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ba<<1)+uint32(_consts[102]))))
	p = c&31 + bb<<2
d:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[102]))))
	R = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[103])))
	S = int32(uint32(R) >> 26)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[104]))))
	if 4294967290 <= uint32(l2-10) {
		U = base.B2i32(S&T != 0) & base.B2i32(uint32(R) < 3221225472)
		goto Q
	}
	U = base.B2i32(T == S)
Q:
	V = U
	goto M
O:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[102]))))
	p = c&31 + a8<<2
	goto d
P:
	if uint32(c) < 56320 {
		goto R
	}
	Q = 0
S:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+Q)+uint32(_consts[102]))))
	p = c&31 + a9<<2
	goto d
R:
	Q = 640
	goto S
N:
	if f < 0 {
		goto T
	}
	W = f
U:
	q = W
	goto j
T:
	W = c
	goto U
r:
	d = aa
	g = B
V:
	if uint32(d) <= 55295 {
		goto W
	}
	if uint32(d) <= 65535 {
		goto X
	}
	if 1114111 < uint32(d) {
		t = 6052
		goto e
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&4194302)+uint32(_consts[101]))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&126+bt<<1)+uint32(_consts[102]))))
	t = d&31 + bu<<2
e:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[102]))))
	ad = *(*int32)(unsafe.Add(a, uint32(bv<<2)+uint32(_consts[105])))
	ae = 1023
	af = ad & ae
	ag = ad & 4095
	if uint32(ag) <= uint32(ae) {
		al = base.B2i32(af == l2)
		goto Y
	}
	ah = af << 1
	if 3072 <= uint32(ag) {
		goto Z
	}
	ai = ah + 24135808
aa:
	if uint32(l2) <= 32767 {
		goto ab
	}
	ak = 0
ac:
	al = ak
Y:
	if al != 0 {
		goto ad
	}
	if g < 0 {
		u = g
		goto k
	}
	bx = Fn26597(m, l0, g, d-1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	u = -1
k:
	an = d + 1
	if ab+1 != an {
		d = an
		g = u
		goto V
	}
	v = u
	goto s
W:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454)+uint32(_consts[102]))))
	t = d&31 + br<<2
	goto e
X:
	if uint32(d) < 56320 {
		goto ae
	}
	ac = 0
af:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&268435454+ac)+uint32(_consts[102]))))
	t = d&31 + bs<<2
	goto e
ae:
	ac = 640
	goto af
Z:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(ah)+uint32(_consts[106]))))
	ai = bw<<1 + 24135808
	goto aa
ab:
	C = ai
ag:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if uint32(aj) < uint32(l2) {
		C = C + 2
		goto ag
	}
	ak = base.B2i32(l2 == aj&32767)
	goto ac
ad:
	if g < 0 {
		goto ah
	}
	am = g
ai:
	u = am
	goto k
ah:
	am = d
	goto ai
}
