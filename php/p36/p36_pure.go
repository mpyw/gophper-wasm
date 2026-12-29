//go:build !arm64 && !amd64

package p36

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p35"
	"unsafe"
)

func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dR, n, c, E, jm, ab, jn, b, jo, aE, dS, dT, aF, aG, dU, bS int32
	var bT, g, h, e, bU, dV, p, bV, bW, aH, o, aI, jp, jq, dW, d int32
	var f, aJ, bX, aK, dX, dY, dZ, jr, d0, js, jt, bY, ju, jv, d1, jw int32
	var aL, bZ, aM, d2, d3, d4, F, d5, jx, d6, d7, d8, b0, b1, jy, jz int32
	var jA, jB, b2, aN, aO, b3, b4, b5, b6, d9, jC, ea, jD, eb, b7, ec int32
	var ed, ee, ef, eg, b8, b9, aP, aQ, ca, cb, cc, cd, eh, jE, ei, jF int32
	var ej, ce, ek, el, em, en, eo, cf, cg, aR, aS, ch, ci, cj, ck, ep int32
	var jG, eq, jH, er, cl, es, et, eu, ev, ew, cm, cn, aT, aU, co, cp int32
	var cq, cr, ex, jI, ey, jJ, ez, cs, eA, eB, eC, eD, eE, ct, jK, jL int32
	var aV, eF, aW, eG, eH, w, eI, jM, eJ, jN, eK, cu, eL, cv, cw, jO int32
	var jP, jQ, G, H, eM, aX, eN, jR, eO, eP, eQ, eR, eS, eT, cx, jS int32
	var eU, eV, cy, eW, eX, eY, cz, ac, eZ, jT, jU, jV, ad, e0, aY, e1 int32
	var e2, e3, I, e4, jW, e5, e6, e7, cA, cB, jX, jY, jZ, j0, aZ, j1 int32
	var e8, e9, cC, ae, j2, a0, a1, fa, cD, cE, cF, cG, cH, fb, j3, fc int32
	var j4, fd, cI, fe, cJ, j5, a2, ff, j6, j7, j8, j9, af, fg, a3, fh int32
	var fi, fj, J, fk, ka, fl, fm, fn, a4, cK, kb, kc, kd, ke, kf, kg int32
	var ag, fo, a5, fp, fq, fr, s, fs, kh, ft, ki, fu, kj, fv, a6, fw int32
	var cL, cM, kk, kl, km, kn, ko, kp, kq, kr, fx, a7, fy, fz, fA, ks int32
	var fB, a8, fC, fD, fE, kt, fF, x, cN, ku, fG, fH, a9, cO, fI, kv int32
	var kw, kx, cP, fJ, ky, fK, ba, fL, fM, fN, K, fO, kz, fP, fQ, fR int32
	var bb, cQ, kA, kB, kC, kD, kE, fS, bc, fT, fU, fV, L, fW, kF, fX int32
	var fY, fZ, bd, cR, kG, kH, kI, kJ, kK, f0, be, f1, f2, f3, q, f4 int32
	var kL, f5, kM, f6, kN, f7, kO, f8, kP, f9, z, ga, cS, cT, kQ, kR int32
	var kS, gb, kT, kU, gc, bf, gd, ge, gf, y, gg, kV, gh, kW, gi, bg int32
	var gj, cU, cV, kX, kY, kZ, gk, k0, N, ah, gl, k1, k2, k3, bh, gm int32
	var k4, k5, gn, bi, gp, gq, k6, k7, k8, gr, k9, gs, la, ai, gt, bj int32
	var gu, gv, gw, t, gx, lb, gy, lc, gz, ld, gA, bk, gB, cW, cX, le int32
	var lf, lg, gC, lh, bl, gD, gE, gF, O, gG, li, gH, gI, gJ, cY, cZ int32
	var lj, lk, ll, bm, lm, ln, bn, gK, gL, gM, c0, gN, c1, lo, lp, lq int32
	var lr, bo, ls, lt, lu, lv, lw, lx, bp, ly, lz, gO, gP, lA, lB, P int32
	var gQ, lC, gR, gS, gT, c2, c3, lD, lE, lF, lG, Q, gU, lH, gV, gW int32
	var gX, c4, c5, lI, lJ, lK, lL, lM, lN, lO, gY, i, j, k, l, c6 int32
	var c7, c8, c9, da, gZ, g0, lP, db, g1, dc, g2, bq, br, g3, bs, bt int32
	var bu, lQ, lR, aj, lS, g4, g5, g6, g7, g8, lT, ak, R, S, T, g9 int32
	var bv, lU, dd, ha, hb, bw, hc, hd, lV, he, lW, A, B, U, lX, lY int32
	var lZ, l4, hf, hg, hh, de, l5, l6, df, dg, l7, dh, hi, hj, di, hk int32
	var l8, l9, ma, mb, hl, hm, dj, dk, mc, md, me int32
	var bx, hn, C, r, ho, mf, hp, mg, hq, al, mh, hr, dl, hs, ht, by int64
	var hu, hv, mi, am, mj, hw, dm, hx, hy, an, hz, hA, mk, hB, ml, ao int64
	var hC, hD, dn, hE, hF, hG, bz, do, hH, hI, hJ, ap, mm, hK, dp, hL int64
	var hM, bA, hN, hO, mn, bB, mo, dq, hP, hQ, aq, hR, hS, mp, hT, hU int64
	var mq, bC, dr, hV, ar, as, hW, ds, hX, hY, hZ, h0, bD, dt, du, h1 int64
	var h2, dv, at, h3, dw, h4, h5, h6, dx, u, dy, v, mr, ms, dz, mt int64
	var mu, h7, mv, au, h8, D, dA, mw, mx, my, V, h9, ia, ib, dB, W int64
	var bE, ic, id, ie, av, bF, bG, ig, ih, aw, ii, ij, dC, bH, ik, il int64
	var ax, ay, X, az, dD, im, in, io, bI, ip, iq, ir, is, dE, it, iu int64
	var aA, mz, mA, iv, mB, dF, iw, mC, mD, ix, iy, iz, iA, iB, iC, mE int64
	var iD, iE, mF, iF, Y, iG, iH, iI, mG, aB, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, mH, iR, bJ, mI, mJ, mK, mL, mM, mN, mO, iS, mP, mQ, mR int64
	var iT, dG, mS, mT, mU, mV, mW, mX, mY, iU, bK, iV, mZ, m0, m1, m2 int64
	var m3, m4, m5, m6, m7, Z, bL, bM, iW, aC, m8, dH, iX, iY, dI, iZ int64
	var dJ, bN, i0, i1, aa, m9, i2, i3, dK, dL, bO, i4, dM, i5, i6, i7 int64
	var aD, na, i8, i9, bP, dN, bQ, ja, jb, jc, jd, je, dO, jf, jg, jh int64
	var ji, jj, jk, jl, bR, dP, dQ, nb, nc, nd int64
	var ne, nf float64
	dR = 0
	bx = 0
	n = m.G0
	c = n + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bx
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dR
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	jm = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	ab = Fn9463(m)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	hn = 0
	*(*int64)(unsafe.Add(a, uint32(ab))) = hn
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = hn
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	b = Fn324(m)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 0
	C = -9999999
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	aE = -9999999
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l3
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dS != 0 {
		goto ak
	}
	aj = -9999999
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if lS == 0 {
		A = aj
		B = aj
		U = aE
		goto i
	}
	g4 = l0
	g5 = l1
	g6 = aj
	g7 = aj
	g8 = aj
al:
	Fn309(m, n+-56, 538, 8998639, l1, g5)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	ak = g4
	R = g6
	S = g8
	T = g7
j:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if g9 == 0 {
		A = R
		B = S
		U = T
		goto i
	}
	bv = b + 24
	lU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dd = ak
	ha = g9
am:
	if E == 0 {
		goto k
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if hb == 0 {
		goto k
	}
	bw = E + 4
	hc = hb
an:
	if ha&255 != hc&255 {
		goto ao
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bw)))
	switch lV {
	case 0:
		goto d
	default:
	case 23:
		goto ap
	case 24:
		goto aq
	}
k:
	Fn309(m, c+8, 539, 8494472, l1, lU)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	A = R
	B = S
	U = T
i:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+32))
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if mZ == -9999999 {
		goto ar
	}
as:
	if iV == -9999999 {
		goto at
	}
au:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if m2 == -9999999 {
		goto av
	}
aw:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if m3 != -9999999 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
t:
	m4 = *(*int64)(unsafe.Add(a, uint32(b)))
	if m4 != -9999999 {
		goto ax
	}
ay:
	if U == -9999999 {
		goto u
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(b)))
	if m5 != -9999999 {
		goto v
	}
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if m6 != -9999999 {
		goto v
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if m7 == -9999999 {
		goto az
	}
v:
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn309(m, c+8, 549, 8896646, l1, lZ)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
az:
	if A == -9999999 {
		goto aA
	}
	hf = A
aB:
	if B == -9999999 {
		goto aC
	}
	hg = B
aD:
	Z = base.I64_extend_i32_s(U)
	bL = base.I64_rem_s(Z, int64(100))
	bM = base.I64_rem_s(Z, int64(400))
	iW = Z & 3
	if iW == 0 {
		goto aE
	}
aF:
	de = 9367408
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aC = 7
	m8 = int64(*(*int32)(unsafe.Add(a, uint32(de)+4)))
	dH = 63
	iX = bL>>(uint(dH)%64)&100 + bL
	l5 = base.I32_div_u_s(base.I32_wrap_i64(bM>>(uint(dH)%64)&400+bM)&65535, int32(100))
	iY = base.I64_rem_s(m8+(iX+int64(uint64(iX)>>2)-base.I64_extend_i32_u(l5<<1))+aC, aC)
	dI = iY>>(uint(dH)%64)&aC + iY
	if 4 < dI {
		goto aG
	}
	iZ = dI
aH:
	dJ = base.I64_extend_i32_s(hf)*aC + base.I64_extend_i32_s(hg) - iZ - 6
	bN = 0
	if dJ <= bN {
		goto aI
	}
	dg = base.B2i32(iW == bN) & (base.B2i32(bM == bN) | base.B2i32(bL != bN))
	bO = dJ
	i4 = Z
aJ:
	if dg != 0 {
		goto aK
	}
	dM = 365
aL:
	if uint64(dM) < uint64(bO) {
		goto aM
	}
	hi = dg
	bQ = bO
aN:
	ja = 1
	if 32 <= bQ {
		goto aO
	}
	jg = ja
	jh = bQ
aP:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = jg
	*(*int64)(unsafe.Add(a, uint32(b+16))) = jh
x:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ji == -9999999 {
		goto e
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if jj == -9999999 {
		goto e
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if jk == -9999999 {
		goto e
	}
	jl = 60
	if base.B2i32(uint64(ji) < 24)&base.B2i32(uint64(jj) < uint64(jl))&base.B2i32(uint64(jk) < uint64(jl)) != 0 {
		goto e
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn310(m, c+8, 258, 8892246, l1, ma)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
e:
	bR = *(*int64)(unsafe.Add(a, uint32(b)))
	if bR == -9999999 {
		goto f
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if dP == -9999999 {
		goto f
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if dQ == -9999999 {
		goto f
	}
	hl = 0
	if uint64(dP-13) < 18446744073709551604 {
		dk = hl
		goto y
	}
	if dQ <= 0 {
		dk = hl
		goto y
	}
	if bR&3 == 0 {
		goto aQ
	}
aR:
	dj = 9367280
z:
	nd = int64(*(*int32)(unsafe.Add(a, uint32(dj+base.I32_wrap_i64(dP)<<2))))
	dk = base.B2i32(dQ <= nd)
y:
	if dk != 0 {
		goto f
	}
	mc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn310(m, c+8, 259, 8892218, l1, mc)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
f:
	if l2 != 0 {
		goto aS
	}
	Fn334(m, ab)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
aT:
	m.G0 = c - -64
	return b
a:
	return 0
ak:
	dT = E + 4
	aF = b + 24
	aG = jm & 255
	dU = -9999999
	bS = l0
	bT = dR
	g = dU
	h = dU
	e = aE
	bU = dS
aU:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	p = dV
	bV = 0
	bW = bU
	aH = bS
aV:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if o == 0 {
		goto aW
	}
	if aG == 0 {
		goto aX
	}
	aI = bW & 255
	jp = base.B2i32(aI == aG)
	if (bV|jp)&1 != 0 {
		goto aY
	}
aZ:
	if o != aI {
		goto a0
	}
a1:
	dW = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dW
	db = dW
	g1 = 0
a2:
	dc = aH + 1
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if g2 != 0 {
		p = db
		bV = g1
		bW = g2
		aH = dc
		goto aV
	}
	bq = dc
	br = db
	g3 = bT
	bs = g
	bt = h
	bu = e
a3:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if lQ == 0 {
		ak = bq
		R = bs
		S = bt
		T = bu
		goto j
	}
	if g3&1 == 0 {
		goto a4
	}
	Fn310(m, n+-56, 282, 8998639, l1, br)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ak = bq
	R = bs
	S = bt
	T = bu
	goto j
aW:
	ak = aH
	R = g
	S = h
	T = e
	goto j
A:
	if E == 0 {
		goto l
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bX == 0 {
		goto l
	}
	r = base.I64_extend_i32_u(o)
	aK = dT
	dX = bX
a5:
	dY = 255
	if dX&dY != aJ&dY {
		goto a6
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aK)))
	switch jr {
	case 0:
		c6 = 1
		c7 = f
		c8 = g
		c9 = h
		da = e
		goto a7
	case 1:
		goto a8
	case 2, 3:
		goto a9
	case 4:
		goto ba
	default:
	case 6:
		goto bb
	case 7:
		goto bc
	case 9:
		goto bd
	case 10:
		goto be
	case 11, 12:
		goto bf
	case 13, 14:
		goto bg
	case 16:
		goto bh
	case 17:
		goto bi
	case 18:
		goto bj
	case 19:
		goto bk
	case 20, 21:
		goto bl
	case 22:
		goto bm
	case 23:
		goto bn
	case 24:
		goto bo
	case 25:
		goto bp
	case 26:
		goto bq
	case 27:
		goto br
	case 28, 29:
		goto bs
	case 30, 31:
		goto bt
	case 32:
		goto bu
	case 33:
		goto bv
	case 34:
		goto bw
	case 36:
		goto bx
	case 37:
		goto by
	case 38:
		goto bz
	case 39:
		goto bA
	case 40:
		goto bB
	}
l:
	if o != aJ&255 {
		goto bC
	}
	gY = p
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gY + 1
	i = f
	j = g
	k = h
	l = e
b:
	c6 = bT
	c7 = i
	c8 = j
	c9 = k
	da = l
a7:
	gZ = c7 + 1
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+1)))
	if g0 != 0 {
		bS = gZ
		bT = c6
		g = c8
		h = c9
		e = da
		bU = g0
		goto aU
	}
	lP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bq = gZ
	br = lP
	g3 = c6
	bs = c8
	bt = c9
	bu = da
	goto a3
aX:
	d = dV
	f = bS
	aJ = bU
	goto A
B:
	d = p
	f = aH
	aJ = bW
	goto A
bE:
	if aI == aG {
		db = p
		g1 = 1
		goto a2
	}
	goto B
aY:
	if bV&1 == 0 {
		goto bE
	}
	if aI != aG {
		goto B
	}
	goto aZ
a0:
	Fn309(m, n+-56, 548, 8881252, l1, p)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto a1
a6:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aK+4))))
	if dZ != 0 {
		aK = aK + 8
		dX = dZ
		goto a5
	}
	goto l
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
C:
	Fn309(m, n+-56, 527, 8882818, l1, d)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
D:
	gU = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gU
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if uint32((lH-48)&255) < 10 {
		goto bG
	}
	gW = gU
bH:
	gX = 1
	c4 = gW - Q
	c5 = Fn9498(m, gX, c4+gX)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	if c4 != 0 {
		goto bI
	}
bJ:
	dG = Fn28005(m, c5)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	Fn9443(m, c5)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	if dG == -9999999 {
		goto C
	}
	if dG < 13 {
		goto bF
	}
	Fn309(m, n+-56, 528, 9196073, l1, d)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bK:
	Q = fA - 1
	goto D
E:
	Fn309(m, n+-56, 527, 8882818, l1, d)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
F:
	gQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gQ
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if uint32((lC-48)&255) < 10 {
		goto bL
	}
	gS = gQ
bM:
	gT = 1
	c2 = gS - P
	c3 = Fn9498(m, gT, c2+gT)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	if c2 != 0 {
		goto bN
	}
bO:
	iT = Fn28005(m, c3)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	Fn9443(m, c3)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iT
	if iT == -9999999 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
bP:
	P = fE - 1
	goto F
bv:
	switch o - 43 {
	case 0, 2:
		goto bQ
	default:
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -9999999
	Fn309(m, n+-56, 547, 8542191, l1, d)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bu:
	lu = Fn291(m, n+-4, b+68, b, n+-60, l3)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lu
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if lw != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
ba:
	if uint32((o-58)&255) <= 245 {
		goto bT
	}
	c0 = d
bU:
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c0 + gN
	c1 = Fn9498(m, gN, 2)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(lp)
	mR = Fn28005(m, c1)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	Fn9443(m, c1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	bo = base.I32_wrap_i64(mR)
	if bo != -9999999 {
		goto bV
	}
bW:
	Fn309(m, n+-56, 544, 8883167, l1, d)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	i = f
	j = g
	k = -9999999
	l = e
	goto b
bw:
	if uint32((o-58)&255) <= 245 {
		goto bX
	}
	O = d
bY:
	gG = O + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gG
	li = int32(*(*uint8)(unsafe.Add(a, uint32(O)+1)))
	if uint32((li-48)&255) < 10 {
		goto bZ
	}
	gI = gG
b0:
	gJ = 1
	cY = gI - O
	cZ = Fn9498(m, gJ, cY+gJ)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	if cY != 0 {
		goto b1
	}
b2:
	mQ = Fn28005(m, cZ)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	Fn9443(m, cZ)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	bm = base.I32_wrap_i64(mQ)
	if bm != -9999999 {
		goto b3
	}
b4:
	Fn309(m, n+-56, 542, 8883213, l1, d)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	i = f
	j = -9999999
	k = h
	l = e
	goto b
bB:
	if uint32((o-58)&255) <= 245 {
		goto b5
	}
	t = d
b6:
	gx = t + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gx
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if 9 < uint32((lb-48)&255) {
		bk = gx
		goto m
	}
	gy = t + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gy
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if 9 < uint32((lc-48)&255) {
		bk = gy
		goto m
	}
	gz = t + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gz
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if 9 < uint32((ld-48)&255) {
		bk = gz
		goto m
	}
	gA = t + 4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gA
	bk = gA
m:
	gB = 1
	cW = bk - t
	cX = Fn9498(m, gB, cW+gB)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	if cW != 0 {
		goto b7
	}
b8:
	mP = Fn28005(m, cX)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	Fn9443(m, cX)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	gC = base.I32_wrap_i64(mP)
	if gC != -9999999 {
		goto b9
	}
ca:
	Fn309(m, n+-56, 541, 8883055, l1, d)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = -9999999
	goto b
br:
	ai = d + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ai
	gt = ai + 1
	iS = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if 63 < uint64(iS) {
		ai = gt
		goto G
	}
	if int64(1)<<(uint(iS)%64)&1152903916715770369 == 0 {
		ai = gt
		goto G
	}
	i = f
	j = g
	k = h
	l = e
	goto b
be:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gr == 0 {
		goto cb
	}
	gs = f + 1
	if gr != o {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + 1
	i = gs
	j = g
	k = h
	l = e
	goto b
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + 1
	i = f
	j = g
	k = h
	l = e
	goto b
bo:
	mI = *(*int64)(unsafe.Add(a, uint32(b)))
	if mI == -9999999 {
		goto cd
	}
ce:
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if mJ == -9999999 {
		goto cf
	}
cg:
	mK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if mK == -9999999 {
		goto ch
	}
ci:
	mL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if mL == -9999999 {
		goto cj
	}
ck:
	mM = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if mM == -9999999 {
		goto cl
	}
cm:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if mN == -9999999 {
		goto cn
	}
co:
	mO = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if mO != -9999999 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	i = f
	j = g
	k = h
	l = e
	goto b
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	*(*int64)(unsafe.Add(a, uint32(b))) = 1970
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(aF))) = bJ
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = bJ
	i = f
	j = g
	k = h
	l = e
	goto b
bq:
	if aJ&255 != o {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + 1
	i = f
	j = g
	k = h
	l = e
	goto b
a8:
	bi = dT
	gp = bX
cq:
	if o != gp&255 {
		goto cr
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if k6 == 26 {
		goto cs
	}
ct:
	Fn309(m, n+-56, 534, 8883544, l1, d)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bd:
	if uint32(o) <= 63 {
		goto cu
	}
cv:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
cw:
	mH = Fn296(m, n+-56, n+-4, 24)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gn
	Fn346(m, b)
	a = m.M
	i = f
	j = g
	k = h
	l = e
	goto b
bx:
	N = d
cx:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if uint32(ah) <= 193 {
		goto cy
	}
	if ah != 194 {
		goto cz
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if k3 != 160 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	bh = 2
n:
	gm = bh + N
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gm
	N = gm
	goto cx
bj:
	if uint32(o) <= 63 {
		goto cA
	}
cB:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
cC:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((gc-58)&255) <= 245 {
		goto cD
	}
	y = d
cE:
	gg = y + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gg
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if 9 < uint32((kV-48)&255) {
		bg = gg
		goto H
	}
	gh = y + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gh
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if 9 < uint32((kW-48)&255) {
		bg = gh
		goto H
	}
	gi = y + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gi
	bg = gi
H:
	gj = 1
	cU = bg - y
	cV = Fn9498(m, gj, cU+gj)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	if cU != 0 {
		goto cF
	}
cG:
	iQ = Fn28005(m, cV)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	Fn9443(m, cV)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if iQ == -9999999 {
		goto I
	}
	gk = bg - d
	if 0 < gk {
		goto cH
	}
I:
	Fn309(m, n+-56, 540, 8883461, l1, d)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bi:
	if uint32(o) <= 63 {
		goto cI
	}
cJ:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
cK:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((f0-58)&255) <= 245 {
		goto cL
	}
	q = d
cM:
	f4 = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f4
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if 9 < uint32((kL-48)&255) {
		z = f4
		goto c
	}
	f5 = q + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f5
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	if 9 < uint32((kM-48)&255) {
		z = f5
		goto c
	}
	f6 = q + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f6
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	if 9 < uint32((kN-48)&255) {
		z = f6
		goto c
	}
	f7 = q + 4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f7
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if 9 < uint32((kO-48)&255) {
		z = f7
		goto c
	}
	f8 = q + 5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f8
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if 9 < uint32((kP-48)&255) {
		z = f8
		goto c
	}
	f9 = q + 6
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = f9
	z = f9
c:
	ga = 1
	cS = z - q
	cT = Fn9498(m, ga, cS+ga)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if cS != 0 {
		goto cN
	}
cO:
	iP = Fn28005(m, cT)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	Fn9443(m, cT)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if iP == -9999999 {
		goto J
	}
	gb = z - d
	if 0 < gb {
		goto cP
	}
J:
	Fn309(m, n+-56, 533, 8883418, l1, d)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bp:
	if uint32(o) <= 63 {
		goto cQ
	}
cR:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
cS:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((fS-58)&255) <= 245 {
		goto cT
	}
	L = d
cU:
	fW = L + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fW
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if uint32((kF-48)&255) < 10 {
		goto cV
	}
	fY = fW
cW:
	fZ = 1
	bd = fY - L
	cR = Fn9498(m, fZ, bd+fZ)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	if bd != 0 {
		goto cX
	}
cY:
	iO = Fn28005(m, cR)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	Fn9443(m, cR)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	if bd != 2 {
		goto K
	}
	if iO != -9999999 {
		goto cZ
	}
K:
	Fn309(m, n+-56, 532, 8883506, l1, d)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bk:
	if uint32(o) <= 63 {
		goto c0
	}
c1:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
c2:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((fK-58)&255) <= 245 {
		goto c3
	}
	K = d
c4:
	fO = K + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fO
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if uint32((kz-48)&255) < 10 {
		goto c5
	}
	fQ = fO
c6:
	fR = 1
	bb = fQ - K
	cQ = Fn9498(m, fR, bb+fR)
	a = m.M
	kA = m.ExcPending
	if kA != 0 {
		goto a
	}
	if bb != 0 {
		goto c7
	}
c8:
	iN = Fn28005(m, cQ)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	Fn9443(m, cQ)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	if bb != 2 {
		goto L
	}
	if iN != -9999999 {
		goto c9
	}
L:
	Fn309(m, n+-56, 531, 8883325, l1, d)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bh:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if iI == -9999999 {
		goto da
	}
	aB = iI
db:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if fF == 0 {
		goto g
	}
	x = d + 3
	cN = fF
dc:
	ku = Fn28008(m, 8631930, base.I32_extend8_s(cN), 5)
	a = m.M
	if ku == 0 {
		goto dd
	}
	if (cN|32)&255 == 97 {
		goto de
	}
	iK = 12
	if aB != iK {
		goto df
	}
	iL = 0
dg:
	iM = iL
dh:
	a9 = x - 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a9
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cO == 109 {
		cP = a9
		goto o
	}
	if cO == 77 {
		cP = a9
		goto o
	}
	if cO != 46 {
		goto g
	}
	fI = x - 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fI
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	if kv|32 != 109 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if kw == 46 {
		cP = x
		goto o
	}
g:
	Fn309(m, n+-56, 530, 8883096, l1, d)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bg:
	if uint32(o) <= 63 {
		goto di
	}
dj:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
dk:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 245 < uint32((fB-58)&255) {
		P = d
		goto F
	}
	a8 = d + 1
	fC = fB
dl:
	if fC&255 != 0 {
		goto dm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -9999999
	goto E
bf:
	if uint32(o) <= 63 {
		goto dn
	}
do:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
dp:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 245 < uint32((fx-58)&255) {
		Q = d
		goto D
	}
	a7 = d + 1
	fy = fx
dq:
	if fy&255 != 0 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -9999999
	goto C
bA:
	if uint32(o) <= 63 {
		goto ds
	}
dt:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
du:
	iH = Fn296(m, n+-56, n+-4, 19)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = iH
	if iH == -9999999 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
bz:
	if uint32(o) <= 63 {
		goto dw
	}
dx:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	kg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ag = kg
dy:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 245 < uint32((fo-58)&255) {
		s = ag
		goto M
	}
	if fo&255 != 0 {
		goto dz
	}
	fr = ag
dA:
	*(*int64)(unsafe.Add(a, uint32(b))) = -9999999
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fr
dB:
	Fn309(m, n+-56, 526, 8882940, l1, d)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
by:
	if uint32(o) <= 63 {
		goto dC
	}
dD:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = j9
dE:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if 245 < uint32((fg-58)&255) {
		J = af
		goto N
	}
	if fg&255 != 0 {
		goto dF
	}
	fj = af
dG:
	*(*int64)(unsafe.Add(a, uint32(b))) = -9999999
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fj
dH:
	Fn309(m, n+-56, 525, 8882977, l1, d)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bt:
	if uint32((o&223-65)&255) <= 25 {
		goto dI
	}
	e9 = d
dJ:
	cC = e9 - d
	ae = Fn9498(m, 1, cC+1)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	if cC != 0 {
		goto dK
	}
dL:
	a0 = 9387096
	a1 = 8688917
	fa = 0
dM:
	cD = Fn28022(m, ae)
	a = m.M
	cE = Fn28022(m, a1)
	a = m.M
	if ae == a1 {
		goto dN
	}
	if uint32(cD) < uint32(cE) {
		goto dO
	}
	cF = cE
dP:
	if cF == 0 {
		goto O
	}
	cG = ae
	cH = a1
	fb = cF
dQ:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(j3)+uint32(_consts[2]))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(j4)+uint32(_consts[2]))))
	if fc == fd {
		goto dR
	}
	cJ = fc - fd
P:
	if cJ == 0 {
		goto dS
	}
	a2 = fa
dT:
	ff = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if ff != 0 {
		a0 = a0 + 12
		a1 = ff
		fa = a2
		goto dM
	}
	Fn9443(m, ae)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	if a2 == 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_s(a2)
	i = f
	j = g
	k = h
	l = e
	goto b
bl:
	if uint32(o) <= 63 {
		goto dV
	}
dW:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ad = jV
dX:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 245 < uint32((e0-58)&255) {
		I = ad
		goto Q
	}
	if e0&255 != 0 {
		goto dY
	}
	e3 = ad
dZ:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e3
d0:
	Fn309(m, n+-56, 523, 8883253, l1, d)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bb:
	if uint32(o) <= 63 {
		goto d1
	}
d2:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
d3:
	mf = *(*int64)(unsafe.Add(a, uint32(b)))
	if mf == -9999999 {
		goto d4
	}
d5:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if 245 < uint32((eF-58)&255) {
		w = aV
		goto R
	}
	if eF&255 == 0 {
		eZ = aV
		goto d6
	}
	aW = aV + 1
d7:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if 246 <= uint32((eG-58)&255) {
		w = aW
		goto R
	}
	eH = aW + 1
	if eG&255 != 0 {
		aW = eH
		goto d7
	}
	eZ = eH - 1
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eZ
d8:
	Fn309(m, n+-56, 522, 8882895, l1, d)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bc:
	if uint32(o-9) < 5 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	if o == 32 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	b2 = 8886041
	aN = Fn28022(m, d)
	a = m.M
	aO = Fn28022(m, b2)
	a = m.M
	if d == b2 {
		goto d9
	}
	if uint32(aN) < uint32(aO) {
		goto ea
	}
	b3 = aO
eb:
	if 2 < uint32(b3) {
		goto ec
	}
	b4 = b3
ed:
	if b4 == 0 {
		goto S
	}
	b5 = d
	b6 = b2
	d9 = b4
ee:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(jC)+uint32(_consts[2]))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(jD)+uint32(_consts[2]))))
	if ea == eb {
		goto ef
	}
	b8 = ea - eb
T:
	if b8 == 0 {
		goto p
	}
	b9 = 8879439
	aP = Fn28022(m, p)
	a = m.M
	aQ = Fn28022(m, b9)
	a = m.M
	if p == b9 {
		goto eg
	}
	if uint32(aP) < uint32(aQ) {
		goto eh
	}
	ca = aQ
ei:
	if 2 < uint32(ca) {
		goto ej
	}
	cb = ca
ek:
	if cb == 0 {
		goto U
	}
	cc = p
	cd = b9
	eh = cb
el:
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(jE)+uint32(_consts[2]))))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(jF)+uint32(_consts[2]))))
	if ei == ej {
		goto em
	}
	cf = ei - ej
V:
	if cf == 0 {
		goto p
	}
	cg = 8446383
	aR = Fn28022(m, p)
	a = m.M
	aS = Fn28022(m, cg)
	a = m.M
	if p == cg {
		goto en
	}
	if uint32(aR) < uint32(aS) {
		goto eo
	}
	ch = aS
ep:
	if 2 < uint32(ch) {
		goto eq
	}
	ci = ch
er:
	if ci == 0 {
		goto W
	}
	cj = p
	ck = cg
	ep = ci
es:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(jG)+uint32(_consts[2]))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[2]))))
	if eq == er {
		goto et
	}
	cm = eq - er
X:
	if cm == 0 {
		goto p
	}
	cn = 8739670
	aT = Fn28022(m, p)
	a = m.M
	aU = Fn28022(m, cn)
	a = m.M
	if p == cn {
		goto eu
	}
	if uint32(aT) < uint32(aU) {
		goto ev
	}
	co = aU
ew:
	if 2 < uint32(co) {
		goto ex
	}
	cp = co
ey:
	if cp == 0 {
		goto Y
	}
	cq = p
	cr = cn
	ex = cp
ez:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[2]))))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+uint32(_consts[2]))))
	if ey == ez {
		goto eA
	}
	ct = ey - ez
Z:
	if ct != 0 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p + 2
	i = f
	j = g
	k = h
	l = e
	goto b
a9:
	if uint32(o) <= 63 {
		goto eB
	}
eC:
	Fn309(m, n+-56, 519, 9223870, l1, d)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	aL = d1
	bZ = jw
eD:
	if 245 < uint32((bZ-58)&255) {
		F = aL
		goto aa
	}
	if bZ&255 != 0 {
		goto eE
	}
	d4 = aL
eF:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -9999999
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d4
eG:
	Fn309(m, n+-56, 521, 8882693, l1, d)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
bs:
	d0 = Fn307(m, n+-4)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if d0 != 0 {
		bY = 1
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = bY
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = bY
		*(*int32)(unsafe.Add(a, uint32(b)+132)) = bY
		ju = *(*int32)(unsafe.Add(a, uint32(d0)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = ju
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	Fn309(m, n+-56, 520, 8882728, l1, d)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
eB:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		aL = p
		bZ = o
		goto eD
	}
	goto eC
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
aa:
	d5 = F + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if uint32((jx-48)&255) < 10 {
		goto eI
	}
	d7 = d5
eJ:
	d8 = 1
	b0 = d7 - F
	b1 = Fn9498(m, d8, b0+d8)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if b0 != 0 {
		goto eK
	}
eL:
	ho = Fn28005(m, b1)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn9443(m, b1)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ho
	if ho != -9999999 {
		goto eH
	}
	goto eG
eE:
	aM = aL + 1
eM:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if 246 <= uint32((d2-58)&255) {
		F = aM
		goto aa
	}
	d3 = aM + 1
	if d2&255 != 0 {
		aM = d3
		goto eM
	}
	d4 = d3 - 1
	goto eF
eI:
	d6 = F + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d6
	d7 = d6
	goto eJ
eK:
	base.MemoryCopy(m, b1, F, b0)
	goto eL
d9:
	b8 = 0
	goto T
S:
	ed = 2
	if uint32(ed) < uint32(aN) {
		goto eN
	}
	ee = aN
eO:
	ef = 2
	if uint32(ef) < uint32(aO) {
		goto eP
	}
	eg = aO
eQ:
	b8 = ee - eg
	goto T
ea:
	b3 = aN
	goto eb
ec:
	b4 = 2
	goto ed
ef:
	b7 = 1
	ec = d9 - b7
	if ec != 0 {
		b5 = b5 + b7
		b6 = b6 + b7
		d9 = ec
		goto ee
	}
	goto S
eN:
	ee = ed
	goto eO
eP:
	eg = ef
	goto eQ
eg:
	cf = 0
	goto V
U:
	el = 2
	if uint32(el) < uint32(aP) {
		goto eR
	}
	em = aP
eS:
	en = 2
	if uint32(en) < uint32(aQ) {
		goto eT
	}
	eo = aQ
eU:
	cf = em - eo
	goto V
eh:
	ca = aP
	goto ei
ej:
	cb = 2
	goto ek
em:
	ce = 1
	ek = eh - ce
	if ek != 0 {
		cc = cc + ce
		cd = cd + ce
		eh = ek
		goto el
	}
	goto U
eR:
	em = el
	goto eS
eT:
	eo = en
	goto eU
en:
	cm = 0
	goto X
W:
	et = 2
	if uint32(et) < uint32(aR) {
		goto eV
	}
	eu = aR
eW:
	ev = 2
	if uint32(ev) < uint32(aS) {
		goto eX
	}
	ew = aS
eY:
	cm = eu - ew
	goto X
eo:
	ch = aR
	goto ep
eq:
	ci = 2
	goto er
et:
	cl = 1
	es = ep - cl
	if es != 0 {
		cj = cj + cl
		ck = ck + cl
		ep = es
		goto es
	}
	goto W
eV:
	eu = et
	goto eW
eX:
	ew = ev
	goto eY
eu:
	ct = 0
	goto Z
Y:
	eB = 2
	if uint32(eB) < uint32(aT) {
		goto eZ
	}
	eC = aT
e0:
	eD = 2
	if uint32(eD) < uint32(aU) {
		goto e1
	}
	eE = aU
e2:
	ct = eC - eE
	goto Z
ev:
	co = aT
	goto ew
ex:
	cp = 2
	goto ey
eA:
	cs = 1
	eA = ex - cs
	if eA != 0 {
		cq = cq + cs
		cr = cr + cs
		ex = eA
		goto ez
	}
	goto Y
eZ:
	eC = eB
	goto e0
e1:
	eE = eD
	goto e2
d1:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto d3
	}
	goto d2
d4:
	Fn309(m, n+-56, 529, 8882182, l1, d)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto d5
R:
	eI = w + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eI
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if 9 < uint32((jM-48)&255) {
		cu = eI
		goto ab
	}
	eJ = w + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eJ
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	if 9 < uint32((jN-48)&255) {
		cu = eJ
		goto ab
	}
	eK = w + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eK
	cu = eK
ab:
	eL = 1
	cv = cu - w
	cw = Fn9498(m, eL, cv+eL)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if cv != 0 {
		goto e3
	}
e4:
	hp = Fn28005(m, cw)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	Fn9443(m, cw)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	if hp == -9999999 {
		goto d8
	}
	mg = *(*int64)(unsafe.Add(a, uint32(b)))
	if mg == -9999999 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	hq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hp + hq
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if al == -9999999 {
		goto ac
	}
	if al < 0 {
		goto e5
	}
	by = al
e6:
	if by < 1000000 {
		goto ac
	}
	hu = 1000000
	hv = base.I64_div_u_s(by, hu)
	mi = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hv + mi
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = by - hv*hu
ac:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if am == -9999999 {
		goto q
	}
	if am < 0 {
		goto e7
	}
	an = am
e8:
	if 60 <= an {
		goto e9
	}
	if an == -9999999 {
		goto q
	}
	ml = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ao = ml
fa:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if ao < 0 {
		goto fb
	}
	bz = ao
	do = hC
fc:
	if 60 <= bz {
		goto fd
	}
	ap = do
fe:
	if ap < 0 {
		goto ff
	}
	bA = ap
fg:
	if bA < 24 {
		goto q
	}
	hN = 24
	hO = base.I64_div_u_s(bA, hN)
	mn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hO + mn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA - hO*hN
q:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bB <= 0 {
		goto fh
	}
	aq = bB
fi:
	if 13 <= aq {
		goto fj
	}
	mq = *(*int64)(unsafe.Add(a, uint32(b)))
	bC = aq
	dr = mq
fk:
	G = b + 8
	H = b + 16
	hV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(dr == 1970)&base.B2i32(bC == 1) == 0 {
		goto fl
	}
	is = hV - 1
	dE = is + 719468
	if dE < 0 {
		goto fm
	}
	it = dE
fn:
	iu = base.I64_div_s(it, int64(146097))
	aA = iu*-146097 + dE
	mz = base.I64_div_u_s(aA, int64(36524))
	mA = base.I64_div_u_s(aA, int64(146096))
	iv = 1460
	mB = base.I64_div_u_s(aA, iv)
	dF = mz + aA - (mA + mB)
	iw = base.I64_div_u_s(dF, int64(365))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw + iu*400
	mC = base.I64_div_u_s(dF, iv)
	mD = base.I64_div_u_s(dF, int64(36500))
	ix = aA - mC + mD + iw*-365
	iy = 5
	iz = 2
	iA = ix*iy + iz
	iB = 153
	iC = base.I64_div_u_s(iA, iB)
	mE = base.I64_div_u_s(iC*iB+iz, iy)
	*(*int64)(unsafe.Add(a, uint32(H))) = ix - mE + 1
	if uint64(iA) < 1530 {
		goto fo
	}
	iD = -9
fp:
	iE = iD + iC
	*(*int64)(unsafe.Add(a, uint32(G))) = iE
	mF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mF + base.I64_extend_i32_u(base.B2i32(iE < 3))
fq:
	i = f
	j = g
	k = h
	l = e
	goto b
e3:
	base.MemoryCopy(m, cw, w, cv)
	goto e4
e5:
	mh = *(*int64)(unsafe.Add(a, uint32(b)+40))
	hr = -1
	dl = 1000000
	hs = base.I64_div_u_s(al^hr, dl)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mh + (hs ^ hr)
	ht = al + hs*dl + dl
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ht
	by = ht
	goto e6
e7:
	mj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	hw = -1
	dm = 60
	hx = base.I64_div_u_s(am^hw, dm)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mj + (hx ^ hw)
	hy = am + hx*dm + dm
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hy
	an = hy
	goto e8
e9:
	hz = 60
	hA = base.I64_div_u_s(an, hz)
	mk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	hB = hA + mk
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an - hA*hz
	ao = hB
	goto fa
fb:
	hD = -1
	dn = 60
	hE = base.I64_div_u_s(ao^hD, dn)
	hF = hC + (hE ^ hD)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hF
	hG = ao + hE*dn + dn
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hG
	bz = hG
	do = hF
	goto fc
fd:
	hH = 60
	hI = base.I64_div_u_s(bz, hH)
	hJ = do + hI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bz - hI*hH
	ap = hJ
	goto fe
ff:
	mm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hK = -1
	dp = 24
	hL = base.I64_div_u_s(ap^hK, dp)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mm + (hL ^ hK)
	hM = ap + hL*dp + dp
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hM
	bA = hM
	goto fg
fh:
	mo = *(*int64)(unsafe.Add(a, uint32(b)))
	dq = 12
	hP = base.I64_div_s(0-bB, dq)
	*(*int64)(unsafe.Add(a, uint32(b))) = mo + (hP ^ -1)
	hQ = bB + hP*dq + dq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	aq = hQ
	goto fi
fj:
	hR = 12
	hS = base.I64_div_u_s(aq, hR)
	mp = *(*int64)(unsafe.Add(a, uint32(b)))
	hT = hS + mp
	*(*int64)(unsafe.Add(a, uint32(b))) = hT
	hU = aq - hS*hR
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hU
	bC = hU
	dr = hT
	goto fk
fl:
	ar = bC
	as = hV
	hW = bC
	ds = dr
fr:
	if uint64(as-146097) <= 18446744073709259422 {
		goto fs
	}
	bD = as
	dt = ds
ft:
	if ar <= 0 {
		goto fu
	}
	at = ar
	h3 = hW
	dw = dt
fv:
	if 13 <= at {
		goto fw
	}
	u = at
	dy = h3
	v = dw
fx:
	if v&3 != 0 {
		aX = 9750304
		goto ad
	}
	mr = base.I64_rem_s(v, int64(100))
	if mr != 0 {
		aX = 9750240
		goto ad
	}
	ms = base.I64_rem_s(v, int64(400))
	if ms == 0 {
		goto fy
	}
	eM = 9750304
fz:
	aX = eM
ad:
	if 0 < bD {
		goto fA
	}
	if u <= 0 {
		az = dy
		goto fB
	}
	eN = base.I32_wrap_i64(u)
	jR = base.B2i32(u == 1)
	if u == 1 {
		goto fC
	}
	eO = eN - 1
fD:
	dz = v - base.I64_extend_i32_u(jR)
	if dz&3 == 0 {
		goto fE
	}
	eS = 9750304
fF:
	h7 = u - 1
	*(*int64)(unsafe.Add(a, uint32(G))) = h7
	mv = int64(*(*int32)(unsafe.Add(a, uint32(eS+eO<<2))))
	au = bD + mv
	*(*int64)(unsafe.Add(a, uint32(H))) = au
	if au <= 0 {
		goto fG
	}
	ib = au
	dB = h7
fH:
	W = dB
	bE = ib
	ic = dB
	eW = 1
fI:
	eX = base.I32_wrap_i64(W)
	id = int64(*(*int32)(unsafe.Add(a, uint32(aX+eX<<2))))
	if bE <= id {
		ax = W
		ay = bE
		X = ic
		ac = eW
		goto h
	}
	ie = W + 1
	*(*int64)(unsafe.Add(a, uint32(G))) = ie
	av = bE - id
	*(*int64)(unsafe.Add(a, uint32(H))) = av
	eY = 1
	if av <= 0 {
		dC = av
		bH = ie
		goto r
	}
	if 11 < W {
		ik = av
		goto fJ
	}
	bF = W
	bG = av
	cz = aX + eX<<2 + 4
fK:
	ig = int64(*(*int32)(unsafe.Add(a, uint32(cz))))
	if bG <= ig {
		goto fL
	}
	ih = bF + 2
	*(*int64)(unsafe.Add(a, uint32(G))) = ih
	aw = bG - ig
	*(*int64)(unsafe.Add(a, uint32(H))) = aw
	if aw <= 0 {
		dC = aw
		bH = ih
		goto r
	}
	ii = bF + 1
	if ii <= 11 {
		bF = ii
		bG = aw
		cz = cz + 4
		goto fK
	}
	ik = aw
fJ:
	il = 13
	ax = il
	ay = ik
	X = il
	ac = eY
h:
	if ac != 0 {
		ar = ax
		as = ay
		hW = X
		ds = v
		goto fr
	}
	az = X
fB:
	if az <= 0 {
		goto fM
	}
	bI = az
	ip = v
fN:
	if 13 <= bI {
		goto fO
	}
fP:
	goto fq
fs:
	hX = 146097
	hY = base.I64_div_s(as, hX)
	hZ = as - hY*hX
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hZ
	h0 = ds + hY*400
	*(*int64)(unsafe.Add(a, uint32(b))) = h0
	bD = hZ
	dt = h0
	goto ft
fu:
	du = 12
	h1 = base.I64_div_s(0-ar, du)
	h2 = dt + (h1 ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = h2
	dv = ar + h1*du + du
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dv
	at = dv
	h3 = dv
	dw = h2
	goto fv
fw:
	h4 = 12
	h5 = base.I64_div_u_s(at, h4)
	h6 = dw + h5
	*(*int64)(unsafe.Add(a, uint32(b))) = h6
	dx = at - h5*h4
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dx
	u = dx
	dy = dx
	v = h6
	goto fx
fy:
	eM = 9750240
	goto fz
r:
	ax = bH
	ay = dC
	X = bH
	ac = eY
	goto h
fL:
	dC = bG
	bH = bF + 1
	goto r
fQ:
	*(*int64)(unsafe.Add(a, uint32(H))) = V
	*(*int64)(unsafe.Add(a, uint32(G))) = ia + 1
	ij = 0
	ax = ij
	ay = V
	X = ij
	ac = eT
	goto h
fA:
	W = u
	bE = bD
	ic = dy
	eW = 0
	goto fI
fC:
	eO = 12
	goto fD
fE:
	eP = 9750240
	mt = base.I64_rem_s(dz, int64(400))
	if mt == 0 {
		goto fR
	}
	eQ = 9750304
fS:
	mu = base.I64_rem_s(dz, int64(100))
	if mu != 0 {
		goto fT
	}
	eR = eQ
fU:
	eS = eR
	goto fF
fR:
	eQ = eP
	goto fS
fT:
	eR = eP
	goto fU
fG:
	eT = 1
	if u == 1 {
		goto fV
	}
	h8 = au
	D = u - 2
	cx = eN - 2
fW:
	jS = base.B2i32(D == 0)
	if D == 0 {
		goto fX
	}
	eU = cx
fY:
	dA = v - base.I64_extend_i32_u(jS)
	if dA&3 == 0 {
		goto fZ
	}
f0:
	cy = 9750304
ae:
	my = int64(*(*int32)(unsafe.Add(a, uint32(cy+eU<<2))))
	V = h8 + my
	if V <= 0 {
		goto f1
	}
	*(*int64)(unsafe.Add(a, uint32(G))) = D
	*(*int64)(unsafe.Add(a, uint32(H))) = V
	ib = V
	dB = D
	goto fH
fV:
	ax = 0
	ay = au
	X = 0
	ac = eT
	goto h
fX:
	eU = 12
	goto fY
fZ:
	mw = base.I64_rem_s(dA, int64(400))
	eV = 9750240
	mx = base.I64_rem_s(dA, int64(100))
	if mx != 0 {
		cy = eV
		goto ae
	}
	if mw == 0 {
		cy = eV
		goto ae
	}
	goto f0
f1:
	h9 = 1
	ia = D - h9
	if D+h9 < 2 {
		goto fQ
	}
	h8 = V
	D = ia
	cx = cx - 1
	goto fW
fM:
	dD = 12
	im = base.I64_div_s(0-az, dD)
	in = v + (im ^ -1)
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	io = az + im*dD + dD
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = io
	bI = io
	ip = in
	goto fN
fO:
	iq = 12
	ir = base.I64_div_u_s(bI, iq)
	*(*int64)(unsafe.Add(a, uint32(b))) = ip + ir
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bI - ir*iq
	goto fP
fm:
	it = is + 573372
	goto fn
fo:
	iD = 3
	goto fp
dV:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		ad = p
		goto dX
	}
	goto dW
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
Q:
	e4 = I + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e4
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if uint32((jW-48)&255) < 10 {
		goto f3
	}
	e6 = e4
f4:
	e7 = 1
	cA = e6 - I
	cB = Fn9498(m, e7, cA+e7)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	if cA != 0 {
		goto f5
	}
f6:
	iF = Fn28005(m, cB)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	Fn9443(m, cB)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iF
	if iF != -9999999 {
		goto f2
	}
	goto d0
dY:
	aY = ad + 1
f7:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if 246 <= uint32((e1-58)&255) {
		I = aY
		goto Q
	}
	e2 = aY + 1
	if e1&255 != 0 {
		aY = e2
		goto f7
	}
	e3 = e2 - 1
	goto dZ
f3:
	e5 = I + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e5
	e6 = e5
	goto f4
f5:
	base.MemoryCopy(m, cB, I, cA)
	goto f6
dI:
	aZ = d + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aZ
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	e8 = aZ + 1
	if uint32((j1&223-65)&255) < 26 {
		aZ = e8
		goto f8
	}
	e9 = e8 - 1
	goto dJ
dK:
	base.MemoryCopy(m, ae, d, cC)
	goto dL
dN:
	cJ = 0
	goto P
O:
	cJ = cD - cE
	goto P
dO:
	cF = cD
	goto dP
dR:
	cI = 1
	fe = fb - cI
	if fe != 0 {
		cG = cG + cI
		cH = cH + cI
		fb = fe
		goto dQ
	}
	goto O
dS:
	j5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = j5
	goto dT
dU:
	Fn309(m, n+-56, 524, 8883290, l1, d)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
dC:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		af = p
		goto dE
	}
	goto dD
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	if 3 < a4 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	if 99 < Y {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	if Y <= 69 {
		goto ga
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = Y + 1900
	i = f
	j = g
	k = h
	l = e
	goto b
N:
	fk = J + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fk
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if uint32((ka-48)&255) < 10 {
		goto gb
	}
	fm = fk
gc:
	fn = 1
	a4 = fm - J
	cK = Fn9498(m, fn, a4+fn)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	if a4 != 0 {
		goto gd
	}
ge:
	Y = Fn28005(m, cK)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	Fn9443(m, cK)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	if Y != -9999999 {
		goto f9
	}
	goto dH
dF:
	a3 = af + 1
gf:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if 246 <= uint32((fh-58)&255) {
		J = a3
		goto N
	}
	fi = a3 + 1
	if fh&255 != 0 {
		a3 = fi
		goto gf
	}
	fj = fi - 1
	goto dG
gb:
	fl = J + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fl
	fm = fl
	goto gc
gd:
	base.MemoryCopy(m, cK, J, a4)
	goto ge
ga:
	*(*int64)(unsafe.Add(a, uint32(b))) = Y + 2000
	i = f
	j = g
	k = h
	l = e
	goto b
dw:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		ag = p
		goto dy
	}
	goto dx
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
M:
	fs = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fs
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if 9 < uint32((kh-48)&255) {
		a6 = fs
		goto s
	}
	ft = s + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ft
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if 9 < uint32((ki-48)&255) {
		a6 = ft
		goto s
	}
	fu = s + 3
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fu
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(s)+3)))
	if 9 < uint32((kj-48)&255) {
		a6 = fu
		goto s
	}
	fv = s + 4
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fv
	a6 = fv
s:
	fw = 1
	cL = a6 - s
	cM = Fn9498(m, fw, cL+fw)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if cL != 0 {
		goto gh
	}
gi:
	iG = Fn28005(m, cM)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	Fn9443(m, cM)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = iG
	if iG != -9999999 {
		goto gg
	}
	goto dB
dz:
	a5 = ag + 1
gj:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if 246 <= uint32((fp-58)&255) {
		s = a5
		goto M
	}
	fq = a5 + 1
	if fp&255 != 0 {
		a5 = fq
		goto gj
	}
	fr = fq - 1
	goto dA
gh:
	base.MemoryCopy(m, cM, s, cL)
	goto gi
ds:
	if int64(1)<<(uint(r)%64)&287992881640112129 != 0 {
		goto du
	}
	goto dt
dv:
	Fn309(m, n+-56, 526, 8883013, l1, d)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
dn:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto dp
	}
	goto do
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a7
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	fA = a7 + 1
	if uint32((fz-58)&255) < 246 {
		a7 = fA
		fy = fz
		goto dq
	}
	goto bK
di:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto dk
	}
	goto dj
dm:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a8
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	fE = a8 + 1
	if uint32((fD-58)&255) < 246 {
		a8 = fE
		fC = fD
		goto dl
	}
	goto bP
da:
	Fn309(m, n+-56, 529, 8882130, l1, d)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	mG = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aB = mG
	goto db
o:
	fJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fJ
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cP + fJ
	if aB == -9999999 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB + iM
	i = f
	j = g
	k = h
	l = e
	goto b
dd:
	fG = x - 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	if fH != 0 {
		x = x + 1
		cN = fH
		goto dc
	}
	goto g
de:
	if aB == 12 {
		goto gk
	}
	iJ = 0
gl:
	iM = iJ
	goto dh
gk:
	iJ = -12
	goto gl
df:
	iL = iK
	goto dg
c0:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto c2
	}
	goto c1
c9:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
c3:
	ba = d + 1
	fL = fK
gm:
	if fL&255 == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ba
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	fN = ba + 1
	if uint32((fM-58)&255) < 246 {
		ba = fN
		fL = fM
		goto gm
	}
	K = fN - 1
	goto c4
c5:
	fP = K + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fP
	fQ = fP
	goto c6
c7:
	base.MemoryCopy(m, cQ, K, bb)
	goto c8
cQ:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto cS
	}
	goto cR
cZ:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	i = f
	j = g
	k = h
	l = e
	goto b
cT:
	bc = d + 1
	fT = fS
gn:
	if fT&255 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bc
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	fV = bc + 1
	if uint32((fU-58)&255) < 246 {
		bc = fV
		fT = fU
		goto gn
	}
	L = fV - 1
	goto cU
cV:
	fX = L + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = fX
	goto cW
cX:
	base.MemoryCopy(m, cR, L, bd)
	goto cY
cI:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto cK
	}
	goto cJ
cP:
	ne = Fn27915(m, float64(10), base.F64_convert_i32_s(6-gb))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(ne, base.F64_convert_i64_s(iP)))
	i = f
	j = g
	k = h
	l = e
	goto b
cL:
	be = d + 1
	f1 = f0
gp:
	if f1&255 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = be
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	f3 = be + 1
	if uint32((f2-58)&255) < 246 {
		be = f3
		f1 = f2
		goto gp
	}
	q = f3 - 1
	goto cM
cN:
	base.MemoryCopy(m, cT, q, cS)
	goto cO
cA:
	if int64(1)<<(uint(r)%64)&287948901175001089 != 0 {
		goto cC
	}
	goto cB
cH:
	nf = Fn27915(m, float64(10), base.F64_convert_i32_s(3-gk))
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_mul(nf, base.F64_convert_i64_s(iQ)), float64(1000)))
	i = f
	j = g
	k = h
	l = e
	goto b
cD:
	bf = d + 1
	gd = gc
gq:
	if gd&255 == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bf
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	gf = bf + 1
	if uint32((ge-58)&255) < 246 {
		bf = gf
		gd = ge
		goto gq
	}
	y = gf - 1
	goto cE
cF:
	base.MemoryCopy(m, cV, y, cU)
	goto cG
cy:
	gl = 1
	if ah == 9 {
		bh = gl
		goto n
	}
	if ah == 32 {
		bh = gl
		goto n
	}
	i = f
	j = g
	k = h
	l = e
	goto b
cz:
	if ah != 226 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if k1 != 128 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	if k2 != 175 {
		i = f
		j = g
		k = h
		l = e
		goto b
	}
	bh = 3
	goto n
cu:
	if int64(1)<<(uint(r)%64)&287992881640112129 != 0 {
		goto cw
	}
	goto cv
cs:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + 1
	i = f
	j = g
	k = h
	l = e
	goto b
cr:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bi+4))))
	if gq != 0 {
		bi = bi + 8
		gp = gq
		goto cq
	}
	goto ct
cp:
	Fn309(m, n+-56, 534, 8883126, l1, d)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
cd:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1970
	goto ce
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto cg
ch:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	goto ci
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto ck
cl:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	goto cm
cn:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto co
cb:
	Fn309(m, n+-56, 535, 8907568, l1, d)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
cc:
	Fn309(m, n+-56, 536, 8882854, l1, d)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	i = gs
	j = g
	k = h
	l = e
	goto b
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = h
	l = gC
	goto b
b5:
	bj = d + 1
	gu = o
gr:
	if gu&255 == 0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	gw = bj + 1
	if uint32((gv-58)&255) < 246 {
		bj = gw
		gu = gv
		goto gr
	}
	t = gw - 1
	goto b6
b7:
	base.MemoryCopy(m, cX, t, cW)
	goto b8
b3:
	if uint32(bm-54) <= 4294967242 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = bm
	k = h
	l = e
	goto b
bX:
	bl = d + 1
	gD = o
gt:
	if gD&255 == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	gF = bl + 1
	if uint32((gE-58)&255) < 246 {
		bl = gF
		gD = gE
		goto gt
	}
	O = gF - 1
	goto bY
bZ:
	gH = O + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gH
	gI = gH
	goto b0
b1:
	base.MemoryCopy(m, cZ, O, cY)
	goto b2
gs:
	Fn309(m, n+-56, 543, 9187960, l1, d)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	i = f
	j = bm
	k = h
	l = e
	goto b
bV:
	if uint32(bo-8) <= 4294967288 {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	i = f
	j = g
	k = bo
	l = e
	goto b
bT:
	bn = d + 1
	gK = o
gv:
	if gK&255 == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bn
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	gM = bn + 1
	if uint32((gL-58)&255) < 246 {
		bn = gM
		gK = gL
		goto gv
	}
	c0 = gM - 1
	goto bU
gu:
	Fn309(m, n+-56, 545, 9167732, l1, d)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	i = f
	j = g
	k = bo
	l = e
	goto b
bS:
	Fn309(m, n+-56, 514, 8802217, l1, d)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	i = f
	j = g
	k = h
	l = e
	goto b
af:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+212)) = 4294967297
	lA = Fn28007(m, d+1, gP, 10)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gO * lA
	i = f
	j = g
	k = h
	l = e
	goto b
gw:
	gO = -60
	goto af
bQ:
	bp = d + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bp
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if uint32((ly-48)&255) < 10 {
		bp = bp + 1
		goto gx
	}
	switch o - 43 {
	case 0:
		gO = 60
		goto af
	default:
		goto bR
	case 2:
		goto gw
	}
bL:
	gR = P + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gR
	gS = gR
	goto bM
bN:
	base.MemoryCopy(m, c3, P, c2)
	goto bO
bG:
	gV = Q + 2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gV
	gW = gV
	goto bH
bI:
	base.MemoryCopy(m, c5, Q, c4)
	goto bJ
bC:
	Fn309(m, n+-56, 537, 8743359, l1, d)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	gY = lO
	goto bD
a4:
	g4 = bq
	g5 = br
	g6 = bs
	g7 = bu
	g8 = bt
	goto al
ao:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(bw+4))))
	if hd != 0 {
		bw = bw + 8
		hc = hd
		goto an
	}
	goto k
d:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dd)+1)))
	if he != 0 {
		dd = dd + 1
		ha = he
		goto am
	}
	A = R
	B = S
	U = T
	goto i
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	iU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iU
	*(*int64)(unsafe.Add(a, uint32(b))) = 1970
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(bv))) = bK
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = bK
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = bK
	goto d
aq:
	mS = *(*int64)(unsafe.Add(a, uint32(b)))
	if mS == -9999999 {
		goto gy
	}
gz:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if mT == -9999999 {
		goto gA
	}
gB:
	mU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if mU == -9999999 {
		goto gC
	}
gD:
	mV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if mV == -9999999 {
		goto gE
	}
gF:
	mW = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if mW == -9999999 {
		goto gG
	}
gH:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if mX == -9999999 {
		goto gI
	}
gJ:
	mY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if mY != -9999999 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	goto d
gy:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1970
	goto gz
gA:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	goto gB
gC:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	goto gD
gE:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto gF
gG:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	goto gH
gI:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto gJ
ar:
	if iV != -9999999 {
		goto ag
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if m0 != -9999999 {
		goto ag
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if m1 == -9999999 {
		goto t
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	goto au
av:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	goto aw
u:
	hk = -9999999
	if base.B2i32(A == hk)&base.B2i32(B == hk) != 0 {
		goto x
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn310(m, c+8, 259, 8892218, l1, l8)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto x
ax:
	if A != -9999999 {
		goto ah
	}
	if U != -9999999 {
		goto ah
	}
	if B == -9999999 {
		goto u
	}
ah:
	lX = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn309(m, c+8, 549, 8896646, l1, lX)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	goto ay
aA:
	hf = 1
	goto aB
aC:
	hg = 1
	goto aD
aE:
	hh = 9367344
	if bL != 0 {
		de = hh
		goto w
	}
	if bM == 0 {
		de = hh
		goto w
	}
	goto aF
aG:
	iZ = dI - aC
	goto aH
aI:
	i0 = dJ
	i1 = Z
gK:
	aa = i1 - 1
	if aa&3 != 0 {
		goto gL
	}
	m9 = base.I64_rem_s(aa, int64(100))
	if m9 != 0 {
		goto gM
	}
	i2 = base.I64_rem_s(aa, int64(400))
	l6 = base.B2i32(i2 == 0)
	if i2 == 0 {
		goto gN
	}
	i3 = 365
gO:
	df = l6
	dK = i3
ai:
	dL = dK + i0
	if dL <= 0 {
		i0 = dL
		i1 = aa
		goto gK
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	dg = df
	bO = dL
	i4 = aa
	goto aJ
gL:
	df = 0
	dK = 365
	goto ai
gM:
	df = 1
	dK = 366
	goto ai
gN:
	i3 = 366
	goto gO
aK:
	dM = 366
	goto aL
aM:
	i5 = dM
	i6 = bO
	i7 = i4
gP:
	aD = i7 + 1
	if aD&3 != 0 {
		goto gQ
	}
	na = base.I64_rem_s(aD, int64(100))
	if na != 0 {
		goto gR
	}
	i8 = base.I64_rem_s(aD, int64(400))
	l7 = base.B2i32(i8 == 0)
	if i8 == 0 {
		goto gS
	}
	i9 = 365
gT:
	dh = l7
	bP = i9
aj:
	dN = i6 - i5
	if bP < dN {
		i5 = bP
		i6 = dN
		i7 = aD
		goto gP
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	hi = dh
	bQ = dN
	goto aN
gQ:
	dh = 0
	bP = 365
	goto aj
gR:
	dh = 1
	bP = 366
	goto aj
gS:
	i9 = 366
	goto gT
aO:
	if hi != 0 {
		goto gU
	}
	hj = 9367288
gV:
	di = hj
	jb = ja
	jc = bQ
	jd = 31
gW:
	je = jb + 1
	dO = jc - jd
	jf = int64(*(*int32)(unsafe.Add(a, uint32(di))))
	if jf < dO {
		di = di + 4
		jb = je
		jc = dO
		jd = jf
		goto gW
	}
	jg = je
	jh = dO
	goto aP
gU:
	hj = 9367224
	goto gV
aQ:
	hm = 9367216
	nb = base.I64_rem_s(bR, int64(100))
	if nb != 0 {
		dj = hm
		goto z
	}
	nc = base.I64_rem_s(bR, int64(400))
	if nc == 0 {
		dj = hm
		goto z
	}
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ab
	goto aT
}
func Fn6319(m *base.Module) int32 {
	a := m.M
	var d, b, bc, dc, hh, dd, hi, hj, hk, hl, hm, hn, de, ho, hp, D int32
	var hq, hr, hs, av, ht, df, hu, hv, dg, dh, aw, bd, hw, hx, di, hy int32
	var dj, dk, dl, dm, E, hz, hA, hB, hC, dn, hD, do, be, bf, hE, hF int32
	var hG, dp, hH, dq, dr, ds, hI, hJ, hK, dt, hL, hM, bg, hN, S, hO int32
	var hP, F, hQ, bh, du, bi, dv, bj, hR, hS, dw, hT, hU, ax, dx, ay int32
	var dy, dz, hV, bk, T, hW, hX, dA, hY, dB, dC, dD, bl, hZ, h0, dE int32
	var h1, bm, h2, az, bn, bo, h3, bp, h4, h5, dF, h6, dG, dH, U, dI int32
	var h7, dJ, bq, dK, br, aA, dL, dM, h8, bs, h9, ia, dN, aB, bt, dO int32
	var dP, ib, bu, bv, dQ, bw, ic, id, ie, dR, ig, dS, dT, ih, aC, ii int32
	var ij, dU, bx, ik, by, il, im, dV, in, aD, dW, dX, dY, io, ip, dZ int32
	var d0, bz, bA, iq, ir, is, d1, it, d2, d3, d4, d5, V, iu, iv, d6 int32
	var bB, d7, bC, iw, ix, d8, iy, iz, aE, d9, aF, ea, eb, iA, ec, bD int32
	var bE, iB, iC, ed, iD, ee, ef, eg, eh, W, iE, ei, bF, iF, bG, iG int32
	var iH, ej, iI, ek, el, em, en, X, iJ, eo, bH, iK, bI, iL, iM, ep int32
	var iN, eq, er, aG, es, Y, iO, et, bJ, iP, bK, iQ, iR, eu, iS, ev int32
	var ew, aH, ex, iT, u, iU, iV, ey, bL, ez, bM, iW, iX, eA, iY, iZ int32
	var eB, aI, aJ, eC, eD, i0, eE, bN, aK, i1, i2, eF, i3, eG, eH, eI int32
	var eJ, i4, eK, eL, i5, i6, i7, i8, i9, ja, jb, jc, jd, eM, je, jf int32
	var jg, jh, ji, eN, jj, jk, Z, jl, jm, eO, jn, eP, jo, l, jp, jq int32
	var eQ, aa, jr, js, eR, jt, eS, eT, G, ju, jv, jw, jx, eU, jy, eV int32
	var eW, bO, aL, jz, jA, jB, eX, jC, eY, eZ, e0, e1, jD, jE, bP, jF int32
	var e2, h, n, jG, jH, jI, ab, jJ, jK, H, jL, e3, e4, e5, e6, jM int32
	var jN, bQ, e7, jO, aM, jP, e8, e9, jQ, aN, jR, ac, jS, jT, fa, jU int32
	var jV, jW, jX, jY, v, i, jZ, aO, j0, j1, j2, I, j3, bR, fb, j4 int32
	var fc, j5, j6, fd, j7, aP, j8, j9, ka, aQ, fe, ff, kb, fg, fh, fi int32
	var w, fj, kc, kd, bS, bT, ke, fk, bU, fl, aR, aS, kf, fm, kg, kh int32
	var fn, bV, fo, bW, bX, bY, ki, c, fp, kj, fq, kk, ad, kl, aT, km int32
	var kn, fr, ko, fs, kp, ft, kq, kr, fu, ks, ae, kt, aU, bZ, fv, b0 int32
	var ku, b1, kv, kw, fw, kx, fx, fy, fz, fA, ky, fB, kz, b2, kA, kB int32
	var b3, kC, kD, b4, af, b5, fC, b6, kE, b7, kF, kG, fD, kH, b8, fE int32
	var fF, fG, fH, b9, kI, fI, fJ, ca, kJ, cb, kK, kL, kM, aV, fK, kN int32
	var fL, fM, cc, fN, cd, kO, ce, kP, kQ, fO, kR, J, fP, K, aW, kS int32
	var cf, aX, aY, kT, kU, kV, fQ, kW, fR, fS, fT, fU, cg, aZ, a0, kX int32
	var kY, kZ, fV, k0, ch, fW, ci, fX, fY, k1, k2, a1, x, y, a2, ag int32
	var e, k3, k4, cj, fZ, f0, f1, k5, f2, k6, ck, ah, k7, cl, cm, cn int32
	var f3, f4, f5, co, f6, cp, f7, cq, k8, j, f8, o, cr, p, f9, ga int32
	var gb, L, cs, a3, k9, N, gc, la, lb, gd, lc, ge, ct, cu, cv, cw int32
	var gf, ld, cx, gg, cy, z, ai, le, lf, gh, gi, lg, lh, gj, O, cz int32
	var gk, li, lj, lk, g, a4, cA, aj, cB, q, gl, cC, ak, cD, cE, cF int32
	var gm, gn, gp, cG, gq, cH, gr, gs, a5, gt, gu, cI, cJ, cK, gv, gw int32
	var gx, cL, gy, cM, gz, a6, al, gA, cN, ll, gB, lm, a7, gC, A, B int32
	var a8, am, f, ln, lo, cO, gD, gE, gF, lp, gG, lq, cP, an, lr, cQ int32
	var cR, cS, gH, gI, gJ, cT, gK, cU, gL, cV, ls, k, gM, r, cW, s int32
	var gN, gO, gP, P, cX, a9, lt, Q, gQ, lu, lv, gR, lw, gS, cY, cZ int32
	var c0, c1, gT, lx, c2, gU, c3, C, ao, ly, lz, gV, gW, lA, lB, gX int32
	var R, c4, gY, lC, lD, lE, c5, c6, c7, ap, c8, c9, da, ba, lF, aq int32
	var gZ, db, lG, g0, lH, g1, g2, g3, g4, ar, lI, lJ, g5, lK, as, lL int32
	var lM, g6, lN, at, lO, lP, g7, lQ, g8, au, lR, lS, g9, lT, ha, hb int32
	var lU, hc, lV, lW, t int32
	var lX, hd, he, hf, lY, lZ, hg, l0, l1, l2, l3, l4, l5, l6, l7, l8 int64
	var l9, ma, bb, mb, mc, md, me int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hr, hw, hA, hF, hO, hR, hW, h4, id, il, ir, iw, iB, iG, iL, iQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = iW, i1, ja, jr, jv, jA, kc, km, kv, kF, kK, kP, kU, kY
	d = m.G0
	b = d + -64
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, _consts[3]))
	if bc == 0 {
		goto L
	}
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	hi = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if hi != 1 {
		goto i
	}
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if hj&1 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	hk = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	if hk == 1 {
		goto M
	}
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if hm != 1 {
		goto n
	}
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if hn&1 != 0 {
		goto n
	}
	de = 0
	Fn8929(m, de, 2, 8806076, de)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	t = -1
c:
	m.G0 = b - -64
	return t
L:
	dc = 0
	Fn8929(m, dc, 2, 8895504, dc)
	a = m.M
	hh = m.ExcPending
	if hh == 0 {
		t = -1
		goto c
	}
a:
	return 0
i:
	l = Fn9960(m, 9122014, 3)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if jq == 1 {
		goto N
	}
	if l != 0 {
		goto O
	}
	jX = Fn9957(m, 9357320, 0, dd)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	v = jX
d:
	if v == 0 {
		goto o
	}
	i = Fn9468(m)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+52)) = uint8(aO)
	l7 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = l7
	l8 = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = l9
	ma = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = ma
	j0 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = j0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 154618822656
	j1 = *(*int32)(unsafe.Add(a, _consts[16]))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+336))
	I = Fn9728(m, v+24, j2, 2, aO, aO, aO)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, _consts[16]))
	fb = *(*int32)(unsafe.Add(a, uint32(bR)+372))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = fb
	j4 = *(*int32)(unsafe.Add(a, uint32(fb)+4))
	if j4&64 != 0 {
		goto P
	}
	fc = 262
Q:
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = fc
	j5 = *(*int32)(unsafe.Add(a, uint32(bR)+340))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = j5
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = i
	j6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j6&64 != 0 {
		goto R
	}
	fd = 262
S:
	*(*int32)(unsafe.Add(a, uint32(I)+72)) = fd
	j7 = *(*int32)(unsafe.Add(a, uint32(bR)+112))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = j7
o:
	aP = 0
	j8 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if j8 != 1 {
		t = aP
		goto c
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if j9&1 != 0 {
		t = aP
		goto c
	}
	ka = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if ka != 1 {
		goto j
	}
	aQ = Fn11258(m, 25638224, 9115067, 7)
	a = m.M
	if aQ == 0 {
		goto j
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if fe == 10 {
		goto T
	}
	fg = aQ
	fh = fe
U:
	if fh&255 != 7 {
		goto j
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fg)))
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	fj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fj == 0 {
		goto V
	}
	bS = fj
W:
	bT = *(*int32)(unsafe.Add(a, uint32(fi)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(bT+(ke|bS)<<2)))
	if fk == -1 {
		goto X
	}
	bU = fk + bT
	fl = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if fl == w {
		bW = bU
		goto p
	}
	aR = bU
	aS = fl
Y:
	kf = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if kf != bS {
		goto k
	}
	if aS == 0 {
		goto k
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if fm != kg {
		goto k
	}
	kh = Fn28009(m, aS+16, w+16, fm)
	a = m.M
	if kh == 0 {
		bW = aR
		goto p
	}
k:
	fn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if fn == -1 {
		goto Z
	}
	bV = fn + bT
	fo = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if fo != w {
		aR = bV
		aS = fo
		goto Y
	}
	bW = bV
p:
	bX = bW
q:
	if bX != 0 {
		t = aP
		goto c
	}
j:
	bY = *(*int32)(unsafe.Add(a, _consts[19]))
	ki = m.G0
	c = ki - 32
	m.G0 = c
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bb
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(c))) = bb
	fp = *(*int32)(unsafe.Add(a, _consts[20]))
	if fp == 0 {
		goto e
	}
	kj = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	if kj == 0 {
		goto e
	}
	fq = bY + 16
	kk = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	ad = Fn7993(m, fq, kk)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	km = Fn11745(m, c+24, aT, 0)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	if aT != 0 {
		goto aa
	}
ab:
	kp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kp)+12)) = aT
	ft = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ft&64 != 0 {
		goto r
	}
	if ft&128 != 0 {
		goto ac
	}
	Fn9443(m, ad)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
r:
	kr = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	fu = 0
	ks = *(*int32)(unsafe.Add(a, _consts[21]))
	ae = Fn7553(m, fq, kr, fu, 11, ks, fu, 1)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bZ != 0 {
		goto ad
	}
	b1 = aU
ae:
	kv = Fn11745(m, c+16, b1, 0)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = b1
	fy = fw
	fz = kx
af:
	if aU != 0 {
		goto ag
	}
ah:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ky)+12)) = fx
	fB = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if fB&64 != 0 {
		goto s
	}
	if fB&128 != 0 {
		goto ai
	}
	Fn9443(m, ae)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b2 != 0 {
		goto aj
	}
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b3 != 0 {
		goto al
	}
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if b4 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	if af == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b5 != 0 {
		goto an
	}
	b7 = af
ao:
	kF = Fn11745(m, c+8, b7, 0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kH = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	b8 = b7
	fE = fD
	fF = kH
ap:
	if af != 0 {
		goto aq
	}
ar:
	fH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(fH)+12)) = b8
	fI = b8
	fJ = fH
as:
	ca = fI + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(ca) < uint32(kJ) {
		aV = ca
		fK = fJ
		goto at
	}
	cb = ca
au:
	kK = Fn11745(m, c+8, cb, 0)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = cb
	fK = kM
at:
	kN = 61
	*(*uint8)(unsafe.Add(a, uint32(aV+fK+15))) = uint8(kN)
	fL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(fL+aV)+16)) = uint8(fM)
	*(*int32)(unsafe.Add(a, uint32(fL)+12)) = aV
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if cc == fM {
		goto av
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	cd = fN + 27
	kO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(cd) < uint32(kO) {
		J = cc
		fP = fN
		K = cd
		goto aw
	}
	ce = cd
ax:
	kP = Fn11745(m, c, ce, 0)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	kR = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	J = fO
	fP = kR
	K = ce
aw:
	aW = J + fP
	mb = *(*int64)(unsafe.Add(a, _consts[22]))
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = mb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	kS = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(aW)+39)) = kS
	mc = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(aW)+32)) = mc
	md = *(*int64)(unsafe.Add(a, _consts[25]))
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = md
	cf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cf == 0 {
		goto ay
	}
	aX = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if aX == 0 {
		goto az
	}
	aY = K + aX
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(kT) <= uint32(aY) {
		goto aA
	}
	fR = J
	fS = K
aB:
	if aX != 0 {
		goto aC
	}
aD:
	fU = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(fU)+12)) = aY
	cg = fU
	aZ = aY
u:
	a0 = aZ + 9
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(kX) <= uint32(a0) {
		goto aE
	}
	ch = cg
	fW = aZ
aF:
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = a0
	ci = 16
	fX = ch + ci
	fY = fX + fW
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(fY)+8)) = uint8(k1)
	me = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(fY))) = me
	k2 = 0
	*(*uint8)(unsafe.Add(a, uint32(fX+a0))) = uint8(k2)
	a1 = *(*int32)(unsafe.Add(a, _consts[20]))
	x = a1 + ci
	y = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = a2 + ci
	e = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	switch e {
	case 0:
		g = x
		a4 = e
		cA = a1
		aj = y
		goto v
	case 1:
		goto aG
	default:
	}
	if uint32(y) < uint32(e) {
		goto b
	}
	cj = x + y
	if base.B2i32(1023 < uint32(y))&base.B2i32(9 <= uint32(e)) == 0 {
		goto aH
	}
	cq = 0
	k8 = m.G0
	j = k8 - 1024
	m.G0 = j
	f8 = e - 1
	if uint32(cj-x) <= uint32(f8) {
		goto aI
	}
	o = e + 1
	cr = -1024
aJ:
	p = j + cr
	*(*int32)(unsafe.Add(a, uint32(p+1052))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1048))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1044))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1040))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1036))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1032))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1028))) = o
	*(*int32)(unsafe.Add(a, uint32(p+1024))) = o
	f9 = cr + 32
	if f9 != 0 {
		cr = f9
		goto aJ
	}
	ga = 3
	gb = e & ga
	if uint32(ga) <= uint32(f8) {
		goto aK
	}
	cu = cq
aL:
	cv = e - cu
	cw = ag + cu
	gf = gb
aM:
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	*(*int32)(unsafe.Add(a, uint32(j+ld<<2))) = cv
	cx = 1
	gg = gf - cx
	if gg != 0 {
		cv = cv - cx
		cw = cw + cx
		gf = gg
		goto aM
	}
aN:
	cy = cj - e
	if uint32(cy) < uint32(x) {
		goto aO
	}
	z = x
aP:
	ai = 0
aQ:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ai))))
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(z+ai))))
	if le != lf {
		goto aR
	}
	gh = ai + 1
	if e != gh {
		ai = gh
		goto aQ
	}
	O = z
f:
	m.G0 = j + 1024
	cz = O
aS:
	if cz == 0 {
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[20]))
	li = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+12))
	g = cz
	a4 = lk
	cA = gk
	aj = li
v:
	cB = *(*int32)(unsafe.Add(a, _consts[28]))
	q = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	gl = g + a4
	cC = cA + 16 + aj
	if uint32(gl) < uint32(cC) {
		goto aT
	}
	a5 = gl
aU:
	if aj != a5-g {
		goto aV
	}
aW:
	g3 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g3 != 0 {
		goto aX
	}
aY:
	g4 = *(*int32)(unsafe.Add(a, _consts[20]))
	if g4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g4)+12)) = 0
b:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto a1
	}
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if at != 0 {
		goto a3
	}
a4:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g8
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au == g8 {
		goto e
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if lR&64 != 0 {
		goto e
	}
	lS = *(*int32)(unsafe.Add(a, uint32(au)))
	g9 = lS - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = g9
	if g9 != 0 {
		goto e
	}
	Fn9443(m, au)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
e:
	m.G0 = c + 32
	ha = *(*int32)(unsafe.Add(a, _consts[19]))
	hb = 16
	lU = *(*int32)(unsafe.Add(a, uint32(ha)+12))
	hc = *(*int32)(unsafe.Add(a, _consts[3]))
	lV = *(*int32)(unsafe.Add(a, uint32(hc)+12))
	Fn7972(m, ha+hb, lU, hc+hb, lV, 1)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	t = aP
	goto c
M:
	Fn6320(m, 8461890)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	t = -1
	goto c
n:
	hp = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	D = Fn7989(m, bc+16, hp)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	hr = Fn11745(m, d+-40, 12, 0)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ht = *(*int32)(unsafe.Add(a, uint32(av)+12))
	df = av + ht
	hu = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(df)+24)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lX = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(df)+16)) = lX
	dg = 12
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dg
	dh = *(*int32)(unsafe.Add(a, _consts[19]))
	aw = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bd = aw + dg
	if uint32(hv) <= uint32(bd) {
		goto a5
	}
	dj = av
	dk = 12
a6:
	if aw != 0 {
		goto a7
	}
a8:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dm)+12)) = bd
	E = aw + 13
	hz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(hz) <= uint32(E) {
		goto a9
	}
	dn = dm
ba:
	hD = 61
	*(*uint8)(unsafe.Add(a, uint32(E+dn+15))) = uint8(hD)
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = E
	be = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bf = be + E
	hE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(hE) <= uint32(bf) {
		goto bb
	}
	dq = E
	dr = do
bc:
	if be != 0 {
		goto bd
	}
be:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(hI)+12)) = bf
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if hJ&64 != 0 {
		goto w
	}
	hK = *(*int32)(unsafe.Add(a, uint32(D)))
	dt = hK - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		goto w
	}
	Fn9443(m, D)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
w:
	hM = *(*int32)(unsafe.Add(a, _consts[32]))
	if hM <= 0 {
		goto x
	}
	bg = d + -56
	hN = m.G0
	S = hN - 16
	m.G0 = S
	if bg != 0 {
		goto bf
	}
bg:
	m.G0 = S + 16
	lY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lZ = int64(*(*int32)(unsafe.Add(a, _consts[32])))
	hg = lY + lZ
	if hg <= 0 {
		goto x
	}
	F = Fn126(m, 9019387, 21, hg, 0)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bh == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	bi = du + 10
	dv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bi) < uint32(dv) {
		ax = bh
		dx = du
		ay = bi
		dy = dv
		goto bi
	}
	bj = bi
bj:
	hR = Fn11745(m, d+-40, bj, 0)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hT = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = dw
	dx = hT
	ay = bj
	dy = hU
bi:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	dz = ax + dx
	hV = int32(*(*uint16)(unsafe.Add(a, _consts[33])))
	*(*uint16)(unsafe.Add(a, uint32(dz)+24)) = uint16(hV)
	l0 = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(dz)+16)) = l0
	bk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	T = bk + ay
	if uint32(dy) <= uint32(T) {
		goto bk
	}
	dB = ax
	dC = ay
bl:
	if bk != 0 {
		goto bm
	}
bn:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = T
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if hZ&64 != 0 {
		az = T
		bn = bl
		goto y
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(F)))
	dE = h0 - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = dE
	if dE != 0 {
		az = T
		bn = bl
		goto y
	}
	Fn9443(m, F)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bm == 0 {
		goto bo
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	az = h2
	bn = bm
y:
	bo = az + 10
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bo) < uint32(h3) {
		dG = az
		dH = bo
		U = bn
		goto bp
	}
	bp = bo
bq:
	h4 = Fn11745(m, d+-40, bp, 0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h6 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	dG = h6
	dH = bp
	U = dF
bp:
	dI = dG + U
	h7 = int32(*(*uint16)(unsafe.Add(a, _consts[35])))
	*(*uint16)(unsafe.Add(a, uint32(dI)+24)) = uint16(h7)
	l1 = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(dI)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = dH
	dJ = d + -1
	bq = *(*int32)(unsafe.Add(a, _consts[32]))
	if bq < 0 {
		goto br
	}
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(ia)
	dN = dJ
	aB = bq
bs:
	bt = dN - 1
	dO = 10
	dP = base.I32_div_u_s(aB, dO)
	ib = aB - dP*dO | 48
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(ib)
	if 9 < uint32(aB) {
		dN = bt
		aB = dP
		goto bs
	}
	bu = bt
bt:
	bv = dJ - bu
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	bw = bv + dQ
	ic = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ic) <= uint32(bw) {
		goto bu
	}
	dS = dQ
	dT = U
bv:
	if bv != 0 {
		goto bw
	}
bx:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ih)+12)) = bw
x:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ii = *(*int32)(unsafe.Add(a, _consts[37]))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	if ij != 0 {
		goto by
	}
	V = aC
bz:
	iu = *(*int32)(unsafe.Add(a, _consts[38]))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	if iv != 0 {
		goto bA
	}
	W = V
bB:
	iE = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if iE == 1 {
		goto bC
	}
	X = W
bD:
	iJ = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	if iJ == 1 {
		goto bE
	}
	Y = X
bF:
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if iO == 1 {
		goto bG
	}
	u = Y
bH:
	iU = *(*int32)(unsafe.Add(a, _consts[40]))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+12))
	if iV != 0 {
		goto bI
	}
	if u == 0 {
		goto bJ
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eK = i4
	eL = u
bK:
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(eK+eL)+16)) = uint8(i5)
bJ:
	i6 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b))) = i6 + 16
	i7 = Fn11852(m, d+-56, 0, 9156544, b)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i7
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i9
	ja = Fn9101(m, 3, d+-32)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9443(m, jc)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	je = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	jf = Fn9500(m, eM+16, je)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+12))
	eN = 0
	jj = Fn9100(m, jf, ji, eN, eN)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Z == 0 {
		goto l
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if jl&64 != 0 {
		goto l
	}
	jm = *(*int32)(unsafe.Add(a, uint32(Z)))
	eO = jm - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eO
	if eO != 0 {
		goto l
	}
	Fn9443(m, Z)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
l:
	eP = -1
	if jj == eP {
		t = eP
		goto c
	}
	jo = 0
	*(*uint8)(unsafe.Add(a, _consts[6])) = uint8(jo)
	goto i
a5:
	hw = Fn11745(m, d+-40, bd, 0)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(di)+12))
	dj = di
	dk = hy
	goto a6
a7:
	dl = 16
	base.MemoryCopy(m, dj+dk+dl, dh+dl, aw)
	goto a8
a9:
	hA = Fn11745(m, d+-40, E, 0)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dn = hC
	goto ba
bb:
	hF = Fn11745(m, d+-40, bf, 0)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hH = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	dq = hH
	dr = dp
	goto bc
bd:
	ds = 16
	base.MemoryCopy(m, dq+dr+ds, D+ds, be)
	goto be
bf:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 0
	hO = Fn27780(m, 0, 1000, S+8)
	a = m.M
	hd = *(*int64)(unsafe.Add(a, uint32(S)+8))
	he = 1000000000
	hf = base.I64_div_u_s(hd, he)
	*(*int64)(unsafe.Add(a, uint32(bg))) = hf
	hP = base.I32_div_u_s(base.I32_wrap_i64(hd-hf*he), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = base.I64_extend_i32_u(hP)
	goto bg
bh:
	bj = 10
	goto bj
bk:
	hW = Fn11745(m, d+-40, T, 0)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hY = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	dB = dA
	dC = hY
	goto bl
bm:
	dD = 16
	base.MemoryCopy(m, dB+dC+dD, F+dD, bk)
	goto bn
bo:
	bp = 10
	goto bq
br:
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(dK)
	br = d + -2
	aA = dK - bq
bL:
	dL = 10
	dM = base.I32_div_u_s(aA, dL)
	h8 = aA - dM*dL | 48
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(h8)
	bs = br - 1
	if 9 < uint32(aA) {
		br = bs
		aA = dM
		goto bL
	}
	h9 = 45
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(h9)
	bu = bs
	goto bt
bu:
	id = Fn11745(m, d+-40, bw, 0)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	dS = ig
	dT = dR
	goto bv
bw:
	base.MemoryCopy(m, dS+dT+16, bu, bv)
	goto bx
by:
	if aC == 0 {
		goto bM
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bx = dU + 7
	ik = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bx) < uint32(ik) {
		aD = bx
		dW = dU
		dX = aC
		goto bN
	}
	by = bx
bO:
	il = Fn11745(m, d+-40, by, 0)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	in = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	aD = by
	dW = in
	dX = dV
bN:
	dY = dW + dX
	io = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(dY)+19)) = io
	ip = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(dY)+16)) = ip
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(dZ)+12)) = aD
	d0 = *(*int32)(unsafe.Add(a, _consts[37]))
	bz = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	bA = bz + aD
	iq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(iq) <= uint32(bA) {
		goto bP
	}
	d2 = aD
	d3 = dZ
bQ:
	if bz != 0 {
		goto bR
	}
bS:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = bA
	V = d5
	goto bz
bM:
	by = 7
	goto bO
bP:
	ir = Fn11745(m, d+-40, bA, 0)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	it = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	d2 = it
	d3 = d1
	goto bQ
bR:
	d4 = 16
	base.MemoryCopy(m, d2+d3+d4, d0+d4, bz)
	goto bS
bA:
	if V == 0 {
		goto bT
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	bB = d6 + 9
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bB) < uint32(d7) {
		aE = bB
		d9 = d6
		aF = V
		ea = d7
		goto bU
	}
	bC = bB
bV:
	iw = Fn11745(m, d+-40, bC, 0)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iy = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aE = bC
	d9 = iy
	aF = d8
	ea = iz
bU:
	eb = d9 + aF
	iA = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(eb)+24)) = uint8(iA)
	l2 = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(eb)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aE
	ec = *(*int32)(unsafe.Add(a, _consts[38]))
	bD = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	bE = bD + aE
	if uint32(ea) <= uint32(bE) {
		goto bW
	}
	ee = aE
	ef = aF
bX:
	if bD != 0 {
		goto bY
	}
bZ:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(eh)+12)) = bE
	W = eh
	goto bB
bT:
	bC = 9
	goto bV
bW:
	iB = Fn11745(m, d+-40, bE, 0)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iD = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	ee = iD
	ef = ed
	goto bX
bY:
	eg = 16
	base.MemoryCopy(m, ee+ef+eg, ec+eg, bD)
	goto bZ
bC:
	if W == 0 {
		goto b0
	}
	ei = *(*int32)(unsafe.Add(a, uint32(W)+12))
	bF = ei + 8
	iF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bF) < uint32(iF) {
		ek = bF
		el = ei
		em = W
		goto b1
	}
	bG = bF
b2:
	iG = Fn11745(m, d+-40, bG, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iI = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	ek = bG
	el = iI
	em = ej
b1:
	*(*int64)(unsafe.Add(a, uint32(el+em)+16)) = 7310034214939992123
	en = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(en)+12)) = ek
	X = en
	goto bD
b0:
	bG = 8
	goto b2
bE:
	if X == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bH = eo + 13
	iK = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bH) < uint32(iK) {
		eq = bH
		er = eo
		aG = X
		goto b4
	}
	bI = bH
b5:
	iL = Fn11745(m, d+-40, bI, 0)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+12))
	eq = bI
	er = iN
	aG = ep
b4:
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = eq
	es = er + aG
	l3 = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(es)+21)) = l3
	l4 = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(es)+16)) = l4
	Y = aG
	goto bF
b3:
	bI = 13
	goto b5
bG:
	if Y == 0 {
		goto b6
	}
	et = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	bJ = et + 10
	iP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bJ) < uint32(iP) {
		ev = bJ
		ew = et
		aH = Y
		goto b7
	}
	bK = bJ
b8:
	iQ = Fn11745(m, d+-40, bK, 0)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iS = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ev = bK
	ew = iS
	aH = eu
b7:
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ev
	ex = ew + aH
	iT = int32(*(*uint16)(unsafe.Add(a, _consts[47])))
	*(*uint16)(unsafe.Add(a, uint32(ex)+24)) = uint16(iT)
	l5 = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(ex)+16)) = l5
	u = aH
	goto bH
b6:
	bK = 10
	goto b8
bI:
	if u == 0 {
		goto b9
	}
	ey = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bL = ey + 11
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(bL) < uint32(ez) {
		eB = ey
		aI = bL
		aJ = u
		eC = ez
		goto ca
	}
	bM = bL
cb:
	iW = Fn11745(m, d+-40, bM, 0)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	iY = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eB = iY
	aI = bM
	aJ = eA
	eC = iZ
ca:
	eD = eB + aJ
	i0 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(eD)+23)) = i0
	l6 = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(eD)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aI
	eE = *(*int32)(unsafe.Add(a, _consts[40]))
	bN = *(*int32)(unsafe.Add(a, uint32(eE)+12))
	aK = bN + aI
	if uint32(eC) <= uint32(aK) {
		goto cc
	}
	eG = aI
	eH = aJ
cd:
	if bN != 0 {
		goto ce
	}
cf:
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(eJ)+12)) = aK
	eK = aK
	eL = eJ
	goto bK
b9:
	bM = 11
	goto cb
cc:
	i1 = Fn11745(m, d+-40, aK, 0)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i3 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	eG = i3
	eH = eF
	goto cd
ce:
	eI = 16
	base.MemoryCopy(m, eG+eH+eI, eE+eI, bN)
	goto cf
N:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	eQ = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	jr = Fn11745(m, d+-32, aa, 0)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	if aa != 0 {
		goto cg
	}
ch:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(eT)+12)) = aa
	G = aa + 1
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ju) <= uint32(G) {
		goto ci
	}
	eU = eT
cj:
	jy = 61
	*(*uint8)(unsafe.Add(a, uint32(G+eU+15))) = uint8(jy)
	eV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = G
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	bO = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	aL = bO + G
	jz = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(jz) <= uint32(aL) {
		goto ck
	}
	eY = G
	eZ = eV
cl:
	if bO != 0 {
		goto cm
	}
cn:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e1)+12)) = aL
	jD = 0
	*(*uint8)(unsafe.Add(a, uint32(e1+aL)+16)) = uint8(jD)
	if l != 0 {
		goto co
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jQ = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	aN = Fn9957(m, e9+16, jQ, dd)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ac == 0 {
		v = aN
		goto d
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+4)))
	if jS&64 != 0 {
		v = aN
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ac)))
	fa = jT - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fa
	if fa != 0 {
		v = aN
		goto d
	}
	Fn9443(m, ac)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	v = aN
	goto d
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jt = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	eS = 16
	base.MemoryCopy(m, eR+jt+eS, eQ+eS, aa)
	goto ch
ci:
	jv = Fn11745(m, d+-32, G, 0)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eU = jx
	goto cj
ck:
	jA = Fn11745(m, d+-32, aL, 0)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jC = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	eY = jC
	eZ = eX
	goto cl
cm:
	e0 = 16
	base.MemoryCopy(m, eY+eZ+e0, eW+e0, bO)
	goto cn
co:
	Fn11805(m, l)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bP != 0 {
		goto cp
	}
	jO = *(*int32)(unsafe.Add(a, _consts[51]))
	aM = jO
z:
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	jP = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if jP&64 != 0 {
		goto cq
	}
	e8 = 262
cr:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = e8
	v = 0
	goto d
cp:
	jF = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bP+jF)+16)) = uint8(e2)
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h != 0 {
		goto cs
	}
	e7 = e2
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aM = e7
	goto z
cs:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(jG) <= uint32(n) {
		goto cu
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if jH&64 != 0 {
		goto A
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)))
	if jI != 1 {
		goto A
	}
	ab = Fn9495(m, h, 1, n, 24)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	jK = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = jK & -513
	bQ = ab
B:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	e7 = bQ
	goto ct
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aM = h
	goto z
A:
	H = Fn9490(m, n&-8+24)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(H))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(n) < uint32(e3) {
		goto cv
	}
	e4 = e3
cw:
	e5 = e4 + 1
	if e5 != 0 {
		goto cx
	}
cy:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if jM&64 != 0 {
		bQ = H
		goto B
	}
	jN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = jN - 1
	bQ = H
	goto B
cv:
	e4 = n
	goto cw
cx:
	e6 = 16
	base.MemoryCopy(m, H+e6, h+e6, e5)
	goto cy
cq:
	e8 = 6
	goto cr
O:
	Fn11805(m, l)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 6
	jW = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l))) = jW
	goto o
P:
	fc = 6
	goto Q
R:
	fd = 6
	goto S
T:
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+16)))
	fg = ff + 8
	fh = kb
	goto U
V:
	kc = Fn11774(m, w)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bS = kd
	goto W
X:
	bX = 0
	goto q
Z:
	bX = 0
	goto q
aa:
	fr = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ko = *(*int32)(unsafe.Add(a, uint32(fr)+12))
	fs = 16
	base.MemoryCopy(m, fr+ko+fs, ad+fs, aT)
	goto ab
ac:
	Fn28045(m, ad)
	a = m.M
	goto r
ad:
	fv = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	b0 = fv + aU
	ku = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b0) < uint32(ku) {
		fx = b0
		fy = bZ
		fz = fv
		goto af
	}
	b1 = b0
	goto ae
ag:
	fA = 16
	base.MemoryCopy(m, fy+fz+fA, ae+fA, aU)
	goto ah
ai:
	Fn28045(m, ae)
	a = m.M
	goto s
aj:
	kA = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	kB = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+kA)+16)) = uint8(kB)
	goto ak
al:
	kC = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	kD = 0
	*(*uint8)(unsafe.Add(a, uint32(b3+kC)+16)) = uint8(kD)
	goto am
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b9 == 0 {
		goto cz
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	fI = kI
	fJ = b9
	goto as
an:
	fC = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	b6 = fC + af
	kE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(b6) < uint32(kE) {
		b8 = b6
		fE = b5
		fF = fC
		goto ap
	}
	b7 = b6
	goto ao
aq:
	fG = 16
	base.MemoryCopy(m, fE+fF+fG, b4+fG, af)
	goto ar
cz:
	cb = 1
	goto au
av:
	ce = 27
	goto ax
ay:
	cg = J
	aZ = K
	goto u
az:
	cg = J
	aZ = K
	goto u
aA:
	kU = Fn11745(m, c, aY, 0)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	kW = *(*int32)(unsafe.Add(a, uint32(fQ)+12))
	fR = fQ
	fS = kW
	goto aB
aC:
	fT = 16
	base.MemoryCopy(m, fR+fS+fT, cf+fT, aX)
	goto aD
aE:
	kY = Fn11745(m, c, a0, 0)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	k0 = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	ch = fV
	fW = k0
	goto aF
aG:
	k3 = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	k4 = Fn28008(m, x, k3, y)
	a = m.M
	cz = k4
	goto aS
aH:
	if y-e < 0 {
		goto b
	}
	fZ = e - 2
	f0 = cj - e
	f1 = 1
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(a2)+16)))
	f2 = e - f1
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+f2))))
	ck = x
cA:
	ah = Fn28008(m, ck, k5, f0+f1-ck)
	a = m.M
	if ah == 0 {
		goto b
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+f2))))
	if k7 == k6 {
		goto cB
	}
cC:
	f7 = ah + 1
	if uint32(f7) <= uint32(f0) {
		ck = f7
		goto cA
	}
	goto b
cB:
	cl = 0
	if fZ == cl {
		cp = cl
		goto C
	}
	cm = a2 + 17
	cn = ah + 1
	f3 = fZ
cD:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	if f4 == f5 {
		goto cE
	}
	cp = f4 - f5
C:
	if cp == 0 {
		g = ah
		a4 = e
		cA = a1
		aj = y
		goto v
	}
	goto cC
cE:
	co = 1
	f6 = f3 - co
	if f6 != 0 {
		cm = cm + co
		cn = cn + co
		f3 = f6
		goto cD
	}
	cp = cl
	goto C
aI:
	O = cq
	goto f
aK:
	L = e
	cs = cq
cF:
	a3 = ag + cs
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	N = 2
	*(*int32)(unsafe.Add(a, uint32(j+k9<<(uint(N)%32)))) = L
	gc = 1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(a3+gc))))
	*(*int32)(unsafe.Add(a, uint32(j+la<<(uint(N)%32)))) = L - gc
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(a3+N))))
	*(*int32)(unsafe.Add(a, uint32(j+lb<<(uint(N)%32)))) = L - N
	gd = 3
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(a3+gd))))
	*(*int32)(unsafe.Add(a, uint32(j+lc<<(uint(N)%32)))) = L - gd
	ge = 4
	ct = cs + ge
	if e&-4 != ct {
		L = L - ge
		cs = ct
		goto cF
	}
	if gb == 0 {
		goto aN
	}
	cu = ct
	goto aL
aO:
	O = 0
	goto f
cG:
	O = gi
	goto f
aR:
	if e == ai {
		goto cH
	}
	gi = 0
	if z == cy {
		O = gi
		goto f
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(z+e))))
	lh = *(*int32)(unsafe.Add(a, uint32(j+lg<<2)))
	gj = z + lh
	if uint32(gj) <= uint32(cy) {
		z = gj
		goto aP
	}
	goto cG
cH:
	O = z
	goto f
m:
	gA = cC - al
	if gA != 0 {
		goto cI
	}
cJ:
	cN = *(*int32)(unsafe.Add(a, _consts[20]))
	ll = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	gB = ll + (a6 - al)
	lm = 0
	*(*uint8)(unsafe.Add(a, uint32(cN+gB)+16)) = uint8(lm)
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = gB
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
	gC = 16
	A = a7 + gC
	B = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	am = a8 + gC
	f = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	switch f {
	case 0:
		c5 = B
		c6 = f
		c7 = a7
		ap = A
		goto D
	case 1:
		goto cK
	default:
	}
	if uint32(B) < uint32(f) {
		goto g
	}
	cO = B + A
	if base.B2i32(1023 < uint32(B))&base.B2i32(9 <= uint32(f)) == 0 {
		goto cL
	}
	cV = 0
	ls = m.G0
	k = ls - 1024
	m.G0 = k
	gM = f - 1
	if uint32(cO-A) <= uint32(gM) {
		goto cM
	}
	r = f + 1
	cW = -1024
cN:
	s = k + cW
	*(*int32)(unsafe.Add(a, uint32(s+1052))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1048))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1044))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1040))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1036))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1032))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1028))) = r
	*(*int32)(unsafe.Add(a, uint32(s+1024))) = r
	gN = cW + 32
	if gN != 0 {
		cW = gN
		goto cN
	}
	gO = 3
	gP = f & gO
	if uint32(gO) <= uint32(gM) {
		goto cO
	}
	cZ = cV
cP:
	c0 = f - cZ
	c1 = am + cZ
	gT = gP
cQ:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*int32)(unsafe.Add(a, uint32(k+lx<<2))) = c0
	c2 = 1
	gU = gT - c2
	if gU != 0 {
		c0 = c0 - c2
		c1 = c1 + c2
		gT = gU
		goto cQ
	}
cR:
	c3 = cO - f
	if uint32(c3) < uint32(A) {
		goto cS
	}
	C = A
cT:
	ao = 0
cU:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(am+ao))))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(C+ao))))
	if ly != lz {
		goto cV
	}
	gV = ao + 1
	if f != gV {
		ao = gV
		goto cU
	}
	R = C
h:
	m.G0 = k + 1024
	c4 = R
cW:
	if c4 == 0 {
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, _consts[29]))
	lC = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(c)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+12))
	c5 = lC
	c6 = lE
	c7 = gY
	ap = c4
D:
	c8 = c6 + ap
	c9 = c7 + 16 + c5
	if uint32(c9) <= uint32(c8) {
		goto cX
	}
	da = c8
cY:
	ba = da + 1
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if lF == 62 {
		aq = ba
		goto E
	}
	if uint32(ba) < uint32(c9) {
		da = ba
		goto cY
	}
	aq = ba
E:
	gZ = c9 - aq
	if gZ != 0 {
		goto cZ
	}
c0:
	db = *(*int32)(unsafe.Add(a, _consts[29]))
	lG = *(*int32)(unsafe.Add(a, uint32(db)+12))
	g0 = lG + (ap - aq)
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = g0
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(g0+db)+16)) = uint8(lH)
	goto b
aV:
	gt = cB + 16
	if uint32(g-gt) < uint32(q) {
		a6 = g
		al = a5
		goto m
	}
	gu = g - q
	cI = 0
	if q == cI {
		cM = cI
		goto F
	}
	cJ = gu
	cK = gt
	gv = q
c1:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if gw == gx {
		goto c2
	}
	cM = gw - gx
F:
	if cM != 0 {
		goto c3
	}
	gz = gu
c4:
	a6 = gz
	al = a5
	goto m
c5:
	if aj-q == ak {
		goto aW
	}
	a6 = g
	al = g + q + ak
	goto m
aT:
	ak = a4
c6:
	cD = 0
	if q == cD {
		cH = cD
		goto G
	}
	cE = g + ak
	cF = cB + 16
	gm = q
c7:
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(cF))))
	if gn == gp {
		goto c8
	}
	cH = gn - gp
G:
	if cH == 0 {
		goto c5
	}
	gr = ak + 1
	gs = g + gr
	if uint32(gs) < uint32(cC) {
		ak = gr
		goto c6
	}
	a5 = gs
	goto aU
c8:
	cG = 1
	gq = gm - cG
	if gq != 0 {
		cE = cE + cG
		cF = cF + cG
		gm = gq
		goto c7
	}
	cH = cD
	goto G
c2:
	cL = 1
	gy = gv - cL
	if gy != 0 {
		cJ = cJ + cL
		cK = cK + cL
		gv = gy
		goto c1
	}
	cM = cI
	goto F
c3:
	gz = g
	goto c4
cI:
	base.MemoryCopy(m, a6, al, gA)
	goto cJ
g:
	g1 = *(*int32)(unsafe.Add(a, _consts[29]))
	if g1 != 0 {
		goto c9
	}
da:
	g2 = *(*int32)(unsafe.Add(a, _consts[20]))
	if g2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g2)+12)) = 0
	goto b
cK:
	ln = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	lo = Fn28008(m, A, ln, B)
	a = m.M
	c4 = lo
	goto cW
cL:
	if B-f < 0 {
		goto g
	}
	gD = f - 2
	gE = cO - f
	gF = 1
	lp = int32(*(*int8)(unsafe.Add(a, uint32(a8)+16)))
	gG = f - gF
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(am+gG))))
	cP = A
db:
	an = Fn28008(m, cP, lp, gE+gF-cP)
	a = m.M
	if an == 0 {
		goto g
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(an+gG))))
	if lr == lq {
		goto dc
	}
dd:
	gL = an + 1
	if uint32(gL) <= uint32(gE) {
		cP = gL
		goto db
	}
	goto g
dc:
	cQ = 0
	if gD == cQ {
		cU = cQ
		goto H
	}
	cR = a8 + 17
	cS = an + 1
	gH = gD
de:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gI == gJ {
		goto df
	}
	cU = gI - gJ
H:
	if cU == 0 {
		c5 = B
		c6 = f
		c7 = a7
		ap = an
		goto D
	}
	goto dd
df:
	cT = 1
	gK = gH - cT
	if gK != 0 {
		cR = cR + cT
		cS = cS + cT
		gH = gK
		goto de
	}
	cU = cQ
	goto H
cM:
	R = cV
	goto h
cO:
	P = f
	cX = cV
dg:
	a9 = am + cX
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	Q = 2
	*(*int32)(unsafe.Add(a, uint32(k+lt<<(uint(Q)%32)))) = P
	gQ = 1
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(a9+gQ))))
	*(*int32)(unsafe.Add(a, uint32(k+lu<<(uint(Q)%32)))) = P - gQ
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(a9+Q))))
	*(*int32)(unsafe.Add(a, uint32(k+lv<<(uint(Q)%32)))) = P - Q
	gR = 3
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(a9+gR))))
	*(*int32)(unsafe.Add(a, uint32(k+lw<<(uint(Q)%32)))) = P - gR
	gS = 4
	cY = cX + gS
	if f&-4 != cY {
		P = P - gS
		cX = cY
		goto dg
	}
	if gP == 0 {
		goto cR
	}
	cZ = cY
	goto cP
cS:
	R = 0
	goto h
dh:
	R = gW
	goto h
cV:
	if f == ao {
		goto di
	}
	gW = 0
	if C == c3 {
		R = gW
		goto h
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(C+f))))
	lB = *(*int32)(unsafe.Add(a, uint32(k+lA<<2)))
	gX = C + lB
	if uint32(gX) <= uint32(c3) {
		C = gX
		goto cT
	}
	goto dh
di:
	R = C
	goto h
cX:
	aq = c8
	goto E
cZ:
	base.MemoryCopy(m, ap, aq, gZ)
	goto c0
c9:
	*(*int32)(unsafe.Add(a, uint32(g1)+12)) = 0
	goto da
aX:
	*(*int32)(unsafe.Add(a, uint32(g3)+12)) = 0
	goto aY
aZ:
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if lI&64 != 0 {
		goto I
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	g5 = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g5
	if g5 != 0 {
		goto I
	}
	Fn9443(m, ar)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto a0
a1:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if lL&64 != 0 {
		goto J
	}
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	g6 = lM - 1
	*(*int32)(unsafe.Add(a, uint32(as))) = g6
	if g6 != 0 {
		goto J
	}
	Fn9443(m, as)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto a2
a3:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if lO&64 != 0 {
		goto K
	}
	lP = *(*int32)(unsafe.Add(a, uint32(at)))
	g7 = lP - 1
	*(*int32)(unsafe.Add(a, uint32(at))) = g7
	if g7 != 0 {
		goto K
	}
	Fn9443(m, at)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	goto a4
}
func Fn9391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fi, bN, f, bO, fj, fk, fl, fm, fn, bP, ab, fo, fp, t, fq, fr int32
	var fs, ft, fu, ac, C, fv, fw, fx, fy, fz, D, fA, fB, fC, fD, bQ int32
	var fE, fF, fG, bR, fH, fI, fJ, fK, fL, E, fM, fN, fO, fP, bS, fQ int32
	var fR, fS, bT, fT, fU, fV, ad, fW, fX, ae, fY, fZ, bU, f0, f1, bV int32
	var f2, f3, f4, af, f5, f6, f7, bW, f8, u, ag, ah, bX, bY, bZ, f9 int32
	var ai, ga, v, aj, b0, b1, b2, gb, gc, b3, gd, ge, b4, b5, b6, gf int32
	var gg, b7, gh, b8, gi, gj, ak, gk, w, b9, al, ca, gl, gm, gn, F int32
	var cb, gp, gq, am, gr, x, cc, an, cd, gs, gt, gu, gv, gw, ce, ao int32
	var gx, ap, cf, aq, y, G, H, gy, ar, gz, cg, as, gA, ch, at, gB int32
	var ci, gC, gD, au, cj, ck, cl, av, cm, cn, co, cp, cq, gE, gF, aw int32
	var gG, b, gH, e, d, cr, gI, gJ, gK, gL, gM, cs, ax, ct, cu, gN int32
	var gO, gP, gQ, cv, cw, gR, gS, gT, cx, cy, z, gU, gV, gW, gX, gY int32
	var A, gZ, g0, g1, g2, g3, g4, ay, g5, cz, cA, g6, g7, cB, g8, cC int32
	var g9, cD, cE, g, ha, hb, hc, hd, cF, he, hf, cG, hg, hh, cH, hi int32
	var hj, hk, az, hl, hm, cI, hn, ho, hp, aA, hq, hr, cJ, hs, ht, hu int32
	var cK, hv, cL, hw, hx, hy, hz, cM, hA, cN, cO, hB, hC, hD, cP, cQ int32
	var I, hE, hF, hG, hH, cR, hI, cS, hJ, hK, aB, hL, cT, cU, hM, hN int32
	var cV, hO, cW, hP, cX, cY, h, hQ, hR, hS, hT, cZ, hU, hV, c0, hW int32
	var hX, c1, hY, hZ, h0, h1, aC, h2, c2, c3, h3, h4, h5, c4, h6, aD int32
	var h7, h8, c5, h9, c6, c7, i, ia, ib, ic, id, c8, ie, ig, c9, ih int32
	var ii, ij, ik, aE, il, im, da, in, io, ip, db, iq, aF, ir, is, dc int32
	var it, dd, de, iu, iv, aG, iw, df, dg, ix, iy, dh, iz, di, iA, dj int32
	var dk, j, iB, iC, iD, iE, dl, iF, iG, dm, iH, iI, dn, iJ, iK, iL int32
	var aH, iM, iN, do, iO, iP, iQ, aI, iR, iS, dp, iT, iU, iV, dq, iW int32
	var dr, iX, iY, iZ, i0, aJ, i1, ds, dt, i2, i3, i4, du, i5, aK, i6 int32
	var i7, aL, i8, dv, dw, k, i9, aM, ja, jb, J, aN, dx, jc, jd, K int32
	var je, jf, jg, jh, aO, ji, jj, aP, jk, jl, dy, jm, dz, jn, aQ, jo int32
	var dA, jp, dB, dC, dD, jq, aR, L, aS, aT, N, jr, dE, dF, js, jt int32
	var ju, jv, aU, jw, dG, dH, jx, jy, jz, dI, jA, aV, jB, jC, aW, jD int32
	var dJ, dK, l, jE, aX, jF, jG, O, dL, dM, jH, jI, dN, jJ, jK, jL int32
	var jM, aY, jN, jO, aZ, jP, jQ, jR, dO, jS, a0, jT, jU, dP, dQ, jV int32
	var P, a1, Q, R, jW, dR, jX, jY, jZ, j0, a2, j1, dS, dT, j2, j3 int32
	var j4, dU, j5, a3, j6, j7, a4, j8, dV, dW, n, j9, a5, ka, kb, S int32
	var a6, dX, kc, kd, T, ke, kf, kg, kh, a7, ki, kj, a8, kk, kl, dY int32
	var km, dZ, kn, a9, ko, d0, kp, d1, d2, kq, U, ba, bb, V, bc, d3 int32
	var kr, ks, d4, kt, ku, kv, kw, bd, kx, d5, d6, ky, kz, kA, d7, kB int32
	var be, kC, kD, bf, kE, d8, d9, o, kF, bg, kG, kH, W, ea, eb, kI int32
	var kJ, ec, kK, kL, kM, kN, bh, kO, kP, bi, kQ, kR, kS, ed, kT, bj int32
	var kU, kV, ee, ef, kW, X, Y, bk, Z, bl, kX, kY, kZ, k0, k1, bm int32
	var k2, eg, eh, k3, k4, k5, ei, k6, bn, k7, k8, ej, k9, ek, el, p int32
	var la, lb, lc, ld, em, le, lf, en, lg, lh, li, lj, bo, lk, ll, eo int32
	var lm, ln, lo, ep, lp, bp, lq, lr, eq, ls, er, lt, lu, lv, lw, lx int32
	var bq, ly, es, et, lz, lA, lB, eu, lC, br, lD, lE, ev, lF, ew, ex int32
	var q, lG, lH, lI, lJ, ey, lK, lL, ez, lM, lN, lO, lP, bs, lQ, lR int32
	var eA, lS, lT, lU, eB, lV, bt, lW, lX, eC, lY, eD, lZ, eE, l5, l6 int32
	var bu, l7, eF, eG, l8, l9, ma, eH, mb, bv, mc, md, eI, me, eJ, eK int32
	var r, mf, mg, mh, mi, eL, mj, mk, eM, ml, mm, mn, mo, bw, mp, mq int32
	var eN, mr, ms, mt, eO, mu, bx, mv, mw, eP, mx, eQ, eR, my, mz, mA int32
	var mB, eS, mC, mD, by, mE, eT, eU, mF, mG, mH, eV, mI, bz, mJ, mK int32
	var eW, mL, eX, eY, s, mM, mN, mO, mP, eZ, mQ, mR, e0, mS, mT, mU int32
	var mV, bA, mW, mX, e1, mY, mZ, m0, e2, m1, bB, m2, m3, e3, m4, e4 int32
	var m5, e5, e6, m6, m7, m8, m9, na, e7, e8, e9, nb, nc, bC, nd, fa int32
	var ne, aa, nf, ng, nh, ni, bD, nj, nk, fb, nl, nm, nn, bE, no, np int32
	var fc, nq, nr, ns, fd, nt, fe, bF, nu, nv, ff, nw, nx, ny, bG, nz int32
	var nA, bH, bI, nB, nC, bJ, nD, bK, nE, nF, bL, bM, fg, c, B, fh int32
	var nG, nH, nI int64
	fi = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	bN = fi + l2<<5
	f = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	if f != 0 {
		goto W
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if 0 <= aw {
		goto X
	}
	fh = 0
Y:
	return fh
W:
	*(*int64)(unsafe.Add(a, uint32(l4))) = -9223372034707292161
	bO = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(bO)
	fj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if fj < bO {
		goto k
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f)+52)))
	if fk != 1 {
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if fl != 0 {
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fW = *(*int32)(unsafe.Add(a, uint32(f)+64))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	ae = ad + fX*24
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if fY&1 != 0 {
		goto aa
	}
	if l3 == 0 {
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if b8 < 0 {
		goto ab
	}
	ak = ad + b8*24
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if gk&1 != 0 {
		goto ac
	}
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(gn)
	F = -2147483648
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	cb = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cb < 0 {
		goto ad
	}
	am = ad + cb*24
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if gr&1 != 0 {
		goto ae
	}
	gu = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 2147483647
b:
	gE = *(*int32)(unsafe.Add(a, uint32(l4)))
	gF = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	return base.B2i32(gE <= gF)
k:
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ce = *(*int32)(unsafe.Add(a, uint32(gv+gw*56)+20))
	if ce == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gx = *(*int32)(unsafe.Add(a, uint32(f)+64))
	ap = 0
	cf = ce
	aq = 0
	y = gx
	G = 2147483647
	H = -2147483648
af:
	gy = *(*int32)(unsafe.Add(a, uint32(y)))
	ar = ao + gy*24
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if gz&1 != 0 {
		goto ag
	}
	if l3 == 0 {
		cm = ap
		cn = aq
		co = G
		cp = H
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(au)
	cj = au
	ck = -2147483648
	cl = 2147483647
	av = au
ai:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(av)
	cm = av
	cn = cj
	co = ck
	cp = cl
ah:
	cq = cf - 1
	if cq != 0 {
		ap = cm
		cf = cq
		aq = cn
		y = y + 4
		G = co
		H = cp
		goto af
	}
	goto b
Z:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(f)+64))
	bP = *(*int32)(unsafe.Add(a, uint32(fn)))
	ab = fm + bP*24
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if fo&1 != 0 {
		goto aj
	}
	if l3 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	fV = 257
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(fV)
	goto b
aj:
	fp = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = fp
	nG = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nG
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t != fq {
		goto b
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if fr != 0 {
		goto b
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if fs != 0 {
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if 0 <= ft {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if 0 <= fu {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(ac+bP<<5)+8))
	if C < 0 {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+C*28)+24)))
	switch fw - 34 {
	case 0, 2:
	case 1, 3:
		goto ak
	default:
		goto b
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	if fJ != 0 {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+C*36)))
	E = *(*int32)(unsafe.Add(a, uint32(ac+fL<<5)+16))
	if E == 0 {
		goto b
	}
	fM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 <= fM {
		goto b
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(E)+48))
	fP = *(*int32)(unsafe.Add(a, uint32(fN+fO*56)+20))
	if fP != 2 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(E)+64))
	fQ = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if fQ != l2 {
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = fR + fS*24
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+4)))
	if fT&1 == 0 {
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	if t <= fU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = t - 1
	goto b
ak:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if fx != 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	fz = *(*int32)(unsafe.Add(a, uint32(fy+C*36)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+fz<<5)+16))
	if D == 0 {
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 0 <= fA {
		goto b
	}
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(D)+48))
	fD = *(*int32)(unsafe.Add(a, uint32(fB+fC*56)+20))
	if fD != 2 {
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	fE = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if fE != l2 {
		goto b
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = fF + fG*24
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+4)))
	if fH&1 == 0 {
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if fI <= t {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = t + 1
	goto b
aa:
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = fZ
	nH = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nH
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if bU < 0 {
		goto al
	}
	if l3 == 0 {
		goto am
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	af = f4 + bU*24
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	if f5&1 == 0 {
		goto i
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if f6 == 1 {
		goto an
	}
	bW = 0
ao:
	f8 = bW & 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(f8)
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if base.B2i32(0 < u)&base.B2i32(u^2147483647 < ag) != 0 {
		goto i
	}
	if base.B2i32(u < 0)&base.B2i32(ag < -2147483648-u) != 0 {
		goto i
	}
	ah = u + ag
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bX < ah {
		goto aq
	}
	bY = bX
ar:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bY
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bZ < 0 {
		goto l
	}
	if l3 == 0 {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ai = f9 + bZ*24
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if ga&1 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if base.B2i32(0 < v)&base.B2i32(v^2147483647 < aj) != 0 {
		goto m
	}
	if base.B2i32(v < 0)&base.B2i32(aj < -2147483648-v) != 0 {
		goto m
	}
	b0 = aj + v
	b1 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b0 < b1 {
		goto as
	}
	b2 = b1
at:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = b2
m:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+17)))
	if gb == 1 {
		goto au
	}
	b3 = 0
av:
	gd = b3 & 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gd)
	goto b
l:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if b4 < b5 {
		goto aw
	}
	b6 = b5
ax:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = b6
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if gf == 1 {
		goto ay
	}
	b7 = 0
az:
	gh = b7 & 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gh)
	goto b
am:
	ge = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if 0 <= ge {
		goto b
	}
	goto l
al:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if f0 == 1 {
		goto aA
	}
	bV = 0
aB:
	f2 = bV & 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(f2)
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = f3
	goto ap
aA:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	bV = f1
	goto aB
an:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	bW = f7
	goto ao
aq:
	bY = ah
	goto ar
as:
	b2 = b0
	goto at
au:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	b3 = gc
	goto av
aw:
	b6 = b4
	goto ax
ay:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+9)))
	b7 = gg
	goto az
ab:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = gj
	goto h
ac:
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b9 = 0
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if base.B2i32(b9 < w)&base.B2i32(w^2147483647 < al) == b9 {
		goto aC
	}
aD:
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(gl)
	F = -2147483648
	goto h
aE:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(gm)
	F = w + al
	goto h
aC:
	ca = 0
	if base.B2i32(w < ca)&base.B2i32(al < -2147483648-w) == ca {
		goto aE
	}
	goto aD
ad:
	gp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gq)
	goto b
ae:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cc = 0
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if base.B2i32(cc < x)&base.B2i32(x^2147483647 < an) == cc {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 2147483647
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gs)
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = an + x
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(am)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(gt)
	goto b
aF:
	cd = 0
	if base.B2i32(x < cd)&base.B2i32(an < -2147483648-x) == cd {
		goto aH
	}
	goto aG
ag:
	cg = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if G < cg {
		goto aI
	}
	as = cg
aJ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = as
	gA = *(*int32)(unsafe.Add(a, uint32(y)))
	ch = *(*int32)(unsafe.Add(a, uint32(ao+gA*24)+12))
	if ch < H {
		goto aK
	}
	at = ch
aL:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = at
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+16)))
	ci = aq | gB
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(ci)
	gC = *(*int32)(unsafe.Add(a, uint32(y)))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(ao+gC*24)+17)))
	cj = ci
	ck = as
	cl = at
	av = ap | gD
	goto ai
aI:
	as = G
	goto aJ
aK:
	at = H
	goto aL
X:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	b = gG + aw*28
	gH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = gH + aw*36
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(l4)+8)) = uint16(d)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	switch cr - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 8, 9, 10:
		goto aM
	default:
		c = d
	case 12:
		goto aN
	case 21:
		goto aO
	case 22, 23, 24, 26, 27, 28:
		goto aP
	case 25:
		goto aQ
	case 30, 151, 166, 168:
		goto aR
	case 33:
		goto aS
	case 34:
		goto aT
	case 35:
		goto aU
	case 36:
		goto aV
	case 50:
		goto aW
	case 59, 128, 129, 130:
		goto aX
	case 62, 63:
		goto aY
	case 74, 75:
		goto aZ
	case 116:
		goto a0
	case 120:
		goto a1
	case 136:
		goto a2
	case 170:
		goto a3
	case 189:
		goto a4
	}
a:
	B = c
g:
	fh = B
	goto Y
c:
	c = 1
	goto a
j:
	fg = -1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bL ^ fg
	*(*int32)(unsafe.Add(a, uint32(l4))) = bM ^ fg
	goto c
n:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if nB == 4 {
		goto a5
	}
	bJ = -2147483648
a6:
	if cs == 0 {
		goto a7
	}
	bK = bI
a8:
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+8)))
	if nE != 4 {
		bL = bJ
		bM = 2147483647
		goto j
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = bJ
	bM = nF
	goto j
o:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+8)))
	if nu == 4 {
		goto a9
	}
	ff = -2147483648
ba:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ff
	if cM != 0 {
		goto bb
	}
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = nx + ny<<4
bc:
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+8)))
	if nz != 4 {
		goto bd
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = nA
	goto c
p:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(fe)
	goto c
q:
	fe = 1
	goto p
r:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+8)))
	if nj == 4 {
		goto be
	}
	fb = -2147483648
bf:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fb
	if aB != 0 {
		goto bg
	}
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	nn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = nm + nn<<4
bh:
	no = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+8)))
	if no == 4 {
		goto bi
	}
	fc = 2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = fc
	if aB != 0 {
		goto bk
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = nr + ns<<4
bl:
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+8)))
	if nt == 4 {
		fe = 0
		goto p
	}
	goto q
bm:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(nh != 4))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = ni
	goto r
aX:
	na = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if na != l2 {
		c = d
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[52]))
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+e7<<2+132)))
	if e8 == 0 {
		c = d
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+64))
	if e9 == 0 {
		c = d
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	nc = base.I32_div_s(b-nb, int32(7))
	bC = *(*int32)(unsafe.Add(a, uint32(e9+nc)))
	if bC == 0 {
		c = d
		goto a
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+27)))
	if nd != 0 {
		c = d
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	if ne != 2 {
		c = d
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(fa+e7<<2+132)))
	if aa == 0 {
		c = d
		goto a
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+72)))
	if nf&1 == 0 {
		c = d
		goto a
	}
	ng = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = ng
	nI = *(*int64)(unsafe.Add(a, uint32(aa)+76))
	*(*int64)(unsafe.Add(a, uint32(l4))) = nI
	goto c
a4:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	goto c
a3:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372032559808512
	goto c
a1:
	m9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if m9 != l2 {
		c = d
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	goto c
aY:
	m5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if m5 != l2 {
		c = d
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e5 == 0 {
		c = d
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(m6) < uint32(e6) {
		c = d
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(e5+e6*20-12)))
	if m7&262141 != 16 {
		c = d
		goto a
	}
	m8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(m8)
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	goto c
a2:
	mB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if mB != l2 {
		c = d
		goto a
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if 29 < uint32(eS) {
		c = d
		goto a
	}
	if int32(1)<<(uint(eS)%32)&998244352 == 0 {
		c = d
		goto a
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch mC {
	case 0:
		c = d
		goto a
	case 1:
		goto bn
	default:
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eX == 0 {
		c = d
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	if eY < 0 {
		c = d
		goto a
	}
	s = eX + eY*24
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if mM&1 == 0 {
		c = d
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = mN
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if mO&1 != 0 {
		goto bo
	}
	eZ = 2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eZ
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if mQ&1 != 0 {
		goto bq
	}
	e0 = 1
br:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(e0)
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if mS&1 == 0 {
		goto s
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(mT)
	goto c
aQ:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	switch eR - 8 {
	case 0, 4:
		c = d
		goto a
	default:
	}
	my = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != my {
		goto bs
	}
bt:
	mA = Fn9379(m, l0, l1, b, e, eR&255, l4)
	a = m.M
	B = mA
	goto g
aP:
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if lZ != l2 {
		c = d
		goto a
	}
	eE = 1
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	switch l5 {
	case 0:
		c = eE
		goto a
	case 1:
		goto bu
	default:
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if eJ == 0 {
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if eK < 0 {
		goto c
	}
	r = eJ + eK*24
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if mf&1 == 0 {
		c = eE
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = mg
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if mh&1 != 0 {
		goto bv
	}
	eL = 2147483647
bw:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eL
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if mj&1 != 0 {
		goto bx
	}
	eM = 1
by:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(eM)
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ml&1 == 0 {
		goto t
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(mm)
	goto c
aO:
	lt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if lt == l2 {
		goto u
	}
	lu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if lu == l2 {
		goto u
	}
	lv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if lv != l2 {
		c = d
		goto a
	}
u:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	switch lw {
	case 0:
		c = d
		goto a
	case 1:
		goto bz
	default:
	}
	ew = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ew == 0 {
		c = d
		goto a
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ex < 0 {
		c = d
		goto a
	}
	q = ew + ex*24
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lG&1 == 0 {
		c = d
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = lH
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lI&1 != 0 {
		goto bA
	}
	ey = 2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ey
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lK&1 != 0 {
		goto bC
	}
	ez = 1
bD:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(ez)
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if lM&1 == 0 {
		goto v
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(lN)
	goto c
aZ:
	kZ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if kZ != l2 {
		c = d
		goto a
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch k0 {
	case 0:
		c = d
		goto a
	case 1:
		goto bE
	default:
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ek == 0 {
		c = d
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(e)))
	if el < 0 {
		c = d
		goto a
	}
	p = ek + el*24
	la = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if la&1 == 0 {
		c = d
		goto a
	}
	lb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = lb
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if lc&1 != 0 {
		goto bF
	}
	em = 2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = em
	le = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if le&1 != 0 {
		goto bH
	}
	en = 1
bI:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(en)
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if lg&1 == 0 {
		goto w
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(lh)
	goto c
aV:
	kt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != kt {
		goto bJ
	}
bK:
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch kv {
	case 0:
		c = d
		goto a
	case 1:
		goto bL
	default:
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d8 == 0 {
		c = d
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d9 < 0 {
		c = d
		goto a
	}
	o = d8 + d9*24
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if kF&1 == 0 {
		c = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bg
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if kG&1 != 0 {
		goto bM
	}
	W = 2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = W
	ea = 1
	eb = l4 + 4
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if kI&ea != 0 {
		goto bO
	}
	ec = 1
bP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(ec)
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if kK&1 == 0 {
		X = W
		Y = ea
		bk = eb
		Z = bg
		goto x
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	X = W
	Y = kL
	bk = eb
	Z = bg
x:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Y)
	bl = 1
	kX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if kX == l2 {
		c = bl
		goto a
	}
	if Z != -2147483648 {
		goto bQ
	}
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(kY)
bR:
	if X == -2147483648 {
		c = bl
		goto a
	}
	if Y&1 != 0 {
		c = bl
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = X - 1
	goto c
aU:
	jX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != jX {
		goto bS
	}
bT:
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch jZ {
	case 0:
		c = d
		goto a
	case 1:
		goto bU
	default:
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dV == 0 {
		c = d
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if dW < 0 {
		c = d
		goto a
	}
	n = dV + dW*24
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if j9&1 == 0 {
		c = d
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = a5
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ka&1 != 0 {
		goto bV
	}
	S = 2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = S
	a6 = 1
	dX = l4 + 4
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if kc&a6 != 0 {
		goto bX
	}
	T = a6
bY:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(T)
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ke&1 == 0 {
		U = S
		ba = T
		bb = a6
		V = a5
		bc = dX
		goto y
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	U = S
	ba = T
	bb = kf
	V = a5
	bc = dX
y:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(bb)
	d3 = 1
	kr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if kr == l2 {
		c = d3
		goto a
	}
	if U != 2147483647 {
		goto bZ
	}
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(ks)
b0:
	if (base.B2i32(V == 2147483647)|ba)&1 != 0 {
		c = d3
		goto a
	}
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = V + d4
	B = d4
	goto g
aT:
	js = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != js {
		goto b1
	}
b2:
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch ju {
	case 0:
		c = d
		goto a
	case 1:
		goto b3
	default:
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dJ == 0 {
		c = d
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(e)))
	if dK < 0 {
		c = d
		goto a
	}
	l = dJ + dK*24
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jE&1 == 0 {
		c = d
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jF&1 != 0 {
		goto b4
	}
	O = 2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = O
	dL = 1
	dM = l4 + 4
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jH&dL != 0 {
		goto b6
	}
	dN = 1
b7:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(dN)
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if jJ&1 == 0 {
		P = aX
		a1 = dM
		Q = dL
		R = O
		goto z
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	P = aX
	a1 = dM
	Q = jK
	R = O
z:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(Q)
	if P != -2147483648 {
		goto b8
	}
	jW = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(jW)
b9:
	dR = 1
	if R == -2147483648 {
		c = dR
		goto a
	}
	if Q&1 != 0 {
		c = dR
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = R - 1
	goto c
aS:
	iX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 != iX {
		goto ca
	}
cb:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch iZ {
	case 0:
		c = d
		goto a
	case 1:
		goto cc
	default:
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dv == 0 {
		c = d
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)))
	if dw < 0 {
		c = d
		goto a
	}
	k = dv + dw*24
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if i9&1 == 0 {
		c = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aM
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ja&1 != 0 {
		goto cd
	}
	J = 2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = J
	aN = 1
	dx = l4 + 4
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if jc&aN != 0 {
		goto cf
	}
	K = aN
cg:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(K)
	je = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if je&1 == 0 {
		aR = dx
		L = aM
		aS = K
		aT = aN
		N = J
		goto A
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	aR = dx
	L = aM
	aS = K
	aT = jf
	N = J
A:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(aT)
	if N != 2147483647 {
		goto ch
	}
	jr = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(jr)
ci:
	dE = 1
	if (base.B2i32(L == 2147483647)|aS)&dE != 0 {
		c = dE
		goto a
	}
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = L + dF
	B = dF
	goto g
a0:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if de != l2 {
		c = d
		goto a
	}
	if de < 0 {
		c = d
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch iu {
	case 0:
		c = d
		goto a
	case 1:
		goto cj
	default:
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if dj == 0 {
		c = d
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)))
	if dk < 0 {
		c = d
		goto a
	}
	j = dj + dk*24
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iB&1 == 0 {
		c = d
		goto a
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(iC)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iD&1 != 0 {
		goto ck
	}
	dl = -2147483648
cl:
	*(*int32)(unsafe.Add(a, uint32(l4))) = dl
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iF&1 != 0 {
		goto cm
	}
	dm = 2147483647
cn:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dm
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if iH&1 == 0 {
		goto B
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(iI)
	goto c
aR:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if cS != l2 {
		goto d
	}
	if cS < 0 {
		goto d
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch hJ {
	case 0:
		goto d
	case 1:
		goto co
	default:
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cX == 0 {
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(e)))
	if cY < 0 {
		goto d
	}
	h = cX + cY*24
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if hQ&1 == 0 {
		goto d
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(hR)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if hS&1 != 0 {
		goto cp
	}
	cZ = -2147483648
cq:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cZ
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if hU&1 != 0 {
		goto cr
	}
	c0 = 2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c0
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if hW&1 == 0 {
		goto q
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(hX)
	goto c
aW:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l2 == g2 {
		goto ct
	}
	hw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hw != l2 {
		c = d
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hx != 4 {
		c = d
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch hy {
	case 0:
		goto e
	case 1:
		goto cu
	default:
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cP == 0 {
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ < 0 {
		goto e
	}
	I = cP + cQ*24
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if hE&1 == 0 {
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = hF
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if hG&1 == 0 {
		goto cv
	}
	hH = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = hH
	goto c
aN:
	gK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gK != l2 {
		c = d
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch gL {
	case 0:
		c = d
		goto a
	case 1:
		goto cw
	default:
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cx == 0 {
		c = d
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if cy < 0 {
		c = d
		goto a
	}
	z = cx + cy*24
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if gU&1 == 0 {
		c = d
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if gV != 0 {
		goto f
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(z)+17)))
	if gW != 0 {
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bL = gX
	bM = gY
	goto j
aM:
	gI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gI != l2 {
		c = d
		goto a
	}
	gJ = Fn9379(m, l0, l1, b, e, cr, l4)
	a = m.M
	B = gJ
	goto g
f:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	goto c
cx:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if gZ != 4 {
		c = d
		goto a
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if g0 != 4 {
		goto f
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if g1 == 4 {
		bH = A
		bI = A
		goto n
	}
	goto f
cw:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = gM & 33554432
	if cs != 0 {
		goto cx
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = 4
	cu = ax << (uint(ct) % 32)
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(cu+gN)+8)))
	if gO != ct {
		c = d
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP+cu)+8)))
	if gQ != 4 {
		goto f
	}
	cv = 4
	cw = ax << (uint(cv) % 32)
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(cw+gR)+8)))
	if gS != cv {
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bH = gT + cw
	bI = ax
	goto n
ct:
	if l2 < 0 {
		c = d
		goto a
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch g3 {
	case 0:
		c = d
		goto a
	case 1:
		goto cy
	default:
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if cD == 0 {
		c = d
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if cE < 0 {
		c = d
		goto a
	}
	g = cD + cE*24
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ha&1 == 0 {
		c = d
		goto a
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(hb)
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if hc&1 != 0 {
		goto cz
	}
	cF = -2147483648
cA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cF
	he = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if he&1 != 0 {
		goto cB
	}
	cG = 2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cG
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if hg&1 == 0 {
		goto C
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(hh)
	goto c
D:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(cL)
	goto c
C:
	cL = 1
	goto D
E:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(az)+8)))
	if hl == 4 {
		goto cD
	}
	cI = -2147483648
cE:
	*(*int32)(unsafe.Add(a, uint32(l4))) = cI
	if ay != 0 {
		goto cF
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = ho + hp<<4
cG:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+8)))
	if hq == 4 {
		goto cH
	}
	cJ = 2147483647
cI:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = cJ
	if ay != 0 {
		goto cJ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = ht + hu<<4
cK:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+8)))
	if hv == 4 {
		cL = 0
		goto D
	}
	goto C
cL:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+8)))
	if hi != 4 {
		c = d
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(hj != 4))
	hk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = hk
	goto E
cy:
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = g4 & 33554432
	if ay != 0 {
		goto cL
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cz = 4
	cA = g5 << (uint(cz) % 32)
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(cA+g6)+8)))
	if g7 != cz {
		c = d
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(cB+cA)+8)))
	cC = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(g8 != cC))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = cB + g9<<(uint(cC)%32)
	goto E
cz:
	hd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = hd
	goto cA
cB:
	hf = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cG = hf
	goto cC
cD:
	hm = *(*int32)(unsafe.Add(a, uint32(az)))
	cI = hm
	goto cE
cF:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = hn
	goto cG
cH:
	hr = *(*int32)(unsafe.Add(a, uint32(aA)))
	cJ = hr
	goto cI
cJ:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = hs
	goto cK
e:
	*(*int64)(unsafe.Add(a, uint32(l4))) = 9223372034707292160
	goto c
cM:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+8)))
	if hI == 4 {
		bF = cR
		goto o
	}
	goto e
cu:
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cM = hz & 33554432
	if cM != 0 {
		goto cM
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = 4
	cO = hA << (uint(cN) % 32)
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(cO+hB)+8)))
	if hC != cN {
		goto e
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bF = hD + cO
	goto o
cv:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 2147483647
	goto c
d:
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hZ != l2 {
		c = d
		goto a
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	switch h0 {
	case 0:
		c = d
		goto a
	case 1:
		goto cN
	default:
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if c6 == 0 {
		c = d
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c7 < 0 {
		c = d
		goto a
	}
	i = c6 + c7*24
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ia&1 == 0 {
		c = d
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = ib
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ic&1 != 0 {
		goto cO
	}
	c8 = 2147483647
cP:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = c8
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ie&1 != 0 {
		goto cQ
	}
	c9 = 1
cR:
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(c9)
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ih&1 == 0 {
		goto F
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(ii)
	goto c
cS:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+8)))
	if hY == 4 {
		goto bm
	}
	goto d
co:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = hK & 33554432
	if aB != 0 {
		goto cS
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = 4
	cU = hL << (uint(cT) % 32)
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(cU+hM)+8)))
	if hN != cT {
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(cV+cU)+8)))
	cW = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(hO != cW))
	hP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = cV + hP<<(uint(cW)%32)
	goto r
cp:
	hT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cZ = hT
	goto cq
cr:
	hV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c0 = hV
	goto cs
G:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(dd)
	goto c
F:
	dd = 1
	goto G
H:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+8)))
	if il == 4 {
		goto cT
	}
	da = 2147483647
cU:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = da
	if aC != 0 {
		goto cV
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = 4
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(db+iq<<(uint(aF)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(ir != aF))
	is = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = db + is<<(uint(aF)%32)
cW:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+8)))
	if it == 4 {
		dd = 0
		goto G
	}
	goto F
cX:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = ij + ik<<4
	goto H
cN:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = h1 & 33554432
	if aC == 0 {
		goto cY
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4)+8)))
	if h6 != 4 {
		c = d
		goto a
	}
	aD = c4
cZ:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+8)))
	if h7 == 4 {
		goto c0
	}
	c5 = -2147483648
c1:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c5
	if aC == 0 {
		goto cX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aE = h9
	goto H
cY:
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c2 = 4
	c3 = h2 << (uint(c2) % 32)
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3+h3)+8)))
	if h4 != c2 {
		c = d
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aD = h5 + c3
	goto cZ
c0:
	h8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	c5 = h8
	goto c1
cO:
	id = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = id
	goto cP
cQ:
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	c9 = ig
	goto cR
cT:
	im = *(*int32)(unsafe.Add(a, uint32(aE)))
	da = im
	goto cU
cV:
	in = *(*int32)(unsafe.Add(a, uint32(b)+4))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(io != 4))
	ip = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dc = ip
	goto cW
I:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(dr)
	goto c
B:
	dr = 1
	goto I
J:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+8)))
	if iM == 4 {
		goto c2
	}
	do = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(l4))) = do
	if aG != 0 {
		goto c4
	}
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = iP + iQ<<4
c5:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+8)))
	if iR == 4 {
		goto c6
	}
	dp = 2147483647
c7:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = dp
	if aG != 0 {
		goto c8
	}
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = iU + iV<<4
c9:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+8)))
	if iW == 4 {
		dr = 0
		goto I
	}
	goto B
da:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+8)))
	if iJ != 4 {
		c = d
		goto a
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(iK != 4))
	iL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = iL
	goto J
cj:
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aG = iv & 33554432
	if aG != 0 {
		goto da
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	df = 4
	dg = iw << (uint(df) % 32)
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(dg+ix)+8)))
	if iy != df {
		c = d
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(dh+dg)+8)))
	di = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(iz != di))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = dh + iA<<(uint(di)%32)
	goto J
ck:
	iE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dl = iE
	goto cl
cm:
	iG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dm = iG
	goto cn
c2:
	iN = *(*int32)(unsafe.Add(a, uint32(aH)))
	do = iN
	goto c3
c4:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = iO
	goto c5
c6:
	iS = *(*int32)(unsafe.Add(a, uint32(aI)))
	dp = iS
	goto c7
c8:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dq = iT
	goto c9
ca:
	iY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if iY != l2 {
		c = d
		goto a
	}
	goto cb
K:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if ji == 4 {
		goto db
	}
	aP = 2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aP
	if aJ != 0 {
		goto dd
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = 4
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(dz+jn<<(uint(aQ)%32))+8)))
	dA = base.B2i32(jo != aQ)
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(dA)
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = dA
	dC = dz + jp<<(uint(aQ)%32)
de:
	dD = 4
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+8)))
	aR = l4 + dD
	L = aL
	aS = dB
	aT = base.B2i32(jq != dD)
	N = aP
	goto A
df:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = jg + jh<<4
	goto K
cc:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = i0 & 33554432
	if aJ == 0 {
		goto dg
	}
	du = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(du)+8)))
	if i5 != 4 {
		c = d
		goto a
	}
	aK = du
dh:
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	if i6 == 4 {
		goto di
	}
	aL = -2147483648
dj:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aL
	if aJ == 0 {
		goto df
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aO = i8
	goto K
dg:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ds = 4
	dt = i1 << (uint(ds) % 32)
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(dt+i2)+8)))
	if i3 != ds {
		c = d
		goto a
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aK = i4 + dt
	goto dh
di:
	i7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = i7
	goto dj
cd:
	jb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	J = jb
	goto ce
cf:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	K = jd
	goto cg
db:
	jj = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = jj
	goto dc
dd:
	jk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+8)))
	dy = base.B2i32(jl != 4)
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(dy)
	jm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dB = dy
	dC = jm
	goto de
ch:
	*(*int32)(unsafe.Add(a, uint32(aR))) = N + 1
	goto ci
b1:
	jt = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if jt != l2 {
		c = d
		goto a
	}
	goto b2
L:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+8)))
	if jN == 4 {
		goto dk
	}
	aZ = 2147483647
dl:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = aZ
	if aU != 0 {
		goto dm
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = 4
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(dO+jS<<(uint(a0)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(jT != a0))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = dO + jU<<(uint(a0)%32)
dn:
	dQ = 4
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+8)))
	P = aW
	a1 = l4 + dQ
	Q = base.B2i32(jV != dQ)
	R = aZ
	goto z
do:
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = jL + jM<<4
	goto L
b3:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = jv & 33554432
	if aU == 0 {
		goto dp
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(dI)+8)))
	if jA != 4 {
		c = d
		goto a
	}
	aV = dI
dq:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+8)))
	if jB == 4 {
		goto dr
	}
	aW = -2147483648
ds:
	*(*int32)(unsafe.Add(a, uint32(l4))) = aW
	if aU == 0 {
		goto do
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = jD
	goto L
dp:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dG = 4
	dH = jw << (uint(dG) % 32)
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(dH+jx)+8)))
	if jy != dG {
		c = d
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aV = jz + dH
	goto dq
dr:
	jC = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = jC
	goto ds
b4:
	jG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = jG
	goto b5
b6:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	dN = jI
	goto b7
dk:
	jO = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = jO
	goto dl
dm:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(jP)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(jQ != 4))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = jR
	goto dn
b8:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P - 1
	goto b9
bS:
	jY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if jY != l2 {
		c = d
		goto a
	}
	goto bT
M:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+8)))
	if ki == 4 {
		goto dt
	}
	a8 = 2147483647
du:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = a8
	if a2 != 0 {
		goto dv
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = 4
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+kn<<(uint(a9)%32))+8)))
	d0 = base.B2i32(ko != a9)
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(d0)
	kp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d1 = d0
	d2 = dZ + kp<<(uint(a9)%32)
dw:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(d2)+8)))
	U = a8
	ba = d1
	bb = base.B2i32(kq != 4)
	V = a4
	bc = l4 + 4
	goto y
dx:
	kg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = kg + kh<<4
	goto M
bU:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = j0 & 33554432
	if a2 == 0 {
		goto dy
	}
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+8)))
	if j5 != 4 {
		c = d
		goto a
	}
	a3 = dU
dz:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+8)))
	if j6 == 4 {
		goto dA
	}
	a4 = -2147483648
dB:
	*(*int32)(unsafe.Add(a, uint32(l4))) = a4
	if a2 == 0 {
		goto dx
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = j8
	goto M
dy:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dS = 4
	dT = j1 << (uint(dS) % 32)
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(dT+j2)+8)))
	if j3 != dS {
		c = d
		goto a
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	a3 = j4 + dT
	goto dz
dA:
	j7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = j7
	goto dB
bV:
	kb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	S = kb
	goto bW
bX:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	T = kd
	goto bY
dt:
	kj = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = kj
	goto du
dv:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk)+8)))
	dY = base.B2i32(kl != 4)
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(dY)
	km = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d1 = dY
	d2 = km
	goto dw
bZ:
	*(*int32)(unsafe.Add(a, uint32(bc))) = U + 1
	goto b0
bJ:
	ku = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ku != l2 {
		c = d
		goto a
	}
	goto bK
N:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	if kO == 4 {
		goto dC
	}
	bi = 2147483647
dD:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = bi
	if bd != 0 {
		goto dE
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bj = 4
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(ed+kT<<(uint(bj)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(kU != bj))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = ed + kV<<(uint(bj)%32)
dF:
	ef = 4
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(ee)+8)))
	X = bi
	Y = base.B2i32(kW != ef)
	bk = l4 + ef
	Z = bf
	goto x
dG:
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = kM + kN<<4
	goto N
bL:
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bd = kw & 33554432
	if bd == 0 {
		goto dH
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+8)))
	if kB != 4 {
		c = d
		goto a
	}
	be = d7
dI:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(be)+8)))
	if kC == 4 {
		goto dJ
	}
	bf = -2147483648
dK:
	*(*int32)(unsafe.Add(a, uint32(l4))) = bf
	if bd == 0 {
		goto dG
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bh = kE
	goto N
dH:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d5 = 4
	d6 = kx << (uint(d5) % 32)
	ky = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(d6+ky)+8)))
	if kz != d5 {
		c = d
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	be = kA + d6
	goto dI
dJ:
	kD = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = kD
	goto dK
bM:
	kH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = kH
	goto bN
bO:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	ec = kJ
	goto bP
dC:
	kP = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = kP
	goto dD
dE:
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(kQ)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(kR != 4))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ee = kS
	goto dF
bQ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = Z - 1
	goto bR
O:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(er)
	goto c
w:
	er = 1
	goto O
P:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if lk == 4 {
		goto dL
	}
	eo = 2147483647
dM:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eo
	if bm != 0 {
		goto dN
	}
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bp = 4
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+lp<<(uint(bp)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(lq != bp))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = ep + lr<<(uint(bp)%32)
dO:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(eq)+8)))
	if ls == 4 {
		er = 0
		goto O
	}
	goto w
dP:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = li + lj<<4
	goto P
bE:
	k1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = k1 & 33554432
	if bm == 0 {
		goto dQ
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+8)))
	if k6 != 4 {
		c = d
		goto a
	}
	bn = ei
dR:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+8)))
	if k7 == 4 {
		goto dS
	}
	ej = -2147483648
dT:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ej
	if bm == 0 {
		goto dP
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bo = k9
	goto P
dQ:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eg = 4
	eh = k2 << (uint(eg) % 32)
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(eh+k3)+8)))
	if k4 != eg {
		c = d
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bn = k5 + eh
	goto dR
dS:
	k8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	ej = k8
	goto dT
bF:
	ld = *(*int32)(unsafe.Add(a, uint32(p)+12))
	em = ld
	goto bG
bH:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	en = lf
	goto bI
dL:
	ll = *(*int32)(unsafe.Add(a, uint32(bo)))
	eo = ll
	goto dM
dN:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(ln != 4))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = lo
	goto dO
Q:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(eD)
	goto c
v:
	eD = 1
	goto Q
R:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+8)))
	if lQ == 4 {
		goto dU
	}
	eA = 2147483647
dV:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eA
	if bq != 0 {
		goto dW
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bt = 4
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(eB+lV<<(uint(bt)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(lW != bt))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eC = eB + lX<<(uint(bt)%32)
dX:
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(eC)+8)))
	if lY == 4 {
		eD = 0
		goto Q
	}
	goto v
dY:
	lO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = lO + lP<<4
	goto R
bz:
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bq = lx & 33554432
	if bq == 0 {
		goto dZ
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+8)))
	if lC != 4 {
		c = d
		goto a
	}
	br = eu
d0:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(br)+8)))
	if lD == 4 {
		goto d1
	}
	ev = -2147483648
d2:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ev
	if bq == 0 {
		goto dY
	}
	lF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bs = lF
	goto R
dZ:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+8))
	es = 4
	et = ly << (uint(es) % 32)
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(et+lz)+8)))
	if lA != es {
		c = d
		goto a
	}
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	br = lB + et
	goto d0
d1:
	lE = *(*int32)(unsafe.Add(a, uint32(br)))
	ev = lE
	goto d2
bA:
	lJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ey = lJ
	goto bB
bC:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	ez = lL
	goto bD
dU:
	lR = *(*int32)(unsafe.Add(a, uint32(bs)))
	eA = lR
	goto dV
dW:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(lS)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(lT != 4))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eC = lU
	goto dX
S:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(eQ)
	goto c
t:
	eQ = 1
	goto S
T:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+8)))
	if mp == 4 {
		goto d3
	}
	eN = 2147483647
d4:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = eN
	if bu != 0 {
		goto d5
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bx = 4
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(eO+mu<<(uint(bx)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(mv != bx))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eP = eO + mw<<(uint(bx)%32)
d6:
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(eP)+8)))
	if mx == 4 {
		eQ = 0
		goto S
	}
	goto t
d7:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = mn + mo<<4
	goto T
bu:
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bu = l6 & 33554432
	if bu == 0 {
		goto d8
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(eH)+8)))
	if mb != 4 {
		goto c
	}
	bv = eH
d9:
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+8)))
	if mc == 4 {
		goto ea
	}
	eI = -2147483648
eb:
	*(*int32)(unsafe.Add(a, uint32(l4))) = eI
	if bu == 0 {
		goto d7
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = me
	goto T
d8:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eF = 4
	eG = l7 << (uint(eF) % 32)
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(eG+l8)+8)))
	if l9 != eF {
		goto c
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bv = ma + eG
	goto d9
ea:
	md = *(*int32)(unsafe.Add(a, uint32(bv)))
	eI = md
	goto eb
bv:
	mi = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eL = mi
	goto bw
bx:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	eM = mk
	goto by
d3:
	mq = *(*int32)(unsafe.Add(a, uint32(bw)))
	eN = mq
	goto d4
d5:
	mr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(mr)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(ms != 4))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eP = mt
	goto d6
bs:
	mz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if mz != l2 {
		c = d
		goto a
	}
	goto bt
U:
	*(*uint8)(unsafe.Add(a, uint32(l4)+9)) = uint8(e4)
	goto c
s:
	e4 = 1
	goto U
V:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+8)))
	if mW == 4 {
		goto ec
	}
	e1 = 2147483647
ed:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = e1
	if by != 0 {
		goto ee
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bB = 4
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(e2+m1<<(uint(bB)%32))+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(m2 != bB))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e3 = e2 + m3<<(uint(bB)%32)
ef:
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+8)))
	if m4 == 4 {
		e4 = 0
		goto U
	}
	goto s
eg:
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = mU + mV<<4
	goto V
bn:
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = mD & 33554432
	if by == 0 {
		goto eh
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+8)))
	if mI != 4 {
		c = d
		goto a
	}
	bz = eV
ei:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+8)))
	if mJ == 4 {
		goto ej
	}
	eW = -2147483648
ek:
	*(*int32)(unsafe.Add(a, uint32(l4))) = eW
	if by == 0 {
		goto eg
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bA = mL
	goto V
eh:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eT = 4
	eU = mE << (uint(eT) % 32)
	mF = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(eU+mF)+8)))
	if mG != eT {
		c = d
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bz = mH + eU
	goto ei
ej:
	mK = *(*int32)(unsafe.Add(a, uint32(bz)))
	eW = mK
	goto ek
bo:
	mP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eZ = mP
	goto bp
bq:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	e0 = mR
	goto br
ec:
	mX = *(*int32)(unsafe.Add(a, uint32(bA)))
	e1 = mX
	goto ed
ee:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+8)))
	*(*uint8)(unsafe.Add(a, uint32(l4)+8)) = uint8(base.B2i32(mZ != 4))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e3 = m0
	goto ef
be:
	nk = *(*int32)(unsafe.Add(a, uint32(bD)))
	fb = nk
	goto bf
bg:
	nl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bE = nl
	goto bh
bi:
	np = *(*int32)(unsafe.Add(a, uint32(bE)))
	fc = np
	goto bj
bk:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fd = nq
	goto bl
a9:
	nv = *(*int32)(unsafe.Add(a, uint32(bF)))
	ff = nv
	goto ba
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bG = nw
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 2147483647
	goto c
a5:
	nC = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = nC
	goto a6
a7:
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	bK = nD + bI<<4
	goto a8
}
func Fn10122(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if c&64 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b != 0 {
		goto a
	}
	Fn11322(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn11219(m *base.Module) int32 {
	a := m.M
	var f0, kZ, U, f1, dx, k0, bT, k1, f2, bU, k2, f3, aP, al, k3, k4 int32
	var k5, f4, k6, f5, dy, f6, k7, dz, k8, k9, f7, f8, la, bV, dA, dB int32
	var lb, f9, dC, lc, dD, ga, ld, dE, le, lf, gb, lg, lh, gc, li, lj int32
	var lk, ll, gd, lm, ge, gf, ln, gg, lo, bW, bX, b, V, W, X, lp int32
	var lq, bY, lr, gh, dF, ls, lt, r, bZ, gi, gj, gk, gl, gm, dG, dH int32
	var gn, gp, gq, aQ, lu, dI, b0, dJ, gr, dK, gs, gt, lv, dL, dM, gu int32
	var gv, gw, gx, dN, b1, dO, gy, lw, Y, h, i, lx, b2, C, gz, ly int32
	var gA, lz, dP, gB, aR, aS, b3, lA, gC, aT, lB, gD, lC, lD, dQ, dR int32
	var b4, b5, gE, D, E, lE, gF, lF, gG, lG, dS, gH, aU, aV, b6, lH int32
	var gI, aW, lI, gJ, lJ, lK, dT, dU, b7, b8, gK, Z, lL, dV, b9, lM int32
	var gL, ca, gM, aX, aY, lN, aZ, lO, gN, lP, lQ, dW, dX, cb, cc, gO int32
	var am, aa, ab, dY, lR, lS, cd, ce, an, ao, cf, dZ, cg, lT, ap, lU int32
	var gP, gQ, ch, a0, a1, lV, a2, lW, gR, lX, lY, d0, d1, ci, cj, gS int32
	var gT, gU, gV, lZ, a3, l0, gW, gX, gY, a4, d2, ck, l1, l2, d3, l3 int32
	var aq, l4, gZ, a5, a6, g0, a7, l5, l6, d4, l7, a8, l8, g1, l9, ma int32
	var d5, d6, cl, cm, g2, g3, g4, g5, n, l, d7, g6, g7, g8, g9, ha int32
	var hb, hc, hd, ar, d8, he, cn, hf, d9, hg, mb, mc, md, a9, hh, hi int32
	var hj, ea, eb, co, hk, ec, hl, me, mf, mg, mh, ba, cp, hm, ed, cq int32
	var hn, cr, ho, ee, hp, mi, mj, hq, mk, ml, hr, hs, mm, ac, as, bb int32
	var at, bc, au, bd, ht, hu, hv, hw, ef, eg, hx, hy, hz, be, mn, eh int32
	var cs, ei, hA, ej, hB, hC, mo, ek, el, mp, ct, hD, hE, em, hF, c int32
	var en, eo, ep, mq, mr, cu, eq, ms, hG, hH, cv, hI, hJ, hK, g, ad int32
	var F, G, cw, ae, er, af, mt, mu, cx, mv, mw, mx, my, mz, es, H int32
	var mA, hL, mB, et, hM, av, aw, cy, mC, hN, bf, mD, hO, mE, mF, eu int32
	var ev, bg, bh, hP, I, J, mG, hQ, mH, hR, mI, hS, ew, ax, ay, cz int32
	var mJ, hT, bi, mK, hU, mL, mM, ex, ey, bj, bk, hV, K, mN, ez, cA int32
	var mO, eA, mP, cB, hW, bl, bm, mQ, bn, mR, hX, mS, mT, eB, eC, cC int32
	var cD, hY, hZ, mU, ag, L, N, O, P, eD, mV, mW, h0, bo, eE, cE int32
	var mX, mY, eF, mZ, az, m0, h1, bp, bq, h2, br, m1, m2, eG, m3, bs int32
	var m4, h3, m5, m6, eH, eI, cF, cG, h4, h5, h6, h7, m7, m8, bt, m9 int32
	var h8, h9, cH, cI, aA, aB, aC, aD, cJ, eJ, cK, na, aE, nb, ia, ib int32
	var cL, bu, bv, nc, bw, nd, ic, ne, nf, eK, eL, cM, cN, id, ie, ig int32
	var ih, s, o, t, u, eM, ii, ij, ik, il, im, aF, bx, by, bz, bA int32
	var ng, bB, eN, in, nh, ah, ni, io, ip, cO, eO, bC, iq, nj, nk, nl int32
	var nm, nn, ir, is, eP, eQ, it, iu, iv, eR, v, j, k, Q, aG, cP int32
	var iw, eS, cQ, no, cR, bD, eT, aH, eU, np, ix, eV, nq, eW, iy, nr int32
	var eX, ns, nt, iz, nu, nv, iA, nw, nx, ny, nz, iB, nA, iC, ai, p int32
	var eY, nB, iD, nC, iE, eZ, cS, cT, iF, nD, nE, nF, nG, e0, e1, e2 int32
	var e3, iG, bE, bF, nH, nI, w, nJ, iH, e4, cU, iI, cV, cW, nK, nL int32
	var nM, nN, e5, e6, e7, e8, iJ, bG, bH, cX, e9, nO, iK, fa, nP, fb int32
	var iL, nQ, fc, nR, nS, iM, nT, nU, iN, nV, nW, nX, nY, iO, nZ, iP int32
	var R, x, y, fd, n0, n1, iQ, bI, fe, cY, n2, n3, ff, n4, iR, iS int32
	var bJ, cZ, iT, c0, n5, n6, fg, n7, n8, n9, oa, fh, fi, fj, fk, iU int32
	var iV, iW, iX, fl, fm, bK, bL, c1, fn, c2, ob, iY, iZ, i0, c3, c4 int32
	var c5, oc, od, oe, of, fo, fp, fq, fr, i1, i2, i3, i4, z, q, A int32
	var fs, i5, i6, i7, i8, i9, ft, ja, d, fu, jb, jc, jd, og, c6, oh int32
	var je, oi, oj, fv, jf, c7, jg, jh, ji, B, jj, ok, ol, om, on, oo int32
	var op, fw, jk, oq, bM, bN, or, os, ot, ou, S, ov, jl, jm, ow, ox int32
	var oy, fx, oz, oA, jn, fy, oB, c8, aI, oC, oD, jo, oE, jp, jq, oF int32
	var oG, oH, fz, oI, oJ, jr, c9, oK, oL, fA, oM, oN, js, fB, oO, fC int32
	var da, jt, oP, ju, oQ, oR, db, oS, jv, oT, jw, oU, oV, oW, oX, dc int32
	var oY, jx, jy, oZ, o0, e, bO, dd, aJ, fD, aK, jz, fE, jA, o1, o2 int32
	var de, o3, jB, fF, jC, o4, jD, jE, f, jF, o5, jG, jH, o6, jI, o7 int32
	var jJ, o8, o9, pa, pb, pc, fG, pd, pe, pf, jK, pg, jL, jM, ph, jN int32
	var fH, df, jO, jP, pi, pj, jQ, pk, pl, jR, pm, pn, fI, jS, po, dg int32
	var pp, jT, pq, pr, ps, pt, dh, jU, bP, di, jV, jW, jX, jY, fJ, fK int32
	var jZ, j0, j1, bQ, pu, fL, dj, fM, j2, fN, j3, j4, pv, fO, fP, pw int32
	var bR, dk, dl, dm, dn, fQ, do, fR, dp, fS, j5, fT, j6, j7, fU, j8 int32
	var px, py, aj, j9, pz, pA, pB, ka, bS, aL, pC, pD, pE, kb, kc, kd int32
	var fV, ke, aM, pF, fW, pG, pH, kf, kg, pI, dq, kh, pJ, ki, pK, kj int32
	var kk, pL, pM, ak, kl, km, pN, kn, fX, pO, dr, pP, ko, pQ, ds, pR int32
	var kp, kq int32
	var kr, ks, kt, ku, pS, pT, pU, T, kv, kw, kx, ky, pV, aN, dt, fY int64
	var kz, kA, kB, kC, pW, pX, pY, du, kD, kE, kF, kG, pZ, p0, p1, p2 int64
	var fZ, kH, kI, kJ, p3, aO, kK, kL, kM, kN, p4, p5, p6, kO, kP, kQ int64
	var kR, p7, p8, p9, qa, dv, dw, kS, kT, kU, kV, kW, kX, qb, qc, qd int64
	var qe, kY, qf, qg, qh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = le, lg, li, lk, ls, mi, mk, ns, nu, nw, ny, nR, nT, nV, nX, oC
	_, _, _, _, _, _, _, _ = oT, pd, pi, pk, pq, ps, pQ, pR
	f0 = 0
	kr = 0
	kZ = m.G0
	U = kZ - 4128
	m.G0 = U
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = kr
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = kr
	f1 = 8
	dx = U + f1
	k0 = m.G0
	bT = k0 - 16
	m.G0 = bT
	k1 = *(*int32)(unsafe.Add(a, _consts[53]))
	f2 = Fn27780(m, k1, 1, bT+f1)
	a = m.M
	if f2 != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(dx)+12)) = 0
	ks = *(*int64)(unsafe.Add(a, uint32(bT)+8))
	kt = 1000000000
	ku = base.I64_div_u_s(ks, kt)
	*(*int64)(unsafe.Add(a, uint32(dx))) = ku
	pS = ks - ku*kt
	*(*uint32)(unsafe.Add(a, uint32(dx)+8)) = uint32(pS)
ai:
	m.G0 = bT + 16
	pT = *(*int64)(unsafe.Add(a, uint32(U)+8))
	pU = int64(*(*int32)(unsafe.Add(a, uint32(U)+16)))
	bU = *(*int32)(unsafe.Add(a, _consts[54]))
	if bU == 0 {
		bW = bU
		goto r
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if k2&1 != 0 {
		bW = bU
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[56]))
	if f3 == 0 {
		bW = bU
		goto r
	}
	aP = f3
aj:
	al = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	if al == 0 {
		goto l
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if k3 == 1 {
		goto l
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	k5 = *(*int32)(unsafe.Add(a, uint32(al)+68))
	f4 = base.I32_div_s(k4-k5, int32(28))
	k6 = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if k6 == 0 {
		goto l
	}
	f5 = 0
	dy = f5
	f6 = f5
ak:
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+96))
	dz = k7 + dy
	k8 = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if uint32(f4) < uint32(k8) {
		goto l
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	if uint32(k9) <= uint32(f4) {
		goto f
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if f7&6 != 0 {
		goto f
	}
	f8 = aP + f7&-8
	la = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+9)))
	if la&2 == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f8)))
	dA = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if uint32(dA) < 1024 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = dA & 1023
	dB = int32(uint32(dA)>>10) & 1048575
	lb = *(*int32)(unsafe.Add(a, _consts[57]))
	if 524288 <= uint32(lb) {
		goto al
	}
	li = 25641976
	lj = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = dB
	lk = 25641992
	ll = *(*int32)(unsafe.Add(a, _consts[54]))
	gd = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = ll - gd
	lm = *(*int32)(unsafe.Add(a, _consts[59]))
	ge = 2
	*(*int32)(unsafe.Add(a, uint32(lm+dB<<(uint(ge)%32)))) = lj<<(uint(ge)%32) | gd
f:
	gf = f6 + 1
	ln = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if uint32(gf) < uint32(ln) {
		dy = dy + 12
		f6 = gf
		goto ak
	}
l:
	gg = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if gg != 0 {
		aP = gg
		goto aj
	}
	lo = *(*int32)(unsafe.Add(a, _consts[54]))
	bW = lo
r:
	bX = bW
	b = U
	V = f0
	W = f0
	T = pT*-1000000000 - pU
	X = 1
am:
	if bX != 0 {
		goto an
	}
	jy = 0
	oZ = *(*int32)(unsafe.Add(a, _consts[57]))
	if oZ != 1 {
		bR = jy
		dk = b
		dl = V
		dm = W
		dv = T
		dn = X
		goto m
	}
	fQ = jy
	do = b
	fR = V
	dp = W
	dw = T
	fS = X
B:
	j5 = 1
	if fR&fS&j5 != 0 {
		bX = fQ
		b = do
		V = j5
		W = dp
		T = dw
		X = 0
		goto am
	}
	aj = do
	j9 = dp
	kT = dw
ao:
	pz = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9443(m, pz)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = 0
	pB = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(pB)
	ka = *(*int32)(unsafe.Add(a, _consts[56]))
	if ka != 0 {
		goto ap
	}
aq:
	pN = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(pN)
	kU = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = kU
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = kU
	kn = 8
	fX = aj + kn
	pO = m.G0
	dr = pO - 16
	m.G0 = dr
	pP = *(*int32)(unsafe.Add(a, _consts[53]))
	ko = Fn27780(m, pP, 1, dr+kn)
	a = m.M
	if ko != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(fX)+12)) = 0
	kV = *(*int64)(unsafe.Add(a, uint32(dr)+8))
	kW = 1000000000
	kX = base.I64_div_u_s(kV, kW)
	*(*int64)(unsafe.Add(a, uint32(fX))) = kX
	qb = kV - kX*kW
	*(*uint32)(unsafe.Add(a, uint32(fX)+8)) = uint32(qb)
as:
	m.G0 = dr + 16
	pQ = 25642016
	qc = *(*int64)(unsafe.Add(a, _consts[62]))
	qd = int64(*(*int32)(unsafe.Add(a, uint32(aj)+16)))
	qe = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, _consts[62])) = qc + (qd + (qe*1000000000 + kT))
	kp = aj
	kq = j9
at:
	m.G0 = kp + 4128
	return kq
ah:
	*(*int32)(unsafe.Add(a, _consts[63])) = f2
	goto ai
al:
	f9 = *(*int32)(unsafe.Add(a, _consts[59]))
	dC = f9 + dB<<2
	lc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if lc&-4 != bV {
		goto au
	}
	dE = dC
av:
	le = 25641976
	lf = *(*int32)(unsafe.Add(a, _consts[58]))
	gb = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = (dE - f9) >> (uint(gb) % 32)
	lg = 25641992
	lh = *(*int32)(unsafe.Add(a, _consts[54]))
	gc = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = lh - gc
	*(*int32)(unsafe.Add(a, uint32(dE))) = lf<<(uint(gb)%32) | gc
	goto f
au:
	dD = dC
aw:
	ga = dD + 2097152
	ld = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[64])))
	if bV != ld&-4 {
		dD = ga
		goto aw
	}
	dE = ga
	goto av
C:
	pR = 25642016
	qf = *(*int64)(unsafe.Add(a, _consts[62]))
	qg = int64(*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[65]))))
	qh = *(*int64)(unsafe.Add(a, uint32(ds)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, _consts[62])) = qf + (qg + (qh*1000000000 + kY))
	kp = ds
	kq = 0
	goto at
ax:
	j7 = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if j7 != 0 {
		goto ay
	}
az:
	py = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(py)
	aj = fT
	j9 = j6
	kT = kS
	goto ao
D:
	goto ax
m:
	*(*int32)(unsafe.Add(a, _consts[57])) = bR + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	fQ = bR
	do = dk
	fR = dl
	dp = dm
	dw = dv
	fS = dn
	goto B
s:
	jz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if jz != 0 {
		goto aA
	}
aB:
	kK = 0
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = kK
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = kK
	o2 = m.G0
	de = o2 - 16
	m.G0 = de
	o3 = *(*int32)(unsafe.Add(a, _consts[53]))
	jB = Fn27780(m, o3, 1, de+8)
	a = m.M
	if jB != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = 0
	kL = *(*int64)(unsafe.Add(a, uint32(de)+8))
	kM = 1000000000
	kN = base.I64_div_u_s(kL, kM)
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = kN
	p4 = kL - kN*kM
	*(*uint32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = uint32(p4)
aD:
	m.G0 = de + 16
	p5 = int64(*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	p6 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	if bO != 1 {
		goto aE
	}
aF:
	kO = 0
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = kO
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = kO
	po = m.G0
	dg = po - 16
	m.G0 = dg
	pp = *(*int32)(unsafe.Add(a, _consts[53]))
	jT = Fn27780(m, pp, 1, dg+8)
	a = m.M
	if jT != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = 0
	kP = *(*int64)(unsafe.Add(a, uint32(dg)+8))
	kQ = 1000000000
	kR = base.I64_div_u_s(kP, kQ)
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = kR
	p7 = kP - kR*kQ
	*(*uint32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = uint32(p7)
aH:
	m.G0 = dg + 16
	pq = 25642000
	pr = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = pr + dd
	ps = 25642032
	p8 = *(*int64)(unsafe.Add(a, _consts[69]))
	p9 = int64(*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))))
	qa = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, _consts[69])) = p8 + (p9 - p5 + (qa-p6)*1000000000)
	pt = 0
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(pt)
	dh = dd + fD
	jU = *(*int32)(unsafe.Add(a, _consts[57]))
	bP = *(*int32)(unsafe.Add(a, _consts[54]))
	if jU == bP+1 {
		fQ = bP
		do = e
		fR = aJ
		dp = dh
		dw = aO
		fS = aK
		goto B
	}
	if bP == 0 {
		goto aI
	}
	di = *(*int32)(unsafe.Add(a, _consts[59]))
	jV = 4
	jW = di + jV
	jX = di + jU<<2 - jV
	if uint32(jX) <= uint32(jW) {
		bR = bP
		dk = e
		dl = aJ
		dm = dh
		dv = aO
		dn = aK
		goto m
	}
	jY = jX
	fJ = jW
aJ:
	fK = fJ - 4
	jZ = fJ + (-4 - di)
aK:
	j0 = 4
	j1 = jZ + j0
	bQ = fK + j0
	pu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if pu&3 != 1 {
		fK = bQ
		jZ = j1
		goto aK
	}
	fL = jY
aL:
	dj = fL - 4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	if fM&3 == 1 {
		fL = dj
		goto aL
	}
	j2 = dj + 4
	if uint32(j2) <= uint32(bQ) {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fM
	fN = j1 >> 2
	if 524288 <= uint32(fN) {
		goto aN
	}
	j3 = fN
aO:
	j4 = fM & -4
	pv = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	*(*int32)(unsafe.Add(a, uint32(j4)+4)) = pv&-1073740801 + j3<<10
	if uint32(dj) <= uint32(di+bP<<2) {
		goto aP
	}
	fO = dj
	fP = fK + 8
aQ:
	if uint32(fP) < uint32(fO) {
		jY = fO
		fJ = fP
		goto aJ
	}
aP:
	pw = *(*int32)(unsafe.Add(a, _consts[54]))
	bR = pw
	dk = e
	dl = aJ
	dm = dh
	dv = aO
	dn = aK
	goto m
aR:
	if hE == 0 {
		fT = as
		j6 = at
		kS = aN
		goto D
	}
	o0 = *(*int32)(unsafe.Add(a, _consts[57]))
	e = as
	bO = o0
	dd = 0
	aJ = bb
	fD = at
	aO = aN
	aK = bc
	goto s
an:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	lp = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if lp == 1 {
		goto aS
	}
	dF = 1
	*(*uint8)(unsafe.Add(a, _consts[55])) = uint8(dF)
	ls = 25641996
	lt = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = lt + dF
	r = *(*int32)(unsafe.Add(a, _consts[59]))
	bZ = bX + dF
	gi = *(*int32)(unsafe.Add(a, _consts[57]))
	if bZ == gi {
		goto aT
	}
	gj = 4
	gk = r + gj
	gl = r + gi<<2 - gj
	if uint32(gl) <= uint32(gk) {
		goto aU
	}
	gm = gl
	dG = gk
aV:
	dH = dG - 4
	gn = dG + (-4 - r)
aW:
	gp = 4
	gq = gn + gp
	aQ = dH + gp
	lu = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if lu&3 != 1 {
		dH = aQ
		gn = gq
		goto aW
	}
	dI = gm
aX:
	b0 = dI - 4
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if dJ&3 == 1 {
		dI = b0
		goto aX
	}
	gr = b0 + 4
	if uint32(gr) <= uint32(aQ) {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dJ
	dK = gq >> 2
	if 524288 <= uint32(dK) {
		goto aZ
	}
	gs = dK
a0:
	gt = dJ & -4
	lv = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	*(*int32)(unsafe.Add(a, uint32(gt)+4)) = lv&-1073740801 + gs<<10
	if uint32(b0) <= uint32(r+bX<<2) {
		goto a1
	}
	dL = b0
	dM = dH + 8
a2:
	if uint32(dM) < uint32(dL) {
		gm = dL
		dG = dM
		goto aV
	}
a1:
	gu = *(*int32)(unsafe.Add(a, _consts[54]))
	gv = 1
	gw = gu + gv
	*(*int32)(unsafe.Add(a, _consts[57])) = gw
	gx = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = gx
	if gu == gx {
		ac = r
		as = b
		bb = V
		at = W
		aN = T
		bc = X
		au = gv
		goto n
	}
	dN = r + gw<<2
E:
	b1 = r + 4
a3:
	dO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if dO&3 != 0 {
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	if uint32(gy) < 3221225472 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = gy & -1073741825
	lw = *(*int32)(unsafe.Add(a, uint32(b1)))
	Y = lw
	h = 0
	i = b + 8
g:
	lx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b2 = lx
	C = Y
a4:
	gz = b2 & 15
	if gz != 10 {
		goto a5
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+17)))
	if lZ&2 == 0 {
		n = h
		l = i
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l0 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = l0 - 1
	gW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if gW < -1073741824 {
		n = h
		l = i
		goto b
	}
	gX = gW&1073741823 | -2147483648
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = gX
	b2 = gX
	C = a3
	goto a4
aS:
	kv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = kv
	lq = m.G0
	bY = lq - 16
	m.G0 = bY
	lr = *(*int32)(unsafe.Add(a, _consts[53]))
	gh = Fn27780(m, lr, 1, bY+8)
	a = m.M
	if gh != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = 0
	kw = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	kx = 1000000000
	ky = base.I64_div_u_s(kw, kx)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = ky
	pV = kw - ky*kx
	*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = uint32(pV)
a7:
	m.G0 = bY + 16
	ds = b
	kY = T
	goto C
a6:
	*(*int32)(unsafe.Add(a, _consts[63])) = gh
	goto a7
n:
	bd = *(*int32)(unsafe.Add(a, _consts[54]))
	if au != bd+1 {
		goto a8
	}
	hE = bd
	em = au
a9:
	if em == 1 {
		goto aR
	}
	hF = 0
	c = as
	en = 1
	eo = hF
	ep = hF
	mq = em
	mr = bb
	cu = at
	dt = aN
	eq = bc
ba:
	ms = *(*int32)(unsafe.Add(a, _consts[59]))
	hG = 2
	hH = ms + en<<(uint(hG)%32)
	cv = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cv | hG
	hI = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	if hI&-1073741824 == 1073741824 {
		goto bb
	}
	bB = eo
	eN = ep
bc:
	in = en + 1
	if in != mq {
		en = in
		eo = bB
		ep = eN
		goto ba
	}
	nh = *(*int32)(unsafe.Add(a, _consts[54]))
	if nh == 0 {
		fT = c
		j6 = cu
		kS = dt
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, _consts[57]))
	if eN == 0 {
		e = c
		bO = ah
		dd = bB
		aJ = mr
		fD = cu
		aO = dt
		aK = eq
		goto s
	}
	ni = base.B2i32(ah == 1)
	if ni == 0 {
		goto bd
	}
	d = c
	fu = ah
	jb = bB
	jc = cu
	fY = dt
	jd = eq
be:
	kz = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = kz
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = kz
	og = m.G0
	c6 = og - 16
	m.G0 = c6
	oh = *(*int32)(unsafe.Add(a, _consts[53]))
	je = Fn27780(m, oh, 1, c6+8)
	a = m.M
	if je != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 0
	kA = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	kB = 1000000000
	kC = base.I64_div_u_s(kA, kB)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = kC
	pW = kA - kC*kB
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = uint32(pW)
bg:
	m.G0 = c6 + 16
	pX = int64(*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))))
	pY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	oi = *(*int32)(unsafe.Add(a, _consts[71]))
	if oi == 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[72])) = 1
	oq = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[73])) = oq
	bM = *(*int32)(unsafe.Add(a, _consts[74]))
	bN = *(*int32)(unsafe.Add(a, _consts[75]))
	if bN != 0 {
		goto bi
	}
bj:
	or = *(*int32)(unsafe.Add(a, _consts[76]))
	if bM == 0 {
		goto bk
	}
	ou = m.G0
	S = ou - 32
	m.G0 = S
	ov = *(*int32)(unsafe.Add(a, uint32(bM)+184))
	jl = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(ov)+32)) = jl
	jm = *(*int32)(unsafe.Add(a, _consts[71]))
	if jm != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, _consts[71])) = bM
	ow = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(bM)+104)) = ow
	du = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = du
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = du
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = du
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = du
	ox = *(*int32)(unsafe.Add(a, uint32(bM)+108))
	*(*int32)(unsafe.Add(a, uint32(S))) = ox
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 1
	Fn11196(m, S)
	a = m.M
	oy = m.ExcPending
	if oy != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dN = r + bZ<<2
	goto E
aU:
	*(*int32)(unsafe.Add(a, _consts[57])) = bZ
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	dN = r + bZ<<2
	goto E
aY:
	dL = gr
	dM = aQ
	goto a2
aZ:
	gs = dK&524287 | 524288
	goto a0
bn:
	hc = *(*int32)(unsafe.Add(a, _consts[59]))
	hd = 1
	ar = *(*int32)(unsafe.Add(a, _consts[57]))
	if ar == hd {
		ac = hc
		as = b
		bb = V
		at = W
		aN = T
		bc = X
		au = hd
		goto n
	}
	d8 = 4
	he = 1
	cn = hc
bo:
	hf = d8 + cn
	d9 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if d9&3 != 0 {
		a9 = cn
		goto F
	}
	hg = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if -1073741825 < hg {
		a9 = cn
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = hg&1073741823 | 1073741824
	mb = *(*int32)(unsafe.Add(a, uint32(hf)))
	Fn11221(m, mb, b+8)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	md = *(*int32)(unsafe.Add(a, _consts[59]))
	a9 = md
F:
	hh = he + 1
	if ar != hh {
		d8 = d8 + 4
		he = hh
		cn = a9
		goto bo
	}
	hi = *(*int32)(unsafe.Add(a, _consts[57]))
	if hi == ar {
		goto bp
	}
	hj = ar
	ea = ar << 2
	eb = hi
	co = a9
bq:
	hk = ea + co
	ec = *(*int32)(unsafe.Add(a, uint32(hk)))
	if ec&3 != 0 {
		ba = eb
		cp = co
		goto G
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	if -1073741825 < hl {
		ba = eb
		cp = co
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = hl&1073741823 | 1073741824
	me = *(*int32)(unsafe.Add(a, uint32(hk)))
	Fn11221(m, me, b+8)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, _consts[57]))
	mh = *(*int32)(unsafe.Add(a, _consts[59]))
	ba = mg
	cp = mh
G:
	hm = hj + 1
	if hm != ba {
		hj = hm
		ea = ea + 4
		eb = ba
		co = cp
		goto bq
	}
	ed = ba
	cq = cp
br:
	hn = 1
	if ed == hn {
		ac = cq
		as = b
		bb = V
		at = W
		aN = T
		bc = X
		au = hn
		goto n
	}
	cr = 4
bs:
	ho = cr + cq
	ee = *(*int32)(unsafe.Add(a, uint32(ho)))
	if ee&3 != 0 {
		goto H
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if 1073741823 < uint32(hp) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ee)+4)) = hp & 1023
	mi = 25641976
	mj = *(*int32)(unsafe.Add(a, _consts[58]))
	hq = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = cr >> (uint(hq) % 32)
	mk = 25641992
	ml = *(*int32)(unsafe.Add(a, _consts[54]))
	hr = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = ml - hr
	*(*int32)(unsafe.Add(a, uint32(ho))) = mj<<(uint(hq)%32) | hr
H:
	hs = cr + 4
	if ed<<2 != hs {
		cr = hs
		goto bs
	}
	mm = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = cq
	as = b
	bb = V
	at = W
	aN = T
	bc = X
	au = mm
	goto n
o:
	hb = b1 + 4
	if hb != dN {
		b1 = hb
		goto a3
	}
	goto bn
b:
	if n == 0 {
		goto bt
	}
	g6 = n - 1
	g7 = g6
	g8 = l
	g9 = l + g6<<2 + 8
bu:
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if ha != 0 {
		Y = ha
		h = g7
		i = g8
		goto g
	}
	goto o
bv:
	if dY == 0 {
		n = aa
		l = ab
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(am)+16))
	a4 = gY
	d2 = gY + 24
	ck = 1 - dY
bw:
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+8))))
	if l1 == 12 {
		goto bx
	}
	d3 = a4
by:
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+9)))
	if l3&2 == 0 {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = l4 - 1
	gZ = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if gZ < -1073741824 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = gZ&1073741823 | -2147483648
	if ck == 0 {
		Y = aq
		h = aa
		i = ab
		goto g
	}
	a5 = d2
	a6 = aa
	g0 = 0
	a7 = ab
bz:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(a5+8))))
	if l5 == 12 {
		goto bA
	}
	d4 = a5
bB:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+9)))
	if l7&2 == 0 {
		cl = a6
		cm = a7
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d4)))
	l8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = l8 - 1
	g1 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if g1 < -1073741824 {
		cl = a6
		cm = a7
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = g1&1073741823 | -2147483648
	if a6 == 1022 {
		goto bC
	}
	d5 = a6
	d6 = a7
bD:
	*(*int32)(unsafe.Add(a, uint32(d6+d5<<2)+8)) = a8
	cl = d5 + 1
	cm = d6
J:
	g2 = g0 - 1
	if g2 != ck {
		a5 = a5 + 24
		a6 = cl
		g0 = g2
		a7 = cm
		goto bz
	}
	Y = aq
	h = cl
	i = cm
	goto g
a5:
	switch gz - 7 {
	case 0:
		am = C
		aa = h
		ab = i
		goto t
	case 1:
		goto bE
	default:
		n = h
		l = i
		goto b
	}
u:
	if ce == 0 {
		n = an
		l = ao
		goto b
	}
	cf = cd
	dZ = cd + 25
	cg = 1 - ce
bF:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(cf+9))))
	if lT&2 == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(cf)))
	lU = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = lU - 1
	gP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if gP < -1073741824 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = gP&1073741823 | -2147483648
	if cg == 0 {
		Y = ap
		h = an
		i = ao
		goto g
	}
	gQ = 0
	ch = dZ
	a0 = an
	a1 = ao
bG:
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if lV&2 == 0 {
		ci = a0
		cj = a1
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ch-9)))
	lW = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = lW - 1
	gR = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if gR < -1073741824 {
		ci = a0
		cj = a1
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = gR&1073741823 | -2147483648
	if a0 == 1022 {
		goto bH
	}
	d0 = a0
	d1 = a1
bI:
	*(*int32)(unsafe.Add(a, uint32(d1+d0<<2)+8)) = a2
	ci = d0 + 1
	cj = d1
L:
	gS = gQ - 1
	if gS != cg {
		gQ = gS
		ch = ch + 16
		a0 = ci
		a1 = cj
		goto bG
	}
	Y = ap
	h = ci
	i = cj
	goto g
t:
	dY = *(*int32)(unsafe.Add(a, uint32(am)+20))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if lR&4 == 0 {
		goto bv
	}
	lS = *(*int32)(unsafe.Add(a, uint32(am)+16))
	cd = lS
	ce = dY
	an = aa
	ao = ab
	goto u
bE:
	if b2&512 != 0 {
		n = h
		l = i
		goto b
	}
	if b2&128 == 0 {
		D = h
		E = i
		goto M
	}
	Fn11825(m, C, b+4104, b+4124)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if gA == 0 {
		D = h
		E = i
		goto M
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	dP = lz
	gB = gA
	aR = h
	aS = i
bJ:
	b3 = *(*int32)(unsafe.Add(a, uint32(dP)))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+9)))
	if lA&2 == 0 {
		b4 = aR
		b5 = aS
		goto N
	}
	gC = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = gC | 65536
	aT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if gC&131072 == 0 {
		goto bK
	}
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if gD < -1073741824 {
		b4 = aR
		b5 = aS
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = gD&1073741823 | -2147483648
	if aR == 1022 {
		goto bM
	}
	dQ = aR
	dR = aS
bN:
	*(*int32)(unsafe.Add(a, uint32(dR+dQ<<2)+8)) = aT
	b4 = dQ + 1
	b5 = dR
N:
	gE = gB - 2
	if gE != 0 {
		dP = dP + 32
		gB = gE
		aR = b4
		aS = b5
		goto bJ
	}
	D = b4
	E = b5
M:
	lE = *(*int32)(unsafe.Add(a, uint32(C)+20))
	gF = *(*int32)(unsafe.Add(a, uint32(lE)+88))
	if gF == 8465 {
		goto bO
	}
	Z = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, C, b+4104, b+4124)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if Z == 0 {
		cd = dV
		ce = b9
		an = D
		ao = E
		goto u
	}
	lM = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = lM - 1
	gL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if gL < -1073741824 {
		cd = dV
		ce = b9
		an = D
		ao = E
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = gL&1073741823 | -2147483648
	if b9 == 0 {
		am = Z
		aa = D
		ab = E
		goto t
	}
	ca = dV
	gM = b9
	aX = D
	aY = E
bP:
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(ca+9))))
	if lN&2 == 0 {
		cb = aX
		cc = aY
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	lO = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = lO - 1
	gN = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if gN < -1073741824 {
		cb = aX
		cc = aY
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = gN&1073741823 | -2147483648
	if aX == 1022 {
		goto bQ
	}
	dW = aX
	dX = aY
bR:
	*(*int32)(unsafe.Add(a, uint32(dX+dW<<2)+8)) = aZ
	cb = dW + 1
	cc = dX
O:
	gO = gM - 1
	if gO != 0 {
		ca = ca + 16
		gM = gO
		aX = cb
		aY = cc
		goto bP
	}
	am = Z
	aa = cb
	ab = cc
	goto t
a:
	return 0
bK:
	lB = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = lB - 1
	goto bL
bM:
	lC = Fn11220(m, aS)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	dQ = 0
	dR = lC
	goto bN
bO:
	Fn11824(m, C, b+4104, b+4124)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	if gG == 0 {
		n = D
		l = E
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	dS = lG
	gH = gG
	aU = D
	aV = E
bS:
	b6 = *(*int32)(unsafe.Add(a, uint32(dS)))
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+9)))
	if lH&2 == 0 {
		b7 = aU
		b8 = aV
		goto P
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = gI | 131072
	aW = *(*int32)(unsafe.Add(a, uint32(b6)))
	if gI&65536 == 0 {
		goto bT
	}
bU:
	gJ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if gJ < -1073741824 {
		b7 = aU
		b8 = aV
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = gJ&1073741823 | -2147483648
	if aU == 1022 {
		goto bV
	}
	dT = aU
	dU = aV
bW:
	*(*int32)(unsafe.Add(a, uint32(dU+dT<<2)+8)) = aW
	b7 = dT + 1
	b8 = dU
P:
	gK = gH - 1
	if gK != 0 {
		dS = dS + 16
		gH = gK
		aU = b7
		aV = b8
		goto bS
	}
	n = b7
	l = b8
	goto b
bT:
	lI = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = lI - 1
	goto bU
bV:
	lJ = Fn11220(m, aV)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	dT = 0
	dU = lJ
	goto bW
bQ:
	lP = Fn11220(m, aY)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	dW = 0
	dX = lP
	goto bR
bX:
	n = an
	l = ao
	goto b
K:
	gT = 16
	gU = 1
	gV = cg + gU
	if gV != gU {
		cf = cf + gT
		dZ = dZ + gT
		cg = gV
		goto bF
	}
	goto bX
bH:
	lX = Fn11220(m, a1)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	d0 = 0
	d1 = lX
	goto bI
bY:
	n = aa
	l = ab
	goto b
bx:
	l2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d3 = l2
	goto by
I:
	g3 = 24
	g4 = 1
	g5 = ck + g4
	if g5 != g4 {
		a4 = a4 + g3
		d2 = d2 + g3
		ck = g5
		goto bw
	}
	goto bY
bA:
	l6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d4 = l6
	goto bB
bC:
	l9 = Fn11220(m, a7)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	d5 = 0
	d6 = l9
	goto bD
bt:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if d7 == 0 {
		goto o
	}
	g7 = 1021
	g8 = d7
	g9 = d7 + 4092
	goto bu
bp:
	ed = ar
	cq = a9
	goto br
a8:
	if bd == 0 {
		goto bZ
	}
	ht = 4
	hu = ac + ht
	hv = ac + au<<2 - ht
	if uint32(hv) <= uint32(hu) {
		ct = bd
		goto Q
	}
	hw = hv
	ef = hu
b0:
	eg = ef - 4
	hx = ef + (-4 - ac)
b1:
	hy = 4
	hz = hx + hy
	be = eg + hy
	mn = *(*int32)(unsafe.Add(a, uint32(be)))
	if mn&3 != 1 {
		eg = be
		hx = hz
		goto b1
	}
	eh = hw
b2:
	cs = eh - 4
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if ei&3 == 1 {
		eh = cs
		goto b2
	}
	hA = cs + 4
	if uint32(hA) <= uint32(be) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ei
	ej = hz >> 2
	if 524288 <= uint32(ej) {
		goto b4
	}
	hB = ej
b5:
	hC = ei & -4
	mo = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	*(*int32)(unsafe.Add(a, uint32(hC)+4)) = mo&-1073740801 + hB<<10
	if uint32(cs) <= uint32(ac+bd<<2) {
		goto b6
	}
	ek = cs
	el = eg + 8
b7:
	if uint32(el) < uint32(ek) {
		hw = ek
		ef = el
		goto b0
	}
b6:
	mp = *(*int32)(unsafe.Add(a, _consts[54]))
	ct = mp
Q:
	hD = ct + 1
	*(*int32)(unsafe.Add(a, _consts[57])) = hD
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	hE = ct
	em = hD
	goto a9
bZ:
	ct = 0
	goto Q
b3:
	ek = hA
	el = be
	goto b7
b4:
	hB = ej&524287 | 524288
	goto b5
bb:
	hJ = hI & 1073741823
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = hJ
	hK = 0
	g = cv
	ad = hJ
	F = hK
	G = c + 8
	cw = hK
	ae = ep
R:
	er = ad & 15
	switch er - 7 {
	case 0:
		goto b8
	case 1:
		goto b9
	default:
	}
	m7 = base.B2i32(er != 10)
	if er != 10 {
		goto v
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if m8&2 == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = m9 + 1
	h8 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	if h8&-1073741824 != 1073741824 {
		goto v
	}
	h9 = h8 & 1073741823
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = h9
	g = bt
	ad = h9
	goto R
ca:
	bB = t + eo
	eN = u
	goto bc
S:
	goto ca
h:
	ng = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	g = aF
	ad = ng
	F = bx
	G = by
	cw = bz
	ae = bA
	goto R
c:
	if s == 0 {
		goto cb
	}
	ii = s - 1
	ij = ii
	ik = o
	il = o + ii<<2 + 8
cc:
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	if im == 0 {
		goto S
	}
	aF = im
	bx = ij
	by = ik
	bz = t
	bA = u
	goto h
w:
	if cI == 0 {
		s = aA
		o = aB
		t = aC
		u = aD
		goto c
	}
	cJ = cH
	eJ = cH + 25
	cK = 1 - cI
cd:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+9))))
	if na&2 == 0 {
		goto T
	}
	aE = *(*int32)(unsafe.Add(a, uint32(cJ)))
	nb = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = nb + 1
	ia = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if ia&-1073741824 != 1073741824 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ia & 1073741823
	if cK == 0 {
		aF = aE
		bx = aA
		by = aB
		bz = aC
		bA = aD
		goto h
	}
	ib = 0
	cL = eJ
	bu = aA
	bv = aB
ce:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	if nc&2 == 0 {
		cM = bu
		cN = bv
		goto U
	}
	bw = *(*int32)(unsafe.Add(a, uint32(cL-9)))
	nd = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = nd + 1
	ic = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if ic&-1073741824 != 1073741824 {
		cM = bu
		cN = bv
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = ic & 1073741823
	if bu == 1022 {
		goto cf
	}
	eK = bu
	eL = bv
cg:
	*(*int32)(unsafe.Add(a, uint32(eL+eK<<2)+8)) = bw
	cM = eK + 1
	cN = eL
U:
	id = ib - 1
	if cK != id {
		ib = id
		cL = cL + 16
		bu = cM
		bv = cN
		goto ce
	}
	aF = aE
	bx = cM
	by = cN
	bz = aC
	bA = aD
	goto h
p:
	eD = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	if mV&4 != 0 {
		goto ch
	}
	if eD == 0 {
		s = L
		o = N
		t = O
		u = P
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	bo = h0
	eE = h0 + 24
	cE = 1 - eD
ci:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(bo+8))))
	if mX == 12 {
		goto cj
	}
	eF = bo
ck:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(eF)+9)))
	if mZ&2 == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(eF)))
	m0 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = m0 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if h1&-1073741824 != 1073741824 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = h1 & 1073741823
	if cE == 0 {
		aF = az
		bx = L
		by = N
		bz = O
		bA = P
		goto h
	}
	bp = eE
	bq = L
	h2 = 0
	br = N
cl:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+8))))
	if m1 == 12 {
		goto cm
	}
	eG = bp
cn:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+9)))
	if m3&2 == 0 {
		cF = bq
		cG = br
		goto W
	}
	bs = *(*int32)(unsafe.Add(a, uint32(eG)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = m4 + 1
	h3 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if h3&-1073741824 != 1073741824 {
		cF = bq
		cG = br
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = h3 & 1073741823
	if bq == 1022 {
		goto co
	}
	eH = bq
	eI = br
cp:
	*(*int32)(unsafe.Add(a, uint32(eI+eH<<2)+8)) = bs
	cF = eH + 1
	cG = eI
W:
	h4 = h2 - 1
	if cE != h4 {
		bp = bp + 24
		bq = cF
		h2 = h4
		br = cG
		goto cl
	}
	aF = az
	bx = cF
	by = cG
	bz = O
	bA = P
	goto h
b8:
	hZ = cw + 1
	if 1023 < uint32(ad) {
		ag = g
		L = F
		N = G
		O = hZ
		P = ae
		goto p
	}
	Fn11222(m, g)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	ag = g
	L = F
	N = G
	O = hZ
	P = ae
	goto p
b9:
	af = cw + 1
	if ad&512 != 0 {
		s = F
		o = G
		t = af
		u = ae
		goto c
	}
	if uint32(ad) <= 1023 {
		goto cq
	}
	cx = ad
cr:
	if cx&256 != 0 {
		es = cx
		H = ae
		goto X
	}
	mv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	if mw == 7275 {
		goto cs
	}
ct:
	mz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	es = mz
	H = 1
X:
	if es&128 == 0 {
		I = F
		J = G
		goto Y
	}
	Fn11826(m, g, c+4124, c+4104)
	a = m.M
	mA = m.ExcPending
	if mA != 0 {
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if hL == 0 {
		I = F
		J = G
		goto Y
	}
	mB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	et = mB
	hM = hL
	av = F
	aw = G
cu:
	cy = *(*int32)(unsafe.Add(a, uint32(et)))
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+9)))
	if mC&2 == 0 {
		bg = av
		bh = aw
		goto x
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if hN&65536 == 0 {
		bg = av
		bh = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = hN & -196609
	bf = *(*int32)(unsafe.Add(a, uint32(cy)))
	mD = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = mD + 1
	hO = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if hO&-1073741824 != 1073741824 {
		bg = av
		bh = aw
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = hO & 1073741823
	if av == 1022 {
		goto cv
	}
	eu = av
	ev = aw
cw:
	*(*int32)(unsafe.Add(a, uint32(ev+eu<<2)+8)) = bf
	bg = eu + 1
	bh = ev
x:
	hP = hM - 1
	if hP != 0 {
		et = et + 16
		hM = hP
		av = bg
		aw = bh
		goto cu
	}
	I = bg
	J = bh
Y:
	mG = *(*int32)(unsafe.Add(a, uint32(g)+20))
	hQ = *(*int32)(unsafe.Add(a, uint32(mG)+88))
	if hQ == 8465 {
		goto cx
	}
	K = m.T0[hQ].(func(*base.Module, int32, int32, int32) int32)(m, g, c+4124, c+4104)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if K == 0 {
		cH = ez
		cI = cA
		aA = I
		aB = J
		aC = af
		aD = H
		goto w
	}
	mO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = mO + 1
	eA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if eA&-1073741824 != 1073741824 {
		cH = ez
		cI = cA
		aA = I
		aB = J
		aC = af
		aD = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = eA & 1073741823
	if eA&1073740800 == 0 {
		goto cy
	}
cz:
	if cA == 0 {
		ag = K
		L = I
		N = J
		O = af
		P = H
		goto p
	}
	cB = ez
	hW = cA
	bl = I
	bm = J
cA:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(cB+9))))
	if mQ&2 == 0 {
		cC = bl
		cD = bm
		goto Z
	}
	bn = *(*int32)(unsafe.Add(a, uint32(cB)))
	mR = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = mR + 1
	hX = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if hX&-1073741824 != 1073741824 {
		cC = bl
		cD = bm
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = hX & 1073741823
	if bl == 1022 {
		goto cB
	}
	eB = bl
	eC = bm
cC:
	*(*int32)(unsafe.Add(a, uint32(eC+eB<<2)+8)) = bn
	cC = eB + 1
	cD = eC
Z:
	hY = hW - 1
	if hY != 0 {
		cB = cB + 16
		hW = hY
		bl = cC
		bm = cD
		goto cA
	}
	ag = K
	L = cC
	N = cD
	O = af
	P = H
	goto p
cq:
	Fn11222(m, g)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	mu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cx = mu
	goto cr
cs:
	mx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	my = *(*int32)(unsafe.Add(a, uint32(mx)+192))
	if my == 0 {
		es = cx
		H = ae
		goto X
	}
	goto ct
cv:
	mE = Fn11220(m, aw)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	eu = 0
	ev = mE
	goto cw
cx:
	Fn11824(m, g, c+4124, c+4104)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if hR == 0 {
		s = I
		o = J
		t = af
		u = H
		goto c
	}
	mI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	hS = hR
	ew = mI
	ax = I
	ay = J
cD:
	cz = *(*int32)(unsafe.Add(a, uint32(ew)))
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+9)))
	if mJ&2 == 0 {
		bj = ax
		bk = ay
		goto y
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if hT&131072 == 0 {
		bj = ax
		bk = ay
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = hT & -196609
	bi = *(*int32)(unsafe.Add(a, uint32(cz)))
	mK = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = mK + 1
	hU = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if hU&-1073741824 != 1073741824 {
		bj = ax
		bk = ay
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = hU & 1073741823
	if ax == 1022 {
		goto cE
	}
	ex = ax
	ey = ay
cF:
	*(*int32)(unsafe.Add(a, uint32(ey+ex<<2)+8)) = bi
	bj = ex + 1
	bk = ey
y:
	hV = hS - 1
	if hV != 0 {
		hS = hV
		ew = ew + 16
		ax = bj
		ay = bk
		goto cD
	}
	s = bj
	o = bk
	t = af
	u = H
	goto c
cE:
	mL = Fn11220(m, ay)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	ex = 0
	ey = mL
	goto cF
cy:
	Fn11222(m, K)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto cz
cB:
	mS = Fn11220(m, bm)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	eB = 0
	eC = mS
	goto cC
ch:
	mW = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	cH = mW
	cI = eD
	aA = L
	aB = N
	aC = O
	aD = P
	goto w
cG:
	s = L
	o = N
	t = O
	u = P
	goto c
cj:
	mY = *(*int32)(unsafe.Add(a, uint32(bo)))
	eF = mY
	goto ck
V:
	h5 = 24
	h6 = 1
	h7 = cE + h6
	if h7 != h6 {
		bo = bo + h5
		eE = eE + h5
		cE = h7
		goto ci
	}
	goto cG
cm:
	m2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	eG = m2
	goto cn
co:
	m5 = Fn11220(m, br)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	eH = 0
	eI = m5
	goto cp
v:
	s = F
	o = G
	t = m7 + cw
	u = ae
	goto c
cH:
	s = aA
	o = aB
	t = aC
	u = aD
	goto c
T:
	ie = 16
	ig = 1
	ih = cK + ig
	if ih != ig {
		cJ = cJ + ie
		eJ = eJ + ie
		cK = ih
		goto cd
	}
	goto cH
cf:
	ne = Fn11220(m, bv)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	eK = 0
	eL = ne
	goto cg
cb:
	eM = *(*int32)(unsafe.Add(a, uint32(o)))
	if eM == 0 {
		goto S
	}
	ij = 1021
	ik = eM
	il = eM + 4092
	goto cc
bd:
	io = *(*int32)(unsafe.Add(a, _consts[59]))
	ip = 1
	cO = io + 4
cI:
	eO = *(*int32)(unsafe.Add(a, uint32(cO)))
	if eO&3 != 2 {
		goto aa
	}
	bC = eO & -4
	iq = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if iq&271 != 8 {
		goto aa
	}
	nj = *(*int32)(unsafe.Add(a, uint32(bC)+20))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+8))
	if nk == 7275 {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(cO))) = eO | 3
	nn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ir = nn | -1073741824
cL:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ir
aa:
	is = ip + 1
	if ah != is {
		ip = is
		cO = cO + 4
		goto cI
	}
	eP = bB
	eQ = io
	it = 1
cM:
	iu = *(*int32)(unsafe.Add(a, uint32(eQ)+4))
	iv = 3
	if iu&iv == iv {
		goto cN
	}
	ft = eP
cO:
	ja = it + 1
	if ja != ah {
		eP = ft
		eQ = eQ + 4
		it = ja
		goto cM
	}
	d = c
	fu = ah
	jb = ft
	jc = cu
	fY = dt
	jd = eq
	goto be
cP:
	ir = iq | 256
	goto cL
cJ:
	nl = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+192))
	if nm == 0 {
		goto cP
	}
	goto cK
cN:
	eR = 0
	v = iu & -4
	j = eR
	k = c + 8
	Q = eR
	aG = eR
i:
	if aG&1 == 0 {
		ai = v
		goto ab
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if cP&1073740800 != 0 {
		goto cQ
	}
	iw = 0
cR:
	if iw == 0 {
		goto cS
	}
	eT = cP
	aH = v
cT:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = eT & 1023
	eU = int32(uint32(eT) >> 10)
	np = *(*int32)(unsafe.Add(a, _consts[57]))
	if 524288 <= uint32(np) {
		goto cU
	}
	nw = 25641976
	nx = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = eU
	ny = 25641992
	nz = *(*int32)(unsafe.Add(a, _consts[54]))
	iB = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = nz - iB
	nA = *(*int32)(unsafe.Add(a, _consts[59]))
	iC = 2
	*(*int32)(unsafe.Add(a, uint32(nA+eU<<(uint(iC)%32)))) = nx<<(uint(iC)%32) | iB
	ai = aH
ab:
	p = Q + 1
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	switch eY&15 - 7 {
	case 0:
		R = ai
		x = j
		y = k
		goto j
	case 1:
		goto cV
	default:
		z = j
		q = k
		A = p
	}
d:
	if z == 0 {
		goto cW
	}
	i5 = z - 1
	i6 = i5
	i7 = q
	i8 = q + i5<<2 + 8
cX:
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if i9 != 0 {
		v = i9
		j = i6
		k = i7
		Q = A
		aG = 1
		goto i
	}
cY:
	ft = eP - A
	goto cO
cQ:
	iw = base.B2i32(uint32(cP) <= 1073741823)
	goto cR
cS:
	eS = cP
	cQ = v
ac:
	if eS&15 != 10 {
		z = j
		q = k
		A = Q
		goto d
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+17)))
	if no&2 == 0 {
		z = j
		q = k
		A = Q
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if 1073741823 < uint32(bD) {
		eS = bD
		cQ = cR
		goto ac
	}
	if bD&1073740800 == 0 {
		eS = bD
		cQ = cR
		goto ac
	}
	eT = bD
	aH = cR
	goto cT
cU:
	ix = *(*int32)(unsafe.Add(a, _consts[59]))
	eV = ix + eU<<2
	nq = *(*int32)(unsafe.Add(a, uint32(eV)))
	if nq&-4 != aH {
		goto cZ
	}
	eX = eV
c0:
	ns = 25641976
	nt = *(*int32)(unsafe.Add(a, _consts[58]))
	iz = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = (eX - ix) >> (uint(iz) % 32)
	nu = 25641992
	nv = *(*int32)(unsafe.Add(a, _consts[54]))
	iA = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = nv - iA
	*(*int32)(unsafe.Add(a, uint32(eX))) = nt<<(uint(iz)%32) | iA
	ai = aH
	goto ab
cZ:
	eW = eV
c1:
	iy = eW + 2097152
	nr = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[64])))
	if aH != nr&-4 {
		eW = iy
		goto c1
	}
	eX = iy
	goto c0
ad:
	if fm == 0 {
		z = bK
		q = bL
		A = p
		goto d
	}
	c1 = fl
	fn = fl + 25
	c2 = 1 - fm
c2:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(c1+9))))
	if ob&2 != 0 {
		goto c3
	}
	i2 = 16
	i3 = 1
	i4 = c2 + i3
	if i4 != i3 {
		c1 = c1 + i2
		fn = fn + i2
		c2 = i4
		goto c2
	}
	z = bK
	q = bL
	A = p
	goto d
j:
	fd = *(*int32)(unsafe.Add(a, uint32(R)+20))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if n0&4 != 0 {
		goto c4
	}
	if fd == 0 {
		z = x
		q = y
		A = p
		goto d
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bI = iQ
	fe = iQ + 24
	cY = 1 - fd
c5:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(bI+8))))
	if n2 == 12 {
		goto c6
	}
	ff = bI
c7:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+9)))
	if n4&2 != 0 {
		goto c8
	}
	iV = 24
	iW = 1
	iX = cY + iW
	if iX != iW {
		bI = bI + iV
		fe = fe + iV
		cY = iX
		goto c5
	}
	z = x
	q = y
	A = p
	goto d
cV:
	if eY&512 != 0 {
		z = j
		q = k
		A = p
		goto d
	}
	if eY&128 == 0 {
		bE = j
		bF = k
		goto ae
	}
	Fn11826(m, ai, c+4124, c+4104)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if iD == 0 {
		bE = j
		bF = k
		goto ae
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	iE = iD
	eZ = nC
	cS = j
	cT = k
c9:
	iF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(iF)+9)))
	if nD&2 != 0 {
		goto da
	}
	e2 = cS
	e3 = cT
db:
	iG = iE - 1
	if iG != 0 {
		iE = iG
		eZ = eZ + 16
		cS = e2
		cT = e3
		goto c9
	}
	bE = e2
	bF = e3
ae:
	nH = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)+88))
	w = m.T0[nI].(func(*base.Module, int32, int32, int32) int32)(m, ai, c+4124, c+4104)
	a = m.M
	nJ = m.ExcPending
	if nJ != 0 {
		goto a
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if w == 0 {
		fl = iH
		fm = e4
		bK = bE
		bL = bF
		goto ad
	}
	if e4 != 0 {
		goto dc
	}
	bG = bE
	bH = bF
dd:
	cX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 1073741823 < uint32(cX) {
		R = w
		x = bG
		y = bH
		goto j
	}
	if cX&1073740800 == 0 {
		R = w
		x = bG
		y = bH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cX & 1023
	e9 = int32(uint32(cX) >> 10)
	nO = *(*int32)(unsafe.Add(a, _consts[57]))
	if 524288 <= uint32(nO) {
		goto de
	}
	nV = 25641976
	nW = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = e9
	nX = 25641992
	nY = *(*int32)(unsafe.Add(a, _consts[54]))
	iO = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = nY - iO
	nZ = *(*int32)(unsafe.Add(a, _consts[59]))
	iP = 2
	*(*int32)(unsafe.Add(a, uint32(nZ+e9<<(uint(iP)%32)))) = nW<<(uint(iP)%32) | iO
	R = w
	x = bG
	y = bH
	goto j
da:
	nE = *(*int32)(unsafe.Add(a, uint32(iF)))
	if cS == 1022 {
		goto df
	}
	e0 = cS
	e1 = cT
dg:
	*(*int32)(unsafe.Add(a, uint32(e1+e0<<2)+8)) = nE
	e2 = e0 + 1
	e3 = e1
	goto db
df:
	nF = Fn11220(m, cT)
	a = m.M
	nG = m.ExcPending
	if nG != 0 {
		goto a
	}
	e0 = 0
	e1 = nF
	goto dg
dc:
	cU = iH
	iI = e4
	cV = bE
	cW = bF
dh:
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(cU+9))))
	if nK&2 != 0 {
		goto di
	}
	e7 = cV
	e8 = cW
dj:
	iJ = iI - 1
	if iJ != 0 {
		cU = cU + 16
		iI = iJ
		cV = e7
		cW = e8
		goto dh
	}
	bG = e7
	bH = e8
	goto dd
di:
	nL = *(*int32)(unsafe.Add(a, uint32(cU)))
	if cV == 1022 {
		goto dk
	}
	e5 = cV
	e6 = cW
dl:
	*(*int32)(unsafe.Add(a, uint32(e6+e5<<2)+8)) = nL
	e7 = e5 + 1
	e8 = e6
	goto dj
dk:
	nM = Fn11220(m, cW)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	e5 = 0
	e6 = nM
	goto dl
de:
	iK = *(*int32)(unsafe.Add(a, _consts[59]))
	fa = iK + e9<<2
	nP = *(*int32)(unsafe.Add(a, uint32(fa)))
	if nP&-4 != w {
		goto dm
	}
	fc = fa
dn:
	nR = 25641976
	nS = *(*int32)(unsafe.Add(a, _consts[58]))
	iM = 2
	*(*int32)(unsafe.Add(a, _consts[58])) = (fc - iK) >> (uint(iM) % 32)
	nT = 25641992
	nU = *(*int32)(unsafe.Add(a, _consts[54]))
	iN = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = nU - iN
	*(*int32)(unsafe.Add(a, uint32(fc))) = nS<<(uint(iM)%32) | iN
	R = w
	x = bG
	y = bH
	goto j
dm:
	fb = fa
do:
	iL = fb + 2097152
	nQ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[64])))
	if w != nQ&-4 {
		fb = iL
		goto do
	}
	fc = iL
	goto dn
c4:
	n1 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	fl = n1
	fm = fd
	bK = x
	bL = y
	goto ad
c6:
	n3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	ff = n3
	goto c7
c8:
	iR = *(*int32)(unsafe.Add(a, uint32(ff)))
	iS = 1
	if cY == 0 {
		v = iR
		j = x
		k = y
		Q = p
		aG = iS
		goto i
	}
	bJ = fe
	cZ = x
	iT = 0
	c0 = y
dp:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+8))))
	if n5 == 12 {
		goto dq
	}
	fg = bJ
dr:
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(fg)+9)))
	if n7&2 != 0 {
		goto ds
	}
	fj = cZ
	fk = c0
dt:
	iU = iT - 1
	if iU != cY {
		bJ = bJ + 24
		cZ = fj
		iT = iU
		c0 = fk
		goto dp
	}
	v = iR
	j = fj
	k = fk
	Q = p
	aG = iS
	goto i
dq:
	n6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	fg = n6
	goto dr
ds:
	n8 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if cZ == 1022 {
		goto du
	}
	fh = cZ
	fi = c0
dv:
	*(*int32)(unsafe.Add(a, uint32(fi+fh<<2)+8)) = n8
	fj = fh + 1
	fk = fi
	goto dt
du:
	n9 = Fn11220(m, c0)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	fh = 0
	fi = n9
	goto dv
c3:
	iY = *(*int32)(unsafe.Add(a, uint32(c1)))
	iZ = 1
	if c2 == 0 {
		v = iY
		j = bK
		k = bL
		Q = p
		aG = iZ
		goto i
	}
	i0 = 0
	c3 = fn
	c4 = bK
	c5 = bL
dw:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if oc&2 != 0 {
		goto dx
	}
	fq = c4
	fr = c5
dy:
	i1 = i0 - 1
	if i1 != c2 {
		i0 = i1
		c3 = c3 + 16
		c4 = fq
		c5 = fr
		goto dw
	}
	v = iY
	j = fq
	k = fr
	Q = p
	aG = iZ
	goto i
dx:
	od = *(*int32)(unsafe.Add(a, uint32(c3-9)))
	if c4 == 1022 {
		goto dz
	}
	fo = c4
	fp = c5
dA:
	*(*int32)(unsafe.Add(a, uint32(fp+fo<<2)+8)) = od
	fq = fo + 1
	fr = fp
	goto dy
dz:
	oe = Fn11220(m, c5)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	fo = 0
	fp = oe
	goto dA
cW:
	fs = *(*int32)(unsafe.Add(a, uint32(q)))
	if fs == 0 {
		goto cY
	}
	i6 = 1021
	i7 = fs
	i8 = fs + 4092
	goto cX
bf:
	*(*int32)(unsafe.Add(a, _consts[63])) = je
	goto bg
z:
	kD = 0
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = kD
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = kD
	oR = m.G0
	db = oR - 16
	m.G0 = db
	oS = *(*int32)(unsafe.Add(a, _consts[53]))
	jv = Fn27780(m, oS, 1, db+8)
	a = m.M
	if jv != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 0
	kE = *(*int64)(unsafe.Add(a, uint32(db)+8))
	kF = 1000000000
	kG = base.I64_div_u_s(kE, kF)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = kG
	pZ = kE - kG*kF
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = uint32(pZ)
dC:
	m.G0 = db + 16
	oT = 25642024
	p0 = *(*int64)(unsafe.Add(a, _consts[79]))
	p1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))))
	p2 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, _consts[79])) = p0 + (p1 - pX + (p2-pY)*1000000000)
	jw = 1
	oU = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if oU != jw {
		e = d
		bO = fu
		dd = jb
		aJ = jw
		fD = jc
		aO = fY
		aK = jd
		goto s
	}
	oV = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9443(m, oV)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 0
	fZ = 0
	*(*int64)(unsafe.Add(a, _consts[61])) = fZ
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = fZ
	oX = m.G0
	dc = oX - 16
	m.G0 = dc
	oY = *(*int32)(unsafe.Add(a, _consts[53]))
	jx = Fn27780(m, oY, 1, dc+8)
	a = m.M
	if jx != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = 0
	kH = *(*int64)(unsafe.Add(a, uint32(dc)+8))
	kI = 1000000000
	kJ = base.I64_div_u_s(kH, kI)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[66]))) = kJ
	p3 = kH - kJ*kI
	*(*uint32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = uint32(p3)
dE:
	m.G0 = dc + 16
	ds = d
	kY = fY
	goto C
bh:
	if ah == 1 {
		goto z
	}
	oj = *(*int32)(unsafe.Add(a, _consts[59]))
	fv = 4
	jf = fu - 1
	c7 = oj
dF:
	jg = fv + c7
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = 3
	if jh&ji != ji {
		fw = c7
		goto af
	}
	B = jh & -4
	*(*int32)(unsafe.Add(a, uint32(jg))) = B
	jj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if jj&256 != 0 {
		fw = c7
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = jj | 256
	ok = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ok + 1
	ol = *(*int32)(unsafe.Add(a, uint32(B)+20))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+8))
	m.T0[om].(func(*base.Module, int32))(m, B)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	oo = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = oo - 1
	op = *(*int32)(unsafe.Add(a, _consts[59]))
	fw = op
af:
	jk = jf - 1
	if jk != 0 {
		fv = fv + 4
		jf = jk
		c7 = fw
		goto dF
	}
	goto z
bi:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	goto bj
dG:
	fx = *(*int32)(unsafe.Add(a, _consts[75]))
	if fx != 0 {
		goto dH
	}
	fy = bN
dI:
	oB = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if oB == 1 {
		goto dJ
	}
	fC = fy
dK:
	*(*int32)(unsafe.Add(a, _consts[76])) = or
	*(*int32)(unsafe.Add(a, _consts[75])) = fC
	if bN != 0 {
		goto e
	}
	if fC == 0 {
		goto e
	}
	da = *(*int32)(unsafe.Add(a, _consts[56]))
	if da == 0 {
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(da)+12))
	if jt == 0 {
		goto e
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(jt))))
	if oP == 1 {
		goto e
	}
	ju = *(*int32)(unsafe.Add(a, uint32(da)))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(ju)+24)))
	if oQ == 149 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = ju
	*(*int32)(unsafe.Add(a, uint32(da))) = 25638744
e:
	goto z
bk:
	os = Fn11223(m)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	goto dG
bl:
	*(*int32)(unsafe.Add(a, uint32(jm)+180)) = jl
	goto bm
dH:
	if bN != 0 {
		goto dL
	}
	jn = fx
dM:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	fy = jn
	goto dI
dL:
	Fn9979(m, fx, bN)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	oA = *(*int32)(unsafe.Add(a, _consts[75]))
	jn = oA
	goto dM
dJ:
	c8 = fy
	aI = os
dN:
	oC = 25642040
	oD = *(*int32)(unsafe.Add(a, _consts[72]))
	jo = 1
	*(*int32)(unsafe.Add(a, _consts[72])) = oD + jo
	oE = *(*int32)(unsafe.Add(a, uint32(aI)))
	jp = oE - jo
	*(*int32)(unsafe.Add(a, uint32(aI))) = jp
	jq = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = jq
	if jp == jq {
		goto dO
	}
	oG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if oG&-1008 != 0 {
		goto ag
	}
	Fn11215(m, aI)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
ag:
	fz = *(*int32)(unsafe.Add(a, _consts[75]))
	if fz == 0 {
		goto dP
	}
	if c8 != 0 {
		goto dQ
	}
	jr = fz
dR:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	c9 = jr
dS:
	oK = Fn11223(m)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, _consts[75]))
	if fA == 0 {
		goto dT
	}
	if c9 != 0 {
		goto dU
	}
	js = fA
dV:
	*(*int32)(unsafe.Add(a, _consts[75])) = 0
	fB = js
dW:
	oO = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if oO != 0 {
		c8 = fB
		aI = oK
		goto dN
	}
	fC = fB
	goto dK
dO:
	Fn11600(m, aI)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto ag
dP:
	c9 = c8
	goto dS
dQ:
	Fn9979(m, fz, c8)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[75]))
	jr = oJ
	goto dR
dT:
	fB = c9
	goto dW
dU:
	Fn9979(m, fA, c9)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, _consts[75]))
	js = oN
	goto dV
dB:
	*(*int32)(unsafe.Add(a, _consts[63])) = jv
	goto dC
dD:
	*(*int32)(unsafe.Add(a, _consts[63])) = jx
	goto dE
aA:
	fE = jz
dX:
	jA = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	Fn9443(m, fE)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	if jA != 0 {
		fE = jA
		goto dX
	}
	goto aB
aC:
	*(*int32)(unsafe.Add(a, _consts[63])) = jB
	goto aD
aE:
	fF = 4
	jC = bO - 1
dY:
	o4 = *(*int32)(unsafe.Add(a, _consts[59]))
	jD = o4 + fF
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	if jE&3 != 2 {
		goto A
	}
	f = jE & -4
	jF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch jF&15 - 7 {
	case 0:
		goto dZ
	case 1:
		goto d0
	default:
	}
A:
	jL = jC - 1
	if jL != 0 {
		fF = fF + 4
		jC = jL
		goto dY
	}
	jM = 4
	ph = *(*int32)(unsafe.Add(a, _consts[59]))
	jN = ph + jM
	fH = jN
	df = jN
	jO = bO<<2 - jM
d1:
	jP = *(*int32)(unsafe.Add(a, uint32(df)))
	if jP&3 == 2 {
		goto d2
	}
d3:
	fI = 4
	jS = jO - fI
	if jS != 0 {
		fH = fH + fI
		df = df + fI
		jO = jS
		goto d1
	}
	goto aF
dZ:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jF&-32 | 17
	Fn11320(m, f)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	goto A
d0:
	o5 = *(*int32)(unsafe.Add(a, _consts[82]))
	jG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	jH = 2
	*(*int32)(unsafe.Add(a, uint32(o5+jG<<(uint(jH)%32)))) = f | 1
	o6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o6&-32 | 17
	jI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	o7 = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = f - o7 | jH
	jJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if jJ&512 == 0 {
		goto d4
	}
	fG = jG
d5:
	pd = 25638688
	pe = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = fG
	pf = *(*int32)(unsafe.Add(a, _consts[82]))
	jK = 1
	*(*int32)(unsafe.Add(a, uint32(pf+fG<<2))) = pe<<(uint(jK)%32) | jK
	goto A
d4:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = jJ | 512
	o8 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o8 + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	m.T0[o9].(func(*base.Module, int32))(m, f)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = pb - 1
	pc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fG = pc
	goto d5
d2:
	pi = 25641992
	pj = *(*int32)(unsafe.Add(a, _consts[54]))
	jQ = 1
	*(*int32)(unsafe.Add(a, _consts[54])) = pj - jQ
	pk = 25641976
	pl = *(*int32)(unsafe.Add(a, _consts[58]))
	jR = 2
	*(*int32)(unsafe.Add(a, uint32(df))) = pl<<(uint(jR)%32) | jQ
	pm = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[58])) = (fH - pm) >> (uint(jR) % 32)
	Fn9443(m, jP&-4)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto d3
aG:
	*(*int32)(unsafe.Add(a, _consts[63])) = jT
	goto aH
aI:
	bR = 0
	dk = e
	dl = aJ
	dm = dh
	dv = aO
	dn = aK
	goto m
aM:
	fO = j2
	fP = bQ
	goto aQ
aN:
	j3 = fN&524287 | 524288
	goto aO
ay:
	fU = j7
d6:
	j8 = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	Fn9443(m, fU)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if j8 != 0 {
		fU = j8
		goto d6
	}
	goto az
ap:
	bS = ka
d7:
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if aL == 0 {
		goto q
	}
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if pC == 1 {
		goto q
	}
	pD = *(*int32)(unsafe.Add(a, uint32(bS)))
	pE = *(*int32)(unsafe.Add(a, uint32(aL)+68))
	kb = base.I32_div_s(pD-pE, int32(28))
	kc = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	if kc == 0 {
		goto q
	}
	kd = 0
	fV = kd
	ke = kd
	aM = kc
d8:
	pF = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	fW = pF + fV
	pG = *(*int32)(unsafe.Add(a, uint32(fW+4)))
	if uint32(kb) < uint32(pG) {
		goto q
	}
	pH = *(*int32)(unsafe.Add(a, uint32(fW+8)))
	if uint32(pH) <= uint32(kb) {
		ak = aM
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(fW)))
	if kf&6 != 0 {
		ak = aM
		goto k
	}
	kg = bS + kf&-8
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+9)))
	if pI&2 == 0 {
		ak = aM
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if kh == 26 {
		goto d9
	}
	kj = dq
	kk = kh
ea:
	if kk&-1008 != 0 {
		ak = aM
		goto k
	}
	Fn11215(m, kj)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	ak = pM
k:
	kl = ke + 1
	if uint32(kl) < uint32(ak) {
		fV = fV + 12
		ke = kl
		aM = ak
		goto d8
	}
q:
	km = *(*int32)(unsafe.Add(a, uint32(bS)+32))
	if km != 0 {
		bS = km
		goto d7
	}
	goto aq
d9:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(dq)+17)))
	if pJ&2 == 0 {
		ak = aM
		goto k
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	pK = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	kj = ki
	kk = pK
	goto ea
ar:
	*(*int32)(unsafe.Add(a, _consts[63])) = ko
	goto as
}
func Fn11286(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, jv, cG, jw, aU, jx, ew, jy, jz, cH, ex, ey, jA, jB, jC, ez int32
	var jD, jE, eA, eB, jF, eC, jG, jH, jI, eD, jJ, jK, eE, eF, jL, jM int32
	var jN, eG, jO, jP, jQ, bK, eH, cI, eI, eJ, jR, jS, bL, cJ, ab, cK int32
	var bM, jT, cL, jU, jV, jW, aV, eK, jX, aW, jY, jZ, j0, eL, eM, j1 int32
	var j2, eN, j3, eO, eP, j4, eQ, eR, j5, j6, eS, aX, eT, e, f, bN int32
	var bO, eU, j7, j8, eV, g, h, K, cM, eW, eX, eY, cN, ac, bP, j9 int32
	var cO, ka, kb, kc, aY, eZ, kd, bQ, ke, e0, e1, e2, e3, kf, kg, kh int32
	var e4, ki, e5, e6, e7, e8, e9, kj, fa, cP, ad, x, cQ, bR, fb, fc int32
	var fd, fe, ae, cR, bS, kk, cS, kl, km, kn, aZ, ff, ko, bT, kp, fg int32
	var kq, kr, fh, ks, kt, ku, fi, cT, fj, fk, y, cU, cV, af, fl, fm int32
	var kv, kw, cW, fn, fo, fp, cX, fq, a0, ag, kx, cY, fr, fs, a1, ky int32
	var cZ, ft, fu, c0, fv, c1, a2, p, L, z, a3, fw, fx, fy, ah, c2 int32
	var bU, kz, c3, kA, kB, kC, a4, fz, kD, bV, kE, fA, kF, kG, fB, kH int32
	var kI, kJ, fC, q, bW, bX, c4, fD, fE, c5, kK, fF, a5, kL, kM, kN int32
	var bY, ai, kO, fG, kP, kQ, fH, kR, fI, aj, c6, kS, c7, fJ, fK, fL int32
	var c8, fM, ak, a6, kT, c9, fN, fO, a7, kU, da, fP, fQ, db, fR, kV int32
	var al, fS, fT, dc, fU, fV, kW, kX, fW, N, bZ, O, dd, fX, fY, fZ int32
	var kY, kZ, k0, f0, am, k1, f1, k2, k3, f2, k4, f3, k5, f4, i, j int32
	var P, de, f5, f6, f7, df, an, b0, k6, dg, k7, k8, k9, a8, f8, la int32
	var b1, lb, f9, ga, gb, gc, a9, lc, ld, le, lf, gd, lg, ge, gf, gg int32
	var gh, gi, lh, gj, dh, ao, A, di, b2, gk, gl, gm, gn, ap, dj, b3 int32
	var li, dk, lj, lk, ll, ba, gp, lm, b4, ln, gq, bb, lo, lp, lq, gr int32
	var lr, ls, lt, gs, dl, gt, gu, B, dm, dn, aq, gv, gw, lu, lv, do int32
	var gx, gy, gz, dp, gA, bc, ar, lw, dq, gB, gC, bd, lx, dr, gD, gE int32
	var ds, gF, dt, be, r, Q, C, bf, gG, gH, gI, as, du, b5, ly, dv int32
	var lz, lA, lB, bg, gJ, lC, b6, lD, gK, bh, lE, lF, lG, gL, lH, lI int32
	var lJ, gM, s, b7, b8, dw, gN, gO, dx, lK, gP, bi, lL, lM, lN, b9 int32
	var at, lO, gQ, lP, lQ, gR, lR, gS, au, dy, lS, dz, gT, gU, gV, dA int32
	var gW, av, bj, lT, dB, gX, gY, bk, lU, dC, gZ, g0, dD, g1, lV, aw int32
	var g2, g3, dE, g4, g5, lW, lX, g6, R, ca, S, dF, g7, g8, g9, lY int32
	var lZ, l1, ha, ax, l2, hb, l3, l4, hc, l5, hd, l6, he, k, l, T int32
	var dG, hf, hg, l7, cb, ay, cc, l8, dH, l9, ma, mb, bl, hh, mc, cd int32
	var md, hi, hj, hk, hl, bm, me, mf, mg, mh, hm, mi, hn, ho, hp, hq int32
	var hr, mj, hs, dI, az, D, dJ, ce, ht, hu, hv, mk, cf, aA, cg, ml int32
	var dK, mm, mn, mo, bn, hw, mp, ch, mq, hx, bo, mr, ms, mt, hy, mu int32
	var mv, mw, hz, dL, hA, hB, E, dM, dN, aB, hC, hD, mx, my, dO, hE int32
	var hF, hG, dP, hH, bp, aC, mz, dQ, hI, hJ, bq, mA, dR, hK, hL, dS int32
	var hM, dT, br, t, U, F, bs, hN, hO, mB, aD, ci, cj, mC, dU, mD int32
	var mE, mF, bt, hP, mG, ck, mH, hQ, bu, mI, mJ, mK, hR, mL, mM, mN int32
	var hS, u, cl, cm, dV, hT, hU, dW, mO, hV, bv, mP, mQ, mR, cn, aE int32
	var mS, hW, mT, mU, hX, mV, hY, aF, dX, mW, dY, hZ, h0, h1, dZ, h2 int32
	var aG, bw, mX, d0, h3, h4, bx, mY, d1, h5, h6, d2, h7, mZ, aH, h8 int32
	var h9, d3, ia, ib, m0, m1, ic, V, co, W, d4, id, ie, ig, m2, m3 int32
	var m4, ih, aI, m5, ii, m6, m7, ij, m8, ik, m9, il, n, o, X, d5 int32
	var im, in, na, cp, aJ, cq, nb, d6, nc, nd, ne, by, io, nf, cr, ng int32
	var ip, iq, ir, is, nh, ni, nj, it, nk, iu, iv, iw, ix, iy, nl, iz int32
	var d7, aK, G, d8, cs, iA, iB, iC, nm, ct, aL, cu, nn, d9, no, np int32
	var nq, bz, iD, nr, cv, ns, iE, nt, nu, iF, nv, nw, nx, iG, ea, iH int32
	var iI, H, eb, ec, aM, iJ, iK, ny, nz, ed, iL, iM, iN, ee, iO, bA int32
	var aN, nA, ef, iP, iQ, bB, nB, eg, iR, iS, eh, iT, ei, bC, v, Y int32
	var I, bD, iU, iV, nC, aO, cw, cx, nD, ej, nE, nF, nG, bE, iW, nH int32
	var cy, nI, iX, nJ, nK, iY, nL, nM, nN, iZ, w, cz, cA, ek, i0, i1 int32
	var el, nO, i2, bF, nP, nQ, nR, cB, aP, nS, i3, nT, nU, i4, nV, i5 int32
	var aQ, em, nW, en, i6, i7, i8, eo, i9, aR, bG, nX, ep, ja, jb, bH int32
	var nY, eq, jc, jd, er, je, nZ, aS, jf, jg, es, jh, ji, n0, n1, jj int32
	var Z, cC, aa, et, jk, jl, jm, n2, n3, n4, jn, aT, n5, jo, n6, n7 int32
	var jp, n8, jq, c, d, J, cD, jr, js, cE, n9, eu, oa, ob, oc, bI int32
	var jt, od, cF, oe, ev, ju, of, og, bJ int32
	var oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot int64
	b = Fn9467(m)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cG == 0 {
		goto aE
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if jx&64 != 0 {
		goto aF
	}
	if aU&4 != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU & 219
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eN
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j3
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(eP) < uint32(j4) {
		goto aH
	}
	eQ = 0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eR = Fn9490(m, eO*24-eN<<2)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto b
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eS = j6 << 2
	aX = eR - eS
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aX
	eT = 0 - eS
	if eT != 0 {
		goto aJ
	}
aK:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bN = e + f*24
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j7&20 != 0 {
		goto aL
	}
	if eU == f {
		goto aM
	}
	if bO&255 != 0 {
		goto aN
	}
aO:
	he = 0
	k = he
	l = he
aP:
	T = k + aX
	dG = k + e
	hf = *(*int32)(unsafe.Add(a, uint32(dG+8)))
	if hf == 12 {
		goto aQ
	}
	cb = hf
	ay = dG
aR:
	if cb != 0 {
		goto aS
	}
	hp = l + 1
	hq = 24
	hr = f*hq - hq
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if mj == 0 {
		goto aT
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	dM = *(*int32)(unsafe.Add(a, _consts[84]))
	dN = dM * 12
	aB = *(*int32)(unsafe.Add(a, _consts[85]))
	if dM == 0 {
		dT = E
		goto z
	}
	hC = 12
	hD = dN - hC
	mx = base.I32_div_u_s(hD, hC)
	if mx&1 == 0 {
		goto aU
	}
	dP = E
	hH = aB
aV:
	if uint32(hD) < 12 {
		dT = dP
		goto z
	}
	bp = dP
	aC = hH
aW:
	mz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if b == mz {
		goto aX
	}
	bq = bp
aY:
	mA = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	if b == mA {
		goto aZ
	}
	dS = bq
a0:
	hM = aC + 24
	if hM != aB+dN {
		bp = dS
		aC = hM
		goto aW
	}
	dT = dS
z:
	if k != hr {
		goto a1
	}
	V = l
	co = E
	W = aB
	d4 = dN
	id = dM
a2:
	if id == 0 {
		c = b
		d = V
		goto a
	}
	ie = 12
	ig = d4 - ie
	m2 = base.I32_div_u_s(ig, ie)
	if m2&1 == 0 {
		goto a3
	}
	ih = W
a4:
	if uint32(ig) < 12 {
		c = b
		d = V
		goto a
	}
	aI = ih
a5:
	m5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if m5 != b {
		goto A
	}
	ii = aI + 4
	m6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if m6 != co {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = V
A:
	m7 = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if m7 != b {
		goto B
	}
	ij = aI + 16
	m8 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if m8 != co {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = V
B:
	ik = aI + 24
	if ik != W+d4 {
		aI = ik
		goto a5
	}
	c = b
	d = V
a:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	bJ = c
c:
	return bJ
b:
	return 0
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jw
	return b
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU & 223
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ew
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jz
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	ex = ew << 2
	if aU&4 != 0 {
		goto a6
	}
	eC = Fn9490(m, cH*24-ex)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	eD = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eC - jI<<(uint(eD)%32)
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eE = jK << (uint(eD) % 32)
	eF = jJ*24 - eE
	if eF == 0 {
		bJ = b
		goto c
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, eC, jL+eE, eF)
	return b
a6:
	ey = Fn9490(m, cH<<4-ex)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ez = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ey - jC<<(uint(ez)%32)
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eA = jE << (uint(ez) % 32)
	eB = jD<<4 - eA
	if eB == 0 {
		bJ = b
		goto c
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, ey, jF+eA, eB)
	return b
a7:
	J = eJ
	cD = bK
	jr = cI << 4
a8:
	js = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if js&65280 == 0 {
		cF = J
		goto C
	}
	if js&255 != 10 {
		bI = J
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	n9 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if n9 != 1 {
		bI = J
		goto d
	}
	eu = cE + 8
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if oa == 7 {
		goto a9
	}
D:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+17)))
	if oc == 0 {
		cF = eu
		goto C
	}
	bI = eu
d:
	jt = *(*int32)(unsafe.Add(a, uint32(bI)))
	od = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = od + 1
	cF = bI
C:
	ot = *(*int64)(unsafe.Add(a, uint32(cF)))
	oe = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	*(*int32)(unsafe.Add(a, uint32(cD+8))) = oe
	*(*int64)(unsafe.Add(a, uint32(cD))) = ot
	ev = 16
	ju = jr - ev
	if ju != 0 {
		J = J + ev
		cD = cD + ev
		jr = ju
		goto a8
	}
	of = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if of == 0 {
		bJ = b
		goto c
	}
	Fn11287(m, l0, b)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto b
	}
	return b
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU & 223
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jN
	eG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eG
	jO = Fn9490(m, eG<<4|8)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto b
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bK = jO - jQ<<2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bK
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(eH) < uint32(cI) {
		goto ba
	}
	eI = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eI
	*(*int64)(unsafe.Add(a, uint32(bK-8))) = -1
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jR == jS {
		goto a7
	}
	bL = 0
bc:
	cJ = bK + bL
	ab = eJ + bL
	cK = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if cK == 0 {
		goto bd
	}
	if cK&65280 == 0 {
		aW = ab
		goto E
	}
	if cK&255 != 10 {
		aV = ab
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ab)))
	jT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if jT != 1 {
		aV = ab
		goto e
	}
	cL = bM + 8
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+16)))
	if jU == 7 {
		goto be
	}
bf:
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+17)))
	if jW == 0 {
		aW = cL
		goto E
	}
	aV = cL
e:
	eK = *(*int32)(unsafe.Add(a, uint32(aV)))
	jX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = jX + 1
	aW = aV
E:
	jY = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = j0
	*(*int32)(unsafe.Add(a, uint32(cJ+4))) = jZ
	eL = jY
bg:
	*(*int32)(unsafe.Add(a, uint32(cJ+8))) = eL
	eM = bL + 16
	if cI<<4 != eM {
		bL = eM
		goto bc
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if j1 == 0 {
		bJ = b
		goto c
	}
	Fn11287(m, l0, b)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto b
	}
	return b
ba:
	eI = eH
	goto bb
bd:
	eL = 0
	goto bg
be:
	jV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if jV == l0 {
		aV = ab
		goto e
	}
	goto bf
aH:
	eQ = eP
	goto aI
aJ:
	base.MemoryFill(m, eR, int32(255), eT)
	goto aK
bh:
	if bO&255 != 0 {
		goto bi
	}
bj:
	il = 0
	n = il
	o = il
bk:
	X = n + aX
	d5 = n + e
	im = *(*int32)(unsafe.Add(a, uint32(d5+8)))
	if im == 12 {
		goto bl
	}
	cp = im
	aJ = d5
bm:
	if cp != 0 {
		goto bn
	}
	iw = o + 1
	ix = 24
	iy = f*ix - ix
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if nl == 0 {
		goto bo
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	eb = *(*int32)(unsafe.Add(a, _consts[84]))
	ec = eb * 12
	aM = *(*int32)(unsafe.Add(a, _consts[85]))
	if eb == 0 {
		ei = H
		goto F
	}
	iJ = 12
	iK = ec - iJ
	ny = base.I32_div_u_s(iK, iJ)
	if ny&1 == 0 {
		goto bp
	}
	ee = H
	iO = aM
bq:
	if uint32(iK) < 12 {
		ei = ee
		goto F
	}
	bA = ee
	aN = iO
br:
	nA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if b == nA {
		goto bs
	}
	bB = bA
bt:
	nB = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	if b == nB {
		goto bu
	}
	eh = bB
bv:
	iT = aN + 24
	if iT != aM+ec {
		bA = eh
		aN = iT
		goto br
	}
	ei = eh
F:
	if n != iy {
		goto bw
	}
	Z = o
	cC = H
	aa = aM
	et = ec
	jk = eb
bx:
	if jk == 0 {
		c = b
		d = Z
		goto a
	}
	jl = 12
	jm = et - jl
	n2 = base.I32_div_u_s(jm, jl)
	if n2&1 == 0 {
		goto by
	}
	jn = aa
bz:
	if uint32(jm) < 12 {
		c = b
		d = Z
		goto a
	}
	aT = jn
bA:
	n5 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if n5 != b {
		goto G
	}
	jo = aT + 4
	n6 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if n6 != cC {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = Z
G:
	n7 = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	if n7 != b {
		goto H
	}
	jp = aT + 16
	n8 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if n8 != cC {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(jp))) = Z
H:
	jq = aT + 24
	if jq != aa+et {
		aT = jq
		goto bA
	}
	c = b
	d = Z
	goto a
aL:
	if eU != f {
		goto bh
	}
	if bO&255 != 0 {
		goto bB
	}
bC:
	eV = 0
	g = eV
	h = eV
bD:
	K = g + aX
	cM = g + e
	eW = *(*int32)(unsafe.Add(a, uint32(cM+8)))
	if eW == 12 {
		goto bE
	}
	cN = eW
	ac = cM
bF:
	if cN&65280 == 0 {
		bQ = ac
		goto I
	}
	if cN&255 != 10 {
		aY = ac
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ac)))
	j9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if j9 != 1 {
		aY = ac
		goto f
	}
	cO = bP + 8
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	if ka == 7 {
		goto bG
	}
bH:
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+17)))
	if kc == 0 {
		bQ = cO
		goto I
	}
	aY = cO
f:
	eZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	kd = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kd + 1
	bQ = aY
I:
	oh = *(*int64)(unsafe.Add(a, uint32(bQ)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ke
	*(*int64)(unsafe.Add(a, uint32(K+4))) = oh
	e0 = 16
	e1 = g + e
	e2 = *(*int32)(unsafe.Add(a, uint32(e1+e0)))
	*(*int32)(unsafe.Add(a, uint32(K+e0))) = e2
	e3 = 20
	kf = *(*int32)(unsafe.Add(a, uint32(e1+e3)))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e4 = kg + (e2|kh)<<2
	ki = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(K+12))) = ki
	*(*int32)(unsafe.Add(a, uint32(K+e3))) = kf
	*(*int32)(unsafe.Add(a, uint32(e4))) = g
	e5 = h + 1
	e6 = g + 24
	if f*24 != e6 {
		g = e6
		h = e5
		goto bD
	}
	c = b
	d = e5
	goto a
bB:
	Fn11287(m, l0, b)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto b
	}
	goto bC
bI:
	e7 = h + 1
	e8 = 24
	e9 = f*e8 - e8
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if kj == 0 {
		goto bJ
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	cU = *(*int32)(unsafe.Add(a, _consts[84]))
	cV = cU * 12
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	if cU == 0 {
		c1 = y
		goto J
	}
	fl = 12
	fm = cV - fl
	kv = base.I32_div_u_s(fm, fl)
	if kv&1 == 0 {
		goto bK
	}
	cX = y
	fq = af
bL:
	if uint32(fm) < 12 {
		c1 = cX
		goto J
	}
	a0 = cX
	ag = fq
bM:
	kx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b == kx {
		goto bN
	}
	a1 = a0
bO:
	ky = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if b == ky {
		goto bP
	}
	c0 = a1
bQ:
	fv = ag + 24
	if fv != af+cV {
		a0 = c0
		ag = fv
		goto bM
	}
	c1 = c0
J:
	if g != e9 {
		goto bR
	}
	N = h
	bZ = y
	O = af
	dd = cV
	fX = cU
bS:
	if fX == 0 {
		c = b
		d = N
		goto a
	}
	fY = 12
	fZ = dd - fY
	kY = base.I32_div_u_s(fZ, fY)
	if kY&1 == 0 {
		goto bT
	}
	f0 = O
bU:
	if uint32(fZ) < 12 {
		c = b
		d = N
		goto a
	}
	am = f0
bV:
	k1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if k1 != b {
		goto K
	}
	f1 = am + 4
	k2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if k2 != bZ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = N
K:
	k3 = *(*int32)(unsafe.Add(a, uint32(am+12)))
	if k3 != b {
		goto L
	}
	f2 = am + 16
	k4 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if k4 != bZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = N
L:
	f3 = am + 24
	if f3 != O+dd {
		am = f3
		goto bV
	}
	c = b
	d = N
	goto a
bE:
	eX = *(*int32)(unsafe.Add(a, uint32(cM)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+8))
	if eY == 0 {
		goto bI
	}
	cN = eY
	ac = eX
	goto bF
bG:
	kb = *(*int32)(unsafe.Add(a, uint32(cO)))
	if kb == l0 {
		aY = ac
		goto f
	}
	goto bH
bJ:
	if g == e9 {
		c = b
		d = h
		goto a
	}
	fa = 24
	cP = g
	ad = h
	x = K
	cQ = e7
bW:
	bR = cP + e
	fb = bR + 24
	fc = *(*int32)(unsafe.Add(a, uint32(bR+32)))
	if fc == 12 {
		goto bX
	}
	ae = fb
	cR = fc
bY:
	if cR&65280 == 0 {
		bT = ae
		goto M
	}
	if cR&255 != 10 {
		aZ = ae
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	kk = *(*int32)(unsafe.Add(a, uint32(bS)))
	if kk != 1 {
		aZ = ae
		goto g
	}
	cS = bS + 8
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+16)))
	if kl == 7 {
		goto bZ
	}
b0:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+17)))
	if kn == 0 {
		bT = cS
		goto M
	}
	aZ = cS
g:
	ff = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ko = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ko + 1
	bT = aZ
M:
	oi = *(*int64)(unsafe.Add(a, uint32(bT)))
	kp = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = kp
	*(*int64)(unsafe.Add(a, uint32(x))) = oi
	fg = *(*int32)(unsafe.Add(a, uint32(bR+40)))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = fg
	kq = *(*int32)(unsafe.Add(a, uint32(bR+44)))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fh = (fg | kr) << 2
	ks = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kt = *(*int32)(unsafe.Add(a, uint32(fh+ks)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(ku+fh))) = ad * 24
	fi = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(fi) <= uint32(ad) {
		goto N
	}
	if uint32(cQ) < uint32(fi) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
N:
	cT = ad + 1
	fj = x + 24
b1:
	fk = cP + 24
	if f*fa-fa != fk {
		cP = fk
		ad = cT
		x = fj
		cQ = cQ + 1
		goto bW
	}
	c = b
	d = cT
	goto a
bX:
	fd = *(*int32)(unsafe.Add(a, uint32(fb)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+8))
	if fe == 0 {
		cT = ad
		fj = x
		goto b1
	}
	ae = fd
	cR = fe
	goto bY
bZ:
	km = *(*int32)(unsafe.Add(a, uint32(cS)))
	if km == l0 {
		aZ = ae
		goto g
	}
	goto b0
bK:
	kw = *(*int32)(unsafe.Add(a, uint32(af)))
	if b == kw {
		goto b2
	}
	fp = y
b3:
	cX = fp
	fq = af + 12
	goto bL
b2:
	cW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if uint32(cW) < uint32(y) {
		goto b4
	}
	fn = y
b5:
	if uint32(h) < uint32(cW) {
		goto b6
	}
	fo = y
b7:
	fp = fo
	goto b3
b4:
	fn = cW
	goto b5
b6:
	fo = fn
	goto b7
bN:
	cY = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if uint32(cY) < uint32(a0) {
		goto b8
	}
	fr = a0
b9:
	if uint32(h) < uint32(cY) {
		goto ca
	}
	fs = a0
cb:
	a1 = fs
	goto bO
b8:
	fr = cY
	goto b9
ca:
	fs = fr
	goto cb
bP:
	cZ = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	if uint32(cZ) < uint32(a1) {
		goto cc
	}
	ft = a1
cd:
	if uint32(h) < uint32(cZ) {
		goto ce
	}
	fu = a1
cf:
	c0 = fu
	goto bQ
cc:
	ft = cZ
	goto cd
ce:
	fu = ft
	goto cf
bR:
	a2 = c1
	p = h
	L = g + e + 24
	z = K
	a3 = e7
cg:
	fw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if fw == 12 {
		goto ch
	}
	ah = L
	c2 = fw
ci:
	if c2&65280 == 0 {
		bV = ah
		goto O
	}
	if c2&255 != 10 {
		a4 = ah
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	kz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if kz != 1 {
		a4 = ah
		goto h
	}
	c3 = bU + 8
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+16)))
	if kA == 7 {
		goto cj
	}
ck:
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+17)))
	if kC == 0 {
		bV = c3
		goto O
	}
	a4 = c3
h:
	fz = *(*int32)(unsafe.Add(a, uint32(a4)))
	kD = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = kD + 1
	bV = a4
O:
	oj = *(*int64)(unsafe.Add(a, uint32(bV)))
	kE = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = kE
	*(*int64)(unsafe.Add(a, uint32(z))) = oj
	fA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = fA
	kF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	fB = (fA | kG) << 2
	kH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kI = *(*int32)(unsafe.Add(a, uint32(fB+kH)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(kJ+fB))) = p * 24
	fC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(fC) <= uint32(p) {
		goto P
	}
	if uint32(a3) < uint32(fC) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
P:
	if uint32(a2) <= uint32(a3) {
		goto cl
	}
	fS = a2
cm:
	fT = fS
	dc = p + 1
	fU = z + 24
cn:
	fV = L + 24
	if fV != bN {
		a2 = fT
		p = dc
		L = fV
		z = fU
		a3 = a3 + 1
		goto cg
	}
	kW = *(*int32)(unsafe.Add(a, _consts[85]))
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fW = *(*int32)(unsafe.Add(a, _consts[84]))
	N = dc
	bZ = kX
	O = kW
	dd = fW * 12
	fX = fW
	goto bS
ch:
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	if fy == 0 {
		fT = a2
		dc = p
		fU = z
		goto cn
	}
	ah = fx
	c2 = fy
	goto ci
cj:
	kB = *(*int32)(unsafe.Add(a, uint32(c3)))
	if kB == l0 {
		a4 = ah
		goto h
	}
	goto ck
cl:
	q = *(*int32)(unsafe.Add(a, _consts[85]))
	bW = 12
	bX = q + bW
	c4 = *(*int32)(unsafe.Add(a, _consts[84]))
	fD = c4 * bW
	fE = q + fD
	c5 = fD - bW
	kK = base.I32_div_u_s(c5, bW)
	fF = kK & 1
	a5 = a2
co:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if kL == 0 {
		goto Q
	}
	if c4 == 0 {
		goto cp
	}
	if fF != 0 {
		bY = q
		goto i
	}
	kM = *(*int32)(unsafe.Add(a, uint32(q)))
	if kM != b {
		bY = bX
		goto i
	}
	kN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if kN != a5 {
		bY = bX
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p
	bY = bX
i:
	if uint32(c5) < 12 {
		goto Q
	}
	ai = bY
cq:
	kO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if kO != b {
		goto R
	}
	fG = ai + 4
	kP = *(*int32)(unsafe.Add(a, uint32(fG)))
	if kP != a5 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
R:
	kQ = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if kQ != b {
		goto S
	}
	fH = ai + 16
	kR = *(*int32)(unsafe.Add(a, uint32(fH)))
	if kR != a5 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = p
S:
	fI = ai + 24
	if fI != fE {
		ai = fI
		goto cq
	}
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c4 == 0 {
		goto cr
	}
	c6 = a5 + 1
	if fF != 0 {
		goto cs
	}
	kS = *(*int32)(unsafe.Add(a, uint32(q)))
	if b != kS {
		goto ct
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(c7) < uint32(aj) {
		goto cu
	}
	fJ = aj
cv:
	if uint32(c7) < uint32(c6) {
		goto cw
	}
	fK = fJ
cx:
	fL = fK
cy:
	c8 = fL
	fM = bX
cz:
	if uint32(c5) < 12 {
		al = c8
		goto j
	}
	ak = fM
	a6 = c8
cA:
	kT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b == kT {
		goto cB
	}
	a7 = a6
cC:
	kU = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if b == kU {
		goto cD
	}
	db = a7
cE:
	fR = ak + 24
	if fR != fE {
		ak = fR
		a6 = db
		goto cA
	}
	al = db
j:
	if uint32(al) <= uint32(a3) {
		a5 = al
		goto co
	}
	fS = al
	goto cm
cp:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	al = kV
	goto j
cr:
	al = aj
	goto j
cs:
	c8 = aj
	fM = q
	goto cz
ct:
	fL = aj
	goto cy
cu:
	fJ = c7
	goto cv
cw:
	fK = aj
	goto cx
cB:
	c9 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if uint32(c9) < uint32(a6) {
		goto cF
	}
	fN = a6
cG:
	if uint32(c9) < uint32(c6) {
		goto cH
	}
	fO = fN
cI:
	a7 = fO
	goto cC
cF:
	fN = c9
	goto cG
cH:
	fO = a6
	goto cI
cD:
	da = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	if uint32(da) < uint32(a7) {
		goto cJ
	}
	fP = a7
cK:
	if uint32(da) < uint32(c6) {
		goto cL
	}
	fQ = fP
cM:
	db = fQ
	goto cE
cJ:
	fP = da
	goto cK
cL:
	fQ = a7
	goto cM
bT:
	kZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if kZ != b {
		goto T
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if k0 != bZ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
T:
	f0 = O + 12
	goto bU
aM:
	if bO&255 != 0 {
		goto cN
	}
cO:
	f4 = 0
	i = f4
	j = f4
cP:
	P = i + aX
	de = i + e
	f5 = *(*int32)(unsafe.Add(a, uint32(de+8)))
	if f5 == 12 {
		goto cQ
	}
	df = f5
	an = de
cR:
	if df&65280 == 0 {
		b1 = an
		goto U
	}
	if df&255 != 10 {
		a8 = an
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if k6 != 1 {
		a8 = an
		goto k
	}
	dg = b0 + 8
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+16)))
	if k7 == 7 {
		goto cS
	}
cT:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+17)))
	if k9 == 0 {
		b1 = dg
		goto U
	}
	a8 = dg
k:
	f8 = *(*int32)(unsafe.Add(a, uint32(a8)))
	la = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = la + 1
	b1 = a8
U:
	ok = *(*int64)(unsafe.Add(a, uint32(b1)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(P))) = lb
	*(*int64)(unsafe.Add(a, uint32(P+4))) = ok
	f9 = 16
	ga = i + e
	gb = *(*int32)(unsafe.Add(a, uint32(ga+f9)))
	*(*int32)(unsafe.Add(a, uint32(P+f9))) = gb
	gc = 20
	a9 = *(*int32)(unsafe.Add(a, uint32(ga+gc)))
	*(*int32)(unsafe.Add(a, uint32(P+gc))) = a9
	if a9 == 0 {
		goto V
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	if lc&64 != 0 {
		goto V
	}
	ld = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ld + 1
V:
	le = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gd = le + (lf|gb)<<2
	lg = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(P+12))) = lg
	*(*int32)(unsafe.Add(a, uint32(gd))) = i
	ge = j + 1
	gf = i + 24
	if f*24 != gf {
		i = gf
		j = ge
		goto cP
	}
	c = b
	d = ge
	goto a
cN:
	Fn11287(m, l0, b)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto b
	}
	goto cO
cU:
	gg = j + 1
	gh = 24
	gi = f*gh - gh
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if lh == 0 {
		goto cV
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	dm = *(*int32)(unsafe.Add(a, _consts[84]))
	dn = dm * 12
	aq = *(*int32)(unsafe.Add(a, _consts[85]))
	if dm == 0 {
		dt = B
		goto W
	}
	gv = 12
	gw = dn - gv
	lu = base.I32_div_u_s(gw, gv)
	if lu&1 == 0 {
		goto cW
	}
	dp = B
	gA = aq
cX:
	if uint32(gw) < 12 {
		dt = dp
		goto W
	}
	bc = dp
	ar = gA
cY:
	lw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if b == lw {
		goto cZ
	}
	bd = bc
c0:
	lx = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if b == lx {
		goto c1
	}
	ds = bd
c2:
	gF = ar + 24
	if gF != aq+dn {
		bc = ds
		ar = gF
		goto cY
	}
	dt = ds
W:
	if i != gi {
		goto c3
	}
	R = j
	ca = B
	S = aq
	dF = dn
	g7 = dm
c4:
	if g7 == 0 {
		c = b
		d = R
		goto a
	}
	g8 = 12
	g9 = dF - g8
	lY = base.I32_div_u_s(g9, g8)
	if lY&1 == 0 {
		goto c5
	}
	ha = S
c6:
	if uint32(g9) < 12 {
		c = b
		d = R
		goto a
	}
	ax = ha
c7:
	l2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if l2 != b {
		goto X
	}
	hb = ax + 4
	l3 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if l3 != ca {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = R
X:
	l4 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if l4 != b {
		goto Y
	}
	hc = ax + 16
	l5 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if l5 != ca {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = R
Y:
	hd = ax + 24
	if hd != S+dF {
		ax = hd
		goto c7
	}
	c = b
	d = R
	goto a
cQ:
	f6 = *(*int32)(unsafe.Add(a, uint32(de)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+8))
	if f7 == 0 {
		goto cU
	}
	df = f7
	an = f6
	goto cR
cS:
	k8 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if k8 == l0 {
		a8 = an
		goto k
	}
	goto cT
cV:
	if i == gi {
		c = b
		d = j
		goto a
	}
	gj = 24
	dh = i
	ao = j
	A = P
	di = gg
c8:
	b2 = dh + e
	gk = b2 + 24
	gl = *(*int32)(unsafe.Add(a, uint32(b2+32)))
	if gl == 12 {
		goto c9
	}
	ap = gk
	dj = gl
da:
	if dj&65280 == 0 {
		b4 = ap
		goto Z
	}
	if dj&255 != 10 {
		ba = ap
		goto l
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	li = *(*int32)(unsafe.Add(a, uint32(b3)))
	if li != 1 {
		ba = ap
		goto l
	}
	dk = b3 + 8
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	if lj == 7 {
		goto db
	}
dc:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+17)))
	if ll == 0 {
		b4 = dk
		goto Z
	}
	ba = dk
l:
	gp = *(*int32)(unsafe.Add(a, uint32(ba)))
	lm = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = lm + 1
	b4 = ba
Z:
	ol = *(*int64)(unsafe.Add(a, uint32(b4)))
	ln = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ln
	*(*int64)(unsafe.Add(a, uint32(A))) = ol
	gq = *(*int32)(unsafe.Add(a, uint32(b2+40)))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gq
	bb = *(*int32)(unsafe.Add(a, uint32(b2+44)))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bb
	if bb == 0 {
		goto aa
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	if lo&64 != 0 {
		goto aa
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = lp + 1
aa:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gr = (lq | gq) << 2
	lr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ls = *(*int32)(unsafe.Add(a, uint32(gr+lr)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(lt+gr))) = ao * 24
	gs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(gs) <= uint32(ao) {
		goto ab
	}
	if uint32(di) < uint32(gs) {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
ab:
	dl = ao + 1
	gt = A + 24
dd:
	gu = dh + 24
	if f*gj-gj != gu {
		dh = gu
		ao = dl
		A = gt
		di = di + 1
		goto c8
	}
	c = b
	d = dl
	goto a
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(gk)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+8))
	if gn == 0 {
		dl = ao
		gt = A
		goto dd
	}
	ap = gm
	dj = gn
	goto da
db:
	lk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if lk == l0 {
		ba = ap
		goto l
	}
	goto dc
cW:
	lv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if b == lv {
		goto de
	}
	gz = B
df:
	dp = gz
	gA = aq + 12
	goto cX
de:
	do = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if uint32(do) < uint32(B) {
		goto dg
	}
	gx = B
dh:
	if uint32(j) < uint32(do) {
		goto di
	}
	gy = B
dj:
	gz = gy
	goto df
dg:
	gx = do
	goto dh
di:
	gy = gx
	goto dj
cZ:
	dq = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if uint32(dq) < uint32(bc) {
		goto dk
	}
	gB = bc
dl:
	if uint32(j) < uint32(dq) {
		goto dm
	}
	gC = bc
dn:
	bd = gC
	goto c0
dk:
	gB = dq
	goto dl
dm:
	gC = gB
	goto dn
c1:
	dr = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if uint32(dr) < uint32(bd) {
		goto do
	}
	gD = bd
dp:
	if uint32(j) < uint32(dr) {
		goto dq
	}
	gE = bd
dr:
	ds = gE
	goto c2
do:
	gD = dr
	goto dp
dq:
	gE = gD
	goto dr
c3:
	be = dt
	r = j
	Q = i + e + 24
	C = P
	bf = gg
ds:
	gG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if gG == 12 {
		goto dt
	}
	as = Q
	du = gG
du:
	if du&65280 == 0 {
		b6 = as
		goto ac
	}
	if du&255 != 10 {
		bg = as
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(as)))
	ly = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ly != 1 {
		bg = as
		goto m
	}
	dv = b5 + 8
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	if lz == 7 {
		goto dv
	}
dw:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+17)))
	if lB == 0 {
		b6 = dv
		goto ac
	}
	bg = dv
m:
	gJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	lC = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = lC + 1
	b6 = bg
ac:
	om = *(*int64)(unsafe.Add(a, uint32(b6)))
	lD = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = lD
	*(*int64)(unsafe.Add(a, uint32(C))) = om
	gK = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = gK
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bh
	if bh == 0 {
		goto ad
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+4)))
	if lE&64 != 0 {
		goto ad
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = lF + 1
ad:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gL = (lG | gK) << 2
	lH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(gL+lH)))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(lJ+gL))) = r * 24
	gM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(gM) <= uint32(r) {
		goto ae
	}
	if uint32(bf) < uint32(gM) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
ae:
	if uint32(be) <= uint32(bf) {
		goto dx
	}
	g2 = be
dy:
	g3 = g2
	dE = r + 1
	g4 = C + 24
dz:
	g5 = Q + 24
	if g5 != bN {
		be = g3
		r = dE
		Q = g5
		C = g4
		bf = bf + 1
		goto ds
	}
	lW = *(*int32)(unsafe.Add(a, _consts[85]))
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g6 = *(*int32)(unsafe.Add(a, _consts[84]))
	R = dE
	ca = lX
	S = lW
	dF = g6 * 12
	g7 = g6
	goto c4
dt:
	gH = *(*int32)(unsafe.Add(a, uint32(Q)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	if gI == 0 {
		g3 = be
		dE = r
		g4 = C
		goto dz
	}
	as = gH
	du = gI
	goto du
dv:
	lA = *(*int32)(unsafe.Add(a, uint32(dv)))
	if lA == l0 {
		bg = as
		goto m
	}
	goto dw
dx:
	s = *(*int32)(unsafe.Add(a, _consts[85]))
	b7 = 12
	b8 = s + b7
	dw = *(*int32)(unsafe.Add(a, _consts[84]))
	gN = dw * b7
	gO = s + gN
	dx = gN - b7
	lK = base.I32_div_u_s(dx, b7)
	gP = lK & 1
	bi = be
dA:
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if lL == 0 {
		goto af
	}
	if dw == 0 {
		goto dB
	}
	if gP != 0 {
		b9 = s
		goto n
	}
	lM = *(*int32)(unsafe.Add(a, uint32(s)))
	if lM != b {
		b9 = b8
		goto n
	}
	lN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if lN != bi {
		b9 = b8
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = r
	b9 = b8
n:
	if uint32(dx) < 12 {
		goto af
	}
	at = b9
dC:
	lO = *(*int32)(unsafe.Add(a, uint32(at)))
	if lO != b {
		goto ag
	}
	gQ = at + 4
	lP = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if lP != bi {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = r
ag:
	lQ = *(*int32)(unsafe.Add(a, uint32(at+12)))
	if lQ != b {
		goto ah
	}
	gR = at + 16
	lR = *(*int32)(unsafe.Add(a, uint32(gR)))
	if lR != bi {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = r
ah:
	gS = at + 24
	if gS != gO {
		at = gS
		goto dC
	}
af:
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dw == 0 {
		goto dD
	}
	dy = bi + 1
	if gP != 0 {
		goto dE
	}
	lS = *(*int32)(unsafe.Add(a, uint32(s)))
	if b != lS {
		goto dF
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if uint32(dz) < uint32(au) {
		goto dG
	}
	gT = au
dH:
	if uint32(dz) < uint32(dy) {
		goto dI
	}
	gU = gT
dJ:
	gV = gU
dK:
	dA = gV
	gW = b8
dL:
	if uint32(dx) < 12 {
		aw = dA
		goto o
	}
	av = gW
	bj = dA
dM:
	lT = *(*int32)(unsafe.Add(a, uint32(av)))
	if b == lT {
		goto dN
	}
	bk = bj
dO:
	lU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	if b == lU {
		goto dP
	}
	dD = bk
dQ:
	g1 = av + 24
	if g1 != gO {
		av = g1
		bj = dD
		goto dM
	}
	aw = dD
o:
	if uint32(aw) <= uint32(bf) {
		bi = aw
		goto dA
	}
	g2 = aw
	goto dy
dB:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aw = lV
	goto o
dD:
	aw = au
	goto o
dE:
	dA = au
	gW = s
	goto dL
dF:
	gV = au
	goto dK
dG:
	gT = dz
	goto dH
dI:
	gU = au
	goto dJ
dN:
	dB = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if uint32(dB) < uint32(bj) {
		goto dR
	}
	gX = bj
dS:
	if uint32(dB) < uint32(dy) {
		goto dT
	}
	gY = gX
dU:
	bk = gY
	goto dO
dR:
	gX = dB
	goto dS
dT:
	gY = bj
	goto dU
dP:
	dC = *(*int32)(unsafe.Add(a, uint32(av+16)))
	if uint32(dC) < uint32(bk) {
		goto dV
	}
	gZ = bk
dW:
	if uint32(dC) < uint32(dy) {
		goto dX
	}
	g0 = gZ
dY:
	dD = g0
	goto dQ
dV:
	gZ = dC
	goto dW
dX:
	g0 = bk
	goto dY
c5:
	lZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if lZ != b {
		goto ai
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if l1 != ca {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
ai:
	ha = S + 12
	goto c6
aN:
	Fn11287(m, l0, b)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto b
	}
	goto aO
aQ:
	hg = *(*int32)(unsafe.Add(a, uint32(dG)))
	l7 = *(*int32)(unsafe.Add(a, uint32(hg)+8))
	cb = l7
	ay = hg
	goto aR
aS:
	if cb&65280 == 0 {
		cd = ay
		goto aj
	}
	if cb&255 != 10 {
		bl = ay
		goto p
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ay)))
	l8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if l8 != 1 {
		bl = ay
		goto p
	}
	dH = cc + 8
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	if l9 == 7 {
		goto dZ
	}
d0:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+17)))
	if mb == 0 {
		cd = dH
		goto aj
	}
	bl = dH
p:
	hh = *(*int32)(unsafe.Add(a, uint32(bl)))
	mc = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = mc + 1
	cd = bl
aj:
	on = *(*int64)(unsafe.Add(a, uint32(cd)+4))
	md = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(T))) = md
	*(*int64)(unsafe.Add(a, uint32(T+4))) = on
	hi = 16
	hj = k + e
	hk = *(*int32)(unsafe.Add(a, uint32(hj+hi)))
	*(*int32)(unsafe.Add(a, uint32(T+hi))) = hk
	hl = 20
	bm = *(*int32)(unsafe.Add(a, uint32(hj+hl)))
	*(*int32)(unsafe.Add(a, uint32(T+hl))) = bm
	if bm == 0 {
		goto ak
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	if me&64 != 0 {
		goto ak
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = mf + 1
ak:
	mg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hm = mg + (mh|hk)<<2
	mi = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(T+12))) = mi
	*(*int32)(unsafe.Add(a, uint32(hm))) = k
	hn = l + 1
	ho = k + 24
	if f*24 != ho {
		k = ho
		l = hn
		goto aP
	}
	c = b
	d = hn
	goto a
dZ:
	ma = *(*int32)(unsafe.Add(a, uint32(dH)))
	if ma == l0 {
		bl = ay
		goto p
	}
	goto d0
aT:
	if k == hr {
		c = b
		d = l
		goto a
	}
	hs = 24
	dI = k
	az = l
	D = T
	dJ = hp
d1:
	ce = dI + e
	ht = ce + 24
	hu = *(*int32)(unsafe.Add(a, uint32(ce+32)))
	if hu == 12 {
		goto d2
	}
	cf = hu
	aA = ht
d3:
	if cf != 0 {
		goto d4
	}
	dL = az
	hA = D
d5:
	hB = dI + 24
	if f*hs-hs != hB {
		dI = hB
		az = dL
		D = hA
		dJ = dJ + 1
		goto d1
	}
	c = b
	d = dL
	goto a
d2:
	hv = *(*int32)(unsafe.Add(a, uint32(ht)))
	mk = *(*int32)(unsafe.Add(a, uint32(hv)+8))
	cf = mk
	aA = hv
	goto d3
d4:
	if cf&65280 == 0 {
		ch = aA
		goto al
	}
	if cf&255 != 10 {
		bn = aA
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aA)))
	ml = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ml != 1 {
		bn = aA
		goto q
	}
	dK = cg + 8
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+16)))
	if mm == 7 {
		goto d6
	}
d7:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+17)))
	if mo == 0 {
		ch = dK
		goto al
	}
	bn = dK
q:
	hw = *(*int32)(unsafe.Add(a, uint32(bn)))
	mp = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = mp + 1
	ch = bn
al:
	oo = *(*int64)(unsafe.Add(a, uint32(ch)))
	mq = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = mq
	*(*int64)(unsafe.Add(a, uint32(D))) = oo
	hx = *(*int32)(unsafe.Add(a, uint32(ce+40)))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = hx
	bo = *(*int32)(unsafe.Add(a, uint32(ce+44)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bo
	if bo == 0 {
		goto am
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+4)))
	if mr&64 != 0 {
		goto am
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ms + 1
am:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hy = (mt | hx) << 2
	mu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mv = *(*int32)(unsafe.Add(a, uint32(hy+mu)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(mw+hy))) = az * 24
	hz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(hz) <= uint32(az) {
		goto an
	}
	if uint32(dJ) < uint32(hz) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
an:
	dL = az + 1
	hA = D + 24
	goto d5
d6:
	mn = *(*int32)(unsafe.Add(a, uint32(dK)))
	if mn == l0 {
		bn = aA
		goto q
	}
	goto d7
aU:
	my = *(*int32)(unsafe.Add(a, uint32(aB)))
	if b == my {
		goto d8
	}
	hG = E
d9:
	dP = hG
	hH = aB + 12
	goto aV
d8:
	dO = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if uint32(dO) < uint32(E) {
		goto ea
	}
	hE = E
eb:
	if uint32(l) < uint32(dO) {
		goto ec
	}
	hF = E
ed:
	hG = hF
	goto d9
ea:
	hE = dO
	goto eb
ec:
	hF = hE
	goto ed
aX:
	dQ = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	if uint32(dQ) < uint32(bp) {
		goto ee
	}
	hI = bp
ef:
	if uint32(l) < uint32(dQ) {
		goto eg
	}
	hJ = bp
eh:
	bq = hJ
	goto aY
ee:
	hI = dQ
	goto ef
eg:
	hJ = hI
	goto eh
aZ:
	dR = *(*int32)(unsafe.Add(a, uint32(aC+16)))
	if uint32(dR) < uint32(bq) {
		goto ei
	}
	hK = bq
ej:
	if uint32(l) < uint32(dR) {
		goto ek
	}
	hL = bq
el:
	dS = hL
	goto a0
ei:
	hK = dR
	goto ej
ek:
	hL = hK
	goto el
a1:
	br = dT
	t = l
	U = k + e + 24
	F = T
	bs = hp
em:
	hN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if hN == 12 {
		goto en
	}
	aD = U
	ci = hN
eo:
	if ci != 0 {
		goto ep
	}
	h9 = br
	d3 = t
	ia = F
eq:
	ib = U + 24
	if ib != bN {
		br = h9
		t = d3
		U = ib
		F = ia
		bs = bs + 1
		goto em
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[85]))
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ic = *(*int32)(unsafe.Add(a, _consts[84]))
	V = d3
	co = m1
	W = m0
	d4 = ic * 12
	id = ic
	goto a2
en:
	hO = *(*int32)(unsafe.Add(a, uint32(U)))
	mB = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	aD = hO
	ci = mB
	goto eo
ep:
	if ci&65280 == 0 {
		ck = aD
		goto ao
	}
	if ci&255 != 10 {
		bt = aD
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aD)))
	mC = *(*int32)(unsafe.Add(a, uint32(cj)))
	if mC != 1 {
		bt = aD
		goto r
	}
	dU = cj + 8
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+16)))
	if mD == 7 {
		goto er
	}
es:
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+17)))
	if mF == 0 {
		ck = dU
		goto ao
	}
	bt = dU
r:
	hP = *(*int32)(unsafe.Add(a, uint32(bt)))
	mG = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = mG + 1
	ck = bt
ao:
	op = *(*int64)(unsafe.Add(a, uint32(ck)))
	mH = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = mH
	*(*int64)(unsafe.Add(a, uint32(F))) = op
	hQ = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = hQ
	bu = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = bu
	if bu == 0 {
		goto ap
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if mI&64 != 0 {
		goto ap
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = mJ + 1
ap:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hR = (mK | hQ) << 2
	mL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(hR+mL)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(mN+hR))) = t * 24
	hS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(hS) <= uint32(t) {
		goto aq
	}
	if uint32(bs) < uint32(hS) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
aq:
	if uint32(br) <= uint32(bs) {
		goto et
	}
	h8 = br
eu:
	h9 = h8
	d3 = t + 1
	ia = F + 24
	goto eq
er:
	mE = *(*int32)(unsafe.Add(a, uint32(dU)))
	if mE == l0 {
		bt = aD
		goto r
	}
	goto es
et:
	u = *(*int32)(unsafe.Add(a, _consts[85]))
	cl = 12
	cm = u + cl
	dV = *(*int32)(unsafe.Add(a, _consts[84]))
	hT = dV * cl
	hU = u + hT
	dW = hT - cl
	mO = base.I32_div_u_s(dW, cl)
	hV = mO & 1
	bv = br
ev:
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if mP == 0 {
		goto ar
	}
	if dV == 0 {
		goto ew
	}
	if hV != 0 {
		cn = u
		goto s
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if mQ != b {
		cn = cm
		goto s
	}
	mR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if mR != bv {
		cn = cm
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	cn = cm
s:
	if uint32(dW) < 12 {
		goto ar
	}
	aE = cn
ex:
	mS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if mS != b {
		goto as
	}
	hW = aE + 4
	mT = *(*int32)(unsafe.Add(a, uint32(hW)))
	if mT != bv {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = t
as:
	mU = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if mU != b {
		goto at
	}
	hX = aE + 16
	mV = *(*int32)(unsafe.Add(a, uint32(hX)))
	if mV != bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = t
at:
	hY = aE + 24
	if hY != hU {
		aE = hY
		goto ex
	}
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dV == 0 {
		goto ey
	}
	dX = bv + 1
	if hV != 0 {
		goto ez
	}
	mW = *(*int32)(unsafe.Add(a, uint32(u)))
	if b != mW {
		goto eA
	}
	dY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dY) < uint32(aF) {
		goto eB
	}
	hZ = aF
eC:
	if uint32(dY) < uint32(dX) {
		goto eD
	}
	h0 = hZ
eE:
	h1 = h0
eF:
	dZ = h1
	h2 = cm
eG:
	if uint32(dW) < 12 {
		aH = dZ
		goto t
	}
	aG = h2
	bw = dZ
eH:
	mX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b == mX {
		goto eI
	}
	bx = bw
eJ:
	mY = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	if b == mY {
		goto eK
	}
	d2 = bx
eL:
	h7 = aG + 24
	if h7 != hU {
		aG = h7
		bw = d2
		goto eH
	}
	aH = d2
t:
	if uint32(aH) <= uint32(bs) {
		bv = aH
		goto ev
	}
	h8 = aH
	goto eu
ew:
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aH = mZ
	goto t
ey:
	aH = aF
	goto t
ez:
	dZ = aF
	h2 = u
	goto eG
eA:
	h1 = aF
	goto eF
eB:
	hZ = dY
	goto eC
eD:
	h0 = aF
	goto eE
eI:
	d0 = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if uint32(d0) < uint32(bw) {
		goto eM
	}
	h3 = bw
eN:
	if uint32(d0) < uint32(dX) {
		goto eO
	}
	h4 = h3
eP:
	bx = h4
	goto eJ
eM:
	h3 = d0
	goto eN
eO:
	h4 = bw
	goto eP
eK:
	d1 = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	if uint32(d1) < uint32(bx) {
		goto eQ
	}
	h5 = bx
eR:
	if uint32(d1) < uint32(dX) {
		goto eS
	}
	h6 = h5
eT:
	d2 = h6
	goto eL
eQ:
	h5 = d1
	goto eR
eS:
	h6 = bx
	goto eT
a3:
	m3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if m3 != b {
		goto au
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if m4 != co {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
au:
	ih = W + 12
	goto a4
bi:
	Fn11287(m, l0, b)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto b
	}
	goto bj
bl:
	in = *(*int32)(unsafe.Add(a, uint32(d5)))
	na = *(*int32)(unsafe.Add(a, uint32(in)+8))
	cp = na
	aJ = in
	goto bm
bn:
	if cp&65280 == 0 {
		cr = aJ
		goto av
	}
	if cp&255 != 10 {
		by = aJ
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	nb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if nb != 1 {
		by = aJ
		goto u
	}
	d6 = cq + 8
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	if nc == 7 {
		goto eU
	}
eV:
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+17)))
	if ne == 0 {
		cr = d6
		goto av
	}
	by = d6
u:
	io = *(*int32)(unsafe.Add(a, uint32(by)))
	nf = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = nf + 1
	cr = by
av:
	oq = *(*int64)(unsafe.Add(a, uint32(cr)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ng
	*(*int64)(unsafe.Add(a, uint32(X+4))) = oq
	ip = 16
	iq = n + e
	ir = *(*int32)(unsafe.Add(a, uint32(iq+ip)))
	*(*int32)(unsafe.Add(a, uint32(X+ip))) = ir
	is = 20
	nh = *(*int32)(unsafe.Add(a, uint32(iq+is)))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	it = ni + (ir|nj)<<2
	nk = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(X+12))) = nk
	*(*int32)(unsafe.Add(a, uint32(X+is))) = nh
	*(*int32)(unsafe.Add(a, uint32(it))) = n
	iu = o + 1
	iv = n + 24
	if f*24 != iv {
		n = iv
		o = iu
		goto bk
	}
	c = b
	d = iu
	goto a
eU:
	nd = *(*int32)(unsafe.Add(a, uint32(d6)))
	if nd == l0 {
		by = aJ
		goto u
	}
	goto eV
bo:
	if n == iy {
		c = b
		d = o
		goto a
	}
	iz = 24
	d7 = n
	aK = o
	G = X
	d8 = iw
eW:
	cs = d7 + e
	iA = cs + 24
	iB = *(*int32)(unsafe.Add(a, uint32(cs+32)))
	if iB == 12 {
		goto eX
	}
	ct = iB
	aL = iA
eY:
	if ct != 0 {
		goto eZ
	}
	ea = aK
	iH = G
e0:
	iI = d7 + 24
	if f*iz-iz != iI {
		d7 = iI
		aK = ea
		G = iH
		d8 = d8 + 1
		goto eW
	}
	c = b
	d = ea
	goto a
eX:
	iC = *(*int32)(unsafe.Add(a, uint32(iA)))
	nm = *(*int32)(unsafe.Add(a, uint32(iC)+8))
	ct = nm
	aL = iC
	goto eY
eZ:
	if ct&65280 == 0 {
		cv = aL
		goto aw
	}
	if ct&255 != 10 {
		bz = aL
		goto v
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aL)))
	nn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if nn != 1 {
		bz = aL
		goto v
	}
	d9 = cu + 8
	no = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if no == 7 {
		goto e1
	}
e2:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+17)))
	if nq == 0 {
		cv = d9
		goto aw
	}
	bz = d9
v:
	iD = *(*int32)(unsafe.Add(a, uint32(bz)))
	nr = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = nr + 1
	cv = bz
aw:
	or = *(*int64)(unsafe.Add(a, uint32(cv)))
	ns = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ns
	*(*int64)(unsafe.Add(a, uint32(G))) = or
	iE = *(*int32)(unsafe.Add(a, uint32(cs+40)))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = iE
	nt = *(*int32)(unsafe.Add(a, uint32(cs+44)))
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iF = (iE | nu) << 2
	nv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(iF+nv)))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(nx+iF))) = aK * 24
	iG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(iG) <= uint32(aK) {
		goto ax
	}
	if uint32(d8) < uint32(iG) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
ax:
	ea = aK + 1
	iH = G + 24
	goto e0
e1:
	np = *(*int32)(unsafe.Add(a, uint32(d9)))
	if np == l0 {
		bz = aL
		goto v
	}
	goto e2
bp:
	nz = *(*int32)(unsafe.Add(a, uint32(aM)))
	if b == nz {
		goto e3
	}
	iN = H
e4:
	ee = iN
	iO = aM + 12
	goto bq
e3:
	ed = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if uint32(ed) < uint32(H) {
		goto e5
	}
	iL = H
e6:
	if uint32(o) < uint32(ed) {
		goto e7
	}
	iM = H
e8:
	iN = iM
	goto e4
e5:
	iL = ed
	goto e6
e7:
	iM = iL
	goto e8
bs:
	ef = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if uint32(ef) < uint32(bA) {
		goto e9
	}
	iP = bA
fa:
	if uint32(o) < uint32(ef) {
		goto fb
	}
	iQ = bA
fc:
	bB = iQ
	goto bt
e9:
	iP = ef
	goto fa
fb:
	iQ = iP
	goto fc
bu:
	eg = *(*int32)(unsafe.Add(a, uint32(aN+16)))
	if uint32(eg) < uint32(bB) {
		goto fd
	}
	iR = bB
fe:
	if uint32(o) < uint32(eg) {
		goto ff
	}
	iS = bB
fg:
	eh = iS
	goto bv
fd:
	iR = eg
	goto fe
ff:
	iS = iR
	goto fg
bw:
	bC = ei
	v = o
	Y = n + e + 24
	I = X
	bD = iw
fh:
	iU = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if iU == 12 {
		goto fi
	}
	aO = Y
	cw = iU
fj:
	if cw != 0 {
		goto fk
	}
	jg = bC
	es = v
	jh = I
fl:
	ji = Y + 24
	if ji != bN {
		bC = jg
		v = es
		Y = ji
		I = jh
		bD = bD + 1
		goto fh
	}
	n0 = *(*int32)(unsafe.Add(a, _consts[85]))
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jj = *(*int32)(unsafe.Add(a, _consts[84]))
	Z = es
	cC = n1
	aa = n0
	et = jj * 12
	jk = jj
	goto bx
fi:
	iV = *(*int32)(unsafe.Add(a, uint32(Y)))
	nC = *(*int32)(unsafe.Add(a, uint32(iV)+8))
	aO = iV
	cw = nC
	goto fj
fk:
	if cw&65280 == 0 {
		cy = aO
		goto ay
	}
	if cw&255 != 10 {
		bE = aO
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aO)))
	nD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if nD != 1 {
		bE = aO
		goto w
	}
	ej = cx + 8
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+16)))
	if nE == 7 {
		goto fm
	}
fn:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+17)))
	if nG == 0 {
		cy = ej
		goto ay
	}
	bE = ej
w:
	iW = *(*int32)(unsafe.Add(a, uint32(bE)))
	nH = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = nH + 1
	cy = bE
ay:
	os = *(*int64)(unsafe.Add(a, uint32(cy)))
	nI = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = nI
	*(*int64)(unsafe.Add(a, uint32(I))) = os
	iX = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = iX
	nJ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iY = (iX | nK) << 2
	nL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nM = *(*int32)(unsafe.Add(a, uint32(iY+nL)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(nN+iY))) = v * 24
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(iZ) <= uint32(v) {
		goto az
	}
	if uint32(bD) < uint32(iZ) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
az:
	if uint32(bC) <= uint32(bD) {
		goto fo
	}
	jf = bC
fp:
	jg = jf
	es = v + 1
	jh = I + 24
	goto fl
fm:
	nF = *(*int32)(unsafe.Add(a, uint32(ej)))
	if nF == l0 {
		bE = aO
		goto w
	}
	goto fn
fo:
	w = *(*int32)(unsafe.Add(a, _consts[85]))
	cz = 12
	cA = w + cz
	ek = *(*int32)(unsafe.Add(a, _consts[84]))
	i0 = ek * cz
	i1 = w + i0
	el = i0 - cz
	nO = base.I32_div_u_s(el, cz)
	i2 = nO & 1
	bF = bC
fq:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if nP == 0 {
		goto aA
	}
	if ek == 0 {
		goto fr
	}
	if i2 != 0 {
		cB = w
		goto x
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if nQ != b {
		cB = cA
		goto x
	}
	nR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if nR != bF {
		cB = cA
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = v
	cB = cA
x:
	if uint32(el) < 12 {
		goto aA
	}
	aP = cB
fs:
	nS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if nS != b {
		goto aB
	}
	i3 = aP + 4
	nT = *(*int32)(unsafe.Add(a, uint32(i3)))
	if nT != bF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(i3))) = v
aB:
	nU = *(*int32)(unsafe.Add(a, uint32(aP+12)))
	if nU != b {
		goto aC
	}
	i4 = aP + 16
	nV = *(*int32)(unsafe.Add(a, uint32(i4)))
	if nV != bF {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = v
aC:
	i5 = aP + 24
	if i5 != i1 {
		aP = i5
		goto fs
	}
aA:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ek == 0 {
		goto ft
	}
	em = bF + 1
	if i2 != 0 {
		goto fu
	}
	nW = *(*int32)(unsafe.Add(a, uint32(w)))
	if b != nW {
		goto fv
	}
	en = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(en) < uint32(aQ) {
		goto fw
	}
	i6 = aQ
fx:
	if uint32(en) < uint32(em) {
		goto fy
	}
	i7 = i6
fz:
	i8 = i7
fA:
	eo = i8
	i9 = cA
fB:
	if uint32(el) < 12 {
		aS = eo
		goto y
	}
	aR = i9
	bG = eo
fC:
	nX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == nX {
		goto fD
	}
	bH = bG
fE:
	nY = *(*int32)(unsafe.Add(a, uint32(aR+12)))
	if b == nY {
		goto fF
	}
	er = bH
fG:
	je = aR + 24
	if je != i1 {
		aR = je
		bG = er
		goto fC
	}
	aS = er
y:
	if uint32(aS) <= uint32(bD) {
		bF = aS
		goto fq
	}
	jf = aS
	goto fp
fr:
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aS = nZ
	goto y
ft:
	aS = aQ
	goto y
fu:
	eo = aQ
	i9 = w
	goto fB
fv:
	i8 = aQ
	goto fA
fw:
	i6 = en
	goto fx
fy:
	i7 = aQ
	goto fz
fD:
	ep = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if uint32(ep) < uint32(bG) {
		goto fH
	}
	ja = bG
fI:
	if uint32(ep) < uint32(em) {
		goto fJ
	}
	jb = ja
fK:
	bH = jb
	goto fE
fH:
	ja = ep
	goto fI
fJ:
	jb = bG
	goto fK
fF:
	eq = *(*int32)(unsafe.Add(a, uint32(aR+16)))
	if uint32(eq) < uint32(bH) {
		goto fL
	}
	jc = bH
fM:
	if uint32(eq) < uint32(em) {
		goto fN
	}
	jd = jc
fO:
	er = jd
	goto fG
fL:
	jc = eq
	goto fM
fN:
	jd = bH
	goto fO
by:
	n3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if n3 != b {
		goto aD
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if n4 != cC {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Z
aD:
	jn = aa + 12
	goto bz
a9:
	ob = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ob == l0 {
		bI = J
		goto d
	}
	goto D
	goto D
}
func Fn12923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, aG, s, i, t, u, v, j, w, h, f, g, b, e, x, aH int32
	var y, aI, aJ, z, aK, A, aL, B, C, aM, k, aN, aO, aP, D, aQ int32
	var aR, aS, aT, E, aU, aV, F, aW, aX, G, aY, aZ, H, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, I, bg, bh int32
	var J, bi, bj, K, bk, bl, L, bm, bn, N, bo, bp, O, bq, br, bs int32
	var P, bt, Q, bu, R, bv, bw, bx, by, bz, bA, S, bB, bC, T, bD int32
	var bE, bF, U, bG, V, W, bH, X, bI, bJ, Y, bK, bL, Z, bM, bN int32
	var bO, bP, bQ, bR, aa, bS, bT, ab, bU, bV, bW, bX, bY, bZ, b0, ac int32
	var b1, b2, ad, b3, b4, ae, b5, b6, b7, b8, b9, ca, af, cb, ag, ah int32
	var cc, cd, ce, ai, cf, cg, aj, ch, ci, cj, ck, ak, cl, cm, al, cn int32
	var co, cp, cq, am, cr, cs, an, ct, ao, cu, ap, cv, cw, aq, cx, l int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, c, ar, n, as, at, au int32
	var av, o, p, q, aw, ax, ay, az, r, aA, aB, aC, aD, d, aE, cI int32
	_, _, _ = by, ci, co
	aF = m.G0
	m.G0 = aF - 32
	aG = m.G0
	if aG < 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	s = 1
	i = 2
	t = 64
	u = 32
	v = l2 & s
	j = 4
	w = 8
	h = l2 & j
	f = l2 & 16
	g = l2 & w
	b = l1
	e = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	switch x {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 7:
		goto n
	case 8:
		goto o
	case 9:
		goto p
	case 11, 13:
		goto q
	case 15, 16:
		goto r
	case 17:
		goto s
	case 18:
		goto t
	case 19:
		goto u
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cG = Fn12923(m, l0, cF, l2, x)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	c = cG
b:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l3 - i {
	case 0:
		goto v
	default:
	case 6:
		d = 1
		goto c
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	}
	r = -1
	if e == r {
		d = r
		goto c
	}
	if c == -1 {
		d = r
		goto c
	}
	if e == 0 {
		goto z
	}
	if c == 0 {
		goto A
	}
	aA = -1
	aB = 2
	if c == aB {
		goto B
	}
	aC = aA
C:
	if e != 2 {
		goto D
	}
	aD = aC
E:
	d = aD
c:
	if ar != 0 {
		b = ar
		e = d
		goto h
	}
	aE = d
F:
	cI = m.G0
	m.G0 = cI + 32
	return aE
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 0
	goto F
s:
	Fn12926(m, l0, b)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(b)))
	cD = Fn12923(m, l0, cB, l2, cC)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	c = cD
	goto b
i:
	if g != 0 {
		goto G
	}
H:
	if f == 0 {
		goto I
	}
	l = 0
	cy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12912(m, l0, cy, 1090, 9302138, l, l)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	c = l
	goto b
k:
	if h != 0 {
		goto J
	}
K:
	if g != 0 {
		goto L
	}
M:
	ao = 2
	if f == 0 {
		c = ao
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = 0
	Fn12912(m, l0, cu, 1095, 9304710, ap, ap)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = ao
	goto b
n:
	if f != 0 {
		goto N
	}
	al = 7
O:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	co = Fn12923(m, l0, cn, l2, al)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	c = 1
	goto b
m:
	if f != 0 {
		goto P
	}
	aj = 5
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ci = Fn12923(m, l0, ch, l2, aj)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	c = 1
	goto b
j:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if af != 0 {
		goto R
	}
	ah = l2
S:
	cc = Fn12923(m, l0, ca, ah, 2)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	c = cc
	goto b
u:
	if h != 0 {
		goto T
	}
U:
	if g != 0 {
		goto V
	}
W:
	if f != 0 {
		goto X
	}
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	b8 = Fn12923(m, l0, b6, l2<<5&t|l2, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	c = b8
	goto b
t:
	if g != 0 {
		goto Z
	}
aa:
	if f != 0 {
		goto ab
	}
ac:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	bX = Fn12923(m, l0, bV, l2<<(uint(j)%32)&u|l2, bW)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	c = bX
	goto b
o:
	if h != 0 {
		goto ad
	}
ae:
	if g != 0 {
		goto af
	}
ag:
	if f != 0 {
		goto ah
	}
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(b)))
	bP = Fn12923(m, l0, bN, l2|j, bO)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	c = bP
	goto b
r:
	if g != 0 {
		goto aj
	}
ak:
	if f != 0 {
		goto al
	}
am:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(b)))
	U = Fn12923(m, l0, bE, l2|i, bF)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if U != 0 {
		goto an
	}
	V = 0
ao:
	if U == 2 {
		goto ap
	}
	W = V
aq:
	c = W
	goto b
p:
	if v != 0 {
		goto ar
	}
as:
	if h != 0 {
		goto at
	}
au:
	if l2&u != 0 {
		goto av
	}
aw:
	if l2&t != 0 {
		goto ax
	}
ay:
	if g != 0 {
		goto az
	}
aA:
	if f != 0 {
		goto aB
	}
aC:
	if l2&i != 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if br != 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bs != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bt == 0 {
		goto aD
	}
	R = 0
	Fn12912(m, l0, P, 1056, 9315488, R, R)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	by = Fn12923(m, l0, bw, l2|s, bx)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	c = 0
	goto b
l:
	Fn12924(m, l0, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if g != 0 {
		goto aE
	}
aF:
	if h != 0 {
		goto aG
	}
aH:
	if v != 0 {
		goto aI
	}
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = Fn12925(m, l0, a1, a2)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	if a3 != 0 {
		goto aK
	}
aL:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = Fn12925(m, l0, a8, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != -1 {
		goto aM
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, bc, 1016, 9315700, bd, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = -1
	goto b
q:
	if g != 0 {
		goto aN
	}
aO:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aJ != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK == 13 {
		goto aP
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto aQ
	}
	C = 8710982
aR:
	Fn12912(m, l0, z, 1101, 9312484, C, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
e:
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= k {
		goto aS
	}
	if k == -4 {
		goto aT
	}
	c = base.I32_extend16_s(k + 15)
	goto b
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 0
	Fn12912(m, l0, aH, 1076, 9319619, y, y)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		goto aO
	}
a:
	return 0
aP:
	A = 0
	Fn12912(m, l0, z, 1101, 9308730, A, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
aQ:
	C = B
	goto aR
aS:
	aN = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aN)
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	D = Fn12923(m, l0, aO, l2, aP)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = D - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(aR)
	c = D
	goto b
aT:
	c = 2
	goto b
aE:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = 0
	Fn12912(m, l0, aT, 1070, 9345609, E, E)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto aF
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = 0
	Fn12912(m, l0, aV, 1079, 9345565, F, F)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto aH
aI:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = 0
	Fn12912(m, l0, aX, 1068, 9345660, G, G)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = 0
	Fn12912(m, l0, aZ, 1068, 9345660, H, H)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto aJ
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, a5, 1015, 9315737, a6, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto aL
aM:
	c = 2
	goto b
ar:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = 0
	Fn12912(m, l0, bf, 1067, 9320714, I, I)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto as
at:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = 0
	Fn12912(m, l0, bh, 1078, 9320472, J, J)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto au
av:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 0
	Fn12912(m, l0, bj, 1086, 9320603, K, K)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto aw
ax:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 0
	Fn12912(m, l0, bl, 1087, 9320656, L, L)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto ay
az:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = 0
	Fn12912(m, l0, bn, 1069, 9320555, N, N)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto aA
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = 0
	Fn12912(m, l0, bp, 1088, 9320513, O, O)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto aC
aD:
	Q = 0
	Fn12912(m, l0, P, 1000, 9315436, Q, Q)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto d
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = 0
	Fn12912(m, l0, bA, 1075, 9321504, S, S)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto ak
al:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = 0
	Fn12912(m, l0, bC, 1094, 9321462, T, T)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto am
an:
	V = -1
	goto ao
ap:
	W = 2
	goto aq
ad:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 0
	Fn12912(m, l0, bH, 1081, 9304966, X, X)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto ae
af:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Y = 0
	Fn12912(m, l0, bJ, 1074, 9305039, Y, Y)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto ag
ah:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Z = 0
	Fn12912(m, l0, bL, 1093, 9305002, Z, Z)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	goto ai
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = 0
	Fn12912(m, l0, bR, 1072, 9316273, aa, aa)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto aa
ab:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 0
	Fn12912(m, l0, bT, 1091, 9316235, ab, ab)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	goto ac
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = 0
	Fn12912(m, l0, b0, 1080, 9319778, ac, ac)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = 0
	Fn12912(m, l0, b2, 1073, 9319863, ad, ad)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	goto W
X:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = 0
	Fn12912(m, l0, b4, 1073, 9319820, ae, ae)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	goto Y
R:
	cb = *(*int32)(unsafe.Add(a, uint32(af)))
	if cb == 5 {
		goto aU
	}
	ag = l2
aV:
	ah = ag
	goto S
aU:
	ag = l2 | w
	goto aV
P:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = 0
	Fn12912(m, l0, ce, 1089, 9327608, ai, ai)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = cg
	goto Q
N:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = 0
	Fn12912(m, l0, ck, 1096, 9320053, ak, ak)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	al = cm
	goto O
J:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = 0
	Fn12912(m, l0, cq, 1083, 9304674, am, am)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	goto K
L:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = 0
	Fn12912(m, l0, cs, 1077, 9304747, an, an)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto M
G:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = 0
	Fn12912(m, l0, cw, 1071, 9302176, aq, aq)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto H
I:
	c = 0
	goto b
v:
	ay = -1
	if c == ay {
		goto aW
	}
	az = 1
aX:
	d = az
	goto c
w:
	o = -1
	if e == o {
		d = o
		goto c
	}
	if c == -1 {
		d = o
		goto c
	}
	p = 1
	if e == p {
		d = p
		goto c
	}
	if c == 1 {
		d = p
		goto c
	}
	q = 2
	if c == q {
		goto aY
	}
	aw = 0
aZ:
	if e == 2 {
		goto a0
	}
	ax = aw
a1:
	d = ax
	goto c
y:
	d = e
	goto c
x:
	n = -1
	if e == n {
		d = n
		goto c
	}
	if c == -1 {
		d = n
		goto c
	}
	if e == 0 {
		goto a2
	}
	if c == 0 {
		goto a3
	}
	as = -1
	at = 2
	if c == at {
		goto a4
	}
	au = as
a5:
	if e != 2 {
		goto a6
	}
	av = au
a7:
	d = av
	goto c
a2:
	d = c
	goto c
a3:
	d = e
	goto c
a4:
	au = at
	goto a5
a6:
	av = as
	goto a7
aY:
	aw = q
	goto aZ
a0:
	ax = q
	goto a1
aW:
	az = ay
	goto aX
z:
	d = c
	goto c
A:
	d = e
	goto c
B:
	aC = aB
	goto C
D:
	aD = aA
	goto E
}
func Fn12925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, b, e, n, f, S, o, p, T, q, r, U, g, V, W int32
	var X, s, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, t, ar, u, as, v, at, au, av, aw, ax, ay int32
	var w, az, x, y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, z int32
	var aL, A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, c, B, h, C, D, E, F, i, j, k, G, H, I, J int32
	var l, K, L, N, O, d, P, a2 int32
	_, _, _ = aw, aP, aS
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	b = l1
	e = 0
h:
	n = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		c = n
		goto c
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a0 = Fn12925(m, l0, aZ, f)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto u
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	l = -1
	if e == l {
		d = l
		goto b
	}
	if c == -1 {
		d = l
		goto b
	}
	if e == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	K = -1
	L = 2
	if c == L {
		goto A
	}
	N = K
B:
	if e != 2 {
		goto C
	}
	O = N
D:
	d = O
b:
	if B != 0 {
		b = B
		e = d
		goto h
	}
	P = d
E:
	a2 = m.G0
	m.G0 = a2 + 32
	return P
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	P = 0
	goto E
r:
	Fn12926(m, l0, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = Fn12925(m, l0, aV, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	c = aX
	goto c
i:
	c = 0
	goto c
m:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aS = Fn12925(m, l0, aR, 7)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = 1
	goto c
l:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = Fn12925(m, l0, aO, 5)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = 1
	goto c
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z != 0 {
		goto F
	}
G:
	A = 0
H:
	aM = Fn12923(m, l0, aK, A, 2)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	goto c
t:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aI = Fn12925(m, l0, aH, 19)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = aI
	goto c
s:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = Fn12925(m, l0, aD, 18)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aE
	goto c
n:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aB = Fn12975(m, l0, aA, 8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto c
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = Fn12974(m, l0, ay, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if w != 0 {
		goto I
	}
	x = 0
J:
	if w == 2 {
		goto K
	}
	y = x
L:
	c = y
	goto c
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ap != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aq != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar == 0 {
		goto M
	}
	v = 0
	Fn12912(m, l0, t, 1056, 9315488, v, v)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	aw = Fn12973(m, l0, au, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = 0
	goto c
k:
	Fn12924(m, l0, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = Fn12925(m, l0, ab, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto N
	}
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn12925(m, l0, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != -1 {
		c = n
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, am, 1016, 9315700, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = -1
	goto c
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto Q
	}
	r = 8710982
R:
	Fn12912(m, l0, o, 1101, 9312484, r, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto S
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
P:
	p = 0
	Fn12912(m, l0, o, 1101, 9308730, p, p)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto e
	}
a:
	return 0
Q:
	r = q
	goto R
S:
	V = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn12925(m, l0, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = s - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(Z)
	c = s
	goto c
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, af, 1015, 9315737, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto O
M:
	u = 0
	Fn12912(m, l0, t, 1000, 9315436, u, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto d
I:
	x = -1
	goto J
K:
	y = 2
	goto L
F:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if aL == 5 {
		A = 8
		goto H
	}
	goto G
u:
	I = -1
	if c == I {
		goto T
	}
	J = 1
U:
	d = J
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	j = 1
	if e == j {
		d = j
		goto b
	}
	if c == 1 {
		d = j
		goto b
	}
	k = 2
	if c == k {
		goto V
	}
	G = 0
W:
	if e == 2 {
		goto X
	}
	H = G
Y:
	d = H
	goto b
x:
	d = e
	goto b
w:
	h = -1
	if e == h {
		d = h
		goto b
	}
	if c == -1 {
		d = h
		goto b
	}
	if e == 0 {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	C = -1
	D = 2
	if c == D {
		goto ab
	}
	E = C
ac:
	if e != 2 {
		goto ad
	}
	F = E
ae:
	d = F
	goto b
Z:
	d = c
	goto b
aa:
	d = e
	goto b
ab:
	E = D
	goto ac
ad:
	F = C
	goto ae
V:
	G = k
	goto W
X:
	H = k
	goto Y
T:
	J = I
	goto U
y:
	d = c
	goto b
z:
	d = e
	goto b
A:
	N = L
	goto B
C:
	O = K
	goto D
}
func Fn12973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, U, b, e, n, f, V, o, p, W, q, r, X, g, Y, Z int32
	var aa, s, ab, ac, ad, ae, t, af, ag, u, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, v, ax, ay, az, w, aA int32
	var x, aB, y, aC, aD, aE, aF, aG, aH, z, aI, A, B, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, C, aU, D, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, c, E, h, F, G int32
	var H, I, i, j, k, J, K, L, N, l, O, P, Q, R, d, S int32
	var bb int32
	_, _, _ = aF, aY, a1
	T = m.G0
	m.G0 = T - 32
	U = m.G0
	if U < 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	b = l1
	e = 0
h:
	n = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		c = n
		goto c
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a9 = Fn12973(m, l0, a8, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	c = a9
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto u
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	l = -1
	if e == l {
		d = l
		goto b
	}
	if c == -1 {
		d = l
		goto b
	}
	if e == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	O = -1
	P = 2
	if c == P {
		goto A
	}
	Q = O
B:
	if e != 2 {
		goto C
	}
	R = Q
D:
	d = R
b:
	if E != 0 {
		b = E
		e = d
		goto h
	}
	S = d
E:
	bb = m.G0
	m.G0 = bb + 32
	return S
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	S = 0
	goto E
r:
	Fn12926(m, l0, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = Fn12973(m, l0, a4, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = a6
	goto c
i:
	c = 0
	goto c
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = Fn12973(m, l0, a0, 7)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = 1
	goto c
l:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aY = Fn12973(m, l0, aX, 5)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = 1
	goto c
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		goto F
	}
G:
	D = 1
H:
	aV = Fn12923(m, l0, aT, D, 2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = aV
	goto c
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn12973(m, l0, aQ, 19)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = aR
	goto c
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = Fn12973(m, l0, aM, 18)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aN
	goto c
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = Fn12923(m, l0, aJ, 5, 8)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto c
q:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = Fn12976(m, l0, aH, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if z != 0 {
		goto I
	}
	A = 0
J:
	if z == 2 {
		goto K
	}
	B = A
L:
	c = B
	goto c
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	Fn12912(m, l0, aw, 1067, 9320714, v, v)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if az != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA == 0 {
		goto M
	}
	y = 0
	Fn12912(m, l0, w, 1056, 9315488, y, y)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = Fn12973(m, l0, aD, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = 0
	goto c
k:
	Fn12924(m, l0, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = 0
	Fn12912(m, l0, ae, 1068, 9345660, t, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	Fn12912(m, l0, ag, 1068, 9345660, u, u)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = Fn12925(m, l0, ai, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto N
	}
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = Fn12925(m, l0, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != -1 {
		c = n
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, at, 1016, 9315700, au, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = -1
	goto c
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if V != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto P
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto Q
	}
	r = 8710982
R:
	Fn12912(m, l0, o, 1101, 9312484, r, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto S
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
P:
	p = 0
	Fn12912(m, l0, o, 1101, 9308730, p, p)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto e
	}
a:
	return 0
Q:
	r = q
	goto R
S:
	Y = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn12973(m, l0, Z, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = s - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ac)
	c = s
	goto c
N:
	am = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, am, 1015, 9315737, an, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto O
M:
	x = 0
	Fn12912(m, l0, w, 1000, 9315436, x, x)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
I:
	A = -1
	goto J
K:
	B = 2
	goto L
F:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if aU == 5 {
		D = 9
		goto H
	}
	goto G
u:
	L = -1
	if c == L {
		goto T
	}
	N = 1
U:
	d = N
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	j = 1
	if e == j {
		d = j
		goto b
	}
	if c == 1 {
		d = j
		goto b
	}
	k = 2
	if c == k {
		goto V
	}
	J = 0
W:
	if e == 2 {
		goto X
	}
	K = J
Y:
	d = K
	goto b
x:
	d = e
	goto b
w:
	h = -1
	if e == h {
		d = h
		goto b
	}
	if c == -1 {
		d = h
		goto b
	}
	if e == 0 {
		goto Z
	}
	if c == 0 {
		goto aa
	}
	F = -1
	G = 2
	if c == G {
		goto ab
	}
	H = F
ac:
	if e != 2 {
		goto ad
	}
	I = H
ae:
	d = I
	goto b
Z:
	d = c
	goto b
aa:
	d = e
	goto b
ab:
	H = G
	goto ac
ad:
	I = F
	goto ae
V:
	J = k
	goto W
X:
	K = k
	goto Y
T:
	N = L
	goto U
y:
	d = c
	goto b
z:
	d = e
	goto b
A:
	Q = P
	goto B
C:
	R = O
	goto D
}
func Fn12974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, O, b, e, n, f, P, o, p, Q, q, r, R, g, S, T int32
	var U, s, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, t, aq, u, v, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, w, aC, x, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, c, y, h, z, A, B, C int32
	var i, j, k, D, E, F, G, l, H, I, J, K, d, L, aT int32
	_, _, _ = an, aG, aJ
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
	e = 0
g:
	n = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		c = n
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = Fn12974(m, l0, aQ, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	c = aR
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	l = -1
	if e == l {
		d = l
		goto b
	}
	if c == -1 {
		d = l
		goto b
	}
	if e == 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	H = -1
	I = 2
	if c == I {
		goto z
	}
	J = H
A:
	if e != 2 {
		goto B
	}
	K = J
C:
	d = K
b:
	if y != 0 {
		b = y
		e = d
		goto g
	}
	L = d
D:
	aT = m.G0
	m.G0 = aT + 32
	return L
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = 0
	goto D
q:
	Fn12926(m, l0, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = Fn12974(m, l0, aM, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	c = aO
	goto c
h:
	c = 0
	goto c
l:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = Fn12974(m, l0, aI, 7)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = 1
	goto c
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = Fn12974(m, l0, aF, 5)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = 1
	goto c
i:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if w != 0 {
		goto E
	}
F:
	x = 2
G:
	aD = Fn12923(m, l0, aB, x, 2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto c
s:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = Fn12978(m, l0, ay, 19)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = az
	goto c
r:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	av = Fn12977(m, l0, au, 18)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = av
	goto c
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	as = Fn12923(m, l0, ar, 6, 8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
	goto c
p:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = Fn12974(m, l0, ap, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if t != 0 {
		goto H
	}
	u = 0
I:
	if t == 2 {
		goto J
	}
	v = u
K:
	c = v
	goto c
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = Fn12976(m, l0, am, 9)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = 0
	goto c
j:
	Fn12924(m, l0, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	aa = Fn12925(m, l0, Y, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto L
	}
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = Fn12925(m, l0, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		c = n
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, aj, 1016, 9315700, ak, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = -1
	goto c
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto O
	}
	r = 8710982
P:
	Fn12912(m, l0, o, 1101, 9312484, r, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto Q
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
N:
	p = 0
	Fn12912(m, l0, o, 1101, 9308730, p, p)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto d
	}
a:
	return 0
O:
	r = q
	goto P
Q:
	S = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	s = Fn12974(m, l0, T, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = s - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(W)
	c = s
	goto c
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, ac, 1015, 9315737, ad, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto M
H:
	u = -1
	goto I
J:
	v = 2
	goto K
E:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if aC == 5 {
		x = 10
		goto G
	}
	goto F
t:
	F = -1
	if c == F {
		goto R
	}
	G = 1
S:
	d = G
	goto b
u:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	j = 1
	if e == j {
		d = j
		goto b
	}
	if c == 1 {
		d = j
		goto b
	}
	k = 2
	if c == k {
		goto T
	}
	D = 0
U:
	if e == 2 {
		goto V
	}
	E = D
W:
	d = E
	goto b
w:
	d = e
	goto b
v:
	h = -1
	if e == h {
		d = h
		goto b
	}
	if c == -1 {
		d = h
		goto b
	}
	if e == 0 {
		goto X
	}
	if c == 0 {
		goto Y
	}
	z = -1
	A = 2
	if c == A {
		goto Z
	}
	B = z
aa:
	if e != 2 {
		goto ab
	}
	C = B
ac:
	d = C
	goto b
X:
	d = c
	goto b
Y:
	d = e
	goto b
Z:
	B = A
	goto aa
ab:
	C = z
	goto ac
T:
	D = k
	goto U
V:
	E = k
	goto W
R:
	G = F
	goto S
x:
	d = c
	goto b
y:
	d = e
	goto b
z:
	J = I
	goto A
B:
	K = H
	goto C
}
func Fn12975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, V, b, e, f, W, n, o, X, p, q, Y, g, Z, aa, ab int32
	var r, ac, ad, ae, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, t, aw, ax, ay, u, az, v, aA, w, aB int32
	var aC, aD, aE, aF, aG, x, aH, y, z, aI, A, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, B, aT, aU, aV, aW, aX, aY, C, aZ, D, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, a8, E, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, c, F, h, G, H, I, J, i, j, k, K, L, N, O int32
	var l, P, Q, R, S, d, T, bi int32
	_, _, _ = aE, a3, a6
	U = m.G0
	m.G0 = U - 32
	V = m.G0
	if V < 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	b = l1
	e = 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		c = f
		goto c
	default:
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 11, 13:
		goto p
	case 15, 16:
		goto q
	case 17:
		goto r
	case 18:
		goto s
	case 19:
		goto t
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bg = Fn12975(m, l0, bf, f)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	c = bg
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto u
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	}
	l = -1
	if e == l {
		d = l
		goto b
	}
	if c == -1 {
		d = l
		goto b
	}
	if e == 0 {
		goto y
	}
	if c == 0 {
		goto z
	}
	P = -1
	Q = 2
	if c == Q {
		goto A
	}
	R = P
B:
	if e != 2 {
		goto C
	}
	S = R
D:
	d = S
b:
	if F != 0 {
		b = F
		e = d
		goto h
	}
	T = d
E:
	bi = m.G0
	m.G0 = bi + 32
	return T
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	T = 0
	goto E
r:
	Fn12926(m, l0, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = Fn12975(m, l0, bb, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	c = bd
	goto c
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = 0
	Fn12912(m, l0, a8, 1083, 9304674, E, E)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	c = 2
	goto c
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a6 = Fn12975(m, l0, a5, 7)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	c = 1
	goto c
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = Fn12975(m, l0, a2, 5)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	c = 1
	goto c
i:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		goto F
	}
G:
	D = 4
H:
	a0 = Fn12923(m, l0, aY, D, 2)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	c = a0
	goto c
t:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 0
	Fn12912(m, l0, aS, 1080, 9319778, B, B)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = Fn12975(m, l0, aU, aV)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	c = aW
	goto c
s:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aP = Fn12975(m, l0, aO, 18)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = aP
	goto c
n:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 0
	Fn12912(m, l0, aI, 1081, 9304966, A, A)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = Fn12975(m, l0, aK, aL)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = aM
	goto c
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = Fn12923(m, l0, aG, 6, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if x != 0 {
		goto I
	}
	y = 0
J:
	if x == 2 {
		goto K
	}
	z = y
L:
	c = z
	goto c
o:
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = 0
	Fn12912(m, l0, av, 1078, 9320472, t, t)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax != 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if az == 0 {
		goto M
	}
	w = 0
	Fn12912(m, l0, u, 1056, 9315488, w, w)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
d:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = Fn12923(m, l0, aC, 5, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 0
	goto c
k:
	Fn12924(m, l0, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = 0
	Fn12912(m, l0, af, 1079, 9345565, s, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = Fn12925(m, l0, ah, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto N
	}
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = Fn12925(m, l0, ao, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != -1 {
		goto P
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, as, 1016, 9315700, at, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = -1
	goto c
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if W != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto Q
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto R
	}
	q = 8710982
S:
	Fn12912(m, l0, n, 1101, 9312484, q, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
e:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto T
	}
	if g == -4 {
		goto U
	}
	c = base.I32_extend16_s(g + 15)
	goto c
Q:
	o = 0
	Fn12912(m, l0, n, 1101, 9308730, o, o)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto e
	}
a:
	return 0
R:
	q = p
	goto S
T:
	Z = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	r = Fn12975(m, l0, aa, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = r - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(ad)
	c = r
	goto c
U:
	c = 2
	goto c
N:
	al = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, al, 1015, 9315737, am, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto O
P:
	c = 2
	goto c
M:
	v = 0
	Fn12912(m, l0, u, 1000, 9315436, v, v)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto d
I:
	y = -1
	goto J
K:
	z = 2
	goto L
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aZ == 5 {
		D = 12
		goto H
	}
	goto G
u:
	N = -1
	if c == N {
		goto V
	}
	O = 1
W:
	d = O
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	j = 1
	if e == j {
		d = j
		goto b
	}
	if c == 1 {
		d = j
		goto b
	}
	k = 2
	if c == k {
		goto X
	}
	K = 0
Y:
	if e == 2 {
		goto Z
	}
	L = K
aa:
	d = L
	goto b
x:
	d = e
	goto b
w:
	h = -1
	if e == h {
		d = h
		goto b
	}
	if c == -1 {
		d = h
		goto b
	}
	if e == 0 {
		goto ab
	}
	if c == 0 {
		goto ac
	}
	G = -1
	H = 2
	if c == H {
		goto ad
	}
	I = G
ae:
	if e != 2 {
		goto af
	}
	J = I
ag:
	d = J
	goto b
ab:
	d = c
	goto b
ac:
	d = e
	goto b
ad:
	I = H
	goto ae
af:
	J = G
	goto ag
X:
	K = k
	goto Y
Z:
	L = k
	goto aa
V:
	O = N
	goto W
y:
	d = c
	goto b
z:
	d = e
	goto b
A:
	R = Q
	goto B
C:
	S = P
	goto D
}
func Fn12976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, R, b, e, o, f, S, p, q, T, r, s, U, g, V, W int32
	var X, t, Y, Z, aa, ab, u, ac, ad, v, ae, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay int32
	var az, w, aA, x, y, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var z, aM, A, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, c, B, i, C, D, E, F, j, k, l, G, H, I int32
	var J, n, K, L, N, O, d, P, a3 int32
	_, _, _ = ax, aQ, aT
	Q = m.G0
	m.G0 = Q - 32
	R = m.G0
	if R < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
	e = 0
g:
	o = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		c = o
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a1 = Fn12976(m, l0, a0, f)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	c = a1
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if e == n {
		d = n
		goto b
	}
	if c == -1 {
		d = n
		goto b
	}
	if e == 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	K = -1
	L = 2
	if c == L {
		goto z
	}
	N = K
A:
	if e != 2 {
		goto B
	}
	O = N
C:
	d = O
b:
	if B != 0 {
		b = B
		e = d
		goto g
	}
	P = d
D:
	a3 = m.G0
	m.G0 = a3 + 32
	return P
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	P = 0
	goto D
q:
	Fn12926(m, l0, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = Fn12976(m, l0, aW, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	c = aY
	goto c
h:
	c = 0
	goto c
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aT = Fn12976(m, l0, aS, 7)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	c = 1
	goto c
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aQ = Fn12976(m, l0, aP, 5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	c = 1
	goto c
i:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z != 0 {
		goto E
	}
F:
	A = 3
G:
	aN = Fn12923(m, l0, aL, A, 2)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = aN
	goto c
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = Fn12923(m, l0, aI, 67, 19)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	c = aJ
	goto c
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aF = Fn12923(m, l0, aE, 35, 18)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	c = aF
	goto c
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aC = Fn12923(m, l0, aB, 7, 8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	c = aC
	goto c
p:
	az = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = Fn12976(m, l0, az, f)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if w != 0 {
		goto H
	}
	x = 0
I:
	if w == 2 {
		goto J
	}
	y = x
K:
	c = y
	goto c
n:
	h = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12912(m, l0, at, 1067, 9320714, h, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = Fn12976(m, l0, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = h
	goto c
j:
	Fn12924(m, l0, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 0
	Fn12912(m, l0, ab, 1068, 9345660, u, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = 0
	Fn12912(m, l0, ad, 1068, 9345660, v, v)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = Fn12925(m, l0, af, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto L
	}
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = Fn12925(m, l0, am, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != -1 {
		c = o
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, aq, 1016, 9315700, ar, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = -1
	goto c
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto O
	}
	s = 8710982
P:
	Fn12912(m, l0, p, 1101, 9312484, s, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
d:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto Q
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
N:
	q = 0
	Fn12912(m, l0, p, 1101, 9308730, q, q)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto d
	}
a:
	return 0
O:
	s = r
	goto P
Q:
	V = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(V)
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn12976(m, l0, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = t - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(Z)
	c = t
	goto c
L:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, aj, 1015, 9315737, ak, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto M
H:
	x = -1
	goto I
J:
	y = 2
	goto K
E:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if aM == 5 {
		A = 11
		goto G
	}
	goto F
t:
	I = -1
	if c == I {
		goto R
	}
	J = 1
S:
	d = J
	goto b
u:
	j = -1
	if e == j {
		d = j
		goto b
	}
	if c == -1 {
		d = j
		goto b
	}
	k = 1
	if e == k {
		d = k
		goto b
	}
	if c == 1 {
		d = k
		goto b
	}
	l = 2
	if c == l {
		goto T
	}
	G = 0
U:
	if e == 2 {
		goto V
	}
	H = G
W:
	d = H
	goto b
w:
	d = e
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	if e == 0 {
		goto X
	}
	if c == 0 {
		goto Y
	}
	C = -1
	D = 2
	if c == D {
		goto Z
	}
	E = C
aa:
	if e != 2 {
		goto ab
	}
	F = E
ac:
	d = F
	goto b
X:
	d = c
	goto b
Y:
	d = e
	goto b
Z:
	E = D
	goto aa
ab:
	F = C
	goto ac
T:
	G = l
	goto U
V:
	H = l
	goto W
R:
	J = I
	goto S
x:
	d = c
	goto b
y:
	d = e
	goto b
z:
	N = L
	goto A
B:
	O = K
	goto C
}
func Fn12977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, e, o, f, Q, p, q, R, r, s, S, g, T, U int32
	var V, t, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, h, an, ao, ap, aq, ar, as, at, u, au, v, w, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, x, aG, y, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, c, z, i int32
	var A, B, C, D, j, k, l, E, F, G, H, n, I, J, K, L int32
	var d, N, aX int32
	_, _, _ = ar, aK, aN
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
	e = 0
g:
	o = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		c = o
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = Fn12977(m, l0, aU, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = aV
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if e == n {
		d = n
		goto b
	}
	if c == -1 {
		d = n
		goto b
	}
	if e == 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	I = -1
	J = 2
	if c == J {
		goto z
	}
	K = I
A:
	if e != 2 {
		goto B
	}
	L = K
C:
	d = L
b:
	if z != 0 {
		b = z
		e = d
		goto g
	}
	N = d
D:
	aX = m.G0
	m.G0 = aX + 32
	return N
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 0
	goto D
q:
	Fn12926(m, l0, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = Fn12977(m, l0, aQ, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = aS
	goto c
h:
	c = 0
	goto c
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = Fn12977(m, l0, aM, 7)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = 1
	goto c
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = Fn12977(m, l0, aJ, 5)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = 1
	goto c
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != 0 {
		goto E
	}
F:
	y = 34
G:
	aH = Fn12923(m, l0, aF, y, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	goto c
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = Fn12923(m, l0, aC, 98, 19)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = Fn12977(m, l0, ay, 18)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = az
	goto c
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = Fn12923(m, l0, av, 38, 8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = Fn12977(m, l0, at, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto H
	}
	v = 0
I:
	if u == 2 {
		goto J
	}
	w = v
K:
	c = w
	goto c
n:
	h = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12912(m, l0, an, 1086, 9320603, h, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = Fn12923(m, l0, ap, 35, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = h
	goto c
j:
	Fn12924(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = Fn12925(m, l0, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = Fn12925(m, l0, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		c = o
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, ak, 1016, 9315700, al, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = -1
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto O
	}
	s = 8710982
P:
	Fn12912(m, l0, p, 1101, 9312484, s, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto Q
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
N:
	q = 0
	Fn12912(m, l0, p, 1101, 9308730, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
O:
	s = r
	goto P
Q:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn12977(m, l0, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = t - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	c = t
	goto c
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, ad, 1015, 9315737, ae, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
H:
	v = -1
	goto I
J:
	w = 2
	goto K
E:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == 5 {
		y = 42
		goto G
	}
	goto F
t:
	G = -1
	if c == G {
		goto R
	}
	H = 1
S:
	d = H
	goto b
u:
	j = -1
	if e == j {
		d = j
		goto b
	}
	if c == -1 {
		d = j
		goto b
	}
	k = 1
	if e == k {
		d = k
		goto b
	}
	if c == 1 {
		d = k
		goto b
	}
	l = 2
	if c == l {
		goto T
	}
	E = 0
U:
	if e == 2 {
		goto V
	}
	F = E
W:
	d = F
	goto b
w:
	d = e
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	if e == 0 {
		goto X
	}
	if c == 0 {
		goto Y
	}
	A = -1
	B = 2
	if c == B {
		goto Z
	}
	C = A
aa:
	if e != 2 {
		goto ab
	}
	D = C
ac:
	d = D
	goto b
X:
	d = c
	goto b
Y:
	d = e
	goto b
Z:
	C = B
	goto aa
ab:
	D = A
	goto ac
T:
	E = l
	goto U
V:
	F = l
	goto W
R:
	H = G
	goto S
x:
	d = c
	goto b
y:
	d = e
	goto b
z:
	K = J
	goto A
B:
	L = I
	goto C
}
func Fn12978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, P, b, e, o, f, Q, p, q, R, r, s, S, g, T, U int32
	var V, t, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, h, an, ao, ap, aq, ar, as, at, u, au, v, w, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, x, aG, y, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, c, z, i int32
	var A, B, C, D, j, k, l, E, F, G, H, n, I, J, K, L int32
	var d, N, aX int32
	_, _, _ = ar, aK, aN
	O = m.G0
	m.G0 = O - 32
	P = m.G0
	if P < 0 {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	b = l1
	e = 0
g:
	o = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	switch f {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		c = o
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 11, 13:
		goto o
	case 15, 16:
		goto p
	case 17:
		goto q
	case 18:
		goto r
	case 19:
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aV = Fn12978(m, l0, aU, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = aV
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	switch l2 - 2 {
	case 0:
		goto t
	default:
	case 6:
		d = 1
		goto b
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	}
	n = -1
	if e == n {
		d = n
		goto b
	}
	if c == -1 {
		d = n
		goto b
	}
	if e == 0 {
		goto x
	}
	if c == 0 {
		goto y
	}
	I = -1
	J = 2
	if c == J {
		goto z
	}
	K = I
A:
	if e != 2 {
		goto B
	}
	L = K
C:
	d = L
b:
	if z != 0 {
		b = z
		e = d
		goto g
	}
	N = d
D:
	aX = m.G0
	m.G0 = aX + 32
	return N
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = 0
	goto D
q:
	Fn12926(m, l0, b)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	aS = Fn12978(m, l0, aQ, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	c = aS
	goto c
h:
	c = 0
	goto c
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aN = Fn12978(m, l0, aM, 7)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = 1
	goto c
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aK = Fn12978(m, l0, aJ, 5)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = 1
	goto c
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x != 0 {
		goto E
	}
F:
	y = 66
G:
	aH = Fn12923(m, l0, aF, y, 2)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	c = aH
	goto c
s:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = Fn12978(m, l0, aC, 19)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto c
r:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+24))
	az = Fn12923(m, l0, ay, 98, 18)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn12924(m, l0, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = az
	goto c
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aw = Fn12923(m, l0, av, 70, 8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	c = aw
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = Fn12978(m, l0, at, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if u != 0 {
		goto H
	}
	v = 0
I:
	if u == 2 {
		goto J
	}
	w = v
K:
	c = w
	goto c
n:
	h = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12912(m, l0, an, 1087, 9320656, h, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = Fn12923(m, l0, ap, 67, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	c = h
	goto c
j:
	Fn12924(m, l0, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = Fn12925(m, l0, Z, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto L
	}
M:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	ai = Fn12925(m, l0, ag, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != -1 {
		c = o
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, ak, 1016, 9315700, al, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = -1
	goto c
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if Q != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f == 13 {
		goto N
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto O
	}
	s = 8710982
P:
	Fn12912(m, l0, p, 1101, 9312484, s, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+48)))
	if -3 <= g {
		goto Q
	}
	if g == -4 {
		c = 2
		goto c
	}
	c = base.I32_extend16_s(g + 15)
	goto c
N:
	q = 0
	Fn12912(m, l0, p, 1101, 9308730, q, q)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
O:
	s = r
	goto P
Q:
	T = 65532
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(T)
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn12978(m, l0, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = t - 15
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(X)
	c = t
	goto c
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12912(m, l0, ad, 1015, 9315737, ae, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto M
H:
	v = -1
	goto I
J:
	w = 2
	goto K
E:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == 5 {
		y = 74
		goto G
	}
	goto F
t:
	G = -1
	if c == G {
		goto R
	}
	H = 1
S:
	d = H
	goto b
u:
	j = -1
	if e == j {
		d = j
		goto b
	}
	if c == -1 {
		d = j
		goto b
	}
	k = 1
	if e == k {
		d = k
		goto b
	}
	if c == 1 {
		d = k
		goto b
	}
	l = 2
	if c == l {
		goto T
	}
	E = 0
U:
	if e == 2 {
		goto V
	}
	F = E
W:
	d = F
	goto b
w:
	d = e
	goto b
v:
	i = -1
	if e == i {
		d = i
		goto b
	}
	if c == -1 {
		d = i
		goto b
	}
	if e == 0 {
		goto X
	}
	if c == 0 {
		goto Y
	}
	A = -1
	B = 2
	if c == B {
		goto Z
	}
	C = A
aa:
	if e != 2 {
		goto ab
	}
	D = C
ac:
	d = D
	goto b
X:
	d = c
	goto b
Y:
	d = e
	goto b
Z:
	C = B
	goto aa
ab:
	D = A
	goto ac
T:
	E = l
	goto U
V:
	F = l
	goto W
R:
	H = G
	goto S
x:
	d = c
	goto b
y:
	d = e
	goto b
z:
	K = J
	goto A
B:
	L = I
	goto C
}
func Fn15441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var av, ma, mb, cK, mc, md, me, cL, mf, mg, mh, cM, mi, f, mj, c int32
	var mk, ml, mm, t, bI, cN, br, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, mn, z int32
	var db, j, dc, dd, de, bJ, df, bK, dg, dh, di, bL, dj, dk, dl, bM int32
	var dm, dn, do, bN, dp, dq, dr, bO, ds, dt, du, bP, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var r, el, s, em, en, eo, bQ, ep, bR, eq, er, es, et, bS, bT, u int32
	var v, eu, P, ev, ew, bU, ex, bV, ey, ez, eA, eB, bW, bX, eC, eD int32
	var eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, mo, eW, eX, mp, eY, eZ, mq, e0, e1, mr, e2, e3, ms, e4 int32
	var e5, mt, e6, e7, mu, e8, e9, mv, fa, fb, mw, fc, fd, mx, fe, ff int32
	var k, fg, Q, fh, fi, bY, fj, bZ, fk, fl, fm, fn, b0, b1, l, fo int32
	var R, fp, fq, b2, fr, b3, fs, ft, fu, fv, b4, b5, fw, fx, b6, p int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, b7, b8, w, x, aI, fH, my int32
	var fI, mz, aJ, mA, b9, mB, fJ, bs, ca, mC, aK, fK, mD, cb, mE, mF int32
	var aL, mG, mH, fL, mI, aM, fM, mJ, fN, mK, mL, aN, mM, mN, mO, aO int32
	var mP, mQ, fO, mR, aP, mS, mT, mU, aQ, mV, fP, mW, mX, bt, mY, mZ int32
	var m0, m1, m2, fQ, aR, fR, m3, fS, m4, m5, m6, fT, fU, m7, m8, fV int32
	var m9, na, b, S, aS, fW, fX, fY, fZ, f0, f1, aw, T, f2, f3, f4 int32
	var bu, cc, cd, A, ce, nb, n, ax, ay, cf, cg, ch, f5, nc, f6, q int32
	var nd, ne, nf, ng, nh, ni, nj, f7, nk, nl, f8, nm int32
	var f9, nn, no, np, nq, nr, ns, nt, nu, nv, nw, nx, ny, nz, nA, nB int64
	var nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, ga, aT, gb int64
	var aU, gc, az, gd, aV, nP, ge, gf, gg, gh, aW, gi, nQ, gj, gk, nR int64
	var gl, gm, gn, gp, gq, gr, gs, gt, nS, nT, gu, gv, gw, gx, nU, gy int64
	var gz, nV, nW, gA, gB, nX, nY, o, nZ, n0, n1, n2, n3, U, ci, V int64
	var aA, aB, B, af, C, ag, bv, D, cj, bw, aX, aY, ck, gC, ah, gD int64
	var ai, gE, aZ, gF, a0, gG, gH, a1, n4, gI, cl, cm, gJ, gK, gL, gM int64
	var gN, gO, gP, n5, gQ, gR, a2, n6, gS, gT, n7, gU, gV, gW, n8, gX int64
	var gY, gZ, n9, oa, g0, g1, ob, g2, g3, oc, od, W, cn, X, aC, aD int64
	var E, aj, F, ak, bx, G, co, by, a3, a4, cp, g4, al, g5, am, g6 int64
	var a5, g7, a6, g8, g9, a7, oe, ha, cq, cr, hb, hc, hd, he, hf, hg int64
	var hh, of, hi, hj, a8, og, hk, hl, oh, hm, hn, ho, oi, hp, hq, hr int64
	var oj, ok, hs, ht, ol, hu, hv, om, on, Y, cs, Z, aE, aF, H, an int64
	var I, ao, bz, J, ct, bA, a9, ba, cu, hw, ap, hx, aq, hy, bb, hz int64
	var bc, hA, hB, bd, oo, hC, cv, cw, hD, hE, hF, hG, hH, hI, hJ, op int64
	var hK, hL, be, oq, hM, hN, or, hO, hP, hQ, os, hR, hS, hT, ot, ou int64
	var hU, hV, ov, hW, hX, ow, ox, aa, cx, ab, aG, aH, K, ar, L, as int64
	var bB, N, cy, bC, bf, bg, cz, hY, at, hZ, au, h0, bh, h1, bi, h2 int64
	var h3, bj, oy, h4, cA, cB, h5, h6, h7, h8, h9, ia, ib, oz, ic, id int64
	var bk, oA, ie, ig, oB, ih, ii, ij, oC, ik, il, im, oD, oE, in, io int64
	var oF, ip, iq, oG, oH, y, ir, is, bl, it, bm, iu, bn, iv, bo, iw int64
	var bp, bq, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK int64
	var oI, oJ, ac, oK, ad, oL, ae, oM, oN, oO, oP, oQ, oR, oS, oT, oU int64
	var oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa int64
	var pb, pc, pd, O, iL, iM, iN, iO, iP, iQ, iR, iS, pe, pf, pg, ph int64
	var pi, pj, pk, pl, iT, iU, iV, g, h, iW, iX, cC, iY, iZ, i0, i1 int64
	var cD, i2, i3, i4, cE, i5, i6, i7, i8, cF, i9, ja, jb, jc, cG, jd int64
	var je, jf, jg, cH, jh, ji, jj, jk, cI, jl, jm, jn, jo, cJ, jp, jq int64
	var jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG int64
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int64
	var jX, d, jY, jZ, e, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka int64
	var kb, kc, i, kd, ke, kf, kg, bD, kh, ki, kj, kk, kl, km, kn, ko int64
	var kp, kq, kr, ks, kt, ku, pm, pn, kv, po, pp, kw, pq, pr, kx, ky int64
	var ps, pt, kz, pu, pv, pw, px, py, pz, kA, pA, pB, kB, kC, kD, pC int64
	var pD, kE, pE, pF, kF, pG, pH, kG, kH, pI, pJ, kI, pK, pL, pM, pN int64
	var pO, pP, kJ, pQ, pR, kK, kL, kM, pS, pT, kN, pU, pV, kO, pW, pX int64
	var kP, kQ, pY, pZ, kR, p0, p1, p2, p3, p4, p5, kS, p6, p7, kT, kU int64
	var kV, p8, p9, kW, qa, qb, kX, qc, qd, kY, kZ, qe, qf, k0, qg, qh int64
	var qi, qj, qk, ql, k1, qm, qn, k2, k3, k4, qo, qp, k5, qq, qr, k6 int64
	var qs, qt, k7, k8, qu, qv, k9, qw, qx, la, qy, qz, qA, qB, qC, qD int64
	var lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	var lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG int64
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int64
	var lX, lY, lZ, qE, qF, qG, qH, qI, qJ, qK, qL, qM, l6, qN, qO, qP int64
	var qQ, qR, qS, qT, qU, bE, bF, qV, qW, qX, bG, bH, l7, l8, qY, qZ int64
	var q0, q1, q2, q3, q4, q5, l9 int64
	_ = qE
	if l1 == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if av != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	Fn15027(m, 8974365, 116, 8407099)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	cK = 0
	Fn15028(m, 57, 128, cK, cK)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	return 0
f:
	if l2 == 32 {
		goto d
	}
	if l2 == 56 {
		goto d
	}
	Fn15026(m)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	Fn15027(m, 8974365, 122, 8407099)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	cL = 0
	Fn15028(m, 57, 105, cL, cL)
	a = m.M
	mf = m.ExcPending
	if mf == 0 {
		return 0
	}
a:
	return 0
d:
	if l3 == 0 {
		goto b
	}
	if uint32(l5) < uint32(l2) {
		goto g
	}
	f = l0 + 9
	if l2 == 32 {
		goto h
	}
	na = m.G0
	b = na - 576
	m.G0 = b
	S = b + 384
	oI = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	oJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ac = 32
	oK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	ad = 40
	oL = int64(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	ae = 48
	*(*int64)(unsafe.Add(a, uint32(S))) = oI | oJ<<(uint(ac)%64) | oK<<(uint(ad)%64) | oL<<(uint(ae)%64)
	oM = int64(*(*uint32)(unsafe.Add(a, uint32(f)+7)))
	oN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	oO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	oP = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = oM | oN<<(uint(ac)%64) | oO<<(uint(ad)%64) | oP<<(uint(ae)%64)
	oQ = int64(*(*uint32)(unsafe.Add(a, uint32(f)+14)))
	oR = int64(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	oS = int64(*(*uint8)(unsafe.Add(a, uint32(f)+19)))
	oT = int64(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = oQ | oR<<(uint(ac)%64) | oS<<(uint(ad)%64) | oT<<(uint(ae)%64)
	oU = int64(*(*uint32)(unsafe.Add(a, uint32(f)+21)))
	oV = int64(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	oW = int64(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	oX = int64(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = oU | oV<<(uint(ac)%64) | oW<<(uint(ad)%64) | oX<<(uint(ae)%64)
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(f)+28)))
	oZ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	o0 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+33)))
	o1 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = oY | oZ<<(uint(ac)%64) | o0<<(uint(ad)%64) | o1<<(uint(ae)%64)
	o2 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+35)))
	o3 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+39)))
	o4 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	o5 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	*(*int64)(unsafe.Add(a, uint32(S)+40)) = o2 | o3<<(uint(ac)%64) | o4<<(uint(ad)%64) | o5<<(uint(ae)%64)
	o6 = int64(*(*uint32)(unsafe.Add(a, uint32(f)+42)))
	o7 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+46)))
	o8 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+47)))
	o9 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+48)))
	*(*int64)(unsafe.Add(a, uint32(S)+48)) = o6 | o7<<(uint(ac)%64) | o8<<(uint(ad)%64) | o9<<(uint(ae)%64)
	pa = int64(*(*uint32)(unsafe.Add(a, uint32(f)+49)))
	pb = int64(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	pc = int64(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	pd = int64(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	*(*int64)(unsafe.Add(a, uint32(S)+56)) = pa | (pb<<(uint(ac)%64) | pc<<(uint(ad)%64)) | pd&255<<(uint(ae)%64)
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = O
	iL = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iL
	iM = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iM
	iN = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iN
	iO = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iO
	iP = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iP
	iQ = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iQ
	iR = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iR
	iS = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iS
	pe = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = pe
	pf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iS
	aS = 447
	iT = O
i:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	iV = *(*int64)(unsafe.Add(a, uint32(b)+320))
	fW = int32(uint32(aS) >> 3)
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(av+fW))))
	if aS == 447 {
		goto j
	}
	fY = fX
k:
	if fW != 0 {
		goto l
	}
	fZ = fX & 252
m:
	f0 = 1
	g = 0 - base.I64_extend_i32_u(int32(uint32(fZ&255)>>(uint(aS&7)%32))&f0)
	h = iT ^ g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	iW = h & (iU ^ iV)
	iX = iU ^ iW
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	cC = iV ^ iW
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cC
	iY = *(*int64)(unsafe.Add(a, uint32(b)+328))
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	i0 = h & (iY ^ iZ)
	i1 = iZ ^ i0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i1
	cD = iY ^ i0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cD
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	i4 = h & (i2 ^ i3)
	cE = i3 ^ i4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	i5 = i2 ^ i4
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	i8 = h & (i6 ^ i7)
	cF = i7 ^ i8
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	i9 = i6 ^ i8
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+224))
	jb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jc = h & (ja ^ jb)
	cG = jb ^ jc
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cG
	jd = ja ^ jc
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+232))
	jf = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jg = h & (je ^ jf)
	cH = jf ^ jg
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cH
	jh = je ^ jg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+240))
	jj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jk = h & (ji ^ jj)
	cI = jj ^ jk
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cI
	jl = ji ^ jk
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	jn = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jo = h & (jm ^ jn)
	cJ = jn ^ jo
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cJ
	jp = jm ^ jo
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	jr = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	js = h & (jq ^ jr)
	jt = jq ^ js
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+136))
	jv = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jw = h & (ju ^ jv)
	jx = ju ^ jw
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+144))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jA = h & (jy ^ jz)
	jB = jy ^ jA
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	jD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jE = h & (jC ^ jD)
	jF = jC ^ jE
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	jH = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jI = h & (jG ^ jH)
	jJ = jG ^ jI
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	jL = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jM = h & (jK ^ jL)
	jN = jK ^ jM
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	jP = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jQ = h & (jO ^ jP)
	jR = jO ^ jQ
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+184))
	jT = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h
	jU = h & (jS ^ jT)
	jV = jS ^ jU
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jV
	jW = jU ^ jT
	jX = jW + cJ
	d = 72057594037927935
	jY = jP ^ jQ
	jZ = jY + cI
	e = 56
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jX&d + int64(uint64(jZ)>>(uint(e)%64))
	j0 = jL ^ jM
	j1 = cH + j0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jZ&d + int64(uint64(j1)>>(uint(e)%64))
	j2 = int64(uint64(jX) >> (uint(e) % 64))
	j3 = jH ^ jI
	j4 = j2 + (cG + j3)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j1&d + int64(uint64(j4)>>(uint(e)%64))
	j5 = jD ^ jE
	j6 = cF + j5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j4&d + int64(uint64(j6)>>(uint(e)%64))
	j7 = jz ^ jA
	j8 = cE + j7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j6&d + int64(uint64(j8)>>(uint(e)%64))
	j9 = jv ^ jw
	ka = cD + j9
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j8&d + int64(uint64(ka)>>(uint(e)%64))
	kb = jr ^ js
	kc = cC + kb
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ka&d + int64(uint64(kc)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kc&d + j2
	i = 144115188075855870
	kd = cJ - jW + i
	ke = cI - jY + i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kd&d + int64(uint64(ke)>>(uint(e)%64))
	kf = cH - j0 + i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ke&d + int64(uint64(kf)>>(uint(e)%64))
	kg = int64(uint64(kd) >> (uint(e) % 64))
	bD = 144115188075855868
	kh = kg + (cG - j3) + bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kf&d + int64(uint64(kh)>>(uint(e)%64))
	ki = cF - j5 + i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kh&d + int64(uint64(ki)>>(uint(e)%64))
	kj = cE - j7 + i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ki&d + int64(uint64(kj)>>(uint(e)%64))
	kk = cD - j9 + i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kj&d + int64(uint64(kk)>>(uint(e)%64))
	kl = cC - kb + i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kk&d + int64(uint64(kl)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = kg + kl&d
	km = jp - jV + i
	kn = jl - jR + i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = km&d + int64(uint64(kn)>>(uint(e)%64))
	ko = jh - jN + i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kn&d + int64(uint64(ko)>>(uint(e)%64))
	kp = int64(uint64(km) >> (uint(e) % 64))
	kq = kp + (jd - jJ) + bD
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ko&d + int64(uint64(kq)>>(uint(e)%64))
	kr = i9 - jF + i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kq&d + int64(uint64(kr)>>(uint(e)%64))
	ks = i5 - jB + i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kr&d + int64(uint64(ks)>>(uint(e)%64))
	kt = i1 - jx + i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ks&d + int64(uint64(kt)>>(uint(e)%64))
	ku = iX - jt + i
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kt&d + int64(uint64(ku)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ku&d + kp
	f1 = b + 320
	aw = b - -64
	T = b + 256
	Fn15409(m, f1, aw, T)
	a = m.M
	pm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	pn = *(*int64)(unsafe.Add(a, uint32(b)+184))
	kv = pm + pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+240))
	pp = *(*int64)(unsafe.Add(a, uint32(b)+176))
	kw = po + pp
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kv&d + int64(uint64(kw)>>(uint(e)%64))
	pq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	pr = *(*int64)(unsafe.Add(a, uint32(b)+168))
	kx = pq + pr
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kw&d + int64(uint64(kx)>>(uint(e)%64))
	ky = int64(uint64(kv) >> (uint(e) % 64))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+224))
	pt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	kz = ky + (ps + pt)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kx&d + int64(uint64(kz)>>(uint(e)%64))
	pu = *(*int64)(unsafe.Add(a, uint32(b)+192))
	pv = *(*int64)(unsafe.Add(a, uint32(b)+128))
	pw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	px = *(*int64)(unsafe.Add(a, uint32(b)+136))
	py = *(*int64)(unsafe.Add(a, uint32(b)+216))
	pz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	kA = py + pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	pB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	kB = pA + pB
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kA&d + int64(uint64(kB)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kz&d + int64(uint64(kA)>>(uint(e)%64))
	kC = pw + px
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kB&d + int64(uint64(kC)>>(uint(e)%64))
	kD = pu + pv
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kC&d + int64(uint64(kD)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD&d + ky
	f2 = b + 192
	Fn15409(m, f2, b, T)
	a = m.M
	pC = *(*int64)(unsafe.Add(a, uint32(b)+376))
	pD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	kE = pC - pD + i
	pE = *(*int64)(unsafe.Add(a, uint32(b)+368))
	pF = *(*int64)(unsafe.Add(a, uint32(b)+240))
	kF = pE - pF + i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kE&d + int64(uint64(kF)>>(uint(e)%64))
	pG = *(*int64)(unsafe.Add(a, uint32(b)+360))
	pH = *(*int64)(unsafe.Add(a, uint32(b)+232))
	kG = pG - pH + i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kF&d + int64(uint64(kG)>>(uint(e)%64))
	kH = int64(uint64(kE) >> (uint(e) % 64))
	pI = *(*int64)(unsafe.Add(a, uint32(b)+352))
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	kI = kH + (pI - pJ) + bD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kG&d + int64(uint64(kI)>>(uint(e)%64))
	pK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	pL = *(*int64)(unsafe.Add(a, uint32(b)+320))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+200))
	pN = *(*int64)(unsafe.Add(a, uint32(b)+328))
	pO = *(*int64)(unsafe.Add(a, uint32(b)+344))
	pP = *(*int64)(unsafe.Add(a, uint32(b)+216))
	kJ = pO - pP + i
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+336))
	pR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	kK = pQ - pR + i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kJ&d + int64(uint64(kK)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kI&d + int64(uint64(kJ)>>(uint(e)%64))
	kL = pN - pM + i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kK&d + int64(uint64(kL)>>(uint(e)%64))
	kM = pL - pK + i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kL&d + int64(uint64(kM)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kH + kM&d
	f3 = b + 128
	Fn15411(m, T, f3)
	a = m.M
	Fn15409(m, f3, b+384, T)
	a = m.M
	pS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+376))
	kN = pS + pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+240))
	pV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	kO = pU + pV
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = kN&d + int64(uint64(kO)>>(uint(e)%64))
	pW = *(*int64)(unsafe.Add(a, uint32(b)+232))
	pX = *(*int64)(unsafe.Add(a, uint32(b)+360))
	kP = pW + pX
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kO&d + int64(uint64(kP)>>(uint(e)%64))
	kQ = int64(uint64(kN) >> (uint(e) % 64))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+224))
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	kR = kQ + (pY + pZ)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kP&d + int64(uint64(kR)>>(uint(e)%64))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+344))
	kS = p4 + p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+336))
	kT = p6 + p7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kS&d + int64(uint64(kT)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kR&d + int64(uint64(kS)>>(uint(e)%64))
	kU = p2 + p3
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kT&d + int64(uint64(kU)>>(uint(e)%64))
	kV = p0 + p1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kU&d + int64(uint64(kV)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kV&d + kQ
	Fn15411(m, f2, T)
	a = m.M
	Fn15411(m, T, aw)
	a = m.M
	Fn15411(m, aw, b)
	a = m.M
	Fn15409(m, f1, T, aw)
	a = m.M
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	kW = p8 - p9 + i
	qa = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qb = *(*int64)(unsafe.Add(a, uint32(b)+112))
	kX = qa - qb + i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kW&d + int64(uint64(kX)>>(uint(e)%64))
	qc = *(*int64)(unsafe.Add(a, uint32(b)+296))
	qd = *(*int64)(unsafe.Add(a, uint32(b)+104))
	kY = qc - qd + i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kX&d + int64(uint64(kY)>>(uint(e)%64))
	kZ = int64(uint64(kW) >> (uint(e) % 64))
	qe = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qf = *(*int64)(unsafe.Add(a, uint32(b)+96))
	k0 = kZ + (qe - qf) + bD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kY&d + int64(uint64(k0)>>(uint(e)%64))
	qg = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+72))
	qj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	qk = *(*int64)(unsafe.Add(a, uint32(b)+280))
	ql = *(*int64)(unsafe.Add(a, uint32(b)+88))
	k1 = qk - ql + i
	qm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+80))
	k2 = qm - qn + i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k1&d + int64(uint64(k2)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k0&d + int64(uint64(k1)>>(uint(e)%64))
	k3 = qj - qi + i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k2&d + int64(uint64(k3)>>(uint(e)%64))
	k4 = qh - qg + i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k3&d + int64(uint64(k4)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = kZ + k4&d
	Fn15410(m, aw, b, 39081)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(b)+312))
	qp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	k5 = qo + qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+304))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	k6 = qq + qr
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k5&d + int64(uint64(k6)>>(uint(e)%64))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+296))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	k7 = qs + qt
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k6&d + int64(uint64(k7)>>(uint(e)%64))
	k8 = int64(uint64(k5) >> (uint(e) % 64))
	qu = *(*int64)(unsafe.Add(a, uint32(b)+288))
	qv = *(*int64)(unsafe.Add(a, uint32(b)+96))
	k9 = k8 + (qu + qv)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k7&d + int64(uint64(k9)>>(uint(e)%64))
	qw = *(*int64)(unsafe.Add(a, uint32(b)+280))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+88))
	la = qw + qx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k9&d + int64(uint64(la)>>(uint(e)%64))
	qy = *(*int64)(unsafe.Add(a, uint32(b)+256))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	qA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	qB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	qC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	lb = qC + qD
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = la&d + int64(uint64(lb)>>(uint(e)%64))
	lc = qA + qB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lb&d + int64(uint64(lc)>>(uint(e)%64))
	ld = qy + qz
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lc&d + int64(uint64(ld)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ld&d + k8
	Fn15409(m, T, b, aw)
	a = m.M
	f4 = aS - f0
	if f4 != -1 {
		aS = f4
		iT = g
		goto i
	}
	le = *(*int64)(unsafe.Add(a, uint32(b)+192))
	lf = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lg = g & (lf ^ le)
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lf ^ lg
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = le ^ lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	li = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lj = g & (li ^ lh)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lh ^ lj
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = li ^ lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	ll = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lm = g & (ll ^ lk)
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = lk ^ lm
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ll ^ lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+216))
	lo = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lp = g & (lo ^ ln)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = lo ^ lp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ln ^ lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	lr = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	ls = g & (lr ^ lq)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = lr ^ ls
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lq ^ ls
	lt = *(*int64)(unsafe.Add(a, uint32(b)+232))
	lu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lv = g & (lu ^ lt)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = lu ^ lv
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lt ^ lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+240))
	lx = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	ly = g & (lx ^ lw)
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = lx ^ ly
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = lw ^ ly
	lz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	lA = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lB = g & (lA ^ lz)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = lA ^ lB
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = lz ^ lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+128))
	lD = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lE = g & (lD ^ lC)
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lD ^ lE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lC ^ lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	lG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lH = g & (lG ^ lF)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lG ^ lH
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lF ^ lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+144))
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lK = g & (lJ ^ lI)
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = lJ ^ lK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lI ^ lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	lM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lN = g & (lM ^ lL)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = lM ^ lN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lL ^ lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+160))
	lP = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lQ = g & (lP ^ lO)
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = lP ^ lQ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lO ^ lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+168))
	lS = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lT = g & (lS ^ lR)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = lS ^ lT
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lR ^ lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	lV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lW = g & (lV ^ lU)
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lV ^ lW
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lU ^ lW
	lX = *(*int64)(unsafe.Add(a, uint32(b)+184))
	lY = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	lZ = g & (lY ^ lX)
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lY ^ lZ
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lX ^ lZ
	bu = b + 512
	cc = b + 256
	Fn15411(m, bu, cc)
	a = m.M
	cd = b + 448
	qE = Fn15419(m, cd, bu)
	a = m.M
	Fn15411(m, bu, cd)
	a = m.M
	Fn15409(m, cd, bu, cc)
	a = m.M
	qF = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = qM
	A = b + 384
	Fn15409(m, A, b+320, cc)
	a = m.M
	ce = 0
	l6 = 0
	nb = m.G0
	n = nb - 80
	m.G0 = n
	qN = *(*int64)(unsafe.Add(a, uint32(A)+56))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(A)+48))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(A)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = qU
	Fn15413(m, n+16)
	a = m.M
	ax = ce
	bE = l6
	bF = l6
	ay = ce
	cf = ce
n:
	if 7 < uint32(ax) {
		cg = ax
		bG = bE
		bH = bF
		ch = ay
		goto e
	}
	if 7 < uint32(ay) {
		cg = ax
		bG = bE
		bH = bF
		ch = ay
		goto e
	}
	qV = *(*int64)(unsafe.Add(a, uint32(n+16+ay<<3)))
	Fn28053(m, n, qV, 0, ax)
	a = m.M
	qW = *(*int64)(unsafe.Add(a, uint32(n)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(n)))
	cg = ax | 56
	bG = qW | bE
	bH = qX | bF
	ch = ay + 1
e:
	*(*uint8)(unsafe.Add(a, uint32(l3+cf))) = uint8(bH)
	l7 = 8
	f5 = cf + 1
	if f5 != 56 {
		ax = cg - 8
		bE = int64(uint64(bG) >> (uint(l7) % 64))
		bF = bG<<56 | int64(uint64(bH)>>(uint(l7)%64))
		ay = ch
		cf = f5
		goto n
	}
	m.G0 = n + 80
	l8 = 0
	nc = m.G0
	f6 = -64
	q = nc + f6
	m.G0 = q
	Fn15417(m, q, b+384, 23439248)
	a = m.M
	Fn15413(m, q)
	a = m.M
	qY = *(*int64)(unsafe.Add(a, uint32(q)))
	qZ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	q0 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	q1 = *(*int64)(unsafe.Add(a, uint32(q)+24))
	q2 = *(*int64)(unsafe.Add(a, uint32(q)+32))
	q3 = *(*int64)(unsafe.Add(a, uint32(q)+40))
	q4 = *(*int64)(unsafe.Add(a, uint32(q)+48))
	q5 = *(*int64)(unsafe.Add(a, uint32(q)+56))
	m.G0 = q - f6
	if q5|(q4|(q3|(q2|(q1|(q0|(qY|qZ)))))) == l8 {
		goto o
	}
	l9 = l8
p:
	Fn15911(m, b+384, 64)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	Fn15911(m, b+320, 64)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	Fn15911(m, b+256, 64)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	Fn15911(m, b+192, 64)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	Fn15911(m, b+128, 64)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	Fn15911(m, b - -64, 64)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	Fn15911(m, b, 64)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	m.G0 = b + 576
	f7 = -1
	if base.I32_wrap_i64(l9)^f7 == f7 {
		goto b
	}
	Fn15026(m)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	Fn15027(m, 8974365, 160, 8407099)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	f8 = 0
	Fn15028(m, 57, 164, f8, f8)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l2
	return 1
g:
	Fn15026(m)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	Fn15027(m, 8974365, 131, 8407099)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	cM = 0
	Fn15028(m, 57, 106, cM, cM)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	return 0
h:
	mj = m.G0
	c = mj - 368
	m.G0 = c
	f9 = *(*int64)(unsafe.Add(a, uint32(av)))
	*(*int64)(unsafe.Add(a, uint32(c))) = f9
	nn = *(*int64)(unsafe.Add(a, uint32(av)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(av)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = no
	np = *(*int64)(unsafe.Add(a, uint32(av)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = np
	mk = base.I32_wrap_i64(f9) & 248
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(mk)
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	mm = ml&63 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+31)) = uint8(mm)
	t = c + 320
	nq = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	nr = int64(*(*uint8)(unsafe.Add(a, uint32(f)+31)))
	ns = int64(*(*uint8)(unsafe.Add(a, uint32(f)+30)))
	nt = int64(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	nu = int64(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	nv = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	nw = int64(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	nx = int64(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	nz = int64(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	nB = int64(*(*uint8)(unsafe.Add(a, uint32(f)+11)))
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	nD = int64(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	nE = int64(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	nF = int64(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	nG = int64(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	nH = int64(*(*uint8)(unsafe.Add(a, uint32(f)+27)))
	nI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	nJ = int64(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	nK = int64(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	nL = int64(*(*uint8)(unsafe.Add(a, uint32(f)+23)))
	nM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+21)))
	nN = int64(*(*uint8)(unsafe.Add(a, uint32(f)+20)))
	nO = int64(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	aT = 16777216
	gb = ga + aT
	aU = 25
	gc = nM<<15 | nN<<7 | nO<<23 + int64(uint64(gb)>>(uint(aU)%64))
	az = 33554432
	gd = gc + az
	aV = 4227858432
	nP = gc - gd&aV
	*(*uint32)(unsafe.Add(a, uint32(t)+24)) = uint32(nP)
	ge = 13
	gf = 5
	gg = 21
	gh = nK<<(uint(ge)%64) | nL<<(uint(gf)%64) | nJ<<(uint(gg)%64)
	aW = 26
	gi = gh + aT
	nQ = gh + int64(uint64(gd)>>(uint(aW)%64)) - gi&1040187392
	*(*uint32)(unsafe.Add(a, uint32(t)+28)) = uint32(nQ)
	gj = nH<<12 | nI<<4 | nG<<20 + int64(uint64(gi)>>(uint(aU)%64))
	gk = gj + az
	nR = gj - gk&aV
	*(*uint32)(unsafe.Add(a, uint32(t)+32)) = uint32(nR)
	gl = 10
	gm = 2
	gn = 18
	gp = 19
	gq = nB<<11 | nC<<3 | nA<<(uint(gp)%64)
	gr = gq + aT
	gs = nE<<(uint(gl)%64) | nF<<(uint(gm)%64) | nD<<(uint(gn)%64) + int64(uint64(gr)>>(uint(aU)%64))
	gt = gs + az
	nS = ga - gb&4261412864 + int64(uint64(gt)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(t)+20)) = uint32(nS)
	nT = gs - gt&aV
	*(*uint32)(unsafe.Add(a, uint32(t)+16)) = uint32(nT)
	gu = nv<<14 | nw<<6 | nu<<22
	gv = gu + aT
	gw = ny<<(uint(ge)%64) | nz<<(uint(gf)%64) | nx<<(uint(gg)%64) + int64(uint64(gv)>>(uint(aU)%64))
	gx = gw + az
	nU = gw - gx&aV
	*(*uint32)(unsafe.Add(a, uint32(t)+8)) = uint32(nU)
	gy = nr<<(uint(gn)%64)&33292288 | (ns<<(uint(gl)%64) | nt<<(uint(gm)%64))
	gz = gy + aT
	nV = gy + int64(uint64(gk)>>(uint(aW)%64)) - gz&az
	*(*uint32)(unsafe.Add(a, uint32(t)+36)) = uint32(nV)
	nW = int64(uint64(gx)>>(uint(aW)%64)) + gq - gr&234881024
	*(*uint32)(unsafe.Add(a, uint32(t)+12)) = uint32(nW)
	gA = nq + int64(uint64(gz)>>(uint(aU)%64))*gp
	gB = gA + az
	nX = gu - gv&2113929216 + int64(uint64(gB)>>(uint(aW)%64))
	*(*uint32)(unsafe.Add(a, uint32(t)+4)) = uint32(nX)
	nY = gA - gB&aV
	*(*uint32)(unsafe.Add(a, uint32(t))) = uint32(nY)
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = bI
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+292)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+284)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+276)) = o
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cN
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = o
	nZ = *(*int64)(unsafe.Add(a, uint32(c)+320))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(c)+328))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = n0
	n1 = *(*int64)(unsafe.Add(a, uint32(c)+336))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(c)+344))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = n2
	n3 = *(*int64)(unsafe.Add(a, uint32(c)+352))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = n3
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cN
	br = 254
	cO = bI
q:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+296))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+200))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+204))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+300))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+304))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+212))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+308))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+176))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+180))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+280))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+292))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	da = *(*int32)(unsafe.Add(a, uint32(c)+224))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(c+int32(uint32(br)>>3)))))
	z = 1
	db = int32(uint32(mn)>>(uint(br&7)%32)) & z
	j = 0 - (db ^ cO)
	dc = *(*int32)(unsafe.Add(a, uint32(c)+152))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+248))
	de = j & (dc ^ dd)
	bJ = de ^ dc
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bJ
	df = (c9 ^ da) & j
	bK = c9 ^ df
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bK
	dg = *(*int32)(unsafe.Add(a, uint32(c)+132))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+228))
	di = (dg ^ dh) & j
	bL = di ^ dg
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bL
	dj = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+232))
	dl = (dj ^ dk) & j
	bM = dl ^ dj
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = bM
	dm = *(*int32)(unsafe.Add(a, uint32(c)+140))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+236))
	do = (dm ^ dn) & j
	bN = do ^ dm
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bN
	dp = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+240))
	dr = (dp ^ dq) & j
	bO = dr ^ dp
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = bO
	ds = *(*int32)(unsafe.Add(a, uint32(c)+148))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+244))
	du = (ds ^ dt) & j
	bP = du ^ ds
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bP
	dv = *(*int32)(unsafe.Add(a, uint32(c)+156))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+252))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+160))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dz = *(*int32)(unsafe.Add(a, uint32(c)+164))
	dA = *(*int32)(unsafe.Add(a, uint32(c)+260))
	dB = (cP ^ cQ) & j
	dC = cQ ^ dB
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dC - bJ
	dD = (c7 ^ c8) & j
	dE = c7 ^ dD
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = dE - bP
	dF = (c5 ^ c6) & j
	dG = c5 ^ dF
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = dG - bO
	dH = (c3 ^ c4) & j
	dI = c3 ^ dH
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dI - bN
	dJ = (c1 ^ c2) & j
	dK = c1 ^ dJ
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dK - bM
	dL = (cZ ^ c0) & j
	dM = cZ ^ dL
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dM - bL
	dN = (cX ^ cY) & j
	dO = cX ^ dN
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dO - bK
	dP = (cV ^ cW) & j
	dQ = cV ^ dP
	dR = (dz ^ dA) & j
	dS = dz ^ dR
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dQ - dS
	dT = (cT ^ cU) & j
	dU = cT ^ dT
	dV = (dx ^ dy) & j
	dW = dx ^ dV
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dU - dW
	dX = (cR ^ cS) & j
	dY = cR ^ dX
	dZ = (dv ^ dw) & j
	d0 = dv ^ dZ
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dY - d0
	d1 = cW ^ dP
	d2 = dA ^ dR
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d1 - d2
	d3 = cU ^ dT
	d4 = dy ^ dV
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d3 - d4
	d5 = cS ^ dX
	d6 = dZ ^ dw
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d5 - d6
	d7 = cP ^ dB
	d8 = dd ^ de
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d7 - d8
	d9 = c8 ^ dD
	ea = dt ^ du
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d9 - ea
	eb = c6 ^ dF
	ec = dq ^ dr
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eb - ec
	ed = c4 ^ dH
	ee = dn ^ do
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ed - ee
	ef = c2 ^ dJ
	eg = dk ^ dl
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ef - eg
	eh = c0 ^ dL
	ei = dh ^ di
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = eh - ei
	ej = cY ^ dN
	ek = da ^ df
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ej - ek
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = d1 + d2
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = d3 + d4
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = d6 + d5
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = d7 + d8
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = d9 + ea
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = eb + ec
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = ed + ee
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ef + eg
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = eh + ei
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = ej + ek
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = dQ + dS
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dU + dW
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = dY + d0
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = dC + bJ
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = dE + bP
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = dG + bO
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = dI + bN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = dK + bM
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = dM + bL
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = dO + bK
	r = c + 80
	Fn15398(m, c+128, r, c+272)
	a = m.M
	el = c + 224
	s = c + 32
	Fn15398(m, el, el, s)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(s)+12))
	U = base.I64_extend_i32_s(em << (uint(z) % 32))
	ci = base.I64_extend_i32_s(em)
	en = *(*int32)(unsafe.Add(a, uint32(s)+16))
	V = base.I64_extend_i32_s(en)
	eo = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aA = base.I64_extend_i32_s(eo << (uint(z) % 32))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aB = base.I64_extend_i32_s(bQ << (uint(z) % 32))
	ep = *(*int32)(unsafe.Add(a, uint32(s)+4))
	B = base.I64_extend_i32_s(ep << (uint(z) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+24))
	af = base.I64_extend_i32_s(bR)
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	C = base.I64_extend_i32_s(eq << (uint(z) % 32))
	er = *(*int32)(unsafe.Add(a, uint32(s)+32))
	es = 19
	ag = base.I64_extend_i32_s(er * es)
	bv = base.I64_extend_i32_s(er)
	et = *(*int32)(unsafe.Add(a, uint32(s)+36))
	bS = 38
	D = base.I64_extend_i32_s(et * bS)
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	cj = base.I64_extend_i32_s(bT << (uint(z) % 32))
	bw = base.I64_extend_i32_s(bQ)
	aX = base.I64_extend_i32_s(eo)
	aY = base.I64_extend_i32_s(bT * bS)
	ck = base.I64_extend_i32_s(bT)
	gC = B*U + aX*aX + C*V + aY*ck + ag*base.I64_extend_i32_s(bR<<(uint(z)%32)) + D*aB
	ah = 33554432
	gD = gC + ah
	ai = 26
	gE = B*V + aA*ci + bw*C + ag*cj + D*af + gD>>(uint(ai)%64)
	aZ = 16777216
	gF = gE + aZ
	a0 = 25
	gG = U*ci + V*aA + aB*B + af*C + ag*bv + D*cj + gF>>(uint(a0)%64)
	gH = gG + ah
	a1 = 4227858432
	n4 = gG - gH&a1
	*(*uint32)(unsafe.Add(a, uint32(r)+24)) = uint32(n4)
	gI = base.I64_extend_i32_s(ep)
	cl = base.I64_extend_i32_s(bR * es)
	cm = base.I64_extend_i32_s(en << (uint(z) % 32))
	gJ = base.I64_extend_i32_s(eq)
	gK = base.I64_extend_i32_s(bQ*bS)*bw + gJ*gJ + cl*cm + U*aY + ag*aA + B*D
	gL = gK + ah
	gM = aB*cl + C*gI + V*aY + ag*U + D*aX + gL>>(uint(ai)%64)
	gN = gM + aZ
	gO = C*aX + B*gI + cl*af + aB*aY + ag*cm + D*U + gN>>(uint(a0)%64)
	gP = gO + ah
	n5 = gO - gP&a1
	*(*uint32)(unsafe.Add(a, uint32(r)+8)) = uint32(n5)
	gQ = aA*bw + V*U + B*af + C*ck + D*bv + gH>>(uint(ai)%64)
	gR = gQ + aZ
	a2 = 4261412864
	n6 = gQ - gR&a2
	*(*uint32)(unsafe.Add(a, uint32(r)+28)) = uint32(n6)
	gS = C*ci + B*aX + af*aY + ag*aB + D*V + gP>>(uint(ai)%64)
	gT = gS + aZ
	n7 = gS - gT&a2
	*(*uint32)(unsafe.Add(a, uint32(r)+12)) = uint32(n7)
	gU = base.I64_extend_i32_s(et)
	gV = af*aA + V*V + U*aB + B*cj + C*bv + D*gU + gR>>(uint(a0)%64)
	gW = gV + ah
	n8 = gV - gW&a1
	*(*uint32)(unsafe.Add(a, uint32(r)+32)) = uint32(n8)
	gX = -67108864
	gY = gC - gD&gX + gT>>(uint(a0)%64)
	gZ = gY + ah
	n9 = gE - gF&a2 + int64(uint64(gZ)>>(uint(ai)%64))
	*(*uint32)(unsafe.Add(a, uint32(r)+20)) = uint32(n9)
	oa = gY - gZ&a1
	*(*uint32)(unsafe.Add(a, uint32(r)+16)) = uint32(oa)
	g0 = U*af + bw*cm + aA*ck + B*bv + C*gU + gW>>(uint(ai)%64)
	g1 = g0 + aZ
	ob = g0 - g1&a2
	*(*uint32)(unsafe.Add(a, uint32(r)+36)) = uint32(ob)
	g2 = gK - gL&gX + g1>>(uint(a0)%64)*19
	g3 = g2 + ah
	oc = gM - gN&a2 + int64(uint64(g3)>>(uint(ai)%64))
	*(*uint32)(unsafe.Add(a, uint32(r)+4)) = uint32(oc)
	od = g2 - g3&a1
	*(*uint32)(unsafe.Add(a, uint32(r))) = uint32(od)
	u = c + 32
	v = c + 272
	eu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	P = 1
	W = base.I64_extend_i32_s(eu << (uint(P) % 32))
	cn = base.I64_extend_i32_s(eu)
	ev = *(*int32)(unsafe.Add(a, uint32(v)+16))
	X = base.I64_extend_i32_s(ev)
	ew = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aC = base.I64_extend_i32_s(ew << (uint(P) % 32))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aD = base.I64_extend_i32_s(bU << (uint(P) % 32))
	ex = *(*int32)(unsafe.Add(a, uint32(v)+4))
	E = base.I64_extend_i32_s(ex << (uint(P) % 32))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+24))
	aj = base.I64_extend_i32_s(bV)
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	F = base.I64_extend_i32_s(ey << (uint(P) % 32))
	ez = *(*int32)(unsafe.Add(a, uint32(v)+32))
	eA = 19
	ak = base.I64_extend_i32_s(ez * eA)
	bx = base.I64_extend_i32_s(ez)
	eB = *(*int32)(unsafe.Add(a, uint32(v)+36))
	bW = 38
	G = base.I64_extend_i32_s(eB * bW)
	bX = *(*int32)(unsafe.Add(a, uint32(v)+28))
	co = base.I64_extend_i32_s(bX << (uint(P) % 32))
	by = base.I64_extend_i32_s(bU)
	a3 = base.I64_extend_i32_s(ew)
	a4 = base.I64_extend_i32_s(bX * bW)
	cp = base.I64_extend_i32_s(bX)
	g4 = E*W + a3*a3 + F*X + a4*cp + ak*base.I64_extend_i32_s(bV<<(uint(P)%32)) + G*aD
	al = 33554432
	g5 = g4 + al
	am = 26
	g6 = E*X + aC*cn + by*F + ak*co + G*aj + g5>>(uint(am)%64)
	a5 = 16777216
	g7 = g6 + a5
	a6 = 25
	g8 = W*cn + X*aC + aD*E + aj*F + ak*bx + G*co + g7>>(uint(a6)%64)
	g9 = g8 + al
	a7 = 4227858432
	oe = g8 - g9&a7
	*(*uint32)(unsafe.Add(a, uint32(u)+24)) = uint32(oe)
	ha = base.I64_extend_i32_s(ex)
	cq = base.I64_extend_i32_s(bV * eA)
	cr = base.I64_extend_i32_s(ev << (uint(P) % 32))
	hb = base.I64_extend_i32_s(ey)
	hc = base.I64_extend_i32_s(bU*bW)*by + hb*hb + cq*cr + W*a4 + ak*aC + E*G
	hd = hc + al
	he = aD*cq + F*ha + X*a4 + ak*W + G*a3 + hd>>(uint(am)%64)
	hf = he + a5
	hg = F*a3 + E*ha + cq*aj + aD*a4 + ak*cr + G*W + hf>>(uint(a6)%64)
	hh = hg + al
	of = hg - hh&a7
	*(*uint32)(unsafe.Add(a, uint32(u)+8)) = uint32(of)
	hi = aC*by + X*W + E*aj + F*cp + G*bx + g9>>(uint(am)%64)
	hj = hi + a5
	a8 = 4261412864
	og = hi - hj&a8
	*(*uint32)(unsafe.Add(a, uint32(u)+28)) = uint32(og)
	hk = F*cn + E*a3 + aj*a4 + ak*aD + G*X + hh>>(uint(am)%64)
	hl = hk + a5
	oh = hk - hl&a8
	*(*uint32)(unsafe.Add(a, uint32(u)+12)) = uint32(oh)
	hm = base.I64_extend_i32_s(eB)
	hn = aj*aC + X*X + W*aD + E*co + F*bx + G*hm + hj>>(uint(a6)%64)
	ho = hn + al
	oi = hn - ho&a7
	*(*uint32)(unsafe.Add(a, uint32(u)+32)) = uint32(oi)
	hp = -67108864
	hq = g4 - g5&hp + hl>>(uint(a6)%64)
	hr = hq + al
	oj = g6 - g7&a8 + int64(uint64(hr)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u)+20)) = uint32(oj)
	ok = hq - hr&a7
	*(*uint32)(unsafe.Add(a, uint32(u)+16)) = uint32(ok)
	hs = W*aj + by*cr + aC*cp + E*bx + F*hm + ho>>(uint(am)%64)
	ht = hs + a5
	ol = hs - ht&a8
	*(*uint32)(unsafe.Add(a, uint32(u)+36)) = uint32(ol)
	hu = hc - hd&hp + ht>>(uint(a6)%64)*19
	hv = hu + al
	om = he - hf&a8 + int64(uint64(hv)>>(uint(am)%64))
	*(*uint32)(unsafe.Add(a, uint32(u)+4)) = uint32(om)
	on = hu - hv&a7
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(on)
	eC = *(*int32)(unsafe.Add(a, uint32(c)+224))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eC + eD
	eE = *(*int32)(unsafe.Add(a, uint32(c)+228))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = eE + eF
	eG = *(*int32)(unsafe.Add(a, uint32(c)+232))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = eG + eH
	eI = *(*int32)(unsafe.Add(a, uint32(c)+236))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = eI + eJ
	eK = *(*int32)(unsafe.Add(a, uint32(c)+240))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = eK + eL
	eM = *(*int32)(unsafe.Add(a, uint32(c)+244))
	eN = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = eM + eN
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = eN - eM
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = eL - eK
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = eH - eG
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = eF - eE
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = eD - eC
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = eJ - eI
	eO = *(*int32)(unsafe.Add(a, uint32(c)+248))
	eP = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eO + eP
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+252))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = eQ + eR
	eS = *(*int32)(unsafe.Add(a, uint32(c)+256))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = eS + eT
	eU = *(*int32)(unsafe.Add(a, uint32(c)+260))
	eV = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = eU + eV
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = eV - eU
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = eT - eS
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = eR - eQ
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = eP - eO
	Fn15398(m, c+272, c+32, c+80)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eX = mo - eW
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eX
	mp = *(*int32)(unsafe.Add(a, uint32(c)+52))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+100))
	eZ = mp - eY
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eZ
	mq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	e1 = mq - e0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	e3 = mr - e2
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = e3
	ms = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	e5 = ms - e4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e5
	mt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	e7 = mt - e6
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e7
	mu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	e9 = mu - e8
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e9
	mv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+108))
	fb = mv - fa
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fb
	mw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fc = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fd = mw - fc
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fd
	mx = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+116))
	ff = mx - fe
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ff
	k = c + 224
	fg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = 1
	Y = base.I64_extend_i32_s(fg << (uint(Q) % 32))
	cs = base.I64_extend_i32_s(fg)
	fh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = base.I64_extend_i32_s(fh)
	fi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aE = base.I64_extend_i32_s(fi << (uint(Q) % 32))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aF = base.I64_extend_i32_s(bY << (uint(Q) % 32))
	fj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = base.I64_extend_i32_s(fj << (uint(Q) % 32))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	an = base.I64_extend_i32_s(bZ)
	fk = *(*int32)(unsafe.Add(a, uint32(k)))
	I = base.I64_extend_i32_s(fk << (uint(Q) % 32))
	fl = *(*int32)(unsafe.Add(a, uint32(k)+32))
	fm = 19
	ao = base.I64_extend_i32_s(fl * fm)
	bz = base.I64_extend_i32_s(fl)
	fn = *(*int32)(unsafe.Add(a, uint32(k)+36))
	b0 = 38
	J = base.I64_extend_i32_s(fn * b0)
	b1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	ct = base.I64_extend_i32_s(b1 << (uint(Q) % 32))
	bA = base.I64_extend_i32_s(bY)
	a9 = base.I64_extend_i32_s(fi)
	ba = base.I64_extend_i32_s(b1 * b0)
	cu = base.I64_extend_i32_s(b1)
	hw = H*Y + a9*a9 + I*Z + ba*cu + ao*base.I64_extend_i32_s(bZ<<(uint(Q)%32)) + J*aF
	ap = 33554432
	hx = hw + ap
	aq = 26
	hy = H*Z + aE*cs + bA*I + ao*ct + J*an + hx>>(uint(aq)%64)
	bb = 16777216
	hz = hy + bb
	bc = 25
	hA = Y*cs + Z*aE + aF*H + an*I + ao*bz + J*ct + hz>>(uint(bc)%64)
	hB = hA + ap
	bd = 4227858432
	oo = hA - hB&bd
	*(*uint32)(unsafe.Add(a, uint32(k)+24)) = uint32(oo)
	hC = base.I64_extend_i32_s(fj)
	cv = base.I64_extend_i32_s(bZ * fm)
	cw = base.I64_extend_i32_s(fh << (uint(Q) % 32))
	hD = base.I64_extend_i32_s(fk)
	hE = base.I64_extend_i32_s(bY*b0)*bA + hD*hD + cv*cw + Y*ba + ao*aE + H*J
	hF = hE + ap
	hG = aF*cv + I*hC + Z*ba + ao*Y + J*a9 + hF>>(uint(aq)%64)
	hH = hG + bb
	hI = I*a9 + H*hC + cv*an + aF*ba + ao*cw + J*Y + hH>>(uint(bc)%64)
	hJ = hI + ap
	op = hI - hJ&bd
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(op)
	hK = aE*bA + Z*Y + H*an + I*cu + J*bz + hB>>(uint(aq)%64)
	hL = hK + bb
	be = 4261412864
	oq = hK - hL&be
	*(*uint32)(unsafe.Add(a, uint32(k)+28)) = uint32(oq)
	hM = I*cs + H*a9 + an*ba + ao*aF + J*Z + hJ>>(uint(aq)%64)
	hN = hM + bb
	or = hM - hN&be
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(or)
	hO = base.I64_extend_i32_s(fn)
	hP = an*aE + Z*Z + Y*aF + H*ct + I*bz + J*hO + hL>>(uint(bc)%64)
	hQ = hP + ap
	os = hP - hQ&bd
	*(*uint32)(unsafe.Add(a, uint32(k)+32)) = uint32(os)
	hR = -67108864
	hS = hw - hx&hR + hN>>(uint(bc)%64)
	hT = hS + ap
	ot = hy - hz&be + int64(uint64(hT)>>(uint(aq)%64))
	*(*uint32)(unsafe.Add(a, uint32(k)+20)) = uint32(ot)
	ou = hS - hT&bd
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(ou)
	hU = Y*an + bA*cw + aE*cu + H*bz + I*hO + hQ>>(uint(aq)%64)
	hV = hU + bb
	ov = hU - hV&be
	*(*uint32)(unsafe.Add(a, uint32(k)+36)) = uint32(ov)
	hW = hE - hF&hR + hV>>(uint(bc)%64)*19
	hX = hW + ap
	ow = hG - hH&be + int64(uint64(hX)>>(uint(aq)%64))
	*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(ow)
	ox = hW - hX&bd
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(ox)
	l = c + 176
	fo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = 1
	aa = base.I64_extend_i32_s(fo << (uint(R) % 32))
	cx = base.I64_extend_i32_s(fo)
	fp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ab = base.I64_extend_i32_s(fp)
	fq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = base.I64_extend_i32_s(fq << (uint(R) % 32))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aH = base.I64_extend_i32_s(b2 << (uint(R) % 32))
	fr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = base.I64_extend_i32_s(fr << (uint(R) % 32))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ar = base.I64_extend_i32_s(b3)
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	L = base.I64_extend_i32_s(fs << (uint(R) % 32))
	ft = *(*int32)(unsafe.Add(a, uint32(l)+32))
	fu = 19
	as = base.I64_extend_i32_s(ft * fu)
	bB = base.I64_extend_i32_s(ft)
	fv = *(*int32)(unsafe.Add(a, uint32(l)+36))
	b4 = 38
	N = base.I64_extend_i32_s(fv * b4)
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cy = base.I64_extend_i32_s(b5 << (uint(R) % 32))
	bC = base.I64_extend_i32_s(b2)
	bf = base.I64_extend_i32_s(fq)
	bg = base.I64_extend_i32_s(b5 * b4)
	cz = base.I64_extend_i32_s(b5)
	hY = K*aa + bf*bf + L*ab + bg*cz + as*base.I64_extend_i32_s(b3<<(uint(R)%32)) + N*aH
	at = 33554432
	hZ = hY + at
	au = 26
	h0 = K*ab + aG*cx + bC*L + as*cy + N*ar + hZ>>(uint(au)%64)
	bh = 16777216
	h1 = h0 + bh
	bi = 25
	h2 = aa*cx + ab*aG + aH*K + ar*L + as*bB + N*cy + h1>>(uint(bi)%64)
	h3 = h2 + at
	bj = 4227858432
	oy = h2 - h3&bj
	*(*uint32)(unsafe.Add(a, uint32(l)+24)) = uint32(oy)
	h4 = base.I64_extend_i32_s(fr)
	cA = base.I64_extend_i32_s(b3 * fu)
	cB = base.I64_extend_i32_s(fp << (uint(R) % 32))
	h5 = base.I64_extend_i32_s(fs)
	h6 = base.I64_extend_i32_s(b2*b4)*bC + h5*h5 + cA*cB + aa*bg + as*aG + K*N
	h7 = h6 + at
	h8 = aH*cA + L*h4 + ab*bg + as*aa + N*bf + h7>>(uint(au)%64)
	h9 = h8 + bh
	ia = L*bf + K*h4 + cA*ar + aH*bg + as*cB + N*aa + h9>>(uint(bi)%64)
	ib = ia + at
	oz = ia - ib&bj
	*(*uint32)(unsafe.Add(a, uint32(l)+8)) = uint32(oz)
	ic = aG*bC + ab*aa + K*ar + L*cz + N*bB + h3>>(uint(au)%64)
	id = ic + bh
	bk = 4261412864
	oA = ic - id&bk
	*(*uint32)(unsafe.Add(a, uint32(l)+28)) = uint32(oA)
	ie = L*cx + K*bf + ar*bg + as*aH + N*ab + ib>>(uint(au)%64)
	ig = ie + bh
	oB = ie - ig&bk
	*(*uint32)(unsafe.Add(a, uint32(l)+12)) = uint32(oB)
	ih = base.I64_extend_i32_s(fv)
	ii = ar*aG + ab*ab + aa*aH + K*cy + L*bB + N*ih + id>>(uint(bi)%64)
	ij = ii + at
	oC = ii - ij&bj
	*(*uint32)(unsafe.Add(a, uint32(l)+32)) = uint32(oC)
	ik = -67108864
	il = hY - hZ&ik + ig>>(uint(bi)%64)
	im = il + at
	oD = h0 - h1&bk + int64(uint64(im)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(l)+20)) = uint32(oD)
	oE = il - im&bj
	*(*uint32)(unsafe.Add(a, uint32(l)+16)) = uint32(oE)
	in = aa*ar + bC*cB + aG*cz + K*bB + L*ih + ij>>(uint(au)%64)
	io = in + bh
	oF = in - io&bk
	*(*uint32)(unsafe.Add(a, uint32(l)+36)) = uint32(oF)
	ip = h6 - h7&ik + io>>(uint(bi)%64)*19
	iq = ip + at
	oG = h8 - h9&bk + int64(uint64(iq)>>(uint(au)%64))
	*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(oG)
	oH = ip - iq&bj
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(oH)
	y = 121666
	ir = base.I64_extend_i32_s(fb) * y
	is = base.I64_extend_i32_s(eZ) * y
	bl = 16777216
	it = is + bl
	bm = 25
	iu = base.I64_extend_i32_s(eX)*y + it>>(uint(bm)%64)
	bn = 33554432
	iv = iu + bn
	bo = 26
	iw = ir + bl
	bp = 4261412864
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = fa + base.I32_wrap_i64(ir+int64(uint64(iv)>>(uint(bo)%64))-iw&bp)
	bq = 4227858432
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = eW + base.I32_wrap_i64(iu-iv&bq)
	ix = base.I64_extend_i32_s(e7) * y
	iy = ix + bl
	iz = base.I64_extend_i32_s(e9)*y + iy>>(uint(bm)%64)
	iA = iz + bn
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = eY + base.I32_wrap_i64(int64(uint64(iA)>>(uint(bo)%64))+is-it&bp)
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = e8 + base.I32_wrap_i64(iz-iA&bq)
	iB = base.I64_extend_i32_s(e3) * y
	iC = iB + bl
	iD = base.I64_extend_i32_s(e5)*y + iC>>(uint(bm)%64)
	iE = iD + bn
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = e6 + base.I32_wrap_i64(int64(uint64(iE)>>(uint(bo)%64))+ix-iy&bp)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e4 + base.I32_wrap_i64(iD-iE&bq)
	iF = base.I64_extend_i32_s(fd)*y + iw>>(uint(bm)%64)
	iG = iF + bn
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = fc + base.I32_wrap_i64(iF-iG&bq)
	iH = base.I64_extend_i32_s(ff) * y
	iI = iH + bl
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = fe + base.I32_wrap_i64(int64(uint64(iG)>>(uint(bo)%64))+iH-iI&bp)
	iJ = iI>>(uint(bm)%64)*19 + base.I64_extend_i32_s(e1)*y
	iK = iJ + bn
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e2 + base.I32_wrap_i64(iB-iC&bp+int64(uint64(iK)>>(uint(bo)%64)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e0 + base.I32_wrap_i64(iJ-iK&bq)
	fw = c + 224
	Fn15398(m, c+128, c+320, fw)
	a = m.M
	Fn15398(m, fw, c+32, c+80)
	a = m.M
	fx = br - 1
	if fx != -1 {
		br = fx
		cO = db
		goto q
	}
	b6 = c + 224
	Fn15400(m, b6, b6)
	a = m.M
	p = c + 272
	Fn15398(m, p, p, b6)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(p)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	b8 = 19
	w = 25
	x = 26
	aI = ((fy+(fz+(fA+(fB+(fC+(fD+(fE+(fF+(fG+(b7*b8+16777216)>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32))>>(uint(w)%32))>>(uint(x)%32)+b7)>>(uint(w)%32)*b8 + fG
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aI)
	fH = 16
	my = int32(uint32(aI) >> (uint(fH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(my)
	fI = 8
	mz = int32(uint32(aI) >> (uint(fI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(mz)
	aJ = fF + aI>>(uint(x)%32)
	mA = int32(uint32(aJ) >> 14)
	*(*uint8)(unsafe.Add(a, uint32(l3)+5)) = uint8(mA)
	b9 = 6
	mB = int32(uint32(aJ) >> (uint(b9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+4)) = uint8(mB)
	fJ = 24
	bs = 3
	ca = 2
	mC = int32(uint32(aI)>>(uint(fJ)%32))&bs | aJ<<(uint(ca)%32)
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(mC)
	aK = fE + aJ>>(uint(w)%32)
	fK = 13
	mD = int32(uint32(aK) >> (uint(fK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(mD)
	cb = 5
	mE = int32(uint32(aK) >> (uint(cb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+7)) = uint8(mE)
	mF = aK<<(uint(bs)%32) | int32(uint32(aJ&29360128)>>22)
	*(*uint8)(unsafe.Add(a, uint32(l3)+6)) = uint8(mF)
	aL = fD + aK>>(uint(x)%32)
	mG = int32(uint32(aL) >> 11)
	*(*uint8)(unsafe.Add(a, uint32(l3)+11)) = uint8(mG)
	mH = int32(uint32(aL) >> (uint(bs) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+10)) = uint8(mH)
	fL = 21
	mI = aL<<(uint(cb)%32) | int32(uint32(aK&65011712)>>(uint(fL)%32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+9)) = uint8(mI)
	aM = fC + aL>>(uint(w)%32)
	fM = 18
	mJ = int32(uint32(aM) >> (uint(fM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+15)) = uint8(mJ)
	fN = 10
	mK = int32(uint32(aM) >> (uint(fN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+14)) = uint8(mK)
	mL = int32(uint32(aM) >> (uint(ca) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+13)) = uint8(mL)
	aN = fB + aM>>(uint(x)%32)
	*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(aN)
	mM = aM<<(uint(b9)%32) | int32(uint32(aL&33030144)>>(uint(b8)%32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+12)) = uint8(mM)
	mN = int32(uint32(aN) >> (uint(fH) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+18)) = uint8(mN)
	mO = int32(uint32(aN) >> (uint(fI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+17)) = uint8(mO)
	aO = fA + aN>>(uint(w)%32)
	mP = int32(uint32(aO) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(l3)+21)) = uint8(mP)
	mQ = int32(uint32(aO) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(l3)+20)) = uint8(mQ)
	fO = 1
	mR = int32(uint32(aN)>>(uint(fJ)%32))&fO | aO<<(uint(fO)%32)
	*(*uint8)(unsafe.Add(a, uint32(l3)+19)) = uint8(mR)
	aP = fz + aO>>(uint(x)%32)
	mS = int32(uint32(aP) >> (uint(fK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(mS)
	mT = int32(uint32(aP) >> (uint(cb) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+23)) = uint8(mT)
	mU = aP<<(uint(bs)%32) | int32(uint32(aO&58720256)>>23)
	*(*uint8)(unsafe.Add(a, uint32(l3)+22)) = uint8(mU)
	aQ = fy + aP>>(uint(w)%32)
	mV = int32(uint32(aQ) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(l3)+27)) = uint8(mV)
	fP = 4
	mW = int32(uint32(aQ) >> (uint(fP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+26)) = uint8(mW)
	mX = aQ<<(uint(fP)%32) | int32(uint32(aP&31457280)>>(uint(fL)%32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+25)) = uint8(mX)
	bt = b7 + aQ>>(uint(x)%32)
	mY = int32(uint32(bt) >> (uint(fN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+30)) = uint8(mY)
	mZ = int32(uint32(bt) >> (uint(ca) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+29)) = uint8(mZ)
	m0 = int32(uint32(bt&33292288) >> (uint(fM) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l3)+31)) = uint8(m0)
	m1 = bt<<(uint(b9)%32) | int32(uint32(aQ&66060288)>>20)
	*(*uint8)(unsafe.Add(a, uint32(l3)+28)) = uint8(m1)
	Fn15911(m, c, 32)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	fQ = 0
	aR = fQ
	fR = fQ
r:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[94]))))
	fS = l3 + aR
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[95]))))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(fS+1))))
	fT = fR | (m3 ^ m4) | (m5 ^ m6)
	fU = aR + 2
	if 32 != fU {
		aR = fU
		fR = fT
		goto r
	}
	m.G0 = c + 368
	if fT != 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	Fn15027(m, 8974365, 146, 8407099)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	fV = 0
	Fn15028(m, 57, 164, fV, fV)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	return 0
j:
	fY = -1
	goto k
l:
	fZ = fY
	goto m
o:
	l9 = -1
	goto p
}
func Fn17918(m *base.Module, l0 int32, l1 int32, l2 int32) {
	i := m.M
	var jr, js, jt, ju, jv, jw, jx, jy, j, fE, cE, ah, ai, bi, bj, bk int32
	var bl, cF, cG, k, l, h, ab, cH, aj, cI, bb, d, fF, b, fG, cJ int32
	var cK, bm, a, fH, cL, bc, cM, cN, fI, fJ, cO, bd, cP, cQ, cR, e int32
	var bn, fK, fL, bo, fM, f, fN, cS, bp, fO, bq, fP, cT, ak, cU, br int32
	var fQ, fR, cV, bs, fS, bt, fT, fU, cW, bu, fV, bv, fW, fX, cX, ac int32
	var fY, cY, al, fZ, f0, cZ, bw, f1, bx, f2, f3, c0, by, f4, bz, f5 int32
	var c1, ad, f6, f7, c2, bA, f8, bB, f9, ga, c3, bC, gb, bD, gc, c4 int32
	var n, c, c5, g, o, gd, c6, p, ge, gf, gg, c7, bE, gh, bF, gi int32
	var gj, c8, bG, gk, bH, gl, c9, q, gm, gn, da, bI, gp, bJ, gq, gr int32
	var db, bK, gs, bL, gt, dc, r, dd, s, gu, de, t, gv, gw, gx, df int32
	var bM, gy, bN, dg, u, gz, gA, dh, bO, gB, be, gC, gD, di, bP, gE int32
	var am, gF, gG, gH, dj, bQ, gI, gJ, an, gK, dk, v, dl, w, gL, dm int32
	var x, gM, dn, y, gN, do, dp, bR, gO, gP, ao, gQ, dq, dr, bS, gR int32
	var gS, ap, gT, ds, dt, bT, gU, gV, aq, gW, gX, du, dv, bU, gY, gZ int32
	var ar, g0, dw, z, dx, A, g1, dy, B, g2, dz, C, g3, dA, dB, bV int32
	var g4, g5, as, g6, dC, dD, bW, g7, g8, at, g9, dE, dF, bX, ha, hb int32
	var au, hc, hd, dG, dH, bY, he, hf, av, hg, dI, D, dJ, E, hh, dK int32
	var F, hi, dL, G, hj, dM, dN, bZ, hk, hl, aw, hm, dO, dP, b0, hn int32
	var ho, ax, hp, dQ, dR, b1, hq, hr, ay, hs, ht, dS, dT, b2, hu, hv int32
	var az, hw, dU, H, dV, I, hx, dW, J, hy, dX, K, hz, dY, dZ, b3 int32
	var hA, hB, aA, hC, d0, d1, b4, hD, hE, aB, hF, d2, d3, b5, hG, hH int32
	var aC, hI, hJ, d4, d5, b6, hK, aD, hL, d6, L, d7, N, hM, d8, O int32
	var hN, d9, P, hO, ea, eb, b7, hP, aE, hQ, ec, ed, b8, hR, aF, hS int32
	var ee, ef, b9, hT, aG, hU, hV, eg, eh, ca, hW, aH, hX, ei, Q, ej int32
	var R, hY, ek, S, hZ, el, T, h0, em, en, cb, h1, aI, h2, eo, ep int32
	var cc, h3, aJ, h4, eq, er, cd, h5, aK, h6, h7, es, et, ce, h8, aL int32
	var h9, eu, U, ev, V, ia, ew, W, ib, ex, X, ic, ey, ez, cf, id int32
	var aM, ie, eA, eB, cg, ig, aN, ih, eC, eD, ch, ii, aO, ij, ik, eE int32
	var eF, ci, il, aP, im, eG, Y, eH, ae, in, eI, Z, io, eJ, aa, ip int32
	var eK, eL, cj, iq, aQ, ir, eM, eN, ck, is, aR, it, eO, eP, cl, iu int32
	var aS, iv, iw, eQ, eR, cm, ix, aT, iy, eS, af, eT, aU, iz, eU, aV int32
	var iA, eV, ag, iB, eW, eX, cn, iC, aW, iD, eY, eZ, co, iE, aX, iF int32
	var e0, e1, cp, iG, aY, iH, iI, e2, e3, cq, iJ, aZ, iK, e4, a0, e5 int32
	var bf, iL, e6, bg, iM, e7, a1, iN, e8, e9, cr, iO, a2, iP, fa, fb int32
	var cs, iQ, a3, iR, fc, fd, ct, iS, a4, iT, iU, fe, ff, cu, iV, a5 int32
	var iW, fg, bh, fh, iX, iY, fi, cv, iZ, fj, cw, i0, fk, fl, cx, i1 int32
	var a6, i2, fm, fn, cy, i3, a7, i4, fo, fp, cz, i5, a8, i6, i7, fq int32
	var fr, cA, i8, a9, i9, ja, fs, ft, cB, fu, jb, fv, jc, jd, je, ba int32
	var jf, fw, fx, cC, jg, fy, jh, ji, jj, cD, jk, fz, fA, fB, jl, fC int32
	var jm, jn, jo, fD, jp, jq int32
	if l2 != 0 {
		jr = *(*int32)(unsafe.Add(i, uint32(l0)+28))
		js = *(*int32)(unsafe.Add(i, uint32(l0)+24))
		jt = *(*int32)(unsafe.Add(i, uint32(l0)+20))
		ju = *(*int32)(unsafe.Add(i, uint32(l0)+16))
		jv = *(*int32)(unsafe.Add(i, uint32(l0)+12))
		jw = *(*int32)(unsafe.Add(i, uint32(l0)+8))
		jx = *(*int32)(unsafe.Add(i, uint32(l0)+4))
		jy = *(*int32)(unsafe.Add(i, uint32(l0)))
		j = l1
		fE = l2
		cE = jv
		ah = ju
		ai = jy
		bi = js
		bj = jt
		bk = jw
		bl = jx
		cF = jr
		for {
			cG = *(*int32)(unsafe.Add(i, uint32(j+48)))
			k = 16
			l = -16711936
			h = 8
			ab = int32(uint32((cG^base.I32_rotr(cG, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cG, h)
			cH = *(*int32)(unsafe.Add(i, uint32(j+32)))
			aj = int32(uint32((cH^base.I32_rotr(cH, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cH, h)
			cI = *(*int32)(unsafe.Add(i, uint32(j+k)))
			bb = int32(uint32((cI^base.I32_rotr(cI, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cI, h)
			d = 12
			fF = base.I32_rotl(ai, d)
			b = 7
			fG = base.I32_rotl(fF+ah+2043430169, b)
			cJ = *(*int32)(unsafe.Add(i, uint32(j)))
			cK = int32(uint32((cJ^base.I32_rotr(cJ, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cJ, h)
			bm = ai ^ bl ^ bk + cE + (fG ^ fF) + (bb ^ cK)
			a = 9
			fH = base.I32_rotl(bm, a)
			cL = *(*int32)(unsafe.Add(i, uint32(j+24)))
			bc = int32(uint32((cL^base.I32_rotr(cL, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cL, h)
			cM = *(*int32)(unsafe.Add(i, uint32(j+h)))
			cN = int32(uint32((cM^base.I32_rotr(cM, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cM, h)
			fI = base.I32_rotl(bl, a)
			fJ = base.I32_rotl(ai, a)
			cO = *(*int32)(unsafe.Add(i, uint32(j+20)))
			bd = int32(uint32((cO^base.I32_rotr(cO, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cO, h)
			cP = *(*int32)(unsafe.Add(i, uint32(j+4)))
			cQ = int32(uint32((cP^base.I32_rotr(cP, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cP, h)
			cR = fG + cF + (ah ^ bj ^ bi) + cK
			e = 17
			bn = base.I32_rotl(cR, e) ^ base.I32_rotl(cR, a) ^ cR
			fK = base.I32_rotl(bm, d)
			fL = base.I32_rotl(bn+fK-208106958, b)
			bo = fI ^ ai ^ bm + bk + (bd ^ cQ) + (fL ^ fK)
			fM = base.I32_rotl(bo, d)
			f = 19
			fN = base.I32_rotl(bj, f)
			cS = cQ + bi + (fN ^ ah ^ bn) + fL
			bp = base.I32_rotl(cS, e) ^ base.I32_rotl(cS, a) ^ cS
			fO = base.I32_rotl(fM+bp-416213915, b)
			bq = bc ^ cN + fI + (bm ^ fJ ^ bo) + (fO ^ fM)
			fP = base.I32_rotl(bo, a)
			cT = *(*int32)(unsafe.Add(i, uint32(j+28)))
			ak = int32(uint32((cT^base.I32_rotr(cT, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cT, h)
			cU = *(*int32)(unsafe.Add(i, uint32(j+d)))
			br = int32(uint32((cU^base.I32_rotr(cU, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cU, h)
			fQ = base.I32_rotl(bq, d)
			fR = base.I32_rotl(ah, f)
			cV = cN + fN + (bn ^ fR ^ bp) + fO
			bs = base.I32_rotl(cV, e) ^ base.I32_rotl(cV, a) ^ cV
			fS = base.I32_rotl(fQ+bs-832427829, b)
			bt = ak ^ br + fJ + (bo ^ fH ^ bq) + (fS ^ fQ)
			fT = base.I32_rotl(bt, d)
			fU = base.I32_rotl(bn, f)
			cW = fR + br + (bp ^ fU ^ bs) + fS
			bu = base.I32_rotl(cW, e) ^ base.I32_rotl(cW, a) ^ cW
			fV = base.I32_rotl(fT+bu-1664855657, b)
			bv = aj ^ bb + fH + (bq ^ fP ^ bt) + (fV ^ fT)
			fW = base.I32_rotl(bv, a)
			fX = base.I32_rotl(bq, a)
			cX = *(*int32)(unsafe.Add(i, uint32(j+40)))
			ac = int32(uint32((cX^base.I32_rotr(cX, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cX, h)
			fY = base.I32_rotl(bt, a)
			cY = *(*int32)(unsafe.Add(i, uint32(j+36)))
			al = int32(uint32((cY^base.I32_rotr(cY, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(cY, h)
			fZ = base.I32_rotl(bv, d)
			f0 = base.I32_rotl(bp, f)
			cZ = fU + bb + (bs ^ f0 ^ bu) + fV
			bw = base.I32_rotl(cZ, e) ^ base.I32_rotl(cZ, a) ^ cZ
			f1 = base.I32_rotl(fZ+bw+965255983, b)
			bx = al ^ bd + fP + (bt ^ fX ^ bv) + (f1 ^ fZ)
			f2 = base.I32_rotl(bx, d)
			f3 = base.I32_rotl(bs, f)
			c0 = f0 + bd + (bu ^ f3 ^ bw) + f1
			by = base.I32_rotl(c0, e) ^ base.I32_rotl(c0, a) ^ c0
			f4 = base.I32_rotl(f2+by+1930511966, b)
			bz = fX + (ac ^ bc) + (bv ^ fY ^ bx) + (f4 ^ f2)
			f5 = base.I32_rotl(bx, a)
			c1 = *(*int32)(unsafe.Add(i, uint32(j+44)))
			ad = int32(uint32((c1^base.I32_rotr(c1, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(c1, h)
			f6 = base.I32_rotl(bz, d)
			f7 = base.I32_rotl(bu, f)
			c2 = f3 + bc + (bw ^ f7 ^ by) + f4
			bA = base.I32_rotl(c2, e) ^ base.I32_rotl(c2, a) ^ c2
			f8 = base.I32_rotl(f6+bA-433943364, b)
			bB = ad ^ ak + fY + (fW ^ bx ^ bz) + (f8 ^ f6)
			f9 = base.I32_rotl(bB, d)
			ga = base.I32_rotl(bw, f)
			c3 = f7 + ak + (by ^ ga ^ bA) + f8
			bC = base.I32_rotl(c3, e) ^ base.I32_rotl(c3, a) ^ c3
			gb = base.I32_rotl(f9+bC-867886727, b)
			bD = ab ^ aj + fW + (bz ^ f5 ^ bB) + (gb ^ f9)
			gc = base.I32_rotl(bD, a)
			c4 = *(*int32)(unsafe.Add(i, uint32(j+52)))
			n = int32(uint32((c4^base.I32_rotr(c4, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(c4, h)
			c = 15
			c5 = cK ^ base.I32_rotl(n, c) ^ ak
			g = 23
			o = base.I32_rotl(br, b) ^ base.I32_rotl(c5, g) ^ base.I32_rotl(c5, c) ^ ac ^ c5
			gd = base.I32_rotl(bz, a)
			c6 = *(*int32)(unsafe.Add(i, uint32(j+56)))
			p = int32(uint32((c6^base.I32_rotr(c6, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(c6, h)
			ge = base.I32_rotl(bB, a)
			gf = base.I32_rotl(bD, d)
			gg = base.I32_rotl(by, f)
			c7 = ga + aj + (bA ^ gg ^ bC) + gb
			bE = base.I32_rotl(c7, e) ^ base.I32_rotl(c7, a) ^ c7
			gh = base.I32_rotl(gf+bE-1735773453, b)
			bF = f5 + (n ^ al) + (bB ^ gd ^ bD) + (gh ^ gf)
			gi = base.I32_rotl(bF, d)
			gj = base.I32_rotl(bA, f)
			c8 = gg + al + (bC ^ gj ^ bE) + gh
			bG = base.I32_rotl(c8, e) ^ base.I32_rotl(c8, a) ^ c8
			gk = base.I32_rotl(gi+bG+823420391, b)
			bH = gd + (p ^ ac) + (bD ^ ge ^ bF) + (gk ^ gi)
			gl = base.I32_rotl(bF, a)
			c9 = *(*int32)(unsafe.Add(i, uint32(j+60)))
			q = int32(uint32((c9^base.I32_rotr(c9, k))&l)>>(uint(h)%32)) ^ base.I32_rotr(c9, h)
			gm = base.I32_rotl(bH, d)
			gn = base.I32_rotl(bC, f)
			da = gj + ac + (bE ^ gn ^ bG) + gk
			bI = base.I32_rotl(da, e) ^ base.I32_rotl(da, a) ^ da
			gp = base.I32_rotl(gm+bI+1646840782, b)
			bJ = ge + (q ^ ad) + (bF ^ gc ^ bH) + (gp ^ gm)
			gq = base.I32_rotl(bJ, d)
			gr = base.I32_rotl(bE, f)
			db = gn + ad + (bG ^ gr ^ bI) + gp
			bK = base.I32_rotl(db, e) ^ base.I32_rotl(db, a) ^ db
			gs = base.I32_rotl(gq+bK-1001285732, b)
			bL = gc + (o ^ ab) + (bH ^ gl ^ bJ) + (gs ^ gq)
			gt = base.I32_rotl(bL, a)
			dc = cQ ^ base.I32_rotl(p, c) ^ aj
			r = base.I32_rotl(bb, b) ^ base.I32_rotl(dc, g) ^ base.I32_rotl(dc, c) ^ ad ^ dc
			dd = bb ^ base.I32_rotl(r, c) ^ ad
			s = base.I32_rotl(ak, b) ^ base.I32_rotl(dd, g) ^ base.I32_rotl(dd, c) ^ p ^ dd
			gu = base.I32_rotl(bJ, a)
			de = br ^ base.I32_rotl(o, c) ^ ac
			t = base.I32_rotl(bc, b) ^ base.I32_rotl(de, g) ^ base.I32_rotl(de, c) ^ n ^ de
			gv = base.I32_rotl(bH, a)
			gw = base.I32_rotl(bL, d)
			gx = base.I32_rotl(bG, f)
			df = gr + ab + (bI ^ gx ^ bK) + gs
			bM = base.I32_rotl(df, e) ^ base.I32_rotl(df, a) ^ df
			gy = base.I32_rotl(gw+bM-2002571463, b)
			bN = gl + (n ^ r) + (bJ ^ gv ^ bL) + (gy ^ gw)
			dg = cN ^ base.I32_rotl(q, c) ^ al
			u = base.I32_rotl(bd, b) ^ base.I32_rotl(dg, g) ^ base.I32_rotl(dg, c) ^ ab ^ dg
			gz = base.I32_rotl(bN, d)
			gA = base.I32_rotl(bI, f)
			dh = gx + n + (bK ^ gA ^ bM) + gy
			bO = base.I32_rotl(dh, e) ^ base.I32_rotl(dh, a) ^ dh
			gB = base.I32_rotl(gz+bO+289824371, b)
			be = gv + (u ^ p) + (bL ^ gu ^ bN) + (gB ^ gz)
			gC = base.I32_rotl(be, d)
			gD = base.I32_rotl(bK, f)
			di = gA + p + (bM ^ gD ^ bO) + gB
			bP = base.I32_rotl(di, e) ^ base.I32_rotl(di, a) ^ di
			gE = base.I32_rotl(gC+bP+579648742, b)
			am = gu + (t ^ q) + (bN ^ gt ^ be) + (gE ^ gC)
			gF = base.I32_rotl(bN, a)
			gG = base.I32_rotl(am, d)
			gH = base.I32_rotl(bM, f)
			dj = gD + q + (bO ^ gH ^ bP) + gE
			bQ = base.I32_rotl(dj, e) ^ base.I32_rotl(dj, a) ^ dj
			gI = 1651869049
			gJ = base.I32_rotl(gG+bQ-gI, b)
			an = gt + (s ^ o) + ((am|be)&gF | be&am) + (gJ ^ gG)
			gK = base.I32_rotl(an, a)
			dk = bd ^ base.I32_rotl(u, c) ^ ab
			v = base.I32_rotl(aj, b) ^ base.I32_rotl(dk, g) ^ base.I32_rotl(dk, c) ^ q ^ dk
			dl = aj ^ base.I32_rotl(v, c) ^ q
			w = base.I32_rotl(ad, b) ^ base.I32_rotl(dl, g) ^ base.I32_rotl(dl, c) ^ u ^ dl
			gL = base.I32_rotl(am, a)
			dm = ak ^ base.I32_rotl(s, c) ^ p
			x = base.I32_rotl(ac, b) ^ base.I32_rotl(dm, g) ^ base.I32_rotl(dm, c) ^ r ^ dm
			gM = base.I32_rotl(be, a)
			dn = bc ^ base.I32_rotl(t, c) ^ n
			y = base.I32_rotl(al, b) ^ base.I32_rotl(dn, g) ^ base.I32_rotl(dn, c) ^ o ^ dn
			gN = base.I32_rotl(an, d)
			do = base.I32_rotl(bO, f)
			dp = o + gH + (bQ&(bP^do) ^ do) + gJ
			bR = base.I32_rotl(dp, e) ^ base.I32_rotl(dp, a) ^ dp
			gO = 991229199
			gP = base.I32_rotl(gN+bR+gO, b)
			ao = gF + (r ^ v) + ((an|am)&gM | an&am) + (gP ^ gN)
			gQ = base.I32_rotl(ao, d)
			dq = base.I32_rotl(bP, f)
			dr = do + r + (bR&(bQ^dq) ^ dq) + gP
			bS = base.I32_rotl(dr, e) ^ base.I32_rotl(dr, a) ^ dr
			gR = 1982458398
			gS = base.I32_rotl(gQ+bS+gR, b)
			ap = gM + (y ^ u) + ((ao|an)&gL | an&ao) + (gS ^ gQ)
			gT = base.I32_rotl(ap, d)
			ds = base.I32_rotl(bQ, f)
			dt = dq + u + (bS&(bR^ds) ^ ds) + gS
			bT = base.I32_rotl(dt, e) ^ base.I32_rotl(dt, a) ^ dt
			gU = 330050500
			gV = base.I32_rotl(gT+bT-gU, b)
			aq = gL + (x ^ t) + ((ap|ao)&gK | ap&ao) + (gV ^ gT)
			gW = base.I32_rotl(ao, a)
			gX = base.I32_rotl(aq, d)
			du = base.I32_rotl(bR, f)
			dv = ds + t + (bT&(bS^du) ^ du) + gV
			bU = base.I32_rotl(dv, e) ^ base.I32_rotl(dv, a) ^ dv
			gY = 660100999
			gZ = base.I32_rotl(gX+bU-gY, b)
			ar = gK + (w ^ s) + ((aq|ap)&gW | aq&ap) + (gZ ^ gX)
			g0 = base.I32_rotl(ar, a)
			dw = al ^ base.I32_rotl(y, c) ^ o
			z = base.I32_rotl(ab, b) ^ base.I32_rotl(dw, g) ^ base.I32_rotl(dw, c) ^ t ^ dw
			dx = ab ^ base.I32_rotl(z, c) ^ t
			A = base.I32_rotl(q, b) ^ base.I32_rotl(dx, g) ^ base.I32_rotl(dx, c) ^ y ^ dx
			g1 = base.I32_rotl(aq, a)
			dy = ad ^ base.I32_rotl(w, c) ^ u
			B = base.I32_rotl(p, b) ^ base.I32_rotl(dy, g) ^ base.I32_rotl(dy, c) ^ v ^ dy
			g2 = base.I32_rotl(ap, a)
			dz = ac ^ base.I32_rotl(x, c) ^ r
			C = base.I32_rotl(n, b) ^ base.I32_rotl(dz, g) ^ base.I32_rotl(dz, c) ^ s ^ dz
			g3 = base.I32_rotl(ar, d)
			dA = base.I32_rotl(bS, f)
			dB = du + s + (bU&(bT^dA) ^ dA) + gZ
			bV = base.I32_rotl(dB, e) ^ base.I32_rotl(dB, a) ^ dB
			g4 = 1320201997
			g5 = base.I32_rotl(g3+bV-g4, b)
			as = gW + (z ^ v) + ((aq|ar)&g2 | aq&ar) + (g5 ^ g3)
			g6 = base.I32_rotl(as, d)
			dC = base.I32_rotl(bT, f)
			dD = dA + v + (bV&(bU^dC) ^ dC) + g5
			bW = base.I32_rotl(dD, e) ^ base.I32_rotl(dD, a) ^ dD
			g7 = 1654563303
			g8 = base.I32_rotl(g6+bW+g7, b)
			at = g2 + (C ^ y) + ((as|ar)&g1 | as&ar) + (g8 ^ g6)
			g9 = base.I32_rotl(at, d)
			dE = base.I32_rotl(bU, f)
			dF = dC + y + (bW&(bV^dE) ^ dE) + g8
			bX = base.I32_rotl(dF, e) ^ base.I32_rotl(dF, a) ^ dF
			ha = 985840690
			hb = base.I32_rotl(g9+bX-ha, b)
			au = g1 + (B ^ x) + ((at|as)&g0 | as&at) + (hb ^ g9)
			hc = base.I32_rotl(as, a)
			hd = base.I32_rotl(au, d)
			dG = base.I32_rotl(bV, f)
			dH = dE + x + (bX&(bW^dG) ^ dG) + hb
			bY = base.I32_rotl(dH, e) ^ base.I32_rotl(dH, a) ^ dH
			he = 1971681379
			hf = base.I32_rotl(hd+bY-he, b)
			av = g0 + (A ^ w) + ((au|at)&hc | au&at) + (hf ^ hd)
			hg = base.I32_rotl(av, a)
			dI = n ^ base.I32_rotl(C, c) ^ s
			D = base.I32_rotl(o, b) ^ base.I32_rotl(dI, g) ^ base.I32_rotl(dI, c) ^ x ^ dI
			dJ = o ^ base.I32_rotl(D, c) ^ x
			E = base.I32_rotl(t, b) ^ base.I32_rotl(dJ, g) ^ base.I32_rotl(dJ, c) ^ C ^ dJ
			hh = base.I32_rotl(au, a)
			dK = q ^ base.I32_rotl(A, c) ^ y
			F = base.I32_rotl(u, b) ^ base.I32_rotl(dK, g) ^ base.I32_rotl(dK, c) ^ z ^ dK
			hi = base.I32_rotl(at, a)
			dL = p ^ base.I32_rotl(B, c) ^ v
			G = base.I32_rotl(r, b) ^ base.I32_rotl(dL, g) ^ base.I32_rotl(dL, c) ^ w ^ dL
			hj = base.I32_rotl(av, d)
			dM = base.I32_rotl(bW, f)
			dN = dG + w + (bY&(bX^dM) ^ dM) + hf
			bZ = base.I32_rotl(dN, e) ^ base.I32_rotl(dN, a) ^ dN
			hk = 351604539
			hl = base.I32_rotl(hj+bZ+hk, b)
			aw = hc + (D ^ z) + ((au|av)&hi | au&av) + (hl ^ hj)
			hm = base.I32_rotl(aw, d)
			dO = base.I32_rotl(bX, f)
			dP = dM + z + (bZ&(bY^dO) ^ dO) + hl
			b0 = base.I32_rotl(dP, e) ^ base.I32_rotl(dP, a) ^ dP
			hn = 703209078
			ho = base.I32_rotl(hm+b0+hn, b)
			ax = hi + (G ^ C) + ((aw|av)&hh | av&aw) + (ho ^ hm)
			hp = base.I32_rotl(ax, d)
			dQ = base.I32_rotl(bY, f)
			dR = dO + C + (b0&(bZ^dQ) ^ dQ) + ho
			b1 = base.I32_rotl(dR, e) ^ base.I32_rotl(dR, a) ^ dR
			hq = 1406418156
			hr = base.I32_rotl(hp+b1+hq, b)
			ay = hh + (F ^ B) + ((ax|aw)&hg | ax&aw) + (hr ^ hp)
			hs = base.I32_rotl(aw, a)
			ht = base.I32_rotl(ay, d)
			dS = base.I32_rotl(bZ, f)
			dT = dQ + B + (b1&(b0^dS) ^ dS) + hr
			b2 = base.I32_rotl(dT, e) ^ base.I32_rotl(dT, a) ^ dT
			hu = 1482130984
			hv = base.I32_rotl(ht+b2-hu, b)
			az = hg + (E ^ A) + ((ay|ax)&hs | ay&ax) + (hv ^ ht)
			hw = base.I32_rotl(az, a)
			dU = r ^ base.I32_rotl(G, c) ^ w
			H = base.I32_rotl(s, b) ^ base.I32_rotl(dU, g) ^ base.I32_rotl(dU, c) ^ B ^ dU
			dV = s ^ base.I32_rotl(H, c) ^ B
			I = base.I32_rotl(x, b) ^ base.I32_rotl(dV, g) ^ base.I32_rotl(dV, c) ^ G ^ dV
			hx = base.I32_rotl(ay, a)
			dW = t ^ base.I32_rotl(E, c) ^ C
			J = base.I32_rotl(y, b) ^ base.I32_rotl(dW, g) ^ base.I32_rotl(dW, c) ^ D ^ dW
			hy = base.I32_rotl(ax, a)
			dX = u ^ base.I32_rotl(F, c) ^ z
			K = base.I32_rotl(v, b) ^ base.I32_rotl(dX, g) ^ base.I32_rotl(dX, c) ^ A ^ dX
			hz = base.I32_rotl(az, d)
			dY = base.I32_rotl(b0, f)
			dZ = dS + A + (b2&(b1^dY) ^ dY) + hv
			b3 = base.I32_rotl(dZ, e) ^ base.I32_rotl(dZ, a) ^ dZ
			hA = 1330705329
			hB = base.I32_rotl(hz+b3+hA, b)
			aA = hs + (D ^ H) + ((ay|az)&hy | ay&az) + (hB ^ hz)
			hC = base.I32_rotl(aA, d)
			d0 = base.I32_rotl(b1, f)
			d1 = dY + D + (b3&(b2^d0) ^ d0) + hB
			b4 = base.I32_rotl(d1, e) ^ base.I32_rotl(d1, a) ^ d1
			hD = 1633556638
			hE = base.I32_rotl(hC+b4-hD, b)
			aB = hy + (K ^ G) + ((aA|az)&hx | aA&az) + (hE ^ hC)
			hF = base.I32_rotl(aB, d)
			d2 = base.I32_rotl(b2, f)
			d3 = d0 + G + (b4&(b3^d2) ^ d2) + hE
			b5 = base.I32_rotl(d3, e) ^ base.I32_rotl(d3, a) ^ d3
			hG = 1027854021
			hH = base.I32_rotl(hF+b5+hG, b)
			aC = hx + (J ^ F) + ((aB|aA)&hw | aA&aB) + (hH ^ hF)
			hI = base.I32_rotl(aA, a)
			hJ = base.I32_rotl(aC, d)
			d4 = base.I32_rotl(b3, f)
			d5 = d2 + F + (b5&(b4^d4) ^ d4) + hH
			b6 = base.I32_rotl(d5, e) ^ base.I32_rotl(d5, a) ^ d5
			hK = base.I32_rotl(hJ+b6+2055708042, b)
			aD = hw + (I ^ E) + ((aC|aB)&hI | aC&aB) + (hK ^ hJ)
			hL = base.I32_rotl(aD, a)
			d6 = v ^ base.I32_rotl(K, c) ^ A
			L = base.I32_rotl(w, b) ^ base.I32_rotl(d6, g) ^ base.I32_rotl(d6, c) ^ F ^ d6
			d7 = w ^ base.I32_rotl(L, c) ^ F
			N = base.I32_rotl(B, b) ^ base.I32_rotl(d7, g) ^ base.I32_rotl(d7, c) ^ K ^ d7
			hM = base.I32_rotl(aC, a)
			d8 = x ^ base.I32_rotl(I, c) ^ G
			O = base.I32_rotl(C, b) ^ base.I32_rotl(d8, g) ^ base.I32_rotl(d8, c) ^ H ^ d8
			hN = base.I32_rotl(aB, a)
			d9 = y ^ base.I32_rotl(J, c) ^ D
			P = base.I32_rotl(z, b) ^ base.I32_rotl(d9, g) ^ base.I32_rotl(d9, c) ^ E ^ d9
			hO = base.I32_rotl(aD, d)
			ea = base.I32_rotl(b4, f)
			eb = d4 + E + (b6&(b5^ea) ^ ea) + hK
			b7 = base.I32_rotl(eb, e) ^ base.I32_rotl(eb, a) ^ eb
			hP = base.I32_rotl(hO+b7-183551212, b)
			aE = hI + (H ^ L) + ((aC|aD)&hN | aC&aD) + (hP ^ hO)
			hQ = base.I32_rotl(aE, d)
			ec = base.I32_rotl(b5, f)
			ed = ea + H + (b7&(b6^ec) ^ ec) + hP
			b8 = base.I32_rotl(ed, e) ^ base.I32_rotl(ed, a) ^ ed
			hR = base.I32_rotl(hQ+b8-367102423, b)
			aF = hN + (P ^ K) + ((aE|aD)&hM | aD&aE) + (hR ^ hQ)
			hS = base.I32_rotl(aF, d)
			ee = base.I32_rotl(b6, f)
			ef = ec + K + (b8&(b7^ee) ^ ee) + hR
			b9 = base.I32_rotl(ef, e) ^ base.I32_rotl(ef, a) ^ ef
			hT = base.I32_rotl(hS+b9-734204845, b)
			aG = hM + (O ^ J) + ((aF|aE)&hL | aF&aE) + (hT ^ hS)
			hU = base.I32_rotl(aE, a)
			hV = base.I32_rotl(aG, d)
			eg = base.I32_rotl(b7, f)
			eh = ee + J + (b9&(b8^eg) ^ eg) + hT
			ca = base.I32_rotl(eh, e) ^ base.I32_rotl(eh, a) ^ eh
			hW = base.I32_rotl(hV+ca-1468409689, b)
			aH = hL + (N ^ I) + ((aG|aF)&hU | aG&aF) + (hW ^ hV)
			hX = base.I32_rotl(aH, a)
			ei = z ^ base.I32_rotl(P, c) ^ E
			Q = base.I32_rotl(A, b) ^ base.I32_rotl(ei, g) ^ base.I32_rotl(ei, c) ^ J ^ ei
			ej = A ^ base.I32_rotl(Q, c) ^ J
			R = base.I32_rotl(F, b) ^ base.I32_rotl(ej, g) ^ base.I32_rotl(ej, c) ^ P ^ ej
			hY = base.I32_rotl(aG, a)
			ek = B ^ base.I32_rotl(N, c) ^ K
			S = base.I32_rotl(G, b) ^ base.I32_rotl(ek, g) ^ base.I32_rotl(ek, c) ^ L ^ ek
			hZ = base.I32_rotl(aF, a)
			el = C ^ base.I32_rotl(O, c) ^ H
			T = base.I32_rotl(D, b) ^ base.I32_rotl(el, g) ^ base.I32_rotl(el, c) ^ I ^ el
			h0 = base.I32_rotl(aH, d)
			em = base.I32_rotl(b8, f)
			en = eg + I + (ca&(b9^em) ^ em) + hW
			cb = base.I32_rotl(en, e) ^ base.I32_rotl(en, a) ^ en
			h1 = base.I32_rotl(h0+cb+1358147919, b)
			aI = hU + (Q ^ L) + ((aG|aH)&hZ | aG&aH) + (h1 ^ h0)
			h2 = base.I32_rotl(aI, d)
			eo = base.I32_rotl(b9, f)
			ep = em + L + (cb&(ca^eo) ^ eo) + h1
			cc = base.I32_rotl(ep, e) ^ base.I32_rotl(ep, a) ^ ep
			h3 = base.I32_rotl(h2+cc-1578671458, b)
			aJ = hZ + (T ^ P) + ((aI|aH)&hY | aI&aH) + (h3 ^ h2)
			h4 = base.I32_rotl(aJ, d)
			eq = base.I32_rotl(ca, f)
			er = eo + P + (cc&(cb^eq) ^ eq) + h3
			cd = base.I32_rotl(er, e) ^ base.I32_rotl(er, a) ^ er
			h5 = base.I32_rotl(h4+cd+1137624381, b)
			aK = hY + (S ^ O) + ((aJ|aI)&hX | aI&aJ) + (h5 ^ h4)
			h6 = base.I32_rotl(aI, a)
			h7 = base.I32_rotl(aK, d)
			es = base.I32_rotl(cb, f)
			et = eq + O + (cd&(cc^es) ^ es) + h5
			ce = base.I32_rotl(et, e) ^ base.I32_rotl(et, a) ^ et
			h8 = base.I32_rotl(h7+ce-2019718534, b)
			aL = hX + (R ^ N) + ((aK|aJ)&h6 | aK&aJ) + (h8 ^ h7)
			h9 = base.I32_rotl(aL, a)
			eu = D ^ base.I32_rotl(T, c) ^ I
			U = base.I32_rotl(E, b) ^ base.I32_rotl(eu, g) ^ base.I32_rotl(eu, c) ^ O ^ eu
			ev = E ^ base.I32_rotl(U, c) ^ O
			V = base.I32_rotl(J, b) ^ base.I32_rotl(ev, g) ^ base.I32_rotl(ev, c) ^ T ^ ev
			ia = base.I32_rotl(aK, a)
			ew = F ^ base.I32_rotl(R, c) ^ P
			W = base.I32_rotl(K, b) ^ base.I32_rotl(ew, g) ^ base.I32_rotl(ew, c) ^ Q ^ ew
			ib = base.I32_rotl(aJ, a)
			ex = G ^ base.I32_rotl(S, c) ^ L
			X = base.I32_rotl(H, b) ^ base.I32_rotl(ex, g) ^ base.I32_rotl(ex, c) ^ N ^ ex
			ic = base.I32_rotl(aL, d)
			ey = base.I32_rotl(cc, f)
			ez = es + N + (ce&(cd^ey) ^ ey) + h8
			cf = base.I32_rotl(ez, e) ^ base.I32_rotl(ez, a) ^ ez
			id = base.I32_rotl(ic+cf+255530229, b)
			aM = h6 + (U ^ Q) + ((aK|aL)&ib | aK&aL) + (id ^ ic)
			ie = base.I32_rotl(aM, d)
			eA = base.I32_rotl(cd, f)
			eB = ey + Q + (cf&(ce^eA) ^ eA) + id
			cg = base.I32_rotl(eB, e) ^ base.I32_rotl(eB, a) ^ eB
			ig = base.I32_rotl(ie+cg+511060458, b)
			aN = ib + (X ^ T) + ((aM|aL)&ia | aL&aM) + (ig ^ ie)
			ih = base.I32_rotl(aN, d)
			eC = base.I32_rotl(ce, f)
			eD = eA + T + (cg&(cf^eC) ^ eC) + ig
			ch = base.I32_rotl(eD, e) ^ base.I32_rotl(eD, a) ^ eD
			ii = base.I32_rotl(ih+ch+1022120916, b)
			aO = ia + (W ^ S) + ((aN|aM)&h9 | aN&aM) + (ii ^ ih)
			ij = base.I32_rotl(aM, a)
			ik = base.I32_rotl(aO, d)
			eE = base.I32_rotl(cf, f)
			eF = eC + S + (ch&(cg^eE) ^ eE) + ii
			ci = base.I32_rotl(eF, e) ^ base.I32_rotl(eF, a) ^ eF
			il = base.I32_rotl(ik+ci+2044241832, b)
			aP = h9 + (V ^ R) + ((aO|aN)&ij | aO&aN) + (il ^ ik)
			im = base.I32_rotl(aP, a)
			eG = H ^ base.I32_rotl(X, c) ^ N
			Y = base.I32_rotl(I, b) ^ base.I32_rotl(eG, g) ^ base.I32_rotl(eG, c) ^ S ^ eG
			eH = I ^ base.I32_rotl(Y, c) ^ S
			ae = base.I32_rotl(O, b) ^ base.I32_rotl(eH, g) ^ base.I32_rotl(eH, c) ^ X ^ eH
			in = base.I32_rotl(aO, a)
			eI = J ^ base.I32_rotl(V, c) ^ T
			Z = base.I32_rotl(P, b) ^ base.I32_rotl(eI, g) ^ base.I32_rotl(eI, c) ^ U ^ eI
			io = base.I32_rotl(aN, a)
			eJ = K ^ base.I32_rotl(W, c) ^ Q
			aa = base.I32_rotl(L, b) ^ base.I32_rotl(eJ, g) ^ base.I32_rotl(eJ, c) ^ R ^ eJ
			ip = base.I32_rotl(aP, d)
			eK = base.I32_rotl(cg, f)
			eL = eE + R + (ci&(ch^eK) ^ eK) + il
			cj = base.I32_rotl(eL, e) ^ base.I32_rotl(eL, a) ^ eL
			iq = base.I32_rotl(ip+cj-206483632, b)
			aQ = ij + (U ^ Y) + ((aO|aP)&io | aO&aP) + (iq ^ ip)
			ir = base.I32_rotl(aQ, d)
			eM = base.I32_rotl(ch, f)
			eN = eK + U + (cj&(ci^eM) ^ eM) + iq
			ck = base.I32_rotl(eN, e) ^ base.I32_rotl(eN, a) ^ eN
			is = base.I32_rotl(ir+ck-412967263, b)
			aR = io + (aa ^ X) + ((aQ|aP)&in | aQ&aP) + (is ^ ir)
			it = base.I32_rotl(aR, d)
			eO = base.I32_rotl(ci, f)
			eP = eM + X + (ck&(cj^eO) ^ eO) + is
			cl = base.I32_rotl(eP, e) ^ base.I32_rotl(eP, a) ^ eP
			iu = base.I32_rotl(it+cl-825934525, b)
			aS = in + (Z ^ W) + ((aR|aQ)&im | aR&aQ) + (iu ^ it)
			iv = base.I32_rotl(aQ, a)
			iw = base.I32_rotl(aS, d)
			eQ = base.I32_rotl(cj, f)
			eR = eO + W + (cl&(ck^eQ) ^ eQ) + iu
			cm = base.I32_rotl(eR, e) ^ base.I32_rotl(eR, a) ^ eR
			ix = base.I32_rotl(iw+cm-gI, b)
			aT = im + (ae ^ V) + ((aS|aR)&iv | aS&aR) + (ix ^ iw)
			iy = base.I32_rotl(aT, a)
			eS = L ^ base.I32_rotl(aa, c) ^ R
			af = base.I32_rotl(N, b) ^ base.I32_rotl(eS, g) ^ base.I32_rotl(eS, c) ^ W ^ eS
			eT = N ^ base.I32_rotl(af, c) ^ W
			aU = base.I32_rotl(S, b) ^ base.I32_rotl(eT, g) ^ base.I32_rotl(eT, c) ^ aa ^ eT
			iz = base.I32_rotl(aS, a)
			eU = O ^ base.I32_rotl(ae, c) ^ X
			aV = base.I32_rotl(T, b) ^ base.I32_rotl(eU, g) ^ base.I32_rotl(eU, c) ^ Y ^ eU
			iA = base.I32_rotl(aR, a)
			eV = P ^ base.I32_rotl(Z, c) ^ U
			ag = base.I32_rotl(Q, b) ^ base.I32_rotl(eV, g) ^ base.I32_rotl(eV, c) ^ V ^ eV
			iB = base.I32_rotl(aT, d)
			eW = base.I32_rotl(ck, f)
			eX = V + eQ + (cm&(cl^eW) ^ eW) + ix
			cn = base.I32_rotl(eX, e) ^ base.I32_rotl(eX, a) ^ eX
			iC = base.I32_rotl(iB+cn+gO, b)
			aW = iv + (af ^ Y) + ((aS|aT)&iA | aS&aT) + (iC ^ iB)
			iD = base.I32_rotl(aW, d)
			eY = base.I32_rotl(cl, f)
			eZ = eW + Y + (cn&(cm^eY) ^ eY) + iC
			co = base.I32_rotl(eZ, e) ^ base.I32_rotl(eZ, a) ^ eZ
			iE = base.I32_rotl(iD+co+gR, b)
			aX = iA + (ag ^ aa) + ((aW|aT)&iz | aT&aW) + (iE ^ iD)
			iF = base.I32_rotl(aX, d)
			e0 = base.I32_rotl(cm, f)
			e1 = eY + aa + (co&(cn^e0) ^ e0) + iE
			cp = base.I32_rotl(e1, e) ^ base.I32_rotl(e1, a) ^ e1
			iG = base.I32_rotl(iF+cp-gU, b)
			aY = iz + (aV ^ Z) + ((aX|aW)&iy | aX&aW) + (iG ^ iF)
			iH = base.I32_rotl(aW, a)
			iI = base.I32_rotl(aY, d)
			e2 = base.I32_rotl(cn, f)
			e3 = e0 + Z + (cp&(co^e2) ^ e2) + iG
			cq = base.I32_rotl(e3, e) ^ base.I32_rotl(e3, a) ^ e3
			iJ = base.I32_rotl(iI+cq-gY, b)
			aZ = iy + (aU ^ ae) + ((aY|aX)&iH | aY&aX) + (iJ ^ iI)
			iK = base.I32_rotl(aZ, a)
			e4 = Q ^ base.I32_rotl(ag, c) ^ V
			a0 = base.I32_rotl(R, b) ^ base.I32_rotl(e4, g) ^ base.I32_rotl(e4, c) ^ Z ^ e4
			e5 = R ^ base.I32_rotl(a0, c) ^ Z
			bf = base.I32_rotl(W, b) ^ base.I32_rotl(e5, g) ^ base.I32_rotl(e5, c) ^ ag ^ e5
			iL = base.I32_rotl(aY, a)
			e6 = S ^ base.I32_rotl(aU, c) ^ aa
			bg = base.I32_rotl(X, b) ^ base.I32_rotl(e6, g) ^ base.I32_rotl(e6, c) ^ af ^ e6
			iM = base.I32_rotl(aX, a)
			e7 = T ^ base.I32_rotl(aV, c) ^ Y
			a1 = base.I32_rotl(U, b) ^ base.I32_rotl(e7, g) ^ base.I32_rotl(e7, c) ^ ae ^ e7
			iN = base.I32_rotl(aZ, d)
			e8 = base.I32_rotl(co, f)
			e9 = ae + e2 + (cq&(cp^e8) ^ e8) + iJ
			cr = base.I32_rotl(e9, e) ^ base.I32_rotl(e9, a) ^ e9
			iO = base.I32_rotl(iN+cr-g4, b)
			a2 = iH + (af ^ a0) + ((aY|aZ)&iM | aY&aZ) + (iO ^ iN)
			iP = base.I32_rotl(a2, d)
			fa = base.I32_rotl(cp, f)
			fb = af + e8 + (cr&(cq^fa) ^ fa) + iO
			cs = base.I32_rotl(fb, e) ^ base.I32_rotl(fb, a) ^ fb
			iQ = base.I32_rotl(iP+cs+g7, b)
			a3 = iM + (a1 ^ ag) + ((a2|aZ)&iL | a2&aZ) + (iQ ^ iP)
			iR = base.I32_rotl(a3, d)
			fc = base.I32_rotl(cq, f)
			fd = fa + ag + (cs&(cr^fc) ^ fc) + iQ
			ct = base.I32_rotl(fd, e) ^ base.I32_rotl(fd, a) ^ fd
			iS = base.I32_rotl(iR+ct-ha, b)
			a4 = iL + (bg ^ aV) + ((a3|a2)&iK | a2&a3) + (iS ^ iR)
			iT = base.I32_rotl(a2, a)
			iU = base.I32_rotl(a4, d)
			fe = base.I32_rotl(cr, f)
			ff = fc + aV + (ct&(cs^fe) ^ fe) + iS
			cu = base.I32_rotl(ff, e) ^ base.I32_rotl(ff, a) ^ ff
			iV = base.I32_rotl(iU+cu-he, b)
			a5 = iK + (bf ^ aU) + ((a4|a3)&iT | a3&a4) + (iV ^ iU)
			iW = base.I32_rotl(a5, a)
			fg = U ^ base.I32_rotl(a1, c) ^ ae
			bh = base.I32_rotl(V, b) ^ base.I32_rotl(fg, g) ^ base.I32_rotl(fg, c) ^ aV ^ fg
			fh = V ^ base.I32_rotl(bh, c) ^ aV
			iX = base.I32_rotl(Z, b) ^ base.I32_rotl(fh, g) ^ base.I32_rotl(fh, c) ^ a1 ^ fh
			iY = base.I32_rotl(a4, a)
			fi = W ^ base.I32_rotl(bf, c) ^ ag
			cv = base.I32_rotl(aa, b) ^ base.I32_rotl(fi, g) ^ base.I32_rotl(fi, c) ^ a0 ^ fi
			iZ = base.I32_rotl(a3, a)
			fj = X ^ base.I32_rotl(bg, c) ^ af
			cw = base.I32_rotl(Y, b) ^ base.I32_rotl(fj, g) ^ base.I32_rotl(fj, c) ^ aU ^ fj
			i0 = base.I32_rotl(a5, d)
			fk = base.I32_rotl(cs, f)
			fl = fe + aU + (cu&(ct^fk) ^ fk) + iV
			cx = base.I32_rotl(fl, e) ^ base.I32_rotl(fl, a) ^ fl
			i1 = base.I32_rotl(i0+cx+hk, b)
			a6 = iT + (bh ^ a0) + ((a5|a4)&iZ | a5&a4) + (i1 ^ i0)
			i2 = base.I32_rotl(a6, d)
			fm = base.I32_rotl(ct, f)
			fn = fk + a0 + (cx&(cu^fm) ^ fm) + i1
			cy = base.I32_rotl(fn, e) ^ base.I32_rotl(fn, a) ^ fn
			i3 = base.I32_rotl(i2+cy+hn, b)
			a7 = iZ + (cw ^ a1) + ((a6|a5)&iY | a6&a5) + (i3 ^ i2)
			i4 = base.I32_rotl(a7, d)
			fo = base.I32_rotl(cu, f)
			fp = fm + a1 + (cy&(cx^fo) ^ fo) + i3
			cz = base.I32_rotl(fp, e) ^ base.I32_rotl(fp, a) ^ fp
			i5 = base.I32_rotl(i4+cz+hq, b)
			a8 = iY + (cv ^ bg) + ((a7|a6)&iW | a6&a7) + (i5 ^ i4)
			i6 = base.I32_rotl(a6, a)
			i7 = base.I32_rotl(a8, d)
			fq = base.I32_rotl(cx, f)
			fr = fo + bg + (cz&(cy^fq) ^ fq) + i5
			cA = base.I32_rotl(fr, e) ^ base.I32_rotl(fr, a) ^ fr
			i8 = base.I32_rotl(i7+cA-hu, b)
			a9 = iW + (iX ^ bf) + ((a8|a7)&i6 | a7&a8) + (i8 ^ i7)
			i9 = base.I32_rotl(a9, a)
			ja = cE ^ i9
			*(*int32)(unsafe.Add(i, uint32(l0)+12)) = ja
			fs = base.I32_rotl(cy, f)
			ft = fq + bf + (cA&(cz^fs) ^ fs) + i8
			cB = base.I32_rotl(ft, e) ^ base.I32_rotl(ft, a) ^ ft
			fu = base.I32_rotl(cB, f)
			jb = fu ^ cF
			*(*int32)(unsafe.Add(i, uint32(l0)+28)) = jb
			fv = Y ^ base.I32_rotl(cw, c) ^ aU
			jc = base.I32_rotl(a7, a)
			jd = base.I32_rotl(a9, d)
			je = base.I32_rotl(jd+cB+hA, b)
			ba = i6 + (base.I32_rotl(ae, b) ^ base.I32_rotl(fv, g) ^ base.I32_rotl(fv, c) ^ bg ^ bh ^ fv) + (jc&(a9|a8) | a9&a8) + (je ^ jd)
			jf = base.I32_rotl(ba, a) ^ bk
			*(*int32)(unsafe.Add(i, uint32(l0)+8)) = jf
			fw = base.I32_rotl(cz, f)
			fx = fs + bh + (cB&(cA^fw) ^ fw) + je
			cC = base.I32_rotl(fx, e) ^ base.I32_rotl(fx, a) ^ fx
			jg = base.I32_rotl(cC, f) ^ bi
			*(*int32)(unsafe.Add(i, uint32(l0)+24)) = jg
			fy = aa ^ base.I32_rotl(cv, c) ^ a0
			jh = base.I32_rotl(a8, a)
			ji = base.I32_rotl(ba, d)
			jj = base.I32_rotl(ji+cC-hD, b)
			cD = jc + (base.I32_rotl(af, b) ^ base.I32_rotl(fy, g) ^ base.I32_rotl(fy, c) ^ bf ^ cw ^ fy) + (jh&(a9|ba) | a9&ba) + (jj ^ ji)
			jk = cD ^ bl
			*(*int32)(unsafe.Add(i, uint32(l0)+4)) = jk
			fz = base.I32_rotl(cA, f)
			fA = cw + fw + (cC&(cB^fz) ^ fz) + jj
			fB = base.I32_rotl(fA, e) ^ base.I32_rotl(fA, a) ^ fA
			jl = fB ^ bj
			*(*int32)(unsafe.Add(i, uint32(l0)+20)) = jl
			fC = Z ^ base.I32_rotl(iX, c) ^ a1
			jm = base.I32_rotl(cD, d)
			jn = base.I32_rotl(jm+fB+hG, b)
			jo = jh + (base.I32_rotl(ag, b) ^ base.I32_rotl(fC, g) ^ base.I32_rotl(fC, c) ^ bh ^ cv ^ fC) + ((cD|ba)&i9 | cD&ba) + (jn ^ jm) ^ ai
			*(*int32)(unsafe.Add(i, uint32(l0))) = jo
			fD = fz + cv + (fB&(cC^fu) ^ fu) + jn
			jp = base.I32_rotl(fD, e) ^ base.I32_rotl(fD, a) ^ ah ^ fD
			*(*int32)(unsafe.Add(i, uint32(l0)+16)) = jp
			jq = fE - 1
			if jq != 0 {
				j = j - -64
				fE = jq
				cE = ja
				ah = jp
				ai = jo
				bi = jg
				bj = jl
				bk = jf
				bl = jk
				cF = jb
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
