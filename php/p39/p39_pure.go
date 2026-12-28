//go:build !arm64 && !amd64

package p39

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p38"
	"unsafe"
)

func Fn2805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, gf, o, cK, gg, cL, gh, br, gi, gj, cM, cN, gk, cO, cP, cQ int32
	var cR, gl, bs, ak, cS, bt, cT, cU, gm, aD, cV, P, gn, gp, gq, gr int32
	var bu, aT, aE, u, b, gs, aU, gt, cW, gu, e, l, cX, gv, al, gw int32
	var bv, gx, f, am, aV, gy, cY, v, gz, cZ, aW, gA, c0, c1, c2, bw int32
	var c3, c4, gB, gC, gD, gE, bx, aF, gF, gG, gH, by, aX, gI, c5, G int32
	var c6, gJ, bz, aY, gK, c7, an, gL, bA, aZ, gM, c8, ao, gN, aG, bB int32
	var a0, gO, c9, Q, da, db, bC, a1, gP, bD, bE, aH, ap, gQ, bF, gR int32
	var a2, bG, bH, a3, dc, aq, bI, a4, gS, dd, a5, aI, a6, gT, gU, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var hc, hd, de, he, hf, hg, hh, df, hi, hj, hk, aJ, dg, hl, g, hm int32
	var hn, dh, ho, bJ, bK, hp, hq, hr, hs, w, ht, hu, di, hv, hw, bL int32
	var hx, hy, dj, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, dk, y, hJ int32
	var d, c, hK, hL, hM, hN, hO, hP, ar, hQ, hR, hS, hT, hU, hV, p int32
	var hW, as, n, a7, a8, hX, hY, hZ, H, dl, h0, h1, bM, dm, dn, h2 int32
	var do, dp, h3, dq, h4, R, dr, S, h5, bN, ds, dt, h6, du, dv, h7 int32
	var dw, h8, T, dx, dy, h9, ia, ib, ic, id, ie, ig, ih, ii, dz, ij int32
	var dA, ik, bO, il, dB, dC, I, im, in, io, ip, iq, ir, dD, dE, dF int32
	var dG, is, U, dH, bP, dI, dJ, it, dK, dL, iu, dM, iv, V, dN, iw int32
	var ix, iy, iz, iA, iB, dO, aK, dP, bQ, iC, iD, dQ, a9, dR, dS, dT int32
	var dU, bR, iE, ba, bS, dV, dW, iF, dX, dY, W, dZ, d0, d1, d2, d3 int32
	var i, bb, J, d4, d5, iG, d6, d7, bT, bU, aL, bV, d8, bW, iH, iI int32
	var iJ, bX, X, iK, iL, iM, iN, iO, iP, iQ, d9, ea, eb, ec, iR, Y int32
	var ed, bY, ee, ef, iS, eg, eh, iT, ei, iU, Z, ej, iV, iW, at, iX int32
	var iY, iZ, i0, ek, i1, i2, el, i3, i4, bZ, i5, i6, i7, em, en, eo int32
	var i8, i9, ja, jb, jc, jd, je, ep, jf, jg, eq, b0, jh, k, ji, er int32
	var jj, jk, jl, jm, jn, b1, jo, jp, b2, aa, b3, z, x, b4, aM, au int32
	var jq, q, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, es, jD int32
	var jE, bc, b5, jF, jG, jH, jI, jJ, jK, et, jL, jM, jN, jO, aN, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, eu, jY, jZ, bd, b6, j0, b7, ev int32
	var j1, be, b8, j2, j3, j4, j5, j6, j7, ew, j8, j9, ka, kb, av, ex int32
	var kc, ey, kd, ez, ke, kf, aO, A, ab, ac, kg, eA, bf, kh, ki, kj int32
	var eB, aP, b9, ad, kk, kl, km, kn, ko, ca, kp, kq, kr, ks, kt, eC int32
	var ku, kv, K, eD, cb, kw, kx, ky, bg, aQ, eE, cc, aR, ae, kz, kA int32
	var kB, kC, kD, cd, kE, kF, kG, kH, kI, eF, kJ, kK, aw, eG, kL, ce int32
	var bh, kM, kN, kO, bi, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, k4, k5, k6, eH, k7, eI, k8, k9, la, lb, lc, ld int32
	var B, s, ax, j, le, lf, lg, lh, li, eJ, lj, eK, lk, ll, ay, lm int32
	var ln, lo, lp, lq, eL, eM, eN, eO, lr, af, eP, cf, eQ, eR, ls, eS int32
	var eT, lt, eU, lu, ag, eV, lv, t, C, h, eW, lw, r, lx, eX, ly int32
	var cg, bj, eY, lz, lA, eZ, lB, lC, e0, lD, lE, ch, lF, lG, lH, lI int32
	var lJ, lK, lL, lM, lN, lO, ci, lP, lQ, lR, e1, lS, lT, lU, lV, lW int32
	var lX, lY, lZ, l2, l3, cj, l4, l5, l6, l7, ck, l8, l9, ma, e2, mb int32
	var mc, md, me, mf, e3, e4, bk, mg, e5, e6, mh, mi, mj, mk, e7, ml int32
	var mm, az, mn, mo, mp, mq, mr, ms, e8, e9, fa, fb, mt, ah, fc, cl int32
	var fd, fe, mu, ff, fg, mv, fh, mw, ai, fi, mx, my, mz, mA, mB, mC int32
	var fj, fk, mD, mE, mF, mG, mH, fl, mI, fm, mJ, fn, mK, mL, mM, fo int32
	var fp, fq, fr, fs, ft, mN, mO, cm, mP, mQ, mR, bl, mS, mT, mU, cn int32
	var bm, fu, mV, mW, fv, fw, co, mX, mY, fx, fy, cp, mZ, fz, bn, m0 int32
	var m1, fA, fB, fC, cq, aA, D, fD, m2, fE, m3, fF, fG, fH, fI, m4 int32
	var cr, m5, m6, m7, cs, E, fJ, ct, fK, fL, m8, cu, m9, na, nb, nc int32
	var cv, fM, nd, ne, cw, fN, fO, cx, fP, nf, ng, fQ, nh, ni, nj, nk int32
	var nl, nm, nn, cy, no, np, nq, fR, fS, fT, fU, cz, fV, fW, bo, cA int32
	var nr, ns, nt, cB, nu, nv, nw, cC, nx, ny, nz, cD, nA, nB, nC, fX int32
	var fY, fZ, aj, f0, f1, f2, f3, f4, f5, f6, cE, f7, nD, nE, cF, nF int32
	var nG, nH, nI, cG, f8, f9, bp, nJ, nK, nL, nM, nN, nO, cH, aB, L int32
	var cI, F, nP, nQ, nR, nS, nT, aS, nU, ga, nV, nW, aC int32
	var nX, gb, cJ, nY, nZ, n0, bq, gc, gd, ge, N int64
	_, _, _, _, _, _, _, _ = gB, gU, g0, g4, hr, hG, ix, my
	O = 0
	gf = m.G0
	o = gf - 192
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = O
	cK = 1
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if gg != cK {
		goto aC
	}
	br = l0 + 48
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if gi == 6 {
		goto aD
	}
	cM = 1
	cN = Fn9542(m, br, cM)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if cN != 0 {
		bs = cN
		goto O
	}
	cO = 9
	cP = br
	cQ = cM
	cR = 4
aE:
	Fn9525(m, cO, cQ, 0, cR, cP)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	aC = o
k:
	m.G0 = aC + 192
	return
O:
	ak = bs + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	if 158 <= uint32(cS) {
		goto aF
	}
aG:
	P = Fn26807(m, 0, o+188)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)+188))
	*(*int32)(unsafe.Add(a, _consts[0])) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if 0 < gq {
		goto aH
	}
	bu = o + 16
	aT = o + 12
	aE = m.G0
	u = aE + -64
	m.G0 = u
	b = o + 188
	gs = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < gs {
		cH = P
		aB = l1
		L = O
		cI = u
		F = o
		goto P
	}
	if bu == 0 {
		goto Q
	}
	if ak == 0 {
		goto Q
	}
	if P != 0 {
		goto aI
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cH = P
	aB = l1
	L = O
	cI = u
	F = o
P:
	m.G0 = cI - -64
	Fn26359(m, cH)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(F)+188))
	*(*int32)(unsafe.Add(a, _consts[0])) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(F)+188))
	if 0 < nR {
		goto aJ
	}
	if 0 <= L {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 2
	aC = F
	goto k
aC:
	cL = 1
	Fn9524(m, cL, cL)
	a = m.M
	gh = m.ExcPending
	if gh == 0 {
		cO = cK
		cP = O
		cQ = O
		cR = 0
		goto aE
	}
a:
	return
aD:
	gj = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gj
	goto O
aM:
	Fn2376(m, 1, 8750690)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aC = o
	goto k
aF:
	bt = ak
aN:
	cT = 44
	cU = Fn27947(m, bt, cT)
	a = m.M
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cU))))
	if gm == cT {
		goto aO
	}
	aD = 0
aP:
	if aD != 0 {
		goto aQ
	}
	cV = cS + ak
aR:
	if 157 < uint32(cV-bt) {
		goto aM
	}
	if aD != 0 {
		bt = aD + 1
		goto aN
	}
	goto aG
aO:
	aD = cU
	goto aP
aQ:
	cV = aD
	goto aR
aH:
	Fn2372(m, 0, 8443000)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	aC = o
	goto k
aI:
	aU = aE + -28
	*(*int32)(unsafe.Add(a, uint32(aU))) = ak
	if ak == 0 {
		goto aS
	}
	gt = Fn27955(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = gt
aT:
	nX = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = nX
	cW = aE + -56
	gu = m.G0
	e = gu - 96
	m.G0 = e
	l = aE + -20
	gb = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = gb
	*(*int64)(unsafe.Add(a, uint32(l)+5)) = gb
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = cX
	gv = *(*int32)(unsafe.Add(a, uint32(b)))
	if cX < gv {
		goto c
	}
	al = Fn25405(m, 252)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if al == 0 {
		goto aU
	}
	base.MemoryFill(m, al+8, int32(0), int32(244))
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(al))) = al + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	bv = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = bv
	gx = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	f = bv + gx
	am = bv
y:
	if uint32(f) <= uint32(am) {
		v = am
		goto R
	}
	aV = am
aV:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if gy != 32 {
		v = aV
		goto R
	}
	cY = aV + 1
	if cY != f {
		aV = cY
		goto aV
	}
	v = f
R:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = v
	if v == f {
		goto z
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gz == 44 {
		goto aW
	}
	if uint32(v) < uint32(f) {
		goto aX
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
c:
	m.G0 = e + 96
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 23949668
	hj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = hj - hk
	aJ = aE + -48
	dg = 0
	hl = m.G0
	g = hl - 128
	m.G0 = g
	hm = *(*int32)(unsafe.Add(a, uint32(b)))
	if hm <= dg {
		goto aZ
	}
	fX = P
	fY = l1
	fZ = dg
	aj = l
	f0 = g
	f1 = u
	f2 = o
a0:
	m.G0 = f0 + 128
	f3 = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if f4 == f3 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if 0 < f5 {
		goto a1
	}
	bp = f4
a2:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if nJ != 0 {
		goto a3
	}
a4:
	Fn24872(m, bp)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
S:
	nN = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	Fn26371(m, nN)
	a = m.M
	nO = m.ExcPending
	if nO != 0 {
		goto a
	}
	cH = fX
	aB = fY
	L = fZ
	cI = f1
	F = f2
	goto P
aS:
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = 0
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto c
z:
	hd = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < hd {
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if de-he < 2 {
		goto c
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if hf&1 == 0 {
		goto c
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	df = 0
	Fn25994(m, hh, de, 12, 17492, df, df, b)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	goto c
a5:
	hb = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Fn25407(m, hb)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	goto z
aW:
	cZ = v + 1
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = cZ
	am = cZ
	goto y
a6:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = c3
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e + 45
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(c3)
	c4 = bw - v
	gB = Fn25397(m, e+36, v, c4, b)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	if gD <= 0 {
		goto a7
	}
a8:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if gW == 0 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Fn25407(m, gX)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	goto c
aX:
	aW = v
a9:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	c0 = gA - 32
	if int32(1)<<(uint(c0)%32)&134221825 != 0 {
		goto ba
	}
	c1 = 0
bb:
	if c1 != 0 {
		bw = aW
		goto bc
	}
	c2 = aW + 1
	if c2 != f {
		aW = c2
		goto a9
	}
	bw = f
bc:
	if v != bw {
		goto a6
	}
	goto aY
ba:
	c1 = base.B2i32(uint32(c0) <= 27)
	goto bb
bd:
	Fn25477(m, l, aF, a6, b)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = aI + 1
	g4 = Fn25523(m, aF)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if g6 == 0 {
		goto be
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	Fn25407(m, g8)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(e)+92))
	am = ha
	goto y
bf:
	Fn25477(m, l, aF, a6, b)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = Fn25523(m, aF)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if g2 != 0 {
		goto a5
	}
	goto z
a7:
	gE = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bx = 0
	aF = Fn25527(m, e, gE, bx, bx, bx)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if gG == 0 {
		goto d
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+92))
	by = gH + c4
	if uint32(f) <= uint32(by) {
		G = by
		goto T
	}
	aX = by
bg:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gI != 32 {
		G = aX
		goto T
	}
	c5 = aX + 1
	if c5 != f {
		aX = c5
		goto bg
	}
	G = f
T:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = G
	c6 = 1000
	if G == f {
		aI = G
		a6 = c6
		goto U
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if gJ != 59 {
		aI = G
		a6 = c6
		goto U
	}
	bz = G + 1
	if uint32(f) <= uint32(bz) {
		an = bz
		goto V
	}
	aY = bz
bh:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gK != 32 {
		an = aY
		goto V
	}
	c7 = aY + 1
	if c7 != f {
		aY = c7
		goto bh
	}
	an = f
V:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = an
	if an == f {
		goto d
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if gL != 113 {
		goto d
	}
	bA = an + 1
	if uint32(f) <= uint32(bA) {
		ao = bA
		goto W
	}
	aZ = bA
bi:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if gM != 32 {
		ao = aZ
		goto W
	}
	c8 = aZ + 1
	if c8 != f {
		aZ = c8
		goto bi
	}
	ao = f
W:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = ao
	if ao == f {
		goto d
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if gN != 61 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = ao + 1
	aG = e + 92
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(f) <= uint32(bB) {
		Q = bB
		goto X
	}
	a0 = bB
bj:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if gO != 32 {
		Q = a0
		goto X
	}
	c9 = a0 + 1
	if c9 != f {
		a0 = c9
		goto bj
	}
	Q = f
X:
	*(*int32)(unsafe.Add(a, uint32(aG))) = Q
	da = -1
	if Q == f {
		aq = da
		goto m
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if uint32((db-50)&255) < 254 {
		aq = da
		goto m
	}
	bC = Q + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	a1 = db*1000 - 48000
	if bC == f {
		aq = a1
		goto m
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gP != 46 {
		aq = a1
		goto m
	}
	bD = Q + 2
	*(*int32)(unsafe.Add(a, uint32(aG))) = bD
	if bD == f {
		a3 = a1
		goto Y
	}
	bE = bD
	aH = a1
	ap = 100
bk:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	bF = (gQ - 48) & 255
	if 9 < uint32(bF) {
		a3 = aH
		goto Y
	}
	if 0 < ap {
		goto bl
	}
	if ap != 0 {
		a2 = aH
		bG = ap
		goto Z
	}
	a2 = aH + base.B2i32(4 < uint32(bF))
	bG = -1
Z:
	bH = bE + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = bH
	if bH != f {
		bE = bH
		aH = a2
		ap = bG
		goto bk
	}
	a3 = a2
Y:
	if 1001 <= a3 {
		goto bm
	}
	dc = a3
bn:
	aq = dc
m:
	if aq < 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if uint32(f) <= uint32(bI) {
		a5 = bI
		goto aa
	}
	a4 = bI
bo:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if gS != 32 {
		a5 = a4
		goto aa
	}
	dd = a4 + 1
	if dd != f {
		a4 = dd
		goto bo
	}
	a5 = f
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+92)) = a5
	aI = a5
	a6 = aq
U:
	if aI == f {
		goto bf
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if gT == 44 {
		goto bd
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	gU = Fn25523(m, aF)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	goto a8
bl:
	gR = base.I32_div_u_s(ap, int32(10))
	a2 = bF*ap + aH
	bG = gR
	goto Z
bm:
	dc = -1
	goto bn
be:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	am = g7
	goto y
aZ:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = cJ
	hn = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+108)) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = 8589934591
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = cJ
	*(*int64)(unsafe.Add(a, uint32(g)+120)) = cJ
bp:
	dh = Fn26364(m, P, 0, b)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	if dh != 0 {
		goto bq
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < hI {
		goto ab
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if dk <= 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dk
ab:
	y = g + 88
	hJ = m.G0
	d = hJ - 176
	m.G0 = d
	c = g + 28
	hK = Fn25579(m, b)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK
	hM = *(*int32)(unsafe.Add(a, uint32(b)))
	if hM <= 0 {
		goto br
	}
	dA = 0
bs:
	ik = *(*int32)(unsafe.Add(a, uint32(y)+8))
	n0 = *(*int64)(unsafe.Add(a, uint32(y)+24))
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bq
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bq
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bO
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = dA
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if bO < il {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = gc
	dC = 9355702
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = dC
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = 8882867
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = gc
	if dB != 0 {
		goto bt
	}
	dO = 0
	aK = O
bu:
	dP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if dP == 0 {
		goto bv
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bQ
	if bQ <= 0 {
		bi = aK
		goto n
	}
	iC = Fn25405(m, bQ<<2)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iC
	dQ = -1
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = base.I64_extend_i32_u(a9) * 28
	dR = base.I32_wrap_i64(gd)
	dS = dR + 4
	if uint32(dS) < uint32(dR) {
		goto bw
	}
	dT = dS
bx:
	if base.I32_wrap_i64(int64(uint64(gd)>>32)) != 0 {
		goto by
	}
	dU = dT
bz:
	bR = Fn25405(m, dU)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	if bR == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = a9
	ba = bR + 4
	if a9 == 0 {
		goto ad
	}
	bS = 28
	dV = a9 * bS
	dW = dV - bS
	iF = base.I32_div_u_s(dW, bS)
	dX = (iF + 1) & 3
	if dX != 0 {
		goto bB
	}
	d3 = ba
bC:
	if uint32(dW) < 84 {
		goto ad
	}
	i = d3
bD:
	bb = 8882867
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i+12))) = N
	J = 9355702
	*(*int32)(unsafe.Add(a, uint32(i+8))) = J
	*(*int32)(unsafe.Add(a, uint32(i+4))) = J
	*(*int64)(unsafe.Add(a, uint32(i+20))) = N
	*(*int64)(unsafe.Add(a, uint32(i+40))) = N
	*(*int32)(unsafe.Add(a, uint32(i+36))) = J
	*(*int32)(unsafe.Add(a, uint32(i+32))) = J
	*(*int32)(unsafe.Add(a, uint32(i+28))) = bb
	*(*int64)(unsafe.Add(a, uint32(i+48))) = N
	*(*int64)(unsafe.Add(a, uint32(i+68))) = N
	*(*int32)(unsafe.Add(a, uint32(i - -64))) = J
	*(*int32)(unsafe.Add(a, uint32(i+60))) = J
	*(*int32)(unsafe.Add(a, uint32(i+56))) = bb
	*(*int64)(unsafe.Add(a, uint32(i+76))) = N
	*(*int32)(unsafe.Add(a, uint32(i+92))) = J
	*(*int32)(unsafe.Add(a, uint32(i+88))) = J
	*(*int32)(unsafe.Add(a, uint32(i+84))) = bb
	*(*int64)(unsafe.Add(a, uint32(i+104))) = N
	*(*int64)(unsafe.Add(a, uint32(i+96))) = N
	d4 = i + 112
	if d4 != ba+dV {
		i = d4
		goto bD
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ba
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d5 != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
b:
	lc = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if lc == 0 {
		goto ac
	}
	Fn25594(m, d+148)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
ac:
	m.G0 = d + 176
	B = g + 8
	s = g + 28
	ax = m.G0
	j = ax + -64
	m.G0 = j
	le = *(*int32)(unsafe.Add(a, uint32(b)))
	if le <= 0 {
		goto bG
	}
bH:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(eJ)
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	lj = *(*int32)(unsafe.Add(a, uint32(s)+56))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = lj
A:
	m.G0 = j - -64
	bl = 0
	mS = *(*int32)(unsafe.Add(a, uint32(b)))
	if mS <= bl {
		goto bI
	}
	fH = bl
bJ:
	fI = g + 8
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(fI)+16)))
	if m4 == 0 {
		goto ae
	}
	cr = *(*int32)(unsafe.Add(a, uint32(fI)))
	if cr == 0 {
		goto ae
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+4))
	m.T0[m6].(func(*base.Module, int32))(m, cr)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
ae:
	cs = 0
	E = g + 28
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if cs < fJ {
		goto bK
	}
bL:
	nd = *(*int32)(unsafe.Add(a, uint32(E)+24))
	Fn25407(m, nd)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if cw != 0 {
		goto bM
	}
bN:
	ni = *(*int32)(unsafe.Add(a, uint32(E)+36))
	Fn26371(m, ni)
	a = m.M
	nj = m.ExcPending
	if nj != 0 {
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(E)+40))
	Fn25407(m, nk)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(E)+44))
	Fn25407(m, nm)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if cy != 0 {
		goto bO
	}
bP:
	fR = P
	fS = l1
	fT = fH
	fU = l
	cz = g
	fV = u
	fW = o
bQ:
	bo = cz + 88
	cA = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if cA != 0 {
		goto bR
	}
bS:
	cB = *(*int32)(unsafe.Add(a, uint32(bo)+16))
	if cB != 0 {
		goto bT
	}
bU:
	cC = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if cC != 0 {
		goto bV
	}
bW:
	cD = *(*int32)(unsafe.Add(a, uint32(bo)+36))
	if cD != 0 {
		goto bX
	}
bY:
	fX = fR
	fY = fS
	fZ = fT
	aj = fU
	f0 = cz
	f1 = fV
	f2 = fW
	goto a0
bq:
	bJ = 0
	bK = Fn25527(m, g+28, dh, bJ, bJ, bJ)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if hq == 0 {
		goto bZ
	}
	w = g + 88
	ht = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < ht {
		goto o
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if hu == 0 {
		goto b0
	}
b1:
	dj = Fn25532(m, bK)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	if dj != 0 {
		goto af
	}
	hA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
af:
	hB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Fn27005(m, hB, dj, w)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
o:
	hG = Fn25523(m, bK)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto bp
bZ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	hr = Fn25523(m, bK)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	fR = P
	fS = l1
	fT = 0
	fU = l
	cz = g
	fV = u
	fW = o
	goto bQ
b2:
	hD = *(*int32)(unsafe.Add(a, uint32(bL)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+4))
	m.T0[hE].(func(*base.Module, int32))(m, bL)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	goto o
b0:
	di = Fn25405(m, 24)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if di == 0 {
		goto b3
	}
	bL = Fn26999(m, di, 15796, 0, w)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hy {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bL
	goto b1
b3:
	hw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 0 < hw {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 7
	goto o
br:
	hN = *(*int32)(unsafe.Add(a, _consts[1]))
	if hN == 2 {
		goto ag
	}
	hO = Fn26496(m, 25705824)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO == 0 {
		goto ag
	}
	ar = Fn25579(m, b)
	a = m.M
	hQ = m.ExcPending
	if hQ != 0 {
		goto a
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)))
	if hR <= 0 {
		goto b4
	}
b5:
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[2])) = ih
	Fn26497(m, 25705824)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
ah:
	ij = *(*int32)(unsafe.Add(a, _consts[3]))
	dA = ij
	goto bs
ag:
	dz = *(*int32)(unsafe.Add(a, _consts[2]))
	if dz <= 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dz
	goto ah
b4:
	hS = *(*int32)(unsafe.Add(a, uint32(ar)+268))
	if hS == 0 {
		goto B
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)+272))
	if hT == 0 {
		goto B
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ar)+276))
	if hU == 0 {
		goto B
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ar)+288))
	if hV != 0 {
		goto b6
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
ai:
	goto b5
b6:
	p = Fn25405(m, 56)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	if p == 0 {
		goto b7
	}
	as = m.G0
	n = as + -64
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = -1
	a7 = ar + 268
	nY = *(*int64)(unsafe.Add(a, uint32(a7)+12))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = nY
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = hZ
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	H = 0
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	dl = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dl
	nZ = *(*int64)(unsafe.Add(a, uint32(a7)+4))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = nZ
	h0 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = h0
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = H
	h1 = 9037185
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = h1
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = 8641403
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = 8687615
	bM = int32(*(*int8)(unsafe.Add(a, _consts[4])))
	if uint32((bM-48)&255) <= 9 {
		goto b8
	}
	dp = bM - 65
	if 25 < uint32(dp) {
		R = H
		goto e
	}
	h3 = int32(*(*int8)(unsafe.Add(a, _consts[5])))
	dq = h3 - 65
	if 25 < uint32(dq) {
		R = H
		goto e
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if h4 != 0 {
		R = H
		goto e
	}
	R = dp*26 + dq + 1001
e:
	dr = R
b9:
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = dr
	S = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = S
	h5 = 9130157
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = h5
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 8641403
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 8687615
	bN = int32(*(*int8)(unsafe.Add(a, _consts[7])))
	if uint32((bN-48)&255) <= 9 {
		goto ca
	}
	dv = bN - 65
	if 25 < uint32(dv) {
		T = S
		goto f
	}
	h7 = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	dw = h7 - 65
	if 25 < uint32(dw) {
		T = S
		goto f
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if h8 != 0 {
		T = S
		goto f
	}
	T = dv*26 + dw + 1001
f:
	dx = T
cb:
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 7
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = dx
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = as + -56
	dy = 0
	h9 = Fn25493(m, p, as+-28, as+-60, 1, 400, dy, dy)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = int32(uint32(h9)>>3) & 127
	ib = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ib != 0 {
		goto cc
	}
cd:
	id = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if id != 0 {
		goto ce
	}
cf:
	m.G0 = n - -64
	*(*int32)(unsafe.Add(a, _consts[3])) = p
	Fn26125(m, 11, 17499)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto ai
b7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, _consts[3])) = 0
	goto ai
b8:
	dm = int32(*(*int8)(unsafe.Add(a, _consts[5])))
	if uint32((dm-58)&255) < 246 {
		R = H
		goto e
	}
	dn = int32(*(*int8)(unsafe.Add(a, _consts[6])))
	if uint32((dn-58)&255) < 246 {
		R = H
		goto e
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if h2 != 0 {
		R = H
		goto e
	}
	do = 10
	dr = (bM*do+dm)*do + dn - 5327
	goto b9
ca:
	ds = int32(*(*int8)(unsafe.Add(a, _consts[8])))
	if uint32((ds-58)&255) < 246 {
		T = S
		goto f
	}
	dt = int32(*(*int8)(unsafe.Add(a, _consts[9])))
	if uint32((dt-58)&255) < 246 {
		T = S
		goto f
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if h6 != 0 {
		T = S
		goto f
	}
	du = 10
	dx = (bN*du+ds)*du + dt - 5327
	goto cb
cc:
	Fn25594(m, as+-56)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	goto cd
ce:
	Fn25594(m, as+-28)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	goto cf
bt:
	I = Fn25532(m, dB)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	if I == 0 {
		goto cg
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < in {
		goto C
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if io == 0 {
		goto C
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	switch iq {
	case 0:
		dF = 9355702
		goto aj
	case 1:
		goto ch
	case 2:
		goto ci
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto b
ak:
	ix = Fn25595(m, d+148, d+36)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	iz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if iz != 0 {
		goto cj
	}
ck:
	iB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < iB {
		goto b
	}
	dO = d + 148
	aK = I
	goto bu
cl:
	Fn25580(m, d+36, ip, I, 0, b)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto ak
C:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = U
	dH = 9355702
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dH
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dH
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8882867
	bP = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if uint32((bP-48)&255) <= 9 {
		goto cm
	}
	dL = bP - 65
	if 25 < uint32(dL) {
		V = U
		goto g
	}
	iu = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	dM = iu - 65
	if 25 < uint32(dM) {
		V = U
		goto g
	}
	iv = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if iv != 0 {
		V = U
		goto g
	}
	V = dL*26 + dM + 1001
g:
	dN = V
cn:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dN
	goto ak
al:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if is != 0 {
		goto cl
	}
	goto C
aj:
	dG = dF
	goto al
ch:
	dF = I + 19
	goto aj
ci:
	ir = *(*int32)(unsafe.Add(a, uint32(I)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	if dD != 0 {
		goto co
	}
	dE = 9355702
cp:
	dG = dE
	goto al
co:
	dE = dD
	goto cp
cm:
	dI = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if uint32((dI-58)&255) < 246 {
		V = U
		goto g
	}
	dJ = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((dJ-58)&255) < 246 {
		V = U
		goto g
	}
	it = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if it != 0 {
		V = U
		goto g
	}
	dK = 10
	dN = (bP*dK+dI)*dK + dJ - 5327
	goto cn
cj:
	Fn25594(m, d+36)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto ck
n:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bi
	kP = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if kP == 1 {
		goto cq
	}
cr:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 <= kS {
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if kT != 0 {
		goto cs
	}
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = lb
	goto b
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bi = aK
	goto n
bE:
	iG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	d6 = iG << 2
	if d6 != 0 {
		goto ct
	}
cu:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < d7 {
		goto cv
	}
	eo = d7
cw:
	i8 = Fn26368(m, 17486, 17487, 15599, eo, b)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i8
	ja = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < ja {
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jc = Fn25405(m, jb<<2)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jc
	je = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ep = Fn25405(m, je<<2)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ep
	jg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ep != 0 {
		goto cx
	}
	eq = 0
cy:
	if eq == 0 {
		goto cz
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(b)))
	k = d + 36
	ji = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(ji)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 100
	*(*int32)(unsafe.Add(a, uint32(k))) = d + 45
	if b0 < 101 {
		goto D
	}
	if 0 < jh {
		goto D
	}
	er = Fn25405(m, b0)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	if er == 0 {
		goto D
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if jk != 0 {
		goto cA
	}
cB:
	jn = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(jn)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(k))) = er
D:
	b1 = 0
	jo = *(*int32)(unsafe.Add(a, uint32(b)))
	if jo <= b1 {
		goto cC
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kw == 0 {
		goto b
	}
	kx = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn25407(m, kx)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	goto b
bw:
	dT = dQ
	goto bx
by:
	dU = dQ
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto bF
bB:
	dY = dX * 28
	W = ba
cD:
	*(*int32)(unsafe.Add(a, uint32(W))) = 8882867
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(W+12))) = ge
	dZ = 9355702
	*(*int32)(unsafe.Add(a, uint32(W+8))) = dZ
	*(*int32)(unsafe.Add(a, uint32(W+4))) = dZ
	*(*int64)(unsafe.Add(a, uint32(W+20))) = ge
	d0 = 28
	d1 = W + d0
	d2 = dY - d0
	if d2 != 0 {
		dY = d2
		W = d1
		goto cD
	}
	d3 = d1
	goto bC
ct:
	base.MemoryFill(m, d5, int32(0), d6)
	goto cu
cv:
	bT = 0
	bU = bT
	aL = bT
	bV = bT
cE:
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bW = 0
	if aL < bW {
		bX = bW
		goto am
	}
	iH = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	if iH <= aL {
		bX = bW
		goto am
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI+aL<<2)))
	bX = iJ
am:
	X = Fn25532(m, bX)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(g+52)))
	*(*int32)(unsafe.Add(a, uint32(iL+bU))) = X
	if X == 0 {
		goto cF
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < iM {
		goto E
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if iN == 0 {
		goto E
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	switch iP {
	case 0:
		eb = 9355702
		goto an
	case 1:
		goto cG
	case 2:
		goto cH
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	eo = en
	goto cw
cF:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto b
ao:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = Fn25595(m, iW+bV, d+36)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if iY != 0 {
		goto cJ
	}
cK:
	i0 = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if i0 == 0 {
		goto cL
	}
cM:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < i7 {
		goto b
	}
	em = aL + 1
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if em < en {
		bU = bU + 4
		aL = em
		bV = bV + 28
		goto cE
	}
	goto cI
cN:
	Fn25580(m, d+36, iO, X, 0, b)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	goto ao
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Y
	ed = 9355702
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ed
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 8882867
	bY = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if uint32((bY-48)&255) <= 9 {
		goto cO
	}
	eh = bY - 65
	if 25 < uint32(eh) {
		Z = Y
		goto h
	}
	iT = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	ei = iT - 65
	if 25 < uint32(ei) {
		Z = Y
		goto h
	}
	iU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if iU != 0 {
		Z = Y
		goto h
	}
	Z = eh*26 + ei + 1001
h:
	ej = Z
cP:
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ej
	goto ao
ap:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	if iR != 0 {
		goto cN
	}
	goto E
an:
	ec = eb
	goto ap
cG:
	eb = X + 19
	goto an
cH:
	iQ = *(*int32)(unsafe.Add(a, uint32(X)+28))
	d9 = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	if d9 != 0 {
		goto cQ
	}
	ea = 9355702
cR:
	ec = ea
	goto ap
cQ:
	ea = d9
	goto cR
cO:
	ee = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if uint32((ee-58)&255) < 246 {
		Z = Y
		goto h
	}
	ef = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((ef-58)&255) < 246 {
		Z = Y
		goto h
	}
	iS = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if iS != 0 {
		Z = Y
		goto h
	}
	eg = 10
	ej = (bY*eg+ee)*eg + ef - 5327
	goto cP
cJ:
	Fn25594(m, d+36)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	goto cK
cL:
	ek = *(*int32)(unsafe.Add(a, uint32(at)))
	i1 = Fn27955(m, ek)
	a = m.M
	i2 = Fn26909(m, ek, i1)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(at)+4))
	i3 = Fn27955(m, el)
	a = m.M
	i4 = Fn26909(m, el, i3)
	a = m.M
	bZ = 37
	i5 = *(*int32)(unsafe.Add(a, uint32(at)+16))
	i6 = *(*int32)(unsafe.Add(a, uint32(at)+20))
	*(*int32)(unsafe.Add(a, uint32(at)+24)) = ((i4+i2*bZ)*bZ+i5)*bZ + i6
	goto cM
cx:
	eq = jg
	goto cy
cz:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	goto b
cA:
	jl = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn25407(m, jl)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto cB
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ce
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kM == 0 {
		bi = bh
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn25407(m, kN)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	bi = bh
	goto n
p:
	if bg <= 0 {
		ce = aQ
		bh = ab
		goto F
	}
	eE = 0
	cc = eE
	aR = eE
	ae = aQ
cS:
	kz = *(*int32)(unsafe.Add(a, uint32(k)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz+aR))))
	if kA != 3 {
		aw = ae
		goto q
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < kB {
		aw = ae
		goto q
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cd = kD + cc
	kE = Fn26388(m, kC, cd)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	if kE != 0 {
		aw = ae
		goto q
	}
	kG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn26384(m, kG, cd, aR, b)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < kI {
		aw = ae
		goto q
	}
	eF = ae << 2
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eF+kJ))) = cd
	kK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kK+eF))) = aR
	aw = ae + 1
q:
	eG = aR + 1
	kL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eG < kL {
		cc = cc + 28
		aR = eG
		ae = aw
		goto cS
	}
	ce = aw
	bh = ab
	goto F
cC:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if jp <= 0 {
		ce = b1
		bh = aK
		goto F
	}
	b2 = 0
	aa = b2
	b3 = b2
	z = dO
	x = b1
	b4 = b2
	aM = aK
	au = O
cT:
	jq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	q = jq + b3
	if z == 0 {
		goto cU
	}
	b5 = 0
	jF = *(*int32)(unsafe.Add(a, uint32(q)))
	jG = *(*int32)(unsafe.Add(a, uint32(z)))
	jH = Fn27948(m, jF, jG)
	a = m.M
	if jH != 0 {
		aN = b5
		goto r
	}
	jI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	jK = Fn27948(m, jI, jJ)
	a = m.M
	if jK != 0 {
		aN = b5
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if et != jL {
		aN = b5
		goto r
	}
	if 0 < et {
		aN = 1
		goto r
	}
	jM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	jN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jO = Fn27948(m, jM, jN)
	a = m.M
	aN = base.B2i32(jO == 0)
r:
	if aN == 0 {
		goto aq
	}
	jP = *(*int32)(unsafe.Add(a, uint32(k)))
	jQ = 1
	*(*uint8)(unsafe.Add(a, uint32(jP+aa))) = uint8(jQ)
	jR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < jR {
		goto G
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jT = Fn26388(m, jS, q)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	if jT != 0 {
		aO = z
		A = x
		ab = aM
		ac = au
		goto s
	}
	jV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn26384(m, jV, q, aa, b)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < jX {
		goto G
	}
	eu = x << 2
	jY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eu+jY))) = q
	jZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jZ+eu))) = aa
	aO = z
	A = x + 1
	ab = aM
	ac = au
s:
	kg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < kg {
		goto G
	}
	eA = aa + 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eA < bf {
		aa = eA
		b3 = b3 + 28
		z = aO
		x = A
		b4 = b4 + 4
		aM = ab
		au = ac
		goto cT
	}
	if bf <= 0 {
		bg = bf
		aQ = A
		goto p
	}
	if ac <= 0 {
		bg = bf
		aQ = A
		goto p
	}
	eB = 0
	aP = eB
	b9 = eB
	ad = A
cV:
	kk = *(*int32)(unsafe.Add(a, uint32(k)))
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(kk+aP))))
	if kl != 2 {
		K = ad
		goto t
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < km {
		K = ad
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ca = ko + b9
	kp = Fn26388(m, kn, ca)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	if kp != 0 {
		K = ad
		goto t
	}
	kr = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn26384(m, kr, ca, aP, b)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < kt {
		K = ad
		goto t
	}
	eC = ad << 2
	ku = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(eC+ku))) = ca
	kv = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(kv+eC))) = aP
	K = ad + 1
t:
	eD = aP + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cb <= eD {
		bg = cb
		aQ = K
		goto p
	}
	if K < A+ac {
		aP = eD
		b9 = b9 + 28
		ad = K
		goto cV
	}
	bg = cb
	aQ = K
	goto p
cW:
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kh == 0 {
		goto b
	}
	ki = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn25407(m, ki)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	goto b
G:
	goto cW
aq:
	bd = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	if j0 <= bd {
		ey = bd
		goto cX
	}
	b7 = bd
	ev = bd
cY:
	j1 = *(*int32)(unsafe.Add(a, uint32(b6)+28))
	be = j1 + b7
	b8 = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(q)))
	j3 = *(*int32)(unsafe.Add(a, uint32(be)))
	j4 = Fn27948(m, j2, j3)
	a = m.M
	if j4 != 0 {
		av = b8
		goto u
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	j7 = Fn27948(m, j5, j6)
	a = m.M
	if j7 != 0 {
		av = b8
		goto u
	}
	ew = *(*int32)(unsafe.Add(a, uint32(q)+16))
	j8 = *(*int32)(unsafe.Add(a, uint32(be)+16))
	if ew != j8 {
		av = b8
		goto u
	}
	if 0 < ew {
		av = 1
		goto u
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(be)+8))
	kb = Fn27948(m, j9, ka)
	a = m.M
	av = base.B2i32(kb == 0)
u:
	if av != 0 {
		goto cZ
	}
	ex = ev + 1
	kc = *(*int32)(unsafe.Add(a, uint32(b6)+32))
	if ex < kc {
		b7 = b7 + 28
		ev = ex
		goto cY
	}
cZ:
	ey = base.B2i32(av != 0)
cX:
	kd = *(*int32)(unsafe.Add(a, uint32(k)))
	ez = kd + aa
	if ey != 0 {
		goto c0
	}
	kf = 3
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(kf)
	aO = z
	A = x
	ab = aM
	ac = au
	goto s
cU:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+20)))
	if jr != 1 {
		goto aq
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jt = *(*int32)(unsafe.Add(a, uint32(js+b4)))
	ju = *(*int32)(unsafe.Add(a, uint32(k)))
	jv = 1
	*(*uint8)(unsafe.Add(a, uint32(ju+aa))) = uint8(jv)
	jw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < jw {
		bc = x
		goto H
	}
	jx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	jy = Fn26388(m, jx, q)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	if jy != 0 {
		bc = x
		goto H
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Fn26384(m, jA, q, 0, b)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < jC {
		bc = x
		goto H
	}
	es = x << 2
	jD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(es+jD))) = q
	jE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(jE+es))) = 0
	bc = x + 1
H:
	aO = q
	A = bc
	ab = jt
	ac = au
	goto s
c0:
	ke = 2
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(ke)
	aO = z
	A = x
	ab = aM
	ac = au + 1
	goto s
cq:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kR
	goto cr
cs:
	kU = *(*int32)(unsafe.Add(a, uint32(c)))
	kV = *(*int32)(unsafe.Add(a, uint32(y)+36))
	Fn25474(m, d+36, kU, kV, b)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 36
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(c)))
	kZ = *(*int32)(unsafe.Add(a, uint32(y)+32))
	Fn25474(m, d+4, kY, kZ, b)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	k3 = Fn25493(m, kX, d+4, d+32, 1, 800, k1, k2)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if k5 != 0 {
		goto c1
	}
c2:
	eH = 0
	k7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if k7 <= eH {
		goto c3
	}
	eI = eH
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eI
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if k8 == 0 {
		goto b
	}
	Fn25594(m, d+36)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	goto b
c1:
	Fn25594(m, d+4)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	goto c2
c3:
	eI = int32(uint32(k3)>>3)&127 + 1
	goto c4
c5:
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aJ
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = eK
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 0
	lk = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+12))
	ay = m.T0[ll].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = ay
	ln = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < ln {
		goto I
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if lo == 0 {
		goto I
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	switch lp {
	case 0:
		eN = 9355702
		goto ar
	case 1:
		goto c6
	case 2:
		goto c7
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	lf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	lh = m.T0[lg].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	if lh != 0 {
		goto c5
	}
	goto bH
as:
	t = ax + -32
	C = ax + -60
	h = ax + -24
	eW = 0
	lw = m.G0
	r = lw - 32
	m.G0 = r
	lx = *(*int32)(unsafe.Add(a, uint32(b)))
	if eW < lx {
		goto c8
	}
	ly = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cg = ly << 3
	bj = eW
	eY = -1
c9:
	lz = *(*int32)(unsafe.Add(a, uint32(s)+36))
	if lz == 0 {
		goto at
	}
	lA = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if lA == 0 {
		goto da
	}
db:
	lH = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(lH)
	lI = *(*int32)(unsafe.Add(a, uint32(s)+36))
	lJ = Fn26377(m, lI, C, r+4)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if lL == 0 {
		goto at
	}
	if h == 0 {
		goto v
	}
	lM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < lM {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bj
	lN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if lN == 1 {
		goto dc
	}
	ci = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ci != 0 {
		goto dd
	}
de:
	e1 = Fn25405(m, 36)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
	if e1 != 0 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
v:
	lW = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(lW)
	*(*int32)(unsafe.Add(a, uint32(t))) = lJ
l:
	m.G0 = r + 32
	mG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if mG != 0 {
		goto dg
	}
dh:
	fl = 0
	mI = *(*int32)(unsafe.Add(a, uint32(b)))
	if mI <= fl {
		goto di
	}
dj:
	fn = -1
	fp = 0
	fq = fn
	fr = fl
	fs = fn
	ft = g + 84
dk:
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(fp)
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = fq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = fs
	*(*int32)(unsafe.Add(a, uint32(B))) = fr
	mN = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if mO != 0 {
		goto A
	}
	cm = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if cm == 0 {
		goto A
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cm)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	m.T0[mQ].(func(*base.Module, int32))(m, cm)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto A
dl:
	Fn25580(m, ax+-60, eK, ay, 0, b)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	goto as
I:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	eP = 9355702
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eP
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8882867
	cf = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if uint32((cf-48)&255) <= 9 {
		goto dm
	}
	eT = cf - 65
	if 25 < uint32(eT) {
		ag = af
		goto i
	}
	lt = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	eU = lt - 65
	if 25 < uint32(eU) {
		ag = af
		goto i
	}
	lu = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if lu != 0 {
		ag = af
		goto i
	}
	ag = eT*26 + eU + 1001
i:
	eV = ag
dn:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = eV
	goto as
au:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if lr != 0 {
		goto dl
	}
	goto I
ar:
	eO = eN
	goto au
c6:
	eN = ay + 19
	goto ar
c7:
	lq = *(*int32)(unsafe.Add(a, uint32(ay)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	if eL != 0 {
		goto do
	}
	eM = 9355702
dp:
	eO = eM
	goto au
do:
	eM = eL
	goto dp
dm:
	eQ = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if uint32((eQ-58)&255) < 246 {
		ag = af
		goto i
	}
	eR = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((eR-58)&255) < 246 {
		ag = af
		goto i
	}
	ls = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if ls != 0 {
		ag = af
		goto i
	}
	eS = 10
	eV = (cf*eS+eQ)*eS + eR - 5327
	goto dn
c8:
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(eX)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(eX)
	goto l
dq:
	if bk < 0 {
		goto dr
	}
	mD = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(mD)
	mE = *(*int32)(unsafe.Add(a, uint32(s)+44))
	mF = *(*int32)(unsafe.Add(a, uint32(mE+bk<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = mF
	goto l
at:
	lX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lY = *(*int32)(unsafe.Add(a, uint32(s)+40))
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+48))
	l2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cj = Fn25493(m, lX, C, lY, lZ, cg, l2, l3)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	if 0 <= cj {
		goto ds
	}
	e4 = cg
	bk = eY
dt:
	if h == 0 {
		goto J
	}
	mg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e5 = e4 - mg<<3
	if e5 <= 0 {
		goto J
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	mh = *(*int32)(unsafe.Add(a, uint32(e6)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	mj = m.T0[mi].(func(*base.Module, int32) int32)(m, e6)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	if mj == 0 {
		goto J
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(e7)))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+12))
	az = m.T0[mm].(func(*base.Module, int32) int32)(m, e7)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = az
	mo = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < mo {
		goto K
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if mp == 0 {
		goto K
	}
	mq = *(*int32)(unsafe.Add(a, uint32(h)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	switch mr {
	case 0:
		fa = 9355702
		goto av
	case 1:
		goto du
	case 2:
		goto dv
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
da:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	lB = Fn27955(m, eZ)
	a = m.M
	lC = Fn26909(m, eZ, lB)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lD = Fn27955(m, e0)
	a = m.M
	lE = Fn26909(m, e0, lD)
	a = m.M
	ch = 37
	lF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	lG = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = ((lE+lC*ch)*ch+lF)*ch + lG
	goto db
dc:
	lO = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lO
	goto v
dd:
	lP = *(*int32)(unsafe.Add(a, uint32(ci)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+4))
	m.T0[lQ].(func(*base.Module, int32))(m, ci)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	goto de
df:
	lT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	lU = Fn25528(m, e1, lT)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = lU
	goto v
ds:
	if h == 0 {
		goto L
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < l5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bj
	l6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if l6 == 1 {
		goto dw
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ck != 0 {
		goto dx
	}
dy:
	e2 = Fn25405(m, 36)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	if e2 == 0 {
		goto dz
	}
	mc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	md = Fn25528(m, e2, mc)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = md
	mf = *(*int32)(unsafe.Add(a, uint32(b)))
	if mf <= 0 {
		goto L
	}
aw:
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(e3)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e3)
	goto l
L:
	e4 = cj & 1023
	bk = int32(uint32(cj) >> 10)
	goto dt
dw:
	l7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l7
	goto L
dx:
	l8 = *(*int32)(unsafe.Add(a, uint32(ck)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	m.T0[l9].(func(*base.Module, int32))(m, ck)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	goto aw
J:
	goto dq
ax:
	my = Fn25595(m, C, r+4)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if mA != 0 {
		goto dA
	}
dB:
	mC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < mC {
		goto dC
	}
	cg = e5
	bj = bj + 1
	eY = bk
	goto c9
dD:
	Fn25580(m, r+4, mq, az, 0, b)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto ax
K:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ah
	fc = 9355702
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = fc
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fc
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 8882867
	cl = int32(*(*int8)(unsafe.Add(a, _consts[12])))
	if uint32((cl-48)&255) <= 9 {
		goto dE
	}
	fg = cl - 65
	if 25 < uint32(fg) {
		ai = ah
		goto j
	}
	mv = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	fh = mv - 65
	if 25 < uint32(fh) {
		ai = ah
		goto j
	}
	mw = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if mw != 0 {
		ai = ah
		goto j
	}
	ai = fg*26 + fh + 1001
j:
	fi = ai
dF:
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 7
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = fi
	goto ax
ay:
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if mt != 0 {
		goto dD
	}
	goto K
av:
	fb = fa
	goto ay
du:
	fa = az + 19
	goto av
dv:
	ms = *(*int32)(unsafe.Add(a, uint32(az)+28))
	e8 = *(*int32)(unsafe.Add(a, uint32(ms)+4))
	if e8 != 0 {
		goto dG
	}
	e9 = 9355702
dH:
	fb = e9
	goto ay
dG:
	e9 = e8
	goto dH
dE:
	fd = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if uint32((fd-58)&255) < 246 {
		ai = ah
		goto j
	}
	fe = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	if uint32((fe-58)&255) < 246 {
		ai = ah
		goto j
	}
	mu = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if mu != 0 {
		ai = ah
		goto j
	}
	ff = 10
	fi = (cl*ff+fd)*ff + fe - 5327
	goto dF
dA:
	Fn25594(m, r+4)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	goto dB
dC:
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fj)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fj)
	goto l
dr:
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(fk)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(fk)
	goto l
dg:
	Fn25594(m, ax+-60)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto dh
dI:
	mK = *(*int32)(unsafe.Add(a, uint32(j)+56))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(j)+60))
	mM = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fp = fm
	fq = fo
	fr = mK
	fs = mL
	ft = mM + fo<<2
	goto dk
di:
	fm = 1
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+36)))
	if mJ&fm != 0 {
		goto dI
	}
	goto dj
bI:
	mT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if 0 <= mT {
		goto dJ
	}
	if aT == 0 {
		D = bl
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	D = bl
w:
	fD = 156
	if b == 0 {
		goto x
	}
	if D < 0 {
		goto x
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < m2 {
		goto x
	}
	if D < fD {
		goto dK
	}
	if fD == D {
		goto dL
	}
	fF = 15
dM:
	fG = fF
dN:
	*(*int32)(unsafe.Add(a, uint32(b))) = fG
x:
	fH = D
	goto bJ
dJ:
	if aT == 0 {
		goto dO
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fu = 9355702
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+4)))
	switch mV {
	case 0:
		co = fu
		goto M
	case 1:
		goto dP
	case 2:
		goto dQ
	default:
	}
dR:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+4)))
	switch m0 {
	case 0:
		fC = 9355702
		goto aA
	case 1:
		goto dS
	case 2:
		goto dT
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	mU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bn = mU
	goto az
dU:
	if mZ == 0 {
		goto dV
	}
	fz = 2
dW:
	*(*int32)(unsafe.Add(a, uint32(aT))) = fz
	bn = bm
	goto az
N:
	mZ = Fn27948(m, co, cp)
	a = m.M
	goto dU
dX:
	cp = cn + 19
	goto N
M:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+4)))
	switch mX {
	case 0:
		cp = fu
		goto N
	case 1:
		goto dX
	case 2:
		goto dY
	default:
		goto dR
	}
dP:
	co = bm + 19
	goto M
dQ:
	mW = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	if fv != 0 {
		goto dZ
	}
	fw = 9355702
d0:
	co = fw
	goto M
dZ:
	fw = fv
	goto d0
dY:
	mY = *(*int32)(unsafe.Add(a, uint32(cn)+28))
	fx = *(*int32)(unsafe.Add(a, uint32(mY)+4))
	if fx != 0 {
		goto d1
	}
	fy = 9355702
d2:
	cp = fy
	goto N
d1:
	fy = fx
	goto d2
dV:
	fz = 1
	goto dW
aB:
	aA = Fn27955(m, cq)
	a = m.M
	if 156 < aA {
		D = aA
		goto w
	}
	if aA == 0 {
		D = aA
		goto w
	}
	base.MemoryCopy(m, bu, cq, aA)
	D = aA
	goto w
aA:
	cq = fC
	goto aB
dS:
	fC = bn + 19
	goto aA
dT:
	m1 = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(m1)+4))
	if fA != 0 {
		goto d3
	}
	fB = 9355702
d4:
	cq = fB
	goto aB
d3:
	fB = fA
	goto d4
dK:
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(bu+D))) = uint8(fE)
	m3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if m3 == -124 {
		fG = fE
		goto dN
	}
	goto x
dL:
	fF = -124
	goto dM
bK:
	ct = cs
	fK = fJ
	fL = cs
d5:
	m8 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(m8+ct)))
	if cu != 0 {
		goto d6
	}
	cv = fK
d7:
	fM = fL + 1
	if fM < cv {
		ct = ct + 4
		fK = cv
		fL = fM
		goto d5
	}
	goto bL
d6:
	m9 = *(*int32)(unsafe.Add(a, uint32(cu)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)+4))
	m.T0[na].(func(*base.Module, int32))(m, cu)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(E)+32))
	cv = nc
	goto d7
bM:
	fN = cw - 4
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO != 0 {
		goto d8
	}
d9:
	Fn24872(m, fN)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto bN
d8:
	cx = fO * 28
ea:
	fP = cx + cw
	nf = *(*int32)(unsafe.Add(a, uint32(fP-16)))
	if nf != 0 {
		goto eb
	}
ec:
	fQ = cx - 28
	if fQ != 0 {
		cx = fQ
		goto ea
	}
	goto d9
eb:
	Fn25594(m, fP-28)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	goto ec
bO:
	no = *(*int32)(unsafe.Add(a, uint32(cy)))
	np = *(*int32)(unsafe.Add(a, uint32(no)+4))
	m.T0[np].(func(*base.Module, int32))(m, cy)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto bP
bR:
	nr = *(*int32)(unsafe.Add(a, uint32(cA)))
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	m.T0[ns].(func(*base.Module, int32))(m, cA)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto bS
bT:
	nu = *(*int32)(unsafe.Add(a, uint32(cB)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	m.T0[nv].(func(*base.Module, int32))(m, cB)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	goto bU
bV:
	nx = *(*int32)(unsafe.Add(a, uint32(cC)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	m.T0[ny].(func(*base.Module, int32))(m, cC)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	goto bW
bX:
	nA = *(*int32)(unsafe.Add(a, uint32(cD)))
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	m.T0[nB].(func(*base.Module, int32))(m, cD)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto bY
a1:
	f6 = f3
	cE = 0
	f7 = f5
ed:
	nD = *(*int32)(unsafe.Add(a, uint32(aj)))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	cF = *(*int32)(unsafe.Add(a, uint32(nE+cE)))
	if cF != 0 {
		goto ee
	}
	cG = f7
ef:
	f8 = f6 + 1
	if f8 < cG {
		f6 = f8
		cE = cE + 12
		f7 = cG
		goto ed
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if f9 == 0 {
		goto S
	}
	bp = f9
	goto a2
ee:
	nF = *(*int32)(unsafe.Add(a, uint32(cF)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	m.T0[nG].(func(*base.Module, int32))(m, cF)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cG = nI
	goto ef
a3:
	nK = *(*int32)(unsafe.Add(a, uint32(bp)))
	Fn25407(m, nK)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	goto a4
aJ:
	Fn2372(m, 0, 8841093)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 2
	aC = F
	goto k
eg:
	aS = Fn9485(m, L&2147483640+24)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(aS))) = 94489280513
	ga = aS + 16
	if L != 0 {
		goto eh
	}
ei:
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(aB))) = aS
	nV = 0
	*(*uint8)(unsafe.Add(a, uint32(L+ga))) = uint8(nV)
	aC = F
	goto k
aK:
	nT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if nT != 0 {
		goto eg
	}
	goto aL
eh:
	base.MemoryCopy(m, ga, F+16, L)
	goto ei
}
func Fn4667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var fW, b, fX, fY, fZ, f0, bN, ac, bO, o, f1, bP, bQ, s, f2, f3 int32
	var e, bR, f4, f5, c, f6, bS, bT, f7, f8, ad, ae, f9, bU, af, bV int32
	var V, W, ga, bW, gb, gc, bX, ag, bY, ah, t, gd, ge, g, bZ, gf int32
	var gg, k, b0, gh, gi, l, b1, gj, gk, b2, b3, gl, gm, b4, b5, gn int32
	var b6, b7, gp, gq, gr, b8, h, gs, gt, gu, d, f, ai, u, gv, b9 int32
	var aj, ak, al, ca, cb, cc, am, cd, an, ao, gw, ce, ap, aq, ar, cf int32
	var cg, ch, as, ci, at, gx, G, gy, cj, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, w, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU int32
	var ck, gV, au, gW, gX, p, gY, gZ, g0, g1, g2, cl, g3, g4, g5, x int32
	var g6, g7, g8, g9, ha, cm, hb, hc, hd, he, hf, y, hg, hh, hi, hj int32
	var hk, v, hl, X, hm, hn, ho, hp, hq, hr, z, hs, ht, hu, hv, Y int32
	var hw, cn, hx, hy, hz, hA, hB, hC, hD, hE, hF, co, hG, cp, hH, cq int32
	var hI, hJ, hK, cr, H, I, hL, cs, hM, hN, hO, hP, ct, hQ, cu, hR int32
	var cv, hS, hT, hU, hV, hW, av, aw, ax, cw, cx, hX, hY, hZ, cy, h0 int32
	var ay, cz, cA, cB, cC, h1, az, cD, cE, cF, h2, cG, cH, h3, h4, h5 int32
	var cI, i, h6, h7, aA, h8, cJ, cK, aB, aC, cL, h9, cM, ia, cN, aD int32
	var cO, aE, ib, cP, ic, id, ie, cQ, cR, cS, ig, ih, ii, ij, J, ik int32
	var cT, il, im, in, io, ip, aF, aG, aH, cU, cV, iq, ir, is, cW, it int32
	var aI, cX, cY, cZ, c0, iu, aJ, c1, iv, iw, c2, ix, iy, iz, iA, c3 int32
	var c4, c5, iB, iC, iD, iE, K, iF, c6, iG, iH, iI, iJ, iK, aK, aL int32
	var aM, c7, c8, iL, iM, iN, c9, iO, aN, da, db, dc, dd, iP, aO, de int32
	var iQ, iR, iS, iT, iU, df, dg, dh, iV, di, aP, iW, iX, L, r, iY int32
	var aQ, iZ, dj, dk, i0, dl, i1, i2, dm, i3, i4, dn, i5, i6, do, i7 int32
	var i8, dp, i9, dq, ja, dr, jb, ds, jc, jd, je, jf, jg, jh, ji, jj int32
	var aR, aS, aT, dt, du, jk, jl, jm, dv, jn, aU, dw, dx, dy, dz, jo int32
	var aV, dA, jp, jq, dB, jr, js, jt, ju, dC, dD, dE, jv, jw, jx, jy int32
	var N, jz, dF, jA, jB, jC, jD, jE, aW, aX, aY, dG, dH, jF, jG, jH int32
	var dI, jI, aZ, dJ, dK, dL, dM, jJ, a0, dN, jK, jL, A, jM, jN, jO int32
	var jP, jQ, jR, B, jS, jT, jU, jV, jW, jX, jY, a1, a2, a3, dO, dP int32
	var jZ, j0, j1, dQ, j2, a4, dR, dS, dT, dU, j3, a5, dV, j4, j5, a6 int32
	var a7, a8, dW, dX, j6, j7, j8, dY, j9, a9, dZ, d0, d1, d2, ka, ba int32
	var d3, kb, kc, kd, ke, kf, Z, kg, kh, ki, kj, kk, kl, km, kn, d4 int32
	var ko, kp, kq, kr, d5, C, D, ks, d6, kt, ku, kv, kw, d7, kx, d8 int32
	var d9, ky, ea, eb, kz, kA, kB, kC, bb, bc, bd, ec, ed, kD, kE, kF int32
	var ee, kG, be, ef, eg, eh, ei, kH, bf, ej, kI, kJ, ek, kK, kL, kM int32
	var kN, el, kO, kP, kQ, em, en, eo, kR, kS, kT, ep, E, F, kU, eq int32
	var kV, kW, kX, O, kY, er, kZ, es, et, k0, k1, k2, k3, bg, bh, bi int32
	var eu, ev, k4, k5, k6, ew, k7, bj, ex, ey, ez, eA, k8, bk, eB, k9 int32
	var la, lb, lc, eC, ld, eD, le, eE, P, lf, lg, lh, eF, n, li, eG int32
	var eH, eI, lj, eJ, lk, ll, eK, eL, eM, lm, ln, eN, lo, lp, eO, lq int32
	var lr, eP, ls, lt, eQ, lu, lv, eR, lw, eS, lx, eT, ly, lz, lA, lB int32
	var lC, lD, lE, eU, lF, lG, lH, lI, bl, bm, bn, eV, eW, lJ, lK, lL int32
	var eX, lM, bo, eY, eZ, e0, e1, lN, bp, e2, lO, lP, e3, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, e4, e5, e6, lY, lZ, l5, l6, Q, l7, e7, l8 int32
	var l9, ma, mb, mc, bq, br, bs, e8, e9, md, me, mf, fa, mg, bt, fb int32
	var fc, fd, fe, mh, bu, ff, fg, fh, mi, fi, fj, mj, mk, ml, fk, j int32
	var mm, mn, bv, bw, bx, fl, fm, mo, mp, mq, fn, mr, by, fo, fp, fq int32
	var fr, ms, bz, fs, mt, mu, mv, ft, mw, mx, my, mz, fu, fv, fw, mA int32
	var mB, mC, mD, R, mE, fx, mF, mG, mH, mI, mJ, bA, bB, bC, fy, fz int32
	var mK, mL, mM, fA, mN, bD, fB, fC, fD, fE, mO, bE, fF, mP, mQ, mR int32
	var fG, mS, mT, mU, mV, fH, fI, fJ, mW, mX, mY, mZ, S, m0, fK, m1 int32
	var m2, m3, m4, m5, bF, bG, bH, fL, fM, m6, m7, m8, fN, m9, bI, fO int32
	var fP, fQ, fR, na, bJ, fS, nb, nc, nd, ne, T, U, bK, nf, bL, ng int32
	var aa, nh, bM, ni, fT, fU, nj, nk, nl, ab, nm, nn, no, np, nq, nr int32
	var ns, nt, fV, q, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var nL, nM, nN, nO, nP, nQ int64
	var nR, nS, nT, nU, nV float64
	_, _ = f7, nk
	fW = m.G0
	b = fW - 528
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = 0
	fX = Fn11253(m)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fX
	fZ = Fn4665(m, l0, l1, b+512, 0)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ == -1 {
		q = -1
		goto i
	}
	bN = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bO == bN {
		q = bN
		goto i
	}
	o = l4 & 2
	f1 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	bP = 0
	bQ = bO
	s = f1
aL:
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if f2&4 != 0 {
		goto aM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	e = f3
	bR = s + 24
aN:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch f4 {
	case 0:
		goto d
	default:
		c = s
	case 10:
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 1
	if e == 0 {
		goto aQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+512))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bT == 0 {
		goto aR
	}
	ad = bT
aS:
	ae = *(*int32)(unsafe.Add(a, uint32(bS)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ae+(f9|ad)<<2)))
	if bU == -1 {
		goto aT
	}
	af = bU + ae
	bV = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if bV == e {
		ah = af
		goto E
	}
	V = af
	W = bV
aU:
	ga = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if ga != ad {
		goto x
	}
	if W == 0 {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bW != gb {
		goto x
	}
	gc = Fn27942(m, W+16, e+16, bW)
	a = m.M
	if gc == 0 {
		ah = V
		goto E
	}
x:
	bX = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if bX == -1 {
		goto aV
	}
	ag = bX + ae
	bY = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if bY != e {
		V = ag
		W = bY
		goto aU
	}
	ah = ag
E:
	t = ah
F:
	if t == 0 {
		goto aW
	}
	ge = *(*int32)(unsafe.Add(a, uint32(t)))
	g = Fn11250(m, ge, 8814154, 4)
	a = m.M
	if g == 0 {
		goto aX
	}
	gg = *(*int32)(unsafe.Add(a, uint32(t)))
	k = Fn11250(m, gg, 8709626, 8)
	a = m.M
	if k == 0 {
		goto aY
	}
	gi = *(*int32)(unsafe.Add(a, uint32(t)))
	l = Fn11250(m, gi, 8472438, 11)
	a = m.M
	if l == 0 {
		goto aZ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = Fn11250(m, gk, 8690433, 7)
	a = m.M
	if b2 == 0 {
		goto a0
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32((gm-7)&255) <= 2 {
		goto a1
	}
	gt = Fn11659(m, b2)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	if gt != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+212))
	if d == ai {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if u == gv {
		goto a2
	}
a3:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if d == ao {
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if gw == u {
		goto a4
	}
a5:
	switch u - 3 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3:
		goto a9
	case 4:
		goto ba
	case 5:
		goto bb
	case 6:
		goto bc
	default:
	case 8:
		goto bd
	case 13:
		goto be
	case 16:
		goto bf
	case 21:
		goto bg
	case 24:
		goto bh
	}
c:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch lb - 1 {
	case 0:
		goto bi
	default:
	case 3:
		goto bj
	case 4:
		goto bk
	case 5:
		goto bl
	}
u:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if lG != 0 {
		goto bm
	}
	bl = 0
	bm = *(*int32)(unsafe.Add(a, _consts[17]))
	if bm == bl {
		bp = bl
		goto G
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	if eV == 1 {
		e1 = bn
		goto H
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+24)))
	if lJ&252 == 204 {
		goto bn
	}
	bo = bn
	eY = eV
bo:
	switch eY - 1 {
	case 0:
		e1 = bo
		goto H
	case 1:
		goto bp
	default:
		bp = bl
	}
G:
	e2 = bp
bq:
	lO = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e2
	Fn11871(m, 8683129, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
e:
	Fn11796(m, b+496)
	a = m.M
	nd = m.ExcPending
	if nd != 0 {
		goto a
	}
	q = -1
i:
	Fn11796(m, b+512)
	a = m.M
	nu = m.ExcPending
	if nu == 0 {
		m.G0 = b + 528
		return q
	}
a:
	return 0
br:
	q = 0
	goto i
aM:
	e = bP
	bR = s + 16
	goto aN
d:
	fV = bQ - 1
	if fV != 0 {
		bP = e
		bQ = fV
		s = bR
		goto aL
	}
	goto br
aO:
	f5 = *(*int32)(unsafe.Add(a, uint32(s)))
	c = f5 + 8
	goto aP
aQ:
	Fn11873(m, 8496522, 0)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	q = -1
	goto i
aR:
	f7 = Fn11765(m, e)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = f8
	goto aS
aT:
	t = 0
	goto F
aV:
	t = 0
	goto F
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn8924(m, 0, 8, 8539001, b)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	q = -1
	goto i
aX:
	bZ = 0
	Fn8924(m, bZ, 8, 9266418, bZ)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	q = -1
	goto i
aY:
	b0 = 0
	Fn8924(m, b0, 8, 9265767, b0)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	q = -1
	goto i
aZ:
	b1 = 0
	Fn8924(m, b1, 8, 9259224, b1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	q = -1
	goto i
a0:
	b3 = 0
	Fn8924(m, b3, 8, 9265722, b3)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	q = -1
	goto i
a1:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if b4 == 10 {
		goto bs
	}
	b6 = c
	b7 = b4
bt:
	switch b7&255 - 2 {
	case 0:
		goto bu
	case 1:
		goto bv
	case 2:
		goto bw
	case 3:
		goto bx
	case 4:
		goto by
	case 5:
		goto bz
	case 6:
		goto bA
	case 7:
		goto bB
	case 8, 9, 13, 15:
		goto bC
	case 10:
		goto bD
	case 11:
		goto bE
	case 12:
		goto bF
	case 14:
		goto bG
	case 16:
		goto bH
	case 17:
		goto bI
	default:
		b8 = 8710061
	}
bJ:
	h = b8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	Fn11871(m, 8680225, b+16)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	q = -1
	goto i
bH:
	b8 = 8704188
	goto bJ
bv:
	h = 8779819
	goto f
bu:
	h = 8799752
	goto f
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	h = 8493834
	goto f
bG:
	h = 8894789
	goto f
bF:
	h = 8890053
	goto f
bz:
	h = 8414624
	goto f
bE:
	h = 8837936
	goto f
bD:
	h = 8838188
	goto f
bB:
	h = 8868385
	goto f
by:
	h = 8757634
	goto f
bx:
	h = 8493975
	goto f
bw:
	h = 8459706
	goto f
bA:
	gp = *(*int32)(unsafe.Add(a, uint32(b6)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	h = gr + 16
	goto f
bs:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+16)))
	b6 = b5 + 8
	b7 = gn
	goto bt
bK:
	Fn11796(m, b+496)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto d
bL:
	Fn11796(m, b+496)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	goto d
bM:
	Fn11796(m, b+496)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto d
bN:
	Fn11796(m, b+496)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	goto d
b:
	U = e + 16
	bK = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(bK) < 3 {
		goto p
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if nf != 34 {
		goto p
	}
	bL = bK - 1
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(U+bL))))
	if ng != 34 {
		goto p
	}
	aa = 1
bO:
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(U+aa))))
	if nh == 34 {
		goto bP
	}
	fT = aa
bQ:
	fU = fT + 1
	if uint32(fU) < uint32(bL) {
		aa = fU
		goto bO
	}
	nj = *(*int32)(unsafe.Add(a, uint32(l3)))
	nk = Fn11285(m, nj, e, b+496)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	goto d
q:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = T
	goto b
j:
	T = 262
	goto q
bR:
	Fn11796(m, b+496)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	goto d
bS:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch mR - 1 {
	case 0:
		goto I
	default:
	case 5:
		goto bT
	}
J:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[17]))
	if bG == bF {
		bJ = bF
		goto K
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if fL == 1 {
		fR = bH
		goto L
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bG)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(fM)+24)))
	if m6&252 == 204 {
		goto bU
	}
	bI = bH
	fO = fL
bV:
	switch fO - 1 {
	case 0:
		fR = bI
		goto L
	case 1:
		goto bW
	default:
		bJ = bF
	}
K:
	fS = bJ
bX:
	nb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fS
	Fn11871(m, 8683129, b+240)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto e
bY:
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch mv - 1 {
	case 0:
		goto M
	default:
	case 5:
		goto bZ
	}
N:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[17]))
	if bB == bA {
		bE = bA
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if fy == 1 {
		fE = bC
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bB)))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+24)))
	if mK&252 == 204 {
		goto b0
	}
	bD = bC
	fB = fy
b1:
	switch fB - 1 {
	case 0:
		fE = bD
		goto P
	case 1:
		goto b2
	default:
		bE = bA
	}
O:
	fF = bE
b3:
	mP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fF
	Fn11871(m, 8683129, b+208)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	goto e
b4:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[17]))
	if bw == bv {
		bz = bv
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if fl == 1 {
		fr = bx
		goto R
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bw)))
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+24)))
	if mo&252 == 204 {
		goto b5
	}
	by = bx
	fo = fl
b6:
	switch fo - 1 {
	case 0:
		fr = by
		goto R
	case 1:
		goto b7
	default:
		bz = bv
	}
Q:
	fs = bz
b8:
	mt = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mt
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fs
	Fn11873(m, 8683911, b+304)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	goto e
b9:
	Fn11796(m, b+496)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto d
S:
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	if br == bq {
		bu = bq
		goto T
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if e8 == 1 {
		fe = bs
		goto U
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(br)))
	md = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+24)))
	if md&252 == 204 {
		goto ca
	}
	bt = bs
	fb = e8
cb:
	switch fb - 1 {
	case 0:
		fe = bt
		goto U
	case 1:
		goto cc
	default:
		bu = bq
	}
T:
	ff = bu
cd:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fg == 10 {
		goto ce
	}
	fi = c
	fj = fg
cf:
	switch fj&255 - 2 {
	case 0:
		goto cg
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		goto ck
	case 5:
		goto cl
	case 6:
		goto cm
	case 7:
		goto cn
	case 8, 9, 13, 15:
		goto co
	case 10:
		goto cp
	case 11:
		goto cq
	case 12:
		goto cr
	case 14:
		goto cs
	case 16:
		goto ct
	case 17:
		goto cu
	default:
		fk = 8710061
	}
cv:
	j = fk
g:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ff
	Fn11871(m, 8566616, b+272)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Q
	l7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if l7&64 != 0 {
		goto cw
	}
	e7 = 262
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e7
	l8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if l8 != 4 {
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	if l9 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto cy
	}
cz:
	if 7 < uint32(l4) {
		goto b
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if mb != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e
	Fn8924(m, 0, 8, 9268424, b+288)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto S
W:
	l6 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	Q = l6
	goto V
cA:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	lQ = *(*int32)(unsafe.Add(a, uint32(e3)+12))
	if lQ == 0 {
		goto W
	}
	lR = *(*int32)(unsafe.Add(a, _consts[18]))
	lS = Fn4668(m, e3, lR)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if lS == -1 {
		goto cB
	}
cC:
	e4 = 9272111
	e5 = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	lY = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	lZ = Fn11779(m, e4, e5, e6+16, lY, e4, e5)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	Q = lZ
	goto V
y:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[17]))
	if bh == bg {
		bk = bg
		goto X
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if eu == 1 {
		eA = bi
		goto Y
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bh)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+24)))
	if k4&252 == 204 {
		goto cD
	}
	bj = bi
	ex = eu
cE:
	switch ex - 1 {
	case 0:
		eA = bj
		goto Y
	case 1:
		goto cF
	default:
		bk = bg
	}
X:
	eB = bk
cG:
	k9 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	Fn11871(m, 8683018, b+176)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	goto e
Z:
	if es != 4 {
		goto b
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(et)+16))
	if k0 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto cH
	}
cI:
	if 7 < uint32(l4) {
		goto b
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if k2 != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e
	Fn8924(m, 0, 8, 9268424, b+192)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	goto y
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = O
	kY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if kY&64 != 0 {
		goto cJ
	}
	er = 262
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = er
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	es = kZ
	et = O
	goto Z
ab:
	kX = *(*int32)(unsafe.Add(a, uint32(f)+168))
	O = kX
	goto aa
cL:
	nU = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nU
	T = 5
	goto q
cM:
	kW = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = kW
	T = 4
	goto q
cN:
	ek = *(*int32)(unsafe.Add(a, uint32(c)))
	kK = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	if kK == 0 {
		goto ab
	}
	kL = *(*int32)(unsafe.Add(a, _consts[19]))
	kM = Fn4668(m, ek, kL)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if kM == -1 {
		goto cO
	}
	ep = el + 16
	E = Fn27955(m, ep)
	a = m.M
	F = Fn9485(m, E&-8+24)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = 94489280513
	eq = F + 16
	if E != 0 {
		goto cP
	}
cQ:
	kV = 0
	*(*uint8)(unsafe.Add(a, uint32(E+eq))) = uint8(kV)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = F
	es = E
	et = F
	goto Z
k:
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch kn - 1 {
	case 0:
		goto ac
	default:
	case 3:
		goto cR
	case 4:
		goto cS
	case 5:
		goto cT
	}
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[17]))
	if bc == bb {
		bf = bb
		goto ae
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ec == 1 {
		ei = bd
		goto af
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bc)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+24)))
	if kD&252 == 204 {
		goto cU
	}
	be = bd
	ef = ec
cV:
	switch ef - 1 {
	case 0:
		ei = be
		goto af
	case 1:
		goto cW
	default:
		bf = bb
	}
ae:
	ej = bf
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ej
	Fn11871(m, 8683075, b+144)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	goto e
cY:
	kh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kh == 1954047348 {
		goto c
	}
	ki = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ki == 1702125924 {
		goto bY
	}
	kj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kj == 1701669236 {
		goto bS
	}
	kk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kk != 1919183203 {
		goto cZ
	}
c0:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch km - 1 {
	case 0:
		goto W
	default:
		goto S
	case 5:
		goto cA
	}
v:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch kg - 1 {
	case 0:
		goto ab
	default:
		goto y
	case 3:
		goto cM
	case 4:
		goto cL
	case 5:
		goto cN
	}
z:
	Z = 8493975
	goto v
c1:
	kd = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kd == 880045673 {
		goto k
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ke == 947154537 {
		goto k
	}
	kf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kf != 1818322290 {
		goto cY
	}
	goto z
A:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a7 == a6 {
		ba = a6
		goto ag
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dW == 1 {
		d2 = a8
		goto ah
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a7)))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+24)))
	if j6&252 == 204 {
		goto c2
	}
	a9 = a8
	dZ = dW
c3:
	switch dZ - 1 {
	case 0:
		d2 = a9
		goto ah
	case 1:
		goto c4
	default:
		ba = a6
	}
ag:
	d3 = ba
c5:
	kb = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3
	Fn11871(m, 8682952, b+96)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto e
n:
	a1 = 0
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	if a2 == a1 {
		a5 = a1
		goto ai
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dO == 1 {
		dU = a3
		goto aj
	}
	dP = *(*int32)(unsafe.Add(a, uint32(a2)))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+24)))
	if jZ&252 == 204 {
		goto c6
	}
	a4 = a3
	dR = dO
c7:
	switch dR - 1 {
	case 0:
		dU = a4
		goto aj
	case 1:
		goto c8
	default:
		a5 = a1
	}
ai:
	dV = a5
c9:
	j4 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dV
	Fn11873(m, 8683616, b+112)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	goto A
da:
	Fn11796(m, b+496)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	goto d
db:
	Fn11796(m, b+496)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	goto d
dc:
	Fn11796(m, b+496)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto d
dd:
	B = Fn9459(m)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(B))) = 94489280513
	jT = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+21)) = uint8(jT)
	jU = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = jU
	jV = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(B)+20)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = B
	goto j
de:
	Fn11796(m, b+496)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto d
df:
	Fn11796(m, b+496)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	goto d
dg:
	A = Fn9459(m)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(A))) = 94489280513
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+19)) = uint8(jN)
	jO = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(A)+16)) = uint16(jO)
	jP = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(A)+18)) = uint8(jP)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = A
	goto j
B:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[17]))
	if aX == aW {
		a0 = aW
		goto ak
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dG == 1 {
		dM = aY
		goto al
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aX)))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+24)))
	if jF&252 == 204 {
		goto dh
	}
	aZ = aY
	dJ = dG
di:
	switch dJ - 1 {
	case 0:
		dM = aZ
		goto al
	case 1:
		goto dj
	default:
		a0 = aW
	}
ak:
	dN = a0
dk:
	jK = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = jK
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dN
	Fn11871(m, 8683129, b+384)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = N
	jz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if jz&64 != 0 {
		goto dl
	}
	dF = 262
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dF
	jA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if jA != 4 {
		goto b
	}
	jB = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if jB != 1280070990 {
		goto b
	}
	if o == 0 {
		goto dn
	}
do:
	if 7 < uint32(l4) {
		goto b
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if jD != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = e
	Fn8924(m, 0, 8, 9268424, b+400)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	goto B
an:
	jy = *(*int32)(unsafe.Add(a, uint32(f)+168))
	N = jy
	goto am
dp:
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	jr = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if jr == 0 {
		goto an
	}
	js = *(*int32)(unsafe.Add(a, _consts[24]))
	jt = Fn4668(m, dB, js)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	if jt == -1 {
		goto B
	}
	dC = 9272111
	dD = 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	jv = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	jw = Fn11779(m, dC, dD, dE+16, jv, dC, dD)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	N = jw
	goto am
dq:
	iS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if iS^1702132066|(iT^97) != 0 {
		goto c
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch iU - 1 {
	case 0:
		goto dr
	default:
	case 3:
		goto ds
	case 4:
		goto dt
	case 5:
		goto du
	}
ao:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	if aS == aR {
		aV = aR
		goto ap
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if dt == 1 {
		dz = aT
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(aS)))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(du)+24)))
	if jk&252 == 204 {
		goto dv
	}
	aU = aT
	dw = dt
dw:
	switch dw - 1 {
	case 0:
		dz = aU
		goto aq
	case 1:
		goto dx
	default:
		aV = aR
	}
ap:
	dA = aV
dy:
	jp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = jp
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	Fn11871(m, 8683129, b+448)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto e
C:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[17]))
	if aL == aK {
		aO = aK
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if c7 == 1 {
		dd = aM
		goto as
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+24)))
	if iL&252 == 204 {
		goto dz
	}
	aN = aM
	da = c7
dA:
	switch da - 1 {
	case 0:
		dd = aN
		goto as
	case 1:
		goto dB
	default:
		aO = aK
	}
ar:
	de = aO
dC:
	iQ = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = de
	Fn11871(m, 8683129, b+320)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = K
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if iF&64 != 0 {
		goto dD
	}
	c6 = 262
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = c6
	iG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if iG != 4 {
		goto b
	}
	iH = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if iH != 1280070990 {
		goto b
	}
	if o == 0 {
		goto dF
	}
dG:
	if 7 < uint32(l4) {
		goto b
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if iJ != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	Fn8924(m, 0, 8, 9268424, b+336)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto C
au:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+168))
	K = iE
	goto at
dH:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	ix = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ix == 0 {
		goto au
	}
	iy = *(*int32)(unsafe.Add(a, _consts[25]))
	iz = Fn4668(m, c2, iy)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == -1 {
		goto C
	}
	c3 = 9272111
	c4 = 1
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	iB = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	iC = Fn11779(m, c3, c4, c5+16, iB, c3, c4)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	K = iC
	goto at
o:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch h7 - 1 {
	case 0:
		goto av
	default:
	case 5:
		goto dI
	}
aw:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[17]))
	if aG == aF {
		aJ = aF
		goto ax
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cU == 1 {
		c0 = aH
		goto ay
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aG)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+24)))
	if iq&252 == 204 {
		goto dJ
	}
	aI = aH
	cX = cU
dK:
	switch cX - 1 {
	case 0:
		c0 = aI
		goto ay
	case 1:
		goto dL
	default:
		aJ = aF
	}
ax:
	c1 = aJ
dM:
	iv = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c1
	Fn11871(m, 8683129, b+416)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto e
bf:
	nO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nP = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nQ = *(*int64)(unsafe.Add(a, uint32(d+27)))
	if nO^8388366761978587508|(nP^8800145192477007976)|(nQ^7308901815589105001) != 0 {
		goto c
	}
	goto o
D:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch hF - 1 {
	case 0:
		goto dN
	default:
	case 3:
		goto dO
	case 4:
		goto dP
	case 5:
		goto dQ
	}
az:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[17]))
	if aw == av {
		az = av
		goto aA
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if cw == 1 {
		cC = ax
		goto aB
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aw)))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+24)))
	if hX&252 == 204 {
		goto dR
	}
	ay = ax
	cz = cw
dS:
	switch cz - 1 {
	case 0:
		cC = ay
		goto aB
	case 1:
		goto dT
	default:
		az = av
	}
aA:
	cD = az
dU:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cE == 10 {
		goto dV
	}
	cG = c
	cH = cE
dW:
	switch cH&255 - 2 {
	case 0:
		goto dX
	case 1:
		goto dY
	case 2:
		goto dZ
	case 3:
		goto d0
	case 4:
		goto d1
	case 5:
		goto d2
	case 6:
		goto d3
	case 7:
		goto d4
	case 8, 9, 13, 15:
		goto d5
	case 10:
		goto d6
	case 11:
		goto d7
	case 12:
		goto d8
	case 14:
		goto d9
	case 16:
		goto ea
	case 17:
		goto eb
	default:
		cI = 8710061
	}
ec:
	i = cI
h:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cD
	Fn11871(m, 8680118, b+352)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	goto e
a6:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	if hD^26991|(hE^100) == 0 {
		goto k
	}
	goto c
a7:
	hC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if hC != 846491241 {
		goto c1
	}
	goto k
t:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gX - 1 {
	case 0:
		goto aC
	case 1:
		goto ed
	case 2:
		goto dg
	case 3:
		goto ee
	default:
		goto A
	case 5:
		goto ef
	}
a2:
	b9 = 16
	aj = 0
	if u == aj {
		an = aj
		goto aD
	}
	ak = d + b9
	al = ai + b9
	ca = u
eg:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if cb == cc {
		goto eh
	}
	an = cb - cc
aD:
	if an == 0 {
		goto t
	}
	goto a3
eh:
	am = 1
	cd = ca - am
	if cd != 0 {
		ak = ak + am
		al = al + am
		ca = cd
		goto eg
	}
	an = aj
	goto aD
a4:
	ce = 16
	ap = 0
	if u == ap {
		at = ap
		goto aE
	}
	aq = d + ce
	ar = ao + ce
	cf = u
ei:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if cg == ch {
		goto ej
	}
	at = cg - ch
aE:
	if at == 0 {
		goto t
	}
	goto a5
ej:
	as = 1
	ci = cf - as
	if ci != 0 {
		aq = aq + as
		ar = ar + as
		cf = ci
		goto ei
	}
	at = ap
	goto aE
bb:
	nM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if nM == 8389759070233521523 {
		goto k
	}
	nN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if nN != 7809653462537629289 {
		goto c
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gW - 1 {
	case 0:
		goto au
	default:
		goto C
	case 5:
		goto dH
	}
bd:
	nK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nL = *(*int64)(unsafe.Add(a, uint32(d+19)))
	if nK^7881708861846808948|(nL^8823801185014412133) != 0 {
		goto c
	}
	goto o
bg:
	nH = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nI = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nJ = *(*int64)(unsafe.Add(a, uint32(d+32)))
	if nH^7881708861846808948|(nI^8367802956849291376)|(nJ^7308901815589105001) != 0 {
		goto c
	}
	goto o
bh:
	nD = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nE = *(*int64)(unsafe.Add(a, uint32(d+24)))
	nF = *(*int64)(unsafe.Add(a, uint32(d+32)))
	nG = *(*int64)(unsafe.Add(a, uint32(d+35)))
	if nD^7881708861846808948|(nE^8462097074047361136)|(nF^8800145192477007988|(nG^7308901815589105001)) != 0 {
		goto c
	}
	goto o
bc:
	nx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	au = d + 24
	ny = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nx^7310577365311121507|(ny^114) == 0 {
		goto c
	}
	nz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nz^7022926449001523572|(nA^108) == 0 {
		goto D
	}
	nB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nC = int64(*(*uint8)(unsafe.Add(a, uint32(au))))
	if nB^7881708861846808948|(nC^112) != 0 {
		goto c
	}
	goto o
a8:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ck = d + 20
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if gU^1701736301|(gV^121) != 0 {
		goto dq
	}
	Z = 8405273
	goto v
ba:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = d + 19
	gI = *(*int32)(unsafe.Add(a, uint32(w)))
	if gH^1702129257|(gI^1919248229) == 0 {
		goto k
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(w)))
	if gJ^1701672302|(gK^1667854949) == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(w)))
	if gL^1668440438|(gM^1918986339) == 0 {
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gO = *(*int32)(unsafe.Add(a, uint32(w)))
	if gN^1953718881|(gO^1701669236) == 0 {
		goto D
	}
	gP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if gP^1953260914|(gQ^1701669236) == 0 {
		goto D
	}
	gR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(w)))
	if gR^1633902957|(gS^1919181921) != 0 {
		goto c
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gT - 1 {
	case 0:
		goto an
	default:
		goto B
	case 5:
		goto dp
	}
be:
	nv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	nw = *(*int64)(unsafe.Add(a, uint32(d+24)))
	if nv^8079569247685406564|(nw^7957695010997233010) == 0 {
		goto z
	}
	goto c
a9:
	gx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	G = d + 20
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gx^1768384866|(gy^29806) == 0 {
		goto k
	}
	cj = 8493975
	gz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gz^1634692198|(gA^13428) == 0 {
		Z = cj
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gB^1634692198|(gC^14452) == 0 {
		Z = cj
		goto v
	}
	gD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gD^1751347298|(gE^29281) == 0 {
		goto c
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if gF^1701669236|(gG^31348) != 0 {
		goto c
	}
	goto o
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Y
	hw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if hw&64 != 0 {
		goto ek
	}
	cn = 262
el:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cn
	hx = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if hx != 4 {
		goto b
	}
	hy = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if hy != 1280070990 {
		goto b
	}
	if o == 0 {
		goto em
	}
en:
	if 7 < uint32(l4) {
		goto b
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if hA != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	Fn8924(m, 0, 8, 9268424, b+128)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	goto A
ed:
	z = Fn9459(m)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(z))) = 94489280513
	ht = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+19)) = uint8(ht)
	hu = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(hu)
	hv = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(z)+18)) = uint8(hv)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = z
	goto j
ee:
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Fn9459(m)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	X = v + 16
	if hk != 0 {
		goto eo
	}
	hp = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(hq)
	hr = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(hr)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	goto j
ef:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	gY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	switch gY {
	case 0:
		goto aC
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto er
	case 4:
		goto es
	case 5:
		goto et
	default:
		goto n
	}
r:
	y = Fn9459(m)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+19)) = uint8(hh)
	hi = int32(*(*uint16)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(hi)
	hj = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(y)+18)) = uint8(hj)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = y
	goto j
eq:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if he == 28526 {
		goto r
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	if hf != 28494 {
		goto n
	}
	goto r
et:
	ha = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cm = p + 20
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if ha^1936482662|(hb^101) == 0 {
		goto r
	}
	hc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if hc^1936482630|(hd^101) == 0 {
		goto r
	}
	goto n
s:
	x = Fn9459(m)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 12884901888
	*(*int64)(unsafe.Add(a, uint32(x))) = 94489280513
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+19)) = uint8(g7)
	g8 = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(g8)
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(x)+18)) = uint8(g9)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = x
	goto j
er:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	cl = p + 18
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if g2^25977|(g3^115) == 0 {
		goto s
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+16)))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(cl))))
	if g4^25945|(g5^115) != 0 {
		goto n
	}
	goto s
es:
	g0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g0 == 1702195828 {
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g1 == 1702195796 {
		goto s
	}
	goto n
ep:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch gZ - 48 {
	case 0, 22, 30, 54, 62:
		goto r
	case 1, 36, 41, 68, 73:
		goto s
	default:
		goto n
	}
eo:
	hm = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+19)) = uint8(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint8)(unsafe.Add(a, uint32(X)+2)) = uint8(hn)
	ho = int32(*(*uint16)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(ho)
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = v
	goto j
ek:
	cn = 6
	goto el
em:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if hz == 3 {
		goto df
	}
	goto en
w:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if hR != 6 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+496))
	hS = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if hS != 4 {
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cv)+16))
	if hT != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eu
	}
ev:
	if 7 < uint32(l4) {
		goto b
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if hV != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	Fn8924(m, 0, 8, 9268424, b+368)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	goto az
dN:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ct
	hQ = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if hQ&64 != 0 {
		goto ew
	}
	cu = 262
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cu
	goto w
dO:
	hP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hP
	T = 4
	goto q
dP:
	nR = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nR
	Fn11632(m, b+496)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	goto w
dQ:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	hG = *(*int32)(unsafe.Add(a, uint32(co)+12))
	if hG == 0 {
		goto ey
	}
	hI = *(*int32)(unsafe.Add(a, _consts[28]))
	hJ = Fn4668(m, co, hI)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	if hJ == -1 {
		goto az
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	I = Fn9485(m, H&-8+24)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(I))) = 94489280513
	cs = I + 16
	if H != 0 {
		goto ez
	}
eA:
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(cs+H))) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = I
	Fn11632(m, b+496)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto w
ey:
	cp = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cp
	hH = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if hH&64 != 0 {
		goto eB
	}
	cq = 262
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cq
	goto w
eB:
	cq = 6
	goto eC
ez:
	base.MemoryCopy(m, cs, cr+16, H)
	goto eA
ew:
	cu = 6
	goto ex
eu:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if hU == 3 {
		goto de
	}
	goto ev
aB:
	h1 = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	az = h1 + 16
	goto aA
dT:
	cA = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if cA != 0 {
		goto eD
	}
	cB = 8675452
eE:
	cD = cB
	goto dU
dR:
	hY = *(*int32)(unsafe.Add(a, _consts[29]))
	hZ = *(*int32)(unsafe.Add(a, uint32(cx)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(hY+hZ<<2)))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	ay = cy
	cz = h0
	goto dS
eD:
	cB = cA + 16
	goto eE
ea:
	cI = 8704188
	goto ec
dY:
	i = 8779819
	goto h
dX:
	i = 8799752
	goto h
d5:
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	i = 8493834
	goto h
d9:
	i = 8894789
	goto h
d8:
	i = 8890053
	goto h
d2:
	i = 8414624
	goto h
d7:
	i = 8837936
	goto h
d6:
	i = 8838188
	goto h
d4:
	i = 8868385
	goto h
d1:
	i = 8757634
	goto h
d0:
	i = 8493975
	goto h
dZ:
	i = 8459706
	goto h
d3:
	h3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+16))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	i = h5 + 16
	goto h
dV:
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	cG = cF + 8
	cH = h2
	goto dW
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = J
	ik = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if ik&64 != 0 {
		goto eF
	}
	cT = 262
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cT
	il = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if il != 4 {
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if im != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eH
	}
eI:
	if 7 < uint32(l4) {
		goto b
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if io != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e
	Fn8924(m, 0, 8, 9268424, b+432)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	goto aw
av:
	ij = *(*int32)(unsafe.Add(a, uint32(f)+168))
	J = ij
	goto aF
dI:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	switch h8 {
	case 0:
		goto av
	default:
		cP = aA
	case 5:
		goto eJ
	}
eK:
	ic = *(*int32)(unsafe.Add(a, _consts[30]))
	id = Fn4668(m, cP, ic)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	if id == -1 {
		goto aw
	}
	cQ = 9272111
	cR = 1
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	ig = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	ih = Fn11779(m, cQ, cR, cS+16, ig, cQ, cR)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	J = ih
	goto aF
eJ:
	cJ = aA + 16
	cK = 9250914
	if cJ == cK {
		goto eL
	}
	aB = cJ
	aC = cK
	cL = 5
eM:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h9)+uint32(_consts[31]))))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ia)+uint32(_consts[31]))))
	if cM == cN {
		goto eN
	}
	aE = cM - cN
aG:
	if aE == 0 {
		goto dd
	}
	ib = *(*int32)(unsafe.Add(a, uint32(c)))
	cP = ib
	goto eK
eL:
	aE = 0
	goto aG
eO:
	aE = 0
	goto aG
eN:
	aD = 1
	cO = cL - aD
	if cO != 0 {
		aB = aB + aD
		aC = aC + aD
		cL = cO
		goto eM
	}
	goto eO
eF:
	cT = 6
	goto eG
eH:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if in == 3 {
		goto dc
	}
	goto eI
ay:
	iu = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	aJ = iu + 16
	goto ax
dL:
	cY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if cY != 0 {
		goto eP
	}
	cZ = 8675452
eQ:
	c1 = cZ
	goto dM
dJ:
	ir = *(*int32)(unsafe.Add(a, _consts[29]))
	is = *(*int32)(unsafe.Add(a, uint32(cV)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(ir+is<<2)))
	it = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	aI = cW
	cX = it
	goto dK
eP:
	cZ = cY + 16
	goto eQ
dD:
	c6 = 6
	goto dE
dF:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if iI == 3 {
		goto db
	}
	goto dG
as:
	iP = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	aO = iP + 16
	goto ar
dB:
	db = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if db != 0 {
		goto eR
	}
	dc = 8675452
eS:
	de = dc
	goto dC
dz:
	iM = *(*int32)(unsafe.Add(a, _consts[29]))
	iN = *(*int32)(unsafe.Add(a, uint32(c8)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(iM+iN<<2)))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	aN = c9
	da = iO
	goto dA
eR:
	dc = db + 16
	goto eS
eT:
	ji = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ji
	Fn8924(m, 0, 8, 9243989, b+480)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	goto ao
l:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if jb != 6 {
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+496))
	jc = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if jc != 4 {
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	if jd != 1280070990 {
		goto b
	}
	if o == 0 {
		goto eU
	}
eV:
	if 7 < uint32(l4) {
		goto b
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if jf != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = e
	Fn8924(m, 0, 8, 9268424, b+464)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto ao
dr:
	dq = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dq
	ja = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	if ja&64 != 0 {
		goto eW
	}
	dr = 262
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dr
	goto l
dt:
	nS = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nS
	Fn11638(m, b+496)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	goto l
ds:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)))
	do = Fn11639(m, i6)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = do
	i8 = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if i8&64 != 0 {
		goto eY
	}
	dp = 262
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dp
	goto l
du:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if dg == 0 {
		goto e0
	}
	aP = Fn27132(m, l0, df+16, dg, b+488)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	if aP == 0 {
		goto eT
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b)+488))
	L = iX - 1
	r = Fn9485(m, L&-8+24)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aQ = r + 16
	if L != 0 {
		goto e1
	}
e2:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(L+aQ))) = uint8(iZ)
	Fn27978(m, aP)
	a = m.M
	dj = 9272111
	dk = 1
	i0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dl = Fn11779(m, dj, dk, aQ, i0, dj, dk)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dl
	i2 = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if i2&64 != 0 {
		goto e3
	}
	dm = 262
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dm
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if i3&64 != 0 {
		goto l
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(r)))
	dn = i4 - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dn
	if dn != 0 {
		goto l
	}
	Fn9438(m, r)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	goto l
e0:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dh
	iV = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if iV&64 != 0 {
		goto e5
	}
	di = 262
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = di
	goto l
e5:
	di = 6
	goto e6
e1:
	base.MemoryCopy(m, aQ, aP, L)
	goto e2
e3:
	dm = 6
	goto e4
eY:
	dp = 6
	goto eZ
eW:
	dr = 6
	goto eX
e7:
	Fn11796(m, b+496)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	goto d
eU:
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if je == 3 {
		goto e7
	}
	goto eV
aq:
	jo = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	aV = jo + 16
	goto ap
dx:
	dx = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if dx != 0 {
		goto e8
	}
	dy = 8675452
e9:
	dA = dy
	goto dy
dv:
	jl = *(*int32)(unsafe.Add(a, _consts[29]))
	jm = *(*int32)(unsafe.Add(a, uint32(du)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(jl+jm<<2)))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	aU = dv
	dw = jn
	goto dw
e8:
	dy = dx + 16
	goto e9
dl:
	dF = 6
	goto dm
dn:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if jC == 3 {
		goto da
	}
	goto do
al:
	jJ = *(*int32)(unsafe.Add(a, uint32(dM)+8))
	a0 = jJ + 16
	goto ak
dj:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if dK != 0 {
		goto fa
	}
	dL = 8675452
fb:
	dN = dL
	goto dk
dh:
	jG = *(*int32)(unsafe.Add(a, _consts[29]))
	jH = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(jG+jH<<2)))
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	aZ = dI
	dJ = jI
	goto di
fa:
	dL = dK + 16
	goto fb
aj:
	j3 = *(*int32)(unsafe.Add(a, uint32(dU)+8))
	a5 = j3 + 16
	goto ai
c8:
	dS = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if dS != 0 {
		goto fc
	}
	dT = 8675452
fd:
	dV = dT
	goto c9
c6:
	j0 = *(*int32)(unsafe.Add(a, _consts[29]))
	j1 = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(j0+j1<<2)))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	a4 = dQ
	dR = j2
	goto c7
fc:
	dT = dS + 16
	goto fd
ah:
	ka = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	ba = ka + 16
	goto ag
c4:
	d0 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if d0 != 0 {
		goto fe
	}
	d1 = 8675452
ff:
	d3 = d1
	goto c5
c2:
	j7 = *(*int32)(unsafe.Add(a, _consts[29]))
	j8 = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(j7+j8<<2)))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	a9 = dY
	dZ = j9
	goto c3
fe:
	d1 = d0 + 16
	goto ff
cZ:
	kl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if kl != 1952804457 {
		goto c
	}
	goto c0
aH:
	if eb != 4 {
		goto b
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ea)+16))
	if kz != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fg
	}
fh:
	if 7 < uint32(l4) {
		goto b
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if kB != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e
	Fn8924(m, 0, 8, 9268424, b+160)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	goto ad
aI:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ky = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	ea = d9
	eb = ky
	goto aH
ac:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = d7
	kx = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	if kx&64 != 0 {
		goto fi
	}
	d8 = 262
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = d8
	goto aI
cS:
	nT = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nT
	Fn11632(m, b+496)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if kw == 6 {
		goto aI
	}
	goto b
cR:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ku
	T = 4
	goto q
cT:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ko = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if ko == 0 {
		goto ac
	}
	kp = *(*int32)(unsafe.Add(a, _consts[32]))
	kq = Fn4668(m, d4, kp)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	if kq == -1 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	D = Fn9485(m, C&-8+24)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(D))) = 94489280513
	d6 = D + 16
	if C != 0 {
		goto fk
	}
fl:
	kt = 0
	*(*uint8)(unsafe.Add(a, uint32(C+d6))) = uint8(kt)
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = D
	ea = D
	eb = C
	goto aH
fk:
	base.MemoryCopy(m, d6, d5+16, C)
	goto fl
fi:
	d8 = 6
	goto fj
fg:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if kA == 3 {
		goto bN
	}
	goto fh
af:
	kH = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	bf = kH + 16
	goto ae
cW:
	eg = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if eg != 0 {
		goto fm
	}
	eh = 8675452
fn:
	ej = eh
	goto cX
cU:
	kE = *(*int32)(unsafe.Add(a, _consts[29]))
	kF = *(*int32)(unsafe.Add(a, uint32(ed)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(kE+kF<<2)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	be = ee
	ef = kG
	goto cV
fm:
	eh = eg + 16
	goto fn
cO:
	kO = *(*int32)(unsafe.Add(a, _consts[33]))
	kP = Fn4668(m, el, kO)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	if kP == -1 {
		goto y
	}
	em = 9272111
	en = 1
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	kR = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	kS = Fn11779(m, em, en, eo+16, kR, em, en)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	O = kS
	goto aa
cP:
	base.MemoryCopy(m, eq, ep, E)
	goto cQ
cJ:
	er = 6
	goto cK
cH:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if k1 == 3 {
		goto bM
	}
	goto cI
Y:
	k8 = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	bk = k8 + 16
	goto X
cF:
	ey = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if ey != 0 {
		goto fo
	}
	ez = 8675452
fp:
	eB = ez
	goto cG
cD:
	k5 = *(*int32)(unsafe.Add(a, _consts[29]))
	k6 = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(k5+k6<<2)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	bj = ew
	ex = k7
	goto cE
fo:
	ez = ey + 16
	goto fp
fq:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if lD&64 != 0 {
		goto u
	}
	lE = *(*int32)(unsafe.Add(a, uint32(n)))
	eU = lE - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eU
	if eU != 0 {
		goto u
	}
	Fn9438(m, n)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto u
m:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+504)))
	if lx != 6 {
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ly = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	if ly != 4 {
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	if lz != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fr
	}
fs:
	if 7 < uint32(l4) {
		goto b
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if lB != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	Fn8924(m, 0, 8, 9268424, b+80)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto u
bi:
	lv = *(*int32)(unsafe.Add(a, _consts[16]))
	eR = *(*int32)(unsafe.Add(a, uint32(lv)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eR
	lw = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if lw&64 != 0 {
		goto ft
	}
	eS = 262
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS
	goto m
bk:
	nV = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = 5
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = nV
	Fn11638(m, b+496)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	goto m
bj:
	lr = *(*int32)(unsafe.Add(a, uint32(c)))
	eP = Fn11639(m, lr)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eP
	lt = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	if lt&64 != 0 {
		goto fv
	}
	eQ = 262
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eQ
	goto m
bl:
	lc = *(*int32)(unsafe.Add(a, uint32(c)))
	eC = *(*int32)(unsafe.Add(a, uint32(lc)+12))
	if eC == 0 {
		goto fx
	}
	eF = eC << 1
	n = Fn9485(m, eF&-8+24)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	eG = 16
	eH = n + eG
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	lj = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = Fn27127(m, l0, eH, eI+eG, lj, b+492)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = eJ
	ll = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ll != 0 {
		goto fq
	}
	eK = 9272111
	eL = 1
	eM = Fn11779(m, eK, eL, eH, eJ, eK, eL)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eM
	ln = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	if ln&64 != 0 {
		goto fy
	}
	eN = 262
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eN
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if lo&64 != 0 {
		goto m
	}
	lp = *(*int32)(unsafe.Add(a, uint32(n)))
	eO = lp - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = eO
	if eO != 0 {
		goto m
	}
	Fn9438(m, n)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto m
fx:
	if l4&4 != 0 {
		goto fA
	}
	P = Fn9459(m)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	lg = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+18)) = uint8(lg)
	lh = 10023
	*(*uint16)(unsafe.Add(a, uint32(P)+16)) = uint16(lh)
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(P))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = P
	goto j
fA:
	ld = *(*int32)(unsafe.Add(a, _consts[16]))
	eD = *(*int32)(unsafe.Add(a, uint32(ld)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eD
	le = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	if le&64 != 0 {
		goto fB
	}
	eE = 262
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eE
	goto m
fB:
	eE = 6
	goto fC
fy:
	eN = 6
	goto fz
fv:
	eQ = 6
	goto fw
ft:
	eS = 6
	goto fu
fr:
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if lA == 3 {
		goto bL
	}
	goto fs
bm:
	lH = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lH
	Fn8924(m, 0, 8, 9244055, b+48)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	goto e
H:
	lN = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	bp = lN + 16
	goto G
bp:
	eZ = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if eZ != 0 {
		goto fD
	}
	e0 = 8675452
fE:
	e2 = e0
	goto bq
bn:
	lK = *(*int32)(unsafe.Add(a, _consts[29]))
	lL = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(lK+lL<<2)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	bo = eX
	eY = lM
	goto bo
fD:
	e0 = eZ + 16
	goto fE
cB:
	lU = *(*int32)(unsafe.Add(a, uint32(c)))
	lV = *(*int32)(unsafe.Add(a, _consts[34]))
	lW = Fn4668(m, lU, lV)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	if lW == -1 {
		goto b4
	}
	goto cC
cw:
	e7 = 6
	goto cx
cy:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ma == 3 {
		goto b9
	}
	goto cz
U:
	mh = *(*int32)(unsafe.Add(a, uint32(fe)+8))
	bu = mh + 16
	goto T
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if fc != 0 {
		goto fF
	}
	fd = 8675452
fG:
	ff = fd
	goto cd
ca:
	me = *(*int32)(unsafe.Add(a, _consts[29]))
	mf = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(me+mf<<2)))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	bt = fa
	fb = mg
	goto cb
fF:
	fd = fc + 16
	goto fG
ct:
	fk = 8704188
	goto cv
ch:
	j = 8779819
	goto g
cg:
	j = 8799752
	goto g
co:
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	j = 8493834
	goto g
cs:
	j = 8894789
	goto g
cr:
	j = 8890053
	goto g
cl:
	j = 8414624
	goto g
cq:
	j = 8837936
	goto g
cp:
	j = 8838188
	goto g
cn:
	j = 8868385
	goto g
ck:
	j = 8757634
	goto g
cj:
	j = 8493975
	goto g
ci:
	j = 8459706
	goto g
cm:
	mj = *(*int32)(unsafe.Add(a, uint32(fi)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+16))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	j = ml + 16
	goto g
ce:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+16)))
	fi = fh + 8
	fj = mi
	goto cf
R:
	ms = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	bz = ms + 16
	goto Q
b7:
	fp = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if fp != 0 {
		goto fH
	}
	fq = 8675452
fI:
	fs = fq
	goto b8
b5:
	mp = *(*int32)(unsafe.Add(a, _consts[29]))
	mq = *(*int32)(unsafe.Add(a, uint32(fm)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(mp+mq<<2)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	by = fn
	fo = mr
	goto b6
fH:
	fq = fp + 16
	goto fI
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = R
	mE = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if mE&64 != 0 {
		goto fJ
	}
	fx = 262
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fx
	mF = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if mF != 4 {
		goto b
	}
	mG = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if mG != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fL
	}
fM:
	if 7 < uint32(l4) {
		goto b
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if mI != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e
	Fn8924(m, 0, 8, 9268424, b+224)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto N
M:
	mD = *(*int32)(unsafe.Add(a, uint32(f)+168))
	R = mD
	goto aJ
bZ:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	mw = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	if mw == 0 {
		goto M
	}
	mx = *(*int32)(unsafe.Add(a, _consts[35]))
	my = Fn4668(m, ft, mx)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	if my == -1 {
		goto N
	}
	fu = 9272111
	fv = 1
	fw = *(*int32)(unsafe.Add(a, uint32(c)))
	mA = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	mB = Fn11779(m, fu, fv, fw+16, mA, fu, fv)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	R = mB
	goto aJ
fJ:
	fx = 6
	goto fK
fL:
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if mH == 3 {
		goto bR
	}
	goto fM
P:
	mO = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	bE = mO + 16
	goto O
b2:
	fC = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if fC != 0 {
		goto fN
	}
	fD = 8675452
fO:
	fF = fD
	goto b3
b0:
	mL = *(*int32)(unsafe.Add(a, _consts[29]))
	mM = *(*int32)(unsafe.Add(a, uint32(fz)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(mL+mM<<2)))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(fA))))
	bD = fA
	fB = mN
	goto b1
fN:
	fD = fC + 16
	goto fO
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = S
	m0 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if m0&64 != 0 {
		goto fP
	}
	fK = 262
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fK
	m1 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if m1 != 4 {
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if m2 != 1280070990 {
		goto b
	}
	if o == 0 {
		goto fR
	}
fS:
	if 7 < uint32(l4) {
		goto b
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if m4 != 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	Fn8924(m, 0, 8, 9268424, b+256)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto J
I:
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+168))
	S = mZ
	goto aK
bT:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	mS = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	if mS == 0 {
		goto I
	}
	mT = *(*int32)(unsafe.Add(a, _consts[36]))
	mU = Fn4668(m, fG, mT)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	if mU == -1 {
		goto J
	}
	fH = 9272111
	fI = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	mW = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	mX = Fn11779(m, fH, fI, fJ+16, mW, fH, fI)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	S = mX
	goto aK
fP:
	fK = 6
	goto fQ
fR:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if m3 == 3 {
		goto bK
	}
	goto fS
L:
	na = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	bJ = na + 16
	goto K
bW:
	fP = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if fP != 0 {
		goto fT
	}
	fQ = 8675452
fU:
	fS = fQ
	goto bX
bU:
	m7 = *(*int32)(unsafe.Add(a, _consts[29]))
	m8 = *(*int32)(unsafe.Add(a, uint32(fM)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(m7+m8<<2)))
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	bI = fN
	fO = m9
	goto bV
fT:
	fQ = fP + 16
	goto fU
p:
	ab = Fn27131(m, l0, U, bK)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if ab == 0 {
		goto fV
	}
	no = Fn27955(m, ab)
	a = m.M
	Fn9579(m, l3, ab, no, b+496)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	Fn27978(m, ab)
	a = m.M
	goto d
bP:
	bM = aa + 1
	if bM == bL {
		goto p
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(U+bM))))
	if ni != 34 {
		goto p
	}
	fT = bM
	goto bQ
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	Fn8924(m, 0, 8, 8926952, b - -64)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	q = -1
	goto i
}
func Fn9317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var eI, b, X, Y, N, bu, A, bv, bw, aC, G, eJ, bx, g, by, bz int32
	var f, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, bA, e7, bB, e8, e9, fa, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, bC, bD, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, bE, fM, bF, fN, fO, bG, Z, O, bH, aD, bI int32
	var bJ, aE, H, fP, bK, fQ, aF, w, bL, fR, aa, e, d, j, k, l int32
	var i, C, B, h, x, aG, fS, bM, fT, bN, fU, fV, fW, bO, fX, bP int32
	var aH, bQ, fY, bR, aI, bS, fZ, bT, aJ, P, ab, bU, f0, f1, f2, bV int32
	var f3, bW, f4, bX, bY, ac, f5, f6, bZ, aK, ad, f7, f8, f9, ga, gb int32
	var b0, b1, b2, gc, Q, aL, b3, R, t, gd, b4, ge, gf, gg, b5, aM int32
	var b6, gh, gi, aN, aO, gj, b7, aP, b8, ae, af, gk, b9, gl, gm, ca int32
	var aQ, cb, aR, ag, gn, gp, aS, gq, cc, gr, cd, gs, gt, gu, gv, ce int32
	var cf, cg, ch, gw, ci, cj, ck, cl, gx, I, gy, gz, cm, gA, u, gB int32
	var gC, gD, cn, aT, co, gE, gF, aU, aV, gG, cp, aW, cq, ah, ai, gH int32
	var cr, gI, gJ, cs, aX, ct, aY, aj, gK, gL, gM, cu, cv, cw, gN, ak int32
	var gO, gP, cx, gQ, cy, S, gR, gS, cz, cA, gT, cB, gU, gV, gW, cC int32
	var aZ, gX, cD, gY, cE, gZ, g0, g1, D, cF, g2, cG, cH, v, cI, cJ int32
	var g3, g4, a0, a1, g5, cK, a2, cL, al, am, g6, cM, g7, g8, cN, a3 int32
	var cO, a4, an, g9, ha, cP, hb, hc, hd, a5, he, cQ, hf, cR, hg, hh int32
	var a6, cS, a7, cT, hi, a8, hj, cU, hk, cV, hl, hm, cW, hn, ho, hp int32
	var hq, cX, hr, hs, cY, cZ, c0, c1, a9, ao, ap, c2, c3, c4, c5, c6 int32
	var c7, T, aq, c8, c9, ar, as, da, at, db, dc, dd, de, df, dg, dh int32
	var di, dj, ba, bb, ht, dk, hu, hv, hw, dl, hx, hy, au, U, dm, hz int32
	var o, n, p, q, r, s, dn, hA, av, hB, J, V, do, bc, dp, dq int32
	var bd, K, hC, dr, W, hD, ds, dt, E, F, du, dv, aw, dw, dx, dy int32
	var c, z, ax, dz, hE, hF, y, ay, dA, hG, hH, dB, hI, hJ, hK, hL int32
	var hM, dC, hN, dD, dE, be, hO, dF, dG, dH, bf, hP, dI, dJ, dK, bg int32
	var hQ, dL, dM, dN, hR, dO, hS, bh, hT, dP, dQ, dR, hU, dS, hV, bi int32
	var hW, dT, dU, bj, hX, dV, dW, dX, bk, dY, hY, hZ, h0, h1, dZ, h2 int32
	var d0, d1, bl, h3, d2, d3, bm, h4, d4, d5, bn, h5, d6, h6, h7, h8 int32
	var h9, d7, d8, ia, ib, ic, id, ie, d9, ig, ea, ih, eb, ec, ed, ii int32
	var ee, ij, bo, ik, ef, eg, bp, il, eh, ei, bq, im, ej, ek, el, in int32
	var em, io, br, ip, en, eo, bs, ep, iq, eq, er, bt, es, et, ir, eu int32
	var ev, is, ew, ex, it, ey, ez, iu, eA, eB, iv, eC, eD, iw, eE, ix int32
	var az, iy, aA, L, iz, iA, eF, iB, aB, iC, iD, iE, eG, iF, iG, eH int32
	var iH int32
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int64
	_, _, _, _, _, _, _ = ga, gh, gu, gE, gL, g3, hn
	eI = m.G0
	b = eI - 80
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if X == 0 {
		goto B
	}
	Y = (X + 7) & -8
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	A = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(Y) <= uint32(bu-A) {
		goto C
	}
	bv = Y + 16
	bw = bu - N
	if uint32(bw) < uint32(bv) {
		goto D
	}
	aC = bw
E:
	G = Fn9485(m, aC)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC + G
	bx = G + 16
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + Y
	g = bx
F:
	if X != 0 {
		goto G
	}
H:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if by != 0 {
		goto I
	}
J:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bF = 0
	Fn11252(m, b+12, fM, bF, bF)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	bG = fO << 2
	Z = (bG + 4) & -8
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(Z) <= uint32(bH-aD) {
		goto K
	}
	bI = Z + 16
	bJ = bH - O
	if uint32(bJ) < uint32(bI) {
		goto L
	}
	aE = bJ
M:
	H = Fn9485(m, aE)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = H + aE
	bK = H + 16
	*(*int32)(unsafe.Add(a, uint32(H))) = bK + Z
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aF = fQ << 2
	w = bK
N:
	bL = 0
	if aF != 0 {
		goto O
	}
P:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if fR != 0 {
		goto Q
	}
	av = bL
R:
	Fn11315(m, b+12)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = av
	J = av << 5
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	do = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(J) <= uint32(do-bc) {
		goto S
	}
	dp = J | 16
	dq = do - V
	if uint32(dq) < uint32(dp) {
		goto T
	}
	bd = dq
U:
	K = Fn9485(m, bd)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = K + bd
	dr = K + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = dr + J
	W = dr
V:
	if J != 0 {
		goto W
	}
X:
	hD = *(*int32)(unsafe.Add(a, _consts[37]))
	ds = hD << 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if dt != 0 {
		goto Y
	}
	eE = ds
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eE
	Fn11312(m, b+12)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(az) < uint32(A) {
		goto aa
	}
ab:
	aA = az
n:
	L = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	Fn9438(m, aA)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	iA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if uint32(A) <= uint32(L) {
		aA = L
		goto n
	}
	if uint32(iA) < uint32(A) {
		aA = L
		goto n
	}
	eF = L
ac:
	*(*int32)(unsafe.Add(a, uint32(eF))) = A
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aB = iB + 24
ad:
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	switch iC - 63 {
	case 0:
		goto e
	case 1:
		goto ae
	default:
	}
B:
	m.G0 = b + 80
	return
C:
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + A
	g = A
	goto F
D:
	aC = bv
	goto E
b:
	return
G:
	base.MemoryFill(m, g, int32(0), X)
	goto H
I:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f = bz
af:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	switch eK - 23 {
	case 0, 4, 52, 58, 61, 64, 67, 70, 73, 75, 92, 132:
		goto ag
	default:
	case 2, 6, 10, 15, 16, 17, 18, 150, 151, 152, 153, 154, 155, 156, 157:
		goto ah
	case 36:
		goto ai
	case 45:
		goto aj
	case 46:
		goto ak
	case 76:
		goto al
	case 84:
		goto am
	case 86, 115:
		goto an
	case 89:
		goto ao
	case 90:
		goto ap
	case 121, 122:
		goto aq
	case 158:
		goto ar
	case 185:
		goto as
	case 186:
		goto at
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if fG == 1 {
		goto au
	}
av:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fJ != 1 {
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(g+fK))) = uint8(fL)
c:
	bE = f + 28
	if uint32(bE) < uint32(bz+by*28) {
		f = bE
		goto af
	}
	goto J
ag:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if fy == 1 {
		goto aw
	}
ax:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fB != 1 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bD = g + bC
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+bC<<4)+12))
	if fD == 1 {
		goto ay
	}
	fF = 1
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(fF)
	goto c
aq:
	ft = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fu = 2
	*(*uint8)(unsafe.Add(a, uint32(g+ft))) = uint8(fu)
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fv != 1 {
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(g+fw))) = uint8(fx)
	goto c
aj:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if fq != 1 {
		goto c
	}
	fr = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fs = 2
	*(*uint8)(unsafe.Add(a, uint32(g+fr))) = uint8(fs)
	goto c
an:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fn != 1 {
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fp = 2
	*(*uint8)(unsafe.Add(a, uint32(g+fo))) = uint8(fp)
	goto c
ah:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fh == 1 {
		goto az
	}
aA:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if fk != 1 {
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fm = 1
	*(*uint8)(unsafe.Add(a, uint32(g+fl))) = uint8(fm)
	goto c
ar:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if fb == 1 {
		goto aB
	}
aC:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if fe != 1 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(g+ff))) = uint8(fg)
	goto c
al:
	bA = 8
	e7 = *(*int32)(unsafe.Add(a, uint32(f+bA)))
	bB = g + e7
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if e8&bA != 0 {
		goto aD
	}
	fa = 2
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(fa)
	goto c
am:
	e5 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	e6 = 2
	*(*uint8)(unsafe.Add(a, uint32(g+e5))) = uint8(e6)
	goto c
at:
	e3 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	e4 = 1
	*(*uint8)(unsafe.Add(a, uint32(g+e3))) = uint8(e4)
	goto c
ap:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if eX == 1 {
		goto aE
	}
aF:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if e0 != 1 {
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	e2 = 2
	*(*uint8)(unsafe.Add(a, uint32(g+e1))) = uint8(e2)
	goto c
ao:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(f+25))))
	if eR == 1 {
		goto aG
	}
aH:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(f+26))))
	if eU != 1 {
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f+8)))
	eW = 2
	*(*uint8)(unsafe.Add(a, uint32(g+eV))) = uint8(eW)
	goto c
ak:
	eP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	eQ = 3
	*(*uint8)(unsafe.Add(a, uint32(g+eP))) = uint8(eQ)
	goto c
ai:
	eN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	eO = 2
	*(*uint8)(unsafe.Add(a, uint32(g+eN))) = uint8(eO)
	goto c
as:
	eL = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(g+eL))) = uint8(eM)
	goto c
aG:
	eS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(g+eS))) = uint8(eT)
	goto aH
aE:
	eY = *(*int32)(unsafe.Add(a, uint32(f+4)))
	eZ = 2
	*(*uint8)(unsafe.Add(a, uint32(g+eY))) = uint8(eZ)
	goto aF
aD:
	e9 = 3
	*(*uint8)(unsafe.Add(a, uint32(bB))) = uint8(e9)
	goto c
aB:
	fc = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fd = 2
	*(*uint8)(unsafe.Add(a, uint32(g+fc))) = uint8(fd)
	goto aC
az:
	fi = *(*int32)(unsafe.Add(a, uint32(f+8)))
	fj = 2
	*(*uint8)(unsafe.Add(a, uint32(g+fi))) = uint8(fj)
	goto aA
aw:
	fz = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(g+fz))) = uint8(fA)
	goto ax
ay:
	fE = 2
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(fE)
	goto c
au:
	fH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	fI = 1
	*(*uint8)(unsafe.Add(a, uint32(g+fH))) = uint8(fI)
	goto av
K:
	*(*int32)(unsafe.Add(a, uint32(O))) = Z + aD
	aF = bG
	w = aD
	goto N
L:
	aE = bI
	goto M
O:
	base.MemoryFill(m, w, int32(0), aF)
	goto P
Q:
	aa = -1
	e = 0
	d = bL
	j = aa
	k = aa
	l = aa
	i = aa
aI:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	B = e << 4
	h = C + B
	x = e + g
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aG == 0 {
		goto aJ
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch fW - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = d
	if e == d {
		goto f
	}
	dm = C + d<<4
	i7 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(dm)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = i8
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(hz)
f:
	o = e
	n = d + 1
	p = j
	q = k
	r = l
	s = i
d:
	dn = o + 1
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(dn) < uint32(hA) {
		e = dn
		d = n
		j = p
		k = q
		l = r
		i = s
		goto aI
	}
	av = n
	goto R
aJ:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if fS == 0 {
		o = e
		n = d
		p = j
		q = k
		r = l
		s = i
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	fT = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = fT - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		o = e
		n = d
		p = j
		q = k
		r = l
		s = i
		goto d
	}
	fU = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, fU)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto b
	}
	o = e
	n = d
	p = j
	q = k
	r = l
	s = i
	goto d
aQ:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	ht = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if ht != 0 {
		goto aR
	}
	if i < 0 {
		goto aS
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if hv == 0 {
		au = d
		U = i
		goto g
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bb)))
	dl = hw - 1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dl
	if dl != 0 {
		au = d
		U = i
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, hx)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto b
	}
	au = d
	U = i
g:
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = U
	o = e
	n = au
	p = j
	q = k
	r = l
	s = U
	goto d
aP:
	cy = aG - 1
	switch cy {
	case 0:
		goto aT
	case 1:
		goto aU
	default:
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = 16
	gX = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gY = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(h)+32))
	gZ = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	g0 = Fn11779(m, cC+aZ, gX, cD+aZ, gY, cE+aZ, gZ)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto b
	}
	D = g0
aV:
	cF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if cF == 0 {
		goto aW
	}
	cH = cF
aX:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cy + cH
	v = D
o:
	cI = b + 12
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cJ == 0 {
		goto aY
	}
	a0 = cJ
aZ:
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+16))
	g5 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(a1+(g5|a0)<<2)))
	if cK == -1 {
		goto a0
	}
	a2 = cK + a1
	cL = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if cL == v {
		a4 = a2
		goto p
	}
	al = a2
	am = cL
a1:
	g6 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if g6 != a0 {
		goto h
	}
	if am == 0 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(am)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if cM != g7 {
		goto h
	}
	g8 = Fn27942(m, am+16, v+16, cM)
	a = m.M
	if g8 == 0 {
		a4 = al
		goto p
	}
h:
	cN = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if cN == -1 {
		goto a2
	}
	a3 = cN + a1
	cO = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if cO != v {
		al = a3
		am = cO
		goto a1
	}
	a4 = a3
p:
	an = a4
q:
	if an != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	hn = Fn11284(m, b+12, v, b+56)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto b
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if hp&64 != 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(v)))
	cX = hq - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cX
	if cX != 0 {
		goto r
	}
	Fn9438(m, v)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto b
	}
r:
	if e == d {
		goto a4
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cZ = cY + d<<4
	c0 = cY + B
	iX = *(*int64)(unsafe.Add(a, uint32(c0)+8))
	*(*int64)(unsafe.Add(a, uint32(cZ)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(c0)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = iY
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(c1)
	a9 = c1
a5:
	ao = d + 1
	ap = a9 & 255
	if uint32(ap) < 2 {
		goto a6
	}
	if a9&1 != 0 {
		goto a7
	}
	c2 = e + 1
	if e != d {
		goto a8
	}
a9:
	c7 = ao
	T = c2
	aq = d + 2
ba:
	c8 = d + ap
	if ap == 2 {
		goto bb
	}
	c9 = 4
	ar = aq << (uint(c9) % 32)
	as = 0
	da = c7
	at = T<<(uint(c9)%32) + 32
bc:
	db = as + T
	if db != da {
		goto bd
	}
be:
	df = as + aq
	if df != db+1 {
		goto bf
	}
bg:
	dj = 32
	ba = as + 2
	if d+ap-aq != ba {
		ar = ar + dj
		as = ba
		da = df + 1
		at = at + dj
		goto bc
	}
	o = ba + T
	n = c8
	p = j
	q = k
	r = l
	s = i
	goto d
aO:
	u = Fn9460(m)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(u))) = 94489280513
	iU = *(*int64)(unsafe.Add(a, uint32(h)))
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = iU
	gD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cn = Fn11766(m, u+16, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = cn
	aT = cn + 200
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aT
	co = b + 12
	if aT == 0 {
		goto bh
	}
	aU = aT
bi:
	aV = *(*int32)(unsafe.Add(a, uint32(co)+16))
	gG = *(*int32)(unsafe.Add(a, uint32(co)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(aV+(gG|aU)<<2)))
	if cp == -1 {
		goto bj
	}
	aW = cp + aV
	cq = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	if cq == u {
		aY = aW
		goto s
	}
	ah = aW
	ai = cq
bk:
	gH = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if gH != aU {
		goto i
	}
	if ai == 0 {
		goto i
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if cr != gI {
		goto i
	}
	gJ = Fn27942(m, ai+16, u+16, cr)
	a = m.M
	if gJ == 0 {
		aY = ah
		goto s
	}
i:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if cs == -1 {
		goto bl
	}
	aX = cs + aV
	ct = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if ct != u {
		ah = aX
		ai = ct
		goto bk
	}
	aY = aX
s:
	aj = aY
t:
	if aj != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	gL = Fn11284(m, b+12, u, b+56)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto b
	}
	if e != d {
		goto bn
	}
bo:
	ak = d + 1
bp:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if gO&64 != 0 {
		o = e
		n = ak
		p = j
		q = k
		r = l
		s = i
		goto d
	}
	gP = *(*int32)(unsafe.Add(a, uint32(u)))
	cx = gP - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = cx
	if cx != 0 {
		o = e
		n = ak
		p = j
		q = k
		r = l
		s = i
		goto d
	}
	Fn9438(m, u)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto b
	}
	o = e
	n = ak
	p = j
	q = k
	r = l
	s = i
	goto d
aN:
	if aG == 1 {
		goto bq
	}
	Q = e + 1
	aL = Q << 4
	b3 = *(*int32)(unsafe.Add(a, uint32(C+aL)))
	R = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	t = Fn9485(m, R&-8+24)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	b4 = t + 16
	if R != 0 {
		goto br
	}
bs:
	ge = 0
	*(*uint8)(unsafe.Add(a, uint32(R+b4))) = uint8(ge)
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	gg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b5 = Fn11766(m, t+16, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = b5
	aM = gf + b5 + 99
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aM
	b6 = b + 12
	if aM == 0 {
		goto bt
	}
	aN = aM
bu:
	aO = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(aO+(gj|aN)<<2)))
	if b7 == -1 {
		goto bv
	}
	aP = b7 + aO
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if b8 == t {
		aR = aP
		goto u
	}
	ae = aP
	af = b8
bw:
	gk = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if gk != aN {
		goto j
	}
	if af == 0 {
		goto j
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	gl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if b9 != gl {
		goto j
	}
	gm = Fn27942(m, af+16, t+16, b9)
	a = m.M
	if gm == 0 {
		aR = ae
		goto u
	}
j:
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if ca == -1 {
		goto bx
	}
	aQ = ca + aO
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if cb != t {
		ae = aQ
		af = cb
		goto bw
	}
	aR = aQ
u:
	ag = aR
v:
	if ag != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	gu = Fn11284(m, b+12, t, b+56)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto b
	}
	if e != d {
		goto bz
	}
bA:
	I = d + 2
k:
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if gy&64 != 0 {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(t)))
	cm = gz - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto bC
	}
	Fn9438(m, t)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto b
	}
	o = Q
	n = I
	p = j
	q = k
	r = l
	s = i
	goto d
aM:
	if l < 0 {
		goto bD
	}
	bT = d
	aJ = l
bE:
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = aJ
	o = e
	n = bT
	p = j
	q = k
	r = aJ
	s = i
	goto d
aL:
	if k < 0 {
		goto bF
	}
	bR = d
	aI = k
bG:
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = aI
	o = e
	n = bR
	p = j
	q = aI
	r = l
	s = i
	goto d
aK:
	if j < 0 {
		goto bH
	}
	bP = d
	aH = j
bI:
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = aH
	o = e
	n = bP
	p = aH
	q = k
	r = l
	s = i
	goto d
bH:
	if e != d {
		goto bJ
	}
bK:
	bP = d + 1
	aH = d
	goto bI
bJ:
	bO = C + d<<4
	iI = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = iJ
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(fX)
	goto bK
bF:
	if e != d {
		goto bL
	}
bM:
	bR = d + 1
	aI = d
	goto bG
bL:
	bQ = C + d<<4
	iK = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(bQ))) = iL
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(fY)
	goto bM
bD:
	if e != d {
		goto bN
	}
bO:
	bT = d + 1
	aJ = d
	goto bE
bN:
	bS = C + d<<4
	iM = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = iN
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(fZ)
	goto bO
bq:
	P = b + 12
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = 0
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if f0&4 != 0 {
		goto bP
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+(f4|ab)<<2)))
	if bX == -1 {
		aK = bU
		goto l
	}
	bY = bX
bQ:
	ac = bY + bW
	f5 = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if f5 != ab {
		goto w
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if f6 != 0 {
		goto w
	}
	ad = ac
x:
	if ad != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 4
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+B)))
	ga = Fn11299(m, b+12, f9, b+56)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto b
	}
	if e == d {
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	b1 = b0 + d<<4
	b2 = b0 + B
	iO = *(*int64)(unsafe.Add(a, uint32(b2)+8))
	*(*int64)(unsafe.Add(a, uint32(b1)+8)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b2)))
	*(*int64)(unsafe.Add(a, uint32(b1))) = iP
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(gc)
	goto f
l:
	ad = aK
	goto x
bP:
	f1 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if uint32(ab) < uint32(f1) {
		goto bS
	}
bT:
	ad = 0
	goto x
bS:
	f2 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bV = f2 + ab<<4
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+8)))
	if f3 != 0 {
		aK = bV
		goto l
	}
	goto bT
bU:
	aK = bU
	goto l
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if bZ != -1 {
		bY = bZ
		goto bQ
	}
	goto bU
bR:
	f7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = f7
	o = e
	n = d
	p = j
	q = k
	r = l
	s = i
	goto d
br:
	base.MemoryCopy(m, b4, b3+16, R)
	goto bs
bt:
	gh = Fn11765(m, t)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aN = gi
	goto bu
bv:
	ag = 0
	goto v
bx:
	ag = 0
	goto v
by:
	gn = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	aS = gp + aL
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+9)))
	if gq == 0 {
		I = d
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aS)))
	gr = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = gr - 1
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd
	if cd != 0 {
		I = d
		goto k
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aS)))
	Fn11795(m, gs)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto b
	}
	I = d
	goto k
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cf = 4
	cg = ce + d<<(uint(cf)%32)
	ch = ce + B
	iQ = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(ch)))
	*(*int64)(unsafe.Add(a, uint32(cg))) = iR
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(gw)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cj = d + 1
	ck = ci + cj<<(uint(cf)%32)
	cl = ci + aL
	iS = *(*int64)(unsafe.Add(a, uint32(cl)+8))
	*(*int64)(unsafe.Add(a, uint32(ck)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(cl)))
	*(*int64)(unsafe.Add(a, uint32(ck))) = iT
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(g+Q))))
	*(*uint8)(unsafe.Add(a, uint32(g+cj))) = uint8(gx)
	goto bA
bB:
	o = Q
	n = I
	p = j
	q = k
	r = l
	s = i
	goto d
bC:
	o = Q
	n = I
	p = j
	q = k
	r = l
	s = i
	goto d
bh:
	gE = Fn11765(m, u)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aU = gF
	goto bi
bj:
	aj = 0
	goto t
bl:
	aj = 0
	goto t
bm:
	gK = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = gK
	ak = d
	goto bp
bn:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	cv = cu + d<<4
	cw = cu + B
	iV = *(*int64)(unsafe.Add(a, uint32(cw)+8))
	*(*int64)(unsafe.Add(a, uint32(cv)+8)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = iW
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(gN)
	goto bo
aU:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = 16
	gT = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	gU = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	gV = Fn11778(m, cz+cA, gT, cB+cA, gU)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto b
	}
	D = gV
	goto aV
aT:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if gR&64 != 0 {
		v = S
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = gS + 1
	v = S
	goto o
aW:
	g2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cG = Fn11766(m, D+16, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cG
	cH = cG
	goto aX
aY:
	g3 = Fn11765(m, v)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a0 = g4
	goto aZ
a0:
	an = 0
	goto q
a2:
	an = 0
	goto q
a3:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if g9&64 != 0 {
		goto y
	}
	ha = *(*int32)(unsafe.Add(a, uint32(v)))
	cP = ha - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto y
	}
	Fn9438(m, v)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto b
	}
y:
	hc = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	a5 = hd + B
	he = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+9)))
	if he == 0 {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	hf = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = hf - 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cR != 0 {
		goto z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(a5)))
	Fn11795(m, hg)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto b
	}
z:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32(a6) < 2 {
		o = e
		n = d
		p = j
		q = k
		r = l
		s = i
		goto d
	}
	cS = 1
	a7 = B + 16
	cT = a6 + cS
bV:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	a8 = hi + a7
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(a8+9))))
	if hj == 0 {
		goto A
	}
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	hk = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = hk - 1
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV
	if cV != 0 {
		goto A
	}
	hl = *(*int32)(unsafe.Add(a, uint32(a8)))
	Fn11795(m, hl)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto b
	}
A:
	cW = cT - 1
	if 2 < cW {
		a7 = a7 + 16
		cT = cW
		goto bV
	}
	o = a6 + e - cS
	n = d
	p = j
	q = k
	r = l
	s = i
	goto d
a4:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a9 = hs
	goto a5
a6:
	o = e
	n = ao
	p = j
	q = k
	r = l
	s = i
	goto d
a7:
	c7 = d
	T = e
	aq = ao
	goto ba
a8:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	c4 = 4
	c5 = c3 + ao<<(uint(c4)%32)
	c6 = c3 + c2<<(uint(c4)%32)
	iZ = *(*int64)(unsafe.Add(a, uint32(c6)+8))
	*(*int64)(unsafe.Add(a, uint32(c5)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(c6)))
	*(*int64)(unsafe.Add(a, uint32(c5))) = i0
	goto a9
bb:
	o = T
	n = c8
	p = j
	q = k
	r = l
	s = i
	goto d
bd:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dd = dc + ar
	de = dc + at - 16
	i1 = *(*int64)(unsafe.Add(a, uint32(de)+8))
	*(*int64)(unsafe.Add(a, uint32(dd)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(de)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = i2
	goto be
bf:
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	dh = dg + ar
	di = dg + at
	i3 = *(*int64)(unsafe.Add(a, uint32(di)+8))
	*(*int64)(unsafe.Add(a, uint32(dh+24))) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(dh+16))) = i4
	goto bg
aS:
	if e != d {
		goto bW
	}
bX:
	au = d + 1
	U = d
	goto g
bW:
	dk = C + d<<4
	i5 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(dk))) = i6
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(hu)
	goto bX
S:
	*(*int32)(unsafe.Add(a, uint32(V))) = J + bc
	W = bc
	goto V
T:
	bd = dp
	goto U
W:
	base.MemoryFill(m, W, int32(255), J)
	goto X
Y:
	E = av << 2
	F = W + E
	du = F + E
	dv = du + E
	aw = dv + E
	dw = aw + E
	dx = dw + E
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	c = dy
bY:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+25))))
	ax = base.B2i32(z != 1)
	if ax == 0 {
		goto bZ
	}
b0:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+26))))
	ay = base.B2i32(y != 1)
	if ay == 0 {
		goto b1
	}
b2:
	dB = 24
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c+dB))))
	switch hI - dB {
	case 0:
		goto b3
	case 1, 9, 14, 15, 16, 17, 149, 150, 151, 152, 153, 154, 155, 156:
		goto b4
	default:
	case 4:
		goto b5
	case 5:
		goto b6
	case 8, 52, 58, 61, 64, 67, 70, 73, 108, 109, 110, 111:
		goto b7
	case 26, 41, 42, 43, 76, 82, 92, 93, 161, 189:
		goto b8
	case 35, 37, 45:
		goto b9
	case 44:
		goto ca
	case 75:
		goto cb
	case 83:
		goto cc
	case 85, 114:
		goto cd
	case 88:
		goto ce
	case 89:
		goto cf
	case 98:
		goto cg
	case 118:
		goto ch
	case 121, 122:
		goto ci
	case 124:
		goto cj
	case 144:
		goto ck
	case 157:
		goto cl
	case 178:
		goto cm
	case 184:
		goto cn
	case 188:
		goto co
	}
a:
	eD = c + 28
	if uint32(eD) < uint32(dy+dt*28) {
		c = eD
		goto bY
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eE = iw
	goto Z
bZ:
	dz = c + 4
	hE = *(*int32)(unsafe.Add(a, uint32(dz)))
	hF = *(*int32)(unsafe.Add(a, uint32(w+hE<<2)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = hF
	goto b0
b1:
	dA = c + 8
	hG = *(*int32)(unsafe.Add(a, uint32(dA)))
	hH = *(*int32)(unsafe.Add(a, uint32(w+hG<<2)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = hH
	goto b2
cp:
	eB = c + 16
	iv = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(eB))) = iv&1 | eC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eC + 12
	goto a
cq:
	ez = c + 16
	iu = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ez))) = iu&3 | eA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eA + 12
	goto a
co:
	ex = c + 16
	it = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ex))) = it&3 | ey
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ey + 8
	goto a
ch:
	ev = c + 16
	is = *(*int32)(unsafe.Add(a, uint32(ev)))
	if is == -1 {
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ew + 8
	goto a
cm:
	et = c + 16
	ir = *(*int32)(unsafe.Add(a, uint32(et)))
	if ir == -1 {
		goto a
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(et))) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eu + 4
	goto a
b8:
	if y != 1 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = es
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = es + 8
	goto a
cn:
	iq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eq = dx + iq<<2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 0 <= er {
		goto cr
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(eq))) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bt + 4
	goto a
ci:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ep
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ep + 4
	goto a
ck:
	ip = *(*int32)(unsafe.Add(a, uint32(c+8)))
	en = dv + ip<<2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if 0 <= eo {
		goto cs
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(en))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs + 4
	goto a
cc:
	if z != 1 {
		goto a
	}
	im = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ej = F + im<<2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 0 <= ek {
		goto ct
	}
	em = c + 16
	io = *(*int32)(unsafe.Add(a, uint32(em)))
	br = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(em))) = io&1 | br
	*(*int32)(unsafe.Add(a, uint32(ej))) = br & -2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = br + 4
	goto a
ca:
	if z != 1 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(c+4)))
	eh = F + il<<2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 0 <= ei {
		goto cu
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bq
	*(*int32)(unsafe.Add(a, uint32(eh))) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq + 4
	goto a
cd:
	if y != 1 {
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ef = F + ik<<2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 0 <= eg {
		goto cv
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bp
	*(*int32)(unsafe.Add(a, uint32(ef))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp + 4
	goto a
b4:
	if ax == 0 {
		goto cw
	}
	if y != 1 {
		goto a
	}
	ih = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eb = F + ih<<2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 0 <= ec {
		goto cx
	}
	ee = c + 16
	ij = *(*int32)(unsafe.Add(a, uint32(ee)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(ee))) = ij&3 | bo
	*(*int32)(unsafe.Add(a, uint32(eb))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo + 4
	goto a
cl:
	if z != 1 {
		goto m
	}
	if y != 1 {
		goto m
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	d6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(h5+d6<<4)+8)))
	if h6 != 6 {
		goto m
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h8 = Fn9318(m, b+12, l0, h7, d6, 1, b+76)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = h8
	goto a
cb:
	h4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d4 = W + h4<<2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 0 <= d5 {
		goto cy
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bn
	*(*int32)(unsafe.Add(a, uint32(d4))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bn + 4
	goto a
cg:
	h3 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d2 = W + h3<<2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 0 <= d3 {
		goto cz
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bm
	*(*int32)(unsafe.Add(a, uint32(d2))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm + 4
	goto a
cf:
	if ay == 0 {
		goto cA
	}
	if z != 1 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d0 = F + h2<<2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 0 <= d1 {
		goto cB
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bl
	*(*int32)(unsafe.Add(a, uint32(d0))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 4
	goto a
ce:
	if y != 1 {
		goto a
	}
	if z == 0 {
		goto cC
	}
	dX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dX + 8
	goto a
b9:
	hW = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dT = du + hW<<2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 0 <= dU {
		goto cD
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(dT))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj + 4
	goto a
cj:
	if y != 1 {
		goto a
	}
	if z != 0 {
		goto cp
	}
	hT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dP = aw + hT<<2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 0 <= dQ {
		goto cE
	}
	dS = c + 16
	hV = *(*int32)(unsafe.Add(a, uint32(dS)))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dS))) = hV&1 | bi
	*(*int32)(unsafe.Add(a, uint32(dP))) = bi & -2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bi + 12
	goto a
b7:
	if y != 1 {
		goto a
	}
	if z != 0 {
		goto cq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dL = aw + hQ<<2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 0 <= dM {
		goto cF
	}
	dO = c + 16
	hS = *(*int32)(unsafe.Add(a, uint32(dO)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(dO))) = hS&3 | bh
	*(*int32)(unsafe.Add(a, uint32(dL))) = bh & -4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh + 12
	goto a
b3:
	if y != 1 {
		goto a
	}
	if z == 0 {
		goto cG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dK + 12
	goto a
b5:
	if y != 1 {
		goto a
	}
	if z == 0 {
		goto cH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH + 12
	goto a
b6:
	if ax == 0 {
		goto cI
	}
	if y != 1 {
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dD = F + hN<<2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 0 <= dE {
		goto cJ
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = be
	*(*int32)(unsafe.Add(a, uint32(dD))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be + 4
	goto a
cI:
	if ay != 0 {
		dC = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(c+44))) = dC
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = dC + 12
		goto a
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	hK = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hL = Fn9318(m, b+12, l0, hJ, hK, 3, b+76)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = hL
	goto a
cJ:
	*(*int32)(unsafe.Add(a, uint32(c+44))) = dE
	goto a
cK:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = bf
	*(*int32)(unsafe.Add(a, uint32(dF))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf + 12
	goto a
cH:
	hO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dF = aw + hO<<2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	if dG < 0 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c+44))) = dG
	goto a
cL:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bg
	*(*int32)(unsafe.Add(a, uint32(dI))) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg + 12
	goto a
cG:
	hP = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dI = dx + E + hP<<2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if dJ < 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = dJ
	goto a
cF:
	dN = c + 16
	hR = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = hR&3 | dM
	goto a
cE:
	dR = c + 16
	hU = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = hU&1 | dQ
	goto a
cD:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = dU
	goto a
cM:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bk
	*(*int32)(unsafe.Add(a, uint32(dV))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk + 8
	goto a
cC:
	hX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	dV = dw + hX<<2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	if dW < 0 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = dW
	goto a
cA:
	if ax != 0 {
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(c+12))) = dZ
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = dZ + 8
		goto a
	}
	dY = 12
	hY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	h0 = Fn9318(m, b+dY, l0, hY, hZ, 2, b+76)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+dY))) = h0
	goto a
cB:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d1
	goto a
cz:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d3
	goto a
cy:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d5
	goto a
m:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d7 + 8
	goto a
cw:
	if ay != 0 {
		d9 = c + 16
		ig = *(*int32)(unsafe.Add(a, uint32(d9)))
		ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
		*(*int32)(unsafe.Add(a, uint32(d9))) = ig&3 | ea
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = ea + 12
		goto a
	}
	d8 = c + 16
	ia = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ib = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ic = Fn9318(m, b+12, l0, ia, ib, 3, b+76)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ic | ie&3
	goto a
cx:
	ed = c + 16
	ii = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ii&3 | ec
	goto a
cv:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = eg
	goto a
cu:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ei
	goto a
ct:
	el = c + 16
	in = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(el))) = in&1 | ek
	goto a
cs:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = eo
	goto a
cr:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = er
	goto a
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if uint32(A) <= uint32(iy) {
		eF = az
		goto ac
	}
	goto ab
e:
	aB = aB + 28
	goto ad
ae:
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	iE = *(*int32)(unsafe.Add(a, uint32(aB-16)))
	eG = iD + iE<<4
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+8)))
	if iF != 11 {
		goto e
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eH = (iG + 7) & -8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eH
	*(*int32)(unsafe.Add(a, uint32(eG)+12)) = eH
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = iH + 16
	goto e
}
func Fn11780(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, mP, b, ag, a9, fX, fY, fZ, H, b5, u, f0, b6, c8, b7, q int32
	var f1, b8, b9, c9, ah, ba, bb, f2, y, bc, da, db, dc, mQ, f3, f4 int32
	var ca, f5, dd, de, f6, f7, df, bd, dg, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, dh, ai, aj, gp, be, R, S int32
	var bf, di, dj, gq, dk, ak, dl, gr, dm, dn, cb, do, cc, gs, gt, gu int32
	var dp, dq, dr, gv, gw, gx, gy, cd, ce, cf, gz, ds, dt, du, gA, gB int32
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var al, cg, dv, z, T, ch, A, j, dw, ci, bg, am, cj, dx, gS, gT int32
	var mR, dy, ck, gU, gV, dz, gW, bh, dA, gX, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, dB, dC, g8, g9, ha, dD, hb, dE, hc, U, bi, v int32
	var hd, he, hf, hg, dF, B, hh, hi, Y, hj, cl, cm, dG, hk, hl, hm int32
	var hn, ho, dH, hp, hq, dI, bj, hr, hs, dJ, dK, ht, hu, mS, hv, V int32
	var hw, hx, l, s, dL, hy, bk, hz, i, hA, hB, hC, mT, mU, D, cn int32
	var W, hD, hE, hF, dM, co, mV, cp, mW, mX, mY, dN, dO, hG, hH, hI int32
	var dP, hJ, hK, mZ, hL, hM, hN, bl, Z, hO, dQ, hP, hQ, hR, m0, hS int32
	var dR, hT, hU, hV, hW, dS, hX, an, hY, hZ, m1, m2, m3, m4, cq, h0 int32
	var h1, h2, ao, cr, cs, m5, dT, h3, h4, h5, h6, h7, ap, aq, ar, as int32
	var at, h8, dU, m6, h9, ia, ib, ct, ic, cu, id, bm, I, cv, au, ie int32
	var dV, ig, ih, m7, ii, m8, ij, ik, il, im, dW, dX, in, E, dY, io int32
	var ip, m9, iq, na, ir, is, r, bn, nb, cw, it, cx, bo, iu, dZ, nc int32
	var cy, bp, nd, iv, av, ne, d0, nf, d1, bq, cz, aw, ax, ng, iw, ix int32
	var iy, iz, cA, br, iA, d2, bs, cB, bt, d3, d4, d5, d6, iB, cC, iC int32
	var d7, nh, iD, ni, iE, iF, nj, cD, cE, nk, nl, k, iG, nm, nn, d8 int32
	var iH, no, np, h, nq, nr, e, d, ns, n, d9, iI, iJ, bu, iK, iL int32
	var iM, iN, J, iO, iP, iQ, iR, ea, iS, nt, nu, iT, iU, iV, nv, nw int32
	var eb, iW, ec, iX, ed, ee, K, nx, ef, ay, ny, eg, az, nz, eh, aA int32
	var nA, ei, ej, iY, aa, iZ, nB, i0, i1, nC, cF, ek, el, i2, nD, i3 int32
	var em, en, i4, eo, i5, ep, eq, L, nE, er, aB, nF, es, aC, nG, et int32
	var aD, nH, eu, ev, i6, ab, i7, nI, i8, i9, nJ, cG, ew, ex, ja, nK int32
	var jb, ey, ez, nL, nM, nN, eA, jc, nO, nP, jd, aE, je, jf, jg, jh int32
	var ji, eB, jj, jk, ac, nQ, aF, cH, nR, ad, nS, eC, jl, bv, jm, jn int32
	var jo, ae, eD, eE, jp, eF, N, jq, jr, nT, js, jt, nU, ju, jv, nV int32
	var jw, jx, nW, f, o, p, jy, jz, nX, jA, jB, nY, jC, jD, nZ, jE int32
	var jF, n0, jG, jH, n1, eG, jI, eH, cI, jJ, eI, n2, n3, n4, jK, n5 int32
	var jL, jM, eJ, eK, n6, n7, n8, cJ, jN, cK, jO, cL, bw, bx, n9, eL int32
	var aG, oa, ob, oc, od, cM, aH, eM, jP, oe, by, of, eN, aI, og, eO int32
	var aJ, oh, eP, aK, oi, eQ, eR, jQ, jR, eS, jS, jT, jU, oj, ok, t int32
	var ol, om, g, jV, cN, jW, bz, jX, jY, eT, jZ, eU, eV, on, j0, cO int32
	var j1, cP, eW, j2, j3, oo, op, eX, eY, oq, j4, j5, bA, bB, aL, j6 int32
	var bC, j7, j8, j9, cQ, eZ, ka, kb, kc, kd, or, e0, e1, os, ke, kf int32
	var e2, aM, C, ot, kg, cR, kh, bD, ki, kj, e3, kk, e4, e5, ou, kl int32
	var cS, km, cT, e6, kn, ko, ov, ow, e7, e8, ox, kp, kq, bE, bF, aN int32
	var kr, bG, ks, kt, ku, cU, e9, kv, kw, kx, ky, oy, fa, fb, oz, kz int32
	var kA, fc, bH, fd, fe, aO, kB, cV, oA, kC, oB, oC, w, oD, kD, cW int32
	var kE, bI, kF, kG, ff, kH, fg, fh, oE, kI, cX, kJ, cY, fi, kK, kL int32
	var oF, oG, fj, fk, oH, kM, kN, bJ, bK, aP, kO, bL, kP, kQ, kR, cZ int32
	var fl, kS, kT, kU, kV, oI, fm, fn, oJ, kW, kX, fo, aQ, kY, fp, fq int32
	var fr, aR, kZ, fs, ft, oK, k0, oL, oM, x, oN, k1, c0, k2, bM, k3 int32
	var k4, fu, k5, fv, fw, oO, k6, c1, k7, c2, fx, k8, k9, oP, oQ, fy int32
	var fz, oR, la, lb, bN, bO, aS, lc, bP, ld, le, lf, c3, fA, lg, lh int32
	var li, lj, oS, fB, fC, oT, lk, ll, fD, aT, lm, aU, ln, oU, oV, c4 int32
	var c5, X, aV, lo, lp, oW, bQ, lq, lr, oX, oY, ls, O, c6, oZ, lt int32
	var o0, o1, o2, o3, lu, fE, lv, af, lw, lx, ly, lz, aW, aX, aY, aZ int32
	var a0, bR, bS, bT, bU, bV, bW, bX, a1, a2, a3, a4, a5, bY, bZ, lA int32
	var lB, o4, lC, lD, o5, lE, lF, o6, lG, lH, o7, lI, lJ, o8, b0, b1 int32
	var b2, b3, P, F, G, Q int32
	var fF, o9, fG, a6, pa, pb, pc, pd, a7, pe, lK, fH, fI, pf, fJ, fK float64
	var pg, ph, lL, pi, lM, lN, fL, pj, b4, pk, lO, a8, fM, pl, fN, pm float64
	var lP, lQ, lR, lS, lT, lU, pn, po, fO, pp, fP, lV, pq, pr, lW, ps float64
	var pt, fQ, lX, pu, pv, lY, pw, px, lZ, l2, fR, py, l3, l4, fS, fT float64
	var pz, fU, fV, pA, c7, pB, pC, l5, l6 float64
	var l7, l8, l9, ma, mb, mc, md, pD, me, mf, fW, mg, mh, mi, mj, mk int64
	var ml, pE, pF, mm, mn, mo, mp, pG, pH, mq, mr, ms, mt, pI, pJ, mu int64
	var mv, mw, mx, pK, pL, my, mz, mA, mB, pM, pN, mC, mD, mE, mF, pO int64
	var pP, mG, mH, mI, mJ, pQ, pR, mK, mL, mM, mN, pS, pT, mO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mU, nb, ng, nx, ny, nz, nA, nE, nF, nG, nH, of, og, oh, oi
	c = 0
	mP = m.G0
	b = mP - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	ag = l0
aR:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if uint32(a9-9) < 5 {
		goto C
	}
	switch a9 - 32 {
	case 0:
		goto C
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12:
		H = a9
		b5 = ag
		u = c
		goto D
	case 11:
		goto aS
	case 13:
		goto aT
	default:
	}
	if a9 == 0 {
		goto o
	}
	H = a9
	b5 = ag
	u = c
D:
	if H != 48 {
		goto aU
	}
	f0 = b5
aV:
	b6 = f0 + 1
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if c8 == 48 {
		f0 = b6
		goto aV
	}
	if c8 != 0 {
		b7 = c8
		q = b6
		goto E
	}
	P = b6
	F = l1
	G = b
	Q = u
c:
	if F != 0 {
		goto aW
	}
aX:
	l5 = *(*float64)(unsafe.Add(a, uint32(G)+8))
	m.G0 = G + 48
	if Q != 0 {
		goto aY
	}
	l6 = l5
aZ:
	return l6
o:
	P = l0
	F = l1
	G = b
	Q = 0
	goto c
C:
	ag = ag + 1
	goto aR
F:
	fY = ag + 1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	if fZ != 0 {
		H = fZ
		b5 = fY
		u = fX
		goto D
	}
	goto o
aT:
	fX = 1
	goto F
aS:
	fX = 0
	goto F
E:
	f1 = base.I32_extend8_s(b7)
	if uint32((b7-48)&255) <= 9 {
		goto a0
	}
	if b7 != 46 {
		goto a1
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if f5 != 48 {
		goto a2
	}
	dd = c
a3:
	de = dd + 1
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(dd+q+2))))
	if f6 == 48 {
		dd = de
		goto a3
	}
	f7 = f6
	df = de
	bd = q + de + 1
a4:
	dg = base.I32_extend8_s(f7)
	if 8 < uint32(dg-49) {
		goto a5
	}
	f8 = 1
	f9 = q - bd
	gb = c
	gc = c
	gd = dg
	ge = bd
	gf = c
	gg = bd
	gh = c
	gi = df
	gj = c
	gk = f9
	gl = f8
	gm = f9 + f8
	gn = 1
a6:
	dh = gn
	ai = gb
	aj = gc
	gp = gd
	be = ge
	R = c
	S = gh
	bf = gi
	di = gj
G:
	if dh == 0 {
		goto a7
	}
	gq = R + 1
	dk = gp - 48
	if dk == 0 {
		goto a8
	}
	if R <= 0 {
		goto a9
	}
	if R == 1 {
		goto ba
	}
	ak = S
	dl = ai
	gr = R & 2147483646
	dm = aj
bb:
	if ak < 9 {
		goto bc
	}
	dn = dl
bd:
	if ak < 8 {
		goto be
	}
	cb = dn
bf:
	if uint32(ak-17) < 4294967288 {
		goto bg
	}
	do = dm * 10
bh:
	if uint32(ak-16) < 4294967288 {
		goto bi
	}
	cc = do * 10
bj:
	gs = 2
	gt = ak + gs
	gu = gr - gs
	if gu != 0 {
		ak = gt
		dl = cb
		gr = gu
		dm = cc
		goto bb
	}
	if R&1 == 0 {
		gx = cb
		gy = cc
		goto bk
	}
	dp = gt
	dq = cb
	dr = cc
bl:
	if dp < 9 {
		goto bm
	}
	gv = dq
bn:
	if uint32(dp-17) < 4294967288 {
		goto bo
	}
	gw = dr * 10
bp:
	gx = gv
	gy = gw
bk:
	cd = gx
	ce = gy
	cf = R + S
bq:
	if cf <= 8 {
		goto br
	}
	gz = 0
	if 16 < uint32(cf) {
		ds = cd
		dt = ce
		du = gz
		goto H
	}
	ds = cd
	dt = ce*10 + dk
	du = gz
H:
	gC = ds
	gD = dt
	gE = be + 1
	gF = du
	gG = cf + 1
	gH = gq + bf
	gI = 0
bs:
	dh = 0
	ai = gC
	aj = gD
	be = gE
	R = gF
	S = gG
	bf = gH
	di = gI
	goto G
aU:
	b7 = H
	q = b5
	goto E
p:
	if dv&-33 != 69 {
		goto bt
	}
	if H == 48 {
		goto I
	}
	if j != 0 {
		goto I
	}
	if T == 0 {
		goto o
	}
I:
	dx = 1
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	switch gS - 43 {
	case 0:
		gT = dx
		goto J
	default:
		dy = z + dx
		ck = gS
		gU = dx
	case 2:
		goto bu
	}
bv:
	if 9 < uint32((ck-48)&255) {
		goto bw
	}
	if ck&255 == 48 {
		goto bx
	}
	bh = dy
	dA = ck
by:
	if 8 < uint32((dA-49)&255) {
		goto bz
	}
	gX = bh + 1
	gY = 48
	gZ = 255
	g0 = (dA - gY) & gZ
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if uint32((g1-gY)&gZ) <= 9 {
		goto bA
	}
	dD = gX
	hb = g0
bB:
	if 8 < dD-bh {
		goto bC
	}
	dE = hb
bD:
	if gU != 0 {
		goto bE
	}
	hc = 0 - dE
bF:
	U = z
	bi = hc
	v = dD
q:
	if j == 0 {
		goto bG
	}
	fF = base.F64_convert_i32_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fF
	hg = 17
	if hg <= j {
		goto bH
	}
	dF = j
bI:
	B = bi - cj
	if 10 <= j {
		goto bJ
	}
	a6 = fF
bK:
	if B == 0 {
		b0 = l1
		b1 = b
		b2 = v
		b3 = u
		goto g
	}
	if 0 < B {
		goto bL
	}
	if uint32(B) < 4294967274 {
		a7 = a6
		goto r
	}
	pd = *(*float64)(unsafe.Add(a, uint32(23223408-B<<3)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_div(a6, pd)
	P = v
	F = l1
	G = b
	Q = u
	goto c
K:
	al = gJ
	cg = gK
	dv = gL
	z = gM
	T = c
	ch = gN
	A = q
	j = gO
	dw = gP
	ci = gQ
	bg = c
	am = gR
	cj = 0
	goto p
bM:
	ga = ah + 2
	gb = ba
	gc = bb
	gd = bc
	ge = ga + q
	gf = y
	gg = q
	gh = y
	gi = c
	gj = ca
	gk = y
	gl = 1
	gm = ga
	gn = 0
	goto a6
a0:
	b8 = c
	b9 = c
	c9 = f1
	ah = c
bN:
	if uint32(ah) <= 8 {
		goto bO
	}
	if 16 < uint32(ah) {
		ba = b8
		bb = b9
		goto L
	}
	ba = b8
	bb = b9*10 + c9 - 48
L:
	f2 = 1
	y = ah + f2
	bc = int32(*(*int8)(unsafe.Add(a, uint32(ah+q+f2))))
	if uint32((bc-48)&255) < 10 {
		b8 = ba
		b9 = bb
		c9 = bc
		ah = y
		goto bN
	}
	da = y + q
	if uint32(da) <= uint32(q) {
		ca = c
		goto M
	}
	db = da - 1
	dc = c
bP:
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	if mQ != 48 {
		ca = dc
		goto M
	}
	f3 = 1
	f4 = dc + f3
	if y != f4 {
		db = db - f3
		dc = f4
		goto bP
	}
	ca = y
M:
	if bc == 46 {
		goto bM
	}
	gJ = ba
	gK = bb
	gL = bc
	gM = da
	gN = y
	gO = y
	gP = ca
	gQ = y
	gR = y
	goto K
bO:
	ba = b8*10 + c9 - 48
	bb = b9
	goto L
a1:
	gJ = c
	gK = c
	gL = f1
	gM = q
	gN = c
	gO = c
	gP = c
	gQ = c
	gR = c
	goto K
a2:
	f7 = f5
	df = c
	bd = q + 1
	goto a4
a5:
	al = c
	cg = c
	dv = dg
	z = bd
	T = df
	ch = c
	A = q
	j = c
	dw = c
	ci = c
	bg = 1
	am = 1
	cj = 0
	goto p
bQ:
	if S < 0 {
		goto bR
	}
	gA = S
bS:
	if bf < 0 {
		goto bT
	}
	gB = bf
bU:
	al = ai
	cg = aj
	dv = dj
	z = be
	T = R
	ch = gf
	A = gg
	j = gA
	dw = di
	ci = gk
	bg = gl
	am = gm
	cj = gB
	goto p
a7:
	dj = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	if 9 < uint32(dj-48) {
		goto bQ
	}
	dh = 1
	gp = dj
	goto G
a8:
	gC = ai
	gD = aj
	gE = be + 1
	gF = gq
	gG = S
	gH = bf
	gI = di
	goto bs
a9:
	cd = ai
	ce = aj
	cf = S
	goto bq
ba:
	dp = S
	dq = ai
	dr = aj
	goto bl
bc:
	dn = dl * 10
	goto bd
be:
	cb = dn * 10
	goto bf
bg:
	do = dm
	goto bh
bi:
	cc = do
	goto bj
bm:
	gv = dq * 10
	goto bn
bo:
	gw = dr
	goto bp
br:
	ds = cd*10 + dk
	dt = ce
	du = 0
	goto H
bR:
	gA = 17
	goto bS
bT:
	gB = 17
	goto bU
bt:
	U = l0
	bi = c
	v = z
	goto q
J:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	dy = z + 2
	ck = mR
	gU = gT
	goto bv
bu:
	gT = 0
	goto J
bw:
	U = z
	bi = c
	v = z
	goto q
bx:
	gV = dy
bV:
	dz = gV + 1
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	if gW == 48 {
		gV = dz
		goto bV
	}
	bh = dz
	dA = gW
	goto by
bz:
	U = z
	bi = c
	v = bh
	goto q
bA:
	g2 = g0
	g3 = g1
	g4 = gX
bW:
	g5 = 10
	g6 = 255
	g7 = 48
	dB = g2*g5 + g3&g6 - g7
	dC = g4 + 1
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if uint32((g8-g7)&g6) < uint32(g5) {
		g2 = dB
		g3 = g8
		g4 = dC
		goto bW
	}
	g9 = 19999
	if g9 <= dB {
		goto bX
	}
	ha = dB
bY:
	dD = dC
	hb = ha
	goto bB
bX:
	ha = g9
	goto bY
bC:
	dE = 19999
	goto bD
bE:
	hc = dE
	goto bF
bG:
	hd = base.B2i32(H == 48) | base.B2i32(T != 0)
	if hd != 0 {
		goto bZ
	}
	he = U
b0:
	if hd != 0 {
		goto b1
	}
	hf = 0
b2:
	P = he
	F = l1
	G = b
	Q = hf
	goto c
bZ:
	he = v
	goto b0
b1:
	hf = u
	goto b2
bH:
	dF = hg
	goto bI
g:
	P = b2
	F = b0
	G = b1
	Q = b3
	goto c
r:
	Y = B + (j - dF)
	if 0 < Y {
		goto b3
	}
	dI = 0
	if dI <= Y {
		l = dI
		goto s
	}
	bj = 0 - Y
	hr = bj & 15
	if hr != 0 {
		goto b4
	}
	lN = a7
b5:
	hs = int32(uint32(bj) >> 4)
	if hs == 0 {
		l = dI
		goto s
	}
	if 511 < uint32(bj) {
		lz = cg
		goto N
	}
	dJ = hs
	dK = 23223648
	fL = lN
b6:
	if dJ&1 != 0 {
		goto b7
	}
	b4 = fL
b8:
	ht = dK + 8
	hu = int32(uint32(dJ) >> 1)
	if hu != 0 {
		dJ = hu
		dK = ht
		fL = b4
		goto b6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = b4
	mS = base.B2i32(uint32(bj) < 256)
	if mS == 0 {
		goto b9
	}
	hw = ht
	lO = b4
ca:
	if base.F64_eq(lO, float64(0)) != 0 {
		aW = 0
		aX = hw
		aY = H
		aZ = U
		a0 = T
		goto d
	}
	if uint32(bj) < 256 {
		goto cb
	}
	hx = 106
cc:
	l = hx
s:
	if ch != 0 {
		goto cd
	}
	s = j
ce:
	if j < 41 {
		ao = j
		cr = s
		cs = B
		goto O
	}
	dL = 18
	if dL <= s {
		goto cf
	}
	hy = bg + dL
cg:
	bk = hy
	hz = 19
ch:
	i = hz - 1
	if bk < ci {
		goto ci
	}
	hA = ci
cj:
	if am < bk {
		goto ck
	}
	hB = hA
cl:
	hC = hB - 1
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(A+hC))))
	if mT == 48 {
		bk = hC
		hz = i
		goto ch
	}
	mU = base.B2i32(s < i)
	if s < i {
		goto cm
	}
	D = i
cn:
	cn = bi + j - cj - i
	if 8 < i {
		ao = i
		cr = D
		cs = cn
		goto O
	}
	W = 0
	if D <= W {
		bl = W
		Z = W
		goto P
	}
	hD = 0
	if 4 <= uint32(D) {
		goto co
	}
	hG = W
	hH = hD
cp:
	if s < i {
		goto cq
	}
	hI = i
cr:
	dP = hH + A
	hJ = hG
	hK = hI & 3
cs:
	mZ = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	hL = mZ + hJ*10 - 48
	hM = 1
	hN = hK - hM
	if hN != 0 {
		dP = dP + hM
		hJ = hL
		hK = hN
		goto cs
	}
	bl = hL
	Z = D
P:
	if i <= Z {
		ap = bl
		aq = i
		ar = D
		as = W
		at = cn
		goto i
	}
	hO = (i - Z) & 3
	if hO == 0 {
		goto ct
	}
	dQ = am
	hP = bl
	hQ = hO
	hR = Z
cu:
	m0 = int32(*(*int8)(unsafe.Add(a, uint32(dQ+A))))
	hS = m0 + hP*10 - 48
	dR = 1
	hT = hR + dR
	hU = dQ + dR
	hV = hQ - dR
	if hV != 0 {
		dQ = hU
		hP = hS
		hQ = hV
		hR = hT
		goto cu
	}
	hW = hU
	dS = hS
	hX = hT
cv:
	if 4294967292 < uint32(Z-i) {
		ap = dS
		aq = i
		ar = D
		as = W
		at = cn
		goto i
	}
	an = hW + A
	hY = dS
	hZ = hX
cw:
	m1 = int32(*(*int8)(unsafe.Add(a, uint32(an+3))))
	m2 = int32(*(*int8)(unsafe.Add(a, uint32(an+2))))
	m3 = int32(*(*int8)(unsafe.Add(a, uint32(an+1))))
	m4 = int32(*(*int8)(unsafe.Add(a, uint32(an))))
	cq = 10
	h0 = m1 + (m2+(m3+(m4+hY*cq)*cq)*cq)*cq - 53328
	h1 = 4
	h2 = hZ + h1
	if h2 < i {
		an = an + h1
		hY = h0
		hZ = h2
		goto cw
	}
	ap = h0
	aq = i
	ar = D
	as = W
	at = cn
i:
	h8 = as << 2
	dU = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[38])))
	if dU == 0 {
		h9 = ap
		ia = aq
		ib = ar
		ct = as
		ic = at
		goto Q
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[38]))) = m6
	id = ap
	bm = dU
	I = aq
	cv = ar
	au = at
cx:
	*(*int32)(unsafe.Add(a, uint32(bm)+20)) = id
	*(*int64)(unsafe.Add(a, uint32(bm)+12)) = 4294967296
	if 10 <= cv {
		goto cy
	}
	im = 9
	dW = bm
	dX = im
	in = A + bg + im
cz:
	E = j - dw
	if dX < I {
		goto cA
	}
	r = dW
cB:
	bn = 0
	nb = base.B2i32(bn <= au)
	if bn <= au {
		goto cC
	}
	cw = bn - au
cD:
	it = 0
	if bn <= au {
		goto cE
	}
	cx = it
t:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 7 < bo {
		goto R
	}
	iu = bo << 2
	dZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[38])))
	if dZ == 0 {
		goto R
	}
	nc = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[38]))) = nc
	bp = dZ
cF:
	*(*int64)(unsafe.Add(a, uint32(bp)+12)) = 0
	nd = *(*int32)(unsafe.Add(a, uint32(r)+16))
	iv = nd<<2 + 8
	if iv != 0 {
		goto cG
	}
cH:
	av = Fn11782(m, b+8, b+36, b+32)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, _consts[39]))
	if d0 != 0 {
		goto cI
	}
	d1 = Fn27977(m, 28)
	a = m.M
	if d1 == 0 {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(d1)+4)) = 8589934593
	bq = d1
cK:
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = cz
	*(*int64)(unsafe.Add(a, uint32(bq)+12)) = 4294967296
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ng = base.B2i32(aw <= ax)
	if aw <= ax {
		goto cL
	}
	iw = ax
cM:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+32))
	iy = 54 - ix
	if aw <= ax {
		goto cN
	}
	iz = 0
cO:
	cA = iz + cw
	br = ax - l + ix
	if -1022 < br {
		bs = iy
		cB = cz
		bt = aw
		goto u
	}
	iA = -1021 - br
	d2 = iy - iA
	if 4294966244 <= uint32(br) {
		goto cP
	}
	if uint32(br) < 4294966224 {
		bs = d2
		cB = cz
		bt = 2146435072
		goto u
	}
	bs = d2
	cB = cz
	bt = int32(1) << (uint(-1053-br) % 32)
u:
	d3 = cA + bs
	d4 = cx + l - iw + bs
	if d3 < d4 {
		goto cQ
	}
	d5 = d4
cR:
	if d5 < cA {
		goto cS
	}
	d6 = cA
cT:
	iB = 0
	if iB < d6 {
		goto cU
	}
	cC = iB
cV:
	iC = d3 - cC
	if cw == 0 {
		goto cW
	}
	d7 = Fn11783(m, bq, cw)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	iD = Fn11784(m, d7, av)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if 8 <= iE {
		goto cX
	}
	iF = iE << 2
	nj = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(av))) = nj
	*(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[38]))) = av
	cD = d7
	cE = iD
S:
	if 0 < iC {
		goto cY
	}
	k = cE
cZ:
	iG = d4 - cC
	if 0 < cx {
		goto c0
	}
	d8 = bp
c1:
	iH = cA - cC
	if 0 < iG {
		goto c2
	}
	h = d8
c3:
	if 0 < iH {
		goto c4
	}
	e = cD
c5:
	d = Fn11786(m, k, h)
	a = m.M
	ns = m.ExcPending
	if ns != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	iI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	iJ = d9 - iI
	if iJ != 0 {
		eb = iJ
		goto T
	}
	bu = iI<<2 + 16
c6:
	iK = *(*int32)(unsafe.Add(a, uint32(bu+d)))
	iL = *(*int32)(unsafe.Add(a, uint32(bu+e)))
	if iK != iL {
		goto c7
	}
	iN = 4
	if 24 < bu+iN {
		bu = bu - iN
		goto c6
	}
	if I < E {
		goto U
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iO = J & 1048575
	if n != 0 {
		goto c8
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if iO|nt == 0 {
		ae = d
		eD = J
		goto v
	}
V:
	if bt != 0 {
		goto c9
	}
	nu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if nu&cB == 0 {
		eF = d
		goto w
	}
da:
	a8 = base.F64_reinterpret_i64(base.I64_extend_i32_u(J&2146435072-54525952) << 32)
	if n != 0 {
		goto db
	}
	if l == 0 {
		fN = a8
		goto W
	}
	iU = int32(uint32(J)>>20) & 2047
	if 106 < uint32(iU) {
		fN = a8
		goto W
	}
	fN = base.F64_mul(a8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-iU<<20)<<32))
W:
	pm = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lP = base.F64_sub(pm, fN)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lP
	if base.F64_eq(lP, float64(0)) != 0 {
		aW = r
		aX = e
		aY = d
		aZ = k
		a0 = h
		goto d
	}
dc:
	iV = 1
	f = d
	o = iV - n
	p = iV
b:
	jy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= jy {
		goto dd
	}
	jz = jy << 2
	nX = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(k))) = nX
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[38]))) = k
de:
	if h == 0 {
		goto X
	}
	jA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 <= jA {
		goto df
	}
	jB = jA << 2
	nY = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h))) = nY
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[38]))) = h
X:
	if e == 0 {
		goto Y
	}
	jC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 8 <= jC {
		goto dg
	}
	jD = jC << 2
	nZ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(e))) = nZ
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[38]))) = e
Y:
	if r == 0 {
		goto Z
	}
	jE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 8 <= jE {
		goto dh
	}
	jF = jE << 2
	n0 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(r))) = n0
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[38]))) = r
Z:
	jG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 8 <= jG {
		goto di
	}
	jH = jG << 2
	n1 = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(f))) = n1
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[38]))) = f
dj:
	if p != 0 {
		goto aa
	}
	l3 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(l3, float64(0)) != 0 {
		goto dk
	}
	n2 = Fn11782(m, b+8, b+40, b+44)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jK = 53 - n4
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jL = n5 - l
	jM = jL + 1074
	if jK < jM {
		goto dl
	}
	eJ = jM
dm:
	eK = Fn11785(m, n2, eJ+1)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(eK)+20))
	*(*int32)(unsafe.Add(a, uint32(eK)+20)) = n7 | 1
	n8 = *(*int32)(unsafe.Add(a, _consts[39]))
	cJ = eK
	jN = eJ ^ -1
	cK = n8
	jO = jL
	cL = base.B2i32(o == 0)
dn:
	bw = j + B
	bx = jO - bw + jN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	if cK != 0 {
		goto do
	}
	eL = Fn27977(m, 28)
	a = m.M
	if eL == 0 {
		goto dp
	}
	*(*int64)(unsafe.Add(a, uint32(eL)+4)) = 8589934593
	aG = eL
dq:
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = 1
	*(*int64)(unsafe.Add(a, uint32(aG)+12)) = 4294967296
	if 2 <= bw {
		goto dr
	}
	if bw == 1 {
		cM = cJ
		aH = aG
		goto ab
	}
	oc = Fn11783(m, cJ, 1-bw)
	a = m.M
	od = m.ExcPending
	if od != 0 {
		goto a
	}
	cM = oc
	aH = aG
ab:
	eM = bx & (bx >> 31)
	jP = 16
	oe = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	by = *(*int32)(unsafe.Add(a, uint32(aH+jP+oe<<2)))
	of = base.B2i32(uint32(by) < 65536)
	if uint32(by) < 65536 {
		goto ds
	}
	eN = 0
dt:
	if uint32(by) < 65536 {
		goto du
	}
	aI = by
dv:
	og = base.B2i32(uint32(aI) < 16777216)
	if uint32(aI) < 16777216 {
		goto dw
	}
	eO = eN
dx:
	if uint32(aI) < 16777216 {
		goto dy
	}
	aJ = aI
dz:
	oh = base.B2i32(uint32(aJ) < 268435456)
	if uint32(aJ) < 268435456 {
		goto dA
	}
	eP = eO
dB:
	if uint32(aJ) < 268435456 {
		goto dC
	}
	aK = aJ
dD:
	oi = base.B2i32(uint32(aK) < 1073741824)
	if uint32(aK) < 1073741824 {
		goto dE
	}
	eQ = eP
dF:
	if uint32(aK) < 1073741824 {
		goto dG
	}
	eR = aK
dH:
	if uint32(eR) < 1073741824 {
		goto dI
	}
	jQ = eQ + 1
dJ:
	if eR < 0 {
		goto dK
	}
	jR = jQ
dL:
	eS = (eM + jR + 28) & 31
	jS = 0
	if jS < bx {
		goto dM
	}
	jT = jS
dN:
	jU = eS + jT
	if jU != 0 {
		goto dO
	}
	t = cM
dP:
	if eS != eM {
		goto dQ
	}
	g = aH
dR:
	mj = 0
	jV = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if jV < cN {
		aM = 0
		goto j
	}
	jW = 1
	bz = cN - jW
	jX = bz << 2
	jY = t + jX
	eT = 20
	jZ = *(*int32)(unsafe.Add(a, uint32(jY+eT)))
	eU = g + eT
	eV = eU + jX
	on = *(*int32)(unsafe.Add(a, uint32(eV)))
	j0 = on + jW
	cO = base.I32_div_u_s(jZ, j0)
	j1 = t + eT
	if uint32(jZ) < uint32(j0) {
		bB = jV
		aL = bz
		goto ac
	}
	cP = j1
	eW = eU
	mk = mj
	ml = mj
dS:
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(cP))))
	pF = int64(*(*uint32)(unsafe.Add(a, uint32(eW))))
	mm = pF*base.I64_extend_i32_u(cO) + ml
	mn = pE - (mk + mm&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cP))) = uint32(mn)
	j2 = 4
	mo = 32
	j3 = eW + j2
	if uint32(j3) <= uint32(eV) {
		cP = cP + j2
		eW = j3
		mk = int64(uint64(mn)>>(uint(mo)%64)) & 1
		ml = int64(uint64(mm) >> (uint(mo) % 64))
		goto dS
	}
	oo = *(*int32)(unsafe.Add(a, uint32(jY+20)))
	if oo != 0 {
		goto dT
	}
	if cN < 3 {
		goto dU
	}
	eX = bz
	eY = cN<<2 + 16
dV:
	oq = *(*int32)(unsafe.Add(a, uint32(t+eY-4)))
	if oq != 0 {
		bA = eX
		goto ad
	}
	j4 = eX - 1
	j5 = eY - 4
	if 24 < j5 {
		eX = j4
		eY = j5
		goto dV
	}
	bA = j4
ad:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bA
	bB = bA
	aL = bA
ac:
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if j6 == bB {
		goto dW
	}
	if bB < j6 {
		aM = cO
		goto j
	}
ae:
	cQ = j1
	mp = 0
	eZ = eU
dX:
	pG = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	pH = int64(*(*uint32)(unsafe.Add(a, uint32(eZ))))
	mq = pG - (mp + pH)
	*(*uint32)(unsafe.Add(a, uint32(cQ))) = uint32(mq)
	ka = 4
	kb = eZ + ka
	if uint32(kb) <= uint32(eV) {
		cQ = cQ + ka
		mp = int64(uint64(mq)>>32) & 1
		eZ = kb
		goto dX
	}
	kc = cO + 1
	kd = aL << 2
	or = *(*int32)(unsafe.Add(a, uint32(t+kd+20)))
	if or != 0 {
		aM = kc
		goto j
	}
	if aL < 2 {
		e2 = aL
		goto af
	}
	e0 = kd + 20
	e1 = aL
dY:
	os = *(*int32)(unsafe.Add(a, uint32(t+e0-4)))
	if os != 0 {
		e2 = e1
		goto af
	}
	ke = e1 - 1
	kf = e0 - 4
	if 24 < kf {
		e0 = kf
		e1 = ke
		goto dY
	}
	e2 = ke
af:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e2
	aM = kc
j:
	if aM == 0 {
		goto dZ
	}
	fd = t
	fe = aM
d0:
	if s <= 0 {
		goto d1
	}
	aO = fd
	kB = fe
	cV = 0
d2:
	oA = int32(*(*int8)(unsafe.Add(a, uint32(cV+A))))
	kC = oA - kB - 48
	if kC != 0 {
		c4 = aO
		c5 = kC
		goto x
	}
	oB = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if oB != 0 {
		goto ag
	}
	oC = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if oC != 1 {
		goto ag
	}
	X = aO
	aV = base.B2i32(cV+1 < E)
k:
	lo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if 8 <= lo {
		goto d3
	}
	lp = lo << 2
	oW = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(X))) = oW
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[38]))) = X
	bQ = aV
ah:
	lq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 8 <= lq {
		goto d4
	}
	lr = lq << 2
	oX = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(g))) = oX
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[38]))) = g
d5:
	l4 = float64(0)
	if base.F64_eq(l3, l4) != 0 {
		goto d6
	}
	if bQ < 0 {
		goto d7
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bQ != 0 {
		goto d8
	}
	c6 = int32(uint32(O)>>20)&2047 - l
	if c6 <= 0 {
		goto d9
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if o0&1 == 0 {
		af = O
		goto e
	}
ai:
	if cL != 0 {
		fE = O
		goto aj
	}
ea:
	fS = base.F64_reinterpret_i64(base.I64_extend_i32_u(O&2146435072-54525952) << 32)
	if l == 0 {
		fT = fS
		goto ak
	}
	lu = int32(uint32(O)>>20) & 2047
	if 106 < uint32(lu) {
		fT = fS
		goto ak
	}
	fT = base.F64_mul(fS, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-lu<<20)<<32))
ak:
	pz = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = base.F64_add(fT, pz)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c7
	af = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(c7)) >> 32))
e:
	lw = 0
	lx = 2146435072
	ly = af & lx
	if ly == lx {
		bR = lw
		bS = e
		bT = f
		bU = k
		bV = h
		goto h
	}
	if ly != 0 {
		goto aa
	}
	pB = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.F64_eq(pB, float64(0)) != 0 {
		aW = lw
		aX = e
		aY = f
		aZ = k
		a0 = h
		goto d
	}
aa:
	if l == 0 {
		b0 = l1
		b1 = b
		b2 = v
		b3 = u
		goto g
	}
	pC = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(pC, float64(1.232595164407831e-32))
	b0 = l1
	b1 = b
	b2 = v
	b3 = u
	goto g
bJ:
	o9 = *(*float64)(unsafe.Add(a, uint32(dF<<3)+uint32(_consts[40])))
	fG = base.F64_add(base.F64_mul(o9, fF), base.F64_convert_i32_u(cg))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fG
	if 15 < uint32(j) {
		a7 = fG
		goto r
	}
	a6 = fG
	goto bK
bL:
	if uint32(B) <= 22 {
		goto eb
	}
	if 37-j < B {
		a7 = a6
		goto r
	}
	hh = 15 - j
	hi = 3
	pb = *(*float64)(unsafe.Add(a, uint32(hh<<(uint(hi)%32))+uint32(_consts[41])))
	pc = *(*float64)(unsafe.Add(a, uint32((B-hh)<<(uint(hi)%32))+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(base.F64_mul(pb, a6), pc)
	P = v
	F = l1
	G = b
	Q = u
	goto c
eb:
	pa = *(*float64)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_mul(pa, a6)
	P = v
	F = l1
	G = b
	Q = u
	goto c
am:
	if a1 == 0 {
		b0 = bW
		b1 = bX
		b2 = bY
		b3 = bZ
		goto g
	}
	if a4 == 0 {
		goto an
	}
	lA = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if 8 <= lA {
		goto ec
	}
	lB = lA << 2
	o4 = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(a4))) = o4
	*(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[38]))) = a4
an:
	if a5 == 0 {
		goto ao
	}
	lC = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if 8 <= lC {
		goto ed
	}
	lD = lC << 2
	o5 = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o5
	*(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[38]))) = a5
ao:
	if a2 == 0 {
		goto ap
	}
	lE = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if 8 <= lE {
		goto ee
	}
	lF = lE << 2
	o6 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(a2))) = o6
	*(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[38]))) = a2
ap:
	lG = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if 8 <= lG {
		goto ef
	}
	lH = lG << 2
	o7 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(a1))) = o7
	*(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[38]))) = a1
eg:
	if a3 == 0 {
		b0 = bW
		b1 = bX
		b2 = bY
		b3 = bZ
		goto g
	}
	lI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if 8 <= lI {
		goto eh
	}
	lJ = lI << 2
	o8 = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(a3))) = o8
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[38]))) = a3
	P = bY
	F = bW
	G = bX
	Q = bZ
	goto c
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405312
	bW = l1
	bX = b
	a1 = bR
	a2 = bS
	a3 = bT
	a4 = bU
	a5 = bV
	bY = v
	bZ = u
	goto am
d:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	bW = l1
	bX = b
	a1 = aW
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
	bY = v
	bZ = u
	goto am
N:
	aW = 0
	aX = lz
	aY = H
	aZ = U
	a0 = T
	goto d
y:
	l = 0
	goto s
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hp + 55574528
	goto y
b3:
	hj = Y & 15
	if hj != 0 {
		goto ej
	}
	fH = a7
ek:
	cl = Y & 2147483632
	if cl == 0 {
		goto y
	}
	if 309 <= uint32(cl) {
		goto el
	}
	if uint32(Y) < 32 {
		goto em
	}
	cm = int32(uint32(Y) >> 4)
	dG = 23223600
	fI = fH
	hk = 0
en:
	if cm&1 != 0 {
		goto eo
	}
	fJ = fI
ep:
	hl = dG + 8
	hm = 1
	hn = hk + hm
	if 3 < uint32(cm) {
		cm = int32(uint32(cm) >> (uint(hm) % 32))
		dG = hl
		fI = fJ
		hk = hn
		goto en
	}
	ho = hl
	fK = fJ
	dH = hn
eq:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = fK
	l7 = 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(fK))>>(uint(l7)%64))) - 55574528
	pg = *(*float64)(unsafe.Add(a, uint32(dH<<3)+uint32(_consts[42])))
	ph = *(*float64)(unsafe.Add(a, uint32(b)+8))
	lL = base.F64_mul(pg, ph)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lL
	hp = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(lL)) >> (uint(l7) % 64)))
	hq = hp & 2146435072
	if 2090860544 < uint32(hq) {
		bR = 0
		bS = ho
		bT = dH
		bU = U
		bV = T
		goto h
	}
	if uint32(hq) < 2089811969 {
		goto ei
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405311
	goto y
ej:
	pe = *(*float64)(unsafe.Add(a, uint32(hj<<3)+uint32(_consts[41])))
	lK = base.F64_mul(pe, a7)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lK
	fH = lK
	goto ek
el:
	bR = 0
	bS = cl
	bT = H
	bU = U
	bV = T
	goto h
em:
	ho = cl
	fK = fH
	dH = 0
	goto eq
eo:
	pf = *(*float64)(unsafe.Add(a, uint32(dG)))
	fJ = base.F64_mul(pf, fI)
	goto ep
b4:
	pi = *(*float64)(unsafe.Add(a, uint32(hr<<3)+uint32(_consts[41])))
	lM = base.F64_div(a7, pi)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lM
	lN = lM
	goto b5
b7:
	pj = *(*float64)(unsafe.Add(a, uint32(dK)))
	b4 = base.F64_mul(pj, fL)
	goto b8
b9:
	l8 = base.I64_reinterpret_f64(b4)
	hv = base.I32_wrap_i64(int64(uint64(l8) >> 32))
	V = int32(uint32(hv)>>20) & 2047
	if 106 < uint32(V) {
		goto z
	}
	if uint32(V) <= 75 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_wrap_i64(l8) & (int32(-1) << (uint(107-V) % 32))
z:
	pk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	hw = V
	lO = pk
	goto ca
er:
	if uint32(V) < 53 {
		lz = V
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if !(uint32(V) <= 54) {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(-1) << (uint(75-V) % 32) & hv
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57671680
	goto z
cb:
	hx = 0
	goto cc
cd:
	s = ch
	goto ce
aj:
	fU = base.F64_reinterpret_i64(base.I64_extend_i32_u(fE&2146435072-54525952) << 32)
	if l == 0 {
		fV = fU
		goto aq
	}
	lv = int32(uint32(fE)>>20) & 2047
	if 106 < uint32(lv) {
		fV = fU
		goto aq
	}
	fV = base.F64_mul(fU, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-lv<<20)<<32))
aq:
	pA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c7 = base.F64_sub(pA, fV)
	goto al
es:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	o3 = m.ExcPending
	if o3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cu = Fn27977(m, int32(int64(int32(4)<<(uint(ct)%32))+int64(int32(20))))
	a = m.M
	if cu == 0 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = ct
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = int32(1) << (uint(ct) % 32)
	id = h9
	bm = cu
	I = ia
	cv = ib
	au = ic
	goto cx
O:
	m5 = base.I32_div_s(ao+8, int32(9))
	if ao < 10 {
		ap = al
		aq = ao
		ar = cr
		as = 0
		at = cs
		goto i
	}
	dT = -1
	h3 = 1
et:
	h4 = 1
	h5 = dT + h4
	h6 = h3 << (uint(h4) % 32)
	if h6 < m5 {
		dT = h5
		h3 = h6
		goto et
	}
	h7 = dT + 2
	if 6 < uint32(h5) {
		h9 = al
		ia = ao
		ib = cr
		ct = h7
		ic = cs
		goto Q
	}
	ap = al
	aq = ao
	ar = cr
	as = h7
	at = cs
	goto i
cf:
	hy = dL
	goto cg
ci:
	hA = bk
	goto cj
ck:
	hB = bk
	goto cl
cm:
	D = s
	goto cn
co:
	if s < i {
		goto eu
	}
	hE = i
ev:
	hF = W
	dM = hD
ew:
	co = dM + A
	mV = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	cp = 10
	mW = int32(*(*int8)(unsafe.Add(a, uint32(co+1))))
	mX = int32(*(*int8)(unsafe.Add(a, uint32(co+2))))
	mY = int32(*(*int8)(unsafe.Add(a, uint32(co+3))))
	dN = (((mV+hF*cp)*cp+mW)*cp+mX)*cp + mY - 53328
	dO = dM + 4
	if hE&2147483644 != dO {
		hF = dN
		dM = dO
		goto ew
	}
	if D&3 == 0 {
		bl = dN
		Z = D
		goto P
	}
	hG = dN
	hH = dO
	goto cp
eu:
	hE = s
	goto ev
cq:
	hI = s
	goto cr
ct:
	hW = am
	dS = bl
	hX = Z
	goto cv
cy:
	ie = 9
	dV = A + ie
	ig = cv - ie
	ih = bm
ex:
	m7 = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	ii = Fn11781(m, ih, 10, m7-48)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	ij = 1
	ik = dV + ij
	il = ig - ij
	if il != 0 {
		dV = ik
		ig = il
		ih = ii
		goto ex
	}
	dW = ii
	dX = cv
	in = ik + bg
	goto cz
a:
	return float64(0)
cA:
	dY = in
	io = I - dX
	ip = dW
ey:
	m9 = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	iq = Fn11781(m, ip, 10, m9-48)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	ir = 1
	is = io - ir
	if is != 0 {
		dY = dY + ir
		io = is
		ip = iq
		goto ey
	}
	r = iq
	goto cB
cC:
	cw = bn
	goto cD
cE:
	cx = au
	goto t
f:
	jq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 8 <= jq {
		goto ez
	}
	jr = jq << 2
	nT = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(k))) = nT
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[38]))) = k
eA:
	if h == 0 {
		goto ar
	}
	js = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 8 <= js {
		goto eB
	}
	jt = js << 2
	nU = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(h))) = nU
	*(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[38]))) = h
ar:
	if e == 0 {
		goto as
	}
	ju = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 8 <= ju {
		goto eC
	}
	jv = ju << 2
	nV = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(e))) = nV
	*(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[38]))) = e
as:
	jw = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 8 <= jw {
		goto eD
	}
	jx = jw << 2
	nW = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(N))) = nW
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[38]))) = N
	goto t
w:
	f = eF
	o = n
	p = 1
	goto b
v:
	eE = eD & 2146435072
	if l == 0 {
		goto at
	}
	if 112197632 < uint32(eE) {
		goto at
	}
	jp = 1
	if I < E {
		goto eE
	}
	if uint32(eE) <= 57671680 {
		aW = r
		aX = e
		aY = ae
		aZ = k
		a0 = h
		goto d
	}
	f = ae
	o = n
	p = jp
	goto b
au:
	ac = 1
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n|nQ != 0 {
		goto eF
	}
	aF = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cH&1048575 != 0 {
		f = d
		o = aF
		p = ac
		goto b
	}
	if uint32(cH&2146435072) < 112197633 {
		f = d
		o = aF
		p = ac
		goto b
	}
	if d9 <= 1 {
		goto eG
	}
eH:
	ad = Fn11785(m, d, 1)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	jl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if eC == jl {
		goto eI
	}
	if eC <= jl {
		f = ad
		o = aF
		p = ac
		goto b
	}
	ae = ad
	eD = cH
	goto v
av:
	f = d
	o = n
	p = 0
	goto b
eJ:
	iW = 0
	ec = d + 20
	iX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ed = ec + iX<<2
	ee = ed - 4
	K = *(*int32)(unsafe.Add(a, uint32(ee)))
	nx = base.B2i32(uint32(K) < 65536)
	if uint32(K) < 65536 {
		goto eK
	}
	ef = iW
eL:
	if uint32(K) < 65536 {
		goto eM
	}
	ay = K
eN:
	ny = base.B2i32(uint32(ay) < 16777216)
	if uint32(ay) < 16777216 {
		goto eO
	}
	eg = ef
eP:
	if uint32(ay) < 16777216 {
		goto eQ
	}
	az = ay
eR:
	nz = base.B2i32(uint32(az) < 268435456)
	if uint32(az) < 268435456 {
		goto eS
	}
	eh = eg
eT:
	if uint32(az) < 268435456 {
		goto eU
	}
	aA = az
eV:
	nA = base.B2i32(uint32(aA) < 1073741824)
	if uint32(aA) < 1073741824 {
		goto eW
	}
	ei = eh
eX:
	if uint32(aA) < 1073741824 {
		goto eY
	}
	ej = aA
eZ:
	if uint32(ej) < 1073741824 {
		goto e0
	}
	iY = ei + 1
e1:
	if ej < 0 {
		goto e2
	}
	aa = iY
e3:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 32 - aa
	if uint32(aa) <= 10 {
		goto e4
	}
	if 2 <= iX {
		goto e5
	}
	cF = iW
	ek = ee
e6:
	el = aa - 11
	if el == 0 {
		goto e7
	}
	i2 = 43 - aa
	if uint32(ec) < uint32(ek) {
		goto e8
	}
	i3 = 0
e9:
	em = int32(int64(cF<<(uint(el)%32)) | int64(int32(uint32(i3)>>(uint(i2)%32))))
	en = int32(int64(K<<(uint(el)%32)) | int64(int32(uint32(cF)>>(uint(i2)%32))))
aw:
	lQ = base.F64_reinterpret_i64(base.I64_extend_i32_u(em) | base.I64_extend_i32_u(en|1072693248)<<32)
	i4 = 0
	eo = e + 20
	i5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ep = eo + i5<<2
	eq = ep - 4
	L = *(*int32)(unsafe.Add(a, uint32(eq)))
	nE = base.B2i32(uint32(L) < 65536)
	if uint32(L) < 65536 {
		goto fa
	}
	er = i4
fb:
	if uint32(L) < 65536 {
		goto fc
	}
	aB = L
fd:
	nF = base.B2i32(uint32(aB) < 16777216)
	if uint32(aB) < 16777216 {
		goto fe
	}
	es = er
ff:
	if uint32(aB) < 16777216 {
		goto fg
	}
	aC = aB
fh:
	nG = base.B2i32(uint32(aC) < 268435456)
	if uint32(aC) < 268435456 {
		goto fi
	}
	et = es
fj:
	if uint32(aC) < 268435456 {
		goto fk
	}
	aD = aC
fl:
	nH = base.B2i32(uint32(aD) < 1073741824)
	if uint32(aD) < 1073741824 {
		goto fm
	}
	eu = et
fn:
	if uint32(aD) < 1073741824 {
		goto fo
	}
	ev = aD
fp:
	if uint32(ev) < 1073741824 {
		goto fq
	}
	i6 = eu + 1
fr:
	if ev < 0 {
		goto fs
	}
	ab = i6
ft:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = 32 - ab
	if uint32(ab) <= 10 {
		goto fu
	}
	if 2 <= i5 {
		goto fv
	}
	cG = i4
	ew = eq
fw:
	ex = ab - 11
	if ex == 0 {
		goto fx
	}
	ja = 43 - ab
	if uint32(eo) < uint32(ew) {
		goto fy
	}
	jb = 0
fz:
	ey = int32(int64(cG<<(uint(ex)%32)) | int64(int32(uint32(jb)>>(uint(ja)%32))))
	ez = int32(int64(L<<(uint(ex)%32)) | int64(int32(uint32(cG)>>(uint(ja)%32))))
ax:
	lR = base.F64_reinterpret_i64(base.I64_extend_i32_u(ey) | base.I64_extend_i32_u(ez|1072693248)<<32)
	nL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	nM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eA = nL - nM + (d9-nN)<<5
	if 0 < eA {
		goto fA
	}
	mb = base.I64_reinterpret_f64(lR)
	mc = 32
	lS = lQ
	lT = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(mb)>>(uint(mc)%64)))-eA<<20)<<(uint(mc)%64) | mb&4294967295)
fB:
	lU = base.F64_div(lS, lT)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = lU
	if base.F64_le(lU, float64(2)) != 0 {
		goto fC
	}
	pp = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fP = base.F64_mul(pp, float64(0.5))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fP
	if n != 0 {
		goto fD
	}
	lV = base.F64_neg(fP)
fE:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lV
A:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = jd & 2146435072
	if aE == 2145386496 {
		goto fF
	}
	if l == 0 {
		goto ay
	}
	if 111149056 < uint32(aE) {
		goto ay
	}
	ps = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_le(ps, float64(2.147483647e+09)) != 0 {
		goto fG
	}
fH:
	mf = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fW = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(mf)>>(uint(fW)%64)))-aE+112197632)<<(uint(fW)%64) | mf&4294967295
	pu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	pv = *(*float64)(unsafe.Add(a, uint32(b)+16))
	lY = base.F64_add(pu, base.F64_mul(pv, base.F64_reinterpret_i64(base.I64_extend_i32_u(aE-54525952)<<(uint(fW)%64))))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lY
	if base.F64_eq(lY, float64(0)) != 0 {
		goto av
	}
	N = d
	goto f
U:
	if n == 0 {
		goto au
	}
	goto av
T:
	if base.B2i32(I < E)&base.B2i32(eb <= 0) != 0 {
		goto U
	}
	if 0 <= eb {
		goto eJ
	}
	goto au
cJ:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	nw = m.ExcPending
	if nw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
fI:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cy = Fn27977(m, int32(int64(int32(4)<<(uint(bo)%32))+int64(int32(20))))
	a = m.M
	if cy == 0 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = int32(1) << (uint(bo) % 32)
	bp = cy
	goto cF
cG:
	base.MemoryCopy(m, bp+12, r+12, iv)
	goto cH
cI:
	nf = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, _consts[39])) = nf
	bq = d0
	goto cK
cL:
	iw = aw
	goto cM
cN:
	iz = ax
	goto cO
cP:
	bs = d2
	cB = int32(1) << (uint(iA) % 32)
	bt = aw
	goto u
cQ:
	d5 = d3
	goto cR
cS:
	d6 = d5
	goto cT
cU:
	cC = d6
	goto cV
cW:
	cD = bq
	cE = av
	goto S
cX:
	Fn27978(m, av)
	a = m.M
	cD = d7
	cE = iD
	goto S
cY:
	nk = Fn11785(m, cE, iC)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	k = nk
	goto cZ
c0:
	nm = Fn11783(m, bp, cx)
	a = m.M
	nn = m.ExcPending
	if nn != 0 {
		goto a
	}
	d8 = nm
	goto c1
c2:
	no = Fn11785(m, d8, iG)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	h = no
	goto c3
c4:
	nq = Fn11785(m, cD, iH)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	e = nq
	goto c5
c7:
	if uint32(iK) < uint32(iL) {
		goto fJ
	}
	iM = 1
fK:
	eb = iM
	goto T
fJ:
	iM = -1
	goto fK
c8:
	if iO != 1048575 {
		goto V
	}
	iP = -1
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		ea = iP
		goto az
	}
	iR = J & 2146435072
	if 111149056 < uint32(iR) {
		ea = iP
		goto az
	}
	ea = int32(-1) << (uint(107-int32(uint32(iR)>>20)) % 32)
az:
	if iQ != ea {
		goto V
	}
	if base.B2i32(J == 2146435071)&base.B2i32(iQ == -1) != 0 {
		bR = r
		bS = e
		bT = d
		bU = k
		bV = h
		goto h
	}
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J&2146435072 - -1048576
	f = d
	o = iS
	p = 1
	goto b
c9:
	if bt&J == 0 {
		eF = d
		goto w
	}
	goto da
db:
	if l == 0 {
		fM = a8
		goto aA
	}
	iT = int32(uint32(J)>>20) & 2047
	if 106 < uint32(iT) {
		fM = a8
		goto aA
	}
	fM = base.F64_mul(a8, base.F64_reinterpret_i64(base.I64_extend_i32_u(1184890880-iT<<20)<<32))
aA:
	pl = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fM, pl)
	goto dc
eK:
	ef = 16
	goto eL
eM:
	ay = K << 16
	goto eN
eO:
	eg = ef | 8
	goto eP
eQ:
	az = ay << 8
	goto eR
eS:
	eh = eg | 4
	goto eT
eU:
	aA = az << 4
	goto eV
eW:
	ei = eh | 2
	goto eX
eY:
	ej = aA << 2
	goto eZ
e0:
	iY = 32
	goto e1
e2:
	aa = ei
	goto e3
e4:
	iZ = 11 - aa
	if uint32(ec) < uint32(ee) {
		goto fL
	}
	i0 = 0
fM:
	em = int32(int64(K<<(uint(aa+21)%32)) | int64(int32(uint32(i0)>>(uint(iZ)%32))))
	en = int32(uint32(K) >> (uint(iZ) % 32))
	goto aw
fL:
	nB = *(*int32)(unsafe.Add(a, uint32(ed-8)))
	i0 = nB
	goto fM
e5:
	i1 = ed - 8
	nC = *(*int32)(unsafe.Add(a, uint32(i1)))
	cF = nC
	ek = i1
	goto e6
e7:
	em = cF
	en = K
	goto aw
e8:
	nD = *(*int32)(unsafe.Add(a, uint32(ek-4)))
	i3 = nD
	goto e9
fa:
	er = 16
	goto fb
fc:
	aB = L << 16
	goto fd
fe:
	es = er | 8
	goto ff
fg:
	aC = aB << 8
	goto fh
fi:
	et = es | 4
	goto fj
fk:
	aD = aC << 4
	goto fl
fm:
	eu = et | 2
	goto fn
fo:
	ev = aD << 2
	goto fp
fq:
	i6 = 32
	goto fr
fs:
	ab = eu
	goto ft
fu:
	i7 = 11 - ab
	if uint32(eo) < uint32(eq) {
		goto fN
	}
	i8 = 0
fO:
	ey = int32(int64(L<<(uint(ab+21)%32)) | int64(int32(uint32(i8)>>(uint(i7)%32))))
	ez = int32(uint32(L) >> (uint(i7) % 32))
	goto ax
fN:
	nI = *(*int32)(unsafe.Add(a, uint32(ep-8)))
	i8 = nI
	goto fO
fv:
	i9 = ep - 8
	nJ = *(*int32)(unsafe.Add(a, uint32(i9)))
	cG = nJ
	ew = i9
	goto fw
fx:
	ey = cG
	ez = L
	goto ax
fy:
	nK = *(*int32)(unsafe.Add(a, uint32(ew-4)))
	jb = nK
	goto fz
fA:
	l9 = base.I64_reinterpret_f64(lQ)
	ma = 32
	lS = base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(l9)>>(uint(ma)%64)))+eA<<20)<<(uint(ma)%64) | l9&4294967295)
	lT = lR
	goto fB
aB:
	f = d
	o = 0
	p = 1
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4616189618054758400
	goto A
fC:
	if n != 0 {
		goto fP
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jc == 0 {
		goto fQ
	}
	if jc != 1 {
		goto B
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nP != 0 {
		goto B
	}
	if E <= I {
		aW = r
		aX = e
		aY = d
		aZ = k
		a0 = h
		goto d
	}
	goto aB
fP:
	md = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = md
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = md
	goto A
fR:
	pn = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_lt(pn, float64(1)) != 0 {
		goto fS
	}
	po = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fO = base.F64_mul(po, float64(0.5))
fT:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fO
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_neg(fO)
	goto A
fQ:
	nO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if nO&1048575 == 0 {
		goto fR
	}
	goto B
fS:
	fO = float64(0.5)
	goto fT
fD:
	lV = fP
	goto fE
aC:
	if base.B2i32(I != E)|base.B2i32(l != it)|base.B2i32(aE != eB&2146435072) != 0 {
		N = d
		goto f
	}
	l2 = *(*float64)(unsafe.Add(a, uint32(b)+24))
	fR = base.F64_sub(l2, base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(l2)))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fR
	jj = 0
	if base.B2i32(eB&1048575|n == jj)&base.B2i32(mi&4294967295 == 0) == jj {
		goto fU
	}
	if base.F64_lt(fR, float64(0.24999995)) != 0 {
		goto aB
	}
	N = d
	goto f
fF:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jd - 55574528
	pq = *(*float64)(unsafe.Add(a, uint32(b)+8))
	pr = *(*float64)(unsafe.Add(a, uint32(b)+16))
	lW = base.F64_add(pq, base.F64_mul(pr, float64(2.2158278651204453e+276)))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lW
	me = base.I64_reinterpret_f64(lW)
	je = base.I32_wrap_i64(int64(uint64(me) >> 32))
	if !(2090860544 <= uint32(je&2145386496)) {
		jf = je + 55574528
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = jf
		eB = jf
		mi = me
		goto aC
	}
	if pD == 9218868437227405311 {
		bR = r
		bS = e
		bT = d
		bU = k
		bV = h
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9218868437227405311
	N = d
	goto f
ay:
	pw = *(*float64)(unsafe.Add(a, uint32(b)+8))
	px = *(*float64)(unsafe.Add(a, uint32(b)+16))
	mg = 32
	lZ = base.F64_add(pw, base.F64_mul(px, base.F64_reinterpret_i64(base.I64_extend_i32_u(aE-54525952)<<(uint(mg)%64))))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = lZ
	mh = base.I64_reinterpret_f64(lZ)
	eB = base.I32_wrap_i64(int64(uint64(mh) >> (uint(mg) % 64)))
	mi = mh
	goto aC
fG:
	jg = 1
	pt = *(*float64)(unsafe.Add(a, uint32(b)+24))
	jh = base.I32_trunc_sat_f64_u(pt)
	if uint32(jh) <= uint32(jg) {
		goto fV
	}
	ji = jh
fW:
	fQ = base.F64_convert_i32_u(ji)
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = fQ
	if n != 0 {
		goto fX
	}
	lX = base.F64_neg(fQ)
fY:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = lX
	goto fH
fV:
	ji = jg
	goto fW
fX:
	lX = fQ
	goto fY
fZ:
	py = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if base.F64_gt(py, float64(0.5000001)) != 0 {
		f = d
		o = n
		p = jk
		goto b
	}
	N = d
	goto f
fU:
	jk = 1
	if base.F64_lt(fR, float64(0.4999999)) == 0 {
		goto fZ
	}
	f = d
	o = n
	p = jk
	goto b
eF:
	f = d
	o = n
	p = ac
	goto b
eG:
	nR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if nR == 0 {
		f = d
		o = aF
		p = ac
		goto b
	}
	goto eH
eI:
	bv = eC<<2 + 16
f0:
	jm = *(*int32)(unsafe.Add(a, uint32(bv+ad)))
	jn = *(*int32)(unsafe.Add(a, uint32(bv+e)))
	if jm != jn {
		goto f1
	}
	jo = 4
	if 24 < bv+jo {
		bv = bv - jo
		goto f0
	}
	f = ad
	o = aF
	p = ac
	goto b
f1:
	if uint32(jn) <= uint32(jm) {
		ae = ad
		eD = cH
		goto v
	}
	f = ad
	o = aF
	p = ac
	goto b
at:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eE - 1
	if I < E {
		N = ae
		goto f
	}
	eF = ae
	goto w
eE:
	f = ae
	o = n
	p = jp
	goto b
ez:
	Fn27978(m, k)
	a = m.M
	goto eA
eB:
	Fn27978(m, h)
	a = m.M
	goto ar
eC:
	Fn27978(m, e)
	a = m.M
	goto as
eD:
	Fn27978(m, N)
	a = m.M
	goto t
dd:
	Fn27978(m, k)
	a = m.M
	goto de
df:
	Fn27978(m, h)
	a = m.M
	goto X
dg:
	Fn27978(m, e)
	a = m.M
	goto Y
dh:
	Fn27978(m, r)
	a = m.M
	goto Z
di:
	Fn27978(m, f)
	a = m.M
	goto dj
dp:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	Fn11865(m, 1, 8397407, 0)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	eG = *(*int32)(unsafe.Add(a, _consts[39]))
	if eG != 0 {
		goto f3
	}
	eH = Fn27977(m, 28)
	a = m.M
	if eH == 0 {
		goto f2
	}
	*(*int64)(unsafe.Add(a, uint32(eH)+4)) = 8589934593
	cI = eH
	jJ = 0
f4:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(cI)+20)) = eI
	*(*int64)(unsafe.Add(a, uint32(cI)+12)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 57671680
	cJ = cI
	jN = 0
	cK = jJ
	jO = -1075
	cL = eI
	goto dn
f3:
	jI = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, _consts[39])) = jI
	cI = eG
	jJ = jI
	goto f4
dl:
	eJ = jK
	goto dm
do:
	n9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, _consts[39])) = n9
	aG = cK
	goto dq
dr:
	oa = Fn11783(m, aG, bw-1)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	cM = cJ
	aH = oa
	goto ab
ds:
	eN = jP
	goto dt
du:
	aI = by << 16
	goto dv
dw:
	eO = eN | 8
	goto dx
dy:
	aJ = aI << 8
	goto dz
dA:
	eP = eO | 4
	goto dB
dC:
	aK = aJ << 4
	goto dD
dE:
	eQ = eP | 2
	goto dF
dG:
	eR = aK << 2
	goto dH
dI:
	jQ = 1073741824
	goto dJ
dK:
	jR = eQ
	goto dL
dM:
	jT = bx
	goto dN
dO:
	oj = Fn11785(m, cM, jU)
	a = m.M
	ok = m.ExcPending
	if ok != 0 {
		goto a
	}
	t = oj
	goto dP
dQ:
	ol = Fn11785(m, aH, eS-eM)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	g = ol
	goto dR
dT:
	op = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bB = op
	aL = bz
	goto ac
dU:
	bA = bz
	goto ad
dW:
	bC = bB<<2 + 16
f5:
	j7 = *(*int32)(unsafe.Add(a, uint32(t+bC)))
	j8 = *(*int32)(unsafe.Add(a, uint32(g+bC)))
	if j7 != j8 {
		goto f6
	}
	j9 = 4
	if 24 < bC+j9 {
		bC = bC - j9
		goto f5
	}
	goto ae
f6:
	if uint32(j8) <= uint32(j7) {
		goto ae
	}
	aM = cO
	goto j
dZ:
	C = Fn11781(m, t, 10, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	mr = 0
	kg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kg < cR {
		bH = 0
		goto l
	}
	kh = 1
	bD = cR - kh
	ki = bD << 2
	kj = C + ki
	e3 = 20
	kk = *(*int32)(unsafe.Add(a, uint32(kj+e3)))
	e4 = g + e3
	e5 = e4 + ki
	ou = *(*int32)(unsafe.Add(a, uint32(e5)))
	kl = ou + kh
	cS = base.I32_div_u_s(kk, kl)
	km = C + e3
	if uint32(kk) < uint32(kl) {
		bF = kg
		aN = bD
		goto aD
	}
	cT = km
	e6 = e4
	ms = mr
	mt = mr
f7:
	pI = int64(*(*uint32)(unsafe.Add(a, uint32(cT))))
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(e6))))
	mu = pJ*base.I64_extend_i32_u(cS) + mt
	mv = pI - (ms + mu&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cT))) = uint32(mv)
	kn = 4
	mw = 32
	ko = e6 + kn
	if uint32(ko) <= uint32(e5) {
		cT = cT + kn
		e6 = ko
		ms = int64(uint64(mv)>>(uint(mw)%64)) & 1
		mt = int64(uint64(mu) >> (uint(mw) % 64))
		goto f7
	}
	ov = *(*int32)(unsafe.Add(a, uint32(kj+20)))
	if ov != 0 {
		goto f8
	}
	if cR < 3 {
		goto f9
	}
	e7 = bD
	e8 = cR<<2 + 16
ga:
	ox = *(*int32)(unsafe.Add(a, uint32(C+e8-4)))
	if ox != 0 {
		bE = e7
		goto aE
	}
	kp = e7 - 1
	kq = e8 - 4
	if 24 < kq {
		e7 = kp
		e8 = kq
		goto ga
	}
	bE = kp
aE:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bE
	bF = bE
	aN = bE
aD:
	kr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kr == bF {
		goto gb
	}
	if bF < kr {
		bH = cS
		goto l
	}
aF:
	cU = km
	mx = 0
	e9 = e4
gc:
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(cU))))
	pL = int64(*(*uint32)(unsafe.Add(a, uint32(e9))))
	my = pK - (mx + pL)
	*(*uint32)(unsafe.Add(a, uint32(cU))) = uint32(my)
	kv = 4
	kw = e9 + kv
	if uint32(kw) <= uint32(e5) {
		cU = cU + kv
		mx = int64(uint64(my)>>32) & 1
		e9 = kw
		goto gc
	}
	kx = cS + 1
	ky = aN << 2
	oy = *(*int32)(unsafe.Add(a, uint32(C+ky+20)))
	if oy != 0 {
		bH = kx
		goto l
	}
	if aN < 2 {
		fc = aN
		goto aG
	}
	fa = ky + 20
	fb = aN
gd:
	oz = *(*int32)(unsafe.Add(a, uint32(C+fa-4)))
	if oz != 0 {
		fc = fb
		goto aG
	}
	kz = fb - 1
	kA = fa - 4
	if 24 < kA {
		fa = kA
		fb = kz
		goto gd
	}
	fc = kz
aG:
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fc
	bH = kx
l:
	fd = C
	fe = bH
	goto d0
f8:
	ow = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bF = ow
	aN = bD
	goto aD
f9:
	bE = bD
	goto aE
gb:
	bG = bF<<2 + 16
ge:
	ks = *(*int32)(unsafe.Add(a, uint32(C+bG)))
	kt = *(*int32)(unsafe.Add(a, uint32(g+bG)))
	if ks != kt {
		goto gf
	}
	ku = 4
	if 24 < bG+ku {
		bG = bG - ku
		goto ge
	}
	goto aF
gf:
	if uint32(kt) <= uint32(ks) {
		goto aF
	}
	bH = cS
	goto l
x:
	if c4 == 0 {
		bQ = c5
		goto ah
	}
	X = c4
	aV = c5
	goto k
aH:
	if fr < E {
		goto gg
	}
	aU = fp
	ln = fq
gh:
	if 0 < ln {
		c4 = aU
		c5 = -1
		goto x
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aU)+20))
	if oU == 0 {
		goto gi
	}
gj:
	X = aU
	aV = -1
	goto k
d1:
	fp = fd
	fq = fe
	fr = 0
	goto aH
gk:
	fp = w
	fq = aQ
	fr = s
	goto aH
ag:
	w = Fn11781(m, aO, 10, 0)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	mz = 0
	kD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kD < cW {
		aQ = 0
		goto m
	}
	kE = 1
	bI = cW - kE
	kF = bI << 2
	kG = w + kF
	ff = 20
	kH = *(*int32)(unsafe.Add(a, uint32(kG+ff)))
	fg = g + ff
	fh = fg + kF
	oE = *(*int32)(unsafe.Add(a, uint32(fh)))
	kI = oE + kE
	cX = base.I32_div_u_s(kH, kI)
	kJ = w + ff
	if uint32(kH) < uint32(kI) {
		bK = kD
		aP = bI
		goto aI
	}
	cY = kJ
	fi = fg
	mA = mz
	mB = mz
gl:
	pM = int64(*(*uint32)(unsafe.Add(a, uint32(cY))))
	pN = int64(*(*uint32)(unsafe.Add(a, uint32(fi))))
	mC = pN*base.I64_extend_i32_u(cX) + mB
	mD = pM - (mA + mC&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(cY))) = uint32(mD)
	kK = 4
	mE = 32
	kL = fi + kK
	if uint32(kL) <= uint32(fh) {
		cY = cY + kK
		fi = kL
		mA = int64(uint64(mD)>>(uint(mE)%64)) & 1
		mB = int64(uint64(mC) >> (uint(mE) % 64))
		goto gl
	}
	oF = *(*int32)(unsafe.Add(a, uint32(kG+20)))
	if oF != 0 {
		goto gm
	}
	if cW < 3 {
		goto gn
	}
	fj = bI
	fk = cW<<2 + 16
gp:
	oH = *(*int32)(unsafe.Add(a, uint32(w+fk-4)))
	if oH != 0 {
		bJ = fj
		goto aJ
	}
	kM = fj - 1
	kN = fk - 4
	if 24 < kN {
		fj = kM
		fk = kN
		goto gp
	}
	bJ = kM
aJ:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bJ
	bK = bJ
	aP = bJ
aI:
	kO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if kO == bK {
		goto gq
	}
	if bK < kO {
		aQ = cX
		goto m
	}
aK:
	cZ = kJ
	mF = 0
	fl = fg
gr:
	pO = int64(*(*uint32)(unsafe.Add(a, uint32(cZ))))
	pP = int64(*(*uint32)(unsafe.Add(a, uint32(fl))))
	mG = pO - (mF + pP)
	*(*uint32)(unsafe.Add(a, uint32(cZ))) = uint32(mG)
	kS = 4
	kT = fl + kS
	if uint32(kT) <= uint32(fh) {
		cZ = cZ + kS
		mF = int64(uint64(mG)>>32) & 1
		fl = kT
		goto gr
	}
	kU = cX + 1
	kV = aP << 2
	oI = *(*int32)(unsafe.Add(a, uint32(w+kV+20)))
	if oI != 0 {
		aQ = kU
		goto m
	}
	if aP < 2 {
		fo = aP
		goto aL
	}
	fm = kV + 20
	fn = aP
gs:
	oJ = *(*int32)(unsafe.Add(a, uint32(w+fm-4)))
	if oJ != 0 {
		fo = fn
		goto aL
	}
	kW = fn - 1
	kX = fm - 4
	if 24 < kX {
		fm = kX
		fn = kW
		goto gs
	}
	fo = kW
aL:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = fo
	aQ = kU
m:
	kY = cV + 1
	if s != kY {
		aO = w
		kB = aQ
		cV = kY
		goto d2
	}
	goto gk
gm:
	oG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bK = oG
	aP = bI
	goto aI
gn:
	bJ = bI
	goto aJ
gq:
	bL = bK<<2 + 16
gt:
	kP = *(*int32)(unsafe.Add(a, uint32(w+bL)))
	kQ = *(*int32)(unsafe.Add(a, uint32(g+bL)))
	if kP != kQ {
		goto gu
	}
	kR = 4
	if 24 < bL+kR {
		bL = bL - kR
		goto gt
	}
	goto aK
gu:
	if uint32(kQ) <= uint32(kP) {
		goto aK
	}
	aQ = cX
	goto m
gg:
	aR = fp
	kZ = fq
	fs = A + am
	ft = fr
gv:
	oK = int32(*(*int8)(unsafe.Add(a, uint32(fs))))
	k0 = oK - kZ - 48
	if k0 != 0 {
		c4 = aR
		c5 = k0
		goto x
	}
	oL = *(*int32)(unsafe.Add(a, uint32(aR)+20))
	if oL != 0 {
		goto aM
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	if oM != 1 {
		goto aM
	}
	X = aR
	aV = base.B2i32(ft+1 < E)
	goto k
gw:
	aU = x
	ln = aT
	goto gh
aM:
	x = Fn11781(m, aR, 10, 0)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	mH = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if k1 < c0 {
		aT = 0
		goto n
	}
	k2 = 1
	bM = c0 - k2
	k3 = bM << 2
	k4 = x + k3
	fu = 20
	k5 = *(*int32)(unsafe.Add(a, uint32(k4+fu)))
	fv = g + fu
	fw = fv + k3
	oO = *(*int32)(unsafe.Add(a, uint32(fw)))
	k6 = oO + k2
	c1 = base.I32_div_u_s(k5, k6)
	k7 = x + fu
	if uint32(k5) < uint32(k6) {
		bO = k1
		aS = bM
		goto aN
	}
	c2 = k7
	fx = fv
	mI = mH
	mJ = mH
gx:
	pQ = int64(*(*uint32)(unsafe.Add(a, uint32(c2))))
	pR = int64(*(*uint32)(unsafe.Add(a, uint32(fx))))
	mK = pR*base.I64_extend_i32_u(c1) + mJ
	mL = pQ - (mI + mK&4294967295)
	*(*uint32)(unsafe.Add(a, uint32(c2))) = uint32(mL)
	k8 = 4
	mM = 32
	k9 = fx + k8
	if uint32(k9) <= uint32(fw) {
		c2 = c2 + k8
		fx = k9
		mI = int64(uint64(mL)>>(uint(mM)%64)) & 1
		mJ = int64(uint64(mK) >> (uint(mM) % 64))
		goto gx
	}
	oP = *(*int32)(unsafe.Add(a, uint32(k4+20)))
	if oP != 0 {
		goto gy
	}
	if c0 < 3 {
		goto gz
	}
	fy = bM
	fz = c0<<2 + 16
gA:
	oR = *(*int32)(unsafe.Add(a, uint32(x+fz-4)))
	if oR != 0 {
		bN = fy
		goto aO
	}
	la = fy - 1
	lb = fz - 4
	if 24 < lb {
		fy = la
		fz = lb
		goto gA
	}
	bN = la
aO:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bN
	bO = bN
	aS = bN
aN:
	lc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if lc == bO {
		goto gB
	}
	if bO < lc {
		aT = c1
		goto n
	}
aP:
	c3 = k7
	mN = 0
	fA = fv
gC:
	pS = int64(*(*uint32)(unsafe.Add(a, uint32(c3))))
	pT = int64(*(*uint32)(unsafe.Add(a, uint32(fA))))
	mO = pS - (mN + pT)
	*(*uint32)(unsafe.Add(a, uint32(c3))) = uint32(mO)
	lg = 4
	lh = fA + lg
	if uint32(lh) <= uint32(fw) {
		c3 = c3 + lg
		mN = int64(uint64(mO)>>32) & 1
		fA = lh
		goto gC
	}
	li = c1 + 1
	lj = aS << 2
	oS = *(*int32)(unsafe.Add(a, uint32(x+lj+20)))
	if oS != 0 {
		aT = li
		goto n
	}
	if aS < 2 {
		fD = aS
		goto aQ
	}
	fB = lj + 20
	fC = aS
gD:
	oT = *(*int32)(unsafe.Add(a, uint32(x+fB-4)))
	if oT != 0 {
		fD = fC
		goto aQ
	}
	lk = fC - 1
	ll = fB - 4
	if 24 < ll {
		fB = ll
		fC = lk
		goto gD
	}
	fD = lk
aQ:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = fD
	aT = li
n:
	lm = ft + 1
	if E != lm {
		aR = x
		kZ = aT
		fs = fs + 1
		ft = lm
		goto gv
	}
	goto gw
gy:
	oQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bO = oQ
	aS = bM
	goto aN
gz:
	bN = bM
	goto aO
gB:
	bP = bO<<2 + 16
gE:
	ld = *(*int32)(unsafe.Add(a, uint32(x+bP)))
	le = *(*int32)(unsafe.Add(a, uint32(g+bP)))
	if ld != le {
		goto gF
	}
	lf = 4
	if 24 < bP+lf {
		bP = bP - lf
		goto gE
	}
	goto aP
gF:
	if uint32(le) <= uint32(ld) {
		goto aP
	}
	aT = c1
	goto n
gi:
	oV = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if oV < 2 {
		X = aU
		aV = 0
		goto k
	}
	goto gj
d3:
	Fn27978(m, X)
	a = m.M
	bQ = aV
	goto ah
d4:
	Fn27978(m, g)
	a = m.M
	goto d5
d6:
	if bQ <= 0 {
		c7 = l4
		goto al
	}
	oY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = oY
	goto e
d7:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cL == 0 {
		af = ls
		goto e
	}
	fE = ls
	goto aj
d8:
	if cL != 0 {
		af = O
		goto e
	}
	goto ea
d9:
	if -30 <= c6 {
		goto gG
	}
	if int32(uint32(O)>>(uint(-31-c6)%32))&1 == 0 {
		af = O
		goto e
	}
	goto ai
gG:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lt = 1
	if int32(uint32(oZ)>>(uint(lt-c6)%32))&lt == 0 {
		af = O
		goto e
	}
	goto ai
ec:
	Fn27978(m, a4)
	a = m.M
	goto an
ed:
	Fn27978(m, a5)
	a = m.M
	goto ao
ee:
	Fn27978(m, a2)
	a = m.M
	goto ap
ef:
	Fn27978(m, a1)
	a = m.M
	goto eg
eh:
	Fn27978(m, a3)
	a = m.M
	P = bY
	F = bW
	G = bX
	Q = bZ
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	goto aX
aY:
	l6 = base.F64_neg(l5)
	goto aZ
}
func Fn13048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d1, hI, e, d2, am, d3, bK, d4, bL, bM, d5, hJ, d6, a9, bN, d7 int32
	var bO, bP, d8, hK, d9, ba, bQ, ea, bR, bS, eb, hL, ec, bb, hM, ed int32
	var hN, f, hO, hP, hQ, hR, hS, hT, ee, g, hU, bT, ef, bU, bV, eg int32
	var hV, eh, bc, ei, ej, hW, hX, ek, el, hY, em, hZ, h0, en, h1, h2 int32
	var h3, bW, h4, eo, h5, h6, h7, h8, h9, ia, ib, ic, aK, id, ie, ad int32
	var ig, ep, ih, bX, eq, er, ii, an, es, ij, aL, ik, et, ao, bd, eu int32
	var ev, il, ew, im, ex, ey, in, io, bY, bZ, ez, eA, ip, iq, ir, is int32
	var h, b0, it, j, ap, eB, l, eC, eD, b1, P, eE, ae, aq, eF, ar int32
	var eG, eH, eI, iu, eJ, iv, y, iw, b2, eK, eL, ix, aM, iy, iz, z int32
	var iA, b3, eM, eN, iB, d, v, b4, iC, c, iD, iE, k, b5, be, b6 int32
	var iF, eO, eP, iG, aN, iH, eQ, aO, iI, eR, b7, iJ, iK, b8, iL, iM int32
	var b9, eS, eT, iN, ca, cb, eU, iO, eV, eW, eX, iP, iQ, eY, iR, w int32
	var eZ, e0, cc, iS, cd, iT, e1, aP, iU, e2, ce, iV, iW, cf, iX, iY int32
	var iZ, as, cg, e3, e4, e5, i0, i1, e6, i2, i3, i4, e7, aQ, i5, e8 int32
	var ch, i6, i7, ci, i8, i9, ja, cj, e9, U, fa, fb, jb, fc, jc, fd int32
	var jd, ck, fe, ff, aR, cl, fg, fh, cm, cn, fi, fj, co, fk, bf, cp int32
	var je, jf, jg, cq, jh, fl, ji, jj, jk, jl, jm, fm, Q, fn, aS, jn int32
	var fo, cr, jo, jp, cs, jq, jr, js, ct, cu, fp, fq, fr, jt, cv, cw int32
	var fs, ft, ju, jv, jw, jx, bg, fu, fv, bh, o, A, bi, jy, jz, fw int32
	var cx, jA, jB, cy, jC, jD, jE, at, cz, fx, fy, fz, jF, fA, jG, jH int32
	var fB, cA, jI, jJ, cB, jK, jL, jM, cC, cD, fC, fD, fE, jN, fF, fG int32
	var cE, cF, fH, fI, jO, fJ, fK, cG, bj, jP, fL, jQ, jR, fM, fN, cH int32
	var cI, jS, jT, jU, bk, jV, fO, V, fP, aT, jW, fQ, cJ, jX, jY, cK int32
	var jZ, j0, j1, cL, cM, fR, fS, fT, j2, cN, cO, fU, fV, j3, j4, j5 int32
	var fW, af, j6, j7, fX, j8, j9, fY, fZ, f0, f1, ka, f2, f3, f4, au int32
	var av, bl, f5, kb, kc, kd, ke, B, kf, kg, f6, kh, ki, f7, kj, b int32
	var kk, f8, f9, ga, kl, gb, km, aU, kn, gc, ko, gd, bm, W, C, r int32
	var X, bn, Y, x, aV, kp, ge, i, kq, gf, ag, kr, cP, cQ, cR, ks int32
	var gg, aW, kt, gh, cS, ku, kv, cT, kw, kx, aw, gi, gj, bo, cU, cV int32
	var bp, cW, ky, kz, gk, aX, kA, gl, cX, kB, kC, cY, kD, kE, aY, gm int32
	var bq, gn, Z, br, cZ, ah, gp, gq, kF, gr, aZ, kG, gs, c0, kH, kI int32
	var c1, kJ, kK, ax, c2, gt, gu, gv, kL, gw, a0, kM, gx, c3, kN, kO int32
	var c4, kP, kQ, ay, gy, gz, bs, gA, c5, bt, c6, kR, kS, gB, a1, kT int32
	var gC, c7, kU, kV, c8, kW, kX, az, gD, gE, bu, gF, c9, da, gG, a2 int32
	var kY, gH, db, kZ, k0, dc, k1, k2, aA, gI, gJ, dd, gK, k3, de, df int32
	var gL, p, s, t, u, q, gM, gN, k4, a3, gO, gP, dg, k5, gQ, gR int32
	var aa, ai, bv, k6, gS, k7, k8, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, k9, la, dt, lb, lc, gT, ld, le, lf, aB, aj, aC, bw int32
	var lg, gU, bx, gV, ak, du, gW, gX, lh, li, gY, dv, gZ, g0, g1, g2 int32
	var g3, lj, by, bz, a4, g4, dw, lk, ll, g5, lm, ln, aD, lo, g6, dx int32
	var dy, dz, dA, g7, bA, g8, g9, lp, dB, ha, hb, lq, hc, lr, hd, ls int32
	var lt, dC, he, lu, hf, hg, hh, hi, lv, lw, hj, bB, bC, hk, lx, ly int32
	var hl, lz, lA, lB, hm, D, E, F, G, H, I, J, K, L, N, O int32
	var lC, dD, lD, lE, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, al, aE int32
	var aF, a5, aG, R, aH, aI, hn, lF, lG, lH, ho, dO, lI, lJ, lK, lL int32
	var lM, lN, lO, lP, lQ, dP, lR, ab, aJ, ac, n, S, hp, a6, lS, dQ int32
	var hq, dR, dS, hr, lT, hs, bD, ht, lU, lV, T, lW, dT, hu, dU, dV int32
	var hv, lX, hw, bE, lY, dW, hx, dX, dY, hy, lZ, hz, bF, l4, l5, l6 int32
	var hA, bG, hB, l7, l8, hC, hD, l9, hE, ma, mb, a7, a8 int32
	var hF, dZ, d0, bH, bI, bJ, hG, hH, mc, md, me int64
	_, _, _ = hW, lU, l7
	d1 = 0
	hI = m.G0
	e = hI - 48
	m.G0 = e
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if d2 != 0 {
		goto ag
	}
ah:
	hN = *(*int32)(unsafe.Add(a, _consts[43]))
	f = m.T0[hN].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	if f == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	hF = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hF
	*(*int64)(unsafe.Add(a, uint32(f))) = hF
	ee = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ee != 0 {
		goto aj
	}
ak:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ej
	hW = Fn12938(m, e+44, ej, l2)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	ek = 8826753
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = el
	Fn12946(m, l0, l2, 3036, 2, el, ek, 0, 9340861, e+16)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if em == 0 {
		ab = l0
		aJ = l1
		ac = l2
		n = e
		S = f
		goto j
	}
	hZ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[hZ].(func(*base.Module, int32))(m, em)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
j:
	hp = *(*int32)(unsafe.Add(a, uint32(ac)+44))
	if hp == 0 {
		goto I
	}
	a6 = hp
al:
	lS = *(*int32)(unsafe.Add(a, uint32(a6)+36))
	if lS == 0 {
		goto am
	}
an:
	ht = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	if ht != 0 {
		a6 = ht
		goto al
	}
I:
	T = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if T == 0 {
		a7 = n
		a8 = S
		goto l
	}
	lW = *(*int32)(unsafe.Add(a, uint32(T)+36))
	if lW == 0 {
		bG = T
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	hu = 8656946
	if dT == hu {
		goto ao
	}
	if dT == 0 {
		goto ap
	}
	dU = dT
	dV = hu
aq:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if hv != lX {
		goto ar
	}
	hw = 1
	if hv != 0 {
		dU = dU + hw
		dV = dV + hw
		goto aq
	}
	bE = 1
q:
	if bE == 0 {
		bG = T
		goto p
	}
	lY = *(*int32)(unsafe.Add(a, uint32(T)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	hx = 9001877
	if dW == hx {
		goto as
	}
	if dW == 0 {
		goto at
	}
	dX = dW
	dY = hx
au:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	if hy != lZ {
		goto av
	}
	hz = 1
	if hy != 0 {
		dX = dX + hz
		dY = dY + hz
		goto au
	}
	bF = 1
r:
	if bF == 0 {
		bG = T
		goto p
	}
	l4 = Fn12952(m, ab, T, 1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	Fn13035(m, aJ, l4)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if hA == 0 {
		a7 = n
		a8 = S
		goto l
	}
	bG = hA
p:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = hB
	l7 = Fn12938(m, n+44, hB, ac)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	hC = 9246627
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(n)+44))
	*(*int32)(unsafe.Add(a, uint32(n))) = hD
	Fn12946(m, ab, bG, 3033, 2, hD, hC, 0, 9339512, n)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if hE == 0 {
		a7 = n
		a8 = S
		goto l
	}
	ma = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ma].(func(*base.Module, int32))(m, hE)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	a7 = n
	a8 = S
l:
	m.G0 = a7 + 48
	return a8
ag:
	am = d2
aw:
	d3 = *(*int32)(unsafe.Add(a, uint32(am)+36))
	if d3 == 0 {
		goto ax
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	ea = 9001877
	if bQ == ea {
		goto ay
	}
	if bQ == 0 {
		goto az
	}
	bR = bQ
	bS = ea
aA:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if eb != hL {
		goto aB
	}
	ec = 1
	if eb != 0 {
		bR = bR + ec
		bS = bS + ec
		goto aA
	}
	bb = 1
s:
	if bb == 0 {
		goto t
	}
aC:
	Fn12953(m, l0, am)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
t:
	ed = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if ed != 0 {
		am = ed
		goto aw
	}
	goto ah
ax:
	bK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d4 = 8893217
	if bK == d4 {
		goto aD
	}
	if bK == 0 {
		goto aE
	}
	bL = bK
	bM = d4
aF:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if d5 != hJ {
		goto aG
	}
	d6 = 1
	if d5 != 0 {
		bL = bL + d6
		bM = bM + d6
		goto aF
	}
	a9 = 1
u:
	if a9 != 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(am)+8))
	d7 = 8737643
	if bN == d7 {
		goto aH
	}
	if bN == 0 {
		goto aI
	}
	bO = bN
	bP = d7
aJ:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if d8 != hK {
		goto aK
	}
	d9 = 1
	if d8 != 0 {
		bO = bO + d9
		bP = bP + d9
		goto aJ
	}
	ba = 1
v:
	if ba == 0 {
		goto aC
	}
	goto t
aD:
	a9 = 1
	goto u
aE:
	a9 = 0
	goto u
aG:
	a9 = 0
	goto u
aH:
	ba = 1
	goto v
aI:
	ba = 0
	goto v
aK:
	ba = 0
	goto v
ay:
	bb = 1
	goto s
az:
	bb = 0
	goto s
aB:
	bb = 0
	goto s
a:
	return 0
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = hP + 1
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, hQ, hR, hS, 16, 0)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	a7 = e
	a8 = f
	goto l
aL:
	en = Fn12456(m, g)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if en == 0 {
		goto aM
	}
	bW = en
aN:
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	eo = Fn12158(m, h4, bW, -1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[h6].(func(*base.Module, int32))(m, bW)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if eo == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eo
	ie = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ad = Fn12478(m, ie)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if ad != 0 {
		goto aP
	}
	h = d1
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	it = m.G0
	j = it - 16
	m.G0 = j
	if l3 != 0 {
		goto aR
	}
	ap = 2
aS:
	eB = 0
	l = j + 12
	if l == eB {
		al = l0
		aE = l1
		aF = l2
		a5 = g
		aG = e
		R = f
		aH = h
		aI = j
		goto m
	}
	if b0 == 0 {
		goto aT
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if eC == 0 {
		goto aU
	}
	eD = 1
	b1 = ap | 512
	P = eB
	eE = eC
	ae = b0
	aq = d1
	eF = eD
aV:
	ar = 0
	eG = eE
aW:
	eH = eG & 255
	if eH != 0 {
		goto aX
	}
	eJ = 0
	iv = *(*int32)(unsafe.Add(a, _consts[43]))
	y = m.T0[iv].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	if y == 0 {
		goto aY
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = dZ
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = dZ
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = dZ
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	if h != 0 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = h
	d = y
	v = eJ
	b4 = ar + ae
a1:
	iC = *(*int32)(unsafe.Add(a, _consts[43]))
	c = m.T0[iC].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if c == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bH
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bH
	*(*int64)(unsafe.Add(a, uint32(c))) = bH
	if P != 0 {
		goto a3
	}
	k = c
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&6 != 0 {
		goto a5
	}
	w = b5
a6:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch eZ - 9 {
	case 0, 1, 4, 23:
		goto a7
	default:
	case 37:
		goto a8
	case 38:
		goto a9
	}
	if ap&eD != 0 {
		cc = b1
		goto w
	}
	cd = eZ
ba:
	switch cd&255 - 46 {
	case 0:
		goto bb
	case 1:
		goto bc
	default:
		bf = w
		cp = cd
	}
J:
	switch cp&255 - 47 {
	case 0:
		goto bd
	default:
	case 17:
		goto be
	}
k:
	Fn12727(m, d)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jw != 0 {
		af = k
		goto g
	}
	jx = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = jx
bf:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	switch fu - 9 {
	case 0, 1, 4, 23:
		goto bg
	default:
		cH = fu
	case 38:
		goto bh
	}
K:
	if cH&255 == 0 {
		goto n
	}
c:
	fW = 1
bi:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fW
	af = k
g:
	bI = -1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	*(*int64)(unsafe.Add(a, uint32(d))) = bI
	dh = l0
	di = l1
	dj = l2
	dk = af
	dl = d
	dm = g
	dn = e
	do = f
	dp = h
	dq = v
	dr = l
	ds = j
L:
	k9 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[k9].(func(*base.Module, int32))(m, dl)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	D = dh
	E = di
	F = dj
	G = dk
	H = dm
	I = dn
	J = do
	K = dp
	L = dq
	N = dr
	O = ds
f:
	if G != 0 {
		goto bj
	}
bk:
	dD = 0
	if L == dD {
		dE = D
		dF = E
		dG = F
		dH = dD
		dI = H
		dJ = I
		dK = J
		dL = K
		dM = N
		dN = O
		goto M
	}
	lD = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lD].(func(*base.Module, int32))(m, L)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	dE = D
	dF = E
	dG = F
	dH = dD
	dI = H
	dJ = I
	dK = J
	dL = K
	dM = N
	dN = O
M:
	*(*int32)(unsafe.Add(a, uint32(dM))) = dH
	al = dE
	aE = dF
	aF = dG
	a5 = dI
	aG = dJ
	R = dK
	aH = dL
	aI = dN
m:
	hn = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	m.G0 = aI + 16
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = hn
	if aH != 0 {
		goto bl
	}
	ho = hn
bm:
	if ho != 0 {
		ab = al
		aJ = aE
		ac = aF
		n = aG
		S = R
		goto j
	}
	dO = 0
	lI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn12955(m, al, 3037, dO, a5, 8922498, lI, dO, dO)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	ab = al
	aJ = aE
	ac = aF
	n = aG
	S = R
	goto j
aj:
	g = ee
bn:
	hU = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if hU == 0 {
		goto bo
	}
bp:
	ei = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if ei != 0 {
		g = ei
		goto bn
	}
	goto ak
bo:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ef = 8737643
	if bT == ef {
		goto bq
	}
	if bT == 0 {
		goto br
	}
	bU = bT
	bV = ef
bs:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eg != hV {
		goto bt
	}
	eh = 1
	if eg != 0 {
		bU = bU + eh
		bV = bV + eh
		goto bs
	}
	bc = 1
x:
	if bc != 0 {
		goto aL
	}
	goto bp
bq:
	bc = 1
	goto x
br:
	bc = 0
	goto x
bt:
	bc = 0
	goto x
aM:
	h2 = Fn12622(m, 9355702)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	bW = h2
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h8 + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, h9, ia, ib, 16, 0)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK
	Fn12955(m, l0, 3037, aK, g, 8891426, aK, aK, aK)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
	goto j
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lK + 1
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, lL, lM, lN, 16, 0)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lP].(func(*base.Module, int32))(m, ad)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	dP = 0
	Fn12946(m, l0, g, 3069, 2, dP, dP, dP, 9339772, e+32)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	ab = l0
	aJ = l1
	ac = l2
	n = e
	S = f
	goto j
aP:
	ep = 0
	ih = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ih != 0 {
		goto bv
	}
	an = ep
bw:
	es = an << 3
	ij = *(*int32)(unsafe.Add(a, _consts[43]))
	aL = m.T0[ij].(func(*base.Module, int32) int32)(m, es|4)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if aL == 0 {
		goto bu
	}
	if an == 0 {
		goto N
	}
	et = 0
	if an != 1 {
		goto bx
	}
	bZ = et
by:
	ez = aL + bZ<<3
	eA = *(*int32)(unsafe.Add(a, uint32(ad+bZ<<2)))
	ip = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = iq
N:
	*(*int32)(unsafe.Add(a, uint32(es+aL))) = 0
	ir = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ir].(func(*base.Module, int32))(m, ad)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	h = aL
	goto aQ
bv:
	bX = ad + 4
	eq = ep
bz:
	er = eq + 1
	ii = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ii != 0 {
		bX = bX + 4
		eq = er
		goto bz
	}
	an = er
	goto bw
bx:
	ao = aL
	bd = ad
	eu = et
bA:
	ev = *(*int32)(unsafe.Add(a, uint32(bd)))
	il = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	*(*int32)(unsafe.Add(a, uint32(ao))) = il
	ew = 4
	im = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+ew))) = im
	ex = 8
	ey = *(*int32)(unsafe.Add(a, uint32(bd+ew)))
	in = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	*(*int32)(unsafe.Add(a, uint32(ao+ex))) = in
	io = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = io
	bY = eu + 2
	if an&-2 != bY {
		ao = ao + 16
		bd = bd + ex
		eu = bY
		goto bA
	}
	if an&1 == 0 {
		goto N
	}
	bZ = bY
	goto by
aR:
	ap = 4
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
aU:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
bB:
	if aj != 0 {
		goto bC
	}
	bB = k
bD:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	if bC != 0 {
		goto bE
	}
bF:
	hm = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if hm != 0 {
		bB = hm
		goto bD
	}
	dE = l0
	dF = l1
	dG = l2
	dH = k
	dI = g
	dJ = e
	dK = f
	dL = h
	dM = l
	dN = j
	goto M
bG:
	aM = Fn12621(m, ae, ar)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if aM == 0 {
		goto bH
	}
	iz = *(*int32)(unsafe.Add(a, _consts[43]))
	z = m.T0[iz].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if z == 0 {
		goto bI
	}
	d0 = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = d0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = d0
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = d0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	if h != 0 {
		goto bJ
	}
bK:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = h
	d = z
	v = aM
	b4 = ar + ae + 1
	goto a1
aX:
	if eH == 124 {
		goto bG
	}
	eI = 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ar+ae+eI))))
	ar = ar + eI
	eG = iu
	goto aW
aY:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = eJ
	N = l
	O = j
	goto f
aZ:
	b2 = h
	eK = -1
bL:
	eL = eK + 1
	ix = *(*int32)(unsafe.Add(a, uint32(b2)))
	if ix != 0 {
		b2 = b2 + 8
		eK = eL
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = eL
	goto a0
bH:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = 0
	N = l
	O = j
	goto f
bI:
	D = l0
	E = l1
	F = l2
	G = P
	H = g
	I = e
	J = f
	K = h
	L = aM
	N = l
	O = j
	goto f
bJ:
	b3 = h
	eM = -1
bM:
	eN = eM + 1
	iB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if iB != 0 {
		b3 = b3 + 8
		eM = eN
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = eN
	goto bK
h:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aC <= 0 {
		goto bN
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(bw)))
	if lg != 6 {
		goto bO
	}
	if aC == 1 {
		by = 0
		goto O
	}
	gU = 1
	bx = aC - gU
	gV = 0
	if aC != 2 {
		goto bP
	}
	gZ = gV
	g0 = gU
bQ:
	g1 = 12
	g2 = bw + gZ*g1
	g3 = bw + g0*g1
	lj = *(*int32)(unsafe.Add(a, uint32(g3)+8))
	*(*int32)(unsafe.Add(a, uint32(g2)+8)) = lj
	me = *(*int64)(unsafe.Add(a, uint32(g3)))
	*(*int64)(unsafe.Add(a, uint32(g2))) = me
	by = bx
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = by
	bz = by
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if a4 <= bz {
		goto bR
	}
	aD = bz
bS:
	if aD <= 1 {
		goto bT
	}
	g6 = 1
	dx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dy = aD * 12
	dz = g6
	dA = 0
	g7 = aD - g6
bU:
	bA = dA + dx
	g8 = 4
	g9 = bA + g8
	lp = *(*int32)(unsafe.Add(a, uint32(g9)))
	dB = dy + dx
	ha = 8
	hb = dB - ha
	lq = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = lq
	hc = bA + ha
	lr = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = dB - g8
	ls = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(bA)))
	dC = 12
	he = dB - dC
	lu = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = lu
	*(*int32)(unsafe.Add(a, uint32(hb))) = lp
	*(*int32)(unsafe.Add(a, uint32(hd))) = lr
	*(*int32)(unsafe.Add(a, uint32(he))) = lt
	hf = 1
	hg = g7 - hf
	if dz < hg {
		dy = dy - dC
		dz = dz + hf
		dA = dA + dC
		g7 = hg
		goto bU
	}
	hh = dx
bV:
	hi = hh + aD*12
	*(*int64)(unsafe.Add(a, uint32(hi))) = 0
	*(*int32)(unsafe.Add(a, uint32(hi)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD + 1
	if v != 0 {
		goto bW
	}
bX:
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if hj != 0 {
		P = k
		eE = hj
		ae = b4
		aq = aB
		eF = aj
		goto aV
	}
	goto bB
Q:
	if dt != 0 {
		goto bY
	}
bZ:
	gT = *(*int32)(unsafe.Add(a, uint32(b)))
	if gT != 0 {
		goto b0
	}
b1:
	le = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[le].(func(*base.Module, int32))(m, b)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	aB = au
	aj = av
	goto h
n:
	bJ = -1
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bJ
	*(*int64)(unsafe.Add(a, uint32(d))) = bJ
	j6 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[j6].(func(*base.Module, int32))(m, d)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	if eF == 0 {
		goto b2
	}
	if aq != 512 {
		goto b3
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = ka & 256
	f3 = base.B2i32(int32(uint32(f2)>>8) == 0)
	f4 = 512
	if f2 != 0 {
		aB = f4
		aj = f3
		goto h
	}
	au = f4
	av = f3
y:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bl == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f5 != 1 {
		goto o
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if kb != 2 {
		goto o
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if kc != 0 {
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if kd != 0 {
		goto o
	}
	ke = *(*int32)(unsafe.Add(a, _consts[43]))
	B = m.T0[ke].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	if B == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	hG = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = hG
	*(*int64)(unsafe.Add(a, uint32(B))) = hG
	kg = *(*int32)(unsafe.Add(a, _consts[43]))
	f6 = m.T0[kg].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f6
	if f6 == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = k
		dl = B
		dm = g
		dn = e
		do = f
		dp = h
		dq = v
		dr = l
		ds = j
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(B)+4)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B
	ki = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ki | 16384
	aB = au
	aj = av
	goto h
a2:
	af = P
	goto g
a3:
	iE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = iE
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c
	k = P
	goto a4
R:
	Fn12727(m, d)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	jT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jT != 0 {
		goto c
	}
b4:
	jU = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = jU
b5:
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	switch jV {
	case 0:
		goto n
	default:
		goto c
	case 9, 10, 13, 32:
		goto b6
	case 47:
		goto b7
	}
z:
	if cI == 0 {
		goto c
	}
	goto R
e:
	fW = -1
	goto bi
S:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cu + 1
	fq = fp + cu*12
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(fq)+8)) = fr
	*(*int64)(unsafe.Add(a, uint32(fq))) = 1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	cv = ct
	cw = base.B2i32(jt == fr)
T:
	if cw == 0 {
		goto b8
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	switch ju {
	case 0:
		goto c
	default:
		goto k
	case 9, 10, 13, 32:
		goto b9
	}
U:
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if fn < aS {
		goto ca
	}
	if aS <= 0 {
		goto cb
	}
	if 178956970 < uint32(aS) {
		goto e
	}
	fo = 1
	cr = int32(uint32(aS+fo)>>(uint(fo)%32)) + aS
cc:
	jo = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	jp = *(*int32)(unsafe.Add(a, _consts[45]))
	cs = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, jo, cr*12)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	if cs == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = cr
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = cs
	jr = *(*int32)(unsafe.Add(a, uint32(d)))
	js = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	ct = jr
	cu = js
	fp = cs
	goto S
V:
	cm = fh
	cn = eY
W:
	if cm == 0 {
		goto cd
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	fk = co - 9
	if 23 < uint32(fk) {
		cI = co
		goto z
	}
	if int32(1)<<(uint(fk)%32)&8388627 == 0 {
		cI = co
		goto z
	}
	cm = 0
	goto W
X:
	aR = fe
	cl = ff
Y:
	if cl == 0 {
		goto ce
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	switch fg {
	case 0:
		goto c
	default:
		bf = aR
		cp = fg
		goto J
	case 9, 10, 13, 32:
		goto cf
	}
A:
	fe = ck
	ff = 1
	goto X
cg:
	fh = 1
	goto V
a5:
	be = b5
	b6 = b5 + 1
ch:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	switch iF - 9 {
	case 0, 1, 4, 23:
		goto ci
	default:
	case 38:
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b1
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if iG != 46 {
		goto R
	}
	aN = b6
cj:
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch iH {
	case 0:
		goto ck
	default:
		goto c
	case 9, 10, 13, 32:
		goto cl
	case 47:
		goto cm
	}
ci:
	eO = 1
	eP = be + eO
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	be = eP
	b6 = b6 + eO
	goto ch
cm:
	ca = aN
cn:
	cb = ca + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	switch eU - 9 {
	case 0, 1, 4, 23:
		goto co
	default:
		cI = eU
		goto z
	case 38:
		goto cp
	}
ck:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eQ < aO {
		goto cq
	}
	if aO <= 0 {
		goto cr
	}
	if 178956970 < uint32(aO) {
		goto c
	}
	eR = 1
	b7 = int32(uint32(aO+eR)>>(uint(eR)%32)) + aO
cs:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iK = *(*int32)(unsafe.Add(a, _consts[45]))
	b8 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, iJ, b7*12)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	if b8 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b8
	iM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b9 = iM
	eS = b8
ct:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b9 + 1
	eT = eS + b9*12
	*(*int32)(unsafe.Add(a, uint32(eT)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(eT))) = 2
	iN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iN != 0 {
		af = k
		goto g
	}
	goto n
cl:
	aN = aN + 1
	goto cj
cq:
	iI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b9 = eQ
	eS = iI
	goto ct
cr:
	b7 = 10
	goto cs
cp:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	eV = iO - 9
	if int32(1)<<(uint(eV)%32)&8388627 != 0 {
		goto cu
	}
	eW = 0
cv:
	if eW != 0 {
		goto c
	}
	eX = 0
	iP = Fn12725(m, d, c, 6, eX, eX)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	if iP != 0 {
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(d)))
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	if iR == 0 {
		goto cg
	}
	fh = 0
	goto V
co:
	ca = cb
	goto cn
cu:
	eW = base.B2i32(uint32(eV) <= 23)
	goto cv
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cc
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	cd = iS
	goto ba
a8:
	cc = b1
	goto w
a9:
	cc = ap | 256
	goto w
a7:
	e0 = w + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = e0
	w = e0
	goto a6
bb:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if i3 != 47 {
		goto k
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(w+2))))
	if i4 != 47 {
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e7 < aQ {
		goto cw
	}
	if aQ <= 0 {
		goto cx
	}
	if 178956970 < uint32(aQ) {
		goto e
	}
	e8 = 1
	ch = int32(uint32(aQ+e8)>>(uint(e8)%32)) + aQ
cy:
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i7 = *(*int32)(unsafe.Add(a, _consts[45]))
	ci = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, i6, ch*12)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	if ci == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ci
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	cj = i9
	e9 = ci
	U = ja
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cj + 1
	fa = e9 + cj*12
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(fa)+8)) = fb
	*(*int64)(unsafe.Add(a, uint32(fa))) = 6
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if jb == fb {
		goto cA
	}
	fc = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fc
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if jc == 0 {
		ck = fc
		goto A
	}
	fd = U + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = fd
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if jd == 0 {
		ck = fd
		goto A
	}
	fe = U + 3
	ff = 0
	goto X
bc:
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(w+1))))
	if iT != 47 {
		fm = w
		Q = c
		goto U
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e1 < aP {
		goto cB
	}
	if aP <= 0 {
		goto cC
	}
	if 178956970 < uint32(aP) {
		goto e
	}
	e2 = 1
	ce = int32(uint32(aP+e2)>>(uint(e2)%32)) + aP
cD:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iW = *(*int32)(unsafe.Add(a, _consts[45]))
	cf = m.T0[iW].(func(*base.Module, int32, int32) int32)(m, iV, ce*12)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	if cf == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	as = iY
	cg = iZ
	e3 = cf
cE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cg + 1
	e4 = e3 + cg*12
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(e4)+8)) = e5
	*(*int64)(unsafe.Add(a, uint32(e4))) = 6
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if i0 == e5 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+1)))
	if i1 == 0 {
		goto k
	}
	e6 = as + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = e6
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+2)))
	bf = e6
	cp = i2
	goto J
cB:
	iU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	as = w
	cg = e1
	e3 = iU
	goto cE
cC:
	ce = 10
	goto cD
cw:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cj = e7
	e9 = i5
	U = w
	goto cz
cx:
	ch = 10
	goto cy
cA:
	ck = U
	goto A
ce:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	cl = 1
	goto Y
cf:
	aR = aR + 1
	cl = 0
	goto Y
cd:
	fi = 1
	fj = cn + fi
	*(*int32)(unsafe.Add(a, uint32(d))) = fj
	cm = fi
	cn = fj
	goto W
bd:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fm = bf
	Q = jm
	goto U
be:
	*(*int32)(unsafe.Add(a, uint32(d))) = bf + 1
	Fn12726(m, d)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jf != 0 {
		af = k
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)))
	cq = jg
cF:
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	switch jh {
	case 0:
		goto n
	default:
	case 9, 10, 13, 32:
		goto cG
	}
	Fn12727(m, d)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	jj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jj != 0 {
		af = k
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(d)))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk))))
	cH = jl
	goto K
cG:
	fl = cq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fl
	cq = fl
	goto cF
ca:
	jn = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	ct = fm
	cu = fn
	fp = jn
	goto S
cb:
	cr = 10
	goto cc
b8:
	fs = 1
	ft = cv + fs
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	cv = ft
	cw = fs
	goto T
b9:
	cw = 0
	goto T
bh:
	bh = bg
cH:
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+20))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	if jy == 47 {
		goto cI
	}
	if bi < A {
		goto cJ
	}
	if A <= 0 {
		goto cK
	}
	if 178956970 < uint32(A) {
		goto e
	}
	fB = 1
	cA = int32(uint32(A+fB)>>(uint(fB)%32)) + A
cL:
	jI = *(*int32)(unsafe.Add(a, uint32(o)+28))
	jJ = *(*int32)(unsafe.Add(a, _consts[45]))
	cB = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, jI, cA*12)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	if cB == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cA
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cB
	jL = *(*int32)(unsafe.Add(a, uint32(d)))
	jM = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cC = jL
	cD = jM
	fC = cB
cM:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cD + 1
	fD = fC + cD*12
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = fE
	*(*int64)(unsafe.Add(a, uint32(fD))) = 5
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	if jN == fE {
		goto cN
	}
	fG = 0
cO:
	cE = cC
	cF = fG
Z:
	if cF == 0 {
		goto cP
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	switch jO {
	case 0:
		goto c
	default:
	case 9, 10, 13, 32:
		goto cQ
	}
aa:
	Fn12727(m, d)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jR != 0 {
		af = k
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if fN == 47 {
		bh = fM
		goto cH
	}
	cH = fN
	goto K
bg:
	fv = bg + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fv
	bg = fv
	goto bf
ab:
	cG = fJ
	bj = fK
ac:
	if cG == 0 {
		goto cR
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	fL = jP - 9
	if 23 < uint32(fL) {
		goto aa
	}
	if int32(1)<<(uint(fL)%32)&8388627 == 0 {
		goto aa
	}
	cG = 0
	bj = bj + 1
	goto ac
cN:
	fG = 1
	goto cO
ad:
	fJ = 1
	fK = fF
	goto ab
cI:
	if bi < A {
		goto cS
	}
	if A <= 0 {
		goto cT
	}
	if 178956970 < uint32(A) {
		goto e
	}
	fw = 1
	cx = int32(uint32(A+fw)>>(uint(fw)%32)) + A
cU:
	jA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	jB = *(*int32)(unsafe.Add(a, _consts[45]))
	cy = m.T0[jB].(func(*base.Module, int32, int32) int32)(m, jA, cx*12)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	if cy == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = cy
	jD = *(*int32)(unsafe.Add(a, uint32(d)))
	jE = *(*int32)(unsafe.Add(a, uint32(o)+20))
	at = jD
	cz = jE
	fx = cy
cV:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = cz + 1
	fy = fx + cz*12
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(fy)+8)) = fz
	*(*int64)(unsafe.Add(a, uint32(fy))) = 6
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if jF == fz {
		goto cW
	}
	fA = at + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fA
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if jG == 0 {
		fF = fA
		goto ad
	}
	fJ = 0
	fK = at + 2
	goto ab
cS:
	jz = *(*int32)(unsafe.Add(a, uint32(o)+28))
	at = bh
	cz = bi
	fx = jz
	goto cV
cT:
	cx = 10
	goto cU
cW:
	fF = at
	goto ad
cJ:
	jH = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cC = bh
	cD = bi
	fC = jH
	goto cM
cK:
	cA = 10
	goto cL
cP:
	fH = 1
	fI = cE + fH
	*(*int32)(unsafe.Add(a, uint32(d))) = fI
	cE = fI
	cF = fH
	goto Z
cQ:
	cF = 0
	goto Z
cR:
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	cG = 1
	goto ac
b7:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(V)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if fP < aT {
		goto cX
	}
	if aT <= 0 {
		goto cY
	}
	if 178956970 < uint32(aT) {
		goto c
	}
	fQ = 1
	cJ = int32(uint32(aT+fQ)>>(uint(fQ)%32)) + aT
cZ:
	jX = *(*int32)(unsafe.Add(a, uint32(V)+28))
	jY = *(*int32)(unsafe.Add(a, _consts[45]))
	cK = m.T0[jY].(func(*base.Module, int32, int32) int32)(m, jX, cJ*12)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	if cK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = cK
	j0 = *(*int32)(unsafe.Add(a, uint32(d)))
	j1 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	cL = j0
	cM = j1
	fR = cK
c0:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = cM + 1
	fS = fR + cM*12
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(fS)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(fS))) = 5
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	cN = cL
	cO = base.B2i32(j2 == fT)
ae:
	if cO == 0 {
		goto c1
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	switch j3 {
	case 0, 47:
		goto c
	default:
	case 9, 10, 13, 32:
		goto c2
	}
	Fn12727(m, d)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j5 == 0 {
		goto b4
	}
	goto c
b6:
	fO = bk + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fO
	bk = fO
	goto b5
cX:
	jW = *(*int32)(unsafe.Add(a, uint32(V)+28))
	cL = bk
	cM = fP
	fR = jW
	goto c0
cY:
	cJ = 10
	goto cZ
c1:
	fU = 1
	fV = cN + fU
	*(*int32)(unsafe.Add(a, uint32(d))) = fV
	cN = fV
	cO = fU
	goto ae
c2:
	cO = 0
	goto ae
b2:
	aB = aq
	aj = 0
	goto h
b3:
	if aq != 256 {
		goto c3
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fY = j9 & 512
	fZ = 0
	f0 = base.B2i32(int32(uint32(fY)>>9) == fZ)
	f1 = 256
	if fY == fZ {
		au = f1
		av = f0
		goto y
	}
	aB = f1
	aj = f0
	goto h
c3:
	fX = 1
	if aq != 0 {
		au = aq
		av = fX
		goto y
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = j8 & 768
	av = fX
	goto y
o:
	f7 = base.I32_div_s(f5, int32(2))
	kj = *(*int32)(unsafe.Add(a, _consts[43]))
	b = m.T0[kj].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if b == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	hH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hH
	*(*int64)(unsafe.Add(a, uint32(b))) = hH
	f8 = 3
	if f7 <= f8 {
		goto c4
	}
	f9 = f7
c5:
	ga = f9 + 1
	kl = *(*int32)(unsafe.Add(a, _consts[43]))
	gb = m.T0[kl].(func(*base.Module, int32) int32)(m, ga<<4)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gb
	if gb == 0 {
		dh = l0
		di = l1
		dj = l2
		dk = k
		dl = b
		dm = g
		dn = e
		do = f
		dp = h
		dq = v
		dr = l
		ds = j
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ga
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aU != 0 {
		goto c6
	}
c7:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if gc&256 != 0 {
		goto c8
	}
c9:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gd <= 0 {
		goto da
	}
	bm = 0
	W = bm
	C = bm
	r = bm
	X = -1
	bn = gd
	Y = bm
db:
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = x + C*12
	kp = *(*int32)(unsafe.Add(a, uint32(aV)))
	switch kp - 1 {
	case 0:
		goto dc
	case 1:
		Z = C
		br = aV
		cZ = bn
		ah = Y
		goto B
	case 2:
		c5 = C
		bt = aV
		c6 = Y
		goto C
	case 3:
		cV = C
		bp = aV
		cW = Y
		goto D
	default:
		p = W
		s = C
		t = r
		u = X
		q = Y
	case 5:
		de = C
		df = Y
		goto E
	case 6:
		cP = C
		cQ = aV
		cR = Y
		goto F
	case 7:
		c9 = C
		da = Y
		goto G
	}
d:
	gM = s + 1
	gN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gM < gN {
		W = p
		C = gM
		r = t
		X = u
		bn = gN
		Y = q
		goto db
	}
	if q != 0 {
		goto dd
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = p
	gO = k4
de:
	if gO&7 != 0 {
		goto df
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gP&65536 == 0 {
		goto dg
	}
dh:
	dg = 1
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k5 <= 0 {
		aa = a3
		ai = dg
		goto i
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if gR&1 != 0 {
		aa = a3
		ai = dg
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR | 1
	aa = a3
	ai = dg
i:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k6 <= aa {
		dt = bv
		goto Q
	}
	gS = bv + aa<<4
	k7 = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = k7 | 2
	if ai == 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	aB = au
	aj = av
	goto h
c4:
	f9 = f8
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	if aU == 0 {
		goto dk
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = kn + 1
dk:
	goto c7
c8:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ko | 32768
	goto c9
da:
	a3 = 0
	gO = gc
	goto de
E:
	if r != 0 {
		goto af
	}
	gL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gL&65536 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL | 65536
af:
	p = W
	s = de
	t = 1
	u = X
	q = df
	goto d
b:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dt = k3
	goto Q
G:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gG < a2 {
		goto dl
	}
	if a2 <= 0 {
		goto dm
	}
	if 134217727 < uint32(a2) {
		goto b
	}
	gH = 1
	db = int32(uint32(a2+gH)>>(uint(gH)%32)) + a2
dn:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k0 = *(*int32)(unsafe.Add(a, _consts[45]))
	dc = m.T0[k0].(func(*base.Module, int32, int32) int32)(m, kZ, db<<4)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	if dc == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = k2
	gI = dc
do:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + gJ
	dd = gI + aA<<4
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = gJ
	*(*int64)(unsafe.Add(a, uint32(dd)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(dd))) = r
	gK = 0
	if gK <= aA {
		p = aA
		s = c9
		t = gK
		u = aA
		q = da
		goto d
	}
	goto b
C:
	kR = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gB < a1 {
		goto dp
	}
	if a1 <= 0 {
		goto dq
	}
	if 134217727 < uint32(a1) {
		goto b
	}
	gC = 1
	c7 = int32(uint32(a1+gC)>>(uint(gC)%32)) + a1
dr:
	kU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kV = *(*int32)(unsafe.Add(a, _consts[45]))
	c8 = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, kU, c7<<4)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if c8 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c8
	kX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = kX
	gD = c8
ds:
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az + gE
	bu = gD + az<<4
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = gE
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = kR
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = kS
	*(*int32)(unsafe.Add(a, uint32(bu))) = r
	gF = 0
	if az < gF {
		goto b
	}
	p = az
	s = c5
	t = gF
	u = az
	q = c6
	goto d
dt:
	c5 = ag
	bt = x + 24
	c6 = i
	goto C
du:
	c5 = i
	bt = x + 12
	c6 = i
	goto C
B:
	gp = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if gp|gq == 0 {
		goto dv
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gw < a0 {
		goto dw
	}
	if a0 <= 0 {
		goto dx
	}
	if 134217727 < uint32(a0) {
		goto b
	}
	gx = 1
	c3 = int32(uint32(a0+gx)>>(uint(gx)%32)) + a0
dy:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kO = *(*int32)(unsafe.Add(a, _consts[45]))
	c4 = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, kN, c3<<4)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	if c4 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c4
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = kQ
	gy = c4
dz:
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay + gz
	bs = gy + ay<<4
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = gz
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = gq
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(bs))) = r
	gA = 0
	if ay < gA {
		goto b
	}
	p = ay
	s = Z
	t = gA
	u = ay
	q = ah
	goto d
dA:
	Z = ag
	br = x + 24
	cZ = gf
	ah = i
	goto B
dB:
	Z = i
	br = x + 12
	cZ = bn
	ah = i
	goto B
D:
	ky = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gk < aX {
		goto dC
	}
	if aX <= 0 {
		goto dD
	}
	if 134217727 < uint32(aX) {
		goto b
	}
	gl = 1
	cX = int32(uint32(aX+gl)>>(uint(gl)%32)) + aX
dE:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kC = *(*int32)(unsafe.Add(a, _consts[45]))
	cY = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, kB, cX<<4)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	if cY == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cY
	kE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = kE
	gm = cY
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 1
	bq = gm + aY<<4
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = ky
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = kz
	*(*int32)(unsafe.Add(a, uint32(bq))) = r | 8
	gn = 0
	if aY < gn {
		goto b
	}
	p = aY
	s = cV
	t = gn
	u = -1
	q = cW
	goto d
dG:
	cV = ag
	bp = x + 24
	cW = i
	goto D
dH:
	cV = i
	bp = x + 12
	cW = i
	goto D
F:
	ks = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gg < aW {
		goto dI
	}
	if aW <= 0 {
		goto dJ
	}
	if 134217727 < uint32(aW) {
		goto b
	}
	gh = 1
	cS = int32(uint32(aW+gh)>>(uint(gh)%32)) + aW
dK:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kv = *(*int32)(unsafe.Add(a, _consts[45]))
	cT = m.T0[kv].(func(*base.Module, int32, int32) int32)(m, ku, cS<<4)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cT
	kx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = kx
	gi = cT
dL:
	gj = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw + gj
	bo = gi + aw<<4
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = gj
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = ks
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = cU
	*(*int32)(unsafe.Add(a, uint32(bo))) = r
	if aw < cU {
		goto b
	}
	p = aw
	s = cP
	t = cU
	u = aw
	q = cR
	goto d
dc:
	if C != 0 {
		goto b
	}
	ge = 0
	if bn < 2 {
		aa = W
		ai = ge
		goto i
	}
	i = 1
	kq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	switch kq - i {
	case 0:
		goto b
	case 1:
		goto dB
	case 2:
		goto du
	case 3:
		goto dH
	default:
	case 5:
		de = i
		df = i
		goto E
	case 6:
		goto dM
	case 7:
		c9 = i
		da = i
		goto G
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if gf < 3 {
		aa = W
		ai = ge
		goto i
	}
	ag = 2
	kr = *(*int32)(unsafe.Add(a, uint32(x)+24))
	switch kr - 1 {
	case 0:
		goto b
	case 1:
		goto dA
	case 2:
		goto dt
	case 3:
		goto dG
	default:
		p = W
		s = ag
		t = r
		u = X
		q = i
		goto d
	case 5:
		de = ag
		df = i
		goto E
	case 6:
	case 7:
		c9 = ag
		da = i
		goto G
	}
	cP = ag
	cQ = x + 24
	cR = i
	goto F
dM:
	cP = i
	cQ = x + 12
	cR = i
	goto F
dI:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aw = gg
	gi = kt
	goto dL
dJ:
	cS = 4
	goto dK
dC:
	kA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aY = gk
	gm = kA
	goto dF
dD:
	cX = 4
	goto dE
dv:
	if cZ != Z+1 {
		p = W
		s = Z
		t = r
		u = X
		q = ah
		goto d
	}
	if r == 0 {
		p = W
		s = Z
		t = r
		u = X
		q = ah
		goto d
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kF | 16384
	gr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if gr < aZ {
		goto dN
	}
	if aZ <= 0 {
		goto dO
	}
	if 134217727 < uint32(aZ) {
		goto b
	}
	gs = 1
	c0 = int32(uint32(aZ+gs)>>(uint(gs)%32)) + aZ
dP:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kI = *(*int32)(unsafe.Add(a, _consts[45]))
	c1 = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, kH, c0<<4)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	if c1 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c1
	kK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = kK
	c2 = c1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 1
	gt = c2 + ax<<4
	*(*int64)(unsafe.Add(a, uint32(gt)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(gt))) = 17
	if ax < 0 {
		goto b
	}
	gu = 0
	if X == -1 {
		goto dR
	}
	gv = c2 + X<<4
	kL = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = kL | 32
	p = ax
	s = Z
	t = gu
	u = -1
	q = ah
	goto d
dN:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = gr
	c2 = kG
	goto dQ
dO:
	c0 = 4
	goto dP
dR:
	p = ax
	s = Z
	t = gu
	u = -1
	q = ah
	goto d
dw:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = gw
	gy = kM
	goto dz
dx:
	c3 = 4
	goto dy
dp:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	az = gB
	gD = kT
	goto ds
dq:
	c7 = 4
	goto dr
dl:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = gG
	gI = kY
	goto do
dm:
	db = 4
	goto dn
dd:
	aa = p
	ai = 0
	goto i
df:
	aa = a3
	ai = 1
	goto i
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gP | 65536
	goto dh
di:
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k8 | 4
	goto dj
bY:
	lb = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lb].(func(*base.Module, int32))(m, dt)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	goto bZ
b0:
	Fn12153(m, gT)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	goto b1
bN:
	bz = aC
	goto P
bO:
	bz = aC
	goto P
bP:
	ak = bw
	du = gV
dS:
	gW = ak + 12
	mc = *(*int64)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = mc
	gX = ak + 20
	lh = *(*int32)(unsafe.Add(a, uint32(gX)))
	li = *(*int32)(unsafe.Add(a, uint32(ak+32)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = li
	*(*int32)(unsafe.Add(a, uint32(ak+8))) = lh
	gY = ak + 24
	md = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(gW))) = md
	dv = du + 2
	if bx&-2 != dv {
		ak = gY
		du = dv
		goto dS
	}
	if bx&1 == 0 {
		by = bx
		goto O
	}
	gZ = dv
	g0 = du + 3
	goto bQ
bR:
	if a4 <= 0 {
		goto dT
	}
	if 178956970 < uint32(a4) {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	g4 = 1
	dw = int32(uint32(a4+g4)>>(uint(g4)%32)) + a4
dU:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ll = *(*int32)(unsafe.Add(a, _consts[45]))
	g5 = m.T0[ll].(func(*base.Module, int32, int32) int32)(m, lk, dw*12)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	if g5 == 0 {
		D = l0
		E = l1
		F = l2
		G = k
		H = g
		I = e
		J = f
		K = h
		L = v
		N = l
		O = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g5
	ln = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = ln
	goto bS
dT:
	dw = 10
	goto dU
bT:
	lo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hh = lo
	goto bV
bW:
	lv = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lv].(func(*base.Module, int32))(m, v)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto bX
bC:
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	al = l0
	aE = l1
	aF = l2
	a5 = g
	aG = e
	R = f
	aH = h
	aI = j
	goto m
bE:
	hk = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if hk != 0 {
		goto dV
	}
dW:
	hl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if hl != 0 {
		goto dX
	}
dY:
	lA = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lA].(func(*base.Module, int32))(m, bC)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+32)) = 0
	goto bF
dV:
	lx = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lx].(func(*base.Module, int32))(m, hk)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	goto dW
dX:
	Fn12153(m, hl)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	goto dY
bj:
	Fn12721(m, G)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto bk
bl:
	lF = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[lF].(func(*base.Module, int32))(m, aH)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ho = lH
	goto bm
dZ:
	lU = Fn12948(m, ab, a6)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	goto I
am:
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	hq = 8893217
	if dQ == hq {
		goto d0
	}
	if dQ == 0 {
		goto d1
	}
	dR = dQ
	dS = hq
d2:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hr != lT {
		goto d3
	}
	hs = 1
	if hr != 0 {
		dR = dR + hs
		dS = dS + hs
		goto d2
	}
	bD = 1
H:
	if bD != 0 {
		goto dZ
	}
	goto an
d0:
	bD = 1
	goto H
d1:
	bD = 0
	goto H
d3:
	bD = 0
	goto H
ao:
	bE = 1
	goto q
ap:
	bE = 0
	goto q
ar:
	bE = 0
	goto q
as:
	bF = 1
	goto r
at:
	bF = 0
	goto r
av:
	bF = 0
	goto r
}
func Fn13937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var fO, r, b8, fP, w, fQ, b9, ca, fR, fS, s, fT, fU, fV, fW, cb int32
	var fX, cc, fY, fZ, cd, f0, f1, f2, f3, ce, f4, ao, f5, f6, cf, f7 int32
	var f8, cg, f9, ba, ga, gb, gc, ch, gd, ge, bb, ci, gf, gg, gh, bc int32
	var cj, gi, bd, gj, gk, gl, gm, ck, cl, gn, gp, ap, gq, gr, gs, be int32
	var cm, gt, gu, gv, gw, gx, cn, co, gy, aq, gz, ac, gA, gB, gC, gD int32
	var gE, gF, gG, cp, gH, gI, cq, gJ, gK, gL, gM, gN, gO, cr, gP, gQ int32
	var cs, ct, gR, gS, gT, gU, gV, gW, gX, gY, gZ, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, g0, g1, g2, cH, g3, g4, g5, bf int32
	var g6, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, b, e, bg, Y int32
	var c, f, ad, ae, ar, as, c9, da, db, dc, g, g7, g8, g9, ha, hb int32
	var dd, hc, hd, bh, at, de, df, dg, dh, he, hf, hg, di, hh, hi, hj int32
	var dj, dk, hk, hl, hm, dl, hn, dm, dn, ho, hp, hq, hr, hs, do, ht int32
	var hu, hv, hw, hx, hy, hz, hA, hB, dp, hC, hD, hE, dq, dr, hF, hG int32
	var hH, ds, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, bi, hR, hS, hT, af int32
	var ag, hU, dt, hV, hW, hX, bj, bk, du, dv, hY, bl, hZ, h0, bm, h1 int32
	var h2, h3, h4, h5, h6, au, dw, h7, h8, h9, ia, ib, ic, id, ie, bn int32
	var dx, dy, dz, ig, dA, dB, ih, ii, av, ij, x, y, ik, il, dC, im int32
	var dD, in, dE, io, ip, bo, aw, dF, dG, dH, dI, iq, ir, is, it, iu int32
	var iv, dJ, d, B, ax, iw, ix, i, dK, iy, iz, iA, bp, bq, br, iB int32
	var ay, ah, dL, N, dM, dN, dO, iC, iD, bs, bt, bu, iE, ai, dP, iF int32
	var dQ, iG, dR, dS, iH, iI, iJ, iK, iL, iM, iN, dT, dU, iO, iP, iQ int32
	var iR, iS, iT, iU, bv, bw, bx, iV, az, dV, p, by, bz, iW, dW, iX int32
	var iY, iZ, dX, dY, i0, i1, i2, bA, i3, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, dZ, jm, jn, jo, jp int32
	var d0, jq, V, d1, d2, aA, d3, d4, d5, d6, bB, C, jr, js, jt, bC int32
	var ju, jv, jw, t, jx, jy, jz, jA, d7, jB, aB, bD, d8, jC, d9, jD int32
	var aj, ak, jE, ea, eb, Z, ec, ed, ee, ef, eg, jF, bE, eh, aC, ei int32
	var ej, jG, jH, jI, jJ, jK, ek, jL, jM, el, em, en, h, jN, bF, jO int32
	var jP, bG, jQ, jR, jS, jT, jU, q, jV, jW, bH, aD, eo, aE, ep, aF int32
	var eq, bI, er, al, jX, jY, jZ, j0, j1, bJ, j2, j3, j4, j5, j6, es int32
	var j7, j8, j9, ka, kb, et, kc, kd, ke, bK, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, eu, ko, kp, kq, kr, ks, kt, ku, kv, ev, kw, ew, ex int32
	var kx, ky, ey, kz, u, ez, eA, kA, kB, kC, kD, kE, aG, eB, eC, kF int32
	var kG, eD, eE, eF, kH, kI, kJ, kK, z, W, eG, kL, X, kM, kN, v int32
	var eH, bL, kO, kP, kQ, kR, eI, kS, kT, kU, kV, kW, bM, kX, kY, kZ int32
	var eJ, eK, k0, k1, k2, k3, bN, k4, k5, k6, bO, k7, k8, bP, k9, bQ int32
	var la, lb, lc, eL, eM, ld, le, lf, aa, lg, lh, li, lj, lk, ll, ab int32
	var eN, lm, eO, ln, lo, lp, lq, lr, ls, lt, lu, lv, eP, lw, lx, ly int32
	var lz, bR, lA, lB, eQ, lC, lD, bS, eR, eS, lE, eT, lF, lG, eU, lH int32
	var bT, lI, eV, eW, lJ, lK, eX, eY, lL, lM, lN, lO, lP, lQ, lR, bU int32
	var eZ, e0, aH, lS, aI, lT, lU, lV, lW, e1, e2, aJ, e3, lX, e4, lY int32
	var e5, bV, e6, lZ, l2, e7, l3, l4, bW, l5, l6, l7, e8, e9, l8, l9 int32
	var ma, mb, mc, fa, fb, md, fc, fd, me, mf, mg, mh, bX, fe, ff, mi int32
	var fg, mj, mk, fh, ml, fi, mm, mn, mo, am, fj, aK, mp, mq, bY, bZ int32
	var aL, b0, b1, mr, ms, mt, fk, fl, mu, mv, mw, mx, my, mz, fm, fn int32
	var aM, fo, fp, mA, mB, aN, b2, fq, b3, mC, mD, fr, mE, mF, mG, fs int32
	var mH, mI, mJ, mK, mL, mM, mN, ft, mO, mP, fu, mQ, mR, mS, mT, mU int32
	var fv, mV, mW, mX, mY, mZ, m0, fw, m1, m2, m3, m4, m5, an, b4, fx int32
	var m6, m7, m8, m9, fy, aO, na, b5, aP, nb, fz, fA, nc, nd, ne, nf int32
	var ng, nh, ni, fB, aQ, nj, j, k, l, n, o, D, E, F, G, H int32
	var I, J, O, P, A, K, L, Q, nk, nl, fC, nm, aR, aS int32
	var nn, fD, fE, fF, fG, fH, b6, fI, fJ, aT, aU, no, np, nq, nr, ns int64
	var nt, nu, nv, nw, nx, ny, nz, R, aV, aW, aX, aY, aZ, a0, a1, fK int64
	var S, fL, T, a2, a3, a4, a5, a6, a7, a8, fM, U, fN, a9, nA, nB int64
	var nC, nD, b7 int64
	_, _, _, _, _, _ = gD, gN, h3, lI, m7, ne
	fO = m.G0
	r = fO - 48
	m.G0 = r
	b8 = -1
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fP == 1 {
		aR = b8
		aS = r
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn14946(m)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	b9 = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+1960))
	if ca == b9 {
		goto ar
	}
	s = ca
as:
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = fT + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fU != 0 {
		goto F
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if fV == 0 {
		goto F
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if fW != 0 {
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if cb != 0 {
		ao = cb
		goto at
	}
F:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if fX&8 != 0 {
		goto G
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if cc == 0 {
		goto au
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cc)+24))
	f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	ce = f2
av:
	if ce == 0 {
		aR = b8
		aS = r
		goto t
	}
G:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ao = f4
at:
	switch ao {
	case 0:
		goto aw
	default:
	case 4:
		goto H
	}
	cu = l0 + 176
	cv = l0 + 112
	cw = l0 + 2032
	cx = l0 + 132
	cy = l0 + 108
	cz = l0 + 116
	cA = l0 + 148
	cB = l0 + 12
	cC = l0 + 172
	cD = l0 + 104
	cE = l0 + 100
	cF = l0 + 60
	cG = l0 + 4
	switch ao - 2 {
	case 0:
		goto ax
	case 1:
		cI = cE
		cJ = cy
		cK = cB
		cL = cD
		cM = cF
		cN = cw
		cO = cx
		cP = cC
		cQ = cG
		cR = cu
		cS = cv
		cT = cz
		cU = cA
		goto I
	default:
	}
	if ao == 1 {
		goto ay
	}
az:
	Fn14959(m)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	Fn14960(m, 8979937, 504, 8818396)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	cH = 0
	Fn13931(m, l0, 80, 256, cH, cH)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
aA:
	Fn14959(m)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	Fn14960(m, 8979937, 505, 8818396)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	bf = 0
	Fn14961(m, 20, 786689, bf, bf)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	D = l0
	E = l1
	F = bf
	G = r
	H = s
	I = w
e:
	J = D
	O = E
	P = F
	A = -1
	K = G
	L = H
	Q = I
f:
	nk = *(*int32)(unsafe.Add(a, uint32(J)+136))
	*(*int32)(unsafe.Add(a, uint32(J)+136)) = nk - 1
	Fn14433(m, P)
	a = m.M
	nl = m.ExcPending
	if nl != 0 {
		goto a
	}
	if L == 0 {
		aR = A
		aS = K
		goto t
	}
	if O != 0 {
		goto aB
	}
	fC = 4098
aC:
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, Q, fC, A)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	aR = A
	aS = K
t:
	m.G0 = aS + 48
	return aR
a:
	return 0
ar:
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+176))
	s = fS
	goto as
au:
	Fn14959(m)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	Fn14960(m, 8987124, 563, 8621291)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	cd = 0
	Fn14961(m, 20, 188, cd, cd)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	ce = 0
	goto av
b:
	D = j
	E = k
	F = 0
	G = l
	H = n
	I = o
	goto e
J:
	b = l0
	e = l1
	bg = c8
	Y = cV
	c = r
	f = s
	ad = cW
	ae = cX
	ar = cY
	as = cZ
	c9 = c0
	da = c1
	db = c2
	dc = c3
	g = w
	g7 = c4
	g8 = c5
	g9 = c6
	ha = c7
K:
	if bg == 0 {
		goto aD
	}
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dD
	in = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if dE == dD {
		goto aE
	}
	bo = dE
aF:
	aw = *(*int32)(unsafe.Add(a, uint32(as)))
	if aw != 0 {
		goto aG
	}
	dF = 9339
aH:
	if aw != 0 {
		goto aI
	}
	dG = 9341
aJ:
	if aw != 0 {
		goto aK
	}
	dH = 9343
aL:
	if aw != 0 {
		goto aM
	}
	dI = 9345
aN:
	iq = *(*int32)(unsafe.Add(a, uint32(da)))
	if iq != 0 {
		goto aO
	}
l:
	ir = *(*int32)(unsafe.Add(a, uint32(ad)))
	switch ir {
	case 0:
		goto aP
	case 1:
		goto L
	case 2:
		goto aQ
	default:
	}
	Fn14959(m)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	Fn14960(m, 8979937, 731, 8818391)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	fw = 0
	Fn13931(m, b, 80, 786691, fw, fw)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
I:
	cV = cI
	cW = cJ
	cX = cK
	cY = cL
	cZ = cM
	c0 = cN
	c1 = cO
	c2 = cP
	c3 = cQ
	c4 = cR
	c5 = cS
	c6 = cT
	c7 = cU
	c8 = 0
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l1
	if s == 0 {
		goto M
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if f5 == 0 {
		goto m
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if f6 == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f7 = *(*int32)(unsafe.Add(a, uint32(cf)+116))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+40)))
	if f8&8 != 0 {
		goto m
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg < 772 {
		goto m
	}
	if cg != 65536 {
		goto M
	}
m:
	m.T0[s].(func(*base.Module, int32, int32, int32))(m, w, 16, 1)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
M:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+116))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+40)))
	if gc&8 != 0 {
		goto aR
	}
	if ba&-256 == 768 {
		goto u
	}
	Fn14959(m)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	Fn14960(m, 8979937, 424, 8818396)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	bc = 0
	cj = -1
	Fn13931(m, l0, cj, 786691, bc, bc)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bc
	A = cj
	K = r
	L = s
	Q = w
	goto f
aw:
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = 0
	goto H
u:
	bd = 0
	gj = Fn13422(m, l0, 9, bd, ba, bd)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	if gj == 0 {
		goto aS
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if gp == 0 {
		goto aT
	}
aU:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aq
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gz == aq {
		goto aV
	}
aW:
	cr = 1
aX:
	if cr == 0 {
		goto aY
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gS != 0 {
		goto N
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if gT != 0 {
		goto N
	}
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if gU == 0 {
		goto aZ
	}
N:
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if gV == 0 {
		goto O
	}
aZ:
	gW = Fn13970(m, l0)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	if gW == 0 {
		j = l0
		k = l1
		l = r
		n = s
		o = w
		goto b
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if gY != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 1
O:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = 3
	cI = l0 + 100
	cJ = l0 + 108
	cK = l0 + 12
	cL = l0 + 104
	cM = l0 + 60
	cN = l0 + 2032
	cO = l0 + 132
	cP = l0 + 172
	cQ = l0 + 4
	cR = l0 + 176
	cS = l0 + 112
	cT = l0 + 116
	cU = l0 + 148
	goto I
aR:
	ch = ba & 65280
	if ch == 65024 {
		goto u
	}
	if base.B2i32(l1 == 0)&base.B2i32(ch == 256) != 0 {
		goto u
	}
	Fn14959(m)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	Fn14960(m, 8979937, 419, 8818396)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	bb = 0
	ci = -1
	Fn13931(m, l0, ci, 786691, bb, bb)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bb
	A = ci
	K = r
	L = s
	Q = w
	goto f
aS:
	Fn14959(m)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	Fn14960(m, 8979937, 430, 8818396)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	ck = -1
	cl = 0
	Fn13931(m, l0, ck, 786691, cl, cl)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	J = l0
	O = l1
	P = bd
	A = ck
	K = r
	L = s
	Q = w
	goto f
aT:
	ap = Fn14432(m)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	if ap == 0 {
		goto a2
	}
	gu = Fn14434(m, ap, 16384)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	if gu == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ap
	goto aU
a2:
	Fn14959(m)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	Fn14960(m, 8979937, 436, 8818396)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	be = 0
	cm = -1
	Fn13931(m, l0, cm, 786691, be, be)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	J = l0
	O = l1
	P = be
	A = cm
	K = r
	L = s
	Q = w
	goto f
a3:
	Fn14959(m)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	Fn14960(m, 8979937, 440, 8818396)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	cn = -1
	co = 0
	Fn13931(m, l0, cn, 786691, co, co)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	J = l0
	O = l1
	P = ap
	A = cn
	K = r
	L = s
	Q = w
	goto f
aV:
	ac = Fn14229(m, 23329132)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
	if ac != 0 {
		goto a4
	}
a5:
	gD = Fn14230(m, ac)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	Fn14960(m, 8987124, 5588, 8608877)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	cp = 0
	Fn14961(m, 20, 524295, cp, cp)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	cr = 0
	goto aX
a6:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cq = Fn14252(m, ac, gI)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cq
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+2732))
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+2724))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+44))
	gN = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, gK, cq)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	goto aW
a4:
	gB = Fn14250(m, ac, 117, 1, 0)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	if 0 < gB {
		goto a6
	}
	goto a5
aY:
	Fn14959(m)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	Fn14960(m, 8979937, 462, 8818396)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	cs = -1
	ct = 0
	Fn13931(m, l0, cs, 786691, ct, ct)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	J = l0
	O = l1
	P = aq
	A = cs
	K = r
	L = s
	Q = w
	goto f
a0:
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if gZ != 0 {
		goto O
	}
	goto a1
ax:
	cV = cE
	cW = cy
	cX = cB
	cY = cD
	cZ = cF
	c0 = cw
	c1 = cx
	c2 = cC
	c3 = cG
	c4 = cu
	c5 = cv
	c6 = cz
	c7 = cA
	c8 = 1
	goto J
ay:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if g0 != 0 {
		goto aA
	}
	goto az
v:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 3
	bg = 0
	goto K
P:
	m5 = m.G0
	an = m5 - 16
	m.G0 = an
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(b4)+368)) = 1000000
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b4)+360)) = b7
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b4)+352)) = fx
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = b7
	*(*int64)(unsafe.Add(a, uint32(an))) = b7
	m7 = Fn14237(m, m6, 45, fx, an)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fy = *(*int32)(unsafe.Add(a, uint32(m9)+276))
	aO = *(*int32)(unsafe.Add(a, uint32(fy)))
	if aO != 0 {
		goto a7
	}
a8:
	if aO != 0 {
		goto a9
	}
ba:
	m.G0 = an + 16
	goto v
bb:
	m2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+116))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3)+40)))
	if m4&8 == 0 {
		goto v
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 4
	J = b
	O = e
	P = 0
	A = 1
	K = c
	L = f
	Q = g
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	bg = 1
	goto K
aD:
	hb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if dd == 0 {
		goto bc
	}
	bh = dd
bd:
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if at != 0 {
		goto be
	}
	de = 9331
bf:
	if at != 0 {
		goto bg
	}
	df = 9333
bh:
	if at != 0 {
		goto bi
	}
	dg = 9335
bj:
	if at != 0 {
		goto bk
	}
	dh = 9337
h:
	he = *(*int32)(unsafe.Add(a, uint32(Y)))
	switch he {
	case 0:
		goto bl
	case 1:
		goto bm
	case 2:
		goto R
	case 3:
		goto bn
	default:
	}
	x = 951
	y = 786691
d:
	Fn14959(m)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	Fn14960(m, 8979937, x, 8818371)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	dC = 0
	Fn13931(m, b, 80, y, dC, dC)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
bc:
	hc = *(*int32)(unsafe.Add(a, uint32(dc)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+176))
	bh = hd
	goto bd
be:
	de = 9330
	goto bf
bg:
	df = 9332
	goto bh
bi:
	dg = 9334
	goto bj
bk:
	dh = 9336
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	goto h
n:
	Fn15888(m, c+12)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	x = av
	y = 786691
	goto d
T:
	dz = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, dy)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dz
	switch dz {
	case 0:
		goto bo
	case 1:
		goto Q
	case 2:
		goto bp
	case 3:
		goto w
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
		goto h
	}
R:
	hQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	bi = *(*int32)(unsafe.Add(a, uint32(hQ)+116))
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+40)))
	if hR&8 == 0 {
		au = bi
		goto U
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ha)))
	if hS == 0 {
		au = bi
		goto U
	}
	hT = m.G0
	af = hT - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+940))
	nn = *(*int64)(unsafe.Add(a, uint32(ag)+360))
	if nn != 0 {
		goto bq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)+376))
	if dt != 0 {
		goto br
	}
	bj = 1000000
	bk = ag
bs:
	*(*int32)(unsafe.Add(a, uint32(bk)+368)) = bj
	du = bj
	dv = bk
bt:
	fD = Fn16051(m)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	fE = fD + base.I64_extend_i32_u(du)*1000
	if uint64(fE) < uint64(fD) {
		goto bu
	}
	fF = fE
bv:
	*(*int64)(unsafe.Add(a, uint32(dv)+360)) = fF
	bl = 0
	if b == bl {
		bm = bl
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if hZ != 0 {
		bm = bl
		goto V
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bm = h0
V:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fG = *(*int64)(unsafe.Add(a, uint32(h1)+360))
	fH = fG + 999
	if uint64(fH) < uint64(fG) {
		goto bw
	}
	b6 = fH
bx:
	fI = 1000000000
	fJ = base.I64_div_u_s(b6, fI)
	*(*int64)(unsafe.Add(a, uint32(af))) = fJ
	h2 = base.I32_div_u_s(base.I32_wrap_i64(b6-fJ*fI), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = base.I64_extend_i32_u(h2)
	h3 = Fn14237(m, bm, 45, 0, af)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	m.G0 = af + 16
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+116))
	au = h6
U:
	dw = *(*int32)(unsafe.Add(a, uint32(g9)))
	if base.B2i32(dw != 39)&base.B2i32(dw != 18) == 0 {
		goto by
	}
	ic = *(*int32)(unsafe.Add(a, uint32(au)+52))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	bn = id
W:
	if bn <= 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(ar))) = dx
	*(*int32)(unsafe.Add(a, uint32(Y))) = 3
	dy = dx
	goto T
bm:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dl = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, b, hm)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dl
	switch dl {
	case 0:
		goto bz
	case 1:
		goto Q
	case 2:
		goto bA
	case 3:
		goto w
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
	}
bB:
	hq = m.T0[df].(func(*base.Module, int32, int32, int32) int32)(m, b, c+44, c+40)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	if hq == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	hs = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if hs == -1 {
		goto S
	}
	do = 885
	ht = *(*int32)(unsafe.Add(a, uint32(db)))
	hu = Fn15876(m, c+12, ht)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if hu == 0 {
		av = do
		goto n
	}
	hw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+116))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+44))
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, hw)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	if hA == 0 {
		av = do
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if dp == 0 {
		goto bC
	}
	hC = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, b, c+12)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	switch hC {
	case 0:
		goto bD
	default:
	case 2:
		goto bE
	}
bC:
	ds = 910
	hI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+116))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = m.T0[hL].(func(*base.Module, int32, int32, int32) int32)(m, b, c+12, hI)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	if hM == 0 {
		av = ds
		goto n
	}
	hO = Fn15880(m, c+12)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	if hO == 0 {
		av = ds
		goto n
	}
	goto R
bl:
	if bh != 0 {
		goto bF
	}
bG:
	hi = m.T0[de].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	switch hi {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto w
	default:
		goto h
	}
bn:
	hf = *(*int32)(unsafe.Add(a, uint32(ar)))
	dy = hf
	goto T
bF:
	hg = *(*int32)(unsafe.Add(a, uint32(as)))
	if hg != 0 {
		goto bJ
	}
	di = 4097
bK:
	m.T0[bh].(func(*base.Module, int32, int32, int32))(m, hb, di, 1)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	goto bG
bJ:
	di = 8193
	goto bK
bH:
	dj = 256
	dk = 847
	hk = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hk == 0 {
		x = dk
		y = dj
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hl == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dk
	y = dj
	goto d
bI:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 4
	*(*int32)(unsafe.Add(a, uint32(Y))) = 1
	goto h
bA:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 2
	goto bB
bz:
	dm = 256
	dn = 855
	ho = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ho == 0 {
		x = dn
		y = dm
		goto d
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hp == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dn
	y = dm
	goto d
bE:
	Fn15888(m, c+12)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
	goto S
bD:
	Fn15888(m, c+12)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	dq = 256
	dr = 894
	hF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if hF == 0 {
		x = dr
		y = dq
		goto d
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if hG == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dr
	y = dq
	goto d
bq:
	hU = *(*int32)(unsafe.Add(a, uint32(ag)+368))
	du = hU
	dv = ag
	goto bt
br:
	hV = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, b, 0)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bj = hV
	bk = hX
	goto bs
bu:
	fF = -1
	goto bv
bw:
	b6 = -1
	goto bx
by:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(au)+40)))
	if h7&8 != 0 {
		goto bL
	}
	ia = Fn13968(m, b, 20)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	bn = ia
	goto W
bL:
	h8 = Fn13961(m, b, 20)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	bn = h8
	goto W
bp:
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	goto h
bo:
	dA = 256
	dB = 931
	ih = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ih == 0 {
		x = dB
		y = dA
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ii == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	x = dB
	y = dA
	goto d
aE:
	io = *(*int32)(unsafe.Add(a, uint32(dc)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+176))
	bo = ip
	goto aF
aG:
	dF = 9338
	goto aH
aI:
	dG = 9340
	goto aJ
aK:
	dH = 9342
	goto aL
aM:
	dI = 9344
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = 1
	goto l
bM:
	mW = *(*int32)(unsafe.Add(a, uint32(ae)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+116))
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+40)))
	if mY&8 != 0 {
		goto P
	}
	goto v
aQ:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fu = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, b, mP)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fu
	switch fu {
	case 0:
		goto bN
	case 1, 3:
		goto bM
	case 2:
		goto bO
	case 4, 5, 6:
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	default:
		goto l
	}
L:
	lx = *(*int32)(unsafe.Add(a, uint32(ae)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+116))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+40)))
	if lz&8 != 0 {
		goto bP
	}
	aH = c + 40
	lS = m.G0
	aI = lS - 16
	m.G0 = aI
	lT = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if lT == 257 {
		goto bQ
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e2 = lW - e1
	if e2 != 0 {
		goto bR
	}
bS:
	me = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+4))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(mf))))
	if mg == 20 {
		goto bT
	}
bU:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	mm = *(*int32)(unsafe.Add(a, uint32(fi)+116))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+40)))
	if mn&8 != 0 {
		goto bV
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+604))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if fj < 772 {
		aK = am
		goto x
	}
	if fj == 65536 {
		aK = am
		goto x
	}
	if am == 4 {
		goto y
	}
	if am == 24 {
		goto y
	}
	aK = am
x:
	if aK != 2 {
		goto bW
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(bZ) < 38 {
		b0 = bY
		b1 = bZ
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	nA = *(*int64)(unsafe.Add(a, uint32(aL)+6))
	nB = *(*int64)(unsafe.Add(a, uint32(aL+14)))
	nC = *(*int64)(unsafe.Add(a, uint32(aL+22)))
	nD = *(*int64)(unsafe.Add(a, uint32(aL+30)))
	if nA^1252452481681400271|(nB^-7946490362929078850)|(nC^6813026469335376578|(nD^-7191218599241343481)) == 0 {
		goto y
	}
	b0 = bY
	b1 = bZ
X:
	mr = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ms = Fn13358(m, b, mr, b1+4)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	if ms == 0 {
		goto Y
	}
y:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fl = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if fl != 0 {
		goto bX
	}
	fm = fk
bY:
	*(*int32)(unsafe.Add(a, uint32(aH))) = fm
bZ:
	aM = 1
z:
	m.G0 = aI + 16
	fo = aM
b0:
	if fo == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(c9))) = fp
	mA = *(*int32)(unsafe.Add(a, uint32(g7)))
	mB = *(*int32)(unsafe.Add(a, uint32(db)))
	aN = *(*int32)(unsafe.Add(a, uint32(mB)+4))
	b2 = mA - aN
	fq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b3 = b2 + fq
	if b3 < fp {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b3
	if uint32(b3) < uint32(b2) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN + b2
	mI = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, b, c+12)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	switch mI {
	case 0:
		goto b3
	case 1:
		goto bb
	case 2:
		goto b4
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto l
aP:
	is = *(*int32)(unsafe.Add(a, uint32(ae)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+116))
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(it)+40)))
	if iu&8 != 0 {
		goto b5
	}
	eG = c + 44
	kL = m.G0
	X = kL - 16
	m.G0 = X
	kM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	v = *(*int32)(unsafe.Add(a, uint32(kN)+4))
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if uint32(eH) <= 3 {
		goto b6
	}
b7:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k7 != 0 {
		goto b8
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if k9 == 1 {
		aa = bP
		goto i
	}
	if bP&255 != 0 {
		aa = bP
		goto i
	}
	bQ = 0
	la = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if la != 0 {
		aa = bQ
		goto i
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if lb != 0 {
		aa = bQ
		goto i
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	if lc != 0 {
		aa = bQ
		goto i
	}
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if eM == eL {
		goto Z
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+36))
	le = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[eM].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, ld, 22, v, 4, kM, le)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto Z
aa:
	if eN == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	if bo != 0 {
		goto b9
	}
ca:
	lo = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lp = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, b, lo)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if lp == 0 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+600))
	ls = m.T0[dF].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	if uint32(ls) < uint32(lr) {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 1
	goto L
b5:
	iv = m.G0
	dJ = 320
	d = iv - dJ
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(b)+940))
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(B)+344)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+336)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+328)) = aT
	*(*int64)(unsafe.Add(a, uint32(B)+320)) = aT
	ax = B + dJ
cc:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	dK = 0
cd:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+272))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = iA
	bp = d + 48
	bq = 0
	if bp == bq {
		ay = bq
		goto ab
	}
	br = *(*int32)(unsafe.Add(a, uint32(bp)))
	if br == 0 {
		ay = bq
		goto ab
	}
	iB = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(bp))) = iB
	ay = br
ab:
	if ay == 0 {
		goto o
	}
	ah = ay
ce:
	dL = 0
	N = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(N)+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+940))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN)+268)))
	if uint32(dO) <= uint32(dM) {
		dV = dL
		goto ac
	}
	if dO != 1 {
		goto p
	}
	if dM != 0 {
		goto p
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if iC == 0 {
		goto p
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if iD != 23 {
		goto p
	}
	bs = d + 48
	bt = 0
	if bs == bt {
		ai = bt
		goto ad
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bu == 0 {
		ai = bt
		goto ad
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	*(*int32)(unsafe.Add(a, uint32(bs))) = iE
	ai = bu
ad:
	if ai == 0 {
		goto ae
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(dP)+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(dQ)+268)))
	if iF != iG {
		goto ae
	}
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+272))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 0 {
		goto cf
	}
cg:
	iI = *(*int32)(unsafe.Add(a, uint32(N)+32))
	Fn15841(m, iI, 8977267, 109)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(N)+36))
	Fn15841(m, iK, 8977267, 110)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	Fn15841(m, N, 8977267, 111)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	Fn13347(m, ah)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	p = dP
	by = ai
	bz = dL
ch:
	iW = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if iW != 0 {
		goto o
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+940))
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(dW)+268)))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	if (bz^-1)&base.B2i32(iX != iY) != 0 {
		goto o
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+272))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dY != 0 {
		goto ci
	}
cj:
	i1 = Fn13962(m, b, p)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	if i1 == 0 {
		goto ck
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bA == 0 {
		goto af
	}
	if bA == 0 {
		goto af
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	base.MemoryCopy(m, i4+i5+12, i6, bA)
af:
	i7 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn15841(m, i7, 8977267, 109)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	Fn15841(m, i9, 8977267, 110)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	Fn15841(m, p, 8977267, 111)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	Fn13347(m, by)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	if bz != 0 {
		goto cl
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iZ
ag:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(c+44))) = ey
	kz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	u = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	if ey == 257 {
		goto cn
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+320)))
	aG = *(*int32)(unsafe.Add(a, uint32(B)+324))
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(kE)
	eB = int32(uint32(aG) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(eB)
	eC = int32(uint32(aG) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eC)
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(B)+329)))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(kF)
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+328)))
	*(*uint8)(unsafe.Add(a, uint32(u)+11)) = uint8(aG)
	*(*uint8)(unsafe.Add(a, uint32(u)+10)) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(u)+9)) = uint8(eC)
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(eD)
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(eD)
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(kG)
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(ax))) = a9
	eE = 1
	eF = *(*int32)(unsafe.Add(a, uint32(b)+940))
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(eF)+268)))
	kI = kH + eE
	*(*uint16)(unsafe.Add(a, uint32(eF)+268)) = uint16(kI)
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kK + 12
	W = eE
j:
	m.G0 = d + 320
	eN = W
	goto aa
co:
	W = 0
	goto j
c:
	if z < -1 {
		goto cc
	}
	goto co
ah:
	z = -3
	goto c
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = 257
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ew = 1
	ex = kw - ew
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = ex
	kx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ky + ew
	goto ag
g:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ev
	W = ev
	goto j
ck:
	kq = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Fn15841(m, kq, 8977267, 109)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(p)+36))
	Fn15841(m, ks, 8977267, 110)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	Fn15841(m, p, 8977267, 111)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	Fn13347(m, by)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	goto g
q:
	kd = Fn13962(m, b, d+8)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	if kd == 0 {
		goto g
	}
	if t == 0 {
		goto ai
	}
	bK = 0
	kf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+4))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	kj = m.T0[ki].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, bK, kg+bC+12, t, bK, d+4)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	if kj <= 0 {
		goto cq
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kl == t {
		goto ai
	}
	Fn14959(m)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	Fn14960(m, 8977267, 972, 8847719)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	eu = 0
	Fn13931(m, b, 47, 271, eu, eu)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	goto g
cr:
	Fn14959(m)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	Fn14960(m, 8977267, 937, 8847719)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	et = 0
	Fn13931(m, b, 10, 244, et, et)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	goto g
o:
	je = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+72))
	jg = m.T0[jf].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, d+47, i, 12, 0, d+4)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	if jg <= 0 {
		goto cs
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if ji == 20 {
		goto ct
	}
	jn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jn != 12 {
		goto cu
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	aA = 8
	d3 = d1 | d2<<(uint(aA)%32)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(d3)
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	bB = 16
	C = d4 | (d5<<(uint(aA)%32) | d6<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(i)+7)))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	bC = jr | (js<<(uint(aA)%32) | jt<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bC
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(i)+11)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(i)+10)))
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	t = ju | (jv<<(uint(aA)%32) | jw<<(uint(bB)%32))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	jx = *(*int32)(unsafe.Add(a, uint32(b)+2800))
	jy = *(*int32)(unsafe.Add(a, uint32(b+jx*40)+2824))
	if uint32(jy) < uint32(t) {
		goto cv
	}
	aB = d3 & 65535
	bD = *(*int32)(unsafe.Add(a, uint32(b)+940))
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+268)))
	if aB == d8 {
		bJ = dK
		goto aj
	}
	if d8 != 1 {
		goto cw
	}
	if aB != 0 {
		goto cx
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if jC == 0 {
		goto cy
	}
	if V&255 != 1 {
		goto cz
	}
	d9 = 1
	jD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if jD == 23 {
		bJ = d9
		goto aj
	}
	aj = d9
r:
	ak = 0
	if uint32(C) < uint32(t+bC) {
		z = ak
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+312)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+319)) = uint8(d1)
	*(*uint8)(unsafe.Add(a, uint32(d)+318)) = uint8(d2)
	jE = *(*int32)(unsafe.Add(a, uint32(bD)+272))
	ea = d + 312
	eb = *(*int32)(unsafe.Add(a, uint32(jE)))
	if eb == 0 {
		goto cA
	}
	Z = eb
cB:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if ed == ec {
		ee = ec
		goto cC
	}
	no = *(*int64)(unsafe.Add(a, uint32(Z)))
	np = *(*int64)(unsafe.Add(a, uint32(ea)))
	if no != np {
		Z = ed
		goto cB
	}
	ee = Z
cC:
	nq = *(*int64)(unsafe.Add(a, uint32(Z)))
	nr = *(*int64)(unsafe.Add(a, uint32(ea)))
	if nq == nr {
		goto cD
	}
	ef = ee
cE:
	eg = ef
cF:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(jF)+268)))
	if uint32(aB) <= uint32(bE) {
		goto A
	}
	eh = base.B2i32(t == C)
	if base.B2i32(eg != 0)&eh != 0 {
		goto A
	}
	if uint32(bE+10) < uint32(aB) {
		goto A
	}
	if bE != 0 {
		goto ak
	}
	if aj&255 != 20 {
		goto ak
	}
A:
	if t == 0 {
		goto ah
	}
	aC = t
cG:
	ei = 256
	if uint32(ei) <= uint32(aC) {
		goto cH
	}
	ej = aC
cI:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	jI = m.T0[jH].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, 0, d+48, ej, 0, d+308)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	if jI <= 0 {
		z = ak
		goto c
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d)+308))
	ek = aC - jK
	if ek != 0 {
		aC = ek
		goto cG
	}
	goto ah
ac:
	p = N
	by = ah
	bz = dV
	goto ch
cJ:
	dV = 1
	goto ac
ae:
	goto cJ
p:
	dT = *(*int32)(unsafe.Add(a, uint32(dN)+272))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if dU != 0 {
		goto cK
	}
cL:
	iP = *(*int32)(unsafe.Add(a, uint32(N)+32))
	Fn15841(m, iP, 8977267, 109)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	iR = *(*int32)(unsafe.Add(a, uint32(N)+36))
	Fn15841(m, iR, 8977267, 110)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	Fn15841(m, N, 8977267, 111)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	Fn13347(m, ah)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	bv = d + 48
	bw = 0
	if bv == bw {
		az = bw
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bx == 0 {
		az = bw
		goto al
	}
	iV = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(bv))) = iV
	az = bx
al:
	if az != 0 {
		ah = az
		goto ce
	}
	goto o
cf:
	iH = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	*(*int32)(unsafe.Add(a, uint32(dR))) = iH
	goto cg
cK:
	iO = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	*(*int32)(unsafe.Add(a, uint32(dT))) = iO
	goto cL
ci:
	i0 = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	*(*int32)(unsafe.Add(a, uint32(dX))) = i0
	goto cj
cl:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(jd)+266)) = 0
	goto cm
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	W = 0
	goto j
ct:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if jj == 1 {
		goto cp
	}
	Fn14959(m)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	Fn14960(m, 8977267, 856, 8847719)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	dZ = 0
	Fn13931(m, b, 10, 103, dZ, dZ)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto g
cu:
	Fn14959(m)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	Fn14960(m, 8977267, 870, 8847719)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	d0 = 0
	Fn13931(m, b, 10, 244, d0, d0)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto g
cv:
	Fn14959(m)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	Fn14960(m, 8977267, 886, 8847719)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	d7 = 0
	Fn13931(m, b, 47, 271, d7, d7)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	goto g
aj:
	if t == 0 {
		goto am
	}
	if uint32(C) <= uint32(t) {
		goto am
	}
	j2 = Fn13963(m, b, d+8)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	z = j2
	goto c
cw:
	aj = V
	goto r
cx:
	aj = V
	goto r
cy:
	aj = V
	goto r
cz:
	aj = V
	goto r
cA:
	eg = 0
	goto cF
cD:
	ef = Z
	goto cE
ak:
	if eh == 0 {
		goto cM
	}
	el = 17740
	em = *(*int32)(unsafe.Add(a, uint32(b)+2028))
	if uint32(em) <= uint32(el) {
		goto cN
	}
	en = em
cO:
	if uint32(en) < uint32(C) {
		z = ak
		goto c
	}
	h = Fn15839(m, 40, 8977267, 76)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	if h == 0 {
		z = ak
		goto c
	}
	if C == 0 {
		goto cP
	}
	bF = Fn15838(m, C, 8977267, 80)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	if bF == 0 {
		goto cQ
	}
	nw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = nz
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bG
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bF
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	jS = m.T0[jR].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, bG, bF, C, bG, d+308)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	if jS <= 0 {
		goto B
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d)+308))
	if jU != C {
		goto B
	}
cR:
	q = Fn13346(m, d+312, h)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if q == 0 {
		goto B
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b)+940))
	bH = *(*int32)(unsafe.Add(a, uint32(jW)+272))
	aD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if aD != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = q
	al = q
s:
	if al != 0 {
		z = -3
		goto c
	}
B:
	jX = *(*int32)(unsafe.Add(a, uint32(h)+32))
	Fn15841(m, jX, 8977267, 109)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	Fn15841(m, jZ, 8977267, 110)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	Fn15841(m, h, 8977267, 111)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	z = 0
	goto c
cH:
	ej = ei
	goto cI
cM:
	jL = Fn13963(m, b, d+8)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	z = jL
	goto c
cN:
	en = el
	goto cO
cP:
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	ns = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = nv
	goto cR
cQ:
	Fn15841(m, h, 8977267, 81)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	z = ak
	goto c
cT:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = q
	al = q
	goto s
an:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = er
	if bI == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = q
	al = q
	goto s
cV:
	aE = aD
	ep = eo
cW:
	if ep == 0 {
		goto cX
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		goto cT
	}
	T = *(*int64)(unsafe.Add(a, uint32(aF)))
	a2 = 56
	a3 = 65280
	a4 = 40
	a5 = 16711680
	a6 = 24
	a7 = 4278190080
	a8 = 8
	fM = T<<(uint(a2)%64) | T&a3<<(uint(a4)%64) | (T&a5<<(uint(a6)%64) | T&a7<<(uint(a8)%64)) | (int64(uint64(T)>>(uint(a8)%64))&a7 | int64(uint64(T)>>(uint(a6)%64))&a5 | (int64(uint64(T)>>(uint(a4)%64))&a3 | int64(uint64(T)>>(uint(a2)%64))))
	U = *(*int64)(unsafe.Add(a, uint32(q)))
	fN = U<<(uint(a2)%64) | U&a3<<(uint(a4)%64) | (U&a5<<(uint(a6)%64) | U&a7<<(uint(a8)%64)) | (int64(uint64(U)>>(uint(a8)%64))&a7 | int64(uint64(U)>>(uint(a6)%64))&a5 | (int64(uint64(U)>>(uint(a4)%64))&a3 | int64(uint64(U)>>(uint(a2)%64))))
	eq = base.B2i32(uint64(fN) < uint64(fM)) - base.B2i32(uint64(fM) < uint64(fN))
	if eq <= 0 {
		aE = aF
		ep = eq
		goto cW
	}
	bI = aE
	er = aF
	goto an
cS:
	R = *(*int64)(unsafe.Add(a, uint32(aD)))
	aV = 56
	aW = 65280
	aX = 40
	aY = 16711680
	aZ = 24
	a0 = 4278190080
	a1 = 8
	fK = R<<(uint(aV)%64) | R&aW<<(uint(aX)%64) | (R&aY<<(uint(aZ)%64) | R&a0<<(uint(a1)%64)) | (int64(uint64(R)>>(uint(a1)%64))&a0 | int64(uint64(R)>>(uint(aZ)%64))&aY | (int64(uint64(R)>>(uint(aX)%64))&aW | int64(uint64(R)>>(uint(aV)%64))))
	S = *(*int64)(unsafe.Add(a, uint32(q)))
	fL = S<<(uint(aV)%64) | S&aW<<(uint(aX)%64) | (S&aY<<(uint(aZ)%64) | S&a0<<(uint(a1)%64)) | (int64(uint64(S)>>(uint(a1)%64))&a0 | int64(uint64(S)>>(uint(aZ)%64))&aY | (int64(uint64(S)>>(uint(aX)%64))&aW | int64(uint64(S)>>(uint(aV)%64))))
	eo = base.B2i32(uint64(fL) < uint64(fK)) - base.B2i32(uint64(fK) < uint64(fL))
	if eo <= 0 {
		goto cV
	}
	bI = 0
	er = aD
	goto an
cX:
	al = 0
	goto s
cU:
	*(*int32)(unsafe.Add(a, uint32(bH))) = q
	al = q
	goto s
am:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if j4 != 0 {
		goto q
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bD)+332))
	if j5 != 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j6 == 1 {
		goto q
	}
	if V&255 != 0 {
		goto q
	}
	if d6 != 0 {
		goto C
	}
	if d5 != 0 {
		goto C
	}
	if d4 != 0 {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if es != 0 {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dK = bJ
	goto cd
C:
	goto cr
cY:
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[es].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, j7, 22, i, 12, iw, j8)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	goto cZ
ai:
	if bJ != 0 {
		goto c0
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	goto ag
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	W = bK
	goto j
c0:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+940))
	*(*int32)(unsafe.Add(a, uint32(kp)+266)) = 0
	goto c1
cn:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if ez == 0 {
		goto c2
	}
	eA = 1
	kA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[ez].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, kA, 20, u, eA, kB, kC)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	W = eA
	goto j
c2:
	W = 1
	goto j
k:
	m.G0 = X + 16
	eN = ab
	goto aa
c3:
	*(*int32)(unsafe.Add(a, uint32(eG))) = aa & 255
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = lg
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	li = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	lk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ll + 4
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = lh | (li<<8 | lj<<16)
	ab = 1
	goto k
b6:
	bL = eH
c4:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	kQ = m.T0[kP].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, X+15, bL+v, 4-bL, 0, X+8)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ <= 0 {
		goto c5
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(X)+15)))
	if eI != 22 {
		goto c6
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	k6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bO = k5 + k6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bO
	if uint32(bO) < 4 {
		bL = bO
		goto c4
	}
	goto b7
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	ab = 0
	goto k
c6:
	if eI == 20 {
		goto c7
	}
	Fn14959(m)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1588, 8615920)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	bN = 0
	Fn13931(m, b, 10, 133, bN, bN)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	ab = bN
	goto k
c7:
	kS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if kS != 0 {
		goto ao
	}
	kT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if kT != 1 {
		goto ao
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if kU == 1 {
		goto c8
	}
ao:
	Fn14959(m)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1567, 8615920)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	bM = 0
	Fn13931(m, b, 10, 103, bM, bM)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	ab = bM
	goto k
c8:
	kY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if kY == 0 {
		goto c9
	}
da:
	eJ = 257
	*(*int32)(unsafe.Add(a, uint32(eG))) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	eK = 1
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = eJ
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = k1
	ab = eK
	goto k
c9:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if kZ&8 != 0 {
		ab = 0
		goto k
	}
	goto da
i:
	goto c3
b8:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aa = k8
	goto i
b9:
	lm = *(*int32)(unsafe.Add(a, uint32(as)))
	if lm != 0 {
		goto db
	}
	eO = 4097
dc:
	m.T0[bo].(func(*base.Module, int32, int32, int32))(m, in, eO, 1)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	goto ca
db:
	eO = 8193
	goto dc
cb:
	Fn14959(m)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	Fn14960(m, 8979937, 638, 8818391)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	eP = 0
	Fn13931(m, b, 47, 152, eP, eP)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
bP:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+604))
	if lA == 257 {
		bU = bR
		goto D
	}
	lB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eQ = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(eQ))))
	if lC != 20 {
		goto ap
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(lD)+116))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eR != 0 {
		goto dd
	}
	eS = 24
de:
	lE = *(*int32)(unsafe.Add(a, uint32(bS+eS)))
	if eR != 0 {
		goto df
	}
	eT = 28
dg:
	lF = *(*int32)(unsafe.Add(a, uint32(bS+eT)))
	lG = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	eU = m.T0[lG].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, lE, lF, b+468)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = eU
	if eU != 0 {
		goto ap
	}
	e0 = 0
dh:
	fo = e0
	goto b0
aq:
	e0 = eZ
	goto dh
D:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = bU
	eZ = 1
	goto aq
ap:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lI = base.B2i32(bT == 256)
	if bT == 256 {
		goto di
	}
	eV = 0
dj:
	if bT == 256 {
		goto dk
	}
	eW = bR + 12
dl:
	lJ = Fn13358(m, b, eQ+eV, eW)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	if lJ == 0 {
		eZ = 0
		goto aq
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+944))
	if eY == 0 {
		bU = eX
		goto D
	}
	lL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[eY].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, lL, 22, lN, eX+12, lO, lP)
	a = m.M
	lQ = m.ExcPending
	if lQ != 0 {
		goto a
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bU = lR
	goto D
dd:
	eS = 16
	goto de
df:
	eT = 20
	goto dg
di:
	eV = 12
	goto dj
dk:
	eW = bR
	goto dl
Y:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = fn
	aM = fn
	goto z
bQ:
	lU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(aH))) = lU
	goto bZ
bR:
	aJ = e2
	e3 = e1
dm:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+176))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = 16384
	if uint32(e5) <= uint32(aJ) {
		goto dn
	}
	bV = aJ
do:
	e6 = bV + e3 + 4
	lZ = Fn14435(m, e4, e6)
	a = m.M
	l2 = m.ExcPending
	if l2 != 0 {
		goto a
	}
	if lZ != 0 {
		goto dp
	}
dq:
	Fn14959(m)
	a = m.M
	l3 = m.ExcPending
	if l3 != 0 {
		goto a
	}
	Fn14960(m, 8987079, 1672, 8411527)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	bW = 0
	Fn13931(m, b, 80, 524295, bW, bW)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	aM = bW
	goto z
dr:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	e8 = l7 + e7
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e8
	e9 = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	mb = m.T0[ma].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, 22, e9, e8+l8, bV, e9, aI+12)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if mb <= 0 {
		goto ds
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	md = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fc = fb + md
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fc
	fd = aJ - fb
	if fd != 0 {
		aJ = fd
		e3 = fc
		goto dm
	}
	goto bS
dn:
	bV = e5
	goto do
dp:
	e7 = lX - lY
	if uint32(e7) <= uint32(e6) {
		goto dr
	}
	goto dq
ds:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(aH))) = fa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 3
	aM = fa
	goto z
bT:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(mh)+116))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fe != 0 {
		goto dt
	}
	ff = 24
du:
	mi = *(*int32)(unsafe.Add(a, uint32(bX+ff)))
	if fe != 0 {
		goto dv
	}
	fg = 28
dw:
	mj = *(*int32)(unsafe.Add(a, uint32(bX+fg)))
	mk = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	fh = m.T0[mk].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, mi, mj, b+468)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = fh
	if fh == 0 {
		goto Y
	}
	goto bU
dt:
	ff = 16
	goto du
dv:
	fg = 20
	goto dw
bV:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+604))
	aK = mo
	goto x
bW:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	b0 = mq
	b1 = mp
	goto X
bX:
	mu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+948))
	m.T0[fl].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, 0, mu, 22, mw, fk+4, lV, mx)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+180))
	fm = mz
	goto bY
b1:
	Fn14959(m)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	Fn14960(m, 8979937, 670, 8818391)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	fr = 0
	Fn13931(m, b, 80, 786691, fr, fr)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
b2:
	Fn14959(m)
	a = m.M
	mF = m.ExcPending
	if mF != 0 {
		goto a
	}
	Fn14960(m, 8979937, 674, 8818391)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	fs = 0
	Fn13931(m, b, 80, 786691, fs, fs)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
b4:
	*(*int32)(unsafe.Add(a, uint32(g8))) = 4
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	goto l
b3:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mK != 0 {
		goto dx
	}
dy:
	Fn14959(m)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	Fn14960(m, 8979937, 685, 8818391)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	ft = 0
	Fn13931(m, b, 80, 256, ft, ft)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
dx:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mL == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	goto dy
bO:
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	goto l
bN:
	mR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if mR != 0 {
		goto dz
	}
dA:
	Fn14959(m)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	Fn14960(m, 8979937, 709, 8818391)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
	fv = 0
	Fn13931(m, b, 80, 256, fv, fv)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	D = b
	E = e
	F = 0
	G = c
	H = f
	I = g
	goto e
dz:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if mS == 1 {
		j = b
		k = e
		l = c
		n = f
		o = g
		goto b
	}
	goto dA
a7:
	na = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(fy))) = na
	goto a8
a9:
	b5 = aO
dB:
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	nb = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	if nb == 0 {
		goto E
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if fz == 0 {
		goto E
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	nc = *(*int32)(unsafe.Add(a, uint32(b)+2732))
	if fA == nc {
		goto E
	}
	nd = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	ne = m.T0[nd].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
E:
	Fn13960(m, aP)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	Fn13347(m, b5)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = *(*int32)(unsafe.Add(a, uint32(b)+940))
	fB = *(*int32)(unsafe.Add(a, uint32(ni)+276))
	aQ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if aQ != 0 {
		goto dC
	}
dD:
	if aQ != 0 {
		b5 = aQ
		goto dB
	}
	goto ba
dC:
	nj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(fB))) = nj
	goto dD
aB:
	fC = 8194
	goto aC
}
func Fn19853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, O, s, j, t, P, Q, R, S, T, U, V, W, u, b, X int32
	var k, v, Y, w, Z, aa, ab, ac, l, ad, ae, af, ag, ah, x, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var y, az, aA, z, A, i, B, n, aB, C, D, aC, E, o, p, aD int32
	var d, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, F, aV, G, e, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, q, bd, r, H, f, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, I, bv, bw int32
	var c, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, J, bP, bQ, K, bR, g, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, h, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, L, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = T, aa, at, av, aP, aR, a7, a9, bp, br, bI, bK, b3, b5, ck, cm
	_, _ = cC, cE
	N = m.G0
	m.G0 = N - 32
	O = m.G0
	if O < 0 {
		goto C
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 0 {
		goto D
	}
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	switch W {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if y == 0 {
		goto b
	}
	Fn20320(m, l0, y, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto h
	}
	bd = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if 0 < bd {
		goto H
	}
	c = q
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bx) <= uint32(c) {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(by) <= uint32(c) {
		goto J
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(bA) {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
d:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bO != 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if J == 0 {
		goto l
	}
	Fn20066(m, l0, J)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bQ != 0 {
		goto h
	}
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(l1)+34)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if bR != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = 0
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto e
	}
	if l0 == 0 {
		goto m
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bS) <= uint32(g) {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bT) <= uint32(g) {
		goto K
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(g) < uint32(bV) {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(g))) = bW
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		goto f
	}
	if l0 == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(b9) <= uint32(h) {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ca) <= uint32(h) {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(h) < uint32(cc) {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(h))) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = h
f:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if L != 0 {
		goto M
	}
N:
	if l0 == 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(cr) <= uint32(l1) {
		goto r
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(cs) <= uint32(l1) {
		goto O
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(cu) {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = cv
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
i:
	cI = m.G0
	m.G0 = cI + 32
	return
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	j = s
P:
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if P != 0 {
		goto s
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if Q == 1 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)+24))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = Fn20100(m, R+24, S, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
s:
	Fn20259(m, l0, j)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		j = t
		goto P
	}
	goto E
a:
	return
G:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aA != 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = A
	if z == A {
		goto t
	}
	i = z
Q:
	B = *(*int32)(unsafe.Add(a, uint32(i)+24))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)+412))
	*(*int32)(unsafe.Add(a, uint32(n)+412)) = i
	C = aB
S:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	if B != 0 {
		i = B
		goto Q
	}
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if D == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if 0 < aC {
		goto T
	}
	e = D
U:
	if l0 == 0 {
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aW) <= uint32(e) {
		goto v
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aX) <= uint32(e) {
		goto V
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(e) < uint32(aZ) {
		goto v
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
	goto b
F:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if u == 0 {
		goto b
	}
	b = u
W:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X != 0 {
		goto w
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v != 0 {
		goto X
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if k != 0 {
		goto Y
	}
	w = b
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aa = Fn20100(m, Y+56, Z, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = ac
aa:
	if l == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ad
w:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn20289(m, l0, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn20289(m, l0, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ai) <= uint32(b) {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aj) <= uint32(b) {
		goto ab
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(al) {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
j:
	if x != 0 {
		b = x
		goto W
	}
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	l = k
	goto aa
Y:
	w = k
	goto Z
x:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if an != 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, _consts[47]))
	if ap != 0 {
		goto ad
	}
ae:
	ax = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ax].(func(*base.Module, int32))(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
ab:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto j
ac:
	Fn19856(m, l0, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
ad:
	aq = *(*int32)(unsafe.Add(a, _consts[49]))
	ar = m.T0[aq].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = 25702016
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = au - ar
	av = 25702052
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aw - 1
	goto ae
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	C = 0
	goto S
T:
	E = 0
	o = E
	p = E
af:
	if o == 1 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	d = *(*int32)(unsafe.Add(a, uint32(aD+p)))
	if d == 0 {
		goto c
	}
	if l0 == 0 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aE) <= uint32(d) {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aF) <= uint32(d) {
		goto ag
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(aH) {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
c:
	F = o + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if F < aV {
		o = F
		p = p + 4
		goto af
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if G == 0 {
		goto b
	}
	e = G
	goto U
y:
	aL = *(*int32)(unsafe.Add(a, _consts[47]))
	if aL != 0 {
		goto ah
	}
ai:
	aT = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[aT].(func(*base.Module, int32))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto c
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aJ == 0 {
		goto y
	}
	Fn19856(m, l0, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto c
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto c
ah:
	aM = *(*int32)(unsafe.Add(a, _consts[49]))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 25702016
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aQ - aN
	aR = 25702052
	aS = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aS - 1
	goto ai
u:
	a3 = *(*int32)(unsafe.Add(a, _consts[47]))
	if a3 != 0 {
		goto aj
	}
ak:
	bb = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[bb].(func(*base.Module, int32))(m, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
v:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if a1 == 0 {
		goto u
	}
	Fn19856(m, l0, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
V:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	goto b
aj:
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = 25702016
	a8 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = a8 - a5
	a9 = 25702052
	ba = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ba - 1
	goto ak
H:
	r = q
	H = 0
al:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
		goto g
	}
	if l0 == 0 {
		goto A
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(be) <= uint32(f) {
		goto B
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(bf) <= uint32(f) {
		goto am
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(f) < uint32(bh) {
		goto B
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
g:
	I = H + 1
	bv = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
	if I < bv {
		r = r + 12
		H = I
		goto al
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = bw
	goto I
A:
	bl = *(*int32)(unsafe.Add(a, _consts[47]))
	if bl != 0 {
		goto an
	}
ao:
	bt = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[bt].(func(*base.Module, int32))(m, f)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	goto g
B:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bj == 0 {
		goto A
	}
	Fn19856(m, l0, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto g
am:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	goto g
an:
	bm = *(*int32)(unsafe.Add(a, _consts[49]))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 25702016
	bq = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bq - bn
	br = 25702052
	bs = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bs - 1
	goto ao
k:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bC != 0 {
		goto ap
	}
	if c == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, _consts[47]))
	if bE != 0 {
		goto aq
	}
ar:
	bM = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[bM].(func(*base.Module, int32))(m, c)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto d
J:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto d
ap:
	Fn19856(m, l0, c)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto d
aq:
	bF = *(*int32)(unsafe.Add(a, _consts[49]))
	bG = m.T0[bF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = 25702016
	bJ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bJ - bG
	bK = 25702052
	bL = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = bL - 1
	goto ar
m:
	bZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if bZ != 0 {
		goto as
	}
at:
	b7 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[b7].(func(*base.Module, int32))(m, g)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto e
n:
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bX == 0 {
		goto m
	}
	Fn19856(m, l0, g)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto e
K:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = g
	goto e
as:
	b0 = *(*int32)(unsafe.Add(a, _consts[49]))
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = 25702016
	b4 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = b4 - b1
	b5 = 25702052
	b6 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = b6 - 1
	goto at
o:
	cg = *(*int32)(unsafe.Add(a, _consts[47]))
	if cg != 0 {
		goto au
	}
av:
	co = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[co].(func(*base.Module, int32))(m, h)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto f
p:
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ce == 0 {
		goto o
	}
	Fn19856(m, l0, h)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	goto f
L:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = h
	goto f
au:
	ch = *(*int32)(unsafe.Add(a, _consts[49]))
	ci = m.T0[ch].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	ck = 25702016
	cl = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cl - ci
	cm = 25702052
	cn = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = cn - 1
	goto av
M:
	Fn20066(m, l0, L)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto N
q:
	cy = *(*int32)(unsafe.Add(a, _consts[47]))
	if cy != 0 {
		goto aw
	}
ax:
	cG = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[cG].(func(*base.Module, int32))(m, l1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto i
r:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cw == 0 {
		goto q
	}
	Fn19856(m, l0, l1)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto i
O:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ct
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto i
aw:
	cz = *(*int32)(unsafe.Add(a, _consts[49]))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = 25702016
	cD = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = cD - cA
	cE = 25702052
	cF = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = cF - 1
	goto ax
}
func Fn19857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, h, b, f, g, i, p, e, q, r, s, j, t, u, d int32
	var v, w, x, k, y, z, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, l, Q, c, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	_, _, _, _ = J, L, ad, af
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h&8454144 != 0 {
		c = l1
		goto b
	}
	b = l1
	f = h
	g = l1 + 4
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != 0 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f&4096 != 0 {
		goto k
	}
	if e != 0 {
		goto l
	}
	j = f
m:
	if j&16777216 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn20321(m, l0, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto n
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v == 178 {
		goto o
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if w&8 != 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if x&8 != 0 {
		goto f
	}
	k = d + 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(y) <= uint32(b) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(z) <= uint32(b) {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(B) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
e:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l&8454144 == 0 {
		b = d
		f = l
		g = k
		goto i
	}
	c = d
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if R&8 == 0 {
		goto q
	}
d:
	aj = m.G0
	m.G0 = aj + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn19857(m, l0, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = b
	goto b
j:
	Fn19857(m, l0, i)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto c
	}
a:
	return
k:
	if e == 0 {
		goto c
	}
	Fn20320(m, l0, e, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
l:
	Fn20066(m, l0, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	j = s
	goto m
n:
	c = b
	goto b
o:
	c = b
	goto b
f:
	goto r
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if D != 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	if F != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[O].(func(*base.Module, int32))(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto e
s:
	Fn19856(m, l0, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
t:
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25702016
	K = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = K - H
	L = 25702052
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = N - 1
	goto u
q:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(S) <= uint32(c) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(T) <= uint32(c) {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(c) < uint32(V)) {
		W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(c))) = W
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
		goto d
	}
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	if Z != 0 {
		goto y
	}
z:
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
w:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto d
x:
	Fn19856(m, l0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
y:
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ag - 1
	goto z
}
func Fn20066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, c, d, e, k, b, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, f, g, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int32
	_, _, _, _ = x, z, P, R
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = l1 + 8
	d = j + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto h
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(l) <= uint32(b) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(n) <= uint32(b) {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(p) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	f = 1
	g = d - f
	if f < g {
		c = c + 16
		d = g
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(D) <= uint32(l1) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(E) <= uint32(l1) {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(G) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
c:
	V = m.G0
	m.G0 = V + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn19857(m, l0, e)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto i
	}
a:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if r != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[47]))
	if t != 0 {
		goto m
	}
n:
	B = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
l:
	Fn19856(m, l0, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
m:
	u = *(*int32)(unsafe.Add(a, _consts[49]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25702016
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = y - v
	z = 25702052
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = A - 1
	goto n
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if I != 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, _consts[47]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[T].(func(*base.Module, int32))(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	goto c
o:
	Fn19856(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
p:
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25702016
	Q = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = Q - N
	R = 25702052
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = S - 1
	goto q
}
func Fn20259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, e, g, b, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, c, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	_, _, _, _, _, _ = t, v, L, O, ad, af
	d = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if d != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if e != 0 {
		goto m
	}
n:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(b) {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(b) {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(k) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+55)))
	if z&16 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if c == 0 {
		goto c
	}
	if l0 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(A) <= uint32(c) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(B) <= uint32(c) {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(D) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(S) <= uint32(l1) {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(T) <= uint32(l1) {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(V) {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
k:
	Fn19857(m, l0, d)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto l
	}
a:
	return
m:
	Fn20066(m, l0, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto n
e:
	p = *(*int32)(unsafe.Add(a, _consts[47]))
	if p != 0 {
		goto r
	}
s:
	x = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if n == 0 {
		goto e
	}
	Fn19856(m, l0, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
r:
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = 25702016
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = u - r
	v = 25702052
	w = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = w - 1
	goto s
j:
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	if Z != 0 {
		goto t
	}
u:
	ah = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ah].(func(*base.Module, int32))(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	return
c:
	if l0 == 0 {
		goto j
	}
	goto d
g:
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	if H != 0 {
		goto v
	}
w:
	Q = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if F == 0 {
		goto g
	}
	Fn19856(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
p:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto d
v:
	I = *(*int32)(unsafe.Add(a, _consts[49]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = P - 1
	goto w
i:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if X == 0 {
		goto j
	}
	Fn19856(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
q:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
t:
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ag - 1
	goto u
}
func Fn20289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, i, d, j, e, k, f, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	_, _ = y, A
	if l1 != 0 {
		goto d
	}
e:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20319(m, l0, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if f != 0 {
		goto l
	}
m:
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(l1) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(o) <= uint32(l1) {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(q) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
a:
	return
f:
	Fn19857(m, l0, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto g
h:
	Fn20066(m, l0, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto i
j:
	Fn20320(m, l0, e, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto k
l:
	Fn19857(m, l0, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto m
b:
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if u != 0 {
		goto o
	}
p:
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if s == 0 {
		goto b
	}
	Fn19856(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
o:
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = B - 1
	goto p
}
func Fn20319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, g, l, h, b, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, H, I, c, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, j, ab, d, n, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, e int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, f, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, o, a5, i, a6, a7, p, a8, k, a9, ba, bb int32
	var q, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt int32
	_, _, _, _, _, _, _, _, _, _, _, _ = D, F, V, X, ao, aq, aG, aI, aY, a0, bo, bq
	if l1 != 0 {
		goto q
	}
r:
	return
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		goto s
	}
t:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(bd) <= uint32(l1) {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(be) <= uint32(l1) {
		goto u
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(bg) {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
s:
	g = l1 + 52
	l = 0
v:
	h = g - 44
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(s) <= uint32(b) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(t) <= uint32(b) {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(v) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
d:
	c = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if c == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(J) <= uint32(c) {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(K) <= uint32(c) {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(N) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
e:
	j = h + 13
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ab&4 != 0 {
		goto y
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g-29))))
	if au&1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(av) <= uint32(e) {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aw) <= uint32(e) {
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(e) < uint32(ay) {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
b:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aM&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if f == 0 {
		goto c
	}
	if l0 == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(aN) <= uint32(f) {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aO) <= uint32(f) {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(f) < uint32(aQ) {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = f
c:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if a4&8 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if o == 0 {
		goto l
	}
	Fn20066(m, l0, o)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if i == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if a6 == 0 {
		goto B
	}
C:
	Fn19853(m, l0, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
m:
	k = *(*int32)(unsafe.Add(a, uint32(h+40)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(h+14))))
	if a9&8 != 0 {
		goto D
	}
	if k == 0 {
		goto n
	}
	Fn19857(m, l0, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
n:
	q = l + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < bc {
		g = g + 48
		l = q
		goto v
	}
	goto t
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if x != 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if z != 0 {
		goto F
	}
G:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
w:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto d
E:
	Fn19856(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
F:
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25702016
	E = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = E - B
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = G - 1
	goto G
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if P != 0 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, _consts[47]))
	if R != 0 {
		goto I
	}
J:
	Z = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[Z].(func(*base.Module, int32))(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto e
H:
	Fn19856(m, l0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto e
I:
	S = *(*int32)(unsafe.Add(a, _consts[49]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = 25702016
	W = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = W - T
	X = 25702052
	Y = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = Y - 1
	goto J
y:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if n != 0 {
		goto K
	}
L:
	if l0 == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ad) <= uint32(d) {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(ae) <= uint32(d) {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(d) < uint32(ag) {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = d
	goto b
K:
	Fn20320(m, l0, n, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto L
o:
	ak = *(*int32)(unsafe.Add(a, _consts[47]))
	if ak != 0 {
		goto N
	}
O:
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[as].(func(*base.Module, int32))(m, d)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ai == 0 {
		goto o
	}
	Fn19856(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
M:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	goto b
N:
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	am = m.T0[al].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 25702016
	ap = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = ap - am
	aq = 25702052
	ar = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = ar - 1
	goto O
i:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aA != 0 {
		goto P
	}
	aC = *(*int32)(unsafe.Add(a, _consts[47]))
	if aC != 0 {
		goto Q
	}
R:
	aK = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[aK].(func(*base.Module, int32))(m, e)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	goto b
P:
	Fn19856(m, l0, e)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
Q:
	aD = *(*int32)(unsafe.Add(a, _consts[49]))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 25702016
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aH - aE
	aI = 25702052
	aJ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = aJ - 1
	goto R
j:
	aU = *(*int32)(unsafe.Add(a, _consts[47]))
	if aU != 0 {
		goto S
	}
T:
	a2 = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[a2].(func(*base.Module, int32))(m, f)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto c
k:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aS == 0 {
		goto j
	}
	Fn19856(m, l0, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto c
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	goto c
S:
	aV = *(*int32)(unsafe.Add(a, _consts[49]))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = 25702016
	aZ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aZ - aW
	a0 = 25702052
	a1 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = a1 - 1
	goto T
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	p = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p
	if p != 0 {
		goto m
	}
	goto C
D:
	Fn19858(m, l0, k)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	goto n
f:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if bi != 0 {
		goto U
	}
	bk = *(*int32)(unsafe.Add(a, _consts[47]))
	if bk != 0 {
		goto V
	}
W:
	bs = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[bs].(func(*base.Module, int32))(m, l1)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	goto r
u:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
U:
	Fn19856(m, l0, l1)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
V:
	bl = *(*int32)(unsafe.Add(a, _consts[49]))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 25702016
	bp = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = bp - bm
	bq = 25702052
	br = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = br - 1
	goto W
}
func Fn20320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, b, j, k, l, z, A, B, n, C, o, D, p, E, q int32
	var F, r, G, c, H, e, s, I, t, J, K, L, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, aa, ab, u, f, v, ac, w int32
	var d, g, h, ad, i, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av int32
	_, _, _, _ = W, Y, ap, ar
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	av = m.G0
	m.G0 = av + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l1
	j = base.B2i32(l2 == 0)
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto k
	}
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn20319(m, l0, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if o != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if p != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		goto s
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r != 0 {
		goto u
	}
v:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if c == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < H {
		goto w
	}
x:
	if l0 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(K) <= uint32(c) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(L) <= uint32(c) {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(O) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u != 0 {
		goto z
	}
A:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w != 0 {
		goto B
	}
C:
	if j != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ae) <= uint32(b) {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(af) <= uint32(b) {
		goto D
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(ah) {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
c:
	if k != 0 {
		b = k
		j = 0
		goto j
	}
	goto i
k:
	Fn20066(m, l0, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto l
	}
a:
	return
m:
	Fn19857(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto n
o:
	Fn20066(m, l0, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto p
q:
	Fn19857(m, l0, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto r
s:
	Fn20066(m, l0, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto t
u:
	Fn19857(m, l0, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto v
w:
	e = c + 12
	s = 0
E:
	Fn20322(m, l0, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = s + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if t < J {
		e = e + 24
		s = t
		goto E
	}
	goto x
d:
	S = *(*int32)(unsafe.Add(a, _consts[47]))
	if S != 0 {
		goto F
	}
G:
	aa = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if Q == 0 {
		goto d
	}
	Fn19856(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
y:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto b
F:
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = Z - 1
	goto G
z:
	f = u
H:
	v = *(*int32)(unsafe.Add(a, uint32(f)+36))
	Fn20321(m, l0, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto H
	}
	goto A
B:
	d = w
I:
	g = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if g != 0 {
		goto J
	}
	i = d
K:
	if i != 0 {
		d = i
		goto I
	}
	goto C
J:
	h = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = ad
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = g
	goto M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if aj != 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, _consts[47]))
	if al != 0 {
		goto O
	}
P:
	at = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[at].(func(*base.Module, int32))(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
D:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto c
N:
	Fn19856(m, l0, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
O:
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25702016
	aq = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = aq - an
	ar = 25702052
	as = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = as - 1
	goto P
}
func Fn20321(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, k, g, l, h, n, i, o, j, p, b, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, c, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	_, _, _, _, _, _ = B, D, T, V, ak, am
	if l1 != 0 {
		goto j
	}
k:
	return
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f != 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h != 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if i != 0 {
		goto t
	}
u:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j != 0 {
		goto v
	}
w:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto b
	}
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(q) <= uint32(b) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(r) <= uint32(b) {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(t) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto y
	}
z:
	if l0 == 0 {
		goto f
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(Z) <= uint32(l1) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(aa) <= uint32(l1) {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(ac) {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
	return
l:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = d
	goto C
n:
	Fn19857(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto o
	}
a:
	return
p:
	Fn20066(m, l0, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto q
r:
	Fn20066(m, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto s
t:
	Fn19857(m, l0, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto u
v:
	Fn19857(m, l0, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto w
d:
	x = *(*int32)(unsafe.Add(a, _consts[47]))
	if x != 0 {
		goto D
	}
E:
	F = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if v == 0 {
		goto d
	}
	Fn19856(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
x:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
D:
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = E - 1
	goto E
f:
	ag = *(*int32)(unsafe.Add(a, _consts[47]))
	if ag != 0 {
		goto F
	}
G:
	ao = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ao].(func(*base.Module, int32))(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto k
y:
	if l0 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(H) <= uint32(c) {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(I) <= uint32(c) {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(c) < uint32(K) {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = c
	goto c
h:
	P = *(*int32)(unsafe.Add(a, _consts[47]))
	if P != 0 {
		goto I
	}
J:
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto z
i:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if N == 0 {
		goto h
	}
	Fn19856(m, l0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	goto c
I:
	Q = *(*int32)(unsafe.Add(a, _consts[49]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25702016
	U = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = U - R
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = W - 1
	goto J
g:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if ae == 0 {
		goto f
	}
	Fn19856(m, l0, l1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return
A:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return
F:
	ah = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25702016
	al = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = al - ai
	am = 25702052
	an = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = an - 1
	goto G
}
func Fn20322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, b, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	_, _ = s, u
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		goto h
	}
i:
	return
d:
	Fn20066(m, l0, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		goto e
	}
a:
	return
f:
	Fn20320(m, l0, d, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	goto g
h:
	if l0 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(g) <= uint32(b) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(h) <= uint32(b) {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(j) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[47]))
	if o != 0 {
		goto k
	}
l:
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto i
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if l == 0 {
		goto b
	}
	Fn19856(m, l0, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	return
k:
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = 25702016
	t = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = t - q
	u = 25702052
	v = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[51])) = v - 1
	goto l
}
func Fn22748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d4, ij, b, ik, il, u, d5, d6, d7, v, ay, d8, l, az, n, d9 int32
	var w, o, ea, x, p, im, aA, in, aB, io, aC, ip, aD, aE, iq, ir int32
	var is, y, aF, aG, q, eb, ec, ed, z, aH, ee, r, ef, eg, eh, A int32
	var aI, ei, s, ej, ek, el, aJ, aK, em, en, B, eo, Q, R, S, T int32
	var it, U, iu, ep, iv, V, aL, aM, W, iw, X, ix, C, f, iy, D int32
	var eq, iz, E, aN, iA, F, er, es, t, h, et, eu, ev, aO, iB, iC int32
	var iD, d, aP, ew, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, c, iE, cU, i, iF, cV, iG, cW, G, ex, e, cX int32
	var iH, ey, ez, eA, cY, eB, H, eC, eD, Y, eE, cZ, iI, eF, eG, eH int32
	var c0, eI, I, eJ, eK, Z, eL, c1, iJ, eM, eN, eO, c2, eP, J, eQ int32
	var eR, aa, eS, c3, iK, eT, eU, eV, c4, eW, K, eX, eY, ab, eZ, c5 int32
	var iL, e0, e1, e2, c6, e3, L, e4, e5, ac, e6, c7, iM, e7, e8, e9 int32
	var c8, fa, N, fb, fc, ad, fd, c9, iN, fe, ff, fg, da, fh, ae, fi int32
	var fj, db, fk, dc, iO, fl, fm, fn, dd, fo, fp, fq, fr, O, fs, de int32
	var iP, ft, fu, fv, df, fw, fx, fy, af, fz, dg, iQ, fA, fB, fC, dh int32
	var fD, fE, fF, ag, fG, di, iR, fH, fI, fJ, dj, fK, fL, fM, ah, fN int32
	var dk, iS, fO, fP, fQ, dl, fR, fS, fT, ai, fU, dm, iT, fV, fW, fX int32
	var dn, fY, fZ, f0, aj, f1, do, iU, f2, f3, f4, dp, f5, f6, f7, ak int32
	var f8, dq, iV, f9, ga, gb, dr, gc, gd, ge, ds, gf, dt, iW, gg, gh int32
	var gi, du, gj, gk, gl, gm, P, gn, dv, iX, gp, gq, gr, dw, gs, gt int32
	var gu, al, gv, dx, iY, gw, gx, gy, dy, gz, gA, gB, am, gC, dz, iZ int32
	var gD, gE, gF, dA, gG, gH, gI, an, gJ, dB, i0, gK, gL, gM, dC, gN int32
	var gO, gP, ao, gQ, dD, i1, gR, gS, gT, dE, gU, gV, gW, ap, gX, dF int32
	var i2, gY, gZ, g0, dG, g1, g2, g3, aq, g4, dH, i3, g5, g6, g7, dI int32
	var g8, g9, ha, dJ, hb, dK, i4, hc, hd, he, dL, hf, hg, hh, ar, hi int32
	var dM, i5, hj, hk, hl, dN, hm, hn, ho, as, hp, dO, i6, hq, hr, hs int32
	var dP, ht, hu, hv, at, hw, dQ, i7, hx, hy, hz, dR, hA, hB, hC, au int32
	var hD, dS, i8, hE, hF, hG, dT, hH, hI, hJ, av, hK, dU, i9, hL, hM int32
	var hN, dV, hO, hP, hQ, aw, hR, dW, ja, hS, hT, hU, dX, hV, hW, hX int32
	var ax, hY, dY, jb, hZ, h0, h1, dZ, h2, h3, h4, d0, h5, d1, jc, h6 int32
	var h7, h8, d2, h9, ia, ib, ic, id, ie, g, d3, jd, k, je, j, jf int32
	var jg, jh, ji, jj, jk, jl, ig, jm, jn, jo, jp, jq, jr, js, jt, ju int32
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, ih int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var ii int32
	d4 = 0
	ij = m.G0
	b = ij - 1280
	m.G0 = b
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if u <= d4 {
		goto a
	}
	d5 = 3
	d6 = l3 << (uint(d5) % 32)
	d7 = 28
	v = d6 | d7
	ay = 224
	d8 = 4
	l = d6&ay | d8
	az = 1
	n = 2
	d9 = l2 << (uint(n) % 32)
	w = d9 | 30
	o = d9&ay | n
	ea = l1 << (uint(d5) % 32)
	x = ea | d7
	p = ea&ay | d8
	im = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aA = im << (uint(n) % 32)
	in = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[52])))
	aB = *(*int32)(unsafe.Add(a, uint32(in<<(uint(n)%32))+uint32(_consts[53])))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[54])))
	aC = *(*int32)(unsafe.Add(a, uint32(io<<(uint(n)%32))+uint32(_consts[53])))
	ip = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	aD = *(*int32)(unsafe.Add(a, uint32(ip<<(uint(n)%32))+uint32(_consts[53])))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	iq = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	is = *(*int32)(unsafe.Add(a, uint32(aE)))
	y = d4
	aF = 2147483647
	aG = b + 256
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y+is))))
	if uint32(q) < uint32(p) {
		goto g
	}
	if uint32(x) < uint32(q) {
		goto h
	}
	if uint32(int32(uint32(x+p)>>(uint(az)%32))) < uint32(q) {
		goto i
	}
	ed = x
j:
	z = 0
	aH = ed
b:
	ee = (q - aH) * aD
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y+ir))))
	if uint32(r) < uint32(o) {
		goto k
	}
	if uint32(w) < uint32(r) {
		goto l
	}
	if uint32(int32(uint32(w+o)>>(uint(az)%32))) < uint32(r) {
		goto m
	}
	eh = w
n:
	A = z
	aI = eh
c:
	ei = (r - aI) * aC
	s = int32(*(*uint8)(unsafe.Add(a, uint32(y+iq))))
	if uint32(s) < uint32(l) {
		goto o
	}
	if uint32(v) < uint32(s) {
		goto p
	}
	if uint32(int32(uint32(v+l)>>(uint(az)%32))) < uint32(s) {
		goto q
	}
	el = v
r:
	aJ = A
	aK = el
d:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ
	em = (s - aK) * aB
	en = ei*ei + ee*ee + em*em
	if en < aF {
		goto s
	}
	B = aF
t:
	eo = y + 1
	if u != eo {
		y = eo
		aF = B
		aG = aG + 4
		goto f
	}
	Q = 0
	if u != 1 {
		goto u
	}
	aM = Q
	W = Q
v:
	iw = *(*int32)(unsafe.Add(a, uint32(b+256+aM<<2)))
	if B < iw {
		X = W
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+W))) = uint8(aM)
	X = W + 1
e:
	if X <= 0 {
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	C = 2
	f = ix << (uint(C) % 32)
	iy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	D = *(*int32)(unsafe.Add(a, uint32(iy<<(uint(C)%32))+uint32(_consts[53])))
	eq = 4
	iz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
	E = *(*int32)(unsafe.Add(a, uint32(iz<<(uint(C)%32))+uint32(_consts[53])))
	aN = 3
	iA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	F = *(*int32)(unsafe.Add(a, uint32(iA<<(uint(C)%32))+uint32(_consts[53])))
	er = 7
	es = F * F << (uint(er) % 32)
	t = E * E << 5
	h = D * D << (uint(er) % 32)
	et = D << (uint(aN) % 32)
	eu = E << (uint(C) % 32)
	ev = F << (uint(aN) % 32)
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	iC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(aO)))
	d = 2147483647
	aP = d
	ew = X
	aQ = b
	aR = d
	aS = d
	aT = d
	aU = d
	aV = d
	aW = d
	aX = d
	aY = d
	aZ = d
	a0 = d
	a1 = d
	a2 = d
	a3 = d
	a4 = d
	a5 = d
	a6 = d
	a7 = d
	a8 = d
	a9 = d
	ba = d
	bb = d
	bc = d
	bd = d
	be = d
	bf = d
	bg = d
	bh = d
	bi = d
	bj = d
	bk = d
	bl = d
	bm = d
	bn = d
	bo = d
	bp = d
	bq = d
	br = d
	bs = d
	bt = d
	bu = d
	bv = d
	bw = d
	bx = d
	by = d
	bz = d
	bA = d
	bB = d
	bC = d
	bD = d
	bE = d
	bF = d
	bG = d
	bH = d
	bI = d
	bJ = d
	bK = d
	bL = d
	bM = d
	bN = d
	bO = d
	bP = d
	bQ = d
	bR = d
	bS = d
	bT = d
	bU = d
	bV = d
	bW = d
	bX = d
	bY = d
	bZ = d
	b0 = d
	b1 = d
	b2 = d
	b3 = d
	b4 = d
	b5 = d
	b6 = d
	b7 = d
	b8 = d
	b9 = d
	ca = d
	cb = d
	cc = d
	cd = d
	ce = d
	cf = d
	cg = d
	ch = d
	ci = d
	cj = d
	ck = d
	cl = d
	cm = d
	cn = d
	co = d
	cp = d
	cq = d
	cr = d
	cs = d
	ct = d
	cu = d
	cv = d
	cw = d
	cx = d
	cy = d
	cz = d
	cA = d
	cB = d
	cC = d
	cD = d
	cE = d
	cF = d
	cG = d
	cH = d
	cI = d
	cJ = d
	cK = d
	cL = d
	cM = d
	cN = d
	cO = d
	cP = d
	cQ = d
	cR = d
	cS = d
	cT = d
w:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(iB+c))))
	cU = (l - iE) * D
	i = D<<(uint(eq)%32)*cU + et*et
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(c+iC))))
	cV = (o - iF) * E
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(c+iD))))
	cW = F * (p - iG)
	G = cV*cV + cW*cW + cU*cU
	if G < cn {
		goto x
	}
	ex = cn
y:
	e = h + i
	cX = i + G
	if cX < cT {
		goto z
	}
	ez = h
	eA = cT
A:
	cY = e + cX
	if cY < cm {
		goto B
	}
	eB = cm
C:
	H = cV*(E<<(uint(aN)%32)) + eu*eu
	eC = e + cY + ez
	if eC < cl {
		goto D
	}
	eD = cl
E:
	Y = H + G
	if Y < ck {
		goto F
	}
	eE = ck
G:
	cZ = i + Y
	if cZ < cS {
		goto H
	}
	eG = h
	eH = cS
I:
	c0 = e + cZ
	if c0 < cj {
		goto J
	}
	eI = cj
K:
	I = H + t
	eJ = e + c0 + eG
	if eJ < ci {
		goto L
	}
	eK = ci
M:
	Z = I + Y
	if Z < ch {
		goto N
	}
	eL = ch
O:
	c1 = i + Z
	if c1 < cR {
		goto P
	}
	eN = h
	eO = cR
Q:
	c2 = e + c1
	if c2 < cg {
		goto R
	}
	eP = cg
S:
	J = I + t
	eQ = e + c2 + eN
	if eQ < cf {
		goto T
	}
	eR = cf
U:
	aa = J + Z
	if aa < ce {
		goto V
	}
	eS = ce
W:
	c3 = i + aa
	if c3 < cQ {
		goto X
	}
	eU = h
	eV = cQ
Y:
	c4 = e + c3
	if c4 < cd {
		goto Z
	}
	eW = cd
aa:
	K = J + t
	eX = e + c4 + eU
	if eX < cc {
		goto ab
	}
	eY = cc
ac:
	ab = aa + K
	if ab < cb {
		goto ad
	}
	eZ = cb
ae:
	c5 = i + ab
	if c5 < cP {
		goto af
	}
	e1 = h
	e2 = cP
ag:
	c6 = e + c5
	if c6 < ca {
		goto ah
	}
	e3 = ca
ai:
	L = K + t
	e4 = e + c6 + e1
	if e4 < b9 {
		goto aj
	}
	e5 = b9
ak:
	ac = L + ab
	if ac < b8 {
		goto al
	}
	e6 = b8
am:
	c7 = i + ac
	if c7 < cO {
		goto an
	}
	e8 = h
	e9 = cO
ao:
	c8 = e + c7
	if c8 < b7 {
		goto ap
	}
	fa = b7
aq:
	N = L + t
	fb = e + c8 + e8
	if fb < b6 {
		goto ar
	}
	fc = b6
as:
	ad = N + ac
	if ad < b5 {
		goto at
	}
	fd = b5
au:
	c9 = ad + i
	if c9 < cN {
		goto av
	}
	ff = h
	fg = cN
aw:
	da = e + c9
	if da < b4 {
		goto ax
	}
	fh = b4
ay:
	ae = N + t
	fi = e + da + ff
	if fi < b3 {
		goto az
	}
	fj = b3
aA:
	db = ad + ae
	if db < b2 {
		goto aB
	}
	fk = b2
aC:
	dc = db + i
	if dc < cM {
		goto aD
	}
	fm = h
	fn = cM
aE:
	dd = e + dc
	if dd < b1 {
		goto aF
	}
	fo = b1
aG:
	fp = e + dd + fm
	if fp < b0 {
		goto aH
	}
	fq = b0
aI:
	fr = cW*(F<<(uint(eq)%32)) + ev*ev
	O = G + fr
	if O < bZ {
		goto aJ
	}
	fs = bZ
aK:
	de = i + O
	if de < cL {
		goto aL
	}
	fu = h
	fv = cL
aM:
	df = e + de
	if df < bY {
		goto aN
	}
	fw = bY
aO:
	fx = e + df + fu
	if fx < bX {
		goto aP
	}
	fy = bX
aQ:
	af = H + O
	if af < bW {
		goto aR
	}
	fz = bW
aS:
	dg = af + i
	if dg < cK {
		goto aT
	}
	fB = h
	fC = cK
aU:
	dh = e + dg
	if dh < bV {
		goto aV
	}
	fD = bV
aW:
	fE = e + dh + fB
	if fE < bU {
		goto aX
	}
	fF = bU
aY:
	ag = af + I
	if ag < bT {
		goto aZ
	}
	fG = bT
a0:
	di = ag + i
	if di < cJ {
		goto a1
	}
	fI = h
	fJ = cJ
a2:
	dj = e + di
	if dj < bS {
		goto a3
	}
	fK = bS
a4:
	fL = e + dj + fI
	if fL < bR {
		goto a5
	}
	fM = bR
a6:
	ah = ag + J
	if ah < bQ {
		goto a7
	}
	fN = bQ
a8:
	dk = ah + i
	if dk < cI {
		goto a9
	}
	fP = h
	fQ = cI
ba:
	dl = e + dk
	if dl < bP {
		goto bb
	}
	fR = bP
bc:
	fS = e + dl + fP
	if fS < bO {
		goto bd
	}
	fT = bO
be:
	ai = ah + K
	if ai < bN {
		goto bf
	}
	fU = bN
bg:
	dm = ai + i
	if dm < cH {
		goto bh
	}
	fW = h
	fX = cH
bi:
	dn = e + dm
	if dn < bM {
		goto bj
	}
	fY = bM
bk:
	fZ = e + dn + fW
	if fZ < bL {
		goto bl
	}
	f0 = bL
bm:
	aj = ai + L
	if aj < bK {
		goto bn
	}
	f1 = bK
bo:
	do = aj + i
	if do < cG {
		goto bp
	}
	f3 = h
	f4 = cG
bq:
	dp = e + do
	if dp < bJ {
		goto br
	}
	f5 = bJ
bs:
	f6 = e + dp + f3
	if f6 < bI {
		goto bt
	}
	f7 = bI
bu:
	ak = aj + N
	if ak < bH {
		goto bv
	}
	f8 = bH
bw:
	dq = ak + i
	if dq < cF {
		goto bx
	}
	ga = h
	gb = cF
by:
	dr = e + dq
	if dr < bG {
		goto bz
	}
	gc = bG
bA:
	gd = e + dr + ga
	if gd < bF {
		goto bB
	}
	ge = bF
bC:
	ds = ak + ae
	if ds < bE {
		goto bD
	}
	gf = bE
bE:
	dt = ds + i
	if dt < cE {
		goto bF
	}
	gh = h
	gi = cE
bG:
	du = e + dt
	if du < bD {
		goto bH
	}
	gj = bD
bI:
	gk = e + du + gh
	if gk < bC {
		goto bJ
	}
	gl = bC
bK:
	gm = fr + es
	P = gm + O
	if P < bB {
		goto bL
	}
	gn = bB
bM:
	dv = i + P
	if dv < cD {
		goto bN
	}
	gq = h
	gr = cD
bO:
	dw = e + dv
	if dw < bA {
		goto bP
	}
	gs = bA
bQ:
	gt = e + dw + gq
	if gt < bz {
		goto bR
	}
	gu = bz
bS:
	al = H + P
	if al < by {
		goto bT
	}
	gv = by
bU:
	dx = al + i
	if dx < cC {
		goto bV
	}
	gx = h
	gy = cC
bW:
	dy = e + dx
	if dy < bx {
		goto bX
	}
	gz = bx
bY:
	gA = e + dy + gx
	if gA < bw {
		goto bZ
	}
	gB = bw
b0:
	am = al + I
	if am < bv {
		goto b1
	}
	gC = bv
b2:
	dz = am + i
	if dz < cB {
		goto b3
	}
	gE = h
	gF = cB
b4:
	dA = e + dz
	if dA < bu {
		goto b5
	}
	gG = bu
b6:
	gH = e + dA + gE
	if gH < bt {
		goto b7
	}
	gI = bt
b8:
	an = am + J
	if an < bs {
		goto b9
	}
	gJ = bs
ca:
	dB = an + i
	if dB < cA {
		goto cb
	}
	gL = h
	gM = cA
cc:
	dC = e + dB
	if dC < br {
		goto cd
	}
	gN = br
ce:
	gO = e + dC + gL
	if gO < bq {
		goto cf
	}
	gP = bq
cg:
	ao = an + K
	if ao < bp {
		goto ch
	}
	gQ = bp
ci:
	dD = ao + i
	if dD < cz {
		goto cj
	}
	gS = h
	gT = cz
ck:
	dE = e + dD
	if dE < bo {
		goto cl
	}
	gU = bo
cm:
	gV = e + dE + gS
	if gV < bn {
		goto cn
	}
	gW = bn
co:
	ap = ao + L
	if ap < bm {
		goto cp
	}
	gX = bm
cq:
	dF = ap + i
	if dF < cy {
		goto cr
	}
	gZ = h
	g0 = cy
cs:
	dG = e + dF
	if dG < bl {
		goto ct
	}
	g1 = bl
cu:
	g2 = e + dG + gZ
	if g2 < bk {
		goto cv
	}
	g3 = bk
cw:
	aq = ap + N
	if aq < bj {
		goto cx
	}
	g4 = bj
cy:
	dH = aq + i
	if dH < cx {
		goto cz
	}
	g6 = h
	g7 = cx
cA:
	dI = e + dH
	if dI < bi {
		goto cB
	}
	g8 = bi
cC:
	g9 = e + dI + g6
	if g9 < bh {
		goto cD
	}
	ha = bh
cE:
	dJ = aq + ae
	if dJ < bg {
		goto cF
	}
	hb = bg
cG:
	dK = dJ + i
	if dK < cw {
		goto cH
	}
	hd = h
	he = cw
cI:
	dL = e + dK
	if dL < bf {
		goto cJ
	}
	hf = bf
cK:
	hg = e + dL + hd
	if hg < be {
		goto cL
	}
	hh = be
cM:
	ar = gm + es + P
	if ar < bd {
		goto cN
	}
	hi = bd
cO:
	dM = i + ar
	if dM < cv {
		goto cP
	}
	hk = h
	hl = cv
cQ:
	dN = e + dM
	if dN < bc {
		goto cR
	}
	hm = bc
cS:
	hn = e + dN + hk
	if hn < bb {
		goto cT
	}
	ho = bb
cU:
	as = H + ar
	if as < ba {
		goto cV
	}
	hp = ba
cW:
	dO = as + i
	if dO < cu {
		goto cX
	}
	hr = h
	hs = cu
cY:
	dP = e + dO
	if dP < a9 {
		goto cZ
	}
	ht = a9
c0:
	hu = e + dP + hr
	if hu < a8 {
		goto c1
	}
	hv = a8
c2:
	at = I + as
	if at < a7 {
		goto c3
	}
	hw = a7
c4:
	dQ = at + i
	if dQ < ct {
		goto c5
	}
	hy = h
	hz = ct
c6:
	dR = e + dQ
	if dR < a6 {
		goto c7
	}
	hA = a6
c8:
	hB = e + dR + hy
	if hB < a5 {
		goto c9
	}
	hC = a5
da:
	au = at + J
	if au < a4 {
		goto db
	}
	hD = a4
dc:
	dS = au + i
	if dS < cs {
		goto dd
	}
	hF = h
	hG = cs
de:
	dT = e + dS
	if dT < a3 {
		goto df
	}
	hH = a3
dg:
	hI = e + dT + hF
	if hI < a2 {
		goto dh
	}
	hJ = a2
di:
	av = au + K
	if av < a1 {
		goto dj
	}
	hK = a1
dk:
	dU = av + i
	if dU < cr {
		goto dl
	}
	hM = h
	hN = cr
dm:
	dV = e + dU
	if dV < a0 {
		goto dn
	}
	hO = a0
do:
	hP = e + dV + hM
	if hP < aZ {
		goto dp
	}
	hQ = aZ
dq:
	aw = av + L
	if aw < aY {
		goto dr
	}
	hR = aY
ds:
	dW = aw + i
	if dW < cq {
		goto dt
	}
	hT = h
	hU = cq
du:
	dX = e + dW
	if dX < aX {
		goto dv
	}
	hV = aX
dw:
	hW = e + dX + hT
	if hW < aW {
		goto dx
	}
	hX = aW
dy:
	ax = aw + N
	if ax < aV {
		goto dz
	}
	hY = aV
dA:
	dY = ax + i
	if dY < cp {
		goto dB
	}
	h0 = h
	h1 = cp
dC:
	dZ = e + dY
	if dZ < aU {
		goto dD
	}
	h2 = aU
dE:
	h3 = e + dZ + h0
	if h3 < aT {
		goto dF
	}
	h4 = aT
dG:
	d0 = ax + ae
	if d0 < aS {
		goto dH
	}
	h5 = aS
dI:
	d1 = d0 + i
	if d1 < co {
		goto dJ
	}
	h7 = h
	h8 = co
dK:
	d2 = e + d1
	if d2 < aR {
		goto dL
	}
	h9 = aR
dM:
	ia = e + d2 + h7
	if ia < aP {
		goto dN
	}
	ib = aP
dO:
	ic = 1
	id = ew - ic
	if id != 0 {
		aP = ib
		ew = id
		aQ = aQ + ic
		aR = h9
		aS = h5
		aT = h4
		aU = h2
		aV = hY
		aW = hX
		aX = hV
		aY = hR
		aZ = hQ
		a0 = hO
		a1 = hK
		a2 = hJ
		a3 = hH
		a4 = hD
		a5 = hC
		a6 = hA
		a7 = hw
		a8 = hv
		a9 = ht
		ba = hp
		bb = ho
		bc = hm
		bd = hi
		be = hh
		bf = hf
		bg = hb
		bh = ha
		bi = g8
		bj = g4
		bk = g3
		bl = g1
		bm = gX
		bn = gW
		bo = gU
		bp = gQ
		bq = gP
		br = gN
		bs = gJ
		bt = gI
		bu = gG
		bv = gC
		bw = gB
		bx = gz
		by = gv
		bz = gu
		bA = gs
		bB = gn
		bC = gl
		bD = gj
		bE = gf
		bF = ge
		bG = gc
		bH = f8
		bI = f7
		bJ = f5
		bK = f1
		bL = f0
		bM = fY
		bN = fU
		bO = fT
		bP = fR
		bQ = fN
		bR = fM
		bS = fK
		bT = fG
		bU = fF
		bV = fD
		bW = fz
		bX = fy
		bY = fw
		bZ = fs
		b0 = fq
		b1 = fo
		b2 = fk
		b3 = fj
		b4 = fh
		b5 = fd
		b6 = fc
		b7 = fa
		b8 = e6
		b9 = e5
		ca = e3
		cb = eZ
		cc = eY
		cd = eW
		ce = eS
		cf = eR
		cg = eP
		ch = eL
		ci = eK
		cj = eI
		ck = eE
		cl = eD
		cm = eB
		cn = ex
		co = h8
		cp = h1
		cq = hU
		cr = hN
		cs = hG
		ct = hz
		cu = hs
		cv = hl
		cw = he
		cx = g7
		cy = g0
		cz = gT
		cA = gM
		cB = gF
		cC = gy
		cD = gr
		cE = gi
		cF = gb
		cG = f4
		cH = fX
		cI = fQ
		cJ = fJ
		cK = fC
		cL = fv
		cM = fn
		cN = fg
		cO = e9
		cP = e2
		cQ = eV
		cR = eO
		cS = eH
		cT = eA
		goto w
	}
a:
	ie = 28
	g = b + 256
	d3 = 0
dP:
	jd = *(*int32)(unsafe.Add(a, uint32(il+l1&ie<<2+d3)))
	k = jd + l2&56<<6 + l3&ie<<1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = 1
	jf = je + j
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(jf)
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(g+j))))
	jh = jg + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(jh)
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	jj = ji + j
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(jj)
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	jl = jk + j
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(jl)
	ig = 4
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(g+ig))))
	jn = jm + j
	*(*uint16)(unsafe.Add(a, uint32(k)+64)) = uint16(jn)
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	jp = jo + j
	*(*uint16)(unsafe.Add(a, uint32(k)+66)) = uint16(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	jr = jq + j
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(jr)
	js = int32(*(*uint8)(unsafe.Add(a, uint32(g+7))))
	jt = js + j
	*(*uint16)(unsafe.Add(a, uint32(k)+70)) = uint16(jt)
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	jv = ju + j
	*(*uint16)(unsafe.Add(a, uint32(k)+128)) = uint16(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	jx = jw + j
	*(*uint16)(unsafe.Add(a, uint32(k)+130)) = uint16(jx)
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(g+10))))
	jz = jy + j
	*(*uint16)(unsafe.Add(a, uint32(k)+132)) = uint16(jz)
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(g+11))))
	jB = jA + j
	*(*uint16)(unsafe.Add(a, uint32(k)+134)) = uint16(jB)
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	jD = jC + j
	*(*uint16)(unsafe.Add(a, uint32(k)+192)) = uint16(jD)
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(g+13))))
	jF = jE + j
	*(*uint16)(unsafe.Add(a, uint32(k)+194)) = uint16(jF)
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(g+14))))
	jH = jG + j
	*(*uint16)(unsafe.Add(a, uint32(k)+196)) = uint16(jH)
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	jJ = jI + j
	*(*uint16)(unsafe.Add(a, uint32(k)+198)) = uint16(jJ)
	ih = 16
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(g+ih))))
	jL = jK + j
	*(*uint16)(unsafe.Add(a, uint32(k)+256)) = uint16(jL)
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(g+17))))
	jN = jM + j
	*(*uint16)(unsafe.Add(a, uint32(k)+258)) = uint16(jN)
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(g+18))))
	jP = jO + j
	*(*uint16)(unsafe.Add(a, uint32(k)+260)) = uint16(jP)
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(g+19))))
	jR = jQ + j
	*(*uint16)(unsafe.Add(a, uint32(k)+262)) = uint16(jR)
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(g+20))))
	jT = jS + j
	*(*uint16)(unsafe.Add(a, uint32(k)+320)) = uint16(jT)
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(g+21))))
	jV = jU + j
	*(*uint16)(unsafe.Add(a, uint32(k)+322)) = uint16(jV)
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(g+22))))
	jX = jW + j
	*(*uint16)(unsafe.Add(a, uint32(k)+324)) = uint16(jX)
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(g+23))))
	jZ = jY + j
	*(*uint16)(unsafe.Add(a, uint32(k)+326)) = uint16(jZ)
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+24))))
	j1 = j0 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+384)) = uint16(j1)
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+25))))
	j3 = j2 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+386)) = uint16(j3)
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(g+26))))
	j5 = j4 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+388)) = uint16(j5)
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(g+27))))
	j7 = j6 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+390)) = uint16(j7)
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(g+28))))
	j9 = j8 + j
	*(*uint16)(unsafe.Add(a, uint32(k)+448)) = uint16(j9)
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(g+29))))
	kb = ka + j
	*(*uint16)(unsafe.Add(a, uint32(k)+450)) = uint16(kb)
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(g+30))))
	kd = kc + j
	*(*uint16)(unsafe.Add(a, uint32(k)+452)) = uint16(kd)
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(g+31))))
	kf = ke + j
	*(*uint16)(unsafe.Add(a, uint32(k)+454)) = uint16(kf)
	ii = d3 + ig
	if ii != ih {
		g = g + 32
		d3 = ii
		goto dP
	}
	m.G0 = b + 1280
	return
g:
	eb = aD * (q - p)
	z = eb * eb
	aH = x
	goto b
h:
	ec = aD * (q - x)
	z = ec * ec
	aH = p
	goto b
i:
	ed = p
	goto j
k:
	ef = aC * (r - o)
	A = ef*ef + z
	aI = w
	goto c
l:
	eg = aC * (r - w)
	A = eg*eg + z
	aI = o
	goto c
m:
	eh = o
	goto n
o:
	ej = aB * (s - l)
	aJ = ej*ej + A
	aK = v
	goto d
p:
	ek = aB * (s - v)
	aJ = ek*ek + A
	aK = l
	goto d
q:
	el = l
	goto r
s:
	B = en
	goto t
u:
	R = b + 256
	S = Q
	T = Q
dQ:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if it <= B {
		goto dR
	}
	U = T
dS:
	iu = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if iu <= B {
		goto dT
	}
	V = U
dU:
	aL = S + 2
	if u&2147483646 != aL {
		R = R + 8
		S = aL
		T = V
		goto dQ
	}
	if u&1 == 0 {
		X = V
		goto e
	}
	aM = aL
	W = V
	goto v
dR:
	*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(S)
	U = T + 1
	goto dS
dT:
	ep = 1
	iv = S + ep
	*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(iv)
	V = U + ep
	goto dU
x:
	*(*uint8)(unsafe.Add(a, uint32(b)+256)) = uint8(c)
	ex = G
	goto y
z:
	*(*uint8)(unsafe.Add(a, uint32(b)+257)) = uint8(c)
	iH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	ey = *(*int32)(unsafe.Add(a, uint32(iH<<2)+uint32(_consts[53])))
	ez = ey * ey << 7
	eA = cX
	goto A
B:
	*(*uint8)(unsafe.Add(a, uint32(b)+258)) = uint8(c)
	eB = cY
	goto C
D:
	*(*uint8)(unsafe.Add(a, uint32(b)+259)) = uint8(c)
	eD = eC
	goto E
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+260)) = uint8(c)
	eE = Y
	goto G
H:
	*(*uint8)(unsafe.Add(a, uint32(b)+261)) = uint8(c)
	iI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	eF = *(*int32)(unsafe.Add(a, uint32(iI<<2)+uint32(_consts[53])))
	eG = eF * eF << 7
	eH = cZ
	goto I
J:
	*(*uint8)(unsafe.Add(a, uint32(b)+262)) = uint8(c)
	eI = c0
	goto K
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+263)) = uint8(c)
	eK = eJ
	goto M
N:
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(c)
	eL = Z
	goto O
P:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(c)
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	eM = *(*int32)(unsafe.Add(a, uint32(iJ<<2)+uint32(_consts[53])))
	eN = eM * eM << 7
	eO = c1
	goto Q
R:
	*(*uint8)(unsafe.Add(a, uint32(b)+266)) = uint8(c)
	eP = c2
	goto S
T:
	*(*uint8)(unsafe.Add(a, uint32(b)+267)) = uint8(c)
	eR = eQ
	goto U
V:
	*(*uint8)(unsafe.Add(a, uint32(b)+268)) = uint8(c)
	eS = aa
	goto W
X:
	*(*uint8)(unsafe.Add(a, uint32(b)+269)) = uint8(c)
	iK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	eT = *(*int32)(unsafe.Add(a, uint32(iK<<2)+uint32(_consts[53])))
	eU = eT * eT << 7
	eV = c3
	goto Y
Z:
	*(*uint8)(unsafe.Add(a, uint32(b)+270)) = uint8(c)
	eW = c4
	goto aa
ab:
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(c)
	eY = eX
	goto ac
ad:
	*(*uint8)(unsafe.Add(a, uint32(b)+272)) = uint8(c)
	eZ = ab
	goto ae
af:
	*(*uint8)(unsafe.Add(a, uint32(b)+273)) = uint8(c)
	iL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	e0 = *(*int32)(unsafe.Add(a, uint32(iL<<2)+uint32(_consts[53])))
	e1 = e0 * e0 << 7
	e2 = c5
	goto ag
ah:
	*(*uint8)(unsafe.Add(a, uint32(b)+274)) = uint8(c)
	e3 = c6
	goto ai
aj:
	*(*uint8)(unsafe.Add(a, uint32(b)+275)) = uint8(c)
	e5 = e4
	goto ak
al:
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(c)
	e6 = ac
	goto am
an:
	*(*uint8)(unsafe.Add(a, uint32(b)+277)) = uint8(c)
	iM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	e7 = *(*int32)(unsafe.Add(a, uint32(iM<<2)+uint32(_consts[53])))
	e8 = e7 * e7 << 7
	e9 = c7
	goto ao
ap:
	*(*uint8)(unsafe.Add(a, uint32(b)+278)) = uint8(c)
	fa = c8
	goto aq
ar:
	*(*uint8)(unsafe.Add(a, uint32(b)+279)) = uint8(c)
	fc = fb
	goto as
at:
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(c)
	fd = ad
	goto au
av:
	*(*uint8)(unsafe.Add(a, uint32(b)+281)) = uint8(c)
	iN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fe = *(*int32)(unsafe.Add(a, uint32(iN<<2)+uint32(_consts[53])))
	ff = fe * fe << 7
	fg = c9
	goto aw
ax:
	*(*uint8)(unsafe.Add(a, uint32(b)+282)) = uint8(c)
	fh = da
	goto ay
az:
	*(*uint8)(unsafe.Add(a, uint32(b)+283)) = uint8(c)
	fj = fi
	goto aA
aB:
	*(*uint8)(unsafe.Add(a, uint32(b)+284)) = uint8(c)
	fk = db
	goto aC
aD:
	*(*uint8)(unsafe.Add(a, uint32(b)+285)) = uint8(c)
	iO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fl = *(*int32)(unsafe.Add(a, uint32(iO<<2)+uint32(_consts[53])))
	fm = fl * fl << 7
	fn = dc
	goto aE
aF:
	*(*uint8)(unsafe.Add(a, uint32(b)+286)) = uint8(c)
	fo = dd
	goto aG
aH:
	*(*uint8)(unsafe.Add(a, uint32(b)+287)) = uint8(c)
	fq = fp
	goto aI
aJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(c)
	fs = O
	goto aK
aL:
	*(*uint8)(unsafe.Add(a, uint32(b)+289)) = uint8(c)
	iP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	ft = *(*int32)(unsafe.Add(a, uint32(iP<<2)+uint32(_consts[53])))
	fu = ft * ft << 7
	fv = de
	goto aM
aN:
	*(*uint8)(unsafe.Add(a, uint32(b)+290)) = uint8(c)
	fw = df
	goto aO
aP:
	*(*uint8)(unsafe.Add(a, uint32(b)+291)) = uint8(c)
	fy = fx
	goto aQ
aR:
	*(*uint8)(unsafe.Add(a, uint32(b)+292)) = uint8(c)
	fz = af
	goto aS
aT:
	*(*uint8)(unsafe.Add(a, uint32(b)+293)) = uint8(c)
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fA = *(*int32)(unsafe.Add(a, uint32(iQ<<2)+uint32(_consts[53])))
	fB = fA * fA << 7
	fC = dg
	goto aU
aV:
	*(*uint8)(unsafe.Add(a, uint32(b)+294)) = uint8(c)
	fD = dh
	goto aW
aX:
	*(*uint8)(unsafe.Add(a, uint32(b)+295)) = uint8(c)
	fF = fE
	goto aY
aZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(c)
	fG = ag
	goto a0
a1:
	*(*uint8)(unsafe.Add(a, uint32(b)+297)) = uint8(c)
	iR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fH = *(*int32)(unsafe.Add(a, uint32(iR<<2)+uint32(_consts[53])))
	fI = fH * fH << 7
	fJ = di
	goto a2
a3:
	*(*uint8)(unsafe.Add(a, uint32(b)+298)) = uint8(c)
	fK = dj
	goto a4
a5:
	*(*uint8)(unsafe.Add(a, uint32(b)+299)) = uint8(c)
	fM = fL
	goto a6
a7:
	*(*uint8)(unsafe.Add(a, uint32(b)+300)) = uint8(c)
	fN = ah
	goto a8
a9:
	*(*uint8)(unsafe.Add(a, uint32(b)+301)) = uint8(c)
	iS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fO = *(*int32)(unsafe.Add(a, uint32(iS<<2)+uint32(_consts[53])))
	fP = fO * fO << 7
	fQ = dk
	goto ba
bb:
	*(*uint8)(unsafe.Add(a, uint32(b)+302)) = uint8(c)
	fR = dl
	goto bc
bd:
	*(*uint8)(unsafe.Add(a, uint32(b)+303)) = uint8(c)
	fT = fS
	goto be
bf:
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(c)
	fU = ai
	goto bg
bh:
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(c)
	iT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	fV = *(*int32)(unsafe.Add(a, uint32(iT<<2)+uint32(_consts[53])))
	fW = fV * fV << 7
	fX = dm
	goto bi
bj:
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(c)
	fY = dn
	goto bk
bl:
	*(*uint8)(unsafe.Add(a, uint32(b)+307)) = uint8(c)
	f0 = fZ
	goto bm
bn:
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(c)
	f1 = aj
	goto bo
bp:
	*(*uint8)(unsafe.Add(a, uint32(b)+309)) = uint8(c)
	iU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	f2 = *(*int32)(unsafe.Add(a, uint32(iU<<2)+uint32(_consts[53])))
	f3 = f2 * f2 << 7
	f4 = do
	goto bq
br:
	*(*uint8)(unsafe.Add(a, uint32(b)+310)) = uint8(c)
	f5 = dp
	goto bs
bt:
	*(*uint8)(unsafe.Add(a, uint32(b)+311)) = uint8(c)
	f7 = f6
	goto bu
bv:
	*(*uint8)(unsafe.Add(a, uint32(b)+312)) = uint8(c)
	f8 = ak
	goto bw
bx:
	*(*uint8)(unsafe.Add(a, uint32(b)+313)) = uint8(c)
	iV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	f9 = *(*int32)(unsafe.Add(a, uint32(iV<<2)+uint32(_consts[53])))
	ga = f9 * f9 << 7
	gb = dq
	goto by
bz:
	*(*uint8)(unsafe.Add(a, uint32(b)+314)) = uint8(c)
	gc = dr
	goto bA
bB:
	*(*uint8)(unsafe.Add(a, uint32(b)+315)) = uint8(c)
	ge = gd
	goto bC
bD:
	*(*uint8)(unsafe.Add(a, uint32(b)+316)) = uint8(c)
	gf = ds
	goto bE
bF:
	*(*uint8)(unsafe.Add(a, uint32(b)+317)) = uint8(c)
	iW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gg = *(*int32)(unsafe.Add(a, uint32(iW<<2)+uint32(_consts[53])))
	gh = gg * gg << 7
	gi = dt
	goto bG
bH:
	*(*uint8)(unsafe.Add(a, uint32(b)+318)) = uint8(c)
	gj = du
	goto bI
bJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+319)) = uint8(c)
	gl = gk
	goto bK
bL:
	*(*uint8)(unsafe.Add(a, uint32(b)+320)) = uint8(c)
	gn = P
	goto bM
bN:
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(c)
	iX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gp = *(*int32)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[53])))
	gq = gp * gp << 7
	gr = dv
	goto bO
bP:
	*(*uint8)(unsafe.Add(a, uint32(b)+322)) = uint8(c)
	gs = dw
	goto bQ
bR:
	*(*uint8)(unsafe.Add(a, uint32(b)+323)) = uint8(c)
	gu = gt
	goto bS
bT:
	*(*uint8)(unsafe.Add(a, uint32(b)+324)) = uint8(c)
	gv = al
	goto bU
bV:
	*(*uint8)(unsafe.Add(a, uint32(b)+325)) = uint8(c)
	iY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gw = *(*int32)(unsafe.Add(a, uint32(iY<<2)+uint32(_consts[53])))
	gx = gw * gw << 7
	gy = dx
	goto bW
bX:
	*(*uint8)(unsafe.Add(a, uint32(b)+326)) = uint8(c)
	gz = dy
	goto bY
bZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+327)) = uint8(c)
	gB = gA
	goto b0
b1:
	*(*uint8)(unsafe.Add(a, uint32(b)+328)) = uint8(c)
	gC = am
	goto b2
b3:
	*(*uint8)(unsafe.Add(a, uint32(b)+329)) = uint8(c)
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gD = *(*int32)(unsafe.Add(a, uint32(iZ<<2)+uint32(_consts[53])))
	gE = gD * gD << 7
	gF = dz
	goto b4
b5:
	*(*uint8)(unsafe.Add(a, uint32(b)+330)) = uint8(c)
	gG = dA
	goto b6
b7:
	*(*uint8)(unsafe.Add(a, uint32(b)+331)) = uint8(c)
	gI = gH
	goto b8
b9:
	*(*uint8)(unsafe.Add(a, uint32(b)+332)) = uint8(c)
	gJ = an
	goto ca
cb:
	*(*uint8)(unsafe.Add(a, uint32(b)+333)) = uint8(c)
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gK = *(*int32)(unsafe.Add(a, uint32(i0<<2)+uint32(_consts[53])))
	gL = gK * gK << 7
	gM = dB
	goto cc
cd:
	*(*uint8)(unsafe.Add(a, uint32(b)+334)) = uint8(c)
	gN = dC
	goto ce
cf:
	*(*uint8)(unsafe.Add(a, uint32(b)+335)) = uint8(c)
	gP = gO
	goto cg
ch:
	*(*uint8)(unsafe.Add(a, uint32(b)+336)) = uint8(c)
	gQ = ao
	goto ci
cj:
	*(*uint8)(unsafe.Add(a, uint32(b)+337)) = uint8(c)
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gR = *(*int32)(unsafe.Add(a, uint32(i1<<2)+uint32(_consts[53])))
	gS = gR * gR << 7
	gT = dD
	goto ck
cl:
	*(*uint8)(unsafe.Add(a, uint32(b)+338)) = uint8(c)
	gU = dE
	goto cm
cn:
	*(*uint8)(unsafe.Add(a, uint32(b)+339)) = uint8(c)
	gW = gV
	goto co
cp:
	*(*uint8)(unsafe.Add(a, uint32(b)+340)) = uint8(c)
	gX = ap
	goto cq
cr:
	*(*uint8)(unsafe.Add(a, uint32(b)+341)) = uint8(c)
	i2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	gY = *(*int32)(unsafe.Add(a, uint32(i2<<2)+uint32(_consts[53])))
	gZ = gY * gY << 7
	g0 = dF
	goto cs
ct:
	*(*uint8)(unsafe.Add(a, uint32(b)+342)) = uint8(c)
	g1 = dG
	goto cu
cv:
	*(*uint8)(unsafe.Add(a, uint32(b)+343)) = uint8(c)
	g3 = g2
	goto cw
cx:
	*(*uint8)(unsafe.Add(a, uint32(b)+344)) = uint8(c)
	g4 = aq
	goto cy
cz:
	*(*uint8)(unsafe.Add(a, uint32(b)+345)) = uint8(c)
	i3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	g5 = *(*int32)(unsafe.Add(a, uint32(i3<<2)+uint32(_consts[53])))
	g6 = g5 * g5 << 7
	g7 = dH
	goto cA
cB:
	*(*uint8)(unsafe.Add(a, uint32(b)+346)) = uint8(c)
	g8 = dI
	goto cC
cD:
	*(*uint8)(unsafe.Add(a, uint32(b)+347)) = uint8(c)
	ha = g9
	goto cE
cF:
	*(*uint8)(unsafe.Add(a, uint32(b)+348)) = uint8(c)
	hb = dJ
	goto cG
cH:
	*(*uint8)(unsafe.Add(a, uint32(b)+349)) = uint8(c)
	i4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hc = *(*int32)(unsafe.Add(a, uint32(i4<<2)+uint32(_consts[53])))
	hd = hc * hc << 7
	he = dK
	goto cI
cJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+350)) = uint8(c)
	hf = dL
	goto cK
cL:
	*(*uint8)(unsafe.Add(a, uint32(b)+351)) = uint8(c)
	hh = hg
	goto cM
cN:
	*(*uint8)(unsafe.Add(a, uint32(b)+352)) = uint8(c)
	hi = ar
	goto cO
cP:
	*(*uint8)(unsafe.Add(a, uint32(b)+353)) = uint8(c)
	i5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hj = *(*int32)(unsafe.Add(a, uint32(i5<<2)+uint32(_consts[53])))
	hk = hj * hj << 7
	hl = dM
	goto cQ
cR:
	*(*uint8)(unsafe.Add(a, uint32(b)+354)) = uint8(c)
	hm = dN
	goto cS
cT:
	*(*uint8)(unsafe.Add(a, uint32(b)+355)) = uint8(c)
	ho = hn
	goto cU
cV:
	*(*uint8)(unsafe.Add(a, uint32(b)+356)) = uint8(c)
	hp = as
	goto cW
cX:
	*(*uint8)(unsafe.Add(a, uint32(b)+357)) = uint8(c)
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hq = *(*int32)(unsafe.Add(a, uint32(i6<<2)+uint32(_consts[53])))
	hr = hq * hq << 7
	hs = dO
	goto cY
cZ:
	*(*uint8)(unsafe.Add(a, uint32(b)+358)) = uint8(c)
	ht = dP
	goto c0
c1:
	*(*uint8)(unsafe.Add(a, uint32(b)+359)) = uint8(c)
	hv = hu
	goto c2
c3:
	*(*uint8)(unsafe.Add(a, uint32(b)+360)) = uint8(c)
	hw = at
	goto c4
c5:
	*(*uint8)(unsafe.Add(a, uint32(b)+361)) = uint8(c)
	i7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hx = *(*int32)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[53])))
	hy = hx * hx << 7
	hz = dQ
	goto c6
c7:
	*(*uint8)(unsafe.Add(a, uint32(b)+362)) = uint8(c)
	hA = dR
	goto c8
c9:
	*(*uint8)(unsafe.Add(a, uint32(b)+363)) = uint8(c)
	hC = hB
	goto da
db:
	*(*uint8)(unsafe.Add(a, uint32(b)+364)) = uint8(c)
	hD = au
	goto dc
dd:
	*(*uint8)(unsafe.Add(a, uint32(b)+365)) = uint8(c)
	i8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hE = *(*int32)(unsafe.Add(a, uint32(i8<<2)+uint32(_consts[53])))
	hF = hE * hE << 7
	hG = dS
	goto de
df:
	*(*uint8)(unsafe.Add(a, uint32(b)+366)) = uint8(c)
	hH = dT
	goto dg
dh:
	*(*uint8)(unsafe.Add(a, uint32(b)+367)) = uint8(c)
	hJ = hI
	goto di
dj:
	*(*uint8)(unsafe.Add(a, uint32(b)+368)) = uint8(c)
	hK = av
	goto dk
dl:
	*(*uint8)(unsafe.Add(a, uint32(b)+369)) = uint8(c)
	i9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hL = *(*int32)(unsafe.Add(a, uint32(i9<<2)+uint32(_consts[53])))
	hM = hL * hL << 7
	hN = dU
	goto dm
dn:
	*(*uint8)(unsafe.Add(a, uint32(b)+370)) = uint8(c)
	hO = dV
	goto do
dp:
	*(*uint8)(unsafe.Add(a, uint32(b)+371)) = uint8(c)
	hQ = hP
	goto dq
dr:
	*(*uint8)(unsafe.Add(a, uint32(b)+372)) = uint8(c)
	hR = aw
	goto ds
dt:
	*(*uint8)(unsafe.Add(a, uint32(b)+373)) = uint8(c)
	ja = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hS = *(*int32)(unsafe.Add(a, uint32(ja<<2)+uint32(_consts[53])))
	hT = hS * hS << 7
	hU = dW
	goto du
dv:
	*(*uint8)(unsafe.Add(a, uint32(b)+374)) = uint8(c)
	hV = dX
	goto dw
dx:
	*(*uint8)(unsafe.Add(a, uint32(b)+375)) = uint8(c)
	hX = hW
	goto dy
dz:
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(c)
	hY = ax
	goto dA
dB:
	*(*uint8)(unsafe.Add(a, uint32(b)+377)) = uint8(c)
	jb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	hZ = *(*int32)(unsafe.Add(a, uint32(jb<<2)+uint32(_consts[53])))
	h0 = hZ * hZ << 7
	h1 = dY
	goto dC
dD:
	*(*uint8)(unsafe.Add(a, uint32(b)+378)) = uint8(c)
	h2 = dZ
	goto dE
dF:
	*(*uint8)(unsafe.Add(a, uint32(b)+379)) = uint8(c)
	h4 = h3
	goto dG
dH:
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(c)
	h5 = d0
	goto dI
dJ:
	*(*uint8)(unsafe.Add(a, uint32(b)+381)) = uint8(c)
	jc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	h6 = *(*int32)(unsafe.Add(a, uint32(jc<<2)+uint32(_consts[53])))
	h7 = h6 * h6 << 7
	h8 = d1
	goto dK
dL:
	*(*uint8)(unsafe.Add(a, uint32(b)+382)) = uint8(c)
	h9 = d2
	goto dM
dN:
	*(*uint8)(unsafe.Add(a, uint32(b)+383)) = uint8(c)
	ib = ia
	goto dO
}
func Fn27371(m *base.Module, l0 int32) {
	c := m.M
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, b, B, fM, d int64
	var aK, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, C, aL, a, fY int64
	var fZ, f0, f1, f2, f3, D, e, aM, f4, E, f, aN, g, aO, aP, f5 int64
	var F, h, aQ, i, aR, j, aS, f6, k, aT, l, aU, n, aV, f7, o int64
	var aW, p, aX, q, aY, f8, f9, r, aZ, s, a0, ga, t, a1, u, a2 int64
	var gb, v, a3, w, a4, gc, x, a5, y, a6, gd, z, a7, A, a8, ge int64
	var gf, G, gg, a9, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, H int64
	var ba, gt, gu, gv, gw, gx, gy, I, bb, gz, bc, J, bd, K, be, gA int64
	var bf, bg, bh, gB, bi, bj, bk, gC, bl, bm, bn, gD, gE, bo, bp, gF int64
	var bq, br, gG, bs, bt, gH, bu, bv, gI, bw, bx, gJ, gK, L, gL, by int64
	var gM, gN, gO, gP, gQ, gR, N, gS, bz, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, O, bA, g3, bB, P, bC, Q, bD, g4, bE, bF, bG, g5 int64
	var bH, bI, bJ, g6, bK, bL, bM, g7, g8, bN, bO, g9, bP, bQ, ha, bR int64
	var bS, hb, bT, bU, hc, bV, bW, hd, he, R, hf, bX, hg, hh, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, S, bY, hr, hs, ht, hu, hv, hw, T int64
	var bZ, hx, b0, U, b1, V, b2, hy, b3, b4, b5, hz, b6, b7, b8, hA int64
	var b9, ca, cb, hB, hC, cc, cd, hD, ce, cf, hE, cg, ch, hF, ci, cj int64
	var hG, ck, cl, hH, hI, W, hJ, cm, hK, hL, hM, hN, hO, hP, hQ, hR int64
	var hS, hT, hU, X, cn, hV, hW, hX, hY, hZ, h0, Y, co, h1, Z, cp int64
	var cq, aa, cr, h2, cs, ct, cu, h3, cv, cw, cx, h4, cy, cz, cA, h5 int64
	var h6, cB, cC, h7, cD, cE, h8, cF, cG, h9, cH, cI, ia, cJ, cK, ib int64
	var ic, ab, id, cL, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, ac int64
	var cM, iq, ir, is, it, iu, iv, ad, cN, iw, cO, ae, cP, af, cQ, ix int64
	var cR, cS, cT, iy, cU, cV, cW, iz, cX, cY, cZ, iA, iB, c0, c1, iC int64
	var c2, c3, iD, c4, c5, iE, c6, c7, iF, c8, c9, iG, iH, ag, iI, da int64
	var iJ, iK, iL, iM, iN, iO, ah, iP, db, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, ai, dc, i0, dd, aj, de, ak, df, i1, dg, dh, di, i2 int64
	var dj, dk, dl, i3, dm, dn, do, i4, i5, dp, dq, i6, dr, ds, i7, dt int64
	var du, i8, dv, dw, i9, dx, dy, ja, jb, al, jc, dz, jd, je, jf, jg int64
	var jh, ji, jj, jk, jl, jm, jn, am, dA, jo, jp, jq, jr, js, jt, an int64
	var dB, ju, dC, ao, dD, ap, dE, jv, dF, dG, dH, jw, dI, dJ, dK, jx int64
	var dL, dM, dN, jy, jz, dO, dP, jA, dQ, dR, jB, dS, dT, jC, dU, dV int64
	var jD, dW, dX, jE, jF, aq, jG, dY, jH, jI, jJ, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, ar, dZ, jS, jT, jU, jV, jW, jX, as, d0, jY, at, d1 int64
	var d2, au, d3, jZ, d4, d5, d6, j0, d7, d8, d9, j1, ea, eb, ec, j2 int64
	var j3, ed, ee, j4, ef, eg, j5, eh, ei, j6, ej, ek, j7, el, em, j8 int64
	var j9, av, ka, en, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, aw int64
	var eo, km, kn, ko, kp, kq, kr, ax, ep, ks, eq, ay, er, az, es, kt int64
	var et, eu, ev, ku, ew, ex, ey, kv, ez, eA, eB, kw, kx, eC, eD, ky int64
	var eE, eF, kz, eG, eH, kA, eI, eJ, kB, eK, eL, kC, kD, aA, kE, eM int64
	var kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, aB, eN, kQ, kR, kS int64
	var kT, kU, kV, aC, eO, kW, aD, eP, eQ, aE, eR, kX, eS, eT, eU, kY int64
	var eV, eW, eX, kZ, eY, eZ, e0, k0, k1, e1, e2, k2, e3, e4, k3, e5 int64
	var e6, k4, e7, e8, k5, e9, fa, k6, k7, aF, k8, fb, k9, la, lb, lc int64
	var ld, le, lf, lg, lh, li, lj, aG, fc, lk, ll, lm, ln, lo, lp, aH int64
	var fd, aI, fe, aJ, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	fA = *(*int64)(unsafe.Add(c, uint32(l0)+168))
	fB = *(*int64)(unsafe.Add(c, uint32(l0)+128))
	fC = *(*int64)(unsafe.Add(c, uint32(l0)+88))
	fD = *(*int64)(unsafe.Add(c, uint32(l0)+48))
	fE = *(*int64)(unsafe.Add(c, uint32(l0)+8))
	fF = fA ^ (fB ^ (fC ^ (fD ^ fE)))
	fG = *(*int64)(unsafe.Add(c, uint32(l0)+184))
	fH = *(*int64)(unsafe.Add(c, uint32(l0)+144))
	fI = *(*int64)(unsafe.Add(c, uint32(l0)+104))
	fJ = *(*int64)(unsafe.Add(c, uint32(l0)+64))
	fK = *(*int64)(unsafe.Add(c, uint32(l0)+24))
	fL = fG ^ (fH ^ (fI ^ (fJ ^ fK)))
	b = 1
	B = fF ^ base.I64_rotl(fL, b)
	fM = *(*int64)(unsafe.Add(c, uint32(l0)+56))
	d = 6
	aK = base.I64_rotl(B^fM, d)
	fN = *(*int64)(unsafe.Add(c, uint32(l0)+160))
	fO = *(*int64)(unsafe.Add(c, uint32(l0)+120))
	fP = *(*int64)(unsafe.Add(c, uint32(l0)+80))
	fQ = *(*int64)(unsafe.Add(c, uint32(l0)+40))
	fR = *(*int64)(unsafe.Add(c, uint32(l0)))
	fS = fN ^ (fO ^ (fP ^ (fQ ^ fR)))
	fT = *(*int64)(unsafe.Add(c, uint32(l0)+176))
	fU = *(*int64)(unsafe.Add(c, uint32(l0)+136))
	fV = *(*int64)(unsafe.Add(c, uint32(l0)+96))
	fW = *(*int64)(unsafe.Add(c, uint32(l0)+16))
	fX = fT ^ (fU ^ (fV ^ (fM ^ fW)))
	C = fS ^ base.I64_rotl(fX, b)
	aL = base.I64_rotl(C^fE, b)
	a = -1
	fY = *(*int64)(unsafe.Add(c, uint32(l0)+192))
	fZ = *(*int64)(unsafe.Add(c, uint32(l0)+152))
	f0 = *(*int64)(unsafe.Add(c, uint32(l0)+112))
	f1 = *(*int64)(unsafe.Add(c, uint32(l0)+72))
	f2 = *(*int64)(unsafe.Add(c, uint32(l0)+32))
	f3 = fY ^ (fZ ^ (f0 ^ (f1 ^ f2)))
	D = f3 ^ base.I64_rotl(fF, b)
	e = 18
	aM = base.I64_rotl(D^fN, e)
	f4 = aK&(aL^a) ^ aM
	E = fL ^ base.I64_rotl(fS, b)
	f = 14
	aN = base.I64_rotl(E^fY, f)
	g = 44
	aO = base.I64_rotl(fD^C, g)
	aP = D ^ fR
	f5 = aN ^ aO&(aP^a)
	F = base.I64_rotl(f3, b) ^ fX
	h = 56
	aQ = base.I64_rotl(F^fG, h)
	i = 36
	aR = base.I64_rotl(D^fQ, i)
	j = 27
	aS = base.I64_rotl(E^f2, j)
	f6 = aQ ^ aR&(aS^a)
	k = 61
	aT = base.I64_rotl(B^fT, k)
	l = 20
	aU = base.I64_rotl(E^f1, l)
	n = 28
	aV = base.I64_rotl(F^fK, n)
	f7 = aT ^ aU&(aV^a)
	o = 2
	aW = base.I64_rotl(C^fA, o)
	p = 55
	aX = base.I64_rotl(F^fJ, p)
	q = 62
	aY = base.I64_rotl(B^fW, q)
	f8 = aW ^ aX&(aY^a)
	f9 = f4 ^ f5 ^ f6 ^ f7 ^ f8
	r = 25
	aZ = base.I64_rotl(F^fI, r)
	s = 8
	a0 = base.I64_rotl(E^fZ, s)
	ga = aZ ^ aM&(a0^a)
	t = 3
	a1 = base.I64_rotl(D^fP, t)
	u = 45
	a2 = base.I64_rotl(C^fB, u)
	gb = a1 ^ aT&(a2^a)
	v = 39
	a3 = base.I64_rotl(E^f0, v)
	w = 41
	a4 = base.I64_rotl(D^fO, w)
	gc = a3 ^ aW&(a4^a)
	x = 21
	a5 = base.I64_rotl(F^fH, x)
	y = 43
	a6 = base.I64_rotl(B^fV, y)
	gd = aN&(a5^a) ^ a6
	z = 10
	a7 = base.I64_rotl(C^fC, z)
	A = 15
	a8 = base.I64_rotl(B^fU, A)
	ge = a7 ^ aQ&(a8^a)
	gf = ga ^ gb ^ gc ^ gd ^ ge
	G = base.I64_rotl(f9, b) ^ gf
	gg = aS&(aQ^a) ^ a8
	a9 = base.I64_rotl(G^gg, x)
	gh = aY&(aW^a) ^ a4
	gi = aL&(aM^a) ^ a0
	gj = a5 ^ aP&(aN^a)
	gk = aV&(aT^a) ^ a2
	gl = gh ^ (gi ^ gj) ^ gk ^ gg
	gm = a0&(aZ^a) ^ aK
	gn = aX ^ a4&(a3^a)
	gp = a8&(a7^a) ^ aR
	gq = a2&(a1^a) ^ aU
	gr = a5&(a6^a) ^ aO
	gs = gm ^ (gn ^ (gp ^ gq) ^ gr)
	H = base.I64_rotl(gl, b) ^ gs
	ba = base.I64_rotl(H^ga, y)
	gt = a3&(aX^a) ^ aY
	gu = a7&(aR^a) ^ aS
	gv = aP ^ a6&(aO^a) ^ 2147516555
	gw = aV ^ a1&(aU^a)
	gx = aZ&(aK^a) ^ aL
	gy = gt ^ (gu ^ (gv ^ gw) ^ gx)
	I = gy ^ base.I64_rotl(gf, b)
	bb = base.I64_rotl(I^gq, g)
	gz = a9&(ba^a) ^ bb
	bc = base.I64_rotl(I^gp, u)
	J = base.I64_rotl(gs, b) ^ f9
	bd = base.I64_rotl(J^gx, t)
	K = base.I64_rotl(gy, b) ^ gl
	be = base.I64_rotl(K^f7, l)
	gA = bc&(bd^a) ^ be
	bf = base.I64_rotl(H^gb, d)
	bg = base.I64_rotl(K^f6, s)
	bh = base.I64_rotl(G^gi, r)
	gB = bf ^ bg&(bh^a)
	bi = base.I64_rotl(J^gw, i)
	bj = base.I64_rotl(H^ge, A)
	bk = base.I64_rotl(I^gm, z)
	gC = bi ^ bj&(bk^a)
	bl = base.I64_rotl(G^gk, p)
	bm = base.I64_rotl(J^gu, w)
	bn = base.I64_rotl(K^f4, v)
	gD = bl ^ bm&(bn^a)
	gE = gz ^ gA ^ gB ^ gC ^ gD
	bo = base.I64_rotl(K^f8, f)
	bp = J ^ gv
	gF = bo ^ bb&(bp^a)
	bq = base.I64_rotl(H^gc, k)
	br = base.I64_rotl(G^gj, n)
	gG = bq ^ be&(br^a)
	bs = base.I64_rotl(J^gt, e)
	bt = base.I64_rotl(I^gr, b)
	gH = bs ^ bf&(bt^a)
	bu = base.I64_rotl(G^gh, h)
	bv = base.I64_rotl(K^f5, j)
	gI = bu ^ bi&(bv^a)
	bw = base.I64_rotl(I^gn, o)
	bx = base.I64_rotl(H^gd, q)
	gJ = bw ^ bl&(bx^a)
	gK = gF ^ gG ^ gH ^ gI ^ gJ
	L = base.I64_rotl(gE, b) ^ gK
	gL = bp ^ ba&(bb^a) ^ -9223372036854775669
	by = L ^ gL
	gM = bx&(bw^a) ^ bm
	gN = bv&(bu^a) ^ bj
	gO = bt&(bs^a) ^ bg
	gP = br&(bq^a) ^ bc
	gQ = bp&(bo^a) ^ a9
	gR = gM ^ (gN ^ (gO ^ (gP ^ gQ)))
	N = base.I64_rotl(gR, b) ^ gE
	gS = bs&(bg^a) ^ bh
	bz = base.I64_rotl(N^gS, y)
	gT = bw&(bm^a) ^ bn
	gU = bu&(bj^a) ^ bk
	gV = bo&(a9^a) ^ ba
	gW = bq&(bc^a) ^ bd
	gX = gT ^ (gU ^ (gV ^ gW ^ gS))
	gY = bh&(bf^a) ^ bt
	gZ = bd&(be^a) ^ br
	g0 = bk&(bi^a) ^ bv
	g1 = bn&(bl^a) ^ bx
	g2 = gY ^ (gL ^ gZ) ^ g0 ^ g1
	O = base.I64_rotl(gX, b) ^ g2
	bA = base.I64_rotl(O^gA, g)
	g3 = by ^ bz&(bA^a) ^ -9223372036854742903
	bB = base.I64_rotl(gY^L, t)
	P = base.I64_rotl(g2, b) ^ gR
	bC = base.I64_rotl(P^gG, l)
	Q = base.I64_rotl(gK, b) ^ gX
	bD = base.I64_rotl(Q^gQ, n)
	g4 = bB&(bC^a) ^ bD
	bE = base.I64_rotl(O^gz, b)
	bF = base.I64_rotl(Q^gO, r)
	bG = base.I64_rotl(N^gW, d)
	g5 = bE ^ bF&(bG^a)
	bH = base.I64_rotl(P^gF, j)
	bI = base.I64_rotl(O^gB, z)
	bJ = base.I64_rotl(L^gZ, i)
	g6 = bH ^ bI&(bJ^a)
	bK = base.I64_rotl(N^gV, q)
	bL = base.I64_rotl(P^gH, v)
	bM = base.I64_rotl(Q^gP, p)
	g7 = bK ^ bL&(bM^a)
	g8 = g3 ^ g4 ^ g5 ^ g6 ^ g7
	bN = base.I64_rotl(Q^gN, x)
	bO = base.I64_rotl(P^gJ, f)
	g9 = bN ^ by&(bO^a)
	bP = base.I64_rotl(O^gC, u)
	bQ = base.I64_rotl(N^gT, k)
	ha = bP ^ bD&(bQ^a)
	bR = base.I64_rotl(P^gI, s)
	bS = base.I64_rotl(L^g1, e)
	hb = bR ^ bE&(bS^a)
	bT = base.I64_rotl(N^gU, A)
	bU = base.I64_rotl(Q^gM, h)
	hc = bT ^ bH&(bU^a)
	bV = base.I64_rotl(O^gD, o)
	bW = base.I64_rotl(L^g0, w)
	hd = bK&(bV^a) ^ bW
	he = g9 ^ ha ^ hb ^ hc ^ hd
	R = base.I64_rotl(g8, b) ^ he
	hf = bM&(bK^a) ^ bV
	bX = base.I64_rotl(R^hf, f)
	hg = bG&(bE^a) ^ bS
	hh = bA&(by^a) ^ bO
	hi = bC&(bD^a) ^ bQ
	hj = bJ&(bH^a) ^ bU
	hk = hg ^ (hh ^ hi) ^ hj ^ hf
	hl = bS&(bR^a) ^ bF
	hm = bO&(bN^a) ^ bz
	hn = bQ&(bP^a) ^ bB
	ho = bU&(bT^a) ^ bI
	hp = bV&(bW^a) ^ bL
	hq = hl ^ (hm ^ hn) ^ ho ^ hp
	S = base.I64_rotl(hk, b) ^ hq
	bY = base.I64_rotl(S^hc, x)
	hr = bW&(bL^a) ^ bM
	hs = bN&(bz^a) ^ bA
	ht = bP&(bB^a) ^ bC
	hu = bR&(bF^a) ^ bG
	hv = bT&(bI^a) ^ bJ
	hw = hr ^ (hs ^ ht ^ hu ^ hv)
	T = hw ^ base.I64_rotl(he, b)
	bZ = base.I64_rotl(T^hl, y)
	hx = bX&(bY^a) ^ bZ
	b0 = base.I64_rotl(hp^T, k)
	U = base.I64_rotl(hq, b) ^ g8
	b1 = base.I64_rotl(U^hv, u)
	V = base.I64_rotl(hw, b) ^ hk
	b2 = base.I64_rotl(V^g5, t)
	hy = b0&(b1^a) ^ b2
	b3 = base.I64_rotl(S^hb, r)
	b4 = base.I64_rotl(V^g7, e)
	b5 = base.I64_rotl(R^hj, s)
	hz = b3 ^ b4&(b5^a)
	b6 = base.I64_rotl(U^hu, z)
	b7 = base.I64_rotl(S^hd, h)
	b8 = base.I64_rotl(T^ho, A)
	hA = b6 ^ b7&(b8^a)
	b9 = base.I64_rotl(R^hg, v)
	ca = base.I64_rotl(U^hr, o)
	cb = base.I64_rotl(V^g6, w)
	hB = b9 ^ ca&(cb^a)
	hC = hx ^ hy ^ hz ^ hA ^ hB
	cc = V ^ g3
	cd = base.I64_rotl(U^ht, g)
	hD = cc ^ bZ&(cd^a) ^ -9223372036854743037
	ce = base.I64_rotl(S^g9, n)
	cf = base.I64_rotl(R^hi, l)
	hE = ce ^ b2&(cf^a)
	cg = base.I64_rotl(U^hs, b)
	ch = base.I64_rotl(T^hn, d)
	hF = cg ^ b3&(ch^a)
	ci = base.I64_rotl(R^hh, j)
	cj = base.I64_rotl(V^g4, i)
	hG = ci ^ b6&(cj^a)
	ck = base.I64_rotl(T^hm, q)
	cl = base.I64_rotl(S^ha, p)
	hH = ck ^ b9&(cl^a)
	hI = hD ^ hE ^ hF ^ hG ^ hH
	W = base.I64_rotl(hC, b) ^ hI
	hJ = b1&(b2^a) ^ cf
	cm = base.I64_rotl(W^hJ, g)
	hK = cb&(b9^a) ^ cl
	hL = b8&(b6^a) ^ cj
	hM = bY&(bZ^a) ^ cd
	hN = b5&(b3^a) ^ ch
	hO = hK ^ (hL ^ (hM ^ hJ ^ hN))
	hP = ch&(cg^a) ^ b4
	hQ = cd&(cc^a) ^ bX
	hR = cf&(ce^a) ^ b0
	hS = cj&(ci^a) ^ b7
	hT = cl&(ck^a) ^ ca
	hU = hP ^ (hQ ^ hR) ^ hS ^ hT
	X = base.I64_rotl(hO, b) ^ hU
	cn = X ^ hD
	hV = ck&(ca^a) ^ cb
	hW = ci&(b7^a) ^ b8
	hX = cg&(b4^a) ^ b5
	hY = cc&(bX^a) ^ bY
	hZ = ce&(b0^a) ^ b1
	h0 = hV ^ (hW ^ (hX ^ (hY ^ hZ)))
	Y = h0 ^ base.I64_rotl(hI, b)
	co = base.I64_rotl(Y^hT, f)
	h1 = cm&(cn^a) ^ co
	Z = base.I64_rotl(h0, b) ^ hO
	cp = base.I64_rotl(Z^hB, k)
	cq = base.I64_rotl(Y^hR, l)
	aa = base.I64_rotl(hU, b) ^ hC
	cr = base.I64_rotl(aa^hY, n)
	h2 = cp ^ cq&(cr^a)
	cs = base.I64_rotl(X^hH, e)
	ct = base.I64_rotl(Z^hy, d)
	cu = base.I64_rotl(W^hM, b)
	h3 = cs ^ ct&(cu^a)
	cv = base.I64_rotl(aa^hV, h)
	cw = base.I64_rotl(X^hE, i)
	cx = base.I64_rotl(Y^hQ, j)
	h4 = cv ^ cw&(cx^a)
	cy = base.I64_rotl(W^hK, o)
	cz = base.I64_rotl(aa^hZ, p)
	cA = base.I64_rotl(Z^hx, q)
	h5 = cy ^ cz&(cA^a)
	h6 = h1 ^ h2 ^ h3 ^ h4 ^ h5
	cB = base.I64_rotl(Z^hz, y)
	cC = base.I64_rotl(aa^hW, x)
	h7 = cB ^ co&(cC^a)
	cD = base.I64_rotl(X^hF, t)
	cE = base.I64_rotl(W^hL, u)
	h8 = cD ^ cp&(cE^a)
	cF = base.I64_rotl(aa^hX, r)
	cG = base.I64_rotl(Y^hS, s)
	h9 = cF ^ cs&(cG^a)
	cH = base.I64_rotl(W^hN, z)
	cI = base.I64_rotl(Z^hA, A)
	ia = cH ^ cv&(cI^a)
	cJ = base.I64_rotl(Y^hP, v)
	cK = base.I64_rotl(X^hG, w)
	ib = cJ ^ cy&(cK^a)
	ic = h7 ^ h8 ^ h9 ^ ia ^ ib
	ab = base.I64_rotl(h6, b) ^ ic
	id = cx&(cv^a) ^ cI
	cL = base.I64_rotl(ab^id, x)
	ie = cu&(cs^a) ^ cG
	ig = cn&(co^a) ^ cC
	ih = cr&(cp^a) ^ cE
	ii = cA&(cy^a) ^ cK
	ij = ie ^ (ig ^ ih) ^ id ^ ii
	ik = cK&(cJ^a) ^ cz
	il = cI&(cH^a) ^ cw
	im = cC&(cB^a) ^ cm
	in = cE&(cD^a) ^ cq
	io = cG&(cF^a) ^ ct
	ip = ik ^ (il ^ (im ^ in ^ io))
	ac = base.I64_rotl(ij, b) ^ ip
	cM = base.I64_rotl(ac^h9, y)
	iq = cH&(cw^a) ^ cx
	ir = cn ^ cB&(cm^a) ^ -9223372036854743038
	is = cD&(cq^a) ^ cr
	it = cF&(ct^a) ^ cu
	iu = cJ&(cz^a) ^ cA
	iv = iq ^ (ir ^ is ^ it) ^ iu
	ad = iv ^ base.I64_rotl(ic, b)
	cN = base.I64_rotl(ad^in, g)
	iw = cL&(cM^a) ^ cN
	cO = base.I64_rotl(il^ad, u)
	ae = base.I64_rotl(ip, b) ^ h6
	cP = base.I64_rotl(ae^it, t)
	af = base.I64_rotl(iv, b) ^ ij
	cQ = base.I64_rotl(af^h2, l)
	ix = cO&(cP^a) ^ cQ
	cR = base.I64_rotl(ac^h8, d)
	cS = base.I64_rotl(af^h4, s)
	cT = base.I64_rotl(ab^ie, r)
	iy = cR ^ cS&(cT^a)
	cU = base.I64_rotl(ae^is, i)
	cV = base.I64_rotl(ac^ia, A)
	cW = base.I64_rotl(ad^io, z)
	iz = cU ^ cV&(cW^a)
	cX = base.I64_rotl(ab^ih, p)
	cY = base.I64_rotl(ae^iq, w)
	cZ = base.I64_rotl(af^h3, v)
	iA = cX ^ cY&(cZ^a)
	iB = iw ^ ix ^ iy ^ iz ^ iA
	c0 = ae ^ ir
	c1 = base.I64_rotl(af^h5, f)
	iC = cN&(c0^a) ^ c1
	c2 = base.I64_rotl(ac^ib, k)
	c3 = base.I64_rotl(ab^ig, n)
	iD = c2 ^ cQ&(c3^a)
	c4 = base.I64_rotl(ae^iu, e)
	c5 = base.I64_rotl(ad^im, b)
	iE = c4 ^ cR&(c5^a)
	c6 = base.I64_rotl(ab^ii, h)
	c7 = base.I64_rotl(af^h1, j)
	iF = c6 ^ cU&(c7^a)
	c8 = base.I64_rotl(ad^ik, o)
	c9 = base.I64_rotl(ac^h7, q)
	iG = c8 ^ cX&(c9^a)
	iH = iC ^ iD ^ iE ^ iF ^ iG
	ag = base.I64_rotl(iB, b) ^ iH
	iI = c0 ^ cM&(cN^a) ^ -9223372036854775680
	da = ag ^ iI
	iJ = c9&(c8^a) ^ cY
	iK = c7&(c6^a) ^ cV
	iL = c5&(c4^a) ^ cS
	iM = c0&(c1^a) ^ cL
	iN = c3&(c2^a) ^ cO
	iO = iJ ^ (iK ^ (iL ^ (iM ^ iN)))
	ah = base.I64_rotl(iO, b) ^ iB
	iP = c4&(cS^a) ^ cT
	db = base.I64_rotl(ah^iP, y)
	iQ = c6&(cV^a) ^ cW
	iR = c1&(cL^a) ^ cM
	iS = c2&(cO^a) ^ cP
	iT = c8&(cY^a) ^ cZ
	iU = iQ ^ (iR ^ iS ^ iP) ^ iT
	iV = cW&(cU^a) ^ c7
	iW = cT&(cR^a) ^ c5
	iX = cP&(cQ^a) ^ c3
	iY = cZ&(cX^a) ^ c9
	iZ = iV ^ (iW ^ (iI ^ iX)) ^ iY
	ai = base.I64_rotl(iU, b) ^ iZ
	dc = base.I64_rotl(ai^ix, g)
	i0 = da ^ db&(dc^a) ^ 32778
	dd = base.I64_rotl(iW^ag, t)
	aj = base.I64_rotl(iZ, b) ^ iO
	de = base.I64_rotl(aj^iD, l)
	ak = base.I64_rotl(iH, b) ^ iU
	df = base.I64_rotl(ak^iM, n)
	i1 = dd&(de^a) ^ df
	dg = base.I64_rotl(ai^iw, b)
	dh = base.I64_rotl(ak^iL, r)
	di = base.I64_rotl(ah^iS, d)
	i2 = dg ^ dh&(di^a)
	dj = base.I64_rotl(aj^iC, j)
	dk = base.I64_rotl(ai^iy, z)
	dl = base.I64_rotl(ag^iX, i)
	i3 = dj ^ dk&(dl^a)
	dm = base.I64_rotl(ah^iR, q)
	dn = base.I64_rotl(aj^iE, v)
	do = base.I64_rotl(ak^iN, p)
	i4 = dm ^ dn&(do^a)
	i5 = i0 ^ i1 ^ i2 ^ i3 ^ i4
	dp = base.I64_rotl(ak^iK, x)
	dq = base.I64_rotl(aj^iG, f)
	i6 = dp ^ da&(dq^a)
	dr = base.I64_rotl(ah^iT, k)
	ds = base.I64_rotl(ai^iz, u)
	i7 = df&(dr^a) ^ ds
	dt = base.I64_rotl(aj^iF, s)
	du = base.I64_rotl(ag^iY, e)
	i8 = dt ^ dg&(du^a)
	dv = base.I64_rotl(ah^iQ, A)
	dw = base.I64_rotl(ak^iJ, h)
	i9 = dv ^ dj&(dw^a)
	dx = base.I64_rotl(ai^iA, o)
	dy = base.I64_rotl(ag^iV, w)
	ja = dm&(dx^a) ^ dy
	jb = i6 ^ i7 ^ i8 ^ i9 ^ ja
	al = base.I64_rotl(i5, b) ^ jb
	jc = do&(dm^a) ^ dx
	dz = base.I64_rotl(al^jc, f)
	jd = di&(dg^a) ^ du
	je = dc&(da^a) ^ dq
	jf = de&(df^a) ^ dr
	jg = dl&(dj^a) ^ dw
	jh = jd ^ (je ^ jf) ^ jg ^ jc
	ji = du&(dt^a) ^ dh
	jj = dq&(dp^a) ^ db
	jk = dr&(ds^a) ^ dd
	jl = dw&(dv^a) ^ dk
	jm = dx&(dy^a) ^ dn
	jn = ji ^ (jj ^ jk) ^ jl ^ jm
	am = base.I64_rotl(jh, b) ^ jn
	dA = base.I64_rotl(am^i9, x)
	jo = dy&(dn^a) ^ do
	jp = dp&(db^a) ^ dc
	jq = ds&(dd^a) ^ de
	jr = dt&(dh^a) ^ di
	js = dv&(dk^a) ^ dl
	jt = jo ^ (jp ^ jq ^ jr ^ js)
	an = base.I64_rotl(jb, b) ^ jt
	dB = base.I64_rotl(an^ji, y)
	ju = dz&(dA^a) ^ dB
	dC = base.I64_rotl(jm^an, k)
	ao = base.I64_rotl(jn, b) ^ i5
	dD = base.I64_rotl(ao^js, u)
	ap = base.I64_rotl(jt, b) ^ jh
	dE = base.I64_rotl(ap^i2, t)
	jv = dC&(dD^a) ^ dE
	dF = base.I64_rotl(am^i8, r)
	dG = base.I64_rotl(ap^i4, e)
	dH = base.I64_rotl(al^jg, s)
	jw = dF ^ dG&(dH^a)
	dI = base.I64_rotl(ao^jr, z)
	dJ = base.I64_rotl(am^ja, h)
	dK = base.I64_rotl(an^jl, A)
	jx = dI ^ dJ&(dK^a)
	dL = base.I64_rotl(al^jd, v)
	dM = base.I64_rotl(ao^jo, o)
	dN = base.I64_rotl(ap^i3, w)
	jy = dL ^ dM&(dN^a)
	jz = ju ^ jv ^ jw ^ jx ^ jy
	dO = ap ^ i0
	dP = base.I64_rotl(ao^jq, g)
	jA = dO ^ dB&(dP^a) ^ -9223372034707292150
	dQ = base.I64_rotl(am^i6, n)
	dR = base.I64_rotl(al^jf, l)
	jB = dQ ^ dE&(dR^a)
	dS = base.I64_rotl(ao^jp, b)
	dT = base.I64_rotl(an^jk, d)
	jC = dS ^ dF&(dT^a)
	dU = base.I64_rotl(al^je, j)
	dV = base.I64_rotl(ap^i1, i)
	jD = dU ^ dI&(dV^a)
	dW = base.I64_rotl(an^jj, q)
	dX = base.I64_rotl(am^i7, p)
	jE = dW ^ dL&(dX^a)
	jF = jA ^ jB ^ jC ^ jD ^ jE
	aq = base.I64_rotl(jz, b) ^ jF
	jG = dD&(dE^a) ^ dR
	dY = base.I64_rotl(aq^jG, g)
	jH = dN&(dL^a) ^ dX
	jI = dK&(dI^a) ^ dV
	jJ = dA&(dB^a) ^ dP
	jK = dH&(dF^a) ^ dT
	jL = jH ^ (jI ^ (jJ ^ jG ^ jK))
	jM = dT&(dS^a) ^ dG
	jN = dP&(dO^a) ^ dz
	jO = dR&(dQ^a) ^ dC
	jP = dV&(dU^a) ^ dJ
	jQ = dX&(dW^a) ^ dM
	jR = jM ^ (jN ^ jO) ^ jP ^ jQ
	ar = base.I64_rotl(jL, b) ^ jR
	dZ = ar ^ jA
	jS = dW&(dM^a) ^ dN
	jT = dU&(dJ^a) ^ dK
	jU = dS&(dG^a) ^ dH
	jV = dO&(dz^a) ^ dA
	jW = dQ&(dC^a) ^ dD
	jX = jS ^ (jT ^ (jU ^ (jV ^ jW)))
	as = jX ^ base.I64_rotl(jF, b)
	d0 = base.I64_rotl(as^jQ, f)
	jY = dY&(dZ^a) ^ d0
	at = base.I64_rotl(jX, b) ^ jL
	d1 = base.I64_rotl(at^jy, k)
	d2 = base.I64_rotl(as^jO, l)
	au = base.I64_rotl(jR, b) ^ jz
	d3 = base.I64_rotl(au^jV, n)
	jZ = d1 ^ d2&(d3^a)
	d4 = base.I64_rotl(ar^jE, e)
	d5 = base.I64_rotl(at^jv, d)
	d6 = base.I64_rotl(aq^jJ, b)
	j0 = d4 ^ d5&(d6^a)
	d7 = base.I64_rotl(au^jS, h)
	d8 = base.I64_rotl(ar^jB, i)
	d9 = base.I64_rotl(as^jN, j)
	j1 = d7 ^ d8&(d9^a)
	ea = base.I64_rotl(aq^jH, o)
	eb = base.I64_rotl(au^jW, p)
	ec = base.I64_rotl(at^ju, q)
	j2 = ea ^ eb&(ec^a)
	j3 = jY ^ jZ ^ j0 ^ j1 ^ j2
	ed = base.I64_rotl(at^jw, y)
	ee = base.I64_rotl(au^jT, x)
	j4 = ed ^ d0&(ee^a)
	ef = base.I64_rotl(ar^jC, t)
	eg = base.I64_rotl(aq^jI, u)
	j5 = ef ^ d1&(eg^a)
	eh = base.I64_rotl(au^jU, r)
	ei = base.I64_rotl(as^jP, s)
	j6 = eh ^ d4&(ei^a)
	ej = base.I64_rotl(aq^jK, z)
	ek = base.I64_rotl(at^jx, A)
	j7 = ej ^ d7&(ek^a)
	el = base.I64_rotl(as^jM, v)
	em = base.I64_rotl(ar^jD, w)
	j8 = el ^ ea&(em^a)
	j9 = j4 ^ j5 ^ j6 ^ j7 ^ j8
	av = base.I64_rotl(j3, b) ^ j9
	ka = d9&(d7^a) ^ ek
	en = base.I64_rotl(av^ka, x)
	kb = d6&(d4^a) ^ ei
	kc = dZ&(d0^a) ^ ee
	kd = d3&(d1^a) ^ eg
	ke = ec&(ea^a) ^ em
	kf = kb ^ (kc ^ kd) ^ ka ^ ke
	kg = em&(el^a) ^ eb
	kh = ek&(ej^a) ^ d8
	ki = ee&(ed^a) ^ dY
	kj = eg&(ef^a) ^ d2
	kk = ei&(eh^a) ^ d5
	kl = kg ^ (kh ^ (ki ^ kj ^ kk))
	aw = base.I64_rotl(kf, b) ^ kl
	eo = base.I64_rotl(aw^j6, y)
	km = ej&(d8^a) ^ d9
	kn = dZ ^ ed&(dY^a) ^ -9223372034707259263
	ko = ef&(d2^a) ^ d3
	kp = eh&(d5^a) ^ d6
	kq = el&(eb^a) ^ ec
	kr = km ^ (kn ^ ko ^ kp) ^ kq
	ax = kr ^ base.I64_rotl(j9, b)
	ep = base.I64_rotl(ax^kj, g)
	ks = en&(eo^a) ^ ep
	eq = base.I64_rotl(kh^ax, u)
	ay = base.I64_rotl(kl, b) ^ j3
	er = base.I64_rotl(ay^kp, t)
	az = base.I64_rotl(kr, b) ^ kf
	es = base.I64_rotl(az^jZ, l)
	kt = eq&(er^a) ^ es
	et = base.I64_rotl(aw^j5, d)
	eu = base.I64_rotl(az^j1, s)
	ev = base.I64_rotl(av^kb, r)
	ku = et ^ eu&(ev^a)
	ew = base.I64_rotl(ay^ko, i)
	ex = base.I64_rotl(aw^j7, A)
	ey = base.I64_rotl(ax^kk, z)
	kv = ew ^ ex&(ey^a)
	ez = base.I64_rotl(av^kd, p)
	eA = base.I64_rotl(ay^km, w)
	eB = base.I64_rotl(az^j0, v)
	kw = ez ^ eA&(eB^a)
	kx = ks ^ kt ^ ku ^ kv ^ kw
	eC = ay ^ kn
	eD = base.I64_rotl(az^j2, f)
	ky = ep&(eC^a) ^ eD
	eE = base.I64_rotl(aw^j8, k)
	eF = base.I64_rotl(av^kc, n)
	kz = eE ^ es&(eF^a)
	eG = base.I64_rotl(ay^kq, e)
	eH = base.I64_rotl(ax^ki, b)
	kA = eG ^ et&(eH^a)
	eI = base.I64_rotl(av^ke, h)
	eJ = base.I64_rotl(az^jY, j)
	kB = eI ^ ew&(eJ^a)
	eK = base.I64_rotl(ax^kg, o)
	eL = base.I64_rotl(aw^j4, q)
	kC = eK ^ ez&(eL^a)
	kD = ky ^ kz ^ kA ^ kB ^ kC
	aA = base.I64_rotl(kx, b) ^ kD
	kE = eC ^ eo&(ep^a) ^ -9223372036854742912
	eM = aA ^ kE
	kF = ey&(ew^a) ^ eJ
	kG = er&(es^a) ^ eF
	kH = ev&(et^a) ^ eH
	kI = eB&(ez^a) ^ eL
	kJ = kF ^ (kE ^ kG ^ kH) ^ kI
	kK = eJ&(eI^a) ^ ex
	kL = eH&(eG^a) ^ eu
	kM = eC&(eD^a) ^ en
	kN = eF&(eE^a) ^ eq
	kO = eL&(eK^a) ^ eA
	kP = kK ^ (kL ^ (kM ^ kN)) ^ kO
	aB = base.I64_rotl(kJ, b) ^ kP
	eN = base.I64_rotl(aB^kC, f)
	kQ = eD&(en^a) ^ eo
	kR = eE&(eq^a) ^ er
	kS = eG&(eu^a) ^ ev
	kT = eI&(ex^a) ^ ey
	kU = eK&(eA^a) ^ eB
	kV = kQ ^ kR ^ kS ^ kT ^ kU
	aC = kV ^ base.I64_rotl(kD, b)
	eO = base.I64_rotl(aC^kK, x)
	kW = eM&(eN^a) ^ eO
	aD = base.I64_rotl(kV, b) ^ kJ
	eP = base.I64_rotl(aD^kv, u)
	eQ = base.I64_rotl(aC^kM, n)
	aE = base.I64_rotl(kP, b) ^ kx
	eR = base.I64_rotl(aE^kU, k)
	kX = eP ^ eQ&(eR^a)
	eS = base.I64_rotl(aB^kB, s)
	eT = base.I64_rotl(aD^ks, b)
	eU = base.I64_rotl(aA^kI, e)
	kY = eS ^ eT&(eU^a)
	eV = base.I64_rotl(aE^kT, A)
	eW = base.I64_rotl(aB^ky, j)
	eX = base.I64_rotl(aC^kO, h)
	kZ = eV ^ eW&(eX^a)
	eY = base.I64_rotl(aA^kF, w)
	eZ = base.I64_rotl(aE^kQ, q)
	e0 = base.I64_rotl(aD^kw, o)
	k0 = eY ^ eZ&(e0^a)
	k1 = kW ^ kX ^ kY ^ kZ ^ k0
	e1 = base.I64_rotl(aD^kt, g)
	e2 = base.I64_rotl(aE^kS, y)
	k2 = e1 ^ eO&(e2^a)
	e3 = base.I64_rotl(aB^kz, l)
	e4 = base.I64_rotl(aA^kH, t)
	k3 = e3 ^ eP&(e4^a)
	e5 = base.I64_rotl(aE^kR, d)
	e6 = base.I64_rotl(aC^kL, r)
	k4 = e5 ^ eS&(e6^a)
	e7 = base.I64_rotl(aA^kG, i)
	e8 = base.I64_rotl(aD^ku, z)
	k5 = e7 ^ eV&(e8^a)
	e9 = base.I64_rotl(aC^kN, p)
	fa = base.I64_rotl(aB^kA, v)
	k6 = e9 ^ eY&(fa^a)
	k7 = k2 ^ k3 ^ k4 ^ k5 ^ k6
	aF = base.I64_rotl(k1, b) ^ k7
	k8 = eN&(eO^a) ^ e2
	fb = base.I64_rotl(aF^k8, q)
	k9 = e0&(eY^a) ^ fa
	la = eR&(eP^a) ^ e4
	lb = eU&(eS^a) ^ e6
	lc = eX&(eV^a) ^ e8
	ld = k9 ^ (k8 ^ la ^ lb ^ lc)
	le = e8&(e7^a) ^ eW
	lf = e6&(e5^a) ^ eT
	lg = eM ^ e2&(e1^a) ^ 2147483649
	lh = e4&(e3^a) ^ eQ
	li = fa&(e9^a) ^ eZ
	lj = le ^ (lf ^ (lg ^ lh)) ^ li
	aG = base.I64_rotl(ld, b) ^ lj
	fc = base.I64_rotl(aG^k6, o)
	lk = e1&(eM^a) ^ eN
	ll = e3&(eQ^a) ^ eR
	lm = e5&(eT^a) ^ eU
	ln = e7&(eW^a) ^ eX
	lo = e9&(eZ^a) ^ e0
	lp = lk ^ ll ^ lm ^ ln ^ lo
	aH = lp ^ base.I64_rotl(k7, b)
	fd = base.I64_rotl(aH^le, w)
	*(*int64)(unsafe.Add(c, uint32(l0)+184)) = fb&(fc^a) ^ fd
	aI = base.I64_rotl(lj, b) ^ k1
	fe = base.I64_rotl(aI^lm, v)
	aJ = base.I64_rotl(lp, b) ^ ld
	ff = base.I64_rotl(aJ^kX, p)
	*(*int64)(unsafe.Add(c, uint32(l0)+160)) = fe&(ff^a) ^ fb
	fg = base.I64_rotl(aF^lc, A)
	fh = base.I64_rotl(aI^lk, j)
	fi = base.I64_rotl(aJ^k0, h)
	*(*int64)(unsafe.Add(c, uint32(l0)+144)) = fg ^ fh&(fi^a)
	fj = base.I64_rotl(aH^lh, i)
	fk = base.I64_rotl(aG^k4, z)
	*(*int64)(unsafe.Add(c, uint32(l0)+128)) = fj ^ fg&(fk^a)
	fl = base.I64_rotl(aH^li, e)
	fm = base.I64_rotl(aF^la, d)
	fn = base.I64_rotl(aG^k2, b)
	*(*int64)(unsafe.Add(c, uint32(l0)+112)) = fl ^ fm&(fn^a)
	fo = base.I64_rotl(aI^ln, s)
	fp = base.I64_rotl(aJ^kY, r)
	*(*int64)(unsafe.Add(c, uint32(l0)+88)) = fo&(fp^a) ^ fm
	fq = base.I64_rotl(aF^k9, k)
	fr = base.I64_rotl(aI^ll, l)
	fs = base.I64_rotl(aJ^kW, n)
	*(*int64)(unsafe.Add(c, uint32(l0)+72)) = fq ^ fr&(fs^a)
	ft = base.I64_rotl(aH^lf, t)
	fu = base.I64_rotl(aG^k5, u)
	*(*int64)(unsafe.Add(c, uint32(l0)+56)) = ft ^ fq&(fu^a)
	fv = base.I64_rotl(aI^lo, f)
	fw = base.I64_rotl(aG^k3, g)
	fx = aH ^ lg
	*(*int64)(unsafe.Add(c, uint32(l0)+32)) = fv ^ fw&(fx^a)
	fy = base.I64_rotl(aF^lb, y)
	fz = base.I64_rotl(aJ^kZ, x)
	*(*int64)(unsafe.Add(c, uint32(l0)+16)) = fy ^ fv&(fz^a)
	*(*int64)(unsafe.Add(c, uint32(l0)+192)) = ff&(fb^a) ^ fc
	*(*int64)(unsafe.Add(c, uint32(l0)+176)) = fc&(fd^a) ^ fe
	*(*int64)(unsafe.Add(c, uint32(l0)+168)) = fd&(fe^a) ^ ff
	*(*int64)(unsafe.Add(c, uint32(l0)+152)) = fj&(fh^a) ^ fi
	*(*int64)(unsafe.Add(c, uint32(l0)+136)) = fi&(fg^a) ^ fk
	*(*int64)(unsafe.Add(c, uint32(l0)+120)) = fk&(fj^a) ^ fh
	*(*int64)(unsafe.Add(c, uint32(l0)+104)) = fn&(fl^a) ^ fo
	*(*int64)(unsafe.Add(c, uint32(l0)+96)) = fl&(fo^a) ^ fp
	*(*int64)(unsafe.Add(c, uint32(l0)+80)) = fp&(fm^a) ^ fn
	*(*int64)(unsafe.Add(c, uint32(l0)+64)) = fs&(fq^a) ^ fu
	*(*int64)(unsafe.Add(c, uint32(l0)+48)) = fu&(ft^a) ^ fr
	*(*int64)(unsafe.Add(c, uint32(l0)+40)) = ft&(fr^a) ^ fs
	*(*int64)(unsafe.Add(c, uint32(l0)+24)) = fx&(fv^a) ^ fz
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = fz&(fy^a) ^ fw
	*(*int64)(unsafe.Add(c, uint32(l0))) = fx ^ fy&(fw^a) ^ -9223372034707259384
	return
}
