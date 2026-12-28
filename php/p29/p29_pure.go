//go:build !arm64 && !amd64

package p29

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p28"
	"unsafe"
)

func Fn1725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bu, mb, b, bv, mc, fW, md, me, fX, mf, i, bw, mg, mh, fY, fZ int32
	var mi, mj, A, cQ, mk, f0, bx, ml, mm, mn, mo, mp, mq, mr, ms, mt int32
	var mu, mv, aR, by, mw, mx, my, f1, f2, mz, mA, mB, mC, cR, f3, bz int32
	var mD, f4, f5, x, ac, mE, mF, mG, cS, mH, cT, mI, f6, mJ, mK, mL int32
	var bA, cU, mM, f7, f8, cV, mN, mO, mP, cW, f9, ga, gb, cX, gc, gd int32
	var bB, mQ, mR, cY, c, ge, gf, cZ, gg, gh, mS, aS, c0, gi, bC, gj int32
	var mT, gk, gl, gm, aT, bD, gn, mU, mV, gp, gq, mW, gr, bE, mX, mY int32
	var B, mZ, m0, m1, c1, m2, gs, gt, gu, gv, gw, gx, m3, gy, m4, c2 int32
	var c3, bF, gz, gA, m5, bG, bH, aU, gB, I, gC, gD, m6, bI, c4, aV int32
	var m7, gE, m8, c5, aW, m9, na, c6, nb, nc, nd, D, c7, ne, c8, nf int32
	var gF, gG, gH, bJ, ng, nh, ni, nj, nk, gI, c9, gJ, nl, nm, aX, da int32
	var gK, nn, no, gL, np, nq, nr, ns, nt, aY, db, gM, dc, gN, gO, dd int32
	var gP, r, nu, nv, gQ, gR, gS, gT, gU, de, ad, df, aZ, gV, dg, gW int32
	var gX, bK, bL, gY, gZ, nw, g0, g1, g2, g3, g4, g5, dh, ae, di, a0 int32
	var g6, dj, g7, g8, bM, bN, g9, ha, nx, hb, hc, hd, af, T, a1, dk int32
	var he, ny, hf, bO, nz, nA, nB, nC, nD, nE, bP, hg, J, hh, dl, hi int32
	var ag, bQ, hj, hk, dm, ah, dn, a2, hl, do, hm, hn, bR, bS, ho, hp int32
	var nF, hq, hr, hs, v, ht, hu, hv, hw, U, nG, a3, dp, nH, nI, bT int32
	var V, ai, W, K, dq, dr, nJ, nK, hx, hy, X, aj, bU, hz, hA, ds int32
	var ak, dt, a4, hB, du, hC, hD, bV, bW, hE, hF, nL, hG, hH, hI, s int32
	var hJ, hK, bX, bY, nM, al, a5, dv, nN, nO, bZ, Y, am, an, Z, nP int32
	var hL, hM, hN, hO, a6, a7, y, dw, dx, hP, dy, ao, dz, a8, hQ, dA int32
	var hR, hS, b0, b1, hT, hU, nQ, dB, hV, dC, ap, dD, a9, hW, dE, hX int32
	var hY, b2, b3, hZ, h0, nR, dF, h1, dG, aq, dH, ba, h2, dI, h3, h4 int32
	var b4, b5, h5, h6, nS, dJ, h7, dK, ar, dL, bb, h8, dM, h9, ia, b6 int32
	var b7, ib, ic, nT, b8, b9, id, dN, ie, dO, nU, nV, as, at, dP, ig int32
	var nW, nX, nY, nZ, n0, n1, n2, n3, dQ, ih, aa, ii, ca, dR, ij, cb int32
	var au, dS, dT, n4, n5, n6, ik, bc, dU, il, im, in, n7, n8, n9, oa int32
	var ob, io, oc, bd, ip, iq, cc, be, ir, is, it, cd, ce, q, iu, l int32
	var od, oe, iv, of, og, oh, iw, oi, oj, ok, ol, om, on, oo, op, oq int32
	var or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, ix, oC, oD, oE, o int32
	var t, oF, iy, iz, iA, av, oG, aw, dV, oH, oI, oJ, oK, oL, oM, oN int32
	var oO, w, z, dW, oP, cf, cg, ax, ch, dX, dY, iB, L, oQ, iC, dZ int32
	var iD, oR, d0, iE, d1, oS, iF, oT, d2, d3, oU, ci, cj, oV, oW, d int32
	var oX, iG, iH, iI, N, p, iJ, iK, bf, O, P, ck, oY, iL, d4, j int32
	var d5, C, oZ, cl, o0, iM, o1, iN, iO, o2, cm, d6, o3, o4, o5, o6 int32
	var o7, iP, iQ, iR, iS, iT, iU, iV, iW, d7, iX, ay, d8, d9, iY, iZ int32
	var az, ea, cn, i0, o8, eb, i1, o9, ec, i2, pa, pb, i3, pc, pd, i4 int32
	var pe, pf, i5, aA, pg, ph, pi, i6, pj, i7, pk, i8, i9, f, g, h int32
	var ja, pl, pm, jb, pn, ed, jc, po, bg, pp, ee, ef, pq, pr, ps, pt int32
	var pu, pv, jd, je, bh, jf, jg, co, bi, jh, ji, jj, eg, cp, jk, eh int32
	var jl, aB, ei, ej, n, jm, pw, ek, jn, jo, jp, px, aC, el, em, jq int32
	var py, en, jr, aD, eo, ep, js, pz, eq, jt, aE, er, es, ju, pA, et int32
	var jv, aF, eu, ev, jw, pB, ew, jx, jy, pC, pD, aG, ex, ey, jz, pE int32
	var ez, jA, aH, eA, eB, jB, pF, eC, jC, aI, eD, eE, jD, pG, eF, jE int32
	var aJ, eG, eH, jF, pH, eI, jG, jH, pI, pJ, aK, eJ, eK, jI, pK, cq int32
	var aL, eL, eM, jJ, pL, eN, jK, pM, eO, eP, cr, jL, jM, jN, jO, jP int32
	var eQ, eR, pN, eS, eT, cs, jQ, jR, jS, jT, jU, eU, eV, eW, eX, ct int32
	var jV, jW, jX, jY, jZ, eY, eZ, e0, e1, cu, j0, j1, j2, j3, j4, e2 int32
	var e3, e4, e5, cv, j5, j6, j7, j8, j9, e6, e7, e8, e9, cw, ka, kb int32
	var kc, kd, ke, fa, fb, fc, fd, cx, kf, kg, kh, ki, kj, fe, ff, k int32
	var e, kk, pO, pP, pQ, pR, pS, pT, pU, pV, cy, kl, km, E, cz, kn int32
	var pW, pX, pY, ko, kp, pZ, p0, bj, fg, aM, bk, kq, kr, p1, bl, fh int32
	var ks, fi, kt, cA, ku, fj, kv, cB, kw, kx, fk, ky, cC, kz, Q, F int32
	var R, bm, p2, cD, cE, fl, fm, kA, fn, kB, kC, fo, bn, bo, bp, aN int32
	var aO, aP, cF, cG, kD, kE, fp, kF, kG, kH, cH, cI, p3, p4, kI, p5 int32
	var p6, p7, fq, ab, bq, fr, kJ, cJ, br, p8, cK, kK, p9, qa, bs, kL int32
	var kM, kN, kO, kP, aQ, cL, fs, kQ, ft, kR, kS, kT, fu, kU, kV, kW int32
	var kX, kY, kZ, k0, fv, fw, k1, fx, fy, k2, cM, fz, k3, k4, fA, k5 int32
	var k6, k7, k8, k9, la, fB, fC, lb, fD, fE, lc, qb, qc, ld, le, lf int32
	var qd, lg, lh, fF, li, lj, lk, fG, ll, lm, ln, lo, lp, fH, fI, lq int32
	var lr, ls, lt, lu, fJ, lv, lw, fK, lx, ly, lz, lA, lB, lC, fL, lD int32
	var lE, lF, fM, fN, fO, fP, fQ, lG, lH, lI, fR, lJ, qe, qf, qg, qh int32
	var qi, qj, qk, ql, qm, qn, qo, qp, u, qq, qr, qs, G, qt, lK, qu int32
	var fS, S, lL, qv, H, fT, qw, fU, qx, lM, lN, lO, cN, qy, qz, qA int32
	var qB, lP, fV, lQ, qC, qD, qE, qF, lR int32
	var qG, qH, qI, qJ, bt, qK, cO, lS, cP, lT, lU, lV, lW, lX, lY, lZ int64
	var l4, l5, l6, l7, l8, l9, ma, qL int64
	var qM, qN float64
	_, _, _, _, _ = pr, p4, qj, qn, qE
	bu = 0
	mb = m.G0
	b = mb - 1616
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	bv = Fn9264(m, l1, 8990680, 8, bu, bu)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	if bv == 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	fX = Fn9244(m, bv, b+576, 1024, b+572)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if fX == 0 {
		fS = bu
		S = b
		goto af
	}
	i = fX
	bw = bu
bg:
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+60)))
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(mh) <= uint32(mg) {
		goto bh
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if fY == 0 {
		G = bw
		goto j
	}
	fZ = fY + i - 1
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	if mi == 10 {
		goto bi
	}
	A = bw
bj:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch cQ - 33 {
	case 0:
		goto bk
	case 1:
		goto ag
	case 2:
		G = A
		goto j
	default:
	}
	if cQ == 0 {
		G = A
		goto j
	}
ag:
	cR = cQ
ah:
	if cR&255 == 62 {
		goto bl
	}
	x = 0
	ac = i
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = ac
	mE = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-1) < uint32(mE) {
		goto bn
	}
	mF = Fn1752(m, l0, x)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	if mF == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	if x == 0 {
		goto bo
	}
bp:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cS == 0 {
		goto bq
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if cT == 0 {
		goto br
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cS+cT*432-430))))
	if 2 <= x-f6 {
		goto bs
	}
	bA = cT
	cU = cS
bt:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if mM == bA {
		goto bu
	}
	cW = bA
	f9 = cU
bv:
	ga = 1
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cW + ga
	gb = 432
	cX = f9 + cW*gb
	gc = 0
	base.MemoryFill(m, cX, gc, gb)
	*(*uint8)(unsafe.Add(a, uint32(cX)+2)) = uint8(x)
	c = cX
	ge = ga
	gf = base.B2i32(x&255 != gc)
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if cZ != 38 {
		goto bx
	}
	gg = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(gg)
	gh = ac + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gh
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	aS = gh
	c0 = gg
	gi = mS
by:
	if gi&255 != 40 {
		aT = aS
		bD = c0
		goto ai
	}
	if cZ == 38 {
		goto bz
	}
	bC = c0 | 1
bA:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bC)
	gj = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gj
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+1)))
	if mT != 38 {
		goto bB
	}
	gk = 2
	gl = bC | gk
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(gl)
	gm = aS + gk
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gm
	aT = gm
	bD = gl
ai:
	gn = 0
	if gf|base.B2i32(bD&6 == gn) == gn {
		goto bC
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	switch gp - 43 {
	case 0, 2:
		goto bD
	default:
		bE = aT
	}
bE:
	mX = Fn27940(m, bE, b+1604, 0)
	a = m.M
	mY = m.ExcPending
	if mY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = mX
	B = *(*int32)(unsafe.Add(a, uint32(b)+1604))
	if B == bE {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = B
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if m1&1 == 0 {
		goto bG
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1
	m2 = 4
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(m2)
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch gs - 44 {
	case 0:
		goto bH
	default:
		c2 = gs
		c3 = c1
		bF = B
	case 2:
		gu = c1
		goto aj
	}
bI:
	if c2&255 != 126 {
		goto bJ
	}
	gz = c3 | 64
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gz)
	gA = bF + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gA
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1)))
	bG = m5
	bH = gz
	aU = gA
bK:
	gB = bG & 255
	switch gB - 37 {
	case 0:
		goto bL
	case 1:
		I = 0
		goto k
	case 2, 3, 4, 7, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56:
		bI = bG
		c4 = bH
		aV = aU
		goto ak
	case 5:
		goto bM
	case 6:
		goto bN
	case 8:
		goto bO
	case 10:
		goto bP
	case 57:
		goto bQ
	default:
	}
	if gB != 124 {
		bI = bG
		c4 = bH
		aV = aU
		goto ak
	}
	I = 1
k:
	gC = bH | I
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gC)
	gD = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gD
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	bI = m6
	c4 = gC
	aV = gD
ak:
	if bI&255 != 40 {
		goto bR
	}
	m7 = c4 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(m7)
	gE = aV + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gE
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+1)))
	c5 = m8
	aW = gE
bS:
	if c5&255 == 45 {
		goto al
	}
	if uint32((c5-48)&255) <= 9 {
		goto al
	}
	aX = aW
	da = B
bT:
	gK = aX + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gK
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if nn == 41 {
		goto bU
	}
bV:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nq&64 == 0 {
		goto b
	}
	Fn1771(m, 8480438, 0)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
b:
	qs = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = qs + 1
	G = A
j:
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = qt + 1
	lK = Fn9244(m, bv, b+576, 1024, b+572)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if lK != 0 {
		i = lK
		bw = G
		goto bg
	}
	fS = 0
	S = b
af:
	lL = *(*int32)(unsafe.Add(a, uint32(S)+560))
	if lL == 0 {
		goto B
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(lL)+6)))
	H = l3 + base.B2i32(qv == 45)*12
	fT = *(*int32)(unsafe.Add(a, uint32(H)))
	if fT == 0 {
		goto bW
	}
	fU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	qx = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if fU != qx {
		lP = fT
		fV = fU
		goto bX
	}
	lM = fU
bY:
	lN = lM + 200
	lO = lN * 12
	cN = Fn9486(m, fT, lO)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	if cN == 0 {
		goto bZ
	}
	qA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	base.MemoryFill(m, cN+qA*12, int32(0), int32(2400))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = lN
	*(*int32)(unsafe.Add(a, uint32(H))) = cN
	qB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lP = cN
	fV = qB
bX:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = fV + 1
	lQ = lP + fV*12
	qC = *(*int32)(unsafe.Add(a, uint32(S)+568))
	*(*int32)(unsafe.Add(a, uint32(lQ)+8)) = qC
	qL = *(*int64)(unsafe.Add(a, uint32(S)+560))
	*(*int64)(unsafe.Add(a, uint32(lQ))) = qL
	*(*int64)(unsafe.Add(a, uint32(S)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(S)+568)) = 0
B:
	Fn9438(m, fS)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = Fn9230(m, bv, 3)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	lR = S
b0:
	m.G0 = lR + 1616
	return
a:
	return
bf:
	fW = *(*int32)(unsafe.Add(a, _consts[1]))
	if fW != 44 {
		goto b1
	}
b2:
	me = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = me + 1
	lR = b
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn1744(m, l0, fW, 9260399, b)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto b2
bh:
	fS = i
	S = b
	goto af
bi:
	mj = 0
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(mj)
	A = bw + 1
	goto bj
bk:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if mk != 58 {
		goto ag
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bx = f0 - 2
	if 5 <= uint32(bx) {
		goto b3
	}
	if bx != 4 {
		goto u
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if ms^30821|(mt^116) == 0 {
		goto C
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = i
	Fn1744(m, l0, 0, 9259588, b+544)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = mv + 1
	G = A
	goto j
v:
	mw = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if mw == 0 {
		goto b4
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f2 = 2
	mz = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	mA = m.T0[mz].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+560, i+f1+f2, f0-f1-f2)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	if mA == 0 {
		G = A
		goto j
	}
	mC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = mC + 1
	G = A
	goto j
C:
	aR = 20731736
	by = 8436426
	goto v
b3:
	ml = *(*int32)(unsafe.Add(a, uint32(i)+2))
	if ml == 1701669229 {
		goto b5
	}
	if bx != 5 {
		goto b6
	}
	mq = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if mq^30821|(mr^116) == 0 {
		goto C
	}
	goto u
b5:
	aR = 20731712
	by = 8820839
	goto v
b7:
	if uint32(bx) < 9 {
		goto u
	}
	qG = *(*int64)(unsafe.Add(a, uint32(i)+2))
	if qG != 7526754601089004659 {
		goto u
	}
	aR = 20731748
	by = 8734798
	goto v
b6:
	mm = *(*int32)(unsafe.Add(a, uint32(i)+2))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	if mm^1819308129|(mn^101) == 0 {
		goto b8
	}
	mo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if mo^30821|(mp^116) != 0 {
		goto b7
	}
	goto C
b8:
	aR = 20731724
	by = 8828973
	goto v
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = by
	Fn1744(m, l0, 0, 8810621, b+528)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = my + 1
	G = A
	goto j
D:
	gM = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if gM <= 0 {
		r = aY
		goto am
	}
	dc = aY
	gN = gM
b9:
	gO = gN & 255
	if base.B2i32(5 <= uint32(gO-9))&base.B2i32(gO != 32) != 0 {
		r = dc
		goto am
	}
	dd = dc + 1
	gP = int32(*(*int8)(unsafe.Add(a, uint32(dd))))
	if 0 < gP {
		dc = dd
		gN = gP
		goto b9
	}
	r = dd
am:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = r
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if nu != 105 {
		goto an
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if nv != 102 {
		goto an
	}
	gQ = r + 2
	gR = 20731920
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if uint32(gS-9) < 5 {
		af = gR
		T = gQ
		goto q
	}
	if gS == 32 {
		af = gR
		T = gQ
		goto q
	}
an:
	gT = 20731936
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if gU == 0 {
		goto ca
	}
	de = r + 1
	ad = gT
	df = 3
	aZ = gU
cb:
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aZ != gV {
		bK = ad
		bL = aZ
		goto E
	}
	if gV == 0 {
		bK = ad
		bL = aZ
		goto E
	}
	if df == 0 {
		bK = ad
		bL = aZ
		goto E
	}
	dg = 1
	gW = ad + dg
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	if gX != 0 {
		de = de + dg
		ad = gW
		df = df - dg
		aZ = gX
		goto cb
	}
	bK = gW
	bL = 0
E:
	gY = bK
	gZ = bL
cc:
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	if gZ-nw == 0 {
		goto cd
	}
ce:
	g3 = 20731968
	g4 = 20731952
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g5 == 0 {
		goto cf
	}
	dh = r + 1
	ae = g4
	di = 3
	a0 = g5
cg:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a0 != g6 {
		bM = ae
		bN = a0
		goto F
	}
	if g6 == 0 {
		bM = ae
		bN = a0
		goto F
	}
	if di == 0 {
		bM = ae
		bN = a0
		goto F
	}
	dj = 1
	g7 = ae + dj
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if g8 != 0 {
		dh = dh + dj
		ae = g7
		di = di - dj
		a0 = g8
		goto cg
	}
	bM = g7
	bN = 0
F:
	g9 = bM
	ha = bN
ch:
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	if ha-nx != 0 {
		a1 = r
		dk = g3
		goto ao
	}
	hb = r + 4
	hc = 20731952
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if uint32(hd-9) < 5 {
		af = hc
		T = hb
		goto q
	}
	if hd != 32 {
		a1 = r
		dk = g3
		goto ao
	}
	af = hc
	T = hb
q:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = T
	a1 = T
	dk = af
ao:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+12)))
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(he)
	ny = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hf = ny + x<<4
	bO = *(*int32)(unsafe.Add(a, uint32(hf)+12))
	switch he {
	case 0:
		goto ap
	case 1:
		goto ci
	case 2:
		goto cj
	case 3:
		goto ck
	default:
		bP = bO
	}
G:
	*(*int32)(unsafe.Add(a, uint32(hf)+12)) = bP
	hg = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	if hg <= 0 {
		X = a1
		goto H
	}
	J = a1 + 1
	hh = hg
cl:
	dl = hh & 255
	if uint32(dl-9) < 5 {
		goto aq
	}
	if dl == 32 {
		goto aq
	}
	if dl != 117 {
		goto cm
	}
	hi = J - 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = hi
	ag = 20729888
	bQ = 7
cn:
	if bQ == 0 {
		goto co
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if hj == 0 {
		goto cp
	}
	hk = 1
	dm = J + hk
	ah = ag
	dn = bQ - hk
	a2 = hj
cq:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if a2 != hl {
		bR = ah
		bS = a2
		goto I
	}
	if hl == 0 {
		bR = ah
		bS = a2
		goto I
	}
	if dn == 0 {
		bR = ah
		bS = a2
		goto I
	}
	do = 1
	hm = ah + do
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hn != 0 {
		dm = dm + do
		ah = hm
		dn = dn - do
		a2 = hn
		goto cq
	}
	bR = hm
	bS = 0
I:
	ho = bR
	hp = bS
cr:
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(ho))))
	hq = hp - nF
cs:
	if hq == 0 {
		goto ct
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if hs != 0 {
		ag = ag + 28
		bQ = hs
		goto cn
	}
	v = hi
	ht = 20731624
cu:
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+20))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(hu)
	hv = c + 6
	hw = hu & 255
	if hw == 0 {
		goto cv
	}
	dq = v
	dr = hw
cw:
	if dr&255 == 0 {
		y = dq
		dw = hv
		goto ar
	}
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	nK = nJ | 8
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(nK)
	hN = dq
	hO = dr
cx:
	as = hN
	at = hO
	dP = c + 6
as:
	ig = at & 255
	if ge^1|base.B2i32(ig != 45) == 0 {
		goto cy
	}
	nY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(nY)
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if nZ == 126 {
		goto cz
	}
	aa = as
	ii = at
cA:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca
	dR = ii & 255
	if dR == 13 {
		goto cB
	}
	ij = ca
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ij
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	switch cb - 37 {
	case 0:
		goto cD
	case 1:
		dS = ca
		dT = 0
		goto at
	case 2, 3, 4, 7, 9, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56:
		cf = aa
		cg = cb
		goto au
	case 5:
		goto cE
	case 6:
		goto cF
	case 8:
		goto cG
	case 10:
		goto cH
	case 57:
		goto cI
	default:
	}
	if cb != 124 {
		cf = aa
		cg = cb
		goto au
	}
	au = 1
r:
	dS = ca
	dT = au
at:
	switch dR - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 40, 41, 56:
		goto cJ
	default:
	}
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	oa = n9 | dT
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(oa)
	qI = Fn27937(m, aa+1, b+1612, 0)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+1612))
	qJ = Fn1721(m, l0, c, qI)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = qJ
	bd = int32(*(*int8)(unsafe.Add(a, uint32(io))))
	if uint32((bd-65)&255) <= 25 {
		goto cK
	}
	iq = bd
cL:
	cc = io + base.B2i32(iq == 117)
	be = int32(*(*int8)(unsafe.Add(a, uint32(cc))))
	if uint32((be-65)&255) <= 25 {
		goto cM
	}
	is = be
cN:
	it = is - 98
	if 17 < uint32(it) {
		cd = cc
		goto av
	}
	if int32(1)<<(uint(it)%32)&132163 == 0 {
		cd = cc
		goto av
	}
	cd = cc + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = cd
	dW = cd
cO:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	cf = dW
	cg = oP
au:
	if base.I32_extend8_s(cg) <= 0 {
		L = cf
		goto aw
	}
	ax = cf
	ch = cg
cP:
	dX = ch & 255
	if uint32(dX-9) < 5 {
		goto ax
	}
	switch dX - 32 {
	case 0:
		goto ax
	case 1:
		goto cQ
	default:
		L = ax
	case 6, 29, 62:
		goto cR
	case 28, 30:
		goto cS
	}
aw:
	oQ = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(oQ)
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = L
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if iC == 120 {
		goto cT
	}
	ci = L
	cj = iC
J:
	if cj&255 != 0 {
		d = ci
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = i
	Fn1771(m, 9260468, b+320)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	goto b
az:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ns&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gv
	Fn1771(m, 8891322, b+496)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto b
bl:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if f3 == 0 {
		goto b
	}
	bz = 0
cU:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(bz+i+1))))
	if mD != 62 {
		f5 = bz + 1
		x = f5
		ac = f5 + i
		goto bm
	}
	f4 = bz + 1
	if uint32(i+f4) < uint32(f3+i) {
		bz = f4
		goto cU
	}
	goto b
cV:
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+6)))
	D = l3 + base.B2i32(nd == 45)*12
	c7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if c7 == 0 {
		goto cW
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if c8 != nf {
		gI = c7
		c9 = c8
		goto cX
	}
	gF = c8
cY:
	gG = gF + 200
	gH = gG * 12
	bJ = Fn9486(m, c7, gH)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	if bJ == 0 {
		goto cZ
	}
	nj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	base.MemoryFill(m, bJ+nj*12, int32(0), int32(2400))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = gG
	*(*int32)(unsafe.Add(a, uint32(D))) = bJ
	nk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gI = bJ
	c9 = nk
cX:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c9 + 1
	gJ = gI + c9*12
	nl = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(gJ)+8)) = nl
	qH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(gJ))) = qH
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 0
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cR = nm
	goto ah
bo:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if gd != 0 {
		goto cV
	}
	bB = Fn9477(m, 4320)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	if bB == 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = bB
	cY = 0
	base.MemoryFill(m, bB, cY, int32(432))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 1
	c = bB
	ge = cY
	gf = cY
	goto bw
bn:
	*(*int32)(unsafe.Add(a, _consts[0])) = x
	goto bp
bq:
	Fn1746(m, l0, 8656855, 0)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	goto b
br:
	Fn1746(m, l0, 8456409, 0)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto a
	}
	goto b
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = f6
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = x
	Fn1771(m, 8431857, b+512)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+560))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+564))
	bA = mL
	cU = mK
	goto bt
bu:
	f7 = bA + 10
	f8 = f7 * 432
	cV = Fn9486(m, cU, f8)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	if cV != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+568)) = f7
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = cV
		mP = *(*int32)(unsafe.Add(a, uint32(b)+564))
		cW = mP
		f9 = cV
		goto bv
	}
	Fn1747(m, l0, f8)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	goto b
c0:
	Fn1747(m, l0, 4320)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	goto b
bx:
	aS = ac
	c0 = 0
	gi = cZ
	goto by
bz:
	bC = 5
	goto bA
bB:
	aT = gj
	bD = bC
	goto ai
bC:
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mU&64 == 0 {
		goto b
	}
	Fn1771(m, 9211899, 0)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	goto b
bD:
	if gp == 45 {
		goto c1
	}
	gq = 256
c2:
	mW = gq | bD
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(mW)
	gr = aT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gr
	bE = gr
	goto bE
c1:
	gq = 128
	goto c2
bF:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if mZ&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	Fn1771(m, 8891224, b+16)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	goto b
bG:
	aY = B
	db = B
	goto D
aj:
	gv = int32(*(*int8)(unsafe.Add(a, uint32(B)+1)))
	gw = gv - 66
	gx = gw & 255
	if 50 <= uint32(gx) {
		goto az
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(753143990355195))>>(uint(base.I64_extend_i32_u(gw))%64)))&1 == 0 {
		goto az
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(gx)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(m3)
	gy = B + 2
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gy
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	c2 = m4
	c3 = gu
	bF = gy
	goto bI
bH:
	gt = 32
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(gt)
	gu = gt
	goto aj
bJ:
	bG = c2
	bH = c3
	aU = bF
	goto bK
bL:
	I = 7
	goto k
bP:
	I = 6
	goto k
bM:
	I = 5
	goto k
bO:
	I = 4
	goto k
bN:
	I = 3
	goto k
bQ:
	I = 2
	goto k
bR:
	c5 = bI
	aW = aV
	goto bS
al:
	m9 = Fn27940(m, aW, b+1604, 0)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = m9
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+1604))
	if aW != c6 {
		aX = c6
		da = c6
		goto bT
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nb&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aW
	Fn1771(m, 8891221, b+480)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	goto b
cW:
	ne = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gF = ne
	goto cY
cZ:
	Fn1747(m, l0, gH)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	cR = ni
	goto ah
bU:
	no = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if 0 <= no {
		aY = gK
		db = da
		goto D
	}
	gL = aX + 2
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = gL
	np = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	if np == 41 {
		aY = gL
		db = da
		goto D
	}
	goto bV
ca:
	gY = gT
	gZ = 0
	goto cc
cd:
	g0 = r + 4
	g1 = 20731936
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if uint32(g2-9) < 5 {
		af = g1
		T = g0
		goto q
	}
	if g2 == 32 {
		af = g1
		T = g0
		goto q
	}
	goto ce
cf:
	g9 = g4
	ha = 0
	goto ch
ap:
	bP = 0
	goto G
ck:
	if 4294967293 < uint32(bO-3) {
		goto ap
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nD&64 == 0 {
		goto b
	}
	Fn1771(m, 9266223, 0)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto b
cj:
	if 4294967293 < uint32(bO-3) {
		goto c3
	}
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nB&64 == 0 {
		goto b
	}
	Fn1771(m, 9266037, 0)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	goto b
ci:
	if bO&-3 == 0 {
		goto c4
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nz&64 == 0 {
		goto b
	}
	Fn1771(m, 9266058, 0)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	goto b
c4:
	bP = 1
	goto G
c3:
	bP = 2
	goto G
ar:
	dx = 20731776
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if hP == 0 {
		goto c5
	}
	dy = y + 1
	ao = dx
	dz = 2
	a8 = hP
c6:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if a8 != hQ {
		b0 = ao
		b1 = a8
		goto K
	}
	if hQ == 0 {
		b0 = ao
		b1 = a8
		goto K
	}
	if dz == 0 {
		b0 = ao
		b1 = a8
		goto K
	}
	dA = 1
	hR = ao + dA
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if hS != 0 {
		dy = dy + dA
		ao = hR
		dz = dz - dA
		a8 = hS
		goto c6
	}
	b0 = hR
	b1 = 0
K:
	hT = b0
	hU = b1
c7:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(hT))))
	if hU-nQ == 0 {
		b8 = dx
		b9 = 3
		goto w
	}
	dB = 20731804
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if hV == 0 {
		goto c8
	}
	dC = y + 1
	ap = dB
	dD = 3
	a9 = hV
c9:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if a9 != hW {
		b2 = ap
		b3 = a9
		goto L
	}
	if hW == 0 {
		b2 = ap
		b3 = a9
		goto L
	}
	if dD == 0 {
		b2 = ap
		b3 = a9
		goto L
	}
	dE = 1
	hX = ap + dE
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if hY != 0 {
		dC = dC + dE
		ap = hX
		dD = dD - dE
		a9 = hY
		goto c9
	}
	b2 = hX
	b3 = 0
L:
	hZ = b2
	h0 = b3
da:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	if h0-nR == 0 {
		b8 = dB
		b9 = 4
		goto w
	}
	dF = 20731832
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h1 == 0 {
		goto db
	}
	dG = y + 1
	aq = dF
	dH = 2
	ba = h1
dc:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ba != h2 {
		b4 = aq
		b5 = ba
		goto M
	}
	if h2 == 0 {
		b4 = aq
		b5 = ba
		goto M
	}
	if dH == 0 {
		b4 = aq
		b5 = ba
		goto M
	}
	dI = 1
	h3 = aq + dI
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if h4 != 0 {
		dG = dG + dI
		aq = h3
		dH = dH - dI
		ba = h4
		goto dc
	}
	b4 = h3
	b5 = 0
M:
	h5 = b4
	h6 = b5
dd:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(h5))))
	if h6-nS == 0 {
		b8 = dF
		b9 = 3
		goto w
	}
	dJ = 20731860
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if h7 == 0 {
		goto de
	}
	dK = y + 1
	ar = dJ
	dL = 4
	bb = h7
df:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bb != h8 {
		b6 = ar
		b7 = bb
		goto N
	}
	if h8 == 0 {
		b6 = ar
		b7 = bb
		goto N
	}
	if dL == 0 {
		b6 = ar
		b7 = bb
		goto N
	}
	dM = 1
	h9 = ar + dM
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if ia != 0 {
		dK = dK + dM
		ar = h9
		dL = dL - dM
		bb = ia
		goto df
	}
	b6 = h9
	b7 = 0
N:
	ib = b6
	ic = b7
dg:
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if ic-nT == 0 {
		b8 = dJ
		b9 = 5
		goto w
	}
	dN = y
	ie = 20731888
dh:
	dO = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(dO)
	if dO&255 != 0 {
		as = dN
		at = dO
		dP = dw
		goto as
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nU&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dN
	Fn1771(m, 8891244, b+32)
	a = m.M
	nV = m.ExcPending
	if nV != 0 {
		goto a
	}
	goto b
x:
	if a7&255 != 0 {
		as = a6
		at = a7
		dP = bX
		goto as
	}
	y = a6
	dw = bX
	goto ar
H:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = X
	aj = 20729888
	bU = 7
di:
	if bU == 0 {
		goto dj
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if hz == 0 {
		goto dk
	}
	hA = 1
	ds = X + hA
	ak = aj
	dt = bU - hA
	a4 = hz
dl:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if a4 != hB {
		bV = ak
		bW = a4
		goto O
	}
	if hB == 0 {
		bV = ak
		bW = a4
		goto O
	}
	if dt == 0 {
		bV = ak
		bW = a4
		goto O
	}
	du = 1
	hC = ak + du
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if hD != 0 {
		ds = ds + du
		ak = hC
		dt = dt - du
		a4 = hD
		goto dl
	}
	bV = hC
	bW = 0
O:
	hE = bV
	hF = bW
dm:
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(hE))))
	hG = hF - nL
dn:
	if hG == 0 {
		goto do
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aj+44)))
	if hI != 0 {
		aj = aj + 28
		bU = hI
		goto di
	}
	s = X
	hJ = 20731624
dp:
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+20))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(hK)
	bX = c + 6
	bY = hK & 255
	if bY != 0 {
		a6 = s
		a7 = bY
		goto x
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	switch nM - 100 {
	case 0:
		goto dq
	default:
		a6 = s
		a7 = bY
		goto x
	case 15:
		goto dr
	}
cm:
	X = J - 1
	goto H
ds:
	X = hy - 1
	goto H
aq:
	hx = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	hy = J + 1
	if 0 < hx {
		J = hy
		hh = hx
		goto cl
	}
	goto ds
co:
	hq = 0
	goto cs
cp:
	ho = ag
	hp = 0
	goto cr
ct:
	hr = J + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = hr
	v = hr
	ht = ag
	goto cu
cv:
	U = 0
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if nG == U {
		W = v
		K = U
		goto l
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if a3 == 0 {
		W = v
		K = U
		goto l
	}
	if uint32((a3|32-97)&255) <= 25 {
		goto dt
	}
	if 9 < uint32((a3-48)&255) {
		goto du
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	if uint32((nI-48)&255) < 10 {
		W = v
		K = U
		goto l
	}
	bT = v + 2
	switch a3 - 49 {
	case 0:
		V = bT
		ai = 1
		goto m
	case 1:
		goto dv
	default:
		W = v
		K = U
	case 3:
		goto dw
	case 7:
		goto dx
	}
l:
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(K)
	dq = W
	dr = K
	goto cw
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = V
	W = V
	K = ai
	goto l
dt:
	dp = (a3 - 67) & 255
	if 16 < uint32(dp) {
		W = v
		K = U
		goto l
	}
	if int32(base.Ui32(int32(82497))>>(uint(dp)%32))&1 == 0 {
		W = v
		K = U
		goto l
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(dp)+uint32(_consts[3]))))
	V = v + 2
	ai = nH
	goto m
du:
	V = v + 1
	ai = 4
	goto m
dx:
	V = bT
	ai = 24
	goto m
dw:
	V = bT
	ai = 4
	goto m
dv:
	V = bT
	ai = 2
	goto m
dj:
	hG = 0
	goto dn
dk:
	hE = aj
	hF = 0
	goto dm
do:
	hH = X + bU
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = hH
	s = hH
	hJ = aj
	goto dp
dr:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if uint32((nP|32-97)&255) < 26 {
		a6 = s
		a7 = bY
		goto x
	}
	hL = 5
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(hL)
	hM = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = hM
	hN = hM
	hO = hL
	goto cx
dq:
	al = 0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if a5 == al {
		an = s
		Z = al
		goto s
	}
	if uint32((a5|32-97)&255) <= 25 {
		goto dy
	}
	if 9 < uint32((a5-48)&255) {
		goto dz
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if uint32((nO-48)&255) < 10 {
		an = s
		Z = al
		goto s
	}
	bZ = s + 2
	switch a5 - 49 {
	case 0:
		Y = bZ
		am = 1
		goto n
	case 1:
		goto dA
	default:
		an = s
		Z = al
	case 3:
		goto dB
	case 7:
		goto dC
	}
s:
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(Z)
	a6 = an
	a7 = Z
	goto x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = Y
	an = Y
	Z = am
	goto s
dy:
	dv = (a5 - 67) & 255
	if 16 < uint32(dv) {
		an = s
		Z = al
		goto s
	}
	if int32(base.Ui32(int32(82497))>>(uint(dv)%32))&1 == 0 {
		an = s
		Z = al
		goto s
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(dv)+uint32(_consts[3]))))
	Y = s + 2
	am = nN
	goto n
dz:
	Y = s + 1
	am = 4
	goto n
dC:
	Y = bZ
	am = 24
	goto n
dB:
	Y = bZ
	am = 4
	goto n
dA:
	Y = bZ
	am = 2
	goto n
w:
	id = y + b9
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = id
	dN = id
	ie = b8
	goto dh
c5:
	hT = dx
	hU = 0
	goto c7
c8:
	hZ = dB
	h0 = 0
	goto da
db:
	h5 = dF
	h6 = 0
	goto dd
de:
	ib = dJ
	ic = 0
	goto dg
cy:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if nW&64 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	Fn1771(m, 8713545, b+48)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto b
cz:
	switch ig - 5 {
	case 0, 8, 12, 13, 14, 15, 36, 40, 41, 56:
		goto dD
	default:
	}
	n0 = 64
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(n0)
	dQ = at
aA:
	ih = as + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = ih
	aa = ih
	ii = dQ
	goto cA
dD:
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if n1&64 == 0 {
		dQ = at
		goto aA
	}
	Fn1771(m, 8544865, 0)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto a
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	dQ = n3
	goto aA
cB:
	ij = 128
	goto cC
cD:
	au = 7
	goto r
cH:
	dS = 1
	dT = 6
	goto at
cE:
	au = 5
	goto r
cG:
	au = 4
	goto r
cF:
	au = 3
	goto r
cI:
	au = 2
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = w
	if z == -1 {
		goto b
	}
	dW = w
	goto cO
dE:
	ce = aa
	q = 0
aB:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+1)))
	l = ce + 1
	switch iu - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto dF
	default:
	case 39, 40, 41, 42, 43, 44, 45, 46, 47, 48:
		goto dG
	case 57:
		goto dH
	case 58:
		goto dI
	case 63:
		goto dJ
	case 65:
		goto dK
	case 67:
		goto dL
	case 75:
		goto dM
	case 78:
		goto dN
	case 89:
		goto dO
	case 90:
		goto dP
	case 93:
		goto dQ
	case 95:
		goto dR
	case 99:
		goto dS
	case 106:
		goto dT
	case 107:
		goto dU
	case 110:
		goto dV
	}
o:
	ix = -1
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if oC&64 == 0 {
		w = l
		z = ix
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = base.I32_extend8_s(iu)
	Fn1771(m, 8891293, b+368)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	w = l
	z = ix
	goto h
cJ:
	if dS == 0 {
		goto dW
	}
	if dR != 41 {
		goto dE
	}
	ik = aa
dX:
	bc = ik + 1
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if dU != 114 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	ik = bc
	goto dX
dW:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if n4&64 == 0 {
		goto b
	}
	n5 = int32(*(*int8)(unsafe.Add(a, uint32(db))))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = n5
	Fn1771(m, 9267357, b+464)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto b
dY:
	il = dU - 9
	if int32(1)<<(uint(il)%32)&8388639 != 0 {
		goto dZ
	}
	im = 0
d0:
	if im == 0 {
		goto d1
	}
	w = bc
	z = 0
	goto h
dZ:
	im = base.B2i32(uint32(il) <= 23)
	goto d0
d1:
	in = -1
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if n7&64 == 0 {
		w = bc
		z = in
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = base.I32_extend8_s(dU)
	Fn1771(m, 8891262, b+352)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	w = bc
	z = in
	goto h
cK:
	if uint32(bd-65) < 26 {
		goto d2
	}
	ip = bd
d3:
	iq = ip
	goto cL
d2:
	ip = bd | 32
	goto d3
cM:
	if uint32(be-65) < 26 {
		goto d4
	}
	ir = be
d5:
	is = ir
	goto cN
d4:
	ir = be | 32
	goto d5
dF:
	av = 0
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if oG&64 == av {
		w = l
		z = av
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	switch dV - 13 {
	case 0:
		goto aC
	default:
	case 4:
		goto d6
	}
d7:
	if aw&3968 != 0 {
		goto d8
	}
	switch dV - 5 {
	case 0:
		goto aC
	default:
	case 12:
		goto aD
	case 13, 14:
		goto d9
	case 15:
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dV
	Fn1771(m, 9324690, b+384)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
p:
	w = l
	z = -1
	goto h
f:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if oF != 47 {
		ce = o
		q = t
		goto aB
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if uint32((iy-14)&255) < 251 {
		goto eb
	}
	iz = o
ec:
	if iy != 32 {
		goto ed
	}
	iA = o
ee:
	ce = iA
	q = t
	goto aB
dN:
	oE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oE | 1
	o = l
	t = q
	goto f
dK:
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if oA != 13 {
		goto o
	}
	oB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oB | 4096
	o = l
	t = q
	goto f
dS:
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	switch oy - 13 {
	case 0, 4:
		goto ef
	default:
		goto o
	}
dL:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ow != 13 {
		goto o
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ox&-3969 | 1024
	o = l
	t = q
	goto f
dR:
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if ou != 13 {
		goto o
	}
	ov = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ov&-3969 | 512
	o = l
	t = q
	goto f
dJ:
	os = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if os != 13 {
		goto o
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ot&-3969 | 256
	o = l
	t = q
	goto f
dH:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if oq != 13 {
		goto o
	}
	or = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = or&-3969 | 128
	o = l
	t = q
	goto f
dQ:
	op = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = op | 16384
	o = l
	t = q
	goto f
dM:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oo | 8192
	o = l
	t = q
	goto f
dU:
	on = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = on | 32
	o = l
	t = q
	goto f
dO:
	om = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = om | 64
	o = l
	t = q
	goto f
dT:
	ol = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ol | 16
	o = l
	t = q
	goto f
dI:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ok | 8
	o = l
	t = q
	goto f
dP:
	oj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oj | 4
	o = l
	t = q
	goto f
dV:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oi | 2
	o = l
	t = q
	goto f
dG:
	if q == 0 {
		goto aE
	}
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if od&64 == 0 {
		goto aE
	}
	Fn1771(m, 8551173, 0)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
aE:
	iv = Fn27939(m, l, b+1612, 0)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = iv
	if iv == 0 {
		goto eg
	}
eh:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+1612))
	iw = 1
	o = oh - iw
	t = iw
	goto f
eg:
	Fn1771(m, 8844562, 0)
	a = m.M
	og = m.ExcPending
	if og != 0 {
		goto a
	}
	goto eh
ef:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oz&-3969 | 2048
	o = l
	t = q
	goto f
eb:
	iz = o + 1
	goto ec
ed:
	iA = iz
	goto ee
aD:
	if aw&1 != 0 {
		goto ei
	}
	if aw&2 == 0 {
		w = l
		z = av
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = 119
	Fn1771(m, 9302274, b+416)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
	goto p
ea:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if oK != 0 {
		w = l
		z = av
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = 100
	Fn1771(m, 9324861, b+448)
	a = m.M
	oL = m.ExcPending
	if oL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 100
	goto p
aC:
	if aw&16 == 0 {
		w = l
		z = av
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 115
	Fn1771(m, 9317370, b+400)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	goto p
d6:
	if aw&2048 != 0 {
		goto aD
	}
	goto d7
d8:
	Fn1771(m, 9307020, 0)
	a = m.M
	oH = m.ExcPending
	if oH != 0 {
		goto a
	}
	goto p
d9:
	if aw == 0 {
		w = l
		z = av
		goto h
	}
	Fn1771(m, 9306979, 0)
	a = m.M
	oI = m.ExcPending
	if oI != 0 {
		goto a
	}
	goto p
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 87
	Fn1771(m, 9302274, b+432)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto p
aF:
	kl = int32(*(*int8)(unsafe.Add(a, uint32(cy))))
	if kl <= 0 {
		bj = cy
		goto P
	}
	km = kl
	E = cy + 1
ej:
	cz = km & 255
	if uint32(cz-9) < 5 {
		goto aG
	}
	if cz == 32 {
		goto aG
	}
	if cz == 8 {
		goto ek
	}
	if cz != 92 {
		goto el
	}
	kn = E - 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = kn
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if pW != 98 {
		fg = kn
		goto aH
	}
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	pY = pX | 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(pY)
	bj = E + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = bj
	fg = bj
aH:
	aM = c + 160
	bk = 0
em:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(bk+fg))))
	*(*uint8)(unsafe.Add(a, uint32(bk+c+160))) = uint8(kq)
	kr = bk + 1
	if 62 < uint32(bk) {
		goto en
	}
	if kq&255 != 0 {
		bk = kr
		goto em
	}
en:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if p1 == 0 {
		goto eo
	}
ep:
	if kr != 64 {
		goto aI
	}
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+223)) = uint8(kI)
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p5&64 == kI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aM
	Fn1771(m, 8908877, b+144)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
aI:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if p7&64 == 0 {
		goto Q
	}
	fq = aM
	ab = c + 161
	bq = c + 162
	fr = c
eq:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab-1))))
	if kJ == 0 {
		goto Q
	}
	if kJ != 37 {
		goto er
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 62 <= uint32(br) {
		goto es
	}
	cK = br << 2
	kK = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[4])))
	if kK == 0 {
		goto et
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bs == 0 {
		goto eu
	}
	kL = 0
	switch kK - 1 {
	case 0:
		goto ev
	case 1:
		goto ew
	case 2:
		kO = kL
		kP = kL
		goto aJ
	case 3, 4:
		goto ex
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = br
	qm = *(*int32)(unsafe.Add(a, _consts[5]))
	qn = Fn27900(m, qm, 8954228, b+96)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	switch oX - 5 {
	case 0, 8, 12, 13, 14, 15, 40, 41, 43, 56:
		goto ey
	default:
	case 28, 29, 30:
		goto ez
	case 31, 32, 33:
		goto eA
	case 44, 45, 46:
		goto eB
	}
	ja = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = ja
	bt = Fn27937(m, d, b+1612, ja)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	qK = Fn1721(m, l0, c, bt)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = qK
	jb = *(*int32)(unsafe.Add(a, uint32(b)+1612))
	if jb == d {
		goto eC
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	jc = (ed - 1) & 255
	if uint32(jc) <= 59 {
		goto eD
	}
	bg = -1
eE:
	if bg == -1 {
		goto eF
	}
	ee = d
eG:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if base.B2i32(5 <= uint32(ef-9))&base.B2i32(ef != 32) == 0 {
		goto eH
	}
	if base.I32_popcnt(bg) != 1 {
		goto eI
	}
	switch base.I32_ctz(bg) {
	case 0:
		cO = -256
		goto R
	case 1:
		goto eJ
	case 2:
		goto eK
	case 3:
		goto S
	default:
	}
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bg
	pq = *(*int32)(unsafe.Add(a, _consts[5]))
	pr = Fn27900(m, pq, 8427840, b+192)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	d = L
	goto ay
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dX
	Fn1771(m, 8901891, b+336)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	goto b
T:
	d3 = d2 + ax
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = d3
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	ci = d3
	cj = oU
	goto J
cQ:
	oT = 33
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(oT)
	d2 = 1
	goto T
cT:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(L)+1)))
	if d1 < 0 {
		goto aK
	}
	if d1&95 != 0 {
		goto eM
	}
eN:
	oS = 120
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(oS)
	iF = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = iF
	cy = iF
	goto aF
cR:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ch)
	d0 = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = d0
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	if iE != 61 {
		ci = d0
		cj = iE
		goto J
	}
	d2 = 2
	goto T
cS:
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ch)
	dZ = ax + 1
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = dZ
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	if iD != 61 {
		ci = dZ
		cj = iD
		goto J
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if oR&64 != 0 {
		goto eL
	}
	d2 = 2
	goto T
eO:
	L = dY
	goto aw
ax:
	dY = ax + 1
	iB = int32(*(*int8)(unsafe.Add(a, uint32(dY))))
	if 0 < iB {
		ax = dY
		ch = iB
		goto cP
	}
	goto eO
eM:
	if 4 < uint32((d1-9)&255) {
		goto aK
	}
	goto eN
i:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	cy = pV
	goto aF
ez:
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	qN = Fn27974(m, d, b+1612)
	a = m.M
	pS = m.ExcPending
	if pS != 0 {
		goto a
	}
	*(*float32)(unsafe.Add(a, uint32(c)+32)) = base.F32_demote_f64(qN)
	pT = *(*int32)(unsafe.Add(a, _consts[1]))
	if pT != 0 {
		goto i
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b)+1612))
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = pU
	goto i
eA:
	*(*int32)(unsafe.Add(a, _consts[1])) = 0
	qM = Fn27974(m, d, b+1612)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = qM
	pQ = *(*int32)(unsafe.Add(a, _consts[1]))
	if pQ != 0 {
		goto i
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b)+1612))
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = pR
	goto i
eB:
	cp = c + 32
	jk = 0
	eh = jk
	jl = jk
eP:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+eh))))
	if uint32((aB-65)&255) <= 25 {
		goto eQ
	}
	if aB != 0 {
		ej = aB
		goto aL
	}
	e = -1
c:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+1608))
	if e == -1 {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = kk + 36
	goto i
ey:
	iG = 0
	iH = iG
	iI = d
	N = 32
	p = iG
eS:
	iJ = 159
	if N <= iJ {
		goto eT
	}
	iK = N
eU:
	bf = iH
	O = 0
eV:
	P = O + iI
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	switch ck {
	case 0, 9, 10, 11, 12, 13, 32:
		goto eW
	default:
	}
	if O+(N-iK) == 0 {
		goto eX
	}
	iL = O + (c + N)
	switch ck - 91 {
	case 0:
		goto eY
	case 1:
		goto eZ
	default:
		d4 = bf
	}
e0:
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(ck)
	bf = d4 - base.B2i32(ck == 93)&base.B2i32(d4 != 0)
	O = O + 1
	goto eV
eT:
	iK = iJ
	goto eU
d:
	*(*uint8)(unsafe.Add(a, uint32(iL))) = uint8(g)
	iH = bf
	iI = f
	N = O + N + 1
	p = h
	goto eS
aM:
	i9 = 4
	f = P + i9
	g = i8 + d9<<(uint(i9)%32)
	h = p
	goto d
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = cn
	if i1 != 17 {
		goto i
	}
	i4 = c + 32
	pe = Fn27955(m, i4)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if pf&12 != 0 {
		goto e2
	}
	i5 = 0
e3:
	aA = Fn1715(m, i4, pe, i5)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	ph = Fn642(m, aA)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if i6&64 != 0 {
		goto U
	}
	pj = *(*int32)(unsafe.Add(a, uint32(aA)))
	i7 = pj - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i7
	if i7 != 0 {
		goto U
	}
	if i6&128 != 0 {
		goto e4
	}
	Fn9438(m, aA)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
U:
	if ph == 0 {
		goto b
	}
	goto i
y:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = i3
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if pc&64 == i3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c + 32
	Fn1771(m, 9259978, b+224)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto b
V:
	i0 = O + N
	o8 = 0
	*(*uint8)(unsafe.Add(a, uint32(i0+c))) = uint8(o8)
	eb = i0 - 32
	if 128 < uint32(eb) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(eb)
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if i1 != 13 {
		goto e1
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ec = o9 & 3968
	if base.I32_popcnt(ec) == 1 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	Fn1744(m, l0, 0, 9242665, b+288)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	goto y
eW:
	cn = P
	goto V
eZ:
	j = P + 2
	d5 = P + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	switch C {
	case 0:
		goto e6
	default:
	case 9:
		goto e7
	case 32, 33, 38, 60, 61, 62, 92, 94:
		f = j
		g = C
		h = p
		goto d
	case 46:
		goto e8
	case 48, 49, 50, 51, 52, 53, 54, 55:
		goto e9
	case 97:
		goto fa
	case 98:
		goto fb
	case 102:
		goto fc
	case 110:
		goto fd
	case 114:
		goto fe
	case 116:
		goto ff
	case 118:
		goto fg
	case 120:
		goto fh
	}
	if p == 0 {
		goto fi
	}
	cm = base.I32_extend8_s(C)
	if uint32((C-32)&255) <= 94 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cm
	Fn1771(m, 8640229, b+272)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	f = j
	g = C
	h = 1
	goto d
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d
	Fn1744(m, l0, 0, 9260525, b+240)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	goto y
eY:
	d4 = bf + 1
	goto e0
fh:
	d7 = 120
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	ay = base.I32_extend8_s(iX)
	if ay < 0 {
		f = j
		g = d7
		h = p
		goto d
	}
	if uint32(iX-48) <= 9 {
		goto fk
	}
	if uint32(ay-97) <= 5 {
		goto fl
	}
	if 5 < uint32(ay-65) {
		f = j
		g = d7
		h = p
		goto d
	}
	d8 = ay - 55
fm:
	if d8 < 0 {
		f = j
		g = d7
		h = p
		goto d
	}
	d9 = d8
fn:
	iY = P + 3
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	az = base.I32_extend8_s(iZ)
	if az < 0 {
		goto aN
	}
	if uint32(iZ-48) <= 9 {
		goto fo
	}
	if uint32(az-97) <= 5 {
		goto fp
	}
	if 5 < uint32(az-65) {
		goto aN
	}
	ea = az - 55
fq:
	if 0 <= ea {
		i8 = ea
		goto aM
	}
aN:
	f = iY
	g = d9
	h = p
	goto d
e9:
	iP = 48
	iQ = C - iP
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if iR&248 != iP {
		f = j
		g = iQ
		h = p
		goto d
	}
	iS = 3
	iT = 48
	iU = iR + iQ<<(uint(iS)%32) - iT
	iV = P + iS
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV))))
	if iW&248 != iT {
		f = iV
		g = iU
		h = p
		goto d
	}
	f = P + 4
	g = iW + iU<<3 - 48
	h = p
	goto d
fg:
	f = j
	g = 11
	h = p
	goto d
ff:
	f = j
	g = 9
	h = p
	goto d
fe:
	f = j
	g = 13
	h = p
	goto d
fd:
	f = j
	g = 10
	h = p
	goto d
fc:
	f = j
	g = 12
	h = p
	goto d
fb:
	f = j
	g = 8
	h = p
	goto d
fa:
	f = j
	g = 7
	h = p
	goto d
e7:
	iN = 9
	if p == 0 {
		goto fr
	}
	iO = 0
	Fn1771(m, 8939064, iO)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	f = j
	g = iN
	h = iO
	goto d
e8:
	cl = 46
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if o0 != 17 {
		goto fs
	}
	if bf != 0 {
		goto ft
	}
	if p == 0 {
		goto fu
	}
	iM = 0
	Fn1771(m, 8942595, iM)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	f = j
	g = cl
	h = iM
	goto d
e6:
	if p == 0 {
		cn = d5
		goto V
	}
	Fn1771(m, 8816340, 0)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto a
	}
	cn = d5
	goto V
fs:
	f = j
	g = cl
	h = 0
	goto d
ft:
	f = j
	g = cl
	h = 0
	goto d
fu:
	f = j
	g = cl
	h = 0
	goto d
fr:
	f = j
	g = iN
	h = 0
	goto d
fi:
	f = j
	g = C
	h = 0
	goto d
fj:
	d6 = 1
	o3 = Fn27941(m, 9289705, cm, 7)
	a = m.M
	if o3 != 0 {
		f = j
		g = C
		h = d6
		goto d
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if o4 == 17 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cm
	Fn1771(m, 9267334, b+256)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	f = j
	g = C
	h = d6
	goto d
fv:
	o5 = Fn27941(m, 8388721, cm, 13)
	a = m.M
	if o5 != 0 {
		f = j
		g = C
		h = d6
		goto d
	}
	goto fw
fk:
	d8 = ay - 48
	goto fm
fl:
	d9 = ay - 87
	goto fn
fo:
	ea = az - 48
	goto fq
fp:
	i8 = az - 87
	goto aM
e5:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_ctz(ec))+uint32(_consts[6]))))
	if 128 < uint32(i2+N+O-32) {
		goto y
	}
	pa = i2 + eb
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(pa)
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = cn
	goto i
e2:
	i5 = 8
	goto e3
e4:
	Fn27978(m, aA)
	a = m.M
	goto U
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	Fn1771(m, 9259674, b+160)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	goto b
eD:
	po = *(*int32)(unsafe.Add(a, uint32(jc<<2)+uint32(_consts[7])))
	bg = po
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ed*28 + 20729888
	Fn1771(m, 9259610, b+176)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	goto b
eH:
	ee = ee + 1
	goto eG
S:
	pv = *(*int32)(unsafe.Add(a, _consts[1]))
	if pv != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = jb
	jd = b + 1608
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(je))))
	if uint32((bh-65)&255) <= 25 {
		goto fx
	}
	jg = bh
fy:
	co = base.B2i32(jg == 117) + je
	bi = int32(*(*int8)(unsafe.Add(a, uint32(co))))
	if uint32((bi-65)&255) <= 25 {
		goto fz
	}
	ji = bi
fA:
	jj = ji - 98
	if 17 < uint32(jj) {
		eg = co
		goto aO
	}
	if int32(1)<<(uint(jj)%32)&132163 == 0 {
		eg = co
		goto aO
	}
	eg = co + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(jd))) = eg
	goto i
R:
	if ef == 45 {
		goto fB
	}
	lS = bt
fC:
	if bt != -1 {
		goto fD
	}
	cP = bt
fE:
	if uint64(cO) <= uint64(cP) {
		goto S
	}
	if cP&cO == 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ed*28 + 20729888
	Fn1771(m, 8416758, b+208)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	goto b
eJ:
	cO = -65536
	goto R
eK:
	cO = -4294967296
	goto R
fB:
	lS = 0 - bt
	goto fC
fD:
	cP = lS
	goto fE
fx:
	if uint32(bh-65) < 26 {
		goto fF
	}
	jf = bh
fG:
	jg = jf
	goto fy
fF:
	jf = bh | 32
	goto fG
fz:
	if uint32(bi-65) < 26 {
		goto fH
	}
	jh = bi
fI:
	ji = jh
	goto fA
fH:
	jh = bi | 32
	goto fI
e:
	e = k
	goto c
fJ:
	*(*int32)(unsafe.Add(a, uint32(cp))) = jo
	px = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if px != 45 {
		k = n
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if uint32((aC-65)&255) <= 25 {
		goto fK
	}
	if aC == 0 {
		k = n
		goto e
	}
	em = aC
fL:
	jq = Fn27947(m, 24630832, em)
	a = m.M
	py = int32(*(*uint8)(unsafe.Add(a, uint32(jq))))
	if py == em&255 {
		goto fM
	}
	en = 0
fN:
	if en == 0 {
		k = n
		goto e
	}
	jr = en - 24630832
	if jr == -1 {
		k = n
		goto e
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if 26 <= uint32((aD-65)&255) {
		goto fO
	}
	if uint32(aD-65) < 26 {
		goto fP
	}
	eo = aD
fQ:
	if eo&255 != 0 {
		ep = eo
		goto aP
	}
	e = -1
	goto c
aL:
	n = -1
	jm = Fn27947(m, 24630832, ej)
	a = m.M
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(jm))))
	if pw == ej&255 {
		goto fR
	}
	ek = 0
fS:
	if ek == 0 {
		k = n
		goto e
	}
	jn = ek - 24630832
	if jn == -1 {
		k = n
		goto e
	}
	jo = jn | jl<<4
	jp = eh + 1
	if jp != 8 {
		eh = jp
		jl = jo
		goto eP
	}
	goto fJ
eQ:
	if uint32(aB-65) < 26 {
		goto fT
	}
	ei = aB
fU:
	if ei&255 != 0 {
		ej = ei
		goto aL
	}
	e = -1
	goto c
fT:
	ei = aB | 32
	goto fU
fR:
	ek = jm
	goto fS
fK:
	if uint32(aC-65) < 26 {
		goto fV
	}
	el = aC
fW:
	if el&255 != 0 {
		em = el
		goto fL
	}
	k = n
	goto e
fV:
	el = aC | 32
	goto fW
fM:
	en = jq
	goto fN
aP:
	js = Fn27947(m, 24630832, ep)
	a = m.M
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(js))))
	if pz == ep&255 {
		goto fX
	}
	eq = 0
fY:
	if eq == 0 {
		k = n
		goto e
	}
	jt = eq - 24630832
	if jt == -1 {
		k = n
		goto e
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	if 26 <= uint32((aE-65)&255) {
		goto fZ
	}
	if uint32(aE-65) < 26 {
		goto f0
	}
	er = aE
f1:
	if er&255 != 0 {
		es = er
		goto aQ
	}
	e = -1
	goto c
fO:
	if aD != 0 {
		ep = aD
		goto aP
	}
	e = -1
	goto c
fP:
	eo = aD | 32
	goto fQ
fX:
	eq = js
	goto fY
aQ:
	ju = Fn27947(m, 24630832, es)
	a = m.M
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(ju))))
	if pA == es&255 {
		goto f2
	}
	et = 0
f3:
	if et == 0 {
		k = n
		goto e
	}
	jv = et - 24630832
	if jv == -1 {
		k = n
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if 26 <= uint32((aF-65)&255) {
		goto f4
	}
	if uint32(aF-65) < 26 {
		goto f5
	}
	eu = aF
f6:
	if eu&255 != 0 {
		ev = eu
		goto aR
	}
	e = -1
	goto c
fZ:
	if aE != 0 {
		es = aE
		goto aQ
	}
	e = -1
	goto c
f0:
	er = aE | 32
	goto f1
f2:
	et = ju
	goto f3
aR:
	jw = Fn27947(m, 24630832, ev)
	a = m.M
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(jw))))
	if pB == ev&255 {
		goto f7
	}
	ew = 0
f8:
	if ew == 0 {
		k = n
		goto e
	}
	jx = ew - 24630832
	if jx == -1 {
		k = n
		goto e
	}
	jy = 4
	pC = (jr<<8|jt<<(uint(jy)%32)|jv)<<(uint(jy)%32) | jx
	*(*uint16)(unsafe.Add(a, uint32(cp)+4)) = uint16(pC)
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if pD != 45 {
		e = -1
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	if uint32((aG-65)&255) <= 25 {
		goto f9
	}
	if aG != 0 {
		ey = aG
		goto aS
	}
	e = -1
	goto c
f4:
	if aF != 0 {
		ev = aF
		goto aR
	}
	e = -1
	goto c
f5:
	eu = aF | 32
	goto f6
f7:
	ew = jw
	goto f8
aS:
	jz = Fn27947(m, 24630832, ey)
	a = m.M
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(jz))))
	if pE == ey&255 {
		goto ga
	}
	ez = 0
gb:
	if ez == 0 {
		e = -1
		goto c
	}
	jA = ez - 24630832
	if jA == -1 {
		k = n
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if 26 <= uint32((aH-65)&255) {
		goto gc
	}
	if uint32(aH-65) < 26 {
		goto gd
	}
	eA = aH
ge:
	if eA&255 != 0 {
		eB = eA
		goto aT
	}
	e = -1
	goto c
f9:
	if uint32(aG-65) < 26 {
		goto gf
	}
	ex = aG
gg:
	if ex&255 != 0 {
		ey = ex
		goto aS
	}
	e = -1
	goto c
gf:
	ex = aG | 32
	goto gg
ga:
	ez = jz
	goto gb
aT:
	jB = Fn27947(m, 24630832, eB)
	a = m.M
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	if pF == eB&255 {
		goto gh
	}
	eC = 0
gi:
	if eC == 0 {
		k = n
		goto e
	}
	jC = eC - 24630832
	if jC == -1 {
		k = n
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if 26 <= uint32((aI-65)&255) {
		goto gj
	}
	if uint32(aI-65) < 26 {
		goto gk
	}
	eD = aI
gl:
	if eD&255 != 0 {
		eE = eD
		goto aU
	}
	e = -1
	goto c
gc:
	if aH != 0 {
		eB = aH
		goto aT
	}
	e = -1
	goto c
gd:
	eA = aH | 32
	goto ge
gh:
	eC = jB
	goto gi
aU:
	jD = Fn27947(m, 24630832, eE)
	a = m.M
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(jD))))
	if pG == eE&255 {
		goto gm
	}
	eF = 0
gn:
	if eF == 0 {
		k = n
		goto e
	}
	jE = eF - 24630832
	if jE == -1 {
		k = n
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if 26 <= uint32((aJ-65)&255) {
		goto gp
	}
	if uint32(aJ-65) < 26 {
		goto gq
	}
	eG = aJ
gr:
	if eG&255 != 0 {
		eH = eG
		goto aV
	}
	e = -1
	goto c
gj:
	if aI != 0 {
		eE = aI
		goto aU
	}
	e = -1
	goto c
gk:
	eD = aI | 32
	goto gl
gm:
	eF = jD
	goto gn
aV:
	jF = Fn27947(m, 24630832, eH)
	a = m.M
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(jF))))
	if pH == eH&255 {
		goto gs
	}
	eI = 0
gt:
	if eI == 0 {
		k = n
		goto e
	}
	jG = eI - 24630832
	if jG == -1 {
		k = n
		goto e
	}
	jH = 4
	pI = (jA<<8|jC<<(uint(jH)%32)|jE)<<(uint(jH)%32) | jG
	*(*uint16)(unsafe.Add(a, uint32(cp)+6)) = uint16(pI)
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if pJ != 45 {
		e = -1
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if uint32((aK-65)&255) <= 25 {
		goto gu
	}
	if aK != 0 {
		eK = aK
		goto aW
	}
	e = -1
	goto c
gp:
	if aJ != 0 {
		eH = aJ
		goto aV
	}
	e = -1
	goto c
gq:
	eG = aJ | 32
	goto gr
gs:
	eI = jF
	goto gt
aW:
	jI = Fn27947(m, 24630832, eK)
	a = m.M
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	if pK == eK&255 {
		goto gv
	}
	cq = 0
gw:
	if cq == 0 {
		e = -1
		goto c
	}
	if cq == 24630831 {
		k = n
		goto e
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if 26 <= uint32((aL-65)&255) {
		goto gx
	}
	if uint32(aL-65) < 26 {
		goto gy
	}
	eL = aL
gz:
	if eL&255 != 0 {
		eM = eL
		goto aX
	}
	e = -1
	goto c
gu:
	if uint32(aK-65) < 26 {
		goto gA
	}
	eJ = aK
gB:
	if eJ&255 != 0 {
		eK = eJ
		goto aW
	}
	e = -1
	goto c
gA:
	eJ = aK | 32
	goto gB
gv:
	cq = jI
	goto gw
aX:
	jJ = Fn27947(m, 24630832, eM)
	a = m.M
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(jJ))))
	if pL == eM&255 {
		goto gC
	}
	eN = 0
gD:
	if eN == 0 {
		k = n
		goto e
	}
	jK = eN - 24630832
	if jK == -1 {
		k = n
		goto e
	}
	pM = cq<<4 | jK
	*(*uint8)(unsafe.Add(a, uint32(cp)+8)) = uint8(pM)
	eO = 0
	eP = eO
	lT = 0
gE:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d+21+eP))))
	if uint32((cr-65)&255) <= 25 {
		goto gF
	}
	if cr != 0 {
		jM = cr
		goto aY
	}
	eR = 0
aZ:
	if eR == 0 {
		e = -1
		goto c
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+23)))
	if pN != 45 {
		e = -1
		goto c
	}
	eS = 0
	eT = eS
	lV = 0
gG:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d+24+eT))))
	if uint32((cs-65)&255) <= 25 {
		goto gH
	}
	if cs != 0 {
		jR = cs
		goto a0
	}
	eV = 0
a1:
	if eV == 0 {
		e = -1
		goto c
	}
	eW = 0
	eX = eW
	lX = 0
gI:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d+26+eX))))
	if uint32((ct-65)&255) <= 25 {
		goto gJ
	}
	if ct != 0 {
		jW = ct
		goto a2
	}
	eZ = 0
a3:
	if eZ == 0 {
		e = -1
		goto c
	}
	e0 = 0
	e1 = e0
	lZ = 0
gK:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(d+28+e1))))
	if uint32((cu-65)&255) <= 25 {
		goto gL
	}
	if cu != 0 {
		j1 = cu
		goto a4
	}
	e3 = 0
a5:
	if e3 == 0 {
		e = -1
		goto c
	}
	e4 = 0
	e5 = e4
	l5 = 0
gM:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d+30+e5))))
	if uint32((cv-65)&255) <= 25 {
		goto gN
	}
	if cv != 0 {
		j6 = cv
		goto a6
	}
	e7 = 0
a7:
	if e7 == 0 {
		e = -1
		goto c
	}
	e8 = 0
	e9 = e8
	l7 = 0
gO:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d+32+e9))))
	if uint32((cw-65)&255) <= 25 {
		goto gP
	}
	if cw != 0 {
		kb = cw
		goto a8
	}
	fb = 0
a9:
	if fb == 0 {
		k = n
		goto e
	}
	fc = 0
	fd = fc
	l9 = 0
gQ:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d+34+fd))))
	if uint32((cx-65)&255) <= 25 {
		goto gR
	}
	if cx != 0 {
		kg = cx
		goto ba
	}
	ff = 0
bb:
	k = ff - 1
	goto e
gx:
	if aL != 0 {
		eM = aL
		goto aX
	}
	e = -1
	goto c
gy:
	eL = aL | 32
	goto gz
gC:
	eN = jJ
	goto gD
W:
	eR = eQ
	goto aZ
gS:
	*(*uint8)(unsafe.Add(a, uint32(c+41))) = uint8(lU)
	eQ = 1
	goto W
aY:
	jN = Fn27946(m, 24630832, jM)
	a = m.M
	if jN == 0 {
		eQ = eO
		goto W
	}
	jO = jN - 24630832
	if jO == -1 {
		eQ = eO
		goto W
	}
	lU = base.I64_extend_i32_u(jO) | lT<<4
	jP = eP + 1
	if jP != 2 {
		eP = jP
		lT = lU
		goto gE
	}
	goto gS
gF:
	jL = Fn27806(m, cr)
	a = m.M
	if jL&255 != 0 {
		jM = jL
		goto aY
	}
	eR = 0
	goto aZ
X:
	eV = eU
	goto a1
gT:
	*(*uint8)(unsafe.Add(a, uint32(c+42))) = uint8(lW)
	eU = 1
	goto X
a0:
	jS = Fn27946(m, 24630832, jR)
	a = m.M
	if jS == 0 {
		eU = eS
		goto X
	}
	jT = jS - 24630832
	if jT == -1 {
		eU = eS
		goto X
	}
	lW = base.I64_extend_i32_u(jT) | lV<<4
	jU = eT + 1
	if jU != 2 {
		eT = jU
		lV = lW
		goto gG
	}
	goto gT
gH:
	jQ = Fn27806(m, cs)
	a = m.M
	if jQ&255 != 0 {
		jR = jQ
		goto a0
	}
	eV = 0
	goto a1
Y:
	eZ = eY
	goto a3
gU:
	*(*uint8)(unsafe.Add(a, uint32(c+43))) = uint8(lY)
	eY = 1
	goto Y
a2:
	jX = Fn27946(m, 24630832, jW)
	a = m.M
	if jX == 0 {
		eY = eW
		goto Y
	}
	jY = jX - 24630832
	if jY == -1 {
		eY = eW
		goto Y
	}
	lY = base.I64_extend_i32_u(jY) | lX<<4
	jZ = eX + 1
	if jZ != 2 {
		eX = jZ
		lX = lY
		goto gI
	}
	goto gU
gJ:
	jV = Fn27806(m, ct)
	a = m.M
	if jV&255 != 0 {
		jW = jV
		goto a2
	}
	eZ = 0
	goto a3
Z:
	e3 = e2
	goto a5
gV:
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(l4)
	e2 = 1
	goto Z
a4:
	j2 = Fn27946(m, 24630832, j1)
	a = m.M
	if j2 == 0 {
		e2 = e0
		goto Z
	}
	j3 = j2 - 24630832
	if j3 == -1 {
		e2 = e0
		goto Z
	}
	l4 = base.I64_extend_i32_u(j3) | lZ<<4
	j4 = e1 + 1
	if j4 != 2 {
		e1 = j4
		lZ = l4
		goto gK
	}
	goto gV
gL:
	j0 = Fn27806(m, cu)
	a = m.M
	if j0&255 != 0 {
		j1 = j0
		goto a4
	}
	e3 = 0
	goto a5
aa:
	e7 = e6
	goto a7
gW:
	*(*uint8)(unsafe.Add(a, uint32(c+45))) = uint8(l6)
	e6 = 1
	goto aa
a6:
	j7 = Fn27946(m, 24630832, j6)
	a = m.M
	if j7 == 0 {
		e6 = e4
		goto aa
	}
	j8 = j7 - 24630832
	if j8 == -1 {
		e6 = e4
		goto aa
	}
	l6 = base.I64_extend_i32_u(j8) | l5<<4
	j9 = e5 + 1
	if j9 != 2 {
		e5 = j9
		l5 = l6
		goto gM
	}
	goto gW
gN:
	j5 = Fn27806(m, cv)
	a = m.M
	if j5&255 != 0 {
		j6 = j5
		goto a6
	}
	e7 = 0
	goto a7
ab:
	fb = fa
	goto a9
gX:
	*(*uint8)(unsafe.Add(a, uint32(c+46))) = uint8(l8)
	fa = 1
	goto ab
a8:
	kc = Fn27946(m, 24630832, kb)
	a = m.M
	if kc == 0 {
		fa = e8
		goto ab
	}
	kd = kc - 24630832
	if kd == -1 {
		fa = e8
		goto ab
	}
	l8 = base.I64_extend_i32_u(kd) | l7<<4
	ke = e9 + 1
	if ke != 2 {
		e9 = ke
		l7 = l8
		goto gO
	}
	goto gX
gP:
	ka = Fn27806(m, cw)
	a = m.M
	if ka&255 != 0 {
		kb = ka
		goto a8
	}
	fb = 0
	goto a9
ac:
	ff = fe
	goto bb
gY:
	*(*uint8)(unsafe.Add(a, uint32(c+47))) = uint8(ma)
	fe = 1
	goto ac
ba:
	kh = Fn27946(m, 24630832, kg)
	a = m.M
	if kh == 0 {
		fe = fc
		goto ac
	}
	ki = kh - 24630832
	if ki == -1 {
		fe = fc
		goto ac
	}
	ma = base.I64_extend_i32_u(ki) | l9<<4
	kj = fd + 1
	if kj != 2 {
		fd = kj
		l9 = ma
		goto gQ
	}
	goto gY
gR:
	kf = Fn27806(m, cx)
	a = m.M
	if kf&255 != 0 {
		kg = kf
		goto ba
	}
	ff = 0
	goto bb
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = kk
	Fn1771(m, 9260427, b+304)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto a
	}
	goto b
el:
	bj = E - 1
	goto P
ek:
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	p0 = pZ | 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p0)
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = E
	fg = E
	goto aH
gZ:
	bj = kp - 1
	goto P
aG:
	ko = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	kp = E + 1
	if 0 < ko {
		km = ko
		E = kp
		goto ej
	}
	goto gZ
eo:
	bl = c + 161
	fh = 62
	if (bl^l1)&3 != 0 {
		goto g0
	}
	if l1&3 == 0 {
		goto g1
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(ks)
	if ks == 0 {
		goto g2
	}
	fi = c + 162
	kt = 61
	cA = l1 + 1
	if cA&3 == 0 {
		Q = fi
		F = cA
		R = kt
		bm = 1
		goto z
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	*(*uint8)(unsafe.Add(a, uint32(fi))) = uint8(ku)
	if ku == 0 {
		aN = fi
		aO = cA
		aP = kt
		goto t
	}
	fj = c + 163
	kv = 60
	cB = l1 + 2
	if cB&3 == 0 {
		Q = fj
		F = cB
		R = kv
		bm = 1
		goto z
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cB))))
	*(*uint8)(unsafe.Add(a, uint32(fj))) = uint8(kw)
	if kw == 0 {
		aN = fj
		aO = cB
		aP = kv
		goto t
	}
	kx = 3
	fk = c + 164
	ky = 59
	cC = l1 + kx
	if cC&kx == 0 {
		Q = fk
		F = cC
		R = ky
		bm = 1
		goto z
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	*(*uint8)(unsafe.Add(a, uint32(fk))) = uint8(kz)
	if kz == 0 {
		aN = fk
		aO = cC
		aP = ky
		goto t
	}
	Q = c + 165
	F = l1 + 4
	R = 58
	bm = 1
z:
	if bm == 0 {
		cH = Q
		cI = F
		goto ad
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if p2 == 0 {
		bn = Q
		bo = F
		bp = R
		goto ae
	}
	if uint32(R) < 4 {
		bn = Q
		bo = F
		bp = R
		goto ae
	}
	cD = Q
	cE = F
	fl = R
g3:
	fm = *(*int32)(unsafe.Add(a, uint32(cE)))
	kA = -2139062144
	if (16843008-fm|fm)&kA != kA {
		aN = cD
		aO = cE
		aP = fl
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fm
	fn = 4
	kB = cD + fn
	kC = cE + fn
	fo = fl - fn
	if 3 < uint32(fo) {
		cD = kB
		cE = kC
		fl = fo
		goto g3
	}
	bn = kB
	bo = kC
	bp = fo
ae:
	if bp == 0 {
		cH = bn
		cI = bo
		goto ad
	}
	aN = bn
	aO = bo
	aP = bp
t:
	cF = aN
	cG = aO
	kD = aP
g4:
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(kE)
	if kE == 0 {
		cH = cF
		cI = cG
		goto ad
	}
	fp = 1
	kF = cF + fp
	kG = cG + fp
	kH = kD - fp
	if kH != 0 {
		cF = kF
		cG = kG
		kD = kH
		goto g4
	}
	cH = kF
	cI = kG
ad:
	p3 = 0
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(p3)
	p4 = Fn27955(m, cI)
	a = m.M
	goto ep
g0:
	bn = bl
	bo = l1
	bp = fh
	goto ae
g1:
	Q = bl
	F = l1
	R = fh
	bm = 1
	goto z
g2:
	aN = bl
	aO = l1
	aP = fh
	goto t
g:
	qq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	Fn1771(m, 9259697, b+80)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	goto b
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	qi = *(*int32)(unsafe.Add(a, _consts[5]))
	qj = Fn27900(m, qi, 8954207, b+128)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	Fn11865(m, 1, 8592183, 0)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	qh = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(qh)
	G = A
	goto j
er:
	cJ = 1
	fq = fq + cJ
	ab = ab + cJ
	bq = bq + cJ
	fr = fr + cJ
	goto eq
es:
	Fn1771(m, 8535930, 0)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	goto b
et:
	p9 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	Fn1771(m, 9259751, b - -64)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	goto b
eu:
	u = 8970505
	goto g
A:
	lI = bs
	fR = bq
g5:
	lJ = lI & 255
	if lJ == 0 {
		goto Q
	}
	if lJ == 37 {
		goto g6
	}
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	lI = qg
	fR = fR + 1
	goto g5
g7:
	if kP == 0 {
		u = le
		goto g
	}
	goto A
ew:
	lF = base.B2i32(bs == 45)
	fM = fq
	fN = bq + lF
g8:
	fO = 1
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fM+lF+fO))))
	if uint32((fP-48)&255) < 10 {
		fM = fM + fO
		fN = fN + fO
		goto g8
	}
	if fP&255 == 46 {
		goto g9
	}
	lH = fP
ha:
	if lH&255 == 115 {
		goto A
	}
	u = 8891744
	goto g
ex:
	lf = base.B2i32(bs == 45)
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(lf+ab))))
	lg = lf + base.B2i32(qd == 46)
	lh = ab + lg
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(lh))))
	if uint32((fF-48)&255) <= 9 {
		goto hb
	}
	lr = fF
	ls = lh
hc:
	lt = 255
	lu = ls + base.B2i32(lr&lt == 46)
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(lu))))
	if uint32((fJ-48)&lt) <= 9 {
		goto hd
	}
	lE = fJ
he:
	switch lE&255 - 69 {
	case 0, 1, 2, 32, 33, 34:
		goto A
	default:
		u = 8891744
		goto g
	}
aJ:
	aQ = bs
	cL = ab
	fs = bq
hf:
	if 63 < uint32(aQ&255) {
		goto bd
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(aQ))%64)&114383569027073 == 0 {
		goto bd
	}
	kQ = 1
	ft = cL + kQ
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	if kR != 0 {
		aQ = kR
		cL = ft
		fs = fs + kQ
		goto hf
	}
	fx = 0
	fy = ft
be:
	k2 = 255
	cM = fy + base.B2i32(fx&k2 == 46)
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	if uint32((fz-48)&k2) <= 9 {
		goto hg
	}
	fD = fz
	fE = cM
hh:
	if kO == 0 {
		goto hi
	}
	ld = fD
hj:
	le = 8891744
	switch ld&255 - 88 {
	case 0, 12, 17, 23, 29, 32:
		goto A
	default:
		u = le
		goto g
	case 11:
		goto g7
	}
ev:
	kM = br - 1
	kN = kM & 255
	if 41 <= uint32(kN) {
		goto bc
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(1924149544651))>>(uint(base.I64_extend_i32_u(kM))%64)))&1 == 0 {
		goto bc
	}
	kO = 1
	kP = base.B2i32(kN == 0)
	goto aJ
bd:
	if 9 < uint32((aQ-48)&255) {
		fx = aQ
		fy = cL
		goto be
	}
	kS = 0
	kT = aQ
	fu = fs
	kU = kS
	kV = kS
hk:
	kW = 10
	kX = 255
	kY = 48
	kZ = kV*kW + kT&kX - kY
	k0 = 1
	fv = kU + k0
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fu))))
	if uint32((fw-kY)&kX) < uint32(kW) {
		kT = fw
		fu = fu + k0
		kU = fv
		kV = kZ
		goto hk
	}
	k1 = 8750980
	if 5 < uint32(fv) {
		u = k1
		goto g
	}
	if 1024 < uint32(kZ) {
		u = k1
		goto g
	}
	fx = fw
	fy = cL + fv
	goto be
hg:
	k3 = 0
	k4 = fz
	fA = k3
	k5 = k3
hl:
	k6 = 10
	k7 = 255
	k8 = 48
	k9 = k5*k6 + k4&k7 - k8
	la = 1
	fB = fA + la
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fA+cM+la))))
	if uint32((fC-k8)&k7) < uint32(k6) {
		k4 = fC
		fA = fB
		k5 = k9
		goto hl
	}
	lb = 8750980
	if 5 < uint32(fB) {
		u = lb
		goto g
	}
	if 1024 < uint32(k9) {
		u = lb
		goto g
	}
	fD = fC
	fE = cM + fB
	goto hh
hi:
	lc = 8891744
	if fD&255 != 108 {
		u = lc
		goto g
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+1)))
	if qb != 108 {
		u = lc
		goto g
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+2)))
	ld = qc
	goto hj
hb:
	li = lg + fr
	lj = 0
	lk = fF
	fG = lj
	ll = lj
hm:
	lm = 10
	ln = 255
	lo = 48
	lp = ll*lm + lk&ln - lo
	fH = fG + 1
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fG+li+162))))
	if uint32((fI-lo)&ln) < uint32(lm) {
		lk = fI
		fG = fH
		ll = lp
		goto hm
	}
	lq = 8750980
	if 5 < uint32(fH) {
		u = lq
		goto g
	}
	if 1024 < uint32(lp) {
		u = lq
		goto g
	}
	lr = fI
	ls = li + fH + 161
	goto hc
hd:
	lv = 0
	lw = fJ
	fK = lv
	lx = lv
hn:
	ly = 10
	lz = 255
	lA = 48
	lB = lx*ly + lw&lz - lA
	lC = fK + 1
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK+(lu+1)))))
	if uint32((fL-lA)&lz) < uint32(ly) {
		lw = fL
		fK = lC
		lx = lB
		goto hn
	}
	lD = 8750980
	if 5 < uint32(lC) {
		u = lD
		goto g
	}
	if 1024 < uint32(lB) {
		u = lD
		goto g
	}
	lE = fL
	goto he
g9:
	fQ = fN
ho:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if uint32((lG-48)&255) < 10 {
		fQ = fQ + 1
		goto ho
	}
	lH = lG
	goto ha
g6:
	qe = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qe
	Fn1771(m, 9259799, b+112)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto b
bW:
	qw = *(*int32)(unsafe.Add(a, uint32(H)+8))
	lM = qw
	goto bY
bZ:
	Fn1747(m, l0, lO)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn9442(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	Fn9434(m, 9230672, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn20600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, is, d, b, c, bY, it, iu, iv, P, dY, bZ, x, b0, dZ, d0 int32
	var iw, ix, iy, p, iz, aM, iA, d1, b1, d2, b2, iB, iC, iD, iE, iF int32
	var iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, d3, iR, b3, iS, iT int32
	var aN, iU, d4, iV, iW, iX, iY, j, iZ, aq, d5, d6, i0, i1, i2, i3 int32
	var d7, ar, d8, d9, b4, i4, i5, i6, i7, as, b5, i8, b6, i9, ja, jb int32
	var aO, jc, jd, je, jf, jg, jh, ji, ea, eb, ec, b7, jj, jk, jl, jm int32
	var at, ed, W, G, B, b8, X, jn, jo, jp, jq, jr, b9, ee, js, jt int32
	var ju, jv, ef, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var ca, jJ, eg, cb, eh, jK, jL, ei, cc, ej, jM, jN, cd, aP, y, au int32
	var Y, jO, ce, Z, ek, el, jP, aQ, aR, aS, jQ, jR, jS, cf, cg, em int32
	var en, ch, eo, ep, jT, eq, er, es, aT, jU, jV, ci, et, aU, jW, Q int32
	var aV, jX, jY, eu, jZ, j0, ev, j1, j2, j3, j4, j5, j6, j7, cj, ew int32
	var j8, H, j9, ka, kb, I, kc, ex, aW, kd, ey, ke, kf, kg, ez, aX int32
	var aY, kh, R, ki, D, kj, aZ, kk, kl, km, a0, ck, kn, ko, kp, kq int32
	var eA, kr, eB, ks, kt, ku, eC, eD, cl, a1, cm, cn, kv, kw, kx, ky int32
	var co, kz, kA, kB, kC, eE, cp, eF, eG, kD, eH, av, eI, kE, kF, eJ int32
	var cq, eK, cr, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, cs int32
	var eL, kS, eM, a2, kT, kU, kV, a3, kW, ct, cu, eN, a4, eO, eP, eQ int32
	var eR, kX, eS, eT, eU, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8 int32
	var k9, la, eV, J, cv, cw, eW, n, aw, lb, eX, eY, lc, eZ, ld, le int32
	var lf, e0, e1, lg, e2, lh, li, a5, t, h, lj, S, lk, cx, ll, e3 int32
	var e4, lm, e5, ln, lo, e6, lp, lq, e7, lr, ls, lt, e8, e9, fa, lu int32
	var lv, fb, fc, lw, lx, fd, fe, cy, E, cz, K, cA, ff, ly, lz, lA int32
	var fg, lB, fh, fi, lC, fj, lD, fk, lE, fl, lF, a6, lG, fm, lH, lI int32
	var lJ, lK, fn, lL, lM, a7, aa, fo, fp, lN, fq, lO, fr, lP, fs, lQ int32
	var a8, lR, ft, lS, lT, lU, lV, fu, lW, lX, a9, ab, fv, cB, lY, fw int32
	var cC, lZ, fx, cD, l3, ba, l4, cE, l5, l6, l7, bb, l8, ax, fy, ac int32
	var fz, l9, ma, mb, bc, fA, mc, md, me, ay, fB, ad, mf, mg, mh, az int32
	var fC, fD, mi, mj, mk, bd, fE, fF, cF, ml, mm, mn, mo, fG, mp, mq int32
	var mr, cG, ms, mt, mu, mv, mw, mx, my, mz, cH, cI, mA, mB, mC, mD int32
	var be, fH, mE, cJ, cK, mF, mG, mH, fI, ae, fJ, mI, mJ, mK, bf, fK int32
	var mL, mM, mN, aA, mO, mP, mQ, mR, mS, mT, mU, fL, mV, mW, fM, g int32
	var cL, mX, mY, cM, mZ, cN, m0, cO, fN, fO, fP, fQ, cP, cQ, m1, bg int32
	var m2, cR, m3, m4, m5, m6, aB, aC, fR, m7, fS, m8, bh, m9, bi, na int32
	var fT, nb, nc, nd, af, cS, fU, ne, nf, ng, bj, nh, fV, ni, nj, bk int32
	var nk, fW, nl, nm, nn, ag, cT, fX, fY, fZ, no, np, nq, cU, aD, cV int32
	var cW, cX, nr, ns, nt, nu, T, cY, bl, f0, nv, f1, nw, nx, ny, bm int32
	var f2, bn, nz, nA, nB, f3, nC, nD, nE, nF, aE, nG, nH, nI, nJ, nK int32
	var nL, nM, nN, nO, nP, nQ, cZ, c0, c1, c2, nR, nS, nT, nU, U, c3 int32
	var bo, f4, nV, f5, nW, nX, nY, bp, f6, bq, nZ, n0, n1, f7, n2, f8 int32
	var n3, n4, n5, br, f9, c4, n6, n7, n8, n9, oa, ob, oc, od, oe, of int32
	var og, oh, oi, ga, oj, c5, ok, ol, om, on, V, bs, oo, op, oq, c6 int32
	var gb, aF, gc, or, os, gd, c7, ge, c8, ot, ou, gf, ov, ow, ox, c9 int32
	var oy, oz, oA, oB, bt, gg, oC, gh, oD, bu, oE, gi, oF, oG, oH, ah int32
	var da, gj, db, oI, gk, oJ, oK, oL, bv, gl, oM, oN, oO, oP, gm, bw int32
	var dc, oQ, oR, oS, oT, oU, oV, oW, ai, oX, oY, oZ, o0, o1, o2, o3 int32
	var o4, l, o5, q, o6, k, o7, o8, gn, o9, gp, A, e, gq, gr, dd int32
	var pa, pb, de, gs, df, pc, pd, pe, pf, aG, gt, pg, ph, gu, pi, pj int32
	var pk, pl, gv, gw, pm, gx, pn, po, gy, gz, bx, pp, pq, pr, ps, pt int32
	var pu, pv, pw, px, py, pz, pA, pB, gA, pC, dg, pD, pE, pF, pG, aH int32
	var gB, pH, pI, gC, pJ, dh, pK, pL, pM, pN, aI, gD, gE, pO, pP, pQ int32
	var gF, pR, di, pS, pT, pU, pV, aJ, gG, dj, pW, gH, pX, pY, pZ, by int32
	var gI, p0, r, p1, bz, p2, gJ, dk, gK, dl, p3, p4, p5, p6, p7, p8 int32
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, gL, qj, dm, qk, ql, bA int32
	var qm, gM, bB, qn, gN, qo, qp, qq, bC, gO, dn, qr, qs, qt, qu, gP int32
	var qv, v, qw, bD, bE, bF, bG, gQ, qx, qy, qz, qA, aj, qB, qC, qD int32
	var qE, ak, gR, gS, gT, gU, gV, qF, qG, qH, qI, qJ, qK, gW, qL, qM int32
	var qN, qO, F, gX, gY, qP, gZ, qQ, g0, g1, g2, g3, g4, g5, qR, g6 int32
	var qS, qT, do, g7, qU, qV, g8, qW, g9, dp, qX, qY, ha, qZ, q0, q1 int32
	var q2, q3, q4, q5, hb, q6, q7, q8, q9, ra, rb, aK, z, al, rc, dq int32
	var am, hc, hd, rd, bH, bI, bJ, re, rf, rg, dr, ds, he, hf, dt, hg int32
	var hh, rh, hi, hj, hk, bK, ri, rj, du, hl, rk, rl, hm, rm, rn, ro int32
	var rp, rq, rr, rs, rt, an, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, hn, dv, dw int32
	var rR, bL, bM, dx, ho, w, rS, rT, rU, hp, rV, L, dy, rW, hq, hr int32
	var rX, hs, rY, bN, rZ, r0, r1, r2, ht, dz, bO, hu, dA, r3, aL, r4 int32
	var r5, r6, r7, r8, r9, sa, sb, hv, dB, hw, sc, sd, dC, bP, se, sf int32
	var sg, hx, hy, bQ, C, dD, sh, hz, hA, hB, si, dE, sj, hC, sk, dF int32
	var hD, hE, bR, hF, hG, hH, dG, hI, hJ, sl, sm, sn, dH, so, hK, sp int32
	var sq, sr, bS, hL, hM, hN, bT, ss, st, su, sv, sw, hO, sx, sy, sz int32
	var sA, sB, sC, sD, sE, sF, hP, hQ, sG, hR, sH, sI, sJ, sK, sL, hS int32
	var sM, hT, hU, dI, sN, sO, sP, hV, sQ, sR, sS, sT, sU, sV, hW, sW int32
	var sX, sY, f, hX, dJ, sZ, hY, dK, s0, hZ, h0, h1, s1, h2, h3, s2 int32
	var h4, h5, h6, bU, h7, h8, bV, s3, h9, ia, s4, s5, ib, dL, dM, s6 int32
	var ic, dN, s7, N, dO, s8, dP, s9, id, dQ, ta, ie, tb, ig, tc, td int32
	var te, ih, tf, bW, tg, th, ti, tj, u, ii, dR, tk, dS, tl, tm, tn int32
	var O, dT, to, dU, tp, ij, tq, tr, ts, ik, tt, tu, dV, dW, tv, tw int32
	var il, dX, tx, im, ty, tz, tA, bX, in, i, o int32
	var io, ip, iq, ao, ap, ir, tB, tC, tD, tE, tF int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iW, i1, i5, i9, jk, ju, jy, jD, jF, jM, j3, j5, kI, kP, kZ, k2
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k9, lw, l9, mc, mf, mi, mq, mB, mI, mL, mP, mV, m4, ns, nw, nD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nS, nW, n3, og, ol, ow, oz, oJ, o0, pd, pE, pL, pT, pX, qy, qX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = q0, q3, ra, rm, rq, rC, r6, sa, sp, sz, sQ, sX, tq, ty
	s = 0
	is = m.G0
	d = is - 144
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = s
	if l1 == s {
		goto z
	}
	c = l1
	bY = s
av:
	it = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if it == 0 {
		G = bY
		goto A
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if iu&128 != 0 {
		G = bY
		goto A
	}
	iv = m.G0
	P = iv - 32
	m.G0 = P
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dY != 0 {
		goto aw
	}
ax:
	W = -1
k:
	m.G0 = P + 32
	if 0 <= W {
		o = W
		goto d
	}
	G = W
A:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch B - 19 {
	case 0, 96:
		goto ay
	case 1, 120:
		goto az
	default:
	case 17:
		goto aA
	case 24, 25:
		goto aB
	case 26, 27:
		goto aC
	case 30:
		goto aD
	case 31:
		goto aE
	case 32, 33:
		goto aF
	case 34, 35, 36, 37, 38, 39:
		goto aG
	case 53:
		goto aH
	case 59:
		goto aI
	case 64:
		goto aJ
	case 84, 85, 86, 87, 88, 89, 90, 91, 92, 93:
		goto aK
	case 95:
		goto aL
	case 99:
		goto aM
	case 135:
		goto aN
	case 136:
		goto aO
	case 137:
		goto aP
	case 138:
		goto aQ
	case 139:
		goto aR
	case 149:
		goto B
	case 150:
		goto aS
	case 151:
		goto aT
	case 152:
		goto aU
	case 153:
		goto aV
	case 154, 162:
		goto C
	case 155:
		goto aW
	case 156:
		goto aX
	case 157:
		goto aY
	case 158:
		goto aZ
	case 159:
		goto a0
	case 160:
		goto a1
	}
z:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	tx = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if tx <= dX {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX + 1
	tA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bX = tA + dX*20
	in = 0
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = in
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = in
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bX))) = 77
	i = l2
c:
	o = i
d:
	m.G0 = d + 144
	return o
aw:
	bZ = P + 12
	x = dY
a3:
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if b0 < 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if dZ == 0 {
		goto a4
	}
	if b0 != dZ-1 {
		goto f
	}
	d0 = -1
a5:
	iw = *(*int32)(unsafe.Add(a, uint32(x)))
	ix = Fn20651(m, 0, c, iw, d0)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	if ix != 0 {
		goto f
	}
	p = c
h:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aM = iz
a6:
	switch aM - 139 {
	case 0:
		goto a7
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto l
	case 29:
		goto a8
	case 31:
		goto a9
	case 33:
		goto ba
	case 38:
		goto D
	case 39:
		goto bb
	default:
	}
	if aM == 36 {
		goto bc
	}
l:
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(p)+5)))
	if iP&1056 != 0 {
		goto bd
	}
	if aM == 176 {
		goto be
	}
bf:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	b3 = iR
E:
	aN = base.I32_extend8_s(b3)
F:
	if uint32(aN) <= 65 {
		goto bg
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if aN == 66 {
		goto bh
	}
	if d4&255 != 67 {
		goto f
	}
G:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iV < 0 {
		goto bi
	}
bj:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if iZ != 0 {
		goto bk
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	jj = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if jj <= b7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = b7 + 1
	jm = *(*int32)(unsafe.Add(a, uint32(j)+104))
	at = jm + b7*20
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(at))) = 96
	W = l2
	goto k
f:
	ed = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ed != 0 {
		x = ed
		goto a3
	}
	goto ax
a4:
	d0 = b0
	goto a5
a:
	return 0
bc:
	iS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iT = Fn20414(m, iS, 0)
	a = m.M
	aN = base.I32_extend8_s(iT)
	goto F
D:
	iN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(iN+8)))
	p = iO
	goto h
ba:
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if iM != 88 {
		goto l
	}
	goto D
bb:
	iH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+20))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)+20))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ+iK<<4+8)))
	p = iL
	goto h
a7:
	iE = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+8)))
	p = iG
	goto h
H:
	d2 = 68
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(p)+32)))
	if b2 < 0 {
		b3 = d2
		goto E
	}
	iB = int32(*(*int16)(unsafe.Add(a, uint32(b1)+34)))
	if iB <= b2 {
		b3 = d2
		goto E
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(iC+b2*12)+5)))
	aN = base.I32_extend8_s(iD)
	goto F
a9:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if d1 == 0 {
		goto l
	}
	b1 = d1
	goto H
a8:
	iA = *(*int32)(unsafe.Add(a, uint32(p)+44))
	b1 = iA
	goto H
bd:
	iQ = *(*int32)(unsafe.Add(a, uint32(p+12)))
	p = iQ
	goto h
be:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if d3 != 176 {
		aM = d3
		goto a6
	}
	goto bf
bg:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if iU != 65 {
		goto f
	}
	goto G
bh:
	if d4&255 == 66 {
		goto G
	}
	goto f
bi:
	*(*int32)(unsafe.Add(a, uint32(bZ)+16)) = 0
	io = 0
	*(*int64)(unsafe.Add(a, uint32(bZ)+8)) = io
	*(*int64)(unsafe.Add(a, uint32(bZ))) = io
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 14133
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = l0
	iW = Fn20461(m, P+4, c)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(P)+24)))
	if iY != 0 {
		goto f
	}
	goto bj
bk:
	aq = *(*int32)(unsafe.Add(a, uint32(j)+108))
	d5 = aq + 3
	d6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if i0 <= aq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = aq + 1
	i3 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	d7 = 20
	ar = i3 + aq*d7
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = d5
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = d6
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
bn:
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if i4 <= b4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = b4 + 1
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+104))
	as = i7 + b4*20
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = d8
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(as))) = 96
bp:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if i8 <= b5 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = b5 + 1
	jb = *(*int32)(unsafe.Add(a, uint32(j)+104))
	aO = jb + b5*20
	ip = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+1)) = ip
	jc = 9
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(jc)
	*(*int64)(unsafe.Add(a, uint32(aO)+9)) = ip
	*(*int32)(unsafe.Add(a, uint32(aO)+16)) = 0
br:
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	Fn20479(m, l0, c, l2)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = jd
	jf = *(*int32)(unsafe.Add(a, uint32(j)+108))
	jg = *(*int32)(unsafe.Add(a, uint32(j)))
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(jg)+87)))
	if jh != 0 {
		goto bs
	}
	ji = *(*int32)(unsafe.Add(a, uint32(j)+104))
	ea = ji + aq*20 + 40
bt:
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = jf
	W = l2
	goto k
bm:
	i1 = Fn20060(m, j, 20, d6, d5, l2)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	goto bn
bo:
	i5 = Fn20060(m, j, 96, d9, d8, l2)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	goto bp
bq:
	b6 = 0
	i9 = Fn20060(m, j, 9, b6, b6, b6)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	goto br
bs:
	ea = 25702520
	goto bt
bl:
	jk = Fn20060(m, j, 96, ec, eb, l2)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	W = l2
	goto k
C:
	il = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if il != 0 {
		c = il
		bY = G
		goto av
	}
	goto z
I:
	if 2 <= q {
		goto bu
	}
	if q != 1 {
		dT = k
		goto bv
	}
bw:
	ic = 8
bx:
	dN = *(*int32)(unsafe.Add(a, uint32(l+ic)))
	s7 = m.G0
	N = s7 - 16
	m.G0 = N
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = dO
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = dO
	if dN == dO {
		goto by
	}
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if s8 != 168 {
		goto bz
	}
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+44))
	if dP == 0 {
		goto bA
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+43)))
	if s9 != 1 {
		goto bB
	}
	id = dP + 52
bC:
	dQ = *(*int32)(unsafe.Add(a, uint32(id)))
	ta = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if ta != ai {
		id = dQ + 24
		goto bC
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	tb = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(tb)+72))
	if ig == 0 {
		goto bD
	}
	tc = *(*int32)(unsafe.Add(a, uint32(k)+32))
	td = m.T0[ig].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ie, q, tc, N+12, N+8)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto a
	}
	if td == 0 {
		goto bE
	}
	ih = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if ih != 0 {
		goto bF
	}
	bW = 41
bG:
	ir = base.I64_extend_i32_u(bW)
	if ai != 0 {
		goto bH
	}
	ti = Fn19863(m, ir)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto a
	}
	u = ti
bI:
	if u == 0 {
		goto bJ
	}
	if bW != 0 {
		goto bK
	}
bL:
	tB = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = tB
	tC = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(u))) = tF
	ii = u + 40
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = ii
	dR = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if dR != 0 {
		goto bM
	}
	dS = 1
bN:
	if dS != 0 {
		goto bO
	}
bP:
	tl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = tn | 16
	O = u
g:
	m.G0 = N + 16
	dT = O
bv:
	to = int32(*(*uint8)(unsafe.Add(a, uint32(dT)+4)))
	if to&32 != 0 {
		goto bQ
	}
	ik = ib
bR:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	Fn20650(m, l0, dM, ik, l2, q, dT, tt)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	if q == 0 {
		i = l2
		goto c
	}
	if dM != 0 {
		i = l2
		goto c
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q == 1 {
		goto bS
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= tw {
		i = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = q
	i = l2
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bV
	s3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h9 = s3 & 192
	if h9 == 0 {
		goto K
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)+8))
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	if s4&253 != 168 {
		goto K
	}
	*(*uint8)(unsafe.Add(a, uint32(ia)+2)) = uint8(h9)
K:
	Fn20549(m, l0, l, bV, 0, 2)
	a = m.M
	s5 = m.ExcPending
	if s5 != 0 {
		goto a
	}
	ib = bV
	dL = h7
	dM = h8
	goto I
L:
	if q == 1 {
		goto bT
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q <= h4 {
		goto bU
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h6 + q
	bU = h6 + 1
m:
	h7 = h0
	h8 = 0
	bV = bU
	goto J
bV:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = hZ + q
	h7 = ak
	h8 = aj
	bV = hZ + 1
	goto J
b:
	hX = *(*int32)(unsafe.Add(a, uint32(d)+136))
	if hX == 0 {
		goto M
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dJ) {
		goto M
	}
	sZ = dJ + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(sZ)
	*(*int32)(unsafe.Add(a, uint32(l0+dJ<<2)+136)) = hX
M:
	hY = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if hY == 0 {
		i = f
		goto c
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dK) {
		i = f
		goto c
	}
	s0 = dK + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(s0)
	*(*int32)(unsafe.Add(a, uint32(l0+dK<<2)+136)) = hY
	i = f
	goto c
aH:
	sK = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if sK != 0 {
		goto N
	}
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if sL != 0 {
		goto N
	}
	hS = 0
	Fn19917(m, l0, 8699372, hS)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	o = hS
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G
	dv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bL = rR - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l0)))
	dx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dx != 0 {
		goto bW
	}
	dF = s
	hD = 0
bX:
	hE = dw - 1
	if 2 <= dw {
		goto bY
	}
bZ:
	if dw&1 != 0 {
		goto b0
	}
	sz = Fn20353(m, b, 77, 0, l2)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
b1:
	if dF != 0 {
		goto b2
	}
b3:
	sC = *(*int32)(unsafe.Add(a, uint32(b)))
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(sC)+87)))
	if sD != 0 {
		goto b4
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hP = 20
	hQ = sE + sF*hP - hP
b5:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(hQ))))
	if sG != 82 {
		goto O
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hR <= 0 {
		goto O
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sI = 1
	*(*uint16)(unsafe.Add(a, uint32(sH+hR*20-18))) = uint16(sI)
O:
	Fn20541(m, b, bL)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	f = l2
	goto b
a1:
	rt = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if an == 0 {
		goto P
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ru == 0 {
		goto b6
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if rx == 0 {
		goto P
	}
	ry = *(*int32)(unsafe.Add(a, uint32(an)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(an)+24))
	rA = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	rB = *(*int32)(unsafe.Add(a, uint32(rz+rA*20)+16))
	rC = Fn20354(m, b, 96, ry, rB, l2)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	f = l2
	goto b
aZ:
	Fn19917(m, l0, 8913025, 0)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	f = l2
	goto b
aI:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+44))
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	al = 0
	if z < al {
		du = z
		goto Q
	}
	rc = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if rc&32 == 0 {
		du = z
		goto Q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if z == 0 {
		goto b7
	}
	if 4 <= uint32(z) {
		goto b8
	}
	he = al
	hf = al
b9:
	dt = hf*12 + dq + 10
	hg = he
	hh = z & 3
ca:
	rh = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	hi = 1
	hj = int32(uint32(rh^-1)>>5)&hi + hg
	hk = hh - hi
	if hk != 0 {
		dt = dt + 12
		hg = hj
		hh = hk
		goto ca
	}
	bK = hj
R:
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(dq+z*12)+10)))
	if ri&32 == 0 {
		goto cb
	}
	rj = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+36)))
	du = rj + (z - bK)
Q:
	hl = base.I32_extend16_s(du)
cc:
	rk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rl = int32(*(*int16)(unsafe.Add(a, uint32(aK)+34)))
	hm = 1
	rm = Fn20353(m, b, 159, hl+rk*(rl+hm)+hm, l2)
	a = m.M
	rn = m.ExcPending
	if rn != 0 {
		goto a
	}
	if z < 0 {
		f = l2
		goto b
	}
	ro = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(ro+z*12)+5)))
	if rp != 69 {
		f = l2
		goto b
	}
	rq = Fn20486(m, b, 89, l2)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	f = l2
	goto b
aL:
	q7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if q7&2 != 0 {
		goto C
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20479(m, l0, q8, l2)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ra = Fn20486(m, b, 182, l2)
	a = m.M
	rb = m.ExcPending
	if rb != 0 {
		goto a
	}
	i = l2
	goto c
aD:
	hb = 0
	Fn20649(m, l0, c, l2, hb, hb)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	i = l2
	goto c
aE:
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dp = g9 - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dp
	qX = Fn20353(m, b, 77, 0, l2)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	ha = g9 - 1
	Fn20648(m, l0, c, ha, dp)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	q0 = Fn20353(m, b, 73, 1, l2)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
	Fn20541(m, b, ha)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	q3 = Fn20353(m, b, 88, l2, 0)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	Fn20541(m, b, dp)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	i = l2
	goto c
a0:
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if gX != 0 {
		goto cd
	}
ce:
	gZ = Fn20642(m, l0, F)
	a = m.M
	qQ = m.ExcPending
	if qQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = gZ
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(g0)
	g1 = gZ
	g2 = g0
cf:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if g3 == 176 {
		goto cg
	}
	g4 = g3
ch:
	g5 = g4 & 255
	if g5 != 177 {
		goto ci
	}
	g6 = F
cj:
	qS = *(*int32)(unsafe.Add(a, uint32(g6)+20))
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	do = qT
ck:
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if do != g7 {
		goto cl
	}
	g8 = g1
cm:
	qW = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	o = g8 + qW
	goto d
az:
	qG = *(*int32)(unsafe.Add(a, uint32(l0)))
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(qG)+87)))
	if qH != 0 {
		o = 0
		goto d
	}
	if B != 139 {
		goto n
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if qI&16 == 0 {
		goto n
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(qK)))
	if gW == 1 {
		goto n
	}
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if qL != 0 {
		f = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gW
	Fn19917(m, l0, 8958400, d+48)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	f = l2
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if oU&1 != 0 {
		goto cn
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+84)))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if oY&128 == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 14044
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 14045
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0
	oZ = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(oZ)
	o0 = Fn20461(m, d+72, c)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	o2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	if o2 == 0 {
		goto S
	}
	o3 = Fn20646(m, l0, c, -1)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o = o3
	goto d
aS:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if bw == 0 {
		goto T
	}
	dc = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	if dc < 0 {
		goto T
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bw)+40))
	if dc < oQ {
		goto co
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn19917(m, l0, 9255985, d+16)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	f = l2
	goto b
aF:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oy <= c9 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9 + 1
	oB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bt = oB + c9*20
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = gg
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = gg
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bt))) = 4294967369
cq:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gh = Fn20643(m, l0, oC, d+136)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oE <= bu {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bu + 1
	oH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ah = oH + bu*20
	da = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = gh
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(da)
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(ah)+1)) = uint8(da)
	gj = bu
cs:
	db = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if oI <= db {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db + 1
	oL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bv = oL + db*20
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = gl
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bv))) = 73
cu:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	oN = *(*int32)(unsafe.Add(a, uint32(b)))
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(oN)+87)))
	if oO != 0 {
		goto cv
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gm = oP + gj*20
cw:
	*(*int32)(unsafe.Add(a, uint32(gm)+8)) = oM
	f = l2
	goto b
aX:
	oo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	op = Fn20643(m, l0, oo, d+136)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if gb&532480 == 0 {
		c8 = c6
		goto U
	}
	aF = c6
	gc = gb
cx:
	if gc&524288 != 0 {
		goto cy
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if os != 114 {
		c8 = aF
		goto U
	}
	gd = aF + 12
cz:
	c7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if ge&532480 != 0 {
		aF = c7
		gc = ge
		goto cx
	}
	c8 = c7
U:
	ot = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(ot)+4)))
	gf = base.B2i32(ou == 0)
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ow = Fn20061(m, b, 93, op, l2, gf^1, gf^base.B2i32(ov == 45))
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	f = l2
	goto b
ay:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ga = Fn20643(m, l0, oi, d+136)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ok = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ok <= c5 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c5 + 1
	on = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = on + c5*20
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = ga
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(bs)
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(V)+1)) = uint8(bs)
	f = l2
	goto b
aW:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	switch n6 - 154 {
	case 0:
		goto cB
	default:
	case 2:
		goto cC
	}
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = 67584
	oa = 156
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(oa)
	ob = Fn20643(m, l0, d+72, d+136)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oe = Fn20643(m, l0, od, d+132)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto a
	}
	og = Fn20354(m, b, 108, oe, ob, l2)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	f = l2
	goto b
aK:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if nG&64 != 0 {
		goto cD
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nM = Fn20643(m, l0, nL, d+136)
	a = m.M
	nN = m.ExcPending
	if nN != 0 {
		goto a
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nP = Fn20643(m, l0, nO, d+132)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	cZ = 0
	c0 = nM
	c1 = nP
cE:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nR <= c2 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c2 + 1
	nU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = nU + c2*20
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c1
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(c3)
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(U)+1)) = uint8(c3)
cG:
	if cZ == 0 {
		f = l2
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f4 = bo + 2
	nV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if nV <= bo {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bo + 1
	nY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bp = nY + bo*20
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = f6
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = f6
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = f4
	*(*int64)(unsafe.Add(a, uint32(bp))) = 9
cI:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)))
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(nZ)+87)))
	if n0 != 0 {
		goto cJ
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f7 = n1 + cZ*20
cK:
	*(*int32)(unsafe.Add(a, uint32(f7)+8)) = bq
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if n2 <= bq {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bq + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	br = n5 + bq*20
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = f9
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = f9
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(br))) = 77
	f = l2
	goto b
aB:
	fM = d + 136
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	mX = m.G0
	m.G0 = mX - 32
	mY = m.G0
	if mY < 0 {
		goto cM
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((cM-43)&255) {
		cP = c
		goto o
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cN = Fn20653(m, mZ)
	a = m.M
	m0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cO = Fn20653(m, m0)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if fN&268435457 != 268435456 {
		goto cN
	}
cO:
	if cM == 44 {
		goto cP
	}
	fP = cO
cQ:
	cQ = fP
cR:
	m1 = m.G0
	m.G0 = m1 + 32
	if c != cQ {
		goto cS
	}
	if cL == 44 {
		goto cT
	}
	aC = 16
cU:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+6)))
	if m7&64 == 0 {
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(fS)+6)))
	if m8&64 != 0 {
		goto V
	}
	bh = Fn20600(m, l0, fS, l2)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+108))
	na = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if na <= bi {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = bi + 1
	nd = *(*int32)(unsafe.Add(a, uint32(g)+104))
	af = nd + bi*20
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = bh
	*(*uint16)(unsafe.Add(a, uint32(af)+2)) = uint16(cS)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(af)+1)) = uint8(cS)
	fU = bi
cW:
	ne = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nf = Fn20643(m, l0, ne, fM)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	cU = nf
	aD = bh
	cV = fU
	cW = bh
cX:
	cX = *(*int32)(unsafe.Add(a, uint32(g)+108))
	nr = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if nr <= cX {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = cX + 1
	nu = *(*int32)(unsafe.Add(a, uint32(g)+104))
	T = nu + cX*20
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = cW
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(cY)
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(cL)
	*(*uint8)(unsafe.Add(a, uint32(T)+1)) = uint8(cY)
cZ:
	if cV != 0 {
		goto c0
	}
i:
	f = l2
	goto b
W:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aw == 176 {
		goto c1
	}
	eX = aw
c2:
	eY = eX & 255
	if eY != 177 {
		goto c3
	}
	eZ = n
c4:
	ld = *(*int32)(unsafe.Add(a, uint32(eZ)+20))
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	if le < 2 {
		goto X
	}
	if aw == 176 {
		goto c5
	}
	e0 = aw
c6:
	e1 = e0 & 255
	if e1 != 177 {
		goto c7
	}
	e2 = n
c8:
	lh = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	a5 = li
c9:
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	S = lj - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = S
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if lk != 0 {
		f = l2
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if cx == 176 {
		goto da
	}
	e3 = cx
db:
	e4 = e3 & 255
	if e4 != 177 {
		goto dc
	}
	e5 = t
dd:
	ln = *(*int32)(unsafe.Add(a, uint32(e5)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	e6 = lo
de:
	if e6 != a5 {
		goto df
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if J == 56 {
		goto dg
	}
	e7 = J
dh:
	if aw == 139 {
		goto di
	}
	e8 = cx
	e9 = s
dj:
	if J == 58 {
		goto dk
	}
	fa = e7
dl:
	if e8&255 == 139 {
		goto dm
	}
	fb = s
dn:
	if J == 53 {
		goto do
	}
	fc = fa
dp:
	lw = Fn20353(m, h, 73, 1, l2)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	fd = a5 - 1
	fe = l0 + 136
	cy = 0
	E = cy
	cz = cy
	K = cy
	cA = fc
dq:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ff
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = ff
	if cz != 0 {
		goto dr
	}
ds:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	switch fh - 176 {
	case 0:
		goto dt
	case 1:
		goto du
	default:
	}
	fm = 0
	if fh != 139 {
		a7 = fm
		aa = fm
		goto p
	}
	lH = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+20))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI+K+8)))
	a7 = lJ
	aa = E + e9
p:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch fo - 176 {
	case 0:
		goto dv
	case 1:
		goto dw
	default:
	}
	ft = 0
	if fo != 139 {
		a9 = ft
		ab = ft
		goto q
	}
	lS = *(*int32)(unsafe.Add(a, uint32(t)+20))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+20))
	lU = *(*int32)(unsafe.Add(a, uint32(lT+K+8)))
	a9 = lU
	ab = E + fb
q:
	fv = *(*int32)(unsafe.Add(a, uint32(h)+108))
	cB = cA & 255
	Fn20644(m, l0, a7, a9, cB, aa, ab, S, cv, int32(uint32(lq)>>10)&1)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if fw == 0 {
		goto Y
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cC) {
		goto Y
	}
	lZ = cC + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(lZ)
	*(*int32)(unsafe.Add(a, uint32(fe+cC<<2))) = fw
Y:
	fx = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if fx == 0 {
		goto Z
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(cD) {
		goto Z
	}
	l3 = cD + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(l3)
	*(*int32)(unsafe.Add(a, uint32(fe+cD<<2))) = fx
Z:
	switch cB - 55 {
	case 0, 2:
		goto dx
	default:
		ax = fv
	}
r:
	fy = *(*int32)(unsafe.Add(a, uint32(h)+112))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if cw == 0 {
		goto dy
	}
	if fy <= ac {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = ac + 1
	me = *(*int32)(unsafe.Add(a, uint32(h)+104))
	ay = me + ac*20
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ay))) = 94
s:
	if E != fd {
		goto dA
	}
	ml = *(*int32)(unsafe.Add(a, uint32(h)+108))
	mm = *(*int32)(unsafe.Add(a, uint32(h)))
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(mm)+87)))
	if mn != 0 {
		goto dB
	}
	mo = *(*int32)(unsafe.Add(a, uint32(h)+104))
	fG = mo + ax*20
dC:
	*(*int32)(unsafe.Add(a, uint32(fG)+8)) = ml
	Fn20541(m, h, S)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	if J != 53 {
		f = l2
		goto b
	}
	mq = Fn20353(m, h, 19, l2, l2)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	f = l2
	goto b
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G
	J = B
	cv = s
	cw = 1
	eW = 0
	goto W
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = G
	if B == 45 {
		goto dD
	}
	eV = 53
dE:
	J = eV
	cv = 128
	cw = s
	eW = 1
	goto W
aA:
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20479(m, l0, k5, l2)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k8 = Fn20414(m, k7, 0)
	a = m.M
	k9 = Fn20353(m, b, 90, l2, k8)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	i = l2
	goto c
aY:
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = k4
	goto d
aQ:
	k1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	k2 = Fn20353(m, b, 80, k1, l2)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	i = l2
	goto c
aO:
	kR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cs = 2
	eL = kR + cs
	kS = Fn27955(m, eL)
	a = m.M
	eM = 1
	a2 = kS&1073741823 - eM
	kT = base.I32_div_s(a2, cs)
	kU = *(*int32)(unsafe.Add(a, uint32(b)))
	kV = base.I32_div_s(a2, cs)
	a3 = Fn19876(m, kU, base.I64_extend_i32_u(kV+eM))
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	if a3 != 0 {
		goto dF
	}
dG:
	kZ = Fn20477(m, b, 79, kT, l2, 0, a3, -7)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	i = l2
	goto c
aJ:
	kO = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kP = Fn20354(m, b, 77, 0, l2, l2+kO-1)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	i = l2
	goto c
aM:
	kM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn20613(m, b, l2, kM)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	i = l2
	goto c
aN:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn20641(m, b, kK, 0, l2)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	i = l2
	goto c
aU:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if eH&532480 == 0 {
		cr = c
		goto aa
	}
	av = c
	eI = eH
dH:
	if eI&524288 != 0 {
		goto dI
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if kF != 114 {
		cr = av
		goto aa
	}
	eJ = av + 12
dJ:
	cq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if eK&532480 != 0 {
		av = cq
		eI = eK
		goto dH
	}
	cr = cq
aa:
	kG = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+4)))
	kI = Fn20353(m, b, 73, base.B2i32(kH == 0), l2)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	i = l2
	goto c
aP:
	Fn20639(m, l0, c, 0, l2)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	i = l2
	goto c
B:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if jH&32 != 0 {
		goto dK
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cd < 0 {
		goto dL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if j7 == 0 {
		cm = cd
		goto ab
	}
	cj = 0
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if ew == cj {
		cl = cj
		goto t
	}
	j8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	H = ew
dM:
	j9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if j9 != j8 {
		goto ac
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if ka != kb {
		goto ac
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if kc == 0 {
		aY = s
		goto ad
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+108))
	kd = *(*int32)(unsafe.Add(a, uint32(I)+112))
	if kd <= aW {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(I)+108)) = aW + 1
	kg = *(*int32)(unsafe.Add(a, uint32(I)+104))
	ez = 20
	aX = kg + aW*ez
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(aX))) = ez
	aY = aW
ad:
	kh = *(*int32)(unsafe.Add(a, uint32(H)))
	R = Fn20600(m, l0, kh, l2)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(D)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if kj <= aZ {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(D)+108)) = aZ + 1
	km = *(*int32)(unsafe.Add(a, uint32(D)+104))
	a0 = km + aZ*20
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(a0))) = 98
	ck = aZ
dP:
	kn = *(*int32)(unsafe.Add(a, uint32(D)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn)+87)))
	if ko == 0 {
		goto dQ
	}
dR:
	if aY == 0 {
		cl = R
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(I)+108))
	ks = *(*int32)(unsafe.Add(a, uint32(I)))
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ks)+87)))
	if kt != 0 {
		goto dS
	}
	ku = *(*int32)(unsafe.Add(a, uint32(I)+104))
	eC = ku + aY*20
	*(*int32)(unsafe.Add(a, uint32(eC)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = R
	a1 = R
ae:
	if a1 != 0 {
		o = a1
		goto d
	}
	cm = cd
ab:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kx = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	Fn20578(m, kv, kw, cm, kx, l2)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	if cn == 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(co)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(kz)+87)))
	if kA == 0 {
		goto dT
	}
	cp = 25702520
dU:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if eF != 96 {
		goto dV
	}
	eG = cn
dW:
	*(*uint16)(unsafe.Add(a, uint32(cp)+2)) = uint16(eG)
af:
	o = l2
	goto d
aT:
	b8 = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jn = *(*int32)(unsafe.Add(a, uint32(X)+28))
	if b8 < jn {
		goto dX
	}
	jF = Fn20353(m, b, 77, 0, l2)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	f = l2
	goto b
dX:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if jo == 0 {
		goto dY
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if jq != 0 {
		goto dZ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if jA != 0 {
		goto B
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jC = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	jD = Fn20354(m, b, 96, jB, jC, l2)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	i = l2
	goto c
dY:
	jp = *(*int32)(unsafe.Add(a, uint32(X)+16))
	o = jp + b8
	goto d
dZ:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+24))
	b9 = jr + b8*20
	ee = *(*int32)(unsafe.Add(a, uint32(b9)))
	js = *(*int32)(unsafe.Add(a, uint32(X)+12))
	jt = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	ju = Fn20354(m, b, 96, js, jt, l2)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	if ee == 0 {
		i = l2
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	if ef < 0 {
		i = l2
		goto c
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(jw+ef*12)+5)))
	if jx != 69 {
		i = l2
		goto c
	}
	jy = Fn20486(m, b, 89, l2)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	i = l2
	goto c
dK:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ca = Fn20600(m, l0, jI, l2)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	eg = 68
	cb = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if cb < 0 {
		cc = eg
		goto ag
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jK = int32(*(*int16)(unsafe.Add(a, uint32(eh)+34)))
	if jK <= cb {
		cc = eg
		goto ag
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	ei = int32(*(*int8)(unsafe.Add(a, uint32(jL+cb*12)+5)))
	if ei < 66 {
		o = ca
		goto d
	}
	cc = ei
ag:
	ej = 1
	jM = Fn20477(m, b, 98, ca, ej, 0, cc<<(uint(ej)%32)&254+23783884, -1)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	o = ca
	goto d
dL:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if !(aP < 0) {
		cm = aP - 1
		goto ab
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if y < 0 {
		goto d0
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = 0
	if y < Y {
		ci = y
		goto ah
	}
	jO = *(*int32)(unsafe.Add(a, uint32(au)+28))
	if jO&32 == 0 {
		ci = y
		goto ah
	}
	ce = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if y == 0 {
		goto d1
	}
	if 4 <= uint32(y) {
		goto d2
	}
	em = Y
	en = Y
d3:
	ch = en*12 + ce + 10
	eo = em
	ep = y & 3
d4:
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	eq = 1
	er = int32(uint32(jT^-1)>>5)&eq + eo
	es = ep - eq
	if es != 0 {
		ch = ch + 12
		eo = er
		ep = es
		goto d4
	}
	aT = er
ai:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(ce+y*12)+10)))
	if jU&32 == 0 {
		goto d5
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(au)+36)))
	ci = jV + (y - aT)
ah:
	et = base.I32_extend16_s(ci)
d6:
	aU = et - aP
	jW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	Q = jW + y*12
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+10)))
	if aV&96 != 0 {
		goto d7
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+5)))
	if j2 != 69 {
		o = aU
		goto d
	}
	j3 = Fn20353(m, b, 83, aU, l2)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	j5 = Fn20486(m, b, 89, l2)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	i = l2
	goto c
d0:
	o = aP ^ -1
	goto d
d1:
	aT = Y
	goto ai
d2:
	Z = ce + 46
	ek = Y
	el = Y
d8:
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(Z-36))))
	aQ = -1
	aR = 5
	aS = 1
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z-24))))
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(Z-12))))
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	cf = int32(uint32(jP^aQ)>>(uint(aR)%32))&aS + ek + int32(uint32(jQ^aQ)>>(uint(aR)%32))&aS + int32(uint32(jR^aQ)>>(uint(aR)%32))&aS + int32(uint32(jS^aQ)>>(uint(aR)%32))&aS
	cg = el + 4
	if y&32764 != cg {
		Z = Z + 48
		ek = cf
		el = cg
		goto d8
	}
	if y&3 == 0 {
		aT = cf
		goto ai
	}
	em = cf
	en = cg
	goto d3
d5:
	et = base.I32_extend16_s(aT)
	goto d6
d7:
	if aV&256 != 0 {
		goto d9
	}
	eu = aV | 256
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(eu)
	if aV&128 != 0 {
		goto ea
	}
	ev = eu
eb:
	j1 = ev & 65151
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(j1)
	o = aU
	goto d
d9:
	jX = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(d))) = jX
	Fn19917(m, l0, 9278275, d)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	o = 0
	goto d
ea:
	Fn20638(m, l0, au, Q, aU)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+10)))
	ev = j0
	goto eb
t:
	a1 = cl
	goto ae
ec:
	cl = cj
	goto t
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if eD != 0 {
		H = eD
		goto dM
	}
	goto ec
dN:
	ey = 0
	ke = Fn20060(m, I, 20, ex, ey, ey)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	aY = ke
	goto ad
dO:
	kk = Fn20060(m, D, 98, R, 1, 0)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	ck = kk
	goto dP
dQ:
	kp = *(*int32)(unsafe.Add(a, uint32(D)+104))
	if ck < 0 {
		goto ed
	}
	eA = ck
ee:
	Fn20051(m, D, kp+eA*20, H+17, 1)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto dR
ed:
	kq = *(*int32)(unsafe.Add(a, uint32(D)+108))
	eA = kq - 1
	goto ee
dS:
	*(*int32)(unsafe.Add(a, _consts[9])) = eB
	*(*int32)(unsafe.Add(a, _consts[10])) = R
	a1 = R
	goto ae
dT:
	kB = *(*int32)(unsafe.Add(a, uint32(co)+104))
	kC = *(*int32)(unsafe.Add(a, uint32(co)+108))
	eE = 20
	cp = kB + kC*eE - eE
	goto dU
dV:
	if eF != 178 {
		goto af
	}
	eG = cn & 1
	goto dW
dI:
	kE = *(*int32)(unsafe.Add(a, uint32(av)+20))
	eJ = kE + 8
	goto dJ
dF:
	if 2 <= a2 {
		goto ef
	}
	eU = s
eg:
	kY = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+eU))) = uint8(kY)
	goto dG
ef:
	ct = 0
	cu = s
eh:
	eN = ct + eL
	a4 = 1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+a4))))
	eP = 7
	eQ = 9
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(eN))))
	kX = (int32(uint32(base.I32_extend8_s(eO<<(uint(a4)%32)))>>(uint(eP)%32))&eQ+eO)&15 | (int32(uint32(base.I32_extend8_s(eR<<(uint(a4)%32)))>>(uint(eP)%32))&eQ+eR)<<4
	*(*uint8)(unsafe.Add(a, uint32(a3+cu))) = uint8(kX)
	eS = cu + a4
	eT = ct + 2
	if eT < a2-1 {
		ct = eT
		cu = eS
		goto eh
	}
	eU = eS
	goto eg
dD:
	eV = 54
	goto dE
X:
	cG = 0
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if base.B2i32(cw == cG)|base.B2i32(ms&64 == cG) == cG {
		goto ei
	}
	mv = Fn20643(m, l0, n, d+136)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = mv
	mx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	my = Fn20643(m, l0, mx, d+132)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = my
	cH = 0
ej:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if mA <= cI {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI + 1
	mD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	be = mD + cI*20
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(be)+16)) = fH
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = fH
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(be))) = 4294967369
el:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+72))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn20644(m, l0, n, mE, J, cJ, cK, mF+2, cv, int32(uint32(mG)>>10)&1)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if eW != 0 {
		goto em
	}
	if fI <= ae {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
	mN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aA = mN + ae*20
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cK
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aA))) = 94
eo:
	if cH == 0 {
		f = l2
		goto b
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mP = Fn20353(m, b, 9, 0, mO+2)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mS = *(*int32)(unsafe.Add(a, uint32(b)))
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(mS)+87)))
	if mT != 0 {
		goto ep
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fL = mU + cH*20
eq:
	*(*int32)(unsafe.Add(a, uint32(fL)+8)) = mR
	mV = Fn20353(m, b, 77, 0, l2)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	f = l2
	goto b
c1:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	eX = lb
	goto c2
c3:
	if eY != 139 {
		goto X
	}
	lc = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eZ = lc
	goto c4
c5:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	e0 = lf
	goto c6
c7:
	if e1 != 139 {
		a5 = 1
		goto c9
	}
	lg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	e2 = lg
	goto c8
da:
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	e3 = ll
	goto db
dc:
	if e4 != 139 {
		e6 = 1
		goto de
	}
	lm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	e5 = lm
	goto dd
df:
	Fn19917(m, l0, 8913025, 0)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	f = l2
	goto b
dg:
	e7 = 57
	goto dh
di:
	lr = Fn20642(m, l0, n)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	e8 = lt
	e9 = lr
	goto dj
dk:
	fa = 55
	goto dl
dm:
	lu = Fn20642(m, l0, t)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	fb = lu
	goto dn
do:
	fc = 54
	goto dp
dr:
	ly = *(*int32)(unsafe.Add(a, uint32(h)))
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+87)))
	if lz != 0 {
		goto er
	}
	lA = *(*int32)(unsafe.Add(a, uint32(h)+104))
	fg = lA + cz*20
es:
	lB = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, uint32(fg)+8)) = lB
	goto ds
er:
	fg = 25702520
	goto es
du:
	lK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(lK+K+8)))
	lL = Fn20643(m, l0, fn, d+72)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	a7 = fn
	aa = lL
	goto p
dt:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if fi != 177 {
		goto et
	}
	fk = *(*int32)(unsafe.Add(a, uint32(n)+20))
	lE = *(*int32)(unsafe.Add(a, uint32(fk)))
	if lE < 2 {
		a6 = n
		goto u
	}
	fl = fk
eu:
	lF = *(*int32)(unsafe.Add(a, uint32(fl+K+8)))
	a6 = lF
u:
	lG = *(*int32)(unsafe.Add(a, uint32(n)+28))
	a7 = a6
	aa = E + lG
	goto p
et:
	if fi != 139 {
		a6 = n
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(lC)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 2 <= lD {
		fl = fj
		goto eu
	}
	a6 = n
	goto u
dw:
	lV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(lV+K+8)))
	lW = Fn20643(m, l0, fu, d+140)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	a9 = fu
	ab = lW
	goto q
dv:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if fp != 177 {
		goto ev
	}
	fr = *(*int32)(unsafe.Add(a, uint32(t)+20))
	lP = *(*int32)(unsafe.Add(a, uint32(fr)))
	if lP < 2 {
		a8 = t
		goto v
	}
	fs = fr
ew:
	lQ = *(*int32)(unsafe.Add(a, uint32(fs+K+8)))
	a8 = lQ
v:
	lR = *(*int32)(unsafe.Add(a, uint32(t)+28))
	a9 = a8
	ab = E + lR
	goto q
ev:
	if fp != 139 {
		a8 = t
		goto v
	}
	lN = *(*int32)(unsafe.Add(a, uint32(t)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(lN)+20))
	lO = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 2 <= lO {
		fs = fq
		goto ew
	}
	a8 = t
	goto v
dx:
	if fd <= E {
		ax = fv
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+108))
	l4 = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if !(l4 <= ba) {
		*(*int32)(unsafe.Add(a, uint32(h)+108)) = ba + 1
		l7 = *(*int32)(unsafe.Add(a, uint32(h)+104))
		bb = l7 + ba*20
		iq = 0
		*(*int64)(unsafe.Add(a, uint32(bb)+1)) = iq
		l8 = 59
		*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(l8)
		*(*int64)(unsafe.Add(a, uint32(bb)+9)) = iq
		*(*int32)(unsafe.Add(a, uint32(bb)+16)) = 0
		ax = ba
		goto r
	}
	cE = 0
	l5 = Fn20060(m, h, 59, cE, cE, cE)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	ax = l5
	goto r
dy:
	if !(fy <= ac) {
		*(*int32)(unsafe.Add(a, uint32(h)+108)) = ac + 1
		mb = *(*int32)(unsafe.Add(a, uint32(h)+104))
		bc = mb + ac*20
		fA = 0
		*(*int32)(unsafe.Add(a, uint32(bc)+16)) = fA
		*(*int32)(unsafe.Add(a, uint32(bc)+12)) = fA
		*(*int32)(unsafe.Add(a, uint32(bc)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bc))) = 73
		goto s
	}
	fz = 0
	l9 = Fn20060(m, h, 73, fz, l2, fz)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	goto s
dz:
	mc = Fn20060(m, h, 94, aa, l2, ab)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	goto s
dA:
	fB = *(*int32)(unsafe.Add(a, uint32(h)+112))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+108))
	if cB == 54 {
		goto ex
	}
	if fB <= ad {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(h)+108)) = ad + 1
	mk = *(*int32)(unsafe.Add(a, uint32(h)+104))
	bd = mk + ad*20
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(bd)+16)) = fE
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(bd))) = 9
ez:
	if E == a5-2 {
		goto eA
	}
	fF = cA
eB:
	cF = fF
aj:
	E = E + 1
	cz = ax
	K = K + 16
	cA = cF
	goto dq
ex:
	if !(fB <= ad) {
		*(*int32)(unsafe.Add(a, uint32(h)+108)) = ad + 1
		mh = *(*int32)(unsafe.Add(a, uint32(h)+104))
		az = mh + ad*20
		fC = 0
		*(*int32)(unsafe.Add(a, uint32(az)+16)) = fC
		*(*int32)(unsafe.Add(a, uint32(az)+12)) = fC
		*(*int32)(unsafe.Add(a, uint32(az)+8)) = S
		*(*int32)(unsafe.Add(a, uint32(az)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(az))) = 52
		cF = 54
		goto aj
	}
	mf = Fn20060(m, h, 52, l2, S, 0)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	cF = 54
	goto aj
ey:
	fD = 0
	mi = Fn20060(m, h, 9, fD, S, fD)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto ez
eA:
	fF = J
	goto eB
dB:
	fG = 25702520
	goto dC
ei:
	mt = Fn20645(m, l0, c, d+128, d+72, d+136, d+132)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	cH = mt
	goto ej
ek:
	mB = Fn20060(m, b, 73, 1, l2, 0)
	a = m.M
	mC = m.ExcPending
	if mC != 0 {
		goto a
	}
	goto el
em:
	if !(fI <= ae) {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + 1
		mK = *(*int32)(unsafe.Add(a, uint32(b)+104))
		bf = mK + ae*20
		fK = 0
		*(*int32)(unsafe.Add(a, uint32(bf)+16)) = fK
		*(*int32)(unsafe.Add(a, uint32(bf)+12)) = fK
		*(*int32)(unsafe.Add(a, uint32(bf)+8)) = l2
		*(*int64)(unsafe.Add(a, uint32(bf))) = 73
		f = l2
		goto b
	}
	fJ = 0
	mI = Fn20060(m, b, 73, fJ, l2, fJ)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	f = l2
	goto b
en:
	mL = Fn20060(m, b, 94, cJ, l2, cK)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	goto eo
ep:
	fL = 25702520
	goto eq
cM:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cQ = cP
	goto cR
eC:
	if base.B2i32(fN&536870913 != 536870912)&base.B2i32(fO&268435457 != 268435456) != 0 {
		cP = c
		goto o
	}
	if cM == 44 {
		goto eD
	}
	fQ = cN
eE:
	cP = fQ
	goto o
cN:
	fO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if fO&536870913 != 536870912 {
		goto eC
	}
	goto cO
cP:
	fP = cN
	goto cQ
eD:
	fQ = cO
	goto eE
cS:
	bg = Fn20600(m, l0, cQ, l2)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+108))
	m3 = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if !(m3 <= cR) {
		*(*int32)(unsafe.Add(a, uint32(g)+108)) = cR + 1
		m6 = *(*int32)(unsafe.Add(a, uint32(g)+104))
		aB = m6 + cR*20
		*(*int32)(unsafe.Add(a, uint32(aB)+16)) = 0
		*(*int32)(unsafe.Add(a, uint32(aB)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bg
		*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bg
		*(*int32)(unsafe.Add(a, uint32(aB))) = 44
		goto i
	}
	m4 = Fn20060(m, g, 44, bg, bg, l2)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	goto i
cT:
	aC = 17
	goto cU
V:
	bj = Fn20600(m, l0, fR, l2)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	fV = 0
	ni = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(ni)+6)))
	if nj&64 != 0 {
		goto eF
	}
	fY = fV
	fZ = fV
eG:
	no = *(*int32)(unsafe.Add(a, uint32(c)+16))
	np = Fn20643(m, l0, no, fM)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	cU = bj
	aD = fY
	cV = fZ
	cW = np
	goto cX
cV:
	fT = 0
	nb = Fn20060(m, g, aC, bh, fT, fT)
	a = m.M
	nc = m.ExcPending
	if nc != 0 {
		goto a
	}
	fU = nb
	goto cW
eF:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+108))
	nk = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if nk <= bk {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = bk + 1
	nn = *(*int32)(unsafe.Add(a, uint32(g)+104))
	ag = nn + bk*20
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bj
	*(*uint16)(unsafe.Add(a, uint32(ag)+2)) = uint16(cT)
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(ag)+1)) = uint8(cT)
	fX = bk
eI:
	fY = bj
	fZ = fX
	goto eG
eH:
	fW = 0
	nl = Fn20060(m, g, aC, bj, fW, fW)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	fX = nl
	goto eI
cY:
	ns = Fn20060(m, g, cL, cW, cU, l2)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
	goto cZ
c0:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+108))
	f0 = bl + 2
	nv = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if nv <= bl {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = bl + 1
	ny = *(*int32)(unsafe.Add(a, uint32(g)+104))
	bm = ny + bl*20
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+16)) = f2
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = f2
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = f0
	*(*int64)(unsafe.Add(a, uint32(bm))) = 9
eK:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+108))
	nz = *(*int32)(unsafe.Add(a, uint32(g)))
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(nz)+87)))
	if nA != 0 {
		goto eL
	}
	nB = *(*int32)(unsafe.Add(a, uint32(g)+104))
	f3 = nB + cV*20
eM:
	*(*int32)(unsafe.Add(a, uint32(f3)+8)) = bn
	nC = *(*int32)(unsafe.Add(a, uint32(g)+112))
	if nC <= bn {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = bn + 1
	nF = *(*int32)(unsafe.Add(a, uint32(g)+104))
	aE = nF + bn*20
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = 43
	goto i
eJ:
	f1 = 0
	nw = Fn20060(m, g, 9, f1, f0, f1)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	goto eK
eL:
	f3 = 25702520
	goto eM
eN:
	nD = Fn20060(m, g, 43, aD, aD, l2)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	goto i
cD:
	nH = Fn20645(m, l0, c, d+128, d+72, d+136, d+132)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(d)+128))
	nK = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cZ = nH
	c0 = nJ
	c1 = nK
	goto cE
cF:
	nS = Fn20060(m, b, B, c1, c0, l2)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
	goto cG
cH:
	f5 = 0
	nW = Fn20060(m, b, 9, f5, f4, f5)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	goto cI
cJ:
	f7 = 25702520
	goto cK
cL:
	f8 = 0
	n3 = Fn20060(m, b, 77, f8, l2, f8)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
	f = l2
	goto b
cB:
	n8 = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	Fn20641(m, b, n8, 1, l2)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	i = l2
	goto c
cC:
	Fn20639(m, l0, c4, 1, l2)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	i = l2
	goto c
cA:
	ol = Fn20060(m, b, B, ga, l2, 0)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	f = l2
	goto b
cy:
	or = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	gd = or + 8
	goto cz
cp:
	oz = Fn20060(m, b, 73, 1, l2, 0)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	goto cq
cr:
	gi = 0
	oF = Fn20060(m, b, B, gh, gi, gi)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
	gj = oF
	goto cs
ct:
	gk = 0
	oJ = Fn20060(m, b, 73, gk, l2, gk)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	goto cu
cv:
	gm = 25702520
	goto cw
co:
	oS = *(*int32)(unsafe.Add(a, uint32(bw)+28))
	oT = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	o = oS + (oT + dc)
	goto d
cn:
	oV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+56))
	o = oW
	goto d
S:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		goto eO
	}
	q = s
eP:
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = Fn20098(m, ai, o6, q, oX&255, 0)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	if k == 0 {
		goto ak
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if o8 != 0 {
		goto ak
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto al
	}
	if gn&4194304 == 0 {
		goto al
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gp = m.G0
	A = gp + -64
	m.G0 = A
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch o9 {
	case 0:
		goto eQ
	case 1:
		goto eR
	case 2:
		goto eS
	case 3:
		goto eT
	case 4:
		goto eU
	case 5:
		goto eV
	default:
	}
	px = *(*int32)(unsafe.Add(a, uint32(l)+8))
	py = Fn20600(m, l0, px, l2)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto a
	}
	v = py
e:
	m.G0 = A - -64
	o = v
	goto d
eO:
	o5 = *(*int32)(unsafe.Add(a, uint32(l)))
	q = o5
	goto eP
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	Fn19917(m, l0, 9255961, d+32)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	f = l2
	goto b
al:
	if gn&2621440 != 0 {
		goto eW
	}
eX:
	if 0 < q {
		goto eY
	}
	gS = 0
	if l != 0 {
		h0 = gS
		goto L
	}
	gT = gS
	gU = s
eZ:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = gV
	ib = gV
	dL = gU
	dM = gT
	goto I
eU:
	p0 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	r = p0
j:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bz = p1
e0:
	switch bz - 139 {
	case 0:
		goto e1
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto w
	case 29:
		goto e2
	case 31:
		goto e3
	case 33:
		goto e4
	case 38:
		goto am
	case 39:
		goto e5
	default:
	}
	if bz == 36 {
		goto e6
	}
w:
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(r)+5)))
	if qh&1056 != 0 {
		goto e7
	}
	if bz == 176 {
		goto e8
	}
e9:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	dm = qj
an:
	bA = base.I32_extend8_s(dm)
ao:
	if 65 <= bA {
		goto fa
	}
	gM = 8817096
fb:
	bB = *(*int32)(unsafe.Add(a, uint32(e)+108))
	qn = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if qn <= bB {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = bB + 1
	qq = *(*int32)(unsafe.Add(a, uint32(e)+104))
	bC = qq + bB*20
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(bC)+16)) = gO
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(bC))) = 118
	dn = bB
fd:
	qr = *(*int32)(unsafe.Add(a, uint32(e)))
	qs = int32(*(*uint8)(unsafe.Add(a, uint32(qr)+87)))
	if qs != 0 {
		v = l2
		goto e
	}
	qt = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if dn < 0 {
		goto fe
	}
	gP = dn
ff:
	Fn20051(m, e, qt+gP*20, gM, 0)
	a = m.M
	qv = m.ExcPending
	if qv != 0 {
		goto a
	}
	v = l2
	goto e
eR:
	gE = *(*int32)(unsafe.Add(a, uint32(l)+24))
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	if pO == 168 {
		goto fg
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+108))
	pW = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if pW <= dj {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = dj + 1
	pZ = *(*int32)(unsafe.Add(a, uint32(e)+104))
	by = pZ + dj*20
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(by)+16)) = gI
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = gI
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(by))) = 77
	v = l2
	goto e
eS:
	pH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	pI = *(*int32)(unsafe.Add(a, uint32(l)+24))
	gC = Fn20654(m, l0, pH, pI, -1)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(e)+108))
	pK = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if pK <= dh {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = dh + 1
	pN = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aI = pN + dh*20
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = gD
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = gD
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = gC
	*(*int32)(unsafe.Add(a, uint32(aI))) = 73
	v = l2
	goto e
eT:
	pA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	gA = Fn20651(m, 0, pA, pB, -1)
	a = m.M
	pC = m.ExcPending
	if pC != 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(e)+108))
	pD = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if pD <= dg {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = dg + 1
	pG = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aH = pG + dg*20
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = gB
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = gB
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(aH))) = 73
	v = l2
	goto e
eV:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ao
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(A)+48)) = ao
	*(*int64)(unsafe.Add(a, uint32(A)+40)) = ao
	*(*int64)(unsafe.Add(a, uint32(A)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	pu = 158
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(pu)
	pv = Fn20600(m, l0, gp+-56, l2)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	v = pv
	goto e
eQ:
	gq = *(*int32)(unsafe.Add(a, uint32(l)))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	dd = gr - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dd
	pa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	Fn20479(m, l0, pa, l2)
	a = m.M
	pb = m.ExcPending
	if pb != 0 {
		goto a
	}
	if 2 <= gq {
		goto fk
	}
fl:
	pi = *(*int32)(unsafe.Add(a, uint32(e)))
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(pi)+87)))
	if pj != 0 {
		goto fm
	}
	pk = *(*int32)(unsafe.Add(a, uint32(e)+104))
	pl = *(*int32)(unsafe.Add(a, uint32(e)+108))
	gv = 20
	gw = pk + pl*gv - gv
fn:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if pm != 82 {
		goto ap
	}
	gx = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if gx <= 0 {
		goto ap
	}
	pn = *(*int32)(unsafe.Add(a, uint32(e)+104))
	po = 1
	*(*uint16)(unsafe.Add(a, uint32(pn+gx*20-18))) = uint16(po)
ap:
	gy = 0
	gz = gy - gr
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	pp = *(*int32)(unsafe.Add(a, uint32(bx)+64))
	pq = *(*int32)(unsafe.Add(a, uint32(bx)+68))
	if pp+pq < gy {
		goto fo
	}
	ps = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	pt = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(ps+gz<<2))) = pt
	v = l2
	goto e
fk:
	de = l + 24
	gs = gq - 1
fp:
	df = *(*int32)(unsafe.Add(a, uint32(e)+108))
	pc = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if pc <= df {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = df + 1
	pf = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aG = pf + df*20
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = gt
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = gt
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(aG))) = 52
fr:
	pg = *(*int32)(unsafe.Add(a, uint32(de)))
	Fn20479(m, l0, pg, l2)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	gu = gs - 1
	if gu != 0 {
		de = de + 16
		gs = gu
		goto fp
	}
	goto fl
fq:
	pd = Fn20060(m, e, 52, l2, dd, 0)
	a = m.M
	pe = m.ExcPending
	if pe != 0 {
		goto a
	}
	goto fr
fm:
	gw = 25702520
	goto fn
fo:
	Fn20617(m, bx, e, gz)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	v = l2
	goto e
fj:
	pE = Fn20060(m, e, 73, gA, l2, 0)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	v = l2
	goto e
fi:
	pL = Fn20060(m, e, 73, gC, l2, 0)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	v = l2
	goto e
fg:
	pP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(gE)+28))
	gF = Fn20531(m, pP, pQ, 1)
	a = m.M
	pR = m.ExcPending
	if pR != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+108))
	pS = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if !(pS <= di) {
		*(*int32)(unsafe.Add(a, uint32(e)+108)) = di + 1
		pV = *(*int32)(unsafe.Add(a, uint32(e)+104))
		aJ = pV + di*20
		gG = 0
		*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = gG
		*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gG
		*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = l2
		*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = gF
		*(*int32)(unsafe.Add(a, uint32(aJ))) = 73
		v = l2
		goto e
	}
	pT = Fn20060(m, e, 73, gF, l2, 0)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	v = l2
	goto e
fh:
	gH = 0
	pX = Fn20060(m, e, 77, gH, l2, gH)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	v = l2
	goto e
e6:
	qk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ql = Fn20414(m, qk, 0)
	a = m.M
	bA = base.I32_extend8_s(ql)
	goto ao
am:
	qf = *(*int32)(unsafe.Add(a, uint32(r)+20))
	qg = *(*int32)(unsafe.Add(a, uint32(qf+8)))
	r = qg
	goto j
e4:
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if qe != 88 {
		goto w
	}
	goto am
e5:
	p9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+20))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+20))
	qc = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	qd = *(*int32)(unsafe.Add(a, uint32(qb+qc<<4+8)))
	r = qd
	goto j
e1:
	p6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+20))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7+8)))
	r = p8
	goto j
aq:
	gK = 68
	dl = int32(*(*int16)(unsafe.Add(a, uint32(r)+32)))
	if dl < 0 {
		dm = gK
		goto an
	}
	p3 = int32(*(*int16)(unsafe.Add(a, uint32(dk)+34)))
	if p3 <= dl {
		dm = gK
		goto an
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(p4+dl*12)+5)))
	bA = base.I32_extend8_s(p5)
	goto ao
e3:
	gJ = *(*int32)(unsafe.Add(a, uint32(r)+44))
	if gJ == 0 {
		goto w
	}
	dk = gJ
	goto aq
e2:
	p2 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	dk = p2
	goto aq
e7:
	qi = *(*int32)(unsafe.Add(a, uint32(r+12)))
	r = qi
	goto j
e8:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if gL != 176 {
		bz = gL
		goto e0
	}
	goto e9
fa:
	qm = *(*int32)(unsafe.Add(a, uint32(bA<<2)+uint32(_consts[11])))
	gM = qm
	goto fb
fc:
	gN = 0
	qo = Fn20060(m, e, 118, gN, l2, gN)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto a
	}
	dn = qo
	goto fd
fe:
	qu = *(*int32)(unsafe.Add(a, uint32(e)+108))
	gP = qu - 1
	goto ff
eW:
	Fn20647(m, l0, c, k)
	a = m.M
	qw = m.ExcPending
	if qw != 0 {
		goto a
	}
	goto eX
eY:
	bD = 0
	bE = l + 8
	bF = s
	bG = s
fs:
	if 31 < uint32(bD) {
		aj = bG
		goto ar
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 14044
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 14045
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l0
	qx = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+92)) = uint16(qx)
	if gQ != 0 {
		goto ft
	}
fu:
	aj = int32(int64(int32(1)<<(uint(bD)%32)) | int64(bG))
ar:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if qB&32 == 0 {
		ak = bF
		goto as
	}
	if bF != 0 {
		ak = bF
		goto as
	}
	qC = *(*int32)(unsafe.Add(a, uint32(bE)))
	qD = Fn20086(m, l0, qC)
	a = m.M
	qE = m.ExcPending
	if qE != 0 {
		goto a
	}
	ak = qD
as:
	gR = bD + 1
	if q != gR {
		bD = gR
		bE = bE + 16
		bF = ak
		bG = aj
		goto fs
	}
	if l == 0 {
		goto fv
	}
	if aj != 0 {
		goto bV
	}
	h0 = ak
	goto L
ft:
	qy = Fn20461(m, d+72, gQ)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	qA = int32(*(*uint16)(unsafe.Add(a, uint32(d)+92)))
	if qA == 0 {
		aj = bG
		goto ar
	}
	goto fu
fv:
	gT = aj
	gU = ak
	goto eZ
n:
	qN = Fn20642(m, l0, c)
	a = m.M
	qO = m.ExcPending
	if qO != 0 {
		goto a
	}
	o = qN
	goto d
cd:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if uint32(qP) <= uint32(gY) {
		g1 = gX
		g2 = gY
		goto cf
	}
	goto ce
cg:
	g4 = g2
	goto ch
ci:
	if g5 != 139 {
		do = 1
		goto ck
	}
	qR = *(*int32)(unsafe.Add(a, uint32(F)+20))
	g6 = qR
	goto cj
cl:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = do
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = g7
	Fn19917(m, l0, 8539289, d - -64)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	qV = *(*int32)(unsafe.Add(a, uint32(F)+28))
	g8 = qV
	goto cm
b7:
	bK = al
	goto R
b8:
	am = dq + 46
	hc = al
	hd = al
fw:
	rd = int32(*(*uint16)(unsafe.Add(a, uint32(am-36))))
	bH = -1
	bI = 5
	bJ = 1
	re = int32(*(*uint16)(unsafe.Add(a, uint32(am-24))))
	rf = int32(*(*uint16)(unsafe.Add(a, uint32(am-12))))
	rg = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	dr = int32(uint32(rd^bH)>>(uint(bI)%32))&bJ + hc + int32(uint32(re^bH)>>(uint(bI)%32))&bJ + int32(uint32(rf^bH)>>(uint(bI)%32))&bJ + int32(uint32(rg^bH)>>(uint(bI)%32))&bJ
	ds = hd + 4
	if z&32764 != ds {
		am = am + 48
		hc = dr
		hd = ds
		goto fw
	}
	if z&3 == 0 {
		bK = dr
		goto R
	}
	he = dr
	hf = ds
	goto b9
cb:
	hl = base.I32_extend16_s(bK)
	goto cc
P:
	rE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rF = Fn20354(m, b, 20, rE, 0, l2)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	rH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	rI = rH & 65407
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(rI)
	rJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20479(m, l0, rJ, l2)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	rM = rL&65407 | rt&128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(rM)
	rN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	rO = *(*int32)(unsafe.Add(a, uint32(b)))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(rO)+87)))
	if rP != 0 {
		goto fx
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hn = rQ + rF*20
fy:
	*(*int32)(unsafe.Add(a, uint32(hn)+8)) = rN
	f = l2
	goto b
b6:
	rv = *(*int32)(unsafe.Add(a, uint32(an)+16))
	rw = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	f = rv + rw
	goto b
fx:
	hn = 25702520
	goto fy
bW:
	ho = 0
	w = Fn20498(m, bM, dx, ho, ho)
	a = m.M
	rS = m.ExcPending
	if rS != 0 {
		goto a
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if rT != 0 {
		goto fz
	}
	hp = d + 136
	rV = m.G0
	L = rV - 32
	m.G0 = L
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dy == 176 {
		goto fA
	}
	hq = dy
fB:
	hr = hq & 255
	if hr != 177 {
		goto fC
	}
	hs = w
fD:
	rY = *(*int32)(unsafe.Add(a, uint32(hs)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(rY)))
	if bN != 1 {
		goto fE
	}
fF:
	rZ = Fn20643(m, l0, w, hp)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	bQ = rZ
x:
	m.G0 = L + 32
	if w == 0 {
		goto y
	}
	C = w
fG:
	dD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if dD&532480 != 0 {
		goto fH
	}
	si = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	dE = si
fI:
	if dE == 176 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bQ
	sj = 176
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(sj)
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = dD & -8193
y:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = ap
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = hC
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = hC
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = w
	sk = 54
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(sk)
	dF = w
	hD = d + 72
	goto bX
fz:
	if w == 0 {
		f = l2
		goto b
	}
	Fn19857(m, bM, w)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	f = l2
	goto b
fE:
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	if dy == 139 {
		goto fJ
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ht + bN
	dz = ht + 1
	if bN <= 0 {
		bQ = dz
		goto x
	}
	bO = dz
	hu = bN
	dA = 8
fK:
	r3 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(r3+dA)))
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if r4&128 != 0 {
		goto fL
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aL != 0 {
		dB = hv
		goto at
	}
	dC = hv
	bP = 0
fM:
	se = int32(*(*uint8)(unsafe.Add(a, uint32(dC)+87)))
	if se == 0 {
		goto fN
	}
fO:
	if bP == 0 {
		goto au
	}
	Fn19857(m, dC, bP)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
au:
	hx = 1
	hy = hu - hx
	if hy != 0 {
		bO = bO + hx
		hu = hy
		dA = dA + 16
		goto fK
	}
	bQ = dz
	goto x
fA:
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	hq = rW
	goto fB
fC:
	if hr != 139 {
		goto fF
	}
	rX = *(*int32)(unsafe.Add(a, uint32(w)+20))
	hs = rX
	goto fD
fJ:
	r1 = Fn20642(m, l0, w)
	a = m.M
	r2 = m.ExcPending
	if r2 != 0 {
		goto a
	}
	bQ = r1
	goto x
at:
	hw = 0
	sc = Fn20498(m, dB, aL, hw, hw)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
	dC = dB
	bP = sc
	goto fM
fL:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l0
	r5 = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+24)) = uint16(r5)
	if aL == 0 {
		goto fP
	}
	r6 = Fn20461(m, L+4, aL)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(L)+24)))
	if r8 == 0 {
		r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
		dB = r9
		goto at
	}
fP:
	sa = Fn20646(m, l0, aL, bO)
	a = m.M
	sb = m.ExcPending
	if sb != 0 {
		goto a
	}
	goto au
fN:
	Fn20479(m, l0, bP, bO)
	a = m.M
	sf = m.ExcPending
	if sf != 0 {
		goto a
	}
	goto fO
fH:
	if dD&524288 != 0 {
		goto fQ
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if hz != 114 {
		dE = hz
		goto fI
	}
	hA = C + 12
fR:
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	if hB != 0 {
		C = hB
		goto fG
	}
	goto y
fQ:
	sh = *(*int32)(unsafe.Add(a, uint32(C)+20))
	hA = sh + 8
	goto fR
bY:
	bR = dv + 24
	hF = 0
	hG = hD
fS:
	hH = *(*int32)(unsafe.Add(a, uint32(bR-16)))
	if dx == 0 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = hH
	dG = hG
fU:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hJ = hI - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = hJ
	Fn20554(m, l0, dG, hJ, 16)
	a = m.M
	sl = m.ExcPending
	if sl != 0 {
		goto a
	}
	sm = *(*int32)(unsafe.Add(a, uint32(bR)))
	Fn20479(m, l0, sm, l2)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	so = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if so <= dH {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH + 1
	sr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bS = sr + dH*20
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(bS)+16)) = hL
	*(*int32)(unsafe.Add(a, uint32(bS)+12)) = hL
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(bS))) = 9
fW:
	hM = 0
	hN = hM - hI
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	st = *(*int32)(unsafe.Add(a, uint32(bT)+68))
	if ss+st < hM {
		goto fX
	}
	sv = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	sw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(sv+hN<<2))) = sw
fY:
	hO = hF + 2
	if hO < hE {
		bR = bR + 32
		hF = hO
		hG = dG
		goto fS
	}
	goto bZ
fT:
	dG = hH
	goto fU
fV:
	hK = 0
	sp = Fn20060(m, b, 9, hK, bL, hK)
	a = m.M
	sq = m.ExcPending
	if sq != 0 {
		goto a
	}
	goto fW
fX:
	Fn20617(m, bT, b, hN)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	goto fY
b0:
	sx = *(*int32)(unsafe.Add(a, uint32(dv+8+hE<<4)))
	Fn20479(m, l0, sx, l2)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	goto b1
b2:
	Fn19857(m, bM, dF)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	goto b3
b4:
	hQ = 25702520
	goto b5
N:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hT == 2 {
		goto fZ
	}
	hV = hT
f0:
	if hV&255 == 4 {
		goto f1
	}
	sS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sT = Fn20643(m, l0, sS, d+136)
	a = m.M
	sU = m.ExcPending
	if sU != 0 {
		goto a
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if sV != 0 {
		goto f2
	}
	hW = 1
f3:
	sW = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	sX = Fn20354(m, b, 72, hW, sW, sT)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto a
	}
	f = l2
	goto b
fZ:
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if hU != 0 {
		goto f4
	}
	dI = l0
f5:
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(dI)+27)))
	sO = sN | 2
	*(*uint16)(unsafe.Add(a, uint32(dI)+27)) = uint16(sO)
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hV = sP
	goto f0
f4:
	dI = hU
	goto f5
f1:
	sQ = Fn20353(m, b, 72, 0, 4)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	f = l2
	goto b
f2:
	hW = 1811
	goto f3
bT:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if h1 != 0 {
		h3 = h1 - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(h3)
		s2 = *(*int32)(unsafe.Add(a, uint32(l0+h3&255<<2)+136))
		bU = s2
		goto m
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h2 = s1 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h2
	bU = h2
	goto m
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h4 - q
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h5 + q
	bU = h5
	goto m
bu:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if s6&1 == 0 {
		goto bw
	}
	ic = 24
	goto bx
by:
	O = k
	goto g
bz:
	O = k
	goto g
bA:
	O = k
	goto g
bB:
	O = k
	goto g
bD:
	O = k
	goto g
bE:
	O = k
	goto g
bF:
	tf = Fn27955(m, ih)
	a = m.M
	bW = tf&1073741823 + 41
	goto bG
bH:
	tg = Fn19876(m, ai, ir)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	u = tg
	goto bI
bJ:
	O = k
	goto g
bK:
	base.MemoryFill(m, u, int32(0), bW)
	goto bL
bM:
	tk = Fn27955(m, dR)
	a = m.M
	dS = tk&1073741823 + 1
	goto bN
bO:
	base.MemoryCopy(m, ii, dR, dS)
	goto bP
bQ:
	dU = 0
	if dL != 0 {
		goto f6
	}
	tp = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ij = tp
f7:
	tq = Fn20477(m, b, 87, dU, dU, dU, ij, -2)
	a = m.M
	tr = m.ExcPending
	if tr != 0 {
		goto a
	}
	ts = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ik = ts
	goto bR
f6:
	ij = dL
	goto f7
bS:
	if dV == 0 {
		i = l2
		goto c
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(dW) {
		i = l2
		goto c
	}
	tv = dW + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(tv)
	*(*int32)(unsafe.Add(a, uint32(l0+dW<<2)+136)) = dV
	i = l2
	goto c
a2:
	im = 0
	ty = Fn20060(m, b, 77, im, l2, im)
	a = m.M
	tz = m.ExcPending
	if tz != 0 {
		goto a
	}
	i = l2
	goto c
}
func Fn20706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Z, kK, d, e, c, f, kL, fj, h, kM, g, b, bj, fk, kN, fl int32
	var kO, fm, fn, c0, kP, fo, N, kQ, kR, bk, kS, fp, c1, aE, bl, fq int32
	var kT, fr, kU, fs, c2, ft, kV, fu, kW, al, fv, bm, fw, kX, fx, kY int32
	var fy, fz, c3, kZ, fA, c4, k0, k1, k2, fB, k3, fC, fD, c5, k4, fE int32
	var k5, k6, k7, aW, fF, k8, fG, fH, c6, k9, fI, fJ, bn, la, bV, fK int32
	var bW, lb, fL, bX, fM, bY, lc, fN, am, fO, ld, le, aX, c7, lf, fP int32
	var lg, c8, bo, c9, fQ, bZ, lh, fR, da, li, fS, lj, lk, ll, lm, fT int32
	var fU, fV, b0, ln, fW, fX, b1, lo, b2, fY, aY, lp, fZ, db, lq, f0 int32
	var dc, lr, dd, de, bp, ls, f1, lt, f2, b3, lu, b4, f3, b5, f4, an int32
	var lv, df, lw, dg, aZ, dh, lx, f5, f6, ly, lz, E, lA, di, lB, lC int32
	var dj, b6, lD, lE, lF, lG, lH, bq, f7, lI, lJ, lK, lL, aF, aG, f8 int32
	var lM, f9, ga, lN, V, H, a0, a1, gb, ao, dk, gc, gd, b7, lO, br int32
	var b8, ge, gf, gg, gh, gi, gj, dl, gk, b9, gl, gm, lP, ap, gn, a2 int32
	var gp, ca, T, aa, gq, gr, cb, gs, lQ, dm, lR, lS, dn, lT, bs, F int32
	var lU, do, lV, lW, ab, dp, dq, dr, lX, gt, lY, gu, ds, gv, gw, lZ int32
	var l3, z, l4, cc, l5, gx, dt, gy, du, l6, l7, l8, l9, ma, mb, mc int32
	var md, me, mf, mg, mh, mi, mj, mk, ml, gz, mm, dv, mn, mo, dw, mp int32
	var gA, mq, mr, ms, dx, gB, mt, mu, mv, mw, aH, bt, mx, gC, gD, my int32
	var mz, mA, gE, mB, gF, gG, mC, cd, mD, mE, mF, mG, mH, mI, gH, gI int32
	var gJ, dy, mJ, I, J, mK, W, mL, ce, bu, mM, gK, gL, gM, mN, mO int32
	var gN, gO, gP, mP, mQ, gQ, bv, mR, mS, gR, mT, mU, gS, mV, mW, gT int32
	var gU, gV, dz, mX, mY, mZ, gW, gX, m0, m1, gY, gZ, g0, m2, m3, g1 int32
	var bw, m4, m5, g2, m6, m7, g3, m8, m9, g4, g5, g6, cf, na, nb, nc int32
	var nd, cg, ne, U, dA, P, a3, i, nf, ng, nh, ni, nj, nk, dB, nl int32
	var nm, dC, nn, no, np, nq, nr, ns, nt, g7, nu, nv, nw, ch, nx, ny int32
	var nz, nA, nB, dD, nC, nD, nE, dE, nF, nG, nH, nI, ci, k, bx, nJ int32
	var nK, g8, nL, g9, dF, nM, ha, hb, nN, hc, nO, dG, nP, dH, Q, hd int32
	var nQ, nR, nS, nT, dI, nU, dJ, nV, nW, he, nX, hf, hg, hh, hi, dK int32
	var hj, nY, hk, nZ, n0, hl, hm, dL, hn, n1, ho, hp, n2, L, n3, n4 int32
	var hq, n5, hr, cj, n6, n7, n8, hs, dM, n9, ht, hu, oa, hv, ob, by int32
	var hw, oc, ck, od, hx, oe, hy, dN, hz, of, hA, hB, og, oh, oi, oj int32
	var aI, aJ, ok, hC, ol, hD, cl, dO, bz, aK, om, hE, on, hF, cm, oo int32
	var op, hG, hH, a4, hI, cn, oq, dP, or, os, ot, ou, ov, ow, ox, oy int32
	var oz, oA, oB, oC, hJ, dQ, oD, hK, hL, dR, hM, oE, oF, oG, oH, oI int32
	var hN, dS, hO, dT, hP, oJ, aq, co, oK, oL, bA, oM, hQ, dU, hR, oN int32
	var hS, hT, oO, oP, hU, ac, hV, oQ, hW, oR, oS, dV, oT, hX, oU, oV int32
	var oW, oX, hY, oY, A, oZ, cp, o0, hZ, dW, h0, dX, o1, o2, o3, o4 int32
	var o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, pf, pg, h1, ph, dY, pi int32
	var pj, cq, pk, pl, B, pm, cr, pn, h2, dZ, h3, d0, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, h4, pE, d1, pF int32
	var pG, d2, h5, h6, pH, pI, h7, a5, d3, h8, h9, pJ, ia, bB, ad, ib int32
	var ic, pK, pL, id, ie, pM, pN, cs, ig, pO, pP, pQ, d4, pR, pS, pT int32
	var pU, d5, d6, pV, pW, ct, cu, ih, ii, ij, ik, pX, pY, bC, ar, pZ int32
	var y, p0, il, p1, p2, d7, p3, im, in, d8, p4, io, p5, p6, ip, p7 int32
	var p8, iq, p9, qa, ir, is, it, d9, qb, qc, qd, qe, qf, qg, as, ae int32
	var af, at, au, av, aw, ax, ay, qh, bD, qi, qj, iu, qk, ql, R, qm int32
	var qn, qo, qp, qq, iv, qr, qs, iw, ix, qt, bE, qu, qv, iy, iz, aL int32
	var qw, qx, qy, qz, qA, iA, qB, qC, bF, ea, qD, qE, qF, qG, iB, iC int32
	var cv, eb, iD, iE, qH, qI, qJ, qK, iF, iG, iH, iI, qL, ec, qM, iJ int32
	var cw, ed, iK, ee, bG, qN, qO, ef, iL, eg, eh, qP, ei, iM, qQ, qR int32
	var iN, qS, qT, bH, qU, qV, iO, qW, qX, iP, qY, iQ, qZ, q0, iR, q1 int32
	var q2, bI, q3, q4, iS, q5, q6, iT, q7, q8, q9, ej, bJ, ra, iU, iV int32
	var iW, rb, rc, iX, iY, iZ, i0, i1, i2, rd, re, rf, ek, rg, i3, rh int32
	var el, bK, i4, cx, ri, i5, em, rj, i6, rk, rl, i7, rm, rn, ro, en int32
	var rp, i8, eo, rq, rr, rs, rt, X, i9, ru, ja, jb, a6, ag, rv, rw int32
	var rx, ry, rz, rA, rB, jc, a7, rC, rD, jd, rE, rF, rG, rH, C, rI int32
	var cy, rJ, je, ep, jf, eq, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT int32
	var rU, rV, rW, rX, rY, rZ, jg, r0, er, r1, r2, cz, r3, D, r4, cA int32
	var r5, jh, es, ji, et, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg int32
	var sh, si, sj, sk, sl, jj, sm, eu, sn, so, cB, sp, sq, jk, sr, ss int32
	var st, jl, jm, su, sv, sw, jn, sx, sy, ev, ew, cC, ex, sz, sA, jo int32
	var aM, jp, sB, sC, a8, O, ey, ez, cD, sD, cE, sE, sF, sG, jq, sH int32
	var eA, sI, sJ, jr, eB, sK, cF, sL, js, sM, eC, sN, sO, jt, sP, ju int32
	var jv, sQ, cG, jw, jx, jy, sR, jz, aN, eD, sS, sT, jA, jB, sU, eE int32
	var eF, jC, sV, sW, sX, sY, n, o, p, q, l, r, s, t, u, v int32
	var sZ, cH, K, az, aO, eG, x, aP, ah, aQ, cI, cJ, bL, jD, s0, jE int32
	var jF, s1, jG, s2, bM, bN, jH, s3, jI, jJ, s4, jK, s5, s6, s7, s8 int32
	var s9, cK, ta, tb, tc, td, te, tf, tg, bO, th, ti, jL, tj, tk, tl int32
	var tm, tn, jM, to, eH, tp, tq, tr, ts, jN, tt, tu, cL, tv, tw, tx int32
	var ty, tz, tA, eI, cM, cN, tB, jO, jP, tC, jQ, tD, tE, jR, jS, tF int32
	var jT, tG, tH, jU, jV, eJ, tI, tJ, jW, tK, jX, tL, tM, jY, a9, tN int32
	var eK, tO, tP, tQ, cO, cP, eL, jZ, tR, tS, cQ, eM, j0, tT, tU, cR int32
	var eN, j1, tV, tW, cS, eO, j2, tX, tY, cT, j3, tZ, j4, bP, bQ, t0 int32
	var t1, t2, cU, t3, t4, t5, cV, eP, eQ, j5, j6, eR, t6, j7, t7, j8 int32
	var eS, t8, j9, t9, ka, ua, kb, ub, uc, eT, eU, eV, eW, kc, eX, eY int32
	var ai, eZ, aj, e0, kd, ud, ke, ue, kf, e1, kg, uf, kh, ki, ug, kj int32
	var uh, kk, e2, kl, ui, km, kn, uj, uk, aR, ul, G, um, un, uo, up int32
	var uq, e3, ur, ko, us, ut, uu, uv, uw, ux, uy, uz, uA, kp, kq, uB int32
	var ba, uC, uD, kr, ks, bb, uE, uF, uG, uH, uI, kt, uJ, ku, aS int32
	var ak, e4, uK, Y, uL, kv, kw, e5, uM, aT, kx, bR, e6, uN, aA, e7 int64
	var uO, S, ky, e8, bc, bS, j, uP, uQ, uR, bd, kz, kA, kB, kC, kD int64
	var kE, e9, be, kF, fa, bT, kG, fb, cW, fc, kH, fd, kI, fe, cX, ff int64
	var aU, aB, bU, bf, kJ, fg, cY, bg, aC, bh, uS, uT, uU, w, cZ, fh int64
	var uV, aD, fi, uW, aV, bi, uX, uY int64
	_, _, _ = lF, mD, nD
	Z = 0
	ak = 0
	kK = m.G0
	d = kK - 32
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if kL != 0 {
		aS = d
		goto k
	}
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+496)) = fj
	h = e + 496
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = kM + l2*48
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bj == fj {
		Y = 0
		goto l
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if kN != 168 {
		goto aa
	}
	if fk&32 != 0 {
		goto aa
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bj)+28))
	kO = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if fl == kO {
		Y = 1
		goto l
	}
	fm = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if fm < 2 {
		Y = 0
		goto l
	}
	fn = fm - 1
	c0 = e + 508
	e4 = 1
bk:
	kP = *(*int32)(unsafe.Add(a, uint32(c0)))
	if fl == kP {
		Y = int64(1) << (uint(e4) % 64)
		goto l
	}
	fo = fn - 1
	if fo != 0 {
		fn = fo
		c0 = c0 + 4
		e4 = e4 + 1
		goto bk
	}
	Y = 0
l:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N == 50 {
		goto bl
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bm == 0 {
		aA = 0
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if kX != 168 {
		goto ab
	}
	if fw&32 != 0 {
		goto ab
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if fx == kY {
		aA = 1
		goto m
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if fy < 2 {
		aA = 0
		goto m
	}
	fz = fy - 1
	c3 = e + 508
	e6 = 1
bm:
	kZ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fx == kZ {
		aA = int64(1) << (uint(e6) % 64)
		goto m
	}
	fA = fz - 1
	if fA != 0 {
		fz = fA
		c3 = c3 + 4
		e6 = e6 + 1
		goto bm
	}
	aA = 0
m:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = aA
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k0 == 0 {
		goto ac
	}
	if c4&266240 != 0 {
		goto ac
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k1 == 0 {
		goto bn
	}
ac:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k2 != 168 {
		goto ad
	}
	if c4&32 != 0 {
		goto ad
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k3 = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if fB == k3 {
		goto bo
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if fC < 2 {
		S = ak
		goto i
	}
	fD = fC - 1
	c5 = e + 508
	e7 = 1
bp:
	k4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if fB == k4 {
		goto bq
	}
	fE = fD - 1
	if fE != 0 {
		fD = fE
		c5 = c5 + 4
		e7 = e7 + 1
		goto bp
	}
	S = ak
i:
	k5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if k5 != 0 {
		goto br
	}
bs:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aW&3 == 0 {
		bn = aW
		bS = S
		j = ak
		goto F
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k8 = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if fF == k8 {
		bc = 1
		goto G
	}
	ky = 0
	fG = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if fG < 2 {
		bc = ky
		goto G
	}
	fH = fG - 1
	c6 = e + 508
	e8 = 1
bt:
	k9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fF == k9 {
		goto bu
	}
	fI = fH - 1
	if fI != 0 {
		fH = fI
		c6 = c6 + 4
		e8 = e8 + 1
		goto bt
	}
	bc = ky
G:
	if aW&1 != 0 {
		goto bv
	}
	if uint64(int64(uint64(S)>>1)) < uint64(bc) {
		bn = aW
		bS = S
		j = ak
		goto F
	}
	fJ = aW & -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fJ
	bn = fJ
	bS = S
	j = ak
F:
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = -1
	la = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(la)
	if 58 < uint32(N) {
		goto ae
	}
	if 53 < uint32(N) {
		goto af
	}
	if N == 45 {
		goto af
	}
	if N&62 != 50 {
		goto ae
	}
af:
	bV = 0
	fK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if fK == bV {
		bX = bV
		goto ag
	}
	bW = fK
bw:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+5)))
	if lb&32 == 0 {
		bX = bW
		goto ag
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if fL != 0 {
		bW = fL
		goto bw
	}
	bX = 0
ag:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if fM == 0 {
		am = bV
		goto ah
	}
	bY = fM
bx:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+5)))
	if lc&32 == 0 {
		goto by
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if fN != 0 {
		bY = fN
		goto bx
	}
	am = bV
ah:
	uP = *(*int64)(unsafe.Add(a, uint32(g)+32))
	fO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if 0 < fO {
		goto bz
	}
	aX = bX
bA:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if c7 != 177 {
		goto bB
	}
	if uint32(N) < 55 {
		c8 = c7
		bo = aX
		goto ai
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	c8 = lg
	bo = fP
ai:
	if uP&Y == 0 {
		goto bC
	}
	c9 = 2048
bD:
	if c8&255 != 168 {
		goto bE
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bo)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = fU
	fV = int32(*(*int16)(unsafe.Add(a, uint32(bo)+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fV
	iY = fV
	iZ = fU
bF:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = iY
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = iZ
	if 54 <= uint32(N) {
		goto bG
	}
	if N == 51 {
		goto bH
	}
	i0 = 128
bI:
	if N == 50 {
		goto bJ
	}
	i1 = i0
bK:
	i2 = i1
bL:
	rd = i2 & c9
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(rd)
H:
	if N == 45 {
		goto bM
	}
bN:
	if am == 0 {
		goto u
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ek != 177 {
		goto bO
	}
	if uint32(N) < 55 {
		el = ek
		bK = am
		goto aj
	}
	rg = *(*int32)(unsafe.Add(a, uint32(am)+20))
	i3 = *(*int32)(unsafe.Add(a, uint32(rg)+8))
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	el = rh
	bK = i3
aj:
	if el&255 != 168 {
		goto bP
	}
	rm = *(*int32)(unsafe.Add(a, uint32(bK)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = rm
	rn = int32(*(*int16)(unsafe.Add(a, uint32(bK)+32)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = rn
bQ:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if ro&32 != 0 {
		goto u
	}
	en = 0
	rp = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if rp < en {
		goto bR
	}
	if b != 0 {
		goto bS
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if rt != 0 {
		aS = d
		goto k
	}
	X = 0
bT:
	i9 = Fn20705(m, l1, X, 3)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	if i9 == 0 {
		aS = d
		goto k
	}
	ja = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	jb = 48
	a6 = ja + i9*jb
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = l2
	ag = ja + l2*jb
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+8)))
	*(*uint16)(unsafe.Add(a, uint32(a6)+8)) = uint16(rv)
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+14)))
	rx = rw + 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+14)) = uint8(rx)
	if N == 45 {
		goto bU
	}
bV:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+10)))
	rB = rA | 8
	*(*uint16)(unsafe.Add(a, uint32(ag)+10)) = uint16(rB)
	jc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = 0
	rC = *(*int32)(unsafe.Add(a, uint32(c)))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC)+80)))
	if rD&128 != 0 {
		aM = a7
		goto n
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch jd - 45 {
	case 0, 9:
		goto bW
	default:
		aM = a7
	}
n:
	if aM == 0 {
		a8 = a6
		O = X
		ey = ag
		ez = en
		goto ak
	}
	jp = 2048
	sB = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+12)))
	sC = sB | jp
	*(*uint16)(unsafe.Add(a, uint32(ag)+12)) = uint16(sC)
	a8 = a6
	O = X
	ey = ag
	ez = jp
ak:
	cD = *(*int32)(unsafe.Add(a, uint32(O)+12))
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if sD == 177 {
		goto al
	}
	cE = *(*int32)(unsafe.Add(a, uint32(O)+16))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	if sE == 177 {
		goto al
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(cD)+5)))
	if sF&2 != 0 {
		goto bX
	}
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+5)))
	if sG&2 != 0 {
		eA = cE
		goto am
	}
	jq = Fn20086(m, c, cD)
	a = m.M
	sH = m.ExcPending
	if sH != 0 {
		goto a
	}
	if jq != 0 {
		jr = jq
		goto bY
	}
	eA = cE
am:
	sI = Fn20086(m, c, eA)
	a = m.M
	sJ = m.ExcPending
	if sJ != 0 {
		goto a
	}
	jr = sI
bY:
	eB = *(*int32)(unsafe.Add(a, uint32(O)+16))
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+5)))
	if sK&2 != 0 {
		goto bZ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if cF != 0 {
		goto b0
	}
b1:
	js = Fn20086(m, c, eB)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	if js != 0 {
		jt = js
		goto b2
	}
	eC = cF
an:
	sN = Fn20086(m, c, eC)
	a = m.M
	sO = m.ExcPending
	if sO != 0 {
		goto a
	}
	jt = sN
b2:
	if jt == jr {
		goto b3
	}
al:
	sP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = sP ^ 1024
b3:
	uT = *(*int64)(unsafe.Add(a, uint32(O)+12))
	*(*int64)(unsafe.Add(a, uint32(O)+12)) = base.I64_rotl(uT, int64(32))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 55 <= uint32(ju) {
		goto b4
	}
b5:
	uU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(a8)+20)) = uU
	*(*int64)(unsafe.Add(a, uint32(a8)+40)) = bS
	*(*int64)(unsafe.Add(a, uint32(a8)+32)) = Y | j
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 54 <= uint32(cG) {
		goto b6
	}
	if cG == 51 {
		goto b7
	}
	jw = 128
b8:
	if cG == 50 {
		goto b9
	}
	jx = jw
ca:
	jy = jx
cb:
	sR = (jy + ez) & c9
	*(*uint16)(unsafe.Add(a, uint32(a8)+12)) = uint16(sR)
	n = l0
	o = l1
	p = l2
	q = ey
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
b:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cH = n
	K = o
	az = p
	aO = sZ
	eG = q
	x = l
	aP = r
	ah = s
	aQ = t
	cI = u
	cJ = v
	cZ = w
ao:
	switch aO&255 - 45 {
	case 0, 9:
		goto cc
	default:
	case 5:
		goto ap
	}
f:
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if tM != 44 {
		goto d
	}
	jY = aO & 255
	if jY == 172 {
		goto cd
	}
	if 53 < uint32(jY) {
		goto d
	}
	j4 = aO&255 - 46
	if 7 < uint32(j4) {
		goto d
	}
	if int32(1)<<(uint(j4)%32)&193 == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	t0 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if t0 == 168 {
		goto ce
	}
	cU = 0
cf:
	if bP == 0 {
		goto cg
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if t3 != 168 {
		goto aq
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint32(t4)+43)))
	if t5 != 1 {
		goto aq
	}
	cV = cU + 1
	eP = bP
	eQ = bQ
ar:
	if cV == 0 {
		goto d
	}
	j5 = aO - 46
	if uint32(j5&255) < 8 {
		goto ch
	}
	j6 = 0
ci:
	eT = cV
	eU = eP
	eV = eQ
	eW = j6
as:
	kc = aP + 508
	eY = eT
	eZ = eU
	e0 = eV
	eX = eY
	ai = eZ
	aj = e0
cj:
	if aj == 0 {
		aD = 0
		goto o
	}
	kd = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ud != 168 {
		goto at
	}
	if kd&32 != 0 {
		goto at
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aj)+28))
	ue = *(*int32)(unsafe.Add(a, uint32(aP)+504))
	if ke == ue {
		aD = 1
		goto o
	}
	kf = *(*int32)(unsafe.Add(a, uint32(aP)+500))
	if kf < 2 {
		aD = 0
		goto o
	}
	e1 = kc
	kg = kf - 1
	fh = 1
ck:
	uf = *(*int32)(unsafe.Add(a, uint32(e1)))
	if ke == uf {
		aD = int64(1) << (uint(fh) % 64)
		goto o
	}
	kh = kg - 1
	if kh != 0 {
		e1 = e1 + 4
		kg = kh
		fh = fh + 1
		goto ck
	}
	aD = 0
o:
	if ai == 0 {
		aV = 0
		goto p
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if ug != 168 {
		goto au
	}
	if ki&32 != 0 {
		goto au
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	uh = *(*int32)(unsafe.Add(a, uint32(aP)+504))
	if kj == uh {
		aV = 1
		goto p
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aP)+500))
	if kk < 2 {
		aV = 0
		goto p
	}
	e2 = kc
	kl = kk - 1
	fi = 1
cl:
	ui = *(*int32)(unsafe.Add(a, uint32(e2)))
	if kj == ui {
		aV = int64(1) << (uint(fi) % 64)
		goto p
	}
	km = kl - 1
	if km != 0 {
		e2 = e2 + 4
		kl = km
		fi = fi + 1
		goto cl
	}
	aV = 0
p:
	if aD&aV == 0 {
		goto cm
	}
cn:
	kt = 1
	if kt < eX {
		eY = eX - kt
		eZ = aj
		e0 = ai
		eX = eY
		ai = eZ
		aj = e0
		goto cj
	}
d:
	uJ = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ku = uJ + az*48
	uY = *(*int64)(unsafe.Add(a, uint32(ku)+32))
	*(*int64)(unsafe.Add(a, uint32(ku)+32)) = uY | cZ
	aS = aQ
k:
	m.G0 = aS + 32
	return
aa:
	if fk&8454144 != 0 {
		Y = 0
		goto l
	}
	uK = Fn20737(m, h, bj)
	a = m.M
	Y = uK
	goto l
bl:
	kQ = Fn20655(m, c, b)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	if kQ != 0 {
		aS = d
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if kS&16 != 0 {
		goto co
	}
	if bk == 0 {
		bR = ak
		goto I
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bk)))
	if fp <= 0 {
		bR = ak
		goto I
	}
	c1 = 0
	aE = fp
	kv = ak
cp:
	bl = *(*int32)(unsafe.Add(a, uint32(bk+8+c1<<4)))
	if bl == 0 {
		goto cq
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if kT != 168 {
		goto av
	}
	if fq&32 != 0 {
		goto av
	}
	kw = 1
	fr = *(*int32)(unsafe.Add(a, uint32(bl)+28))
	kU = *(*int32)(unsafe.Add(a, uint32(e)+504))
	if fr == kU {
		al = aE
		aT = kw
		goto q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(e)+500))
	if fs < 2 {
		goto cr
	}
	c2 = e + 508
	ft = fs - 1
	e5 = kw
cs:
	kV = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fr == kV {
		goto ct
	}
	fu = ft - 1
	if fu != 0 {
		c2 = c2 + 4
		ft = fu
		e5 = e5 + 1
		goto cs
	}
	al = aE
	aT = 0
q:
	kx = aT | kv
	fv = c1 + 1
	if fv < al {
		c1 = fv
		aE = al
		kv = kx
		goto cp
	}
	bR = kx
I:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bR
	S = bR | Y
	goto i
a:
	return
co:
	uL = Fn20751(m, h, bk)
	a = m.M
	bR = uL
	goto I
cq:
	al = aE
	aT = 0
	goto q
av:
	if fq&8454144 != 0 {
		al = aE
		aT = 0
		goto q
	}
	uM = Fn20737(m, h, bl)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(bk)))
	al = kW
	aT = uM
	goto q
cr:
	al = aE
	aT = 0
	goto q
ct:
	al = aE
	aT = int64(1) << (uint(e5) % 64)
	goto q
ab:
	if fw&8454144 != 0 {
		aA = 0
		goto m
	}
	uN = Fn20737(m, h, bm)
	a = m.M
	aA = uN
	goto m
bn:
	S = aA | Y
	goto i
ad:
	if c4&8454144 != 0 {
		S = ak
		goto i
	}
	uO = Fn20737(m, h, b)
	a = m.M
	S = uO
	goto i
bo:
	S = 1
	goto i
bq:
	S = int64(1) << (uint(e7) % 64)
	goto i
br:
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	k7 = k6 | 4096
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(k7)
	goto bs
bu:
	bc = int64(1) << (uint(e8) % 64)
	goto G
bv:
	bn = aW
	bS = S | bc
	j = bc - 1
	goto F
ae:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch b0 - 43 {
	case 0:
		goto cu
	case 1, 2, 3, 4, 5, 7, 8:
		cH = l0
		K = l1
		az = l2
		aO = b0
		eG = g
		x = b
		aP = e
		ah = c
		aQ = d
		cI = f
		cJ = h
		cZ = j
		goto ao
	case 6:
		goto cv
	case 9:
		goto cw
	default:
	}
	if b0 != 172 {
		cH = l0
		K = l1
		az = l2
		aO = b0
		eG = g
		x = b
		aP = e
		ah = c
		aQ = d
		cI = f
		cJ = h
		cZ = j
		goto ao
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ln != 44 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	fW = d + 20
	fX = 16
	b1 = 0
	lo = m.G0
	b2 = lo - fX
	m.G0 = b2
	fY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if fY == b1 {
		W = b1
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	db = Fn20098(m, aY, lp, fZ, 1, 0)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	if db == 0 {
		W = b1
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if f0&4 == 0 {
		W = b1
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+8))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+2)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+1)))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if 3 <= fZ {
		goto cx
	}
	b4 = Z
cy:
	*(*int32)(unsafe.Add(a, uint32(d+fX))) = int32(uint32(f0^-1)>>3) & 1
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(f3)+24))
	f4 = f3 + 8
cz:
	an = *(*int32)(unsafe.Add(a, uint32(f4)))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(an)+5)))
	if lv&32 != 0 {
		f4 = an + 12
		goto cz
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if df == 157 {
		goto cA
	}
	if df != 118 {
		I = 0
		J = Z
		goto c
	}
	lN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	V = lN
	H = Z
cB:
	a0 = 0
	if V == a0 {
		I = a0
		J = H
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a1 == 0 {
		I = a0
		J = H
		goto c
	}
	if a1 == de&255 {
		I = a0
		J = H
		goto c
	}
	if a1 == dd {
		I = a0
		J = H
		goto c
	}
	gb = lr & 255
	if a1 == gb {
		I = a0
		J = H
		goto c
	}
	ao = 0
	dk = a1
	gc = V
cC:
	gd = ao + 1
	b7 = dk & 255
	if b7 != b4 {
		goto aw
	}
	lO = int32(*(*int8)(unsafe.Add(a, uint32(gd+V))))
	if lO <= 0 {
		goto aw
	}
	ap = ao + 2
ax:
	gn = ap + V
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	gp = de & 255
	ca = base.B2i32(a2 == gp)
	if a2 == 0 {
		goto cD
	}
	if a2 == gp {
		goto cE
	}
	if a2 == dd {
		goto cF
	}
	if a2 != gb {
		ao = ap
		dk = a2
		gc = gn
		goto cC
	}
	T = ap
	aa = ca
g:
	gq = 1
	if gq < T {
		goto cG
	}
	gr = 0
	if T != 1 {
		I = gr
		J = H
		goto c
	}
	if a1 == b4 {
		I = gr
		J = H
		goto c
	}
	cb = gq
cH:
	gs = V + cb
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(gs-1))))
	if lQ == 255 {
		goto cI
	}
	dm = 0
	if aa == dm {
		dn = dm
		goto ay
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(gs+1))))
	if lR != 0 {
		dn = dm
		goto ay
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+84)))
	dn = base.B2i32(lS != 2)
ay:
	*(*int32)(unsafe.Add(a, uint32(fW))) = dn
	lT = Fn27955(m, V)
	a = m.M
	bs = lT & 1073741823
	F = Fn19876(m, aY, base.I64_extend_i32_u(bs+53))
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	if F == 0 {
		goto v
	}
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = bd
	*(*int64)(unsafe.Add(a, uint32(F))) = bd
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bd
	do = 0
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = do
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = bd
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bd
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = bd
	lV = 65535
	*(*uint16)(unsafe.Add(a, uint32(F)+34)) = uint16(lV)
	lW = 118
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(lW)
	ab = F + 52
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ab
	if bs == do {
		goto az
	}
	if bs == 0 {
		goto az
	}
	base.MemoryCopy(m, ab, V, bs)
az:
	dp = 0
	*(*uint8)(unsafe.Add(a, uint32(bs+ab))) = uint8(dp)
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+cb))) = uint8(dp)
	dq = dp
	dr = do
cJ:
	lX = int32(*(*int8)(unsafe.Add(a, uint32(dq+ab))))
	gt = dq + base.B2i32(lX == b4)
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(ab+gt))))
	*(*uint8)(unsafe.Add(a, uint32(F+dr+52))) = uint8(lY)
	gu = 1
	ds = dr + gu
	gv = gt + gu
	if gv < cb {
		dq = gv
		dr = ds
		goto cJ
	}
	gw = F + ds
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(gw+52))) = uint8(lZ)
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if l3 != 168 {
		goto aA
	}
	z = b5
y:
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	cc = l4
cK:
	switch cc - 139 {
	case 0:
		goto cL
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto J
	case 29:
		goto cM
	case 31:
		goto cN
	case 33:
		goto cO
	case 38:
		goto aB
	case 39:
		goto cP
	default:
	}
	if cc == 36 {
		goto cQ
	}
J:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(z)+5)))
	if mk&1056 != 0 {
		goto cR
	}
	if cc == 176 {
		goto cS
	}
cT:
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	dv = mm
aC:
	dw = base.I32_extend8_s(dv)
aD:
	if dw != 66 {
		goto aA
	}
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+7)))
	if mp&3 != 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	if gA == 0 {
		goto v
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+43)))
	if mq != 1 {
		goto v
	}
aA:
	mr = Fn20121(m, ab, b2+8)
	a = m.M
	if 0 < mr {
		goto aE
	}
	if ds == 1 {
		goto cU
	}
cV:
	dx = gw + 51
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	mt = gB + 1
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(mt)
	mu = Fn20121(m, ab, b2+8)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(gB)
	if mu <= 0 {
		goto v
	}
aE:
	Fn19857(m, aY, F)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	Fn19980(m, H)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	W = 0
e:
	m.G0 = b2 + 16
	if W == 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(mL)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if bu != 0 {
		goto cW
	}
	bF = 0
cX:
	ea = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ea == 0 {
		goto K
	}
	qD = *(*int32)(unsafe.Add(a, uint32(c)))
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(qD)+87)))
	if qE != 0 {
		goto K
	}
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	qG = qF | 1024
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(qG)
	iB = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(iB))))
	if iC == 0 {
		goto K
	}
	cv = 0
	eb = iC
	iD = iB
cY:
	iE = eb & 255
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[12]))))
	qI = eb & (qH ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(iD))) = uint8(qI)
	qJ = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(iE)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(qJ+cv))) = uint8(qK)
	iF = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	iG = 1
	iH = cv + iG
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(cv+iF+iG))))
	if iI != 0 {
		cv = iH
		eb = iI
		iD = iF + iH
		goto cY
	}
K:
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if qL == 0 {
		goto cZ
	}
c0:
	if ea != 0 {
		goto c1
	}
	ei = 23765584
c2:
	if ce != 0 {
		goto c3
	}
	iN = 0
c4:
	qS = Fn20690(m, c, iN, ei)
	a = m.M
	qT = m.ExcPending
	if qT != 0 {
		goto a
	}
	bH = Fn20420(m, c, 58, qS, bu)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if bH == 0 {
		goto aF
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iO = qV & 3
	if iO == 0 {
		goto aF
	}
	qW = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = qW | iO
	qX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bH)+36)) = qX
aF:
	iP = Fn20705(m, l1, bH, 259)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto a
	}
	if ce != 0 {
		goto c5
	}
	iR = 0
c6:
	q1 = Fn20690(m, c, iR, ei)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto a
	}
	bI = Fn20420(m, c, 57, q1, bF)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	if bI == 0 {
		goto aG
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iS = q4 & 3
	if iS == 0 {
		goto aG
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = q5 | iS
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bI)+36)) = q6
aG:
	iT = Fn20705(m, l1, bI, 259)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	Fn20706(m, l0, l1, iP)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
	Fn20706(m, l0, l1, iT)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bJ = ej + l2*48
	ra = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ra == 0 {
		n = l0
		o = l1
		p = l2
		q = bJ
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	iU = 48
	iV = ej + iP*iU
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(bJ)+8)))
	*(*uint16)(unsafe.Add(a, uint32(iV)+8)) = uint16(iW)
	*(*int32)(unsafe.Add(a, uint32(iV)+16)) = l2
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+14)))
	rc = rb + 2
	*(*uint8)(unsafe.Add(a, uint32(bJ)+14)) = uint8(rc)
	iX = ej + iT*iU
	*(*uint16)(unsafe.Add(a, uint32(iX)+8)) = uint16(iW)
	*(*int32)(unsafe.Add(a, uint32(iX)+16)) = l2
	n = l0
	o = l1
	p = l2
	q = bJ
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
	goto b
by:
	am = bY
	goto ah
bz:
	ld = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	le = *(*int32)(unsafe.Add(a, uint32(ld+fO<<4-8)))
	aX = le
	goto bA
bB:
	c8 = c7
	bo = aX
	goto ai
bC:
	c9 = 16383
	goto bD
bE:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fQ <= 0 {
		goto H
	}
	bZ = 0
c7:
	lh = *(*int32)(unsafe.Add(a, uint32(l0+bZ*48)+16))
	fR = *(*int32)(unsafe.Add(a, uint32(lh)+8))
	if fR == 0 {
		goto aH
	}
	da = fR
c8:
	li = *(*int32)(unsafe.Add(a, uint32(da)+40))
	if li == 0 {
		goto c9
	}
	lj = Fn20752(m, l0, d+8, bo, bZ)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if lj == 0 {
		goto H
	}
	ll = *(*int32)(unsafe.Add(a, uint32(d)+12))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iY = ll
	iZ = lm
	goto bF
aH:
	fT = bZ + 1
	if fT != fQ {
		bZ = fT
		goto c7
	}
	goto H
c9:
	fS = *(*int32)(unsafe.Add(a, uint32(da)+20))
	if fS != 0 {
		da = fS
		goto c8
	}
	goto aH
cW:
	iA = 0
	qB = Fn20498(m, f, bu, iA, iA)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	bF = qB
	goto cX
cw:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	qi = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if qi != 168 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	qj = int32(*(*int16)(unsafe.Add(a, uint32(bD)+32)))
	if qj < 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	if bn&1 != 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	iu = 0
	qk = Fn20498(m, f, bD, iu, iu)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	R = Fn19876(m, f, 52)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if R != 0 {
		goto da
	}
db:
	qp = Fn20420(m, c, 55, qk, R)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	iv = Fn20705(m, l1, qp, 131)
	a = m.M
	qr = m.ExcPending
	if qr != 0 {
		goto a
	}
	if iv == 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	qs = *(*int32)(unsafe.Add(a, uint32(bD)+28))
	iw = 48
	ix = iv * iw
	qt = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bE = ix + qt
	qu = int32(*(*int16)(unsafe.Add(a, uint32(bD)+32)))
	*(*int32)(unsafe.Add(a, uint32(bE)+24)) = qu
	*(*int64)(unsafe.Add(a, uint32(bE)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(bE)+20)) = qs
	qv = 4
	*(*uint16)(unsafe.Add(a, uint32(bE)+12)) = uint16(qv)
	iy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	iz = iy + ix
	*(*int32)(unsafe.Add(a, uint32(iz)+16)) = l2
	aL = iy + l2*iw
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+8)))
	*(*uint16)(unsafe.Add(a, uint32(iz)+8)) = uint16(qw)
	uS = *(*int64)(unsafe.Add(a, uint32(aL)+40))
	*(*int64)(unsafe.Add(a, uint32(bE)+40)) = uS
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+14)))
	qy = qx + 1
	*(*uint8)(unsafe.Add(a, uint32(aL)+14)) = uint8(qy)
	qz = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+10)))
	qA = qz | 8
	*(*uint16)(unsafe.Add(a, uint32(aL)+10)) = uint16(qA)
	n = l0
	o = l1
	p = l2
	q = aL
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
	goto b
cu:
	if bn&512 != 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	nd = m.G0
	cg = nd - 16
	m.G0 = cg
	ne = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	U = ne + l2*48
	dA = *(*int32)(unsafe.Add(a, uint32(U)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(P)))
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	if i != 0 {
		goto dc
	}
	ns = *(*int32)(unsafe.Add(a, _consts[14]))
	if ns != 0 {
		goto dd
	}
	nG = *(*int32)(unsafe.Add(a, _consts[15]))
	nH = m.T0[nG].(func(*base.Module, int32) int32)(m, 424)
	a = m.M
	nI = m.ExcPending
	if nI != 0 {
		goto a
	}
	ci = nH
aI:
	if ci != 0 {
		k = ci
		goto w
	}
L:
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = 0
	as = l0
	ae = l1
	af = l2
	at = b
	au = e
	av = c
	aw = d
	ax = f
	ay = h
	aC = j
j:
	m.G0 = cg + 16
	qh = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	n = as
	o = ae
	p = af
	q = qh + af*48
	l = at
	r = au
	s = av
	t = aw
	u = ax
	v = ay
	w = aC
	goto b
cv:
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if mM != 44 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gL != 0 {
		goto de
	}
	gN = 0
df:
	gO = *(*int32)(unsafe.Add(a, uint32(gK)+8))
	if gO != 0 {
		goto dg
	}
	gQ = 0
dh:
	bv = Fn20420(m, c, 58, gN, gQ)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if bv == 0 {
		goto aJ
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gR = mS & 3
	if gR == 0 {
		goto aJ
	}
	mT = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = mT | gR
	mU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bv)+36)) = mU
aJ:
	gS = Fn20705(m, l1, bv, 3)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto a
	}
	Fn20706(m, l0, l1, gS)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	gU = 48
	gV = gT + gS*gU
	*(*int32)(unsafe.Add(a, uint32(gV)+16)) = l2
	dz = gT + l2*gU
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(dz)+8)))
	*(*uint16)(unsafe.Add(a, uint32(gV)+8)) = uint16(mX)
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+14)))
	mZ = mY + 1
	*(*uint8)(unsafe.Add(a, uint32(dz)+14)) = uint8(mZ)
	gW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if gW != 0 {
		goto di
	}
	gY = 0
dj:
	gZ = *(*int32)(unsafe.Add(a, uint32(gK)+24))
	if gZ != 0 {
		goto dk
	}
	g1 = 0
dl:
	bw = Fn20420(m, c, 56, gY, g1)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	if bw == 0 {
		goto aK
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m5 & 3
	if g2 == 0 {
		goto aK
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = m6 | g2
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(bw)+36)) = m7
aK:
	g3 = Fn20705(m, l1, bw, 3)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto a
	}
	Fn20706(m, l0, l1, g3)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g5 = 48
	g6 = g4 + g3*g5
	*(*int32)(unsafe.Add(a, uint32(g6)+16)) = l2
	cf = g4 + l2*g5
	na = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+8)))
	*(*uint16)(unsafe.Add(a, uint32(g6)+8)) = uint16(na)
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+14)))
	nc = nb + 1
	*(*uint8)(unsafe.Add(a, uint32(cf)+14)) = uint8(nc)
	n = l0
	o = l1
	p = l2
	q = cf
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
	goto b
cx:
	bp = 0
	ls = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f1 = *(*int32)(unsafe.Add(a, uint32(ls)+40))
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	if lt != 118 {
		W = bp
		goto e
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f2))))
	if b3 == 0 {
		W = bp
		goto e
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(f2)+1)))
	if lu != 0 {
		W = bp
		goto e
	}
	if b3 == de&255 {
		W = bp
		goto e
	}
	if b3 == dd {
		W = bp
		goto e
	}
	b4 = b3
	goto cy
c:
	Fn19980(m, J)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	W = I
	goto e
cA:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+34)))
	if lw&128 != 0 {
		I = 0
		J = Z
		goto c
	}
	dg = int32(*(*int16)(unsafe.Add(a, uint32(an)+32)))
	aZ = 0
	dh = *(*int32)(unsafe.Add(a, uint32(c)+240))
	if dh == aZ {
		aF = aZ
		aG = Z
		goto r
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dh)+100))
	f5 = lx + dg*40
	f6 = f5 - 24
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if ly&1 != 0 {
		aF = aZ
		aG = Z
		goto r
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dh)))
	E = Fn19932(m, lz)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	if E == 0 {
		goto dm
	}
	di = f5 - 40
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if lB&144 != 0 {
		goto dn
	}
do:
	dj = *(*int32)(unsafe.Add(a, uint32(di)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = dj
	uQ = *(*int64)(unsafe.Add(a, uint32(di)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(E))) = uR
	b6 = dj & -4097
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(b6)
	if dj&18 == 0 {
		bq = b6
		goto aL
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+1)))
	if lD&32 != 0 {
		bq = b6
		goto aL
	}
	lE = b6 | 16384
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(lE)
	lF = Fn19993(m, E)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(E)+16)))
	bq = lH
aL:
	if int64(1)<<(uint(base.I64_extend_i32_u(bq))%64)&1125899907104772 == 0 {
		aF = aZ
		aG = E
		goto r
	}
	f7 = 514
	if bq&f7 != f7 {
		goto aM
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+18)))
	if lI != 1 {
		goto aM
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aF = lJ
	aG = E
r:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	lM = *(*int32)(unsafe.Add(a, uint32(f8)+220))
	f9 = 1
	if 31 < dg {
		goto dp
	}
	ga = f9 << (uint(dg-f9) % 32)
dq:
	*(*int32)(unsafe.Add(a, uint32(f8)+220)) = lM | ga
	V = aF
	H = aG
	goto cB
dm:
	aF = aZ
	aG = 0
	goto r
dn:
	Fn19922(m, E)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto do
aM:
	if bq&1 != 0 {
		aF = aZ
		aG = E
		goto r
	}
	lK = Fn19870(m, E, 1)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	aF = lK
	aG = E
	goto r
dp:
	ga = -2147483648
	goto dq
aw:
	if 0 <= base.I32_extend8_s(dk) {
		ap = gd
		goto ax
	}
	br = 0
	if b7 == 255 {
		T = ao
		aa = br
		goto g
	}
	b8 = gc + 1
	if 192 <= uint32(b7) {
		goto dr
	}
	gm = b8
ds:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+84)))
	if lP == 2 {
		T = ao
		aa = br
		goto g
	}
	ap = gm - V
	goto ax
dr:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+uint32(_consts[16]))))
	gf = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	if gf <= -65 {
		goto dt
	}
	b9 = ge
	gl = b8
du:
	if uint32(b9-65533) < 3 {
		T = ao
		aa = br
		goto g
	}
	if uint32(b9) < 128 {
		T = ao
		aa = br
		goto g
	}
	if b9&-2048 == 55296 {
		T = ao
		aa = br
		goto g
	}
	gm = gl
	goto ds
dt:
	gg = ge
	gh = b8
	gi = gf
dv:
	gj = gi&63 | gg<<6
	dl = gh + 1
	gk = int32(*(*int8)(unsafe.Add(a, uint32(dl))))
	if gk < -64 {
		gg = gj
		gh = dl
		gi = gk
		goto dv
	}
	b9 = gj
	gl = dl
	goto du
cD:
	T = ap
	aa = ca
	goto g
cE:
	T = ap
	aa = ca
	goto g
cF:
	T = ap
	aa = ca
	goto g
cG:
	cb = T
	goto cH
cI:
	I = 0
	J = H
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(d+24))) = F
	if df != 157 {
		goto dw
	}
	aH = 1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(bt)+220))
	gC = int32(*(*int16)(unsafe.Add(a, uint32(an)+32)))
	if 31 < gC {
		goto dx
	}
	gD = aH << (uint(gC-aH) % 32)
dy:
	*(*int32)(unsafe.Add(a, uint32(bt)+220)) = mx | gD
	my = *(*int32)(unsafe.Add(a, uint32(fW)))
	if my == 0 {
		I = aH
		J = H
		goto c
	}
	mz = *(*int32)(unsafe.Add(a, uint32(an)+8))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(mz)+1)))
	if mA == 0 {
		I = aH
		J = H
		goto c
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if gE == 0 {
		goto dz
	}
	gG = gE - 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(gG)
	mC = *(*int32)(unsafe.Add(a, uint32(c+gG&255<<2)+136))
	cd = mC
dA:
	mD = Fn20600(m, c, an, cd)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bt)))
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(mF)+87)))
	if mG != 0 {
		goto dB
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bt)+104))
	mI = *(*int32)(unsafe.Add(a, uint32(bt)+108))
	gH = 20
	gI = mH + mI*gH - gH
dC:
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(gI)+12)) = gJ
	if cd == gJ {
		I = aH
		J = H
		goto c
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if 7 < uint32(dy) {
		I = aH
		J = H
		goto c
	}
	mJ = dy + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(mJ)
	*(*int32)(unsafe.Add(a, uint32(c+dy<<2)+136)) = cd
	I = aH
	J = H
	goto c
cQ:
	mn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	mo = Fn20414(m, mn, 0)
	a = m.M
	dw = base.I32_extend8_s(mo)
	goto aD
aB:
	mi = *(*int32)(unsafe.Add(a, uint32(z)+20))
	mj = *(*int32)(unsafe.Add(a, uint32(mi+8)))
	z = mj
	goto y
cO:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if mh != 88 {
		goto J
	}
	goto aB
cP:
	mc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	md = *(*int32)(unsafe.Add(a, uint32(mc)+20))
	me = *(*int32)(unsafe.Add(a, uint32(md)+20))
	mf = int32(*(*int16)(unsafe.Add(a, uint32(z)+32)))
	mg = *(*int32)(unsafe.Add(a, uint32(me+mf<<4+8)))
	z = mg
	goto y
cL:
	l9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(ma+8)))
	z = mb
	goto y
aN:
	gy = 68
	du = int32(*(*int16)(unsafe.Add(a, uint32(z)+32)))
	if du < 0 {
		dv = gy
		goto aC
	}
	l6 = int32(*(*int16)(unsafe.Add(a, uint32(dt)+34)))
	if l6 <= du {
		dv = gy
		goto aC
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l7+du*12)+5)))
	dw = base.I32_extend8_s(l8)
	goto aD
cN:
	gx = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if gx == 0 {
		goto J
	}
	dt = gx
	goto aN
cM:
	l5 = *(*int32)(unsafe.Add(a, uint32(z)+44))
	dt = l5
	goto aN
cR:
	ml = *(*int32)(unsafe.Add(a, uint32(z+12)))
	z = ml
	goto y
cS:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if gz != 176 {
		cc = gz
		goto cK
	}
	goto cT
cU:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ms == 45 {
		goto aE
	}
	goto cV
dw:
	I = 1
	J = H
	goto c
dx:
	gD = -2147483648
	goto dy
dz:
	mB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gF = mB + 1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gF
	cd = gF
	goto dA
dB:
	gI = 25702520
	goto dC
de:
	gM = 0
	mN = Fn20498(m, f, gL, gM, gM)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
	gN = mN
	goto df
dg:
	gP = 0
	mP = Fn20498(m, f, gO, gP, gP)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	gQ = mP
	goto dh
di:
	gX = 0
	m0 = Fn20498(m, f, gW, gX, gX)
	a = m.M
	m1 = m.ExcPending
	if m1 != 0 {
		goto a
	}
	gY = m0
	goto dj
dk:
	g0 = 0
	m2 = Fn20498(m, f, gZ, g0, g0)
	a = m.M
	m3 = m.ExcPending
	if m3 != 0 {
		goto a
	}
	g1 = m2
	goto dl
w:
	bx = 0
	base.MemoryFill(m, k, bx, int32(424))
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = k
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(U)+10)))
	nK = nJ | 16
	*(*uint16)(unsafe.Add(a, uint32(U)+10)) = uint16(nK)
	g8 = k + 32
	base.MemoryFill(m, g8, bx, int32(384))
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(bx)
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = g8
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = 34359738368
	Fn20704(m, k, dA, 43)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 0 < g9 {
		goto dD
	}
dE:
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if nN != 0 {
		as = l0
		ae = l1
		af = l2
		at = b
		au = e
		av = c
		aw = d
		ax = f
		ay = h
		aC = j
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hc <= 0 {
		goto dF
	}
	dG = P + 508
	nP = *(*int32)(unsafe.Add(a, uint32(k)+24))
	kE = -1
	dH = hc
	Q = nP
	e9 = kE
	be = kE
dG:
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+12)))
	if hd&511 == 0 {
		goto dH
	}
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+10)))
	if hf&8 != 0 {
		aU = e9
		aB = be
		goto z
	}
	hg = *(*int32)(unsafe.Add(a, uint32(P)+504))
	hh = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if hg == hh {
		bT = 1
		goto M
	}
	kF = 0
	hi = *(*int32)(unsafe.Add(a, uint32(P)+500))
	if hi < 2 {
		bT = kF
		goto M
	}
	dK = dG
	hj = hi - 1
	fa = 1
dI:
	nY = *(*int32)(unsafe.Add(a, uint32(dK)))
	if hh == nY {
		goto dJ
	}
	hk = hj - 1
	if hk != 0 {
		dK = dK + 4
		hj = hk
		fa = fa + 1
		goto dI
	}
	bT = kF
M:
	if hf&2 != 0 {
		goto dK
	}
	fc = bT
dL:
	if hd&2 != 0 {
		goto dM
	}
	kH = 0
dN:
	aU = kH
	aB = fc & be
z:
	if 2 <= dH {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = -1
	og = 512
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(og)
	*(*int64)(unsafe.Add(a, uint32(k)+416)) = aB
	if aB == 0 {
		bf = aU
		goto x
	}
	bU = aU
dQ:
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+9)) = uint8(oh)
	oi = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if oi != 2 {
		bf = bU
		goto x
	}
	oj = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aI = oj
	aJ = 0
N:
	ok = int32(*(*uint16)(unsafe.Add(a, uint32(aI)+12)))
	if ok != 1024 {
		goto dR
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	ol = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	if ol <= aJ {
		bf = bU
		goto x
	}
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+24))
	if hD == 0 {
		bf = bU
		goto x
	}
	cl = hD + aJ*48
dS:
	dO = aJ + 1
	bz = 0
	aK = aI
dT:
	om = int32(*(*uint16)(unsafe.Add(a, uint32(aK)+60)))
	if om != 1024 {
		goto dU
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	on = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	if on <= bz {
		aI = aK
		aJ = dO
		goto N
	}
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+24))
	if hF == 0 {
		aI = aK
		aJ = dO
		goto N
	}
	cm = hF + bz*48
dV:
	oo = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+10)))
	op = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+10)))
	if (oo|op)&128 != 0 {
		goto h
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+12)))
	if hG&62 == 0 {
		goto h
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(cm)+12)))
	if hH&62 == 0 {
		goto h
	}
	a4 = hG | hH
	if a4&65497 != 0 {
		goto dW
	}
	hI = 0
dX:
	if hI != 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cl)))
	oq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	or = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	os = Fn20651(m, 0, oq, or, -1)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if os != 0 {
		goto h
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cn)+16))
	ov = *(*int32)(unsafe.Add(a, uint32(dP)+16))
	ow = Fn20651(m, 0, ou, ov, -1)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if ow != 0 {
		goto h
	}
	oy = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	oz = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if (oy^oz)&1024 != 0 {
		goto h
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l1)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	hJ = 0
	dQ = Fn20498(m, oC, cn, hJ, hJ)
	a = m.M
	oD = m.ExcPending
	if oD != 0 {
		goto a
	}
	if dQ == 0 {
		goto h
	}
	if a4&24 != 0 {
		goto dY
	}
	hK = 32
dZ:
	if (a4+62)&a4 != 0 {
		goto d0
	}
	hL = a4
d1:
	dR = 53
d2:
	hM = dR + 1
	if int32(2)<<(uint(dR-53)%32) != hL {
		dR = hM
		goto d2
	}
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(hM)
	oE = Fn20705(m, l1, dQ, 3)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	Fn20706(m, l0, l1, oE)
	a = m.M
	oG = m.ExcPending
	if oG != 0 {
		goto a
	}
h:
	oH = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bz = bz + 1
	aK = oH
	goto dT
dc:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(i)+308)))
	if uint32(nf) <= 423 {
		goto d3
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if dB != 0 {
		goto d4
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)+332))
	if dC != 0 {
		goto d5
	}
	np = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = np + 1
	nq = Fn20059(m, i, 424)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	ci = nq
	goto aI
d3:
	ng = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if ng == 0 {
		goto d6
	}
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ni != 0 {
		goto L
	}
d7:
	nj = Fn20059(m, i, 424)
	a = m.M
	nk = m.ExcPending
	if nk != 0 {
		goto a
	}
	ci = nj
	goto aI
d6:
	nh = *(*int32)(unsafe.Add(a, uint32(i)+324))
	*(*int32)(unsafe.Add(a, uint32(i)+324)) = nh + 1
	goto d7
d4:
	nl = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(i)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = nm + 1
	k = dB
	goto w
d5:
	nn = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(i)+332)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(i)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = no + 1
	k = dC
	goto w
dd:
	nt = *(*int32)(unsafe.Add(a, _consts[17]))
	g7 = m.T0[nt].(func(*base.Module, int32) int32)(m, 424)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	nv = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(nv) <= 423 {
		goto d8
	}
d9:
	kz = *(*int64)(unsafe.Add(a, _consts[19]))
	if kz <= 0 {
		goto O
	}
	kA = base.I64_extend_i32_s(g7)
	kB = int64(*(*uint32)(unsafe.Add(a, _consts[20])))
	if kz-kA <= kB {
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
O:
	nw = *(*int32)(unsafe.Add(a, _consts[15]))
	ch = m.T0[nw].(func(*base.Module, int32) int32)(m, g7)
	a = m.M
	nx = m.ExcPending
	if nx != 0 {
		goto a
	}
	if ch == 0 {
		goto L
	}
	ny = *(*int32)(unsafe.Add(a, _consts[22]))
	nz = m.T0[ny].(func(*base.Module, int32) int32)(m, ch)
	a = m.M
	nA = m.ExcPending
	if nA != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, _consts[20]))
	dD = nz + nB
	*(*int32)(unsafe.Add(a, _consts[20])) = dD
	nC = *(*int32)(unsafe.Add(a, _consts[23]))
	if uint32(nC) < uint32(dD) {
		goto eb
	}
ec:
	nD = 25702052
	nE = *(*int32)(unsafe.Add(a, _consts[24]))
	dE = nE + 1
	*(*int32)(unsafe.Add(a, _consts[24])) = dE
	nF = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dE) <= uint32(nF) {
		k = ch
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = dE
	k = ch
	goto w
d8:
	*(*int32)(unsafe.Add(a, _consts[18])) = 424
	goto d9
ea:
	*(*int32)(unsafe.Add(a, _consts[21])) = 1
	kC = *(*int64)(unsafe.Add(a, _consts[26]))
	if kC == 0 {
		goto O
	}
	if kB < kC-kA {
		goto O
	}
	goto L
eb:
	*(*int32)(unsafe.Add(a, _consts[23])) = dD
	goto ec
dD:
	dF = g9 + 1
ed:
	Fn20706(m, l0, k, dF-2)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	ha = 1
	hb = dF - ha
	if uint32(ha) < uint32(hb) {
		dF = hb
		goto ed
	}
	goto dE
x:
	if bf == 0 {
		as = l0
		ae = l1
		af = l2
		at = b
		au = e
		av = c
		aw = d
		ax = f
		ay = h
		aC = j
		goto j
	}
	hN = 0
	dS = hN
	hO = -1
	dT = hN
ee:
	hP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if hP <= 0 {
		d3 = dT
		goto aO
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	aq = oJ
	co = hP
ef:
	oK = int32(*(*uint16)(unsafe.Add(a, uint32(aq)+10)))
	oL = oK & 65471
	*(*uint16)(unsafe.Add(a, uint32(aq)+10)) = uint16(oL)
	bA = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	if hO != bA {
		goto eg
	}
eh:
	hT = 1
	if hT < co {
		aq = aq + 48
		co = co - hT
		goto ef
	}
	d3 = dT
aO:
	if d3 == 0 {
		as = l0
		ae = l1
		af = l2
		at = b
		au = e
		av = c
		aw = d
		ax = f
		ay = h
		aC = j
		goto j
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if h8 <= 0 {
		goto ei
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ia = 0
	bB = pJ
	ad = ia
	ib = ia
	ic = h8 + 1
ej:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(bB+10))))
	if pK&64 != 0 {
		goto ek
	}
	ct = ad
	cu = ib
el:
	ih = 1
	ii = ic - ih
	if uint32(ih) < uint32(ii) {
		bB = bB + 48
		ad = ct
		ib = cu
		ic = ii
		goto ej
	}
	ij = 0
	if cu == ij {
		bC = ct
		ar = ij
		goto aP
	}
	ik = 0
	pX = Fn20498(m, i, cu, ik, ik)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	bC = ct
	ar = pX
aP:
	pZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	y = Fn19876(m, pZ, 52)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if y != 0 {
		goto em
	}
	if ar != 0 {
		goto en
	}
eo:
	if bC == 0 {
		as = l0
		ae = l1
		af = l2
		at = b
		au = e
		av = c
		aw = d
		ax = f
		ay = h
		aC = j
		goto j
	}
	Fn20066(m, i, bC)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	as = l0
	ae = l1
	af = l2
	at = b
	au = e
	av = c
	aw = d
	ax = f
	ay = h
	aC = j
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = -1
	oI = 512
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(oI)
	*(*int64)(unsafe.Add(a, uint32(k)+416)) = 0
	as = l0
	ae = l1
	af = l2
	at = b
	au = e
	av = c
	aw = d
	ax = f
	ay = h
	aC = j
	goto j
dF:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = -1
	nO = 512
	*(*uint16)(unsafe.Add(a, uint32(U)+12)) = uint16(nO)
	kD = -1
	*(*int64)(unsafe.Add(a, uint32(k)+416)) = kD
	bU = kD
	goto dQ
aR:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = -1
	n3 = 1024
	*(*uint16)(unsafe.Add(a, uint32(Q)+12)) = uint16(n3)
	n4 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+10)))
	hq = 32
	n5 = n4 | hq
	*(*uint16)(unsafe.Add(a, uint32(Q)+10)) = uint16(n5)
	hr = L + hq
	cj = 0
	base.MemoryFill(m, hr, cj, int32(384))
	*(*uint8)(unsafe.Add(a, uint32(L)+9)) = uint8(cj)
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = cj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = hr
	*(*int64)(unsafe.Add(a, uint32(L)+12)) = 34359738368
	n6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	Fn20704(m, L, n7, 44)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if 0 < hs {
		goto ep
	}
eq:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = l1
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if oa != 0 {
		goto aQ
	}
	hv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hv <= 0 {
		goto aQ
	}
	ob = *(*int32)(unsafe.Add(a, uint32(L)+24))
	by = ob
	hw = 0
	fd = 0
er:
	oc = *(*int32)(unsafe.Add(a, uint32(by)))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(oc))))
	if uint32(ck) <= 58 {
		goto es
	}
et:
	od = int32(*(*uint16)(unsafe.Add(a, uint32(by)+12)))
	if od != 64 {
		ff = fd
		goto eu
	}
P:
	hx = *(*int32)(unsafe.Add(a, uint32(by)+20))
	oe = *(*int32)(unsafe.Add(a, uint32(P)+504))
	if hx == oe {
		cX = 1
		goto Q
	}
	kI = 0
	hy = *(*int32)(unsafe.Add(a, uint32(P)+500))
	if hy < 2 {
		cX = kI
		goto Q
	}
	dN = dG
	hz = hy - 1
	fe = 1
ev:
	of = *(*int32)(unsafe.Add(a, uint32(dN)))
	if hx == of {
		goto ew
	}
	hA = hz - 1
	if hA != 0 {
		dN = dN + 4
		hz = hA
		fe = fe + 1
		goto ev
	}
	cX = kI
Q:
	ff = cX | fd
eu:
	hB = hw + 1
	if hB != hv {
		by = by + 48
		hw = hB
		fd = ff
		goto er
	}
	aU = 0
	aB = ff & be
	goto z
aS:
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+320))
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = n2 + 1
	L = hp
	goto aR
dH:
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(i)+308)))
	if uint32(nQ) <= 415 {
		goto ex
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+336))
	if dI != 0 {
		goto ey
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+332))
	if dJ != 0 {
		goto ez
	}
	nW = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = nW + 1
aT:
	he = Fn20059(m, i, 416)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
	if he != 0 {
		L = he
		goto aR
	}
	aU = 0
	aB = be
	goto z
ex:
	nR = *(*int32)(unsafe.Add(a, uint32(i)+304))
	if nR == 0 {
		goto eA
	}
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if nT == 0 {
		goto aT
	}
	aU = 0
	aB = be
	goto z
eA:
	nS = *(*int32)(unsafe.Add(a, uint32(i)+324))
	*(*int32)(unsafe.Add(a, uint32(i)+324)) = nS + 1
	goto aT
ey:
	nU = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(i)+336)) = nU
	hp = dI
	goto aS
ez:
	nV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(i)+332)) = nV
	hp = dJ
	goto aS
dJ:
	bT = int64(1) << (uint(fa) % 64)
	goto M
dK:
	nZ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n0 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(nZ+n0*48)+20))
	if hg == hl {
		cW = 1
		goto R
	}
	kG = 0
	hm = *(*int32)(unsafe.Add(a, uint32(P)+500))
	if hm < 2 {
		cW = kG
		goto R
	}
	dL = dG
	hn = hm - 1
	fb = 1
eB:
	n1 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if hl == n1 {
		goto eC
	}
	ho = hn - 1
	if ho != 0 {
		dL = dL + 4
		hn = ho
		fb = fb + 1
		goto eB
	}
	cW = kG
R:
	fc = cW | bT
	goto dL
eC:
	cW = int64(1) << (uint(fb) % 64)
	goto R
dM:
	kH = e9 & fc
	goto dN
ep:
	dM = hs + 1
eD:
	Fn20706(m, l0, L, dM-2)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	ht = 1
	hu = dM - ht
	if uint32(ht) < uint32(hu) {
		dM = hu
		goto eD
	}
	goto eq
es:
	if 53 < uint32(ck) {
		goto P
	}
	if ck == 45 {
		goto P
	}
	if ck&62 == 50 {
		goto P
	}
	goto et
ew:
	cX = int64(1) << (uint(fe) % 64)
	goto Q
dO:
	if aB != 0 {
		dH = dH - 1
		Q = Q + 48
		e9 = aU
		be = aB
		goto dG
	}
	goto dP
dR:
	if aJ == 0 {
		cl = aI
		goto dS
	}
	bf = bU
	goto x
dU:
	if bz != 0 {
		aI = aK
		aJ = dO
		goto N
	}
	cm = aK + 48
	goto dV
dW:
	hI = a4 & 65509
	goto dX
dY:
	hK = 8
	goto dZ
d0:
	hL = hK
	goto d1
eE:
	oO = *(*int32)(unsafe.Add(a, uint32(aq)))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	ac = aq
	hV = co
eF:
	oQ = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	if bA != oQ {
		goto eG
	}
	dV = 0
	oT = *(*int32)(unsafe.Add(a, uint32(ac+24)))
	if oT != hU {
		a5 = dV
		goto S
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hU != -2 {
		goto eH
	}
	oU = *(*int32)(unsafe.Add(a, uint32(hX)+12))
	oV = Fn20651(m, a3, oU, oP, -1)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	if oV != 0 {
		a5 = dV
		goto S
	}
	oX = *(*int32)(unsafe.Add(a, uint32(ac)))
	hY = oX
eI:
	oY = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	A = oY
A:
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	cp = oZ
eJ:
	switch cp - 139 {
	case 0:
		goto eK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto T
	case 29:
		goto eL
	case 31:
		goto eM
	case 33:
		goto eN
	case 38:
		goto aU
	case 39:
		goto eO
	default:
	}
	if cp == 36 {
		goto eP
	}
T:
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(A)+5)))
	if pf&1056 != 0 {
		goto eQ
	}
	if cp == 176 {
		goto eR
	}
eS:
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	dY = ph
aV:
	cq = base.I32_extend8_s(dY)
aW:
	pk = *(*int32)(unsafe.Add(a, uint32(ac)))
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+12))
	B = pl
B:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cr = pm
eT:
	switch cr - 139 {
	case 0:
		goto eU
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto U
	case 29:
		goto eV
	case 31:
		goto eW
	case 33:
		goto eX
	case 38:
		goto aX
	case 39:
		goto eY
	default:
	}
	if cr == 36 {
		goto eZ
	}
U:
	pC = int32(*(*uint16)(unsafe.Add(a, uint32(B)+5)))
	if pC&1056 != 0 {
		goto e0
	}
	if cr == 176 {
		goto e1
	}
e2:
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	d1 = pE
aY:
	d2 = base.I32_extend8_s(d1)
aZ:
	if d2 != cq {
		goto e3
	}
	h5 = 0
e4:
	if h5 != 0 {
		a5 = dV
		goto S
	}
	h6 = ac + 10
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(h6))))
	pI = pH | 64
	*(*uint16)(unsafe.Add(a, uint32(h6))) = uint16(pI)
e5:
	h7 = hV - 1
	if 0 < h7 {
		ac = ac + 48
		hV = h7
		goto eF
	}
	a5 = 1
S:
	if dS|a5 == 0 {
		dS = dS + 1
		hO = bA
		dT = a5
		goto ee
	}
	d3 = a5
	goto aO
eg:
	oM = *(*int32)(unsafe.Add(a, uint32(P)+504))
	if oM == bA {
		cY = 1
		goto V
	}
	kJ = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(P)+500))
	if hQ < 2 {
		cY = kJ
		goto V
	}
	dU = P + 508
	hR = hQ - 1
	fg = 1
e6:
	oN = *(*int32)(unsafe.Add(a, uint32(dU)))
	if bA == oN {
		goto e7
	}
	hS = hR - 1
	if hS != 0 {
		dU = dU + 4
		hR = hS
		fg = fg + 1
		goto e6
	}
	cY = kJ
V:
	if bf&cY != 0 {
		goto eE
	}
	goto eh
e7:
	cY = int64(1) << (uint(fg) % 64)
	goto V
eG:
	hW = ac + 10
	oR = int32(*(*uint16)(unsafe.Add(a, uint32(hW))))
	oS = oR & 65471
	*(*uint16)(unsafe.Add(a, uint32(hW))) = uint16(oS)
	goto e5
eH:
	hY = hX
	goto eI
eP:
	pi = *(*int32)(unsafe.Add(a, uint32(A)+8))
	pj = Fn20414(m, pi, 0)
	a = m.M
	cq = base.I32_extend8_s(pj)
	goto aW
aU:
	pd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	pe = *(*int32)(unsafe.Add(a, uint32(pd+8)))
	A = pe
	goto A
eN:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if pc != 88 {
		goto T
	}
	goto aU
eO:
	o7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+20))
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+20))
	pa = int32(*(*int16)(unsafe.Add(a, uint32(A)+32)))
	pb = *(*int32)(unsafe.Add(a, uint32(o9+pa<<4+8)))
	A = pb
	goto A
eK:
	o4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+20))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5+8)))
	A = o6
	goto A
a0:
	h0 = 68
	dX = int32(*(*int16)(unsafe.Add(a, uint32(A)+32)))
	if dX < 0 {
		dY = h0
		goto aV
	}
	o1 = int32(*(*int16)(unsafe.Add(a, uint32(dW)+34)))
	if o1 <= dX {
		dY = h0
		goto aV
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2+dX*12)+5)))
	cq = base.I32_extend8_s(o3)
	goto aW
eM:
	hZ = *(*int32)(unsafe.Add(a, uint32(A)+44))
	if hZ == 0 {
		goto T
	}
	dW = hZ
	goto a0
eL:
	o0 = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dW = o0
	goto a0
eQ:
	pg = *(*int32)(unsafe.Add(a, uint32(A+12)))
	A = pg
	goto A
eR:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if h1 != 176 {
		cp = h1
		goto eJ
	}
	goto eS
eZ:
	pF = *(*int32)(unsafe.Add(a, uint32(B)+8))
	pG = Fn20414(m, pF, 0)
	a = m.M
	d2 = base.I32_extend8_s(pG)
	goto aZ
aX:
	pA = *(*int32)(unsafe.Add(a, uint32(B)+20))
	pB = *(*int32)(unsafe.Add(a, uint32(pA+8)))
	B = pB
	goto B
eX:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if pz != 88 {
		goto U
	}
	goto aX
eY:
	pu = *(*int32)(unsafe.Add(a, uint32(B)+12))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+20))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+20))
	px = int32(*(*int16)(unsafe.Add(a, uint32(B)+32)))
	py = *(*int32)(unsafe.Add(a, uint32(pw+px<<4+8)))
	B = py
	goto B
eU:
	pr = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+20))
	pt = *(*int32)(unsafe.Add(a, uint32(ps+8)))
	B = pt
	goto B
a1:
	h3 = 68
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(B)+32)))
	if d0 < 0 {
		d1 = h3
		goto aY
	}
	po = int32(*(*int16)(unsafe.Add(a, uint32(dZ)+34)))
	if po <= d0 {
		d1 = h3
		goto aY
	}
	pp = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp+d0*12)+5)))
	d2 = base.I32_extend8_s(pq)
	goto aZ
eW:
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+44))
	if h2 == 0 {
		goto U
	}
	dZ = h2
	goto a1
eV:
	pn = *(*int32)(unsafe.Add(a, uint32(B)+44))
	dZ = pn
	goto a1
e0:
	pD = *(*int32)(unsafe.Add(a, uint32(B+12)))
	B = pD
	goto B
e1:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if h4 != 176 {
		cr = h4
		goto eT
	}
	goto e2
e3:
	h5 = cq
	goto e4
ei:
	h9 = 0
	bC = h9
	ar = h9
	goto aP
ek:
	pL = *(*int32)(unsafe.Add(a, uint32(bB)))
	id = *(*int32)(unsafe.Add(a, uint32(pL)+16))
	if id != 0 {
		goto e8
	}
	cs = 0
e9:
	ig = *(*int32)(unsafe.Add(a, uint32(P)))
	if ad == 0 {
		goto fa
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	pR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if pR <= d4 {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4 + 1
	d5 = ad + d4<<4
	*(*int32)(unsafe.Add(a, uint32(d5+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(d5+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d5+8))) = cs
	d6 = ad
a2:
	pV = *(*int32)(unsafe.Add(a, uint32(bB)))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+12))
	ct = d6
	cu = pW
	goto el
e8:
	ie = 0
	pM = Fn20498(m, i, id, ie, ie)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto a
	}
	cs = pM
	goto e9
fa:
	pO = *(*int32)(unsafe.Add(a, uint32(ig)))
	pP = Fn20442(m, pO, cs)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	d6 = pP
	goto a2
fb:
	pS = *(*int32)(unsafe.Add(a, uint32(ig)))
	pT = Fn20508(m, pS, ad, cs)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto a
	}
	d6 = pT
	goto a2
em:
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(y)+32)) = bg
	*(*int64)(unsafe.Add(a, uint32(y))) = bg
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = bg
	il = 0
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = il
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = bg
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = bg
	p1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(y)+34)) = uint16(p1)
	p2 = 50
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(p2)
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = d7
	if ar == il {
		d8 = d7
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ar
	p3 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p3 & 4194824
	im = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	if im <= 0 {
		d8 = d7
		goto a3
	}
	in = im + 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = in
	d8 = in
a3:
	p4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	io = *(*int32)(unsafe.Add(a, uint32(p4)+132))
	if io < d8 {
		goto fc
	}
fd:
	p6 = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	ip = p6 & 3
	if ip != 0 {
		goto fe
	}
ff:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bC
	iq = Fn20705(m, l1, y, 3)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	Fn20706(m, l0, l1, iq)
	a = m.M
	qa = m.ExcPending
	if qa != 0 {
		goto a
	}
	ir = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	is = 48
	it = ir + iq*is
	*(*int32)(unsafe.Add(a, uint32(it)+16)) = l2
	d9 = ir + l2*is
	qb = int32(*(*uint16)(unsafe.Add(a, uint32(d9)+8)))
	*(*uint16)(unsafe.Add(a, uint32(it)+8)) = uint16(qb)
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(d9)+14)))
	qd = qc + 1
	*(*uint8)(unsafe.Add(a, uint32(d9)+14)) = uint8(qd)
	as = l0
	ae = l1
	af = l2
	at = b
	au = e
	av = c
	aw = d
	ax = f
	ay = h
	aC = j
	goto j
fc:
	*(*int32)(unsafe.Add(a, uint32(cg))) = io
	Fn19917(m, a3, 9242617, cg)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	goto fd
fe:
	p7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p7 | ip
	p8 = *(*int32)(unsafe.Add(a, uint32(dA)+36))
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = p8
	goto ff
en:
	qe = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn19857(m, qe, ar)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
	goto eo
da:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(R)+32)) = bh
	*(*int64)(unsafe.Add(a, uint32(R))) = bh
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = bh
	*(*int32)(unsafe.Add(a, uint32(R)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(R)+40)) = bh
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = bh
	qn = 65535
	*(*uint16)(unsafe.Add(a, uint32(R)+34)) = uint16(qn)
	qo = 122
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(qo)
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 1
	goto db
cZ:
	ec = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if ec != 0 {
		goto fg
	}
	iJ = 0
fh:
	cw = iJ + ec - 1
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if ea != 0 {
		goto fi
	}
	ee = ed
fj:
	if ee&255 != 191 {
		eg = cw
		eh = ee
		goto a4
	}
	bG = cw
fk:
	qN = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if uint32(bG) <= uint32(qN) {
		goto fl
	}
	qO = 128
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(qO)
	ef = bG - 1
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	if iL == 191 {
		bG = ef
		goto fk
	}
	eg = ef
	eh = iL
a4:
	qP = eh + 1
	*(*uint8)(unsafe.Add(a, uint32(eg))) = uint8(qP)
	goto c0
fg:
	qM = Fn27955(m, ec)
	a = m.M
	iJ = qM & 1073741823
	goto fh
fi:
	if ed == 64 {
		goto fm
	}
fn:
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(ed)+uint32(_consts[13]))))
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(iK)
	ee = iK
	goto fj
fm:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto fn
fl:
	eg = bG
	eh = 191
	goto a4
c1:
	ei = 9106266
	goto c2
c3:
	iM = 0
	qQ = Fn20498(m, f, ce, iM, iM)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	iN = qQ
	goto c4
c5:
	iQ = 0
	qZ = Fn20498(m, f, ce, iQ, iQ)
	a = m.M
	q0 = m.ExcPending
	if q0 != 0 {
		goto a
	}
	iR = qZ
	goto c6
bG:
	i2 = int32(2) << (uint(N-54) % 32)
	goto bL
bH:
	i0 = 256
	goto bI
bJ:
	i1 = 1
	goto bK
bM:
	re = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	rf = re | 2048
	*(*uint16)(unsafe.Add(a, uint32(g)+10)) = uint16(rf)
	goto bN
u:
	if N != 51 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if jz&1 != 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	aN = aX
fo:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32(eD-173) < 2 {
		goto fp
	}
	if eD == 176 {
		goto fq
	}
	jA = eD
fr:
	jB = jA & 255
	switch jB - 154 {
	case 0, 1, 2:
		goto s
	case 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	case 14:
		goto fs
	default:
	}
	if jB == 118 {
		goto s
	}
	n = l0
	o = l1
	p = l2
	q = g
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
	goto b
bO:
	el = ek
	bK = am
	goto aj
bP:
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i4 <= 0 {
		goto u
	}
	cx = 0
ft:
	ri = *(*int32)(unsafe.Add(a, uint32(l0+cx*48)+16))
	i5 = *(*int32)(unsafe.Add(a, uint32(ri)+8))
	if i5 == 0 {
		goto a5
	}
	em = i5
fu:
	rj = *(*int32)(unsafe.Add(a, uint32(em)+40))
	if rj == 0 {
		goto fv
	}
	rk = Fn20752(m, l0, d+8, bK, cx)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if rk == 0 {
		goto u
	}
	goto bQ
a5:
	i7 = cx + 1
	if i7 != i4 {
		cx = i7
		goto ft
	}
	goto u
fv:
	i6 = *(*int32)(unsafe.Add(a, uint32(em)+20))
	if i6 != 0 {
		em = i6
		goto fu
	}
	goto a5
bR:
	a8 = g
	O = b
	ey = g
	ez = en
	goto ak
bS:
	i8 = 0
	eo = Fn20498(m, f, b, i8, i8)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if rr == 0 {
		X = eo
		goto bT
	}
	if eo == 0 {
		aS = d
		goto k
	}
	Fn19857(m, f, eo)
	a = m.M
	rs = m.ExcPending
	if rs != 0 {
		goto a
	}
	aS = d
	goto k
bU:
	ry = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+10)))
	rz = ry | 2048
	*(*uint16)(unsafe.Add(a, uint32(a6)+10)) = uint16(rz)
	goto bV
bW:
	rE = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	if rE&513 != 0 {
		aM = a7
		goto n
	}
	if jd != 45 {
		goto a6
	}
	rF = *(*int32)(unsafe.Add(a, uint32(jc)))
	if rF < 2 {
		goto a6
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(jc)+20)))
	if rG&64 != 0 {
		aM = a7
		goto n
	}
a6:
	rH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = rH
C:
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cy = rI
fw:
	switch cy - 139 {
	case 0:
		goto fx
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto W
	case 29:
		goto fy
	case 31:
		goto fz
	case 33:
		goto fA
	case 38:
		goto a7
	case 39:
		goto fB
	default:
	}
	if cy == 36 {
		goto fC
	}
W:
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(C)+5)))
	if rY&1056 != 0 {
		goto fD
	}
	if cy == 176 {
		goto fE
	}
fF:
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	er = r0
a8:
	cz = base.I32_extend8_s(er)
a9:
	r3 = *(*int32)(unsafe.Add(a, uint32(X)+16))
	D = r3
D:
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	cA = r4
fG:
	switch cA - 139 {
	case 0:
		goto fH
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto X
	case 29:
		goto fI
	case 31:
		goto fJ
	case 33:
		goto fK
	case 38:
		goto ba
	case 39:
		goto fL
	default:
	}
	if cA == 36 {
		goto fM
	}
X:
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(D)+5)))
	if sk&1056 != 0 {
		goto fN
	}
	if cA == 176 {
		goto fO
	}
fP:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	eu = sm
bb:
	cB = base.I32_extend8_s(eu)
bc:
	if cz != cB {
		goto fQ
	}
fR:
	sp = *(*int32)(unsafe.Add(a, uint32(X)+16))
	sq = *(*int32)(unsafe.Add(a, uint32(X)+12))
	jk = Fn20086(m, c, sq)
	a = m.M
	sr = m.ExcPending
	if sr != 0 {
		goto a
	}
	if jk == 0 {
		goto fS
	}
	jl = jk
fT:
	jm = Fn20086(m, c, sp)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	if jm != 0 {
		goto fU
	}
	sv = *(*int32)(unsafe.Add(a, uint32(c)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+8))
	jn = sw
fV:
	sx = *(*int32)(unsafe.Add(a, uint32(jn)))
	sy = *(*int32)(unsafe.Add(a, uint32(jl)))
	ev = sy
	ew = sx
fW:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if cC == ex {
		goto fX
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+uint32(_consts[13]))))
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(ex)+uint32(_consts[13]))))
	if sz != sA {
		goto bd
	}
fY:
	jo = 1
	ev = ev + jo
	ew = ew + jo
	goto fW
fC:
	r1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	r2 = Fn20414(m, r1, 0)
	a = m.M
	cz = base.I32_extend8_s(r2)
	goto a9
a7:
	rW = *(*int32)(unsafe.Add(a, uint32(C)+20))
	rX = *(*int32)(unsafe.Add(a, uint32(rW+8)))
	C = rX
	goto C
fA:
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if rV != 88 {
		goto W
	}
	goto a7
fB:
	rQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)+20))
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+20))
	rT = int32(*(*int16)(unsafe.Add(a, uint32(C)+32)))
	rU = *(*int32)(unsafe.Add(a, uint32(rS+rT<<4+8)))
	C = rU
	goto C
fx:
	rN = *(*int32)(unsafe.Add(a, uint32(C)+20))
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+20))
	rP = *(*int32)(unsafe.Add(a, uint32(rO+8)))
	C = rP
	goto C
be:
	jf = 68
	eq = int32(*(*int16)(unsafe.Add(a, uint32(C)+32)))
	if eq < 0 {
		er = jf
		goto a8
	}
	rK = int32(*(*int16)(unsafe.Add(a, uint32(ep)+34)))
	if rK <= eq {
		er = jf
		goto a8
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(rL+eq*12)+5)))
	cz = base.I32_extend8_s(rM)
	goto a9
fz:
	je = *(*int32)(unsafe.Add(a, uint32(C)+44))
	if je == 0 {
		goto W
	}
	ep = je
	goto be
fy:
	rJ = *(*int32)(unsafe.Add(a, uint32(C)+44))
	ep = rJ
	goto be
fD:
	rZ = *(*int32)(unsafe.Add(a, uint32(C+12)))
	C = rZ
	goto C
fE:
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if jg != 176 {
		cy = jg
		goto fw
	}
	goto fF
fM:
	sn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	so = Fn20414(m, sn, 0)
	a = m.M
	cB = base.I32_extend8_s(so)
	goto bc
ba:
	si = *(*int32)(unsafe.Add(a, uint32(D)+20))
	sj = *(*int32)(unsafe.Add(a, uint32(si+8)))
	D = sj
	goto D
fK:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if sh != 88 {
		goto X
	}
	goto ba
fL:
	sc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+20))
	se = *(*int32)(unsafe.Add(a, uint32(sd)+20))
	sf = int32(*(*int16)(unsafe.Add(a, uint32(D)+32)))
	sg = *(*int32)(unsafe.Add(a, uint32(se+sf<<4+8)))
	D = sg
	goto D
fH:
	r9 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+20))
	sb = *(*int32)(unsafe.Add(a, uint32(sa+8)))
	D = sb
	goto D
bf:
	ji = 68
	et = int32(*(*int16)(unsafe.Add(a, uint32(D)+32)))
	if et < 0 {
		eu = ji
		goto bb
	}
	r6 = int32(*(*int16)(unsafe.Add(a, uint32(es)+34)))
	if r6 <= et {
		eu = ji
		goto bb
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(es)+4))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(r7+et*12)+5)))
	cB = base.I32_extend8_s(r8)
	goto bc
fJ:
	jh = *(*int32)(unsafe.Add(a, uint32(D)+44))
	if jh == 0 {
		goto X
	}
	es = jh
	goto bf
fI:
	r5 = *(*int32)(unsafe.Add(a, uint32(D)+44))
	es = r5
	goto bf
fN:
	sl = *(*int32)(unsafe.Add(a, uint32(D+12)))
	D = sl
	goto D
fO:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if jj != 176 {
		cA = jj
		goto fG
	}
	goto fP
fQ:
	if cz < 67 {
		aM = a7
		goto n
	}
	if cB < 67 {
		aM = a7
		goto n
	}
	goto fR
fS:
	ss = *(*int32)(unsafe.Add(a, uint32(c)))
	st = *(*int32)(unsafe.Add(a, uint32(ss)+8))
	jl = st
	goto fT
fU:
	jn = jm
	goto fV
fZ:
	aM = base.B2i32(cC == ex)
	goto n
bd:
	goto fZ
fX:
	if cC != 0 {
		goto fY
	}
	goto bd
bX:
	eA = cD
	goto am
bZ:
	eC = eB
	goto an
b0:
	sL = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+5)))
	if sL&2 != 0 {
		eC = cF
		goto an
	}
	goto b1
b4:
	jv = 55
	sQ = ju - jv ^ 2 + jv
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(sQ)
	goto b5
b6:
	jy = int32(2) << (uint(cG-54) % 32)
	goto cb
b7:
	jw = 256
	goto b8
b9:
	jx = 1
	goto ca
fp:
	sS = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aN = sS
	goto fo
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8799752
	sX = 171
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(sX)
	sY = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(sY)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = jz | 536870912
	n = l0
	o = l1
	p = l2
	q = g
	l = b
	r = e
	s = c
	t = d
	u = f
	v = h
	w = j
	goto b
fs:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+6)))
	if sU&32 != 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aN)+44))
	if eE == 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	eF = int32(*(*int16)(unsafe.Add(a, uint32(aN)+32)))
	if eF < 0 {
		goto s
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	if jC == 0 {
		goto s
	}
	sV = int32(*(*int16)(unsafe.Add(a, uint32(eE)+34)))
	if sV <= eF {
		goto s
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(jC+eF*12)+4)))
	if sW&15 == 0 {
		n = l0
		o = l1
		p = l2
		q = g
		l = b
		r = e
		s = c
		t = d
		u = f
		v = h
		w = j
		goto b
	}
	goto s
fq:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	jA = sT
	goto fr
ap:
	ts = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if ts != 0 {
		goto f
	}
	jN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(jN))))
	if tt != 177 {
		goto f
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if tu&16 == 0 {
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(x)+20))
	tv = *(*int32)(unsafe.Add(a, uint32(cL)+44))
	if tv != 0 {
		goto f0
	}
f1:
	tx = *(*int32)(unsafe.Add(a, uint32(cL)+60))
	if tx != 0 {
		goto f
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if ty != 44 {
		goto f
	}
	tz = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if 255 < tA {
		goto f
	}
	eI = 177
	cM = jN
	cN = 1
f2:
	if eI&255 == 176 {
		goto f3
	}
	jO = eI
f4:
	jP = jO & 255
	if jP != 177 {
		goto f5
	}
	jQ = cM
f6:
	tD = *(*int32)(unsafe.Add(a, uint32(jQ)+20))
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	jR = tE
f7:
	if jR <= cN-1 {
		goto d
	}
	jS = Fn20705(m, K, x, 32770)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto a
	}
	jT = jS * 48
	tG = *(*int32)(unsafe.Add(a, uint32(K)+24))
	*(*int32)(unsafe.Add(a, uint32(jT+tG)+28)) = cN
	Fn20706(m, cH, K, jS)
	a = m.M
	tH = m.ExcPending
	if tH != 0 {
		goto a
	}
	jU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	jV = jU + jT
	*(*int32)(unsafe.Add(a, uint32(jV)+16)) = az
	eJ = jU + az*48
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(eJ)+8)))
	*(*uint16)(unsafe.Add(a, uint32(jV)+8)) = uint16(tI)
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+14)))
	jW = 1
	tK = tJ + jW
	*(*uint8)(unsafe.Add(a, uint32(eJ)+14)) = uint8(tK)
	jX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(jX))))
	eI = tL
	cM = jX
	cN = cN + jW
	goto f2
cc:
	bL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if jD == 176 {
		goto f8
	}
	jE = jD
f9:
	jF = jE & 255
	if jF != 177 {
		goto ga
	}
	jG = bL
gb:
	s2 = *(*int32)(unsafe.Add(a, uint32(jG)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(s2)))
	if bM < 2 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(x)+16))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if jH == 176 {
		goto gc
	}
	jI = jH
gd:
	jJ = jI & 255
	if jJ != 177 {
		goto ge
	}
	jK = bN
gf:
	s5 = *(*int32)(unsafe.Add(a, uint32(jK)+20))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)))
	if s6 != bM {
		goto t
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+5)))
	if s7&16 != 0 {
		goto gg
	}
gh:
	s9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+8)))
	if s9 != 44 {
		goto t
	}
	cK = 0
gi:
	ta = *(*int32)(unsafe.Add(a, uint32(x)+12))
	tb = Fn20597(m, ah, ta, cK, bM)
	a = m.M
	tc = m.ExcPending
	if tc != 0 {
		goto a
	}
	td = *(*int32)(unsafe.Add(a, uint32(x)+16))
	te = Fn20597(m, ah, td, cK, bM)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bO = Fn20420(m, ah, tg, tb, te)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	if bO == 0 {
		goto bg
	}
	ti = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jL = ti & 3
	if jL == 0 {
		goto bg
	}
	tj = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = tj | jL
	tk = *(*int32)(unsafe.Add(a, uint32(x)+36))
	*(*int32)(unsafe.Add(a, uint32(bO)+36)) = tk
bg:
	tl = Fn20705(m, K, bO, 32769)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	Fn20706(m, cH, K, tl)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	jM = cK + 1
	if bM != jM {
		cK = jM
		goto gi
	}
	to = *(*int32)(unsafe.Add(a, uint32(K)+24))
	eH = to + az*48
	tp = 8192
	*(*uint16)(unsafe.Add(a, uint32(eH)+12)) = uint16(tp)
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(eH)+10)))
	tr = tq | 6
	*(*uint16)(unsafe.Add(a, uint32(eH)+10)) = uint16(tr)
	goto d
f8:
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	jE = s0
	goto f9
t:
	if aO&255 != 50 {
		goto f
	}
	goto ap
ga:
	if jF != 139 {
		goto t
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(bL)+20))
	jG = s1
	goto gb
gc:
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+2)))
	jI = s3
	goto gd
ge:
	if jJ != 139 {
		goto t
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(bN)+20))
	jK = s4
	goto gf
gg:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+5)))
	if s8&16 != 0 {
		goto t
	}
	goto gh
f0:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+5)))
	if tw&2 == 0 {
		goto f
	}
	goto f1
f3:
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+2)))
	jO = tB
	goto f4
f5:
	if jP != 139 {
		jR = 1
		goto f7
	}
	tC = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	jQ = tC
	goto f6
E:
	eR = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(eR))))
	if t6 != 168 {
		goto d
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eR)+44))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(j7)+43)))
	if t7 != 1 {
		goto d
	}
	j8 = j7 + 52
gj:
	eS = *(*int32)(unsafe.Add(a, uint32(j8)))
	t8 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if t8 != cI {
		j8 = eS + 24
		goto gj
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(eS)+8))
	t9 = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(t9)+72))
	if ka == 0 {
		goto d
	}
	ua = *(*int32)(unsafe.Add(a, uint32(x)+8))
	kb = m.T0[ka].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j9, 2, ua, aQ+8, aQ+28)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	if kb < 150 {
		goto d
	}
	uc = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	eT = 1
	eU = eR
	eV = uc
	eW = kb
	goto as
cd:
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if a9 == 0 {
		goto d
	}
	tN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if tN != 2 {
		goto d
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	if tO != 168 {
		goto E
	}
	tP = *(*int32)(unsafe.Add(a, uint32(eK)+44))
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(tP)+43)))
	if tQ != 1 {
		goto E
	}
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = 0
gk:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(cO+cP))))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(cP)+uint32(_consts[27]))))
	if eL == jZ {
		goto gl
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+uint32(_consts[13]))))
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+uint32(_consts[13]))))
	if tR == tS {
		goto bh
	}
	cQ = 0
gm:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cO+cQ))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28]))))
	if eM != j0 {
		goto gn
	}
	if eM != 0 {
		goto bi
	}
	cT = 23784392
Y:
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+4)))
	if j3 == 0 {
		goto E
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	eT = 1
	eU = eK
	eV = tZ
	eW = j3
	goto as
bh:
	cP = cP + 1
	goto gk
gl:
	if eL != 0 {
		goto bh
	}
	cT = 23784384
	goto Y
gp:
	cR = 0
gq:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cO+cR))))
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(cR)+uint32(_consts[29]))))
	if eN != j1 {
		goto gr
	}
	if eN == 0 {
		goto gs
	}
gt:
	cR = cR + 1
	goto gq
bi:
	cQ = cQ + 1
	goto gm
gn:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(eM)+uint32(_consts[13]))))
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(j0)+uint32(_consts[13]))))
	if tT == tU {
		goto bi
	}
	goto gp
gs:
	cT = 23784400
	goto Y
gr:
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(eN)+uint32(_consts[13]))))
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(j1)+uint32(_consts[13]))))
	if tV == tW {
		goto gt
	}
	cS = 0
gu:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(cO+cS))))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+uint32(_consts[30]))))
	if eO != j2 {
		goto gv
	}
	if eO == 0 {
		cT = 23784408
		goto Y
	}
gw:
	cS = cS + 1
	goto gu
gv:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[13]))))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(j2)+uint32(_consts[13]))))
	if tX != tY {
		goto E
	}
	goto gw
ce:
	t1 = *(*int32)(unsafe.Add(a, uint32(bQ)+44))
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(t1)+43)))
	cU = base.B2i32(t2 == 1)
	goto cf
cg:
	cV = cU
	eP = bQ
	eQ = 0
	goto ar
aq:
	cV = cU
	eP = bQ
	eQ = bP
	goto ar
ch:
	j6 = base.I32_wrap_i64(int64(base.Ui64(int64(4919619642948845637)) >> (uint(base.I64_extend_i32_u(j5)&255<<3) % 64)))
	goto ci
at:
	if kd&8454144 != 0 {
		aD = 0
		goto o
	}
	uV = Fn20737(m, cJ, aj)
	a = m.M
	aD = uV
	goto o
au:
	if ki&8454144 != 0 {
		aV = 0
		goto p
	}
	uW = Fn20737(m, cJ, ai)
	a = m.M
	aV = uW
	goto p
cm:
	if aj != 0 {
		goto gx
	}
	aR = 0
gy:
	ul = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = Fn19876(m, ul, 52)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	if G != 0 {
		goto gz
	}
	if aR == 0 {
		goto Z
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ah)))
	Fn19857(m, uw, aR)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto a
	}
Z:
	uy = Fn20705(m, K, G, 3)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto a
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	kp = 48
	kq = uy * kp
	uB = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ba = kq + uB
	uC = int32(*(*int16)(unsafe.Add(a, uint32(ai)+32)))
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = uC
	*(*int64)(unsafe.Add(a, uint32(ba)+32)) = aD | cZ
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = uA
	*(*uint8)(unsafe.Add(a, uint32(ba)+15)) = uint8(eW)
	uD = 64
	*(*uint16)(unsafe.Add(a, uint32(ba)+12)) = uint16(uD)
	kr = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ks = kr + kq
	*(*int32)(unsafe.Add(a, uint32(ks)+16)) = az
	bb = kr + az*kp
	uX = *(*int64)(unsafe.Add(a, uint32(bb)+40))
	*(*int64)(unsafe.Add(a, uint32(ba)+40)) = uX
	uE = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+8)))
	*(*uint16)(unsafe.Add(a, uint32(ks)+8)) = uint16(uE)
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+14)))
	uG = uF + 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+14)) = uint8(uG)
	uH = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+10)))
	uI = uH | 8
	*(*uint16)(unsafe.Add(a, uint32(bb)+10)) = uint16(uI)
	goto cn
gx:
	kn = 0
	uj = Fn20498(m, cI, aj, kn, kn)
	a = m.M
	uk = m.ExcPending
	if uk != 0 {
		goto a
	}
	aR = uj
	goto gy
gz:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = bi
	*(*int64)(unsafe.Add(a, uint32(G))) = bi
	*(*int32)(unsafe.Add(a, uint32(G)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(G)+40)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bi
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bi
	un = 65535
	*(*uint16)(unsafe.Add(a, uint32(G)+34)) = uint16(un)
	uo = 47
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(uo)
	if aR != 0 {
		goto gA
	}
	e3 = 1
gB:
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = e3
	ur = *(*int32)(unsafe.Add(a, uint32(ah)))
	ko = *(*int32)(unsafe.Add(a, uint32(ur)+132))
	if ko < e3 {
		goto gC
	}
bj:
	ut = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ut&1 == 0 {
		goto Z
	}
	uu = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = uu | 1
	uv = *(*int32)(unsafe.Add(a, uint32(x)+36))
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = uv
	goto Z
gA:
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aR
	up = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = up & 4194824
	uq = *(*int32)(unsafe.Add(a, uint32(aR)+24))
	e3 = uq + 1
	goto gB
gC:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ko
	Fn19917(m, ah, 9242617, aQ)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto a
	}
	goto bj
	goto bj
}
func Fn21195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var gm, CD, CE, b, jf, CF, gn, CG, jg, CH, CI, CJ, i, dw, jh, CK int32
	var bp, gp, CL, CM, CN, ji, dx, dy, CO, jj, jk, jl, dz, ap, jm, jn int32
	var jo, jp, gq, CP, jq, jr, CQ, CR, CS, js, jt, gr, CT, ju, jv, jw int32
	var dA, jx, CU, CV, CW, jy, jz, gs, CX, jA, jB, jC, h, gt, F, jD int32
	var CY, CZ, C0, C1, C2, C3, C4, C5, C6, jE, gu, jF, jG, aq, C7, jH int32
	var jI, bq, dB, C8, jJ, jK, jL, gv, br, gw, jM, jN, jO, jP, jQ, dC int32
	var C9, jR, jS, bs, jT, jU, bt, jV, Da, jW, jX, dD, dE, Db, jY, jZ int32
	var j0, j1, ar, dF, j2, j3, j4, j5, j6, j7, j8, gx, j9, Dc, ka, gy int32
	var kb, H, kc, gz, kd, ke, kf, kg, gA, kh, ki, kj, Dd, c, bu, De int32
	var Df, kk, kl, gB, km, Dg, kn, ko, kp, kq, Dh, Di, bv, dG, Dj, Dk int32
	var Dl, kr, ks, dH, dI, Dm, kt, ku, kv, dJ, as, kw, kx, ky, kz, gC int32
	var Dn, kA, kB, Do, Dp, P, gD, Dq, Dr, kC, Ds, kD, kE, bw, dK, Dt int32
	var kF, kG, kH, kI, bx, gE, kJ, kK, kL, kM, kN, kO, gF, kP, Du, kQ int32
	var kR, kS, dL, A, dM, Dv, Dw, kT, kU, dN, dO, Dx, kV, kW, kX, dP int32
	var at, kY, kZ, k0, k1, gG, Dy, k2, k3, Dz, k4, DA, k5, k6, by, dQ int32
	var DB, k7, k8, k9, la, bz, gH, lb, lc, ld, le, lf, lg, gI, lh, DC int32
	var li, lj, lk, dR, bA, gJ, DD, DE, ll, lm, dS, dT, DF, ln, lo, lp int32
	var dU, au, lq, lr, ls, lt, gK, DG, lu, lv, DH, DI, bB, gL, DJ, DK int32
	var lw, lx, dV, dW, DL, ly, lz, lA, dX, av, lB, lC, lD, lE, gM, DM int32
	var lF, lG, DN, DO, B, I, DP, DQ, DR, lH, lI, dY, dZ, DS, lJ, lK int32
	var lL, d0, aw, lM, lN, lO, lP, gN, DT, lQ, lR, DU, DV, Q, lS, DW int32
	var lT, DX, lU, lV, bC, d1, DY, lW, lX, lY, lZ, bD, gO, l6, l7, l8 int32
	var l9, ma, mb, gP, mc, DZ, md, me, mf, d2, D0, r, K, D1, D2, mg int32
	var D3, mh, mi, bE, d3, D4, mj, mk, ml, mm, bF, gQ, mn, mo, mp, mq int32
	var mr, ms, gR, mt, D5, mu, mv, mw, d4, D6, D7, D8, D9, Ea, Eb, mx int32
	var Ec, my, mz, bG, d5, Ed, mA, mB, mC, mD, bH, gS, mE, mF, mG, mH int32
	var mI, mJ, gT, mK, Ee, mL, mM, mN, d6, Ef, Eg, Eh, mO, Ei, mP, mQ int32
	var bI, d7, Ej, mR, mS, mT, mU, bJ, gU, mV, mW, mX, mY, mZ, m0, gV int32
	var m1, Ek, m2, m3, m4, d8, El, Em, bK, d9, En, Eo, Ep, m5, m6, ea int32
	var eb, Eq, m7, m8, m9, ec, ax, na, nb, nc, nd, gW, Er, ne, nf, Es int32
	var Et, R, ed, Eu, Ev, ng, Ew, nh, ni, bL, ee, Ex, nj, nk, nl, nm int32
	var bM, gX, nn, no, np, nq, nr, ns, gY, nt, Ey, nu, nv, nw, ef, Ez int32
	var EA, S, gZ, EB, nx, EC, ny, nz, bN, eg, ED, nA, nB, nC, nD, bO int32
	var g0, nE, nF, nG, nH, nI, nJ, g1, nK, EE, nL, nM, nN, eh, EF, EG int32
	var bP, g2, EH, EI, EJ, nO, nP, ei, ej, EK, nQ, nR, nS, ek, ay, nT int32
	var nU, nV, nW, g3, EL, nX, nY, EM, p, C, EN, nZ, EO, n0, EP, n1 int32
	var n2, bQ, el, EQ, n3, n4, n5, n6, bR, g4, n7, n8, n9, oa, ob, oc int32
	var g5, od, ER, oe, of, og, em, ES, ET, EU, EV, oh, EW, oi, oj, bS int32
	var en, EX, ok, ol, om, on, bT, g6, oo, op, oq, or, os, ot, g7, ou int32
	var EY, ov, ow, ox, eo, EZ, E0, E1, E2, oy, E3, oz, oA, bU, ep, E4 int32
	var oB, oC, oD, oE, bV, g8, oF, oG, oH, oI, oJ, oK, g9, oL, E5, oM int32
	var oN, oO, eq, E6, E7, D, az, E8, oP, E9, Fa, oQ, oR, er, es, Fb int32
	var oS, oT, oU, et, aA, oV, oW, oX, oY, ha, Fc, oZ, o0, Fd, Fe, Ff int32
	var o1, Fg, o2, o3, bW, eu, Fh, o4, o5, o6, o7, bX, hb, o8, o9, pa int32
	var pb, pc, pd, hc, pe, Fi, pf, pg, ph, ev, Fj, Fk, pi, T, ew, Fl int32
	var Fm, pj, Fn, pk, pl, bY, ex, Fo, pm, pn, po, pp, bZ, hd, pq, pr int32
	var ps, pt, pu, pv, he, pw, Fp, px, py, pz, ey, Fq, Fr, d, Fs, b0 int32
	var pA, Ft, Fu, pB, pC, ez, eA, Fv, pD, pE, pF, eB, aB, pG, pH, pI int32
	var pJ, hf, Fw, pK, pL, Fx, L, Fy, Fz, pM, pN, eC, eD, FA, pO, pP int32
	var pQ, eE, aC, pR, pS, pT, pU, hg, FB, pV, pW, E, b1, FC, pX, FD int32
	var FE, pY, pZ, eF, eG, FF, p0, p1, p2, eH, aD, p3, p4, p5, p6, hh int32
	var FG, p7, p8, FH, FI, FJ, p9, FK, qa, qb, b2, eI, FL, qc, qd, qe int32
	var qf, b3, hi, qg, qh, qi, qj, qk, ql, hj, qm, FM, qn, qo, qp, eJ int32
	var FN, N, qq, FO, FP, FQ, qr, qs, eK, eL, FR, qt, qu, qv, eM, aE int32
	var qw, qx, qy, qz, hk, FS, qA, qB, O, qC, FT, FU, FV, qD, qE, eN int32
	var eO, FW, qF, qG, qH, eP, aF, qI, qJ, qK, qL, hl, FX, qM, qN, b4 int32
	var hm, FY, FZ, F0, qO, qP, eQ, eR, F1, qQ, qR, qS, eS, aG, qT, qU int32
	var qV, qW, hn, F2, qX, qY, F3, e, g, b5, F4, F5, aH, F6, qZ, q0 int32
	var b6, eT, F7, q1, q2, q3, ho, b7, hp, q4, q5, q6, q7, q8, eU, F8 int32
	var q9, ra, b8, rb, rc, hq, b9, F9, rd, re, hr, eV, Ga, rf, rg, rh int32
	var ri, rj, aI, eW, rk, rl, rm, rn, ro, rp, rq, rr, hs, Gb, rs, rt int32
	var ru, U, j, rv, Gc, aJ, Gd, rw, rx, ca, eX, Ge, ry, rz, rA, ht int32
	var cb, hu, rB, rC, rD, rE, rF, eY, Gf, rG, rH, cc, rI, rJ, hv, cd int32
	var Gg, rK, rL, hw, eZ, Gh, rM, rN, rO, rP, rQ, aK, e0, rR, rS, rT int32
	var rU, rV, rW, rX, rY, hx, Gi, rZ, r0, r1, V, Gj, aL, Gk, r2, r3 int32
	var ce, e1, Gl, r4, r5, r6, hy, cf, hz, r7, r8, r9, sa, sb, e2, Gm int32
	var sc, sd, cg, se, sf, hA, ch, Gn, sg, sh, hB, e3, Go, si, sj, sk int32
	var sl, sm, aM, e4, sn, so, sp, sq, sr, ss, st, su, hC, Gp, sv, sw int32
	var sx, W, Gq, aN, Gr, sy, sz, ci, e5, Gs, sA, sB, sC, hD, cj, hE int32
	var sD, sE, sF, sG, sH, e6, Gt, sI, sJ, ck, sK, sL, hF, cl, Gu, sM int32
	var sN, hG, e7, Gv, sO, sP, sQ, sR, sS, aO, e8, sT, sU, sV, sW, sX int32
	var sY, sZ, s0, hH, Gw, s1, s2, s3, X, Gx, aP, Gy, s4, s5, cm, e9 int32
	var Gz, s6, s7, s8, hI, cn, hJ, s9, ta, tb, tc, td, fa, GA, te, tf int32
	var co, tg, th, hK, cp, GB, ti, tj, hL, fb, GC, tk, tl, tm, tn, to int32
	var aQ, fc, tp, tq, tr, ts, tt, tu, tv, tw, hM, GD, tx, ty, tz, Y int32
	var k, tA, GE, aR, GF, tB, tC, cq, fd, GG, tD, tE, tF, hN, cr, hO int32
	var tG, tH, tI, tJ, tK, fe, GH, tL, tM, cs, tN, tO, hP, ct, GI, tP int32
	var tQ, hQ, ff, GJ, tR, tS, tT, tU, tV, aS, fg, tW, tX, tY, tZ, t0 int32
	var t1, t2, t3, hR, GK, t4, t5, t6, Z, GL, aT, GM, t7, t8, cu, fh int32
	var GN, t9, ua, ub, hS, cv, hT, uc, ud, ue, uf, ug, fi, GO, uh, ui int32
	var cw, uj, uk, hU, cx, GP, ul, um, hV, fj, GQ, un, uo, up, uq, ur int32
	var aU, fk, us, ut, uu, uv, uw, ux, uy, uz, hW, GR, uA, uB, uC, aa int32
	var l, fl, GS, GT, aV, GU, uD, uE, cy, fm, GV, uF, uG, uH, hX, cz int32
	var hY, uI, uJ, uK, uL, uM, fn, GW, uN, uO, cA, uP, uQ, hZ, cB, GX int32
	var uR, uS, h0, fo, GY, uT, uU, uV, uW, uX, aW, fp, uY, uZ, u0, u1 int32
	var u2, u3, u4, u5, h1, GZ, u6, u7, u8, ab, s, u9, G1, G2, aX, G3 int32
	var va, vb, cC, fq, G4, vc, vd, ve, h2, cD, h3, vf, vg, vh, vi, vj int32
	var fr, G5, vk, vl, cE, vm, vn, h4, cF, G6, vo, vp, h5, fs, G7, vq int32
	var vr, vs, vt, vu, aY, ft, vv, vw, vx, vy, vz, vA, vB, vC, h6, G8 int32
	var vD, vE, vF, ac, t, G9, aZ, Ha, vG, vH, cG, fu, Hb, vI, vJ, vK int32
	var h7, cH, h8, vL, vM, vN, vO, vP, fv, Hc, vQ, vR, cI, vS, vT, h9 int32
	var cJ, Hd, vU, vV, ia, fw, He, vW, vX, vY, vZ, v0, a0, fx, v1, v2 int32
	var v3, v4, v5, v6, v7, v8, ib, Hf, v9, wa, wb, ad, Hg, Hh, a1, Hi int32
	var wc, wd, cK, fy, Hj, we, wf, wg, ic, cL, id, wh, wi, wj, wk, wl int32
	var fz, Hk, wm, wn, cM, wo, wp, ie, cN, Hl, wq, wr, ig, fA, Hm, ws int32
	var wt, wu, wv, ww, a2, fB, wx, wy, wz, wA, wB, wC, wD, wE, ih, Hn int32
	var wF, wG, wH, ae, u, ii, Ho, Hp, wI, Hq, a3, Hr, wJ, wK, cO, fC int32
	var Hs, wL, wM, wN, ij, cP, ik, wO, wP, wQ, wR, wS, fD, Ht, wT, wU int32
	var cQ, wV, wW, il, cR, Hu, wX, wY, im, fE, Hv, wZ, w0, w1, w2, w3 int32
	var a4, fF, w4, w5, w6, w7, w8, w9, xa, xb, in, Hw, xc, xd, xe, af int32
	var Hx, a5, Hy, xf, xg, cS, fG, Hz, xh, xi, xj, io, cT, ip, xk, xl int32
	var xm, xn, xo, fH, HA, xp, xq, cU, xr, xs, iq, cV, HB, xt, xu, ir int32
	var fI, HC, xv, xw, xx, xy, xz, a6, fJ, xA, xB, xC, xD, xE, xF, xG int32
	var xH, is, HD, xI, xJ, xK, ag, v, xL, HE, HF, a7, HG, xM, xN, cW int32
	var fK, HH, xO, xP, xQ, it, cX, iu, xR, xS, xT, xU, xV, fL, HI, xW int32
	var xX, cY, xY, xZ, iv, cZ, HJ, x0, x1, iw, fM, HK, x2, x3, x4, x5 int32
	var x6, a8, fN, x7, x8, x9, ya, yb, yc, yd, ye, ix, HL, yf, yg, yh int32
	var ah, n, iy, HM, yi, HN, a9, HO, yj, yk, c0, fO, HP, yl, ym, yn int32
	var iz, c1, iA, yo, yp, yq, yr, ys, fP, HQ, yt, yu, c2, yv, yw, iB int32
	var c3, HR, yx, yy, iC, fQ, HS, yz, yA, yB, yC, yD, ba, fR, yE, yF int32
	var yG, yH, yI, yJ, yK, yL, iD, HT, yM, yN, yO, ai, HU, HV, bb, HW int32
	var yP, yQ, c4, fS, HX, yR, yS, yT, iE, c5, iF, yU, yV, yW, yX, yY int32
	var fT, HY, yZ, y0, c6, y1, y2, iG, c7, HZ, y3, y4, iH, fU, H0, y5 int32
	var y6, y7, y8, y9, bc, fV, za, zb, zc, zd, ze, zf, zg, zh, iI, H1 int32
	var zi, zj, zk, aj, w, zl, H2, H3, bd, H4, zm, zn, c8, fW, H5, zo int32
	var zp, zq, iJ, c9, iK, zr, zs, zt, zu, zv, fX, H6, zw, zx, da, zy int32
	var zz, iL, db, H7, zA, zB, iM, fY, H8, zC, zD, zE, zF, zG, be, fZ int32
	var zH, zI, zJ, zK, zL, zM, zN, zO, iN, H9, zP, zQ, zR, ak, x, zS int32
	var Ia, Ib, bf, Ic, zT, zU, dc, f0, Id, zV, zW, zX, iO, dd, iP, zY int32
	var zZ, z0, z1, z2, f1, Ie, z3, z4, de, z5, z6, iQ, df, If, z7, z8 int32
	var iR, f2, Ig, z9, Aa, Ab, Ac, Ad, bg, f3, Ae, Af, Ag, Ah, Ai, Aj int32
	var Ak, Al, iS, Ih, Am, An, Ao, al, y, Ap, Ii, Ij, bh, Ik, Aq, Ar int32
	var dg, f4, Il, As, At, Au, iT, dh, iU, Av, Aw, Ax, Ay, Az, f5, Im int32
	var AA, AB, di, AC, AD, iV, dj, In, AE, AF, iW, f6, Io, AG, AH, AI int32
	var AJ, AK, bi, f7, AL, AM, AN, AO, AP, AQ, AR, AS, iX, Ip, AT, AU int32
	var AV, am, q, f, o, AW, Iq, bj, Ir, AX, AY, dk, f8, Is, AZ, A0 int32
	var A1, iY, dl, iZ, A2, A3, A4, A5, A6, f9, It, A7, A8, dm, A9, Ba int32
	var i0, dn, Iu, Bb, Bc, i1, ga, Iv, Bd, Be, Bf, Bg, Bh, bk, gb, Bi int32
	var Bj, Bk, Bl, Bm, Bn, Bo, Bp, i2, Iw, Bq, Br, Bs, an, bl, Ix, Bt int32
	var Bu, do, gc, Iy, Bv, Bw, Bx, i3, dp, i4, By, Bz, BA, BB, BC, gd int32
	var Iz, BD, BE, dq, BF, BG, dr, BH, IA, BI, BJ, ge, gf, IB, BK, BL int32
	var BM, BN, bm, gg, BO, BP, BQ, BR, BS, BT, BU, i5, BV, IC, BW, i6 int32
	var BX, J, ID, i7, i8, BY, BZ, B0, B1, i9, B2, B3, B4, G, z, IE int32
	var IF, bn, IG, B5, B6, ds, gh, IH, B7, B8, B9, ja, dt, jb, Ca, Cb int32
	var Cc, Cd, Ce, gi, II, Cf, Cg, du, Ch, Ci, jc, dv, IJ, Cj, Ck, jd int32
	var gj, IK, Cl, Cm, Cn, Co, Cp, bo, gk, Cq, Cr, Cs, Ct, Cu, Cv, Cw int32
	var Cx, je, IL, Cy, Cz, CA, ao, CB, gl, IM, IN, IO, IP, IQ, IR, IS int32
	var IT, CC, IU int32
	gm = 0
	CD = m.G0
	m.G0 = CD - 32
	CE = m.G0
	if CE < gm {
		goto dA
	}
	if 4294967234 <= uint32(l3-65) {
		goto dB
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	IR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IS = m.T0[IR].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, IQ, l1, l2, l3, l4, l5)
	a = m.M
	IT = m.ExcPending
	if IT != 0 {
		goto bj
	}
	CC = IS
dC:
	IU = m.G0
	m.G0 = IU + 32
	return CC
dA:
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l3 != 0 {
		goto dD
	}
dE:
	jf = l3 - 1
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(b+jf))))
	if CF != 115 {
		i = l3
		goto D
	}
	gn = l3 - 2
	CG = int32(*(*uint8)(unsafe.Add(a, uint32(b+gn))))
	switch CG - 101 {
	case 0:
		goto dF
	default:
	case 14:
		i = l3
		goto D
	}
bk:
	i = jf
D:
	dw = i - 2
	jh = b + dw
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(jh))))
	switch CK - 101 {
	case 0:
		goto dG
	default:
		c = i
	case 9:
		goto dH
	}
d:
	bu = c - 1
	if c < 2 {
		goto E
	}
	De = int32(*(*uint8)(unsafe.Add(a, uint32(bu+b))))
	if De != 121 {
		goto E
	}
	Df = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kk = Df - 97
	if int32(1)<<(uint(kk)%32)&1065233 != 0 {
		goto dI
	}
	kl = 0
dJ:
	if kl != 0 {
		goto bl
	}
	if bu == 1 {
		goto E
	}
	gB = b + 1
	km = c - 2
dK:
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	kn = Dg - 97
	if int32(1)<<(uint(kn)%32)&17842449 != 0 {
		goto dL
	}
	ko = 0
dM:
	if ko != 0 {
		goto bl
	}
	kp = 1
	kq = km - kp
	if kq != 0 {
		gB = gB + kp
		km = kq
		goto dK
	}
E:
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(c+b-2))))
	switch Di - 97 {
	case 0:
		goto dN
	default:
	case 2:
		goto dO
	case 4:
		goto dP
	case 6:
		goto dQ
	case 11:
		goto dR
	case 14:
		goto dS
	case 18:
		goto dT
	case 19:
		goto dU
	}
	d = c
a:
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(d+b-2))))
	switch Fs - 97 {
	case 0:
		goto dV
	default:
	case 18:
		goto dW
	case 19:
		goto dX
	case 20:
		goto dY
	case 21:
		goto dZ
	case 25:
		goto d0
	}
	e = d
c:
	g = e - 2
	b5 = b + g
	F4 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	switch F4 - 97 {
	case 0:
		goto d1
	default:
		f = e
	case 2:
		goto d2
	case 4:
		goto d3
	case 8:
		goto d4
	case 11:
		goto d5
	case 13:
		goto d6
	case 14:
		goto d7
	case 18:
		goto d8
	case 19:
		goto d9
	case 20:
		goto ea
	case 21:
		goto eb
	case 25:
		goto ec
	}
b:
	o = f - 1
	AW = b + o
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(AW))))
	if Iq != 101 {
		G = f
		goto G
	}
	bj = 0
	if o <= bj {
		goto ed
	}
	Ir = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	AX = Ir - 97
	if int32(1)<<(uint(AX)%32)&1065233 != 0 {
		goto ee
	}
	AY = 0
ef:
	if AY != 0 {
		iY = bj
		goto H
	}
	dk = 1
	if o == dk {
		dl = dk
		iZ = dk
		goto bm
	}
	f8 = dk
eg:
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(b+f8))))
	AZ = Is - 97
	if int32(1)<<(uint(AZ)%32)&17842449 != 0 {
		goto eh
	}
	A0 = 0
ei:
	if A0 != 0 {
		iY = f8
		goto H
	}
	A1 = f8 + 1
	if o != A1 {
		f8 = A1
		goto eg
	}
	dl = o
	iZ = dk
bm:
	A2 = dl + 1
	if o <= A2 {
		an = bj
		goto h
	}
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+A2))))
	A4 = A3 - 97
	if int32(1)<<(uint(A4)%32)&1065233 != 0 {
		goto ej
	}
	A5 = 0
ek:
	if A5 == 0 {
		goto el
	}
em:
	A6 = dl + 2
	if A6 == o {
		an = bj
		goto h
	}
	f9 = A6
en:
	It = int32(*(*uint8)(unsafe.Add(a, uint32(b+f9))))
	A7 = It - 97
	if 20 < uint32(A7) {
		goto bn
	}
	if int32(1)<<(uint(A7)%32)&1065233 == 0 {
		goto bn
	}
	A8 = f9 + 1
	if o != A8 {
		f9 = A8
		goto en
	}
	an = bj
h:
	if an != 0 {
		goto I
	}
	bl = 0
	if o <= bl {
		goto eo
	}
	Ix = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Bt = Ix - 97
	if int32(1)<<(uint(Bt)%32)&1065233 != 0 {
		goto ep
	}
	Bu = 0
eq:
	if Bu != 0 {
		i3 = bl
		goto J
	}
	do = 1
	if o == do {
		dp = do
		i4 = do
		goto bo
	}
	gc = do
er:
	Iy = int32(*(*uint8)(unsafe.Add(a, uint32(b+gc))))
	Bv = Iy - 97
	if int32(1)<<(uint(Bv)%32)&17842449 != 0 {
		goto es
	}
	Bw = 0
et:
	if Bw != 0 {
		i3 = gc
		goto J
	}
	Bx = gc + 1
	if o != Bx {
		gc = Bx
		goto er
	}
	dp = o
	i4 = do
bo:
	By = dp + 1
	if o <= By {
		J = bl
		goto f
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(b+By))))
	BA = Bz - 97
	if int32(1)<<(uint(BA)%32)&1065233 != 0 {
		goto eu
	}
	BB = 0
ev:
	if BB == 0 {
		goto ew
	}
ex:
	BC = dp + 2
	if BC == o {
		J = bl
		goto f
	}
	gd = BC
ey:
	Iz = int32(*(*uint8)(unsafe.Add(a, uint32(b+gd))))
	BD = Iz - 97
	if 20 < uint32(BD) {
		goto bp
	}
	if int32(1)<<(uint(BD)%32)&1065233 == 0 {
		goto bp
	}
	BE = gd + 1
	if o != BE {
		gd = BE
		goto ey
	}
	J = bl
f:
	if J == 0 {
		G = f
		goto G
	}
	if f < 2 {
		goto I
	}
	ID = int32(*(*uint8)(unsafe.Add(a, uint32(AW-1))))
	if 252 < uint32((ID-122)&255) {
		goto I
	}
	i7 = 0
	i8 = i7
	BY = i7
	BZ = i7
ez:
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(i8+b))))
	B1 = (B0 - 97) & 255
	if uint32(B1) < 21 {
		goto eA
	}
eB:
	i9 = base.B2i32(BZ == 0) | base.B2i32(B0&255 != 121)
eC:
	B2 = 1
	B3 = i9 | BY<<(uint(B2)%32)
	B4 = i8 + B2
	if f-1 != B4 {
		i8 = B4
		BY = B3
		BZ = i9
		goto ez
	}
	if B3&7 == 5 {
		G = f
		goto G
	}
I:
	G = o
G:
	if G < 2 {
		gl = G
		goto K
	}
	z = G - 1
	IE = int32(*(*uint8)(unsafe.Add(a, uint32(b+z))))
	if IE != 108 {
		gl = G
		goto K
	}
	IF = int32(*(*uint8)(unsafe.Add(a, uint32(G+b-2))))
	if IF != 108 {
		gl = G
		goto K
	}
	bn = 0
	if z <= bn {
		goto eD
	}
	IG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B5 = IG - 97
	if int32(1)<<(uint(B5)%32)&1065233 != 0 {
		goto eE
	}
	B6 = 0
eF:
	if B6 != 0 {
		ja = bn
		goto L
	}
	ds = 1
	if z == ds {
		dt = ds
		jb = ds
		goto bq
	}
	gh = ds
eG:
	IH = int32(*(*uint8)(unsafe.Add(a, uint32(b+gh))))
	B7 = IH - 97
	if int32(1)<<(uint(B7)%32)&17842449 != 0 {
		goto eH
	}
	B8 = 0
eI:
	if B8 != 0 {
		ja = gh
		goto L
	}
	B9 = gh + 1
	if z != B9 {
		gh = B9
		goto eG
	}
	dt = z
	jb = ds
bq:
	Ca = dt + 1
	if z <= Ca {
		ao = bn
		goto i
	}
	Cb = int32(*(*uint8)(unsafe.Add(a, uint32(b+Ca))))
	Cc = Cb - 97
	if int32(1)<<(uint(Cc)%32)&1065233 != 0 {
		goto eJ
	}
	Cd = 0
eK:
	if Cd == 0 {
		goto eL
	}
eM:
	Ce = dt + 2
	if Ce == z {
		ao = bn
		goto i
	}
	gi = Ce
eN:
	II = int32(*(*uint8)(unsafe.Add(a, uint32(b+gi))))
	Cf = II - 97
	if 20 < uint32(Cf) {
		goto br
	}
	if int32(1)<<(uint(Cf)%32)&1065233 == 0 {
		goto br
	}
	Cg = gi + 1
	if z != Cg {
		gi = Cg
		goto eN
	}
	ao = bn
i:
	if ao != 0 {
		goto eO
	}
	CB = G
eP:
	gl = CB
K:
	IM = *(*int32)(unsafe.Add(a, uint32(l0)))
	IN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	IO = m.T0[IN].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, IM, l1, b, gl, l4, l5)
	a = m.M
	IP = m.ExcPending
	if IP != 0 {
		goto bj
	}
	CC = IO
	goto dC
dD:
	base.MemoryCopy(m, b, l2, l3)
	goto dE
dF:
	if 5 <= uint32(l3) {
		goto eQ
	}
	if l3 != 4 {
		goto bk
	}
bs:
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(l3+b-3))))
	if CJ == 105 {
		i = gn
		goto D
	}
	goto bk
eQ:
	jg = l3 + b
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(jg-4))))
	if CH != 115 {
		goto bs
	}
	CI = int32(*(*uint8)(unsafe.Add(a, uint32(jg-3))))
	if CI != 115 {
		goto bs
	}
	i = gn
	goto D
F:
	gt = h + b
	F = gt - 2
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	switch jD - 97 {
	case 0:
		goto eR
	case 1:
		goto eS
	default:
	case 8:
		goto eT
	}
j:
	jE = 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt-jE))))
	jF = gu - 97
	if jE<<(uint(jF)%32)&34883857 != 0 {
		goto eU
	}
	jG = 0
eV:
	if jG != 0 {
		goto bt
	}
	if gu != jD {
		goto bt
	}
	c = h - 1
	goto d
dH:
	if uint32(i) < 4 {
		c = i
		goto d
	}
	dA = i - 3
	jx = b + dA
	CU = int32(*(*uint16)(unsafe.Add(a, uint32(jx))))
	CV = int32(*(*uint8)(unsafe.Add(a, uint32(jx+2))))
	if CU^28265|(CV^103) != 0 {
		c = i
		goto d
	}
	CW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jy = CW - 97
	if int32(1)<<(uint(jy)%32)&1065233 != 0 {
		goto eW
	}
	jz = 0
eX:
	if jz != 0 {
		h = dA
		goto F
	}
	if dA == 1 {
		goto eY
	}
	gs = 4
eZ:
	CX = int32(*(*uint8)(unsafe.Add(a, uint32(gs+b-3))))
	jA = CX - 97
	if int32(1)<<(uint(jA)%32)&17842449 != 0 {
		goto e0
	}
	jB = 0
e1:
	if jB != 0 {
		h = dA
		goto F
	}
	jC = gs + 1
	if i != jC {
		gs = jC
		goto eZ
	}
	c = i
	goto d
dG:
	if 4 <= uint32(i) {
		goto e2
	}
	if i != 3 {
		c = 2
		goto d
	}
e3:
	CR = int32(*(*uint16)(unsafe.Add(a, uint32(jh))))
	if CR != 25701 {
		c = i
		goto d
	}
	CS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	js = CS - 97
	if int32(1)<<(uint(js)%32)&1065233 != 0 {
		goto e4
	}
	jt = 0
e5:
	if jt != 0 {
		h = dw
		goto F
	}
	if dw == 1 {
		goto e6
	}
	gr = 3
e7:
	CT = int32(*(*uint8)(unsafe.Add(a, uint32(gr+b-2))))
	ju = CT - 97
	if int32(1)<<(uint(ju)%32)&17842449 != 0 {
		goto e8
	}
	jv = 0
e9:
	if jv != 0 {
		h = dw
		goto F
	}
	jw = gr + 1
	if i != jw {
		gr = jw
		goto e7
	}
	c = i
	goto d
e2:
	bp = i - 3
	gp = b + bp
	CL = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	CM = int32(*(*uint8)(unsafe.Add(a, uint32(gp+2))))
	if CL^25957|(CM^100) != 0 {
		goto e3
	}
	CN = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ji = CN - 97
	if uint32(ji) <= 20 {
		goto fa
	}
fb:
	dx = 1
	if bp == dx {
		dz = dx
		ap = dx
		goto M
	}
	dy = 0
fc:
	CO = int32(*(*uint8)(unsafe.Add(a, uint32(dy+(b+1)))))
	jj = CO - 97
	if int32(1)<<(uint(jj)%32)&17842449 != 0 {
		goto fd
	}
	jk = 0
fe:
	if jk != 0 {
		goto ff
	}
	jl = dy + 1
	if i-4 != jl {
		dy = jl
		goto fc
	}
	dz = dx
	ap = bp
M:
	jm = ap + 1
	if uint32(bp) <= uint32(jm) {
		c = i
		goto d
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(jm+b))))
	jo = jn - 97
	if int32(1)<<(uint(jo)%32)&1065233 != 0 {
		goto fg
	}
	jp = 0
fh:
	if jp == 0 {
		goto fi
	}
fj:
	if ap+2 == bp {
		c = i
		goto d
	}
	gq = ap
fk:
	CP = int32(*(*uint8)(unsafe.Add(a, uint32(gq+(b+2)))))
	jq = CP - 97
	if 20 < uint32(jq) {
		goto N
	}
	if int32(1)<<(uint(jq)%32)&1065233 == 0 {
		goto N
	}
	jr = gq + 1
	if i-5 != jr {
		gq = jr
		goto fk
	}
	c = i
	goto d
fa:
	if int32(1)<<(uint(ji)%32)&1065233 != 0 {
		dz = gm
		ap = 0
		goto M
	}
	goto fb
ff:
	dz = 0
	ap = dy + 1
	goto M
fd:
	jk = base.B2i32(uint32(jj) <= 24)
	goto fe
N:
	CQ = 25957
	*(*uint16)(unsafe.Add(a, uint32(gp))) = uint16(CQ)
	c = i - 1
	goto d
fg:
	jp = base.B2i32(uint32(jo) <= 20)
	goto fh
fi:
	if dz^1|base.B2i32(jn != 121) != 0 {
		goto N
	}
	goto fj
e4:
	jt = base.B2i32(uint32(js) <= 20)
	goto e5
e6:
	c = 3
	goto d
e8:
	jv = base.B2i32(uint32(ju) <= 24)
	goto e9
eW:
	jz = base.B2i32(uint32(jy) <= 20)
	goto eX
eY:
	c = 4
	goto d
e0:
	jB = base.B2i32(uint32(jA) <= 24)
	goto e1
O:
	c = h + 1
	goto d
eT:
	if h < 3 {
		goto j
	}
	C4 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if C4 != 31337 {
		goto j
	}
	C5 = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(C5)
	C6 = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(C6)
	goto O
eS:
	if h < 3 {
		goto j
	}
	C1 = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if C1 != 27746 {
		goto j
	}
	C2 = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(C2)
	C3 = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(C3)
	goto O
eR:
	if h < 3 {
		goto j
	}
	CY = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if CY != 29793 {
		goto j
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(CZ)
	C0 = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(C0)
	goto O
bt:
	aq = 0
	if h <= aq {
		goto fl
	}
	C7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	jH = C7 - 97
	if int32(1)<<(uint(jH)%32)&1065233 != 0 {
		goto fm
	}
	jI = 0
fn:
	if jI != 0 {
		gv = aq
		goto P
	}
	bq = 1
	if h == bq {
		br = bq
		gw = bq
		goto bu
	}
	dB = bq
fo:
	C8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+dB))))
	jJ = C8 - 97
	if int32(1)<<(uint(jJ)%32)&17842449 != 0 {
		goto fp
	}
	jK = 0
fq:
	if jK != 0 {
		gv = dB
		goto P
	}
	jL = dB + 1
	if h != jL {
		dB = jL
		goto fo
	}
	br = h
	gw = bq
bu:
	jM = br + 1
	if h <= jM {
		H = aq
		goto g
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(b+jM))))
	jO = jN - 97
	if int32(1)<<(uint(jO)%32)&1065233 != 0 {
		goto fr
	}
	jP = 0
fs:
	if jP == 0 {
		goto ft
	}
fu:
	jQ = br + 2
	if jQ == h {
		H = aq
		goto g
	}
	dC = jQ
fv:
	C9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+dC))))
	jR = C9 - 97
	if 20 < uint32(jR) {
		goto bv
	}
	if int32(1)<<(uint(jR)%32)&1065233 == 0 {
		goto bv
	}
	jS = dC + 1
	if h != jS {
		dC = jS
		goto fv
	}
	H = aq
g:
	if H == 0 {
		goto fw
	}
	if h <= 0 {
		goto fx
	}
	if 252 < uint32((gu-122)&255) {
		goto fy
	}
	kc = 0
	gz = kc
	kd = kc
	ke = gm
fz:
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(gz+b))))
	kg = (kf - 97) & 255
	if uint32(kg) < 21 {
		goto fA
	}
fB:
	gA = base.B2i32(ke == 0) | base.B2i32(kf&255 != 121)
fC:
	kh = 1
	ki = gA | kd<<(uint(kh)%32)
	kj = gz + kh
	if h != kj {
		gz = kj
		kd = ki
		ke = gA
		goto fz
	}
	if ki&7 != 5 {
		goto fD
	}
	Dd = 101
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(Dd)
	c = h + 1
	goto d
eU:
	jG = base.B2i32(uint32(jF) <= 25)
	goto eV
P:
	br = gv
	gw = 0
	goto bu
fl:
	gv = aq
	goto P
fm:
	jI = base.B2i32(uint32(jH) <= 20)
	goto fn
fp:
	jK = base.B2i32(uint32(jJ) <= 24)
	goto fq
bw:
	jT = bs + 2
	jU = b + jT
	bt = h - jT
	if bt <= 0 {
		goto fE
	}
	jV = 0
	Da = int32(*(*uint8)(unsafe.Add(a, uint32(jU))))
	jW = Da - 97
	if int32(1)<<(uint(jW)%32)&17842449 != 0 {
		goto fF
	}
	jX = jV
fG:
	if jX == 0 {
		goto fH
	}
	j1 = jV
fI:
	ar = j1
	dF = 0
Q:
	j2 = ar + 1
	if bt <= j2 {
		H = 1
		goto g
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(jU+j2))))
	j4 = j3 - 97
	if int32(1)<<(uint(j4)%32)&1065233 != 0 {
		goto fJ
	}
	j5 = 0
fK:
	if j5 == 0 {
		goto fL
	}
fM:
	if ar+2 == bt {
		H = 1
		goto g
	}
	j7 = ar + bs + 4
	j8 = j7 - h
	gx = b + j7
fN:
	j9 = 0
	Dc = int32(*(*uint8)(unsafe.Add(a, uint32(gx))))
	ka = Dc - 97
	if 20 < uint32(ka) {
		H = j9
		goto g
	}
	if int32(1)<<(uint(ka)%32)&1065233 == 0 {
		H = j9
		goto g
	}
	gy = 1
	kb = j8 + gy
	if kb != 0 {
		j8 = kb
		gx = gx + gy
		goto fN
	}
	H = gy
	goto g
fr:
	jP = base.B2i32(uint32(jO) <= 20)
	goto fs
ft:
	if gw^1|base.B2i32(jN != 121) != 0 {
		bs = br
		goto bw
	}
	goto fu
fO:
	bs = dC - 1
	goto bw
bv:
	goto fO
fE:
	ar = 0
	dF = 1
	goto Q
fF:
	jX = base.B2i32(uint32(jW) <= 24)
	goto fG
fH:
	dD = 1
	if bt == dD {
		ar = dD
		dF = dD
		goto Q
	}
	dE = 3
fP:
	Db = int32(*(*uint8)(unsafe.Add(a, uint32(dE+(b+bs)))))
	jY = Db - 97
	if int32(1)<<(uint(jY)%32)&17842449 != 0 {
		goto fQ
	}
	jZ = 0
fR:
	if jZ != 0 {
		goto fS
	}
	j0 = dE + 1
	if h-bs != j0 {
		dE = j0
		goto fP
	}
	ar = bt
	dF = dD
	goto Q
fS:
	j1 = dE - 2
	goto fI
fQ:
	jZ = base.B2i32(uint32(jY) <= 24)
	goto fR
fJ:
	j5 = base.B2i32(uint32(j4) <= 20)
	goto fK
fL:
	j6 = 0
	if base.B2i32(dF == j6)|base.B2i32(j3 != 121) != 0 {
		H = j6
		goto g
	}
	goto fM
fw:
	c = h
	goto d
fx:
	c = h
	goto d
fy:
	c = h
	goto d
fA:
	if int32(base.Ui32(int32(1065233))>>(uint(kg)%32))&1 != 0 {
		gA = 0
		goto fC
	}
	goto fB
fD:
	c = h
	goto d
bl:
	Dh = 105
	*(*uint8)(unsafe.Add(a, uint32(c+b-1))) = uint8(Dh)
	goto E
dI:
	kl = base.B2i32(uint32(kk) <= 20)
	goto dJ
dL:
	ko = base.B2i32(uint32(kn) <= 24)
	goto dM
dU:
	if c < 6 {
		goto fT
	}
	D = c - 5
	az = b + D
	E8 = *(*int32)(unsafe.Add(a, uint32(az)))
	oP = az + 4
	E9 = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if E8^1953066081|(E9^105) == 0 {
		goto fU
	}
	Fe = *(*int32)(unsafe.Add(a, uint32(az)))
	Ff = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	if Fe^1953068649|(Ff^105) == 0 {
		goto fV
	}
	pi = 6
	if c == pi {
		d = pi
		goto a
	}
	T = c - 6
	ew = b + T
	Fl = *(*int32)(unsafe.Add(a, uint32(ew)))
	Fm = int32(*(*uint16)(unsafe.Add(a, uint32(ew+4))))
	if Fl^1768712546|(Fm^26996) != 0 {
		goto fW
	}
	pj = 0
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pk = Fn - 97
	if int32(1)<<(uint(pk)%32)&1065233 != 0 {
		goto fX
	}
	pl = pj
fY:
	if pl != 0 {
		pp = pj
		goto bx
	}
	bY = 1
	if T == bY {
		bZ = bY
		hd = bY
		goto by
	}
	ex = bY
fZ:
	Fo = int32(*(*uint8)(unsafe.Add(a, uint32(b+ex))))
	pm = Fo - 97
	if int32(1)<<(uint(pm)%32)&17842449 != 0 {
		goto f0
	}
	pn = 0
f1:
	if pn != 0 {
		pp = ex
		goto bx
	}
	po = ex + 1
	if T != po {
		ex = po
		goto fZ
	}
	bZ = T
	hd = bY
by:
	pq = bZ + 1
	if uint32(T) <= uint32(pq) {
		goto bz
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(b+pq))))
	ps = pr - 97
	if int32(1)<<(uint(ps)%32)&1065233 != 0 {
		goto f2
	}
	pt = 0
f3:
	if pt == 0 {
		goto f4
	}
f5:
	pu = bZ + 2
	if pu == T {
		goto bz
	}
	pv = 1
	he = b + pu
	pw = T - bZ - 2
f6:
	Fp = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	px = Fp - 97
	if 20 < uint32(px) {
		ey = pv
		goto R
	}
	if int32(1)<<(uint(px)%32)&1065233 == 0 {
		ey = pv
		goto R
	}
	py = 1
	pz = pw - py
	if pz != 0 {
		he = he + py
		pw = pz
		goto f6
	}
bz:
	ey = 0
R:
	if ey == 0 {
		goto f7
	}
	Fq = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(ew)+2)) = uint8(Fq)
	Fr = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(ew))) = uint16(Fr)
	d = c - 3
	goto a
dT:
	if c < 6 {
		goto f8
	}
	bP = c - 5
	g2 = b + bP
	EH = *(*int32)(unsafe.Add(a, uint32(g2)))
	EI = int32(*(*uint8)(unsafe.Add(a, uint32(g2+4))))
	if EH^1936288865|(EI^109) == 0 {
		goto f9
	}
	if uint32(c) < 8 {
		goto ga
	}
	p = c - 7
	C = b + p
	EN = *(*int32)(unsafe.Add(a, uint32(C)))
	nZ = C + 3
	EO = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if EN^1852143209|(EO^1936942446) == 0 {
		goto gb
	}
	EU = *(*int32)(unsafe.Add(a, uint32(C)))
	EV = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if EU^1852601702|(EV^1936942446) == 0 {
		goto gc
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(C)))
	E2 = *(*int32)(unsafe.Add(a, uint32(C+3)))
	if E1^1853060463|(E2^1936942446) != 0 {
		goto gd
	}
	oy = 0
	E3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oz = E3 - 97
	if int32(1)<<(uint(oz)%32)&1065233 != 0 {
		goto ge
	}
	oA = oy
gf:
	if oA != 0 {
		oE = oy
		goto bA
	}
	bU = 1
	if p == bU {
		bV = bU
		g8 = bU
		goto bB
	}
	ep = bU
gg:
	E4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+ep))))
	oB = E4 - 97
	if int32(1)<<(uint(oB)%32)&17842449 != 0 {
		goto gh
	}
	oC = 0
gi:
	if oC != 0 {
		oE = ep
		goto bA
	}
	oD = ep + 1
	if p != oD {
		ep = oD
		goto gg
	}
	bV = p
	g8 = bU
bB:
	oF = bV + 1
	if uint32(p) <= uint32(oF) {
		goto bC
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(b+oF))))
	oH = oG - 97
	if int32(1)<<(uint(oH)%32)&1065233 != 0 {
		goto gj
	}
	oI = 0
gk:
	if oI == 0 {
		goto gl
	}
gm:
	oJ = bV + 2
	if oJ == p {
		goto bC
	}
	oK = 1
	g9 = b + oJ
	oL = p - bV - 2
gn:
	E5 = int32(*(*uint8)(unsafe.Add(a, uint32(g9))))
	oM = E5 - 97
	if 20 < uint32(oM) {
		eq = oK
		goto S
	}
	if int32(1)<<(uint(oM)%32)&1065233 == 0 {
		eq = oK
		goto S
	}
	oN = 1
	oO = oL - oN
	if oO != 0 {
		g9 = g9 + oN
		oL = oO
		goto gn
	}
bC:
	eq = 0
S:
	if eq == 0 {
		goto gp
	}
	E6 = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(E6)
	E7 = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(E7)
	d = c - 4
	goto a
dS:
	if 8 <= c {
		goto gq
	}
	if c < 6 {
		goto gr
	}
gs:
	R = c - 5
	ed = b + R
	Eu = *(*int32)(unsafe.Add(a, uint32(ed)))
	Ev = int32(*(*uint8)(unsafe.Add(a, uint32(ed+4))))
	if Eu^1869182049|(Ev^110) != 0 {
		goto bD
	}
	ng = 0
	Ew = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nh = Ew - 97
	if int32(1)<<(uint(nh)%32)&1065233 != 0 {
		goto gt
	}
	ni = ng
gu:
	if ni != 0 {
		nm = ng
		goto bE
	}
	bL = 1
	if R == bL {
		bM = bL
		gX = bL
		goto bF
	}
	ee = bL
gv:
	Ex = int32(*(*uint8)(unsafe.Add(a, uint32(b+ee))))
	nj = Ex - 97
	if int32(1)<<(uint(nj)%32)&17842449 != 0 {
		goto gw
	}
	nk = 0
gx:
	if nk != 0 {
		nm = ee
		goto bE
	}
	nl = ee + 1
	if R != nl {
		ee = nl
		goto gv
	}
	bM = R
	gX = bL
bF:
	nn = bM + 1
	if uint32(R) <= uint32(nn) {
		goto bG
	}
	no = int32(*(*uint8)(unsafe.Add(a, uint32(b+nn))))
	np = no - 97
	if int32(1)<<(uint(np)%32)&1065233 != 0 {
		goto gy
	}
	nq = 0
gz:
	if nq == 0 {
		goto gA
	}
gB:
	nr = bM + 2
	if nr == R {
		goto bG
	}
	ns = 1
	gY = b + nr
	nt = R - bM - 2
gC:
	Ey = int32(*(*uint8)(unsafe.Add(a, uint32(gY))))
	nu = Ey - 97
	if 20 < uint32(nu) {
		ef = ns
		goto T
	}
	if int32(1)<<(uint(nu)%32)&1065233 == 0 {
		ef = ns
		goto T
	}
	nv = 1
	nw = nt - nv
	if nw != 0 {
		gY = gY + nv
		nt = nw
		goto gC
	}
bG:
	ef = 0
T:
	if ef == 0 {
		goto gD
	}
	Ez = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(ed)+2)) = uint8(Ez)
	EA = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(EA)
	d = c - 2
	goto a
dR:
	if c < 4 {
		goto gE
	}
	B = c - 3
	I = b + B
	DP = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	DQ = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if DP^27746|(DQ^105) == 0 {
		goto gF
	}
	if c == 4 {
		goto bH
	}
	Q = c - 4
	lS = b + Q
	DW = *(*int32)(unsafe.Add(a, uint32(lS)))
	if DW == 1768713313 {
		goto gG
	}
	if uint32(c) < 6 {
		goto bH
	}
	r = c - 5
	K = b + r
	D1 = *(*int32)(unsafe.Add(a, uint32(K)))
	D2 = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if D1^1819569765|(D2^105) != 0 {
		goto gH
	}
	mg = 0
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mh = D3 - 97
	if int32(1)<<(uint(mh)%32)&1065233 != 0 {
		goto gI
	}
	mi = mg
gJ:
	if mi != 0 {
		mm = mg
		goto bI
	}
	bE = 1
	if r == bE {
		bF = bE
		gQ = bE
		goto bJ
	}
	d3 = bE
gK:
	D4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+d3))))
	mj = D4 - 97
	if int32(1)<<(uint(mj)%32)&17842449 != 0 {
		goto gL
	}
	mk = 0
gM:
	if mk != 0 {
		mm = d3
		goto bI
	}
	ml = d3 + 1
	if r != ml {
		d3 = ml
		goto gK
	}
	bF = r
	gQ = bE
bJ:
	mn = bF + 1
	if uint32(r) <= uint32(mn) {
		goto bK
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b+mn))))
	mp = mo - 97
	if int32(1)<<(uint(mp)%32)&1065233 != 0 {
		goto gN
	}
	mq = 0
gO:
	if mq == 0 {
		goto gP
	}
gQ:
	mr = bF + 2
	if mr == r {
		goto bK
	}
	ms = 1
	gR = b + mr
	mt = r - bF - 2
gR:
	D5 = int32(*(*uint8)(unsafe.Add(a, uint32(gR))))
	mu = D5 - 97
	if 20 < uint32(mu) {
		d4 = ms
		goto U
	}
	if int32(1)<<(uint(mu)%32)&1065233 == 0 {
		d4 = ms
		goto U
	}
	mv = 1
	mw = mt - mv
	if mw != 0 {
		gR = gR + mv
		mt = mw
		goto gR
	}
bK:
	d4 = 0
U:
	if d4 == 0 {
		goto gS
	}
	D6 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(D6)
	D7 = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(D7)
	d = c - 2
	goto a
dQ:
	if c < 5 {
		goto gT
	}
	bB = c - 4
	gL = b + bB
	DJ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if DJ != 1768386412 {
		goto gU
	}
	DK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lw = DK - 97
	if uint32(lw) <= 20 {
		goto gV
	}
gW:
	dV = 1
	if bB == dV {
		dX = dV
		av = dV
		goto V
	}
	dW = 0
gX:
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(dW+(b+1)))))
	ly = DL - 97
	if int32(1)<<(uint(ly)%32)&17842449 != 0 {
		goto gY
	}
	lz = 0
gZ:
	if lz != 0 {
		goto g0
	}
	lA = dW + 1
	if c-5 != lA {
		dW = lA
		goto gX
	}
	dX = dV
	av = bB
V:
	lB = av + 1
	if uint32(bB) <= uint32(lB) {
		goto g1
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(b+lB))))
	lD = lC - 97
	if int32(1)<<(uint(lD)%32)&1065233 != 0 {
		goto g2
	}
	lE = 0
g3:
	if lE == 0 {
		goto g4
	}
g5:
	if bB == av+2 {
		goto g6
	}
	gM = av
g7:
	DM = int32(*(*uint8)(unsafe.Add(a, uint32(gM+(b+2)))))
	lF = DM - 97
	if 20 < uint32(lF) {
		goto W
	}
	if int32(1)<<(uint(lF)%32)&1065233 == 0 {
		goto W
	}
	lG = gM + 1
	if c-6 != lG {
		gM = lG
		goto g7
	}
	d = c
	goto a
dP:
	if c < 5 {
		goto g8
	}
	bA = c - 4
	gJ = b + bA
	DD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if DD != 1919253097 {
		goto g9
	}
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ll = DE - 97
	if uint32(ll) <= 20 {
		goto ha
	}
hb:
	dS = 1
	if bA == dS {
		dU = dS
		au = dS
		goto X
	}
	dT = 0
hc:
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(dT+(b+1)))))
	ln = DF - 97
	if int32(1)<<(uint(ln)%32)&17842449 != 0 {
		goto hd
	}
	lo = 0
he:
	if lo != 0 {
		goto hf
	}
	lp = dT + 1
	if c-5 != lp {
		dT = lp
		goto hc
	}
	dU = dS
	au = bA
X:
	lq = au + 1
	if uint32(bA) <= uint32(lq) {
		goto hg
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(b+lq))))
	ls = lr - 97
	if int32(1)<<(uint(ls)%32)&1065233 != 0 {
		goto hh
	}
	lt = 0
hi:
	if lt == 0 {
		goto hj
	}
hk:
	if bA == au+2 {
		goto hl
	}
	gK = au
hm:
	DG = int32(*(*uint8)(unsafe.Add(a, uint32(gK+(b+2)))))
	lu = DG - 97
	if 20 < uint32(lu) {
		goto Y
	}
	if int32(1)<<(uint(lu)%32)&1065233 == 0 {
		goto Y
	}
	lv = gK + 1
	if c-6 != lv {
		gK = lv
		goto hm
	}
	d = c
	goto a
dO:
	if c < 5 {
		goto hn
	}
	A = c - 4
	dM = b + A
	Dv = *(*int32)(unsafe.Add(a, uint32(dM)))
	if Dv == 1768124005 {
		goto ho
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(dM)))
	if Dz != 1768124001 {
		goto hp
	}
	k4 = 0
	DA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k5 = DA - 97
	if int32(1)<<(uint(k5)%32)&1065233 != 0 {
		goto hq
	}
	k6 = k4
hr:
	if k6 != 0 {
		la = k4
		goto bL
	}
	by = 1
	if A == by {
		bz = by
		gH = by
		goto bM
	}
	dQ = by
hs:
	DB = int32(*(*uint8)(unsafe.Add(a, uint32(b+dQ))))
	k7 = DB - 97
	if int32(1)<<(uint(k7)%32)&17842449 != 0 {
		goto ht
	}
	k8 = 0
hu:
	if k8 != 0 {
		la = dQ
		goto bL
	}
	k9 = dQ + 1
	if A != k9 {
		dQ = k9
		goto hs
	}
	bz = A
	gH = by
bM:
	lb = bz + 1
	if uint32(A) <= uint32(lb) {
		goto bN
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(b+lb))))
	ld = lc - 97
	if int32(1)<<(uint(ld)%32)&1065233 != 0 {
		goto hv
	}
	le = 0
hw:
	if le == 0 {
		goto hx
	}
hy:
	lf = bz + 2
	if lf == A {
		goto bN
	}
	lg = 1
	gI = b + lf
	lh = A - bz - 2
hz:
	DC = int32(*(*uint8)(unsafe.Add(a, uint32(gI))))
	li = DC - 97
	if 20 < uint32(li) {
		dR = lg
		goto Z
	}
	if int32(1)<<(uint(li)%32)&1065233 == 0 {
		dR = lg
		goto Z
	}
	lj = 1
	lk = lh - lj
	if lk != 0 {
		gI = gI + lj
		lh = lk
		goto hz
	}
bN:
	dR = 0
Z:
	if dR == 0 {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = 1701015137
	d = c
	goto a
dN:
	if 8 <= c {
		goto hB
	}
	if c != 7 {
		d = c
		goto a
	}
hC:
	P = c - 6
	gD = b + P
	Dq = *(*int32)(unsafe.Add(a, uint32(gD)))
	Dr = int32(*(*uint16)(unsafe.Add(a, uint32(gD+4))))
	if Dq^1852795252|(Dr^27745) != 0 {
		goto hD
	}
	kC = 0
	Ds = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kD = Ds - 97
	if int32(1)<<(uint(kD)%32)&1065233 != 0 {
		goto hE
	}
	kE = kC
hF:
	if kE != 0 {
		kI = kC
		goto bO
	}
	bw = 1
	if P == bw {
		bx = bw
		gE = bw
		goto bP
	}
	dK = bw
hG:
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(b+dK))))
	kF = Dt - 97
	if int32(1)<<(uint(kF)%32)&17842449 != 0 {
		goto hH
	}
	kG = 0
hI:
	if kG != 0 {
		kI = dK
		goto bO
	}
	kH = dK + 1
	if P != kH {
		dK = kH
		goto hG
	}
	bx = P
	gE = bw
bP:
	kJ = bx + 1
	if uint32(P) <= uint32(kJ) {
		goto bQ
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b+kJ))))
	kL = kK - 97
	if int32(1)<<(uint(kL)%32)&1065233 != 0 {
		goto hJ
	}
	kM = 0
hK:
	if kM == 0 {
		goto hL
	}
hM:
	kN = bx + 2
	if kN == P {
		goto bQ
	}
	kO = 1
	gF = b + kN
	kP = P - bx - 2
hN:
	Du = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	kQ = Du - 97
	if 20 < uint32(kQ) {
		dL = kO
		goto aa
	}
	if int32(1)<<(uint(kQ)%32)&1065233 == 0 {
		dL = kO
		goto aa
	}
	kR = 1
	kS = kP - kR
	if kS != 0 {
		gF = gF + kR
		kP = kS
		goto hN
	}
bQ:
	dL = 0
aa:
	if dL == 0 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = 1852795252
	d = c - 2
	goto a
hB:
	bv = c - 7
	dG = b + bv
	Dj = *(*int32)(unsafe.Add(a, uint32(dG)))
	Dk = *(*int32)(unsafe.Add(a, uint32(dG+3)))
	if Dj^1869182049|(Dk^1818324591) != 0 {
		goto hC
	}
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kr = Dl - 97
	if uint32(kr) <= 20 {
		goto hP
	}
hQ:
	dH = 1
	if bv == dH {
		dJ = dH
		as = dH
		goto ab
	}
	dI = 0
hR:
	Dm = int32(*(*uint8)(unsafe.Add(a, uint32(dI+(b+1)))))
	kt = Dm - 97
	if int32(1)<<(uint(kt)%32)&17842449 != 0 {
		goto hS
	}
	ku = 0
hT:
	if ku != 0 {
		goto hU
	}
	kv = dI + 1
	if c-8 != kv {
		dI = kv
		goto hR
	}
	dJ = dH
	as = bv
ab:
	kw = as + 1
	if uint32(bv) <= uint32(kw) {
		goto hV
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(kw+b))))
	ky = kx - 97
	if int32(1)<<(uint(ky)%32)&1065233 != 0 {
		goto hW
	}
	kz = 0
hX:
	if kz == 0 {
		goto hY
	}
hZ:
	if bv == as+2 {
		goto h0
	}
	gC = as
h1:
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(gC+(b+2)))))
	kA = Dn - 97
	if 20 < uint32(kA) {
		goto ac
	}
	if int32(1)<<(uint(kA)%32)&1065233 == 0 {
		goto ac
	}
	kB = gC + 1
	if c-9 != kB {
		gC = kB
		goto h1
	}
	d = c
	goto a
hP:
	ks = 0
	if int32(1)<<(uint(kr)%32)&1065233 != 0 {
		dJ = ks
		as = ks
		goto ab
	}
	goto hQ
hU:
	dJ = 0
	as = dI + 1
	goto ab
hS:
	ku = base.B2i32(uint32(kt) <= 24)
	goto hT
hV:
	d = c
	goto a
ac:
	Do = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(dG)+2)) = uint8(Do)
	Dp = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(dG))) = uint16(Dp)
	d = c - 4
	goto a
hW:
	kz = base.B2i32(uint32(ky) <= 20)
	goto hX
hY:
	if dJ^1|base.B2i32(kx != 121) != 0 {
		goto ac
	}
	goto hZ
h0:
	d = c
	goto a
hD:
	d = c
	goto a
bO:
	bx = kI
	gE = 0
	goto bP
hE:
	kE = base.B2i32(uint32(kD) <= 20)
	goto hF
hH:
	kG = base.B2i32(uint32(kF) <= 24)
	goto hI
hJ:
	kM = base.B2i32(uint32(kL) <= 20)
	goto hK
hL:
	if base.B2i32(gE == 0)|base.B2i32(kK != 121) != 0 {
		dL = 1
		goto aa
	}
	goto hM
hO:
	d = c
	goto a
hn:
	d = c
	goto a
ho:
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	kT = Dw - 97
	if uint32(kT) <= 20 {
		goto h2
	}
h3:
	dN = 1
	if A == dN {
		dP = dN
		at = dN
		goto ad
	}
	dO = 0
h4:
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(dO+(b+1)))))
	kV = Dx - 97
	if int32(1)<<(uint(kV)%32)&17842449 != 0 {
		goto h5
	}
	kW = 0
h6:
	if kW != 0 {
		goto h7
	}
	kX = dO + 1
	if c-5 != kX {
		dO = kX
		goto h4
	}
	dP = dN
	at = A
ad:
	kY = at + 1
	if uint32(A) <= uint32(kY) {
		goto h8
	}
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY+b))))
	k0 = kZ - 97
	if int32(1)<<(uint(k0)%32)&1065233 != 0 {
		goto h9
	}
	k1 = 0
ia:
	if k1 == 0 {
		goto ib
	}
ic:
	if A == at+2 {
		goto id
	}
	gG = at
ie:
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(gG+(b+2)))))
	k2 = Dy - 97
	if 20 < uint32(k2) {
		goto ae
	}
	if int32(1)<<(uint(k2)%32)&1065233 == 0 {
		goto ae
	}
	k3 = gG + 1
	if c-6 != k3 {
		gG = k3
		goto ie
	}
	d = c
	goto a
h2:
	kU = 0
	if int32(1)<<(uint(kT)%32)&1065233 != 0 {
		dP = kU
		at = kU
		goto ad
	}
	goto h3
h7:
	dP = 0
	at = dO + 1
	goto ad
h5:
	kW = base.B2i32(uint32(kV) <= 24)
	goto h6
h8:
	d = c
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(dM))) = 1701015141
	d = c
	goto a
h9:
	k1 = base.B2i32(uint32(k0) <= 20)
	goto ia
ib:
	if dP^1|base.B2i32(kZ != 121) != 0 {
		goto ae
	}
	goto ic
id:
	d = c
	goto a
hp:
	d = c
	goto a
bL:
	bz = la
	gH = 0
	goto bM
hq:
	k6 = base.B2i32(uint32(k5) <= 20)
	goto hr
ht:
	k8 = base.B2i32(uint32(k7) <= 24)
	goto hu
hv:
	le = base.B2i32(uint32(ld) <= 20)
	goto hw
hx:
	if base.B2i32(gH == 0)|base.B2i32(lc != 121) != 0 {
		dR = 1
		goto Z
	}
	goto hy
hA:
	d = c
	goto a
g8:
	d = c
	goto a
g9:
	d = c
	goto a
ha:
	lm = 0
	if int32(1)<<(uint(ll)%32)&1065233 != 0 {
		dU = lm
		au = lm
		goto X
	}
	goto hb
hf:
	dU = 0
	au = dT + 1
	goto X
hd:
	lo = base.B2i32(uint32(ln) <= 24)
	goto he
hg:
	d = c
	goto a
Y:
	DH = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(gJ)+2)) = uint8(DH)
	DI = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(gJ))) = uint16(DI)
	d = bu
	goto a
hh:
	lt = base.B2i32(uint32(ls) <= 20)
	goto hi
hj:
	if dU^1|base.B2i32(lr != 121) != 0 {
		goto Y
	}
	goto hk
hl:
	d = c
	goto a
gT:
	d = c
	goto a
gU:
	d = c
	goto a
gV:
	lx = 0
	if int32(1)<<(uint(lw)%32)&1065233 != 0 {
		dX = lx
		av = lx
		goto V
	}
	goto gW
g0:
	dX = 0
	av = dW + 1
	goto V
gY:
	lz = base.B2i32(uint32(ly) <= 24)
	goto gZ
g1:
	d = c
	goto a
W:
	DN = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	*(*uint8)(unsafe.Add(a, uint32(gL)+2)) = uint8(DN)
	DO = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(gL))) = uint16(DO)
	d = bu
	goto a
g2:
	lE = base.B2i32(uint32(lD) <= 20)
	goto g3
g4:
	if dX^1|base.B2i32(lC != 121) != 0 {
		goto W
	}
	goto g5
g6:
	d = c
	goto a
gE:
	d = c
	goto a
gF:
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lH = DR - 97
	if uint32(lH) <= 20 {
		goto ig
	}
ih:
	dY = 1
	if B == dY {
		d0 = dY
		aw = dY
		goto af
	}
	dZ = 0
ii:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(dZ+(b+1)))))
	lJ = DS - 97
	if int32(1)<<(uint(lJ)%32)&17842449 != 0 {
		goto ij
	}
	lK = 0
ik:
	if lK != 0 {
		goto il
	}
	lL = dZ + 1
	if c-4 != lL {
		dZ = lL
		goto ii
	}
	d0 = dY
	aw = B
af:
	lM = aw + 1
	if uint32(B) <= uint32(lM) {
		goto im
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(b+lM))))
	lO = lN - 97
	if int32(1)<<(uint(lO)%32)&1065233 != 0 {
		goto in
	}
	lP = 0
io:
	if lP == 0 {
		goto ip
	}
iq:
	if B == aw+2 {
		goto ir
	}
	gN = aw
is:
	DT = int32(*(*uint8)(unsafe.Add(a, uint32(gN+(b+2)))))
	lQ = DT - 97
	if 20 < uint32(lQ) {
		goto ag
	}
	if int32(1)<<(uint(lQ)%32)&1065233 == 0 {
		goto ag
	}
	lR = gN + 1
	if c-5 != lR {
		gN = lR
		goto is
	}
	d = c
	goto a
ig:
	lI = 0
	if int32(1)<<(uint(lH)%32)&1065233 != 0 {
		d0 = lI
		aw = lI
		goto af
	}
	goto ih
il:
	d0 = 0
	aw = dZ + 1
	goto af
ij:
	lK = base.B2i32(uint32(lJ) <= 24)
	goto ik
im:
	d = c
	goto a
ag:
	DU = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(DU)
	DV = int32(*(*uint16)(unsafe.Add(a, _consts[34])))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(DV)
	d = c
	goto a
in:
	lP = base.B2i32(uint32(lO) <= 20)
	goto io
ip:
	if d0^1|base.B2i32(lN != 121) != 0 {
		goto ag
	}
	goto iq
ir:
	d = c
	goto a
it:
	Eg = *(*int32)(unsafe.Add(a, uint32(K)))
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(K+4))))
	if Eg^1819506031|(Eh^105) != 0 {
		goto iu
	}
	mO = 0
	Ei = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	mP = Ei - 97
	if int32(1)<<(uint(mP)%32)&1065233 != 0 {
		goto iv
	}
	mQ = mO
iw:
	if mQ != 0 {
		mU = mO
		goto bR
	}
	bI = 1
	if r == bI {
		bJ = bI
		gU = bI
		goto bS
	}
	d7 = bI
ix:
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(b+d7))))
	mR = Ej - 97
	if int32(1)<<(uint(mR)%32)&17842449 != 0 {
		goto iy
	}
	mS = 0
iz:
	if mS != 0 {
		mU = d7
		goto bR
	}
	mT = d7 + 1
	if r != mT {
		d7 = mT
		goto ix
	}
	bJ = r
	gU = bI
bS:
	mV = bJ + 1
	if uint32(r) <= uint32(mV) {
		goto bT
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(b+mV))))
	mX = mW - 97
	if int32(1)<<(uint(mX)%32)&1065233 != 0 {
		goto iA
	}
	mY = 0
iB:
	if mY == 0 {
		goto iC
	}
iD:
	mZ = bJ + 2
	if mZ == r {
		goto bT
	}
	m0 = 1
	gV = b + mZ
	m1 = r - bJ - 2
iE:
	Ek = int32(*(*uint8)(unsafe.Add(a, uint32(gV))))
	m2 = Ek - 97
	if 20 < uint32(m2) {
		d8 = m0
		goto ah
	}
	if int32(1)<<(uint(m2)%32)&1065233 == 0 {
		d8 = m0
		goto ah
	}
	m3 = 1
	m4 = m1 - m3
	if m4 != 0 {
		gV = gV + m3
		m1 = m4
		goto iE
	}
bT:
	d8 = 0
ah:
	if d8 == 0 {
		goto iF
	}
	El = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(El)
	Em = int32(*(*uint16)(unsafe.Add(a, _consts[38])))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(Em)
	d = c - 2
	goto a
bU:
	mx = 0
	Ec = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	my = Ec - 97
	if int32(1)<<(uint(my)%32)&1065233 != 0 {
		goto iG
	}
	mz = mx
iH:
	if mz != 0 {
		mD = mx
		goto bV
	}
	bG = 1
	if B == bG {
		bH = bG
		gS = bG
		goto bW
	}
	d5 = bG
iI:
	Ed = int32(*(*uint8)(unsafe.Add(a, uint32(b+d5))))
	mA = Ed - 97
	if int32(1)<<(uint(mA)%32)&17842449 != 0 {
		goto iJ
	}
	mB = 0
iK:
	if mB != 0 {
		mD = d5
		goto bV
	}
	mC = d5 + 1
	if B != mC {
		d5 = mC
		goto iI
	}
	bH = B
	gS = bG
bW:
	mE = bH + 1
	if uint32(B) <= uint32(mE) {
		goto bX
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(b+mE))))
	mG = mF - 97
	if int32(1)<<(uint(mG)%32)&1065233 != 0 {
		goto iL
	}
	mH = 0
iM:
	if mH == 0 {
		goto iN
	}
iO:
	mI = bH + 2
	if mI == B {
		goto bX
	}
	mJ = 1
	gT = b + mI
	mK = B - bH - 2
iP:
	Ee = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	mL = Ee - 97
	if 20 < uint32(mL) {
		d6 = mJ
		goto ai
	}
	if int32(1)<<(uint(mL)%32)&1065233 == 0 {
		d6 = mJ
		goto ai
	}
	mM = 1
	mN = mK - mM
	if mN != 0 {
		gT = gT + mM
		mK = mN
		goto iP
	}
bX:
	d6 = 0
ai:
	if d6 == 0 {
		goto iQ
	}
	Ef = 101
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(Ef)
	d = c - 2
	goto a
gH:
	Ea = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	Eb = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if Ea^27749|(Eb^105) != 0 {
		goto it
	}
	goto bU
bH:
	D8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(I+2))))
	if D8^27749|(D9^105) == 0 {
		goto bU
	}
	d = c
	goto a
gG:
	lT = 0
	DX = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	lU = DX - 97
	if int32(1)<<(uint(lU)%32)&1065233 != 0 {
		goto iR
	}
	lV = lT
iS:
	if lV != 0 {
		lZ = lT
		goto bY
	}
	bC = 1
	if Q == bC {
		bD = bC
		gO = bC
		goto bZ
	}
	d1 = bC
iT:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(b+d1))))
	lW = DY - 97
	if int32(1)<<(uint(lW)%32)&17842449 != 0 {
		goto iU
	}
	lX = 0
iV:
	if lX != 0 {
		lZ = d1
		goto bY
	}
	lY = d1 + 1
	if Q != lY {
		d1 = lY
		goto iT
	}
	bD = Q
	gO = bC
bZ:
	l6 = bD + 1
	if uint32(Q) <= uint32(l6) {
		goto b0
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+l6))))
	l8 = l7 - 97
	if int32(1)<<(uint(l8)%32)&1065233 != 0 {
		goto iW
	}
	l9 = 0
iX:
	if l9 == 0 {
		goto iY
	}
iZ:
	ma = bD + 2
	if ma == Q {
		goto b0
	}
	mb = 1
	gP = b + ma
	mc = Q - bD - 2
i0:
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(gP))))
	md = DZ - 97
	if 20 < uint32(md) {
		d2 = mb
		goto aj
	}
	if int32(1)<<(uint(md)%32)&1065233 == 0 {
		d2 = mb
		goto aj
	}
	me = 1
	mf = mc - me
	if mf != 0 {
		gP = gP + me
		mc = mf
		goto i0
	}
b0:
	d2 = 0
aj:
	if d2 == 0 {
		goto i1
	}
	D0 = 27745
	*(*uint16)(unsafe.Add(a, uint32(lS))) = uint16(D0)
	d = c - 2
	goto a
bY:
	bD = lZ
	gO = 0
	goto bZ
iR:
	lV = base.B2i32(uint32(lU) <= 20)
	goto iS
iU:
	lX = base.B2i32(uint32(lW) <= 24)
	goto iV
iW:
	l9 = base.B2i32(uint32(l8) <= 20)
	goto iX
iY:
	if base.B2i32(gO == 0)|base.B2i32(l7 != 121) != 0 {
		d2 = 1
		goto aj
	}
	goto iZ
i1:
	d = c
	goto a
bI:
	bF = mm
	gQ = 0
	goto bJ
gI:
	mi = base.B2i32(uint32(mh) <= 20)
	goto gJ
gL:
	mk = base.B2i32(uint32(mj) <= 24)
	goto gM
gN:
	mq = base.B2i32(uint32(mp) <= 20)
	goto gO
gP:
	if base.B2i32(gQ == 0)|base.B2i32(mo != 121) != 0 {
		d4 = 1
		goto U
	}
	goto gQ
gS:
	d = c
	goto a
bV:
	bH = mD
	gS = 0
	goto bW
iG:
	mz = base.B2i32(uint32(my) <= 20)
	goto iH
iJ:
	mB = base.B2i32(uint32(mA) <= 24)
	goto iK
iL:
	mH = base.B2i32(uint32(mG) <= 20)
	goto iM
iN:
	if base.B2i32(gS == 0)|base.B2i32(mF != 121) != 0 {
		d6 = 1
		goto ai
	}
	goto iO
iQ:
	d = c
	goto a
iu:
	d = c
	goto a
bR:
	bJ = mU
	gU = 0
	goto bS
iv:
	mQ = base.B2i32(uint32(mP) <= 20)
	goto iw
iy:
	mS = base.B2i32(uint32(mR) <= 24)
	goto iz
iA:
	mY = base.B2i32(uint32(mX) <= 20)
	goto iB
iC:
	if base.B2i32(gU == 0)|base.B2i32(mW != 121) != 0 {
		d8 = 1
		goto ah
	}
	goto iD
iF:
	d = c
	goto a
bD:
	S = c - 4
	gZ = b + S
	EB = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if EB != 1919906913 {
		goto i2
	}
	nx = 0
	EC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ny = EC - 97
	if int32(1)<<(uint(ny)%32)&1065233 != 0 {
		goto i3
	}
	nz = nx
i4:
	if nz != 0 {
		nD = nx
		goto b1
	}
	bN = 1
	if S == bN {
		bO = bN
		g0 = bN
		goto b2
	}
	eg = bN
i5:
	ED = int32(*(*uint8)(unsafe.Add(a, uint32(b+eg))))
	nA = ED - 97
	if int32(1)<<(uint(nA)%32)&17842449 != 0 {
		goto i6
	}
	nB = 0
i7:
	if nB != 0 {
		nD = eg
		goto b1
	}
	nC = eg + 1
	if S != nC {
		eg = nC
		goto i5
	}
	bO = S
	g0 = bN
b2:
	nE = bO + 1
	if uint32(S) <= uint32(nE) {
		goto b3
	}
	nF = int32(*(*uint8)(unsafe.Add(a, uint32(b+nE))))
	nG = nF - 97
	if int32(1)<<(uint(nG)%32)&1065233 != 0 {
		goto i8
	}
	nH = 0
i9:
	if nH == 0 {
		goto ja
	}
jb:
	nI = bO + 2
	if nI == S {
		goto b3
	}
	nJ = 1
	g1 = b + nI
	nK = S - bO - 2
jc:
	EE = int32(*(*uint8)(unsafe.Add(a, uint32(g1))))
	nL = EE - 97
	if 20 < uint32(nL) {
		eh = nJ
		goto ak
	}
	if int32(1)<<(uint(nL)%32)&1065233 == 0 {
		eh = nJ
		goto ak
	}
	nM = 1
	nN = nK - nM
	if nN != 0 {
		g1 = g1 + nM
		nK = nN
		goto jc
	}
b3:
	eh = 0
ak:
	if eh == 0 {
		d = c
		goto a
	}
	EF = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	*(*uint8)(unsafe.Add(a, uint32(gZ)+2)) = uint8(EF)
	EG = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(gZ))) = uint16(EG)
	d = bu
	goto a
gr:
	if c == 5 {
		goto bD
	}
	d = c
	goto a
gq:
	bK = c - 7
	d9 = b + bK
	En = *(*int32)(unsafe.Add(a, uint32(d9)))
	Eo = *(*int32)(unsafe.Add(a, uint32(d9+3)))
	if En^1952545385|(Eo^1852795252) != 0 {
		goto gs
	}
	Ep = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m5 = Ep - 97
	if uint32(m5) <= 20 {
		goto jd
	}
je:
	ea = 1
	if bK == ea {
		ec = ea
		ax = ea
		goto al
	}
	eb = 0
jf:
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(eb+(b+1)))))
	m7 = Eq - 97
	if int32(1)<<(uint(m7)%32)&17842449 != 0 {
		goto jg
	}
	m8 = 0
jh:
	if m8 != 0 {
		goto ji
	}
	m9 = eb + 1
	if c-8 != m9 {
		eb = m9
		goto jf
	}
	ec = ea
	ax = bK
al:
	na = ax + 1
	if uint32(bK) <= uint32(na) {
		goto jj
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na+b))))
	nc = nb - 97
	if int32(1)<<(uint(nc)%32)&1065233 != 0 {
		goto jk
	}
	nd = 0
jl:
	if nd == 0 {
		goto jm
	}
jn:
	if bK == ax+2 {
		goto jo
	}
	gW = ax
jp:
	Er = int32(*(*uint8)(unsafe.Add(a, uint32(gW+(b+2)))))
	ne = Er - 97
	if 20 < uint32(ne) {
		goto am
	}
	if int32(1)<<(uint(ne)%32)&1065233 == 0 {
		goto am
	}
	nf = gW + 1
	if c-9 != nf {
		gW = nf
		goto jp
	}
	d = c
	goto a
jd:
	m6 = 0
	if int32(1)<<(uint(m5)%32)&1065233 != 0 {
		ec = m6
		ax = m6
		goto al
	}
	goto je
ji:
	ec = 0
	ax = eb + 1
	goto al
jg:
	m8 = base.B2i32(uint32(m7) <= 24)
	goto jh
jj:
	d = c
	goto a
am:
	Es = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(d9)+2)) = uint8(Es)
	Et = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(d9))) = uint16(Et)
	d = c - 4
	goto a
jk:
	nd = base.B2i32(uint32(nc) <= 20)
	goto jl
jm:
	if ec^1|base.B2i32(nb != 121) != 0 {
		goto am
	}
	goto jn
jo:
	d = c
	goto a
bE:
	bM = nm
	gX = 0
	goto bF
gt:
	ni = base.B2i32(uint32(nh) <= 20)
	goto gu
gw:
	nk = base.B2i32(uint32(nj) <= 24)
	goto gx
gy:
	nq = base.B2i32(uint32(np) <= 20)
	goto gz
gA:
	if base.B2i32(gX == 0)|base.B2i32(no != 121) != 0 {
		ef = 1
		goto T
	}
	goto gB
gD:
	d = c
	goto a
i2:
	d = c
	goto a
b1:
	bO = nD
	g0 = 0
	goto b2
i3:
	nz = base.B2i32(uint32(ny) <= 20)
	goto i4
i6:
	nB = base.B2i32(uint32(nA) <= 24)
	goto i7
i8:
	nH = base.B2i32(uint32(nG) <= 20)
	goto i9
ja:
	if base.B2i32(g0 == 0)|base.B2i32(nF != 121) != 0 {
		eh = 1
		goto ak
	}
	goto jb
f8:
	d = c
	goto a
f9:
	EJ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	nO = EJ - 97
	if uint32(nO) <= 20 {
		goto jq
	}
jr:
	ei = 1
	if bP == ei {
		ek = ei
		ay = ei
		goto an
	}
	ej = 0
js:
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(ej+(b+1)))))
	nQ = EK - 97
	if int32(1)<<(uint(nQ)%32)&17842449 != 0 {
		goto jt
	}
	nR = 0
ju:
	if nR != 0 {
		goto jv
	}
	nS = ej + 1
	if c-6 != nS {
		ej = nS
		goto js
	}
	ek = ei
	ay = bP
an:
	nT = ay + 1
	if uint32(bP) <= uint32(nT) {
		goto jw
	}
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(nT+b))))
	nV = nU - 97
	if int32(1)<<(uint(nV)%32)&1065233 != 0 {
		goto jx
	}
	nW = 0
jy:
	if nW == 0 {
		goto jz
	}
jA:
	if bP == ay+2 {
		goto jB
	}
	g3 = ay
jC:
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(g3+(b+2)))))
	nX = EL - 97
	if 20 < uint32(nX) {
		goto ao
	}
	if int32(1)<<(uint(nX)%32)&1065233 == 0 {
		goto ao
	}
	nY = g3 + 1
	if c-7 != nY {
		g3 = nY
		goto jC
	}
	d = c
	goto a
jq:
	nP = 0
	if int32(1)<<(uint(nO)%32)&1065233 != 0 {
		ek = nP
		ay = nP
		goto an
	}
	goto jr
jv:
	ek = 0
	ay = ej + 1
	goto an
jt:
	nR = base.B2i32(uint32(nQ) <= 24)
	goto ju
jw:
	d = c
	goto a
ao:
	EM = 27745
	*(*uint16)(unsafe.Add(a, uint32(g2))) = uint16(EM)
	d = c - 3
	goto a
jx:
	nW = base.B2i32(uint32(nV) <= 20)
	goto jy
jz:
	if ek^1|base.B2i32(nU != 121) != 0 {
		goto ao
	}
	goto jA
jB:
	d = c
	goto a
ga:
	d = c
	goto a
gb:
	n0 = 0
	EP = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n1 = EP - 97
	if int32(1)<<(uint(n1)%32)&1065233 != 0 {
		goto jD
	}
	n2 = n0
jE:
	if n2 != 0 {
		n6 = n0
		goto b4
	}
	bQ = 1
	if p == bQ {
		bR = bQ
		g4 = bQ
		goto b5
	}
	el = bQ
jF:
	EQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+el))))
	n3 = EQ - 97
	if int32(1)<<(uint(n3)%32)&17842449 != 0 {
		goto jG
	}
	n4 = 0
jH:
	if n4 != 0 {
		n6 = el
		goto b4
	}
	n5 = el + 1
	if p != n5 {
		el = n5
		goto jF
	}
	bR = p
	g4 = bQ
b5:
	n7 = bR + 1
	if uint32(p) <= uint32(n7) {
		goto b6
	}
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+n7))))
	n9 = n8 - 97
	if int32(1)<<(uint(n9)%32)&1065233 != 0 {
		goto jI
	}
	oa = 0
jJ:
	if oa == 0 {
		goto jK
	}
jL:
	ob = bR + 2
	if ob == p {
		goto b6
	}
	oc = 1
	g5 = b + ob
	od = p - bR - 2
jM:
	ER = int32(*(*uint8)(unsafe.Add(a, uint32(g5))))
	oe = ER - 97
	if 20 < uint32(oe) {
		em = oc
		goto ap
	}
	if int32(1)<<(uint(oe)%32)&1065233 == 0 {
		em = oc
		goto ap
	}
	of = 1
	og = od - of
	if og != 0 {
		g5 = g5 + of
		od = og
		goto jM
	}
b6:
	em = 0
ap:
	if em == 0 {
		goto jN
	}
	ES = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(ES)
	ET = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ET)
	d = c - 4
	goto a
b4:
	bR = n6
	g4 = 0
	goto b5
jD:
	n2 = base.B2i32(uint32(n1) <= 20)
	goto jE
jG:
	n4 = base.B2i32(uint32(n3) <= 24)
	goto jH
jI:
	oa = base.B2i32(uint32(n9) <= 20)
	goto jJ
jK:
	if base.B2i32(g4 == 0)|base.B2i32(n8 != 121) != 0 {
		em = 1
		goto ap
	}
	goto jL
jN:
	d = c
	goto a
gc:
	oh = 0
	EW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oi = EW - 97
	if int32(1)<<(uint(oi)%32)&1065233 != 0 {
		goto jO
	}
	oj = oh
jP:
	if oj != 0 {
		on = oh
		goto b7
	}
	bS = 1
	if p == bS {
		bT = bS
		g6 = bS
		goto b8
	}
	en = bS
jQ:
	EX = int32(*(*uint8)(unsafe.Add(a, uint32(b+en))))
	ok = EX - 97
	if int32(1)<<(uint(ok)%32)&17842449 != 0 {
		goto jR
	}
	ol = 0
jS:
	if ol != 0 {
		on = en
		goto b7
	}
	om = en + 1
	if p != om {
		en = om
		goto jQ
	}
	bT = p
	g6 = bS
b8:
	oo = bT + 1
	if uint32(p) <= uint32(oo) {
		goto b9
	}
	op = int32(*(*uint8)(unsafe.Add(a, uint32(b+oo))))
	oq = op - 97
	if int32(1)<<(uint(oq)%32)&1065233 != 0 {
		goto jT
	}
	or = 0
jU:
	if or == 0 {
		goto jV
	}
jW:
	os = bT + 2
	if os == p {
		goto b9
	}
	ot = 1
	g7 = b + os
	ou = p - bT - 2
jX:
	EY = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	ov = EY - 97
	if 20 < uint32(ov) {
		eo = ot
		goto aq
	}
	if int32(1)<<(uint(ov)%32)&1065233 == 0 {
		eo = ot
		goto aq
	}
	ow = 1
	ox = ou - ow
	if ox != 0 {
		g7 = g7 + ow
		ou = ox
		goto jX
	}
b9:
	eo = 0
aq:
	if eo == 0 {
		goto jY
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(EZ)
	E0 = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(E0)
	d = c - 4
	goto a
b7:
	bT = on
	g6 = 0
	goto b8
jO:
	oj = base.B2i32(uint32(oi) <= 20)
	goto jP
jR:
	ol = base.B2i32(uint32(ok) <= 24)
	goto jS
jT:
	or = base.B2i32(uint32(oq) <= 20)
	goto jU
jV:
	if base.B2i32(g6 == 0)|base.B2i32(op != 121) != 0 {
		eo = 1
		goto aq
	}
	goto jW
jY:
	d = c
	goto a
gd:
	d = c
	goto a
bA:
	bV = oE
	g8 = 0
	goto bB
ge:
	oA = base.B2i32(uint32(oz) <= 20)
	goto gf
gh:
	oC = base.B2i32(uint32(oB) <= 24)
	goto gi
gj:
	oI = base.B2i32(uint32(oH) <= 20)
	goto gk
gl:
	if base.B2i32(g8 == 0)|base.B2i32(oG != 121) != 0 {
		eq = 1
		goto S
	}
	goto gm
gp:
	d = c
	goto a
fT:
	d = c
	goto a
fU:
	Fa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	oQ = Fa - 97
	if uint32(oQ) <= 20 {
		goto jZ
	}
j0:
	er = 1
	if D == er {
		et = er
		aA = er
		goto ar
	}
	es = 0
j1:
	Fb = int32(*(*uint8)(unsafe.Add(a, uint32(es+(b+1)))))
	oS = Fb - 97
	if int32(1)<<(uint(oS)%32)&17842449 != 0 {
		goto j2
	}
	oT = 0
j3:
	if oT != 0 {
		goto j4
	}
	oU = es + 1
	if c-6 != oU {
		es = oU
		goto j1
	}
	et = er
	aA = D
ar:
	oV = aA + 1
	if uint32(D) <= uint32(oV) {
		goto j5
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(b+oV))))
	oX = oW - 97
	if int32(1)<<(uint(oX)%32)&1065233 != 0 {
		goto j6
	}
	oY = 0
j7:
	if oY == 0 {
		goto j8
	}
j9:
	if D == aA+2 {
		goto ka
	}
	ha = aA
kb:
	Fc = int32(*(*uint8)(unsafe.Add(a, uint32(ha+(b+2)))))
	oZ = Fc - 97
	if 20 < uint32(oZ) {
		goto as
	}
	if int32(1)<<(uint(oZ)%32)&1065233 == 0 {
		goto as
	}
	o0 = ha + 1
	if c-7 != o0 {
		ha = o0
		goto kb
	}
	d = c
	goto a
jZ:
	oR = 0
	if int32(1)<<(uint(oQ)%32)&1065233 != 0 {
		et = oR
		aA = oR
		goto ar
	}
	goto j0
j4:
	et = 0
	aA = es + 1
	goto ar
j2:
	oT = base.B2i32(uint32(oS) <= 24)
	goto j3
j5:
	d = c
	goto a
as:
	Fd = 27745
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(Fd)
	d = c - 3
	goto a
j6:
	oY = base.B2i32(uint32(oX) <= 20)
	goto j7
j8:
	if et^1|base.B2i32(oW != 121) != 0 {
		goto as
	}
	goto j9
ka:
	d = c
	goto a
fV:
	o1 = 0
	Fg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o2 = Fg - 97
	if int32(1)<<(uint(o2)%32)&1065233 != 0 {
		goto kc
	}
	o3 = o1
kd:
	if o3 != 0 {
		o7 = o1
		goto ca
	}
	bW = 1
	if D == bW {
		bX = bW
		hb = bW
		goto cb
	}
	eu = bW
ke:
	Fh = int32(*(*uint8)(unsafe.Add(a, uint32(b+eu))))
	o4 = Fh - 97
	if int32(1)<<(uint(o4)%32)&17842449 != 0 {
		goto kf
	}
	o5 = 0
kg:
	if o5 != 0 {
		o7 = eu
		goto ca
	}
	o6 = eu + 1
	if D != o6 {
		eu = o6
		goto ke
	}
	bX = D
	hb = bW
cb:
	o8 = bX + 1
	if uint32(D) <= uint32(o8) {
		goto cc
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+o8))))
	pa = o9 - 97
	if int32(1)<<(uint(pa)%32)&1065233 != 0 {
		goto kh
	}
	pb = 0
ki:
	if pb == 0 {
		goto kj
	}
kk:
	pc = bX + 2
	if pc == D {
		goto cc
	}
	pd = 1
	hc = b + pc
	pe = D - bX - 2
kl:
	Fi = int32(*(*uint8)(unsafe.Add(a, uint32(hc))))
	pf = Fi - 97
	if 20 < uint32(pf) {
		ev = pd
		goto at
	}
	if int32(1)<<(uint(pf)%32)&1065233 == 0 {
		ev = pd
		goto at
	}
	pg = 1
	ph = pe - pg
	if ph != 0 {
		hc = hc + pg
		pe = ph
		goto kl
	}
cc:
	ev = 0
at:
	if ev == 0 {
		goto km
	}
	Fj = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	*(*uint8)(unsafe.Add(a, uint32(az)+2)) = uint8(Fj)
	Fk = int32(*(*uint16)(unsafe.Add(a, _consts[44])))
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(Fk)
	d = c - 2
	goto a
ca:
	bX = o7
	hb = 0
	goto cb
kc:
	o3 = base.B2i32(uint32(o2) <= 20)
	goto kd
kf:
	o5 = base.B2i32(uint32(o4) <= 24)
	goto kg
kh:
	pb = base.B2i32(uint32(pa) <= 20)
	goto ki
kj:
	if base.B2i32(hb == 0)|base.B2i32(o9 != 121) != 0 {
		ev = 1
		goto at
	}
	goto kk
km:
	d = c
	goto a
fW:
	d = c
	goto a
bx:
	bZ = pp
	hd = 0
	goto by
fX:
	pl = base.B2i32(uint32(pk) <= 20)
	goto fY
f0:
	pn = base.B2i32(uint32(pm) <= 24)
	goto f1
f2:
	pt = base.B2i32(uint32(ps) <= 20)
	goto f3
f4:
	if base.B2i32(hd == 0)|base.B2i32(pr != 121) != 0 {
		ey = 1
		goto R
	}
	goto f5
f7:
	d = c
	goto a
d0:
	if d < 6 {
		goto kn
	}
	b4 = d - 5
	hm = b + b4
	FY = *(*int32)(unsafe.Add(a, uint32(hm)))
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(hm+4))))
	if FY^2053729377|(FZ^101) != 0 {
		goto ko
	}
	F0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qO = F0 - 97
	if uint32(qO) <= 20 {
		goto kp
	}
kq:
	eQ = 1
	if b4 == eQ {
		eS = eQ
		aG = eQ
		goto au
	}
	eR = 0
kr:
	F1 = int32(*(*uint8)(unsafe.Add(a, uint32(eR+(b+1)))))
	qQ = F1 - 97
	if int32(1)<<(uint(qQ)%32)&17842449 != 0 {
		goto ks
	}
	qR = 0
kt:
	if qR != 0 {
		goto ku
	}
	qS = eR + 1
	if d-6 != qS {
		eR = qS
		goto kr
	}
	eS = eQ
	aG = b4
au:
	qT = aG + 1
	if uint32(b4) <= uint32(qT) {
		goto kv
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(qT+b))))
	qV = qU - 97
	if int32(1)<<(uint(qV)%32)&1065233 != 0 {
		goto kw
	}
	qW = 0
kx:
	if qW == 0 {
		goto ky
	}
kz:
	if b4 == aG+2 {
		goto kA
	}
	hn = aG
kB:
	F2 = int32(*(*uint8)(unsafe.Add(a, uint32(hn+(b+2)))))
	qX = F2 - 97
	if 20 < uint32(qX) {
		goto av
	}
	if int32(1)<<(uint(qX)%32)&1065233 == 0 {
		goto av
	}
	qY = hn + 1
	if d-7 != qY {
		hn = qY
		goto kB
	}
	e = d
	goto c
dZ:
	if d < 6 {
		goto kC
	}
	O = d - 5
	qC = b + O
	FT = *(*int32)(unsafe.Add(a, uint32(qC)))
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(qC+4))))
	if FT^1986622561|(FU^101) != 0 {
		goto kD
	}
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qD = FV - 97
	if uint32(qD) <= 20 {
		goto kE
	}
kF:
	eN = 1
	if O == eN {
		eP = eN
		aF = eN
		goto aw
	}
	eO = 0
kG:
	FW = int32(*(*uint8)(unsafe.Add(a, uint32(eO+(b+1)))))
	qF = FW - 97
	if int32(1)<<(uint(qF)%32)&17842449 != 0 {
		goto kH
	}
	qG = 0
kI:
	if qG != 0 {
		goto kJ
	}
	qH = eO + 1
	if d-6 != qH {
		eO = qH
		goto kG
	}
	eP = eN
	aF = O
aw:
	qI = aF + 1
	if uint32(O) <= uint32(qI) {
		goto kK
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI+b))))
	qK = qJ - 97
	if int32(1)<<(uint(qK)%32)&1065233 != 0 {
		goto kL
	}
	qL = 0
kM:
	if qL == 0 {
		goto kN
	}
kO:
	if O == aF+2 {
		goto kP
	}
	hl = aF
kQ:
	FX = int32(*(*uint8)(unsafe.Add(a, uint32(hl+(b+2)))))
	qM = FX - 97
	if 20 < uint32(qM) {
		e = O
		goto c
	}
	if int32(1)<<(uint(qM)%32)&1065233 == 0 {
		e = O
		goto c
	}
	qN = hl + 1
	if d-7 != qN {
		hl = qN
		goto kQ
	}
	e = d
	goto c
dY:
	if d < 4 {
		goto kR
	}
	N = d - 3
	qq = b + N
	FO = int32(*(*uint16)(unsafe.Add(a, uint32(qq))))
	FP = int32(*(*uint8)(unsafe.Add(a, uint32(qq+2))))
	if FO^30054|(FP^108) != 0 {
		goto kS
	}
	FQ = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qr = FQ - 97
	if uint32(qr) <= 20 {
		goto kT
	}
kU:
	eK = 1
	if N == eK {
		eM = eK
		aE = eK
		goto ax
	}
	eL = 0
kV:
	FR = int32(*(*uint8)(unsafe.Add(a, uint32(eL+(b+1)))))
	qt = FR - 97
	if int32(1)<<(uint(qt)%32)&17842449 != 0 {
		goto kW
	}
	qu = 0
kX:
	if qu != 0 {
		goto kY
	}
	qv = eL + 1
	if d-4 != qv {
		eL = qv
		goto kV
	}
	eM = eK
	aE = N
ax:
	qw = aE + 1
	if uint32(N) <= uint32(qw) {
		goto kZ
	}
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(qw+b))))
	qy = qx - 97
	if int32(1)<<(uint(qy)%32)&1065233 != 0 {
		goto k0
	}
	qz = 0
k1:
	if qz == 0 {
		goto k2
	}
k3:
	if N == aE+2 {
		goto k4
	}
	hk = aE
k5:
	FS = int32(*(*uint8)(unsafe.Add(a, uint32(hk+(b+2)))))
	qA = FS - 97
	if 20 < uint32(qA) {
		e = N
		goto c
	}
	if int32(1)<<(uint(qA)%32)&1065233 == 0 {
		e = N
		goto c
	}
	qB = hk + 1
	if d-5 != qB {
		hk = qB
		goto k5
	}
	e = d
	goto c
dX:
	if d < 6 {
		goto k6
	}
	E = d - 5
	b1 = b + E
	FC = *(*int32)(unsafe.Add(a, uint32(b1)))
	pX = b1 + 4
	FD = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	if FC^1952539497|(FD^101) == 0 {
		goto k7
	}
	FI = *(*int32)(unsafe.Add(a, uint32(b1)))
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(pX))))
	if FI^1953063785|(FJ^105) != 0 {
		goto k8
	}
	p9 = 0
	FK = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qa = FK - 97
	if int32(1)<<(uint(qa)%32)&1065233 != 0 {
		goto k9
	}
	qb = p9
la:
	if qb != 0 {
		qf = p9
		goto cd
	}
	b2 = 1
	if E == b2 {
		b3 = b2
		hi = b2
		goto ce
	}
	eI = b2
lb:
	FL = int32(*(*uint8)(unsafe.Add(a, uint32(b+eI))))
	qc = FL - 97
	if int32(1)<<(uint(qc)%32)&17842449 != 0 {
		goto lc
	}
	qd = 0
ld:
	if qd != 0 {
		qf = eI
		goto cd
	}
	qe = eI + 1
	if E != qe {
		eI = qe
		goto lb
	}
	b3 = E
	hi = b2
ce:
	qg = b3 + 1
	if uint32(E) <= uint32(qg) {
		goto cf
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(b+qg))))
	qi = qh - 97
	if int32(1)<<(uint(qi)%32)&1065233 != 0 {
		goto le
	}
	qj = 0
lf:
	if qj == 0 {
		goto lg
	}
lh:
	qk = b3 + 2
	if qk == E {
		goto cf
	}
	ql = 1
	hj = b + qk
	qm = E - b3 - 2
li:
	FM = int32(*(*uint8)(unsafe.Add(a, uint32(hj))))
	qn = FM - 97
	if 20 < uint32(qn) {
		eJ = ql
		goto ay
	}
	if int32(1)<<(uint(qn)%32)&1065233 == 0 {
		eJ = ql
		goto ay
	}
	qo = 1
	qp = qm - qo
	if qp != 0 {
		hj = hj + qo
		qm = qp
		goto li
	}
cf:
	eJ = 0
ay:
	if eJ == 0 {
		goto lj
	}
	FN = 25449
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(FN)
	e = d - 3
	goto c
dW:
	if d < 5 {
		goto lk
	}
	L = d - 4
	Fy = *(*int32)(unsafe.Add(a, uint32(b+L)))
	if Fy != 1936942446 {
		goto ll
	}
	Fz = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pM = Fz - 97
	if uint32(pM) <= 20 {
		goto lm
	}
ln:
	eC = 1
	if L == eC {
		eE = eC
		aC = eC
		goto az
	}
	eD = 0
lo:
	FA = int32(*(*uint8)(unsafe.Add(a, uint32(eD+(b+1)))))
	pO = FA - 97
	if int32(1)<<(uint(pO)%32)&17842449 != 0 {
		goto lp
	}
	pP = 0
lq:
	if pP != 0 {
		goto lr
	}
	pQ = eD + 1
	if d-5 != pQ {
		eD = pQ
		goto lo
	}
	eE = eC
	aC = L
az:
	pR = aC + 1
	if uint32(L) <= uint32(pR) {
		goto ls
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(pR+b))))
	pT = pS - 97
	if int32(1)<<(uint(pT)%32)&1065233 != 0 {
		goto lt
	}
	pU = 0
lu:
	if pU == 0 {
		goto lv
	}
lw:
	if L == aC+2 {
		goto lx
	}
	hg = aC
ly:
	FB = int32(*(*uint8)(unsafe.Add(a, uint32(hg+(b+2)))))
	pV = FB - 97
	if 20 < uint32(pV) {
		e = L
		goto c
	}
	if int32(1)<<(uint(pV)%32)&1065233 == 0 {
		e = L
		goto c
	}
	pW = hg + 1
	if d-6 != pW {
		hg = pW
		goto ly
	}
	e = d
	goto c
dV:
	if d < 5 {
		goto lz
	}
	b0 = d - 4
	pA = b + b0
	Ft = *(*int32)(unsafe.Add(a, uint32(pA)))
	if Ft != 1818321769 {
		goto lA
	}
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pB = Fu - 97
	if uint32(pB) <= 20 {
		goto lB
	}
lC:
	ez = 1
	if b0 == ez {
		eB = ez
		aB = ez
		goto aA
	}
	eA = 0
lD:
	Fv = int32(*(*uint8)(unsafe.Add(a, uint32(eA+(b+1)))))
	pD = Fv - 97
	if int32(1)<<(uint(pD)%32)&17842449 != 0 {
		goto lE
	}
	pE = 0
lF:
	if pE != 0 {
		goto lG
	}
	pF = eA + 1
	if d-5 != pF {
		eA = pF
		goto lD
	}
	eB = ez
	aB = b0
aA:
	pG = aB + 1
	if uint32(b0) <= uint32(pG) {
		goto lH
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(pG+b))))
	pI = pH - 97
	if int32(1)<<(uint(pI)%32)&1065233 != 0 {
		goto lI
	}
	pJ = 0
lJ:
	if pJ == 0 {
		goto lK
	}
lL:
	if b0 == aB+2 {
		goto lM
	}
	hf = aB
lN:
	Fw = int32(*(*uint8)(unsafe.Add(a, uint32(hf+(b+2)))))
	pK = Fw - 97
	if 20 < uint32(pK) {
		goto aB
	}
	if int32(1)<<(uint(pK)%32)&1065233 == 0 {
		goto aB
	}
	pL = hf + 1
	if d-6 != pL {
		hf = pL
		goto lN
	}
	e = d
	goto c
lz:
	e = d
	goto c
lA:
	e = d
	goto c
lB:
	pC = 0
	if int32(1)<<(uint(pB)%32)&1065233 != 0 {
		eB = pC
		aB = pC
		goto aA
	}
	goto lC
lG:
	eB = 0
	aB = eA + 1
	goto aA
lE:
	pE = base.B2i32(uint32(pD) <= 24)
	goto lF
lH:
	e = d
	goto c
aB:
	Fx = 25449
	*(*uint16)(unsafe.Add(a, uint32(pA))) = uint16(Fx)
	e = d - 2
	goto c
lI:
	pJ = base.B2i32(uint32(pI) <= 20)
	goto lJ
lK:
	if eB^1|base.B2i32(pH != 121) != 0 {
		goto aB
	}
	goto lL
lM:
	e = d
	goto c
lk:
	e = d
	goto c
ll:
	e = d
	goto c
lm:
	pN = 0
	if int32(1)<<(uint(pM)%32)&1065233 != 0 {
		eE = pN
		aC = pN
		goto az
	}
	goto ln
lr:
	eE = 0
	aC = eD + 1
	goto az
lp:
	pP = base.B2i32(uint32(pO) <= 24)
	goto lq
ls:
	e = d
	goto c
lt:
	pU = base.B2i32(uint32(pT) <= 20)
	goto lu
lv:
	if eE^1|base.B2i32(pS != 121) != 0 {
		e = L
		goto c
	}
	goto lw
lx:
	e = d
	goto c
k6:
	e = d
	goto c
k7:
	FE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	pY = FE - 97
	if uint32(pY) <= 20 {
		goto lO
	}
lP:
	eF = 1
	if E == eF {
		eH = eF
		aD = eF
		goto aC
	}
	eG = 0
lQ:
	FF = int32(*(*uint8)(unsafe.Add(a, uint32(eG+(b+1)))))
	p0 = FF - 97
	if int32(1)<<(uint(p0)%32)&17842449 != 0 {
		goto lR
	}
	p1 = 0
lS:
	if p1 != 0 {
		goto lT
	}
	p2 = eG + 1
	if d-6 != p2 {
		eG = p2
		goto lQ
	}
	eH = eF
	aD = E
aC:
	p3 = aD + 1
	if uint32(E) <= uint32(p3) {
		goto lU
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+p3))))
	p5 = p4 - 97
	if int32(1)<<(uint(p5)%32)&1065233 != 0 {
		goto lV
	}
	p6 = 0
lW:
	if p6 == 0 {
		goto lX
	}
lY:
	if E == aD+2 {
		goto lZ
	}
	hh = aD
l0:
	FG = int32(*(*uint8)(unsafe.Add(a, uint32(hh+(b+2)))))
	p7 = FG - 97
	if 20 < uint32(p7) {
		goto aD
	}
	if int32(1)<<(uint(p7)%32)&1065233 == 0 {
		goto aD
	}
	p8 = hh + 1
	if d-7 != p8 {
		hh = p8
		goto l0
	}
	e = d
	goto c
lO:
	pZ = 0
	if int32(1)<<(uint(pY)%32)&1065233 != 0 {
		eH = pZ
		aD = pZ
		goto aC
	}
	goto lP
lT:
	eH = 0
	aD = eG + 1
	goto aC
lR:
	p1 = base.B2i32(uint32(p0) <= 24)
	goto lS
lU:
	e = d
	goto c
aD:
	FH = 25449
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(FH)
	e = d - 3
	goto c
lV:
	p6 = base.B2i32(uint32(p5) <= 20)
	goto lW
lX:
	if eH^1|base.B2i32(p4 != 121) != 0 {
		goto aD
	}
	goto lY
lZ:
	e = d
	goto c
k8:
	e = d
	goto c
cd:
	b3 = qf
	hi = 0
	goto ce
k9:
	qb = base.B2i32(uint32(qa) <= 20)
	goto la
lc:
	qd = base.B2i32(uint32(qc) <= 24)
	goto ld
le:
	qj = base.B2i32(uint32(qi) <= 20)
	goto lf
lg:
	if base.B2i32(hi == 0)|base.B2i32(qh != 121) != 0 {
		eJ = 1
		goto ay
	}
	goto lh
lj:
	e = d
	goto c
kR:
	e = d
	goto c
kS:
	e = d
	goto c
kT:
	qs = 0
	if int32(1)<<(uint(qr)%32)&1065233 != 0 {
		eM = qs
		aE = qs
		goto ax
	}
	goto kU
kY:
	eM = 0
	aE = eL + 1
	goto ax
kW:
	qu = base.B2i32(uint32(qt) <= 24)
	goto kX
kZ:
	e = d
	goto c
k0:
	qz = base.B2i32(uint32(qy) <= 20)
	goto k1
k2:
	if eM^1|base.B2i32(qx != 121) != 0 {
		e = N
		goto c
	}
	goto k3
k4:
	e = d
	goto c
kC:
	e = d
	goto c
kD:
	e = d
	goto c
kE:
	qE = 0
	if int32(1)<<(uint(qD)%32)&1065233 != 0 {
		eP = qE
		aF = qE
		goto aw
	}
	goto kF
kJ:
	eP = 0
	aF = eO + 1
	goto aw
kH:
	qG = base.B2i32(uint32(qF) <= 24)
	goto kI
kK:
	e = d
	goto c
kL:
	qL = base.B2i32(uint32(qK) <= 20)
	goto kM
kN:
	if eP^1|base.B2i32(qJ != 121) != 0 {
		e = O
		goto c
	}
	goto kO
kP:
	e = d
	goto c
kn:
	e = d
	goto c
ko:
	e = d
	goto c
kp:
	qP = 0
	if int32(1)<<(uint(qO)%32)&1065233 != 0 {
		eS = qP
		aG = qP
		goto au
	}
	goto kq
ku:
	eS = 0
	aG = eR + 1
	goto au
ks:
	qR = base.B2i32(uint32(qQ) <= 24)
	goto kt
kv:
	e = d
	goto c
av:
	F3 = 27745
	*(*uint16)(unsafe.Add(a, uint32(hm))) = uint16(F3)
	e = d - 3
	goto c
kw:
	qW = base.B2i32(uint32(qV) <= 20)
	goto kx
ky:
	if eS^1|base.B2i32(qU != 121) != 0 {
		goto av
	}
	goto kz
kA:
	e = d
	goto c
e:
	f = q
	goto b
ec:
	if e < 4 {
		f = e
		goto b
	}
	y = e - 3
	Ap = b + y
	Ii = int32(*(*uint16)(unsafe.Add(a, uint32(Ap))))
	Ij = int32(*(*uint8)(unsafe.Add(a, uint32(Ap+2))))
	if Ii^31337|(Ij^101) != 0 {
		f = e
		goto b
	}
	bh = 0
	if y <= bh {
		goto l1
	}
	Ik = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	Aq = Ik - 97
	if int32(1)<<(uint(Aq)%32)&1065233 != 0 {
		goto l2
	}
	Ar = 0
l3:
	if Ar != 0 {
		iT = bh
		goto aE
	}
	dg = 1
	if y == dg {
		dh = dg
		iU = dg
		goto cg
	}
	f4 = dg
l4:
	Il = int32(*(*uint8)(unsafe.Add(a, uint32(b+f4))))
	As = Il - 97
	if int32(1)<<(uint(As)%32)&17842449 != 0 {
		goto l5
	}
	At = 0
l6:
	if At != 0 {
		iT = f4
		goto aE
	}
	Au = f4 + 1
	if y != Au {
		f4 = Au
		goto l4
	}
	dh = y
	iU = dg
cg:
	Av = dh + 1
	if y <= Av {
		am = bh
		goto k
	}
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+Av))))
	Ax = Aw - 97
	if int32(1)<<(uint(Ax)%32)&1065233 != 0 {
		goto l7
	}
	Ay = 0
l8:
	if Ay == 0 {
		goto l9
	}
ma:
	Az = dh + 2
	if Az == y {
		am = bh
		goto k
	}
	f5 = Az
mb:
	Im = int32(*(*uint8)(unsafe.Add(a, uint32(b+f5))))
	AA = Im - 97
	if 20 < uint32(AA) {
		goto ch
	}
	if int32(1)<<(uint(AA)%32)&1065233 == 0 {
		goto ch
	}
	AB = f5 + 1
	if y != AB {
		f5 = AB
		goto mb
	}
	am = bh
k:
	if am == 0 {
		f = e
		goto b
	}
	q = y
	goto e
eb:
	if e < 4 {
		f = e
		goto b
	}
	x = e - 3
	zS = b + x
	Ia = int32(*(*uint16)(unsafe.Add(a, uint32(zS))))
	Ib = int32(*(*uint8)(unsafe.Add(a, uint32(zS+2))))
	if Ia^30313|(Ib^101) != 0 {
		f = e
		goto b
	}
	bf = 0
	if x <= bf {
		goto mc
	}
	Ic = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zT = Ic - 97
	if int32(1)<<(uint(zT)%32)&1065233 != 0 {
		goto md
	}
	zU = 0
me:
	if zU != 0 {
		iO = bf
		goto aF
	}
	dc = 1
	if x == dc {
		dd = dc
		iP = dc
		goto ci
	}
	f0 = dc
mf:
	Id = int32(*(*uint8)(unsafe.Add(a, uint32(b+f0))))
	zV = Id - 97
	if int32(1)<<(uint(zV)%32)&17842449 != 0 {
		goto mg
	}
	zW = 0
mh:
	if zW != 0 {
		iO = f0
		goto aF
	}
	zX = f0 + 1
	if x != zX {
		f0 = zX
		goto mf
	}
	dd = x
	iP = dc
ci:
	zY = dd + 1
	if x <= zY {
		al = bf
		goto l
	}
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+zY))))
	z0 = zZ - 97
	if int32(1)<<(uint(z0)%32)&1065233 != 0 {
		goto mi
	}
	z1 = 0
mj:
	if z1 == 0 {
		goto mk
	}
ml:
	z2 = dd + 2
	if z2 == x {
		al = bf
		goto l
	}
	f1 = z2
mm:
	Ie = int32(*(*uint8)(unsafe.Add(a, uint32(b+f1))))
	z3 = Ie - 97
	if 20 < uint32(z3) {
		goto cj
	}
	if int32(1)<<(uint(z3)%32)&1065233 == 0 {
		goto cj
	}
	z4 = f1 + 1
	if x != z4 {
		f1 = z4
		goto mm
	}
	al = bf
l:
	if al != 0 {
		q = x
		goto e
	}
	f = e
	goto b
ea:
	if e < 4 {
		f = e
		goto b
	}
	w = e - 3
	zl = b + w
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(zl))))
	H3 = int32(*(*uint8)(unsafe.Add(a, uint32(zl+2))))
	if H2^30063|(H3^115) != 0 {
		f = e
		goto b
	}
	bd = 0
	if w <= bd {
		goto mn
	}
	H4 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	zm = H4 - 97
	if int32(1)<<(uint(zm)%32)&1065233 != 0 {
		goto mo
	}
	zn = 0
mp:
	if zn != 0 {
		iJ = bd
		goto aG
	}
	c8 = 1
	if w == c8 {
		c9 = c8
		iK = c8
		goto ck
	}
	fW = c8
mq:
	H5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+fW))))
	zo = H5 - 97
	if int32(1)<<(uint(zo)%32)&17842449 != 0 {
		goto mr
	}
	zp = 0
ms:
	if zp != 0 {
		iJ = fW
		goto aG
	}
	zq = fW + 1
	if w != zq {
		fW = zq
		goto mq
	}
	c9 = w
	iK = c8
ck:
	zr = c9 + 1
	if w <= zr {
		ak = bd
		goto m
	}
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(b+zr))))
	zt = zs - 97
	if int32(1)<<(uint(zt)%32)&1065233 != 0 {
		goto mt
	}
	zu = 0
mu:
	if zu == 0 {
		goto mv
	}
mw:
	zv = c9 + 2
	if zv == w {
		ak = bd
		goto m
	}
	fX = zv
mx:
	H6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+fX))))
	zw = H6 - 97
	if 20 < uint32(zw) {
		goto cl
	}
	if int32(1)<<(uint(zw)%32)&1065233 == 0 {
		goto cl
	}
	zx = fX + 1
	if w != zx {
		fX = zx
		goto mx
	}
	ak = bd
m:
	if ak != 0 {
		q = w
		goto e
	}
	f = e
	goto b
d9:
	if e < 4 {
		f = e
		goto b
	}
	n = e - 3
	iy = b + n
	HM = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	yi = iy + 2
	HN = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if HM^29793|(HN^101) == 0 {
		goto my
	}
	HU = int32(*(*uint16)(unsafe.Add(a, uint32(iy))))
	HV = int32(*(*uint8)(unsafe.Add(a, uint32(yi))))
	if HU^29801|(HV^105) != 0 {
		f = e
		goto b
	}
	bb = 0
	if n <= bb {
		goto mz
	}
	HW = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	yP = HW - 97
	if int32(1)<<(uint(yP)%32)&1065233 != 0 {
		goto mA
	}
	yQ = 0
mB:
	if yQ != 0 {
		iE = bb
		goto aH
	}
	c4 = 1
	if n == c4 {
		c5 = c4
		iF = c4
		goto cm
	}
	fS = c4
mC:
	HX = int32(*(*uint8)(unsafe.Add(a, uint32(b+fS))))
	yR = HX - 97
	if int32(1)<<(uint(yR)%32)&17842449 != 0 {
		goto mD
	}
	yS = 0
mE:
	if yS != 0 {
		iE = fS
		goto aH
	}
	yT = fS + 1
	if n != yT {
		fS = yT
		goto mC
	}
	c5 = n
	iF = c4
cm:
	yU = c5 + 1
	if n <= yU {
		aj = bb
		goto n
	}
	yV = int32(*(*uint8)(unsafe.Add(a, uint32(b+yU))))
	yW = yV - 97
	if int32(1)<<(uint(yW)%32)&1065233 != 0 {
		goto mF
	}
	yX = 0
mG:
	if yX == 0 {
		goto mH
	}
mI:
	yY = c5 + 2
	if yY == n {
		aj = bb
		goto n
	}
	fT = yY
mJ:
	HY = int32(*(*uint8)(unsafe.Add(a, uint32(b+fT))))
	yZ = HY - 97
	if 20 < uint32(yZ) {
		goto cn
	}
	if int32(1)<<(uint(yZ)%32)&1065233 == 0 {
		goto cn
	}
	y0 = fT + 1
	if n != y0 {
		fT = y0
		goto mJ
	}
	aj = bb
n:
	if aj != 0 {
		q = n
		goto e
	}
	f = e
	goto b
d8:
	if e < 4 {
		f = e
		goto b
	}
	v = e - 3
	xL = b + v
	HE = int32(*(*uint16)(unsafe.Add(a, uint32(xL))))
	HF = int32(*(*uint8)(unsafe.Add(a, uint32(xL+2))))
	if HE^29545|(HF^109) != 0 {
		f = e
		goto b
	}
	a7 = 0
	if v <= a7 {
		goto mK
	}
	HG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	xM = HG - 97
	if int32(1)<<(uint(xM)%32)&1065233 != 0 {
		goto mL
	}
	xN = 0
mM:
	if xN != 0 {
		it = a7
		goto aI
	}
	cW = 1
	if v == cW {
		cX = cW
		iu = cW
		goto co
	}
	fK = cW
mN:
	HH = int32(*(*uint8)(unsafe.Add(a, uint32(b+fK))))
	xO = HH - 97
	if int32(1)<<(uint(xO)%32)&17842449 != 0 {
		goto mO
	}
	xP = 0
mP:
	if xP != 0 {
		it = fK
		goto aI
	}
	xQ = fK + 1
	if v != xQ {
		fK = xQ
		goto mN
	}
	cX = v
	iu = cW
co:
	xR = cX + 1
	if v <= xR {
		ah = a7
		goto o
	}
	xS = int32(*(*uint8)(unsafe.Add(a, uint32(b+xR))))
	xT = xS - 97
	if int32(1)<<(uint(xT)%32)&1065233 != 0 {
		goto mQ
	}
	xU = 0
mR:
	if xU == 0 {
		goto mS
	}
mT:
	xV = cX + 2
	if xV == v {
		ah = a7
		goto o
	}
	fL = xV
mU:
	HI = int32(*(*uint8)(unsafe.Add(a, uint32(b+fL))))
	xW = HI - 97
	if 20 < uint32(xW) {
		goto cp
	}
	if int32(1)<<(uint(xW)%32)&1065233 == 0 {
		goto cp
	}
	xX = fL + 1
	if v != xX {
		fL = xX
		goto mU
	}
	ah = a7
o:
	if ah != 0 {
		q = v
		goto e
	}
	f = e
	goto b
d7:
	if 4 <= e {
		goto mV
	}
	if e != 3 {
		f = e
		goto b
	}
mW:
	Hx = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if Hx != 30063 {
		f = e
		goto b
	}
	a5 = 0
	if g <= a5 {
		goto mX
	}
	Hy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	xf = Hy - 97
	if int32(1)<<(uint(xf)%32)&1065233 != 0 {
		goto mY
	}
	xg = 0
mZ:
	if xg != 0 {
		io = a5
		goto aJ
	}
	cS = 1
	if g == cS {
		cT = cS
		ip = cS
		goto cq
	}
	fG = cS
m0:
	Hz = int32(*(*uint8)(unsafe.Add(a, uint32(b+fG))))
	xh = Hz - 97
	if int32(1)<<(uint(xh)%32)&17842449 != 0 {
		goto m1
	}
	xi = 0
m2:
	if xi != 0 {
		io = fG
		goto aJ
	}
	xj = fG + 1
	if g != xj {
		fG = xj
		goto m0
	}
	cT = g
	ip = cS
cq:
	xk = cT + 1
	if g <= xk {
		ag = a5
		goto p
	}
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(b+xk))))
	xm = xl - 97
	if int32(1)<<(uint(xm)%32)&1065233 != 0 {
		goto m3
	}
	xn = 0
m4:
	if xn == 0 {
		goto m5
	}
m6:
	xo = cT + 2
	if xo == g {
		ag = a5
		goto p
	}
	fH = xo
m7:
	HA = int32(*(*uint8)(unsafe.Add(a, uint32(b+fH))))
	xp = HA - 97
	if 20 < uint32(xp) {
		goto cr
	}
	if int32(1)<<(uint(xp)%32)&1065233 == 0 {
		goto cr
	}
	xq = fH + 1
	if g != xq {
		fH = xq
		goto m7
	}
	ag = a5
p:
	if ag != 0 {
		q = g
		goto e
	}
	f = e
	goto b
d6:
	if e < 4 {
		f = e
		goto b
	}
	l = e - 3
	fl = b + l
	GS = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(fl+2))))
	if GS^28257|(GT^116) == 0 {
		goto m8
	}
	if 6 <= uint32(e) {
		goto m9
	}
	if e == 4 {
		goto cs
	}
na:
	t = e - 4
	G9 = *(*int32)(unsafe.Add(a, uint32(b+t)))
	if G9 != 1953391981 {
		goto cs
	}
	aZ = 0
	if t <= aZ {
		goto nb
	}
	Ha = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	vG = Ha - 97
	if int32(1)<<(uint(vG)%32)&1065233 != 0 {
		goto nc
	}
	vH = 0
nd:
	if vH != 0 {
		h7 = aZ
		goto aK
	}
	cG = 1
	if t == cG {
		cH = cG
		h8 = cG
		goto ct
	}
	fu = cG
ne:
	Hb = int32(*(*uint8)(unsafe.Add(a, uint32(b+fu))))
	vI = Hb - 97
	if int32(1)<<(uint(vI)%32)&17842449 != 0 {
		goto nf
	}
	vJ = 0
ng:
	if vJ != 0 {
		h7 = fu
		goto aK
	}
	vK = fu + 1
	if t != vK {
		fu = vK
		goto ne
	}
	cH = t
	h8 = cG
ct:
	vL = cH + 1
	if t <= vL {
		ad = aZ
		goto q
	}
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(b+vL))))
	vN = vM - 97
	if int32(1)<<(uint(vN)%32)&1065233 != 0 {
		goto nh
	}
	vO = 0
ni:
	if vO == 0 {
		goto nj
	}
nk:
	vP = cH + 2
	if vP == t {
		ad = aZ
		goto q
	}
	fv = vP
nl:
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(b+fv))))
	vQ = Hc - 97
	if 20 < uint32(vQ) {
		goto cu
	}
	if int32(1)<<(uint(vQ)%32)&1065233 == 0 {
		goto cu
	}
	vR = fv + 1
	if t != vR {
		fv = vR
		goto nl
	}
	ad = aZ
q:
	if ad != 0 {
		q = t
		goto e
	}
	f = e
	goto b
d5:
	if e < 5 {
		f = e
		goto b
	}
	k = e - 4
	tA = b + k
	GE = *(*int32)(unsafe.Add(a, uint32(tA)))
	if GE == 1701601889 {
		goto nm
	}
	GL = *(*int32)(unsafe.Add(a, uint32(tA)))
	if GL != 1701601897 {
		f = e
		goto b
	}
	aT = 0
	if k <= aT {
		goto nn
	}
	GM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t7 = GM - 97
	if int32(1)<<(uint(t7)%32)&1065233 != 0 {
		goto no
	}
	t8 = 0
np:
	if t8 != 0 {
		hS = aT
		goto aL
	}
	cu = 1
	if k == cu {
		cv = cu
		hT = cu
		goto cv
	}
	fh = cu
nq:
	GN = int32(*(*uint8)(unsafe.Add(a, uint32(b+fh))))
	t9 = GN - 97
	if int32(1)<<(uint(t9)%32)&17842449 != 0 {
		goto nr
	}
	ua = 0
ns:
	if ua != 0 {
		hS = fh
		goto aL
	}
	ub = fh + 1
	if k != ub {
		fh = ub
		goto nq
	}
	cv = k
	hT = cu
cv:
	uc = cv + 1
	if k <= uc {
		aa = aT
		goto r
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(b+uc))))
	ue = ud - 97
	if int32(1)<<(uint(ue)%32)&1065233 != 0 {
		goto nt
	}
	uf = 0
nu:
	if uf == 0 {
		goto nv
	}
nw:
	ug = cv + 2
	if ug == k {
		aa = aT
		goto r
	}
	fi = ug
nx:
	GO = int32(*(*uint8)(unsafe.Add(a, uint32(b+fi))))
	uh = GO - 97
	if 20 < uint32(uh) {
		goto cw
	}
	if int32(1)<<(uint(uh)%32)&1065233 == 0 {
		goto cw
	}
	ui = fi + 1
	if k != ui {
		fi = ui
		goto nx
	}
	aa = aT
r:
	if aa != 0 {
		q = k
		goto e
	}
	f = e
	goto b
d4:
	if e < 3 {
		f = e
		goto b
	}
	Gx = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if Gx != 25449 {
		f = e
		goto b
	}
	aP = 0
	if g <= aP {
		goto ny
	}
	Gy = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s4 = Gy - 97
	if int32(1)<<(uint(s4)%32)&1065233 != 0 {
		goto nz
	}
	s5 = 0
nA:
	if s5 != 0 {
		hI = aP
		goto aM
	}
	cm = 1
	if g == cm {
		cn = cm
		hJ = cm
		goto cx
	}
	e9 = cm
nB:
	Gz = int32(*(*uint8)(unsafe.Add(a, uint32(b+e9))))
	s6 = Gz - 97
	if int32(1)<<(uint(s6)%32)&17842449 != 0 {
		goto nC
	}
	s7 = 0
nD:
	if s7 != 0 {
		hI = e9
		goto aM
	}
	s8 = e9 + 1
	if g != s8 {
		e9 = s8
		goto nB
	}
	cn = g
	hJ = cm
cx:
	s9 = cn + 1
	if g <= s9 {
		Y = aP
		goto s
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(b+s9))))
	tb = ta - 97
	if int32(1)<<(uint(tb)%32)&1065233 != 0 {
		goto nE
	}
	tc = 0
nF:
	if tc == 0 {
		goto nG
	}
nH:
	td = cn + 2
	if td == g {
		Y = aP
		goto s
	}
	fa = td
nI:
	GA = int32(*(*uint8)(unsafe.Add(a, uint32(b+fa))))
	te = GA - 97
	if 20 < uint32(te) {
		goto cy
	}
	if int32(1)<<(uint(te)%32)&1065233 == 0 {
		goto cy
	}
	tf = fa + 1
	if g != tf {
		fa = tf
		goto nI
	}
	Y = aP
s:
	if Y != 0 {
		q = g
		goto e
	}
	f = e
	goto b
d3:
	if e < 3 {
		f = e
		goto b
	}
	Gq = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if Gq != 29285 {
		f = e
		goto b
	}
	aN = 0
	if g <= aN {
		goto nJ
	}
	Gr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	sy = Gr - 97
	if int32(1)<<(uint(sy)%32)&1065233 != 0 {
		goto nK
	}
	sz = 0
nL:
	if sz != 0 {
		hD = aN
		goto aN
	}
	ci = 1
	if g == ci {
		cj = ci
		hE = ci
		goto cz
	}
	e5 = ci
nM:
	Gs = int32(*(*uint8)(unsafe.Add(a, uint32(b+e5))))
	sA = Gs - 97
	if int32(1)<<(uint(sA)%32)&17842449 != 0 {
		goto nN
	}
	sB = 0
nO:
	if sB != 0 {
		hD = e5
		goto aN
	}
	sC = e5 + 1
	if g != sC {
		e5 = sC
		goto nM
	}
	cj = g
	hE = ci
cz:
	sD = cj + 1
	if g <= sD {
		X = aN
		goto t
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(b+sD))))
	sF = sE - 97
	if int32(1)<<(uint(sF)%32)&1065233 != 0 {
		goto nP
	}
	sG = 0
nQ:
	if sG == 0 {
		goto nR
	}
nS:
	sH = cj + 2
	if sH == g {
		X = aN
		goto t
	}
	e6 = sH
nT:
	Gt = int32(*(*uint8)(unsafe.Add(a, uint32(b+e6))))
	sI = Gt - 97
	if 20 < uint32(sI) {
		goto cA
	}
	if int32(1)<<(uint(sI)%32)&1065233 == 0 {
		goto cA
	}
	sJ = e6 + 1
	if g != sJ {
		e6 = sJ
		goto nT
	}
	X = aN
t:
	if X != 0 {
		q = g
		goto e
	}
	f = e
	goto b
d2:
	if e < 5 {
		f = e
		goto b
	}
	j = e - 4
	rv = b + j
	Gc = *(*int32)(unsafe.Add(a, uint32(rv)))
	if Gc == 1701015137 {
		goto nU
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(rv)))
	if Gj != 1701015141 {
		f = e
		goto b
	}
	aL = 0
	if j <= aL {
		goto nV
	}
	Gk = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r2 = Gk - 97
	if int32(1)<<(uint(r2)%32)&1065233 != 0 {
		goto nW
	}
	r3 = 0
nX:
	if r3 != 0 {
		hy = aL
		goto aO
	}
	ce = 1
	if j == ce {
		cf = ce
		hz = ce
		goto cB
	}
	e1 = ce
nY:
	Gl = int32(*(*uint8)(unsafe.Add(a, uint32(b+e1))))
	r4 = Gl - 97
	if int32(1)<<(uint(r4)%32)&17842449 != 0 {
		goto nZ
	}
	r5 = 0
n0:
	if r5 != 0 {
		hy = e1
		goto aO
	}
	r6 = e1 + 1
	if j != r6 {
		e1 = r6
		goto nY
	}
	cf = j
	hz = ce
cB:
	r7 = cf + 1
	if j <= r7 {
		W = aL
		goto u
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+r7))))
	r9 = r8 - 97
	if int32(1)<<(uint(r9)%32)&1065233 != 0 {
		goto n1
	}
	sa = 0
n2:
	if sa == 0 {
		goto n3
	}
n4:
	sb = cf + 2
	if sb == j {
		W = aL
		goto u
	}
	e2 = sb
n5:
	Gm = int32(*(*uint8)(unsafe.Add(a, uint32(b+e2))))
	sc = Gm - 97
	if 20 < uint32(sc) {
		goto cC
	}
	if int32(1)<<(uint(sc)%32)&1065233 == 0 {
		goto cC
	}
	sd = e2 + 1
	if j != sd {
		e2 = sd
		goto n5
	}
	W = aL
u:
	if W != 0 {
		q = j
		goto e
	}
	f = e
	goto b
d1:
	if e < 3 {
		f = e
		goto b
	}
	F5 = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if F5 != 27745 {
		f = e
		goto b
	}
	aH = 0
	if g <= aH {
		goto n6
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	qZ = F6 - 97
	if int32(1)<<(uint(qZ)%32)&1065233 != 0 {
		goto n7
	}
	q0 = 0
n8:
	if q0 != 0 {
		ho = aH
		goto aP
	}
	b6 = 1
	if g == b6 {
		b7 = b6
		hp = b6
		goto cD
	}
	eT = b6
n9:
	F7 = int32(*(*uint8)(unsafe.Add(a, uint32(b+eT))))
	q1 = F7 - 97
	if int32(1)<<(uint(q1)%32)&17842449 != 0 {
		goto oa
	}
	q2 = 0
ob:
	if q2 != 0 {
		ho = eT
		goto aP
	}
	q3 = eT + 1
	if g != q3 {
		eT = q3
		goto n9
	}
	b7 = g
	hp = b6
cD:
	q4 = b7 + 1
	if g <= q4 {
		U = aH
		goto v
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+q4))))
	q6 = q5 - 97
	if int32(1)<<(uint(q6)%32)&1065233 != 0 {
		goto oc
	}
	q7 = 0
od:
	if q7 == 0 {
		goto oe
	}
of:
	q8 = b7 + 2
	if q8 == g {
		U = aH
		goto v
	}
	eU = q8
og:
	F8 = int32(*(*uint8)(unsafe.Add(a, uint32(b+eU))))
	q9 = F8 - 97
	if 20 < uint32(q9) {
		goto cE
	}
	if int32(1)<<(uint(q9)%32)&1065233 == 0 {
		goto cE
	}
	ra = eU + 1
	if g != ra {
		eU = ra
		goto og
	}
	U = aH
v:
	if U != 0 {
		q = g
		goto e
	}
	f = e
	goto b
aP:
	b7 = ho
	hp = 0
	goto cD
n6:
	ho = aH
	goto aP
n7:
	q0 = base.B2i32(uint32(qZ) <= 20)
	goto n8
oa:
	q2 = base.B2i32(uint32(q1) <= 24)
	goto ob
cF:
	rb = b8 + 2
	rc = b + rb
	hq = 0
	b9 = g - rb
	if b9 <= hq {
		aI = hq
		eW = 1
		goto aQ
	}
	F9 = int32(*(*uint8)(unsafe.Add(a, uint32(rc))))
	rd = F9 - 97
	if int32(1)<<(uint(rd)%32)&17842449 != 0 {
		goto oh
	}
	re = 0
oi:
	if re == 0 {
		goto oj
	}
	rj = hq
ok:
	aI = rj
	eW = 0
aQ:
	rk = aI + 1
	if b9 <= rk {
		goto cG
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(rc+rk))))
	rm = rl - 97
	if int32(1)<<(uint(rm)%32)&1065233 != 0 {
		goto ol
	}
	rn = 0
om:
	if rn == 0 {
		goto on
	}
oo:
	if aI+2 == b9 {
		goto cG
	}
	rp = aI + b8 + 4
	rq = 1
	rr = rp - g
	hs = b + rp
op:
	Gb = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	rs = Gb - 97
	if 20 < uint32(rs) {
		U = rq
		goto v
	}
	if int32(1)<<(uint(rs)%32)&1065233 == 0 {
		U = rq
		goto v
	}
	rt = 1
	ru = rr + rt
	if ru != 0 {
		rr = ru
		hs = hs + rt
		goto op
	}
cG:
	U = 0
	goto v
oc:
	q7 = base.B2i32(uint32(q6) <= 20)
	goto od
oe:
	if hp^1|base.B2i32(q5 != 121) != 0 {
		b8 = b7
		goto cF
	}
	goto of
oq:
	b8 = eU - 1
	goto cF
cE:
	goto oq
oh:
	re = base.B2i32(uint32(rd) <= 24)
	goto oi
oj:
	hr = 1
	if b9 == hr {
		aI = hr
		eW = hr
		goto aQ
	}
	eV = 3
or:
	Ga = int32(*(*uint8)(unsafe.Add(a, uint32(eV+(b+b8)))))
	rf = Ga - 97
	if int32(1)<<(uint(rf)%32)&17842449 != 0 {
		goto os
	}
	rg = 0
ot:
	if rg != 0 {
		goto ou
	}
	rh = 1
	ri = eV + rh
	if g-b8 != ri {
		eV = ri
		goto or
	}
	aI = b9
	eW = rh
	goto aQ
ou:
	rj = eV - 2
	goto ok
os:
	rg = base.B2i32(uint32(rf) <= 24)
	goto ot
ol:
	rn = base.B2i32(uint32(rm) <= 20)
	goto om
on:
	ro = 1
	if eW^ro|base.B2i32(rl != 121) != 0 {
		U = ro
		goto v
	}
	goto oo
nU:
	aJ = 0
	if j <= aJ {
		goto ov
	}
	Gd = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	rw = Gd - 97
	if int32(1)<<(uint(rw)%32)&1065233 != 0 {
		goto ow
	}
	rx = 0
ox:
	if rx != 0 {
		ht = aJ
		goto aR
	}
	ca = 1
	if j == ca {
		cb = ca
		hu = ca
		goto cH
	}
	eX = ca
oy:
	Ge = int32(*(*uint8)(unsafe.Add(a, uint32(b+eX))))
	ry = Ge - 97
	if int32(1)<<(uint(ry)%32)&17842449 != 0 {
		goto oz
	}
	rz = 0
oA:
	if rz != 0 {
		ht = eX
		goto aR
	}
	rA = eX + 1
	if j != rA {
		eX = rA
		goto oy
	}
	cb = j
	hu = ca
cH:
	rB = cb + 1
	if j <= rB {
		V = aJ
		goto w
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(b+rB))))
	rD = rC - 97
	if int32(1)<<(uint(rD)%32)&1065233 != 0 {
		goto oB
	}
	rE = 0
oC:
	if rE == 0 {
		goto oD
	}
oE:
	rF = cb + 2
	if rF == j {
		V = aJ
		goto w
	}
	eY = rF
oF:
	Gf = int32(*(*uint8)(unsafe.Add(a, uint32(b+eY))))
	rG = Gf - 97
	if 20 < uint32(rG) {
		goto cI
	}
	if int32(1)<<(uint(rG)%32)&1065233 == 0 {
		goto cI
	}
	rH = eY + 1
	if j != rH {
		eY = rH
		goto oF
	}
	V = aJ
w:
	if V != 0 {
		q = j
		goto e
	}
	f = e
	goto b
aR:
	cb = ht
	hu = 0
	goto cH
ov:
	ht = aJ
	goto aR
ow:
	rx = base.B2i32(uint32(rw) <= 20)
	goto ox
oz:
	rz = base.B2i32(uint32(ry) <= 24)
	goto oA
cJ:
	rI = cc + 2
	rJ = b + rI
	hv = 0
	cd = j - rI
	if cd <= hv {
		aK = hv
		e0 = 1
		goto aS
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(rJ))))
	rK = Gg - 97
	if int32(1)<<(uint(rK)%32)&17842449 != 0 {
		goto oG
	}
	rL = 0
oH:
	if rL == 0 {
		goto oI
	}
	rQ = hv
oJ:
	aK = rQ
	e0 = 0
aS:
	rR = aK + 1
	if cd <= rR {
		goto cK
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(rJ+rR))))
	rT = rS - 97
	if int32(1)<<(uint(rT)%32)&1065233 != 0 {
		goto oK
	}
	rU = 0
oL:
	if rU == 0 {
		goto oM
	}
oN:
	if aK+2 == cd {
		goto cK
	}
	rW = aK + cc + 4
	rX = 1
	rY = rW - j
	hx = b + rW
oO:
	Gi = int32(*(*uint8)(unsafe.Add(a, uint32(hx))))
	rZ = Gi - 97
	if 20 < uint32(rZ) {
		V = rX
		goto w
	}
	if int32(1)<<(uint(rZ)%32)&1065233 == 0 {
		V = rX
		goto w
	}
	r0 = 1
	r1 = rY + r0
	if r1 != 0 {
		rY = r1
		hx = hx + r0
		goto oO
	}
cK:
	V = 0
	goto w
oB:
	rE = base.B2i32(uint32(rD) <= 20)
	goto oC
oD:
	if hu^1|base.B2i32(rC != 121) != 0 {
		cc = cb
		goto cJ
	}
	goto oE
oP:
	cc = eY - 1
	goto cJ
cI:
	goto oP
oG:
	rL = base.B2i32(uint32(rK) <= 24)
	goto oH
oI:
	hw = 1
	if cd == hw {
		aK = hw
		e0 = hw
		goto aS
	}
	eZ = 3
oQ:
	Gh = int32(*(*uint8)(unsafe.Add(a, uint32(eZ+(b+cc)))))
	rM = Gh - 97
	if int32(1)<<(uint(rM)%32)&17842449 != 0 {
		goto oR
	}
	rN = 0
oS:
	if rN != 0 {
		goto oT
	}
	rO = 1
	rP = eZ + rO
	if j-cc != rP {
		eZ = rP
		goto oQ
	}
	aK = cd
	e0 = rO
	goto aS
oT:
	rQ = eZ - 2
	goto oJ
oR:
	rN = base.B2i32(uint32(rM) <= 24)
	goto oS
oK:
	rU = base.B2i32(uint32(rT) <= 20)
	goto oL
oM:
	rV = 1
	if e0^rV|base.B2i32(rS != 121) != 0 {
		V = rV
		goto w
	}
	goto oN
aO:
	cf = hy
	hz = 0
	goto cB
nV:
	hy = aL
	goto aO
nW:
	r3 = base.B2i32(uint32(r2) <= 20)
	goto nX
nZ:
	r5 = base.B2i32(uint32(r4) <= 24)
	goto n0
cL:
	se = cg + 2
	sf = b + se
	hA = 0
	ch = j - se
	if ch <= hA {
		aM = hA
		e4 = 1
		goto aT
	}
	Gn = int32(*(*uint8)(unsafe.Add(a, uint32(sf))))
	sg = Gn - 97
	if int32(1)<<(uint(sg)%32)&17842449 != 0 {
		goto oU
	}
	sh = 0
oV:
	if sh == 0 {
		goto oW
	}
	sm = hA
oX:
	aM = sm
	e4 = 0
aT:
	sn = aM + 1
	if ch <= sn {
		goto cM
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(sf+sn))))
	sp = so - 97
	if int32(1)<<(uint(sp)%32)&1065233 != 0 {
		goto oY
	}
	sq = 0
oZ:
	if sq == 0 {
		goto o0
	}
o1:
	if aM+2 == ch {
		goto cM
	}
	ss = aM + cg + 4
	st = 1
	su = ss - j
	hC = b + ss
o2:
	Gp = int32(*(*uint8)(unsafe.Add(a, uint32(hC))))
	sv = Gp - 97
	if 20 < uint32(sv) {
		W = st
		goto u
	}
	if int32(1)<<(uint(sv)%32)&1065233 == 0 {
		W = st
		goto u
	}
	sw = 1
	sx = su + sw
	if sx != 0 {
		su = sx
		hC = hC + sw
		goto o2
	}
cM:
	W = 0
	goto u
n1:
	sa = base.B2i32(uint32(r9) <= 20)
	goto n2
n3:
	if hz^1|base.B2i32(r8 != 121) != 0 {
		cg = cf
		goto cL
	}
	goto n4
o3:
	cg = e2 - 1
	goto cL
cC:
	goto o3
oU:
	sh = base.B2i32(uint32(sg) <= 24)
	goto oV
oW:
	hB = 1
	if ch == hB {
		aM = hB
		e4 = hB
		goto aT
	}
	e3 = 3
o4:
	Go = int32(*(*uint8)(unsafe.Add(a, uint32(e3+(b+cg)))))
	si = Go - 97
	if int32(1)<<(uint(si)%32)&17842449 != 0 {
		goto o5
	}
	sj = 0
o6:
	if sj != 0 {
		goto o7
	}
	sk = 1
	sl = e3 + sk
	if j-cg != sl {
		e3 = sl
		goto o4
	}
	aM = ch
	e4 = sk
	goto aT
o7:
	sm = e3 - 2
	goto oX
o5:
	sj = base.B2i32(uint32(si) <= 24)
	goto o6
oY:
	sq = base.B2i32(uint32(sp) <= 20)
	goto oZ
o0:
	sr = 1
	if e4^sr|base.B2i32(so != 121) != 0 {
		W = sr
		goto u
	}
	goto o1
aN:
	cj = hD
	hE = 0
	goto cz
nJ:
	hD = aN
	goto aN
nK:
	sz = base.B2i32(uint32(sy) <= 20)
	goto nL
nN:
	sB = base.B2i32(uint32(sA) <= 24)
	goto nO
cN:
	sK = ck + 2
	sL = b + sK
	hF = 0
	cl = g - sK
	if cl <= hF {
		aO = hF
		e8 = 1
		goto aU
	}
	Gu = int32(*(*uint8)(unsafe.Add(a, uint32(sL))))
	sM = Gu - 97
	if int32(1)<<(uint(sM)%32)&17842449 != 0 {
		goto o8
	}
	sN = 0
o9:
	if sN == 0 {
		goto pa
	}
	sS = hF
pb:
	aO = sS
	e8 = 0
aU:
	sT = aO + 1
	if cl <= sT {
		goto cO
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(sL+sT))))
	sV = sU - 97
	if int32(1)<<(uint(sV)%32)&1065233 != 0 {
		goto pc
	}
	sW = 0
pd:
	if sW == 0 {
		goto pe
	}
pf:
	if aO+2 == cl {
		goto cO
	}
	sY = aO + ck + 4
	sZ = 1
	s0 = sY - g
	hH = b + sY
pg:
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(hH))))
	s1 = Gw - 97
	if 20 < uint32(s1) {
		X = sZ
		goto t
	}
	if int32(1)<<(uint(s1)%32)&1065233 == 0 {
		X = sZ
		goto t
	}
	s2 = 1
	s3 = s0 + s2
	if s3 != 0 {
		s0 = s3
		hH = hH + s2
		goto pg
	}
cO:
	X = 0
	goto t
nP:
	sG = base.B2i32(uint32(sF) <= 20)
	goto nQ
nR:
	if hE^1|base.B2i32(sE != 121) != 0 {
		ck = cj
		goto cN
	}
	goto nS
ph:
	ck = e6 - 1
	goto cN
cA:
	goto ph
o8:
	sN = base.B2i32(uint32(sM) <= 24)
	goto o9
pa:
	hG = 1
	if cl == hG {
		aO = hG
		e8 = hG
		goto aU
	}
	e7 = 3
pi:
	Gv = int32(*(*uint8)(unsafe.Add(a, uint32(e7+(b+ck)))))
	sO = Gv - 97
	if int32(1)<<(uint(sO)%32)&17842449 != 0 {
		goto pj
	}
	sP = 0
pk:
	if sP != 0 {
		goto pl
	}
	sQ = 1
	sR = e7 + sQ
	if g-ck != sR {
		e7 = sR
		goto pi
	}
	aO = cl
	e8 = sQ
	goto aU
pl:
	sS = e7 - 2
	goto pb
pj:
	sP = base.B2i32(uint32(sO) <= 24)
	goto pk
pc:
	sW = base.B2i32(uint32(sV) <= 20)
	goto pd
pe:
	sX = 1
	if e8^sX|base.B2i32(sU != 121) != 0 {
		X = sX
		goto t
	}
	goto pf
aM:
	cn = hI
	hJ = 0
	goto cx
ny:
	hI = aP
	goto aM
nz:
	s5 = base.B2i32(uint32(s4) <= 20)
	goto nA
nC:
	s7 = base.B2i32(uint32(s6) <= 24)
	goto nD
cP:
	tg = co + 2
	th = b + tg
	hK = 0
	cp = g - tg
	if cp <= hK {
		aQ = hK
		fc = 1
		goto aV
	}
	GB = int32(*(*uint8)(unsafe.Add(a, uint32(th))))
	ti = GB - 97
	if int32(1)<<(uint(ti)%32)&17842449 != 0 {
		goto pm
	}
	tj = 0
pn:
	if tj == 0 {
		goto po
	}
	to = hK
pp:
	aQ = to
	fc = 0
aV:
	tp = aQ + 1
	if cp <= tp {
		goto cQ
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(th+tp))))
	tr = tq - 97
	if int32(1)<<(uint(tr)%32)&1065233 != 0 {
		goto pq
	}
	ts = 0
pr:
	if ts == 0 {
		goto ps
	}
pt:
	if aQ+2 == cp {
		goto cQ
	}
	tu = aQ + co + 4
	tv = 1
	tw = tu - g
	hM = b + tu
pu:
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(hM))))
	tx = GD - 97
	if 20 < uint32(tx) {
		Y = tv
		goto s
	}
	if int32(1)<<(uint(tx)%32)&1065233 == 0 {
		Y = tv
		goto s
	}
	ty = 1
	tz = tw + ty
	if tz != 0 {
		tw = tz
		hM = hM + ty
		goto pu
	}
cQ:
	Y = 0
	goto s
nE:
	tc = base.B2i32(uint32(tb) <= 20)
	goto nF
nG:
	if hJ^1|base.B2i32(ta != 121) != 0 {
		co = cn
		goto cP
	}
	goto nH
pv:
	co = fa - 1
	goto cP
cy:
	goto pv
pm:
	tj = base.B2i32(uint32(ti) <= 24)
	goto pn
po:
	hL = 1
	if cp == hL {
		aQ = hL
		fc = hL
		goto aV
	}
	fb = 3
pw:
	GC = int32(*(*uint8)(unsafe.Add(a, uint32(fb+(b+co)))))
	tk = GC - 97
	if int32(1)<<(uint(tk)%32)&17842449 != 0 {
		goto px
	}
	tl = 0
py:
	if tl != 0 {
		goto pz
	}
	tm = 1
	tn = fb + tm
	if g-co != tn {
		fb = tn
		goto pw
	}
	aQ = cp
	fc = tm
	goto aV
pz:
	to = fb - 2
	goto pp
px:
	tl = base.B2i32(uint32(tk) <= 24)
	goto py
pq:
	ts = base.B2i32(uint32(tr) <= 20)
	goto pr
ps:
	tt = 1
	if fc^tt|base.B2i32(tq != 121) != 0 {
		Y = tt
		goto s
	}
	goto pt
nm:
	aR = 0
	if k <= aR {
		goto pA
	}
	GF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	tB = GF - 97
	if int32(1)<<(uint(tB)%32)&1065233 != 0 {
		goto pB
	}
	tC = 0
pC:
	if tC != 0 {
		hN = aR
		goto aW
	}
	cq = 1
	if k == cq {
		cr = cq
		hO = cq
		goto cR
	}
	fd = cq
pD:
	GG = int32(*(*uint8)(unsafe.Add(a, uint32(b+fd))))
	tD = GG - 97
	if int32(1)<<(uint(tD)%32)&17842449 != 0 {
		goto pE
	}
	tE = 0
pF:
	if tE != 0 {
		hN = fd
		goto aW
	}
	tF = fd + 1
	if k != tF {
		fd = tF
		goto pD
	}
	cr = k
	hO = cq
cR:
	tG = cr + 1
	if k <= tG {
		Z = aR
		goto x
	}
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(b+tG))))
	tI = tH - 97
	if int32(1)<<(uint(tI)%32)&1065233 != 0 {
		goto pG
	}
	tJ = 0
pH:
	if tJ == 0 {
		goto pI
	}
pJ:
	tK = cr + 2
	if tK == k {
		Z = aR
		goto x
	}
	fe = tK
pK:
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(b+fe))))
	tL = GH - 97
	if 20 < uint32(tL) {
		goto cS
	}
	if int32(1)<<(uint(tL)%32)&1065233 == 0 {
		goto cS
	}
	tM = fe + 1
	if k != tM {
		fe = tM
		goto pK
	}
	Z = aR
x:
	if Z != 0 {
		q = k
		goto e
	}
	f = e
	goto b
aW:
	cr = hN
	hO = 0
	goto cR
pA:
	hN = aR
	goto aW
pB:
	tC = base.B2i32(uint32(tB) <= 20)
	goto pC
pE:
	tE = base.B2i32(uint32(tD) <= 24)
	goto pF
cT:
	tN = cs + 2
	tO = b + tN
	hP = 0
	ct = k - tN
	if ct <= hP {
		aS = hP
		fg = 1
		goto aX
	}
	GI = int32(*(*uint8)(unsafe.Add(a, uint32(tO))))
	tP = GI - 97
	if int32(1)<<(uint(tP)%32)&17842449 != 0 {
		goto pL
	}
	tQ = 0
pM:
	if tQ == 0 {
		goto pN
	}
	tV = hP
pO:
	aS = tV
	fg = 0
aX:
	tW = aS + 1
	if ct <= tW {
		goto cU
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(tO+tW))))
	tY = tX - 97
	if int32(1)<<(uint(tY)%32)&1065233 != 0 {
		goto pP
	}
	tZ = 0
pQ:
	if tZ == 0 {
		goto pR
	}
pS:
	if aS+2 == ct {
		goto cU
	}
	t1 = aS + cs + 4
	t2 = 1
	t3 = t1 - k
	hR = b + t1
pT:
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	t4 = GK - 97
	if 20 < uint32(t4) {
		Z = t2
		goto x
	}
	if int32(1)<<(uint(t4)%32)&1065233 == 0 {
		Z = t2
		goto x
	}
	t5 = 1
	t6 = t3 + t5
	if t6 != 0 {
		t3 = t6
		hR = hR + t5
		goto pT
	}
cU:
	Z = 0
	goto x
pG:
	tJ = base.B2i32(uint32(tI) <= 20)
	goto pH
pI:
	if hO^1|base.B2i32(tH != 121) != 0 {
		cs = cr
		goto cT
	}
	goto pJ
pU:
	cs = fe - 1
	goto cT
cS:
	goto pU
pL:
	tQ = base.B2i32(uint32(tP) <= 24)
	goto pM
pN:
	hQ = 1
	if ct == hQ {
		aS = hQ
		fg = hQ
		goto aX
	}
	ff = 3
pV:
	GJ = int32(*(*uint8)(unsafe.Add(a, uint32(ff+(b+cs)))))
	tR = GJ - 97
	if int32(1)<<(uint(tR)%32)&17842449 != 0 {
		goto pW
	}
	tS = 0
pX:
	if tS != 0 {
		goto pY
	}
	tT = 1
	tU = ff + tT
	if k-cs != tU {
		ff = tU
		goto pV
	}
	aS = ct
	fg = tT
	goto aX
pY:
	tV = ff - 2
	goto pO
pW:
	tS = base.B2i32(uint32(tR) <= 24)
	goto pX
pP:
	tZ = base.B2i32(uint32(tY) <= 20)
	goto pQ
pR:
	t0 = 1
	if fg^t0|base.B2i32(tX != 121) != 0 {
		Z = t0
		goto x
	}
	goto pS
aL:
	cv = hS
	hT = 0
	goto cv
nn:
	hS = aT
	goto aL
no:
	t8 = base.B2i32(uint32(t7) <= 20)
	goto np
nr:
	ua = base.B2i32(uint32(t9) <= 24)
	goto ns
cV:
	uj = cw + 2
	uk = b + uj
	hU = 0
	cx = k - uj
	if cx <= hU {
		aU = hU
		fk = 1
		goto aY
	}
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(uk))))
	ul = GP - 97
	if int32(1)<<(uint(ul)%32)&17842449 != 0 {
		goto pZ
	}
	um = 0
p0:
	if um == 0 {
		goto p1
	}
	ur = hU
p2:
	aU = ur
	fk = 0
aY:
	us = aU + 1
	if cx <= us {
		goto cW
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint32(uk+us))))
	uu = ut - 97
	if int32(1)<<(uint(uu)%32)&1065233 != 0 {
		goto p3
	}
	uv = 0
p4:
	if uv == 0 {
		goto p5
	}
p6:
	if aU+2 == cx {
		goto cW
	}
	ux = aU + cw + 4
	uy = 1
	uz = ux - k
	hW = b + ux
p7:
	GR = int32(*(*uint8)(unsafe.Add(a, uint32(hW))))
	uA = GR - 97
	if 20 < uint32(uA) {
		aa = uy
		goto r
	}
	if int32(1)<<(uint(uA)%32)&1065233 == 0 {
		aa = uy
		goto r
	}
	uB = 1
	uC = uz + uB
	if uC != 0 {
		uz = uC
		hW = hW + uB
		goto p7
	}
cW:
	aa = 0
	goto r
nt:
	uf = base.B2i32(uint32(ue) <= 20)
	goto nu
nv:
	if hT^1|base.B2i32(ud != 121) != 0 {
		cw = cv
		goto cV
	}
	goto nw
p8:
	cw = fi - 1
	goto cV
cw:
	goto p8
pZ:
	um = base.B2i32(uint32(ul) <= 24)
	goto p0
p1:
	hV = 1
	if cx == hV {
		aU = hV
		fk = hV
		goto aY
	}
	fj = 3
p9:
	GQ = int32(*(*uint8)(unsafe.Add(a, uint32(fj+(b+cw)))))
	un = GQ - 97
	if int32(1)<<(uint(un)%32)&17842449 != 0 {
		goto qa
	}
	uo = 0
qb:
	if uo != 0 {
		goto qc
	}
	up = 1
	uq = fj + up
	if k-cw != uq {
		fj = uq
		goto p9
	}
	aU = cx
	fk = up
	goto aY
qc:
	ur = fj - 2
	goto p2
qa:
	uo = base.B2i32(uint32(un) <= 24)
	goto qb
p3:
	uv = base.B2i32(uint32(uu) <= 20)
	goto p4
p5:
	uw = 1
	if fk^uw|base.B2i32(ut != 121) != 0 {
		aa = uw
		goto r
	}
	goto p6
m8:
	aV = 0
	if l <= aV {
		goto qd
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	uD = GU - 97
	if int32(1)<<(uint(uD)%32)&1065233 != 0 {
		goto qe
	}
	uE = 0
qf:
	if uE != 0 {
		hX = aV
		goto aZ
	}
	cy = 1
	if l == cy {
		cz = cy
		hY = cy
		goto cX
	}
	fm = cy
qg:
	GV = int32(*(*uint8)(unsafe.Add(a, uint32(b+fm))))
	uF = GV - 97
	if int32(1)<<(uint(uF)%32)&17842449 != 0 {
		goto qh
	}
	uG = 0
qi:
	if uG != 0 {
		hX = fm
		goto aZ
	}
	uH = fm + 1
	if l != uH {
		fm = uH
		goto qg
	}
	cz = l
	hY = cy
cX:
	uI = cz + 1
	if l <= uI {
		ab = aV
		goto y
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(b+uI))))
	uK = uJ - 97
	if int32(1)<<(uint(uK)%32)&1065233 != 0 {
		goto qj
	}
	uL = 0
qk:
	if uL == 0 {
		goto ql
	}
qm:
	uM = cz + 2
	if uM == l {
		ab = aV
		goto y
	}
	fn = uM
qn:
	GW = int32(*(*uint8)(unsafe.Add(a, uint32(b+fn))))
	uN = GW - 97
	if 20 < uint32(uN) {
		goto cY
	}
	if int32(1)<<(uint(uN)%32)&1065233 == 0 {
		goto cY
	}
	uO = fn + 1
	if l != uO {
		fn = uO
		goto qn
	}
	ab = aV
y:
	if ab != 0 {
		q = l
		goto e
	}
	f = e
	goto b
aZ:
	cz = hX
	hY = 0
	goto cX
qd:
	hX = aV
	goto aZ
qe:
	uE = base.B2i32(uint32(uD) <= 20)
	goto qf
qh:
	uG = base.B2i32(uint32(uF) <= 24)
	goto qi
cZ:
	uP = cA + 2
	uQ = b + uP
	hZ = 0
	cB = l - uP
	if cB <= hZ {
		aW = hZ
		fp = 1
		goto a0
	}
	GX = int32(*(*uint8)(unsafe.Add(a, uint32(uQ))))
	uR = GX - 97
	if int32(1)<<(uint(uR)%32)&17842449 != 0 {
		goto qo
	}
	uS = 0
qp:
	if uS == 0 {
		goto qq
	}
	uX = hZ
qr:
	aW = uX
	fp = 0
a0:
	uY = aW + 1
	if cB <= uY {
		goto c0
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(uQ+uY))))
	u0 = uZ - 97
	if int32(1)<<(uint(u0)%32)&1065233 != 0 {
		goto qs
	}
	u1 = 0
qt:
	if u1 == 0 {
		goto qu
	}
qv:
	if aW+2 == cB {
		goto c0
	}
	u3 = aW + cA + 4
	u4 = 1
	u5 = u3 - l
	h1 = b + u3
qw:
	GZ = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	u6 = GZ - 97
	if 20 < uint32(u6) {
		ab = u4
		goto y
	}
	if int32(1)<<(uint(u6)%32)&1065233 == 0 {
		ab = u4
		goto y
	}
	u7 = 1
	u8 = u5 + u7
	if u8 != 0 {
		u5 = u8
		h1 = h1 + u7
		goto qw
	}
c0:
	ab = 0
	goto y
qj:
	uL = base.B2i32(uint32(uK) <= 20)
	goto qk
ql:
	if hY^1|base.B2i32(uJ != 121) != 0 {
		cA = cz
		goto cZ
	}
	goto qm
qx:
	cA = fn - 1
	goto cZ
cY:
	goto qx
qo:
	uS = base.B2i32(uint32(uR) <= 24)
	goto qp
qq:
	h0 = 1
	if cB == h0 {
		aW = h0
		fp = h0
		goto a0
	}
	fo = 3
qy:
	GY = int32(*(*uint8)(unsafe.Add(a, uint32(fo+(b+cA)))))
	uT = GY - 97
	if int32(1)<<(uint(uT)%32)&17842449 != 0 {
		goto qz
	}
	uU = 0
qA:
	if uU != 0 {
		goto qB
	}
	uV = 1
	uW = fo + uV
	if l-cA != uW {
		fo = uW
		goto qy
	}
	aW = cB
	fp = uV
	goto a0
qB:
	uX = fo - 2
	goto qr
qz:
	uU = base.B2i32(uint32(uT) <= 24)
	goto qA
qs:
	u1 = base.B2i32(uint32(u0) <= 20)
	goto qt
qu:
	u2 = 1
	if fp^u2|base.B2i32(uZ != 121) != 0 {
		ab = u2
		goto y
	}
	goto qv
cs:
	Hg = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	Hh = int32(*(*uint8)(unsafe.Add(a, uint32(fl+2))))
	if Hg^28261|(Hh^116) != 0 {
		f = e
		goto b
	}
	a1 = 0
	if l <= a1 {
		goto qC
	}
	Hi = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	wc = Hi - 97
	if int32(1)<<(uint(wc)%32)&1065233 != 0 {
		goto qD
	}
	wd = 0
qE:
	if wd != 0 {
		ic = a1
		goto a1
	}
	cK = 1
	if l == cK {
		cL = cK
		id = cK
		goto c1
	}
	fy = cK
qF:
	Hj = int32(*(*uint8)(unsafe.Add(a, uint32(b+fy))))
	we = Hj - 97
	if int32(1)<<(uint(we)%32)&17842449 != 0 {
		goto qG
	}
	wf = 0
qH:
	if wf != 0 {
		ic = fy
		goto a1
	}
	wg = fy + 1
	if l != wg {
		fy = wg
		goto qF
	}
	cL = l
	id = cK
c1:
	wh = cL + 1
	if l <= wh {
		ae = a1
		goto z
	}
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(b+wh))))
	wj = wi - 97
	if int32(1)<<(uint(wj)%32)&1065233 != 0 {
		goto qI
	}
	wk = 0
qJ:
	if wk == 0 {
		goto qK
	}
qL:
	wl = cL + 2
	if wl == l {
		ae = a1
		goto z
	}
	fz = wl
qM:
	Hk = int32(*(*uint8)(unsafe.Add(a, uint32(b+fz))))
	wm = Hk - 97
	if 20 < uint32(wm) {
		goto c2
	}
	if int32(1)<<(uint(wm)%32)&1065233 == 0 {
		goto c2
	}
	wn = fz + 1
	if l != wn {
		fz = wn
		goto qM
	}
	ae = a1
z:
	if ae != 0 {
		q = l
		goto e
	}
	f = e
	goto b
m9:
	s = e - 5
	u9 = b + s
	G1 = *(*int32)(unsafe.Add(a, uint32(u9)))
	G2 = int32(*(*uint8)(unsafe.Add(a, uint32(u9+4))))
	if G1^1852140901|(G2^116) != 0 {
		goto na
	}
	aX = 0
	if s <= aX {
		goto qN
	}
	G3 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	va = G3 - 97
	if int32(1)<<(uint(va)%32)&1065233 != 0 {
		goto qO
	}
	vb = 0
qP:
	if vb != 0 {
		h2 = aX
		goto a2
	}
	cC = 1
	if s == cC {
		cD = cC
		h3 = cC
		goto c3
	}
	fq = cC
qQ:
	G4 = int32(*(*uint8)(unsafe.Add(a, uint32(b+fq))))
	vc = G4 - 97
	if int32(1)<<(uint(vc)%32)&17842449 != 0 {
		goto qR
	}
	vd = 0
qS:
	if vd != 0 {
		h2 = fq
		goto a2
	}
	ve = fq + 1
	if s != ve {
		fq = ve
		goto qQ
	}
	cD = s
	h3 = cC
c3:
	vf = cD + 1
	if s <= vf {
		ac = aX
		goto A
	}
	vg = int32(*(*uint8)(unsafe.Add(a, uint32(b+vf))))
	vh = vg - 97
	if int32(1)<<(uint(vh)%32)&1065233 != 0 {
		goto qT
	}
	vi = 0
qU:
	if vi == 0 {
		goto qV
	}
qW:
	vj = cD + 2
	if vj == s {
		ac = aX
		goto A
	}
	fr = vj
qX:
	G5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+fr))))
	vk = G5 - 97
	if 20 < uint32(vk) {
		goto c4
	}
	if int32(1)<<(uint(vk)%32)&1065233 == 0 {
		goto c4
	}
	vl = fr + 1
	if s != vl {
		fr = vl
		goto qX
	}
	ac = aX
A:
	if ac != 0 {
		q = s
		goto e
	}
	f = e
	goto b
a2:
	cD = h2
	h3 = 0
	goto c3
qN:
	h2 = aX
	goto a2
qO:
	vb = base.B2i32(uint32(va) <= 20)
	goto qP
qR:
	vd = base.B2i32(uint32(vc) <= 24)
	goto qS
c5:
	vm = cE + 2
	vn = b + vm
	h4 = 0
	cF = s - vm
	if cF <= h4 {
		aY = h4
		ft = 1
		goto a3
	}
	G6 = int32(*(*uint8)(unsafe.Add(a, uint32(vn))))
	vo = G6 - 97
	if int32(1)<<(uint(vo)%32)&17842449 != 0 {
		goto qY
	}
	vp = 0
qZ:
	if vp == 0 {
		goto q0
	}
	vu = h4
q1:
	aY = vu
	ft = 0
a3:
	vv = aY + 1
	if cF <= vv {
		goto c6
	}
	vw = int32(*(*uint8)(unsafe.Add(a, uint32(vn+vv))))
	vx = vw - 97
	if int32(1)<<(uint(vx)%32)&1065233 != 0 {
		goto q2
	}
	vy = 0
q3:
	if vy == 0 {
		goto q4
	}
q5:
	if aY+2 == cF {
		goto c6
	}
	vA = aY + cE + 4
	vB = 1
	vC = vA - s
	h6 = b + vA
q6:
	G8 = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	vD = G8 - 97
	if 20 < uint32(vD) {
		ac = vB
		goto A
	}
	if int32(1)<<(uint(vD)%32)&1065233 == 0 {
		ac = vB
		goto A
	}
	vE = 1
	vF = vC + vE
	if vF != 0 {
		vC = vF
		h6 = h6 + vE
		goto q6
	}
c6:
	ac = 0
	goto A
qT:
	vi = base.B2i32(uint32(vh) <= 20)
	goto qU
qV:
	if h3^1|base.B2i32(vg != 121) != 0 {
		cE = cD
		goto c5
	}
	goto qW
q7:
	cE = fr - 1
	goto c5
c4:
	goto q7
qY:
	vp = base.B2i32(uint32(vo) <= 24)
	goto qZ
q0:
	h5 = 1
	if cF == h5 {
		aY = h5
		ft = h5
		goto a3
	}
	fs = 3
q8:
	G7 = int32(*(*uint8)(unsafe.Add(a, uint32(fs+(b+cE)))))
	vq = G7 - 97
	if int32(1)<<(uint(vq)%32)&17842449 != 0 {
		goto q9
	}
	vr = 0
ra:
	if vr != 0 {
		goto rb
	}
	vs = 1
	vt = fs + vs
	if s-cE != vt {
		fs = vt
		goto q8
	}
	aY = cF
	ft = vs
	goto a3
rb:
	vu = fs - 2
	goto q1
q9:
	vr = base.B2i32(uint32(vq) <= 24)
	goto ra
q2:
	vy = base.B2i32(uint32(vx) <= 20)
	goto q3
q4:
	vz = 1
	if ft^vz|base.B2i32(vw != 121) != 0 {
		ac = vz
		goto A
	}
	goto q5
aK:
	cH = h7
	h8 = 0
	goto ct
nb:
	h7 = aZ
	goto aK
nc:
	vH = base.B2i32(uint32(vG) <= 20)
	goto nd
nf:
	vJ = base.B2i32(uint32(vI) <= 24)
	goto ng
c7:
	vS = cI + 2
	vT = b + vS
	h9 = 0
	cJ = t - vS
	if cJ <= h9 {
		a0 = h9
		fx = 1
		goto a4
	}
	Hd = int32(*(*uint8)(unsafe.Add(a, uint32(vT))))
	vU = Hd - 97
	if int32(1)<<(uint(vU)%32)&17842449 != 0 {
		goto rc
	}
	vV = 0
rd:
	if vV == 0 {
		goto re
	}
	v0 = h9
rf:
	a0 = v0
	fx = 0
a4:
	v1 = a0 + 1
	if cJ <= v1 {
		goto c8
	}
	v2 = int32(*(*uint8)(unsafe.Add(a, uint32(vT+v1))))
	v3 = v2 - 97
	if int32(1)<<(uint(v3)%32)&1065233 != 0 {
		goto rg
	}
	v4 = 0
rh:
	if v4 == 0 {
		goto ri
	}
rj:
	if a0+2 == cJ {
		goto c8
	}
	v6 = a0 + cI + 4
	v7 = 1
	v8 = v6 - t
	ib = b + v6
rk:
	Hf = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	v9 = Hf - 97
	if 20 < uint32(v9) {
		ad = v7
		goto q
	}
	if int32(1)<<(uint(v9)%32)&1065233 == 0 {
		ad = v7
		goto q
	}
	wa = 1
	wb = v8 + wa
	if wb != 0 {
		v8 = wb
		ib = ib + wa
		goto rk
	}
c8:
	ad = 0
	goto q
nh:
	vO = base.B2i32(uint32(vN) <= 20)
	goto ni
nj:
	if h8^1|base.B2i32(vM != 121) != 0 {
		cI = cH
		goto c7
	}
	goto nk
rl:
	cI = fv - 1
	goto c7
cu:
	goto rl
rc:
	vV = base.B2i32(uint32(vU) <= 24)
	goto rd
re:
	ia = 1
	if cJ == ia {
		a0 = ia
		fx = ia
		goto a4
	}
	fw = 3
rm:
	He = int32(*(*uint8)(unsafe.Add(a, uint32(fw+(b+cI)))))
	vW = He - 97
	if int32(1)<<(uint(vW)%32)&17842449 != 0 {
		goto rn
	}
	vX = 0
ro:
	if vX != 0 {
		goto rp
	}
	vY = 1
	vZ = fw + vY
	if t-cI != vZ {
		fw = vZ
		goto rm
	}
	a0 = cJ
	fx = vY
	goto a4
rp:
	v0 = fw - 2
	goto rf
rn:
	vX = base.B2i32(uint32(vW) <= 24)
	goto ro
rg:
	v4 = base.B2i32(uint32(v3) <= 20)
	goto rh
ri:
	v5 = 1
	if fx^v5|base.B2i32(v2 != 121) != 0 {
		ad = v5
		goto q
	}
	goto rj
a1:
	cL = ic
	id = 0
	goto c1
qC:
	ic = a1
	goto a1
qD:
	wd = base.B2i32(uint32(wc) <= 20)
	goto qE
qG:
	wf = base.B2i32(uint32(we) <= 24)
	goto qH
c9:
	wo = cM + 2
	wp = b + wo
	ie = 0
	cN = l - wo
	if cN <= ie {
		a2 = ie
		fB = 1
		goto a5
	}
	Hl = int32(*(*uint8)(unsafe.Add(a, uint32(wp))))
	wq = Hl - 97
	if int32(1)<<(uint(wq)%32)&17842449 != 0 {
		goto rq
	}
	wr = 0
rr:
	if wr == 0 {
		goto rs
	}
	ww = ie
rt:
	a2 = ww
	fB = 0
a5:
	wx = a2 + 1
	if cN <= wx {
		goto da
	}
	wy = int32(*(*uint8)(unsafe.Add(a, uint32(wp+wx))))
	wz = wy - 97
	if int32(1)<<(uint(wz)%32)&1065233 != 0 {
		goto ru
	}
	wA = 0
rv:
	if wA == 0 {
		goto rw
	}
rx:
	if a2+2 == cN {
		goto da
	}
	wC = a2 + cM + 4
	wD = 1
	wE = wC - l
	ih = b + wC
ry:
	Hn = int32(*(*uint8)(unsafe.Add(a, uint32(ih))))
	wF = Hn - 97
	if 20 < uint32(wF) {
		ae = wD
		goto z
	}
	if int32(1)<<(uint(wF)%32)&1065233 == 0 {
		ae = wD
		goto z
	}
	wG = 1
	wH = wE + wG
	if wH != 0 {
		wE = wH
		ih = ih + wG
		goto ry
	}
da:
	ae = 0
	goto z
qI:
	wk = base.B2i32(uint32(wj) <= 20)
	goto qJ
qK:
	if id^1|base.B2i32(wi != 121) != 0 {
		cM = cL
		goto c9
	}
	goto qL
rz:
	cM = fz - 1
	goto c9
c2:
	goto rz
rq:
	wr = base.B2i32(uint32(wq) <= 24)
	goto rr
rs:
	ig = 1
	if cN == ig {
		a2 = ig
		fB = ig
		goto a5
	}
	fA = 3
rA:
	Hm = int32(*(*uint8)(unsafe.Add(a, uint32(fA+(b+cM)))))
	ws = Hm - 97
	if int32(1)<<(uint(ws)%32)&17842449 != 0 {
		goto rB
	}
	wt = 0
rC:
	if wt != 0 {
		goto rD
	}
	wu = 1
	wv = fA + wu
	if l-cM != wv {
		fA = wv
		goto rA
	}
	a2 = cN
	fB = wu
	goto a5
rD:
	ww = fA - 2
	goto rt
rB:
	wt = base.B2i32(uint32(ws) <= 24)
	goto rC
ru:
	wA = base.B2i32(uint32(wz) <= 20)
	goto rv
rw:
	wB = 1
	if fB^wB|base.B2i32(wy != 121) != 0 {
		ae = wB
		goto z
	}
	goto rx
mV:
	u = e - 3
	ii = b + u
	Ho = int32(*(*uint16)(unsafe.Add(a, uint32(ii))))
	Hp = int32(*(*uint8)(unsafe.Add(a, uint32(ii+2))))
	if Ho^28521|(Hp^110) != 0 {
		goto mW
	}
	wI = 1
	Hq = int32(*(*uint8)(unsafe.Add(a, uint32(ii-wI))))
	if uint32(wI) < uint32((Hq-115)&255) {
		f = e
		goto b
	}
	a3 = 0
	if u <= a3 {
		goto rE
	}
	Hr = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	wJ = Hr - 97
	if int32(1)<<(uint(wJ)%32)&1065233 != 0 {
		goto rF
	}
	wK = 0
rG:
	if wK != 0 {
		ij = a3
		goto a6
	}
	cO = 1
	if u == cO {
		cP = cO
		ik = cO
		goto db
	}
	fC = cO
rH:
	Hs = int32(*(*uint8)(unsafe.Add(a, uint32(b+fC))))
	wL = Hs - 97
	if int32(1)<<(uint(wL)%32)&17842449 != 0 {
		goto rI
	}
	wM = 0
rJ:
	if wM != 0 {
		ij = fC
		goto a6
	}
	wN = fC + 1
	if u != wN {
		fC = wN
		goto rH
	}
	cP = u
	ik = cO
db:
	wO = cP + 1
	if u <= wO {
		af = a3
		goto B
	}
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(b+wO))))
	wQ = wP - 97
	if int32(1)<<(uint(wQ)%32)&1065233 != 0 {
		goto rK
	}
	wR = 0
rL:
	if wR == 0 {
		goto rM
	}
rN:
	wS = cP + 2
	if wS == u {
		af = a3
		goto B
	}
	fD = wS
rO:
	Ht = int32(*(*uint8)(unsafe.Add(a, uint32(b+fD))))
	wT = Ht - 97
	if 20 < uint32(wT) {
		goto dc
	}
	if int32(1)<<(uint(wT)%32)&1065233 == 0 {
		goto dc
	}
	wU = fD + 1
	if u != wU {
		fD = wU
		goto rO
	}
	af = a3
B:
	if af != 0 {
		q = u
		goto e
	}
	f = e
	goto b
a6:
	cP = ij
	ik = 0
	goto db
rE:
	ij = a3
	goto a6
rF:
	wK = base.B2i32(uint32(wJ) <= 20)
	goto rG
rI:
	wM = base.B2i32(uint32(wL) <= 24)
	goto rJ
dd:
	wV = cQ + 2
	wW = b + wV
	il = 0
	cR = u - wV
	if cR <= il {
		a4 = il
		fF = 1
		goto a7
	}
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(wW))))
	wX = Hu - 97
	if int32(1)<<(uint(wX)%32)&17842449 != 0 {
		goto rP
	}
	wY = 0
rQ:
	if wY == 0 {
		goto rR
	}
	w3 = il
rS:
	a4 = w3
	fF = 0
a7:
	w4 = a4 + 1
	if cR <= w4 {
		goto de
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(wW+w4))))
	w6 = w5 - 97
	if int32(1)<<(uint(w6)%32)&1065233 != 0 {
		goto rT
	}
	w7 = 0
rU:
	if w7 == 0 {
		goto rV
	}
rW:
	if a4+2 == cR {
		goto de
	}
	w9 = a4 + cQ + 4
	xa = 1
	xb = w9 - u
	in = b + w9
rX:
	Hw = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	xc = Hw - 97
	if 20 < uint32(xc) {
		af = xa
		goto B
	}
	if int32(1)<<(uint(xc)%32)&1065233 == 0 {
		af = xa
		goto B
	}
	xd = 1
	xe = xb + xd
	if xe != 0 {
		xb = xe
		in = in + xd
		goto rX
	}
de:
	af = 0
	goto B
rK:
	wR = base.B2i32(uint32(wQ) <= 20)
	goto rL
rM:
	if ik^1|base.B2i32(wP != 121) != 0 {
		cQ = cP
		goto dd
	}
	goto rN
rY:
	cQ = fD - 1
	goto dd
dc:
	goto rY
rP:
	wY = base.B2i32(uint32(wX) <= 24)
	goto rQ
rR:
	im = 1
	if cR == im {
		a4 = im
		fF = im
		goto a7
	}
	fE = 3
rZ:
	Hv = int32(*(*uint8)(unsafe.Add(a, uint32(fE+(b+cQ)))))
	wZ = Hv - 97
	if int32(1)<<(uint(wZ)%32)&17842449 != 0 {
		goto r0
	}
	w0 = 0
r1:
	if w0 != 0 {
		goto r2
	}
	w1 = 1
	w2 = fE + w1
	if u-cQ != w2 {
		fE = w2
		goto rZ
	}
	a4 = cR
	fF = w1
	goto a7
r2:
	w3 = fE - 2
	goto rS
r0:
	w0 = base.B2i32(uint32(wZ) <= 24)
	goto r1
rT:
	w7 = base.B2i32(uint32(w6) <= 20)
	goto rU
rV:
	w8 = 1
	if fF^w8|base.B2i32(w5 != 121) != 0 {
		af = w8
		goto B
	}
	goto rW
aJ:
	cT = io
	ip = 0
	goto cq
mX:
	io = a5
	goto aJ
mY:
	xg = base.B2i32(uint32(xf) <= 20)
	goto mZ
m1:
	xi = base.B2i32(uint32(xh) <= 24)
	goto m2
df:
	xr = cU + 2
	xs = b + xr
	iq = 0
	cV = g - xr
	if cV <= iq {
		a6 = iq
		fJ = 1
		goto a8
	}
	HB = int32(*(*uint8)(unsafe.Add(a, uint32(xs))))
	xt = HB - 97
	if int32(1)<<(uint(xt)%32)&17842449 != 0 {
		goto r3
	}
	xu = 0
r4:
	if xu == 0 {
		goto r5
	}
	xz = iq
r6:
	a6 = xz
	fJ = 0
a8:
	xA = a6 + 1
	if cV <= xA {
		goto dg
	}
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(xs+xA))))
	xC = xB - 97
	if int32(1)<<(uint(xC)%32)&1065233 != 0 {
		goto r7
	}
	xD = 0
r8:
	if xD == 0 {
		goto r9
	}
sa:
	if a6+2 == cV {
		goto dg
	}
	xF = a6 + cU + 4
	xG = 1
	xH = xF - g
	is = b + xF
sb:
	HD = int32(*(*uint8)(unsafe.Add(a, uint32(is))))
	xI = HD - 97
	if 20 < uint32(xI) {
		ag = xG
		goto p
	}
	if int32(1)<<(uint(xI)%32)&1065233 == 0 {
		ag = xG
		goto p
	}
	xJ = 1
	xK = xH + xJ
	if xK != 0 {
		xH = xK
		is = is + xJ
		goto sb
	}
dg:
	ag = 0
	goto p
m3:
	xn = base.B2i32(uint32(xm) <= 20)
	goto m4
m5:
	if ip^1|base.B2i32(xl != 121) != 0 {
		cU = cT
		goto df
	}
	goto m6
sc:
	cU = fH - 1
	goto df
cr:
	goto sc
r3:
	xu = base.B2i32(uint32(xt) <= 24)
	goto r4
r5:
	ir = 1
	if cV == ir {
		a6 = ir
		fJ = ir
		goto a8
	}
	fI = 3
sd:
	HC = int32(*(*uint8)(unsafe.Add(a, uint32(fI+(b+cU)))))
	xv = HC - 97
	if int32(1)<<(uint(xv)%32)&17842449 != 0 {
		goto se
	}
	xw = 0
sf:
	if xw != 0 {
		goto sg
	}
	xx = 1
	xy = fI + xx
	if g-cU != xy {
		fI = xy
		goto sd
	}
	a6 = cV
	fJ = xx
	goto a8
sg:
	xz = fI - 2
	goto r6
se:
	xw = base.B2i32(uint32(xv) <= 24)
	goto sf
r7:
	xD = base.B2i32(uint32(xC) <= 20)
	goto r8
r9:
	xE = 1
	if fJ^xE|base.B2i32(xB != 121) != 0 {
		ag = xE
		goto p
	}
	goto sa
aI:
	cX = it
	iu = 0
	goto co
mK:
	it = a7
	goto aI
mL:
	xN = base.B2i32(uint32(xM) <= 20)
	goto mM
mO:
	xP = base.B2i32(uint32(xO) <= 24)
	goto mP
dh:
	xY = cY + 2
	xZ = b + xY
	iv = 0
	cZ = v - xY
	if cZ <= iv {
		a8 = iv
		fN = 1
		goto a9
	}
	HJ = int32(*(*uint8)(unsafe.Add(a, uint32(xZ))))
	x0 = HJ - 97
	if int32(1)<<(uint(x0)%32)&17842449 != 0 {
		goto sh
	}
	x1 = 0
si:
	if x1 == 0 {
		goto sj
	}
	x6 = iv
sk:
	a8 = x6
	fN = 0
a9:
	x7 = a8 + 1
	if cZ <= x7 {
		goto di
	}
	x8 = int32(*(*uint8)(unsafe.Add(a, uint32(xZ+x7))))
	x9 = x8 - 97
	if int32(1)<<(uint(x9)%32)&1065233 != 0 {
		goto sl
	}
	ya = 0
sm:
	if ya == 0 {
		goto sn
	}
so:
	if a8+2 == cZ {
		goto di
	}
	yc = a8 + cY + 4
	yd = 1
	ye = yc - v
	ix = b + yc
sp:
	HL = int32(*(*uint8)(unsafe.Add(a, uint32(ix))))
	yf = HL - 97
	if 20 < uint32(yf) {
		ah = yd
		goto o
	}
	if int32(1)<<(uint(yf)%32)&1065233 == 0 {
		ah = yd
		goto o
	}
	yg = 1
	yh = ye + yg
	if yh != 0 {
		ye = yh
		ix = ix + yg
		goto sp
	}
di:
	ah = 0
	goto o
mQ:
	xU = base.B2i32(uint32(xT) <= 20)
	goto mR
mS:
	if iu^1|base.B2i32(xS != 121) != 0 {
		cY = cX
		goto dh
	}
	goto mT
sq:
	cY = fL - 1
	goto dh
cp:
	goto sq
sh:
	x1 = base.B2i32(uint32(x0) <= 24)
	goto si
sj:
	iw = 1
	if cZ == iw {
		a8 = iw
		fN = iw
		goto a9
	}
	fM = 3
sr:
	HK = int32(*(*uint8)(unsafe.Add(a, uint32(fM+(b+cY)))))
	x2 = HK - 97
	if int32(1)<<(uint(x2)%32)&17842449 != 0 {
		goto ss
	}
	x3 = 0
st:
	if x3 != 0 {
		goto su
	}
	x4 = 1
	x5 = fM + x4
	if v-cY != x5 {
		fM = x5
		goto sr
	}
	a8 = cZ
	fN = x4
	goto a9
su:
	x6 = fM - 2
	goto sk
ss:
	x3 = base.B2i32(uint32(x2) <= 24)
	goto st
sl:
	ya = base.B2i32(uint32(x9) <= 20)
	goto sm
sn:
	yb = 1
	if fN^yb|base.B2i32(x8 != 121) != 0 {
		ah = yb
		goto o
	}
	goto so
my:
	a9 = 0
	if n <= a9 {
		goto sv
	}
	HO = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	yj = HO - 97
	if int32(1)<<(uint(yj)%32)&1065233 != 0 {
		goto sw
	}
	yk = 0
sx:
	if yk != 0 {
		iz = a9
		goto ba
	}
	c0 = 1
	if n == c0 {
		c1 = c0
		iA = c0
		goto dj
	}
	fO = c0
sy:
	HP = int32(*(*uint8)(unsafe.Add(a, uint32(b+fO))))
	yl = HP - 97
	if int32(1)<<(uint(yl)%32)&17842449 != 0 {
		goto sz
	}
	ym = 0
sA:
	if ym != 0 {
		iz = fO
		goto ba
	}
	yn = fO + 1
	if n != yn {
		fO = yn
		goto sy
	}
	c1 = n
	iA = c0
dj:
	yo = c1 + 1
	if n <= yo {
		ai = a9
		goto C
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(b+yo))))
	yq = yp - 97
	if int32(1)<<(uint(yq)%32)&1065233 != 0 {
		goto sB
	}
	yr = 0
sC:
	if yr == 0 {
		goto sD
	}
sE:
	ys = c1 + 2
	if ys == n {
		ai = a9
		goto C
	}
	fP = ys
sF:
	HQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+fP))))
	yt = HQ - 97
	if 20 < uint32(yt) {
		goto dk
	}
	if int32(1)<<(uint(yt)%32)&1065233 == 0 {
		goto dk
	}
	yu = fP + 1
	if n != yu {
		fP = yu
		goto sF
	}
	ai = a9
C:
	if ai != 0 {
		q = n
		goto e
	}
	f = e
	goto b
ba:
	c1 = iz
	iA = 0
	goto dj
sv:
	iz = a9
	goto ba
sw:
	yk = base.B2i32(uint32(yj) <= 20)
	goto sx
sz:
	ym = base.B2i32(uint32(yl) <= 24)
	goto sA
dl:
	yv = c2 + 2
	yw = b + yv
	iB = 0
	c3 = n - yv
	if c3 <= iB {
		ba = iB
		fR = 1
		goto bb
	}
	HR = int32(*(*uint8)(unsafe.Add(a, uint32(yw))))
	yx = HR - 97
	if int32(1)<<(uint(yx)%32)&17842449 != 0 {
		goto sG
	}
	yy = 0
sH:
	if yy == 0 {
		goto sI
	}
	yD = iB
sJ:
	ba = yD
	fR = 0
bb:
	yE = ba + 1
	if c3 <= yE {
		goto dm
	}
	yF = int32(*(*uint8)(unsafe.Add(a, uint32(yw+yE))))
	yG = yF - 97
	if int32(1)<<(uint(yG)%32)&1065233 != 0 {
		goto sK
	}
	yH = 0
sL:
	if yH == 0 {
		goto sM
	}
sN:
	if ba+2 == c3 {
		goto dm
	}
	yJ = ba + c2 + 4
	yK = 1
	yL = yJ - n
	iD = b + yJ
sO:
	HT = int32(*(*uint8)(unsafe.Add(a, uint32(iD))))
	yM = HT - 97
	if 20 < uint32(yM) {
		ai = yK
		goto C
	}
	if int32(1)<<(uint(yM)%32)&1065233 == 0 {
		ai = yK
		goto C
	}
	yN = 1
	yO = yL + yN
	if yO != 0 {
		yL = yO
		iD = iD + yN
		goto sO
	}
dm:
	ai = 0
	goto C
sB:
	yr = base.B2i32(uint32(yq) <= 20)
	goto sC
sD:
	if iA^1|base.B2i32(yp != 121) != 0 {
		c2 = c1
		goto dl
	}
	goto sE
sP:
	c2 = fP - 1
	goto dl
dk:
	goto sP
sG:
	yy = base.B2i32(uint32(yx) <= 24)
	goto sH
sI:
	iC = 1
	if c3 == iC {
		ba = iC
		fR = iC
		goto bb
	}
	fQ = 3
sQ:
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+(b+c2)))))
	yz = HS - 97
	if int32(1)<<(uint(yz)%32)&17842449 != 0 {
		goto sR
	}
	yA = 0
sS:
	if yA != 0 {
		goto sT
	}
	yB = 1
	yC = fQ + yB
	if n-c2 != yC {
		fQ = yC
		goto sQ
	}
	ba = c3
	fR = yB
	goto bb
sT:
	yD = fQ - 2
	goto sJ
sR:
	yA = base.B2i32(uint32(yz) <= 24)
	goto sS
sK:
	yH = base.B2i32(uint32(yG) <= 20)
	goto sL
sM:
	yI = 1
	if fR^yI|base.B2i32(yF != 121) != 0 {
		ai = yI
		goto C
	}
	goto sN
aH:
	c5 = iE
	iF = 0
	goto cm
mz:
	iE = bb
	goto aH
mA:
	yQ = base.B2i32(uint32(yP) <= 20)
	goto mB
mD:
	yS = base.B2i32(uint32(yR) <= 24)
	goto mE
dn:
	y1 = c6 + 2
	y2 = b + y1
	iG = 0
	c7 = n - y1
	if c7 <= iG {
		bc = iG
		fV = 1
		goto bc
	}
	HZ = int32(*(*uint8)(unsafe.Add(a, uint32(y2))))
	y3 = HZ - 97
	if int32(1)<<(uint(y3)%32)&17842449 != 0 {
		goto sU
	}
	y4 = 0
sV:
	if y4 == 0 {
		goto sW
	}
	y9 = iG
sX:
	bc = y9
	fV = 0
bc:
	za = bc + 1
	if c7 <= za {
		goto do
	}
	zb = int32(*(*uint8)(unsafe.Add(a, uint32(y2+za))))
	zc = zb - 97
	if int32(1)<<(uint(zc)%32)&1065233 != 0 {
		goto sY
	}
	zd = 0
sZ:
	if zd == 0 {
		goto s0
	}
s1:
	if bc+2 == c7 {
		goto do
	}
	zf = bc + c6 + 4
	zg = 1
	zh = zf - n
	iI = b + zf
s2:
	H1 = int32(*(*uint8)(unsafe.Add(a, uint32(iI))))
	zi = H1 - 97
	if 20 < uint32(zi) {
		aj = zg
		goto n
	}
	if int32(1)<<(uint(zi)%32)&1065233 == 0 {
		aj = zg
		goto n
	}
	zj = 1
	zk = zh + zj
	if zk != 0 {
		zh = zk
		iI = iI + zj
		goto s2
	}
do:
	aj = 0
	goto n
mF:
	yX = base.B2i32(uint32(yW) <= 20)
	goto mG
mH:
	if iF^1|base.B2i32(yV != 121) != 0 {
		c6 = c5
		goto dn
	}
	goto mI
s3:
	c6 = fT - 1
	goto dn
cn:
	goto s3
sU:
	y4 = base.B2i32(uint32(y3) <= 24)
	goto sV
sW:
	iH = 1
	if c7 == iH {
		bc = iH
		fV = iH
		goto bc
	}
	fU = 3
s4:
	H0 = int32(*(*uint8)(unsafe.Add(a, uint32(fU+(b+c6)))))
	y5 = H0 - 97
	if int32(1)<<(uint(y5)%32)&17842449 != 0 {
		goto s5
	}
	y6 = 0
s6:
	if y6 != 0 {
		goto s7
	}
	y7 = 1
	y8 = fU + y7
	if n-c6 != y8 {
		fU = y8
		goto s4
	}
	bc = c7
	fV = y7
	goto bc
s7:
	y9 = fU - 2
	goto sX
s5:
	y6 = base.B2i32(uint32(y5) <= 24)
	goto s6
sY:
	zd = base.B2i32(uint32(zc) <= 20)
	goto sZ
s0:
	ze = 1
	if fV^ze|base.B2i32(zb != 121) != 0 {
		aj = ze
		goto n
	}
	goto s1
aG:
	c9 = iJ
	iK = 0
	goto ck
mn:
	iJ = bd
	goto aG
mo:
	zn = base.B2i32(uint32(zm) <= 20)
	goto mp
mr:
	zp = base.B2i32(uint32(zo) <= 24)
	goto ms
dp:
	zy = da + 2
	zz = b + zy
	iL = 0
	db = w - zy
	if db <= iL {
		be = iL
		fZ = 1
		goto bd
	}
	H7 = int32(*(*uint8)(unsafe.Add(a, uint32(zz))))
	zA = H7 - 97
	if int32(1)<<(uint(zA)%32)&17842449 != 0 {
		goto s8
	}
	zB = 0
s9:
	if zB == 0 {
		goto ta
	}
	zG = iL
tb:
	be = zG
	fZ = 0
bd:
	zH = be + 1
	if db <= zH {
		goto dq
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(zz+zH))))
	zJ = zI - 97
	if int32(1)<<(uint(zJ)%32)&1065233 != 0 {
		goto tc
	}
	zK = 0
td:
	if zK == 0 {
		goto te
	}
tf:
	if be+2 == db {
		goto dq
	}
	zM = be + da + 4
	zN = 1
	zO = zM - w
	iN = b + zM
tg:
	H9 = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	zP = H9 - 97
	if 20 < uint32(zP) {
		ak = zN
		goto m
	}
	if int32(1)<<(uint(zP)%32)&1065233 == 0 {
		ak = zN
		goto m
	}
	zQ = 1
	zR = zO + zQ
	if zR != 0 {
		zO = zR
		iN = iN + zQ
		goto tg
	}
dq:
	ak = 0
	goto m
mt:
	zu = base.B2i32(uint32(zt) <= 20)
	goto mu
mv:
	if iK^1|base.B2i32(zs != 121) != 0 {
		da = c9
		goto dp
	}
	goto mw
th:
	da = fX - 1
	goto dp
cl:
	goto th
s8:
	zB = base.B2i32(uint32(zA) <= 24)
	goto s9
ta:
	iM = 1
	if db == iM {
		be = iM
		fZ = iM
		goto bd
	}
	fY = 3
ti:
	H8 = int32(*(*uint8)(unsafe.Add(a, uint32(fY+(b+da)))))
	zC = H8 - 97
	if int32(1)<<(uint(zC)%32)&17842449 != 0 {
		goto tj
	}
	zD = 0
tk:
	if zD != 0 {
		goto tl
	}
	zE = 1
	zF = fY + zE
	if w-da != zF {
		fY = zF
		goto ti
	}
	be = db
	fZ = zE
	goto bd
tl:
	zG = fY - 2
	goto tb
tj:
	zD = base.B2i32(uint32(zC) <= 24)
	goto tk
tc:
	zK = base.B2i32(uint32(zJ) <= 20)
	goto td
te:
	zL = 1
	if fZ^zL|base.B2i32(zI != 121) != 0 {
		ak = zL
		goto m
	}
	goto tf
aF:
	dd = iO
	iP = 0
	goto ci
mc:
	iO = bf
	goto aF
md:
	zU = base.B2i32(uint32(zT) <= 20)
	goto me
mg:
	zW = base.B2i32(uint32(zV) <= 24)
	goto mh
dr:
	z5 = de + 2
	z6 = b + z5
	iQ = 0
	df = x - z5
	if df <= iQ {
		bg = iQ
		f3 = 1
		goto be
	}
	If = int32(*(*uint8)(unsafe.Add(a, uint32(z6))))
	z7 = If - 97
	if int32(1)<<(uint(z7)%32)&17842449 != 0 {
		goto tm
	}
	z8 = 0
tn:
	if z8 == 0 {
		goto to
	}
	Ad = iQ
tp:
	bg = Ad
	f3 = 0
be:
	Ae = bg + 1
	if df <= Ae {
		goto ds
	}
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(z6+Ae))))
	Ag = Af - 97
	if int32(1)<<(uint(Ag)%32)&1065233 != 0 {
		goto tq
	}
	Ah = 0
tr:
	if Ah == 0 {
		goto ts
	}
tt:
	if bg+2 == df {
		goto ds
	}
	Aj = bg + de + 4
	Ak = 1
	Al = Aj - x
	iS = b + Aj
tu:
	Ih = int32(*(*uint8)(unsafe.Add(a, uint32(iS))))
	Am = Ih - 97
	if 20 < uint32(Am) {
		al = Ak
		goto l
	}
	if int32(1)<<(uint(Am)%32)&1065233 == 0 {
		al = Ak
		goto l
	}
	An = 1
	Ao = Al + An
	if Ao != 0 {
		Al = Ao
		iS = iS + An
		goto tu
	}
ds:
	al = 0
	goto l
mi:
	z1 = base.B2i32(uint32(z0) <= 20)
	goto mj
mk:
	if iP^1|base.B2i32(zZ != 121) != 0 {
		de = dd
		goto dr
	}
	goto ml
tv:
	de = f1 - 1
	goto dr
cj:
	goto tv
tm:
	z8 = base.B2i32(uint32(z7) <= 24)
	goto tn
to:
	iR = 1
	if df == iR {
		bg = iR
		f3 = iR
		goto be
	}
	f2 = 3
tw:
	Ig = int32(*(*uint8)(unsafe.Add(a, uint32(f2+(b+de)))))
	z9 = Ig - 97
	if int32(1)<<(uint(z9)%32)&17842449 != 0 {
		goto tx
	}
	Aa = 0
ty:
	if Aa != 0 {
		goto tz
	}
	Ab = 1
	Ac = f2 + Ab
	if x-de != Ac {
		f2 = Ac
		goto tw
	}
	bg = df
	f3 = Ab
	goto be
tz:
	Ad = f2 - 2
	goto tp
tx:
	Aa = base.B2i32(uint32(z9) <= 24)
	goto ty
tq:
	Ah = base.B2i32(uint32(Ag) <= 20)
	goto tr
ts:
	Ai = 1
	if f3^Ai|base.B2i32(Af != 121) != 0 {
		al = Ai
		goto l
	}
	goto tt
aE:
	dh = iT
	iU = 0
	goto cg
l1:
	iT = bh
	goto aE
l2:
	Ar = base.B2i32(uint32(Aq) <= 20)
	goto l3
l5:
	At = base.B2i32(uint32(As) <= 24)
	goto l6
dt:
	AC = di + 2
	AD = b + AC
	iV = 0
	dj = y - AC
	if dj <= iV {
		bi = iV
		f7 = 1
		goto bf
	}
	In = int32(*(*uint8)(unsafe.Add(a, uint32(AD))))
	AE = In - 97
	if int32(1)<<(uint(AE)%32)&17842449 != 0 {
		goto tA
	}
	AF = 0
tB:
	if AF == 0 {
		goto tC
	}
	AK = iV
tD:
	bi = AK
	f7 = 0
bf:
	AL = bi + 1
	if dj <= AL {
		goto du
	}
	AM = int32(*(*uint8)(unsafe.Add(a, uint32(AD+AL))))
	AN = AM - 97
	if int32(1)<<(uint(AN)%32)&1065233 != 0 {
		goto tE
	}
	AO = 0
tF:
	if AO == 0 {
		goto tG
	}
tH:
	if bi+2 == dj {
		goto du
	}
	AQ = bi + di + 4
	AR = 1
	AS = AQ - y
	iX = b + AQ
tI:
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	AT = Ip - 97
	if 20 < uint32(AT) {
		am = AR
		goto k
	}
	if int32(1)<<(uint(AT)%32)&1065233 == 0 {
		am = AR
		goto k
	}
	AU = 1
	AV = AS + AU
	if AV != 0 {
		AS = AV
		iX = iX + AU
		goto tI
	}
du:
	am = 0
	goto k
l7:
	Ay = base.B2i32(uint32(Ax) <= 20)
	goto l8
l9:
	if iU^1|base.B2i32(Aw != 121) != 0 {
		di = dh
		goto dt
	}
	goto ma
tJ:
	di = f5 - 1
	goto dt
ch:
	goto tJ
tA:
	AF = base.B2i32(uint32(AE) <= 24)
	goto tB
tC:
	iW = 1
	if dj == iW {
		bi = iW
		f7 = iW
		goto bf
	}
	f6 = 3
tK:
	Io = int32(*(*uint8)(unsafe.Add(a, uint32(f6+(b+di)))))
	AG = Io - 97
	if int32(1)<<(uint(AG)%32)&17842449 != 0 {
		goto tL
	}
	AH = 0
tM:
	if AH != 0 {
		goto tN
	}
	AI = 1
	AJ = f6 + AI
	if y-di != AJ {
		f6 = AJ
		goto tK
	}
	bi = dj
	f7 = AI
	goto bf
tN:
	AK = f6 - 2
	goto tD
tL:
	AH = base.B2i32(uint32(AG) <= 24)
	goto tM
tE:
	AO = base.B2i32(uint32(AN) <= 20)
	goto tF
tG:
	AP = 1
	if f7^AP|base.B2i32(AM != 121) != 0 {
		am = AP
		goto k
	}
	goto tH
H:
	dl = iY
	iZ = 0
	goto bm
ed:
	iY = bj
	goto H
ee:
	AY = base.B2i32(uint32(AX) <= 20)
	goto ef
eh:
	A0 = base.B2i32(uint32(AZ) <= 24)
	goto ei
dv:
	A9 = dm + 2
	Ba = b + A9
	i0 = 0
	dn = o - A9
	if dn <= i0 {
		bk = i0
		gb = 1
		goto bg
	}
	Iu = int32(*(*uint8)(unsafe.Add(a, uint32(Ba))))
	Bb = Iu - 97
	if int32(1)<<(uint(Bb)%32)&17842449 != 0 {
		goto tO
	}
	Bc = 0
tP:
	if Bc == 0 {
		goto tQ
	}
	Bh = i0
tR:
	bk = Bh
	gb = 0
bg:
	Bi = bk + 1
	if dn <= Bi {
		goto dw
	}
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(Ba+Bi))))
	Bk = Bj - 97
	if int32(1)<<(uint(Bk)%32)&1065233 != 0 {
		goto tS
	}
	Bl = 0
tT:
	if Bl == 0 {
		goto tU
	}
tV:
	if bk+2 == dn {
		goto dw
	}
	Bn = bk + dm + 4
	Bo = 1
	Bp = Bn - o
	i2 = b + Bn
tW:
	Iw = int32(*(*uint8)(unsafe.Add(a, uint32(i2))))
	Bq = Iw - 97
	if 20 < uint32(Bq) {
		an = Bo
		goto h
	}
	if int32(1)<<(uint(Bq)%32)&1065233 == 0 {
		an = Bo
		goto h
	}
	Br = 1
	Bs = Bp + Br
	if Bs != 0 {
		Bp = Bs
		i2 = i2 + Br
		goto tW
	}
dw:
	an = 0
	goto h
ej:
	A5 = base.B2i32(uint32(A4) <= 20)
	goto ek
el:
	if iZ^1|base.B2i32(A3 != 121) != 0 {
		dm = dl
		goto dv
	}
	goto em
tX:
	dm = f9 - 1
	goto dv
bn:
	goto tX
tO:
	Bc = base.B2i32(uint32(Bb) <= 24)
	goto tP
tQ:
	i1 = 1
	if dn == i1 {
		bk = i1
		gb = i1
		goto bg
	}
	ga = 3
tY:
	Iv = int32(*(*uint8)(unsafe.Add(a, uint32(ga+(b+dm)))))
	Bd = Iv - 97
	if int32(1)<<(uint(Bd)%32)&17842449 != 0 {
		goto tZ
	}
	Be = 0
t0:
	if Be != 0 {
		goto t1
	}
	Bf = 1
	Bg = ga + Bf
	if o-dm != Bg {
		ga = Bg
		goto tY
	}
	bk = dn
	gb = Bf
	goto bg
t1:
	Bh = ga - 2
	goto tR
tZ:
	Be = base.B2i32(uint32(Bd) <= 24)
	goto t0
tS:
	Bl = base.B2i32(uint32(Bk) <= 20)
	goto tT
tU:
	Bm = 1
	if gb^Bm|base.B2i32(Bj != 121) != 0 {
		an = Bm
		goto h
	}
	goto tV
J:
	dp = i3
	i4 = 0
	goto bo
eo:
	i3 = bl
	goto J
ep:
	Bu = base.B2i32(uint32(Bt) <= 20)
	goto eq
es:
	Bw = base.B2i32(uint32(Bv) <= 24)
	goto et
dx:
	BF = dq + 2
	BG = b + BF
	dr = o - BF
	if dr <= 0 {
		goto t2
	}
	BH = 0
	IA = int32(*(*uint8)(unsafe.Add(a, uint32(BG))))
	BI = IA - 97
	if int32(1)<<(uint(BI)%32)&17842449 != 0 {
		goto t3
	}
	BJ = BH
t4:
	if BJ == 0 {
		goto t5
	}
	BN = BH
t6:
	bm = BN
	gg = 0
bh:
	BO = bm + 1
	if dr <= BO {
		J = 1
		goto f
	}
	BP = int32(*(*uint8)(unsafe.Add(a, uint32(BG+BO))))
	BQ = BP - 97
	if int32(1)<<(uint(BQ)%32)&1065233 != 0 {
		goto t7
	}
	BR = 0
t8:
	if BR == 0 {
		goto t9
	}
ua:
	if bm+2 == dr {
		J = 1
		goto f
	}
	BT = bm + dq + 4
	BU = BT - o
	i5 = b + BT
ub:
	BV = 0
	IC = int32(*(*uint8)(unsafe.Add(a, uint32(i5))))
	BW = IC - 97
	if 20 < uint32(BW) {
		J = BV
		goto f
	}
	if int32(1)<<(uint(BW)%32)&1065233 == 0 {
		J = BV
		goto f
	}
	i6 = 1
	BX = BU + i6
	if BX != 0 {
		BU = BX
		i5 = i5 + i6
		goto ub
	}
	J = i6
	goto f
eu:
	BB = base.B2i32(uint32(BA) <= 20)
	goto ev
ew:
	if i4^1|base.B2i32(Bz != 121) != 0 {
		dq = dp
		goto dx
	}
	goto ex
uc:
	dq = gd - 1
	goto dx
bp:
	goto uc
t2:
	bm = 0
	gg = 1
	goto bh
t3:
	BJ = base.B2i32(uint32(BI) <= 24)
	goto t4
t5:
	ge = 1
	if dr == ge {
		bm = ge
		gg = ge
		goto bh
	}
	gf = 3
ud:
	IB = int32(*(*uint8)(unsafe.Add(a, uint32(gf+(b+dq)))))
	BK = IB - 97
	if int32(1)<<(uint(BK)%32)&17842449 != 0 {
		goto ue
	}
	BL = 0
uf:
	if BL != 0 {
		goto ug
	}
	BM = gf + 1
	if o-dq != BM {
		gf = BM
		goto ud
	}
	bm = dr
	gg = ge
	goto bh
ug:
	BN = gf - 2
	goto t6
ue:
	BL = base.B2i32(uint32(BK) <= 24)
	goto uf
t7:
	BR = base.B2i32(uint32(BQ) <= 20)
	goto t8
t9:
	BS = 0
	if base.B2i32(gg == BS)|base.B2i32(BP != 121) != 0 {
		J = BS
		goto f
	}
	goto ua
eA:
	if int32(base.Ui32(int32(1065233))>>(uint(B1)%32))&1 != 0 {
		i9 = 0
		goto eC
	}
	goto eB
L:
	dt = ja
	jb = 0
	goto bq
eD:
	ja = bn
	goto L
eE:
	B6 = base.B2i32(uint32(B5) <= 20)
	goto eF
eH:
	B8 = base.B2i32(uint32(B7) <= 24)
	goto eI
dy:
	Ch = du + 2
	Ci = b + Ch
	jc = 0
	dv = z - Ch
	if dv <= jc {
		bo = jc
		gk = 1
		goto bi
	}
	IJ = int32(*(*uint8)(unsafe.Add(a, uint32(Ci))))
	Cj = IJ - 97
	if int32(1)<<(uint(Cj)%32)&17842449 != 0 {
		goto uh
	}
	Ck = 0
ui:
	if Ck == 0 {
		goto uj
	}
	Cp = jc
uk:
	bo = Cp
	gk = 0
bi:
	Cq = bo + 1
	if dv <= Cq {
		goto dz
	}
	Cr = int32(*(*uint8)(unsafe.Add(a, uint32(Ci+Cq))))
	Cs = Cr - 97
	if int32(1)<<(uint(Cs)%32)&1065233 != 0 {
		goto ul
	}
	Ct = 0
um:
	if Ct == 0 {
		goto un
	}
uo:
	if bo+2 == dv {
		goto dz
	}
	Cv = bo + du + 4
	Cw = 1
	Cx = Cv - z
	je = b + Cv
up:
	IL = int32(*(*uint8)(unsafe.Add(a, uint32(je))))
	Cy = IL - 97
	if 20 < uint32(Cy) {
		ao = Cw
		goto i
	}
	if int32(1)<<(uint(Cy)%32)&1065233 == 0 {
		ao = Cw
		goto i
	}
	Cz = 1
	CA = Cx + Cz
	if CA != 0 {
		Cx = CA
		je = je + Cz
		goto up
	}
dz:
	ao = 0
	goto i
eJ:
	Cd = base.B2i32(uint32(Cc) <= 20)
	goto eK
eL:
	if jb^1|base.B2i32(Cb != 121) != 0 {
		du = dt
		goto dy
	}
	goto eM
uq:
	du = gi - 1
	goto dy
br:
	goto uq
uh:
	Ck = base.B2i32(uint32(Cj) <= 24)
	goto ui
uj:
	jd = 1
	if dv == jd {
		bo = jd
		gk = jd
		goto bi
	}
	gj = 3
ur:
	IK = int32(*(*uint8)(unsafe.Add(a, uint32(gj+(b+du)))))
	Cl = IK - 97
	if int32(1)<<(uint(Cl)%32)&17842449 != 0 {
		goto us
	}
	Cm = 0
ut:
	if Cm != 0 {
		goto uu
	}
	Cn = 1
	Co = gj + Cn
	if z-du != Co {
		gj = Co
		goto ur
	}
	bo = dv
	gk = Cn
	goto bi
uu:
	Cp = gj - 2
	goto uk
us:
	Cm = base.B2i32(uint32(Cl) <= 24)
	goto ut
ul:
	Ct = base.B2i32(uint32(Cs) <= 20)
	goto um
un:
	Cu = 1
	if gk^Cu|base.B2i32(Cr != 121) != 0 {
		ao = Cu
		goto i
	}
	goto uo
eO:
	CB = z
	goto eP
bj:
	return 0
}
func Fn21737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, jg, c, b, jh, o, ji, cP, cQ, jj, jk, jl, bc, jm, g, x int32
	var jn, p, jo, bd, cR, cS, be, jp, bf, bg, cT, ac, jq, jr, js, jt int32
	var bh, cU, cV, bi, ju, bj, bk, cW, ad, ar, jv, cX, cY, jw, jx, cZ int32
	var jy, c0, jz, c1, jA, jB, jC, jD, jE, jF, c2, jG, c3, c4, jH, jI int32
	var jJ, c5, jK, c6, jL, jM, jN, jO, jP, jQ, O, jR, bl, c7, c8, bm int32
	var jS, bn, bo, c9, ae, jT, jU, jV, da, jW, jX, jY, jZ, db, j0, j1 int32
	var dc, j2, j3, j4, j5, j6, j7, j8, q, j9, ka, dd, kb, de, df, kc int32
	var dg, kd, dh, ke, kf, kg, kh, ki, kj, kk, kl, as, di, dj, dk, km int32
	var dl, dm, dn, kn, ko, bp, do, dp, kp, bq, br, dq, kq, dr, bs, at int32
	var bt, ds, kr, dt, ks, du, kt, dv, ku, kv, kw, kx, ky, kz, au, dw int32
	var dx, dy, kA, dz, dA, dB, kB, kC, bu, dC, dD, kD, bv, bw, dE, kE int32
	var dF, bx, av, kF, by, dG, kG, dH, kH, kI, kJ, kK, kL, kM, z, kN int32
	var aw, kO, kP, kQ, dI, kR, dJ, dK, kS, kT, dL, kU, dM, kV, ax, kW int32
	var r, dN, dO, s, kX, kY, dP, kZ, k0, k1, k2, dQ, k3, k4, k5, ay int32
	var k6, k7, dR, dS, k8, dT, k9, la, af, lb, lc, dU, ld, bz, le, lf int32
	var dV, lg, E, ag, P, dW, dX, lh, dY, dZ, li, lj, lk, ll, az, d0 int32
	var d1, bA, aA, d2, aB, lm, F, bB, ah, d3, ln, aC, lo, I, lp, d4 int32
	var lq, bC, aD, d5, bD, lr, d6, d7, ls, lt, bE, d8, d9, ai, bF, ea int32
	var lu, eb, aj, aE, ec, lv, ed, aF, ee, lw, ef, lx, ly, eg, eh, bG int32
	var lz, lA, bH, bI, lB, lC, lD, lE, ei, lF, ej, Q, R, lG, lH, lI int32
	var aG, ek, lJ, aH, A, el, lK, em, bJ, bK, bL, en, lL, lM, bM, bN int32
	var S, eo, lN, lO, lP, lQ, lR, ep, G, lS, eq, lT, bO, lU, lV, lW int32
	var er, B, lX, es, lY, lZ, l2, j, l3, bP, aI, et, ak, aJ, l4, bQ int32
	var eu, l5, l6, l7, l8, l9, ev, ma, mb, mc, aK, md, me, ew, mf, mg int32
	var mh, mi, mj, mk, ex, ml, mm, mn, mo, mp, mq, mr, ey, ms, mt, mu int32
	var mv, ez, mw, eA, mx, my, mz, mA, mB, mC, bR, T, mD, eB, mE, mF int32
	var mG, mH, y, mI, bS, eC, bT, eD, aL, eE, mJ, H, mK, bU, eF, bV int32
	var bW, eG, mL, mM, mN, eH, eI, eJ, eK, mO, bX, eL, mP, eM, mQ, mR int32
	var mS, mT, mU, mV, mW, J, mX, mY, eN, mZ, m0, m1, m2, m3, m4, m5 int32
	var m6, K, m7, m8, eO, m9, na, nb, nc, nd, ne, nf, ng, nh, ni, eP int32
	var eQ, nj, nk, eR, nl, nm, nn, eS, no, np, nq, nr, ns, bY, nt, nu int32
	var nv, nw, nx, eT, ny, nz, nA, nB, nC, eU, nD, nE, nF, nG, eV, nH int32
	var nI, nJ, nK, nL, nM, h, u, eW, nN, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, e7, e8, e9 int32
	var fa, nY, fb, nZ, bZ, fc, fd, fe, ff, n0, fg, n1, b0, fh, fi, fj int32
	var fk, fl, fm, fn, fo, aM, fp, n2, n3, n4, n5, k, n6, n7, fq, n8 int32
	var n9, fr, aN, oa, b1, ob, oc, od, oe, of, fs, ft, og, fu, oh, oi int32
	var fv, fw, oj, ok, ol, fx, om, on, oo, fy, op, oq, fz, or, fA, os int32
	var ot, ou, ov, fB, ow, fC, ox, oy, oz, oA, oB, oC, fD, oD, oE, oF int32
	var oG, fE, oH, fF, oI, oJ, oK, oL, oM, oN, fG, oO, oP, oQ, oR, oS int32
	var oT, fH, oU, oV, oW, oX, oY, fI, al, oZ, o0, o1, l, o2, fJ, aO int32
	var o3, b2, b3, o4, fK, b4, fL, o5, aP, fM, o6, fN, fO, fP, fQ, fR int32
	var fS, fT, aQ, fU, fV, b5, fW, o7, o8, o9, fX, fY, pa, pb, pc, pd int32
	var pe, pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, U, b6, D, fZ int32
	var pq, f0, f1, pr, ps, pt, pu, pv, pw, f2, px, f3, py, f4, pz, pA int32
	var pB, pC, pD, pE, am, pF, pG, pH, pI, d, v, pJ, b7, b8, f5, f6 int32
	var pK, L, aR, pL, pM, pN, f7, f8, f9, ga, gb, gc, gd, aS, ge, gf int32
	var b9, gg, pO, pP, pQ, pR, V, gh, aT, ca, gi, cb, pS, pT, cc, gj int32
	var aU, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4, cd, gk, p5, ce int32
	var p6, p7, p8, aV, gl, gm, gn, gp, gq, gr, gs, aW, gt, gu, cf, gv int32
	var gw, p9, gx, gy, gz, gA, gB, gC, gD, aX, gE, gF, cg, gG, gH, qa int32
	var gI, gJ, gK, gL, gM, gN, gO, aY, gP, gQ, ch, gR, gS, qb, gT, gU int32
	var gV, gW, gX, gY, gZ, aZ, g0, g1, ci, g2, g3, qc, g4, g5, g6, g7 int32
	var g8, g9, ha, a0, hb, hc, cj, hd, he, qd, hf, hg, hh, hi, hj, hk int32
	var hl, a1, hm, hn, ck, ho, hp, qe, qf, qg, qh, hq, hr, hs, ht, hu int32
	var hv, qi, qj, qk, ql, a2, cl, hw, cm, qm, qn, cn, hx, a3, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, a4, co, qz, qA, qB, qC, hy int32
	var cp, cq, cr, qD, qE, hz, qF, qG, hA, qH, hB, qI, qJ, hC, qK, hD int32
	var qL, an, qM, qN, qO, qP, qQ, hE, qR, hF, qS, qT, qU, qV, hG, qW int32
	var hH, qX, qY, qZ, q0, q1, hI, N, q2, q3, q4, C, q5, ao, hJ, hK int32
	var q6, hL, q7, q8, q9, hM, ra, rb, hN, rc, rd, hO, re, hP, rf, rg int32
	var rh, ri, rj, rk, rl, rm, hQ, rn, ro, rp, hR, rq, rr, cs, rs, i int32
	var rt, ru, hS, hT, hU, ct, rv, hV, hW, hX, hY, hZ, h0, h1, a5, h2 int32
	var h3, cu, h4, h5, h6, rw, h7, h8, h9, ia, cv, W, cw, ap, ib, cx int32
	var ic, id, a6, a7, ie, ig, rx, ih, ry, cy, ii, rz, rA, rB, X, ij int32
	var rC, rD, rE, a8, ik, rF, rG, rH, il, rI, rJ, im, rK, in, rL, rM int32
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, io, rZ, ip, r0 int32
	var r1, r2, r3, r4, iq, r5, ir, is, it, aq, r6, w, r7, iu, r8, iv int32
	var r9, sa, sb, sc, sd, se, iw, ix, iy, sf, sg, sh, si, sj, iz, iA int32
	var sk, sl, sm, iB, sn, so, sp, sq, sr, ss, st, su, sv, sw, a9, iC int32
	var sx, sy, iD, sz, sA, sB, sC, e, f int32
	var cz, sD, cA, iE, iF, t, cB, iG, iH, iI, iJ, iK, iL, sE, sF, cC int64
	var cD, iM, cE, iN, sG, iO, iP, sH, cF, iQ, sI, sJ, sK, sL, sM, iR int64
	var cG, iS, sN, iT, sO, iU, cH, iV, sP, iW, sQ, iX, cI, iY, sR, iZ int64
	var sS, i0, cJ, i1, sT, i2, sU, i3, cK, i4, sV, i5, sW, i6, cL, i7 int64
	var sX, i8, sY, i9, cM, ja, sZ, jb, s0, jc, cN, jd, s1, je, s2, jf int64
	var Y, s3, Z, s4, aa, s5, ab, ba, bb, cO, s6 int64
	_, _ = m5, n2
	n = 0
	jg = m.G0
	c = jg - 192
	m.G0 = c
	b = Fn21941(m, l1, 8673079)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	o = Fn21473(m, l0, 8394622)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = cP
	cQ = 2
	if b == cP {
		e = cQ
		f = c
		goto b
	}
	if o == 0 {
		e = cQ
		f = c
		goto b
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if jj != 0 {
		goto a9
	}
	bc = Fn21755(m, l0, b, b, c+188, c+184)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	if bc != 0 {
		e = bc
		f = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if g == 0 {
		e = bc
		f = c
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	switch x - 1 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2, 3:
		goto bc
	case 4:
		goto bd
	case 5:
		goto be
	case 6:
		goto bf
	case 7:
		goto bg
	case 8:
		goto bh
	case 9:
		goto bi
	case 10:
		goto bj
	case 11, 12, 13, 14, 15:
		goto bk
	case 16:
		goto bl
	case 17:
		goto bm
	case 18:
		goto bn
	case 19, 20, 21, 22, 23:
		goto bo
	case 24, 25, 26:
		goto bp
	case 27, 28:
		goto bq
	case 29:
		goto br
	case 30:
		goto bs
	case 31:
		goto bt
	case 32, 33:
		goto bu
	case 34:
		goto bv
	default:
	}
	iC = 0
	Fn21745(m, l0, b, iC)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto a
	}
	e = iC
	f = c
b:
	m.G0 = f + 192
	return e
a:
	return 0
a9:
	jk = Fn21720(m, l0, b)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	e = jk
	f = c
	goto b
af:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	if sy != 0 {
		goto bw
	}
	sB = Fn21757(m, l0, b)
	a = m.M
	sC = m.ExcPending
	if sC != 0 {
		goto a
	}
	e = sB
	f = c
	goto b
bv:
	r6 = m.G0
	w = r6 - 48
	m.G0 = w
	if 400 <= g {
		goto bx
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if iw&8192 != 0 {
		goto by
	}
bz:
	sv = Fn21732(m, l0, b)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	a9 = sv
O:
	m.G0 = w + 48
	e = a9
	f = c
	goto b
bu:
	rs = m.G0
	i = rs - 96
	m.G0 = i
	if base.B2i32(g != 150)&base.B2i32(g != 125) == 0 {
		goto bA
	}
	if g != 450 {
		goto ag
	}
	if x != 33 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	if l0 == 0 {
		goto l
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if io == 0 {
		goto l
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rZ&8 == 0 {
		goto l
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ip != 0 {
		goto bB
	}
	r2 = *(*int32)(unsafe.Add(a, _consts[47]))
	if r2 <= 0 {
		goto l
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 9063818
	r3 = *(*int32)(unsafe.Add(a, uint32(io<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(i))) = r3
	Fn21459(m, l0, 9005384, i)
	a = m.M
	r4 = m.ExcPending
	if r4 != 0 {
		goto a
	}
l:
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(iq)
	aq = iq
E:
	m.G0 = i + 96
	e = aq
	f = c
	goto b
br:
	q5 = m.G0
	ao = q5 - 16
	m.G0 = ao
	if 100 <= uint32(g-200) {
		goto bD
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rb&8 == 0 {
		goto ah
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hN != 0 {
		goto bE
	}
bF:
	Fn21450(m, l0, 8403528, 0)
	a = m.M
	rd = m.ExcPending
	if rd != 0 {
		goto a
	}
ah:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hO == 0 {
		goto r
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if re&8 == 0 {
		goto r
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hP != 0 {
		goto bG
	}
	rh = *(*int32)(unsafe.Add(a, _consts[47]))
	if rh <= 0 {
		goto r
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 9063818
	ri = *(*int32)(unsafe.Add(a, uint32(hO<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ri
	Fn21459(m, l0, 9005384, ao)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
r:
	rk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if rl != 0 {
		goto bI
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rn = *(*int32)(unsafe.Add(a, uint32(hQ)+440))
	*(*int32)(unsafe.Add(a, uint32(hQ)+440)) = rn | 64
bJ:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	rp = ro | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rp)
	cs = 0
ai:
	m.G0 = ao + 16
	e = cs
	f = c
	goto b
bt:
	pI = m.G0
	d = pI - 208
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pJ = *(*int32)(unsafe.Add(a, uint32(b+48)))
	b7 = pJ + 4
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if g != 229 {
		goto aj
	}
	if b8 != 0 {
		goto aj
	}
	f5 = 40
	f6 = Fn27947(m, b7, f5)
	a = m.M
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if pK == f5 {
		goto bK
	}
	L = 0
bL:
	if L == 0 {
		goto s
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if aR == 0 {
		goto s
	}
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	if pL != aR {
		goto s
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(L)+3)))
	if pM != aR {
		goto s
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if 9 < uint32((pN-48)&255) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = L + 4
	f7 = d + 96
	f8 = d + 104
	iR = 0
	*(*int64)(unsafe.Add(a, uint32(f8))) = iR
	f9 = 8
	ga = *(*int32)(unsafe.Add(a, uint32(f7)))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga))))
	if uint32((gb-58)&255) < 246 {
		b9 = f9
		goto ak
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+uint32(_consts[49]))))
	if gc == 0 {
		b9 = f9
		goto ak
	}
	gd = gc
	aS = ga + 1
	cG = iR
bM:
	iS = base.I64_extend_i32_u(gd) & 15
	sN = base.I64_div_s(65535-iS, int64(10))
	if sN < cG {
		goto bN
	}
	iT = cG*10 + iS
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if uint32((ge-58)&255) < 246 {
		goto bO
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+uint32(_consts[49]))))
	if gf != 0 {
		gd = gf
		aS = aS + 1
		cG = iT
		goto bM
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(f7))) = aS
	*(*int64)(unsafe.Add(a, uint32(f8))) = iT
	b9 = 0
ak:
	gg = b9
bP:
	if gg == 0 {
		goto bQ
	}
bR:
	Fn21447(m, l0, 8401358, 0)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	C = 13
h:
	m.G0 = d + 208
	e = C
	f = c
	goto b
bs:
	if g != 200 {
		goto bS
	}
	pG = Fn21754(m, l0, b, l1)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	e = pG
	f = c
	goto b
bq:
	b6 = m.G0
	D = b6 + -64
	m.G0 = D
	if x != 29 {
		goto bT
	}
	if g != 350 {
		goto bU
	}
	pw = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = pw
	f2 = Fn21717(m, l0, b, 8569078, b6+-48)
	a = m.M
	px = m.ExcPending
	if px != 0 {
		goto a
	}
	if f2 != 0 {
		am = f2
		goto F
	}
	if l0 == 0 {
		goto m
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if f3 == 34 {
		goto m
	}
	py = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if py&8 == 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f4 != 0 {
		goto bV
	}
	pB = *(*int32)(unsafe.Add(a, _consts[47]))
	if pB <= 0 {
		goto m
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 9052514
	pC = *(*int32)(unsafe.Add(a, uint32(f3<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(D))) = pC
	Fn21459(m, l0, 9005384, D)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
m:
	pE = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(pE)
	am = 0
F:
	m.G0 = D - -64
	e = am
	f = c
	goto b
bp:
	o1 = m.G0
	l = o1 - 160
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = -1
	o2 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if g == 213 {
		goto bX
	}
	if g != 550 {
		goto G
	}
	if x == 27 {
		goto G
	}
	Fn21447(m, l0, 8439896, 0)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	U = 78
t:
	m.G0 = l + 160
	e = U
	f = c
	goto b
bo:
	oZ = Fn21750(m, l0, b, o, g, x)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	e = oZ
	f = c
	goto b
bn:
	nM = m.G0
	h = nM - 288
	m.G0 = h
	if g != 550 {
		goto bY
	}
	if l0 == 0 {
		goto d
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oo&8 == 0 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fy != 0 {
		goto bZ
	}
b0:
	Fn21450(m, l0, 8751291, 0)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
d:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1023)))
	if fz == 0 {
		goto n
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l0)+2200))
	if cC <= 0 {
		goto al
	}
	cD = *(*int64)(unsafe.Add(a, uint32(l0)+512))
	if cD <= 0 {
		goto al
	}
	if fz != 2 {
		goto b1
	}
	if uint64(cC) <= uint64(cD) {
		goto n
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oC&8 == 0 {
		goto am
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fD != 0 {
		goto b2
	}
b3:
	Fn21450(m, l0, 8740716, 0)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
am:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	oG = oF | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(oG)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if fE == 0 {
		goto e
	}
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oH&8 == 0 {
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fF != 0 {
		goto b4
	}
	oK = *(*int32)(unsafe.Add(a, _consts[47]))
	if oK <= 0 {
		goto e
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 9063818
	oL = *(*int32)(unsafe.Add(a, uint32(fE<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h))) = oL
	Fn21459(m, l0, 9005384, h)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
e:
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(fI)
	al = fI
H:
	m.G0 = h + 288
	e = al
	f = c
	goto b
bm:
	if uint32(g-200) < 100 {
		goto an
	}
	eU = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU - 1
	if eU != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g
	Fn21447(m, l0, 8948883, c+160)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	e = 9
	f = c
	goto b
bl:
	if 100 <= uint32(g-200) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	nt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+148)))
	if uint32(nt) <= uint32(bY) {
		goto b7
	}
	nw = bY + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+150)) = uint16(nw)
	nx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eT = nx + bY<<3
	ny = *(*int32)(unsafe.Add(a, uint32(eT)))
	nz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nA = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = nA
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = ny + nz
	nB = Fn21717(m, l0, b, 8557809, c+112)
	a = m.M
	nC = m.ExcPending
	if nC != 0 {
		goto a
	}
	e = nB
	f = c
	goto b
bk:
	if g < 400 {
		goto ao
	}
	nf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if nf != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g
	Fn21447(m, l0, 8948853, c+96)
	a = m.M
	ng = m.ExcPending
	if ng != 0 {
		goto a
	}
	e = 21
	f = c
	goto b
bj:
	if g == 250 {
		goto b8
	}
	K = 0
	Fn21745(m, l0, b, K)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	if l0 == 0 {
		e = K
		f = c
		goto b
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if m8&8 == 0 {
		e = K
		f = c
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eO != 0 {
		goto b9
	}
	nb = *(*int32)(unsafe.Add(a, _consts[47]))
	if nb <= 0 {
		e = K
		f = c
		goto b
	}
ca:
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	nd = *(*int32)(unsafe.Add(a, uint32(nc<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = nd
	Fn21459(m, l0, 9108820, c+80)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
	e = K
	f = c
	goto b
bi:
	if g == 215 {
		goto cb
	}
cc:
	J = 0
	Fn21745(m, l0, b, J)
	a = m.M
	mX = m.ExcPending
	if mX != 0 {
		goto a
	}
	if l0 == 0 {
		e = J
		f = c
		goto b
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mY&8 == 0 {
		e = J
		f = c
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eN != 0 {
		goto cd
	}
	m1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if m1 <= 0 {
		e = J
		f = c
		goto b
	}
ce:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = m3
	Fn21459(m, l0, 9108820, c+48)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	e = J
	f = c
	goto b
bh:
	l2 = m.G0
	j = l2 - 80
	m.G0 = j
	if g != 257 {
		goto k
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bP = j - -64
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = 1000
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bP))) = 0
	aI = l3 + 4
cf:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	switch et {
	case 0, 10:
		goto P
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto ap
	default:
	}
	if et != 34 {
		goto ap
	}
	ak = aI
cg:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if aJ != 34 {
		goto ch
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+2)))
	if l4 != 34 {
		goto ci
	}
	bQ = ak + 2
cj:
	eu = Fn22102(m, j - -64, bQ, 1)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto a
	}
	if eu == 0 {
		ak = bQ
		goto cg
	}
	Fn21905(m, j - -64)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	y = eu
f:
	m.G0 = j + 80
	e = y
	f = c
	goto b
bg:
	if 499 < g {
		es = c
		goto aq
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	ax = 0
	kW = m.G0
	r = kW - 32
	m.G0 = r
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if dN == ax {
		B = ax
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dN+192)))
	if dO == 0 {
		B = ax
		goto j
	}
	s = dO
ck:
	kX = *(*int32)(unsafe.Add(a, uint32(s)))
	if kX == 25519148 {
		goto cl
	}
	er = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if er != 0 {
		s = er
		goto ck
	}
	B = ax
j:
	m.G0 = r + 32
	if B == 0 {
		es = c
		goto aq
	}
	Fn21447(m, l0, 9246234, 0)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	e = B
	f = c
	goto b
bf:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if uint32(g-200) <= 99 {
		goto cm
	}
	if uint32(dL&255) <= 2 {
		goto af
	}
	e = 64
	f = c
	goto b
be:
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if kR == 2 {
		goto cn
	}
	dJ = 80
co:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dJ
	dK = Fn21717(m, l0, b, 8989183, c+16)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if dK != 0 {
		e = dK
		f = c
		goto b
	}
	Fn21745(m, l0, b, 7)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
bd:
	kN = m.G0
	aw = kN - 16
	m.G0 = aw
	if g != 230 {
		goto cp
	}
	kP = Fn21758(m, l0, b)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	dI = kP
cq:
	m.G0 = aw + 16
	e = dI
	f = c
	goto b
bc:
	j8 = m.G0
	q = j8 - 96
	m.G0 = q
	if g == 331 {
		goto cr
	}
	if uint32(g-200) <= 99 {
		goto cs
	}
	if g != 332 {
		goto ar
	}
	as = l0 + 780
	di = 34
	dj = 0
	dk = *(*int32)(unsafe.Add(a, uint32(as)))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(as)+62)))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(km)+uint32(_consts[50]))))
	dm = dl & di
	dn = *(*int32)(unsafe.Add(a, uint32(dk+dm<<2)))
	if dn == dj {
		goto ct
	}
	kn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(as)+8))
	bp = dm
	do = dn
	dp = dj
cu:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(bp+kn))))
	if kp == di {
		bs = do
		goto as
	}
	bq = 0
	br = (bp + 1) & dl
	dq = *(*int32)(unsafe.Add(a, uint32(dk+br<<2)))
	if dq == bq {
		bs = bq
		goto as
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(br+ko))))
	dr = dp + 1
	if uint32(dr&255) <= uint32(kq) {
		bp = br
		do = dq
		dp = dr
		goto cu
	}
	bs = bq
as:
	at = bs
cv:
	if at == 0 {
		goto cw
	}
	bt = at
cx:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if 31 < uint32(ds) {
		bt = bt + 1
		goto cx
	}
	if ds != 0 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(q)+80)) = at
	dt = Fn21717(m, l0, b, 8569000, q+80)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if dt != 0 {
		z = dt
		goto i
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if du == 5 {
		goto u
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kt&8 == 0 {
		goto u
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dv != 0 {
		goto cz
	}
	kw = *(*int32)(unsafe.Add(a, _consts[47]))
	if kw <= 0 {
		goto u
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = 9029176
	kx = *(*int32)(unsafe.Add(a, uint32(du<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = kx
	Fn21459(m, l0, 9005384, q - -64)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
u:
	kz = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(kz)
	z = 0
i:
	m.G0 = q + 96
	e = z
	f = c
	goto b
bb:
	jR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if jR != 0 {
		goto cB
	}
	if base.B2i32(g != 334)&base.B2i32(g != 234) == 0 {
		goto cC
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if db <= 0 {
		goto cD
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if 1 < uint32(j5) {
		goto cE
	}
	j6 = Fn21756(m, l0, b, l1)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	e = j6
	f = c
	goto b
ba:
	jn = m.G0
	p = jn - 96
	m.G0 = p
	switch g - 220 {
	case 0:
		goto at
	default:
	case 10:
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	Fn21447(m, l0, 8906219, p)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	O = 8
v:
	m.G0 = p + 96
	e = O
	f = c
	goto b
at:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if jt == 0 {
		goto au
	}
	bh = 0
	if l1 == bh {
		ad = bh
		goto I
	}
	cU = 0
	cV = *(*int32)(unsafe.Add(a, uint32(l1+cU)+192))
	if cV == cU {
		ad = bh
		goto I
	}
	bi = cV
cG:
	ju = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ju)+4))
	bk = base.B2i32(bj&10 == 2)
	if bj&10 == 2 {
		ad = bk
		goto I
	}
	if bj&1 != 0 {
		ad = bk
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if cW != 0 {
		bi = cW
		goto cG
	}
	ad = bk
I:
	if ad != 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1019)))
	if 3 <= uint32(ar) {
		goto cH
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+uint32(_consts[51]))))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	cY = 2
	jw = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(cY)%32))+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(cX<<(uint(cY)%32))+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = jx
	cZ = Fn21717(m, l0, b, 8569249, p - -64)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	if cZ != 0 {
		O = cZ
		goto v
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if c0 == 2 {
		goto w
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if jz&8 == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c1 != 0 {
		goto cI
	}
	jC = *(*int32)(unsafe.Add(a, _consts[47]))
	if jC <= 0 {
		goto w
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = 9089295
	jD = *(*int32)(unsafe.Add(a, uint32(c0<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = jD
	Fn21459(m, l0, 9005384, p+48)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
w:
	jF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(jF)
cK:
	O = 0
	goto v
cF:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if 2 <= uint32(jo) {
		goto cL
	}
cM:
	jq = Fn21758(m, l0, b)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	O = jq
	goto v
cL:
	bd = 0
	if l1 == bd {
		ac = bd
		goto J
	}
	cR = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1+cR)+192))
	if cS == cR {
		ac = bd
		goto J
	}
	be = cS
cN:
	jp = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	bg = base.B2i32(bf&10 == 2)
	if bf&10 == 2 {
		ac = bg
		goto J
	}
	if bf&1 != 0 {
		ac = bg
		goto J
	}
	cT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if cT != 0 {
		be = cT
		goto cN
	}
	ac = bg
J:
	if ac == 0 {
		goto at
	}
	goto cM
au:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if c2 != 0 {
		goto cO
	}
	c3 = 9355702
cP:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = c3
	c4 = Fn21717(m, l0, b, 8569164, p+32)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	if c4 != 0 {
		O = c4
		goto v
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	jJ = jI & 254
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(jJ)
	if l0 == 0 {
		goto o
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if c5 == 3 {
		goto o
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if jK&8 == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if c6 != 0 {
		goto cQ
	}
	jN = *(*int32)(unsafe.Add(a, _consts[47]))
	if jN <= 0 {
		goto o
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 9058995
	jO = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = jO
	Fn21459(m, l0, 9005384, p+16)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
o:
	jQ = 3
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(jQ)
	goto cK
cH:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = ar
	Fn21447(m, l0, 8961473, p+80)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	O = 48
	goto v
cI:
	jA = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if jA <= 0 {
		goto w
	}
	jB = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < jB {
		goto cJ
	}
	goto w
cO:
	jG = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = jG
	goto cP
cQ:
	jL = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if jL <= 0 {
		goto o
	}
	jM = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < jM {
		goto cR
	}
	goto o
cB:
	e = 8
	f = c
	goto b
cC:
	bl = 0
	if l1 == bl {
		ae = bl
		goto K
	}
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l1+c7)+192))
	if c8 == c7 {
		ae = bl
		goto K
	}
	bm = c8
cS:
	jS = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(jS)+4))
	bo = base.B2i32(bn&10 == 2)
	if bn&10 == 2 {
		ae = bo
		goto K
	}
	if bn&1 != 0 {
		ae = bo
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if c9 != 0 {
		bm = c9
		goto cS
	}
	ae = bo
K:
	if ae == 0 {
		goto cT
	}
cU:
	da = Fn21390(m, l0, 0, 1, c+183)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	if da != 0 {
		e = da
		f = c
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = jX & -2049
	jY = Fn21756(m, l0, b, l1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	e = jY
	f = c
	goto b
cV:
	e = 64
	f = c
	goto b
cT:
	jT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	jU = Fn22062(m, l0, jT, l1, 0)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	if jU != 0 {
		goto cV
	}
	goto cU
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = db + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dc = j0 + j1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	j2 = *(*int32)(unsafe.Add(a, uint32(dc<<2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c))) = j2
	j3 = Fn21717(m, l0, b, 8569249, c)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	e = j3
	f = c
	goto b
cE:
	e = 64
	f = c
	goto b
av:
	z = 67
	goto i
cw:
	Fn21447(m, l0, 8838985, 0)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	goto av
ar:
	au = l0 + 780
	dw = 35
	dx = 0
	dy = *(*int32)(unsafe.Add(a, uint32(au)))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+62)))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(kA)+uint32(_consts[50]))))
	dA = dz & dw
	dB = *(*int32)(unsafe.Add(a, uint32(dy+dA<<2)))
	if dB == dx {
		goto cW
	}
	kB = *(*int32)(unsafe.Add(a, uint32(au)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(au)+8))
	bu = dA
	dC = dB
	dD = dx
cX:
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(bu+kB))))
	if kD == dw {
		bx = dC
		goto aw
	}
	bv = 0
	bw = (bu + 1) & dz
	dE = *(*int32)(unsafe.Add(a, uint32(dy+bw<<2)))
	if dE == bv {
		bx = bv
		goto aw
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(bw+kC))))
	dF = dD + 1
	if uint32(dF&255) <= uint32(kE) {
		bu = bw
		dC = dE
		dD = dF
		goto cX
	}
	bx = bv
aw:
	av = bx
cY:
	if av == 0 {
		goto ax
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	if kF&1 != 0 {
		goto ax
	}
	by = av
cZ:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if 31 < uint32(dG) {
		by = by + 1
		goto cZ
	}
	if dG != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = av
	dH = Fn21717(m, l0, b, 8580213, q+48)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	if dH != 0 {
		z = dH
		goto i
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	kJ = kI | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(kJ)
	Fn21745(m, l0, b, 3)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	z = 0
	goto i
cr:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if j9 != 3 {
		goto ar
	}
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(ka)+28))
	if dd != 0 {
		goto c1
	}
	de = 9355702
c2:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = de
	df = Fn21717(m, l0, b, 8569008, q+16)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	if df != 0 {
		z = df
		goto i
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if dg == 4 {
		goto x
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kd&8 == 0 {
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dh != 0 {
		goto c3
	}
	kg = *(*int32)(unsafe.Add(a, _consts[47]))
	if kg <= 0 {
		goto x
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 9039134
	kh = *(*int32)(unsafe.Add(a, uint32(dg<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(q))) = kh
	Fn21459(m, l0, 9005384, q)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
x:
	kj = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(kj)
	z = 0
	goto i
c1:
	kb = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = kb
	goto c2
c3:
	ke = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	if ke <= 0 {
		goto x
	}
	kf = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < kf {
		goto c4
	}
	goto x
cs:
	kk = Fn21758(m, l0, b)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	z = kk
	goto i
ct:
	at = 0
	goto cv
cy:
	Fn21447(m, l0, 8455653, 0)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	z = 43
	goto i
cz:
	ku = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if ku <= 0 {
		goto u
	}
	kv = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < kv {
		goto cA
	}
	goto u
ax:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = g
	Fn21447(m, l0, 8949033, q+32)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	goto av
cW:
	av = 0
	goto cY
c0:
	Fn21447(m, l0, 8884334, 0)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	z = 43
	goto i
cp:
	*(*int32)(unsafe.Add(a, uint32(aw))) = g
	Fn21447(m, l0, 8948907, aw)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	dI = 11
	goto cq
cn:
	dJ = 67
	goto co
cm:
	kU = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if dL&255 != 2 {
		goto c5
	}
	dM = 0
c6:
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = kU&-2049 | dM
	goto af
c5:
	dM = 2048
	goto c6
aq:
	lY = Fn21757(m, l0, b)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	e = lY
	f = es
	goto b
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = s
	if l0 == 0 {
		goto y
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if kY&8 == 0 {
		goto y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if dP != 0 {
		goto c7
	}
	k1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if k1 <= 0 {
		goto y
	}
c8:
	Fn21452(m, l0, s, 8450346, 0)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
y:
	dQ = 0
	Fn21382(m, l0, dQ)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if k4&2 != 0 {
		goto c9
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)+8))
	k6 = *(*int32)(unsafe.Add(a, uint32(ay)+36))
	*(*int32)(unsafe.Add(a, uint32(ay)+36)) = l0
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(k7)
	dR = -10
da:
	dS = *(*int32)(unsafe.Add(a, uint32(s)+12))
	k8 = int32(*(*int8)(unsafe.Add(a, uint32(s)+16)))
	cz = 0
	dT = dS + k8<<4 + 224
	sD = *(*int64)(unsafe.Add(a, uint32(dT)))
	if sD == cz {
		t = cz
		goto ay
	}
	cA = *(*int64)(unsafe.Add(a, uint32(dS)+256))
	if cA <= 0 {
		t = cz
		goto ay
	}
	k9 = Fn21693(m, l0)
	a = m.M
	iE = Fn22134(m, k9, dT)
	a = m.M
	if iE == cA {
		goto db
	}
	iF = cA - iE
dc:
	t = iF
ay:
	if t < 0 {
		goto dd
	}
	af = 2
	lb = *(*int32)(unsafe.Add(a, uint32(ay)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+28))
	dU = m.T0[lc].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l0, base.B2i32(kV == 2), r+27)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if dU != 0 {
		Q = dU
		R = af
		goto z
	}
	bz = 0
	le = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	if le != 0 {
		Q = bz
		R = af
		goto z
	}
	lf = *(*int32)(unsafe.Add(a, uint32(ay)+120))
	if lf != 0 {
		goto de
	}
df:
	ei = dR + 1
	if ei != 0 {
		dR = ei
		goto da
	}
	Q = bz
	R = 0
z:
	lG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(lG)+36)) = k6
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	lI = lH&253 | R
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(lI)
	aG = Q
dg:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iL = 0
	*(*int64)(unsafe.Add(a, uint32(ek+232))) = iL
	*(*int64)(unsafe.Add(a, uint32(ek+224))) = iL
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	aH = r + 28
	if aH == 0 {
		goto Q
	}
	A = *(*int32)(unsafe.Add(a, uint32(aH)))
	if A == 0 {
		goto Q
	}
	el = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if el == 0 {
		bN = A
		goto az
	}
	lK = int32(*(*int8)(unsafe.Add(a, uint32(A)+16)))
	em = el + lK<<2 + 192
	bJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if bJ == 0 {
		bN = A
		goto az
	}
	if bJ != A {
		goto dh
	}
	en = em
di:
	lL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(en))) = lL
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aH)))
	bM = lM
dj:
	if bM == 0 {
		goto Q
	}
	bN = bM
az:
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	S = bN
dk:
	eo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(S)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+12))
	m.T0[lO].(func(*base.Module, int32, int32))(m, S, l0)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[lQ].(func(*base.Module, int32))(m, S)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	if eo != 0 {
		S = eo
		goto dk
	}
Q:
	if lJ&1 != 0 {
		goto dl
	}
	ep = 80
dm:
	if aG != 0 {
		goto dn
	}
	G = ep
do:
	if l0 == 0 {
		B = G
		goto j
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if lS&8 == 0 {
		B = G
		goto j
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eq != 0 {
		goto dp
	}
dq:
	bO = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if bO == 0 {
		B = G
		goto j
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bO)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+8))
	if lV <= 0 {
		B = G
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	Fn21452(m, l0, bO, 8959181, r)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	B = G
	goto j
c7:
	kZ = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	if kZ <= 0 {
		goto y
	}
	k0 = *(*int32)(unsafe.Add(a, _consts[54]))
	if 0 < k0 {
		goto c8
	}
	goto y
c9:
	k5 = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+27)) = uint8(k5)
	aG = dQ
	goto dg
aA:
	Q = 28
	R = ej
	goto z
dr:
	Fn21447(m, l0, 8437492, 0)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	ej = af
	goto aA
db:
	iF = -1
	goto dc
dd:
	Fn21447(m, l0, 8437492, 0)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	ej = 2
	goto aA
de:
	dV = 0
	lg = m.G0
	E = lg - 32
	m.G0 = E
	ag = E + 4
	*(*uint16)(unsafe.Add(a, uint32(ag)+24)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = -1
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = E + 28
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 20
	if s != 0 {
		goto ds
	}
dt:
	bA = 0
	aA = E + 4
	d2 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if d2 == bA {
		goto du
	}
	lo = *(*int32)(unsafe.Add(a, _consts[56]))
	I = m.T0[lo].(func(*base.Module, int32, int32) int32)(m, d2, 8)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	if I == 0 {
		bH = -1
		goto aB
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if d4 != 0 {
		goto dv
	}
	ai = bA
dw:
	if I == 0 {
		goto R
	}
	if ai == 0 {
		goto R
	}
	bF = I
	ea = ai
dx:
	lu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if lu == -1 {
		goto dy
	}
	iI = 2147483647
	if uint64(iI) <= uint64(t) {
		goto dz
	}
	iJ = t
dA:
	if 0 < t {
		goto dB
	}
	iK = t >> 63
dC:
	aj = Fn12023(m, I, ai, base.I32_wrap_i64(iK))
	a = m.M
	if aj <= 0 {
		goto dD
	}
	aE = I
	ec = ai
dE:
	lv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if lv == -1 {
		goto aC
	}
	ed = aE + 6
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	if aF&12288 == 0 {
		goto aC
	}
	if aF&4096 != 0 {
		goto dF
	}
	ee = int32(uint32(aF)>>13) & 1
dG:
	lw = aF | ee
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(lw)
aC:
	ef = ec - 1
	if ef != 0 {
		aE = aE + 8
		ec = ef
		goto dE
	}
	bG = aj
aD:
	lz = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[lz].(func(*base.Module, int32))(m, I)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	bH = bG
aB:
	bI = bH
dH:
	Fn21797(m, E+4)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	m.G0 = E + 32
	if bI < 0 {
		goto dI
	}
	if bI == 0 {
		goto dr
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	if lE != 0 {
		Q = bz
		R = af
		goto z
	}
	goto df
ds:
	P = s
dJ:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if dW&2 != 0 {
		az = 1
		goto aE
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if dW&1 != 0 {
		goto S
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+4)))
	if lh&64 != 0 {
		goto S
	}
	dY = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if dY == 0 {
		goto S
	}
	dZ = 1
	li = int32(*(*uint8)(unsafe.Add(a, uint32(dY)+17)))
	if li&dZ == 0 {
		az = dZ
		goto aE
	}
S:
	lj = *(*int32)(unsafe.Add(a, uint32(dX)+24))
	lk = m.T0[lj].(func(*base.Module, int32, int32, int32) int32)(m, P, l0, E+4)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	az = base.B2i32(lk == 0)
aE:
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if az != 0 {
		goto dK
	}
	d1 = 0
dL:
	if d1 != 0 {
		P = d0
		goto dJ
	}
	if az == 0 {
		bI = -1
		goto dH
	}
	goto dt
dK:
	d1 = d0
	goto dL
du:
	aB = 0
	lm = m.G0
	F = lm - 16
	m.G0 = F
	if t == 0 {
		aC = aB
		goto T
	}
	if t < 0 {
		goto dM
	}
	if F == 0 {
		bB = aB
		goto aF
	}
	if t < 0 {
		bB = aB
		goto aF
	}
	if t != 0 {
		goto dN
	}
	iH = 0
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = iH
	*(*int64)(unsafe.Add(a, uint32(F))) = iH
dO:
	bB = F
aF:
	ah = 0
	d3 = Fn12025(m, ah, ah, ah, ah, bB)
	a = m.M
	if d3 == ah {
		aC = aB
		goto T
	}
	ln = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = 0 - (base.B2i32(d3 != -1) | base.B2i32(ln != 27))
T:
	m.G0 = F + 16
	bH = aC
	goto aB
dM:
	*(*int32)(unsafe.Add(a, _consts[1])) = 28
	aC = -1
	goto T
dN:
	cB = 1000
	iG = base.I64_div_u_s(t, cB)
	*(*int64)(unsafe.Add(a, uint32(F))) = iG
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = (t - iG*cB) * cB
	goto dO
dv:
	lq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	bC = lq
	aD = bA
	d5 = d4
	bD = dV
dP:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	d6 = lr & 3
	if d6 != 0 {
		goto dQ
	}
	bE = aD
dR:
	d8 = 1
	d9 = d5 - d8
	if d9 != 0 {
		bC = bC + d8
		aD = bE
		d5 = d9
		bD = bD + 4
		goto dP
	}
	ai = bE
	goto dw
dQ:
	d7 = I + aD<<3
	*(*uint16)(unsafe.Add(a, uint32(d7)+4)) = uint16(d6)
	ls = *(*int32)(unsafe.Add(a, uint32(aA)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls+bD)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = lt
	bE = aD + 1
	goto dR
dD:
	ly = *(*int32)(unsafe.Add(a, _consts[1]))
	if ly != 27 {
		goto dS
	}
	eg = 0
dT:
	if aj == -1 {
		goto dU
	}
	eh = aj
dV:
	bG = eh
	goto aD
R:
	lx = Fn22137(m, t)
	a = m.M
	bG = lx
	goto aD
dy:
	eb = ea - 1
	if eb != 0 {
		bF = bF + 8
		ea = eb
		goto dx
	}
	goto R
dz:
	iJ = iI
	goto dA
dB:
	iK = iJ
	goto dC
dF:
	ee = 3
	goto dG
dS:
	eg = aj
	goto dT
dU:
	eh = eg
	goto dV
dI:
	lC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = lC
	Fn21447(m, l0, 8960565, r+16)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	Q = 56
	R = af
	goto z
dh:
	bK = bJ
dW:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bL == 0 {
		bM = A
		goto dj
	}
	if bL != A {
		bK = bL
		goto dW
	}
	en = bK + 4
	goto di
dl:
	ep = aG
	goto dm
dn:
	G = aG
	goto do
dp:
	lT = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	if lT <= 0 {
		B = G
		goto j
	}
	goto dq
k:
	if l0 == 0 {
		goto aG
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ez == 0 {
		goto aG
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mw&8 == 0 {
		goto L
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eA != 0 {
		goto dX
	}
	mz = *(*int32)(unsafe.Add(a, _consts[47]))
	if mz <= 0 {
		goto L
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 9063818
	mA = *(*int32)(unsafe.Add(a, uint32(ez<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = mA
	Fn21459(m, l0, 9005384, j+16)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
L:
	mC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(mC)
dZ:
	T = 0
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mD&8 == T {
		y = T
		goto f
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if eB != 0 {
		goto d0
	}
	mG = *(*int32)(unsafe.Add(a, _consts[47]))
	if mG <= 0 {
		y = T
		goto f
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(j))) = 9063818
	Fn21459(m, l0, 9108820, j)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto a
	}
	y = T
	goto f
d2:
	aK = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if md != 0 {
		goto U
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if me == 47 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = 9018770
	ew = Fn21717(m, l0, b, 8580213, j+48)
	a = m.M
	mf = m.ExcPending
	if mf != 0 {
		goto a
	}
	if ew == 0 {
		goto U
	}
	Fn21905(m, j - -64)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	y = ew
	goto f
d3:
	Fn21905(m, j - -64)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	y = 8
	goto f
aH:
	goto d3
ap:
	aI = aI + 1
	goto cf
P:
	Fn21905(m, j - -64)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if l9&8 == 0 {
		goto k
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ev != 0 {
		goto d4
	}
d5:
	Fn21450(m, l0, 8738076, 0)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	goto k
ci:
	l7 = *(*int32)(unsafe.Add(a, uint32(j - -64)+4))
	if l7 != 0 {
		goto d2
	}
	goto P
ch:
	if aJ == 0 {
		goto P
	}
	if uint32(aJ) < 32 {
		goto aH
	}
	if aJ == 127 {
		goto aH
	}
	bQ = ak + 1
	goto cj
d4:
	ma = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ma <= 0 {
		goto k
	}
	goto d5
U:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mi = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mi].(func(*base.Module, int32))(m, mh)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	if l0 == 0 {
		goto V
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if mk&8 == 0 {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ex != 0 {
		goto d6
	}
d7:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aK
	Fn21450(m, l0, 9261914, j+32)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
V:
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+1872))
	mo = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mo].(func(*base.Module, int32))(m, mn)
	a = m.M
	mp = m.ExcPending
	if mp != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mr = *(*int32)(unsafe.Add(a, _consts[57]))
	ey = m.T0[mr].(func(*base.Module, int32) int32)(m, mq)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1872)) = ey
	if ey == 0 {
		goto d8
	}
	mt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if mt != 0 {
		goto k
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if mu == 47 {
		goto k
	}
	Fn21745(m, l0, b, 10)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	y = 0
	goto f
d6:
	ml = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ml <= 0 {
		goto V
	}
	goto d7
d8:
	y = 27
	goto f
aG:
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(bR)
	if l0 == bR {
		y = bR
		goto f
	}
	goto dZ
dX:
	mx = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if mx <= 0 {
		goto L
	}
	my = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < my {
		goto dY
	}
	goto L
d0:
	mE = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if mE <= 0 {
		y = T
		goto f
	}
	mF = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < mF {
		goto d1
	}
	y = T
	goto f
cb:
	mI = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bS = mI + 4
d9:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	bT = bS + 1
	if eC == 32 {
		bS = bT
		goto d9
	}
	eD = eC
	aL = 0
ea:
	eE = 32
	if (eD|eE)&255 != eE {
		goto eb
	}
	H = Fn22113(m, bT-1, aL)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	if H == 0 {
		goto ec
	}
	bU = 9209027
	if H == 0 {
		goto ed
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if eF != 0 {
		goto ee
	}
	eK = bU
ef:
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	bX = base.B2i32(mO == 0)
aI:
	if bX != 0 {
		goto eg
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mV = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[mV].(func(*base.Module, int32))(m, mU)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	goto cc
eb:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(aL+bT))))
	eD = mJ
	aL = aL + 1
	goto ea
ec:
	e = 27
	f = c
	goto b
ed:
	bX = base.B2i32(H|bU == 0)
	goto aI
ee:
	bV = H + 1
	bW = bU
	eG = eF
eh:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+uint32(_consts[58]))))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(mM)+uint32(_consts[58]))))
	if mL != mN {
		goto ei
	}
	eH = 1
	eI = bW + eH
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if eJ != 0 {
		bV = bV + eH
		bW = eI
		eG = eJ
		goto eh
	}
	eK = eI
	goto ef
ei:
	bX = 0
	goto aI
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 9205929
	eL = Fn21717(m, l0, b, 8580213, c - -64)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	eM = *(*int32)(unsafe.Add(a, _consts[55]))
	if eL != 0 {
		goto ej
	}
	mR = *(*int32)(unsafe.Add(a, uint32(b)+120))
	m.T0[eM].(func(*base.Module, int32))(m, mR)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	Fn21745(m, l0, b, 11)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
ej:
	m.T0[eM].(func(*base.Module, int32))(m, H)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	e = eL
	f = c
	goto b
cd:
	mZ = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	if mZ <= 0 {
		e = J
		f = c
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < m0 {
		goto ce
	}
	e = J
	f = c
	goto b
b8:
	m5 = Fn21757(m, l0, b)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
b9:
	m9 = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if m9 <= 0 {
		e = K
		f = c
		goto b
	}
	na = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < na {
		goto ca
	}
	e = K
	f = c
	goto b
ao:
	nh = Fn21727(m, l0, b, o, 0, x)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	e = nh
	f = c
	goto b
b6:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1017)))
	if eP == 0 {
		goto W
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	if eQ == 0 {
		goto W
	}
	nj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if nj != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = base.B2i32(eP == 2)
	nk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eR = nk + eQ<<3
	nl = *(*int32)(unsafe.Add(a, uint32(eR-8)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nn = *(*int32)(unsafe.Add(a, uint32(eR-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = nn
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = nl + nm
	eS = Fn21717(m, l0, b, 8557818, c+128)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if eS != 0 {
		e = eS
		f = c
		goto b
	}
	Fn21745(m, l0, b, 18)
	a = m.M
	np = m.ExcPending
	if np != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
W:
	Fn21447(m, l0, 8395851, 0)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	ns = nr | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(ns)
	e = 9
	f = c
	goto b
b7:
	nu = Fn21744(m, l0, b, o)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	e = nu
	f = c
	goto b
an:
	Fn21745(m, l0, b, 17)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	nG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+150)))
	eV = nF + nG<<3
	nH = *(*int32)(unsafe.Add(a, uint32(eV-8)))
	nI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	nJ = *(*int32)(unsafe.Add(a, uint32(eV-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = nJ
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = nH + nI
	nK = Fn21717(m, l0, b, 8557809, c+144)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	e = nK
	f = c
	goto b
bY:
	if g == 213 {
		goto ek
	}
	if l0 == 0 {
		goto d
	}
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ol&8 == 0 {
		goto d
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fx != 0 {
		goto el
	}
em:
	Fn21450(m, l0, 8494284, 0)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	goto d
ek:
	u = *(*int32)(unsafe.Add(a, uint32(b+48)))
	eW = u + 4
	nN = Fn27955(m, eW)
	a = m.M
	if uint32(nN) < 14 {
		k = n
		goto c
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if 9 < uint32((eX-48)&255) {
		k = n
		goto c
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if 9 < uint32((eY-48)&255) {
		k = n
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if 9 < uint32((eZ-48)&255) {
		k = n
		goto c
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+7)))
	if 9 < uint32((e0-48)&255) {
		k = n
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if 9 < uint32((e1-48)&255) {
		k = n
		goto c
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	if 9 < uint32((e2-48)&255) {
		k = n
		goto c
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+10)))
	if 9 < uint32((e3-48)&255) {
		k = n
		goto c
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+11)))
	if 9 < uint32((e4-48)&255) {
		k = n
		goto c
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	if 9 < uint32((e5-48)&255) {
		k = n
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+13)))
	if 9 < uint32((e6-48)&255) {
		k = n
		goto c
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[49]))))
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+uint32(_consts[49]))))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[49]))))
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[49]))))
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(e2)+uint32(_consts[49]))))
	nT = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+uint32(_consts[49]))))
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[49]))))
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[49]))))
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+uint32(_consts[49]))))
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(e5)+uint32(_consts[49]))))
	e7 = u + 14
	e8 = 1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
	if 9 < uint32((e9-48)&255) {
		bZ = e8
		goto aJ
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+1)))
	if 9 < uint32((fa-48)&255) {
		bZ = e8
		goto aJ
	}
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(e9)+uint32(_consts[49]))))
	fb = 15
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(fa)+uint32(_consts[49]))))
	*(*int32)(unsafe.Add(a, uint32(h+284))) = nY&fb*10 + nZ&fb
	bZ = 0
aJ:
	if bZ != 0 {
		k = n
		goto c
	}
	fc = u + 16
	fd = 1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if 9 < uint32((fe-48)&255) {
		b0 = fd
		goto aK
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+1)))
	if 9 < uint32((ff-48)&255) {
		b0 = fd
		goto aK
	}
	n0 = int32(*(*uint8)(unsafe.Add(a, uint32(fe)+uint32(_consts[49]))))
	fg = 15
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(ff)+uint32(_consts[49]))))
	*(*int32)(unsafe.Add(a, uint32(h+280))) = n0&fg*10 + n1&fg
	b0 = 0
aK:
	if b0 != 0 {
		k = n
		goto c
	}
	fh = 15
	fi = nT&fh*10 + nS&fh
	if 12 < uint32(fi) {
		k = n
		goto c
	}
	fj = 15
	fk = nV&fj*10 + nU&fj
	if 31 < uint32(fk) {
		k = n
		goto c
	}
	fl = 15
	fm = nX&fl*10 + nW&fl
	if 23 < uint32(fm) {
		k = n
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(h)+284))
	if 59 < fn {
		k = n
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+280))
	if 60 < fo {
		k = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h+80))) = fn
	*(*int32)(unsafe.Add(a, uint32(h+84))) = fo
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = fi
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = fk
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = fm
	aM = 15
	fp = 10
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = (nP&aM*fp+nO&aM)*100 + nQ&aM + nR&aM*fp
	n2 = Fn21616(m, h+144, 24, 9024816, h - -64)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	n4 = Fn21683(m, h+144, l0+2200)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	k = base.B2i32(n4 == 0)
c:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if n6&1 == 0 {
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n7 == 0 {
		goto d
	}
	fq = 0
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1030)))
	if base.B2i32(k == fq)|base.B2i32(n8&1 == fq) != 0 {
		goto d
	}
	sE = *(*int64)(unsafe.Add(a, uint32(l0)+2200))
	n9 = m.G0
	fr = 16
	aN = n9 - fr
	m.G0 = aN
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = sE
	oa = Fn27783(m, aN+8, h+96)
	a = m.M
	m.G0 = aN + fr
	if oa != 0 {
		goto en
	}
	b1 = 43
eo:
	if b1 != 0 {
		al = b1
		goto H
	}
	ob = *(*int32)(unsafe.Add(a, uint32(h)+104))
	*(*int32)(unsafe.Add(a, uint32(h+48))) = ob
	sF = *(*int64)(unsafe.Add(a, uint32(h)+96))
	*(*int64)(unsafe.Add(a, uint32(h+52))) = base.I64_rotl(sF, int64(32))
	oc = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = oc
	od = *(*int32)(unsafe.Add(a, uint32(h)+116))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = od + 1900
	oe = *(*int32)(unsafe.Add(a, uint32(h)+112))
	of = *(*int32)(unsafe.Add(a, uint32(oe<<2)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = of
	fs = *(*int32)(unsafe.Add(a, uint32(h)+120))
	if fs != 0 {
		goto ep
	}
	ft = 6
eq:
	og = *(*int32)(unsafe.Add(a, uint32(ft<<2)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = og
	fu = h + 144
	oh = Fn21616(m, fu, 128, 9350241, h+32)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = fv | 8388608
	fw = Fn21819(m, l0, 4, fu, oh)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ok&-8388609 | fv&8388608
	if fw == 0 {
		goto d
	}
	al = fw
	goto H
en:
	b1 = 0
	goto eo
ep:
	ft = fs - 1
	goto eq
el:
	om = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	if om <= 0 {
		goto d
	}
	goto em
bZ:
	op = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if op <= 0 {
		goto d
	}
	goto b0
n:
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if oQ&1 == 0 {
		goto X
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if oR == 0 {
		goto X
	}
	oS = int32(*(*int8)(unsafe.Add(a, uint32(b)+116)))
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if oT&32 != 0 {
		goto er
	}
	fH = 73
es:
	if oS == fH {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	oV = Fn21734(m, l0, b, o, int32(uint32(oU&8192)>>13), 20)
	a = m.M
	oW = m.ExcPending
	if oW != 0 {
		goto a
	}
	al = oV
	goto H
al:
	oN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if oN&8 == 0 {
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fG != 0 {
		goto et
	}
eu:
	Fn21450(m, l0, 8643728, 0)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto n
b1:
	if uint64(cD) < uint64(cC) {
		goto n
	}
	or = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if or&8 == 0 {
		goto aL
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fA != 0 {
		goto ev
	}
ew:
	Fn21450(m, l0, 8740675, 0)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 2
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2281)))
	ov = ou | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2281)) = uint8(ov)
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if fB == 0 {
		goto e
	}
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ow&8 == 0 {
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if fC != 0 {
		goto ex
	}
	oz = *(*int32)(unsafe.Add(a, _consts[47]))
	if oz <= 0 {
		goto e
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 9063818
	oA = *(*int32)(unsafe.Add(a, uint32(fB<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = oA
	Fn21459(m, l0, 9005384, h+16)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto a
	}
	goto e
ev:
	os = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	if os <= 0 {
		goto aL
	}
	goto ew
ex:
	ox = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	if ox <= 0 {
		goto e
	}
	oy = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < oy {
		goto ey
	}
	goto e
b2:
	oD = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	if oD <= 0 {
		goto am
	}
	goto b3
b4:
	oI = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	if oI <= 0 {
		goto e
	}
	oJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if oJ <= 0 {
		goto e
	}
	goto b5
et:
	oO = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	if oO <= 0 {
		goto n
	}
	goto eu
X:
	oX = Fn21749(m, l0, b, o)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	al = oX
	goto H
er:
	fH = 65
	goto es
G:
	switch x - 25 {
	case 0:
		goto ez
	case 1:
		goto eA
	case 2:
		goto eB
	default:
		U = 0
		goto t
	}
bX:
	fJ = 4
	aO = o2 + fJ
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b2 = Fn27941(m, aO, 13, o3-fJ)
	a = m.M
	if b2 != 0 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aO
M:
	fN = l + 16
	fO = l + 152
	iM = 0
	*(*int64)(unsafe.Add(a, uint32(fO))) = iM
	fP = 8
	fQ = *(*int32)(unsafe.Add(a, uint32(fN)))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ))))
	if uint32((fR-58)&255) < 246 {
		b5 = fP
		goto aM
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[49]))))
	if fS == 0 {
		b5 = fP
		goto aM
	}
	fT = fS
	aQ = fQ + 1
	cE = iM
eD:
	iN = base.I64_extend_i32_u(fT) & 15
	sG = base.I64_div_s(9223372036854775807-iN, int64(10))
	if sG < cE {
		goto eE
	}
	iO = cE*10 + iN
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32((fU-58)&255) < 246 {
		goto eF
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[49]))))
	if fV != 0 {
		fT = fV
		aQ = aQ + 1
		cE = iO
		goto eD
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(fN))) = aQ
	*(*int64)(unsafe.Add(a, uint32(fO))) = iO
	b5 = 0
aM:
	fW = b5
eG:
	if fW == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(l)+152)) = -1
	goto G
eC:
	b3 = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = b3
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if o4 == 10 {
		goto eH
	}
	b4 = b3
eI:
	if uint32(b4) <= uint32(aO) {
		goto M
	}
	fL = b4 - 1
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	if 9 < uint32((o5-48)&255) {
		goto M
	}
	aP = fL
eJ:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aP
	if uint32(aP) <= uint32(aO) {
		goto M
	}
	fM = aP - 1
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if uint32((o6-48)&255) < 10 {
		aP = fM
		goto eJ
	}
	goto M
eH:
	fK = b2 - 2
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fK
	b4 = fK
	goto eI
eE:
	fW = 7
	goto eG
eB:
	sJ = *(*int64)(unsafe.Add(a, uint32(l)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = sJ
	po = Fn21747(m, l0, b, o, 1)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	U = po
	goto t
eA:
	iQ = *(*int64)(unsafe.Add(a, uint32(l)+152))
	if 0 <= iQ {
		goto eK
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pl = pk & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pl)
eL:
	sI = *(*int64)(unsafe.Add(a, uint32(l)+152))
	pm = Fn21746(m, l0, b, o, sI)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	U = pm
	goto t
ez:
	iP = *(*int64)(unsafe.Add(a, uint32(l)+152))
	if iP != -1 {
		goto eM
	}
	cF = -1
eN:
	if 0 <= cF {
		goto eO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pf = pe & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pf)
eP:
	pg = Fn21752(m, l0, b, o)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	U = pg
	goto t
eM:
	*(*int64)(unsafe.Add(a, uint32(l))) = iP
	o8 = Fn21616(m, l+16, 128, 9350008, l)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = fX | 8388608
	fY = Fn21819(m, l0, 4, l+16, o8)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = pb&-8388609 | fX&8388608
	if fY != 0 {
		U = fY
		goto t
	}
	sH = *(*int64)(unsafe.Add(a, uint32(l)+152))
	cF = sH
	goto eN
eO:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = cF
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pd = pc | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pd)
	goto eP
eK:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = iQ
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	pj = pi | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(pj)
	goto eL
bT:
	if g == 350 {
		goto eQ
	}
eR:
	pt = Fn21751(m, l0, b, o)
	a = m.M
	pu = m.ExcPending
	if pu != 0 {
		goto a
	}
	am = pt
	goto F
eQ:
	sK = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(D)+48)) = sK
	sL = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(D)+40)) = sL
	sM = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(D)+32)) = sM
	fZ = b6 + -32
	pq = Fn27955(m, fZ)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = f0 | 8388608
	f1 = Fn21819(m, l0, 4, fZ, pq)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	*(*int32)(unsafe.Add(a, uint32(l0)+1029)) = ps&-8388609 | f0&8388608
	if f1 != 0 {
		am = f1
		goto F
	}
	goto eR
bU:
	Fn21447(m, l0, 9019704, 0)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto a
	}
	am = 31
	goto F
bV:
	pz = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	if pz <= 0 {
		goto m
	}
	pA = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < pA {
		goto bW
	}
	goto m
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = g
	Fn21447(m, l0, 8949001, c+176)
	a = m.M
	pF = m.ExcPending
	if pF != 0 {
		goto a
	}
	e = 84
	f = c
	goto b
aN:
	Fn21447(m, l0, 8654400, 0)
	a = m.M
	q4 = m.ExcPending
	if q4 != 0 {
		goto a
	}
	C = 15
	goto h
aO:
	cr = v + 20
	Fn21687(m, cr)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	qE = *(*int32)(unsafe.Add(a, uint32(v)+36))
	hz = Fn21684(m, l0, qE, cp, cq&65535, cr)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	if hz != 0 {
		N = hz
		goto p
	}
	qG = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if qG != 0 {
		goto eS
	}
eT:
	hD = 1
	qL = *(*int32)(unsafe.Add(a, uint32(v)+440))
	an = Fn21387(m, l0, v, hD, int32(uint32(qL)>>11)&hD)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if an != 0 {
		goto eU
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if qQ&8 == 0 {
		goto aP
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hE != 0 {
		goto eV
	}
eW:
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	qS = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	qT = int32(*(*uint16)(unsafe.Add(a, uint32(hF)+20)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = qT
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = qS
	Fn21450(m, l0, 8953482, d+16)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
aP:
	qV = *(*int32)(unsafe.Add(a, uint32(v)+440))
	*(*int32)(unsafe.Add(a, uint32(v)+440)) = qV | 64
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if hG == 0 {
		goto A
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if qW&8 == 0 {
		goto A
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hH != 0 {
		goto eX
	}
	qZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if qZ <= 0 {
		goto A
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 9063818
	q0 = *(*int32)(unsafe.Add(a, uint32(hG<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(d))) = q0
	Fn21459(m, l0, 9005384, d)
	a = m.M
	q1 = m.ExcPending
	if q1 != 0 {
		goto a
	}
A:
	hI = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(hI)
	N = hI
p:
	q2 = *(*int32)(unsafe.Add(a, _consts[55]))
	m.T0[q2].(func(*base.Module, int32))(m, cp)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto a
	}
	C = N
	goto h
aj:
	if g != 227 {
		goto aQ
	}
	if b8 != 1 {
		goto aQ
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if p8 == 0 {
		goto aR
	}
	aV = b7
eZ:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aV
	gl = d + 100
	gm = d + 104
	iU = 0
	*(*int64)(unsafe.Add(a, uint32(gm))) = iU
	gn = 8
	gp = *(*int32)(unsafe.Add(a, uint32(gl)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	if uint32((gq-58)&255) < 246 {
		cf = gn
		goto aS
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq)+uint32(_consts[49]))))
	if gr == 0 {
		cf = gn
		goto aS
	}
	gs = gr
	aW = gp + 1
	cH = iU
e0:
	iV = base.I64_extend_i32_u(gs) & 15
	sP = base.I64_div_s(255-iV, int64(10))
	if sP < cH {
		goto e1
	}
	iW = cH*10 + iV
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if uint32((gt-58)&255) < 246 {
		goto e2
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+uint32(_consts[49]))))
	if gu != 0 {
		gs = gu
		aW = aW + 1
		cH = iW
		goto e0
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(gl))) = aW
	*(*int64)(unsafe.Add(a, uint32(gm))) = iW
	cf = 0
aS:
	gv = cf
e3:
	if gv != 0 {
		goto g
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)+100))
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if p9 != 44 {
		goto g
	}
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gw + 1
	gx = d + 100
	gy = d + 104
	iX = 0
	*(*int64)(unsafe.Add(a, uint32(gy))) = iX
	gz = 8
	gA = *(*int32)(unsafe.Add(a, uint32(gx)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	if uint32((gB-58)&255) < 246 {
		cg = gz
		goto aT
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(gB)+uint32(_consts[49]))))
	if gC == 0 {
		cg = gz
		goto aT
	}
	gD = gC
	aX = gA + 1
	cI = iX
e4:
	iY = base.I64_extend_i32_u(gD) & 15
	sR = base.I64_div_s(255-iY, int64(10))
	if sR < cI {
		goto e5
	}
	iZ = cI*10 + iY
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if uint32((gE-58)&255) < 246 {
		goto e6
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+uint32(_consts[49]))))
	if gF != 0 {
		gD = gF
		aX = aX + 1
		cI = iZ
		goto e4
	}
e6:
	*(*int32)(unsafe.Add(a, uint32(gx))) = aX
	*(*int64)(unsafe.Add(a, uint32(gy))) = iZ
	cg = 0
aT:
	gG = cg
e7:
	if gG != 0 {
		goto g
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	if qa != 44 {
		goto g
	}
	sS = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gH + 1
	gI = d + 100
	gJ = d + 104
	i0 = 0
	*(*int64)(unsafe.Add(a, uint32(gJ))) = i0
	gK = 8
	gL = *(*int32)(unsafe.Add(a, uint32(gI)))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL))))
	if uint32((gM-58)&255) < 246 {
		ch = gK
		goto aU
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+uint32(_consts[49]))))
	if gN == 0 {
		ch = gK
		goto aU
	}
	gO = gN
	aY = gL + 1
	cJ = i0
e8:
	i1 = base.I64_extend_i32_u(gO) & 15
	sT = base.I64_div_s(255-i1, int64(10))
	if sT < cJ {
		goto e9
	}
	i2 = cJ*10 + i1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if uint32((gP-58)&255) < 246 {
		goto fa
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[49]))))
	if gQ != 0 {
		gO = gQ
		aY = aY + 1
		cJ = i2
		goto e8
	}
fa:
	*(*int32)(unsafe.Add(a, uint32(gI))) = aY
	*(*int64)(unsafe.Add(a, uint32(gJ))) = i2
	ch = 0
aU:
	gR = ch
fb:
	if gR != 0 {
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if qb != 44 {
		goto g
	}
	sU = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = gS + 1
	gT = d + 100
	gU = d + 104
	i3 = 0
	*(*int64)(unsafe.Add(a, uint32(gU))) = i3
	gV = 8
	gW = *(*int32)(unsafe.Add(a, uint32(gT)))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW))))
	if uint32((gX-58)&255) < 246 {
		ci = gV
		goto aV
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(gX)+uint32(_consts[49]))))
	if gY == 0 {
		ci = gV
		goto aV
	}
	gZ = gY
	aZ = gW + 1
	cK = i3
fc:
	i4 = base.I64_extend_i32_u(gZ) & 15
	sV = base.I64_div_s(255-i4, int64(10))
	if sV < cK {
		goto fd
	}
	i5 = cK*10 + i4
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if uint32((g0-58)&255) < 246 {
		goto fe
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(g0)+uint32(_consts[49]))))
	if g1 != 0 {
		gZ = g1
		aZ = aZ + 1
		cK = i5
		goto fc
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(gT))) = aZ
	*(*int64)(unsafe.Add(a, uint32(gU))) = i5
	ci = 0
aV:
	g2 = ci
ff:
	if g2 != 0 {
		goto g
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(g3))))
	if qc != 44 {
		goto g
	}
	sW = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = g3 + 1
	g4 = d + 100
	g5 = d + 104
	i6 = 0
	*(*int64)(unsafe.Add(a, uint32(g5))) = i6
	g6 = 8
	g7 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if uint32((g8-58)&255) < 246 {
		cj = g6
		goto aW
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(g8)+uint32(_consts[49]))))
	if g9 == 0 {
		cj = g6
		goto aW
	}
	ha = g9
	a0 = g7 + 1
	cL = i6
fg:
	i7 = base.I64_extend_i32_u(ha) & 15
	sX = base.I64_div_s(255-i7, int64(10))
	if sX < cL {
		goto fh
	}
	i8 = cL*10 + i7
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if uint32((hb-58)&255) < 246 {
		goto fi
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb)+uint32(_consts[49]))))
	if hc != 0 {
		ha = hc
		a0 = a0 + 1
		cL = i8
		goto fg
	}
fi:
	*(*int32)(unsafe.Add(a, uint32(g4))) = a0
	*(*int64)(unsafe.Add(a, uint32(g5))) = i8
	cj = 0
aW:
	hd = cj
fj:
	if hd != 0 {
		goto g
	}
	he = *(*int32)(unsafe.Add(a, uint32(d)+100))
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if qd != 44 {
		goto g
	}
	sY = *(*int64)(unsafe.Add(a, uint32(d)+104))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = he + 1
	hf = d + 100
	hg = d + 104
	i9 = 0
	*(*int64)(unsafe.Add(a, uint32(hg))) = i9
	hh = 8
	hi = *(*int32)(unsafe.Add(a, uint32(hf)))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if uint32((hj-58)&255) < 246 {
		ck = hh
		goto aX
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+uint32(_consts[49]))))
	if hk == 0 {
		ck = hh
		goto aX
	}
	hl = hk
	a1 = hi + 1
	cM = i9
fk:
	ja = base.I64_extend_i32_u(hl) & 15
	sZ = base.I64_div_s(255-ja, int64(10))
	if sZ < cM {
		goto fl
	}
	jb = cM*10 + ja
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if uint32((hm-58)&255) < 246 {
		goto fm
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(hm)+uint32(_consts[49]))))
	if hn != 0 {
		hl = hn
		a1 = a1 + 1
		cM = jb
		goto fk
	}
fm:
	*(*int32)(unsafe.Add(a, uint32(hf))) = a1
	*(*int64)(unsafe.Add(a, uint32(hg))) = jb
	ck = 0
aX:
	ho = ck
fn:
	if ho == 0 {
		goto fo
	}
g:
	hp = aV + 1
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(hp))))
	if qe != 0 {
		aV = hp
		goto eZ
	}
aR:
	Fn21447(m, l0, 8798411, 0)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	C = 14
	goto h
s:
	Fn21447(m, l0, 8401392, 0)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto a
	}
	C = 13
	goto h
bK:
	L = f6
	goto bL
fp:
	sO = *(*int64)(unsafe.Add(a, uint32(d)+104))
	pR = m.G0
	V = pR - 112
	m.G0 = V
	gh = d + 100
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ca = 0
	if aT == ca {
		aU = ca
		goto Y
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aT)+192))
	if gi == 0 {
		aU = ca
		goto Y
	}
	cb = gi
fq:
	pS = *(*int32)(unsafe.Add(a, uint32(cb)))
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(pS)+4)))
	cc = int32(uint32(pT&8) >> 3)
	if cc != 0 {
		aU = cc
		goto Y
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if gj != 0 {
		cb = gj
		goto fq
	}
	aU = cc
Y:
	if aU != 0 {
		goto fr
	}
	pZ = Fn21315(m, l0, aT, V+13, V+14)
	a = m.M
	p0 = m.ExcPending
	if p0 != 0 {
		goto a
	}
	if pZ != 0 {
		goto aY
	}
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+14)))
	if p1 == 0 {
		goto aY
	}
	p2 = *(*int32)(unsafe.Add(a, _consts[57]))
	p3 = m.T0[p2].(func(*base.Module, int32) int32)(m, V+14)
	a = m.M
	p4 = m.ExcPending
	if p4 != 0 {
		goto a
	}
	cd = p3
fs:
	*(*int32)(unsafe.Add(a, uint32(gh))) = cd
	if cd != 0 {
		goto ft
	}
	gk = 27
fu:
	ce = gk
fv:
	m.G0 = V + 112
	if ce != 0 {
		C = ce
		goto h
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+100))
	cp = p6
	cq = base.I32_wrap_i64(sO)
	goto aO
bN:
	gg = 7
	goto bP
bQ:
	pO = *(*int32)(unsafe.Add(a, uint32(d)+96))
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(pO))))
	if pP == aR {
		goto fp
	}
	goto bR
aY:
	Fn21447(m, l0, 8654400, 0)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	ce = 15
	goto fv
fr:
	pU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	pW = *(*int32)(unsafe.Add(a, _consts[57]))
	pX = m.T0[pW].(func(*base.Module, int32) int32)(m, pV)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto a
	}
	cd = pX
	goto fs
ft:
	gk = 0
	goto fu
aZ:
	cp = hy
	cq = base.I32_wrap_i64(sY)<<8 + qh
	goto aO
aQ:
	if b8 == 0 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = g
	Fn21447(m, l0, 8948937, d+80)
	a = m.M
	qC = m.ExcPending
	if qC != 0 {
		goto a
	}
	C = 13
	goto h
fx:
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	hq = base.I32_wrap_i64(sW)
	hr = base.I32_wrap_i64(sU)
	hs = base.I32_wrap_i64(sS)
	ht = base.I32_wrap_i64(sQ)
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if hu&131072 != 0 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = hq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hs
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ht
	co = Fn21620(m, 8431224, d+32)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = co
	if co != 0 {
		hy = co
		goto aZ
	}
	C = 27
	goto h
fo:
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if qf != 0 {
		goto fx
	}
	goto aR
e1:
	gv = 7
	goto e3
e5:
	gG = 7
	goto e7
e9:
	gR = 7
	goto fb
fd:
	g2 = 7
	goto ff
fh:
	hd = 7
	goto fj
fl:
	ho = 7
	goto fn
fy:
	if hu&134217728 == 0 {
		goto a0
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hv != 0 {
		goto fz
	}
fA:
	qj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	*(*int32)(unsafe.Add(a, uint32(d - -64))) = qk
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = hq
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = hr
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = hs
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ht
	Fn21450(m, l0, 8939293, d+48)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
a0:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cl = 0
	if a2 == cl {
		a3 = cl
		goto Z
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a2)+192))
	if hw == 0 {
		a3 = cl
		goto Z
	}
	cm = hw
fB:
	qm = *(*int32)(unsafe.Add(a, uint32(cm)))
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(qm)+4)))
	cn = int32(uint32(qn&8) >> 3)
	if cn != 0 {
		a3 = cn
		goto Z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if hx != 0 {
		cm = hx
		goto fB
	}
	a3 = cn
Z:
	if a3 != 0 {
		goto fC
	}
	qt = Fn21315(m, l0, a2, d+96, d+104)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto a
	}
	if qt != 0 {
		goto aN
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+104)))
	if qv == 0 {
		goto aN
	}
	qw = *(*int32)(unsafe.Add(a, _consts[57]))
	qx = m.T0[qw].(func(*base.Module, int32) int32)(m, d+104)
	a = m.M
	qy = m.ExcPending
	if qy != 0 {
		goto a
	}
	a4 = qx
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = a4
	if a4 != 0 {
		hy = a4
		goto aZ
	}
	C = 27
	goto h
fz:
	qi = *(*int32)(unsafe.Add(a, uint32(hv)+4))
	if qi <= 0 {
		goto a0
	}
	goto fA
fC:
	qo = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	qq = *(*int32)(unsafe.Add(a, _consts[57]))
	qr = m.T0[qq].(func(*base.Module, int32) int32)(m, qp)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	a4 = qr
	goto fD
fw:
	qA = Fn21731(m, l0, b, v)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	C = qA
	goto h
eS:
	hA = v + 24
	Fn21687(m, hA)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(v)+16))
	qI = *(*int32)(unsafe.Add(a, uint32(hB)))
	qJ = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = Fn21684(m, l0, qI, qJ, cq&65535, hA)
	a = m.M
	qK = m.ExcPending
	if qK != 0 {
		goto a
	}
	if hC != 0 {
		N = hC
		goto p
	}
	goto eT
eU:
	if an == 27 {
		N = an
		goto p
	}
	if g != 229 {
		N = an
		goto p
	}
	qN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if qN != 0 {
		N = an
		goto p
	}
	qO = Fn21731(m, l0, b, v)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	N = qO
	goto p
eV:
	qR = *(*int32)(unsafe.Add(a, uint32(hE)+4))
	if qR <= 0 {
		goto aP
	}
	goto eW
eX:
	qX = *(*int32)(unsafe.Add(a, uint32(hH)+4))
	if qX <= 0 {
		goto A
	}
	qY = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < qY {
		goto eY
	}
	goto A
a1:
	rq = Fn21753(m, l0, b, hR)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto a
	}
	cs = rq
	goto ai
bD:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if hJ == 0 {
		goto fE
	}
	hM = hJ + 1
	if hM != 2 {
		hR = hM
		goto a1
	}
	Fn21447(m, l0, 9020446, 0)
	a = m.M
	ra = m.ExcPending
	if ra != 0 {
		goto a
	}
	cs = 30
	goto ai
fE:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if q6&8 == 0 {
		goto a2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if hL != 0 {
		goto fF
	}
fG:
	Fn21450(m, l0, 8847114, 0)
	a = m.M
	q8 = m.ExcPending
	if q8 != 0 {
		goto a
	}
a2:
	q9 = *(*int32)(unsafe.Add(a, uint32(hK)+440))
	*(*int32)(unsafe.Add(a, uint32(hK)+440)) = q9 & -1025
	hR = 1
	goto a1
fF:
	q7 = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	if q7 <= 0 {
		goto a2
	}
	goto fG
bE:
	rc = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	if rc <= 0 {
		goto ah
	}
	goto bF
bG:
	rf = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	if rf <= 0 {
		goto r
	}
	rg = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < rg {
		goto bH
	}
	goto r
bI:
	Fn21895(m, l0)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	goto bJ
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = -1
	if x == 33 {
		goto N
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if rt&32 != 0 {
		goto N
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1033)))
	if ru&1 != 0 {
		goto N
	}
	s0 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if 0 < s0 {
		goto N
	}
	hS = b + 48
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	if uint32(hT) < 7 {
		goto fH
	}
	hU = hT - 7
	if hU == 0 {
		goto fI
	}
	ct = 0
fJ:
	rv = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = ct + rv
	hV = i + 84
	hW = i + 88
	jc = 0
	*(*int64)(unsafe.Add(a, uint32(hW))) = jc
	hX = 8
	hY = *(*int32)(unsafe.Add(a, uint32(hV)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	if uint32((hZ-58)&255) < 246 {
		cu = hX
		goto a3
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ)+uint32(_consts[49]))))
	if h0 == 0 {
		cu = hX
		goto a3
	}
	h1 = h0
	a5 = hY + 1
	cN = jc
fK:
	jd = base.I64_extend_i32_u(h1) & 15
	s1 = base.I64_div_s(9223372036854775807-jd, int64(10))
	if s1 < cN {
		goto fL
	}
	je = cN*10 + jd
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if uint32((h2-58)&255) < 246 {
		goto fM
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(h2)+uint32(_consts[49]))))
	if h3 != 0 {
		h1 = h3
		a5 = a5 + 1
		cN = je
		goto fK
	}
fM:
	*(*int32)(unsafe.Add(a, uint32(hV))) = a5
	*(*int64)(unsafe.Add(a, uint32(hW))) = je
	cu = 0
a3:
	h4 = cu
fN:
	if h4 != 0 {
		goto aa
	}
	h5 = i + 84
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	rw = int32(*(*uint8)(unsafe.Add(a, uint32(h6))))
	if rw == 32 {
		goto fO
	}
	h7 = 5
fP:
	if h7 != 0 {
		goto aa
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(i)+84))
	h9 = 8541893
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if ia == 0 {
		goto fQ
	}
	cv = h8 + 1
	W = h9
	cw = 4
	ap = ia
fR:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ap != ib {
		a6 = W
		a7 = ap
		goto ab
	}
	if ib == 0 {
		a6 = W
		a7 = ap
		goto ab
	}
	if cw == 0 {
		a6 = W
		a7 = ap
		goto ab
	}
	cx = 1
	ic = W + cx
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if id != 0 {
		cv = cv + cx
		W = ic
		cw = cw - cx
		ap = id
		goto fR
	}
	a6 = ic
	a7 = 0
ab:
	ie = a6
	ig = a7
fS:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(ie))))
	if ig-rx != 0 {
		goto aa
	}
	s2 = *(*int64)(unsafe.Add(a, uint32(i)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = s2
ac:
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s3 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s3 <= Y {
		goto a4
	}
	if Y <= 0 {
		goto a4
	}
	ba = Y
	bb = Y
ad:
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = bb
	cO = ba
a5:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	if cy&134217728 == 0 {
		X = cy
		goto a6
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ii != 0 {
		goto fT
	}
fU:
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = cO
	Fn21450(m, l0, 8886012, i - -64)
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto a
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	X = rB
a6:
	if x == 33 {
		a8 = X
		goto ae
	}
	if X&134217728 == 0 {
		a8 = X
		goto ae
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ij != 0 {
		goto fV
	}
fW:
	s6 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = s6
	Fn21450(m, l0, 8886052, i+48)
	a = m.M
	rD = m.ExcPending
	if rD != 0 {
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	a8 = rE
ae:
	if a8&8192 != 0 {
		goto fX
	}
fY:
	rX = Fn21732(m, l0, b)
	a = m.M
	rY = m.ExcPending
	if rY != 0 {
		goto a
	}
	aq = rX
	goto E
B:
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if ry&32 == 0 {
		cO = ab
		goto a5
	}
	ba = ab
	bb = -1
	goto ad
a4:
	if x == 33 {
		cO = Y
		goto a5
	}
	ab = Y
	goto B
fH:
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s5 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s5 <= aa {
		ab = aa
		goto B
	}
	if aa <= 0 {
		ab = aa
		goto B
	}
	ba = aa
	bb = aa
	goto ad
fI:
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	s4 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	if s4 <= Z {
		ab = Z
		goto B
	}
	if Z <= 0 {
		ab = Z
		goto B
	}
	ba = Z
	bb = Z
	goto ad
N:
	jf = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if jf < 0 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = jf
	goto ac
aa:
	ih = ct + 1
	if hU != ih {
		ct = ih
		goto fJ
	}
	goto ac
fL:
	h4 = 7
	goto fN
fO:
	*(*int32)(unsafe.Add(a, uint32(h5))) = h6 + 1
	h7 = 0
	goto fP
fQ:
	ie = h9
	ig = 0
	goto fS
fT:
	rz = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	if rz <= 0 {
		X = cy
		goto a6
	}
	goto fU
fV:
	rC = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	if rC <= 0 {
		a8 = X
		goto ae
	}
	goto fW
fX:
	ik = Fn21390(m, l0, 1, 0, i+88)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto a
	}
	if ik != 0 {
		aq = ik
		goto E
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+88)))
	if rG != 0 {
		rV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
		rW = rV & 223
		*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rW)
		goto fY
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rH&8 == 0 {
		goto a7
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if il != 0 {
		goto fZ
	}
f0:
	Fn21450(m, l0, 8403625, 0)
	a = m.M
	rJ = m.ExcPending
	if rJ != 0 {
		goto a
	}
a7:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if im == 0 {
		goto C
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if rK&8 == 0 {
		goto C
	}
	in = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if in != 0 {
		goto f1
	}
	rN = *(*int32)(unsafe.Add(a, _consts[47]))
	if rN <= 0 {
		goto C
	}
f2:
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 9063818
	rO = *(*int32)(unsafe.Add(a, uint32(im<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = rO
	Fn21459(m, l0, 9005384, i+32)
	a = m.M
	rP = m.ExcPending
	if rP != 0 {
		goto a
	}
C:
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(rQ)
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	rS = rR | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(rS)
	rT = Fn21733(m, l0, b)
	a = m.M
	rU = m.ExcPending
	if rU != 0 {
		goto a
	}
	aq = rT
	goto E
fZ:
	rI = *(*int32)(unsafe.Add(a, uint32(il)+4))
	if rI <= 0 {
		goto a7
	}
	goto f0
f1:
	rL = *(*int32)(unsafe.Add(a, uint32(in)+4))
	if rL <= 0 {
		goto C
	}
	rM = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < rM {
		goto f2
	}
	goto C
ag:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	Fn21447(m, l0, 8948966, i+16)
	a = m.M
	r5 = m.ExcPending
	if r5 != 0 {
		goto a
	}
	ir = 19
	if x == 34 {
		goto f3
	}
	is = ir
f4:
	if g != 550 {
		goto f5
	}
	it = is
f6:
	aq = it
	goto E
bB:
	r0 = *(*int32)(unsafe.Add(a, uint32(ip)+4))
	if r0 <= 0 {
		goto l
	}
	r1 = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < r1 {
		goto bC
	}
	goto l
f3:
	is = 78
	goto f4
f5:
	it = ir
	goto f6
bx:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = g
	Fn21447(m, l0, 8949442, w+16)
	a = m.M
	r7 = m.ExcPending
	if r7 != 0 {
		goto a
	}
	if l0 == 0 {
		goto q
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if iu == 0 {
		goto q
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if r8&8 == 0 {
		goto q
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iv != 0 {
		goto f7
	}
	sb = *(*int32)(unsafe.Add(a, _consts[47]))
	if sb <= 0 {
		goto q
	}
f8:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 9063818
	sc = *(*int32)(unsafe.Add(a, uint32(iu<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(w))) = sc
	Fn21459(m, l0, 9005384, w)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto a
	}
q:
	se = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(se)
	a9 = 25
	goto O
f7:
	r9 = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	if r9 <= 0 {
		goto q
	}
	sa = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < sa {
		goto f8
	}
	goto q
by:
	if iw&134217728 == 0 {
		goto D
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ix == 0 {
		goto D
	}
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iy != 0 {
		goto f9
	}
	sh = *(*int32)(unsafe.Add(a, _consts[47]))
	if sh <= 0 {
		goto D
	}
ga:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 9063818
	si = *(*int32)(unsafe.Add(a, uint32(ix<<2)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = si
	Fn21459(m, l0, 9005384, w+32)
	a = m.M
	sj = m.ExcPending
	if sj != 0 {
		goto a
	}
D:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(iz)
	iA = Fn21390(m, l0, 1, iz, w+47)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
	if iA != 0 {
		a9 = iA
		goto O
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+47)))
	if sl == 0 {
		goto gb
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	su = st & 223
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(su)
	goto bz
f9:
	sf = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if sf <= 0 {
		goto D
	}
	sg = *(*int32)(unsafe.Add(a, _consts[47]))
	if 0 < sg {
		goto ga
	}
	goto D
gb:
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if sm&8 == 0 {
		goto a8
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if iB != 0 {
		goto gc
	}
gd:
	Fn21450(m, l0, 8403625, 0)
	a = m.M
	so = m.ExcPending
	if so != 0 {
		goto a
	}
a8:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+155)))
	sq = sp | 32
	*(*uint8)(unsafe.Add(a, uint32(b)+155)) = uint8(sq)
	sr = Fn21733(m, l0, b)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	a9 = sr
	goto O
gc:
	sn = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if sn <= 0 {
		goto a8
	}
	goto gd
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 9127677
	iD = Fn21717(m, l0, b, 8580213, c+32)
	a = m.M
	sz = m.ExcPending
	if sz != 0 {
		goto a
	}
	if iD != 0 {
		e = iD
		f = c
		goto b
	}
	Fn21745(m, l0, b, 8)
	a = m.M
	sA = m.ExcPending
	if sA != 0 {
		goto a
	}
	e = 0
	f = c
	goto b
}
func Fn23983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, gB, b, a9, gC, U, k, l, Z, ai, cX, gD, gE, gF, gG, gH int32
	var gI, cY, gJ, aj, gK, gL, gM, gN, gO, ba, gP, cZ, b5, c0, b6, c1 int32
	var gQ, c2, c3, c4, c5, gR, gS, gT, b7, gU, b8, c6, c7, gV, b9, c8 int32
	var c9, da, gW, gX, gY, gZ, ca, G, c, g0, ab, d, o, p, db, dc int32
	var f, q, au, bb, av, bc, aw, bd, ax, be, ay, bf, az, bg, aA, bh int32
	var aB, bi, aC, bj, aD, bk, aE, bl, aF, ac, s, t, cb, g1, dd, g2 int32
	var g3, g4, g5, g6, ak, h, u, de, a1, v, g7, g8, g9, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int32
	var i, e, r, aG, df, bm, aH, bn, aI, bo, aJ, bp, aK, bq, aL, br int32
	var aM, bs, aN, bt, aO, bu, aP, bv, aQ, bw, aR, dg, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, bx, E int32
	var dh, hL, hM, hN, di, aa, dj, dk, dl, hO, cc, dm, dn, do, dp, hP int32
	var dq, hQ, dr, hR, hS, hT, ds, dt, du, dv, hU, cd, dw, dx, dy, dz int32
	var hV, dA, hW, ce, a2, dB, hX, hY, hZ, h0, h1, h2, dC, h3, A, by int32
	var h4, g, h5, n, dD, h6, h7, h8, h9, ia, ib, dE, dF, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, V, aS, iH, w, iI int32
	var dG, dH, bz, ad, cf, dI, dJ, iJ, cg, ch, iK, dK, iL, iM, dL, dM int32
	var iN, dN, dO, ci, iO, iP, iQ, iR, dP, al, W, aT, iS, x, iT, dQ int32
	var dR, bA, ae, cj, dS, dT, iU, ck, cl, iV, dU, iW, iX, dV, dW, iY int32
	var dX, dY, cm, iZ, i0, i1, i2, dZ, am, H, aU, i3, y, i4, d0, d1 int32
	var bB, af, cn, d2, d3, i5, co, cp, i6, d4, i7, i8, d5, d6, i9, d7 int32
	var d8, cq, ja, jb, jc, jd, d9, an, ao, I, je, z, jf, ea, eb, bC int32
	var ag, cr, ec, ed, jg, cs, ct, jh, ee, ji, jj, ef, eg, jk, eh, ei int32
	var cu, jl, jm, jn, jo, ej, ap, ek, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, el, em, aV, aW, aX, J, K, F, X, aq, cv, jy, jz, jA, jB int32
	var jC, jD, jE, jF, en, eo, ep, eq, er, jG, jH, jI, B, jJ, jK, jL int32
	var es, jM, et, cw, eu, jN, cx, jO, bD, jP, jQ, jR, ev, ew, cy, jS int32
	var ex, ey, jT, jU, jV, jW, bE, cz, jX, jY, jZ, ez, C, j0, j1, j2 int32
	var eA, j3, eB, cA, eC, j4, cB, j5, bF, j6, j7, j8, eD, eE, cC, j9 int32
	var eF, eG, ka, kb, kc, kd, bG, cD, cE, ke, eH, eI, eJ, kf, kg, eK int32
	var kh, ki, aY, aZ, eL, eM, cF, kj, bH, kk, kl, eN, km, eO, bI, kn int32
	var ko, bJ, eP, kp, cG, bK, bL, bM, a3, a4, D, a5, eQ, a6, bN, Y int32
	var bO, kq, j, eR, kr, L, ks, cH, kt, bP, eS, eT, ku, kv, eU, kw int32
	var kx, eV, eW, eX, ky, N, kz, cI, kA, bQ, eY, eZ, kB, kC, e0, kD int32
	var kE, e1, e2, e3, kF, O, kG, cJ, kH, bR, e4, e5, kI, kJ, e6, kK int32
	var kL, e7, e8, e9, kM, P, kN, cK, kO, bS, fa, fb, kP, kQ, fc, kR int32
	var kS, fd, fe, ff, fg, kT, Q, kU, cL, kV, bT, fh, fi, kW, kX, fj int32
	var kY, kZ, fk, fl, fm, k0, R, k1, cM, k2, bU, fn, fo, k3, k4, fp int32
	var k5, k6, fq, fr, fs, k7, S, k8, cN, k9, bV, ft, fu, la, lb, fv int32
	var lc, ld, fw, fx, fy, le, T, lf, cO, lg, bW, fz, fA, lh, li, fB int32
	var lj, lk, fC, fD, fE, cP, bX, fF, ll, fG, cQ, lm, fH, fI, cR, fJ int32
	var fK, fL, fM, a0, fN, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx int32
	var ly, cS, fO, cT, fP, lz, lA, lB, fQ, lC, lD, fR, fS, fT, lE, lF int32
	var lG, lH, fU, lI, lJ, lK, lL, lM, lN, lO, lP, fV, fW, fX, lQ, lR int32
	var lS, lT, cU, lU, fY, lV, lW, lX, lY, lZ, l4, l5, l6, fZ, f0, f1 int32
	var l7, l8, l9, ma, cV, mb, f2, mc, md, me, mf, mg, mh, mi, mj, bY int32
	var mk, f3, ml, mm, mn, mo, mp, mq, mr, ms, mt, bZ, mu, f4, mv, mw int32
	var mx, my, mz, mA, mB, mC, mD, b0, mE, f5, mF, mG, mH, mI, mJ, mK int32
	var mL, mM, mN, ar, mO, f6, mP, f7, f8, mQ, mR, mS, mT, mU, f9, mV int32
	var mW, mX, mY, mZ, m0, m1, m2, as, m3, ga, m4, gb, gc, m5, m6, m7 int32
	var m8, m9, gd, na, nb, nc, nd, ne, nf, ng, nh, a7, ni, nj, nk, nl int32
	var nm, at, nn, ge, no, gf, np, nq, nr, ns, nt, gg, nu, nv, nw, nx int32
	var ny, nz, nA, nB, nC, nD, nE, gh, nF, nG, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, ah, nP, nQ, nR, nS, nT, nU, gi, gj, gk, nV, nW, gl, nX int32
	var nY, nZ, n0, n1, gm, n2, n3, gn, n4, n5, n6, n7, n8, gp, n9, oa int32
	var gq, ob, oc, gr, od, oe, of, gs, og, oh, gt, oi, oj, ok, ol, om int32
	var on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, oC int32
	var oD, oE, oF, oG, cW, oH, oI, gu, oJ, oK, oL, oM, b1, oN, oO, b2 int32
	var oP, oQ, oR, oS, oT, oU, gv, b3, oV, gw, oW, gx, oX, oY, oZ, o0 int32
	var o1, o2, o3, o4, o5, o6, gy, o7, o8, o9, pa, pb, pc, pd, pe, pf int32
	var pg, ph, gz, pi, pj, pk, pl, pm, pn, po, pp, pq, pr, ps, pt int32
	var b4, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI int64
	var pJ, pK, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, gA, pX int64
	var pY int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gL, g2, g5, g7, hb, hf, hj, hm, hp, ik, im, ir, it, jp, jr, jt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jv, ke, kw, kD, kK, kR, kY, k5, lc, lj, lC, lO, lV, l5, mc, mi
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ml, ms, mv, mC, mF, mM, mT, mV, m1, m8, na, ng, ns, nu, nA, nL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nP, nR, nT, n0, n7, n9, ob, od, og, oi, on, op, or, ot, ov, o5
	_, _, _, _, _, _, _, _, _, _ = o7, o9, pe, pg, pi, pk, pm, po, pq, ps
	a8 = 0
	gB = m.G0
	b = gB - 4064
	m.G0 = b
	a9 = Fn25528(m, b+4028, l1+1928)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4024)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(b)+4022)) = uint8(U)
	k = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+3960)) = uint16(k)
	l = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+3956)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3896)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3892)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3832)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3828)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3768)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3764)) = l
	Z = 23910368
	*(*int32)(unsafe.Add(a, uint32(b)+3760)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+3758)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+3696)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3692)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3632)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3628)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3568)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3564)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3504)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3500)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3496)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+3494)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+3432)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3428)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3368)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3364)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3304)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3300)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3240)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3236)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3232)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+3230)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+3168)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3164)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3104)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3100)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+3040)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+3036)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2976)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2968)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2966)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+2904)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2900)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2840)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2836)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2776)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2772)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2712)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2708)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2704)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2702)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+2640)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2636)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2576)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2572)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2512)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2508)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2448)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2444)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2440)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2438)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+2376)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2372)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2312)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2308)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2248)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2184)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2180)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2176)) = Z
	*(*uint8)(unsafe.Add(a, uint32(b)+2174)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+2112)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2108)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+2048)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+2044)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1984)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1980)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1920)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1916)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1912)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1908)) = 23910512
	*(*uint8)(unsafe.Add(a, uint32(b)+1906)) = uint8(U)
	*(*uint16)(unsafe.Add(a, uint32(b)+1844)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1840)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1780)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1776)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1716)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = l
	*(*uint16)(unsafe.Add(a, uint32(b)+1652)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+1648)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = Z
	ai = b + 1908
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if cX == 0 {
		goto F
	}
	gF = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1906)) = uint8(gF)
	Fn23685(m, ai, cX, l0, l3)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
G:
	gH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gH <= 0 {
		goto H
	}
	gz = a8
I:
	pi = Fn23050(m, ai)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1644)) = 23910368
	pk = Fn26647(m, b+1840)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	pm = Fn26647(m, b+1776)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	po = Fn26647(m, b+1712)
	a = m.M
	pp = m.ExcPending
	if pp != 0 {
		goto a
	}
	pq = Fn26647(m, b+1648)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto a
	}
	ps = Fn25523(m, a9)
	a = m.M
	pt = m.ExcPending
	if pt == 0 {
		m.G0 = b + 4064
		return gz
	}
a:
	return 0
F:
	Fn23684(m, b+1644, l0, l3)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+4024)) = uint8(gE)
	goto G
H:
	Fn23683(m, b+1624, l0, a9, l3)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	cY = Fn22966(m, b+1396, b+1624)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	aj = Fn23679(m, b+1416, cY, a9, l1, l3)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = Fn23435(m, cY)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	ba = b + 1384
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if gP != 1 {
		goto J
	}
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+56)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+728)))
	if base.I32_extend16_s(c0) <= 0 {
		goto K
	}
	b6 = c0
L:
	if 0 < b5 {
		goto M
	}
	c1 = b6
N:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c2 = gQ
	c3 = c1
	c4 = b6
	c5 = 5
O:
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = c5
	*(*uint16)(unsafe.Add(a, uint32(ba)+4)) = uint16(c2)
	*(*uint16)(unsafe.Add(a, uint32(ba)+2)) = uint16(c4)
	*(*uint16)(unsafe.Add(a, uint32(ba))) = uint16(c3)
	gR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if gR <= 0 {
		goto P
	}
	gy = a8
Q:
	o7 = Fn26647(m, aj+144)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	o9 = Fn26647(m, aj+80)
	a = m.M
	pa = m.ExcPending
	if pa != 0 {
		goto a
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+32)))
	if pb != 0 {
		goto R
	}
q:
	pe = Fn23435(m, aj+4)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	pg = Fn23435(m, b+1624)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	gz = gy
	goto I
J:
	cZ = 65535
	c2 = 65534
	c3 = cZ
	c4 = cZ
	c5 = 0
	goto O
K:
	b6 = b5
	goto L
M:
	c1 = b5
	goto N
P:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+436)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+437)))
	b7 = 1
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+732)))
	b8 = gN | base.B2i32(gO == b7)
	if b8&b7 != 0 {
		goto S
	}
	c6 = 128
T:
	c7 = gS | gT<<4&16 ^ b7 | gU<<10 | c6
	gV = int32(*(*int16)(unsafe.Add(a, uint32(b+1384))))
	if gV <= 0 {
		goto U
	}
	b9 = c7
V:
	if l2 == 0 {
		goto W
	}
X:
	ca = b9 | 2
Y:
	if l2 != 0 {
		goto Z
	}
	G = ca | 8192
aa:
	c = Fn25405(m, 4396)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	if c != 0 {
		goto ab
	}
ac:
	cb = Fn24003(m, b+100, G)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	dd = cb + 4
	g2 = Fn26655(m, c+72, dd)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = 23917532
	g4 = *(*int32)(unsafe.Add(a, uint32(cb)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = g4
	g5 = Fn26647(m, dd)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1380)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = a9
	ak = c + 68
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1368)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = aj
	h = b + 100
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(u)
	de = b + 1364
	*(*int32)(unsafe.Add(a, uint32(h))) = de
	*(*uint16)(unsafe.Add(a, uint32(h)+88)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+164)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+240)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+312)) = uint16(u)
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+1212)) = a1
	*(*uint8)(unsafe.Add(a, uint32(h)+1168)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(h)+1164)) = 40
	*(*uint16)(unsafe.Add(a, uint32(h)+1100)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+1036)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+972)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+908)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+844)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+780)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+716)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+652)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+588)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+524)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+456)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(h)+392)) = uint16(u)
	v = 24307284
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 23917712
	*(*int32)(unsafe.Add(a, uint32(h)+160)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 23917932
	*(*int32)(unsafe.Add(a, uint32(h)+236)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 23917976
	*(*int32)(unsafe.Add(a, uint32(h)+308)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+232)) = 23917844
	*(*int32)(unsafe.Add(a, uint32(h)+1160)) = b + 1269
	*(*int32)(unsafe.Add(a, uint32(h)+1096)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+1032)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+968)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+904)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+840)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+776)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+712)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+648)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+584)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+520)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+452)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+388)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+376)) = 23916104
	*(*int32)(unsafe.Add(a, uint32(h)+304)) = 23917888
	*(*uint8)(unsafe.Add(a, uint32(h)+1228)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(h)+1224)) = 8
	*(*int32)(unsafe.Add(a, uint32(h)+1220)) = b + 1332
	*(*int32)(unsafe.Add(a, uint32(h)+1216)) = a1
	*(*uint8)(unsafe.Add(a, uint32(h)+1169)) = uint8(a1)
	*(*int32)(unsafe.Add(a, uint32(c)+3096)) = de
	g7 = Fn26655(m, c+3104, b+108)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+3168)) = g9
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h)+76)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3172)) = uint8(ha)
	hb = Fn26655(m, c+3180, b+184)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(h)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+3244)) = hd
	he = int32(*(*uint8)(unsafe.Add(a, uint32(h)+152)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3248)) = uint8(he)
	hf = Fn26655(m, c+3256, b+260)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(h)+224))
	*(*int32)(unsafe.Add(a, uint32(c)+3320)) = hh
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+228)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3324)) = uint8(hi)
	hj = Fn26655(m, c+3332, b+336)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(h)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+3396)) = hl
	hm = Fn26655(m, c+3404, b+408)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)+372))
	*(*int32)(unsafe.Add(a, uint32(c)+3468)) = ho
	hp = Fn23978(m, c+3472, b+476)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn23604(m, c+4312, b+1316)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	Fn23979(m, h)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	i = c + 2180
	e = b + 100
	r = 23916620
	*(*int32)(unsafe.Add(a, uint32(e)+272)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+256)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+240)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+160)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	aG = b + 388
	df = 0
	*(*int32)(unsafe.Add(a, uint32(aG)+28)) = df
	*(*uint8)(unsafe.Add(a, uint32(aG)+12)) = uint8(df)
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = b + 404
	*(*int32)(unsafe.Add(a, uint32(aG))) = 23916276
	bm = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+330)) = uint16(bm)
	*(*uint8)(unsafe.Add(a, uint32(e)+328)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(e)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = b + 430
	*(*int32)(unsafe.Add(a, uint32(aG))) = 23917284
	aH = b + 440
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = bm
	*(*uint8)(unsafe.Add(a, uint32(aH)+12)) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = b + 456
	*(*int32)(unsafe.Add(a, uint32(aH))) = 23916276
	bn = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+382)) = uint16(bn)
	*(*uint8)(unsafe.Add(a, uint32(e)+380)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(e)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+372)) = b + 482
	*(*int32)(unsafe.Add(a, uint32(aH))) = 23917284
	aI = b + 492
	*(*int32)(unsafe.Add(a, uint32(aI)+28)) = bn
	*(*uint8)(unsafe.Add(a, uint32(aI)+12)) = uint8(bn)
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = b + 508
	*(*int32)(unsafe.Add(a, uint32(aI))) = 23916276
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+434)) = uint16(bo)
	*(*uint8)(unsafe.Add(a, uint32(e)+432)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(e)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+424)) = b + 534
	*(*int32)(unsafe.Add(a, uint32(aI))) = 23917284
	aJ = b + 544
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = bo
	*(*uint8)(unsafe.Add(a, uint32(aJ)+12)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 23916276
	bp = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+486)) = uint16(bp)
	*(*uint8)(unsafe.Add(a, uint32(e)+484)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+476)) = b + 586
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 23917284
	aK = b + 596
	*(*int32)(unsafe.Add(a, uint32(aK)+28)) = bp
	*(*uint8)(unsafe.Add(a, uint32(aK)+12)) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = b + 612
	*(*int32)(unsafe.Add(a, uint32(aK))) = 23916276
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+538)) = uint16(bq)
	*(*uint8)(unsafe.Add(a, uint32(e)+536)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(e)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+528)) = b + 638
	*(*int32)(unsafe.Add(a, uint32(aK))) = 23917284
	aL = b + 648
	*(*int32)(unsafe.Add(a, uint32(aL)+28)) = bq
	*(*uint8)(unsafe.Add(a, uint32(aL)+12)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = b + 664
	*(*int32)(unsafe.Add(a, uint32(aL))) = 23916276
	br = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+590)) = uint16(br)
	*(*uint8)(unsafe.Add(a, uint32(e)+588)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(e)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+580)) = b + 690
	*(*int32)(unsafe.Add(a, uint32(aL))) = 23917284
	aM = b + 700
	*(*int32)(unsafe.Add(a, uint32(aM)+28)) = br
	*(*uint8)(unsafe.Add(a, uint32(aM)+12)) = uint8(br)
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b + 716
	*(*int32)(unsafe.Add(a, uint32(aM))) = 23916276
	bs = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+642)) = uint16(bs)
	*(*uint8)(unsafe.Add(a, uint32(e)+640)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(e)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+632)) = b + 742
	*(*int32)(unsafe.Add(a, uint32(aM))) = 23917284
	aN = b + 752
	*(*int32)(unsafe.Add(a, uint32(aN)+28)) = bs
	*(*uint8)(unsafe.Add(a, uint32(aN)+12)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = b + 768
	*(*int32)(unsafe.Add(a, uint32(aN))) = 23916276
	bt = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+694)) = uint16(bt)
	*(*uint8)(unsafe.Add(a, uint32(e)+692)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(e)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+684)) = b + 794
	*(*int32)(unsafe.Add(a, uint32(aN))) = 23917284
	aO = b + 804
	*(*int32)(unsafe.Add(a, uint32(aO)+28)) = bt
	*(*uint8)(unsafe.Add(a, uint32(aO)+12)) = uint8(bt)
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = b + 820
	*(*int32)(unsafe.Add(a, uint32(aO))) = 23916276
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+746)) = uint16(bu)
	*(*uint8)(unsafe.Add(a, uint32(e)+744)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(e)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+736)) = b + 846
	*(*int32)(unsafe.Add(a, uint32(aO))) = 23917284
	aP = b + 856
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = bu
	*(*uint8)(unsafe.Add(a, uint32(aP)+12)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b + 872
	*(*int32)(unsafe.Add(a, uint32(aP))) = 23916276
	bv = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+798)) = uint16(bv)
	*(*uint8)(unsafe.Add(a, uint32(e)+796)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(e)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+788)) = b + 898
	*(*int32)(unsafe.Add(a, uint32(aP))) = 23917284
	aQ = b + 908
	*(*int32)(unsafe.Add(a, uint32(aQ)+28)) = bv
	*(*uint8)(unsafe.Add(a, uint32(aQ)+12)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b + 924
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 23916276
	bw = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+850)) = uint16(bw)
	*(*uint8)(unsafe.Add(a, uint32(e)+848)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(e)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+840)) = b + 950
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 23917284
	aR = b + 960
	*(*int32)(unsafe.Add(a, uint32(aR)+28)) = bw
	*(*uint8)(unsafe.Add(a, uint32(aR)+12)) = uint8(bw)
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = b + 976
	*(*int32)(unsafe.Add(a, uint32(aR))) = 23916276
	*(*int32)(unsafe.Add(a, uint32(e)+912)) = c + 3096
	dg = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+902)) = uint16(dg)
	*(*uint8)(unsafe.Add(a, uint32(e)+900)) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(e)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+892)) = b + 1002
	*(*int32)(unsafe.Add(a, uint32(aR))) = 23917284
	ht = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ht
	pu = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = pu
	hu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = hu
	pv = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = pv
	hv = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = hv
	pw = *(*int64)(unsafe.Add(a, uint32(e)+36))
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = pw
	hw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hw
	px = *(*int64)(unsafe.Add(a, uint32(e)+52))
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = px
	hx = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = hx
	py = *(*int64)(unsafe.Add(a, uint32(e)+68))
	*(*int64)(unsafe.Add(a, uint32(i)+68)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(e)+84))
	*(*int64)(unsafe.Add(a, uint32(i)+84)) = pz
	hy = *(*int32)(unsafe.Add(a, uint32(e)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+92)) = hy
	pA = *(*int64)(unsafe.Add(a, uint32(e)+100))
	*(*int64)(unsafe.Add(a, uint32(i)+100)) = pA
	hz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+124))
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = hA
	pB = *(*int64)(unsafe.Add(a, uint32(e)+116))
	*(*int64)(unsafe.Add(a, uint32(i)+116)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(e)+132))
	*(*int64)(unsafe.Add(a, uint32(i)+132)) = pC
	hB = *(*int32)(unsafe.Add(a, uint32(e)+140))
	*(*int32)(unsafe.Add(a, uint32(i)+140)) = hB
	pD = *(*int64)(unsafe.Add(a, uint32(e)+148))
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = pD
	hC = *(*int32)(unsafe.Add(a, uint32(e)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+156)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+172))
	*(*int32)(unsafe.Add(a, uint32(i)+172)) = hD
	pE = *(*int64)(unsafe.Add(a, uint32(e)+164))
	*(*int64)(unsafe.Add(a, uint32(i)+164)) = pE
	hE = *(*int32)(unsafe.Add(a, uint32(e)+188))
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = hE
	pF = *(*int64)(unsafe.Add(a, uint32(e)+180))
	*(*int64)(unsafe.Add(a, uint32(i)+180)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(e)+196))
	*(*int64)(unsafe.Add(a, uint32(i)+196)) = pG
	hF = *(*int32)(unsafe.Add(a, uint32(e)+204))
	*(*int32)(unsafe.Add(a, uint32(i)+204)) = hF
	pH = *(*int64)(unsafe.Add(a, uint32(e)+212))
	*(*int64)(unsafe.Add(a, uint32(i)+212)) = pH
	hG = *(*int32)(unsafe.Add(a, uint32(e)+220))
	*(*int32)(unsafe.Add(a, uint32(i)+220)) = hG
	pI = *(*int64)(unsafe.Add(a, uint32(e)+228))
	*(*int64)(unsafe.Add(a, uint32(i)+228)) = pI
	hH = *(*int32)(unsafe.Add(a, uint32(e)+236))
	*(*int32)(unsafe.Add(a, uint32(i)+236)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(e)+252))
	*(*int32)(unsafe.Add(a, uint32(i)+252)) = hI
	pJ = *(*int64)(unsafe.Add(a, uint32(e)+244))
	*(*int64)(unsafe.Add(a, uint32(i)+244)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(e)+260))
	*(*int64)(unsafe.Add(a, uint32(i)+260)) = pK
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+268))
	*(*int32)(unsafe.Add(a, uint32(i)+268)) = hJ
	pL = *(*int64)(unsafe.Add(a, uint32(e)+276))
	*(*int64)(unsafe.Add(a, uint32(i)+276)) = pL
	hK = *(*int32)(unsafe.Add(a, uint32(e)+284))
	*(*int32)(unsafe.Add(a, uint32(i)+284)) = hK
	bx = a8
ad:
	E = i + bx
	dh = E + 300
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if hL != 0 {
		goto ae
	}
af:
	di = 296
	aa = e + bx
	dj = aa + di
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(E+di))) = dk
	dl = aa + 300
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(hO)
	cc = aa + 304
	dm = aa + 292
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if cc == dn {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(E+292))) = dn
	*(*int32)(unsafe.Add(a, uint32(dj))) = 3
	hP = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(hP)
	*(*int32)(unsafe.Add(a, uint32(dm))) = cc
r:
	dq = 316
	hQ = *(*int32)(unsafe.Add(a, uint32(aa+dq)))
	*(*int32)(unsafe.Add(a, uint32(E+dq))) = hQ
	dr = E + 328
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if hR != 0 {
		goto ah
	}
ai:
	ds = 324
	dt = aa + ds
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(E+ds))) = du
	dv = aa + 328
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(dr))) = uint8(hU)
	cd = aa + 330
	dw = aa + 320
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if cd == dx {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(E+320))) = dx
	*(*int32)(unsafe.Add(a, uint32(dt))) = 4
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(dv))) = uint8(hV)
	*(*int32)(unsafe.Add(a, uint32(dw))) = cd
s:
	dA = bx + 52
	if dA != 624 {
		bx = dA
		goto ad
	}
	hW = *(*int32)(unsafe.Add(a, uint32(e)+912))
	*(*int32)(unsafe.Add(a, uint32(i)+912)) = hW
	ce = 624
ak:
	a2 = b + 100 + ce
	dB = a2 + 236
	*(*int32)(unsafe.Add(a, uint32(dB))) = 23917284
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(a2+276))))
	if hX != 0 {
		goto al
	}
am:
	*(*int32)(unsafe.Add(a, uint32(dB))) = 23916276
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+248))))
	if h0 != 0 {
		goto an
	}
ao:
	dC = ce - 52
	if dC != 0 {
		ce = dC
		goto ak
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	if h3 != 0 {
		goto ap
	}
	A = ai
aq:
	by = 0
	h4 = m.G0
	g = h4 - 128
	m.G0 = g
	h5 = m.G0
	n = h5 - 320
	m.G0 = n
	dD = 256
	h6 = *(*int32)(unsafe.Add(a, uint32(A)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+16))
	m.T0[h7].(func(*base.Module, int32, int32, int32))(m, n+dD, A, dD)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+16))
	m.T0[ia].(func(*base.Module, int32, int32, int32))(m, n+192, A, 0)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	dE = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+132)) = uint16(dE)
	dF = 24307284
	*(*int32)(unsafe.Add(a, uint32(n)+128)) = dF
	*(*uint16)(unsafe.Add(a, uint32(n)+68)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = dF
	ic = *(*int32)(unsafe.Add(a, uint32(A)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+28))
	ie = m.T0[id].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	if ie != 0 {
		goto ar
	}
as:
	if G&256 != 0 {
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	iw = Fn23498(m, n+256, iv, l3)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	if iw == 0 {
		goto b
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	iz = Fn23498(m, n+192, iy, l3)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	if iz == 0 {
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	iC = Fn23498(m, n+128, iB, l3)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	if iC == 0 {
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	iF = Fn23498(m, n - -64, iE, l3)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	if iF == 0 {
		goto b
	}
	V = n + 192
	aS = 0
	iH = m.G0
	w = iH - 48
	m.G0 = w
	iI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dG = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if dG < aS {
		goto at
	}
	dH = dG >> 5
au:
	if dH == 0 {
		al = aS
		goto c
	}
	bz = aS
	ad = 0
	cf = aS
	dI = aS
	dJ = aS
av:
	if ad < 0 {
		goto aw
	}
	if ad != 0 {
		goto ax
	}
	iN = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dN = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if dN < 0 {
		goto ay
	}
	dO = dN >> 5
az:
	if dO <= 0 {
		al = bz
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = dJ
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = cf
	pM = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = pN
	Fn23494(m, w+32, w, V, l3)
	a = m.M
	ci = 0
	iO = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ci < iO {
		al = ci
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	iQ = *(*int32)(unsafe.Add(a, uint32(w)+36))
	iR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dP = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if dP != -2 {
		bz = ci
		ad = iR
		cf = iP
		dI = iQ
		dJ = dP
		goto av
	}
	al = 1
c:
	m.G0 = w + 48
	if al != 0 {
		goto b
	}
	W = n + 192
	aT = 0
	iS = m.G0
	x = iS - 48
	m.G0 = x
	iT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if dQ < aT {
		goto aA
	}
	dR = dQ >> 5
aB:
	if dR == 0 {
		am = aT
		goto d
	}
	bA = aT
	ae = 0
	cj = aT
	dS = aT
	dT = aT
aC:
	if ae < 0 {
		goto aD
	}
	if ae != 0 {
		goto aE
	}
	iY = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dX = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if dX < 0 {
		goto aF
	}
	dY = dX >> 5
aG:
	if dY <= 0 {
		am = bA
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dS
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = dT
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = cj
	pO = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = pP
	Fn23494(m, x+32, x, W, l3)
	a = m.M
	cm = 0
	iZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cm < iZ {
		am = cm
		goto d
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(x)+40))
	i1 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	i2 = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+44))
	if dZ != -1 {
		bA = cm
		ae = i2
		cj = i0
		dS = i1
		dT = dZ
		goto aC
	}
	am = 1
d:
	m.G0 = x + 48
	if am != 0 {
		goto b
	}
	H = n - -64
	aU = 0
	i3 = m.G0
	y = i3 - 48
	m.G0 = y
	i4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d0 = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if d0 < aU {
		goto aH
	}
	d1 = d0 >> 5
aI:
	if d1 == 0 {
		an = aU
		goto e
	}
	bB = aU
	af = 0
	cn = aU
	d2 = aU
	d3 = aU
aJ:
	if af < 0 {
		goto aK
	}
	if af != 0 {
		goto aL
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d7 = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if d7 < 0 {
		goto aM
	}
	d8 = d7 >> 5
aN:
	if d8 <= 0 {
		an = bB
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d2
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = d3
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = cn
	pQ = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = pR
	Fn23494(m, y+32, y, H, l3)
	a = m.M
	cq = 0
	ja = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cq < ja {
		an = cq
		goto e
	}
	jb = *(*int32)(unsafe.Add(a, uint32(y)+40))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+36))
	jd = *(*int32)(unsafe.Add(a, uint32(y)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if d9 != -2 {
		bB = cq
		af = jd
		cn = jb
		d2 = jc
		d3 = d9
		goto aJ
	}
	an = 1
e:
	m.G0 = y + 48
	if an != 0 {
		goto b
	}
	ao = 0
	I = n - -64
	je = m.G0
	z = je - 48
	m.G0 = z
	jf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ea = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if ea < ao {
		goto aO
	}
	eb = ea >> 5
aP:
	if eb == 0 {
		ap = ao
		goto f
	}
	bC = ao
	ag = 0
	cr = ao
	ec = ao
	ed = ao
aQ:
	if ag < 0 {
		goto aR
	}
	if ag != 0 {
		goto aS
	}
	jk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	eh = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if eh < 0 {
		goto aT
	}
	ei = eh >> 5
aU:
	if ei <= 0 {
		ap = bC
		goto f
	}
j:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = ec
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = ed
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = cr
	pS = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(z)+24))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = pT
	Fn23494(m, z+32, z, I, l3)
	a = m.M
	cu = 0
	jl = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cu < jl {
		ap = cu
		goto f
	}
	jm = *(*int32)(unsafe.Add(a, uint32(z)+40))
	jn = *(*int32)(unsafe.Add(a, uint32(z)+36))
	jo = *(*int32)(unsafe.Add(a, uint32(z)+32))
	ej = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if ej != -1 {
		bC = cu
		ag = jo
		cr = jm
		ec = jn
		ed = ej
		goto aQ
	}
	ap = 1
f:
	m.G0 = z + 48
	if ap == 0 {
		ek = ao
		goto aV
	}
b:
	ek = 1
aV:
	jp = Fn26647(m, n - -64)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	jr = Fn26647(m, n+128)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	jt = Fn26647(m, n+192)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	jv = Fn26647(m, n+256)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	m.G0 = n + 320
	if ek != 0 {
		goto aW
	}
aX:
	m.G0 = g + 128
	if l2 == 0 {
		goto aY
	}
aZ:
	fU = Fn23943(m, b+100, aj, l1, G, l3)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	lJ = Fn23978(m, c+1340, fU)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+8))
	m.T0[lM].(func(*base.Module, int32, int32))(m, c, lJ)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	lO = Fn23982(m, fU)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
a0:
	if b8&1 == 0 {
		goto a1
	}
a2:
	ar = b + 100
	mO = 2
	*(*uint16)(unsafe.Add(a, uint32(ar)+8)) = uint16(mO)
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(ar))) = 23917532
	f6 = Fn25960(m, 0)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+68)) = f6
	f7 = b + 104
	f8 = l1 + 964
	mQ = Fn26552(m, f6, f8)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	if mQ != 0 {
		goto a3
	}
	mT = Fn26653(m, f7, f8)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto a
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 23917756
	f9 = b + 104
	mV = Fn26655(m, c+292, f9)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(ar)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(c)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+8))
	m.T0[mZ].(func(*base.Module, int32, int32))(m, c, c+288)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 23917532
	m1 = Fn26647(m, f9)
	a = m.M
	m2 = m.ExcPending
	if m2 != 0 {
		goto a
	}
	as = b + 100
	m3 = 2
	*(*uint16)(unsafe.Add(a, uint32(as)+8)) = uint16(m3)
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(as))) = 23917532
	ga = Fn25960(m, 15)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+68)) = ga
	gb = b + 104
	gc = l1 + 900
	m5 = Fn26552(m, ga, gc)
	a = m.M
	m6 = m.ExcPending
	if m6 != 0 {
		goto a
	}
	if m5 != 0 {
		goto a5
	}
	m8 = Fn26653(m, gb, gc)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(as))) = 23917668
	gd = b + 104
	na = Fn26655(m, c+144, gd)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(as)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(c)))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+8))
	m.T0[ne].(func(*base.Module, int32, int32))(m, c, c+140)
	a = m.M
	nf = m.ExcPending
	if nf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 23917532
	ng = Fn26647(m, gd)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	a7 = Fn26640(m, b+36, l0+372)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if nj&1 != 0 {
		goto t
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ak)+68))
	nl = Fn26552(m, nk, a7)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if nl != 0 {
		goto t
	}
	at = b + 100
	nn = 2
	*(*uint16)(unsafe.Add(a, uint32(at)+8)) = uint16(nn)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(at))) = 23917532
	ge = Fn25960(m, 0)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at)+68)) = ge
	gf = b + 104
	np = Fn26552(m, ge, a7)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto a
	}
	if np != 0 {
		goto a7
	}
	ns = Fn26653(m, gf, a7)
	a = m.M
	nt = m.ExcPending
	if nt != 0 {
		goto a
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(at))) = 23917800
	gg = b + 104
	nu = Fn26655(m, c+364, gg)
	a = m.M
	nv = m.ExcPending
	if nv != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(at)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(c)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+8))
	m.T0[ny].(func(*base.Module, int32, int32))(m, c, c+360)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = 23917532
	nA = Fn26647(m, gg)
	a = m.M
	nB = m.ExcPending
	if nB != 0 {
		goto a
	}
t:
	nC = *(*int32)(unsafe.Add(a, uint32(c)))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+8))
	m.T0[nD].(func(*base.Module, int32, int32))(m, c, ak)
	a = m.M
	nE = m.ExcPending
	if nE != 0 {
		goto a
	}
	gh = Fn23972(m, b+100, l1, b+1384, G)
	a = m.M
	nF = m.ExcPending
	if nF != 0 {
		goto a
	}
	nG = Fn23980(m, c+728, gh)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+8))
	m.T0[nJ].(func(*base.Module, int32, int32))(m, c, nG)
	a = m.M
	nK = m.ExcPending
	if nK != 0 {
		goto a
	}
	nL = Fn23981(m, gh)
	a = m.M
	nM = m.ExcPending
	if nM != 0 {
		goto a
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	if nN == 1 {
		goto a9
	}
ba:
	ah = b + 100
	*(*int32)(unsafe.Add(a, uint32(ah))) = 23917392
	nP = Fn26640(m, b+104, l1+708)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	nR = Fn23972(m, b+168, l1, b+1384, 48)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	nT = Fn24003(m, b+340, 32768)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	gi = 2
	*(*uint16)(unsafe.Add(a, uint32(ah)+380)) = uint16(gi)
	gj = 24307284
	*(*int32)(unsafe.Add(a, uint32(ah)+376)) = gj
	*(*uint16)(unsafe.Add(a, uint32(ah)+316)) = uint16(gi)
	*(*int32)(unsafe.Add(a, uint32(ah)+312)) = gj
	gk = b + 412
	nV = Fn25960(m, 11)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	gl = l1 + 388
	nX = Fn26552(m, nV, gl)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	if nX != 0 {
		goto bb
	}
	n0 = Fn26653(m, gk, gl)
	a = m.M
	n1 = m.ExcPending
	if n1 != 0 {
		goto a
	}
bc:
	gm = b + 476
	n2 = Fn25960(m, 12)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	gn = l1 + 452
	n4 = Fn26552(m, n2, gn)
	a = m.M
	n5 = m.ExcPending
	if n5 != 0 {
		goto a
	}
	if n4 != 0 {
		goto bd
	}
	n7 = Fn26653(m, gm, gn)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto a
	}
be:
	gp = b + 104
	n9 = Fn26655(m, c+904, gp)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	gq = b + 168
	ob = Fn23980(m, c+968, gq)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto a
	}
	gr = b + 344
	od = Fn26655(m, c+1144, gr)
	a = m.M
	oe = m.ExcPending
	if oe != 0 {
		goto a
	}
	of = *(*int32)(unsafe.Add(a, uint32(ah)+308))
	*(*int32)(unsafe.Add(a, uint32(c)+1208)) = of
	gs = b + 412
	og = Fn26655(m, c+1212, gs)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto a
	}
	gt = b + 476
	oi = Fn26655(m, c+1276, gt)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c)))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+8))
	m.T0[ol].(func(*base.Module, int32, int32))(m, c, c+900)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 23917392
	on = Fn26647(m, gt)
	a = m.M
	oo = m.ExcPending
	if oo != 0 {
		goto a
	}
	op = Fn26647(m, gs)
	a = m.M
	oq = m.ExcPending
	if oq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+240)) = 23917532
	or = Fn26647(m, gr)
	a = m.M
	os = m.ExcPending
	if os != 0 {
		goto a
	}
	ot = Fn23981(m, gq)
	a = m.M
	ou = m.ExcPending
	if ou != 0 {
		goto a
	}
	ov = Fn26647(m, gp)
	a = m.M
	ow = m.ExcPending
	if ow != 0 {
		goto a
	}
bf:
	ox = *(*int32)(unsafe.Add(a, uint32(c)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+8))
	m.T0[oy].(func(*base.Module, int32, int32))(m, c, c+4376)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	if b8&1 != 0 {
		goto bg
	}
bh:
	if l2 != 0 {
		goto bi
	}
bj:
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if oG == 1 {
		goto bk
	}
bl:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b2 = oN + oO
	if b2 == 0 {
		goto u
	}
	if b1 == 1 {
		goto u
	}
	Fn23748(m, b+24, base.F64_convert_i32_s(b1), b2)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
l:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if oT == 0 {
		goto bm
	}
bn:
	gv = b + 100
	b3 = Fn23740(m, b+12, b+24)
	a = m.M
	oV = m.ExcPending
	if oV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = 23918724
	gw = b + 104
	pY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(gw))) = pY
	oW = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*int32)(unsafe.Add(a, uint32(gw)+8)) = oW
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 0
	gx = b + 104
	Fn23743(m, c+4384, gx)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	oY = *(*int32)(unsafe.Add(a, uint32(c)))
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+8))
	m.T0[oZ].(func(*base.Module, int32, int32))(m, c, c+4380)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = 23918724
	Fn23744(m, gx)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto a
	}
	Fn23744(m, b3)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
bo:
	o3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(o3)
	Fn23744(m, b+24)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto a
	}
	o5 = Fn26647(m, a7)
	a = m.M
	o6 = m.ExcPending
	if o6 != 0 {
		goto a
	}
	gy = c
	goto Q
S:
	c6 = 33548
	goto T
U:
	b9 = c7 | 32
	goto V
W:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	if c8 != 0 {
		goto bp
	}
	c9 = ai
bq:
	if c8 != 0 {
		goto br
	}
	da = 264
bs:
	gW = *(*int32)(unsafe.Add(a, uint32(b+1644+da)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+20))
	gY = m.T0[gX].(func(*base.Module, int32) int32)(m, c9)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	if gY == 0 {
		ca = b9
		goto Y
	}
	goto X
bp:
	c9 = b + 1644
	goto bq
br:
	da = 0
	goto bs
Z:
	G = ca
	goto aa
ab:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = 23917076
	d = c + 68
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+228)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+300)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+372)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+444)) = uint16(o)
	p = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = p
	db = 23917596
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 23917668
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = 23917712
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+220)) = 23917756
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+292)) = 23917800
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 23917844
	*(*uint16)(unsafe.Add(a, uint32(d)+516)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+512)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = 23917888
	*(*int32)(unsafe.Add(a, uint32(d)+508)) = 23917932
	*(*int32)(unsafe.Add(a, uint32(d)+588)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+592)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+584)) = 23917976
	dc = 23916948
	*(*int32)(unsafe.Add(a, uint32(d)+660)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+672)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+736)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+740)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+676)) = uint16(o)
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+816)) = b4
	*(*int64)(unsafe.Add(a, uint32(d)+824)) = b4
	*(*int32)(unsafe.Add(a, uint32(d)+832)) = 23917392
	*(*int32)(unsafe.Add(a, uint32(d)+836)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+900)) = dc
	*(*int32)(unsafe.Add(a, uint32(d)+912)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+976)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+980)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+916)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+840)) = uint16(o)
	*(*int64)(unsafe.Add(a, uint32(d)+1064)) = b4
	*(*int64)(unsafe.Add(a, uint32(d)+1056)) = b4
	*(*uint16)(unsafe.Add(a, uint32(d)+1080)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(d)+1076)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+1148)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1212)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1288)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1352)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1420)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1484)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1548)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1612)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1676)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1740)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1804)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1868)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1932)) = uint16(o)
	*(*uint16)(unsafe.Add(a, uint32(d)+1996)) = uint16(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+2064)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(d)+1072)) = db
	*(*int32)(unsafe.Add(a, uint32(d)+1144)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1208)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1272)) = 23916104
	*(*int32)(unsafe.Add(a, uint32(d)+1284)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1348)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1416)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1480)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1544)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1608)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1672)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1736)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1800)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1864)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1928)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+1992)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+2056)) = c + 2133
	*(*int32)(unsafe.Add(a, uint32(d)+2060)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+2108)) = ab
	*(*uint8)(unsafe.Add(a, uint32(d)+2065)) = uint8(ab)
	f = c + 2180
	q = 23916620
	*(*int32)(unsafe.Add(a, uint32(f)+272)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+256)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+240)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+224)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	au = c + 2468
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = ab
	*(*uint8)(unsafe.Add(a, uint32(au)+12)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = c + 2484
	*(*int32)(unsafe.Add(a, uint32(au))) = 23916276
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+330)) = uint16(bb)
	*(*uint8)(unsafe.Add(a, uint32(f)+328)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(f)+324)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = c + 2510
	*(*int32)(unsafe.Add(a, uint32(au))) = 23917284
	av = c + 2520
	*(*int32)(unsafe.Add(a, uint32(av)+28)) = bb
	*(*uint8)(unsafe.Add(a, uint32(av)+12)) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = c + 2536
	*(*int32)(unsafe.Add(a, uint32(av))) = 23916276
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+382)) = uint16(bc)
	*(*uint8)(unsafe.Add(a, uint32(f)+380)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(f)+376)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+372)) = c + 2562
	*(*int32)(unsafe.Add(a, uint32(av))) = 23917284
	aw = c + 2572
	*(*int32)(unsafe.Add(a, uint32(aw)+28)) = bc
	*(*uint8)(unsafe.Add(a, uint32(aw)+12)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c + 2588
	*(*int32)(unsafe.Add(a, uint32(aw))) = 23916276
	bd = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+434)) = uint16(bd)
	*(*uint8)(unsafe.Add(a, uint32(f)+432)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(f)+428)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+424)) = c + 2614
	*(*int32)(unsafe.Add(a, uint32(aw))) = 23917284
	ax = c + 2624
	*(*int32)(unsafe.Add(a, uint32(ax)+28)) = bd
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c + 2640
	*(*int32)(unsafe.Add(a, uint32(ax))) = 23916276
	be = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+486)) = uint16(be)
	*(*uint8)(unsafe.Add(a, uint32(f)+484)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(f)+480)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+476)) = c + 2666
	*(*int32)(unsafe.Add(a, uint32(ax))) = 23917284
	ay = c + 2676
	*(*int32)(unsafe.Add(a, uint32(ay)+28)) = be
	*(*uint8)(unsafe.Add(a, uint32(ay)+12)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = c + 2692
	*(*int32)(unsafe.Add(a, uint32(ay))) = 23916276
	bf = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+538)) = uint16(bf)
	*(*uint8)(unsafe.Add(a, uint32(f)+536)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(f)+532)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+528)) = c + 2718
	*(*int32)(unsafe.Add(a, uint32(ay))) = 23917284
	az = c + 2728
	*(*int32)(unsafe.Add(a, uint32(az)+28)) = bf
	*(*uint8)(unsafe.Add(a, uint32(az)+12)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = c + 2744
	*(*int32)(unsafe.Add(a, uint32(az))) = 23916276
	bg = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+590)) = uint16(bg)
	*(*uint8)(unsafe.Add(a, uint32(f)+588)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(f)+584)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+580)) = c + 2770
	*(*int32)(unsafe.Add(a, uint32(az))) = 23917284
	aA = c + 2780
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = bg
	*(*uint8)(unsafe.Add(a, uint32(aA)+12)) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = c + 2796
	*(*int32)(unsafe.Add(a, uint32(aA))) = 23916276
	bh = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+642)) = uint16(bh)
	*(*uint8)(unsafe.Add(a, uint32(f)+640)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(f)+636)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+632)) = c + 2822
	*(*int32)(unsafe.Add(a, uint32(aA))) = 23917284
	aB = c + 2832
	*(*int32)(unsafe.Add(a, uint32(aB)+28)) = bh
	*(*uint8)(unsafe.Add(a, uint32(aB)+12)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = c + 2848
	*(*int32)(unsafe.Add(a, uint32(aB))) = 23916276
	bi = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+694)) = uint16(bi)
	*(*uint8)(unsafe.Add(a, uint32(f)+692)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(f)+688)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+684)) = c + 2874
	*(*int32)(unsafe.Add(a, uint32(aB))) = 23917284
	aC = c + 2884
	*(*int32)(unsafe.Add(a, uint32(aC)+28)) = bi
	*(*uint8)(unsafe.Add(a, uint32(aC)+12)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = c + 2900
	*(*int32)(unsafe.Add(a, uint32(aC))) = 23916276
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+746)) = uint16(bj)
	*(*uint8)(unsafe.Add(a, uint32(f)+744)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+740)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+736)) = c + 2926
	*(*int32)(unsafe.Add(a, uint32(aC))) = 23917284
	aD = c + 2936
	*(*int32)(unsafe.Add(a, uint32(aD)+28)) = bj
	*(*uint8)(unsafe.Add(a, uint32(aD)+12)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c + 2952
	*(*int32)(unsafe.Add(a, uint32(aD))) = 23916276
	bk = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+798)) = uint16(bk)
	*(*uint8)(unsafe.Add(a, uint32(f)+796)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+788)) = c + 2978
	*(*int32)(unsafe.Add(a, uint32(aD))) = 23917284
	aE = c + 2988
	*(*int32)(unsafe.Add(a, uint32(aE)+28)) = bk
	*(*uint8)(unsafe.Add(a, uint32(aE)+12)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c + 3004
	*(*int32)(unsafe.Add(a, uint32(aE))) = 23916276
	bl = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+850)) = uint16(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+848)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(f)+844)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+840)) = c + 3030
	*(*int32)(unsafe.Add(a, uint32(aE))) = 23917284
	aF = c + 3040
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = bl
	*(*uint8)(unsafe.Add(a, uint32(aF)+12)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c + 3056
	*(*int32)(unsafe.Add(a, uint32(aF))) = 23916276
	ac = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+902)) = uint16(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+900)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(f)+896)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+892)) = c + 3082
	*(*int32)(unsafe.Add(a, uint32(aF))) = 23917284
	s = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+3040)) = uint16(s)
	t = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+3036)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3116)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3112)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+3032)) = 23917712
	*(*uint16)(unsafe.Add(a, uint32(d)+3192)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3188)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+3108)) = 23917932
	*(*uint16)(unsafe.Add(a, uint32(d)+3268)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3264)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+3184)) = 23917976
	*(*uint16)(unsafe.Add(a, uint32(d)+3340)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3336)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+3260)) = 23917844
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = c + 4265
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = t
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+4000)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3996)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3936)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3932)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3872)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3868)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3808)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3804)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3744)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3740)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3680)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3676)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3616)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3612)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3552)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3548)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3484)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3480)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+3420)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(d)+3416)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+3404)) = 23916104
	*(*int32)(unsafe.Add(a, uint32(d)+3332)) = 23917888
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = c + 4328
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = ac
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 23918724
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = 23919160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = 23918636
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = 23918948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = 23918776
	goto ac
ae:
	hM = *(*int32)(unsafe.Add(a, uint32(E+292)))
	Fn25407(m, hM)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	goto af
ag:
	do = E + 304
	*(*int32)(unsafe.Add(a, uint32(E+292))) = do
	dp = dk << 2
	if dp == 0 {
		goto r
	}
	base.MemoryCopy(m, do, cc, dp)
	goto r
ah:
	hS = *(*int32)(unsafe.Add(a, uint32(E+320)))
	Fn25407(m, hS)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto ai
aj:
	dy = E + 330
	*(*int32)(unsafe.Add(a, uint32(E+320))) = dy
	dz = du << 1
	if dz == 0 {
		goto s
	}
	base.MemoryCopy(m, dy, cd, dz)
	goto s
al:
	hY = *(*int32)(unsafe.Add(a, uint32(a2+268)))
	Fn25407(m, hY)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	goto am
an:
	h1 = *(*int32)(unsafe.Add(a, uint32(a2+240)))
	Fn25407(m, h1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto ao
ap:
	A = b + 1644
	goto aq
ar:
	ih = *(*int32)(unsafe.Add(a, uint32(A)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	m.T0[ii].(func(*base.Module, int32, int32, int32))(m, n, A, 768)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	ik = Fn26655(m, n+128, n)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	im = Fn26647(m, n)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(A)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+16))
	m.T0[ip].(func(*base.Module, int32, int32, int32))(m, n, A, 512)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	ir = Fn26655(m, n - -64, n)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	it = Fn26647(m, n)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	goto as
at:
	dH = iI
	goto au
aw:
	al = bz
	goto c
ax:
	switch cf {
	case 0:
	default:
		goto g
	case 2:
		goto bt
	}
	iM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if dL < 0 {
		goto bu
	}
	dM = dL >> 5
bv:
	if ad < dM {
		goto g
	}
	al = bz
	goto c
bt:
	iJ = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(V)+4)))
	if cg < 0 {
		goto bw
	}
	ch = cg >> 5
bx:
	if uint32(ch) <= uint32(ad) {
		goto g
	}
	if ad != ch-1 {
		goto g
	}
	iK = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if cg&2 != 0 {
		goto by
	}
	dK = iK
bz:
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1+dK))))
	if iL != 39 {
		goto g
	}
	al = 0
	goto c
bw:
	ch = iJ
	goto bx
by:
	dK = n + 198
	goto bz
bu:
	dM = iM
	goto bv
ay:
	dO = iN
	goto az
aA:
	dR = iT
	goto aB
aD:
	am = bA
	goto d
aE:
	switch cj {
	case 0:
	default:
		goto h
	case 2:
		goto bA
	}
	iX = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if dV < 0 {
		goto bB
	}
	dW = dV >> 5
bC:
	if ae < dW {
		goto h
	}
	am = bA
	goto d
bA:
	iU = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(W)+4)))
	if ck < 0 {
		goto bD
	}
	cl = ck >> 5
bE:
	if uint32(cl) <= uint32(ae) {
		goto h
	}
	if ae != cl-1 {
		goto h
	}
	iV = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if ck&2 != 0 {
		goto bF
	}
	dU = iV
bG:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1+dU))))
	if iW != 39 {
		goto h
	}
	am = 0
	goto d
bD:
	cl = iU
	goto bE
bF:
	dU = n + 198
	goto bG
bB:
	dW = iX
	goto bC
aF:
	dY = iY
	goto aG
aH:
	d1 = i4
	goto aI
aK:
	an = bB
	goto e
aL:
	switch cn {
	case 0:
	default:
		goto i
	case 2:
		goto bH
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d5 = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if d5 < 0 {
		goto bI
	}
	d6 = d5 >> 5
bJ:
	if af < d6 {
		goto i
	}
	an = bB
	goto e
bH:
	i5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	co = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if co < 0 {
		goto bK
	}
	cp = co >> 5
bL:
	if uint32(cp) <= uint32(af) {
		goto i
	}
	if af != cp-1 {
		goto i
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if co&2 != 0 {
		goto bM
	}
	d4 = i6
bN:
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1+d4))))
	if i7 != 39 {
		goto i
	}
	an = 0
	goto e
bK:
	cp = i5
	goto bL
bM:
	d4 = H + 6
	goto bN
bI:
	d6 = i8
	goto bJ
aM:
	d8 = i9
	goto aN
aO:
	eb = jf
	goto aP
aR:
	ap = bC
	goto f
aS:
	switch cr {
	case 0:
	default:
		goto j
	case 2:
		goto bO
	}
	jj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ef = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if ef < 0 {
		goto bP
	}
	eg = ef >> 5
bQ:
	if ag < eg {
		goto j
	}
	ap = bC
	goto f
bO:
	jg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cs = int32(*(*int16)(unsafe.Add(a, uint32(I)+4)))
	if cs < 0 {
		goto bR
	}
	ct = cs >> 5
bS:
	if uint32(ct) <= uint32(ag) {
		goto j
	}
	if ag != ct-1 {
		goto j
	}
	jh = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cs&2 != 0 {
		goto bT
	}
	ee = jh
bU:
	ji = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1+ee))))
	if ji != 39 {
		goto j
	}
	ap = 0
	goto f
bR:
	ct = jg
	goto bS
bT:
	ee = I + 6
	goto bU
bP:
	eg = jj
	goto bQ
aT:
	ei = jk
	goto aU
aW:
	jx = 2
	*(*uint16)(unsafe.Add(a, uint32(g)+68)) = uint16(jx)
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = 24307284
	el = c + 2468
	em = G & 1024
	aV = g + 12
	aW = g + 50
	aX = g + 24
	J = by
	K = by
	F = by
	X = by
	aq = a8
bV:
	cv = K & 1
	if cv != 0 {
		goto bW
	}
bX:
	if uint32(K&255) < 2 {
		goto bY
	}
	en = 0
bZ:
	if en != 0 {
		a3 = J
		a4 = F
		D = X
		a5 = aq
		goto k
	}
	eo = K & 6
	if base.B2i32(em == 0)&base.B2i32(eo == 2) != 0 {
		a3 = J
		a4 = F
		D = X
		a5 = aq
		goto k
	}
	ep = 1
	eq = int32(uint32(K&254) >> (uint(ep) % 32))
	er = 0
	Fn23820(m, A, ep, eq, er, 5, er, cv, g - -64)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	jH = *(*int32)(unsafe.Add(a, uint32(i)+912))
	Fn23961(m, g+8, g - -64, jH, G, g+63, l3)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	B = el + aq*52
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if jJ != 0 {
		goto b0
	}
b1:
	es = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = es
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	*(*uint8)(unsafe.Add(a, uint32(B)+12)) = uint8(jM)
	et = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aX == et {
		goto b2
	}
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(jN)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aX
	cx = et
v:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = cx
	jO = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = jO
	bD = B + 32
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(B)+40)))
	if jP != 0 {
		goto b3
	}
b4:
	ev = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = ev
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*uint8)(unsafe.Add(a, uint32(B)+40)) = uint8(ew)
	cy = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if aW != cy {
		goto b5
	}
	ex = B + 42
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = ex
	ey = ev << 1
	if ey != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23917284
	if ew&255 == 0 {
		goto w
	}
	Fn25407(m, cy)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916276
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if jU != 0 {
		goto b8
	}
b9:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+63)))
	cz = 0
	Fn23820(m, A, cz, eq, cz, 5, cz, cv, g - -64)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(i)+912))
	Fn23961(m, g+8, g - -64, jY, G, g+7, l3)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	ez = aq + bE
	C = el + ez*52
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if j0 != 0 {
		goto ca
	}
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = eA
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	*(*uint8)(unsafe.Add(a, uint32(C)+12)) = uint8(j3)
	eB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aX == eB {
		goto cc
	}
	j4 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(j4)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 3
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aX
	cB = eB
x:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cB
	j5 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = j5
	bF = C + 32
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+40)))
	if j6 != 0 {
		goto cd
	}
ce:
	eD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+48)))
	*(*uint8)(unsafe.Add(a, uint32(C)+40)) = uint8(eE)
	cC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if aW != cC {
		goto cf
	}
	eF = C + 42
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = eF
	eG = eD << 1
	if eG != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23917284
	if eE&255 == 0 {
		goto y
	}
	Fn25407(m, cC)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916276
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if kb != 0 {
		goto ci
	}
cj:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if bG != 0 {
		goto ck
	}
	cD = 0
cl:
	if bE != 0 {
		goto cm
	}
	cE = 0
cn:
	ke = base.B2i32(uint32(K&255) < 2)
	if uint32(K&255) < 2 {
		aY = cE
		aZ = cD
		goto m
	}
	eH = 1
	eI = bE ^ eH
	if eI != 0 {
		goto co
	}
	eJ = eH
cp:
	if eJ != 0 {
		goto cq
	}
cr:
	eK = bG ^ 1
	if J != 0 {
		goto z
	}
	if eK == 0 {
		goto z
	}
	bK = 0
	bL = F
	bM = X
n:
	a3 = bK
	a4 = bL
	D = bM
	a5 = bG + ez
k:
	if uint32(K&255) < 5 {
		J = a3
		K = K + 1
		F = a4
		X = D
		aq = a5
		goto bV
	}
	if 2 <= D {
		goto cs
	}
ct:
	if D <= 0 {
		goto A
	}
	fL = D & 3
	fM = 0
	if 4 <= uint32(D) {
		goto cu
	}
	fO = fM
cv:
	cT = i + fO<<4
	fP = fL
cw:
	lz = *(*int32)(unsafe.Add(a, uint32(c)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+8))
	m.T0[lA].(func(*base.Module, int32, int32))(m, c, cT)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	fQ = fP - 1
	if fQ != 0 {
		cT = cT + 16
		fP = fQ
		goto cw
	}
A:
	lC = Fn26647(m, g - -64)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	goto aX
bW:
	jy = *(*int32)(unsafe.Add(a, uint32(A)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+20))
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	if jA == 0 {
		a3 = J
		a4 = F
		D = X
		a5 = aq
		goto k
	}
	jC = *(*int32)(unsafe.Add(a, uint32(i)+912))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(jE)+84)))
	if jF&65505 != 0 {
		a3 = J
		a4 = F
		D = X
		a5 = aq
		goto k
	}
	goto bX
bY:
	en = em
	goto bZ
b0:
	jK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn25407(m, jK)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto b1
b2:
	cw = B + 16
	eu = es << 2
	if eu == 0 {
		cx = cw
		goto v
	}
	base.MemoryCopy(m, cw, aX, eu)
	cx = cw
	goto v
b3:
	jQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	Fn25407(m, jQ)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto a
	}
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(bD))) = cy
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aW
	goto w
b6:
	base.MemoryCopy(m, ex, aW, ey)
	goto b7
b8:
	jV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn25407(m, jV)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto b9
ca:
	j1 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn25407(m, j1)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	goto cb
cc:
	cA = C + 16
	eC = eA << 2
	if eC == 0 {
		cB = cA
		goto x
	}
	base.MemoryCopy(m, cA, aX, eC)
	cB = cA
	goto x
cd:
	j7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	Fn25407(m, j7)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto ce
cf:
	*(*int32)(unsafe.Add(a, uint32(bF))) = cC
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(j9)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aW
	goto y
cg:
	base.MemoryCopy(m, eF, aW, eG)
	goto ch
ci:
	kc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn25407(m, kc)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	goto cj
ck:
	cD = C
	goto cl
cm:
	cE = B
	goto cn
m:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cE
	eL = 4
	eM = i + X<<(uint(eL)%32)
	pU = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(eM)+4)) = pU
	cF = base.B2i32(eo == eL)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cF
	kj = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(eM)+12)) = kj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916620
	bH = X + 1
	if G&128 == 0 {
		cG = bH
		goto o
	}
	if bG&bE == 0 {
		cG = bH
		goto o
	}
	if uint32(K&255) < 2 {
		goto B
	}
	if aY == 0 {
		goto B
	}
	kk = Fn23963(m, bD, aY+32)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	if kk != 0 {
		bI = bH
		goto cx
	}
B:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = B
	eN = i + bH<<4
	pV = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(eN)+4)) = pV
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cF
	km = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(eN)+12)) = km
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916620
	eO = X + 2
	if uint32(K&255) < 2 {
		bJ = eO
		goto C
	}
	bI = eO
cx:
	if aZ == 0 {
		bJ = bI
		goto C
	}
	kn = Fn23963(m, bF, aZ+32)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	if kn != 0 {
		cG = bI
		goto o
	}
	bJ = bI
C:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	eP = i + bJ<<4
	pW = *(*int64)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(eP)+4)) = pW
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cF
	kp = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(eP)+12)) = kp
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916620
	bK = aZ
	bL = aY
	bM = bJ + 1
	goto n
p:
	aY = F
	aZ = J
	goto m
co:
	eJ = F
	goto cp
cq:
	if base.B2i32(F == 0)|eI != 0 {
		goto p
	}
	kf = Fn23963(m, bD, F+32)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	if kf == 0 {
		goto p
	}
	goto cr
z:
	if base.B2i32(J == 0)|eK != 0 {
		goto p
	}
	kh = Fn23963(m, bF, J+32)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	if kh != 0 {
		bK = J
		bL = F
		bM = X
		goto n
	}
	aY = F
	aZ = J
	goto m
o:
	bK = aZ
	bL = aY
	bM = cG
	goto n
cs:
	eQ = g + 12
	a6 = 1
	bN = 0
D:
	Y = i + a6<<4
	bO = Y - 16
	kq = m.G0
	j = kq - 112
	m.G0 = j
	eR = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if eR != 0 {
		goto cy
	}
	eW = 0
cz:
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if eX != 0 {
		goto cA
	}
	e2 = 0
cB:
	if e2 != eW {
		goto cC
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if fg != 0 {
		goto cD
	}
	fl = 0
cE:
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fm != 0 {
		goto cF
	}
	fr = 0
cG:
	if fr == fl {
		cP = 0
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if fs != 0 {
		goto cH
	}
	fx = 0
cI:
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if fy != 0 {
		goto cJ
	}
	fD = 0
cK:
	if fD < fx {
		goto cL
	}
	fE = 1
cM:
	cP = fE
E:
	m.G0 = j + 112
	if 0 < cP {
		goto cN
	}
	fI = 1
	cR = a6 + fI
	fJ = base.B2i32(cR < D)
	if cR < D {
		goto cO
	}
	fK = fI
cP:
	if (fJ|bN)&1 != 0 {
		a6 = fK
		bN = fJ & bN
		goto D
	}
	goto ct
cy:
	kr = *(*int32)(unsafe.Add(a, uint32(eR)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kr
	L = j + 44
	ks = 8
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(ks)
	*(*int32)(unsafe.Add(a, uint32(L))) = 24307284
	cH = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cH == 0 {
		goto cQ
	}
	bP = Fn26892(m, cH)
	a = m.M
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if bP <= 1023 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bP
	eT = eS | -32
cS:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cH
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(eT)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bP + 1
cT:
	ku = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(L)+4)))
	kw = Fn26647(m, L)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	if eU < 0 {
		goto cU
	}
	eV = eU >> 5
cV:
	eW = eV
	goto cz
cQ:
	kt = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(kt)
	goto cT
cR:
	eT = eS&31 | bP<<5
	goto cS
cU:
	eV = kv
	goto cV
cA:
	ky = *(*int32)(unsafe.Add(a, uint32(eX)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = ky
	N = j + 44
	kz = 8
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kz)
	*(*int32)(unsafe.Add(a, uint32(N))) = 24307284
	cI = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cI == 0 {
		goto cW
	}
	bQ = Fn26892(m, cI)
	a = m.M
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if bQ <= 1023 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bQ
	eZ = eY | -32
cY:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = cI
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(eZ)
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bQ + 1
cZ:
	kB = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e0 = int32(*(*int16)(unsafe.Add(a, uint32(N)+4)))
	kD = Fn26647(m, N)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	if e0 < 0 {
		goto c0
	}
	e1 = e0 >> 5
c1:
	e2 = e1
	goto cB
cW:
	kA = 2
	*(*uint16)(unsafe.Add(a, uint32(N)+4)) = uint16(kA)
	goto cZ
cX:
	eZ = eY&31 | bQ<<5
	goto cY
c0:
	e1 = kC
	goto c1
cC:
	e3 = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if e3 != 0 {
		goto c2
	}
	e8 = 0
c3:
	e9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if e9 != 0 {
		goto c4
	}
	fe = 0
c5:
	if fe < e8 {
		goto c6
	}
	ff = 1
c7:
	cP = ff
	goto E
c2:
	kF = *(*int32)(unsafe.Add(a, uint32(e3)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kF
	O = j + 44
	kG = 8
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kG)
	*(*int32)(unsafe.Add(a, uint32(O))) = 24307284
	cJ = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cJ == 0 {
		goto c8
	}
	bR = Fn26892(m, cJ)
	a = m.M
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	if bR <= 1023 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bR
	e5 = e4 | -32
da:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = cJ
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bR + 1
db:
	kI = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e6 = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	kK = Fn26647(m, O)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	if e6 < 0 {
		goto dc
	}
	e7 = e6 >> 5
dd:
	e8 = e7
	goto c3
c8:
	kH = 2
	*(*uint16)(unsafe.Add(a, uint32(O)+4)) = uint16(kH)
	goto db
c9:
	e5 = e4&31 | bR<<5
	goto da
dc:
	e7 = kJ
	goto dd
c4:
	kM = *(*int32)(unsafe.Add(a, uint32(e9)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kM
	P = j + 44
	kN = 8
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kN)
	*(*int32)(unsafe.Add(a, uint32(P))) = 24307284
	cK = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cK == 0 {
		goto de
	}
	bS = Fn26892(m, cK)
	a = m.M
	fa = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if bS <= 1023 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bS
	fb = fa | -32
dg:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cK
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(fb)
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bS + 1
dh:
	kP = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fc = int32(*(*int16)(unsafe.Add(a, uint32(P)+4)))
	kR = Fn26647(m, P)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	if fc < 0 {
		goto di
	}
	fd = fc >> 5
dj:
	fe = fd
	goto c5
de:
	kO = 2
	*(*uint16)(unsafe.Add(a, uint32(P)+4)) = uint16(kO)
	goto dh
df:
	fb = fa&31 | bS<<5
	goto dg
di:
	fd = kQ
	goto dj
c6:
	ff = -1
	goto c7
cD:
	kT = *(*int32)(unsafe.Add(a, uint32(fg)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = kT
	Q = j + 44
	kU = 8
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kU)
	*(*int32)(unsafe.Add(a, uint32(Q))) = 24307284
	cL = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cL == 0 {
		goto dk
	}
	bT = Fn26892(m, cL)
	a = m.M
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if bT <= 1023 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bT
	fi = fh | -32
dm:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cL
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(fi)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bT + 1
dn:
	kW = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = kW
	kX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fj = int32(*(*int16)(unsafe.Add(a, uint32(Q)+4)))
	kY = Fn26647(m, Q)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	if fj < 0 {
		goto do
	}
	fk = fj >> 5
dp:
	fl = fk
	goto cE
dk:
	kV = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(kV)
	goto dn
dl:
	fi = fh&31 | bT<<5
	goto dm
do:
	fk = kX
	goto dp
cF:
	k0 = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k0
	R = j + 44
	k1 = 8
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k1)
	*(*int32)(unsafe.Add(a, uint32(R))) = 24307284
	cM = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cM == 0 {
		goto dq
	}
	bU = Fn26892(m, cM)
	a = m.M
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(R)+4)))
	if bU <= 1023 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bU
	fo = fn | -32
ds:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = cM
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(fo)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bU + 1
dt:
	k3 = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	fp = int32(*(*int16)(unsafe.Add(a, uint32(R)+4)))
	k5 = Fn26647(m, R)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	if fp < 0 {
		goto du
	}
	fq = fp >> 5
dv:
	fr = fq
	goto cG
dq:
	k2 = 2
	*(*uint16)(unsafe.Add(a, uint32(R)+4)) = uint16(k2)
	goto dt
dr:
	fo = fn&31 | bU<<5
	goto ds
du:
	fq = k4
	goto dv
cH:
	k7 = *(*int32)(unsafe.Add(a, uint32(fs)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = k7
	S = j + 44
	k8 = 8
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(k8)
	*(*int32)(unsafe.Add(a, uint32(S))) = 24307284
	cN = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cN == 0 {
		goto dw
	}
	bV = Fn26892(m, cN)
	a = m.M
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if bV <= 1023 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bV
	fu = ft | -32
dy:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = cN
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(fu)
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bV + 1
dz:
	la = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fv = int32(*(*int16)(unsafe.Add(a, uint32(S)+4)))
	lc = Fn26647(m, S)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	if fv < 0 {
		goto dA
	}
	fw = fv >> 5
dB:
	fx = fw
	goto cI
dw:
	k9 = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(k9)
	goto dz
dx:
	fu = ft&31 | bV<<5
	goto dy
dA:
	fw = lb
	goto dB
cJ:
	le = *(*int32)(unsafe.Add(a, uint32(fy)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = le
	T = j + 44
	lf = 8
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lf)
	*(*int32)(unsafe.Add(a, uint32(T))) = 24307284
	cO = *(*int32)(unsafe.Add(a, uint32(j+108)))
	if cO == 0 {
		goto dC
	}
	bW = Fn26892(m, cO)
	a = m.M
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if bW <= 1023 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bW
	fA = fz | -32
dE:
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = cO
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bW + 1
dF:
	lh = *(*int32)(unsafe.Add(a, uint32(j)+108))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fB = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	lj = Fn26647(m, T)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	if fB < 0 {
		goto dG
	}
	fC = fB >> 5
dH:
	fD = fC
	goto cK
dC:
	lg = 2
	*(*uint16)(unsafe.Add(a, uint32(T)+4)) = uint16(lg)
	goto dF
dD:
	fA = fz&31 | bW<<5
	goto dE
dG:
	fC = li
	goto dH
cL:
	fE = -1
	goto cM
cN:
	bX = Y - 12
	gA = *(*int64)(unsafe.Add(a, uint32(bX)))
	pX = *(*int64)(unsafe.Add(a, uint32(Y)+4))
	*(*int64)(unsafe.Add(a, uint32(bX))) = pX
	*(*int64)(unsafe.Add(a, uint32(eQ))) = gA
	fF = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = ll
	*(*int32)(unsafe.Add(a, uint32(eQ)+8)) = fF
	*(*int64)(unsafe.Add(a, uint32(Y)+4)) = gA
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = fF
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23916620
	fG = 1
	cQ = a6 + fG
	lm = base.B2i32(cQ < D)
	if cQ < D {
		goto dI
	}
	fH = fG
dJ:
	a6 = fH
	bN = lm
	goto D
dI:
	fH = cQ
	goto dJ
cO:
	fK = cR
	goto cP
cu:
	a0 = i
	fN = fM
dK:
	ln = *(*int32)(unsafe.Add(a, uint32(c)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+8))
	m.T0[lo].(func(*base.Module, int32, int32))(m, c, a0)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c)))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	m.T0[lr].(func(*base.Module, int32, int32))(m, c, a0+16)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint32(c)))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	m.T0[lu].(func(*base.Module, int32, int32))(m, c, a0+32)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+8))
	m.T0[lx].(func(*base.Module, int32, int32))(m, c, a0+48)
	a = m.M
	ly = m.ExcPending
	if ly != 0 {
		goto a
	}
	cS = fN + 4
	if D&2147483644 != cS {
		a0 = a0 - -64
		fN = cS
		goto dK
	}
	if fL == 0 {
		goto A
	}
	fO = cS
	goto cv
aY:
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	if fR != 0 {
		goto dL
	}
	fS = ai
dM:
	if fR != 0 {
		goto dN
	}
	fT = 264
dO:
	lE = *(*int32)(unsafe.Add(a, uint32(b+1644+fT)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+20))
	lG = m.T0[lF].(func(*base.Module, int32) int32)(m, fS)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	if lG == 0 {
		goto a0
	}
	goto aZ
dL:
	fS = b + 1644
	goto dM
dN:
	fT = 0
	goto dO
a1:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	if fV != 0 {
		goto dP
	}
	fW = ai
dQ:
	if fV != 0 {
		goto dR
	}
	fX = 264
dS:
	lQ = *(*int32)(unsafe.Add(a, uint32(b+1644+fX)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+36))
	lS = m.T0[lR].(func(*base.Module, int32, int32, int32) int32)(m, fW, -4, l3)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	if lS != 0 {
		goto dT
	}
dU:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4024)))
	if fZ != 0 {
		goto dV
	}
	f0 = ai
dW:
	if fZ != 0 {
		goto dX
	}
	f1 = 264
dY:
	l7 = *(*int32)(unsafe.Add(a, uint32(b+1644+f1)))
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)+36))
	l9 = m.T0[l8].(func(*base.Module, int32, int32, int32) int32)(m, f0, -5, l3)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	if l9 != 0 {
		goto dZ
	}
d0:
	bY = Fn24018(m, b+100, l1, 0)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	f3 = bY + 4
	ml = Fn26655(m, c+580, f3)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bY)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+644)) = mn
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(mo)
	mp = *(*int32)(unsafe.Add(a, uint32(c)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+8))
	m.T0[mq].(func(*base.Module, int32, int32))(m, c, c+576)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = 23917532
	ms = Fn26647(m, f3)
	a = m.M
	mt = m.ExcPending
	if mt != 0 {
		goto a
	}
	bZ = Fn24007(m, b+100, l1, 0)
	a = m.M
	mu = m.ExcPending
	if mu != 0 {
		goto a
	}
	f4 = bZ + 4
	mv = Fn26655(m, c+216, f4)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bZ)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = mx
	my = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+284)) = uint8(my)
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+8))
	m.T0[mA].(func(*base.Module, int32, int32))(m, c, c+212)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 23917532
	mC = Fn26647(m, f4)
	a = m.M
	mD = m.ExcPending
	if mD != 0 {
		goto a
	}
	b0 = Fn24020(m, b+100, l1, 0)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	f5 = b0 + 4
	mF = Fn26655(m, c+656, f5)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto a
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b0)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+720)) = mH
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+72)))
	*(*uint8)(unsafe.Add(a, uint32(c)+724)) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(c)))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+8))
	m.T0[mK].(func(*base.Module, int32, int32))(m, c, c+652)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = 23917532
	mM = Fn26647(m, f5)
	a = m.M
	mN = m.ExcPending
	if mN != 0 {
		goto a
	}
	goto a2
dP:
	fW = b + 1644
	goto dQ
dR:
	fX = 0
	goto dS
dT:
	cU = Fn24012(m, b+100, l1)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	fY = cU + 4
	lV = Fn26655(m, c+436, fY)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	lX = *(*int32)(unsafe.Add(a, uint32(cU)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(c)))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+8))
	m.T0[lZ].(func(*base.Module, int32, int32))(m, c, c+432)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = 23917532
	l5 = Fn26647(m, fY)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	goto dU
dV:
	f0 = b + 1644
	goto dW
dX:
	f1 = 0
	goto dY
dZ:
	cV = Fn24015(m, b+100, l1)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	f2 = cV + 4
	mc = Fn26655(m, c+508, f2)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	me = *(*int32)(unsafe.Add(a, uint32(cV)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(c)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+8))
	m.T0[mg].(func(*base.Module, int32, int32))(m, c, c+504)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = 23917532
	mi = Fn26647(m, f2)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	goto d0
a3:
	Fn26629(m, f7)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto a4
a5:
	Fn26629(m, gb)
	a = m.M
	m7 = m.ExcPending
	if m7 != 0 {
		goto a
	}
	goto a6
a7:
	Fn26629(m, gf)
	a = m.M
	nr = m.ExcPending
	if nr != 0 {
		goto a
	}
	goto a8
a9:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if nO <= 0 {
		goto bf
	}
	goto ba
bb:
	Fn26629(m, gk)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	goto bc
bd:
	Fn26629(m, gm)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto a
	}
	goto be
bg:
	oA = *(*int32)(unsafe.Add(a, uint32(c)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+8))
	m.T0[oB].(func(*base.Module, int32, int32))(m, c, c+4360)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	goto bh
bi:
	oD = *(*int32)(unsafe.Add(a, uint32(c)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+8))
	m.T0[oE].(func(*base.Module, int32, int32))(m, c, c+4364)
	a = m.M
	oF = m.ExcPending
	if oF != 0 {
		goto a
	}
	goto bj
bk:
	cW = b + 100
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if oH != 0 {
		goto d1
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gu = base.B2i32(oI != 0)
d2:
	*(*uint8)(unsafe.Add(a, uint32(cW)+4)) = uint8(gu)
	*(*int32)(unsafe.Add(a, uint32(cW))) = 23918636
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(cW)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = uint8(oJ)
	oK = *(*int32)(unsafe.Add(a, uint32(c)))
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+8))
	m.T0[oL].(func(*base.Module, int32, int32))(m, c, c+4368)
	a = m.M
	oM = m.ExcPending
	if oM != 0 {
		goto a
	}
	goto bl
d1:
	gu = 1
	goto d2
u:
	if b2 != 0 {
		goto d3
	}
	if b1 != 1 {
		goto d4
	}
	Fn23745(m, b+24)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	goto l
d3:
	Fn23746(m, b+24, b2)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	goto l
d4:
	Fn23747(m, b+24, base.F64_convert_i32_s(b1))
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	goto l
bm:
	oU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oU == 0 {
		goto bo
	}
	goto bn
R:
	pc = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	Fn25407(m, pc)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto a
	}
	goto q
	goto q
}
