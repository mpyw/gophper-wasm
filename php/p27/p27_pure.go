//go:build !arm64 && !amd64

package p27

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p26"
	"unsafe"
)

func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, hU, dw, n, hV, bt, b, dx, dy, dz, dA, dB, dC, dD, dE, ae int32
	var af, ag, hW, hX, hY, hZ, h0, ah, V, W, h1, dF, aK, u, h2, h3 int32
	var bu, h4, h5, dG, h6, h7, h8, dH, dI, e, f, i, g, h, j, dJ int32
	var h9, ia, ib, ic, bv, dK, id, dL, dM, au, q, dN, ie, X, ig, ih int32
	var bw, ii, av, ij, ik, E, dO, aL, il, im, bx, dP, dQ, in, io, ip int32
	var iq, ir, is, aM, by, dR, aN, it, iu, ai, iv, iw, ix, iy, iz, aj int32
	var iA, iB, iC, iD, aO, aP, aQ, dS, aR, iE, aS, iF, aT, dT, bz, aU int32
	var dU, dV, iG, G, iH, iI, dW, dX, dY, iJ, dZ, iK, d0, iL, d1, bA int32
	var iM, iN, iO, bB, iP, H, iQ, iR, iS, bC, d2, iT, iU, iV, iW, iX int32
	var d3, iY, iZ, aw, aV, aW, d4, aX, bD, i0, i1, bE, i2, i3, aY, d5 int32
	var bF, d6, bG, d7, i4, i5, aZ, i6, bH, bI, bJ, ax, ak, d8, i7, bK int32
	var d9, i8, ea, eb, ec, ed, ee, bL, ef, i9, ja, jb, jc, jd, eg, bM int32
	var eh, ay, ei, bN, je, jf, jg, ej, ek, el, I, em, J, jh, ji, en int32
	var jj, jk, jl, jm, bO, bP, bQ, bR, jn, jo, jp, jq, jr, js, d, c int32
	var jt, ju, a0, eo, ep, jv, jw, jx, eq, jy, jz, jA, K, az, x, Y int32
	var jB, aA, er, jC, r, es, et, jD, jE, eu, ev, jF, jG, jH, jI, aB int32
	var jJ, jK, jL, jM, a1, jN, bS, jO, ew, ex, bT, ey, jP, ez, jQ, eA int32
	var jR, eB, jS, jT, jU, jV, jW, jX, jY, eC, jZ, eD, eE, eF, j0, eG int32
	var aC, j1, L, j2, a2, bU, bV, bW, j3, bX, j4, j5, a3, bY, j6, j7 int32
	var eH, j8, j9, bZ, a4, a5, ka, b0, y, a6, kb, kc, eI, kd, ke, kf int32
	var kg, kh, ki, b1, eJ, eK, eL, eM, eN, eO, eP, eQ, a7, a8, kj, k int32
	var C, kk, eR, kl, b2, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, b3, kA, kB, kC, kD, kE, v, eS, kF, b4, kG, eT, eU int32
	var kH, eV, kI, kJ, eW, kK, eX, eY, eZ, kL, e0, kM, kN, b5, b6, kO int32
	var kP, b7, kQ, a9, ba, kR, o, b8, e1, kS, b9, kT, e2, al, kU, kV int32
	var kW, bb, e3, kX, kY, kZ, k0, ca, k1, e4, e5, k2, e6, k3, k4, k5 int32
	var e7, e8, k6, e9, k7, k8, k9, bc, fa, cb, cc, am, cd, la, fb, fc int32
	var lb, fd, lc, ld, ce, le, cf, fe, lf, lg, lh, li, lj, lk, ll, lm int32
	var ln, lo, cg, ff, lp, bd, lq, lr, ls, ch, ci, lt, fg, be, fh, lu int32
	var lv, fi, lw, z, N, cj, fj, ck, fk, cl, cm, cn, fl, fm, co, fn int32
	var cp, fo, cq, fp, cr, fq, lx, ly, fr, lz, O, lA, s, fs, lB, lC int32
	var lD, lE, lF, lG, bf, ft, lH, lI, lJ, lK, cs, lL, fu, fv, lM, fw int32
	var lN, lO, fx, bg, lP, fy, lQ, lR, fz, fA, lS, fB, lT, lU, fC, ct int32
	var fD, lV, lW, lX, lY, cu, lZ, l3, bh, fE, cv, fF, fG, an, l4, fH int32
	var l5, bi, l6, l7, fI, l8, l9, ma, fJ, mb, mc, md, fK, me, mf, cw int32
	var fL, cx, fM, mg, fN, mh, mi, fO, fP, mj, bj, cy, mk, ml, P, mm int32
	var mn, mo, cz, mp, mq, fQ, mr, ms, fR, Z, fS, mt, fT, fU, mu, fV int32
	var fW, mv, mw, mx, my, mz, mA, cA, ao, fX, mB, D, fY, mC, mD, fZ int32
	var mE, f0, aa, f1, mF, f2, f3, mG, f4, f5, mH, mI, mJ, mK, cB, mL int32
	var mM, f6, mN, mO, f7, mP, mQ, cC, mR, mS, mT, mU, mV, cD, mW, ab int32
	var mX, t, mY, mZ, m0, m1, m2, m3, m4, cE, m5, f8, f9, m6, ga, m7 int32
	var m8, gb, cF, gc, gd, m9, na, ge, gf, nb, gg, nc, nd, gh, cG, gi int32
	var ne, nf, cH, cI, cJ, gj, ng, ap, nh, gk, gl, ni, nj, cK, nk, cL int32
	var cM, gm, ac, cN, gn, nl, p, cO, nm, nn, aD, gp, cP, no, cQ, cR int32
	var cS, gq, np, nq, gr, gs, gt, gu, gv, aE, gw, nr, ns, nt, nu, cT int32
	var nv, gx, gy, nw, gz, nx, ny, bk, nz, gA, gB, nA, gC, nB, nC, gD int32
	var gE, nD, gF, gG, nE, gH, nF, nG, nH, gI, gJ, nI, gK, nJ, nK, cU int32
	var gL, cV, cW, bl, nL, gM, gN, nM, gO, nN, nO, gP, gQ, nP, cX, gR int32
	var nQ, nR, nS, nT, cY, nU, gS, gT, nV, aq, cZ, c0, gU, nW, gV, nX int32
	var nY, c1, bm, bn, gW, nZ, w, n0, gX, n1, gY, n2, gZ, n3, n4, n5 int32
	var n6, n7, n8, c2, n9, oa, ob, g0, oc, g1, c3, g2, od, Q, oe, l int32
	var of, og, oh, c4, oi, aF, c5, bo, g3, oj, ok, ol, om, c6, on, g4 int32
	var g5, oo, g6, op, oq, bp, or, g7, g8, os, g9, ot, ou, ov, ha, hb int32
	var ow, hc, ox, oy, hd, he, A, hf, hg, c7, oz, oA, oB, oC, c8, hh int32
	var oD, B, oE, hi, oF, hj, oG, hk, oH, hl, oI, oJ, hm, hn, oK, ho int32
	var oL, oM, oN, oO, c9, da, hp, hq, db, hr, oP, oQ, hs, oR, oS, oT int32
	var ht, hu, ar, dc, F, dd, oU, oV, oW, oX, oY, de, df, oZ, o0, o1 int32
	var o2, hv, o3, o4, o5, hw, aG, hx, o6, o7, o8, aH, o9, pa, pb, pc int32
	var hy, pd, pe, pf, dg, R, pg, dh, di, bq, dj, ph, pi, dk, pj, pk int32
	var dl, pl, pm, hz, pn, po, dm, hA, ad, aI, pp, pq, pr, hB, hC, hD int32
	var hE, ps, pt, pu, pv, pw, dn, px, py, hF, pz, pA, pB, pC, pD, pE int32
	var pF, pG, pH, do, S, pI, pJ, pK, pL, aJ, hG, pM, br, bs, hH, as int32
	var pN, hI, pO, pP, pQ, dp, pR, pS, hJ, pT, pU, pV, pW, dq, dr, pX int32
	var pY, pZ, p0, p1, hK, p2, p3, ds, p4, p5, hL, p6, dt, p7, p8, hM int32
	var p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, qk, T, ql, qm, hN int32
	var hO, du, hP, hQ, qn, dv, qo, qp, qq, qr, qs, qt, qu, at int32
	var hR, qv int64
	var hS, hT float64
	U = 0
	hU = m.G0
	dw = hU - 2288
	m.G0 = dw
	n = l0
	hV = l1
	bt = l2
	b = dw
	dx = U
	dy = -1
	dz = U
	dA = U
	dB = U
	dC = U
	dD = U
	dE = U
	ae = l0 + 4112
	af = l0 + 3088
	ag = l0 + 12
	hW = l0 + 2064
	hX = l0 + 6200
	hY = l0 + 6204
	hZ = l0 + 1040
	h0 = l0 + 16
Y:
	if dy != 1 {
		goto Z
	}
	e = dz
	f = dA
	i = dB
	g = dC
	h = dD
	j = dE
	dJ = dx
aa:
	if dJ != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	ib = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22320(m, ib, hV, 1396, 1397)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bv != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	id = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dL != 0 {
		goto ae
	}
af:
	dM = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if dM != 0 {
		goto ag
	}
ah:
	by = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	if 4 <= uint32(by-1) {
		goto ai
	}
	dR = by
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	aN = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aN != 0 {
		goto ak
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	iu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	hS = float64(0.0254)
	hT = float64(0.5)
	iw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	ix = 1
	if iu == 0 {
		goto y
	}
	if ai == 0 {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(ai)+160)) = uint8(ix)
	*(*int32)(unsafe.Add(a, uint32(ai)+156)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(iw), hS), hT))
	*(*int32)(unsafe.Add(a, uint32(ai)+152)) = base.I32_trunc_sat_f64_u(base.F64_add(base.F64_div(base.F64_convert_i32_u(iv), hS), hT))
	iy = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iy | 128
y:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if iz == 0 {
		goto al
	}
	iI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	dW = base.B2i32(iI != 0)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if iJ != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	d0 = 0
	Fn22302(m, dY, dX, f, e, 8, 2, dW, d0, d0)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	H = i
z:
	iQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if iQ != 0 {
		goto an
	}
ao:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if aw <= 0 {
		goto A
	}
	aV = 0
	if aw != 1 {
		goto ap
	}
	d6 = aV
	bG = aV
aq:
	d7 = d6 << 2
	i4 = *(*int32)(unsafe.Add(a, uint32(g+d7)))
	if i4 != 0 {
		aZ = bG
		goto B
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(n+6200+d7)))
	aZ = bG + base.B2i32(i5 != 0)
B:
	if aZ == 0 {
		goto A
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if i6 == 0 {
		goto ar
	}
as:
	bH = b + 1232
	bI = hX
	bJ = g
	ax = H - 1
	ak = 0
	d8 = aw
at:
	i7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if i7 == 0 {
		goto au
	}
	ed = ax
	ee = ak
av:
	bL = 4
	ef = d8 - 1
	if ef != 0 {
		bH = bH + bL
		bI = bI + bL
		bJ = bJ + bL
		ax = ed
		ak = ee
		d8 = ef
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22306(m, i9, ja, b+976, aZ, 0)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if jc != 0 {
		goto j
	}
A:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jd != 0 {
		goto aw
	}
	if H <= 0 {
		goto k
	}
	el = 0
	if H != 1 {
		goto ax
	}
	bP = el
ay:
	bQ = b + 192 + bP*3
	bR = bP << 2
	jn = *(*int32)(unsafe.Add(a, uint32(h0+bR)))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(jn)
	jo = *(*int32)(unsafe.Add(a, uint32(bR+hZ)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+1)) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, uint32(n+2064+bR)))
	*(*uint8)(unsafe.Add(a, uint32(bQ)+2)) = uint8(jp)
k:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	jq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22304(m, jq, jr, b+192, H)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	d = *(*int32)(unsafe.Add(a, uint32(b)+184))
	c = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if c == 0 {
		goto s
	}
	if d == 0 {
		goto s
	}
	if c == 0 {
		goto l
	}
	if d == 0 {
		goto l
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if jt&4 != 0 {
		goto l
	}
	ju = m.G0
	a0 = ju - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 18
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 727905341920923785
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+445)))
	ep = 8
	Fn22317(m, c, eo+(a0+ep), ep-eo)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+445)))
	if uint32(jw) <= 2 {
		goto az
	}
aA:
	eq = 16
	m.G0 = a0 + eq
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if jy&eq == 0 {
		goto C
	}
	jz = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if jz == 0 {
		goto C
	}
	Fn22234(m, c, 8700838)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = 0
C:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+26)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+27)))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	jC = m.G0
	r = jC - 16
	m.G0 = r
	switch Y {
	case 0:
		goto aB
	default:
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 6:
		goto aF
	}
	Fn22232(m, c, 8932377)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.G0 = b + 2288
	return at
c:
	goto aG
aH:
	at = T
	goto c
a:
	qm = int32(m.ExcTag)
	qv = int64(m.ExcVals[0])
	m.ExcPending = 0
	if qm == 0 {
		goto aI
	}
	m.ExcPending = 1
aJ:
	return 0
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	V = *(*int32)(unsafe.Add(a, uint32(n)+8))
	W = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h1
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dF
	aK = 1
	if W == dF {
		at = aK
		goto c
	}
	if V == 0 {
		at = aK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = W
	u = Fn22214(m, b+12)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	if u != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	if u == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = W
	dG = Fn22215(m, u)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dG
	if dG == 0 {
		goto aN
	}
	dH = b + 12
	dI = b + 8
	if dI == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	e = V
	f = W
	i = ah
	g = af
	h = ag
	j = ae
	dJ = 0
	goto aa
aK:
	*(*int64)(unsafe.Add(a, uint32(u)+292)) = -4294959104
	*(*int64)(unsafe.Add(a, uint32(u)+308)) = 4294967304
	hR = 64424509448
	*(*int64)(unsafe.Add(a, uint32(u)+300)) = hR
	*(*int64)(unsafe.Add(a, uint32(u)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(u)+316)) = -1
	*(*int64)(unsafe.Add(a, uint32(u)+320)) = hR
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+220))
	*(*int32)(unsafe.Add(a, uint32(u)+220)) = h3 | 2097152
	bu = 0
	Fn22320(m, u, bu, bu, bu)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = W
	Fn2108(m, 9307094, 0)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	at = aK
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = W
	Fn2108(m, 9307044, 0)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = W
	Fn22324(m, b+188, 0)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	at = aK
	goto c
aO:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9316615, 0)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn22324(m, b+188, b+184)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	at = 1
	goto c
ac:
	dK = 2147483647
	*(*int32)(unsafe.Add(a, uint32(bv)+784)) = dK
	*(*int32)(unsafe.Add(a, uint32(bv)+780)) = dK
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(dL)+296)) = id
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	au = dM << 3 & 248
	q = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if q != 0 {
		goto aP
	}
aQ:
	goto ah
aP:
	dN = 8
	switch au & 255 {
	case 0:
		X = dN
		goto d
	case 1:
		goto aR
	case 2:
		goto aS
	case 3:
		goto aT
	case 4:
		goto aU
	case 5, 6, 7:
		goto aV
	default:
	}
	X = au
d:
	*(*uint8)(unsafe.Add(a, uint32(q)+438)) = uint8(X)
	ig = *(*int32)(unsafe.Add(a, uint32(q)+396))
	if ig == 0 {
		aM = au
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(q)+364))
	if ih == 1 {
		goto aW
	}
	bw = au
aX:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+360))
	if ii == 1 {
		goto aY
	}
	av = bw
aZ:
	if av&224 == 0 {
		E = av
		goto D
	}
	ij = *(*int32)(unsafe.Add(a, uint32(q)+392))
	if ij != 0 {
		E = av
		goto D
	}
	Fn22240(m, q, 8450394)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	E = av & -225
D:
	dO = *(*int32)(unsafe.Add(a, uint32(q)+360))
	aL = 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(q)+441)))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(q)+444)))
	bx = il * im
	if 8 <= uint32(bx) {
		goto a0
	}
	dP = int32(uint32(dO*bx+7) >> 3)
a1:
	dQ = dP + 1
	in = *(*int32)(unsafe.Add(a, uint32(q)+400))
	if in == 0 {
		goto a2
	}
a3:
	if uint32(int32(uint32(E)>>4)&aL+int32(uint32(E)>>5)&aL+int32(uint32(E)>>6)&aL+int32(uint32(E)>>7)&aL) < 2 {
		aM = E
		goto t
	}
	iq = *(*int32)(unsafe.Add(a, uint32(q)+404))
	if iq != 0 {
		aM = E
		goto t
	}
	ir = Fn22249(m, q, dQ)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+404)) = ir
	aM = E
t:
	*(*uint8)(unsafe.Add(a, uint32(q)+438)) = uint8(aM)
	goto aQ
aU:
	X = 128
	goto d
aT:
	X = 64
	goto d
aS:
	X = 32
	goto d
aR:
	X = 16
	goto d
aV:
	Fn22241(m, q, 9213517)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	X = dN
	goto d
aW:
	bw = au & -225
	goto aX
aY:
	av = bw & -209
	goto aZ
a0:
	dP = dO * int32(uint32(bx)>>3)
	goto a1
a2:
	io = Fn22249(m, q, dQ)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+400)) = io
	goto a3
ai:
	if by != 0 {
		dR = 0
		goto aj
	}
	goto x
ak:
	*(*int32)(unsafe.Add(a, uint32(aN)+312)) = dR
	it = *(*int32)(unsafe.Add(a, uint32(aN)+220))
	*(*int32)(unsafe.Add(a, uint32(aN)+220)) = it | 1
	goto x
b:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn22324(m, b+188, b+184)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto a
	}
	goto aH
u:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	iM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	bB = 0
	Fn22302(m, iM, iN, f, e, bA, 3, base.B2i32(iO != bB), bB, bB)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	H = G
	goto z
a4:
	if uint32(G) < 17 {
		goto a5
	}
	d1 = 8
a6:
	bA = d1
	goto u
al:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	iA = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if iA < aj {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = -1
E:
	base.MemoryFill(m, b+1232, int32(255), int32(1024))
	if 0 < aj {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9321200, 0)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	T = 1
	goto b
a7:
	iB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if iB < 0 {
		goto E
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	iD = *(*int32)(unsafe.Add(a, uint32(g+iC<<2)))
	if iD == 0 {
		goto E
	}
	goto a8
bb:
	if G < aj {
		goto bc
	}
bd:
	if G < 3 {
		bA = 1
		goto u
	}
	if 5 <= uint32(G) {
		goto a4
	}
	bA = 2
	goto u
a9:
	aO = 0
	if aj != 1 {
		goto be
	}
	aU = aO
	dU = aO
bf:
	dV = dU << 2
	iG = *(*int32)(unsafe.Add(a, uint32(g+dV)))
	if iG != 0 {
		G = aU
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+1232+dV))) = aU
	G = aU + 1
F:
	if G != 0 {
		goto bb
	}
	goto ba
be:
	aP = aO
	aQ = b + 1232
	dS = aO
	aR = g
bg:
	iE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if iE == 0 {
		goto bh
	}
	aS = aP
bi:
	iF = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	if iF == 0 {
		goto bj
	}
	aT = aS
bk:
	dT = 8
	bz = dS + 2
	if aj&2147483646 != bz {
		aP = aT
		aQ = aQ + dT
		dS = bz
		aR = aR + dT
		goto bg
	}
	if aj&1 == 0 {
		G = aT
		goto F
	}
	aU = aT
	dU = bz
	goto bf
bh:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP
	aS = aP + 1
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(aQ+4))) = aS
	aT = aS + 1
	goto bk
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	goto bd
am:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	dZ = 0
	Fn22302(m, dY, dX, f, e, 8, 6, dW, dZ, dZ)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	H = i
	goto z
a5:
	d1 = 4
	goto a6
an:
	iR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	if iR != 0 {
		goto j
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if iS < 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	d2 = 255
	iT = bC & d2
	*(*uint16)(unsafe.Add(a, uint32(b)+972)) = uint16(iT)
	iU = int32(uint32(bC&65280) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(b)+970)) = uint16(iU)
	iV = int32(uint32(bC)>>16) & d2
	*(*uint16)(unsafe.Add(a, uint32(b)+968)) = uint16(iV)
	iW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	iX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	d3 = 0
	Fn22306(m, iW, iX, d3, d3, b+966)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if iZ != 0 {
		goto j
	}
	goto ao
ap:
	aW = hY
	d4 = aV
	aX = g
	bD = aV
bl:
	i0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if i0 == 0 {
		goto bm
	}
	bE = bD
bn:
	i2 = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if i2 == 0 {
		goto bo
	}
	aY = bE
bp:
	d5 = 8
	bF = d4 + 2
	if aw&2147483646 != bF {
		aW = aW + d5
		d4 = bF
		aX = aX + d5
		bD = aY
		goto bl
	}
	if aw&1 == 0 {
		aZ = aY
		goto B
	}
	d6 = bF
	bG = aY
	goto aq
bm:
	i1 = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	bE = bD + base.B2i32(i1 != 0)
	goto bn
bo:
	i3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = bE + base.B2i32(i3 != 0)
	goto bp
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	goto as
au:
	bK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bK != 0 {
		goto bq
	}
	ea = ax
	eb = ax - 1
	ec = ak
br:
	*(*int32)(unsafe.Add(a, uint32(bH))) = ea
	ed = eb
	ee = ec
	goto av
bq:
	d9 = 1
	i8 = bK<<(uint(d9)%32) + int32(uint32(bK)>>6) ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b+976+ak))) = uint8(i8)
	ea = ak
	eb = ax
	ec = ak + d9
	goto br
aw:
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if eg <= 0 {
		goto k
	}
	bM = b + 1232
	eh = eg
	ay = hW
bs:
	ei = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 0 <= ei {
		goto bt
	}
bu:
	ej = 4
	ek = eh - 1
	if ek != 0 {
		bM = bM + ej
		eh = ek
		ay = ay + ej
		goto bs
	}
	goto k
bt:
	bN = b + 192 + ei*3
	je = *(*int32)(unsafe.Add(a, uint32(ay-2048)))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(ay-1024)))
	*(*uint8)(unsafe.Add(a, uint32(bN)+1)) = uint8(jf)
	jg = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*uint8)(unsafe.Add(a, uint32(bN)+2)) = uint8(jg)
	goto bu
ax:
	I = n
	em = el
	J = b + 192
bv:
	jh = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(jh)
	ji = *(*int32)(unsafe.Add(a, uint32(I+1040)))
	*(*uint8)(unsafe.Add(a, uint32(J+1))) = uint8(ji)
	en = 2
	jj = *(*int32)(unsafe.Add(a, uint32(I+2064)))
	*(*uint8)(unsafe.Add(a, uint32(J+en))) = uint8(jj)
	jk = *(*int32)(unsafe.Add(a, uint32(I+20)))
	*(*uint8)(unsafe.Add(a, uint32(J+3))) = uint8(jk)
	jl = *(*int32)(unsafe.Add(a, uint32(I+1044)))
	*(*uint8)(unsafe.Add(a, uint32(J+4))) = uint8(jl)
	jm = *(*int32)(unsafe.Add(a, uint32(I+2068)))
	*(*uint8)(unsafe.Add(a, uint32(J+5))) = uint8(jm)
	bO = em + en
	if H&2147483646 != bO {
		I = I + 8
		em = bO
		J = J + 6
		goto bv
	}
	if H&1 == 0 {
		goto k
	}
	bP = bO
	goto ay
s:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aH == 0 {
		goto G
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+440)))
	if 7 < uint32(o9) {
		goto G
	}
	pa = 8
	*(*uint8)(unsafe.Add(a, uint32(aH)+441)) = uint8(pa)
	pb = *(*int32)(unsafe.Add(a, uint32(aH)+224))
	*(*int32)(unsafe.Add(a, uint32(aH)+224)) = pb | 4
G:
	pc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	if pc != 0 {
		goto bw
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if pF != 0 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	qa = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qb = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn22323(m, qa, qb)
	a = m.M
	qc = m.ExcPending
	if qc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	qd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qe = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22322(m, qd, qe)
	a = m.M
	qf = m.ExcPending
	if qf != 0 {
		goto a
	}
H:
	T = 0
	goto b
l:
	fr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fr&8 != 0 {
		goto by
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if lY == 3 {
		goto bz
	}
	cu = fr
bA:
	if cu&16 != 0 {
		goto bB
	}
	cA = cu
bC:
	if cA&32 != 0 {
		goto bD
	}
	cC = cA
bE:
	if cC&65536 != 0 {
		goto bF
	}
	cD = cC
bG:
	if cD&64 != 0 {
		goto bH
	}
	cH = cD
bI:
	if cH&256 != 0 {
		goto bJ
	}
	cK = cH
bK:
	if cK&1024 != 0 {
		goto bL
	}
	cY = cK
bM:
	if cY&16384 != 0 {
		goto bN
	}
	c1 = cY
bO:
	if c1&128 != 0 {
		goto bP
	}
	c2 = c1
bQ:
	if c2&512 != 0 {
		goto bR
	}
	g0 = c2
bS:
	if g0&8192 == 0 {
		goto v
	}
	oc = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if oc <= 0 {
		goto v
	}
	g1 = 0
	c3 = g1
	g2 = g1
bT:
	od = *(*int32)(unsafe.Add(a, uint32(d)+212))
	Q = od + c3
	oe = m.G0
	l = oe - 112
	m.G0 = l
	of = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	og = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(Q)))
	c4 = Fn22308(m, c, oh, l+16)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto a
	}
	if c4 != 0 {
		goto bU
	}
	Fn22232(m, c, 8877715)
	a = m.M
	oQ = m.ExcPending
	if oQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	jx = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = jx | 4096
	goto aA
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+443)) = uint8(aB)
	if jB != 0 {
		goto bV
	}
bW:
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if jK&4 == 0 {
		goto I
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+217)))
	if jL&16 != 0 {
		goto I
	}
	if aA == 0 {
		a1 = aA
		goto J
	}
	if base.B2i32(Y&-5 != 2)|base.B2i32(aA != 64) != 0 {
		goto K
	}
	a1 = aA
J:
	if 2 <= uint32(er) {
		goto bX
	}
	bS = er
bY:
	*(*uint8)(unsafe.Add(a, uint32(c)+439)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(c)+440)) = uint8(x)
	jO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+776)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint32(c)+748)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(c)+436)) = uint8(bS)
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = K
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+443)))
	ex = ew * x
	*(*uint8)(unsafe.Add(a, uint32(c)+442)) = uint8(ex)
	*(*uint8)(unsafe.Add(a, uint32(c)+444)) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint32(c)+441)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = K
	bT = ex & 255
	if 8 <= uint32(bT) {
		goto bZ
	}
	ey = int32(uint32(bT*K+7) >> 3)
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = ey
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(bS)
	*(*uint8)(unsafe.Add(a, uint32(r)+14)) = uint8(a1)
	jP = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(jP)
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(r)+11)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(K)
	ez = 8
	jQ = int32(uint32(K) >> (uint(ez) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(jQ)
	eA = 16
	jR = int32(uint32(K) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(jR)
	eB = 24
	jS = int32(uint32(K) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+3)) = uint8(jS)
	*(*uint8)(unsafe.Add(a, uint32(r)+10)) = uint8(az)
	jT = int32(uint32(az) >> (uint(ez) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+9)) = uint8(jT)
	jU = int32(uint32(az) >> (uint(eA) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(jU)
	jV = int32(uint32(az) >> (uint(eB) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(jV)
	Fn22325(m, c, 1229472850, r+3, 13)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+438)))
	if jX == 0 {
		goto b1
	}
b2:
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = eF
	m.G0 = r + 16
	Fn22321(m, c, d, eF)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eG&2 != 0 {
		goto b3
	}
	bZ = eG
b4:
	if bZ&262144 != 0 {
		goto b5
	}
	b1 = bZ
b6:
	if b1&524288 != 0 {
		goto b7
	}
	b3 = b1
b8:
	if b3&131072 != 0 {
		goto b9
	}
	b7 = b3
ca:
	if b7&4096 != 0 {
		goto cb
	}
	cg = b7
cc:
	if cg&2048 != 0 {
		goto cd
	}
	ch = cg
ce:
	if ch&1 != 0 {
		goto cf
	}
	fi = ch
cg:
	if fi&4 != 0 {
		goto ch
	}
ci:
	ly = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = ly | 1024
	goto l
aF:
	switch x - 8 {
	case 0, 8:
		aB = 4
		goto f
	default:
	}
	Fn22232(m, c, 8850441)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	switch x - 8 {
	case 0, 8:
		aB = 2
		goto f
	default:
	}
	Fn22232(m, c, 8850335)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	eu = 1
	if x&15 != 0 {
		goto cj
	}
	ev = 0
ck:
	if ev != 0 {
		aB = eu
		goto f
	}
	Fn22232(m, c, 8850298)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	switch x - 8 {
	case 0, 8:
		aB = 3
		goto f
	default:
	}
	Fn22232(m, c, 8850409)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	es = 1
	if x&31 != 0 {
		goto cl
	}
	et = 0
cm:
	if et != 0 {
		aB = es
		goto f
	}
	Fn22232(m, c, 8850227)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	et = base.B2i32(base.I32_popcnt(x) == es)
	goto cm
cj:
	ev = base.B2i32(base.I32_popcnt(x) == eu)
	goto ck
bV:
	Fn22234(m, c, 8932477)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	goto bW
L:
	a1 = 0
	goto J
K:
	Fn22234(m, c, 8932412)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto L
I:
	if aA == 0 {
		goto L
	}
	goto K
bX:
	Fn22234(m, c, 8932512)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	bS = 1
	goto bY
bZ:
	ey = int32(uint32(bT)>>3) * K
	goto b0
b1:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	if jY != 3 {
		goto cn
	}
	eE = 8
co:
	*(*uint8)(unsafe.Add(a, uint32(c)+438)) = uint8(eE)
	goto b2
cn:
	eC = 8
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if uint32(jZ) < uint32(eC) {
		goto cp
	}
	eD = -8
cq:
	eE = eD
	goto co
cp:
	eD = eC
	goto cq
b3:
	aC = d + 108
	j1 = m.G0
	L = j1 - 16
	m.G0 = L
	if Y&2 != 0 {
		goto cr
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+3)))
	if bX != 0 {
		goto cs
	}
ct:
	Fn22234(m, c, 8932280)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
w:
	m.G0 = L + 16
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = j9
	goto b4
M:
	if Y&4 != 0 {
		goto cu
	}
	eH = a3
cv:
	Fn22325(m, c, 1933723988, L+12, eH)
	a = m.M
	j8 = m.ExcPending
	if j8 != 0 {
		goto a
	}
	goto w
cr:
	if Y != 3 {
		goto cw
	}
	a2 = 8
cx:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bU == 0 {
		goto g
	}
	if uint32(a2) < uint32(bU) {
		goto g
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if bV == 0 {
		goto g
	}
	if uint32(a2) < uint32(bV) {
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+2)))
	if bW == 0 {
		goto g
	}
	if uint32(bW) <= uint32(a2) {
		goto cy
	}
g:
	Fn22234(m, c, 8932280)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	goto w
cw:
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	a2 = j2
	goto cx
cy:
	*(*uint8)(unsafe.Add(a, uint32(L)+14)) = uint8(bW)
	*(*uint8)(unsafe.Add(a, uint32(L)+13)) = uint8(bV)
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(bU)
	a3 = 3
	goto M
cz:
	*(*uint8)(unsafe.Add(a, uint32(L)+12)) = uint8(bX)
	a3 = 1
	goto M
cs:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	if uint32(bX) <= uint32(j4) {
		goto cz
	}
	goto ct
cu:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+4)))
	if bY != 0 {
		goto cA
	}
cB:
	Fn22234(m, c, 8932280)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	goto w
cC:
	*(*uint8)(unsafe.Add(a, uint32(L+12+a3))) = uint8(bY)
	eH = a3 + 1
	goto cv
cA:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+441)))
	if uint32(bY) <= uint32(j6) {
		goto cC
	}
	goto cB
b5:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ka = m.G0
	b0 = 16
	y = ka - b0
	m.G0 = y
	*(*uint8)(unsafe.Add(a, uint32(y)+15)) = uint8(a5)
	a6 = 8
	kb = int32(uint32(a5) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+14)) = uint8(kb)
	kc = int32(uint32(a5) >> (uint(b0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+13)) = uint8(kc)
	eI = 24
	kd = int32(uint32(a5) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+12)) = uint8(kd)
	*(*uint8)(unsafe.Add(a, uint32(y)+11)) = uint8(a4)
	ke = int32(uint32(a4) >> (uint(a6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+10)) = uint8(ke)
	kf = int32(uint32(a4) >> (uint(b0) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+9)) = uint8(kf)
	kg = int32(uint32(a4) >> (uint(eI) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(kg)
	Fn22325(m, c, 1665944649, y+a6, a6)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	m.G0 = y + 16
	ki = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b1 = ki
	goto b6
b7:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+64)))
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+66)))
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+68)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+70)))
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+72)))
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+74)))
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+76)))
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+78)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kj = m.G0
	k = kj - 32
	m.G0 = k
	*(*uint8)(unsafe.Add(a, uint32(k)+23)) = uint8(a8)
	C = 8
	kk = int32(uint32(a8) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+22)) = uint8(kk)
	eR = 16
	kl = int32(uint32(a8) >> (uint(eR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+21)) = uint8(kl)
	b2 = 24
	km = int32(uint32(a8) >> (uint(b2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+20)) = uint8(km)
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(a7)
	kn = int32(uint32(a7) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(kn)
	ko = int32(uint32(a7) >> (uint(eR) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ko)
	kp = int32(uint32(a7) >> (uint(b2) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(kp)
	*(*uint8)(unsafe.Add(a, uint32(k)+15)) = uint8(eQ)
	kq = int32(uint32(eQ) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+14)) = uint8(kq)
	*(*uint8)(unsafe.Add(a, uint32(k)+13)) = uint8(eP)
	kr = int32(uint32(eP) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(kr)
	*(*uint8)(unsafe.Add(a, uint32(k)+11)) = uint8(eO)
	ks = int32(uint32(eO) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+10)) = uint8(ks)
	*(*uint8)(unsafe.Add(a, uint32(k)+9)) = uint8(eN)
	kt = int32(uint32(eN) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(kt)
	*(*uint8)(unsafe.Add(a, uint32(k)+7)) = uint8(eM)
	ku = int32(uint32(eM) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+6)) = uint8(ku)
	*(*uint8)(unsafe.Add(a, uint32(k)+5)) = uint8(eL)
	kv = int32(uint32(eL) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(kv)
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(eK)
	kw = int32(uint32(eK) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(kw)
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(eJ)
	kx = int32(uint32(eJ) >> (uint(C) % 32))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(kx)
	Fn22325(m, c, 1833190230, k, b2)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	m.G0 = k + 32
	kz = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b3 = kz
	goto b8
b9:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+41)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+42)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	kE = m.G0
	v = kE - 16
	m.G0 = v
	if c != 0 {
		goto cD
	}
cE:
	m.G0 = v + 16
	kP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = kP
	goto ca
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 5783547036091547648
	eS = 8
	Fn22317(m, c, v+eS, eS)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1665745744
	b4 = 0
	kG = Fn13342(m, b4, b4, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = kG
	eT = *(*int32)(unsafe.Add(a, uint32(c)+220))
	eU = 768
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if kH&32 != 0 {
		goto cF
	}
	eV = base.B2i32(eT&2048 == 0)
cG:
	if eV == 0 {
		goto cH
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+416))
	kJ = Fn13342(m, kI, v+12, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = kJ
cH:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(kD)
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(kA)
	eW = 4
	Fn22317(m, c, v+eW, eW)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	eX = 4
	eY = *(*int32)(unsafe.Add(a, uint32(c)+220))
	eZ = 768
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if kL&32 != 0 {
		goto cI
	}
	e0 = base.B2i32(eY&2048 == 0)
cJ:
	if e0 == 0 {
		goto cK
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+416))
	kN = Fn13342(m, kM, v+eX, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = kN
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	b6 = 8
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = int32(uint32((b5^base.I32_rotr(b5, int32(16)))&-16711936)>>(uint(b6)%32)) ^ base.I32_rotr(b5, b6)
	Fn22317(m, c, v+b6, 4)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	goto cE
cF:
	eV = base.B2i32(eT&eU != eU)
	goto cG
cI:
	e0 = base.B2i32(eY&eZ != eZ)
	goto cJ
cb:
	kQ = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+52))
	kR = m.G0
	o = kR - 1136
	m.G0 = o
	if a9 != 0 {
		goto cL
	}
	Fn22232(m, c, 8721901)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cg = lo
	goto cc
cN:
	Fn22232(m, c, 8999310)
	a = m.M
	ln = m.ExcPending
	if ln != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	ll = *(*int32)(unsafe.Add(a, uint32(c)+256))
	Fn22232(m, c, ll)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	Fn22232(m, c, 8877737)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	Fn22232(m, c, 9249050)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	Fn22232(m, c, 9067390)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	Fn22232(m, c, 8448666)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	if uint32(ba) <= 131 {
		goto cS
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	e1 = 8
	if int32(uint32((b8^base.I32_rotr(b8, int32(16)))&-16711936)>>(uint(e1)%32))^base.I32_rotr(b8, e1) != ba {
		goto cR
	}
	if ba&3 != 0 {
		goto cT
	}
cU:
	b9 = Fn22308(m, c, kQ, o+1040)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	if b9 == 0 {
		goto cP
	}
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b9+1041))) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e2
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = a9
	al = b9 + 2
	kU = Fn22329(m, c, 1766015824, o+4, al)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	if kU != 0 {
		goto cO
	}
	if c == 0 {
		goto m
	}
	kW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = 1346585449
	bb = al + kW
	*(*uint8)(unsafe.Add(a, uint32(o)+1131)) = uint8(bb)
	e3 = 8
	kX = int32(uint32(bb) >> (uint(e3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(o)+1130)) = uint8(kX)
	kY = int32(uint32(bb) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(o)+1129)) = uint8(kY)
	kZ = int32(uint32(bb) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(o)+1128)) = uint8(kZ)
	Fn22317(m, c, o+1128, e3)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1766015824
	ca = 0
	k1 = Fn13342(m, ca, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = k1
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	e5 = 768
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if k2&32 != 0 {
		goto cV
	}
	e6 = base.B2i32(e4&2048 == 0)
cW:
	if e6 == 0 {
		goto cX
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	k4 = Fn13342(m, k3, o+1132, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = k4
cX:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	if al == 0 {
		goto m
	}
	Fn22317(m, c, o+1040, al)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	if al == 0 {
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	e8 = 768
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if k6&32 != 0 {
		goto cY
	}
	e9 = base.B2i32(e7&2048 == 0)
cZ:
	if e9 == 0 {
		goto m
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	k8 = Fn13342(m, k7, o+1040, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = k8
m:
	k9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bc = k9
	fa = c + 288
	cb = 1024
	cc = o + 16
c0:
	if uint32(cb) < uint32(bc) {
		goto c1
	}
	am = bc
c2:
	cd = *(*int32)(unsafe.Add(a, uint32(fa)))
	if c == 0 {
		goto n
	}
	if am == 0 {
		goto n
	}
	Fn22317(m, c, cc, am)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	if am == 0 {
		goto n
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+220))
	fc = 768
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if lb&32 != 0 {
		goto c3
	}
	fd = base.B2i32(fb&2048 == 0)
c4:
	if fd == 0 {
		goto n
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c)+416))
	ld = Fn13342(m, lc, cc, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = ld
n:
	ce = bc - am
	if ce == 0 {
		goto N
	}
	if cd == 0 {
		goto N
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+292))
	bc = ce
	fa = cd
	cb = le
	cc = cd + 4
	goto c0
cT:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if 4 <= uint32(kS) {
		goto cQ
	}
	goto cU
cV:
	e6 = base.B2i32(e4&e5 != e5)
	goto cW
cY:
	e9 = base.B2i32(e7&e8 != e8)
	goto cZ
c5:
	if ce != 0 {
		goto cN
	}
	if c != 0 {
		goto c6
	}
c7:
	m.G0 = o + 1136
	goto cM
c1:
	am = cb
	goto c2
c3:
	fd = base.B2i32(fb&fc != fc)
	goto c4
N:
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	cf = *(*int32)(unsafe.Add(a, uint32(c)+416))
	fe = 8
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = int32(uint32((cf^base.I32_rotr(cf, int32(16)))&-16711936)>>(uint(fe)%32)) ^ base.I32_rotr(cf, fe)
	Fn22317(m, c, o+1128, 4)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	goto c7
cd:
	ff = *(*int32)(unsafe.Add(a, uint32(d)+272))
	lp = m.G0
	bd = lp - 16
	m.G0 = bd
	if 4 <= ff {
		goto c8
	}
c9:
	*(*uint8)(unsafe.Add(a, uint32(bd)+15)) = uint8(ff)
	Fn22325(m, c, 1934772034, bd+15, 1)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	m.G0 = bd + 16
	ls = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = ls
	goto ce
c8:
	Fn22234(m, c, 8931689)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	goto c9
cf:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+268))
	lt = m.G0
	fg = 16
	be = lt - fg
	m.G0 = be
	fh = 8
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = int32(uint32((ci^base.I32_rotr(ci, fg))&-16711936)>>(uint(fh)%32)) ^ base.I32_rotr(ci, fh)
	Fn22325(m, c, 1732332865, be+12, 4)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
	m.G0 = be + 16
	lv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fi = lv
	goto cg
ch:
	lw = m.G0
	z = lw - 32
	m.G0 = z
	N = d + 236
	cj = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fj = 8
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(uint32((cj^base.I32_rotr(cj, int32(16)))&-16711936)>>(uint(fj)%32)) ^ base.I32_rotr(cj, fj)
	ck = *(*int32)(unsafe.Add(a, uint32(N)+28))
	fk = 8
	*(*int32)(unsafe.Add(a, uint32(z|4))) = int32(uint32((ck^base.I32_rotr(ck, int32(16)))&-16711936)>>(uint(fk)%32)) ^ base.I32_rotr(ck, fk)
	cl = 8
	cm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(z|cl))) = int32(uint32((cm^base.I32_rotr(cm, int32(16)))&-16711936)>>(uint(cl)%32)) ^ base.I32_rotr(cm, cl)
	cn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	fl = 8
	*(*int32)(unsafe.Add(a, uint32(z|12))) = int32(uint32((cn^base.I32_rotr(cn, int32(16)))&-16711936)>>(uint(fl)%32)) ^ base.I32_rotr(cn, fl)
	fm = 16
	co = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fn = 8
	*(*int32)(unsafe.Add(a, uint32(z+fm))) = int32(uint32((co^base.I32_rotr(co, fm))&-16711936)>>(uint(fn)%32)) ^ base.I32_rotr(co, fn)
	cp = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fo = 8
	*(*int32)(unsafe.Add(a, uint32(z+20))) = int32(uint32((cp^base.I32_rotr(cp, int32(16)))&-16711936)>>(uint(fo)%32)) ^ base.I32_rotr(cp, fo)
	cq = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fp = 8
	*(*int32)(unsafe.Add(a, uint32(z+24))) = int32(uint32((cq^base.I32_rotr(cq, int32(16)))&-16711936)>>(uint(fp)%32)) ^ base.I32_rotr(cq, fp)
	cr = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fq = 8
	*(*int32)(unsafe.Add(a, uint32(z+28))) = int32(uint32((cr^base.I32_rotr(cr, int32(16)))&-16711936)>>(uint(fq)%32)) ^ base.I32_rotr(cr, fq)
	Fn22325(m, c, 1665684045, z, 32)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	m.G0 = z + 32
	goto ci
bz:
	Fn22232(m, c, 8551650)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	lz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	lA = m.G0
	s = lA - 16
	m.G0 = s
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+439)))
	if fs == 3 {
		goto da
	}
	if uint32(O) <= 256 {
		goto db
	}
dc:
	Fn22234(m, c, 8787278)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
O:
	m.G0 = s + 16
	lX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cu = lX
	goto bA
P:
	*(*uint16)(unsafe.Add(a, uint32(c)+424)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 1163152464
	bf = O * 3
	*(*uint8)(unsafe.Add(a, uint32(s)+7)) = uint8(bf)
	ft = 8
	lH = int32(uint32(bf) >> (uint(ft) % 32))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(lH)
	lI = int32(uint32(bf) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(s)+5)) = uint8(lI)
	lJ = int32(uint32(bf) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(lJ)
	Fn22317(m, c, s+4, ft)
	a = m.M
	lK = m.ExcPending
	if lK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1347179589
	cs = 0
	lL = Fn13342(m, cs, cs, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = lL
	fu = *(*int32)(unsafe.Add(a, uint32(c)+220))
	fv = 768
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if lM&32 != 0 {
		goto dd
	}
	fw = base.B2i32(fu&2048 == 0)
de:
	if fw == 0 {
		goto df
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+416))
	lO = Fn13342(m, lN, s+8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = lO
df:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	if O != 0 {
		goto dg
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	ct = *(*int32)(unsafe.Add(a, uint32(c)+416))
	fD = 8
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = int32(uint32((ct^base.I32_rotr(ct, int32(16)))&-16711936)>>(uint(fD)%32)) ^ base.I32_rotr(ct, fD)
	Fn22317(m, c, s+12, 4)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = lW | 2
	goto O
da:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if lB&1|O != 0 {
		goto di
	}
dj:
	Fn22232(m, c, 8787278)
	a = m.M
	lD = m.ExcPending
	if lD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
di:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if uint32(O) <= uint32(int32(1)<<(uint(lC)%32)) {
		goto P
	}
	goto dj
dk:
	if fs&2 != 0 {
		goto P
	}
	Fn22234(m, c, 9095442)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto O
db:
	lE = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if lE&1|O != 0 {
		goto dk
	}
	goto dc
dd:
	fw = base.B2i32(fu&fv != fv)
	goto de
dg:
	fx = O
	bg = lz
dl:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(lP)
	fy = 1
	lQ = int32(*(*uint16)(unsafe.Add(a, uint32(bg+fy))))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(lQ)
	Fn22317(m, c, s+fy, 3)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(c)+220))
	fA = 768
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if lS&32 != 0 {
		goto dm
	}
	fB = base.B2i32(fz&2048 == 0)
dn:
	if fB == 0 {
		goto do
	}
	lT = *(*int32)(unsafe.Add(a, uint32(c)+416))
	lU = Fn13342(m, lT, s+1, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = lU
do:
	fC = fx - 1
	if fC != 0 {
		fx = fC
		bg = bg + 3
		goto dl
	}
	goto dh
dm:
	fB = base.B2i32(fz&fA != fA)
	goto dn
bB:
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+226)))
	if lZ&8 == 0 {
		goto o
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if l3 != 3 {
		goto o
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if bh == 0 {
		goto o
	}
	fE = 256
	if uint32(fE) <= uint32(bh) {
		goto dp
	}
	cv = bh
dq:
	fF = cv & 3
	fG = 0
	if 4 <= uint32(bh) {
		goto dr
	}
	fL = fG
ds:
	cx = fL
	fM = fF
dt:
	mg = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fN = mg + cx
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	mi = mh ^ -1
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(mi)
	fO = 1
	fP = fM - fO
	if fP != 0 {
		cx = cx + fO
		fM = fP
		goto dt
	}
o:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+116))
	bj = d + 120
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	ml = m.G0
	P = ml - 16
	m.G0 = P
	switch mk {
	case 0:
		goto du
	default:
	case 2:
		goto dv
	case 3:
		goto dw
	}
	Fn22240(m, c, 8714891)
	a = m.M
	mz = m.ExcPending
	if mz != 0 {
		goto a
	}
e:
	m.G0 = P + 16
	mA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cA = mA
	goto bC
dp:
	cv = fE
	goto dq
dr:
	an = fG
dx:
	l4 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fH = l4 + an
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	bi = -1
	l6 = l5 ^ bi
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(l6)
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fI = l7 + an + 1
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(fI))))
	l9 = l8 ^ bi
	*(*uint8)(unsafe.Add(a, uint32(fI))) = uint8(l9)
	ma = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fJ = ma + an + 2
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	mc = mb ^ bi
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(mc)
	md = *(*int32)(unsafe.Add(a, uint32(d)+116))
	fK = md + an + 3
	me = int32(*(*uint8)(unsafe.Add(a, uint32(fK))))
	mf = me ^ bi
	*(*uint8)(unsafe.Add(a, uint32(fK))) = uint8(mf)
	cw = an + 4
	if cv&508 != cw {
		an = cw
		goto dx
	}
	if fF == 0 {
		goto o
	}
	fL = cw
	goto ds
dv:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+2)))
	Z = 8
	fS = int32(uint32(fR) >> (uint(Z) % 32))
	mt = fR<<(uint(Z)%32) | fS
	*(*uint16)(unsafe.Add(a, uint32(P)+10)) = uint16(mt)
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	fU = int32(uint32(fT) >> (uint(Z) % 32))
	mu = fT<<(uint(Z)%32) | fU
	*(*uint16)(unsafe.Add(a, uint32(P)+12)) = uint16(mu)
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+6)))
	fW = int32(uint32(fV) >> (uint(Z) % 32))
	mv = fV<<(uint(Z)%32) | fW
	*(*uint16)(unsafe.Add(a, uint32(P)+14)) = uint16(mv)
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if mw != Z {
		goto Q
	}
	if fU|fS|fW == 0 {
		goto Q
	}
	Fn22240(m, c, 9165967)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	goto e
du:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+8)))
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if int32(1)<<(uint(mp)%32) <= cz {
		goto dy
	}
	fQ = 8
	mr = cz<<(uint(fQ)%32) | int32(uint32(cz)>>(uint(fQ)%32))
	*(*uint16)(unsafe.Add(a, uint32(P)+10)) = uint16(mr)
	Fn22325(m, c, 1951551059, P+10, 2)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	goto e
dw:
	if cy != 0 {
		goto dz
	}
dA:
	Fn22240(m, c, 8931784)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	goto e
dB:
	Fn22325(m, c, 1951551059, mj, cy)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	goto e
dz:
	mm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if uint32(cy) <= uint32(mm) {
		goto dB
	}
	goto dA
dy:
	Fn22240(m, c, 8734914)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	goto e
Q:
	Fn22325(m, c, 1951551059, P+10, 6)
	a = m.M
	my = m.ExcPending
	if my != 0 {
		goto a
	}
	goto e
bD:
	ao = d + 130
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	mB = m.G0
	D = mB - 16
	m.G0 = D
	if fX == 3 {
		goto dC
	}
	if fX&2 != 0 {
		goto dD
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+8)))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if int32(1)<<(uint(mL)%32) <= cB {
		goto dE
	}
	f6 = 8
	mN = cB<<(uint(f6)%32) | int32(uint32(cB)>>(uint(f6)%32))
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(mN)
	Fn22325(m, c, 1649100612, D+10, 2)
	a = m.M
	mO = m.ExcPending
	if mO != 0 {
		goto a
	}
h:
	m.G0 = D + 16
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = mQ
	goto bE
R:
	*(*uint8)(unsafe.Add(a, uint32(D)+10)) = uint8(f7)
	Fn22325(m, c, 1649100612, D+10, 1)
	a = m.M
	mP = m.ExcPending
	if mP != 0 {
		goto a
	}
	goto h
dC:
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if fY != 0 {
		goto dF
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+744)))
	if mC&1 != 0 {
		mD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
		f7 = mD
		goto R
	}
dF:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if uint32(fZ) < uint32(fY) {
		f7 = fZ
		goto R
	}
	Fn22234(m, c, 8418659)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto a
	}
	goto h
dD:
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+2)))
	aa = 8
	f1 = int32(uint32(f0) >> (uint(aa) % 32))
	mF = f0<<(uint(aa)%32) | f1
	*(*uint16)(unsafe.Add(a, uint32(D)+10)) = uint16(mF)
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	f3 = int32(uint32(f2) >> (uint(aa) % 32))
	mG = f2<<(uint(aa)%32) | f3
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(mG)
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+6)))
	f5 = int32(uint32(f4) >> (uint(aa) % 32))
	mH = f4<<(uint(aa)%32) | f5
	*(*uint16)(unsafe.Add(a, uint32(D)+14)) = uint16(mH)
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if mI != aa {
		goto S
	}
	if f1|f3|f5 == 0 {
		goto S
	}
	Fn22234(m, c, 9166031)
	a = m.M
	mJ = m.ExcPending
	if mJ != 0 {
		goto a
	}
	goto h
S:
	Fn22325(m, c, 1649100612, D+10, 6)
	a = m.M
	mK = m.ExcPending
	if mK != 0 {
		goto a
	}
	goto h
dE:
	Fn22234(m, c, 8734978)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	goto h
bF:
	mR = *(*int32)(unsafe.Add(a, uint32(d)+168))
	mS = *(*int32)(unsafe.Add(a, uint32(d)+164))
	Fn22330(m, c, mR, mS)
	a = m.M
	mT = m.ExcPending
	if mT != 0 {
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = mU | 16384
	mV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cD = mV
	goto bG
bH:
	mW = *(*int32)(unsafe.Add(a, uint32(d)+172))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	mX = m.G0
	t = mX - 16
	m.G0 = t
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+424)))
	if mY < ab {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 1414744424
	m0 = ab << 1
	*(*uint8)(unsafe.Add(a, uint32(t)+7)) = uint8(m0)
	m1 = int32(uint32(ab) >> 7)
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(m1)
	m2 = int32(uint32(ab) >> 15)
	*(*uint8)(unsafe.Add(a, uint32(t)+5)) = uint8(m2)
	m3 = int32(uint32(ab) >> 23)
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(m3)
	Fn22317(m, c, t+4, 8)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1749635924
	cE = 0
	m5 = Fn13342(m, cE, cE, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = m5
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	f9 = 768
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if m6&32 != 0 {
		goto dH
	}
	ga = base.B2i32(f8&2048 == 0)
dI:
	if ga == 0 {
		goto dJ
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(c)+416))
	m8 = Fn13342(m, m7, t+8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = m8
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	if 0 < ab {
		goto dK
	}
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	cG = *(*int32)(unsafe.Add(a, uint32(c)+416))
	gi = 8
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = int32(uint32((cG^base.I32_rotr(cG, int32(16)))&-16711936)>>(uint(gi)%32)) ^ base.I32_rotr(cG, gi)
	Fn22317(m, c, t+12, 4)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto a
	}
dM:
	m.G0 = t + 16
	nf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = nf
	goto bI
dG:
	Fn22234(m, c, 8932016)
	a = m.M
	mZ = m.ExcPending
	if mZ != 0 {
		goto a
	}
	goto dM
dH:
	ga = base.B2i32(f8&f9 != f9)
	goto dI
dK:
	gb = ab
	cF = mW
dN:
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	gd = 8
	m9 = gc<<(uint(gd)%32) | int32(uint32(gc)>>(uint(gd)%32))
	*(*uint16)(unsafe.Add(a, uint32(t)+1)) = uint16(m9)
	Fn22317(m, c, t+1, 2)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto a
	}
	ge = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gf = 768
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nb&32 != 0 {
		goto dO
	}
	gg = base.B2i32(ge&2048 == 0)
dP:
	if gg == 0 {
		goto dQ
	}
	nc = *(*int32)(unsafe.Add(a, uint32(c)+416))
	nd = Fn13342(m, nc, t+1, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nd
dQ:
	gh = gb - 1
	if gh != 0 {
		gb = gh
		cF = cF + 2
		goto dN
	}
	goto dL
dO:
	gg = base.B2i32(ge&gf != gf)
	goto dP
bJ:
	cI = *(*int32)(unsafe.Add(a, uint32(d)+140))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+144))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+148)))
	ng = m.G0
	ap = ng - 16
	m.G0 = ap
	if 2 <= uint32(gj) {
		goto dR
	}
dS:
	gk = 8
	*(*int32)(unsafe.Add(a, uint32(ap+7))) = int32(uint32((cI^base.I32_rotr(cI, int32(16)))&-16711936)>>(uint(gk)%32)) ^ base.I32_rotr(cI, gk)
	gl = 8
	*(*int32)(unsafe.Add(a, uint32(ap+11))) = int32(uint32((cJ^base.I32_rotr(cJ, int32(16)))&-16711936)>>(uint(gl)%32)) ^ base.I32_rotr(cJ, gl)
	*(*uint8)(unsafe.Add(a, uint32(ap)+15)) = uint8(gj)
	Fn22325(m, c, 1866876531, ap+7, 9)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto a
	}
	m.G0 = ap + 16
	nj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = nj
	goto bK
dR:
	Fn22234(m, c, 8721683)
	a = m.M
	nh = m.ExcPending
	if nh != 0 {
		goto a
	}
	goto dS
bL:
	nk = *(*int32)(unsafe.Add(a, uint32(d)+176))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+180))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+184))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+196)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+197)))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+188))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+192))
	nl = m.G0
	p = nl - 96
	m.G0 = p
	if uint32(gm) < 4 {
		goto dT
	}
	Fn22232(m, c, 8721927)
	a = m.M
	nR = m.ExcPending
	if nR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	nT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cY = nT
	goto bM
dV:
	Fn22232(m, c, 8877759)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	cO = Fn22308(m, c, nk, p)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto a
	}
	if cO == 0 {
		goto dV
	}
	nn = Fn28022(m, cN)
	a = m.M
	aD = nn + base.B2i32(ac != 0)
	gp = cO + aD + 11
	cP = Fn22249(m, c, ac<<2)
	a = m.M
	no = m.ExcPending
	if no != 0 {
		goto a
	}
	if 0 < ac {
		goto dW
	}
	aE = gp
dX:
	if c == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(p)+86)) = 1279345520
	*(*uint8)(unsafe.Add(a, uint32(p)+85)) = uint8(aE)
	gw = 8
	nr = int32(uint32(aE) >> (uint(gw) % 32))
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(nr)
	ns = int32(uint32(aE) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(p)+83)) = uint8(ns)
	nt = int32(uint32(aE) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(p)+82)) = uint8(nt)
	Fn22317(m, c, p+82, gw)
	a = m.M
	nu = m.ExcPending
	if nu != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1883455820
	cT = 0
	nv = Fn13342(m, cT, cT, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nv
	gx = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gy = 768
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nw&32 != 0 {
		goto dY
	}
	gz = base.B2i32(gx&2048 == 0)
dZ:
	if gz == 0 {
		goto d0
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+416))
	ny = Fn13342(m, nx, p+86, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = ny
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	bk = cO + 1
	if bk == 0 {
		goto p
	}
	Fn22317(m, c, p, bk)
	a = m.M
	nz = m.ExcPending
	if nz != 0 {
		goto a
	}
	if bk == 0 {
		goto p
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gB = 768
	nA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nA&32 != 0 {
		goto d1
	}
	gC = base.B2i32(gA&2048 == 0)
d2:
	if gC == 0 {
		goto p
	}
	nB = *(*int32)(unsafe.Add(a, uint32(c)+416))
	nC = Fn13342(m, nB, p, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nC
p:
	gD = 8
	*(*int32)(unsafe.Add(a, uint32(p+82))) = int32(uint32((cL^base.I32_rotr(cL, int32(16)))&-16711936)>>(uint(gD)%32)) ^ base.I32_rotr(cL, gD)
	gE = 8
	*(*int32)(unsafe.Add(a, uint32(p+86))) = int32(uint32((cM^base.I32_rotr(cM, int32(16)))&-16711936)>>(uint(gE)%32)) ^ base.I32_rotr(cM, gE)
	*(*uint8)(unsafe.Add(a, uint32(p)+91)) = uint8(ac)
	*(*uint8)(unsafe.Add(a, uint32(p)+90)) = uint8(gm)
	if c == 0 {
		goto q
	}
	Fn22317(m, c, p+82, 10)
	a = m.M
	nD = m.ExcPending
	if nD != 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gG = 768
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nE&32 != 0 {
		goto d3
	}
	gH = base.B2i32(gF&2048 == 0)
d4:
	if gH == 0 {
		goto d5
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+416))
	nG = Fn13342(m, nF, p+82, 10)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nG
d5:
	if aD == 0 {
		goto q
	}
	Fn22317(m, c, cN, aD)
	a = m.M
	nH = m.ExcPending
	if nH != 0 {
		goto a
	}
	if aD == 0 {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gJ = 768
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nI&32 != 0 {
		goto d6
	}
	gK = base.B2i32(gI&2048 == 0)
d7:
	if gK == 0 {
		goto q
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+416))
	nK = Fn13342(m, nJ, cN, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nK
q:
	if 0 < ac {
		goto d8
	}
d9:
	Fn22247(m, c, cP)
	a = m.M
	nP = m.ExcPending
	if nP != 0 {
		goto a
	}
	if c != 0 {
		goto ea
	}
eb:
	m.G0 = p + 96
	goto dU
dW:
	cQ = gn
	cR = cP
	cS = ac
	gq = gp
ec:
	np = *(*int32)(unsafe.Add(a, uint32(cQ)))
	nq = Fn28022(m, np)
	a = m.M
	gr = 1
	gs = nq + base.B2i32(cS != gr)
	*(*int32)(unsafe.Add(a, uint32(cR))) = gs
	gt = 4
	gu = gq + gs
	gv = cS - gr
	if gv != 0 {
		cQ = cQ + gt
		cR = cR + gt
		cS = gv
		gq = gu
		goto ec
	}
	aE = gu
	goto dX
dY:
	gz = base.B2i32(gx&gy != gy)
	goto dZ
d1:
	gC = base.B2i32(gA&gB != gB)
	goto d2
d3:
	gH = base.B2i32(gF&gG != gG)
	goto d4
d6:
	gK = base.B2i32(gI&gJ != gJ)
	goto d7
d8:
	cU = cP
	gL = ac
	cV = gn
ed:
	if c == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	if cW == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(cU)))
	if bl == 0 {
		goto i
	}
	Fn22317(m, c, cW, bl)
	a = m.M
	nL = m.ExcPending
	if nL != 0 {
		goto a
	}
	if bl == 0 {
		goto i
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+220))
	gN = 768
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if nM&32 != 0 {
		goto ee
	}
	gO = base.B2i32(gM&2048 == 0)
ef:
	if gO == 0 {
		goto i
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+416))
	nO = Fn13342(m, nN, cW, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = nO
i:
	gP = 4
	gQ = gL - 1
	if gQ != 0 {
		cU = cU + gP
		gL = gQ
		cV = cV + gP
		goto ed
	}
	goto d9
ee:
	gO = base.B2i32(gM&gN != gN)
	goto ef
ea:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	cX = *(*int32)(unsafe.Add(a, uint32(c)+416))
	gR = 8
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = int32(uint32((cX^base.I32_rotr(cX, int32(16)))&-16711936)>>(uint(gR)%32)) ^ base.I32_rotr(cX, gR)
	Fn22317(m, c, p+92, 4)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto a
	}
	goto eb
bN:
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+220)))
	gS = *(*int32)(unsafe.Add(a, uint32(d)+224))
	gT = *(*int32)(unsafe.Add(a, uint32(d)+228))
	nV = m.G0
	aq = nV + -64
	m.G0 = aq
	cZ = Fn28022(m, gS)
	a = m.M
	c0 = Fn28022(m, gT)
	a = m.M
	gU = cZ + c0 + 2
	if 65 <= uint32(gU) {
		goto eg
	}
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(nU)
	gV = cZ + 1
	if gV != 0 {
		goto eh
	}
ei:
	if c0 != 0 {
		goto ej
	}
ek:
	Fn22325(m, c, 1933787468, aq, gU)
	a = m.M
	nX = m.ExcPending
	if nX != 0 {
		goto a
	}
el:
	m.G0 = aq - -64
	nY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c1 = nY
	goto bO
eg:
	Fn22234(m, c, 9237247)
	a = m.M
	nW = m.ExcPending
	if nW != 0 {
		goto a
	}
	goto el
eh:
	base.MemoryCopy(m, aq|1, gS, gV)
	goto ei
ej:
	base.MemoryCopy(m, aq+cZ+2, gT, c0)
	goto ek
bP:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+152))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+156))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+160)))
	nZ = m.G0
	w = nZ - 16
	m.G0 = w
	if 2 <= uint32(gW) {
		goto em
	}
en:
	*(*uint8)(unsafe.Add(a, uint32(w)+15)) = uint8(gW)
	*(*uint8)(unsafe.Add(a, uint32(w)+14)) = uint8(bn)
	gX = 8
	n1 = int32(uint32(bn) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+13)) = uint8(n1)
	gY = 16
	n2 = int32(uint32(bn) >> (uint(gY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(n2)
	gZ = 24
	n3 = int32(uint32(bn) >> (uint(gZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+11)) = uint8(n3)
	*(*uint8)(unsafe.Add(a, uint32(w)+10)) = uint8(bm)
	n4 = int32(uint32(bm) >> (uint(gX) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+9)) = uint8(n4)
	n5 = int32(uint32(bm) >> (uint(gY) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(n5)
	n6 = int32(uint32(bm) >> (uint(gZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(n6)
	Fn22325(m, c, 1883789683, w+7, 9)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto a
	}
	m.G0 = w + 16
	n8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = n8
	goto bQ
em:
	Fn22234(m, c, 8721645)
	a = m.M
	n0 = m.ExcPending
	if n0 != 0 {
		goto a
	}
	goto en
v:
	oS = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if 0 < oS {
		goto eo
	}
ep:
	Fn22321(m, c, d, 2)
	a = m.M
	o7 = m.ExcPending
	if o7 != 0 {
		goto a
	}
	goto s
bR:
	Fn22334(m, c, d+100)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = oa | 512
	ob = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g0 = ob
	goto bS
eq:
	hs = g2 + 1
	oR = *(*int32)(unsafe.Add(a, uint32(d)+216))
	if hs < oR {
		c3 = c3 + 16
		g2 = hs
		goto bT
	}
	goto v
bU:
	if of == 8 {
		goto er
	}
	aF = 10
es:
	c5 = Q + 4
	if c != 0 {
		goto et
	}
eu:
	hd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if 0 < hd {
		goto ev
	}
ew:
	if c != 0 {
		goto ex
	}
ey:
	m.G0 = l + 112
	goto eq
er:
	aF = 6
	goto es
et:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(l)+10)) = 1414287475
	bo = c4 + aF*og + 2
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(bo)
	g3 = 8
	oj = int32(uint32(bo) >> (uint(g3) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(oj)
	ok = int32(uint32(bo) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(ok)
	ol = int32(uint32(bo) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(ol)
	Fn22317(m, c, l+6, g3)
	a = m.M
	om = m.ExcPending
	if om != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 1934642260
	c6 = 0
	on = Fn13342(m, c6, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = on
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	g5 = 768
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if oo&32 != 0 {
		goto ez
	}
	g6 = base.B2i32(g4&2048 == 0)
eA:
	if g6 == 0 {
		goto eB
	}
	op = *(*int32)(unsafe.Add(a, uint32(c)+416))
	oq = Fn13342(m, op, l+10, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = oq
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 66
	bp = c4 + 1
	if bp != 0 {
		goto eC
	}
eD:
	Fn22317(m, c, c5, 1)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+220))
	hb = 768
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if ow&32 != 0 {
		goto eE
	}
	hc = base.B2i32(ha&2048 == 0)
eF:
	if hc == 0 {
		goto eG
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+416))
	oy = Fn13342(m, ox, c5, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = oy
eG:
	goto eu
ez:
	g6 = base.B2i32(g4&g5 != g5)
	goto eA
eC:
	Fn22317(m, c, l+16, bp)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	if bp == 0 {
		goto T
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	g8 = 768
	os = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if os&32 != 0 {
		goto eH
	}
	g9 = base.B2i32(g7&2048 == 0)
eI:
	if g9 == 0 {
		goto T
	}
	ot = *(*int32)(unsafe.Add(a, uint32(c)+416))
	ou = Fn13342(m, ot, l+16, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = ou
T:
	goto eD
eH:
	g9 = base.B2i32(g7&g8 != g8)
	goto eI
eE:
	hc = base.B2i32(ha&hb != hb)
	goto eF
ev:
	he = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = he
	hf = hd
	hg = he
eJ:
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if oz == 8 {
		goto eK
	}
	B = 8
	oE = c7<<(uint(B)%32) | int32(uint32(c7&65280)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(oE)
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(A+2))))
	oF = hi<<(uint(B)%32) | int32(uint32(hi)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(oF)
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	oG = hj<<(uint(B)%32) | int32(uint32(hj)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(oG)
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(A+6))))
	oH = hk<<(uint(B)%32) | int32(uint32(hk)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(oH)
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(A+B))))
	oI = hl<<(uint(B)%32) | int32(uint32(hl)>>(uint(B)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+14)) = uint16(oI)
eL:
	if c != 0 {
		goto eM
	}
	c9 = hf
	da = hg
eN:
	hp = 10
	hq = A + hp
	if uint32(hq) < uint32(da+c9*hp) {
		A = hq
		hf = c9
		hg = da
		goto eJ
	}
	goto ew
eK:
	*(*uint8)(unsafe.Add(a, uint32(l)+6)) = uint8(c7)
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(oA)
	oB = int32(*(*uint8)(unsafe.Add(a, uint32(A+4))))
	*(*uint8)(unsafe.Add(a, uint32(l)+8)) = uint8(oB)
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(A+6))))
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(oC)
	c8 = 8
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(A+c8))))
	oD = hh<<(uint(c8)%32) | int32(uint32(hh)>>(uint(c8)%32))
	*(*uint16)(unsafe.Add(a, uint32(l)+10)) = uint16(oD)
	goto eL
eM:
	Fn22317(m, c, l+6, aF)
	a = m.M
	oJ = m.ExcPending
	if oJ != 0 {
		goto a
	}
	if aF == 0 {
		goto U
	}
	hm = *(*int32)(unsafe.Add(a, uint32(c)+220))
	hn = 768
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+391)))
	if oK&32 != 0 {
		goto eO
	}
	ho = base.B2i32(hm&2048 == 0)
eP:
	if ho == 0 {
		goto U
	}
	oL = *(*int32)(unsafe.Add(a, uint32(c)+416))
	oM = Fn13342(m, oL, l+6, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = oM
U:
	oN = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	oO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	c9 = oO
	da = oN
	goto eN
eO:
	ho = base.B2i32(hm&hn != hn)
	goto eP
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+832)) = 130
	db = *(*int32)(unsafe.Add(a, uint32(c)+416))
	hr = 8
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = int32(uint32((db^base.I32_rotr(db, int32(16)))&-16711936)>>(uint(hr)%32)) ^ base.I32_rotr(db, hr)
	Fn22317(m, c, l+108, 4)
	a = m.M
	oP = m.ExcPending
	if oP != 0 {
		goto a
	}
	goto ey
eo:
	oT = *(*int32)(unsafe.Add(a, uint32(d)+96))
	ht = 0
	hu = ht
	ar = ht
	dc = oT
eQ:
	F = ar + dc
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 0 < dd {
		goto eR
	}
	switch dd + 1 {
	case 0:
		goto eS
	case 1:
		goto eT
	default:
		aG = dc
	}
r:
	hx = hu + 1
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if hx < o6 {
		hu = hx
		ar = ar + 28
		dc = aG
		goto eQ
	}
	goto ep
eR:
	oU = *(*int32)(unsafe.Add(a, uint32(F+4)))
	oV = *(*int32)(unsafe.Add(a, uint32(F+20)))
	oW = *(*int32)(unsafe.Add(a, uint32(F+24)))
	oX = *(*int32)(unsafe.Add(a, uint32(F+8)))
	Fn22333(m, c, dd, oU, oV, oW, oX)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)+96))
	df = de + ar
	oZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if oZ != -1 {
		*(*int32)(unsafe.Add(a, uint32(df))) = -2
		aG = de
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = -3
	aG = de
	goto r
eS:
	o3 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	o4 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	Fn22331(m, c, o3, o4)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(hw+ar))) = -3
	aG = hw
	goto r
eT:
	o0 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	o1 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	Fn22332(m, c, o0, o1)
	a = m.M
	o2 = m.ExcPending
	if o2 != 0 {
		goto a
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(hv+ar))) = -2
	aG = hv
	goto r
V:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn9443(m, S)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	qi = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qj = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22322(m, qi, qj)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	goto H
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9307837, 0)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	T = dg
	goto b
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	hy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	pd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	pe = Fn2089(m, 4, e)
	a = m.M
	pf = m.ExcPending
	if pf != 0 {
		goto a
	}
	dg = 1
	if pe != 0 {
		T = dg
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	R = Fn9503(m, e, 4)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto a
	}
	if R == 0 {
		goto eU
	}
	if 0 < e {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22323(m, pz, R)
	a = m.M
	pA = m.ExcPending
	if pA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22322(m, pB, pC)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto a
	}
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn9443(m, R)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	goto H
eV:
	if hy != 0 {
		goto eX
	}
	dh = 3
eY:
	di = pd
	bq = 0
	dj = R
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	ph = Fn2089(m, f, dh)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto a
	}
	if ph == 0 {
		goto e0
	}
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9307292, 0)
	a = m.M
	pk = m.ExcPending
	if pk != 0 {
		goto a
	}
	if bq != 0 {
		goto e2
	}
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn9443(m, R)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto a
	}
	T = dg
	goto b
eX:
	dh = 4
	goto eY
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	ps = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22323(m, ps, R)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn22322(m, pu, pv)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	dn = 0
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	px = *(*int32)(unsafe.Add(a, uint32(R+dn<<2)))
	Fn9443(m, px)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	hF = dn + 1
	if hF != e {
		dn = hF
		goto e5
	}
	goto eW
e6:
	if 0 < f {
		goto e7
	}
e8:
	hD = 4
	hE = bq + 1
	if hE != e {
		di = di + hD
		bq = hE
		dj = dj + hD
		goto eZ
	}
	goto e4
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	dk = Fn9502(m, dh*f)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	if dk != 0 {
		goto e6
	}
	goto e1
e2:
	dl = 0
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pl = *(*int32)(unsafe.Add(a, uint32(R+dl<<2)))
	Fn9443(m, pl)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	hz = dl + 1
	if hz != bq {
		dl = hz
		goto e9
	}
	goto e3
e7:
	po = *(*int32)(unsafe.Add(a, uint32(di)))
	dm = po
	hA = f
	ad = dk
fa:
	aI = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*uint8)(unsafe.Add(a, uint32(ad)+2)) = uint8(aI)
	pp = int32(uint32(aI) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ad)+1)) = uint8(pp)
	pq = int32(uint32(aI) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(pq)
	if hy != 0 {
		goto fb
	}
	hB = ad + 3
fc:
	hC = hA - 1
	if hC != 0 {
		dm = dm + 4
		hA = hC
		ad = hB
		goto fa
	}
	goto e8
fb:
	pr = int32(uint32(aI)>>23)&254 | int32(uint32(aI)>>30)&1 ^ -1
	*(*uint8)(unsafe.Add(a, uint32(ad)+3)) = uint8(pr)
	hB = ad + 4
	goto fc
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pG = Fn2089(m, 4, e)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	do = 1
	if pG != 0 {
		T = do
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	S = Fn9502(m, e<<2)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto a
	}
	if S != 0 {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9307837, 0)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	T = do
	goto b
fe:
	aJ = 0
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	hG = Fn9502(m, f)
	a = m.M
	pM = m.ExcPending
	if pM != 0 {
		goto a
	}
	br = aJ << 2
	bs = S + br
	*(*int32)(unsafe.Add(a, uint32(bs))) = hG
	if hG == 0 {
		goto fg
	}
	if f <= 0 {
		goto W
	}
	hH = 0
	if f != 1 {
		goto fh
	}
	dr = hH
fi:
	pX = *(*int32)(unsafe.Add(a, uint32(bs)))
	pY = *(*int32)(unsafe.Add(a, uint32(n)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY+br)))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(pZ+dr))))
	p1 = *(*int32)(unsafe.Add(a, uint32(b+1232+p0<<2)))
	*(*uint8)(unsafe.Add(a, uint32(pX+dr))) = uint8(p1)
W:
	hK = aJ + 1
	if hK != e {
		aJ = hK
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22323(m, p2, S)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	ds = 0
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	p4 = *(*int32)(unsafe.Add(a, uint32(S+ds<<2)))
	Fn9443(m, p4)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	hL = ds + 1
	if e != hL {
		ds = hL
		goto fj
	}
	goto V
fd:
	if 0 < e {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn22323(m, pJ, S)
	a = m.M
	pK = m.ExcPending
	if pK != 0 {
		goto a
	}
	goto V
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn2108(m, 9307292, 0)
	a = m.M
	p6 = m.ExcPending
	if p6 != 0 {
		goto a
	}
	if aJ != 0 {
		goto fk
	}
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	Fn9443(m, S)
	a = m.M
	p9 = m.ExcPending
	if p9 != 0 {
		goto a
	}
	T = do
	goto b
fh:
	as = hH
fm:
	pN = *(*int32)(unsafe.Add(a, uint32(bs)))
	hI = b + 1232
	pO = *(*int32)(unsafe.Add(a, uint32(n)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO+br)))
	pQ = int32(*(*uint8)(unsafe.Add(a, uint32(pP+as))))
	dp = 2
	pR = *(*int32)(unsafe.Add(a, uint32(hI+pQ<<(uint(dp)%32))))
	*(*uint8)(unsafe.Add(a, uint32(pN+as))) = uint8(pR)
	pS = *(*int32)(unsafe.Add(a, uint32(bs)))
	hJ = 1
	pT = *(*int32)(unsafe.Add(a, uint32(n)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT+br)))
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(pU+as+hJ))))
	pW = *(*int32)(unsafe.Add(a, uint32(hI+pV<<(uint(dp)%32))))
	*(*uint8)(unsafe.Add(a, uint32(pS+as+hJ))) = uint8(pW)
	dq = as + dp
	if f&2147483646 != dq {
		as = dq
		goto fm
	}
	if f&1 == 0 {
		goto W
	}
	dr = dq
	goto fi
fk:
	dt = 0
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2268)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2276)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2280)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = f
	p7 = *(*int32)(unsafe.Add(a, uint32(S+dt<<2)))
	Fn9443(m, p7)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto a
	}
	hM = dt + 1
	if hM != aJ {
		dt = hM
		goto fn
	}
	goto fl
aI:
	hN = int32(qv)
	m.G0 = b
	hO = *(*int32)(unsafe.Add(a, uint32(hN+4)))
	du = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = b + 8
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hQ == 0 {
		goto X
	}
	if hP == 0 {
		goto X
	}
	qn = *(*int32)(unsafe.Add(a, uint32(du)))
	if qn == hP {
		goto fo
	}
	dv = 0
fp:
	if dv != 0 {
		goto fq
	}
	Fn12165(m, du, hO)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
fo:
	dv = hQ
	goto fp
fq:
	qo = *(*int32)(unsafe.Add(a, uint32(b)+2284))
	qp = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+2276))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+2272))
	qs = *(*int32)(unsafe.Add(a, uint32(b)+2268))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+2264))
	dx = hO
	dy = dv
	dz = qp
	dA = qo
	dB = qr
	dC = qs
	dD = qq
	dE = qt
	goto Y
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, sM, b, sN, iG, ak, sO, sP, iH, sQ, d0, sR, sS, a0, sT, bY int32
	var d1, d2, d3, iI, iJ, sU, sV, sW, iK, sX, d4, iL, iM, iN, iO, sY int32
	var d5, iP, sZ, s0, c, s1, d6, iQ, iR, iS, d7, d8, iT, s2, iU, s3 int32
	var iV, d9, iW, ea, iX, s4, iY, iZ, i0, i1, eb, ec, i2, s5, i3, s6 int32
	var i4, ed, i5, ee, s7, i6, i7, s8, s9, i8, ta, tb, tc, bZ, td, al int32
	var te, tf, tg, th, i9, ti, tj, tk, ja, tl, jb, tm, tn, ef, jc, jd int32
	var to, tp, je, tq, tr, ts, eg, tt, tu, a1, jf, tv, jg, jh, eh, ei int32
	var ji, tw, jj, tx, jk, ej, jl, ek, jm, ty, b0, tz, H, tA, jn, jo int32
	var tB, tC, jp, tD, tE, tF, b1, tG, W, tH, tI, el, tJ, jq, jr, js int32
	var jt, tK, v, a2, a3, ju, jv, tL, jw, jx, jy, tM, jz, tN, tO, jA int32
	var tP, jB, tQ, em, en, eo, ep, I, eq, er, es, tR, jC, jD, tS, tT int32
	var jE, tU, tV, tW, a4, jF, jG, jH, jI, jJ, tX, tY, tZ, jK, t0, jL int32
	var t1, J, jM, b2, g, am, t2, jN, A, t3, t4, t5, jO, t6, b3, t7 int32
	var t8, jP, t9, jQ, ua, jR, ub, uc, ud, jS, jT, jU, ue, uf, jV, ug int32
	var uh, ui, jW, b4, uj, uk, jX, jY, ul, jZ, um, un, et, eu, j0, ev int32
	var uo, ew, up, uq, j1, ur, j2, j3, b5, j4, j5, ex, b6, us, ut, uu int32
	var j6, uv, j7, j8, j9, ka, b7, uw, ux, uy, uz, kb, uA, ey, uB, kc int32
	var ez, kd, b8, ke, kf, uC, kg, kh, b9, ki, a5, uD, uE, uF, kj, uG int32
	var kk, kl, km, eA, uH, uI, uJ, kn, uK, ko, eB, kp, uL, kq, kr, uM int32
	var uN, ks, uO, uP, uQ, a6, uR, eC, kt, uS, uT, ku, ca, uU, uV, uW int32
	var uX, kv, kw, uY, uZ, u0, eD, kx, eE, u1, eF, u2, u3, ky, u4, kz int32
	var kA, eG, u5, kB, u6, u7, kC, u8, kD, u9, kE, va, eH, vb, vc, vd int32
	var kF, a7, K, ve, vf, kG, vg, vh, vi, kH, kI, vj, kJ, vk, vl, vm int32
	var vn, kK, vo, vp, vq, kL, vr, e, kM, vs, kN, vt, vu, B, kO, vv int32
	var vw, a8, vx, kP, kQ, vy, vz, kR, vA, vB, vC, a9, vD, vE, vF, vG int32
	var w, kS, kT, vH, vI, kU, vJ, vK, vL, cb, vM, ba, an, vN, vO, vP int32
	var eI, kV, eJ, vQ, eK, vR, vS, kW, vT, eL, kX, kY, kZ, k0, cc, vU int32
	var vV, vW, vX, k1, vY, X, eM, k2, eN, vZ, eO, v0, v1, k3, v2, k4 int32
	var k5, k6, eP, Y, cd, eQ, ce, v3, v4, v5, k7, v6, k8, k9, eR, cf int32
	var cg, v7, v8, v9, la, wa, lb, lc, ld, ch, wb, wc, wd, we, le, wf int32
	var ci, eS, wg, ao, wh, wi, wj, wk, lf, wl, lg, lh, eT, cj, wm, wn int32
	var wo, li, wp, lj, lk, ll, ck, lm, ln, lo, lp, wq, wr, lq, ws, wt int32
	var wu, bb, bc, lr, eU, wv, eV, ww, wx, ls, wy, lt, lu, lv, lw, wz int32
	var wA, wB, wC, wD, wE, eW, lx, eX, wF, eY, wG, wH, ly, wI, lz, lA int32
	var lB, wJ, wK, eZ, lC, e0, wL, e1, wM, wN, lD, wO, e2, lE, lF, e3 int32
	var lG, wP, lH, lI, wQ, wR, lJ, wS, wT, wU, bd, lK, wV, e4, lL, wW int32
	var wX, cl, lM, be, wY, lN, cm, lO, e5, wZ, e6, w0, w1, lP, w2, cn int32
	var lQ, lR, lS, lT, e7, w3, w4, w5, lU, w6, lV, lW, w7, lX, bf, lY int32
	var e8, w8, lZ, co, w9, bg, xa, xb, l8, xc, l9, xd, xe, xf, i, ma int32
	var mb, e9, L, xg, xh, ap, bh, xi, mc, xj, md, xk, aq, bi, xl, me int32
	var xm, cp, q, d, cq, xn, xo, mf, xp, xq, t, mg, cr, mh, cs, xr int32
	var xs, ct, mi, cu, fa, mj, cv, mk, cw, xt, xu, cx, ml, cy, mm, fb int32
	var mn, cz, mo, cA, xv, xw, cB, mp, cC, mq, fc, mr, cD, ms, cE, xx int32
	var xy, cF, mt, cG, mu, fd, mv, cH, mw, cI, xz, xA, cJ, mx, cK, my int32
	var fe, mz, cL, mA, cM, xB, xC, cN, mB, cO, mC, ff, mD, cP, mE, cQ int32
	var xD, xE, cR, mF, cS, mG, N, O, xF, fg, fh, mH, C, cT, fi, fj int32
	var fk, fl, mI, mJ, mK, xG, fm, fn, xH, fo, xI, xJ, mL, mM, xK, u int32
	var D, x, xL, xM, mN, xN, mO, Z, aa, xO, mP, cU, mQ, fp, bj, ab int32
	var fq, fr, xP, fs, xQ, ft, xR, mR, mS, xS, cV, fu, mT, mU, fv, xT int32
	var bk, mV, fw, mW, fx, xU, fy, xV, xW, mX, xX, fz, mY, mZ, m0, m1 int32
	var bl, xY, xZ, x0, x1, m2, x2, m3, fA, cW, m4, fB, bm, ac, fC, fD int32
	var x3, fE, x4, fF, x5, m5, m6, x6, cX, fG, m7, m8, fH, x7, bn, m9 int32
	var fI, na, fJ, x8, fK, x9, ya, nb, yb, fL, nc, nd, ne, nf, ng, nh int32
	var yc, y, P, yd, ye, yf, bo, yg, yh, ar, yi, ni, nj, nk, nl, yj int32
	var yk, fM, cY, yl, bp, ym, fN, nm, fO, nn, fP, yn, yo, no, yp, yq int32
	var cZ, np, c0, nq, fQ, fR, bq, yr, ys, nr, yt, ns, nt, nu, nv, fS int32
	var yu, yv, yw, nw, yx, nx, ny, yy, yz, yA, br, yB, yC, nz, yD, E int32
	var r, yE, fT, nA, fU, yF, fV, yG, yH, nB, yI, nC, nD, nE, nF, yJ int32
	var yK, yL, yM, yN, fW, nG, fX, yO, fY, yP, yQ, nH, yR, nI, nJ, nK int32
	var yS, yT, fZ, nL, f0, yU, f1, yV, yW, nM, yX, nN, c1, nO, nP, yY int32
	var yZ, nQ, nR, f2, Q, y0, y1, y2, nS, y3, nT, nU, nV, as, c2, c3 int32
	var y4, y5, y6, y7, nW, y8, f3, y9, nX, c4, f4, nY, nZ, n0, za, n1 int32
	var n2, c5, n3, c6, zb, zc, zd, n4, ze, n5, n6, n7, at, bs, f5, zf int32
	var zg, zh, n8, zi, n9, oa, zj, zk, f6, ob, f7, zl, f8, zm, zn, oc int32
	var zo, f9, od, oe, ga, zp, of, og, zq, zr, oh, zs, zt, zu, c7, zv int32
	var oi, gb, zw, gc, oj, gd, zx, ge, zy, zz, ok, zA, gf, ol, om, on int32
	var zB, zC, gg, oo, gh, zD, gi, zE, zF, op, zG, oq, or, os, zH, zI int32
	var ot, gj, ou, ov, zJ, zK, ow, zL, zM, zN, bt, zO, zP, zQ, gk, ox int32
	var gl, zR, gm, zS, zT, oy, zU, oz, oA, bu, oB, oC, zV, zW, c8, gn int32
	var oD, oE, oF, zX, oG, oH, c9, oI, bv, zY, zZ, z0, oJ, z1, oK, oL int32
	var oM, da, z2, z3, z4, oN, z5, oO, oP, z6, oQ, z7, gp, gq, z8, db int32
	var gr, oR, gs, gt, z9, gu, oS, oT, Aa, Ab, oU, Ac, dc, gv, oV, oW int32
	var oX, oY, gw, Ad, Ae, Af, oZ, Ag, o0, o1, Ah, Ai, Aj, gx, o2, o3 int32
	var o4, Ak, Al, o5, Am, An, Ao, au, Ap, Aq, Ar, o6, dd, o7, gy, As int32
	var gz, At, Au, o8, Av, o9, pa, bw, pb, pc, Aw, Ax, de, gA, pd, pe int32
	var pf, Ay, pg, ph, df, pi, bx, Az, AA, AB, pj, AC, pk, pl, pm, gB int32
	var AD, AE, AF, pn, AG, po, pp, AH, pq, by, pr, gC, AI, gD, AJ, AK int32
	var ps, AL, pt, pu, gE, ad, AM, pv, AN, AO, dg, pw, gF, AP, gG, AQ int32
	var AR, px, AS, py, dh, pz, AT, pA, pB, gH, di, AU, AV, AW, pC, AX int32
	var pD, pE, pF, gI, pG, gJ, AY, gK, AZ, A0, pH, A1, pI, pJ, pK, A2 int32
	var dj, pL, A3, A4, A5, A6, A7, R, A8, A9, Ba, Bb, gL, Bc, dk, bz int32
	var gM, pM, pN, pO, Bd, pP, pQ, pR, pS, pT, gN, pU, pV, pW, pX, Be int32
	var pY, gO, pZ, bA, p0, p1, Bf, Bg, p2, Bh, Bi, Bj, gP, Bk, Bl, gQ int32
	var gR, Bm, Bn, Bo, Bp, p3, p4, p5, gS, av, gT, aw, gU, Bq, Br, gV int32
	var p6, p7, p8, dl, dm, Bs, Bt, Bu, Bv, Bw, Bx, gW, dn, bB, gX, p9 int32
	var qa, qb, By, qc, qd, qe, qf, qg, gY, qh, qi, qj, qk, Bz, ql, gZ int32
	var qm, ax, qn, do, BA, g0, qo, BB, BC, qp, BD, BE, qq, BF, g1, g2 int32
	var bC, dp, qr, BG, g3, BH, qs, g4, BI, BJ, BK, BL, S, bD, BM, g5 int32
	var qt, BN, BO, BP, BQ, BR, BS, g6, BT, qu, k, BU, g7, BV, BW, BX int32
	var qv, BY, BZ, B0, B1, B2, qw, qx, qy, qz, qA, bE, qB, dq, qC, g8 int32
	var B3, qD, qE, g9, qF, qG, dr, qH, ha, bF, B4, ds, hb, qI, hc, B5 int32
	var hd, B6, B7, qJ, B8, qK, qL, qM, B9, Ca, Cb, z, Cc, qN, Cd, Ce int32
	var Cf, Cg, Ch, qO, qP, Ci, dt, Cj, Ck, Cl, qQ, Cm, o, qR, qS, qT int32
	var he, ay, hf, az, hg, Cn, Co, hh, qU, qV, qW, du, dv, Cp, Cq, Cr int32
	var qX, qY, hi, aA, hj, aB, hk, Cs, Ct, hl, qZ, q0, q1, dw, dx, Cu int32
	var Cv, Cw, q2, q3, hm, aC, hn, aD, ho, Cx, Cy, hp, q4, q5, q6, dy int32
	var dz, Cz, CA, CB, q7, q8, hq, aE, hr, aF, hs, CC, CD, ht, q9, ra int32
	var rb, dA, dB, CE, CF, CG, CH, ae, dC, CI, rc, CJ, CK, CL, rd, CM int32
	var bG, CN, CO, CP, hu, re, bH, CQ, CR, CS, CT, CU, CV, CW, CX, hv int32
	var CY, CZ, C0, rf, C1, C2, C3, rg, C4, C5, rh, C6, C7, C8, C9, ri int32
	var Da, Db, Dc, Dd, De, hw, T, Df, p, Dg, Dh, Di, hx, hy, af, Dj int32
	var rj, rk, rl, hz, hA, rm, Dk, rn, Dl, ro, hB, rp, hC, hD, hE, ag int32
	var Dm, rq, rr, rs, hF, hG, rt, Dn, ru, Do, rv, hH, rw, hI, rx, hJ int32
	var ry, rz, rA, F, Dp, dD, rB, rC, hK, aG, hL, aH, hM, Dq, Dr, hN int32
	var rD, rE, rF, dE, dF, Ds, Dt, Du, rG, rH, hO, aI, hP, aJ, hQ, Dv int32
	var Dw, hR, rI, rJ, rK, dG, dH, Dx, Dy, Dz, hS, dI, rL, hT, bI, ah int32
	var hU, hV, DA, hW, DB, hX, DC, rM, rN, DD, dJ, hY, rO, rP, hZ, DE int32
	var h0, rQ, rR, h1, rS, rT, DF, DG, h2, dK, rU, h3, bJ, ai, h4, h5 int32
	var DH, h6, DI, h7, DJ, rV, rW, DK, dL, h8, rX, rY, h9, DL, ia, rZ int32
	var r0, ib, r1, r2, DM, DN, ic, dM, r3, id, bK, aj, ie, ig, DO, ih int32
	var DP, ii, DQ, r4, r5, DR, dN, ij, r6, r7, ik, DS, il, r8, r9, im int32
	var sa, sb, DT, DU, DV, in, sc, DW, DX, bL, bM, DY, DZ, io, D0, D1 int32
	var sd, D2, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, se, sf int32
	var sg, dO, s, ip, aW, iq, bN, j, h, ir, is, dP, it, bO, D3, D4 int32
	var sh, D5, bP, D6, D7, si, D8, D9, sj, Ea, Eb, iu, Ec, sk, Ed, bQ int32
	var bR, sl, Ee, Ef, Eg, Eh, Ei, bS, iv, sm, iw, sn, dQ, so, ix, sp int32
	var dR, sq, sr, iy, ss, dS, st, U, G, V, bT, Ej, dT, dU, iz, iA int32
	var su, iB, sv, sw, iC, bU, bV, bW, aX, aY, aZ, dV, dW, sx, sy, iD int32
	var sz, sA, sB, dX, dY, Ek, El, sC, Em, sD, sE, bX, En, Eo, sF, iE int32
	var Ep, Eq, iF, sG, Er, l, n int32
	var sH, Es, Et, sI, sJ, Eu, sK, Ev, Ew, Ex, Ey, Ez, EA, EB, EC, ED int64
	var EE, EF, EG, EH, EI, EJ, EK, EL int64
	var EM, EN, dZ, EO, EP, sL float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = t4, up, ut, ux, uE, uI, uZ, u2, vc, vp, vR, vV, v0, v4, v8, wc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wi, wn, ww, wG, wM, w0, w4, xV, xZ, x9, yn, yr, yv, yG, yP, yV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = y1, y5, zc, zg, zm, zy, zE, zS, zZ, z3, Aa, Ae, At, AA, AE, AJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = AQ, AV, AZ, A3, BP, B1, B6, Cd, Ck, CS, CU, CW, C1, C4, Da, D0
	_, _ = Eg, El
	f = 0
	sH = 0
	sM = m.G0
	b = sM - 1472
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = sH
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+1296)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = sH
	if l5 <= f {
		goto bx
	}
	iG = 8625734
	ak = 0
	if l4 == ak {
		a0 = ak
		goto h
	}
	sO = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	sP = Fn28022(m, iG)
	a = m.M
	iH = Fn11258(m, sO, iG, sP)
	a = m.M
	if iH == 0 {
		a0 = ak
		goto h
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(iH)))
	d0 = Fn11258(m, sQ, 8512929, 16)
	a = m.M
	if d0 == 0 {
		a0 = ak
		goto h
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(d0)+8)))
	switch sR - 1 {
	case 0:
		a0 = ak
		goto h
	default:
		bY = ak
	case 5:
		goto by
	}
bz:
	if bY == 0 {
		goto bA
	}
	s0 = Fn28022(m, l1)
	a = m.M
	c = Fn8080(m, bY, l1, s0)
	a = m.M
	s1 = m.ExcPending
	if s1 != 0 {
		goto a
	}
	if c == 0 {
		l = b
		n = f
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	iQ = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	if iQ == 4 {
		goto bB
	}
	iY = d6
	iZ = iQ
bC:
	if iZ == 5 {
		goto bD
	}
bE:
	if l4 == 0 {
		goto I
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	i6 = *(*int32)(unsafe.Add(a, uint32(s7)+20))
	i7 = 8390224
	s8 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	s9 = Fn28022(m, i6)
	a = m.M
	i8 = Fn11258(m, s8, i6, s9)
	a = m.M
	if i8 == 0 {
		goto bF
	}
	ta = *(*int32)(unsafe.Add(a, uint32(i8)))
	tb = Fn28022(m, i7)
	a = m.M
	tc = Fn11258(m, ta, i7, tb)
	a = m.M
	bZ = tc
bG:
	if bZ == 0 {
		goto I
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+8)))
	if td != 6 {
		goto I
	}
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	te = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if te != 0 {
		goto bH
	}
I:
	Fn8081(m, c)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	tg = Fn9269(m, l1, l2, 8, 0, l4)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	l = b
	n = tg
b:
	m.G0 = l + 1472
	return n
bx:
	Fn9222(m, l0, l4, l3, 65, 8752786, 0)
	a = m.M
	sN = m.ExcPending
	if sN == 0 {
		l = b
		n = f
		goto b
	}
a:
	return 0
h:
	sT = Fn8079(m, a0)
	a = m.M
	bY = sT
	goto bz
by:
	sS = *(*int32)(unsafe.Add(a, uint32(d0)))
	a0 = sS
	goto h
bA:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	if d2 == d1 {
		d5 = d1
		goto ai
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	if iI == 1 {
		iO = d3
		goto aj
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d2)))
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+24)))
	if sU&252 == 204 {
		goto bI
	}
	d4 = d3
	iL = iI
bJ:
	switch iL - 1 {
	case 0:
		iO = d4
		goto aj
	case 1:
		goto bK
	default:
		d5 = d1
	}
ai:
	iP = d5
bL:
	*(*int32)(unsafe.Add(a, uint32(b))) = iP
	Fn11882(m, 8646875, b)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	l = b
	n = f
	goto b
aj:
	sY = *(*int32)(unsafe.Add(a, uint32(iO)+8))
	d5 = sY + 16
	goto ai
bK:
	iM = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if iM != 0 {
		goto bM
	}
	iN = 8676233
bN:
	iP = iN
	goto bL
bI:
	sV = *(*int32)(unsafe.Add(a, _consts[8]))
	sW = *(*int32)(unsafe.Add(a, uint32(iJ)+16))
	iK = *(*int32)(unsafe.Add(a, uint32(sV+sW<<2)))
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	d4 = iK
	iL = sX
	goto bJ
bM:
	iN = iM + 16
	goto bN
m:
	jS = 0
	if b2&base.B2i32(A != jS)&am == jS {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 0
	if g != 0 {
		goto bP
	}
bQ:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = b4
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+4)))
	if uj&64 != 0 {
		goto bR
	}
	uk = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = uk + 1
	jX = 262
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+1464)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if jY != 0 {
		goto bT
	}
	jZ = 0
bU:
	Fn9273(m, jZ, 8703260, 8825010, b+1456)
	a = m.M
	um = m.ExcPending
	if um != 0 {
		goto a
	}
	Fn11805(m, b+1456)
	a = m.M
	un = m.ExcPending
	if un != 0 {
		goto a
	}
	et = 1
bV:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	if eu == 0 {
		goto bW
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	ev = j0 + 8
	uo = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(ev) < uint32(uo) {
		j2 = eu
		j3 = j0
		b5 = ev
		goto bX
	}
	ew = ev
bY:
	up = Fn11745(m, b+1424, ew, 0)
	a = m.M
	uq = m.ExcPending
	if uq != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	ur = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	j2 = j1
	j3 = ur
	b5 = ew
bX:
	*(*int64)(unsafe.Add(a, uint32(j2+j3)+16)) = 2329560872202948419
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	*(*int32)(unsafe.Add(a, uint32(j4)+12)) = b5
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(j5)+12))
	b6 = ex + b5
	us = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(us) <= uint32(b6) {
		goto bZ
	}
	j7 = b5
	j8 = j4
b0:
	if ex != 0 {
		goto b1
	}
b2:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	*(*int32)(unsafe.Add(a, uint32(ka)+12)) = b6
	b7 = b6 + 1
	uw = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(uw) <= uint32(b7) {
		goto b3
	}
	kb = ka
b4:
	uA = 58
	*(*uint8)(unsafe.Add(a, uint32(kb+b7+15))) = uint8(uA)
	ey = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = b7
	uB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(kc)
	ez = b + 240
	kd = kc
	b8 = uB
b5:
	ke = 10
	kf = base.I32_div_u_s(b8, ke)
	uC = b8 - kf*ke | 48
	*(*uint8)(unsafe.Add(a, uint32(ez+30))) = uint8(uC)
	kg = 1
	kh = ez - kg
	b9 = kd + kg
	if 9 < uint32(b8) {
		ez = kh
		kd = b9
		b8 = kf
		goto b5
	}
	ki = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	a5 = ki + b9
	uD = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(uD) <= uint32(a5) {
		goto b6
	}
	kk = ki
	kl = ey
b7:
	if b9 != 0 {
		goto b8
	}
b9:
	km = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	*(*int32)(unsafe.Add(a, uint32(km)+12)) = a5
	eA = a5 + 11
	uH = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(uH) <= uint32(eA) {
		goto ca
	}
	ko = a5
	eB = km
cb:
	*(*int32)(unsafe.Add(a, uint32(eB)+12)) = eA
	kp = ko + eB
	uL = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(kp)+23)) = uL
	Eu = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(kp)+16)) = Eu
	if g == 0 {
		goto e
	}
	kq = 8625734
	kr = 8617450
	uM = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	uN = Fn28022(m, kq)
	a = m.M
	ks = Fn11258(m, uM, kq, uN)
	a = m.M
	if ks == 0 {
		goto cc
	}
	uO = *(*int32)(unsafe.Add(a, uint32(ks)))
	uP = Fn28022(m, kr)
	a = m.M
	uQ = Fn11258(m, uO, kr, uP)
	a = m.M
	a6 = uQ
cd:
	if a6 == 0 {
		goto e
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+8)))
	switch uR - 6 {
	case 0:
		goto ce
	case 1:
		goto cf
	default:
	}
e:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	if eD == 0 {
		goto cg
	}
	kx = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	eE = kx + 2
	u1 = *(*int32)(unsafe.Add(a, uint32(b)+1428))
	if uint32(eE) < uint32(u1) {
		kz = eD
		kA = kx
		eG = eE
		goto ch
	}
	eF = eE
ci:
	u2 = Fn11745(m, b+1424, eF, 0)
	a = m.M
	u3 = m.ExcPending
	if u3 != 0 {
		goto a
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	u4 = *(*int32)(unsafe.Add(a, uint32(ky)+12))
	kz = ky
	kA = u4
	eG = eF
ch:
	u5 = 2573
	*(*uint16)(unsafe.Add(a, uint32(kz+kA)+16)) = uint16(u5)
	kB = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	*(*int32)(unsafe.Add(a, uint32(kB)+12)) = eG
	u6 = Fn9245(m, A, kB+16, eG)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto a
	}
	kC = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	u8 = *(*int32)(unsafe.Add(a, uint32(kC)+12))
	if u6 == u8 {
		goto cj
	}
	if et != 0 {
		goto ck
	}
cl:
	eH = 0
	Fn9222(m, l0, l4, l3, 60, 8390112, eH)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto a
	}
	vc = Fn9235(m, A, 3)
	a = m.M
	vd = m.ExcPending
	if vd != 0 {
		goto a
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	if kF == 0 {
		e = eH
		goto J
	}
	a7 = kF
	K = eH
cm:
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+4)))
	if ve&64 != 0 {
		goto ak
	}
	vf = *(*int32)(unsafe.Add(a, uint32(a7)))
	kG = vf - 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kG
	if kG != 0 {
		goto ak
	}
	Fn9443(m, a7)
	a = m.M
	vg = m.ExcPending
	if vg != 0 {
		goto a
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = 0
	if K == 0 {
		goto cn
	}
al:
	vh = Fn9249(m, K, b+240, 1023, 0)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto a
	}
	if vh != 0 {
		goto co
	}
cp:
	kI = *(*int32)(unsafe.Add(a, uint32(K)+100))
	if kI != 0 {
		goto cq
	}
	kJ = 0
cr:
	vk = Fn9282(m, K, 57, 0)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto a
	}
	if vk < 0 {
		goto am
	}
	vm = Fn9283(m, K, 1)
	a = m.M
	vn = m.ExcPending
	if vn != 0 {
		goto a
	}
	if vm < 0 {
		goto am
	}
	kL = K
cs:
	if et != 0 {
		goto ct
	}
cu:
	e = kL
J:
	sK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = sK
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1440)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = sK
	vs = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1433)) = uint8(vs)
	if e == kM {
		goto cv
	}
	if l3&32 != 0 {
		goto cw
	}
	B = f
cx:
	kO = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = kO & -13
	Fn9270(m, e, l4)
	a = m.M
	vv = m.ExcPending
	if vv != 0 {
		goto a
	}
	if g == 0 {
		X = l5
		goto g
	}
	vw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if vw != 0 {
		goto cy
	}
cz:
	if l6&1 == 0 {
		w = l5
		goto K
	}
	kP = 8625734
	kQ = 8508800
	vy = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	vz = Fn28022(m, kP)
	a = m.M
	kR = Fn11258(m, vy, kP, vz)
	a = m.M
	if kR == 0 {
		goto cA
	}
	vA = *(*int32)(unsafe.Add(a, uint32(kR)))
	vB = Fn28022(m, kQ)
	a = m.M
	vC = Fn11258(m, vA, kQ, vB)
	a = m.M
	a9 = vC
cB:
	if a9 == 0 {
		w = l5
		goto K
	}
	vD = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+8)))
	if vD == 4 {
		goto cC
	}
	vF = Fn11642(m, a9, 0)
	a = m.M
	vG = m.ExcPending
	if vG != 0 {
		goto a
	}
	w = vF
K:
	kS = 8625734
	kT = 8880734
	vH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	vI = Fn28022(m, kS)
	a = m.M
	kU = Fn11258(m, vH, kS, vI)
	a = m.M
	if kU == 0 {
		goto cD
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(kU)))
	vK = Fn28022(m, kT)
	a = m.M
	vL = Fn11258(m, vJ, kT, vK)
	a = m.M
	cb = vL
cE:
	if cb == 0 {
		X = w
		goto g
	}
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(cb)+8)))
	if vM != 6 {
		X = w
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cb)))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if an == 0 {
		X = w
		goto g
	}
	if l6&6 != 2 {
		goto L
	}
	switch an - 3 {
	case 0:
		goto cF
	case 1:
		goto cG
	default:
		X = w
	}
g:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if eM == 0 {
		goto cH
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(eM)+12))
	eN = k2 + 4
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(eN) < uint32(vZ) {
		k4 = eN
		k5 = eM
		k6 = k2
		goto cI
	}
	eO = eN
cJ:
	v0 = Fn11745(m, b+1264, eO, 0)
	a = m.M
	v1 = m.ExcPending
	if v1 != 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	v2 = *(*int32)(unsafe.Add(a, uint32(k3)+12))
	k4 = eO
	k5 = k3
	k6 = v2
cI:
	*(*int32)(unsafe.Add(a, uint32(k5+k6)+16)) = 542393671
	eP = X
	Y = k4
cK:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = Y
	if jM != 0 {
		goto cL
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eR == 0 {
		goto an
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	if cf == 0 {
		goto an
	}
	cg = Y + cf
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(v7) <= uint32(cg) {
		goto cM
	}
	lb = Y
	lc = cd
cN:
	if cf == 0 {
		ci = cg
		goto ao
	}
	ld = 16
	base.MemoryCopy(m, lb+lc+ld, eR+ld, cf)
	ci = cg
ao:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = ci
	wg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if wg == 0 {
		ln = eS
		goto cO
	}
	ao = ci + 1
	wh = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(wh) <= uint32(ao) {
		goto cP
	}
	lf = eS
cQ:
	wl = 63
	*(*uint8)(unsafe.Add(a, uint32(lf+ao+15))) = uint8(wl)
	lg = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(lg)+12)) = ao
	lh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eT = *(*int32)(unsafe.Add(a, uint32(lh)+12))
	cj = eT + ao
	wm = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(wm) <= uint32(cj) {
		goto cR
	}
	lj = ao
	lk = lg
cS:
	if eT == 0 {
		ck = cj
		goto M
	}
	ll = 16
	base.MemoryCopy(m, lj+lk+ll, lh+ll, eT)
	ck = cj
M:
	lm = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(lm)+12)) = ck
	ln = lm
cO:
	if g == 0 {
		eZ = ln
		goto ap
	}
	lo = 8625734
	lp = 8669300
	wq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	wr = Fn28022(m, lo)
	a = m.M
	lq = Fn11258(m, wq, lo, wr)
	a = m.M
	if lq == 0 {
		goto cT
	}
	ws = *(*int32)(unsafe.Add(a, uint32(lq)))
	wt = Fn28022(m, lp)
	a = m.M
	wu = Fn11258(m, ws, lp, wt)
	a = m.M
	bb = wu
cU:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if bb != 0 {
		goto cV
	}
	if bc != 0 {
		eZ = bc
		goto ap
	}
	e1 = 11
cW:
	wM = Fn11745(m, b+1264, e1, 0)
	a = m.M
	wN = m.ExcPending
	if wN != 0 {
		goto a
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	wO = *(*int32)(unsafe.Add(a, uint32(lD)+12))
	e2 = lD
	lE = e1
	lF = wO
cX:
	*(*int32)(unsafe.Add(a, uint32(e2)+12)) = lE
	e3 = 0
	lG = e2 + lF
	wP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint32(lG)+23)) = wP
	Ev = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(lG)+16)) = Ev
	if g == e3 {
		Z = e3
		aa = e3
		goto N
	}
cY:
	lH = 8625734
	lI = 8617450
	wQ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	wR = Fn28022(m, lH)
	a = m.M
	lJ = Fn11258(m, wQ, lH, wR)
	a = m.M
	if lJ == 0 {
		goto cZ
	}
	wS = *(*int32)(unsafe.Add(a, uint32(lJ)))
	wT = Fn28022(m, lI)
	a = m.M
	wU = Fn11258(m, wS, lI, wT)
	a = m.M
	bd = wU
c0:
	if bd == 0 {
		goto O
	}
	lK = 0
	wV = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+8)))
	switch wV - 6 {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
		Z = lK
		aa = lK
	}
N:
	xO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if xO == 0 {
		E = Z
		r = aa
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = mP + 16
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	if mQ != 0 {
		goto c3
	}
	fv = cU
c4:
	xT = 0
	*(*uint8)(unsafe.Add(a, uint32(fv))) = uint8(xT)
	bk = fv - cU
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(mV)+12)) = bk
	fw = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fw != 0 {
		goto c5
	}
	fy = bk
c6:
	xV = Fn11745(m, b+240, fy, 0)
	a = m.M
	xW = m.ExcPending
	if xW != 0 {
		goto a
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	xX = *(*int32)(unsafe.Add(a, uint32(mX)+12))
	fz = fy
	mY = mX
	mZ = xX
c7:
	if bk != 0 {
		goto c8
	}
c9:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(m1)+12)) = fz
	bl = fz + 1
	xY = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(xY) <= uint32(bl) {
		goto da
	}
	m2 = m1
db:
	x2 = 58
	*(*uint8)(unsafe.Add(a, uint32(bl+m2+15))) = uint8(x2)
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(m3)+12)) = bl
	fA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fA != 0 {
		goto dc
	}
	ng = bl
	nh = m3
dd:
	yc = 0
	*(*uint8)(unsafe.Add(a, uint32(ng+nh)+16)) = uint8(yc)
	y = *(*int32)(unsafe.Add(a, uint32(b)+240))
	P = *(*int32)(unsafe.Add(a, uint32(y)+12))
	yd = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(yd) <= uint32(P) {
		goto de
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ye&64 != 0 {
		goto aq
	}
	yf = *(*int32)(unsafe.Add(a, uint32(y)))
	if yf != 1 {
		goto aq
	}
	bo = Fn9495(m, y, 1, P, 24)
	a = m.M
	yg = m.ExcPending
	if yg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = P
	yh = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = yh & -513
	fM = bo
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = P
	cY = fM
df:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	yl = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bp = Fn7285(m, cY+16, yl)
	a = m.M
	ym = m.ExcPending
	if ym != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if fN == 0 {
		goto dg
	}
	nm = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	fO = nm + 21
	nn = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(fO) < uint32(nn) {
		cZ = fN
		np = nm
		c0 = fO
		nq = nn
		goto dh
	}
	fP = fO
di:
	yn = Fn11745(m, b+1264, fP, 0)
	a = m.M
	yo = m.ExcPending
	if yo != 0 {
		goto a
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yp = *(*int32)(unsafe.Add(a, uint32(no)+12))
	yq = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	cZ = no
	np = yp
	c0 = fP
	nq = yq
dh:
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = c0
	fQ = cZ + np
	Ew = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+29)) = Ew
	Ex = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+24)) = Ex
	Ey = *(*int64)(unsafe.Add(a, _consts[15]))
	*(*int64)(unsafe.Add(a, uint32(fQ)+16)) = Ey
	fR = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	bq = fR + c0
	if uint32(nq) <= uint32(bq) {
		goto dj
	}
	ns = cZ
	nt = c0
dk:
	if fR != 0 {
		goto dl
	}
dm:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(nv)+12)) = bq
	fS = bq + 2
	yu = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(yu) <= uint32(fS) {
		goto dn
	}
	nx = nv
	ny = bq
do:
	yy = 2573
	*(*uint16)(unsafe.Add(a, uint32(nx+ny)+16)) = uint16(yy)
	yz = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(yz)+12)) = fS
	if g == 0 {
		goto as
	}
	yA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if yA == 0 {
		goto as
	}
	br = 0
	Fn9239(m, l4, 3, br, br, br, br, br)
	a = m.M
	yB = m.ExcPending
	if yB != 0 {
		goto a
	}
as:
	Fn9443(m, cY)
	a = m.M
	yC = m.ExcPending
	if yC != 0 {
		goto a
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if nz&64 != 0 {
		E = Z
		r = aa
		goto n
	}
	if nz&128 != 0 {
		goto dp
	}
	Fn9443(m, bp)
	a = m.M
	yD = m.ExcPending
	if yD != 0 {
		goto a
	}
	E = Z
	r = aa
n:
	if r&8 != 0 {
		goto at
	}
	yE = *(*int32)(unsafe.Add(a, _consts[16]))
	if yE == 0 {
		goto at
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if fT == 0 {
		goto dq
	}
	nA = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	fU = nA + 6
	yF = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(fU) < uint32(yF) {
		nC = fT
		nD = fU
		nE = nA
		goto dr
	}
	fV = fU
ds:
	yG = Fn11745(m, b+1264, fV, 0)
	a = m.M
	yH = m.ExcPending
	if yH != 0 {
		goto a
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yI = *(*int32)(unsafe.Add(a, uint32(nB)+12))
	nC = nB
	nD = fV
	nE = yI
dr:
	nF = nC + nE
	yJ = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(nF)+20)) = uint16(yJ)
	yK = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(nF)+16)) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(yL)+12)) = nD
	yM = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn7566(m, b+1264, yM, 8695105)
	a = m.M
	yN = m.ExcPending
	if yN != 0 {
		goto a
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if fW == 0 {
		goto dt
	}
	nG = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	fX = nG + 2
	yO = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(fX) < uint32(yO) {
		nI = fW
		nJ = fX
		nK = nG
		goto du
	}
	fY = fX
dv:
	yP = Fn11745(m, b+1264, fY, 0)
	a = m.M
	yQ = m.ExcPending
	if yQ != 0 {
		goto a
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yR = *(*int32)(unsafe.Add(a, uint32(nH)+12))
	nI = nH
	nJ = fY
	nK = yR
du:
	yS = 2573
	*(*uint16)(unsafe.Add(a, uint32(nI+nK)+16)) = uint16(yS)
	yT = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(yT)+12)) = nJ
at:
	if r&2 == 0 {
		goto dw
	}
dx:
	if r&64 == 0 {
		goto dy
	}
dz:
	if g == 0 {
		goto au
	}
	of = 8625734
	og = 8469799
	zq = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	zr = Fn28022(m, of)
	a = m.M
	oh = Fn11258(m, zq, of, zr)
	a = m.M
	if oh == 0 {
		goto dA
	}
	zs = *(*int32)(unsafe.Add(a, uint32(oh)))
	zt = Fn28022(m, og)
	a = m.M
	zu = Fn11258(m, zs, og, zt)
	a = m.M
	c7 = zu
dB:
	if c7 == 0 {
		goto au
	}
	zv = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+8)))
	if zv == 6 {
		oi = c7
		goto dC
	}
au:
	oi = 25563352
dC:
	if r&1 != 0 {
		goto P
	}
	gb = *(*int32)(unsafe.Add(a, uint32(oi)))
	if gb == 0 {
		goto P
	}
	zw = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	if zw == 0 {
		goto P
	}
	gc = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gc == 0 {
		goto dD
	}
	oj = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	gd = oj + 12
	zx = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gd) < uint32(zx) {
		gf = gc
		ol = gd
		om = oj
		goto dE
	}
	ge = gd
dF:
	zy = Fn11745(m, b+1264, ge, 0)
	a = m.M
	zz = m.ExcPending
	if zz != 0 {
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	zA = *(*int32)(unsafe.Add(a, uint32(ok)+12))
	gf = ok
	ol = ge
	om = zA
dE:
	*(*int32)(unsafe.Add(a, uint32(gf)+12)) = ol
	on = gf + om
	zB = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(on)+24)) = zB
	EB = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(on)+16)) = EB
	Fn7566(m, b+1264, gb, 8469810)
	a = m.M
	zC = m.ExcPending
	if zC != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gg == 0 {
		goto dG
	}
	oo = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	gh = oo + 2
	zD = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gh) < uint32(zD) {
		oq = gg
		or = gh
		os = oo
		goto dH
	}
	gi = gh
dI:
	zE = Fn11745(m, b+1264, gi, 0)
	a = m.M
	zF = m.ExcPending
	if zF != 0 {
		goto a
	}
	op = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	zG = *(*int32)(unsafe.Add(a, uint32(op)+12))
	oq = op
	or = gi
	os = zG
dH:
	zH = 2573
	*(*uint16)(unsafe.Add(a, uint32(oq+os)+16)) = uint16(zH)
	zI = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(zI)+12)) = or
P:
	ot = l6 & 5
	if E != 0 {
		goto dJ
	}
	gx = r
dK:
	o2 = 0
	if base.B2i32(ot == o2)|base.B2i32(g == o2) != 0 {
		goto o
	}
	o3 = 8625734
	o4 = 8460466
	Ak = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Al = Fn28022(m, o3)
	a = m.M
	o5 = Fn11258(m, Ak, o3, Al)
	a = m.M
	if o5 == 0 {
		goto dL
	}
	Am = *(*int32)(unsafe.Add(a, uint32(o5)))
	An = Fn28022(m, o4)
	a = m.M
	Ao = Fn11258(m, Am, o4, An)
	a = m.M
	au = Ao
dM:
	if au == 0 {
		goto o
	}
	Ap = int32(*(*uint8)(unsafe.Add(a, uint32(au)+8)))
	if Ap != 6 {
		goto o
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(au)))
	Ar = *(*int32)(unsafe.Add(a, uint32(Aq)+12))
	if Ar == 0 {
		goto o
	}
	o6 = 16
	dd = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gx&o6 == 0 {
		goto dN
	}
	by = dd
dO:
	if gx&32 == 0 {
		goto dP
	}
	dg = by
dQ:
	if dg == 0 {
		goto dR
	}
	pw = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	gF = pw + 2
	AP = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gF) < uint32(AP) {
		py = pw
		dh = gF
		pz = dg
		goto dS
	}
	gG = gF
dT:
	AQ = Fn11745(m, b+1264, gG, 0)
	a = m.M
	AR = m.ExcPending
	if AR != 0 {
		goto a
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	AS = *(*int32)(unsafe.Add(a, uint32(px)+12))
	py = AS
	dh = gG
	pz = px
dS:
	AT = 2573
	*(*uint16)(unsafe.Add(a, uint32(py+pz)+16)) = uint16(AT)
	pA = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(pA)+12)) = dh
	pB = *(*int32)(unsafe.Add(a, uint32(au)))
	gH = *(*int32)(unsafe.Add(a, uint32(pB)+12))
	di = gH + dh
	AU = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(AU) <= uint32(di) {
		goto dU
	}
	pD = dh
	pE = pA
dV:
	if gH == 0 {
		dj = di
		goto av
	}
	pF = 16
	base.MemoryCopy(m, pD+pE+pF, pB+pF, gH)
	dj = di
av:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(pL)+12)) = dj
	A3 = Fn9245(m, e, pL+16, dj)
	a = m.M
	A4 = m.ExcPending
	if A4 != 0 {
		goto a
	}
	A5 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+8)))
	if A5 == 0 {
		goto dW
	}
dX:
	R = kO & 12
	A8 = Fn9242(m, e)
	a = m.M
	A9 = m.ExcPending
	if A9 != 0 {
		goto a
	}
	if A8 != 0 {
		goto aw
	}
	Ba = Fn9249(m, e, b+1296, 127, b+236)
	a = m.M
	Bb = m.ExcPending
	if Bb != 0 {
		goto a
	}
	if Ba == 0 {
		goto aw
	}
	gL = 0
	Bc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 10 <= uint32(Bc) {
		goto dY
	}
	bA = gL
dZ:
	if g == 0 {
		gQ = gL
		goto ax
	}
	p0 = 8625734
	p1 = 8515378
	Bf = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Bg = Fn28022(m, p0)
	a = m.M
	p2 = Fn11258(m, Bf, p0, Bg)
	a = m.M
	if p2 == 0 {
		goto d0
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(p2)))
	Bi = Fn28022(m, p1)
	a = m.M
	Bj = Fn11258(m, Bh, p1, Bi)
	a = m.M
	gP = Bj
d1:
	if gP == 0 {
		gQ = gL
		goto ax
	}
	Bk = Fn11668(m, gP)
	a = m.M
	Bl = m.ExcPending
	if Bl != 0 {
		goto a
	}
	gQ = Bk
ax:
	gR = int32(uint32(l3&512)>>9) | gQ
	if bA == 101 {
		ax = bA
		goto ay
	}
	if 99 < uint32(bA-100) {
		ax = bA
		goto ay
	}
	Bm = Fn9242(m, e)
	a = m.M
	Bn = m.ExcPending
	if Bn != 0 {
		goto a
	}
	if Bm != 0 {
		goto az
	}
d2:
	Bo = Fn9249(m, e, b+1296, 127, b+236)
	a = m.M
	Bp = m.ExcPending
	if Bp != 0 {
		goto a
	}
	if Bo == 0 {
		goto az
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if 6 <= uint32(p3) {
		goto d3
	}
d4:
	Bv = Fn9242(m, e)
	a = m.M
	Bw = m.ExcPending
	if Bw != 0 {
		goto a
	}
	if Bv == 0 {
		goto d2
	}
az:
	Bx = *(*int32)(unsafe.Add(a, uint32(b)+236))
	gW = Bx
d5:
	if uint32(gW) < 10 {
		g0 = 0
		qo = gW
		goto d6
	}
	dn = b + 1296 | 9
aA:
	bB = dn + 1
	gX = int32(*(*int8)(unsafe.Add(a, uint32(dn))))
	p9 = gX & 255
	if p9 == 32 {
		dn = bB
		goto aA
	}
	if 4294967290 < uint32(gX-14) {
		dn = bB
		goto aA
	}
	qa = 1
	switch p9 - 43 {
	case 0:
		qb = qa
		goto aB
	default:
	case 2:
		goto d7
	}
	qc = bB - 1
	qd = gX
	qe = qa
d8:
	qf = 0
	qg = qd - 48
	if uint32(qg) <= 9 {
		goto d9
	}
	gZ = qf
ea:
	if qe != 0 {
		goto eb
	}
	qm = gZ
ec:
	ax = qm
ay:
	qn = 200
	if uint32(ax-qn) < uint32(qn) {
		goto ed
	}
	do = 403
	if ax == do {
		goto ee
	}
	BA = *(*int32)(unsafe.Add(a, uint32(b)+236))
	g0 = ax
	qo = BA
d6:
	if qo == 0 {
		goto ef
	}
eg:
	if g == 0 {
		goto aC
	}
	BC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if BC == 0 {
		goto aC
	}
	qp = 0
	Fn9239(m, l4, 9, 2, b+1296, g0, qp, qp)
	a = m.M
	BD = m.ExcPending
	if BD != 0 {
		goto a
	}
aC:
	g1 = g0
aD:
	g2 = gR
	bC = g1
aE:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dp == 0 {
		goto aF
	}
	qr = b + 1296 + dp
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(qr-1))))
	if BG != 10 {
		goto aF
	}
	g3 = dp - 1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g3
	if g3 == 0 {
		goto eh
	}
	BH = int32(*(*uint8)(unsafe.Add(a, uint32(qr-2))))
	if BH != 13 {
		S = g3
		goto Q
	}
	qs = dp - 2
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = qs
	S = qs
Q:
	bD = Fn9490(m, S&-8+24)
	a = m.M
	BM = m.ExcPending
	if BM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = S
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = g5
	*(*int64)(unsafe.Add(a, uint32(bD))) = 94489280513
	qt = bD + 16
	if S != 0 {
		goto ei
	}
ej:
	BN = 0
	*(*uint8)(unsafe.Add(a, uint32(S+qt))) = uint8(BN)
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bD
	BO = *(*int32)(unsafe.Add(a, uint32(l7)))
	BP = Fn11308(m, BO, b+240)
	a = m.M
	BQ = m.ExcPending
	if BQ != 0 {
		goto a
	}
	BR = Fn9242(m, e)
	a = m.M
	BS = m.ExcPending
	if BS != 0 {
		goto a
	}
	if BR != 0 {
		z = g5
		goto i
	}
	g6 = g5
ek:
	if g6 != 0 {
		goto el
	}
em:
	qu = 0
	k = Fn9249(m, e, qu, qu, b+240)
	a = m.M
	BU = m.ExcPending
	if BU != 0 {
		goto a
	}
	if k == 0 {
		z = k
		goto i
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch g7 - 10 {
	case 0:
		goto aG
	default:
	case 3:
		goto en
	}
	BX = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if BX == 0 {
		goto eo
	}
	qv = 0
ep:
	BY = Fn7567(m, l0, e, l4, l3, b+1448, k, b+240, bC, l7, b+1424)
	a = m.M
	BZ = m.ExcPending
	if BZ != 0 {
		goto a
	}
	if BY != 0 {
		goto aH
	}
	B0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1432)))
	if B0&1 == 0 {
		goto eq
	}
	B1 = Fn9235(m, e, 3)
	a = m.M
	B2 = m.ExcPending
	if B2 != 0 {
		goto a
	}
	rg = k
er:
	aK = rg
	aL = l2
	aM = l3
	aN = l4
	aO = l6
	aP = l7
	aQ = b
	aR = 0
	aS = R
	aT = c
	aU = g
	aV = B
j:
	dO = aK
	s = aL
	ip = aM
	aW = aN
	iq = aO
	bN = aP
	j = aQ
	h = aR
	ir = aS
	is = aT
	dP = aU
	it = aV
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+1264))
	if bO != 0 {
		goto es
	}
et:
	*(*int32)(unsafe.Add(a, uint32(j)+1268)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(j)+1448))
	if bP != 0 {
		goto eu
	}
ev:
	*(*int32)(unsafe.Add(a, uint32(j)+1452)) = 0
	if dO != 0 {
		goto ew
	}
ex:
	sj = *(*int32)(unsafe.Add(a, uint32(j)+1436))
	if sj != 0 {
		goto ey
	}
ez:
	Fn8081(m, is)
	a = m.M
	Eb = m.ExcPending
	if Eb != 0 {
		goto a
	}
	if h != 0 {
		goto eA
	}
	iF = 0
	sG = *(*int32)(unsafe.Add(a, uint32(j)+1424))
	if sG == iF {
		l = j
		n = iF
		goto b
	}
	Fn9157(m, sG)
	a = m.M
	Er = m.ExcPending
	if Er != 0 {
		goto a
	}
	l = j
	n = iF
	goto b
eB:
	Fn9443(m, J)
	a = m.M
	ud = m.ExcPending
	if ud != 0 {
		goto a
	}
	goto m
R:
	Fn8081(m, c)
	a = m.M
	uc = m.ExcPending
	if uc != 0 {
		goto a
	}
	l = b
	n = f
	goto b
eC:
	Fn9443(m, I)
	a = m.M
	ub = m.ExcPending
	if ub != 0 {
		goto a
	}
	goto R
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = sJ
	t2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jN = 0
	A = Fn9281(m, J+16, t2, l3, 2, jN, b+1272, l4, b+1292, jN)
	a = m.M
	t3 = m.ExcPending
	if t3 != 0 {
		goto a
	}
	if A != 0 {
		goto eD
	}
eE:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	if jO != 0 {
		goto eF
	}
eG:
	jQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if jQ&64 != 0 {
		goto m
	}
	ua = *(*int32)(unsafe.Add(a, uint32(J)))
	jR = ua - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = jR
	if jR != 0 {
		goto m
	}
	if jQ&128 == 0 {
		goto eB
	}
	Fn28045(m, J)
	a = m.M
	goto m
eH:
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+8)))
	if tX == 5 {
		goto eI
	}
	EN = Fn11654(m, a4)
	a = m.M
	tY = m.ExcPending
	if tY != 0 {
		goto a
	}
	dZ = EN
eJ:
	if base.F64_gt(dZ, float64(1.844674407370955e+13)) != 0 {
		goto eK
	}
	sI = base.I64_trunc_sat_f64_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = sI
	J = I
	jM = eq
	b2 = er
	g = 1
	am = es
	sJ = base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_sub(dZ, base.F64_convert_i64_s(sI)), float64(1e+06))))
	goto aJ
aK:
	Et = int64(*(*int32)(unsafe.Add(a, _consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Et
	J = jF
	jM = jG
	b2 = jH
	g = jJ
	am = jI
	sJ = 0
	goto aJ
aL:
	tR = *(*int32)(unsafe.Add(a, uint32(l0)))
	jC = *(*int32)(unsafe.Add(a, uint32(tR)+20))
	jD = 8437768
	tS = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	tT = Fn28022(m, jC)
	a = m.M
	jE = Fn11258(m, tS, jC, tT)
	a = m.M
	if jE == 0 {
		goto eL
	}
	tU = *(*int32)(unsafe.Add(a, uint32(jE)))
	tV = Fn28022(m, jD)
	a = m.M
	tW = Fn11258(m, tU, jD, tV)
	a = m.M
	a4 = tW
eM:
	if a4 != 0 {
		goto eH
	}
	jF = I
	jG = eq
	jH = er
	jI = es
	jJ = 1
	goto aK
aM:
	if l4 != 0 {
		I = em
		eq = en
		er = eo
		es = ep
		goto aL
	}
	jF = em
	jG = en
	jH = eo
	jI = ep
	jJ = 0
	goto aK
k:
	ju = 10
	jv = Fn28014(m, l1, ju)
	a = m.M
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(jv))))
	if tL == ju {
		goto eN
	}
	jw = 0
eO:
	if jw != 0 {
		goto aN
	}
	jx = 13
	jy = Fn28014(m, l1, jx)
	a = m.M
	tM = int32(*(*uint8)(unsafe.Add(a, uint32(jy))))
	if tM == jx {
		goto eP
	}
	jz = 0
eQ:
	if jz != 0 {
		goto aN
	}
	em = v
	en = 1
	eo = a2
	ep = a3
	goto aM
aO:
	tk = Fn28017(m, l2, 9227521)
	a = m.M
	ja = tk + l2
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(ja))))
	if tl != 0 {
		goto eR
	}
	jb = 0
eS:
	if jb != 0 {
		goto eT
	}
	ef = 0
	if l4 == ef {
		a1 = ef
		goto aP
	}
	jc = 8625734
	jd = 8727431
	to = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	tp = Fn28022(m, jc)
	a = m.M
	je = Fn11258(m, to, jc, tp)
	a = m.M
	if je == 0 {
		goto eU
	}
	tq = *(*int32)(unsafe.Add(a, uint32(je)))
	tr = Fn28022(m, jd)
	a = m.M
	ts = Fn11258(m, tq, jd, tr)
	a = m.M
	eg = ts
eV:
	if eg == 0 {
		a1 = ef
		goto aP
	}
	tt = Fn11668(m, eg)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto a
	}
	a1 = tt
aP:
	jf = *(*int32)(unsafe.Add(a, uint32(c)))
	tv = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	if tv != 5 {
		b0 = f
		goto S
	}
	jg = jf + 16
	jh = 8522850
	if jg == jh {
		goto eW
	}
	eh = jg
	ei = jh
	ji = 5
eX:
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+uint32(_consts[22]))))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(tx)+uint32(_consts[22]))))
	if jj == jk {
		goto eY
	}
	ek = jj - jk
aQ:
	if ek != 0 {
		b0 = f
		goto S
	}
	jm = 1
	ty = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ty != 0 {
		b0 = jm
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 443
	H = jm
aR:
	if l4 == 0 {
		goto p
	}
	tA = *(*int32)(unsafe.Add(a, uint32(l0)))
	jn = *(*int32)(unsafe.Add(a, uint32(tA)+20))
	jo = 8390224
	tB = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	tC = Fn28022(m, jn)
	a = m.M
	jp = Fn11258(m, tB, jn, tC)
	a = m.M
	if jp == 0 {
		goto eZ
	}
	tD = *(*int32)(unsafe.Add(a, uint32(jp)))
	tE = Fn28022(m, jo)
	a = m.M
	tF = Fn11258(m, tD, jo, tE)
	a = m.M
	b1 = tF
e0:
	if b1 == 0 {
		goto p
	}
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+8)))
	if tG != 6 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(b1)))
	tH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if tH == 0 {
		goto p
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if tI&64 == 0 {
		goto e1
	}
	jq = 1
	if a1 != 0 {
		v = W
		a2 = jq
		a3 = H
		goto k
	}
	jr = jq
e2:
	I = W
	eq = f
	er = jr
	es = H
	goto aL
bB:
	iR = d6 + 16
	iS = 8625734
	if iR == iS {
		goto e3
	}
	d7 = iR
	d8 = iS
	iT = 4
e4:
	s2 = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+uint32(_consts[22]))))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(s3)+uint32(_consts[22]))))
	if iU == iV {
		goto e5
	}
	ea = iU - iV
aS:
	if ea == 0 {
		goto aO
	}
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	s4 = *(*int32)(unsafe.Add(a, uint32(iX)+12))
	iY = iX
	iZ = s4
	goto bC
e3:
	ea = 0
	goto aS
e6:
	ea = 0
	goto aS
e5:
	d9 = 1
	iW = iT - d9
	if iW != 0 {
		d7 = d7 + d9
		d8 = d8 + d9
		iT = iW
		goto e4
	}
	goto e6
bD:
	i0 = iY + 16
	i1 = 8522850
	if i0 == i1 {
		goto e7
	}
	eb = i0
	ec = i1
	i2 = 5
e8:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(s5)+uint32(_consts[22]))))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(s6)+uint32(_consts[22]))))
	if i3 == i4 {
		goto e9
	}
	ee = i3 - i4
aT:
	if ee == 0 {
		goto aO
	}
	goto bE
e7:
	ee = 0
	goto aT
fa:
	ee = 0
	goto aT
e9:
	ed = 1
	i5 = i2 - ed
	if i5 != 0 {
		eb = eb + ed
		ec = ec + ed
		i2 = i5
		goto e8
	}
	goto fa
bH:
	i9 = 1
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(al)+4)))
	if ti&64 != 0 {
		v = al
		a2 = i9
		a3 = f
		goto k
	}
	tj = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = tj + 1
	v = al
	a2 = i9
	a3 = f
	goto k
bF:
	bZ = 0
	goto bG
eR:
	jb = ja
	goto eS
eT:
	Fn9222(m, l0, l4, l3, 36, 8525599, 0)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto a
	}
	Fn8081(m, c)
	a = m.M
	tn = m.ExcPending
	if tn != 0 {
		goto a
	}
	l = b
	n = f
	goto b
eU:
	eg = 0
	goto eV
S:
	tz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if tz != 0 {
		H = b0
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 80
	H = b0
	goto aR
eW:
	ek = 0
	goto aQ
fb:
	ek = 0
	goto aQ
eY:
	ej = 1
	jl = ji - ej
	if jl != 0 {
		eh = eh + ej
		ei = ei + ej
		ji = jl
		goto eX
	}
	goto fb
p:
	Es = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+228)) = Es
	if H != 0 {
		goto fc
	}
	js = 8630524
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = js
	jt = Fn11854(m, 0, 8953782, b+224)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto a
	}
	if a1 == 0 {
		em = jt
		en = f
		eo = f
		ep = H
		goto aM
	}
	v = jt
	a2 = f
	a3 = H
	goto k
eZ:
	b1 = 0
	goto e0
e1:
	el = 1
	tJ = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = tJ + el
	if a1 != 0 {
		v = W
		a2 = el
		a3 = H
		goto k
	}
	jr = el
	goto e2
fc:
	js = 8703260
	goto fd
aN:
	Fn9222(m, l0, l4, l3, 61, 8518545, 0)
	a = m.M
	tN = m.ExcPending
	if tN != 0 {
		goto a
	}
	Fn8081(m, c)
	a = m.M
	tO = m.ExcPending
	if tO != 0 {
		goto a
	}
	jA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if jA&64 != 0 {
		l = b
		n = f
		goto b
	}
	tP = *(*int32)(unsafe.Add(a, uint32(v)))
	jB = tP - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = jB
	if jB != 0 {
		l = b
		n = f
		goto b
	}
	if jA&128 != 0 {
		goto fe
	}
	Fn9443(m, v)
	a = m.M
	tQ = m.ExcPending
	if tQ != 0 {
		goto a
	}
	l = b
	n = f
	goto b
eN:
	jw = jv
	goto eO
eP:
	jz = jy
	goto eQ
fe:
	Fn28045(m, v)
	a = m.M
	l = b
	n = f
	goto b
eL:
	a4 = 0
	goto eM
eI:
	EM = *(*float64)(unsafe.Add(a, uint32(a4)))
	dZ = EM
	goto eJ
eK:
	Fn9222(m, l0, l4, l3, 64, 8431884, b+208)
	a = m.M
	tZ = m.ExcPending
	if tZ != 0 {
		goto a
	}
	jK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if jK&64 != 0 {
		goto R
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(I)))
	jL = t0 - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = jL
	if jL != 0 {
		goto R
	}
	if jK&128 == 0 {
		goto eC
	}
	Fn28045(m, I)
	a = m.M
	Fn8081(m, c)
	a = m.M
	t1 = m.ExcPending
	if t1 != 0 {
		goto a
	}
	l = b
	n = f
	goto b
eD:
	t4 = Fn9243(m, A, 4, 0, b+1272)
	a = m.M
	t5 = m.ExcPending
	if t5 != 0 {
		goto a
	}
	goto eE
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jO + 16
	Fn9222(m, l0, l4, l3, 60, 8580673, b+192)
	a = m.M
	t6 = m.ExcPending
	if t6 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1292))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+4)))
	if t7&64 != 0 {
		goto aU
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(b3)))
	jP = t8 - 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jP
	if jP != 0 {
		goto aU
	}
	Fn9443(m, b3)
	a = m.M
	t9 = m.ExcPending
	if t9 != 0 {
		goto a
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+1292)) = 0
	goto eG
bO:
	e = A
	goto J
bP:
	jT = 8703260
	jU = 8825010
	ue = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	uf = Fn28022(m, jT)
	a = m.M
	jV = Fn11258(m, ue, jT, uf)
	a = m.M
	if jV == 0 {
		goto ff
	}
	ug = *(*int32)(unsafe.Add(a, uint32(jV)))
	uh = Fn28022(m, jU)
	a = m.M
	ui = Fn11258(m, ug, jU, uh)
	a = m.M
	jW = ui
fg:
	if jW != 0 {
		et = f
		goto bV
	}
	goto bQ
ff:
	jW = 0
	goto fg
bR:
	jX = 6
	goto bS
bT:
	ul = *(*int32)(unsafe.Add(a, uint32(jY)+16))
	jZ = ul
	goto bU
bW:
	ew = 8
	goto bY
bZ:
	ut = Fn11745(m, b+1424, b6, 0)
	a = m.M
	uu = m.ExcPending
	if uu != 0 {
		goto a
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	uv = *(*int32)(unsafe.Add(a, uint32(j6)+12))
	j7 = uv
	j8 = j6
	goto b0
b1:
	j9 = 16
	base.MemoryCopy(m, j7+j8+j9, j5+j9, ex)
	goto b2
b3:
	ux = Fn11745(m, b+1424, b7, 0)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto a
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	kb = uz
	goto b4
b6:
	uE = Fn11745(m, b+1424, a5, 0)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto a
	}
	kj = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	uG = *(*int32)(unsafe.Add(a, uint32(kj)+12))
	kk = uG
	kl = kj
	goto b7
b8:
	base.MemoryCopy(m, kk+kl+16, kh+31, b9)
	goto b9
ca:
	uI = Fn11745(m, b+1424, eA, 0)
	a = m.M
	uJ = m.ExcPending
	if uJ != 0 {
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	uK = *(*int32)(unsafe.Add(a, uint32(kn)+12))
	ko = uK
	eB = kn
	goto cb
cc:
	a6 = 0
	goto cd
ce:
	kw = *(*int32)(unsafe.Add(a, uint32(a6)))
	uY = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	if uY == 0 {
		goto e
	}
	uZ = Fn7563(m, kw+16, b+1424)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto a
	}
	goto e
cf:
	eC = *(*int32)(unsafe.Add(a, uint32(a6)))
	kt = *(*int32)(unsafe.Add(a, uint32(eC)+20))
	if kt == 0 {
		goto e
	}
	uS = *(*int32)(unsafe.Add(a, uint32(eC)+8))
	uT = *(*int32)(unsafe.Add(a, uint32(eC)+16))
	ku = kt
	ca = uT
fh:
	uU = int32(*(*uint8)(unsafe.Add(a, uint32(ca+8))))
	if uU == 6 {
		goto fi
	}
fj:
	kv = ku - 1
	if kv != 0 {
		ku = kv
		ca = uS<<1&8 ^ 24 + ca
		goto fh
	}
	goto e
fi:
	uV = *(*int32)(unsafe.Add(a, uint32(ca)))
	uW = Fn7563(m, uV+16, b+1424)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	if uW == 0 {
		goto e
	}
	goto fj
cg:
	eF = 2
	goto ci
cj:
	a7 = kC
	K = A
	goto cm
ck:
	kD = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if kD != 0 {
		goto fk
	}
	kE = 0
fl:
	Fn9274(m, kE)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto a
	}
	goto cl
fk:
	u9 = *(*int32)(unsafe.Add(a, uint32(kD)+16))
	kE = u9
	goto fl
cn:
	e = 0
	goto J
co:
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+240)))
	if 13 < uint32(kH) {
		goto al
	}
	if int32(1)<<(uint(kH)%32)&9217 == 0 {
		goto al
	}
	goto cp
cq:
	vj = *(*int32)(unsafe.Add(a, uint32(kI)+16))
	kJ = vj
	goto cr
am:
	kK = 0
	Fn9222(m, l0, l4, l3, 56, 8390112, kK)
	a = m.M
	vo = m.ExcPending
	if vo != 0 {
		goto a
	}
	vp = Fn9235(m, K, 3)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto a
	}
	kL = kK
	goto cs
ct:
	Fn9274(m, kJ)
	a = m.M
	vr = m.ExcPending
	if vr != 0 {
		goto a
	}
	goto cu
aV:
	dO = se
	s = l2
	ip = l3
	aW = l4
	iq = l6
	bN = l7
	j = b
	h = 0
	ir = sf
	is = c
	dP = g
	it = sg
	goto aI
cv:
	kN = 0
	se = kN
	sf = kN
	sg = f
	goto aV
cw:
	vt = Fn9243(m, e, 5, 1, 0)
	a = m.M
	vu = m.ExcPending
	if vu != 0 {
		goto a
	}
	B = vt
	goto cx
cy:
	a8 = 0
	Fn9239(m, l4, 2, a8, a8, a8, a8, a8)
	a = m.M
	vx = m.ExcPending
	if vx != 0 {
		goto a
	}
	goto cz
cA:
	a9 = 0
	goto cB
cC:
	vE = *(*int32)(unsafe.Add(a, uint32(a9)))
	w = vE
	goto K
cD:
	cb = 0
	goto cE
L:
	eI = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if eI != 0 {
		goto fm
	}
	eK = an
fn:
	vR = Fn11745(m, b+1264, eK, 0)
	a = m.M
	vS = m.ExcPending
	if vS != 0 {
		goto a
	}
	kW = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	vT = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	eL = eK
	kX = kW
	kY = vT
fo:
	if an != 0 {
		goto fp
	}
fq:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(k0)+12)) = eL
	cc = eL + 1
	vU = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(vU) <= uint32(cc) {
		goto fr
	}
	k1 = k0
fs:
	vY = 32
	*(*uint8)(unsafe.Add(a, uint32(cc+k1+15))) = uint8(vY)
	eP = w
	Y = cc
	goto cK
cG:
	vP = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	if vP != 1145128264 {
		X = w
		goto g
	}
	goto L
cF:
	vN = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+16)))
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(ba+18))))
	if vN^17735|(vO^84) == 0 {
		goto L
	}
	X = w
	goto g
fm:
	kV = *(*int32)(unsafe.Add(a, uint32(eI)+12))
	eJ = kV + an
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(eJ) < uint32(vQ) {
		eL = eJ
		kX = eI
		kY = kV
		goto fo
	}
	eK = eJ
	goto fn
fp:
	kZ = 16
	base.MemoryCopy(m, kX+kY+kZ, ba+kZ, an)
	goto fq
fr:
	vV = Fn11745(m, b+1264, cc, 0)
	a = m.M
	vW = m.ExcPending
	if vW != 0 {
		goto a
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	k1 = vX
	goto fs
cH:
	eO = 4
	goto cJ
cL:
	eQ = Fn28022(m, l1)
	a = m.M
	ce = Y + eQ
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(v3) <= uint32(ce) {
		goto ft
	}
	k8 = Y
	k9 = cd
fu:
	if eQ == 0 {
		ck = ce
		goto M
	}
	base.MemoryCopy(m, k8+k9+16, l1, eQ)
	ck = ce
	goto M
ft:
	v4 = Fn11745(m, b+1264, ce, 0)
	a = m.M
	v5 = m.ExcPending
	if v5 != 0 {
		goto a
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	v6 = *(*int32)(unsafe.Add(a, uint32(k7)+12))
	k8 = v6
	k9 = k7
	goto fu
an:
	ch = Y + 1
	wb = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(wb) <= uint32(ch) {
		goto fv
	}
	le = cd
fw:
	wf = 47
	*(*uint8)(unsafe.Add(a, uint32(le+ch+15))) = uint8(wf)
	ci = ch
	goto ao
cM:
	v8 = Fn11745(m, b+1264, cg, 0)
	a = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	wa = *(*int32)(unsafe.Add(a, uint32(la)+12))
	lb = wa
	lc = la
	goto cN
fv:
	wc = Fn11745(m, b+1264, ch, 0)
	a = m.M
	wd = m.ExcPending
	if wd != 0 {
		goto a
	}
	we = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	le = we
	goto fw
cP:
	wi = Fn11745(m, b+1264, ao, 0)
	a = m.M
	wj = m.ExcPending
	if wj != 0 {
		goto a
	}
	wk = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	lf = wk
	goto cQ
cR:
	wn = Fn11745(m, b+1264, cj, 0)
	a = m.M
	wo = m.ExcPending
	if wo != 0 {
		goto a
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	wp = *(*int32)(unsafe.Add(a, uint32(li)+12))
	lj = wp
	lk = li
	goto cS
ap:
	lC = *(*int32)(unsafe.Add(a, uint32(eZ)+12))
	e0 = lC + 11
	wL = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(e0) < uint32(wL) {
		e2 = eZ
		lE = e0
		lF = lC
		goto cX
	}
	e1 = e0
	goto cW
cT:
	bb = 0
	goto cU
cV:
	if bc == 0 {
		goto fx
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	eU = lr + 6
	wv = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(eU) < uint32(wv) {
		lt = bc
		lu = eU
		lv = lr
		goto fy
	}
	eV = eU
fz:
	ww = Fn11745(m, b+1264, eV, 0)
	a = m.M
	wx = m.ExcPending
	if wx != 0 {
		goto a
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	wy = *(*int32)(unsafe.Add(a, uint32(ls)+12))
	lt = ls
	lu = eV
	lv = wy
fy:
	lw = lt + lv
	wz = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(lw)+20)) = uint16(wz)
	wA = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(lw)+16)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(wB)+12)) = lu
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+8)))
	if wC == 5 {
		goto fA
	}
	EP = Fn11654(m, bb)
	a = m.M
	wD = m.ExcPending
	if wD != 0 {
		goto a
	}
	sL = EP
fB:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = sL
	Fn11749(m, b+1264, 9102001, b+176)
	a = m.M
	wE = m.ExcPending
	if wE != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if eW == 0 {
		goto fC
	}
	lx = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	eX = lx + 2
	wF = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(eX) < uint32(wF) {
		lz = eW
		lA = eX
		lB = lx
		goto fD
	}
	eY = eX
fE:
	wG = Fn11745(m, b+1264, eY, 0)
	a = m.M
	wH = m.ExcPending
	if wH != 0 {
		goto a
	}
	ly = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	wI = *(*int32)(unsafe.Add(a, uint32(ly)+12))
	lz = ly
	lA = eY
	lB = wI
fD:
	wJ = 2573
	*(*uint16)(unsafe.Add(a, uint32(lz+lB)+16)) = uint16(wJ)
	wK = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(wK)+12)) = lA
	goto cY
fx:
	eV = 6
	goto fz
fA:
	EO = *(*float64)(unsafe.Add(a, uint32(bb)))
	sL = EO
	goto fB
fC:
	eY = 2
	goto fE
O:
	mO = 0
	Z = mO
	aa = mO
	goto N
cZ:
	bd = 0
	goto c0
c:
	if i == 0 {
		goto O
	}
	ma = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ma == 0 {
		goto fF
	}
	e9 = i + 16
	L = Fn9500(m, e9, ma)
	a = m.M
	xg = m.ExcPending
	if xg != 0 {
		goto a
	}
	xh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if xh&64 != 0 {
		goto fG
	}
	md = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(md) <= 1 {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = md - 1
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = Fn9490(m, aq&-8+24)
	a = m.M
	xl = m.ExcPending
	if xl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = 94489280513
	me = bi + 16
	if aq != 0 {
		goto fI
	}
fJ:
	xm = 0
	*(*uint8)(unsafe.Add(a, uint32(aq+me))) = uint8(xm)
	cp = aq
	q = bi
aW:
	d = q + 16
	if cp != 0 {
		goto fK
	}
fL:
	if l6&5 == 0 {
		goto fM
	}
fN:
	if uint32(l6) < 8 {
		goto aX
	}
	Fn7564(m, L, d, 8656429)
	a = m.M
	Fn7564(m, L, d, 8843308)
	a = m.M
	if b2 != 0 {
		goto aX
	}
	Fn7564(m, L, d, 8656403)
	a = m.M
aX:
	xp = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if xp == 0 {
		goto fO
	}
	t = L
fP:
	mg = 9158402
	cr = Fn28030(m, d, mg)
	a = m.M
	mh = base.B2i32(cr != 0)
	if d == cr {
		cu = mh
		goto q
	}
	if cr == 0 {
		cu = mh
		goto q
	}
	cs = cr
fQ:
	xr = int32(*(*uint8)(unsafe.Add(a, uint32(cs-1))))
	if xr != 10 {
		goto aY
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(cs-2))))
	if xs != 13 {
		goto aY
	}
	fa = 1
fR:
	mj = 9158344
	cv = Fn28030(m, d, mj)
	a = m.M
	mk = base.B2i32(cv != 0)
	if d == cv {
		cy = mk
		goto r
	}
	if cv == 0 {
		cy = mk
		goto r
	}
	cw = cv
fS:
	xt = int32(*(*uint8)(unsafe.Add(a, uint32(cw-1))))
	if xt != 10 {
		goto aZ
	}
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(cw-2))))
	if xu != 13 {
		goto aZ
	}
	mm = 1
fT:
	if mm != 0 {
		goto fU
	}
	fb = fa
fV:
	mn = 9158886
	cz = Fn28030(m, d, mn)
	a = m.M
	mo = base.B2i32(cz != 0)
	if d == cz {
		cC = mo
		goto s
	}
	if cz == 0 {
		cC = mo
		goto s
	}
	cA = cz
fW:
	xv = int32(*(*uint8)(unsafe.Add(a, uint32(cA-1))))
	if xv != 10 {
		goto a0
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(cA-2))))
	if xw != 13 {
		goto a0
	}
	mq = 1
fX:
	if mq != 0 {
		goto fY
	}
	fc = fb
fZ:
	mr = 9158840
	cD = Fn28030(m, d, mr)
	a = m.M
	ms = base.B2i32(cD != 0)
	if d == cD {
		cG = ms
		goto t
	}
	if cD == 0 {
		cG = ms
		goto t
	}
	cE = cD
f0:
	xx = int32(*(*uint8)(unsafe.Add(a, uint32(cE-1))))
	if xx != 10 {
		goto a1
	}
	xy = int32(*(*uint8)(unsafe.Add(a, uint32(cE-2))))
	if xy != 13 {
		goto a1
	}
	mu = 1
f1:
	if mu != 0 {
		goto f2
	}
	fd = fc
f3:
	mv = 9159022
	cH = Fn28030(m, d, mv)
	a = m.M
	mw = base.B2i32(cH != 0)
	if d == cH {
		cK = mw
		goto u
	}
	if cH == 0 {
		cK = mw
		goto u
	}
	cI = cH
f4:
	xz = int32(*(*uint8)(unsafe.Add(a, uint32(cI-1))))
	if xz != 10 {
		goto a2
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(cI-2))))
	if xA != 13 {
		goto a2
	}
	my = 1
f5:
	if my != 0 {
		goto f6
	}
	fe = fd
f7:
	mz = 9159203
	cL = Fn28030(m, d, mz)
	a = m.M
	mA = base.B2i32(cL != 0)
	if d == cL {
		cO = mA
		goto v
	}
	if cL == 0 {
		cO = mA
		goto v
	}
	cM = cL
f8:
	xB = int32(*(*uint8)(unsafe.Add(a, uint32(cM-1))))
	if xB != 10 {
		goto a3
	}
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(cM-2))))
	if xC != 13 {
		goto a3
	}
	mC = 1
f9:
	if mC != 0 {
		goto ga
	}
	ff = fe
gb:
	mD = 9158804
	cP = Fn28030(m, d, mD)
	a = m.M
	mE = base.B2i32(cP != 0)
	if d == cP {
		cS = mE
		goto w
	}
	if cP == 0 {
		cS = mE
		goto w
	}
	cQ = cP
gc:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(cQ-1))))
	if xD != 10 {
		goto a4
	}
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(cQ-2))))
	if xE != 13 {
		goto a4
	}
	mG = 1
gd:
	if mG != 0 {
		goto ge
	}
	N = ff
gf:
	if b2&am == 0 {
		u = q
		D = t
		x = N
		goto f
	}
	O = Fn28030(m, d, 9158834)
	a = m.M
	if O == 0 {
		u = q
		D = t
		x = N
		goto f
	}
	if O != d {
		goto gg
	}
gh:
	if uint32(O) <= uint32(d) {
		C = O
		goto a5
	}
	fg = O
gi:
	fh = fg - 1
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	if base.B2i32(mH != 32)&base.B2i32(mH != 9) != 0 {
		C = fg
		goto a5
	}
	if uint32(d) < uint32(fh) {
		fg = fh
		goto gi
	}
	C = q + 16
a5:
	cT = O + 20
	fi = O - q + t + 4
gj:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	if 13 < uint32(fj) {
		goto a6
	}
	if int32(1)<<(uint(fj)%32)&9217 == 0 {
		goto a6
	}
	fk = cT
	fl = fi
	mI = fj
gk:
	switch mI & 255 {
	case 0:
		goto gl
	default:
	case 10, 13:
		goto gm
	}
	xJ = Fn28022(m, fk)
	a = m.M
	mL = xJ + 1
	if mL == 0 {
		u = q
		D = t
		x = N
		goto f
	}
	base.MemoryCopy(m, t+(C-d), fl, mL)
	u = q
	D = t
	x = N
f:
	xL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if xL&64 != 0 {
		goto a7
	}
	xM = *(*int32)(unsafe.Add(a, uint32(u)))
	mN = xM - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = mN
	if mN != 0 {
		goto a7
	}
	Fn9443(m, u)
	a = m.M
	xN = m.ExcPending
	if xN != 0 {
		goto a
	}
a7:
	if x&4 != 0 {
		E = D
		r = x
		goto n
	}
	Z = D
	aa = x
	goto N
c1:
	l9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	xd = *(*int32)(unsafe.Add(a, uint32(l9)+12))
	if xd == 0 {
		goto O
	}
	xe = Fn7835(m, l9, 3)
	a = m.M
	xf = m.ExcPending
	if xf != 0 {
		goto a
	}
	i = xe
	goto c
c2:
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	lL = *(*int32)(unsafe.Add(a, uint32(e4)+20))
	if lL == 0 {
		goto gn
	}
	wW = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	wX = *(*int32)(unsafe.Add(a, uint32(e4)+16))
	cl = wX
	lM = lL
	be = 0
gp:
	wY = int32(*(*uint8)(unsafe.Add(a, uint32(cl+8))))
	if wY == 6 {
		goto gq
	}
	bf = be
gr:
	lY = lM - 1
	if lY != 0 {
		cl = cl + (wW<<1&8 ^ 24)
		lM = lY
		be = bf
		goto gp
	}
	if bf == 0 {
		goto gs
	}
	e8 = 0
	w8 = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*uint8)(unsafe.Add(a, uint32(bf+w8)+16)) = uint8(e8)
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if lZ == e8 {
		i = e8
		goto c
	}
	co = Fn7835(m, lZ, 3)
	a = m.M
	w9 = m.ExcPending
	if w9 != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if bg == 0 {
		i = co
		goto c
	}
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if xa&64 != 0 {
		i = co
		goto c
	}
	xb = *(*int32)(unsafe.Add(a, uint32(bg)))
	l8 = xb - 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = l8
	if l8 != 0 {
		i = co
		goto c
	}
	Fn9443(m, bg)
	a = m.M
	xc = m.ExcPending
	if xc != 0 {
		goto a
	}
	i = co
	goto c
gn:
	i = 0
	goto c
gq:
	lN = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(lN)+12))
	if be != 0 {
		goto gt
	}
	e6 = cm
gu:
	w0 = Fn11745(m, b+240, e6, 0)
	a = m.M
	w1 = m.ExcPending
	if w1 != 0 {
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b)+240))
	w2 = *(*int32)(unsafe.Add(a, uint32(lP)+12))
	cn = e6
	lQ = lP
	lR = w2
gv:
	if cm != 0 {
		goto gw
	}
gx:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(lT)+12)) = cn
	e7 = cn + 2
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(w3) <= uint32(e7) {
		goto gy
	}
	lV = lT
	lW = cn
gz:
	w7 = 2573
	*(*uint16)(unsafe.Add(a, uint32(lW+lV)+16)) = uint16(w7)
	lX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(lX)+12)) = e7
	bf = lX
	goto gr
gt:
	lO = *(*int32)(unsafe.Add(a, uint32(be)+12))
	e5 = lO + cm
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(e5) < uint32(wZ) {
		cn = e5
		lQ = be
		lR = lO
		goto gv
	}
	e6 = e5
	goto gu
gw:
	lS = 16
	base.MemoryCopy(m, lQ+lR+lS, lN+lS, cm)
	goto gx
gy:
	w4 = Fn11745(m, b+240, e7, 0)
	a = m.M
	w5 = m.ExcPending
	if w5 != 0 {
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	w6 = *(*int32)(unsafe.Add(a, uint32(lU)+12))
	lV = lU
	lW = w6
	goto gz
gs:
	i = 0
	goto c
fF:
	mb = 0
	u = i
	D = mb
	x = mb
	goto f
fG:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = Fn9490(m, ap&-8+24)
	a = m.M
	xi = m.ExcPending
	if xi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(bh))) = 94489280513
	mc = bh + 16
	if ap != 0 {
		goto gA
	}
gB:
	xj = 0
	*(*uint8)(unsafe.Add(a, uint32(ap+mc))) = uint8(xj)
	cp = ap
	q = bh
	goto aW
gA:
	base.MemoryCopy(m, mc, e9, ap)
	goto gB
fH:
	xk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = xk
	q = i
	goto aW
fI:
	base.MemoryCopy(m, me, e9, aq)
	goto fJ
fK:
	cq = d
gC:
	xn = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+uint32(_consts[22]))))
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(xo)
	mf = cq + 1
	if uint32(mf) < uint32(d+cp) {
		cq = mf
		goto gC
	}
	goto fL
fM:
	Fn7564(m, L, d, 8736163)
	a = m.M
	Fn7564(m, L, d, 8809573)
	a = m.M
	goto fN
fO:
	Fn9443(m, L)
	a = m.M
	xq = m.ExcPending
	if xq != 0 {
		goto a
	}
	t = 0
	goto fP
q:
	fa = cu
	goto fR
gD:
	cu = mi
	goto q
aY:
	ct = Fn28030(m, cs+1, mg)
	a = m.M
	mi = base.B2i32(ct != 0)
	if d == ct {
		cu = mi
		goto q
	}
	if ct != 0 {
		cs = ct
		goto fQ
	}
	goto gD
r:
	mm = cy
	goto fT
gE:
	cy = ml
	goto r
aZ:
	cx = Fn28030(m, cw+1, mj)
	a = m.M
	ml = base.B2i32(cx != 0)
	if d == cx {
		cy = ml
		goto r
	}
	if cx != 0 {
		cw = cx
		goto fS
	}
	goto gE
fU:
	fb = fa | 2
	goto fV
s:
	mq = cC
	goto fX
gF:
	cC = mp
	goto s
a0:
	cB = Fn28030(m, cA+1, mn)
	a = m.M
	mp = base.B2i32(cB != 0)
	if d == cB {
		cC = mp
		goto s
	}
	if cB != 0 {
		cA = cB
		goto fW
	}
	goto gF
fY:
	fc = fb | 8
	goto fZ
t:
	mu = cG
	goto f1
gG:
	cG = mt
	goto t
a1:
	cF = Fn28030(m, cE+1, mr)
	a = m.M
	mt = base.B2i32(cF != 0)
	if d == cF {
		cG = mt
		goto t
	}
	if cF != 0 {
		cE = cF
		goto f0
	}
	goto gG
f2:
	fd = fc | 4
	goto f3
u:
	my = cK
	goto f5
gH:
	cK = mx
	goto u
a2:
	cJ = Fn28030(m, cI+1, mv)
	a = m.M
	mx = base.B2i32(cJ != 0)
	if d == cJ {
		cK = mx
		goto u
	}
	if cJ != 0 {
		cI = cJ
		goto f4
	}
	goto gH
f6:
	fe = fd | 16
	goto f7
v:
	mC = cO
	goto f9
gI:
	cO = mB
	goto v
a3:
	cN = Fn28030(m, cM+1, mz)
	a = m.M
	mB = base.B2i32(cN != 0)
	if d == cN {
		cO = mB
		goto v
	}
	if cN != 0 {
		cM = cN
		goto f8
	}
	goto gI
ga:
	ff = fe | 32
	goto gb
w:
	mG = cS
	goto gd
gJ:
	cS = mF
	goto w
a4:
	cR = Fn28030(m, cQ+1, mD)
	a = m.M
	mF = base.B2i32(cR != 0)
	if d == cR {
		cS = mF
		goto w
	}
	if cR != 0 {
		cQ = cR
		goto gc
	}
	goto gJ
ge:
	N = ff | 64
	goto gf
gg:
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(O-1))))
	if xF != 10 {
		u = q
		D = t
		x = N
		goto f
	}
	goto gh
gK:
	Fn9443(m, t)
	a = m.M
	xK = m.ExcPending
	if xK != 0 {
		goto a
	}
	u = q
	D = 0
	x = N
	goto f
a6:
	mM = 1
	cT = cT + mM
	fi = fi + mM
	goto gj
gl:
	if d == C {
		goto gK
	}
	if uint32(C) <= uint32(d) {
		fo = C
		goto a8
	}
	fm = C
gL:
	fn = fm - 1
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	switch xH - 10 {
	case 0, 3:
		goto gM
	default:
		fo = fm
	}
a8:
	xI = 0
	*(*uint8)(unsafe.Add(a, uint32(t+(fo-d)))) = uint8(xI)
	u = q
	D = t
	x = N
	goto f
gm:
	mJ = 1
	mK = fk + mJ
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(mK))))
	fk = mK
	fl = fl + mJ
	mI = xG
	goto gk
gN:
	fo = q - C + C + 16
	goto a8
gM:
	if uint32(d) < uint32(fn) {
		fm = fn
		goto gL
	}
	goto gN
c3:
	fp = mQ
	bj = cU
	ab = cU
gO:
	fq = fp - 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fr == 43 {
		goto gP
	}
	if uint32(fq) < 2 {
		goto x
	}
	if fr != 37 {
		goto x
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	xQ = Fn27872(m, fs)
	a = m.M
	if xQ == 0 {
		goto x
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	xR = Fn27872(m, ft)
	a = m.M
	if xR == 0 {
		goto x
	}
	mR = 6
	mS = 9
	xS = int32(uint32(ft)>>(uint(mR)%32))*mS + (ft&15 | (int32(uint32(fs)>>(uint(mR)%32))*mS+fs)<<4)
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(xS)
	cV = fp - 3
	fu = ab + 2
a9:
	mT = 1
	mU = bj + mT
	if cV != 0 {
		fp = cV
		bj = mU
		ab = fu + mT
		goto gO
	}
	fv = mU
	goto c4
gP:
	xP = 32
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(xP)
	cV = fq
	fu = ab
	goto a9
x:
	*(*uint8)(unsafe.Add(a, uint32(bj))) = uint8(fr)
	cV = fq
	fu = ab
	goto a9
c5:
	mW = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	fx = mW + bk
	xU = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(fx) < uint32(xU) {
		fz = fx
		mY = fw
		mZ = mW
		goto c7
	}
	fy = fx
	goto c6
c8:
	m0 = 16
	base.MemoryCopy(m, mY+mZ+m0, mV+m0, bk)
	goto c9
da:
	xZ = Fn11745(m, b+240, bl, 0)
	a = m.M
	x0 = m.ExcPending
	if x0 != 0 {
		goto a
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	m2 = x1
	goto db
dc:
	cW = fA + 16
	m4 = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	if m4 != 0 {
		goto gQ
	}
	fH = cW
gR:
	x7 = 0
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(x7)
	bn = fH - cW
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(m9)+12)) = bn
	fI = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if fI != 0 {
		goto gS
	}
	fK = bn
gT:
	x9 = Fn11745(m, b+240, fK, 0)
	a = m.M
	ya = m.ExcPending
	if ya != 0 {
		goto a
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+240))
	yb = *(*int32)(unsafe.Add(a, uint32(nb)+12))
	fL = fK
	nc = nb
	nd = yb
gU:
	if bn != 0 {
		goto gV
	}
gW:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(nf)+12)) = fL
	ng = fL
	nh = nf
	goto dd
gQ:
	fB = m4
	bm = cW
	ac = cW
gX:
	fC = fB - 1
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if fD == 43 {
		goto gY
	}
	if uint32(fC) < 2 {
		goto y
	}
	if fD != 37 {
		goto y
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	x4 = Fn27872(m, fE)
	a = m.M
	if x4 == 0 {
		goto y
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	x5 = Fn27872(m, fF)
	a = m.M
	if x5 == 0 {
		goto y
	}
	m5 = 6
	m6 = 9
	x6 = int32(uint32(fF)>>(uint(m5)%32))*m6 + (fF&15 | (int32(uint32(fE)>>(uint(m5)%32))*m6+fE)<<4)
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(x6)
	cX = fB - 3
	fG = ac + 2
ba:
	m7 = 1
	m8 = bm + m7
	if cX != 0 {
		fB = cX
		bm = m8
		ac = fG + m7
		goto gX
	}
	fH = m8
	goto gR
gY:
	x3 = 32
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(x3)
	cX = fC
	fG = ac
	goto ba
y:
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(fD)
	cX = fC
	fG = ac
	goto ba
gS:
	na = *(*int32)(unsafe.Add(a, uint32(fI)+12))
	fJ = na + bn
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if uint32(fJ) < uint32(x8) {
		fL = fJ
		nc = fI
		nd = na
		goto gU
	}
	fK = fJ
	goto gT
gV:
	ne = 16
	base.MemoryCopy(m, nc+nd+ne, m9+ne, bn)
	goto gW
de:
	cY = y
	goto df
aq:
	ar = Fn9490(m, P&-8+24)
	a = m.M
	yi = m.ExcPending
	if yi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = P
	*(*int64)(unsafe.Add(a, uint32(ar))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = 0
	ni = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(P) < uint32(ni) {
		goto gZ
	}
	nj = ni
g0:
	nk = nj + 1
	if nk != 0 {
		goto g1
	}
g2:
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if yj&64 != 0 {
		fM = ar
		goto ar
	}
	yk = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = yk - 1
	fM = ar
	goto ar
gZ:
	nj = P
	goto g0
g1:
	nl = 16
	base.MemoryCopy(m, ar+nl, y+nl, nk)
	goto g2
dg:
	fP = 21
	goto di
dj:
	yr = Fn11745(m, b+1264, bq, 0)
	a = m.M
	ys = m.ExcPending
	if ys != 0 {
		goto a
	}
	nr = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yt = *(*int32)(unsafe.Add(a, uint32(nr)+12))
	ns = nr
	nt = yt
	goto dk
dl:
	nu = 16
	base.MemoryCopy(m, ns+nt+nu, bp+nu, fR)
	goto dm
dn:
	yv = Fn11745(m, b+1264, fS, 0)
	a = m.M
	yw = m.ExcPending
	if yw != 0 {
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yx = *(*int32)(unsafe.Add(a, uint32(nw)+12))
	nx = nw
	ny = yx
	goto do
dp:
	Fn28045(m, bp)
	a = m.M
	E = Z
	r = aa
	goto n
dq:
	fV = 6
	goto ds
dt:
	fY = 2
	goto dv
dw:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if fZ == 0 {
		goto g3
	}
	nL = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f0 = nL + 6
	yU = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(f0) < uint32(yU) {
		nN = fZ
		c1 = f0
		nO = nL
		goto g4
	}
	f1 = f0
g5:
	yV = Fn11745(m, b+1264, f1, 0)
	a = m.M
	yW = m.ExcPending
	if yW != 0 {
		goto a
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	yX = *(*int32)(unsafe.Add(a, uint32(nM)+12))
	nN = nM
	c1 = f1
	nO = yX
g4:
	nP = nN + nO
	yY = int32(*(*uint16)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(nP)+20)) = uint16(yY)
	yZ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(nP)+16)) = yZ
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(nQ)+12)) = c1
	nR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	Q = f2 + c1
	y0 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(y0) <= uint32(Q) {
		goto g6
	}
	nT = c1
	nU = nQ
g7:
	if f2 != 0 {
		goto g8
	}
g9:
	as = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = Q
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am != 0 {
		goto ha
	}
	if c2 == 0 {
		at = Q
		bs = as
		goto z
	}
	if c2 == 80 {
		at = Q
		bs = as
		goto z
	}
hb:
	c3 = Q + 1
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(y4) <= uint32(c3) {
		goto hc
	}
	nW = as
hd:
	y8 = 58
	*(*uint8)(unsafe.Add(a, uint32(c3+nW+15))) = uint8(y8)
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(f3)+12)) = c3
	y9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(nX)
	c4 = y9
	f4 = b + 240
	nY = nX
he:
	nZ = 10
	n0 = base.I32_div_u_s(c4, nZ)
	za = c4 - n0*nZ | 48
	*(*uint8)(unsafe.Add(a, uint32(f4+30))) = uint8(za)
	n1 = 1
	n2 = f4 - n1
	c5 = nY + n1
	if 9 < uint32(c4) {
		c4 = n0
		f4 = n2
		nY = c5
		goto he
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	c6 = n3 + c5
	zb = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(zb) <= uint32(c6) {
		goto hf
	}
	n5 = n3
	n6 = f3
hg:
	if c5 != 0 {
		goto hh
	}
hi:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(n7)+12)) = c6
	at = c6
	bs = n7
z:
	f5 = at + 2
	zf = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(zf) <= uint32(f5) {
		goto hj
	}
	n9 = bs
	oa = at
hk:
	zj = 2573
	*(*uint16)(unsafe.Add(a, uint32(oa+n9)+16)) = uint16(zj)
	zk = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(zk)+12)) = f5
	goto dx
g3:
	f1 = 6
	goto g5
g6:
	y1 = Fn11745(m, b+1264, Q, 0)
	a = m.M
	y2 = m.ExcPending
	if y2 != 0 {
		goto a
	}
	nS = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	y3 = *(*int32)(unsafe.Add(a, uint32(nS)+12))
	nT = y3
	nU = nS
	goto g7
g8:
	nV = 16
	base.MemoryCopy(m, nT+nU+nV, nR+nV, f2)
	goto g9
ha:
	if c2 == 0 {
		at = Q
		bs = as
		goto z
	}
	if c2 != 443 {
		goto hb
	}
	at = Q
	bs = as
	goto z
hc:
	y5 = Fn11745(m, b+1264, c3, 0)
	a = m.M
	y6 = m.ExcPending
	if y6 != 0 {
		goto a
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	nW = y7
	goto hd
hf:
	zc = Fn11745(m, b+1264, c6, 0)
	a = m.M
	zd = m.ExcPending
	if zd != 0 {
		goto a
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	ze = *(*int32)(unsafe.Add(a, uint32(n4)+12))
	n5 = ze
	n6 = n4
	goto hg
hh:
	base.MemoryCopy(m, n5+n6+16, n2+31, c5)
	goto hi
hj:
	zg = Fn11745(m, b+1264, f5, 0)
	a = m.M
	zh = m.ExcPending
	if zh != 0 {
		goto a
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	zi = *(*int32)(unsafe.Add(a, uint32(n8)+12))
	n9 = n8
	oa = zi
	goto hk
dy:
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if f6 == 0 {
		goto hl
	}
	ob = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	f7 = ob + 19
	zl = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(f7) < uint32(zl) {
		f9 = f6
		od = f7
		oe = ob
		goto hm
	}
	f8 = f7
hn:
	zm = Fn11745(m, b+1264, f8, 0)
	a = m.M
	zn = m.ExcPending
	if zn != 0 {
		goto a
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	zo = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	f9 = oc
	od = f8
	oe = zo
hm:
	*(*int32)(unsafe.Add(a, uint32(f9)+12)) = od
	ga = f9 + oe
	zp = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(ga)+31)) = zp
	Ez = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(ga)+24)) = Ez
	EA = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(ga)+16)) = EA
	goto dz
hl:
	f8 = 19
	goto hn
dA:
	c7 = 0
	goto dB
dD:
	ge = 12
	goto dF
dG:
	gi = 2
	goto dI
dJ:
	gj = 0
	if g&(base.B2i32(r&16 == gj)&base.B2i32(ot != gj)) == gj {
		goto A
	}
	ou = 8625734
	ov = 8460466
	zJ = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	zK = Fn28022(m, ou)
	a = m.M
	ow = Fn11258(m, zJ, ou, zK)
	a = m.M
	if ow == 0 {
		goto ho
	}
	zL = *(*int32)(unsafe.Add(a, uint32(ow)))
	zM = Fn28022(m, ov)
	a = m.M
	zN = Fn11258(m, zL, ov, zM)
	a = m.M
	bt = zN
hp:
	if bt == 0 {
		goto A
	}
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+8)))
	if zO != 6 {
		goto A
	}
	zP = *(*int32)(unsafe.Add(a, uint32(bt)))
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+12))
	if zQ == 0 {
		goto A
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gk == 0 {
		goto hq
	}
	ox = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	gl = ox + 16
	zR = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gl) < uint32(zR) {
		oz = gl
		oA = ox
		bu = gk
		goto hr
	}
	gm = gl
hs:
	zS = Fn11745(m, b+1264, gm, 0)
	a = m.M
	zT = m.ExcPending
	if zT != 0 {
		goto a
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	zU = *(*int32)(unsafe.Add(a, uint32(oy)+12))
	oz = gm
	oA = zU
	bu = oy
hr:
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = oz
	oB = 0
	oC = oA + bu
	EC = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(oC)+24)) = EC
	ED = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(oC)+16)) = ED
	zV = *(*int32)(unsafe.Add(a, uint32(bt)))
	zW = *(*int32)(unsafe.Add(a, uint32(zV)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(oB)
	c8 = zW
	gn = b + 240
	oD = oB
ht:
	oE = 10
	oF = base.I32_div_u_s(c8, oE)
	zX = c8 - oF*oE | 48
	*(*uint8)(unsafe.Add(a, uint32(gn+30))) = uint8(zX)
	oG = 1
	oH = gn - oG
	c9 = oD + oG
	if 9 < uint32(c8) {
		c8 = oF
		gn = oH
		oD = c9
		goto ht
	}
	oI = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	bv = oI + c9
	zY = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(zY) <= uint32(bv) {
		goto hu
	}
	oK = oI
	oL = bu
hv:
	if c9 != 0 {
		goto hw
	}
hx:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(oM)+12)) = bv
	da = bv + 2
	z2 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(z2) <= uint32(da) {
		goto hy
	}
	oO = oM
	oP = bv
hz:
	z6 = 2573
	*(*uint16)(unsafe.Add(a, uint32(oO+oP)+16)) = uint16(z6)
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(oQ)+12)) = da
	z7 = Fn28022(m, E)
	a = m.M
	db = z7
	gr = da
	oR = oQ
	gs = r | 16
hA:
	gt = db + gr
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gt) < uint32(z9) {
		dc = gt
		gv = db
		oV = gr
		oW = oR
		oX = gs
		goto hB
	}
	gu = gt
	oS = db
	oT = gs
hC:
	Aa = Fn11745(m, b+1264, gu, 0)
	a = m.M
	Ab = m.ExcPending
	if Ab != 0 {
		goto a
	}
	oU = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	Ac = *(*int32)(unsafe.Add(a, uint32(oU)+12))
	dc = gu
	gv = oS
	oV = Ac
	oW = oU
	oX = oT
hB:
	if gv != 0 {
		goto hD
	}
hE:
	oY = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(oY)+12)) = dc
	gw = dc + 2
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(Ad) <= uint32(gw) {
		goto hF
	}
	o0 = oY
	o1 = dc
hG:
	Ah = 2573
	*(*uint16)(unsafe.Add(a, uint32(o1+o0)+16)) = uint16(Ah)
	Ai = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(Ai)+12)) = gw
	Fn9443(m, E)
	a = m.M
	Aj = m.ExcPending
	if Aj != 0 {
		goto a
	}
	gx = oX
	goto dK
A:
	gp = Fn28022(m, E)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gq == 0 {
		goto hH
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	db = gp
	gr = z8
	oR = gq
	gs = r
	goto hA
ho:
	bt = 0
	goto hp
hq:
	gm = 16
	goto hs
hu:
	zZ = Fn11745(m, b+1264, bv, 0)
	a = m.M
	z0 = m.ExcPending
	if z0 != 0 {
		goto a
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	z1 = *(*int32)(unsafe.Add(a, uint32(oJ)+12))
	oK = z1
	oL = oJ
	goto hv
hw:
	base.MemoryCopy(m, oK+oL+16, oH+31, c9)
	goto hx
hy:
	z3 = Fn11745(m, b+1264, da, 0)
	a = m.M
	z4 = m.ExcPending
	if z4 != 0 {
		goto a
	}
	oN = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	z5 = *(*int32)(unsafe.Add(a, uint32(oN)+12))
	oO = oN
	oP = z5
	goto hz
hH:
	gu = gp
	oS = gp
	oT = r
	goto hC
hD:
	base.MemoryCopy(m, oV+oW+16, E, gv)
	goto hE
hF:
	Ae = Fn11745(m, b+1264, gw, 0)
	a = m.M
	Af = m.ExcPending
	if Af != 0 {
		goto a
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	Ag = *(*int32)(unsafe.Add(a, uint32(oZ)+12))
	o0 = oZ
	o1 = Ag
	goto hG
o:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	if gI == 0 {
		goto hI
	}
	pG = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	gJ = pG + 2
	AY = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gJ) < uint32(AY) {
		pI = gJ
		pJ = gI
		pK = pG
		goto hJ
	}
	gK = gJ
hK:
	AZ = Fn11745(m, b+1264, gK, 0)
	a = m.M
	A0 = m.ExcPending
	if A0 != 0 {
		goto a
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	A1 = *(*int32)(unsafe.Add(a, uint32(pH)+12))
	pI = gK
	pJ = pH
	pK = A1
hJ:
	A2 = 2573
	*(*uint16)(unsafe.Add(a, uint32(pJ+pK)+16)) = uint16(A2)
	dj = pI
	goto av
dL:
	au = 0
	goto dM
dN:
	if dd != 0 {
		goto hL
	}
	gz = o6
hM:
	At = Fn11745(m, b+1264, gz, 0)
	a = m.M
	Au = m.ExcPending
	if Au != 0 {
		goto a
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	Av = *(*int32)(unsafe.Add(a, uint32(o8)+12))
	o9 = gz
	pa = Av
	bw = o8
hN:
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = o9
	pb = 0
	pc = pa + bw
	EE = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(pc)+24)) = EE
	EF = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(pc)+16)) = EF
	Aw = *(*int32)(unsafe.Add(a, uint32(au)))
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+271)) = uint8(pb)
	de = Ax
	gA = b + 240
	pd = pb
hO:
	pe = 10
	pf = base.I32_div_u_s(de, pe)
	Ay = de - pf*pe | 48
	*(*uint8)(unsafe.Add(a, uint32(gA+30))) = uint8(Ay)
	pg = 1
	ph = gA - pg
	df = pd + pg
	if 9 < uint32(de) {
		de = pf
		gA = ph
		pd = df
		goto hO
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	bx = pi + df
	Az = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(Az) <= uint32(bx) {
		goto hP
	}
	pk = pi
	pl = bw
hQ:
	if df != 0 {
		goto hR
	}
hS:
	pm = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(pm)+12)) = bx
	gB = bx + 2
	AD = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(AD) <= uint32(gB) {
		goto hT
	}
	po = pm
	pp = bx
hU:
	AH = 2573
	*(*uint16)(unsafe.Add(a, uint32(po+pp)+16)) = uint16(AH)
	pq = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	*(*int32)(unsafe.Add(a, uint32(pq)+12)) = gB
	by = pq
	goto dO
hL:
	o7 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	gy = o7 + 16
	As = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gy) < uint32(As) {
		o9 = gy
		pa = o7
		bw = dd
		goto hN
	}
	gz = gy
	goto hM
hP:
	AA = Fn11745(m, b+1264, bx, 0)
	a = m.M
	AB = m.ExcPending
	if AB != 0 {
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	AC = *(*int32)(unsafe.Add(a, uint32(pj)+12))
	pk = AC
	pl = pj
	goto hQ
hR:
	base.MemoryCopy(m, pk+pl+16, ph+31, df)
	goto hS
hT:
	AE = Fn11745(m, b+1264, gB, 0)
	a = m.M
	AF = m.ExcPending
	if AF != 0 {
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	AG = *(*int32)(unsafe.Add(a, uint32(pn)+12))
	po = pn
	pp = AG
	goto hU
dP:
	if by == 0 {
		goto hV
	}
	pr = *(*int32)(unsafe.Add(a, uint32(by)+12))
	gC = pr + 49
	AI = *(*int32)(unsafe.Add(a, uint32(b)+1268))
	if uint32(gC) < uint32(AI) {
		pt = gC
		pu = pr
		gE = by
		goto hW
	}
	gD = gC
hX:
	AJ = Fn11745(m, b+1264, gD, 0)
	a = m.M
	AK = m.ExcPending
	if AK != 0 {
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	AL = *(*int32)(unsafe.Add(a, uint32(ps)+12))
	pt = gD
	pu = AL
	gE = ps
hW:
	*(*int32)(unsafe.Add(a, uint32(gE)+12)) = pt
	ad = pu + gE
	AM = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	*(*uint8)(unsafe.Add(a, uint32(ad)+64)) = uint8(AM)
	EG = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(ad)+56)) = EG
	EH = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(ad)+48)) = EH
	EI = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(ad)+40)) = EI
	EJ = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(ad)+32)) = EJ
	EK = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = EK
	EL = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = EL
	pv = 0
	Fn9220(m, l0, l4, l3, 8, pv, 63, 8934904, pv)
	a = m.M
	AN = m.ExcPending
	if AN != 0 {
		goto a
	}
	AO = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	dg = AO
	goto dQ
hV:
	gD = 49
	goto hX
dR:
	gG = 2
	goto dT
dU:
	AV = Fn11745(m, b+1264, di, 0)
	a = m.M
	AW = m.ExcPending
	if AW != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+1264))
	AX = *(*int32)(unsafe.Add(a, uint32(pC)+12))
	pD = AX
	pE = pC
	goto dV
hI:
	gK = 2
	goto hK
dW:
	A6 = Fn11261(m)
	a = m.M
	A7 = m.ExcPending
	if A7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l7))) = A6
	goto dX
T:
	D0 = Fn9235(m, e, 3)
	a = m.M
	D1 = m.ExcPending
	if D1 != 0 {
		goto a
	}
	sd = 0
	Fn9222(m, l0, l4, l3, 62, io, sd)
	a = m.M
	D2 = m.ExcPending
	if D2 != 0 {
		goto a
	}
	aK = k
	aL = l2
	aM = l3
	aN = l4
	aO = l6
	aP = l7
	aQ = b
	aR = sd
	aS = R
	aT = c
	aU = g
	aV = B
	goto j
bb:
	T = 0
	Df = Fn28022(m, hw)
	a = m.M
	p = Fn8080(m, bY, hw, Df)
	a = m.M
	Dg = m.ExcPending
	if Dg != 0 {
		goto a
	}
	if p == 0 {
		goto hY
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)))
	if hx == 0 {
		F = T
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	if hy == 0 {
		F = T
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	Dj = *(*int32)(unsafe.Add(a, uint32(hx)+12))
	if af != Dj {
		F = T
		goto d
	}
	rj = 16
	rk = hx + rj
	rl = hy + rj
	if rk == rl {
		goto hZ
	}
	if af == 0 {
		goto bc
	}
	hz = rk
	hA = rl
	rm = af
h0:
	Dk = int32(*(*uint8)(unsafe.Add(a, uint32(hz))))
	rn = int32(*(*uint8)(unsafe.Add(a, uint32(Dk)+uint32(_consts[22]))))
	Dl = int32(*(*uint8)(unsafe.Add(a, uint32(hA))))
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(Dl)+uint32(_consts[22]))))
	if rn == ro {
		goto h1
	}
	hC = rn - ro
bd:
	if hC != 0 {
		F = T
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if hD == 0 {
		F = T
		goto d
	}
	hE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if hE == 0 {
		F = T
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	Dm = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	if ag != Dm {
		F = T
		goto d
	}
	rq = 16
	rr = hD + rq
	rs = hE + rq
	if rr == rs {
		goto h2
	}
	if ag == 0 {
		goto be
	}
	hF = rr
	hG = rs
	rt = ag
h3:
	Dn = int32(*(*uint8)(unsafe.Add(a, uint32(hF))))
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(Dn)+uint32(_consts[22]))))
	Do = int32(*(*uint8)(unsafe.Add(a, uint32(hG))))
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(Do)+uint32(_consts[22]))))
	if ru == rv {
		goto h4
	}
	hI = ru - rv
bf:
	if hI != 0 {
		F = T
		goto d
	}
	rx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am != 0 {
		goto h5
	}
	hJ = 80
h6:
	if rx != 0 {
		goto h7
	}
	ry = hJ
h8:
	rz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if rz != 0 {
		goto h9
	}
	rA = hJ
ia:
	F = base.B2i32(ry == rA)
d:
	Fn8081(m, c)
	a = m.M
	Dp = m.ExcPending
	if Dp != 0 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+240))
	rB = 9215595
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if rC != 0 {
		goto ib
	}
	rF = rB
ic:
	dE = rF
	dF = 0
U:
	Ds = Fn27873(m, dF)
	a = m.M
	Dt = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	Du = Fn27873(m, Dt)
	a = m.M
	if Ds-Du == 0 {
		goto id
	}
ie:
	hS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if hS == 0 {
		goto V
	}
	dI = hS + 16
	rL = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	if rL != 0 {
		goto ig
	}
	hZ = dI
ih:
	DE = 0
	*(*uint8)(unsafe.Add(a, uint32(hZ))) = uint8(DE)
	h0 = hZ - dI
	rQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(rQ)+12)) = h0
	if h0 == 0 {
		goto V
	}
	rR = rQ + 16
	h1 = rR
ii:
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	if base.B2i32(rS == 127)|base.B2i32(uint32(rS) < 32) == 0 {
		goto ij
	}
	DF = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DF
	Fn9222(m, l0, l4, l3, 61, 8580388, b+80)
	a = m.M
	DG = m.ExcPending
	if DG != 0 {
		goto a
	}
	bL = p
	bM = 0
B:
	DY = *(*int32)(unsafe.Add(a, uint32(b)+240))
	Fn9443(m, DY)
	a = m.M
	DZ = m.ExcPending
	if DZ != 0 {
		goto a
	}
	dO = z
	s = l2
	ip = l3
	aW = l4
	iq = l6
	bN = l7
	j = b
	h = bM
	ir = R
	is = bL
	dP = g
	it = B
	goto aI
bg:
	Dc = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn9443(m, Dc)
	a = m.M
	Dd = m.ExcPending
	if Dd != 0 {
		goto a
	}
	De = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hw = De
	goto bb
bh:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C8 = *(*int32)(unsafe.Add(a, uint32(c)))
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C9
	ri = 16
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C8 + ri
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C7 + ri
	Da = Fn11852(m, b+240, 0, 8559137, b+96)
	a = m.M
	Db = m.ExcPending
	if Db != 0 {
		goto a
	}
	goto bg
aw:
	C4 = Fn9235(m, e, 3)
	a = m.M
	C5 = m.ExcPending
	if C5 != 0 {
		goto a
	}
	rh = 0
	Fn9222(m, l0, l4, l3, 60, 9290974, rh)
	a = m.M
	C6 = m.ExcPending
	if C6 != 0 {
		goto a
	}
	se = rh
	sf = R
	sg = B
	goto aV
dY:
	dk = b + 1296 | 9
bi:
	bz = dk + 1
	gM = int32(*(*int8)(unsafe.Add(a, uint32(dk))))
	pM = gM & 255
	if pM == 32 {
		dk = bz
		goto bi
	}
	if 4294967290 < uint32(gM-14) {
		dk = bz
		goto bi
	}
	pN = 1
	switch pM - 43 {
	case 0:
		pO = pN
		goto bj
	default:
	case 2:
		goto ik
	}
	pP = bz - 1
	pQ = gM
	pR = pN
il:
	pS = 0
	pT = pQ - 48
	if uint32(pT) <= 9 {
		goto im
	}
	gO = pS
in:
	if pR != 0 {
		goto io
	}
	pZ = gO
ip:
	bA = pZ
	goto dZ
bj:
	Bd = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	pP = bz
	pQ = Bd
	pR = pO
	goto il
ik:
	pO = 0
	goto bj
im:
	gN = pP + 1
	pU = pT
	pV = pS
iq:
	pW = 10
	pX = pV*pW - pU
	Be = int32(*(*int8)(unsafe.Add(a, uint32(gN))))
	pY = Be - 48
	if uint32(pY) < uint32(pW) {
		gN = gN + 1
		pU = pY
		pV = pX
		goto iq
	}
	gO = pX
	goto in
io:
	pZ = 0 - gO
	goto ip
d0:
	gP = 0
	goto d1
ee:
	if g == 0 {
		g1 = do
		goto aD
	}
	BE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if BE == 0 {
		g2 = gR
		bC = do
		goto aE
	}
	qq = 0
	Fn9239(m, l4, 10, 2, b+1296, 403, qq, qq)
	a = m.M
	BF = m.ExcPending
	if BF != 0 {
		goto a
	}
	g1 = do
	goto aD
d3:
	p4 = 9205735
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1296))))
	if p5 != 0 {
		goto ir
	}
	p8 = p4
is:
	dl = p8
	dm = 0
W:
	Bs = Fn27873(m, dm)
	a = m.M
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	Bu = Fn27873(m, Bt)
	a = m.M
	if Bs-Bu == 0 {
		gW = p3
		goto d5
	}
	goto d4
ir:
	gS = b + 1297
	av = p4
	gT = 5
	aw = p5
it:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gU == 0 {
		dl = av
		dm = aw
		goto W
	}
	if gT == 0 {
		dl = av
		dm = aw
		goto W
	}
	if aw != gU {
		goto iu
	}
iv:
	gV = 1
	p6 = av + gV
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	if p7 != 0 {
		gS = gS + gV
		av = p6
		gT = gT - gV
		aw = p7
		goto it
	}
	p8 = p6
	goto is
iu:
	Bq = Fn27873(m, aw)
	a = m.M
	Br = Fn27873(m, gU)
	a = m.M
	if Bq != Br {
		dl = av
		dm = aw
		goto W
	}
	goto iv
aB:
	By = int32(*(*int8)(unsafe.Add(a, uint32(bB))))
	qc = bB
	qd = By
	qe = qb
	goto d8
d7:
	qb = 0
	goto aB
d9:
	gY = qc + 1
	qh = qg
	qi = qf
iw:
	qj = 10
	qk = qi*qj - qh
	Bz = int32(*(*int8)(unsafe.Add(a, uint32(gY))))
	ql = Bz - 48
	if uint32(ql) < uint32(qj) {
		gY = gY + 1
		qh = ql
		qi = qk
		goto iw
	}
	gZ = qk
	goto ea
eb:
	qm = 0 - gZ
	goto ec
ed:
	g2 = 1
	bC = ax
	goto aE
ef:
	BB = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1296)) = uint8(BB)
	goto eg
aF:
	g4 = 0
	BI = Fn9249(m, e, g4, g4, g4)
	a = m.M
	BJ = m.ExcPending
	if BJ != 0 {
		goto a
	}
	Fn9443(m, BI)
	a = m.M
	BK = m.ExcPending
	if BK != 0 {
		goto a
	}
	BL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	S = BL
	goto Q
eh:
	S = 0
	goto Q
ei:
	base.MemoryCopy(m, qt, b+1296, S)
	goto ej
i:
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if Cc != 0 {
		goto ix
	}
iy:
	if g2&1 != 0 {
		goto iz
	}
	Ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1433)))
	if Ch != 1 {
		aK = z
		aL = l2
		aM = l3
		aN = l4
		aO = l6
		aP = l7
		aQ = b
		aR = e
		aS = R
		aT = c
		aU = g
		aV = B
		goto j
	}
iA:
	if gR&base.B2i32(eP < 2) != 0 {
		aK = z
		aL = l2
		aM = l3
		aN = l4
		aO = l6
		aP = l7
		aQ = b
		aR = e
		aS = R
		aT = c
		aU = g
		aV = B
		goto j
	}
	qO = 0
	qP = *(*int32)(unsafe.Add(a, uint32(b)+1436))
	if base.B2i32(g == qO)|base.B2i32(qP == qO) != 0 {
		goto bk
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(l4)))
	if Ci == 0 {
		goto bk
	}
	dt = 0
	Fn9239(m, l4, 6, dt, qP, dt, dt, dt)
	a = m.M
	Cj = m.ExcPending
	if Cj != 0 {
		goto a
	}
bk:
	Ck = Fn9235(m, e, 3)
	a = m.M
	Cl = m.ExcPending
	if Cl != 0 {
		goto a
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+1424))
	if qQ != 0 {
		goto iB
	}
iC:
	o = *(*int32)(unsafe.Add(a, uint32(b)+1436))
	if o != 0 {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 1296
	Fn9222(m, l0, l4, l3, 60, 8580364, b+16)
	a = m.M
	C3 = m.ExcPending
	if C3 != 0 {
		goto a
	}
	rg = z
	goto er
iE:
	z = k
	goto i
el:
	Fn9443(m, g6)
	a = m.M
	BT = m.ExcPending
	if BT != 0 {
		goto a
	}
	goto em
aH:
	Ca = Fn9242(m, e)
	a = m.M
	Cb = m.ExcPending
	if Cb != 0 {
		goto a
	}
	if Ca == 0 {
		g6 = k
		goto ek
	}
	goto iE
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+240))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if hb != 0 {
		goto iF
	}
	hd = ds
iG:
	B6 = Fn11745(m, b+1448, hd, 0)
	a = m.M
	B7 = m.ExcPending
	if B7 != 0 {
		goto a
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	B8 = *(*int32)(unsafe.Add(a, uint32(qJ)+12))
	qK = hd
	qL = qJ
	qM = B8
iH:
	if ds != 0 {
		goto iI
	}
iJ:
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	*(*int32)(unsafe.Add(a, uint32(B9)+12)) = qK
	goto aH
eq:
	if qv != 0 {
		z = k
		goto i
	}
	goto bl
eo:
	qw = 9291364
	if g7 == 9 {
		io = qw
		goto T
	}
	if g7 == 32 {
		io = qw
		goto T
	}
	qx = b + 240
	qy = *(*int32)(unsafe.Add(a, uint32(qx)))
	qz = k + qy
	qA = qz - 1
	if 0 < qy {
		goto iK
	}
	qC = qz
	g8 = qA
iL:
	B3 = int32(*(*uint8)(unsafe.Add(a, uint32(g8))))
	qD = qC
	qE = B3
	g9 = g8
iM:
	qF = qE & 255
	if base.B2i32(qF != 32)&base.B2i32(qF != 9) != 0 {
		bF = qD
		goto X
	}
	qG = g9 - 1
	if uint32(qG) < uint32(k) {
		bF = g9
		goto X
	}
	dr = qG
iN:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if base.B2i32(qH != 32)&base.B2i32(qH != 9) != 0 {
		goto iO
	}
	ha = dr - 1
	if uint32(k) <= uint32(ha) {
		dr = ha
		goto iN
	}
	bF = ha + 1
X:
	B4 = 0
	*(*uint8)(unsafe.Add(a, uint32(bF))) = uint8(B4)
	*(*int32)(unsafe.Add(a, uint32(qx))) = bF - k
	goto bl
aG:
	BW = *(*int32)(unsafe.Add(a, uint32(b)+1448))
	if BW == 0 {
		z = k
		goto i
	}
	qv = 1
	goto ep
en:
	BV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if BV == 10 {
		goto aG
	}
	io = 9291424
	goto T
iP:
	qD = bE + 1
	qE = qB
	g9 = bE
	goto iM
iK:
	bE = qA
iQ:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	switch qB - 10 {
	case 0, 3:
		goto iR
	default:
		goto iP
	}
iS:
	qC = dq + 1
	g8 = dq
	goto iL
iR:
	dq = bE - 1
	if uint32(k) <= uint32(dq) {
		bE = dq
		goto iQ
	}
	goto iS
iO:
	bF = dr + 1
	goto X
iF:
	qI = *(*int32)(unsafe.Add(a, uint32(hb)+12))
	hc = qI + ds
	B5 = *(*int32)(unsafe.Add(a, uint32(b)+1452))
	if uint32(hc) < uint32(B5) {
		qK = hc
		qL = hb
		qM = qI
		goto iH
	}
	hd = hc
	goto iG
iI:
	base.MemoryCopy(m, qL+qM+16, k, ds)
	goto iJ
ix:
	qN = 0
	Cd = Fn7567(m, l0, e, l4, l3, b+1448, qN, qN, bC, l7, b+1424)
	a = m.M
	Ce = m.ExcPending
	if Ce != 0 {
		goto a
	}
	goto iy
iz:
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+1436))
	if Cf == 0 {
		aK = z
		aL = l2
		aM = l3
		aN = l4
		aO = l6
		aP = l7
		aQ = b
		aR = e
		aS = R
		aT = c
		aU = g
		aV = B
		goto j
	}
	Cg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1433)))
	if Cg&1 != 0 {
		goto iA
	}
	aK = z
	aL = l2
	aM = l3
	aN = l4
	aO = l6
	aP = l7
	aQ = b
	aR = e
	aS = R
	aT = c
	aU = g
	aV = B
	goto j
iB:
	Fn9157(m, qQ)
	a = m.M
	Cm = m.ExcPending
	if Cm != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1424)) = 0
	goto iC
iD:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	qR = *(*int32)(unsafe.Add(a, uint32(b)+1440))
	if 8 <= uint32(qR) {
		goto iT
	}
iU:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	CH = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if CH != 47 {
		goto iV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = o
Y:
	hv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am != 0 {
		goto iW
	}
	if hv == 80 {
		goto bh
	}
iX:
	CY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	CZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hv
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C0
	rf = 16
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CZ + rf
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = CY + rf
	C1 = Fn11852(m, b+240, 0, 8559835, b+112)
	a = m.M
	C2 = m.ExcPending
	if C2 != 0 {
		goto a
	}
	goto bg
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1436)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = o
	hw = o
	goto bb
iT:
	qS = 9215595
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if qT != 0 {
		goto iY
	}
	qW = qS
iZ:
	du = qW
	dv = 0
Z:
	Cp = Fn27873(m, dv)
	a = m.M
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	Cr = Fn27873(m, Cq)
	a = m.M
	if Cp-Cr == 0 {
		goto C
	}
	qX = 9215454
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if qY != 0 {
		goto i0
	}
	q1 = qX
i1:
	dw = q1
	dx = 0
aa:
	Cu = Fn27873(m, dx)
	a = m.M
	Cv = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	Cw = Fn27873(m, Cv)
	a = m.M
	if Cu-Cw == 0 {
		goto C
	}
	q2 = 9215603
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q3 != 0 {
		goto i2
	}
	q6 = q2
i3:
	dy = q6
	dz = 0
ab:
	Cz = Fn27873(m, dz)
	a = m.M
	CA = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	CB = Fn27873(m, CA)
	a = m.M
	if Cz-CB == 0 {
		goto C
	}
	q7 = 9215463
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q8 != 0 {
		goto i4
	}
	rb = q7
i5:
	dA = rb
	dB = 0
ac:
	CE = Fn27873(m, dB)
	a = m.M
	CF = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	CG = Fn27873(m, CF)
	a = m.M
	if CE-CG == 0 {
		goto C
	}
	goto iU
iY:
	he = o + 1
	ay = qS
	hf = 6
	az = qT
i6:
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if hg == 0 {
		du = ay
		dv = az
		goto Z
	}
	if hf == 0 {
		du = ay
		dv = az
		goto Z
	}
	if az != hg {
		goto i7
	}
i8:
	hh = 1
	qU = ay + hh
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(he))))
	if qV != 0 {
		he = he + hh
		ay = qU
		hf = hf - hh
		az = qV
		goto i6
	}
	qW = qU
	goto iZ
i7:
	Cn = Fn27873(m, az)
	a = m.M
	Co = Fn27873(m, hg)
	a = m.M
	if Cn != Co {
		du = ay
		dv = az
		goto Z
	}
	goto i8
i0:
	hi = o + 1
	aA = qX
	hj = 7
	aB = qY
i9:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if hk == 0 {
		dw = aA
		dx = aB
		goto aa
	}
	if hj == 0 {
		dw = aA
		dx = aB
		goto aa
	}
	if aB != hk {
		goto ja
	}
jb:
	hl = 1
	qZ = aA + hl
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(hi))))
	if q0 != 0 {
		hi = hi + hl
		aA = qZ
		hj = hj - hl
		aB = q0
		goto i9
	}
	q1 = qZ
	goto i1
ja:
	Cs = Fn27873(m, aB)
	a = m.M
	Ct = Fn27873(m, hk)
	a = m.M
	if Cs != Ct {
		dw = aA
		dx = aB
		goto aa
	}
	goto jb
i2:
	hm = o + 1
	aC = q2
	hn = 5
	aD = q3
jc:
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if ho == 0 {
		dy = aC
		dz = aD
		goto ab
	}
	if hn == 0 {
		dy = aC
		dz = aD
		goto ab
	}
	if aD != ho {
		goto jd
	}
je:
	hp = 1
	q4 = aC + hp
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(hm))))
	if q5 != 0 {
		hm = hm + hp
		aC = q4
		hn = hn - hp
		aD = q5
		goto jc
	}
	q6 = q4
	goto i3
jd:
	Cx = Fn27873(m, aD)
	a = m.M
	Cy = Fn27873(m, ho)
	a = m.M
	if Cx != Cy {
		dy = aC
		dz = aD
		goto ab
	}
	goto je
i4:
	hq = o + 1
	aE = q7
	hr = 6
	aF = q8
jf:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if hs == 0 {
		dA = aE
		dB = aF
		goto ac
	}
	if hr == 0 {
		dA = aE
		dB = aF
		goto ac
	}
	if aF != hs {
		goto jg
	}
jh:
	ht = 1
	q9 = aE + ht
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(hq))))
	if ra != 0 {
		hq = hq + ht
		aE = q9
		hr = hr - ht
		aF = ra
		goto jf
	}
	rb = q9
	goto i5
jg:
	CC = Fn27873(m, aF)
	a = m.M
	CD = Fn27873(m, hs)
	a = m.M
	if CC != CD {
		dA = aE
		dB = aF
		goto ac
	}
	goto jh
iV:
	if uint32(qR) < 2 {
		goto bm
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae == 0 {
		goto bm
	}
	dC = ae + 16
	CI = Fn28022(m, dC)
	a = m.M
	rc = Fn28010(m, dC, 47, CI+1)
	a = m.M
	if rc != 0 {
		hu = rc
		goto bn
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if CJ == 0 {
		goto ji
	}
	CP = 47
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(CP)
	hu = dC
bn:
	re = 0
	*(*uint8)(unsafe.Add(a, uint32(hu)+1)) = uint8(re)
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bH == re {
		goto ad
	}
	CQ = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+16)))
	if CQ != 47 {
		goto ad
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+17)))
	if CR != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bH + 16
	CS = Fn11852(m, b+236, 0, 8559703, b+160)
	a = m.M
	CT = m.ExcPending
	if CT != 0 {
		goto a
	}
	goto Y
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = o
	CW = Fn11852(m, b+236, 0, 8562189, b+128)
	a = m.M
	CX = m.ExcPending
	if CX != 0 {
		goto a
	}
	goto Y
ji:
	CK = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if CK&64 != 0 {
		goto bo
	}
	CL = *(*int32)(unsafe.Add(a, uint32(ae)))
	rd = CL - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rd
	if rd != 0 {
		goto bo
	}
	Fn9443(m, ae)
	a = m.M
	CM = m.ExcPending
	if CM != 0 {
		goto a
	}
bo:
	bG = Fn9464(m)
	a = m.M
	CN = m.ExcPending
	if CN != 0 {
		goto a
	}
	CO = 47
	*(*uint16)(unsafe.Add(a, uint32(bG)+16)) = uint16(CO)
	*(*int64)(unsafe.Add(a, uint32(bG))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bG
	hu = bG + 16
	goto bn
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bH + 16
	CU = Fn11852(m, b+236, 0, 8562068, b+144)
	a = m.M
	CV = m.ExcPending
	if CV != 0 {
		goto a
	}
	goto Y
iW:
	if hv != 443 {
		goto iX
	}
	goto bh
hY:
	Dh = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Dh
	Fn9222(m, l0, l4, l3, 61, 8580388, b+32)
	a = m.M
	Di = m.ExcPending
	if Di != 0 {
		goto a
	}
	bL = c
	bM = 0
	goto B
hZ:
	hC = 0
	goto bd
bc:
	hC = base.B2i32(uint32(af) < uint32(af)) - base.B2i32(uint32(af) < uint32(af))
	goto bd
h1:
	hB = 1
	rp = rm - hB
	if rp != 0 {
		hz = hz + hB
		hA = hA + hB
		rm = rp
		goto h0
	}
	goto bc
h2:
	hI = 0
	goto bf
be:
	hI = base.B2i32(uint32(ag) < uint32(ag)) - base.B2i32(uint32(ag) < uint32(ag))
	goto bf
h4:
	hH = 1
	rw = rt - hH
	if rw != 0 {
		hF = hF + hH
		hG = hG + hH
		rt = rw
		goto h3
	}
	goto be
h5:
	hJ = 443
	goto h6
h7:
	ry = rx
	goto h8
h9:
	rA = rz
	goto ia
D:
	DV = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if F != 0 {
		goto jj
	}
	in = 10
jk:
	if uint32(bC-307) < 2 {
		goto jl
	}
	sc = in
jm:
	DW = Fn7562(m, l0, DV, l2, l3, l4, eP-1, sc, l7)
	a = m.M
	DX = m.ExcPending
	if DX != 0 {
		goto a
	}
	bL = p
	bM = DW
	goto B
ib:
	hK = dD + 1
	aG = rB
	hL = 6
	aH = rC
jn:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if hM == 0 {
		dE = aG
		dF = aH
		goto U
	}
	if hL == 0 {
		dE = aG
		dF = aH
		goto U
	}
	if aH != hM {
		goto jo
	}
jp:
	hN = 1
	rD = aG + hN
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(hK))))
	if rE != 0 {
		hK = hK + hN
		aG = rD
		hL = hL - hN
		aH = rE
		goto jn
	}
	rF = rD
	goto ic
jo:
	Dq = Fn27873(m, aH)
	a = m.M
	Dr = Fn27873(m, hM)
	a = m.M
	if Dq != Dr {
		dE = aG
		dF = aH
		goto U
	}
	goto jp
id:
	rG = 9215454
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if rH != 0 {
		goto jq
	}
	rK = rG
jr:
	dG = rK
	dH = 0
ae:
	Dx = Fn27873(m, dH)
	a = m.M
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	Dz = Fn27873(m, Dy)
	a = m.M
	if Dx-Dz == 0 {
		goto D
	}
	goto ie
jq:
	hO = dD + 1
	aI = rG
	hP = 7
	aJ = rH
js:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if hQ == 0 {
		dG = aI
		dH = aJ
		goto ae
	}
	if hP == 0 {
		dG = aI
		dH = aJ
		goto ae
	}
	if aJ != hQ {
		goto jt
	}
ju:
	hR = 1
	rI = aI + hR
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	if rJ != 0 {
		hO = hO + hR
		aI = rI
		hP = hP - hR
		aJ = rJ
		goto js
	}
	rK = rI
	goto jr
jt:
	Dv = Fn27873(m, aJ)
	a = m.M
	Dw = Fn27873(m, hQ)
	a = m.M
	if Dv != Dw {
		dG = aI
		dH = aJ
		goto ae
	}
	goto ju
V:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if h2 == 0 {
		goto af
	}
	dK = h2 + 16
	rU = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	if rU != 0 {
		goto jv
	}
	h9 = dK
jw:
	DL = 0
	*(*uint8)(unsafe.Add(a, uint32(h9))) = uint8(DL)
	ia = h9 - dK
	rZ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(rZ)+12)) = ia
	if ia == 0 {
		goto af
	}
	r0 = rZ + 16
	ib = r0
jx:
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if base.B2i32(r1 == 127)|base.B2i32(uint32(r1) < 32) == 0 {
		goto jy
	}
	DM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DM
	Fn9222(m, l0, l4, l3, 61, 8580388, b - -64)
	a = m.M
	DN = m.ExcPending
	if DN != 0 {
		goto a
	}
	bL = p
	bM = 0
	goto B
ig:
	hT = rL
	bI = dI
	ah = dI
jz:
	hU = hT - 1
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if hV == 43 {
		goto jA
	}
	if uint32(hU) < 2 {
		goto E
	}
	if hV != 37 {
		goto E
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	DB = Fn27872(m, hW)
	a = m.M
	if DB == 0 {
		goto E
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+2)))
	DC = Fn27872(m, hX)
	a = m.M
	if DC == 0 {
		goto E
	}
	rM = 6
	rN = 9
	DD = int32(uint32(hX)>>(uint(rM)%32))*rN + (hX&15 | (int32(uint32(hW)>>(uint(rM)%32))*rN+hW)<<4)
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(DD)
	dJ = hT - 3
	hY = ah + 2
bp:
	rO = 1
	rP = bI + rO
	if dJ != 0 {
		hT = dJ
		bI = rP
		ah = hY + rO
		goto jz
	}
	hZ = rP
	goto ih
jA:
	DA = 32
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(DA)
	dJ = hU
	hY = ah
	goto bp
E:
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(hV)
	dJ = hU
	hY = ah
	goto bp
ij:
	rT = h1 + 1
	if uint32(rT) < uint32(rR+h0) {
		h1 = rT
		goto ii
	}
	goto V
af:
	ic = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if ic == 0 {
		goto D
	}
	dM = ic + 16
	r3 = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	if r3 != 0 {
		goto jB
	}
	ik = dM
jC:
	DS = 0
	*(*uint8)(unsafe.Add(a, uint32(ik))) = uint8(DS)
	il = ik - dM
	r8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(r8)+12)) = il
	if il == 0 {
		goto D
	}
	r9 = r8 + 16
	im = r9
jD:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(im))))
	if base.B2i32(sa == 127)|base.B2i32(uint32(sa) < 32) == 0 {
		goto jE
	}
	DT = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DT
	Fn9222(m, l0, l4, l3, 61, 8580388, b+48)
	a = m.M
	DU = m.ExcPending
	if DU != 0 {
		goto a
	}
	bL = p
	bM = 0
	goto B
jv:
	h3 = rU
	bJ = dK
	ai = dK
jF:
	h4 = h3 - 1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if h5 == 43 {
		goto jG
	}
	if uint32(h4) < 2 {
		goto F
	}
	if h5 != 37 {
		goto F
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	DI = Fn27872(m, h6)
	a = m.M
	if DI == 0 {
		goto F
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+2)))
	DJ = Fn27872(m, h7)
	a = m.M
	if DJ == 0 {
		goto F
	}
	rV = 6
	rW = 9
	DK = int32(uint32(h7)>>(uint(rV)%32))*rW + (h7&15 | (int32(uint32(h6)>>(uint(rV)%32))*rW+h6)<<4)
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(DK)
	dL = h3 - 3
	h8 = ai + 2
bq:
	rX = 1
	rY = bJ + rX
	if dL != 0 {
		h3 = dL
		bJ = rY
		ai = h8 + rX
		goto jF
	}
	h9 = rY
	goto jw
jG:
	DH = 32
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(DH)
	dL = h4
	h8 = ai
	goto bq
F:
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(h5)
	dL = h4
	h8 = ai
	goto bq
jy:
	r2 = ib + 1
	if uint32(r2) < uint32(r0+ia) {
		ib = r2
		goto jx
	}
	goto af
jB:
	id = r3
	bK = dM
	aj = dM
jH:
	ie = id - 1
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if ig == 43 {
		goto jI
	}
	if uint32(ie) < 2 {
		goto G
	}
	if ig != 37 {
		goto G
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	DP = Fn27872(m, ih)
	a = m.M
	if DP == 0 {
		goto G
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+2)))
	DQ = Fn27872(m, ii)
	a = m.M
	if DQ == 0 {
		goto G
	}
	r4 = 6
	r5 = 9
	DR = int32(uint32(ii)>>(uint(r4)%32))*r5 + (ii&15 | (int32(uint32(ih)>>(uint(r4)%32))*r5+ih)<<4)
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(DR)
	dN = id - 3
	ij = aj + 2
br:
	r6 = 1
	r7 = bK + r6
	if dN != 0 {
		id = dN
		bK = r7
		aj = ij + r6
		goto jH
	}
	ik = r7
	goto jC
jI:
	DO = 32
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(DO)
	dN = ie
	ij = aj
	goto br
G:
	*(*uint8)(unsafe.Add(a, uint32(bK))) = uint8(ig)
	dN = ie
	ij = aj
	goto br
jE:
	sb = im + 1
	if uint32(sb) < uint32(r9+il) {
		im = sb
		goto jD
	}
	goto D
jj:
	in = l6&8 | 2
	goto jk
jl:
	sc = in | 4
	goto jm
es:
	D3 = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+4)))
	if D3&64 != 0 {
		goto bs
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	sh = D4 - 1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sh
	if sh != 0 {
		goto bs
	}
	Fn9443(m, bO)
	a = m.M
	D5 = m.ExcPending
	if D5 != 0 {
		goto a
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(j)+1264)) = 0
	goto et
eu:
	D6 = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+4)))
	if D6&64 != 0 {
		goto bt
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	si = D7 - 1
	*(*int32)(unsafe.Add(a, uint32(bP))) = si
	if si != 0 {
		goto bt
	}
	Fn9443(m, bP)
	a = m.M
	D8 = m.ExcPending
	if D8 != 0 {
		goto a
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+1448)) = 0
	goto ev
ew:
	Fn9443(m, dO)
	a = m.M
	D9 = m.ExcPending
	if D9 != 0 {
		goto a
	}
	goto ex
ey:
	Fn9443(m, sj)
	a = m.M
	Ea = m.ExcPending
	if Ea != 0 {
		goto a
	}
	goto ez
eA:
	if iq&1 == 0 {
		goto bu
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bN)))
	Ec = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	sk = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = sk
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = Ec
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = iu
	if sk&65280 == 0 {
		goto bu
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = Ed + 1
bu:
	if dP == 0 {
		goto bv
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bQ == 0 {
		goto bv
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = bR
	sl = *(*int32)(unsafe.Add(a, uint32(j)+1428))
	*(*int32)(unsafe.Add(a, uint32(bQ)+20)) = sl
	Ee = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = Ee | 1
	Fn9239(m, aW, 7, bR, bR, bR, bR, sl)
	a = m.M
	Ef = m.ExcPending
	if Ef != 0 {
		goto a
	}
bv:
	if ip&32 != 0 {
		goto jJ
	}
jK:
	*(*int32)(unsafe.Add(a, uint32(h)+104)) = 0
	Ei = *(*int32)(unsafe.Add(a, uint32(h)+84))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = Ei | ir
	bS = h + 66
	iv = 15
	if (bS^s)&3 != 0 {
		goto jL
	}
	if s&3 == 0 {
		goto jM
	}
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(bS))) = uint8(sm)
	if sm == 0 {
		goto jN
	}
	iw = h + 67
	sn = 14
	dQ = s + 1
	if dQ&3 == 0 {
		U = iw
		G = dQ
		V = sn
		bT = 1
		goto H
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	*(*uint8)(unsafe.Add(a, uint32(iw))) = uint8(so)
	if so == 0 {
		aX = iw
		aY = dQ
		aZ = sn
		goto l
	}
	ix = h + 68
	sp = 13
	dR = s + 2
	if dR&3 == 0 {
		U = ix
		G = dR
		V = sp
		bT = 1
		goto H
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	*(*uint8)(unsafe.Add(a, uint32(ix))) = uint8(sq)
	if sq == 0 {
		aX = ix
		aY = dR
		aZ = sp
		goto l
	}
	sr = 3
	iy = h + 69
	ss = 12
	dS = s + sr
	if dS&sr == 0 {
		U = iy
		G = dS
		V = ss
		bT = 1
		goto H
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	*(*uint8)(unsafe.Add(a, uint32(iy))) = uint8(st)
	if st == 0 {
		aX = iy
		aY = dS
		aZ = ss
		goto l
	}
	U = h + 70
	G = s + 4
	V = 11
	bT = 1
H:
	if bT == 0 {
		dX = U
		dY = G
		goto ag
	}
	Ej = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Ej == 0 {
		bU = U
		bV = G
		bW = V
		goto ah
	}
	if uint32(V) < 4 {
		bU = U
		bV = G
		bW = V
		goto ah
	}
	dT = U
	dU = G
	iz = V
jO:
	iA = *(*int32)(unsafe.Add(a, uint32(dU)))
	su = -2139062144
	if (16843008-iA|iA)&su != su {
		aX = dT
		aY = dU
		aZ = iz
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = iA
	iB = 4
	sv = dT + iB
	sw = dU + iB
	iC = iz - iB
	if 3 < uint32(iC) {
		dT = sv
		dU = sw
		iz = iC
		goto jO
	}
	bU = sv
	bV = sw
	bW = iC
ah:
	if bW == 0 {
		dX = bU
		dY = bV
		goto ag
	}
	aX = bU
	aY = bV
	aZ = bW
l:
	dV = aX
	dW = aY
	sx = aZ
jP:
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(dW))))
	*(*uint8)(unsafe.Add(a, uint32(dV))) = uint8(sy)
	if sy == 0 {
		dX = dV
		dY = dW
		goto ag
	}
	iD = 1
	sz = dV + iD
	sA = dW + iD
	sB = sx - iD
	if sB != 0 {
		dV = sz
		dW = sA
		sx = sB
		goto jP
	}
	dX = sz
	dY = sA
ag:
	Ek = 0
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(Ek)
	El = Fn28022(m, dY)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(j)+1424))
	if sC != 0 {
		goto jQ
	}
bw:
	sD = *(*int32)(unsafe.Add(a, uint32(h)+120))
	sE = *(*int32)(unsafe.Add(a, uint32(h)+116))
	if base.B2i32(dP == 0)|base.B2i32(sD <= sE) != 0 {
		l = j
		n = h
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bX == 0 {
		l = j
		n = h
		goto b
	}
	En = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+12)))
	if En&1 == 0 {
		l = j
		n = h
		goto b
	}
	Eo = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	sF = Eo + (sD - sE)
	*(*int32)(unsafe.Add(a, uint32(bX)+16)) = sF
	iE = 0
	Ep = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	Fn9239(m, aW, 7, iE, iE, iE, sF, Ep)
	a = m.M
	Eq = m.ExcPending
	if Eq != 0 {
		goto a
	}
	l = j
	n = h
	goto b
jJ:
	Eg = Fn9243(m, h, 5, it, 0)
	a = m.M
	Eh = m.ExcPending
	if Eh != 0 {
		goto a
	}
	goto jK
jL:
	bU = bS
	bV = s
	bW = iv
	goto ah
jM:
	U = bS
	G = s
	V = iv
	bT = 1
	goto H
jN:
	aX = bS
	aY = s
	aZ = iv
	goto l
jQ:
	Fn9160(m, h+8, sC)
	a = m.M
	Em = m.ExcPending
	if Em != 0 {
		goto a
	}
	goto bw
	goto bw
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ix, b, iy, iz, iA, iB, cE, iC, c, iD, iE, iF, iG, cF, iH, d int32
	var cG, iI, iJ, ac, bo, cH, cI, iK, iL, iM, iN, iO, iP, cJ, iQ, cK int32
	var iR, cL, iS, cM, iT, iU, iV, iW, iX, cN, iY, p, iZ, i0, i1, i2 int32
	var l, bp, cO, i3, cP, i4, cQ, i5, cR, i6, i7, i8, i9, cS, ja, jb int32
	var cT, jc, cU, jd, je, cV, jf, jg, bq, ad, cW, cX, jh, ji, jj, jk int32
	var cY, jl, jm, jn, br, jo, bs, jp, jq, bt, cZ, jr, c0, js, jt, ju int32
	var jv, c1, jw, c2, jx, c3, jy, c4, jz, jA, c5, jB, c6, jC, jD, P int32
	var c7, jE, jF, jG, jH, jI, jJ, c8, jK, Q, jL, jM, c9, jN, da, jO int32
	var db, dc, jP, bu, dd, jQ, de, df, jR, dg, jS, dh, jT, jU, jV, di int32
	var jW, jX, dj, jY, dk, jZ, j0, dl, j1, j2, dm, dn, j3, j4, j5, do int32
	var j6, j7, j8, j9, bv, ka, dp, kb, kc, kd, ae, ke, dq, kf, kg, dr int32
	var kh, ki, ds, kj, dt, kk, kl, du, km, kn, bw, ko, dv, kp, dw, kq int32
	var dx, dy, af, kr, ks, kt, ku, kv, kw, dz, kx, dA, ky, dB, kz, g int32
	var kA, dC, dD, kB, kC, dE, kD, kE, dF, kF, kG, kH, kI, dG, kJ, kK int32
	var dH, kL, dI, kM, kN, kO, kP, dJ, kQ, kR, kS, kT, kU, kV, dK, dL int32
	var kW, kX, kY, ag, kZ, k0, k1, dM, k2, dN, k3, k4, k5, k6, k7, k8 int32
	var k9, dO, la, dP, lb, lc, ld, le, dQ, lf, dR, lg, dS, lh, li, dT int32
	var lj, dU, lk, ll, dV, lm, ln, ah, lo, R, lp, lq, lr, ls, lt, bx int32
	var dW, lu, q, dX, dY, lv, lw, ai, dZ, lx, d0, ly, lz, lA, lB, aj int32
	var lC, d1, lD, d2, by, ak, lE, lF, lG, d3, lH, d4, lI, lJ, bz, lK int32
	var lL, lM, lN, lO, d5, lP, lQ, d6, lR, d7, lS, lT, lU, d8, lV, d9 int32
	var lW, ea, lX, eb, lY, al, am, ec, lZ, ed, bA, ee, f, e, A, l3 int32
	var an, ef, l4, eg, l5, eh, l6, j, ei, ej, l7, l8, ek, l9, ma, el int32
	var mb, em, mc, md, en, me, mf, mg, mh, mi, mj, mk, ml, eo, mm, ep int32
	var mn, mo, eq, mp, er, mq, mr, es, ms, mt, mu, mv, mw, mx, my, ao int32
	var mz, mA, mB, et, mC, mD, mE, mF, mG, eu, mH, ev, mI, mJ, ew, mK int32
	var ex, mL, mM, mN, ey, mO, ez, mP, mQ, mR, eA, mS, mT, mU, eB, mV int32
	var eC, mW, mX, eD, mY, eE, mZ, m0, m1, m2, m3, m4, bB, m5, eF, m6 int32
	var m7, m8, eG, m9, eH, na, nb, eI, nc, eJ, nd, ne, nf, eK, ng, eL int32
	var nh, ni, nj, eM, nk, eN, nl, nm, nn, eO, no, eP, np, nq, nr, eQ int32
	var ns, nt, nu, nv, nw, nx, ny, nz, nA, ap, nB, eR, bC, nC, aq, ar int32
	var nD, nE, eS, S, bD, nF, nG, nH, nI, nJ, nK, B, nL, bE, nM, eT int32
	var bF, nN, C, eU, nO, nP, nQ, nR, nS, eV, nT, eW, nU, nV, eX, nW int32
	var eY, nX, nY, nZ, eZ, n0, e0, n1, n2, n3, e1, n4, n5, n6, e2, n7 int32
	var e3, n8, n9, e4, oa, e5, ob, oc, od, oe, of, og, oh, e6, oi, e7 int32
	var oj, ok, e8, ol, e9, om, on, oo, fa, op, fb, oq, or, os, fc, ot int32
	var fd, ou, ov, ow, fe, ox, ff, oy, oz, fg, oA, fh, oB, fi, oC, fj int32
	var oD, oE, oF, fk, bG, oG, as, at, oH, oI, fl, T, bH, oJ, oK, oL int32
	var oM, oN, oO, D, oP, bI, oQ, fm, bJ, oR, E, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, fn, o0, fo, o1, o2, bK, o3, fp, o4, o5, fq, o6, fr int32
	var o7, o8, fs, o9, pa, ft, pb, fu, pc, pd, pe, bL, pf, fv, pg, fw int32
	var ph, fx, pi, pj, pk, pl, au, pm, fy, pn, po, fz, pp, fA, pq, pr int32
	var ps, fB, pt, pu, fC, pv, pw, fD, px, py, av, pz, pA, fE, pB, fF int32
	var pC, pD, pE, pF, fG, pG, pH, pI, aw, pJ, pK, fH, pL, fI, pM, pN int32
	var pO, pP, fJ, pQ, pR, pS, pT, ax, pU, pV, fK, pW, fL, pX, pY, pZ int32
	var p0, p1, p2, ay, p3, p4, fM, p5, fN, p6, p7, p8, p9, fO, qa, qb int32
	var qc, fP, az, qd, qe, fQ, qf, fR, qg, qh, qi, fS, qj, qk, fT, ql int32
	var fU, qm, fV, qn, qo, fW, qp, qq, fX, qr, fY, qs, qt, fZ, qu, qv int32
	var qw, qx, qy, U, qz, h, bM, r, f0, qA, qB, bN, bO, qC, f1, bP int32
	var f2, aA, aB, qD, f3, qE, qF, f4, bQ, f5, bR, bS, f6, aC, f7, qG int32
	var qH, qI, f8, qJ, f9, qK, ga, gb, aD, qL, qM, gc, bT, bU, gd, s int32
	var ge, qN, qO, bV, bW, qP, gf, bX, gg, aE, aF, qQ, gh, qR, qS, gi int32
	var bY, gj, bZ, b0, gk, qT, aG, gl, qU, gm, qV, gn, qW, qX, gp, gq int32
	var V, gr, aH, qY, qZ, gs, q0, gt, q1, q2, q3, q4, q5, q6, aI, F int32
	var gu, gv, q7, aJ, gw, q8, q9, ra, rb, rc, rd, re, rf, rg, aK, rh int32
	var ri, gx, W, b1, rj, rk, rl, rm, rn, ro, G, b2, b3, rp, rq, gy int32
	var t, aL, rr, rs, gz, rt, gA, ru, rv, rw, rx, ry, rz, rA, aM, rB int32
	var rC, gB, rD, gC, rE, rF, rG, rH, rI, H, gD, rJ, aN, u, gE, rK int32
	var aO, gF, rL, rM, rN, rO, rP, rQ, rR, rS, rT, aP, rU, rV, gG, X int32
	var b4, rW, rX, rY, rZ, r0, r1, I, b5, k, r2, r3, r4, gH, gI, r5 int32
	var r6, r7, r8, gJ, n, aQ, r9, sa, gK, sb, gL, sc, sd, se, sf, sg int32
	var b6, sh, aR, aS, si, sj, gM, Y, b7, sk, sl, sm, sn, so, sp, J int32
	var sq, b8, sr, gN, b9, ss, K, gO, st, su, gP, sv, gQ, sw, sx, gR int32
	var sy, sz, sA, gS, sB, aT, sC, Z, sD, v, i, ca, aU, sE, cb, cc int32
	var L, gT, cd, gU, ce, gV, cf, gW, gX, gY, cg, sF, gZ, ch, g0, g1 int32
	var aV, sG, w, aW, g2, sH, sI, sJ, g3, sK, g4, sL, g5, g6, aX, sM int32
	var sN, g7, ci, cj, g8, sO, sP, ck, cl, sQ, g9, cm, ha, aY, aZ, sR int32
	var hb, sS, sT, hc, cn, hd, co, cp, N, a0, he, sU, sV, sW, sX, hf int32
	var a1, O, hg, sY, sZ, hh, s0, hi, s1, s2, hj, s3, hk, s4, s5, hl int32
	var s6, hm, s7, s8, s9, ta, hn, ho, tb, tc, td, te, hp, aa, cq, a2 int32
	var tf, tg, hq, th, hr, ti, tj, tk, a3, tl, hs, ht, hu, hv, tm, tn int32
	var hw, to, hx, tp, tq, tr, hy, ts, tt, hz, tu, tv, tw, a4, tx, ty int32
	var hA, tz, hB, tA, tB, tC, hC, hD, tD, tE, hE, tF, tG, hF, tH, hG int32
	var tI, tJ, hH, tK, hI, hJ, hK, tL, cr, a5, tM, a6, a7, hL, o, ab int32
	var tN, tO, tP, tQ, tR, a8, a9, hM, tS, tT, tU, tV, tW, hN, ba, tX int32
	var cs, bb, tY, hO, tZ, t0, t1, t2, t3, ct, t4, t5, t6, t7, t8, t9 int32
	var hP, ua, hQ, hR, hS, bc, ub, uc, ud, ue, uf, ug, uh, hT, hU, hV int32
	var cu, ui, uj, uk, ul, um, un, uo, hW, hX, hY, cv, hZ, h0, up, h1 int32
	var uq, ur, us, bd, ut, uu, h2, uv, h3, uw, ux, uy, h4, uz, h5, uA int32
	var h6, uB, uC, uD, uE, uF, be, h7, uG, uH, uI, uJ, h8, uK, bf, uL int32
	var bg, h9, uM, uN, uO, uP, ia, uQ, bh, uR, ib, ic, x, id, uS, uT int32
	var cw, cx, uU, ie, cy, ig, bi, bj, uV, ih, uW, uX, ii, cz, ij, cA int32
	var bk, ik, uY, uZ, u0, cB, bl, u1, u2, il, u3, im, u4, u5, u6, u7 int32
	var in, u8, u9, bm, va, vb, vc, io, vd, ip, ve, vf, vg, vh, iq, ir int32
	var vi, vj, vk, bn, vl, vm, vn, is, vo, it, vp, vq int32
	var vr int64
	var y, vs, cC, z, vt, cD, iu, iv, iw float64
	_, _, _, _, _, _, _ = mF, nR, oY, qA, qN, sO, uS
	ix = m.G0
	b = ix - 48
	m.G0 = b
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if iy == 1 {
		goto a4
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cE == -1 {
		c = 0
		goto S
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = iC + cE<<4
S:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if iD == 1 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if cF == -1 {
		d = 0
		goto T
	}
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = iH + cF<<4
T:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	switch cG - 22 {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	case 3, 4, 5, 6, 7, 8, 9, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44, 45, 47, 48, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		al = l1
		am = l2
		goto E
	case 10, 11:
		goto a9
	case 43, 95:
		goto ba
	case 46:
		goto bb
	case 49:
		g = 0
		goto U
	case 50:
		goto bc
	default:
	}
	if cG != 147 {
		al = l1
		am = l2
		goto E
	}
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = iI + iJ<<4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+8)))
	if bo != 254 {
		goto bd
	}
be:
	cI = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cI < 0 {
		goto a
	}
	Fn9343(m, l0, l0, cI, l0+80)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
a4:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+124))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = iA + iB<<4
	goto S
a5:
	iE = *(*int32)(unsafe.Add(a, uint32(l0)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+124))
	iG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = iF + iG<<4
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iq
	if d == 0 {
		goto bf
	}
	vj = Fn9346(m, b+32, d)
	a = m.M
	vk = m.ExcPending
	if vk != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if vj == 0 {
		goto bg
	}
	if bn < 0 {
		goto g
	}
	Fn9343(m, l0, l0, bn, l0+80)
	a = m.M
	vm = m.ExcPending
	if vm != 0 {
		goto b
	}
g:
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if vn == 0 {
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+32))
	vo = *(*int32)(unsafe.Add(a, uint32(is)))
	it = vo - 1
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	if it != 0 {
		goto a
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, vp)
	a = m.M
	vq = m.ExcPending
	if vq != 0 {
		goto b
	}
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	vg = Fn11261(m)
	a = m.M
	vh = m.ExcPending
	if vh != 0 {
		goto b
	}
	iq = vg
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = in
	u8 = Fn9350(m, b+32, d)
	a = m.M
	u9 = m.ExcPending
	if u9 != 0 {
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u8 == 0 {
		goto bh
	}
	if bm < 0 {
		goto F
	}
	Fn9343(m, l0, l0, bm, l0+80)
	a = m.M
	vb = m.ExcPending
	if vb != 0 {
		goto b
	}
F:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if vc == 0 {
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+32))
	vd = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = vd - 1
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	if ip != 0 {
		goto a
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ve)
	a = m.M
	vf = m.ExcPending
	if vf != 0 {
		goto b
	}
	goto a
h:
	Fn9343(m, l0, l0, a6, l0+80)
	a = m.M
	u7 = m.ExcPending
	if u7 != 0 {
		goto b
	}
	goto a
i:
	if hL != 255 {
		goto a
	}
	ib = -1
	ic = *(*int32)(unsafe.Add(a, _consts[39]))
	x = *(*int32)(unsafe.Add(a, uint32(a8+tR<<4)))
	id = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if id == 0 {
		goto bi
	}
	cw = id
bj:
	cx = *(*int32)(unsafe.Add(a, uint32(ic)+16))
	uU = *(*int32)(unsafe.Add(a, uint32(ic)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(cx+(uU|cw)<<2)))
	if ie == -1 {
		goto bk
	}
	cy = ie + cx
	ig = *(*int32)(unsafe.Add(a, uint32(cy)+20))
	if ig == x {
		cA = cy
		goto Y
	}
	bi = cy
	bj = ig
bl:
	uV = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if uV != cw {
		goto G
	}
	if bj == 0 {
		goto G
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	uW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ih != uW {
		goto G
	}
	uX = Fn28009(m, bj+16, x+16, ih)
	a = m.M
	if uX == 0 {
		cA = bi
		goto Y
	}
G:
	ii = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	if ii == -1 {
		goto bm
	}
	cz = ii + cx
	ij = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if ij != x {
		bi = cz
		bj = ij
		goto bl
	}
	cA = cz
Y:
	bk = cA
Z:
	if bk == 0 {
		cB = ib
		goto aa
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bk)))
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(ik))))
	if uY != 1 {
		cB = ib
		goto aa
	}
	uZ = Fn9353(m, cr, b+32, ik, ab, b+16)
	a = m.M
	u0 = m.ExcPending
	if u0 != 0 {
		goto b
	}
	cB = uZ
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cB == 0 {
		goto bn
	}
	if bl < 0 {
		goto a
	}
	Fn9343(m, l0, l0, bl, l0+80)
	a = m.M
	u6 = m.ExcPending
	if u6 != 0 {
		goto b
	}
	goto a
H:
	if ab == 1 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)+40))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(be)+24)))
	if base.B2i32(h7 != 117)&base.B2i32(h7 != 65) != 0 {
		goto h
	}
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(be)+25)))
	if uG != 1 {
		goto bo
	}
	uK = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = a8 + uK<<4
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf
	if bf == 0 {
		goto ab
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+8)))
	switch uL - 253 {
	case 0, 1:
		goto h
	case 2:
		goto a
	default:
	}
ab:
	if ab == 2 {
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)+44))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+24)))
	if base.B2i32(h9 != 117)&base.B2i32(h9 != 65) != 0 {
		goto h
	}
	uM = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+25)))
	if uM != 1 {
		goto bq
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bh = a8 + uQ<<4
br:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bh
	if bh == 0 {
		goto i
	}
	uR = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+8)))
	switch uR - 253 {
	case 0, 1:
		goto h
	case 2:
		goto a
	default:
		goto i
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	uE = Fn11261(m)
	a = m.M
	uF = m.ExcPending
	if uF != 0 {
		goto b
	}
	in = uE
	goto X
bt:
	if 0 <= ad {
		goto W
	}
	goto a
ac:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	switch j - 1 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 14, 15, 16, 17, 18, 19, 20, 47, 52, 195:
		goto bu
	case 12, 13:
		goto bv
	default:
	case 25, 26, 27, 28:
		goto bw
	case 30, 151, 166, 168:
		goto bx
	case 33, 34:
		goto by
	case 35, 36:
		goto bz
	case 45, 46, 51:
		goto bA
	case 50:
		goto bB
	case 53:
		goto bC
	case 54, 55:
		goto bD
	case 80, 89, 97:
		goto bE
	case 81, 90:
		goto bF
	case 108:
		goto bG
	case 114:
		goto bH
	case 120:
		goto bI
	case 122:
		goto bJ
	case 128:
		goto bK
	case 131, 132, 133, 134:
		goto bL
	case 137:
		goto bM
	case 147:
		goto bN
	case 153:
		goto bO
	case 165:
		goto bP
	case 188:
		goto bQ
	case 189:
		goto bR
	case 193:
		goto bS
	case 197:
		goto bT
	case 203, 204, 205, 206:
		goto bU
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= h4 {
		goto bV
	}
bW:
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= h5 {
		goto bX
	}
bY:
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if h6 < 0 {
		goto a
	}
	Fn9343(m, l0, l0, h6, l0+80)
	a = m.M
	uB = m.ExcPending
	if uB != 0 {
		goto b
	}
	goto a
ad:
	ef = *(*int32)(unsafe.Add(a, uint32(an)+20))
	if 0 <= ef {
		goto bZ
	}
b0:
	eg = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if 0 <= eg {
		goto b1
	}
b2:
	eh = *(*int32)(unsafe.Add(a, uint32(an)+16))
	if eh < 0 {
		goto a
	}
	Fn9343(m, l0, l0, eh, l0+80)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto b
	}
	goto a
ae:
	if d == 0 {
		goto ac
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l3 != 254 {
		goto ac
	}
	an = e
	goto ad
af:
	if ee&255 == 254 {
		an = bA
		goto ad
	}
	f = ed
	e = bA
	A = 1
	goto ae
E:
	ec = 0
	if c == ec {
		f = al
		e = am
		A = ec
		goto ae
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	ed = al
	bA = am
	ee = lZ
	goto af
a9:
	d8 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= d8 {
		goto b3
	}
b4:
	d9 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= d9 {
		goto b5
	}
b6:
	ea = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if 0 <= ea {
		goto b7
	}
b8:
	eb = *(*int32)(unsafe.Add(a, uint32(l2)+48))
	if 0 <= eb {
		goto b9
	}
ca:
	al = l1 + 28
	am = l2 + 36
	goto E
bb:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if bz < 0 {
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+40))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(lL+bz<<5)+28)))
	if lM&48 == 16 {
		goto cb
	}
	Fn9343(m, l0, l0, bz, l0+80)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto b
	}
	goto a
cc:
	if bo == 255 {
		goto a
	}
	if cH == 255 {
		goto a
	}
	if bo == 1 {
		goto cd
	}
	vr = *(*int64)(unsafe.Add(a, uint32(ac)))
	ln = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ln
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = vr
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 1
	ah = b + 32
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if lo != 7 {
		by = -1
		goto ag
	}
	R = *(*int32)(unsafe.Add(a, uint32(ah)))
	lp = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(lp) < 2 {
		goto ah
	}
	lq = Fn11286(m, R)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(ah))) = lq
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if ls&64 != 0 {
		goto ah
	}
	lt = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = lt - 1
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	dW = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	if dW != 0 {
		goto ce
	}
cf:
	by = 0
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if by == 0 {
		goto cg
	}
	if ak < 0 {
		goto I
	}
	Fn9343(m, l0, l0, ak, l0+80)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto b
	}
I:
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if lG == 0 {
		goto a
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lH = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = lH - 1
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4
	if d4 != 0 {
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, lI)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto b
	}
	goto a
U:
	if c != 0 {
		goto ch
	}
ci:
	if d == 0 {
		goto ai
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if dC == 255 {
		goto a
	}
	if dC != 1 {
		goto ai
	}
	dD = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dD < 0 {
		goto a
	}
	Fn9343(m, l0, l0, dD, l0+80)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto b
	}
	goto a
bc:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	kw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dz = kv + kw<<4
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+8)))
	switch kx - 254 {
	case 0:
		goto cj
	case 1:
		goto a
	default:
		g = dz
		goto U
	}
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if dv == 0 {
		goto a
	}
	kp = *(*int32)(unsafe.Add(a, uint32(l0)))
	dw = *(*int32)(unsafe.Add(a, uint32(kp)+68))
	kq = base.I32_div_s(l1-dw, int32(7))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dx == 255 {
		goto a
	}
	dy = *(*int32)(unsafe.Add(a, uint32(kq+dv)))
	if dy == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	if af == 0 {
		goto a
	}
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(af)+24)))
	if kr != 129 {
		goto a
	}
	ks = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+36))
	ku = base.I32_div_s(af-dw, int32(28))
	ed = af
	bA = kt + ku*36
	ee = dx
	goto af
a8:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if P < 0 {
		goto aj
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(c7)+40))
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE+P<<5)+28)))
	if jF&48 != 16 {
		goto aj
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if jG == 1 {
		goto ck
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if c8 == -1 {
		Q = 0
		goto ak
	}
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = jK + c8<<4
ak:
	jL = *(*int32)(unsafe.Add(a, uint32(c7)+44))
	jM = *(*int32)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(jL+jM*24)+20))
	if c9 != 0 {
		goto cl
	}
cm:
	da = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= da {
		goto cn
	}
	dc = P
co:
	Fn9343(m, l0, l0, dc, l0+80)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto b
	}
	goto a
a7:
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if iU == 1 {
		goto cp
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if cN == -1 {
		p = 0
		goto al
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = iY + cN<<4
al:
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+44))
	i1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(i0+i1*24))))
	if i2&1022 != 0 {
		goto cq
	}
	l = 25638056
cr:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	switch bp - 254 {
	case 0:
		goto cs
	case 1:
		goto a
	default:
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if cQ == 255 {
		goto a
	}
	if d == 0 {
		goto ct
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch i5 - 254 {
	case 0:
		goto cu
	case 1:
		goto a
	default:
	}
ct:
	if cQ == 254 {
		goto cv
	}
	cY = 253
	if bp == cY {
		goto cw
	}
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	jo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = br
	if bs&65280 == 0 {
		bt = bs
		goto am
	}
	jp = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = jp + 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	bt = jq
am:
	if d != 0 {
		goto an
	}
	if bt&255 != 253 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= cZ {
		goto cx
	}
cy:
	c0 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c0 < 0 {
		goto n
	}
	Fn9343(m, l0, l0, c0, b+32)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto b
	}
n:
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if jA == 0 {
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jB = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = jB - 1
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	if c6 != 0 {
		goto a
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, jC)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto b
	}
	goto a
a6:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if iL != 254 {
		goto ao
	}
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+44))
	iO = *(*int32)(unsafe.Add(a, uint32(l2)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iN+iO*24)+1)))
	if iP&4 == 0 {
		goto ao
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= cJ {
		goto cz
	}
cA:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cK < 0 {
		goto a
	}
	Fn9343(m, l0, l0, cK, l0+80)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto b
	}
	goto a
bd:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if cH != 254 {
		goto cc
	}
	goto be
b:
	return
ao:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= cL {
		goto cB
	}
cC:
	cM = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cM < 0 {
		goto a
	}
	Fn9343(m, l0, l0, cM, d)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto b
	}
	goto a
cz:
	Fn9343(m, l0, l0, cJ, l0+80)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto b
	}
	goto cA
cB:
	Fn9343(m, l0, l0, cL, d)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto b
	}
	goto cC
cp:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+124))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = iW + iX<<4
	goto al
cs:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= cO {
		goto cD
	}
cE:
	cP = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if cP < 0 {
		goto a
	}
	Fn9343(m, l0, l0, cP, l0+80)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto b
	}
	goto a
cq:
	l = c
	goto cr
cD:
	Fn9343(m, l0, l0, cO, l0+80)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto b
	}
	goto cE
cu:
	cR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= cR {
		goto cF
	}
cG:
	i7 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if i7 < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	i8 = Fn11261(m)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i8
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= cS {
		goto cH
	}
cI:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jc = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = jc - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, jd)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto b
	}
	goto a
cF:
	Fn9343(m, l0, l0, cR, l0+80)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto b
	}
	goto cG
cH:
	Fn9343(m, l0, l0, cS, b+32)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto b
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if jb == 0 {
		goto a
	}
	goto cI
cv:
	cV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= cV {
		goto cJ
	}
	bq = bp
cK:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	cW = bq & 255
	switch cW - 1 {
	case 0:
		goto bt
	case 1, 6:
		goto cL
	case 2, 3, 4, 5:
		goto ap
	default:
	}
	if cW != 253 {
		goto ap
	}
cL:
	if ad < 0 {
		goto a
	}
	cX = 1
	if uint32((bq-cX)&255) <= uint32(cX) {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	jh = *(*int32)(unsafe.Add(a, uint32(l)))
	ji = Fn11286(m, jh)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto b
	}
	iq = ji
	goto V
cJ:
	Fn9343(m, l0, l0, cV, l0+80)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto b
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	bq = jg
	goto cK
ap:
	if ad < 0 {
		goto a
	}
	Fn9343(m, l0, l0, ad, l0+80)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto b
	}
	goto a
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	jl = *(*int32)(unsafe.Add(a, uint32(l)))
	jm = Fn11286(m, jl)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jm
	bt = cY
	goto am
an:
	jt = Fn9344(m, b+32, p, d)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto b
	}
	if jt == 0 {
		goto cM
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= c3 {
		goto cN
	}
cO:
	c4 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c4 < 0 {
		goto n
	}
	Fn9343(m, l0, l0, c4, l0+80)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto b
	}
	goto n
cx:
	Fn9343(m, l0, l0, cZ, p)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto b
	}
	goto cy
cM:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if jv&254 == 252 {
		goto cP
	}
cQ:
	c1 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= c1 {
		goto cR
	}
cS:
	c2 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c2 < 0 {
		goto n
	}
	Fn9343(m, l0, l0, c2, b+32)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto b
	}
	goto n
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	goto cQ
cR:
	Fn9343(m, l0, l0, c1, p)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto b
	}
	goto cS
cN:
	Fn9343(m, l0, l0, c3, l0+80)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto b
	}
	goto cO
aj:
	du = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= du {
		goto cT
	}
	bw = P
cU:
	if bw < 0 {
		goto a
	}
	Fn9343(m, l0, l0, bw, l0+80)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto b
	}
	goto a
ck:
	jH = *(*int32)(unsafe.Add(a, uint32(l0)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+124))
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Q = jI + jJ<<4
	goto ak
cV:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch bu - 254 {
	case 0:
		goto cW
	case 1:
		goto a
	default:
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if dg == 255 {
		goto a
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch jS - 254 {
	case 0:
		goto cX
	case 1:
		goto a
	default:
	}
	if dg == 254 {
		goto cY
	}
	if bu == 252 {
		goto cZ
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ka
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bv
	if dp&65280 == 0 {
		goto aq
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = kb + 1
aq:
	kc = Fn9345(m, b+32, Q, d)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if kc == 0 {
		goto c0
	}
	if 0 <= ae {
		goto c1
	}
c2:
	dr = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dr < 0 {
		goto J
	}
	Fn9343(m, l0, l0, dr, l0+80)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto b
	}
J:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ki == 0 {
		goto a
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kj = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = kj - 1
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	if dt != 0 {
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, kk)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto b
	}
	goto a
cl:
	jN = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	if jN&33024 == 32768 {
		goto cV
	}
	goto cm
cn:
	Fn9343(m, l0, l0, da, l0+80)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if db < 0 {
		goto a
	}
	dc = db
	goto co
cW:
	dd = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= dd {
		goto c3
	}
	df = P
c4:
	Fn9343(m, l0, l0, df, l0+80)
	a = m.M
	jR = m.ExcPending
	if jR != 0 {
		goto b
	}
	goto a
c3:
	Fn9343(m, l0, l0, dd, l0+80)
	a = m.M
	jQ = m.ExcPending
	if jQ != 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if de < 0 {
		goto a
	}
	df = de
	goto c4
cX:
	dh = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= dh {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	jU = Fn11261(m)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jU
	di = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= di {
		goto c7
	}
c8:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jY = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = jY - 1
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	if dk != 0 {
		goto a
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, jZ)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto b
	}
	goto a
c5:
	Fn9343(m, l0, l0, dh, l0+80)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto b
	}
	goto c6
c7:
	Fn9343(m, l0, l0, di, b+32)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto b
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if jX == 0 {
		goto a
	}
	goto c8
cY:
	dl = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= dl {
		goto c9
	}
	dm = bu
da:
	dn = dm & 255
	if uint32(dn-1) < 2 {
		goto bs
	}
	if dn == 252 {
		goto db
	}
	do = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if do < 0 {
		goto a
	}
	Fn9343(m, l0, l0, do, l0+80)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto b
	}
	goto a
c9:
	Fn9343(m, l0, l0, dl, l0+80)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto b
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	dm = j2
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	j3 = *(*int32)(unsafe.Add(a, uint32(c)))
	j4 = Fn11286(m, j3)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto b
	}
	in = j4
	goto X
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	j7 = *(*int32)(unsafe.Add(a, uint32(c)))
	j8 = Fn11286(m, j7)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j8
	goto aq
c0:
	if 0 <= ae {
		goto dc
	}
dd:
	dq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dq < 0 {
		goto J
	}
	Fn9343(m, l0, l0, dq, b+32)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto b
	}
	goto J
dc:
	Fn9343(m, l0, l0, ae, Q)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto b
	}
	goto dd
c1:
	Fn9343(m, l0, l0, ae, l0+80)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto b
	}
	goto c2
cT:
	Fn9343(m, l0, l0, du, l0+80)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto b
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bw = kn
	goto cU
cj:
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= dA {
		goto de
	}
df:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if dB < 0 {
		goto a
	}
	Fn9343(m, l0, l0, dB, l0+80)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto b
	}
	goto a
de:
	Fn9343(m, l0, l0, dA, l0+80)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto b
	}
	goto df
ch:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kA == 255 {
		goto a
	}
	goto ci
ai:
	if g == 0 {
		goto ar
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if kC != 1 {
		goto ar
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dE < 0 {
		goto a
	}
	Fn9343(m, l0, l0, dE, l0+80)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto b
	}
	goto a
ar:
	if d == 0 {
		goto as
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if kE != 254 {
		goto as
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= dF {
		goto dg
	}
dh:
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if kG < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	kH = Fn11261(m)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = kH
	dG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= dG {
		goto di
	}
dj:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kL = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = kL - 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dI != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, kM)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto b
	}
	goto a
as:
	if c != 0 {
		goto dk
	}
dl:
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if kP&1 == 0 {
		goto dm
	}
dn:
	dJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if 0 <= dJ {
		goto do
	}
dp:
	kR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if kR < 0 {
		goto a
	}
	if g == 0 {
		goto dq
	}
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	kV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kV
	dK = kU
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK
	if d == 0 {
		goto ds
	}
	kX = Fn9346(m, b+32, d)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if kX == 0 {
		goto dt
	}
	if ag < 0 {
		goto o
	}
	Fn9343(m, l0, l0, ag, l0+80)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto b
	}
o:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if k1 == 0 {
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = k2 - 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if dN != 0 {
		goto a
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, k3)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto b
	}
	goto a
dg:
	Fn9343(m, l0, l0, dF, l0+80)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto b
	}
	goto dh
di:
	Fn9343(m, l0, l0, dG, b+32)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto b
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if kK == 0 {
		goto a
	}
	goto dj
dm:
	if g != 0 {
		goto du
	}
	k8 = Fn11261(m)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	dO = k8
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dO
	if c != 0 {
		goto dw
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dS < 0 {
		goto d
	}
	Fn9343(m, l0, l0, dS, b+32)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto b
	}
d:
	li = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if li == 0 {
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lj = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = lj - 1
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	if dU != 0 {
		goto a
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, lk)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto b
	}
	goto a
dk:
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if kO == 254 {
		goto dn
	}
	goto dl
do:
	Fn9343(m, l0, l0, dJ, l0+80)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto b
	}
	goto dp
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	kS = Fn11261(m)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto b
	}
	dK = kS
	goto dr
ds:
	dL = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dL < 0 {
		goto o
	}
	Fn9343(m, l0, l0, dL, b+32)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto b
	}
	goto o
dt:
	if ag < 0 {
		goto o
	}
	Fn9343(m, l0, l0, ag, b+32)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto b
	}
	goto o
du:
	k5 = *(*int32)(unsafe.Add(a, uint32(g)))
	k6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k7
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k6
	dO = k5
	goto dv
dw:
	if d != 0 {
		goto at
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if la != 253 {
		goto at
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dP < 0 {
		goto d
	}
	Fn9343(m, l0, l0, dP, b+32)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto b
	}
	goto d
at:
	lc = Fn9347(m, b+32, c, d)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto b
	}
	if lc == 0 {
		goto dx
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dR < 0 {
		goto d
	}
	Fn9343(m, l0, l0, dR, l0+80)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto b
	}
	goto d
dx:
	le = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if le&254 == 252 {
		goto dy
	}
dz:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dQ < 0 {
		goto d
	}
	Fn9343(m, l0, l0, dQ, b+32)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto b
	}
	goto d
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	goto dz
cd:
	dV = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if dV < 0 {
		goto a
	}
	Fn9343(m, l0, l0, dV, l0+80)
	a = m.M
	lm = m.ExcPending
	if lm != 0 {
		goto b
	}
	goto a
ce:
	lu = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	q = lu
	dX = 0
	dY = dW
dA:
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+8)))
	if lv&4 != 0 {
		goto dB
	}
	lw = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ai = lw
	dZ = q + 24
dC:
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if lx == 0 {
		goto au
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ai != 0 {
		goto dD
	}
	lA = Fn11308(m, d0, q)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto b
	}
	aj = lA
dE:
	if aj == 0 {
		by = -1
		goto ag
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+9)))
	if lC == 0 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	lD = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = lD + 1
au:
	d2 = dY - 1
	if d2 != 0 {
		q = dZ
		dX = ai
		dY = d2
		goto dA
	}
	goto cf
dB:
	ai = dX
	dZ = q + 16
	goto dC
dD:
	ly = Fn11293(m, d0, ai, q)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto b
	}
	aj = ly
	goto dE
cg:
	if ak < 0 {
		goto I
	}
	Fn9343(m, l0, l0, ak, b+32)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto b
	}
	goto I
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	lN = Fn11261(m)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lN
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if 0 <= d5 {
		goto dF
	}
dG:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	lR = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = lR - 1
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7
	if d7 != 0 {
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, lS)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto b
	}
	goto a
dF:
	Fn9343(m, l0, l0, d5, b+32)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto b
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if lQ == 0 {
		goto a
	}
	goto dG
b3:
	Fn9343(m, l0, l0, d8, l0+80)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto b
	}
	goto b4
b5:
	Fn9343(m, l0, l0, d9, l0+80)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto b
	}
	goto b6
b7:
	Fn9343(m, l0, l0, ea, l0+80)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto b
	}
	goto b8
b9:
	Fn9343(m, l0, l0, eb, l0+80)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto b
	}
	goto ca
bZ:
	Fn9343(m, l0, l0, ef, l0+80)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto b
	}
	goto b0
b1:
	Fn9343(m, l0, l0, eg, l0+80)
	a = m.M
	l5 = m.ExcPending
	if l5 != 0 {
		goto b
	}
	goto b2
av:
	Fn9343(m, l0, l0, cs, l0+80)
	a = m.M
	uD = m.ExcPending
	if uD != 0 {
		goto b
	}
	goto a
v:
	Fn9343(m, l0, l0, a6, l0+80)
	a = m.M
	uC = m.ExcPending
	if uC != 0 {
		goto b
	}
	goto a
bU:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cs < 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(bb+cs<<4)+8)))
	if tY == 254 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	hO = j - 204
	tZ = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	t0 = *(*int32)(unsafe.Add(a, _consts[8]))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0+tZ<<2)))
	switch j - 205 {
	case 0:
		goto dH
	case 1:
		goto dI
	case 2:
		goto dJ
	default:
	}
dK:
	uq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ur = Fn9353(m, uq, b+32, t1, hO, b+16)
	a = m.M
	us = m.ExcPending
	if us != 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ur == 0 {
		goto dL
	}
	if bd < 0 {
		goto a
	}
	Fn9343(m, l0, l0, bd, l0+80)
	a = m.M
	uy = m.ExcPending
	if uy != 0 {
		goto b
	}
	goto a
bK:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if hJ == hI {
		goto dM
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	a5 = *(*int32)(unsafe.Add(a, uint32(cr)+68))
	tM = base.I32_div_s(f-a5, int32(7))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if a6 < 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(a7+a6<<4)+8)))
	if hL == 254 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(hJ+tM)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if 3 < uint32(ab) {
		goto v
	}
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(o)+25)))
	if tN != 0 {
		goto v
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+27)))
	if tO != 0 {
		goto v
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(o)+26)))
	if tP != 0 {
		goto v
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tR = *(*int32)(unsafe.Add(a, uint32(tQ)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+124))
	if ab == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+36))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+24)))
	if base.B2i32(hM != 65)&base.B2i32(hM != 117) != 0 {
		goto h
	}
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+25)))
	if tS == 1 {
		goto dN
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+36))
	tW = base.I32_div_s(a9-a5, int32(28))
	hN = *(*int32)(unsafe.Add(a, uint32(tV+tW*36)))
	if hN == -1 {
		goto dO
	}
	ba = a7 + hN<<4
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	if ba == 0 {
		goto H
	}
	tX = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+8)))
	switch tX - 253 {
	case 0, 1:
		goto h
	case 2:
		goto a
	default:
		goto H
	}
bD:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if hC == 255 {
		goto a
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if hD == 255 {
		goto a
	}
	if hC == 253 {
		goto K
	}
	if hD == 253 {
		goto K
	}
	tD = Fn9400(m, b+32, 8, c, d)
	a = m.M
	tE = m.ExcPending
	if tE != 0 {
		goto b
	}
	if tD != 0 {
		goto K
	}
	hE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= hE {
		goto dQ
	}
dR:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if tG == 0 {
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tH = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = tH - 1
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	if hG != 0 {
		goto a
	}
	tI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, tI)
	a = m.M
	tJ = m.ExcPending
	if tJ != 0 {
		goto b
	}
	goto a
bC:
	tt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch tt - 253 {
	case 0:
		goto dS
	default:
	case 2:
		goto a
	}
	tv = Fn9402(m, b+32, 6, d)
	a = m.M
	tw = m.ExcPending
	if tw != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if tv == 0 {
		goto dT
	}
	if a4 < 0 {
		goto a
	}
	Fn9343(m, l0, l0, a4, l0+80)
	a = m.M
	tC = m.ExcPending
	if tC != 0 {
		goto b
	}
	goto a
bM:
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if tr == 255 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	hy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hy < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hy, b+32)
	a = m.M
	ts = m.ExcPending
	if ts != 0 {
		goto b
	}
	goto a
bJ:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if a3 == 255 {
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a3 == 252 {
		goto dU
	}
	hs = a3
dV:
	if a3 == 253 {
		goto dW
	}
	ht = hs
dX:
	if int32(uint32(tl)>>(uint(ht)%32))&1 != 0 {
		goto dY
	}
	hu = 2
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hv < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hv, b+32)
	a = m.M
	tm = m.ExcPending
	if tm != 0 {
		goto b
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if tn == 0 {
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	to = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = to - 1
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	if hx != 0 {
		goto a
	}
	tp = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, tp)
	a = m.M
	tq = m.ExcPending
	if tq != 0 {
		goto b
	}
	goto a
bO:
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s8 == 255 {
		goto a
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if s9&1 == 0 {
		goto d0
	}
	if c == 0 {
		aa = 3
		goto p
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ho != 5 {
		goto d1
	}
	iw = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_eq(iw, iw) != 0 {
		goto aw
	}
	cq = -1
ax:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if cq == 0 {
		goto d2
	}
	if a2 < 0 {
		goto a
	}
	Fn9343(m, l0, l0, a2, l0+80)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto b
	}
	goto a
bG:
	hm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hm < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hm, d)
	a = m.M
	s7 = m.ExcPending
	if s7 != 0 {
		goto b
	}
	goto a
bT:
	s5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s5&3 + 1
	hl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hl < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hl, b+32)
	a = m.M
	s6 = m.ExcPending
	if s6 != 0 {
		goto b
	}
	goto a
bx:
	hk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hk < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hk, c)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto b
	}
	goto a
bN:
	if A == 0 {
		goto ay
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if sz == 255 {
		goto a
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if sA == 255 {
		goto a
	}
	gS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	sB = m.G0
	aT = sB - 16
	m.G0 = aT
	sC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if sC == 252 {
		goto d3
	}
	a1 = gS&1 | 2
L:
	*(*int32)(unsafe.Add(a, uint32(b+32)+8)) = a1
	O = 0
q:
	m.G0 = aT + 16
	if O != 0 {
		goto ay
	}
	hg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= hg {
		goto d4
	}
d5:
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if sZ == 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s0 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = s0 - 1
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hi != 0 {
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, s1)
	a = m.M
	s2 = m.ExcPending
	if s2 != 0 {
		goto b
	}
	goto a
bF:
	if A == 0 {
		goto az
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if sf == 255 {
		goto a
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if sg == 255 {
		goto a
	}
	b6 = b + 32
	sh = m.G0
	aR = sh - 16
	m.G0 = aR
	aS = -1
	si = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if si != 252 {
		K = aS
		goto r
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if sj != 6 {
		K = aS
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(Y)+16)))
	if 57 < b7 {
		goto w
	}
	sk = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if b7 <= 47 {
		goto d6
	}
d7:
	sm = Fn11349(m, Y+16, sk, aR+12)
	a = m.M
	if sm == 0 {
		goto w
	}
	sn = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	so = Fn11333(m, gM, sn)
	a = m.M
	J = so
d8:
	if J == 0 {
		K = aS
		goto r
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if sq == 254 {
		K = aS
		goto r
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	sr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = sr
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8
	b9 = 0
	if gN&65280 == b9 {
		K = b9
		goto r
	}
	ss = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ss + 1
	K = b9
r:
	m.G0 = aR + 16
	if K != 0 {
		goto az
	}
	gO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= gO {
		goto d9
	}
ea:
	su = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if su == 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sv = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = sv - 1
	*(*int32)(unsafe.Add(a, uint32(gP))) = gQ
	if gQ != 0 {
		goto a
	}
	sw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, sw)
	a = m.M
	sx = m.ExcPending
	if sx != 0 {
		goto b
	}
	goto a
bH:
	rH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if rH == 255 {
		goto a
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if rI == 255 {
		goto a
	}
	H = b + 32
	gD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	rJ = m.G0
	aN = rJ - 16
	m.G0 = aN
	u = -1
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch gE - 6 {
	case 0:
		n = u
		goto e
	case 1:
		goto aA
	default:
	}
	switch gE - 252 {
	case 0:
		n = u
		goto e
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gD&1 | 2
s:
	n = 0
e:
	m.G0 = aN + 16
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if n == 0 {
		goto eb
	}
	if aQ < 0 {
		goto a
	}
	Fn9343(m, l0, l0, aQ, l0+80)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto b
	}
	goto a
bE:
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if rx == 255 {
		goto a
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ry == 255 {
		goto a
	}
	rz = Fn9348(m, b+32, c, d, base.B2i32(j != 98))
	a = m.M
	rA = m.ExcPending
	if rA != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if rz == 0 {
		goto ec
	}
	if aM < 0 {
		goto a
	}
	Fn9343(m, l0, l0, aM, l0+80)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto b
	}
	goto a
bS:
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q4 == 255 {
		goto a
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q5 == 255 {
		goto a
	}
	q6 = m.G0
	aI = q6 - 16
	m.G0 = aI
	F = -1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if base.B2i32(gu != 253)&base.B2i32(gu != 7) != 0 {
		t = F
		goto j
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 6 < uint32(gv) {
		t = F
		goto j
	}
	if int32(1)<<(uint(gv)%32)&82 == 0 {
		t = F
		goto j
	}
	q7 = m.G0
	aJ = q7 - 16
	m.G0 = aJ
	gw = -1
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch q8 - 2 {
	case 0:
		goto ed
	case 1:
		goto ee
	case 2:
		goto ef
	case 3:
		goto eg
	case 4:
		goto eh
	default:
		b2 = gw
	}
aB:
	m.G0 = aJ + 16
	if b2 == -1 {
		t = F
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if rp == 253 {
		goto ei
	}
ej:
	if b3 != 0 {
		goto ek
	}
	gy = 2
el:
	*(*int32)(unsafe.Add(a, uint32(b+32)+8)) = gy
	t = 0
j:
	m.G0 = aI + 16
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t == 0 {
		goto em
	}
	if aL < 0 {
		goto a
	}
	Fn9343(m, l0, l0, aL, l0+80)
	a = m.M
	rw = m.ExcPending
	if rw != 0 {
		goto b
	}
	goto a
bQ:
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if qv == 255 {
		goto a
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if qw == 255 {
		goto a
	}
	qx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	qy = m.G0
	U = qy - 16
	m.G0 = U
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if qz == 7 {
		goto en
	}
	gr = -1
eo:
	m.G0 = U + 16
	aH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gr == 0 {
		goto ep
	}
	if aH < 0 {
		goto a
	}
	Fn9343(m, l0, l0, aH, l0+80)
	a = m.M
	q3 = m.ExcPending
	if q3 != 0 {
		goto b
	}
	goto a
bR:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fV == 255 {
		goto a
	}
	if fV == 7 {
		goto eq
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fZ < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fZ, l0+80)
	a = m.M
	qu = m.ExcPending
	if qu != 0 {
		goto b
	}
	goto a
bP:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fS == 255 {
		goto a
	}
	if fS != 7 {
		goto aC
	}
	qj = *(*int32)(unsafe.Add(a, uint32(c)))
	qk = *(*int32)(unsafe.Add(a, uint32(qj)+24))
	if qk != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	fT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fT < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fT, b+32)
	a = m.M
	ql = m.ExcPending
	if ql != 0 {
		goto b
	}
	goto a
bI:
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p9 == 255 {
		goto a
	}
	fO = b + 32
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if qa == 6 {
		goto er
	}
	fP = -1
es:
	az = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fP == 0 {
		goto et
	}
	if az < 0 {
		goto a
	}
	Fn9343(m, l0, l0, az, l0+80)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto b
	}
	goto a
bA:
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p0 == 255 {
		goto a
	}
	p1 = Fn9352(m, b+32, c)
	a = m.M
	p2 = m.ExcPending
	if p2 != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if p1 == 0 {
		goto eu
	}
	if ay < 0 {
		goto a
	}
	Fn9343(m, l0, l0, ay, l0+80)
	a = m.M
	p8 = m.ExcPending
	if p8 != 0 {
		goto b
	}
	goto a
bB:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch pP - 253 {
	case 0:
		goto ev
	default:
	case 2:
		goto a
	}
	pR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	pS = Fn9402(m, b+32, pR, c)
	a = m.M
	pT = m.ExcPending
	if pT != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if pS == 0 {
		goto ew
	}
	if ax < 0 {
		goto a
	}
	Fn9343(m, l0, l0, ax, l0+80)
	a = m.M
	pZ = m.ExcPending
	if pZ != 0 {
		goto b
	}
	goto a
bv:
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	switch pF - 253 {
	case 0:
		goto ex
	default:
	case 2:
		goto a
	}
	pH = Fn9401(m, b+32, j, c)
	a = m.M
	pI = m.ExcPending
	if pI != 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if pH == 0 {
		goto ey
	}
	if aw < 0 {
		goto a
	}
	Fn9343(m, l0, l0, aw, l0+80)
	a = m.M
	pO = m.ExcPending
	if pO != 0 {
		goto b
	}
	goto a
bz:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if pu == 255 {
		goto a
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= fC {
		goto ez
	}
	fD = j
eA:
	px = Fn9351(m, b+32, fD&255, c)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if px == 0 {
		goto eB
	}
	if av < 0 {
		goto a
	}
	Fn9343(m, l0, l0, av, l0+80)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto b
	}
	goto a
by:
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if pj == 255 {
		goto a
	}
	pk = Fn9351(m, b+32, j, c)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if pk == 0 {
		goto eC
	}
	if 0 <= au {
		goto eD
	}
eE:
	fB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fB < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fB, l0+80)
	a = m.M
	pt = m.ExcPending
	if pt != 0 {
		goto b
	}
	goto a
bL:
	if A == 0 {
		goto f
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fi == 255 {
		goto a
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if oC == 255 {
		goto a
	}
	if fi != 252 {
		goto f
	}
	fj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fj < 0 {
		goto f
	}
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+40))
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(oE+fj<<5)+28)))
	if oF&48 != 16 {
		goto f
	}
	fk = 16
	bG = b + fk
	oG = m.G0
	as = oG - fk
	m.G0 = as
	at = -1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if oH != 252 {
		E = at
		goto t
	}
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if oI != 6 {
		E = at
		goto t
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(T)+16)))
	if 57 < bH {
		goto x
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if bH <= 47 {
		goto eF
	}
eG:
	oL = Fn11349(m, T+16, oJ, as+12)
	a = m.M
	if oL == 0 {
		goto x
	}
	oM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	oN = Fn11333(m, fl, oM)
	a = m.M
	D = oN
eH:
	if D == 0 {
		E = at
		goto t
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if oP == 254 {
		E = at
		goto t
	}
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	oQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = oQ
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI
	bJ = 0
	if fm&65280 == bJ {
		E = bJ
		goto t
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = oR + 1
	E = bJ
t:
	m.G0 = as + 16
	if E != 0 {
		goto f
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	oT = Fn9351(m, b, oS, b+16)
	a = m.M
	oU = m.ExcPending
	if oU != 0 {
		goto b
	}
	if oT == 0 {
		goto eI
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if pe == 0 {
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pf = *(*int32)(unsafe.Add(a, uint32(bL)))
	fv = pf - 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fv
	if fv != 0 {
		goto f
	}
	Fn11804(m, bL)
	a = m.M
	pg = m.ExcPending
	if pg != 0 {
		goto b
	}
f:
	fw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= fw {
		goto eJ
	}
eK:
	fx = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fx < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fx, l0+80)
	a = m.M
	pi = m.ExcPending
	if pi != 0 {
		goto b
	}
	goto a
bw:
	if A != 0 {
		goto eL
	}
eM:
	if d != 0 {
		goto eN
	}
eO:
	switch j - 26 {
	case 0:
		goto eP
	case 1:
		goto eQ
	default:
	}
	if A^1|base.B2i32(j != 28) != 0 {
		goto c
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if nr != 252 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eQ < 0 {
		goto c
	}
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+40))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt+eQ<<5)+28)))
	if nu&48 != 16 {
		goto c
	}
	nv = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	if nv == 1 {
		goto eR
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	nA = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ap = nz + nA<<4
eS:
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if nB == 255 {
		goto a
	}
	eR = 16
	bC = b + eR
	nC = m.G0
	aq = nC - eR
	m.G0 = aq
	ar = -1
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if nD != 252 {
		C = ar
		goto u
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if nE != 6 {
		C = ar
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = int32(*(*int8)(unsafe.Add(a, uint32(S)+16)))
	if 57 < bD {
		goto y
	}
	nF = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if bD <= 47 {
		goto eT
	}
eU:
	nH = Fn11349(m, S+16, nF, aq+12)
	a = m.M
	if nH == 0 {
		goto y
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	nJ = Fn11333(m, eS, nI)
	a = m.M
	B = nJ
eV:
	if B == 0 {
		C = ar
		goto u
	}
	nL = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if nL == 254 {
		C = ar
		goto u
	}
	bE = *(*int32)(unsafe.Add(a, uint32(B)))
	nM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = nM
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE
	bF = 0
	if eT&65280 == bF {
		C = bF
		goto u
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = nN + 1
	C = bF
u:
	m.G0 = aq + 16
	if C != 0 {
		goto c
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+8)))
	if eU == 254 {
		goto eW
	}
	if eU == 253 {
		goto aD
	}
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if n3 == 253 {
		goto aD
	}
	e1 = b + 16
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	n5 = Fn9400(m, e1, n4, e1, ap)
	a = m.M
	n6 = m.ExcPending
	if n6 != 0 {
		goto b
	}
	if n5 != -1 {
		goto eX
	}
aD:
	e2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= e2 {
		goto eY
	}
eZ:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= e3 {
		goto e0
	}
e1:
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if n9 == 0 {
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oa = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = oa - 1
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e5 != 0 {
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, ob)
	a = m.M
	oc = m.ExcPending
	if oc != 0 {
		goto b
	}
	goto a
bu:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ei == 255 {
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ej == 255 {
		goto a
	}
	if ei == 253 {
		goto M
	}
	if ej == 253 {
		goto M
	}
	l7 = Fn9400(m, b+32, j, c, d)
	a = m.M
	l8 = m.ExcPending
	if l8 != 0 {
		goto b
	}
	if l7 != 0 {
		goto M
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ek {
		goto e2
	}
e3:
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ma == 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mb = *(*int32)(unsafe.Add(a, uint32(el)))
	em = mb - 1
	*(*int32)(unsafe.Add(a, uint32(el))) = em
	if em != 0 {
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, mc)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto b
	}
	goto a
M:
	en = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if en < 0 {
		goto a
	}
	Fn9343(m, l0, l0, en, l0+80)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto b
	}
	goto a
e2:
	Fn9343(m, l0, l0, ek, b+32)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto b
	}
	goto e3
eL:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mf == 255 {
		goto a
	}
	goto eM
eN:
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if mg == 255 {
		goto a
	}
	goto eO
c:
	fg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= fg {
		goto e4
	}
e5:
	fh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if fh < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fh, l0+80)
	a = m.M
	oB = m.ExcPending
	if oB != 0 {
		goto b
	}
	goto a
eQ:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if base.B2i32(es != 253)&base.B2i32(es != 7) != 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ms < 0 {
		goto c
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	if mt == 1 {
		goto e6
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	my = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ao = mx + my<<4
e7:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if mz == 255 {
		goto a
	}
	mA = Fn9348(m, b+16, c, d, 0)
	a = m.M
	mB = m.ExcPending
	if mB != 0 {
		goto b
	}
	if mA != 0 {
		goto c
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+8)))
	if et == 254 {
		goto e8
	}
	if et == 253 {
		goto aE
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if mR == 253 {
		goto aE
	}
	eA = b + 16
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	mT = Fn9400(m, eA, mS, eA, ao)
	a = m.M
	mU = m.ExcPending
	if mU != 0 {
		goto b
	}
	if mT != -1 {
		goto e9
	}
aE:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= eB {
		goto fa
	}
fb:
	eC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= eC {
		goto fc
	}
fd:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if mX == 0 {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mY = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = mY - 1
	*(*int32)(unsafe.Add(a, uint32(eD))) = eE
	if eE != 0 {
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, mZ)
	a = m.M
	m0 = m.ExcPending
	if m0 != 0 {
		goto b
	}
	goto a
eP:
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mh == 253 {
		goto c
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if mi == 253 {
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	mk = Fn9400(m, b+32, mj&255, c, d)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto b
	}
	if mk != 0 {
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= eo {
		goto fe
	}
ff:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ep {
		goto fg
	}
fh:
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if mo == 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mp = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = mp - 1
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	if er != 0 {
		goto a
	}
	mq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, mq)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto b
	}
	goto a
fe:
	Fn9343(m, l0, l0, eo, b+32)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto b
	}
	goto ff
fg:
	Fn9343(m, l0, l0, ep, b+32)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto b
	}
	goto fh
e6:
	mu = *(*int32)(unsafe.Add(a, uint32(l0)))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+124))
	mw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ao = mv + mw<<4
	goto e7
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	mC = *(*int32)(unsafe.Add(a, uint32(c)))
	mD = Fn11286(m, mC)
	a = m.M
	mE = m.ExcPending
	if mE != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mD
	mF = Fn9346(m, b+32, d)
	a = m.M
	mG = m.ExcPending
	if mG != 0 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= eu {
		goto fi
	}
fj:
	ev = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= ev {
		goto fk
	}
fl:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if mJ == 0 {
		goto aF
	}
	ew = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mK = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = mK - 1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	if ex != 0 {
		goto aF
	}
	mL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, mL)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto b
	}
aF:
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if mN == 0 {
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mO = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = mO - 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	if ez != 0 {
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, mP)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto b
	}
	goto a
fi:
	Fn9343(m, l0, l0, eu, l0+80)
	a = m.M
	mH = m.ExcPending
	if mH != 0 {
		goto b
	}
	goto fj
fk:
	Fn9343(m, l0, l0, ev, b+32)
	a = m.M
	mI = m.ExcPending
	if mI != 0 {
		goto b
	}
	goto fl
e9:
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if m1 == 253 {
		goto fm
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = m5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB
	if eF&65280 == 0 {
		goto aG
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = m6 + 1
aG:
	m7 = Fn9344(m, b+32, b+16, d)
	a = m.M
	m8 = m.ExcPending
	if m8 != 0 {
		goto b
	}
	if m7 == 0 {
		goto fn
	}
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if nj == 0 {
		goto aH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nk = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = nk - 1
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if eN != 0 {
		goto aH
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, nl)
	a = m.M
	nm = m.ExcPending
	if nm != 0 {
		goto b
	}
aH:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if nn == 0 {
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(b)+32))
	no = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = no - 1
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP
	if eP != 0 {
		goto c
	}
	np = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, np)
	a = m.M
	nq = m.ExcPending
	if nq != 0 {
		goto b
	}
	goto c
fa:
	Fn9343(m, l0, l0, eB, l0+80)
	a = m.M
	mV = m.ExcPending
	if mV != 0 {
		goto b
	}
	goto fb
fc:
	Fn9343(m, l0, l0, eC, l0+80)
	a = m.M
	mW = m.ExcPending
	if mW != 0 {
		goto b
	}
	goto fd
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 509
	m2 = *(*int32)(unsafe.Add(a, uint32(c)))
	m3 = Fn11286(m, m2)
	a = m.M
	m4 = m.ExcPending
	if m4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = m3
	goto aG
fn:
	eG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= eG {
		goto fo
	}
fp:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= eH {
		goto fq
	}
fr:
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if nb == 0 {
		goto aI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nc = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = nc - 1
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	if eJ != 0 {
		goto aI
	}
	nd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, nd)
	a = m.M
	ne = m.ExcPending
	if ne != 0 {
		goto b
	}
aI:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if nf == 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ng = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = ng - 1
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	if eL != 0 {
		goto a
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, nh)
	a = m.M
	ni = m.ExcPending
	if ni != 0 {
		goto b
	}
	goto a
fo:
	Fn9343(m, l0, l0, eG, b+16)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto b
	}
	goto fp
fq:
	Fn9343(m, l0, l0, eH, b+32)
	a = m.M
	na = m.ExcPending
	if na != 0 {
		goto b
	}
	goto fr
eR:
	nw = *(*int32)(unsafe.Add(a, uint32(l0)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+124))
	ny = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ap = nx + ny<<4
	goto eS
y:
	nK = Fn11331(m, eS, S)
	a = m.M
	B = nK
	goto eV
eT:
	if bD != 45 {
		goto y
	}
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(S)+17)))
	if uint32((nG-58)&255) < 246 {
		goto y
	}
	goto eU
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	nO = *(*int32)(unsafe.Add(a, uint32(c)))
	nP = Fn11286(m, nO)
	a = m.M
	nQ = m.ExcPending
	if nQ != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nP
	nR = Fn9350(m, b+32, d)
	a = m.M
	nS = m.ExcPending
	if nS != 0 {
		goto b
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= eV {
		goto fs
	}
ft:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= eW {
		goto fu
	}
fv:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if nV == 0 {
		goto aJ
	}
	eX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nW = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = nW - 1
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	if eY != 0 {
		goto aJ
	}
	nX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, nX)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto b
	}
aJ:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if nZ == 0 {
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = n0 - 1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e0
	if e0 != 0 {
		goto a
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, n1)
	a = m.M
	n2 = m.ExcPending
	if n2 != 0 {
		goto b
	}
	goto a
fs:
	Fn9343(m, l0, l0, eV, l0+80)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto b
	}
	goto ft
fu:
	Fn9343(m, l0, l0, eW, b+32)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto b
	}
	goto fv
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	od = *(*int32)(unsafe.Add(a, uint32(c)))
	oe = Fn11286(m, od)
	a = m.M
	of = m.ExcPending
	if of != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oe
	og = Fn9345(m, b+32, b+16, d)
	a = m.M
	oh = m.ExcPending
	if oh != 0 {
		goto b
	}
	if og == 0 {
		goto fw
	}
	os = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if os == 0 {
		goto aK
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ot = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = ot - 1
	*(*int32)(unsafe.Add(a, uint32(fc))) = fd
	if fd != 0 {
		goto aK
	}
	ou = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, ou)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto b
	}
aK:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ow == 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ox = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = ox - 1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if ff != 0 {
		goto c
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, oy)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto b
	}
	goto c
eY:
	Fn9343(m, l0, l0, e2, l0+80)
	a = m.M
	n7 = m.ExcPending
	if n7 != 0 {
		goto b
	}
	goto eZ
e0:
	Fn9343(m, l0, l0, e3, l0+80)
	a = m.M
	n8 = m.ExcPending
	if n8 != 0 {
		goto b
	}
	goto e1
fw:
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= e6 {
		goto fx
	}
fy:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= e7 {
		goto fz
	}
fA:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if ok == 0 {
		goto aL
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ol = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = ol - 1
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	if e9 != 0 {
		goto aL
	}
	om = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, om)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto b
	}
aL:
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if oo == 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	op = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = op - 1
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	if fb != 0 {
		goto a
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, oq)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto b
	}
	goto a
fx:
	Fn9343(m, l0, l0, e6, b+16)
	a = m.M
	oi = m.ExcPending
	if oi != 0 {
		goto b
	}
	goto fy
fz:
	Fn9343(m, l0, l0, e7, b+32)
	a = m.M
	oj = m.ExcPending
	if oj != 0 {
		goto b
	}
	goto fA
e4:
	Fn9343(m, l0, l0, fg, l0+80)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto b
	}
	goto e5
x:
	oO = Fn11331(m, fl, T)
	a = m.M
	D = oO
	goto eH
eF:
	if bH != 45 {
		goto x
	}
	oK = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	if uint32((oK-58)&255) < 246 {
		goto x
	}
	goto eG
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 508
	oV = *(*int32)(unsafe.Add(a, uint32(c)))
	oW = Fn11286(m, oV)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oW
	oY = Fn9345(m, b+32, b, d)
	a = m.M
	oZ = m.ExcPending
	if oZ != 0 {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= fn {
		goto fB
	}
fC:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if o2 == 0 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	fp = o3 - 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fp
	if fp != 0 {
		goto aM
	}
	Fn11804(m, bK)
	a = m.M
	o4 = m.ExcPending
	if o4 != 0 {
		goto b
	}
aM:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if o5 == 0 {
		goto aN
	}
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	o6 = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = o6 - 1
	*(*int32)(unsafe.Add(a, uint32(fq))) = fr
	if fr != 0 {
		goto aN
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, o7)
	a = m.M
	o8 = m.ExcPending
	if o8 != 0 {
		goto b
	}
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 <= fs {
		goto fD
	}
fE:
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pa == 0 {
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pb = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = pb - 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fu != 0 {
		goto a
	}
	pc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, pc)
	a = m.M
	pd = m.ExcPending
	if pd != 0 {
		goto b
	}
	goto a
fB:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if o0&254 == 132 {
		goto fF
	}
	fo = b + 16
fG:
	Fn9343(m, l0, l0, fn, fo)
	a = m.M
	o1 = m.ExcPending
	if o1 != 0 {
		goto b
	}
	goto fC
fF:
	fo = b
	goto fG
fD:
	Fn9343(m, l0, l0, fs, b+32)
	a = m.M
	o9 = m.ExcPending
	if o9 != 0 {
		goto b
	}
	goto fE
eJ:
	Fn9343(m, l0, l0, fw, l0+80)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto b
	}
	goto eK
eC:
	if 0 <= au {
		goto fH
	}
fI:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= fy {
		goto fJ
	}
fK:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if po == 0 {
		goto a
	}
	fz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pp = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = pp - 1
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	if fA != 0 {
		goto a
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, pq)
	a = m.M
	pr = m.ExcPending
	if pr != 0 {
		goto b
	}
	goto a
fH:
	Fn9343(m, l0, l0, au, b+32)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto b
	}
	goto fI
fJ:
	Fn9343(m, l0, l0, fy, b+32)
	a = m.M
	pn = m.ExcPending
	if pn != 0 {
		goto b
	}
	goto fK
eD:
	Fn9343(m, l0, l0, au, l0+80)
	a = m.M
	ps = m.ExcPending
	if ps != 0 {
		goto b
	}
	goto eE
ez:
	Fn9343(m, l0, l0, fC, c)
	a = m.M
	pv = m.ExcPending
	if pv != 0 {
		goto b
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	fD = pw
	goto eA
eB:
	if 0 <= av {
		goto fL
	}
fM:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pA == 0 {
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pB = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = pB - 1
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF
	if fF != 0 {
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, pC)
	a = m.M
	pD = m.ExcPending
	if pD != 0 {
		goto b
	}
	goto a
fL:
	Fn9343(m, l0, l0, av, b+32)
	a = m.M
	pz = m.ExcPending
	if pz != 0 {
		goto b
	}
	goto fM
ex:
	fG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fG < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fG, l0+80)
	a = m.M
	pG = m.ExcPending
	if pG != 0 {
		goto b
	}
	goto a
ey:
	if 0 <= aw {
		goto fN
	}
fO:
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pK == 0 {
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pL = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = pL - 1
	*(*int32)(unsafe.Add(a, uint32(fH))) = fI
	if fI != 0 {
		goto a
	}
	pM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, pM)
	a = m.M
	pN = m.ExcPending
	if pN != 0 {
		goto b
	}
	goto a
fN:
	Fn9343(m, l0, l0, aw, b+32)
	a = m.M
	pJ = m.ExcPending
	if pJ != 0 {
		goto b
	}
	goto fO
ev:
	fJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fJ < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fJ, l0+80)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto b
	}
	goto a
ew:
	if 0 <= ax {
		goto fP
	}
fQ:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if pV == 0 {
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pW = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = pW - 1
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	if fL != 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, pX)
	a = m.M
	pY = m.ExcPending
	if pY != 0 {
		goto b
	}
	goto a
fP:
	Fn9343(m, l0, l0, ax, b+32)
	a = m.M
	pU = m.ExcPending
	if pU != 0 {
		goto b
	}
	goto fQ
eu:
	if 0 <= ay {
		goto fR
	}
fS:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if p4 == 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	p5 = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = p5 - 1
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	if fN != 0 {
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, p6)
	a = m.M
	p7 = m.ExcPending
	if p7 != 0 {
		goto b
	}
	goto a
fR:
	Fn9343(m, l0, l0, ay, b+32)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto b
	}
	goto fS
er:
	qb = *(*int32)(unsafe.Add(a, uint32(c)))
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+12))
	*(*int32)(unsafe.Add(a, uint32(fO)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(fO))) = qc
	fP = 0
	goto es
et:
	if 0 <= az {
		goto fT
	}
fU:
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if qe == 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qf = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = qf - 1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	if fR != 0 {
		goto a
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, qg)
	a = m.M
	qh = m.ExcPending
	if qh != 0 {
		goto b
	}
	goto a
fT:
	Fn9343(m, l0, l0, az, b+32)
	a = m.M
	qd = m.ExcPending
	if qd != 0 {
		goto b
	}
	goto fU
aC:
	fU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fU < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fU, l0+80)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto b
	}
	goto a
eq:
	qn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qo
	fW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if fW < 0 {
		goto a
	}
	Fn9343(m, l0, l0, fW, b+32)
	a = m.M
	qp = m.ExcPending
	if qp != 0 {
		goto b
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if qq == 0 {
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qr = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = qr - 1
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	if fY != 0 {
		goto a
	}
	qs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, qs)
	a = m.M
	qt = m.ExcPending
	if qt != 0 {
		goto b
	}
	goto a
en:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if bM == 6 {
		goto fV
	}
	if qx != 0 {
		goto fW
	}
	gd = 2
	if uint32(bM) <= uint32(gd) {
		goto fX
	}
	gk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if gk == 0 {
		goto aO
	}
	qT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = qT + 20
	gl = gk * 24
fY:
	qU = int32(*(*uint8)(unsafe.Add(a, uint32(aG-12))))
	if qU != 0 {
		goto fZ
	}
f0:
	gp = 24
	gq = gl - gp
	if gq != 0 {
		aG = aG + gp
		gl = gq
		goto fY
	}
aO:
	V = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b+32)+8)) = V
	gr = 0
	goto eo
A:
	V = 3
	goto z
fV:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	f0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if f0 == 0 {
		goto f1
	}
	bN = f0
f2:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(bO+(qC|bN)<<2)))
	if f1 == -1 {
		goto f3
	}
	bP = f1 + bO
	f2 = *(*int32)(unsafe.Add(a, uint32(bP)+20))
	if f2 == r {
		bR = bP
		goto aP
	}
	aA = bP
	aB = f2
f4:
	qD = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if qD != bN {
		goto N
	}
	if aB == 0 {
		goto N
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	qE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if f3 != qE {
		goto N
	}
	qF = Fn28009(m, aB+16, r+16, f3)
	a = m.M
	if qF == 0 {
		bR = aA
		goto aP
	}
N:
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if f4 == -1 {
		goto f5
	}
	bQ = f4 + bO
	f5 = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if f5 != r {
		aA = bQ
		aB = f5
		goto f4
	}
	bR = bQ
aP:
	bS = bR
aQ:
	if bS != 0 {
		goto A
	}
	goto aO
f1:
	qA = Fn11774(m, r)
	a = m.M
	qB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bN = qB
	goto f2
f3:
	bS = 0
	goto aQ
f5:
	bS = 0
	goto aQ
fW:
	f6 = 2
	if bM != 4 {
		V = f6
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	f7 = 0
	qG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if qG&4 != 0 {
		goto f6
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(f9+(qK|aC)<<2)))
	if ga == -1 {
		bT = f7
		goto O
	}
	gb = ga
f7:
	aD = gb + f9
	qL = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if qL != aC {
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	if qM != 0 {
		goto aR
	}
	bU = aD
aS:
	if bU == 0 {
		V = f6
		goto z
	}
	goto A
O:
	bU = bT
	goto aS
f6:
	qH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(aC) < uint32(qH) {
		goto f8
	}
f9:
	bU = 0
	goto aS
f8:
	qI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f8 = qI + aC<<4
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+8)))
	if qJ != 0 {
		bT = f8
		goto O
	}
	goto f9
ga:
	bT = f7
	goto O
aR:
	gc = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if gc != -1 {
		gb = gc
		goto f7
	}
	goto ga
fX:
	s = *(*int32)(unsafe.Add(a, _consts[40]))
	ge = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ge == 0 {
		goto gb
	}
	bV = ge
gc:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	qP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(bW+(qP|bV)<<2)))
	if gf == -1 {
		goto gd
	}
	bX = gf + bW
	gg = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if gg == s {
		bZ = bX
		goto aT
	}
	aE = bX
	aF = gg
ge:
	qQ = *(*int32)(unsafe.Add(a, uint32(aE)+16))
	if qQ != bV {
		goto P
	}
	if aF == 0 {
		goto P
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	qR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if gh != qR {
		goto P
	}
	qS = Fn28009(m, aF+16, s+16, gh)
	a = m.M
	if qS == 0 {
		bZ = aE
		goto aT
	}
P:
	gi = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if gi == -1 {
		goto gf
	}
	bY = gi + bW
	gj = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if gj != s {
		aE = bY
		aF = gj
		goto ge
	}
	bZ = bY
aT:
	b0 = bZ
aU:
	if b0 != 0 {
		goto A
	}
	V = gd
	goto z
gb:
	qN = Fn11774(m, s)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = qO
	goto gc
gd:
	b0 = 0
	goto aU
gf:
	b0 = 0
	goto aU
fZ:
	gm = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(U))) = gm
	qV = *(*int32)(unsafe.Add(a, uint32(gm)+4))
	if qV&64 != 0 {
		goto gg
	}
	gn = 262
gh:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = gn
	qW = Fn11685(m, c, U)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto b
	}
	if qW == 0 {
		goto A
	}
	goto f0
gg:
	gn = 6
	goto gh
ep:
	if 0 <= aH {
		goto gi
	}
gj:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if qZ == 0 {
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	q0 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = q0 - 1
	*(*int32)(unsafe.Add(a, uint32(gs))) = gt
	if gt != 0 {
		goto a
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, q1)
	a = m.M
	q2 = m.ExcPending
	if q2 != 0 {
		goto b
	}
	goto a
gi:
	Fn9343(m, l0, l0, aH, b+32)
	a = m.M
	qY = m.ExcPending
	if qY != 0 {
		goto b
	}
	goto gj
k:
	*(*int32)(unsafe.Add(a, uint32(aI+12))) = G
	b2 = 0
	goto aB
eh:
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(W)+16)))
	if 57 < b1 {
		goto B
	}
	rj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if b1 <= 47 {
		goto gk
	}
gl:
	rl = Fn11349(m, W+16, rj, aJ+12)
	a = m.M
	if rl == 0 {
		goto B
	}
	rm = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	rn = Fn11333(m, gx, rm)
	a = m.M
	G = rn
	goto k
eg:
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(y)<<1) {
		goto gm
	}
	if base.F64_lt(y, float64(-2.147483648e+09))|base.F64_gt(y, float64(2.147483647e+09)) != 0 {
		goto gn
	}
	aK = base.I32_trunc_sat_f64_s(y)
	cC = y
aV:
	if base.F64_ne(cC, base.F64_convert_i32_s(aK)) != 0 {
		b2 = gw
		goto aB
	}
	rh = *(*int32)(unsafe.Add(a, uint32(d)))
	ri = Fn11333(m, rh, aK)
	a = m.M
	G = ri
	goto k
ef:
	rd = *(*int32)(unsafe.Add(a, uint32(d)))
	re = *(*int32)(unsafe.Add(a, uint32(c)))
	rf = Fn11333(m, rd, re)
	a = m.M
	G = rf
	goto k
ee:
	rb = *(*int32)(unsafe.Add(a, uint32(d)))
	rc = Fn11333(m, rb, 1)
	a = m.M
	G = rc
	goto k
ed:
	q9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ra = Fn11333(m, q9, 0)
	a = m.M
	G = ra
	goto k
gm:
	aK = 0
	cC = y
	goto aV
gn:
	rg = Fn11723(m, y)
	a = m.M
	vs = *(*float64)(unsafe.Add(a, uint32(c)))
	aK = rg
	cC = vs
	goto aV
B:
	ro = Fn11331(m, gx, W)
	a = m.M
	G = ro
	goto k
gk:
	if b1 != 45 {
		goto B
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(W)+17)))
	if uint32((rk-58)&255) < 246 {
		goto B
	}
	goto gl
ei:
	if b3 == 0 {
		t = F
		goto j
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+8)))
	if rq == 254 {
		t = F
		goto j
	}
	goto ej
ek:
	gy = 3
	goto el
em:
	if 0 <= aL {
		goto gp
	}
gq:
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if rs == 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rt = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = rt - 1
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	if gA != 0 {
		goto a
	}
	ru = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ru)
	a = m.M
	rv = m.ExcPending
	if rv != 0 {
		goto b
	}
	goto a
gp:
	Fn9343(m, l0, l0, aL, b+32)
	a = m.M
	rr = m.ExcPending
	if rr != 0 {
		goto b
	}
	goto gq
ec:
	if 0 <= aM {
		goto gr
	}
gs:
	rC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if rC == 0 {
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	rD = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = rD - 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	if gC != 0 {
		goto a
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, rE)
	a = m.M
	rF = m.ExcPending
	if rF != 0 {
		goto b
	}
	goto a
gr:
	Fn9343(m, l0, l0, aM, b+32)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto b
	}
	goto gs
aA:
	rK = m.G0
	aO = rK - 16
	m.G0 = aO
	gF = -1
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch rL - 2 {
	case 0:
		goto gt
	case 1:
		goto gu
	case 2:
		goto gv
	case 3:
		goto gw
	case 4:
		goto gx
	default:
		b5 = gF
	}
aW:
	m.G0 = aO + 16
	if b5 == -1 {
		n = u
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r2 == 253 {
		goto gy
	}
gz:
	if gD&1 == 0 {
		goto gA
	}
	if k == 0 {
		goto gB
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if gI != 5 {
		goto gC
	}
	iu = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_ne(iu, iu) != 0 {
		n = u
		goto e
	}
gD:
	r7 = Fn11668(m, k)
	a = m.M
	r8 = m.ExcPending
	if r8 != 0 {
		goto b
	}
	if r7 != 0 {
		goto gE
	}
	gJ = 3
gF:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gJ
	goto s
l:
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = I
	b5 = 0
	goto aW
gx:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(X)+16)))
	if 57 < b4 {
		goto C
	}
	rW = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if b4 <= 47 {
		goto gG
	}
gH:
	rY = Fn11349(m, X+16, rW, aO+12)
	a = m.M
	if rY == 0 {
		goto C
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	r0 = Fn11333(m, gG, rZ)
	a = m.M
	I = r0
	goto l
gw:
	z = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(z)<<1) {
		goto gI
	}
	if base.F64_lt(z, float64(-2.147483648e+09))|base.F64_gt(z, float64(2.147483647e+09)) != 0 {
		goto gJ
	}
	aP = base.I32_trunc_sat_f64_s(z)
	cD = z
aX:
	if base.F64_ne(cD, base.F64_convert_i32_s(aP)) != 0 {
		b5 = gF
		goto aW
	}
	rU = *(*int32)(unsafe.Add(a, uint32(c)))
	rV = Fn11333(m, rU, aP)
	a = m.M
	I = rV
	goto l
gv:
	rQ = *(*int32)(unsafe.Add(a, uint32(c)))
	rR = *(*int32)(unsafe.Add(a, uint32(d)))
	rS = Fn11333(m, rQ, rR)
	a = m.M
	I = rS
	goto l
gu:
	rO = *(*int32)(unsafe.Add(a, uint32(c)))
	rP = Fn11333(m, rO, 1)
	a = m.M
	I = rP
	goto l
gt:
	rM = *(*int32)(unsafe.Add(a, uint32(c)))
	rN = Fn11333(m, rM, 0)
	a = m.M
	I = rN
	goto l
gI:
	aP = 0
	cD = z
	goto aX
gJ:
	rT = Fn11723(m, z)
	a = m.M
	vt = *(*float64)(unsafe.Add(a, uint32(d)))
	aP = rT
	cD = vt
	goto aX
C:
	r1 = Fn11331(m, gG, X)
	a = m.M
	I = r1
	goto l
gG:
	if b4 != 45 {
		goto C
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if uint32((rX-58)&255) < 246 {
		goto C
	}
	goto gH
gy:
	if k == 0 {
		n = u
		goto e
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if r3 == 254 {
		n = u
		goto e
	}
	goto gz
gA:
	if k == 0 {
		goto gK
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if r4 == 1 {
		goto gL
	}
	gH = 3
gM:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = gH
	goto s
gK:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 2
	goto s
gL:
	gH = 2
	goto gM
gB:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 3
	goto s
gC:
	if gI != 253 {
		goto gD
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(k)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+24))
	if r6 == 0 {
		n = u
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 2
	goto s
gE:
	gJ = 2
	goto gF
eb:
	if 0 <= aQ {
		goto gN
	}
gO:
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if sa == 0 {
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+32))
	sb = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = sb - 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	if gL != 0 {
		goto a
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, sc)
	a = m.M
	sd = m.ExcPending
	if sd != 0 {
		goto b
	}
	goto a
gN:
	Fn9343(m, l0, l0, aQ, b+32)
	a = m.M
	r9 = m.ExcPending
	if r9 != 0 {
		goto b
	}
	goto gO
az:
	gR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if gR < 0 {
		goto a
	}
	Fn9343(m, l0, l0, gR, l0+80)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto b
	}
	goto a
w:
	sp = Fn11331(m, gM, Y)
	a = m.M
	J = sp
	goto d8
d6:
	if b7 != 45 {
		goto w
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+17)))
	if uint32((sl-58)&255) < 246 {
		goto w
	}
	goto d7
d9:
	Fn9343(m, l0, l0, gO, b+32)
	a = m.M
	st = m.ExcPending
	if st != 0 {
		goto b
	}
	goto ea
ay:
	hj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hj < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hj, l0+80)
	a = m.M
	s3 = m.ExcPending
	if s3 != 0 {
		goto b
	}
	goto a
d3:
	Z = -1
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if sD != 6 {
		O = Z
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < ca {
		goto D
	}
	aU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ca <= 47 {
		goto gP
	}
gQ:
	cb = i + 16
	cc = aT + 12
	L = 0
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	cd = base.B2i32(gT == 45)
	gU = cb + cd
	ce = int32(*(*int8)(unsafe.Add(a, uint32(gU))))
	if base.B2i32(ce == 48)&base.B2i32(2 <= uint32(aU)) != 0 {
		w = L
		goto m
	}
	gV = aU - cd
	if 10 < gV {
		w = L
		goto m
	}
	if base.B2i32(gV == 10)&base.B2i32(51 <= ce) != 0 {
		w = L
		goto m
	}
	cf = ce - 48
	*(*int32)(unsafe.Add(a, uint32(cc))) = cf
	if gT == 45 {
		goto gR
	}
	gW = 1
gS:
	if aU != gW {
		goto gT
	}
	aV = cf
gU:
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if sG == 45 {
		goto gV
	}
	if aV < 0 {
		w = L
		goto m
	}
gW:
	w = 1
m:
	if w == 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	g2 = 0
	sH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if sH&4 != 0 {
		goto gX
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	sL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4+(sL|aW)<<2)))
	if g5 == -1 {
		ci = g2
		goto Q
	}
	g6 = g5
gY:
	aX = g6 + g4
	sM = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if sM != aW {
		goto aY
	}
	sN = *(*int32)(unsafe.Add(a, uint32(aX)+20))
	if sN != 0 {
		goto aY
	}
	cj = aX
aZ:
	N = cj
gZ:
	if N == 0 {
		O = Z
		goto q
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if a0 == 254 {
		O = Z
		goto q
	}
	if a0 == 1 {
		goto g0
	}
	he = 3
g1:
	if gS&1 == 0 {
		a1 = he
		goto L
	}
	if a0 != 5 {
		goto g2
	}
	iv = *(*float64)(unsafe.Add(a, uint32(N)))
	if base.F64_ne(iv, iv) != 0 {
		O = Z
		goto q
	}
g3:
	sW = Fn11668(m, N)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto b
	}
	if sW != 0 {
		goto g4
	}
	hf = 3
g5:
	a1 = hf
	goto L
D:
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g8 == 0 {
		goto g6
	}
	ck = g8
g7:
	cl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	sQ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(cl+(sQ|ck)<<2)))
	if g9 == -1 {
		goto g8
	}
	cm = g9 + cl
	ha = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if ha == i {
		co = cm
		goto a0
	}
	aY = cm
	aZ = ha
g9:
	sR = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	if sR != ck {
		goto R
	}
	if aZ == 0 {
		goto R
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	sS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if hb != sS {
		goto R
	}
	sT = Fn28009(m, aZ+16, i+16, hb)
	a = m.M
	if sT == 0 {
		co = aY
		goto a0
	}
R:
	hc = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if hc == -1 {
		goto ha
	}
	cn = hc + cl
	hd = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if hd != i {
		aY = cn
		aZ = hd
		goto g9
	}
	co = cn
a0:
	cp = co
a1:
	N = cp
	goto gZ
gP:
	if ca != 45 {
		goto D
	}
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((sE-58)&255) < 246 {
		goto D
	}
	goto gQ
gR:
	gW = 2
	goto gS
gT:
	gX = cd ^ -1 + aU
	gY = cf
	cg = gU + 1
hb:
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	gZ = (sF - 48) & 255
	if 9 < uint32(gZ) {
		w = L
		goto m
	}
	ch = gY*10 + gZ
	*(*int32)(unsafe.Add(a, uint32(cc))) = ch
	g0 = 1
	g1 = gX - g0
	if g1 != 0 {
		gX = g1
		gY = ch
		cg = cg + g0
		goto hb
	}
	aV = ch
	goto gU
gV:
	if aV-1 < 0 {
		w = L
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0 - aV
	goto gW
Q:
	cj = ci
	goto aZ
gX:
	sI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if uint32(aW) < uint32(sI) {
		goto hc
	}
hd:
	cj = 0
	goto aZ
hc:
	sJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	g3 = sJ + aW<<4
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+8)))
	if sK != 0 {
		ci = g3
		goto Q
	}
	goto hd
he:
	ci = g2
	goto Q
aY:
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if g7 != -1 {
		g6 = g7
		goto gY
	}
	goto he
g6:
	sO = Fn11774(m, i)
	a = m.M
	sP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ck = sP
	goto g7
g8:
	cp = 0
	goto a1
ha:
	cp = 0
	goto a1
g0:
	he = 2
	goto g1
g2:
	if a0 != 253 {
		goto g3
	}
	sU = *(*int32)(unsafe.Add(a, uint32(N)))
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+24))
	if sV != 0 {
		a1 = 2
		goto L
	}
	O = Z
	goto q
g4:
	hf = 2
	goto g5
d4:
	Fn9343(m, l0, l0, hg, b+32)
	a = m.M
	sY = m.ExcPending
	if sY != 0 {
		goto b
	}
	goto d5
p:
	*(*int32)(unsafe.Add(a, uint32(b+32)+8)) = aa
	cq = 0
	goto ax
d0:
	if c == 0 {
		aa = 2
		goto p
	}
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ta == 1 {
		goto hf
	}
	hn = 3
hg:
	aa = hn
	goto p
hf:
	hn = 2
	goto hg
aw:
	td = Fn11668(m, c)
	a = m.M
	te = m.ExcPending
	if te != 0 {
		goto b
	}
	if td != 0 {
		goto hh
	}
	hp = 3
hi:
	aa = hp
	goto p
d1:
	if ho != 253 {
		goto aw
	}
	tb = *(*int32)(unsafe.Add(a, uint32(c)))
	tc = *(*int32)(unsafe.Add(a, uint32(tb)+24))
	if tc != 0 {
		aa = 2
		goto p
	}
	cq = -1
	goto ax
hh:
	hp = 2
	goto hi
d2:
	if 0 <= a2 {
		goto hj
	}
hk:
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if tg == 0 {
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	th = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = th - 1
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	if hr != 0 {
		goto a
	}
	ti = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, ti)
	a = m.M
	tj = m.ExcPending
	if tj != 0 {
		goto b
	}
	goto a
hj:
	Fn9343(m, l0, l0, a2, b+32)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto b
	}
	goto hk
dU:
	hs = 8
	goto dV
dW:
	ht = 7
	goto dX
dY:
	hu = 3
	goto dZ
dS:
	hz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hz < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hz, l0+80)
	a = m.M
	tu = m.ExcPending
	if tu != 0 {
		goto b
	}
	goto a
dT:
	if 0 <= a4 {
		goto hl
	}
hm:
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if ty == 0 {
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	tz = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = tz - 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if hB != 0 {
		goto a
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, tA)
	a = m.M
	tB = m.ExcPending
	if tB != 0 {
		goto b
	}
	goto a
hl:
	Fn9343(m, l0, l0, a4, b+32)
	a = m.M
	tx = m.ExcPending
	if tx != 0 {
		goto b
	}
	goto hm
K:
	hH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hH < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hH, l0+80)
	a = m.M
	tK = m.ExcPending
	if tK != 0 {
		goto b
	}
	goto a
dQ:
	Fn9343(m, l0, l0, hE, b+32)
	a = m.M
	tF = m.ExcPending
	if tF != 0 {
		goto b
	}
	goto dR
dM:
	hK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hK < 0 {
		goto a
	}
	Fn9343(m, l0, l0, hK, l0+80)
	a = m.M
	tL = m.ExcPending
	if tL != 0 {
		goto b
	}
	goto a
dN:
	tT = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ba = a8 + tT<<4
	goto dP
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto H
a2:
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(f)+25)))
	if ui == 1 {
		goto hn
	}
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	um = *(*int32)(unsafe.Add(a, uint32(ul)+36))
	un = *(*int32)(unsafe.Add(a, uint32(cu)+68))
	uo = base.I32_div_s(f-un, int32(28))
	hW = *(*int32)(unsafe.Add(a, uint32(um+uo*36)))
	if hW != -1 {
		goto ho
	}
	hX = 0
hp:
	hY = hX
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hY
	cv = b + 16
	hZ = hO
hr:
	h0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if h0 == 0 {
		goto av
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint32(h0)+8)))
	switch up - 253 {
	case 0, 1:
		goto av
	case 2:
		goto a
	default:
	}
	h1 = hZ - 1
	if h1 != 0 {
		cv = cv + 4
		hZ = h1
		goto hr
	}
	goto dK
a3:
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(f)+26)))
	if ub == 1 {
		goto hs
	}
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+36))
	ug = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	uh = base.I32_div_s(f-ug, int32(28))
	hT = *(*int32)(unsafe.Add(a, uint32(uf+uh*36)+4))
	if hT != -1 {
		goto ht
	}
	hU = 0
hu:
	hV = hU
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hV
	cu = bc
	goto a2
dJ:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)))
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+53)))
	if t4 == 1 {
		goto hw
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+36))
	t9 = *(*int32)(unsafe.Add(a, uint32(ct)+68))
	hP = 28
	ua = base.I32_div_s(f-t9+hP, hP)
	hQ = *(*int32)(unsafe.Add(a, uint32(t8+ua*36)))
	if hQ != -1 {
		goto hx
	}
	hR = 0
hy:
	hS = hR
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hS
	bc = ct
	goto a3
dI:
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = t3
	goto a3
dH:
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cu = t2
	goto a2
hw:
	t5 = *(*int32)(unsafe.Add(a, uint32(ct)+124))
	t6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	hS = t5 + t6<<4
	goto hz
hx:
	hR = bb + hQ<<4
	goto hy
hs:
	uc = *(*int32)(unsafe.Add(a, uint32(bc)+124))
	ud = *(*int32)(unsafe.Add(a, uint32(f)+8))
	hV = uc + ud<<4
	goto hv
ht:
	hU = bb + hT<<4
	goto hu
hn:
	uj = *(*int32)(unsafe.Add(a, uint32(cu)+124))
	uk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hY = uj + uk<<4
	goto hq
ho:
	hX = bb + hW<<4
	goto hp
dL:
	if 0 <= bd {
		goto hA
	}
hB:
	uu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if uu == 0 {
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	uv = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = uv - 1
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3
	if h3 != 0 {
		goto a
	}
	uw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, uw)
	a = m.M
	ux = m.ExcPending
	if ux != 0 {
		goto b
	}
	goto a
hA:
	Fn9343(m, l0, l0, bd, b+32)
	a = m.M
	ut = m.ExcPending
	if ut != 0 {
		goto b
	}
	goto hB
bV:
	Fn9343(m, l0, l0, h4, l0+80)
	a = m.M
	uz = m.ExcPending
	if uz != 0 {
		goto b
	}
	goto bW
bX:
	Fn9343(m, l0, l0, h5, l0+80)
	a = m.M
	uA = m.ExcPending
	if uA != 0 {
		goto b
	}
	goto bY
hC:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto ab
bo:
	uH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+36))
	uJ = base.I32_div_s(be-a5, int32(28))
	h8 = *(*int32)(unsafe.Add(a, uint32(uI+uJ*36)))
	if h8 == -1 {
		goto hC
	}
	bf = a7 + h8<<4
	goto bp
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto i
bq:
	uN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+36))
	uP = base.I32_div_s(bg-a5, int32(28))
	ia = *(*int32)(unsafe.Add(a, uint32(uO+uP*36)))
	if ia == -1 {
		goto hD
	}
	bh = a7 + ia<<4
	goto br
bi:
	uS = Fn11774(m, x)
	a = m.M
	uT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cw = uT
	goto bj
bk:
	bk = 0
	goto Z
bm:
	bk = 0
	goto Z
bn:
	if 0 <= bl {
		goto hE
	}
hF:
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if u2 == 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u3 = *(*int32)(unsafe.Add(a, uint32(il)))
	im = u3 - 1
	*(*int32)(unsafe.Add(a, uint32(il))) = im
	if im != 0 {
		goto a
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11804(m, u4)
	a = m.M
	u5 = m.ExcPending
	if u5 != 0 {
		goto b
	}
	goto a
hE:
	Fn9343(m, l0, l0, bl, b+32)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto b
	}
	goto hF
bh:
	if bm < 0 {
		goto F
	}
	Fn9343(m, l0, l0, bm, b+32)
	a = m.M
	va = m.ExcPending
	if va != 0 {
		goto b
	}
	goto F
bf:
	ir = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if ir < 0 {
		goto g
	}
	Fn9343(m, l0, l0, ir, b+32)
	a = m.M
	vi = m.ExcPending
	if vi != 0 {
		goto b
	}
	goto g
bg:
	if bn < 0 {
		goto g
	}
	Fn9343(m, l0, l0, bn, b+32)
	a = m.M
	vl = m.ExcPending
	if vl != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn11742(m *base.Module) {
	a := m.M
	var c int32
	var b int64
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(c)
	b = 0
	*(*int64)(unsafe.Add(a, _consts[42])) = b
	*(*int64)(unsafe.Add(a, _consts[43])) = b
	return
}
func Fn13166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var a4, oj, c, ok, ol, ah, g3, bL, om, dh, on, g4, oo, bM, g5, g6 int32
	var op, g7, oq, or, a5, g8, d, b, bN, g9, os, ai, ot, ou, ov, ow int32
	var aj, ox, ha, hb, oy, oz, di, oA, hc, hd, bO, oB, ak, oC, oD, oE int32
	var he, hf, aQ, oF, hg, bP, hh, dj, hi, dk, hj, dl, H, bQ, dm, hk int32
	var dn, hl, hm, hn, a6, ho, bR, hp, do, hq, dp, hr, a7, aR, hs, oG int32
	var bS, a8, oH, ht, hu, hv, p, dq, dr, oI, hw, ds, oJ, j, oK, dt int32
	var oL, du, hx, hy, hz, dv, hA, dw, oM, hB, hC, n, dx, hD, hE, hF int32
	var dy, hG, hH, hI, oN, bT, hJ, bU, dz, oO, hK, hL, hM, oP, dA, oQ int32
	var oR, hN, ay, I, bV, oS, oT, oU, hO, oV, hP, hQ, hR, oW, oX, dB int32
	var hS, hT, hU, hV, dC, hW, oY, dD, J, dE, oZ, dF, o0, dG, hX, o1 int32
	var r, hY, K, t, hZ, h0, o2, h1, h2, o3, dH, h3, h4, h5, h6, o4 int32
	var h7, h8, o5, h9, ia, ib, ic, id, dI, ie, ig, ih, o6, y, aS, ii int32
	var dJ, dK, ij, o7, C, bW, ik, z, il, o8, o9, pa, pb, pc, pd, pe int32
	var im, bX, bY, in, io, dL, ip, pf, pg, al, ph, pi, am, pj, pk, pl int32
	var dM, pm, iq, a9, ba, az, ir, is, dN, bZ, dO, dP, it, dQ, iu, iv int32
	var aT, pn, an, po, pp, pq, D, pr, iw, ix, iy, dR, ps, E, iz, iA int32
	var iB, iC, iD, pt, dS, aA, dT, iE, iF, iG, iH, pu, dU, L, dV, iI int32
	var iJ, dW, iK, pv, ao, pw, px, py, pz, pA, pB, bb, pC, iL, iM, iN int32
	var dX, dY, iO, iP, dZ, b0, pD, ap, pE, bc, iQ, iR, iS, iT, b1, iU int32
	var pF, pG, pH, d0, b2, d1, iV, iW, iX, pI, iY, pJ, pK, k, pL, aU int32
	var u, bd, N, O, b3, iZ, d2, pM, pN, b4, d3, i0, i1, d4, i2, i3 int32
	var i4, i5, i6, i7, i8, d5, d6, s, d7, b5, d8, i9, ja, d9, jb, jc int32
	var jd, je, jf, ea, eb, ec, ed, ee, aB, pO, jg, jh, ef, ji, eg, jj int32
	var eh, jk, aC, aD, aE, jl, ei, jm, jn, pP, pQ, be, ej, b6, bf, jo int32
	var pR, ek, el, jp, em, jq, jr, js, jt, bg, ju, pS, en, jv, eo, pT int32
	var jw, b7, jx, pU, aF, pV, pW, pX, jy, ep, pY, pZ, p0, p1, p2, p3 int32
	var p4, p5, jz, jA, eq, jB, jC, p6, p7, er, jD, es, jE, jF, p8, b8 int32
	var jG, jH, et, jI, jJ, p9, qa, eu, jK, ev, jL, jM, qb, b9, jN, jO int32
	var ew, jP, jQ, qc, qd, ex, jR, ey, jS, jT, qe, ca, qf, qg, qh, qi int32
	var qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, jU, jV, ez, jW, jX, qt int32
	var qu, eA, jY, eB, jZ, j0, qv, cb, qw, qx, qy, qz, qA, qB, qC, qD int32
	var qE, qF, qG, qH, qI, qJ, qK, qL, aq, qM, qN, qO, qP, qQ, qR, ar int32
	var cc, aV, j1, cd, aW, j2, j3, eC, qS, eD, eE, ce, bh, j4, j5, j6 int32
	var j7, eF, j8, eG, bi, eH, eI, bj, eJ, eK, j9, eL, eM, eN, qT, F int32
	var qU, qV, cf, qW, cg, qX, qY, qZ, ka, eO, ch, eP, kb, aX, kc, kd int32
	var q0, eQ, eR, eS, ke, kf, q1, aY, kg, kh, ki, ci, v, kj, q2, eT int32
	var eU, kk, q3, kl, q4, G, q5, bk, q6, cj, q7, q8, q9, km, eV, kn int32
	var ko, ra, ck, kp, kq, aG, kr, ks, rb, kt, ku, rc, kv, kw, rd, kx int32
	var ky, re, eW, kz, rf, eX, rg, kA, eY, cl, bl, rh, kB, eZ, e0, ri int32
	var kC, kD, kE, rj, rk, rl, rm, kF, cm, rn, as, ro, rp, rq, bm, rr int32
	var kG, bn, bo, rs, kH, kI, e1, kJ, e2, kK, kL, bp, e3, cn, rt, kM int32
	var kN, e4, ru, co, kO, rv, rw, rx, bq, aZ, kP, ry, rz, kQ, rA, rB int32
	var kR, a0, a1, cp, kS, kT, e5, kU, rC, e6, rD, e7, e8, kV, rE, cq int32
	var kW, kX, rF, P, rG, rH, rI, kY, rJ, rK, rL, rM, rN, rO, rP, rQ int32
	var rR, kZ, rS, rT, k0, br, rU, k1, e9, fa, fb, k2, k3, fc, fd, rV int32
	var bs, rW, at, k4, k5, k6, rX, k7, k8, k9, rY, fe, rZ, r0, la, lb int32
	var lc, r1, ld, le, lf, r2, ff, fg, lg, r3, r4, r5, lh, r6, fh, li int32
	var r7, bt, r8, lj, fi, fj, fk, lk, ll, fl, bu, r9, au, sa, sb, sc int32
	var sd, fm, se, lm, sf, sg, sh, si, sj, sk, bv, sl, ln, fn, fo, fp int32
	var lo, lp, fq, bw, sm, av, sn, so, sp, sq, sr, fr, ss, st, su, sv int32
	var sw, sx, sy, fs, lq, bx, sz, lr, ft, fu, fv, ls, lt, fw, cr, sA int32
	var aw, sB, sC, sD, by, sE, lu, bz, bA, sF, lv, lw, fx, lx, fy, ly int32
	var lz, bB, fz, bC, sG, sH, fA, sI, cs, sJ, sK, sL, sM, sN, lA, sO int32
	var sP, ct, bD, fB, sQ, Q, sR, sS, sT, sU, sV, lB, sW, sX, fC, sY int32
	var sZ, lC, s0, s1, lD, fD, s2, s3, q, s4, lE, fE, fF, lF, lG, s5 int32
	var lH, cu, lI, cv, lJ, s6, s7, lK, fG, s8, s9, l, ta, cw, cx, lL int32
	var lM, fH, lN, fI, cy, fJ, lO, fK, lP, fL, bE, lQ, lR, tb, lS, lT int32
	var fM, lU, lV, lW, fN, fO, lX, tc, lY, fP, td, te, o, tf, tg, th int32
	var ti, tj, tk, tl, a2, lZ, aH, R, cz, tm, tn, to, l7, tp, l8, l9 int32
	var ma, tq, tr, fQ, mb, mc, md, me, fR, mf, ts, fS, S, fT, tt, fU int32
	var tu, tv, bF, mg, cA, mh, f, tw, fV, mi, fW, fX, mj, mk, cB, cC int32
	var ml, tx, mm, mn, mo, cD, bG, fY, mp, ty, mq, aI, T, cE, tz, tA int32
	var tB, mr, tC, ms, mt, mu, tD, tE, fZ, mv, mw, mx, my, f0, mz, tF int32
	var f1, U, f2, f3, f4, tG, tH, aJ, f5, mA, mB, mC, tI, f6, bH, f7 int32
	var mD, tJ, mE, aK, V, cF, tK, tL, tM, mF, tN, mG, mH, mI, tO, tP int32
	var f8, mJ, mK, mL, mM, f9, mN, tQ, ga, W, gb, gc, gd, tR, tS, ge int32
	var gf, gg, mO, gh, mP, mQ, mR, tT, cG, cH, mS, gi, tU, mT, tV, gj int32
	var tW, tX, cI, bI, gk, mU, tY, mV, aL, X, cJ, tZ, t0, t1, mW, t2 int32
	var mX, mY, mZ, t3, t4, gl, m0, m1, m2, m3, gm, m4, t5, gn, Y, gp int32
	var gq, gr, t6, t7, gs, gt, w, m5, x, m6, m7, t8, m8, m9, t9, gu int32
	var na, nb, nc, nd, ua, ne, nf, ub, ng, nh, ni, nj, nk, gv, nl, nm int32
	var nn, uc, A, a3, gw, gx, no, aM, Z, cK, ud, ue, uf, np, ug, nq int32
	var nr, ns, uh, ui, gy, nt, nu, nv, nw, gz, nx, uj, gA, aa, gB, uk int32
	var gC, gD, gE, ny, nz, cL, bJ, gF, ul, nA, um, gG, un, uo, nB, nC int32
	var up, uq, gH, nD, nE, aN, ab, cM, ur, us, ut, nF, uu, nG, nH, nI int32
	var uv, uw, gI, nJ, nK, nL, nM, gJ, nN, ux, gK, ac, gL, uy, gM, uz int32
	var nO, gN, uA, ax, nP, aO, ad, cN, uB, uC, uD, nQ, uE, nR, nS, nT int32
	var uF, uG, gO, nU, nV, nW, nX, gP, nY, uH, gQ, ae, gR, uI, gS, uJ int32
	var af, nZ, uK, uL, e, uM, uN, aP, cO, gT, n0, uO, uP, B, uQ, n1 int32
	var cP, n2, cQ, n3, uR, gU, uS, uT, g, n4, uU, uV, n5, n6, uW, uX int32
	var h, gV, uY, uZ, i, u0, u1, ag int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, gW, u2, c1, c2, c3, c4 int64
	var c5, c6, c7, c8, c9, gX, da, db, dc, dd, de int64
	var gY, n7, n8, n9, gZ, df, bK, oa, ob, oc, od, g0, oe, u3, u4, u5 float64
	var u6, u7, u8, g1, of, og, oh, g2, dg, oi, u9 float64
	_, _, _, _ = pW, sf, sj, uW
	a4 = 0
	oj = m.G0
	c = oj - 96
	m.G0 = c
	ok = Fn13152(m)
	a = m.M
	ol = m.ExcPending
	if ol != 0 {
		goto a
	}
	if l0 == 0 {
		goto G
	}
	if ok < 0 {
		goto G
	}
	if l2 != 0 {
		goto bW
	}
bX:
	if l1 != 0 {
		goto bY
	}
	ah = 9357320
bZ:
	if l4 != 0 {
		d = ah
		b = a4
		goto M
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch g3 - 1 {
	case 0:
		d = ah
		b = a4
		goto M
	case 1:
		goto b0
	default:
	}
	if 2 <= uint32(g3-45) {
		goto b1
	}
	d = ah
	b = a4
M:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch bN {
	case 0:
		i = b
		goto f
	case 1:
		goto b2
	case 2:
		goto b3
	case 3:
		goto b4
	case 4, 5, 6, 7, 8, 9, 10, 11:
		goto b5
	case 12:
		goto b6
	case 13, 14:
		goto b7
	case 15:
		goto b8
	case 16:
		goto b9
	case 17:
		goto ca
	case 18:
		goto cb
	case 19:
		goto cc
	case 20:
		goto cd
	case 21:
		goto ce
	case 22:
		goto cf
	case 23:
		goto cg
	case 24:
		goto ch
	case 25:
		goto ci
	case 26:
		goto cj
	case 27:
		goto ck
	case 28:
		goto cl
	case 29:
		goto cm
	case 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42:
		goto cn
	case 43:
		goto co
	case 44:
		goto cp
	case 45, 46:
		goto cq
	default:
		e = 0
	}
c:
	if b == 0 {
		ag = e
		goto l
	}
	uM = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[uM].(func(*base.Module, int32))(m, b)
	a = m.M
	uN = m.ExcPending
	if uN != 0 {
		goto a
	}
	ag = e
l:
	m.G0 = c + 96
	return ag
a:
	return 0
G:
	ag = -1
	goto l
bW:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto bX
bY:
	ah = l1
	goto bZ
N:
	if a5 != 0 {
		goto cr
	}
	g8 = ah
cs:
	d = g8
	b = a5
	goto M
ai:
	a5 = 0
	goto N
b1:
	oq = Fn13164(m, ah)
	a = m.M
	or = m.ExcPending
	if or != 0 {
		goto a
	}
	a5 = oq
	goto N
b0:
	bL = 0
ct:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(ah+bL))))
	switch om {
	case 0:
		goto ai
	default:
	case 9, 10, 13:
		goto cu
	}
	bL = bL + 1
	goto ct
cu:
	dh = Fn12689(m, ah)
	a = m.M
	on = m.ExcPending
	if on != 0 {
		goto a
	}
	if dh == 0 {
		goto ai
	}
	g4 = bL + dh
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	bM = g4 + 1
	g5 = oo
cv:
	g6 = g5 & 255
	if 13 < uint32(g6) {
		goto aj
	}
	if int32(1)<<(uint(g6)%32)&9728 == 0 {
		goto aj
	}
	op = 32
	*(*uint8)(unsafe.Add(a, uint32(bM-1))) = uint8(op)
aj:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if g7 != 0 {
		bM = bM + 1
		g5 = g7
		goto cv
	}
	a5 = dh
	goto N
cr:
	g8 = a5
	goto cs
f:
	if i == 0 {
		goto G
	}
	u0 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[u0].(func(*base.Module, int32))(m, i)
	a = m.M
	u1 = m.ExcPending
	if u1 != 0 {
		goto a
	}
	goto G
e:
	gV = 0
	if h == gV {
		ag = gV
		goto l
	}
	uY = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[uY].(func(*base.Module, int32))(m, h)
	a = m.M
	uZ = m.ExcPending
	if uZ != 0 {
		goto a
	}
	ag = gV
	goto l
cw:
	if aP != 0 {
		goto cx
	}
	n5 = 9213763
cy:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = n5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(c))) = hh
	if a6 != 0 {
		goto cz
	}
	n6 = 9213763
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n6
	uW = Fn27984(m, gU, n3, 8557925, c)
	a = m.M
	uX = m.ExcPending
	if uX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = gU
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	h = b
	goto e
d:
	n4 = 1
	if g == 0 {
		ag = n4
		goto l
	}
	uU = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[uU].(func(*base.Module, int32))(m, g)
	a = m.M
	uV = m.ExcPending
	if uV != 0 {
		goto a
	}
	ag = n4
	goto l
H:
	gT = aR + 1
	n0 = hs
cB:
	switch n0 & 255 {
	case 0:
		goto cC
	default:
		g = b
		goto d
	case 9, 10, 13, 32:
		goto cD
	}
ak:
	aP = a7
	cO = aR
	goto H
b:
	Fn13161(m, j)
	a = m.M
	uL = m.ExcPending
	if uL != 0 {
		goto a
	}
	e = 1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != bN {
		goto cE
	}
	nZ = 0
cF:
	if nZ != 0 {
		goto b
	}
	if l2 != 0 {
		goto cG
	}
	Fn13161(m, j)
	a = m.M
	uK = m.ExcPending
	if uK != 0 {
		goto a
	}
	e = 0
	goto c
al:
	af = 5
	goto m
am:
	ax = j + 8
	nP = c + 84
	aO = 1
	ad = *(*int32)(unsafe.Add(a, uint32(nP)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	switch cN - 43 {
	case 0, 2:
		goto cH
	case 1:
		ae = aO
		goto n
	default:
	}
	if cN != 90 {
		goto cI
	}
	uD = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+16)))
	nQ = 1
	uE = uD&57344 | nQ
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(uE)
	gQ = ad + nQ
an:
	*(*int32)(unsafe.Add(a, uint32(nP))) = gQ
	ae = 0
n:
	gR = ae
ao:
	if gR != 0 {
		goto b
	}
	uI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gS = uI
cJ:
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(gS))))
	switch uJ {
	case 0:
		goto al
	default:
		goto b
	case 9, 10, 13, 32:
		goto cK
	}
ap:
	nD = gH & 255
	switch nD {
	case 0, 43, 45:
		goto cL
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto cM
	default:
	}
	if nD != 90 {
		goto b
	}
cL:
	nE = c + 84
	aN = 1
	ab = *(*int32)(unsafe.Add(a, uint32(nE)))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	switch cM - 43 {
	case 0, 2:
		goto cN
	case 1:
		ac = aN
		goto o
	default:
	}
	if cM != 90 {
		goto cO
	}
	ut = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	nF = 1
	uu = ut&57344 | nF
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(uu)
	gK = ab + nF
aq:
	*(*int32)(unsafe.Add(a, uint32(nE))) = gK
	ac = 0
o:
	gL = ac
ar:
	if gL != 0 {
		goto b
	}
	uy = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gM = uy
cP:
	uz = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	switch uz {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
		goto cQ
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dx
	uq = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	gH = uq
	goto ap
O:
	if f5&255 != 45 {
		goto b
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if uint32((mA-58)&255) < 246 {
		goto b
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+2)))
	if uint32((mB-58)&255) < 246 {
		goto b
	}
	mC = mA*10 + mB
	if 11 < uint32(mC-529) {
		goto b
	}
	tI = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = mC + tI&-16 - 528
	f6 = aJ + 3
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f6
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+3)))
	switch bH {
	case 0, 43, 45:
		goto cR
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		ge = f6
		gf = bH
		goto P
	case 9, 10, 13, 32:
		goto cS
	default:
	}
	if bH != 90 {
		ge = f6
		gf = bH
		goto P
	}
cR:
	mE = c + 84
	aK = 1
	V = *(*int32)(unsafe.Add(a, uint32(mE)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	switch cF - 43 {
	case 0, 2:
		goto cT
	case 1:
		W = aK
		goto p
	default:
	}
	if cF != 90 {
		goto cU
	}
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	mF = 1
	tN = tM&57344 | mF
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tN)
	ga = V + mF
at:
	*(*int32)(unsafe.Add(a, uint32(mE))) = ga
	W = 0
p:
	gb = W
au:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if gb != 0 {
		goto cV
	}
	gd = gc
cW:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	switch tR {
	case 0:
		goto av
	default:
		goto b
	case 9, 10, 13, 32:
		goto cX
	}
cY:
	tH = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	aJ = f3
	f5 = tH
	goto O
aw:
	af = 8
	goto m
ax:
	mq = c + 84
	aI = 1
	T = *(*int32)(unsafe.Add(a, uint32(mq)))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	switch cE - 43 {
	case 0, 2:
		goto cZ
	case 1:
		U = aI
		goto q
	default:
	}
	if cE != 90 {
		goto c0
	}
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	mr = 1
	tC = tB&57344 | mr
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tC)
	f1 = T + mr
ay:
	*(*int32)(unsafe.Add(a, uint32(mq))) = f1
	U = 0
q:
	f2 = U
az:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if f2 != 0 {
		goto cY
	}
	f4 = f3
c1:
	tG = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	switch tG {
	case 0:
		goto aw
	default:
		goto b
	case 9, 10, 13, 32:
		goto c2
	}
aA:
	af = 4
	goto m
aB:
	if 245 < uint32((bF-58)&255) {
		goto aC
	}
	switch bF&255 - 43 {
	case 0, 2:
		goto aC
	default:
		goto b
	}
y:
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bF = tv
	goto aB
aD:
	lZ = c + 84
	aH = 1
	R = *(*int32)(unsafe.Add(a, uint32(lZ)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch cz - 43 {
	case 0, 2:
		goto c3
	case 1:
		S = aH
		goto r
	default:
	}
	if cz != 90 {
		goto c4
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	l7 = 1
	tp = to&57344 | l7
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(tp)
	fS = R + l7
aE:
	*(*int32)(unsafe.Add(a, uint32(lZ))) = fS
	S = 0
r:
	fT = S
aF:
	if fT != 0 {
		goto y
	}
	tt = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fU = tt
c5:
	tu = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	switch tu {
	case 0:
		goto aA
	default:
		goto b
	case 9, 10, 13, 32:
		goto c6
	}
aG:
	if bW == 78 {
		goto c7
	}
	lE = 1
	fE = C + lE
	if bW != 45 {
		lH = fE
		cu = C
		lI = bW
		cv = 0
		goto c8
	}
	fF = fE
	lF = fE
	lG = lE
c9:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	lH = lF
	cu = fF
	lI = s5
	cv = lG
c8:
	lJ = lI & 255
	if lJ != 73 {
		goto Q
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+1)))
	if s6 != 78 {
		goto Q
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+2)))
	if s7 != 70 {
		goto Q
	}
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+3)))
	if lK != 0 {
		goto da
	}
	fG = 4
db:
	if l2 == 0 {
		a2 = fG
		goto v
	}
	if lK != 0 {
		a2 = fG
		goto v
	}
	s8 = *(*int32)(unsafe.Add(a, _consts[45]))
	s9 = *(*int32)(unsafe.Add(a, _consts[46]))
	l = m.T0[s9].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ta = m.ExcPending
	if ta != 0 {
		goto a
	}
	if l0 == s8 {
		goto dc
	}
	if l == 0 {
		i = b
		goto f
	}
	db = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = db
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = db
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = db
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(l))) = 14
	if cv != 0 {
		goto dd
	}
	u8 = *(*float64)(unsafe.Add(a, _consts[47]))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = u8
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	h = b
	goto e
ce:
	if d == 0 {
		goto de
	}
	by = d
df:
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	lu = sE - 9
	if 23 < uint32(lu) {
		goto aH
	}
	if int32(1)<<(uint(lu)%32)&8388627 == 0 {
		goto aH
	}
	by = by + 1
	goto df
cf:
	if d == 0 {
		goto dg
	}
	bx = d
dh:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	lr = sz - 9
	if 23 < uint32(lr) {
		goto aI
	}
	if int32(1)<<(uint(lr)%32)&8388627 == 0 {
		goto aI
	}
	bx = bx + 1
	goto dh
cg:
	if d == 0 {
		goto di
	}
	bv = d
dj:
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	ln = sl - 9
	if 23 < uint32(ln) {
		goto aJ
	}
	if int32(1)<<(uint(ln)%32)&8388627 == 0 {
		goto aJ
	}
	bv = bv + 1
	goto dj
ch:
	if d == 0 {
		goto dk
	}
	bt = d
dl:
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	lj = r8 - 9
	if 23 < uint32(lj) {
		goto aK
	}
	if int32(1)<<(uint(lj)%32)&8388627 == 0 {
		goto aK
	}
	bt = bt + 1
	goto dl
ci:
	r5 = *(*int32)(unsafe.Add(a, _consts[48]))
	lh = Fn13170(m, r5, d, l2, l3)
	a = m.M
	r6 = m.ExcPending
	if r6 != 0 {
		goto a
	}
	if lh < 0 {
		goto dm
	}
	fh = 0
dn:
	if l3 == 0 {
		e = fh
		goto c
	}
	if lh < 0 {
		e = fh
		goto c
	}
	li = 0
	r7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r7 != 2 {
		e = li
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 4
	e = li
	goto c
cj:
	k0 = 3
	if d == 0 {
		goto do
	}
	br = d
dp:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	k1 = rU - 9
	if 23 < uint32(k1) {
		goto aL
	}
	if int32(1)<<(uint(k1)%32)&8388627 == 0 {
		goto aL
	}
	br = br + 1
	goto dp
ck:
	if l3 == 0 {
		goto aM
	}
	rN = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rN == 0 {
		goto aM
	}
	rO = *(*int32)(unsafe.Add(a, _consts[49]))
	rP = Fn13170(m, rO, d, l2, l3)
	a = m.M
	rQ = m.ExcPending
	if rQ != 0 {
		goto a
	}
	if rP <= 0 {
		e = 1
		goto c
	}
	rR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if rR != 2 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 6
	e = 0
	goto c
cl:
	if d == 0 {
		goto dr
	}
	bm = d
ds:
	rr = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	kG = rr - 9
	if 23 < uint32(kG) {
		goto aN
	}
	if int32(1)<<(uint(kG)%32)&8388627 == 0 {
		goto aN
	}
	bm = bm + 1
	goto ds
cm:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if rf != 0 {
		goto dt
	}
	kF = d
	cm = b
du:
	if l2 == 0 {
		h = cm
		goto e
	}
	rn = *(*int32)(unsafe.Add(a, _consts[46]))
	as = m.T0[rn].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ro = m.ExcPending
	if ro != 0 {
		goto a
	}
	if as == 0 {
		i = cm
		goto f
	}
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(as))) = c3
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = c3
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = c3
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = c3
	*(*int32)(unsafe.Add(a, uint32(as))) = 29
	rp = Fn12689(m, kF)
	a = m.M
	rq = m.ExcPending
	if rq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = rp
	*(*int32)(unsafe.Add(a, uint32(l2))) = as
	h = cm
	goto e
co:
	aY = d
dv:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	kh = kg - 9
	if int32(1)<<(uint(kh)%32)&8388627 != 0 {
		goto dw
	}
	ki = 0
dx:
	if ki != 0 {
		goto dy
	}
	ci = kg
	v = 0
dz:
	if uint32((ci-48)&255) < 10 {
		goto aO
	}
	switch ci&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aO
	default:
	}
	eT = aY + v + 1
	eU = ci
dA:
	kk = eU&255 - 9
	if 23 < uint32(kk) {
		goto aP
	}
	if int32(1)<<(uint(kk)%32)&8388627 == 0 {
		goto aP
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	eT = eT + 1
	eU = q3
	goto dA
R:
	if l2 == 0 {
		h = b
		goto e
	}
	qT = *(*int32)(unsafe.Add(a, _consts[46]))
	F = m.T0[qT].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	qU = m.ExcPending
	if qU != 0 {
		goto a
	}
	if F == 0 {
		i = b
		goto f
	}
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(F))) = c1
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = c1
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = c1
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(F))) = 44
	qV = *(*int32)(unsafe.Add(a, _consts[46]))
	cf = m.T0[qV].(func(*base.Module, int32) int32)(m, eL+eN+1)
	a = m.M
	qW = m.ExcPending
	if qW != 0 {
		goto a
	}
	if cf == 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cf
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ka != 0 {
		goto dC
	}
	kf = cf
dD:
	q1 = 0
	*(*uint8)(unsafe.Add(a, uint32(kf))) = uint8(q1)
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = eM
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	h = b
	goto e
aQ:
	if eK&3 != 0 {
		g = b
		goto d
	}
	eL = eK
	eM = j9
	eN = 0
	goto R
dE:
	eD = cc
	eE = 0
	ce = aV
dF:
	if uint32((ce-48)&255) < 10 {
		g = b
		goto d
	}
	if uint32((ce&-33-65)&255) < 26 {
		g = b
		goto d
	}
	switch ce&255 - 43 {
	case 0, 4:
		g = b
		goto d
	default:
		bh = eE
	case 18:
		goto dG
	}
dH:
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(eD))))
	j5 = eD + 1
	if j4 != 0 {
		eD = j5
		eE = bh
		ce = j4
		goto dF
	}
	j6 = 2
	j7 = j5 - j6
	eF = int32(uint32(ar)>>(uint(j6)%32)) * 3
	switch bh {
	case 0:
		eK = ar
		j9 = eF
		goto aQ
	case 1:
		goto dI
	case 2:
		goto dJ
	default:
		g = b
		goto d
	}
aR:
	qS = base.I32_div_s(eC, int32(4))
	eK = eC
	j9 = qS * 3
	goto aQ
dK:
	ar = 0
	cc = d + 1
	aV = g9
dL:
	j1 = 255
	cd = aV & j1
	if uint32((aV-65)&j1) <= 25 {
		goto dM
	}
	if uint32((aV-97)&255) <= 25 {
		goto dN
	}
	if uint32((aV-48)&255) <= 9 {
		goto dO
	}
	switch cd - 43 {
	case 0:
		aW = 62
		goto z
	default:
	case 4:
		goto dP
	case 18:
		goto dE
	}
	aW = -1
z:
	j2 = ar + base.B2i32(uint32(aW) < 64)
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if j3 != 0 {
		ar = j2
		cc = cc + 1
		aV = j3
		goto dL
	}
	eC = j2
	goto aR
cn:
	b6 = d
dQ:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	jo = bf - 9
	if 23 < uint32(jo) {
		goto aS
	}
	if int32(1)<<(uint(jo)%32)&8388627 == 0 {
		goto aS
	}
	b6 = b6 + 1
	goto dQ
b6:
	d0 = 0
	if d == d0 {
		be = -1
		goto A
	}
	b2 = d
dR:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	iV = d1 - 9
	if 23 < uint32(iV) {
		goto aT
	}
	if int32(1)<<(uint(iV)%32)&8388627 == 0 {
		goto aT
	}
	b2 = b2 + 1
	goto dR
cd:
	if d == 0 {
		goto dS
	}
	bb = d
dT:
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	iL = pC - 9
	if 23 < uint32(iL) {
		goto aU
	}
	if int32(1)<<(uint(iL)%32)&8388627 == 0 {
		goto aU
	}
	bb = bb + 1
	goto dT
cc:
	pz = *(*int32)(unsafe.Add(a, _consts[50]))
	pA = Fn13170(m, pz, d, l2, l3)
	a = m.M
	pB = m.ExcPending
	if pB != 0 {
		goto a
	}
	e = base.B2i32(pA <= 0)
	goto c
cb:
	if d != 0 {
		goto dU
	}
	iK = -1
dV:
	if iK != 0 {
		g = b
		goto d
	}
	if l2 == 0 {
		h = b
		goto e
	}
	pv = *(*int32)(unsafe.Add(a, _consts[46]))
	ao = m.T0[pv].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	pw = m.ExcPending
	if pw != 0 {
		goto a
	}
	if ao == 0 {
		i = b
		goto f
	}
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(ao))) = cY
	*(*int64)(unsafe.Add(a, uint32(ao)+24)) = cY
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = cY
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cY
	*(*int32)(unsafe.Add(a, uint32(ao))) = 18
	px = Fn12689(m, d)
	a = m.M
	py = m.ExcPending
	if py != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = px
	*(*int32)(unsafe.Add(a, uint32(l2))) = ao
	h = b
	goto e
ca:
	if b == 0 {
		goto dW
	}
	a9 = d
	ba = b
dX:
	az = 0
	if a9 == az {
		aT = az
		goto B
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if ir == 0 {
		aT = az
		goto B
	}
	is = 1
	dN = a9 + is
	bZ = ir
	dO = az
	dP = is
dY:
	if 26 <= uint32((bZ&223-65)&255) {
		goto dZ
	}
d0:
	dQ = dO + 1
	iu = dP
d1:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	if iv != 0 {
		dN = dN + 1
		bZ = iv
		dO = dQ
		dP = iu
		goto dY
	}
	aT = base.B2i32(uint32(dQ-1) < 8)
B:
	if aT == 0 {
		g = ba
		goto d
	}
	if l2 == 0 {
		h = ba
		goto e
	}
	pn = *(*int32)(unsafe.Add(a, _consts[46]))
	an = m.T0[pn].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	po = m.ExcPending
	if po != 0 {
		goto a
	}
	if an == 0 {
		i = ba
		goto f
	}
	cX = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = cX
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = cX
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = cX
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(an))) = 17
	pp = Fn12689(m, a9)
	a = m.M
	pq = m.ExcPending
	if pq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = pp
	*(*int32)(unsafe.Add(a, uint32(l2))) = an
	h = ba
	goto e
b9:
	if l2 == 0 {
		h = b
		goto e
	}
	pi = *(*int32)(unsafe.Add(a, _consts[46]))
	am = m.T0[pi].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	pj = m.ExcPending
	if pj != 0 {
		goto a
	}
	if am == 0 {
		i = b
		goto f
	}
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = cW
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = cW
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = cW
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(am))) = 16
	pk = Fn12689(m, d)
	a = m.M
	pl = m.ExcPending
	if pl != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = pk
	*(*int32)(unsafe.Add(a, uint32(l2))) = am
	h = b
	goto e
b8:
	z = d
d2:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch il - 9 {
	case 0, 1, 4, 23:
		goto d3
	case 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		g = b
		goto d
	case 39:
		goto d4
	case 40:
		goto d5
	default:
	}
	switch il - 102 {
	case 0:
		goto d6
	default:
		g = b
		goto d
	case 14:
		goto d7
	}
b7:
	C = d
d8:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ik = bW - 9
	if 23 < uint32(ik) {
		goto aG
	}
	if int32(1)<<(uint(ik)%32)&8388627 == 0 {
		goto aG
	}
	C = C + 1
	goto d8
b5:
	p = d
	dq = d + 6
	dr = d + 5
d9:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	hw = oI - 9
	if 23 < uint32(hw) {
		goto aV
	}
	if int32(1)<<(uint(hw)%32)&8388627 == 0 {
		goto aV
	}
	ds = 1
	p = p + ds
	dq = dq + ds
	dr = dr + ds
	goto d9
b4:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if he == 0 {
		g = b
		goto d
	}
	hf = he
	aQ = d + 1
ea:
	switch hf&255 - 9 {
	case 0, 1, 4, 23:
		goto eb
	default:
	case 34:
		hg = aQ
		goto ec
	case 36:
		goto ed
	}
	hg = aQ - 1
ec:
	bP = hg
	hh = 43
ee:
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if dj == 0 {
		g = b
		goto d
	}
	if dj == 48 {
		goto ef
	}
	dl = dj
	H = bP
eg:
	bQ = 0
	if uint32((dl-48)&255) <= 9 {
		goto eh
	}
	hm = H
	hn = dl
	a6 = bQ
ei:
	ho = 255
	bR = hm + base.B2i32(hn&ho == 46)
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if uint32((hp-48)&ho) <= 9 {
		goto ej
	}
	a7 = bQ
	aR = bR
	hs = hp
ek:
	if a7|a6 == 0 {
		goto el
	}
	if uint32(aR) <= uint32(H) {
		goto ak
	}
	if a7 == 0 {
		goto ak
	}
	bS = a7
	a8 = aR - 1
em:
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if oH != 48 {
		goto en
	}
	ht = 1
	hu = a8 - ht
	hv = bS - ht
	if uint32(H) < uint32(a8) {
		goto eo
	}
ep:
	aP = hv
	cO = hu + 1
	goto H
b3:
	if l5 != 0 {
		goto eq
	}
	hd = d
	bO = b
er:
	if l2 == 0 {
		h = bO
		goto e
	}
	oB = *(*int32)(unsafe.Add(a, _consts[46]))
	ak = m.T0[oB].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	oC = m.ExcPending
	if oC != 0 {
		goto a
	}
	if ak == 0 {
		i = bO
		goto f
	}
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = cT
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = cT
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = cT
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	oD = Fn12689(m, hd)
	a = m.M
	oE = m.ExcPending
	if oE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = oD
	*(*int32)(unsafe.Add(a, uint32(l2))) = ak
	h = bO
	goto e
b2:
	if l2 == 0 {
		h = b
		goto e
	}
	if l6 == 0 {
		h = b
		goto e
	}
	ow = *(*int32)(unsafe.Add(a, _consts[46]))
	aj = m.T0[ow].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ox = m.ExcPending
	if ox != 0 {
		goto a
	}
	if aj == 0 {
		i = b
		goto f
	}
	cS = 0
	*(*int64)(unsafe.Add(a, uint32(aj))) = cS
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = cS
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = cS
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = cS
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	if b != 0 {
		goto es
	}
	ha = d
et:
	if l5 != 0 {
		goto eu
	}
	hb = d
ev:
	oy = Fn12689(m, hb)
	a = m.M
	oz = m.ExcPending
	if oz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = oy
	*(*int32)(unsafe.Add(a, uint32(l2))) = aj
	h = b
	goto e
cq:
	if l2 == 0 {
		h = b
		goto e
	}
	if l6 == 0 {
		h = b
		goto e
	}
	os = *(*int32)(unsafe.Add(a, _consts[46]))
	ai = m.T0[os].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ot = m.ExcPending
	if ot != 0 {
		goto a
	}
	if ai == 0 {
		i = b
		goto f
	}
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(ai))) = cR
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = cR
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = cR
	*(*int32)(unsafe.Add(a, uint32(ai))) = 46
	ou = Fn12689(m, d)
	a = m.M
	ov = m.ExcPending
	if ov != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ou
	*(*int32)(unsafe.Add(a, uint32(l2))) = ai
	h = b
	goto e
cp:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g9 != 0 {
		goto dK
	}
	eC = 0
	goto aR
es:
	ha = b
	goto et
eu:
	hb = ha
	goto ev
eq:
	di = Fn13163(m, d)
	a = m.M
	oA = m.ExcPending
	if oA != 0 {
		goto a
	}
	if di != 0 {
		goto ew
	}
	hc = d
ex:
	hd = hc
	bO = di
	goto er
ew:
	hc = di
	goto ex
ed:
	bP = aQ
	hh = 45
	goto ee
eb:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	hf = oF
	aQ = aQ + 1
	goto ea
ef:
	hi = bP
ey:
	dk = hi + 1
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if hj == 48 {
		hi = dk
		goto ey
	}
	dl = hj
	H = dk
	goto eg
eh:
	dm = bQ
ez:
	hk = 1
	dn = dm + hk
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(dm+H+hk))))
	if uint32((hl-48)&255) < 10 {
		dm = dn
		goto ez
	}
	hm = H + dn
	hn = hl
	a6 = dn
	goto ei
ej:
	do = bQ
eA:
	hq = 1
	dp = do + hq
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bR+do+hq))))
	if uint32((hr-48)&255) < 10 {
		do = dp
		goto eA
	}
	a7 = dp
	aR = dp + bR
	hs = hr
	goto ek
el:
	if d == H {
		g = b
		goto d
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(H-1))))
	if oG == 48 {
		aP = 0
		cO = aR
		goto H
	}
	g = b
	goto d
en:
	aP = bS
	cO = a8 + 1
	goto H
eo:
	if bS != 1 {
		bS = hv
		a8 = hu
		goto em
	}
	goto ep
eB:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	oJ = *(*int32)(unsafe.Add(a, _consts[46]))
	j = m.T0[oJ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	oK = m.ExcPending
	if oK != 0 {
		goto a
	}
	if j == 0 {
		goto eC
	}
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cU
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = cU
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = cU
	*(*int64)(unsafe.Add(a, uint32(j))) = cU
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dt == 45 {
		goto eD
	}
	if 9 < uint32((dt-48)&255) {
		bF = dt
		goto aB
	}
	r = j + 8
	hY = c + 84
	K = 1
	t = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if uint32((hZ-58)&255) < 246 {
		y = K
		goto j
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if uint32((h0-58)&255) < 246 {
		y = K
		goto j
	}
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	if o2 != 58 {
		y = K
		goto j
	}
	h1 = hZ*10 + h0
	if 552 < uint32(h1) {
		goto eE
	}
	h2 = h1 << 9 & 15872
	o3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = h2 | o3&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dH
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	if uint32((h3-58)&255) < 246 {
		y = K
		goto j
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if uint32((h4-58)&255) < 246 {
		y = K
		goto j
	}
	h5 = h3*10 + h4
	if 587 < uint32(h5) {
		goto eF
	}
	h6 = h5<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h6 | dH&-1032193
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+5)))
	if o4 != 58 {
		y = K
		goto j
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if uint32((h7-58)&255) < 246 {
		y = K
		goto j
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+7)))
	if uint32((h8-58)&255) < 246 {
		y = K
		goto j
	}
	gY = base.F64_convert_i32_u(h7*10 + h8 - 528)
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = gY
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if o5 != 46 {
		goto eG
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if 9 < uint32((h9-48)&255) {
		y = K
		goto j
	}
	ia = t + 9
	ib = h9
	n7 = gY
	n8 = float64(1)
eH:
	ic = 255
	id = 48
	n9 = base.F64_div(n8, float64(10))
	gZ = base.F64_add(base.F64_mul(base.F64_convert_i32_u(ib&ic-id), n9), n7)
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = gZ
	dI = ia + 1
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if uint32((ie-id)&ic) < 10 {
		ia = dI
		ib = ie
		n7 = gZ
		n8 = n9
		goto eH
	}
	ig = dI
	df = gZ
eI:
	ih = 12288
	if dH&ih == ih {
		goto aW
	}
	if base.F64_ge(df, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(df, float64(60)) != 0 {
		goto aX
	}
aW:
	if h2 != 4096 {
		goto eJ
	}
	if h6&1032192 != 0 {
		goto eK
	}
	if base.F64_eq(df, float64(0)) != 0 {
		goto aX
	}
	aS = 2
C:
	if aS != 0 {
		goto y
	}
	ii = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(ii))))
	switch dJ {
	case 0, 43, 45:
		goto aD
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto y
	case 9, 10, 13, 32:
		goto eL
	default:
	}
	if dJ == 90 {
		goto aD
	}
	goto y
aV:
	goto eB
eC:
	e = -1
	goto c
eM:
	if dv == 90 {
		goto am
	}
	goto b
aY:
	af = 7
	goto m
eD:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if oL != 45 {
		goto y
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if du == 45 {
		goto eN
	}
	if uint32((du-58)&255) < 246 {
		goto b
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if uint32((hB-58)&255) < 246 {
		goto b
	}
	hC = du*10 + hB
	if 11 < uint32(hC-529) {
		goto b
	}
	n = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hC - 528
	dx = p + 4
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dx
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if hD != 45 {
		gH = hD
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p + 5
	hE = c + 84
	hF = 1
	dy = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if uint32((hG-58)&255) < 246 {
		bT = hF
		goto S
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dy)+1)))
	if uint32((hH-58)&255) < 246 {
		bT = hF
		goto S
	}
	hI = hG*10 + hH
	if 30 < uint32(hI-529) {
		bT = 2
		goto S
	}
	oN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = oN&-497 + hI<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(hE))) = dy + 2
	bT = 0
S:
	if bT != 0 {
		goto I
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(hJ))))
	if bU == 58 {
		goto I
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	oO = base.I32_rem_s(dz, int32(100))
	hK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hL = hK & 15
	hM = int32(uint32(hK)>>4) & 31
	oP = base.I32_rem_s(dz, int32(400))
	if oP != 0 {
		goto eO
	}
eP:
	oQ = *(*int32)(unsafe.Add(a, uint32(hL<<2)+uint32(_consts[51])))
	if uint32(hM) <= uint32(oQ) {
		goto aZ
	}
	goto I
eN:
	if bN == 6 {
		goto b
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	if uint32((hx-58)&255) < 246 {
		goto b
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if uint32((hy-58)&255) < 246 {
		goto b
	}
	hz = hx*10 + hy
	if 30 < uint32(hz-529) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = hz<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p + 5
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	switch dv {
	case 0, 43, 45:
		goto am
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
	default:
		goto eM
	}
	hA = dv
	dw = dq
eQ:
	switch hA & 255 {
	case 0:
		goto al
	default:
		goto b
	case 9, 10, 13, 32:
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	hA = oM
	dw = dw + 1
	goto eQ
aZ:
	switch bU {
	case 0, 43, 45:
		goto eR
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		goto b
	case 9, 10, 13, 32:
		goto eS
	default:
	}
	if bU != 90 {
		goto b
	}
eR:
	hN = c + 84
	ay = 1
	I = *(*int32)(unsafe.Add(a, uint32(hN)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	switch bV - 43 {
	case 0, 2:
		goto eT
	case 1:
		J = ay
		goto s
	default:
	}
	if bV != 90 {
		goto eU
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	hO = 1
	oV = oU&57344 | hO
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(oV)
	dD = I + hO
a0:
	*(*int32)(unsafe.Add(a, uint32(hN))) = dD
	J = 0
s:
	dE = J
a1:
	if dE != 0 {
		goto b
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dF = oZ
eV:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	switch o0 {
	case 0:
		goto aY
	default:
		goto b
	case 9, 10, 13, 32:
		goto eW
	}
eX:
	oR = *(*int32)(unsafe.Add(a, uint32(hL<<2)+uint32(_consts[52])))
	if uint32(oR) < uint32(hM) {
		goto I
	}
	goto aZ
eO:
	dA = 0
	if base.B2i32(dz&3 == dA)&base.B2i32(oO != dA) == dA {
		goto eX
	}
	goto eP
eS:
	dG = hJ + 1
	hX = bU
eY:
	switch hX & 255 {
	case 0:
		goto aY
	default:
		goto b
	case 9, 10, 13, 32:
		goto eZ
	}
eT:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if uint32((hP-58)&255) < 246 {
		J = ay
		goto s
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if uint32((hQ-58)&255) < 246 {
		J = ay
		goto s
	}
	hR = hP*10 + hQ
	if 551 < uint32(hR) {
		goto e0
	}
	oW = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	if oW != 58 {
		J = ay
		goto s
	}
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	dB = hR*120 + 2176 | oX&-8191
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(dB)
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if uint32((hS-58)&255) < 246 {
		J = ay
		goto s
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	if uint32((hT-58)&255) < 246 {
		J = ay
		goto s
	}
	hU = hS*10 + hT
	if 587 < uint32(hU) {
		goto e1
	}
	hV = dB + hU<<1 - 1056
	if bV == 45 {
		goto e2
	}
	dC = hV
e3:
	hW = dC&8190 | dB&-8191
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(hW)
	if 1680 < uint32(base.I32_extend16_s(dC<<3)>>4+840) {
		J = 2
		goto s
	}
	oY = hW | 1
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(oY)
	dD = I + 6
	goto a0
eU:
	if bV != 0 {
		J = ay
		goto s
	}
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	oT = oS & 57344
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(oT)
	dD = I
	goto a0
e0:
	dE = 2
	goto a1
e1:
	dE = 2
	goto a1
e2:
	dC = 0 - hV&8190
	goto e3
eW:
	dF = dF + 1
	goto eV
eZ:
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	dG = dG + 1
	hX = o1
	goto eY
j:
	aS = y
	goto C
eE:
	aS = 2
	goto C
eF:
	aS = 2
	goto C
eG:
	ig = t + 8
	df = gY
	goto eI
aX:
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if 1680 < uint32(base.I32_extend16_s(o6<<3)>>4+840) {
		y = 2
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = ig
	y = 0
	goto j
eJ:
	aS = 2
	goto C
eK:
	aS = 2
	goto C
eL:
	dK = ii + 1
	ij = dJ
e4:
	switch ij & 255 {
	case 0:
		goto aA
	default:
		goto b
	case 9, 10, 13, 32:
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	dK = dK + 1
	ij = o7
	goto e4
J:
	in = z + bX
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in))))
	if io == 0 {
		goto a2
	}
	dL = in + 1
	ip = io
e5:
	switch ip & 255 {
	case 0:
		goto a2
	default:
		g = b
		goto d
	case 9, 10, 13, 32:
		goto e6
	}
d5:
	im = 1
	bX = im
	bY = im
	goto J
d4:
	bX = 1
	bY = 0
	goto J
d6:
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	if pb != 97 {
		g = b
		goto d
	}
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	if pc != 108 {
		g = b
		goto d
	}
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	if pd != 115 {
		g = b
		goto d
	}
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(z+4))))
	if pe != 101 {
		g = b
		goto d
	}
	bX = 5
	bY = 0
	goto J
d7:
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(z+1))))
	if o8 != 114 {
		g = b
		goto d
	}
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(z+2))))
	if o9 != 117 {
		g = b
		goto d
	}
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(z+3))))
	if pa != 101 {
		g = b
		goto d
	}
	bX = 4
	bY = 1
	goto J
d3:
	z = z + 1
	goto d2
a2:
	if l2 == 0 {
		h = b
		goto e
	}
	pg = *(*int32)(unsafe.Add(a, _consts[46]))
	al = m.T0[pg].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	ph = m.ExcPending
	if ph != 0 {
		goto a
	}
	if al == 0 {
		i = b
		goto f
	}
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = cV
	*(*int64)(unsafe.Add(a, uint32(al))) = cV
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = cV
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = cV
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(al))) = 15
	*(*int32)(unsafe.Add(a, uint32(l2))) = al
	h = b
	goto e
e6:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dL = dL + 1
	ip = pf
	goto e5
dW:
	dM = Fn13164(m, d)
	a = m.M
	pm = m.ExcPending
	if pm != 0 {
		goto a
	}
	if dM != 0 {
		goto e7
	}
	iq = d
e8:
	a9 = iq
	ba = dM
	goto dX
e7:
	iq = dM
	goto e8
e9:
	it = 0
	if uint32(dO-9) < 4294967288 {
		aT = az
		goto B
	}
	dQ = it
	iu = it
	goto d1
dZ:
	if bZ&255 == 45 {
		goto e9
	}
	if dP != 0 {
		aT = az
		goto B
	}
	if 10 <= uint32((bZ-48)&255) {
		aT = az
		goto B
	}
	goto d0
dU:
	D = d
fa:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	iw = pr - 9
	if 23 < uint32(iw) {
		goto a3
	}
	if int32(1)<<(uint(iw)%32)&8388627 == 0 {
		goto a3
	}
	D = D + 1
	goto fa
fb:
	ix = 1
	iy = -1
	dR = 0
	ps = m.G0
	E = ps - 16
	m.G0 = E
	iz = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if iz < dR {
		goto fc
	}
	iB = iz & 255
	if dR == iB {
		L = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	iC = iB
fd:
	iD = 0
	pt = Fn12325(m, iC, iD)
	a = m.M
	if pt != 0 {
		goto fe
	}
	L = D
w:
	m.G0 = E + 16
	if L == 0 {
		dW = ix
		goto T
	}
	if D == L {
		dW = ix
		goto T
	}
	dV = L
ff:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	iJ = iI - 9
	if 23 < uint32(iJ) {
		goto a4
	}
	if int32(1)<<(uint(iJ)%32)&8388627 == 0 {
		goto a4
	}
	dV = dV + 1
	goto ff
a3:
	goto fb
T:
	iK = dW
	goto dV
fc:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	iA = Fn12706(m, D, E+12)
	a = m.M
	if 0 <= iA {
		iC = iA
		goto fd
	}
	L = D
	goto w
fe:
	dS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(iy) < uint32(dS) {
		goto fg
	}
	aA = D + dS
	dT = iy - dS
fh:
	iE = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	if 0 <= iE {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 4
	iG = Fn12706(m, aA, E+12)
	a = m.M
	if iG < 0 {
		L = aA
		goto w
	}
	iH = iG
fj:
	pu = Fn12325(m, iH, iD)
	a = m.M
	if pu == 0 {
		L = aA
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if !(uint32(dT) < uint32(dU)) {
		aA = aA + dU
		dT = dT - dU
		goto fh
	}
fg:
	L = 0
	goto w
fi:
	iF = iE & 255
	if dR == iF {
		L = aA
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 1
	iH = iF
	goto fj
fk:
	dW = base.B2i32(iI != 0)
	goto T
a4:
	goto fk
a5:
	if l2 == 0 {
		e = b0
		goto c
	}
	if b0 != 0 {
		e = b0
		goto c
	}
	pD = *(*int32)(unsafe.Add(a, _consts[46]))
	ap = m.T0[pD].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	pE = m.ExcPending
	if pE != 0 {
		goto a
	}
	if ap == 0 {
		i = b
		goto f
	}
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(ap))) = cZ
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = cZ
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = cZ
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ap))) = 20
	bc = d
fl:
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	iR = iQ - 9
	if int32(1)<<(uint(iR)%32)&8388627 != 0 {
		goto fm
	}
	iS = 0
fn:
	if iS != 0 {
		goto fo
	}
	iT = iQ
	b1 = 0
fp:
	switch iT & 255 {
	case 0, 9, 10, 13, 32:
		goto fq
	default:
	}
	iU = 1
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(bc+b1+iU))))
	iT = pF
	b1 = b1 + iU
	goto fp
dS:
	b0 = -1
	goto a5
aU:
	iM = 1
	iN = 0
	dX = Fn12324(m, bb, -1, iN)
	a = m.M
	if dX == iN {
		dZ = iM
		goto U
	}
	if bb == dX {
		dZ = iM
		goto U
	}
	dY = dX
fr:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	iP = iO - 9
	if 23 < uint32(iP) {
		goto a6
	}
	if int32(1)<<(uint(iP)%32)&8388627 == 0 {
		goto a6
	}
	dY = dY + 1
	goto fr
U:
	b0 = dZ
	goto a5
a6:
	dZ = base.B2i32(iO&255 != 0)
	goto U
fm:
	iS = base.B2i32(uint32(iR) <= 23)
	goto fn
fo:
	bc = bc + 1
	goto fl
fq:
	pG = Fn12688(m, bc, b1)
	a = m.M
	pH = m.ExcPending
	if pH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = pG
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	e = 0
	goto c
V:
	e = ej
	goto c
A:
	ej = be
	goto V
fs:
	iW = 1
	iX = b2 + base.B2i32(d1 == 45)
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(iX))))
	if pI != 80 {
		be = iW
		goto A
	}
	iY = iX + 1
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(iY))))
	if pJ == 0 {
		be = iW
		goto A
	}
	pK = *(*int32)(unsafe.Add(a, _consts[46]))
	k = m.T0[pK].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	pL = m.ExcPending
	if pL != 0 {
		goto a
	}
	if k == 0 {
		be = -1
		goto A
	}
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = c0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = c0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = c0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(k))) = 12
	aU = iY
	u = d0
	bd = 0
	N = d0
	O = a4
	bK = float64(0)
ft:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	switch b3 {
	case 0:
		goto a7
	default:
	case 9, 10, 13, 32:
		goto fu
	}
	if 5 < uint32(bd) {
		goto h
	}
	if b3 == 84 {
		goto fv
	}
	if bd == 3 {
		goto h
	}
	b4 = b3
	d3 = aU
	i0 = bd
fw:
	i1 = 0
	if 9 < uint32((b4-48)&255) {
		goto fx
	}
	d4 = i1
	i2 = b4
	i3 = d3
fy:
	if 214748364 < d4 {
		goto h
	}
	i4 = d4 * 10
	i5 = i2 & 255
	if -2147483601-i5 < i4 {
		goto h
	}
	i6 = 48
	i7 = i4 + i5 - i6
	i8 = 1
	d5 = i3 + i8
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	if uint32((d6-i6)&255) < 10 {
		d4 = i7
		i2 = d6
		i3 = d5
		goto fy
	}
	s = i7
	d7 = d6
	b5 = d5
	d8 = i8
fz:
	i9 = d7 & 255
	if i9 != 46 {
		goto fA
	}
	ja = b5 + 1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+1)))
	if 9 < uint32((d9-48)&255) {
		ec = d9
		ed = ja
		ee = d8
		g0 = bK
		goto a8
	}
	jb = d9
	jc = ja
	oa = bK
	ob = float64(1)
fB:
	jd = 255
	je = 48
	oc = base.F64_div(ob, float64(10))
	od = base.F64_add(base.F64_mul(base.F64_convert_i32_u(jb&jd-je), oc), oa)
	jf = 1
	ea = jc + jf
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea))))
	if uint32((eb-je)&jd) < 10 {
		jb = eb
		jc = ea
		oa = od
		ob = oc
		goto fB
	}
	ec = eb
	ed = ea
	ee = jf
	g0 = od
a8:
	aB = i0
fC:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[53]))))
	if pO != ec&255 {
		goto fD
	}
	if ee == 0 {
		goto h
	}
	if base.B2i32(i9 == 46)&base.B2i32(aB != 5) != 0 {
		goto h
	}
	switch aB {
	case 0:
		goto fE
	case 1:
		goto fF
	case 2:
		goto fG
	case 3:
		goto fH
	case 4:
		goto fI
	case 5:
		goto fJ
	default:
		aC = u
		aD = N
		aE = O
	}
x:
	jl = 1
	aU = ed + jl
	u = aC
	bd = aB + jl
	N = aD
	O = aE
	bK = g0
	goto ft
aT:
	goto fs
h:
	Fn13161(m, k)
	a = m.M
	pQ = m.ExcPending
	if pQ != 0 {
		goto a
	}
	be = 1
	goto A
fK:
	ei = base.I32_div_s(N, int32(86400))
	if ei^2147483647 < u {
		goto h
	}
	jm = ei + u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = jm
	oe = base.F64_add(bK, base.F64_convert_i32_s(N-ei*86400))
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = oe
	if d1 == 45 {
		goto fL
	}
fM:
	if l2 != 0 {
		goto fN
	}
	Fn13161(m, k)
	a = m.M
	pP = m.ExcPending
	if pP != 0 {
		goto a
	}
	ej = 0
	goto V
a7:
	goto fK
fu:
	iZ = b3
	d2 = aU + 1
fO:
	switch iZ & 255 {
	case 0:
		goto a7
	default:
		goto h
	case 9, 10, 13, 32:
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	iZ = pM
	d2 = d2 + 1
	goto fO
fv:
	if 3 < uint32(bd) {
		goto h
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+1)))
	b4 = pN
	d3 = aU + 1
	i0 = 3
	goto fw
fx:
	s = i1
	d7 = b4
	b5 = d3
	d8 = 0
	goto fz
fA:
	ec = d7
	ed = b5
	ee = d8
	g0 = bK
	goto a8
fD:
	switch aB - 2 {
	case 0, 3:
		goto h
	default:
		aB = aB + 1
		goto fC
	}
fJ:
	eh = base.I32_div_s(s, int32(86400))
	if eh^2147483647 < u {
		goto h
	}
	jk = eh + u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = jk
	aC = jk
	aD = s - eh*86400 + N
	aE = O
	goto x
fI:
	eg = base.I32_div_s(s, int32(1440))
	if eg^2147483647 < u {
		goto h
	}
	jj = eg + u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = jj
	aC = jj
	aD = (s-eg*1440)*60 + N
	aE = O
	goto x
fH:
	ef = base.I32_div_s(s, int32(24))
	if ef^2147483647 < u {
		goto h
	}
	ji = ef + u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ji
	aC = ji
	aD = (s - ef*24) * 3600
	aE = O
	goto x
fG:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	aC = s
	aD = N
	aE = O
	goto x
fF:
	if s^2147483647 < O {
		goto h
	}
	jh = s + O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jh
	aC = u
	aD = N
	aE = jh
	goto x
fE:
	if 178956970 < s {
		goto h
	}
	jg = s * 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jg
	aC = u
	aD = N
	aE = jg
	goto x
fL:
	*(*float64)(unsafe.Add(a, uint32(k)+16)) = base.F64_neg(oe)
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = jn - jm
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = jn - O
	goto fM
fN:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ej = 0
	goto V
fP:
	pR = base.B2i32(bf == 45)
	ek = b6 + (pR | base.B2i32(bf == 43))
	el = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	if 9 < uint32((el-48)&255) {
		g = b
		goto d
	}
	if el&255 == 48 {
		goto fQ
	}
	jr = ek
	js = el
fR:
	jt = 255
	bg = jr - base.B2i32(uint32((js-58)&jt) < 246)
	ju = 0
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if uint32((pS-48)&jt) <= 9 {
		goto fS
	}
	jw = bg
	b7 = ju
fT:
	jx = b7 + 4
	pU = *(*int32)(unsafe.Add(a, _consts[46]))
	aF = m.T0[pU].(func(*base.Module, int32) int32)(m, jx)
	a = m.M
	pV = m.ExcPending
	if pV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aF
	if aF == 0 {
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bg
	pW = Fn27984(m, aF, jx, 9211310, c - -64)
	a = m.M
	pX = m.ExcPending
	if pX != 0 {
		goto a
	}
	if bf == 45 {
		goto fU
	}
	jy = 43
fV:
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(jy)
	ep = jw
fW:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	switch pY {
	case 0:
		goto fX
	default:
	case 9, 10, 13, 32:
		goto fY
	}
g:
	qI = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[qI].(func(*base.Module, int32))(m, aF)
	a = m.M
	qJ = m.ExcPending
	if qJ != 0 {
		goto a
	}
	g = b
	goto d
aS:
	goto fP
fQ:
	jp = ek
fZ:
	em = jp + 1
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	if jq == 48 {
		jp = em
		goto fZ
	}
	jr = em
	js = jq
	goto fR
fS:
	en = ju
f0:
	jv = 1
	eo = en + jv
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(en+bg+jv))))
	if uint32((pT-48)&255) < 10 {
		en = eo
		goto f0
	}
	jw = eo + bg
	b7 = eo
	goto fT
fU:
	jy = 45
	goto fV
i:
	if l2 != 0 {
		goto f1
	}
	qO = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[qO].(func(*base.Module, int32))(m, aF)
	a = m.M
	qP = m.ExcPending
	if qP != 0 {
		goto a
	}
	h = b
	goto e
f2:
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch pZ - 31 {
	case 0:
		goto f3
	case 1:
		goto f4
	case 2:
		goto f5
	case 3:
		goto f6
	case 4:
		goto f7
	case 5:
		goto f8
	case 6:
		goto f9
	case 7:
		goto ga
	case 8:
		goto gb
	case 9:
		goto gc
	case 10:
		goto gd
	case 11:
		goto ge
	default:
		goto i
	}
fX:
	goto f2
fY:
	ep = ep + 1
	goto fW
f3:
	qG = Fn13171(m, c+84, 0)
	a = m.M
	qH = m.ExcPending
	if qH != 0 {
		goto a
	}
	if qG <= 0 {
		goto i
	}
	goto g
ge:
	qC = Fn13171(m, c+84, 255)
	a = m.M
	qD = m.ExcPending
	if qD != 0 {
		goto a
	}
	if 0 < qC {
		goto g
	}
	qE = Fn13171(m, c+84, 0)
	a = m.M
	qF = m.ExcPending
	if qF != 0 {
		goto a
	}
	if qE < 0 {
		goto g
	}
	goto i
gc:
	qy = Fn13171(m, c+84, 65535)
	a = m.M
	qz = m.ExcPending
	if qz != 0 {
		goto a
	}
	if 0 < qy {
		goto g
	}
	qA = Fn13171(m, c+84, 0)
	a = m.M
	qB = m.ExcPending
	if qB != 0 {
		goto a
	}
	if 0 <= qA {
		goto i
	}
	goto g
f8:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 4294967306
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 23300600
	jU = c + 84
	jV = c + 72
	ez = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = *(*int32)(unsafe.Add(a, uint32(jU)))
	jX = jW + 1
	qt = Fn28015(m, jX, 9212251)
	a = m.M
	if qt != 0 {
		goto a9
	}
	qu = Fn28015(m, ez+1, 9212251)
	a = m.M
	if qu != 0 {
		goto a9
	}
	cb = 0
W:
	if 0 < cb {
		goto g
	}
	qw = Fn13171(m, c+84, 0)
	a = m.M
	qx = m.ExcPending
	if qx != 0 {
		goto a
	}
	if 0 <= qw {
		goto i
	}
	goto g
gd:
	qp = Fn13171(m, c+84, 127)
	a = m.M
	qq = m.ExcPending
	if qq != 0 {
		goto a
	}
	if 0 < qp {
		goto g
	}
	qr = Fn13171(m, c+84, -128)
	a = m.M
	qs = m.ExcPending
	if qs != 0 {
		goto a
	}
	if 0 <= qr {
		goto i
	}
	goto g
gb:
	ql = Fn13171(m, c+84, 32767)
	a = m.M
	qm = m.ExcPending
	if qm != 0 {
		goto a
	}
	if 0 < ql {
		goto g
	}
	qn = Fn13171(m, c+84, -32768)
	a = m.M
	qo = m.ExcPending
	if qo != 0 {
		goto a
	}
	if 0 <= qn {
		goto i
	}
	goto g
f7:
	qh = Fn13171(m, c+84, 2147483647)
	a = m.M
	qi = m.ExcPending
	if qi != 0 {
		goto a
	}
	if 0 < qh {
		goto g
	}
	qj = Fn13171(m, c+84, -2147483648)
	a = m.M
	qk = m.ExcPending
	if qk != 0 {
		goto a
	}
	if 0 <= qj {
		goto i
	}
	goto g
ga:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 4294967316
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 23300576
	jN = c + 84
	jO = c + 72
	ew = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(jN)))
	jQ = jP + 1
	qc = Fn28015(m, jQ, 9212251)
	a = m.M
	if qc != 0 {
		goto ba
	}
	qd = Fn28015(m, ew+1, 9212251)
	a = m.M
	if qd != 0 {
		goto ba
	}
	ca = 0
X:
	if 0 < ca {
		goto g
	}
	qf = Fn13171(m, c+84, 0)
	a = m.M
	qg = m.ExcPending
	if qg != 0 {
		goto a
	}
	if 0 <= qf {
		goto i
	}
	goto g
f9:
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 4294967315
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 23300512
	jz = c + 84
	jA = c + 72
	eq = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(jz)))
	jC = jB + 1
	p6 = Fn28015(m, jC, 9212251)
	a = m.M
	if p6 != 0 {
		goto bb
	}
	p7 = Fn28015(m, eq+1, 9212251)
	a = m.M
	if p7 != 0 {
		goto bb
	}
	b8 = 0
Y:
	if 0 < b8 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 23300544
	jG = c + 84
	jH = c + 72
	et = *(*int32)(unsafe.Add(a, uint32(jH)))
	jI = *(*int32)(unsafe.Add(a, uint32(jG)))
	jJ = jI + 1
	p9 = Fn28015(m, jJ, 9212251)
	a = m.M
	if p9 != 0 {
		goto bc
	}
	qa = Fn28015(m, et+1, 9212251)
	a = m.M
	if qa != 0 {
		goto bc
	}
	b9 = 0
Z:
	if 0 <= b9 {
		goto i
	}
	goto g
f5:
	p4 = Fn13171(m, c+84, 0)
	a = m.M
	p5 = m.ExcPending
	if p5 != 0 {
		goto a
	}
	if 0 <= p4 {
		goto i
	}
	goto g
f4:
	p2 = Fn13171(m, c+84, 0)
	a = m.M
	p3 = m.ExcPending
	if p3 != 0 {
		goto a
	}
	if p2 < 0 {
		goto i
	}
	goto g
f6:
	if bf == 45 {
		goto g
	}
	p0 = Fn13171(m, c+84, 0)
	a = m.M
	p1 = m.ExcPending
	if p1 != 0 {
		goto a
	}
	if 0 < p0 {
		goto i
	}
	goto g
bb:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(jB))))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if er != jD {
		goto gf
	}
	if er == 45 {
		goto gg
	}
	es = 1
gh:
	jE = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	if jE != jF {
		goto gi
	}
	p8 = Fn28015(m, jC, eq+1)
	a = m.M
	b8 = p8 * es
	goto Y
gf:
	b8 = jD - er
	goto Y
gg:
	es = -1
	goto gh
gi:
	b8 = (jE - jF) * es
	goto Y
bc:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(jI))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	if eu != jK {
		goto gj
	}
	if eu == 45 {
		goto gk
	}
	ev = 1
gl:
	jL = *(*int32)(unsafe.Add(a, uint32(jG)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	if jL != jM {
		goto gm
	}
	qb = Fn28015(m, jJ, et+1)
	a = m.M
	b9 = qb * ev
	goto Z
gj:
	b9 = jK - eu
	goto Z
gk:
	ev = -1
	goto gl
gm:
	b9 = (jL - jM) * ev
	goto Z
ba:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(jP))))
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	if ex != jR {
		goto gn
	}
	if ex == 45 {
		goto gp
	}
	ey = 1
gq:
	jS = *(*int32)(unsafe.Add(a, uint32(jN)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	if jS != jT {
		goto gr
	}
	qe = Fn28015(m, jQ, ew+1)
	a = m.M
	ca = qe * ey
	goto X
gn:
	ca = jR - ex
	goto X
gp:
	ey = -1
	goto gq
gr:
	ca = (jS - jT) * ey
	goto X
a9:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(jW))))
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if eA != jY {
		goto gs
	}
	if eA == 45 {
		goto gt
	}
	eB = 1
gu:
	jZ = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	j0 = *(*int32)(unsafe.Add(a, uint32(jV)+4))
	if jZ != j0 {
		goto gv
	}
	qv = Fn28015(m, jX, ez+1)
	a = m.M
	cb = qv * eB
	goto W
gs:
	cb = jY - eA
	goto W
gt:
	eB = -1
	goto gu
gv:
	cb = (jZ - j0) * eB
	goto W
gw:
	qQ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[qQ].(func(*base.Module, int32))(m, aF)
	a = m.M
	qR = m.ExcPending
	if qR != 0 {
		goto a
	}
	i = b
	goto f
f1:
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	qL = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = m.T0[qL].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	qM = m.ExcPending
	if qM != 0 {
		goto a
	}
	if aq == 0 {
		goto gw
	}
	gW = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = gW
	*(*int64)(unsafe.Add(a, uint32(aq))) = gW
	u2 = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = u2
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = gW
	qN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = qN
	*(*int32)(unsafe.Add(a, uint32(aq))) = qK
	*(*int32)(unsafe.Add(a, uint32(l2))) = aq
	h = b
	goto e
dM:
	aW = cd - 65
	goto z
dN:
	aW = cd - 71
	goto z
dO:
	aW = cd + 4
	goto z
dP:
	aW = 63
	goto z
dG:
	bh = eE + 1
	goto dH
dJ:
	if ar&3 != 2 {
		g = b
		goto d
	}
	eI = j7
gx:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if uint32((bj-65)&255) < 26 {
		eJ = -65
		goto bd
	}
	if uint32((bj-97)&255) < 26 {
		eJ = -71
		goto bd
	}
	if 10 <= uint32((bj-48)&255) {
		goto gy
	}
	eJ = 4
bd:
	if (bj+eJ)&15 != 0 {
		g = b
		goto d
	}
	eL = ar
	eM = eF + 1
	eN = bh
	goto R
dI:
	j8 = 3
	if ar&j8 != j8 {
		g = b
		goto d
	}
	eG = j7
gz:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if uint32((bi-65)&255) < 26 {
		eH = -65
		goto be
	}
	if uint32((bi-97)&255) < 26 {
		eH = -71
		goto be
	}
	if 10 <= uint32((bi-48)&255) {
		goto gA
	}
	eH = 4
be:
	if (bi+eH)&3 != 0 {
		g = b
		goto d
	}
	eL = ar
	eM = eF + 2
	eN = bh
	goto R
gA:
	switch bi - 43 {
	case 0, 4:
		g = b
		goto d
	default:
		eG = eG - 1
		goto gz
	}
gy:
	switch bj - 43 {
	case 0, 4:
		g = b
		goto d
	default:
		eI = eI - 1
		goto gx
	}
dB:
	cg = 0
	Fn12269(m, cg, cg, cg, 15, cg)
	a = m.M
	qX = m.ExcPending
	if qX != 0 {
		goto a
	}
	qY = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[qY].(func(*base.Module, int32))(m, F)
	a = m.M
	qZ = m.ExcPending
	if qZ != 0 {
		goto a
	}
	g = b
	goto d
dC:
	eO = d + 1
	ch = cf
	eP = ka
gB:
	kb = 255
	aX = eP & kb
	kc = aX - 65
	if uint32(kc&kb) <= 25 {
		eQ = kc
		goto bf
	}
	if uint32((aX-97)&255) <= 25 {
		eR = aX - 71
		goto bg
	}
	if uint32((aX-48)&255) <= 9 {
		eR = aX + 4
		goto bg
	}
	kd = aX - 43
	if 18 < uint32(kd&255) {
		eQ = -1
		goto bf
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(kd&255<<2)+uint32(_consts[54])))
	eQ = q0
bf:
	eR = eQ
bg:
	if 0 <= eR {
		goto gC
	}
	eS = ch
gD:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	if ke != 0 {
		eO = eO + 1
		ch = eS
		eP = ke
		goto gB
	}
	kf = eS
	goto dD
gC:
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(eP)
	eS = ch + 1
	goto gD
dw:
	ki = base.B2i32(uint32(kh) <= 23)
	goto dx
dy:
	aY = aY + 1
	goto dv
aO:
	kj = 1
	q2 = int32(*(*uint8)(unsafe.Add(a, uint32(aY+v+kj))))
	ci = q2
	v = v + kj
	goto dz
gE:
	kl = (base.B2i32(eU&255 != 0) | v) & 1
	if kl != 0 {
		goto bh
	}
	if l2 == 0 {
		goto bh
	}
	q4 = *(*int32)(unsafe.Add(a, _consts[46]))
	G = m.T0[q4].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	q5 = m.ExcPending
	if q5 != 0 {
		goto a
	}
	if G == 0 {
		i = b
		goto f
	}
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(G))) = c2
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = c2
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = c2
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(G))) = 43
	bk = Fn12688(m, aY, v)
	a = m.M
	q6 = m.ExcPending
	if q6 != 0 {
		goto a
	}
	if bk == 0 {
		goto gF
	}
	if v == 0 {
		goto bi
	}
	km = v & 2
	if km != 0 {
		goto gG
	}
	kp = bk
	kq = v
gH:
	if uint32(v) < 4 {
		goto bi
	}
	aG = kp
	kr = kq + 4
gI:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if 97 <= uint32(ks) {
		goto gJ
	}
gK:
	kt = aG + 1
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(kt))))
	if 97 <= uint32(ku) {
		goto gL
	}
gM:
	kv = aG + 2
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(kv))))
	if 97 <= uint32(kw) {
		goto gN
	}
gO:
	kx = aG + 3
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(kx))))
	if 97 <= uint32(ky) {
		goto gP
	}
gQ:
	eW = 4
	kz = kr - eW
	if eW < kz {
		aG = aG + eW
		kr = kz
		goto gI
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = int32(uint32(v) >> 1)
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	h = b
	goto e
aP:
	goto gE
bh:
	if kl != 0 {
		g = b
		goto d
	}
	h = b
	goto e
gF:
	cj = 0
	Fn12269(m, cj, cj, cj, 15, cj)
	a = m.M
	q7 = m.ExcPending
	if q7 != 0 {
		goto a
	}
	q8 = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[q8].(func(*base.Module, int32))(m, G)
	a = m.M
	q9 = m.ExcPending
	if q9 != 0 {
		goto a
	}
	g = b
	goto d
gG:
	eV = 0
gR:
	kn = bk + eV
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(kn))))
	if 97 <= uint32(ko) {
		goto gS
	}
gT:
	ck = eV + 1
	if km != ck {
		eV = ck
		goto gR
	}
	kp = bk + ck
	kq = v - ck
	goto gH
gS:
	ra = ko - 32
	*(*uint8)(unsafe.Add(a, uint32(kn))) = uint8(ra)
	goto gT
gJ:
	rb = ks - 32
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(rb)
	goto gK
gL:
	rc = ku - 32
	*(*uint8)(unsafe.Add(a, uint32(kt))) = uint8(rc)
	goto gM
gN:
	rd = kw - 32
	*(*uint8)(unsafe.Add(a, uint32(kv))) = uint8(rd)
	goto gO
gP:
	re = ky - 32
	*(*uint8)(unsafe.Add(a, uint32(kx))) = uint8(re)
	goto gQ
dt:
	if b == 0 {
		goto gU
	}
	eY = d
	cl = b
gV:
	bl = Fn12689(m, eY)
	a = m.M
	rh = m.ExcPending
	if rh != 0 {
		goto a
	}
	if bl == 0 {
		i = cl
		goto f
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if kB != 0 {
		goto gW
	}
gX:
	kE = Fn12574(m, bl)
	a = m.M
	rj = m.ExcPending
	if rj != 0 {
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rk].(func(*base.Module, int32))(m, bl)
	a = m.M
	rl = m.ExcPending
	if rl != 0 {
		goto a
	}
	if kE == 0 {
		g = cl
		goto d
	}
	Fn12563(m, kE)
	a = m.M
	rm = m.ExcPending
	if rm != 0 {
		goto a
	}
	kF = eY
	cm = cl
	goto du
gU:
	eX = Fn13164(m, d)
	a = m.M
	rg = m.ExcPending
	if rg != 0 {
		goto a
	}
	if eX != 0 {
		goto gY
	}
	kA = d
gZ:
	eY = kA
	cl = eX
	goto gV
gY:
	kA = eX
	goto gZ
gW:
	eZ = kB
	e0 = bl
g0:
	if uint32((eZ-127)&255) < 162 {
		goto bj
	}
	switch eZ&255 - 34 {
	case 0, 5, 26, 28, 58, 60, 62, 89, 90, 91:
		goto bj
	default:
	}
g1:
	kC = e0 + 1
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC))))
	if kD != 0 {
		eZ = kD
		e0 = kC
		goto g0
	}
	goto gX
bj:
	ri = 95
	*(*uint8)(unsafe.Add(a, uint32(e0))) = uint8(ri)
	goto g1
bk:
	if l3 == 0 {
		goto bl
	}
	if e3 != 0 {
		goto bl
	}
	cn = Fn12465(m, d, c+84)
	a = m.M
	rt = m.ExcPending
	if rt != 0 {
		goto a
	}
	kM = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if kM == 0 {
		goto g2
	}
	e4 = Fn12546(m, l3, kM)
	a = m.M
	ru = m.ExcPending
	if ru != 0 {
		goto a
	}
	co = 0
	kO = base.B2i32(e4 == co)
	if l2 == co {
		bq = co
		aZ = kO
		goto aa
	}
	if e4 == 0 {
		bq = co
		aZ = kO
		goto aa
	}
	rv = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	rw = Fn12689(m, rv)
	a = m.M
	rx = m.ExcPending
	if rx != 0 {
		goto a
	}
	bq = rw
	aZ = 0
aa:
	if cn == 0 {
		goto bm
	}
	if aZ != 0 {
		goto g3
	}
	kP = l2
g4:
	if kP != 0 {
		goto bm
	}
	ry = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[ry].(func(*base.Module, int32))(m, cn)
	a = m.M
	rz = m.ExcPending
	if rz != 0 {
		goto a
	}
bm:
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if kQ == 0 {
		a0 = bq
		a1 = cn
		cp = aZ
		goto bn
	}
	rA = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rA].(func(*base.Module, int32))(m, kQ)
	a = m.M
	rB = m.ExcPending
	if rB != 0 {
		goto a
	}
	a0 = bq
	a1 = cn
	cp = aZ
bn:
	kS = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if kS == 0 {
		goto g5
	}
	if cp != 0 {
		e = cp
		goto c
	}
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+44))
	e5 = 0
	if kT == e5 {
		e6 = e5
		goto bo
	}
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+36))
	if kU == 0 {
		e6 = e5
		goto bo
	}
	rC = Fn12297(m, kU, d)
	a = m.M
	e6 = rC
bo:
	if e6 == 0 {
		goto g6
	}
	kX = 0
	if l2 == kX {
		e = kX
		goto c
	}
g7:
	rF = *(*int32)(unsafe.Add(a, _consts[46]))
	P = m.T0[rF].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	rG = m.ExcPending
	if rG != 0 {
		goto a
	}
	if P != 0 {
		goto g8
	}
	if a1 != 0 {
		goto g9
	}
ha:
	if a0 == 0 {
		i = b
		goto f
	}
	rL = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rL].(func(*base.Module, int32))(m, a0)
	a = m.M
	rM = m.ExcPending
	if rM != 0 {
		goto a
	}
	i = b
	goto f
dr:
	e3 = -1
	goto bk
aN:
	bn = 1
	bo = Fn12324(m, bm, -1, bn)
	a = m.M
	if bo == 0 {
		bp = bn
		goto D
	}
	if bm == bo {
		bp = bn
		goto D
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if rs == 58 {
		goto hb
	}
	kJ = bo
hc:
	e2 = kJ
hd:
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	kL = kK - 9
	if 23 < uint32(kL) {
		goto bp
	}
	if int32(1)<<(uint(kL)%32)&8388627 == 0 {
		goto bp
	}
	e2 = e2 + 1
	goto hd
D:
	e3 = bp
	goto bk
hb:
	kH = 1
	kI = bo + kH
	e1 = Fn12324(m, kI, -1, kH)
	a = m.M
	if e1 == 0 {
		bp = bn
		goto D
	}
	if kI == e1 {
		bp = bn
		goto D
	}
	kJ = e1
	goto hc
bp:
	bp = base.B2i32(kK&255 != 0)
	goto D
bl:
	kR = 0
	if l3 != 0 {
		a0 = kR
		a1 = kR
		cp = e3
		goto bn
	}
	e = 3
	goto c
g2:
	kN = 0
	bq = kN
	aZ = kN
	goto aa
g3:
	kP = 0
	goto g4
g5:
	e = 3
	goto c
g6:
	rD = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(rD)+48))
	if e7 == 0 {
		goto he
	}
	e8 = 0
	if e7 == e8 {
		cq = e8
		goto bq
	}
	kV = *(*int32)(unsafe.Add(a, uint32(e7)+36))
	if kV == 0 {
		cq = e8
		goto bq
	}
	rE = Fn12297(m, kV, d)
	a = m.M
	cq = rE
bq:
	kW = base.B2i32(cq == 0)
	if cq == 0 {
		e = kW
		goto c
	}
	if l2 != 0 {
		goto g7
	}
	e = kW
	goto c
he:
	e = 1
	goto c
g8:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(P))) = c4
	*(*int64)(unsafe.Add(a, uint32(P)+24)) = c4
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = c4
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(P))) = 28
	if a1 != 0 {
		goto hf
	}
	rH = Fn12689(m, d)
	a = m.M
	rI = m.ExcPending
	if rI != 0 {
		goto a
	}
	kY = rH
hg:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = kY
	if a0 != 0 {
		goto hh
	}
hi:
	*(*int32)(unsafe.Add(a, uint32(l2))) = P
	e = 0
	goto c
hf:
	kY = a1
	goto hg
hh:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a0
	goto hi
g9:
	rJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rJ].(func(*base.Module, int32))(m, a1)
	a = m.M
	rK = m.ExcPending
	if rK != 0 {
		goto a
	}
	goto ha
aM:
	kZ = 3
	if b == 0 {
		ag = kZ
		goto l
	}
	rS = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rS].(func(*base.Module, int32))(m, b)
	a = m.M
	rT = m.ExcPending
	if rT != 0 {
		goto a
	}
	ag = kZ
	goto l
dq:
	e = 0
	goto c
br:
	if l3 == 0 {
		e = k0
		goto c
	}
	rV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if rV == 0 {
		e = k0
		goto c
	}
	if fd != 0 {
		e = fd
		goto c
	}
	bs = Fn13173(m, d)
	a = m.M
	rW = m.ExcPending
	if rW != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if bs != 0 {
		goto hj
	}
	if at == 0 {
		goto K
	}
	la = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if la == 0 {
		goto bs
	}
	lb = *(*int32)(unsafe.Add(a, uint32(la)+48))
	if lb == 0 {
		goto bs
	}
	lc = Fn12297(m, lb, d)
	a = m.M
	if lc != 0 {
		ff = lc
		goto bt
	}
bs:
	r1 = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if r1 == 1 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if ld == 0 {
		goto K
	}
	le = *(*int32)(unsafe.Add(a, uint32(ld)+48))
	if le == 0 {
		goto K
	}
	lf = Fn12297(m, le, d)
	a = m.M
	if lf != 0 {
		ff = lf
		goto bt
	}
K:
	r2 = Fn12234(m, d)
	a = m.M
	ff = r2
bt:
	fg = ff
hk:
	lg = 4
	if fg == 0 {
		e = lg
		goto c
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(fg)+48))
	if r3 != 3 {
		e = lg
		goto c
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if r4 != 2 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 5
	e = 0
	goto c
do:
	fd = -1
	goto br
aL:
	e9 = 1
	fa = Fn12324(m, br, -1, e9)
	a = m.M
	if fa == 0 {
		fc = e9
		goto ab
	}
	if br == fa {
		fc = e9
		goto ab
	}
	fb = fa
hm:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	k3 = k2 - 9
	if 23 < uint32(k3) {
		goto bu
	}
	if int32(1)<<(uint(k3)%32)&8388627 == 0 {
		goto bu
	}
	fb = fb + 1
	goto hm
ab:
	fd = fc
	goto br
bu:
	fc = base.B2i32(k2&255 != 0)
	goto ab
hj:
	if at == 0 {
		goto L
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if k4 == 0 {
		goto bv
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+48))
	if k5 == 0 {
		goto bv
	}
	k6 = Fn12297(m, k5, bs)
	a = m.M
	if k6 != 0 {
		fe = k6
		goto bw
	}
bv:
	rX = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if rX == 1 {
		goto L
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if k7 == 0 {
		goto L
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+48))
	if k8 == 0 {
		goto L
	}
	k9 = Fn12297(m, k8, bs)
	a = m.M
	if k9 != 0 {
		fe = k9
		goto bw
	}
L:
	rY = Fn12234(m, bs)
	a = m.M
	fe = rY
bw:
	rZ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[rZ].(func(*base.Module, int32))(m, bs)
	a = m.M
	r0 = m.ExcPending
	if r0 != 0 {
		goto a
	}
	fg = fe
	goto hk
hl:
	e = 0
	goto c
dm:
	fh = 2
	goto dn
bx:
	if l2 == 0 {
		goto by
	}
	if bu != 0 {
		goto by
	}
	r9 = *(*int32)(unsafe.Add(a, _consts[46]))
	au = m.T0[r9].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	sa = m.ExcPending
	if sa != 0 {
		goto a
	}
	if au == 0 {
		i = b
		goto f
	}
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(au))) = c5
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = c5
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = c5
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(au))) = 24
	sb = Fn12689(m, d)
	a = m.M
	sc = m.ExcPending
	if sc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = sb
	*(*int32)(unsafe.Add(a, uint32(l2))) = au
by:
	if l3 == 0 {
		e = bu
		goto c
	}
	if bu != 0 {
		e = bu
		goto c
	}
	sd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if sd != 2 {
		goto hn
	}
	fm = Fn13173(m, d)
	a = m.M
	se = m.ExcPending
	if se != 0 {
		goto a
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if fm != 0 {
		goto ho
	}
	sj = Fn12625(m, 0, lm, d, l3)
	a = m.M
	sk = m.ExcPending
	if sk != 0 {
		goto a
	}
hp:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 3
	e = 0
	goto c
dk:
	bu = -1
	goto bx
aK:
	fi = 1
	fj = Fn12324(m, bt, -1, fi)
	a = m.M
	if fj == 0 {
		fl = fi
		goto ac
	}
	if bt == fj {
		fl = fi
		goto ac
	}
	fk = fj
hq:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(fk))))
	ll = lk - 9
	if 23 < uint32(ll) {
		goto bz
	}
	if int32(1)<<(uint(ll)%32)&8388627 == 0 {
		goto bz
	}
	fk = fk + 1
	goto hq
ac:
	bu = fl
	goto bx
bz:
	fl = base.B2i32(lk&255 != 0)
	goto ac
hn:
	e = 0
	goto c
ho:
	sf = Fn12625(m, 0, lm, fm, l3)
	a = m.M
	sg = m.ExcPending
	if sg != 0 {
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sh].(func(*base.Module, int32))(m, fm)
	a = m.M
	si = m.ExcPending
	if si != 0 {
		goto a
	}
	goto hp
bA:
	if l2 == 0 {
		goto bB
	}
	if bw != 0 {
		goto bB
	}
	sm = *(*int32)(unsafe.Add(a, _consts[46]))
	av = m.T0[sm].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	sn = m.ExcPending
	if sn != 0 {
		goto a
	}
	if av == 0 {
		i = b
		goto f
	}
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(av))) = c6
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = c6
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = c6
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = c6
	*(*int32)(unsafe.Add(a, uint32(av))) = 23
	so = Fn12689(m, d)
	a = m.M
	sp = m.ExcPending
	if sp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = so
	*(*int32)(unsafe.Add(a, uint32(l2))) = av
bB:
	if l3 == 0 {
		e = bw
		goto c
	}
	if bw != 0 {
		e = bw
		goto c
	}
	sq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if sq != 2 {
		goto hr
	}
	sr = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	if sr == 2 {
		e = 0
		goto c
	}
	fr = Fn13173(m, d)
	a = m.M
	ss = m.ExcPending
	if ss != 0 {
		goto a
	}
	if fr != 0 {
		goto hs
	}
	sx = Fn12616(m, l3, d)
	a = m.M
	sy = m.ExcPending
	if sy != 0 {
		goto a
	}
	fs = sx
ht:
	if fs < 0 {
		i = b
		goto f
	}
	if fs != 0 {
		goto hu
	}
	lq = 2
hv:
	e = lq
	goto c
di:
	bw = -1
	goto bA
aJ:
	fn = 1
	fo = Fn12324(m, bv, -1, fn)
	a = m.M
	if fo == 0 {
		fq = fn
		goto ad
	}
	if bv == fo {
		fq = fn
		goto ad
	}
	fp = fo
hw:
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	lp = lo - 9
	if 23 < uint32(lp) {
		goto bC
	}
	if int32(1)<<(uint(lp)%32)&8388627 == 0 {
		goto bC
	}
	fp = fp + 1
	goto hw
ad:
	bw = fq
	goto bA
bC:
	fq = base.B2i32(lo&255 != 0)
	goto ad
hr:
	e = 0
	goto c
hs:
	st = Fn12616(m, l3, fr)
	a = m.M
	su = m.ExcPending
	if su != 0 {
		goto a
	}
	sv = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sv].(func(*base.Module, int32))(m, fr)
	a = m.M
	sw = m.ExcPending
	if sw != 0 {
		goto a
	}
	fs = st
	goto ht
hu:
	lq = 0
	goto hv
bD:
	if l2 == 0 {
		e = cr
		goto c
	}
	if cr != 0 {
		e = cr
		goto c
	}
	sA = *(*int32)(unsafe.Add(a, _consts[46]))
	aw = m.T0[sA].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	sB = m.ExcPending
	if sB != 0 {
		goto a
	}
	if aw == 0 {
		i = b
		goto f
	}
	c7 = 0
	*(*int64)(unsafe.Add(a, uint32(aw))) = c7
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = c7
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = c7
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(aw))) = 22
	sC = Fn12689(m, d)
	a = m.M
	sD = m.ExcPending
	if sD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = sC
	*(*int32)(unsafe.Add(a, uint32(l2))) = aw
	e = 0
	goto c
dg:
	cr = -1
	goto bD
aI:
	ft = 1
	fu = Fn12324(m, bx, -1, ft)
	a = m.M
	if fu == 0 {
		fw = ft
		goto ae
	}
	if bx == fu {
		fw = ft
		goto ae
	}
	fv = fu
hx:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	lt = ls - 9
	if 23 < uint32(lt) {
		goto bE
	}
	if int32(1)<<(uint(lt)%32)&8388627 == 0 {
		goto bE
	}
	fv = fv + 1
	goto hx
ae:
	cr = fw
	goto bD
bE:
	fw = base.B2i32(ls&255 != 0)
	goto ae
bF:
	if fz != 0 {
		e = fz
		goto c
	}
	if l3 != 0 {
		goto hy
	}
	ct = 0
	if l2 == ct {
		e = ct
		goto c
	}
	bD = ct
	fB = ct
hz:
	sQ = *(*int32)(unsafe.Add(a, _consts[46]))
	Q = m.T0[sQ].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	sR = m.ExcPending
	if sR != 0 {
		goto a
	}
	if Q == 0 {
		goto hA
	}
	c8 = 0
	*(*int64)(unsafe.Add(a, uint32(Q))) = c8
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = c8
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(Q))) = 21
	if bD != 0 {
		goto hB
	}
	sU = Fn12689(m, d)
	a = m.M
	sV = m.ExcPending
	if sV != 0 {
		goto a
	}
	lB = sU
hC:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = lB
	if fB != 0 {
		goto hD
	}
hE:
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	e = 0
	goto c
de:
	fz = -1
	goto bF
aH:
	bz = 1
	bA = Fn12324(m, by, -1, bz)
	a = m.M
	if bA == 0 {
		bB = bz
		goto E
	}
	if by == bA {
		bB = bz
		goto E
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if sF == 58 {
		goto hF
	}
	lx = bA
hG:
	fy = lx
hH:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fy))))
	lz = ly - 9
	if 23 < uint32(lz) {
		goto bG
	}
	if int32(1)<<(uint(lz)%32)&8388627 == 0 {
		goto bG
	}
	fy = fy + 1
	goto hH
E:
	fz = bB
	goto bF
hF:
	lv = 1
	lw = bA + lv
	fx = Fn12324(m, lw, -1, lv)
	a = m.M
	if fx == 0 {
		bB = bz
		goto E
	}
	if lw == fx {
		bB = bz
		goto E
	}
	lx = fx
	goto hG
bG:
	bB = base.B2i32(ly&255 != 0)
	goto E
hI:
	fC = 0
	if bC == fC {
		e = fC
		goto c
	}
	sY = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sY].(func(*base.Module, int32))(m, bC)
	a = m.M
	sZ = m.ExcPending
	if sZ != 0 {
		goto a
	}
	e = fC
	goto c
hy:
	bC = Fn12465(m, d, c+84)
	a = m.M
	sG = m.ExcPending
	if sG != 0 {
		goto a
	}
	sH = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fA = Fn12546(m, l3, sH)
	a = m.M
	sI = m.ExcPending
	if sI != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if fA != 0 {
		goto bH
	}
	if cs == 0 {
		goto bH
	}
	sJ = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sJ].(func(*base.Module, int32))(m, cs)
	a = m.M
	sK = m.ExcPending
	if sK != 0 {
		goto a
	}
	if bC == 0 {
		g = b
		goto d
	}
	sL = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sL].(func(*base.Module, int32))(m, bC)
	a = m.M
	sM = m.ExcPending
	if sM != 0 {
		goto a
	}
	g = b
	goto d
bH:
	if fA != 0 {
		goto hJ
	}
	lA = 0
hK:
	if cs != 0 {
		goto hL
	}
hM:
	if l2 == 0 {
		goto hI
	}
	bD = bC
	fB = lA
	goto hz
hJ:
	sN = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	lA = sN
	goto hK
hL:
	sO = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sO].(func(*base.Module, int32))(m, cs)
	a = m.M
	sP = m.ExcPending
	if sP != 0 {
		goto a
	}
	goto hM
hA:
	if bD == 0 {
		i = b
		goto f
	}
	sS = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[sS].(func(*base.Module, int32))(m, bD)
	a = m.M
	sT = m.ExcPending
	if sT != 0 {
		goto a
	}
	i = b
	goto f
hB:
	lB = bD
	goto hC
hD:
	sW = Fn12689(m, fB)
	a = m.M
	sX = m.ExcPending
	if sX != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = sW
	goto hE
v:
	if a2 == 7 {
		g = b
		goto d
	}
	h = b
	goto e
c7:
	lC = C + 1
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(lC))))
	if s0 != 97 {
		goto bI
	}
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+2))))
	if s1 != 78 {
		goto bI
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(C+3))))
	if lD != 0 {
		goto hN
	}
	fD = 4
hO:
	if l2 == 0 {
		a2 = fD
		goto v
	}
	if lD != 0 {
		a2 = fD
		goto v
	}
	s2 = *(*int32)(unsafe.Add(a, _consts[45]))
	s3 = *(*int32)(unsafe.Add(a, _consts[46]))
	q = m.T0[s3].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	s4 = m.ExcPending
	if s4 != 0 {
		goto a
	}
	if l0 == s2 {
		goto hP
	}
	if q == 0 {
		i = b
		goto f
	}
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = gX
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = gX
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = gX
	*(*int32)(unsafe.Add(a, uint32(q))) = 14
	u4 = *(*float64)(unsafe.Add(a, _consts[55]))
	*(*float64)(unsafe.Add(a, uint32(q)+8)) = u4
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	h = b
	goto e
bI:
	fF = C
	lF = lC
	lG = a4
	goto c9
hN:
	fD = 7
	goto hO
hP:
	if q == 0 {
		i = b
		goto f
	}
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = c9
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = c9
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = c9
	*(*int32)(unsafe.Add(a, uint32(q))) = 13
	u3 = *(*float64)(unsafe.Add(a, _consts[55]))
	*(*float32)(unsafe.Add(a, uint32(q)+8)) = base.F32_demote_f64(u3)
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	h = b
	goto e
Q:
	if cv != 0 {
		goto hQ
	}
	cw = C + base.B2i32(lJ == 43)
hR:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	switch cx - 43 {
	case 0, 2:
		g = b
		goto d
	case 1:
		goto hS
	default:
	}
	if cx == 0 {
		g = b
		goto d
	}
hS:
	lL = cx - 58
	if 246 <= uint32(lL&255) {
		goto hT
	}
	fI = cx
	cy = cw
hU:
	if fI&255 == 46 {
		goto hV
	}
	fL = fI
	bE = cy
	lQ = 1
hW:
	if lQ != 0 {
		goto hX
	}
	lR = 0
hY:
	if lR != 0 {
		g = b
		goto d
	}
	if (fL|32)&255 == 101 {
		goto hZ
	}
	lV = fL
	lW = bE
h0:
	fN = lV
	fO = lW + 1
h1:
	lX = fN&255 - 9
	if 23 < uint32(lX) {
		goto bJ
	}
	if int32(1)<<(uint(lX)%32)&8388627 == 0 {
		goto bJ
	}
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(fO))))
	fN = tc
	fO = fO + 1
	goto h1
da:
	fG = 7
	goto db
dc:
	if l == 0 {
		i = b
		goto f
	}
	da = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = da
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = da
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = da
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(l))) = 13
	if cv == 0 {
		u6 = *(*float64)(unsafe.Add(a, _consts[47]))
		*(*float32)(unsafe.Add(a, uint32(l)+8)) = base.F32_demote_f64(u6)
		*(*int32)(unsafe.Add(a, uint32(l2))) = l
		h = b
		goto e
	}
	u5 = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*float32)(unsafe.Add(a, uint32(l)+8)) = base.F32_demote_f64(u5)
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	h = b
	goto e
dd:
	u7 = *(*float64)(unsafe.Add(a, _consts[56]))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = u7
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	h = b
	goto e
hQ:
	cw = lH
	goto hR
hT:
	lM = cw
h2:
	fH = lM + 1
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if uint32((lN-48)&255) < 10 {
		lM = fH
		goto h2
	}
	fI = lN
	cy = fH
	goto hU
hV:
	fJ = 0
h3:
	lO = 1
	fK = fJ + lO
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(cy+fJ+lO))))
	if uint32((lP-48)&255) < 10 {
		fJ = fK
		goto h3
	}
	fL = lP
	bE = fK + cy
	lQ = base.B2i32(fK == 1)
	goto hW
hX:
	lR = base.B2i32(uint32(lL&255) <= 245)
	goto hY
hZ:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+1)))
	switch tb - 43 {
	case 0, 2:
		goto h4
	default:
		lS = bE + 1
	}
h5:
	lT = lS - 1
h6:
	fM = lT + 1
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if uint32((lU-48)&255) < 10 {
		lT = fM
		goto h6
	}
	lV = lU
	lW = fM
	goto h0
h4:
	lS = bE + 2
	goto h5
h7:
	lY = fN & 255
	if lY != 0 {
		goto h8
	}
	fP = 4
h9:
	if l2 == 0 {
		a2 = fP
		goto v
	}
	if lY != 0 {
		a2 = fP
		goto v
	}
	td = *(*int32)(unsafe.Add(a, _consts[45]))
	te = *(*int32)(unsafe.Add(a, _consts[46]))
	o = m.T0[te].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	tf = m.ExcPending
	if tf != 0 {
		goto a
	}
	if l0 == td {
		goto ia
	}
	if o == 0 {
		i = b
		goto f
	}
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = dd
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dd
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dd
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dd
	*(*int32)(unsafe.Add(a, uint32(o))) = 14
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = o + 8
	tj = Fn27986(m, d, 8771043, c+48)
	a = m.M
	tk = m.ExcPending
	if tk != 0 {
		goto a
	}
	if tj == 1 {
		goto ib
	}
	Fn13161(m, o)
	a = m.M
	tl = m.ExcPending
	if tl != 0 {
		goto a
	}
	g = b
	goto d
bJ:
	goto h7
h8:
	fP = 7
	goto h9
ia:
	if o == 0 {
		i = b
		goto f
	}
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = dc
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = dc
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(o))) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o + 8
	tg = Fn27986(m, d, 8773054, c+32)
	a = m.M
	th = m.ExcPending
	if th != 0 {
		goto a
	}
	if tg == 1 {
		goto ic
	}
	Fn13161(m, o)
	a = m.M
	ti = m.ExcPending
	if ti != 0 {
		goto a
	}
	g = b
	goto d
ic:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	h = b
	goto e
ib:
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	h = b
	goto e
c3:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if uint32((l8-58)&255) < 246 {
		S = aH
		goto r
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if uint32((l9-58)&255) < 246 {
		S = aH
		goto r
	}
	ma = l8*10 + l9
	if 551 < uint32(ma) {
		goto id
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	if tq != 58 {
		S = aH
		goto r
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	fQ = ma*120 + 2176 | tr&-8191
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(fQ)
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	if uint32((mb-58)&255) < 246 {
		S = aH
		goto r
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(R)+5)))
	if uint32((mc-58)&255) < 246 {
		S = aH
		goto r
	}
	md = mb*10 + mc
	if 587 < uint32(md) {
		goto ie
	}
	me = fQ + md<<1 - 1056
	if cz == 45 {
		goto ig
	}
	fR = me
ih:
	mf = fR&8190 | fQ&-8191
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(mf)
	if 1680 < uint32(base.I32_extend16_s(fR<<3)>>4+840) {
		S = 2
		goto r
	}
	ts = mf | 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(ts)
	fS = R + 6
	goto aE
c4:
	if cz != 0 {
		S = aH
		goto r
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	tn = tm & 57344
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(tn)
	fS = R
	goto aE
id:
	fT = 2
	goto aF
ie:
	fT = 2
	goto aF
ig:
	fR = 0 - me&8190
	goto ih
c6:
	fU = fU + 1
	goto c5
aC:
	mg = 255
	cA = p + base.B2i32(bF&mg == 45)
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if 9 < uint32((mh-48)&mg) {
		goto b
	}
	f = j + 8
	tw = *(*int32)(unsafe.Add(a, uint32(f)))
	fV = tw
	mi = mh
	fW = -1
ii:
	if 214748364 < fV {
		goto b
	}
	fX = fV * 10
	*(*int32)(unsafe.Add(a, uint32(f))) = fX
	mj = mi & 255
	if -2147483601-mj < fX {
		goto b
	}
	mk = 48
	cB = fX + mj - mk
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	cC = fW + 1
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(cA+fW+2))))
	if uint32((ml-mk)&255) < 10 {
		fV = cB
		mi = ml
		fW = cC
		goto ii
	}
	if uint32(cC) < 3 {
		goto b
	}
	if cC != 3 {
		goto ij
	}
ik:
	if bF&255 == 45 {
		goto il
	}
	mn = cB
im:
	if mn == 0 {
		goto b
	}
	mo = cA + cC
	cD = mo + 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cD
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	switch bG {
	case 0, 43, 45:
		goto ax
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		aJ = cD
		f5 = bG
		goto O
	case 9, 10, 13, 32:
		goto in
	default:
	}
	if bG == 90 {
		goto ax
	}
	aJ = cD
	f5 = bG
	goto O
ij:
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if tx == 48 {
		goto b
	}
	goto ik
il:
	mm = 0 - cB
	*(*int32)(unsafe.Add(a, uint32(f))) = mm
	mn = mm
	goto im
in:
	fY = mo + 2
	mp = bG
io:
	switch mp & 255 {
	case 0:
		goto aw
	default:
		goto b
	case 9, 10, 13, 32:
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint32(fY))))
	fY = fY + 1
	mp = ty
	goto io
cZ:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if uint32((ms-58)&255) < 246 {
		U = aI
		goto q
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(T)+2)))
	if uint32((mt-58)&255) < 246 {
		U = aI
		goto q
	}
	mu = ms*10 + mt
	if 551 < uint32(mu) {
		goto ip
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(T)+3)))
	if tD != 58 {
		U = aI
		goto q
	}
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	fZ = mu*120 + 2176 | tE&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(fZ)
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(T)+4)))
	if uint32((mv-58)&255) < 246 {
		U = aI
		goto q
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(T)+5)))
	if uint32((mw-58)&255) < 246 {
		U = aI
		goto q
	}
	mx = mv*10 + mw
	if 587 < uint32(mx) {
		goto iq
	}
	my = fZ + mx<<1 - 1056
	if cE == 45 {
		goto ir
	}
	f0 = my
is:
	mz = f0&8190 | fZ&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mz)
	if 1680 < uint32(base.I32_extend16_s(f0<<3)>>4+840) {
		U = 2
		goto q
	}
	tF = mz | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tF)
	f1 = T + 6
	goto ay
c0:
	if cE != 0 {
		U = aI
		goto q
	}
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tA = tz & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tA)
	f1 = T
	goto ay
ip:
	f2 = 2
	goto az
iq:
	f2 = 2
	goto az
ir:
	f0 = 0 - my&8190
	goto is
c2:
	f4 = f4 + 1
	goto c1
P:
	if gf&255 != 45 {
		goto b
	}
	gg = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ge + gg
	mO = c + 84
	gh = *(*int32)(unsafe.Add(a, uint32(mO)))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	if uint32((mP-58)&255) < 246 {
		cG = gg
		goto af
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+1)))
	if uint32((mQ-58)&255) < 246 {
		cG = gg
		goto af
	}
	mR = mP*10 + mQ
	if 30 < uint32(mR-529) {
		cG = 2
		goto af
	}
	tT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = tT&-497 + mR<<4 - 8448
	*(*int32)(unsafe.Add(a, uint32(mO))) = gh + 2
	cG = 0
af:
	if cG != 0 {
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(f)))
	if cH == 0 {
		goto b
	}
	mS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gi = mS & 15
	if 11 < uint32(gi-1) {
		goto b
	}
	tU = base.I32_rem_s(cH, int32(100))
	mT = int32(uint32(mS)>>4) & 31
	tV = base.I32_rem_s(cH, int32(400))
	if tV != 0 {
		goto it
	}
iu:
	tW = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[51])))
	if uint32(mT) <= uint32(tW) {
		goto bK
	}
	goto b
cV:
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(gc))))
	ge = gc
	gf = tS
	goto P
av:
	af = 9
	goto m
cS:
	f7 = aJ + 4
	mD = bH
iv:
	switch mD & 255 {
	case 0:
		goto av
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(f7))))
	f7 = f7 + 1
	mD = tJ
	goto iv
cT:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if uint32((mG-58)&255) < 246 {
		W = aK
		goto p
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(V)+2)))
	if uint32((mH-58)&255) < 246 {
		W = aK
		goto p
	}
	mI = mG*10 + mH
	if 551 < uint32(mI) {
		goto iw
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(V)+3)))
	if tO != 58 {
		W = aK
		goto p
	}
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	f8 = mI*120 + 2176 | tP&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(f8)
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(V)+4)))
	if uint32((mJ-58)&255) < 246 {
		W = aK
		goto p
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+5)))
	if uint32((mK-58)&255) < 246 {
		W = aK
		goto p
	}
	mL = mJ*10 + mK
	if 587 < uint32(mL) {
		goto ix
	}
	mM = f8 + mL<<1 - 1056
	if cF == 45 {
		goto iy
	}
	f9 = mM
iz:
	mN = f9&8190 | f8&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(mN)
	if 1680 < uint32(base.I32_extend16_s(f9<<3)>>4+840) {
		W = 2
		goto p
	}
	tQ = mN | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tQ)
	ga = V + 6
	goto at
cU:
	if cF != 0 {
		W = aK
		goto p
	}
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	tL = tK & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(tL)
	ga = V
	goto at
iw:
	gb = 2
	goto au
ix:
	gb = 2
	goto au
iy:
	f9 = 0 - mM&8190
	goto iz
cX:
	gd = gd + 1
	goto cW
bK:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	switch bI {
	case 0, 43, 45:
		goto iA
	case 1, 2, 3, 4, 5, 6, 7, 8, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 44:
		gs = cI
		gt = bI
		goto ag
	case 9, 10, 13, 32:
		goto iB
	default:
	}
	if bI != 90 {
		gs = cI
		gt = bI
		goto ag
	}
iA:
	mV = c + 84
	aL = 1
	X = *(*int32)(unsafe.Add(a, uint32(mV)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	switch cJ - 43 {
	case 0, 2:
		goto iC
	case 1:
		Y = aL
		goto t
	default:
	}
	if cJ != 90 {
		goto iD
	}
	t1 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	mW = 1
	t2 = t1&57344 | mW
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t2)
	gn = X + mW
bL:
	*(*int32)(unsafe.Add(a, uint32(mV))) = gn
	Y = 0
t:
	gp = Y
bM:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if gp != 0 {
		goto iE
	}
	gr = gq
iF:
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(gr))))
	switch t6 {
	case 0:
		goto bN
	default:
		goto b
	case 9, 10, 13, 32:
		goto iG
	}
iH:
	tX = *(*int32)(unsafe.Add(a, uint32(gi<<2)+uint32(_consts[52])))
	if uint32(tX) < uint32(mT) {
		goto b
	}
	goto bK
it:
	gj = 0
	if base.B2i32(cH&3 == gj)&base.B2i32(tU != gj) == gj {
		goto iH
	}
	goto iu
ag:
	if gt&255 != 84 {
		goto b
	}
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = gs + w
	m5 = c + 84
	x = *(*int32)(unsafe.Add(a, uint32(m5)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if uint32((m6-58)&255) < 246 {
		A = w
		goto k
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if uint32((m7-58)&255) < 246 {
		A = w
		goto k
	}
	t8 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if t8 != 58 {
		A = w
		goto k
	}
	m8 = m6*10 + m7
	if 552 < uint32(m8) {
		goto iI
	}
	m9 = m8 << 9 & 15872
	t9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gu = m9 | t9&-15873 ^ 8192
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = gu
	na = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if uint32((na-58)&255) < 246 {
		A = w
		goto k
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if uint32((nb-58)&255) < 246 {
		A = w
		goto k
	}
	nc = na*10 + nb
	if 587 < uint32(nc) {
		goto iJ
	}
	nd = nc<<14 - 8650752
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = nd | gu&-1032193
	ua = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if ua != 58 {
		A = w
		goto k
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(x)+6)))
	if uint32((ne-58)&255) < 246 {
		A = w
		goto k
	}
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(x)+7)))
	if uint32((nf-58)&255) < 246 {
		A = w
		goto k
	}
	g1 = base.F64_convert_i32_u(ne*10 + nf - 528)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = g1
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if ub != 46 {
		goto iK
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if 9 < uint32((ng-48)&255) {
		A = w
		goto k
	}
	nh = x + 9
	ni = ng
	of = g1
	og = float64(1)
iL:
	nj = 255
	nk = 48
	oh = base.F64_div(og, float64(10))
	g2 = base.F64_add(base.F64_mul(base.F64_convert_i32_u(ni&nj-nk), oh), of)
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = g2
	gv = nh + 1
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(gv))))
	if uint32((nl-nk)&nj) < 10 {
		nh = gv
		ni = nl
		of = g2
		og = oh
		goto iL
	}
	nm = gv
	dg = g2
iM:
	nn = 12288
	if gu&nn == nn {
		goto bO
	}
	if base.F64_ge(dg, float64(0)) == 0 {
		goto bO
	}
	if base.F64_lt(dg, float64(60)) != 0 {
		goto bP
	}
bO:
	if m9 != 4096 {
		goto iN
	}
	if nd&1032192 != 0 {
		goto iO
	}
	if base.F64_eq(dg, float64(0)) != 0 {
		goto bP
	}
	a3 = 2
F:
	if a3 != 0 {
		goto b
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	switch gx - 43 {
	case 0, 2:
		goto bQ
	case 1:
		gC = gw
		gD = w
		goto bR
	default:
	}
	if gx == 90 {
		goto bQ
	}
	if gx != 0 {
		gC = gw
		gD = w
		goto bR
	}
bQ:
	no = c + 84
	aM = 1
	Z = *(*int32)(unsafe.Add(a, uint32(no)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	switch cK - 43 {
	case 0, 2:
		goto iP
	case 1:
		aa = aM
		goto u
	default:
	}
	if cK != 90 {
		goto iQ
	}
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	np = 1
	ug = uf&57344 | np
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ug)
	gA = Z + np
bS:
	*(*int32)(unsafe.Add(a, uint32(no))) = gA
	aa = 0
u:
	gB = aa
bT:
	uk = *(*int32)(unsafe.Add(a, uint32(c)+84))
	gC = uk
	gD = base.B2i32(gB == 0)
bR:
	gE = gC
iR:
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	nz = ny - 9
	if 23 < uint32(nz) {
		goto bU
	}
	if int32(1)<<(uint(nz)%32)&8388627 == 0 {
		goto bU
	}
	gE = gE + 1
	goto iR
iE:
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(gq))))
	gs = gq
	gt = t7
	goto ag
bN:
	af = 10
	goto m
iB:
	gk = cI + 1
	mU = bI
iS:
	switch mU & 255 {
	case 0:
		goto bN
	default:
		goto b
	case 9, 10, 13, 32:
	}
	tY = int32(*(*uint8)(unsafe.Add(a, uint32(gk))))
	gk = gk + 1
	mU = tY
	goto iS
iC:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if uint32((mX-58)&255) < 246 {
		Y = aL
		goto t
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(X)+2)))
	if uint32((mY-58)&255) < 246 {
		Y = aL
		goto t
	}
	mZ = mX*10 + mY
	if 551 < uint32(mZ) {
		goto iT
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+3)))
	if t3 != 58 {
		Y = aL
		goto t
	}
	t4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	gl = mZ*120 + 2176 | t4&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gl)
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+4)))
	if uint32((m0-58)&255) < 246 {
		Y = aL
		goto t
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+5)))
	if uint32((m1-58)&255) < 246 {
		Y = aL
		goto t
	}
	m2 = m0*10 + m1
	if 587 < uint32(m2) {
		goto iU
	}
	m3 = gl + m2<<1 - 1056
	if cJ == 45 {
		goto iV
	}
	gm = m3
iW:
	m4 = gm&8190 | gl&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(m4)
	if 1680 < uint32(base.I32_extend16_s(gm<<3)>>4+840) {
		Y = 2
		goto t
	}
	t5 = m4 | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t5)
	gn = X + 6
	goto bL
iD:
	if cJ != 0 {
		Y = aL
		goto t
	}
	tZ = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	t0 = tZ & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(t0)
	gn = X
	goto bL
iT:
	gp = 2
	goto bM
iU:
	gp = 2
	goto bM
iV:
	gm = 0 - m3&8190
	goto iW
iG:
	gr = gr + 1
	goto iF
k:
	a3 = A
	goto F
iI:
	a3 = 2
	goto F
iJ:
	a3 = 2
	goto F
iK:
	nm = x + 8
	dg = g1
	goto iM
bP:
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if 1680 < uint32(base.I32_extend16_s(uc<<3)>>4+840) {
		A = 2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = nm
	A = 0
	goto k
iN:
	a3 = 2
	goto F
iO:
	a3 = 2
	goto F
iP:
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if uint32((nq-58)&255) < 246 {
		aa = aM
		goto u
	}
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+2)))
	if uint32((nr-58)&255) < 246 {
		aa = aM
		goto u
	}
	ns = nq*10 + nr
	if 551 < uint32(ns) {
		goto iX
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+3)))
	if uh != 58 {
		aa = aM
		goto u
	}
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	gy = ns*120 + 2176 | ui&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(gy)
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if uint32((nt-58)&255) < 246 {
		aa = aM
		goto u
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+5)))
	if uint32((nu-58)&255) < 246 {
		aa = aM
		goto u
	}
	nv = nt*10 + nu
	if 587 < uint32(nv) {
		goto iY
	}
	nw = gy + nv<<1 - 1056
	if cK == 45 {
		goto iZ
	}
	gz = nw
i0:
	nx = gz&8190 | gy&-8191
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(nx)
	if 1680 < uint32(base.I32_extend16_s(gz<<3)>>4+840) {
		aa = 2
		goto u
	}
	uj = nx | 1
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(uj)
	gA = Z + 6
	goto bS
iQ:
	if cK != 0 {
		aa = aM
		goto u
	}
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	ue = ud & 57344
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(ue)
	gA = Z
	goto bS
iX:
	gB = 2
	goto bT
iY:
	gB = 2
	goto bT
iZ:
	gz = 0 - nw&8190
	goto i0
i1:
	if ny|(gD^1) != 0 {
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	if cL == 0 {
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	gF = bJ & 15
	if 11 < uint32(gF-1) {
		goto b
	}
	ul = base.I32_rem_s(cL, int32(100))
	nA = int32(uint32(bJ)>>4) & 31
	um = base.I32_rem_s(cL, int32(400))
	if um != 0 {
		goto i2
	}
i3:
	un = *(*int32)(unsafe.Add(a, uint32(gF<<2)+uint32(_consts[51])))
	if uint32(nA) <= uint32(un) {
		goto bV
	}
	goto b
bU:
	goto i1
bV:
	nB = 12288
	if bJ&nB == nB {
		goto ah
	}
	nC = 983040
	if bJ&nC == nC {
		goto ah
	}
	oi = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ge(oi, float64(0)) == 0 {
		goto ah
	}
	if base.F64_lt(oi, float64(60)) != 0 {
		goto i4
	}
ah:
	if bJ&1048064 != 12288 {
		goto b
	}
	u9 = *(*float64)(unsafe.Add(a, uint32(j)+16))
	if base.F64_ne(u9, float64(0)) != 0 {
		goto b
	}
i4:
	up = int32(*(*uint16)(unsafe.Add(a, uint32(j)+24)))
	if uint32(base.I32_extend16_s(up<<3)>>4+840) < 1681 {
		af = 11
		goto m
	}
	goto b
i5:
	uo = *(*int32)(unsafe.Add(a, uint32(gF<<2)+uint32(_consts[52])))
	if uint32(uo) < uint32(nA) {
		goto b
	}
	goto bV
i2:
	gG = 0
	if base.B2i32(cL&3 == gG)&base.B2i32(ul != gG) == gG {
		goto i5
	}
	goto i3
as:
	af = 6
	goto m
cM:
	nO = gH
	gN = dr
i6:
	switch nO & 255 {
	case 0:
		goto as
	default:
		goto b
	case 9, 10, 13, 32:
		goto i7
	}
cN:
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if uint32((nG-58)&255) < 246 {
		ac = aN
		goto o
	}
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if uint32((nH-58)&255) < 246 {
		ac = aN
		goto o
	}
	nI = nG*10 + nH
	if 551 < uint32(nI) {
		goto i8
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+3)))
	if uv != 58 {
		ac = aN
		goto o
	}
	uw = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	gI = nI*120 + 2176 | uw&-8191
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(gI)
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if uint32((nJ-58)&255) < 246 {
		ac = aN
		goto o
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	if uint32((nK-58)&255) < 246 {
		ac = aN
		goto o
	}
	nL = nJ*10 + nK
	if 587 < uint32(nL) {
		goto i9
	}
	nM = gI + nL<<1 - 1056
	if cM == 45 {
		goto ja
	}
	gJ = nM
jb:
	nN = gJ&8190 | gI&-8191
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(nN)
	if 1680 < uint32(base.I32_extend16_s(gJ<<3)>>4+840) {
		ac = 2
		goto o
	}
	ux = nN | 1
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(ux)
	gK = ab + 6
	goto aq
cO:
	if cM != 0 {
		ac = aN
		goto o
	}
	ur = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	us = ur & 57344
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(us)
	gK = ab
	goto aq
i8:
	gL = 2
	goto ar
i9:
	gL = 2
	goto ar
ja:
	gJ = 0 - nM&8190
	goto jb
cQ:
	gM = gM + 1
	goto cP
i7:
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	nO = uA
	gN = gN + 1
	goto i6
cH:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+1)))
	if uint32((nR-58)&255) < 246 {
		ae = aO
		goto n
	}
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+2)))
	if uint32((nS-58)&255) < 246 {
		ae = aO
		goto n
	}
	nT = nR*10 + nS
	if 551 < uint32(nT) {
		goto jc
	}
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+3)))
	if uF != 58 {
		ae = aO
		goto n
	}
	uG = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+16)))
	gO = nT*120 + 2176 | uG&-8191
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(gO)
	nU = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+4)))
	if uint32((nU-58)&255) < 246 {
		ae = aO
		goto n
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+5)))
	if uint32((nV-58)&255) < 246 {
		ae = aO
		goto n
	}
	nW = nU*10 + nV
	if 587 < uint32(nW) {
		goto jd
	}
	nX = gO + nW<<1 - 1056
	if cN == 45 {
		goto je
	}
	gP = nX
jf:
	nY = gP&8190 | gO&-8191
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(nY)
	if 1680 < uint32(base.I32_extend16_s(gP<<3)>>4+840) {
		ae = 2
		goto n
	}
	uH = nY | 1
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(uH)
	gQ = ad + 6
	goto an
cI:
	if cN != 0 {
		ae = aO
		goto n
	}
	uB = int32(*(*uint16)(unsafe.Add(a, uint32(ax)+16)))
	uC = uB & 57344
	*(*uint16)(unsafe.Add(a, uint32(ax)+16)) = uint16(uC)
	gQ = ad
	goto an
jc:
	gR = 2
	goto ao
jd:
	gR = 2
	goto ao
je:
	gP = 0 - nX&8190
	goto jf
cK:
	gS = gS + 1
	goto cJ
cE:
	nZ = bN
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	e = 0
	goto c
cC:
	if l2 == 0 {
		h = b
		goto e
	}
	uP = *(*int32)(unsafe.Add(a, _consts[46]))
	B = m.T0[uP].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	uQ = m.ExcPending
	if uQ != 0 {
		goto a
	}
	if B == 0 {
		i = b
		goto f
	}
	de = 0
	*(*int64)(unsafe.Add(a, uint32(B))) = de
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = de
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(B))) = 3
	n1 = 1
	if uint32(a6) <= uint32(n1) {
		goto jg
	}
	cP = a6
jh:
	n2 = 1
	if uint32(aP) <= uint32(n2) {
		goto ji
	}
	cQ = aP
jj:
	n3 = cP + cQ + 3
	uR = *(*int32)(unsafe.Add(a, _consts[46]))
	gU = m.T0[uR].(func(*base.Module, int32) int32)(m, n3)
	a = m.M
	uS = m.ExcPending
	if uS != 0 {
		goto a
	}
	if gU != 0 {
		goto cw
	}
	Fn13161(m, B)
	a = m.M
	uT = m.ExcPending
	if uT != 0 {
		goto a
	}
	i = b
	goto f
cD:
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(gT))))
	gT = gT + 1
	n0 = uO
	goto cB
jg:
	cP = n1
	goto jh
ji:
	cQ = n2
	goto jj
cx:
	n5 = cO - aP
	goto cy
cz:
	n6 = H
	goto cA
}
func Fn13170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, s, e, E, c, t, u, v, F, b, f, d, l, G, g, n int32
	var w, x, o, y, z, h, A, H, B, i, p, I, J, K, j, C int32
	var L, D, k, N, O, q int32
	r = 0
	s = -1
	if l1 == r {
		q = s
		goto a
	}
	e = Fn12689(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if e == 0 {
		q = s
		goto a
	}
	if l2 != 0 {
		goto e
	}
f:
	c = e
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	u = t - 9
	if int32(1)<<(uint(u)%32)&8388627 != 0 {
		goto h
	}
	v = 0
i:
	if v != 0 {
		goto j
	}
	b = c
	f = t
	d = r
c:
	switch f & 255 {
	case 0:
		goto k
	default:
	case 9, 10, 13, 32:
		goto l
	}
	x = b
m:
	o = x + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch y {
	case 0, 9, 10, 13, 32:
		b = o
		f = y
		d = d + 1
		goto c
	default:
		x = o
		goto m
	}
a:
	return q
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto f
n:
	q = k
	goto a
h:
	v = base.B2i32(uint32(u) <= 23)
	goto i
j:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	c = c + 1
	goto g
k:
	z = 0
	if d == z {
		k = z
		goto d
	}
	h = e
o:
	A = h + 1
	if b == h {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		h = A
		goto o
	}
p:
	B = A - 1
	if b == B {
		k = d
		goto d
	}
	i = B
q:
	p = 0
	I = Fn13166(m, l0, i, p, l3, p, 1, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I != 0 {
		k = -1
		goto d
	}
	K = Fn28022(m, i)
	a = m.M
	j = K + i
r:
	C = j + 1
	if b == j {
		goto s
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		j = C
		goto r
	}
s:
	D = C - 1
	if D != b {
		i = D
		goto q
	}
	k = d
d:
	N = *(*int32)(unsafe.Add(a, _consts[44]))
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto n
l:
	l = b
t:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(G)
	g = l + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = n - 9
	if 23 < uint32(w) {
		b = g
		f = n
		goto c
	}
	if int32(1)<<(uint(w)%32)&8388627 != 0 {
		l = g
		goto t
	}
	b = g
	f = n
	goto c
}
func Fn13358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var sD, OF, bM, ch, OG, OH, bk, OI, kd, sE, sF, OJ, sG, sH, OK, OL int32
	var sI, sJ, e, aP, k, aQ, F, o, d, q, b, aR, c, r, g, s int32
	var f, t, j, ai, l, P, i, aj, n, ak, a4, aS, h, aT, E, aU int32
	var al, aV, O, aW, z, aX, am, aY, p, aZ, a5, a0, aH, a1, a6, a2 int32
	var OM, ON, OO, OP, ke, sK, sL, sM, OQ, kf, sN, sO, sP, OR, kg, kh int32
	var sQ, sR, sS, OS, ki, kj, kk, sT, sU, sV, OT, kl, sW, OU, fu, dq int32
	var bN, dr, OV, OW, km, OX, OY, sX, OZ, O0, sY, sZ, s0, s1, O1, O2 int32
	var O3, s2, kn, ko, s3, s4, O4, s5, s6, kp, s7, O5, hf, fv, bO, fw int32
	var O6, O7, s8, O8, s9, O9, Pa, kq, ta, Pb, Pc, tb, Pd, Pe, tc, td int32
	var ci, bP, kr, eg, te, tf, tg, Pf, ks, th, ti, tj, tk, Pg, kt, tl int32
	var tm, tn, to, Ph, ku, tp, tq, Pi, fx, eh, fy, tr, Pj, Pk, Pl, fz int32
	var ts, Pm, Pn, tt, Po, Pp, tu, Pq, Pr, tv, Ps, Pt, tw, tx, fA, ei int32
	var kv, hg, ty, tz, tA, Pu, kw, tB, tC, Pv, hh, fB, hi, kx, Pw, Px int32
	var Py, ky, tD, Pz, PA, tE, PB, PC, tF, hj, tG, kz, kA, kB, fC, ej int32
	var hk, tH, tI, tJ, PD, kC, tK, tL, PE, kD, kE, fD, kF, tM, tN, PF int32
	var PG, kG, tO, PH, PI, tP, PJ, PK, tQ, tR, tS, tT, tU, PL, kH, tV int32
	var tW, tX, tY, PM, kI, tZ, t0, PN, fE, ds, fF, t1, t2, t3, kJ, kK int32
	var kL, kM, PO, t4, kN, kO, kP, kQ, cO, ek, fG, fH, PP, t5, PQ, kR int32
	var fI, kS, kT, kU, t6, kV, t7, PR, kW, el, kX, t8, t9, ua, PS, kY int32
	var kZ, ub, uc, ud, PT, k0, k1, ue, uf, ug, PU, k2, uh, PV, dt, du int32
	var dv, fJ, ui, PW, hl, uj, uk, ul, um, hm, fK, hn, em, k3, k4, cj int32
	var PX, PY, un, uo, PZ, k5, ho, en, hp, up, uq, ur, us, ut, uu, uv int32
	var P0, uw, k6, ux, k7, uy, uz, uA, uB, k8, uC, k9, eo, fL, hq, hr int32
	var uD, P1, la, lb, lc, uE, uF, ld, P2, P3, uG, uH, uI, P4, uJ, uK int32
	var hs, le, uL, uM, uN, P5, lf, lg, uO, uP, uQ, P6, lh, li, uR, uS int32
	var uT, P7, lj, uU, P8, fM, ck, ep, eq, an, P9, Qa, lk, aI, ll, Qb int32
	var cl, ht, Qc, Qd, lm, uV, uW, uX, Qe, ln, Qf, lo, uY, uZ, Qg, Qh int32
	var lp, u0, u1, u2, Qi, Qj, u3, dw, er, es, lq, u4, u5, dx, u6, u7 int32
	var u8, u9, va, Qk, hu, fN, bc, Ql, fO, Qm, fP, Qn, fQ, fR, Qo, vb int32
	var Qp, hv, Qq, Qr, Qs, Qt, vc, Qu, hw, Qv, Qw, Qx, Qy, vd, Qz, hx int32
	var QA, QB, QC, QD, ve, QE, hy, QF, QG, QH, QI, vf, vg, vh, dy, vi int32
	var vj, vk, vl, vm, QJ, QK, QL, QM, QN, vn, ao, ap, aq, QO, vo, QP int32
	var vp, QQ, vq, QR, vr, QS, vs, QT, vt, QU, vu, QV, vv, QW, vw, QX int32
	var vx, QY, vy, QZ, vz, Q0, vA, Q1, vB, Q2, vC, Q3, vD, Q4, vE, Q5 int32
	var vF, Q6, vG, Q7, lr, hz, ls, bQ, vH, lt, Q8, cP, cm, Q9, bR, vI int32
	var Ra, Rb, vJ, Rc, Rd, vK, Re, Rf, vL, Rg, Rh, vM, Ri, Rj, vN, Rk int32
	var Rl, vO, vP, Rm, Rn, vQ, vR, lu, cQ, cR, hA, Ro, Rp, lv, Rq, vS int32
	var Rr, lw, Rs, Rt, lx, Ru, Rv, ly, Rw, Rx, lz, Ry, Rz, lA, RA, RB int32
	var cS, vT, et, eu, RC, lB, lC, vU, vV, vW, lD, vX, vY, vZ, v0, v1 int32
	var lE, a7, RD, v2, RE, v3, RF, v4, RG, v5, RH, v6, RI, v7, RJ, v8 int32
	var RK, v9, RL, wa, RM, wb, RN, wc, RO, wd, RP, we, RQ, wf, RR, wg int32
	var RS, lF, wh, wi, wj, hB, hC, wk, lG, ev, wl, wm, wn, wo, aJ, wp int32
	var wq, wr, RT, ws, RU, wt, RV, wu, RW, wv, RX, ww, RY, wx, RZ, wy int32
	var R0, wz, R1, wA, R2, wB, R3, wC, R4, wD, R5, wE, R6, wF, R7, wG int32
	var wH, R8, hD, lH, wI, wJ, hE, lI, fS, lJ, lK, wK, wL, wM, lL, wN int32
	var wO, wP, lM, wQ, wR, R9, lN, wS, wT, wU, wV, lO, lP, wW, ew, wX int32
	var wY, Sa, wZ, Sb, w0, Sc, w1, Sd, lQ, w2, w3, w4, fT, lR, w5, Se int32
	var w6, w7, lS, w8, w9, xa, lT, xb, xc, Sf, lU, xd, xe, xf, xg, lV int32
	var lW, xh, ex, xi, xj, Sg, xk, Sh, xl, Si, xm, Sj, lX, xn, xo, xp int32
	var lY, lZ, xq, Sk, Sl, xr, xs, xt, l2, l3, xu, l4, l5, Sm, xv, Sn int32
	var xw, So, xx, xy, xz, xA, xB, xC, xD, xE, dz, l6, l7, l8, l9, xF int32
	var xG, ma, xH, Sp, xI, Sq, mb, mc, ey, xJ, Sr, hF, hG, Ss, xK, St int32
	var Su, xL, md, ez, u, eA, xM, hH, Sv, cT, xN, Sw, Sx, Sy, xO, Sz int32
	var SA, xP, SB, xQ, SC, SD, SE, xR, SF, SG, me, mf, xS, SH, mg, xT int32
	var SI, SJ, xU, xV, xW, bl, SK, SL, SM, SN, SO, SP, SQ, SR, SS, ST int32
	var SU, SV, SW, SX, mh, mi, xX, xY, xZ, mj, aK, bm, mk, ml, mm, SY int32
	var x0, hI, x1, fU, mn, x2, cn, x3, a8, hJ, x4, x5, x6, x7, x8, x9 int32
	var ya, yb, yc, yd, ye, yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp int32
	var yq, yr, ys, yt, yu, yv, yw, yx, yy, yz, yA, yB, yC, yD, yE, yF int32
	var yG, yH, yI, SZ, hK, hL, yJ, mo, yK, yL, S0, yM, hM, yN, yO, S1 int32
	var S2, hN, yP, mp, yQ, yR, S3, bE, eB, hO, hP, hQ, hR, yS, yT, S4 int32
	var mq, yU, yV, yW, fV, yX, hS, mr, yY, ms, fW, dA, hT, yZ, hU, y0 int32
	var S5, S6, mt, mu, mv, mw, mx, fX, y1, y2, y3, eC, my, y4, S7, y5 int32
	var dB, hV, y6, S8, S9, co, mz, fY, y7, y8, mA, y9, mB, Ta, za, zb int32
	var zc, mC, zd, mD, ze, mE, zf, mF, mG, zg, Tb, mH, Tc, Td, Te, zh int32
	var af, Tf, zi, mI, mJ, mK, mL, mM, eD, cp, Tg, mN, zj, Th, zk, mO int32
	var fZ, hW, f0, eE, cq, zl, zm, hX, hY, zn, mP, zo, Ti, hZ, zp, zq int32
	var mQ, zr, cU, cV, cW, bL, bF, zs, mR, zt, zu, zv, h0, mS, mT, h1 int32
	var zw, zx, Tj, zy, zz, mU, mV, zA, mW, zB, zC, mX, Tk, zD, zE, Tl int32
	var zF, h2, mY, mZ, h3, zG, zH, Tm, zI, zJ, m0, zK, zL, zM, zN, m1 int32
	var zO, zP, h4, m2, m3, h5, zQ, zR, Tn, zS, zT, m4, zU, zV, zW, zX int32
	var zY, zZ, z0, z1, z2, z3, z4, m5, m6, m7, m8, eF, eG, m9, na, z5 int32
	var z6, z7, h6, eH, z8, z9, Aa, Ab, Ac, nb, nc, nd, ne, nf, ng, eI int32
	var eJ, eK, eL, To, Tp, Ad, eM, v, Ae, eN, Af, h7, Tq, cX, Ag, Tr int32
	var Ts, Tt, Ah, Tu, Tv, Ai, Tw, Aj, Tx, Ty, Tz, Ak, TA, TB, nh, Al int32
	var ni, Am, TC, nj, An, TD, TE, Ao, Ap, Aq, TF, bn, bo, TG, TH, TI int32
	var TJ, TK, TL, TM, TN, TO, TP, TQ, TR, TS, TT, nk, nl, Ar, As, At int32
	var nm, bd, aL, bp, nn, no, np, TU, Au, h8, Av, f1, nq, Aw, cr, Ax int32
	var a9, h9, Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL int32
	var AM, AN, AO, AP, AQ, AR, AS, AT, AU, AV, AW, AX, AY, AZ, ia, A0 int32
	var A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, TV, ib, ic, Bc, nr int32
	var Bd, Be, TW, Bf, id, Bg, Bh, TX, TY, ns, nt, Bi, nu, Bj, Bk, TZ int32
	var bG, eO, ie, ig, ih, ii, Bl, Bm, T0, nv, Bn, Bo, Bp, f2, Bq, ij int32
	var nw, Br, nx, f3, dC, ik, Bs, il, Bt, T1, T2, ny, nz, nA, nB, nC int32
	var f4, Bu, Bv, Bw, eP, nD, Bx, T3, By, dD, im, Bz, T4, T5, cs, nE int32
	var f5, BA, BB, nF, BC, nG, T6, BD, BE, BF, nH, BG, nI, BH, nJ, BI int32
	var nK, nL, BJ, T7, nM, T8, T9, Ua, BK, ag, Ub, Uc, Ud, f6, cY, BL int32
	var eQ, w, BM, eR, BN, in, Ue, cZ, BO, Uf, Ug, Uh, BP, Ui, Uj, BQ int32
	var Uk, BR, Ul, Um, Un, BS, Uo, Up, nN, BT, nO, BU, Uq, nP, BV, Ur int32
	var Us, BW, BX, BY, Ut, bq, br, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, UC int32
	var UD, UE, UF, UG, UH, nQ, nR, BZ, B0, B1, nS, be, aM, bs, nT, nU int32
	var nV, UI, B2, io, B3, f7, nW, B4, ct, B5, ba, ip, B6, B7, B8, B9 int32
	var Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn, Co, Cp int32
	var Cq, Cr, Cs, Ct, Cu, Cv, Cw, Cx, iq, Cy, Cz, CA, CB, CC, CD, CE int32
	var CF, CG, CH, CI, CJ, UJ, ir, is, CK, nX, CL, CM, UK, CN, it, CO int32
	var CP, UL, UM, nY, nZ, CQ, n0, CR, CS, UN, bH, eS, iu, iv, iw, ix int32
	var CT, CU, UO, n1, CV, CW, CX, f8, CY, iy, n2, CZ, n3, f9, dE, iz int32
	var C0, iA, C1, UP, UQ, n4, n5, n6, n7, n8, ga, C2, C3, C4, eT, n9 int32
	var C5, UR, C6, dF, iB, C7, US, UT, cu, oa, gb, C8, C9, ob, Da, oc int32
	var UU, Db, Dc, Dd, od, De, oe, Df, of, Dg, og, oh, Dh, UV, oi, UW int32
	var UX, UY, Di, ah, UZ, Dj, Dk, Dl, Dm, Dn, Q, cv, eU, R, gc, eV int32
	var c0, c1, cw, cx, bt, dG, cy, dH, dI, dJ, dK, dL, cz, dM, dN, dO int32
	var iC, gd, Do, bu, bz, c2, oj, iD, Dp, Dq, iE, Dr, Ds, U0, Dt, iF int32
	var U1, U2, Du, Dv, Dw, U3, U4, U5, ae, ge, eW, ok, U6, U7, c3, Dx int32
	var ol, Dy, Dz, gf, bS, cA, om, U8, iG, DA, gg, U9, DB, on, DC, DD int32
	var bI, gh, eX, oo, Va, Vb, op, dP, DE, iH, DF, DG, DH, oq, DI, or int32
	var os, iI, Vc, DJ, DK, iJ, DL, DM, DN, ot, Vd, DO, DP, DQ, DR, DS int32
	var DT, eY, ou, dQ, gi, Ve, DU, ov, Vf, ow, iK, cB, DV, dR, dS, dT int32
	var gj, DW, bA, Vg, ox, oy, oz, oA, DX, DY, DZ, D0, D1, D2, oB, oC int32
	var D3, Vh, oD, oE, D4, D5, D6, oF, D7, D8, bT, bU, Vi, D9, Vj, Ea int32
	var Vk, Eb, Vl, Ec, Vm, Ed, Vn, Ee, Vo, Ef, Vp, oG, Eg, Eh, Ei, iL int32
	var Ej, oH, oI, Ek, Vq, oJ, oK, El, Em, En, oL, Eo, Ep, bV, bW, Vr int32
	var Eq, Vs, Er, Vt, Es, Vu, Et, Vv, Eu, Vw, Ev, Vx, Ew, Vy, oM, Ex int32
	var Ey, iM, oN, Ez, oO, oP, Vz, oQ, EA, EB, EC, oR, ED, EE, EF, bX int32
	var bY, VA, EG, VB, EH, VC, EI, VD, EJ, VE, EK, VF, EL, VG, EM, VH int32
	var oS, EN, EO, oT, EP, EQ, oU, oV, ER, VI, oW, oX, ES, ET, EU, oY int32
	var EV, EW, bZ, b0, VJ, EX, VK, EY, VL, EZ, VM, E0, VN, E1, VO, E2 int32
	var VP, E3, VQ, oZ, E4, E5, gk, c4, c5, b1, o0, E6, VR, o1, E7, gl int32
	var gm, VS, o2, VT, E8, VU, E9, Fa, Fb, Fc, o3, o4, o5, bv, bw, Fd int32
	var VV, Fe, VW, o6, VX, Ff, VY, Fg, VZ, Fh, V0, Fi, V1, Fj, V2, Fk int32
	var V3, Fl, V4, Fm, V5, Fn, V6, o7, Fo, Fp, o8, dU, iN, iO, V7, Fq int32
	var iP, Fr, o9, pa, V8, Fs, V9, pb, Wa, Ft, gn, Fu, gp, Fv, Wb, Fw int32
	var Wc, Wd, b2, cC, cD, b3, iQ, pc, iR, pd, Fx, Fy, Fz, FA, FB, FC int32
	var FD, FE, FF, We, Wf, pe, FG, Wg, FH, FI, FJ, iS, iT, FK, pf, FL int32
	var Wh, iU, FM, FN, pg, FO, gq, eZ, dV, b4, ph, e0, FP, pi, FQ, FR int32
	var FS, FT, FU, FV, iV, iW, FW, pj, FX, Wi, iX, FY, FZ, pk, F0, F1 int32
	var F2, F3, F4, pl, F5, Wj, Wk, F6, F7, gr, F8, gs, F9, iY, Ga, iZ int32
	var i0, i1, Gb, Gc, Wl, Gd, pm, pn, e1, b5, gt, gu, dW, c6, po, pp int32
	var pq, pr, Ge, ps, Gf, Gg, Gh, Gi, Gj, pt, Gk, Gl, Gm, Wm, i2, i3 int32
	var Gn, pu, Wn, pv, Go, pw, Gp, Gq, Gr, px, Gs, Wo, Wp, Gt, Gu, Gv int32
	var Gw, Gx, Gy, Gz, e2, gv, gw, bf, i4, gx, e3, gy, gz, gA, gB, py int32
	var gC, pz, pA, pB, pC, pD, gD, pE, pF, pG, pH, GA, Wq, GB, GC, GD int32
	var i5, i6, GE, pI, GF, Wr, i7, GG, GH, pJ, GI, gE, e4, dX, b6, pK int32
	var e5, GJ, pL, Ws, GK, GL, GM, GN, GO, GP, i8, i9, pM, GQ, GR, Wt int32
	var ja, GS, GT, pN, GU, GV, GW, GX, GY, pO, GZ, Wu, Wv, Ww, pP, G1 int32
	var pQ, G2, pR, jb, G3, G4, G5, G6, Wx, G7, pS, pT, e6, c7, gF, gG int32
	var dY, c8, pU, pV, pW, pX, G8, pY, G9, Ha, Hb, Hc, Hd, pZ, He, Hf int32
	var Hg, jc, jd, Hh, p0, Wy, p1, Hi, p2, Hj, Hk, Hl, p3, Hm, Wz, WA int32
	var Hn, Ho, Hp, Hq, Hr, e7, gH, gI, aE, gJ, gK, gL, e8, gM, dZ, e9 int32
	var je, gN, jf, jg, jh, ji, jj, gO, jk, jl, jm, Hs, Ht, Hu, Hv, Hw int32
	var Hx, Hy, Hz, HA, HB, HC, HD, p4, HE, gP, WB, WC, WD, p5, WE, WF int32
	var HF, WG, p6, HG, p7, HH, HI, p8, HJ, p9, d0, HK, qa, HL, qb, WH int32
	var qc, HM, HN, HO, HP, HQ, qd, b7, HR, b8, WI, HS, WJ, HT, WK, HU int32
	var WL, HV, WM, HW, WN, HX, WO, HY, WP, qe, HZ, H0, qf, H1, WQ, H2 int32
	var qg, qh, qi, jn, qj, qk, ql, qm, qn, qo, qp, qq, qr, qs, qt, qu int32
	var qv, qw, qx, qy, qz, qA, WR, H3, H4, H5, H6, H7, H8, H9, WS, qB int32
	var qC, qD, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, qE, a3, qF, fa, jo int32
	var jp, bx, jq, Ij, qG, WT, jr, qH, WU, js, WV, WW, cE, jt, WX, WY int32
	var qI, Ik, Il, Im, WZ, qJ, W0, qK, In, Io, W1, W2, qL, Ip, Iq, Ir int32
	var W3, W4, Is, d1, fb, fc, qM, It, Iu, d2, Iv, Iw, Ix, Iy, Iz, W5 int32
	var ju, gQ, bg, W6, gR, W7, gS, W8, gT, gU, W9, IA, Xa, jv, Xb, Xc int32
	var Xd, Xe, IB, Xf, jw, Xg, Xh, Xi, Xj, IC, Xk, jx, Xl, Xm, Xn, Xo int32
	var ID, Xp, jy, Xq, Xr, Xs, Xt, IE, IF, IG, d3, IH, II, IJ, IK, IL int32
	var Xu, Xv, Xw, Xx, Xy, IM, ar, as, at, Xz, IN, XA, IO, XB, IP, XC int32
	var IQ, XD, IR, XE, IS, XF, IT, XG, IU, XH, IV, XI, IW, XJ, IX, XK int32
	var IY, XL, IZ, XM, I0, XN, I1, XO, I2, XP, I3, XQ, I4, XR, I5, XS int32
	var qN, jz, qO, b9, I6, qP, XT, c9, cF, XU, ca, I7, XV, XW, I8, XX int32
	var XY, I9, XZ, X0, Ja, X1, X2, Jb, X3, X4, Jc, X5, X6, Jd, Je, X7 int32
	var X8, Jf, Jg, qQ, da, db, jA, X9, Ya, qR, Yb, Jh, Yc, qS, Yd, Ye int32
	var qT, Yf, Yg, qU, Yh, Yi, qV, Yj, Yk, qW, Yl, Ym, dc, Ji, Yn, Jj int32
	var Jk, qX, qY, Jl, Jm, jB, aF, jC, d4, Yo, qZ, q0, q1, Jn, q2, Yp int32
	var bB, Jo, Yq, Yr, Ys, cG, jD, Yt, Yu, q3, Jp, Jq, Jr, Yv, q4, Yw int32
	var q5, Js, Jt, Yx, Yy, q6, Ju, Jv, Jw, Yz, YA, Jx, d5, fd, fe, q7 int32
	var Jy, Jz, d6, JA, JB, JC, JD, JE, YB, jE, gV, bh, YC, gW, YD, gX int32
	var YE, gY, gZ, YF, JF, YG, jF, YH, YI, YJ, YK, JG, YL, jG, YM, YN int32
	var YO, YP, JH, YQ, jH, YR, YS, YT, YU, JI, YV, jI, YW, YX, YY, YZ int32
	var JJ, JK, JL, d7, JM, JN, JO, JP, JQ, Y0, Y1, Y2, Y3, Y4, JR, au int32
	var av, aw, Y5, JS, Y6, JT, Y7, JU, Y8, JV, Y9, JW, Za, JX, Zb, JY int32
	var Zc, JZ, Zd, J0, Ze, J1, Zf, J2, Zg, J3, Zh, J4, Zi, J5, Zj, J6 int32
	var Zk, J7, Zl, J8, Zm, J9, Zn, Ka, Zo, q8, jJ, q9, cb, Kb, ra, Zp int32
	var dd, cH, Zq, cc, Kc, Zr, Zs, Kd, Zt, Zu, Ke, Zv, Zw, Kf, Zx, Zy int32
	var Kg, Zz, ZA, Kh, ZB, ZC, Ki, Kj, ZD, ZE, Kk, Kl, rb, de, df, jK int32
	var ZF, ZG, rc, ZH, Km, ZI, rd, ZJ, ZK, re, ZL, ZM, rf, ZN, ZO, rg int32
	var ZP, ZQ, rh, ZR, ZS, dg, Kn, Ko, ri, rj, jL, aG, jM, d8, ZT, rk int32
	var rl, rm, Kp, rn, ZU, bC, Kq, ZV, ZW, ZX, cI, jN, ZY, ZZ, ro, Kr int32
	var Ks, Kt, Z0, rp, Z1, rq, Ku, Kv, Z2, Z3, rr, Kw, Kx, Ky, Z4, Z5 int32
	var Kz, d9, ff, fg, rs, KA, KB, ea, KC, KD, KE, KF, KG, Z6, jO, g0 int32
	var bi, Z7, g1, Z8, g2, Z9, g3, g4, aaa, KH, aab, jP, aac, aad, aae, aaf int32
	var KI, aag, jQ, aah, aai, aaj, aak, KJ, aal, jR, aam, aan, aao, aap, KK, aaq int32
	var jS, aar, aas, aat, aau, KL, KM, KN, eb, KO, KP, KQ, KR, KS, aav, aaw int32
	var aax, aay, aaz, KT, ax, ay, az, aaA, KU, aaB, KV, aaC, KW, aaD, KX, aaE int32
	var KY, aaF, KZ, aaG, K0, aaH, K1, aaI, K2, aaJ, K3, aaK, K4, aaL, K5, aaM int32
	var K6, aaN, K7, aaO, K8, aaP, K9, aaQ, La, aaR, Lb, aaS, Lc, aaT, rt, jT int32
	var ru, cd, Ld, rv, aaU, dh, cJ, aaV, ce, Le, aaW, aaX, Lf, aaY, aaZ, Lg int32
	var aa0, aa1, Lh, aa2, aa3, Li, aa4, aa5, Lj, aa6, aa7, Lk, Ll, aa8, aa9, Lm int32
	var Ln, rw, di, dj, jU, aba, abb, rx, abc, Lo, abd, ry, abe, abf, rz, abg int32
	var abh, rA, abi, abj, rB, abk, abl, rC, abm, abn, dk, Lp, Lq, rD, rE, cK int32
	var dl, g5, fh, Lr, rF, Ls, Lt, Lu, abo, rG, Lv, abp, jV, rH, jW, jX int32
	var abq, abr, abs, Lw, Lx, Ly, Lz, LA, rI, LB, LC, LD, rJ, by, bD, fi int32
	var cL, ec, abt, rK, LE, LF, LG, abu, rL, rM, LH, LI, LJ, abv, rN, rO int32
	var LK, LL, LM, abw, rP, LN, abx, fj, g6, fk, fl, aby, abz, LO, rQ, rR int32
	var rS, rT, LP, LQ, LR, LS, LT, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, ad, x, G, C, K, y, L, N, D, H, A, B, I, J int32
	var abA, LU, abB, abC, abD, abE, g7, fm, abF, aA, abG, abH, abI, abJ, aN, rU int32
	var abK, cM, jY, abL, abM, rV, LV, LW, LX, abN, rW, abO, rX, LY, LZ, abP int32
	var abQ, rY, L0, L2, L3, abR, abS, L4, ed, fn, fo, rZ, L5, L6, ee, L7 int32
	var L8, Ma, Mb, Mc, abT, jZ, g8, bj, abU, g9, abV, ha, abW, hb, hc, abX int32
	var Md, abY, j0, abZ, ab0, ab1, ab2, Me, ab3, j1, ab4, ab5, ab6, ab7, Mf, ab8 int32
	var j2, ab9, aca, acb, acc, Mg, acd, j3, ace, acf, acg, ach, Mh, Mi, Mj, ef int32
	var Mk, Ml, Mm, Mn, Mo, aci, acj, ack, acl, acm, Mp, aB, aC, aD, acn, Mq int32
	var aco, Mr, acp, Ms, acq, Mt, acr, Mu, acs, Mv, act, Mw, acu, Mx, acv, My int32
	var acw, Mz, acx, MA, acy, MB, acz, MC, acA, MD, acB, ME, acC, MF, acD, MG int32
	var acE, MH, acF, MI, acG, r0, j4, r1, cf, MJ, r2, acH, dm, cN, acI, cg int32
	var MK, acJ, acK, ML, acL, acM, MM, acN, acO, MN, acP, acQ, MO, acR, acS, MP int32
	var acT, acU, MQ, MR, acV, acW, MS, MT, r3, dn, do, j5, acX, acY, r4, acZ int32
	var MU, ac0, r5, ac1, ac2, r6, ac3, ac4, r7, ac5, ac6, r8, ac7, ac8, r9, ac9 int32
	var ada, dp, MV, fp, fq, adb, sa, sb, MW, MX, MY, sc, MZ, M0, M1, M2 int32
	var M3, sd, bb, adc, M4, add, M5, ade, M6, adf, M7, adg, M8, adh, M9, adi int32
	var Na, adj, Nb, adk, Nc, adl, Nd, adm, Ne, adn, Nf, ado, Ng, adp, Nh, adq int32
	var Ni, adr, se, Nj, Nk, Nl, j6, j7, Nm, sf, fr, Nn, No, Np, Nq, aO int32
	var Nr, Ns, Nt, ads, Nu, adt, Nv, adu, Nw, adv, Nx, adw, Ny, adx, Nz, ady int32
	var NA, adz, NB, adA, NC, adB, ND, adC, NE, adD, NF, adE, NG, adF, NH, adG int32
	var NI, NJ, adH, j8, sg, NK, NL, j9, sh, hd, si, sj, NM, NN, NO, sk int32
	var NP, NQ, NR, sl, NS, NT, adI, sm, NU, NV, NW, NX, sn, so, NY, fs int32
	var NZ, N0, adJ, N1, adK, N2, adL, N3, adM, sp, N4, N5, N6, he, sq, N7 int32
	var adN, N8, N9, sr, Oa, Ob, Oc, ss, Od, Oe, adO, st, Of, Og, Oh, Oi int32
	var su, sv, Oj, ft, Ok, Ol, adP, Om, adQ, On, adR, Oo, adS, sw, Op, Oq int32
	var Or, sx, sy, Os, adT, adU, Ot, Ou, Ov, sz, sA, adV, adW, Ow, sB, Ox int32
	var Oy, Oz, OA, sC, OB, OC, OD, OE, bJ, bK int32
	var ka, kb, kc int64
	sD = 0
	OF = m.G0
	bM = OF - 16
	m.G0 = bM
	ch = -2
	if l0 == sD {
		bJ = ch
		bK = bM
		goto j
	}
	OG = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if OG == 0 {
		bJ = ch
		bK = bM
		goto j
	}
	OH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if OH == 0 {
		bJ = ch
		bK = bM
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bk == 0 {
		bJ = ch
		bK = bM
		goto j
	}
	OI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if OI != l0 {
		bJ = ch
		bK = bM
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if 31 < uint32(kd-16180) {
		bJ = ch
		bK = bM
		goto j
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if sE == 0 {
		bJ = ch
		bK = bM
		goto j
	}
	sF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if sF == 0 {
		goto bA
	}
bB:
	if kd == 16191 {
		goto bC
	}
	sH = kd
bD:
	OK = *(*int32)(unsafe.Add(a, uint32(bk)+64))
	OL = *(*int32)(unsafe.Add(a, uint32(bk)+60))
	sI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = l0
	aQ = l1
	o = sH
	q = OK
	aR = bk
	r = sF
	s = OL
	t = sI
	ai = sE
	P = sD
	aj = sJ
	ak = sJ
	aS = ch
	aT = bM
	aU = bk + 116
	aV = bk + 1332
	aW = bk + 756
	aX = bk + 112
	aY = bk + 88
	aZ = sI
	a0 = l1 - 5
	a1 = bk + 92
	a2 = bk + 114
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
a:
	switch F - 16180 {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	case 4:
		goto bI
	case 5:
		qE = d
		a3 = c
		qF = g
		fa = f
		goto U
	case 6:
		jB = d
		aF = c
		jC = g
		d4 = f
		goto V
	case 7:
		jL = d
		aG = c
		jM = g
		d8 = f
		goto W
	case 8:
		cK = d
		dl = c
		g5 = g
		fh = f
		goto X
	case 9:
		goto bJ
	case 10:
		kJ = d
		kK = c
		kL = g
		kM = f
		goto Y
	case 11:
		kN = d
		kO = c
		kP = g
		kQ = f
		goto Z
	case 12:
		cO = d
		ek = c
		fG = g
		fH = f
		goto aa
	case 13:
		goto bK
	case 14:
		uj = d
		uk = c
		ul = g
		um = f
		goto ab
	case 15:
		hm = d
		fK = c
		hn = g
		em = f
		goto ac
	case 16:
		goto bL
	case 17:
		goto bM
	case 18:
		goto bN
	case 19:
		Dj = d
		Dk = c
		Dl = g
		Dm = f
		Dn = l
		goto ad
	case 20:
		Q = e
		cv = k
		eU = d
		R = b
		gc = c
		eV = g
		c0 = f
		c1 = j
		cw = l
		cx = i
		bt = n
		dG = a4
		cy = h
		dH = E
		dI = al
		dJ = O
		dK = z
		dL = am
		cz = p
		dM = a5
		dN = aH
		dO = a6
		goto ae
	case 21:
		goto bO
	case 22:
		e2 = e
		gv = k
		gw = d
		bf = b
		i4 = c
		gx = g
		e3 = f
		gy = j
		gz = l
		gA = i
		gB = n
		py = a4
		gC = h
		pz = E
		pA = al
		pB = O
		pC = z
		pD = am
		gD = p
		pE = a5
		pF = aH
		pG = a6
		goto af
	case 23:
		goto bP
	case 24:
		e7 = e
		gH = k
		gI = d
		aE = b
		gJ = c
		gK = g
		gL = f
		e8 = j
		gM = l
		dZ = i
		e9 = n
		je = a4
		gN = h
		jf = E
		jg = al
		jh = O
		ji = z
		jj = am
		gO = p
		jk = a5
		jl = aH
		jm = a6
		goto ag
	case 25:
		goto bQ
	case 26:
		goto bR
	case 27:
		goto bS
	case 28:
		LP = d
		LQ = c
		LR = g
		LS = f
		LT = n
		goto ah
	case 29:
		x = e
		G = k
		C = -3
		K = d
		y = b
		L = c
		N = g
		D = f
		H = j
		A = i
		B = n
		I = h
		J = p
		goto b
	case 30:
		OE = h
		goto ai
	default:
		bJ = a4
		bK = h
	}
j:
	m.G0 = bK + 16
	return bJ
bA:
	OJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if OJ != 0 {
		bJ = ch
		bK = bM
		goto j
	}
	goto bB
bC:
	sG = 16192
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = sG
	sH = sG
	goto bD
ai:
	bJ = -4
	bK = OE
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+60)) = N
	abA = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if abA != 0 {
		goto aj
	}
	if A == B {
		g7 = D
		fm = A
		goto B
	}
	LU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 16208 < uint32(LU) {
		g7 = D
		fm = A
		goto B
	}
	if G != 4 {
		goto aj
	}
	if 16205 < uint32(LU) {
		g7 = D
		fm = A
		goto B
	}
aj:
	abB = Fn13359(m, x, H, B-A)
	a = m.M
	abC = m.ExcPending
	if abC != 0 {
		goto bT
	}
	if abB != 0 {
		goto bU
	}
	abD = *(*int32)(unsafe.Add(a, uint32(x)+16))
	abE = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g7 = abE
	fm = abD
B:
	abF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = abF + (J - g7)
	aA = B - fm
	abG = *(*int32)(unsafe.Add(a, uint32(x)+20))
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aA + abG
	abH = *(*int32)(unsafe.Add(a, uint32(y)+32))
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = abH + aA
	abI = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	if abI&4 == 0 {
		goto ak
	}
	if fm == B {
		goto ak
	}
	abJ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aN = abJ - aA
	rU = *(*int32)(unsafe.Add(a, uint32(y)+28))
	abK = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if abK != 0 {
		goto bV
	}
	fp = rU & 65535
	fq = int32(uint32(rU) >> 16)
	if aA == 1 {
		goto bW
	}
	if aN != 0 {
		goto bX
	}
	Ov = 1
bY:
	sz = Ov
al:
	sA = sz
bZ:
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = sA
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = sA
ak:
	adV = *(*int32)(unsafe.Add(a, uint32(y)+64))
	adW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if adW != 0 {
		goto b0
	}
	Ow = 0
b1:
	sB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if sB == 16191 {
		goto b2
	}
	Ox = 0
b3:
	Oy = 256
	if sB == 16194 {
		goto b4
	}
	Oz = 0
b5:
	if sB == 16199 {
		goto b6
	}
	OA = Oz
b7:
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = adV + Ow + Ox + OA
	if C != 0 {
		goto b8
	}
	sC = -5
b9:
	if fm == B {
		goto ca
	}
	OB = C
cb:
	if g7 == J {
		goto cc
	}
	OC = C
cd:
	if G == 4 {
		goto ce
	}
	OD = OC
cf:
	bJ = OD
	bK = I
	goto j
c:
	x = S
	G = T
	C = Z
	K = U
	y = V
	L = W
	N = X
	D = 0
	H = Y
	A = aa
	B = ab
	I = ac
	J = ad
	goto b
ah:
	x = e
	G = k
	C = 1
	K = LP
	y = b
	L = LQ
	N = LR
	D = LS
	H = j
	A = i
	B = LT
	I = h
	J = p
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16208
	LP = rQ
	LQ = rR
	LR = rS
	LS = rT
	LT = ec
	goto ah
cg:
	LO = 0
	rQ = LO
	rR = fj
	rS = LO
	rT = fl
	goto C
am:
	if rJ == 0 {
		rQ = by
		rR = bD
		rS = fi
		rT = cL
		goto C
	}
	abt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if abt == 0 {
		rQ = by
		rR = bD
		rS = fi
		rT = cL
		goto C
	}
	if 31 < uint32(by) {
		goto ch
	}
	if cL == 0 {
		S = e
		T = k
		U = by
		V = b
		W = bD
		X = fi
		Y = j
		Z = l
		aa = i
		ab = ec
		ac = h
		ad = p
		goto c
	}
	rK = by + 8
	LE = 1
	LF = bD + LE
	LG = cL - LE
	abu = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	rL = int32(int64(abu<<(uint(by)%32)) + int64(fi))
	if 23 < uint32(by) {
		goto ci
	}
	if LG == 0 {
		goto cj
	}
	rM = by + 16
	LH = 2
	LI = bD + LH
	LJ = cL - LH
	abv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	rN = int32(int64(abv<<(uint(rK)%32)) + int64(rL))
	if 15 < uint32(by) {
		goto ck
	}
	if LJ == 0 {
		goto cl
	}
	rO = by + 24
	LK = 3
	LL = bD + LK
	LM = cL - LK
	abw = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	rP = int32(int64(abw<<(uint(rM)%32)) + int64(rN))
	if 7 < uint32(by) {
		goto cm
	}
	if LM == 0 {
		goto cn
	}
	LN = 4
	abx = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+3)))
	fj = bD + LN
	g6 = by | 32
	fk = int32(int64(abx<<(uint(rO)%32)) + int64(rP))
	fl = cL - LN
t:
	if rJ&4 == 0 {
		goto an
	}
	aby = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if fk == aby {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8724579
	abz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = abz
	q = g6
	r = fj
	s = fk
	t = fl
	ak = ec
	F = o
	d = q
	c = r
	g = s
	f = t
	n = ak
	goto a
X:
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Lr&512 != 0 {
		goto co
	}
	Lx = cK
	Ly = dl
	Lz = g5
	LA = fh
cp:
	rI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if rI != 0 {
		goto cq
	}
cr:
	LC = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = LC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = LC
	LD = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = LD
	o = LD
	q = Lx
	r = Ly
	s = Lz
	t = LA
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
W:
	ZT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if ZT&16 != 0 {
		goto cs
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Lq == 0 {
		rD = aG
		rE = d8
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Lq)+36)) = 0
	rD = aG
	rE = d8
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16188
	cK = jL
	dl = rD
	g5 = jM
	fh = rE
	goto X
V:
	Yo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Yo&8 != 0 {
		goto ct
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Ko == 0 {
		ri = aF
		rj = d4
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Ko)+28)) = 0
	ri = aF
	rj = d4
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16187
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jL = jB
	aG = ri
	jM = jC
	d8 = rj
	goto W
U:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if jo&1024 == 0 {
		Jl = a3
		Jm = fa
		goto aq
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(jp) < uint32(fa) {
		goto cu
	}
	bx = fa
cv:
	if bx != 0 {
		goto cw
	}
	Jk = jp
	qX = a3
	qY = fa
cx:
	if Jk == 0 {
		Jl = qX
		Jm = qY
		goto aq
	}
	x = e
	G = k
	C = l
	K = qE
	y = b
	L = qX
	N = qF
	D = qY
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16185
	qE = If
	a3 = Ig
	qF = Ih
	fa = Ii
	goto U
as:
	Ie = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if Ie != 0 {
		goto cy
	}
cz:
	If = Ia
	Ig = Ib
	Ih = Ic
	Ii = Id
	goto ar
D:
	x = e
	G = k
	C = eD
	K = qD
	y = b
	L = qB
	N = qC
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8495768
	WS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = WS
	q = m5
	r = m6
	s = m7
	t = m8
	P = eD
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
at:
	S = Q
	T = cv
	U = eU + c0<<3
	V = R
	W = gc + c0
	X = H9
	Y = c1
	Z = cw
	aa = cx
	ab = bt
	ac = cy
	ad = cz
	goto c
au:
	S = Q
	T = cv
	U = e0 + dV<<3
	V = R
	W = gq + dV
	X = H8
	Y = c1
	Z = cw
	aa = cx
	ab = bt
	ac = cy
	ad = cz
	goto c
av:
	S = pm
	T = pn
	U = e1 + dW<<3
	V = b5
	W = gt + dW
	X = H7
	Y = po
	Z = pp
	aa = pq
	ab = pr
	ac = ps
	ad = pt
	goto c
aw:
	S = e2
	T = gv
	U = gw + e3<<3
	V = bf
	W = i4 + e3
	X = H6
	Y = gy
	Z = gz
	aa = gA
	ab = gB
	ac = gC
	ad = gD
	goto c
ax:
	S = e2
	T = gv
	U = e5 + dX<<3
	V = bf
	W = gE + dX
	X = H5
	Y = gy
	Z = gz
	aa = gA
	ab = gB
	ac = gC
	ad = gD
	goto c
ay:
	S = pS
	T = pT
	U = e6 + dY<<3
	V = c7
	W = gF + dY
	X = H4
	Y = pU
	Z = pV
	aa = pW
	ab = pX
	ac = pY
	ad = pZ
	goto c
az:
	S = e
	T = k
	U = fZ + eE<<3
	V = b
	W = hW + eE
	X = H3
	Y = j
	Z = eD
	aa = i
	ab = n
	ac = h
	ad = p
	goto c
E:
	WR = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	aP = qg
	aQ = qh
	o = WR
	q = qi
	aR = jn
	r = qj
	s = qk
	t = ql
	ai = qm
	P = qn
	aj = qo
	ak = qp
	aS = qq
	aT = qr
	aU = qs
	aV = qt
	aW = qu
	aX = qv
	aY = qw
	aZ = qx
	a0 = qy
	a1 = qz
	a2 = qA
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
cB:
	p4 = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	HE = e9 - dZ
	if uint32(HE) < uint32(p4) {
		goto cC
	}
	HI = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	p8 = e8 - p4
	HJ = HI
	p9 = HI
cD:
	if uint32(p9) < uint32(dZ) {
		goto cE
	}
	d0 = dZ
cF:
	*(*int32)(unsafe.Add(a, uint32(aE)+68)) = HJ - d0
	HK = d0 & 7
	if HK == 0 {
		goto cG
	}
	qa = p8
	HL = HK
	qb = e8
cH:
	WH = int32(*(*uint8)(unsafe.Add(a, uint32(qa))))
	*(*uint8)(unsafe.Add(a, uint32(qb))) = uint8(WH)
	qc = 1
	HM = qb + qc
	HN = qa + qc
	HO = HL - qc
	if HO != 0 {
		qa = HN
		HL = HO
		qb = HM
		goto cH
	}
	HP = HN
	HQ = d0 & -8
	qd = HM
cI:
	if 7 <= uint32(d0-1) {
		goto cJ
	}
	qf = qd
cK:
	H1 = dZ - d0
	WQ = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	if WQ != 0 {
		qg = e7
		qh = gH
		qi = gI
		jn = aE
		qj = gJ
		qk = gK
		ql = gL
		qm = qf
		qn = gM
		qo = H1
		qp = e9
		qq = je
		qr = gN
		qs = jf
		qt = jg
		qu = jh
		qv = ji
		qw = jj
		qx = gO
		qy = jk
		qz = jl
		qA = jm
		goto E
	}
	H2 = 16200
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = H2
	aP = e7
	aQ = gH
	o = H2
	q = gI
	aR = aE
	r = gJ
	s = gK
	t = gL
	ai = qf
	P = gM
	aj = H1
	ak = e9
	aS = je
	aT = gN
	aU = jf
	aV = jg
	aW = jh
	aX = ji
	aY = jj
	aZ = gO
	a0 = jk
	a1 = jl
	a2 = jm
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
aA:
	x = Hs
	G = Ht
	C = HA
	K = Hu
	y = Hv
	L = Hw
	N = Hx
	D = Hy
	H = Hz
	A = 0
	B = HB
	I = HC
	J = HD
	goto b
ag:
	if dZ != 0 {
		goto cB
	}
	Hs = e7
	Ht = gH
	Hu = gI
	Hv = aE
	Hw = gJ
	Hx = gK
	Hy = gL
	Hz = e8
	HA = gM
	HB = e9
	HC = gN
	HD = gO
	goto aA
aB:
	if c8 != 0 {
		goto cL
	}
	Ho = e6
	Hp = gF
	Hq = gG
	Hr = dY
cM:
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = 16204
	e7 = pS
	gH = pT
	gI = Ho
	aE = c7
	gJ = Hp
	gK = Hq
	gL = Hr
	e8 = pU
	gM = pV
	dZ = pW
	e9 = pX
	je = G8
	gN = pY
	jf = G9
	jg = Ha
	jh = Hb
	ji = Hc
	jj = Hd
	gO = pZ
	jk = He
	jl = Hf
	jm = Hg
	goto ag
af:
	pH = *(*int32)(unsafe.Add(a, uint32(bf)+84))
	GA = -1
	Wq = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	GB = int32(int64(GA<<(uint(Wq)%32)) ^ int64(GA))
	GC = pH + gx&GB<<2
	GD = int32(*(*uint8)(unsafe.Add(a, uint32(GC)+1)))
	if uint32(GD) <= uint32(gw) {
		goto cN
	}
	if e3 == 0 {
		H6 = gx
		goto aw
	}
	i5 = gw
	i6 = i4
	GE = gx
	pI = 1 - e3
cO:
	GF = i5 + 8
	Wr = int32(*(*uint8)(unsafe.Add(a, uint32(i6))))
	i7 = int32(int64(Wr<<(uint(i5)%32)) + int64(GE))
	GG = pH + i7&GB<<2
	GH = int32(*(*uint8)(unsafe.Add(a, uint32(GG)+1)))
	if uint32(GF) < uint32(GH) {
		goto cP
	}
	gE = i6 + 1
	e4 = i7
	dX = 0 - pI
	b6 = GH
	pK = GG
	e5 = GF
cQ:
	GJ = int32(*(*uint16)(unsafe.Add(a, uint32(pK)+2)))
	pL = int32(*(*uint8)(unsafe.Add(a, uint32(pK))))
	if 16 <= uint32(pL) {
		goto cR
	}
	GK = 2
	GL = pH + GJ<<(uint(GK)%32)
	GM = -1
	GN = int32(int64(GM<<(uint(pL+b6)%32)) ^ int64(GM))
	GO = GL + int32(uint32(e4&GN)>>(uint(b6)%32))<<(uint(GK)%32)
	GP = int32(*(*uint8)(unsafe.Add(a, uint32(GO)+1)))
	if uint32(b6+GP) <= uint32(e5) {
		goto cS
	}
	if dX == 0 {
		H5 = e4
		goto ax
	}
	i8 = e5
	i9 = gE
	pM = 1 - dX
	GQ = e4
cT:
	GR = i8 + 8
	Wt = int32(*(*uint8)(unsafe.Add(a, uint32(i9))))
	ja = int32(int64(Wt<<(uint(i8)%32)) + int64(GQ))
	GS = GL + int32(uint32(ja&GN)>>(uint(b6)%32))<<2
	GT = int32(*(*uint8)(unsafe.Add(a, uint32(GS)+1)))
	if uint32(GR) < uint32(b6+GT) {
		goto cU
	}
	GV = i9 + 1
	GW = ja
	GX = 0 - pM
	GY = GT
	pO = GS
	GZ = GR
cV:
	Wu = int32(*(*uint8)(unsafe.Add(a, uint32(pO))))
	Wv = int32(*(*uint16)(unsafe.Add(a, uint32(pO)+2)))
	Ww = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	pP = Wu
	G1 = Wv
	pQ = GV
	G2 = int32(uint32(GW) >> (uint(b6) % 32))
	pR = GX
	jb = GY
	G3 = GZ - b6
	G4 = Ww + b6
cW:
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57]))) = G4 + jb
	G5 = G3 - jb
	G6 = int32(uint32(G2) >> (uint(jb) % 32))
	if pP&64 != 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 16203
	G7 = pP & 15
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = G7
	*(*int32)(unsafe.Add(a, uint32(bf)+72)) = G1 & 65535
	pS = e2
	pT = gv
	e6 = G5
	c7 = bf
	gF = pQ
	gG = G6
	dY = pR
	c8 = G7
	pU = gy
	pV = gz
	pW = gA
	pX = gB
	G8 = py
	pY = gC
	G9 = pz
	Ha = pA
	Hb = pB
	Hc = pC
	Hd = pD
	pZ = gD
	He = pE
	Hf = pF
	Hg = pG
	goto aB
aC:
	if c6 == 0 {
		goto cY
	}
	if uint32(e1) < uint32(c6) {
		goto cZ
	}
	Gq = e1
	Gr = gt
	px = gu
	Gs = dW
c0:
	Wo = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57]))) = Wo + c6
	Wp = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	Gt = -1
	Gu = Wp + px&int32(int64(Gt<<(uint(c6)%32))^int64(Gt))
	*(*int32)(unsafe.Add(a, uint32(b5)+68)) = Gu
	Gv = Gu
	Gw = Gq - c6
	Gx = Gr
	Gy = int32(uint32(px) >> (uint(c6) % 32))
	Gz = Gs
c1:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 16202
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58]))) = Gv
	e2 = pm
	gv = pn
	gw = Gw
	bf = b5
	i4 = Gx
	gx = Gy
	e3 = Gz
	gy = po
	gz = pp
	gA = pq
	gB = pr
	py = Ge
	gC = ps
	pz = Gf
	pA = Gg
	pB = Gh
	pC = Gi
	pD = Gj
	gD = pt
	pE = Gk
	pF = Gl
	pG = Gm
	goto af
ae:
	if uint32(c0) < 6 {
		goto aD
	}
	if uint32(cx) < 258 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cx
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c0
	*(*int32)(unsafe.Add(a, uint32(Q))) = gc
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = eU
	*(*int32)(unsafe.Add(a, uint32(R)+60)) = eV
	iC = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Do = bt - iC - gd
	bu = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(bu)+52))
	c2 = *(*int32)(unsafe.Add(a, uint32(bu)+56))
	oj = *(*int32)(unsafe.Add(a, uint32(bu)+44))
	iD = c2 + oj
	Dp = c2 + bz
	Dq = bz & 7
	iE = gd + iC
	Dr = iE - 257
	Ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	U0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	Dt = Ds + U0 - 5
	iF = -1
	U1 = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	U2 = *(*int32)(unsafe.Add(a, uint32(bu)+88))
	Du = bz + bt
	Dv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	Dw = *(*int32)(unsafe.Add(a, uint32(bu)+80))
	U3 = *(*int32)(unsafe.Add(a, uint32(bu)+64))
	U4 = *(*int32)(unsafe.Add(a, uint32(bu)+60))
	U5 = *(*int32)(unsafe.Add(a, uint32(bu)+48))
	ae = gd
	ge = Ds
	eW = U3
	ok = U4
c2:
	if uint32(eW) <= 14 {
		goto c3
	}
	c3 = ge
	Dx = eW
	ol = ok
c4:
	Dy = Dw + ol&int32(int64(iF<<(uint(U2)%32))^int64(iF))<<2
	Dz = int32(*(*uint8)(unsafe.Add(a, uint32(Dy)+1)))
	gf = Dy
	bS = Dx - Dz
	cA = int32(uint32(ol) >> (uint(Dz) % 32))
c5:
	om = int32(*(*uint8)(unsafe.Add(a, uint32(gf))))
	if om == 0 {
		goto c6
	}
	iG = om & 255
	if om&16 != 0 {
		goto c7
	}
	if iG&64 == 0 {
		goto c8
	}
	if iG&32 != 0 {
		DX = c3
		DY = bS
		DZ = cA
		D0 = 16191
		goto c9
	}
	ox = c3
	oy = bS
	oz = cA
	oA = 8867056
aE:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = oA
	DX = ox
	DY = oy
	DZ = oz
	D0 = 16209
c9:
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = D0
	iQ = ae
	pc = DX
	iR = DY
	pd = DZ
aF:
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = iQ
	Fx = iR & 7
	*(*int32)(unsafe.Add(a, uint32(bu)+64)) = Fx
	Fy = pc - int32(uint32(iR)>>3)
	*(*int32)(unsafe.Add(a, uint32(Q))) = Fy
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = Dr - iQ + 257
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = Dt - Fy + 5
	Fz = -1
	*(*int32)(unsafe.Add(a, uint32(bu)+60)) = pd & int32(int64(Fz<<(uint(Fx)%32))^int64(Fz))
	FA = *(*int32)(unsafe.Add(a, uint32(R)+64))
	FB = *(*int32)(unsafe.Add(a, uint32(R)+60))
	FC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	FD = *(*int32)(unsafe.Add(a, uint32(Q)))
	FE = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	FF = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	We = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if We != 16191 {
		qg = Q
		qh = cv
		qi = FA
		jn = R
		qj = FD
		qk = FB
		ql = FC
		qm = FF
		qn = cw
		qo = FE
		qp = bt
		qq = dG
		qr = cy
		qs = dH
		qt = dI
		qu = dJ
		qv = dK
		qw = dL
		qx = cz
		qy = dM
		qz = dN
		qA = dO
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))) = -1
	Wf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aP = Q
	aQ = cv
	o = Wf
	q = FA
	aR = R
	r = FD
	s = FB
	t = FC
	ai = FF
	P = cw
	aj = FE
	ak = bt
	aS = dG
	aT = cy
	aU = dH
	aV = dI
	aW = dJ
	aX = dK
	aY = dL
	aZ = cz
	a0 = dM
	a1 = dN
	a2 = dO
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16200
	Q = e
	cv = k
	eU = Dj
	R = b
	gc = Dk
	eV = Dl
	c0 = Dm
	c1 = j
	cw = Dn
	cx = i
	bt = n
	dG = a4
	cy = h
	dH = E
	dI = al
	dJ = O
	dK = z
	dL = am
	cz = p
	dM = a5
	dN = aH
	dO = a6
	goto ae
aG:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Tg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	mN = cp + Tg
	if uint32(mM) < uint32(mN) {
		goto da
	}
	eI = mI
	eJ = mJ
	eK = mK
	eL = mL
db:
	To = int32(*(*uint16)(unsafe.Add(a, uint32(b)+628)))
	if To == 0 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	Ad = 0
	eM = m.G0
	v = eM + -64
	kb = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = kb
	*(*int64)(unsafe.Add(a, uint32(v)+40)) = kb
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = kb
	*(*int64)(unsafe.Add(a, uint32(v)+56)) = kb
	if cp != 0 {
		goto dd
	}
	TF = *(*int32)(unsafe.Add(a, uint32(am)))
	bn = TF
de:
	bo = 0
	TG = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	if TG != 0 {
		goto df
	}
	TH = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	if TH != 0 {
		goto dg
	}
	TI = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	if TI != 0 {
		goto dh
	}
	TJ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	if TJ != 0 {
		goto di
	}
	TK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	if TK != 0 {
		goto dj
	}
	TL = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	if TL != 0 {
		goto dk
	}
	TM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	if TM != 0 {
		goto dl
	}
	TN = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	if TN != 0 {
		goto dm
	}
	TO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	if TO != 0 {
		goto dn
	}
	TP = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	if TP != 0 {
		goto do
	}
	TQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	if TQ != 0 {
		goto dp
	}
	TR = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	if TR != 0 {
		goto dq
	}
	TS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	if TS != 0 {
		goto dr
	}
	TT = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if TT != 0 {
		goto ds
	}
	nl = *(*int32)(unsafe.Add(a, uint32(z)))
	Ar = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = nl + Ar
	As = 320
	*(*uint16)(unsafe.Add(a, uint32(nl))) = uint16(As)
	At = 0
	*(*uint16)(unsafe.Add(a, uint32(nl)+2)) = uint16(At)
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = nm + Ar
	*(*uint16)(unsafe.Add(a, uint32(nm)+2)) = uint16(At)
	*(*uint16)(unsafe.Add(a, uint32(nm))) = uint16(As)
	BK = 1
dt:
	*(*int32)(unsafe.Add(a, uint32(am))) = BK
	ag = 0
e:
	if ag != 0 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 6
	Uc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Uc
	Ud = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f6 = E + Ud<<1
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	BL = 0
	eQ = m.G0
	w = eQ + -64
	kc = 0
	*(*int64)(unsafe.Add(a, uint32(w)+32)) = kc
	*(*int64)(unsafe.Add(a, uint32(w)+40)) = kc
	*(*int64)(unsafe.Add(a, uint32(w)+48)) = kc
	*(*int64)(unsafe.Add(a, uint32(w)+56)) = kc
	if cY != 0 {
		goto dv
	}
	Ut = *(*int32)(unsafe.Add(a, uint32(aH)))
	bq = Ut
dw:
	br = 0
	Uu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	if Uu != 0 {
		goto dx
	}
	Uv = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	if Uv != 0 {
		goto dy
	}
	Uw = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	if Uw != 0 {
		goto dz
	}
	Ux = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	if Ux != 0 {
		goto dA
	}
	Uy = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	if Uy != 0 {
		goto dB
	}
	Uz = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	if Uz != 0 {
		goto dC
	}
	UA = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	if UA != 0 {
		goto dD
	}
	UB = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	if UB != 0 {
		goto dE
	}
	UC = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	if UC != 0 {
		goto dF
	}
	UD = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	if UD != 0 {
		goto dG
	}
	UE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	if UE != 0 {
		goto dH
	}
	UF = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	if UF != 0 {
		goto dI
	}
	UG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	if UG != 0 {
		goto dJ
	}
	UH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if UH != 0 {
		goto dK
	}
	nR = *(*int32)(unsafe.Add(a, uint32(z)))
	BZ = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = nR + BZ
	B0 = 320
	*(*uint16)(unsafe.Add(a, uint32(nR))) = uint16(B0)
	B1 = 0
	*(*uint16)(unsafe.Add(a, uint32(nR)+2)) = uint16(B1)
	nS = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = nS + BZ
	*(*uint16)(unsafe.Add(a, uint32(nS)+2)) = uint16(B1)
	*(*uint16)(unsafe.Add(a, uint32(nS))) = uint16(B0)
	Di = 1
dL:
	*(*int32)(unsafe.Add(a, uint32(aH))) = Di
	ah = 0
f:
	if ah != 0 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		Dj = eI
		Dk = eJ
		Dl = eK
		Dm = eL
		Dn = 0
		goto ad
	}
	x = e
	G = k
	C = 0
	K = eI
	y = b
	L = eJ
	N = eK
	D = eL
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
aH:
	if uint32(dz) <= 18 {
		goto dN
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	md = 0
	ez = m.G0
	u = ez + -64
	ka = 0
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = ka
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = ka
	*(*int64)(unsafe.Add(a, uint32(u)+48)) = ka
	*(*int64)(unsafe.Add(a, uint32(u)+56)) = ka
	eA = E
	xM = md
dP:
	hH = ez + -32
	Sv = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	cT = 1
	xN = hH + Sv<<(uint(cT)%32)
	Sw = int32(*(*uint16)(unsafe.Add(a, uint32(xN))))
	Sx = Sw + cT
	*(*uint16)(unsafe.Add(a, uint32(xN))) = uint16(Sx)
	Sy = int32(*(*uint16)(unsafe.Add(a, uint32(eA+2))))
	xO = hH + Sy<<(uint(cT)%32)
	Sz = int32(*(*uint16)(unsafe.Add(a, uint32(xO))))
	SA = Sz + cT
	*(*uint16)(unsafe.Add(a, uint32(xO))) = uint16(SA)
	xP = 4
	SB = int32(*(*uint16)(unsafe.Add(a, uint32(eA+xP))))
	xQ = hH + SB<<(uint(cT)%32)
	SC = int32(*(*uint16)(unsafe.Add(a, uint32(xQ))))
	SD = SC + cT
	*(*uint16)(unsafe.Add(a, uint32(xQ))) = uint16(SD)
	SE = int32(*(*uint16)(unsafe.Add(a, uint32(eA+6))))
	xR = hH + SE<<(uint(cT)%32)
	SF = int32(*(*uint16)(unsafe.Add(a, uint32(xR))))
	SG = SF + cT
	*(*uint16)(unsafe.Add(a, uint32(xR))) = uint16(SG)
	me = xM + xP
	if 16 != me {
		eA = eA + 8
		xM = me
		goto dP
	}
	mf = E + me<<1
	xS = 3
dQ:
	SH = int32(*(*uint16)(unsafe.Add(a, uint32(mf))))
	mg = 1
	xT = ez + -32 + SH<<(uint(mg)%32)
	SI = int32(*(*uint16)(unsafe.Add(a, uint32(xT))))
	SJ = SI + mg
	*(*uint16)(unsafe.Add(a, uint32(xT))) = uint16(SJ)
	xU = xS - mg
	if xU != 0 {
		mf = mf + 2
		xS = xU
		goto dQ
	}
	xV = *(*int32)(unsafe.Add(a, uint32(am)))
	xW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+62)))
	if xW == 0 {
		goto dR
	}
	aK = 15
	bm = xW
i:
	if uint32(xV) < uint32(aK) {
		goto dS
	}
	mk = aK
dT:
	ml = ez + -32 | 2
	mm = 1
dU:
	SY = int32(*(*uint16)(unsafe.Add(a, uint32(ml))))
	if SY != 0 {
		hI = mm
		goto dV
	}
	x0 = mm + 1
	if aK != x0 {
		ml = ml + 2
		mm = x0
		goto dU
	}
	hI = aK
dV:
	if uint32(hI) < uint32(mk) {
		goto dW
	}
	x1 = hI
dX:
	fU = aK
	mn = bm
	x2 = hI
	cn = x1
	x3 = 1
dY:
	a8 = -1
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if 2 < uint32(hJ) {
		af = a8
		goto d
	}
	x4 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	x5 = (4-hJ<<1)&65534 - x4
	if x5 < 0 {
		af = a8
		goto d
	}
	x6 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	x7 = x5<<1 - x6
	if x7 < 0 {
		af = a8
		goto d
	}
	x8 = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	x9 = x7<<1 - x8
	if x9 < 0 {
		af = a8
		goto d
	}
	ya = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	yb = x9<<1 - ya
	if yb < 0 {
		af = a8
		goto d
	}
	yc = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	yd = yb<<1 - yc
	if yd < 0 {
		af = a8
		goto d
	}
	ye = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	yf = yd<<1 - ye
	if yf < 0 {
		af = a8
		goto d
	}
	yg = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	yh = yf<<1 - yg
	if yh < 0 {
		af = a8
		goto d
	}
	yi = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	yj = yh<<1 - yi
	if yj < 0 {
		af = a8
		goto d
	}
	yk = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	yl = yj<<1 - yk
	if yl < 0 {
		af = a8
		goto d
	}
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	yn = yl<<1 - ym
	if yn < 0 {
		af = a8
		goto d
	}
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	yp = yn<<1 - yo
	if yp < 0 {
		af = a8
		goto d
	}
	yq = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	yr = yp<<1 - yq
	if yr < 0 {
		af = a8
		goto d
	}
	ys = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	yt = yr<<1 - ys
	if yt < 0 {
		af = a8
		goto d
	}
	yu = yt << 1
	if uint32(yu) < uint32(mn) {
		af = a8
		goto d
	}
	if 1|x3 != 0 {
		goto dZ
	}
	yv = 0
d0:
	if yv != 0 {
		af = a8
		goto d
	}
	yw = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(yw)
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(hJ)
	yx = hJ + x4
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(yx)
	yy = yx + x6
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(yy)
	yz = yy + x8
	*(*uint16)(unsafe.Add(a, uint32(u)+10)) = uint16(yz)
	yA = yz + ya
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(yA)
	yB = yA + yc
	*(*uint16)(unsafe.Add(a, uint32(u)+14)) = uint16(yB)
	yC = yB + ye
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(yC)
	yD = yC + yg
	*(*uint16)(unsafe.Add(a, uint32(u)+18)) = uint16(yD)
	yE = yD + yi
	*(*uint16)(unsafe.Add(a, uint32(u)+20)) = uint16(yE)
	yF = yE + yk
	*(*uint16)(unsafe.Add(a, uint32(u)+22)) = uint16(yF)
	yG = yF + ym
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(yG)
	yH = yG + yo
	*(*uint16)(unsafe.Add(a, uint32(u)+26)) = uint16(yH)
	yI = yH + yq
	*(*uint16)(unsafe.Add(a, uint32(u)+28)) = uint16(yI)
	SZ = yI + ys
	*(*uint16)(unsafe.Add(a, uint32(u)+30)) = uint16(SZ)
	hK = E
	hL = yw
d1:
	yJ = int32(*(*uint16)(unsafe.Add(a, uint32(hK))))
	if yJ != 0 {
		goto d2
	}
d3:
	yM = int32(*(*uint16)(unsafe.Add(a, uint32(hK+2))))
	if yM != 0 {
		goto d4
	}
d5:
	hN = hL + 2
	if 18 != hN {
		hK = hK + 4
		hL = hN
		goto d1
	}
	yP = int32(*(*uint16)(unsafe.Add(a, uint32(E+hN<<1))))
	if yP == 0 {
		goto d6
	}
	mp = 1
	yQ = u + yP<<(uint(mp)%32)
	yR = int32(*(*uint16)(unsafe.Add(a, uint32(yQ))))
	S3 = yR + mp
	*(*uint16)(unsafe.Add(a, uint32(yQ))) = uint16(S3)
	*(*uint16)(unsafe.Add(a, uint32(O+yR<<(uint(mp)%32)))) = uint16(hN)
d6:
	bE = 0
	switch md {
	case 0:
		goto d7
	case 1:
		goto d8
	case 2:
		goto d9
	default:
		eB = bE
		hO = bE
		hP = bE
		hQ = bE
		hR = bE
	}
F:
	yS = 1
	yT = yS << (uint(cn) % 32)
	S4 = *(*int32)(unsafe.Add(a, uint32(z)))
	mq = 0
	yU = mq
	yV = x2
	yW = cn
	fV = mq
	yX = mq
	hS = S4
	mr = yT
	yY = -1
ea:
	ms = int32(1) << (uint(yW) % 32)
	fW = yU
	dA = yV
	hT = yX
aI:
	yZ = 1
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(O+hT<<(uint(yZ)%32)))))
	if uint32(hU+yZ) < uint32(eB) {
		mt = hU
		mu = 0
		goto aJ
	}
	if uint32(hU) < uint32(eB) {
		goto eb
	}
	y0 = (hU - eB) << 1
	S5 = int32(*(*uint16)(unsafe.Add(a, uint32(hO+y0))))
	S6 = int32(*(*uint8)(unsafe.Add(a, uint32(y0+hP))))
	mt = S5
	mu = S6
aJ:
	mv = 2
	mw = dA - fV
	mx = int32(-1) << (uint(mw) % 32)
	fX = hS + (int32(uint32(fW)>>(uint(fV)%32))<<(uint(mv)%32) + int32(int64(ms)+int64(mx))<<(uint(mv)%32))
	y1 = ms
ec:
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(mu)
	*(*uint16)(unsafe.Add(a, uint32(fX+2))) = uint16(mt)
	*(*uint8)(unsafe.Add(a, uint32(fX+1))) = uint8(mw)
	y2 = int32(int64(mx) + int64(y1))
	if y2 != 0 {
		fX = fX + mx<<(uint(mv)%32)
		y1 = y2
		goto ec
	}
	y3 = 1
	eC = y3 << (uint(dA-y3) % 32)
ed:
	if eC&fW != 0 {
		eC = int32(uint32(eC) >> 1)
		goto ed
	}
	my = 1
	y4 = ez + -32 + dA<<(uint(my)%32)
	S7 = int32(*(*uint16)(unsafe.Add(a, uint32(y4))))
	y5 = S7 - my
	*(*uint16)(unsafe.Add(a, uint32(y4))) = uint16(y5)
	if eC != 0 {
		goto ee
	}
	dB = 0
ef:
	hV = hT + 1
	if y5&65535 == 0 {
		goto eg
	}
	co = dA
eh:
	if uint32(co) <= uint32(cn) {
		fW = dB
		dA = co
		hT = hV
		goto aI
	}
	mz = dB & (yT - yS)
	if mz == yY {
		fW = dB
		dA = co
		hT = hV
		goto aI
	}
	if fV != 0 {
		goto ei
	}
	fY = cn
ej:
	y7 = co - fY
	y8 = int32(1) << (uint(y7) % 32)
	if uint32(co) < uint32(fU) {
		goto ek
	}
	zd = y8
	mD = y7
el:
	ze = 1
	mE = zd + mr
	if hQ&base.B2i32(852 < uint32(mE)) != 0 {
		af = ze
		goto d
	}
	if hR&base.B2i32(592 < uint32(mE)) != 0 {
		af = ze
		goto d
	}
	zf = *(*int32)(unsafe.Add(a, uint32(z)))
	mF = 2
	mG = zf + mz<<(uint(mF)%32)
	*(*uint8)(unsafe.Add(a, uint32(mG)+1)) = uint8(cn)
	*(*uint8)(unsafe.Add(a, uint32(mG))) = uint8(mD)
	zg = hS + ms<<(uint(mF)%32)
	Tb = int32(uint32(zg-zf) >> (uint(mF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(mG)+2)) = uint16(Tb)
	yU = dB
	yV = co
	yW = mD
	fV = fY
	yX = hV
	hS = zg
	mr = mE
	yY = mz
	goto ea
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16207
	rJ = xz
	by = xA
	bD = xB
	fi = xC
	cL = xD
	ec = xE
	goto am
aL:
	xy = 0
	xz = l4
	xA = xy
	xB = eq
	xC = xy
	xD = ep
	xE = i
	goto aK
em:
	xx = 16206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = xx
	o = xx
	q = cO & -8
	r = ek
	s = int32(uint32(fG) >> (uint(cO&7) % 32))
	t = fH
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
en:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16192
	qg = e
	qh = k
	qi = d
	jn = b
	qj = c
	qk = g
	ql = f
	qm = j
	qn = l
	qo = i
	qp = n
	qq = a4
	qr = h
	qs = E
	qt = al
	qu = O
	qv = z
	qw = am
	qx = p
	qy = a5
	qz = aH
	qA = a6
	goto E
bR:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if hs == 0 {
		goto eo
	}
	if 31 < uint32(d) {
		goto ep
	}
	if f == 0 {
		S = e
		T = k
		U = d
		V = b
		W = c
		X = g
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	le = d + 8
	uL = 1
	uM = c + uL
	uN = f - uL
	P5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	lf = int32(int64(P5<<(uint(d)%32)) + int64(g))
	if 23 < uint32(d) {
		goto eq
	}
	if uN == 0 {
		goto er
	}
	lg = d + 16
	uO = 2
	uP = c + uO
	uQ = f - uO
	P6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	lh = int32(int64(P6<<(uint(le)%32)) + int64(lf))
	if 15 < uint32(d) {
		goto es
	}
	if uQ == 0 {
		goto et
	}
	li = d + 24
	uR = 3
	uS = c + uR
	uT = f - uR
	P7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	lj = int32(int64(P7<<(uint(lg)%32)) + int64(lh))
	if 7 < uint32(d) {
		goto eu
	}
	if uT == 0 {
		goto ev
	}
	uU = 4
	P8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fM = d | 32
	ck = int32(int64(P8<<(uint(li)%32)) + int64(lj))
	ep = f - uU
	eq = c + uU
u:
	an = n - i
	P9 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = an + P9
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Qa + an
	lk = hs & 4
	if lk == 0 {
		l4 = hs
		l5 = lk
		goto aM
	}
	if i == n {
		l4 = hs
		l5 = lk
		goto aM
	}
	aI = j - an
	ll = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Qb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Qb != 0 {
		goto ew
	}
	et = ll & 65535
	eu = int32(uint32(ll) >> 16)
	if an == 1 {
		goto ex
	}
	if aI != 0 {
		goto ey
	}
	xt = 1
ez:
	l2 = xt
aN:
	l3 = l2
eA:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	xu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l4 = xu
	l5 = xu & 4
aM:
	if l5 == 0 {
		goto aL
	}
	Sm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	xv = 8
	Sn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if Sn != 0 {
		goto eB
	}
	xw = int32(uint32((ck^base.I32_rotr(ck, int32(16)))&-16711936)>>(uint(xv)%32)) ^ base.I32_rotr(ck, xv)
eC:
	if Sm == xw {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8724602
	So = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = So
	q = fM
	r = eq
	s = ck
	t = ep
	ak = i
	F = o
	d = q
	c = r
	g = s
	f = t
	n = ak
	goto a
bQ:
	if i == 0 {
		Hs = e
		Ht = k
		Hu = d
		Hv = b
		Hw = c
		Hx = g
		Hy = f
		Hz = j
		HA = l
		HB = n
		HC = h
		HD = p
		goto aA
	}
	P4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(P4)
	uJ = 16200
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = uJ
	uK = 1
	o = uJ
	ai = j + uK
	aj = i - uK
	F = o
	j = ai
	i = aj
	goto a
aO:
	uC = k7
	k9 = k7<<1 + 23306528
	eo = uy
	fL = uz
	hq = uA
	hr = uB
eD:
	if 2 < uint32(eo) {
		goto eE
	}
	if hr == 0 {
		S = e
		T = k
		U = eo
		V = b
		W = fL
		X = hq
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	uD = 1
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	la = fL + uD
	lb = int32(int64(P1<<(uint(eo)%32)) + int64(hq))
	lc = hr - uD
	uE = eo | 8
eF:
	uF = 1
	ld = uC + uF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ld
	P2 = int32(*(*uint16)(unsafe.Add(a, uint32(k9))))
	P3 = lb & 7
	*(*uint16)(unsafe.Add(a, uint32(E+P2<<(uint(uF)%32)))) = uint16(P3)
	uG = 3
	uH = uE - uG
	uI = int32(uint32(lb) >> (uint(uG) % 32))
	if ld != k8 {
		uC = ld
		k9 = k9 + 2
		eo = uH
		fL = la
		hq = uI
		hr = lc
		goto eD
	}
	dz = k8
	l6 = uH
	l7 = la
	l8 = uI
	l9 = lc
	goto aH
bM:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ux = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if uint32(ux) <= uint32(k6) {
		dz = k6
		l6 = d
		l7 = c
		l8 = g
		l9 = f
		goto aH
	}
	k7 = k6
	uy = d
	uz = c
	uA = g
	uB = f
	k8 = ux
	goto aO
G:
	up = 31
	uq = en & up
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = uq + 257
	ur = int32(uint32(en)>>5) & up
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ur + 1
	us = int32(uint32(en)>>10)&15 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = us
	ut = 14
	uu = k5 - ut
	uv = int32(uint32(en) >> (uint(ut) % 32))
	if base.B2i32(uint32(ur) < 30)&base.B2i32(uint32(uq) <= 29) == 0 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16197
	uw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = uw
	k7 = uw
	uy = uu
	uz = ho
	uA = uv
	uB = hp
	k8 = us
	goto aO
eH:
	if sM == 0 {
		goto eI
	}
	uo = 2
	PZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k5 = d | 16
	ho = c + uo
	en = int32(int64(PZ<<(uint(ke)%32)) + int64(kf))
	hp = f - uo
	goto G
ac:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k3 != 0 {
		goto eJ
	}
	un = 16191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = un
	o = un
	q = hm
	r = fK
	s = hn
	t = em
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16195
	hm = uj
	fK = uk
	hn = ul
	em = um
	goto ac
bK:
	kW = int32(uint32(g) >> (uint(d&7) % 32))
	el = d & -8
	if 31 < uint32(d) {
		dt = c
		du = kW
		dv = f
		fJ = el
		goto v
	}
	if f == 0 {
		goto eK
	}
	kX = el + 8
	t8 = 1
	t9 = c + t8
	ua = f - t8
	PS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kY = int32(int64(PS<<(uint(el)%32)) + int64(kW))
	if 23 < uint32(d) {
		goto eL
	}
	if ua == 0 {
		goto eM
	}
	kZ = el + 16
	ub = 2
	uc = c + ub
	ud = f - ub
	PT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	k0 = int32(int64(PT<<(uint(kX)%32)) + int64(kY))
	if 15 < uint32(d) {
		goto eN
	}
	if ud == 0 {
		goto eO
	}
	k1 = el + 24
	ue = 3
	uf = c + ue
	ug = f - ue
	PU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	k2 = int32(int64(PU<<(uint(kZ)%32)) + int64(k0))
	if 7 < uint32(d) {
		goto eP
	}
	if ug == 0 {
		goto eQ
	}
	uh = 4
	PV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	dt = c + uh
	du = int32(int64(PV<<(uint(k1)%32)) + int64(k2))
	dv = f - uh
	fJ = 32
v:
	ui = du & 65535
	if ui != int32(uint32(du^-1)>>16) {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16194
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ui
	hl = 0
	if k != 6 {
		uj = hl
		uk = dt
		ul = hl
		um = dv
		goto ab
	}
	x = e
	G = k
	C = l
	K = hl
	y = b
	L = dt
	N = hl
	D = dv
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
aa:
	PP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if PP != 0 {
		goto em
	}
	if 2 < uint32(cO) {
		goto eS
	}
	if fH == 0 {
		S = e
		T = k
		U = cO
		V = b
		W = ek
		X = fG
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	t5 = 1
	PQ = int32(*(*uint8)(unsafe.Add(a, uint32(ek))))
	kR = ek + t5
	fI = int32(int64(PQ<<(uint(cO)%32)) + int64(fG))
	kS = fH - t5
	kT = cO | 8
eT:
	kU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fI & kU
	switch int32(uint32(fI)>>(uint(kU)%32))&3 - kU {
	case 0:
		goto eU
	case 1:
		goto eV
	case 2:
		goto eW
	default:
		kV = 16193
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kV
eX:
	t7 = 3
	PR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = PR
	q = kT - t7
	r = kR
	s = int32(uint32(fI) >> (uint(t7) % 32))
	t = kS
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
Z:
	if 2 <= uint32(a5) {
		cO = kN
		ek = kO
		fG = kP
		fH = kQ
		goto aa
	}
	x = e
	G = k
	C = l
	K = kN
	y = b
	L = kO
	N = kP
	D = kQ
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
Y:
	PO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if PO == 0 {
		goto eY
	}
	t4 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16191
	kN = kJ
	kO = kK
	kP = kL
	kQ = kM
	goto Z
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16190
	t1 = 8
	t2 = int32(uint32((ds^base.I32_rotr(ds, int32(16)))&-16711936)>>(uint(t1)%32)) ^ base.I32_rotr(ds, t1)
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = t2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t2
	t3 = 0
	kJ = t3
	kK = fE
	kL = t3
	kM = fF
	goto Y
eZ:
	tR = d + 8
	if sP == 0 {
		goto e0
	}
	tS = 2
	tT = c + tS
	tU = f - tS
	PL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	kH = int32(int64(PL<<(uint(tR)%32)) + int64(kg))
	if 15 < uint32(d) {
		goto e1
	}
	tV = d + 16
	if tU == 0 {
		goto e2
	}
	tW = 3
	tX = c + tW
	tY = f - tW
	PM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	kI = int32(int64(PM<<(uint(tV)%32)) + int64(kH))
	if 7 < uint32(d) {
		goto e3
	}
	tZ = d + 24
	if tY == 0 {
		goto e4
	}
	t0 = 4
	PN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	fE = c + t0
	ds = int32(int64(PN<<(uint(tZ)%32)) + int64(kI))
	fF = f - t0
	goto q
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fD
	tM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if tM != 0 {
		goto e5
	}
e6:
	tN = 0
	if kD&512 == tN {
		goto aQ
	}
	PF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if PF&4 == 0 {
		goto aQ
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fD)
	PG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kG = h + 12
	if kG == 0 {
		goto e7
	}
	tO = PG ^ -1
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(kG))))
	PI = *(*int32)(unsafe.Add(a, uint32((PH^tO)&255<<2)+uint32(_consts[59])))
	tP = PI ^ int32(uint32(tO)>>8)
	PJ = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+1)))
	PK = *(*int32)(unsafe.Add(a, uint32((PJ^tP)&255<<2)+uint32(_consts[59])))
	tQ = PK ^ int32(uint32(tP)>>8) ^ -1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tQ
aQ:
	If = tN
	Ig = kE
	Ih = 0
	Ii = kF
	goto ar
aR:
	if hk == 0 {
		goto e9
	}
	tH = 1
	tI = ej + tH
	tJ = hk - tH
	PD = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	kC = int32(int64(PD<<(uint(fC)%32)) + int64(kA))
	if 7 < uint32(fC) {
		goto fa
	}
	tK = fC + 8
	if tJ == 0 {
		goto fb
	}
	tL = 2
	PE = int32(*(*uint8)(unsafe.Add(a, uint32(ej)+1)))
	kD = kB
	kE = ej + tL
	fD = int32(int64(PE<<(uint(tK)%32)) + int64(kC))
	kF = hk - tL
	goto H
bI:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if kz&1024 == 0 {
		goto fc
	}
	if 15 < uint32(d) {
		kD = kz
		kE = c
		fD = g
		kF = f
		goto H
	}
	kA = g
	kB = kz
	fC = d
	ej = c
	hk = f
	goto aR
I:
	kx = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if kx != 0 {
		goto fd
	}
fe:
	Pw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Pw&2 == 0 {
		goto aS
	}
	Px = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Px&4 == 0 {
		goto aS
	}
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(fB)
	Py = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ky = h + 12
	if ky == 0 {
		goto ff
	}
	tD = Py ^ -1
	Pz = int32(*(*uint8)(unsafe.Add(a, uint32(ky))))
	PA = *(*int32)(unsafe.Add(a, uint32((Pz^tD)&255<<2)+uint32(_consts[59])))
	tE = PA ^ int32(uint32(tD)>>8)
	PB = int32(*(*uint8)(unsafe.Add(a, uint32(ky)+1)))
	PC = *(*int32)(unsafe.Add(a, uint32((PB^tE)&255<<2)+uint32(_consts[59])))
	tF = PC ^ int32(uint32(tE)>>8) ^ -1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tF
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16184
	hj = 0
	tG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if tG&1024 != 0 {
		kA = hj
		kB = tG
		fC = hj
		ej = hh
		hk = hi
		goto aR
	}
	Ia = hj
	Ib = hh
	Ic = hj
	Id = hi
	goto as
aT:
	if hg == 0 {
		S = e
		T = k
		U = fA
		V = b
		W = ei
		X = kv
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	ty = 1
	tz = ei + ty
	tA = hg - ty
	Pu = int32(*(*uint8)(unsafe.Add(a, uint32(ei))))
	kw = int32(int64(Pu<<(uint(fA)%32)) + int64(kv))
	if 7 < uint32(fA) {
		goto fh
	}
	tB = fA + 8
	if tA == 0 {
		goto fi
	}
	tC = 2
	Pv = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+1)))
	hh = ei + tC
	fB = int32(int64(Pv<<(uint(tB)%32)) + int64(kw))
	hi = hg - tC
	goto I
bH:
	if 15 < uint32(d) {
		hh = c
		fB = g
		hi = f
		goto I
	}
	fA = d
	ei = c
	kv = g
	hg = f
	goto aT
r:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if tr != 0 {
		goto fj
	}
fk:
	Pj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Pj&2 == 0 {
		goto aU
	}
	Pk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Pk&4 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = eh
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fz = h + 12
	if fz == 0 {
		goto fl
	}
	ts = Pl ^ -1
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(fz))))
	Pn = *(*int32)(unsafe.Add(a, uint32((Pm^ts)&255<<2)+uint32(_consts[59])))
	tt = Pn ^ int32(uint32(ts)>>8)
	Po = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+1)))
	Pp = *(*int32)(unsafe.Add(a, uint32((Po^tt)&255<<2)+uint32(_consts[59])))
	tu = Pp ^ int32(uint32(tt)>>8)
	Pq = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+2)))
	Pr = *(*int32)(unsafe.Add(a, uint32((Pq^tu)&255<<2)+uint32(_consts[59])))
	tv = Pr ^ int32(uint32(tu)>>8)
	Ps = int32(*(*uint8)(unsafe.Add(a, uint32(fz)+3)))
	Pt = *(*int32)(unsafe.Add(a, uint32((Ps^tv)&255<<2)+uint32(_consts[59])))
	tw = Pt ^ int32(uint32(tv)>>8) ^ -1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tw
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16183
	tx = 0
	fA = tx
	ei = fx
	kv = tx
	hg = fy
	goto aT
aV:
	if eg == 0 {
		S = e
		T = k
		U = ci
		V = b
		W = bP
		X = kr
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	te = 1
	tf = bP + te
	tg = eg - te
	Pf = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	ks = int32(int64(Pf<<(uint(ci)%32)) + int64(kr))
	if 23 < uint32(ci) {
		goto fn
	}
	th = ci + 8
	if tg == 0 {
		goto fo
	}
	ti = 2
	tj = bP + ti
	tk = eg - ti
	Pg = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+1)))
	kt = int32(int64(Pg<<(uint(th)%32)) + int64(ks))
	if 15 < uint32(ci) {
		goto fp
	}
	tl = ci + 16
	if tk == 0 {
		goto fq
	}
	tm = 3
	tn = bP + tm
	to = eg - tm
	Ph = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+2)))
	ku = int32(int64(Ph<<(uint(tl)%32)) + int64(kt))
	if 7 < uint32(ci) {
		goto fr
	}
	tp = ci + 24
	if to == 0 {
		goto fs
	}
	tq = 4
	Pi = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+3)))
	fx = bP + tq
	eh = int32(int64(Pi<<(uint(tp)%32)) + int64(ku))
	fy = eg - tq
	goto r
bG:
	if 31 < uint32(d) {
		fx = c
		eh = g
		fy = f
		goto r
	}
	ci = d
	bP = c
	kr = g
	eg = f
	goto aV
J:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	if bO&255 != 8 {
		goto ft
	}
	if bO&57344 != 0 {
		goto fu
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s8 != 0 {
		goto fv
	}
fw:
	if bO&512 == 0 {
		goto aW
	}
	O8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if O8&4 == 0 {
		goto aW
	}
	s9 = 8
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(s9)
	O9 = int32(uint32(bO) >> (uint(s9) % 32))
	*(*uint8)(unsafe.Add(a, uint32(h)+13)) = uint8(O9)
	Pa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	kq = h + 12
	if kq == 0 {
		goto fx
	}
	ta = Pa ^ -1
	Pb = int32(*(*uint8)(unsafe.Add(a, uint32(kq))))
	Pc = *(*int32)(unsafe.Add(a, uint32((Pb^ta)&255<<2)+uint32(_consts[59])))
	tb = Pc ^ int32(uint32(ta)>>8)
	Pd = int32(*(*uint8)(unsafe.Add(a, uint32(kq)+1)))
	Pe = *(*int32)(unsafe.Add(a, uint32((Pd^tb)&255<<2)+uint32(_consts[59])))
	tc = Pe ^ int32(uint32(tb)>>8) ^ -1
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tc
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16182
	td = 0
	ci = td
	bP = fv
	kr = td
	eg = fw
	goto aV
fz:
	if sS == 0 {
		goto fA
	}
	s7 = 2
	O5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	hf = d | 16
	fv = c + s7
	bO = int32(int64(O5<<(uint(kh)%32)) + int64(ki))
	fw = f - s7
	goto J
bE:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kj == 0 {
		goto en
	}
	if 16 <= uint32(d) {
		fu = d
		dq = c
		bN = g
		dr = f
		goto aX
	}
	if f == 0 {
		S = e
		T = k
		U = d
		V = b
		W = c
		X = g
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	kk = d + 8
	sT = 1
	sU = c + sT
	sV = f - sT
	OT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kl = int32(int64(OT<<(uint(d)%32)) + int64(g))
	if 7 < uint32(d) {
		goto fB
	}
	if sV == 0 {
		goto fC
	}
	sW = 2
	OU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fu = d | 16
	dq = c + sW
	bN = int32(int64(OU<<(uint(kk)%32)) + int64(kl))
	dr = f - sW
aX:
	if kj&2 == 0 {
		goto aY
	}
	if bN != 35615 {
		goto aY
	}
	OV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if OV == 0 {
		goto fD
	}
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	OW = 35615
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(OW)
	km = h + 12
	if km == 0 {
		goto fF
	}
	OX = int32(*(*uint8)(unsafe.Add(a, uint32(km))))
	OY = *(*int32)(unsafe.Add(a, uint32((OX^-1)&255<<2)+uint32(_consts[59])))
	sX = OY ^ 16777215
	OZ = int32(*(*uint8)(unsafe.Add(a, uint32(km)+1)))
	O0 = *(*int32)(unsafe.Add(a, uint32((OZ^sX)&255<<2)+uint32(_consts[59])))
	sY = O0 ^ int32(uint32(sX)>>8) ^ -1
fG:
	sZ = 16181
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = sZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sY
	o = sZ
	q = 0
	r = dq
	s = 0
	t = dr
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
bF:
	if 16 <= uint32(d) {
		hf = d
		fv = c
		bO = g
		fw = f
		goto J
	}
	if f == 0 {
		S = e
		T = k
		U = d
		V = b
		W = c
		X = g
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	kh = d + 8
	sQ = 1
	sR = c + sQ
	sS = f - sQ
	OS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ki = int32(int64(OS<<(uint(d)%32)) + int64(g))
	if uint32(d) <= 7 {
		goto fz
	}
	hf = kh
	fv = sR
	bO = ki
	fw = sS
	goto J
bJ:
	if 32 <= uint32(d) {
		fE = c
		ds = g
		fF = f
		goto q
	}
	if f == 0 {
		S = e
		T = k
		U = d
		V = b
		W = c
		X = g
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	sN = 1
	sO = c + sN
	sP = f - sN
	OR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kg = int32(int64(OR<<(uint(d)%32)) + int64(g))
	if uint32(d) <= 23 {
		goto eZ
	}
	fE = sO
	ds = kg
	fF = sP
	goto q
bL:
	if 14 <= uint32(d) {
		k5 = d
		ho = c
		en = g
		hp = f
		goto G
	}
	if f == 0 {
		S = e
		T = k
		U = d
		V = b
		W = c
		X = g
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	ke = d + 8
	sK = 1
	sL = c + sK
	sM = f - sK
	OQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	kf = int32(int64(OQ<<(uint(d)%32)) + int64(g))
	if uint32(d) <= 5 {
		goto eH
	}
	k5 = ke
	ho = sL
	en = kf
	hp = sM
	goto G
bS:
	OP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	rJ = OP
	by = d
	bD = c
	fi = g
	cL = f
	ec = n
	goto am
bN:
	OO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	mI = d
	mJ = c
	mK = g
	mL = f
	mM = OO
	eD = l
	goto aG
bO:
	ON = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pm = e
	pn = k
	e1 = d
	b5 = b
	gt = c
	gu = g
	dW = f
	c6 = ON
	po = j
	pp = l
	pq = i
	pr = n
	Ge = a4
	ps = h
	Gf = E
	Gg = al
	Gh = O
	Gi = z
	Gj = am
	pt = p
	Gk = a5
	Gl = aH
	Gm = a6
	goto aC
bP:
	OM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pS = e
	pT = k
	e6 = d
	c7 = b
	gF = c
	gG = g
	dY = f
	c8 = OM
	pU = j
	pV = l
	pW = i
	pX = n
	G8 = a4
	pY = h
	G9 = E
	Ha = al
	Hb = O
	Hc = z
	Hd = am
	pZ = p
	He = a5
	Hf = aH
	Hg = a6
	goto aB
fB:
	fu = kk
	dq = sU
	bN = kl
	dr = sV
	goto aX
fC:
	x = e
	G = k
	C = l
	K = kk
	y = b
	L = sU
	N = kl
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
aY:
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s0 != 0 {
		goto fH
	}
fI:
	if kj&1 != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8724556
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O2
	q = fu
	r = dq
	s = bN
	t = dr
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 15
	goto fE
fF:
	sY = 0
	goto fG
fH:
	*(*int32)(unsafe.Add(a, uint32(s0)+48)) = -1
	goto fI
fL:
	if bN&15 != 8 {
		goto fM
	}
	s2 = int32(uint32(bN) >> 4)
	kn = s2 & 15
	ko = kn + 8
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s3 != 0 {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ko
	s4 = ko
fO:
	if base.B2i32(uint32(kn) <= 7)&base.B2i32(uint32(ko) <= uint32(s4)) == 0 {
		goto fP
	}
	s5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(256) << (uint(kn) % 32)
	s6 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = s6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s6
	if bN&8192 != 0 {
		goto fQ
	}
	kp = 16191
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	o = kp
	q = s5
	r = dq
	s = 0
	t = dr
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fJ:
	s1 = 8
	O1 = base.I32_rem_u_s(bN<<(uint(s1)%32)&65280+int32(uint32(bN)>>(uint(s1)%32)), int32(31))
	if O1 == 0 {
		goto fL
	}
	goto fK
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8880289
	O3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O3
	q = fu
	r = dq
	s = bN
	t = dr
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fN:
	s4 = s3
	goto fO
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8774144
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O4
	q = fu - 4
	r = dq
	s = s2
	t = dr
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fQ:
	kp = 16189
	goto fR
fA:
	x = e
	G = k
	C = l
	K = kh
	y = b
	L = sR
	N = ki
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8880289
	O6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O6
	q = hf
	r = fv
	s = bO
	t = fw
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8482893
	O7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = O7
	q = hf
	r = fv
	s = bO
	t = fw
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
fv:
	*(*int32)(unsafe.Add(a, uint32(s8))) = int32(uint32(bO)>>8) & 1
	goto fw
fx:
	tc = 0
	goto fy
fn:
	fx = tf
	eh = ks
	fy = tg
	goto r
fo:
	x = e
	G = k
	C = l
	K = th
	y = b
	L = tf
	N = ks
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
fp:
	fx = tj
	eh = kt
	fy = tk
	goto r
fq:
	x = e
	G = k
	C = l
	K = tl
	y = b
	L = tj
	N = kt
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
fr:
	fx = tn
	eh = ku
	fy = to
	goto r
fs:
	S = e
	T = k
	U = tp
	V = b
	W = tn
	X = ku
	Y = j
	Z = l
	aa = i
	ab = n
	ac = h
	ad = p
	goto c
fj:
	*(*int32)(unsafe.Add(a, uint32(tr)+4)) = eh
	goto fk
fl:
	tw = 0
	goto fm
fh:
	hh = tz
	fB = kw
	hi = tA
	goto I
fi:
	S = e
	T = k
	U = tB
	V = b
	W = tz
	X = kw
	Y = j
	Z = l
	aa = i
	ab = n
	ac = h
	ad = p
	goto c
fd:
	*(*int32)(unsafe.Add(a, uint32(kx)+12)) = int32(uint32(fB) >> 8)
	*(*int32)(unsafe.Add(a, uint32(kx)+8)) = fB & 255
	goto fe
ff:
	tF = 0
	goto fg
fc:
	Ia = d
	Ib = c
	Ic = g
	Id = f
	goto as
e9:
	x = e
	G = k
	C = l
	K = fC
	y = b
	L = ej
	N = kA
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
fa:
	kD = kB
	kE = tI
	fD = kC
	kF = tJ
	goto H
fb:
	S = e
	T = k
	U = tK
	V = b
	W = tI
	X = kC
	Y = j
	Z = l
	aa = i
	ab = n
	ac = h
	ad = p
	goto c
e5:
	*(*int32)(unsafe.Add(a, uint32(tM)+20)) = fD
	goto e6
e7:
	tQ = 0
	goto e8
e0:
	x = e
	G = k
	C = l
	K = tR
	y = b
	L = sO
	N = kg
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
e1:
	fE = tT
	ds = kH
	fF = tU
	goto q
e2:
	x = e
	G = k
	C = l
	K = tV
	y = b
	L = tT
	N = kH
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
e3:
	fE = tX
	ds = kI
	fF = tY
	goto q
e4:
	S = e
	T = k
	U = tZ
	V = b
	W = tX
	X = kI
	Y = j
	Z = l
	aa = i
	ab = n
	ac = h
	ad = p
	goto c
eY:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = kM
	*(*int32)(unsafe.Add(a, uint32(e))) = kK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kL
	bJ = 2
	bK = h
	goto j
eS:
	kR = ek
	fI = fG
	kS = fH
	kT = cO
	goto eT
eW:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8812610
	kV = 16209
	goto aP
eV:
	kV = 16196
	goto aP
eU:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 21474836489
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 23306832
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 23308880
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16199
	if k != 6 {
		goto eX
	}
	t6 = 3
	x = e
	G = k
	C = l
	K = kT - t6
	y = b
	L = kR
	N = int32(uint32(fI) >> (uint(t6) % 32))
	D = kS
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eK:
	x = e
	G = k
	C = l
	K = el
	y = b
	L = c
	N = kW
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eL:
	dt = t9
	du = kY
	dv = ua
	fJ = kX
	goto v
eM:
	x = e
	G = k
	C = l
	K = kX
	y = b
	L = t9
	N = kY
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eN:
	dt = uc
	du = k0
	dv = ud
	fJ = kZ
	goto v
eO:
	x = e
	G = k
	C = l
	K = kZ
	y = b
	L = uc
	N = k0
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eP:
	dt = uf
	du = k2
	dv = ug
	fJ = k1
	goto v
eQ:
	x = e
	G = k
	C = l
	K = k1
	y = b
	L = uf
	N = k2
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8535175
	PW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = PW
	q = fJ
	r = dt
	s = du
	t = dv
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
eJ:
	if uint32(k3) < uint32(em) {
		goto fS
	}
	k4 = em
fT:
	if uint32(k4) < uint32(i) {
		goto fU
	}
	cj = i
fV:
	if cj == 0 {
		goto fW
	}
	if cj != 0 {
		goto fX
	}
fY:
	PX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PX - cj
	PY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = PY
	q = hm
	r = cj + fK
	s = hn
	t = em - cj
	ai = cj + j
	aj = i - cj
	F = o
	d = q
	c = r
	g = s
	f = t
	j = ai
	i = aj
	goto a
fS:
	k4 = k3
	goto fT
fU:
	cj = k4
	goto fV
fW:
	x = e
	G = k
	C = l
	K = hm
	y = b
	L = fK
	N = hn
	D = em
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
fX:
	base.MemoryCopy(m, j, fK, cj)
	goto fY
eI:
	x = e
	G = k
	C = l
	K = ke
	y = b
	L = sL
	N = kf
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8532288
	P0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = P0
	q = uu
	r = ho
	s = uv
	t = hp
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
eE:
	la = fL
	lb = hq
	lc = hr
	uE = eo
	goto eF
eo:
	xz = 0
	xA = d
	xB = c
	xC = g
	xD = f
	xE = n
	goto aK
ep:
	fM = d
	ck = g
	ep = f
	eq = c
	goto u
eq:
	fM = le
	ck = lf
	ep = uN
	eq = uM
	goto u
er:
	x = e
	G = k
	C = l
	K = le
	y = b
	L = uM
	N = lf
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
es:
	fM = lg
	ck = lh
	ep = uQ
	eq = uP
	goto u
et:
	x = e
	G = k
	C = l
	K = lg
	y = b
	L = uP
	N = lh
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
eu:
	fM = li
	ck = lj
	ep = uT
	eq = uS
	goto u
ev:
	x = e
	G = k
	C = l
	K = li
	y = b
	L = uS
	N = lj
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
ew:
	cl = 0
	if aI == cl {
		goto fZ
	}
	ht = ll ^ -1
	if 23 <= uint32(an) {
		goto f0
	}
	lr = aI
	hz = an
	ls = ht
f1:
	if 8 <= uint32(hz) {
		goto f2
	}
	cQ = lr
	cR = hz
	hA = ls
f3:
	if cR == 0 {
		cS = hA
		goto k
	}
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	Rp = *(*int32)(unsafe.Add(a, uint32((Ro^hA)&255<<2)+uint32(_consts[59])))
	lv = Rp ^ int32(uint32(hA)>>8)
	if cR == 1 {
		cS = lv
		goto k
	}
	Rq = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+1)))
	vS = 2
	Rr = *(*int32)(unsafe.Add(a, uint32((Rq^lv)&255<<(uint(vS)%32))+uint32(_consts[59])))
	lw = Rr ^ int32(uint32(lv)>>8)
	if cR == vS {
		cS = lw
		goto k
	}
	Rs = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+2)))
	Rt = *(*int32)(unsafe.Add(a, uint32((Rs^lw)&255<<2)+uint32(_consts[59])))
	lx = Rt ^ int32(uint32(lw)>>8)
	if cR == 3 {
		cS = lx
		goto k
	}
	Ru = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+3)))
	Rv = *(*int32)(unsafe.Add(a, uint32((Ru^lx)&255<<2)+uint32(_consts[59])))
	ly = Rv ^ int32(uint32(lx)>>8)
	if cR == 4 {
		cS = ly
		goto k
	}
	Rw = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+4)))
	Rx = *(*int32)(unsafe.Add(a, uint32((Rw^ly)&255<<2)+uint32(_consts[59])))
	lz = Rx ^ int32(uint32(ly)>>8)
	if cR == 5 {
		cS = lz
		goto k
	}
	Ry = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+5)))
	Rz = *(*int32)(unsafe.Add(a, uint32((Ry^lz)&255<<2)+uint32(_consts[59])))
	lA = Rz ^ int32(uint32(lz)>>8)
	if cR == 6 {
		cS = lA
		goto k
	}
	RA = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+6)))
	RB = *(*int32)(unsafe.Add(a, uint32((RA^lA)&255<<2)+uint32(_consts[59])))
	cS = RB ^ int32(uint32(lA)>>8)
k:
	vT = cS ^ -1
f4:
	l3 = vT
	goto eA
fZ:
	vT = 0
	goto f4
f0:
	if aI&3 == 0 {
		dw = aI
		er = an
		es = ht
		goto w
	}
	Qc = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	Qd = *(*int32)(unsafe.Add(a, uint32((Qc^ht)&255<<2)+uint32(_consts[59])))
	lm = Qd ^ int32(uint32(ht)>>8)
	uV = 1
	uW = aI + uV
	uX = an - uV
	if uX == 0 {
		goto aZ
	}
	if uW&3 == 0 {
		goto aZ
	}
	Qe = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	ln = 2
	Qf = *(*int32)(unsafe.Add(a, uint32((Qe^lm)&255<<(uint(ln)%32))+uint32(_consts[59])))
	lo = Qf ^ int32(uint32(lm)>>8)
	uY = aI + ln
	uZ = an - ln
	if uZ == 0 {
		goto a0
	}
	if uY&3 == 0 {
		goto a0
	}
	Qg = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+2)))
	Qh = *(*int32)(unsafe.Add(a, uint32((Qg^lo)&255<<2)+uint32(_consts[59])))
	lp = Qh ^ int32(uint32(lo)>>8)
	u0 = 3
	u1 = aI + u0
	u2 = an - u0
	if u2 == 0 {
		goto a1
	}
	if u1&3 == 0 {
		goto a1
	}
	Qi = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+3)))
	Qj = *(*int32)(unsafe.Add(a, uint32((Qi^lp)&255<<2)+uint32(_consts[59])))
	u3 = 4
	dw = aI + u3
	er = an - u3
	es = Qj ^ int32(uint32(lp)>>8)
w:
	lq = base.I32_div_u_s(er, int32(20))
	u4 = lq - 1
	if u4 == 0 {
		goto f5
	}
	u5 = es
	dx = dw
	u6 = cl
	u7 = cl
	u8 = cl
	u9 = cl
	va = u4
f6:
	Qk = *(*int32)(unsafe.Add(a, uint32(dx)))
	hu = Qk ^ u5
	fN = 22
	bc = 1020
	Ql = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hu)>>(uint(fN)%32))&bc)+uint32(_consts[60])))
	fO = 14
	Qm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hu)>>(uint(fO)%32))&bc)+uint32(_consts[61])))
	fP = 6
	Qn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hu)>>(uint(fP)%32))&bc)+uint32(_consts[62])))
	fQ = 255
	fR = 2
	Qo = *(*int32)(unsafe.Add(a, uint32(hu&fQ<<(uint(fR)%32))+uint32(_consts[63])))
	vb = Ql ^ (Qm ^ (Qn ^ Qo))
	Qp = *(*int32)(unsafe.Add(a, uint32(dx+16)))
	hv = Qp ^ u9
	Qq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hv)>>(uint(fN)%32))&bc)+uint32(_consts[60])))
	Qr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hv)>>(uint(fO)%32))&bc)+uint32(_consts[61])))
	Qs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hv)>>(uint(fP)%32))&bc)+uint32(_consts[62])))
	Qt = *(*int32)(unsafe.Add(a, uint32(hv&fQ<<(uint(fR)%32))+uint32(_consts[63])))
	vc = Qq ^ (Qr ^ (Qs ^ Qt))
	Qu = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	hw = Qu ^ u8
	Qv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hw)>>(uint(fN)%32))&bc)+uint32(_consts[60])))
	Qw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hw)>>(uint(fO)%32))&bc)+uint32(_consts[61])))
	Qx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hw)>>(uint(fP)%32))&bc)+uint32(_consts[62])))
	Qy = *(*int32)(unsafe.Add(a, uint32(hw&fQ<<(uint(fR)%32))+uint32(_consts[63])))
	vd = Qv ^ (Qw ^ (Qx ^ Qy))
	Qz = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	hx = Qz ^ u6
	QA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hx)>>(uint(fN)%32))&bc)+uint32(_consts[60])))
	QB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hx)>>(uint(fO)%32))&bc)+uint32(_consts[61])))
	QC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hx)>>(uint(fP)%32))&bc)+uint32(_consts[62])))
	QD = *(*int32)(unsafe.Add(a, uint32(hx&fQ<<(uint(fR)%32))+uint32(_consts[63])))
	ve = QA ^ (QB ^ (QC ^ QD))
	QE = *(*int32)(unsafe.Add(a, uint32(dx+4)))
	hy = QE ^ u7
	QF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hy)>>(uint(fN)%32))&bc)+uint32(_consts[60])))
	QG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hy)>>(uint(fO)%32))&bc)+uint32(_consts[61])))
	QH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(hy)>>(uint(fP)%32))&bc)+uint32(_consts[62])))
	QI = *(*int32)(unsafe.Add(a, uint32(hy&fQ<<(uint(fR)%32))+uint32(_consts[63])))
	vf = QF ^ (QG ^ (QH ^ QI))
	vg = va - 1
	if vg != 0 {
		u5 = vb
		dx = dx + 20
		u6 = ve
		u7 = vf
		u8 = vd
		u9 = vc
		va = vg
		goto f6
	}
	vh = 20
	dy = dw + lq*vh - vh
	vi = vb
	vj = ve
	vk = vf
	vl = vd
	vm = vc
f7:
	QJ = *(*int32)(unsafe.Add(a, uint32(dy)+16))
	QK = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	QL = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	QM = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	QN = *(*int32)(unsafe.Add(a, uint32(dy)))
	vn = QN ^ vi
	ao = 8
	ap = 255
	aq = 2
	QO = *(*int32)(unsafe.Add(a, uint32(vn&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vo = int32(uint32(vn)>>(uint(ao)%32)) ^ QO
	QP = *(*int32)(unsafe.Add(a, uint32(vo&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vp = int32(uint32(vo)>>(uint(ao)%32)) ^ QP
	QQ = *(*int32)(unsafe.Add(a, uint32(vp&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vq = int32(uint32(vp)>>(uint(ao)%32)) ^ QQ
	QR = *(*int32)(unsafe.Add(a, uint32(vq&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vr = QM ^ (QR ^ vk) ^ int32(uint32(vq)>>(uint(ao)%32))
	QS = *(*int32)(unsafe.Add(a, uint32(vr&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vs = int32(uint32(vr)>>(uint(ao)%32)) ^ QS
	QT = *(*int32)(unsafe.Add(a, uint32(vs&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vt = int32(uint32(vs)>>(uint(ao)%32)) ^ QT
	QU = *(*int32)(unsafe.Add(a, uint32(vt&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vu = int32(uint32(vt)>>(uint(ao)%32)) ^ QU
	QV = *(*int32)(unsafe.Add(a, uint32(vu&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vv = QL ^ (QV ^ vj) ^ int32(uint32(vu)>>(uint(ao)%32))
	QW = *(*int32)(unsafe.Add(a, uint32(vv&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vw = int32(uint32(vv)>>(uint(ao)%32)) ^ QW
	QX = *(*int32)(unsafe.Add(a, uint32(vw&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vx = int32(uint32(vw)>>(uint(ao)%32)) ^ QX
	QY = *(*int32)(unsafe.Add(a, uint32(vx&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vy = int32(uint32(vx)>>(uint(ao)%32)) ^ QY
	QZ = *(*int32)(unsafe.Add(a, uint32(vy&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vz = QK ^ (QZ ^ vl) ^ int32(uint32(vy)>>(uint(ao)%32))
	Q0 = *(*int32)(unsafe.Add(a, uint32(vz&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vA = int32(uint32(vz)>>(uint(ao)%32)) ^ Q0
	Q1 = *(*int32)(unsafe.Add(a, uint32(vA&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vB = int32(uint32(vA)>>(uint(ao)%32)) ^ Q1
	Q2 = *(*int32)(unsafe.Add(a, uint32(vB&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vC = int32(uint32(vB)>>(uint(ao)%32)) ^ Q2
	Q3 = *(*int32)(unsafe.Add(a, uint32(vC&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vD = QJ ^ (Q3 ^ vm) ^ int32(uint32(vC)>>(uint(ao)%32))
	Q4 = *(*int32)(unsafe.Add(a, uint32(vD&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vE = int32(uint32(vD)>>(uint(ao)%32)) ^ Q4
	Q5 = *(*int32)(unsafe.Add(a, uint32(vE&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vF = int32(uint32(vE)>>(uint(ao)%32)) ^ Q5
	Q6 = *(*int32)(unsafe.Add(a, uint32(vF&ap<<(uint(aq)%32))+uint32(_consts[59])))
	vG = int32(uint32(vF)>>(uint(ao)%32)) ^ Q6
	Q7 = *(*int32)(unsafe.Add(a, uint32(vG&ap<<(uint(aq)%32))+uint32(_consts[59])))
	lr = dy + 20
	hz = er + lq*-20
	ls = int32(uint32(vG)>>(uint(ao)%32)) ^ Q7
	goto f1
aZ:
	dw = uW
	er = uX
	es = lm
	goto w
a0:
	dw = uY
	er = uZ
	es = lo
	goto w
a1:
	dw = u1
	er = u2
	es = lp
	goto w
f5:
	dy = dw
	vi = es
	vj = cl
	vk = cl
	vl = cl
	vm = cl
	goto f7
f2:
	bQ = lr
	vH = hz
	lt = ls
f8:
	Q8 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	cP = 255
	cm = 2
	Q9 = *(*int32)(unsafe.Add(a, uint32((Q8^lt)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	bR = 8
	vI = Q9 ^ int32(uint32(lt)>>(uint(bR)%32))
	Ra = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+1))))
	Rb = *(*int32)(unsafe.Add(a, uint32((Ra^vI)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vJ = int32(uint32(vI)>>(uint(bR)%32)) ^ Rb
	Rc = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+cm))))
	Rd = *(*int32)(unsafe.Add(a, uint32((Rc^vJ)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vK = int32(uint32(vJ)>>(uint(bR)%32)) ^ Rd
	Re = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+3))))
	Rf = *(*int32)(unsafe.Add(a, uint32((Re^vK)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vL = int32(uint32(vK)>>(uint(bR)%32)) ^ Rf
	Rg = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+4))))
	Rh = *(*int32)(unsafe.Add(a, uint32((Rg^vL)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vM = int32(uint32(vL)>>(uint(bR)%32)) ^ Rh
	Ri = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+5))))
	Rj = *(*int32)(unsafe.Add(a, uint32((Ri^vM)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vN = int32(uint32(vM)>>(uint(bR)%32)) ^ Rj
	Rk = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+6))))
	Rl = *(*int32)(unsafe.Add(a, uint32((Rk^vN)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vO = int32(uint32(vN)>>(uint(bR)%32)) ^ Rl
	vP = 7
	Rm = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+vP))))
	Rn = *(*int32)(unsafe.Add(a, uint32((Rm^vO)&cP<<(uint(cm)%32))+uint32(_consts[59])))
	vQ = int32(uint32(vO)>>(uint(bR)%32)) ^ Rn
	vR = bQ + bR
	lu = vH - bR
	if uint32(vP) < uint32(lu) {
		bQ = vR
		vH = lu
		lt = vQ
		goto f8
	}
	cQ = vR
	cR = lu
	hA = vQ
	goto f3
ex:
	RC = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	lB = et + RC
	if 65520 < uint32(lB) {
		goto f9
	}
	lC = lB
ga:
	vU = lC + eu
	vV = vU << 16
	if 65520 < uint32(vU) {
		goto gb
	}
	vW = vV
gc:
	l2 = vW | lC
	goto aN
f9:
	lC = lB - 65521
	goto ga
gb:
	vW = vV + 983040
	goto gc
ey:
	if 16 <= uint32(an) {
		goto gd
	}
	if an == 0 {
		fT = et
		lR = eu
		goto a2
	}
	wL = an & 3
	if wL == 0 {
		goto ge
	}
	wM = an
	lL = aI
	wN = et
	wO = eu
	wP = wL
gf:
	lM = 1
	wQ = lL + lM
	wR = wM - lM
	R9 = int32(*(*uint8)(unsafe.Add(a, uint32(lL))))
	lN = wN + R9
	wS = lN + wO
	wT = wP - lM
	if wT != 0 {
		wM = wR
		lL = wQ
		wN = lN
		wO = wS
		wP = wT
		goto gf
	}
	wU = wR
	wV = wQ
	lO = lN
	lP = wS
gg:
	if uint32(an) < 4 {
		fT = lO
		lR = lP
		goto a2
	}
	wW = wU
	ew = wV
	wX = lO
	wY = lP
gh:
	Sa = int32(*(*uint8)(unsafe.Add(a, uint32(ew))))
	wZ = wX + Sa
	Sb = int32(*(*uint8)(unsafe.Add(a, uint32(ew+1))))
	w0 = wZ + Sb
	Sc = int32(*(*uint8)(unsafe.Add(a, uint32(ew+2))))
	w1 = w0 + Sc
	Sd = int32(*(*uint8)(unsafe.Add(a, uint32(ew+3))))
	lQ = w1 + Sd
	w2 = lQ + (w1 + (w0 + (wY + wZ)))
	w3 = 4
	w4 = wW - w3
	if w4 != 0 {
		wW = w4
		ew = ew + w3
		wX = lQ
		wY = w2
		goto gh
	}
	fT = lQ
	lR = w2
a2:
	w5 = 65521
	Se = base.I32_rem_u_s(lR, w5)
	if 65520 < uint32(fT) {
		goto gi
	}
	w6 = fT
gj:
	l2 = Se<<16 | w6
	goto aN
a3:
	xt = xs<<16 | xr
	goto ez
K:
	xq = 65521
	Sk = base.I32_rem_u_s(lZ, xq)
	Sl = base.I32_rem_u_s(lY, xq)
	xr = Sl
	xs = Sk
	goto a3
a4:
	if uint32(fS) < 4 {
		lY = lV
		lZ = lW
		goto K
	}
	xh = xf
	ex = xg
	xi = lV
	xj = lW
gk:
	Sg = int32(*(*uint8)(unsafe.Add(a, uint32(ex))))
	xk = xi + Sg
	Sh = int32(*(*uint8)(unsafe.Add(a, uint32(ex+1))))
	xl = xk + Sh
	Si = int32(*(*uint8)(unsafe.Add(a, uint32(ex+2))))
	xm = xl + Si
	Sj = int32(*(*uint8)(unsafe.Add(a, uint32(ex+3))))
	lX = xm + Sj
	xn = lX + (xm + (xl + (xj + xk)))
	xo = 4
	xp = xh - xo
	if xp != 0 {
		xh = xp
		ex = ex + xo
		xi = lX
		xj = xn
		goto gk
	}
	lY = lX
	lZ = xn
	goto K
gl:
	w7 = fS
	lS = lI
	w8 = lJ
	w9 = lK
	xa = wK
gm:
	lT = 1
	xb = lS + lT
	xc = w7 - lT
	Sf = int32(*(*uint8)(unsafe.Add(a, uint32(lS))))
	lU = w8 + Sf
	xd = lU + w9
	xe = xa - lT
	if xe != 0 {
		w7 = xc
		lS = xb
		w8 = lU
		w9 = xd
		xa = xe
		goto gm
	}
	xf = xc
	xg = xb
	lV = lU
	lW = xd
	goto a4
gd:
	if 5552 <= uint32(an) {
		goto gn
	}
	wl = aI
	wm = an
	wn = et
	wo = eu
gp:
	aJ = wl
	wp = wm
	wq = wn
	wr = wo
gq:
	RT = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	ws = wq + RT
	RU = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+1))))
	wt = ws + RU
	RV = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+2))))
	wu = wt + RV
	RW = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+3))))
	wv = wu + RW
	RX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+4))))
	ww = wv + RX
	RY = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+5))))
	wx = ww + RY
	RZ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+6))))
	wy = wx + RZ
	R0 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+7))))
	wz = wy + R0
	R1 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+8))))
	wA = wz + R1
	R2 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+9))))
	wB = wA + R2
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+10))))
	wC = wB + R3
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+11))))
	wD = wC + R4
	R5 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+12))))
	wE = wD + R5
	R6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+13))))
	wF = wE + R6
	R7 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+14))))
	wG = wF + R7
	wH = 15
	R8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+wH))))
	hD = wG + R8
	lH = ws + wr + wt + wu + wv + ww + wx + wy + wz + wA + wB + wC + wD + wE + wF + wG + hD
	wI = 16
	wJ = aJ + wI
	hE = wp - wI
	if uint32(wH) < uint32(hE) {
		aJ = wJ
		wp = hE
		wq = hD
		wr = lH
		goto gq
	}
	if hE == 0 {
		lY = hD
		lZ = lH
		goto K
	}
	lI = wJ
	fS = hE
	lJ = hD
	lK = lH
gr:
	wK = fS & 3
	if wK != 0 {
		goto gl
	}
	xf = fS
	xg = lI
	lV = lJ
	lW = lK
	goto a4
gn:
	lD = aI
	vX = an
	vY = et
	vZ = eu
gs:
	v0 = vY
	v1 = vZ
	lE = 0
gt:
	a7 = lD + lE
	RD = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	v2 = v0 + RD
	RE = int32(*(*uint8)(unsafe.Add(a, uint32(a7+1))))
	v3 = v2 + RE
	RF = int32(*(*uint8)(unsafe.Add(a, uint32(a7+2))))
	v4 = v3 + RF
	RG = int32(*(*uint8)(unsafe.Add(a, uint32(a7+3))))
	v5 = v4 + RG
	RH = int32(*(*uint8)(unsafe.Add(a, uint32(a7+4))))
	v6 = v5 + RH
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(a7+5))))
	v7 = v6 + RI
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(a7+6))))
	v8 = v7 + RJ
	RK = int32(*(*uint8)(unsafe.Add(a, uint32(a7+7))))
	v9 = v8 + RK
	RL = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	wa = v9 + RL
	RM = int32(*(*uint8)(unsafe.Add(a, uint32(a7+9))))
	wb = wa + RM
	RN = int32(*(*uint8)(unsafe.Add(a, uint32(a7+10))))
	wc = wb + RN
	RO = int32(*(*uint8)(unsafe.Add(a, uint32(a7+11))))
	wd = wc + RO
	RP = int32(*(*uint8)(unsafe.Add(a, uint32(a7+12))))
	we = wd + RP
	RQ = int32(*(*uint8)(unsafe.Add(a, uint32(a7+13))))
	wf = we + RQ
	RR = int32(*(*uint8)(unsafe.Add(a, uint32(a7+14))))
	wg = wf + RR
	RS = int32(*(*uint8)(unsafe.Add(a, uint32(a7+15))))
	lF = wg + RS
	wh = v2 + v1 + v3 + v4 + v5 + v6 + v7 + v8 + v9 + wa + wb + wc + wd + we + wf + wg + lF
	wi = lE + 16
	if wi != 5552 {
		v0 = lF
		v1 = wh
		lE = wi
		goto gt
	}
	wj = 65521
	hB = base.I32_rem_u_s(wh, wj)
	hC = base.I32_rem_u_s(lF, wj)
	wk = 5552
	lG = lD + wk
	ev = vX - wk
	if 5551 < uint32(ev) {
		lD = lG
		vX = ev
		vY = hC
		vZ = hB
		goto gs
	}
	if ev == 0 {
		xr = hC
		xs = hB
		goto a3
	}
	if uint32(ev) < 16 {
		lI = lG
		fS = ev
		lJ = hC
		lK = hB
		goto gr
	}
	wl = lG
	wm = ev
	wn = hC
	wo = hB
	goto gp
ge:
	wU = an
	wV = aI
	lO = et
	lP = eu
	goto gg
gi:
	w6 = fT - w5
	goto gj
eB:
	xw = ck
	goto eC
dN:
	xF = 3
	xG = dz & xF
	if xG != xF {
		goto gu
	}
	mc = dz
gv:
	if uint32(dz) <= 15 {
		goto gw
	}
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 19
	goto dO
gu:
	ma = dz<<1 + 23306528
	xH = 0
gy:
	Sp = int32(*(*uint16)(unsafe.Add(a, uint32(ma))))
	xI = 1
	Sq = 0
	*(*uint16)(unsafe.Add(a, uint32(E+Sp<<(uint(xI)%32)))) = uint16(Sq)
	mb = xH + xI
	if xG^mb != 3 {
		ma = ma + 2
		xH = mb
		goto gy
	}
	mc = dz + mb
	goto gv
gw:
	ey = mc<<1 + 23306528
	xJ = mc - 19
gz:
	Sr = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	hF = 1
	hG = 0
	*(*uint16)(unsafe.Add(a, uint32(E+Sr<<(uint(hF)%32)))) = uint16(hG)
	Ss = int32(*(*uint16)(unsafe.Add(a, uint32(ey+2))))
	*(*uint16)(unsafe.Add(a, uint32(E+Ss<<(uint(hF)%32)))) = uint16(hG)
	xK = 4
	St = int32(*(*uint16)(unsafe.Add(a, uint32(ey+xK))))
	*(*uint16)(unsafe.Add(a, uint32(E+St<<(uint(hF)%32)))) = uint16(hG)
	Su = int32(*(*uint16)(unsafe.Add(a, uint32(ey+6))))
	*(*uint16)(unsafe.Add(a, uint32(E+Su<<(uint(hF)%32)))) = uint16(hG)
	xL = xJ + xK
	if xL != 0 {
		ey = ey + 8
		xJ = xL
		goto gz
	}
	goto gx
gA:
	if af != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16198
	zi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = zi
	mI = l6
	mJ = l7
	mK = l8
	mL = l9
	mM = md
	eD = zi
	goto aG
d:
	goto gA
a5:
	*(*int32)(unsafe.Add(a, uint32(am))) = zh
	af = 0
	goto d
dR:
	bl = 0
	SK = int32(*(*uint16)(unsafe.Add(a, uint32(u)+60)))
	if SK != 0 {
		goto gC
	}
	SL = int32(*(*uint16)(unsafe.Add(a, uint32(u)+58)))
	if SL != 0 {
		goto gD
	}
	SM = int32(*(*uint16)(unsafe.Add(a, uint32(u)+56)))
	if SM != 0 {
		goto gE
	}
	SN = int32(*(*uint16)(unsafe.Add(a, uint32(u)+54)))
	if SN != 0 {
		goto gF
	}
	SO = int32(*(*uint16)(unsafe.Add(a, uint32(u)+52)))
	if SO != 0 {
		goto gG
	}
	SP = int32(*(*uint16)(unsafe.Add(a, uint32(u)+50)))
	if SP != 0 {
		goto gH
	}
	SQ = int32(*(*uint16)(unsafe.Add(a, uint32(u)+48)))
	if SQ != 0 {
		goto gI
	}
	SR = int32(*(*uint16)(unsafe.Add(a, uint32(u)+46)))
	if SR != 0 {
		goto gJ
	}
	SS = int32(*(*uint16)(unsafe.Add(a, uint32(u)+44)))
	if SS != 0 {
		goto gK
	}
	ST = int32(*(*uint16)(unsafe.Add(a, uint32(u)+42)))
	if ST != 0 {
		goto gL
	}
	SU = int32(*(*uint16)(unsafe.Add(a, uint32(u)+40)))
	if SU != 0 {
		goto gM
	}
	SV = int32(*(*uint16)(unsafe.Add(a, uint32(u)+38)))
	if SV != 0 {
		goto gN
	}
	SW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+36)))
	if SW != 0 {
		goto gO
	}
	SX = int32(*(*uint16)(unsafe.Add(a, uint32(u)+34)))
	if SX != 0 {
		goto gP
	}
	mi = *(*int32)(unsafe.Add(a, uint32(z)))
	xX = 4
	*(*int32)(unsafe.Add(a, uint32(z))) = mi + xX
	xY = 320
	*(*uint16)(unsafe.Add(a, uint32(mi))) = uint16(xY)
	xZ = 0
	*(*uint16)(unsafe.Add(a, uint32(mi)+2)) = uint16(xZ)
	mj = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = mj + xX
	*(*uint16)(unsafe.Add(a, uint32(mj)+2)) = uint16(xZ)
	*(*uint16)(unsafe.Add(a, uint32(mj))) = uint16(xY)
	zh = 1
	goto a5
gC:
	aK = 14
	bm = bl
	goto i
gD:
	aK = 13
	bm = bl
	goto i
gE:
	aK = 12
	bm = bl
	goto i
gF:
	aK = 11
	bm = bl
	goto i
gG:
	aK = 10
	bm = bl
	goto i
gH:
	aK = 9
	bm = bl
	goto i
gI:
	aK = 8
	bm = bl
	goto i
gJ:
	aK = 7
	bm = bl
	goto i
gK:
	aK = 6
	bm = bl
	goto i
gL:
	aK = 5
	bm = bl
	goto i
gM:
	aK = 4
	bm = bl
	goto i
gN:
	aK = 3
	bm = bl
	goto i
gO:
	aK = 2
	bm = bl
	goto i
gP:
	mh = 1
	fU = mh
	mn = bl
	x2 = mh
	cn = mh
	x3 = 0
	goto dY
dS:
	mk = xV
	goto dT
dW:
	x1 = mk
	goto dX
dZ:
	yv = base.B2i32(yu != mn)
	goto d0
d2:
	mo = 1
	yK = u + yJ<<(uint(mo)%32)
	yL = int32(*(*uint16)(unsafe.Add(a, uint32(yK))))
	S0 = yL + mo
	*(*uint16)(unsafe.Add(a, uint32(yK))) = uint16(S0)
	*(*uint16)(unsafe.Add(a, uint32(O+yL<<(uint(mo)%32)))) = uint16(hL)
	goto d3
d4:
	hM = 1
	yN = u + yM<<(uint(hM)%32)
	yO = int32(*(*uint16)(unsafe.Add(a, uint32(yN))))
	S1 = yO + hM
	*(*uint16)(unsafe.Add(a, uint32(yN))) = uint16(S1)
	S2 = hL + hM
	*(*uint16)(unsafe.Add(a, uint32(O+yO<<(uint(hM)%32)))) = uint16(S2)
	goto d5
d9:
	if 9 < uint32(cn) {
		af = 1
		goto d
	}
	eB = bE
	hO = 23306704
	hP = 23306768
	hQ = bE
	hR = 1
	goto F
d8:
	if 9 < uint32(cn) {
		af = 1
		goto d
	}
	eB = 257
	hO = 23306576
	hP = 23306640
	hQ = 1
	hR = bE
	goto F
d7:
	eB = 20
	hO = bE
	hP = bE
	hQ = bE
	hR = bE
	goto F
gQ:
	if dB != 0 {
		goto gR
	}
gS:
	Te = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Te + mr<<2
	zh = cn
	goto a5
eb:
	mt = 0
	mu = 96
	goto aJ
ee:
	dB = (eC-my)&fW + eC
	goto ef
eg:
	if fU == dA {
		goto gQ
	}
	y6 = 1
	S8 = int32(*(*uint16)(unsafe.Add(a, uint32(O+hV<<(uint(y6)%32)))))
	S9 = int32(*(*uint16)(unsafe.Add(a, uint32(E+S8<<(uint(y6)%32)))))
	co = S9
	goto eh
ei:
	fY = fV
	goto ej
ek:
	mA = co
	y9 = y8
	mB = ez + -32 + co<<1
gT:
	Ta = int32(*(*uint16)(unsafe.Add(a, uint32(mB))))
	za = y9 - Ta
	if 0 < za {
		goto gU
	}
	mC = mA - fY
gV:
	zd = int32(1) << (uint(mC) % 32)
	mD = mC
	goto el
gU:
	zb = 1
	zc = mA + zb
	if uint32(zc) < uint32(fU) {
		mA = zc
		y9 = za << (uint(zb) % 32)
		mB = mB + 2
		goto gT
	}
	mC = fU - fY
	goto gV
gR:
	mH = hS + dB<<2
	Tc = 0
	*(*uint16)(unsafe.Add(a, uint32(mH)+2)) = uint16(Tc)
	*(*uint8)(unsafe.Add(a, uint32(mH)+1)) = uint8(mw)
	Td = 64
	*(*uint8)(unsafe.Add(a, uint32(mH))) = uint8(Td)
	goto gS
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8482868
	Tf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Tf
	q = l6
	r = l7
	s = l8
	t = l9
	P = af
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
da:
	zj = -1
	Th = *(*int32)(unsafe.Add(a, uint32(b)+88))
	zk = int32(int64(zj<<(uint(Th)%32)) ^ int64(zj))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fZ = mI
	hW = mJ
	f0 = mK
	eE = mL
	cq = mM
gW:
	zl = f0 & zk
	zm = int32(*(*uint8)(unsafe.Add(a, uint32(mO+zl<<2)+1)))
	if uint32(zm) <= uint32(fZ) {
		goto gX
	}
	if eE == 0 {
		H3 = f0
		goto az
	}
	hX = fZ
	hY = hW
	zn = f0
	mP = 1 - eE
gY:
	zo = hX + 8
	Ti = int32(*(*uint8)(unsafe.Add(a, uint32(hY))))
	hZ = int32(int64(Ti<<(uint(hX)%32)) + int64(zn))
	zp = hZ & zk
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(mO+zp<<2)+1)))
	if uint32(zo) < uint32(zq) {
		goto gZ
	}
	cU = hY + 1
	cV = hZ
	cW = 0 - mP
	bL = zo
	bF = zq
	zs = zp
g0:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(mO+zs<<2)+2)))
	if uint32(mR) <= 15 {
		goto g1
	}
	switch mR - 16 {
	case 0:
		goto g2
	case 1:
		goto g3
	default:
	}
	zP = bF + 7
	if uint32(bL) < uint32(zP) {
		goto g4
	}
	zU = cU
	zV = cV
	zW = cW
	zX = bL
g5:
	zY = 7
	zZ = int32(uint32(zV) >> (uint(bF) % 32))
	z0 = zX - bF - zY
	z1 = zU
	z2 = int32(uint32(zZ) >> (uint(zY) % 32))
	z3 = zW
	z4 = zZ&127 + 11
g6:
	m5 = z0
	m6 = z1
	m7 = z2
	m8 = z3
	eF = z4
	eG = 0
g7:
	if uint32(mN) < uint32(cq+eF) {
		goto cA
	}
	m9 = eF & 3
	if m9 == 0 {
		goto g8
	}
	na = E + cq<<1
	z5 = m9
g9:
	*(*uint16)(unsafe.Add(a, uint32(na))) = uint16(eG)
	z6 = z5 - 1
	if z6 != 0 {
		na = na + 2
		z5 = z6
		goto g9
	}
	z7 = eF & 252
	h6 = m9 + cq
ha:
	if 4 <= uint32(eF) {
		goto hb
	}
	nb = h6
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = nb
	nc = m5
	nd = m6
	ne = m7
	nf = m8
	ng = nb
hd:
	if uint32(ng) < uint32(mN) {
		fZ = nc
		hW = nd
		f0 = ne
		eE = nf
		cq = ng
		goto gW
	}
	eI = nc
	eJ = nd
	eK = ne
	eL = nf
	goto db
gX:
	cU = hW
	cV = f0
	cW = eE
	bL = fZ
	bF = zm
	zs = zl
	goto g0
gZ:
	mQ = 1
	zr = mP + mQ
	if zr != mQ {
		hX = hX + 8
		hY = hY + mQ
		zn = hZ
		mP = zr
		goto gY
	}
	H3 = hZ
	goto az
g1:
	zt = 1
	zu = cq + zt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = zu
	*(*uint16)(unsafe.Add(a, uint32(E+cq<<(uint(zt)%32)))) = uint16(mR)
	nc = bL - bF
	nd = cU
	ne = int32(uint32(cV) >> (uint(bF) % 32))
	nf = cW
	ng = zu
	goto hd
g3:
	zF = bF + 3
	if uint32(bL) < uint32(zF) {
		goto he
	}
	zK = cU
	zL = cV
	zM = cW
	zN = bL
hf:
	m1 = 3
	zO = int32(uint32(zL) >> (uint(bF) % 32))
	z0 = zN - bF - m1
	z1 = zK
	z2 = int32(uint32(zO) >> (uint(m1) % 32))
	z3 = zM
	z4 = zO&7 + m1
	goto g6
g2:
	zv = bF + 2
	if uint32(bL) < uint32(zv) {
		goto hg
	}
	mV = cU
	zA = cV
	mW = cW
	zB = bL
hh:
	zC = zB - bF
	mX = int32(uint32(zA) >> (uint(bF) % 32))
	if cq == 0 {
		goto hi
	}
	zD = 2
	zE = 3
	Tl = int32(*(*uint16)(unsafe.Add(a, uint32(a6+cq<<1))))
	m5 = zC - zD
	m6 = mV
	m7 = int32(uint32(mX) >> (uint(zD) % 32))
	m8 = mW
	eF = mX&zE + zE
	eG = Tl
	goto g7
hg:
	h0 = cU
	mS = cV
	mT = cW
	h1 = bL
hj:
	if mT == 0 {
		qB = h0
		qC = mS
		qD = h1
		goto D
	}
	zw = 1
	zx = mT - zw
	Tj = int32(*(*uint8)(unsafe.Add(a, uint32(h0))))
	zy = int32(int64(Tj<<(uint(h1)%32)) + int64(mS))
	zz = h0 + zw
	mU = h1 + 8
	if uint32(mU) < uint32(zv) {
		h0 = zz
		mS = zy
		mT = zx
		h1 = mU
		goto hj
	}
	mV = zz
	zA = zy
	mW = zx
	zB = mU
	goto hh
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8495768
	Tk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Tk
	q = zC
	r = mV
	s = mX
	t = mW
	P = eD
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
he:
	h2 = cU
	mY = cV
	mZ = cW
	h3 = bL
hk:
	if mZ == 0 {
		qB = h2
		qC = mY
		qD = h3
		goto D
	}
	zG = 1
	zH = mZ - zG
	Tm = int32(*(*uint8)(unsafe.Add(a, uint32(h2))))
	zI = int32(int64(Tm<<(uint(h3)%32)) + int64(mY))
	zJ = h2 + zG
	m0 = h3 + 8
	if uint32(m0) < uint32(zF) {
		h2 = zJ
		mY = zI
		mZ = zH
		h3 = m0
		goto hk
	}
	zK = zJ
	zL = zI
	zM = zH
	zN = m0
	goto hf
g4:
	h4 = cU
	m2 = cV
	m3 = cW
	h5 = bL
hl:
	if m3 == 0 {
		qB = h4
		qC = m2
		qD = h5
		goto D
	}
	zQ = 1
	zR = m3 - zQ
	Tn = int32(*(*uint8)(unsafe.Add(a, uint32(h4))))
	zS = int32(int64(Tn<<(uint(h5)%32)) + int64(m2))
	zT = h4 + zQ
	m4 = h5 + 8
	if uint32(m4) < uint32(zP) {
		h4 = zT
		m2 = zS
		m3 = zR
		h5 = m4
		goto hl
	}
	zU = zT
	zV = zS
	zW = zR
	zX = m4
	goto g5
g8:
	z7 = eF
	h6 = cq
	goto ha
hb:
	eH = b + h6<<1
	z8 = z7
	z9 = h6
hm:
	*(*uint16)(unsafe.Add(a, uint32(eH+122))) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(eH+120))) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(eH+118))) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(eH+116))) = uint16(eG)
	Aa = 4
	Ab = z9 + Aa
	Ac = z8 - Aa
	if Ac != 0 {
		eH = eH + 8
		z8 = Ac
		z9 = Ab
		goto hm
	}
	nb = Ab
	goto hc
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8723684
	Tp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Tp
	q = eI
	r = eJ
	s = eK
	t = eL
	P = eD
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
a6:
	a9 = -1
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+34)))
	if 2 < uint32(h9) {
		ag = a9
		goto e
	}
	Ay = int32(*(*uint16)(unsafe.Add(a, uint32(v)+36)))
	Az = (4-h9<<1)&65534 - Ay
	if Az < 0 {
		ag = a9
		goto e
	}
	AA = int32(*(*uint16)(unsafe.Add(a, uint32(v)+38)))
	AB = Az<<1 - AA
	if AB < 0 {
		ag = a9
		goto e
	}
	AC = int32(*(*uint16)(unsafe.Add(a, uint32(v)+40)))
	AD = AB<<1 - AC
	if AD < 0 {
		ag = a9
		goto e
	}
	AE = int32(*(*uint16)(unsafe.Add(a, uint32(v)+42)))
	AF = AD<<1 - AE
	if AF < 0 {
		ag = a9
		goto e
	}
	AG = int32(*(*uint16)(unsafe.Add(a, uint32(v)+44)))
	AH = AF<<1 - AG
	if AH < 0 {
		ag = a9
		goto e
	}
	AI = int32(*(*uint16)(unsafe.Add(a, uint32(v)+46)))
	AJ = AH<<1 - AI
	if AJ < 0 {
		ag = a9
		goto e
	}
	AK = int32(*(*uint16)(unsafe.Add(a, uint32(v)+48)))
	AL = AJ<<1 - AK
	if AL < 0 {
		ag = a9
		goto e
	}
	AM = int32(*(*uint16)(unsafe.Add(a, uint32(v)+50)))
	AN = AL<<1 - AM
	if AN < 0 {
		ag = a9
		goto e
	}
	AO = int32(*(*uint16)(unsafe.Add(a, uint32(v)+52)))
	AP = AN<<1 - AO
	if AP < 0 {
		ag = a9
		goto e
	}
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(v)+54)))
	AR = AP<<1 - AQ
	if AR < 0 {
		ag = a9
		goto e
	}
	AS = int32(*(*uint16)(unsafe.Add(a, uint32(v)+56)))
	AT = AR<<1 - AS
	if AT < 0 {
		ag = a9
		goto e
	}
	AU = int32(*(*uint16)(unsafe.Add(a, uint32(v)+58)))
	AV = AT<<1 - AU
	if AV < 0 {
		ag = a9
		goto e
	}
	AW = int32(*(*uint16)(unsafe.Add(a, uint32(v)+60)))
	AX = AV<<1 - AW
	if AX < 0 {
		ag = a9
		goto e
	}
	AY = AX << 1
	if uint32(AY) < uint32(nq) {
		ag = a9
		goto e
	}
	if 0|Ax != 0 {
		goto hn
	}
	AZ = 0
ho:
	if AZ != 0 {
		ag = a9
		goto e
	}
	ia = 0
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(ia)
	*(*uint16)(unsafe.Add(a, uint32(v)+4)) = uint16(h9)
	A0 = h9 + Ay
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(A0)
	A1 = A0 + AA
	*(*uint16)(unsafe.Add(a, uint32(v)+8)) = uint16(A1)
	A2 = A1 + AC
	*(*uint16)(unsafe.Add(a, uint32(v)+10)) = uint16(A2)
	A3 = A2 + AE
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(A3)
	A4 = A3 + AG
	*(*uint16)(unsafe.Add(a, uint32(v)+14)) = uint16(A4)
	A5 = A4 + AI
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(A5)
	A6 = A5 + AK
	*(*uint16)(unsafe.Add(a, uint32(v)+18)) = uint16(A6)
	A7 = A6 + AM
	*(*uint16)(unsafe.Add(a, uint32(v)+20)) = uint16(A7)
	A8 = A7 + AO
	*(*uint16)(unsafe.Add(a, uint32(v)+22)) = uint16(A8)
	A9 = A8 + AQ
	*(*uint16)(unsafe.Add(a, uint32(v)+24)) = uint16(A9)
	Ba = A9 + AS
	*(*uint16)(unsafe.Add(a, uint32(v)+26)) = uint16(Ba)
	Bb = Ba + AU
	*(*uint16)(unsafe.Add(a, uint32(v)+28)) = uint16(Bb)
	TV = Bb + AW
	*(*uint16)(unsafe.Add(a, uint32(v)+30)) = uint16(TV)
	if cp == ia {
		goto L
	}
	if cp != 1 {
		goto hp
	}
	nt = ia
hq:
	Bi = int32(*(*uint16)(unsafe.Add(a, uint32(E+nt<<1))))
	if Bi == 0 {
		goto L
	}
	nu = 1
	Bj = v + Bi<<(uint(nu)%32)
	Bk = int32(*(*uint16)(unsafe.Add(a, uint32(Bj))))
	TZ = Bk + nu
	*(*uint16)(unsafe.Add(a, uint32(Bj))) = uint16(TZ)
	*(*uint16)(unsafe.Add(a, uint32(O+Bk<<(uint(nu)%32)))) = uint16(nt)
L:
	bG = 0
	switch int32(1) {
	case 0:
		goto hr
	case 1:
		goto hs
	case 2:
		goto ht
	default:
		eO = bG
		ie = bG
		ig = bG
		ih = bG
		ii = bG
	}
M:
	Bl = 1
	Bm = Bl << (uint(cr) % 32)
	T0 = *(*int32)(unsafe.Add(a, uint32(z)))
	nv = 0
	Bn = nv
	Bo = Aw
	Bp = cr
	f2 = nv
	Bq = nv
	ij = T0
	nw = Bm
	Br = -1
hu:
	nx = int32(1) << (uint(Bp) % 32)
	f3 = Bn
	dC = Bo
	ik = Bq
a7:
	Bs = 1
	il = int32(*(*uint16)(unsafe.Add(a, uint32(O+ik<<(uint(Bs)%32)))))
	if uint32(il+Bs) < uint32(eO) {
		ny = il
		nz = 0
		goto a8
	}
	if uint32(il) < uint32(eO) {
		goto hv
	}
	Bt = (il - eO) << 1
	T1 = int32(*(*uint16)(unsafe.Add(a, uint32(ie+Bt))))
	T2 = int32(*(*uint8)(unsafe.Add(a, uint32(Bt+ig))))
	ny = T1
	nz = T2
a8:
	nA = 2
	nB = dC - f2
	nC = int32(-1) << (uint(nB) % 32)
	f4 = ij + (int32(uint32(f3)>>(uint(f2)%32))<<(uint(nA)%32) + int32(int64(nx)+int64(nC))<<(uint(nA)%32))
	Bu = nx
hw:
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(nz)
	*(*uint16)(unsafe.Add(a, uint32(f4+2))) = uint16(ny)
	*(*uint8)(unsafe.Add(a, uint32(f4+1))) = uint8(nB)
	Bv = int32(int64(nC) + int64(Bu))
	if Bv != 0 {
		f4 = f4 + nC<<(uint(nA)%32)
		Bu = Bv
		goto hw
	}
	Bw = 1
	eP = Bw << (uint(dC-Bw) % 32)
hx:
	if eP&f3 != 0 {
		eP = int32(uint32(eP) >> 1)
		goto hx
	}
	nD = 1
	Bx = eM + -32 + dC<<(uint(nD)%32)
	T3 = int32(*(*uint16)(unsafe.Add(a, uint32(Bx))))
	By = T3 - nD
	*(*uint16)(unsafe.Add(a, uint32(Bx))) = uint16(By)
	if eP != 0 {
		goto hy
	}
	dD = 0
hz:
	im = ik + 1
	if By&65535 == 0 {
		goto hA
	}
	cs = dC
hB:
	if uint32(cs) <= uint32(cr) {
		f3 = dD
		dC = cs
		ik = im
		goto a7
	}
	nE = dD & (Bm - Bl)
	if nE == Br {
		f3 = dD
		dC = cs
		ik = im
		goto a7
	}
	if f2 != 0 {
		goto hC
	}
	f5 = cr
hD:
	BA = cs - f5
	BB = int32(1) << (uint(BA) % 32)
	if uint32(cs) < uint32(f1) {
		goto hE
	}
	BG = BB
	nI = BA
hF:
	BH = 1
	nJ = BG + nw
	if ih&base.B2i32(852 < uint32(nJ)) != 0 {
		ag = BH
		goto e
	}
	if ii&base.B2i32(592 < uint32(nJ)) != 0 {
		ag = BH
		goto e
	}
	BI = *(*int32)(unsafe.Add(a, uint32(z)))
	nK = 2
	nL = BI + nE<<(uint(nK)%32)
	*(*uint8)(unsafe.Add(a, uint32(nL)+1)) = uint8(cr)
	*(*uint8)(unsafe.Add(a, uint32(nL))) = uint8(nI)
	BJ = ij + nx<<(uint(nK)%32)
	T7 = int32(uint32(BJ-BI) >> (uint(nK) % 32))
	*(*uint16)(unsafe.Add(a, uint32(nL)+2)) = uint16(T7)
	Bn = dD
	Bo = cs
	Bp = nI
	f2 = f5
	Bq = im
	ij = BJ
	nw = nJ
	Br = nE
	goto hu
g:
	if uint32(bd) < uint32(aL) {
		goto hG
	}
	nn = aL
hH:
	no = eM + -32 | 2
	np = 1
hI:
	TU = int32(*(*uint16)(unsafe.Add(a, uint32(no))))
	if TU != 0 {
		h8 = np
		goto hJ
	}
	Au = np + 1
	if aL != Au {
		no = no + 2
		np = Au
		goto hI
	}
	h8 = aL
hJ:
	if uint32(h8) < uint32(nn) {
		goto hK
	}
	Av = h8
hL:
	f1 = aL
	nq = bp
	Aw = h8
	cr = Av
	Ax = 1
	goto a6
dd:
	Ae = cp & 3
	if 4 <= uint32(cp) {
		goto hM
	}
	Al = Ad
hN:
	ni = E + Al<<1
	Am = Ae
hO:
	TC = int32(*(*uint16)(unsafe.Add(a, uint32(ni))))
	nj = 1
	An = eM + -32 + TC<<(uint(nj)%32)
	TD = int32(*(*uint16)(unsafe.Add(a, uint32(An))))
	TE = TD + nj
	*(*uint16)(unsafe.Add(a, uint32(An))) = uint16(TE)
	Ao = Am - nj
	if Ao != 0 {
		ni = ni + 2
		Am = Ao
		goto hO
	}
hP:
	Ap = *(*int32)(unsafe.Add(a, uint32(am)))
	Aq = int32(*(*uint16)(unsafe.Add(a, uint32(v)+62)))
	if Aq == 0 {
		bn = Ap
		goto de
	}
	bd = Ap
	aL = 15
	bp = Aq
	goto g
hM:
	eN = E
	Af = Ad
hQ:
	h7 = eM + -32
	Tq = int32(*(*uint16)(unsafe.Add(a, uint32(eN))))
	cX = 1
	Ag = h7 + Tq<<(uint(cX)%32)
	Tr = int32(*(*uint16)(unsafe.Add(a, uint32(Ag))))
	Ts = Tr + cX
	*(*uint16)(unsafe.Add(a, uint32(Ag))) = uint16(Ts)
	Tt = int32(*(*uint16)(unsafe.Add(a, uint32(eN+2))))
	Ah = h7 + Tt<<(uint(cX)%32)
	Tu = int32(*(*uint16)(unsafe.Add(a, uint32(Ah))))
	Tv = Tu + cX
	*(*uint16)(unsafe.Add(a, uint32(Ah))) = uint16(Tv)
	Ai = 4
	Tw = int32(*(*uint16)(unsafe.Add(a, uint32(eN+Ai))))
	Aj = h7 + Tw<<(uint(cX)%32)
	Tx = int32(*(*uint16)(unsafe.Add(a, uint32(Aj))))
	Ty = Tx + cX
	*(*uint16)(unsafe.Add(a, uint32(Aj))) = uint16(Ty)
	Tz = int32(*(*uint16)(unsafe.Add(a, uint32(eN+6))))
	Ak = h7 + Tz<<(uint(cX)%32)
	TA = int32(*(*uint16)(unsafe.Add(a, uint32(Ak))))
	TB = TA + cX
	*(*uint16)(unsafe.Add(a, uint32(Ak))) = uint16(TB)
	nh = Af + Ai
	if cp&-4 != nh {
		eN = eN + 8
		Af = nh
		goto hQ
	}
	if Ae == 0 {
		goto hP
	}
	Al = nh
	goto hN
df:
	bd = bn
	aL = 14
	bp = bo
	goto g
dg:
	bd = bn
	aL = 13
	bp = bo
	goto g
dh:
	bd = bn
	aL = 12
	bp = bo
	goto g
di:
	bd = bn
	aL = 11
	bp = bo
	goto g
dj:
	bd = bn
	aL = 10
	bp = bo
	goto g
dk:
	bd = bn
	aL = 9
	bp = bo
	goto g
dl:
	bd = bn
	aL = 8
	bp = bo
	goto g
dm:
	bd = bn
	aL = 7
	bp = bo
	goto g
dn:
	bd = bn
	aL = 6
	bp = bo
	goto g
do:
	bd = bn
	aL = 5
	bp = bo
	goto g
dp:
	bd = bn
	aL = 4
	bp = bo
	goto g
dq:
	bd = bn
	aL = 3
	bp = bo
	goto g
dr:
	bd = bn
	aL = 2
	bp = bo
	goto g
ds:
	nk = 1
	f1 = nk
	nq = bo
	Aw = nk
	cr = nk
	Ax = 0
	goto a6
hG:
	nn = bd
	goto hH
hK:
	Av = nn
	goto hL
hn:
	AZ = base.B2i32(AY != nq)
	goto ho
hp:
	ib = E
	ic = ia
hR:
	Bc = int32(*(*uint16)(unsafe.Add(a, uint32(ib))))
	if Bc != 0 {
		goto hS
	}
hT:
	Bf = int32(*(*uint16)(unsafe.Add(a, uint32(ib+2))))
	if Bf != 0 {
		goto hU
	}
hV:
	ns = ic + 2
	if cp&-2 != ns {
		ib = ib + 4
		ic = ns
		goto hR
	}
	if cp&1 == 0 {
		goto L
	}
	nt = ns
	goto hq
hS:
	nr = 1
	Bd = v + Bc<<(uint(nr)%32)
	Be = int32(*(*uint16)(unsafe.Add(a, uint32(Bd))))
	TW = Be + nr
	*(*uint16)(unsafe.Add(a, uint32(Bd))) = uint16(TW)
	*(*uint16)(unsafe.Add(a, uint32(O+Be<<(uint(nr)%32)))) = uint16(ic)
	goto hT
hU:
	id = 1
	Bg = v + Bf<<(uint(id)%32)
	Bh = int32(*(*uint16)(unsafe.Add(a, uint32(Bg))))
	TX = Bh + id
	*(*uint16)(unsafe.Add(a, uint32(Bg))) = uint16(TX)
	TY = ic + id
	*(*uint16)(unsafe.Add(a, uint32(O+Bh<<(uint(id)%32)))) = uint16(TY)
	goto hV
ht:
	if 9 < uint32(cr) {
		ag = 1
		goto e
	}
	eO = bG
	ie = 23306704
	ig = 23306768
	ih = bG
	ii = 1
	goto M
hs:
	if 9 < uint32(cr) {
		ag = 1
		goto e
	}
	eO = 257
	ie = 23306576
	ig = 23306640
	ih = 1
	ii = bG
	goto M
hr:
	eO = 20
	ie = bG
	ig = bG
	ih = bG
	ii = bG
	goto M
hW:
	if dD != 0 {
		goto hX
	}
hY:
	Ua = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Ua + nw<<2
	BK = cr
	goto dt
hv:
	ny = 0
	nz = 96
	goto a8
hy:
	dD = (eP-nD)&f3 + eP
	goto hz
hA:
	if f1 == dC {
		goto hW
	}
	Bz = 1
	T4 = int32(*(*uint16)(unsafe.Add(a, uint32(O+im<<(uint(Bz)%32)))))
	T5 = int32(*(*uint16)(unsafe.Add(a, uint32(E+T4<<(uint(Bz)%32)))))
	cs = T5
	goto hB
hC:
	f5 = f2
	goto hD
hE:
	nF = cs
	BC = BB
	nG = eM + -32 + cs<<1
hZ:
	T6 = int32(*(*uint16)(unsafe.Add(a, uint32(nG))))
	BD = BC - T6
	if 0 < BD {
		goto h0
	}
	nH = nF - f5
h1:
	BG = int32(1) << (uint(nH) % 32)
	nI = nH
	goto hF
h0:
	BE = 1
	BF = nF + BE
	if uint32(BF) < uint32(f1) {
		nF = BF
		BC = BD << (uint(BE) % 32)
		nG = nG + 2
		goto hZ
	}
	nH = f1 - f5
	goto h1
hX:
	nM = ij + dD<<2
	T8 = 0
	*(*uint16)(unsafe.Add(a, uint32(nM)+2)) = uint16(T8)
	*(*uint8)(unsafe.Add(a, uint32(nM)+1)) = uint8(nB)
	T9 = 64
	*(*uint8)(unsafe.Add(a, uint32(nM))) = uint8(T9)
	goto hY
du:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8482840
	Ub = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Ub
	q = eI
	r = eJ
	s = eK
	t = eL
	P = ag
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
a9:
	ba = -1
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(w)+34)))
	if 2 < uint32(ip) {
		ah = ba
		goto f
	}
	B6 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+36)))
	B7 = (4-ip<<1)&65534 - B6
	if B7 < 0 {
		ah = ba
		goto f
	}
	B8 = int32(*(*uint16)(unsafe.Add(a, uint32(w)+38)))
	B9 = B7<<1 - B8
	if B9 < 0 {
		ah = ba
		goto f
	}
	Ca = int32(*(*uint16)(unsafe.Add(a, uint32(w)+40)))
	Cb = B9<<1 - Ca
	if Cb < 0 {
		ah = ba
		goto f
	}
	Cc = int32(*(*uint16)(unsafe.Add(a, uint32(w)+42)))
	Cd = Cb<<1 - Cc
	if Cd < 0 {
		ah = ba
		goto f
	}
	Ce = int32(*(*uint16)(unsafe.Add(a, uint32(w)+44)))
	Cf = Cd<<1 - Ce
	if Cf < 0 {
		ah = ba
		goto f
	}
	Cg = int32(*(*uint16)(unsafe.Add(a, uint32(w)+46)))
	Ch = Cf<<1 - Cg
	if Ch < 0 {
		ah = ba
		goto f
	}
	Ci = int32(*(*uint16)(unsafe.Add(a, uint32(w)+48)))
	Cj = Ch<<1 - Ci
	if Cj < 0 {
		ah = ba
		goto f
	}
	Ck = int32(*(*uint16)(unsafe.Add(a, uint32(w)+50)))
	Cl = Cj<<1 - Ck
	if Cl < 0 {
		ah = ba
		goto f
	}
	Cm = int32(*(*uint16)(unsafe.Add(a, uint32(w)+52)))
	Cn = Cl<<1 - Cm
	if Cn < 0 {
		ah = ba
		goto f
	}
	Co = int32(*(*uint16)(unsafe.Add(a, uint32(w)+54)))
	Cp = Cn<<1 - Co
	if Cp < 0 {
		ah = ba
		goto f
	}
	Cq = int32(*(*uint16)(unsafe.Add(a, uint32(w)+56)))
	Cr = Cp<<1 - Cq
	if Cr < 0 {
		ah = ba
		goto f
	}
	Cs = int32(*(*uint16)(unsafe.Add(a, uint32(w)+58)))
	Ct = Cr<<1 - Cs
	if Ct < 0 {
		ah = ba
		goto f
	}
	Cu = int32(*(*uint16)(unsafe.Add(a, uint32(w)+60)))
	Cv = Ct<<1 - Cu
	if Cv < 0 {
		ah = ba
		goto f
	}
	Cw = Cv << 1
	if uint32(Cw) < uint32(nW) {
		ah = ba
		goto f
	}
	if 0|B5 != 0 {
		goto h2
	}
	Cx = 0
h3:
	if Cx != 0 {
		ah = ba
		goto f
	}
	iq = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+2)) = uint16(iq)
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(ip)
	Cy = ip + B6
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(Cy)
	Cz = Cy + B8
	*(*uint16)(unsafe.Add(a, uint32(w)+8)) = uint16(Cz)
	CA = Cz + Ca
	*(*uint16)(unsafe.Add(a, uint32(w)+10)) = uint16(CA)
	CB = CA + Cc
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(CB)
	CC = CB + Ce
	*(*uint16)(unsafe.Add(a, uint32(w)+14)) = uint16(CC)
	CD = CC + Cg
	*(*uint16)(unsafe.Add(a, uint32(w)+16)) = uint16(CD)
	CE = CD + Ci
	*(*uint16)(unsafe.Add(a, uint32(w)+18)) = uint16(CE)
	CF = CE + Ck
	*(*uint16)(unsafe.Add(a, uint32(w)+20)) = uint16(CF)
	CG = CF + Cm
	*(*uint16)(unsafe.Add(a, uint32(w)+22)) = uint16(CG)
	CH = CG + Co
	*(*uint16)(unsafe.Add(a, uint32(w)+24)) = uint16(CH)
	CI = CH + Cq
	*(*uint16)(unsafe.Add(a, uint32(w)+26)) = uint16(CI)
	CJ = CI + Cs
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(CJ)
	UJ = CJ + Cu
	*(*uint16)(unsafe.Add(a, uint32(w)+30)) = uint16(UJ)
	if cY == iq {
		goto N
	}
	if cY != 1 {
		goto h4
	}
	nZ = iq
h5:
	CQ = int32(*(*uint16)(unsafe.Add(a, uint32(f6+nZ<<1))))
	if CQ == 0 {
		goto N
	}
	n0 = 1
	CR = w + CQ<<(uint(n0)%32)
	CS = int32(*(*uint16)(unsafe.Add(a, uint32(CR))))
	UN = CS + n0
	*(*uint16)(unsafe.Add(a, uint32(CR))) = uint16(UN)
	*(*uint16)(unsafe.Add(a, uint32(O+CS<<(uint(n0)%32)))) = uint16(nZ)
N:
	bH = 0
	switch int32(2) {
	case 0:
		goto h6
	case 1:
		goto h7
	case 2:
		goto h8
	default:
		eS = bH
		iu = bH
		iv = bH
		iw = bH
		ix = bH
	}
O:
	CT = 1
	CU = CT << (uint(ct) % 32)
	UO = *(*int32)(unsafe.Add(a, uint32(z)))
	n1 = 0
	CV = n1
	CW = B4
	CX = ct
	f8 = n1
	CY = n1
	iy = UO
	n2 = CU
	CZ = -1
h9:
	n3 = int32(1) << (uint(CX) % 32)
	f9 = CV
	dE = CW
	iz = CY
ba:
	C0 = 1
	iA = int32(*(*uint16)(unsafe.Add(a, uint32(O+iz<<(uint(C0)%32)))))
	if uint32(iA+C0) < uint32(eS) {
		n4 = iA
		n5 = 0
		goto bb
	}
	if uint32(iA) < uint32(eS) {
		goto ia
	}
	C1 = (iA - eS) << 1
	UP = int32(*(*uint16)(unsafe.Add(a, uint32(iu+C1))))
	UQ = int32(*(*uint8)(unsafe.Add(a, uint32(C1+iv))))
	n4 = UP
	n5 = UQ
bb:
	n6 = 2
	n7 = dE - f8
	n8 = int32(-1) << (uint(n7) % 32)
	ga = iy + (int32(uint32(f9)>>(uint(f8)%32))<<(uint(n6)%32) + int32(int64(n3)+int64(n8))<<(uint(n6)%32))
	C2 = n3
ib:
	*(*uint8)(unsafe.Add(a, uint32(ga))) = uint8(n5)
	*(*uint16)(unsafe.Add(a, uint32(ga+2))) = uint16(n4)
	*(*uint8)(unsafe.Add(a, uint32(ga+1))) = uint8(n7)
	C3 = int32(int64(n8) + int64(C2))
	if C3 != 0 {
		ga = ga + n8<<(uint(n6)%32)
		C2 = C3
		goto ib
	}
	C4 = 1
	eT = C4 << (uint(dE-C4) % 32)
ic:
	if eT&f9 != 0 {
		eT = int32(uint32(eT) >> 1)
		goto ic
	}
	n9 = 1
	C5 = eQ + -32 + dE<<(uint(n9)%32)
	UR = int32(*(*uint16)(unsafe.Add(a, uint32(C5))))
	C6 = UR - n9
	*(*uint16)(unsafe.Add(a, uint32(C5))) = uint16(C6)
	if eT != 0 {
		goto id
	}
	dF = 0
ie:
	iB = iz + 1
	if C6&65535 == 0 {
		goto ig
	}
	cu = dE
ih:
	if uint32(cu) <= uint32(ct) {
		f9 = dF
		dE = cu
		iz = iB
		goto ba
	}
	oa = dF & (CU - CT)
	if oa == CZ {
		f9 = dF
		dE = cu
		iz = iB
		goto ba
	}
	if f8 != 0 {
		goto ii
	}
	gb = ct
ij:
	C8 = cu - gb
	C9 = int32(1) << (uint(C8) % 32)
	if uint32(cu) < uint32(f7) {
		goto ik
	}
	De = C9
	oe = C8
il:
	Df = 1
	of = De + n2
	if iw&base.B2i32(852 < uint32(of)) != 0 {
		ah = Df
		goto f
	}
	if ix&base.B2i32(592 < uint32(of)) != 0 {
		ah = Df
		goto f
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(z)))
	og = 2
	oh = Dg + oa<<(uint(og)%32)
	*(*uint8)(unsafe.Add(a, uint32(oh)+1)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(oh))) = uint8(oe)
	Dh = iy + n3<<(uint(og)%32)
	UV = int32(uint32(Dh-Dg) >> (uint(og) % 32))
	*(*uint16)(unsafe.Add(a, uint32(oh)+2)) = uint16(UV)
	CV = dF
	CW = cu
	CX = oe
	f8 = gb
	CY = iB
	iy = Dh
	n2 = of
	CZ = oa
	goto h9
h:
	if uint32(be) < uint32(aM) {
		goto im
	}
	nT = aM
in:
	nU = eQ + -32 | 2
	nV = 1
io:
	UI = int32(*(*uint16)(unsafe.Add(a, uint32(nU))))
	if UI != 0 {
		io = nV
		goto ip
	}
	B2 = nV + 1
	if aM != B2 {
		nU = nU + 2
		nV = B2
		goto io
	}
	io = aM
ip:
	if uint32(io) < uint32(nT) {
		goto iq
	}
	B3 = io
ir:
	f7 = aM
	nW = bs
	B4 = io
	ct = B3
	B5 = 1
	goto a9
dv:
	BM = cY & 3
	if 4 <= uint32(cY) {
		goto is
	}
	BT = BL
it:
	nO = f6 + BT<<1
	BU = BM
iu:
	Uq = int32(*(*uint16)(unsafe.Add(a, uint32(nO))))
	nP = 1
	BV = eQ + -32 + Uq<<(uint(nP)%32)
	Ur = int32(*(*uint16)(unsafe.Add(a, uint32(BV))))
	Us = Ur + nP
	*(*uint16)(unsafe.Add(a, uint32(BV))) = uint16(Us)
	BW = BU - nP
	if BW != 0 {
		nO = nO + 2
		BU = BW
		goto iu
	}
iv:
	BX = *(*int32)(unsafe.Add(a, uint32(aH)))
	BY = int32(*(*uint16)(unsafe.Add(a, uint32(w)+62)))
	if BY == 0 {
		bq = BX
		goto dw
	}
	be = BX
	aM = 15
	bs = BY
	goto h
is:
	eR = f6
	BN = BL
iw:
	in = eQ + -32
	Ue = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	cZ = 1
	BO = in + Ue<<(uint(cZ)%32)
	Uf = int32(*(*uint16)(unsafe.Add(a, uint32(BO))))
	Ug = Uf + cZ
	*(*uint16)(unsafe.Add(a, uint32(BO))) = uint16(Ug)
	Uh = int32(*(*uint16)(unsafe.Add(a, uint32(eR+2))))
	BP = in + Uh<<(uint(cZ)%32)
	Ui = int32(*(*uint16)(unsafe.Add(a, uint32(BP))))
	Uj = Ui + cZ
	*(*uint16)(unsafe.Add(a, uint32(BP))) = uint16(Uj)
	BQ = 4
	Uk = int32(*(*uint16)(unsafe.Add(a, uint32(eR+BQ))))
	BR = in + Uk<<(uint(cZ)%32)
	Ul = int32(*(*uint16)(unsafe.Add(a, uint32(BR))))
	Um = Ul + cZ
	*(*uint16)(unsafe.Add(a, uint32(BR))) = uint16(Um)
	Un = int32(*(*uint16)(unsafe.Add(a, uint32(eR+6))))
	BS = in + Un<<(uint(cZ)%32)
	Uo = int32(*(*uint16)(unsafe.Add(a, uint32(BS))))
	Up = Uo + cZ
	*(*uint16)(unsafe.Add(a, uint32(BS))) = uint16(Up)
	nN = BN + BQ
	if cY&-4 != nN {
		eR = eR + 8
		BN = nN
		goto iw
	}
	if BM == 0 {
		goto iv
	}
	BT = nN
	goto it
dx:
	be = bq
	aM = 14
	bs = br
	goto h
dy:
	be = bq
	aM = 13
	bs = br
	goto h
dz:
	be = bq
	aM = 12
	bs = br
	goto h
dA:
	be = bq
	aM = 11
	bs = br
	goto h
dB:
	be = bq
	aM = 10
	bs = br
	goto h
dC:
	be = bq
	aM = 9
	bs = br
	goto h
dD:
	be = bq
	aM = 8
	bs = br
	goto h
dE:
	be = bq
	aM = 7
	bs = br
	goto h
dF:
	be = bq
	aM = 6
	bs = br
	goto h
dG:
	be = bq
	aM = 5
	bs = br
	goto h
dH:
	be = bq
	aM = 4
	bs = br
	goto h
dI:
	be = bq
	aM = 3
	bs = br
	goto h
dJ:
	be = bq
	aM = 2
	bs = br
	goto h
dK:
	nQ = 1
	f7 = nQ
	nW = br
	B4 = nQ
	ct = nQ
	B5 = 0
	goto a9
im:
	nT = be
	goto in
iq:
	B3 = nT
	goto ir
h2:
	Cx = base.B2i32(Cw != nW)
	goto h3
h4:
	ir = f6
	is = iq
ix:
	CK = int32(*(*uint16)(unsafe.Add(a, uint32(ir))))
	if CK != 0 {
		goto iy
	}
iz:
	CN = int32(*(*uint16)(unsafe.Add(a, uint32(ir+2))))
	if CN != 0 {
		goto iA
	}
iB:
	nY = is + 2
	if cY&-2 != nY {
		ir = ir + 4
		is = nY
		goto ix
	}
	if cY&1 == 0 {
		goto N
	}
	nZ = nY
	goto h5
iy:
	nX = 1
	CL = w + CK<<(uint(nX)%32)
	CM = int32(*(*uint16)(unsafe.Add(a, uint32(CL))))
	UK = CM + nX
	*(*uint16)(unsafe.Add(a, uint32(CL))) = uint16(UK)
	*(*uint16)(unsafe.Add(a, uint32(O+CM<<(uint(nX)%32)))) = uint16(is)
	goto iz
iA:
	it = 1
	CO = w + CN<<(uint(it)%32)
	CP = int32(*(*uint16)(unsafe.Add(a, uint32(CO))))
	UL = CP + it
	*(*uint16)(unsafe.Add(a, uint32(CO))) = uint16(UL)
	UM = is + it
	*(*uint16)(unsafe.Add(a, uint32(O+CP<<(uint(it)%32)))) = uint16(UM)
	goto iB
h8:
	if 9 < uint32(ct) {
		ah = 1
		goto f
	}
	eS = bH
	iu = 23306704
	iv = 23306768
	iw = bH
	ix = 1
	goto O
h7:
	if 9 < uint32(ct) {
		ah = 1
		goto f
	}
	eS = 257
	iu = 23306576
	iv = 23306640
	iw = 1
	ix = bH
	goto O
h6:
	eS = 20
	iu = bH
	iv = bH
	iw = bH
	ix = bH
	goto O
iC:
	if dF != 0 {
		goto iD
	}
iE:
	UY = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = UY + n2<<2
	Di = ct
	goto dL
ia:
	n4 = 0
	n5 = 96
	goto bb
id:
	dF = (eT-n9)&f9 + eT
	goto ie
ig:
	if f7 == dE {
		goto iC
	}
	C7 = 1
	US = int32(*(*uint16)(unsafe.Add(a, uint32(O+iB<<(uint(C7)%32)))))
	UT = int32(*(*uint16)(unsafe.Add(a, uint32(f6+US<<(uint(C7)%32)))))
	cu = UT
	goto ih
ii:
	gb = f8
	goto ij
ik:
	ob = cu
	Da = C9
	oc = eQ + -32 + cu<<1
iF:
	UU = int32(*(*uint16)(unsafe.Add(a, uint32(oc))))
	Db = Da - UU
	if 0 < Db {
		goto iG
	}
	od = ob - gb
iH:
	De = int32(1) << (uint(od) % 32)
	oe = od
	goto il
iG:
	Dc = 1
	Dd = ob + Dc
	if uint32(Dd) < uint32(f7) {
		ob = Dd
		Da = Db << (uint(Dc) % 32)
		oc = oc + 2
		goto iF
	}
	od = f7 - gb
	goto iH
iD:
	oi = iy + dF<<2
	UW = 0
	*(*uint16)(unsafe.Add(a, uint32(oi)+2)) = uint16(UW)
	*(*uint8)(unsafe.Add(a, uint32(oi)+1)) = uint8(n7)
	UX = 64
	*(*uint8)(unsafe.Add(a, uint32(oi))) = uint8(UX)
	goto iE
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8482918
	UZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = UZ
	q = eI
	r = eJ
	s = eK
	t = eL
	P = ah
	F = o
	d = q
	c = r
	g = s
	f = t
	l = P
	goto a
aD:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))) = 0
	pe = *(*int32)(unsafe.Add(a, uint32(R)+80))
	FG = -1
	Wg = *(*int32)(unsafe.Add(a, uint32(R)+88))
	FH = int32(int64(FG<<(uint(Wg)%32)) ^ int64(FG))
	FI = pe + eV&FH<<2
	FJ = int32(*(*uint8)(unsafe.Add(a, uint32(FI)+1)))
	if uint32(FJ) <= uint32(eU) {
		goto iI
	}
	if c0 == 0 {
		H9 = eV
		goto at
	}
	iS = eU
	iT = gc
	FK = eV
	pf = 1 - c0
iJ:
	FL = iS + 8
	Wh = int32(*(*uint8)(unsafe.Add(a, uint32(iT))))
	iU = int32(int64(Wh<<(uint(iS)%32)) + int64(FK))
	FM = pe + iU&FH<<2
	FN = int32(*(*uint8)(unsafe.Add(a, uint32(FM)+1)))
	if uint32(FL) < uint32(FN) {
		goto iK
	}
	gq = iT + 1
	eZ = iU
	dV = 0 - pf
	b4 = FN
	ph = FM
	e0 = FL
iL:
	FP = int32(*(*uint16)(unsafe.Add(a, uint32(ph)+2)))
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(ph))))
	if 14 < uint32((pi-1)&255) {
		goto iM
	}
	FQ = 2
	FR = pe + FP<<(uint(FQ)%32)
	FS = -1
	FT = int32(int64(FS<<(uint(b4+pi)%32)) ^ int64(FS))
	FU = FR + int32(uint32(eZ&FT)>>(uint(b4)%32))<<(uint(FQ)%32)
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(FU)+1)))
	if uint32(b4+FV) <= uint32(e0) {
		goto iN
	}
	if dV == 0 {
		H8 = eZ
		goto au
	}
	iV = e0
	iW = gq
	FW = eZ
	pj = 1 - dV
iO:
	FX = iV + 8
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(iW))))
	iX = int32(int64(Wi<<(uint(iV)%32)) + int64(FW))
	FY = FR + int32(uint32(iX&FT)>>(uint(b4)%32))<<2
	FZ = int32(*(*uint8)(unsafe.Add(a, uint32(FY)+1)))
	if uint32(FX) < uint32(b4+FZ) {
		goto iP
	}
	F1 = iW + 1
	F2 = iX
	F3 = 0 - pj
	F4 = FZ
	pl = FY
	F5 = FX
iQ:
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(pl))))
	Wk = int32(*(*uint16)(unsafe.Add(a, uint32(pl)+2)))
	F6 = Wk
	F7 = b4
	gr = F1
	F8 = int32(uint32(F2) >> (uint(b4) % 32))
	gs = F3
	F9 = Wj
	iY = F4
	Ga = F5 - b4
iR:
	*(*int32)(unsafe.Add(a, uint32(R)+68)) = F6 & 65535
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))) = F7 + iY
	iZ = Ga - iY
	i0 = int32(uint32(F8) >> (uint(iY) % 32))
	i1 = F9 & 255
	if i1 == 0 {
		goto iS
	}
	if i1&32 != 0 {
		goto iT
	}
	if i1&64 != 0 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16201
	Gd = i1 & 15
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = Gd
	pm = Q
	pn = cv
	e1 = iZ
	b5 = R
	gt = gr
	gu = i0
	dW = gs
	c6 = Gd
	po = c1
	pp = cw
	pq = cx
	pr = bt
	Ge = dG
	ps = cy
	Gf = dH
	Gg = dI
	Gh = dJ
	Gi = dK
	Gj = dL
	pt = cz
	Gk = dM
	Gl = dN
	Gm = dO
	goto aC
c3:
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+1)))
	c3 = ge + 2
	Dx = eW | 16
	ol = int32(int64(int32(int64(U6<<(uint(eW)%32))+int64(ok))) + int64(U7<<(uint(eW+8)%32)))
	goto c4
l:
	if uint32(Dt) <= uint32(b2) {
		iQ = b3
		pc = b2
		iR = cC
		pd = cD
		goto aF
	}
	if uint32(b3) < uint32(Dr) {
		ae = b3
		ge = b2
		eW = cC
		ok = cD
		goto c2
	}
	iQ = b3
	pc = b2
	iR = cC
	pd = cD
	goto aF
iV:
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(iN)+1)))
	*(*uint8)(unsafe.Add(a, uint32(dU)+1)) = uint8(Wd)
	b2 = cB
	cC = dS
	cD = dT
	b3 = dU + 2
	goto l
iW:
	Fq = ae - gj
	iP = 0
	Fr = bI
iX:
	o9 = iP + ae
	pa = iP + Fq
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(pa))))
	*(*uint8)(unsafe.Add(a, uint32(o9))) = uint8(V8)
	Fs = 1
	V9 = int32(*(*uint8)(unsafe.Add(a, uint32(pa+Fs))))
	*(*uint8)(unsafe.Add(a, uint32(o9+Fs))) = uint8(V9)
	pb = 2
	Wa = int32(*(*uint8)(unsafe.Add(a, uint32(pa+pb))))
	*(*uint8)(unsafe.Add(a, uint32(o9+pb))) = uint8(Wa)
	Ft = 3
	gn = iP + Ft
	Fu = Fr - Ft
	if uint32(pb) < uint32(Fu) {
		iP = gn
		Fr = Fu
		goto iX
	}
	gp = gn + ae
	if gn == bI {
		b2 = cB
		cC = dS
		cD = dT
		b3 = gp
		goto l
	}
	Fv = gn + Fq
	Wb = int32(*(*uint8)(unsafe.Add(a, uint32(Fv))))
	*(*uint8)(unsafe.Add(a, uint32(gp))) = uint8(Wb)
	if gn != bI-2 {
		b2 = cB
		cC = dS
		cD = dT
		b3 = gp + 1
		goto l
	}
	Fw = 1
	Wc = int32(*(*uint8)(unsafe.Add(a, uint32(Fv+Fw))))
	*(*uint8)(unsafe.Add(a, uint32(gp+Fw))) = uint8(Wc)
	b2 = cB
	cC = dS
	cD = dT
	b3 = gp + 2
	goto l
bc:
	if bz == 0 {
		goto iY
	}
	if uint32(bz) < uint32(bA) {
		goto iZ
	}
	EP = c2 + (bz - bA)
	if uint32(bI) <= uint32(bA) {
		goto i0
	}
	EQ = bA & 7
	if EQ != 0 {
		goto i1
	}
	EU = bA
	oY = ae
	EV = EP
i2:
	if 4294967288 < uint32(bt-(dR+iE+dQ)+ae) {
		gk = oY
		goto P
	}
	EW = EU
	bZ = oY
	b0 = EV
i3:
	VJ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	*(*uint8)(unsafe.Add(a, uint32(bZ))) = uint8(VJ)
	EX = 1
	VK = int32(*(*uint8)(unsafe.Add(a, uint32(b0+EX))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+EX))) = uint8(VK)
	EY = 2
	VL = int32(*(*uint8)(unsafe.Add(a, uint32(b0+EY))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+EY))) = uint8(VL)
	EZ = 3
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(b0+EZ))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+EZ))) = uint8(VM)
	E0 = 4
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(b0+E0))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+E0))) = uint8(VN)
	E1 = 5
	VO = int32(*(*uint8)(unsafe.Add(a, uint32(b0+E1))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+E1))) = uint8(VO)
	E2 = 6
	VP = int32(*(*uint8)(unsafe.Add(a, uint32(b0+E2))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+E2))) = uint8(VP)
	E3 = 7
	VQ = int32(*(*uint8)(unsafe.Add(a, uint32(b0+E3))))
	*(*uint8)(unsafe.Add(a, uint32(bZ+E3))) = uint8(VQ)
	oZ = 8
	E4 = bZ + oZ
	E5 = EW - oZ
	if E5 != 0 {
		EW = E5
		bZ = E4
		b0 = b0 + oZ
		goto i3
	}
	gk = E4
P:
	c4 = gk
	c5 = gk - gj
	b1 = bI - bA
s:
	if uint32(b1) < 3 {
		dU = c4
		iN = c5
		iO = b1
		goto bd
	}
	o0 = 3
	E6 = b1 - o0
	VR = base.I32_div_u_s(E6, o0)
	o1 = (VR + 1) & o0
	if o1 != 0 {
		goto i4
	}
	o3 = c4
	o4 = c5
	o5 = b1
i5:
	if uint32(E6) < 9 {
		dU = o3
		iN = o4
		iO = o5
		goto bd
	}
	bv = o3
	bw = o4
	Fd = o5
i6:
	VV = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	*(*uint8)(unsafe.Add(a, uint32(bv))) = uint8(VV)
	Fe = 1
	VW = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fe))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fe))) = uint8(VW)
	o6 = 2
	VX = int32(*(*uint8)(unsafe.Add(a, uint32(bw+o6))))
	*(*uint8)(unsafe.Add(a, uint32(bv+o6))) = uint8(VX)
	Ff = 3
	VY = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Ff))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Ff))) = uint8(VY)
	Fg = 4
	VZ = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fg))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fg))) = uint8(VZ)
	Fh = 5
	V0 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fh))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fh))) = uint8(V0)
	Fi = 6
	V1 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fi))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fi))) = uint8(V1)
	Fj = 7
	V2 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fj))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fj))) = uint8(V2)
	Fk = 8
	V3 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fk))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fk))) = uint8(V3)
	Fl = 9
	V4 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fl))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fl))) = uint8(V4)
	Fm = 10
	V5 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fm))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fm))) = uint8(V5)
	Fn = 11
	V6 = int32(*(*uint8)(unsafe.Add(a, uint32(bw+Fn))))
	*(*uint8)(unsafe.Add(a, uint32(bv+Fn))) = uint8(V6)
	o7 = 12
	Fo = bv + o7
	Fp = bw + o7
	o8 = Fd - o7
	if uint32(o6) < uint32(o8) {
		bv = Fo
		bw = Fp
		Fd = o8
		goto i6
	}
	dU = Fo
	iN = Fp
	iO = o8
bd:
	if iO == 0 {
		b2 = cB
		cC = dS
		cD = dT
		b3 = dU
		goto l
	}
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(iN))))
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(V7)
	if iO == 2 {
		goto iV
	}
	b2 = cB
	cC = dS
	cD = dT
	b3 = dU + 1
	goto l
be:
	dQ = int32(*(*uint16)(unsafe.Add(a, uint32(DS)+2)))
	gi = DT & 15
	if uint32(gi) <= uint32(eY) {
		goto i7
	}
	Ve = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	DU = int32(int64(Ve<<(uint(eY)%32)) + int64(ou))
	ov = eY + 8
	if uint32(gi) <= uint32(ov) {
		ow = ov
		iK = DU
		cB = dP + 1
		goto bf
	}
	Vf = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+1)))
	ow = eY + 16
	iK = int32(int64(Vf<<(uint(ov)%32)) + int64(DU))
	cB = dP + 2
bf:
	DV = -1
	dR = iK & int32(int64(DV<<(uint(gi)%32))^int64(DV))
	dS = ow - gi
	dT = int32(uint32(iK) >> (uint(gi) % 32))
	gj = dQ + dR
	DW = ae - (gd + (iC - bt))
	if uint32(gj) <= uint32(DW) {
		goto iW
	}
	bA = gj - DW
	if uint32(bA) <= uint32(U5) {
		goto bc
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[64])))
	if Vg == 0 {
		goto bc
	}
	ox = cB
	oy = dS
	oz = dT
	oA = 8726285
	goto aE
c6:
	U8 = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+2)))
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(U8)
	b2 = c3
	cC = bS
	cD = cA
	b3 = ae + 1
	goto l
c7:
	DA = int32(*(*uint16)(unsafe.Add(a, uint32(gf)+2)))
	gg = iG & 15
	if gg == 0 {
		goto i8
	}
	if uint32(gg) <= uint32(bS) {
		goto i9
	}
	U9 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	DB = c3 + 1
	on = int32(int64(U9<<(uint(bS)%32)) + int64(cA))
	DC = bS + 8
ja:
	DD = -1
	bI = on&int32(int64(DD<<(uint(gg)%32))^int64(DD)) + DA
	gh = DB
	eX = DC - gg
	oo = int32(uint32(on) >> (uint(gg) % 32))
jb:
	if uint32(eX) <= 14 {
		goto jc
	}
	op = oo
	dP = gh
	DE = eX
jd:
	iH = Dv + op&int32(int64(iF<<(uint(U1)%32))^int64(iF))<<2
	DF = int32(*(*uint8)(unsafe.Add(a, uint32(iH)+1)))
	DG = DE - DF
	DH = int32(uint32(op) >> (uint(DF) % 32))
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(iH))))
	if oq&16 != 0 {
		DS = iH
		DT = oq
		eY = DG
		ou = DH
		goto be
	}
	DI = iH
	or = oq
	os = DG
	iI = DH
je:
	if or&64 == 0 {
		goto jf
	}
	ox = dP
	oy = os
	oz = iI
	oA = 8867102
	goto aE
i8:
	bI = DA
	gh = c3
	eX = bS
	oo = cA
	goto jb
i9:
	DB = c3
	on = cA
	DC = bS
	goto ja
jc:
	Va = int32(*(*uint8)(unsafe.Add(a, uint32(gh))))
	Vb = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+1)))
	op = int32(int64(int32(int64(Va<<(uint(eX)%32))+int64(oo))) + int64(Vb<<(uint(eX+8)%32)))
	dP = gh + 2
	DE = eX | 16
	goto jd
jf:
	Vc = int32(*(*uint16)(unsafe.Add(a, uint32(DI)+2)))
	DJ = 2
	DK = -1
	iJ = Dv + Vc<<(uint(DJ)%32) + iI&int32(int64(DK<<(uint(or)%32))^int64(DK))<<(uint(DJ)%32)
	DL = int32(*(*uint8)(unsafe.Add(a, uint32(iJ)+1)))
	DM = os - DL
	DN = int32(uint32(iI) >> (uint(DL) % 32))
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(iJ))))
	if ot&16 == 0 {
		DI = iJ
		or = ot
		os = DM
		iI = DN
		goto je
	}
	DS = iJ
	DT = ot
	eY = DM
	ou = DN
	goto be
c8:
	Vd = int32(*(*uint16)(unsafe.Add(a, uint32(gf)+2)))
	DO = 2
	DP = -1
	DQ = Dw + Vd<<(uint(DO)%32) + cA&int32(int64(DP<<(uint(iG)%32))^int64(DP))<<(uint(DO)%32)
	DR = int32(*(*uint8)(unsafe.Add(a, uint32(DQ)+1)))
	gf = DQ
	bS = bS - DR
	cA = int32(uint32(cA) >> (uint(DR) % 32))
	goto c5
i7:
	ow = eY
	iK = ou
	cB = dP
	goto bf
iY:
	D1 = c2 + (oj - bA)
	if uint32(bI) <= uint32(bA) {
		goto jg
	}
	D2 = bA & 7
	if D2 != 0 {
		goto jh
	}
	D6 = bA
	oF = ae
	D7 = D1
ji:
	if 4294967288 < uint32(bt-(dR+iE+dQ)+ae) {
		gk = oF
		goto P
	}
	D8 = D6
	bT = oF
	bU = D7
jj:
	Vi = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(Vi)
	D9 = 1
	Vj = int32(*(*uint8)(unsafe.Add(a, uint32(bU+D9))))
	*(*uint8)(unsafe.Add(a, uint32(bT+D9))) = uint8(Vj)
	Ea = 2
	Vk = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Ea))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Ea))) = uint8(Vk)
	Eb = 3
	Vl = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Eb))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Eb))) = uint8(Vl)
	Ec = 4
	Vm = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Ec))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Ec))) = uint8(Vm)
	Ed = 5
	Vn = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Ed))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Ed))) = uint8(Vn)
	Ee = 6
	Vo = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Ee))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Ee))) = uint8(Vo)
	Ef = 7
	Vp = int32(*(*uint8)(unsafe.Add(a, uint32(bU+Ef))))
	*(*uint8)(unsafe.Add(a, uint32(bT+Ef))) = uint8(Vp)
	oG = 8
	Eg = bT + oG
	Eh = D8 - oG
	if Eh != 0 {
		D8 = Eh
		bT = Eg
		bU = bU + oG
		goto jj
	}
	gk = Eg
	goto P
jg:
	c4 = ae
	c5 = D1
	b1 = bI
	goto s
jh:
	oB = ae + Do - dR - dQ
	oC = ae
	D3 = D2
jk:
	Vh = int32(*(*uint8)(unsafe.Add(a, uint32(oB+iD))))
	*(*uint8)(unsafe.Add(a, uint32(oC))) = uint8(Vh)
	oD = 1
	oE = oB + oD
	D4 = oC + oD
	D5 = D3 - oD
	if D5 != 0 {
		oB = oE
		oC = D4
		D3 = D5
		goto jk
	}
	D6 = 0 - oE
	oF = D4
	D7 = oE + iD
	goto ji
iZ:
	Ei = c2 + (bz + oj - bA)
	iL = bA - bz
	if uint32(bI) <= uint32(iL) {
		goto jl
	}
	Ej = iL & 7
	if Ej != 0 {
		goto jm
	}
	En = iL
	oL = ae
	Eo = Ei
jn:
	if uint32(Du-(dR+iE+dQ)+ae) <= 4294967288 {
		goto jo
	}
	iM = oL
jp:
	oN = bI - iL
	if uint32(oN) <= uint32(bz) {
		goto jq
	}
	if Dq == 0 {
		goto jr
	}
	Ez = Dq
	oO = iM
	oP = c2
js:
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	*(*uint8)(unsafe.Add(a, uint32(oO))) = uint8(Vz)
	oQ = 1
	EA = oO + oQ
	EB = oP + oQ
	EC = Ez - oQ
	if EC != 0 {
		Ez = EC
		oO = EA
		oP = EB
		goto js
	}
	oR = EA
	ED = EB
	EE = bz & -8
jt:
	if 8 <= uint32(bz) {
		goto ju
	}
	oT = oR
jv:
	c4 = oT
	c5 = oT - gj
	b1 = oN - bz
	goto s
jl:
	c4 = ae
	c5 = Ei
	b1 = bI
	goto s
jm:
	oH = ae + (Du - iC - gd) - dR - dQ
	oI = ae
	Ek = Ej
jw:
	Vq = int32(*(*uint8)(unsafe.Add(a, uint32(oH+iD))))
	*(*uint8)(unsafe.Add(a, uint32(oI))) = uint8(Vq)
	oJ = 1
	oK = oH + oJ
	El = oI + oJ
	Em = Ek - oJ
	if Em != 0 {
		oH = oK
		oI = El
		Ek = Em
		goto jw
	}
	En = 0 - oK
	oL = El
	Eo = oK + iD
	goto jn
jo:
	Ep = En
	bV = oL
	bW = Eo
jx:
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(Vr)
	Eq = 1
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Eq))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Eq))) = uint8(Vs)
	Er = 2
	Vt = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Er))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Er))) = uint8(Vt)
	Es = 3
	Vu = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Es))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Es))) = uint8(Vu)
	Et = 4
	Vv = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Et))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Et))) = uint8(Vv)
	Eu = 5
	Vw = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Eu))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Eu))) = uint8(Vw)
	Ev = 6
	Vx = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Ev))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Ev))) = uint8(Vx)
	Ew = 7
	Vy = int32(*(*uint8)(unsafe.Add(a, uint32(bW+Ew))))
	*(*uint8)(unsafe.Add(a, uint32(bV+Ew))) = uint8(Vy)
	oM = 8
	Ex = bV + oM
	Ey = Ep - oM
	if Ey != 0 {
		Ep = Ey
		bV = Ex
		bW = bW + oM
		goto jx
	}
	iM = Ex
	goto jp
jq:
	c4 = iM
	c5 = c2
	b1 = oN
	goto s
jr:
	oR = iM
	ED = c2
	EE = bz
	goto jt
ju:
	EF = EE
	bX = oR
	bY = ED
jy:
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	*(*uint8)(unsafe.Add(a, uint32(bX))) = uint8(VA)
	EG = 1
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EG))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EG))) = uint8(VB)
	EH = 2
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EH))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EH))) = uint8(VC)
	EI = 3
	VD = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EI))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EI))) = uint8(VD)
	EJ = 4
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EJ))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EJ))) = uint8(VE)
	EK = 5
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EK))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EK))) = uint8(VF)
	EL = 6
	VG = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EL))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EL))) = uint8(VG)
	EM = 7
	VH = int32(*(*uint8)(unsafe.Add(a, uint32(bY+EM))))
	*(*uint8)(unsafe.Add(a, uint32(bX+EM))) = uint8(VH)
	oS = 8
	EN = bX + oS
	EO = EF - oS
	if EO != 0 {
		EF = EO
		bX = EN
		bY = bY + oS
		goto jy
	}
	oT = EN
	goto jv
i0:
	c4 = ae
	c5 = EP
	b1 = bI
	goto s
i1:
	oU = ae + Do - dR - dQ
	oV = ae
	ER = EQ
jz:
	VI = int32(*(*uint8)(unsafe.Add(a, uint32(oU+Dp))))
	*(*uint8)(unsafe.Add(a, uint32(oV))) = uint8(VI)
	oW = 1
	oX = oU + oW
	ES = oV + oW
	ET = ER - oW
	if ET != 0 {
		oU = oX
		oV = ES
		ER = ET
		goto jz
	}
	EU = 0 - oX
	oY = ES
	EV = oX + Dp
	goto i2
i4:
	E7 = o1
	gl = c4
	gm = c5
jA:
	VS = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	*(*uint8)(unsafe.Add(a, uint32(gl))) = uint8(VS)
	o2 = 1
	VT = int32(*(*uint8)(unsafe.Add(a, uint32(gm+o2))))
	*(*uint8)(unsafe.Add(a, uint32(gl+o2))) = uint8(VT)
	E8 = 2
	VU = int32(*(*uint8)(unsafe.Add(a, uint32(gm+E8))))
	*(*uint8)(unsafe.Add(a, uint32(gl+E8))) = uint8(VU)
	E9 = 3
	Fa = gl + E9
	Fb = gm + E9
	Fc = E7 - o2
	if Fc != 0 {
		E7 = Fc
		gl = Fa
		gm = Fb
		goto jA
	}
	o3 = Fa
	o4 = Fb
	o5 = b1 - o1*3
	goto i5
iI:
	gq = gc
	eZ = eV
	dV = c0
	b4 = FJ
	ph = FI
	e0 = eU
	goto iL
iK:
	pg = 1
	FO = pf + pg
	if FO != pg {
		iS = iS + 8
		iT = iT + pg
		FK = iU
		pf = FO
		goto iJ
	}
	H9 = iU
	goto at
iM:
	F6 = FP
	F7 = 0
	gr = gq
	F8 = eZ
	gs = dV
	F9 = pi
	iY = b4
	Ga = e0
	goto iR
iN:
	F1 = gq
	F2 = eZ
	F3 = dV
	F4 = FV
	pl = FU
	F5 = e0
	goto iQ
iP:
	pk = 1
	F0 = pj + pk
	if F0 != pk {
		iV = iV + 8
		iW = iW + pk
		FW = iX
		pj = F0
		goto iO
	}
	H8 = iX
	goto au
iS:
	Gb = 16205
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Gb
	aP = Q
	aQ = cv
	o = Gb
	q = iZ
	aR = R
	r = gr
	s = i0
	t = gs
	ai = c1
	P = cw
	aj = cx
	ak = bt
	aS = dG
	aT = cy
	aU = dH
	aV = dI
	aW = dJ
	aX = dK
	aY = dL
	aZ = cz
	a0 = dM
	a1 = dN
	a2 = dO
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
iT:
	Gc = 16191
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Gc
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[57]))) = -1
	aP = Q
	aQ = cv
	o = Gc
	q = iZ
	aR = R
	r = gr
	s = i0
	t = gs
	ai = c1
	P = cw
	aj = cx
	ak = bt
	aS = dG
	aT = cy
	aU = dH
	aV = dI
	aW = dJ
	aX = dK
	aY = dL
	aZ = cz
	a0 = dM
	a1 = dN
	a2 = dO
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
iU:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 8867056
	Wl = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aP = Q
	aQ = cv
	o = Wl
	q = iZ
	aR = R
	r = gr
	s = i0
	t = gs
	ai = c1
	P = cw
	aj = cx
	ak = bt
	aS = dG
	aT = cy
	aU = dH
	aV = dI
	aW = dJ
	aX = dK
	aY = dL
	aZ = cz
	a0 = dM
	a1 = dN
	a2 = dO
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
cY:
	Wm = *(*int32)(unsafe.Add(a, uint32(b5)+68))
	Gv = Wm
	Gw = e1
	Gx = gt
	Gy = gu
	Gz = dW
	goto c1
cZ:
	if dW == 0 {
		H7 = gu
		goto av
	}
	i2 = e1
	i3 = gt
	Gn = gu
	pu = 1 - dW
jB:
	Wn = int32(*(*uint8)(unsafe.Add(a, uint32(i3))))
	pv = int32(int64(Wn<<(uint(i2)%32)) + int64(Gn))
	Go = i2 + 8
	if uint32(c6) <= uint32(Go) {
		goto jC
	}
	pw = 1
	Gp = pu + pw
	if Gp != pw {
		i2 = Go
		i3 = i3 + pw
		Gn = pv
		pu = Gp
		goto jB
	}
	H7 = pv
	goto av
jC:
	Gq = i2 + 8
	Gr = i3 + 1
	px = pv
	Gs = 0 - pu
	goto c0
cN:
	gE = i4
	e4 = gx
	dX = e3
	b6 = GD
	pK = GC
	e5 = gw
	goto cQ
cP:
	pJ = 1
	GI = pI + pJ
	if GI != pJ {
		i5 = i5 + 8
		i6 = i6 + pJ
		GE = i7
		pI = GI
		goto cO
	}
	H6 = i7
	goto aw
cR:
	Ws = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[57])))
	pP = pL
	G1 = GJ
	pQ = gE
	G2 = e4
	pR = dX
	jb = b6
	G3 = e5
	G4 = Ws
	goto cW
cS:
	GV = gE
	GW = e4
	GX = dX
	GY = GP
	pO = GO
	GZ = e5
	goto cV
cU:
	pN = 1
	GU = pM + pN
	if GU != pN {
		i8 = i8 + 8
		i9 = i9 + pN
		pM = GU
		GQ = ja
		goto cT
	}
	H5 = ja
	goto ax
cX:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e2)+24)) = 8867102
	Wx = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	aP = e2
	aQ = gv
	o = Wx
	q = G5
	aR = bf
	r = pQ
	s = G6
	t = pR
	ai = gy
	P = gz
	aj = gA
	ak = gB
	aS = py
	aT = gC
	aU = pz
	aV = pA
	aW = pB
	aX = pC
	aY = pD
	aZ = gD
	a0 = pE
	a1 = pF
	a2 = pG
	e = aP
	k = aQ
	F = o
	d = q
	b = aR
	c = r
	g = s
	f = t
	j = ai
	l = P
	i = aj
	n = ak
	a4 = aS
	h = aT
	E = aU
	al = aV
	O = aW
	z = aX
	am = aY
	p = aZ
	a5 = a0
	aH = a1
	a6 = a2
	goto a
cL:
	if uint32(e6) < uint32(c8) {
		goto jD
	}
	Hk = e6
	Hl = gF
	p3 = gG
	Hm = dY
jE:
	Wz = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[57]))) = Wz + c8
	WA = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	Hn = -1
	*(*int32)(unsafe.Add(a, uint32(c7)+72)) = WA + p3&int32(int64(Hn<<(uint(c8)%32))^int64(Hn))
	Ho = Hk - c8
	Hp = Hl
	Hq = int32(uint32(p3) >> (uint(c8) % 32))
	Hr = Hm
	goto cM
jD:
	if dY == 0 {
		H4 = gG
		goto ay
	}
	jc = e6
	jd = gF
	Hh = gG
	p0 = 1 - dY
jF:
	Wy = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	p1 = int32(int64(Wy<<(uint(jc)%32)) + int64(Hh))
	Hi = jc + 8
	if uint32(c8) <= uint32(Hi) {
		goto jG
	}
	p2 = 1
	Hj = p0 + p2
	if Hj != p2 {
		jc = Hi
		jd = jd + p2
		Hh = p1
		p0 = Hj
		goto jF
	}
	H4 = p1
	goto ay
jG:
	Hk = jc + 8
	Hl = jd + 1
	p3 = p1
	Hm = 0 - p0
	goto jE
cC:
	gP = p4 - HE
	WB = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	if uint32(gP) <= uint32(WB) {
		goto jH
	}
	WC = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[64])))
	if WC != 0 {
		*(*int32)(unsafe.Add(a, uint32(aE)+4)) = 16209
		*(*int32)(unsafe.Add(a, uint32(e7)+24)) = 8726285
		WD = *(*int32)(unsafe.Add(a, uint32(aE)+4))
		aP = e7
		aQ = gH
		o = WD
		q = gI
		aR = aE
		r = gJ
		s = gK
		t = gL
		ai = e8
		P = gM
		aj = dZ
		ak = e9
		aS = je
		aT = gN
		aU = jf
		aV = jg
		aW = jh
		aX = ji
		aY = jj
		aZ = gO
		a0 = jk
		a1 = jl
		a2 = jm
		e = aP
		k = aQ
		F = o
		d = q
		b = aR
		c = r
		g = s
		f = t
		j = ai
		l = P
		i = aj
		n = ak
		a4 = aS
		h = aT
		E = aU
		al = aV
		O = aW
		z = aX
		am = aY
		p = aZ
		a5 = a0
		aH = a1
		a6 = a2
		goto a
	}
jH:
	p5 = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	if uint32(p5) < uint32(gP) {
		goto jI
	}
	WG = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	p6 = gP
	HG = WG + (p5 - gP)
jJ:
	p7 = *(*int32)(unsafe.Add(a, uint32(aE)+68))
	if uint32(p6) < uint32(p7) {
		goto jK
	}
	HH = p7
jL:
	p8 = HG
	HJ = p7
	p9 = HH
	goto cD
jI:
	WE = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	WF = *(*int32)(unsafe.Add(a, uint32(aE)+44))
	HF = gP - p5
	p6 = HF
	HG = WE + (WF - HF)
	goto jJ
jK:
	HH = p6
	goto jL
cE:
	d0 = p9
	goto cF
cG:
	HP = p8
	HQ = d0
	qd = e8
	goto cI
cJ:
	b7 = HP
	HR = HQ
	b8 = qd
jM:
	WI = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b8))) = uint8(WI)
	HS = 1
	WJ = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HS))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HS))) = uint8(WJ)
	HT = 2
	WK = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HT))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HT))) = uint8(WK)
	HU = 3
	WL = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HU))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HU))) = uint8(WL)
	HV = 4
	WM = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HV))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HV))) = uint8(WM)
	HW = 5
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HW))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HW))) = uint8(WN)
	HX = 6
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HX))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HX))) = uint8(WO)
	HY = 7
	WP = int32(*(*uint8)(unsafe.Add(a, uint32(b7+HY))))
	*(*uint8)(unsafe.Add(a, uint32(b8+HY))) = uint8(WP)
	qe = 8
	HZ = b8 + qe
	H0 = HR - qe
	if H0 != 0 {
		b7 = b7 + qe
		HR = H0
		b8 = HZ
		goto jM
	}
	qf = HZ
	goto cK
cy:
	*(*int32)(unsafe.Add(a, uint32(Ie)+16)) = 0
	goto cz
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16186
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jB = qE
	aF = Jl
	jC = qF
	d4 = Jm
	goto V
cu:
	bx = jp
	goto cv
cw:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jq == 0 {
		js = jo
		goto Q
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(jq)+16))
	if Ij == 0 {
		js = jo
		goto Q
	}
	qG = *(*int32)(unsafe.Add(a, uint32(jq)+24))
	WT = *(*int32)(unsafe.Add(a, uint32(jq)+20))
	jr = WT - jp
	if uint32(qG) <= uint32(jr) {
		js = jo
		goto Q
	}
	if uint32(qG) < uint32(jr+bx) {
		goto jN
	}
	qH = bx
jO:
	if qH != 0 {
		goto jP
	}
jQ:
	WU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	js = WU
Q:
	if js&512 == 0 {
		goto bg
	}
	WV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if WV&4 == 0 {
		goto bg
	}
	WW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cE = 0
	if a3 == cE {
		goto jR
	}
	jt = WW ^ -1
	if 23 <= uint32(bx) {
		goto jS
	}
	qN = a3
	jz = bx
	qO = jt
jT:
	if 8 <= uint32(jz) {
		goto jU
	}
	da = qN
	db = jz
	jA = qO
jV:
	if db == 0 {
		dc = jA
		goto m
	}
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	Ya = *(*int32)(unsafe.Add(a, uint32((X9^jA)&255<<2)+uint32(_consts[59])))
	qR = Ya ^ int32(uint32(jA)>>8)
	if db == 1 {
		dc = qR
		goto m
	}
	Yb = int32(*(*uint8)(unsafe.Add(a, uint32(da)+1)))
	Jh = 2
	Yc = *(*int32)(unsafe.Add(a, uint32((Yb^qR)&255<<(uint(Jh)%32))+uint32(_consts[59])))
	qS = Yc ^ int32(uint32(qR)>>8)
	if db == Jh {
		dc = qS
		goto m
	}
	Yd = int32(*(*uint8)(unsafe.Add(a, uint32(da)+2)))
	Ye = *(*int32)(unsafe.Add(a, uint32((Yd^qS)&255<<2)+uint32(_consts[59])))
	qT = Ye ^ int32(uint32(qS)>>8)
	if db == 3 {
		dc = qT
		goto m
	}
	Yf = int32(*(*uint8)(unsafe.Add(a, uint32(da)+3)))
	Yg = *(*int32)(unsafe.Add(a, uint32((Yf^qT)&255<<2)+uint32(_consts[59])))
	qU = Yg ^ int32(uint32(qT)>>8)
	if db == 4 {
		dc = qU
		goto m
	}
	Yh = int32(*(*uint8)(unsafe.Add(a, uint32(da)+4)))
	Yi = *(*int32)(unsafe.Add(a, uint32((Yh^qU)&255<<2)+uint32(_consts[59])))
	qV = Yi ^ int32(uint32(qU)>>8)
	if db == 5 {
		dc = qV
		goto m
	}
	Yj = int32(*(*uint8)(unsafe.Add(a, uint32(da)+5)))
	Yk = *(*int32)(unsafe.Add(a, uint32((Yj^qV)&255<<2)+uint32(_consts[59])))
	qW = Yk ^ int32(uint32(qV)>>8)
	if db == 6 {
		dc = qW
		goto m
	}
	Yl = int32(*(*uint8)(unsafe.Add(a, uint32(da)+6)))
	Ym = *(*int32)(unsafe.Add(a, uint32((Yl^qW)&255<<2)+uint32(_consts[59])))
	dc = Ym ^ int32(uint32(qW)>>8)
m:
	Ji = dc ^ -1
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Ji
bg:
	Yn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jj = Yn - bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Jj
	Jk = Jj
	qX = bx + a3
	qY = fa - bx
	goto cx
jN:
	qH = qG - jr
	goto jO
jP:
	base.MemoryCopy(m, jr+Ij, a3, qH)
	goto jQ
jR:
	Ji = 0
	goto jW
jS:
	if a3&3 == 0 {
		d1 = a3
		fb = bx
		fc = jt
		goto x
	}
	WX = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	WY = *(*int32)(unsafe.Add(a, uint32((WX^jt)&255<<2)+uint32(_consts[59])))
	qI = WY ^ int32(uint32(jt)>>8)
	Ik = 1
	Il = a3 + Ik
	Im = bx - Ik
	if Im == 0 {
		goto bh
	}
	if Il&3 == 0 {
		goto bh
	}
	WZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	qJ = 2
	W0 = *(*int32)(unsafe.Add(a, uint32((WZ^qI)&255<<(uint(qJ)%32))+uint32(_consts[59])))
	qK = W0 ^ int32(uint32(qI)>>8)
	In = a3 + qJ
	Io = bx - qJ
	if Io == 0 {
		goto bi
	}
	if In&3 == 0 {
		goto bi
	}
	W1 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+2)))
	W2 = *(*int32)(unsafe.Add(a, uint32((W1^qK)&255<<2)+uint32(_consts[59])))
	qL = W2 ^ int32(uint32(qK)>>8)
	Ip = 3
	Iq = a3 + Ip
	Ir = bx - Ip
	if Ir == 0 {
		goto bj
	}
	if Iq&3 == 0 {
		goto bj
	}
	W3 = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+3)))
	W4 = *(*int32)(unsafe.Add(a, uint32((W3^qL)&255<<2)+uint32(_consts[59])))
	Is = 4
	d1 = a3 + Is
	fb = bx - Is
	fc = W4 ^ int32(uint32(qL)>>8)
x:
	qM = base.I32_div_u_s(fb, int32(20))
	It = qM - 1
	if It == 0 {
		goto jX
	}
	Iu = fc
	d2 = d1
	Iv = cE
	Iw = cE
	Ix = cE
	Iy = cE
	Iz = It
jY:
	W5 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ju = W5 ^ Iu
	gQ = 22
	bg = 1020
	W6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(gQ)%32))&bg)+uint32(_consts[60])))
	gR = 14
	W7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(gR)%32))&bg)+uint32(_consts[61])))
	gS = 6
	W8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ju)>>(uint(gS)%32))&bg)+uint32(_consts[62])))
	gT = 255
	gU = 2
	W9 = *(*int32)(unsafe.Add(a, uint32(ju&gT<<(uint(gU)%32))+uint32(_consts[63])))
	IA = W6 ^ (W7 ^ (W8 ^ W9))
	Xa = *(*int32)(unsafe.Add(a, uint32(d2+16)))
	jv = Xa ^ Iy
	Xb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(gQ)%32))&bg)+uint32(_consts[60])))
	Xc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(gR)%32))&bg)+uint32(_consts[61])))
	Xd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jv)>>(uint(gS)%32))&bg)+uint32(_consts[62])))
	Xe = *(*int32)(unsafe.Add(a, uint32(jv&gT<<(uint(gU)%32))+uint32(_consts[63])))
	IB = Xb ^ (Xc ^ (Xd ^ Xe))
	Xf = *(*int32)(unsafe.Add(a, uint32(d2+12)))
	jw = Xf ^ Ix
	Xg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(gQ)%32))&bg)+uint32(_consts[60])))
	Xh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(gR)%32))&bg)+uint32(_consts[61])))
	Xi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jw)>>(uint(gS)%32))&bg)+uint32(_consts[62])))
	Xj = *(*int32)(unsafe.Add(a, uint32(jw&gT<<(uint(gU)%32))+uint32(_consts[63])))
	IC = Xg ^ (Xh ^ (Xi ^ Xj))
	Xk = *(*int32)(unsafe.Add(a, uint32(d2+8)))
	jx = Xk ^ Iv
	Xl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(gQ)%32))&bg)+uint32(_consts[60])))
	Xm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(gR)%32))&bg)+uint32(_consts[61])))
	Xn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jx)>>(uint(gS)%32))&bg)+uint32(_consts[62])))
	Xo = *(*int32)(unsafe.Add(a, uint32(jx&gT<<(uint(gU)%32))+uint32(_consts[63])))
	ID = Xl ^ (Xm ^ (Xn ^ Xo))
	Xp = *(*int32)(unsafe.Add(a, uint32(d2+4)))
	jy = Xp ^ Iw
	Xq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(gQ)%32))&bg)+uint32(_consts[60])))
	Xr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(gR)%32))&bg)+uint32(_consts[61])))
	Xs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jy)>>(uint(gS)%32))&bg)+uint32(_consts[62])))
	Xt = *(*int32)(unsafe.Add(a, uint32(jy&gT<<(uint(gU)%32))+uint32(_consts[63])))
	IE = Xq ^ (Xr ^ (Xs ^ Xt))
	IF = Iz - 1
	if IF != 0 {
		Iu = IA
		d2 = d2 + 20
		Iv = ID
		Iw = IE
		Ix = IC
		Iy = IB
		Iz = IF
		goto jY
	}
	IG = 20
	d3 = d1 + qM*IG - IG
	IH = IA
	II = ID
	IJ = IE
	IK = IC
	IL = IB
jZ:
	Xu = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	Xv = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	Xw = *(*int32)(unsafe.Add(a, uint32(d3)+8))
	Xx = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	Xy = *(*int32)(unsafe.Add(a, uint32(d3)))
	IM = Xy ^ IH
	ar = 8
	as = 255
	at = 2
	Xz = *(*int32)(unsafe.Add(a, uint32(IM&as<<(uint(at)%32))+uint32(_consts[59])))
	IN = int32(uint32(IM)>>(uint(ar)%32)) ^ Xz
	XA = *(*int32)(unsafe.Add(a, uint32(IN&as<<(uint(at)%32))+uint32(_consts[59])))
	IO = int32(uint32(IN)>>(uint(ar)%32)) ^ XA
	XB = *(*int32)(unsafe.Add(a, uint32(IO&as<<(uint(at)%32))+uint32(_consts[59])))
	IP = int32(uint32(IO)>>(uint(ar)%32)) ^ XB
	XC = *(*int32)(unsafe.Add(a, uint32(IP&as<<(uint(at)%32))+uint32(_consts[59])))
	IQ = Xx ^ (XC ^ IJ) ^ int32(uint32(IP)>>(uint(ar)%32))
	XD = *(*int32)(unsafe.Add(a, uint32(IQ&as<<(uint(at)%32))+uint32(_consts[59])))
	IR = int32(uint32(IQ)>>(uint(ar)%32)) ^ XD
	XE = *(*int32)(unsafe.Add(a, uint32(IR&as<<(uint(at)%32))+uint32(_consts[59])))
	IS = int32(uint32(IR)>>(uint(ar)%32)) ^ XE
	XF = *(*int32)(unsafe.Add(a, uint32(IS&as<<(uint(at)%32))+uint32(_consts[59])))
	IT = int32(uint32(IS)>>(uint(ar)%32)) ^ XF
	XG = *(*int32)(unsafe.Add(a, uint32(IT&as<<(uint(at)%32))+uint32(_consts[59])))
	IU = Xw ^ (XG ^ II) ^ int32(uint32(IT)>>(uint(ar)%32))
	XH = *(*int32)(unsafe.Add(a, uint32(IU&as<<(uint(at)%32))+uint32(_consts[59])))
	IV = int32(uint32(IU)>>(uint(ar)%32)) ^ XH
	XI = *(*int32)(unsafe.Add(a, uint32(IV&as<<(uint(at)%32))+uint32(_consts[59])))
	IW = int32(uint32(IV)>>(uint(ar)%32)) ^ XI
	XJ = *(*int32)(unsafe.Add(a, uint32(IW&as<<(uint(at)%32))+uint32(_consts[59])))
	IX = int32(uint32(IW)>>(uint(ar)%32)) ^ XJ
	XK = *(*int32)(unsafe.Add(a, uint32(IX&as<<(uint(at)%32))+uint32(_consts[59])))
	IY = Xv ^ (XK ^ IK) ^ int32(uint32(IX)>>(uint(ar)%32))
	XL = *(*int32)(unsafe.Add(a, uint32(IY&as<<(uint(at)%32))+uint32(_consts[59])))
	IZ = int32(uint32(IY)>>(uint(ar)%32)) ^ XL
	XM = *(*int32)(unsafe.Add(a, uint32(IZ&as<<(uint(at)%32))+uint32(_consts[59])))
	I0 = int32(uint32(IZ)>>(uint(ar)%32)) ^ XM
	XN = *(*int32)(unsafe.Add(a, uint32(I0&as<<(uint(at)%32))+uint32(_consts[59])))
	I1 = int32(uint32(I0)>>(uint(ar)%32)) ^ XN
	XO = *(*int32)(unsafe.Add(a, uint32(I1&as<<(uint(at)%32))+uint32(_consts[59])))
	I2 = Xu ^ (XO ^ IL) ^ int32(uint32(I1)>>(uint(ar)%32))
	XP = *(*int32)(unsafe.Add(a, uint32(I2&as<<(uint(at)%32))+uint32(_consts[59])))
	I3 = int32(uint32(I2)>>(uint(ar)%32)) ^ XP
	XQ = *(*int32)(unsafe.Add(a, uint32(I3&as<<(uint(at)%32))+uint32(_consts[59])))
	I4 = int32(uint32(I3)>>(uint(ar)%32)) ^ XQ
	XR = *(*int32)(unsafe.Add(a, uint32(I4&as<<(uint(at)%32))+uint32(_consts[59])))
	I5 = int32(uint32(I4)>>(uint(ar)%32)) ^ XR
	XS = *(*int32)(unsafe.Add(a, uint32(I5&as<<(uint(at)%32))+uint32(_consts[59])))
	qN = d3 + 20
	jz = fb + qM*-20
	qO = int32(uint32(I5)>>(uint(ar)%32)) ^ XS
	goto jT
bh:
	d1 = Il
	fb = Im
	fc = qI
	goto x
bi:
	d1 = In
	fb = Io
	fc = qK
	goto x
bj:
	d1 = Iq
	fb = Ir
	fc = qL
	goto x
jX:
	d3 = d1
	IH = fc
	II = cE
	IJ = cE
	IK = cE
	IL = cE
	goto jZ
jU:
	b9 = qN
	I6 = jz
	qP = qO
j0:
	XT = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	c9 = 255
	cF = 2
	XU = *(*int32)(unsafe.Add(a, uint32((XT^qP)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	ca = 8
	I7 = XU ^ int32(uint32(qP)>>(uint(ca)%32))
	XV = int32(*(*uint8)(unsafe.Add(a, uint32(b9+1))))
	XW = *(*int32)(unsafe.Add(a, uint32((XV^I7)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	I8 = int32(uint32(I7)>>(uint(ca)%32)) ^ XW
	XX = int32(*(*uint8)(unsafe.Add(a, uint32(b9+cF))))
	XY = *(*int32)(unsafe.Add(a, uint32((XX^I8)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	I9 = int32(uint32(I8)>>(uint(ca)%32)) ^ XY
	XZ = int32(*(*uint8)(unsafe.Add(a, uint32(b9+3))))
	X0 = *(*int32)(unsafe.Add(a, uint32((XZ^I9)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	Ja = int32(uint32(I9)>>(uint(ca)%32)) ^ X0
	X1 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+4))))
	X2 = *(*int32)(unsafe.Add(a, uint32((X1^Ja)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	Jb = int32(uint32(Ja)>>(uint(ca)%32)) ^ X2
	X3 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+5))))
	X4 = *(*int32)(unsafe.Add(a, uint32((X3^Jb)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	Jc = int32(uint32(Jb)>>(uint(ca)%32)) ^ X4
	X5 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+6))))
	X6 = *(*int32)(unsafe.Add(a, uint32((X5^Jc)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	Jd = int32(uint32(Jc)>>(uint(ca)%32)) ^ X6
	Je = 7
	X7 = int32(*(*uint8)(unsafe.Add(a, uint32(b9+Je))))
	X8 = *(*int32)(unsafe.Add(a, uint32((X7^Jd)&c9<<(uint(cF)%32))+uint32(_consts[59])))
	Jf = int32(uint32(Jd)>>(uint(ca)%32)) ^ X8
	Jg = b9 + ca
	qQ = I6 - ca
	if uint32(Je) < uint32(qQ) {
		b9 = Jg
		I6 = qQ
		qP = Jf
		goto j0
	}
	da = Jg
	db = qQ
	jA = Jf
	goto jV
ct:
	if d4 == 0 {
		S = e
		T = k
		U = jB
		V = b
		W = aF
		X = jC
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	qZ = 0
j1:
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(qZ+aF))))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q1 == 0 {
		goto R
	}
	Jn = *(*int32)(unsafe.Add(a, uint32(q1)+28))
	if Jn == 0 {
		goto R
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Yp = *(*int32)(unsafe.Add(a, uint32(q1)+32))
	if uint32(Yp) <= uint32(q2) {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q2 + 1
	*(*uint8)(unsafe.Add(a, uint32(Jn+q2))) = uint8(q0)
R:
	bB = qZ + 1
	if uint32(bB) < uint32(d4) {
		goto j2
	}
	Jo = 0
j3:
	if Jo != 0 {
		qZ = bB
		goto j1
	}
	Yq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if Yq&2 == 0 {
		goto bk
	}
	Yr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if Yr&4 == 0 {
		goto bk
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cG = 0
	if aF == cG {
		goto j4
	}
	jD = Ys ^ -1
	if 23 <= uint32(bB) {
		goto j5
	}
	q8 = aF
	jJ = bB
	q9 = jD
j6:
	if 8 <= uint32(jJ) {
		goto j7
	}
	de = q8
	df = jJ
	jK = q9
j8:
	if df == 0 {
		dg = jK
		goto n
	}
	ZF = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ZG = *(*int32)(unsafe.Add(a, uint32((ZF^jK)&255<<2)+uint32(_consts[59])))
	rc = ZG ^ int32(uint32(jK)>>8)
	if df == 1 {
		dg = rc
		goto n
	}
	ZH = int32(*(*uint8)(unsafe.Add(a, uint32(de)+1)))
	Km = 2
	ZI = *(*int32)(unsafe.Add(a, uint32((ZH^rc)&255<<(uint(Km)%32))+uint32(_consts[59])))
	rd = ZI ^ int32(uint32(rc)>>8)
	if df == Km {
		dg = rd
		goto n
	}
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint32(de)+2)))
	ZK = *(*int32)(unsafe.Add(a, uint32((ZJ^rd)&255<<2)+uint32(_consts[59])))
	re = ZK ^ int32(uint32(rd)>>8)
	if df == 3 {
		dg = re
		goto n
	}
	ZL = int32(*(*uint8)(unsafe.Add(a, uint32(de)+3)))
	ZM = *(*int32)(unsafe.Add(a, uint32((ZL^re)&255<<2)+uint32(_consts[59])))
	rf = ZM ^ int32(uint32(re)>>8)
	if df == 4 {
		dg = rf
		goto n
	}
	ZN = int32(*(*uint8)(unsafe.Add(a, uint32(de)+4)))
	ZO = *(*int32)(unsafe.Add(a, uint32((ZN^rf)&255<<2)+uint32(_consts[59])))
	rg = ZO ^ int32(uint32(rf)>>8)
	if df == 5 {
		dg = rg
		goto n
	}
	ZP = int32(*(*uint8)(unsafe.Add(a, uint32(de)+5)))
	ZQ = *(*int32)(unsafe.Add(a, uint32((ZP^rg)&255<<2)+uint32(_consts[59])))
	rh = ZQ ^ int32(uint32(rg)>>8)
	if df == 6 {
		dg = rh
		goto n
	}
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(de)+6)))
	ZS = *(*int32)(unsafe.Add(a, uint32((ZR^rh)&255<<2)+uint32(_consts[59])))
	dg = ZS ^ int32(uint32(rh)>>8)
n:
	Kn = dg ^ -1
j9:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Kn
bk:
	if q0&255 == 0 {
		goto ka
	}
	x = e
	G = k
	C = l
	K = jB
	y = b
	L = bB + aF
	N = jC
	D = d4 - bB
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
j2:
	Jo = q0 & 255
	goto j3
j4:
	Kn = 0
	goto j9
j5:
	if aF&3 == 0 {
		d5 = aF
		fd = bB
		fe = jD
		goto y
	}
	Yt = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	Yu = *(*int32)(unsafe.Add(a, uint32((Yt^jD)&255<<2)+uint32(_consts[59])))
	q3 = Yu ^ int32(uint32(jD)>>8)
	Jp = 1
	Jq = aF + Jp
	Jr = bB - Jp
	if Jr == 0 {
		goto bl
	}
	if Jq&3 == 0 {
		goto bl
	}
	Yv = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	q4 = 2
	Yw = *(*int32)(unsafe.Add(a, uint32((Yv^q3)&255<<(uint(q4)%32))+uint32(_consts[59])))
	q5 = Yw ^ int32(uint32(q3)>>8)
	Js = aF + q4
	Jt = bB - q4
	if Jt == 0 {
		goto bm
	}
	if Js&3 == 0 {
		goto bm
	}
	Yx = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+2)))
	Yy = *(*int32)(unsafe.Add(a, uint32((Yx^q5)&255<<2)+uint32(_consts[59])))
	q6 = Yy ^ int32(uint32(q5)>>8)
	Ju = 3
	Jv = aF + Ju
	Jw = bB - Ju
	if Jw == 0 {
		goto bn
	}
	if Jv&3 == 0 {
		goto bn
	}
	Yz = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+3)))
	YA = *(*int32)(unsafe.Add(a, uint32((Yz^q6)&255<<2)+uint32(_consts[59])))
	Jx = 4
	d5 = aF + Jx
	fd = bB - Jx
	fe = YA ^ int32(uint32(q6)>>8)
y:
	q7 = base.I32_div_u_s(fd, int32(20))
	Jy = q7 - 1
	if Jy == 0 {
		goto kb
	}
	Jz = fe
	d6 = d5
	JA = cG
	JB = cG
	JC = cG
	JD = cG
	JE = Jy
kc:
	YB = *(*int32)(unsafe.Add(a, uint32(d6)))
	jE = YB ^ Jz
	gV = 22
	bh = 1020
	YC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(gV)%32))&bh)+uint32(_consts[60])))
	gW = 14
	YD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(gW)%32))&bh)+uint32(_consts[61])))
	gX = 6
	YE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jE)>>(uint(gX)%32))&bh)+uint32(_consts[62])))
	gY = 255
	gZ = 2
	YF = *(*int32)(unsafe.Add(a, uint32(jE&gY<<(uint(gZ)%32))+uint32(_consts[63])))
	JF = YC ^ (YD ^ (YE ^ YF))
	YG = *(*int32)(unsafe.Add(a, uint32(d6+16)))
	jF = YG ^ JD
	YH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(gV)%32))&bh)+uint32(_consts[60])))
	YI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(gW)%32))&bh)+uint32(_consts[61])))
	YJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jF)>>(uint(gX)%32))&bh)+uint32(_consts[62])))
	YK = *(*int32)(unsafe.Add(a, uint32(jF&gY<<(uint(gZ)%32))+uint32(_consts[63])))
	JG = YH ^ (YI ^ (YJ ^ YK))
	YL = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	jG = YL ^ JC
	YM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(gV)%32))&bh)+uint32(_consts[60])))
	YN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(gW)%32))&bh)+uint32(_consts[61])))
	YO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jG)>>(uint(gX)%32))&bh)+uint32(_consts[62])))
	YP = *(*int32)(unsafe.Add(a, uint32(jG&gY<<(uint(gZ)%32))+uint32(_consts[63])))
	JH = YM ^ (YN ^ (YO ^ YP))
	YQ = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	jH = YQ ^ JA
	YR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(gV)%32))&bh)+uint32(_consts[60])))
	YS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(gW)%32))&bh)+uint32(_consts[61])))
	YT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jH)>>(uint(gX)%32))&bh)+uint32(_consts[62])))
	YU = *(*int32)(unsafe.Add(a, uint32(jH&gY<<(uint(gZ)%32))+uint32(_consts[63])))
	JI = YR ^ (YS ^ (YT ^ YU))
	YV = *(*int32)(unsafe.Add(a, uint32(d6+4)))
	jI = YV ^ JB
	YW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(gV)%32))&bh)+uint32(_consts[60])))
	YX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(gW)%32))&bh)+uint32(_consts[61])))
	YY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jI)>>(uint(gX)%32))&bh)+uint32(_consts[62])))
	YZ = *(*int32)(unsafe.Add(a, uint32(jI&gY<<(uint(gZ)%32))+uint32(_consts[63])))
	JJ = YW ^ (YX ^ (YY ^ YZ))
	JK = JE - 1
	if JK != 0 {
		Jz = JF
		d6 = d6 + 20
		JA = JI
		JB = JJ
		JC = JH
		JD = JG
		JE = JK
		goto kc
	}
	JL = 20
	d7 = d5 + q7*JL - JL
	JM = JF
	JN = JI
	JO = JJ
	JP = JH
	JQ = JG
kd:
	Y0 = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	Y1 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	Y2 = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	Y3 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	Y4 = *(*int32)(unsafe.Add(a, uint32(d7)))
	JR = Y4 ^ JM
	au = 8
	av = 255
	aw = 2
	Y5 = *(*int32)(unsafe.Add(a, uint32(JR&av<<(uint(aw)%32))+uint32(_consts[59])))
	JS = int32(uint32(JR)>>(uint(au)%32)) ^ Y5
	Y6 = *(*int32)(unsafe.Add(a, uint32(JS&av<<(uint(aw)%32))+uint32(_consts[59])))
	JT = int32(uint32(JS)>>(uint(au)%32)) ^ Y6
	Y7 = *(*int32)(unsafe.Add(a, uint32(JT&av<<(uint(aw)%32))+uint32(_consts[59])))
	JU = int32(uint32(JT)>>(uint(au)%32)) ^ Y7
	Y8 = *(*int32)(unsafe.Add(a, uint32(JU&av<<(uint(aw)%32))+uint32(_consts[59])))
	JV = Y3 ^ (Y8 ^ JO) ^ int32(uint32(JU)>>(uint(au)%32))
	Y9 = *(*int32)(unsafe.Add(a, uint32(JV&av<<(uint(aw)%32))+uint32(_consts[59])))
	JW = int32(uint32(JV)>>(uint(au)%32)) ^ Y9
	Za = *(*int32)(unsafe.Add(a, uint32(JW&av<<(uint(aw)%32))+uint32(_consts[59])))
	JX = int32(uint32(JW)>>(uint(au)%32)) ^ Za
	Zb = *(*int32)(unsafe.Add(a, uint32(JX&av<<(uint(aw)%32))+uint32(_consts[59])))
	JY = int32(uint32(JX)>>(uint(au)%32)) ^ Zb
	Zc = *(*int32)(unsafe.Add(a, uint32(JY&av<<(uint(aw)%32))+uint32(_consts[59])))
	JZ = Y2 ^ (Zc ^ JN) ^ int32(uint32(JY)>>(uint(au)%32))
	Zd = *(*int32)(unsafe.Add(a, uint32(JZ&av<<(uint(aw)%32))+uint32(_consts[59])))
	J0 = int32(uint32(JZ)>>(uint(au)%32)) ^ Zd
	Ze = *(*int32)(unsafe.Add(a, uint32(J0&av<<(uint(aw)%32))+uint32(_consts[59])))
	J1 = int32(uint32(J0)>>(uint(au)%32)) ^ Ze
	Zf = *(*int32)(unsafe.Add(a, uint32(J1&av<<(uint(aw)%32))+uint32(_consts[59])))
	J2 = int32(uint32(J1)>>(uint(au)%32)) ^ Zf
	Zg = *(*int32)(unsafe.Add(a, uint32(J2&av<<(uint(aw)%32))+uint32(_consts[59])))
	J3 = Y1 ^ (Zg ^ JP) ^ int32(uint32(J2)>>(uint(au)%32))
	Zh = *(*int32)(unsafe.Add(a, uint32(J3&av<<(uint(aw)%32))+uint32(_consts[59])))
	J4 = int32(uint32(J3)>>(uint(au)%32)) ^ Zh
	Zi = *(*int32)(unsafe.Add(a, uint32(J4&av<<(uint(aw)%32))+uint32(_consts[59])))
	J5 = int32(uint32(J4)>>(uint(au)%32)) ^ Zi
	Zj = *(*int32)(unsafe.Add(a, uint32(J5&av<<(uint(aw)%32))+uint32(_consts[59])))
	J6 = int32(uint32(J5)>>(uint(au)%32)) ^ Zj
	Zk = *(*int32)(unsafe.Add(a, uint32(J6&av<<(uint(aw)%32))+uint32(_consts[59])))
	J7 = Y0 ^ (Zk ^ JQ) ^ int32(uint32(J6)>>(uint(au)%32))
	Zl = *(*int32)(unsafe.Add(a, uint32(J7&av<<(uint(aw)%32))+uint32(_consts[59])))
	J8 = int32(uint32(J7)>>(uint(au)%32)) ^ Zl
	Zm = *(*int32)(unsafe.Add(a, uint32(J8&av<<(uint(aw)%32))+uint32(_consts[59])))
	J9 = int32(uint32(J8)>>(uint(au)%32)) ^ Zm
	Zn = *(*int32)(unsafe.Add(a, uint32(J9&av<<(uint(aw)%32))+uint32(_consts[59])))
	Ka = int32(uint32(J9)>>(uint(au)%32)) ^ Zn
	Zo = *(*int32)(unsafe.Add(a, uint32(Ka&av<<(uint(aw)%32))+uint32(_consts[59])))
	q8 = d7 + 20
	jJ = fd + q7*-20
	q9 = int32(uint32(Ka)>>(uint(au)%32)) ^ Zo
	goto j6
bl:
	d5 = Jq
	fd = Jr
	fe = q3
	goto y
bm:
	d5 = Js
	fd = Jt
	fe = q5
	goto y
bn:
	d5 = Jv
	fd = Jw
	fe = q6
	goto y
kb:
	d7 = d5
	JM = fe
	JN = cG
	JO = cG
	JP = cG
	JQ = cG
	goto kd
j7:
	cb = q8
	Kb = jJ
	ra = q9
ke:
	Zp = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	dd = 255
	cH = 2
	Zq = *(*int32)(unsafe.Add(a, uint32((Zp^ra)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	cc = 8
	Kc = Zq ^ int32(uint32(ra)>>(uint(cc)%32))
	Zr = int32(*(*uint8)(unsafe.Add(a, uint32(cb+1))))
	Zs = *(*int32)(unsafe.Add(a, uint32((Zr^Kc)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Kd = int32(uint32(Kc)>>(uint(cc)%32)) ^ Zs
	Zt = int32(*(*uint8)(unsafe.Add(a, uint32(cb+cH))))
	Zu = *(*int32)(unsafe.Add(a, uint32((Zt^Kd)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Ke = int32(uint32(Kd)>>(uint(cc)%32)) ^ Zu
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(cb+3))))
	Zw = *(*int32)(unsafe.Add(a, uint32((Zv^Ke)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Kf = int32(uint32(Ke)>>(uint(cc)%32)) ^ Zw
	Zx = int32(*(*uint8)(unsafe.Add(a, uint32(cb+4))))
	Zy = *(*int32)(unsafe.Add(a, uint32((Zx^Kf)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Kg = int32(uint32(Kf)>>(uint(cc)%32)) ^ Zy
	Zz = int32(*(*uint8)(unsafe.Add(a, uint32(cb+5))))
	ZA = *(*int32)(unsafe.Add(a, uint32((Zz^Kg)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Kh = int32(uint32(Kg)>>(uint(cc)%32)) ^ ZA
	ZB = int32(*(*uint8)(unsafe.Add(a, uint32(cb+6))))
	ZC = *(*int32)(unsafe.Add(a, uint32((ZB^Kh)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Ki = int32(uint32(Kh)>>(uint(cc)%32)) ^ ZC
	Kj = 7
	ZD = int32(*(*uint8)(unsafe.Add(a, uint32(cb+Kj))))
	ZE = *(*int32)(unsafe.Add(a, uint32((ZD^Ki)&dd<<(uint(cH)%32))+uint32(_consts[59])))
	Kk = int32(uint32(Ki)>>(uint(cc)%32)) ^ ZE
	Kl = cb + cc
	rb = Kb - cc
	if uint32(Kj) < uint32(rb) {
		cb = Kl
		Kb = rb
		ra = Kk
		goto ke
	}
	de = Kl
	df = rb
	jK = Kk
	goto j8
ka:
	ri = bB + aF
	rj = d4 - bB
	goto ap
cs:
	if d8 == 0 {
		S = e
		T = k
		U = jL
		V = b
		W = aG
		X = jM
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	rk = 0
kf:
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(rk+aG))))
	rm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if rm == 0 {
		goto S
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(rm)+36))
	if Kp == 0 {
		goto S
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZU = *(*int32)(unsafe.Add(a, uint32(rm)+40))
	if uint32(ZU) <= uint32(rn) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rn + 1
	*(*uint8)(unsafe.Add(a, uint32(Kp+rn))) = uint8(rl)
S:
	bC = rk + 1
	if uint32(bC) < uint32(d8) {
		goto kg
	}
	Kq = 0
kh:
	if Kq != 0 {
		rk = bC
		goto kf
	}
	ZV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if ZV&2 == 0 {
		goto bo
	}
	ZW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if ZW&4 == 0 {
		goto bo
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cI = 0
	if aG == cI {
		goto ki
	}
	jN = ZX ^ -1
	if 23 <= uint32(bC) {
		goto kj
	}
	rt = aG
	jT = bC
	ru = jN
kk:
	if 8 <= uint32(jT) {
		goto kl
	}
	di = rt
	dj = jT
	jU = ru
km:
	if dj == 0 {
		dk = jU
		goto o
	}
	aba = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	abb = *(*int32)(unsafe.Add(a, uint32((aba^jU)&255<<2)+uint32(_consts[59])))
	rx = abb ^ int32(uint32(jU)>>8)
	if dj == 1 {
		dk = rx
		goto o
	}
	abc = int32(*(*uint8)(unsafe.Add(a, uint32(di)+1)))
	Lo = 2
	abd = *(*int32)(unsafe.Add(a, uint32((abc^rx)&255<<(uint(Lo)%32))+uint32(_consts[59])))
	ry = abd ^ int32(uint32(rx)>>8)
	if dj == Lo {
		dk = ry
		goto o
	}
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(di)+2)))
	abf = *(*int32)(unsafe.Add(a, uint32((abe^ry)&255<<2)+uint32(_consts[59])))
	rz = abf ^ int32(uint32(ry)>>8)
	if dj == 3 {
		dk = rz
		goto o
	}
	abg = int32(*(*uint8)(unsafe.Add(a, uint32(di)+3)))
	abh = *(*int32)(unsafe.Add(a, uint32((abg^rz)&255<<2)+uint32(_consts[59])))
	rA = abh ^ int32(uint32(rz)>>8)
	if dj == 4 {
		dk = rA
		goto o
	}
	abi = int32(*(*uint8)(unsafe.Add(a, uint32(di)+4)))
	abj = *(*int32)(unsafe.Add(a, uint32((abi^rA)&255<<2)+uint32(_consts[59])))
	rB = abj ^ int32(uint32(rA)>>8)
	if dj == 5 {
		dk = rB
		goto o
	}
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(di)+5)))
	abl = *(*int32)(unsafe.Add(a, uint32((abk^rB)&255<<2)+uint32(_consts[59])))
	rC = abl ^ int32(uint32(rB)>>8)
	if dj == 6 {
		dk = rC
		goto o
	}
	abm = int32(*(*uint8)(unsafe.Add(a, uint32(di)+6)))
	abn = *(*int32)(unsafe.Add(a, uint32((abm^rC)&255<<2)+uint32(_consts[59])))
	dk = abn ^ int32(uint32(rC)>>8)
o:
	Lp = dk ^ -1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Lp
bo:
	if rl&255 == 0 {
		goto ko
	}
	x = e
	G = k
	C = l
	K = jL
	y = b
	L = bC + aG
	N = jM
	D = d8 - bC
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
kg:
	Kq = rl & 255
	goto kh
ki:
	Lp = 0
	goto kn
kj:
	if aG&3 == 0 {
		d9 = aG
		ff = bC
		fg = jN
		goto z
	}
	ZY = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	ZZ = *(*int32)(unsafe.Add(a, uint32((ZY^jN)&255<<2)+uint32(_consts[59])))
	ro = ZZ ^ int32(uint32(jN)>>8)
	Kr = 1
	Ks = aG + Kr
	Kt = bC - Kr
	if Kt == 0 {
		goto bp
	}
	if Ks&3 == 0 {
		goto bp
	}
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	rp = 2
	Z1 = *(*int32)(unsafe.Add(a, uint32((Z0^ro)&255<<(uint(rp)%32))+uint32(_consts[59])))
	rq = Z1 ^ int32(uint32(ro)>>8)
	Ku = aG + rp
	Kv = bC - rp
	if Kv == 0 {
		goto bq
	}
	if Ku&3 == 0 {
		goto bq
	}
	Z2 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+2)))
	Z3 = *(*int32)(unsafe.Add(a, uint32((Z2^rq)&255<<2)+uint32(_consts[59])))
	rr = Z3 ^ int32(uint32(rq)>>8)
	Kw = 3
	Kx = aG + Kw
	Ky = bC - Kw
	if Ky == 0 {
		goto br
	}
	if Kx&3 == 0 {
		goto br
	}
	Z4 = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+3)))
	Z5 = *(*int32)(unsafe.Add(a, uint32((Z4^rr)&255<<2)+uint32(_consts[59])))
	Kz = 4
	d9 = aG + Kz
	ff = bC - Kz
	fg = Z5 ^ int32(uint32(rr)>>8)
z:
	rs = base.I32_div_u_s(ff, int32(20))
	KA = rs - 1
	if KA == 0 {
		goto kp
	}
	KB = fg
	ea = d9
	KC = cI
	KD = cI
	KE = cI
	KF = cI
	KG = KA
kq:
	Z6 = *(*int32)(unsafe.Add(a, uint32(ea)))
	jO = Z6 ^ KB
	g0 = 22
	bi = 1020
	Z7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(g0)%32))&bi)+uint32(_consts[60])))
	g1 = 14
	Z8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(g1)%32))&bi)+uint32(_consts[61])))
	g2 = 6
	Z9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jO)>>(uint(g2)%32))&bi)+uint32(_consts[62])))
	g3 = 255
	g4 = 2
	aaa = *(*int32)(unsafe.Add(a, uint32(jO&g3<<(uint(g4)%32))+uint32(_consts[63])))
	KH = Z7 ^ (Z8 ^ (Z9 ^ aaa))
	aab = *(*int32)(unsafe.Add(a, uint32(ea+16)))
	jP = aab ^ KF
	aac = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(g0)%32))&bi)+uint32(_consts[60])))
	aad = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(g1)%32))&bi)+uint32(_consts[61])))
	aae = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jP)>>(uint(g2)%32))&bi)+uint32(_consts[62])))
	aaf = *(*int32)(unsafe.Add(a, uint32(jP&g3<<(uint(g4)%32))+uint32(_consts[63])))
	KI = aac ^ (aad ^ (aae ^ aaf))
	aag = *(*int32)(unsafe.Add(a, uint32(ea+12)))
	jQ = aag ^ KE
	aah = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(g0)%32))&bi)+uint32(_consts[60])))
	aai = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(g1)%32))&bi)+uint32(_consts[61])))
	aaj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jQ)>>(uint(g2)%32))&bi)+uint32(_consts[62])))
	aak = *(*int32)(unsafe.Add(a, uint32(jQ&g3<<(uint(g4)%32))+uint32(_consts[63])))
	KJ = aah ^ (aai ^ (aaj ^ aak))
	aal = *(*int32)(unsafe.Add(a, uint32(ea+8)))
	jR = aal ^ KC
	aam = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(g0)%32))&bi)+uint32(_consts[60])))
	aan = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(g1)%32))&bi)+uint32(_consts[61])))
	aao = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jR)>>(uint(g2)%32))&bi)+uint32(_consts[62])))
	aap = *(*int32)(unsafe.Add(a, uint32(jR&g3<<(uint(g4)%32))+uint32(_consts[63])))
	KK = aam ^ (aan ^ (aao ^ aap))
	aaq = *(*int32)(unsafe.Add(a, uint32(ea+4)))
	jS = aaq ^ KD
	aar = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(g0)%32))&bi)+uint32(_consts[60])))
	aas = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(g1)%32))&bi)+uint32(_consts[61])))
	aat = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jS)>>(uint(g2)%32))&bi)+uint32(_consts[62])))
	aau = *(*int32)(unsafe.Add(a, uint32(jS&g3<<(uint(g4)%32))+uint32(_consts[63])))
	KL = aar ^ (aas ^ (aat ^ aau))
	KM = KG - 1
	if KM != 0 {
		KB = KH
		ea = ea + 20
		KC = KK
		KD = KL
		KE = KJ
		KF = KI
		KG = KM
		goto kq
	}
	KN = 20
	eb = d9 + rs*KN - KN
	KO = KH
	KP = KK
	KQ = KL
	KR = KJ
	KS = KI
kr:
	aav = *(*int32)(unsafe.Add(a, uint32(eb)+16))
	aaw = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	aax = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	aay = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	aaz = *(*int32)(unsafe.Add(a, uint32(eb)))
	KT = aaz ^ KO
	ax = 8
	ay = 255
	az = 2
	aaA = *(*int32)(unsafe.Add(a, uint32(KT&ay<<(uint(az)%32))+uint32(_consts[59])))
	KU = int32(uint32(KT)>>(uint(ax)%32)) ^ aaA
	aaB = *(*int32)(unsafe.Add(a, uint32(KU&ay<<(uint(az)%32))+uint32(_consts[59])))
	KV = int32(uint32(KU)>>(uint(ax)%32)) ^ aaB
	aaC = *(*int32)(unsafe.Add(a, uint32(KV&ay<<(uint(az)%32))+uint32(_consts[59])))
	KW = int32(uint32(KV)>>(uint(ax)%32)) ^ aaC
	aaD = *(*int32)(unsafe.Add(a, uint32(KW&ay<<(uint(az)%32))+uint32(_consts[59])))
	KX = aay ^ (aaD ^ KQ) ^ int32(uint32(KW)>>(uint(ax)%32))
	aaE = *(*int32)(unsafe.Add(a, uint32(KX&ay<<(uint(az)%32))+uint32(_consts[59])))
	KY = int32(uint32(KX)>>(uint(ax)%32)) ^ aaE
	aaF = *(*int32)(unsafe.Add(a, uint32(KY&ay<<(uint(az)%32))+uint32(_consts[59])))
	KZ = int32(uint32(KY)>>(uint(ax)%32)) ^ aaF
	aaG = *(*int32)(unsafe.Add(a, uint32(KZ&ay<<(uint(az)%32))+uint32(_consts[59])))
	K0 = int32(uint32(KZ)>>(uint(ax)%32)) ^ aaG
	aaH = *(*int32)(unsafe.Add(a, uint32(K0&ay<<(uint(az)%32))+uint32(_consts[59])))
	K1 = aax ^ (aaH ^ KP) ^ int32(uint32(K0)>>(uint(ax)%32))
	aaI = *(*int32)(unsafe.Add(a, uint32(K1&ay<<(uint(az)%32))+uint32(_consts[59])))
	K2 = int32(uint32(K1)>>(uint(ax)%32)) ^ aaI
	aaJ = *(*int32)(unsafe.Add(a, uint32(K2&ay<<(uint(az)%32))+uint32(_consts[59])))
	K3 = int32(uint32(K2)>>(uint(ax)%32)) ^ aaJ
	aaK = *(*int32)(unsafe.Add(a, uint32(K3&ay<<(uint(az)%32))+uint32(_consts[59])))
	K4 = int32(uint32(K3)>>(uint(ax)%32)) ^ aaK
	aaL = *(*int32)(unsafe.Add(a, uint32(K4&ay<<(uint(az)%32))+uint32(_consts[59])))
	K5 = aaw ^ (aaL ^ KR) ^ int32(uint32(K4)>>(uint(ax)%32))
	aaM = *(*int32)(unsafe.Add(a, uint32(K5&ay<<(uint(az)%32))+uint32(_consts[59])))
	K6 = int32(uint32(K5)>>(uint(ax)%32)) ^ aaM
	aaN = *(*int32)(unsafe.Add(a, uint32(K6&ay<<(uint(az)%32))+uint32(_consts[59])))
	K7 = int32(uint32(K6)>>(uint(ax)%32)) ^ aaN
	aaO = *(*int32)(unsafe.Add(a, uint32(K7&ay<<(uint(az)%32))+uint32(_consts[59])))
	K8 = int32(uint32(K7)>>(uint(ax)%32)) ^ aaO
	aaP = *(*int32)(unsafe.Add(a, uint32(K8&ay<<(uint(az)%32))+uint32(_consts[59])))
	K9 = aav ^ (aaP ^ KS) ^ int32(uint32(K8)>>(uint(ax)%32))
	aaQ = *(*int32)(unsafe.Add(a, uint32(K9&ay<<(uint(az)%32))+uint32(_consts[59])))
	La = int32(uint32(K9)>>(uint(ax)%32)) ^ aaQ
	aaR = *(*int32)(unsafe.Add(a, uint32(La&ay<<(uint(az)%32))+uint32(_consts[59])))
	Lb = int32(uint32(La)>>(uint(ax)%32)) ^ aaR
	aaS = *(*int32)(unsafe.Add(a, uint32(Lb&ay<<(uint(az)%32))+uint32(_consts[59])))
	Lc = int32(uint32(Lb)>>(uint(ax)%32)) ^ aaS
	aaT = *(*int32)(unsafe.Add(a, uint32(Lc&ay<<(uint(az)%32))+uint32(_consts[59])))
	rt = eb + 20
	jT = ff + rs*-20
	ru = int32(uint32(Lc)>>(uint(ax)%32)) ^ aaT
	goto kk
bp:
	d9 = Ks
	ff = Kt
	fg = ro
	goto z
bq:
	d9 = Ku
	ff = Kv
	fg = rq
	goto z
br:
	d9 = Kx
	ff = Ky
	fg = rr
	goto z
kp:
	eb = d9
	KO = fg
	KP = cI
	KQ = cI
	KR = cI
	KS = cI
	goto kr
kl:
	cd = rt
	Ld = jT
	rv = ru
ks:
	aaU = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	dh = 255
	cJ = 2
	aaV = *(*int32)(unsafe.Add(a, uint32((aaU^rv)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	ce = 8
	Le = aaV ^ int32(uint32(rv)>>(uint(ce)%32))
	aaW = int32(*(*uint8)(unsafe.Add(a, uint32(cd+1))))
	aaX = *(*int32)(unsafe.Add(a, uint32((aaW^Le)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lf = int32(uint32(Le)>>(uint(ce)%32)) ^ aaX
	aaY = int32(*(*uint8)(unsafe.Add(a, uint32(cd+cJ))))
	aaZ = *(*int32)(unsafe.Add(a, uint32((aaY^Lf)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lg = int32(uint32(Lf)>>(uint(ce)%32)) ^ aaZ
	aa0 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+3))))
	aa1 = *(*int32)(unsafe.Add(a, uint32((aa0^Lg)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lh = int32(uint32(Lg)>>(uint(ce)%32)) ^ aa1
	aa2 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+4))))
	aa3 = *(*int32)(unsafe.Add(a, uint32((aa2^Lh)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Li = int32(uint32(Lh)>>(uint(ce)%32)) ^ aa3
	aa4 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+5))))
	aa5 = *(*int32)(unsafe.Add(a, uint32((aa4^Li)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lj = int32(uint32(Li)>>(uint(ce)%32)) ^ aa5
	aa6 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+6))))
	aa7 = *(*int32)(unsafe.Add(a, uint32((aa6^Lj)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lk = int32(uint32(Lj)>>(uint(ce)%32)) ^ aa7
	Ll = 7
	aa8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd+Ll))))
	aa9 = *(*int32)(unsafe.Add(a, uint32((aa8^Lk)&dh<<(uint(cJ)%32))+uint32(_consts[59])))
	Lm = int32(uint32(Lk)>>(uint(ce)%32)) ^ aa9
	Ln = cd + ce
	rw = Ld - ce
	if uint32(Ll) < uint32(rw) {
		cd = Ln
		Ld = rw
		rv = Lm
		goto ks
	}
	di = Ln
	dj = rw
	jU = Lm
	goto km
ko:
	rD = bC + aG
	rE = d8 - bC
	goto ao
co:
	if 15 < uint32(cK) {
		goto kt
	}
	if fh == 0 {
		S = e
		T = k
		U = cK
		V = b
		W = dl
		X = g5
		Y = j
		Z = l
		aa = i
		ab = n
		ac = h
		ad = p
		goto c
	}
	rF = cK + 8
	Ls = 1
	Lt = dl + Ls
	Lu = fh - Ls
	abo = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	rG = int32(int64(abo<<(uint(cK)%32)) + int64(g5))
	if 7 < uint32(cK) {
		goto ku
	}
	if Lu == 0 {
		goto kv
	}
	Lv = 2
	abp = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+1)))
	jV = dl + Lv
	rH = cK | 16
	jW = int32(int64(abp<<(uint(rF)%32)) + int64(rG))
	jX = fh - Lv
bs:
	abq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if abq&4 == 0 {
		goto bt
	}
	abr = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if jW == abr {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16209
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8743259
	abs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = abs
	q = rH
	r = jV
	s = jW
	t = jX
	F = o
	d = q
	c = r
	g = s
	f = t
	goto a
kt:
	jV = dl
	rH = cK
	jW = g5
	jX = fh
	goto bs
ku:
	jV = Lt
	rH = rF
	jW = rG
	jX = Lu
	goto bs
kv:
	x = e
	G = k
	C = l
	K = rF
	y = b
	L = Lt
	N = rG
	D = 0
	H = j
	A = i
	B = n
	I = h
	J = p
	goto b
bt:
	Lw = 0
	Lx = Lw
	Ly = jV
	Lz = Lw
	LA = jX
	goto cp
cq:
	LB = 1
	*(*int32)(unsafe.Add(a, uint32(rI)+48)) = LB
	*(*int32)(unsafe.Add(a, uint32(rI)+44)) = int32(uint32(Lr)>>9) & LB
	goto cr
ch:
	fj = bD
	g6 = by
	fk = fi
	fl = cL
	goto t
ci:
	fj = LF
	g6 = rK
	fk = rL
	fl = LG
	goto t
cj:
	x = e
	G = k
	C = l
	K = rK
	y = b
	L = LF
	N = rL
	D = 0
	H = j
	A = i
	B = ec
	I = h
	J = p
	goto b
ck:
	fj = LI
	g6 = rM
	fk = rN
	fl = LJ
	goto t
cl:
	x = e
	G = k
	C = l
	K = rM
	y = b
	L = LI
	N = rN
	D = 0
	H = j
	A = i
	B = ec
	I = h
	J = p
	goto b
cm:
	fj = LL
	g6 = rO
	fk = rP
	fl = LM
	goto t
cn:
	x = e
	G = k
	C = l
	K = rO
	y = b
	L = LL
	N = rP
	D = 0
	H = j
	A = i
	B = ec
	I = h
	J = p
	goto b
an:
	goto cg
bU:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16210
	OE = I
	goto ai
bT:
	return 0
bV:
	cM = 0
	if aN == cM {
		goto kw
	}
	jY = rU ^ -1
	if 23 <= uint32(aA) {
		goto kx
	}
	r0 = aN
	j4 = aA
	r1 = jY
ky:
	if 8 <= uint32(j4) {
		goto kz
	}
	dn = r0
	do = j4
	j5 = r1
kA:
	if do == 0 {
		dp = j5
		goto p
	}
	acX = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	acY = *(*int32)(unsafe.Add(a, uint32((acX^j5)&255<<2)+uint32(_consts[59])))
	r4 = acY ^ int32(uint32(j5)>>8)
	if do == 1 {
		dp = r4
		goto p
	}
	acZ = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+1)))
	MU = 2
	ac0 = *(*int32)(unsafe.Add(a, uint32((acZ^r4)&255<<(uint(MU)%32))+uint32(_consts[59])))
	r5 = ac0 ^ int32(uint32(r4)>>8)
	if do == MU {
		dp = r5
		goto p
	}
	ac1 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+2)))
	ac2 = *(*int32)(unsafe.Add(a, uint32((ac1^r5)&255<<2)+uint32(_consts[59])))
	r6 = ac2 ^ int32(uint32(r5)>>8)
	if do == 3 {
		dp = r6
		goto p
	}
	ac3 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+3)))
	ac4 = *(*int32)(unsafe.Add(a, uint32((ac3^r6)&255<<2)+uint32(_consts[59])))
	r7 = ac4 ^ int32(uint32(r6)>>8)
	if do == 4 {
		dp = r7
		goto p
	}
	ac5 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	ac6 = *(*int32)(unsafe.Add(a, uint32((ac5^r7)&255<<2)+uint32(_consts[59])))
	r8 = ac6 ^ int32(uint32(r7)>>8)
	if do == 5 {
		dp = r8
		goto p
	}
	ac7 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+5)))
	ac8 = *(*int32)(unsafe.Add(a, uint32((ac7^r8)&255<<2)+uint32(_consts[59])))
	r9 = ac8 ^ int32(uint32(r8)>>8)
	if do == 6 {
		dp = r9
		goto p
	}
	ac9 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+6)))
	ada = *(*int32)(unsafe.Add(a, uint32((ac9^r9)&255<<2)+uint32(_consts[59])))
	dp = ada ^ int32(uint32(r9)>>8)
p:
	MV = dp ^ -1
kB:
	sA = MV
	goto bZ
kw:
	MV = 0
	goto kB
kx:
	if aN&3 == 0 {
		ed = aN
		fn = aA
		fo = jY
		goto A
	}
	abL = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	abM = *(*int32)(unsafe.Add(a, uint32((abL^jY)&255<<2)+uint32(_consts[59])))
	rV = abM ^ int32(uint32(jY)>>8)
	LV = 1
	LW = aN + LV
	LX = aA - LV
	if LX == 0 {
		goto bu
	}
	if LW&3 == 0 {
		goto bu
	}
	abN = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	rW = 2
	abO = *(*int32)(unsafe.Add(a, uint32((abN^rV)&255<<(uint(rW)%32))+uint32(_consts[59])))
	rX = abO ^ int32(uint32(rV)>>8)
	LY = aN + rW
	LZ = aA - rW
	if LZ == 0 {
		goto bv
	}
	if LY&3 == 0 {
		goto bv
	}
	abP = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+2)))
	abQ = *(*int32)(unsafe.Add(a, uint32((abP^rX)&255<<2)+uint32(_consts[59])))
	rY = abQ ^ int32(uint32(rX)>>8)
	L0 = 3
	L2 = aN + L0
	L3 = aA - L0
	if L3 == 0 {
		goto bw
	}
	if L2&3 == 0 {
		goto bw
	}
	abR = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+3)))
	abS = *(*int32)(unsafe.Add(a, uint32((abR^rY)&255<<2)+uint32(_consts[59])))
	L4 = 4
	ed = aN + L4
	fn = aA - L4
	fo = abS ^ int32(uint32(rY)>>8)
A:
	rZ = base.I32_div_u_s(fn, int32(20))
	L5 = rZ - 1
	if L5 == 0 {
		goto kC
	}
	L6 = fo
	ee = ed
	L7 = cM
	L8 = cM
	Ma = cM
	Mb = cM
	Mc = L5
kD:
	abT = *(*int32)(unsafe.Add(a, uint32(ee)))
	jZ = abT ^ L6
	g8 = 22
	bj = 1020
	abU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jZ)>>(uint(g8)%32))&bj)+uint32(_consts[60])))
	g9 = 14
	abV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jZ)>>(uint(g9)%32))&bj)+uint32(_consts[61])))
	ha = 6
	abW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(jZ)>>(uint(ha)%32))&bj)+uint32(_consts[62])))
	hb = 255
	hc = 2
	abX = *(*int32)(unsafe.Add(a, uint32(jZ&hb<<(uint(hc)%32))+uint32(_consts[63])))
	Md = abU ^ (abV ^ (abW ^ abX))
	abY = *(*int32)(unsafe.Add(a, uint32(ee+16)))
	j0 = abY ^ Mb
	abZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j0)>>(uint(g8)%32))&bj)+uint32(_consts[60])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j0)>>(uint(g9)%32))&bj)+uint32(_consts[61])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j0)>>(uint(ha)%32))&bj)+uint32(_consts[62])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(j0&hb<<(uint(hc)%32))+uint32(_consts[63])))
	Me = abZ ^ (ab0 ^ (ab1 ^ ab2))
	ab3 = *(*int32)(unsafe.Add(a, uint32(ee+12)))
	j1 = ab3 ^ Ma
	ab4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j1)>>(uint(g8)%32))&bj)+uint32(_consts[60])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j1)>>(uint(g9)%32))&bj)+uint32(_consts[61])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j1)>>(uint(ha)%32))&bj)+uint32(_consts[62])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(j1&hb<<(uint(hc)%32))+uint32(_consts[63])))
	Mf = ab4 ^ (ab5 ^ (ab6 ^ ab7))
	ab8 = *(*int32)(unsafe.Add(a, uint32(ee+8)))
	j2 = ab8 ^ L7
	ab9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>(uint(g8)%32))&bj)+uint32(_consts[60])))
	aca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>(uint(g9)%32))&bj)+uint32(_consts[61])))
	acb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j2)>>(uint(ha)%32))&bj)+uint32(_consts[62])))
	acc = *(*int32)(unsafe.Add(a, uint32(j2&hb<<(uint(hc)%32))+uint32(_consts[63])))
	Mg = ab9 ^ (aca ^ (acb ^ acc))
	acd = *(*int32)(unsafe.Add(a, uint32(ee+4)))
	j3 = acd ^ L8
	ace = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j3)>>(uint(g8)%32))&bj)+uint32(_consts[60])))
	acf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j3)>>(uint(g9)%32))&bj)+uint32(_consts[61])))
	acg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j3)>>(uint(ha)%32))&bj)+uint32(_consts[62])))
	ach = *(*int32)(unsafe.Add(a, uint32(j3&hb<<(uint(hc)%32))+uint32(_consts[63])))
	Mh = ace ^ (acf ^ (acg ^ ach))
	Mi = Mc - 1
	if Mi != 0 {
		L6 = Md
		ee = ee + 20
		L7 = Mg
		L8 = Mh
		Ma = Mf
		Mb = Me
		Mc = Mi
		goto kD
	}
	Mj = 20
	ef = ed + rZ*Mj - Mj
	Mk = Md
	Ml = Mg
	Mm = Mh
	Mn = Mf
	Mo = Me
kE:
	aci = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	acj = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	ack = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	acl = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	acm = *(*int32)(unsafe.Add(a, uint32(ef)))
	Mp = acm ^ Mk
	aB = 8
	aC = 255
	aD = 2
	acn = *(*int32)(unsafe.Add(a, uint32(Mp&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mq = int32(uint32(Mp)>>(uint(aB)%32)) ^ acn
	aco = *(*int32)(unsafe.Add(a, uint32(Mq&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mr = int32(uint32(Mq)>>(uint(aB)%32)) ^ aco
	acp = *(*int32)(unsafe.Add(a, uint32(Mr&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Ms = int32(uint32(Mr)>>(uint(aB)%32)) ^ acp
	acq = *(*int32)(unsafe.Add(a, uint32(Ms&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mt = acl ^ (acq ^ Mm) ^ int32(uint32(Ms)>>(uint(aB)%32))
	acr = *(*int32)(unsafe.Add(a, uint32(Mt&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mu = int32(uint32(Mt)>>(uint(aB)%32)) ^ acr
	acs = *(*int32)(unsafe.Add(a, uint32(Mu&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mv = int32(uint32(Mu)>>(uint(aB)%32)) ^ acs
	act = *(*int32)(unsafe.Add(a, uint32(Mv&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mw = int32(uint32(Mv)>>(uint(aB)%32)) ^ act
	acu = *(*int32)(unsafe.Add(a, uint32(Mw&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mx = ack ^ (acu ^ Ml) ^ int32(uint32(Mw)>>(uint(aB)%32))
	acv = *(*int32)(unsafe.Add(a, uint32(Mx&aC<<(uint(aD)%32))+uint32(_consts[59])))
	My = int32(uint32(Mx)>>(uint(aB)%32)) ^ acv
	acw = *(*int32)(unsafe.Add(a, uint32(My&aC<<(uint(aD)%32))+uint32(_consts[59])))
	Mz = int32(uint32(My)>>(uint(aB)%32)) ^ acw
	acx = *(*int32)(unsafe.Add(a, uint32(Mz&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MA = int32(uint32(Mz)>>(uint(aB)%32)) ^ acx
	acy = *(*int32)(unsafe.Add(a, uint32(MA&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MB = acj ^ (acy ^ Mn) ^ int32(uint32(MA)>>(uint(aB)%32))
	acz = *(*int32)(unsafe.Add(a, uint32(MB&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MC = int32(uint32(MB)>>(uint(aB)%32)) ^ acz
	acA = *(*int32)(unsafe.Add(a, uint32(MC&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MD = int32(uint32(MC)>>(uint(aB)%32)) ^ acA
	acB = *(*int32)(unsafe.Add(a, uint32(MD&aC<<(uint(aD)%32))+uint32(_consts[59])))
	ME = int32(uint32(MD)>>(uint(aB)%32)) ^ acB
	acC = *(*int32)(unsafe.Add(a, uint32(ME&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MF = aci ^ (acC ^ Mo) ^ int32(uint32(ME)>>(uint(aB)%32))
	acD = *(*int32)(unsafe.Add(a, uint32(MF&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MG = int32(uint32(MF)>>(uint(aB)%32)) ^ acD
	acE = *(*int32)(unsafe.Add(a, uint32(MG&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MH = int32(uint32(MG)>>(uint(aB)%32)) ^ acE
	acF = *(*int32)(unsafe.Add(a, uint32(MH&aC<<(uint(aD)%32))+uint32(_consts[59])))
	MI = int32(uint32(MH)>>(uint(aB)%32)) ^ acF
	acG = *(*int32)(unsafe.Add(a, uint32(MI&aC<<(uint(aD)%32))+uint32(_consts[59])))
	r0 = ef + 20
	j4 = fn + rZ*-20
	r1 = int32(uint32(MI)>>(uint(aB)%32)) ^ acG
	goto ky
bu:
	ed = LW
	fn = LX
	fo = rV
	goto A
bv:
	ed = LY
	fn = LZ
	fo = rX
	goto A
bw:
	ed = L2
	fn = L3
	fo = rY
	goto A
kC:
	ef = ed
	Mk = fo
	Ml = cM
	Mm = cM
	Mn = cM
	Mo = cM
	goto kE
kz:
	cf = r0
	MJ = j4
	r2 = r1
kF:
	acH = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	dm = 255
	cN = 2
	acI = *(*int32)(unsafe.Add(a, uint32((acH^r2)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	cg = 8
	MK = acI ^ int32(uint32(r2)>>(uint(cg)%32))
	acJ = int32(*(*uint8)(unsafe.Add(a, uint32(cf+1))))
	acK = *(*int32)(unsafe.Add(a, uint32((acJ^MK)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	ML = int32(uint32(MK)>>(uint(cg)%32)) ^ acK
	acL = int32(*(*uint8)(unsafe.Add(a, uint32(cf+cN))))
	acM = *(*int32)(unsafe.Add(a, uint32((acL^ML)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MM = int32(uint32(ML)>>(uint(cg)%32)) ^ acM
	acN = int32(*(*uint8)(unsafe.Add(a, uint32(cf+3))))
	acO = *(*int32)(unsafe.Add(a, uint32((acN^MM)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MN = int32(uint32(MM)>>(uint(cg)%32)) ^ acO
	acP = int32(*(*uint8)(unsafe.Add(a, uint32(cf+4))))
	acQ = *(*int32)(unsafe.Add(a, uint32((acP^MN)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MO = int32(uint32(MN)>>(uint(cg)%32)) ^ acQ
	acR = int32(*(*uint8)(unsafe.Add(a, uint32(cf+5))))
	acS = *(*int32)(unsafe.Add(a, uint32((acR^MO)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MP = int32(uint32(MO)>>(uint(cg)%32)) ^ acS
	acT = int32(*(*uint8)(unsafe.Add(a, uint32(cf+6))))
	acU = *(*int32)(unsafe.Add(a, uint32((acT^MP)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MQ = int32(uint32(MP)>>(uint(cg)%32)) ^ acU
	MR = 7
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(cf+MR))))
	acW = *(*int32)(unsafe.Add(a, uint32((acV^MQ)&dm<<(uint(cN)%32))+uint32(_consts[59])))
	MS = int32(uint32(MQ)>>(uint(cg)%32)) ^ acW
	MT = cf + cg
	r3 = MJ - cg
	if uint32(MR) < uint32(r3) {
		cf = MT
		MJ = r3
		r2 = MS
		goto kF
	}
	dn = MT
	do = r3
	j5 = MS
	goto kA
bW:
	adb = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	sa = fp + adb
	if 65520 < uint32(sa) {
		goto kG
	}
	sb = sa
kH:
	MW = sb + fq
	MX = MW << 16
	if 65520 < uint32(MW) {
		goto kI
	}
	MY = MX
kJ:
	sz = MY | sb
	goto al
kG:
	sb = sa - 65521
	goto kH
kI:
	MY = MX + 983040
	goto kJ
bX:
	if 16 <= uint32(aA) {
		goto kK
	}
	if aA == 0 {
		he = fp
		sq = fq
		goto bx
	}
	NN = aA & 3
	if NN == 0 {
		goto kL
	}
	NO = aA
	sk = aN
	NP = fp
	NQ = fq
	NR = NN
kM:
	sl = 1
	NS = sk + sl
	NT = NO - sl
	adI = int32(*(*uint8)(unsafe.Add(a, uint32(sk))))
	sm = NP + adI
	NU = sm + NQ
	NV = NR - sl
	if NV != 0 {
		NO = NT
		sk = NS
		NP = sm
		NQ = NU
		NR = NV
		goto kM
	}
	NW = NT
	NX = NS
	sn = sm
	so = NU
kN:
	if uint32(aA) < 4 {
		he = sn
		sq = so
		goto bx
	}
	NY = NW
	fs = NX
	NZ = sn
	N0 = so
kO:
	adJ = int32(*(*uint8)(unsafe.Add(a, uint32(fs))))
	N1 = NZ + adJ
	adK = int32(*(*uint8)(unsafe.Add(a, uint32(fs+1))))
	N2 = N1 + adK
	adL = int32(*(*uint8)(unsafe.Add(a, uint32(fs+2))))
	N3 = N2 + adL
	adM = int32(*(*uint8)(unsafe.Add(a, uint32(fs+3))))
	sp = N3 + adM
	N4 = sp + (N3 + (N2 + (N0 + N1)))
	N5 = 4
	N6 = NY - N5
	if N6 != 0 {
		NY = N6
		fs = fs + N5
		NZ = sp
		N0 = N4
		goto kO
	}
	he = sp
	sq = N4
bx:
	N7 = 65521
	adN = base.I32_rem_u_s(sq, N7)
	if 65520 < uint32(he) {
		goto kP
	}
	N8 = he
kQ:
	sz = adN<<16 | N8
	goto al
by:
	Ov = Ou<<16 | Ot
	goto bY
T:
	Os = 65521
	adT = base.I32_rem_u_s(sy, Os)
	adU = base.I32_rem_u_s(sx, Os)
	Ot = adU
	Ou = adT
	goto by
bz:
	if uint32(hd) < 4 {
		sx = su
		sy = sv
		goto T
	}
	Oj = Oh
	ft = Oi
	Ok = su
	Ol = sv
kR:
	adP = int32(*(*uint8)(unsafe.Add(a, uint32(ft))))
	Om = Ok + adP
	adQ = int32(*(*uint8)(unsafe.Add(a, uint32(ft+1))))
	On = Om + adQ
	adR = int32(*(*uint8)(unsafe.Add(a, uint32(ft+2))))
	Oo = On + adR
	adS = int32(*(*uint8)(unsafe.Add(a, uint32(ft+3))))
	sw = Oo + adS
	Op = sw + (Oo + (On + (Ol + Om)))
	Oq = 4
	Or = Oj - Oq
	if Or != 0 {
		Oj = Or
		ft = ft + Oq
		Ok = sw
		Ol = Op
		goto kR
	}
	sx = sw
	sy = Op
	goto T
kS:
	N9 = hd
	sr = sh
	Oa = si
	Ob = sj
	Oc = NM
kT:
	ss = 1
	Od = sr + ss
	Oe = N9 - ss
	adO = int32(*(*uint8)(unsafe.Add(a, uint32(sr))))
	st = Oa + adO
	Of = st + Ob
	Og = Oc - ss
	if Og != 0 {
		N9 = Oe
		sr = Od
		Oa = st
		Ob = Of
		Oc = Og
		goto kT
	}
	Oh = Oe
	Oi = Od
	su = st
	sv = Of
	goto bz
kK:
	if 5552 <= uint32(aA) {
		goto kU
	}
	Nn = aN
	No = aA
	Np = fp
	Nq = fq
kV:
	aO = Nn
	Nr = No
	Ns = Np
	Nt = Nq
kW:
	ads = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	Nu = Ns + ads
	adt = int32(*(*uint8)(unsafe.Add(a, uint32(aO+1))))
	Nv = Nu + adt
	adu = int32(*(*uint8)(unsafe.Add(a, uint32(aO+2))))
	Nw = Nv + adu
	adv = int32(*(*uint8)(unsafe.Add(a, uint32(aO+3))))
	Nx = Nw + adv
	adw = int32(*(*uint8)(unsafe.Add(a, uint32(aO+4))))
	Ny = Nx + adw
	adx = int32(*(*uint8)(unsafe.Add(a, uint32(aO+5))))
	Nz = Ny + adx
	ady = int32(*(*uint8)(unsafe.Add(a, uint32(aO+6))))
	NA = Nz + ady
	adz = int32(*(*uint8)(unsafe.Add(a, uint32(aO+7))))
	NB = NA + adz
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(aO+8))))
	NC = NB + adA
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(aO+9))))
	ND = NC + adB
	adC = int32(*(*uint8)(unsafe.Add(a, uint32(aO+10))))
	NE = ND + adC
	adD = int32(*(*uint8)(unsafe.Add(a, uint32(aO+11))))
	NF = NE + adD
	adE = int32(*(*uint8)(unsafe.Add(a, uint32(aO+12))))
	NG = NF + adE
	adF = int32(*(*uint8)(unsafe.Add(a, uint32(aO+13))))
	NH = NG + adF
	adG = int32(*(*uint8)(unsafe.Add(a, uint32(aO+14))))
	NI = NH + adG
	NJ = 15
	adH = int32(*(*uint8)(unsafe.Add(a, uint32(aO+NJ))))
	j8 = NI + adH
	sg = Nu + Nt + Nv + Nw + Nx + Ny + Nz + NA + NB + NC + ND + NE + NF + NG + NH + NI + j8
	NK = 16
	NL = aO + NK
	j9 = Nr - NK
	if uint32(NJ) < uint32(j9) {
		aO = NL
		Nr = j9
		Ns = j8
		Nt = sg
		goto kW
	}
	if j9 == 0 {
		sx = j8
		sy = sg
		goto T
	}
	sh = NL
	hd = j9
	si = j8
	sj = sg
kX:
	NM = hd & 3
	if NM != 0 {
		goto kS
	}
	Oh = hd
	Oi = sh
	su = si
	sv = sj
	goto bz
kU:
	sc = aN
	MZ = aA
	M0 = fp
	M1 = fq
kY:
	M2 = M0
	M3 = M1
	sd = 0
kZ:
	bb = sc + sd
	adc = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	M4 = M2 + adc
	add = int32(*(*uint8)(unsafe.Add(a, uint32(bb+1))))
	M5 = M4 + add
	ade = int32(*(*uint8)(unsafe.Add(a, uint32(bb+2))))
	M6 = M5 + ade
	adf = int32(*(*uint8)(unsafe.Add(a, uint32(bb+3))))
	M7 = M6 + adf
	adg = int32(*(*uint8)(unsafe.Add(a, uint32(bb+4))))
	M8 = M7 + adg
	adh = int32(*(*uint8)(unsafe.Add(a, uint32(bb+5))))
	M9 = M8 + adh
	adi = int32(*(*uint8)(unsafe.Add(a, uint32(bb+6))))
	Na = M9 + adi
	adj = int32(*(*uint8)(unsafe.Add(a, uint32(bb+7))))
	Nb = Na + adj
	adk = int32(*(*uint8)(unsafe.Add(a, uint32(bb+8))))
	Nc = Nb + adk
	adl = int32(*(*uint8)(unsafe.Add(a, uint32(bb+9))))
	Nd = Nc + adl
	adm = int32(*(*uint8)(unsafe.Add(a, uint32(bb+10))))
	Ne = Nd + adm
	adn = int32(*(*uint8)(unsafe.Add(a, uint32(bb+11))))
	Nf = Ne + adn
	ado = int32(*(*uint8)(unsafe.Add(a, uint32(bb+12))))
	Ng = Nf + ado
	adp = int32(*(*uint8)(unsafe.Add(a, uint32(bb+13))))
	Nh = Ng + adp
	adq = int32(*(*uint8)(unsafe.Add(a, uint32(bb+14))))
	Ni = Nh + adq
	adr = int32(*(*uint8)(unsafe.Add(a, uint32(bb+15))))
	se = Ni + adr
	Nj = M4 + M3 + M5 + M6 + M7 + M8 + M9 + Na + Nb + Nc + Nd + Ne + Nf + Ng + Nh + Ni + se
	Nk = sd + 16
	if Nk != 5552 {
		M2 = se
		M3 = Nj
		sd = Nk
		goto kZ
	}
	Nl = 65521
	j6 = base.I32_rem_u_s(Nj, Nl)
	j7 = base.I32_rem_u_s(se, Nl)
	Nm = 5552
	sf = sc + Nm
	fr = MZ - Nm
	if 5551 < uint32(fr) {
		sc = sf
		MZ = fr
		M0 = j7
		M1 = j6
		goto kY
	}
	if fr == 0 {
		Ot = j7
		Ou = j6
		goto by
	}
	if uint32(fr) < 16 {
		sh = sf
		hd = fr
		si = j7
		sj = j6
		goto kX
	}
	Nn = sf
	No = fr
	Np = j7
	Nq = j6
	goto kV
kL:
	NW = aA
	NX = aN
	sn = fp
	so = fq
	goto kN
kP:
	N8 = he - N7
	goto kQ
b0:
	Ow = 64
	goto b1
b2:
	Ox = 128
	goto b3
b4:
	Oz = Oy
	goto b5
b6:
	OA = Oy
	goto b7
b8:
	sC = C
	goto b9
ca:
	OB = sC
	goto cb
cc:
	OC = OB
	goto cd
ce:
	OD = sC
	goto cf
}
func Fn16843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, bM, b, ax, bN, bO, bP, bQ, bR, bS, bT, bU, bV, ay, j, bW int32
	var bX, bY, h, az, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, aA, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, aB, cu, aC, g, i, cv, cw, U, u, cx, cy, cz int32
	var c, cA, cB, cC, cD, cE, aD, cF, aE, k, V, v, cG, cH, cI, l int32
	var cJ, cK, aF, cL, cM, cN, cO, cP, cQ, aG, cR, cS, cT, cU, cV, cW int32
	var aH, aI, cX, aJ, aK, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, w, da, aL, db, aM, dc, W, x, dd, de, df, X, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, aN, dp, aO, n, dq, Y, y, dr, ds, dt int32
	var z, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, aP, dE, aQ, dF, aR int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, Z, dX, dY, dZ, d0, d1, d2, d3, aS, d4, d5, d6, d7, d8, aT int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, aa, ei, aU, ej, aV, ek, ab int32
	var A, el, em, en, ac, eo, ep, eq, er, es, aW, et, aX, eu, ev, o int32
	var ew, ad, B, ex, ey, ez, C, eA, eB, eC, eD, eE, eF, aY, eG, aZ int32
	var eH, a0, d, ae, a1, eI, a2, eJ, D, eK, eL, af, a3, eM, a4, eN int32
	var E, eO, eP, ag, a5, eQ, a6, eR, F, ah, a7, eS, a8, eT, G, ai int32
	var a9, eU, ba, eV, H, aj, bb, eW, bc, eX, I, eY, eZ, ak, bd, e0 int32
	var be, e1, J, e2, e3, e4, e5, al, bf, e6, bg, e7, K, e8, e9, fa int32
	var fb, am, bh, fc, bi, fd, L, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var an, fn, bj, fo, bk, fp, ao, N, fq, fr, fs, ap, ft, fu, fv, fw int32
	var fx, fy, bl, fz, bm, fA, fB, p, fC, aq, O, fD, fE, fF, P, fG int32
	var fH, fI, fJ, fK, fL, fM, bn, fN, bo, fO, bp, ar, bq, Q, q, as int32
	var r, br, fP, bs, fQ, s, fR, fS, fT, fU, fV, bt, bu, at, fW, fX int32
	var fY, fZ, f0, bv, f1, bw, au, R, f2, f3, f4, av, f5, f6, f7, f8 int32
	var bx, f9, by, t, aw, S, ga, gb, gc, T, gd, ge, gf, gg, gh, gi int32
	var bz, bA, gj, bB, bC, bD, gk, bE, gl, gm, e int32
	var gn, bF, bG, bH, bI, gp, bJ, gq, gr, gs, bK, gt, bL, gu, gv int64
	f = 0
	bM = m.G0
	b = bM - 400
	m.G0 = b
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax != 0 {
		goto O
	}
P:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < bR {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = l3
	bU = Fn14335(m, l2, 9338868, b+352)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if 0 < bU {
		goto B
	}
	e = f
c:
	m.G0 = b + 400
	return e
O:
	bN = Fn14096(m, b+384, ax)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 1 {
		e = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 9357320
	gn = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gn
	bP = Fn14335(m, l2, 9339581, b+368)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP <= 0 {
		e = f
		goto c
	}
	goto P
a:
	return 0
B:
	ay = l3 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	switch bW {
	case 0:
		goto R
	case 1:
		goto S
	default:
		e = f
		goto c
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l3
	bS = Fn14335(m, l2, 9338849, b+336)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if 0 < bS {
		goto B
	}
	e = f
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ay
	cs = Fn14335(m, l2, 9339066, b+320)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	if cs <= 0 {
		e = f
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aB == 0 {
		goto T
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = cu
U:
	if 0 < aC {
		goto V
	}
W:
	gl = Fn14312(m, l2, 9356698)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	e = gl
	goto c
R:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	bX = Fn14335(m, l2, 9298261, b+16)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if bX <= 0 {
		e = f
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)+4))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bZ != 0 {
		goto X
	}
	if az != 0 {
		goto Y
	}
	co = Fn14312(m, l2, 9244920)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co <= 0 {
		e = f
		goto c
	}
j:
	cq = Fn14312(m, l2, 9356698)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	e = cq
	goto c
X:
	if az != 0 {
		goto Z
	}
	ca = Fn14312(m, l2, 9292980)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	if ca == 0 {
		e = f
		goto c
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	cd = Fn14594(m, l2, cc)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	if cd == 0 {
		e = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	cf = *(*int32)(unsafe.Add(a, uint32(aA)))
	cg = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(b))) = cf
	ch = Fn14335(m, l2, 8558284, b)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if 0 < ch {
		goto j
	}
	e = f
	goto c
Z:
	b0 = Fn14312(m, l2, 9293514)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	if b0 == 0 {
		e = f
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	b3 = Fn14594(m, l2, b2)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if b3 == 0 {
		e = f
		goto c
	}
	b5 = Fn14312(m, l2, 9294729)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		e = f
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b8 = Fn14594(m, l2, b7)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	if b8 != 0 {
		goto j
	}
	e = f
	goto c
Y:
	cj = Fn14312(m, l2, 9293680)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if cj == 0 {
		e = f
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cm = Fn14594(m, l2, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != 0 {
		goto j
	}
	e = f
	goto c
T:
	aC = -1
	goto U
V:
	g = l3 + 12
	i = 0
aa:
	if i == 0 {
		goto ab
	}
	cv = Fn14312(m, l2, 9356698)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	if cv == 0 {
		e = 0
		goto c
	}
ab:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = 0
	if U == u {
		c = u
		goto k
	}
	if i < 0 {
		c = u
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(U)))
	if cx <= i {
		c = u
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+i<<2)))
	c = cz
k:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = l3 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 9357320
	cA = Fn14335(m, l2, 9338946, b+304)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	if cA <= 0 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g
	cD = Fn14335(m, l2, 9338644, b+288)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if cD <= 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == 0 {
		goto ac
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = cF
ad:
	if aE <= 0 {
		goto C
	}
	k = 0
ae:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	v = 0
	if V == v {
		l = v
		goto l
	}
	if k < 0 {
		l = v
		goto l
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if cG <= k {
		l = v
		goto l
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+k<<2)))
	l = cI
l:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3 + 16
	cJ = Fn14335(m, l2, 8558373, b+272)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ <= 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if aF != 0 {
		goto af
	}
	cN = Fn14312(m, l2, 9210452)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN == 0 {
		goto b
	}
ag:
	cP = Fn14312(m, l2, 9299365)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	if cP == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aG != 0 {
		goto ah
	}
	cT = Fn14312(m, l2, 9160144)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT == 0 {
		goto b
	}
ai:
	cV = Fn14312(m, l2, 9356698)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	if cV == 0 {
		goto b
	}
	aH = k + 1
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cX
ak:
	if aH < aJ {
		k = aH
		goto ae
	}
C:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 0 {
		goto al
	}
am:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT != 0 {
		goto an
	}
ao:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fk != 0 {
		goto ap
	}
aq:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if fY == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	fZ = Fn14335(m, l2, 9297140, b - -64)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	if fZ <= 0 {
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bv == 0 {
		goto ar
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = f1
as:
	if bw <= 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = 0
	if au == R {
		av = R
		goto D
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f2 <= R {
		av = R
		goto D
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+0)))
	av = f4
D:
	f5 = Fn14096(m, b+392, av)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	if f5 == 0 {
		goto b
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	f7 = Fn14335(m, l2, 8886634, b+48)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	if f7 <= 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx == 0 {
		goto at
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = f9
au:
	if by < 2 {
		goto m
	}
	t = 1
av:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = 0
	if aw == S {
		T = S
		goto n
	}
	if t < 0 {
		T = S
		goto n
	}
	ga = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ga <= t {
		T = S
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(gb+t<<2)))
	T = gc
n:
	gd = Fn14096(m, b+392, T)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	if gd == 0 {
		goto b
	}
	gf = Fn14312(m, l2, 9299655)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	if gf == 0 {
		goto b
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gh = Fn14335(m, l2, 8886634, b+32)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	if gh <= 0 {
		goto b
	}
	bz = t + 1
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bA == 0 {
		goto aw
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gj
ax:
	if bz < bB {
		t = bz
		goto av
	}
m:
	bC = i + 1
	bD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bD == 0 {
		goto ay
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = gk
az:
	if bC < bE {
		i = bC
		goto aa
	}
	goto W
b:
	e = 0
	goto c
ac:
	aE = -1
	goto ad
af:
	cL = Fn16844(m, aF, l2)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	if cL != 0 {
		goto ag
	}
	goto b
ah:
	cR = Fn16844(m, aG, l2)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	if cR != 0 {
		goto ai
	}
	goto b
aj:
	aJ = -1
	goto ak
al:
	cY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cY == 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g
	c8 = Fn14335(m, l2, 9297130, b+256)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 <= 0 {
		goto b
	}
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	switch da {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
		goto b
	}
aA:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cZ != 0 {
		goto aE
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if c2 != 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c5 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	c6 = Fn14335(m, l2, 9297620, b+208)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if 0 < c6 {
		goto h
	}
	goto b
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	c0 = Fn14335(m, l2, 9298061, b+240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 0 < c0 {
		goto h
	}
	goto b
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g
	c3 = Fn14335(m, l2, 9298095, b+224)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if 0 < c3 {
		goto h
	}
	goto b
e:
	d7 = Fn14312(m, l2, 9356698)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto b
	}
	goto am
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	switch dK {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	default:
		goto b
	}
aC:
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dH = Fn16845(m, l2, dG)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto e
	}
	goto b
aB:
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aL == 0 {
		goto aL
	}
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = db
aM:
	if aM <= 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	x = 0
	if W == x {
		X = x
		goto E
	}
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	if dd <= x {
		X = x
		goto E
	}
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de+0)))
	X = df
E:
	dg = Fn14096(m, b+392, X)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	if dg == 0 {
		goto b
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	di = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if di != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bF
	dm = Fn14335(m, l2, 8887330, b+192)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm <= 0 {
		goto b
	}
aO:
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(do)+4))
	if aN == 0 {
		goto aP
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = dp
aQ:
	if aO < 2 {
		goto e
	}
	n = 1
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	y = 0
	if Y == y {
		z = y
		goto o
	}
	if n < 0 {
		z = y
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if dr <= n {
		z = y
		goto o
	}
	ds = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+n<<2)))
	z = dt
o:
	du = Fn14096(m, b+392, z)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	if du == 0 {
		goto b
	}
	dw = Fn14312(m, l2, 9299655)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto b
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+392))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dy != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bH
	dC = Fn14335(m, l2, 8887330, b+176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	if dC <= 0 {
		goto b
	}
aT:
	aP = n + 1
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if aQ == 0 {
		goto aU
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = dF
aV:
	if aP < aR {
		n = aP
		goto aR
	}
	goto e
aL:
	aM = -1
	goto aM
aN:
	bG = bF - 1
	if 6 < uint64(bG) {
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bG)<<2)+uint32(_consts[65])))
	dk = Fn14312(m, l2, dj)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	if dk != 0 {
		goto aO
	}
	goto b
aP:
	aO = -1
	goto aQ
aS:
	bI = bH - 1
	if 6 < uint64(bI) {
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bI)<<2)+uint32(_consts[65])))
	dA = Fn14312(m, l2, dz)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	if dA != 0 {
		goto aT
	}
	goto b
aU:
	aR = -1
	goto aV
f:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch dX {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
		goto b
	}
aK:
	dT = Fn14312(m, l2, 9296110)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	if dT == 0 {
		goto b
	}
	goto f
aJ:
	dR = Fn14312(m, l2, 9296102)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if dR != 0 {
		goto f
	}
	goto b
aI:
	dP = Fn14312(m, l2, 9296528)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP != 0 {
		goto f
	}
	goto b
aH:
	dN = Fn14312(m, l2, 9296535)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	if dN != 0 {
		goto f
	}
	goto b
aG:
	dL = Fn14312(m, l2, 9295294)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL != 0 {
		goto f
	}
	goto b
aX:
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d5 = Fn16845(m, l2, d4)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	if d5 == 0 {
		goto b
	}
	goto e
aW:
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = Fn14096(m, b+392, dY)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto b
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bJ = gp - 1
	if uint64(bJ) <= 6 {
		goto aY
	}
	aS = 0
aZ:
	if aS != 0 {
		goto e
	}
	goto b
aY:
	d1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bJ)<<2)+uint32(_consts[65])))
	d2 = Fn14312(m, l2, d1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	aS = d2
	goto aZ
an:
	d9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if d9 == 1 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	eg = Fn14335(m, l2, 9297175, b+160)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg <= 0 {
		goto b
	}
p:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch ei {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto b
	}
a0:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ea != 0 {
		goto a4
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ed == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	ee = Fn14335(m, l2, 9297642, b+128)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	if 0 < ee {
		goto p
	}
	goto b
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	eb = Fn14335(m, l2, 9298118, b+144)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if 0 < eb {
		goto p
	}
	goto b
d:
	fi = Fn14312(m, l2, 9356698)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	if fi == 0 {
		goto b
	}
	goto ao
a3:
	d = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ae = 0
	if d == 0 {
		D = ae
		goto q
	}
	a1 = 0
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if eI <= a1 {
		D = ae
		goto q
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a2 == 0 {
		D = ae
		goto q
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(a2+a1))))
	D = base.B2i32(eJ&128 != 0)
q:
	if D != 0 {
		goto a5
	}
	ag = 0
	if d == 0 {
		F = ag
		goto r
	}
	a5 = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if eQ <= a5 {
		F = ag
		goto r
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a6 == 0 {
		F = ag
		goto r
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a6+a5))))
	F = base.B2i32(eR&64 != 0)
r:
	if F != 0 {
		goto F
	}
	ah = 0
	if d == 0 {
		G = ah
		goto s
	}
	a7 = 0
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	if eS <= a7 {
		G = ah
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 == 0 {
		G = ah
		goto s
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a8+a7))))
	G = base.B2i32(eT&32 != 0)
s:
	if G != 0 {
		goto G
	}
	ai = 0
	if d == 0 {
		H = ai
		goto t
	}
	a9 = 0
	eU = *(*int32)(unsafe.Add(a, uint32(d)))
	if eU <= a9 {
		H = ai
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba == 0 {
		H = ai
		goto t
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(ba+a9))))
	H = base.B2i32(eV&16 != 0)
t:
	if H != 0 {
		goto H
	}
	aj = 0
	if d == 0 {
		I = aj
		goto u
	}
	bb = 0
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if eW <= bb {
		I = aj
		goto u
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bc == 0 {
		I = aj
		goto u
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bc+bb))))
	I = base.B2i32(eX&8 != 0)
u:
	if I == 0 {
		goto d
	}
a6:
	fg = Fn14312(m, l2, 8718544)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	if fg == 0 {
		goto b
	}
	goto d
a7:
	o = 1
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	B = 0
	if ad == B {
		C = B
		goto v
	}
	if o < 0 {
		C = B
		goto v
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ex <= o {
		C = B
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+o<<2)))
	C = ez
v:
	eA = Fn14096(m, b+392, C)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if eA == 0 {
		goto b
	}
	eC = Fn14312(m, l2, 9299655)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC == 0 {
		goto b
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gr
	eE = Fn14335(m, l2, 8887330, b+96)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	if eE == 0 {
		goto b
	}
	aY = o + 1
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if aZ == 0 {
		goto a9
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = eH
ba:
	if aY < a0 {
		o = aY
		goto a8
	}
	goto d
a1:
	eu = Fn14312(m, l2, 9083615)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu != 0 {
		goto d
	}
	goto b
a2:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aU == 0 {
		goto bb
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = ej
bc:
	if aV <= 0 {
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	A = 0
	if ab == A {
		ac = A
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ab)))
	if el <= A {
		ac = A
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em+0)))
	ac = en
I:
	eo = Fn14096(m, b+392, ac)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	if eo == 0 {
		goto b
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gq
	eq = Fn14335(m, l2, 8887330, b+112)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(es)+4))
	if aW == 0 {
		goto bd
	}
	et = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = et
be:
	if aX < 2 {
		goto d
	}
	goto a7
bb:
	aV = -1
	goto bc
bd:
	aX = -1
	goto be
a9:
	a0 = -1
	goto ba
J:
	am = 0
	if d == 0 {
		L = am
		goto w
	}
	bh = 0
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if fc <= bh {
		L = am
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi == 0 {
		L = am
		goto w
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(bi+bh))))
	L = base.B2i32(fd&8 != 0)
w:
	if L == 0 {
		goto d
	}
	fe = Fn14312(m, l2, 9299655)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	if fe == 0 {
		goto b
	}
	goto a6
H:
	fa = Fn14312(m, l2, 8734740)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	if fa == 0 {
		goto b
	}
	goto J
K:
	al = 0
	if d == 0 {
		K = al
		goto x
	}
	bf = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e6 <= bf {
		K = al
		goto x
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bg == 0 {
		K = al
		goto x
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bg+bf))))
	K = base.B2i32(e7&16 != 0)
x:
	if K == 0 {
		goto J
	}
	e8 = Fn14312(m, l2, 9299655)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 == 0 {
		goto b
	}
	goto H
G:
	e4 = Fn14312(m, l2, 8878930)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	if e4 == 0 {
		goto b
	}
	goto K
L:
	ak = 0
	if d == 0 {
		J = ak
		goto y
	}
	bd = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if e0 <= bd {
		J = ak
		goto y
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be == 0 {
		J = ak
		goto y
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(be+bd))))
	J = base.B2i32(e1&32 != 0)
y:
	if J == 0 {
		goto K
	}
	e2 = Fn14312(m, l2, 9299655)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if e2 == 0 {
		goto b
	}
	goto G
F:
	eY = Fn14312(m, l2, 8884253)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	if eY == 0 {
		goto b
	}
	goto L
a5:
	eK = Fn14312(m, l2, 8438533)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	if eK == 0 {
		goto b
	}
	af = 0
	if d == 0 {
		E = af
		goto z
	}
	a3 = 0
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if eM <= a3 {
		E = af
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 0 {
		E = af
		goto z
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(a4+a3))))
	E = base.B2i32(eN&64 != 0)
z:
	if E == 0 {
		goto L
	}
	eO = Fn14312(m, l2, 9299655)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	if eO == 0 {
		goto b
	}
	goto F
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	fl = Fn14335(m, l2, 9297186, b+80)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl <= 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	switch fn {
	case 0:
		goto bf
	case 1:
		goto bg
	case 2:
		goto bh
	default:
		goto b
	}
g:
	fW = Fn14312(m, l2, 9356698)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	if fW == 0 {
		goto b
	}
	goto aq
bh:
	ar = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bq = 0
	Q = bq
	q = bq
	as = 23563568
bi:
	r = 0
	if q < r {
		s = r
		goto i
	}
	if ar == 0 {
		s = r
		goto i
	}
	br = int32(uint32(q) >> 3)
	fP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if fP <= br {
		s = r
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bs == 0 {
		s = r
		goto i
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+br))))
	s = base.B2i32(fQ&int32(base.Ui32(int32(128))>>(uint(q&7)%32)) != 0)
i:
	if s != 0 {
		goto bj
	}
	bt = Q
bk:
	bu = q + 1
	if bu != 12 {
		Q = bt
		q = bu
		as = as + 4
		goto bi
	}
	at = 1
M:
	if at == 0 {
		goto b
	}
	goto g
bl:
	p = 1
bm:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	O = 0
	if aq == O {
		P = O
		goto A
	}
	if p < 0 {
		P = O
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fD <= p {
		P = O
		goto A
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+p<<2)))
	P = fF
A:
	fG = Fn14096(m, b+392, P)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	if fG == 0 {
		goto b
	}
	fI = Fn14312(m, l2, 9299655)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	if fI == 0 {
		goto b
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bL = gt - 1
	if 11 < uint64(bL) {
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bL)<<2)+uint32(_consts[66])))
	fL = Fn14312(m, l2, fK)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	if fL == 0 {
		goto b
	}
	bn = p + 1
	fN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	if bo == 0 {
		goto bn
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = fO
bo:
	if bn < bp {
		p = bn
		goto bm
	}
	goto g
bf:
	fA = Fn14312(m, l2, 9083615)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	if fA != 0 {
		goto g
	}
	goto b
bg:
	bj = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if bj == 0 {
		goto bp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = fo
bq:
	if bk <= 0 {
		goto g
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	N = 0
	if ao == N {
		ap = N
		goto N
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if fq <= N {
		ap = N
		goto N
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(fr+0)))
	ap = fs
N:
	ft = Fn14096(m, b+392, ap)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	if ft == 0 {
		goto b
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+392))
	bK = gs - 1
	if 11 < uint64(bK) {
		goto b
	}
	fv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bK)<<2)+uint32(_consts[66])))
	fw = Fn14312(m, l2, fv)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	if fw == 0 {
		goto b
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if bl == 0 {
		goto br
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = fz
bs:
	if bm < 2 {
		goto g
	}
	goto bl
bp:
	bk = -1
	goto bq
br:
	bm = -1
	goto bs
bn:
	bp = -1
	goto bo
bt:
	at = 0
	goto M
bj:
	if Q <= 0 {
		goto bu
	}
	fR = Fn14312(m, l2, 9299655)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	if fR == 0 {
		at = 0
		goto M
	}
bu:
	fT = *(*int32)(unsafe.Add(a, uint32(as)))
	fU = Fn14312(m, l2, fT)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	if fU == 0 {
		goto bt
	}
	bt = Q + 1
	goto bk
ar:
	bw = -1
	goto as
at:
	by = -1
	goto au
aw:
	bB = -1
	goto ax
ay:
	bE = -1
	goto az
}
