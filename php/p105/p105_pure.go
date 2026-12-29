//go:build !arm64 && !amd64

package p105

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p104"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var bi, bS, bT, bU, bV, aQ, bW, bj, aR, bk, aS, bl, aT, bX, bm, bY int64
	var bn, bZ, ah, b0, b1 int64
	var b2, b, b3, b4, b5, J, aU, b6, b7, K, aV, b8, b9, L, aW, ca int32
	var cb, N, aX, cc, aY, bo, bp, ai, O, aj, cd, P, aZ, ce, cf, Q int32
	var a0, cg, ch, R, a1, ci, a2, bq, br, ak, S, al, cj, T, a3, ck int32
	var a4, bs, bt, am, U, an, cl, V, a5, cm, cn, W, a6, co, cp, X int32
	var a7, cq, cr, Y, a8, cs, ct, Z, a9, cu, ao, ba, cv int32
	var bu, bv, aa, bw, bx, ab, d, cw, ap, aq, cx, cy, cz, cA, t, cB float64
	var ar, as, cC, cD, cE, cF, u, e, cG, at, au, cH, cI, cJ, cK, v float64
	var cL, av, aw, cM, cN, cO, cP, w, f, x, cQ, cR, cS, ac, cT, bb float64
	var g, bc, by, h, cU, ax, ay, cV, cW, cX, cY, y, cZ, az, aA, c0 float64
	var c1, c2, c3, z, bz, bA, bB, bC, i, c4, aB, aC, c5, c6, c7, c8 float64
	var A, bd, bD, j, B, c9, da, db, ad, dc, be, k, bE, bf, dd, aD float64
	var aE, de, df, dg, dh, C, s, ae, di, dj, dk, af, dl, bg, l, bF float64
	var bG, n, dm, aF, aG, dn, do, dp, dq, D, o, dr, aH, aI, ds, dt float64
	var du, dv, E, dw, aJ, aK, dx, dy, dz, dA, F, dB, aL, aM, dC, dD float64
	var dE, dF, G, I, dG, aN, aO, dH, dI, dJ, dK, H, p, bH, r, bI float64
	var q, bJ, bK, bL, c, bh, aP, bM, bN, ag, bO, bP, bQ, bR float64
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 12
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bi
	bS = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Fn343(m, l0, 0)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto r
	}
	b = Fn324(m)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto r
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bU
	Fn343(m, b, 0)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto r
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bu = base.F64_convert_i64_s(bW)
	bv = float64(-360)
	aa = base.F64_add(base.F64_add(base.F64_add(base.F64_add(base.F64_div(bu, float64(86400)), float64(2.4405875e+06)), float64(-2.451545e+06)), float64(2)), base.F64_div(l1, bv))
	bw = base.F64_add(base.F64_mul(aa, float64(0.9856002585)), float64(356.047))
	bx = base.F64_add(bw, base.F64_mul(base.F64_floor(base.F64_mul(bw, float64(0.002777777777777778))), bv))
	ab = base.F64_add(base.F64_mul(aa, float64(-1.151e-09)), float64(0.016709))
	d = base.F64_mul(bx, float64(0.017453292519943295))
	b5 = m.G0
	J = b5 - 16
	m.G0 = J
	aU = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(aU) <= 1072243195 {
		goto w
	}
	if 2146435072 <= uint32(aU) {
		goto x
	}
	b6 = Fn27895(m, d, J)
	a = m.M
	ap = *(*float64)(unsafe.Add(a, uint32(J)+8))
	aq = *(*float64)(unsafe.Add(a, uint32(J)))
	switch b6&3 - 1 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	cx = Fn27896(m, aq, ap, 1)
	a = m.M
	t = cx
d:
	m.G0 = J + 16
	b7 = m.G0
	K = b7 - 16
	m.G0 = K
	aV = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(d))>>32)) & 2147483647
	if uint32(aV) <= 1072243195 {
		goto B
	}
	if 2146435072 <= uint32(aV) {
		u = base.F64_sub(d, d)
		goto e
	}
	b8 = Fn27895(m, d, K)
	a = m.M
	ar = *(*float64)(unsafe.Add(a, uint32(K)+8))
	as = *(*float64)(unsafe.Add(a, uint32(K)))
	switch b8&3 - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		goto E
	default:
	}
	cC = Fn27894(m, as, ar)
	a = m.M
	u = cC
e:
	m.G0 = K + 16
	e = base.F64_mul(base.F64_add(bx, base.F64_mul(base.F64_mul(base.F64_mul(ab, float64(57.29577951308232)), t), base.F64_add(base.F64_mul(ab, u), float64(1)))), float64(0.017453292519943295))
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	aW = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aW) <= 1072243195 {
		goto F
	}
	if 2146435072 <= uint32(aW) {
		v = base.F64_sub(e, e)
		goto f
	}
	ca = Fn27895(m, e, L)
	a = m.M
	at = *(*float64)(unsafe.Add(a, uint32(L)+8))
	au = *(*float64)(unsafe.Add(a, uint32(L)))
	switch ca&3 - 1 {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	cH = Fn27894(m, au, at)
	a = m.M
	v = cH
f:
	m.G0 = L + 16
	cb = m.G0
	N = cb - 16
	m.G0 = N
	aX = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if uint32(aX) <= 1072243195 {
		goto J
	}
	if 2146435072 <= uint32(aX) {
		goto K
	}
	cc = Fn27895(m, e, N)
	a = m.M
	av = *(*float64)(unsafe.Add(a, uint32(N)+8))
	aw = *(*float64)(unsafe.Add(a, uint32(N)))
	switch cc&3 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	cM = Fn27896(m, aw, av, 1)
	a = m.M
	w = cM
g:
	m.G0 = N + 16
	f = base.F64_mul(base.F64_sqrt(base.F64_sub(float64(1), base.F64_mul(ab, ab))), w)
	x = base.F64_sub(v, ab)
	if base.F64_eq(x, x)&base.F64_eq(f, f) == 0 {
		goto O
	}
	bj = base.I64_reinterpret_f64(x)
	aY = base.I32_wrap_i64(int64(uint64(bj) >> 32))
	bo = base.I32_wrap_i64(bj)
	if aY-1072693248|bo == 0 {
		goto P
	}
	bp = int32(uint32(aY)>>30) & 2
	aR = base.I64_reinterpret_f64(f)
	ai = bp | base.I32_wrap_i64(int64(uint64(aR)>>63))
	O = base.I32_wrap_i64(int64(uint64(aR)>>32)) & 2147483647
	if O|base.I32_wrap_i64(aR) == 0 {
		goto Q
	}
	aj = aY & 2147483647
	if aj|bo == 0 {
		goto R
	}
	if aj != 2146435072 {
		goto S
	}
	if O != 2146435072 {
		goto T
	}
	cR = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[0])))
	g = cR
a:
	bc = base.F64_add(base.F64_add(base.F64_mul(aa, float64(4.70935e-05)), float64(282.9404)), base.F64_mul(g, float64(57.29577951308232)))
	if base.F64_ge(bc, float64(360)) != 0 {
		goto U
	}
	by = bc
V:
	h = base.F64_mul(by, float64(0.017453292519943295))
	cd = m.G0
	P = cd - 16
	m.G0 = P
	aZ = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(aZ) <= 1072243195 {
		goto W
	}
	if 2146435072 <= uint32(aZ) {
		y = base.F64_sub(h, h)
		goto h
	}
	ce = Fn27895(m, h, P)
	a = m.M
	ax = *(*float64)(unsafe.Add(a, uint32(P)+8))
	ay = *(*float64)(unsafe.Add(a, uint32(P)))
	switch ce&3 - 1 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	cV = Fn27894(m, ay, ax)
	a = m.M
	y = cV
h:
	m.G0 = P + 16
	cf = m.G0
	Q = cf - 16
	m.G0 = Q
	a0 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if uint32(a0) <= 1072243195 {
		goto aa
	}
	if 2146435072 <= uint32(a0) {
		goto ab
	}
	cg = Fn27895(m, h, Q)
	a = m.M
	az = *(*float64)(unsafe.Add(a, uint32(Q)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(Q)))
	switch cg&3 - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	c0 = Fn27896(m, aA, az, 1)
	a = m.M
	z = c0
i:
	m.G0 = Q + 16
	bz = base.F64_add(base.F64_mul(aa, float64(0.985647352)), float64(818.9874))
	bA = float64(0.002777777777777778)
	bB = float64(-360)
	bC = base.F64_add(l1, base.F64_add(base.F64_add(bz, base.F64_mul(base.F64_floor(base.F64_mul(bz, bA)), bB)), float64(180)))
	i = base.F64_mul(base.F64_add(base.F64_mul(aa, float64(-3.563e-07)), float64(23.4393)), float64(0.017453292519943295))
	ch = m.G0
	R = ch - 16
	m.G0 = R
	a1 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a1) <= 1072243195 {
		goto af
	}
	if 2146435072 <= uint32(a1) {
		A = base.F64_sub(i, i)
		goto j
	}
	ci = Fn27895(m, i, R)
	a = m.M
	aB = *(*float64)(unsafe.Add(a, uint32(R)+8))
	aC = *(*float64)(unsafe.Add(a, uint32(R)))
	switch ci&3 - 1 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
	}
	c5 = Fn27894(m, aC, aB)
	a = m.M
	A = c5
j:
	m.G0 = R + 16
	bd = base.F64_sqrt(base.F64_add(base.F64_mul(x, x), base.F64_mul(f, f)))
	bD = base.F64_mul(z, bd)
	j = base.F64_mul(A, bD)
	B = base.F64_mul(bd, y)
	if base.F64_eq(B, B)&base.F64_eq(j, j) == 0 {
		goto aj
	}
	bk = base.I64_reinterpret_f64(B)
	a2 = base.I32_wrap_i64(int64(uint64(bk) >> 32))
	bq = base.I32_wrap_i64(bk)
	if a2-1072693248|bq == 0 {
		goto ak
	}
	br = int32(uint32(a2)>>30) & 2
	aS = base.I64_reinterpret_f64(j)
	ak = br | base.I32_wrap_i64(int64(uint64(aS)>>63))
	S = base.I32_wrap_i64(int64(uint64(aS)>>32)) & 2147483647
	if S|base.I32_wrap_i64(aS) == 0 {
		goto al
	}
	al = a2 & 2147483647
	if al|bq == 0 {
		goto am
	}
	if al != 2146435072 {
		goto an
	}
	if S != 2146435072 {
		goto ao
	}
	da = *(*float64)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[0])))
	k = da
b:
	bE = base.F64_sub(base.F64_add(bC, base.F64_mul(base.F64_floor(base.F64_mul(bC, bA)), bB)), base.F64_mul(k, float64(57.29577951308232)))
	bf = base.F64_add(base.F64_div(base.F64_add(bE, base.F64_mul(base.F64_floor(base.F64_add(base.F64_mul(bE, float64(0.002777777777777778)), float64(0.5))), float64(-360))), float64(-15)), float64(12))
	cj = m.G0
	T = cj - 16
	m.G0 = T
	a3 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if uint32(a3) <= 1072243195 {
		goto ap
	}
	if 2146435072 <= uint32(a3) {
		goto aq
	}
	ck = Fn27895(m, i, T)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(T)+8))
	aE = *(*float64)(unsafe.Add(a, uint32(T)))
	switch ck&3 - 1 {
	case 0:
		goto ar
	case 1:
		goto as
	case 2:
		goto at
	default:
	}
	de = Fn27896(m, aE, aD, 1)
	a = m.M
	C = de
k:
	m.G0 = T + 16
	s = base.F64_mul(C, bD)
	ae = base.F64_sqrt(base.F64_add(base.F64_mul(B, B), base.F64_mul(j, j)))
	if base.F64_eq(ae, ae)&base.F64_eq(s, s) == 0 {
		goto au
	}
	bl = base.I64_reinterpret_f64(ae)
	a4 = base.I32_wrap_i64(int64(uint64(bl) >> 32))
	bs = base.I32_wrap_i64(bl)
	if a4-1072693248|bs == 0 {
		goto av
	}
	bt = int32(uint32(a4)>>30) & 2
	aT = base.I64_reinterpret_f64(s)
	am = bt | base.I32_wrap_i64(int64(uint64(aT)>>63))
	U = base.I32_wrap_i64(int64(uint64(aT)>>32)) & 2147483647
	if U|base.I32_wrap_i64(aT) == 0 {
		goto aw
	}
	an = a4 & 2147483647
	if an|bs == 0 {
		goto ax
	}
	if an != 2146435072 {
		goto ay
	}
	if U != 2146435072 {
		goto az
	}
	dj = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[0])))
	l = dj
c:
	if l4 != 0 {
		goto aA
	}
	bF = l3
aB:
	bG = base.F64_mul(bf, float64(3600))
	*(*int64)(unsafe.Add(a, uint32(l9))) = base.I64_trunc_sat_f64_s(base.F64_add(bG, bu))
	n = base.F64_mul(l2, float64(0.017453292519943295))
	cl = m.G0
	V = cl - 16
	m.G0 = V
	a5 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if uint32(a5) <= 1072243195 {
		goto aC
	}
	if 2146435072 <= uint32(a5) {
		D = base.F64_sub(n, n)
		goto l
	}
	cm = Fn27895(m, n, V)
	a = m.M
	aF = *(*float64)(unsafe.Add(a, uint32(V)+8))
	aG = *(*float64)(unsafe.Add(a, uint32(V)))
	switch cm&3 - 1 {
	case 0:
		goto aD
	case 1:
		goto aE
	case 2:
		goto aF
	default:
	}
	dn = Fn27894(m, aG, aF)
	a = m.M
	D = dn
l:
	m.G0 = V + 16
	o = base.F64_mul(base.F64_mul(l, float64(57.29577951308232)), float64(0.017453292519943295))
	cn = m.G0
	W = cn - 16
	m.G0 = W
	a6 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a6) <= 1072243195 {
		goto aG
	}
	if 2146435072 <= uint32(a6) {
		E = base.F64_sub(o, o)
		goto m
	}
	co = Fn27895(m, o, W)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(W)+8))
	aI = *(*float64)(unsafe.Add(a, uint32(W)))
	switch co&3 - 1 {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
	}
	ds = Fn27894(m, aI, aH)
	a = m.M
	E = ds
m:
	m.G0 = W + 16
	cp = m.G0
	X = cp - 16
	m.G0 = X
	a7 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if uint32(a7) <= 1072243195 {
		goto aK
	}
	if 2146435072 <= uint32(a7) {
		goto aL
	}
	cq = Fn27895(m, n, X)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(X)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(X)))
	switch cq&3 - 1 {
	case 0:
		goto aM
	case 1:
		goto aN
	case 2:
		goto aO
	default:
	}
	dx = Fn27896(m, aK, aJ, 1)
	a = m.M
	F = dx
n:
	m.G0 = X + 16
	cr = m.G0
	Y = cr - 16
	m.G0 = Y
	a8 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(o))>>32)) & 2147483647
	if uint32(a8) <= 1072243195 {
		goto aP
	}
	if 2146435072 <= uint32(a8) {
		goto aQ
	}
	cs = Fn27895(m, o, Y)
	a = m.M
	aL = *(*float64)(unsafe.Add(a, uint32(Y)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(Y)))
	switch cs&3 - 1 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	}
	dC = Fn27896(m, aM, aL, 1)
	a = m.M
	G = dC
o:
	m.G0 = Y + 16
	I = base.F64_mul(bF, float64(0.017453292519943295))
	ct = m.G0
	Z = ct - 16
	m.G0 = Z
	a9 = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(I))>>32)) & 2147483647
	if uint32(a9) <= 1072243195 {
		goto aU
	}
	if 2146435072 <= uint32(a9) {
		goto aV
	}
	cu = Fn27895(m, I, Z)
	a = m.M
	aN = *(*float64)(unsafe.Add(a, uint32(Z)+8))
	aO = *(*float64)(unsafe.Add(a, uint32(Z)))
	switch cu&3 - 1 {
	case 0:
		goto aW
	case 1:
		goto aX
	case 2:
		goto aY
	default:
	}
	dH = Fn27896(m, aO, aN, 1)
	a = m.M
	H = dH
p:
	m.G0 = Z + 16
	p = base.F64_div(base.F64_sub(H, base.F64_mul(F, G)), base.F64_mul(D, E))
	if base.F64_ge(p, float64(1)) != 0 {
		goto aZ
	}
	if base.F64_le(p, float64(-1)) != 0 {
		goto a0
	}
	ah = base.I64_reinterpret_f64(p)
	ao = base.I32_wrap_i64(int64(uint64(ah)>>32)) & 2147483647
	if 1072693248 <= uint32(ao) {
		goto a1
	}
	if uint32(ao) <= 1071644671 {
		goto a2
	}
	if ah < 0 {
		goto a3
	}
	bL = float64(1)
	c = base.F64_mul(base.F64_sub(bL, p), float64(0.5))
	bh = base.F64_sqrt(c)
	aP = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bh) & -4294967296)
	bM = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bL)), bh), base.F64_div(base.F64_sub(c, base.F64_mul(aP, aP)), base.F64_add(bh, aP))), aP)
	bN = base.F64_add(bM, bM)
a4:
	ag = bN
q:
	bO = base.F64_div(base.F64_mul(ag, float64(57.29577951308232)), float64(15))
	bP = base.F64_sub(bf, bO)
	*(*float64)(unsafe.Add(a, uint32(l5))) = bP
	bQ = float64(3600)
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l7))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bP, bQ), base.F64_convert_i64_s(b0)))
	bR = base.F64_add(bf, bO)
	*(*float64)(unsafe.Add(a, uint32(l6))) = bR
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l8))) = base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(bR, bQ), base.F64_convert_i64_s(b1)))
	ba = 0
v:
	Fn325(m, b)
	a = m.M
	cv = m.ExcPending
	if cv == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+176)) = bS
		return ba
	}
r:
	return 0
w:
	if uint32(aU) < 1045430272 {
		t = d
		goto d
	}
	cw = Fn27896(m, d, float64(0), 0)
	a = m.M
	t = cw
	goto d
x:
	t = base.F64_sub(d, d)
	goto d
A:
	cA = Fn27894(m, aq, ap)
	a = m.M
	t = base.F64_neg(cA)
	goto d
z:
	cz = Fn27896(m, aq, ap, 1)
	a = m.M
	t = base.F64_neg(cz)
	goto d
y:
	cy = Fn27894(m, aq, ap)
	a = m.M
	t = cy
	goto d
B:
	if uint32(aV) < 1044816030 {
		u = float64(1)
		goto e
	}
	cB = Fn27894(m, d, float64(0))
	a = m.M
	u = cB
	goto e
E:
	cF = Fn27896(m, as, ar, 1)
	a = m.M
	u = cF
	goto e
D:
	cE = Fn27894(m, as, ar)
	a = m.M
	u = base.F64_neg(cE)
	goto e
C:
	cD = Fn27896(m, as, ar, 1)
	a = m.M
	u = base.F64_neg(cD)
	goto e
F:
	if uint32(aW) < 1044816030 {
		v = float64(1)
		goto f
	}
	cG = Fn27894(m, e, float64(0))
	a = m.M
	v = cG
	goto f
I:
	cK = Fn27896(m, au, at, 1)
	a = m.M
	v = cK
	goto f
H:
	cJ = Fn27894(m, au, at)
	a = m.M
	v = base.F64_neg(cJ)
	goto f
G:
	cI = Fn27896(m, au, at, 1)
	a = m.M
	v = base.F64_neg(cI)
	goto f
J:
	if uint32(aX) < 1045430272 {
		w = e
		goto g
	}
	cL = Fn27896(m, e, float64(0), 0)
	a = m.M
	w = cL
	goto g
K:
	w = base.F64_sub(e, e)
	goto g
N:
	cP = Fn27894(m, aw, av)
	a = m.M
	w = base.F64_neg(cP)
	goto g
M:
	cO = Fn27896(m, aw, av, 1)
	a = m.M
	w = base.F64_neg(cO)
	goto g
L:
	cN = Fn27894(m, aw, av)
	a = m.M
	w = cN
	goto g
O:
	g = base.F64_add(f, x)
	goto a
P:
	cQ = Fn27891(m, f)
	a = m.M
	g = cQ
	goto a
s:
	g = bb
	goto a
T:
	cT = *(*float64)(unsafe.Add(a, uint32(ai<<3)+uint32(_consts[1])))
	bb = cT
	goto s
S:
	if base.B2i32(O != 2146435072)&base.B2i32(uint32(O) <= uint32(aj+67108864)) == 0 {
		goto a5
	}
	if bp != 0 {
		goto a6
	}
a7:
	cS = Fn27891(m, base.F64_abs(base.F64_div(f, x)))
	a = m.M
	ac = cS
a8:
	switch ai - 1 {
	case 0:
		goto a9
	case 1:
		goto ba
	case 2:
		goto bb
	default:
		bb = ac
		goto s
	}
bc:
	g = float64(-3.141592653589793)
	goto a
bd:
	g = float64(3.141592653589793)
	goto a
Q:
	switch ai - 2 {
	case 0:
		goto bd
	case 1:
		goto bc
	default:
		bb = f
		goto s
	}
R:
	g = base.F64_copysign(float64(1.5707963267948966), f)
	goto a
a5:
	g = base.F64_copysign(float64(1.5707963267948966), f)
	goto a
a6:
	if uint32(O+67108864) < uint32(aj) {
		ac = float64(0)
		goto a8
	}
	goto a7
bb:
	g = base.F64_add(base.F64_add(ac, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
ba:
	g = base.F64_sub(float64(3.141592653589793), base.F64_add(ac, float64(-1.2246467991473532e-16)))
	goto a
a9:
	g = base.F64_neg(ac)
	goto a
U:
	by = base.F64_add(bc, float64(-360))
	goto V
W:
	if uint32(aZ) < 1044816030 {
		y = float64(1)
		goto h
	}
	cU = Fn27894(m, h, float64(0))
	a = m.M
	y = cU
	goto h
Z:
	cY = Fn27896(m, ay, ax, 1)
	a = m.M
	y = cY
	goto h
Y:
	cX = Fn27894(m, ay, ax)
	a = m.M
	y = base.F64_neg(cX)
	goto h
X:
	cW = Fn27896(m, ay, ax, 1)
	a = m.M
	y = base.F64_neg(cW)
	goto h
aa:
	if uint32(a0) < 1045430272 {
		z = h
		goto i
	}
	cZ = Fn27896(m, h, float64(0), 0)
	a = m.M
	z = cZ
	goto i
ab:
	z = base.F64_sub(h, h)
	goto i
ae:
	c3 = Fn27894(m, aA, az)
	a = m.M
	z = base.F64_neg(c3)
	goto i
ad:
	c2 = Fn27896(m, aA, az, 1)
	a = m.M
	z = base.F64_neg(c2)
	goto i
ac:
	c1 = Fn27894(m, aA, az)
	a = m.M
	z = c1
	goto i
af:
	if uint32(a1) < 1044816030 {
		A = float64(1)
		goto j
	}
	c4 = Fn27894(m, i, float64(0))
	a = m.M
	A = c4
	goto j
ai:
	c8 = Fn27896(m, aC, aB, 1)
	a = m.M
	A = c8
	goto j
ah:
	c7 = Fn27894(m, aC, aB)
	a = m.M
	A = base.F64_neg(c7)
	goto j
ag:
	c6 = Fn27896(m, aC, aB, 1)
	a = m.M
	A = base.F64_neg(c6)
	goto j
aj:
	k = base.F64_add(j, B)
	goto b
ak:
	c9 = Fn27891(m, j)
	a = m.M
	k = c9
	goto b
t:
	k = be
	goto b
ao:
	dc = *(*float64)(unsafe.Add(a, uint32(ak<<3)+uint32(_consts[1])))
	be = dc
	goto t
an:
	if base.B2i32(S != 2146435072)&base.B2i32(uint32(S) <= uint32(al+67108864)) == 0 {
		goto be
	}
	if br != 0 {
		goto bf
	}
bg:
	db = Fn27891(m, base.F64_abs(base.F64_div(j, B)))
	a = m.M
	ad = db
bh:
	switch ak - 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
		be = ad
		goto t
	}
bl:
	k = float64(-3.141592653589793)
	goto b
bm:
	k = float64(3.141592653589793)
	goto b
al:
	switch ak - 2 {
	case 0:
		goto bm
	case 1:
		goto bl
	default:
		be = j
		goto t
	}
am:
	k = base.F64_copysign(float64(1.5707963267948966), j)
	goto b
be:
	k = base.F64_copysign(float64(1.5707963267948966), j)
	goto b
bf:
	if uint32(S+67108864) < uint32(al) {
		ad = float64(0)
		goto bh
	}
	goto bg
bk:
	k = base.F64_add(base.F64_add(ad, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto b
bj:
	k = base.F64_sub(float64(3.141592653589793), base.F64_add(ad, float64(-1.2246467991473532e-16)))
	goto b
bi:
	k = base.F64_neg(ad)
	goto b
ap:
	if uint32(a3) < 1045430272 {
		C = i
		goto k
	}
	dd = Fn27896(m, i, float64(0), 0)
	a = m.M
	C = dd
	goto k
aq:
	C = base.F64_sub(i, i)
	goto k
at:
	dh = Fn27894(m, aE, aD)
	a = m.M
	C = base.F64_neg(dh)
	goto k
as:
	dg = Fn27896(m, aE, aD, 1)
	a = m.M
	C = base.F64_neg(dg)
	goto k
ar:
	df = Fn27894(m, aE, aD)
	a = m.M
	C = df
	goto k
au:
	l = base.F64_add(s, ae)
	goto c
av:
	di = Fn27891(m, s)
	a = m.M
	l = di
	goto c
u:
	l = bg
	goto c
az:
	dl = *(*float64)(unsafe.Add(a, uint32(am<<3)+uint32(_consts[1])))
	bg = dl
	goto u
ay:
	if base.B2i32(U != 2146435072)&base.B2i32(uint32(U) <= uint32(an+67108864)) == 0 {
		goto bn
	}
	if bt != 0 {
		goto bo
	}
bp:
	dk = Fn27891(m, base.F64_abs(base.F64_div(s, ae)))
	a = m.M
	af = dk
bq:
	switch am - 1 {
	case 0:
		goto br
	case 1:
		goto bs
	case 2:
		goto bt
	default:
		bg = af
		goto u
	}
bu:
	l = float64(-3.141592653589793)
	goto c
bv:
	l = float64(3.141592653589793)
	goto c
aw:
	switch am - 2 {
	case 0:
		goto bv
	case 1:
		goto bu
	default:
		bg = s
		goto u
	}
ax:
	l = base.F64_copysign(float64(1.5707963267948966), s)
	goto c
bn:
	l = base.F64_copysign(float64(1.5707963267948966), s)
	goto c
bo:
	if uint32(U+67108864) < uint32(an) {
		af = float64(0)
		goto bq
	}
	goto bp
bt:
	l = base.F64_add(base.F64_add(af, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto c
bs:
	l = base.F64_sub(float64(3.141592653589793), base.F64_add(af, float64(-1.2246467991473532e-16)))
	goto c
br:
	l = base.F64_neg(af)
	goto c
aA:
	bF = base.F64_add(l3, base.F64_div(float64(-0.2666), bd))
	goto aB
aC:
	if uint32(a5) < 1044816030 {
		D = float64(1)
		goto l
	}
	dm = Fn27894(m, n, float64(0))
	a = m.M
	D = dm
	goto l
aF:
	dq = Fn27896(m, aG, aF, 1)
	a = m.M
	D = dq
	goto l
aE:
	dp = Fn27894(m, aG, aF)
	a = m.M
	D = base.F64_neg(dp)
	goto l
aD:
	do = Fn27896(m, aG, aF, 1)
	a = m.M
	D = base.F64_neg(do)
	goto l
aG:
	if uint32(a6) < 1044816030 {
		E = float64(1)
		goto m
	}
	dr = Fn27894(m, o, float64(0))
	a = m.M
	E = dr
	goto m
aJ:
	dv = Fn27896(m, aI, aH, 1)
	a = m.M
	E = dv
	goto m
aI:
	du = Fn27894(m, aI, aH)
	a = m.M
	E = base.F64_neg(du)
	goto m
aH:
	dt = Fn27896(m, aI, aH, 1)
	a = m.M
	E = base.F64_neg(dt)
	goto m
aK:
	if uint32(a7) < 1045430272 {
		F = n
		goto n
	}
	dw = Fn27896(m, n, float64(0), 0)
	a = m.M
	F = dw
	goto n
aL:
	F = base.F64_sub(n, n)
	goto n
aO:
	dA = Fn27894(m, aK, aJ)
	a = m.M
	F = base.F64_neg(dA)
	goto n
aN:
	dz = Fn27896(m, aK, aJ, 1)
	a = m.M
	F = base.F64_neg(dz)
	goto n
aM:
	dy = Fn27894(m, aK, aJ)
	a = m.M
	F = dy
	goto n
aP:
	if uint32(a8) < 1045430272 {
		G = o
		goto o
	}
	dB = Fn27896(m, o, float64(0), 0)
	a = m.M
	G = dB
	goto o
aQ:
	G = base.F64_sub(o, o)
	goto o
aT:
	dF = Fn27894(m, aM, aL)
	a = m.M
	G = base.F64_neg(dF)
	goto o
aS:
	dE = Fn27896(m, aM, aL, 1)
	a = m.M
	G = base.F64_neg(dE)
	goto o
aR:
	dD = Fn27894(m, aM, aL)
	a = m.M
	G = dD
	goto o
aU:
	if uint32(a9) < 1045430272 {
		H = I
		goto p
	}
	dG = Fn27896(m, I, float64(0), 0)
	a = m.M
	H = dG
	goto p
aV:
	H = base.F64_sub(I, I)
	goto p
aY:
	dK = Fn27894(m, aO, aN)
	a = m.M
	H = base.F64_neg(dK)
	goto p
aX:
	dJ = Fn27896(m, aO, aN, 1)
	a = m.M
	H = base.F64_neg(dJ)
	goto p
aW:
	dI = Fn27894(m, aO, aN)
	a = m.M
	H = dI
	goto p
aZ:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+176))
	bm = base.I64_trunc_sat_f64_s(base.F64_add(bG, base.F64_convert_i64_s(bX)))
	*(*int64)(unsafe.Add(a, uint32(l8))) = bm
	*(*int64)(unsafe.Add(a, uint32(l7))) = bm
	ba = -1
	goto v
a0:
	bY = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	bn = 43200
	*(*int64)(unsafe.Add(a, uint32(l7))) = bY - bn
	bZ = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	*(*int64)(unsafe.Add(a, uint32(l8))) = bZ + bn
	ba = 1
	goto v
a1:
	if base.I32_wrap_i64(ah)|(ao-1072693248) != 0 {
		ag = base.F64_div(float64(0), base.F64_sub(p, p))
		goto q
	}
	if 0 <= ah {
		goto bw
	}
	bH = float64(3.141592653589793)
bx:
	ag = bH
	goto q
bw:
	bH = float64(0)
	goto bx
a2:
	if uint32(ao) < 1012924417 {
		bN = float64(1.5707963267948966)
		goto a4
	}
	r = base.F64_mul(p, p)
	ag = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(p, base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), p), float64(1.5707963267948966))
	goto q
a3:
	bI = float64(1)
	q = base.F64_mul(base.F64_add(p, bI), float64(0.5))
	bJ = base.F64_sqrt(q)
	bK = base.F64_sub(float64(1.5707963267948966), base.F64_add(bJ, base.F64_add(base.F64_mul(bJ, base.F64_div(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), bI))), float64(-6.123233995736766e-17))))
	ag = base.F64_add(bK, bK)
	goto q
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, x, f, H, ak, al, y, I, J, z, aF, K, d, k, l, p int32
	var A, L, am, an, r, N, ao, O, B, aG, P, s, Q, R, ap, aH int32
	var aq, t, C, ar, S, T, U, q, V, g, as, at, aI, u, W, au int32
	var X, Y, D, Z, av, E, aa, aJ, ab, aw, v, ac, ad, h, ax, ay int32
	var aK, az, w, ae, aA, af, ag, n, o, F, e, i, j, G, aB, aC int32
	var ah, aD, aE, ai, aj, c int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(x) {
		goto o
	}
	f = x
p:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if base.B2i32(H != 32)&base.B2i32(H != 9) != 0 {
		goto q
	}
	ak = 1
	al = f + ak
	if al != l1 {
		f = al
		goto p
	}
	d = l1
	k = l1
	l = ak
	p = b
c:
	if uint32(l1) <= uint32(k) {
		c = b
		goto a
	}
	A = k
r:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	switch L - 32 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		c = b
		goto a
	case 12:
		goto s
	default:
	}
	if L == 9 {
		goto h
	}
	if L != 125 {
		c = b
		goto a
	}
	if l == 0 {
		goto i
	}
	c = b
a:
	return c
o:
	d = x
	k = x
	l = 1
	p = b
	goto c
q:
	y = 1
	if 9 < uint32((H-48)&255) {
		goto t
	}
	I = 0
	J = f + 1
	if uint32(l1) <= uint32(J) {
		d = f
		k = J
		l = I
		p = y
		goto c
	}
	z = J
u:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 10 <= uint32((aF-48)&255) {
		d = f
		k = z
		l = I
		p = y
		goto c
	}
	K = z + 1
	if uint32(K) < uint32(l1) {
		z = K
		goto u
	}
	d = f
	k = K
	l = I
	p = y
	goto c
t:
	d = f
	k = f
	l = 1
	p = y
	goto c
i:
	if p == 0 {
		goto j
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((aH-48)&255) {
		goto j
	}
	aq = 0
	if uint32(l1) <= uint32(d) {
		E = d
		aa = aq
		goto e
	}
	t = d
	C = aq
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if 9 < uint32((ar-48)&255) {
		goto w
	}
	S = C*10 + ar - 48
	if uint32(S) < 65536 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	F = t + 1
f:
	ai = F
	aj = b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ai
	c = aj
	goto a
s:
	an = A + 1
	if uint32(l1) <= uint32(an) {
		c = b
		goto a
	}
	r = an
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if base.B2i32(N != 32)&base.B2i32(N != 9) == 0 {
		goto z
	}
	if uint32((N-48)&255) <= 9 {
		goto A
	}
	if l != 0 {
		c = b
		goto a
	}
	s = r
g:
	if uint32(l1) <= uint32(s) {
		c = b
		goto a
	}
	Q = s
B:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R == 9 {
		goto l
	}
	if R == 32 {
		goto l
	}
	if R != 125 {
		c = b
		goto a
	}
	goto i
h:
	am = A + 1
	if am != l1 {
		A = am
		goto r
	}
	c = b
	goto a
z:
	ao = r + 1
	if uint32(ao) < uint32(l1) {
		r = ao
		goto y
	}
	c = b
	goto a
A:
	O = r + 1
	if uint32(l1) <= uint32(O) {
		s = O
		goto g
	}
	B = O
C:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 10 <= uint32((aG-48)&255) {
		s = B
		goto g
	}
	P = B + 1
	if uint32(P) < uint32(l1) {
		B = P
		goto C
	}
	s = P
	goto g
D:
	c = b
	goto a
l:
	ap = Q + 1
	if ap != l1 {
		Q = ap
		goto B
	}
	goto D
b:
	if uint32(l1) <= uint32(e) {
		ah = e
		goto m
	}
	G = e
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(aB != 32)&base.B2i32(aB != 9) != 0 {
		ah = G
		goto m
	}
	aC = G + 1
	if aC != l1 {
		G = aC
		goto E
	}
	ah = l1
m:
	aD = 1
	if l2 != 0 {
		goto F
	}
G:
	aE = ah + 1
	if l3 == 0 {
		ai = aE
		aj = aD
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	ai = aE
	aj = aD
	goto k
n:
	if aw&255 == 125 {
		goto H
	}
	ac = 65536
	ad = ab + 1
	if uint32(l1) <= uint32(ad) {
		n = ad
		o = ac
		goto d
	}
	h = ad
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(ax != 32)&base.B2i32(ax != 9) != 0 {
		goto J
	}
	ay = h + 1
	if ay != l1 {
		h = ay
		goto I
	}
	n = l1
	o = ac
d:
	if v <= o {
		e = n
		i = v
		j = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 104
	F = n
	goto f
e:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ab = E
	aw = aJ
	v = aa
	goto n
w:
	D = t
K:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(Z != 32)&base.B2i32(Z != 9) != 0 {
		ab = D
		aw = Z
		v = C
		goto n
	}
	av = D + 1
	if uint32(av) < uint32(l1) {
		D = av
		goto K
	}
	E = l1
	aa = C
	goto e
j:
	U = 65536
	q = 0
	V = d + 1
	if uint32(l1) <= uint32(V) {
		e = V
		i = q
		j = U
		goto b
	}
	g = V
L:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(as != 32)&base.B2i32(as != 9) != 0 {
		goto M
	}
	at = g + 1
	if at != l1 {
		g = at
		goto L
	}
	e = l1
	i = q
	j = U
	goto b
x:
	T = t + 1
	if uint32(l1) <= uint32(T) {
		E = T
		aa = S
		goto e
	}
	t = T
	C = S
	goto v
M:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 9 < uint32((aI-48)&255) {
		e = g
		i = q
		j = U
		goto b
	}
	if uint32(l1) <= uint32(g) {
		goto N
	}
	u = g
	W = 0
O:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if 9 < uint32((au-48)&255) {
		e = u
		i = q
		j = W
		goto b
	}
	X = W*10 + au - 48
	if uint32(X) < 65536 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 105
	F = u + 1
	goto f
N:
	e = g
	i = q
	j = 0
	goto b
P:
	Y = u + 1
	if uint32(l1) <= uint32(Y) {
		e = Y
		i = q
		j = X
		goto b
	}
	u = Y
	W = X
	goto O
H:
	e = ab
	i = v
	j = v
	goto b
J:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32((aK-48)&255) {
		n = h
		o = ac
		goto d
	}
	az = 0
	if uint32(l1) <= uint32(h) {
		n = h
		o = az
		goto d
	}
	w = h
	ae = az
Q:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 9 < uint32((aA-48)&255) {
		n = w
		o = ae
		goto d
	}
	af = ae*10 + aA - 48
	if !(uint32(af) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 105
		F = w + 1
		goto f
	}
	ag = w + 1
	if uint32(l1) <= uint32(ag) {
		n = ag
		o = af
		goto d
	}
	w = ag
	ae = af
	goto Q
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	goto G
}
func Fn668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, ai, b, p, aj, q, ak, r, u, P, al, Q, R, am, an, S int32
	var l, j, v, ao, ap, T, aq, ar, w, x, as, at, U, au, av, y int32
	var z, A, B, C, D, E, aw, k, ax, ay, F, az, V, aA, W, e int32
	var d, c, X, G, Y, aB, aC, s, Z, aD, aE, n, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aa, aR, aS, ab, aT, ac, aU, aV int32
	var H, I, aW, J, K, L, ad, t, N, O, o, aX, aY, aZ, a0, a1 int32
	var a2, ae, f, g, a3, a4, af, a5, ag, a6, ah, a7 int32
	var h, a8 int64
	i = 0
	ai = m.G0
	b = ai - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-6) <= 4294967291 {
		goto l
	}
	q = 9
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak != 7 {
		goto m
	}
	r = l0 - -64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P != 6 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	S = an
o:
	l = S
	j = 0
p:
	if p == 2 {
		k = i
		goto c
	}
	v = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto q
	}
	T = 3
	aq = Fn9553(m, v, b+92, T)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		y = v
		z = T
		A = q
		goto f
	}
r:
	if uint32(p) < 4 {
		k = i
		goto c
	}
	w = l0 + 96
	if p != 5 {
		k = w
		goto c
	}
	x = l0 + 112
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if as == 4 {
		goto s
	}
	U = 5
	au = Fn9553(m, x, b+88, U)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		k = w
		goto c
	}
	y = x
	z = U
	A = q
f:
	B = y
	C = z
	D = A
	E = 0
g:
	Fn9530(m, D, C, 0, E, B)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
t:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if j != 0 {
		goto u
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ay&64 != 0 {
		goto h
	}
	F = l
v:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
h:
	V = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if V == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	W = 0
	e = aA
	d = j
	c = l
	X = W
	G = W
	Y = V
x:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aB&4 != 0 {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = aC
	Z = e + 24
z:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aD != 0 {
		goto A
	}
	J = d
	K = c
	L = G
B:
	ad = Y - 1
	if ad != 0 {
		e = Z
		d = J
		c = K
		X = s
		G = L
		Y = ad
		goto x
	}
	t = J
	N = K
	O = L
C:
	if k == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if aX != 0 {
		goto D
	}
	Fn11806(m, o+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
i:
	if t != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if a2&64 != 0 {
		goto F
	}
	ae = 262
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto b
l:
	Fn9529(m, 2, 5)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		y = i
		z = i
		A = 1
		goto f
	}
a:
	return
m:
	B = l0 + 48
	C = 1
	D = q
	E = 6
	goto g
n:
	if P == 7 {
		goto H
	}
	Q = 2
	R = Fn9547(m, r, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if R != 0 {
		S = R
		goto o
	}
	B = r
	C = Q
	D = q
	E = 26
	goto g
H:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	l = i
	j = al
	goto p
q:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap
	goto r
s:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	k = w
	goto c
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ax&64 == 0 {
		F = j
		goto v
	}
	goto h
d:
	if f != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ag&64 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto b
	}
	if ag&128 != 0 {
		goto J
	}
	Fn9443(m, g)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = d
	g = c
	goto d
w:
	t = j
	N = l
	O = 0
	goto C
y:
	s = X
	Z = e + 16
	goto z
A:
	if s == 0 {
		goto L
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48
	a8 = *(*int64)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	aG = Fn9632(m, e, n, n, n, b - -64, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto M
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aL = Fn666(m, b, s, 0, b+16, b - -64, c, d, aJ, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn9628(m, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aO - 2 {
	case 0, 1, 2, 3:
		goto t
	case 4:
		goto N
	case 5:
		goto O
	default:
		goto K
	}
L:
	Fn9537(m, 1, 8496562, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = d
	g = c
	goto d
M:
	Fn9537(m, 1, 8534283, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	f = d
	g = c
	goto d
j:
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	if aW != 0 {
		f = H
		g = I
		goto d
	}
	J = H
	K = I
	L = aL + G
	goto B
N:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = aT - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto e
	}
	if ab&128 != 0 {
		goto P
	}
	Fn9443(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
e:
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	H = d
	I = aV
	goto j
O:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aP&64 != 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto k
	}
	Fn11322(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	H = aS
	I = c
	goto j
P:
	Fn28045(m, c)
	a = m.M
	goto e
D:
	Fn9640(m, o, O)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a0&64 == 0 {
		goto b
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(a1)
	goto b
F:
	ae = 6
	goto G
I:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a3&64 != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = a4 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto b
	}
	Fn11322(m, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
J:
	Fn28045(m, g)
	a = m.M
	goto b
}
func Fn1210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, X, b, Y, Z, aa, ab, z, A, B, C, D, ac, ad, ae, p int32
	var af, ag, ah, ai, j, f, E, aj, q, ak, r, al, F, am, G, an int32
	var H, ao, k, l, s, ap, aq, I, ar, as, at, t, d, au, J, av int32
	var aw, ax, K, c, ay, u, az, aA, aB, aC, aD, L, N, n, O, P int32
	var Q, R, v, o, g, aE, aF, aG, aH, aI, aJ, w, x, aK, aL, h int32
	var S, aM, T, U, V, y, W, i, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0 int32
	_, _ = aP, aR
	e = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b - -64
	aa = Fn9565(m, Y, 9291224, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto c
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == z {
		j = z
		f = e
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = B - 16
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(D)))
	af = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if af == 10 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if ah == 0 {
		j = C
		f = p
		goto e
	}
	Fn1206(m, 4, 1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = b + 80
	return
a:
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		t = e
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = Fn1555(m, aj, b+52, b+56, 1, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q != 0 {
		k = r
		l = q
		s = e
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if al == 0 {
		k = r
		l = q
		s = e
		goto g
	}
	F = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	G = Fn12471(m, F, am, r)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if G != 0 {
		goto l
	}
	H = 14
m:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = ao
	l = H
	s = G
g:
	if k != 0 {
		goto n
	}
o:
	if l == 0 {
		t = s
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I != 0 {
		goto p
	}
q:
	Fn1206(m, l, 1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
j:
	ac = *(*int32)(unsafe.Add(a, uint32(B)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	Fn11878(m, 0, 9036108, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
k:
	Fn9538(m, 3, 8491691, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
f:
	d = Fn12483(m, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if d == 0 {
		goto r
	}
	if f != 0 {
		goto s
	}
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K != 0 {
		goto u
	}
v:
	Fn1511(m, d, l1, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aZ
	Fn399(m, j, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto c
l:
	H = F
	goto m
n:
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[ap].(func(*base.Module, int32))(m, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto o
p:
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[ar].(func(*base.Module, int32))(m, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J != 0 {
		goto w
	}
x:
	Fn1206(m, 11, 1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
w:
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[av].(func(*base.Module, int32))(m, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
s:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto t
u:
	c = Fn12496(m, d, t, K, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if c == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	if d == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == 18 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == 0 {
		goto z
	}
	n = N
A:
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	P = 1
	Q = base.B2i32(O != P)
	if O == P {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if R != 0 {
		n = R
		goto A
	}
	v = Q
	o = e
h:
	if c != o {
		goto C
	}
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[aU].(func(*base.Module, int32))(m, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto v
y:
	if f != 0 {
		goto D
	}
E:
	Fn12484(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[aB].(func(*base.Module, int32))(m, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn1206(m, 11, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
D:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto E
z:
	v = 1
	o = e
	goto h
B:
	v = Q
	o = n
	goto h
C:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g != 0 {
		goto F
	}
G:
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x != 0 {
		goto H
	}
I:
	if w != 0 {
		goto J
	}
K:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aK = Fn12505(m, c, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	if v != 0 {
		goto L
	}
	aR = Fn12517(m, o, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
F:
	if L == 2 {
		goto M
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == aG {
		goto N
	}
O:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aI != c {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aJ
d:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto G
M:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+44))
	if aE != c {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = aF
	goto d
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aH
	goto O
H:
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = w
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = x
	goto K
L:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S == 18 {
		goto b
	}
	if c == h {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM == 18 {
		goto b
	}
	if S == 2 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if T == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if U != 0 {
		goto Q
	}
	V = h
R:
	i = V
S:
	if c == i {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aP = Fn12510(m, aN, c, aO, i, 0, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	goto b
i:
	y = h
T:
	W = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if W != 0 {
		y = W
		goto T
	}
	i = y
	goto S
Q:
	V = U
	goto R
}
func Fn1435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, aS, f, aT, J, aU, n, aV, o, aW, aX, p, aY, K, aZ, v int32
	var w, L, N, O, q, P, r, Q, a0, x, R, a1, a2, a3, y, S int32
	var a4, a5, a6, g, h, a7, a8, i, b, a9, z, T, s, ba, bb, bc int32
	var bd, U, c, A, B, V, t, W, X, Y, Z, aa, d, C, ab, ac int32
	var ad, ae, u, af, ag, ah, ai, D, e, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, E, av, aw, be, bf, bg, bh, bi, bj, bk, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, F, aI, aJ, bl, bm, bn int32
	var bo, bp, bq, br, aK, aL, j, k, G, H, aM, aN, aO, I, aP, aQ int32
	var aR, bs, bt int32
	l = 0
	aS = m.G0
	f = aS - 32
	m.G0 = f
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aT != 1 {
		goto k
	}
	o = l0 + 48
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aW == 8 {
		goto l
	}
	if l2 != 0 {
		goto h
	}
	Fn9530(m, 9, 1, 0, 18, o)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
a:
	m.G0 = f + 32
	return
k:
	J = 1
	Fn9529(m, J, J)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	n = 0
	Fn9530(m, 1, n, n, n, n)
	a = m.M
	aV = m.ExcPending
	if aV == 0 {
		goto a
	}
b:
	return
h:
	bs = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn9530(m, 3, 1, bs+16, 0, o)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if R == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(y-16)))
	if S == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	h = *(*int32)(unsafe.Add(a, uint32(S)))
	if g == h {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a7 != 2 {
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = h
	b = a8
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a9 != 2 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if i == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	if z != b {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if T == 0 {
		goto c
	}
	s = T
s:
	ba = Fn1436(m, s, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ba != 0 {
		goto t
	}
	bc = Fn1436(m, s, g)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 36
	goto a
l:
	if l2 == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if p == l2 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aY&1 != 0 {
		goto v
	}
	O = p
w:
	q = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(q == l2)
	if q == l2 {
		r = P
		goto f
	}
	if q != 0 {
		O = q
		goto w
	}
	r = P
f:
	Q = r
x:
	if Q != 0 {
		goto e
	}
	goto h
v:
	K = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if K == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+288))
	v = aZ
	w = K - 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = base.B2i32(L == l2)
	if L == l2 {
		r = N
		goto f
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto z
	}
	r = N
	goto f
y:
	Q = 0
	goto x
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	Fn11878(m, 0, 9036108, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	goto a
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a5
	Fn11878(m, 0, 9036108, f+16)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
p:
	i = l
	b = h
	goto q
i:
	if b == 0 {
		goto g
	}
	if c == 0 {
		goto g
	}
	B = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == B {
		goto A
	}
	t = V
	W = l
	X = 0
B:
	Y = W + 1
	Z = base.B2i32(t == c) | X
	aa = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aa != 0 {
		t = aa
		W = Y
		X = Z
		goto B
	}
	d = Y
	C = Z
	ab = t
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ac == 0 {
		goto D
	}
	ad = B
	ae = 0
	u = ac
E:
	af = ae + 1
	ag = base.B2i32(u == b) | ad
	ah = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ah != 0 {
		ad = ag
		ae = af
		u = ah
		goto E
	}
	ai = u
	D = ag
	e = af
F:
	if ai != ab {
		goto g
	}
	aj = 0
	if base.B2i32(i == aj)&D == aj {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 10
	goto a
r:
	c = g
	A = l
	goto i
c:
	c = z
	A = g
	goto i
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 34
	goto a
u:
	U = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if U == 0 {
		goto c
	}
	s = U
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	if c == b {
		goto I
	}
	aQ = base.B2i32(uint32(b) < uint32(c))
J:
	if aQ != 0 {
		goto K
	}
	aR = 37
L:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aR
	goto a
A:
	d = l
	C = 0
	ab = b
	goto C
D:
	ai = c
	D = B
	e = 0
	goto F
j:
	ak = 0
	if base.B2i32(c == b)&base.B2i32(i != ak)|C&base.B2i32(A == ak) != 0 {
		goto M
	}
	if D&1 != 0 {
		goto N
	}
	if C&1 != 0 {
		goto O
	}
	if uint32(e) < uint32(d) {
		goto P
	}
	if uint32(e) <= uint32(d) {
		j = c
		k = b
		goto d
	}
	az = (e - d) & 7
	if az == 0 {
		goto Q
	}
	aA = e
	aB = az
	aC = c
R:
	aD = 1
	aE = aA - aD
	aF = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	aG = aB - aD
	if aG != 0 {
		aA = aE
		aB = aG
		aC = aF
		goto R
	}
	aH = aE
	F = aF
S:
	if 4294967288 < uint32(d-e) {
		j = F
		k = b
		goto d
	}
	aI = aH
	aJ = F
T:
	bl = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(br)+20))
	aL = aI - 8
	if uint32(d) < uint32(aL) {
		aI = aL
		aJ = aK
		goto T
	}
	j = aK
	k = b
d:
	G = j
	H = k
U:
	aM = *(*int32)(unsafe.Add(a, uint32(H)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if aM != aN {
		G = aN
		H = aM
		goto U
	}
	aO = H
V:
	I = *(*int32)(unsafe.Add(a, uint32(aO)+24))
	if G == I {
		goto W
	}
	if I != 0 {
		aO = I
		goto V
	}
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	goto a
G:
	if c != b {
		goto j
	}
	if A == 0 {
		goto j
	}
	goto H
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 20
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
O:
	al = 4
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	goto a
P:
	am = (d - e) & 7
	if am == 0 {
		goto X
	}
	an = d
	ao = am
	ap = b
Y:
	aq = 1
	ar = an - aq
	as = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	at = ao - aq
	if at != 0 {
		an = ar
		ao = at
		ap = as
		goto Y
	}
	au = ar
	E = as
Z:
	if 4294967288 < uint32(e-d) {
		j = c
		k = E
		goto d
	}
	av = au
	aw = E
aa:
	be = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	ay = av - 8
	if uint32(e) < uint32(ay) {
		av = ay
		aw = ax
		goto aa
	}
	j = c
	k = ax
	goto d
X:
	au = d
	E = b
	goto Z
Q:
	aH = e
	F = c
	goto S
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	goto a
I:
	aQ = base.B2i32(uint32(y) < uint32(x))
	goto J
K:
	aR = 35
	goto L
}
func Fn1659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ab, b, ac, ad, ae, C, h, af, e, ag, ah, v, ai, aj, ak, f int32
	var al, am, w, an, ao, D, ap, aq, E, ar, F, as, at, G, H, au int32
	var I, d, x, y, J, t, K, n, L, o, av, z, p, i, aw, ax int32
	var ay, az, N, O, q, aA, aB, aC, P, aD, Q, R, S, u, aE, aF int32
	var aG, aH, T, U, r, aI, aJ, aK, aL, V, aM, j, aN, aO, aP, W int32
	var aQ, aR, A, B, aS, c, g, aT, aU, aV, s, aW, aX, k, aY, X int32
	var Y, Z, aa, aZ, a0, a1, l int32
	_, _, _, _, _, _ = ap, av, ax, aB, aF, aJ
	ab = m.G0
	b = ab - 32
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	ad = Fn9565(m, ac, 8632053, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = Fn28008(m, C, 39, h)
	a = m.M
	if af == 0 {
		goto e
	}
	ak = Fn28008(m, C, 34, h)
	a = m.M
	if ak == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	D = 7
	ap = Fn11745(m, b+16, D, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = E + ar
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(F)+19)) = as
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = at
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	I = H + au
	d = H
	x = D
	y = G
g:
	if uint32(I) <= uint32(d) {
		goto h
	}
	J = 39
	t = I - d
	K = Fn28008(m, d, J, t)
	a = m.M
	if K != 0 {
		goto i
	}
	n = t
j:
	L = Fn28008(m, d, 34, t)
	a = m.M
	if L != 0 {
		goto k
	}
	o = t
l:
	av = base.B2i32(uint32(o) < uint32(n))
	if uint32(o) < uint32(n) {
		goto m
	}
	z = 34
n:
	if uint32(o) < uint32(n) {
		goto o
	}
	p = o
p:
	i = x + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aw) <= uint32(i) {
		goto q
	}
	N = y
r:
	*(*uint8)(unsafe.Add(a, uint32(i+N+15))) = uint8(z)
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = i
	q = i + p
	aA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aA) <= uint32(q) {
		goto s
	}
	Q = i
	R = O
t:
	if p != 0 {
		goto u
	}
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	u = q + 1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aE) <= uint32(u) {
		goto w
	}
	T = S
x:
	*(*uint8)(unsafe.Add(a, uint32(u+T+15))) = uint8(z)
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = u
	r = q + 2
	aI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aI) <= uint32(r) {
		goto y
	}
	V = U
z:
	aM = 44
	*(*uint8)(unsafe.Add(a, uint32(r+V+15))) = uint8(aM)
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	if aN == 0 {
		d = d + p
		x = r
		y = j
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aO&64 != 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	W = aP - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto b
	}
	Fn9443(m, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	e = Fn9504(m, 1, h, 24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	ah = 39
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h + 2
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if v != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aj = 39
	*(*uint16)(unsafe.Add(a, uint32(v+e+17))) = uint16(aj)
	goto b
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, e+17, ai, v)
	goto B
f:
	f = Fn9504(m, 1, h, 24)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	am = 34
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h + 2
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if w != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ao = 34
	*(*uint16)(unsafe.Add(a, uint32(w+f+17))) = uint16(ao)
	goto b
C:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	base.MemoryCopy(m, f+17, an, w)
	goto D
h:
	aR = 41
	*(*uint8)(unsafe.Add(a, uint32(x+y+15))) = uint8(aR)
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A != 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[8]))
	l = a1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
i:
	n = K - d
	goto j
k:
	o = L - d
	goto l
m:
	z = J
	goto n
o:
	p = n
	goto p
q:
	ax = Fn11745(m, b+16, i, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = az
	goto r
s:
	aB = Fn11745(m, b+16, q, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = aD
	R = P
	goto t
u:
	base.MemoryCopy(m, Q+R+16, d, p)
	goto v
w:
	aF = Fn11745(m, b+16, u, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = aH
	goto x
y:
	aJ = Fn11745(m, b+16, r, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	V = aL
	goto z
E:
	B = 0
	aS = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*uint8)(unsafe.Add(a, uint32(A+aS)+16)) = uint8(B)
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == B {
		l = B
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(aT) <= uint32(g) {
		goto F
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aU&64 != 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != 1 {
		goto d
	}
	s = Fn9495(m, c, 1, g, 24)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aX & -513
	l = s
	goto c
F:
	l = c
	goto c
d:
	k = Fn9490(m, g&-8+24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(g) < uint32(X) {
		goto G
	}
	Y = X
H:
	Z = Y + 1
	if Z != 0 {
		goto I
	}
J:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		l = k
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 - 1
	l = k
	goto c
G:
	Y = g
	goto H
I:
	aa = 16
	base.MemoryCopy(m, k+aa, c+aa, Z)
	goto J
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, b, Z, x, d, aa, e, f, y, k, z, ab, ac, l, n, A int32
	var o, B, p, q, g, r, s, C, D, t, E, ad, ae, F, G, H int32
	var af, ag, h, u, I, J, v, K, L, N, ah, ai, O, w, P, aj int32
	var ak, c, Q, al, am, an, i, ao, ap, R, S, T, aq, ar, as, at int32
	var U, V, au, av, aw, ax, ay, az, aA, W, X, j int32
	_, _, _, _, _ = ab, ad, af, ah, aj
	Y = m.G0
	b = Y - 1088
	m.G0 = b
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if Z&1 != 0 {
		j = 0
		goto c
	}
	x = 48
	d = b + x
	aa = m.G0
	e = aa - x
	m.G0 = e
	f = l1
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 37 {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if k == 37 {
		goto i
	}
	if k == 0 {
		goto j
	}
	l = k
	n = f + 1
k:
	A = l & 255
	if 63 < uint32(A) {
		goto e
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(l))%64)&396412596518913 == 0 {
		goto e
	}
	o = n + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B != 0 {
		l = B
		n = o
		goto k
	}
	p = o
l:
	q = 0
	g = p
	r = p + 1
m:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	C = (s - 48) & 255
	if 9 < uint32(C) {
		goto n
	}
	D = 1
	t = q*10 + C
	if t <= 1024 {
		q = t
		g = g + D
		r = r + D
		goto m
	}
	G = t
o:
	H = -1
	if d == 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = 8738386
	af = Fn9116(m, d, 1024, 8962613, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = H
b:
	m.G0 = e + 48
	if c != 0 {
		goto p
	}
	i = Fn11851(m, b+1084, l1, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if 1025 <= uint32(i) {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(R+i) < 1048577 {
		goto r
	}
	S = R
s:
	T = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	if T != 0 {
		goto t
	}
u:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9443(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn1749(m, l0, 0, 8427661, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = -1
c:
	m.G0 = b + 1088
	return j
f:
	f = Q + 1
	goto d
v:
	c = 0
	goto b
h:
	if y == 0 {
		goto v
	}
	Q = f
	goto f
i:
	f = f + 2
	goto d
j:
	z = -1
	if d == 0 {
		c = z
		goto b
	}
	ab = Fn9116(m, d, 1024, 8495211, 0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		c = z
		goto b
	}
a:
	return 0
w:
	if s != 46 {
		O = g
		w = s
		goto g
	}
	h = r
	u = 0
x:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	J = (I - 48) & 255
	if uint32(J) <= 9 {
		goto y
	}
	K = 1024
	if u < K {
		O = h
		w = I
		goto g
	}
	L = K
z:
	N = -1
	if d == 0 {
		c = N
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8673309
	ah = Fn9116(m, d, 1024, 8962613, e+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = N
	goto b
n:
	F = 1024
	if q < F {
		goto w
	}
	G = F
	goto o
A:
	E = -1
	if d == 0 {
		c = E
		goto b
	}
	ad = Fn9116(m, d, 1024, 8494695, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = E
	goto b
B:
	if A == 42 {
		goto A
	}
	p = n
	goto l
e:
	goto B
g:
	if uint32((w|32-97)&255) < 26 {
		Q = O
		goto f
	}
	P = -1
	if d == 0 {
		c = P
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_extend8_s(w)
	aj = Fn9116(m, d, 1024, 8990751, e+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	c = P
	goto b
y:
	v = u*10 + J
	if v <= 1024 {
		h = h + 1
		u = v
		goto x
	}
	L = v
	goto z
p:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9443(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 48
	Fn1749(m, l0, 0, 9234835, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = -1
	goto c
r:
	U = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V != 0 {
		goto C
	}
	W = U
	X = i
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = W
	j = 0
	goto c
q:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	S = ap
	goto s
t:
	Fn9443(m, T)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto u
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	au = Fn11852(m, b+1080, 0, 8559703, b+16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	Fn9443(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9443(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	W = aA
	X = au
	goto D
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, j, k, l, n, o, d, e, f, g, p, q, r int32
	var s, t, u int32
	_, _, _ = k, n, s
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if i&1 == 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 0 {
		goto b
	}
	k = Fn1750(m, l0, 9300121, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = Fn1748(m, l0, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < l1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u | 1
	goto d
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	if d == 0 {
		goto g
	}
	f = d
h:
	if uint32(l1) <= 76 {
		goto i
	}
	g = 0
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[10]))))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = Fn27883(m, p+24459168, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = Fn1750(m, l0, 9234928, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	e = 25711880
	*(*int32)(unsafe.Add(a, _consts[9])) = e
	f = e
	goto h
i:
	g = l1
	goto j
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = Fn1748(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return d
}
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, aL, b, aM, aN, aO, aP, h, K, L, aQ, u, N, O, v, w int32
	var P, Q, aR, R, S, T, U, V, W, X, d, e, Y, Z, aS, aa int32
	var ab, aT, ac, ad, aU, ae, af, aV, ag, ah, x, aW, i, l, B, aX int32
	var ai, aY, aj, aZ, ak, y, al, a0, am, an, a1, a2, j, k, C, D int32
	var ao, ap, aq, a3, ar, as, n, o, p, a4, at, a5, au, a6, a7, a8 int32
	var a9, ba, bb, z, bc, bd, be, av, bf, aw, bg, bh, bi, ax, q, bj int32
	var bk, r, c, bl, bm, bn, ay, s, bo, bp, az, aA, bq, br, E, bs int32
	var bt, bu, bv, aB, bw, aC, bx, by, bz, bA, bB, bC, aD, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, aE, bL, bM, bN, bO, bP, bQ, bR, bS, bT, g int32
	var bU, bV, bW, aF, bX, t, bY, bZ, b0, aG, aH, F, G, H, I, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, aI, b9 int64
	var A, aJ, aK, J float64
	_, _, _ = a9, bo, bu
	f = 0
	aL = m.G0
	b = aL - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	Fn2376(m, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if l2 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aN) < 3 {
		goto j
	}
	Fn11872(m, 8192, 8948383, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	if aP != 0 {
		goto b
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= 6 {
		goto p
	}
q:
	Fn11881(m, 8503337, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
b:
	m.G0 = b + 176
	return
a:
	return
r:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i <= 0 {
		goto k
	}
	l = i
	B = i<<4 + b + 72
s:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aX == 1 {
		goto t
	}
	if l == 4 {
		goto u
	}
	if 2 < uint32(l) {
		goto v
	}
k:
	if 7 <= uint32(i) {
		goto w
	}
	if i == 0 {
		goto x
	}
	y = l0 + 48
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if al != 8 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	j = f
	k = a2
f:
	C = 0
	if i == 1 {
		n = C
		o = j
		p = k
		goto d
	}
	D = l0 - -64
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao != 6 {
		goto z
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar == 0 {
		n = C
		o = j
		p = k
		goto d
	}
	as = ar
A:
	n = as + 16
	o = j
	p = k
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = a4 - 8
	a5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if a5 != 0 {
		goto l
	}
	au = Fn2564(m, p, o, 0, 1)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if au != 0 {
		goto B
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a7 == 0 {
		goto C
	}
D:
	if l2 != 0 {
		goto b
	}
	Fn11805(m, l1)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
p:
	K = b + 80
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = *(*int32)(unsafe.Add(a, uint32(L)+28))
	if uint32(aQ) < uint32(h) {
		x = -1
		goto g
	}
	u = 0
	if h == u {
		x = u
		goto g
	}
	N = L + 48
	O = h & 3
	if O == 0 {
		goto E
	}
	v = K
	w = N
	P = O
F:
	b2 = *(*int64)(unsafe.Add(a, uint32(w)))
	Q = 8
	aR = *(*int32)(unsafe.Add(a, uint32(w+Q)))
	*(*int32)(unsafe.Add(a, uint32(v+Q))) = aR
	*(*int64)(unsafe.Add(a, uint32(v))) = b2
	R = 16
	S = w + R
	T = v + R
	U = P - 1
	if U != 0 {
		v = T
		w = S
		P = U
		goto F
	}
	V = T
	W = S
	X = h & -4
G:
	if uint32(h) < 4 {
		x = u
		goto g
	}
	d = V
	e = W
	Y = X
H:
	b3 = *(*int64)(unsafe.Add(a, uint32(e)))
	Z = 8
	aS = *(*int32)(unsafe.Add(a, uint32(e+Z)))
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = aS
	*(*int64)(unsafe.Add(a, uint32(d))) = b3
	aa = 16
	b4 = *(*int64)(unsafe.Add(a, uint32(e+aa)))
	ab = 24
	aT = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	*(*int32)(unsafe.Add(a, uint32(d+ab))) = aT
	*(*int64)(unsafe.Add(a, uint32(d+aa))) = b4
	ac = 32
	b5 = *(*int64)(unsafe.Add(a, uint32(e+ac)))
	ad = 40
	aU = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	*(*int32)(unsafe.Add(a, uint32(d+ad))) = aU
	*(*int64)(unsafe.Add(a, uint32(d+ac))) = b5
	ae = 48
	b6 = *(*int64)(unsafe.Add(a, uint32(e+ae)))
	af = 56
	aV = *(*int32)(unsafe.Add(a, uint32(e+af)))
	*(*int32)(unsafe.Add(a, uint32(d+af))) = aV
	*(*int64)(unsafe.Add(a, uint32(d+ae))) = b6
	ag = -64
	ah = Y - 4
	if ah != 0 {
		d = d - ag
		e = e - ag
		Y = ah
		goto H
	}
	x = u
g:
	if x != -1 {
		goto r
	}
	goto q
E:
	V = K
	W = N
	X = h
	goto G
h:
	Fn9530(m, I, H, 0, F, G)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG
	goto b
i:
	if t == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	m.T0[bZ].(func(*base.Module, int32))(m, t)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto b
n:
	Fn11805(m, l1)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	t = aF
	goto i
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bV = Fn2654(m, g, bU)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if bV != 0 {
		aG = g
		aH = av
		goto m
	}
	if l2 != 0 {
		t = g
		goto i
	}
	aF = g
	goto n
I:
	aE = Fn25472(m, 256)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if aE == 0 {
		g = 0
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bS = Fn23319(m, aE, bM, bN, bO, bP, bQ, bR, b+76)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	g = bS
	goto c
J:
	aD = Fn25472(m, 256)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if aD == 0 {
		g = 0
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bJ = Fn23318(m, aD, bE, bF, bG, bH, bI, b+76)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = bJ
	goto c
K:
	aC = Fn25472(m, 256)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if aC == 0 {
		g = 0
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bB = Fn23317(m, aC, by, bz, bA, b+76)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = bB
	goto c
B:
	if n == 0 {
		goto L
	}
	ax = n
M:
	q = Fn25472(m, 256)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if q != 0 {
		goto N
	}
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB <= 0 {
		aG = q
		aH = at
		goto m
	}
	Fn2381(m, aB, 8842292)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if l2 == 0 {
		aF = q
		goto n
	}
	t = q
	goto i
P:
	switch l - 3 {
	case 0:
		goto K
	default:
		goto I
	case 2:
		goto J
	}
l:
	aw = 0
	Fn11878(m, aw, 8906826, aw)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 48
	z = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z | 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z | 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	bc = Fn9565(m, i, 8711406, b)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc == -1 {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = be - 8
	bf = *(*int32)(unsafe.Add(a, uint32(av)))
	if bf == 0 {
		goto P
	}
	goto l
t:
	ai = 1
	if ai < l {
		l = l - ai
		B = B - 16
		goto s
	}
	goto k
u:
	Fn11881(m, 9233079, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
w:
	aj = 0
	Fn9529(m, aj, 6)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ak = 0
	F = ak
	G = aj
	H = ak
	I = 1
	goto h
x:
	n = 0
	o = f
	p = f
	goto d
y:
	switch al - 1 {
	case 0:
		j = f
		k = f
		goto f
	default:
	case 5:
		goto Q
	}
	am = 1
	an = Fn9547(m, y, am)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if an != 0 {
		j = an
		k = f
		goto f
	}
	F = 35
	G = y
	H = am
	I = 9
	goto h
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	j = a0
	k = f
	goto f
z:
	if ao == 1 {
		n = C
		o = j
		p = k
		goto d
	}
	ap = 2
	aq = Fn9547(m, D, ap)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if aq != 0 {
		as = aq
		goto A
	}
	F = 5
	G = D
	H = ap
	I = 9
	goto h
C:
	a8 = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = Fn9987(m, a8, 8924986, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto D
L:
	bh = Fn2387(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ax = bh
	goto M
N:
	Fn25605(m, b+32, ax)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	r = b + 76
	c = Fn22871(m, q, au, b+32, r)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+248)) = uint16(bm)
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(c))) = 23898060
	bn = m.G0
	ay = 16
	s = bn - ay
	m.G0 = s
	bo = Fn27771(m, s)
	a = m.M
	b7 = *(*int64)(unsafe.Add(a, uint32(s)))
	b8 = *(*int64)(unsafe.Add(a, uint32(s)+8))
	m.G0 = s + ay
	aI = 1000
	b9 = base.I64_div_s(b8, aI)
	A = base.F64_convert_i64_s(b7*aI + b9)
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp <= 0 {
		goto R
	}
e:
	bu = Fn25590(m, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto O
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto e
R:
	aJ = float64(1.838821689216e+17)
	if base.F64_gt(A, aJ) != 0 {
		goto T
	}
	aK = float64(-1.84303902528e+17)
	if base.F64_lt(A, aK) != 0 {
		goto U
	}
	bq = Fn25785(m, A)
	a = m.M
	if bq != 0 {
		goto S
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	J = A
	E = br
o:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = J
	bs = E&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(bs)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	bt = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(bt)
	goto e
T:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if az&16 != 0 {
		J = aJ
		E = az
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto e
U:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if aA&16 != 0 {
		J = aK
		E = aA
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	goto e
}
func Fn4364(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ac, b, w, x, ad, y, z, A, B, C, D, E, F, ae, l int32
	var d, i, af, ag, ah, ai, e, n, G, aj, c, ak, H, al, am, an int32
	var s, I, j, ao, ap, t, J, aq, ar, as, u, K, at, f, L, N int32
	var o, au, av, aw, O, p, P, Q, ax, R, v, ay, S, az, aA, aB int32
	var aC, aD, T, aE, U, q, h, V, aF, W, aG, X, aH, aI, aJ, r int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, Y, Z, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, aa, a3, a4, a5, a6, a7, a8, a9, ba, ab int32
	var g int64
	_ = al
	k = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(w) {
		goto l
	}
	if w == 0 {
		l = k
		goto c
	}
	z = l0 + 48
	A = 7
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == A {
		goto m
	}
	if B == 1 {
		l = k
		goto c
	}
	C = 9
	D = z
	E = A
	F = 1
n:
	Fn9530(m, C, F, 0, E, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d - 24
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		goto o
	}
	e = d - 74
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n&16 != 0 {
		goto p
	}
	c = d - 88
	if n&1 == 0 {
		s = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+40))
	if H == 0 {
		s = n
		goto f
	}
	al = m.T0[H].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = an
f:
	I = s | 32
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(I)
	j = d - 80
	ao = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	ap = int32(*(*uint16)(unsafe.Add(a, _consts[14])))
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(ap)
	if l != 0 {
		goto q
	}
	U = I
r:
	if U&12 == 0 {
		goto s
	}
	aM = Fn4366(m, c, 2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto d
	}
	aO = Fn28015(m, j, 9211274)
	a = m.M
	if aO != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	x = 1
	Fn9529(m, 0, x)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		y = 0
		C = x
		D = y
		E = k
		F = y
		goto n
	}
a:
	return
m:
	l = z
	goto c
o:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
p:
	G = 0
	Fn11878(m, G, 8760074, G)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
d:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aT = m.T0[aS].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto v
	}
	a8 = Fn28015(m, j, 9211274)
	a = m.M
	if a8 != 0 {
		goto w
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	t = d - 72
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 0 {
		goto x
	}
y:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if K != 0 {
		goto z
	}
A:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	U = aE
	goto r
x:
	Fn11320(m, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn9487(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	goto y
z:
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f = at
	L = 0
	N = K
	o = k
B:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if au&4 != 0 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	O = aw
	p = av
	P = o
	Q = f + 24
D:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ax == 0 {
		goto h
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	if p != 0 {
		goto E
	}
	R = O
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	if S&65280 != 0 {
		goto G
	}
H:
	aA = Fn4365(m, b+16, c, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto h
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aC != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
C:
	O = o
	p = L
	P = o + 1
	Q = f + 16
	goto D
h:
	T = N - 1
	if T != 0 {
		f = Q
		L = p
		N = T
		o = P
		goto B
	}
	goto A
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	R = -1
	goto F
G:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	goto H
I:
	Fn11805(m, b+16)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto J
s:
	q = d - 8
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h != 0 {
		goto K
	}
L:
	X = d - 12
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	aI = Fn4418(m, c, aH, q)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	switch aI + 1 {
	case 0:
		goto M
	case 1:
		goto N
	default:
		goto d
	}
K:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if V&64 != 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	W = aF - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto e
	}
	if V&128 != 0 {
		goto O
	}
	Fn9443(m, h)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	goto L
O:
	Fn28045(m, h)
	a = m.M
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
N:
	r = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aK&64 == 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto d
P:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	goto Q
t:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn4332(m, aP, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto u
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
	goto b
v:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	Z = Y & 65503
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(Z)
	if Y&1 != 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+16)))
	if aW&8 == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d-60)))
	if aX != 0 {
		goto k
	}
	aY = Fn4362(m, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	a1 = a0 | 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a1)
	if aY == 0 {
		ab = 2
		goto i
	}
j:
	aa = 3
	a3 = Fn4366(m, c, aa)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		ab = aa
		goto i
	}
	a5 = Fn28015(m, j, 9211274)
	a = m.M
	if a5 != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	a2 = Z | 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(a2)
	goto j
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn4332(m, a6, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto S
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn4332(m, a9, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aT, b, aU, aV, aW, aX, aY, aZ, ac, a0, s, a1, h, d, a2, a3 int32
	var t, a4, ad, a5, G, H, ae, af, ag, u, ah, v, ai, a6, I, a7 int32
	var w, aj, ak, a8, a9, ba, bb, bc, bd, i, e, be, bf, x, bg, al int32
	var bh, J, K, am, an, ao, y, ap, z, aq, bi, L, bj, bk, bl, n int32
	var N, bm, bn, bo, bp, bq, ar, br, bs, as, at, o, A, au, bt, bu int32
	var bv, bw, bx, by, bz, j, f, av, c, aw, bA, bB, ax, ay, az, O int32
	var bC, aA, aB, bD, bE, aC, aD, bF, bG, P, bH, aE, p, q, bI, bJ int32
	var Q, B, aF, bK, R, S, bL, bM, aG, bN, g, aH, k, C, r, T int32
	var aI, bO, aJ, bP, aK, aL, aM, D, E, U, aN, aO, V, aP, aQ, bQ int32
	var W, X, bR, bS, aR, Y, l, Z, aa, bT, aS, ab, bU, F, bV, bW int32
	var bX, bY int32
	aT = m.G0
	b = aT - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	switch aU - 2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
	Fn9529(m, 2, 3)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(av-12)))
	if c == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (j^1)&base.B2i32(bB != 2) == 0 {
		goto v
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB < 0 {
		goto w
	}
	if c == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = bE
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aB < aC {
		P = aD
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn8929(m, 0, 2, 8954785, b+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
z:
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bz
	j = o
	f = i
	goto c
A:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	j = 0
	f = h
	goto c
t:
	i = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[15]))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if be == 8 {
		goto B
	}
	L = e
C:
	if L == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	Fn9530(m, 3, 1, bk+16, 0, i)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto b
s:
	if l3 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aW
	Fn11872(m, 8192, 8941029, b+32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, _consts[2]))
	if aY != 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aZ == 2 {
		goto l
	}
	ac = 2
	Fn9529(m, ac, ac)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	s = 0
	Fn9530(m, 1, s, s, s, s)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
l:
	h = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a2 == 8 {
		goto E
	}
	I = d
F:
	if I != 0 {
		goto G
	}
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	a7 = m.ExcPending
	if a7 == 0 {
		goto b
	}
a:
	return
G:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fn9530(m, 3, 1, bc+16, 0, h)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
e:
	w = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 6 {
		goto A
	}
	if aj == 4 {
		goto H
	}
	a9 = Fn9560(m, w, b+44, b+36, 2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if a9 != 0 {
		j = 0
		f = h
		goto c
	}
	Fn9530(m, 9, 2, 0, 28, w)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
E:
	if d == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if t == d {
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if a4&1 != 0 {
		goto I
	}
	ag = t
J:
	u = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = base.B2i32(u == d)
	if u == d {
		v = ah
		goto f
	}
	if u != 0 {
		ag = u
		goto J
	}
	v = ah
f:
	ai = v
K:
	if ai != 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	I = a6
	goto F
I:
	ad = *(*int32)(unsafe.Add(a, uint32(t)+272))
	if ad == 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+288))
	G = a5
	H = ad - 1
M:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	af = base.B2i32(ae == d)
	if ae == d {
		v = af
		goto f
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto M
	}
	v = af
	goto f
L:
	ai = 0
	goto K
H:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	j = ak
	f = h
	goto c
g:
	n = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if l3 != 0 {
		goto N
	}
	if N == 4 {
		goto m
	}
	bp = Fn9553(m, n, b+40, 2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		o = 0
		goto h
	}
	ar = 0
	Fn9530(m, 9, 2, ar, ar, n)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto b
B:
	if e == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if x == e {
		goto g
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bg&1 != 0 {
		goto O
	}
	ao = x
P:
	y = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = base.B2i32(y == e)
	if y == e {
		z = ap
		goto i
	}
	if y != 0 {
		ao = y
		goto P
	}
	z = ap
i:
	aq = z
Q:
	if aq != 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[15]))
	L = bi
	goto C
O:
	al = *(*int32)(unsafe.Add(a, uint32(x)+272))
	if al == 0 {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)+288))
	J = bh
	K = al - 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	an = base.B2i32(am == e)
	if am == e {
		z = an
		goto i
	}
	if K != 0 {
		J = J + 4
		K = K - 1
		goto S
	}
	z = an
	goto i
R:
	aq = 0
	goto Q
D:
	Fn9530(m, 9, 1, 0, 18, i)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
h:
	A = l0 + 80
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if au == 6 {
		goto z
	}
	if au == 4 {
		goto T
	}
	bu = Fn9560(m, A, b+44, b+36, 3)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		j = o
		f = i
		goto c
	}
	Fn9530(m, 9, 3, 0, 28, A)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	o = as
	goto h
m:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	as = 0
	at = bs
	goto n
N:
	if N == 4 {
		goto m
	}
	if N == 1 {
		goto U
	}
	bm = Fn9553(m, n, b+40, 2)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		o = 0
		goto h
	}
	Fn9530(m, 9, 2, 0, 1, n)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto b
U:
	as = 1
	at = 0
	goto n
T:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	j = o
	f = i
	goto c
u:
	aw = 0
	Fn11878(m, aw, 8916769, aw)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	goto b
k:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aE != 0 {
		goto V
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aa < 0 {
		ab = 9212597
		goto o
	}
	if c == 0 {
		goto W
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = bT
X:
	if aa < aS {
		F = aa
		goto p
	}
	ab = 8482143
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	Fn11882(m, ab, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto b
v:
	ax = av - 8
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay < 0 {
		goto Y
	}
	O = ay
Z:
	if c == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bC
ab:
	if O < aA {
		P = O
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
Y:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = az
	O = az
	goto Z
aa:
	aA = 0
	goto ab
w:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto b
x:
	aC = 0
	goto y
p:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	if l2 == 1 {
		goto ac
	}
	bX = Fn27190(m, c, P, F)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bX
	goto b
V:
	p = aE + 16
	q = -1
	if c == 0 {
		l = q
		goto d
	}
	if p == 0 {
		l = q
		goto d
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bI == 0 {
		l = q
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == 0 {
		l = q
		goto d
	}
	Q = p
ad:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if B == 34 {
		goto j
	}
	if B == 0 {
		goto ae
	}
	bN = Fn25477(m, B)
	a = m.M
	if bN == base.I32_extend8_s(B) {
		Q = Q + 1
		goto ad
	}
j:
	g = Fn28018(m, p)
	a = m.M
	if g == 0 {
		l = q
		goto d
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aH != 0 {
		goto af
	}
	aO = g
ag:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(V)
	aP = -1
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aQ <= V {
		Y = aP
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = bQ
	X = V
ah:
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	bS = Fn28015(m, g, bR)
	a = m.M
	if bS == 0 {
		goto ai
	}
	aR = X + 1
	if aQ != aR {
		W = W + 28
		X = aR
		goto ah
	}
	Y = aP
q:
	Fn28045(m, g)
	a = m.M
	l = Y
d:
	Z = l
aj:
	if 0 <= Z {
		F = Z
		goto p
	}
	ab = 8482215
	goto o
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aF <= 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = bK
	S = 0
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = Fn28015(m, p, bL)
	a = m.M
	if bM == 0 {
		goto al
	}
	aG = S + 1
	if aF != aG {
		R = R + 28
		S = aG
		goto ak
	}
	goto j
al:
	Z = S
	goto aj
af:
	k = g
	C = aH
	r = g
	T = 0
am:
	if T&1 != 0 {
		goto an
	}
	aJ = C & 255
	if aJ == 34 {
		goto ao
	}
	bP = Fn25477(m, aJ)
	a = m.M
	aK = bP
ap:
	aL = aK
	aM = k
aq:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aL)
	D = aM
	E = r + 1
	U = T
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if aN != 0 {
		k = D + 1
		C = aN
		r = E
		T = U
		goto am
	}
	aO = E
	goto ag
an:
	if C&255 != 34 {
		aK = C
		goto ap
	}
	aI = 34
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if bO == aI {
		aL = aI
		aM = k + 1
		goto aq
	}
	D = k
	E = r
	U = 0
	goto r
ao:
	D = k
	E = r
	U = 1
	goto r
ai:
	Y = X
	goto q
W:
	aS = 0
	goto X
ac:
	bV = Fn27189(m, c, P, F)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = bV
	goto b
}
func Fn5417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, br, b, f, an, bs, r, bt, bu, ao, ap, bv, c, s, bw, bx int32
	var aq, ar, by, e, as, t, bz, bA, at, au, bB, g, u, bC, bD, av int32
	var aw, bE, l, ax, ay, az, aA, aB, bF, n, v, bG, bH, aC, bI, bJ int32
	var h, i, j, k, aD, aE, aF, w, x, aG, bK, aH, bL, aI, y, aJ int32
	var z, aK, bM, A, aL, aM, B, C, aN, bN, aO, bO, aP, D, aQ, E int32
	var bP, F, aR, aS, G, H, aT, bQ, aU, bR, aV, I, aW, J, aX, bS int32
	var K, aY, aZ, L, N, a0, bT, a1, bU, a2, O, a3, P, bV, Q, a4 int32
	var a5, R, S, a6, bW, a7, bX, a8, T, a9, U, bY, ba, bb, bc, V int32
	var W, bd, bZ, be, b0, bf, X, bg, Y, bh, b1, bi, b2, bj, bk, o int32
	var Z, bl, b3, bm, b4, aa, bn, bo, bp, ab, ac, ad, p, b5, bq, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ae, af, ag, ah, ai int32
	var aj, ak, al, am, ci, q int32
	d = 0
	br = m.G0
	b = br - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(f-7) <= 4294967289 {
		goto t
	}
	r = l0 + 48
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bt == 6 {
		goto u
	}
	ao = 1
	ap = Fn9547(m, r, ao)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ap == 0 {
		ae = r
		af = ao
		goto c
	}
	c = ap
v:
	if f != 1 {
		goto w
	}
	as = d
x:
	h = d
	i = as
	j = d
	k = d
b:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aD == 4 {
		goto y
	}
	A = aD
z:
	if A == 6 {
		goto A
	}
	F = A
B:
	if F == 5 {
		goto C
	}
	K = F
D:
	if K == 14 {
		goto E
	}
	Q = K
F:
	if Q == 11 {
		goto G
	}
	ba = Q
H:
	if ba != 7 {
		goto h
	}
	bb = c + 16
	bc = 9009921
	if bb == bc {
		goto I
	}
	V = bb
	W = bc
	bd = 7
J:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+uint32(_consts[16]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[16]))))
	if be == bf {
		goto K
	}
	Y = be - bf
i:
	if Y != 0 {
		goto h
	}
	bj = 0
	bk = 2
L:
	o = bk
	Z = bj
	bl = 0
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o) <= uint32(b3) {
		goto N
	}
	bm = o
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 16
	Fn8929(m, 0, 2, 8504069, b)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	q = -1
d:
	m.G0 = b + 48
	return q
e:
	Fn9530(m, aj, al, 0, am, ak)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	q = -1
	goto d
t:
	an = 1
	Fn9529(m, an, 6)
	a = m.M
	bs = m.ExcPending
	if bs == 0 {
		aj = an
		ak = d
		al = d
		am = d
		goto e
	}
a:
	return 0
f:
	aj = 9
	ak = ag
	al = ah
	am = ai
	goto e
c:
	ag = ae
	ah = af
	ai = 4
	goto f
u:
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	c = bu
	goto v
P:
	t = l0 + 80
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bz == 6 {
		goto Q
	}
	at = 3
	au = Fn9547(m, t, at)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if au == 0 {
		ae = t
		af = at
		goto c
	}
	g = au
R:
	if f == 3 {
		h = d
		i = e
		j = g
		k = d
		goto b
	}
	u = l0 + 96
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if bC == 6 {
		goto S
	}
	av = 4
	aw = Fn9547(m, u, av)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if aw != 0 {
		l = aw
		goto j
	}
	aj = 9
	ak = u
	al = 4
	am = av
	goto e
w:
	s = l0 - -64
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bw == 6 {
		goto T
	}
	aq = 2
	ar = Fn9547(m, s, aq)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	if ar == 0 {
		ae = s
		af = aq
		goto c
	}
	e = ar
U:
	if 3 <= uint32(f) {
		goto P
	}
	as = e
	goto x
T:
	bx = *(*int32)(unsafe.Add(a, uint32(s)))
	e = bx
	goto U
Q:
	bA = *(*int32)(unsafe.Add(a, uint32(t)))
	g = bA
	goto R
j:
	if uint32(f) < 5 {
		h = d
		i = e
		j = g
		k = l
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ax == 3 {
		n = 1
		goto k
	}
	ay = 2
	if ax != ay {
		goto V
	}
	n = 0
k:
	if f != 6 {
		h = n
		i = e
		j = g
		k = l
		goto b
	}
	v = l0 + 128
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if bG == 4 {
		goto W
	}
	aC = 6
	bI = Fn9553(m, v, b+44, aC)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	if bI != 0 {
		h = n
		i = e
		j = g
		k = l
		goto b
	}
	ag = v
	ah = aC
	ai = 0
	goto f
S:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	l = bD
	goto j
V:
	az = 5
	aA = l0 + 112
	aB = Fn9550(m, aA, az)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if aB == 2 {
		ag = aA
		ah = az
		ai = ay
		goto f
	}
	n = base.B2i32(aB != 0)
	goto k
W:
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	h = n
	i = e
	j = g
	k = l
	goto b
g:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b5 != -2 {
		goto X
	}
	bq = 0
Y:
	Fn5445(m, b+32, ac+p+bq+1, 9064877, 6)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	Fn5484(m, b+32, c)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if ab == 0 {
		goto Z
	}
aa:
	if ad != 0 {
		goto ab
	}
ac:
	if p != 0 {
		goto ad
	}
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cc != -2 {
		goto af
	}
l:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ch
	q = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -2
	ab = bp
	ac = bn
	ad = bo
	p = 0
	goto g
N:
	aa = 0
	if bl != 0 {
		ab = aa
		ac = o
		ad = Z
		p = aa
		goto g
	}
	bn = o
	bo = Z
	bp = aa
	goto m
y:
	aE = c + 16
	aF = 9065982
	if aE == aF {
		goto ag
	}
	w = aE
	x = aF
	aG = 4
ah:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[16]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[16]))))
	if aH == aI {
		goto ai
	}
	z = aH - aI
n:
	if z == 0 {
		goto aj
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = bM
	goto z
ag:
	z = 0
	goto n
ak:
	z = 0
	goto n
ai:
	y = 1
	aJ = aG - y
	if aJ != 0 {
		w = w + y
		x = x + y
		aG = aJ
		goto ah
	}
	goto ak
aj:
	aK = 0
	bn = aK
	bo = aK
	bp = 1
	goto m
o:
	bj = 1
	bk = 3
	goto L
h:
	bi = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + bi
	Fn8929(m, 0, 2, 9264502, b+bi)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	q = -1
	goto d
al:
	bh = 3
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(b1) <= 2 {
		bm = bh
		goto O
	}
	ab = 0
	ac = bh
	ad = 1
	p = h
	goto g
A:
	aL = c + 16
	aM = 9106574
	if aL == aM {
		goto am
	}
	B = aL
	C = aM
	aN = 6
an:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[16]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[16]))))
	if aO == aP {
		goto ao
	}
	E = aO - aP
p:
	if E == 0 {
		goto al
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = bP
	goto B
am:
	E = 0
	goto p
ap:
	E = 0
	goto p
ao:
	D = 1
	aQ = aN - D
	if aQ != 0 {
		B = B + D
		C = C + D
		aN = aQ
		goto an
	}
	goto ap
C:
	aR = c + 16
	aS = 9121994
	if aR == aS {
		goto aq
	}
	G = aR
	H = aS
	aT = 5
ar:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[16]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[16]))))
	if aU == aV {
		goto as
	}
	J = aU - aV
q:
	if J == 0 {
		goto at
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = bS
	goto D
aq:
	J = 0
	goto q
au:
	J = 0
	goto q
as:
	I = 1
	aW = aT - I
	if aW != 0 {
		G = G + I
		H = H + I
		aT = aW
		goto ar
	}
	goto au
at:
	aX = 1
	o = 3
	Z = aX
	bl = aX
	goto M
E:
	aY = c + 16
	aZ = 9060981
	if aY == aZ {
		goto av
	}
	L = aY
	N = aZ
	a0 = 14
aw:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+uint32(_consts[16]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[16]))))
	if a1 == a2 {
		goto ax
	}
	P = a1 - a2
r:
	if P == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = bV
	goto F
av:
	P = 0
	goto r
ay:
	P = 0
	goto r
ax:
	O = 1
	a3 = a0 - O
	if a3 != 0 {
		L = L + O
		N = N + O
		a0 = a3
		goto aw
	}
	goto ay
G:
	a4 = c + 16
	a5 = 9060969
	if a4 == a5 {
		goto az
	}
	R = a4
	S = a5
	a6 = 11
aA:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[16]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[16]))))
	if a7 == a8 {
		goto aB
	}
	U = a7 - a8
s:
	if U == 0 {
		goto o
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = bY
	goto H
az:
	U = 0
	goto s
aC:
	U = 0
	goto s
aB:
	T = 1
	a9 = a6 - T
	if a9 != 0 {
		R = R + T
		S = S + T
		a6 = a9
		goto aA
	}
	goto aC
I:
	Y = 0
	goto i
aD:
	Y = 0
	goto i
K:
	X = 1
	bg = bd - X
	if bg != 0 {
		V = V + X
		W = W + X
		bd = bg
		goto J
	}
	goto aD
X:
	bq = 2
	goto Y
Z:
	Fn5486(m, b+32, i, l1, l4)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	Fn5484(m, b+32, j)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto aa
ab:
	Fn5484(m, b+32, k)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto ac
ad:
	Fn5446(m, b+32, 9079571, 8)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	goto ae
af:
	Fn5446(m, b+32, 9126639, 11)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5481(m, b+32, ce)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn5837(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bR, c, as, A, bS, bT, at, au, bU, p, g, b, bV, av, bW, q int32
	var bX, aw, bY, B, ax, ay, C, D, az, aA, bZ, aB, aC, aD, aE, aF int32
	var aG, aH, h, i, aI, aJ, b0, aK, aL, b1, aM, aN, b2, aO, aP, b3 int32
	var aQ, aR, E, w, aS, b4, x, b5, b6, b7, b8, d, b9, ca, f, cb int32
	var aT, cc, o, e, S, F, cd, aU, r, aV, k, ce, aW, aX, G, aY int32
	var T, U, cf, cg, aZ, H, a0, ch, V, a1, a2, a3, a4, W, ci, a5 int32
	var cj, a6, I, a7, X, Y, ck, cl, a8, J, a9, cm, Z, ba, bb, bc int32
	var bd, aa, cn, be, co, bf, bg, ab, bh, ac, ad, cp, bi, K, bj, bk int32
	var ae, cq, cr, af, bl, bm, ag, cs, bn, ct, l, s, cu, bo, cv, bp int32
	var cw, cx, cy, bq, cz, br, cA, bs, bt, L, cB, cC, bu, ah, N, cD int32
	var O, cE, cF, cG, cH, cI, n, bv, cJ, cK, ai, cL, bw, cM, cN, cO int32
	var aj, bx, t, P, ak, cP, cQ, cR, by, cS, bz, cT, bA, cU, bB, cV int32
	var bC, bD, cW, cX, Q, bE, cY, y, cZ, c0, c1, c2, c3, c4, c5, bF int32
	var z, u, c6, bG, al, c7, am, an, c8, bH, ao, c9, ap, aq, da, bI int32
	var R, bJ, db, bK, bL, dc, v, bM, dd, de, df, ar, bN, dg, bO, dh int32
	var di, dj, bP, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, bQ, du, dv int32
	var dw, dx, dy, dz, j int32
	var dA, dB, dC, dD, dE int64
	_, _, _ = cH, cQ, c0
	bR = m.G0
	c = bR - 32
	m.G0 = c
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	A = as - 83312
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS)+120)))
	if bT == 1 {
		goto p
	}
	p = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		j = p
		goto b
	}
	b = Fn9467(m)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	av = 0
	Fn11260(m, b, av, 4521, av)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = Fn9490(m, g<<4)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	bY = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	if uint32(bY) < uint32(g) {
		E = -1
		goto f
	}
	B = 0
	if g == B {
		E = B
		goto f
	}
	ax = aw + 48
	ay = g & 3
	if ay == 0 {
		goto q
	}
	C = q
	D = ax
	az = ay
r:
	dA = *(*int64)(unsafe.Add(a, uint32(D)))
	aA = 8
	bZ = *(*int32)(unsafe.Add(a, uint32(D+aA)))
	*(*int32)(unsafe.Add(a, uint32(C+aA))) = bZ
	*(*int64)(unsafe.Add(a, uint32(C))) = dA
	aB = 16
	aC = D + aB
	aD = C + aB
	aE = az - 1
	if aE != 0 {
		C = aD
		D = aC
		az = aE
		goto r
	}
	aF = aD
	aG = aC
	aH = g & -4
s:
	if uint32(g) < 4 {
		E = B
		goto f
	}
	h = aF
	i = aG
	aI = aH
t:
	dB = *(*int64)(unsafe.Add(a, uint32(i)))
	aJ = 8
	b0 = *(*int32)(unsafe.Add(a, uint32(i+aJ)))
	*(*int32)(unsafe.Add(a, uint32(h+aJ))) = b0
	*(*int64)(unsafe.Add(a, uint32(h))) = dB
	aK = 16
	dC = *(*int64)(unsafe.Add(a, uint32(i+aK)))
	aL = 24
	b1 = *(*int32)(unsafe.Add(a, uint32(i+aL)))
	*(*int32)(unsafe.Add(a, uint32(h+aL))) = b1
	*(*int64)(unsafe.Add(a, uint32(h+aK))) = dC
	aM = 32
	dD = *(*int64)(unsafe.Add(a, uint32(i+aM)))
	aN = 40
	b2 = *(*int32)(unsafe.Add(a, uint32(i+aN)))
	*(*int32)(unsafe.Add(a, uint32(h+aN))) = b2
	*(*int64)(unsafe.Add(a, uint32(h+aM))) = dD
	aO = 48
	dE = *(*int64)(unsafe.Add(a, uint32(i+aO)))
	aP = 56
	b3 = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	*(*int32)(unsafe.Add(a, uint32(h+aP))) = b3
	*(*int64)(unsafe.Add(a, uint32(h+aO))) = dE
	aQ = -64
	aR = aI - 4
	if aR != 0 {
		h = h - aQ
		i = i - aQ
		aI = aR
		goto t
	}
	E = B
f:
	if E != -1 {
		goto u
	}
	Fn9443(m, q)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	Fn5919(m, b)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	j = p
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	m.G0 = c + 32
	return
p:
	at = 2
	au = 0
	Fn8929(m, au, at, 8855167, au)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		j = at
		goto b
	}
a:
	return
q:
	aF = q
	aG = ax
	aH = g
	goto s
u:
	if 0 < g {
		goto v
	}
w:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bD == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = cX
	bE = bD
x:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if cY != 0 {
		goto y
	}
z:
	bQ = bE - 1
	if bQ != 0 {
		Q = cW<<1&8 ^ 24 + Q
		bE = bQ
		goto x
	}
i:
	Fn5919(m, b)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9443(m, dw)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	j = 3
	goto b
v:
	w = q
	aS = g
A:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if b4 == 6 {
		goto B
	}
	b7 = Fn11655(m, w)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	d = b7
j:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = m.G0
	f = ca - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b9
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d + 16
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	aT = Fn5478(m, cb, f+12, f+8)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	e = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = 0
	if e <= S {
		r = S
		goto k
	}
	F = S
C:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(o+F))))
	if cd == 123 {
		r = F
		goto k
	}
	aU = F + 1
	if e != aU {
		F = aU
		goto C
	}
D:
	if e <= 0 {
		goto E
	}
	aX = 0
	if e != 1 {
		goto F
	}
	a4 = o
	W = aX
G:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	a5 = 8
	cj = int32(*(*uint16)(unsafe.Add(a, uint32((ci^int32(uint32(W&65280)>>(uint(a5)%32)))<<1)+uint32(_consts[17]))))
	l = cj ^ W<<(uint(a5)%32)
c:
	s = l & 16383
	cu = *(*int32)(unsafe.Add(a, uint32(A+s<<2)+16))
	if cu == 0 {
		goto H
	}
	bp = 0
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if cw&4 != 0 {
		goto I
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br+(cA|s)<<2)))
	if bs == -1 {
		ah = bp
		goto g
	}
	bt = bs
J:
	L = bt + br
	cB = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if cB != s {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if cC != 0 {
		goto l
	}
	N = L
m:
	if N != 0 {
		goto K
	}
	O = Fn9463(m)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = Fn9475(m)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	cH = Fn11310(m, b, s, f+16)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	n = O
L:
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ai == cL {
		goto M
	}
	aj = ai
	bx = bv
N:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aj + 1
	t = bx + aj*24
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(t))) = cK
	P = 0
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = P
	ak = P
n:
	m.G0 = f + 32
	if ak == -1 {
		goto O
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bA&64 != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = cU - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		goto h
	}
	if bA&128 != 0 {
		goto P
	}
	Fn9443(m, d)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
h:
	bC = aS - 1
	if bC != 0 {
		w = w + 16
		aS = bC
		goto A
	}
	goto w
B:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if b5&64 != 0 {
		d = x
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b6 + 1
	d = x
	goto j
Q:
	if k <= 0 {
		goto R
	}
	bf = o + r
	bg = 0
	if k != 1 {
		goto S
	}
	bm = bf
	ag = bg
T:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	bn = 8
	ct = int32(*(*uint16)(unsafe.Add(a, uint32((cs^int32(uint32(ag&65280)>>(uint(bn)%32)))<<1)+uint32(_consts[17]))))
	l = ct ^ ag<<(uint(bn)%32)
	goto c
e:
	if e <= 0 {
		goto U
	}
	a6 = 0
	if e != 1 {
		goto V
	}
	bd = o
	aa = a6
W:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = 8
	co = int32(*(*uint16)(unsafe.Add(a, uint32((cn^int32(uint32(aa&65280)>>(uint(be)%32)))<<1)+uint32(_consts[17]))))
	l = co ^ aa<<(uint(be)%32)
	goto c
X:
	if r^-1+e == k {
		goto e
	}
	if k != 0 {
		goto Q
	}
	goto e
k:
	if e == r {
		goto D
	}
	aV = r + 1
	if e <= aV {
		goto e
	}
	k = 0
Y:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(k+(o+aV)))))
	if ce == 125 {
		goto X
	}
	aW = k + 1
	if r^-1+e != aW {
		k = aW
		goto Y
	}
	goto e
E:
	l = 0
	goto c
F:
	G = o
	aY = e & 2147483646
	T = aX
Z:
	U = 1
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G+U))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aZ = 65280
	H = 8
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32((cg^int32(uint32(T&aZ)>>(uint(H)%32)))<<(uint(U)%32))+uint32(_consts[17]))))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32((cf^int32(uint32((a0^T<<(uint(H)%32))&aZ)>>(uint(H)%32)))<<(uint(U)%32))+uint32(_consts[17]))))
	V = ch ^ a0<<(uint(H)%32)
	a1 = 2
	a2 = G + a1
	a3 = aY - a1
	if a3 != 0 {
		G = a2
		aY = a3
		T = V
		goto Z
	}
	if e&1 == 0 {
		l = V
		goto c
	}
	a4 = a2
	W = V
	goto G
U:
	l = 0
	goto c
V:
	I = o
	a7 = e & 2147483646
	X = a6
aa:
	Y = 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(I+Y))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a8 = 65280
	J = 8
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32((cl^int32(uint32(X&a8)>>(uint(J)%32)))<<(uint(Y)%32))+uint32(_consts[17]))))
	cm = int32(*(*uint16)(unsafe.Add(a, uint32((ck^int32(uint32((a9^X<<(uint(J)%32))&a8)>>(uint(J)%32)))<<(uint(Y)%32))+uint32(_consts[17]))))
	Z = cm ^ a9<<(uint(J)%32)
	ba = 2
	bb = I + ba
	bc = a7 - ba
	if bc != 0 {
		I = bb
		a7 = bc
		X = Z
		goto aa
	}
	if e&1 == 0 {
		l = Z
		goto c
	}
	bd = bb
	aa = Z
	goto W
R:
	l = 0
	goto c
S:
	ab = bf
	bh = k & 2147483646
	ac = bg
ab:
	ad = 1
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(ab+ad))))
	bi = 65280
	K = 8
	bj = int32(*(*uint16)(unsafe.Add(a, uint32((cp^int32(uint32(ac&bi)>>(uint(K)%32)))<<(uint(ad)%32))+uint32(_consts[17]))))
	bk = 2
	ae = ab + bk
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	cr = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((bj^ac<<(uint(K)%32))&bi)>>(uint(K)%32))^cq)<<(uint(ad)%32))+uint32(_consts[17]))))
	af = cr ^ bj<<(uint(K)%32)
	bl = bh - bk
	if bl != 0 {
		ab = ae
		bh = bl
		ac = af
		goto ab
	}
	if k&1 == 0 {
		l = af
		goto c
	}
	bm = ae
	ag = af
	goto T
H:
	bo = -1
	if aT == 0 {
		ak = bo
		goto n
	}
	Fn9443(m, o)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ak = bo
	goto n
g:
	N = ah
	goto m
I:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(cx) {
		goto ac
	}
ad:
	N = 0
	goto m
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bq = cy + s<<4
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+8)))
	if cz != 0 {
		ah = bq
		goto g
	}
	goto ad
ae:
	ah = bp
	goto g
l:
	bu = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if bu != -1 {
		bt = bu
		goto J
	}
	goto ae
K:
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	n = cD
	goto L
M:
	bw = Fn9491(m, bv, ai*48)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	cN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cN << 1
	cO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aj = cO
	bx = bw
	goto N
O:
	cP = *(*int32)(unsafe.Add(a, _consts[18]))
	cQ = Fn9987(m, cP, 8920576, 0)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if by&64 != 0 {
		j = p
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = cS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		j = p
		goto b
	}
	if by&128 != 0 {
		goto af
	}
	Fn9443(m, d)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	j = p
	goto b
af:
	Fn28045(m, d)
	a = m.M
	j = p
	goto b
P:
	Fn28045(m, d)
	a = m.M
	goto h
y:
	y = *(*int32)(unsafe.Add(a, uint32(Q)))
	if y == 0 {
		goto ag
	}
	bF = c + 12
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bG = c6 & 4
	if bG != 0 {
		goto ah
	}
	ao = 3
	if uint32(z) <= uint32(u) {
		v = ao
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = u
	aq = c9 + u*24 + 8
ai:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if da != 0 {
		R = ap
		bJ = ao
		goto o
	}
	bI = ap + 1
	if z != bI {
		ap = bI
		aq = aq + 24
		goto ai
	}
	v = ao
d:
	bM = v
aj:
	if bM != 2 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn5445(m, c+16, dd, 9093996, 5)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if df != 0 {
		goto ak
	}
al:
	dl = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+20))
	do = Fn5932(m, A, dl, dm, dn)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if do == -1 {
		goto am
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(as-83296+dq<<16>>14)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds)+69)) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto z
ag:
	cZ = *(*int32)(unsafe.Add(a, _consts[18]))
	c0 = Fn9987(m, cZ, 8841859, 0)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn5919(m, b)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn9443(m, q)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9443(m, c4)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	j = 2
	goto b
o:
	if uint32(z) <= uint32(R) {
		v = bJ
		goto d
	}
	if bG != 0 {
		goto an
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bK = db + R*24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+20))
	if bL != 0 {
		goto ao
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bK)+16))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dc
ap:
	v = 2
	goto d
ah:
	al = 3
	if uint32(z) <= uint32(u) {
		v = al
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = u
	an = c7 + u<<4 + 8
aq:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if c8 != 0 {
		R = am
		bJ = al
		goto o
	}
	bH = am + 1
	if z != bH {
		am = bH
		an = an + 16
		goto aq
	}
	v = al
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(bF))) = R
	goto ap
ao:
	*(*int32)(unsafe.Add(a, 0)) = bL
	bM = 1
	goto aj
ak:
	ar = 8
	bN = 0
ar:
	dg = *(*int32)(unsafe.Add(a, uint32(y)))
	bO = dg + ar
	dh = *(*int32)(unsafe.Add(a, uint32(bO-8)))
	di = *(*int32)(unsafe.Add(a, uint32(bO)))
	Fn5446(m, c+16, dh, di)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bP = bN + 1
	dk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(bP) < uint32(dk) {
		ar = ar + 24
		bN = bP
		goto ar
	}
	goto al
am:
	j = 2
	goto b
}
func Fn6078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, d, f, F, G, g, H, I, J, h, i, j int32
	var k, e, l, K, L, N, O, n, P, Q, R, S, T, c, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, o, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var p, aM, aN, q, r, s, t, u, v, w, x, y, z, A int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = N, S, W, aa, ae, ai, am, aq, au, ay, aC, aG, aK
	B = m.G0
	b = B - 128
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(E-16)))
	if d == 0 {
		goto f
	}
	I = Fn11261(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h&4194304 != 0 {
		goto g
	}
	if h&16777216 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	aN = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn6059(m, b+88, b+112, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = Fn11308(m, R, b+112)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c&32768 != 0 {
		goto h
	}
i:
	if c&4096 != 0 {
		goto j
	}
k:
	if c&256 != 0 {
		goto l
	}
m:
	if c&128 != 0 {
		goto n
	}
o:
	if c&64 != 0 {
		goto p
	}
q:
	if c&16 != 0 {
		goto r
	}
s:
	if c&32 != 0 {
		goto t
	}
u:
	o = 12
	if c&o == o {
		goto v
	}
	if c&8 != 0 {
		goto w
	}
	if c&4 == 0 {
		goto b
	}
	z = 17179869184
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn6059(m, b+16, b+112, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = Fn11308(m, aF, b+112)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	if c&2 == 0 {
		goto c
	}
	A = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn6059(m, b, b+112, 0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = Fn11308(m, aJ, b+112)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
c:
	m.G0 = b + 128
	return
e:
	Fn9528(m)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto x
	}
y:
	g = 0
	Fn11878(m, g, 8491231, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
x:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, _consts[19]))
	if F == G {
		goto c
	}
	goto y
g:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto d
	}
	k = i + 4
	e = k
z:
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	l = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if l&2097152 != 0 {
		goto A
	}
B:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aM
	Fn6059(m, b+96, b+112, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = Fn11308(m, L, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	n = e + 8
	if uint32(n) < uint32(k+j<<3) {
		e = n
		goto z
	}
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l & -2097153
	goto B
h:
	q = 140737488355328
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn6059(m, b+80, b+112, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = Fn11308(m, V, b+112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto i
j:
	r = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	Fn6059(m, b+72, b+112, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = Fn11308(m, Z, b+112)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto k
l:
	s = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	Fn6059(m, b - -64, b+112, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = Fn11308(m, ad, b+112)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto m
n:
	t = 549755813888
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn6059(m, b+56, b+112, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = Fn11308(m, ah, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
p:
	u = 274877906944
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn6059(m, b+48, b+112, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = Fn11308(m, al, b+112)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto q
r:
	v = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn6059(m, b+40, b+112, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = Fn11308(m, ap, b+112)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto s
t:
	w = 137438953472
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn6059(m, b+32, b+112, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = Fn11308(m, at, b+112)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto u
v:
	x = 51539607552
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn6059(m, b+8, b+112, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = Fn11308(m, ax, b+112)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
w:
	y = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn6059(m, b+24, b+112, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = Fn11308(m, aB, b+112)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6385(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, at, b, c, f, k, au, F, l, n, o, G, H, I, p, J int32
	var q, av, aw, K, ax, ay, r, s, L, az, N, t, O, u, P, Q int32
	var v, R, aA, g, e, S, d, aB, T, w, h, i, U, j, x, V int32
	var W, aC, X, aD, Y, y, Z, aa, ab, z, ac, ad, aE, ae, aF, A int32
	var B, af, aG, aH, ag, ah, aI, aJ, aK, C, aL, aM, aN, D, aO, aP int32
	var aQ, aR, aS, ai, aT, aU, aV, aW, aX, aY, aZ, a0, aj, ak, al, am int32
	var an, a1, a2, a3, a4, a5, ao, ap, aq, ar, as, a6, a7, a8, a9, ba int32
	var bb int32
	_, _ = az, aS
	E = 0
	at = m.G0
	b = at - 4320
	m.G0 = b
	base.MemoryFill(m, b+80, E, int32(144))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E <= f {
		goto k
	}
	if c == 0 {
		s = f
		goto l
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		r = f
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	K = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		r = f
		goto f
	}
	Fn9443(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = ay
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	s = r
l:
	if s == -1 {
		goto m
	}
	L = s
n:
	az = Fn12030(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(N-257) < 4294967040 {
		v = -1
		goto g
	}
	t = l1 + 16
	O = N
o:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((u&223-65)&255) < 26 {
		goto d
	}
	if uint32((u-48)&255) < 10 {
		goto d
	}
	if u&254 == 44 {
		goto d
	}
	v = -1
g:
	if v == -1 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) <= uint32(e) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(d+(g+e<<1)-4086) < 4294963199 {
		goto h
	}
	if d != 0 {
		goto q
	}
r:
	aB = 47
	*(*uint8)(unsafe.Add(a, uint32(b+224+d))) = uint8(aB)
	T = d + 1
	w = l1 + 16
	if e <= 0 {
		A = d
		B = T
		goto i
	}
	if e == 1 {
		goto s
	}
	h = w
	i = d
	U = e & 2147483646
t:
	j = b + 224 + i
	x = 2
	V = 47
	*(*uint8)(unsafe.Add(a, uint32(j+x))) = uint8(V)
	W = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(j+W))) = uint8(aC)
	X = 4
	*(*uint8)(unsafe.Add(a, uint32(j+X))) = uint8(V)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h+W))))
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(aD)
	Y = h + x
	y = i + X
	Z = U - x
	if Z != 0 {
		h = Y
		i = y
		U = Z
		goto t
	}
	aa = i + 5
	if e&1 == 0 {
		A = y
		B = aa
		goto i
	}
	ab = Y
	z = y
	ac = aa
u:
	ad = b + 224
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	*(*uint8)(unsafe.Add(a, uint32(ad+ac))) = uint8(aE)
	ae = z + 2
	aF = 47
	*(*uint8)(unsafe.Add(a, uint32(ae+ad))) = uint8(aF)
	A = ae
	B = z + 3
i:
	af = b + 224 + B
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint8)(unsafe.Add(a, uint32(af)+4)) = uint8(aG)
	aH = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(af))) = aH
	ag = b + A + 230
	if g != 0 {
		goto v
	}
w:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(ag+g))) = uint8(ah)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if aI&64 == ah {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	C = Fn12042(m, b+224, 352325632, b - -64)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C
	if C != -1 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, _consts[22]))
	ap = *(*int32)(unsafe.Add(a, _consts[9]))
	if ap == 0 {
		goto A
	}
	ar = ap
B:
	if uint32(ao) <= 76 {
		goto C
	}
	as = 0
D:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(as<<1)+uint32(_consts[10]))))
	a7 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	a8 = Fn27883(m, a6+24459168, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a8
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 224
	Fn8929(m, 0, 2, 9243144, b+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
b:
	m.G0 = b + 4320
	return
k:
	if c == 0 {
		L = f
		goto n
	}
	if l1 == c {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k != au {
		goto e
	}
	F = 16
	l = 0
	if k == l {
		q = l
		goto j
	}
	n = l1 + F
	o = c + F
	G = k
E:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H == I {
		goto F
	}
	q = H - I
j:
	if q != 0 {
		goto e
	}
	goto b
F:
	p = 1
	J = G - p
	if J != 0 {
		n = n + p
		o = o + p
		G = J
		goto E
	}
	q = l
	goto j
a:
	return
G:
	v = 0
	goto g
d:
	P = 1
	Q = O - P
	if Q != 0 {
		t = t + P
		O = Q
		goto o
	}
	goto G
p:
	R = 0
	Fn8929(m, R, 2, 8897782, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8929(m, 0, 2, 8517918, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
q:
	base.MemoryCopy(m, b+224, S+16, d)
	goto r
s:
	ab = w
	z = d
	ac = T
	goto u
v:
	base.MemoryCopy(m, ag, w, g)
	goto w
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aJ + 1
	goto y
z:
	aM = Fn12044(m, C, b+80)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		goto H
	}
I:
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aS = Fn12030(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = -1
	ai = 0
	Fn8929(m, ai, 2, 8890949, ai)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = Fn12069(m, aU, 2)
	a = m.M
	if aV == -1 {
		goto J
	}
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	aY = Fn12031(m, aX, 2, b+48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = *(*int32)(unsafe.Add(a, _consts[9]))
	if ak == 0 {
		goto L
	}
	am = ak
M:
	if uint32(aj) <= 76 {
		goto N
	}
	an = 0
O:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(an<<1)+uint32(_consts[10]))))
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+20))
	a3 = Fn27883(m, a1+24459168, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	Fn8929(m, 0, 2, 9243177, b+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
H:
	D = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if D == 0 {
		goto c
	}
	aO = Fn12060(m)
	a = m.M
	if aO == D {
		goto c
	}
	aP = Fn12060(m)
	a = m.M
	if aP == D {
		goto c
	}
	aQ = Fn12060(m)
	a = m.M
	if aQ == 0 {
		goto c
	}
	goto I
J:
	aW = *(*int32)(unsafe.Add(a, _consts[22]))
	if aW == 27 {
		goto c
	}
	goto K
L:
	al = 25711880
	*(*int32)(unsafe.Add(a, _consts[9])) = al
	am = al
	goto M
N:
	an = aj
	goto O
A:
	aq = 25711880
	*(*int32)(unsafe.Add(a, _consts[9])) = aq
	ar = aq
	goto B
C:
	as = ao
	goto D
}
func Fn6409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bo, b, bp, bq, br, g, W, X, u, Y, Z, H, bs, bt, v, aa int32
	var ab, I, ac, bu, bv, bw, ad, bx, by, w, x, ae, bz, bA, af, bB int32
	var ag, ah, s, bC, J, ai, aj, bD, ak, K, bE, l, bF, bG, bH, bI int32
	var al, y, bJ, bK, t, bL, am, bM, bN, bO, an, ao, ap, L, aq, bP int32
	var n, bQ, bR, bS, h, bT, bU, j, bV, ar, N, bW, as, z, O, bX int32
	var at, bY, bZ, au, A, av, b0, o, p, aw, b1, P, ax, ay, b2, az int32
	var b3, aA, aB, aC, B, aD, C, aE, aF, aG, aH, aI, aJ, c, d, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, Q, b4, b5, b6, b7, aT, b8, aU int32
	var b9, ca, i, cb, cc, k, cd, aV, R, ce, aW, D, S, cf, aX, cg int32
	var ch, aY, E, aZ, ci, q, r, a0, cj, T, a1, a2, ck, a3, cl, a4 int32
	var a5, a6, F, a7, G, a8, a9, ba, bb, bc, bd, e, f, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, U, cm, cn, co, cp, cq, cr, cs, V, bn int32
	var ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL int64
	var cM, cN, cO, cP int64
	_ = cp
	bo = m.G0
	b = bo - 48
	m.G0 = b
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	bq = Fn9565(m, bp, 8580701, b+16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = g - 44
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X == 3 {
		goto b
	}
	u = g - 72
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if Y != 0 {
		goto k
	}
l:
	H = 0
	Fn11878(m, H, 8895068, H)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(W)))
	v = bt
	aa = H
m:
	if v != 0 {
		goto n
	}
	w = aa
o:
	if w == 0 {
		goto b
	}
	x = g - 60
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	if ae == 0 {
		goto p
	}
	ag = ae
q:
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = w
	ah = g - 68
	s = Fn12545(m, w)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if s == 0 {
		goto r
	}
	J = s
	ai = -1
s:
	aj = ai + 1
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	if bD != 0 {
		J = J + 4
		ai = aj
		goto s
	}
	ak = aj
t:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(K)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+56)) = s
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = Fn13318(m, bE, K)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if s != 0 {
		goto u
	}
v:
	if l == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if al != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if t != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
g:
	Fn13232(m, l)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
k:
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		v = X
		aa = Z
		goto m
	}
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab != 0 {
		goto z
	}
A:
	ac = 0
	Fn11878(m, ac, 8895068, ac)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto b
B:
	if uint32(v) <= 3 {
		goto C
	}
	ad = I
D:
	bx = Fn6406(m, u, ad, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	w = bx
	goto o
z:
	I = *(*int32)(unsafe.Add(a, uint32(ab)))
	if I != 0 {
		goto B
	}
	goto A
C:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[23]))))
	bw = *(*int32)(unsafe.Add(a, uint32(I+bv)))
	ad = bw
	goto D
p:
	bz = *(*int32)(unsafe.Add(a, uint32(g-68)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	af = Fn13253(m, bA)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af
	ag = af
	goto q
r:
	ak = 0
	goto t
u:
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[bG].(func(*base.Module, int32))(m, s)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(bI)+56)) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
x:
	switch al - 2 {
	case 0:
		y = 8705109
		goto c
	case 1:
		goto E
	case 2:
		goto F
	default:
	}
	y = 8921905
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8929(m, 0, 2, 8921340, b)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn13232(m, l)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	y = 8758555
	goto c
E:
	y = 8618453
	goto c
h:
	Fn13232(m, l)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
y:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	am = Fn11264(m, bL)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	bN = Fn11271(m, am)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if an <= 0 {
		goto g
	}
	ao = g - 8
	ap = an
	L = 0
	aq = 0
G:
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	n = *(*int32)(unsafe.Add(a, uint32(bP+L)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch bQ - 1 {
	case 0, 6, 7:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	default:
		V = ap
	}
K:
	bn = aq + 1
	if bn < V {
		ap = V
		L = L + 4
		aq = bn
		goto G
	}
	goto g
d:
	co = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = Fn11308(m, co, b+32)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	if cr != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	V = cs
	goto K
H:
	ca = *(*int32)(unsafe.Add(a, uint32(ao)))
	i = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = Fn9490(m, (cb-int32(uint32(cc^-1)>>30)&1)<<4+120)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aV = 72
	base.MemoryFill(m, k, int32(0), aV)
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = ca
	R = k + aV
	Fn11602(m, R, i)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = aW
	D = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if D == aW {
		goto e
	}
	S = k + 104
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i)+19)))
	if cf&2 == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aX == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aX)))
	aY = ch
L:
	E = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = E + D<<4
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ci != 1 {
		goto M
	}
	a6 = D & 3
	if a6 != 0 {
		goto N
	}
	bc = S
	bd = E
O:
	if uint32((D-1)&268435455) < 3 {
		goto e
	}
	e = bc
	f = bd
P:
	cI = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = cJ
	be = 24
	cK = *(*int64)(unsafe.Add(a, uint32(f+be)))
	*(*int64)(unsafe.Add(a, uint32(e+be))) = cK
	bf = 16
	cL = *(*int64)(unsafe.Add(a, uint32(f+bf)))
	*(*int64)(unsafe.Add(a, uint32(e+bf))) = cL
	bg = 40
	cM = *(*int64)(unsafe.Add(a, uint32(f+bg)))
	*(*int64)(unsafe.Add(a, uint32(e+bg))) = cM
	bh = 32
	cN = *(*int64)(unsafe.Add(a, uint32(f+bh)))
	*(*int64)(unsafe.Add(a, uint32(e+bh))) = cN
	bi = 48
	cO = *(*int64)(unsafe.Add(a, uint32(f+bi)))
	*(*int64)(unsafe.Add(a, uint32(e+bi))) = cO
	bj = 56
	cP = *(*int64)(unsafe.Add(a, uint32(f+bj)))
	*(*int64)(unsafe.Add(a, uint32(e+bj))) = cP
	bk = -64
	bl = f - bk
	if bl != aZ {
		e = e - bk
		f = bl
		goto P
	}
e:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = bm
	U = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = U
	cm = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = cm + 1
	Fn397(m, k, n, bm)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	goto d
I:
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if aT != 0 {
		goto Q
	}
	aU = 0
R:
	Fn6410(m, u, b6, b+32, 3, b7, aU, 0)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
J:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(ao)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j = Fn9490(m, (bT-int32(uint32(bU^-1)>>30)&1)<<4+120)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ar = 72
	base.MemoryFill(m, j, int32(0), ar)
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = bS
	N = j + ar
	Fn11602(m, N, h)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	as = 0
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = as
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z == as {
		goto f
	}
	O = j + 104
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	if bX&2 == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if at == 0 {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+at)))
	au = bZ
S:
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	av = A + z<<4
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b0 != 1 {
		goto T
	}
	aC = z & 3
	if aC != 0 {
		goto U
	}
	aI = O
	aJ = A
V:
	if uint32((z-1)&268435455) < 3 {
		goto f
	}
	c = aI
	d = aJ
W:
	cy = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cz
	aK = 24
	cA = *(*int64)(unsafe.Add(a, uint32(d+aK)))
	*(*int64)(unsafe.Add(a, uint32(c+aK))) = cA
	aL = 16
	cB = *(*int64)(unsafe.Add(a, uint32(d+aL)))
	*(*int64)(unsafe.Add(a, uint32(c+aL))) = cB
	aM = 40
	cC = *(*int64)(unsafe.Add(a, uint32(d+aM)))
	*(*int64)(unsafe.Add(a, uint32(c+aM))) = cC
	aN = 32
	cD = *(*int64)(unsafe.Add(a, uint32(d+aN)))
	*(*int64)(unsafe.Add(a, uint32(c+aN))) = cD
	aO = 48
	cE = *(*int64)(unsafe.Add(a, uint32(d+aO)))
	*(*int64)(unsafe.Add(a, uint32(c+aO))) = cE
	aP = 56
	cF = *(*int64)(unsafe.Add(a, uint32(d+aP)))
	*(*int64)(unsafe.Add(a, uint32(c+aP))) = cF
	aQ = -64
	aR = d - aQ
	if aR != av {
		c = c - aQ
		d = aR
		goto W
	}
f:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aS
	Q = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Q
	b4 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = b4 + 1
	Fn397(m, j, bR, aS)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	goto d
j:
	au = h + 32
	goto S
T:
	o = O
	p = A
X:
	aw = 4
	b1 = *(*int32)(unsafe.Add(a, uint32(p+aw)))
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	ax = 8
	ay = *(*int32)(unsafe.Add(a, uint32(p+ax)))
	*(*int32)(unsafe.Add(a, uint32(o+ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(o+aw))) = b1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if ay&65280 != 0 {
		goto Y
	}
Z:
	az = 12
	b3 = *(*int32)(unsafe.Add(a, uint32(p+az)))
	*(*int32)(unsafe.Add(a, uint32(o+az))) = b3
	aA = 16
	aB = p + aA
	if aB != av {
		o = o + aA
		p = aB
		goto X
	}
	goto f
Y:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
	goto Z
U:
	B = O
	aD = aC
	C = A
aa:
	cw = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(B))) = cx
	aE = 16
	aF = B + aE
	aG = C + aE
	aH = aD - 1
	if aH != 0 {
		B = aF
		aD = aH
		C = aG
		goto aa
	}
	aI = aF
	aJ = aG
	goto V
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = b8
	goto R
i:
	aY = i + 32
	goto L
M:
	q = S
	r = E
ab:
	a0 = 4
	cj = *(*int32)(unsafe.Add(a, uint32(r+a0)))
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	a1 = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(r+a1)))
	*(*int32)(unsafe.Add(a, uint32(q+a1))) = a2
	*(*int32)(unsafe.Add(a, uint32(q+a0))) = cj
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if a2&65280 != 0 {
		goto ac
	}
ad:
	a3 = 12
	cl = *(*int32)(unsafe.Add(a, uint32(r+a3)))
	*(*int32)(unsafe.Add(a, uint32(q+a3))) = cl
	a4 = 16
	a5 = r + a4
	if a5 != aZ {
		q = q + a4
		r = a5
		goto ab
	}
	goto e
ac:
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ck + 1
	goto ad
N:
	F = S
	a7 = a6
	G = E
ae:
	cG = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(F))) = cH
	a8 = 16
	a9 = F + a8
	ba = G + a8
	bb = a7 - 1
	if bb != 0 {
		F = a9
		a7 = bb
		G = ba
		goto ae
	}
	bc = a9
	bd = ba
	goto O
}
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ai, b, c, z, aj, ak, al, am, q, R, A, f, d, S, an, ao int32
	var ap, B, T, C, D, aq, U, ar, g, as, r, V, at, au, av, aw int32
	var E, ax, ay, az, aA, F, aB, aC, G, s, t, aD, H, W, I, X int32
	var Y, aE, J, Z, K, h, e, L, aa, aF, ab, aG, aH, aI, aJ, ac int32
	var N, o, aK, i, aL, u, ad, aM, aN, aO, aP, O, aQ, aR, aS, aT int32
	var P, aU, aV, aW, Q, v, w, aX, ae, j, k, aY, aZ, x, n, af int32
	var l, a0, y, ag, a1, a2, a3, p, a4, ah int32
	ai = m.G0
	b = ai - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	if l3 != 0 {
		goto l
	}
	c = 64
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l3 != 0 {
		goto n
	}
	z = 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	if l6 != 0 {
		goto p
	}
	al = Fn9490(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	q = al
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	R = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if R == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	A = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	f = c
	d = q
s:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, S, b+20, b+8, b+24, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch ao - 1 {
	case 0:
		j = 8590068
		k = d
		goto b
	case 1:
		goto t
	case 2:
		ae = d
		goto e
	case 3:
		goto u
	default:
		s = f
		t = d
	case 5:
		goto v
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = s
	W = aD
	I = t
w:
	if W != 0 {
		f = H
		d = I
		goto s
	}
	X = H
	Y = I
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = X
	Z = aE
	K = Y
y:
	if Z == 0 {
		x = J
		n = K
		goto f
	}
	h = J
	e = K
z:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF == 0 {
		goto A
	}
	aI = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, b+28, b+12, b+24, b+16)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ac = aI
B:
	switch ac - 1 {
	case 0:
		goto C
	case 1:
		goto D
	case 2:
		ae = e
		goto e
	default:
	case 5:
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aW == 0 {
		goto g
	}
	v = h
	w = e
h:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX != 0 {
		h = v
		e = w
		goto z
	}
	x = v
	n = w
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if uint32(af) < uint32(x) {
		goto F
	}
	if l6 != 0 {
		goto G
	}
	Fn9443(m, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(l5)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a2 + (l4 - a3)
	ah = 0
H:
	m.G0 = b + 32
	return ah
l:
	c = l4
	goto m
n:
	z = l4
	goto o
p:
	aj = Fn9441(m, c)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		q = aj
		goto q
	}
a:
	return 0
c:
	if l6 != 0 {
		goto I
	}
	Fn9443(m, p)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
J:
	ah = -1
	goto H
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	x = h
	n = e
	goto f
b:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	Fn8929(m, 0, 2, j, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	p = k
	goto c
e:
	j = 8870564
	k = ae
	goto b
r:
	J = c
	Z = z
	K = q
	goto y
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	s = c
	t = G
	goto d
u:
	j = 8701547
	k = d
	goto b
t:
	if f < 0 {
		goto K
	}
	E = f << 1
	if l6 != 0 {
		goto L
	}
	az = Fn9491(m, d, E)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	F = az
M:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + f
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F + (aC - d)
	s = E
	t = F
	goto d
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if B == 0 {
		s = f
		t = d
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		X = f
		Y = d
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if !(127 < uint32(C)) {
		D = 1
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + D
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
		*(*int32)(unsafe.Add(a, uint32(l0)+140)) = C + D
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
		*(*uint8)(unsafe.Add(a, uint32(C+A))) = uint8(aq)
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = T - D
		U = *(*int32)(unsafe.Add(a, uint32(l0)+140))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
		H = f
		W = U
		I = d
		goto w
	}
	j = 8609898
	k = d
	goto b
K:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = Fn9149(m, l1, d, f-ar, 1, l6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		p = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g != r {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l6 != 0 {
		goto P
	}
	av = Fn9490(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	G = av
	goto j
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	if r != 0 {
		goto Q
	}
	V = l2
R:
	*(*int32)(unsafe.Add(a, uint32(V))) = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
	goto O
Q:
	V = r
	goto R
P:
	at = Fn9441(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	G = at
	goto j
L:
	ax = Fn9497(m, d, E)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	F = ax
	goto M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	v = c
	w = Q
	goto h
C:
	j = 8590068
	k = e
	goto b
D:
	if h < 0 {
		goto S
	}
	O = h << 1
	if l6 != 0 {
		goto T
	}
	aS = Fn9491(m, e, O)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	P = aS
U:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU + h
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P + (aV - e)
	v = O
	w = P
	goto h
E:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N == 0 {
		goto V
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 128 < uint32(o) {
		goto W
	}
	if o != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + N
	goto g
A:
	ab = 0
	aG = m.T0[aa].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, ab, ab, b+24, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	ac = aG
	goto B
V:
	j = 8538939
	k = e
	goto b
W:
	j = 8609898
	k = e
	goto b
X:
	base.MemoryCopy(m, l0+12, N, o)
	goto Y
S:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn9149(m, l1, e, h-aK, 1, l6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if i == 0 {
		p = e
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != u {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if l6 != 0 {
		goto ab
	}
	aO = Fn9490(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Q = aO
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	if u != 0 {
		goto ac
	}
	ad = l2
ad:
	*(*int32)(unsafe.Add(a, uint32(ad))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	goto aa
ac:
	ad = u
	goto ad
ab:
	aM = Fn9441(m, c)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Q = aM
	goto k
T:
	aQ = Fn9497(m, e, O)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	P = aQ
	goto U
F:
	l = Fn9149(m, l1, n, x-af, 1, l6)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if l == 0 {
		p = n
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l != y {
		goto ae
	}
af:
	goto i
ae:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	if y != 0 {
		goto ag
	}
	ag = l2
ah:
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	goto af
ag:
	ag = y
	goto ah
G:
	Fn28045(m, n)
	a = m.M
	goto i
I:
	Fn28045(m, p)
	a = m.M
	goto J
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bs, b, av, k, v, bt, bu, aw, ax, L, N, ay, bv, az, bw, aA int32
	var O, aB, P, aC, bx, by, bz, bA, aD, bB, w, bC, aE, aF, Q, R int32
	var aG, bD, aH, bE, aI, S, aJ, T, bF, x, U, bG, y, bH, l, n int32
	var bI, aK, bJ, c, aL, bK, bL, V, W, bM, aM, X, aN, z, A, bN int32
	var aO, bO, bP, aP, Y, aQ, Z, o, bQ, aR, bR, bS, bT, bU, aa, p int32
	var q, aS, ab, bV, ac, ad, f, aT, ae, aU, af, aV, ag, aW, aX, aY int32
	var ah, bW, aZ, ai, a0, a1, B, bX, d, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, r, C, b6, s, t, b7, a2, b8, e, D, a3, a4, a5, aj, g int32
	var ak, h, al, b9, ca, am, a6, a7, a8, E, F, cb, cc, cd, a9, ba int32
	var bb, an, i, ao, j, ap, ce, cf, aq, bc, bd, be, G, H, cg, ch int32
	var ci, bf, ar, as, I, cj, ck, bg, bh, bi, J, bj, bk, bl, bm, bn int32
	var u, K, at, bo, bp, bq, cl, cm, cn, au, co, cp, br, cq, cr, cs int32
	var ct, cu int32
	_ = bK
	bs = m.G0
	b = bs - 32
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, _consts[25]))
	if av != 0 {
		goto q
	}
	k = l4
r:
	switch l3 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
b:
	m.G0 = b + 32
	return
q:
	k = av
	goto r
i:
	cu = 0
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(cu)
	goto b
v:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(br)+12))
	cr = Fn9500(m, br+16, cq)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cr
	Fn11522(m, 25636112, b+8)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto b
t:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(D) < 4 {
		goto i
	}
	a3 = e + 16
	a4 = 9092078
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a5 != 0 {
		goto w
	}
	a8 = a4
x:
	E = a8
	F = 0
e:
	cb = Fn27873(m, F)
	a = m.M
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	cd = Fn27873(m, cc)
	a = m.M
	if cb-cd == 0 {
		goto y
	}
	ba = 9020733
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if bb != 0 {
		goto z
	}
	be = ba
A:
	G = be
	H = 0
f:
	cg = Fn27873(m, H)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ci = Fn27873(m, ch)
	a = m.M
	if cg-ci != 0 {
		goto i
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, _consts[27])) = uint8(bf)
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(bf)
	ar = e + 20
	as = D - 4
	if as != 0 {
		goto B
	}
C:
	bh = as
	bi = ar
D:
	if bh == 0 {
		goto b
	}
	J = D
E:
	bj = J + (e + 15)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if base.B2i32(bk != 92)&base.B2i32(bk != 47) == 0 {
		goto F
	}
	bn = J - 4
G:
	u = bi
	K = bn
H:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if at == 9 {
		goto j
	}
	if at == 61 {
		goto j
	}
	if at != 32 {
		goto I
	}
j:
	bo = 1
	u = u + bo
	K = K - bo
	goto H
u:
	if l1 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL == 0 {
		goto J
	}
	V = aL
K:
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(W+(bM|V)<<2)))
	if aM == -1 {
		goto L
	}
	X = aM + W
	aN = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if aN == c {
		Z = X
		goto k
	}
	z = X
	A = aN
M:
	bN = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bN != V {
		goto g
	}
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != bO {
		goto g
	}
	bP = Fn28009(m, A+16, c+16, aO)
	a = m.M
	if bP == 0 {
		Z = z
		goto k
	}
g:
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aP == -1 {
		goto N
	}
	Y = aP + W
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if aQ != c {
		z = Y
		A = aQ
		goto M
	}
	Z = Y
k:
	o = Z
l:
	if o != 0 {
		goto O
	}
P:
	aR = Fn28044(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	Fn11260(m, aR, 8, 7154, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)))
	bT = Fn11293(m, k, bS, b+8)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	aa = bT
Q:
	if l2 == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = int32(*(*int8)(unsafe.Add(a, uint32(p)+16)))
	if 57 < ab {
		goto d
	}
	if ab <= 47 {
		goto R
	}
S:
	ac = p + 16
	ad = b + 28
	f = 0
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ae = base.B2i32(aT == 45)
	aU = ac + ae
	af = int32(*(*int8)(unsafe.Add(a, uint32(aU))))
	if base.B2i32(af == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		d = f
		goto c
	}
	aV = q - ae
	if 10 < aV {
		d = f
		goto c
	}
	if base.B2i32(aV == 10)&base.B2i32(51 <= af) != 0 {
		d = f
		goto c
	}
	ag = af - 48
	*(*int32)(unsafe.Add(a, uint32(ad))) = ag
	if aT == 45 {
		goto T
	}
	aW = 1
U:
	if q != aW {
		goto V
	}
	B = ag
W:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bX == 45 {
		goto X
	}
	if B < 0 {
		d = f
		goto c
	}
Y:
	d = 1
c:
	if d == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = Fn11310(m, aS, bY, l1)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	r = bZ
n:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if b6&64 != 0 {
		goto Z
	}
	s = *(*int32)(unsafe.Add(a, uint32(C)+12))
	t = Fn9441(m, s&-8+24)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 644245094401
	a2 = t + 16
	if s != 0 {
		goto aa
	}
ab:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(s+a2))) = uint8(b8)
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	goto b
s:
	if l1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bt != 0 {
		x = v
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bu == 9 {
		goto ac
	}
	w = v
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bC != 14 {
		x = w
		goto h
	}
	aE = w + 16
	aF = 8671915
	if aE == aF {
		goto ae
	}
	Q = aE
	R = aF
	aG = 14
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[16]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[16]))))
	if aH == aI {
		goto ag
	}
	T = aH - aI
o:
	if T == 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = bF
h:
	U = Fn11293(m, k, x, l1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bH&64 != 0 {
		goto ah
	}
	l = *(*int32)(unsafe.Add(a, uint32(y)+12))
	n = Fn9441(m, l&-8+24)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 644245094401
	aK = n + 16
	if l != 0 {
		goto ai
	}
aj:
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l+aK))) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	goto b
ac:
	aw = v + 16
	ax = 8672826
	if aw == ax {
		goto ak
	}
	L = aw
	N = ax
	ay = 9
al:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[16]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[16]))))
	if az == aA {
		goto am
	}
	P = az - aA
p:
	if P == 0 {
		goto an
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bB != 0 {
		x = aD
		goto h
	}
	w = aD
	goto ad
ak:
	P = 0
	goto p
ao:
	P = 0
	goto p
am:
	O = 1
	aB = ay - O
	if aB != 0 {
		L = L + O
		N = N + O
		ay = aB
		goto al
	}
	goto ao
an:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	by = Fn9500(m, aC+16, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	Fn11522(m, 25636140, b+8)
	a = m.M
	bA = m.ExcPending
	if bA == 0 {
		goto b
	}
a:
	return
ae:
	T = 0
	goto o
ap:
	T = 0
	goto o
ag:
	S = 1
	aJ = aG - S
	if aJ != 0 {
		Q = Q + S
		R = R + S
		aG = aJ
		goto af
	}
	goto ap
ah:
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	goto b
ai:
	base.MemoryCopy(m, aK, y+16, l)
	goto aj
J:
	bK = Fn11774(m, c)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	V = bL
	goto K
L:
	o = 0
	goto l
N:
	o = 0
	goto l
O:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if bQ == 7 {
		aa = o
		goto Q
	}
	goto P
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = Fn11308(m, b3, l1)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	r = b4
	goto n
d:
	b1 = Fn11293(m, aS, p, l1)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	r = b1
	goto n
R:
	if ab != 45 {
		goto d
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if uint32((bV-58)&255) < 246 {
		goto d
	}
	goto S
T:
	aW = 2
	goto U
V:
	aX = ae ^ -1 + q
	aY = ag
	ah = aU + 1
aq:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	aZ = (bW - 48) & 255
	if 9 < uint32(aZ) {
		d = f
		goto c
	}
	ai = aY*10 + aZ
	*(*int32)(unsafe.Add(a, uint32(ad))) = ai
	a0 = 1
	a1 = aX - a0
	if a1 != 0 {
		aX = a1
		aY = ai
		ah = ah + a0
		goto aq
	}
	B = ai
	goto W
X:
	if B-1 < 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0 - B
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	goto b
aa:
	base.MemoryCopy(m, a2, C+16, s)
	goto ab
w:
	aj = e + 17
	g = a4
	ak = 3
	h = a5
ar:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al == 0 {
		E = g
		F = h
		goto e
	}
	if ak == 0 {
		E = g
		F = h
		goto e
	}
	if h != al {
		goto as
	}
at:
	am = 1
	a6 = g + am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if a7 != 0 {
		aj = aj + am
		g = a6
		ak = ak - am
		h = a7
		goto ar
	}
	a8 = a6
	goto x
as:
	b9 = Fn27873(m, h)
	a = m.M
	ca = Fn27873(m, al)
	a = m.M
	if b9 != ca {
		E = g
		F = h
		goto e
	}
	goto at
y:
	a9 = 1
	*(*uint8)(unsafe.Add(a, _consts[28])) = uint8(a9)
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(a9)
	bh = D - 4
	bi = e + 20
	goto D
z:
	an = e + 17
	i = ba
	ao = 3
	j = bb
au:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ap == 0 {
		G = i
		H = j
		goto f
	}
	if ao == 0 {
		G = i
		H = j
		goto f
	}
	if j != ap {
		goto av
	}
aw:
	aq = 1
	bc = i + aq
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bd != 0 {
		an = an + aq
		i = bc
		ao = ao - aq
		j = bd
		goto au
	}
	be = bc
	goto A
av:
	ce = Fn27873(m, j)
	a = m.M
	cf = Fn27873(m, ap)
	a = m.M
	if ce != cf {
		G = i
		H = j
		goto f
	}
	goto aw
B:
	I = ar
ax:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ck)
	bg = I + 1
	if uint32(bg) < uint32(ar+as) {
		I = bg
		goto ax
	}
	goto C
F:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(bl)
	bm = J - 1
	if bm != 4 {
		J = bm
		goto E
	}
	bn = bl
	goto G
I:
	bp = Fn11258(m, l4, u, K)
	a = m.M
	if bp == 0 {
		goto ay
	}
	au = bp
az:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if co != 7 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, _consts[25])) = cp
	goto b
ay:
	bq = Fn28044(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	Fn11260(m, bq, 8, 7154, 1)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = Fn11300(m, l4, u, K, b+8)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	au = cm
	goto az
}
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, u, v, aq, ar, H, as, I, b, at, au, av, J, K, L, aw int32
	var N, ax, O, ay, h, i, w, P, Q, R, x, az, S, aA, aB, T int32
	var aC, n, aD, aE, y, U, d, c, z, o, aF, V, p, e, aG, q int32
	var aH, A, W, r, aI, aJ, X, aK, j, s, B, Y, Z, aa, C, aL int32
	var ab, aM, aN, ac, aO, ad, aP, aQ, D, ae, f, af, k, aR, ag, aS int32
	var l, t, E, ah, ai, aj, F, aT, ak, aU, aV, al, aW, am, aX, aY int32
	var G, an, ao, ap int32
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	u = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = u + 1
	v = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(u) < uint32(v) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = v << 2
	ar = *(*int32)(unsafe.Add(a, uint32(g)+68))
	H = Fn9491(m, ar, v*112)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = H
	I = H
d:
	b = I + u*28
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = -1
	at = 99
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(at)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967295
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	if l0 != 0 {
		goto e
	}
f:
	switch l3 {
	case 0, 3:
		goto g
	default:
	}
h:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(ax)
	if l2 != 0 {
		goto i
	}
	O = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, _consts[29]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+116)) = i + 1
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(w) <= uint32(i) {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)+124))
	T = aB
l:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	n = m.T0[aC].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = T + i<<4
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = n
	if (ay|aE)&64 != 0 {
		goto m
	}
	U = 262
n:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = U
	d = n + 16
	c = *(*int32)(unsafe.Add(a, uint32(n)+12))
	z = 0
	if c == z {
		p = z
		goto b
	}
	o = c
o:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o+(d-1)))))
	if 92 != aF {
		goto p
	}
	p = d + o - 1
b:
	if p == 0 {
		goto q
	}
	e = Fn9490(m, c&-8+24)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if c != 0 {
		goto r
	}
s:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(aH)
	A = p + 1
	W = A + (d ^ -1)
	if W != 0 {
		goto t
	}
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+116))
	*(*int32)(unsafe.Add(a, uint32(j)+116)) = s + 1
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(B) <= uint32(s) {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+124))
	ac = aN
w:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = m.T0[aO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	D = ac + s<<4
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if (aQ|aK)&64 != 0 {
		goto x
	}
	ae = 262
y:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	if l2 == 0 {
		goto z
	}
	f = d + c - A
	af = A
A:
	k = Fn9490(m, f&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	ag = k + 16
	if f != 0 {
		goto B
	}
C:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(f+ag))) = uint8(aS)
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	t = *(*int32)(unsafe.Add(a, uint32(l)+116))
	*(*int32)(unsafe.Add(a, uint32(l)+116)) = t + 1
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(E) <= uint32(t) {
		goto D
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+124))
	al = aV
E:
	aW = *(*int32)(unsafe.Add(a, _consts[33]))
	am = m.T0[aW].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(am)+4))
	G = al + t<<4
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if aY&64 != 0 {
		goto F
	}
	an = 262
G:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	ao = *(*int32)(unsafe.Add(a, _consts[29]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = ap + 4
	return
c:
	aq = *(*int32)(unsafe.Add(a, uint32(g)+68))
	I = aq
	goto d
a:
	return
e:
	J = *(*int32)(unsafe.Add(a, _consts[29]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+44))
	*(*int32)(unsafe.Add(a, uint32(J)+44)) = K + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = 4
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(L)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	goto f
g:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(N)
	goto h
i:
	O = 2048
	goto j
k:
	P = w
	Q = w << 4
H:
	R = Q + 256
	x = P + 16
	if uint32(x) <= uint32(i) {
		P = x
		Q = R
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = x
	az = *(*int32)(unsafe.Add(a, uint32(h)+124))
	S = Fn9491(m, az, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+124)) = S
	T = S
	goto l
m:
	U = 6
	goto n
p:
	V = o - 1
	if V != 0 {
		o = V
		goto o
	}
	p = z
	goto b
q:
	f = c
	af = d
	goto A
r:
	base.MemoryCopy(m, q, d, c)
	goto s
t:
	r = q
I:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aJ)
	X = r + 1
	if uint32(X) < uint32(q+W) {
		r = X
		goto I
	}
	goto u
v:
	Y = B
	Z = B << 4
J:
	aa = Z + 256
	C = Y + 16
	if uint32(C) <= uint32(s) {
		Y = C
		Z = aa
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = C
	aL = *(*int32)(unsafe.Add(a, uint32(j)+124))
	ab = Fn9491(m, aL, aa)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = ab
	ac = ab
	goto w
x:
	ae = 6
	goto y
B:
	base.MemoryCopy(m, ag, af, f)
	goto C
D:
	ah = E
	ai = E << 4
K:
	aj = ai + 256
	F = ah + 16
	if uint32(F) <= uint32(t) {
		ah = F
		ai = aj
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	aT = *(*int32)(unsafe.Add(a, uint32(l)+124))
	ak = Fn9491(m, aT, aj)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = ak
	al = ak
	goto E
F:
	an = 6
	goto G
}
func Fn9952(m *base.Module, l0 int32) int32 {
	a := m.M
	var aI, g, t, x, y, aJ, W, o, X, aK, aL, aM, aN, Y, h, u int32
	var aO, aP, Z, v, aQ, aR, aa, aS, ab, aT, aU, ac, b, i, ad, z int32
	var ae, A, B, aV, af, aW, e, aX, aY, C, D, j, aZ, ag, E, F int32
	var G, ah, ai, aj, H, ak, I, a0, al, am, J, K, an, a1, ao, a2 int32
	var ap, L, aq, N, a3, k, a4, ar, as, O, P, at, a5, au, a6, av int32
	var Q, aw, R, a7, S, ax, ay, a8, a9, l, ba, T, c, U, p, bb int32
	var bc, bd, be, bf, bg, bh, bi, q, bj, bk, bl, bm, bn, d, V, bo int32
	var bp, bq, br, bs, bt, f, az, bu, bv, bw, bx, by, r, aA, bz, aB int32
	var bA, n, aC, bB, aD, bC, w, bD, aE, bE, aF, bF, bG, s, aG, bH int32
	var aH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP int64
	aI = m.G0
	g = aI - 32
	m.G0 = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = x + 16
	aJ = Fn28022(m, y)
	a = m.M
	W = Fn28010(m, y, 92, aJ+1)
	a = m.M
	if W == 0 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = o&-8 + 24
	if t&1 != 0 {
		goto s
	}
	aM = Fn9490(m, X)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 22
	h = aM
t:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	u = h + 16
	if o != 0 {
		goto u
	}
v:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(o+u))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = W - aP - 16
	if Z != 0 {
		goto w
	}
x:
	aS = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = m.T0[aS].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = aU
	b = ab
	i = ab
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	if ac&-256 != 2147483392 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[34]))
	if ad != 0 {
		e = ad
		goto g
	}
	z = 0
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	if ae == z {
		e = z
		goto g
	}
	A = ae
z:
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if B != 0 {
		goto A
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(A)+32))
	if af != 0 {
		A = af
		goto z
	}
	e = z
g:
	if e == 0 {
		goto l
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aX&64 == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	C = 9175389
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	if b == D {
		l = C
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if j == aZ {
		goto E
	}
F:
	if uint32(j) < 2 {
		goto h
	}
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(j+b)+14)))
	if a0 == 24412 {
		l = C
		goto c
	}
	if j == 3 {
		goto G
	}
	k = j
H:
	if 4 <= uint32(k) {
		goto I
	}
	if k == 2 {
		goto J
	}
	S = k
K:
	if uint32(S) < 3 {
		goto h
	}
	ax = S
L:
	ay = ax + b
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(ay)+13)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ay+15))))
	if a8^26972|(a9^115) != 0 {
		goto h
	}
M:
	l = 9175341
c:
	Fn11872(m, 8192, l, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T == 24 {
		goto N
	}
	if T&-2 != 4 {
		goto i
	}
	if t&1 != 0 {
		goto i
	}
	c = b + 16
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if T == 4 {
		goto O
	}
	q = 0
	if U|32 != 102 {
		d = q
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bj|32 != 97 {
		d = q
		goto b
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bk|32 != 108 {
		d = q
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bl|32 != 115 {
		d = q
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if bm|32 != 101 {
		d = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[36]))
	d = bn
b:
	V = d
m:
	if V != 0 {
		goto d
	}
i:
	bo = *(*int32)(unsafe.Add(a, _consts[37]))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bp&1 != 0 {
		goto P
	}
	bs = Fn9465(m)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	f = bs
Q:
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bP
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	az = Fn11291(m, bo, b, g+16)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if az == 0 {
		goto R
	}
	bw = *(*int32)(unsafe.Add(a, uint32(az)))
	s = bw
e:
	if i == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aG&64 != 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = bH - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto f
	}
	if aG&128 != 0 {
		goto S
	}
	Fn9443(m, i)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
f:
	m.G0 = g + 32
	return s
r:
	ac = t
	b = x
	i = 0
	goto y
s:
	aK = Fn9441(m, X)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		Y = 150
		h = aK
		goto t
	}
a:
	return 0
u:
	base.MemoryCopy(m, u, y, o)
	goto v
w:
	v = u
T:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[16]))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aR)
	aa = v + 1
	if uint32(aa) < uint32(u+Z) {
		v = aa
		goto T
	}
	goto x
U:
	aW = *(*int32)(unsafe.Add(a, uint32(B)+104))
	e = aW
	goto g
A:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aV != 1 {
		goto U
	}
	goto B
C:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
	goto D
E:
	ag = 16
	E = 0
	if j == E {
		I = E
		goto n
	}
	F = b + ag
	G = D + ag
	ah = j
V:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == aj {
		goto W
	}
	I = ai - aj
n:
	if I == 0 {
		l = C
		goto c
	}
	goto F
W:
	H = 1
	ak = ah - H
	if ak != 0 {
		F = F + H
		G = G + H
		ah = ak
		goto V
	}
	I = E
	goto n
G:
	al = b + 16
	am = 8483915
	if al == am {
		goto X
	}
	J = al
	K = am
	an = 3
Y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[16]))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[16]))))
	if ao == ap {
		goto Z
	}
	N = ao - ap
o:
	if N == 0 {
		goto aa
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = a3
	goto H
X:
	N = 0
	goto o
ab:
	N = 0
	goto o
Z:
	L = 1
	aq = an - L
	if aq != 0 {
		J = J + L
		K = K + L
		an = aq
		goto Y
	}
	goto ab
aa:
	l = 9175292
	goto c
I:
	a4 = *(*int32)(unsafe.Add(a, uint32(k+b)+12))
	if a4 != 1952803932 {
		ax = k
		goto L
	}
	l = 9175292
	goto c
J:
	ar = b + 16
	as = 8535093
	if ar == as {
		goto ac
	}
	O = ar
	P = as
	at = 2
ad:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[16]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[16]))))
	if au == av {
		goto ae
	}
	R = au - av
p:
	if R == 0 {
		goto M
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = a7
	goto K
ac:
	R = 0
	goto p
af:
	R = 0
	goto p
ae:
	Q = 1
	aw = at - Q
	if aw != 0 {
		O = O + Q
		P = P + Q
		at = aw
		goto ad
	}
	goto af
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn11872(m, 2, 9161683, g)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aA&64 != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = bz - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto j
	}
	if aA&128 != 0 {
		goto ag
	}
	Fn9443(m, r)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n != 0 {
		goto ah
	}
ai:
	w = 0
	if t&1 != 0 {
		s = w
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bD == 0 {
		s = w
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	if aF != 0 {
		s = w
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	s = w
	goto e
N:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bK = *(*int64)(unsafe.Add(a, uint32(b+24)))
	bL = *(*int64)(unsafe.Add(a, uint32(b+32)))
	if bJ^5497013113154920287|(bK^6869199174917640773)|(bL^6872304213117257295) != 0 {
		goto i
	}
	goto d
O:
	p = 0
	switch U - 78 {
	case 0, 32:
		goto aj
	default:
		d = p
		goto b
	case 6, 38:
	}
ak:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bf|32 != 114 {
		d = p
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bg|32 != 117 {
		d = p
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bh|32 != 101 {
		d = p
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, _consts[38]))
	V = bi
	goto m
aj:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bb|32 != 117 {
		goto q
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bc|32 != 108 {
		goto q
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if bd|32 == 108 {
		be = *(*int32)(unsafe.Add(a, _consts[39]))
		V = be
		goto m
	}
q:
	if U != 84 {
		d = p
		goto b
	}
	goto ak
P:
	bq = Fn9441(m, 32)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	f = bq
	goto Q
al:
	Fn9443(m, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto d
R:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bv&1 == 0 {
		goto al
	}
	Fn28045(m, f)
	a = m.M
	goto d
ag:
	Fn28045(m, r)
	a = m.M
	goto j
ah:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aC&64 != 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = bB - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto k
	}
	if aC&128 != 0 {
		goto am
	}
	Fn9443(m, n)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto ai
am:
	Fn28045(m, n)
	a = m.M
	goto k
S:
	Fn28045(m, i)
	a = m.M
	goto f
}
func Fn10106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, Z, b, q, w, x, y, z, A, B, i, r, e, n, p, aa int32
	var ab, ac, ad, ae, C, af, D, ag, s, ah, ai, aj, ak, al, E, am int32
	var t, an, ao, ap, aq, ar, as, at, au, h, g, j, av, k, aw, F int32
	var G, ax, H, I, ay, az, aA, J, c, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, K, aO, L, aP, N, aQ, O, aR, aS, aT int32
	var f, l, aU, P, Q, aV, R, S, aW, aX, aY, T, d, aZ, a0, a1 int32
	var a2, a3, a4, a5, U, a6, V, a7, W, a8, u, X, Y, a9, ba, bb int32
	var o int32
	var bc, bd, be, bf, bg int64
	_, _, _ = aE, aK, a2
	v = 0
	Z = m.G0
	b = Z - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == v {
		goto p
	}
	w = 1
	if q&w == 0 {
		goto q
	}
	x = q & -2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		o = w
		goto e
	}
	z = x + 8
	A = z
	B = z + y<<2
r:
	i = 0
	r = A
s:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if int32(uint32(n)>>(uint(p)%32))&1 != 0 {
		goto l
	}
	if n&29360128 == 0 {
		goto m
	}
	if p != 8 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	bc = *(*int64)(unsafe.Add(a, uint32(e+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bc
	ad = Fn10073(m, aa, b+8, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto l
	}
	if l2 == 0 {
		goto n
	}
d:
	aT = m.G0
	f = aT - 32
	m.G0 = f
	bf = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = bf
	l = Fn9856(m, f+16)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto t
	}
	R = l1
	S = P
u:
	switch S&255 - 2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	case 4:
		goto z
	case 5:
		goto A
	case 6:
		goto B
	case 7:
		goto C
	case 8, 9, 13, 15:
		goto D
	case 10:
		goto E
	case 11:
		goto F
	case 12:
		goto G
	case 14:
		goto H
	case 16:
		goto I
	case 17:
		goto J
	default:
		T = 8710982
	}
K:
	d = T
b:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a2 = Fn9858(m, a1, f+28, f+24, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	Fn11880(m, 9036459, f)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if U&64 != 0 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	V = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto f
	}
	if U&128 != 0 {
		goto L
	}
	Fn9443(m, l)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
f:
	W = 32
	m.G0 = f + W
	Fn11805(m, b+W)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
M:
	o = 0
e:
	m.G0 = b + 48
	return o
p:
	o = 1
	goto e
q:
	A = l0 + 24
	B = l0 + 28
	goto r
N:
	Y = 1
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if a9 == 0 {
		o = Y
		goto e
	}
	Fn11805(m, l1)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bb
	bg = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bg
	o = Y
	goto e
g:
	X = r + 4
	if uint32(X) < uint32(B) {
		i = u
		r = X
		goto s
	}
	goto N
h:
	h = m.G0
	g = h + -64
	m.G0 = g
	bd = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = bd
	j = Fn9856(m, h+-16)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = be
	k = Fn9856(m, h+-24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if F == 10 {
		goto O
	}
	H = l1
	I = F
P:
	switch I&255 - 2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	case 7:
		goto X
	case 8, 9, 13, 15:
		goto Y
	case 10:
		goto Z
	case 11:
		goto aa
	case 12:
		goto ab
	case 14:
		goto ac
	case 16:
		goto ad
	case 17:
		goto ae
	default:
		J = 8710982
	}
af:
	c = J
c:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aE = Fn9858(m, aD, h+-4, h+-8, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)+56))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aK = Fn9858(m, aJ, h+-4, h+-8, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aI
	*(*int32)(unsafe.Add(a, uint32(h+-40))) = k
	aM = *(*int32)(unsafe.Add(a, uint32(g)+56))
	*(*int32)(unsafe.Add(a, uint32(h+-44))) = aM
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	Fn11880(m, 8668795, g)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if K&64 != 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	L = aO - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto i
	}
	if K&128 != 0 {
		goto ag
	}
	Fn9443(m, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N&64 != 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto j
	}
	if N&128 != 0 {
		goto ah
	}
	Fn9443(m, k)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
j:
	m.G0 = g - -64
	Fn11805(m, b+32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto M
ai:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if al == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if E&65280 != 0 {
		goto aj
	}
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ap = Fn10065(m, ao, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto al
	}
	as = Fn11691(m, b+32, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if as != 0 {
		u = i
		goto g
	}
	goto h
o:
	u = e
	goto g
k:
	if i != 0 {
		goto ai
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	if D&65280 != 0 {
		goto am
	}
an:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aj = Fn10065(m, ai, b+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto d
	}
	goto o
ao:
	if n&32 == 0 {
		goto d
	}
	if p != 4 {
		goto d
	}
	goto k
l:
	if i == 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if af == 0 {
		u = i
		goto g
	}
	goto h
n:
	if n&112 != 0 {
		goto k
	}
	C = 12
	if n&C == C {
		goto k
	}
	goto d
m:
	if l2 != 0 {
		goto ao
	}
	if p == 1 {
		goto d
	}
	goto n
a:
	return 0
am:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	goto an
aj:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	goto ak
al:
	Fn11805(m, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto d
ad:
	J = 8705109
	goto af
R:
	c = 8780740
	goto c
Q:
	c = 8800673
	goto c
Y:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	c = 8493992
	goto c
ac:
	c = 8896023
	goto c
ab:
	c = 8891287
	goto c
V:
	c = 8414685
	goto c
aa:
	c = 8839066
	goto c
Z:
	c = 8839331
	goto c
X:
	c = 8869551
	goto c
U:
	c = 8758555
	goto c
T:
	c = 8494133
	goto c
S:
	c = 8459864
	goto c
W:
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	c = aA + 16
	goto c
O:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	H = G + 8
	I = ax
	goto P
ag:
	Fn28045(m, j)
	a = m.M
	goto i
ah:
	Fn28045(m, k)
	a = m.M
	goto j
I:
	T = 8705109
	goto K
w:
	d = 8780740
	goto b
v:
	d = 8800673
	goto b
D:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d = 8493992
	goto b
H:
	d = 8896023
	goto b
G:
	d = 8891287
	goto b
A:
	d = 8414685
	goto b
F:
	d = 8839066
	goto b
E:
	d = 8839331
	goto b
C:
	d = 8869551
	goto b
z:
	d = 8758555
	goto b
y:
	d = 8494133
	goto b
x:
	d = 8459864
	goto b
B:
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	d = aY + 16
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = aV
	goto u
L:
	Fn28045(m, l)
	a = m.M
	goto f
}
func Fn10296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, e, ae, o, B, C, af, j, l, D, E, F, G, b, p, H int32
	var ag, ah, ai, aj, q, ak, I, al, J, am, an, f, ao, K, L, ap int32
	var N, aq, ar, as, r, at, O, au, P, av, aw, ax, Q, ay, R, az int32
	var aA, aB, aC, s, aD, S, aE, T, aF, aG, aH, aI, g, aJ, aK, aL int32
	var aM, aN, U, aO, aP, c, h, aQ, V, aR, aS, aT, aU, t, aV, d int32
	var aW, aX, u, aY, aZ, v, a0, a1, a2, a3, a4, W, a5, w, a6, k int32
	var a7, n, a8, x, a9, ba, y, X, bb, i, bc, Y, bd, be, bf, bg int32
	var z, bh, Z, bi, aa, bj, bk, bl, bm, bn, A, bo, ab, bp, ac, bq int32
	var br, bs int32
	var bt int64
	ad = m.G0
	e = ad - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = l0 + ae
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if B == 12 {
		goto m
	}
	j = o
	l = B
n:
	D = l & 255
	if D == 7 {
		goto o
	}
	if D == 10 {
		goto p
	}
	b = j
	p = l
q:
	H = p & 255
	if H != 8 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if ap == K {
		goto s
	}
	N = 0
t:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10293(m, f, L+N, l0+aq, l1, l0)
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
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	P = au - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P != 0 {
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
	Q = ax - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto b
	}
	Fn11600(m, f)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
b:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bn
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bo == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	bp = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bp - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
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
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bs + 56
m:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	j = C
	l = af
	goto n
d:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if bh == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bi - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11804(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
h:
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
		goto u
	}
	V = Fn11286(m, h)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if aS&64 != 0 {
		t = V
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aT - 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	t = aU
i:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10295(m, t, aV, l0)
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
		goto j
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aZ == 10 {
		goto v
	}
	w = d
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a6
	k = w
j:
	bt = *(*int64)(unsafe.Add(a, uint32(u)))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(k))) = bt
	n = k
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a8 == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + ba
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if X&65280 == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
k:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = bc - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y == 0 {
		goto y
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
o:
	c = j
	goto c
p:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto c
	}
	b = F
	p = G
	goto q
z:
	if uint32(p&255) <= 2 {
		goto A
	}
	Fn10294(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto d
r:
	if H != 6 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, ag, l0+ah, l1, l0)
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
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	J = al - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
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
s:
	N = 16
	goto t
A:
	if l&255 != 10 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	az = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if az == 0 {
		goto e
	}
	aA = Fn10102(m, R)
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
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aE - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto l
	}
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
l:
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
	U = aN - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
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
u:
	t = h
	goto i
v:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if a0 != 0 {
		goto B
	}
	W = v + 8
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if a5 == 0 {
		k = W
		goto j
	}
	w = W
	goto w
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a3 = Fn10107(m, d, u, 2, int32(uint32(a2)>>31), e+12)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	n = a3
	goto x
y:
	Fn11804(m, i)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, f, aa, q, C, D, ab, k, o, E, F, G, H, b, r, I int32
	var ac, ad, ae, g, af, ag, J, s, ah, ai, aj, t, ak, al, K, am int32
	var L, an, ao, ap, aq, ar, h, as, at, au, av, aw, N, ax, ay, c int32
	var i, az, O, aA, aB, aC, aD, u, aE, d, aF, P, Q, aG, aH, l int32
	var aI, aJ, v, aK, aL, aM, aN, aO, R, aP, w, aQ, e, aR, aS, p int32
	var x, aT, S, aU, n, aV, y, aW, aX, z, T, aY, j, aZ, U, a0 int32
	var a1, a2, a3, a4, a5, A, a6, V, a7, W, a8, a9, ba, B, bb, X int32
	var bc, Y, bd, be, bf int32
	Z = m.G0
	f = Z - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + aa
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if C == 12 {
		goto m
	}
	k = q
	o = C
n:
	E = o & 255
	if E == 7 {
		goto o
	}
	if E == 10 {
		goto p
	}
	b = k
	r = o
q:
	I = r & 255
	if I != 8 {
		goto r
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + J
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch ah {
	case 0:
		goto s
	default:
		t = s
	case 10:
		goto t
	}
f:
	Fn10293(m, g, l0+ag, t, l1, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	K = al - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
b:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if a6 == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	if W != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = l0 + ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+9)))
	if bb == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = bc - 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if Y != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn11804(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
h:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bf + 56
m:
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	k = D
	o = ab
	goto n
d:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a3 == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a4)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(az) < 2 {
		goto u
	}
	O = Fn11286(m, i)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		u = O
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC - 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aD
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, u, l0+aE, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = l0 + P
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aG == 0 {
		goto v
	}
	l = Q
w:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aI == 0 {
		e = d
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aJ == 10 {
		goto x
	}
	w = d
y:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aQ
	e = w
j:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aR == 10 {
		goto z
	}
	p = l
A:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	aT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if S&65280 == 0 {
		n = e
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aU + 1
	n = e
k:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aV == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + aX
	T = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if T&65280 == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aY + 1
l:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	U = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U == 0 {
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a1&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
o:
	c = k
	goto c
p:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = F + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if H == 7 {
		c = G
		goto c
	}
	b = G
	r = H
	goto q
C:
	if uint32(r&255) <= 2 {
		goto D
	}
	Fn10294(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
r:
	if I != 6 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+ac, l0+ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		goto b
	}
a:
	return 0
t:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	t = aj + 8
	goto f
s:
	Fn10105(m, J, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	t = 25638056
	goto f
D:
	if o&255 != 10 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if an == 0 {
		goto e
	}
	ao = Fn10102(m, L)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto e
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq&6 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if at != 2 {
		c = b
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	N = aw - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		c = b
		goto c
	}
	Fn11322(m, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto d
u:
	u = i
	goto i
v:
	Fn10105(m, P, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	l = 25638056
	goto w
x:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aK != 0 {
		goto E
	}
	R = v + 8
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aP == 0 {
		e = R
		goto j
	}
	w = R
	goto y
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aN = Fn10107(m, d, l, 8, int32(uint32(aM)>>31), f+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	n = aN
	goto k
z:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	p = aS + 8
	goto A
B:
	Fn11804(m, j)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, f, ab, q, B, C, ac, k, o, D, E, F, G, b, r, H int32
	var ad, ae, af, g, ag, ah, I, ai, aj, J, K, s, ak, al, am, t int32
	var an, ao, L, ap, N, aq, ar, as, O, at, au, av, aw, h, ax, ay int32
	var az, aA, aB, P, aC, aD, Q, aE, aF, c, i, aG, R, aH, aI, aJ int32
	var aK, u, aL, d, aM, S, T, aN, aO, l, aP, aQ, v, aR, aS, aT int32
	var aU, aV, U, aW, w, aX, e, aY, aZ, p, x, a0, V, a1, n, a2 int32
	var y, a3, a4, z, W, a5, j, a6, X, a7, a8, a9, ba, bb, bc, A int32
	var bd, Y, be, Z, bf, bg, bh int32
	aa = m.G0
	f = aa - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = l0 + ab
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if B == 12 {
		goto l
	}
	k = q
	o = B
m:
	D = o & 255
	if D == 7 {
		goto n
	}
	if D == 10 {
		goto o
	}
	b = k
	r = o
p:
	H = r & 255
	if H != 8 {
		goto q
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = l0 + ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if ai == 0 {
		goto r
	}
	J = I
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + K
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch ak {
	case 0:
		goto t
	default:
		t = s
	case 10:
		goto u
	}
f:
	Fn10293(m, g, J, t, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	L = ao - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = l0 + bc
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	if bd == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = be - 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z
	if Z != 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn11804(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
g:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return bh + 56
l:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	k = C
	o = ac
	goto m
c:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aG) < 2 {
		goto v
	}
	R = Fn11286(m, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aI&64 != 0 {
		u = R
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ - 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	u = aK
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10299(m, u, l0+aL, l0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if aN == 0 {
		goto w
	}
	l = T
x:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aP == 0 {
		e = d
		goto i
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ == 10 {
		goto y
	}
	w = d
z:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aX
	e = w
i:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aY == 10 {
		goto A
	}
	p = l
B:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if V&65280 == 0 {
		n = e
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = a1 + 1
	n = e
j:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a2 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = l0 + a4
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if W&65280 == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = a5 + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	X = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if a8&-1008 != 0 {
		goto b
	}
	Fn11215(m, j)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
n:
	c = k
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	F = E + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if G == 7 {
		c = F
		goto d
	}
	b = F
	r = G
	goto p
D:
	if uint32(r&255) <= 2 {
		goto E
	}
	Fn10294(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+Q)+8)))
	if aE != 0 {
		goto c
	}
	Fn10105(m, Q, l0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto c
q:
	if H != 6 {
		goto D
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10292(m, b, l0+ad, l0+ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		goto b
	}
a:
	return 0
r:
	Fn10101(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = 25638056
	goto s
u:
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	t = am + 8
	goto f
t:
	Fn10105(m, K, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	t = 25638056
	goto f
E:
	if o&255 != 10 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	aq = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aq == 0 {
		goto e
	}
	ar = Fn10102(m, N)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0+O)+8)))
	if at == 0 {
		goto F
	}
G:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if av&6 == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aw)+8)) = 0
	goto b
e:
	h = Fn11261(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ay != 2 {
		c = b
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	P = aB - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		c = b
		goto d
	}
	Fn11322(m, h)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
F:
	Fn10105(m, O, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
v:
	u = i
	goto h
w:
	Fn10105(m, S, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	l = 25638056
	goto x
y:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if aR != 0 {
		goto H
	}
	U = v + 8
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if aW == 0 {
		e = U
		goto i
	}
	w = U
	goto z
H:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = Fn10107(m, d, l, 8, int32(uint32(aT)>>31), f+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	n = aU
	goto j
A:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	p = aZ + 8
	goto B
C:
	Fn11804(m, j)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, au, e, S, T, av, aw, b, c, U, ax, ay, p, az, q, aA int32
	var aB, h, aC, w, aD, aE, d, x, aF, aG, aH, aI, i, V, aJ, W int32
	var aK, y, z, X, aL, Y, A, Z, r, s, aM, aa, aN, aO, ab, B int32
	var ac, C, t, ad, aP, aQ, aR, ae, af, aS, aT, D, ag, aU, j, aV int32
	var aW, aX, aY, E, aZ, a0, F, ah, a1, G, a2, ai, a3, a4, H, aj int32
	var I, a5, a6, a7, f, a8, a9, J, ba, bb, bc, bd, be, ak, bf, K int32
	var bg, g, bh, bi, u, L, bj, al, bk, n, bl, N, bm, bn, O, am int32
	var bo, k, bp, bq, br, bs, an, bt, bu, bv, bw, bx, by, P, bz, o int32
	var ao, ap, aq, bA, Q, ar, bB, v, bC, as, bD, l, bE, at, bF, bG int32
	var bH, bI int32
	var bJ int64
	_, _ = aH, aW
	R = 0
	au = m.G0
	e = au - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	T = l0 + S
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+8)))
	if av == R {
		goto n
	}
	b = T
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = ax + ay
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if U != az {
		k = c
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 16 <= q {
		goto p
	}
	if q < 0 {
		goto q
	}
	if q&4 == 0 {
		k = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if a2&33554431 != 0 {
		goto r
	}
	ai = 0
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	H = ai
	aj = a3
t:
	I = c + aj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if a5 == 0 {
		k = c
		goto c
	}
	if H == 0 {
		f = I
		goto f
	}
	a6 = Fn10323(m, H, I, b, e+12, 0, l0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	P = a6
u:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bz == 0 {
		goto b
	}
	if P == 0 {
		goto b
	}
	o = P
v:
	ao = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ao&65280 == 0 {
		v = o
		goto g
	}
	if ao&255 == 10 {
		goto w
	}
	Q = o
x:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	bB = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bB + 1
	v = Q
g:
	bJ = *(*int64)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = l0 + bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(as))) = bJ
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	at = bE - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bG&-1008 != 0 {
		goto d
	}
	Fn11215(m, l)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
d:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return bI + 56
n:
	Fn10105(m, S, l0)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		b = 25638056
		goto o
	}
a:
	return 0
c:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if br == 10 {
		goto z
	}
	an = b
A:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, bq, an, bt+bu)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	P = bx
	goto u
f:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 == 0 {
		g = f
		goto h
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a9 == 10 {
		goto B
	}
	K = f
C:
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bg
	g = K
h:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bh == 10 {
		goto D
	}
	u = b
E:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	al = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if al&65280 == 0 {
		n = g
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bk + 1
	n = g
i:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bl == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	bm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = l0 + bn
	am = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	if am&65280 == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	goto b
p:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	H = aA
	aj = q
	goto t
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a4 == 0 {
		goto b
	}
	o = 25638056
	goto v
q:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(aC) {
		goto G
	}
	d = c
	x = U
H:
	aF = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if aF != 0 {
		goto j
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aG&128 == 0 {
		goto j
	}
	aH = Fn11542(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto I
	}
J:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ad)+204))
	if aP != 0 {
		k = d
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+17)))
	if aQ&128 == 0 {
		k = d
		goto c
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aR == 10 {
		goto K
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aT == 0 {
		j = b
		goto k
	}
	D = b
L:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aU + 1
	j = D
k:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aW = Fn11292(m, aV, h, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + a0
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	if ah&65280 == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
	goto b
G:
	w = Fn11500(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if w == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	d = w
	x = aE
	goto H
I:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(V) {
		goto M
	}
	y = i
N:
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(z+(X|aL)<<2)))
	if Y == -1 {
		goto O
	}
	A = Y + z
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == h {
		C = A
		goto l
	}
	r = A
	s = Z
P:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aM != X {
		goto e
	}
	if s == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aa != aN {
		goto e
	}
	aO = Fn28009(m, s+16, h+16, aa)
	a = m.M
	if aO == 0 {
		C = r
		goto l
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ab == -1 {
		goto Q
	}
	B = ab + z
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac != h {
		r = B
		s = ac
		goto P
	}
	C = B
l:
	t = C
m:
	if t != 0 {
		f = t
		goto f
	}
	goto J
M:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aJ&64 == 0 {
		goto R
	}
S:
	W = Fn11286(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W
	y = W
	goto N
R:
	*(*int32)(unsafe.Add(a, uint32(i))) = V - 1
	goto S
O:
	t = 0
	goto m
Q:
	t = 0
	goto m
K:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	af = ae + 8
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+17)))
	if aS != 0 {
		D = af
		goto L
	}
	j = af
	goto k
r:
	ai = G
	goto s
B:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	ba = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if ba != 0 {
		goto T
	}
	ak = J + 8
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(J)+17)))
	if bf == 0 {
		g = ak
		goto h
	}
	K = ak
	goto C
T:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bd = Fn10107(m, f, b, 8, int32(uint32(bc)>>31), e+12)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	n = bd
	goto i
D:
	bi = *(*int32)(unsafe.Add(a, uint32(b)))
	u = bi + 8
	goto E
z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bs + 8
	goto A
w:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	aq = ap + 8
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+17)))
	if bA == 0 {
		v = aq
		goto g
	}
	Q = aq
	goto x
y:
	Fn11804(m, l)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, J, K, b, L, N, O, P, Q, R, S, T, U, V, W int32
	var g, X, Y, Z, aa, h, i, ab, ac, j, p, ad, ae, af, ag, ah int32
	var ai, q, aj, ak, al, r, am, s, an, ao, ap, t, k, aq, l, ar int32
	var as, c, u, at, au, av, aw, v, ax, ay, az, w, aA, f, aB, x int32
	var e, aC, aD, y, z, aE, aF, aG, aH, aI, d, A, aJ, B, C, aK int32
	var aL, aM, D, aN, aO, aP, aQ, aR, aS, aT, aU, n, aV, E, F, aW int32
	var aX, aY, G, o, aZ int32
	var a0 int64
	_, _, _ = aI, aK, aO
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = Fn10552(m, J, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N != 0 {
		goto l
	}
	switch b + 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if X != 62 {
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	if Y != 1 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[40]))
	if Z != 7408 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aa == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = l0 + ac
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j))) = i
	if p&65280 == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
f:
	Fn11626(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	o = l1 + 28
g:
	aZ = m.G0
	m.G0 = aZ + 32
	return o
k:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	o = G
	goto g
e:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = aY
	goto h
l:
	if uint32(b-1) <= 4294967293 {
		goto o
	}
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Q&6 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+R)+8)) = 0
	goto e
o:
	Fn11621(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if U == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+V)+8)) = 2
	goto b
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 3
	goto b
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah != 0 {
		goto q
	}
	q = 0
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = al + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = am & 776
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 1 {
		goto s
	}
	t = r
t:
	k = t << 4
	aq = *(*int32)(unsafe.Add(a, _consts[41]))
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aq-l) < uint32(k) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = l + k
	c = l
	u = s | 1114112
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if at&16 != 0 {
		goto w
	}
	av = Fn10057(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	v = av
x:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay != 0 {
		goto y
	}
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if w != 0 {
		e = w
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = Fn9490(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		e = f
		goto i
	}
	base.MemoryFill(m, f, int32(0), x)
	e = f
i:
	if e&1 != 0 {
		goto A
	}
	y = e
B:
	*(*int32)(unsafe.Add(a, _consts[11])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	z = *(*int32)(unsafe.Add(a, _consts[40]))
	if z == 7408 {
		goto C
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aF | 131072
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if aH&4 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = c
d:
	Fn11626(m, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn11621(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn9488(m, b)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	if aU == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if aV != 149 {
		goto E
	}
	F = n
F:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aW&6 == 0 {
		G = F
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aX)+8)) = 0
	goto e
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + ai
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = ap + r
	goto t
u:
	ar = Fn10060(m, k)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = ar
	u = s | 1376256
	goto v
w:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = au
	goto x
y:
	Fn10058(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto z
A:
	aC = *(*int32)(unsafe.Add(a, _consts[24]))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+e)))
	y = aD
	goto B
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	o = aE | 1
	goto g
D:
	aI = 25638368
	d = *(*int32)(unsafe.Add(a, _consts[43]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, _consts[43])) = A
	a0 = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, _consts[42])) = a0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = aJ - d
	if B == 16384 {
		goto G
	}
	D = *(*int32)(unsafe.Add(a, _consts[44]))
	if 31 < uint32(D) {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, _consts[45]))
	if B != aN {
		goto j
	}
	aO = 25639492
	aP = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	*(*int32)(unsafe.Add(a, _consts[44])) = D + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = d
	goto d
G:
	C = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(C) <= 31 {
		goto H
	}
	Fn9443(m, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
H:
	aK = 25639500
	aL = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aL
	*(*int32)(unsafe.Add(a, _consts[47])) = C + 1
	*(*int32)(unsafe.Add(a, _consts[48])) = d
	goto d
j:
	Fn9443(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
E:
	*(*int32)(unsafe.Add(a, _consts[49])) = n
	E = 25638744
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	F = E
	goto F
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aA, c, aB, b, A, W, X, B, n, o, aC, aD, aE, aF, aG, f int32
	var Y, aH, aI, j, Z, aJ, h, C, r, aK, D, E, k, aa, F, ab int32
	var G, ac, H, ad, ae, af, I, aL, ag, J, ah, ai, s, aM, i, aN int32
	var aO, aP, aQ, aR, K, l, aS, aT, aU, aV, g, aW, aX, aY, aZ, aj int32
	var L, a0, a1, d, a2, a3, a4, a5, ak, N, a6, O, a7, a8, t, P int32
	var a9, ba, bb, u, bc, bd, be, p, bf, al, bg, bh, bi, am, bj, bk int32
	var bl, an, bm, e, ao, bn, bo, Q, R, bp, ap, S, aq, v, w, bq int32
	var ar, br, bs, as, T, at, U, x, au, y, bt, bu, bv, av, bw, aw int32
	var bx, ax, ay, z, by, bz, az, V, q int32
	var bA int64
	_, _ = aT, bn
	aA = m.G0
	c = aA - 48
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	b = l4 + aB
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if A != 7 {
		goto v
	}
	n = l0
w:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(aC) < 2 {
		goto k
	}
	aD = Fn11286(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aF&64 != 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aG - 1
k:
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if l1 == 0 {
		goto x
	}
	j = l1
y:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if Z != 4 {
		goto z
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aJ
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bt&4 != 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+(bx|y)<<2)))
	if ax != -1 {
		goto B
	}
m:
	V = 0
C:
	if V != 0 {
		q = V
		goto e
	}
f:
	q = 25638056
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = q
b:
	m.G0 = c + 48
	return
d:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == 0 {
		goto D
	}
	Q = ao
E:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(R+(bp|Q)<<2)))
	if ap == -1 {
		goto F
	}
	S = ap + R
	aq = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aq == e {
		U = S
		goto n
	}
	v = S
	w = aq
G:
	bq = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bq != Q {
		goto g
	}
	if w == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != br {
		goto g
	}
	bs = Fn28009(m, w+16, e+16, ar)
	a = m.M
	if bs == 0 {
		U = v
		goto n
	}
g:
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if as == -1 {
		goto H
	}
	T = as + R
	at = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if at != e {
		v = T
		w = at
		goto G
	}
	U = T
n:
	x = U
o:
	if x != 0 {
		goto I
	}
	au = 25638056
J:
	q = au
	goto e
K:
	an = 0
	Fn11878(m, an, 8840908, an)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
h:
	if l1 == 0 {
		goto p
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if bk != 0 {
		goto p
	}
	Fn10101(m, l4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
q:
	if l != 8 {
		goto L
	}
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aW + 1
	if l1 == 0 {
		goto r
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aX != 0 {
		goto r
	}
	Fn10101(m, l4)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	L = 25638056
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	d = m.T0[a1].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, L, 5, b)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if d == 25638056 {
		goto M
	}
	if d == 0 {
		goto t
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch ak {
	case 0:
		goto t
	default:
	case 10:
		goto N
	}
	if d == b {
		t = d
		P = ak
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if O&65280 == 0 {
		t = b
		P = O
		goto u
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a7 + 1
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	t = b
	P = a8
u:
	if P&255 == 8 {
		p = t
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	Fn11872(m, 8, 8492828, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	p = t
i:
	if p == b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = p
j:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	al = bf - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto b
	}
	Fn11600(m, g)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
O:
	if uint32(B) < 3 {
		goto h
	}
	K = X
	l = B
	goto q
v:
	if A != 10 {
		K = l0
		l = A
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = W + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if B != 7 {
		goto O
	}
	n = X
	goto w
a:
	return
x:
	Y = Fn11308(m, f, 25638056)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if Y != 0 {
		q = Y
		goto e
	}
	Fn10094(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
P:
	aO = Fn10097(m, f, j, c+32, l4)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	switch aO - 4 {
	case 0:
		goto Q
	default:
		goto f
	case 2:
		goto R
	}
S:
	goto P
T:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	j = aN + 8
	goto y
U:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	C = int32(*(*int8)(unsafe.Add(a, uint32(h)+16)))
	if 57 < C {
		e = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C <= 47 {
		goto V
	}
W:
	D = h + 16
	E = c + 44
	k = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	F = base.B2i32(aa == 45)
	ab = D + F
	G = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	if base.B2i32(G == 48)&base.B2i32(2 <= uint32(r)) != 0 {
		i = k
		goto c
	}
	ac = r - F
	if 10 < ac {
		i = k
		goto c
	}
	if base.B2i32(ac == 10)&base.B2i32(51 <= G) != 0 {
		i = k
		goto c
	}
	H = G - 48
	*(*int32)(unsafe.Add(a, uint32(E))) = H
	if aa == 45 {
		goto X
	}
	ad = 1
Y:
	if r != ad {
		goto Z
	}
	s = H
aa:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aM == 45 {
		goto ab
	}
	if s < 0 {
		i = k
		goto c
	}
ac:
	i = 1
c:
	if i != 0 {
		goto l
	}
	e = h
	goto d
z:
	switch Z - 6 {
	case 0:
		goto U
	default:
		goto S
	case 4:
		goto T
	}
V:
	if C != 45 {
		e = h
		goto d
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if uint32((aK-58)&255) < 246 {
		e = h
		goto d
	}
	goto W
X:
	ad = 2
	goto Y
Z:
	ae = F ^ -1 + r
	af = H
	I = ab + 1
ad:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ag = (aL - 48) & 255
	if 9 < uint32(ag) {
		i = k
		goto c
	}
	J = af*10 + ag
	*(*int32)(unsafe.Add(a, uint32(E))) = J
	ah = 1
	ai = ae - ah
	if ai != 0 {
		ae = ai
		af = J
		I = I + ah
		goto ad
	}
	s = J
	goto aa
ab:
	if s-1 < 0 {
		i = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = 0 - s
	goto ac
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	goto l
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e = aQ
	goto d
ae:
	if 2 < uint32(l) {
		goto K
	}
	if l != 0 {
		goto af
	}
	Fn10099(m, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	am = bi
ag:
	if am&255 != 2 {
		goto h
	}
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto h
L:
	if l != 6 {
		goto ae
	}
	if l1 == 0 {
		goto ah
	}
	aT = Fn11181(m, l1, 5, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn10081(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
ah:
	Fn10303(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto ai
r:
	if l2 != 1 {
		L = l1
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aZ == 1 {
		goto aj
	}
	aj = 0
ak:
	L = l1 + aj
	goto s
aj:
	aj = 16
	goto ak
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	Fn11872(m, 8, 8492828, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto j
N:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if bc != 1 {
		p = d
		goto i
	}
	bA = *(*int64)(unsafe.Add(a, uint32(u)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bA
	Fn9486(m, u)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	p = d
	goto i
af:
	am = l
	goto ag
D:
	bn = Fn11774(m, e)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = bo
	goto E
F:
	x = 0
	goto o
H:
	x = 0
	goto o
I:
	au = x
	goto J
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(bu) <= uint32(y) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	av = bv + y<<4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+8)))
	if bw != 0 {
		q = av
		goto e
	}
	goto f
B:
	ay = ax
al:
	z = ay + aw
	by = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if by != y {
		goto am
	}
	bz = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if bz == 0 {
		V = z
		goto C
	}
am:
	az = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if az != -1 {
		ay = az
		goto al
	}
	goto m
	goto m
}
func Fn10801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aP, n, aQ, y, p, aR, b, i, V, d, z, q, aS, A, B, j int32
	var W, C, X, D, Y, E, Z, aa, ab, F, aT, ac, G, ad, ae, r int32
	var aU, h, s, af, aV, aW, aX, ag, aY, ah, aZ, ai, aj, t, a0, a1 int32
	var ak, H, I, al, a2, a3, J, K, a4, am, L, an, u, v, a5, ao int32
	var a6, a7, ap, N, aq, O, P, o, ar, a8, a9, ba, as, bb, at, bc int32
	var au, av, w, bd, be, aw, Q, R, bf, bg, bh, bi, g, ax, bj, S int32
	var ay, bk, bl, k, az, bm, aA, bn, bo, aB, aC, bp, bq, br, aD, aE int32
	var bs, e, aF, bt, bu, aG, aH, T, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, f, bF, bG, bH, bI, bJ, bK, l, bL, bM, aI, bN, aJ, bO int32
	var bP, aK, aL, bQ, bR, bS, aM, aN, bT, x, bU, bV, c int32
	var U, bW, aO float64
	_, _, _, _, _ = a2, bn, bq, bO, bR
	aP = m.G0
	n = aP - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = l0 + aQ
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aR == 7 {
		goto t
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bG&1 == 0 {
		goto u
	}
	bJ = Fn10799(m, p, y, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto c
	}
	l = bJ
h:
	bL = *(*int32)(unsafe.Add(a, _consts[2]))
	if bL == 0 {
		goto v
	}
w:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = bM
a:
	m.G0 = n + 16
	return c
e:
	bU = Fn10127(m, l0, x)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto c
	}
	c = bU
	goto a
v:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aI != 18 {
		goto x
	}
	if l != 0 {
		goto y
	}
	bO = 25493620
	bP = *(*int32)(unsafe.Add(a, _consts[50]))
	aK = bP - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aK == 0 {
		goto z
	}
A:
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bQ == 1 {
		x = aL
		goto e
	}
	c = aL
	goto a
t:
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	i = y
B:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if V != 6 {
		goto C
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	z = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < z {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z <= 47 {
		goto D
	}
E:
	A = d + 16
	B = n + 12
	j = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = base.B2i32(W == 45)
	X = A + C
	D = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	if base.B2i32(D == 48)&base.B2i32(2 <= uint32(q)) != 0 {
		h = j
		goto d
	}
	Y = q - C
	if 10 < Y {
		h = j
		goto d
	}
	if base.B2i32(Y == 10)&base.B2i32(51 <= D) != 0 {
		h = j
		goto d
	}
	E = D - 48
	*(*int32)(unsafe.Add(a, uint32(B))) = E
	if W == 45 {
		goto F
	}
	Z = 1
G:
	if q != Z {
		goto H
	}
	r = E
I:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aU == 45 {
		goto J
	}
	if r < 0 {
		h = j
		goto d
	}
K:
	h = 1
d:
	if h == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(n)+12))
	af = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aV&4 != 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+(aZ|s)<<2)))
	if ai == -1 {
		H = af
		goto i
	}
	aj = ai
M:
	t = aj + ah
	a0 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if a0 != s {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if a1 != 0 {
		goto n
	}
	I = t
o:
	g = I
j:
	ax = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if bj&ax == 0 {
		goto N
	}
	if g == 0 {
		l = ax
		goto h
	}
	e = g
O:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aF != 10 {
		goto P
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	e = bF + 8
	goto O
Q:
	bg = Fn10797(m, b, i, l0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	if bi != 0 {
		goto w
	}
	g = bg
	goto j
R:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	i = bf + 8
	goto B
S:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	ar = 0
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a8&4 != 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at+(bc|o)<<2)))
	if au == -1 {
		Q = ar
		goto k
	}
	av = au
U:
	w = av + at
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != o {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if be != 0 {
		goto p
	}
	R = w
q:
	g = R
	goto j
C:
	switch V - 4 {
	case 0:
		goto S
	default:
		goto Q
	case 6:
		goto R
	}
f:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if al == 0 {
		goto V
	}
	J = al
W:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K+(a4|J)<<2)))
	if am == -1 {
		goto X
	}
	L = am + K
	an = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if an == d {
		O = L
		goto r
	}
	u = L
	v = an
Y:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if a5 != J {
		goto l
	}
	if v == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao != a6 {
		goto l
	}
	a7 = Fn28009(m, v+16, d+16, ao)
	a = m.M
	if a7 == 0 {
		O = u
		goto r
	}
l:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ap == -1 {
		goto Z
	}
	N = ap + K
	aq = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if aq != d {
		u = N
		v = aq
		goto Y
	}
	O = N
r:
	P = O
s:
	g = P
	goto j
D:
	if z != 45 {
		goto f
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((aS-58)&255) < 246 {
		goto f
	}
	goto E
F:
	Z = 2
	goto G
H:
	aa = C ^ -1 + q
	ab = E
	F = X + 1
aa:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ac = (aT - 48) & 255
	if 9 < uint32(ac) {
		h = j
		goto d
	}
	G = ab*10 + ac
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	ad = 1
	ae = aa - ad
	if ae != 0 {
		aa = ae
		ab = G
		F = F + ad
		goto aa
	}
	r = G
	goto I
J:
	if r-1 < 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0 - r
	goto K
i:
	I = H
	goto o
L:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(s) < uint32(aW) {
		goto ab
	}
ac:
	I = 0
	goto o
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = aX + s<<4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if aY != 0 {
		H = ag
		goto i
	}
	goto ac
ad:
	H = af
	goto i
n:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ak != -1 {
		aj = ak
		goto M
	}
	goto ad
V:
	a2 = Fn11774(m, d)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = a3
	goto W
X:
	P = 0
	goto s
Z:
	P = 0
	goto s
k:
	R = Q
	goto q
T:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(o) < uint32(a9) {
		goto ae
	}
af:
	R = 0
	goto q
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = ba + o<<4
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(as)+8)))
	if bb != 0 {
		Q = as
		goto k
	}
	goto af
ag:
	Q = ar
	goto k
p:
	aw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aw != -1 {
		av = aw
		goto U
	}
	goto ag
c:
	return 0
N:
	S = 0
	if g == S {
		k = S
		goto m
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if uint32(ay) < 2 {
		k = S
		goto m
	}
	if ay != 10 {
		k = 1
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+16)))
	k = base.B2i32(bl != 1)
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if az != 18 {
		goto ah
	}
	if k != 0 {
		goto ai
	}
	bn = 25493620
	bo = *(*int32)(unsafe.Add(a, _consts[50]))
	aB = bo - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aB == 0 {
		goto aj
	}
ak:
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bp == 1 {
		x = aC
		goto e
	}
	c = aC
	goto a
al:
	if k == 0 {
		goto am
	}
	bq = 25493620
	br = *(*int32)(unsafe.Add(a, _consts[50]))
	aD = br - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aD == 0 {
		goto an
	}
ao:
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bs == 1 {
		x = aE
		goto e
	}
	c = aE
	goto a
ah:
	if az == 34 {
		goto al
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto ap
	}
	aA = 2
aq:
	*(*int32)(unsafe.Add(a, uint32(l0+bm)+8)) = aA
	c = l1 + 28
	goto a
ap:
	aA = 3
	goto aq
ai:
	c = l1 + 56
	goto a
aj:
	*(*int32)(unsafe.Add(a, _consts[50])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ak
am:
	c = l1 + 56
	goto a
an:
	*(*int32)(unsafe.Add(a, _consts[50])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto ao
P:
	switch aF - 3 {
	case 0:
		goto g
	case 1:
		goto ar
	case 2:
		goto as
	case 3:
		goto at
	case 4:
		goto au
	case 5:
		goto av
	case 6:
		goto aw
	default:
	}
ax:
	f = 0
b:
	l = f ^ 1
	goto h
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	f = base.B2i32(bE != 0)
	goto b
av:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if bA == 3283 {
		goto ay
	}
	bB = Fn11669(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto c
	}
	f = bB
	goto b
au:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+24))
	f = base.B2i32(bx != 0)
	goto b
g:
	f = 1
	goto b
at:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	if 1 < uint32(aH) {
		goto g
	}
	T = 0
	if aH == T {
		f = T
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+16)))
	if bv == 48 {
		f = T
		goto b
	}
	goto g
as:
	U = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(U, U) != 0 {
		goto az
	}
	aO = U
aA:
	if base.F64_ne(aO, float64(0)) != 0 {
		goto g
	}
	goto ax
ar:
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.B2i32(bt != 0)
	goto b
az:
	Fn11645(m, 18)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	bW = *(*float64)(unsafe.Add(a, uint32(e)))
	aO = bW
	goto aA
ay:
	f = 1
	goto b
u:
	bH = Fn10798(m, p, y, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto c
	}
	l = bH
	goto h
aB:
	if l == 0 {
		goto aC
	}
	bR = 25493620
	bS = *(*int32)(unsafe.Add(a, _consts[50]))
	aM = bS - 1
	*(*int32)(unsafe.Add(a, _consts[50])) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if aM == 0 {
		goto aD
	}
aE:
	bT = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if bT != 1 {
		c = aN
		goto a
	}
	x = aN
	goto e
x:
	if aI == 34 {
		goto aB
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 0 {
		goto aF
	}
	aJ = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(l0+bN)+8)) = aJ
	c = l1 + 28
	goto a
aF:
	aJ = 3
	goto aG
y:
	c = l1 + 56
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[50])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto A
aC:
	c = l1 + 56
	goto a
aD:
	*(*int32)(unsafe.Add(a, _consts[50])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto aE
}
func Fn10962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, h, d, W, t, X, Y, j, Z, u, aa, v, ab, ac, ad, ae int32
	var af, ag, e, ah, ai, aj, w, ak, x, al, k, am, y, an, z, ao int32
	var ap, b, i, A, aq, ar, as, l, at, B, au, C, av, aw, ax, D int32
	var ay, az, aA, aB, aC, aD, aE, E, aF, g, F, G, H, n, aG, aH int32
	var aI, o, I, aJ, aK, aL, aM, aN, aO, p, aP, aQ, q, J, aR, c int32
	var aS, aT, r, aU, K, aV, L, aW, aX, N, O, aY, aZ, a0, a1, a2 int32
	var P, a3, Q, a4, a5, a6, R, a7, a8, a9, ba, bb, bc, S, bd, be int32
	var s, bf, T, bg, U, bh, bi, bj, bk, bl, bm, bn, bo, f int32
	var bp int64
	V = m.G0
	h = V - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+196)))
	if W&2 != 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch ah - 7 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	S = 0
	Fn11878(m, S, 8548551, S)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + be
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if bf == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	bg = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bg - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
d:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bj&6 != 0 {
		goto p
	}
q:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bl
b:
	m.G0 = h + 16
	return f
l:
	t = 0
	Fn11878(m, t, 8587496, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if Z == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ad&6 != 0 {
		goto r
	}
s:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = af
	goto b
a:
	return 0
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ae)+8)) = 0
	goto s
c:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bn != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 0
	f = 1
	goto b
v:
	Fn11232(m, d, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto c
n:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = *(*int32)(unsafe.Add(a, uint32(i)+256))
	if A == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, _consts[52]))
	if aq == i {
		goto w
	}
	c = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, i, e, 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aU == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(K)))
	L = aV - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	if N != 0 {
		goto x
	}
	O = c
y:
	if O == 0 {
		goto z
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = P
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if Q == P {
		goto g
	}
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a5 == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	R = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R == 0 {
		goto A
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a8&-1008 != 0 {
		goto h
	}
	Fn11215(m, c)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
h:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ba&6 != 0 {
		goto B
	}
C:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = bc
	goto b
m:
	bp = *(*int64)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = ai
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bp
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aj != 0 {
		goto D
	}
E:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = x
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if am == x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	z = an - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto c
D:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ak + 1
	goto E
w:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if at == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	au = *(*int32)(unsafe.Add(a, uint32(B)))
	C = au - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ax == 0 {
		goto F
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+96)))
	if aD == 0 {
		goto G
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aO == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aQ
	J = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if J&65280 == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aR + 1
j:
	f = l1 + 28
	goto b
F:
	D = 0
	Fn11878(m, D, 8780872, D)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn11805(m, e)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aA&6 != 0 {
		goto H
	}
I:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aC
	goto b
H:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aB)+8)) = 0
	goto I
G:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aE == 0 {
		o = b
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		goto J
	}
	n = E
K:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if aG != 0 {
		o = n
		goto k
	}
	aH = Fn11234(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	o = aH
k:
	if d != o {
		goto v
	}
	I = 0
	Fn11878(m, I, 8641920, I)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn11805(m, e)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL&6 != 0 {
		goto L
	}
M:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aN
	goto b
J:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g = aF
N:
	F = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if F != 0 {
		g = F
		goto N
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if G != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	n = g
	goto K
O:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(G)+140)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+140)) = H
	goto P
L:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aM)+8)) = 0
	goto M
x:
	O = 0
	goto y
z:
	if N == 0 {
		goto Q
	}
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a0&6 != 0 {
		goto S
	}
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = a2
	goto b
Q:
	aY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	Fn11878(m, 0, 8586934, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto R
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+a1)+8)) = 0
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 776
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = c
	goto c
A:
	Fn11600(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto h
B:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bb)+8)) = 0
	goto C
p:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bk)+8)) = 0
	goto q
t:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+bo)+8)) = 1
	goto u
}
func Fn11346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, Z, cF, cG, cH, cI, cJ, cK, aa, ab, aU, l, ac, ad, aV, ae int32
	var aW, cL, af, ag, cM, aX, cN, ah, ai, aY, L, aj, ak, cO, al, aZ int32
	var am, x, cP, cQ, a0, a1, cR, cS, an, a2, cT, ao, ap, cU, aq, n int32
	var a3, cV, a4, cW, a5, cX, cY, a6, cZ, ar, c0, c1, c2, c3, a7, c4 int32
	var a8, c5, c6, c7, c8, c9, a9, as, da, N, ba, c, d, bb, bc, db int32
	var bd, be, dc, bf, bg, dd, de, bh, bi, bj, bk, bl, O, P, bm, bn int32
	var df, bo, bp, dg, dh, di, bq, dj, at, dk, dl, br, dm, bs, bt, dn int32
	var bu, do, bv, au, av, bw, bx, dp, by, Q, bz, dq, bA, bB, bC, bD int32
	var e, dr, ds, dt, du, bE, dv, bF, bG, dw, y, z, dx, bH, R, bI int32
	var bJ, dy, dz, bK, dA, dB, dC, bL, dD, dE, S, bM, aw, dF, dG, bN int32
	var dH, dI, dJ, ax, ay, bO, dK, b, f, A, dL, bP, o, bQ, az, p int32
	var j, bR, bS, dM, dN, bT, dO, dP, dQ, bU, dR, aA, aB, bV, bW, bX int32
	var B, aC, bY, bZ, dS, dT, aD, b0, b1, b2, b3, aE, q, C, dU, aF int32
	var b4, b5, D, dV, aG, b6, b7, aH, b8, aI, b9, k, ca, E, F, g int32
	var r, cb, cc, dW, dX, cd, dY, dZ, d0, ce, d1, h, T, G, aJ, cf int32
	var cg, aK, d2, ch, H, d3, d4, d5, U, s, d6, ci, d7, d8, cj, d9 int32
	var ck, i, aL, ea, aM, cl, cm, aN, V, I, t, eb, aO, cn, co, J int32
	var ec, aP, cp, cq, aQ, cr, cs, W, u, ct, cu, cv, aR, cw, aS, cx int32
	var K, X, ed, cy, v, aT, cz, cA, ee, ef, eg, cB, w, eh, cC, ei int32
	var ej, cD, ek, cE int32
	var el, em, en, eo, ep, eq, er, es, et, eu int64
	_, _ = cI, c6
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 1 < uint32(Z) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
	if Z == 0 {
		goto d
	}
	if l1 != 309 {
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cF&4 == 0 {
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if cG != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = 4294967296
	return
d:
	return
c:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cH&4 != 0 {
		goto v
	}
	aa = Z
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa != ab {
		goto x
	}
	if aa == 0 {
		goto y
	}
	aj = Y
	ak = 12
z:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cO+ak))) = aj
	al = aj + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(al) < uint32(aZ) {
		aj = al
		ak = ak + 24
		goto z
	}
	am = aZ
	x = al
i:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cP&4 == 0 {
		goto A
	}
	an = am
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l3 != 0 {
		goto C
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c3&4 != 0 {
		goto D
	}
	a7 = 5650
E:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, a2, an, 24, l2, a7)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto b
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = a8
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c5&4 == a8 {
		goto F
	}
	c6 = Fn11274(m, l0, 0)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto b
	}
	return
v:
	cI = Fn11274(m, l0, 0)
	a = m.M
	cJ = m.ExcPending
	if cJ == 0 {
		cK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		aa = cK
		goto w
	}
b:
	return
x:
	aU = 0
	if ab != 0 {
		goto G
	}
	L = aU
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = L
	am = L
	x = L
	goto i
G:
	l = aU
	ac = 8
	ad = Y
	aV = ab
I:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = ae + ac
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cL != 0 {
		goto J
	}
	ah = l
	ai = aV
K:
	aY = ad + 1
	if uint32(aY) < uint32(ai) {
		l = ah
		ac = ac + 24
		ad = aY
		aV = ai
		goto I
	}
	L = ah
	goto H
J:
	if l != ad {
		goto L
	}
	aX = ae
M:
	*(*int32)(unsafe.Add(a, uint32(aX+l*24)+12)) = l
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = l + 1
	ai = cN
	goto K
L:
	af = ae + l*24
	ag = aW - 8
	el = *(*int64)(unsafe.Add(a, uint32(ag)+16))
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(af))) = en
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = cM
	goto M
y:
	am = 0
	x = Y
	goto i
A:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = cQ << 2
	a1 = 0 - a0
	if a1 != 0 {
		goto N
	}
O:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	an = cS
	goto B
N:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cR+a0, int32(255), a1)
	goto O
F:
	at = 0
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dk == at {
		goto P
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bF = dv << 2
	bG = 0 - bF
	if bG != 0 {
		goto Q
	}
R:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == dx {
		goto S
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if dE == 0 {
		goto T
	}
	S = 0
	bM = at
U:
	aw = S + y
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	bN = (dF | dG) << 2
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(bN+dH)))
	*(*int32)(unsafe.Add(a, uint32(aw+12))) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dJ+bN))) = S
	ax = bM + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(ay) <= uint32(ax) {
		goto V
	}
	bO = S + 24
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aw+32))))
	if dK != 0 {
		S = bO
		bM = ax
		goto U
	}
	b = ay
	f = ax
	A = bO + y
W:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if dL == 0 {
		goto X
	}
	bX = *(*int32)(unsafe.Add(a, _consts[53]))
	if bX == 0 {
		aI = b
		goto j
	}
	B = *(*int32)(unsafe.Add(a, _consts[54]))
	aC = 12
	bY = bX * aC
	bZ = bY - aC
	dS = base.I32_div_u_s(bZ, aC)
	if dS&1 == 0 {
		goto Y
	}
	b3 = B
	aE = b
Z:
	if uint32(bZ) < 12 {
		aI = aE
		goto j
	}
	q = b3
	C = aE
aa:
	dU = *(*int32)(unsafe.Add(a, uint32(q)))
	if l0 == dU {
		goto ab
	}
	D = C
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if l0 == dV {
		goto ad
	}
	aH = D
ae:
	b8 = q + 24
	if b8 != B+bY {
		q = b8
		C = aH
		goto aa
	}
	aI = aH
j:
	b9 = f + 1
	if uint32(b) <= uint32(b9) {
		K = f
		goto e
	}
	k = A
	ca = b
	E = b9
	F = aI
	g = f
	r = A
af:
	cb = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if cb != 0 {
		goto ag
	}
	cv = k
	aR = ca
	cw = F
	aS = g
ah:
	cx = E + 1
	if uint32(cx) < uint32(aR) {
		k = cv
		ca = aR
		E = cx
		F = cw
		g = aS
		r = r + 24
		goto af
	}
	K = aS
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	X = K
ai:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ed == 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, _consts[53]))
	if cy == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[54]))
	aT = 12
	cz = cy * aT
	cA = cz - aT
	ee = base.I32_div_u_s(cA, aT)
	if ee&1 == 0 {
		goto aj
	}
	cB = v
ak:
	if uint32(cA) < 12 {
		goto a
	}
	w = cB
al:
	eh = *(*int32)(unsafe.Add(a, uint32(w)))
	if eh != l0 {
		goto k
	}
	cC = w + 4
	ei = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ei != z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = X
k:
	ej = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ej != l0 {
		goto l
	}
	cD = w + 16
	ek = *(*int32)(unsafe.Add(a, uint32(cD)))
	if ek != z {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = X
l:
	cE = w + 24
	if cE != cz+v {
		w = cE
		goto al
	}
a:
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -2
	as = a9 + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = as
	da = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da | 20
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N == 0 {
		goto n
	}
	ba = N & 3
	if uint32(N) < 4 {
		goto am
	}
	c = as
	d = ar
	bb = N & -4
an:
	eo = *(*int64)(unsafe.Add(a, uint32(d)))
	bc = 8
	db = *(*int32)(unsafe.Add(a, uint32(d+bc)))
	*(*int32)(unsafe.Add(a, uint32(c+bc))) = db
	*(*int64)(unsafe.Add(a, uint32(c))) = eo
	bd = 24
	ep = *(*int64)(unsafe.Add(a, uint32(d+bd)))
	be = 32
	dc = *(*int32)(unsafe.Add(a, uint32(d+be)))
	*(*int32)(unsafe.Add(a, uint32(c+bd))) = dc
	*(*int64)(unsafe.Add(a, uint32(c+16))) = ep
	bf = 48
	eq = *(*int64)(unsafe.Add(a, uint32(d+bf)))
	bg = 56
	dd = *(*int32)(unsafe.Add(a, uint32(d+bg)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = dd
	*(*int64)(unsafe.Add(a, uint32(c+be))) = eq
	er = *(*int64)(unsafe.Add(a, uint32(d+72)))
	de = *(*int32)(unsafe.Add(a, uint32(d+80)))
	*(*int32)(unsafe.Add(a, uint32(c+bg))) = de
	*(*int64)(unsafe.Add(a, uint32(c+bf))) = er
	bh = d + 96
	bi = c - -64
	bj = bb - 4
	if bj != 0 {
		c = bi
		d = bh
		bb = bj
		goto an
	}
	if ba == 0 {
		goto n
	}
	bk = bi
	bl = bh
ao:
	O = bk
	P = bl
	bm = ba
ap:
	es = *(*int64)(unsafe.Add(a, uint32(P)))
	bn = 8
	df = *(*int32)(unsafe.Add(a, uint32(P+bn)))
	*(*int32)(unsafe.Add(a, uint32(O+bn))) = df
	*(*int64)(unsafe.Add(a, uint32(O))) = es
	bo = bm - 1
	if bo != 0 {
		O = O + 16
		P = P + 24
		bm = bo
		goto ap
	}
n:
	bp = ar + cZ<<2
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dg&128 != 0 {
		goto aq
	}
	Fn9443(m, bp)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto b
	}
ar:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bq = -1
	*(*int32)(unsafe.Add(a, uint32(di-8))) = bq
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dj-4))) = bq
	return
as:
	c8 = Fn9490(m, a6)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto b
	}
	a9 = c8
	goto m
C:
	m.T0[l1].(func(*base.Module, int32, int32, int32, int32, int32))(m, a2, an, 24, l2, 8489)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	if x != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cX&4 != 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	a6 = cY<<4 | 8
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if c0&128 == 0 {
		goto as
	}
	c1 = Fn9441(m, a6)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto b
	}
	a9 = c1
	goto m
at:
	ao = 20
	ap = 0
av:
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = cU + ao
	*(*int32)(unsafe.Add(a, uint32(aq-4))) = ap
	n = *(*int32)(unsafe.Add(a, uint32(aq)))
	if n != 0 {
		goto aw
	}
ax:
	a5 = ap + 1
	if x != a5 {
		ao = ao + 24
		ap = a5
		goto av
	}
	goto au
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if a3&64 != 0 {
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = cV - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = a4
	if a4 != 0 {
		goto f
	}
	if a3&128 != 0 {
		goto ay
	}
	Fn9443(m, n)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto ax
ay:
	Fn28045(m, n)
	a = m.M
	goto f
D:
	a7 = 8490
	goto E
am:
	bk = as
	bl = ar
	goto ao
aq:
	Fn28045(m, bp)
	a = m.M
	goto ar
P:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dl&8 != 0 {
		goto a
	}
	br = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = br
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bs = dm << 2
	bt = br - bs
	if bt != 0 {
		goto az
	}
aA:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = bu
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if do == bu {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, _consts[53]))
	if bv == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, _consts[54]))
	av = 12
	bw = bv * av
	bx = bw - av
	dp = base.I32_div_u_s(bx, av)
	by = (dp + 1) & 3
	if by != 0 {
		goto aB
	}
	bD = au
aC:
	if uint32(bx) < 36 {
		goto a
	}
	e = bD
aD:
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 == dr {
		goto aE
	}
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if l0 == ds {
		goto aG
	}
aH:
	dt = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if l0 == dt {
		goto aI
	}
aJ:
	du = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if l0 == du {
		goto aK
	}
aL:
	bE = e + 48
	if bE != bw+au {
		e = bE
		goto aD
	}
	goto a
az:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, dn+bs, int32(255), bt)
	goto aA
aB:
	Q = au
	bz = by * 12
aM:
	dq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if l0 == dq {
		goto aN
	}
aO:
	bA = 12
	bB = Q + bA
	bC = bz - bA
	if bC != 0 {
		Q = bB
		bz = bC
		goto aM
	}
	bD = bB
	goto aC
aN:
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = 0
	goto aO
aE:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = 0
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(e+40))) = 0
	goto aL
Q:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, dw+bF, int32(255), bG)
	goto R
S:
	bH = 0
	R = bH
	bI = bH
aP:
	bJ = R + y
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(bJ+16)))
	bK = (dy | dz) << 2
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(bK+dA)))
	*(*int32)(unsafe.Add(a, uint32(bJ+12))) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dC+bK))) = R
	bL = bI + 1
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(bL) < uint32(dD) {
		R = R + 24
		bI = bL
		goto aP
	}
	goto a
V:
	X = ay
	goto ai
T:
	b = z
	f = at
	A = y
	goto W
X:
	bP = f + 1
	if uint32(b) <= uint32(bP) {
		K = f
		goto e
	}
	o = A + 24
	bQ = b
	az = bP
	p = f
	j = A
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bR != 0 {
		goto aR
	}
	aA = bQ
	aB = p
	bV = j
aS:
	bW = az + 1
	if uint32(bW) < uint32(aA) {
		o = o + 24
		bQ = aA
		az = bW
		p = aB
		j = bV
		goto aQ
	}
	K = aB
	goto e
aR:
	et = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bR
	*(*int64)(unsafe.Add(a, uint32(j))) = et
	bS = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bS
	dM = *(*int32)(unsafe.Add(a, uint32(o+20)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bT = (bS | dN) << 2
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(bT+dO)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(dQ+bT))) = p * 24
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bU) <= uint32(p) {
		goto o
	}
	if uint32(az) < uint32(bU) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
o:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aA = dR
	aB = p + 1
	bV = j + 24
	goto aS
Y:
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if l0 == dT {
		goto aT
	}
	b2 = b
aU:
	b3 = B + 12
	aE = b2
	goto Z
aT:
	aD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(aD) < uint32(b) {
		goto aV
	}
	b0 = b
aW:
	if uint32(f) < uint32(aD) {
		goto aX
	}
	b1 = b
aY:
	b2 = b1
	goto aU
aV:
	b0 = aD
	goto aW
aX:
	b1 = b0
	goto aY
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(aF) < uint32(C) {
		goto aZ
	}
	b4 = C
a0:
	if uint32(f) < uint32(aF) {
		goto a1
	}
	b5 = C
a2:
	D = b5
	goto ac
aZ:
	b4 = aF
	goto a0
a1:
	b5 = b4
	goto a2
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if uint32(aG) < uint32(D) {
		goto a3
	}
	b6 = D
a4:
	if uint32(f) < uint32(aG) {
		goto a5
	}
	b7 = D
a6:
	aH = b7
	goto ae
a3:
	b6 = aG
	goto a4
a5:
	b7 = b6
	goto a6
ag:
	eu = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(k))) = eu
	cc = *(*int32)(unsafe.Add(a, uint32(r)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = cc
	dW = *(*int32)(unsafe.Add(a, uint32(r)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cd = (cc | dX) << 2
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(cd+dY)))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d0+cd))) = g * 24
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ce) <= uint32(g) {
		goto p
	}
	if uint32(E) < uint32(ce) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
p:
	if uint32(E) < uint32(F) {
		goto a7
	}
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	T = 12
	G = h + T
	aJ = *(*int32)(unsafe.Add(a, _consts[53]))
	cf = aJ * T
	cg = h + cf
	aK = cf - T
	d2 = base.I32_div_u_s(aK, T)
	ch = d2 & 1
	H = F
a8:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if d3 == 0 {
		goto q
	}
	if aJ == 0 {
		goto a9
	}
	if ch != 0 {
		U = h
		goto g
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if d4 != l0 {
		U = G
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if d5 != H {
		U = G
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = g
	U = G
g:
	if uint32(aK) < 12 {
		goto q
	}
	s = U
ba:
	d6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if d6 != l0 {
		goto r
	}
	ci = s + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if d7 != H {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = g
r:
	d8 = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if d8 != l0 {
		goto s
	}
	cj = s + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if d9 != H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = g
s:
	ck = s + 24
	if ck != cg {
		s = ck
		goto ba
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aJ == 0 {
		goto bb
	}
	aL = H + 1
	if ch != 0 {
		aN = h
		V = i
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if ea != l0 {
		aN = G
		V = i
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aM) < uint32(i) {
		goto bc
	}
	cl = i
bd:
	if uint32(aM) < uint32(aL) {
		goto be
	}
	cm = cl
bf:
	aN = G
	V = cm
t:
	if uint32(aK) < 12 {
		W = i
		u = V
		goto h
	}
	I = V
	t = aN
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(t)))
	if l0 == eb {
		goto bh
	}
	J = I
bi:
	ec = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if l0 == ec {
		goto bj
	}
	aQ = J
bk:
	cr = t + 24
	if cr != cg {
		I = aQ
		t = cr
		goto bg
	}
	W = i
	u = aQ
h:
	if uint32(u) <= uint32(E) {
		H = u
		goto a8
	}
	ct = W
	cu = u
bl:
	cv = k + 24
	aR = ct
	cw = cu
	aS = g + 1
	goto ah
a7:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = d1
	cu = F
	goto bl
a9:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = cs
	u = cs
	goto h
bb:
	W = i
	u = i
	goto h
bc:
	cl = aM
	goto bd
be:
	cm = i
	goto bf
bh:
	aO = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if uint32(aO) < uint32(I) {
		goto bm
	}
	cn = I
bn:
	if uint32(aO) < uint32(aL) {
		goto bo
	}
	co = cn
bp:
	J = co
	goto bi
bm:
	cn = aO
	goto bn
bo:
	co = I
	goto bp
bj:
	aP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if uint32(aP) < uint32(J) {
		goto bq
	}
	cp = J
br:
	if uint32(aP) < uint32(aL) {
		goto bs
	}
	cq = cp
bt:
	aQ = cq
	goto bk
bq:
	cp = aP
	goto br
bs:
	cq = J
	goto bt
aj:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if ef != l0 {
		goto u
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if eg != z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
u:
	cB = v + 12
	goto ak
}
func Fn11661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, I, J, K, j, k, l, n, o, L, N, O, b, P, Q, c int32
	var p, q, R, d, g, r, s, t, u, v, w, S, T, U, V, x int32
	var W, X, Y, Z, y, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var z, al, am, an, A, B, C, D, ao, ap, h, i, e, f, aq int32
	var E, F, ar, as, G int64
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE float64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto i
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	j = J | K<<4&240
	if j != 68 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = base.I64_extend_i32_s(k) * base.I64_extend_i32_s(l)
	n = base.I32_wrap_i64(E)
	if base.I32_wrap_i64(int64(uint64(E)>>32)) != n>>31 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	o = 4
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	f = 0
c:
	aq = m.G0
	m.G0 = aq + 32
	return f
i:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	O = m.G0
	b = O - 32
	m.G0 = b
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if P == 10 {
		goto n
	}
	c = l1
o:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if p == 10 {
		goto p
	}
	d = l2
	g = p
q:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	s = (r<<4 | g) & 255
	if s != 68 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.I64_extend_i32_s(t) * base.I64_extend_i32_s(u)
	v = base.I32_wrap_i64(F)
	if base.I32_wrap_i64(int64(uint64(F)>>32)) != v>>31 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = 4
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	e = 0
a:
	m.G0 = b + 32
	f = e
	goto c
u:
	aw = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aw, base.F64_convert_i32_s(N))
	f = 0
	goto c
v:
	av = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(av, base.F64_convert_i32_s(L))
	f = 0
	goto c
w:
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(au, at)
	f = 0
	goto c
j:
	switch j - 69 {
	case 0:
		goto v
	default:
		goto m
	case 15:
		goto u
	case 16:
		goto w
	}
k:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(k), base.F64_convert_i32_s(l))
	o = 5
	goto l
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Q + 8
	goto o
p:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	d = q + 8
	g = R
	goto q
x:
	if r != 8 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	x = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if x == 0 {
		goto g
	}
	W = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, c, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W != 0 {
		goto d
	}
	e = 0
	goto a
y:
	aA = *(*float64)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aA, base.F64_convert_i32_s(T))
	e = 0
	goto a
z:
	az = *(*float64)(unsafe.Add(a, uint32(d)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(az, base.F64_convert_i32_s(S))
	e = 0
	goto a
A:
	ax = *(*float64)(unsafe.Add(a, uint32(d)))
	ay = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(ay, ax)
	e = 0
	goto a
r:
	switch s - 69 {
	case 0:
		goto z
	default:
		goto x
	case 15:
		goto y
	case 16:
		goto A
	}
s:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(t), base.F64_convert_i32_s(u))
	w = 5
	goto t
d:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ac&254 == 4 {
		goto B
	}
	ae = Fn11658(m, c, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == -1 {
		goto C
	}
D:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ag&254 == 4 {
		goto E
	}
	ai = Fn11658(m, d, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != -1 {
		goto h
	}
C:
	Fn11659(m, 9227881, c, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	z = -1
	if l0 != c {
		h = 0
		i = z
		goto e
	}
	e = z
	goto a
g:
	if g&255 != 8 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	y = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	if y == 0 {
		goto d
	}
	aa = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, 3, l0, c, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto d
	}
	e = 0
	goto a
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	e = i
	goto a
h:
	if l0 == c {
		goto F
	}
G:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	A = am | an<<4&240
	if A != 68 {
		goto H
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	G = base.I64_extend_i32_s(B) * base.I64_extend_i32_s(C)
	D = base.I32_wrap_i64(G)
	if base.I32_wrap_i64(int64(uint64(G)>>32)) == D>>31 {
		goto I
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i32_s(B), base.F64_convert_i32_s(C))
f:
	h = 5
	i = 0
	goto e
B:
	ar = *(*int64)(unsafe.Add(a, uint32(c)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	goto D
E:
	as = *(*int64)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	goto h
F:
	Fn11805(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	h = 4
	i = 0
	goto e
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aE, base.F64_convert_i32_s(ap))
	goto f
L:
	aD = *(*float64)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aD, base.F64_convert_i32_s(ao))
	goto f
M:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+16))
	aC = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(aB, aC)
	goto f
H:
	switch A - 70 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto J
	case 14:
		goto K
	case 15:
		goto M
	default:
		goto L
	}
}
func Fn12035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, iU, b, iV, iW, iX, iY, R, D, S, T, c4, iZ, c5, i0, i1 int32
	var i2, c6, U, c7, i3, c8, i4, c9, da, db, bH, dc, aB, i5, dd, de int32
	var df, f, i, i6, v, dg, bI, dh, i7, di, aC, V, dj, i8, bJ, dk int32
	var dl, dm, aD, i9, dn, do, bK, dp, ja, dq, aE, W, dr, jb, bL, ds int32
	var dt, du, aF, jc, dv, dw, bM, dx, jd, dy, aG, X, dz, je, bN, dA int32
	var dB, dC, aH, jf, dD, dE, bO, dF, jg, dG, aI, Y, dH, jh, bP, dI int32
	var dJ, dK, ji, dL, jj, dM, s, A, bQ, E, dN, dO, dP, dQ, bR, dR int32
	var dS, dT, bS, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, aJ, aK, bT, aL, bU, d9, ea, jk, bV, eb, ec, Z, aM, aN int32
	var bW, ed, bX, ee, ef, eg, eh, ei, F, aO, ej, j, jl, ek, jm, el int32
	var jn, em, jo, en, jp, eo, jq, ep, jr, eq, js, jt, er, es, et, n int32
	var eu, bY, ev, ju, ew, aP, aa, ex, jv, bZ, ey, ez, eA, aQ, jw, eB int32
	var eC, b0, eD, jx, eE, aR, ab, eF, jy, b1, eG, eH, eI, aS, jz, eJ int32
	var eK, b2, eL, jA, eM, aT, ac, eN, jB, b3, eO, eP, eQ, aU, jC, eR int32
	var eS, b4, eT, jD, eU, aV, ad, eV, jE, b5, eW, eX, eY, jF, c, G int32
	var o, jG, w, eZ, b6, e0, jH, e1, aW, ae, e2, jI, b7, e3, e4, e5 int32
	var aX, jJ, e6, e7, b8, e8, jK, e9, aY, af, fa, jL, b9, fb, fc, fd int32
	var aZ, jM, fe, ff, ca, fg, jN, fh, a0, ag, fi, jO, cb, fj, fk, fl int32
	var a1, jP, fm, fn, cc, fo, jQ, fp, a2, ah, fq, jR, cd, fr, fs, ft int32
	var jS, fu, jT, fv, t, B, ce, H, fw, fx, fy, fz, cf, fA, fB, fC int32
	var cg, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR int32
	var a3, a4, ch, a5, ci, fS, fT, jU, cj, fU, fV, ai, a6, a7, ck, fW int32
	var cl, fX, fY, fZ, f0, f1, I, a8, f2, k, jV, f3, jW, f4, jX, f5 int32
	var jY, f6, jZ, f7, j0, f8, j1, f9, j2, j3, ga, gb, gc, p, gd, cm int32
	var ge, j4, gf, a9, aj, gg, j5, cn, gh, gi, gj, ba, j6, gk, gl, co int32
	var gm, j7, gn, bb, ak, gp, j8, cp, gq, gr, gs, bc, j9, gt, gu, cq int32
	var gv, ka, gw, bd, al, gx, kb, cr, gy, gz, gA, be, kc, gB, gC, cs int32
	var gD, kd, gE, bf, am, gF, ke, ct, gG, gH, gI, kf, d, J, kg, cu int32
	var cv, gJ, gK, an, ao, kh, P, gL, ki, Q, gM, gN, cw, kj, ap, kk int32
	var gO, kl, cx, km, kn, gP, bg, gQ, gR, cy, gS, gT, bh, y, bi, gU int32
	var gV, gW, ko, bj, aq, gX, q, kp, x, gY, cz, gZ, kq, g0, bk, ar int32
	var g1, kr, cA, g2, g3, g4, bl, ks, g5, g6, cB, g7, kt, g8, bm, as int32
	var g9, ku, cC, ha, hb, hc, bn, kv, hd, he, cD, hf, kw, hg, bo, at int32
	var hh, kx, cE, hi, hj, hk, bp, ky, hl, hm, cF, hn, kz, ho, bq, au int32
	var hp, kA, cG, hq, hr, hs, kB, ht, kC, hu, u, C, cH, K, hv, hw int32
	var hx, hy, cI, hz, hA, hB, cJ, hC, hD, hE, hF, hG, hH, hI, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, br, bs, cK, bt, cL, hR, hS, kD, cM, hT int32
	var hU, av, bu, bv, cN, hV, cO, hW, hX, hY, hZ, h0, L, bw, h1, l int32
	var kE, h2, kF, h3, kG, h4, kH, h5, kI, h6, kJ, h7, kK, h8, kL, kM int32
	var h9, ia, ib, r, ic, cP, id, kN, ie, bx, aw, ig, kO, cQ, ih, ii int32
	var ij, by, kP, ik, il, cR, im, kQ, in, bz, ax, io, kR, cS, ip, iq int32
	var ir, bA, kS, is, it, cT, iu, kT, iv, bB, ay, iw, kU, cU, ix, iy int32
	var iz, bC, kV, iA, iB, cV, iC, kW, iD, bD, az, iE, kX, cW, iF, iG int32
	var iH, kY, e, N, cX, g, kZ, iI, k0, k1, iJ, iK, iL, cY, h, k2 int32
	var iM, k3, k4, iN, iO, bE, cZ, k5, aA, k6, iP, k7, c0, k8, k9, iQ int32
	var bF, c1, la, c2, c3, iR, iS, bG, iT, lb, z int32
	var lc, ld, le, lf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = i5, i8, jb, je, jh, jv, jy, jB, jE, jI, jL, jO, jR, j5, j8, kb
	_, _, _, _, _, _, _, _, _ = ke, kr, ku, kx, kA, kO, kR, kU, kX
	O = 0
	iU = m.G0
	b = iU - 32
	m.G0 = b
	if l2 != 0 {
		goto I
	}
	R = O
	D = O
	S = O
	T = O
J:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	if l0|l1 == c4 {
		z = -2
		goto d
	}
	if l1 == 0 {
		aB = O
		goto h
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if iZ == 0 {
		aB = O
		goto h
	}
	c5 = Fn28007(m, l1, b, 10)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto K
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(i1))))
	if base.B2i32(i2 == 0)&base.B2i32(uint32(c5) < 65536) != 0 {
		aB = c5
		goto h
	}
	if S&1024 == 0 {
		goto L
	}
M:
	z = -8
d:
	m.G0 = b + 32
	return z
I:
	iV = *(*int32)(unsafe.Add(a, uint32(l2)))
	iW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	R = iY
	D = iX
	S = iV
	T = iW
	goto J
h:
	if l0 == 0 {
		goto N
	}
	f = l0
O:
	i = 0
	i6 = m.G0
	v = i6 - 16
	switch i {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 5
	G = -1
e:
	if G != 1 {
		goto R
	}
S:
	kg = Fn28022(m, f)
	a = m.M
	cu = kg + 1
	cv = Fn28044(m, cu)
	a = m.M
	if cv == 0 {
		goto r
	}
	if cu == 0 {
		goto r
	}
	base.MemoryCopy(m, cv, f, cu)
r:
	Q = cv
T:
	gM = 0
	if Q == gM {
		goto U
	}
	cw = Q
V:
	kj = Fn28029(m, cw, 9356698)
	a = m.M
	ap = kj + cw
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if kk == 0 {
		goto W
	}
	kl = Fn28017(m, ap, 9356698)
	a = m.M
	cx = kl + ap
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	if km != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	gP = ap
Y:
	bg = gP
s:
	if bg == 0 {
		goto Z
	}
	if R != 0 {
		goto aa
	}
	gQ = 17
ab:
	gR = 6
	if T != 0 {
		goto ac
	}
	cy = gR
ad:
	if cy == 6 {
		goto ae
	}
	gS = 17
af:
	if R != 0 {
		goto ag
	}
	gT = gS
ah:
	bh = aB & 65535
	y = bg
	bi = b + 28
ai:
	gU = 0
	gV = 58
	gW = Fn28014(m, y, gV)
	a = m.M
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	if ko == gV {
		goto aj
	}
	bj = gU
ak:
	if bj != 0 {
		goto al
	}
	aq = 1
am:
	if D != aq {
		goto an
	}
	gX = gU
ao:
	if gX != 0 {
		bE = bi
		goto o
	}
	q = 0
	kp = m.G0
	x = kp - 16
	switch aq - 1 {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 5
	N = -1
f:
	if N != 1 {
		bE = bi
		goto o
	}
	cX = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(80)))
	g = Fn28044(m, cX)
	a = m.M
	if g == 0 {
		goto p
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(g-4))))
	if kZ&3 == 0 {
		goto p
	}
	if cX == 0 {
		goto p
	}
	base.MemoryFill(m, g, int32(0), cX)
p:
	if g == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = gT
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 32
	iI = 8
	k0 = (bh<<(uint(iI)%32) | int32(uint32(bh)>>(uint(iI)%32))) & 65535
	if bj != 0 {
		goto ar
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = k1
	iJ = 1
	iK = 16
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+34)) = uint16(k0)
	*(*uint16)(unsafe.Add(a, uint32(g)+32)) = uint16(iJ)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = iK
	*(*int32)(unsafe.Add(a, uint32(bi))) = g
	iL = g + 28
	if T != 0 {
		bE = iL
		goto o
	}
	cY = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(80)))
	h = Fn28044(m, cY)
	a = m.M
	if h == 0 {
		goto q
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if k2&3 == 0 {
		goto q
	}
	if cY == 0 {
		goto q
	}
	base.MemoryFill(m, h, int32(0), cY)
q:
	if h == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = gQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 5
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 32
	iM = 8
	k3 = (bh<<(uint(iM)%32) | int32(uint32(bh)>>(uint(iM)%32))) & 65535
	if bj != 0 {
		goto at
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = k4
	iN = 1
	iO = 16
au:
	*(*uint16)(unsafe.Add(a, uint32(h)+34)) = uint16(k3)
	*(*uint16)(unsafe.Add(a, uint32(h)+32)) = uint16(iN)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = iO
	*(*int32)(unsafe.Add(a, uint32(iL))) = h
	bE = h + 28
o:
	cZ = *(*int32)(unsafe.Add(a, _consts[55]))
	if cZ == 0 {
		iQ = 0
		goto av
	}
	k5 = Fn28029(m, cZ, 9356698)
	a = m.M
	aA = k5 + cZ
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if k6 == 0 {
		goto aw
	}
	k7 = Fn28017(m, aA, 9356698)
	a = m.M
	c0 = k7 + aA
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if k8 != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = 0
	iQ = aA
av:
	bF = iQ
u:
	if bF != 0 {
		y = bF
		bi = bE
		goto ai
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn28045(m, Q)
	a = m.M
	if c1 == 0 {
		goto ay
	}
	if S&2 != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c1
	z = 0
	goto d
K:
	return 0
aB:
	*(*int32)(unsafe.Add(a, _consts[56])) = 25667104
	*(*int32)(unsafe.Add(a, _consts[57])) = c7
	da = int32(*(*uint16)(unsafe.Add(a, uint32(U)+uint32(_consts[58]))))
	*(*int32)(unsafe.Add(a, _consts[59])) = c8
	db = 8
	bH = (da<<(uint(db)%32) | int32(uint32(da)>>(uint(db)%32))) & 65535
	*(*int32)(unsafe.Add(a, _consts[60])) = bH
	dc = 8
	aB = (bH<<(uint(dc)%32) | int32(uint32(bH)>>(uint(dc)%32))) & 65535
	goto h
L:
	if T == 5 {
		goto aC
	}
	c6 = 8630524
aD:
	U = -216
aE:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	i3 = Fn28015(m, c7, l1)
	a = m.M
	if i3 == 0 {
		goto aF
	}
aG:
	c9 = U + 12
	if c9 != 0 {
		U = c9
		goto aE
	}
	goto M
aC:
	c6 = 8630429
	goto aD
aF:
	c8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	i4 = Fn28015(m, c8, c6)
	a = m.M
	if i4 == 0 {
		goto aB
	}
	goto aG
N:
	i5 = base.B2i32(D == 2)
	if D == 2 {
		goto aH
	}
	dd = 9212247
aI:
	if D == 2 {
		goto aJ
	}
	de = 9206823
aK:
	if S&1 != 0 {
		goto aL
	}
	df = de
aM:
	f = df
	goto O
aH:
	dd = 9159636
	goto aI
aJ:
	de = 9204177
	goto aK
aL:
	df = dd
	goto aM
aN:
	if S&4 != 0 {
		goto aO
	}
	if D == 1 {
		goto aP
	}
	gJ = 0
aQ:
	if D == 2 {
		goto aR
	}
	gK = gJ
aS:
	an = 1024
aT:
	ao = Fn28044(m, an+1)
	a = m.M
	if ao == 0 {
		goto aU
	}
	kh = Fn28022(m, f)
	a = m.M
	P = m.Gophper.Dns_lookup(m, f, kh, gK, ao, an)
	a = m.M
	if base.B2i32(0 <= P)&base.B2i32(P <= an) != 0 {
		goto aV
	}
	Fn28045(m, ao)
	a = m.M
	if an < P {
		an = P
		goto aT
	}
	if P == -1 {
		goto aW
	}
	gL = -4
aX:
	z = gL
	goto d
a:
	G = c
	goto e
Q:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dL == 58 {
		goto aY
	}
	dM = f
aZ:
	s = 0
	A = dM
	bQ = dL
	E = -1
a0:
	dN = 0
	if base.B2i32(bQ&255 == 58)&base.B2i32(E < dN) == dN {
		goto a1
	}
	bS = 1
	dU = 0
	*(*uint16)(unsafe.Add(a, uint32(v|s&7<<(uint(bS)%32)))) = uint16(dU)
	dV = A + bS
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if dW == dU {
		goto a2
	}
	if s != 7 {
		er = dW
		es = dV
		et = s
		goto v
	}
a3:
	G = 0
	goto e
P:
	dg = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	bI = dg - 48
	if 9 < uint32(bI) {
		c = i
		goto a
	}
	dh = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if 9 < uint32(dh-48) {
		goto a4
	}
	if dg == 48 {
		c = i
		goto a
	}
	i7 = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	di = 48
	aC = i7 - di
	V = 10
	dj = bI*V + dh - di
	i8 = base.B2i32(uint32(aC) < uint32(V))
	if uint32(aC) < uint32(V) {
		goto a5
	}
	bJ = dj
a6:
	if 255 < uint32(bJ) {
		c = i
		goto a
	}
	if uint32(aC) < uint32(V) {
		goto a7
	}
	dk = 2
a8:
	dl = bJ
	dm = dk
a9:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(dl)
	aD = f + dm
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if i9 != 46 {
		c = i
		goto a
	}
	dn = aD + 1
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	bK = do - 48
	if 9 < uint32(bK) {
		c = i
		goto a
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(aD)+2)))
	if 9 < uint32(dp-48) {
		goto ba
	}
	if do == 48 {
		c = i
		goto a
	}
	ja = int32(*(*int8)(unsafe.Add(a, uint32(aD)+3)))
	dq = 48
	aE = ja - dq
	W = 10
	dr = bK*W + dp - dq
	jb = base.B2i32(uint32(aE) < uint32(W))
	if uint32(aE) < uint32(W) {
		goto bb
	}
	bL = dr
bc:
	if 255 < uint32(bL) {
		c = i
		goto a
	}
	if uint32(aE) < uint32(W) {
		goto bd
	}
	ds = 2
be:
	dt = bL
	du = ds
bf:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(dt)
	aF = du + dn
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if jc != 46 {
		c = i
		goto a
	}
	dv = aF + 1
	dw = int32(*(*int8)(unsafe.Add(a, uint32(dv))))
	bM = dw - 48
	if 9 < uint32(bM) {
		c = i
		goto a
	}
	dx = int32(*(*int8)(unsafe.Add(a, uint32(aF)+2)))
	if 9 < uint32(dx-48) {
		goto bg
	}
	if dw == 48 {
		c = i
		goto a
	}
	jd = int32(*(*int8)(unsafe.Add(a, uint32(aF)+3)))
	dy = 48
	aG = jd - dy
	X = 10
	dz = bM*X + dx - dy
	je = base.B2i32(uint32(aG) < uint32(X))
	if uint32(aG) < uint32(X) {
		goto bh
	}
	bN = dz
bi:
	if 255 < uint32(bN) {
		c = i
		goto a
	}
	if uint32(aG) < uint32(X) {
		goto bj
	}
	dA = 2
bk:
	dB = bN
	dC = dA
bl:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(dB)
	aH = dC + dv
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if jf != 46 {
		c = i
		goto a
	}
	dD = aH + 1
	dE = int32(*(*int8)(unsafe.Add(a, uint32(dD))))
	bO = dE - 48
	if 9 < uint32(bO) {
		c = i
		goto a
	}
	dF = int32(*(*int8)(unsafe.Add(a, uint32(aH)+2)))
	if uint32(dF-48) <= 9 {
		goto bm
	}
	dJ = bO
	dK = 1
bn:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(dJ)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(dD+dK))))
	G = base.B2i32(ji == 0)
	goto e
a4:
	dl = bI
	dm = 1
	goto a9
a5:
	bJ = aC + dj*V
	goto a6
a7:
	dk = 3
	goto a8
ba:
	dt = bK
	du = 1
	goto bf
bb:
	bL = aE + dr*W
	goto bc
bd:
	ds = 3
	goto be
bg:
	dB = bM
	dC = 1
	goto bl
bh:
	bN = aG + dz*X
	goto bi
bj:
	dA = 3
	goto bk
bm:
	if dE == 48 {
		c = i
		goto a
	}
	jg = int32(*(*int8)(unsafe.Add(a, uint32(aH)+3)))
	dG = 48
	aI = jg - dG
	Y = 10
	dH = bO*Y + dF - dG
	jh = base.B2i32(uint32(aI) < uint32(Y))
	if uint32(aI) < uint32(Y) {
		goto bo
	}
	bP = dH
bp:
	if 255 < uint32(bP) {
		c = i
		goto a
	}
	if uint32(aI) < uint32(Y) {
		goto bq
	}
	dI = 2
br:
	dJ = bP
	dK = dI
	goto bn
bo:
	bP = aI + dH*Y
	goto bp
bq:
	dI = 3
	goto br
aY:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jj == 58 {
		dM = f + 1
		goto aZ
	}
	G = 0
	goto e
bs:
	n = 0
	eu = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	bY = eu - 48
	if 9 < uint32(bY) {
		c = n
		goto a
	}
	ev = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if 9 < uint32(ev-48) {
		goto bt
	}
	if eu == 48 {
		c = n
		goto a
	}
	ju = int32(*(*int8)(unsafe.Add(a, uint32(F)+2)))
	ew = 48
	aP = ju - ew
	aa = 10
	ex = bY*aa + ev - ew
	jv = base.B2i32(uint32(aP) < uint32(aa))
	if uint32(aP) < uint32(aa) {
		goto bu
	}
	bZ = ex
bv:
	if 255 < uint32(bZ) {
		c = n
		goto a
	}
	if uint32(aP) < uint32(aa) {
		goto bw
	}
	ey = 2
bx:
	ez = bZ
	eA = ey
by:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ez)
	aQ = F + eA
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if jw != 46 {
		c = n
		goto a
	}
	eB = aQ + 1
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB))))
	b0 = eC - 48
	if 9 < uint32(b0) {
		c = n
		goto a
	}
	eD = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+2)))
	if 9 < uint32(eD-48) {
		goto bz
	}
	if eC == 48 {
		c = n
		goto a
	}
	jx = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+3)))
	eE = 48
	aR = jx - eE
	ab = 10
	eF = b0*ab + eD - eE
	jy = base.B2i32(uint32(aR) < uint32(ab))
	if uint32(aR) < uint32(ab) {
		goto bA
	}
	b1 = eF
bB:
	if 255 < uint32(b1) {
		c = n
		goto a
	}
	if uint32(aR) < uint32(ab) {
		goto bC
	}
	eG = 2
bD:
	eH = b1
	eI = eG
bE:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(eH)
	aS = eI + eB
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if jz != 46 {
		c = n
		goto a
	}
	eJ = aS + 1
	eK = int32(*(*int8)(unsafe.Add(a, uint32(eJ))))
	b2 = eK - 48
	if 9 < uint32(b2) {
		c = n
		goto a
	}
	eL = int32(*(*int8)(unsafe.Add(a, uint32(aS)+2)))
	if 9 < uint32(eL-48) {
		goto bF
	}
	if eK == 48 {
		c = n
		goto a
	}
	jA = int32(*(*int8)(unsafe.Add(a, uint32(aS)+3)))
	eM = 48
	aT = jA - eM
	ac = 10
	eN = b2*ac + eL - eM
	jB = base.B2i32(uint32(aT) < uint32(ac))
	if uint32(aT) < uint32(ac) {
		goto bG
	}
	b3 = eN
bH:
	if 255 < uint32(b3) {
		c = n
		goto a
	}
	if uint32(aT) < uint32(ac) {
		goto bI
	}
	eO = 2
bJ:
	eP = b3
	eQ = eO
bK:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(eP)
	aU = eQ + eJ
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if jC != 46 {
		c = n
		goto a
	}
	eR = aU + 1
	eS = int32(*(*int8)(unsafe.Add(a, uint32(eR))))
	b4 = eS - 48
	if 9 < uint32(b4) {
		c = n
		goto a
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aU)+2)))
	if uint32(eT-48) <= 9 {
		goto bL
	}
	eX = b4
	eY = 1
bM:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(eX)
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(eR+eY))))
	c = base.B2i32(jF == 0)
	goto a
v:
	s = s + 1
	A = es
	bQ = er
	E = et
	goto a0
bN:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+1)))
	er = jt
	es = bT + 1
	et = E
	goto v
i:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	j = 8
	jl = ej<<(uint(j)%32) | int32(uint32(ej)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(jl)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(v)+2)))
	jm = ek<<(uint(j)%32) | int32(uint32(ek)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(jm)
	el = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	jn = el<<(uint(j)%32) | int32(uint32(el)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(jn)
	em = int32(*(*uint16)(unsafe.Add(a, uint32(v)+6)))
	jo = em<<(uint(j)%32) | int32(uint32(em)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(jo)
	en = int32(*(*uint16)(unsafe.Add(a, uint32(v)+8)))
	jp = en<<(uint(j)%32) | int32(uint32(en)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(jp)
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(v)+10)))
	jq = eo<<(uint(j)%32) | int32(uint32(eo)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(jq)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(v)+12)))
	jr = ep<<(uint(j)%32) | int32(uint32(ep)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(jr)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(v)+14)))
	js = eq<<(uint(j)%32) | int32(uint32(eq)>>(uint(j)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(js)
	if aO == 0 {
		goto bs
	}
	G = 1
	goto e
w:
	ed = 1
	bX = v + bW<<(uint(ed)%32)
	ee = (Z-bW)<<(uint(ed)%32) + 2
	if ee != 0 {
		goto bO
	}
bP:
	if 6 < Z {
		F = aM
		aO = aN
		goto i
	}
	ef = 1
	eg = 7 - Z
	if eg <= ef {
		goto bQ
	}
	eh = eg
bR:
	ei = eh << 1
	if ei == 0 {
		F = aM
		aO = aN
		goto i
	}
	base.MemoryFill(m, bX, int32(0), ei)
	F = aM
	aO = aN
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(v|s&7<<1))) = uint16(aJ)
	bT = A + aK
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bT))))
	if aL == 0 {
		goto bS
	}
	bU = 0
	if s == 7 {
		c = bU
		goto a
	}
	if aL == 58 {
		goto bN
	}
	if aL != 46 {
		c = bU
		goto a
	}
	if base.B2i32(E < 0)&base.B2i32(uint32(s) <= 5) != 0 {
		c = bU
		goto a
	}
	d9 = 1
	ea = s + d9
	jk = 0
	*(*uint16)(unsafe.Add(a, uint32(v|ea&7<<(uint(d9)%32)))) = uint16(jk)
	bV = ea
x:
	eb = 0
	ec = base.B2i32(aL == eb)
	if E < eb {
		F = A
		aO = ec
		goto i
	}
	Z = bV
	aM = A
	aN = ec
	bW = E
	goto w
y:
	dY = 4
	dZ = dX + bR<<(uint(dY)%32)
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	d1 = d0 - 48
	if 10 <= uint32(d1) {
		goto bT
	}
	d3 = d1
bU:
	d4 = dZ<<(uint(dY)%32) + d3
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(A)+3)))
	d6 = d5 - 48
	if 10 <= uint32(d6) {
		goto bV
	}
	d8 = d6
bW:
	aJ = d4<<4 + d8
	aK = 4
	goto j
bX:
	dX = dT - 87
	goto y
a1:
	dO = base.I32_extend8_s(bQ)
	dP = dO - 48
	if 10 <= uint32(dP) {
		goto bY
	}
	bR = dP
bZ:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(A)+1)))
	dS = dR - 48
	if uint32(dS) < 10 {
		dX = dS
		goto y
	}
	dT = dR | 32
	if uint32(dT-97) <= 5 {
		goto bX
	}
	aJ = bR
	aK = 1
	goto j
bY:
	dQ = dO | 32
	if 5 < uint32(dQ-97) {
		goto a3
	}
	bR = dQ - 87
	goto bZ
a2:
	Z = s
	aM = dV
	aN = bS
	bW = s
	goto w
b0:
	aJ = d4
	aK = 3
	goto j
b1:
	aJ = dZ
	aK = 2
	goto j
bT:
	d2 = d0 | 32
	if 5 < uint32(d2-97) {
		goto b1
	}
	d3 = d2 - 87
	goto bU
bV:
	d7 = d5 | 32
	if 5 < uint32(d7-97) {
		goto b0
	}
	d8 = d7 - 87
	goto bW
bS:
	if 0 <= E {
		bV = s
		goto x
	}
	if s == 7 {
		bV = s
		goto x
	}
	G = 0
	goto e
bO:
	base.MemoryCopy(m, bX-Z<<1+14, bX, ee)
	goto bP
bQ:
	eh = ef
	goto bR
bt:
	ez = bY
	eA = 1
	goto by
bu:
	bZ = aP + ex*aa
	goto bv
bw:
	ey = 3
	goto bx
bz:
	eH = b0
	eI = 1
	goto bE
bA:
	b1 = aR + eF*ab
	goto bB
bC:
	eG = 3
	goto bD
bF:
	eP = b2
	eQ = 1
	goto bK
bG:
	b3 = aT + eN*ac
	goto bH
bI:
	eO = 3
	goto bJ
bL:
	if eS == 48 {
		c = n
		goto a
	}
	jD = int32(*(*int8)(unsafe.Add(a, uint32(aU)+3)))
	eU = 48
	aV = jD - eU
	ad = 10
	eV = b4*ad + eT - eU
	jE = base.B2i32(uint32(aV) < uint32(ad))
	if uint32(aV) < uint32(ad) {
		goto b2
	}
	b5 = eV
b3:
	if 255 < uint32(b5) {
		c = n
		goto a
	}
	if uint32(aV) < uint32(ad) {
		goto b4
	}
	eW = 2
b5:
	eX = b5
	eY = eW
	goto bM
b2:
	b5 = aV + eV*ad
	goto b3
b4:
	eW = 3
	goto b5
R:
	o = 0
	jG = m.G0
	w = jG - 16
	switch int32(1) {
	case 0:
		goto b6
	case 1:
		goto b7
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 5
	J = -1
g:
	if J != 1 {
		goto aN
	}
	goto S
b:
	J = d
	goto g
b7:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if fu == 58 {
		goto b8
	}
	fv = f
b9:
	t = 0
	B = fv
	ce = fu
	H = -1
ca:
	fw = 0
	if base.B2i32(ce&255 == 58)&base.B2i32(H < fw) == fw {
		goto cb
	}
	cg = 1
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(w|t&7<<(uint(cg)%32)))) = uint16(fD)
	fE = B + cg
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fF == fD {
		goto cc
	}
	if t != 7 {
		ga = fF
		gb = fE
		gc = t
		goto z
	}
cd:
	J = 0
	goto g
b6:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	b6 = eZ - 48
	if 9 < uint32(b6) {
		d = o
		goto b
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	if 9 < uint32(e0-48) {
		goto ce
	}
	if eZ == 48 {
		d = o
		goto b
	}
	jH = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	e1 = 48
	aW = jH - e1
	ae = 10
	e2 = b6*ae + e0 - e1
	jI = base.B2i32(uint32(aW) < uint32(ae))
	if uint32(aW) < uint32(ae) {
		goto cf
	}
	b7 = e2
cg:
	if 255 < uint32(b7) {
		d = o
		goto b
	}
	if uint32(aW) < uint32(ae) {
		goto ch
	}
	e3 = 2
ci:
	e4 = b7
	e5 = e3
cj:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e4)
	aX = f + e5
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jJ != 46 {
		d = o
		goto b
	}
	e6 = aX + 1
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(e6))))
	b8 = e7 - 48
	if 9 < uint32(b8) {
		d = o
		goto b
	}
	e8 = int32(*(*int8)(unsafe.Add(a, uint32(aX)+2)))
	if 9 < uint32(e8-48) {
		goto ck
	}
	if e7 == 48 {
		d = o
		goto b
	}
	jK = int32(*(*int8)(unsafe.Add(a, uint32(aX)+3)))
	e9 = 48
	aY = jK - e9
	af = 10
	fa = b8*af + e8 - e9
	jL = base.B2i32(uint32(aY) < uint32(af))
	if uint32(aY) < uint32(af) {
		goto cl
	}
	b9 = fa
cm:
	if 255 < uint32(b9) {
		d = o
		goto b
	}
	if uint32(aY) < uint32(af) {
		goto cn
	}
	fb = 2
co:
	fc = b9
	fd = fb
cp:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(fc)
	aZ = fd + e6
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if jM != 46 {
		d = o
		goto b
	}
	fe = aZ + 1
	ff = int32(*(*int8)(unsafe.Add(a, uint32(fe))))
	ca = ff - 48
	if 9 < uint32(ca) {
		d = o
		goto b
	}
	fg = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+2)))
	if 9 < uint32(fg-48) {
		goto cq
	}
	if ff == 48 {
		d = o
		goto b
	}
	jN = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+3)))
	fh = 48
	a0 = jN - fh
	ag = 10
	fi = ca*ag + fg - fh
	jO = base.B2i32(uint32(a0) < uint32(ag))
	if uint32(a0) < uint32(ag) {
		goto cr
	}
	cb = fi
cs:
	if 255 < uint32(cb) {
		d = o
		goto b
	}
	if uint32(a0) < uint32(ag) {
		goto ct
	}
	fj = 2
cu:
	fk = cb
	fl = fj
cv:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(fk)
	a1 = fl + fe
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if jP != 46 {
		d = o
		goto b
	}
	fm = a1 + 1
	fn = int32(*(*int8)(unsafe.Add(a, uint32(fm))))
	cc = fn - 48
	if 9 < uint32(cc) {
		d = o
		goto b
	}
	fo = int32(*(*int8)(unsafe.Add(a, uint32(a1)+2)))
	if uint32(fo-48) <= 9 {
		goto cw
	}
	fs = cc
	ft = 1
cx:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(fs)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(fm+ft))))
	J = base.B2i32(jS == 0)
	goto g
ce:
	e4 = b6
	e5 = 1
	goto cj
cf:
	b7 = aW + e2*ae
	goto cg
ch:
	e3 = 3
	goto ci
ck:
	fc = b8
	fd = 1
	goto cp
cl:
	b9 = aY + fa*af
	goto cm
cn:
	fb = 3
	goto co
cq:
	fk = ca
	fl = 1
	goto cv
cr:
	cb = a0 + fi*ag
	goto cs
ct:
	fj = 3
	goto cu
cw:
	if fn == 48 {
		d = o
		goto b
	}
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(a1)+3)))
	fp = 48
	a2 = jQ - fp
	ah = 10
	fq = cc*ah + fo - fp
	jR = base.B2i32(uint32(a2) < uint32(ah))
	if uint32(a2) < uint32(ah) {
		goto cy
	}
	cd = fq
cz:
	if 255 < uint32(cd) {
		d = o
		goto b
	}
	if uint32(a2) < uint32(ah) {
		goto cA
	}
	fr = 2
cB:
	fs = cd
	ft = fr
	goto cx
cy:
	cd = a2 + fq*ah
	goto cz
cA:
	fr = 3
	goto cB
b8:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if jT == 58 {
		fv = f + 1
		goto b9
	}
	J = 0
	goto g
cC:
	p = 0
	gd = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	cm = gd - 48
	if 9 < uint32(cm) {
		d = p
		goto b
	}
	ge = int32(*(*int8)(unsafe.Add(a, uint32(I)+1)))
	if 9 < uint32(ge-48) {
		goto cD
	}
	if gd == 48 {
		d = p
		goto b
	}
	j4 = int32(*(*int8)(unsafe.Add(a, uint32(I)+2)))
	gf = 48
	a9 = j4 - gf
	aj = 10
	gg = cm*aj + ge - gf
	j5 = base.B2i32(uint32(a9) < uint32(aj))
	if uint32(a9) < uint32(aj) {
		goto cE
	}
	cn = gg
cF:
	if 255 < uint32(cn) {
		d = p
		goto b
	}
	if uint32(a9) < uint32(aj) {
		goto cG
	}
	gh = 2
cH:
	gi = cn
	gj = gh
cI:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(gi)
	ba = I + gj
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if j6 != 46 {
		d = p
		goto b
	}
	gk = ba + 1
	gl = int32(*(*int8)(unsafe.Add(a, uint32(gk))))
	co = gl - 48
	if 9 < uint32(co) {
		d = p
		goto b
	}
	gm = int32(*(*int8)(unsafe.Add(a, uint32(ba)+2)))
	if 9 < uint32(gm-48) {
		goto cJ
	}
	if gl == 48 {
		d = p
		goto b
	}
	j7 = int32(*(*int8)(unsafe.Add(a, uint32(ba)+3)))
	gn = 48
	bb = j7 - gn
	ak = 10
	gp = co*ak + gm - gn
	j8 = base.B2i32(uint32(bb) < uint32(ak))
	if uint32(bb) < uint32(ak) {
		goto cK
	}
	cp = gp
cL:
	if 255 < uint32(cp) {
		d = p
		goto b
	}
	if uint32(bb) < uint32(ak) {
		goto cM
	}
	gq = 2
cN:
	gr = cp
	gs = gq
cO:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(gr)
	bc = gs + gk
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if j9 != 46 {
		d = p
		goto b
	}
	gt = bc + 1
	gu = int32(*(*int8)(unsafe.Add(a, uint32(gt))))
	cq = gu - 48
	if 9 < uint32(cq) {
		d = p
		goto b
	}
	gv = int32(*(*int8)(unsafe.Add(a, uint32(bc)+2)))
	if 9 < uint32(gv-48) {
		goto cP
	}
	if gu == 48 {
		d = p
		goto b
	}
	ka = int32(*(*int8)(unsafe.Add(a, uint32(bc)+3)))
	gw = 48
	bd = ka - gw
	al = 10
	gx = cq*al + gv - gw
	kb = base.B2i32(uint32(bd) < uint32(al))
	if uint32(bd) < uint32(al) {
		goto cQ
	}
	cr = gx
cR:
	if 255 < uint32(cr) {
		d = p
		goto b
	}
	if uint32(bd) < uint32(al) {
		goto cS
	}
	gy = 2
cT:
	gz = cr
	gA = gy
cU:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(gz)
	be = gA + gt
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if kc != 46 {
		d = p
		goto b
	}
	gB = be + 1
	gC = int32(*(*int8)(unsafe.Add(a, uint32(gB))))
	cs = gC - 48
	if 9 < uint32(cs) {
		d = p
		goto b
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(be)+2)))
	if uint32(gD-48) <= 9 {
		goto cV
	}
	gH = cs
	gI = 1
cW:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(gH)
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(gB+gI))))
	d = base.B2i32(kf == 0)
	goto b
z:
	t = t + 1
	B = gb
	ce = ga
	H = gc
	goto ca
cX:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+1)))
	ga = j3
	gb = ch + 1
	gc = H
	goto z
k:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	k = 8
	jV = f2<<(uint(k)%32) | int32(uint32(f2)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(jV)
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	jW = f3<<(uint(k)%32) | int32(uint32(f3)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(jW)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	jX = f4<<(uint(k)%32) | int32(uint32(f4)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(jX)
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	jY = f5<<(uint(k)%32) | int32(uint32(f5)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(jY)
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	jZ = f6<<(uint(k)%32) | int32(uint32(f6)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(jZ)
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+10)))
	j0 = f7<<(uint(k)%32) | int32(uint32(f7)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(j0)
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+12)))
	j1 = f8<<(uint(k)%32) | int32(uint32(f8)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(j1)
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+14)))
	j2 = f9<<(uint(k)%32) | int32(uint32(f9)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(j2)
	if a8 == 0 {
		goto cC
	}
	J = 1
	goto g
A:
	fW = 1
	cl = w + ck<<(uint(fW)%32)
	fX = (ai-ck)<<(uint(fW)%32) + 2
	if fX != 0 {
		goto cY
	}
cZ:
	if 6 < ai {
		I = a6
		a8 = a7
		goto k
	}
	fY = 1
	fZ = 7 - ai
	if fZ <= fY {
		goto c0
	}
	f0 = fZ
c1:
	f1 = f0 << 1
	if f1 == 0 {
		I = a6
		a8 = a7
		goto k
	}
	base.MemoryFill(m, cl, int32(0), f1)
	I = a6
	a8 = a7
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(w|t&7<<1))) = uint16(a3)
	ch = B + a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if a5 == 0 {
		goto c2
	}
	ci = 0
	if t == 7 {
		d = ci
		goto b
	}
	if a5 == 58 {
		goto cX
	}
	if a5 != 46 {
		d = ci
		goto b
	}
	if base.B2i32(H < 0)&base.B2i32(uint32(t) <= 5) != 0 {
		d = ci
		goto b
	}
	fS = 1
	fT = t + fS
	jU = 0
	*(*uint16)(unsafe.Add(a, uint32(w|fT&7<<(uint(fS)%32)))) = uint16(jU)
	cj = fT
B:
	fU = 0
	fV = base.B2i32(a5 == fU)
	if H < fU {
		I = B
		a8 = fV
		goto k
	}
	ai = cj
	a6 = B
	a7 = fV
	ck = H
	goto A
C:
	fH = 4
	fI = fG + cf<<(uint(fH)%32)
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(B)+2)))
	fK = fJ - 48
	if 10 <= uint32(fK) {
		goto c3
	}
	fM = fK
c4:
	fN = fI<<(uint(fH)%32) + fM
	fO = int32(*(*int8)(unsafe.Add(a, uint32(B)+3)))
	fP = fO - 48
	if 10 <= uint32(fP) {
		goto c5
	}
	fR = fP
c6:
	a3 = fN<<4 + fR
	a4 = 4
	goto l
c7:
	fG = fC - 87
	goto C
cb:
	fx = base.I32_extend8_s(ce)
	fy = fx - 48
	if 10 <= uint32(fy) {
		goto c8
	}
	cf = fy
c9:
	fA = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	fB = fA - 48
	if uint32(fB) < 10 {
		fG = fB
		goto C
	}
	fC = fA | 32
	if uint32(fC-97) <= 5 {
		goto c7
	}
	a3 = cf
	a4 = 1
	goto l
c8:
	fz = fx | 32
	if 5 < uint32(fz-97) {
		goto cd
	}
	cf = fz - 87
	goto c9
cc:
	ai = t
	a6 = fE
	a7 = cg
	ck = t
	goto A
da:
	a3 = fN
	a4 = 3
	goto l
db:
	a3 = fI
	a4 = 2
	goto l
c3:
	fL = fJ | 32
	if 5 < uint32(fL-97) {
		goto db
	}
	fM = fL - 87
	goto c4
c5:
	fQ = fO | 32
	if 5 < uint32(fQ-97) {
		goto da
	}
	fR = fQ - 87
	goto c6
c2:
	if 0 <= H {
		cj = t
		goto B
	}
	if t == 7 {
		cj = t
		goto B
	}
	J = 0
	goto g
cY:
	base.MemoryCopy(m, cl-ai<<1+14, cl, fX)
	goto cZ
c0:
	f0 = fY
	goto c1
cD:
	gi = cm
	gj = 1
	goto cI
cE:
	cn = a9 + gg*aj
	goto cF
cG:
	gh = 3
	goto cH
cJ:
	gr = co
	gs = 1
	goto cO
cK:
	cp = bb + gp*ak
	goto cL
cM:
	gq = 3
	goto cN
cP:
	gz = cq
	gA = 1
	goto cU
cQ:
	cr = bd + gx*al
	goto cR
cS:
	gy = 3
	goto cT
cV:
	if gC == 48 {
		d = p
		goto b
	}
	kd = int32(*(*int8)(unsafe.Add(a, uint32(be)+3)))
	gE = 48
	bf = kd - gE
	am = 10
	gF = cs*am + gD - gE
	ke = base.B2i32(uint32(bf) < uint32(am))
	if uint32(bf) < uint32(am) {
		goto dc
	}
	ct = gF
dd:
	if 255 < uint32(ct) {
		d = p
		goto b
	}
	if uint32(bf) < uint32(am) {
		goto de
	}
	gG = 2
df:
	gH = ct
	gI = gG
	goto cW
dc:
	ct = bf + gF*am
	goto dd
de:
	gG = 3
	goto df
aO:
	z = -2
	goto d
aP:
	gJ = 4
	goto aQ
aR:
	gK = 6
	goto aS
aV:
	ki = 0
	*(*uint8)(unsafe.Add(a, uint32(P+ao))) = uint8(ki)
	Q = ao
	goto T
aU:
	z = -10
	goto d
aW:
	gL = -2
	goto aX
U:
	gN = *(*int32)(unsafe.Add(a, _consts[55]))
	if gN == 0 {
		gP = gM
		goto Y
	}
	cw = gN
	goto V
W:
	gO = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = gO
	bg = gO
	goto s
X:
	*(*int32)(unsafe.Add(a, _consts[55])) = cx + 1
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(kn)
	bg = ap
	goto s
Z:
	Fn28045(m, Q)
	a = m.M
	z = -2
	goto d
aa:
	gQ = R
	goto ab
ac:
	cy = T
	goto ad
ae:
	gS = gR
	goto af
ag:
	gT = R
	goto ah
t:
	Fn28045(m, Q)
	a = m.M
	iR = -10
	iS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if iS == 0 {
		z = iR
		goto d
	}
	bG = iS
dg:
	iT = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	lb = *(*int32)(unsafe.Add(a, uint32(bG)+24))
	Fn28045(m, lb)
	a = m.M
	Fn28045(m, bG)
	a = m.M
	if iT != 0 {
		bG = iT
		goto dg
	}
	z = iR
	goto d
aj:
	bj = gW
	goto ak
al:
	aq = 2
	goto am
an:
	gX = D
	goto ao
c:
	N = e
	goto f
aq:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ht == 58 {
		goto dh
	}
	hu = y
di:
	u = 0
	C = hu
	cH = ht
	K = -1
dj:
	hv = 0
	if base.B2i32(cH&255 == 58)&base.B2i32(K < hv) == hv {
		goto dk
	}
	cJ = 1
	hC = 0
	*(*uint16)(unsafe.Add(a, uint32(x|u&7<<(uint(cJ)%32)))) = uint16(hC)
	hD = C + cJ
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if hE == hC {
		goto dl
	}
	if u != 7 {
		h9 = hE
		ia = hD
		ib = u
		goto D
	}
dm:
	N = 0
	goto f
ap:
	gY = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	cz = gY - 48
	if 9 < uint32(cz) {
		e = q
		goto c
	}
	gZ = int32(*(*int8)(unsafe.Add(a, uint32(y)+1)))
	if 9 < uint32(gZ-48) {
		goto dn
	}
	if gY == 48 {
		e = q
		goto c
	}
	kq = int32(*(*int8)(unsafe.Add(a, uint32(y)+2)))
	g0 = 48
	bk = kq - g0
	ar = 10
	g1 = cz*ar + gZ - g0
	kr = base.B2i32(uint32(bk) < uint32(ar))
	if uint32(bk) < uint32(ar) {
		goto do
	}
	cA = g1
dp:
	if 255 < uint32(cA) {
		e = q
		goto c
	}
	if uint32(bk) < uint32(ar) {
		goto dq
	}
	g2 = 2
dr:
	g3 = cA
	g4 = g2
ds:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g3)
	bl = y + g4
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if ks != 46 {
		e = q
		goto c
	}
	g5 = bl + 1
	g6 = int32(*(*int8)(unsafe.Add(a, uint32(g5))))
	cB = g6 - 48
	if 9 < uint32(cB) {
		e = q
		goto c
	}
	g7 = int32(*(*int8)(unsafe.Add(a, uint32(bl)+2)))
	if 9 < uint32(g7-48) {
		goto dt
	}
	if g6 == 48 {
		e = q
		goto c
	}
	kt = int32(*(*int8)(unsafe.Add(a, uint32(bl)+3)))
	g8 = 48
	bm = kt - g8
	as = 10
	g9 = cB*as + g7 - g8
	ku = base.B2i32(uint32(bm) < uint32(as))
	if uint32(bm) < uint32(as) {
		goto du
	}
	cC = g9
dv:
	if 255 < uint32(cC) {
		e = q
		goto c
	}
	if uint32(bm) < uint32(as) {
		goto dw
	}
	ha = 2
dx:
	hb = cC
	hc = ha
dy:
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(hb)
	bn = hc + g5
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if kv != 46 {
		e = q
		goto c
	}
	hd = bn + 1
	he = int32(*(*int8)(unsafe.Add(a, uint32(hd))))
	cD = he - 48
	if 9 < uint32(cD) {
		e = q
		goto c
	}
	hf = int32(*(*int8)(unsafe.Add(a, uint32(bn)+2)))
	if 9 < uint32(hf-48) {
		goto dz
	}
	if he == 48 {
		e = q
		goto c
	}
	kw = int32(*(*int8)(unsafe.Add(a, uint32(bn)+3)))
	hg = 48
	bo = kw - hg
	at = 10
	hh = cD*at + hf - hg
	kx = base.B2i32(uint32(bo) < uint32(at))
	if uint32(bo) < uint32(at) {
		goto dA
	}
	cE = hh
dB:
	if 255 < uint32(cE) {
		e = q
		goto c
	}
	if uint32(bo) < uint32(at) {
		goto dC
	}
	hi = 2
dD:
	hj = cE
	hk = hi
dE:
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(hj)
	bp = hk + hd
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if ky != 46 {
		e = q
		goto c
	}
	hl = bp + 1
	hm = int32(*(*int8)(unsafe.Add(a, uint32(hl))))
	cF = hm - 48
	if 9 < uint32(cF) {
		e = q
		goto c
	}
	hn = int32(*(*int8)(unsafe.Add(a, uint32(bp)+2)))
	if uint32(hn-48) <= 9 {
		goto dF
	}
	hr = cF
	hs = 1
dG:
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(hr)
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(hl+hs))))
	N = base.B2i32(kB == 0)
	goto f
dn:
	g3 = cz
	g4 = 1
	goto ds
do:
	cA = bk + g1*ar
	goto dp
dq:
	g2 = 3
	goto dr
dt:
	hb = cB
	hc = 1
	goto dy
du:
	cC = bm + g9*as
	goto dv
dw:
	ha = 3
	goto dx
dz:
	hj = cD
	hk = 1
	goto dE
dA:
	cE = bo + hh*at
	goto dB
dC:
	hi = 3
	goto dD
dF:
	if hm == 48 {
		e = q
		goto c
	}
	kz = int32(*(*int8)(unsafe.Add(a, uint32(bp)+3)))
	ho = 48
	bq = kz - ho
	au = 10
	hp = cF*au + hn - ho
	kA = base.B2i32(uint32(bq) < uint32(au))
	if uint32(bq) < uint32(au) {
		goto dH
	}
	cG = hp
dI:
	if 255 < uint32(cG) {
		e = q
		goto c
	}
	if uint32(bq) < uint32(au) {
		goto dJ
	}
	hq = 2
dK:
	hr = cG
	hs = hq
	goto dG
dH:
	cG = bq + hp*au
	goto dI
dJ:
	hq = 3
	goto dK
dh:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if kC == 58 {
		hu = y + 1
		goto di
	}
	N = 0
	goto f
dL:
	r = 0
	ic = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	cP = ic - 48
	if 9 < uint32(cP) {
		e = r
		goto c
	}
	id = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	if 9 < uint32(id-48) {
		goto dM
	}
	if ic == 48 {
		e = r
		goto c
	}
	kN = int32(*(*int8)(unsafe.Add(a, uint32(L)+2)))
	ie = 48
	bx = kN - ie
	aw = 10
	ig = cP*aw + id - ie
	kO = base.B2i32(uint32(bx) < uint32(aw))
	if uint32(bx) < uint32(aw) {
		goto dN
	}
	cQ = ig
dO:
	if 255 < uint32(cQ) {
		e = r
		goto c
	}
	if uint32(bx) < uint32(aw) {
		goto dP
	}
	ih = 2
dQ:
	ii = cQ
	ij = ih
dR:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(ii)
	by = L + ij
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if kP != 46 {
		e = r
		goto c
	}
	ik = by + 1
	il = int32(*(*int8)(unsafe.Add(a, uint32(ik))))
	cR = il - 48
	if 9 < uint32(cR) {
		e = r
		goto c
	}
	im = int32(*(*int8)(unsafe.Add(a, uint32(by)+2)))
	if 9 < uint32(im-48) {
		goto dS
	}
	if il == 48 {
		e = r
		goto c
	}
	kQ = int32(*(*int8)(unsafe.Add(a, uint32(by)+3)))
	in = 48
	bz = kQ - in
	ax = 10
	io = cR*ax + im - in
	kR = base.B2i32(uint32(bz) < uint32(ax))
	if uint32(bz) < uint32(ax) {
		goto dT
	}
	cS = io
dU:
	if 255 < uint32(cS) {
		e = r
		goto c
	}
	if uint32(bz) < uint32(ax) {
		goto dV
	}
	ip = 2
dW:
	iq = cS
	ir = ip
dX:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(iq)
	bA = ir + ik
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if kS != 46 {
		e = r
		goto c
	}
	is = bA + 1
	it = int32(*(*int8)(unsafe.Add(a, uint32(is))))
	cT = it - 48
	if 9 < uint32(cT) {
		e = r
		goto c
	}
	iu = int32(*(*int8)(unsafe.Add(a, uint32(bA)+2)))
	if 9 < uint32(iu-48) {
		goto dY
	}
	if it == 48 {
		e = r
		goto c
	}
	kT = int32(*(*int8)(unsafe.Add(a, uint32(bA)+3)))
	iv = 48
	bB = kT - iv
	ay = 10
	iw = cT*ay + iu - iv
	kU = base.B2i32(uint32(bB) < uint32(ay))
	if uint32(bB) < uint32(ay) {
		goto dZ
	}
	cU = iw
d0:
	if 255 < uint32(cU) {
		e = r
		goto c
	}
	if uint32(bB) < uint32(ay) {
		goto d1
	}
	ix = 2
d2:
	iy = cU
	iz = ix
d3:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(iy)
	bC = iz + is
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if kV != 46 {
		e = r
		goto c
	}
	iA = bC + 1
	iB = int32(*(*int8)(unsafe.Add(a, uint32(iA))))
	cV = iB - 48
	if 9 < uint32(cV) {
		e = r
		goto c
	}
	iC = int32(*(*int8)(unsafe.Add(a, uint32(bC)+2)))
	if uint32(iC-48) <= 9 {
		goto d4
	}
	iG = cV
	iH = 1
d5:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(iG)
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(iA+iH))))
	e = base.B2i32(kY == 0)
	goto c
D:
	u = u + 1
	C = ia
	cH = h9
	K = ib
	goto dj
d6:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+1)))
	h9 = kM
	ia = cK + 1
	ib = K
	goto D
m:
	h1 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	l = 8
	kE = h1<<(uint(l)%32) | int32(uint32(h1)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(kE)
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	kF = h2<<(uint(l)%32) | int32(uint32(h2)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(kF)
	h3 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	kG = h3<<(uint(l)%32) | int32(uint32(h3)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(kG)
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	kH = h4<<(uint(l)%32) | int32(uint32(h4)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(kH)
	h5 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+8)))
	kI = h5<<(uint(l)%32) | int32(uint32(h5)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(kI)
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	kJ = h6<<(uint(l)%32) | int32(uint32(h6)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(kJ)
	h7 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	kK = h7<<(uint(l)%32) | int32(uint32(h7)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(kK)
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+14)))
	kL = h8<<(uint(l)%32) | int32(uint32(h8)>>(uint(l)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(kL)
	if bw == 0 {
		goto dL
	}
	N = 1
	goto f
E:
	hV = 1
	cO = x + cN<<(uint(hV)%32)
	hW = (av-cN)<<(uint(hV)%32) + 2
	if hW != 0 {
		goto d7
	}
d8:
	if 6 < av {
		L = bu
		bw = bv
		goto m
	}
	hX = 1
	hY = 7 - av
	if hY <= hX {
		goto d9
	}
	hZ = hY
ea:
	h0 = hZ << 1
	if h0 == 0 {
		L = bu
		bw = bv
		goto m
	}
	base.MemoryFill(m, cO, int32(0), h0)
	L = bu
	bw = bv
	goto m
n:
	*(*uint16)(unsafe.Add(a, uint32(x|u&7<<1))) = uint16(br)
	cK = C + bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if bt == 0 {
		goto eb
	}
	cL = 0
	if u == 7 {
		e = cL
		goto c
	}
	if bt == 58 {
		goto d6
	}
	if bt != 46 {
		e = cL
		goto c
	}
	if base.B2i32(K < 0)&base.B2i32(uint32(u) <= 5) != 0 {
		e = cL
		goto c
	}
	hR = 1
	hS = u + hR
	kD = 0
	*(*uint16)(unsafe.Add(a, uint32(x|hS&7<<(uint(hR)%32)))) = uint16(kD)
	cM = hS
F:
	hT = 0
	hU = base.B2i32(bt == hT)
	if K < hT {
		L = C
		bw = hU
		goto m
	}
	av = cM
	bu = C
	bv = hU
	cN = K
	goto E
G:
	hG = 4
	hH = hF + cI<<(uint(hG)%32)
	hI = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	hJ = hI - 48
	if 10 <= uint32(hJ) {
		goto ec
	}
	hL = hJ
ed:
	hM = hH<<(uint(hG)%32) + hL
	hN = int32(*(*int8)(unsafe.Add(a, uint32(C)+3)))
	hO = hN - 48
	if 10 <= uint32(hO) {
		goto ee
	}
	hQ = hO
ef:
	br = hM<<4 + hQ
	bs = 4
	goto n
eg:
	hF = hB - 87
	goto G
dk:
	hw = base.I32_extend8_s(cH)
	hx = hw - 48
	if 10 <= uint32(hx) {
		goto eh
	}
	cI = hx
ei:
	hz = int32(*(*int8)(unsafe.Add(a, uint32(C)+1)))
	hA = hz - 48
	if uint32(hA) < 10 {
		hF = hA
		goto G
	}
	hB = hz | 32
	if uint32(hB-97) <= 5 {
		goto eg
	}
	br = cI
	bs = 1
	goto n
eh:
	hy = hw | 32
	if 5 < uint32(hy-97) {
		goto dm
	}
	cI = hy - 87
	goto ei
dl:
	av = u
	bu = hD
	bv = cJ
	cN = u
	goto E
ej:
	br = hM
	bs = 3
	goto n
ek:
	br = hH
	bs = 2
	goto n
ec:
	hK = hI | 32
	if 5 < uint32(hK-97) {
		goto ek
	}
	hL = hK - 87
	goto ed
ee:
	hP = hN | 32
	if 5 < uint32(hP-97) {
		goto ej
	}
	hQ = hP - 87
	goto ef
eb:
	if 0 <= K {
		cM = u
		goto F
	}
	if u == 7 {
		cM = u
		goto F
	}
	N = 0
	goto f
d7:
	base.MemoryCopy(m, cO-av<<1+14, cO, hW)
	goto d8
d9:
	hZ = hX
	goto ea
dM:
	ii = cP
	ij = 1
	goto dR
dN:
	cQ = bx + ig*aw
	goto dO
dP:
	ih = 3
	goto dQ
dS:
	iq = cR
	ir = 1
	goto dX
dT:
	cS = bz + io*ax
	goto dU
dV:
	ip = 3
	goto dW
dY:
	iy = cT
	iz = 1
	goto d3
dZ:
	cU = bB + iw*ay
	goto d0
d1:
	ix = 3
	goto d2
d4:
	if iB == 48 {
		e = r
		goto c
	}
	kW = int32(*(*int8)(unsafe.Add(a, uint32(bC)+3)))
	iD = 48
	bD = kW - iD
	az = 10
	iE = cV*az + iC - iD
	kX = base.B2i32(uint32(bD) < uint32(az))
	if uint32(bD) < uint32(az) {
		goto el
	}
	cW = iE
em:
	if 255 < uint32(cW) {
		e = r
		goto c
	}
	if uint32(bD) < uint32(az) {
		goto en
	}
	iF = 2
eo:
	iG = cW
	iH = iF
	goto d5
el:
	cW = bD + iE*az
	goto em
en:
	iF = 3
	goto eo
ar:
	lc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = ld
	iJ = 2
	iK = 32
	goto as
at:
	le = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = lf
	iN = 2
	iO = 32
	goto au
aw:
	iP = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = iP
	bF = iP
	goto u
ax:
	*(*int32)(unsafe.Add(a, _consts[55])) = c0 + 1
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(k9)
	bF = aA
	goto u
ay:
	z = -2
	goto d
az:
	la = Fn28022(m, f)
	a = m.M
	c2 = la + 1
	c3 = Fn28044(m, c2)
	a = m.M
	if c3 == 0 {
		goto H
	}
	if c2 == 0 {
		goto H
	}
	base.MemoryCopy(m, c3, f, c2)
H:
	*(*int32)(unsafe.Add(a, uint32(c1)+24)) = c3
	goto aA
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, d, e, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a6, a1, a2, a3, a4, a5 int32
	b = l0 + l2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = l1 + l2
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != g {
		goto a
	}
	h = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+h))))
	if i != j {
		goto b
	}
	k = 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+k))))
	if l != n {
		goto c
	}
	o = 3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	if p != q {
		goto d
	}
	r = 4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	if s != t {
		goto e
	}
	u = 5
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+u))))
	if v != w {
		goto f
	}
	x = 6
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+x))))
	if y != z {
		goto g
	}
	A = 7
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b+A))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if B != C {
		goto h
	}
	D = 8
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b+D))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	if E != F {
		goto i
	}
	G = 9
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+G))))
	if H != I {
		goto j
	}
	J = 10
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c+J))))
	if K != L {
		goto k
	}
	N = 11
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+N))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c+N))))
	if O != P {
		goto l
	}
	Q = 12
	d = l0 + Q
	e = l1 + Q
	R = l4 + 16
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+l2))))
	if S != T {
		goto n
	}
	U = 1
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l3+d<<(uint(U)%32)))))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l3+e<<(uint(U)%32)))))
	if V != W {
		goto o
	}
	X = 1
	Y = d + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+Y))))
	aa = e + X
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aa))))
	if Z != ab {
		goto p
	}
	ac = 1
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l3+Y<<(uint(ac)%32)))))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aa<<(uint(ac)%32)))))
	if ad != ae {
		goto q
	}
	af = 2
	ag = d + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ag))))
	ai = e + af
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ai))))
	if ah != aj {
		goto r
	}
	ak = 1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l3+ag<<(uint(ak)%32)))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l3+ai<<(uint(ak)%32)))))
	if al != am {
		goto s
	}
	an = 3
	ao = d + an
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ao))))
	aq = e + an
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aq))))
	if ap != ar {
		goto t
	}
	as = 1
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l3+ao<<(uint(as)%32)))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aq<<(uint(as)%32)))))
	if at != au {
		goto u
	}
	av = 4
	aw = d + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aw))))
	ay = e + av
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2+ay))))
	if ax != az {
		goto v
	}
	aA = 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aw<<(uint(aA)%32)))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l3+ay<<(uint(aA)%32)))))
	if aB != aC {
		goto w
	}
	aD = 5
	aE = d + aD
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aE))))
	aG = e + aD
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aG))))
	if aF != aH {
		goto x
	}
	aI = 1
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aE<<(uint(aI)%32)))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aG<<(uint(aI)%32)))))
	if aJ != aK {
		goto y
	}
	aL = 6
	aM = d + aL
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aM))))
	aO = e + aL
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aO))))
	if aN != aP {
		goto z
	}
	aQ = 1
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aM<<(uint(aQ)%32)))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aO<<(uint(aQ)%32)))))
	if aR != aS {
		goto A
	}
	aT = 7
	aU = d + aT
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aU))))
	aW = e + aT
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aW))))
	if aV != aX {
		goto B
	}
	aY = 1
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aU<<(uint(aY)%32)))))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(l3+aW<<(uint(aY)%32)))))
	if aZ != a0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = a6 - 1
	a1 = e + 8
	if uint32(l4) <= uint32(a1) {
		goto D
	}
	a2 = 0
E:
	a3 = d + 8
	if uint32(l4) <= uint32(a3) {
		goto F
	}
	a4 = 0
G:
	a5 = R - 8
	if 7 < a5 {
		d = a3 - a4
		e = a1 - a2
		R = a5
		goto m
	}
	return 0
a:
	return base.B2i32(uint32(g) < uint32(f))
b:
	return base.B2i32(uint32(j) < uint32(i))
c:
	return base.B2i32(uint32(n) < uint32(l))
d:
	return base.B2i32(uint32(q) < uint32(p))
e:
	return base.B2i32(uint32(t) < uint32(s))
f:
	return base.B2i32(uint32(w) < uint32(v))
g:
	return base.B2i32(uint32(z) < uint32(y))
h:
	return base.B2i32(uint32(C) < uint32(B))
i:
	return base.B2i32(uint32(F) < uint32(E))
j:
	return base.B2i32(uint32(I) < uint32(H))
k:
	return base.B2i32(uint32(L) < uint32(K))
l:
	return base.B2i32(uint32(P) < uint32(O))
n:
	return base.B2i32(uint32(T) < uint32(S))
o:
	return base.B2i32(uint32(W) < uint32(V))
p:
	return base.B2i32(uint32(ab) < uint32(Z))
q:
	return base.B2i32(uint32(ae) < uint32(ad))
r:
	return base.B2i32(uint32(aj) < uint32(ah))
s:
	return base.B2i32(uint32(am) < uint32(al))
t:
	return base.B2i32(uint32(ar) < uint32(ap))
u:
	return base.B2i32(uint32(au) < uint32(at))
v:
	return base.B2i32(uint32(az) < uint32(ax))
w:
	return base.B2i32(uint32(aC) < uint32(aB))
x:
	return base.B2i32(uint32(aH) < uint32(aF))
y:
	return base.B2i32(uint32(aK) < uint32(aJ))
z:
	return base.B2i32(uint32(aP) < uint32(aN))
A:
	return base.B2i32(uint32(aS) < uint32(aR))
B:
	return base.B2i32(uint32(aX) < uint32(aV))
C:
	return base.B2i32(uint32(a0) < uint32(aZ))
D:
	a2 = l4
	goto E
F:
	a4 = l4
	goto G
}
func Fn12848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var N, i, B, b, l, O, ah, x, ai, P, aj, Q, s, n, C, y int32
	var R, D, ak, al, am, S, an, ao, ap, j, k, aq, ar, T, U, o int32
	var as, V, at, p, d, E, W, t, F, au, G, X, av, aw, ax, ay int32
	var az, Y, aA, aB, aC, H, aD, Z, c, I, aE, q, h, J, e, aa int32
	var z, ab, aF, aG, aH, ac, aI, aJ, aK, ad, aL, ae, aM, f, g, u int32
	var r, K, A, af, L, aN, aO, aP, ag, aQ, aR, aS, v, w int32
	N = 0
	if l0 == N {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= 0 {
		goto a
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == B {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l == 0 {
		goto f
	}
	if l1 != 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = ah
j:
	if l5 != 0 {
		goto k
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q <= 0 {
		goto m
	}
	s = Q
	n = 0
	C = 1
	y = N
n:
	R = s + 1
	D = *(*int32)(unsafe.Add(a, uint32(l+4+(y+x<<2*R))))
	if D <= 0 {
		j = s
		k = n
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ak < D {
		j = s
		k = n
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l+(D-1)*R<<2)))
	if al == 4 {
		j = s
		k = n
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = am + S
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(an+y)))
	*(*int32)(unsafe.Add(a, uint32(l4+n<<2))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j = ap
	k = n + S
d:
	if j <= C {
		goto o
	}
	if k < i {
		s = j
		n = k
		C = C + 1
		y = y + 4
		goto n
	}
o:
	if j <= 0 {
		goto a
	}
	if i <= k {
		goto a
	}
	u = j
	r = k
	K = 1
	A = 0
p:
	af = u + 1
	L = *(*int32)(unsafe.Add(a, uint32(l+4+(A+x<<2*af))))
	if L <= 0 {
		v = u
		w = r
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aN < L {
		v = u
		w = r
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l+(L-1)*af<<2)))
	if aO != 4 {
		v = u
		w = r
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aP + ag
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+A)))
	*(*int32)(unsafe.Add(a, uint32(l4+r<<2))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	v = aS
	w = r + ag
e:
	if v <= K {
		goto a
	}
	if w < i {
		u = v
		r = w
		K = K + 1
		A = A + 4
		goto p
	}
a:
	return
f:
	if l5 != 0 {
		goto q
	}
r:
	if l1 != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U == 0 {
		goto a
	}
	o = U
t:
	as = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if as <= 0 {
		goto u
	}
	if l1 != 0 {
		goto v
	}
	V = 44
w:
	at = *(*int32)(unsafe.Add(a, uint32(o)+28))
	p = at
	d = 0
	E = 1
x:
	W = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if W < 0 {
		c = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if t == 0 {
		c = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if F == 0 {
		c = d
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if au&-2 == 1193046 {
		c = d
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if 0 <= G {
		goto y
	}
	if b == 0 {
		c = d
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(az+W<<2)))
	if Y == 0 {
		c = d
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aA == 4 {
		c = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if aB == 0 {
		H = F
		goto g
	}
z:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+24))
	H = aC
g:
	*(*int32)(unsafe.Add(a, uint32(l4+d<<2))) = H
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + Z
	c = d + Z
b:
	I = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if E < I {
		goto A
	}
B:
	if I <= 0 {
		goto a
	}
	if i <= c {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+28))
	q = aE
	h = I
	J = 1
	e = c
C:
	aa = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aa < 0 {
		f = h
		g = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if z == 0 {
		f = h
		g = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ab == 0 {
		f = h
		g = e
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if aF&-2 == 1193046 {
		f = h
		g = e
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if 0 <= aG {
		f = h
		g = e
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(aH+aa<<2)))
	if ac == 0 {
		f = h
		g = e
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aI != 4 {
		f = h
		g = e
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if aJ != 0 {
		goto D
	}
	ad = ab
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = aL + ae
	*(*int32)(unsafe.Add(a, uint32(l4+e<<2))) = ad
	aM = *(*int32)(unsafe.Add(a, uint32(o)+24))
	f = aM
	g = e + ae
c:
	if f <= J {
		goto a
	}
	if g < i {
		q = q + 20
		h = f
		J = J + 1
		e = g
		goto C
	}
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if O != -1 {
		x = O
		goto j
	}
	goto a
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	P = 2
	aj = *(*int32)(unsafe.Add(a, uint32(l+(ai+1)*x<<(uint(P)%32))))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(aj == P)
	goto l
m:
	return
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = base.B2i32(ar == 2)
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if T == 0 {
		goto a
	}
	o = T
	goto t
u:
	return
v:
	V = 84
	goto w
y:
	if b == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+G<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(X+G<<3)+4))
	if ax <= aw {
		c = d
		goto b
	}
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ay != 0 {
		goto z
	}
	H = F
	goto g
A:
	if c < i {
		p = p + 20
		d = c
		E = E + 1
		goto x
	}
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(z)+24))
	ad = aK
	goto E
}
func Fn14076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, i, S, T, U, V, W, X, Y, Z, aa, ab, l, ac, ad, n int32
	var ae, af, ag, ah, ai, aj, ak, o, j, al, p, d, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, q, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, r, s, aM, t, e, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, u, a0, a1, v, a2, a3, k int32
	var a4, w, f, x, a5, a6, a7, y, z, a8, a9, ba, bb, bc, A, bd int32
	var be, B, bf, bg, C, bh, D, E, g, bi, bj, bk, F, G, H, bl int32
	var bm, I, h, bn, bo, bp, J, K, L, bq, br, N, bs, bt, bu, O int32
	var c, P, bv, bw, b int32
	var bx, Q int64
	_ = bv
	R = m.G0
	i = R - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch S - 21 {
	case 0:
		goto p
	default:
	case 2:
		goto q
	case 3:
		goto r
	case 7:
		goto s
	case 8:
		goto t
	case 16:
		goto u
	case 18:
		goto h
	case 19:
		goto v
	case 20:
		goto w
	case 25:
		goto x
	}
a:
	b = 2
c:
	m.G0 = i + 16
	return b
u:
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(A)+116))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+40)))
	if be&8 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 772 {
		goto e
	}
	if B == 65536 {
		goto e
	}
	bf = Fn14006(m, l0)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf == 1 {
		goto e
	}
	C = 4
	if l0 != 0 {
		goto y
	}
	c = 1
d:
	if c != 5 {
		b = C
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[22]))
	if base.B2i32(P != 64)&base.B2i32(P != 15) != 0 {
		b = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	goto a
x:
	a9 = Fn14006(m, l0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 1 {
		goto z
	}
	bb = Fn13752(m, l0, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	if bb != 0 {
		goto a
	}
	b = 0
	goto c
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if a3 != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+116))
	w = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+1952))
	if f&1 == 0 {
		goto f
	}
	if w&8 != 0 {
		goto g
	}
	if f&8 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x < 772 {
		goto g
	}
	if x == 65536 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if a5 != 3 {
		goto f
	}
g:
	if f&4 != 0 {
		goto A
	}
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	y = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if y&80 != 0 {
		goto f
	}
	if base.B2i32(y&4 == 0)|int32(uint32(f&2)>>1) != 0 {
		goto a
	}
f:
	if w&8 != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if z < 772 {
		goto i
	}
	if z == 65536 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if a8&1 == 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = 0
	goto a
s:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if aX == 3 {
		goto C
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(u)+116))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+40)))
	if a1&8 != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 772 {
		goto j
	}
	if v == 65536 {
		goto j
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if a2&1 == 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2260)) = 0
	goto a
v:
	aK = Fn14006(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if aK != 1 {
		goto D
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+116))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+40)))
	if aM&8 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if t < 772 {
		goto a
	}
	if t == 65536 {
		goto a
	}
	e = 0
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l0+1144, l0+1080, e, i+12)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	if aO == 0 {
		b = e
		goto c
	}
	aQ = Fn13749(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		b = e
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+116))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l0, 290)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	if aV != 0 {
		goto a
	}
	b = e
	goto c
t:
	aI = Fn14006(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 1 {
		goto a
	}
	b = 4
	goto c
h:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ai == 1 {
		goto E
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(o)+116))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(j)+40)))
	if al&8 != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p < 772 {
		goto k
	}
	if p == 65536 {
		goto k
	}
	d = 0
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		b = d
		goto c
	}
	ap = Fn13748(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		b = d
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+116))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l0, 162)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	if au == 0 {
		b = d
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if aw != 2 {
		goto F
	}
G:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	q = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	if q == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[q].(func(*base.Module, int32, int32))(m, aD, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
r:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+116))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+40)))
	if ad&8 != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n < 772 {
		goto a
	}
	if n == 65536 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(l0)+2008))
	Q = bx & 1048576
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ae == 1 {
		goto H
	}
	if Q == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if ah != 2 {
		goto a
	}
	goto h
q:
	X = Fn14006(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 1 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if Z == 256 {
		goto m
	}
	aa = Fn13423(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto m
	}
	b = 0
	goto c
p:
	T = Fn14006(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if T != 1 {
		goto J
	}
	V = Fn13423(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		goto a
	}
	b = 0
	goto c
b:
	return 0
J:
	b = 4
	goto c
I:
	b = 4
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = 1
	goto a
H:
	if Q != 0 {
		goto a
	}
	af = Fn14006(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 1 {
		goto a
	}
	b = 4
	goto c
E:
	aj = Fn14006(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto a
	}
	b = 4
	goto c
k:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aG = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, l0, 34)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if aG != 0 {
		goto a
	}
	b = 0
	goto c
F:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, 161)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA == 0 {
		b = d
		goto c
	}
	goto G
D:
	b = 4
	goto c
C:
	aY = Fn14006(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 1 {
		goto a
	}
	b = 4
	goto c
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+2632))
	if 0 < a6 {
		goto f
	}
	goto B
z:
	b = 4
	goto c
e:
	bv = Fn15033(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	goto a
y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bh != 0 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	switch D - 1 {
	case 0:
		O = D
		goto n
	case 1:
		goto l
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if E == 3 {
		goto L
	}
	I = E
M:
	if I == 2 {
		goto N
	}
O:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = br - 4
	if uint32(N) < 5 {
		goto P
	}
o:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bs&2 == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if bt != 0 {
		goto l
	}
	c = 6
	goto d
n:
	c = O
	goto d
K:
	c = 1
	goto d
P:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[63]))))
	O = bu
	goto n
l:
	c = 5
	goto d
L:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bi = Fn14302(m, g, 1)
	a = m.M
	if bi != 0 {
		goto Q
	}
	bj = Fn14302(m, g, 2)
	a = m.M
	if bj != 0 {
		goto R
	}
	bk = Fn14302(m, g, 4)
	a = m.M
	if bk != 0 {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bl != 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = bm
	goto M
Q:
	c = 2
	goto d
R:
	c = 3
	goto d
S:
	F = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if F == 3 {
		goto T
	}
	G = 5
U:
	if F == 2 {
		goto V
	}
	H = G
W:
	c = H
	goto d
T:
	G = 8
	goto U
V:
	H = 7
	goto W
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	bn = Fn14302(m, h, 2)
	a = m.M
	if bn != 0 {
		goto X
	}
	bo = Fn14302(m, h, 1)
	a = m.M
	if bo != 0 {
		goto Y
	}
	bp = Fn14302(m, h, 4)
	a = m.M
	if bp != 0 {
		goto Z
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		goto o
	}
	goto O
X:
	c = 3
	goto d
Y:
	c = 2
	goto d
Z:
	J = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if J == 3 {
		goto aa
	}
	K = 5
ab:
	if J == 2 {
		goto ac
	}
	L = K
ad:
	c = L
	goto d
aa:
	K = 8
	goto ab
ac:
	L = 7
	goto ad
}
func Fn15420(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, aS, b, aT, aU, aV, aW, aX, aY, aZ, l, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, a0, T, k, n, a1, U, a2, V int32
	var i, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, W int64
	var e, o, h, d, c, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, j, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, az, bh, bi, aA, bj, f, bk, aB, bl, bm, aC, bn, bo, aD int64
	var bp, bq, aE, br, bs, aF, bt, bu, aG, bv, bw, aH, bx, by, aI, bz int64
	var bA, aJ, bB, bC, aK, bD, bE, aL, bF, bG, aM, bH, bI, aN, aO, bJ int64
	var aP, bK, aQ, aR int64
	_ = a0
	g = 0
	i = 0
	aS = m.G0
	b = aS + -64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	a8 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	a9 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	bc = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	bd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bf = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bg = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = g
	W = i
	p = g
	q = aT
	r = aU
	s = aV
	t = aW
	u = aX
	v = aY
	w = aZ
	x = g
	y = g
	z = g
	A = g
	B = g
	C = g
	for {
		e = int64(*(*uint32)(unsafe.Add(a, uint32(l1+l))))
		o = base.I64_extend_i32_u(p) + bg*e
		h = base.I64_extend_i32_u(base.I32_wrap_i64(o) * -1366193211)
		d = 4294967295
		c = 32
		X = base.I64_extend_i32_u(w) + int64(uint64(o)>>(uint(c)%64)) + e*bf
		Y = int64(uint64(h*2874688755+o&d)>>(uint(c)%64)) + X&d + h*595116690
		Z = base.I64_extend_i32_u(C) + int64(uint64(X)>>(uint(c)%64)) + e*be
		aa = int64(uint64(Y)>>(uint(c)%64)) + Z&d + h*2378534741
		ab = base.I64_extend_i32_u(v) + int64(uint64(Z)>>(uint(c)%64)) + e*bd
		ac = int64(uint64(aa)>>(uint(c)%64)) + ab&d + h*560775794
		ad = base.I64_extend_i32_u(B) + int64(uint64(ab)>>(uint(c)%64)) + e*bc
		ae = int64(uint64(ac)>>(uint(c)%64)) + ad&d + h*2933274256
		af = base.I64_extend_i32_u(u) + int64(uint64(ad)>>(uint(c)%64)) + e*bb
		ag = int64(uint64(ae)>>(uint(c)%64)) + af&d + h*3293502281
		ah = base.I64_extend_i32_u(A) + int64(uint64(af)>>(uint(c)%64)) + e*ba
		ai = int64(uint64(ag)>>(uint(c)%64)) + ah&d + h*2093622249
		aj = base.I64_extend_i32_u(t) + int64(uint64(ah)>>(uint(c)%64)) + e*a9
		j = h * d
		ak = int64(uint64(ai)>>(uint(c)%64)) + aj&d + j
		al = base.I64_extend_i32_u(z) + int64(uint64(aj)>>(uint(c)%64)) + e*a8
		am = int64(uint64(ak)>>(uint(c)%64)) + al&d + j
		an = base.I64_extend_i32_u(s) + int64(uint64(al)>>(uint(c)%64)) + e*a7
		ao = int64(uint64(am)>>(uint(c)%64)) + an&d + j
		ap = base.I64_extend_i32_u(y) + int64(uint64(an)>>(uint(c)%64)) + e*a6
		aq = int64(uint64(ao)>>(uint(c)%64)) + ap&d + j
		ar = base.I64_extend_i32_u(r) + int64(uint64(ap)>>(uint(c)%64)) + e*a5
		as = int64(uint64(aq)>>(uint(c)%64)) + ar&d + j
		at = base.I64_extend_i32_u(x) + int64(uint64(ar)>>(uint(c)%64)) + e*a4
		au = int64(uint64(as)>>(uint(c)%64)) + at&d + j
		av = base.I64_extend_i32_u(q) + int64(uint64(at)>>(uint(c)%64)) + e*a3
		aw = int64(uint64(au)>>(uint(c)%64)) + av&d + h*1073741823
		ax = int64(uint64(av) >> (uint(c) % 64))
		ay = int64(uint64(aw)>>(uint(c)%64)) + W + ax
		az = int64(uint64(ay) >> (uint(c) % 64))
		D = base.I32_wrap_i64(Y)
		E = base.I32_wrap_i64(aa)
		F = base.I32_wrap_i64(ac)
		G = base.I32_wrap_i64(ae)
		H = base.I32_wrap_i64(ag)
		I = base.I32_wrap_i64(ai)
		J = base.I32_wrap_i64(ak)
		K = base.I32_wrap_i64(am)
		L = base.I32_wrap_i64(ao)
		N = base.I32_wrap_i64(aq)
		O = base.I32_wrap_i64(as)
		P = base.I32_wrap_i64(au)
		Q = base.I32_wrap_i64(aw)
		R = base.I32_wrap_i64(ay)
		S = l + 4
		if S != 56 {
			l = S
			W = az
			p = D
			q = R
			r = P
			s = N
			t = K
			u = I
			v = G
			w = E
			x = Q
			y = O
			z = L
			A = J
			B = H
			C = F
			continue
		}
		break
		break
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	a0 = 23417424
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	bi = int64(*(*uint32)(unsafe.Add(a, _consts[64])))
	aA = bh - bi
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aA)
	bj = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	f = 32
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[65])))
	aB = bj + aA>>(uint(f)%64) - bk
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(aB)
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	bm = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aC = bl + aB>>(uint(f)%64) - bm
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(aC)
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[67])))
	aD = bn + aC>>(uint(f)%64) - bo
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(aD)
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	bq = int64(*(*uint32)(unsafe.Add(a, _consts[68])))
	aE = bp + aD>>(uint(f)%64) - bq
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(aE)
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	bs = int64(*(*uint32)(unsafe.Add(a, _consts[69])))
	aF = br + aE>>(uint(f)%64) - bs
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(aF)
	bt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[70])))
	aG = bt + aF>>(uint(f)%64) - bu
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(aG)
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	bw = int64(*(*uint32)(unsafe.Add(a, _consts[71])))
	aH = bv + aG>>(uint(f)%64) - bw
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(aH)
	bx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+32)))
	by = int64(*(*uint32)(unsafe.Add(a, _consts[72])))
	aI = bx + aH>>(uint(f)%64) - by
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(aI)
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+36)))
	bA = int64(*(*uint32)(unsafe.Add(a, _consts[73])))
	aJ = bz + aI>>(uint(f)%64) - bA
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(aJ)
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	bC = int64(*(*uint32)(unsafe.Add(a, _consts[74])))
	aK = bB + aJ>>(uint(f)%64) - bC
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(aK)
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	bE = int64(*(*uint32)(unsafe.Add(a, _consts[75])))
	aL = bD + aK>>(uint(f)%64) - bE
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(aL)
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[76])))
	aM = bF + aL>>(uint(f)%64) - bG
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(aM)
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	bI = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	aN = bH + aM>>(uint(f)%64) - bI
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(aN)
	T = base.I32_wrap_i64(az) + base.I32_wrap_i64(int64(uint64(aN)>>(uint(f)%64)))
	k = 0
	aO = 0
	for {
		n = l0 + k
		a1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
		bJ = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
		aP = base.I64_extend_i32_u(a1&T) + (aO + bJ)
		*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(aP)
		U = n + 4
		a2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
		bK = int64(*(*uint32)(unsafe.Add(a, uint32(U))))
		aQ = 32
		aR = base.I64_extend_i32_u(a2&T) + (bK + int64(uint64(aP)>>(uint(aQ)%64)))
		*(*uint32)(unsafe.Add(a, uint32(U))) = uint32(aR)
		V = k + 8
		if V != 56 {
			k = V
			aO = int64(uint64(aR) >> (uint(aQ) % 64))
			continue
		}
		break
		break
	}
	m.G0 = b - -64
	return
}
func Fn16863(m *base.Module, l0 int32) int32 {
	a := m.M
	var a2, f, o, a3, l, d, e, n, p, G, H, q, r, I, j, J int32
	var K, a4, L, N, O, a5, P, B, Q, R, a6, S, T, U, a7, a8 int32
	var V, W, s, t, X, g, Y, Z, a9, aa, ab, ac, ba, ad, C, ae int32
	var af, bb, ag, ah, ai, bc, bd, aj, be, bf, ak, al, am, u, v, an int32
	var h, ao, ap, bg, aq, ar, as, bh, at, D, au, av, bi, aw, ax, ay int32
	var bj, bk, bl, bm, bn, az, aA, aB, aC, w, x, y, i, aD, aE, bo int32
	var aF, aG, aH, bp, aI, E, aJ, aK, bq, aL, aM, aN, br, bs, bt, bu int32
	var bv, z, A, k, aO, aP, bw, aQ, aR, aS, bx, aT, F, aU, aV, by int32
	var aW, aX, aY, bz, bA, aZ, bB, bC, bD, bE, b, c, bF, bG, a0, bH int32
	var bI, bJ, bK, a1 int32
	a2 = m.G0
	f = a2 - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	o = Fn15919(m, l0, 8982278, 324)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if o == 0 {
		goto c
	}
	l = 0
	d = o
	e = o
	n = 1
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if int32(1)<<(uint(p)%32)&9217 != 0 {
		goto j
	}
	G = 0
k:
	if G == 0 {
		goto l
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 2 {
		goto m
	}
	z = 108
	A = 388
	if w&255 == 0 {
		b = z
		c = A
		goto a
	}
	k = d
	aO = w
n:
	aP = base.I32_extend8_s(aO)
	if uint32(aP) <= 127 {
		goto o
	}
	aQ = 0
p:
	if aQ != 0 {
		goto q
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bx == 0 {
		b = z
		c = A
		goto a
	}
	aT = Fn28022(m, k)
	a = m.M
	if aT == 1 {
		goto e
	}
	F = aT
r:
	aU = F + k
	aV = int32(*(*int8)(unsafe.Add(a, uint32(aU-1))))
	if uint32(aV) <= 127 {
		goto s
	}
	aW = 0
t:
	if aW != 0 {
		goto u
	}
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(bz)
e:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bA == 0 {
		b = z
		c = A
		goto a
	}
	aZ = 0
	bB = Fn16854(m, k, aZ, aZ, f+12)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	if bB == 0 {
		goto c
	}
v:
	Fn15908(m, o, 8982278, 395)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = bE
w:
	m.G0 = f + 16
	return a1
c:
	Fn15908(m, o, 8982278, 399)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn16527(m, bJ, 9610)
	a = m.M
	bK = m.ExcPending
	if bK == 0 {
		a1 = 0
		goto w
	}
b:
	return 0
a:
	Fn15026(m)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	Fn15027(m, 8982278, c, 8442252)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	a0 = 0
	Fn15028(m, 34, b, a0, a0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto b
	}
	goto c
j:
	G = base.B2i32(uint32(p) <= 13)
	goto k
l:
	if n == 1 {
		goto x
	}
	if p != 44 {
		goto y
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(am)
	u = 109
	v = 364
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if an == am {
		b = u
		c = v
		goto a
	}
	h = d
	ao = an
z:
	ap = base.I32_extend8_s(ao)
	if uint32(ap) <= 127 {
		goto A
	}
	aq = 0
B:
	if aq != 0 {
		goto C
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bh == 0 {
		b = u
		c = v
		goto a
	}
	at = Fn28022(m, h)
	a = m.M
	if at == 1 {
		goto f
	}
	D = at
D:
	au = h + D
	av = int32(*(*int8)(unsafe.Add(a, uint32(au-1))))
	if uint32(av) <= 127 {
		goto E
	}
	aw = 0
F:
	if aw != 0 {
		goto G
	}
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bj)
f:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bk == 0 {
		b = u
		c = v
		goto a
	}
	bl = Fn28022(m, h)
	a = m.M
	bm = Fn16854(m, l, h, bl, f+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	if bm == 0 {
		goto c
	}
	az = 1
	aA = 0
	aB = e + az
	aC = az
H:
	l = aA
	d = aB
	e = e + 1
	n = aC
	goto d
x:
	switch p - 44 {
	case 0:
	default:
		aA = l
		aB = d
		aC = 1
		goto H
	case 14:
		goto I
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(W)
	s = 108
	t = 349
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if X == W {
		b = s
		c = t
		goto a
	}
	g = d
	Y = X
J:
	Z = base.I32_extend8_s(Y)
	if uint32(Z) <= 127 {
		goto K
	}
	aa = 0
L:
	if aa != 0 {
		goto M
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ba == 0 {
		b = s
		c = t
		goto a
	}
	ad = Fn28022(m, g)
	a = m.M
	if ad == 1 {
		goto g
	}
	C = ad
N:
	ae = g + C
	af = int32(*(*int8)(unsafe.Add(a, uint32(ae-1))))
	if uint32(af) <= 127 {
		goto O
	}
	ag = 0
P:
	if ag != 0 {
		goto Q
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bc)
g:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bd == 0 {
		b = s
		c = t
		goto a
	}
	aj = 0
	be = Fn16854(m, g, aj, aj, f+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	if be == 0 {
		goto c
	}
	ak = 1
	al = e + ak
	l = g
	d = al
	e = al
	n = ak
	goto d
I:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	q = 108
	r = 340
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if I == H {
		b = q
		c = r
		goto a
	}
	j = d
	J = I
R:
	K = base.I32_extend8_s(J)
	if uint32(K) <= 127 {
		goto S
	}
	L = 0
T:
	if L != 0 {
		goto U
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a5 == 0 {
		b = q
		c = r
		goto a
	}
	P = Fn28022(m, j)
	a = m.M
	if P == 1 {
		goto h
	}
	B = P
V:
	Q = j + B
	R = int32(*(*int8)(unsafe.Add(a, uint32(Q-1))))
	if uint32(R) <= 127 {
		goto W
	}
	S = 0
X:
	if S != 0 {
		goto Y
	}
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(a7)
h:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a8 == 0 {
		b = q
		c = r
		goto a
	}
	V = e + 1
	l = j
	d = V
	e = V
	n = 2
	goto d
S:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[78]))))
	L = base.B2i32(8&a4 != 0)
	goto T
U:
	N = j + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if O != 0 {
		j = N
		J = O
		goto R
	}
	b = q
	c = r
	goto a
W:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[78]))))
	S = base.B2i32(8&a6 != 0)
	goto X
Y:
	T = 1
	U = B - T
	if U != T {
		B = U
		goto V
	}
	goto h
K:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[78]))))
	aa = base.B2i32(8&a9 != 0)
	goto L
M:
	ab = g + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac != 0 {
		g = ab
		Y = ac
		goto J
	}
	b = s
	c = t
	goto a
O:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[78]))))
	ag = base.B2i32(8&bb != 0)
	goto P
Q:
	ah = 1
	ai = C - ah
	if ai != ah {
		C = ai
		goto N
	}
	goto g
y:
	e = e + 1
	n = 2
	goto d
A:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(ap<<1)+uint32(_consts[78]))))
	aq = base.B2i32(8&bg != 0)
	goto B
C:
	ar = h + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		h = ar
		ao = as
		goto z
	}
	b = u
	c = v
	goto a
E:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[78]))))
	aw = base.B2i32(8&bi != 0)
	goto F
G:
	ax = 1
	ay = D - ax
	if ay != ax {
		D = ay
		goto D
	}
	goto f
m:
	x = 109
	y = 379
	if w&255 == 0 {
		b = x
		c = y
		goto a
	}
	i = d
	aD = w
Z:
	aE = base.I32_extend8_s(aD)
	if uint32(aE) <= 127 {
		goto aa
	}
	aF = 0
ab:
	if aF != 0 {
		goto ac
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bp == 0 {
		b = x
		c = y
		goto a
	}
	aI = Fn28022(m, i)
	a = m.M
	if aI == 1 {
		goto i
	}
	E = aI
ad:
	aJ = i + E
	aK = int32(*(*int8)(unsafe.Add(a, uint32(aJ-1))))
	if uint32(aK) <= 127 {
		goto ae
	}
	aL = 0
af:
	if aL != 0 {
		goto ag
	}
	br = 0
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(br)
i:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bs == 0 {
		b = x
		c = y
		goto a
	}
	bt = Fn28022(m, i)
	a = m.M
	bu = Fn16854(m, l, i, bt, f+12)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	if bu != 0 {
		goto v
	}
	goto c
aa:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aE<<1)+uint32(_consts[78]))))
	aF = base.B2i32(8&bo != 0)
	goto ab
ac:
	aG = i + 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if aH != 0 {
		i = aG
		aD = aH
		goto Z
	}
	b = x
	c = y
	goto a
ae:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[78]))))
	aL = base.B2i32(8&bq != 0)
	goto af
ag:
	aM = 1
	aN = E - aM
	if aN != aM {
		E = aN
		goto ad
	}
	goto i
o:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[78]))))
	aQ = base.B2i32(8&bw != 0)
	goto p
q:
	aR = k + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if aS != 0 {
		k = aR
		aO = aS
		goto n
	}
	b = z
	c = A
	goto a
s:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[78]))))
	aW = base.B2i32(8&by != 0)
	goto t
u:
	aX = 1
	aY = F - aX
	if aY != aX {
		F = aY
		goto r
	}
	goto e
	goto e
}
func Fn17277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var w, aE, aF, T, x, c, y, n, z, A, B, b, aG, d, aH, aI int32
	var U, aJ, aK, aL, V, aM, aN, aO, W, aP, aQ, aR, X, aS, aT, aU int32
	var Y, aV, aW, aX, Z, aY, aZ, a0, aa, a1, a2, a3, ab, a4, a5, a6 int32
	var ac, a7, a8, a9, ad, ba, bb, bc, ae, bd, be, bf, af, bg, bh, bi int32
	var ag, bj, bk, bl, ah, bm, bn, bo, ai, bp, bq, br, bs, C, D, E int32
	var aj, ak, F, j, G, o, H, I, J, h, bt, p, bu, al, bv, bw int32
	var am, bx, by, an, bz, bA, bB, K, L, N, ao, k, f, e, g, i int32
	var ap, O, aq, bC, ar, bD, bE, q, bF, bG, bH, P, l, bI, bJ, bK int32
	var as, at, au, r, av, bL, aw, ax, ay, s, Q, R, az, t, u, bM int32
	var aA, bN, aB, bO, aC, bP, S, aD, bQ, v, bR int32
	var bS, bT int64
	w = 0
	aE = m.G0
	m.G0 = aE - 32
	aF = m.G0
	if aF < w {
		goto e
	}
	if l2 == 0 {
		goto c
	}
	if (l0|l1|l4)&3 != 0 {
		goto f
	}
	if 16 <= uint32(l2) {
		goto g
	}
	k = l0
	f = l1
	e = l2
	g = l4
a:
	if e == 0 {
		goto h
	}
	if e != 1 {
		goto i
	}
	l = 0
j:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+g))))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	bK = bI ^ bJ
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(bK)
	as = l
k:
	if 14 < uint32(as) {
		goto d
	}
	at = 0
	au = (at - e) & 3
	if au == at {
		goto l
	}
	r = e
	av = au
m:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	*(*uint8)(unsafe.Add(a, uint32(f+r))) = uint8(bL)
	aw = 1
	ax = r + aw
	ay = av - aw
	if ay != 0 {
		r = ax
		av = ay
		goto m
	}
	s = ax
n:
	if 12 < uint32(e) {
		goto d
	}
	Q = f
	R = g
	az = 16
o:
	t = Q + s
	u = s + R
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bM)
	aA = 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(u+aA))))
	*(*uint8)(unsafe.Add(a, uint32(t+aA))) = uint8(bN)
	aB = 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(u+aB))))
	*(*uint8)(unsafe.Add(a, uint32(t+aB))) = uint8(bO)
	aC = 3
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(u+aC))))
	*(*uint8)(unsafe.Add(a, uint32(t+aC))) = uint8(bP)
	S = 4
	aD = az - S
	if s != aD {
		Q = Q + S
		R = R + S
		az = aD
		goto o
	}
d:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, f, f, l3)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto b
	}
	v = f
p:
	if v == l4 {
		goto c
	}
	bS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bT
c:
	bR = m.G0
	m.G0 = bR + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = l2
	G = l4
	H = w
	J = l1
	ak = F
	j = G
	o = H
	I = J
q:
	h = l1 + o
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	p = l0 + o
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bt ^ bu
	al = 4
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(p+al)))
	*(*int32)(unsafe.Add(a, uint32(h+al))) = bv ^ bw
	am = 8
	bx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	by = *(*int32)(unsafe.Add(a, uint32(p+am)))
	*(*int32)(unsafe.Add(a, uint32(h+am))) = bx ^ by
	an = 12
	bz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(p+an)))
	*(*int32)(unsafe.Add(a, uint32(h+an))) = bz ^ bA
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, h, h, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto b
	}
	K = 16
	L = o + K
	N = ak - K
	if 15 < uint32(N) {
		F = N
		G = I
		H = L
		J = I + K
		ak = F
		j = G
		o = H
		I = J
		goto q
	}
	ao = l1 + L
	k = l0 + L
	f = ao
	e = N
	g = ao - 16
	goto a
r:
	x = l2
	y = l4
	z = w
	B = l1
	T = x
	c = y
	n = z
	A = B
s:
	b = l1 + n
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = l0 + n
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aI = aG ^ aH
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	U = 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d+U))))
	aL = aJ ^ aK
	*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aL)
	V = 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+V))))
	aO = aM ^ aN
	*(*uint8)(unsafe.Add(a, uint32(b+V))) = uint8(aO)
	W = 3
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+W))))
	aR = aP ^ aQ
	*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aR)
	X = 4
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d+X))))
	aU = aS ^ aT
	*(*uint8)(unsafe.Add(a, uint32(b+X))) = uint8(aU)
	Y = 5
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d+Y))))
	aX = aV ^ aW
	*(*uint8)(unsafe.Add(a, uint32(b+Y))) = uint8(aX)
	Z = 6
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+Z))))
	a0 = aY ^ aZ
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(a0)
	aa = 7
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+aa))))
	a3 = a1 ^ a2
	*(*uint8)(unsafe.Add(a, uint32(b+aa))) = uint8(a3)
	ab = 8
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ab))))
	a6 = a4 ^ a5
	*(*uint8)(unsafe.Add(a, uint32(b+ab))) = uint8(a6)
	ac = 9
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+ac))))
	a9 = a7 ^ a8
	*(*uint8)(unsafe.Add(a, uint32(b+ac))) = uint8(a9)
	ad = 10
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	bc = ba ^ bb
	*(*uint8)(unsafe.Add(a, uint32(b+ad))) = uint8(bc)
	ae = 11
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+ae))))
	bf = bd ^ be
	*(*uint8)(unsafe.Add(a, uint32(b+ae))) = uint8(bf)
	af = 12
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(d+af))))
	bi = bg ^ bh
	*(*uint8)(unsafe.Add(a, uint32(b+af))) = uint8(bi)
	ag = 13
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d+ag))))
	bl = bj ^ bk
	*(*uint8)(unsafe.Add(a, uint32(b+ag))) = uint8(bl)
	ah = 14
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+14)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d+ah))))
	bo = bm ^ bn
	*(*uint8)(unsafe.Add(a, uint32(b+ah))) = uint8(bo)
	ai = 15
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+ai))))
	br = bp ^ bq
	*(*uint8)(unsafe.Add(a, uint32(b+ai))) = uint8(br)
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, b, b, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	C = 16
	D = n + C
	E = T - C
	if 15 < uint32(E) {
		x = E
		y = A
		z = D
		B = A + C
		T = x
		c = y
		n = z
		A = B
		goto s
	}
	aj = l1 + D
	k = l0 + D
	f = aj
	e = E
	g = aj - 16
	goto a
f:
	if 16 <= uint32(l2) {
		goto r
	}
	k = l0
	f = l1
	e = l2
	g = l4
	goto a
b:
	return
h:
	v = g
	goto p
i:
	i = -1
t:
	ap = f + i
	O = 1
	aq = i + g
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aq+O))))
	ar = k + i
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ar+O))))
	bE = bC ^ bD
	*(*uint8)(unsafe.Add(a, uint32(ap+O))) = uint8(bE)
	q = 2
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aq+q))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(ar+q))))
	bH = bF ^ bG
	*(*uint8)(unsafe.Add(a, uint32(ap+q))) = uint8(bH)
	P = i + q
	if 0-e&14+P != -1 {
		i = P
		goto t
	}
	if e&1 == 0 {
		as = P
		goto k
	}
	l = i + 3
	goto j
l:
	s = e
	goto n
}
func Fn18098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, aa, ab, p, C, ac, b, D, ad, e, E, ae, n, af, F, G int32
	var H, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, f, at int32
	var t, au, I, av, aw, ax, ay, az, aA, u, J, o, v, w, c, x int32
	var aB, q, aC, K, L, N, y, aD, z, aE, aF, aG, aH, aI, O, r int32
	var P, aJ, Q, R, S, i, T, aK, U, aL, A, V, W, aM, s, aN int32
	var aO, X, g, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, Y, B, aZ int32
	var a0, a1, a2, a3, Z, a4, a5, j, h, k, a6, a7, a8, l, a9 int32
	d = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	p = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	D = p - 1454
	if uint32(D) <= 2 {
		goto k
	}
	e = d
l:
	if e == 0 {
		l = d
		goto d
	}
	E = p - 1454
	if 2 < uint32(E) {
		l = d
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[79])))
	n = Fn14168(m, b+76, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if n == 0 {
		l = d
		goto d
	}
	F = 0
	G = b + 72
	H = b + 68
	if G != 0 {
		goto m
	}
n:
	if H != 0 {
		goto o
	}
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = Fn16144(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != p {
		j = F
		h = d
		k = d
		goto c
	}
	ap = Fn19892(m, C, 8509236, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f = Fn18538(m, ar, as, 8437056, ap)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if f == 0 {
		j = F
		h = d
		k = d
		goto c
	}
	t = b + 60
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if I == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(t))) = av
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aw != -1 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u < 4 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	w = 8
	c = J
	x = f + w
s:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aB == u {
		goto t
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if K != 0 {
		c = K
		x = x + 8
		goto s
	}
e:
	Fn15026(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn15027(m, 8979108, 335, 9162796)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	Fn15028(m, 57, 246, 8509496, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	j = f
	h = d
	k = 0
c:
	Fn15908(m, j, 8979108, 400)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn14170(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if h != 0 {
		l = h
		goto d
	}
	Fn17978(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	l = 0
d:
	m.G0 = b + 80
	if l != 0 {
		goto v
	}
w:
	return l
k:
	ad = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[80])))
	e = ad
	goto l
a:
	return 0
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(G))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = aj
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = -1
	goto f
r:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8979108, 312, 9162796)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	Fn15028(m, 57, 249, 8408551, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto b
g:
	O = 4 - q
	r = o + O
	if L != 0 {
		goto x
	}
	i = r
y:
	if y != 0 {
		goto z
	}
	s = i
A:
	if z != 0 {
		goto B
	}
	X = s
C:
	if X != u+o {
		goto b
	}
	g = Fn18985(m, C, l2+4, p)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aQ == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = Fn17982(m, aR+aS, 64, g)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	Fn15027(m, 8979108, 381, 9162796)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	Fn15028(m, 60, 786691, 8934384, b+32)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	j = f
	h = d
	k = g
	goto c
D:
	L = *(*int32)(unsafe.Add(a, uint32(c)+24))
	N = 64
	if L|N != N {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if y != 0 {
		goto E
	}
F:
	z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if z == 0 {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z == aE {
		goto g
	}
	goto e
i:
	goto D
t:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 4 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aC == int32(uint32(int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(w)%32))^base.I32_rotr(v, w))>>(uint(q<<3)%32)) {
		goto i
	}
	goto u
E:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y != aD {
		goto e
	}
	goto F
x:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 6-q == P {
		goto G
	}
	if P != O {
		goto b
	}
	S = r
H:
	i = S - -64
	goto y
G:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	R = 8
	if aJ != (Q<<(uint(R)%32)|int32(uint32(Q)>>(uint(R)%32)))&65535 {
		goto b
	}
	S = r + 2
	goto H
z:
	T = i + 4
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	U = o + aK
	if T == U {
		goto I
	}
	if i != U {
		goto b
	}
	W = i
J:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = W + aM
	goto A
I:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	V = 8
	if aL != int32(uint32((A^base.I32_rotr(A, int32(16)))&-16711936)>>(uint(V)%32))^base.I32_rotr(A, V) {
		goto b
	}
	W = T
	goto J
B:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if s != o+aN {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = s + aO
	goto C
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Y == 0 {
		goto j
	}
	B = Fn15905(m, Y, 8979108, 388)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+124)) = B
	if B == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if Z == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	base.MemoryCopy(m, B, a4+a5, Z)
j:
	j = f
	h = g
	k = g
	goto c
K:
	Fn15026(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn15027(m, 8979108, 389, 9162796)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	Fn15028(m, 57, 158, 8408492, b+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	j = f
	h = d
	k = g
	goto c
v:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = a9 + l1
	goto w
}
func Fn18790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, L, b, c, N, O, P, w, Q, i, R, s, S, x, T, t int32
	var y, z, U, V, A, W, X, Y, B, Z, aa, ab, ac, C, ad, u int32
	var ae, af, D, ag, ah, ai, aj, E, ak, j, al, am, an, k, ao, ap int32
	var aq, g, ar, as, at, au, av, F, aw, v, ax, ay, G, H, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, h, aI, aJ, aK, aL, aM, aN, I, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, l, n, o, p, q, bb, bc, bd, be int32
	var bf, bg, d, bh, bi, bj, J, K, bk, bl, bm, e int32
	r = 0
	L = m.G0
	b = L - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N == r {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(i)+16))
	s = R + 32
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(x)+20))
	t = S + T
	if l1 == 0 {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(aa) < uint32(t) {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	if l4 == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(ah) < uint32(s) {
		goto k
	}
	j = c + 12
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	al = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	k = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = Fn15713(m, ao, ap, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if g == 0 {
		d = k
		goto b
	}
	as = Fn15509(m, g, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as <= 0 {
		goto l
	}
	au = Fn15510(m, g, l1+an*u, b+24, l3+am*u, b+20)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto m
	}
	F = b + 24
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = c + 8
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if aw != ay {
		goto n
	}
	G = 8429743
	H = b + 20
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if az != 32 {
		goto o
	}
	Fn15712(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = Fn15713(m, aF, aG, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if h == 0 {
		d = k
		goto b
	}
	aJ = Fn15701(m, h)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= 0 {
		goto p
	}
	aL = Fn15705(m, h, b+28)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL <= 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	I = 1 - u
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = Fn15687(m, aN, 8407724, l1+aE*I, aO, b+24)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP <= 0 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if aR != aT {
		goto s
	}
	Fn15712(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Fn15713(m, aX, aY, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if f == 0 {
		d = k
		goto b
	}
	a1 = Fn15494(m, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 <= 0 {
		goto t
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = Fn15495(m, f, a3)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 <= 0 {
		goto u
	}
	a6 = Fn15496(m, f, l3+I<<5, b+20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 <= 0 {
		goto v
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if a8 == ba {
		goto w
	}
	l = f
	n = H
	o = j
	p = G
	q = 267
d:
	Fn15026(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn15027(m, 8981504, q, 8790474)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	Fn15028(m, 57, 786691, p, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = l
b:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	Fn15911(m, l3, bi+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	J = d
	K = k
x:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15665(m, bk)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn15712(m, J)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = K
c:
	m.G0 = b + 32
	return e
e:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8981504, 156, 8790474)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 128, w, w)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		e = r
		goto c
	}
a:
	return 0
f:
	y = 0
	if l2|l4 == y {
		e = y
		goto c
	}
	if l2 != 0 {
		goto y
	}
z:
	z = 1
	if l4 == 0 {
		e = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = s
	e = z
	goto c
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	goto z
g:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8981504, 172, 8790474)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 57, 248, 8609660, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = A
	goto c
h:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8981504, 178, 8790474)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 57, 247, 8599357, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = B
	goto c
i:
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8981504, 182, 8790474)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 57, 106, 8712052, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = C
	goto c
j:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8981504, 190, 8790474)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	D = 0
	Fn15028(m, 57, 247, 8599401, D)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = D
	goto c
k:
	Fn15026(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn15027(m, 8981504, 194, 8790474)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 57, 106, 8712104, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = E
	goto c
l:
	d = g
	goto b
m:
	d = g
	goto b
n:
	l = g
	n = F
	o = v
	p = 8429701
	q = 212
	goto d
o:
	l = g
	n = H
	o = v
	p = G
	q = 218
	goto d
p:
	d = h
	goto b
q:
	d = h
	goto b
r:
	d = h
	goto b
s:
	l = h
	n = F
	o = j
	p = 8429659
	q = 250
	goto d
t:
	d = f
	goto b
u:
	d = f
	goto b
v:
	d = f
	goto b
w:
	J = f
	K = 1
	goto x
}
func Fn18971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ac, O, Q, d, b, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, ad, ae, af, ag, ah, ai, aj, R, S, ak int32
	var P, T, al, U, am, an, ao, ap, aq, ar, as, at, au, av, aw, V int32
	var ax, W, N, ay, az, aA, D, E, F, G, H, I, J, K, e, f int32
	var g, h, i, j, k, l, X, Y, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, Z, aR, aS, aa, aT, aU, aV, aW int32
	var ab, aX, aY, aZ, a0, a1, a2, L int32
	c = 0
	ac = m.G0
	O = ac - 16
	m.G0 = O
	if l0 == c {
		L = c
		goto d
	}
	if l1 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		goto f
	}
	d = l1
	b = Q
	n = c
	o = c
	p = c
	q = c
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
l:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch ad - 98 {
	case 0:
		goto m
	default:
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
	case 11:
		goto n
	case 14:
		goto o
	case 17:
		goto p
	}
b:
	X = d + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		d = X
		b = Y
		n = D
		o = E
		p = F
		q = G
		r = H
		s = I
		t = J
		u = K
		v = e
		w = f
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		goto l
	}
	if e == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+52))
	aD = Fn15981(m, e, aC<<3)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if aD != 0 {
		goto g
	}
	L = 0
d:
	m.G0 = O + 16
	return L
f:
	L = 1
	goto d
a:
	D = n
	E = o
	F = p
	G = q
	H = r
	I = s
	J = t
	K = u
	e = v
	f = w
	g = x
	h = y
	i = z
	j = A
	k = B
	l = C
	goto b
e:
	Fn15026(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	Fn15027(m, 8966070, N, 8615296)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	Fn15028(m, 57, 252, 8909657, O)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	L = 0
	goto d
p:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if am != 101 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch an - 99 {
	case 0:
		goto q
	default:
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	case 2:
		goto r
	}
o:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aj - 114 {
	case 0:
		goto s
	default:
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	case 3:
		goto t
	}
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if af != 97 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ag - 110 {
	case 0:
		goto u
	default:
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	case 10:
		goto v
	}
m:
	ae = Fn28015(m, 8508034, b+1)
	a = m.M
	if ae != 0 {
		goto a
	}
	if n == 0 {
		D = d
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = d
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	}
	N = 129
	goto e
v:
	ai = Fn28015(m, 8773953, b+3)
	a = m.M
	if ai != 0 {
		goto a
	}
	if s == 0 {
		D = n
		E = o
		F = p
		G = q
		H = r
		I = d
		J = t
		K = u
		e = v
		f = w
		g = d
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	}
	N = 159
	goto e
u:
	ah = Fn28015(m, 8445320, b+3)
	a = m.M
	if ah != 0 {
		goto a
	}
	if t == 0 {
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = d
		K = u
		e = v
		f = d
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	}
	N = 148
	goto e
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 98 {
		goto w
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = al
x:
	if U != 0 {
		goto a
	}
	if r == 0 {
		D = n
		E = o
		F = p
		G = q
		H = d
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = d
		j = A
		k = B
		l = C
		goto b
	}
	N = 187
	goto e
s:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R != 105 {
		goto y
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S != 118 {
		goto z
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	P = ak
h:
	if P != 0 {
		goto a
	}
	if u == 0 {
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = d
		e = v
		f = w
		g = x
		h = d
		i = z
		j = A
		k = B
		l = C
		goto b
	}
	N = 176
	goto e
y:
	P = 105 - R
	goto h
z:
	P = 118 - S
	goto h
w:
	U = 98 - T
	goto x
r:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if V != 100 {
		goto A
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	W = ax
B:
	if W != 0 {
		goto a
	}
	if o == 0 {
		D = n
		E = d
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = d
		goto b
	}
	N = 264
	goto e
q:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ao != 117 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ap != 114 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if aq != 105 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ar != 116 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if as != 121 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if at != 45 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch au - 98 {
	case 0:
		goto C
	case 1:
	default:
		D = n
		E = o
		F = p
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = B
		l = C
		goto b
	}
	aw = Fn28015(m, 8398971, b+10)
	a = m.M
	if aw != 0 {
		goto a
	}
	if p == 0 {
		D = n
		E = o
		F = d
		G = q
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = A
		k = d
		l = C
		goto b
	}
	N = 246
	goto e
C:
	av = Fn28015(m, 8508034, b+10)
	a = m.M
	if av != 0 {
		goto a
	}
	if q == 0 {
		D = n
		E = o
		F = p
		G = d
		H = r
		I = s
		J = t
		K = u
		e = v
		f = w
		g = x
		h = y
		i = z
		j = d
		k = B
		l = C
		goto b
	}
	N = 235
	goto e
A:
	W = 100 - V
	goto B
c:
	return 0
g:
	if j == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = Fn15981(m, j, aG)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if aH == 0 {
		L = 0
		goto d
	}
D:
	if g == 0 {
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+56))
	aL = Fn15981(m, g, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	if aL == 0 {
		L = 0
		goto d
	}
E:
	if k == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	aP = Fn15976(m, k, aO)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if aP == 0 {
		L = 0
		goto d
	}
F:
	if l == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Z == 0 {
		goto i
	}
	aR = Fn15996(m, l, Z, 32)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto c
	}
	if aR == 0 {
		L = 0
		goto d
	}
i:
	if h == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if aa == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	aV = Fn15996(m, h, aa, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV == 0 {
		L = 0
		goto d
	}
j:
	if i == 0 {
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if ab == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = Fn15996(m, i, ab, aY)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto c
	}
	if aZ == 0 {
		L = 0
		goto d
	}
k:
	if f == 0 {
		goto f
	}
	a1 = Fn15994(m, f, 9357320)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	if a1 != 0 {
		goto f
	}
	L = 0
	goto d
}
func Fn20423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, T, b, U, V, v, W, X, w, Y, j, x, Z, aa, k, ab int32
	var ac, ad, l, y, n, z, A, ae, af, B, ag, ah, ai, aj, o, f int32
	var p, C, D, ak, al, E, am, an, F, q, G, H, ao, ap, aq, I int32
	var ar, J, as, at, au, av, K, aw, g, r, ax, ay, az, aA, L, aB int32
	var aC, aD, h, aE, aF, aG, aH, aI, s, aJ, aK, aL, t, aM, aN, N int32
	var aO, c, aP, aQ, aR, aS, O, d, e int32
	var aT, aU, aV, aW, aX, P, Q, R, S, u int64
	_, _ = au, aK
	i = 0
	T = m.G0
	b = T - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 200
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 14
	aT = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+70)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b - -64
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if U != 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn19939(m, b+264, 9275329, b+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	l = 1
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+272))
	n = *(*int32)(unsafe.Add(a, uint32(b)+280))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if z&32 != 0 {
		goto h
	}
	o = y
	f = n
	p = i
	C = z
i:
	if 64 <= uint32(C&255) {
		goto j
	}
	F = o
	q = f
	G = p
k:
	H = q + 1
	if uint32(F) <= uint32(H) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = H
	ap = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aq = 41
	*(*uint8)(unsafe.Add(a, uint32(ap+q))) = uint8(aq)
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if I == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+280))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(I+ar))) = uint8(J)
	as = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if as == J {
		goto c
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+285)))
	if at&4 != 0 {
		goto c
	}
	au = Fn19946(m, b+264)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
c:
	K = Fn20147(m, l0, b - -64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if K == 0 {
		goto n
	}
	aP = Fn19995(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aR = Fn19948(m, 8580673, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aR
	O = K
o:
	d = 0
	e = O
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	m.G0 = b + 288
	return e
g:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 40
	v = V << 2
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	Fn19939(m, b+264, 9275152, b+48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32(Y) < 2 {
		l = w
		goto e
	}
	j = v + 23770340
	x = w
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 44
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	Fn19939(m, b+264, 9275152, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = x + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if uint32(k) < uint32(ab) {
		j = j + 4
		x = k
		goto p
	}
	l = k
	goto e
a:
	return 0
h:
	A = n + 11
	if uint32(y) <= uint32(A) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = A
	af = *(*int32)(unsafe.Add(a, uint32(b)+268))
	B = af + n
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(B)+7)) = ag
	aV = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(B))) = aV
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+280))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	o = ah
	f = ai
	p = 1
	C = aj
	goto i
q:
	Fn19934(m, b+264, 9075688, 11)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
j:
	D = f + 14
	if uint32(o) <= uint32(D) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = D
	al = *(*int32)(unsafe.Add(a, uint32(b)+268))
	E = al + f
	aW = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(E)+6)) = aW
	aX = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(E))) = aX
t:
	am = *(*int32)(unsafe.Add(a, uint32(b)+280))
	an = *(*int32)(unsafe.Add(a, uint32(b)+272))
	F = an
	q = am
	G = p + 1
	goto k
s:
	Fn19934(m, b+264, 9075700, 14)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto t
l:
	Fn19934(m, b+264, 9260179, 1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto m
n:
	g = 7
	r = 0
	ax = Fn19928(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		d = r
		e = g
		goto b
	}
	az = *(*int32)(unsafe.Add(a, _consts[88]))
	if az != 0 {
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, _consts[89]))
	N = m.T0[aN].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if N == 0 {
		d = r
		e = g
		goto b
	}
	c = N
f:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(G)
	d = c
	e = 0
	goto b
u:
	aA = *(*int32)(unsafe.Add(a, _consts[90]))
	L = m.T0[aA].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(aC) <= 23 {
		goto v
	}
w:
	P = *(*int64)(unsafe.Add(a, _consts[92]))
	if P <= 0 {
		goto d
	}
	Q = base.I64_extend_i32_s(L)
	R = int64(*(*uint32)(unsafe.Add(a, _consts[93])))
	if P-Q <= R {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
d:
	aD = *(*int32)(unsafe.Add(a, _consts[89]))
	h = m.T0[aD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if h == 0 {
		d = r
		e = g
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[95]))
	aG = m.T0[aF].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, _consts[93]))
	s = aG + aI
	*(*int32)(unsafe.Add(a, _consts[93])) = s
	aJ = *(*int32)(unsafe.Add(a, _consts[96]))
	if uint32(aJ) < uint32(s) {
		goto y
	}
z:
	aK = 25704452
	aL = *(*int32)(unsafe.Add(a, _consts[97]))
	t = aL + 1
	*(*int32)(unsafe.Add(a, _consts[97])) = t
	aM = *(*int32)(unsafe.Add(a, _consts[98]))
	if uint32(t) <= uint32(aM) {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = t
	c = h
	goto f
v:
	*(*int32)(unsafe.Add(a, _consts[91])) = 24
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	S = *(*int64)(unsafe.Add(a, _consts[99]))
	if S == 0 {
		goto d
	}
	if R < S-Q {
		goto d
	}
	O = g
	goto o
y:
	*(*int32)(unsafe.Add(a, _consts[96])) = s
	goto z
}
func Fn20825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, X, e, C, Y, q, d, b, Z, D, aa, r, s, E, ab, F int32
	var ac, f, h, ad, ae, G, af, ag, H, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, I, as, at, au, av, g, aw, ax, J, ay, az, aA int32
	var K, t, aB, aC, aD, aE, i, j, u, L, aF, aG, k, v, N, aH int32
	var aI, l, w, O, aJ, aK, n, x, P, aL, aM, o, Q, aN, R, S int32
	var aO, aP, T, aQ, aR, c, U, V, W, aS int32
	var aT, aU, p, y, aV, aW, z, A int64
	_ = aO
	B = 0
	X = m.G0
	e = X - 32
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if C <= B {
		goto j
	}
	aT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = C
	d = Y
	b = B
k:
	p = *(*int64)(unsafe.Add(a, uint32(d)+40))
	if p&(aT|aU^-1) != 0 {
		c = b
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if y&p == 0 {
		c = b
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if Z&2 != 0 {
		c = b
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+44)))
	if D != 0 {
		goto l
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+296))
	if ad != 0 {
		goto n
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if G == 0 {
		z = p
		A = y
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if af == 9 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+104))
	H = ag + 1
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(H) < uint32(ah) {
		z = p
		A = y
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)+376))
	aj = m.T0[G].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	al = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = al + 1
e:
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = 0
	aV = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	z = aV
	A = aW
d:
	if z != A {
		goto f
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if am&63 == 0 {
		goto p
	}
q:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = ar | 8388608
f:
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if I <= 0 {
		goto r
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	av = au - 1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(av)
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if aw&130 != 0 {
		goto s
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if aD&1 == 0 {
		c = b
		goto a
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aE != 172 {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = 0
t:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[100]))))
	if u == L {
		goto u
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[101]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[101]))))
	if aF == aG {
		goto g
	}
	k = 0
v:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+i))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[102]))))
	if v != N {
		goto w
	}
	if v != 0 {
		goto h
	}
	o = 23786424
c:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if Q == 0 {
		c = b
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	R = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(base.B2i32(Q == 65))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 14067
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 14162
	if R == S {
		c = b
		goto a
	}
	aO = Fn20528(m, e+4, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if T <= 0 {
		c = b
		goto a
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	aR = aQ - T<<1
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(aR)
	c = b
a:
	U = 1
	if U < q {
		q = q - U
		d = d + 48
		b = c
		goto k
	}
	V = c & 65535
x:
	W = l2 - V
	aS = int32(*(*int16)(unsafe.Add(a, uint32(l1)+22)))
	if W < aS {
		goto y
	}
z:
	m.G0 = e + 32
	return
j:
	V = 0
	goto x
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	r = D << 2
A:
	s = *(*int32)(unsafe.Add(a, uint32(r+(aa-4))))
	if s == 0 {
		goto i
	}
	if s == d {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if E < 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab+E*48 == d {
		c = b
		goto a
	}
i:
	F = r - 4
	if F != 0 {
		r = F
		goto A
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 9
	ae = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ae + 1
	goto o
b:
	return
p:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ao+ap*48)+20)))
	if aq&72 != 0 {
		goto f
	}
	goto q
r:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	at = as + I
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(at)
	c = b
	goto a
s:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	ay = Fn20636(m, ax, e+4, J)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(aA+1) < 3 {
		goto B
	}
	K = 20
C:
	if ay != 0 {
		goto D
	}
	t = 20
E:
	if uint32(t) <= uint32(b&65535) {
		c = b
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	aC = aB | 8192
	*(*uint16)(unsafe.Add(a, uint32(d)+10)) = uint16(aC)
	c = t
	goto a
B:
	K = 10
	goto C
D:
	t = K
	goto E
g:
	j = j + 1
	goto t
u:
	if u != 0 {
		goto g
	}
	o = 23786416
	goto c
F:
	l = 0
G:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[103]))))
	if w != O {
		goto H
	}
	if w == 0 {
		goto I
	}
J:
	l = l + 1
	goto G
h:
	k = k + 1
	goto v
w:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[101]))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[101]))))
	if aH == aI {
		goto h
	}
	goto F
I:
	o = 23786432
	goto c
H:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[101]))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[101]))))
	if aJ == aK {
		goto J
	}
	n = 0
K:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n+i))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))))
	if x != P {
		goto L
	}
	if x == 0 {
		o = 23786440
		goto c
	}
M:
	n = n + 1
	goto K
L:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[101]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[101]))))
	if aL != aM {
		c = b
		goto a
	}
	goto M
y:
	*(*uint16)(unsafe.Add(a, uint32(l1)+22)) = uint16(W)
	goto z
}
func Fn21258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aA, bp, g, k, aB, d, L, n, t, N, aC, aD, u, O, aE, aF int32
	var aG, aH, o, P, Q, aI, aJ, aK, v, b, bq, aL, aM, R, aN, S int32
	var w, x, br, T, U, V, W, bs, aO, aP, bt, i, aQ, X, aR, Y int32
	var y, z, bu, q, Z, aa, bv, aS, bw, aT, aU, A, ab, e, bx, by int32
	var aV, aW, bz, bA, bB, ac, ad, bC, bD, bE, bF, r, aX, aY, l, B int32
	var C, ae, aZ, D, af, a0, a1, a2, a3, a4, ag, p, ah, a5, a6, a7 int32
	var ai, c, bG, a8, a9, aj, ba, ak, E, F, bH, al, am, an, ao, bI int32
	var bb, bc, bJ, j, bd, ap, be, aq, G, H, bK, s, ar, as, bL, bf int32
	var bM, bg, bh, I, at, au, bi, f, bj, bN, bk, av, bO, bP, bl, aw int32
	var bQ, J, bm, h, bR, bS, bn, bo, bT, bU, bV, ax, ay, bW, bX, bY int32
	var bZ, K, az int32
	var b0 int64
	_, _, _, _ = br, bu, bH, bK
	aA = 0
	bp = m.G0
	g = bp - 48
	m.G0 = g
	if l3 != 0 {
		goto m
	}
	k = aA
n:
	aB = l3
	d = g + 16
	L = aA
o:
	n = aB
p:
	*(*int32)(unsafe.Add(a, uint32(g+4+L<<2))) = n - l3
	if uint32(k) <= uint32(n) {
		goto q
	}
	t = n + 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(N) < 192 {
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[105]))))
	if uint32(k) <= uint32(t) {
		o = aC
		P = t
		goto f
	}
	aD = k - 1 - n
	u = t
	O = aC
s:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aE&192 != 128 {
		o = O
		P = u
		goto f
	}
	aF = aE&63 | O<<6
	aG = 1
	aH = aD - aG
	if aH != 0 {
		aD = aH
		u = u + aG
		O = aF
		goto s
	}
	o = aF
	P = k
f:
	Q = 65533
	if o&-2048 == 55296 {
		goto t
	}
	aI = o
u:
	if uint32(o) < 128 {
		goto v
	}
	aJ = aI
w:
	if o&-2 == 65534 {
		goto x
	}
	aK = aJ
y:
	v = P
	b = aK
z:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bq != 0 {
		goto A
	}
	e = b
B:
	if e == 0 {
		n = v
		goto p
	}
	if uint32(e) <= 127 {
		goto C
	}
	if uint32(e) <= 2047 {
		goto D
	}
	if uint32(e) <= 65535 {
		goto E
	}
	ac = 63
	ad = 128
	bC = e&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bC)
	bD = int32(uint32(e)>>6)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bD)
	bE = int32(uint32(e)>>12)&ac | ad
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bE)
	bF = int32(uint32(e)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bF)
	r = d + 4
a:
	aX = L + 1
	if aX != 3 {
		aB = v
		d = r
		L = aX
		goto o
	}
	aY = 1
	l = v
	B = r
g:
	if uint32(k) <= uint32(l) {
		goto F
	}
	C = l + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 192 <= uint32(ae) {
		goto G
	}
	ai = C
	c = ae
H:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bG != 0 {
		goto I
	}
	au = c
J:
	if au == 0 {
		l = ai
		goto g
	}
	bi = ai
	f = au
K:
	bj = g + 16
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = l - l3
	av = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, 0, bj, B-bj, bN, bk)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto L
	}
	if f == 0 {
		az = av
		goto b
	}
	if av != 0 {
		az = av
		goto b
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if 192 <= uint32(bP) {
		goto M
	}
	J = g + 16 | aY
N:
	bm = B - J
	if bm != 0 {
		goto O
	}
P:
	h = B + (g + 16 - J)
	if uint32(f) <= 127 {
		goto Q
	}
	if uint32(f) <= 2047 {
		goto R
	}
	if uint32(f) <= 65535 {
		goto S
	}
	ax = 63
	ay = 128
	bW = f&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(bW)
	bX = int32(uint32(f)>>6)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bX)
	bY = int32(uint32(f)>>12)&ax | ay
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bY)
	bZ = int32(uint32(f)>>18)&7 | 240
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bZ)
	K = h + 4
c:
	b0 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bk
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = b0
	l = bi
	B = K
	goto g
m:
	k = l3 + l4
	goto n
b:
	m.G0 = g + 48
	return az
q:
	az = 0
	goto b
r:
	v = t
	b = N
	goto z
t:
	aI = Q
	goto u
v:
	aJ = Q
	goto w
x:
	aK = Q
	goto y
A:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= 127 {
		goto T
	}
	if uint32(b) <= 65535 {
		goto U
	}
	aT = 40
	if uint32(b-66560) < uint32(aT) {
		goto V
	}
	aU = b
W:
	A = aU
d:
	ab = A
h:
	e = ab
	goto B
T:
	if uint32(b-65) < 26 {
		goto X
	}
	aM = b
Y:
	ab = aM
	goto h
X:
	aM = b | 32
	goto Y
U:
	R = 0
	aN = -1
	S = 162
Z:
	w = int32(uint32(R+S) >> 1)
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[106]))))
	br = base.B2i32(uint32(b) < uint32(x))
	if uint32(b) < uint32(x) {
		goto aa
	}
	T = w
ab:
	if uint32(b) < uint32(x) {
		goto ac
	}
	U = S
ad:
	if uint32(b) < uint32(x) {
		goto ae
	}
	V = w + 1
af:
	if V <= U {
		R = V
		aN = T
		S = U
		goto Z
	}
	W = T << 2
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[107]))))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(W)+uint32(_consts[106]))))
	if uint32(bs+aO) <= uint32(b) {
		i = b
		goto i
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[108]))))
	if aP&(b^aO)&1 != 0 {
		i = b
		goto i
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aP&254)+uint32(_consts[109]))))
	i = (bt + b) & 65535
i:
	if aL == 0 {
		A = i
		goto d
	}
	aQ = 0
	X = 125
	aR = aQ
	Y = aQ
ag:
	y = base.I32_div_s(X+Y, int32(2))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[110]))))
	bu = base.B2i32(uint32(i<<3|7) < uint32(z))
	if uint32(i<<3|7) < uint32(z) {
		goto ah
	}
	q = y
ai:
	if uint32(i<<3|7) < uint32(z) {
		goto aj
	}
	Z = X
ak:
	if uint32(i<<3|7) < uint32(z) {
		goto al
	}
	aa = y + 1
am:
	if aa <= Z {
		X = Z
		aR = q
		Y = aa
		goto ag
	}
	if aL != 2 {
		goto an
	}
ao:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[110]))))
	if uint32(int32(uint32(aS)>>3)+aS&7) < uint32(i) {
		A = i
		goto d
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	ab = bw & 127
	goto h
aa:
	T = aN
	goto ab
ac:
	U = w - 1
	goto ad
ae:
	V = R
	goto af
ah:
	q = aR
	goto ai
aj:
	Z = y - 1
	goto ak
al:
	aa = Y
	goto am
an:
	bv = int32(*(*int8)(unsafe.Add(a, uint32(q)+uint32(_consts[111]))))
	if bv < 0 {
		A = i
		goto d
	}
	goto ao
V:
	aU = b + aT
	goto W
C:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(e)
	r = d + 1
	goto a
D:
	bx = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bx)
	by = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(by)
	r = d + 2
	goto a
E:
	aV = 63
	aW = 128
	bz = e&aV | aW
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bz)
	bA = int32(uint32(e)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bA)
	bB = int32(uint32(e)>>6)&aV | aW
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bB)
	r = d + 3
	goto a
F:
	bi = l
	f = 0
	goto K
G:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[105]))))
	if uint32(k) <= uint32(C) {
		ag = C
		p = aZ
		goto j
	}
	D = C
	af = aZ
	a0 = k - aY - l
ap:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a1&192 != 128 {
		ag = D
		p = af
		goto j
	}
	a2 = a1&63 | af<<6
	a3 = 1
	a4 = a0 - a3
	if a4 != 0 {
		D = D + a3
		af = a2
		a0 = a4
		goto ap
	}
	ag = k
	p = a2
j:
	ah = 65533
	if p&-2048 == 55296 {
		goto aq
	}
	a5 = p
ar:
	if uint32(p) < 128 {
		goto as
	}
	a6 = a5
at:
	if p&-2 == 65534 {
		goto au
	}
	a7 = a6
av:
	ai = ag
	c = a7
	goto H
aq:
	a5 = ah
	goto ar
as:
	a6 = ah
	goto at
au:
	a7 = ah
	goto av
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= 127 {
		goto aw
	}
	if uint32(c) <= 65535 {
		goto ax
	}
	bg = 40
	if uint32(c-66560) < uint32(bg) {
		goto ay
	}
	bh = c
az:
	I = bh
e:
	at = I
k:
	au = at
	goto J
aw:
	if uint32(c-65) < 26 {
		goto aA
	}
	a9 = c
aB:
	at = a9
	goto k
aA:
	a9 = c | 32
	goto aB
ax:
	aj = 0
	ba = -1
	ak = 162
aC:
	E = int32(uint32(aj+ak) >> 1)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[106]))))
	bH = base.B2i32(uint32(c) < uint32(F))
	if uint32(c) < uint32(F) {
		goto aD
	}
	al = E
aE:
	if uint32(c) < uint32(F) {
		goto aF
	}
	am = ak
aG:
	if uint32(c) < uint32(F) {
		goto aH
	}
	an = E + 1
aI:
	if an <= am {
		aj = an
		ba = al
		ak = am
		goto aC
	}
	ao = al << 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[107]))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+uint32(_consts[106]))))
	if uint32(bI+bb) <= uint32(c) {
		j = c
		goto l
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[108]))))
	if bc&(c^bb)&1 != 0 {
		j = c
		goto l
	}
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bc&254)+uint32(_consts[109]))))
	j = (bJ + c) & 65535
l:
	if a8 == 0 {
		I = j
		goto e
	}
	bd = 0
	ap = 125
	be = bd
	aq = bd
aJ:
	G = base.I32_div_s(ap+aq, int32(2))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[110]))))
	bK = base.B2i32(uint32(j<<3|7) < uint32(H))
	if uint32(j<<3|7) < uint32(H) {
		goto aK
	}
	s = G
aL:
	if uint32(j<<3|7) < uint32(H) {
		goto aM
	}
	ar = ap
aN:
	if uint32(j<<3|7) < uint32(H) {
		goto aO
	}
	as = G + 1
aP:
	if as <= ar {
		ap = ar
		be = s
		aq = as
		goto aJ
	}
	if a8 != 2 {
		goto aQ
	}
aR:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[110]))))
	if uint32(int32(uint32(bf)>>3)+bf&7) < uint32(j) {
		I = j
		goto e
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))))
	at = bM & 127
	goto k
aD:
	al = ba
	goto aE
aF:
	am = E - 1
	goto aG
aH:
	an = aj
	goto aI
aK:
	s = be
	goto aL
aM:
	ar = G - 1
	goto aN
aO:
	as = aq
	goto aP
aQ:
	bL = int32(*(*int8)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))))
	if bL < 0 {
		I = j
		goto e
	}
	goto aR
ay:
	bh = c + bg
	goto az
L:
	return 0
M:
	bl = g + 16
aS:
	aw = bl + 1
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if bQ < -64 {
		bl = aw
		goto aS
	}
	J = aw
	goto N
O:
	base.MemoryCopy(m, g+16, J, bm)
	goto P
Q:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(f)
	K = h + 1
	goto c
R:
	bR = f&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bR)
	bS = int32(uint32(f)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bS)
	K = h + 2
	goto c
S:
	bn = 63
	bo = 128
	bT = f&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(bT)
	bU = int32(uint32(f)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bU)
	bV = int32(uint32(f)>>6)&bn | bo
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(bV)
	K = h + 3
	goto c
}
func Fn22400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, d, n, b, o, p, q, r, s, t, u, v, e, w, x int32
	var y, z, A, B, C, D, E, f, F, G, H, I, J, K, L, N int32
	var O, g, P, Q, R, S, T, U, V, W, X, h, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, i, ah, ai, aj, ak, al, am, an, ao, ap, j int32
	var aq, ar, as, at, au, av, aw, ax, ay, k, az, aA, aB, aC, aD, aE int32
	var aF, aG int32
	c = l1 << 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c + l
	n = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	b = 2048
	*(*float32)(unsafe.Add(a, uint32(l2))) = base.F32_convert_i32_s(n - b)
	o = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+4)) = base.F32_convert_i32_s(o - b)
	p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+8)) = base.F32_convert_i32_s(p - b)
	q = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+12)) = base.F32_convert_i32_s(q - b)
	r = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+16)) = base.F32_convert_i32_s(r - b)
	s = int32(*(*int16)(unsafe.Add(a, uint32(d)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+20)) = base.F32_convert_i32_s(s - b)
	t = int32(*(*int16)(unsafe.Add(a, uint32(d)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+24)) = base.F32_convert_i32_s(t - b)
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+28)) = base.F32_convert_i32_s(u - b)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = v + c
	w = int32(*(*int16)(unsafe.Add(a, uint32(e))))
	*(*float32)(unsafe.Add(a, uint32(l2)+32)) = base.F32_convert_i32_s(w - b)
	x = int32(*(*int16)(unsafe.Add(a, uint32(e)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+36)) = base.F32_convert_i32_s(x - b)
	y = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+40)) = base.F32_convert_i32_s(y - b)
	z = int32(*(*int16)(unsafe.Add(a, uint32(e)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+44)) = base.F32_convert_i32_s(z - b)
	A = int32(*(*int16)(unsafe.Add(a, uint32(e)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+48)) = base.F32_convert_i32_s(A - b)
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+52)) = base.F32_convert_i32_s(B - b)
	C = int32(*(*int16)(unsafe.Add(a, uint32(e)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+56)) = base.F32_convert_i32_s(C - b)
	D = int32(*(*int16)(unsafe.Add(a, uint32(e)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+60)) = base.F32_convert_i32_s(D - b)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = E + c
	F = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	*(*float32)(unsafe.Add(a, uint32(l2)+64)) = base.F32_convert_i32_s(F - b)
	G = int32(*(*int16)(unsafe.Add(a, uint32(f)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+68)) = base.F32_convert_i32_s(G - b)
	H = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+72)) = base.F32_convert_i32_s(H - b)
	I = int32(*(*int16)(unsafe.Add(a, uint32(f)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+76)) = base.F32_convert_i32_s(I - b)
	J = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+80)) = base.F32_convert_i32_s(J - b)
	K = int32(*(*int16)(unsafe.Add(a, uint32(f)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+84)) = base.F32_convert_i32_s(K - b)
	L = int32(*(*int16)(unsafe.Add(a, uint32(f)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+88)) = base.F32_convert_i32_s(L - b)
	N = int32(*(*int16)(unsafe.Add(a, uint32(f)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+92)) = base.F32_convert_i32_s(N - b)
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = O + c
	P = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	*(*float32)(unsafe.Add(a, uint32(l2)+96)) = base.F32_convert_i32_s(P - b)
	Q = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+100)) = base.F32_convert_i32_s(Q - b)
	R = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+104)) = base.F32_convert_i32_s(R - b)
	S = int32(*(*int16)(unsafe.Add(a, uint32(g)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+108)) = base.F32_convert_i32_s(S - b)
	T = int32(*(*int16)(unsafe.Add(a, uint32(g)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+112)) = base.F32_convert_i32_s(T - b)
	U = int32(*(*int16)(unsafe.Add(a, uint32(g)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+116)) = base.F32_convert_i32_s(U - b)
	V = int32(*(*int16)(unsafe.Add(a, uint32(g)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+120)) = base.F32_convert_i32_s(V - b)
	W = int32(*(*int16)(unsafe.Add(a, uint32(g)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+124)) = base.F32_convert_i32_s(W - b)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = X + c
	Y = int32(*(*int16)(unsafe.Add(a, uint32(h))))
	*(*float32)(unsafe.Add(a, uint32(l2)+128)) = base.F32_convert_i32_s(Y - b)
	Z = int32(*(*int16)(unsafe.Add(a, uint32(h)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+132)) = base.F32_convert_i32_s(Z - b)
	aa = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+136)) = base.F32_convert_i32_s(aa - b)
	ab = int32(*(*int16)(unsafe.Add(a, uint32(h)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+140)) = base.F32_convert_i32_s(ab - b)
	ac = int32(*(*int16)(unsafe.Add(a, uint32(h)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+144)) = base.F32_convert_i32_s(ac - b)
	ad = int32(*(*int16)(unsafe.Add(a, uint32(h)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+148)) = base.F32_convert_i32_s(ad - b)
	ae = int32(*(*int16)(unsafe.Add(a, uint32(h)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+152)) = base.F32_convert_i32_s(ae - b)
	af = int32(*(*int16)(unsafe.Add(a, uint32(h)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+156)) = base.F32_convert_i32_s(af - b)
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = ag + c
	ah = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	*(*float32)(unsafe.Add(a, uint32(l2)+160)) = base.F32_convert_i32_s(ah - b)
	ai = int32(*(*int16)(unsafe.Add(a, uint32(i)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+164)) = base.F32_convert_i32_s(ai - b)
	aj = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+168)) = base.F32_convert_i32_s(aj - b)
	ak = int32(*(*int16)(unsafe.Add(a, uint32(i)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+172)) = base.F32_convert_i32_s(ak - b)
	al = int32(*(*int16)(unsafe.Add(a, uint32(i)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+176)) = base.F32_convert_i32_s(al - b)
	am = int32(*(*int16)(unsafe.Add(a, uint32(i)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+180)) = base.F32_convert_i32_s(am - b)
	an = int32(*(*int16)(unsafe.Add(a, uint32(i)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+184)) = base.F32_convert_i32_s(an - b)
	ao = int32(*(*int16)(unsafe.Add(a, uint32(i)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+188)) = base.F32_convert_i32_s(ao - b)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = ap + c
	aq = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	*(*float32)(unsafe.Add(a, uint32(l2)+192)) = base.F32_convert_i32_s(aq - b)
	ar = int32(*(*int16)(unsafe.Add(a, uint32(j)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+196)) = base.F32_convert_i32_s(ar - b)
	as = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+200)) = base.F32_convert_i32_s(as - b)
	at = int32(*(*int16)(unsafe.Add(a, uint32(j)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+204)) = base.F32_convert_i32_s(at - b)
	au = int32(*(*int16)(unsafe.Add(a, uint32(j)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+208)) = base.F32_convert_i32_s(au - b)
	av = int32(*(*int16)(unsafe.Add(a, uint32(j)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+212)) = base.F32_convert_i32_s(av - b)
	aw = int32(*(*int16)(unsafe.Add(a, uint32(j)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+216)) = base.F32_convert_i32_s(aw - b)
	ax = int32(*(*int16)(unsafe.Add(a, uint32(j)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+220)) = base.F32_convert_i32_s(ax - b)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = ay + c
	az = int32(*(*int16)(unsafe.Add(a, uint32(k))))
	*(*float32)(unsafe.Add(a, uint32(l2)+224)) = base.F32_convert_i32_s(az - b)
	aA = int32(*(*int16)(unsafe.Add(a, uint32(k)+2)))
	*(*float32)(unsafe.Add(a, uint32(l2)+228)) = base.F32_convert_i32_s(aA - b)
	aB = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	*(*float32)(unsafe.Add(a, uint32(l2)+232)) = base.F32_convert_i32_s(aB - b)
	aC = int32(*(*int16)(unsafe.Add(a, uint32(k)+6)))
	*(*float32)(unsafe.Add(a, uint32(l2)+236)) = base.F32_convert_i32_s(aC - b)
	aD = int32(*(*int16)(unsafe.Add(a, uint32(k)+8)))
	*(*float32)(unsafe.Add(a, uint32(l2)+240)) = base.F32_convert_i32_s(aD - b)
	aE = int32(*(*int16)(unsafe.Add(a, uint32(k)+10)))
	*(*float32)(unsafe.Add(a, uint32(l2)+244)) = base.F32_convert_i32_s(aE - b)
	aF = int32(*(*int16)(unsafe.Add(a, uint32(k)+12)))
	*(*float32)(unsafe.Add(a, uint32(l2)+248)) = base.F32_convert_i32_s(aF - b)
	aG = int32(*(*int16)(unsafe.Add(a, uint32(k)+14)))
	*(*float32)(unsafe.Add(a, uint32(l2)+252)) = base.F32_convert_i32_s(aG - b)
	return
}
func Fn22718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, a0, a1, R, S, g, u, T, h, a2, i, a3, am, b, a4, a5 int32
	var U, j, a6, d, a7, v, w, an, ao, a8, a9, k, ap, V, ba, aq int32
	var bb, ar, W, as, X, at, au, av, x, l, aw, Y, y, ax, ay, bc int32
	var bd, z, A, az, aA, n, be, B, aB, bf, aC, bg, bh, C, aD, bi int32
	var Z, bj, aE, aa, D, ab, ac, E, aF, e, bk, F, bl, o, bm, p int32
	var bn, c, bo, bp, q, bq, f, br, G, H, aG, aH, bs, bt, r, aI int32
	var ad, bu, aJ, bv, aK, ae, aL, af, aM, aN, aO, I, s, aP, ag, J int32
	var aQ, aR, bw, bx, K, L, aS, aT, t, by, N, aU, bz, aV, bA, bB int32
	var O, aW, bC, ah, bD, aX, ai, P, aj, ak, al, bE, aY, bF, aZ, bG int32
	Q = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if Q < a0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l3)))
		R = Q
		S = Q
		for {
			g = 2
			u = l2 + S<<(uint(g)%32)
			T = 4
			h = *(*int32)(unsafe.Add(a, uint32(u-T)))
			a2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
			i = *(*int32)(unsafe.Add(a, uint32(u)))
			a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
			am = a1 + R<<(uint(g)%32)
			b = *(*int32)(unsafe.Add(a, uint32(am)))
			a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
			U = 3
			j = a4 + a5*U
			a6 = int32(uint32(j<<(uint(g)%32)+8) >> (uint(T) % 32))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a6)
			d = a2 + a3*U
			a7 = int32(uint32(d+j*U+7) >> (uint(T) % 32))
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(a7)
			v = b + g
			w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
			an = w - g
			if an == 0 {
				aa = b
				D = d
				ab = j
				ac = v
			} else {
				if w&1 == 0 {
					ao = 2
					ar = b
					W = d
					as = h + ao
					X = v
					at = j
					au = an
					av = i + ao
				} else {
					a8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
					a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
					k = 3
					ap = d * k
					V = 4
					ba = int32(uint32(j+ap+8) >> (uint(V) % 32))
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ba)
					aq = a8 + a9*k
					bb = int32(uint32(ap+aq+7) >> (uint(V) % 32))
					*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bb)
					ar = v
					W = aq
					as = h + k
					X = b + V
					at = d
					au = w - k
					av = i + k
				}
				if w == 3 {
					aa = v
					D = W
					ab = d
					ac = X
				} else {
					x = av
					l = X - 2
					aw = ar
					Y = W
					y = as
					ax = at
					ay = au
					for {
						bc = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
						bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
						z = 2
						A = 3
						az = Y * A
						aA = 8
						n = 4
						be = int32(uint32(ax+az+aA) >> (uint(n) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l+z))) = uint8(be)
						B = bc + bd*A
						aB = 7
						bf = int32(uint32(az+B+aB) >> (uint(n) % 32))
						*(*uint8)(unsafe.Add(a, uint32(aw)+3)) = uint8(bf)
						aC = 1
						bg = int32(*(*uint8)(unsafe.Add(a, uint32(y+aC))))
						bh = int32(*(*uint8)(unsafe.Add(a, uint32(x+aC))))
						C = l + n
						aD = B * A
						bi = int32(uint32(Y+aD+aA) >> (uint(n) % 32))
						*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bi)
						Z = bg + bh*A
						bj = int32(uint32(aD+Z+aB) >> (uint(n) % 32))
						*(*uint8)(unsafe.Add(a, uint32(l+5))) = uint8(bj)
						aE = ay - z
						if aE != 0 {
							x = x + z
							l = C
							aw = C
							Y = Z
							y = y + z
							ax = B
							ay = aE
							continue
						}
						break
						break
					}
					aa = C
					D = Z
					ab = B
					ac = l + 6
				}
			}
			E = 3
			aF = 8
			e = 4
			bk = int32(uint32(ab+D*E+aF) >> (uint(e) % 32))
			*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(bk)
			F = 2
			bl = int32(uint32(D<<(uint(F)%32)+e) >> (uint(e) % 32))
			*(*uint8)(unsafe.Add(a, uint32(aa)+3)) = uint8(bl)
			o = *(*int32)(unsafe.Add(a, uint32(u+e)))
			bm = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
			p = *(*int32)(unsafe.Add(a, uint32(u)))
			bn = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
			c = *(*int32)(unsafe.Add(a, uint32(am)+4))
			bo = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			bp = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
			q = bo + bp*E
			bq = int32(uint32(q<<(uint(F)%32)+aF) >> (uint(e) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bq)
			f = bm + bn*E
			br = int32(uint32(f+q*E+7) >> (uint(e) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(br)
			G = c + F
			H = *(*int32)(unsafe.Add(a, uint32(l1)+40))
			aG = H - F
			if aG == 0 {
				ai = c
				P = f
				aj = q
				ak = G
			} else {
				if H&1 == 0 {
					aH = 2
					aK = c
					ae = f
					aL = o + aH
					af = G
					aM = q
					aN = aG
					aO = p + aH
				} else {
					bs = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
					bt = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
					r = 3
					aI = f * r
					ad = 4
					bu = int32(uint32(q+aI+8) >> (uint(ad) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bu)
					aJ = bs + bt*r
					bv = int32(uint32(aI+aJ+7) >> (uint(ad) % 32))
					*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bv)
					aK = G
					ae = aJ
					aL = o + r
					af = c + ad
					aM = f
					aN = H - r
					aO = p + r
				}
				if H == 3 {
					ai = G
					P = ae
					aj = f
					ak = af
				} else {
					I = aO
					s = af - 2
					aP = aK
					ag = ae
					J = aL
					aQ = aM
					aR = aN
					for {
						bw = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
						bx = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
						K = 2
						L = 3
						aS = ag * L
						aT = 8
						t = 4
						by = int32(uint32(aQ+aS+aT) >> (uint(t) % 32))
						*(*uint8)(unsafe.Add(a, uint32(s+K))) = uint8(by)
						N = bw + bx*L
						aU = 7
						bz = int32(uint32(aS+N+aU) >> (uint(t) % 32))
						*(*uint8)(unsafe.Add(a, uint32(aP)+3)) = uint8(bz)
						aV = 1
						bA = int32(*(*uint8)(unsafe.Add(a, uint32(J+aV))))
						bB = int32(*(*uint8)(unsafe.Add(a, uint32(I+aV))))
						O = s + t
						aW = N * L
						bC = int32(uint32(ag+aW+aT) >> (uint(t) % 32))
						*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(bC)
						ah = bA + bB*L
						bD = int32(uint32(aW+ah+aU) >> (uint(t) % 32))
						*(*uint8)(unsafe.Add(a, uint32(s+5))) = uint8(bD)
						aX = aR - K
						if aX != 0 {
							I = I + K
							s = O
							aP = O
							ag = ah
							J = J + K
							aQ = N
							aR = aX
							continue
						}
						break
						break
					}
					ai = O
					P = ah
					aj = N
					ak = s + 6
				}
			}
			al = 4
			bE = int32(uint32(aj+P*3+8) >> (uint(al) % 32))
			*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bE)
			aY = 2
			bF = int32(uint32(P<<(uint(aY)%32)+al) >> (uint(al) % 32))
			*(*uint8)(unsafe.Add(a, uint32(ai)+3)) = uint8(bF)
			aZ = R + aY
			bG = *(*int32)(unsafe.Add(a, uint32(l0)+312))
			if aZ < bG {
				R = aZ
				S = S + 1
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, aY, aZ, V, W, a0, a1, a2, a3, a4, B, X, b, Y, Z, aa int32
	var a5, a6, r, x, a7, d, j, s, a8, e, ab, a9, C, ac, ad, D int32
	var E, ae, af, ag, ah, ai, aj, F, G, k, ak, al, H, am, an, ao int32
	var ap, aq, y, c, ba, t, f, l, u, bb, g, ar, bc, I, as, at int32
	var J, K, au, av, aw, ax, ay, az, L, N, n, aA, aB, O, aC, aD int32
	var aE, aF, aG, z, v, h, o, w, bd, i, aH, be, P, aI, aJ, Q int32
	var R, aK, aL, aM, aN, aO, aP, S, T, p, aQ, aR, U, aS, aT, aU int32
	var aV, aW, A, q, bf int32
	_, _, _ = a8, bb, bd
	aX = m.G0
	m.G0 = aX - 32
	aY = m.G0
	if aY < 0 {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aZ != 0 {
		goto g
	}
	V = 56
h:
	W = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1000000001 <= uint32(l2) {
		goto i
	}
j:
	B = base.B2i32(8 < W)
	X = int32(base.Ui32(int32(16)) >> (uint(B) % 32))
	b = (l2 + X - 1) & (0 - X)
	Y = b << (uint(B) % 32)
	Z = base.I32_div_u_s(int32(999999988), Y)
	if 999999989 <= uint32(Y) {
		goto k
	}
l:
	if Z < l3 {
		goto m
	}
	r = l3
n:
	*(*int32)(unsafe.Add(a, uint32(a0)+80)) = r
	if B == 0 {
		goto o
	}
	c = Fn22789(m, l0, l1, l3<<2)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if uint32(W) <= 12 {
		goto p
	}
	if l3 == 0 {
		q = c
		goto b
	}
	v = b << 1
	h = 0
	o = r
q:
	w = l3 - h
	bd = base.B2i32(uint32(o) < uint32(w))
	if uint32(o) < uint32(w) {
		goto r
	}
	i = w
s:
	aH = Fn22788(m, l0, l1, i*b<<1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if i == 0 {
		A = h
		goto c
	}
	P = i & 3
	if P == 0 {
		goto t
	}
	if uint32(o) < uint32(w) {
		goto u
	}
	aI = w
v:
	aJ = h + P
	Q = aH
	R = c + h<<2
	aK = P
w:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	aL = Q + v
	aM = aK - 1
	if aM != 0 {
		Q = aL
		R = R + 4
		aK = aM
		goto w
	}
	aN = aL
	aO = aJ
	aP = aI & -4
	S = aJ
x:
	if uint32(i) < 4 {
		A = aO
		goto c
	}
	T = aN
	p = c + S<<2
	aQ = 0 - S
	aR = aP
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	U = 4
	aS = T + v
	*(*int32)(unsafe.Add(a, uint32(p+U))) = aS
	aT = aS + v
	*(*int32)(unsafe.Add(a, uint32(p+8))) = aT
	aU = aT + v
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aU
	aV = aQ - U
	aW = aR - U
	if aW != 0 {
		T = aU + v
		p = p + 16
		aQ = aV
		aR = aW
		goto y
	}
	A = 0 - aV
c:
	if uint32(A) < uint32(l3) {
		h = A
		o = i
		goto q
	}
	q = c
b:
	bf = m.G0
	m.G0 = bf + 32
	return q
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = 212
	goto h
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(a1)+20)) = 38654705718
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.T0[a3].(func(*base.Module, int32))(m, l0)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		goto j
	}
a:
	return 0
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = 70
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.T0[a5].(func(*base.Module, int32))(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto l
m:
	r = Z
	goto n
o:
	x = Fn22789(m, l0, l1, l3<<2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if l3 == 0 {
		q = x
		goto b
	}
	d = 0
	j = r
z:
	s = l3 - d
	a8 = base.B2i32(uint32(j) < uint32(s))
	if uint32(j) < uint32(s) {
		goto A
	}
	e = s
B:
	ab = Fn22788(m, l0, l1, e*b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if e == 0 {
		y = d
		goto d
	}
	C = e & 3
	if C == 0 {
		goto C
	}
	if uint32(j) < uint32(s) {
		goto D
	}
	ac = s
E:
	ad = d + C
	D = ab
	E = x + d<<2
	ae = C
F:
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	af = D + b
	ag = ae - 1
	if ag != 0 {
		D = af
		E = E + 4
		ae = ag
		goto F
	}
	ah = af
	ai = ad
	aj = ac & -4
	F = ad
G:
	if uint32(e) < 4 {
		y = ai
		goto d
	}
	G = ah
	k = x + F<<2
	ak = aj
	al = 0 - F
H:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	H = 4
	am = G + b
	*(*int32)(unsafe.Add(a, uint32(k+H))) = am
	an = am + b
	*(*int32)(unsafe.Add(a, uint32(k+8))) = an
	ao = an + b
	*(*int32)(unsafe.Add(a, uint32(k+12))) = ao
	ap = al - H
	aq = ak - H
	if aq != 0 {
		G = ao + b
		k = k + 16
		ak = aq
		al = ap
		goto H
	}
	y = 0 - ap
d:
	if uint32(y) < uint32(l3) {
		d = y
		j = e
		goto z
	}
	q = x
	goto b
A:
	e = j
	goto B
C:
	ah = ab
	ai = d
	aj = e
	F = d
	goto G
D:
	ac = j
	goto E
p:
	if l3 == 0 {
		q = c
		goto b
	}
	t = b << 1
	f = 0
	l = r
I:
	u = l3 - f
	bb = base.B2i32(uint32(l) < uint32(u))
	if uint32(l) < uint32(u) {
		goto J
	}
	g = u
K:
	ar = Fn22788(m, l0, l1, g*b<<1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if g == 0 {
		z = f
		goto e
	}
	I = g & 3
	if I == 0 {
		goto L
	}
	if uint32(l) < uint32(u) {
		goto M
	}
	as = u
N:
	at = f + I
	J = ar
	K = c + f<<2
	au = I
O:
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	av = J + t
	aw = au - 1
	if aw != 0 {
		J = av
		K = K + 4
		au = aw
		goto O
	}
	ax = av
	ay = at
	az = as & -4
	L = at
P:
	if uint32(g) < 4 {
		z = ay
		goto e
	}
	N = ax
	n = c + L<<2
	aA = 0 - L
	aB = az
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	O = 4
	aC = N + t
	*(*int32)(unsafe.Add(a, uint32(n+O))) = aC
	aD = aC + t
	*(*int32)(unsafe.Add(a, uint32(n+8))) = aD
	aE = aD + t
	*(*int32)(unsafe.Add(a, uint32(n+12))) = aE
	aF = aA - O
	aG = aB - O
	if aG != 0 {
		N = aE + t
		n = n + 16
		aA = aF
		aB = aG
		goto Q
	}
	z = 0 - aF
e:
	if uint32(z) < uint32(l3) {
		f = z
		l = g
		goto I
	}
	q = c
	goto b
J:
	g = l
	goto K
L:
	ax = ar
	ay = f
	az = g
	L = f
	goto P
M:
	as = l
	goto N
r:
	i = o
	goto s
t:
	aN = aH
	aO = h
	aP = i
	S = h
	goto x
u:
	aI = o
	goto v
}
func Fn22793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, R, S, g, T, U, V, p, W, X, Y, q, r, s, t, h int32
	var u, v, w, i, Z, x, y, e, aa, ab, z, ac, c, k, f, b int32
	var ad, d, ae, af, ag, ah, ai, aj, ak, A, al, am, an, ao, ap, aq int32
	var ar, as, B, at, au, av, aw, ax, ay, az, aA, C, D, aB, aC, aD int32
	var aE, aF, aG, aH, aI, E, aJ, l, F, G, H, aK, aL, aM, aN, n int32
	var I, aO, aP, aQ, aR, J, K, L, aS, N, O, o, aT, P, aU, Q int32
	var aV, aW, aX int32
	var aY int64
	j = 0
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < j {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	aY = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = base.I64_rotl(aY, int64(32))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch T {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = 48
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.T0[aV].(func(*base.Module, int32))(m, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
a:
	aX = m.G0
	m.G0 = aX + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 15458
	H = g + 72
	aK = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if aK != 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aM <= 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	n = H
	I = j
i:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aQ = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, aN<<1+4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if J < K {
		n = n + 4
		I = J
		goto i
	}
	L = K
j:
	if L <= 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = aS<<1 + 4
	O = 0
	o = H
k:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if N != 0 {
		goto l
	}
m:
	P = O + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if P < aU {
		O = P
		o = o + 4
		goto k
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if V == 3 {
		goto n
	}
	p = 15457
o:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	W = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if W == 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if Y != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if q <= 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	s = r + 56
	t = q
	h = j
r:
	u = h << 2
	v = *(*int32)(unsafe.Add(a, uint32(r+36+u)))
	if h == 0 {
		goto c
	}
	w = h
	i = s
s:
	Z = *(*int32)(unsafe.Add(a, uint32(i-20)))
	if Z != v {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 0 {
		l = t
		F = y
		goto u
	}
c:
	e = v<<9 - 512
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = 23882208
	k = 0
v:
	f = k + z
	b = 255
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 1
	ae = base.I32_div_s((b-ad<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c+15))))
	ag = base.I32_div_s((b-af<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+60))) = ag
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	ai = base.I32_div_s((b-ah<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+56))) = ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	ak = base.I32_div_s((b-aj<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+52))) = ak
	A = 12
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	am = base.I32_div_s((b-al<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+48))) = am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	ao = base.I32_div_s((b-an<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+44))) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aq = base.I32_div_s((b-ap<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+40))) = aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	as = base.I32_div_s((b-ar<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = as
	B = 8
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+B))))
	au = base.I32_div_s((b-at<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+32))) = au
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aw = base.I32_div_s((b-av<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+28))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	ay = base.I32_div_s((b-ax<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+24))) = ay
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aA = base.I32_div_s((b-az<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aA
	C = 16
	D = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c+D))))
	aC = base.I32_div_s((b-aB<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+C))) = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aE = base.I32_div_s((b-aD<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+A))) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aG = base.I32_div_s((b-aF<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+B))) = aG
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	aI = base.I32_div_s((b-aH<<(uint(d)%32))*b, e)
	*(*int32)(unsafe.Add(a, uint32(f+D))) = aI
	E = k - -64
	if E != 1024 {
		c = c + C
		k = E
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	l = aJ
	F = z
u:
	*(*int32)(unsafe.Add(a, uint32(s+u))) = F
	G = h + 1
	if G < l {
		t = l
		h = G
		goto r
	}
	goto a
e:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if U != 3 {
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 15455
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 15454
	goto a
n:
	p = 15456
	goto o
p:
	Fn22794(m, l0)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto q
	}
b:
	return
t:
	x = w - 1
	if x != 0 {
		w = x
		i = i + 4
		goto s
	}
	goto c
h:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	L = aL
	goto j
l:
	base.MemoryFill(m, aT, int32(0), N)
	goto m
}
func Fn22800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, S, T, h, U, V, W, q, X, Y, Z, r, s, t, u, i int32
	var v, w, x, j, aa, y, z, d, ab, ac, A, ad, b, l, e, f int32
	var ae, c, g, af, ag, ah, ai, aj, ak, al, B, am, an, ao, ap, aq int32
	var ar, as, at, C, au, av, aw, ax, ay, az, aA, aB, D, E, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, F, aK, n, G, H, I, aL, aM, aN, aO int32
	var o, J, aP, aQ, aR, aS, K, L, N, aT, O, P, p, aU, Q, aV int32
	var R, aW, aX, aY int32
	var aZ int64
	k = 0
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < k {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	aZ = *(*int64)(unsafe.Add(a, uint32(h)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+132)) = base.I64_rotl(aZ, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch U {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = 48
	aW = *(*int32)(unsafe.Add(a, uint32(R)))
	m.T0[aW].(func(*base.Module, int32))(m, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
a:
	aY = m.G0
	m.G0 = aY + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 15466
	I = h + 72
	aL = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if aL != 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aN <= 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	o = I
	J = k
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, aO<<2+8)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	K = J + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if K < L {
		o = o + 4
		J = K
		goto i
	}
	N = L
j:
	if N <= 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	O = aT<<2 + 8
	P = 0
	p = I
k:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if O != 0 {
		goto l
	}
m:
	Q = P + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Q < aV {
		P = Q
		p = p + 4
		goto k
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if W == 3 {
		goto n
	}
	q = 15465
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	X = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if X == 0 {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if Z != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if r <= 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	t = s + 56
	u = r
	i = k
r:
	v = i << 2
	w = *(*int32)(unsafe.Add(a, uint32(s+36+v)))
	if i == 0 {
		goto c
	}
	x = i
	j = t
s:
	aa = *(*int32)(unsafe.Add(a, uint32(j-20)))
	if aa != w {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z != 0 {
		n = u
		G = z
		goto u
	}
c:
	d = w<<9 - 512
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	A = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = 23882704
	l = 0
v:
	e = l + A
	f = 255
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = 1
	g = 4095
	af = base.I32_div_s((f-ae<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	ah = base.I32_div_s((f-ag<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+60))) = ah
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	aj = base.I32_div_s((f-ai<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+56))) = aj
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	al = base.I32_div_s((f-ak<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+52))) = al
	B = 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+B))))
	an = base.I32_div_s((f-am<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+48))) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	ap = base.I32_div_s((f-ao<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+44))) = ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	ar = base.I32_div_s((f-aq<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+40))) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	at = base.I32_div_s((f-as<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = at
	C = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+C))))
	av = base.I32_div_s((f-au<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+32))) = av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	ax = base.I32_div_s((f-aw<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+28))) = ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	az = base.I32_div_s((f-ay<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+24))) = az
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aB = base.I32_div_s((f-aA<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aB
	D = 16
	E = 4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b+E))))
	aD = base.I32_div_s((f-aC<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+D))) = aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	aF = base.I32_div_s((f-aE<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+B))) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	aH = base.I32_div_s((f-aG<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+C))) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	aJ = base.I32_div_s((f-aI<<(uint(c)%32))*g, d)
	*(*int32)(unsafe.Add(a, uint32(e+E))) = aJ
	F = l - -64
	if F != 1024 {
		b = b + D
		l = F
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	n = aK
	G = A
u:
	*(*int32)(unsafe.Add(a, uint32(t+v))) = G
	H = i + 1
	if H < n {
		u = n
		i = H
		goto r
	}
	goto a
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if V != 3 {
		*(*int32)(unsafe.Add(a, uint32(h)+8)) = 15463
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 15462
	goto a
n:
	q = 15464
	goto o
p:
	Fn22801(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto q
	}
b:
	return
t:
	y = x - 1
	if y != 0 {
		x = y
		j = j + 4
		goto s
	}
	goto c
h:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	N = aM
	goto j
l:
	base.MemoryFill(m, aU, int32(0), O)
	goto m
}
func Fn23044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, B, C, g, D, E, F, G, H, I, J, K, d int32
	var L, N, O, l, P, Q, R, S, T, e, U, V, W, n, X, Y int32
	var Z, aa, ab, f, ac, ad, ae, o, af, ag, ah, ai, aj, p, ak, al int32
	var am, an, c, ao, ap, aq, q, ar, as, at, au, av, r, aw, ax, ay int32
	var s, t, u, v, az, aA, aB, h, i, j, k, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, w, aQ int32
	var aR, aS, aT, aU, aV, x int64
	_, _, _, _, _, _, _, _, _ = G, I, P, R, X, Z, af, ah, ap
	y = m.G0
	b = y - 144
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	if A == 2 {
		goto c
	}
	B = Fn26563(m, 25705428)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -4431330874815938560
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -4431395460543938560
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -4433057288139309056
	g = Fn25472(m, 76)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	d = Fn25472(m, 344)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d != 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < T {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	e = Fn25472(m, 344)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if e != 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
f:
	f = Fn25472(m, 344)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if f != 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aj {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	p = Fn25472(m, 88)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23892854
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	aV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aV
	Fn26754(m, b+48, b+8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = Fn24121(m, p, b+48)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = 23935464
	*(*int64)(unsafe.Add(a, uint32(c)+77)) = x
	ap = Fn26714(m, b+48)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar <= q {
		goto p
	}
	t = d
	u = e
	v = f
q:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	m.T0[aA].(func(*base.Module, int32))(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = q
	i = t
	j = u
	k = v
h:
	if k != 0 {
		goto r
	}
s:
	if j != 0 {
		goto t
	}
u:
	if i != 0 {
		goto v
	}
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.T0[aM].(func(*base.Module, int32))(m, h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[114])) = aO
	Fn26564(m, 25705428)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
b:
	aQ = *(*int32)(unsafe.Add(a, _consts[112]))
	m.G0 = b + 144
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25705420
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25705416
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ
	return
c:
	w = *(*int32)(unsafe.Add(a, _consts[114]))
	if w <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	goto b
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23892758
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn26754(m, b+48, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn24948(m, g, b+48, 28800000, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26714(m, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23892770
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	aS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aS
	Fn26754(m, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 1
	P = Fn24967(m, d, b+48, 25200000, 0, b+128, l, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn26714(m, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23892794
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	aT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aT
	Fn26754(m, b+48, b+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 1
	X = Fn24967(m, e, b+48, 28800000, 0, b+120, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, b+48)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 23892828
	ad = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	aU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aU
	Fn26754(m, b+48, b+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	o = 1
	af = Fn24967(m, f, b+48, 32400000, 0, b+112, o, o)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, b+48)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto g
o:
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < al {
		h = g
		i = d
		j = e
		k = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	h = g
	i = d
	j = e
	k = f
	goto h
p:
	Fn24518(m, c, d, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn24518(m, c, e, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn24518(m, c, f, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn24513(m, c, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	r = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aw <= r {
		goto w
	}
	Fn24990(m, 12, 15762)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	s = 0
	t = s
	u = s
	v = r
	goto q
w:
	*(*int32)(unsafe.Add(a, _consts[112])) = c
	Fn24990(m, 12, 15762)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto j
r:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	m.T0[aD].(func(*base.Module, int32))(m, k)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto s
t:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	m.T0[aG].(func(*base.Module, int32))(m, j)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto u
v:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32))(m, i)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn23900(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, ai, aj, ak, A, B, al, am, C, D, r, E, F, an, ao, ap int32
	var G, H, aq, ar, s, as, at, au, av, I, J, k, aw, ax, K, ay int32
	var L, N, O, az, aA, aB, P, c, f, aC, Q, R, S, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, l, t, T, aL, aM, aN, aO, U, g, V, n int32
	var u, aP, W, X, aQ, Y, v, Z, aa, o, aR, aS, b, d, w, aT int32
	var aU, aV, aW, x, aX, aY, aZ, a0, ab, ac, ad, ae, a1, a2, h, y int32
	var i, p, a3, a4, a5, a6, af, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, e, bo, bp, bq, br int32
	var q, j, z, ag int64
	var bs float64
	_ = bd
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ah {
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if ai&1 != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aj {
	case 0, 9:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	case 7:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bo != 0 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0 - e
	goto c
f:
	e = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto f
q:
	bk = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn23611(m, l1, bk, bl, 1, l2)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bn = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = bn
	goto b
p:
	bg = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn23616(m, l1, bg, bh, l2)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = bj
	goto b
o:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l0)+16)))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aS = m.G0
	b = aS - 160
	m.G0 = b
	d = b + 96
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(w)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(w)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if aT == 1 {
		goto s
	}
t:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(x)
	if 9223372036854775809 <= uint64(q) {
		goto u
	}
	if q == 0 {
		goto g
	}
	ag = q
v:
	Fn23608(m, b+96, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn23606(m, b+96)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a0 == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ac = ab + o
	*(*int32)(unsafe.Add(a, uint32(b+104))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ae = ad + o
	*(*int32)(unsafe.Add(a, uint32(b+128))) = ae
	if (base.B2i32(o < 0)^base.B2i32(ac < ab)|(base.B2i32(o < 0)^base.B2i32(ae < ad)))&255 == 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
		a2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
		*(*int32)(unsafe.Add(a, uint32(b+8))) = a1 + a2
	}
g:
	h = b + 8
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 20
	i = b + 68
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 8927
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 11884901889
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967291705032713
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 3
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = y
	p = Fn23609(m, b+96, h, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a4 {
		goto d
	}
	Fn23610(m, l1, p, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a6 {
		goto d
	}
	af = 0
	Fn23611(m, l1, af, aR, af, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < a8 {
		goto d
	}
	Fn23612(m, l1, p, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
d:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ba != 0 {
		goto w
	}
x:
	bd = Fn23597(m, b+96)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	m.G0 = b + 160
	bf = int32(*(*int16)(unsafe.Add(a, uint32(l0)+18)))
	e = bf
	goto b
n:
	L = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	N = -1
	O = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if O != N {
		goto y
	}
	c = -2147483648
z:
	if L == N {
		goto A
	}
	f = 0 - L
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aC == 0 {
		goto C
	}
	if c < f {
		goto D
	}
	R = c
E:
	S = R
F:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aD == 0 {
		l = c
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn23616(m, l1, S, aG, l2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aI == 0 {
		l = c
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = c + base.B2i32(c == f)&base.B2i32(aJ+aK-1 != aE+aF-1)
h:
	t = 0
	T = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(aM == t) == 0 {
		goto G
	}
	U = t
H:
	if T != 0 {
		goto I
	}
	g = 2147483647
J:
	V = 1
	n = U - aL + V
	u = 0
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aP == V {
		goto K
	}
	if f < l {
		goto L
	}
	X = n
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aQ == 0 {
		v = X
		goto i
	}
	if f < l {
		goto N
	}
	Y = g
O:
	v = Y
i:
	Z = u - v
	if Z < u {
		goto P
	}
	aa = Z
Q:
	e = aa
	goto b
m:
	F = int32(*(*int16)(unsafe.Add(a, uint32(l0)+14)))
	if F == -1 {
		goto R
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if an == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = ao + ap - 1
T:
	H = G - F + 1
U:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn23616(m, l1, H, aq, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	s = 0
	as = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if at == s {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = au + av - 1 ^ -1
W:
	J = as + I
	if J < s {
		goto X
	}
	k = J
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(aw == 0) == 0 {
		e = k
		goto b
	}
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if ax <= 0 {
		e = k
		goto b
	}
	K = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if ay < K {
		goto Z
	}
aa:
	e = k
	goto b
l:
	A = int32(*(*int16)(unsafe.Add(a, uint32(l0)+10)))
	if A == -1 {
		goto ab
	}
	B = 0 - A
ac:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn23616(m, l1, B, al, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = 0
	D = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if D != 0 {
		goto ad
	}
	r = -2147483647
ae:
	if r < C {
		goto af
	}
	E = r
ag:
	e = E
	goto b
k:
	Fn23638(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		goto f
	}
a:
	return
ab:
	B = -2147483648
	goto ac
ad:
	r = D
	goto ae
af:
	E = C
	goto ag
R:
	H = -2147483648
	goto U
S:
	G = 0
	goto T
V:
	I = -1
	goto W
X:
	k = s
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = K
	goto aa
y:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if az == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = aA + aB - 1
ai:
	c = P - O + 1
	goto z
ah:
	P = 0
	goto ai
A:
	f = -2147483648
	goto B
C:
	if f < c {
		goto aj
	}
	Q = c
ak:
	S = Q
	goto F
aj:
	Q = f
	goto ak
D:
	R = f
	goto E
G:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = aN + aO - 1
	goto H
I:
	g = t - T
	goto J
K:
	if g < n {
		goto al
	}
	W = n
am:
	v = W
	goto i
al:
	W = g
	goto am
L:
	X = g
	goto M
N:
	Y = n
	goto O
P:
	aa = u
	goto Q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn25474(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(aW)
	goto t
u:
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+112)) = uint8(aX)
	ag = 0 - q
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn25474(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto x
r:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	bs = m.T0[bq].(func(*base.Module, int32, int32) float64)(m, l1, 3)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if base.F64_eq(bs, float64(0)) != 0 {
		goto c
	}
	goto e
	goto e
}
func Fn23944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ct, o, a0, a1, cu, a2, cv, cw, e, cx, cy, F, cz, cA, cB, cC int32
	var cD, ag, cE, ah, cF, a3, ai, cG, a4, cH, cI, a5, cJ, cK, cL, cM int32
	var cN, cO, aj, ak, cP, k, a6, cQ, cR, cS, a7, a8, G, al, cT, a9 int32
	var cU, ba, bb, bc, bd, cV, am, be, bf, bg, H, I, cW, J, K, an int32
	var cX, c, bh, i, ao, ap, cY, p, cZ, c0, f, c1, aq, bi, ar, L int32
	var bj, bk, bl, c2, N, as, bm, at, au, c3, b, av, aw, bn, bo, u int32
	var bp, ax, O, ay, c4, bq, br, bs, az, bt, v, P, l, c5, w, bu int32
	var aA, aB, x, aC, bv, c6, c7, q, bw, c8, bx, by, c9, Q, aD, bz int32
	var bA, aE, bB, R, bC, aF, S, y, z, bD, da, db, bE, bF, bG, r int32
	var bH, dc, bI, bJ, dd, T, aG, U, A, bK, bL, V, de, aH, aI, bM int32
	var bN, aJ, bO, W, bP, bQ, bR, B, X, df, aK, aL, dg, aM, dh, d int32
	var bS, bT, bU, C, di, Y, dj, g, dk, dl, Z, dm, dn, do, dp, dq int32
	var aN, dr, aO, ds, bV, aP, dt, bW, du, dv, bX, dw, dx, dy, dz, dA int32
	var dB, aQ, aa, ab, bY, dC, bZ, n, b0, dD, dE, b1, dF, dG, aR, dH int32
	var ac, dI, dJ, b2, D, b3, b4, b5, dK, b6, dL, dM, dN, b7, b8, dO int32
	var dP, j, dQ, dR, h, aS, s, dS, dT, dU, dV, aT, dW, t, aU, ad int32
	var b9, ca, cb, ae, dX, aV, dY, cc, cd, dZ, ce, cf, cg, d0, d1, af int32
	var ch, ci, cj, ck, d2, cl, aW, cm, cn, aX, E, co, aY, d3, cp, aZ int32
	var d4, cq, d5 int32
	var d6, cr, d7, d8, cs, d9 int64
	_, _ = cW, c5
	ct = m.G0
	o = ct - 16
	m.G0 = o
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = a1 - cu
	if a2+1 < a0 {
		goto C
	}
	if a0 <= a2 {
		goto D
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ak
	cP = 256
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = a1
	k = o + 4
	a6 = 0
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cQ != 0 {
		G = a6
		al = ak
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cR != 1 {
		G = a6
		al = ak
		goto k
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	a7 = cS & 112
	a8 = 0
	G = base.B2i32(a7 == a8)
	al = base.B2i32(a7 != a8)
k:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if cT != 0 {
		goto l
	}
	a9 = 1
	cU = *(*int32)(unsafe.Add(a, uint32(k)))
	if cU != a9 {
		goto l
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	bb = ba & 112
	bc = 0
	if (G|base.B2i32(bb == bc))&1 == bc {
		am = ba
		be = a9
		goto m
	}
	if bb != 0 {
		goto E
	}
	bd = al
F:
	C = bd
e:
	if C == -2147483648 {
		goto G
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C != 0 {
		aa = Y
		goto f
	}
	if 0 <= Y {
		aa = Y
		goto f
	}
	Fn23946(m, l0, l1, Y, l3)
	a = m.M
	dj = m.G0
	g = dj - 32
	m.G0 = g
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = dk - dl + 1
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dm != 0 {
		goto g
	}
	dn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dn != 1 {
		goto g
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if do&112 != 0 {
		goto g
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z <= dp {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Z
	dq = *(*int32)(unsafe.Add(a, uint32(l3)))
	aQ = dq | 1024
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aQ
c:
	m.G0 = g + 32
b:
	m.G0 = o + 16
	return
f:
	if aa != 0 {
		goto H
	}
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = bY - dC + 1
	if ab <= bZ {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bY-n+1 < ab {
		goto J
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if dP == 0 {
		goto b
	}
	j = ab - bZ
	if n != 1 {
		goto o
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dQ != 0 {
		goto o
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dR&112 == 0 {
		cq = ab
		goto K
	}
o:
	h = l0 + 9
	aS = 0
	if j == aS {
		goto L
	}
	s = n + j
	if s <= 1 {
		goto M
	}
	if n <= 49 {
		goto N
	}
	aT = n
O:
	if j <= 49 {
		goto P
	}
	t = j
Q:
	aU = 1
	ad = h + aT - aU
	b9 = t + ad
	ca = j - t
	cb = ca + aU
	if cb == aU {
		goto R
	}
	if uint32(s) <= 49 {
		goto S
	}
	cc = s
T:
	if aT == 0 {
		goto U
	}
	cd = 2
	dZ = *(*int32)(unsafe.Add(a, uint32(cb<<(uint(cd)%32))+uint32(_consts[115])))
	ce = 0
	cf = ce - ca
	cg = cf << (uint(cd) % 32)
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[115])))
	d1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[116])))
	af = ad
	ch = ce
V:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cj = int32(uint32(int32(uint32(ci)>>(uint(cf)%32))*d1) >> 17)
	ck = af + t
	if uint32(ck) <= uint32(h+cc-1) {
		goto W
	}
X:
	cl = (ci - cj*d0) * dZ
	aW = af - 1
	if uint32(h) <= uint32(aW) {
		af = aW
		ch = cl
		goto V
	}
	cm = aW
	cn = cl
Y:
	aX = cn
	E = cm + t
p:
	if uint32(E) < uint32(h) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aX)
	co = E - 1
	if uint32(co) < uint32(h) {
		goto q
	}
	aY = co
Z:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(d3)
	cp = aY - 1
	if uint32(h) <= uint32(cp) {
		aY = cp
		goto Z
	}
q:
	aZ = s
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cq = d4
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cq - j
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = d5 | 1024
	goto b
C:
	cv = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = cv
	goto f
D:
	cw = m.G0
	e = cw - 32
	m.G0 = e
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = cx - cy + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cz != 0 {
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cA != 1 {
		goto h
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cB&112 != 0 {
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F <= cC {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	cD = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = cD | 1024
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aj
d:
	m.G0 = e + 32
	goto b
h:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ag | 4096
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = F - cE
	if ah <= 0 {
		goto aa
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = d6
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cr
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cF
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = d7
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 - ah
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.I32_wrap_i64(cr) - ah
	ai = l0 + 9
	Fn23943(m, l0, e, ai, a3, l2, l3)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn23946(m, l0, e, cG, l3)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a4&32 != 0 {
		goto ab
	}
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F < cH {
		goto ad
	}
ae:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if cL != 0 {
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cM != 1 {
		goto d
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cN&112 != 0 {
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l3)))
	aj = cO | 1024
	goto s
aa:
	if ag&32 == 0 {
		goto d
	}
	aj = ag | 12288
	goto s
ab:
	*(*int32)(unsafe.Add(a, uint32(l3))) = a4 | 8192
	goto ac
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = 1
	cJ = Fn23948(m, ai, cI, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cK - a5
	goto ae
m:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if (am|bf)&64 != 0 {
		goto af
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cW = base.B2i32(I < H)
	if I < H {
		goto ag
	}
	J = k
ah:
	if I < H {
		goto ai
	}
	K = l0
aj:
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if an <= 49 {
		goto ak
	}
	c = an
al:
	bh = 9
	i = K + bh
	ao = J + bh
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if ap <= 49 {
		goto am
	}
	p = ap
an:
	cZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	f = cZ - c0
	c1 = m.G0
	aq = c1 - 80
	m.G0 = aq
	if f == 0 {
		goto ao
	}
	if f <= 49 {
		goto ap
	}
	as = f + p
	if as < c {
		goto aq
	}
	if as <= c+1 {
		at = as
		goto t
	}
	d = -1
a:
	m.G0 = aq + 80
	if I < H {
		goto ar
	}
	bS = 1
as:
	if d == -2147483648 {
		goto at
	}
	bT = d * bS
au:
	bU = bT
av:
	C = bU
	goto e
l:
	if G != 0 {
		C = -1
		goto e
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	am = cV
	be = 1
	goto m
E:
	bd = -1
	goto F
af:
	if am&64 == 0 {
		bU = be
		goto av
	}
	if bf&64 != 0 {
		goto aw
	}
	bg = -1
ax:
	C = bg
	goto e
aw:
	bg = 0
	goto ax
ag:
	J = l0
	goto ah
ai:
	K = k
	goto aj
ak:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[117]))))
	c = cX
	goto al
am:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[117]))))
	p = cY
	goto an
ao:
	if p < c {
		goto ay
	}
	if c < p {
		goto az
	}
	bi = c - 1
	ar = ao + bi
	L = bi + i
aA:
	if uint32(L) < uint32(i) {
		goto aB
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if uint32(bk) < uint32(bj) {
		goto aC
	}
	bl = 1
	if uint32(bk) <= uint32(bj) {
		ar = ar - bl
		L = L - bl
		goto aA
	}
	d = -1
	goto a
ay:
	d = 1
	goto a
az:
	d = -1
	goto a
aB:
	d = 0
	goto a
aC:
	d = 1
	goto a
t:
	if uint32(at) < 72 {
		b = aq
		av = 0
		goto u
	}
	au = Fn25472(m, at+2)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto aD
	}
	if au != 0 {
		b = au
		av = au
		goto u
	}
	d = -2147483648
	goto a
aE:
	if c+1 < N {
		goto aF
	}
	if c < N {
		goto aG
	}
	bm = c
aH:
	at = bm
	goto t
ap:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))))
	N = p + c2
	if c <= N {
		goto aE
	}
	d = 1
	goto a
aq:
	d = 1
	goto a
aF:
	d = -1
	goto a
aG:
	bm = N
	goto aH
u:
	aw = -1
	bn = 0
	bo = p + b
	u = c + b
	if f == bn {
		bt = bo
		goto v
	}
	bp = f + b
	ax = f + bo
	if base.B2i32(i == b)&base.B2i32(f <= c) == 0 {
		goto aI
	}
	v = bp
	P = i + f
	l = ax
w:
	c5 = base.B2i32(uint32(u) < uint32(l))
	if uint32(u) < uint32(l) {
		goto aJ
	}
	w = u
aK:
	bu = 0
	if uint32(u) < uint32(l) {
		goto aL
	}
	aA = l
aM:
	if uint32(v) < uint32(aA) {
		goto aN
	}
	bB = ao
	R = v
	bC = P
	aF = bu
aO:
	if uint32(R) < uint32(w) {
		goto aP
	}
	U = R
	A = aF
aQ:
	if A != 0 {
		goto aR
	}
	bQ = U
	bR = b
aS:
	B = bQ - bR
x:
	if 0 <= B {
		goto aT
	}
	aM = aw
aU:
	if av == 0 {
		d = aM
		goto a
	}
	Fn25474(m, av)
	a = m.M
	dh = m.ExcPending
	if dh == 0 {
		d = aM
		goto a
	}
aD:
	return
v:
	v = b
	P = i
	l = bt
	goto w
aI:
	if f <= 0 {
		bt = ax
		goto v
	}
	O = i
	ay = b
aV:
	if uint32(O) < uint32(i+c) {
		goto aW
	}
	bq = bn
aX:
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(bq)
	br = 1
	bs = O + br
	az = ay + br
	if uint32(az) < uint32(bp) {
		O = bs
		ay = az
		goto aV
	}
	v = az
	P = bs
	l = ax
	goto w
aW:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bq = c4
	goto aX
aJ:
	w = l
	goto aK
aL:
	aA = u
	goto aM
aN:
	aB = ao
	x = v
	aC = P
	bv = bu
aY:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	q = bv + c6 + aw*c7
	if uint32(q) <= 9 {
		goto aZ
	}
	if 0 <= q {
		goto a0
	}
	bx = q + 100
	by = int32(uint32(int32(uint32(bx)>>1)*26215) >> 17)
	c9 = by*246 + bx
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c9)
	Q = by - 10
y:
	aD = 1
	bz = aB + aD
	bA = aC + aD
	aE = x + aD
	if uint32(aE) < uint32(aA) {
		aB = bz
		x = aE
		aC = bA
		bv = Q
		goto aY
	}
	bB = bz
	R = aE
	bC = bA
	aF = Q
	goto aO
aZ:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(q)
	Q = 0
	goto y
a0:
	bw = int32(uint32(int32(uint32(q)>>1)*26215) >> 17)
	c8 = bw*246 + q
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(c8)
	Q = bw
	goto y
aP:
	S = bB
	y = R
	z = bC
	bD = aF
a1:
	if uint32(z) < uint32(i+c) {
		goto a2
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bE = S + 1
	bF = z
	bG = aw * db
a3:
	r = bD + bG
	if uint32(r) <= 9 {
		goto a4
	}
	if 0 <= r {
		goto a5
	}
	bI = r + 100
	bJ = int32(uint32(int32(uint32(bI)>>1)*26215) >> 17)
	dd = bJ*246 + bI
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(dd)
	T = bJ - 10
z:
	aG = y + 1
	if uint32(aG) < uint32(w) {
		S = bE
		y = aG
		z = bF
		bD = T
		goto a1
	}
	U = aG
	A = T
	goto aQ
a2:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bE = S
	bF = z + 1
	bG = da
	goto a3
a4:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(r)
	T = 0
	goto z
a5:
	bH = int32(uint32(int32(uint32(r)>>1)*26215) >> 17)
	dc = bH*246 + r
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(dc)
	T = bH
	goto z
a6:
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(A)
	B = U + 1 - b
	goto x
aR:
	if 0 < A {
		goto a6
	}
	bK = 1
	if uint32(b) < uint32(w) {
		goto a7
	}
	bO = bK
	W = b
a8:
	bP = bO + (A ^ -1)
	if bP == 0 {
		goto a9
	}
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(bP)
	bQ = b
	bR = W + 1
	goto aS
a7:
	bL = bK
	V = b
ba:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aH = 9
	aI = bL - de + aH
	bM = base.B2i32(aH < aI)
	if aH < aI {
		goto bb
	}
	bN = aI
bc:
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bN)
	aJ = V + 1
	if uint32(aJ) < uint32(w) {
		bL = bM
		V = aJ
		goto ba
	}
	bO = bM
	W = aJ
	goto a8
bb:
	bN = 0
	goto bc
a9:
	B = b - W
	goto x
aT:
	if uint32(B) < 2 {
		aL = b
		goto A
	}
	X = b
bd:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if df != 0 {
		aL = X
		goto A
	}
	aK = X + 1
	if uint32(aK) < uint32(b+B-1) {
		X = aK
		goto bd
	}
	aL = aK
A:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	aM = base.B2i32(dg != 0)
	goto aU
ar:
	bS = -1
	goto as
at:
	bT = -2147483648
	goto au
G:
	di = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = di | 16
	goto b
g:
	aN = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN | 4096
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = Z - dr
	if aO <= 0 {
		goto be
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(g))) = d8
	cs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cs
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ds
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = d9
	bV = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bV - aO
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.I32_wrap_i64(cs) - aO
	aP = l0 + 9
	Fn23943(m, l0, g, aP, bV, l2, l3)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn23946(m, l0, g, dt, l3)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bW&32 != 0 {
		goto bf
	}
bg:
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Z < du {
		goto bh
	}
bi:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if dy != 0 {
		goto c
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dz != 1 {
		goto c
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dA&112 != 0 {
		goto c
	}
	dB = *(*int32)(unsafe.Add(a, uint32(l3)))
	aQ = dB | 1024
	goto n
be:
	if aN&32 == 0 {
		goto c
	}
	aQ = aN | 12288
	goto n
bf:
	*(*int32)(unsafe.Add(a, uint32(l3))) = bW | 8192
	goto bg
bh:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bX = 1
	dw = Fn23948(m, aP, dv, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dx - bX
	goto bi
H:
	Fn23946(m, l0, l1, aa, l3)
	a = m.M
	goto I
J:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dD != 0 {
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if dE != 1 {
		goto i
	}
	if b0&112 != 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if dF != 0 {
		goto bj
	}
	aR = b1
bk:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if dH <= aR {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aR
	b8 = 1024
bm:
	dO = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = b8 | dO
bl:
	goto b
i:
	ac = b0 & -128
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch dJ {
	case 0:
		goto bn
	default:
	case 5, 7:
		goto j
	case 6:
		goto bo
	}
B:
	b7 = ac | 64
bp:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(b7)
	b8 = 2592
	goto bm
bj:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = b1 - dG + 1
	goto bk
j:
	b2 = l0 + 9
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	if 2 <= D {
		goto bq
	}
	b4 = D
	b5 = b2
br:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b4<<2)+uint32(_consts[115]))))
	b6 = 1
	dL = dK - b6
	*(*uint8)(unsafe.Add(a, uint32(b5))) = uint8(dL)
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dM - dN + b6
	b7 = ac
	goto bp
bn:
	if ac&255 != 0 {
		goto j
	}
	goto B
bo:
	if ac&255 != 0 {
		goto B
	}
	goto j
bq:
	b3 = D - 1
	if b3 != 0 {
		goto bs
	}
bt:
	b4 = 1
	b5 = l0 + D + 8
	goto br
bs:
	base.MemoryFill(m, b2, int32(9), b3)
	goto bt
L:
	aZ = n
	goto r
M:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[115]))))
	dU = dS * dT
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(dU)
	aZ = s
	goto r
N:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[117]))))
	aT = dV
	goto O
P:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[117]))))
	t = dW
	goto Q
R:
	if uint32(ad) < uint32(h) {
		aX = aS
		E = b9
		goto p
	}
	ae = ad
bu:
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(ae+t))) = uint8(dX)
	aV = ae - 1
	if uint32(h) <= uint32(aV) {
		ae = aV
		goto bu
	}
	cm = aV
	cn = aS
	goto Y
S:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[117]))))
	cc = dY
	goto T
U:
	aX = 0
	E = b9
	goto p
W:
	d2 = cj + ch
	*(*uint8)(unsafe.Add(a, uint32(ck))) = uint8(d2)
	goto X
}
func Fn24461(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var Z, a7, a8, aa, ab, ac, ad, ae, w, a9, af, ba, b, i, c, ag int32
	var d, ah, bb, bc, ai, aj, x, ak, e, j, al, o, y, am, an, z int32
	var A, ao, ap, aq, B, C, ar, as, p, k, bd, q, D, r, at, au int32
	var E, av, aw, ax, ay, az, aA, aB, F, be, aC, aD, aE, G, aF, aG int32
	var bf, aH, bg, aI, aJ, g, H, aK, f, l, aL, s, I, aM, aN, J int32
	var K, aO, aP, aQ, L, N, aR, aS, t, n, bh, u, O, v, aT, aU int32
	var aV, aW, aX, aY, aZ, P, a0, Q, a1, R, S, a2, T, bi, a3, a4 int32
	var U int32
	var a5, V, h, a6, W, X, Y int64
	_, _ = bd, bh
	Z = base.I32_wrap_i64(l1) & 3
	if 2 <= uint32(Z) {
		goto i
	}
	ad = Z
	h = l1
j:
	ae = 256
	if h&8 != 0 {
		U = ae
		goto c
	}
	if ad != 0 {
		goto k
	}
	w = 1280
l:
	if h&3 != 0 {
		goto m
	}
	X = h
n:
	if X&8 != 0 {
		U = ae
		goto c
	}
	Y = X
	b = w
d:
	i = l0 + 24
	c = base.I32_wrap_i64(int64(uint64(Y) >> 32))
	if l2 == 1 {
		goto o
	}
	if l1&3 != 2 {
		goto p
	}
	aE = base.I32_wrap_i64(int64(uint64(l1) >> 48))
q:
	if c == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = 1
	aJ = bg - aI
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aJ <= H+aI {
		v = H
		goto a
	}
	aK = 4
	f = H
	l = aJ
s:
	aL = 2
	s = base.I32_div_s(f+l, aL)
	I = s << (uint(aL) % 32)
	aM = *(*int32)(unsafe.Add(a, uint32(g+I)))
	if aM&128 == 0 {
		t = s
		n = aM
		goto e
	}
	aN = s + 1
	if aN == l {
		goto f
	}
	J = aN
	K = I + (g + aK)
t:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if aO&128 != 0 {
		goto u
	}
	t = J
	n = aO
e:
	bh = base.B2i32(uint32(c) < uint32(n&-256))
	if uint32(c) < uint32(n&-256) {
		goto v
	}
	u = t
w:
	if uint32(c) < uint32(n&-256) {
		goto x
	}
	O = l
y:
	if u+1 < O {
		f = u
		l = O
		goto s
	}
	v = u
a:
	aT = 83887360
	aU = v + 1
	aV = *(*int32)(unsafe.Add(a, uint32(g+aU<<2)))
	aW = aV & -129
	if uint32(aT) <= uint32(aW) {
		goto z
	}
	aX = aW
A:
	if aV&128 != 0 {
		goto B
	}
	aY = 83887360
C:
	aZ = aU
	P = aY
	a0 = g
	Q = 256
D:
	a1 = b<<16 | aE
	if uint32(P) < uint32(a1) {
		goto E
	}
	a4 = Q
F:
	U = a4 & 65535
c:
	return U
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	a5 = l1
G:
	aa = base.I32_wrap_i64(int64(uint64(a5)>>28)) & 1048575
	if a8 <= aa {
		goto H
	}
	ab = 3
	V = *(*int64)(unsafe.Add(a, uint32(a7+aa<<(uint(ab)%32))))
	ac = base.I32_wrap_i64(V) & ab
	if 1 < uint32(ac) {
		a5 = V
		goto G
	}
	ad = ac
	h = V
	goto j
H:
	Y = 0
	b = 1280
	goto d
k:
	w = base.I32_wrap_i64(int64(uint64(h) >> 48))
	goto l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	a6 = h
I:
	af = base.I32_wrap_i64(int64(uint64(a6)>>28)) & 1048575
	if a9 <= af {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	W = *(*int64)(unsafe.Add(a, uint32(ba+af<<3)))
	if W&3 != 0 {
		a6 = W
		goto I
	}
	X = W
	goto n
J:
	Y = 0
	b = w
	goto d
o:
	ag = 0
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == ag {
		goto K
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ai = 1
	aj = bc - ai
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj <= x+ai {
		r = x
		goto b
	}
	ak = 4
	e = x
	j = aj
L:
	al = 2
	o = base.I32_div_s(e+j, al)
	y = o << (uint(al) % 32)
	am = *(*int32)(unsafe.Add(a, uint32(d+y)))
	if am&128 == 0 {
		p = o
		k = am
		goto g
	}
	an = o + 1
	if an == j {
		goto h
	}
	z = an
	A = y + (d + ak)
M:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	if ao&128 != 0 {
		goto N
	}
	p = z
	k = ao
g:
	bd = base.B2i32(uint32(c) < uint32(k&-256))
	if uint32(c) < uint32(k&-256) {
		goto O
	}
	q = p
P:
	if uint32(c) < uint32(k&-256) {
		goto Q
	}
	D = j
R:
	if q+1 < D {
		e = q
		j = D
		goto L
	}
	r = q
b:
	at = 83887360
	au = r + 1
	E = *(*int32)(unsafe.Add(a, uint32(d+au<<2)))
	if uint32(at) <= uint32(E) {
		goto S
	}
	av = E
T:
	if E&128 != 0 {
		goto U
	}
	aw = 83887360
V:
	ax = au
	ay = 256
	az = aw
W:
	aA = int32(uint32(az) >> 16)
	if uint32(aA) < uint32(b) {
		goto X
	}
	aD = ay
Y:
	return aD
K:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(d+ah<<2)))
	ax = ah
	ay = ag
	az = bb
	goto W
h:
	aq = o - 1
	if aq == e {
		r = e
		goto b
	}
	B = aq
	C = y + (d - ak)
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if ar&128 == 0 {
		p = B
		k = ar
		goto g
	}
	as = B - 1
	if as != e {
		B = as
		C = C - 4
		goto Z
	}
	r = e
	goto b
N:
	ap = z + 1
	if ap != j {
		z = ap
		A = A + 4
		goto M
	}
	goto h
O:
	q = e
	goto P
Q:
	D = p
	goto R
S:
	av = at
	goto T
U:
	aw = av
	goto V
X:
	aB = aA
	F = d + ax<<2
aa:
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	aC = int32(uint32(be) >> 16)
	if uint32(aC) < uint32(b) {
		aB = aC
		F = F + 4
		goto aa
	}
	aD = aB
	goto Y
p:
	aE = 1280
	goto q
r:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if b != 0 {
		goto ab
	}
	aF = 0
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(G+aF)))
	bf = *(*int32)(unsafe.Add(a, uint32(G+aG<<2)))
	if b != 0 {
		goto ad
	}
	aH = 0
ae:
	aZ = aG
	P = bf & -129
	a0 = G
	Q = aH
	goto D
ab:
	aF = 4
	goto ac
ad:
	aH = 256
	goto ae
f:
	aQ = s - 1
	if aQ == f {
		v = f
		goto a
	}
	L = aQ
	N = I + (g - aK)
af:
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if aR&128 == 0 {
		t = L
		n = aR
		goto e
	}
	aS = L - 1
	if aS != f {
		L = aS
		N = N - 4
		goto af
	}
	v = f
	goto a
u:
	aP = J + 1
	if aP != l {
		J = aP
		K = K + 4
		goto t
	}
	goto f
v:
	u = f
	goto w
x:
	O = t
	goto y
z:
	aX = aT
	goto A
B:
	aY = aX
	goto C
E:
	R = a0 + aZ<<2
	S = P
	a2 = Q
ag:
	if int32(uint32(S)>>16) == b {
		goto ah
	}
	T = a2
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	a3 = bi & -129
	if uint32(a3) < uint32(a1) {
		R = R + 4
		S = a3
		a2 = T
		goto ag
	}
	a4 = T
	goto F
ah:
	T = S
	goto ai
}
func Fn24551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, bg, b, bh, ac, bi, bj, bk, ad, bl, bm, bn, F, e, bo, bp int32
	var bq, h, ae, br, af, t, i, ag, bs, G, u, ah, ai, H, aj, ak int32
	var al, g, bt, am, an, bu, j, bv, I, J, ao, ap, K, aq, L, ar int32
	var as, at, au, av, k, aw, bw, ax, l, bx, v, by, ay, az, bz, bA int32
	var N, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, aA, bL, aB, bM, bN int32
	var bO, aC, bP, bQ, bR, d, bS, w, aD, n, aE, aF, bT, aG, x, O int32
	var aH, P, bU, aI, Q, aJ, aK, o, aL, R, y, z, aM, bV, bW, S int32
	var bX, A, aN, aO, T, aP, aQ, aR, aS, aT, aU, f, bY, U, aV, V int32
	var bZ, b0, b1, c, b2, b3, aW, p, b4, B, b5, aX, aY, b6, b7, W int32
	var b8, b9, ca, cb, cc, cd, ce, cf, aZ, cg, ch, ci, a0, cj, ck, cl int32
	var cm, cn, a1, a2, co, a3, X, cp, cq, cr, cs, ct, cu, cv, q, C int32
	var Y, cw, cx, cy, a4, cz, cA, cB, a5, cC, cD, cE, a6, a7, a8, cF int32
	var r, a9, Z, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, ba, cT, cU, cV, bb, cW int64
	var D, bc, bd, aa, E, be, bf, ab float64
	_, _, _, _, _, _, _, _, _ = bx, b4, cl, cp, cu, cG, cI, cN, cP
	s = 0
	bg = m.G0
	b = bg - 160
	m.G0 = b
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+100)))
	if uint32(bh) <= 31 {
		goto k
	}
	F = l0 + 96
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+164)))
	if 32 <= uint32(bo) {
		goto l
	}
m:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if 0 < bq {
		goto n
	}
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	m.T0[bN].(func(*base.Module, int32, int32))(m, aB, F)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	m.T0[bQ].(func(*base.Module, int32, int32, int32, int32))(m, aC, l1, l2, l3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	m.T0[bj].(func(*base.Module, int32, int32))(m, ac, l0+160)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	bl = *(*int32)(unsafe.Add(a, uint32(ad)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	m.T0[bm].(func(*base.Module, int32, int32, int32, int32))(m, ad, l1, l2, l3)
	a = m.M
	bn = m.ExcPending
	if bn == 0 {
		goto b
	}
a:
	return
p:
	d = Fn26707(m, b+96, l1)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23897620
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aD <= w {
		q = w
		C = s
		Y = s
		goto g
	}
	n = 4
	aE = aD
	aF = s
q:
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	aG = bT + n
	x = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if x != 0 {
		goto r
	}
	U = aE
s:
	aV = aF + 1
	if aV < U {
		n = n + 12
		aE = U
		aF = aV
		goto q
	}
	V = 0
	q = V
	C = V
	Y = V
g:
	cw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(cw)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	Fn26024(m, cx, l0+160, F, b+12, b+76)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+128))
	m.T0[cA].(func(*base.Module, int32, int32))(m, a4, b+12)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cC = *(*int32)(unsafe.Add(a, uint32(a5)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	m.T0[cD].(func(*base.Module, int32, int32, int32, int32))(m, a5, d, l2, l3)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a7 = 0
	a8 = base.B2i32(a7 <= a6)
	if a8 == a7 {
		goto t
	}
	r = a6
u:
	if r < q {
		goto v
	}
	a9 = q
w:
	if r < q+C {
		goto x
	}
	Z = Y - C + r
y:
	if a8 == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = Z
A:
	cG = Fn26714(m, b+12)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	cI = Fn26714(m, d)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto b
l:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if bp != 0 {
		goto p
	}
	goto m
n:
	h = 4
	ae = s
B:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	af = br + h
	t = *(*int32)(unsafe.Add(a, uint32(af+4)))
	if t == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ag&1 != 0 {
		k = 255
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = base.I32_extend16_s(ag)
	if G < 0 {
		goto C
	}
	u = G >> 5
D:
	if e < u {
		goto E
	}
	ah = u
F:
	ai = 0
	if ai <= e {
		goto G
	}
	H = ai
H:
	aj = u - H
	if i < aj {
		goto I
	}
	ak = aj
J:
	al = 0
	if al <= i {
		goto K
	}
	g = al
L:
	if t == 0 {
		goto M
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = 0
	an = t + am
	if i < am {
		goto N
	}
	j = i
O:
	bv = base.B2i32(g < j)
	I = base.B2i32(j < g) - bv
	if g < j {
		goto P
	}
	J = j
Q:
	if J <= 0 {
		k = I
		goto c
	}
	if G&2 != 0 {
		goto R
	}
	ao = bt
S:
	ap = H<<1 + ao
	if ap == an {
		k = I
		goto c
	}
	K = ap
	aq = J + 1
	L = an
T:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if ar == as {
		goto U
	}
	k = int32(uint32(ar-as)>>15) | 1
c:
	aw = base.I32_extend8_s(k)
V:
	if aw != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	bw = m.G0
	ax = 16
	l = bw - ax
	m.G0 = l
	bx = Fn27771(m, l)
	a = m.M
	cR = *(*int64)(unsafe.Add(a, uint32(l)))
	cS = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + ax
	ba = 1000
	cT = base.I64_div_s(cS, ba)
	D = base.F64_convert_i64_s(cR*ba + cT)
	v = b + 96
	by = *(*int32)(unsafe.Add(a, uint32(v)))
	if by <= 0 {
		goto W
	}
d:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+h-4)))
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+28))
	m.T0[bG].(func(*base.Module, int32, int32, int32, int32))(m, l2, 5, bE, b+96)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if 0 < bI {
		goto X
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+h)))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = bK + e
	goto b
h:
	aA = ae + 1
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if aA < bL {
		h = h + 12
		ae = aA
		goto B
	}
	goto o
C:
	u = bs
	goto D
E:
	ah = e
	goto F
G:
	H = ah
	goto H
I:
	ak = i
	goto J
K:
	g = ak
	goto L
M:
	aw = base.I32_extend8_s(base.B2i32(g != 0))
	goto V
N:
	bu = Fn26959(m, t+0)
	a = m.M
	j = bu
	goto O
P:
	J = g
	goto Q
R:
	ao = l1 + 6
	goto S
U:
	at = 2
	au = 1
	av = aq - au
	if au < av {
		K = K + at
		aq = av
		L = L + at
		goto T
	}
	k = I
	goto c
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto d
W:
	bc = float64(1.838821689216e+17)
	if base.F64_gt(D, bc) != 0 {
		goto Z
	}
	bd = float64(-1.84303902528e+17)
	if base.F64_lt(D, bd) != 0 {
		goto aa
	}
	bz = Fn25785(m, D)
	a = m.M
	if bz != 0 {
		goto Y
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	aa = D
	N = bA
i:
	*(*float64)(unsafe.Add(a, uint32(l2)+128)) = aa
	bB = N&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l2)+140)) = uint8(bB)
	base.MemoryFill(m, l2+4, int32(0), int32(120))
	bC = 2
	*(*uint8)(unsafe.Add(a, uint32(l2)+124)) = uint8(bC)
	goto d
Z:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if ay&16 != 0 {
		aa = bc
		N = ay
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto d
aa:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if az&16 != 0 {
		aa = bd
		N = az
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	m.T0[cL].(func(*base.Module, int32))(m, c)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn26714(m, b+12)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	cP = Fn26714(m, d)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto b
ac:
	bZ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	c = m.T0[b1].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = m.G0
	aW = 16
	p = b3 - aW
	m.G0 = p
	b4 = Fn27771(m, p)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(p)))
	cV = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + aW
	bb = 1000
	cW = base.I64_div_s(cV, bb)
	E = base.F64_convert_i64_s(cU*bb + cW)
	B = b + 76
	b5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if b5 <= 0 {
		goto ad
	}
e:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+n-4)))
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+28))
	m.T0[cd].(func(*base.Module, int32, int32, int32, int32))(m, c, 5, cb, b+76)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < cf {
		goto ab
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+128))
	m.T0[ch].(func(*base.Module, int32, int32))(m, aZ, F)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(a0)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	cl = m.T0[ck].(func(*base.Module, int32, int32, int32, int32) int32)(m, a0, c, b+12, b+80)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	a1 = *(*int32)(unsafe.Add(a, uint32(cn+n)))
	a2 = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if a3 < a2 {
		goto ae
	}
	X = a3 >> 5
af:
	cp = Fn26751(m, d, f, a1, b+12, a2, X)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	m.T0[cs].(func(*base.Module, int32))(m, c)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = Fn26714(m, b+12)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	q = f
	C = X
	Y = a1
	goto g
r:
	O = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	aH = O >> 5
	P = *(*int32)(unsafe.Add(a, uint32(aG)))
	if base.B2i32(0 <= e) == 0 {
		goto ag
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O < 0 {
		goto ah
	}
	Q = aH
ai:
	if e < Q {
		goto aj
	}
	aJ = Q
ak:
	aK = aI
	o = aJ
al:
	if O < 0 {
		goto am
	}
	aL = aH
an:
	R = aL - o
	y = -1
	if P == 0 {
		f = y
		goto f
	}
	if x == 0 {
		f = y
		goto f
	}
	z = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if z&1 != 0 {
		f = y
		goto f
	}
	if P < 0 {
		goto ao
	}
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z&2 != 0 {
		goto aq
	}
	S = bW
ar:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z < 0 {
		goto as
	}
	A = z >> 5
at:
	if o < A {
		goto au
	}
	aN = A
av:
	aO = 0
	if aO <= o {
		goto aw
	}
	T = aO
ax:
	aP = A - T
	if R < aP {
		goto ay
	}
	aQ = aP
az:
	aR = 0
	if aR <= R {
		goto aA
	}
	aS = aR
aB:
	aT = Fn26957(m, S+T<<1, aS, x+0, P)
	a = m.M
	if aT != 0 {
		goto aC
	}
	aU = -1
aD:
	f = aU
f:
	if e <= f {
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	U = bY
	goto s
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = bU
	o = 0
	goto al
ah:
	Q = aI
	goto ai
aj:
	aJ = e
	goto ak
am:
	aL = aK
	goto an
ao:
	aM = 0
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(x+aM))))
	if bV == aM {
		f = y
		goto f
	}
	goto ap
aq:
	S = d + 6
	goto ar
as:
	A = bX
	goto at
au:
	aN = o
	goto av
aw:
	T = aN
	goto ax
ay:
	aQ = R
	goto az
aA:
	aS = aQ
	goto aB
aC:
	aU = (aT - S) >> 1
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto e
ad:
	be = float64(1.838821689216e+17)
	if base.F64_gt(E, be) != 0 {
		goto aF
	}
	bf = float64(-1.84303902528e+17)
	if base.F64_lt(E, bf) != 0 {
		goto aG
	}
	b6 = Fn25785(m, E)
	a = m.M
	if b6 != 0 {
		goto aE
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	ab = E
	W = b7
j:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = ab
	b8 = W&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(b8)
	base.MemoryFill(m, c+4, int32(0), int32(120))
	b9 = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(b9)
	goto e
aF:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if aX&16 != 0 {
		ab = be
		W = aX
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto e
aG:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if aY&16 != 0 {
		ab = bf
		W = aY
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	goto e
ae:
	X = co
	goto af
t:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = cF
	goto u
v:
	a9 = r
	goto w
x:
	Z = a9
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Z
	goto A
}
func Fn24775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, ag, b, ah, C, D, ai, aj, ak, al, am, an, ao, E, ap, aq int32
	var ar, as, at, au, av, aw, F, ax, ay, az, aA, aB, aC, aD, aE, G int32
	var aF, aG, l, n, u, aH, v, aI, H, aJ, I, aK, aL, w, h, f int32
	var i, J, K, aM, L, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, N int32
	var O, P, Q, x, y, k, o, R, S, T, U, V, W, X, Y, Z int32
	var aa, p, q, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ab, ac, a7 int32
	var a8, a9, z, ad, r, s, A, ba, bb, ae, bc, t, B, bd, be, j int32
	var bf, bg, c, bh, bi, bj, af, d, bk, bl, bm, g int32
	_, _, _ = aU, a8, ba
	e = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < ah {
		g = e
		goto b
	}
	C = b + 84
	D = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	ai = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ai <= D {
		goto q
	}
	u = e
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aH {
		g = e
		goto b
	}
	if l1|l2 != 0 {
		goto s
	}
t:
	c = Fn25472(m, 124)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330032
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = 23940608
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = u
	g = c
b:
	m.G0 = b + 96
	return g
q:
	switch l0 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	l = e
	n = 0
c:
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	u = l
	goto r
w:
	az = *(*int32)(unsafe.Add(a, _consts[118]))
	if az == 2 {
		goto h
	}
	aA = Fn26563(m, 25707292)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto h
	}
	Fn24778(m, 2, l3)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[119])) = aD
	Fn26564(m, 25707292)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, _consts[120]))
	aG = *(*int32)(unsafe.Add(a, _consts[121]))
	l = aF
	n = aG
	goto c
v:
	ar = *(*int32)(unsafe.Add(a, _consts[122]))
	if ar == 2 {
		goto j
	}
	as = Fn26563(m, 25707284)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto j
	}
	Fn24778(m, 1, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[123])) = av
	Fn26564(m, 25707284)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
k:
	ax = *(*int32)(unsafe.Add(a, _consts[124]))
	ay = *(*int32)(unsafe.Add(a, _consts[125]))
	l = ax
	n = ay
	goto c
u:
	aj = *(*int32)(unsafe.Add(a, _consts[126]))
	if aj == 2 {
		goto l
	}
	ak = Fn26563(m, 25707276)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto l
	}
	Fn24778(m, 0, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, _consts[127])) = an
	Fn26564(m, 25707276)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
m:
	ap = *(*int32)(unsafe.Add(a, _consts[128]))
	aq = *(*int32)(unsafe.Add(a, _consts[129]))
	l = ap
	n = aq
	goto c
l:
	E = *(*int32)(unsafe.Add(a, _consts[127]))
	if E <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	goto m
a:
	return 0
j:
	F = *(*int32)(unsafe.Add(a, _consts[123]))
	if F <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = F
	goto k
h:
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if G <= 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	goto i
x:
	if j != 0 {
		goto y
	}
n:
	g = e
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = e
	goto b
z:
	d = Fn25472(m, 124)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 32
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(d))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 23940608
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = j
	g = d
	goto b
s:
	v = Fn25472(m, 32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if v == 0 {
		goto A
	}
	H = Fn26872(m, 0, 9182195, l3)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	I = Fn26859(m, H, 8547178, H, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aL <= 0 {
		t = v
		B = e
		goto o
	}
	w = u
	h = v
	f = e
	i = 8
	J = e
B:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	L = Fn26849(m, I, K, b+92, l3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aO <= 0 {
		goto C
	}
	Fn26696(m, b+20)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
D:
	aT = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aT {
		goto d
	}
	if l1 != 0 {
		goto E
	}
F:
	if l2 != 0 {
		goto G
	}
H:
	if f < i {
		goto I
	}
	ab = i + 8
	ac = Fn25473(m, h, ab<<2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if ac != 0 {
		z = ac
		ad = ab
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
d:
	a8 = Fn26714(m, b+20)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	t = h
	B = f
o:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bd {
		goto J
	}
	j = t
K:
	Fn26834(m, I)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < bg {
		goto x
	}
	if j != 0 {
		goto z
	}
	goto t
A:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = e
	goto b
L:
	t = r
	B = s
	goto o
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	aP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn26706(m, b+20, 1, b+88, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto D
e:
	ba = Fn26714(m, b+20)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ae = J + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ae < bc {
		w = w + 4
		h = r
		f = s
		i = A
		J = ae
		goto B
	}
	goto L
p:
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = K
	r = z
	s = f + 1
	A = ad
	goto e
E:
	aU = Fn24776(m, b+20, b+92, 4, l3)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aW {
		goto d
	}
	N = b + 92
	if N == 0 {
		goto M
	}
	if l1 == 0 {
		goto N
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if Q != 0 {
		goto O
	}
	Y = P
P:
	if Y&255 != 0 {
		goto Q
	}
	Z = 0
R:
	aa = Z
S:
	p = aa
f:
	if p != 0 {
		r = h
		s = f
		A = i
		goto e
	}
	goto F
M:
	if l1 != 0 {
		goto T
	}
	O = 0
U:
	p = O
	goto f
T:
	O = -1
	goto U
N:
	p = 1
	goto f
O:
	x = b + 93
	y = l1 + 1
	k = P
	o = Q
V:
	if k&255 == 0 {
		goto W
	}
	if uint32((o-65)&255) < 26 {
		goto X
	}
	R = o
Y:
	S = 255
	if uint32((k-65)&S) < 26 {
		goto Z
	}
	T = k
aa:
	U = R&S - T&255
	if U != 0 {
		aa = U
		goto S
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = 1
	if W != 0 {
		x = x + X
		y = y + X
		k = V
		o = W
		goto V
	}
	Y = V
	goto P
W:
	p = 1
	goto f
X:
	R = o | 32
	goto Y
Z:
	T = k | 32
	goto aa
Q:
	Z = -1
	goto R
G:
	q = Fn24765(m, b+20, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aY {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	m.T0[a4].(func(*base.Module, int32))(m, q)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a1 != a6 {
		r = h
		s = f
		A = i
		goto e
	}
	goto H
I:
	z = h
	ad = i
	goto p
J:
	Fn25474(m, t)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	j = 0
	goto K
y:
	Fn25474(m, j)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn25273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aa, ab, ac, ad, ae, af, ag, B, ah, ai, aj, ak, al, am, C, g int32
	var an, D, ao, ap, aq, ar, as, h, i, at, j, E, au, c, k, av int32
	var b, aw, ax, l, F, ay, az, G, aA, n, H, aB, aC, aD, aE, I int32
	var o, p, J, aF, aG, aH, aI, K, q, r, L, aJ, aK, aL, aM, aN int32
	var e, N, O, aO, aP, aQ, aR, aS, aT, aU, aV, P, s, aW, aX, Q int32
	var t, aY, aZ, a0, R, a1, a2, f, u, a3, a4, a5, a6, S, a7, a8 int32
	var a9, ba, T, bb, bc, U, bd, be, bf, bg, bh, bi, bj, v, bk, w int32
	var bl, bm, x, V, y, W, z, X, d, Y, bn, bo, bp, bq, br, bs int32
	var Z, bt, A, bu, bv, bw, bx, by, bz int32
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn26561(m, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[130]))
	ag = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn27846(m, ag)
	a = m.M
	B = base.B2i32(l1 == af)
	if B == 0 {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if ak == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if am <= al {
		goto c
	}
	C = ad - ac
	g = 1
l:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	D = an + 4
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l1, ao)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	h = D + ar&255<<2
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i < at {
		goto m
	}
n:
	bo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+40))
	br = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, l1, bo)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if uint32(br) < 65536 {
		goto o
	}
	Z = 2
p:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = Z + bt
	A = 1
d:
	if A == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if bv <= bu {
		goto c
	}
	if base.B2i32(uint32(C<<4) < uint32(g))&base.B2i32(uint32(C) < 268435456) == 0 {
		g = g + 1
		goto l
	}
c:
	if B == 0 {
		goto q
	}
e:
	bz = m.G0
	m.G0 = bz + 32
	return
i:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	Fn26561(m, 25707868)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn26561(m, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = l1
	aj = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn27846(m, aj)
	a = m.M
	goto k
r:
	A = 0
	goto d
s:
	A = 1
	goto d
m:
	j = i << 2
	E = i
t:
	au = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c = *(*int32)(unsafe.Add(a, uint32(au+j)))
	k = 0
	av = m.G0
	b = av - 16
	m.G0 = b
	aw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aw == k {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if ax <= 0 {
		goto f
	}
	l = k
	F = k
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+84))
	az = *(*int32)(unsafe.Add(a, uint32(ay+l)))
	*(*int64)(unsafe.Add(a, uint32(az)+84)) = -1
	G = F + 1
	aA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if G < aA {
		l = l + 4
		F = G
		goto u
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = n - 1
	if 0 < n {
		goto v
	}
	o = H
w:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = p - 1
	if 0 < p {
		goto x
	}
	q = J
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r != 0 {
		goto z
	}
	e = q
A:
	N = 0
	O = 1
	if e < N {
		s = O
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	aQ = m.T0[aP].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ <= e {
		s = O
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+40))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, l1, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if uint32(aU) < 65536 {
		goto B
	}
	P = 2
C:
	s = P
g:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if aW&1 != 0 {
		goto D
	}
E:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto F
	}
	f = Q
G:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != 0 {
		goto H
	}
I:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if a8&2 == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if a9 != ba {
		d = 0
		goto b
	}
	if l3 == 0 {
		goto h
	}
	d = 1
b:
	m.G0 = b + 16
	switch d - 1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
	Y = E + 1
	bn = *(*int32)(unsafe.Add(a, uint32(h+12)+4))
	if Y < bn {
		j = j + 4
		E = Y
		goto t
	}
	goto n
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+40))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l1, H)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if uint32(aD) < 65536 {
		goto J
	}
	I = -2
K:
	o = I + n
	goto w
J:
	I = -1
	goto K
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+40))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l1, J)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if uint32(aH) < 65536 {
		goto L
	}
	K = -2
M:
	q = K + p
	goto y
L:
	K = -1
	goto M
z:
	L = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	aL = m.T0[aK].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, l1, b+12, o, L)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 2 {
		d = L
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = aN
	goto A
B:
	P = 1
	goto C
D:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX != o {
		d = N
		goto b
	}
	goto E
F:
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+28))
	R = m.T0[a0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, t, l1, b+12, aY, l3)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if R != 2 {
		d = R
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = a2
	goto G
H:
	if l3 == 0 {
		goto N
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if f == a3 {
		d = 1
		goto b
	}
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	S = m.T0[a6].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, l1, b+12, a4, l3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if S != 2 {
		d = S
		goto b
	}
	goto I
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(T)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	U = m.T0[bc].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(U)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, U, l1, be, f, b+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = bh + (bj - f)
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	w = v + bk
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = w
	bl = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = bl + v
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = v + bm
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	V = e + s
	if x < w {
		goto O
	}
	y = w
P:
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y < W {
		goto Q
	}
	z = W
R:
	if z < V {
		goto S
	}
	X = z
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = X
	d = 2
	goto b
O:
	y = x
	goto P
Q:
	z = y
	goto R
S:
	X = V
	goto T
o:
	Z = 1
	goto p
q:
	Fn26561(m, 0)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[130])) = 0
	bx = *(*int32)(unsafe.Add(a, _consts[131]))
	Fn27846(m, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, _consts[132]))
	Fn27846(m, by)
	a = m.M
	goto e
	goto e
}
func Fn26577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ba, b, f, bb, s, bc, bd, be, ab, j, t, g, ac, k, bf int32
	var l, h, u, v, w, x, bg, bh, ad, n, d, ae, af, ag, ah, ai int32
	var y, aj, z, ak, A, al, am, an, ao, ap, i, e, bi, aq, bj, bk int32
	var bl, ar, as, B, at, C, au, D, E, bm, bn, av, aw, ax, ay, bo int32
	var az, bp, F, aA, aB, G, aC, H, bq, aD, br, aE, aF, aG, aH, aI int32
	var bs, aJ, I, J, K, aK, aL, aM, L, N, aN, aO, O, aP, aQ, aR int32
	var P, Q, aS, aT, R, S, aU, aV, T, aW, aX, aY, o, p, U, aZ int32
	var V, W, a0, a1, X, Y, a2, a3, Z, a4, a5, a6, q, r, a7, bt int32
	var bu, a8, a9, c int32
	aa = 0
	ba = m.G0
	b = ba - 288
	m.G0 = b
	f = 1
	if l4&-3 != 0 {
		c = f
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch bb {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = f
	}
a:
	m.G0 = b + 288
	return c
g:
	n = l0 + 12
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	ae = 1
	af = n + d<<(uint(ae)%32)
	ag = af + ae
	ah = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ai == ah {
		goto h
	}
	y = ag
	aj = ai
	z = b + 80
	ak = aa
i:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aj)
	A = 1
	al = y + A
	am = ak + A
	an = z + A
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ao != 0 {
		y = al
		aj = ao
		z = an
		ak = am
		goto i
	}
	ap = al
	i = an
	e = am
j:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = 65535
	bj = Fn26572(m, n, d, ap, l1-bi, b - -64, b+32, b, i, (200-e)&aq)
	a = m.M
	bk = Fn2866(m, l3, l1, l4, b+80, (bj+e)&aq)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	if bk == 0 {
		c = ah
		goto a
	}
	ar = 1
	as = l1 + ar
	if l2 <= as {
		c = ar
		goto a
	}
	B = 1
	at = d - B
	C = at & 65535
	au = C << (uint(B) % 32)
	D = b - -64 + au
	E = as
k:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(n+au))))
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	av = bn + 1
	if uint32(bm) <= uint32(av&65535) {
		goto l
	}
	aE = av
	aF = C
	aG = D
m:
	*(*uint16)(unsafe.Add(a, uint32(aG))) = uint16(aE)
	aH = b + aF<<2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	bs = Fn28022(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH))) = bs + aI + 1
	aJ = 0
	switch d {
	case 0:
		q = i
		r = e
		goto c
	case 1:
		aZ = aJ
		V = i
		W = e
		goto n
	default:
	}
	I = aJ
	J = i
	K = e
o:
	aK = b + I<<2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if aM != 0 {
		goto p
	}
	P = J
	Q = K
q:
	aS = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if aT != 0 {
		goto r
	}
	o = P
	p = Q
s:
	U = I + 2
	if U != d&254 {
		I = U
		J = o
		K = p
		goto o
	}
	if d&B == 0 {
		q = o
		r = p
		goto c
	}
	aZ = U
	V = o
	W = p
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+aZ<<2)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if a1 == 0 {
		q = V
		r = W
		goto c
	}
	X = a0 + 1
	Y = V
	a2 = W
	a3 = a1
t:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(a3)
	Z = 1
	a4 = a2 + Z
	a5 = Y + Z
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a6 != 0 {
		X = X + Z
		Y = a5
		a2 = a4
		a3 = a6
		goto t
	}
	q = a5
	r = a4
c:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(a7)
	bt = Fn2866(m, l3, E, l4, b+80, r&65535)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	if bt == 0 {
		c = a7
		goto a
	}
	a8 = 1
	a9 = E + a8
	if a9 < l2 {
		E = a9
		goto k
	}
	c = a8
	goto a
f:
	s = Fn26569(m, l0, l1, l4, b+80, 200)
	a = m.M
	if s == 0 {
		c = f
		goto a
	}
	bc = Fn2866(m, l3, l1, l4, b+80, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	if bc == 0 {
		goto u
	}
	be = Fn28022(m, b+80)
	a = m.M
	ab = l1 + 1
	if l2 <= ab {
		c = f
		goto a
	}
	j = be + b + 79
	t = ab
v:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((g-48)&255) < 9 {
		goto w
	}
	if uint32((g-65)&255) < 5 {
		u = g
		v = j
		goto d
	}
	ac = g
	k = j
x:
	switch ac&255 - 57 {
	case 0:
		goto y
	default:
	case 13:
		goto z
	}
A:
	l = k - 1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((h-48)&255) < 9 {
		u = h
		v = l
		goto d
	}
	if 5 <= uint32((h-65)&255) {
		ac = h
		k = l
		goto x
	}
	u = h
	v = l
d:
	w = v
	x = u + 1
e:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	bg = Fn2866(m, l3, t, l4, b+80, s)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	if bg != 0 {
		goto B
	}
	c = 0
	goto a
b:
	return 0
u:
	c = 0
	goto a
w:
	w = j
	x = g + 1
	goto e
y:
	w = k
	x = 65
	goto e
z:
	bf = 48
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(bf)
	goto A
B:
	ad = t + 1
	if l2 <= ad {
		c = f
		goto a
	}
	t = ad
	goto v
h:
	ap = ag
	i = b + 80
	e = aa
	goto j
l:
	aw = C
	ax = D
	ay = at
C:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(bo)
	az = aw << 2
	bp = *(*int32)(unsafe.Add(a, uint32(b+32+az)))
	*(*int32)(unsafe.Add(a, uint32(b+az))) = bp
	F = 1
	aA = ay - F
	aB = 65535
	G = aA & aB
	aC = G << (uint(F) % 32)
	H = aC + (b - -64)
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	aD = bq + F
	br = int32(*(*uint16)(unsafe.Add(a, uint32(aC+n))))
	if uint32(br) <= uint32(aD&aB) {
		aw = G
		ax = H
		ay = aA
		goto C
	}
	aE = aD
	aF = G
	aG = H
	goto m
p:
	L = aL + 1
	N = J
	aN = K
	aO = aM
D:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aO)
	O = 1
	aP = aN + O
	aQ = N + O
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aR != 0 {
		L = L + O
		N = aQ
		aN = aP
		aO = aR
		goto D
	}
	P = aQ
	Q = aP
	goto q
r:
	R = aS + 1
	S = P
	aU = Q
	aV = aT
E:
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aV)
	T = 1
	aW = aU + T
	aX = S + T
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aY != 0 {
		R = R + T
		S = aX
		aU = aW
		aV = aY
		goto E
	}
	o = aX
	p = aW
	goto s
}
func Fn26601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	var c, d, e int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 4294967321
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309088
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309032
	d = Fn26602(m, l0, l1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, d, X, Y, Z, aa, q, ab, r, ac, ad, ae, af, ag, s, t int32
	var ah, ai, aj, c, ak, e, al, am, an, u, i, v, w, x, j, ao int32
	var y, z, A, g, ap, B, aq, C, k, ar, as, at, au, av, D, l int32
	var aw, ax, E, F, ay, az, aA, n, aB, aC, aD, b, aE, G, H, f int32
	var I, aF, aG, J, aH, K, L, aI, aJ, aK, aL, N, O, P, Q, h int32
	var R, o, aM, p, S, T, aN, U, aO, V, aP, aQ, aR, aS int32
	var aT int64
	W = m.G0
	d = W - 16
	m.G0 = d
	if l0 == l1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if X|Y != 0 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if Z&1 != 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = Fn26598(m, l0, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = s << 2
	if t != 0 {
		goto k
	}
l:
	if l2 != 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if aj == 0 {
		goto d
	}
	c = Fn25472(m, 856)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = 24308980
	*(*int32)(unsafe.Add(a, uint32(c)+852)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+848)) = al
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+260)))
	*(*uint8)(unsafe.Add(a, uint32(c)+260)) = uint8(an)
	u = 4
	i = 256
	base.MemoryCopy(m, c+u, e+u, i)
	v = 264
	base.MemoryCopy(m, c+v, e+v, i)
	w = 520
	base.MemoryCopy(m, c+w, e+w, i)
	x = 776
	base.MemoryCopy(m, c+x, e+x, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ao == 0 {
		goto e
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if z == y {
		goto n
	}
	E = j
	F = z
o:
	Fn27069(m, F, E, d+12)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if az <= 0 {
		goto c
	}
p:
	Fn26605(m, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return l0
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q != 0 {
		goto q
	}
r:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto s
	}
t:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ad)
	goto b
q:
	Fn25474(m, q)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
		goto r
	}
a:
	return 0
s:
	Fn27068(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto t
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, ah, ai, t)
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	Fn26605(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	Fn26605(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
c:
	if l2 != 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aD == 0 {
		goto f
	}
	b = Fn25472(m, 320)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if b == 0 {
		goto u
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	H = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	I = f + H
	aF = Fn26601(m, b+H, I)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(aH)
	K = *(*int32)(unsafe.Add(a, uint32(f)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = K
	aT = *(*int64)(unsafe.Add(a, uint32(f)+180))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = aT
	L = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if I != L {
		goto v
	}
	N = aF
	O = G
	P = K
w:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = N
	Q = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = Q<<3 + P
	if h <= 128 {
		goto x
	}
	o = Fn25472(m, h)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	if o != 0 {
		p = o
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
f:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if U != 0 {
		goto y
	}
z:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if V == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn26606(m, l0, V, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if aB == 0 {
		goto c
	}
	Fn27068(m, n)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
n:
	A = 0
	g = d + 12
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if A < ap {
		l = A
		goto i
	}
	B = Fn25472(m, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if B == 0 {
		goto A
	}
	C = 1
	k = Fn27064(m, B, 15819, 15836, C, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if as <= 0 {
		l = C
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	m.T0[au].(func(*base.Module, int32))(m, k)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
B:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D
	l = D
i:
	if l == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	E = ax
	F = aw
	goto o
A:
	*(*int32)(unsafe.Add(a, uint32(g))) = 7
	goto B
v:
	aI = Fn26611(m, L)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	N = aI
	O = aL
	P = aK
	goto w
g:
	S = Q << 2
	T = p + S
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S + T
	if h == 0 {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+164))
	base.MemoryCopy(m, p, aN, h)
	goto h
x:
	R = b + 192
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = R
	p = R
	goto g
y:
	Fn25474(m, U)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto z
}
func Fn26611(m *base.Module, l0 int32) int32 {
	var a, b, c, d int32
	_ = c
	a = Fn25472(m, 152)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	c = Fn26601(m, a, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, o, w, J, d, x, p, K, L, N, O, P, y, au, av, aw int32
	var Q, R, S, z, T, A, U, ax, l, j, g, V, W, X, B, Y int32
	var Z, C, aa, ab, ac, ad, k, ae, q, ay, af, az, D, ag, n, e int32
	var r, ah, aA, ai, aj, f, ak, al, am, h, E, F, an, s, ao, aB int32
	var ap, t, aC, aD, aE, aF, G, aq, ar, as, c, H, I, aG, u, aH int32
	var aI, at, v, aJ, aK, aL, b int32
	if l2 == 0 {
		goto r
	}
	if l3 < -1 {
		goto s
	}
	if l0 == 0 {
		goto a
	}
	if l1 < -1 {
		goto a
	}
	if l1&l3 < 0 {
		goto t
	}
	if l3 < 0 {
		goto u
	}
	l = l3
v:
	if l == 0 {
		goto w
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if l != 1 {
		goto h
	}
	if j&63488 == 55296 {
		goto h
	}
	if l1 < 0 {
		goto x
	}
	if l1 == 0 {
		goto a
	}
	r = l0
	ah = l1 << 1
y:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if j&65535 == aA {
		goto z
	}
	ai = 2
	aj = ah - ai
	if aj != 0 {
		r = r + ai
		ah = aj
		goto y
	}
a:
	b = 0
b:
	return b
r:
	return l0
s:
	return l0
t:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if i == 0 {
		goto A
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
	if i&63488 == 55296 {
		goto i
	}
	if w&65535 != 0 {
		goto i
	}
	if o&65535 != i {
		goto B
	}
	return l0
A:
	return l0
B:
	R = l0
	S = o
C:
	if S&65535 == 0 {
		goto a
	}
	z = R + 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if T != i {
		R = z
		S = T
		goto C
	}
	b = z
	goto b
i:
	if o&65535 == 0 {
		goto a
	}
	J = o
	d = l0
D:
	x = d + 2
	if J&65535 != i {
		goto e
	}
	if w&65535 != 0 {
		goto E
	}
	y = x
F:
	if l0 == d {
		goto j
	}
	if i&64512 != 56320 {
		goto j
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(d-2))))
	if au&64512 == 55296 {
		goto e
	}
j:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(y-2))))
	if av&64512 != 55296 {
		b = d
		goto b
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aw&64512 != 56320 {
		b = d
		goto b
	}
e:
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if Q != 0 {
		J = Q
		d = x
		goto D
	}
	goto a
E:
	p = 2
	K = w
G:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+p))))
	if L == 0 {
		goto a
	}
	if L != K&65535 {
		goto e
	}
	N = 2
	O = p + N
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2+p+N))))
	if P != 0 {
		p = O
		K = P
		goto G
	}
	y = O + d
	goto F
u:
	A = 0
H:
	U = A + 2
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l2+A))))
	if ax != 0 {
		A = U
		goto H
	}
	l = (U - 2) >> 1
	goto v
w:
	return l0
h:
	f = l << 1
	if l1 < 0 {
		goto I
	}
	if l1 < l {
		goto a
	}
	ar = l1 << 1
	if ar == f-2 {
		goto a
	}
	as = l0 + ar
	c = l0
	H = l0 + f
J:
	I = c + 2
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aG != j&65535 {
		goto f
	}
	if f != 2 {
		goto K
	}
	v = I
L:
	if l0 == c {
		goto k
	}
	if j&64512 != 56320 {
		goto k
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c-2))))
	if aJ&64512 == 55296 {
		goto f
	}
k:
	if v == as {
		b = c
		goto b
	}
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if aK&-1024 != 55296 {
		b = c
		goto b
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if aL&64512 != 56320 {
		b = c
		goto b
	}
f:
	if I != as-f+2 {
		c = I
		H = H + 2
		goto J
	}
	goto a
x:
	g = j & 65535
	if g&63488 != 55296 {
		goto M
	}
	if l0 == 0 {
		goto N
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if Z == 0 {
		goto O
	}
	C = l0 + 2
	if g == Z {
		goto P
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if ab != 0 {
		ac = ab
		goto l
	}
	e = 0
c:
	return e
d:
	e = n
	goto c
M:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if V == g {
		n = l0
		goto d
	}
	W = l0
	X = V
Q:
	if X == 0 {
		goto R
	}
	B = W + 2
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if Y != g {
		W = B
		X = Y
		goto Q
	}
	n = B
	goto d
R:
	e = 0
	goto c
N:
	e = 0
	goto c
O:
	e = 0
	goto c
l:
	ad = g & 56320
	k = l0
	ae = ac
	q = C
S:
	if g != ae {
		goto m
	}
	if base.B2i32(ad == 55296) == 0 {
		goto T
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	if af&64512 == 56320 {
		D = af
		goto n
	}
	n = k + 2
	goto d
P:
	if g&56320 != 55296 {
		n = l0
		goto d
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aa&64512 != 56320 {
		n = l0
		goto d
	}
	ac = aa
	goto l
U:
	e = 0
	goto c
n:
	ag = 2
	if D != 0 {
		k = k + ag
		ae = D
		q = q + ag
		goto S
	}
	goto U
m:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k+4))))
	D = az
	goto n
T:
	if ad != 56320 {
		goto V
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ay&64512 == 55296 {
		goto m
	}
	e = q
	goto c
V:
	e = q
	goto c
z:
	return r
I:
	ak = 0
	al = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if al == ak {
		b = ak
		goto b
	}
	am = al
	h = l0
	E = l0 + f
W:
	F = h + 2
	an = 65535
	if am&an != j&an {
		goto o
	}
	if f != 2 {
		goto X
	}
	t = F
Y:
	if l0 == h {
		goto g
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if aC&-1024 != 56320 {
		goto g
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(h-2))))
	if aD&64512 != 55296 {
		goto g
	}
	G = 0
p:
	if G != 0 {
		b = h
		goto b
	}
o:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if aq != 0 {
		am = aq
		h = F
		E = E + 2
		goto W
	}
	b = 0
	goto b
X:
	s = 2
Z:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(h+s))))
	if ao == 0 {
		goto a
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2+s))))
	if ao != aB {
		goto o
	}
	ap = s + 2
	if f != ap {
		s = ap
		goto Z
	}
	t = E
	goto Y
g:
	if t == 0 {
		goto q
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(t-2))))
	if aE&-1024 != 55296 {
		goto q
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aF&64512 == 56320 {
		G = 0
		goto p
	}
q:
	G = 1
	goto p
K:
	u = 2
aa:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(c+u))))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l2+u))))
	if aH != aI {
		goto f
	}
	at = u + 2
	if f != at {
		u = at
		goto aa
	}
	v = H
	goto L
}
func Fn27238(m *base.Module, l0 int32) int32 {
	a := m.M
	var bU, i, y, az, aA, z, aB, q, bV, aC, bW, T, A, aD, U, bX int32
	var aE, aF, aG, aH, B, aI, r, bY, aJ, bZ, V, c, b, b0, d, C int32
	var W, aK, j, b1, b2, aL, b3, b4, e, k, l, b5, aM, aN, X, aO int32
	var aP, Y, aQ, aR, aS, Z, aT, g, n, D, aU, aV, aW, aa, aX, aY int32
	var ab, E, aZ, ac, F, G, ad, a0, a1, a2, a3, b6, s, t, b7, a4 int32
	var a5, ae, a6, a7, af, a8, a9, ba, ag, bb, h, o, H, bc, bd, be int32
	var ah, bf, bg, ai, I, bh, aj, J, K, ak, bi, bj, bk, bl, b8, b9 int32
	var ca, u, L, bm, cb, al, N, v, bn, bo, am, bp, cc, cd, an, O int32
	var P, bq, ce, br, bs, cf, Q, cg, ao, ap, p, bt, aq, ch, bu, ci int32
	var cj, ck, R, cl, cm, cn, co, cp, cq, bv, bw, ar, bx, cr, w, cs int32
	var by, ct, cu, cv, bz, as, cw, bA, cx, cy, cz, bB, at, cA, S, x int32
	var au, bC, bD, bE, cB, bF, bG, bH, bI, bJ, av, bK, bL, bM, bN, cC int32
	var bO, aw, bP, f, bQ, cD, cE, cF, ax, ay, bR, bS, bT int32
	_ = cg
	bU = m.G0
	i = bU - 16
	m.G0 = i
	y = -1
	az = l0 + 740
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if aA <= z {
		T = y
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	q = 0
t:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(q+(aB+z)))))
	if bV != 0 {
		goto u
	}
	Fn27256(m, az)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27261(m, az, aB+bW, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = q + z + 1
	T = 0
i:
	if T == 0 {
		goto v
	}
	bS = y
w:
	m.G0 = i + 16
	return bS
u:
	aC = q + 1
	if aA-z != aC {
		q = aC
		goto t
	}
	T = y
	goto i
v:
	A = i + 4
	aD = 256
	U = Fn28044(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	if U == 0 {
		goto x
	}
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bX)
	aE = aD
y:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aE
	aF = i + 4
	aG = -1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+648))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	if aH <= B {
		V = aG
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	r = 0
z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(r+(aI+B)))))
	if bY != 0 {
		goto A
	}
	Fn27256(m, aF)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	Fn27261(m, aF, aI+bZ, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = r + B + 1
	V = 0
j:
	if V != 0 {
		ax = y
		goto k
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	b = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b0 = m.G0
	d = b0 - 32
	m.G0 = d
	C = l0 + 580
	W = 0
	aK = C
B:
	j = *(*int32)(unsafe.Add(a, uint32(aK)))
	if j == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b2 = Fn28015(m, b1, c)
	a = m.M
	if b2 != 0 {
		W = j
		aK = j
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if W != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
E:
	Fn28045(m, j)
	a = m.M
C:
	b3 = Fn28022(m, c)
	a = m.M
	b4 = Fn28022(m, b)
	a = m.M
	e = Fn28044(m, b3+b4+14)
	a = m.M
	if e == 0 {
		goto F
	}
	k = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	l = 1
	if (c^k)&3 != 0 {
		goto G
	}
	if c&3 == 0 {
		g = c
		n = k
		goto d
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aM)
	if aM == 0 {
		goto b
	}
	aN = e + 13
	X = c + 1
	if X&3 == 0 {
		goto H
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	aP = e + 14
	Y = c + 2
	if Y&3 == 0 {
		goto I
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(aQ)
	if aQ == 0 {
		goto b
	}
	aR = 3
	aS = e + 15
	Z = c + aR
	if Z&aR == 0 {
		goto J
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(aT)
	if aT == 0 {
		goto b
	}
	g = c + 4
	n = e + 16
d:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = -2139062144
	if (16843008-D|D)&aU != aU {
		ac = g
		F = D
		G = n
		goto l
	}
	aV = g
	aW = D
	aa = n
K:
	*(*int32)(unsafe.Add(a, uint32(aa))) = aW
	aX = 4
	aY = aa + aX
	ab = aV + aX
	E = *(*int32)(unsafe.Add(a, uint32(ab)))
	aZ = -2139062144
	if (16843008-E|E)&aZ == aZ {
		aV = ab
		aW = E
		aa = aY
		goto K
	}
	ac = ab
	F = E
	G = aY
l:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	if F&255 == 0 {
		goto b
	}
	ad = ac + 1
	a0 = G
L:
	a1 = 1
	a2 = a0 + a1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	if a3 != 0 {
		ad = ad + a1
		a0 = a2
		goto L
	}
b:
	b6 = Fn28022(m, c)
	a = m.M
	s = k + b6
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	if (b^t)&3 != 0 {
		goto M
	}
	if b&3 == 0 {
		h = b
		o = t
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(a4)
	if a4 == 0 {
		goto c
	}
	a5 = s + 2
	ae = b + 1
	if ae&3 == 0 {
		goto N
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	bT = 3
	a7 = s + bT
	af = b + 2
	if af&bT == 0 {
		goto O
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	a9 = 3
	ba = s + 4
	ag = b + a9
	if ag&a9 == 0 {
		goto P
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(bb)
	if bb == 0 {
		goto c
	}
	h = b + 4
	o = s + 5
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	bc = -2139062144
	if (16843008-H|H)&bc != bc {
		aj = h
		J = H
		K = o
		goto m
	}
	bd = h
	be = H
	ah = o
Q:
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	bf = 4
	bg = ah + bf
	ai = bd + bf
	I = *(*int32)(unsafe.Add(a, uint32(ai)))
	bh = -2139062144
	if (16843008-I|I)&bh == bh {
		bd = ai
		be = I
		ah = bg
		goto Q
	}
	aj = ai
	J = I
	K = bg
m:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto c
	}
	ak = aj + 1
	bi = K
R:
	bj = 1
	bk = bi + bj
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(bl)
	if bl != 0 {
		ak = ak + bj
		bi = bk
		goto R
	}
c:
	b8 = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	b9 = Fn28015(m, c, 8762528)
	a = m.M
	if b9 == 0 {
		goto S
	}
	ch = Fn28015(m, c, 8536049)
	a = m.M
	if ch == 0 {
		goto T
	}
	cl = Fn28015(m, c, 8669135)
	a = m.M
	if cl == 0 {
		goto U
	}
	cs = Fn28015(m, c, 8401965)
	a = m.M
	if cs == 0 {
		goto V
	}
	cw = Fn28015(m, c, 8413067)
	a = m.M
	if cw == 0 {
		goto W
	}
	cA = Fn28015(m, c, 8525819)
	a = m.M
	if cA != 0 {
		f = l
		goto a
	}
	S = b
n:
	x = S + 1
	au = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	bC = au & 255
	if bC == 32 {
		S = x
		goto n
	}
	if 4294967290 < uint32(au-14) {
		S = x
		goto n
	}
	bD = 1
	switch bC - 43 {
	case 0:
		bE = bD
		goto o
	default:
	case 2:
		goto X
	}
	bF = x - 1
	bG = au
	bH = bD
Y:
	bI = 0
	bJ = bG - 48
	if uint32(bJ) <= 9 {
		goto Z
	}
	aw = bI
aa:
	if bH != 0 {
		goto ab
	}
	bP = aw
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+700)) = bP
	f = l
a:
	m.G0 = d + 32
	if f != 0 {
		goto ad
	}
	bQ = 0
	Fn27228(m, l0, 8397351, bQ)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto f
	}
	Fn27148(m, l0)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 2
	Fn27109(m, l0, 1)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 1
	ax = bQ
k:
	ay = i + 4
	bR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bR != 24332176 {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(ay)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay))) = 24332176
	bS = ax
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(A))) = 24332176
	aE = 0
	goto y
A:
	aJ = r + 1
	if aH-B != aJ {
		r = aJ
		goto z
	}
	V = aG
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	goto E
F:
	f = 0
	goto a
G:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ac = c
	F = b5
	G = k
	goto l
H:
	g = X
	n = aN
	goto d
I:
	g = Y
	n = aP
	goto d
J:
	g = Z
	n = aS
	goto d
M:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aj = b
	J = b7
	K = t
	goto m
N:
	h = ae
	o = a5
	goto e
O:
	h = af
	o = a7
	goto e
P:
	h = ag
	o = ba
	goto e
S:
	ca = m.G0
	u = ca + -64
	m.G0 = u
	L = -1
	if b == 0 {
		p = L
		goto g
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if bm == 0 {
		p = L
		goto g
	}
	cb = Fn28022(m, b)
	a = m.M
	if 63 < uint32(cb) {
		p = L
		goto g
	}
	al = b + 1
	N = u
	v = bm
ag:
	bn = v & 255
	if base.B2i32(uint32(bn-48) < 10)|base.B2i32(uint32(bn|32-97) < 26) != 0 {
		goto ah
	}
	am = N
ai:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bp != 0 {
		al = al + 1
		N = am
		v = bp
		goto ag
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(cc)
	cd = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	an = 25524816
	O = 25524176
aj:
	P = O + (an-O)>>4<<3
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	ce = int32(*(*int8)(unsafe.Add(a, uint32(bq))))
	br = cd - ce
	if br != 0 {
		Q = br
		goto p
	}
	bs = Fn28015(m, u, bq)
	a = m.M
	if bs != 0 {
		Q = bs
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = cf
g:
	m.G0 = u - -64
	bt = 0
	if bt < p {
		goto ak
	}
	aq = bt
al:
	*(*int32)(unsafe.Add(a, _consts[133])) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = aq
	f = l
	goto a
ah:
	if uint32((v-65)&255) < 26 {
		goto am
	}
	bo = v
an:
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(bo)
	am = N + 1
	goto ai
am:
	bo = v | 32
	goto an
ao:
	p = L
	goto g
p:
	cg = base.B2i32(Q < 0)
	if Q < 0 {
		goto ap
	}
	ao = an
aq:
	if Q < 0 {
		goto ar
	}
	ap = P + 8
as:
	if uint32(ap) <= uint32(ao) {
		an = ao
		O = ap
		goto aj
	}
	goto ao
ap:
	ao = P - 8
	goto aq
ar:
	ap = O
	goto as
ak:
	aq = p
	goto al
T:
	bu = 0
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ci != 111 {
		R = bu
		goto q
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cj != 110 {
		R = bu
		goto q
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	R = base.B2i32(ck == 0)
q:
	*(*uint8)(unsafe.Add(a, uint32(l0)+588)) = uint8(R)
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(R)
	f = l
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 20
	cm = Fn27986(m, b, 8953839, d)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto f
	}
	switch cm - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	default:
		w = 0
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+468)) = w
	f = 1
	goto a
at:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+28))
	w = cr * 10000
	goto h
au:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 10 <= ar {
		goto aw
	}
	bx = 100
	w = (bw + ar*bx) * bx
	goto h
av:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = 100
	w = co + (cp+cq*bv)*bv
	goto h
f:
	return 0
aw:
	w = bw + ar*10000
	goto h
V:
	by = 2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ct != 111 {
		as = by
		goto r
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cu != 110 {
		as = by
		goto r
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cv != 0 {
		goto ax
	}
	bz = 1
ay:
	as = bz
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = as
	f = l
	goto a
ax:
	bz = 2
	goto ay
W:
	bA = 2
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if cx != 111 {
		at = bA
		goto s
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if cy != 110 {
		at = bA
		goto s
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if cz != 0 {
		goto az
	}
	bB = 1
aA:
	at = bB
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = at
	f = l
	goto a
az:
	bB = 2
	goto aA
o:
	cB = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	bF = x
	bG = cB
	bH = bE
	goto Y
X:
	bE = 0
	goto o
Z:
	av = bF + 1
	bK = bJ
	bL = bI
aB:
	bM = 10
	bN = bL*bM - bK
	cC = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bO = cC - 48
	if uint32(bO) < uint32(bM) {
		av = av + 1
		bK = bO
		bL = bN
		goto aB
	}
	aw = bN
	goto aa
ab:
	bP = 0 - aw
	goto ac
ad:
	ax = 0
	goto k
ae:
	Fn28045(m, bR)
	a = m.M
	goto af
}
func Fn27546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var df, h, bz, bA, ad, dg, bB, bC, b, bD, ae, dh, aD, bE, aE, af int32
	var bF, di, c, ag, dj, bG, dk, bH, bI, K, bJ, bK, N, bL, g, i int32
	var O, bM, bN, bO, bP, ah, ai, bQ, bR, bS, bT, bU, bV, aF, L, aG int32
	var bW, bX, bY, bZ, b0, b1, aH, aI, b2, b3, b4, b5, b6, b7, aJ, b8 int32
	var b9, ca, U, V, cb, cc, dl, aK, cd, o, dm, ce, aj, cf, aL, aM int32
	var dn, cg, ak, ch, aN, do, ci, aO, cj, aP, dp, al, aQ, aR, aS, ck int32
	var cl, P, dq, W, cm, q, cn, dr, am, aT, co, ds, cp, aU, an, aV int32
	var cq, dt, cr, aW, aX, cs, du, r, j, s, dv, X, ct, t, cu, dw int32
	var ao, aY, cv, dx, cw, aZ, ap, a0, cx, dy, cy, a1, a2, cz, dz, k int32
	var u, v, dA, a3, Y, cA, w, dB, aq, a4, cB, dC, cC, a5, ar, a6 int32
	var cD, dD, cE, a7, a8, cF, dE, x, y, z, cG, d, Q, R, as, a9 int32
	var cH, at, Z, ba, cI, cJ, dF, cK, p, dG, cL, au, cM, bb, bc, dH int32
	var cN, av, cO, bd, dI, cP, be, cQ, bf, dJ, aw, bg, bh, bi, cR, cS int32
	var S, dK, aa, cT, A, cU, dL, ax, bj, cV, dM, cW, bk, ay, bl, cX int32
	var dN, cY, bm, bn, cZ, dO, B, l, C, dP, ab, c0, D, c1, dQ, az int32
	var bo, c2, dR, c3, bp, aA, bq, c4, dS, c5, br, bs, c6, dT, n, E int32
	var F, dU, bt, ac, c7, G, dV, aB, bu, c8, dW, c9, bv, aC, bw, da int32
	var dX, db, bx, by, dc, dY, H, I, J, dd, e, T, dZ, f int32
	var de, d0, d1 int64
	df = m.G0
	h = df - 16
	m.G0 = h
	bz = l1 + l2
	if uint32(bz) <= uint32(l1) {
		b = l1
		goto t
	}
	bA = l2
	ad = l1
z:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dg == 0 {
		b = ad
		goto t
	}
	bB = 1
	bC = bA - bB
	if bC != 0 {
		bA = bC
		ad = ad + bB
		goto z
	}
	b = bz
t:
	bD = b - l1
	ae = Fn28008(m, l1, 37, bD)
	a = m.M
	if ae == 0 {
		goto A
	}
	aD = -1
	bE = ae + 1
	if uint32(b) <= uint32(bE) {
		f = aD
		goto c
	}
	aE = bE
B:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if uint32((af-48)&255) < 10 {
		goto o
	}
	if uint32((af&223-65)&255) < 26 {
		goto o
	}
	if uint32(af-45) < 2 {
		goto o
	}
	if af != 95 {
		f = aD
		goto c
	}
o:
	bF = aE + 1
	if bF != b {
		aE = bF
		goto B
	}
	di = Fn28008(m, l1, 58, ae-l1)
	a = m.M
	if di == 0 {
		f = aD
		goto c
	}
	c = ae
C:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = de
	*(*int64)(unsafe.Add(a, uint32(h))) = de
	ag = -1
	if uint32(c) <= uint32(l1) {
		f = ag
		goto c
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if dj != 58 {
		goto D
	}
	bG = l1 + 1
	if uint32(c) <= uint32(bG) {
		f = ag
		goto c
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if dk != 58 {
		f = ag
		goto c
	}
	bH = l1 + 2
	bI = h
E:
	K = h + 16
	bJ = bH
	bK = h
	N = bI
	bL = ag
F:
	g = bJ
	i = bK
	O = bL
G:
	if uint32(c) <= uint32(g) {
		goto H
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch bM - 46 {
	case 0:
		goto j
	default:
	case 12:
		goto I
	}
	bN = base.I32_extend8_s(bM)
	bO = bN - 48
	if 10 <= uint32(bO) {
		goto J
	}
	ah = bO
K:
	ai = c - g
	if ai == 1 {
		U = ah
		V = O
		goto m
	}
	bQ = g + 1
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	switch bR - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = g
		Z = ah
		goto n
	}
	bS = base.I32_extend8_s(bR)
	bT = bS - 48
	if 10 <= uint32(bT) {
		goto L
	}
	aF = bT
M:
	L = -1
	if aF < 0 {
		f = L
		goto c
	}
	aG = aF | ah<<4
	if ai == 2 {
		U = aG
		V = L
		goto m
	}
	bW = g + 2
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	switch bX - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = bQ
		Z = aG
		goto n
	}
	bY = base.I32_extend8_s(bX)
	bZ = bY - 48
	if 10 <= uint32(bZ) {
		goto N
	}
	aH = bZ
O:
	if aH < 0 {
		f = L
		goto c
	}
	aI = aH | aG<<4
	if ai == 3 {
		U = aI
		V = L
		goto m
	}
	b2 = g + 3
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	switch b3 - 46 {
	case 0:
		goto j
	default:
	case 12:
		at = bW
		Z = aI
		goto n
	}
	b4 = base.I32_extend8_s(b3)
	b5 = b4 - 48
	if 10 <= uint32(b5) {
		goto P
	}
	aJ = b5
Q:
	if aJ < 0 {
		f = L
		goto c
	}
	b8 = 4
	b9 = aJ | aI<<(uint(b8)%32)
	if ai == b8 {
		U = b9
		V = L
		goto m
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	if ca == 58 {
		at = b2
		Z = b9
		goto n
	}
	if ca == 46 {
		goto j
	}
	f = L
c:
	m.G0 = h + 16
	return f
u:
	f = 0
	goto c
R:
	p = 0
	if uint32(b) <= uint32(l1) {
		e = p
		goto a
	}
	if l1 == 0 {
		e = p
		goto a
	}
	if b == 0 {
		e = p
		goto a
	}
	if h == 0 {
		e = p
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	cL = dG - 48
	au = cL & 255
	if 9 < uint32(au) {
		e = p
		goto a
	}
	cM = 1
	bb = l1 + cM
	bc = b - l1
	if bc == cM {
		bh = bb
		bi = au
		goto p
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	cN = (dH - 48) & 255
	if 9 < uint32(cN) {
		aw = bb
		bg = au
		goto v
	}
	av = au*10 + cN
	if 255 < uint32(av) {
		e = p
		goto a
	}
	cO = 2
	bd = l1 + cO
	if bc == cO {
		bh = bd
		bi = av
		goto p
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	cP = (dI - 48) & 255
	if 9 < uint32(cP) {
		aw = bd
		bg = av
		goto v
	}
	be = av*10 + cP
	if 255 < uint32(be) {
		e = p
		goto a
	}
	cQ = 3
	bf = l1 + cQ
	if bc == cQ {
		bh = bf
		bi = be
		goto p
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if uint32((dJ-48)&255) < 10 {
		e = p
		goto a
	}
	aw = bf
	bg = be
v:
	if uint32(cL&255) <= 9 {
		cR = aw
		cS = bg
		S = aw
		goto w
	}
	e = p
a:
	T = e
k:
	if T == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -65536
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = dZ
	goto u
A:
	dh = Fn28008(m, l1, 58, bD)
	a = m.M
	if dh == 0 {
		goto R
	}
	c = b
	goto C
D:
	bH = l1
	bI = 0
	goto E
T:
	f = ba
	goto c
n:
	ba = -1
	cI = i + 2
	if uint32(K) < uint32(cI) {
		f = ba
		goto c
	}
	cJ = 8
	dF = Z<<(uint(cJ)%32) | int32(uint32(Z&65280)>>(uint(cJ)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dF)
	cK = at + 2
	if uint32(cK) < uint32(c) {
		g = cK
		i = cI
		O = ba
		goto G
	}
	goto T
q:
	if N != 0 {
		goto U
	}
	if R == K {
		goto r
	}
	f = as
	goto c
H:
	R = i
	as = O
	goto q
j:
	aK = -1
	cd = i + 4
	if uint32(K) < uint32(cd) {
		f = aK
		goto c
	}
	o = 0
	if uint32(c) <= uint32(g) {
		d = o
		goto b
	}
	if g == 0 {
		d = o
		goto b
	}
	if c == 0 {
		d = o
		goto b
	}
	if i == 0 {
		d = o
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ce = dm - 48
	aj = ce & 255
	if 9 < uint32(aj) {
		d = o
		goto b
	}
	cf = 1
	aL = g + cf
	aM = c - g
	if aM == cf {
		aR = aL
		aS = aj
		goto s
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cg = (dn - 48) & 255
	if 9 < uint32(cg) {
		al = aL
		aQ = aj
		goto x
	}
	ak = aj*10 + cg
	if 255 < uint32(ak) {
		d = o
		goto b
	}
	ch = 2
	aN = g + ch
	if aM == ch {
		aR = aN
		aS = ak
		goto s
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ci = (do - 48) & 255
	if 9 < uint32(ci) {
		al = aN
		aQ = ak
		goto x
	}
	aO = ak*10 + ci
	if 255 < uint32(aO) {
		d = o
		goto b
	}
	cj = 3
	aP = g + cj
	if aM == cj {
		aR = aP
		aS = aO
		goto s
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32((dp-48)&255) < 10 {
		d = o
		goto b
	}
	al = aP
	aQ = aO
x:
	if uint32(ce&255) <= 9 {
		ck = al
		cl = aQ
		P = al
		goto y
	}
	d = o
b:
	Q = d
l:
	if Q == 0 {
		f = aK
		goto c
	}
	R = cd
	as = aK
	goto q
V:
	f = O
	goto c
m:
	cb = i + 2
	if uint32(K) < uint32(cb) {
		goto W
	}
	cc = 8
	dl = U<<(uint(cc)%32) | int32(uint32(U&65280)>>(uint(cc)%32))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(dl)
	R = cb
	as = V
	goto q
I:
	if N == 0 {
		bJ = g + 1
		bK = i
		N = i
		bL = O
		goto F
	}
	f = O
	goto c
J:
	bP = bN | 32
	if uint32(bP-103) < 4294967290 {
		goto V
	}
	ah = bP - 87
	goto K
L:
	bU = bS | 32
	if 6 <= uint32(bU-97) {
		goto X
	}
	bV = bU - 87
Y:
	aF = bV
	goto M
X:
	bV = -1
	goto Y
N:
	b0 = bY | 32
	if 6 <= uint32(b0-97) {
		goto Z
	}
	b1 = b0 - 87
aa:
	aH = b1
	goto O
Z:
	b1 = -1
	goto aa
P:
	b6 = b4 | 32
	if 6 <= uint32(b6-97) {
		goto ab
	}
	b7 = b6 - 87
ac:
	aJ = b7
	goto Q
ab:
	b7 = -1
	goto ac
W:
	f = V
	goto c
y:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cl)
	if uint32(c) <= uint32(ck) {
		d = o
		goto b
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dq != 46 {
		d = o
		goto b
	}
	W = P + 1
	cm = c - W
	if uint32(cm) <= uint32(c) {
		goto ad
	}
	q = 0
ae:
	if uint32(c) <= uint32(W) {
		goto af
	}
	cn = 0
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	am = (dr - 48) & 255
	if 10 <= uint32(am) {
		r = cn
		j = W
		s = cn
		goto d
	}
	aT = P + 2
	co = 1
	if q == co {
		goto ag
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	cp = (ds - 48) & 255
	if 9 < uint32(cp) {
		goto ah
	}
	aU = 0
	an = am*10 + cp
	if 255 < uint32(an) {
		d = aU
		goto b
	}
	aV = P + 3
	cq = 2
	if q == cq {
		goto ai
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cr = (dt - 48) & 255
	if 9 < uint32(cr) {
		r = cq
		j = aV
		s = an
		goto d
	}
	aW = an*10 + cr
	if 255 < uint32(aW) {
		d = aU
		goto b
	}
	aX = P + 4
	cs = 3
	if q == cs {
		goto aj
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32((du-48)&255) < 10 {
		d = aU
		goto b
	}
	r = cs
	j = aX
	s = aW
d:
	if r == 0 {
		goto ak
	}
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(s)
	if uint32(c) <= uint32(j) {
		goto al
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dv != 46 {
		d = 0
		goto b
	}
	X = j + 1
	ct = c - X
	if uint32(ct) <= uint32(c) {
		goto am
	}
	t = 0
an:
	if uint32(c) <= uint32(X) {
		goto ao
	}
	cu = 0
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	ao = (dw - 48) & 255
	if 10 <= uint32(ao) {
		k = X
		u = cu
		v = cu
		goto e
	}
	aY = j + 2
	cv = 1
	if t == cv {
		goto ap
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	cw = (dx - 48) & 255
	if 9 < uint32(cw) {
		goto aq
	}
	aZ = 0
	ap = ao*10 + cw
	if 255 < uint32(ap) {
		d = aZ
		goto b
	}
	a0 = j + 3
	cx = 2
	if t == cx {
		goto ar
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	cy = (dy - 48) & 255
	if 9 < uint32(cy) {
		k = a0
		u = cx
		v = ap
		goto e
	}
	a1 = ap*10 + cy
	if 255 < uint32(a1) {
		d = aZ
		goto b
	}
	a2 = j + 4
	cz = 3
	if t == cz {
		goto as
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if uint32((dz-48)&255) < 10 {
		d = aZ
		goto b
	}
	k = a2
	u = cz
	v = a1
e:
	if u == 0 {
		goto at
	}
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(v)
	if uint32(c) <= uint32(k) {
		goto au
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dA != 46 {
		d = 0
		goto b
	}
	a3 = 0
	Y = k + 1
	cA = c - Y
	if uint32(cA) <= uint32(c) {
		goto av
	}
	w = a3
aw:
	if uint32(c) <= uint32(Y) {
		goto ax
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aq = (dB - 48) & 255
	if 10 <= uint32(aq) {
		x = 0
		y = Y
		z = a3
		goto f
	}
	a4 = k + 2
	cB = 1
	if w == cB {
		goto ay
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	cC = (dC - 48) & 255
	if 9 < uint32(cC) {
		goto az
	}
	a5 = 0
	ar = aq*10 + cC
	if 255 < uint32(ar) {
		d = a5
		goto b
	}
	a6 = k + 3
	cD = 2
	if w == cD {
		goto aA
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cE = (dD - 48) & 255
	if 9 < uint32(cE) {
		x = cD
		y = a6
		z = ar
		goto f
	}
	a7 = ar*10 + cE
	if 255 < uint32(a7) {
		d = a5
		goto b
	}
	a8 = k + 4
	cF = 3
	if w == cF {
		goto aB
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32((dE-48)&255) < 10 {
		d = a5
		goto b
	}
	x = cF
	y = a8
	z = a7
f:
	cG = 0
	if x == cG {
		d = cG
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(z)
	Q = base.B2i32(c == y)
	goto l
s:
	ck = aR
	cl = aS
	P = c
	goto y
ad:
	q = cm
	goto ae
af:
	r = q
	j = W
	s = 0
	goto d
ag:
	r = q
	j = aT
	s = am
	goto d
ah:
	r = co
	j = aT
	s = am
	goto d
ai:
	r = q
	j = aV
	s = an
	goto d
aj:
	r = q
	j = aX
	s = aW
	goto d
ak:
	Q = 0
	goto l
al:
	Q = 0
	goto l
am:
	t = ct
	goto an
ao:
	k = X
	u = t
	v = 0
	goto e
ap:
	k = aY
	u = t
	v = ao
	goto e
aq:
	k = aY
	u = cv
	v = ao
	goto e
ar:
	k = a0
	u = t
	v = ap
	goto e
as:
	k = a2
	u = t
	v = a1
	goto e
at:
	Q = 0
	goto l
au:
	Q = 0
	goto l
av:
	w = cA
	goto aw
ax:
	x = w
	y = Y
	z = a3
	goto f
ay:
	x = w
	y = a4
	z = aq
	goto f
az:
	x = cB
	y = a4
	z = aq
	goto f
aA:
	x = w
	y = a6
	z = ar
	goto f
aB:
	x = w
	y = a8
	z = a7
	goto f
r:
	d0 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d1
	goto u
U:
	if R == K {
		goto aC
	}
	a9 = R - N
	if a9 != 0 {
		goto aD
	}
aE:
	cH = K - R
	if cH == 0 {
		goto r
	}
	base.MemoryFill(m, N, int32(0), cH)
	goto r
aC:
	f = as
	goto c
aD:
	base.MemoryCopy(m, K-a9, N, a9)
	goto aE
w:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(cS)
	if uint32(b) <= uint32(cR) {
		e = p
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dK != 46 {
		e = p
		goto a
	}
	aa = S + 1
	cT = b - aa
	if uint32(cT) <= uint32(b) {
		goto aF
	}
	A = 0
aG:
	if uint32(b) <= uint32(aa) {
		goto aH
	}
	cU = 0
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ax = (dL - 48) & 255
	if 10 <= uint32(ax) {
		B = cU
		l = aa
		C = cU
		goto g
	}
	bj = S + 2
	cV = 1
	if A == cV {
		goto aI
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	cW = (dM - 48) & 255
	if 9 < uint32(cW) {
		goto aJ
	}
	bk = 0
	ay = ax*10 + cW
	if 255 < uint32(ay) {
		e = bk
		goto a
	}
	bl = S + 3
	cX = 2
	if A == cX {
		goto aK
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cY = (dN - 48) & 255
	if 9 < uint32(cY) {
		B = cX
		l = bl
		C = ay
		goto g
	}
	bm = ay*10 + cY
	if 255 < uint32(bm) {
		e = bk
		goto a
	}
	bn = S + 4
	cZ = 3
	if A == cZ {
		goto aL
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if uint32((dO-48)&255) < 10 {
		e = bk
		goto a
	}
	B = cZ
	l = bn
	C = bm
g:
	if B == 0 {
		goto aM
	}
	*(*uint8)(unsafe.Add(a, uint32(h+1))) = uint8(C)
	if uint32(b) <= uint32(l) {
		goto aN
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dP != 46 {
		e = 0
		goto a
	}
	ab = l + 1
	c0 = b - ab
	if uint32(c0) <= uint32(b) {
		goto aO
	}
	D = 0
aP:
	if uint32(b) <= uint32(ab) {
		goto aQ
	}
	c1 = 0
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	az = (dQ - 48) & 255
	if 10 <= uint32(az) {
		n = ab
		E = c1
		F = c1
		goto h
	}
	bo = l + 2
	c2 = 1
	if D == c2 {
		goto aR
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	c3 = (dR - 48) & 255
	if 9 < uint32(c3) {
		goto aS
	}
	bp = 0
	aA = az*10 + c3
	if 255 < uint32(aA) {
		e = bp
		goto a
	}
	bq = l + 3
	c4 = 2
	if D == c4 {
		goto aT
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	c5 = (dS - 48) & 255
	if 9 < uint32(c5) {
		n = bq
		E = c4
		F = aA
		goto h
	}
	br = aA*10 + c5
	if 255 < uint32(br) {
		e = bp
		goto a
	}
	bs = l + 4
	c6 = 3
	if D == c6 {
		goto aU
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if uint32((dT-48)&255) < 10 {
		e = bp
		goto a
	}
	n = bs
	E = c6
	F = br
h:
	if E == 0 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(h+2))) = uint8(F)
	if uint32(b) <= uint32(n) {
		goto aW
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dU != 46 {
		e = 0
		goto a
	}
	bt = 0
	ac = n + 1
	c7 = b - ac
	if uint32(c7) <= uint32(b) {
		goto aX
	}
	G = bt
aY:
	if uint32(b) <= uint32(ac) {
		goto aZ
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aB = (dV - 48) & 255
	if 10 <= uint32(aB) {
		H = 0
		I = ac
		J = bt
		goto i
	}
	bu = n + 2
	c8 = 1
	if G == c8 {
		goto a0
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	c9 = (dW - 48) & 255
	if 9 < uint32(c9) {
		goto a1
	}
	bv = 0
	aC = aB*10 + c9
	if 255 < uint32(aC) {
		e = bv
		goto a
	}
	bw = n + 3
	da = 2
	if G == da {
		goto a2
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	db = (dX - 48) & 255
	if 9 < uint32(db) {
		H = da
		I = bw
		J = aC
		goto i
	}
	bx = aC*10 + db
	if 255 < uint32(bx) {
		e = bv
		goto a
	}
	by = n + 4
	dc = 3
	if G == dc {
		goto a3
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if uint32((dY-48)&255) < 10 {
		e = bv
		goto a
	}
	H = dc
	I = by
	J = bx
i:
	dd = 0
	if H == dd {
		e = dd
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(h+3))) = uint8(J)
	T = base.B2i32(b == I)
	goto k
p:
	cR = bh
	cS = bi
	S = b
	goto w
aF:
	A = cT
	goto aG
aH:
	B = A
	l = aa
	C = 0
	goto g
aI:
	B = A
	l = bj
	C = ax
	goto g
aJ:
	B = cV
	l = bj
	C = ax
	goto g
aK:
	B = A
	l = bl
	C = ay
	goto g
aL:
	B = A
	l = bn
	C = bm
	goto g
aM:
	T = 0
	goto k
aN:
	T = 0
	goto k
aO:
	D = c0
	goto aP
aQ:
	n = ab
	E = D
	F = 0
	goto h
aR:
	n = bo
	E = D
	F = az
	goto h
aS:
	n = bo
	E = c2
	F = az
	goto h
aT:
	n = bq
	E = D
	F = aA
	goto h
aU:
	n = bs
	E = D
	F = br
	goto h
aV:
	T = 0
	goto k
aW:
	T = 0
	goto k
aX:
	G = c7
	goto aY
aZ:
	H = G
	I = ac
	J = bt
	goto i
a0:
	H = G
	I = bu
	J = aB
	goto i
a1:
	H = c8
	I = bu
	J = aB
	goto i
a2:
	H = G
	I = bw
	J = aC
	goto i
a3:
	H = G
	I = by
	J = bx
	goto i
S:
	f = -1
	goto c
}
func Fn28047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cz, h, w, x, y, cA, t, i, Q, at, L, cB, f, a1, an, r int32
	var d, cC, z, au, cD, cE, R, a2, a3, a4, a5, a6, A, S, av, T int32
	var a7, a8, a9, ba, l, bb, bc, cF, cG, cH, cI, aw, ax, b, j, U int32
	var cJ, cK, cL, bd, cM, be, bf, cN, cO, ao, V, B, ay, cP, cQ, W int32
	var bg, bh, bi, bj, bk, C, X, az, Y, bl, bm, n, bn, bo, cR, cS int32
	var cT, cU, aA, aB, u, aC, bp, bq, br, cV, aD, bs, bt, N, aE, bu int32
	var bv, bw, cW, aF, D, cX, bx, by, bz, cY, cZ, bA, bB, bC, bD, c0 int32
	var c1, Z, ap, bE, bF, aG, c2, bG, bH, c3, bI, bJ, bK, aq, aa, ab int32
	var E, aH, c4, c5, ac, bL, bM, bN, bO, bP, F, ad, aI, ae, bQ, bR int32
	var o, bS, bT, c6, c7, c8, c9, aJ, aK, bU, bV, da, aL, O, bW, db int32
	var g, bX, ar, s, e, dc, G, aM, dd, de, af, bY, bZ, b0, b1, b2 int32
	var H, ag, aN, ah, b3, b4, b5, b6, p, b7, b8, df, dg, dh, di, aO int32
	var aP, c, k, ai, dj, dk, dl, b9, dm, ca, cb, dn, do, as, aj, I int32
	var aQ, dp, dq, ak, cc, cd, ce, cf, cg, J, al, aR, am, ch, ci, q int32
	var cj, ck, dr, ds, dt, du, aS, aT, v, aU, cl, cm, cn, dv, aV, co int32
	var cp, P, aW, cq, cr, cs, dw, aX, K, dx, ct, cu, cv, aY, cw, cx int32
	var cy, aZ, a0 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cD, cG, cK, cN, cP, cS, c4, c7, dd, dg, dk, dn, dp, ds
	if l0 == 0 {
		goto v
	}
	if 4294967232 <= uint32(l1) {
		goto w
	}
	if uint32(l1) < 11 {
		goto x
	}
	h = (l1 + 19) & -16
y:
	w = l0 - 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x & -8
	if x&3 == 0 {
		goto z
	}
	t = l0 - 8
	i = t + y
	if uint32(h) <= uint32(y) {
		goto A
	}
	cY = *(*int32)(unsafe.Add(a, _consts[135]))
	if cY == i {
		goto B
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[136]))
	if c0 == i {
		goto C
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aq&2 != 0 {
		goto c
	}
	aa = aq&-8 + y
	if uint32(aa) < uint32(h) {
		goto c
	}
	ab = aa - h
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(aq) <= 255 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if E != i {
		goto E
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bM != 0 {
		goto F
	}
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bN == 0 {
		goto G
	}
	bO = bN
	bP = i + 16
H:
	ad = bO
	ae = bP
	F = ad
	aI = ae
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if bQ != 0 {
		ad = bQ
		ae = F + 20
		F = ad
		aI = ae
		goto p
	}
	bR = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bR != 0 {
		ad = bR
		ae = F + 16
		F = ad
		aI = ae
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	o = F
q:
	if ac == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bT = bS << 2
	c6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[137])))
	if c6 == i {
		goto I
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if i == c9 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = o
K:
	if o == 0 {
		goto h
	}
L:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aJ != 0 {
		goto M
	}
N:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aK == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+24)) = o
h:
	if uint32(ab) <= 15 {
		goto O
	}
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h | x&aL | 2
	O = h + t
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ab | 3
	bW = t + aa
	db = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = db | aL
	g = O + ab
	bX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bX&aL != 0 {
		c = O
		k = ab
		goto a
	}
	if bX&2 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	s = ar + ab
	e = O - ar
	dc = *(*int32)(unsafe.Add(a, _consts[136]))
	if e != dc {
		goto P
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b6 = 3
	if b5&b6 != b6 {
		c = e
		k = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b5 & -2
	*(*int32)(unsafe.Add(a, _consts[138])) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s | 1
d:
	return l0
v:
	cz = Fn28044(m, l1)
	a = m.M
	return cz
w:
	*(*int32)(unsafe.Add(a, _consts[22])) = 48
	return 0
x:
	h = 16
	goto y
j:
	return a0
c:
	aY = Fn28044(m, l1)
	a = m.M
	if aY == 0 {
		goto Q
	}
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if cw&3 != 0 {
		goto R
	}
	cx = -8
S:
	cy = cx + cw&-8
	if uint32(cy) < uint32(l1) {
		goto T
	}
	aZ = l1
U:
	if aZ != 0 {
		goto V
	}
W:
	Fn28045(m, l0)
	a = m.M
	a0 = aY
	goto j
z:
	if uint32(h) < 256 {
		goto c
	}
	if uint32(y) <= uint32(h) {
		goto c
	}
	cA = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(y-h) <= uint32(cA<<1) {
		a0 = l0
		goto j
	}
	goto c
A:
	Q = y - h
	if uint32(Q) < 16 {
		a0 = l0
		goto j
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h | x&at | 2
	L = h + t
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = Q | 3
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = cB | at
	f = L + Q
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if a1&at != 0 {
		b = L
		j = Q
		goto b
	}
	if a1&2 == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	r = an + Q
	d = L - an
	cC = *(*int32)(unsafe.Add(a, _consts[136]))
	if d != cC {
		goto X
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = 3
	if a9&ba != ba {
		b = d
		j = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a9 & -2
	*(*int32)(unsafe.Add(a, _consts[138])) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r | 1
e:
	return l0
k:
	goto e
b:
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U&2 == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U & -2
	*(*int32)(unsafe.Add(a, uint32(b+j))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j | 1
	u = j
Z:
	if uint32(u) <= 255 {
		goto aa
	}
	if uint32(u) <= 16777215 {
		goto ab
	}
	N = 31
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	aE = N << 2
	bu = *(*int32)(unsafe.Add(a, _consts[140]))
	bv = int32(1) << (uint(N) % 32)
	if bu&bv == 0 {
		goto ad
	}
	if N != 31 {
		goto ae
	}
	bw = 0
af:
	cW = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137])))
	aF = u << (uint(bw) % 32)
	D = cW
ag:
	cX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if cX&-8 == u {
		goto ah
	}
	bx = D + int32(uint32(aF)>>29)&4
	by = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	if by != 0 {
		aF = aF << 1
		D = by
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bx+16))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	goto e
l:
	if R == 0 {
		b = d
		j = r
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = bb << 2
	cF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[137])))
	if cF == d {
		goto ai
	}
	cI = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if d == cI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = l
ak:
	if l == 0 {
		b = d
		j = r
		goto b
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = R
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aw != 0 {
		goto am
	}
an:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ax == 0 {
		b = d
		j = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+24)) = l
	b = d
	j = r
	goto b
ao:
	l = 0
	goto l
ap:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = z
	b = d
	j = r
	goto b
X:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(an) <= 255 {
		goto aq
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if d != z {
		goto ar
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if a3 != 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if a4 == 0 {
		goto ao
	}
	a5 = a4
	a6 = d + 16
at:
	S = a5
	T = a6
	A = S
	av = T
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if a7 != 0 {
		S = a7
		T = A + 20
		A = S
		av = T
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if a8 != 0 {
		S = a8
		T = A + 16
		A = S
		av = T
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	l = A
	goto l
aq:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z != au {
		goto ap
	}
	cD = 25714460
	cE = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = cE & base.I32_rotl(int32(-2), int32(uint32(an)>>3))
	b = d
	j = r
	goto b
ar:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a2
	l = z
	goto l
as:
	a5 = a3
	a6 = d + 20
	goto at
ai:
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[137]))) = l
	if l != 0 {
		goto al
	}
	cG = 25714464
	cH = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = cH & base.I32_rotl(int32(-2), bb)
	b = d
	j = r
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = l
	goto ak
am:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+24)) = l
	goto an
f:
	*(*int32)(unsafe.Add(a, uint32(b+V))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V | 1
	if b != bf {
		u = V
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = V
	goto e
m:
	if W == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bo = bn << 2
	cR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137])))
	if cR == f {
		goto au
	}
	cU = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if f == cU {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = n
aw:
	if n == 0 {
		goto f
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = W
	aA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aA != 0 {
		goto ay
	}
az:
	aB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if aB == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = n
	goto f
aA:
	n = 0
	goto m
Y:
	cJ = *(*int32)(unsafe.Add(a, _consts[135]))
	if cJ == f {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, _consts[136]))
	if bf == f {
		goto aC
	}
	V = U&-8 + j
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(U) <= 255 {
		goto aD
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if B != f {
		goto aE
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if bh != 0 {
		goto aF
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bi == 0 {
		goto aA
	}
	bj = bi
	bk = f + 16
aG:
	X = bj
	Y = bk
	C = X
	az = Y
s:
	bl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if bl != 0 {
		X = bl
		Y = C + 20
		C = X
		az = Y
		goto s
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if bm != 0 {
		X = bm
		Y = C + 16
		C = X
		az = Y
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	n = C
	goto m
aB:
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	cK = 25714472
	cL = *(*int32)(unsafe.Add(a, _consts[142]))
	bd = cL + j
	*(*int32)(unsafe.Add(a, _consts[142])) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd | 1
	cM = *(*int32)(unsafe.Add(a, _consts[136]))
	if b != cM {
		goto k
	}
	be = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = be
	*(*int32)(unsafe.Add(a, _consts[136])) = be
	goto e
aC:
	*(*int32)(unsafe.Add(a, _consts[136])) = b
	cN = 25714468
	cO = *(*int32)(unsafe.Add(a, _consts[138]))
	ao = cO + j
	*(*int32)(unsafe.Add(a, _consts[138])) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao | 1
	*(*int32)(unsafe.Add(a, uint32(b+ao))) = ao
	goto e
aD:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ay != B {
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = ay
		*(*int32)(unsafe.Add(a, uint32(ay)+12)) = B
		goto f
	}
	cP = 25714460
	cQ = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = cQ & base.I32_rotl(int32(-2), int32(uint32(U)>>3))
	goto f
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bg
	n = B
	goto m
aF:
	bj = bh
	bk = f + 20
	goto aG
au:
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[137]))) = n
	if n != 0 {
		goto ax
	}
	cS = 25714464
	cT = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = cT & base.I32_rotl(int32(-2), bn)
	goto f
av:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = n
	goto az
aa:
	aC = u & 248
	bp = aC + 25714500
	bq = *(*int32)(unsafe.Add(a, _consts[141]))
	br = int32(1) << (uint(int32(uint32(u)>>3)) % 32)
	if bq&br == 0 {
		goto aH
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143])))
	aD = cV
aI:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[143]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	goto e
aH:
	*(*int32)(unsafe.Add(a, _consts[141])) = int32(int64(br) | int64(bq))
	aD = bp
	goto aI
ab:
	bs = base.I32_clz(int32(uint32(u) >> 8))
	bt = 1
	N = int32(uint32(u)>>(uint(38-bs)%32))&bt | bs<<(uint(bt)%32) ^ 62
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[137]))) = b
	*(*int32)(unsafe.Add(a, _consts[140])) = int32(int64(bv) | int64(bu))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE + 25714764
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	goto e
ae:
	bw = 25 - int32(uint32(N)>>1)
	goto af
ah:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bz
	goto k
B:
	cZ = *(*int32)(unsafe.Add(a, _consts[142]))
	bA = cZ + y
	if uint32(bA) <= uint32(h) {
		goto c
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h | x&bB | 2
	bC = h + t
	*(*int32)(unsafe.Add(a, _consts[135])) = bC
	bD = bA - h
	*(*int32)(unsafe.Add(a, _consts[142])) = bD
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bD | bB
	return l0
C:
	c1 = *(*int32)(unsafe.Add(a, _consts[138]))
	Z = c1 + y
	if uint32(Z) < uint32(h) {
		goto c
	}
	ap = Z - h
	if 16 <= uint32(ap) {
		goto aJ
	}
	bG = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x&bG | Z | 2
	bH = Z + t
	c3 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = c3 | bG
	bI = 0
	bJ = bI
	bK = bI
aK:
	*(*int32)(unsafe.Add(a, _consts[136])) = bK
	*(*int32)(unsafe.Add(a, _consts[138])) = bJ
	return l0
aJ:
	bE = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = h | x&bE | 2
	bF = h + t
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = ap | bE
	aG = Z + t
	*(*int32)(unsafe.Add(a, uint32(aG))) = ap
	c2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = c2 & -2
	bJ = ap
	bK = bF
	goto aK
D:
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aH != E {
		*(*int32)(unsafe.Add(a, uint32(E)+8)) = aH
		*(*int32)(unsafe.Add(a, uint32(aH)+12)) = E
		goto h
	}
	c4 = 25714460
	c5 = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = c5 & base.I32_rotl(int32(-2), int32(uint32(aq)>>3))
	goto h
E:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bL
	o = E
	goto q
G:
	o = 0
	goto q
F:
	bO = bM
	bP = i + 20
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[137]))) = o
	if o != 0 {
		goto L
	}
	c7 = 25714464
	c8 = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = c8 & base.I32_rotl(int32(-2), bS)
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = o
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+24)) = o
	goto N
O:
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x&bU | aa | 2
	bV = t + aa
	da = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = da | bU
	return l0
i:
	goto d
a:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ai&2 == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ai & -2
	*(*int32)(unsafe.Add(a, uint32(c+k))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k | 1
	v = k
aM:
	if uint32(v) <= 255 {
		goto aN
	}
	if uint32(v) <= 16777215 {
		goto aO
	}
	P = 31
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	aW = P << 2
	cq = *(*int32)(unsafe.Add(a, _consts[140]))
	cr = int32(1) << (uint(P) % 32)
	if cq&cr == 0 {
		goto aQ
	}
	if P != 31 {
		goto aR
	}
	cs = 0
aS:
	dw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137])))
	aX = v << (uint(cs) % 32)
	K = dw
aT:
	dx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if dx&-8 == v {
		goto aU
	}
	ct = K + int32(uint32(aX)>>29)&4
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+16))
	if cu != 0 {
		aX = aX << 1
		K = cu
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ct+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	goto d
n:
	if af == 0 {
		c = e
		k = s
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b8 = b7 << 2
	df = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137])))
	if df == e {
		goto aV
	}
	di = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if e == di {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = p
aX:
	if p == 0 {
		c = e
		k = s
		goto a
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = af
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if aO != 0 {
		goto aZ
	}
a0:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if aP == 0 {
		c = e
		k = s
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+24)) = p
	c = e
	k = s
	goto a
a1:
	p = 0
	goto n
a2:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = G
	c = e
	k = s
	goto a
P:
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ar) <= 255 {
		goto a3
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if e != G {
		goto a4
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bZ != 0 {
		goto a5
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if b0 == 0 {
		goto a1
	}
	b1 = b0
	b2 = e + 16
a6:
	ag = b1
	ah = b2
	H = ag
	aN = ah
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if b3 != 0 {
		ag = b3
		ah = H + 20
		H = ag
		aN = ah
		goto t
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if b4 != 0 {
		ag = b4
		ah = H + 16
		H = ag
		aN = ah
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	p = H
	goto n
a3:
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G != aM {
		goto a2
	}
	dd = 25714460
	de = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = de & base.I32_rotl(int32(-2), int32(uint32(ar)>>3))
	c = e
	k = s
	goto a
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bY
	p = G
	goto n
a5:
	b1 = bZ
	b2 = e + 20
	goto a6
aV:
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137]))) = p
	if p != 0 {
		goto aY
	}
	dg = 25714464
	dh = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = dh & base.I32_rotl(int32(-2), b7)
	c = e
	k = s
	goto a
aW:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = p
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = p
	goto a0
g:
	*(*int32)(unsafe.Add(a, uint32(c+aj))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj | 1
	if c != cb {
		v = aj
		goto aM
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = aj
	goto d
o:
	if ak == 0 {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ck = cj << 2
	dr = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[137])))
	if dr == g {
		goto a7
	}
	du = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if g == du {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = q
a9:
	if q == 0 {
		goto g
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = ak
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aS != 0 {
		goto bb
	}
bc:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aT == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = q
	goto g
bd:
	q = 0
	goto o
aL:
	dj = *(*int32)(unsafe.Add(a, _consts[135]))
	if dj == g {
		goto be
	}
	cb = *(*int32)(unsafe.Add(a, _consts[136]))
	if cb == g {
		goto bf
	}
	aj = ai&-8 + k
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ai) <= 255 {
		goto bg
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if I != g {
		goto bh
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cd != 0 {
		goto bi
	}
	ce = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ce == 0 {
		goto bd
	}
	cf = ce
	cg = g + 16
bj:
	al = cf
	am = cg
	J = al
	aR = am
u:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if ch != 0 {
		al = ch
		am = J + 20
		J = al
		aR = am
		goto u
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if ci != 0 {
		al = ci
		am = J + 16
		J = al
		aR = am
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	q = J
	goto o
be:
	*(*int32)(unsafe.Add(a, _consts[135])) = c
	dk = 25714472
	dl = *(*int32)(unsafe.Add(a, _consts[142]))
	b9 = dl + k
	*(*int32)(unsafe.Add(a, _consts[142])) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b9 | 1
	dm = *(*int32)(unsafe.Add(a, _consts[136]))
	if c != dm {
		goto i
	}
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[138])) = ca
	*(*int32)(unsafe.Add(a, _consts[136])) = ca
	goto d
bf:
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	dn = 25714468
	do = *(*int32)(unsafe.Add(a, _consts[138]))
	as = do + k
	*(*int32)(unsafe.Add(a, _consts[138])) = as
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as | 1
	*(*int32)(unsafe.Add(a, uint32(c+as))) = as
	goto d
bg:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aQ != I {
		*(*int32)(unsafe.Add(a, uint32(I)+8)) = aQ
		*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = I
		goto g
	}
	dp = 25714460
	dq = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, _consts[141])) = dq & base.I32_rotl(int32(-2), int32(uint32(ai)>>3))
	goto g
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cc
	q = I
	goto o
bi:
	cf = cd
	cg = g + 20
	goto bj
a7:
	*(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[137]))) = q
	if q != 0 {
		goto ba
	}
	ds = 25714464
	dt = *(*int32)(unsafe.Add(a, _consts[140]))
	*(*int32)(unsafe.Add(a, _consts[140])) = dt & base.I32_rotl(int32(-2), cj)
	goto g
a8:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = q
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = q
	goto bc
aN:
	aU = v & 248
	cl = aU + 25714500
	cm = *(*int32)(unsafe.Add(a, _consts[141]))
	cn = int32(1) << (uint(int32(uint32(v)>>3)) % 32)
	if cm&cn == 0 {
		goto bk
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
	aV = dv
bl:
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aV
	goto d
bk:
	*(*int32)(unsafe.Add(a, _consts[141])) = int32(int64(cn) | int64(cm))
	aV = cl
	goto bl
aO:
	co = base.I32_clz(int32(uint32(v) >> 8))
	cp = 1
	P = int32(uint32(v)>>(uint(38-co)%32))&cp | co<<(uint(cp)%32) ^ 62
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[137]))) = c
	*(*int32)(unsafe.Add(a, _consts[140])) = int32(int64(cr) | int64(cq))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW + 25714764
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto d
aR:
	cs = 25 - int32(uint32(P)>>1)
	goto aS
aU:
	cv = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cv
	goto i
Q:
	return 0
R:
	cx = -4
	goto S
T:
	aZ = cy
	goto U
V:
	base.MemoryCopy(m, aY, l0, aZ)
	goto W
}
